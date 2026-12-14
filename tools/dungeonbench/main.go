// dungeonbench is phase 2 of docs/dungeon_healing_design.md: the leveling plan's Priest heals the
// logged dungeon pulls of its level band with holy_dungeon or disc_dungeon (dungeonreplay.DungeonAPL),
// and we score the time the group loses to its mana and to deaths.
//
// The Priests come from levelingplan level requests, one directory a route:
//
//	go run --tags=with_db ./tools/levelingplan -in tools/levelingplan/configs/undead_priest_leveling_holy.json -level-requests /tmp/holy
//	go run --tags=with_db ./tools/levelingplan -in tools/levelingplan/configs/undead_priest_leveling_disc.json -level-requests /tmp/disc
//	go run --tags=with_db ./tools/dungeonbench -holy /tmp/holy -disc /tmp/disc -levels 20,30,40,50,60
//	go run --tags=with_db ./tools/dungeonbench -holy /tmp/holy -validate
//	go run --tags=with_db ./tools/dungeonbench -holy /tmp/holy -disc /tmp/disc -levels 15,20,25,30,35,40,45,50,55,60 -scales 0.7,1 -weights 'ui/healing_priest/dungeon_weights_%s.json'
//	go run --tags=with_db ./tools/dungeonbench -holy /tmp/holy -levels 15,20,25,30,35,40,45,50,55,60 -scales 0.7,1 -iterations 10 -repeats 8 -search /tmp/tuned_holy.json
//
// The rotations play the knobs tuned for each level (dungeonreplay.TunedKnobs, phase 5's -search),
// or phase 2's with -untuned.
//
// A level's runs are the visits logged within -band levels of it, each played -repeats times (a
// seed each) with -iterations iterations. A repeat's score sums every visit's, so the spread of
// the repeats is the noise of a band's number.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/wowsims/classic/sim"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/priest"
	"github.com/wowsims/classic/tools/dungeonreplay"
	googleProto "google.golang.org/protobuf/proto"
)

var (
	dir        = flag.String("dir", dungeonreplay.DefaultDir(), "the pull files (tools/dungeon_logs/extract.py)")
	curvePath  = flag.String("curve", "tools/dungeon_logs/health_curve.json", "the party's health by level")
	holyDir    = flag.String("holy", "", "levelingplan level requests of the Holy route (level_NN.json)")
	discDir    = flag.String("disc", "", "levelingplan level requests of the Discipline route")
	holyAlt    = flag.String("holy-b", "", "another Holy route's level requests (a talent order), played and compared as Holy B")
	levelsFlag = flag.String("levels", "20,30,40,50,60", "our levels")
	band       = flag.Int("band", 5, "the visits logged within this many levels of ours")
	iterations = flag.Int("iterations", 10, "iterations of a visit in a repeat")
	repeats    = flag.Int("repeats", 5, "repeats with their own seeds, for the noise")
	scalesFlag = flag.String("scales", "1", "damage scales, comma separated")
	tankClass  = flag.String("tank", "", "only visits this class tanked (Warrior), all when empty")
	maxGap     = flag.Float64("max-gap", 0, "the longest gap between pulls, seconds (0 takes 10, under 0 the logged gaps)")
	noOthers   = flag.Bool("no-others", false, "leave out the rest of the party's heals (phase 1's replay)")
	startMana  = flag.Float64("start-mana", 0, "the group starts a pull once the healer has this share of its mana (0 takes 0.8)")
	retries    = flag.Int("wipe-retries", -1, "plays a wiped pull again this many times (under 0 never)")
	workers    = flag.Int("workers", 16, "sims at once")
	validate   = flag.Bool("validate", false, "validation 2: our healing per pull against the logged healer's, at the logged level")
	outPath    = flag.String("out", "", "write the results as JSON here")
	knobsFlag  = flag.String("knobs", "", `the rotations' thresholds over the tuned ones, as JSON like {"OtherRenew":0.7}`)
	untuned    = flag.Bool("untuned", false, "play dungeonreplay.DefaultKnobs, not the knobs tuned for each level (TunedKnobs)")
	writeAPLs  = flag.String("write-apls", "", "write holy_dungeon and disc_dungeon at 60 into this directory and stop")
	weightsOut = flag.String("weights", "", "measure each route's stat weights at -levels and write them here, %s taking the route (holy, disc); with both routes, the two together go where _%s is left out")
	combine    = flag.String("combine", "", "with -weights, only write the two routes' files given here (holy,disc) as one set")
)

func main() {
	flag.Parse()
	sim.RegisterAll()
	if *writeAPLs != "" {
		for name, disc := range map[string]bool{"holy_dungeon": false, "disc_dungeon": true} {
			data := aplJSON(dungeonreplay.DungeonAPLWith(disc, 60, 4, knobsFor(disc, 60)))
			if err := os.WriteFile(filepath.Join(*writeAPLs, name+".apl.json"), data, 0o644); err != nil {
				log.Fatal(err)
			}
		}
		return
	}
	index, err := dungeonreplay.LoadIndex(*dir)
	if err != nil {
		log.Fatal(err)
	}
	curve, err := dungeonreplay.LoadHealthCurve(*curvePath)
	if err != nil {
		log.Fatal(err)
	}
	visits := map[string]*dungeonreplay.Visit{}
	for _, e := range index {
		v, err := dungeonreplay.LoadVisit(*dir, e.ID)
		if err != nil {
			log.Fatal(err)
		}
		if v.Healer != nil && v.Tank != nil {
			visits[e.ID] = v
		}
	}
	if *validate {
		runValidation(index, visits)
		return
	}
	if *combine != "" {
		parts := strings.Split(*combine, ",")
		writeWeights(strings.Replace(*weightsOut, "_%s", "", 1), combineWeights(readWeights(parts[0]), readWeights(parts[1])))
		return
	}
	if *weightsOut != "" {
		runWeights(*weightsOut, index, visits, curve)
		return
	}
	if *searchOut != "" {
		runSearch(*searchOut, index, visits, curve)
		return
	}

	var results []*result
	for _, scale := range floats(*scalesFlag) {
		for _, level := range floats(*levelsFlag) {
			for _, spec := range []struct {
				name string
				dir  string
			}{{"Holy", *holyDir}, {"Discipline", *discDir}, {"Holy B", *holyAlt}} {
				if spec.dir == "" {
					continue
				}
				r := bench(spec.name, spec.dir, int32(level), scale, index, visits, curve)
				results = append(results, r)
				r.print()
			}
			if n := len(results); n >= 2 && results[n-1].Level == results[n-2].Level && results[n-1].Spec != results[n-2].Spec {
				printDifference(results[n-2], results[n-1])
			}
		}
	}
	if *outPath != "" {
		data, _ := json.MarshalIndent(results, "", "  ")
		if err := os.WriteFile(*outPath, data, 0o644); err != nil {
			log.Fatal(err)
		}
	}
}

func floats(s string) []float64 {
	var out []float64
	for _, f := range strings.Split(s, ",") {
		x, err := strconv.ParseFloat(strings.TrimSpace(f), 64)
		if err != nil {
			log.Fatalf("bad number %q", f)
		}
		out = append(out, x)
	}
	return out
}

// loadPriest is the route's Priest at a level: its level request, the one at 59 for 60 (the plan
// ends at 59), with the dungeon rotation.
func loadPriest(specDir string, level int32) *proto.Player {
	file := level
	for ; file > 0; file-- {
		if _, err := os.Stat(filepath.Join(specDir, fmt.Sprintf("level_%02d.json", file))); err == nil {
			break
		}
	}
	p, err := dungeonreplay.LoadPriest(filepath.Join(specDir, fmt.Sprintf("level_%02d.json", file)))
	if err != nil {
		log.Fatal(err)
	}
	p.Level = level
	return p
}

// A run: one visit played by one Priest, one repeat.
type run struct {
	visit  *dungeonreplay.Visit
	req    *proto.RaidSimRequest
	repeat int
	res    *proto.RaidSimResult
}

func simAll(runs []*run) {
	var wg sync.WaitGroup
	ch := make(chan *run)
	for w := 0; w < *workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for r := range ch {
				r.res = core.RunRaidSim(r.req)
				if r.res.Error != nil {
					log.Fatalf("%s: %s", r.visit.ID, r.res.Error.Message)
				}
			}
		}()
	}
	for _, r := range runs {
		ch <- r
	}
	close(ch)
	wg.Wait()
}

// request is the visit with this Priest at its level: the party at the curve's health of that
// level (or the logged health at level 0) and our Priest's own health on its slot.
func request(p *proto.Player, disc bool, v *dungeonreplay.Visit, o dungeonreplay.Options, seed int64) *proto.RaidSimRequest {
	return requestWith(p, disc, v, o, seed, knobsFor(disc, p.Level))
}

// knobsFor are the rotation's knobs at a level: the tuned ones (or the defaults with -untuned),
// with -knobs over them.
func knobsFor(disc bool, level int32) dungeonreplay.APLKnobs {
	k := dungeonreplay.TunedKnobs(disc, level)
	if *untuned {
		k = dungeonreplay.DefaultKnobs
	}
	if *knobsFlag != "" {
		if err := json.Unmarshal([]byte(*knobsFlag), &k); err != nil {
			log.Fatal(err)
		}
	}
	return k
}

func requestWith(p *proto.Player, disc bool, v *dungeonreplay.Visit, o dungeonreplay.Options, seed int64, k dungeonreplay.APLKnobs) *proto.RaidSimRequest {
	p = googleProto.Clone(p).(*proto.Player)
	p.Rotation = dungeonreplay.DungeonAPLWith(disc, p.Level, len(dungeonreplay.Slots(v, o))-1, k)
	st, err := dungeonreplay.HealerStats(dungeonreplay.Request(p, dungeonreplay.Replay(v, o), 1, 1))
	if err != nil {
		log.Fatal(err)
	}
	o.HealerHealth = st[proto.Stat_StatHealth]
	return dungeonreplay.Request(p, dungeonreplay.Replay(v, o), int32(*iterations), seed)
}

type result struct {
	Spec   string  `json:"spec"`
	Level  int32   `json:"level"`
	Scale  float64 `json:"scale"`
	Visits int     `json:"visits"`
	Pulls  int     `json:"pulls"`
	// Means over the repeats, and their standard errors.
	LostPerHour, LostPerHourSE  float64
	WaitPerHour, WaitPerHourSE  float64
	Hours                       float64
	DeathsPerHour, WipesPerHour float64
	DrinksPerHour, DrinkPerHour float64
	ManaAtPullEnd               float64
	// Effective healing by spell family, as shares of the healer's, and the rest of the party's
	// healing and the damage, per hour.
	Spells                                       map[string]float64
	HealingPerHour, OthersPerHour, DamagePerHour float64
	// The healer's effective healing over the logged healer's, on the same pulls.
	HealingVsLogged float64
	Priest          string
	// Each visit's seconds lost and run seconds, averaged over the repeats, in index order.
	VisitLost, VisitRun []float64 `json:"-"`
}

func (r *result) print() {
	fmt.Printf("%-10s %2d ×%.2f %2d visits %4d pulls %5.1f h: lost %5.0f ± %3.0f s/h (waited %4.0f ± %3.0f), %.1f deaths/h, %.2f wipes/h, %.1f drinks/h (%.0f s/h), mana at pull end %.0f%%, healing %.2f of logged; %s\n",
		r.Spec, r.Level, r.Scale, r.Visits, r.Pulls, r.Hours, r.LostPerHour, r.LostPerHourSE, r.WaitPerHour, r.WaitPerHourSE,
		r.DeathsPerHour, r.WipesPerHour, r.DrinksPerHour, r.DrinkPerHour, 100*r.ManaAtPullEnd, r.HealingVsLogged, r.Priest)
	var names []string
	for k := range r.Spells {
		names = append(names, k)
	}
	sort.Slice(names, func(a, b int) bool { return r.Spells[names[a]] > r.Spells[names[b]] })
	fmt.Printf("    healing %.0f/h, others %.0f/h, damage %.0f/h; by spell:", r.HealingPerHour, r.OthersPerHour, r.DamagePerHour)
	for _, k := range names {
		if r.Spells[k] >= 0.005 {
			fmt.Printf(" %s %.0f%%", k, 100*r.Spells[k])
		}
	}
	fmt.Println()
}

func inBand(e dungeonreplay.IndexEntry, level int32) bool {
	if e.Level == 0 || abs(e.Level-level) > int32(*band) {
		return false
	}
	return *tankClass == "" || strings.EqualFold(e.TankClass, *tankClass)
}

func abs(x int32) int32 {
	if x < 0 {
		return -x
	}
	return x
}

func bench(spec, specDir string, level int32, scale float64, index []dungeonreplay.IndexEntry,
	visits map[string]*dungeonreplay.Visit, curve *dungeonreplay.HealthCurve) *result {
	disc := spec == "Discipline"
	p := loadPriest(specDir, level)
	o := dungeonreplay.Options{Level: level, Curve: curve, DamageScale: scale, MaxGapSeconds: *maxGap, WipeRetries: int32(*retries), NoOtherHeals: *noOthers, StartMana: *startMana}
	res := &result{Spec: spec, Level: level, Scale: scale, Spells: map[string]float64{}}
	var runs []*run
	logged := 0.0
	for _, e := range index {
		v := visits[e.ID]
		if v == nil || !inBand(e, level) {
			continue
		}
		res.Visits++
		res.Pulls += len(v.Pulls)
		for _, x := range dungeonreplay.LoggedHealing(v, o) {
			logged += x
		}
		for rep := 0; rep < *repeats; rep++ {
			runs = append(runs, &run{visit: v, repeat: rep, req: request(p, disc, v, o, int64(1+rep*7919))})
		}
	}
	if len(runs) == 0 {
		return res
	}
	st, _ := dungeonreplay.HealerStats(runs[0].req)
	res.Priest = fmt.Sprintf("%.0f mana, %.0f +heal, %.0f Spirit, %.0f MP5", st[proto.Stat_StatMana],
		st[proto.Stat_StatHealingPower]+st[proto.Stat_StatSpellPower], st[proto.Stat_StatSpirit], st[proto.Stat_StatMP5])
	simAll(runs)

	nv := len(runs) / *repeats
	res.VisitLost = make([]float64, nv)
	res.VisitRun = make([]float64, nv)
	for i, r := range runs {
		m := r.res.EncounterMetrics.DungeonReplay
		res.VisitLost[i / *repeats] += m.SecondsLost / float64(*repeats)
		res.VisitRun[i / *repeats] += (m.Seconds + m.Deaths*60 + m.Wipes*180) / float64(*repeats)
	}
	type sums struct{ lost, run, waited, deaths, wipes, drinks, drinking, healing, others, damage, manaEnd, pulls float64 }
	per := make([]sums, *repeats)
	spells := map[string]float64{}
	for _, r := range runs {
		m := r.res.EncounterMetrics.DungeonReplay
		s := &per[r.repeat]
		s.lost += m.SecondsLost
		s.run += m.Seconds + m.Deaths*60 + m.Wipes*180
		s.waited += m.SecondsWaited
		s.deaths += m.Deaths
		s.wipes += m.Wipes
		s.drinks += m.Drinks
		s.drinking += m.SecondsDrinking
		s.others += m.OthersHealing
		s.damage += m.DamageTaken
		s.manaEnd += m.ManaAtPullEnd * m.Pulls
		s.pulls += m.Pulls
		for _, h := range m.PullHealing {
			s.healing += h
		}
		for _, a := range r.res.RaidMetrics.Parties[0].Players[0].Actions {
			for _, t := range a.Targets {
				if eff := t.Healing - t.Overhealing; eff > 0 {
					spells[family(a.Id)] += eff
				}
			}
		}
	}
	var lph, wph []float64
	tot := sums{}
	for _, s := range per {
		lph = append(lph, s.lost*3600/s.run)
		wph = append(wph, s.waited*3600/s.run)
		tot.run += s.run
		tot.deaths += s.deaths
		tot.wipes += s.wipes
		tot.drinks += s.drinks
		tot.drinking += s.drinking
		tot.healing += s.healing
		tot.others += s.others
		tot.damage += s.damage
		tot.manaEnd += s.manaEnd
		tot.pulls += s.pulls
	}
	res.LostPerHour, res.LostPerHourSE = meanSE(lph)
	res.WaitPerHour, res.WaitPerHourSE = meanSE(wph)
	hours := tot.run / 3600
	res.Hours = hours / float64(*repeats)
	res.DeathsPerHour = tot.deaths / hours
	res.WipesPerHour = tot.wipes / hours
	res.DrinksPerHour = tot.drinks / hours
	res.DrinkPerHour = tot.drinking / hours
	res.ManaAtPullEnd = tot.manaEnd / tot.pulls
	res.HealingPerHour = tot.healing / hours
	res.OthersPerHour = tot.others / hours
	res.DamagePerHour = tot.damage / hours
	res.HealingVsLogged = tot.healing / float64(*repeats) / logged
	all := 0.0
	for _, x := range spells {
		all += x
	}
	for k, x := range spells {
		res.Spells[k] = x / all
	}
	return res
}

func meanSE(xs []float64) (float64, float64) {
	n := float64(len(xs))
	mean := 0.0
	for _, x := range xs {
		mean += x
	}
	mean /= n
	if n < 2 {
		return mean, 0
	}
	ss := 0.0
	for _, x := range xs {
		ss += (x - mean) * (x - mean)
	}
	return mean, math.Sqrt(ss/(n-1)) / math.Sqrt(n)
}

var families = map[int32]string{}

// rankOf is each heal rank's rank, by spell ID.
var rankOf = map[int32]struct{ rank int }{}

func init() {
	add := func(name string, ids ...int32) {
		for _, id := range ids {
			families[id] = name
		}
	}
	for name, ranks := range map[string][]int32{
		"Lesser Heal":        ids(priest.LesserHealRanks),
		"Heal":               ids(priest.HealRanks),
		"Greater Heal":       ids(priest.GreaterHealRanks),
		"Flash Heal":         ids(priest.FlashHealRanks),
		"Prayer of Healing":  ids(priest.PrayerOfHealingRanks),
		"Holy Nova":          ids(priest.HolyNovaRanks),
		"Renew":              ids(priest.RenewRanks),
		"Power Word: Shield": ids(priest.PowerWordShieldRanks),
		"Prayer of Mending":  ids(priest.PrayerOfMendingRanks),
	} {
		add(name, ranks...)
		for i, id := range ranks {
			rankOf[id] = struct{ rank int }{i + 1}
		}
	}
	add("Prayer of Mending", priest.PrayerOfMendingHealID)
	add("Divine Aegis", 431624)
	add("Holy Binding", 1328570)
	add("Penance", priest.PenanceHealSpellId[1:]...)
	add("Penance", priest.PenanceSpellId[1:]...)
}

func ids[T interface{ SpellID() int32 }](ranks []T) []int32 {
	var out []int32
	for _, r := range ranks[1:] {
		out = append(out, r.SpellID())
	}
	return out
}

func family(id *proto.ActionID) string {
	if name, ok := families[id.GetSpellId()]; ok {
		return name
	}
	if id.GetSpellId() != 0 {
		return fmt.Sprintf("spell %d", id.GetSpellId())
	}
	return fmt.Sprintf("other %d", id.GetOtherId())
}

// aplJSON is the rotation as the UI's APL files have it, an item a line.
func aplJSON(rot *proto.APLRotation) []byte {
	var items []string
	for _, item := range rot.PriorityList {
		data, err := protojsonMarshal(item)
		if err != nil {
			log.Fatal(err)
		}
		var compact bytes.Buffer
		if err := json.Compact(&compact, data); err != nil {
			log.Fatal(err)
		}
		items = append(items, "    "+compact.String())
	}
	return []byte("{\n  \"type\": \"TypeAPL\",\n  \"priorityList\": [\n" + strings.Join(items, ",\n") + "\n  ]\n}\n")
}

// printDifference is a's seconds lost an hour less b's, with how far it could move had we logged
// other visits: a bootstrap over the band's visits (the same visits for both, so it's paired), 5th
// to 95th percentile. It holds the logs' noise, which is far bigger than the sim's own (the
// repeats').
func printDifference(a, b *result) {
	rate := func(r *result, pick []int) float64 {
		lost, run := 0.0, 0.0
		for _, i := range pick {
			lost += r.VisitLost[i]
			run += r.VisitRun[i]
		}
		return lost * 3600 / run
	}
	n := len(a.VisitLost)
	if n == 0 || n != len(b.VisitLost) {
		return
	}
	all := make([]int, n)
	for i := range all {
		all[i] = i
	}
	rng := rand.New(rand.NewSource(1))
	var diffs []float64
	pick := make([]int, n)
	for k := 0; k < 2000; k++ {
		for i := range pick {
			pick[i] = rng.Intn(n)
		}
		diffs = append(diffs, rate(a, pick)-rate(b, pick))
	}
	sort.Float64s(diffs)
	fmt.Printf("  %s less %s at %d: %+.0f s/h (visits bootstrap 5-95%%: %+.0f to %+.0f)\n", a.Spec, b.Spec, a.Level,
		rate(a, all)-rate(b, all), diffs[100], diffs[1899])
}
