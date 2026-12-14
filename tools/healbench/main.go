// Command healbench sims healers healing a raid that takes damage, and scores them the way
// docs/healing_sim.md settles it: the damage they carry, in a role.
//
//	go run -tags=with_db ./tools/healbench -role tank -carry tools/healbench/req/shaman_restoration.json
//	go run -tags=with_db ./tools/healbench -encounter tools/encounters/kathris.json -role tank -carry ...
//
// Each request is a RaidSimRequest with the healer as the first player. The bench (tools/healscore)
// scores it as one healer of a mixed team: the tanks from -tank (the tank bench's requests), the
// healer, stand-in healers (-standins, by default one of each healing class's preset for the role)
// up to -healers (by default the logs' healer count for the role), and -fillers idle copies of the
// first player of -filler up to the logs' raid. It turns on the healing fight
// (Encounter.track_health), so every player loses health and can die, and nobody has the stand-in
// healing model. -copies fills the team with copies of the healer instead (the bench before
// 2026-12-13).
//
// The damage is a made-up -profile or a boss from tools/encounters (-encounter), judged at the
// logs' median kill (raidHealing.fightSeconds) in every role, the tanks trading the boss at the
// logs' stints. -role picks what the healers face and what fails:
//
//   - tank: the boss's melee and its abilities on the tanks, nothing on the raid; the healers are
//     assigned both tanks; the failure is the tanks' deaths a fight.
//   - raid: only the damage on the raid (no boss melee, no tanks); the failure is the others'
//     deaths a fight.
//   - both: everything; the failure is everyone's deaths a fight.
//
// The line (-line deaths, the default) is the logs' deaths a kill scaled to the bench's raid, so a
// carry of 1 loses as many players as the logs' raids did; -line fights is the old one (2% of fights
// with a tank death, 5% with any).
//
// With -carry the bench finds the damage carried: the scale of all the damage at which the failure
// reaches 1, by bisection on paired seeds and interpolation between the two closest scales, and its
// standard error from the fights at the carry (healscore.Influence) at the slope of a secant 5%
// either side of it (healscore.SecantAround), whose elasticity is the Slope column: d ln(deaths) /
// d ln(scale) at the carry. Scares at carry is the scares a fight there, a diagnostic. Below the table it prints the
// paired error of each two healers' carry gap: every healer fights the same fights (-labeled). It
// reports the death floor next to the carry: the deaths at that scale when every player is topped
// off every 1.5 s or so, which no healer can stop (a one-shot, a burst between two heals).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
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
	healers := flag.Int("healers", 0, "the team's healers, the healer scored among them (default the logs' healers for the role: healing.healers for tank, raidHealing.healers otherwise)")
	fillers := flag.Int("fillers", -1, "copies of the filler (default the logs' raid less its tanks and the healers)")
	standIns := flag.String("standins", "", "the stand-in healers' requests, comma separated, in the order a team takes them (default healscore.DefaultStandIns for the role)")
	copies := flag.Bool("copies", false, "fill the team with copies of the healer in place of the stand-ins")
	line := flag.String("line", healscore.LineDeaths, "deaths: the logs' deaths a kill a fight; fights: the old 2% / 5% of fights with a death")
	iterations := flag.Int("iters", 1000, "iterations a sim")
	duration := flag.Float64("dur", 0, "fight length in seconds (default the logs' median kill, else the encounter's duration; 180 for a profile)")
	carry := flag.Bool("carry", false, "also find the damage carried, and the death floor there")
	floorOnly := flag.Bool("floor", false, "print the death floor at -scale instead")
	logOne := flag.Bool("log", false, "print one iteration's log of the first build instead")
	stopCast := flag.Float64("stopcast", 0.5, "healers cancel a heal that would overheal by more than this share (0 never)")
	reaction := flag.Float64("reaction", 0.3, "the healers' average reaction time in seconds, spread ±25% between them (0 sees at once)")
	seed := flag.Int64("seed", healscore.DefaultSeed, "random seed, spaced a billion fights apart (tankscore.Seed) so two seeds share no fights")
	firstSeed := flag.Int64("first-seed", 0, "the first fight's raw random seed in place of -seed's spaced one, 0 for -seed's (fight i is the fight a one-fight run with first-seed + i sims; bench_races.py tops paired fights up with it)")
	labeled := flag.Bool("labeled", true, "give each kind of random roll its own stream (SimOptions.useLabeledRands), so two healers' fights stay alike past where they differ")
	scales := flag.String("scales", "", "with -vectors: the damage scales to sim each healer at, comma separated, in place of the table")
	vectors := flag.String("vectors", "", "append each healer's per-fight values at each of -scales to this file, one JSON line a scale: the failure (the role's deaths over the line), the deaths (1 a tank, 2 another, 3 both), HPS, useful HPS and mana left")
	flag.Parse()
	sim.RegisterAll()

	o := healscore.Options{StopCast: *stopCast, Reaction: *reaction, Role: *roleName, Scale: *scale, Healers: *healers, Fillers: *fillers, Iterations: *iterations, Duration: *duration,
		Seed: *seed, FirstSeed: *firstSeed, Labeled: *labeled, AllValues: *vectors != "", Line: *line, Copies: *copies}
	if o.Role != "tank" && o.Role != "raid" && o.Role != "both" {
		fail(fmt.Errorf("-role is tank, raid or both"))
	}
	if o.Line != healscore.LineDeaths && o.Line != healscore.LineFights {
		fail(fmt.Errorf("-line is deaths or fights"))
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

	fmt.Printf("%s, role %s ×%.2f, %.0f s, %d iterations a sim. Healers react in %.2f s ± 25%% and cancel heals over %.0f%% overheal. %s\n%s\n\n",
		fight.Name, o.Role, o.Scale, o.Duration, o.Iterations, o.Reaction, 100*o.StopCast, team(setup, standPaths), fight.Description)
	header := []string{"Healer", "HPS", "EHPS", "Overheal", "EH per mana", "Mana left", "OOM at", "Tank DTPS", "Raid DTPS", "Tank died", "Other died", "Tank deaths", "Other deaths", "First death", "Tank scares", "Raid scares"}
	if *carry {
		header = append(header, "Carry", "Carry SE", "Death floor", "Capped", "Slope", "Scares at carry")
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
			c, err := b.Carry()
			if err != nil {
				fail(err)
			}
			// A carry the search never bracketed is only a bound: said on stderr, flagged in the table.
			capped := "-"
			if w := c.Warning(); w != "" {
				fmt.Fprintf(os.Stderr, "%s: %s\n", path, w)
				capped = map[bool]string{true: "saturated", false: "floored"}[c.Saturated]
			}
			// The slope at the carry, from a secant 5% either side of it on the same fights (the search's
			// last bracket is too narrow to read it from): the carry's error, and its elasticity, a column.
			slope, elasticity := c.Slope(), "-"
			if !c.Capped() {
				sec, err := healscore.SecantAround(c.K, func(k float64) (float64, error) { return b.Failure(run(b, k, false)), nil })
				if err != nil {
					fail(err)
				}
				if sec.Slope() > 0 {
					slope = sec.Slope()
				}
				if e := sec.Elasticity(); !math.IsNaN(e) {
					elasticity = fmt.Sprintf("%.2f", e)
				}
			}
			// The fights at the carry: each one's pull on it, for its error and the paired gaps below.
			atK := run(b, c.K, false)
			inf := healscore.Influence(atK.Failures, slope)
			se := "-"
			if inf != nil {
				se = fmt.Sprintf("%.4f", healscore.PairedSE(inf, nil))
			}
			// The scares a fight at the carry (a player under 20% health who lives), of the side the role
			// scores: how often the healers catch a spike. A diagnostic; it doesn't count in the carry.
			scares := atK.RaidScares
			if o.Role == "tank" {
				scares = atK.TankScares
			}
			floor := run(b, c.K, true)
			row = append(row, fmt.Sprintf("%.3f", c.K), se, fmt.Sprintf("%s tank, %s other", pct(floor.TankDied), pct(floor.OtherDied)), capped,
				elasticity, fmt.Sprintf("%.2f", scares))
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
			Duration:         180,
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
