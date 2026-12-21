package rogue

import (
	"time"

	"github.com/wowsims/classic/sim/core"
)

func (rogue *Rogue) registerGarrote() {
	if rogue.Level < 14 {
		return
	}
	// Damage per tick, the tooltip total over 6 ticks.
	baseDamage := rankAt(rogue.Level, map[int32]float64{
		14: 24, 22: 34, 30: 47, 38: 59, 46: 74, 54: 92,
	})
	// Dec 7: Garrote damage +18% (Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7) is the
	// client's tick of server hotfix push 114623 (class_tuning_1207.go), and the attack power part rose
	// with it: level 60 logs after Dec 7 on Warcraft Logs (2026-12-21) read 3.52% a tick on 20
	// player-fights (95% 3.47 to 3.57%), Era's 3% x 1.18. Opportunity and Hemorrhage multiply on top.
	if rogue.Env.IsForever() {
		baseDamage = rankAt(rogue.Level, foreverGarroteTick1207)
	}
	apPerTick := 0.03 * rogue.hotfix1207(1.18)
	spellID := rankSpellID(rogue.Level, map[int32]int32{
		14: 703, 22: 8631, 30: 8632, 38: 8633, 46: 11289, 54: 11290,
	})

	rogue.Garrote = rogue.GetOrRegisterSpell(core.SpellConfig{
		SpellCode:   SpellCode_RogueGarrote,
		ActionID:    core.ActionID{SpellID: spellID},
		SpellSchool: core.SpellSchoolPhysical,
		DefenseType: core.DefenseTypeMelee,
		ProcMask:    core.ProcMaskMeleeMHSpecial,
		Flags:       SpellFlagBuilder | core.SpellFlagMeleeMetrics | core.SpellFlagAPL,

		EnergyCost: core.EnergyCostOptions{
			Cost:   50.0 - 10*float64(rogue.Talents.DirtyDeeds),
			Refund: 0.8,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: time.Second,
			},
			IgnoreHaste: true,
		},
		ExtraCastCondition: func(sim *core.Simulation, target *core.Unit) bool {
			if !rogue.IsStealthed() && !rogue.canOpenWithoutStealth() {
				return false
			}
			// Dirty Deeds drops the positional requirement.
			return rogue.Talents.DirtyDeeds > 0 || !rogue.PseudoStats.InFrontOfTarget
		},

		DamageMultiplier: rogue.opportunityMultiplier(),
		ThreatMultiplier: 1,

		Dot: core.DotConfig{
			Aura: core.Aura{
				Label: "Garrote",
			},
			// Blood Splatter adds 9 sec, 3 more ticks (November 2 development notes).
			NumberOfTicks: core.TernaryInt32(rogue.Talents.BloodSplatter, 9, 6),
			TickLength:    time.Second * 3,
			OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
				damage := (baseDamage + dot.Spell.MeleeAttackPower(target)*apPerTick) * rogue.garroteHemorrhageMultiplier(target)
				dot.Snapshot(target, damage, isRollover)
			},
			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				// Under Forever each tick reads attack power and the damage modifiers when it lands
				// (wowsims/forever 36cfc58328, "Periodic damage does not snapshot in Forever").
				if sim.IsForever() {
					damage := (baseDamage + dot.Spell.MeleeAttackPower(target)*apPerTick) * rogue.garroteHemorrhageMultiplier(target)
					dot.Spell.CalcAndDealPeriodicDamage(sim, target, damage, dot.OutcomeTick)
					return
				}
				dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
			},
		},

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			rogue.BreakStealth(sim)
			result := spell.CalcOutcome(sim, target, spell.OutcomeMeleeSpecialNoBlockDodgeParryNoCritNoHitCounter)
			if result.Landed() {
				rogue.AddComboPoints(sim, 1, target, spell.ComboPointMetrics())
				spell.Dot(target).Apply(sim)
			} else {
				spell.IssueRefund(sim)
			}
			spell.DealOutcome(sim, result)
		},
	})
}
