package core

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core/stats"
)

// The replay follows max health down as the live run does (unit.go cuts current health to a lower
// max health): a tank at 100 of 100 whose max health drops to 50 (Last Stand ending) and then takes
// 60 dies, where a replay that kept the old 100 would live on 40 (tank_mechanics-20261104-14).
func TestTankScoreReplayCapsAtMaxHealthDrop(t *testing.T) {
	unit := &Unit{}
	unit.healthBar.unit = unit
	unit.stats[stats.Health] = 100
	ts := &tankScore{replay: true, hps: 1}
	ts.startHealth = 100

	unit.stats[stats.Health] = 50
	ts.damageTaken(unit, 60)

	if ts.lives(0) {
		t.Errorf("the replay kept health over the dropped max health: lived through 60 damage at 50 max health")
	}
	if ts.lives(1e9) {
		t.Errorf("no stand-in heal came before the damage, yet the replay lived")
	}

	// A heal after the drop still caps at the lower max health.
	ts.reset()
	ts.startHealth = 50
	ts.healTaken(unit, 1000, &ResourceMetrics{})
	ts.damageTaken(unit, 49)
	if !ts.lives(0) {
		t.Errorf("the tank at 50 of 50 died to 49 damage")
	}
}

// A heal's threat counts the health it restores, which reads the target's health. In a score's
// replay the tank's health is the stand-in healer's, so a self-heal books threat on the whole heal
// there, not on what this run's health leaves room for (tank_mechanics-20261104-16).
func TestHealingThreatReadsNoHealthInReplay(t *testing.T) {
	tank := &Unit{}
	tank.stats[stats.Health] = 1000
	tank.healthBar = healthBar{unit: tank, currentHealth: 900}
	tank.PseudoStats.ThreatMultiplier = 1
	spell := &Spell{Unit: tank, ThreatMultiplier: 1}
	result := &SpellResult{Target: tank, Damage: 300, Outcome: OutcomeHit}
	if got := spell.healingThreat(result); got != 50 {
		t.Errorf("live run: heal threat %v, want 50 (100 effective healing)", got)
	}
	tank.tankScore = &tankScore{replay: true}
	if got := spell.healingThreat(result); got != 150 {
		t.Errorf("replay: heal threat %v, want 150 (the whole 300 heal)", got)
	}
}

// A one-shot from full health kills at any HPS: a tank of 100 max health that a stand-in heal tops
// off and then takes 150 needs +Inf, the death floor. The replay used to save a restart point after
// the killing hit, so a higher HPS restarted past the death and lived (tank_impl audit, 2026-12-13).
func TestTankScoreOneShotFromFullNeedsInf(t *testing.T) {
	unit := &Unit{}
	unit.healthBar.unit = unit
	unit.stats[stats.Health] = 100
	m := &ResourceMetrics{}

	for _, c := range []struct {
		name   string
		events func(ts *tankScore)
	}{
		{"after a stand-in top-off", func(ts *tankScore) {
			ts.damageTaken(unit, 30)
			ts.healTaken(unit, 10*2, m)
			ts.damageTaken(unit, 150)
			ts.healTaken(unit, 10*2, m)
			ts.damageTaken(unit, 10)
		}},
		{"the first hit", func(ts *tankScore) {
			ts.damageTaken(unit, 150)
			ts.healTaken(unit, 10*2, m)
			ts.damageTaken(unit, 10)
		}},
		{"after a self-heal top-off", func(ts *tankScore) {
			ts.damageTaken(unit, 40)
			ts.healTaken(unit, 10*2, m)
			ts.healTaken(unit, 60, &ResourceMetrics{})
			ts.damageTaken(unit, 120)
			ts.healTaken(unit, 10*2, m)
			ts.damageTaken(unit, 30)
		}},
	} {
		ts := &tankScore{replay: true, hps: 10, streamMetrics: m}
		ts.startHealth = 100
		c.events(ts)
		if ts.lives(1e9) {
			t.Errorf("%s: lived through a 150 hit on 100 max health at 1e9 HPS", c.name)
		}
		if got := ts.leastHps(); !math.IsInf(got, 1) {
			t.Errorf("%s: leastHps = %v, want +Inf: a one-shot from full kills at any HPS", c.name, got)
		}
	}
}
