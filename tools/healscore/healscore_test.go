package healscore

import (
	"encoding/json"
	"github.com/wowsims/classic/tools/tankscore"
	"math"
	"os"
	"path/filepath"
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

// Dusksong's own line leaves out Ruination's kills, damage the raid side leaves out as unhealable:
// 6.67 deaths a kill in the logs, 11 of them in 6 kills to Ruination. Every scored boss shares the
// pooled lines: (2 + 8 + 29 + 14) other deaths in 22 kills, net of Ruination, and the tanks' 3 (Kathris 1,
// Anara 2). Gharalis and Anara are their 6 kills of 2026-12-16, after the December 15 hotfix (they were 9 and 28
// other deaths, and the tanks 4, in the first kills).
func TestPooledLines(t *testing.T) {
	tank, other, err := PooledDeaths("../encounters")
	if err != nil {
		t.Fatal(err)
	}
	if want := 53.0 / 22; math.Abs(other-want) > 1e-9 {
		t.Errorf("pooled other deaths %.4f a kill, want %.4f", other, want)
	}
	if want := 3.0 / 22; math.Abs(tank-want) > 1e-9 {
		t.Errorf("pooled tank deaths %.4f a kill, want %.4f", tank, want)
	}
	for _, boss := range ScoredBosses {
		l, err := ReadLogs("../encounters/" + boss + ".json")
		if err != nil || l == nil {
			t.Fatalf("%s: %v", boss, err)
		}
		if l.OthersPerKill != other || l.TanksPerKill != tank {
			t.Errorf("%s: lines %.4f / %.4f, want the pooled %.4f / %.4f", boss, l.OthersPerKill, l.TanksPerKill, other, tank)
		}
		if boss == "dusksong" {
			if want := 6.67 - 11.0/6; math.Abs(l.BossOthersPerKill-want) > 0.01 {
				t.Errorf("Dusksong's own others' deaths a kill %.3f, want %.3f", l.BossOthersPerKill, want)
			}
		}
	}
}

// A raid pull whose kills aren't the file's fails the line, never quietly counting Ruination back in.
func TestUnhealableKillsNeedTheirPull(t *testing.T) {
	dir := t.TempDir()
	for _, boss := range ScoredBosses {
		data, err := os.ReadFile("../encounters/" + boss + ".json")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, boss+".json"), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := ReadLogs(filepath.Join(dir, "dusksong.json")); err == nil {
		t.Error("no raid pull: want an error")
	}
	data, err := os.ReadFile(filepath.Join("../encounters", RaidLogsFile))
	if err != nil {
		t.Fatal(err)
	}
	var pull map[string]any
	if err := json.Unmarshal(data, &pull); err != nil {
		t.Fatal(err)
	}
	for _, v := range pull {
		if b, ok := v.(map[string]any); ok && b["name"] == "Sylvestris Dusksong" {
			b["fights"] = 7
		}
	}
	out, _ := json.Marshal(pull)
	os.MkdirAll(filepath.Join(dir, filepath.Dir(RaidLogsFile)), 0o755)
	if err := os.WriteFile(filepath.Join(dir, RaidLogsFile), out, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadLogs(filepath.Join(dir, "gharalis.json")); err == nil {
		t.Error("a pull of 7 Dusksong kills against the file's 6: want an error")
	}
}

// TestBossSeedsApart: a boss file's fight runs on the boss's own window of the seed, the tank bench's
// (tankscore.BossSeed), so presets pair on a boss and the bosses are independent.
func TestBossSeedsApart(t *testing.T) {
	seen := map[int64]string{}
	for _, b := range ScoredBosses {
		f, err := LoadFight(filepath.Join("..", "encounters", b+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if want := tankscore.BossSeed(DefaultSeed, b) - tankscore.Seed(DefaultSeed); f.SeedOffset != want {
			t.Errorf("%s: offset %d, want %d", b, f.SeedOffset, want)
		}
		if o, ok := seen[f.SeedOffset]; ok {
			t.Errorf("%s and %s share a seed window", b, o)
		}
		seen[f.SeedOffset] = b
	}
}

// The split team (2026-12-21): the raid's 4 healers split between the roles by the logs' healing on
// the tanks, 1 on the tanks and 3 on the raid on every Hyjal boss (Dusksong's 34% is 1.3 of the 4),
// all 4 in the both role; -team logs keeps the logs' whole count in each role (Dusksong's 5).
func TestSplitTeams(t *testing.T) {
	for _, c := range []struct {
		boss               string
		tank, raid, both   int
		logsTank, logsRaid int
		shareLo, shareHi   float64
	}{
		{"gharalis", 1, 3, 4, 4, 4, 0.27, 0.29},
		{"kathris", 1, 3, 4, 4, 4, 0.26, 0.28},
		{"dusksong", 1, 3, 4, 5, 5, 0.33, 0.34},
		{"anara", 1, 3, 4, 4, 4, 0.29, 0.30},
	} {
		f, err := LoadFight(filepath.Join("../encounters", c.boss+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if s := f.Logs.TankShare; s < c.shareLo || s > c.shareHi {
			t.Errorf("%s: tank share %.3f, want %.2f-%.2f", c.boss, s, c.shareLo, c.shareHi)
		}
		for role, want := range map[string][2]int{"tank": {c.tank, c.logsTank}, "raid": {c.raid, c.logsRaid}, "both": {c.both, c.logsRaid}} {
			b := Bench{O: DefaultOptions(role), Fight: f}
			if got := b.Healers(); got != want[0] {
				t.Errorf("%s %s: %d healers, want %d", c.boss, role, got, want[0])
			}
			b.O.Team = TeamLogs
			if got := b.Healers(); got != want[1] {
				t.Errorf("%s %s, -team logs: %d healers, want %d", c.boss, role, got, want[1])
			}
			b.O.Team, b.O.Healers = TeamSplit, 2
			if got := b.Healers(); got != 2 {
				t.Errorf("%s %s, -healers 2: %d healers", c.boss, role, got)
			}
		}
	}
	if got := TeamHealers(20); got != 4 {
		t.Errorf("a raid of 20 has %d healers, want 4", got)
	}
	if got := TeamHealers(40); got != 8 {
		t.Errorf("a raid of 40 has %d healers, want 8", got)
	}
	for _, c := range []struct {
		team       int
		share      float64
		tank, raid int
	}{{4, 0.335, 1, 3}, {5, 0.335, 2, 3}, {4, 0.05, 1, 3}, {4, 0.9, 3, 1}, {2, 0.5, 1, 1}} {
		if tank, raid := SplitHealers(c.team, c.share); tank != c.tank || raid != c.raid {
			t.Errorf("SplitHealers(%d, %.3f) = %d, %d, want %d, %d", c.team, c.share, tank, raid, c.tank, c.raid)
		}
	}
}
