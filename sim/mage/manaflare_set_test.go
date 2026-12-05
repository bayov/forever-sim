package mage

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
)

// The Manaflare Regalia 5 piece as client 71309 redesigned it (1301488, finding
// mechanics-20261205-3): Arcane Power -60 sec, one more Combustion charge, Fingers of Frost +5%.

func manaflareFive(mage *Mage) {
	manaflareRegaliaBonuses[5](mage)
}

func TestManaflareRegaliaFiveArcanePower(t *testing.T) {
	_, mage := newMageSim(t, "050205203100301531")
	ap := mage.GetSpell(core.ActionID{SpellID: 12042})
	if ap == nil || ap.CD.Duration != 3*time.Minute {
		t.Fatal("Arcane Power is missing or not on a 3 min cooldown")
	}
	manaflareFive(mage)
	if got := ap.CD.Duration; got != 2*time.Minute {
		t.Errorf("Arcane Power's cooldown is %v with 5 pieces, want 2m0s", got)
	}
}

func TestManaflareRegaliaFiveCombustion(t *testing.T) {
	for _, tc := range []struct {
		five bool
		want int
	}{{false, 3}, {true, 4}} {
		sim, mage := newMageSim(t, "0002052-35500301230133031")
		if mage.CombustionAura == nil {
			t.Fatal("no Combustion with the talent")
		}
		if tc.five {
			manaflareFive(mage)
		}
		fireball := topRank(t, "Fireball", mage.Fireball)
		mage.CombustionAura.Activate(sim)
		mage.CombustionAura.AddStack(sim)
		crits := 0
		for mage.CombustionAura.IsActive() && crits < 10 {
			crits++
			mage.CombustionAura.OnSpellHitDealt(mage.CombustionAura, sim, fireball, &core.SpellResult{Outcome: core.OutcomeCrit, Target: mage.CurrentTarget})
		}
		if crits != tc.want {
			t.Errorf("5 pieces %v: Combustion ends after %d Fire crits, want %d", tc.five, crits, tc.want)
		}
	}
}

func TestManaflareRegaliaFiveFingersOfFrost(t *testing.T) {
	sim, mage := newMageSim(t, "--05350003010130122")
	if mage.FingersOfFrostAura == nil {
		t.Fatal("no Fingers of Frost with the talent")
	}
	manaflareFive(mage)
	frostbolt := topRank(t, "Frostbolt", mage.Frostbolt)
	const n = 40000
	before := mage.fingersOfFrostGrants
	for i := 0; i < n; i++ {
		mage.procFingersOfFrost(sim, frostbolt)
		mage.FingersOfFrostAura.Deactivate(sim)
	}
	if got := float64(mage.fingersOfFrostGrants-before) / n; math.Abs(got-0.20) > 0.01 {
		t.Errorf("Fingers of Frost procs %.3f of the time with 5 pieces, want 0.20 (15%% + 5%%)", got)
	}
}
