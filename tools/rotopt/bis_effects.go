package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// Effect values (docs/bis_lists.md). BayovCore scores an item by stat weights, so it can't
// score an item's effects (a proc, a use, Blackhand's Breadth's mark) and says so in the
// tooltip. With -gear-effects-out we measure, for every item with an effect the sim models,
// the DPS its effects add on the BiS set, and BayovCore adds that to the item's stat score.
//
// It follows the set's score with -use-dur (use_values.go): the fight at -durs with every use
// off, plus each use's value on the -use-dur fight. An item's dps is the set with the item in
// its slot, less the same set with all of the item's effects left out (Player.item_effects_off),
// both at -durs, plus its use value. A ring or trinket goes in place of the weaker pick, the one
// the set loses less without. An item with a use also gets its cooldown value, what its effects
// add while the use is on cooldown: the same without the use value. So BayovCore can swap the
// item's dps for it then. An item with a condition (core.RegisterItemConditions) gets its dps
// with the condition met too. With -use-aoe-targets, an item whose use gains on several mobs gets
// its dps with the use valued against them, "vs 4 mobs", and with -use-boss-dur one whose use
// gains on a longer boss fight gets its dps with the use valued there, "vs boss" (bis_aoe.go).
//
// The items are every one of the gear pool (the search's own filters) that has an item effect
// in the sim, and the set's picks. The list's other items come from the same pool.
//
// The file's "sets" holds what each set bonus without plain stats adds on the set, for the sets
// with a piece on the list, measured the same way (bis_set_effects.go).
//
// Every pair of runs shares its seed, so the noise is the paired one, printed for each item. The
// runs also give each kind of roll its own random source (SimOptions.use_labeled_rands). Without
// it, one Hand of Justice proc shifts every roll after it in the iteration, and the two runs pair
// about as badly as two unrelated ones. On 2026-11-20 at 45s and 2000 iterations that took the
// median noise from 2.5 to 0.6 DPS.

var (
	gearEffectsOut   = flag.String("gear-effects-out", "", "gear search: write the DPS each item's effects add on the set to this file (docs/bis_lists.md, Effect values). With -gear-rank-only and no -gear-rank-out it is all we do")
	gearEffectsIters = flag.Int("gear-effects-iters", 0, "the iterations of each -gear-effects-out run (0 is -gear-rank-confirm-iters)")
)

// One item of the effects file.
type effectsItem struct {
	Name string  `json:"name"`
	DPS  float64 `json:"dps"`
	// Cooldown is what the effects add while the use is on cooldown, for an item with a use.
	Cooldown    *float64             `json:"cooldown,omitempty"`
	Conditional []effectsConditional `json:"conditional,omitempty"`
}

type effectsConditional struct {
	Label string  `json:"label"`
	DPS   float64 `json:"dps"`
}

// writeEffects measures the effect values of the pool's items on the set best and writes them
// to path.
func (s *searcher) writeEffects(path string, pool [][]gearOption, best []*proto.ItemSpec, names []string, knobs Knobs) error {
	if !s.useScores {
		return fmt.Errorf("-gear-effects-out needs -use-dur")
	}
	started := time.Now()
	iterations := int32(*gearEffectsIters)
	if iterations <= 0 {
		iterations = int32(*gearRankConfirmIters)
	}
	if iterations <= 0 {
		iterations = 10 * s.iterations
	}
	full, labeled := s.iterations, s.labeledRands
	encounter := s.setup.request.Encounter
	s.iterations, s.saveValues, s.labeledRands = iterations, true, true
	s.resetUseValues()
	defer func() {
		s.iterations, s.saveValues, s.labeledRands = full, false, labeled
		s.meet(bisCondition{}, encounter)
		s.setItemSwitches(nil, nil)
		s.setBonusSwitches(nil, nil)
		s.setGear(best)
	}()

	var pending []*pendingScore
	var done []func(result)
	run := func(gear []*proto.ItemSpec, usesOff, effectsOff []int32, enc *proto.Encounter, then func(result)) {
		s.setItemSwitches(usesOff, effectsOff)
		s.setup.request.Encounter = enc
		s.setGear(gear)
		pending = append(pending, s.prepare(knobs))
		done = append(done, then)
	}
	score := func() {
		for i, r := range s.scoreAll(pending) {
			done[i](r)
		}
		pending, done = nil, nil
	}

	// The items, one roll of each, in the first slot of the pool that has them. A pick is the
	// set's own roll.
	type candidate struct {
		id         int32
		name       string
		gear       []*proto.ItemSpec
		conditions []core.ItemCondition
		normal     result
		off        result
		cond       []result // normal and all off for each condition, in pairs
		// uses[i] is its score with the use runs under useConditions()[i], for an item with a
		// use.
		uses []*result
		pick bool
	}
	isPick := func(id int32) int {
		return slices.IndexFunc(best, func(p *proto.ItemSpec) bool { return p != nil && p.Id == id })
	}
	var candidates []*candidate
	seen := map[int32]bool{}
	var skipped []string
	// A ring or trinket goes in place of the weaker pick, the one the set loses less without.
	weaker := map[int]int{}
	for _, pair := range [][2]int{{int(proto.ItemSlot_ItemSlotFinger1), int(proto.ItemSlot_ItemSlotFinger2)}, {int(proto.ItemSlot_ItemSlotTrinket1), int(proto.ItemSlot_ItemSlotTrinket2)}} {
		a, b := pair[0], pair[1]
		switch {
		case best[a] == nil:
			weaker[a], weaker[b] = a, a
		case best[b] == nil:
			weaker[a], weaker[b] = b, b
		default:
			var without [2]result
			for i, slot := range pair {
				gear := slices.Clone(best)
				gear[slot] = nil
				run(gear, nil, nil, encounter, func(r result) { without[i] = r })
			}
			score()
			w := a
			if without[1].dps > without[0].dps {
				w = b
			}
			weaker[a], weaker[b] = w, w
			fmt.Printf("effects: rings and trinkets go in place of the weaker pick, %s for %s\n", names[w], listOfName(gearSlotNames[w]))
		}
	}
	twoHandMain := best[proto.ItemSlot_ItemSlotMainHand] != nil && isTwoHand(pool, best[proto.ItemSlot_ItemSlotMainHand])
	for slot, options := range pool {
		for _, o := range options {
			id := o.spec.Id
			if seen[id] || !core.HasItemEffect(id) {
				continue
			}
			seen[id] = true
			c := &candidate{id: id, name: o.name}
			if p := isPick(id); p >= 0 {
				c.gear, c.pick = slices.Clone(best), true
				if names[p] != "" {
					c.name = names[p]
				}
			} else {
				at := slot
				if w, ok := weaker[slot]; ok {
					at = w
					// It replaces a pick of its unique-equip category rather than wear one.
					if p := pairedSlot(w); best[p] != nil && sameUnique(best[p].Id, id) {
						at = p
					}
				}
				if slot == int(proto.ItemSlot_ItemSlotOffHand) && twoHandMain {
					// An off hand only item can't go next to the two hander, and we have no one
					// hand setup to put it in (-gear-rank-two-hand-only).
					skipped = append(skipped, o.name)
					continue
				}
				c.gear = slices.Clone(best)
				c.gear[at] = s.withEnchantOf(at, o.spec, best[at])
				if slot == int(proto.ItemSlot_ItemSlotMainHand) && o.twoHand {
					c.gear[proto.ItemSlot_ItemSlotOffHand] = nil
				}
			}
			if o.suffixStats != nil {
				// The effect doesn't depend on the roll, so the name drops the suffix.
				if it := itemsByID[id]; it != nil {
					c.name = it.Name
				}
			}
			for _, condition := range core.ItemConditions(id) {
				if !condition.MetBy(encounter) {
					c.conditions = append(c.conditions, condition)
				}
			}
			candidates = append(candidates, c)
		}
	}
	for slot, p := range best {
		if p != nil && core.HasItemEffect(p.Id) && !seen[p.Id] {
			fmt.Printf("effects: the %s pick %s isn't in the pool, left out\n", gearSlotNames[slot], names[slot])
		}
	}

	// The set bonuses to measure (bis_set_effects.go), told apart on the set.
	listed, err := s.listedItems()
	if err != nil {
		return err
	}
	s.setGear(best)
	tiers := s.effectSetTiers(listed, best, knobs)

	// The set itself, for the file's dps, then every item with its effects on and off, then
	// every set bonus forced on and off.
	var base result
	run(best, nil, nil, encounter, func(r result) { base = r })
	for _, c := range candidates {
		run(c.gear, nil, nil, encounter, func(r result) { c.normal = r })
		run(c.gear, nil, []int32{c.id}, encounter, func(r result) { c.off = r })
		c.cond = make([]result, 2*len(c.conditions))
		for i, condition := range c.conditions {
			met := condition.Apply(encounter)
			run(c.gear, nil, nil, met, func(r result) { c.cond[2*i] = r })
			run(c.gear, nil, []int32{c.id}, met, func(r result) { c.cond[2*i+1] = r })
		}
	}
	for _, t := range tiers {
		tier := []*proto.SetBonusTier{{SetId: t.set, Pieces: t.pieces}}
		s.setBonusSwitches(tier, t.alsoOff)
		run(best, nil, nil, encounter, func(r result) { t.on = r })
		s.setBonusSwitches(nil, append(tier, t.alsoOff...))
		run(best, nil, nil, encounter, func(r result) { t.off = r })
		s.setBonusSwitches(nil, nil)
	}
	fmt.Printf("effects: %d items with an effect and %d set bonuses at %gs, %d runs at %d iterations, %d use runs at %gs\n",
		len(candidates), len(tiers), s.durations[0], len(pending), iterations, len(s.useRuns), *useDur)
	score()

	// The use values against several mobs and on a boss (bis_aoe.go), of the items with a use.
	// We only know which items have one now that they ran. The part at -durs stays as it was, so
	// all we read from these runs is the use value.
	useConds := useConditions()
	for i, use := range useConds {
		s.meet(use, encounter)
		for _, c := range candidates {
			if core.ItemHasUse(c.id) {
				if c.uses == nil {
					c.uses = make([]*result, len(useConds))
				}
				run(c.gear, nil, nil, encounter, func(r result) { c.uses[i] = &r })
			}
		}
		s.meet(bisCondition{}, encounter)
		fmt.Printf("effects: the uses %s, %d use runs\n", use.label(), len(s.useRuns))
		score()
	}

	// The part at -durs: on less off, both with every use off.
	effects := func(on, off result) float64 { return (on.dps - on.useSum) - (off.dps - off.useSum) }
	items := map[int32]effectsItem{}
	var noise, useNoise []float64
	for _, c := range candidates {
		equip, use := effects(c.normal, c.off), c.normal.uses[c.id]
		item := effectsItem{Name: c.name, DPS: round1(equip + use)}
		n := gainNoise(c.off, c.normal)
		noise = append(noise, n)
		line := fmt.Sprintf("  %-40s %+6.1f  equip and procs %+.1f ± %.1f", c.name, equip+use, equip, n)
		if core.ItemHasUse(c.id) {
			v := round1(equip)
			item.Cooldown = &v
			useNoise = append(useNoise, c.normal.useErrs[c.id])
			line += fmt.Sprintf("  use %+.1f ± %.1f", use, c.normal.useErrs[c.id])
		}
		for i, condition := range c.conditions {
			on, off := c.cond[2*i], c.cond[2*i+1]
			v := effects(on, off) + on.uses[c.id]
			item.Conditional = append(item.Conditional, effectsConditional{Label: condition.Label, DPS: round1(v)})
			line += fmt.Sprintf("  %s %+.1f ± %.1f", condition.Label, v, gainNoise(off, on))
		}
		for i, r := range c.uses {
			v := r.uses[c.id]
			line += fmt.Sprintf("  %s use %+.1f ± %.1f", useConds[i].label(), v, r.useErrs[c.id])
			if useGains(use, v) {
				item.Conditional = append(item.Conditional, effectsConditional{Label: useConds[i].label(), DPS: round1(equip + v)})
			}
		}
		fmt.Println(line)
		items[c.id] = item
	}
	sets := map[int32]map[int32]float64{}
	var setNoise []float64
	for _, t := range tiers {
		v := effects(t.on, t.off)
		n := gainNoise(t.off, t.on)
		setNoise = append(setNoise, n)
		fmt.Printf("  %-40s %+6.1f ± %.1f\n", fmt.Sprintf("%s (%d) %d pieces", t.name, t.set, t.pieces), v, n)
		if sets[t.set] == nil {
			sets[t.set] = map[int32]float64{}
		}
		sets[t.set][t.pieces] = round1(v)
	}
	for _, name := range skipped {
		fmt.Printf("effects: %s is an off hand only item, left out next to the two hander\n", name)
	}
	for _, list := range []struct {
		name  string
		noise []float64
	}{{"equip and procs", noise}, {"use values", useNoise}, {"set bonuses", setNoise}} {
		if n := list.noise; len(n) > 0 {
			slices.Sort(n)
			fmt.Printf("effects: paired noise of the %s (1 standard error) median %.2f, max %.2f DPS\n", list.name, n[len(n)/2], n[len(n)-1])
		}
	}
	var set []int32
	for _, item := range best {
		if item != nil && item.Id != 0 {
			set = append(set, item.Id)
		}
	}
	if err := writeEffectsFile(path, s.durations[0], *useDur, base.dps, iterations, set, items, sets); err != nil {
		return err
	}
	fmt.Printf("effects: wrote %s, %d items and %d set bonuses in %s\n", path, len(items), len(tiers), time.Since(started).Round(time.Second))
	// The list's picks get their conditional ranks from what their effects gain (pickGains).
	if w := s.lastBis; w != nil && *gearRankConditions {
		w.slots = pickGains(w.slots, items)
		if err := s.writeBis(w.path, w.base, w.slots, w.enchants, w.from); err != nil {
			return err
		}
		fmt.Printf("effects: wrote %s again, with its picks' conditional ranks\n", w.path)
	}
	return nil
}

// writeEffectsFile writes the effects file, one item a line in ID order, so a diff of two
// runs reads item by item. set is the item IDs of the set the values were measured on, so
// TestEffectsFilesMatchGearSets can tell when the set has moved on since (a stale file).
//
// sets is what each set bonus without plain stats adds, by the client's set ID and then the
// bonus's piece count: "sets": {"1679": {"4": 12.3}}, one set a line in ID order. A set bonus of
// plain stats isn't there (BayovCore prices it with stat weights), and neither is one the sim
// doesn't model. A bonus the sim models that adds nothing on the set is 0.
func writeEffectsFile(path string, dur, useDur, dps float64, iterations int32, set []int32, items map[int32]effectsItem, sets map[int32]map[int32]float64) error {
	setJSON, err := json.Marshal(set)
	if err != nil {
		return err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "{\n  \"dur\": %g,\n  \"use_dur\": %g,\n  \"dps\": %g,\n  \"iters\": %d,\n  \"made\": %q,\n  \"sim\": %q,\n  \"set\": %s,\n  \"items\": {",
		dur, useDur, round2(dps), iterations, time.Now().Format("2006-01-02"), *gearRankSim, setJSON)
	ids := make([]int32, 0, len(items))
	for id := range items {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for i, id := range ids {
		data, err := json.Marshal(items[id])
		if err != nil {
			return err
		}
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, "\n    \"%d\": %s", id, data)
	}
	b.WriteString("\n  },\n  \"sets\": {")
	setIDs := slices.Sorted(maps.Keys(sets))
	for i, id := range setIDs {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, "\n    \"%d\": {", id)
		for j, n := range slices.Sorted(maps.Keys(sets[id])) {
			if j > 0 {
				b.WriteString(",")
			}
			fmt.Fprintf(&b, "\"%d\":%g", n, sets[id][n])
		}
		b.WriteString("}")
	}
	if len(setIDs) > 0 {
		b.WriteString("\n  ")
	}
	b.WriteString("}\n}\n")
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// round1 rounds to one decimal, without a negative zero. The effect values are a few tenths
// apart at best.
func round1(x float64) float64 {
	if r := math.Round(x*10) / 10; r != 0 {
		return r
	}
	return 0
}
