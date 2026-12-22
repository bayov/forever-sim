package mage

import (
	"time"

	"github.com/wowsims/classic/sim/core"
)

const IgniteTicks = 2

// igniteLevelMultiplier is the share of an Ignite that reaches a target of targetLevel.
func igniteLevelMultiplier(mageLevel int32, targetLevel int32) float64 {
	return 1 - float64(min(max(targetLevel-mageLevel, 0), 3))/36
}

// Ignite: Fire crits burn the target for 8% of the crit's damage per point over 4 sec (2 ticks).
//
// A new crit adds its share to what is left of the mage's own Ignite on the target and starts the
// 4 sec over, with no cap on the crits it holds. Forever's Warcraft Logs (2026-12-21, 6,441
// Ignites, 12,845 ticks): ticks match this up to 7 crits, past Classic's 5, never crit, and each
// mage keeps their own. Fireball's and Pyroblast's DoT crits add nothing.
//
// The ticks lose 1/36 for each level the target is above the mage: 11/12 of 40% on a raid boss,
// 17/18 on a level 62 mob and all of it at level 60 (the same logs; the mage's other Fire hits lose
// nothing). Only level 60 mages were measured.
//
// Since the 2026-09-24 build Ignite "no longer counts damage bonuses twice". The crit it comes
// from already has every damage bonus, on the mage and on the target, so the ticks take none of
// them again. The SoD sim still multiplied the mage's bonuses in, and the fork both sides. For the
// same reason its ticks never crit, though Forever lets other periodic damage crit.
//
// SpellFlagIgnoreModifiers leaves out the mage's and the target's multipliers, but not the spell's
// own DamageMultiplier, where the mage's percent damage rows go under Forever (changeDamagePercent).
// So Arcane Instability and Arcane Power stay off Ignite (ignoresDamagePercent) as well: the
// development notes of 2026-09-24 (build 70009): "Ignite no longer double dips on % damage
// increase modifiers". No later post or client build changes that.
//
// Under Forever the ticks ignore the target's resistances too, since the crit has already met them
// (user ruling 2026-12-22; Warcraft Logs of Hyjal, Onyxia and Blackrock Spire: 0 of 529 ticks on
// resisting mobs partly resisted, where a periodic tenth of their resist expects about 110). Before
// that the sim rolled the tenth on top of the crit's own resist.
func (mage *Mage) applyIgnite() {
	if mage.Talents.Ignite == 0 {
		return
	}

	igniteMultiplier := 0.08 * float64(mage.Talents.Ignite)

	mage.Ignite = mage.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: 12654},
		SpellCode:   SpellCode_MageIgnite,
		SpellSchool: core.SpellSchoolFire,
		DefenseType: core.DefenseTypeMagic,
		ProcMask:    core.ProcMaskSpellProc,
		Flags: core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell | core.SpellFlagIgnoreModifiers | core.SpellFlagNoPeriodicCrit | SpellFlagMage |
			core.Ternary(mage.Env.IsForever(), core.SpellFlagIgnoreResists, core.SpellFlagNone),

		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		Cast: core.CastConfig{
			IgnoreHaste: true,
		},

		Dot: core.DotConfig{
			Aura: core.Aura{
				Label: "Ignite",
			},
			NumberOfTicks: IgniteTicks,
			TickLength:    time.Second * 2,
			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
			},
		},

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.Dot(target).ApplyOrReset(sim)
		},
	})

	ignite := func(sim *core.Simulation, result *core.SpellResult) {
		dot := mage.Ignite.Dot(result.Target)
		newDamage := result.Damage * igniteMultiplier
		if mage.Env.IsForever() {
			newDamage *= igniteLevelMultiplier(mage.Level, result.Target.Level)
		}
		outstanding := 0.0
		if dot.IsActive() {
			outstanding = dot.SnapshotBaseDamage * float64(dot.NumberOfTicks-dot.TickCount)
		}
		dot.Snapshot(result.Target, (outstanding+newDamage)/IgniteTicks, false)
		mage.Ignite.Cast(sim, result.Target)
	}

	core.MakePermanent(mage.RegisterAura(core.Aura{
		Label: "Ignite Talent",
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !spell.ProcMask.Matches(core.ProcMaskSpellDamage) || !spell.SpellSchool.Matches(core.SpellSchoolFire) || !result.DidCrit() {
				return
			}
			ignite(sim, result)
		},
		// Flamestrike's burn is the area trigger's own direct damage spells under Forever
		// (1279983 to 1279990, effect 2), and their crits ignite too (development notes
		// 2026-11-02: "Ignite was not applying to Flamestrike damage past the initial instance").
		// Other periodic crits don't.
		OnPeriodicDamageDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if spell.SpellCode != SpellCode_MageFlamestrike || !result.DidCrit() || !mage.Env.IsForever() {
				return
			}
			ignite(sim, result)
		},
	}))
}

// ignoresDamagePercent is whether the mage's percent damage modifiers (Arcane Instability, Arcane
// Power) leave spell alone: under Forever Ignite takes none, because the crit it comes from already
// has them (development notes 2026-09-24).
func (mage *Mage) ignoresDamagePercent(spell *core.Spell) bool {
	return spell.SpellCode == SpellCode_MageIgnite && mage.Env.IsForever()
}
