// Command abtest is a paired A/B run of two tankbench requests (same tank, e.g. one APL line
// apart) on the tank encounters, scored the way tools/tankbench -encounter does.
//
//	abtest [-preset max_threat|balanced|max_survival|max_dps] [-iters 1000] [-seed 1] A.json B.json [encounter.json ...]
//
// The preset is a setup (tankscore.Setups), scored on the goals A's class uses for it
// (tools/rotopt/phase0_specs.json, as tankbench), or the name of some goals themselves (balanced+dps,
// max-dps, or a bare survival weight). It is inferred from A's filename suffix when not given. Both runs use the same seed
// (-seed, spaced apart by tankscore.Seed so two seeds share no iterations, and each boss on its own
// iterations, tankscore.BossSeed), so iteration k of each has the same rolls, and tankscore's
// PairedDiff pairs them.
package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wowsims/classic/sim"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/tools/tankscore"
	"google.golang.org/protobuf/encoding/protojson"
	googleProto "google.golang.org/protobuf/proto"
)

// tankbench's flag defaults.
const (
	dpsStart    = 2.0
	dpsThreat   = 1.0
	deathTarget = 0.05
	window      = 6
)

func main() {
	preset := flag.String("preset", "", "max_threat|balanced|max_survival|max_dps on the goals A's class uses, or the goals' own name (balanced+dps, max-dps); default: A's filename suffix")
	iters := flag.Int("iters", 1000, "iterations per run")
	seed := flag.Int64("seed", 1, "random seed, spaced a billion iterations apart (tankscore.Seed) so two seeds share no iterations")
	flag.Parse()
	args := flag.Args()
	if len(args) < 2 {
		fail(fmt.Errorf("usage: abtest [-preset p] [-iters n] [-seed s] A.json B.json [encounter.json ...]"))
	}
	pathA, pathB, encs := args[0], args[1], args[2:]
	if *preset == "" {
		*preset = tankscore.SetupOf(strings.TrimSuffix(filepath.Base(pathA), ".json"))
		if *preset == "" {
			fail(fmt.Errorf("can't infer the preset from %s; pass -preset", pathA))
		}
	}
	obj, goals, err := objective(*preset, load(pathA).Raid.Parties[0].Players[0], tankscore.SpecsFile)
	if err != nil {
		fail(err)
	}
	if len(encs) == 0 {
		var err error
		if encs, err = filepath.Glob("tools/encounters/*.json"); err != nil || len(encs) == 0 {
			fail(fmt.Errorf("no encounter files (run from the repo root): %v", err))
		}
	}
	sim.RegisterAll()

	fmt.Printf("A=%s B=%s preset=%s goals=%s iters=%d\n", filepath.Base(pathA), filepath.Base(pathB), *preset, goals, *iters)
	fmt.Printf("%-13s %8s %8s %7s %6s %8s %8s\n", "boss", "scoreA", "scoreB", "diff", "se", "safeDiff", "needDiff")
	var sum, sumSq float64
	var n int
	for _, ep := range encs {
		enc, err := tankscore.LoadEncounter(ep)
		if err != nil {
			fail(err)
		}
		boss := strings.TrimSuffix(filepath.Base(ep), ".json")
		ma := runOne(pathA, enc, *iters, *seed)
		mb := runOne(pathB, enc, *iters, *seed)
		sa, sb := obj.Score(ma, int32(*iters)), obj.Score(mb, int32(*iters))
		diff, se, paired := obj.PairedDiff(ma.TankScore, mb.TankScore, ma.Dps.GetAllValues(), mb.Dps.GetAllValues())
		note := ""
		if !paired {
			diff, se = sb.Value-sa.Value, math.Hypot(sa.StdErr, sb.StdErr)
			note = " (unpaired)"
		}
		need := fmt.Sprintf("%8.0f", sb.Needed-sa.Needed)
		if sa.Needed < 0 || sb.Needed < 0 {
			need = fmt.Sprintf("%8s", "none")
		}
		fmt.Printf("%-13s %8.0f %8.0f %7.1f %6.1f %8.1f %s%s\n", boss, sa.Value, sb.Value, diff, se, sb.SafeDps-sa.SafeDps, need, note)
		sum += diff
		sumSq += se * se
		n++
	}
	if n > 0 {
		// Each boss runs its own iterations (tankscore.BossSeed), so their errors are independent.
		se := math.Sqrt(sumSq) / float64(n)
		fmt.Printf("%-13s %8s %8s %7.1f %6.1f\n", "scoring_mean", "", "", sum/float64(n), se)
	}
}

// objective is what the preset scores the tank on, and the name of its goals: a setup's are the ones the tank's class
// uses (specsFile), anything else names goals itself.
func objective(preset string, tank *proto.Player, specsFile string) (tankscore.Objective, string, error) {
	goals := preset
	if slices.ContainsFunc(tankscore.Setups, func(s tankscore.Setup) bool { return s.Name == preset }) {
		classes, err := tankscore.LoadClassGoals(specsFile)
		if err != nil {
			return tankscore.Objective{}, "", err
		}
		setups, err := classes.Of(tank)
		if err != nil {
			return tankscore.Objective{}, "", err
		}
		if goals = setups[preset]; goals == "" {
			return tankscore.Objective{}, "", fmt.Errorf("a %s has no %s setup", tank.Class, preset)
		}
	}
	w, err := tankscore.PresetWeights(goals)
	if err != nil {
		return tankscore.Objective{}, "", err
	}
	o := w.Objective()
	o.Death = deathTarget
	return o, goals, nil
}

func load(path string) *proto.RaidSimRequest {
	data, err := os.ReadFile(path)
	if err != nil {
		fail(err)
	}
	rsr := &proto.RaidSimRequest{}
	if err := protojson.Unmarshal(data, rsr); err != nil {
		fail(fmt.Errorf("%s: %w", path, err))
	}
	return rsr
}

// runOne sets the request up as tankbench -encounter does and returns the tank's metrics.
func runOne(path string, enc *tankscore.Encounter, iters int, seed int64) *proto.UnitMetrics {
	rsr := load(path)
	rsr.SimOptions.Iterations = int32(iters)
	rsr.SimOptions.SaveAllValues = true // each fight's own DPS, for PairedDiff
	rsr.SimOptions.RandomSeed = tankscore.BossSeed(seed, enc.Name)
	tankscore.UseEncounter(rsr, enc)
	h := enc.Healing
	var hm *proto.HealingModel
	if h != nil && h.Healers > 0 && h.HpsEach > 0 && h.CastSeconds > 0 {
		hm = enc.HealingModel(*h)
	} else { // tankbench's flag defaults: tankscore.HealerHPS every 2 +- 1 s
		hm = &proto.HealingModel{Hps: tankscore.HealerHPS, CadenceSeconds: 2, CadenceVariation: 1, BurstWindow: window}
		hm.Reactive = enc.ReactiveHealing.Model()
	}
	tankscore.MakeTank(rsr, hm, &proto.TankScoring{DpsStart: dpsStart, ThreatPerDamage: dpsThreat})
	res := core.RunRaidSimConcurrent(googleProto.Clone(rsr).(*proto.RaidSimRequest))
	if res.Error != nil {
		fail(fmt.Errorf("%s: %s", path, res.Error.Message))
	}
	m := res.RaidMetrics.Parties[0].Players[0]
	if m.TankScore == nil {
		fail(fmt.Errorf("%s: no tank score (the boss didn't attack the tank)", path))
	}
	return m
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
