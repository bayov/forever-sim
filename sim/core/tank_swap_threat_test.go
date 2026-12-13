package core

import (
	"math"
	"testing"
	"time"
)

// Under taunt rules the holder's threat never drops at a swap and grows by what the holder makes:
// SafeDPS follows it, not the scored tank's own threat (docs/tank_sim.md, Tank swaps).
func TestSwapThreatFollowsHolder(t *testing.T) {
	a, b := &Unit{Label: "A"}, &Unit{Label: "B"}
	boss := &Unit{Type: EnemyUnit, CurrentTarget: a}
	ts := &tankScore{dpsStart: 2, threatPerDamage: 1, pullRatio: 1}
	ts.reset()
	st := &swapThreat{boss: boss, ts: ts, threat: map[*Unit]float64{a: 0, b: 0}}
	sim := &Simulation{}
	at := func(s float64) { sim.CurrentTime = time.Duration(s * float64(time.Second)) }

	at(1)
	st.booked(sim, a, 1000) // A holds: counts
	st.booked(sim, b, 300)  // B waits
	if ts.threat != 1000 {
		t.Fatalf("holder threat %.0f, want A's 1000", ts.threat)
	}
	at(10)
	st.taunt(sim, a, b) // B taunts: up to A's 1000
	boss.CurrentTarget = b
	if st.threat[b] != 1000 || ts.threat != 1000 {
		t.Fatalf("after B's taunt: B %.0f, holder %.0f, want 1000 and 1000", st.threat[b], ts.threat)
	}
	at(15)
	st.booked(sim, b, 500) // B holds: counts
	st.booked(sim, a, 700) // A off the boss keeps its own
	if ts.threat != 1500 {
		t.Fatalf("holder threat %.0f, want B's 1500", ts.threat)
	}
	at(20)
	st.taunt(sim, b, a) // A taunts back: its own 1700 is the highest
	boss.CurrentTarget = a
	if ts.threat != 1700 || st.threat[a] != 1700 {
		t.Fatalf("after A's taunt back: holder %.0f, A %.0f, want 1700", ts.threat, st.threat[a])
	}
	// SafeDPS is the lowest holder threat a second since dpsStart seen at the bookings: 1000 over 13 s
	// just before B's 500 at 15 s (B's taunt at 10 s saw 1000 over 8 s, A's at 20 s 1500 over 18 s).
	if want := 1000.0 / 13; math.Abs(ts.safeMin-want) > 1e-9 {
		t.Errorf("safeMin %.3f, want %.3f", ts.safeMin, want)
	}
	st.reset()
	if st.threat[a] != 0 || st.threat[b] != 0 {
		t.Error("reset kept threat")
	}
}
