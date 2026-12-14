package core

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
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
	ts.damageTaken(&Simulation{}, unit, 60)

	if ts.lives(0) {
		t.Errorf("the replay kept health over the dropped max health: lived through 60 damage at 50 max health")
	}
	if ts.lives(1e9) {
		t.Errorf("no stand-in heal came before the damage, yet the replay lived")
	}

	// A heal after the drop still caps at the lower max health.
	ts.reset()
	ts.startHealth = 50
	ts.healTaken(&Simulation{}, unit, 1000, &ResourceMetrics{})
	ts.damageTaken(&Simulation{}, unit, 49)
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
			ts.damageTaken(&Simulation{}, unit, 30)
			ts.healTaken(&Simulation{}, unit, 10*2, m)
			ts.damageTaken(&Simulation{}, unit, 150)
			ts.healTaken(&Simulation{}, unit, 10*2, m)
			ts.damageTaken(&Simulation{}, unit, 10)
		}},
		{"the first hit", func(ts *tankScore) {
			ts.damageTaken(&Simulation{}, unit, 150)
			ts.healTaken(&Simulation{}, unit, 10*2, m)
			ts.damageTaken(&Simulation{}, unit, 10)
		}},
		{"after a self-heal top-off", func(ts *tankScore) {
			ts.damageTaken(&Simulation{}, unit, 40)
			ts.healTaken(&Simulation{}, unit, 10*2, m)
			ts.healTaken(&Simulation{}, unit, 60, &ResourceMetrics{})
			ts.damageTaken(&Simulation{}, unit, 120)
			ts.healTaken(&Simulation{}, unit, 10*2, m)
			ts.damageTaken(&Simulation{}, unit, 30)
		}},
	} {
		ts := &tankScore{replay: true, hps: 10, streamMetrics: m}
		ts.startHealth = 100
		c.events(ts)
		if ts.lives(1e9) {
			t.Errorf("%s: lived through a 150 hit on 100 max health at 1e9 HPS", c.name)
		}
		if got := ts.leastHps(ts.hps); !math.IsInf(got, 1) {
			t.Errorf("%s: leastHps = %v, want +Inf: a one-shot from full kills at any HPS", c.name, got)
		}
	}
}

// The badge's replay heals at the logs' rate for the tank's state at each stand-in heal: tanking
// when the boss swung at it within 2 s, bleeding when a bleed ticked within 1 s, off otherwise.
func TestTankScoreReactiveHealingRatePerState(t *testing.T) {
	ts := &tankScore{
		reactive:   &proto.ReactiveHealing{Tanking: 700, TankingBleeding: 1000, Off: 300},
		swingTimes: []float64{10, 12},
		bleedTimes: []float64{11.5},
	}
	for _, c := range []struct {
		at, want float64
	}{
		{9, 700},     // a swing 1 s later
		{11.8, 1000}, // tanking, a tick 0.3 s ago
		{13.9, 700},  // the last swing 1.9 s ago, the tick 2.4 s ago
		{14.5, 300},  // nothing near
		{11.5, 1000},
	} {
		if got := ts.reactiveRate(c.at); got != c.want {
			t.Errorf("rate at %v s = %v, want %v", c.at, got, c.want)
		}
	}
	// No bleeding rate off the boss: a tick there heals at the off rate.
	ts.bleedTimes = []float64{20}
	if got := ts.reactiveRate(20); got != 300 {
		t.Errorf("off and bleeding with no rate = %v, want the off rate 300", got)
	}

	// The replay heals at a scale k of those rates: 2 s of stand-in healing while tanking heals
	// k × 1400, while off k × 600, and 2000 − 1500 + heal must stay over 1800.
	unit := &Unit{}
	unit.healthBar.unit = unit
	unit.stats[stats.Health] = 2000
	m := &ResourceMetrics{}
	for _, c := range []struct {
		name         string
		swings       []float64
		rate, leastK float64
	}{
		{"tanking", []float64{1}, 700, 1300.0 / 1400},
		{"off", nil, 300, 1300.0 / 600},
	} {
		ts := &tankScore{replay: true, hps: 500, streamMetrics: m, reactive: ts.reactive, swingTimes: c.swings}
		ts.startHealth = 2000
		at := func(s float64) *Simulation { return &Simulation{CurrentTime: DurationFromSeconds(s)} }
		ts.damageTaken(at(1), unit, 1500)
		ts.healTaken(at(2), unit, 500*2, m)
		ts.damageTaken(at(2.5), unit, 1800)
		if got := ts.atLogsRates(); got != c.rate {
			t.Errorf("%s: the rates' mean %v, want %v", c.name, got, c.rate)
		}
		if got := ts.leastHps(1); math.Abs(got-c.leastK) > 1e-5*c.leastK {
			t.Errorf("%s: least scale %v, want %v", c.name, got, c.leastK)
		}
	}
}

// A tank's health for the boss's handoffs heals without a break at the logs' rate for its state: tanking
// for 2 s after a swing, bleeding for 1 s after a tick, off the boss after.
func TestSwapHealthHealsByState(t *testing.T) {
	unit := &Unit{}
	unit.healthBar.unit = unit
	unit.stats[stats.Health] = 10000
	unit.PseudoStats.HealingTakenMultiplier = 1
	h := &swapHealth{unit: unit, rates: &proto.ReactiveHealing{Tanking: 700, TankingBleeding: 1000, Off: 300}}
	sim := &Simulation{}
	h.reset(sim)
	h.health = 0
	h.lastSwing, h.lastBleed = 0, 0.5
	sim.CurrentTime = DurationFromSeconds(4)
	// 0 to 1.5 s tanking and bleeding, 1.5 to 2 s tanking, 2 to 4 s off: 1500 + 350 + 600.
	if got := h.share(sim) * 10000; math.Abs(got-2450) > 1e-6 {
		t.Errorf("healed %v, want 2450", got)
	}
}
