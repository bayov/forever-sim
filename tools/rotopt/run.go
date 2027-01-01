package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"regexp"
	"strings"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/tools/tankscore"
	"google.golang.org/protobuf/encoding/protojson"
	goproto "google.golang.org/protobuf/proto"
)

// The sim setup everything is measured against: the player, buffs and encounter from
// either a RaidSimRequest or the IndividualSimSettings JSON the UI exports. The rotation
// and fight length are replaced per run.
type setup struct {
	request *proto.RaidSimRequest
	// talents replaces the player's talent string when set. The talent search moves it.
	talents string

	// hit puts each talent string on its hit-trade gear step (-hit-steps, hitsteps.go);
	// hitStep, when set, forces one step.
	hit     *hitSteps
	hitStep *int
}

func loadSetup(path string) (*setup, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(data, &probe); err != nil {
		return nil, err
	}

	request := &proto.RaidSimRequest{}
	if _, isRequest := probe["raid"]; isRequest {
		if err := protojson.Unmarshal(data, request); err != nil {
			return nil, err
		}
		return &setup{request: request}, nil
	}

	settings := &proto.IndividualSimSettings{}
	if err := protojson.Unmarshal(data, settings); err != nil {
		return nil, err
	}
	request.Raid = core.SinglePlayerRaidProto(settings.Player, settings.PartyBuffs, settings.RaidBuffs, settings.Debuffs)
	request.Raid.Tanks = settings.Tanks
	request.Encounter = settings.Encounter
	request.SimOptions = &proto.SimOptions{}
	if settings.Settings != nil {
		request.SimOptions.Ruleset = settings.Settings.Ruleset
	}
	return &setup{request: request}, nil
}

// Replace the encounter with n copies of its first target, so an AoE rotation is scored
// on a pack of the same mob. Every copy attacks the tank like the original does.
func (s *setup) setTargets(n int) {
	setTargetCount(s.request.Encounter, n)
}

// setTargetCount makes the encounter's targets n copies of its first target.
func setTargetCount(encounter *proto.Encounter, n int) {
	first := encounter.Targets[0]
	encounter.Targets = nil
	for i := 0; i < n; i++ {
		encounter.Targets = append(encounter.Targets, goproto.Clone(first).(*proto.Target))
	}
}

func (s *setup) player() *proto.Player {
	return s.request.Raid.Parties[0].Players[0]
}

// A copy of the request with the talent override applied, for one run to fill in.
func (s *setup) clone() *proto.RaidSimRequest {
	request := goproto.Clone(s.request).(*proto.RaidSimRequest)
	if s.talents != "" {
		request.Raid.Parties[0].Players[0].TalentsString = s.talents
	}
	s.wearHitStep(request)
	return request
}

type result struct {
	dps    float64
	stderr float64

	// Mana left when the fight ends, and its standard error. Zero for a class without
	// mana.
	mana       float64
	manaStderr float64

	// Seconds until the first cast that failed for lack of mana, averaged over the
	// iterations. When an iteration never runs dry, the sim extends it at that
	// iteration's net mana spend (capped at an hour).
	tto float64

	// With -use-dur, the use value of each use the score counts (use_values.go), and their sum,
	// which dps includes.
	uses   map[int32]float64
	useSum float64
	// useErrs is each use value's paired standard error.
	useErrs map[int32]float64

	// Health and armor without buffs or consumes, as the character sheet shows them.
	// Only the gear search fills them in, when it is asked to.
	health, armor float64

	// A leveling session's results (leveling.go), where dps above is the score.
	leveling *proto.LevelingMetrics

	// With -tank, the tank score, whose value is dps above, and each run's per-iteration numbers
	// with the objective that scored it (one a fight length or encounter), which pair two results
	// iteration by iteration (gainNoise).
	tank      *tankscore.Score
	tankParts []tankPart

	// With -heal-roles, each slot's share of the score (heal.go), which pairs two results fight by
	// fight (gainNoise).
	healParts []healPart

	// Each iteration's DPS, in the order of the run's seeds, when the searcher asks for them
	// (saveValues). Two results of one fight length pair iteration by iteration (gainNoise).
	values []float64
}

type tankPart struct {
	raw *proto.TankScore
	obj *tankscore.Objective
	dps []float64 // each iteration's own DPS, when the objective counts it
}

// gainNoise is the standard error of b's score less a's, which a search's gain is tested against. Two
// runs share their seed, so for a tank score it's the paired error (tankscore.PairedDiff), far
// below the two errors added up where one ability makes the bad fights. Otherwise, and for a tank
// score over several fight lengths, it's the two errors added up.
//
// Over several encounters (or fight lengths) the score is their mean, so the paired error is the
// root of the summed paired variances over their count: each boss runs its own iterations
// (tankscore.BossSeed), so the bosses' paired errors are independent.
func gainNoise(a, b result) float64 {
	if noise, ok := healGainNoise(a, b); ok {
		return noise
	}
	if n := len(a.tankParts); n > 0 && n == len(b.tankParts) {
		variance := 0.0
		ok := true
		for i := range a.tankParts {
			pa, pb := a.tankParts[i], b.tankParts[i]
			if pa.raw == nil || pb.raw == nil || pa.obj == nil {
				ok = false
				break
			}
			_, se, paired := pa.obj.PairedDiff(pa.raw, pb.raw, pa.dps, pb.dps)
			if !paired {
				ok = false
				break
			}
			variance += se * se
		}
		if ok {
			return math.Sqrt(variance) / float64(n)
		}
	}
	// With each iteration's DPS (saveValues), the error of the mean of the differences. The
	// runs share their seed, so for a small change (a few points of Agility) that is far below
	// the two errors added up. A change that moves every roll after it (2% crit) pairs less well,
	// and its paired error comes out close to the two added up.
	if n := len(a.values); n > 1 && n == len(b.values) {
		var sum, sumSq float64
		for i := range n {
			d := b.values[i] - a.values[i]
			sum += d
			sumSq += d * d
		}
		mean := sum / float64(n)
		return math.Sqrt(max(sumSq/float64(n)-mean*mean, 0) / float64(n))
	}
	return math.Hypot(a.stderr, b.stderr)
}

// tankSlot is one encounter of a tank search over several (-tank-encounter a.json,b.json): its
// fight, the healing its raid puts on the tank, and the objective scored with that healing.
type tankSlot struct {
	enc     *tankscore.Encounter
	healing tankscore.Healing
	obj     *tankscore.Objective
}

// tankSlots are the encounters of a tank search over several, nil otherwise. Their index takes
// the place of a fight length in the search (each runs at its encounter's own length).
var tankSlots []tankSlot

// useTankSlots is whether -tank-encounter's files run as tankSlots, each at its own fight: always
// but for one file with -durs given. A single swap boss must, or its whole kill's length
// (tankscore.SwapFight) would be overwritten by the file's stint and its wide variation drawn
// around that (Gharalis ran from -20 to 70 s).
func useTankSlots(paths []string, dursSet bool) bool {
	return len(paths) > 1 || (len(paths) == 1 && paths[0] != "" && !dursSet)
}

// objectiveFor is the tank objective of a run at this fight length, or of this encounter.
func objectiveFor(duration float64) *tankscore.Objective {
	if tankSlots != nil {
		return tankSlots[int(duration)].obj
	}
	return tankObjective
}

// tankObjective scores the player as a tank (-tank), nil for DPS.
var tankObjective *tankscore.Objective

// tankBoss is the name of the one -tank-encounter run at -durs's fight lengths, which picks the
// runs' seed (tankscore.BossSeed); "" otherwise.
var tankBoss string

func (r result) String() string {
	if r.leveling != nil {
		return levelingString(r)
	}
	out := fmt.Sprintf("%.1f(%.1f)", r.dps, r.stderr)
	if t := r.tank; t != nil {
		needed := "none works"
		if t.Needed >= 0 {
			needed = fmt.Sprintf("%.0f(%.0f)", t.Needed, t.NeededErr)
		}
		out += fmt.Sprintf(" SafeDPS %.0f(%.0f) healing needed %s death floor %.1f%%", t.SafeDps, t.SafeDpsErr, needed, 100*t.DeathFloor)
	}
	if r.mana != 0 {
		out += fmt.Sprintf(" mana %.0f(%.0f) tto %.0fs", r.mana, r.manaStderr, r.tto)
	}
	if r.health != 0 {
		out += fmt.Sprintf(" health %.0f armor %.0f", r.health, r.armor)
	}
	return out
}

// One sim run. The random seed is fixed so two rotations see the same crit rolls and
// the difference between them is far less noisy than either number alone.
func (s *setup) run(rot *proto.APLRotation, duration float64, iterations int32) (result, error) {
	return simulateAt(s.runRequest(rot, duration, iterations), duration)
}

// simulateAt runs a request runRequest made for this fight length (or slot index).
func simulateAt(request *proto.RaidSimRequest, duration float64) (result, error) {
	if healSlots != nil {
		return simulateHeal(request, healSlots[int(duration)])
	}
	return simulate(request, objectiveFor(duration))
}

// The request for one sim run.
func (s *setup) runRequest(rot *proto.APLRotation, duration float64, iterations int32) *proto.RaidSimRequest {
	request := s.clone()
	if healSlots != nil {
		// The healer in its slot's raid and fight at damage scale 1 (heal.go). The first request
		// is the starting set's, which measures every slot's reference carry.
		setRotation(request, rot)
		healRefOnce.Do(func() { healReference(request) })
		return healSlots[int(duration)].healRequest(request, iterations)
	}
	boss := tankBoss // the -tank-encounter of a run at -durs's lengths
	if tankSlots != nil {
		// The encounter's own fight and healing on a clone of the setup, so a gear or talent
		// search's changes to the setup reach every encounter.
		slot := tankSlots[int(duration)]
		boss = slot.enc.Name
		tankscore.UseEncounter(request, slot.enc)
		tankscore.MakeTank(request, slot.enc.HealingModel(slot.healing), &proto.TankScoring{})
	} else {
		request.Encounter.Duration = duration
	}
	setRotation(request, rot)
	request.SimOptions.Iterations = iterations
	request.SimOptions.RandomSeed = simSeed
	if tankSlots != nil || tankObjective != nil {
		// A tank run's seed is spaced apart so different -seed values run disjoint iterations
		// (tankscore.Seed), and each boss runs its own (tankscore.BossSeed), so the encounters'
		// scores are independent. DPS runs keep the plain seed, so their numbers don't move.
		request.SimOptions.RandomSeed = tankscore.BossSeed(simSeed, boss)
	}
	return request
}

func simulate(request *proto.RaidSimRequest, objective *tankscore.Objective) (result, error) {
	iterations := request.SimOptions.Iterations
	res := core.RunRaidSimConcurrent(request)
	if res.Error != nil {
		return result{}, fmt.Errorf("%s", res.Error.Message)
	}
	if m := res.EncounterMetrics.GetLeveling(); m != nil {
		return levelingResult(m, iterations), nil
	}
	player := res.RaidMetrics.Parties[0].Players[0]
	n := math.Sqrt(float64(iterations))
	if objective != nil {
		// The tank objective takes DPS's place, so every search maximizes it.
		score := objective.Score(player, iterations)
		return result{dps: score.Value, stderr: score.StdErr, tank: &score,
			tankParts: []tankPart{{raw: player.TankScore, obj: objective, dps: player.Dps.GetAllValues()}},
			mana:      player.ManaEnd.GetAvg(), manaStderr: player.ManaEnd.GetStdev() / n, tto: player.Tto.GetAvg()}, nil
	}
	return result{
		dps: player.Dps.Avg, stderr: player.Dps.Stdev / n,
		mana: player.ManaEnd.GetAvg(), manaStderr: player.ManaEnd.GetStdev() / n,
		tto:    player.Tto.GetAvg(),
		values: player.Dps.AllValues,
	}, nil
}

// The damage of every spell and attack over a run, per iteration, summed over the
// targets. For seeing where the damage of a rotation comes from.
func (s *setup) breakdown(rot *proto.APLRotation, duration float64, iterations int32) (string, error) {
	request := s.clone()
	setRotation(request, rot)
	request.Encounter.Duration = duration
	request.SimOptions.Iterations = iterations
	request.SimOptions.RandomSeed = 1

	res := core.RunRaidSimConcurrent(request)
	if res.Error != nil {
		return "", fmt.Errorf("%s", res.Error.Message)
	}
	player := res.RaidMetrics.Parties[0].Players[0]
	n := float64(iterations)
	var b strings.Builder
	fmt.Fprintf(&b, "%-24s %7s %7s %7s %7s %7s %7s %7s %8s %8s %8s\n", "action", "dps", "casts", "hits", "crits", "miss", "dodge", "parry", "avg hit", "avg norm", "avg crit")
	actions := player.Actions
	for _, pet := range player.Pets {
		fmt.Fprintf(&b, "pet %s dps %.2f\n", pet.Name, pet.Dps.Avg)
		actions = append(actions, pet.Actions...)
	}
	for _, action := range actions {
		var m proto.TargetedActionMetrics
		for _, t := range action.Targets {
			m.Casts += t.Casts
			m.Hits += t.Hits
			m.Crits += t.Crits
			m.Ticks += t.Ticks
			m.CritTicks += t.CritTicks
			m.Misses += t.Misses
			m.Dodges += t.Dodges
			m.Parries += t.Parries
			m.Glances += t.Glances
			m.Blocks += t.Blocks
			m.Damage += t.Damage
			m.CritDamage += t.CritDamage
			m.TickDamage += t.TickDamage
		}
		if m.Damage == 0 {
			continue
		}
		landed := m.Hits + m.Crits + m.Ticks + m.CritTicks + m.Glances + m.Blocks
		name := fmt.Sprintf("spell %d", action.Id.GetSpellId())
		if action.Id.GetSpellId() == 0 {
			name = fmt.Sprintf("other %d", action.Id.GetOtherId())
		}
		if action.Id.GetTag() != 0 {
			name += fmt.Sprintf(" tag %d", action.Id.GetTag())
		}
		crits := m.Crits + m.CritTicks
		fmt.Fprintf(&b, "%-24s %7.2f %7.1f %7.1f %7.1f %7.1f %7.1f %7.1f %8.1f %8.1f %8.1f\n", name,
			m.Damage/n/duration, float64(m.Casts)/n,
			float64(m.Hits+m.Ticks+m.Glances+m.Blocks)/n, float64(crits)/n, float64(m.Misses)/n,
			float64(m.Dodges)/n, float64(m.Parries)/n, m.Damage/float64(max(landed, 1)),
			(m.Damage-m.CritDamage)/float64(max(landed-crits, 1)), m.CritDamage/float64(max(crits, 1)))
	}
	// Proc counts, to see how often a proc like Revelation comes up in a fight.
	for _, aura := range player.Auras {
		if aura.ProcsAvg > 0 {
			fmt.Fprintf(&b, "aura %-19d procs %.2f per fight, %.2f per minute, uptime %.1f%%\n", aura.Id.GetSpellId(),
				aura.ProcsAvg, aura.ProcsAvg/duration*60, aura.UptimeSecondsAvg/duration*100)
		}
	}
	for _, pet := range player.Pets {
		for _, aura := range pet.Auras {
			if aura.ProcsAvg > 0 {
				fmt.Fprintf(&b, "pet aura %-15d procs %.2f per fight, %.2f per minute, uptime %.1f%%\n", aura.Id.GetSpellId(),
					aura.ProcsAvg, aura.ProcsAvg/duration*60, aura.UptimeSecondsAvg/duration*100)
			}
		}
	}
	fmt.Fprintf(&b, "total dps %.2f\n", player.Dps.Avg)
	return b.String(), nil
}

// One logged iteration, reduced to the casts that are not the filler: cooldowns, items
// and finishers. For eyeballing whether a rotation does what its knobs say.
func (s *setup) timeline(rot *proto.APLRotation, duration float64) string {
	request := s.clone()
	setRotation(request, rot)
	request.Encounter.Duration = duration
	request.Encounter.DurationVariation = 0
	request.SimOptions.Iterations = 1
	request.SimOptions.RandomSeed = 1
	request.SimOptions.Debug = true

	var b strings.Builder
	// The rotation's own warnings first: a line for a spell the build does not have is
	// dropped, and it should be clear which ones were.
	stats := core.ComputeStats(&proto.ComputeStatsRequest{Raid: request.Raid, Encounter: request.Encounter, Ruleset: request.SimOptions.Ruleset})
	if stats.RaidStats != nil {
		for i, item := range stats.RaidStats.Parties[0].Players[0].RotationStats.PriorityList {
			for _, w := range item.Warnings {
				fmt.Fprintf(&b, "line %d: %s\n", i+1, w)
			}
		}
	}

	res := core.RunRaidSim(request)
	if res.Error != nil {
		return "sim failed: " + res.Error.Message
	}
	if os.Getenv("ROTOPT_FULL_LOG") != "" {
		return b.String() + res.Logs
	}
	// Every rank of the builders and poisons, so the filter holds at any level.
	filler := regexp.MustCompile(`OtherID|SpellID: (1752|1757|1758|1759|1760|8621|11293|11294|53|2589|2590|2591|8721|11279|11280|11281|25300|8679|8686|8688|11338|11339|11340|2823|2824|11355|11356|25347|15851|13218|13222|13223|13224)[,}]`)
	for _, line := range strings.Split(res.Logs, "\n") {
		if strings.Contains(line, "] Casting {") && !filler.MatchString(line) {
			b.WriteString(line[:strings.Index(line, " (Cost")] + "\n")
		}
	}
	return b.String()
}

// Rotation JSON in the layout of the presets under ui/*/apls: one priority list line per
// row, so a diff of the file reads as a diff of the rotation.
func rotationJSON(rot *proto.APLRotation) string {
	var b strings.Builder
	b.WriteString("{\n    \"type\": \"TypeAPL\",\n")
	if len(rot.PrepullActions) > 0 {
		b.WriteString("    \"prepullActions\": [\n")
		for i, item := range rot.PrepullActions {
			b.WriteString("        " + compactJSON(item))
			if i < len(rot.PrepullActions)-1 {
				b.WriteString(",")
			}
			b.WriteString("\n")
		}
		b.WriteString("    ],\n")
	}
	b.WriteString("    \"priorityList\": [\n")
	for i, item := range rot.PriorityList {
		b.WriteString("        " + compactJSON(item))
		if i < len(rot.PriorityList)-1 {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	b.WriteString("    ]\n}\n")
	return b.String()
}

// protojson pads its output with random spaces on purpose, so we round trip through
// encoding/json for a stable compact form.
func compactJSON(m goproto.Message) string {
	data, _ := protojson.Marshal(m)
	var v interface{}
	json.Unmarshal(data, &v)
	out, _ := json.Marshal(v)
	return string(out)
}

// The player's final stats as the sim sees them, one per line.
func (s *setup) finalStats(rot *proto.APLRotation) string {
	request := s.clone()
	setRotation(request, rot)
	stats := core.ComputeStats(&proto.ComputeStatsRequest{Raid: request.Raid, Encounter: request.Encounter, Ruleset: request.SimOptions.Ruleset})
	var sb strings.Builder
	for i, v := range stats.RaidStats.Parties[0].Players[0].FinalStats.Stats {
		if v != 0 {
			fmt.Fprintf(&sb, "%s %g\n", strings.TrimPrefix(proto.Stat(i).String(), "Stat"), v)
		}
	}
	return sb.String()
}

// Health and armor as the character sheet shows them: gear, enchants, talents and the
// race, but no buffs or consumes.
func (s *setup) unbuffedStats() (health, armor float64) {
	request := s.clone()
	player := request.Raid.Parties[0].Players[0]
	player.Buffs = nil
	player.Consumes = nil
	request.Raid.Buffs = nil
	request.Raid.Debuffs = nil
	request.Raid.Parties[0].Buffs = nil
	stats := core.ComputeStats(&proto.ComputeStatsRequest{Raid: request.Raid, Encounter: request.Encounter, Ruleset: request.SimOptions.Ruleset})
	final := stats.RaidStats.Parties[0].Players[0].FinalStats.Stats
	return final[proto.Stat_StatHealth], final[proto.Stat_StatArmor]
}

// The setup written back out as a RaidSimRequest JSON, so a later run can start from the
// gear or talents this one found.
func (s *setup) save(path string) error {
	data, err := protojson.MarshalOptions{Multiline: true, Indent: " "}.Marshal(s.clone())
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Stat weights on the current gear: DPS per point of each stat (mobs killed a session in a
// leveling run), and the same as attack power equivalents. A stat mod of 1 point is tiny at low level, so this asks for
// many iterations.
//
// The ± is the standard error of the mean. The core reports the spread of the per
// iteration differences, which is about sqrt(iterations) times larger.
func (s *setup) statWeights(rot *proto.APLRotation, duration float64, iterations int32) string {
	request := s.clone()
	player := request.Raid.Parties[0].Players[0]
	setRotation(request, rot)
	request.Encounter.Duration = duration
	res := core.StatWeights(&proto.StatWeightsRequest{
		Player:     player,
		RaidBuffs:  request.Raid.Buffs,
		PartyBuffs: request.Raid.Parties[0].Buffs,
		Debuffs:    request.Raid.Debuffs,
		// Without the tanks the boss stops hitting a shaman who tanks it, and Lightning
		// Shield and the Improved Stormstrike reset go with it.
		Tanks:      request.Raid.Tanks,
		Encounter:  request.Encounter,
		SimOptions: &proto.SimOptions{Iterations: iterations, RandomSeed: 1, Ruleset: request.SimOptions.Ruleset},
		StatsToWeigh: []proto.Stat{
			proto.Stat_StatAgility, proto.Stat_StatStrength, proto.Stat_StatAttackPower,
			proto.Stat_StatMeleeCrit, proto.Stat_StatMeleeHit, proto.Stat_StatStamina,
			proto.Stat_StatIntellect, proto.Stat_StatSpellPower, proto.Stat_StatHolyPower,
			proto.Stat_StatSpellCrit, proto.Stat_StatSpellHit, proto.Stat_StatMP5, proto.Stat_StatSpirit,
			proto.Stat_StatArmor, proto.Stat_StatFirePower, proto.Stat_StatNaturePower,
			proto.Stat_StatSpellPenetration,
		},
		PseudoStatsToWeigh: []proto.PseudoStat{proto.PseudoStat_PseudoStatMainHandDps, proto.PseudoStat_PseudoStatOffHandDps},
		EpReferenceStat:    proto.Stat_StatAttackPower,
	})
	if res.Error != nil {
		return "stat weights failed: " + res.Error.Message
	}
	stderr := 1 / math.Sqrt(float64(iterations))
	var sb strings.Builder
	names := []string{"Agility", "Strength", "AttackPower", "MeleeCrit", "MeleeHit", "Stamina", "Intellect", "SpellPower", "HolyPower", "SpellCrit", "SpellHit", "MP5", "Spirit", "Armor", "FirePower", "NaturePower", "SpellPenetration"}
	for _, name := range names {
		i := proto.Stat_value["Stat"+name]
		fmt.Fprintf(&sb, "%-12s %6.3f dps  %6.2f ap (±%.2f)\n", name, res.Dps.Weights.Stats[i], res.Dps.EpValues.Stats[i], res.Dps.EpValuesStdev.Stats[i]*stderr)
	}
	for _, name := range []string{"MainHandDps", "OffHandDps"} {
		i := proto.PseudoStat_value["PseudoStat"+name]
		fmt.Fprintf(&sb, "%-12s %6.3f dps  %6.2f ap (±%.2f)\n", name, res.Dps.Weights.PseudoStats[i], res.Dps.EpValues.PseudoStats[i], res.Dps.EpValuesStdev.PseudoStats[i]*stderr)
	}
	return sb.String()
}
