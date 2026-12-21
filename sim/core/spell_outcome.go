package core

import (
	"fmt"

	"github.com/wowsims/classic/sim/core/stats"
)

// This function should do 3 things:
//  1. Set the Outcome of the hit effect.
//  2. Update spell outcome metrics.
//  3. Modify the damage if necessary.
type OutcomeApplier func(sim *Simulation, result *SpellResult, attackTable *AttackTable)

func (spell *Spell) OutcomeAlwaysHit(_ *Simulation, result *SpellResult, _ *AttackTable) {
	result.Outcome = OutcomeHit
	spell.SpellMetrics()[result.Target.UnitIndex].Hits++
}

// Hit without Hits++ counter
func (spell *Spell) OutcomeAlwaysHitNoHitCounter(_ *Simulation, result *SpellResult, _ *AttackTable) {
	result.Outcome = OutcomeHit
}

func (spell *Spell) OutcomeAlwaysMiss(_ *Simulation, result *SpellResult, _ *AttackTable) {
	result.Outcome = OutcomeMiss
	result.Damage = 0
	spell.SpellMetrics()[result.Target.UnitIndex].Misses++
}

func (dot *Dot) OutcomeTick(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	isPartialResist := result.DidResist()

	if dot.canCrit(sim) && dot.critCheck(sim, result.Target, attackTable) {
		result.Outcome = OutcomeCrit
		result.Damage *= dot.tickCritMultiplier(attackTable)
		dot.Spell.SpellMetrics()[result.Target.UnitIndex].CritTicks++
		if isPartialResist {
			dot.Spell.SpellMetrics()[result.Target.UnitIndex].ResistedCritTicks++
		}
		return
	}

	result.Outcome = OutcomeHit
	dot.Spell.SpellMetrics()[result.Target.UnitIndex].Ticks++
	if isPartialResist {
		dot.Spell.SpellMetrics()[result.Target.UnitIndex].ResistedTicks++
	}
}

// Dots that roll to hit on every tick instead of once on application need the hit check
// in front of the shared tick outcome.
func (dot *Dot) OutcomeMagicHitAndTick(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	if !dot.Spell.MagicHitCheck(sim, attackTable) {
		result.Outcome = OutcomeMiss
		result.Damage = 0
		dot.Spell.SpellMetrics()[result.Target.UnitIndex].Misses++
		return
	}

	dot.OutcomeTick(sim, result, attackTable)
}

func (dot *Dot) OutcomeTickPhysicalCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	isPartialResist := result.DidResist()

	if dot.Spell.PhysicalCritCheck(sim, attackTable) {
		result.Outcome = OutcomeCrit
		result.Damage *= dot.tickCritMultiplier(attackTable)
		dot.Spell.SpellMetrics()[result.Target.UnitIndex].CritTicks++
		if isPartialResist {
			dot.Spell.SpellMetrics()[result.Target.UnitIndex].ResistedCritTicks++
		}
	} else {
		result.Outcome = OutcomeHit
		dot.Spell.SpellMetrics()[result.Target.UnitIndex].Ticks++
		if isPartialResist {
			dot.Spell.SpellMetrics()[result.Target.UnitIndex].ResistedTicks++
		}
	}
}

func (dot *Dot) OutcomeSnapshotCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	isPartialResist := result.DidResist()

	if sim.RandomFloat("Snapshot Crit Roll") < dot.SnapshotCritChance {
		result.Outcome = OutcomeCrit
		result.Damage *= dot.tickCritMultiplier(attackTable)
		dot.Spell.SpellMetrics()[result.Target.UnitIndex].CritTicks++
		if isPartialResist {
			dot.Spell.SpellMetrics()[result.Target.UnitIndex].ResistedCritTicks++
		}
	} else {
		result.Outcome = OutcomeHit
		dot.Spell.SpellMetrics()[result.Target.UnitIndex].Ticks++
		if isPartialResist {
			dot.Spell.SpellMetrics()[result.Target.UnitIndex].ResistedTicks++
		}
	}
}

func (dot *Dot) OutcomeMagicHitAndSnapshotCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	if dot.Spell.MagicHitCheck(sim, attackTable) {
		isPartialResist := result.DidResist()

		if sim.RandomFloat("Snapshot Crit Roll") < dot.SnapshotCritChance {
			result.Outcome = OutcomeCrit
			result.Damage *= dot.tickCritMultiplier(attackTable)
			dot.Spell.SpellMetrics()[result.Target.UnitIndex].CritTicks++
			if isPartialResist {
				dot.Spell.SpellMetrics()[result.Target.UnitIndex].ResistedCritTicks++
			}
		} else {
			result.Outcome = OutcomeHit
			dot.Spell.SpellMetrics()[result.Target.UnitIndex].Ticks++
			if isPartialResist {
				dot.Spell.SpellMetrics()[result.Target.UnitIndex].ResistedTicks++
			}
		}
	} else {
		result.Outcome = OutcomeMiss
		result.Damage = 0
		dot.Spell.SpellMetrics()[result.Target.UnitIndex].Misses++
	}
}

func (spell *Spell) OutcomeMagicHitAndCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMagicHitAndCrit(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeMagicHitAndCritNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMagicHitAndCrit(sim, result, attackTable, false)
}
func (spell *Spell) outcomeMagicHitAndCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	isPartialResist := result.DidResist()
	if spell.MagicHitCheck(sim, attackTable) {
		if spell.MagicCritCheck(sim, result.Target) {
			result.Outcome = OutcomeCrit
			result.Damage *= spell.CritMultiplier(attackTable)
			if countHits {
				spell.SpellMetrics()[result.Target.UnitIndex].Crits++
				if isPartialResist {
					spell.SpellMetrics()[result.Target.UnitIndex].ResistedCrits++
				}
			}
		} else {
			result.Outcome = OutcomeHit
			if countHits {
				spell.SpellMetrics()[result.Target.UnitIndex].Hits++
				if isPartialResist {
					spell.SpellMetrics()[result.Target.UnitIndex].ResistedHits++
				}
			}
		}
	} else {
		result.Outcome = OutcomeMiss
		result.Damage = 0
		if countHits {
			spell.SpellMetrics()[result.Target.UnitIndex].Misses++
		}
	}
}

func (spell *Spell) OutcomeMagicCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMagicCrit(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeMagicCritNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMagicCrit(sim, result, attackTable, false)
}
func (spell *Spell) outcomeMagicCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	isPartialResist := result.DidResist()

	if spell.MagicCritCheck(sim, result.Target) {
		result.Outcome = OutcomeCrit
		result.Damage *= spell.CritMultiplier(attackTable)
		if countHits {
			spell.SpellMetrics()[result.Target.UnitIndex].Crits++
			if isPartialResist {
				spell.SpellMetrics()[result.Target.UnitIndex].ResistedCrits++
			}
		}
	} else {
		result.Outcome = OutcomeHit
		if countHits {
			spell.SpellMetrics()[result.Target.UnitIndex].Hits++
			if isPartialResist {
				spell.SpellMetrics()[result.Target.UnitIndex].ResistedHits++
			}
		}
	}
}

func (spell *Spell) OutcomeHealing(_ *Simulation, result *SpellResult, _ *AttackTable) {
	spell.outcomeHealing(nil, result, nil, true)
}
func (spell *Spell) OutcomeHealingNoHitCounter(_ *Simulation, result *SpellResult, _ *AttackTable) {
	spell.outcomeHealing(nil, result, nil, false)
}
func (spell *Spell) outcomeHealing(_ *Simulation, result *SpellResult, _ *AttackTable, countHits bool) {
	isPartialResist := result.DidResist()
	result.Outcome = OutcomeHit
	if countHits {
		spell.SpellMetrics()[result.Target.UnitIndex].Hits++
		if isPartialResist {
			spell.SpellMetrics()[result.Target.UnitIndex].ResistedHits++
		}
	}
}

func (spell *Spell) OutcomeHealingCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeHealingCrit(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeHealingCritNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeHealingCrit(sim, result, attackTable, false)
}
func (spell *Spell) outcomeHealingCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	isPartialResist := result.DidResist()

	if spell.HealingCritCheck(sim) {
		result.Outcome = OutcomeCrit
		result.Damage *= spell.CritMultiplier(attackTable)
		if countHits {
			spell.SpellMetrics()[result.Target.UnitIndex].Crits++
			if isPartialResist {
				spell.SpellMetrics()[result.Target.UnitIndex].ResistedCrits++
			}
		}
	} else {
		result.Outcome = OutcomeHit
		if countHits {
			spell.SpellMetrics()[result.Target.UnitIndex].Hits++
			if isPartialResist {
				spell.SpellMetrics()[result.Target.UnitIndex].ResistedHits++
			}
		}
	}
}

func (spell *Spell) OutcomeTickMagicHit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	if spell.MagicHitCheck(sim, attackTable) {
		result.Outcome = OutcomeHit
	} else {
		result.Outcome = OutcomeMiss
		result.Damage = 0
	}
}

func (spell *Spell) OutcomeMagicHit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMagicHit(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeMagicHitNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMagicHit(sim, result, attackTable, false)
}
func (spell *Spell) outcomeMagicHit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	if spell.MagicHitCheck(sim, attackTable) {
		isPartialResist := result.DidResist()
		result.Outcome = OutcomeHit
		if countHits {
			spell.SpellMetrics()[result.Target.UnitIndex].Hits++
			if isPartialResist {
				spell.SpellMetrics()[result.Target.UnitIndex].ResistedHits++
			}
		}
	} else {
		result.Outcome = OutcomeMiss
		result.Damage = 0
		if countHits {
			spell.SpellMetrics()[result.Target.UnitIndex].Misses++
		}
	}
}

func (spell *Spell) OutcomeMeleeWhite(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeWhite(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeMeleeWhiteNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeWhite(sim, result, attackTable, false)
}
func (spell *Spell) outcomeMeleeWhite(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	unit := spell.Unit
	if unit.PseudoStats.HitTakesAllAvoidance {
		spell.outcomeMeleeWhiteHitTakesAllAvoidance(sim, result, attackTable, countHits)
		return
	}
	// Under Forever, Windfury Totem's strike (since the Nov 13-14 hotfixes, push 114060) is a
	// main-hand special: it never glances and takes no dual wield miss penalty. Settled 2026-12-07
	// on the user's logs, Nov 14 to Dec 1 (notes.md, All classes), as wowsims/forever has it. Its
	// procs, Rage and the rest stay a white swing's.
	if sim.IsForever() && spell.ProcMask == ProcMaskMeleeMHAuto && unit.AutoAttacks.IsWindfuryTotemAttack() {
		spell.outcomeMeleeSpecialHitAndCrit(sim, result, attackTable, countHits)
		return
	}
	roll := sim.RandomFloat("White Hit Table")
	glanceRoll := sim.RandomFloat("White Hit Glancing Penalty")
	chance := 0.0

	if unit.PseudoStats.InFrontOfTarget {
		if !result.applyAttackTableMiss(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableDodge(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableParry(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableGlance(spell, attackTable, roll, &chance, glanceRoll, countHits) &&
			!result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableCrit(spell, attackTable, roll, &chance, countHits) {
			result.applyAttackTableHit(spell, countHits)
		}
	} else {
		if !result.applyAttackTableMiss(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableDodge(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableGlance(spell, attackTable, roll, &chance, glanceRoll, countHits) &&
			!result.applyAttackTableCrit(spell, attackTable, roll, &chance, countHits) {
			result.applyAttackTableHit(spell, countHits)
		}
	}
}

// A white swing whose hit takes misses, dodges and parries off by the same share: the swing is
// avoided max(0, miss + dodge + parry - hit) of the time, split between the three as their base
// chances are. While the hit is below the miss chance this avoids as often as the usual table,
// which takes the hit off the misses alone; past it, the hit goes on taking dodges and parries.
// Summon Hawk's hawk (EV-0074: 455,452 hawk swings of 1,334 characters in 1,616 Warcraft Logs
// reports, 2026-11-24 to 11-26; 3.86% missed, 3.19% dodged and 0.64% parried at the owner's 0%
// hit, 0.13%, 0.08% and 0.03% at 5%).
func (spell *Spell) outcomeMeleeWhiteHitTakesAllAvoidance(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	unit := spell.Unit
	roll := sim.RandomFloat("White Hit Table")
	glanceRoll := sim.RandomFloat("White Hit Glancing Penalty")

	miss := attackTable.BaseMissChance
	if unit.AutoAttacks.IsDualWielding && !unit.PseudoStats.DisableDWMissPenalty {
		miss += 0.19
	}
	dodge, parry := 0.0, 0.0
	if !result.Target.PseudoStats.Stunned {
		expertise := attackTable.Attacker.stats[stats.Expertise] / 100
		dodge = max(0, attackTable.BaseDodgeChance-attackTable.Defender.PseudoStats.DodgeReduction-expertise)
		if unit.PseudoStats.InFrontOfTarget {
			parry = max(0, attackTable.BaseParryChance-expertise)
		}
	}
	share := 0.0
	if avoided := miss + dodge + parry; avoided > 0 {
		share = max(0, avoided-spell.PhysicalHitChance(attackTable)) / avoided
	}

	chance := miss * share
	avoid := func(outcome HitOutcome, counter *int32) bool {
		if roll >= chance {
			return false
		}
		result.Outcome = outcome
		if countHits {
			*counter++
		}
		result.Damage = 0
		return true
	}
	metrics := &spell.SpellMetrics()[result.Target.UnitIndex]
	if avoid(OutcomeMiss, &metrics.Misses) {
		return
	}
	chance += dodge * share
	if avoid(OutcomeDodge, &metrics.Dodges) {
		return
	}
	chance += parry * share
	if avoid(OutcomeParry, &metrics.Parries) {
		return
	}
	if !result.applyAttackTableGlance(spell, attackTable, roll, &chance, glanceRoll, countHits) &&
		!(unit.PseudoStats.InFrontOfTarget && result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits)) &&
		!result.applyAttackTableCrit(spell, attackTable, roll, &chance, countHits) {
		result.applyAttackTableHit(spell, countHits)
	}
}

func (spell *Spell) OutcomeMeleeSpecialHit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeSpecialHit(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeMeleeSpecialHitNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeSpecialHit(sim, result, attackTable, false)
}
func (spell *Spell) outcomeMeleeSpecialHit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	unit := spell.Unit
	roll := sim.RandomFloat("White Hit Table")
	chance := 0.0

	if unit.PseudoStats.InFrontOfTarget {
		if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableDodge(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableParry(spell, attackTable, roll, &chance, countHits) {
			result.applyAttackTableHit(spell, countHits)
		}
	} else {
		if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableDodge(spell, attackTable, roll, &chance, countHits) {
			result.applyAttackTableHit(spell, countHits)
		}
	}
}

func (spell *Spell) OutcomeMeleeSpecialHitAndCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeSpecialHitAndCrit(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeMeleeSpecialHitAndCritNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeSpecialHitAndCrit(sim, result, attackTable, false)
}
func (spell *Spell) outcomeMeleeSpecialHitAndCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	unit := spell.Unit
	roll := sim.RandomFloat("White Hit Table")
	chance := 0.0

	if unit.PseudoStats.InFrontOfTarget {
		if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableDodge(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableParry(spell, attackTable, roll, &chance, countHits) {
			if result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
				result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits)
			} else {
				if !result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits) {
					result.applyAttackTableHit(spell, countHits)
				}
			}
		}
	} else {
		if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableDodge(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
			result.applyAttackTableHit(spell, countHits)
		}
	}
}

func (spell *Spell) OutcomeMeleeWeaponSpecialHitAndCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeWeaponSpecialHitAndCrit(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeMeleeWeaponSpecialHitAndCritNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeWeaponSpecialHitAndCrit(sim, result, attackTable, false)
}

// Like OutcomeMeleeSpecialHitAndCrit, but blocks prevent crits (all weapon damage based attacks).
func (spell *Spell) outcomeMeleeWeaponSpecialHitAndCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	if spell.Unit.PseudoStats.InFrontOfTarget {
		roll := sim.RandomFloat("White Hit Table")
		chance := 0.0

		if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableDodge(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableParry(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
			result.applyAttackTableHit(spell, countHits)
		}
	} else {
		spell.outcomeMeleeSpecialHitAndCrit(sim, result, attackTable, countHits)
	}
}

// Like OutcomeMeleeWeaponSpecialHitAndCrit, but the target never blocks it, from the front either:
// missed, dodged and parried as the others, then a separate roll for the crit.
func (spell *Spell) OutcomeMeleeWeaponSpecialHitAndCritNoBlock(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	if spell.Unit.PseudoStats.InFrontOfTarget {
		roll := sim.RandomFloat("White Hit Table")
		chance := 0.0

		if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance, true) &&
			!result.applyAttackTableDodge(spell, attackTable, roll, &chance, true) &&
			!result.applyAttackTableParry(spell, attackTable, roll, &chance, true) &&
			!result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, true) {
			result.applyAttackTableHit(spell, true)
		}
	} else {
		spell.outcomeMeleeSpecialHitAndCrit(sim, result, attackTable, true)
	}
}

// Outcome for counted melee abilities matching:
// ✓ Miss
// ✓ Block
// ✓ Dodge
// ✓ Parry
// X Crit
func (spell *Spell) OutcomeMeleeWeaponSpecialNoCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeWeaponSpecialNoCrit(sim, result, attackTable, true)
}

// Outcome for un-counted melee abilities matching:
// ✓ Miss
// ✓ Block
// ✓ Dodge
// ✓ Parry
// X Crit
func (spell *Spell) OutcomeMeleeWeaponSpecialNoCritNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeWeaponSpecialNoCrit(sim, result, attackTable, false)
}
func (spell *Spell) outcomeMeleeWeaponSpecialNoCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	unit := spell.Unit
	roll := sim.RandomFloat("White Hit Table")
	chance := 0.0

	if unit.PseudoStats.InFrontOfTarget {
		if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableDodge(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableParry(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits) {
			result.applyAttackTableHit(spell, countHits)
		}
	} else {
		if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableDodge(spell, attackTable, roll, &chance, countHits) {
			result.applyAttackTableHit(spell, countHits)
		}
	}
}

// Outcome for counted melee abilities matching:
// ✓ Miss
// ✓ Block
// X Dodge
// X Parry
// ✓ Crit
func (spell *Spell) OutcomeMeleeSpecialNoDodgeParry(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeSpecialNoDodgeParry(sim, result, attackTable, true)
}

// Outcome for counted melee abilities matching:
// ✓ Miss
// ✓ Block
// X Dodge
// X Parry
// ✓ Crit
func (spell *Spell) OutcomeMeleeSpecialNoDodgeParryNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeSpecialNoDodgeParry(sim, result, attackTable, false)
}
func (spell *Spell) outcomeMeleeSpecialNoDodgeParry(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	roll := sim.RandomFloat("White Hit Table")
	chance := 0.0

	if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance, countHits) &&
		!result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits) &&
		!result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
		result.applyAttackTableHit(spell, countHits)
	}
}

// Outcome for counted melee abilities matching:
// ✓ Miss
// X Block
// X Dodge
// X Parry
// ✓ Crit
func (spell *Spell) OutcomeMeleeSpecialNoBlockDodgeParry(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeSpecialNoBlockDodgeParry(sim, result, attackTable, true)
}

// Outcome for un-counted melee abilities matching:
// ✓ Miss
// X Block
// X Dodge
// X Parry
// ✓ Crit
func (spell *Spell) OutcomeMeleeSpecialNoBlockDodgeParryNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeSpecialNoBlockDodgeParry(sim, result, attackTable, false)
}
func (spell *Spell) outcomeMeleeSpecialNoBlockDodgeParry(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	roll := sim.RandomFloat("White Hit Table")
	chance := 0.0

	if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance, countHits) &&
		!result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
		result.applyAttackTableHit(spell, countHits)
	}
}

// Outcome for counted melee abilities matching:
// ✓ Miss
// X Block
// X Dodge
// X Parry
// X Crit
func (spell *Spell) OutcomeMeleeSpecialNoBlockDodgeParryNoCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeSpecialNoBlockDodgeParryNoCrit(sim, result, attackTable, true)
}

// Outcome for un-counted melee abilities matching:
// ✓ Miss
// X Block
// X Dodge
// X Parry
// X Crit
func (spell *Spell) OutcomeMeleeSpecialNoBlockDodgeParryNoCritNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeSpecialNoBlockDodgeParryNoCrit(sim, result, attackTable, false)
}
func (spell *Spell) outcomeMeleeSpecialNoBlockDodgeParryNoCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	roll := sim.RandomFloat("White Hit Table")
	chance := 0.0

	if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance, countHits) {
		result.applyAttackTableHit(spell, countHits)
	}
}

// Outcome for counted melee abilities matching:
// X Miss
// X Block
// X Dodge
// X Parry
// ✓ Crit
func (spell *Spell) OutcomeMeleeSpecialCritOnly(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeSpecialCritOnly(sim, result, attackTable, true)
}

// Outcome for un-counted melee abilities matching:
// X Miss
// X Block
// X Dodge
// X Parry
// ✓ Crit
func (spell *Spell) OutcomeMeleeSpecialCritOnlyNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeSpecialCritOnly(sim, result, attackTable, false)
}
func (spell *Spell) outcomeMeleeSpecialCritOnly(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	if !result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
		result.applyAttackTableHit(spell, countHits)
	}
}

func (spell *Spell) OutcomeRangedHit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeRangedHit(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeRangedHitNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeRangedHit(sim, result, attackTable, false)
}
func (spell *Spell) outcomeRangedHit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	roll := sim.RandomFloat("White Hit Table")
	chance := 0.0

	if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance, countHits) {
		result.applyAttackTableHit(spell, countHits)
	}
}

func (spell *Spell) OutcomeRangedHitAndCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeRangedHitAndCrit(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeRangedHitAndCritNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeRangedHitAndCrit(sim, result, attackTable, false)
}
func (spell *Spell) outcomeRangedHitAndCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	roll := sim.RandomFloat("White Hit Table")
	chance := 0.0

	if spell.Unit.PseudoStats.InFrontOfTarget {
		if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance, countHits) {
			if result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
				result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits)
			} else {
				if !result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits) {
					result.applyAttackTableHit(spell, countHits)
				}
			}
		}
	} else {
		if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
			result.applyAttackTableHit(spell, countHits)
		}
	}
}

func (dot *Dot) OutcomeRangedHitAndCritSnapshot(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	dot.outcomeRangedHitAndCritSnapshot(sim, result, attackTable, true)
}
func (dot *Dot) OutcomeRangedHitAndCritSnapshotNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	dot.outcomeRangedHitAndCritSnapshot(sim, result, attackTable, false)
}
func (dot *Dot) outcomeRangedHitAndCritSnapshot(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	roll := sim.RandomFloat("White Hit Table")
	chance := 0.0

	if dot.Spell.Unit.PseudoStats.InFrontOfTarget {
		if !result.applyAttackTableMissNoDWPenalty(dot.Spell, attackTable, roll, &chance, countHits) {
			if result.applyAttackTableCritSeparateRollSnapshot(sim, dot, attackTable, countHits) {
				result.applyAttackTableBlock(dot.Spell, attackTable, roll, &chance, countHits)
			} else {
				if !result.applyAttackTableBlock(dot.Spell, attackTable, roll, &chance, countHits) {
					result.applyAttackTableHit(dot.Spell, countHits)
				}
			}
		}
	} else {
		if !result.applyAttackTableMissNoDWPenalty(dot.Spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableCritSeparateRollSnapshot(sim, dot, attackTable, countHits) {
			result.applyAttackTableHit(dot.Spell, countHits)
		}
	}
}

func (spell *Spell) OutcomeRangedHitAndCritNoBlock(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeRangedHitAndCritNoBlock(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeRangedHitAndCritNoBlockNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeRangedHitAndCritNoBlock(sim, result, attackTable, false)
}
func (spell *Spell) outcomeRangedHitAndCritNoBlock(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	roll := sim.RandomFloat("White Hit Table")
	chance := 0.0

	if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance, countHits) &&
		!result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
		result.applyAttackTableHit(spell, countHits)
	}
}

// A wand shot under Forever: the ranged weapon table's miss, which physical hit lowers and spell
// hit doesn't, then the caster's spell crit for the spell's 1.5 times. It has no dodge, parry or
// block (wowsims/forever 924140e5b2 and 365538219f: the logs show MISS as Shoot's only avoidance,
// 6 of 244 shots where the shooter's spells missed 0 of 2,166).
func (spell *Spell) OutcomeRangedHitAndMagicCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	roll := sim.RandomFloat("White Hit Table")
	chance := 0.0

	if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance, true) {
		spell.outcomeMagicCrit(sim, result, attackTable, true)
	}
}

func (spell *Spell) OutcomeRangedCritOnly(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeRangedCritOnly(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeRangedCritOnlyNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeRangedCritOnly(sim, result, attackTable, false)
}
func (spell *Spell) outcomeRangedCritOnly(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	// Block already checks for this, but we can skip the RNG roll which is expensive.
	if spell.Unit.PseudoStats.InFrontOfTarget {
		roll := sim.RandomFloat("White Hit Table")
		chance := 0.0

		if result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
			result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits)
		} else {
			if !result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits) {
				result.applyAttackTableHit(spell, countHits)
			}
		}
	} else {
		if !result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
			result.applyAttackTableHit(spell, countHits)
		}
	}
}

func (spell *Spell) OutcomeEnemyMeleeWhite(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeEnemyMeleeWhite(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeEnemyMeleeWhiteNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeEnemyMeleeWhite(sim, result, attackTable, false)
}
func (spell *Spell) outcomeEnemyMeleeWhite(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	roll := sim.RandomFloat("Enemy White Hit Table")
	chance := 0.0

	didHit := !result.applyEnemyAttackTableMiss(spell, attackTable, roll, &chance, countHits)
	// We can't avoid a swing that comes from behind (leveling_facing.go).
	leveling := sim.Encounter.leveling
	behind := leveling != nil && result.Target == leveling.player && leveling.swingFromBehind(sim)
	if !behind && !result.Target.IsCasting(sim) {
		didHit = didHit &&
			!result.applyEnemyAttackTableDodge(spell, attackTable, roll, &chance, countHits) &&
			!result.applyEnemyAttackTableParry(spell, attackTable, roll, &chance, countHits) &&
			!result.applyEnemyAttackTableBlock(spell, attackTable, roll, &chance, countHits)
	}

	if didHit && !result.applyEnemyAttackTableCrit(spell, attackTable, roll, &chance, countHits) {
		if didHit && !result.applyEnemyAttackTableCrush(spell, attackTable, roll, &chance, countHits) {
			result.applyAttackTableHit(spell, countHits)
		}
	}
}

func (result *SpellResult) applyAttackTableMiss(spell *Spell, attackTable *AttackTable, roll float64, chance *float64, countHits bool) bool {
	missChance := attackTable.BaseMissChance - spell.PhysicalHitChance(attackTable)
	if spell.Unit.AutoAttacks.IsDualWielding && !spell.Unit.PseudoStats.DisableDWMissPenalty {
		missChance += 0.19
	}
	*chance = max(0, missChance)

	if roll < *chance {
		result.Outcome = OutcomeMiss
		if countHits {
			spell.SpellMetrics()[result.Target.UnitIndex].Misses++
		}
		result.Damage = 0
		return true
	}
	return false
}

func (result *SpellResult) applyAttackTableMissNoDWPenalty(spell *Spell, attackTable *AttackTable, roll float64, chance *float64, countHits bool) bool {
	missChance := attackTable.BaseMissChance - spell.PhysicalHitChance(attackTable)
	*chance = max(0, missChance)

	if roll < *chance {
		result.Outcome = OutcomeMiss
		if countHits {
			spell.SpellMetrics()[result.Target.UnitIndex].Misses++
		}
		result.Damage = 0
		return true
	}
	return false
}

func (result *SpellResult) applyAttackTableBlock(spell *Spell, attackTable *AttackTable, roll float64, chance *float64, countHits bool) bool {
	if result.Target.PseudoStats.Stunned {
		return false
	}
	*chance += attackTable.BaseBlockChance
	if roll < *chance {
		isCrit := result.DidCrit()
		isPartialResist := result.DidResist()
		result.Outcome |= OutcomeBlock
		if countHits {
			if isCrit {
				spell.SpellMetrics()[result.Target.UnitIndex].BlockedCrits++
				spell.SpellMetrics()[result.Target.UnitIndex].Crits--
				if isPartialResist {
					spell.SpellMetrics()[result.Target.UnitIndex].ResistedCrits--
				}
			} else {
				spell.SpellMetrics()[result.Target.UnitIndex].Blocks++
			}
		}
		// Physical abilities tagged with "Completely Blocked" are fully blocked every time
		if spell.Flags.Matches(SpellFlagBinary) {
			result.Damage = 0
		} else {
			result.Damage = max(0, result.Damage-result.Target.BlockValue())
		}
		return true
	}
	return false
}

func (result *SpellResult) applyAttackTableDodge(spell *Spell, attackTable *AttackTable, roll float64, chance *float64, countHits bool) bool {
	if result.Target.PseudoStats.Stunned {
		return false
	}
	// In SoD this works like crit or hit chance.
	expertiseDodgeReduction := attackTable.Attacker.stats[stats.Expertise] / 100

	*chance += max(0, attackTable.BaseDodgeChance-attackTable.Defender.PseudoStats.DodgeReduction-expertiseDodgeReduction)

	if roll < *chance {
		result.Outcome = OutcomeDodge
		if countHits {
			spell.SpellMetrics()[result.Target.UnitIndex].Dodges++
		}
		result.Damage = 0
		return true
	}
	return false
}

func (result *SpellResult) applyAttackTableParry(spell *Spell, attackTable *AttackTable, roll float64, chance *float64, countHits bool) bool {
	if result.Target.PseudoStats.Stunned {
		return false
	}
	// In SoD this works like crit or hit chance.
	expertiseParryReduction := attackTable.Attacker.stats[stats.Expertise] / 100

	*chance += max(0, attackTable.BaseParryChance-expertiseParryReduction)

	if roll < *chance {
		result.Outcome = OutcomeParry
		if countHits {
			spell.SpellMetrics()[result.Target.UnitIndex].Parries++
		}
		result.Damage = 0
		return true
	}
	return false
}

func (result *SpellResult) applyAttackTableGlance(spell *Spell, attackTable *AttackTable, roll float64, chance *float64, glanceRoll float64, countHits bool) bool {
	*chance += attackTable.BaseGlanceChance

	if roll < *chance {
		result.Outcome = OutcomeGlance
		if countHits {
			spell.SpellMetrics()[result.Target.UnitIndex].Glances++
		}
		result.Damage *= attackTable.GlanceMultiplierMin + glanceRoll*(attackTable.GlanceMultiplierMax-attackTable.GlanceMultiplierMin)
		return true
	}
	return false
}

func (result *SpellResult) applyAttackTableCrit(spell *Spell, attackTable *AttackTable, roll float64, chance *float64, countHits bool) bool {
	*chance += spell.PhysicalCritChance(attackTable)

	if roll < *chance {
		isPartialResist := result.DidResist()
		result.Outcome = OutcomeCrit
		if countHits {
			spell.SpellMetrics()[result.Target.UnitIndex].Crits++
			if isPartialResist {
				spell.SpellMetrics()[result.Target.UnitIndex].ResistedCrits++
			}
		}
		result.Damage *= spell.CritMultiplier(attackTable)
		return true
	}
	return false
}

func (result *SpellResult) applyAttackTableCritSeparateRoll(sim *Simulation, spell *Spell, attackTable *AttackTable, countHits bool) bool {
	if spell.PhysicalCritCheck(sim, attackTable) {
		isPartialResist := result.DidResist()
		result.Outcome = OutcomeCrit
		if countHits {
			spell.SpellMetrics()[result.Target.UnitIndex].Crits++
			if isPartialResist {
				spell.SpellMetrics()[result.Target.UnitIndex].ResistedCrits++
			}
		}
		result.Damage *= spell.CritMultiplier(attackTable)
		return true
	}
	return false
}
func (result *SpellResult) applyAttackTableCritSeparateRollSnapshot(sim *Simulation, dot *Dot, attackTable *AttackTable, countHits bool) bool {
	if sim.RandomFloat("Physical Crit Roll") < dot.SnapshotCritChance {
		isPartialResist := result.DidResist()
		result.Outcome = OutcomeCrit
		result.Damage *= dot.tickCritMultiplier(attackTable)
		if countHits {
			dot.Spell.SpellMetrics()[result.Target.UnitIndex].CritTicks++
			if isPartialResist {
				dot.Spell.SpellMetrics()[result.Target.UnitIndex].ResistedCritTicks++
			}
		}
		return true
	}
	return false
}

func (result *SpellResult) applyAttackTableHit(spell *Spell, countHits bool) {
	isPartialResist := result.DidResist()
	result.Outcome = OutcomeHit

	if countHits {
		spell.SpellMetrics()[result.Target.UnitIndex].Hits++
		if isPartialResist {
			spell.SpellMetrics()[result.Target.UnitIndex].ResistedHits++
		}
	}
}

func (result *SpellResult) applyEnemyAttackTableMiss(spell *Spell, attackTable *AttackTable, roll float64, chance *float64, countHits bool) bool {
	missChance := attackTable.BaseMissChance + spell.Unit.PseudoStats.IncreasedMissChance +
		result.Target.stats[stats.Defense]*DefenseRatingToChanceReduction
	if spell.Unit.AutoAttacks.IsDualWielding && !spell.Unit.PseudoStats.DisableDWMissPenalty {
		missChance += 0.19
	}
	*chance = max(0, missChance)

	if roll < *chance {
		result.Outcome = OutcomeMiss
		if countHits {
			spell.SpellMetrics()[result.Target.UnitIndex].Misses++
		}
		result.Damage = 0
		return true
	}
	return false
}

func (result *SpellResult) applyEnemyAttackTableBlock(spell *Spell, attackTable *AttackTable, roll float64, chance *float64, countHits bool) bool {
	if !result.Target.PseudoStats.CanBlock || result.Target.PseudoStats.Stunned {
		return false
	}

	blockChance := attackTable.BaseBlockChance +
		result.Target.stats[stats.Block]/BlockRatingPerBlockChance/100
	*chance += max(0, blockChance)

	if roll < *chance {
		result.Outcome |= OutcomeBlock
		if countHits {
			spell.SpellMetrics()[result.Target.UnitIndex].Blocks++
		}
		result.Damage = max(0, result.Damage-result.Target.BlockValue())
		return true
	}
	return false
}

func (result *SpellResult) applyEnemyAttackTableDodge(spell *Spell, attackTable *AttackTable, roll float64, chance *float64, countHits bool) bool {
	if result.Target.PseudoStats.Stunned {
		return false
	}

	dodgeChance := attackTable.BaseDodgeChance +
		result.Target.GetStat(stats.Dodge)/100
	*chance += max(0, dodgeChance)

	if roll < *chance {
		result.Outcome = OutcomeDodge
		if countHits {
			spell.SpellMetrics()[result.Target.UnitIndex].Dodges++
		}
		result.Damage = 0
		return true
	}
	return false
}

func (result *SpellResult) applyEnemyAttackTableParry(spell *Spell, attackTable *AttackTable, roll float64, chance *float64, countHits bool) bool {
	if !result.Target.PseudoStats.CanParry || result.Target.PseudoStats.Stunned {
		return false
	}

	parryChance := attackTable.BaseParryChance +
		result.Target.GetStat(stats.Parry)/100
	*chance += max(0, parryChance)

	if roll < *chance {
		result.Outcome = OutcomeParry
		if countHits {
			spell.SpellMetrics()[result.Target.UnitIndex].Parries++
		}
		result.Damage = 0
		return true
	}
	return false
}

func (result *SpellResult) applyEnemyAttackTableCrit(spell *Spell, at *AttackTable, roll float64, chance *float64, countHits bool) bool {
	// "Base Melee Crit" is set as part of AttackTable
	critChance := at.BaseCritChance + spell.BonusCritRating/100
	// Crit reduction from bonus Defense of target (Talent, Gear, etc)
	critChance -= result.Target.stats[stats.Defense] * DefenseRatingToChanceReduction
	// Crit chance reduction (Rune: Just a Flesh Wound, etc)
	critChance -= result.Target.PseudoStats.ReducedCritTakenChance
	*chance += max(0, critChance)

	if roll < *chance {
		isPartialResist := result.DidResist()
		result.Outcome = OutcomeCrit
		if countHits {
			spell.SpellMetrics()[result.Target.UnitIndex].Crits++
			if isPartialResist {
				spell.SpellMetrics()[result.Target.UnitIndex].ResistedCrits++
			}
		}
		result.Damage *= 2
		return true
	}
	return false
}

func (result *SpellResult) applyEnemyAttackTableCrush(spell *Spell, at *AttackTable, roll float64, chance *float64, countHits bool) bool {
	if !at.Attacker.PseudoStats.CanCrush {
		return false
	}

	crushChance := at.BaseCrushChance
	*chance += max(0, crushChance)

	if roll < *chance {
		result.Outcome = OutcomeCrush
		if countHits {
			spell.SpellMetrics()[result.Target.UnitIndex].Crushes++
		}
		result.Damage *= 1.5
		return true
	}
	return false
}

// OutcomeEnemyMeleeSpecial is a boss's melee ability on a player (Cleave, Mortal Strike): its
// miss, dodge, parry and block on one roll, as the white swing's, then a crit on a roll of its
// own, and no crushing blow. A blocked hit can crit, and the block takes its value off after the
// crit doubles it. While the player casts, it can't dodge, parry or block.
//
// Under Forever a raid boss's doesn't crit (foreverSpecialCrits).
func (spell *Spell) OutcomeEnemyMeleeSpecial(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	roll := sim.RandomFloat("Enemy Special Hit Table")
	// A special attack has no dual wield miss, so the miss is the white swing's without it.
	chance := max(0, attackTable.BaseMissChance+spell.Unit.PseudoStats.IncreasedMissChance+
		result.Target.stats[stats.Defense]*DefenseRatingToChanceReduction)
	if roll < chance {
		result.Outcome = OutcomeMiss
		spell.SpellMetrics()[result.Target.UnitIndex].Misses++
		result.Damage = 0
		return
	}
	blocked := false
	if !result.Target.IsCasting(sim) {
		if result.applyEnemyAttackTableDodge(spell, attackTable, roll, &chance, true) ||
			result.applyEnemyAttackTableParry(spell, attackTable, roll, &chance, true) {
			return
		}
		if result.Target.PseudoStats.CanBlock && !result.Target.PseudoStats.Stunned {
			chance += max(0, attackTable.BaseBlockChance+result.Target.stats[stats.Block]/BlockRatingPerBlockChance/100)
			blocked = roll < chance
		}
	}

	critRoll := sim.RandomFloat("Enemy Special Crit Roll")
	critChance := 0.0
	crit := foreverSpecialCrits(spell.Unit) && result.applyEnemyAttackTableCrit(spell, attackTable, critRoll, &critChance, true)
	if blocked {
		result.Outcome |= OutcomeBlock
		if crit {
			// Booked once, as a blocked crit, as applyAttackTableBlock does.
			spell.SpellMetrics()[result.Target.UnitIndex].Crits--
			spell.SpellMetrics()[result.Target.UnitIndex].BlockedCrits++
		} else {
			spell.SpellMetrics()[result.Target.UnitIndex].Blocks++
		}
		result.Damage = max(0, result.Damage-result.Target.BlockValue())
	}
	if !crit && !blocked {
		result.applyAttackTableHit(spell, true)
	}
}

// foreverSpecialCrits says whether a mob's melee ability can crit. Under Forever a raid boss's don't:
// in the Warcraft Logs' Hyjal kills (2026-12-21, the 149 tank kills' 89 fights) its dodgeable
// abilities (Rupture, Vicious Bite, Gruesome Wail, Putrid Strike, Mournful Blow and five more) hit
// players about 2,400 times with no crit, where Classic's table gives about 110 (about 15 on the
// tanks, whose white swings crit at Classic's rate, and 95 on players at 300 Defense) and Forever's
// normal-mob rule about 10. Target.classic_crit gives Classic's crit back, and forever_crit the
// old rule (the white swing's, docs/tank_sim.md, Forever's boss crit), as a FOREVER_DATE before
// ForeverDec2MobCrit does. A mob under level 63 keeps its white swing's rule (newWeaponAttackTable);
// adds' and dungeon mobs' abilities aren't measured.
func foreverSpecialCrits(attacker *Unit) bool {
	return attacker.Env == nil || !attacker.Env.IsForever() || attacker.Level < 63 ||
		attacker.PseudoStats.ClassicCrit || attacker.PseudoStats.ForeverCrit ||
		!ForeverChangeLive(ForeverDec2MobCrit)
}

func (spell *Spell) OutcomeExpectedTick(_ *Simulation, _ *SpellResult, _ *AttackTable) {
	// result.Damage *= 1
}
func (spell *Spell) OutcomeExpectedMagicAlwaysHit(_ *Simulation, _ *SpellResult, _ *AttackTable) {
	// result.Damage *= 1
}
func (spell *Spell) OutcomeExpectedMagicHit(_ *Simulation, result *SpellResult, attackTable *AttackTable) {
	averageMultiplier := 1.0
	averageMultiplier -= spell.SpellChanceToMiss(attackTable)

	result.Damage *= averageMultiplier
}

func (spell *Spell) OutcomeExpectedMagicCrit(_ *Simulation, result *SpellResult, attackTable *AttackTable) {
	averageMultiplier := 1.0
	averageMultiplier += spell.SpellCritChance(result.Target) * (spell.CritMultiplier(attackTable) - 1)

	result.Damage *= averageMultiplier
}

func (spell *Spell) OutcomeExpectedMagicHitAndCrit(_ *Simulation, result *SpellResult, attackTable *AttackTable) {
	averageMultiplier := 1.0
	averageMultiplier -= spell.SpellChanceToMiss(attackTable)
	averageMultiplier += averageMultiplier * spell.SpellCritChance(result.Target) * (spell.CritMultiplier(attackTable) - 1)

	result.Damage *= averageMultiplier
}

func (dot *Dot) OutcomeExpectedMagicSnapshotCrit(_ *Simulation, result *SpellResult, attackTable *AttackTable) {
	averageMultiplier := 1.0
	averageMultiplier += dot.SnapshotCritChance * (dot.tickCritMultiplier(attackTable) - 1)

	result.Damage *= averageMultiplier
}

// CritMultiplier() returns the damage multiplier for critical strikes, based on CritDamageBonus and DefenseType.
// https://web.archive.org/web/20081014064638/http://elitistjerks.com/f31/t12595-relentless_earthstorm_diamond_-_melee_only/p4/
// https://github.com/TheGroxEmpire/TBC_DPS_Warrior_Sim/issues/30
func (spell *Spell) CritMultiplier(at *AttackTable) float64 {
	switch spell.DefenseType {
	case DefenseTypeNone:
		panic(fmt.Sprintf("using CritMultiplier() for spellID %d which has no DefenseType", spell.SpellID))
	case DefenseTypeMagic:
		return 1 + (1.5*at.CritMultiplier-1)*spell.CritDamageBonus
	default:
		return 1 + (2.0*at.CritMultiplier*at.Attacker.PseudoStats.MeleeCritMultiplier-1)*spell.CritDamageBonus
	}
}
