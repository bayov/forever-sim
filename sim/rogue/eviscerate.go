package rogue

import (
	"time"

	"github.com/wowsims/classic/sim/core"
)

func (rogue *Rogue) registerEviscerate() {
	// Forever only changed rank 6 (level 40). It gives 71 per combo point instead of
	// Classic's 77 (93-137 at 1 point, foreverchanges spellbook build 70124).
	flatDamage := rankAt(rogue.Level, map[int32]float64{
		1: 1, 8: 3, 16: 6, 24: 10, 32: 15, 40: 22, 48: 34, 56: 48,
		60: core.TernaryFloat64(rogue.Env.IncludeAQRanks(), 54, 48),
	})
	comboDamageBonus := rankAt(rogue.Level, map[int32]float64{
		1: 5, 8: 11, 16: 19, 24: 31, 32: 45, 40: 71, 48: 110, 56: 151,
		60: core.TernaryFloat64(rogue.Env.IncludeAQRanks(), 170, 151),
	})
	damageVariance := rankAt(rogue.Level, map[int32]float64{
		1: 4, 8: 8, 16: 14, 24: 20, 32: 30, 40: 44, 48: 68, 56: 96,
		60: core.TernaryFloat64(rogue.Env.IncludeAQRanks(), 108, 96),
	})
	spellID := rankSpellID(rogue.Level, map[int32]int32{
		1: 2098, 8: 6760, 16: 6761, 24: 6762, 32: 8623, 40: 8624, 48: 11299, 56: 11300,
		60: core.TernaryInt32(rogue.Env.IncludeAQRanks(), 31016, 11300),
	})
	// Each combo point adds 3% of attack power in Era. Forever's is 3.33%, Era's 3% with the Dec 7
	// +11% (user ruling 2026-12-22, replacing 2026-10-30's 4%, which came from wowsims/forever's
	// "Estimated from in-game tests" that they dropped on 2026-12-05): Forever's Warcraft Logs read
	// 3.34% a point (95% 3.25 to 3.45; 119 hits in 14 player-fights after Dec 7), where 4% leaves 48 of
	// 125 hits outside the rank's roll; wowsims/forever's own count after Dec 7 reads 3.33 (3.22 to 3.45).
	apPerComboPoint := core.TernaryFloat64(rogue.Env.IsForever(), 0.0333, 0.03)
	// Dec 7: Eviscerate damage +11% (Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7) is the
	// client's base and per point values of server hotfix push 114623 (class_tuning_1207.go); the
	// attack power part stays. Coup de Grace and Aggression multiply on top of it.
	if rogue.Env.IsForever() {
		client := rankAt(rogue.Level, foreverEviscerate1207)
		flatDamage, damageVariance = client.roll()
		comboDamageBonus = client.perPoint
	}
	core.RegisterSpellRanks(11300, 31016)

	rogue.Eviscerate = rogue.RegisterSpell(core.SpellConfig{
		SpellCode:    SpellCode_RogueEviscerate,
		ActionID:     core.ActionID{SpellID: spellID},
		SpellSchool:  core.SpellSchoolPhysical,
		DefenseType:  core.DefenseTypeMelee,
		ProcMask:     core.ProcMaskMeleeMHSpecial,
		Flags:        rogue.finisherFlags() | SpellFlagColdBlooded,
		MetricSplits: 6,

		// Flawless Execution takes 15 off the cost under Forever (November 2 development notes, was
		// 10; client 1310711 in 1.60.1.70753 still says 10). Classic has no Flawless Execution;
		// outside Forever it keeps the client's 10.
		EnergyCost: core.EnergyCostOptions{
			Cost:   35 - core.TernaryFloat64(rogue.Talents.FlawlessExecution, core.TernaryFloat64(rogue.Env.IsForever(), 15, 10), 0),
			Refund: rogue.finisherMissRefund(),
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: time.Second,
			},
			IgnoreHaste: true,
			ModifyCast: func(sim *core.Simulation, spell *core.Spell, cast *core.Cast) {
				spell.SetMetricsSplit(spell.Unit.ComboPoints())
			},
		},
		ExtraCastCondition: func(sim *core.Simulation, target *core.Unit) bool {
			return rogue.ComboPoints() > 0
		},

		// Coup de Grace (Improved Eviscerate) and Aggression are both percent modifiers on the damage
		// (aura 108), and the beta showed two of those multiply (Call of Flame and Improved Fire Nova).
		DamageMultiplier: rogue.coupDeGraceMultiplier() *
			rogue.aggressionMultiplier(),
		ThreatMultiplier: 1,
		BonusCoefficient: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			rogue.BreakStealth(sim)

			comboPoints := rogue.ComboPoints()
			flatBaseDamage := flatDamage + comboDamageBonus*float64(comboPoints)

			baseDamage := (sim.Roll(flatBaseDamage, flatBaseDamage+damageVariance) +
				apPerComboPoint*float64(comboPoints)*spell.MeleeAttackPower(target))

			result := spell.CalcDamage(sim, target, baseDamage, spell.OutcomeMeleeSpecialHitAndCrit)

			if result.Landed() {
				rogue.SpendComboPoints(sim, spell)
			} else {
				spell.IssueRefund(sim)
			}

			spell.DealDamage(sim, result)
		},
	})
	rogue.Finishers = append(rogue.Finishers, rogue.Eviscerate)
}
