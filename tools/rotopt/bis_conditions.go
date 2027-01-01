package main

import (
	"flag"
	"fmt"
	"math"
	"slices"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// Conditional ranks (docs/bis_lists.md). Some items do more in some fights: Blackhand's Breadth's
// mark doubles on Orcs and Ogres, Seal of the Dawn gives attack power only against Undead, and
// Golden Banana doubles in forest or grassland. The normal ranking is on a plain boss, where they
// get none of that, so a player farming Scholomance never learns from the list that Seal of the
// Dawn is their best trinket there.
//
// So with -gear-rank-conditions we rank each such item a second time with its condition met, and
// write where it would go on the same list. The item effects declare their conditions in the sim
// (core.RegisterItemConditions), so we never screen the whole pool under every condition. With
// -use-aoe-targets, every item with a use is ranked "vs 4 mobs" too, with only its use valued
// against the mobs, and with -use-boss-dur "vs boss", with only its use valued on a longer boss
// fight (bis_aoe.go).
//
// For each condition we score the set with the condition met, and then each of its items in the
// set the way the list places it, with the condition met too. The item's conditional loss is what
// it loses against that set. A ring or trinket goes in place of either pick, and the better of
// the two counts, as on the normal list. These runs are at -gear-rank-confirm-iters and share
// their seed, since the gaps that matter are a few DPS.
//
// Its conditional rank is where that loss puts it among the list's normal entries (bisRank). The
// normal ranks never change.
//
// An item can be worth listing only for its condition: Seal of the Dawn is far down a trinket
// list against a plain boss. So we look at every conditional item of the slot's pool, not only
// the listed ones, and when its conditional rank is within -gear-rank-keep we add it to the list
// with its normal DPS, at its normal place, even past the list's length.

var gearRankConditions = flag.Bool("gear-rank-conditions", false, "gear search: with -gear-rank-out, also rank each item whose effect grows under a condition (vs Undead, in snow, ...) with the condition met, and add the ones that make the list that way (docs/bis_lists.md)")

// Where an item would go on its list with a condition met, as the list file has it.
type bisConditional struct {
	Label string  `json:"label"`
	Rank  int     `json:"rank"`
	Loss  float64 `json:"loss"`
	// BiS says the item would be the pick with the condition met: a pick, or an item we may pick
	// that beats the set (bisWins). The rank alone doesn't say it, since a -gear-no-pick item can
	// sit above the picks.
	BiS bool `json:"bis,omitempty"`
}

// The options a list ranked, how it placed each one in the set, and the item it names in the
// other hand. A list can have several (the main hand's two handers and one handers).
type rankSource struct {
	options    []gearOption
	placements func(gearOption) [][]*proto.ItemSpec
	with       func(rankedGear) *proto.ItemSpec
}

// bisRank is the conditional rank of an item that loses loss to the set with its condition met.
// entries is its list, and self is the item's own entry there (-1 when it isn't listed), which
// doesn't count.
//
// It is the item's place on the list by that loss: after every other entry that loses as little
// or less. The picks lose 0, so an item that loses 0 or more comes after them. A negative loss
// can still come after a -gear-no-pick item that beats the pick by more, so the rank doesn't say
// whether the item is BiS. bisWins does.
func bisRank(entries []bisEntry, self int, loss float64) int {
	rank := 1
	for i, e := range entries {
		if i != self && e.Loss <= loss {
			rank++
		}
	}
	return rank
}

// bisWins says an entry would be the pick when it loses loss to the set: a pick that loses
// nothing, or an item we may pick that beats the set.
func bisWins(e bisEntry, loss float64) bool {
	if e.BiS {
		return loss <= 0
	}
	return !e.noPick && loss < 0
}

// conditionEntry is the entry bisWins judges an option's conditional rank by. An item we only swap in
// can't be a pick, but with its condition met it is the one to wear.
func conditionEntry(o gearOption) bisEntry {
	return bisEntry{noPick: o.noPick && !o.swapOnly}
}

// rankConditions adds the conditional ranks to the lists, and the conditional items that make a
// list only with their condition met. sources are the lists' options (rankBisPass), and base is
// the set best's normal score.
func (s *searcher) rankConditions(slots []bisSlot, sources map[string][]rankSource, best []*proto.ItemSpec, base result, knobs Knobs) []bisSlot {
	keep := *gearRankKeep
	encounter := s.setup.request.Encounter
	defer s.meet(bisCondition{}, encounter)
	// The conditions the fight doesn't already meet. Against a plain boss that is all of them,
	// and "vs 4 mobs" and "vs boss" for an item with a use (bis_aoe.go).
	conditionsOf := func(id int32) []bisCondition { return itemBisConditions(id, encounter) }

	// A conditional item of a list, and its scores.
	type candidate struct {
		list   int
		source rankSource
		option gearOption
		// conditions are the item's, and conditional[i] is its best score with conditions[i]
		// met.
		conditions  []bisCondition
		conditional []*result
		// normalUse[i], for a use condition, is the item's normal use value in the placement
		// that conditional[i] scored best in (useGains).
		normalUse []float64
		// normal is its best score against a plain boss and gear the set it was scored in, for
		// an item the list doesn't have yet.
		normal *result
		gear   []*proto.ItemSpec
		listed bool
	}
	type named struct {
		id   int32
		name string
	}
	var candidates []*candidate
	for i, slot := range slots {
		listed, seen := map[named]bool{}, map[named]bool{}
		for _, e := range slot.entries {
			listed[named{e.ID, e.Name}] = true
		}
		for _, src := range sources[slot.name] {
			for _, o := range bestRolls(src.options) {
				key := named{o.spec.Id, o.name}
				conditions := conditionsOf(o.spec.Id)
				if len(conditions) == 0 || seen[key] {
					continue
				}
				seen[key] = true
				candidates = append(candidates, &candidate{list: i, source: src, option: o, conditions: conditions,
					conditional: make([]*result, len(conditions)), normalUse: make([]float64, len(conditions)), listed: listed[key]})
			}
		}
	}

	// We prepare every run first and score them side by side. A run takes the encounter and the
	// gear as they are when it is prepared (prepare).
	iterations := int32(*gearRankConfirmIters)
	if iterations <= 0 {
		iterations = 10 * s.iterations
	}
	full := s.iterations
	s.saveValues = true
	defer func() { s.iterations, s.saveValues = full, false }()
	var pending []*pendingScore
	var done []func(result)
	run := func(gear []*proto.ItemSpec, then func(result)) {
		s.setGear(gear)
		pending = append(pending, s.prepare(knobs))
		done = append(done, then)
	}
	keepBest := func(at **result) func(result) {
		return func(r result) {
			if *at == nil || r.dps > (*at).dps {
				*at = &r
			}
		}
	}
	// The set with each condition met, measured once for all its items. A pick with a use needs
	// it for "vs 4 mobs" and "vs boss" too, to tell whether its use gains there.
	var conditions []bisCondition
	for _, c := range candidates {
		for _, condition := range c.conditions {
			if !slices.Contains(conditions, condition) {
				conditions = append(conditions, condition)
			}
		}
	}
	pickUses := slices.ContainsFunc(slots, func(slot bisSlot) bool {
		return slices.ContainsFunc(slot.entries, func(e bisEntry) bool { return e.BiS && core.ItemHasUse(e.ID) })
	})
	for _, use := range useConditions() {
		if pickUses && !slices.Contains(conditions, use) {
			conditions = append(conditions, use)
		}
	}
	bases := make([]result, len(conditions))
	s.iterations = iterations
	for i, condition := range conditions {
		s.meet(condition, encounter)
		run(best, func(r result) { bases[i] = r })
		for _, c := range candidates {
			if j := slices.Index(c.conditions, condition); j >= 0 {
				for _, gear := range c.source.placements(c.option) {
					if gear == nil {
						continue
					}
					if !condition.onUse() {
						run(gear, keepBest(&c.conditional[j]))
						continue
					}
					// A use condition compares the item's use with its normal use, so we
					// measure that in the same placement too. A trinket's use can be worth
					// less next to Blackhand's Breadth, whose burst trinket cooldown it shares,
					// than next to the other pick. On 2026-12-11 Eye of the Beast's use was
					// worth -2.6 next to the Breadth and 0.0 in its place, and comparing the
					// two gave it a "vs boss" line its use didn't earn.
					var met result
					run(gear, func(r result) { met = r })
					s.meet(bisCondition{}, encounter)
					run(gear, func(r result) {
						if c.conditional[j] == nil || met.dps > c.conditional[j].dps {
							c.conditional[j], c.normalUse[j] = &met, r.uses[c.option.spec.Id]
						}
					})
					s.meet(condition, encounter)
				}
			}
		}
	}
	// An item the list doesn't have needs its normal score too, at the list's iterations, next
	// to the base the list was ranked on.
	s.meet(bisCondition{}, encounter)
	s.iterations = full
	for _, c := range candidates {
		if !c.listed {
			for _, gear := range c.source.placements(c.option) {
				if gear != nil {
					run(gear, func(r result) {
						if c.normal == nil || r.dps > c.normal.dps {
							c.normal, c.gear = &r, gear
						}
					})
				}
			}
		}
	}
	if len(pending) == 0 {
		return slots
	}
	fmt.Printf("ranking %d conditional items under %d conditions at %d iterations:\n", len(candidates), len(conditions), iterations)
	for i, r := range s.scoreAll(pending) {
		done[i](r)
	}

	// The conditional entries of an item, ranked on the list as it is. A "vs 4 mobs" or "vs boss"
	// line is left out when the use gains too little there (useGains).
	conditionalOf := func(c *candidate, entries []bisEntry, self int) []bisConditional {
		item := conditionEntry(c.option)
		var out []bisConditional
		id := c.option.spec.Id
		for j, condition := range c.conditions {
			r := c.conditional[j]
			if r == nil {
				continue
			}
			if condition.onUse() {
				single := c.normalUse[j]
				if !useGains(single, r.uses[id]) {
					fmt.Printf("  %s %s: its use is worth %+.1f, %+.1f normally, no line\n", c.option.name, condition.label(), r.uses[id], single)
					continue
				}
				fmt.Printf("  %s %s: its use is worth %+.1f, %+.1f normally\n", c.option.name, condition.label(), r.uses[id], single)
			}
			loss := round2(bases[slices.Index(conditions, condition)].dps - r.dps)
			out = append(out, bisConditional{Label: condition.label(), Rank: bisRank(entries, self, loss), Loss: loss, BiS: bisWins(item, loss)})
		}
		return out
	}
	// First the items the list doesn't have, ranked on the list without them. One that makes the
	// list under any of its conditions goes in at the place its normal loss gives it.
	for _, c := range candidates {
		if c.listed || c.normal == nil {
			continue
		}
		slot := &slots[c.list]
		conditional := conditionalOf(c, slot.entries, -1)
		for _, e := range conditional {
			fmt.Printf("  %s: %s %s: rank %d (%+.1f), %s normally\n", slot.name, c.option.name, e.Label, e.Rank, 0-e.Loss, *c.normal)
		}
		if !slices.ContainsFunc(conditional, func(e bisConditional) bool { return e.Rank <= keep }) {
			continue
		}
		entry := bisEntry{ID: c.option.spec.Id, Suffix: c.option.spec.RandomSuffix, Name: c.option.name,
			DPS: round2(c.normal.dps), Loss: round2(base.dps - c.normal.dps), Unsourced: c.option.unsourced, use: c.normal.uses[c.option.spec.Id], noPick: c.option.noPick}
		if with := c.source.with(rankedGear{c.option, *c.normal, c.gear}); with != nil {
			entry.With = with.Id
		}
		slot.entries = sortBis(append(slot.entries, entry))
		c.listed = true
	}
	// Then every listed one, on the list as it now is.
	for _, c := range candidates {
		if !c.listed {
			continue
		}
		slot := &slots[c.list]
		self := slices.IndexFunc(slot.entries, func(e bisEntry) bool { return e.ID == c.option.spec.Id && e.Name == c.option.name })
		slot.entries[self].Conditional = conditionalOf(c, slot.entries, self)
	}
	// A pick with a condition stays where it is, and loses nothing, since the set already holds
	// it. So its rank is its own place on the list, and it is BiS. It gets a "vs 4 mobs" or "vs
	// boss" line only when its use gains there, as the others do.
	for i := range slots {
		for j, e := range slots[i].entries {
			if !e.BiS {
				continue
			}
			for _, condition := range conditionsOf(e.ID) {
				if condition.onUse() {
					met := bases[slices.Index(conditions, condition)].uses[e.ID]
					gains := useGains(e.use, met)
					fmt.Printf("  %s %s: its use is worth %+.1f, %+.1f normally, line %t\n", e.Name, condition.label(), met, e.use, gains)
					if !gains {
						continue
					}
				}
				slots[i].entries[j].Conditional = append(slots[i].entries[j].Conditional, bisConditional{Label: condition.label(), Rank: j + 1, BiS: true})
			}
		}
	}
	return slots
}

// pickGains gives the picks their conditional loss from what their effects gain with the
// condition met (items, the effects file's values).
//
// rankConditions can't measure it for a pick. It scores an item against the set with the
// condition met, and a pick is in that set already, so it always loses 0. So Blackhand's Breadth
// on the enhancement list said 0 "vs Orcs or Ogres", the same as against a plain boss, though its
// mark doubles there. BayovCore's Auto Swap places a conditional entry by its loss, so the Breadth
// never moved up against Orcs, while Heart of Wyrmthalak (not a pick, -29.6) did.
//
// The effects file has the item's effect value with and without the condition (Breadth: 10.2 and
// 20.1 DPS). The difference is what the pick gains over its normal place, which loses 0, so its
// conditional loss is minus that gain. For an item that isn't a pick the two ways agree: Heart of
// Wyrmthalak's simmed loss is -29.6, and its normal -0.5 less its 28.2 DPS gain is -28.7.
//
// A line whose condition gains nothing keeps its 0.
func pickGains(slots []bisSlot, items map[int32]effectsItem) []bisSlot {
	for i := range slots {
		entries := slots[i].entries
		for j := range entries {
			e := &entries[j]
			item, ok := items[e.ID]
			if !e.BiS || !ok {
				continue
			}
			for k := range e.Conditional {
				c := &e.Conditional[k]
				at := slices.IndexFunc(item.Conditional, func(x effectsConditional) bool { return x.Label == c.Label })
				if at < 0 {
					continue
				}
				gain := item.Conditional[at].DPS - item.DPS
				if gain <= 0 {
					continue
				}
				c.Loss = round2(e.Loss - gain)
				c.Rank = bisRank(entries, j, c.Loss)
				c.BiS = true
			}
		}
	}
	return slots
}

// round2 rounds to the list's two decimals, without a negative zero.
func round2(x float64) float64 {
	if r := math.Round(x*100) / 100; r != 0 {
		return r
	}
	return 0
}
