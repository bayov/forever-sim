package core

import "github.com/wowsims/classic/sim/core/stats"

// HealSnapshot is the caster's side of a direct heal, fixed when it was cast, for a heal that lands
// later at its own targets (Prayer of Mending's charges): the caster's healing power and healing
// multipliers. The target's side (its bonus healing taken, healing taken modifiers) and the crit
// roll stay with each heal.
type HealSnapshot struct {
	Power      float64
	Multiplier float64
}

// SnapshotHealing is the spell's caster side now.
func (spell *Spell) SnapshotHealing() HealSnapshot {
	return HealSnapshot{
		Power:      spell.Unit.GetStat(stats.SpellPower) + spell.Unit.GetStat(stats.HealingPower),
		Multiplier: spell.CasterHealingMultiplier(),
	}
}

// CalcAndDealSnapshotHealing is CalcAndDealHealing with the caster's side from snap.
func (spell *Spell) CalcAndDealSnapshotHealing(sim *Simulation, target *Unit, baseHealing float64, snap HealSnapshot, outcomeApplier OutcomeApplier) *SpellResult {
	if spell.BonusCoefficient > 0 {
		baseHealing += spell.BonusCoefficient * (snap.Power + target.PseudoStats.BonusHealingTaken)
	}
	result := spell.calcHealingInternal(sim, target, baseHealing, snap.Multiplier, outcomeApplier)
	spell.DealHealing(sim, result)
	return result
}
