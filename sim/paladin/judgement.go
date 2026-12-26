package paladin

import (
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

func (paladin *Paladin) registerJudgement() {
	// Sanctified Judgement gives back part of the judged seal's mana cost.
	refundChance := []float64{0, 0.33, 0.66, 1}[paladin.Talents.SanctifiedJudgement]
	refundPortion := []float64{0, 0.2, 0.4, 0.6}[paladin.Talents.SanctifiedJudgement]
	refundMetrics := paladin.NewManaMetrics(core.ActionID{SpellID: 1311074})

	// Judgement functions as a dummy spell in vanilla.
	// It rolls on the spell hit table and can only miss or hit.
	// Individual seals have their own effects that this spell triggers,
	// that are handled in the implementations of the seal auras.
	paladin.judgement = paladin.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: 20271},
		SpellSchool: core.SpellSchoolHoly,
		ProcMask:    core.ProcMaskEmpty,
		Flags:       core.SpellFlagMeleeMetrics | core.SpellFlagAPL | core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell | core.SpellFlagCastTimeNoGCD,

		ManaCost: core.ManaCostOptions{
			BaseCost:   0.06,
			Multiplier: paladin.benediction(),
		},

		Cast: core.CastConfig{
			IgnoreHaste: true,
			CD: core.Cooldown{
				Timer:    paladin.NewTimer(),
				Duration: time.Second * (10 - time.Duration(paladin.Talents.ImprovedJudgement)),
			},
		},
		ExtraCastCondition: func(_ *core.Simulation, _ *core.Unit) bool {
			return paladin.currentSeal.IsActive()
		},
		ApplyEffects: func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
			paladin.castSpecificJudgement(sim, target, paladin.currentJudgement, paladin.currentSeal)
			if refundChance > 0 && sim.Proc(refundChance, "Sanctified Judgement") {
				paladin.AddMana(sim, refundPortion*paladin.sanctifiedJudgementBase(sim), refundMetrics)
			}
		},
	})
}

// Helper Function For casting Judgement.
//
// Under Forever a Judgement no longer consumes the seal, so the paladin judges every
// cooldown and only reseals when the 30 sec run out. Classic burns the seal.
func (paladin *Paladin) castSpecificJudgement(sim *core.Simulation, target *core.Unit, judgementSpell *core.Spell, matchingSeal *core.Aura) {
	judgementSpell.Cast(sim, target)
	if !sim.IsForever() {
		matchingSeal.Deactivate(sim)
	}
}

// The seal cost Sanctified Judgement refunds a share of: what the seal costs now, after its cost
// cuts (Benediction, the Libram of Invocation's 5%), under Forever as in Classic. Changed
// 2026-12-26 (user ruling, Forever's Warcraft Logs and our raw logs): since the December 3 hotfix
// the refund is the share of the discounted cost, so a 200 mana seal at Benediction 5/5 returns
// 108 at Sanctified Judgement 3/3 (Dec 4-13 raw logs all 108, 113 for Command; Warcraft Logs 108,
// 72 and 36 at 3/3, 2/3 and 1/3 of 180), as wowsims/forever EV-0063 has it. From Nov 13 to Dec 2
// it was the base cost with the cut added on top (200 x 1.1 x 0.6 = 132; wowsims/forever
// 04b40b17b8), which the sim gave until then. That the libram's cut counts like Benediction's is
// not checked in a log.
func (paladin *Paladin) sanctifiedJudgementBase(sim *core.Simulation) float64 {
	seal := paladin.currentSealSpell
	if !sim.IsForever() {
		return seal.DefaultCast.Cost
	}
	return seal.Cost.GetCurrentCost()
}

// rangedJudgement makes a judgement's damage spell a ranged attack under Forever (Righteousness
// and Fury; Command is melee again since the November 13 hotfixes, t/2403040). Blizzard's
// hotfixes of November 11 (t/2403040 post 8): "Judgement changed to now be considered a Ranged
// Attack. This means it no longer counts as a Melee attack for the purposes of item and effect
// procs and uses the Paladin's Ranged Hit chance." So the hit is a ranged special: listeners keyed
// on melee (weapon and equip procs, Seal of Wisdom, Judgement of Wisdom and Light) no longer see
// it, those keyed on melee or ranged still do, and it rolls on the ranged attack table, whose
// weapon skill is the base for the level (a libram is no ranged weapon, so a Human's sword and
// mace skill doesn't reach it) and which a weapon-only crit (Elemental Sharpening Stone) doesn't
// reach. The hotfix names no other change, so it still has No Active Defense (never dodged,
// parried or blocked) and keeps its damage and threat. Two-Handed Weapon Specialization's Holy part
// reaches it through the Holy school since the November 19 hotfix (talents.go,
// applyWeaponSpecialization).
//
// Judgement of Righteousness and of Fury take it. Judgement of Command doesn't: the client has it
// Melee in SpellCategories, and a log after the hotfix backs that (soc.go; user ruling 2026-11-15).
// Client 1.60.1.70959 agrees: it moves every rank of Judgement of Righteousness, Fury, Justice and
// Light from DefenseType 2 (melee) to 3 (ranged) in SpellCategories, and leaves Command's melee.
func (paladin *Paladin) rangedJudgement(config *core.SpellConfig) {
	if !paladin.Env.IsForever() {
		return
	}
	config.DefenseType = core.DefenseTypeRanged
	config.ProcMask = core.ProcMaskRangedSpecial
	config.CastType = proto.CastType_CastTypeRanged
}
