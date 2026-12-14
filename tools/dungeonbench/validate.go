package main

import (
	"fmt"
	"math"
	"sort"

	"github.com/wowsims/classic/tools/dungeonreplay"
	"google.golang.org/protobuf/encoding/protojson"
	googleProto "google.golang.org/protobuf/proto"
)

func protojsonMarshal(m googleProto.Message) ([]byte, error) {
	return protojson.MarshalOptions{UseProtoNames: false}.Marshal(m)
}

// runValidation is validation 2 of the design: at each visit's logged level, with the party at its
// logged health and the logged gaps (so a pull and the gap after it are the same stretch of time
// in the sim and the log), our Priest's effective healing in each pull and the gap after it,
// against the logged healer's (dungeonreplay.LoggedHealing). By band of the logged level, for the
// Priest-healed visits and for all.
func runValidation(index []dungeonreplay.IndexEntry, visits map[string]*dungeonreplay.Visit) {
	specDir, disc := *holyDir, false
	if specDir == "" {
		specDir, disc = *discDir, true
	}
	type item struct {
		e      dungeonreplay.IndexEntry
		o      dungeonreplay.Options
		run    *run
		logged []float64
	}
	var items []*item
	var runs []*run
	for _, e := range index {
		v := visits[e.ID]
		if v == nil || e.Level == 0 {
			continue
		}
		level := min(max(e.Level, 1), 60)
		o := dungeonreplay.Options{MaxGapSeconds: -1, WipeRetries: -1, DamageScale: floats(*scalesFlag)[0], NoOtherHeals: *noOthers}
		r := &run{visit: v, req: request(loadPriest(specDir, level), disc, v, o, 1)}
		items = append(items, &item{e: e, o: o, run: r, logged: dungeonreplay.LoggedHealing(v, o)})
		runs = append(runs, r)
	}
	simAll(runs)

	type agg struct {
		visits, pulls, near, nearBig, big int
		ours, logged                      float64
		ratios                            []float64
		visitRatios                       []float64
		deaths, wipes, loggedDeaths       float64
		others, damage                    float64
	}
	bands := map[string]*agg{}
	get := func(k string) *agg {
		if bands[k] == nil {
			bands[k] = &agg{}
		}
		return bands[k]
	}
	for _, it := range items {
		m := it.run.res.EncounterMetrics.DungeonReplay
		b := it.e.Level / 10 * 10
		if b < 20 {
			b = 10
		}
		if b > 50 {
			b = 50
		}
		keys := []string{fmt.Sprintf("all %d", b), "all"}
		if it.e.HealerClass == "Priest" {
			keys = append(keys, fmt.Sprintf("Priest %d", b), "Priest")
		}
		// Pulls big enough to judge: the logged healer gave at least a tenth of a party member's
		// health in it.
		bigLine := 0.1 * it.run.req.Encounter.DungeonReplay.Slots[len(it.run.req.Encounter.DungeonReplay.Slots)-1].MaxHealth
		vo, vl := 0.0, 0.0
		for i, l := range it.logged {
			vo += m.PullHealing[i]
			vl += l
		}
		for _, k := range keys {
			a := get(k)
			a.visits++
			a.ours += vo
			a.logged += vl
			a.deaths += m.Deaths
			a.wipes += m.Wipes
			a.loggedDeaths += float64(len(it.run.visit.Deaths))
			a.others += m.OthersHealing
			a.damage += m.DamageTaken
			if vl > 0 {
				a.visitRatios = append(a.visitRatios, vo/vl)
			}
			for i, l := range it.logged {
				a.pulls++
				if l < bigLine {
					continue
				}
				a.big++
				ratio := m.PullHealing[i] / l
				a.ratios = append(a.ratios, ratio)
				if math.Abs(ratio-1) <= 0.15 {
					a.nearBig++
				}
			}
		}
	}
	var keys []string
	for k := range bands {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Printf("%-10s %6s %6s %8s %8s %8s %8s %8s %10s %10s\n", "band", "visits", "pulls", "ours/log", "visit md", "pull md", "pull p25", "pull p75", "±15% big", "deaths s/l")
	for _, k := range keys {
		a := bands[k]
		fmt.Printf("%-10s %6d %6d %8.2f %8.2f %8.2f %8.2f %8.2f %4d/%-5d %4.0f+%.0fw/%.0f  others %.0f%% of damage\n", k, a.visits, a.pulls,
			a.ours/a.logged, quantile(a.visitRatios, 0.5), quantile(a.ratios, 0.5), quantile(a.ratios, 0.25), quantile(a.ratios, 0.75),
			a.nearBig, a.big, a.deaths, a.wipes, a.loggedDeaths, 100*a.others/a.damage)
	}
}

func quantile(xs []float64, q float64) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	s := append([]float64{}, xs...)
	sort.Float64s(s)
	return s[int(q*float64(len(s)-1))]
}
