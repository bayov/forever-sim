package tankscore

import (
	"encoding/json"
	"flag"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
)

var updateCases = flag.Bool("update", false, "write testdata/score_cases.json from this package's scores")

// scoreCases is testdata/score_cases.json: fights and their scores on every preset, for the DPS Report's own copy of
// the score (tools/dps_report/bench_races.py tank_score, checked by test_tankheal.py TankScoreCases).
type scoreCases struct {
	Weights map[string]Weights `json:"weights"`
	Cases   []scoreCase        `json:"cases"`
}

type scoreCase struct {
	Name    string    `json:"name"`
	SafeDps []float64 `json:"safeDps"`
	// The least healing each fight is lived through with, -1 for none, as tankbench -vectors writes it.
	SurviveHps []float64           `json:"surviveHps"`
	Dps        []float64           `json:"dps"`
	Scores     map[string]*float64 `json:"scores"` // by preset, null when no healing saves the tank
}

// TestScoreCases holds the package's scores to the file both sides are checked against, so a change of the score
// here fails until the file is written again (-update), and then fails the report's check until its copy follows.
func TestScoreCases(t *testing.T) {
	got := scoreCases{Weights: map[string]Weights{}}
	for name := range AllGoals {
		got.Weights[name], _ = PresetWeights(name)
	}
	for name := range Presets {
		got.Weights[name], _ = PresetWeights(name)
	}
	for _, c := range []struct {
		name            string
		safe, hps, dps  float64 // around these
		noHealing       int     // fights no healing saves
		pastHps, pastSd bool    // which floors it is past
	}{
		{"within both floors", 1650, 300, 600, 0, false, false},
		{"past the healing floor", 1650, 720, 600, 0, true, false},
		{"past the SafeDPS floor", 1040, 300, 600, 0, false, true},
		{"past both floors", 1040, 720, 600, 2, true, true},
		{"no healing saves it", 1650, 300, 600, 5, false, false},
	} {
		const n = 60
		out := scoreCase{Name: c.name, Scores: map[string]*float64{}}
		m := &proto.UnitMetrics{Dps: &proto.DistributionMetrics{}, TankScore: &proto.TankScore{}}
		for i := range n {
			// Each one's own spread, in no order.
			wave := func(k int) float64 { return float64((i*k)%n)/n - 0.5 }
			safe, hps, dps := math.Round(c.safe*(1+0.3*wave(7))), math.Round(c.hps*(1+0.4*wave(11))), math.Round(c.dps*(1+0.2*wave(13)))
			if i*17%n < c.noHealing {
				hps = math.Inf(1)
			}
			m.TankScore.SafeDpsEach = append(m.TankScore.SafeDpsEach, safe)
			m.TankScore.SurviveHps = append(m.TankScore.SurviveHps, hps)
			m.Dps.Avg += dps / n
			out.SafeDps, out.Dps = append(out.SafeDps, safe), append(out.Dps, dps)
			if math.IsInf(hps, 1) {
				hps = -1
			}
			out.SurviveHps = append(out.SurviveHps, hps)
		}
		m.TankScore.SafeDps = &proto.DistributionMetrics{}
		for name, w := range got.Weights {
			s := w.Objective().Score(m, n)
			if (s.Needed < 0) != (c.noHealing > 3) {
				t.Errorf("%s: healing needed %.0f", c.name, s.Needed)
			}
			if s.Needed < 0 {
				out.Scores[name] = nil
				continue
			}
			if (s.Needed > HealerHPS) != c.pastHps || (s.SafeDps < DpsSlot) != c.pastSd {
				t.Errorf("%s: healing needed %.0f and SafeDPS %.0f are on other sides of the floors", c.name, s.Needed, s.SafeDps)
			}
			out.Scores[name] = &s.Value
		}
		got.Cases = append(got.Cases, out)
	}

	path := filepath.Join("testdata", "score_cases.json")
	if *updateCases {
		data, err := json.MarshalIndent(got, "", " ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(compactLists(data), '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var want scoreCases
	if err := json.Unmarshal(data, &want); err != nil {
		t.Fatal(err)
	}
	const again = "write it again with go test ./tools/tankscore -run TestScoreCases -update, and bring tools/dps_report/bench_races.py tank_score along"
	if len(want.Cases) != len(got.Cases) || len(want.Weights) != len(got.Weights) {
		t.Fatalf("%s has %d cases and %d presets, the package %d and %d: %s", path, len(want.Cases), len(want.Weights), len(got.Cases), len(got.Weights), again)
	}
	for name, w := range got.Weights {
		if want.Weights[name] != w {
			t.Errorf("%s is %+v, %s has %+v: %s", name, w, path, want.Weights[name], again)
		}
	}
	for i, c := range got.Cases {
		for name, v := range c.Scores {
			x := want.Cases[i].Scores[name]
			if (v == nil) != (x == nil) || v != nil && math.Abs(*v-*x) > 1e-6 {
				t.Errorf("%s at %s scores %s, %s has %s: %s", c.Name, name, show(v), path, show(x), again)
			}
		}
	}
}

func show(v *float64) string {
	if v == nil {
		return "none"
	}
	data, _ := json.Marshal(*v)
	return string(data)
}

// compactLists puts each list of numbers of indented JSON on one line.
func compactLists(data []byte) []byte {
	var out []byte
	depth := 0
	for i, b := range data {
		if b == '[' && i+1 < len(data) {
			rest := data[i+1:]
			for len(rest) > 0 && (rest[0] == '\n' || rest[0] == ' ') {
				rest = rest[1:]
			}
			if len(rest) > 0 && rest[0] != '{' {
				depth = 1
			}
		}
		if depth > 0 && (b == '\n' || b == ' ') {
			continue
		}
		if b == ']' {
			depth = 0
		}
		out = append(out, b)
	}
	return out
}
