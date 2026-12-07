package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
)

// The shortlist's table, its recall check and its whole-set search across the caps
// (shortlist.go).

// slTable is the JSON table next to a list.
type slTable struct {
	Spec     string              `json:"spec"`
	Made     string              `json:"made"`
	CacheKey string              `json:"cacheKey"`
	N        int                 `json:"n"`
	Regimes  []string            `json:"regimes"`
	Current  []string            `json:"currentSet,omitempty"`
	Final    []string            `json:"finalSet,omitempty"`
	Weights  map[string][]string `json:"weights"`
	Seconds  float64             `json:"seconds"`
	Slots    map[string][]*slRow `json:"slots"`
}

// tableSlots is the slots the table shows: one ring and one trinket slot, since the pair
// shares its pool.
func tableSlots(rows [][]*slRow) []int {
	var out []int
	for slot := range rows {
		if p := pairedSlot(slot); p >= 0 && p < slot {
			continue
		}
		if len(rows[slot]) > 0 {
			out = append(out, slot)
		}
	}
	return out
}

// writeShortlist writes <base>.json and <base>.md.
func (st *shortlistState) write(base string) error {
	if base == "" {
		return nil
	}
	t := slTable{Spec: st.spec, Made: time.Now().Format("2006-01-02"), CacheKey: st.cache.Key, N: *gearShortlistN,
		Current: st.totals, Final: st.final, Weights: map[string][]string{}, Seconds: st.took.Seconds(), Slots: map[string][]*slRow{}}
	for _, r := range st.regimes {
		t.Regimes = append(t.Regimes, r.Name)
		w := st.cache.Weights[r.Name]
		order := slices.Clone(st.cache.Stats)
		sort.SliceStable(order, func(a, b int) bool { return slAbs(w[order[a]]) > slAbs(w[order[b]]) })
		for _, stat := range order {
			if w[stat] != 0 {
				t.Weights[r.Name] = append(t.Weights[r.Name], fmt.Sprintf("%s %.4f", epName(stat), w[stat]))
			}
		}
	}
	for _, slot := range tableSlots(st.kept) {
		kept := slices.Clone(st.kept[slot])
		sort.SliceStable(kept, func(a, b int) bool { return kept[a].Rank < kept[b].Rank })
		t.Slots[listOfName(gearSlotNames[slot])] = kept
	}
	data, err := json.MarshalIndent(t, "", " ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(base), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(base+".json", data, 0o644); err != nil {
		return err
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# Shortlist: %s\n\n", st.spec)
	fmt.Fprintf(&b, "Made %s by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `%s`, in %s. ", t.Made, t.CacheKey, st.took.Round(time.Second))
	fmt.Fprintf(&b, "Each slot keeps the top %d items by score under each regime, the guide items, the current pick, "+
		"the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.\n\n", t.N)
	b.WriteString("A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's " +
		"stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the " +
		"item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.\n\n")
	if len(st.totals) > 0 {
		fmt.Fprintf(&b, "Current set: %s.\n\n", strings.Join(st.totals, ", "))
	}
	if len(st.final) > 0 {
		fmt.Fprintf(&b, "Final set: %s.\n\n", strings.Join(st.final, ", "))
	}
	b.WriteString("Weights per point (the six largest):\n\n")
	for _, r := range st.regimes {
		w := t.Weights[r.Name]
		fmt.Fprintf(&b, "- %s: %s\n", r.Name, strings.Join(w[:min(6, len(w))], ", "))
	}
	b.WriteString("\n")
	for _, slot := range tableSlots(st.kept) {
		name := listOfName(gearSlotNames[slot])
		fmt.Fprintf(&b, "## %s (%d of %d options)\n\n", name, len(st.kept[slot]), len(st.rows[slot]))
		b.WriteString("| rank | item | stats | effects | weapon | set |")
		for _, r := range st.regimes {
			fmt.Fprintf(&b, " total %s |", r.Name)
		}
		b.WriteString(" why | picked |\n|---:|---|---:|---:|---:|---:|")
		for range st.regimes {
			b.WriteString("---:|")
		}
		b.WriteString("---|---|\n")
		for _, r := range t.Slots[name] {
			item := fmt.Sprintf("%s (%d", r.Name, r.ID)
			if r.Suffix != 0 {
				item += fmt.Sprintf(", suffix %d", r.Suffix)
			}
			item += ")"
			why := strings.Join(r.Reasons, ", ")
			if r.Unvalued != "" {
				why += ": " + r.Unvalued
			}
			picked := ""
			if r.Picked {
				picked = "yes"
			}
			fmt.Fprintf(&b, "| %d | %s | %.1f | %s | %s | %s |", r.Rank, item, r.Stats[0], slNum(r.Effects), slNum(r.Weapon), slNum(r.Set))
			for _, v := range r.Total {
				fmt.Fprintf(&b, " %.1f |", v)
			}
			fmt.Fprintf(&b, " %s | %s |\n", why, picked)
		}
		b.WriteString("\n")
	}
	return os.WriteFile(base+".md", []byte(b.String()), 0o644)
}

// sameSpec is whether two slots hold the same item and roll (or are both empty).
func sameSpec(a, b *proto.ItemSpec) bool {
	return (a == nil) == (b == nil) && (a == nil || (a.Id == b.Id && a.RandomSuffix == b.RandomSuffix))
}

func slNum(v float64) string {
	if v == 0 {
		return ""
	}
	return strconv.FormatFloat(v, 'f', 1, 64)
}

func slAbs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// finish marks the final picks (the list's, or the set's when there's no list) and the final
// set's cap totals, and writes the table.
func (s *searcher) finishShortlist(best []*proto.ItemSpec) {
	st := lastShortlist
	if st == nil {
		return
	}
	type pick struct {
		list   string
		id, sf int32
	}
	var picks []pick
	if w := s.lastBis; w != nil {
		for _, slot := range w.slots {
			for _, e := range slot.entries {
				if e.BiS {
					picks = append(picks, pick{slot.name, e.ID, e.Suffix})
				}
			}
		}
	} else {
		for slot, item := range best {
			if item != nil {
				picks = append(picks, pick{listOfName(gearSlotNames[slot]), item.Id, item.RandomSuffix})
			}
		}
	}
	for slot, rows := range st.rows {
		for _, r := range rows {
			r.Picked = slices.Contains(picks, pick{listOfName(gearSlotNames[slot]), r.ID, r.Suffix})
		}
	}
	level := s.level
	if len(st.caps) > 0 {
		st.final = capLine(st.caps, s.capTotals(st.caps, best, s.setup.player().BonusStats), level)
		fmt.Printf("shortlist: the final set has %s\n", strings.Join(st.final, ", "))
	}
	if err := st.write(*gearShortlistOut); err != nil {
		fmt.Fprintf(os.Stderr, "writing %s: %v\n", *gearShortlistOut, err)
		os.Exit(1)
	}
	if *gearShortlistOut != "" {
		fmt.Printf("shortlist: wrote %s.md and .json\n", *gearShortlistOut)
	}
}

// slRecall is the check's count of one kind of item: how many the pool has, and how many of
// those the shortlist has.
type slRecall struct {
	Kind   string `json:"kind"`
	InPool int    `json:"inPool"`
	Kept   int    `json:"kept"`
	// WithoutCurrent is how many the shortlist keeps without the current-pick rule (by score,
	// or as a guide, unvalued or set partner item), and NeedN the smallest -gear-shortlist-n
	// that keeps all of those the score has to keep.
	WithoutCurrent int      `json:"withoutCurrent"`
	NeedN          int      `json:"needN"`
	NeedNItem      string   `json:"needNItem,omitempty"`
	NotPool        []string `json:"notInPool,omitempty"`
	Missed         []string `json:"missed,omitempty"`
}

// recall checks the shortlist against the current list's picks, its entries above a pick (the
// open items the gear auditor flags), every entry, and the required items.
func (st *shortlistState) recall(entries []listEntry, slots []string, require []int32) []slRecall {
	where := func(list string) []int {
		var out []int
		for slot := range st.rows {
			if listOfName(gearSlotNames[slot]) == list {
				out = append(out, slot)
			}
		}
		return out
	}
	has := func(rows [][]*slRow, slotsOf []int, id int32) (bool, *slRow) {
		for _, slot := range slotsOf {
			for _, r := range rows[slot] {
				if r.ID == id {
					return true, r
				}
			}
		}
		return false, nil
	}
	kinds := []*slRecall{{Kind: "picks"}, {Kind: "above a pick"}, {Kind: "listed"}, {Kind: "required"}}
	count := func(k *slRecall, slotsOf []int, id int32, name string) {
		inPool, row := has(st.rows, slotsOf, id)
		if !inPool {
			k.NotPool = append(k.NotPool, fmt.Sprintf("%s (%d)", name, id))
			return
		}
		k.InPool++
		// The item's rows: kept with which reasons, and its NeedN.
		need, byRule, kept := 0, false, false
		var reasons []string
		for _, slot := range slotsOf {
			for _, r := range st.rows[slot] {
				if r.ID != id {
					continue
				}
				if need == 0 || r.NeedN < need {
					need = r.NeedN
				}
				if slices.Contains(st.kept[slot], r) {
					kept = true
					reasons = append(reasons, r.Reasons...)
				}
			}
		}
		for _, why := range reasons {
			if why != "current" && !strings.HasPrefix(why, "top") {
				byRule = true
			}
		}
		if kept && (byRule || slices.ContainsFunc(reasons, func(w string) bool { return strings.HasPrefix(w, "top") })) {
			k.WithoutCurrent++
		}
		if !byRule && need > k.NeedN {
			k.NeedN, k.NeedNItem = need, fmt.Sprintf("%s (%d, %s)", name, id, row.Slot)
		}
		if kept {
			k.Kept++
		} else {
			k.Missed = append(k.Missed, fmt.Sprintf("%s (%d, %s rank %d)", name, id, row.Slot, row.Rank))
		}
	}
	seen := map[string]bool{}
	for i, e := range entries {
		slotsOf := where(slots[i])
		if e.BiS {
			count(kinds[0], slotsOf, e.ID, e.Name)
		}
		key := fmt.Sprintf("%s:%d", slots[i], e.ID)
		if seen[key] {
			continue
		}
		seen[key] = true
		if e.Loss < -*gearShortlistNoise && !e.BiS && e.Avail != "infeasible" && e.Avail != "out" && e.Avail != "skipped" {
			count(kinds[1], slotsOf, e.ID, e.Name)
		}
		count(kinds[2], slotsOf, e.ID, e.Name)
	}
	all := make([]int, len(st.rows))
	for i := range all {
		all[i] = i
	}
	for _, id := range require {
		name := strconv.Itoa(int(id))
		if it := itemsByID[id]; it != nil {
			name = it.Name
		}
		count(kinds[3], all, id, name)
	}
	var out []slRecall
	for _, k := range kinds {
		out = append(out, *k)
	}
	return out
}

// shortlistCheck prints the recall and writes the table; it is all -gear-shortlist-check does.
func (s *searcher) shortlistCheck(require []int32) bool {
	st := lastShortlist
	entries, slots, err := readListEntries(*gearShortlistCurrent)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	for slot, rows := range st.rows {
		for _, r := range rows {
			for i, e := range entries {
				if e.BiS && e.ID == r.ID && e.Suffix == r.Suffix && slots[i] == listOfName(gearSlotNames[slot]) {
					r.Picked = true
				}
			}
		}
	}
	ok := true
	results := st.recall(entries, slots, require)
	for _, k := range results {
		line := fmt.Sprintf("recall %-12s %d of %d, %d without the current-pick rule, by score at n >= %d", k.Kind, k.Kept, k.InPool, k.WithoutCurrent, k.NeedN)
		if k.NeedNItem != "" {
			line += " (" + k.NeedNItem + ")"
		}
		if len(k.NotPool) > 0 {
			line += fmt.Sprintf(" (%d not in the pool: %s)", len(k.NotPool), strings.Join(k.NotPool, "; "))
		}
		fmt.Println(line)
		for _, m := range k.Missed {
			fmt.Printf("  missed %s\n", m)
		}
		if (k.Kind == "picks" || k.Kind == "above a pick" || k.Kind == "required") && len(k.Missed) > 0 {
			ok = false
		}
	}
	size := 0
	for _, slot := range tableSlots(st.kept) {
		size += len(st.kept[slot])
	}
	data, _ := json.Marshal(map[string]any{"spec": st.spec, "n": *gearShortlistN, "seconds": st.took.Seconds(), "shortlist": size, "recall": results})
	fmt.Printf("recall-json %s\n", data)
	if err := st.write(*gearShortlistOut); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return ok
}

// searchCapSets tries whole sets aimed at each side of each cap, built from the shortlist: the
// best item of every slot by that regime's score, and the set with the fewest swaps by that
// score that bring it across the cap. A slot-by-slot search can't cross a cap that needs two
// hit pieces. The best of them takes the set's place when it beats it by the search's margin.
func (s *searcher) searchCapSets(pool [][]gearOption, best []*proto.ItemSpec, names []string, unsourced []bool, bestScore *result, knobs Knobs, round int) bool {
	st := lastShortlist
	if st == nil || len(st.caps) == 0 || !*gearShortlistCapSets {
		return false
	}
	rowOf := func(slot int, spec *proto.ItemSpec) *slRow {
		if spec == nil {
			return nil
		}
		for _, r := range st.rows[slot] {
			if r.ID == spec.Id && r.Suffix == spec.RandomSuffix {
				return r
			}
		}
		return nil
	}
	score := func(slot int, spec *proto.ItemSpec, reg int) float64 {
		if r := rowOf(slot, spec); r != nil {
			return r.Total[reg]
		}
		return 0
	}
	capStat := func(o gearOption, c *statCap) float64 {
		v := epStats(o)
		if c.uncrush {
			// What an item adds to miss + dodge + parry + block + crit: its dodge, parry and
			// block chance, and 0.04% a Defense point on each of the four, less the 0.04% it
			// takes off crit.
			return v[proto.Stat_StatDodge] + v[proto.Stat_StatParry] + v[proto.Stat_StatBlock] + 0.12*v[proto.Stat_StatDefense]
		}
		if c.stat == proto.Stat_StatSpellHit {
			return v[proto.Stat_StatMeleeHit] // epStats folds spell hit into melee
		}
		return v[c.stat]
	}
	mh, oh := int(proto.ItemSlot_ItemSlotMainHand), int(proto.ItemSlot_ItemSlotOffHand)
	place := func(gear []*proto.ItemSpec, slot int, o gearOption) bool {
		if p := pairedSlot(slot); p >= 0 && gear[p] != nil && sameUnique(gear[p].Id, o.spec.Id) {
			return false
		}
		if p := weaponPair(slot); o.once && p >= 0 && gear[p] != nil && gear[p].Id == o.spec.Id {
			return false
		}
		if slot == oh && gear[mh] != nil && twoHandItems[gear[mh].Id] {
			return false
		}
		gear[slot] = s.withEnchantOf(slot, o.spec, best[slot])
		if slot == mh && o.twoHand {
			gear[oh] = nil
		}
		return true
	}
	bestOf := func(slot int, reg int, gear []*proto.ItemSpec) *gearOption {
		var out *gearOption
		v := 0.0
		for i, o := range pool[slot] {
			if p := pairedSlot(slot); p >= 0 && gear[p] != nil && sameUnique(gear[p].Id, o.spec.Id) {
				continue
			}
			if x := score(slot, o.spec, reg); out == nil || x > v {
				out, v = &pool[slot][i], x
			}
		}
		return out
	}
	type candidate struct {
		label string
		gear  []*proto.ItemSpec
	}
	var candidates []candidate
	totals := s.capTotals(st.caps, best, s.setup.player().BonusStats)
	for reg, r := range st.regimes {
		if r.cap == nil {
			continue
		}
		ci := slices.IndexFunc(st.caps, func(c statCap) bool { return c.label == r.cap.label })
		// The best item of every slot by the regime's score.
		greedy := slices.Clone(best)
		for slot := range pool {
			if slot == oh && greedy[mh] != nil && twoHandItems[greedy[mh].Id] {
				continue
			}
			if o := bestOf(slot, reg, greedy); o != nil {
				place(greedy, slot, *o)
			}
		}
		candidates = append(candidates, candidate{"best by " + r.Name, greedy})
		// The fewest swaps by the regime's score that cross the cap, from the set.
		side := totals[ci] - r.cap.cap
		if (side < 0) == (r.side < 0) {
			continue
		}
		type swap struct {
			slot int
			o    gearOption
			gain float64
		}
		var swaps []swap
		for slot := range pool {
			cur := 0.0
			if best[slot] != nil {
				if row := rowOf(slot, best[slot]); row != nil {
					cur = capStat(row.option, r.cap)
				}
			}
			var pick *swap
			for _, o := range pool[slot] {
				move := capStat(o, r.cap) - cur
				if move*float64(r.side) <= 0 {
					continue
				}
				gain := score(slot, o.spec, reg) - score(slot, best[slot], reg)
				if pick == nil || gain > pick.gain {
					pick = &swap{slot, o, gain}
				}
			}
			if pick != nil {
				swaps = append(swaps, *pick)
			}
		}
		sort.SliceStable(swaps, func(a, b int) bool { return swaps[a].gain > swaps[b].gain })
		gear := slices.Clone(best)
		for i, sw := range swaps {
			if i >= 6 {
				break
			}
			if !place(gear, sw.slot, sw.o) {
				continue
			}
			t := s.capTotals(st.caps, gear, s.setup.player().BonusStats)[ci]
			if (t-r.cap.cap)*float64(r.side) > 0 {
				candidates = append(candidates, candidate{"crossing to " + r.Name, gear})
				break
			}
		}
	}
	var pending []*pendingScore
	var tried []candidate
	for _, c := range candidates {
		if slices.EqualFunc(c.gear, best, sameSpec) {
			continue
		}
		s.setGear(c.gear)
		tried = append(tried, c)
		pending = append(pending, s.prepare(knobs))
	}
	if len(pending) == 0 {
		s.setGear(best)
		return false
	}
	var won *candidate
	bestGain := 0.0
	for i, r := range s.scoreAll(pending) {
		gain := s.objective(r) - s.objective(*bestScore)
		noise := gainNoise(*bestScore, r)
		fmt.Printf("round %d: cap set %s: %+.1f (± %.1f), %s\n", round, tried[i].label, gain, noise,
			strings.Join(capLine(st.caps, s.capTotals(st.caps, tried[i].gear, s.setup.player().BonusStats), s.level), ", "))
		if gain > s.confidence*noise && gain > bestGain {
			bestGain, won = gain, &tried[i]
		}
	}
	if won == nil {
		s.setGear(best)
		return false
	}
	for slot := range best {
		if sameSpec(best[slot], won.gear[slot]) {
			continue
		}
		best[slot] = won.gear[slot]
		names[slot], unsourced[slot] = "", false
		if r := rowOf(slot, best[slot]); r != nil {
			names[slot], unsourced[slot] = r.Name, r.option.unsourced
		}
	}
	s.setGear(best)
	*bestScore = s.score(knobs)
	fmt.Printf("round %d: cap set %s taken (%+.1f), now %s\n", round, won.label, bestGain, *bestScore)
	return true
}
