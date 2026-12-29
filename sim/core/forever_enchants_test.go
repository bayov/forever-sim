//go:build with_db

package core

import (
	"encoding/json"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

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
		// Forever's +10, apart from the +7 boots and bracer enchants that keep effects 1887
		// and 927.
		{20012, "Gloves Greater Agility", stats.Stats{stats.Agility: 10}},
		{20013, "Gloves Greater Strength", stats.Stats{stats.Strength: 10}},
		{1887, "Boots Greater Agility", stats.Stats{stats.Agility: 7}},
		{927, "Bracer Greater Strength", stats.Stats{stats.Strength: 7}},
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

// Every enchant whose client spell has aura 65 (A_MOD_CASTING_SPEED_NOT_STACK) gives casting
// speed, its SpellHaste, and no other enchant does: Arcanum of Rapidity (2543) and Minor Haste
// (931) at 1% (forever_enchants.json). applyEquipment multiplies them with every other casting
// speed (TestCastingHasteStacks in sim/hunter).
func TestCastingHasteEnchants(t *testing.T) {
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
	casting := map[int32]bool{}
	for _, e := range file.Enchants {
		for _, o := range e.Other {
			if strings.HasSuffix(o, " aura 65") {
				casting[e.Enchant] = true
			}
		}
	}
	for _, id := range []int32{931, 2543} {
		if !casting[id] {
			t.Errorf("enchant %d has no aura 65 in forever_enchants.json", id)
		}
	}
	for id, enchant := range EnchantsByEffectID {
		got := enchant.Stats[stats.SpellHaste]
		if casting[id] && got != 1 {
			t.Errorf("enchant %d casts an aura 65 spell but gives %.1f%% casting speed, want 1%%", id, got)
		}
		if !casting[id] && got != 0 {
			t.Errorf("enchant %d gives %.1f%% casting speed with no aura 65", id, got)
		}
	}
}
