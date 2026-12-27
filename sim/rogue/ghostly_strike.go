package rogue

import (
	"time"

	"github.com/wowsims/classic/sim/core/stats"

	"github.com/wowsims/classic/sim/core"
)

func (rogue *Rogue) registerGhostlyStrikeSpell() {
	if !rogue.Talents.GhostlyStrike {
		return
	}

	ghostlyStrikeAura := rogue.RegisterAura(core.Aura{
		Label:    "Ghostly Strike Buff",
		ActionID: core.ActionID{SpellID: 14278},
		Duration: time.Second * 7,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			rogue.AddStatDynamic(sim, stats.Dodge, 15*core.DodgeRatingPerDodgeChance)
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			rogue.AddStatDynamic(sim, stats.Dodge, -15*core.DodgeRatingPerDodgeChance)
		},
	})

	// Blizzard's November 2 development notes: Ghostly Strike "now also causes your next Ambush or
	// Garrote cast within 7 seconds to not require Stealth". No client spell for it yet (1.60.1.70753),
	// so the aura borrows Ghostly Strike's ID with a tag, and comes with the dodge buff. Forever only:
	// Classic's Ghostly Strike has no opener (standards 37).
	if rogue.Env.IsForever() {
		rogue.GhostlyStrikeOpenerAura = rogue.RegisterAura(core.Aura{
			Label:    "Ghostly Strike Opener",
			ActionID: core.ActionID{SpellID: 14278, Tag: 1},
			Duration: time.Second * 7,
			OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
				if spell == rogue.Ambush || spell == rogue.Garrote {
					aura.Deactivate(sim)
				}
			},
		})
	}

	rogue.GhostlyStrike = rogue.RegisterSpell(core.SpellConfig{
		SpellCode:   SpellCode_RogueGhostlyStrike,
		ActionID:    ghostlyStrikeAura.ActionID,
		SpellSchool: core.SpellSchoolPhysical,
		DefenseType: core.DefenseTypeMelee,
		ProcMask:    core.ProcMaskMeleeMHSpecial,
		// Cold Blood only names Sinister Strike, Backstab, Ambush, Eviscerate and Mutilate.
		Flags: rogue.builderFlags() &^ SpellFlagColdBlooded,
		EnergyCost: core.EnergyCostOptions{
			Cost:   40.0,
			Refund: 0.8,
		},

		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: time.Second,
			},
			CD: core.Cooldown{
				Timer:    rogue.NewTimer(),
				Duration: time.Second * 20,
			},
			IgnoreHaste: true,
		},

		CritDamageBonus: rogue.lethality(),

		DamageMultiplier: core.TernaryFloat64(rogue.HasDagger(core.MainHand), 1.8, 1.25),
		ThreatMultiplier: 1,
		BonusCoefficient: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			rogue.BreakStealth(sim)
			// Under Forever the weapon damage is normalized (user ruling 2026-12-23): client spell
			// 14278 has E_NORMALIZED_WEAPON_DMG beside its weapon percent effect, as Hemorrhage does,
			// and wowsims/forever uses it. That is the client data alone, no log evidence. Classic
			// keeps the weapon's own speed, as we have no Classic spell data to check it against.
			var baseDamage float64
			if rogue.Env.IsForever() {
				baseDamage = spell.Unit.MHNormalizedWeaponDamage(sim, spell.MeleeAttackPower(target))
			} else {
				baseDamage = spell.Unit.MHWeaponDamage(sim, spell.MeleeAttackPower(target))
			}

			result := spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeWeaponSpecialHitAndCrit)

			// Under Forever the dodge buff and the opener come only with a strike that lands, not one
			// the target misses, dodges or parries (user ruling 2026-12-27, as wowsims/forever has it:
			// the buff is an effect of the strike, which an avoided strike doesn't apply). Classic keeps
			// the buff on every strike.
			if result.Landed() || !rogue.Env.IsForever() {
				ghostlyStrikeAura.Activate(sim)
				if rogue.GhostlyStrikeOpenerAura != nil {
					rogue.GhostlyStrikeOpenerAura.Activate(sim)
				}
			}

			if result.Landed() {
				rogue.AddComboPoints(sim, 1, target, spell.ComboPointMetrics())
			} else {
				spell.IssueRefund(sim)
			}
		},
	})
}
