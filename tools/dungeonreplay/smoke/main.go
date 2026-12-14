// smoke plays one logged dungeon visit with a level-N Priest healing it, or checks the replay
// against the logs (-validate). Phase 1 of docs/dungeon_healing_design.md: the dungeon bench
// (phase 2) does the real runs.
//
// The Priest comes from a levelingplan level request (levelingplan -in CONFIG -level-requests DIR
// writes DIR/level_NN.json), with holy_dungeon or disc_dungeon (dungeonreplay.DungeonAPL) in place
// of its leveling rotation.
//
//	go run --tags=with_db ./tools/dungeonreplay/smoke -priest DIR/level_53.json -visit 111326_101810_02
//	go run --tags=with_db ./tools/dungeonreplay/smoke -priest DIR/level_53.json -validate
package main

import (
	"flag"
	"fmt"
	"log"
	"math"

	"github.com/wowsims/classic/sim"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/tools/dungeonreplay"
)

func main() {
	dir := flag.String("dir", dungeonreplay.DefaultDir(), "the pull files (tools/dungeon_logs/extract.py)")
	curvePath := flag.String("curve", "tools/dungeon_logs/health_curve.json", "the party's health by level")
	priestPath := flag.String("priest", "", "a levelingplan level request (level_NN.json): the Priest is its first player")
	visitID := flag.String("visit", "", "the visit to play (an id in index.json)")
	level := flag.Int("level", 0, "our level (the Priest's when 0)")
	iterations := flag.Int("iterations", 20, "iterations")
	maxGap := flag.Float64("max-gap", 0, "the longest gap between pulls, seconds (0 takes 10, under 0 the logged gaps)")
	validate := flag.Bool("validate", false, "check the replay against every visit's log with nobody healing")
	debug := flag.Bool("debug", false, "print the first iteration's log")
	disc := flag.Bool("disc", false, "play disc_dungeon (holy_dungeon otherwise)")
	retries := flag.Int("wipe-retries", -1, "plays a wiped pull again this many times (under 0 never)")
	verbose = flag.Bool("v", false, "with -validate, print each slot that fails")
	flag.Parse()
	sim.RegisterAll()

	priest, err := loadPriest(*priestPath)
	if err != nil {
		log.Fatal(err)
	}
	if *validate {
		if err := validateAll(*dir, priest); err != nil {
			log.Fatal(err)
		}
		return
	}

	curve, err := dungeonreplay.LoadHealthCurve(*curvePath)
	if err != nil {
		log.Fatal(err)
	}
	v, err := dungeonreplay.LoadVisit(*dir, *visitID)
	if err != nil {
		log.Fatal(err)
	}
	if v.Healer == nil || v.Tank == nil {
		log.Fatalf("%s has no healer or tank", v.ID)
	}
	ourLevel := int32(*level)
	if ourLevel == 0 {
		ourLevel = priest.Level
	}
	o := dungeonreplay.Options{Level: ourLevel, Curve: curve, MaxGapSeconds: *maxGap, WipeRetries: int32(*retries)}
	priest.Rotation = dungeonreplay.DungeonAPL(*disc, priest.Level, len(dungeonreplay.Slots(v, o))-1)
	st, err := dungeonreplay.HealerStats(dungeonreplay.Request(priest, dungeonreplay.Replay(v, o), 1, 1))
	if err != nil {
		log.Fatal(err)
	}
	healerHealth := st[proto.Stat_StatHealth]
	o.HealerHealth = healerHealth
	req := dungeonreplay.Request(priest, dungeonreplay.Replay(v, o), int32(*iterations), 1)
	req.SimOptions.Debug = *debug
	if *debug {
		req.SimOptions.Iterations = 1
	}
	res := core.RunRaidSimConcurrent(req)
	if res.Error != nil {
		log.Fatal(res.Error.Message)
	}
	if *debug {
		fmt.Println(res.Logs)
	}
	m := res.EncounterMetrics.DungeonReplay
	p := res.RaidMetrics.Parties[0].Players[0]
	fmt.Printf("%s, %s, logged at %d with a %s healer and a %s tank; our Priest at %d (%.0f health), %d iterations\n",
		v.ID, v.Dungeon, v.Level, v.Members[*v.Healer].Class, v.Members[*v.Tank].Class, ourLevel, healerHealth, *iterations)
	fmt.Printf("  Priest: %.0f mana, %.0f Intellect, %.0f Spirit, %.0f healing power, %.0f MP5\n", st[proto.Stat_StatMana],
		st[proto.Stat_StatIntellect], st[proto.Stat_StatSpirit], st[proto.Stat_StatHealingPower]+st[proto.Stat_StatSpellPower], st[proto.Stat_StatMP5])
	fmt.Printf("  slots' health: ")
	for _, s := range req.Encounter.DungeonReplay.Slots {
		fmt.Printf("%.0f%s ", s.MaxHealth, map[bool]string{true: " (tank)"}[s.Tank])
	}
	fmt.Println()
	fmt.Printf("  run %.1f min (%.1f in %0.f pulls), lost %.0f s (%.0f s an hour): waited %.0f s on mana, %.2f deaths, %.2f wipes\n",
		m.Seconds/60, m.SecondsInPulls/60, m.Pulls, m.SecondsLost, m.SecondsLostPerHour, m.SecondsWaited, m.Deaths, m.Wipes)
	fmt.Printf("  mana: spent %.0f, %.0f%% at pulls' end on average, %.1f pulls ended under 10%%; drank %.0f s in %.1f drinks\n",
		m.ManaSpent, 100*m.ManaAtPullEnd, m.LowManaPulls, m.SecondsDrinking, m.Drinks)
	fmt.Printf("  effective healing %.0f (EHPS %.1f, HPS with overheal %.1f), damage taken %.0f; slots' damage: %v\n",
		p.Ehps.GetAvg()*m.Seconds, p.Ehps.GetAvg(), p.Hps.GetAvg(), m.DamageTaken, rounded(m.SlotDamageTaken))
}

var verbose *bool

func rounded(xs []float64) []int {
	out := make([]int, len(xs))
	for i, x := range xs {
		out[i] = int(math.Round(x))
	}
	return out
}

func loadPriest(path string) (*proto.Player, error) {
	if path == "" {
		return nil, fmt.Errorf("-priest is needed: a levelingplan level request (levelingplan -in CONFIG -level-requests DIR)")
	}
	return dungeonreplay.LoadPriest(path)
}

// validateAll is validation 1 of the design: per visit, (1) the damage each slot takes with
// health enough to never die equals the logged damage (what landed plus what shields took), and
// (2) at the logged health with nobody healing, each slot that died in the log dies in the sim
// too, no later than it did in the log. Gaps are the logged ones, so the sim's clock is the log's.
func validateAll(dir string, priest *proto.Player) error {
	index, err := dungeonreplay.LoadIndex(dir)
	if err != nil {
		return err
	}
	priest.Rotation = &proto.APLRotation{Type: proto.APLRotation_TypeAPL}
	var hitsOK, hitsAll, deathsOK, deathsAll, late int
	worst := 0.0
	for _, e := range index {
		v, err := dungeonreplay.LoadVisit(dir, e.ID)
		if err != nil {
			return err
		}
		// (1) Damage.
		o := dungeonreplay.Options{AllDummies: true, DummyHealth: 1e9, MaxGapSeconds: -1, WipeRetries: -1, NoOtherHeals: true}
		replay := dungeonreplay.Replay(v, o)
		res := core.RunRaidSimConcurrent(dungeonreplay.Request(priest, replay, 1, 1))
		if res.Error != nil {
			return fmt.Errorf("%s: %s", v.ID, res.Error.Message)
		}
		slots := dungeonreplay.Slots(v, o)
		logged := make([]float64, len(slots))
		slotOf := map[int]int{}
		for si, s := range slots {
			for _, mi := range s.Members {
				slotOf[mi] = si
			}
		}
		for _, p := range v.Pulls {
			for _, h := range p.Hits {
				logged[slotOf[int(h[dungeonreplay.HitMember])]] += h[dungeonreplay.HitAmount] + h[dungeonreplay.HitAbsorbed]
			}
		}
		got := res.EncounterMetrics.DungeonReplay.SlotDamageTaken
		for i := range logged {
			hitsAll++
			off := math.Abs(got[i]-logged[i]) / math.Max(logged[i], 1)
			worst = math.Max(worst, off)
			if off < 1e-6 {
				hitsOK++
			}
		}

		// (2) Deaths at the logged health, nobody healing.
		// No tank, so no wipes: every hit lands as logged, as long as its target lives.
		o = dungeonreplay.Options{AllDummies: true, MaxGapSeconds: -1, WipeRetries: -1, NoOtherHeals: true}
		replay = dungeonreplay.Replay(v, o)
		for _, s := range replay.Slots {
			s.Tank = false
		}
		res = core.RunRaidSimConcurrent(dungeonreplay.Request(priest, replay, 1, 1))
		if res.Error != nil {
			return fmt.Errorf("%s: %s", v.ID, res.Error.Message)
		}
		first := res.EncounterMetrics.DungeonReplay.SlotFirstDeath
		loggedFirst := map[int]float64{}
		for _, d := range v.Deaths {
			si := slotOf[int(d[1])]
			if t, ok := loggedFirst[si]; !ok || d[0] < t {
				loggedFirst[si] = d[0]
			}
		}
		for si, t := range loggedFirst {
			deathsAll++
			if first[si] >= 0 && first[si] <= t+1 {
				deathsOK++
			} else if first[si] >= 0 {
				late++
			}
			if *verbose && !(first[si] >= 0 && first[si] <= t+1) {
				fmt.Printf("  %s %s slot %d (%s): died at %.1f in the log, %.1f in the sim\n", v.ID, v.Dungeon, si,
					v.Members[slots[si].Members[0]].Class, t, first[si])
			}
		}
	}
	fmt.Printf("damage: %d of %d slots take the logged damage exactly (worst off by %.2g)\n", hitsOK, hitsAll, worst)
	fmt.Printf("deaths: %d of %d slots that died in the log die in the sim no later, with nobody healing (%d later, %d never)\n",
		deathsOK, deathsAll, late, deathsAll-deathsOK-late)
	return nil
}
