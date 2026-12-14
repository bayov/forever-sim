package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/wowsims/classic/sim/core/proto"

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
		o := dungeonreplay.Options{MaxGapSeconds: -1, WipeRetries: -1, DamageScale: floats(*scalesFlag)[0], NoOtherHeals: *noOthers, StartMana: *startMana}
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
		seconds, manaEnd, pullsPlayed     float64
		eff, over                         map[int32]float64
	}
	bands := map[string]*agg{}
	get := func(k string) *agg {
		if bands[k] == nil {
			bands[k] = &agg{eff: map[int32]float64{}, over: map[int32]float64{}}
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
			// The logged Priest's route, by its heals: Penance is Discipline's.
			kind := "PriestH"
			if loggedPenance(it.run.visit) {
				kind = "PriestD"
			}
			keys = append(keys, fmt.Sprintf("%s %d", kind, b), kind)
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
			a.seconds += m.Seconds
			a.manaEnd += m.ManaAtPullEnd * m.Pulls
			a.pullsPlayed += m.Pulls
			for _, act := range it.run.res.RaidMetrics.Parties[0].Players[0].Actions {
				for _, t := range act.Targets {
					a.eff[act.Id.GetSpellId()] += t.Healing - t.Overhealing
					a.over[act.Id.GetSpellId()] += t.Overhealing
				}
			}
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
	// Against the logged Priests (validation 3 and 4): what ours heals with, the ranks, overheal,
	// mana at a pull's end, and deaths an hour (the logged run's time, with logged gaps).
	for _, k := range keys {
		if !strings.HasPrefix(k, "Priest") {
			continue
		}
		a := bands[k]
		hours := a.seconds / 3600
		fmt.Printf("%-10s deaths %.1f/h wipes %.1f/h (logged deaths %.1f/h), mana at pull end %.2f\n", k,
			a.deaths/hours, a.wipes/hours, a.loggedDeaths/hours, a.manaEnd/a.pullsPlayed)
		fmt.Printf("    %s\n", mixLine(a.eff, a.over, levelOf(k)))
	}
}

// loggedPenance: the logged healer cast Penance's heal.
func loggedPenance(v *dungeonreplay.Visit) bool {
	for _, p := range v.Pulls {
		for _, h := range p.Heals {
			if name, ok := h[3].(string); ok && strings.Contains(name, "Penance") {
				return true
			}
		}
	}
	return false
}

func levelOf(key string) int32 {
	f := strings.Fields(key)
	if len(f) < 2 {
		return 0
	}
	l, _ := strconv.Atoi(f[1])
	return int32(l)
}

// mixLine is the healing by spell family (shields apart, as the logs can't see them), each
// family's overheal, and its healing by rank below the top known at the band's first level.
func mixLine(eff, over map[int32]float64, level int32) string {
	fe, fo := map[string]float64{}, map[string]float64{}
	ranksBy := map[string]map[int]float64{}
	all, shields := 0.0, 0.0
	for id, x := range eff {
		f := family(&proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: id}})
		if f == "Power Word: Shield" || f == "Divine Aegis" {
			shields += x
			continue
		}
		fe[f] += x
		fo[f] += over[id]
		all += x
		if r, ok := rankOf[id]; ok && level > 0 {
			if ranksBy[f] == nil {
				ranksBy[f] = map[int]float64{}
			}
			ranksBy[f][r.rank] += x
		}
	}
	var names []string
	for k := range fe {
		names = append(names, k)
	}
	sort.Slice(names, func(i, j int) bool { return fe[names[i]] > fe[names[j]] })
	var parts []string
	for _, n := range names {
		if fe[n] < 0.01*all {
			continue
		}
		part := fmt.Sprintf("%s %.0f%% (oh %.0f%%)", n, 100*fe[n]/all, 100*fo[n]/(fe[n]+fo[n]))
		if rs := ranksBy[n]; len(rs) > 0 {
			tot := 0.0
			var rk []int
			for r, x := range rs {
				tot += x
				rk = append(rk, r)
			}
			sort.Sort(sort.Reverse(sort.IntSlice(rk)))
			var rp []string
			for _, r := range rk {
				if rs[r] >= 0.05*tot {
					rp = append(rp, fmt.Sprintf("r%d %.0f%%", r, 100*rs[r]/tot))
				}
			}
			part += " [" + strings.Join(rp, " ") + "]"
		}
		parts = append(parts, part)
	}
	return fmt.Sprintf("shields %.0f%% of all; %s", 100*shields/(all+shields), strings.Join(parts, ", "))
}

func quantile(xs []float64, q float64) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	s := append([]float64{}, xs...)
	sort.Float64s(s)
	return s[int(q*float64(len(s)-1))]
}
