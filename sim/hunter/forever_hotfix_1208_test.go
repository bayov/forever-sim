package hunter

import (
	"math"
	"testing"
	"time"
)

// Blizzard's hotfixes of 2026-12-08 and the server hotfix rows of build 71346 (wago.tools).

// Hunter Pet Scaling (415429), SpellEffect 1377932: aura 344 at -20, the pet's auto attacks only, -17 since
// push 114915.
func TestForeverHotfix20261208PetAutoAttack(t *testing.T) {
	_, hunter := newHunterSim(t, "", nil)
	if hunter.pet == nil {
		t.Fatal("no pet")
	}
	// Cobra Reflexes scales the faster swing's hit back up by its 30% (pet.go)
	want := 0.83
	if hunter.Options.CobraReflexes {
		want *= 1.3
	}
	if got := hunter.pet.AutoAttacks.MHAuto().DamageMultiplier; math.Abs(got-want) > 1e-9 {
		t.Errorf("pet auto attack damage multiplier %v, want %v", got, want)
	}
	for _, spell := range hunter.pet.Spellbook {
		if spell != hunter.pet.AutoAttacks.MHAuto() && spell.DamageMultiplier != 1 && spell.DamageMultiplier != 0 {
			t.Errorf("pet ability %v has damage multiplier %v, want the auto attack's cut to leave it", spell.ActionID, spell.DamageMultiplier)
		}
	}
}

// Wildstalker Armor 5-piece, SpellEffect 1326293 (push 114860): Strider Kick's cooldown is 1 sec
// shorter too.
func TestForeverHotfix20261208WildstalkerStriderKick(t *testing.T) {
	sim, hunter, _ := newWeaveSim(t, "level60_phase1_synthetic_survival", SurvivalTalents, 5)
	if hunter.StriderKick == nil {
		t.Fatal("no Strider Kick")
	}
	before := hunter.StriderKick.CD.Duration
	wildstalkerArmorBonuses[5](sim.Raid.Parties[0].Players[0])
	if got := hunter.StriderKick.CD.Duration; got != before-time.Second {
		t.Errorf("Strider Kick cooldown %v with the 5-piece, want %v", got, before-time.Second)
	}
}
