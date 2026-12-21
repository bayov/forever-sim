package main

import (
	"encoding/json"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/wowsims/classic/sim/common"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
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

// A tank request takes the log's flask and elixirs from the pull's auras, and keeps the preset's only for a kind the
// log shows none of (R-ENC): the preset's Natural Precision flask used to ride on every own-gear request.
func TestTankConsumesFromLog(t *testing.T) {
	preset := func() *built {
		return &built{rsr: &proto.RaidSimRequest{Raid: &proto.Raid{Parties: []*proto.Party{{Players: []*proto.Player{{
			Consumes: &proto.Consumes{Flask: proto.Flask_FlaskOfNaturalPrecision, Food: proto.Food_FoodSmokedDesertDumpling,
				AgilityElixir: proto.AgilityElixir_ElixirOfTheMongoose, ArmorElixir: proto.ArmorElixir_ElixirOfThePhalanx,
				HealthElixir: proto.HealthElixir_ElixirOfGreaterFortitude},
		}}}}}}}
	}
	auras := func(names ...string) *record {
		r := &record{}
		for _, n := range names {
			r.AurasAtPull = append(r.AurasAtPull, aura{Name: n})
		}
		return r
	}
	get := func(b *built) *proto.Consumes { return b.rsr.Raid.Parties[0].Players[0].Consumes }

	b := preset()
	res := &result{}
	b.logFlaskElixirsFood(auras("Flask of the Titans", "Greater Armor", "Well Fed"), 50, res)
	c := get(b)
	if c.Flask != proto.Flask_FlaskOfTheTitans {
		t.Errorf("flask %v, want the log's Titans", c.Flask)
	}
	if c.ArmorElixir != proto.ArmorElixir_ElixirOfSuperiorDefense || c.AgilityElixir != 0 || c.HealthElixir != 0 {
		t.Errorf("elixirs %v/%v/%v, want only the log's Greater Armor", c.ArmorElixir, c.AgilityElixir, c.HealthElixir)
	}
	if c.Food != proto.Food_FoodSmokedDesertDumpling || len(res.Fallbacks) != 0 {
		t.Errorf("food %v, fallbacks %v: want the preset's food (Well Fed shown) and no fallback", c.Food, res.Fallbacks)
	}

	// No flask, no elixir and no Well Fed in the log (but two mapped auras so it is data): the preset's all.
	b = preset()
	res = &result{}
	b.logFlaskElixirsFood(auras("Blessing of Kings", "Blessing of Might"), 50, res)
	c = get(b)
	if c.Flask != proto.Flask_FlaskOfNaturalPrecision || c.AgilityElixir != proto.AgilityElixir_ElixirOfTheMongoose ||
		c.Food != proto.Food_FoodSmokedDesertDumpling {
		t.Errorf("fell back wrong: flask %v, agility %v, food %v", c.Flask, c.AgilityElixir, c.Food)
	}
	if len(res.Fallbacks) != 3 {
		t.Errorf("fallbacks %v, want flask, elixirs and food", res.Fallbacks)
	}
}
