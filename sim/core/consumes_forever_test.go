package core

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
)

func foreverTestCharacter() *Character {
	return &Character{Unit: Unit{Env: &Environment{Ruleset: proto.Ruleset_RulesetForever}, Level: 60}}
}

func expectStats(t *testing.T, name string, got stats.Stats, want stats.Stats) {
	t.Helper()
	for s := range got {
		if got[s] != want[s] {
			t.Errorf("%s: %s is %.2f, want %.2f", name, stats.Stat(s).StatName(), got[s], want[s])
		}
	}
}

// The values from client 1.60.1.70338 (SpellEffect of each item's spell).
func TestForeverConsumeStats(t *testing.T) {
	crit := stats.Stats{stats.MeleeCrit: 2 * CritRatingPerCritChance, stats.SpellCrit: 2 * SpellCritRatingPerCritChance}
	cases := []struct {
		name     string
		consumes *proto.Consumes
		want     stats.Stats
	}{
		{"Elixir of the Owl", &proto.Consumes{IntellectElixir: proto.IntellectElixir_ElixirOfTheOwl}, crit.Add(stats.Stats{stats.Intellect: 25})},
		{"Elixir of Greater Intellect", &proto.Consumes{IntellectElixir: proto.IntellectElixir_ElixirOfGreaterIntellect}, stats.Stats{stats.Intellect: 25}},
		{"Elixir of Intellect", &proto.Consumes{IntellectElixir: proto.IntellectElixir_ElixirOfIntellect}, stats.Stats{stats.Intellect: 10}},
		{"Elixir of Sages", &proto.Consumes{SpiritElixir: proto.SpiritElixir_ElixirOfSages}, crit.Add(stats.Stats{stats.Spirit: 25})},
		// Only one elixir's crit counts (wowsims/forever 2c0fd57e68).
		{"Owl and Sages", &proto.Consumes{IntellectElixir: proto.IntellectElixir_ElixirOfTheOwl, SpiritElixir: proto.SpiritElixir_ElixirOfSages}, crit.Add(stats.Stats{stats.Intellect: 25, stats.Spirit: 25})},
		{"Mongoose and Grizzly", &proto.Consumes{AgilityElixir: proto.AgilityElixir_ElixirOfTheMongoose, StrengthBuff: proto.StrengthBuff_ElixirOfTheGrizzly}, crit.Add(stats.Stats{stats.Agility: 25, stats.Strength: 25})},
		{"Mongoose, Grizzly, Owl and Whale", &proto.Consumes{AgilityElixir: proto.AgilityElixir_ElixirOfTheMongoose, StrengthBuff: proto.StrengthBuff_ElixirOfTheGrizzly,
			IntellectElixir: proto.IntellectElixir_ElixirOfTheOwl, SpiritElixir: proto.SpiritElixir_ElixirOfTheWhale},
			crit.Add(stats.Stats{stats.Agility: 25, stats.Strength: 25, stats.Intellect: 25, stats.Spirit: 25})},
		{"Elixir of the Grizzly", &proto.Consumes{StrengthBuff: proto.StrengthBuff_ElixirOfTheGrizzly}, crit.Add(stats.Stats{stats.Strength: 25})},
		{"Elixir of Ferocity", &proto.Consumes{StrengthBuff: proto.StrengthBuff_ElixirOfFerocity}, stats.Stats{stats.Strength: 18, stats.Agility: 18}},
		{"Elixir of Cunning", &proto.Consumes{AgilityElixir: proto.AgilityElixir_ElixirOfCunning}, stats.Stats{stats.Agility: 25, stats.Intellect: 25}},
		// Two elixirs of one stat count only the stronger, each stat on its own (the user's ruling of
		// 2026-12-01, wowsims/forever R-0054).
		{"Ferocity beside Mongoose", &proto.Consumes{AgilityElixir: proto.AgilityElixir_ElixirOfTheMongoose, StrengthBuff: proto.StrengthBuff_ElixirOfFerocity},
			crit.Add(stats.Stats{stats.Agility: 25, stats.Strength: 18})},
		{"Ferocity beside Elixir of Agility", &proto.Consumes{AgilityElixir: proto.AgilityElixir_ElixirOfAgility, StrengthBuff: proto.StrengthBuff_ElixirOfFerocity},
			stats.Stats{stats.Agility: 18, stats.Strength: 18}},
		{"Cunning beside Greater Intellect", &proto.Consumes{AgilityElixir: proto.AgilityElixir_ElixirOfCunning, IntellectElixir: proto.IntellectElixir_ElixirOfGreaterIntellect},
			stats.Stats{stats.Agility: 25, stats.Intellect: 25}},
		{"Cunning beside Elixir of Intellect", &proto.Consumes{AgilityElixir: proto.AgilityElixir_ElixirOfCunning, IntellectElixir: proto.IntellectElixir_ElixirOfIntellect},
			stats.Stats{stats.Agility: 25, stats.Intellect: 25}},
		{"Phalanx beside Greater Fortitude", &proto.Consumes{ArmorElixir: proto.ArmorElixir_ElixirOfThePhalanx, HealthElixir: proto.HealthElixir_ElixirOfGreaterFortitude},
			stats.Stats{stats.BonusArmor: 500, stats.Health: 400}},
		{"Phalanx beside Fortitude", &proto.Consumes{ArmorElixir: proto.ArmorElixir_ElixirOfThePhalanx, HealthElixir: proto.HealthElixir_ElixirOfFortitudeForever},
			stats.Stats{stats.BonusArmor: 500, stats.Health: 400}},
		{"Elixir of Nature Power", &proto.Consumes{NaturePowerBuff: proto.NaturePowerBuff_ElixirOfNaturePower}, stats.Stats{stats.NaturePower: 40}},
		{"Greater Mageblood Elixir", &proto.Consumes{ManaRegenElixir: proto.ManaRegenElixir_GreaterMagebloodElixir}, stats.Stats{stats.MP5: 20}},
		{"Greater Cleric's Elixir", &proto.Consumes{HealingPowerBuff: proto.HealingPowerBuff_GreaterClericsElixir}, stats.Stats{stats.HealingPower: 40}},
		{"Lobster Stew", &proto.Consumes{Food: proto.Food_FoodLobsterStew}, stats.Stats{stats.SpellDamage: 28}},
		{"Mightfish Steak", &proto.Consumes{Food: proto.Food_FoodMightfishSteak}, stats.Stats{stats.AttackPower: 40, stats.RangedAttackPower: 40}},
		{"Flank au Poivre", &proto.Consumes{Food: proto.Food_FoodFlankAuPoivre}, stats.Stats{stats.Agility: 20}},
		{"Savory Stag Sliders", &proto.Consumes{Food: proto.Food_FoodSavoryStagSliders}, stats.Stats{stats.Strength: 15}},
		{"Prehistoric Pulled Raptor", &proto.Consumes{Food: proto.Food_FoodPrehistoricPulledRaptor}, stats.Stats{stats.Intellect: 20}},
		{"Wicked Smoothie", &proto.Consumes{Food: proto.Food_FoodWickedSmoothie}, stats.Stats{stats.Spirit: 20}},
	}
	for _, c := range cases {
		character := foreverTestCharacter()
		applyFoodConsumes(character, c.consumes)
		applyDefensiveBuffConsumes(character, c.consumes)
		applyPhysicalBuffConsumes(character, c.consumes)
		applySpellBuffConsumes(character, c.consumes, &proto.RaidBuffs{})
		applyForeverElixirCrit(character, c.consumes)
		expectStats(t, c.name, character.GetStats(), c.want)
	}
}

// A stat elixir adds only what it gives above the Scroll of the same stat, but its crit counts in
// full, once for the two elixirs.
func TestForeverElixirOverScroll(t *testing.T) {
	character := foreverTestCharacter()
	consumes := &proto.Consumes{IntellectElixir: proto.IntellectElixir_ElixirOfTheOwl, SpiritElixir: proto.SpiritElixir_ElixirOfSages}
	applySpellBuffConsumes(character, consumes, &proto.RaidBuffs{ScrollOfIntellect: true, ScrollOfSpirit: true})
	applyForeverElixirCrit(character, consumes)
	want := stats.Stats{
		stats.Intellect: 25 - 16,
		stats.Spirit:    25 - 15,
		stats.MeleeCrit: 2 * CritRatingPerCritChance,
		stats.SpellCrit: 2 * SpellCritRatingPerCritChance,
	}
	expectStats(t, "Owl and Sages over scrolls", character.GetStats(), want)
}

func TestForeverStatPotions(t *testing.T) {
	cases := []struct {
		potion proto.Potions
		itemID int32
		stat   stats.Stat
		amount float64
	}{
		{proto.Potions_MajorSpellblastingPotion, 250937, stats.SpellDamage, 47},
		{proto.Potions_MajorFrenzyPotion, 250943, stats.AttackPower, 80},
		{proto.Potions_MajorFrenzyPotion, 250943, stats.RangedAttackPower, 80},
	}
	for _, c := range cases {
		sim := NewSim(&proto.RaidSimRequest{
			SimOptions: &proto.SimOptions{RandomSeed: 100, Ruleset: proto.Ruleset_RulesetForever},
			Raid: &proto.Raid{Parties: []*proto.Party{{
				Players: []*proto.Player{{
					Name:      "Caster",
					Class:     proto.Class_ClassShaman,
					Level:     60,
					Consumes:  &proto.Consumes{DefaultPotion: c.potion},
					Buffs:     &proto.IndividualBuffs{},
					Spec:      &proto.Player_ElementalShaman{},
					Equipment: &proto.EquipmentSpec{},
				}},
				Buffs: &proto.PartyBuffs{},
			}}},
			Encounter: &proto.Encounter{
				Targets:  []*proto.Target{{Name: "target", Level: 63}},
				Duration: 180,
			},
		}, simsignals.CreateSignals())
		sim.Reset()

		character := sim.Raid.Parties[0].Players[0].GetCharacter()
		mcd := character.GetMajorCooldown(ActionID{ItemID: c.itemID})
		if mcd == nil {
			t.Fatalf("%s: no potion cooldown", c.potion)
		}
		before := character.GetStat(c.stat)
		mcd.Spell.Cast(sim, nil)
		if got := character.GetStat(c.stat) - before; got != c.amount {
			t.Errorf("%s: %s went up %.2f, want %.2f", c.potion, c.stat.StatName(), got, c.amount)
		}
	}
}

// A plain one-hand mace for the proc tests, so the core tests need no item database.
const testProcWeaponID = 999_001

func setupProcSim(t *testing.T, ruleset proto.Ruleset, consumes *proto.Consumes) (*Simulation, *Character) {
	t.Helper()
	if _, ok := ItemsByID[testProcWeaponID]; !ok {
		ItemsByID[testProcWeaponID] = Item{
			ID: testProcWeaponID, Name: "Test Mace", Type: proto.ItemType_ItemTypeWeapon,
			WeaponType: proto.WeaponType_WeaponTypeMace, HandType: proto.HandType_HandTypeOneHand,
			WeaponDamageMin: 50, WeaponDamageMax: 100, SwingSpeed: 2,
		}
		t.Cleanup(func() { delete(ItemsByID, testProcWeaponID) })
	}

	sim := NewSim(&proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: 100, Ruleset: ruleset},
		Raid: &proto.Raid{Parties: []*proto.Party{{
			Players: []*proto.Player{{
				Name:      "Caster",
				Class:     proto.Class_ClassShaman,
				Level:     60,
				Consumes:  consumes,
				Buffs:     &proto.IndividualBuffs{},
				Spec:      &proto.Player_ElementalShaman{},
				Equipment: &proto.EquipmentSpec{Items: []*proto.ItemSpec{{Id: testProcWeaponID}}},
			}},
			Buffs: &proto.PartyBuffs{},
		}}},
		Encounter: &proto.Encounter{
			Targets:  []*proto.Target{{Name: "target", Level: 60}},
			Duration: 180,
		},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].GetCharacter()
}

// Casts the proc spell many times and returns the lowest and highest damage of its
// normal hits (no crit, no partial resist). The caster has no spell power.
func procDamageRange(t *testing.T, sim *Simulation, spell *Spell) (float64, float64) {
	t.Helper()
	target := sim.GetTargetUnit(0)
	metrics := &spell.SpellMetrics()[target.UnitIndex]
	lo, hi := 1e9, 0.0
	hits := 0
	for i := 0; i < 4000; i++ {
		before := *metrics
		spell.Cast(sim, target)
		if metrics.Hits-before.Hits != 1 || metrics.Crits != before.Crits || metrics.ResistedHits != before.ResistedHits {
			continue
		}
		damage := metrics.TotalDamage - before.TotalDamage
		lo, hi = min(lo, damage), max(hi, damage)
		hits++
	}
	if hits < 1000 {
		t.Fatalf("%s: only %d normal hits", spell.ActionID, hits)
	}
	return lo, hi
}

// Forever's oil and Dragonbreath Chili procs at level 60, from client 1.60.1.70338
// (SpellEffect, SpellLevels) and wowhead's Forever tooltips: Shadow Bolt (350026) 63-71,
// Frostbolt (350025) 39-43, Dragonbreath Chili (15851) 61-69. Classic keeps 52-61, 33-38
// and a flat 60.
func TestForeverConsumeProcDamage(t *testing.T) {
	cases := []struct {
		name     string
		consumes *proto.Consumes
		spellID  int32
		ruleset  proto.Ruleset
		min, max float64
	}{
		{"Shadow Oil", &proto.Consumes{MainHandImbue: proto.WeaponImbue_ShadowOil}, 350026, proto.Ruleset_RulesetForever, 63, 71},
		{"Frost Oil", &proto.Consumes{MainHandImbue: proto.WeaponImbue_FrostOil}, 350025, proto.Ruleset_RulesetForever, 39, 43},
		{"Dragonbreath Chili", &proto.Consumes{DragonBreathChili: true}, 15851, proto.Ruleset_RulesetForever, 61, 69},
		{"Classic Shadow Oil", &proto.Consumes{MainHandImbue: proto.WeaponImbue_ShadowOil}, 1382, proto.Ruleset_RulesetClassic, 52, 61},
		{"Classic Frost Oil", &proto.Consumes{MainHandImbue: proto.WeaponImbue_FrostOil}, 1191, proto.Ruleset_RulesetClassic, 33, 38},
		{"Classic Dragonbreath Chili", &proto.Consumes{DragonBreathChili: true}, 15851, proto.Ruleset_RulesetClassic, 60, 60},
	}
	for _, c := range cases {
		sim, character := setupProcSim(t, c.ruleset, c.consumes)
		if character.Level != 60 {
			t.Fatalf("%s: caster is level %d", c.name, character.Level)
		}
		spell := character.GetSpell(ActionID{SpellID: c.spellID})
		if spell == nil {
			t.Fatalf("%s: no proc spell %d", c.name, c.spellID)
		}
		lo, hi := procDamageRange(t, sim, spell)
		// The rolls are continuous, so after thousands of hits they come within 0.5 of
		// each end.
		if lo < c.min-1e-6 || hi > c.max+1e-6 || lo > c.min+0.5 || hi < c.max-0.5 {
			t.Errorf("%s: hits did %.2f to %.2f, want %.0f to %.0f", c.name, lo, hi, c.min, c.max)
		}
	}
}

// Since the Dec 22 hotfix (client 71542; user ruling 2026-12-27, Forever's Warcraft Logs) Forever's
// Shadow Oil, Frost Oil and Dragonbreath Chili gain no spell power: with 1000 spell power their
// hits stay in the base range. Classic keeps the coefficients 0.56, 0.269 and 1.
func TestForeverConsumeProcsIgnoreSpellPower(t *testing.T) {
	cases := []struct {
		name        string
		consumes    *proto.Consumes
		spellID     int32
		ruleset     proto.Ruleset
		coefficient float64
		min, max    float64
	}{
		{"Shadow Oil", &proto.Consumes{MainHandImbue: proto.WeaponImbue_ShadowOil}, 350026, proto.Ruleset_RulesetForever, 0, 63, 71},
		{"Frost Oil", &proto.Consumes{MainHandImbue: proto.WeaponImbue_FrostOil}, 350025, proto.Ruleset_RulesetForever, 0, 39, 43},
		{"Dragonbreath Chili", &proto.Consumes{DragonBreathChili: true}, 15851, proto.Ruleset_RulesetForever, 0, 61, 69},
		{"Classic Shadow Oil", &proto.Consumes{MainHandImbue: proto.WeaponImbue_ShadowOil}, 1382, proto.Ruleset_RulesetClassic, 0.56, 52 + 560, 61 + 560},
		{"Classic Frost Oil", &proto.Consumes{MainHandImbue: proto.WeaponImbue_FrostOil}, 1191, proto.Ruleset_RulesetClassic, 0.269, 33 + 269, 38 + 269},
		{"Classic Dragonbreath Chili", &proto.Consumes{DragonBreathChili: true}, 15851, proto.Ruleset_RulesetClassic, 1, 1060, 1060},
	}
	for _, c := range cases {
		sim, character := setupProcSim(t, c.ruleset, c.consumes)
		character.AddStatDynamic(sim, stats.SpellPower, 1000)
		spell := character.GetSpell(ActionID{SpellID: c.spellID})
		if spell == nil {
			t.Fatalf("%s: no proc spell %d", c.name, c.spellID)
		}
		if spell.BonusCoefficient != c.coefficient {
			t.Errorf("%s: spell power coefficient %v, want %v", c.name, spell.BonusCoefficient, c.coefficient)
		}
		lo, hi := procDamageRange(t, sim, spell)
		if lo < c.min-1e-6 || hi > c.max+1e-6 || lo > c.min+0.5 || hi < c.max-0.5 {
			t.Errorf("%s: hits did %.2f to %.2f with 1000 spell power, want %.0f to %.0f", c.name, lo, hi, c.min, c.max)
		}
	}
}

// A level 60 shaman with the consumes, against targets copies of a level 63 boss, under Forever.
func newForeverConsumeSim(t *testing.T, consumes *proto.Consumes, encounter *proto.Encounter, targets int, profession proto.Profession) (*Simulation, *Character) {
	t.Helper()
	for range targets {
		encounter.Targets = append(encounter.Targets, &proto.Target{Name: "target", Level: 63})
	}
	if encounter.Duration == 0 {
		encounter.Duration = 180
	}
	sim := NewSim(&proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: 100, Ruleset: proto.Ruleset_RulesetForever},
		Raid: &proto.Raid{Parties: []*proto.Party{{
			Players: []*proto.Player{{
				Name:        "Caster",
				Class:       proto.Class_ClassShaman,
				Level:       60,
				Consumes:    consumes,
				Buffs:       &proto.IndividualBuffs{},
				Spec:        &proto.Player_ElementalShaman{},
				Equipment:   &proto.EquipmentSpec{},
				Profession1: profession,
			}},
			Buffs: &proto.PartyBuffs{},
		}}},
		Encounter: encounter,
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].GetCharacter()
}

// The natural flasks give 30 Stamina anywhere (client 1.60.1.70862), and their bonus only in a natural flask zone
// (spells 1293740 to 1293743).
func TestForeverNaturalFlasks(t *testing.T) {
	_, plain := newForeverConsumeSim(t, &proto.Consumes{}, &proto.Encounter{NaturalFlaskZone: true}, 1, proto.Profession_ProfessionUnknown)
	base := plain.GetStats()
	cases := []struct {
		flask proto.Flask
		want  stats.Stats
		haste float64
	}{
		{proto.Flask_FlaskOfNaturalAccuracy, stats.Stats{stats.MeleeHit: 2 * MeleeHitRatingPerHitChance, stats.SpellHit: 2 * SpellHitRatingPerHitChance}, 1},
		{proto.Flask_FlaskOfNaturalAggression, stats.Stats{stats.MeleeCrit: 2 * CritRatingPerCritChance, stats.SpellCrit: 2 * SpellCritRatingPerCritChance}, 1},
		{proto.Flask_FlaskOfNaturalPrecision, stats.Stats{stats.Expertise: 2 * ExpertiseRatingPerExpertiseChance}, 1},
		{proto.Flask_FlaskOfNaturalSwiftness, stats.Stats{}, 1.02},
	}
	for _, c := range cases {
		for _, zone := range []bool{true, false} {
			_, character := newForeverConsumeSim(t, &proto.Consumes{Flask: c.flask}, &proto.Encounter{NaturalFlaskZone: zone}, 1, proto.Profession_ProfessionUnknown)
			gained := character.GetStats().Subtract(base)
			if gained[stats.Stamina] < 30 {
				t.Errorf("%s (zone %v): %.1f Stamina, want at least 30", c.flask, zone, gained[stats.Stamina])
			}
			want, haste := c.want, c.haste
			if !zone {
				want, haste = stats.Stats{}, 1
			}
			for _, s := range []stats.Stat{stats.MeleeHit, stats.SpellHit, stats.MeleeCrit, stats.SpellCrit, stats.Expertise} {
				if gained[s] != want[s] {
					t.Errorf("%s (zone %v): %s went up %.2f, want %.2f", c.flask, zone, s.StatName(), gained[s], want[s])
				}
			}
			ps := character.PseudoStats
			if ps.MeleeSpeedMultiplier != haste || ps.RangedSpeedMultiplier != haste || ps.CastSpeedMultiplier != haste {
				t.Errorf("%s (zone %v): melee, ranged and cast speed x%.3f, x%.3f, x%.3f, want x%.2f", c.flask, zone,
					ps.MeleeSpeedMultiplier, ps.RangedSpeedMultiplier, ps.CastSpeedMultiplier, haste)
			}
		}
	}
}

// Forever's EZ-Thro Dark Bomb, EZ-Thro Thorium Grenade, Holy Hand Grenade and SAF-T Clever Dynamite
// need no Engineering, and roll 225 to 675 Fire, 300 to 500 Fire, 300 to 500 Holy and 340 to 460
// Fire on every enemy. The Engineering explosives still need the profession.
func TestForeverOpenExplosives(t *testing.T) {
	cases := []struct {
		explosive proto.Explosive
		actionID  ActionID
		school    SpellSchool
		min, max  float64
	}{
		{proto.Explosive_ExplosiveEZThroDarkBomb, EZThroDarkBombActionID, SpellSchoolFire, 225, 675},
		{proto.Explosive_ExplosiveEZThroThoriumGrenade, EZThroThoriumGrenadeActionID, SpellSchoolFire, 300, 500},
		{proto.Explosive_ExplosiveHolyHandGrenade, HolyHandGrenadeActionID, SpellSchoolHoly, 300, 500},
		{proto.Explosive_ExplosiveSAFTCleverDynamite, SAFTCleverDynamiteActionID, SpellSchoolFire, 340, 460},
	}
	for _, c := range cases {
		sim, character := newForeverConsumeSim(t, &proto.Consumes{FillerExplosive: c.explosive}, &proto.Encounter{}, 2, proto.Profession_ProfessionUnknown)
		mcd := character.GetMajorCooldown(c.actionID)
		if mcd == nil {
			t.Fatalf("%s: no cooldown without Engineering", c.explosive)
		}
		spell := mcd.Spell
		if spell.SpellSchool != c.school || spell.DefaultCast.CastTime != time.Second || spell.SharedCD.Duration != time.Minute {
			t.Errorf("%s: school %v, cast %v, shared cooldown %v; want %v, 1s, 1m", c.explosive, spell.SpellSchool, spell.DefaultCast.CastTime, spell.SharedCD.Duration, c.school)
		}
		spell.Flags |= SpellFlagIgnoreResists
		// Spell hit to land every throw (they roll it, TestForeverExplosivesRollSpellHit).
		character.AddStatsDynamic(sim, stats.Stats{stats.SpellHit: 100 * SpellHitRatingPerHitChance})
		// Targets that can be stunned, below a raid boss's level (TestForeverStunExplosivesOnBosses).
		for i := range 2 {
			sim.GetTargetUnit(int32(i)).StunImmune = false
		}
		lo, hi := 1e9, 0.0
		for range 2000 {
			before := spell.SpellMetrics()[0]
			spell.ApplyEffects(sim, sim.GetTargetUnit(0), spell)
			after := spell.SpellMetrics()[0]
			if after.Hits == before.Hits+1 && after.Crits == before.Crits {
				d := after.TotalDamage - before.TotalDamage
				lo, hi = min(lo, d), max(hi, d)
			}
		}
		for i := range 2 {
			if got := spell.SpellMetrics()[i].Hits; got < 1900 {
				t.Errorf("%s: target %d was hit %d times in 2000", c.explosive, i, got)
			}
		}
		if lo < c.min-1e-6 || hi > c.max+1e-6 || lo > c.min+(c.max-c.min)*0.01 || hi < c.max-(c.max-c.min)*0.01 {
			t.Errorf("%s: %.1f to %.1f, want %.0f to %.0f", c.explosive, lo, hi, c.min, c.max)
		}
	}

	_, engineerless := newForeverConsumeSim(t, &proto.Consumes{FillerExplosive: proto.Explosive_ExplosiveGoblinLandMine}, &proto.Encounter{}, 1, proto.Profession_ProfessionUnknown)
	if engineerless.GetMajorCooldown(GoblinLandMineActionID) != nil {
		t.Errorf("Goblin Land Mine without Engineering")
	}
}

// EV-0088: throwing an explosive leaves the melee swing timer running, and an explosive whose row
// states the stun mechanic (the Thorium Grenades, EZ-Thro Dark Bomb) misses a raid boss in full,
// its damage included, while one with no mechanic (Holy Hand Grenade, dynamite) hits it.
func TestForeverStunExplosivesOnBosses(t *testing.T) {
	cases := []struct {
		explosive  proto.Explosive
		actionID   ActionID
		profession proto.Profession
		stun       bool
	}{
		{proto.Explosive_ExplosiveEZThroDarkBomb, EZThroDarkBombActionID, proto.Profession_ProfessionUnknown, true},
		{proto.Explosive_ExplosiveEZThroThoriumGrenade, EZThroThoriumGrenadeActionID, proto.Profession_ProfessionUnknown, true},
		{proto.Explosive_ExplosiveThoriumGrenade, ThoriumGrenadeActionID, proto.Profession_Engineering, true},
		{proto.Explosive_ExplosiveHolyHandGrenade, HolyHandGrenadeActionID, proto.Profession_ProfessionUnknown, false},
		{proto.Explosive_ExplosiveSAFTCleverDynamite, SAFTCleverDynamiteActionID, proto.Profession_ProfessionUnknown, false},
		{proto.Explosive_ExplosiveDenseDynamite, DenseDynamiteActionID, proto.Profession_Engineering, false},
	}
	for _, c := range cases {
		sim, character := newForeverConsumeSim(t, &proto.Consumes{FillerExplosive: c.explosive}, &proto.Encounter{}, 1, c.profession)
		boss := sim.GetTargetUnit(0)
		if !boss.StunImmune {
			t.Fatalf("a level %d target is not stun-immune", boss.Level)
		}
		mcd := character.GetMajorCooldown(c.actionID)
		if mcd == nil {
			t.Fatalf("%s: no cooldown", c.explosive)
		}
		spell := mcd.Spell
		if spell.resetsSwingOnCast(sim) {
			t.Errorf("%s: its cast resets the swing timer", c.explosive)
		}
		for range 100 {
			spell.ApplyEffects(sim, boss, spell)
		}
		m := spell.SpellMetrics()[0]
		if c.stun && (m.TotalDamage != 0 || m.Misses != 100) {
			t.Errorf("%s: %.0f damage and %d misses in 100 throws on a boss, want none and 100", c.explosive, m.TotalDamage, m.Misses)
		}
		if !c.stun && m.TotalDamage == 0 {
			t.Errorf("%s: no damage on a boss", c.explosive)
		}
	}
}

// Under Forever the explosives roll our spell hit: 17% misses on a level 63 boss with none.
func TestForeverExplosivesRollSpellHit(t *testing.T) {
	consumes := &proto.Consumes{SapperExplosive: proto.SapperExplosive_SapperGoblinSapper, FillerExplosive: proto.Explosive_ExplosiveDenseDynamite}
	sim, character := newForeverConsumeSim(t, consumes, &proto.Encounter{}, 1, proto.Profession_Engineering)
	boss := sim.GetTargetUnit(0)
	for _, actionID := range []ActionID{SapperActionID, DenseDynamiteActionID} {
		mcd := character.GetMajorCooldown(actionID)
		if mcd == nil {
			t.Fatalf("%v: no cooldown", actionID)
		}
		table := character.AttackTables[boss.UnitIndex][mcd.Spell.CastType]
		if got := mcd.Spell.SpellChanceToMiss(table); math.Abs(got-0.17) > 1e-9 {
			t.Errorf("%v: misses %.1f%% on a level 63 boss at 0%% spell hit, want 17%%", actionID, 100*got)
		}
	}
}

// The Goblin Sapper Charge (13241) hits within 10 yd of its user and the Goblin Land Mine's
// Detonation (4043) within 10 yd of the mine, laid at the user's feet, so neither is used from
// further away. The thrown EZ-Thro Dark Bomb reaches the target from range.
func TestForeverExplosiveReach(t *testing.T) {
	cases := []struct {
		consumes *proto.Consumes
		actionID ActionID
		reach    float64
	}{
		{&proto.Consumes{SapperExplosive: proto.SapperExplosive_SapperGoblinSapper}, SapperActionID, 10},
		{&proto.Consumes{FillerExplosive: proto.Explosive_ExplosiveGoblinLandMine}, GoblinLandMineActionID, 10},
		{&proto.Consumes{FillerExplosive: proto.Explosive_ExplosiveEZThroDarkBomb}, EZThroDarkBombActionID, 30},
	}
	for _, c := range cases {
		sim, character := newForeverConsumeSim(t, c.consumes, &proto.Encounter{}, 1, proto.Profession_Engineering)
		mcd := character.GetMajorCooldown(c.actionID)
		if mcd == nil {
			t.Fatalf("%v: no cooldown", c.actionID)
		}
		target := sim.GetTargetUnit(0)
		character.DistanceFromTarget = c.reach + 0.5
		if c.reach < 30 && mcd.Spell.CanCast(sim, target) {
			t.Errorf("%v: usable from %.1f yd", c.actionID, character.DistanceFromTarget)
		}
		character.DistanceFromTarget = c.reach
		if !mcd.Spell.CanCast(sim, target) {
			t.Errorf("%v: not usable from %.0f yd", c.actionID, c.reach)
		}
	}
}

// Laying the Goblin Land Mine (4100) is instant and off the GCD, and the mine goes off 13.4 sec
// later on every enemy near it, never in a fight that ends first. Dynamite keeps its 1 sec cast.
func TestGoblinLandMineFuse(t *testing.T) {
	for _, c := range []struct {
		secs float64
		hits int32
	}{{180, 1}, {14, 1}, {13, 0}} {
		mine := &proto.Consumes{FillerExplosive: proto.Explosive_ExplosiveGoblinLandMine}
		sim, character := newForeverConsumeSim(t, mine, &proto.Encounter{Duration: c.secs}, 2, proto.Profession_Engineering)
		character.AddStatsDynamic(sim, stats.Stats{stats.SpellHit: 100 * SpellHitRatingPerHitChance})
		spell := character.GetMajorCooldown(GoblinLandMineActionID).Spell
		spell.Flags |= SpellFlagIgnoreResists
		if spell.DefaultCast.CastTime != 0 || spell.DefaultCast.GCD != 0 || spell.SharedCD.Duration != time.Minute {
			t.Errorf("cast %v, GCD %v, shared cooldown %v; want instant off the GCD, 1m", spell.DefaultCast.CastTime, spell.DefaultCast.GCD, spell.SharedCD.Duration)
		}
		if !spell.Cast(sim, sim.GetTargetUnit(0)) {
			t.Fatal("the mine can't be laid")
		}
		laid := sim.CurrentTime
		landed := func(i int) int32 { m := spell.SpellMetrics()[i]; return m.Hits + m.Crits }
		for sim.CurrentTime < laid+20*time.Second && !sim.Step() {
			if at := sim.CurrentTime - laid; at < goblinLandMineFuse && landed(0) != 0 {
				t.Fatalf("it went off %v after it was laid, want %v", at, goblinLandMineFuse)
			}
		}
		for i := range 2 {
			if got := landed(i); got != c.hits {
				t.Errorf("a %gs fight: enemy %d was hit %d times, want %d", c.secs, i, got, c.hits)
			}
		}
	}
}

// Oil of Immolation (8956) is used off the GCD on its own 3 sec cooldown. Its Fire Shield hits every
// enemy within 5 yd for 50 Fire every 3 sec, 5 times in its 15 sec, and is used again only once it
// ends. The hits roll our spell hit.
func TestForeverOilOfImmolation(t *testing.T) {
	oil := &proto.Consumes{MiscConsumes: &proto.MiscConsumes{OilOfImmolation: true}}
	sim, character := newForeverConsumeSim(t, oil, &proto.Encounter{Duration: 600}, 2, proto.Profession_ProfessionUnknown)
	mcd := character.GetMajorCooldown(OilOfImmolationActionID)
	if mcd == nil {
		t.Fatalf("no Oil of Immolation cooldown")
	}
	spell := mcd.Spell
	if spell.DefaultCast.GCD != 0 || spell.DefaultCast.CastTime != 0 || spell.CD.Duration != time.Second*3 || spell.SharedCD.Timer != nil {
		t.Errorf("GCD %v, cast %v, cooldown %v, shared cooldown %v; want instant off the GCD, 3s, none",
			spell.DefaultCast.GCD, spell.DefaultCast.CastTime, spell.CD.Duration, spell.SharedCD.Timer != nil)
	}
	hit := character.GetSpell(ActionID{SpellID: 11351})
	hit.Flags |= SpellFlagIgnoreResists

	// The hits roll our spell hit against the boss: 17% at level 63 with none, 12% with 5%.
	table := character.AttackTables[sim.GetTargetUnit(0).UnitIndex][hit.CastType]
	if got := hit.SpellChanceToMiss(table); math.Abs(got-0.17) > 1e-9 {
		t.Errorf("misses %.1f%% on a level 63 boss at 0%% spell hit, want 17%%", 100*got)
	}
	character.AddStatsDynamic(sim, stats.Stats{stats.SpellHit: 5 * SpellHitRatingPerHitChance})
	if got := hit.SpellChanceToMiss(table); math.Abs(got-0.12) > 1e-9 {
		t.Errorf("misses %.1f%% on a level 63 boss at 5%% spell hit, want 12%%", 100*got)
	}

	// Every hit lands and none crits, so each is 50 (the target has no fire resistance).
	character.AddStatsDynamic(sim, stats.Stats{stats.SpellHit: 95 * SpellHitRatingPerHitChance, stats.SpellCrit: -100 * SpellCritRatingPerCritChance})

	runUntil := func(at time.Duration) {
		for len(sim.pendingActions) > 0 && sim.pendingActions[len(sim.pendingActions)-1].NextActionAt <= at {
			if sim.Step() {
				break
			}
		}
	}
	character.DistanceFromTarget = oilOfImmolationRadius
	if !mcd.shouldActivateHelper(sim, character) || !spell.Cast(sim, sim.GetTargetUnit(0)) {
		t.Fatalf("could not be used")
	}
	start := sim.CurrentTime
	if mcd.shouldActivateHelper(sim, character) {
		t.Errorf("wants to be used again while Fire Shield is up")
	}
	runUntil(start + time.Second*15)
	for i := range 2 {
		if m := hit.SpellMetrics()[i]; m.Hits != 5 || m.TotalDamage != 250 {
			t.Errorf("target %d: %d hits for %.1f in 15s, want 5 for 250", i, m.Hits, m.TotalDamage)
		}
	}
	if spell.AOEDot().IsActive() || !mcd.shouldActivateHelper(sim, character) {
		t.Errorf("Fire Shield still up after 15s, or the oil isn't wanted again")
	}

	// Out of reach the aura runs, but hits no one.
	character.DistanceFromTarget = oilOfImmolationRadius + 1
	spell.Cast(sim, sim.GetTargetUnit(0))
	runUntil(sim.CurrentTime + time.Second*15)
	if m := hit.SpellMetrics()[0]; m.Hits != 5 {
		t.Errorf("hit %d times from %.0f yd, want no more than the 5 from before", m.Hits, character.DistanceFromTarget)
	}

}

// Dragonfire Potion (1252554) lands 1 sec after use on every enemy: 280 Fire, then 35 every 2 sec
// for 8 sec, and never misses or crits (the row's Can't Crit). It reaches 12 yd. Caustic Smog Potion's cloud (1252543) lands
// after the missile's flight, at least 1.5 sec, and ticks 31 to 35 a second for 12 sec on every
// enemy. Neither row can crit (Can't Crit), hit or tick. Both share the potion cooldown.
func TestForeverOffensivePotions(t *testing.T) {
	cases := []struct {
		potion       proto.Potions
		itemID       int32
		lands        time.Duration
		reach        float64
		hit          float64
		ticks        int32
		tickMin, max float64
	}{
		{proto.Potions_DragonfirePotion, 250953, time.Second, 12, 280, 4, 35, 35},
		{proto.Potions_CausticSmogPotion, 250951, time.Millisecond * 1500, 20, 0, 12, 31, 35},
	}
	for _, c := range cases {
		sim, character := newForeverConsumeSim(t, &proto.Consumes{DefaultPotion: c.potion}, &proto.Encounter{Duration: 600}, 3, proto.Profession_ProfessionUnknown)
		mcd := character.GetMajorCooldown(ActionID{ItemID: c.itemID})
		if mcd == nil {
			t.Fatalf("%s: no potion cooldown", c.potion)
		}
		spell := mcd.Spell
		spell.Flags |= SpellFlagIgnoreResists
		// No hit and every crit: neither potion misses or crits.
		character.AddStatsDynamic(sim, stats.Stats{stats.SpellHit: -100 * SpellHitRatingPerHitChance, stats.SpellCrit: 100 * SpellCritRatingPerCritChance})

		character.DistanceFromTarget = c.reach + 1
		if spell.CanCast(sim, sim.GetTargetUnit(0)) {
			t.Errorf("%s: usable from %.0f yd", c.potion, character.DistanceFromTarget)
		}
		character.DistanceFromTarget = 5
		if !spell.Cast(sim, sim.GetTargetUnit(0)) {
			t.Fatalf("%s: could not be used", c.potion)
		}
		if spell.CanCast(sim, sim.GetTargetUnit(0)) {
			t.Errorf("%s: usable again at once", c.potion)
		}
		start := sim.CurrentTime
		runUntil := func(at time.Duration) {
			for len(sim.pendingActions) > 0 && sim.pendingActions[len(sim.pendingActions)-1].NextActionAt <= at {
				if sim.Step() {
					break
				}
			}
		}
		runUntil(start + c.lands - time.Millisecond)
		for i := range 3 {
			if spell.SpellMetrics()[i].TotalDamage != 0 || spell.Dot(sim.GetTargetUnit(int32(i))).IsActive() {
				t.Errorf("%s: target %d took damage before %v", c.potion, i, c.lands)
			}
		}
		runUntil(start + c.lands + time.Second*13)
		for i := range 3 {
			m := spell.SpellMetrics()[i]
			if m.Misses != 0 || m.Ticks != c.ticks {
				t.Errorf("%s: target %d took %d ticks and %d misses, want %d ticks", c.potion, i, m.Ticks, m.Misses, c.ticks)
			}
			if got := m.TotalDamage - m.TotalTickDamage; got != c.hit {
				t.Errorf("%s: target %d took %.1f from the hit, want %.0f", c.potion, i, got, c.hit)
			}
			if m.TotalTickDamage < float64(c.ticks)*c.tickMin || m.TotalTickDamage > float64(c.ticks)*c.max {
				t.Errorf("%s: target %d took %.1f over time, want %d ticks of %.0f to %.0f", c.potion, i, m.TotalTickDamage, c.ticks, c.tickMin, c.max)
			}
		}
	}
}

// Arcane Intellect and Divine Spirit overwrite the elixirs of their stat (wowsims/forever EV-0185, an
// in-game sheet check): under Arcane Brilliance's 31 and Divine Spirit's 40, Elixir of Greater
// Intellect, Elixir of Cunning's Intellect and Elixir of Sages' Spirit add nothing, while Sages' crit
// and Cunning's Agility count in full. Below the buff's rank an elixir adds what it gives above it.
func TestForeverElixirUnderRaidBuffs(t *testing.T) {
	crit := stats.Stats{stats.MeleeCrit: 2 * CritRatingPerCritChance, stats.SpellCrit: 2 * SpellCritRatingPerCritChance}
	raidBuffs := &proto.RaidBuffs{ArcaneBrilliance: true, DivineSpirit: true}
	consumes := &proto.Consumes{IntellectElixir: proto.IntellectElixir_ElixirOfGreaterIntellect,
		SpiritElixir: proto.SpiritElixir_ElixirOfSages, AgilityElixir: proto.AgilityElixir_ElixirOfCunning}
	character := foreverTestCharacter()
	applyPhysicalBuffConsumes(character, consumes)
	applySpellBuffConsumes(character, consumes, raidBuffs)
	applyForeverElixirCrit(character, consumes)
	expectStats(t, "level 60 under Arcane Brilliance and Divine Spirit", character.GetStats(), crit.Add(stats.Stats{stats.Agility: 25}))

	// Level 50: Arcane Intellect rank 4's 22 and Divine Spirit rank 3's 33.
	character = foreverTestCharacter()
	character.Level = 50
	applySpellBuffConsumes(character, consumes, raidBuffs)
	expectStats(t, "level 50 under Arcane Brilliance and Divine Spirit", character.GetStats(), stats.Stats{stats.Intellect: 25 - 22})

	// Classic keeps stacking them with the raid buffs (Cunning's Intellect and Greater Intellect's
	// still count once, as two elixirs of one stat).
	character = &Character{Unit: Unit{Env: &Environment{Ruleset: proto.Ruleset_RulesetClassic}, Level: 60}}
	applySpellBuffConsumes(character, consumes, raidBuffs)
	expectStats(t, "Classic", character.GetStats(), stats.Stats{stats.Intellect: 25, stats.Spirit: 25})
}

// Elixir of Minor Force adds 1 physical damage, but not on top of Bogling Root (same aura).
func TestForceElixirNotWithBoglingRoot(t *testing.T) {
	for _, c := range []struct {
		name     string
		consumes *proto.Consumes
		want     float64
	}{
		{"Minor Force", &proto.Consumes{ForceElixir: proto.ForceElixir_ElixirOfMinorForce}, 1},
		{"Bogling Root", &proto.Consumes{MiscConsumes: &proto.MiscConsumes{BoglingRoot: true}}, 1},
		{"both", &proto.Consumes{ForceElixir: proto.ForceElixir_ElixirOfMinorForce, MiscConsumes: &proto.MiscConsumes{BoglingRoot: true}}, 1},
	} {
		character := &Character{}
		character.PseudoStats = stats.NewPseudoStats()
		applyMiscConsumes(character, c.consumes.MiscConsumes)
		applyForceElixir(character, c.consumes)
		if got := character.PseudoStats.BonusPhysicalDamage; got != c.want {
			t.Errorf("%s: BonusPhysicalDamage %v, want %v", c.name, got, c.want)
		}
	}
}

// HR1: Flask of Supreme Power is spell damage only (spell 17628: aura 13 150, no aura 135), and a
// wizard oil gives N damage and, under Forever, N healing once (25109/25110/25111/25113: aura 13 N
// and aura 135 N; client 1.60.1.71346). Damage power is SpellPower + SpellDamage and healing power
// SpellPower + HealingPower (spell_result.go).
func TestForeverFlaskAndWizardOilPowers(t *testing.T) {
	damage := func(s stats.Stats) float64 { return s[stats.SpellPower] + s[stats.SpellDamage] }
	healing := func(s stats.Stats) float64 { return s[stats.SpellPower] + s[stats.HealingPower] }

	character := foreverTestCharacter()
	applyFlaskConsumes(character, &proto.Consumes{Flask: proto.Flask_FlaskOfSupremePower})
	if got := character.GetStats(); damage(got) != 150 || healing(got) != 0 {
		t.Errorf("Flask of Supreme Power: damage %.0f, healing %.0f; want 150, 0", damage(got), healing(got))
	}

	classic := &Environment{Ruleset: proto.Ruleset_RulesetClassic}
	for _, c := range []struct {
		imbue proto.WeaponImbue
		n     float64
	}{
		{proto.WeaponImbue_MinorWizardOil, 8},
		{proto.WeaponImbue_LesserWizardOil, 16},
		{proto.WeaponImbue_WizardOil, 24},
		{proto.WeaponImbue_BrilliantWizardOil, 36},
	} {
		got := imbueStats(foreverTestCharacter().Env, c.imbue)
		if damage(got) != c.n || healing(got) != c.n {
			t.Errorf("Forever %s: damage %.0f, healing %.0f; want %.0f, %.0f", c.imbue, damage(got), healing(got), c.n, c.n)
		}
		if got := imbueStats(classic, c.imbue); damage(got) != c.n || healing(got) != 0 {
			t.Errorf("Classic %s: damage %.0f, healing %.0f; want %.0f, 0", c.imbue, damage(got), healing(got), c.n)
		}
	}
}

// HS2: a Demonic Rune costs 600 to 1000 life (spell 16666 effect 2: SCHOOL_DAMAGE on the caster,
// base points 800, variance 0.5; client 1.60.1.71346), only where health is kept, and is taken only
// while its top cost leaves half our health, so it never kills us.
func TestForeverDemonicRuneLifeCost(t *testing.T) {
	rune := ActionID{ItemID: 12662}
	consumes := &proto.Consumes{DefaultConjured: proto.Conjured_ConjuredDemonicRune}

	sim, character := newForeverConsumeSim(t, consumes, &proto.Encounter{TrackHealth: true}, 1, proto.Profession_ProfessionUnknown)
	mcd := character.GetMajorCooldown(rune)
	if mcd == nil {
		t.Fatal("no Demonic Rune cooldown")
	}
	manaMetrics := character.NewManaMetrics(ActionID{OtherID: proto.OtherAction_OtherActionNone})
	healthMetrics := character.NewHealthMetrics(ActionID{OtherID: proto.OtherAction_OtherActionNone})
	character.SpendMana(sim, character.CurrentMana(), manaMetrics)
	maxHealth := character.MaxHealth()
	setHealth := func(h float64) {
		character.GainHealth(sim, maxHealth, healthMetrics)
		if h < maxHealth {
			character.PayHealthCost(sim, maxHealth-h)
		}
	}

	if !mcd.ShouldActivate(sim, character) {
		t.Fatal("not taken at full health and no mana")
	}
	floor := demonicRuneHealthFloor * maxHealth
	setHealth(floor + 999)
	if mcd.ShouldActivate(sim, character) {
		t.Errorf("taken at %.0f health of %.0f, where 1000 would leave under half", floor+999, maxHealth)
	}
	setHealth(floor + 1000)
	if !mcd.ShouldActivate(sim, character) {
		t.Errorf("not taken at %.0f health of %.0f", floor+1000, maxHealth)
	}
	setHealth(900)
	if mcd.ShouldActivate(sim, character) {
		t.Errorf("taken at 900 health, where it can kill")
	}

	lo, hi := 1e9, 0.0
	for range 2000 {
		setHealth(maxHealth)
		mcd.Spell.ApplyEffects(sim, &character.Unit, mcd.Spell)
		cost := maxHealth - character.CurrentHealth()
		lo, hi = min(lo, cost), max(hi, cost)
	}
	if lo < 600-1e-6 || hi > 1000+1e-6 || lo > 604 || hi < 996 {
		t.Errorf("life cost %.1f to %.1f, want 600 to 1000", lo, hi)
	}
	if character.Metrics.Died {
		t.Error("the rune killed its user")
	}

	// A DPS sim keeps no health for a player who doesn't tank: no cost, and no roll for it.
	sim, character = newForeverConsumeSim(t, consumes, &proto.Encounter{}, 1, proto.Profession_ProfessionUnknown)
	mcd = character.GetMajorCooldown(rune)
	character.SpendMana(sim, character.CurrentMana(), manaMetrics)
	before := character.CurrentHealth()
	mcd.Spell.ApplyEffects(sim, &character.Unit, mcd.Spell)
	if got := character.CurrentHealth(); got != before {
		t.Errorf("untracked health moved %.0f -> %.0f", before, got)
	}
}
