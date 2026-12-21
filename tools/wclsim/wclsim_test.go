package main

import (
	"encoding/json"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/wowsims/classic/sim/common"
	"github.com/wowsims/classic/sim/core"
)

// The tests read the talent trees, presets and client tables from the repo root, as wclsim does.
func TestMain(m *testing.M) {
	if err := os.Chdir("../.."); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

// A rogue's log talents map by the client's names, so Mutilate (whose tree spell was a deleted
// rank) and Dirty Deeds (whose IDs Dirty Tricks held) land where they belong.
func TestRogueTalentsByName(t *testing.T) {
	client, err := loadClient()
	if err != nil {
		t.Skip("no client tables:", err)
	}
	entry := map[string]int32{}
	for id, name := range client.traitName {
		if _, ok := entry[name]; !ok || id < entry[name] {
			entry[name] = id
		}
	}
	trees, err := loadTrees("Rogue")
	if err != nil {
		t.Fatal(err)
	}
	pos := map[string][2]int{}
	var list []map[string]any
	for ti, tree := range trees {
		for i, tal := range tree.Talents {
			pos[tal.Name] = [2]int{ti, i}
			if id, ok := entry[tal.Name]; ok {
				list = append(list, map[string]any{"id": id, "rank": 1, "nodeID": 1})
			}
		}
	}
	raw, _ := json.Marshal(map[string]any{"talentTree": list})
	talents, _, note, unmapped := parseTalents(&record{Class: "Rogue", TalentsRaw: raw}, client)
	if talents == "" {
		t.Fatal(note)
	}
	for _, name := range []string{"Mutilate", "Venom", "Dirty Deeds", "Dirty Tricks"} {
		if _, ok := entry[name]; !ok {
			t.Errorf("no TraitNodeEntry named %s", name)
		} else if !hasTalent(talents, pos[name]) {
			t.Errorf("%s isn't in %s", name, talents)
		}
	}
	if len(unmapped) > 0 {
		t.Errorf("unmapped: %v", unmapped)
	}
}

// A Mutilate rogue gets the Mutilate preset, whose points per tree are no nearer than Seal
// Fate's.
func TestPickPresetByAbilities(t *testing.T) {
	presets, err := loadPresets()
	if err != nil {
		t.Fatal(err)
	}
	var mut string
	for _, p := range presets {
		if p.ID == "rogue__mutilate" {
			mut = p.req.Raid.Parties[0].Players[0].TalentsString
		}
	}
	if mut == "" {
		t.Skip("no rogue__mutilate preset")
	}
	r := &record{Class: "Rogue", Spec: "Assassination"}
	if p := pickPreset(presets, r, nil, mut); p.ID != "rogue__mutilate" {
		t.Errorf("picked %s for %s", p.ID, mut)
	}
	if missing := activesMissing("Rogue", mut, "0053032024105103-320303020201132"); !strings.Contains(strings.Join(missing, ","), "Mutilate") {
		t.Errorf("Seal Fate's talents should lack Mutilate, got %v", missing)
	}
}

// The off hand's share of the log's Melee comes off by the sim's swings per slot.
func TestWFEligible(t *testing.T) {
	ls := &logSwings{Melee: 200, MeleeLanded: 160, NextSwing: 0, Specials: 30}
	ss := &simSwings{OH: 100, Slots: 100} // as many off hand swings as main hand ones
	if got := wfEligible(ls, ss); math.Abs(got-(80+30)) > 1e-9 {
		t.Errorf("dual wield: %v, want 110", got)
	}
	ss = &simSwings{Slots: 100} // a two-hander
	if got := wfEligible(ls, ss); math.Abs(got-(160+30)) > 1e-9 {
		t.Errorf("two-hander: %v, want 190", got)
	}
}

// A log's Insight (client enchant 8216) maps to the sim's Insight through the spell that applies it
// (1248757), not "not found, left off" (orchestration/tankheal_logs_plan/heal_rules.md, G9).
func TestInsightEnchantMaps(t *testing.T) {
	client, err := loadClient()
	if err != nil {
		t.Skip(err)
	}
	ctx := &context{client: client}
	weapon := core.ItemsByID[278551] // a healer preset's main hand
	if weapon.ID == 0 {
		t.Skip("no item 278551 in the database")
	}
	if got, ok := ctx.findEnchant(8216, weapon); !ok || got != common.InsightEffectID {
		t.Errorf("enchant 8216 on %s maps to %d (%v), want Insight %d", weapon.Name, got, ok, common.InsightEffectID)
	}
}
