package main

import (
	"os"
	"testing"

	"github.com/wowsims/classic/sim"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/tools/tankscore"
	"google.golang.org/protobuf/encoding/protojson"
)

// The tank tools' -seed is spaced apart (tankscore.Seed) and each boss runs its own window of it
// (tankscore.BossSeed), so two seeds, or two bosses' seeds, run different iterations, while one seed
// reproduces its own (finding tank_rotations-20261104-13). An iteration is told apart by what it
// gives: its SafeDPS and the least healing it lives through together, so two runs that only
// happen to share a few SafeDPS values don't pass for the same iterations, and two that shift the
// same iterations by one don't pass for different ones.
func TestSeedsDisjoint(t *testing.T) {
	sim.RegisterAll()
	data, err := os.ReadFile("req/warrior_protection_balanced.json")
	if err != nil {
		t.Fatal(err)
	}
	enc, err := tankscore.LoadEncounter("../encounters/kathris.json")
	if err != nil {
		t.Fatal(err)
	}
	const iters = 300
	type fight [2]float64 // SafeDPS, the least healing it lives through
	run := func(seed int64) []fight {
		rsr := &proto.RaidSimRequest{}
		if err := protojson.Unmarshal(data, rsr); err != nil {
			t.Fatal(err)
		}
		rsr.SimOptions.Iterations = iters
		rsr.SimOptions.RandomSeed = seed
		tankscore.UseEncounter(rsr, enc)
		tankscore.MakeTank(rsr, enc.Healing.Model(), &proto.TankScoring{DpsStart: 2, ThreatPerDamage: 1})
		res := core.RunRaidSimConcurrent(rsr)
		if res.Error != nil {
			t.Fatal(res.Error.Message)
		}
		ts := res.RaidMetrics.Parties[0].Players[0].TankScore
		if len(ts.SafeDpsEach) != iters || len(ts.SurviveHps) != iters {
			t.Fatalf("%d SafeDPS and %d survive HPS values, want %d of each", len(ts.SafeDpsEach), len(ts.SurviveHps), iters)
		}
		out := make([]fight, iters)
		for i := range out {
			out[i] = fight{ts.SafeDpsEach[i], ts.SurviveHps[i]}
		}
		return out
	}
	// How many of b's iterations also appear somewhere in a, and how many at the same place.
	shared := func(a, b []fight) (anywhere, same int) {
		seen := map[fight]bool{}
		for _, v := range a {
			seen[v] = true
		}
		for i, v := range b {
			if seen[v] {
				anywhere++
			}
			if a[i] == v {
				same++
			}
		}
		return anywhere, same
	}
	if tankscore.Seed(1) != 1 {
		t.Errorf("the default seed 1 maps to %d, want 1", tankscore.Seed(1))
	}
	h1 := run(tankscore.BossSeed(1, enc.Name))
	for i, v := range run(tankscore.BossSeed(1, enc.Name)) {
		if v != h1[i] {
			t.Fatalf("seed 1 isn't reproducible: iteration %d %v vs %v", i, h1[i], v)
		}
	}
	for _, c := range []struct {
		name string
		seed int64
	}{
		{"spaced seed 2", tankscore.BossSeed(2, enc.Name)},
		{"another boss's seed 1", tankscore.BossSeed(1, "Gharalis the Abyssal")},
		{"the plain seed 1", tankscore.Seed(1)},
	} {
		if n, same := shared(h1, run(c.seed)); n > iters/20 || same > iters/50 {
			t.Errorf("%s shares %d of %d iterations with this boss's seed 1 (%d at the same place)", c.name, n, iters, same)
		}
	}
	// The plain seeds overlap in all but one iteration, shifted by one, which tankscore.Seed is there
	// to avoid: the check above would see it.
	p1, p2 := run(1), run(2)
	if n, _ := shared(p1, p2); n < iters-5 {
		t.Errorf("plain seeds 1 and 2 share only %d of %d iterations; is the sim still seeding iteration i with seed+i?", n, iters)
	}
	if p1[1] != p2[0] {
		t.Errorf("plain seed 2's first iteration %v isn't seed 1's second %v", p2[0], p1[1])
	}
}
