package warrior

import (
	"time"

	"github.com/wowsims/classic/sim/core"
)

func (warrior *Warrior) registerWhirlwindSpell() {
	if !warrior.KnowsRank(1680, 36) {
		return
	}

	results := make([]*core.SpellResult, min(4, warrior.Env.GetNumTargets()))
	ohResults := make([]*core.SpellResult, len(results))

	// Forever's Whirlwind strikes with both weapons (the 1 October build made it baseline, it was
	// Raging Blows' before). Raging Blows and its 3 Rage off Whirlwind are gone (hotfix push 113539).
	// Improved Whirlwind takes 1 sec a point off the cooldown and adds 15% a point to the hits on
	// the closest enemy, the first target here (development notes post 9, 2026-11-02; hotfix push
	// 113539, 2026-11-03: spell 1310315, SpellEffect 1339744 cooldown curve 128139 -1000 / -2000 and
	// 1345686 dummy curve 128138 15 / 30; the closest-enemy part is a server script).
	improvedPoints := warrior.Talents.ImprovedWhirlwind
	closestMultiplier := 1 + 0.15*float64(improvedPoints)

	var whirlwindOh *core.Spell
	if warrior.Env.IsForever() && warrior.AutoAttacks.IsDualWielding {
		whirlwindOh = warrior.registerWhirlwindOffHandSpell()
		warrior.whirlwindOH = whirlwindOh
	}

	warrior.Whirlwind = warrior.RegisterSpell(BerserkerStance, core.SpellConfig{
		SpellCode:   SpellCode_WarriorWhirlwind,
		ActionID:    core.ActionID{SpellID: 1680},
		SpellSchool: core.SpellSchoolPhysical,
		DefenseType: core.DefenseTypeMelee,
		ProcMask:    core.ProcMaskMeleeMHSpecial,
		Flags:       core.SpellFlagAPL | SpellFlagOffensive,

		RageCost: core.RageCostOptions{
			Cost: 25,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
			IgnoreHaste: true,
			CD: core.Cooldown{
				Timer:    warrior.NewTimer(),
				Duration: time.Second*10 - time.Second*time.Duration(improvedPoints),
			},
		},
		CritDamageBonus: warrior.impale(),

		DamageMultiplier: 1,
		ThreatMultiplier: 1.25,
		BonusCoefficient: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			// Only living targets, each one once.
			targets := warrior.areaTargets(sim, target, whirlwindRadius, len(results))
			hits := results[:len(targets)]
			ohHits := ohResults[:len(targets)]
			for idx, target := range targets {
				baseDamage := spell.Unit.MHNormalizedWeaponDamage(sim, spell.MeleeAttackPower(target))
				results[idx] = spell.CalcDamage(sim, target, baseDamage, spell.OutcomeMeleeWeaponSpecialHitAndCrit)
			}

			if whirlwindOh != nil {
				for idx, target := range targets {
					baseDamage := whirlwindOh.Unit.OHNormalizedWeaponDamage(sim, whirlwindOh.MeleeAttackPower(target))
					ohResults[idx] = whirlwindOh.CalcDamage(sim, target, baseDamage, whirlwindOh.OutcomeMeleeWeaponSpecialHitAndCrit)
				}
			}

			if improvedPoints > 0 && len(hits) > 0 {
				hits[0].Damage *= closestMultiplier
				if whirlwindOh != nil {
					ohHits[0].Damage *= closestMultiplier
				}
			}

			for _, result := range hits {
				spell.DealDamage(sim, result)
			}

			if whirlwindOh != nil {
				for _, result := range ohHits {
					whirlwindOh.DealDamage(sim, result)
				}
			}
		},
	})
}

func (warrior *Warrior) registerWhirlwindOffHandSpell() *core.Spell {
	return warrior.RegisterSpell(BerserkerStance, core.SpellConfig{
		ActionID:    core.ActionID{SpellID: 1680}.WithTag(2),
		SpellSchool: core.SpellSchoolPhysical,
		DefenseType: core.DefenseTypeMelee,
		ProcMask:    core.ProcMaskMeleeOHSpecial,
		Flags:       core.SpellFlagMeleeMetrics | core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,

		CritDamageBonus: warrior.impale(),

		DamageMultiplier: warrior.AutoAttacks.OHConfig().DamageMultiplier,
		ThreatMultiplier: 1.25,
		BonusCoefficient: 1,
	}).Spell
}
