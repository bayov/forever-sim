package tankscore

import (
	"sort"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// fightLengths is the first iteration's length over seeds 1 to n, sorted.
func fightLengths(t *testing.T, setup func(rsr *proto.RaidSimRequest), n int) []float64 {
	t.Helper()
	var out []float64
	for seed := int64(1); seed <= int64(n); seed++ {
		rsr := scoredRequest(t, "../tankbench/req/warrior_protection_balanced.json", 800)
		setup(rsr)
		rsr.SimOptions.Iterations = 1
		rsr.SimOptions.RandomSeed = seed
		res := core.RunRaidSim(rsr)
		if res.Error != nil {
			t.Fatal(res.Error.Message)
		}
		out = append(out, res.FirstIterationDuration)
	}
	sort.Float64s(out)
	return out
}

// A swap boss's fight is drawn from the logs' kills, skewed as they are (Gharalis 198, 210, 289 s at
// the 10th, 50th, 90th percentile: a uniform ± half the spread had 0.8 of it), and a short base with
// a wide variation can't make a fight of no length (the audit of 2026-12-14: Gharalis's 25 s stint
// ± 45.5 s ran from -20 s).
func TestFightLength(t *testing.T) {
	enc, err := LoadEncounter("../encounters/gharalis.json")
	if err != nil {
		t.Fatal(err)
	}
	kill := enc.TankSwaps.KillSeconds
	n := 200
	d := fightLengths(t, func(rsr *proto.RaidSimRequest) {
		UseEncounter(rsr, enc)
		MakeTank(rsr, enc.HealingModel(*enc.Healing), &proto.TankScoring{})
	}, n)
	q := func(p float64) float64 { return d[int(p*float64(n))] }
	under := sort.SearchFloat64s(d, kill[1])
	// The median by the share under it: the curve's kink there makes the sample's median noisy.
	if q(0.1) < kill[0]-8 || q(0.1) > kill[0]+8 || q(0.9) < kill[2]-20 || q(0.9) > kill[2]+20 || under < n*4/10 || under > n*6/10 {
		t.Errorf("Gharalis's fights at the 10th and 90th percentile: %.0f and %.0f s, %d of %d under %.0f; want about the logs' %v", q(0.1), q(0.9), under, n, kill[1], kill)
	}

	d = fightLengths(t, func(rsr *proto.RaidSimRequest) {
		rsr.Encounter.Duration = 25
		rsr.Encounter.DurationVariation = 45.5
	}, 40)
	if d[0] < 1 {
		t.Errorf("a 25 s fight ± 45.5 s ran %.1f s, want 1 s or more", d[0])
	}
}
