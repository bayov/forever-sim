package healscore

import (
	"math"
	"testing"
)

// The search's bracket moves both ends: a failure over the line at 1 and 0.5 brackets [0.25, 0.5],
// never the stale [0.25, 1], and the bisection's first sim is inside it.
func TestCarrySearchBracketsBothWays(t *testing.T) {
	for _, line := range []float64{0.3, 0.7, 1.37, 5} {
		var simmed []float64
		failure := func(x float64) (float64, error) {
			simmed = append(simmed, x)
			return x / line, nil
		}
		c, err := CarrySearch(failure)
		if err != nil {
			t.Fatal(err)
		}
		if c.Capped() {
			t.Errorf("line %g: capped: %s", line, c.Warning())
		}
		if c.Lo > line || c.Hi < line {
			t.Errorf("line %g: bracket [%g, %g] misses it", line, c.Lo, c.Hi)
		}
		if math.Abs(c.K-line) > 1e-9 {
			t.Errorf("line %g: carry %g", line, c.K)
		}
		// Bracketing doubles or halves to a pair 2x apart, then 5 bisections: 1/32 of the pair.
		if got := c.Hi / c.Lo; got > 1+1.0/32+1e-9 {
			t.Errorf("line %g: bracket [%g, %g] after %d sims is %.4fx wide, want at most 1/32 over (sims %v)", line, c.Lo, c.Hi, len(simmed), got, simmed)
		}
	}
}

// A healer who never fails is Saturated at the top scale, and one who always fails Floored at the
// bottom: K stays in the bracket and is never extrapolated past it.
func TestCarrySearchCaps(t *testing.T) {
	never, err := CarrySearch(func(x float64) (float64, error) { return 0.01 * x / 64, nil })
	if err != nil {
		t.Fatal(err)
	}
	if !never.Saturated || never.Floored || never.K != 64 || never.Warning() == "" {
		t.Errorf("never failing: %+v, want Saturated at K 64", never)
	}
	always, err := CarrySearch(func(x float64) (float64, error) { return 2 + x, nil })
	if err != nil {
		t.Fatal(err)
	}
	if !always.Floored || always.Saturated || always.K != 1.0/64 || always.Warning() == "" {
		t.Errorf("always failing: %+v, want Floored at K 1/64", always)
	}
	for _, c := range []Carry{Interpolate(1, 2, 0.2, 0.5), Interpolate(1, 2, 1.5, 3)} {
		if c.K < c.Lo || c.K > c.Hi || !c.Capped() {
			t.Errorf("Interpolate%+v extrapolated or wasn't flagged", c)
		}
	}
	if c := Interpolate(1, 2, 0.5, 1.5); c.Capped() || c.K != 1.5 {
		t.Errorf("Interpolate across the line: %+v, want K 1.5", c)
	}
}

// Dusksong's raid line leaves out Ruination's kills, damage the raid side leaves out as unhealable:
// 6.67 deaths a kill in the logs, 11 of them in 6 kills to Ruination.
func TestUnhealableKillsLeaveTheLine(t *testing.T) {
	l := ReadLogs("../encounters/dusksong.json")
	if l == nil {
		t.Fatal("no logs for Dusksong")
	}
	if want := 6.67 - 11.0/6; math.Abs(l.OthersPerKill-want) > 0.01 {
		t.Errorf("Dusksong's others' deaths a kill %.3f, want %.3f", l.OthersPerKill, want)
	}
	if g := ReadLogs("../encounters/gharalis.json"); g == nil || g.OthersPerKill != 1.5 {
		t.Errorf("Gharalis's line moved: %+v", g)
	}
}
