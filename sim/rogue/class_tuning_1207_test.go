package rogue

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// The Dec 7 values are the client's rows of 1.60.1.71309 with server hotfix push 114623 laid over
// them, for the ranks a level 60 Forever rogue uses and a lower one each.
func TestClassTuning1207ClientValues(t *testing.T) {
	near := func(name string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 0.005 {
			t.Errorf("%s: %.3f, want %.3f", name, got, want)
		}
	}

	// Eviscerate rank 8 (11300): base 107, variance 1, 168 a point: 53.5 to 160.5 + 168 a point.
	eviscerate := rankAt(60, foreverEviscerate1207)
	low, width := eviscerate.roll()
	near("Eviscerate at 60, low", low, 53.5)
	near("Eviscerate at 60, high", low+width, 160.5)
	near("Eviscerate at 60, a point", eviscerate.perPoint, 168)
	low, width = rankAt(40, foreverEviscerate1207).roll() // 8624: 49, 79 a point
	near("Eviscerate at 40, low", low, 24.5)
	near("Eviscerate at 40, high", low+width, 73.5)

	// Instant Poison VI (11337): 106, variance 0.2769.
	low, width = rankAt(60, foreverInstantPoison1207).roll()
	near("Instant Poison at 60, low", low, 91.32)
	near("Instant Poison at 60, high", low+width, 120.68)

	near("Deadly Poison IV tick", rankAt(60, foreverDeadlyPoisonTick1207), 24)
	near("Deadly Poison III tick", rankAt(50, foreverDeadlyPoisonTick1207), 19)
	near("Garrote rank 6 tick", rankAt(60, foreverGarroteTick1207), 109)

	rupture := rankAt(60, foreverRuptureTick1207)
	near("Rupture rank 6, 5 point tick", rupture.base+5*rupture.perPoint, 68.9)
	rupture = rankAt(52, foreverRuptureTick1207) // 11274: 26 + 4.89 a point
	near("Rupture rank 5, 1 point tick", rupture.base+rupture.perPoint, 30.89)
}

// Dual Wield Specialization under Forever since Dec 7: curve 128136 of hotfix push 114623, 50/100%
// (25/50% in client 71309). Classic keeps 10% a rank.
func TestDualWieldSpecialization1207(t *testing.T) {
	for _, c := range []struct {
		ruleset proto.Ruleset
		points  int32
		want    float64
	}{
		{proto.Ruleset_RulesetForever, 1, 1.5},
		{proto.Ruleset_RulesetForever, 2, 2.0},
		{proto.Ruleset_RulesetForever, 0, 1.0},
		{proto.Ruleset_RulesetClassic, 2, 1.2},
	} {
		rogue := &Rogue{Talents: &proto.RogueTalents{DualWieldSpecialization: c.points}}
		rogue.Env = &core.Environment{Ruleset: c.ruleset}
		if got := rogue.dwsMultiplier(); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%v at %d points: %v, want %v", c.ruleset, c.points, got, c.want)
		}
	}
}
