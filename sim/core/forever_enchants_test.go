//go:build with_db

package core

import (
	"encoding/json"
	"math"
	"os"
	"regexp"
	"strconv"
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
)

// Forever's Enchanting 300 enchants and Rugged armor kits, from client 1.60.1.70338
// (SpellItemEnchantment), as the sim reads them from the database.
func TestForeverHighLevelEnchants(t *testing.T) {
	cases := []struct {
		effectID int32
		name     string
		want     stats.Stats
	}{
		{1219580, "2H Spellblasting", stats.Stats{stats.SpellPower: 65}},
		{1248607, "2H Mighty Spell Power", stats.Stats{stats.SpellPower: 55}},
		{1220624, "Bracer Greater Spellpower", stats.Stats{stats.SpellPower: 16}},
		{1248661, "Bracer Superior Intellect", stats.Stats{stats.Intellect: 9}},
		{1248599, "Bracer Superior Agility", stats.Stats{stats.Agility: 9}},
		{1248668, "2H Strength", stats.Stats{stats.Strength: 25}},
		{1213622, "Gloves Holy Power", stats.Stats{stats.HolyPower: 20}},
		{1213626, "Gloves Arcane Power", stats.Stats{stats.ArcanePower: 20}},
		{1248645, "Gloves Natural Power", stats.Stats{stats.NaturePower: 20}},
		{1248640, "Gloves Superior Strength", stats.Stats{stats.Strength: 15}},
		{1219587, "Cloak Agility", stats.Stats{stats.Agility: 5}},
		{1219579, "Off-Hand Wisdom", stats.Stats{stats.Intellect: 6, stats.Spirit: 5}},
		{1254966, "Mystic Rugged Armor Kit", stats.Stats{stats.SpellPower: 6, stats.BonusArmor: 40}},
		{1254965, "Forceful Rugged Armor Kit", stats.Stats{stats.AttackPower: 10, stats.RangedAttackPower: 10, stats.BonusArmor: 40}},
		{1843, "Rugged Armor Kit", stats.Stats{stats.Stamina: 5, stats.BonusArmor: 40}},
	}
	for _, c := range cases {
		enchant, ok := EnchantsByEffectID[c.effectID]
		if !ok {
			t.Errorf("%s: no enchant with effect ID %d", c.name, c.effectID)
			continue
		}
		expectStats(t, c.name, enchant.Stats, c.want)
	}
}

// Every enchant with attack speed hastes ranged unless the client's spell is melee haste alone:
// meleeOnlyHasteEnchants must hold exactly those whose spell has no ranged haste aura, 140
// (A_MOD_RANGED_HASTE) or 342 (melee and ranged), in the client's enchants (forever_enchants.json).
func TestMeleeOnlyHasteEnchants(t *testing.T) {
	raw, err := os.ReadFile("../../assets/db_inputs/forever_enchants.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Enchants map[string]struct {
			Enchant int32    `json:"enchant"`
			Other   []string `json:"other"`
		} `json:"enchants"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	auraRe := regexp.MustCompile(`aura (\d+)`)
	auras := map[int32][]int{}
	for _, e := range file.Enchants {
		for _, o := range e.Other {
			if m := auraRe.FindStringSubmatch(o); m != nil {
				aura, _ := strconv.Atoi(m[1])
				auras[e.Enchant] = append(auras[e.Enchant], aura)
			}
		}
	}
	checked := 0
	for id, enchant := range EnchantsByEffectID {
		if enchant.Stats[stats.MeleeHaste] == 0 {
			continue
		}
		checked++
		list, ok := auras[id]
		if !ok {
			t.Errorf("haste enchant %d is not in forever_enchants.json", id)
			continue
		}
		ranged := false
		for _, aura := range list {
			ranged = ranged || aura == 140 || aura == 342
		}
		if meleeOnlyHasteEnchants[id] == ranged {
			t.Errorf("haste enchant %d has auras %v: melee only %v, want %v", id, list, meleeOnlyHasteEnchants[id], !ranged)
		}
	}
	if checked == 0 {
		t.Error("no haste enchant in the database")
	}
}

// Arcanum of Rapidity (2543) and Minor Haste (931) each give 1% attack, ranged and cast speed, and
// the two multiply (user ruling 2026-12-27; Warcraft Logs rank 10 Frostbolt casts 2505 ms bare, 2479
// with the Arcanum, 2456 with both).
func TestForeverHasteEnchantsCastSpeed(t *testing.T) {
	speeds := func(head, hands int32) (float64, float64, float64) {
		// Netherwind Crown and Netherwind Gloves.
		equipment := &proto.EquipmentSpec{Items: make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)}
		for i := range equipment.Items {
			equipment.Items[i] = &proto.ItemSpec{}
		}
		equipment.Items[proto.ItemSlot_ItemSlotHead] = &proto.ItemSpec{Id: 16914, Enchant: head}
		equipment.Items[proto.ItemSlot_ItemSlotHands] = &proto.ItemSpec{Id: 16913, Enchant: hands}
		sim := NewSim(&proto.RaidSimRequest{
			SimOptions: &proto.SimOptions{RandomSeed: 100, Ruleset: proto.Ruleset_RulesetForever},
			Raid: &proto.Raid{Parties: []*proto.Party{{
				Players: []*proto.Player{{
					Name:      "Caster",
					Class:     proto.Class_ClassShaman,
					Level:     60,
					Buffs:     &proto.IndividualBuffs{},
					Spec:      &proto.Player_ElementalShaman{},
					Consumes:  &proto.Consumes{},
					Equipment: equipment,
				}},
				Buffs: &proto.PartyBuffs{},
			}}},
			Encounter: &proto.Encounter{Duration: 180, Targets: []*proto.Target{{Name: "target", Level: 63}}},
		}, simsignals.CreateSignals())
		sim.Reset()
		ps := sim.Raid.Parties[0].Players[0].GetCharacter().PseudoStats
		return ps.MeleeSpeedMultiplier, ps.RangedSpeedMultiplier, ps.CastSpeedMultiplier
	}
	cases := []struct {
		name        string
		head, hands int32
		want        float64
	}{
		{"none", 0, 0, 1},
		{"Arcanum of Rapidity", 2543, 0, 1.01},
		{"Minor Haste", 0, 931, 1.01},
		{"both", 2543, 931, 1.01 * 1.01},
	}
	for _, c := range cases {
		melee, ranged, cast := speeds(c.head, c.hands)
		for _, got := range []float64{melee, ranged, cast} {
			if math.Abs(got-c.want) > 1e-9 {
				t.Errorf("%s: melee, ranged and cast speed x%.4f, x%.4f, x%.4f, want x%.4f", c.name, melee, ranged, cast, c.want)
				break
			}
		}
	}
}
