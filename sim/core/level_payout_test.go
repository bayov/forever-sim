package core

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
)

// What is made of a hit keeps the ratio of creature health at the attacker's level and the target's,
// up to 3 levels above (user ruling 2027-01-02, Forever's Warcraft Logs: 0.9752, 0.9397 and 0.9126 of
// Siphon Life's ticks at 61, 62 and 63, rounded down). RaidLevelPayoutShare leaves out Classic and
// everyone below 60, whom nobody has measured.
func TestLevelPayoutShare(t *testing.T) {
	for _, c := range []struct {
		attacker, target int32
		want             float64
	}{
		{60, 55, 1}, {60, 60, 1}, {60, 61, 0.9709}, {60, 62, 0.9430}, {60, 63, 0.9164}, {60, 65, 0.9164},
		{30, 29, 1}, {30, 32, 1242.0 / 1374}, {30, 40, 1242.0 / 1443}, {63, 63, 1},
	} {
		if got := LevelPayoutShare(c.attacker, c.target); math.Abs(got-c.want) > 5e-5 {
			t.Errorf("level %d on level %d: %.4f, want %.4f", c.attacker, c.target, got, c.want)
		}
	}
	for i := 1; i < len(creatureHealthByLevel); i++ {
		if creatureHealthByLevel[i] <= creatureHealthByLevel[i-1] {
			t.Errorf("creature health at level %d is not above level %d's", i+1, i)
		}
	}
	boss := &Unit{Level: 63}
	for _, c := range []struct {
		ruleset proto.Ruleset
		level   int32
		want    float64
	}{
		{proto.Ruleset_RulesetForever, 60, 0.9164},
		{proto.Ruleset_RulesetForever, 59, 1},
		{proto.Ruleset_RulesetClassic, 60, 1},
	} {
		unit := &Unit{Level: c.level, Env: &Environment{Ruleset: c.ruleset}}
		if got := unit.RaidLevelPayoutShare(boss); math.Abs(got-c.want) > 5e-5 {
			t.Errorf("%s, level %d on a boss: %.4f, want %.4f", c.ruleset, c.level, got, c.want)
		}
	}
}
