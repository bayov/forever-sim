package main

import (
	"slices"
	"testing"
	"time"
)

// TestGearSets: trinket swaps between history records split the window into sets of gear, a
// set we wear twice is one set with two stretches, and a swap with no time we know (from a
// pasted export) or a record of another change starts no set.
func TestGearSets(t *testing.T) {
	at := func(sec int) time.Time { return time.Date(2026, 12, 2, 13, 0, sec, 0, time.UTC) }
	rec := func(sec int, trinket int32, history bool) *export {
		ex := &export{time: at(sec), history: history}
		ex.Gear = []exportItem{{ID: 100}, {ID: trinket}}
		return ex
	}
	from, to := at(10), at(100)
	heart, lighter := int32(14398), int32(9999)
	start := rec(0, heart, true)
	skillUp := rec(20, heart, true)
	skillUp.Skills = append(skillUp.Skills, struct {
		Name string `json:"name"`
		Rank int    `json:"rank"`
		Max  int    `json:"max"`
	}{"Axes", 300, 300})
	around := []*export{start, skillUp, rec(32, lighter, true), rec(52, heart, true), rec(72, lighter, true), rec(110, heart, true)}

	sets, follows := gearSets(around, around[len(around)-1], from, to)
	if len(sets) != 2 || !follows {
		t.Fatalf("%d sets, want 2 (Heart and the Lighter)", len(sets))
	}
	sec := func(s int) time.Duration { return time.Duration(s) * time.Second }
	heartSet, lighterSet := sets[0], sets[1]
	if heartSet.ex != start || lighterSet.ex != around[2] {
		t.Errorf("sets take exports %v and %v, want the first record of each", heartSet.ex.time, lighterSet.ex.time)
	}
	// Each swap is 2 seconds before its record, from the window's start at 10 seconds.
	if want := [][2]time.Duration{{-1 << 62, sec(20)}, {sec(40), sec(60)}}; !slices.Equal(heartSet.spans, want) {
		t.Errorf("Heart's stretches %v, want %v", heartSet.spans, want)
	}
	if want := [][2]time.Duration{{sec(20), sec(40)}, {sec(60), 1 << 62}}; !slices.Equal(lighterSet.spans, want) {
		t.Errorf("the Lighter's stretches %v, want %v (the swap after the window doesn't count)", lighterSet.spans, want)
	}
	if !heartSet.wears(sec(5)) || heartSet.wears(sec(25)) || !lighterSet.wears(sec(25)) || !lighterSet.wears(sec(95)) {
		t.Error("wears doesn't follow the stretches")
	}
	if got := lighterSet.share(sec(90)); got != sec(50) {
		t.Errorf("the Lighter's share %v, want 50s", got)
	}

	// A plan for a set keeps what its sim knows, and what we cast while we wore it.
	lighterSet.simSpells = map[int32]bool{1: true}
	p := &plan{casts: []replayCast{{at: sec(5), spellID: 1}, {at: sec(25), spellID: 2}, {at: sec(45), spellID: 2}}}
	q := lighterSet.planFor(p, &clientTables{})
	if len(q.casts) != 2 || q.casts[1].at != sec(25) || !slices.Equal(q.record, lighterSet.spans) {
		t.Errorf("the Lighter's plan has casts %v and records %v", q.casts, q.record)
	}
	if !q.records(sec(30)) || q.records(sec(45)) || p.records(sec(45)) != true {
		t.Error("records doesn't follow the set's stretches")
	}

	// A swap from a pasted export has no time we know, so it's one set of the default export.
	pasted := []*export{start, rec(50, lighter, false)}
	if sets, _ := gearSets(pasted, pasted[1], from, to); len(sets) != 1 || sets[0].ex != pasted[1] || sets[0].spans != nil {
		t.Errorf("with a pasted export: %d sets, want one of the default export", len(sets))
	}

	// A swap right at the window's start leaves one set, and the default export has its gear,
	// so the swap is followed and no warning.
	early := []*export{start, rec(11, lighter, true)}
	if sets, follows := gearSets(early, early[1], from, to); len(sets) != 1 || sets[0].ex != early[1] || !follows {
		t.Errorf("with a swap at the start: %d sets, follows %v, want one set of the default export that follows", len(sets), follows)
	}
}

// TestHistoryCuts: the audit cuts a window at a level up and at a logout, but not at a gear
// swap, which the report follows.
func TestHistoryCuts(t *testing.T) {
	at := func(sec int) time.Time { return time.Date(2026, 12, 2, 13, 0, sec, 0, time.UTC) }
	a := &export{time: at(0), history: true, kind: "login"}
	a.Gear = []exportItem{{ID: 1}}
	swap := &export{time: at(10), history: true, kind: "change"}
	swap.Gear = []exportItem{{ID: 2}}
	levelUp := &export{time: at(20), history: true, kind: "change"}
	levelUp.Gear = swap.Gear
	levelUp.Who.Level = 1
	logout := &export{time: at(30), history: true, kind: "logout"}
	cuts := historyCuts([]*export{a, swap, levelUp, logout})
	if len(cuts) != 2 || cuts[0].why != "level 0 to 1" || cuts[1].why != "a logout or /reload" {
		t.Errorf("cuts %+v, want the level up and the logout", cuts)
	}
}
