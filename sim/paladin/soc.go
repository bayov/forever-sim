package paladin

import (
	"strconv"
	"time"

	"github.com/wowsims/classic/sim/core"
)

// Seal of Command is a spell consisting of:
// - A judgement that has a flat damage roll, and scales with spellpower.
// - A 7ppm on-hit proc with a 1s ICD that deals 70% weapon damage and scales with spellpower.

// SealOfCommandPPM is Seal of Command's proc rate, in procs a minute (report assumption
// pal_soc_ppm, pending). The client (1.60.1.70425, aura options of 20375 / 20915-20920) gives the
// aura a 100% chance on melee hits with a 1 sec recovery and no procs-per-minute entry, so the
// server's script sets the rate, as in Classic. The sim keeps Classic's 7 a minute.
const SealOfCommandPPM = 7.0

// Judgement of Command has some unusual behaviour in classic (Forever rolls it once on the melee
// table, see ApplyEffects below):
// - The judgement operates via a dummy spell, that likely figures out whether to apply
//   half damage if the target is not stunned or not (counter to the tooltip, the base damage only is
//   multiplied by 2 if the target is stunned). These dummy spells are implemented as targetting
//   magic defense type, and have no flags to prevent misses, meaning they roll on spell hit table
//   and can miss. If it succeeds, it calls the "actual" Judgement of Command spell.
// - The actual Judgement of Command has flags to not miss and to avoid block/parry/dodge, but
//   it targets the melee defense type and so crits for double damage.
//   The Seal of Command aura watches for the base Judgement spell, and casts the actual
//   Judgement of Command when it successfully is cast.

func (paladin *Paladin) registerSealOfCommand() {
	if !paladin.Talents.SealOfCommand {
		return
	}

	type judge struct {
		spellID   int32
		minDamage float64
		maxDamage float64
		scale     float64
	}

	type proc struct {
		spellID int32
	}

	ranks := []struct {
		level      int32
		spellID    int32
		manaCost   float64
		scaleLevel int32
		proc       proc
		judge      judge
	}{
		{level: 20, spellID: 20375, manaCost: 65, scaleLevel: 28, proc: proc{spellID: 20424}, judge: judge{spellID: 20467, minDamage: 93, maxDamage: 101, scale: 5.6}},
		{level: 30, spellID: 20915, manaCost: 110, scaleLevel: 38, proc: proc{spellID: 20944}, judge: judge{spellID: 20963, minDamage: 146, maxDamage: 160, scale: 6.1}},
		{level: 40, spellID: 20918, manaCost: 140, scaleLevel: 48, proc: proc{spellID: 20945}, judge: judge{spellID: 20964, minDamage: 204, maxDamage: 224, scale: 5.6}},
		{level: 50, spellID: 20919, manaCost: 180, scaleLevel: 58, proc: proc{spellID: 20946}, judge: judge{spellID: 20965, minDamage: 261, maxDamage: 287, scale: 6.1}},
		{level: 60, spellID: 20920, manaCost: 210, scaleLevel: 60, proc: proc{spellID: 20947}, judge: judge{spellID: 20966, minDamage: 339, maxDamage: 373, scale: 6.1}},
	}

	// DPS Report assumption knob pal_soc_ppm
	ppmm := paladin.AutoAttacks.NewPPMManager(core.Assume("pal_soc_ppm", SealOfCommandPPM), core.ProcMaskMelee)
	improvedSeals := paladin.improvedSeals()

	icd := core.Cooldown{
		Timer:    paladin.NewTimer(),
		Duration: time.Second * 1,
	}

	for i, rank := range ranks {
		rank := rank
		if paladin.Level < rank.level {
			break
		}

		minDamage := rank.judge.minDamage + float64(min(paladin.Level, rank.scaleLevel)-rank.level)*rank.judge.scale
		maxDamage := rank.judge.maxDamage + float64(min(paladin.Level, rank.scaleLevel)-rank.level)*rank.judge.scale

		judgeConfig := core.SpellConfig{
			SpellCode:   SpellCode_PaladinJudgementOfCommand, // used in judgement.go
			ActionID:    core.ActionID{SpellID: rank.judge.spellID},
			SpellSchool: core.SpellSchoolHoly,
			DefenseType: core.DefenseTypeMelee,
			ProcMask:    core.ProcMaskMeleeMHSpecial,
			Flags:       core.SpellFlagMeleeMetrics | core.SpellFlagNoOnCastComplete,

			BonusCritRating: paladin.holyPowerCrit(),
			// Two-Handed Weapon Specialization: the Holy school under Forever, this multiplier in Era
			// (talents.go, getWeaponSpecializationModifier).
			DamageMultiplier: paladin.getWeaponSpecializationModifier() * improvedSeals *
				core.TernaryFloat64(paladin.Env.IsForever() && paladin.Ranged().ID == LibramOfLaw, 1.04, 1),
			ThreatMultiplier: 1,
			BonusCoefficient: 0.429,
			DownrankLevel:    int(rank.level),

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				baseDamage := sim.Roll(minDamage, maxDamage) * 0.5 // unless stunned

				// Forever's judgement dummy (client 20968) and the damage spell it casts (20966) have
				// No Active Defense: one roll for hit and crit, never dodged, parried or blocked
				// (wowsims/forever e10ca32c3d, 447d83b595). It stays a melee special on the main hand's
				// table, unlike Righteousness and Fury: the client has it Melee in SpellCategories
				// (wowsims/forever seal_of_command.go), a log after the November 11 "Judgement is a Ranged
				// Attack" hotfix shows it taking the melee-only Two-Handed Weapon Specialization bonus
				// (1.062, n = 109; EV-0064), and the November 13 hotfixes (t/2403040) say "Judgement of
				// Command now activates on-hit effects and counts as a melee attack". User ruling
				// 2026-11-15. So melee-keyed procs hear it (weapon and equip procs, Windfury Totem, the
				// Judgements of Wisdom, Light and the Crusader on the target).
				if sim.IsForever() {
					spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeSpecialNoBlockDodgeParry)
					return
				}

				// Seal of Command requires this spell to act as its intermediary dummy,
				// rolling on the spell hit table. If it succeeds, the actual Judgement of Command rolls on the
				// melee special attack crit/hit table, necessitating two discrete spells.
				// All other judgements are cast directly.
				// Used to decide between spell.OutcomeMeleeSpecialCritOnly and spell.OutcomeAlwaysMiss
				dummyJudgeLanded := paladin.judgement.CalcOutcome(sim, target, paladin.judgement.OutcomeMagicHit).Landed()

				outcomeApplier := core.Ternary(dummyJudgeLanded, spell.OutcomeMeleeSpecialCritOnly, spell.OutcomeAlwaysMiss)
				spell.CalcAndDealDamage(sim, target, baseDamage, outcomeApplier)
			},
		}
		// Under Forever a landed Judgement of Command rolls the weapon procs and combat enchants
		// once, as Windfury Totem and Vindication: hotfix push 114399 (2026-11-25) set Suppress
		// Weapon Procs on its dummies, and wowsims/forever EV-0155 reads 0.91 [0.73, 1.12] rolls
		// per judgement after it (2,852 lone judgements, 45 wearers). Before it, the dummy rolled
		// them too, 1.85 rolls (SpellFlagRollsWeaponProcsTwice, EV-0155, EV-0156).
		judgeSpell := paladin.RegisterSpell(judgeConfig)

		procSpell := paladin.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: rank.proc.spellID},
			SpellSchool: core.SpellSchoolHoly,
			DefenseType: core.DefenseTypeMelee,
			ProcMask:    core.ProcMaskMeleeMHSpecial | core.ProcMaskMeleeProc | core.ProcMaskMeleeDamageProc,
			// It rolls Windfury Totem like a main hand melee hit: wowsims/forever EV-0008, logs of
			// 2026-11-25 to 11-27, 335 of 1,982 lone seal hits under the totem brought a Windfury Totem
			// hit, 0.89 [0.79, 1.00] of the same 53 paladins' white swings (0.85 to 0.95 by the split).
			Flags: core.SpellFlagMeleeMetrics | core.SpellFlagNotAProc,

			BonusCritRating:  paladin.holyPowerCrit(),
			DamageMultiplier: 0.7 * paladin.getWeaponSpecializationModifier() * improvedSeals,
			ThreatMultiplier: 1,

			BonusCoefficient: 0.29,
			DownrankLevel:    int(rank.level),

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				// Under Seal of the Crusader (an Unsealed Wrath Echo's hit) 1/1.4 of it (sotc.go).
				baseDamage := spell.Unit.MHWeaponDamage(sim, spell.MeleeAttackPower(target)) * paladin.crusaderWeaponDamage()
				result := spell.CalcDamage(sim, target, baseDamage, spell.OutcomeMeleeSpecialHitAndCrit)

				core.StartDelayedAction(sim, core.DelayedActionOptions{
					DoAt: sim.CurrentTime + core.SpellBatchWindow,
					OnAction: func(s *core.Simulation) {
						spell.DealDamage(sim, result)
					},
				})
			},
		})

		tryProc := func(sim *core.Simulation, target *core.Unit) {
			if icd.IsReady(sim) && ppmm.Proc(sim, core.ProcMaskMeleeMHAuto, "seal of command") {
				icd.Use(sim)
				procSpell.Cast(sim, target)
			}
		}

		aura := paladin.RegisterAura(core.Aura{
			Label:    "Seal of Command" + paladin.Label + strconv.Itoa(i+1),
			ActionID: core.ActionID{SpellID: rank.spellID},
			Duration: time.Second * 30,
			OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if !result.Landed() {
					return
				}

				if spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) {
					tryProc(sim, result.Target)
				}
			},
		})

		paladin.aurasSoC = append(paladin.aurasSoC, aura)
		// A stored copy (Unsealed Wrath) rolls the seal's procs a minute and leaves its proc
		// cooldown alone (unsealed_wrath.go).
		paladin.registerSealEcho(aura, paladin.echoOfCommand, func(sim *core.Simulation, target *core.Unit) {
			if ppmm.Proc(sim, core.ProcMaskMeleeMHAuto, "seal of command (unsealed wrath)") {
				procSpell.Cast(sim, target)
			}
		})

		paladin.sealOfCommand = paladin.RegisterSpell(core.SpellConfig{
			ActionID:    aura.ActionID,
			SpellSchool: core.SpellSchoolHoly,
			Flags:       core.SpellFlagAPL,

			RequiredLevel: int(rank.level),
			Rank:          i + 1,

			ManaCost: core.ManaCostOptions{
				FlatCost:   rank.manaCost - paladin.getLibramSealCostReduction(),
				Multiplier: paladin.sealCostMultiplier(),
				Factor:     paladin.sealCostFactor(),
			},
			Cast: core.CastConfig{
				DefaultCast: core.Cast{
					GCD: core.GCDDefault,
				},
			},

			ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
				paladin.applySeal(aura, judgeSpell, spell, sim)
			},
		})

		paladin.spellsJoC = append(paladin.spellsJoC, judgeSpell)
	}
}
