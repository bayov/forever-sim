package core

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// buttonScore is a replay of a tank of 1000 max health with the scoring's buttons, each known and on
// the cooldown given.
func buttonScore(scoring *proto.TankScoring, cooldown float64) (*tankScore, *Unit, *ResourceMetrics) {
	unit := &Unit{}
	unit.healthBar.unit = unit
	unit.stats[stats.Health] = 1000
	m := &ResourceMetrics{}
	ts := &tankScore{replay: true, hps: 100, streamMetrics: m, buttons: newTankButtons(scoring)}
	for _, b := range ts.buttons {
		b.known, b.cooldown = true, cooldown
	}
	ts.startHealth = 1000
	return ts, unit, m
}

func at(s float64) *Simulation { return &Simulation{CurrentTime: DurationFromSeconds(s)} }

// hit records a boss hit of the school with block taken off.
func hit(ts *tankScore, unit *Unit, t, damage, blocked float64, school SpellSchool) {
	ts.hitSchool, ts.hitBlocked = school, blocked
	ts.damageTaken(at(t), unit, damage)
}

// A spike that kills without Last Stand and not with it: 700 leaves 300 of 1000 (under 35%), Last
// Stand fires (max 1300, health 600), and the 550 a second later leaves 50. Without it, 300 − 550
// dies. 20 s later Last Stand ends and the health is cut to the 1000 max: a top-off then a 1050 hit
// kills.
func TestTankScoreLastStandSavesASpike(t *testing.T) {
	spike := func(ts *tankScore, unit *Unit) {
		hit(ts, unit, 1, 700, 0, SpellSchoolPhysical)
		hit(ts, unit, 2, 550, 0, SpellSchoolPhysical)
	}
	ts, unit, _ := buttonScore(&proto.TankScoring{}, 180)
	spike(ts, unit)
	if ts.lives(0) {
		t.Fatalf("lived through 1250 on 1000 health without Last Stand")
	}
	ts, unit, m := buttonScore(&proto.TankScoring{LastStandBelow: 0.35}, 180)
	spike(ts, unit)
	if !ts.lives(0) {
		t.Fatalf("Last Stand at 35%% didn't save the tank: 300 + 300 − 550 is 50")
	}
	if got := ts.leastHps(1); got != 0 {
		t.Errorf("least HPS with Last Stand = %v, want 0", got)
	}

	// Heals cap at 1300 while it lasts, and at 1000 after: 1200 over 1000 after it ends.
	ts.healTaken(at(5), unit, 10000, m)
	hit(ts, unit, 10, 1250, 0, SpellSchoolPhysical) // 1300 − 1250 = 50: lives under Last Stand
	ts.healTaken(at(15), unit, 10000, m)
	hit(ts, unit, 25, 1050, 0, SpellSchoolPhysical) // Last Stand ended at 21 s: 1000 − 1050
	if ts.lives(1e9) {
		t.Errorf("Last Stand's health outlived it: took 1050 at 1000 max health 4 s after it ended")
	}
}

// Shield Wall cuts damage 60% before the block comes off: a hit of 500 after a 100 block was 600, so
// 0.4 × 600 − 100 = 140. Barkskin cuts only Physical. Templar's Bulwark absorbs its max health.
func TestTankScoreButtonCuts(t *testing.T) {
	for _, c := range []struct {
		name    string
		scoring *proto.TankScoring
		school  SpellSchool
		want    float64 // the second hit's damage
	}{
		{"Shield Wall, blocked", &proto.TankScoring{ShieldWallBelow: 0.5}, SpellSchoolPhysical, 140},
		{"Barkskin, Physical", &proto.TankScoring{BarkskinBelow: 0.5}, SpellSchoolPhysical, 0.8*600 - 100},
		{"Barkskin, Frost", &proto.TankScoring{BarkskinBelow: 0.5}, SpellSchoolFrost, 500},
		{"Templar's Bulwark", &proto.TankScoring{TemplarsBulwarkBelow: 0.5}, SpellSchoolPhysical, 0},
		{"Stoneform, Physical", &proto.TankScoring{StoneformBelow: 0.5}, SpellSchoolPhysical, 0.9*600 - 100},
		{"Stoneform, Shadow", &proto.TankScoring{StoneformBelow: 0.5}, SpellSchoolShadow, 500},
	} {
		ts, unit, _ := buttonScore(c.scoring, 60)
		hit(ts, unit, 1, 600, 0, SpellSchoolPhysical) // 400 left: under 50%, the button fires
		hit(ts, unit, 2, 500, 100, c.school)
		ts.buttonState.reset(len(ts.buttons))
		ts.press(&ts.buttonState, &ts.events[0], ts.startHealth-ts.cut(&ts.buttonState, &ts.events[0]))
		if got := ts.cut(&ts.buttonState, &ts.events[1]); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%s: second hit %v, want %v", c.name, got, c.want)
		}
	}

	// A health cost (no school) is never cut.
	ts, unit, _ := buttonScore(&proto.TankScoring{ShieldWallBelow: 0.5}, 60)
	hit(ts, unit, 1, 600, 0, SpellSchoolPhysical)
	ts.damageTaken(at(2), unit, 100)
	ts.buttonState.reset(1)
	ts.press(&ts.buttonState, &ts.events[0], 400)
	if got := ts.cut(&ts.buttonState, &ts.events[1]); got != 100 {
		t.Errorf("Shield Wall cut a health cost: %v of 100", got)
	}
}

// A button fires once a cooldown and lasts its duration: Shield Wall's 12 s, then 4 min before the
// next. Two dips 20 s apart: the second takes its hit in full.
func TestTankScoreButtonCooldown(t *testing.T) {
	ts, unit, m := buttonScore(&proto.TankScoring{ShieldWallBelow: 0.5}, 240)
	hit(ts, unit, 1, 600, 0, SpellSchoolPhysical)
	hit(ts, unit, 2, 500, 0, SpellSchoolPhysical) // cut to 200
	ts.healTaken(at(5), unit, 10000, m)
	hit(ts, unit, 20, 600, 0, SpellSchoolPhysical) // Shield Wall ran out at 13 s and isn't ready
	hit(ts, unit, 21, 500, 0, SpellSchoolPhysical)
	if ts.lives(1e9) {
		t.Errorf("Shield Wall fired twice within its cooldown")
	}
	ts.buttons[0].cooldown = 15
	if !ts.lives(1e9) {
		t.Errorf("Shield Wall ready again after 15 s didn't fire")
	}
	ts.buttons[0].known = false
	if ts.lives(1e9) {
		t.Errorf("a button the tank doesn't have fired")
	}
}

// The least HPS falls with a button, on a flat stand-in stream and on the logs' rates (scale k):
// a tank of 1000 taking 400 a second for 10 s, healed by stand-in heals of units × HPS a second.
func TestTankScoreButtonLowersLeastHps(t *testing.T) {
	events := func(ts *tankScore, unit *Unit, m *ResourceMetrics) {
		for s := 1.0; s <= 10; s++ {
			hit(ts, unit, s, 400, 0, SpellSchoolPhysical)
			ts.healTaken(at(s+0.5), unit, ts.hps, m) // one unit
		}
	}
	for _, reactive := range []bool{false, true} {
		least := map[string]float64{}
		for name, scoring := range map[string]*proto.TankScoring{
			"none":        {},
			"Last Stand":  {LastStandBelow: 0.3},
			"Shield Wall": {ShieldWallBelow: 0.3},
			"Barkskin":    {BarkskinBelow: 0.3},
			"Bulwark":     {TemplarsBulwarkBelow: 0.3},
			"Stoneform":   {StoneformBelow: 0.3},
		} {
			ts, unit, m := buttonScore(scoring, 600)
			guess := ts.hps
			if reactive {
				ts.reactive = &proto.ReactiveHealing{Tanking: 300, Off: 100}
				ts.swingTimes = []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
			}
			events(ts, unit, m)
			if reactive {
				ts.atLogsRates()
				guess = 1
			}
			least[name] = ts.leastHps(guess)
		}
		for name, v := range least {
			if name != "none" && !(v < least["none"]) {
				t.Errorf("reactive %v: %s's least HPS %v isn't under none's %v", reactive, name, v, least["none"])
			}
		}
		// 1000 − 4000 + 9 heals before the 10th hit > 0: hps > 333.3.
		if got := least["none"]; !reactive && math.Abs(got-3000.0/9) > 1e-3 {
			t.Errorf("flat stream, no button: least HPS %v, want %v", got, 3000.0/9)
		}
	}
}

// A max health raise's fade takes its health away in the replay too, down to 1 (LoseMaxHealth), with
// and without buttons: 1000 hit to 400, then up 600 to 1000 of 1600 and down again to 400.
func TestTankScoreMaxHealthRaiseFades(t *testing.T) {
	for _, scoring := range []*proto.TankScoring{{}, {BarkskinBelow: 0.01}} {
		fade := func(between, after float64) bool {
			ts, unit, _ := buttonScore(scoring, 60)
			hit(ts, unit, 1, 600, 0, SpellSchoolPhysical)
			unit.stats[stats.Health] = 1600
			ts.healTaken(at(2), unit, 600, &ResourceMetrics{})
			if between > 0 {
				hit(ts, unit, 3, between, 0, SpellSchoolPhysical)
			}
			unit.stats[stats.Health] = 1000
			ts.maxHealthLost(at(17), unit, 600)
			hit(ts, unit, 18, after, 0, SpellSchoolPhysical)
			return ts.lives(0)
		}
		if !fade(0, 399) || fade(0, 401) {
			t.Errorf("%v: after the fade the tank should have 400 health", scoring)
		}
		if !fade(900, 0.5) || fade(900, 2) {
			t.Errorf("%v: a fade of more health than is left should leave 1", scoring)
		}
	}
}
