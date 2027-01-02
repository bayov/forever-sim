package protection

import (
	"fmt"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
	"github.com/wowsims/classic/sim/paladin"
)

// Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7: the four Paladin lines, one test a
// line. Each is Forever only; the Classic ruleset keeps the values from before.

var withoutRighteousFury = &proto.PaladinOptions{PrimarySeal: proto.PaladinSeal_Fury}

// "Righteous Fury bonus to all threat generated increased to 80% (was 33%)."
func TestTuning1205RighteousFuryAllThreat(t *testing.T) {
	_, off := protSim(t, "", withoutRighteousFury)
	_, on := protSim(t, "", nil)
	near(t, "Forever all threat", on.PseudoStats.ThreatMultiplier/off.PseudoStats.ThreatMultiplier, 1.8, 1e-9)
	// The 90% on Holy threat is unchanged.
	near(t, "Forever Holy Strike threat", spell(t, on, 10333).ThreatMultiplier/spell(t, off, 10333).ThreatMultiplier, 1.9, 1e-9)

	_, classicOff := protSimRuleset(t, proto.Ruleset_RulesetClassic, "", withoutRighteousFury)
	_, classicOn := protSimRuleset(t, proto.Ruleset_RulesetClassic, "", nil)
	near(t, "Classic all threat", classicOn.PseudoStats.ThreatMultiplier/classicOff.PseudoStats.ThreatMultiplier, paladin.RighteousFuryAllThreat, 1e-9)
}

// "Damage from Seal of Fury, Judgement of Fury, and Holy Shield reduced by approximately 18%."
// Hotfix push 114696 (1.60.1.71309+hf) settles it: each rank's own base points and coefficient,
// about 18% down (Holy Shield 221 -> 181 at rank 4, 8% -> 6.5% of spell power; Seal of Fury 10%
// -> 8.2%; Judgement of Fury 42.9% -> 35.2%), with no multiplier on the hit. TestHolyShieldRank4
// and TestSealOfFury read the damage.
func TestTuning1205FuryAndHolyShieldDamage(t *testing.T) {
	_, pal := protSim(t, "-00000000000001", withoutRighteousFury)
	_, classic := protSimRuleset(t, proto.Ruleset_RulesetClassic, "-00000000000001", withoutRighteousFury)
	// Holy Shield's block damage; rank 3's (20957) is in both rulesets.
	rank4 := pal.GetSpell(core.ActionID{SpellID: 1239570, Tag: 1})
	if rank4 == nil {
		t.Fatalf("no Holy Shield rank 4 block damage spell")
	}
	for name, s := range map[string]*core.Spell{"Forever Holy Shield 3": spell(t, pal, 20957), "Forever Holy Shield 4": rank4} {
		near(t, name+" multiplier", s.DamageMultiplier, 1, 1e-9)
		near(t, name+" coefficient", s.BonusCoefficient, 0.065, 1e-9)
	}
	near(t, "Classic Holy Shield multiplier", spell(t, classic, 20957).DamageMultiplier, 1, 1e-9)
	near(t, "Classic Holy Shield coefficient", spell(t, classic, 20957).BonusCoefficient, 0.05, 1e-9)

	// Seal of Fury's hit and Judgement of Fury at ranks 7, 4 and 1, with no talents or libram.
	for id, coef := range map[int32]float64{20418: 0.082, 20415: 0.082, 1311647: 0.082, 20414: 0.352, 20411: 0.352, 1311650: 0.352} {
		near(t, fmt.Sprintf("Seal or Judgement of Fury %d multiplier", id), spell(t, pal, id).DamageMultiplier, 1, 1e-9)
		near(t, fmt.Sprintf("Seal or Judgement of Fury %d coefficient", id), spell(t, pal, id).BonusCoefficient, coef, 1e-9)
	}
}

// "Seal of Fury will now convert 100% of the damage it deals into an absorb (was 50%)." A boss's level
// takes its share off (core.LevelPayoutShare, 0.9164; user ruling 2027-01-02).
func TestTuning1205SealOfFuryAbsorb(t *testing.T) {
	sim, pal := protSim(t, "", withoutRighteousFury)
	spell(t, pal, 20423).Cast(sim, pal.CurrentTarget)
	seal := pal.GetAuraByID(core.ActionID{SpellID: 20423})
	shield := pal.GetAuraByID(core.ActionID{SpellID: 20423, Tag: 1})
	proc := spell(t, pal, 20418)
	pal.AddStatDynamic(sim, stats.SpellPower, 300)
	mh := pal.AutoAttacks.MHAuto()
	white := mh.NewResult(pal.CurrentTarget)
	white.Outcome = core.OutcomeHit

	unabsorbed := bossHit(sim, pal, 2000)
	before := proc.SpellMetrics()[pal.CurrentTarget.UnitIndex].TotalDamage
	seal.OnSpellHitDealt(seal, sim, mh, white)
	dealt := proc.SpellMetrics()[pal.CurrentTarget.UnitIndex].TotalDamage - before
	if dealt <= 0 || !shield.IsActive() {
		t.Fatalf("Seal of Fury hit %.1f with shield up %v, want a hit and an absorb", dealt, shield.IsActive())
	}
	// A boss swing bigger than the absorb loses the hit's damage less the level share (both booked in
	// whole points, so within one), where it lost half before.
	near(t, "Seal of Fury absorb", unabsorbed-bossHit(sim, pal, 2000), dealt*4365/4763, 1)
}

// "Improved Righteous Fury now reduces damage taken while Righteous Fury is active by 4/8/12%
// (was 3/6/9%)."
func TestTuning1205ImprovedRighteousFury(t *testing.T) {
	_, on := protSim(t, "", nil)
	for rank, want := range []float64{0.96, 0.92, 0.88} {
		_, irf := protSim(t, fmt.Sprintf("-0000000000%d", rank+1), nil)
		near(t, fmt.Sprintf("Forever Improved Righteous Fury %d/3", rank+1), irf.PseudoStats.DamageTakenMultiplier/on.PseudoStats.DamageTakenMultiplier, want, 1e-9)
	}
	_, off := protSim(t, "", withoutRighteousFury)
	_, irfOff := protSim(t, "-00000000003", withoutRighteousFury)
	near(t, "Improved Righteous Fury without Righteous Fury", irfOff.PseudoStats.DamageTakenMultiplier/off.PseudoStats.DamageTakenMultiplier, 1, 1e-9)

	_, classicOn := protSimRuleset(t, proto.Ruleset_RulesetClassic, "", nil)
	_, classicIRF := protSimRuleset(t, proto.Ruleset_RulesetClassic, "-00000000003", nil)
	near(t, "Classic Improved Righteous Fury 3/3", classicIRF.PseudoStats.DamageTakenMultiplier/classicOn.PseudoStats.DamageTakenMultiplier, 0.91, 1e-9)
}
