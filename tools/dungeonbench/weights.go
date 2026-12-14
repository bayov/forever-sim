package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"sort"
	"strings"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/tools/dungeonreplay"
	googleProto "google.golang.org/protobuf/proto"
)

// Phase 3 of docs/dungeon_healing_design.md: the dungeon stat weights. At each level, each probe
// adds one stat to the route's Priest, and we replay the same visits on the same seeds as the
// Priest without it. A stat's weight is how many seconds an hour one point of it saves, over what
// one point of healing power saves, so healing power is 1.
//
// We measure at the first damage scale of -scales: ×0.7 for the weights, where the Priest is short
// of mana and rarely wipes, and ×1 in a second run as the check.

// A probe is an amount of one stat on top of the gear. Its name is the stat's in the weights file
// (tools/levelingplan/weights_file.go): MeleeCrit and MeleeHit there count for spells too, as
// Forever has gear's hit and crit.
type probe struct {
	name   string
	stat   proto.Stat
	amount float64
	// The weight is per this many of the stat (crit and hit are per 1%).
	per float64
}

// healerProbes are the stats that move the score. The amounts are large because a point of any of
// them saves under a second an hour, and the sim's noise is a few seconds an hour.
//
// The Priest only heals, so damage-only spell power and hit change nothing: their probes came out
// exactly 0 at 50 (2026-12-14, the same seeds play the same fight), and spell power exactly as
// healing power. We don't play them, and weightsFor writes them as 0, 0 and 1.
func healerProbes() []probe {
	return []probe{
		{"HealingPower", proto.Stat_StatHealingPower, 60, 1},
		{"MP5", proto.Stat_StatMP5, 12, 1},
		{"Spirit", proto.Stat_StatSpirit, 30, 1},
		{"Intellect", proto.Stat_StatIntellect, 30, 1},
		{"MeleeCrit", proto.Stat_StatMeleeCrit, 3, 1},
		{"Stamina", proto.Stat_StatStamina, 30, 1},
	}
}

// unplayed are the weights of the stats we don't probe (healerProbes).
var unplayed = map[string]float64{"SpellPower": 1, "SpellDamage": 0, "MeleeHit": 0}

func (pr probe) addTo(p *proto.Player) {
	bonus := &proto.UnitStats{Stats: make([]float64, len(proto.Stat_name)), PseudoStats: make([]float64, len(proto.PseudoStat_name))}
	if p.BonusStats != nil {
		copy(bonus.Stats, p.BonusStats.Stats)
		copy(bonus.PseudoStats, p.BonusStats.PseudoStats)
	}
	bonus.Stats[pr.stat] += pr.amount
	p.BonusStats = bonus
}

// weightsRow is a level's row in the weights file, in the shape tools/levelingplan reads
// (weightsFile), with the dungeon score in place of mobs.
type weightsRow struct {
	Level int32   `json:"level"`
	Unit  string  `json:"unit"`
	Scale float64 `json:"scale"`
	// The base Priest's seconds lost an hour, and its wipes an hour.
	LostPerHour  float64 `json:"lostPerHour"`
	WipesPerHour float64 `json:"wipesPerHour"`
	// The weights, healing power 1: the seconds an hour a point of each stat saves, over what a
	// point of healing power saves, both summed over this level and the levels 5 below and above
	// (poolWeights). Under 0 counts as 0. Errors are one standard error.
	Weights map[string]float64 `json:"weights"`
	Errors  map[string]float64 `json:"errors"`
	// The seconds an hour a point of each stat saves at this level alone (crit and hit a 1%), and
	// their standard errors.
	SecondsPerPoint   map[string]float64 `json:"secondsPerPoint"`
	SecondsPerPointSE map[string]float64 `json:"secondsPerPointSE"`
	// The same from the wait for mana alone, leaving out deaths and wipes. A wipe refills the
	// Priest's mana for free, so these show whether wipes skew the weights.
	WaitPerPoint map[string]float64 `json:"waitPerPoint"`
	Visits       int                `json:"visits"`
	Pulls        int                `json:"pulls"`
	Priest       string             `json:"priest"`
}

type weightsFileOut struct {
	Route  string        `json:"route"`
	Note   string        `json:"note"`
	Levels []*weightsRow `json:"levels"`
}

// paired is one probe's change in seconds lost an hour (and in seconds waited), against the base
// on the same seeds, as a mean over the repeats and its standard error.
type paired struct {
	lost, lostSE, wait, wipes float64
}

// scoreRuns sums each repeat's runs into seconds lost and waited an hour, and wipes an hour.
func scoreRuns(runs []*run) (lost, wait, wipes []float64) {
	type sums struct{ lost, wait, wipes, run float64 }
	per := make([]sums, *repeats)
	for _, r := range runs {
		m := r.res.EncounterMetrics.DungeonReplay
		s := &per[r.repeat]
		s.lost += m.SecondsLost
		s.wait += m.SecondsWaited
		s.wipes += m.Wipes
		s.run += m.Seconds + m.Deaths*60 + m.Wipes*180
	}
	for _, s := range per {
		lost = append(lost, s.lost*3600/s.run)
		wait = append(wait, s.wait*3600/s.run)
		wipes = append(wipes, s.wipes*3600/s.run)
	}
	return
}

func pairedChange(base, probe []*run) paired {
	bl, bw, bx := scoreRuns(base)
	pl, pw, px := scoreRuns(probe)
	var dl, dw, dx []float64
	for i := range bl {
		dl = append(dl, pl[i]-bl[i])
		dw = append(dw, pw[i]-bw[i])
		dx = append(dx, px[i]-bx[i])
	}
	var out paired
	out.lost, out.lostSE = meanSE(dl)
	out.wait, _ = meanSE(dw)
	out.wipes, _ = meanSE(dx)
	return out
}

// measureWeights is one route's row at a level and damage scale: the seconds each probe saves a
// point. Weights come after, from the rows of every level (poolWeights).
func measureWeights(spec, specDir string, level int32, scale float64, index []dungeonreplay.IndexEntry,
	visits map[string]*dungeonreplay.Visit, curve *dungeonreplay.HealthCurve) *weightsRow {
	disc := spec == "Discipline"
	base := loadPriest(specDir, level)
	probes := healerProbes()
	row := &weightsRow{Level: level, Unit: "HealingPower", Scale: scale, SecondsPerPoint: map[string]float64{},
		SecondsPerPointSE: map[string]float64{}, WaitPerPoint: map[string]float64{}}
	o := dungeonreplay.Options{Level: level, Curve: curve, DamageScale: scale, MaxGapSeconds: *maxGap, WipeRetries: int32(*retries), NoOtherHeals: *noOthers}
	// Every Priest plays the same visits on the same seeds: runs[0] is the base, runs[i+1] the
	// probe i.
	runs := make([][]*run, len(probes)+1)
	for _, e := range index {
		v := visits[e.ID]
		if v == nil || !inBand(e, level) {
			continue
		}
		row.Visits++
		row.Pulls += len(v.Pulls)
		for rep := 0; rep < *repeats; rep++ {
			seed := int64(1 + rep*7919)
			runs[0] = append(runs[0], &run{visit: v, repeat: rep, req: request(base, disc, v, o, seed)})
			for i, pr := range probes {
				p := googleProto.Clone(base).(*proto.Player)
				pr.addTo(p)
				runs[i+1] = append(runs[i+1], &run{visit: v, repeat: rep, req: request(p, disc, v, o, seed)})
			}
		}
	}
	if row.Visits == 0 {
		return nil
	}
	var all []*run
	for _, rs := range runs {
		all = append(all, rs...)
	}
	simAll(all)

	lost, _, wipes := scoreRuns(runs[0])
	l, _ := meanSE(lost)
	w, _ := meanSE(wipes)
	row.LostPerHour, row.WipesPerHour = math.Round(l), round3(w)
	st, _ := dungeonreplay.HealerStats(runs[0][0].req)
	row.Priest = fmt.Sprintf("%.0f mana, %.0f +heal, %.0f Spirit, %.0f MP5, %.1f%% crit", st[proto.Stat_StatMana],
		st[proto.Stat_StatHealingPower]+st[proto.Stat_StatSpellPower], st[proto.Stat_StatSpirit], st[proto.Stat_StatMP5], st[proto.Stat_StatSpellCrit])
	fmt.Printf("%-10s %2d ×%.2f lost %4.0f s/h, %.2f wipes/h; seconds an hour a point saves:", spec, level, scale, l, w)
	for i, pr := range probes {
		c := pairedChange(runs[0], runs[i+1])
		row.SecondsPerPoint[pr.name] = round4(-c.lost / pr.amount * pr.per)
		row.SecondsPerPointSE[pr.name] = round4(c.lostSE / pr.amount * pr.per)
		row.WaitPerPoint[pr.name] = round4(-c.wait / pr.amount * pr.per)
		fmt.Printf(" %s %.3f ± %.3f (wait %.3f, wipes %+.2f/h)", pr.name, row.SecondsPerPoint[pr.name], row.SecondsPerPointSE[pr.name], row.WaitPerPoint[pr.name], c.wipes)
	}
	fmt.Println()
	return row
}

// poolWeights fills each row's weights from its own seconds a point and its neighbours' (the
// levels 5 below and above). A point of healing power saves under a second an hour, and at some
// levels of the Discipline route almost nothing (0.02 s/h at 30 and 40), so a level alone can
// divide by noise. Summed over three levels the unit holds.
func poolWeights(rows []*weightsRow) {
	for _, r := range rows {
		var win []*weightsRow
		for _, o := range rows {
			if abs(o.Level-r.Level) <= 5 {
				win = append(win, o)
			}
		}
		r.Weights, r.Errors = map[string]float64{}, map[string]float64{}
		unit, unitVar := 0.0, 0.0
		for _, o := range win {
			unit += o.SecondsPerPoint["HealingPower"]
			unitVar += o.SecondsPerPointSE["HealingPower"] * o.SecondsPerPointSE["HealingPower"]
		}
		for _, pr := range healerProbes() {
			sum, v := 0.0, 0.0
			for _, o := range win {
				sum += o.SecondsPerPoint[pr.name]
				v += o.SecondsPerPointSE[pr.name] * o.SecondsPerPointSE[pr.name]
			}
			w := sum / unit
			// One standard error of the ratio (the delta method, leaving out that the probe and
			// the unit share seeds, which only makes it smaller).
			if pr.name != "HealingPower" {
				r.Errors[pr.name] = round3(math.Sqrt(v+w*w*unitVar) / math.Abs(unit))
			}
			r.Weights[pr.name] = round3(math.Max(0, w))
		}
		for name, w := range unplayed {
			r.Weights[name] = w
		}
	}
}

func round3(x float64) float64 { return math.Round(x*1000) / 1000 }
func round4(x float64) float64 { return math.Round(x*10000) / 10000 }

func runWeights(path string, index []dungeonreplay.IndexEntry, visits map[string]*dungeonreplay.Visit, curve *dungeonreplay.HealthCurve) {
	scale := floats(*scalesFlag)[0]
	var files []*weightsFileOut
	for _, spec := range []struct {
		name, dir, file string
	}{{"Holy", *holyDir, "holy"}, {"Discipline", *discDir, "disc"}} {
		if spec.dir == "" {
			continue
		}
		out := &weightsFileOut{Route: spec.name, Note: fmt.Sprintf("tools/dungeonbench -weights: the seconds an hour a dungeon group loses to our mana and deaths, damage ×%g, %d repeats of %d iterations a visit; the rotations tuned in phase 5 (tuned_knobs.json); docs/dungeon_healing_design.md, phases 3 and 5", scale, *repeats, *iterations)}
		for _, level := range floats(*levelsFlag) {
			if row := measureWeights(spec.name, spec.dir, int32(level), scale, index, visits, curve); row != nil {
				out.Levels = append(out.Levels, row)
			}
		}
		sort.Slice(out.Levels, func(a, b int) bool { return out.Levels[a].Level < out.Levels[b].Level })
		poolWeights(out.Levels)
		writeWeights(fmt.Sprintf(path, spec.file), out)
		files = append(files, out)
	}
	if len(files) == 2 {
		writeWeights(strings.Replace(path, "_%s", "", 1), combineWeights(files[0], files[1]))
	}
}

func writeWeights(path string, out *weightsFileOut) {
	data, _ := json.MarshalIndent(out, "", "  ")
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		log.Fatal(err)
	}
}

func readWeights(path string) *weightsFileOut {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	out := &weightsFileOut{}
	if err := json.Unmarshal(data, out); err != nil {
		log.Fatalf("%s: %v", path, err)
	}
	return out
}

// combineWeights is one weight set for both routes, for BayovCore's Upgrades, which has one set a
// spec: at each level the mean of the two routes' seconds a point, then pooled as a route's are.
// A point of a mana stat saves about as many seconds on either route. The routes differ mostly in
// what healing power saves, so the mean puts the unit between theirs.
func combineWeights(a, b *weightsFileOut) *weightsFileOut {
	out := &weightsFileOut{Route: a.Route + " and " + b.Route, Note: a.Note + "; the mean of both routes' seconds a point"}
	byLevel := map[int32]*weightsRow{}
	for _, r := range b.Levels {
		byLevel[r.Level] = r
	}
	for _, ra := range a.Levels {
		rb := byLevel[ra.Level]
		if rb == nil {
			continue
		}
		row := &weightsRow{Level: ra.Level, Unit: ra.Unit, Scale: ra.Scale, LostPerHour: math.Round((ra.LostPerHour + rb.LostPerHour) / 2),
			WipesPerHour: round3((ra.WipesPerHour + rb.WipesPerHour) / 2), SecondsPerPoint: map[string]float64{},
			SecondsPerPointSE: map[string]float64{}, WaitPerPoint: map[string]float64{}, Visits: ra.Visits, Pulls: ra.Pulls,
			Priest: a.Route + ": " + ra.Priest + "; " + b.Route + ": " + rb.Priest}
		for name := range ra.SecondsPerPoint {
			row.SecondsPerPoint[name] = round4((ra.SecondsPerPoint[name] + rb.SecondsPerPoint[name]) / 2)
			row.SecondsPerPointSE[name] = round4(math.Hypot(ra.SecondsPerPointSE[name], rb.SecondsPerPointSE[name]) / 2)
			row.WaitPerPoint[name] = round4((ra.WaitPerPoint[name] + rb.WaitPerPoint[name]) / 2)
		}
		out.Levels = append(out.Levels, row)
	}
	poolWeights(out.Levels)
	return out
}
