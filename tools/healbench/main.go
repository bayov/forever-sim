// Command healbench sims healers healing a raid that takes damage, and scores them the way
// docs/healing_sim.md settles it: the damage they carry, in a role.
//
//	go run -tags=with_db ./tools/healbench -role tank -carry tools/healbench/req/shaman_restoration.json
//	go run -tags=with_db ./tools/healbench -encounter tools/encounters/kathris.json -role tank -carry ...
//
// Each request is a RaidSimRequest with the healer as the first player. The bench (tools/healscore)
// scores it as one healer of a mixed team: the tanks from -tank (the tank bench's requests), the
// healer, stand-in healers (-standins, by default one of each healing class's preset for the role)
// up to -healers (by default the role's share of the raid's 4 healers by the logs' healing split: 1
// in the tank role, 3 in the raid role, 4 in both; -team logs for the logs' whole count in each
// role), and -fillers idle copies of the first player of -filler up to the logs' raid. It turns on the healing fight
// (Encounter.track_health), so every player loses health and can die, and nobody has the stand-in
// healing model. -copies fills the team with copies of the healer instead (the bench before
// 2026-12-13).
//
// The damage is a made-up -profile (170 s, the DPS fight's length) or a boss from tools/encounters
// (-encounter), judged at the logs' median kill (raidHealing.fightSeconds) in every role, the tanks
// trading the boss at the logs' stints. Each healer cancels heals at its request's own StopCast
// (stopCastOverheal, healscore.BenchStopCast when it sets none) unless -stopcast sets every one's. -role picks what the healers face and what fails:
//
//   - tank: the boss's melee and its abilities on the tanks, nothing on the raid; the healers are
//     assigned both tanks; the failure is the tanks' deaths a fight.
//   - raid: only the damage on the raid (no boss melee, no tanks); the failure is the others'
//     deaths a fight.
//   - both: everything; the failure is everyone's deaths a fight.
//
// The line (-line deaths, the default) is a fixed number of deaths a fight per role
// (healscore.TankLineDeaths, RaidLineDeaths), so the carry is how much more than real raids' damage
// the team handles at the line; -line fights is the old one (2% of fights with a tank death, 5% with
// any).
//
// With -carry the bench finds the damage carried: the scale of all the damage at which the failure
// reaches 1, on the same fights at every scale. The search (-search lattice, the default) walks the
// scales 1.1^j from a start (-carry-cache's carry a run before found, else a coarse search on a
// quarter of the fights) to the two that bracket the line, and reads the carry between them on a
// power law; -search bisect doubles from 1, bisects 5 times and reads it linearly, with a secant 5%
// either side (healscore.SecantAround) and a sim at the carry. Either way the carry's standard error
// is from each fight's failure at the carry (healscore.Influence) at the slope across a 10% span, whose
// elasticity is the Slope column: d ln(deaths) / d ln(scale) at the carry. Scares at carry is the
// scares a fight there, a diagnostic, and Safe carry (-safe) the damage at which 2% of fights have a
// death, shown, not scored. Mana at carry and Active at carry are the healer's mana left when the
// fight ends, as a share of its mana at the start, and the share of the fight it spent casting, at
// the carry: when mana is not what decides, the first stays high. Below the table it prints the paired error of each two healers' carry gap:
// every healer fights the same fights (-labeled). It reports the death floor next to the carry: the
// deaths at that scale when every player is topped off every 1.5 s or so, which no healer can stop (a
// one-shot, a burst between two heals).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime/pprof"
	"sort"
	"strconv"
	"strings"

	"github.com/wowsims/classic/sim"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/tools/healscore"
)

func main() {
	tankPath := flag.String("tank", healscore.DefaultTank, "the tank's request")
	fillerPath := flag.String("filler", healscore.DefaultFiller, "the request whose first player fills the raid")
	profileName := flag.String("profile", "raid", "a made-up damage profile: "+strings.Join(profileNames(), ", "))
	encounterPath := flag.String("encounter", "", "a boss from tools/encounters, in place of -profile")
	roleName := flag.String("role", "both", "tank, raid or both")
	scale := flag.Float64("scale", 1, "scales all of the damage, the boss's melee too")
	healers := flag.Int("healers", 0, "the team's healers, the healer scored among them (default -team's for the role)")
	teamName := flag.String("team", healscore.TeamSplit, "split: the raid's 4 healers split between the roles by the logs' healing on the tanks (tank 1, raid 3, both 4); logs: each role has the logs' whole healer count (healing.healers for tank, raidHealing.healers otherwise), the bench before 2026-12-21")
	fillers := flag.Int("fillers", -1, "copies of the filler (default none in the tank role, else the logs' raid less its tanks and the healers)")
	standIns := flag.String("standins", "", "the stand-in healers' requests, comma separated, in the order a team takes them (default healscore.DefaultStandIns for the role)")
	copies := flag.Bool("copies", false, "fill the team with copies of the healer in place of the stand-ins")
	line := flag.String("line", healscore.LineDeaths, "deaths: deaths a fight against the role's fixed line (healscore.TankLineDeaths, RaidLineDeaths); fights: the old 2% / 5% of fights with a death")
	iterations := flag.Int("iters", 1000, "iterations a sim")
	duration := flag.Float64("dur", 0, "fight length in seconds (default the logs' median kill, else the encounter's duration; 170 for a profile)")
	carry := flag.Bool("carry", false, "also find the damage carried, and the death floor there")
	floorOnly := flag.Bool("floor", false, "print the death floor at -scale instead")
	logOne := flag.Bool("log", false, "print one iteration's log of the first build instead")
	stopCast := flag.Float64("stopcast", -1, "every healer cancels a heal that would overheal by more than this share (0 never); default each request's own stopCastOverheal, healscore.BenchStopCast (0.5) when it sets none")
	reaction := flag.Float64("reaction", 0.3, "the healers' average reaction time in seconds, spread ±25% between them (0 sees at once)")
	seed := flag.Int64("seed", healscore.DefaultSeed, "random seed, spaced a billion fights apart (tankscore.Seed) so two seeds share no fights")
	firstSeed := flag.Int64("first-seed", 0, "the first fight's raw random seed in place of -seed's spaced one, 0 for -seed's (fight i is the fight a one-fight run with first-seed + i sims; bench_races.py tops paired fights up with it)")
	labeled := flag.Bool("labeled", true, "give each kind of random roll its own stream (SimOptions.useLabeledRands), so two healers' fights stay alike past where they differ")
	scales := flag.String("scales", "", "with -vectors: the damage scales to sim each healer at, comma separated, in place of the table")
	vectors := flag.String("vectors", "", "append each healer's per-fight values at each of -scales to this file, one JSON line a scale: the failure (the role's deaths over the line), the deaths (1 a tank, 2 another, 3 both), HPS, useful HPS and mana left")
	cpuProfile := flag.String("cpuprofile", "", "write a CPU profile of the run to this file")
	safeCarry := flag.Bool("safe", true, "with -carry, the safe carry too: the damage at which 2% of fights have a death in the role (healscore.SafeShare), a lattice search from the carry's sims; shown, not scored")
	search := flag.String("search", "lattice", "the carry's search: bisect (from 1, doubling then 5 bisections, a secant 5% either side, a sim at the carry) or lattice (warm: from -carry-cache's carry, else a coarse search on a quarter of the fights, then scales 1.1^j to a 10% bracket)")
	cachePath := flag.String("carry-cache", "", "with -search lattice: a JSON file of the carries found before, read to start from and written back")
	flag.Parse()
	if *cpuProfile != "" {
		f, err := os.Create(*cpuProfile)
		if err != nil {
			fail(err)
		}
		if err := pprof.StartCPUProfile(f); err != nil {
			fail(err)
		}
		defer pprof.StopCPUProfile()
	}
	cache, found := readCache(*cachePath), map[string]float64{}
	if *cachePath != "" {
		defer writeCache(*cachePath, found)
	}
	sim.RegisterAll()

	o := healscore.Options{StopCast: *stopCast, Reaction: *reaction, Role: *roleName, Scale: *scale, Healers: *healers, Team: *teamName, Fillers: *fillers, Iterations: *iterations, Duration: *duration,
		Seed: *seed, FirstSeed: *firstSeed, Labeled: *labeled, AllValues: *vectors != "", Line: *line, Copies: *copies}
	if o.Role != "tank" && o.Role != "raid" && o.Role != "both" {
		fail(fmt.Errorf("-role is tank, raid or both"))
	}
	if o.Line != healscore.LineDeaths && o.Line != healscore.LineFights {
		fail(fmt.Errorf("-line is deaths or fights"))
	}
	if o.Team != healscore.TeamSplit && o.Team != healscore.TeamLogs {
		fail(fmt.Errorf("-team is split or logs"))
	}

	var fight healscore.Fight
	if *encounterPath != "" {
		var err error
		if fight, err = healscore.LoadFight(*encounterPath); err != nil {
			fail(err)
		}
	} else {
		p, ok := profiles[*profileName]
		if !ok {
			fail(fmt.Errorf("no profile %q (%s)", *profileName, strings.Join(profileNames(), ", ")))
		}
		fight = p.fight()
	}
	if o.Duration == 0 {
		o.Duration = fight.Duration(o.Role)
	}
	tank := healscore.FirstPlayer(read(*tankPath))
	filler := healscore.FirstPlayer(read(*fillerPath))
	var stand []*proto.Player
	standRole := o.Role
	if standRole == "both" {
		standRole = "raid"
	}
	standPaths := healscore.DefaultStandIns(standRole)
	if *standIns != "" {
		standPaths = strings.Split(*standIns, ",")
	}
	if !o.Copies {
		for _, p := range standPaths {
			stand = append(stand, healscore.FirstPlayer(read(strings.TrimSpace(p))))
		}
	}
	setup := &healscore.Bench{O: o, Fight: fight}

	cancel := fmt.Sprintf("each at its own StopCast (%.0f%% overheal unless its request sets one)", 100*healscore.BenchStopCast)
	if o.StopCast >= 0 {
		cancel = fmt.Sprintf("over %.0f%% overheal", 100*o.StopCast)
	}
	fmt.Printf("%s, role %s ×%.2f, %.0f s, %d iterations a sim. Healers react in %.2f s ± 25%% and cancel heals %s. %s\n%s\n\n",
		fight.Name, o.Role, o.Scale, o.Duration, o.Iterations, o.Reaction, cancel, team(setup, standPaths), fight.Description)
	header := []string{"Healer", "HPS", "EHPS", "Overheal", "EH per mana", "Mana left", "OOM at", "Tank DTPS", "Raid DTPS", "Tank died", "Other died", "Tank deaths", "Other deaths", "First death", "Tank scares", "Raid scares"}
	if *carry {
		header = append(header, "Carry", "Carry SE", "Death floor", "Capped", "Slope", "Scares at carry", "Safe carry", "Safe carry SE", "Mana at carry", "Active at carry")
	}
	var names []string
	var influence [][]float64
	fmt.Println("| " + strings.Join(header, " | ") + " |")
	fmt.Println("|" + strings.Repeat("---|", len(header)))

	for _, path := range flag.Args() {
		rsr := read(path)
		b := &healscore.Bench{O: o, Fight: fight, Tank: tank, Healer: healscore.FirstPlayer(rsr), Filler: filler, StandIns: stand, Buffs: rsr.Raid.Buffs, Debuffs: rsr.Raid.Debuffs}
		if *vectors != "" {
			for _, part := range strings.Split(*scales, ",") {
				k, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
				if err != nil {
					fail(fmt.Errorf("-scales: %w", err))
				}
				writeVectors(b, *vectors, path, k)
			}
			continue
		}
		if *logOne {
			req, err := b.Request(o.Scale, false)
			if err != nil {
				fail(err)
			}
			req.SimOptions.Iterations = 1
			req.SimOptions.Debug = true
			res := core.RunRaidSim(req)
			if res.Error != nil {
				fail(fmt.Errorf("%s: %s", path, res.Error.Message))
			}
			fmt.Println(res.Logs)
			return
		}
		if *floorOnly {
			f := run(b, o.Scale, true)
			fmt.Printf("%s: death floor at ×%.2f: %s tank, %s other\n", path, o.Scale, pct(f.TankDied), pct(f.OtherDied))
			continue
		}
		r := run(b, o.Scale, false)
		row := append([]string{strings.TrimSuffix(filepath.Base(path), ".json")}, cells(r)...)
		if *carry {
			var cr carryRun
			if *search == "lattice" {
				key := cacheKey(b, *encounterPath, path)
				cr = latticeCarry(b, cache[key], map[float64]healscore.Result{o.Scale: r})
				found[key] = cr.c.K
			} else {
				cr = bisectCarry(b, map[float64]healscore.Result{o.Scale: r})
			}
			c := cr.c
			// A carry the search never bracketed is only a bound: said on stderr, flagged in the table.
			capped := "-"
			if w := c.Warning(); w != "" {
				fmt.Fprintf(os.Stderr, "%s: %s\n", path, w)
				capped = map[bool]string{true: "saturated", false: "floored"}[c.Saturated]
			}
			inf := healscore.Influence(cr.atK, cr.slope)
			se := "-"
			if inf != nil {
				se = fmt.Sprintf("%.4f", healscore.PairedSE(inf, nil))
			}
			elasticity := "-"
			if !math.IsNaN(cr.elasticity) {
				elasticity = fmt.Sprintf("%.2f", cr.elasticity)
			}
			floor := run(b, c.K, true)
			safe, safeSe := "-", "-"
			if *safeCarry {
				sc, sse := findSafeCarry(b, cr.results)
				safe = fmt.Sprintf("%.3f", sc.K)
				if sc.Saturated {
					safe = ">=" + safe
				} else if sc.Floored {
					safe = "<=" + safe
				}
				if !math.IsNaN(sse) {
					safeSe = fmt.Sprintf("%.4f", sse)
				}
			}
			manaAt := "-"
			if mana, err := b.HealerMana(); err == nil && mana > 0 {
				manaAt = pct(cr.manaEnd / mana)
			}
			row = append(row, fmt.Sprintf("%.3f", c.K), se, fmt.Sprintf("%s tank, %s other", pct(floor.TankDied), pct(floor.OtherDied)), capped,
				elasticity, fmt.Sprintf("%.2f", cr.scares), safe, safeSe, manaAt, pct(cr.active))
			names = append(names, row[0])
			influence = append(influence, inf)
		}
		fmt.Println("| " + strings.Join(row, " | ") + " |")
	}
	if len(names) > 1 {
		// The paired error of each two healers' carry gap: the same fights, so the luck they share drops out.
		fmt.Print("\nPaired SE of the carry gap (row less column), on the same fights:\n\n")
		fmt.Println("| Healer | " + strings.Join(names, " | ") + " |")
		fmt.Println("|" + strings.Repeat("---|", len(names)+1))
		for i, a := range names {
			cells := []string{a}
			for j := range names {
				v := "-"
				if i != j && influence[i] != nil && influence[j] != nil {
					v = fmt.Sprintf("%.4f", healscore.PairedSE(influence[i], influence[j]))
				}
				cells = append(cells, v)
			}
			fmt.Println("| " + strings.Join(cells, " | ") + " |")
		}
	}
}

// team says who the bench's raid holds and what a failure of 1 is, on the header line.
func team(b *healscore.Bench, standPaths []string) string {
	h, f, t := b.Healers(), b.Fillers(), b.Tanks()
	var who []string
	if b.O.Copies {
		who = append(who, fmt.Sprintf("%d copies of the healer", h))
	} else {
		var names []string
		for i := 0; i < h-1; i++ {
			names = append(names, strings.TrimSuffix(filepath.Base(standPaths[i%len(standPaths)]), ".json"))
		}
		if len(names) == 0 {
			who = append(who, "the healer alone")
		} else {
			who = append(who, fmt.Sprintf("%d healers (the healer and %s)", h, strings.Join(names, ", ")))
		}
	}
	who = append(who, fmt.Sprintf("%d tanks", t), fmt.Sprintf("%d idle fillers", f))
	line := ""
	switch {
	case b.O.Line == healscore.LineFights && b.O.Role == "raid":
		line = "a death in 5% of fights"
	case b.O.Line == healscore.LineFights:
		line = "a tank death in 2% of fights"
	case b.O.Role == "tank":
		line = fmt.Sprintf("%.3f tank deaths a fight", b.Line())
	case b.O.Role == "raid":
		line = fmt.Sprintf("%.3f deaths a fight", b.Line())
	default:
		line = fmt.Sprintf("%.3f deaths a fight, tanks included", b.Line())
	}
	return fmt.Sprintf("Team: %s. Line: %s.", strings.Join(who, ", "), line)
}

// writeVectors appends a healer's per-fight values at a scale of the damage, in seed order, as one
// JSON line: what tools/dps_report/tankheal.py pairs fight by fight between races and racials.
func writeVectors(b *healscore.Bench, file, path string, scale float64) {
	req, err := b.Request(scale, false)
	if err != nil {
		fail(err)
	}
	res := core.RunRaidSimConcurrent(req)
	if res.Error != nil {
		fail(fmt.Errorf("%s", res.Error.Message))
	}
	hf := res.RaidMetrics.HealingFight
	if hf == nil || len(hf.FightDeaths) != b.O.Iterations {
		fail(fmt.Errorf("%s: no per-fight deaths", path))
	}
	failures := b.FightFailures(hf)
	hps := make([]float64, b.O.Iterations)
	ehps := make([]float64, b.O.Iterations)
	manaEnd := make([]float64, b.O.Iterations)
	for pi, party := range res.RaidMetrics.Parties {
		for si, m := range party.Players {
			if b.Slots[pi][si] != healscore.RoleHealer {
				continue
			}
			for i := range hps {
				hps[i] += m.Hps.AllValues[i]
				ehps[i] += m.Ehps.AllValues[i]
				manaEnd[i] += m.ManaEnd.AllValues[i]
			}
		}
	}
	line, err := json.Marshal(map[string]any{"build": strings.TrimSuffix(filepath.Base(path), ".json"), "scale": scale,
		"failure": failures, "deaths": hf.FightDeaths, "tankDeaths": hf.FightTankDeaths, "otherDeaths": hf.FightOtherDeaths,
		"hps": hps, "ehps": ehps, "manaEnd": manaEnd})
	if err != nil {
		fail(err)
	}
	f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		fail(err)
	}
	defer f.Close()
	if _, err := f.Write(append(line, '\n')); err != nil {
		fail(err)
	}
}

// run sims the bench, or fails.
// carryRun is a preset's carry and what the table reads at it: each fight's failure at the carry
// (for Influence), the slope the error is read at, the elasticity (the Slope column) and the scares a
// fight of the role's side at the carry.
type carryRun struct {
	c                         healscore.Carry
	atK                       []float64
	slope, elasticity, scares float64
	// manaEnd and active are the healer's mana left and active share at the carry.
	manaEnd, active float64
	// results is every sim the search ran at the bench's full fights, by scale: where the safe carry's
	// search starts.
	results map[float64]healscore.Result
}

func roleScares(role string, r healscore.Result) float64 {
	if role == "tank" {
		return r.TankScares
	}
	return r.RaidScares
}

// bisectCarry is the search from 1 (healscore.CarrySearch), its slope from a secant 5% either side of
// the carry on the same fights (the search's last bracket is too narrow to read it from), and a sim at
// the carry for the fights' failures and scares. results holds sims already run (the table's row at
// -scale), which the search reuses.
func bisectCarry(b *healscore.Bench, results map[float64]healscore.Result) carryRun {
	fail1 := func(k float64) (float64, error) {
		r, ok := results[k]
		if !ok {
			r = run(b, k, false)
			results[k] = r
		}
		return b.Failure(r), nil
	}
	c, err := healscore.CarrySearch(fail1)
	if err != nil {
		fail(err)
	}
	cr := carryRun{c: c, slope: c.Slope(), elasticity: math.NaN(), results: results}
	if !c.Capped() {
		sec, err := healscore.SecantAround(c.K, fail1)
		if err != nil {
			fail(err)
		}
		if sec.Slope() > 0 {
			cr.slope = sec.Slope()
		}
		cr.elasticity = sec.Elasticity()
	}
	atK := run(b, c.K, false)
	results[c.K] = atK
	cr.atK, cr.scares = atK.Failures, roleScares(b.O.Role, atK)
	cr.manaEnd, cr.active = atK.ManaEnd, atK.Active
	return cr
}

// latticeCarry is the warm search (healscore.LatticeSearch) from k0, the carry a run before found
// for this preset, boss and bench (-carry-cache); without one, from a coarse search on a quarter of
// the fights (a prefix of them: labeled streams). The bracket it ends on is 10% wide, so its two sims
// are the secant: the slope, the elasticity, and each fight's failure and the scares at the carry
// are read between them, with no sim at the carry. results holds sims already run, which it reuses.
func latticeCarry(b *healscore.Bench, k0 float64, results map[float64]healscore.Result) carryRun {
	if !(k0 > 0) {
		coarse := *b
		coarse.O.Iterations = max(b.O.Iterations/4, 50)
		c0, err := healscore.CarrySearch(func(k float64) (float64, error) { return coarse.Failure(run(&coarse, k, false)), nil })
		if err != nil {
			fail(err)
		}
		k0 = c0.K
	}
	c, err := healscore.LatticeSearch(k0, func(k float64) (float64, error) {
		r, ok := results[k]
		if !ok {
			r = run(b, k, false)
			results[k] = r
		}
		return b.Failure(r), nil
	})
	if err != nil {
		fail(err)
	}
	lo, hi := results[c.Lo], results[c.Hi]
	cr := carryRun{c: c, slope: c.Slope(), elasticity: c.Elasticity(), atK: healscore.AtCarry(c, lo.Failures, hi.Failures), results: results}
	u := (c.K - c.Lo) / (c.Hi - c.Lo)
	at := func(f func(healscore.Result) float64) float64 { return f(lo) + (f(hi)-f(lo))*u }
	cr.scares = at(func(r healscore.Result) float64 { return roleScares(b.O.Role, r) })
	cr.manaEnd = at(func(r healscore.Result) float64 { return r.ManaEnd })
	cr.active = at(func(r healscore.Result) float64 { return r.Active })
	return cr
}

// findSafeCarry is the safe carry (healscore.SafeShare): the lattice search (healscore.LatticeSearch)
// on the share of fights with a death in the role, started where the carry's own sims (seen) put it,
// reusing any of them on the lattice. Its error is the carry's, from the fights' deaths at the
// bracket's two scales; NaN when the bracket has no slope.
func findSafeCarry(b *healscore.Bench, seen map[float64]healscore.Result) (healscore.Carry, float64) {
	k0 := safeStart(seen)
	results := map[float64]healscore.Result{}
	c, err := healscore.LatticeSearch(k0, func(k float64) (float64, error) {
		r, ok := seen[k]
		if !ok {
			r = run(b, k, false)
		}
		results[k] = r
		return healscore.SafeFailure(r), nil
	})
	if err != nil {
		fail(err)
	}
	at := healscore.AtCarry(c, results[c.Lo].Died, results[c.Hi].Died)
	for i := range at {
		at[i] /= healscore.SafeShare // in SafeFailure's units, as the slope
	}
	inf := healscore.Influence(at, c.Slope())
	if c.Capped() || inf == nil {
		return c, math.NaN()
	}
	return c, healscore.PairedSE(inf, nil)
}

// safeStart is where the safe carry's search starts: between the highest scale simmed with deaths in
// under SafeShare of the fights and the next one simmed with more, else extrapolated past the end the
// sims reached on the power law through the two scales nearest it (at most halving or doubling it).
func safeStart(seen map[float64]healscore.Result) float64 {
	var scales []float64
	for k := range seen {
		scales = append(scales, k)
	}
	sort.Float64s(scales)
	if len(scales) == 0 {
		return 1
	}
	lo := -1
	for i, k := range scales {
		if healscore.SafeFailure(seen[k]) < 1 {
			lo = i
		}
	}
	f := func(i int) float64 { return healscore.SafeFailure(seen[scales[i]]) }
	extrapolate := func(i, j int, limit float64) float64 {
		k := scales[i]
		if fi, fj := f(i), f(j); fi > 0 && fj > 0 && fi != fj {
			k = scales[i] * math.Pow(scales[j]/scales[i], math.Log(1/fi)/math.Log(fj/fi))
		}
		return min(max(k, scales[i]/2), scales[i]*2, max(limit, scales[i]/2))
	}
	switch {
	case lo < 0 && len(scales) > 1:
		return extrapolate(0, 1, scales[0])
	case lo < 0:
		return scales[0] / 1.5
	case lo == len(scales)-1 && lo > 0:
		return extrapolate(lo, lo-1, 2*scales[lo])
	case lo == len(scales)-1:
		return scales[lo]
	}
	hi := scales[lo+1]
	return healscore.InterpolateLog(scales[lo], hi, healscore.SafeFailure(seen[scales[lo]]), healscore.SafeFailure(seen[hi])).K
}

// readCache is -carry-cache's carries, none when the file is missing or unreadable (a start is only a
// guess: the search finds the carry from anywhere).
func readCache(path string) map[string]float64 {
	cache := map[string]float64{}
	if path != "" {
		if data, err := os.ReadFile(path); err == nil {
			if err := json.Unmarshal(data, &cache); err != nil {
				fmt.Fprintf(os.Stderr, "-carry-cache %s: %v; starting cold\n", path, err)
				cache = map[string]float64{}
			}
		}
	}
	return cache
}

// writeCache merges the carries this run found into -carry-cache as it is now (other runs may have
// written it meanwhile) and replaces it in one rename, so runs at once don't leave it half written.
func writeCache(path string, found map[string]float64) {
	if len(found) == 0 {
		return
	}
	cache := readCache(path)
	for k, v := range found {
		cache[k] = v
	}
	data, _ := json.MarshalIndent(cache, "", "  ")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		fail(err)
	}
	tmp := fmt.Sprintf("%s.%d.tmp", path, os.Getpid())
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		fail(err)
	}
	if err := os.Rename(tmp, path); err != nil {
		fail(err)
	}
}

// cacheKey is a carry's key in -carry-cache: the bench (role, line, the team's healers and fillers as
// built, iterations), the boss and the request. The team is the one built, so the carries of a
// bench with other teams (the logs' whole count before 2026-12-21) don't start this one's search.
func cacheKey(b *healscore.Bench, encounter, request string) string {
	o := b.O
	return fmt.Sprintf("%s|%s|team %d|%d|%d|%s|%s", o.Role, o.Line, b.Healers(), b.Fillers(), o.Iterations, filepath.Base(encounter), filepath.Base(request))
}

func run(b *healscore.Bench, scale float64, floor bool) healscore.Result {
	r, err := b.Run(scale, floor)
	if err != nil {
		fail(err)
	}
	return r
}

func pct(x float64) string { return fmt.Sprintf("%.1f%%", 100*x) }

func cells(r healscore.Result) []string {
	overheal, perMana := 0.0, 0.0
	if r.Healing > 0 {
		overheal = r.Overheal / r.Healing
	}
	if r.ManaSpent > 0 {
		perMana = r.Ehps * r.Duration / r.ManaSpent
	}
	oom := fmt.Sprintf("%.0f s", r.Tto)
	if r.Tto > r.Duration {
		oom = fmt.Sprintf("(%.0f s)", r.Tto)
	}
	first := "-"
	if r.AnyDied > 0 {
		first = fmt.Sprintf("%.0f s", r.FirstDeath)
	}
	return []string{
		fmt.Sprintf("%.0f", r.Hps),
		fmt.Sprintf("%.0f", r.Ehps),
		pct(overheal),
		fmt.Sprintf("%.2f", perMana),
		fmt.Sprintf("%.0f", r.ManaEnd),
		oom,
		fmt.Sprintf("%.0f", r.TankDtps),
		fmt.Sprintf("%.0f", r.RaidDtps),
		pct(r.TankDied),
		pct(r.OtherDied),
		fmt.Sprintf("%.3f", r.TankDeaths),
		fmt.Sprintf("%.3f", r.OtherDeaths),
		first,
		fmt.Sprintf("%.2f", r.TankScares),
		fmt.Sprintf("%.2f", r.RaidScares),
	}
}

// profile is a made-up fight to test the engine with, before the bosses have raid damage.
type profile struct {
	description string
	tanks       int
	bossSwing   float64 // the boss's smallest white hit before armor, every 2 s
	tankSwap    float64 // seconds between tank swaps, 0 for none
	events      []*proto.RaidDamageEvent
}

func (p profile) fight() healscore.Fight {
	return healscore.Fight{
		Name:        "A made-up profile",
		Description: p.description,
		Tanks:       p.tanks,
		Encounter: &proto.Encounter{
			// The DPS fight's length (2:50, 2026-12-21); the bosses keep their logs' kills.
			Duration:         170,
			NaturalFlaskZone: true,
			Targets: []*proto.Target{{
				Name: "Level 60", Level: 63, MinBaseDamage: p.bossSwing, SwingSpeed: 2, DamageSpread: 0.3333,
				ParryHaste: true, TankSwapSeconds: p.tankSwap,
				Stats: func() []float64 { s := make([]float64, 44); s[17], s[26] = 805, 3731; return s }(),
			}},
			RaidDamage: p.events,
		},
	}
}

var profiles = map[string]profile{
	"tank": {
		description: "the boss's melee on one tank, nothing on the raid",
		tanks:       1,
		bossSwing:   3000,
	},
	"raid": {
		description: "the boss's melee on one tank; a Fire pulse on everyone every 8 ± 2 s; a Shadow bolt on 3 random players other than the tanks every 6 s on average",
		tanks:       1,
		bossSwing:   3000,
		events: []*proto.RaidDamageEvent{
			{School: proto.SpellSchool_SpellSchoolFire, MinDamage: 500, MaxDamage: 700, EverySeconds: 8, SpreadSeconds: 2, FirstAt: 5},
			{School: proto.SpellSchool_SpellSchoolShadow, MinDamage: 1200, MaxDamage: 1600, Who: proto.RaidDamageEvent_NotTanks, Count: 3, EverySeconds: 6, RandomTiming: true, FirstAt: 3},
		},
	},
	"swap": {
		description: "two tanks trading the boss every 20 s; a Physical bleed on the boss's target ticking 400 every 2 s for 10 s, every 10 s (refreshed, not stacked)",
		tanks:       2,
		bossSwing:   3000,
		tankSwap:    20,
		events: []*proto.RaidDamageEvent{
			{School: proto.SpellSchool_SpellSchoolPhysical, MinDamage: 400, MaxDamage: 400, Who: proto.RaidDamageEvent_BossTarget, EverySeconds: 10, FirstAt: 2, Ticks: 5, TickSeconds: 2},
		},
	},
}

func profileNames() []string {
	return []string{"tank", "raid", "swap"}
}

func read(path string) *proto.RaidSimRequest {
	rsr, err := healscore.ReadRequest(path)
	if err != nil {
		fail(err)
	}
	return rsr
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
