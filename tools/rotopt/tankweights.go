package main

import (
	"fmt"
	"math"
	"runtime"
	"strings"
	"sync"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
	"github.com/wowsims/classic/tools/tankscore"
	goproto "google.golang.org/protobuf/proto"
)

// tankWeight is one stat a tank's weights cover, and the step it's moved by either side of the
// build: core.StatWeights's steps (10 for an attribute, 20 for armor, 1 for a percent, 3 weapon
// DPS), with 5 for Defense, whose 1 point (0.04% avoidance) drowns in the noise.
type tankWeight struct {
	name string
	stat stats.UnitStat
	step float64
}

var tankWeightStats = []tankWeight{
	{"AttackPower", stats.UnitStatFromStat(stats.AttackPower), 20},
	{"Strength", stats.UnitStatFromStat(stats.Strength), 10},
	{"Agility", stats.UnitStatFromStat(stats.Agility), 10},
	{"Stamina", stats.UnitStatFromStat(stats.Stamina), 10},
	{"Armor", stats.UnitStatFromStat(stats.Armor), 20},
	{"BonusArmor", stats.UnitStatFromStat(stats.BonusArmor), 20},
	{"Defense", stats.UnitStatFromStat(stats.Defense), 5},
	{"Dodge", stats.UnitStatFromStat(stats.Dodge), 1},
	{"MeleeHit", stats.UnitStatFromStat(stats.MeleeHit), 1},
	{"MeleeCrit", stats.UnitStatFromStat(stats.MeleeCrit), 1},
	// 1 point is 1% off the boss's dodge and parry (spell_outcome.go divides by 100).
	{"Expertise", stats.UnitStatFromStat(stats.Expertise), 1},
	{"MainHandDps", stats.UnitStatFromPseudoStat(proto.PseudoStat_PseudoStatMainHandDps), 3},
}

// tankWeights is the weight of each stat in the tank score (-tank with -weights): the paired
// difference between the build with step more and step less of it, per point, as the mean over
// the encounters (or the one fight). Both sides run on the base build's seed, so the difference
// is far less noisy than either score (tankscore.PairedDiff). AP is attack power equivalents.
//
// A percent stat moves 1% each way, so a stat near a cap (hit) reads the average of its two sides.
func (s *setup) tankWeights(rot *proto.APLRotation, durations []float64, iterations int32) string {
	type side struct{ low, high result }
	sides := make([][]side, len(tankWeightStats))
	for i := range sides {
		sides[i] = make([]side, len(durations))
	}
	bases := make([]result, len(durations))
	var errs []string
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, scoreParallel)
	run := func(d int, mod func(*proto.RaidSimRequest), out *result) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			request := s.runRequest(rot, durations[d], iterations)
			if mod != nil {
				mod(request)
			}
			res, err := simulateAt(request, durations[d])
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, err.Error())
				return
			}
			*out = res
		}()
	}
	bonus := func(stat stats.UnitStat, value float64) func(*proto.RaidSimRequest) {
		return func(r *proto.RaidSimRequest) {
			p := r.Raid.Parties[0].Players[0]
			if p.BonusStats == nil {
				p.BonusStats = &proto.UnitStats{}
			} else {
				p.BonusStats = goproto.Clone(p.BonusStats).(*proto.UnitStats)
			}
			if len(p.BonusStats.Stats) < int(stats.Len) {
				p.BonusStats.Stats = append(p.BonusStats.Stats, make([]float64, int(stats.Len)-len(p.BonusStats.Stats))...)
			}
			if len(p.BonusStats.PseudoStats) < int(stats.PseudoStatsLen) {
				p.BonusStats.PseudoStats = append(p.BonusStats.PseudoStats, make([]float64, int(stats.PseudoStatsLen)-len(p.BonusStats.PseudoStats))...)
			}
			stat.AddToStatsProto(p.BonusStats, value)
		}
	}
	for d := range durations {
		run(d, nil, &bases[d])
		for i, w := range tankWeightStats {
			run(d, bonus(w.stat, -w.step), &sides[i][d].low)
			run(d, bonus(w.stat, w.step), &sides[i][d].high)
		}
	}
	wg.Wait()
	if len(errs) > 0 {
		return "tank weights failed: " + strings.Join(errs, "; ") + "\n"
	}
	for _, r := range bases {
		if len(r.tankParts) != 1 || r.tankParts[0].obj == nil {
			return "tank weights: a run has no tank score (is -tank set?)\n"
		}
	}

	var sb strings.Builder
	n := float64(len(durations))
	fmt.Fprintf(&sb, "%d fight(s), %d iterations each; score/point is the tank score (raid DPS) per point, a percent stat's point 1%%\n", len(durations), iterations)
	{
		objective := func(r result) tankscore.Objective { return *r.tankParts[0].obj }
		score := func(r result) tankscore.Score {
			return objective(r).Score(&proto.UnitMetrics{TankScore: r.tankParts[0].raw}, iterations)
		}
		var base, baseVar float64
		for _, b := range bases {
			sc := score(b)
			base += sc.Value
			baseVar += sc.StdErr * sc.StdErr
		}
		// The paired differences, one bootstrap per stat and fight, all at once: each sorts its
		// resamples, which takes a while at a few hundred thousand iterations.
		type paired struct {
			diff, se float64
			ok       bool
		}
		pairs := make([][]paired, len(tankWeightStats))
		var pwg sync.WaitGroup
		psem := make(chan struct{}, runtime.NumCPU())
		for i := range tankWeightStats {
			pairs[i] = make([]paired, len(durations))
			for d := range durations {
				pwg.Add(1)
				go func() {
					defer pwg.Done()
					psem <- struct{}{}
					defer func() { <-psem }()
					lo, hi := sides[i][d].low, sides[i][d].high
					p := &pairs[i][d]
					p.diff, p.se, p.ok = objective(lo).PairedDiff(lo.tankParts[0].raw, hi.tankParts[0].raw)
				}()
			}
		}
		pwg.Wait()
		weights := make([]float64, len(tankWeightStats))
		stderrs := make([]float64, len(tankWeightStats))
		unpaired := make([]bool, len(tankWeightStats))
		// The two parts of the score, per point: SafeDPS and the healing needed (unpaired means).
		safeDps := make([]float64, len(tankWeightStats))
		needed := make([]float64, len(tankWeightStats))
		for i, w := range tankWeightStats {
			var sum, variance float64
			for d := range durations {
				lo, hi := sides[i][d].low, sides[i][d].high
				diff, se, ok := pairs[i][d].diff, pairs[i][d].se, pairs[i][d].ok
				if !ok {
					l, h := score(lo), score(hi)
					diff, se = h.Value-l.Value, math.Hypot(h.StdErr, l.StdErr)
					unpaired[i] = true
				}
				sum += diff
				variance += se * se
				l, h := score(lo), score(hi)
				safeDps[i] += (h.SafeDps - l.SafeDps) / n / (2 * w.step)
				needed[i] += (h.Needed - l.Needed) / n / (2 * w.step)
			}
			weights[i] = sum / n / (2 * w.step)
			stderrs[i] = math.Sqrt(variance) / n / (2 * w.step)
		}
		fmt.Fprintf(&sb, "\nweight %.3g: tank score %.1f (±%.1f)\n", objective(bases[0]).Weight, base/n, math.Sqrt(baseVar)/n)
		fmt.Fprintf(&sb, "%-12s %5s %16s %16s %11s %11s\n", "stat", "step", "score/point", "AP equivalent", "SafeDPS/pt", "healing/pt")
		ap := weights[0]
		for i, w := range tankWeightStats {
			eq := "n/a"
			if ap > 0 {
				eq = fmt.Sprintf("%6.2f (±%.2f)", weights[i]/ap, stderrs[i]/ap)
			}
			note := ""
			if unpaired[i] {
				note = "  unpaired (a side rejected or didn't pair): errors added up"
			}
			fmt.Fprintf(&sb, "%-12s %5g %8.3f ±%.3f %16s %11.3f %11.3f%s\n", w.name, w.step, weights[i], stderrs[i], eq, safeDps[i], needed[i], note)
		}
	}
	return sb.String()
}
