package rogue

import (
	"strconv"
	"time"

	"github.com/wowsims/classic/sim/core"
)

// Hemorrhage no longer weakens the target for the whole raid, it makes the rogue's own
// Rupture and Garrote hit harder. Garrote came with Blizzard's November 2 development notes;
// client 16511 in 1.60.1.70753 still masks Rupture only (1048576). Blizzard 2026-12-04 class tuning
// (t/2438971), live Dec 7, raises it to 40% (was 15%) under Forever; it multiplies on top of
// Rupture's and Garrote's +18% base and Serrated Blades / Opportunity.
const HemorrhageRuptureMultiplier = 1.15
const ForeverHemorrhageRuptureMultiplier = 1.40

// Hemorrhage's weapon damage: Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7, under
// Forever 145% (was 100%) and 210% with a dagger in the main hand (was 145%); Classic keeps 100/145.
func (rogue *Rogue) hemorrhageWeaponMultiplier() float64 {
	dagger := rogue.HasDagger(core.MainHand)
	if rogue.Env.IsForever() {
		return core.TernaryFloat64(dagger, 2.10, 1.45)
	}
	return core.TernaryFloat64(dagger, 1.45, 1)
}

func (rogue *Rogue) registerHemorrhageSpell() {
	if !rogue.Talents.Hemorrhage {
		return
	}

	// The client's one Forever rank (16511).
	spellID := int32(16511)

	actionID := core.ActionID{SpellID: spellID}

	rogue.HemorrhageAuras = rogue.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return target.GetOrRegisterAura(core.Aura{
			Label:    "Hemorrhage-" + strconv.Itoa(int(rogue.Index)),
			ActionID: actionID,
			Duration: time.Second * 15,
		})
	})

	rogue.Hemorrhage = rogue.RegisterSpell(core.SpellConfig{
		SpellCode:   SpellCode_RogueHemorrhage,
		ActionID:    actionID,
		SpellSchool: core.SpellSchoolPhysical,
		DefenseType: core.DefenseTypeMelee,
		ProcMask:    core.ProcMaskMeleeMHSpecial,
		// Cold Blood only names Sinister Strike, Backstab, Ambush, Eviscerate and Mutilate.
		Flags: rogue.builderFlags() &^ SpellFlagColdBlooded,

		// Efficient Strikes covers Hemorrhage too (November 2 development notes).
		EnergyCost: core.EnergyCostOptions{
			Cost:   35 - rogue.hemorrhageEfficientStrikes(),
			Refund: 0.8,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: time.Second,
			},
			IgnoreHaste: true,
		},

		CritDamageBonus: rogue.lethality(),

		DamageMultiplier: rogue.hemorrhageWeaponMultiplier(),
		ThreatMultiplier: 1,
		BonusCoefficient: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			rogue.BreakStealth(sim)
			// Normalized weapon damage, the client's Hemorrhage (16511) uses effect 121 like Sinister Strike.
			baseDamage := spell.Unit.MHNormalizedWeaponDamage(sim, spell.MeleeAttackPower(target))

			result := spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeWeaponSpecialHitAndCrit)

			if result.Landed() {
				rogue.AddComboPoints(sim, 1, target, spell.ComboPointMetrics())
				rogue.HemorrhageAuras.Get(target).Activate(sim)
			} else {
				spell.IssueRefund(sim)
			}
		},
	})
}

// Hemorrhage is optional, so the debuff has to be looked up defensively.
func (rogue *Rogue) isHemorrhaging(target *core.Unit) bool {
	return rogue.HemorrhageAuras != nil && rogue.HemorrhageAuras.Get(target).IsActive()
}

// The Rupture and Garrote damage multiplier from the rogue's Hemorrhage on the target.
func (rogue *Rogue) hemorrhageMultiplier(target *core.Unit) float64 {
	if !rogue.isHemorrhaging(target) {
		return 1
	}
	return core.TernaryFloat64(rogue.Env.IsForever(), ForeverHemorrhageRuptureMultiplier, HemorrhageRuptureMultiplier)
}

// Garrote's share of Hemorrhage: Forever only, from the November 2 development notes (standards 37).
func (rogue *Rogue) garroteHemorrhageMultiplier(target *core.Unit) float64 {
	if !rogue.Env.IsForever() {
		return 1
	}
	return rogue.hemorrhageMultiplier(target)
}
