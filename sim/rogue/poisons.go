package rogue

import (
	"strconv"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// Forever made poisons a secondary skill like First Aid, and each rank does about two
// thirds of its Classic damage. The ranks below are the Forever tooltips (foreverchanges
// spellbook, build 70009). Instant Poison procs 20% of the time, Deadly and Wound Poison
// 30% with 5 stacks.
//
// Instant Poison: 13-17 at 20, 20-26 at 28, 29-37 at 36, 45-57 at 44, 62-80 at 52, 76-100 at 60.
// Deadly Poison over 12 sec: 24 at 30, 36 at 38, 56 at 46, 72 at 54, 92 at 60 (rank 5 is by book).
// Wound Poison is unchanged from Classic, it only lowers healing.
//
// Forever's poisons also scale with attack power, read when the hit or tick lands. The client has no
// coefficient for either; Blizzard's November 2 development notes set Instant Poison's share to 1% a
// hit and Deadly Poison's to 0.9% a stack and tick (wowsims/forever 16d879ae28, a8f1e0b5d2 and their
// EV-0086 count), and the Dec 7 tuning raised both with the poisons' damage: +20% and +35%. Level 60
// logs after Dec 7 on Warcraft Logs (2026-12-21) read 1.19% on 530 Instant Poison hits (95% 1.12 to
// 1.26%) and 1.22% a stack on the Deadly Poison ticks of 19 player-fights (95% 1.19 to 1.25%).
const (
	instantPoisonAPCoefficient = 0.01 * 1.20
	deadlyPoisonAPCoefficient  = 0.009 * 1.35
)

// TODO: Add charges to poisons

type PoisonProcSource int

const (
	NormalProc PoisonProcSource = iota
)

func (rogue *Rogue) GetInstantPoisonProcChance() float64 {
	return 0.2 + rogue.improvedPoisons() + rogue.additivePoisonBonusChance + rogue.venomPoisonChance
}

func (rogue *Rogue) GetDeadlyPoisonProcChance() float64 {
	return 0.3 + rogue.improvedPoisons() + rogue.additivePoisonBonusChance + rogue.venomPoisonChance
}

func (rogue *Rogue) GetWoundPoisonProcChance() float64 {
	return 0.3 + rogue.improvedPoisons() + rogue.additivePoisonBonusChance + rogue.venomPoisonChance
}

func (rogue *Rogue) improvedPoisons() float64 {
	return []float64{0, 0.02, 0.04, 0.06, 0.08, 0.1}[rogue.Talents.ImprovedPoisons]
}

func (rogue *Rogue) getPoisonDamageMultiplier() float64 {
	return []float64{1, 1.04, 1.08, 1.12, 1.16, 1.2}[rogue.Talents.VilePoisons]
}

// Venom lands after the poisons are registered, so the spells are scaled directly.
func (rogue *Rogue) multiplyPoisonDamage(multiplier float64) {
	for _, spell := range rogue.Spellbook {
		if spell.Flags.Matches(SpellFlagRoguePoison) {
			spell.DamageMultiplier *= multiplier
		}
	}
}

///////////////////////////////////////////////////////////////////////////
//                               Apply Poisons
///////////////////////////////////////////////////////////////////////////

func (rogue *Rogue) applyPoisons() {
	rogue.applyDeadlyPoison()
	rogue.applyInstantPoison()
	rogue.applyWoundPoison()
}

// Apply Instant Poison to weapon and enable procs
func (rogue *Rogue) applyInstantPoison() {
	procMask := rogue.getImbueProcMask(proto.WeaponImbue_InstantPoison)
	if procMask == core.ProcMaskUnknown || rogue.Level < 20 {
		return
	}

	rogue.RegisterAura(core.Aura{
		Label:    "Instant Poison",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			// Shank suppresses weapon procs (shank.go).
			if !result.Landed() || !spell.ProcMask.Matches(procMask) || spell.Flags.Matches(core.SpellFlagSuppressWeaponProcs) {
				return
			}

			if sim.RandomFloat("Instant Poison") < rogue.GetInstantPoisonProcChance() {
				rogue.InstantPoison.Cast(sim, result.Target)
			}
		},
	})
}

// Apply Deadly Poison to weapon and enable procs
func (rogue *Rogue) applyDeadlyPoison() {
	procMask := rogue.getImbueProcMask(proto.WeaponImbue_DeadlyPoison)
	if procMask == core.ProcMaskUnknown || rogue.Level < 30 {
		return
	}

	rogue.RegisterAura(core.Aura{
		Label:    "Deadly Poison",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			// Shank suppresses weapon procs (shank.go).
			if !result.Landed() || !spell.ProcMask.Matches(procMask) || spell.Flags.Matches(core.SpellFlagSuppressWeaponProcs) {
				return
			}
			if sim.RandomFloat("Deadly Poison") < rogue.GetDeadlyPoisonProcChance() {
				rogue.DeadlyPoison.Cast(sim, result.Target)
			}
		},
	})
}

// Apply Wound Poison to weapon and enable procs
func (rogue *Rogue) applyWoundPoison() {
	procMask := rogue.getImbueProcMask(proto.WeaponImbue_WoundPoison)
	if procMask == core.ProcMaskUnknown || rogue.Level < 32 {
		return
	}

	rogue.RegisterAura(core.Aura{
		Label:    "Wound Poison",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			// Shank suppresses weapon procs (shank.go).
			if !result.Landed() || !spell.ProcMask.Matches(procMask) || spell.Flags.Matches(core.SpellFlagSuppressWeaponProcs) {
				return
			}

			if sim.RandomFloat("Wound Poison") < rogue.GetWoundPoisonProcChance() {
				rogue.WoundPoison.Cast(sim, result.Target)
			}
		},
	})
}

///////////////////////////////////////////////////////////////////////////
//                              Register Poisons
///////////////////////////////////////////////////////////////////////////

func (rogue *Rogue) registerInstantPoisonSpell() {
	rogue.InstantPoison = rogue.makeInstantPoison()
}

func (rogue *Rogue) registerDeadlyPoisonSpell() {
	baseDamageTick := rankAt(rogue.Level, map[int32]float64{
		30: 6, 38: 9, 46: 14, 54: 18, 60: core.TernaryFloat64(rogue.Env.IncludeAQRanks(), 23, 18),
	})
	spellID := rankSpellID(rogue.Level, map[int32]int32{
		30: 2823, 38: 2824, 46: 11355, 54: 11356, 60: core.TernaryInt32(rogue.Env.IncludeAQRanks(), 25347, 11356),
	})
	core.RegisterSpellRanks(11356, 25347)
	apPerTick := core.TernaryFloat64(rogue.Env.IsForever(), deadlyPoisonAPCoefficient, 0)
	// Dec 7: Deadly Poison damage +35% (Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7) is
	// the client's tick of server hotfix push 114623 (class_tuning_1207.go); the attack power share
	// rose with it (deadlyPoisonAPCoefficient). Vile Poisons and Venom multiply on top of it.
	if rogue.Env.IsForever() {
		baseDamageTick = rankAt(rogue.Level, foreverDeadlyPoisonTick1207)
	}

	rogue.deadlyPoisonTick = rogue.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: spellID, Tag: 100},
		SpellSchool: core.SpellSchoolNature,
		DefenseType: core.DefenseTypeMagic,
		ProcMask:    core.ProcMaskSpellDamageProc,
		Flags:       core.SpellFlagPoison | core.SpellFlagPassiveSpell | SpellFlagRoguePoison,

		DamageMultiplier: rogue.getPoisonDamageMultiplier(),
		ThreatMultiplier: 1,

		Dot: core.DotConfig{
			Aura: core.Aura{
				Label:     "DeadlyPoison",
				MaxStacks: 5,
				Duration:  time.Second * 12,
			},
			NumberOfTicks: 4,
			TickLength:    time.Second * 3,

			// Every application takes a new snapshot of the whole stack, so a buff that comes up
			// later reaches a poison that is already at 5 stacks. Taking it on the first stack
			// only, as we did, kept Venom off the poison for the whole fight. Under Forever OnTick
			// reads the multiplier again at each tick.
			OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, applyStack bool) {
				if !applyStack {
					return
				}
				attackTable := dot.Spell.Unit.AttackTables[target.UnitIndex][dot.Spell.CastType]
				dot.SnapshotAttackerMultiplier = dot.Spell.AttackerDamageMultiplier(attackTable, true)
				dot.SnapshotBaseDamage = baseDamageTick * float64(dot.GetStacks())
			},

			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				// Under Forever each tick reads the damage multipliers as they stand, not as the
				// last dose found them, as wowsims/forever's ticks do (user ruling 2026-12-27;
				// Forever's Warcraft Logs: ticks 3 to 9 sec after Venom faded came to 0.770 of the
				// Venom-up ticks, 66 ticks from 8 rogues, and only 6 of 190 were above 0.9). The logs
				// tested Venom only; the rest of the multiplier (Sayge's, a school bonus) goes live
				// with it, and attack power already did.
				if sim.IsForever() {
					attackTable := dot.Spell.Unit.AttackTables[target.UnitIndex][dot.Spell.CastType]
					dot.SnapshotAttackerMultiplier = dot.Spell.AttackerDamageMultiplier(attackTable, true)
				}
				if apPerTick > 0 {
					dot.SnapshotBaseDamage = (baseDamageTick + apPerTick*dot.Spell.MeleeAttackPower(target)) * float64(dot.GetStacks())
				}
				dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
			},
		},
	})

	rogue.DeadlyPoison = rogue.makeDeadlyPoison()
}

func (rogue *Rogue) registerWoundPoisonSpell() {
	woundPoisonDebuffAura := core.Aura{
		Label:     "WoundPoison-" + strconv.Itoa(int(rogue.Index)),
		Tag:       core.PoisonDebuffTag, // Deadly Poison's dot is tagged as a SpellFlagPoison dot (dot.go)
		ActionID:  core.ActionID{SpellID: 13219},
		MaxStacks: 5,
		Duration:  time.Second * 15,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			// all healing effects used on target reduced by x, stacks 5 times
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			// undo reduced healing effects used on targets
		},
	}

	rogue.woundPoisonDebuffAuras = rogue.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return target.RegisterAura(woundPoisonDebuffAura)
	})
	rogue.WoundPoison = rogue.makeWoundPoison()
}

///////////////////////////////////////////////////////////////////////////
//                              Make Poisons
///////////////////////////////////////////////////////////////////////////

// Make a source based variant of Instant Poison
func (rogue *Rogue) makeInstantPoison() *core.Spell {
	baseDamageByLevel := rankAt(rogue.Level, map[int32]float64{
		20: 13, 28: 20, 36: 29, 44: 45, 52: 62, 60: 76,
	})
	damageVariance := rankAt(rogue.Level, map[int32]float64{
		20: 4, 28: 6, 36: 8, 44: 12, 52: 18, 60: 24,
	})
	spellID := rankSpellID(rogue.Level, map[int32]int32{
		20: 8679, 28: 8686, 36: 8688, 44: 11338, 52: 11339, 60: 11340,
	})
	apCoefficient := core.TernaryFloat64(rogue.Env.IsForever(), instantPoisonAPCoefficient, 0)
	// Dec 7: Instant Poison damage +20% (Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7) is
	// the client's roll of server hotfix push 114623 (class_tuning_1207.go); the attack power part
	// rose with it (instantPoisonAPCoefficient). Vile Poisons and Venom multiply on top of it.
	if rogue.Env.IsForever() {
		baseDamageByLevel, damageVariance = rankAt(rogue.Level, foreverInstantPoison1207).roll()
	}

	return rogue.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: spellID},
		SpellSchool: core.SpellSchoolNature,
		DefenseType: core.DefenseTypeMagic,
		ProcMask:    core.ProcMaskSpellDamageProc,
		Flags:       core.SpellFlagPoison | core.SpellFlagPassiveSpell | SpellFlagRoguePoison,

		DamageMultiplier: rogue.getPoisonDamageMultiplier(),
		ThreatMultiplier: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			baseDamage := sim.Roll(baseDamageByLevel, baseDamageByLevel+damageVariance) + apCoefficient*spell.MeleeAttackPower(target)
			spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMagicHitAndCrit)
		},
	})
}

func (rogue *Rogue) makeDeadlyPoison() *core.Spell {
	return rogue.RegisterSpell(core.SpellConfig{
		ActionID: core.ActionID{SpellID: rogue.deadlyPoisonTick.SpellID},
		Flags:    core.SpellFlagPoison | core.SpellFlagPassiveSpell | SpellFlagRoguePoison,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			// Landing the poison only applies it, like in game, so we log no hit for 0 damage.
			// A resist is still logged.
			result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHit)
			if !result.Landed() {
				spell.DealOutcome(sim, result)
				return
			}
			spell.DisposeResult(result)

			dot := rogue.deadlyPoisonTick.Dot(target)

			dot.ApplyOrRefresh(sim)
			if dot.GetStacks() < dot.MaxStacks {
				dot.AddStack(sim)
			}
			dot.TakeSnapshot(sim, true)
		},
	})
}

// Make a source based variant of Wound Poison
func (rogue *Rogue) makeWoundPoison() *core.Spell {
	return rogue.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: 13219},
		SpellSchool: core.SpellSchoolNature,
		DefenseType: core.DefenseTypeMagic,
		ProcMask:    core.ProcMaskSpellDamageProc,
		Flags:       core.SpellFlagPoison | core.SpellFlagPassiveSpell | SpellFlagRoguePoison,

		DamageMultiplier: rogue.getPoisonDamageMultiplier(),
		ThreatMultiplier: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			// Landing the poison only applies it, like in game, so we log no hit for 0 damage.
			// A resist is still logged.
			result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHit)
			if !result.Landed() {
				spell.DealOutcome(sim, result)
				return
			}
			spell.DisposeResult(result)

			aura := rogue.woundPoisonDebuffAuras.Get(target)
			if !aura.IsActive() {
				aura.Activate(sim)
				aura.SetStacks(sim, 1)
				return
			}

			if aura.GetStacks() < 5 {
				aura.Refresh(sim)
				aura.AddStack(sim)
				return
			}
			aura.Refresh(sim)
		},
	})
}
