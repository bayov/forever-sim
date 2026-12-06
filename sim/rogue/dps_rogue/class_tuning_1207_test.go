package dpsrogue

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7: the rogue lines with no older test to
// carry them. The client values of Eviscerate, the poisons, Garrote and Rupture (server hotfix push
// 114623) are in sim/rogue/class_tuning_1207_test.go, and the ticks in the tests they changed:
// TestForeverDeadlyPoisonAttackPower, TestForeverGarroteTicksOnLiveStats and
// TestForeverRuptureTicksOnLiveStats (the attack power shares unchanged:
// TestForeverEviscerateAttackPower, TestForeverInstantPoisonAttackPower). Mutilate
// 100% weapon damage (TestForeverMutilateHundredPercent), Aggression 10/20/30%
// (TestForeverFlawlessExecutionAndAggression), Hemorrhage's 40% on Rupture and Garrote
// (TestForeverRuptureTicksOnLiveStats, TestForeverHemorrhageGarrote) and Death Mark's cap +50%
// (TestForeverDeathMark, TestForeverDeathMarkAlwaysHitsAndPaysTheCap).

// Mutilate deals 50% more damage to a poisoned target (was 20%): with the rogue's Deadly Poison on
// the target, against no armor and with no crits, a main hand half is 1.5 x (weapon damage + 88).
func TestForeverMutilatePoisonedFiftyPercent(t *testing.T) {
	sim, rogue := newMutilateRogueSim(t, 600)
	target := rogue.CurrentTarget
	target.AddStatsDynamic(sim, stats.Stats{stats.Armor: -target.GetStat(stats.Armor)})
	rogue.Mutilate.BonusCritRating -= 1000 * core.CritRatingPerCritChance
	rogue.PseudoStats.InFrontOfTarget = false
	rogue.AddStatDynamic(sim, stats.MeleeHit, 20*core.MeleeHitRatingPerHitChance)
	rogue.AddStatDynamic(sim, stats.SpellHit, 100*core.SpellHitRatingPerHitChance)
	rogue.AddStatDynamic(sim, stats.Expertise, 20*core.ExpertiseRatingPerExpertiseChance)
	tick := rogue.GetSpell(core.ActionID{SpellID: rogue.DeadlyPoison.SpellID, Tag: 100})
	for i := 0; i < 50 && !tick.Dot(target).IsActive(); i++ {
		rogue.DeadlyPoison.Cast(sim, target)
	}
	if !tick.Dot(target).IsActive() {
		t.Fatal("Deadly Poison isn't on the target")
	}
	rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
	rogue.SetGCDTimer(sim, sim.CurrentTime)
	mh := rogue.AutoAttacks.MH()
	ap := rogue.Mutilate.MeleeAttackPower(target)
	low := mh.BaseDamageMin + mh.NormalizedSwingSpeed*ap/mh.AttackPowerPerDPS
	high := mh.BaseDamageMax + mh.NormalizedSwingSpeed*ap/mh.AttackPowerPerDPS
	rogue.Mutilate.Cast(sim, target)
	got := rogue.Mutilate.SpellMetrics()[target.UnitIndex].TotalDamage / // the attacker multiplier holds the spell's own (Opportunity)
		rogue.Mutilate.AttackerDamageMultiplier(rogue.AttackTables[target.UnitIndex][proto.CastType_CastTypeMainHand], false)
	if got < 1.5*(88+low)-1e-6 || got > 1.5*(88+high)+1e-6 {
		t.Errorf("a Mutilate main hand half on a poisoned target hit for %.2f, want between %.2f and %.2f", got, 1.5*(88+low), 1.5*(88+high))
	}
}

// Hemorrhage deals 145% weapon damage (was 100%), 210% with a dagger (was 145%).
func TestForeverHemorrhageWeaponDamage(t *testing.T) {
	for _, c := range []struct {
		name       string
		mainHandID int32
		want       float64
	}{
		{"Core Hound Tooth, a dagger", 18805, 2.10},
		{"Brutality Blade, a sword", 18832, 1.45},
	} {
		_, rogue := newForeverRogueSim(t, subtletyPresetTalents, c.mainHandID, 18805, 1)
		if rogue.Hemorrhage == nil {
			t.Fatal("the talents give no Hemorrhage")
		}
		if got := rogue.Hemorrhage.DamageMultiplier; math.Abs(got-c.want) > 1e-9 {
			t.Errorf("Hemorrhage with %s: multiplier %.3f, want %.2f", c.name, got, c.want)
		}
	}
}

// Boot Knife, when it triggers, takes 10 Energy off the next finishing move and only that one, for
// 10 sec; builders keep their cost. Boot Knife 5/5 triggers on every landed Shank.
func TestForeverBootKnifeNextFinisher(t *testing.T) {
	sim, rogue := newForeverRogueSim(t, "-000000000200000005-00000000000000005", 18805, 18805, 1)
	target := rogue.CurrentTarget
	rogue.PoisedAura.Deactivate(sim)
	rogue.AddStatDynamic(sim, stats.MeleeHit, 20*core.MeleeHitRatingPerHitChance)
	eviscerate, rupture := rogue.Eviscerate.Cost.GetCurrentCost(), rogue.Rupture.Cost.GetCurrentCost()
	sinisterStrike := rogue.SinisterStrike.Cost.GetCurrentCost()
	for rogue.ComboPoints() == 0 {
		rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
		rogue.SetGCDTimer(sim, sim.CurrentTime)
		rogue.Shank.CD.Reset()
		rogue.Shank.Cast(sim, target)
	}
	if !rogue.BootKnifeAura.IsActive() {
		t.Fatal("Boot Knife triggered but its finisher discount isn't up")
	}
	if got := rogue.BootKnifeAura.Duration; got != 10*time.Second {
		t.Errorf("Boot Knife's discount lasts %s, want 10s (1329285, DurationIndex 1)", got)
	}
	if got := rogue.Eviscerate.Cost.GetCurrentCost(); got != eviscerate-10 {
		t.Errorf("Eviscerate after Boot Knife costs %.0f, want %.0f", got, eviscerate-10)
	}
	if got := rogue.Rupture.Cost.GetCurrentCost(); got != rupture-10 {
		t.Errorf("Rupture after Boot Knife costs %.0f, want %.0f", got, rupture-10)
	}
	if got := rogue.SinisterStrike.Cost.GetCurrentCost(); got != sinisterStrike {
		t.Errorf("Sinister Strike after Boot Knife costs %.0f, want %.0f", got, sinisterStrike)
	}
	rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
	rogue.SetGCDTimer(sim, sim.CurrentTime)
	rogue.Eviscerate.Cast(sim, target)
	if rogue.BootKnifeAura.IsActive() {
		t.Error("Boot Knife's discount is still up after an Eviscerate")
	}
	if got := rogue.Rupture.Cost.GetCurrentCost(); got != rupture {
		t.Errorf("Rupture after the Eviscerate costs %.0f, want %.0f", got, rupture)
	}
}
