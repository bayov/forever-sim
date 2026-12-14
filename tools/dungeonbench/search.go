package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"strings"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/tools/dungeonreplay"
)

// Phase 5 of docs/dungeon_healing_design.md: the search for the rotations' thresholds and bound
// ranks. At each level of -levels and each route, we start from the better of the default knobs
// and the last level's best, then try each knob's values in turn (a coordinate search) and keep a
// value when it loses less time than the best so far, on the same visits and seeds. Two passes.
//
// The score is the first damage scale of -scales (×0.7 for the search). The best is then
// checked against the default knobs on other seeds at every scale of -scales.

var (
	searchOut    = flag.String("search", "", "search the rotations' knobs at -levels and write the best for each route and level here (tuned_knobs.json's shape)")
	searchPasses = flag.Int("search-passes", 2, "passes over the knobs")
)

// A searchDim is one knob and the values the search tries, as JSON over APLKnobs.
type searchDim struct {
	name string
	vals []string
	// The levels and route it matters on.
	from int32
	disc int // 0 both, 1 Discipline only, -1 Holy only
}

func ranks(name string, sets ...[2]int) []string {
	var out []string
	for _, s := range sets {
		out = append(out, fmt.Sprintf(`{%q:{"Skip":%d,"N":%d}}`, name, s[0], s[1]))
	}
	return out
}

func values(name string, vals ...any) []string {
	var out []string
	for _, v := range vals {
		data, _ := json.Marshal(v)
		out = append(out, fmt.Sprintf(`{%q:%s}`, name, data))
	}
	return out
}

// none is a RankSet that binds nothing.
var none = [2]int{9, 0}

var searchDims = []searchDim{
	{name: "Covers", vals: values("Covers", 0.8, 1.0, 1.25, 1.5, 2.0, 2.5, 3.0)},
	{name: "CoversTank", vals: values("CoversTank", 0, 0.8, 1.0, 1.5, 2.0, 3.0)},
	{name: "CoversGreater", vals: values("CoversGreater", 0, 0.8, 1.0, 1.5, 2.0), from: 40},
	{name: "Urgent", vals: values("Urgent", 0.15, 0.2, 0.3, 0.4, 0.5)},
	{name: "ShieldAny", vals: values("ShieldAny", 0, 0.2, 0.3, 0.45)},
	{name: "Big", vals: values("Big", 0.3, 0.4, 0.5, 0.6)},
	{name: "TankRenew", vals: values("TankRenew", 0.6, 0.8, 0.9, 0.99)},
	{name: "OtherRenew", vals: values("OtherRenew", 0.5, 0.7, 0.85, 0.95)},
	{name: "PoH", vals: values("PoH", 0.6, 0.7, 0.75, 0.85), from: 30},
	{name: "PoMAlways", vals: values("PoMAlways", false, true), from: 40, disc: -1},
	{name: "FlashDeficit", vals: values("FlashDeficit", false, true), from: 20},
	{name: "LowMana", vals: values("LowMana", 0, 0.2, 0.35)},
	{name: "Penance", vals: values("Penance", 0.25, 0.35, 0.5, 0.7, 1.0), from: 30, disc: 1},
	{name: "DiscShieldMana", vals: values("DiscShieldMana", 0.2, 0.35, 0.5, 0.7, 1.01), disc: 1},
	{name: "DiscShieldTank", vals: values("DiscShieldTank", 0.5, 0.7, 0.9), disc: 1},
	{name: "Heal", vals: ranks("Heal", none, [2]int{0, 1}, [2]int{0, 2}, [2]int{0, 4}, [2]int{1, 1}, [2]int{1, 2}, [2]int{2, 2}), from: 16},
	{name: "Greater", vals: ranks("Greater", [2]int{0, 1}, [2]int{0, 2}, [2]int{0, 4}, [2]int{1, 1}, [2]int{1, 2}), from: 40},
	{name: "Lesser", vals: ranks("Lesser", none, [2]int{0, 1}, [2]int{1, 1})},
	{name: "KeepLesser", vals: values("KeepLesser", false, true), from: 40},
	{name: "Flash", vals: ranks("Flash", [2]int{0, 1}, [2]int{1, 1}, [2]int{2, 1}, [2]int{3, 1}, [2]int{0, 4}), from: 20},
	{name: "RenewDown", vals: values("RenewDown", 0, 1, 2, 3), from: 14},
	{name: "ShieldDown", vals: values("ShieldDown", 0, 1, 2), from: 12},
	{name: "PoHDown", vals: values("PoHDown", 0, 1), from: 40},
	{name: "PenanceDown", vals: values("PenanceDown", 0, 1), from: 40, disc: 1},
	{name: "PoMDown", vals: values("PoMDown", 0, 1), from: 50, disc: -1},
}

// knobDiff is k as JSON, only the fields that differ from DefaultKnobs.
func knobDiff(k dungeonreplay.APLKnobs) map[string]any {
	var a, b map[string]any
	da, _ := json.Marshal(k)
	db, _ := json.Marshal(dungeonreplay.DefaultKnobs)
	json.Unmarshal(da, &a)
	json.Unmarshal(db, &b)
	out := map[string]any{}
	for key, v := range a {
		va, _ := json.Marshal(v)
		vb, _ := json.Marshal(b[key])
		if string(va) != string(vb) {
			out[key] = v
		}
	}
	return out
}

// searchEval plays the band's visits with knobs k and gives seconds lost an hour, pooled over the
// repeats, and each repeat's.
type searchBand struct {
	spec  string
	disc  bool
	p     *proto.Player
	items []searchItem
}

type searchItem struct {
	v *dungeonreplay.Visit
	o dungeonreplay.Options
}

func (sb *searchBand) eval(k dungeonreplay.APLKnobs, scale float64, seedBase int64) (float64, []float64) {
	var runs []*run
	for _, it := range sb.items {
		o := it.o
		o.DamageScale = scale
		for rep := 0; rep < *repeats; rep++ {
			runs = append(runs, &run{visit: it.v, repeat: rep, req: requestWith(sb.p, sb.disc, it.v, o, seedBase+int64(rep*7919), k)})
		}
	}
	simAll(runs)
	lost, _, _ := scoreRuns(runs)
	tl, tr := 0.0, 0.0
	for _, r := range runs {
		m := r.res.EncounterMetrics.DungeonReplay
		tl += m.SecondsLost
		tr += m.Seconds + m.Deaths*60 + m.Wipes*180
	}
	return tl * 3600 / tr, lost
}

type searchResult struct {
	Level    int32          `json:"level"`
	Knobs    map[string]any `json:"knobs"`
	Steps    []string       `json:"steps"`
	Default  float64        `json:"default"`
	Best     float64        `json:"best"`
	Evals    int            `json:"evals"`
	Checks   []searchCheck  `json:"checks"`
	Priest   string         `json:"priest"`
	Visits   int            `json:"visits"`
	Searched float64        `json:"scale"`
}

// searchCheck is the best knobs against the defaults on other seeds at one damage scale: seconds
// lost an hour, and the paired difference with its standard error.
type searchCheck struct {
	Scale   float64 `json:"scale"`
	Default float64 `json:"default"`
	Best    float64 `json:"best"`
	Diff    float64 `json:"diff"`
	DiffSE  float64 `json:"diffSE"`
}

func runSearch(path string, index []dungeonreplay.IndexEntry, visits map[string]*dungeonreplay.Visit, curve *dungeonreplay.HealthCurve) {
	scales := floats(*scalesFlag)
	out := map[string]map[string]map[string]any{"holy": {}, "disc": {}}
	report := map[string][]*searchResult{}
	for _, spec := range []struct {
		name, route, dir string
		disc             bool
	}{{"Holy", "holy", *holyDir, false}, {"Discipline", "disc", *discDir, true}} {
		if spec.dir == "" {
			continue
		}
		last := dungeonreplay.DefaultKnobs
		for _, lf := range floats(*levelsFlag) {
			level := int32(lf)
			sb := &searchBand{spec: spec.name, disc: spec.disc, p: loadPriest(spec.dir, level)}
			for _, e := range index {
				v := visits[e.ID]
				if v == nil || !inBand(e, level) {
					continue
				}
				o := dungeonreplay.Options{Level: level, Curve: curve, MaxGapSeconds: *maxGap, WipeRetries: int32(*retries),
					NoOtherHeals: *noOthers, StartMana: *startMana}
				sb.items = append(sb.items, searchItem{v, o})
			}
			if len(sb.items) == 0 {
				continue
			}
			res := &searchResult{Level: level, Visits: len(sb.items), Searched: scales[0]}
			def, _ := sb.eval(dungeonreplay.DefaultKnobs, scales[0], 1)
			best, bestScore := dungeonreplay.DefaultKnobs, def
			res.Default = def
			if s, _ := sb.eval(last, scales[0], 1); s < bestScore {
				best, bestScore = last, s
				res.Steps = append(res.Steps, fmt.Sprintf("last level's knobs %.0f", s))
			}
			res.Evals = 2
			for pass := 0; pass < *searchPasses; pass++ {
				moved := false
				for _, d := range searchDims {
					if level < d.from || d.disc == 1 && !spec.disc || d.disc == -1 && spec.disc {
						continue
					}
					cur, _ := json.Marshal(best)
					for _, val := range d.vals {
						k := best
						if err := json.Unmarshal([]byte(val), &k); err != nil {
							log.Fatal(err)
						}
						if kd, _ := json.Marshal(k); string(kd) == string(cur) {
							continue
						}
						s, _ := sb.eval(k, scales[0], 1)
						res.Evals++
						// A change must save half a percent or a second an hour, so noise doesn't
						// wander the knobs.
						if s < bestScore-math.Max(1, 0.005*bestScore) {
							best, bestScore = k, s
							moved = true
							res.Steps = append(res.Steps, fmt.Sprintf("%s %.0f", val, s))
							fmt.Printf("%s %d pass %d: %s → %.1f s/h\n", spec.name, level, pass+1, val, s)
						}
					}
				}
				if !moved {
					break
				}
			}
			res.Best = bestScore
			res.Knobs = knobDiff(best)
			last = best
			st, _ := dungeonreplay.HealerStats(requestWith(sb.p, sb.disc, sb.items[0].v, sb.items[0].o, 1, best))
			res.Priest = fmt.Sprintf("%.0f mana, %.0f +heal", st[proto.Stat_StatMana], st[proto.Stat_StatHealingPower]+st[proto.Stat_StatSpellPower])
			// The check, on seeds the search never saw.
			for _, scale := range scales {
				_, d := sb.eval(dungeonreplay.DefaultKnobs, scale, 100003)
				_, b := sb.eval(best, scale, 100003)
				var diffs []float64
				dm, bm := 0.0, 0.0
				for i := range d {
					diffs = append(diffs, b[i]-d[i])
					dm += d[i] / float64(len(d))
					bm += b[i] / float64(len(b))
				}
				m, se := meanSE(diffs)
				res.Checks = append(res.Checks, searchCheck{scale, math.Round(dm), math.Round(bm), math.Round(m*10) / 10, math.Round(se*10) / 10})
			}
			fmt.Printf("== %s %d: default %.0f → best %.0f s/h (×%.2f, %d evals); checks %+v; knobs %v\n", spec.name, level, def, bestScore, scales[0], res.Evals, res.Checks, res.Knobs)
			out[spec.route][fmt.Sprint(level)] = res.Knobs
			report[spec.route] = append(report[spec.route], res)
			writeSearch(path, out, report)
		}
	}
}

func writeSearch(path string, out map[string]map[string]map[string]any, report map[string][]*searchResult) {
	data, _ := json.MarshalIndent(out, "", "\t")
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		log.Fatal(err)
	}
	data, _ = json.MarshalIndent(report, "", "  ")
	if err := os.WriteFile(strings.TrimSuffix(path, ".json")+"_report.json", data, 0o644); err != nil {
		log.Fatal(err)
	}
}
