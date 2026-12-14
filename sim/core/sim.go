package core

import (
	"fmt"
	"log"
	"math"
	"math/rand"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	googleProto "google.golang.org/protobuf/proto"
)

type Task interface {
	RunTask(sim *Simulation) time.Duration
}

type Simulation struct {
	*Environment

	Options *proto.SimOptions

	rand  Rand
	rseed int64
	// iterationSeed is the seed this iteration started from (seedRands), for reseedWithin.
	iterationSeed int64

	// roundRand is the random source for rounding damage, kept apart from rand so that
	// turning the rounding off leaves every other roll in the run the same.
	roundRand Rand

	// Used for testing only, see RandomFloat().
	isTest bool
	// labeledRands gives each RandomFloat label its own random source (testRands). Tests and
	// stat weights ask for it, and leveling sessions always have it, because two runs that
	// differ in one spell then still share every other label's rolls. With the session's
	// reseeds (reseedWithin) that takes about three quarters of the noise out of comparing two
	// rotations over the same seeds, for a little more time per session.
	labeledRands bool
	testRands    map[string]*labeledRand
	// labelCache finds a label's source by where its text is, which skips hashing the text
	// in testRands for almost every roll (see labeledRandOf).
	labelCache *[labelCacheSize]labelCacheEntry
	reseeds    int
	// The rotation check going on, in which values keep their results, or 0. See aplMemo.
	aplCheck  uint64
	aplChecks uint64
	// Counts the changes a healer's view of the raid can follow (heal_sight.go).
	sightEpoch uint64

	// Current Simulation State
	pendingActions []*PendingAction
	CurrentTime    time.Duration // duration that has elapsed in the sim since starting
	Duration       time.Duration // Duration of current iteration
	NeedsInput     bool          // Sim is in interactive mode and needs input

	ProgressReport func(*proto.ProgressMetrics)
	Signals        simsignals.Signals

	Log func(string, ...interface{})

	// noReaction is above 0 while a rotation action runs or the fight is being set up.
	//
	// An aura that changes then is one we caused ourselves, so a rotation sees it at once
	// instead of after the player's reaction time. See Aura.SeenActive.
	noReaction int32

	// events counts what happens in the sim: each pending action, weapon swing, task and aura
	// expiry, and each change of execute phase. A rotation that found nothing to do uses it to
	// tell that nothing happened since, see APLRotation.canSkipCheck.
	events uint64

	executePhase int32 // 20, 25, or 35 for the respective execute range, 100 otherwise

	executePhaseCallbacks []func(*Simulation, int32) // 2nd parameter is 35 for 35%, 25 for 25% and 20 for 20%

	nextExecuteDuration time.Duration
	nextExecuteDamage   float64

	endOfCombatDuration time.Duration
	endOfCombatDamage   float64

	minTrackerTime time.Duration
	trackers       []*auraTracker

	minWeaponAttackTime time.Duration
	weaponAttacks       []*WeaponAttack

	minTaskTime time.Duration
	tasks       []Task

	// Resource bars that regenerate continuously under Forever. They are settled up to
	// the current time every time the clock moves, so a current energy or mana read is
	// always exact without anyone scheduling ticks.
	continuousRegen []continuousRegen
}

type continuousRegen interface {
	settle(sim *Simulation)
}

func (sim *Simulation) addContinuousRegen(bar continuousRegen) {
	sim.continuousRegen = append(sim.continuousRegen, bar)
}

func (sim *Simulation) removeContinuousRegen(bar continuousRegen) {
	if idx := slices.Index(sim.continuousRegen, bar); idx != -1 {
		sim.continuousRegen = removeBySwappingToBack(sim.continuousRegen, idx)
	}
}

func (sim *Simulation) rescheduleTracker(trackerTime time.Duration) {
	sim.minTrackerTime = min(sim.minTrackerTime, trackerTime)
}

func (sim *Simulation) addTracker(tracker *auraTracker) {
	sim.trackers = append(sim.trackers, tracker)
	sim.rescheduleTracker(tracker.minExpires)
}

func (sim *Simulation) removeTracker(tracker *auraTracker) {
	if idx := slices.Index(sim.trackers, tracker); idx != -1 {
		sim.trackers = removeBySwappingToBack(sim.trackers, idx)
	}
}

func (sim *Simulation) rescheduleWeaponAttack(weaponAttackTime time.Duration) {
	sim.minWeaponAttackTime = min(sim.minWeaponAttackTime, weaponAttackTime)
}

func (sim *Simulation) addWeaponAttack(weaponAttack *WeaponAttack) {
	sim.weaponAttacks = append(sim.weaponAttacks, weaponAttack)
}

func (sim *Simulation) removeWeaponAttack(weaponAttack *WeaponAttack) {
	if idx := slices.Index(sim.weaponAttacks, weaponAttack); idx != -1 {
		sim.weaponAttacks = removeBySwappingToBack(sim.weaponAttacks, idx)
	}
}

func (sim *Simulation) RescheduleTask(taskTime time.Duration) {
	sim.minTaskTime = min(sim.minTaskTime, taskTime)
}

func (sim *Simulation) AddTask(task Task) {
	sim.tasks = append(sim.tasks, task)
}

func (sim *Simulation) RemoveTask(task Task) {
	if idx := slices.Index(sim.tasks, task); idx != -1 {
		sim.tasks = removeBySwappingToBack(sim.tasks, idx)
	}
}

func RunSim(rsr *proto.RaidSimRequest, progress chan *proto.ProgressMetrics, signals simsignals.Signals) *proto.RaidSimResult {
	return runSim(rsr, progress, false, signals)
}

func runSim(rsr *proto.RaidSimRequest, progress chan *proto.ProgressMetrics, skipPresim bool, signals simsignals.Signals) (result *proto.RaidSimResult) {
	if !rsr.SimOptions.IsTest {
		defer func() {
			if err := recover(); err != nil {
				errStr := ""
				switch errt := err.(type) {
				case string:
					errStr = errt
				case error:
					errStr = errt.Error()
				}

				errStr += "\nStack Trace:\n" + string(debug.Stack())
				result = &proto.RaidSimResult{
					Error: &proto.ErrorOutcome{Message: errStr},
				}
				if progress != nil {
					progress <- &proto.ProgressMetrics{
						FinalRaidResult: result,
					}
				}
			}
			if progress != nil {
				close(progress)
			}
		}()
	}

	sim := NewSim(rsr, signals)

	if !skipPresim {
		if progress != nil {
			progress <- &proto.ProgressMetrics{
				TotalIterations: sim.Options.Iterations,
				PresimRunning:   true,
			}
			runtime.Gosched() // allow time for message to make it back out.
		}
		presimResult := sim.runPresims(rsr)
		if presimResult != nil && presimResult.Error != nil {
			if progress != nil {
				progress <- &proto.ProgressMetrics{
					TotalIterations: sim.Options.Iterations,
					FinalRaidResult: presimResult,
				}
			}
			return presimResult
		}
		if progress != nil {
			progress <- &proto.ProgressMetrics{
				TotalIterations: sim.Options.Iterations,
				PresimRunning:   false,
			}
			sim.ProgressReport = func(progMetric *proto.ProgressMetrics) {
				progress <- progMetric
			}
			runtime.Gosched() // allow time for message to make it back out.
		}
		// Use pre-sim as estimate for length of fight (when using health fight)
		if sim.Encounter.EndFightAtHealth > 0 && presimResult != nil {
			sim.BaseDuration = time.Duration(presimResult.AvgIterationDuration) * time.Second
			sim.Duration = time.Duration(presimResult.AvgIterationDuration) * time.Second
			sim.Encounter.DurationIsEstimate = false // we now have a pretty good value for duration
		}
	}

	// using a variable here allows us to mutate it in the deferred recover, sending out error info
	result = sim.run()

	return result
}

func NewSim(rsr *proto.RaidSimRequest, signals simsignals.Signals) *Simulation {
	env, _, _ := NewEnvironment(rsr.Raid, rsr.Encounter, rsr.SimOptions.Ruleset, false)
	return newSimWithEnv(env, rsr.SimOptions, signals)
}

func newSimWithEnv(env *Environment, simOptions *proto.SimOptions, signals simsignals.Signals) *Simulation {
	rseed := simOptions.RandomSeed
	if rseed == 0 {
		rseed = time.Now().UnixNano()
	}

	return &Simulation{
		Environment: env,
		Options:     simOptions,

		rand:          NewSplitMix(uint64(rseed)),
		rseed:         rseed,
		iterationSeed: rseed,

		roundRand: NewSplitMix(uint64(makeTestRandSeed(rseed, damageRoundingLabel))),

		isTest:       simOptions.IsTest || simOptions.UseLabeledRands,
		labeledRands: simOptions.IsTest || simOptions.UseLabeledRands || env.Encounter.leveling != nil,
		testRands:    make(map[string]*labeledRand),
		labelCache:   new([labelCacheSize]labelCacheEntry),

		Signals: signals,
	}
}

// Returns a random float64 between 0.0 (inclusive) and 1.0 (exclusive).
//
// In tests, although we can set the initial seed, test results are still very
// sensitive to the exact order of RandomFloat() calls. To mitigate this, when
// testing we use a separate rand object for each RandomFloat callsite,
// distinguished by the label string.
func (sim *Simulation) RandomFloat(label string) float64 {
	if !sim.labeledRands {
		return sim.rand.NextFloat64()
	}
	return sim.labeledRandOf(label).NextFloat64()
}

func (sim *Simulation) labelRand(label string) Rand {
	if !sim.labeledRands {
		return sim.rand
	}
	return sim.labeledRandOf(label)
}

// labeledRandOf gives the random source of a label, seeded for the current reseed.
func (sim *Simulation) labeledRandOf(label string) *SplitMix64 {
	// Almost every label is a constant or a spell's or aura's name, so the same few strings come
	// back on every roll. The cache knows them by the address and length of their text, and the
	// entry keeps its string alive, so that memory can't hold other text while it's there. Two
	// strings with the same text at different addresses still find one source, through testRands.
	p := unsafe.StringData(label)
	slot := &sim.labelCache[(uint64(uintptr(unsafe.Pointer(p)))*0x9E3779B97F4A7C15)>>(64-labelCacheBits)]
	labelRng := slot.rand
	if labelRng == nil || unsafe.StringData(slot.label) != p || len(slot.label) != len(label) {
		labelRng = sim.testRands[label]
		if labelRng == nil {
			// Add the seed to the label, so we still have run-run variance for stat weights.
			labelRng = &labeledRand{rng: NewSplitMix(uint64(makeTestRandSeed(sim.rand.GetSeed(), label))), reseeds: sim.reseeds}
			sim.testRands[label] = labelRng
		}
		slot.label, slot.rand = label, labelRng
	}
	if labelRng.reseeds != sim.reseeds {
		labelRng.rng.Seed(makeTestRandSeed(sim.rand.GetSeed(), label))
		labelRng.reseeds = sim.reseeds
	}
	return labelRng.rng
}

const (
	labelCacheBits = 8
	labelCacheSize = 1 << labelCacheBits
)

type labelCacheEntry struct {
	label string
	rand  *labeledRand
}

// labeledRand is the random source of one RandomFloat label.
//
// We seed it again only when it next rolls after a reseed (reseeds tells which reseed it has
// its seed from). A leveling session reseeds at every mob it finds, and most labels don't roll
// before the next one, so seeding all of them each time was a big share of a session's time.
type labeledRand struct {
	rng     *SplitMix64
	reseeds int
}

// seedRands seeds every random source with this seed. Iteration i of a run uses the seed
// Options.RandomSeed + i, so seeding with it again replays that iteration.
func (sim *Simulation) seedRands(seed int64) {
	sim.iterationSeed = seed
	sim.reseed(seed)
}

// reseedWithin seeds every random source again, from the iteration's seed and a label and
// count, like "Leveling Find" and the session's 12th mob found.
//
// Two leveling runs that differ only in the rotation start each search and each mob found
// from the same rolls this way. Without it, both runs draw from one stream, so after the first
// roll that differs (a crit, a longer fight) every mob level, distance and roll after it differs
// too, and comparing the two runs with the same seeds cancels none of the noise.
func (sim *Simulation) reseedWithin(label string, n int) {
	sim.reseed(makeTestRandSeed(sim.iterationSeed, label+strconv.Itoa(n)))
}

func (sim *Simulation) reseed(seed int64) {
	sim.rand.Seed(seed)
	sim.roundRand.Seed(makeTestRandSeed(seed, damageRoundingLabel))

	// Each label's source takes its seed from this one when it next rolls (labelRand).
	sim.reseeds++
}

const damageRoundingLabel = "Damage Rounding"

// roundDamage rounds a hit to whole points the way the game does.
//
// The game rounds up with a chance equal to the fraction, so a hit of 8.8 does 9 on 80% of
// hits and 8 on the rest. On average that's the unrounded hit, so it changes no average DPS,
// only how much each hit varies. We measured it in the beta's combat log (2026-10-13, the
// amount field): Flametongue Totem's 8.8 attack did 9 on 148 of 188 hits, and Flame Shock's
// 21.7 ticks did 22 on 29 of 41. The log's raw field is truncated instead (8 and 21 on every
// hit), but that's only what the log shows.
//
// Stat weight runs turn it off (SimOptions.ExactDamage).
func (sim *Simulation) roundDamage(damage float64) float64 {
	if sim.Options.GetExactDamage() {
		return damage
	}
	return math.Floor(damage + sim.roundRand.NextFloat64())
}

func makeTestRandSeed(rseed int64, label string) int64 {
	return int64(hash(label + strconv.FormatInt(rseed, 16)))
}

func (sim *Simulation) RandomExpFloat(label string) float64 {
	return rand.New(sim.labelRand(label)).ExpFloat64()
}

// Shorthand for commonly-used RNG behavior.
// Returns a random number between min and max.
// Roll gives a damage or healing roll from min to max, rounded to the nearest whole point.
//
// The game rolls whole points. In the Nov 5-8 logs, Searing Totem rank 1 (9 to 11) hit 9 / 10
// / 11 on 216 / 411 / 212 bolts with no spell power or modifier on it. That's a quarter, a half
// and a quarter, which is what rounding an even roll to the nearest point gives (a whole roll
// of 9, 10 or 11 would give a third each). Ranks 6350 to 6352 show the same half weight ends.
// The spell power bonus and the multipliers come after, on top of the whole roll.
//
// For a range with whole ends the average stays the same, so this only changes how much each
// hit varies. A probability roll from 0 to 1 must use RandomFloat instead.
func (sim *Simulation) Roll(min float64, max float64) float64 {
	return math.Round(sim.RollWithLabel(min, max, "Damage Roll"))
}
func (sim *Simulation) RollWithLabel(min float64, max float64, label string) float64 {
	return min + (max-min)*sim.RandomFloat(label)
}

func (sim *Simulation) Proc(p float64, label string) bool {
	switch {
	case p >= 1:
		return true
	case p <= 0:
		return false
	default:
		return sim.RandomFloat(label) < p
	}
}

func (sim *Simulation) Reset() {
	sim.reset()
}

func (sim *Simulation) Reseed(seed int64) {
	sim.seedRands(sim.Options.RandomSeed + seed)
}

// Run runs the simulation for the configured number of iterations, and
// collects all the metrics together.
func (sim *Simulation) run() *proto.RaidSimResult {
	if len(sim.Options.ReplaySeeds) > 0 {
		return sim.runReplays(sim.Options.ReplaySeeds)
	}

	t0 := time.Now()

	logsBuffer := &strings.Builder{}
	if sim.Options.Debug {
		sim.Log = sim.logTo(logsBuffer)
	}

	// Uncomment this to print logs directly to console.
	// sim.Options.Debug = true
	// sim.Log = func(message string, vals ...interface{}) {
	// 	fmt.Printf(fmt.Sprintf("[%0.1f] "+message+"\n", append([]interface{}{sim.CurrentTime.Seconds()}, vals...)...))
	// }

	// Every iteration's seed, raid DPS and duration, so we can pick the typical, lucky and
	// unlucky iterations at the end.
	iterations := make([]*proto.IterationLog, 0, sim.Options.Iterations)

	var totalDuration time.Duration
	var st time.Time
	for i := int32(0); i < sim.Options.Iterations; i++ {
		if i > 0 {
			if sim.Signals.Abort.IsTriggered() {
				quitResult := &proto.RaidSimResult{Error: &proto.ErrorOutcome{Type: proto.ErrorOutcomeType_ErrorOutcomeAborted}}
				if sim.ProgressReport != nil {
					sim.ProgressReport(&proto.ProgressMetrics{FinalRaidResult: quitResult})
				}
				return quitResult
			}

			if sim.ProgressReport != nil && time.Since(st) > time.Millisecond*100 {
				metrics := sim.Raid.GetMetrics()
				sim.ProgressReport(&proto.ProgressMetrics{TotalIterations: sim.Options.Iterations, CompletedIterations: i, Dps: metrics.Dps.Avg, Hps: metrics.Hps.Avg})
				if IsRunningInWasm() {
					time.Sleep(time.Microsecond) // Need to sleep to escape the go scheduler in wasm to give the JS event loop a chance to process requests to the worker.
				} else {
					runtime.Gosched() // ensure that reporting threads are given time to report, mostly only important in wasm (only 1 thread)
				}
				st = time.Now()
			}

			// Before each iteration, reset state to seed+iterations. The first iteration
			// already has that seed from NewSim.
			sim.seedRands(sim.Options.RandomSeed + int64(i))
		}

		sim.runOnce()
		iteration := sim.lastIteration()
		totalDuration += time.Duration(iteration.Duration * float64(time.Second))
		iterations = append(iterations, iteration)
	}

	result := &proto.RaidSimResult{
		RaidMetrics:      sim.Raid.GetMetrics(),
		EncounterMetrics: sim.Encounter.GetMetricsProto(),

		Logs:                 logsBuffer.String(),
		AvgIterationDuration: totalDuration.Seconds() / float64(sim.Options.Iterations),
		IterationsDone:       sim.Options.Iterations,
	}
	if len(iterations) > 0 {
		result.FirstIterationDuration = iterations[0].Duration
	}
	pickIterations(result, iterations)

	if sim.Options.DebugFirstIteration && !sim.Options.Debug && result.TypicalIteration != nil {
		// The replays below run more iterations, and those change the metrics the result
		// still points into (like the DPS histogram map). So we hand out a copy.
		result = googleProto.Clone(result).(*proto.RaidSimResult)
		sim.replayPicked(result)
	}

	// Final progress report
	if sim.ProgressReport != nil {
		sim.ProgressReport(&proto.ProgressMetrics{TotalIterations: sim.Options.Iterations, CompletedIterations: sim.Options.Iterations, Dps: result.RaidMetrics.Dps.Avg, FinalRaidResult: result})
	}

	if d := sim.Options.Iterations; d > 3000 {
		log.Printf("running %d iterations took %s", d, time.Since(t0))
	}

	return result
}

// logTo returns a sim.Log that writes every line to buffer, with the time in front.
func (sim *Simulation) logTo(buffer *strings.Builder) func(string, ...interface{}) {
	return func(message string, vals ...interface{}) {
		buffer.WriteString(fmt.Sprintf("[%0.2f] "+message+"\n", append([]interface{}{sim.CurrentTime.Seconds()}, vals...)...))
	}
}

// lastIteration returns the seed, raid DPS and duration of the iteration that just ran.
//
// The raid DPS is worked out the same way as the DPS histogram does it, so the picked
// iterations line up with it.
func (sim *Simulation) lastIteration() *proto.IterationLog {
	duration := sim.Duration
	if sim.Encounter.EndFightAtHealth != 0 {
		duration = sim.CurrentTime
	}
	it := &proto.IterationLog{
		Seed:     sim.rand.GetSeed(),
		Dps:      sim.Raid.dpsMetrics.Total / sim.Duration.Seconds(),
		Duration: duration.Seconds(),
	}
	if s := sim.Encounter.leveling; s != nil {
		it.Kills = s.lastKills
		it.Deaths = int32(s.deaths)
	}
	return it
}

// iterationScore is what the iteration picks go by: mobs killed in a leveling session, and
// raid DPS otherwise.
func iterationScore(it *proto.IterationLog, leveling bool) float64 {
	if leveling {
		return it.Kills
	}
	return it.Dps
}

// pickDied keeps the session with the most deaths, and of those the one with kills closest
// to the mean. Sessions without a death never count.
func pickDied(picked, it *proto.IterationLog, mean float64) *proto.IterationLog {
	if it == nil || it.Deaths == 0 {
		return picked
	}
	if picked == nil || it.Deaths > picked.Deaths ||
		it.Deaths == picked.Deaths && math.Abs(it.Kills-mean) < math.Abs(picked.Kills-mean) {
		return it
	}
	return picked
}

// pickIterations sets the typical (closest to the average), lucky (highest) and unlucky
// (lowest) iterations of the result, without their logs. They go by raid DPS, or by mobs
// killed in a leveling run, which also picks the session with the most deaths.
func pickIterations(result *proto.RaidSimResult, iterations []*proto.IterationLog) {
	if len(iterations) == 0 {
		return
	}
	leveling := result.EncounterMetrics.GetLeveling() != nil
	score := func(it *proto.IterationLog) float64 { return iterationScore(it, leveling) }

	mean := 0.0
	for _, it := range iterations {
		mean += score(it)
	}
	mean /= float64(len(iterations))

	typical, lucky, unlucky := iterations[0], iterations[0], iterations[0]
	for _, it := range iterations[1:] {
		if math.Abs(score(it)-mean) < math.Abs(score(typical)-mean) {
			typical = it
		}
		if score(it) > score(lucky) {
			lucky = it
		}
		if score(it) < score(unlucky) {
			unlucky = it
		}
	}

	result.TypicalIteration = typical
	result.LuckyIteration = lucky
	result.UnluckyIteration = unlucky
	if leveling {
		var died *proto.IterationLog
		for _, it := range iterations {
			died = pickDied(died, it, mean)
		}
		result.DiedIteration = died
	}
}

// replayPicked runs the typical, lucky and unlucky iterations of the result again with
// logs on, and puts their logs in the result.
func (sim *Simulation) replayPicked(result *proto.RaidSimResult) {
	for _, picked := range []**proto.IterationLog{&result.TypicalIteration, &result.LuckyIteration, &result.UnluckyIteration, &result.DiedIteration} {
		it := *picked
		if it == nil {
			continue
		}
		replay := sim.replayIteration(it.Seed)
		if replay.Dps != it.Dps && !sim.isTest {
			log.Printf("Replaying the iteration with seed %d gave %.3f DPS, but it ran at %.3f DPS the first time", it.Seed, replay.Dps, it.Dps)
		}
		*picked = replay
	}
	setTypicalLogs(result)
}

// runReplays runs only the iterations with these seeds (typical, lucky, unlucky and, in a
// leveling run with a death, died), with logs on. See SimOptions.replay_seeds.
func (sim *Simulation) runReplays(seeds []int64) *proto.RaidSimResult {
	result := &proto.RaidSimResult{IterationsDone: int32(len(seeds))}
	replays := make([]*proto.IterationLog, len(seeds))
	for i, seed := range seeds {
		replays[i] = sim.replayIteration(seed)
	}
	if len(replays) > 0 {
		result.TypicalIteration = replays[0]
	}
	if len(replays) > 1 {
		result.LuckyIteration = replays[1]
	}
	if len(replays) > 2 {
		result.UnluckyIteration = replays[2]
	}
	if len(replays) > 3 {
		result.DiedIteration = replays[3]
	}
	setTypicalLogs(result)

	result.RaidMetrics = sim.Raid.GetMetrics()
	result.EncounterMetrics = sim.Encounter.GetMetricsProto()

	if sim.ProgressReport != nil {
		sim.ProgressReport(&proto.ProgressMetrics{TotalIterations: 1, CompletedIterations: 1, FinalRaidResult: result})
	}
	return result
}

// replayIteration runs the iteration with this seed with logs on.
func (sim *Simulation) replayIteration(seed int64) *proto.IterationLog {
	logs := &strings.Builder{}
	sim.Log = sim.logTo(logs)
	sim.seedRands(seed)
	sim.runOnce()
	sim.Log = nil

	replay := sim.lastIteration()
	replay.Logs = logs.String()
	return replay
}

// setTypicalLogs moves the typical iteration's logs to the result's own logs, where the
// results read them by default.
func setTypicalLogs(result *proto.RaidSimResult) {
	if result.TypicalIteration == nil {
		return
	}
	result.Logs = result.TypicalIteration.Logs
	result.FirstIterationDuration = result.TypicalIteration.Duration
	result.TypicalIteration.Logs = ""
}

// RunOnce is the main event loop. It will run the simulation for number of seconds.
func (sim *Simulation) runOnce() {
	sim.reset()
	sim.PrePull()
	sim.runPendingActions()
	sim.Cleanup()
}

var (
	sentinelPendingAction = &PendingAction{
		NextActionAt: NeverExpires,
		OnAction: func(sim *Simulation) {
			panic("running sentinel pending action")
		},
	}
)

// Reset will set sim back and erase all current state.
// This is automatically called before every 'Run'.
func (sim *Simulation) reset() {
	if sim.Encounter.DurationIsEstimate && sim.CurrentTime != 0 {
		sim.BaseDuration = sim.CurrentTime
		sim.Encounter.DurationIsEstimate = false
	}
	sim.Duration = sim.BaseDuration
	if q := sim.DurationQuantiles; q != nil {
		sim.Duration = DurationFromSeconds(quantileDraw(q, math.Sqrt2*math.Erfinv(2*sim.RandomFloat("sim duration")-1)))
	} else if sim.DurationVariation != 0 {
		variation := sim.DurationVariation * 2
		sim.Duration += time.Duration(sim.RandomFloat("sim duration")*float64(variation)) - sim.DurationVariation
	}
	sim.Duration = max(sim.Duration, min(MinFightDuration, sim.BaseDuration))

	sim.pendingActions = sim.pendingActions[:0]
	sim.pendingActions = append(sim.pendingActions, sentinelPendingAction)

	sim.executePhase = 0
	sim.nextExecutePhase()
	sim.executePhaseCallbacks = nil

	// Use duration as an end check if not using health.
	sim.endOfCombatDuration = sim.Duration
	sim.endOfCombatDamage = math.MaxFloat64
	if sim.Encounter.EndFightAtHealth > 0 {
		sim.endOfCombatDuration = NeverExpires
		sim.endOfCombatDamage = sim.Encounter.EndFightAtHealth
	}

	sim.CurrentTime = 0

	sim.trackers = sim.trackers[:0]
	sim.minTrackerTime = NeverExpires

	sim.weaponAttacks = sim.weaponAttacks[:0]
	sim.minWeaponAttackTime = NeverExpires

	sim.tasks = sim.tasks[:0]
	sim.minTaskTime = NeverExpires
	sim.continuousRegen = sim.continuousRegen[:0]

	// The auras that start with the fight (imbues, other players' buffs) are known from the
	// start.
	sim.noReaction++
	sim.Environment.reset(sim)
	sim.noReaction--

	sim.initManaRegen()
}

func (sim *Simulation) PrePull() {
	for _, party := range sim.Raid.Parties {
		for _, player := range party.Players {
			character := player.GetCharacter()
			character.takeTankSheet()
			if ts := character.tankScore; ts != nil {
				ts.startPull(&character.Unit)
			}
		}
	}

	if len(sim.prepullActions) > 0 {
		sim.CurrentTime = sim.prepullActions[0].DoAt

		// What we do before the pull, like the totems we start the fight with, the rotation sees
		// at once instead of after the reaction time, because we did it ourselves.
		for i, ppa := range sim.prepullActions {
			sim.AddPendingAction(&PendingAction{
				NextActionAt: ppa.DoAt,
				Priority:     ActionPriorityPrePull + ActionPriority(len(sim.prepullActions)-i),
				OnAction: func(sim *Simulation) {
					sim.noReaction++
					ppa.Action(sim)
					sim.noReaction--
				},
			})
		}
	}

	sim.AddPendingAction(&PendingAction{
		NextActionAt: 0,
		Priority:     ActionPriorityPrePull,
		OnAction: func(sim *Simulation) {
			for _, unit := range sim.Environment.AllUnits {
				if unit.enabled {
					unit.startPull(sim)
				}
			}
		},
	})
}

func (sim *Simulation) Cleanup() {
	// The last event loop will leave CurrentTime at some value close to but not
	// quite at the Duration. Explicitly set this so that accesses to CurrentTime
	// during the doneIteration phase will return the Duration value, which is
	// intuitive.
	//
	// A health fight ends when the targets die, not at a set time, so its duration is the
	// time it took. Before, it took the 10 minute placeholder and every DPS and DTPS came out
	// over 600 sec.
	if sim.Encounter.EndFightAtHealth > 0 {
		sim.Duration = sim.CurrentTime
	} else {
		sim.CurrentTime = sim.Duration
	}

	for _, pa := range sim.pendingActions {
		if pa.CleanUp != nil {
			pa.CleanUp(sim)
		}
	}

	sim.Raid.doneIteration(sim)
	sim.Encounter.doneIteration(sim)

	for _, unit := range sim.Raid.AllUnits {
		unit.Metrics.doneIteration(unit, sim)
	}
	for _, target := range sim.Encounter.TargetUnits {
		target.Metrics.doneIteration(target, sim)
	}
}

func (sim *Simulation) runPendingActions() {
	for {
		if finished := sim.Step(); finished {
			return
		}
	}
}

func (sim *Simulation) Step() bool {
	last := len(sim.pendingActions) - 1
	pa := sim.pendingActions[last]

	if pa.NextActionAt >= sim.minWeaponAttackTime && sim.minWeaponAttackTime <= sim.minTaskTime {
		if sim.minWeaponAttackTime > sim.endOfCombatDuration || sim.Encounter.DamageTaken > sim.endOfCombatDamage {
			return true
		}
		sim.advanceWeaponAttacks()
		return false
	}

	if pa.NextActionAt >= sim.minTaskTime {
		if sim.minTaskTime > sim.endOfCombatDuration || sim.Encounter.DamageTaken > sim.endOfCombatDamage {
			return true
		}
		sim.advanceTasks()
		return false
	}

	sim.pendingActions = sim.pendingActions[:last]
	if pa.cancelled {
		return false
	}

	if pa.NextActionAt > sim.endOfCombatDuration || sim.Encounter.DamageTaken > sim.endOfCombatDamage {
		return true
	}

	if pa.NextActionAt > sim.CurrentTime {
		sim.advance(pa.NextActionAt)
	}
	pa.consumed = true

	if pa.cancelled {
		return false
	}
	sim.events++
	pa.OnAction(sim)
	return false
}

// NothingHappened takes back the event that a pending action counted, for one that turned out
// to change nothing the rotations see, like a check that finds nothing to do. Then the rotations
// can go on skipping their checks (see APLRotation.canSkipCheck).
// NextEventTime is the time of the next thing the sim will do: a pending action, a weapon swing or
// a task. A sim driven in real time (the practice room) steps only up to it.
func (sim *Simulation) NextEventTime() time.Duration {
	next := sim.pendingActions[len(sim.pendingActions)-1].NextActionAt
	return min(next, sim.minWeaponAttackTime, sim.minTaskTime)
}

func (sim *Simulation) NothingHappened() {
	sim.events--
}

func (sim *Simulation) advanceWeaponAttacks() {
	if sim.minWeaponAttackTime > sim.CurrentTime {
		sim.advance(sim.minWeaponAttackTime)
	}
	sim.events++

	sim.minWeaponAttackTime = NeverExpires
	for _, wa := range sim.weaponAttacks {
		sim.minWeaponAttackTime = min(sim.minWeaponAttackTime, wa.trySwing(sim))
	}
}

func (sim *Simulation) advanceTasks() {
	if sim.minTaskTime > sim.CurrentTime {
		sim.advance(sim.minTaskTime)
	}
	sim.events++

	sim.minTaskTime = NeverExpires
	for _, t := range sim.tasks {
		sim.minTaskTime = min(sim.minTaskTime, t.RunTask(sim)) // RunTask() might alter sim.tasks
	}
}

// Advance moves time forward counting down auras, CDs, mana regen, etc
func (sim *Simulation) advance(nextTime time.Duration) {
	sim.CurrentTime = nextTime

	for _, bar := range sim.continuousRegen {
		bar.settle(sim)
	}

	// this is a loop to handle duplicate ExecuteProportions, e.g. if they're all set to 100%, you reach
	// execute phases 35%, 25%, and 20% in the first advance() call.
	for sim.CurrentTime >= sim.nextExecuteDuration || sim.Encounter.DamageTaken >= sim.nextExecuteDamage {
		sim.events++
		sim.nextExecutePhase()
		for _, callback := range sim.executePhaseCallbacks {
			callback(sim, sim.executePhase)
		}
	}

	if sim.CurrentTime >= sim.minTrackerTime {
		sim.events++
		sim.minTrackerTime = NeverExpires
		for _, t := range sim.trackers {
			sim.minTrackerTime = min(sim.minTrackerTime, t.tryAdvance(sim))
		}
	}
}

// nextExecutePhase updates nextExecuteDuration and nextExecuteDamage based on executePhase.
func (sim *Simulation) nextExecutePhase() {
	setup := func(phase int32, damage float64, health float64) {
		sim.executePhase = phase
		if sim.Encounter.EndFightAtHealth > 0 {
			sim.nextExecuteDamage = (1 - damage) * sim.Encounter.EndFightAtHealth
		} else {
			sim.nextExecuteDuration = time.Duration((1 - health) * float64(sim.Duration))
		}
	}

	sim.nextExecuteDuration = NeverExpires
	sim.nextExecuteDamage = math.MaxFloat64

	switch sim.executePhase {
	case 0: // reset, waiting for 35%
		setup(100, 0.35, sim.Encounter.ExecuteProportion_35)
	case 100: // at 35%, waiting for 25%
		setup(35, 0.25, sim.Encounter.ExecuteProportion_25)
	case 35: // at 25%, waiting for 20%
		setup(25, 0.20, sim.Encounter.ExecuteProportion_20)
	case 25: // at 20%, done waiting
		sim.executePhase = 20 // could also be used for end of fight handling
	default:
		panic(fmt.Sprintf("executePhase = %d invalid", sim.executePhase))
	}
}

func (sim *Simulation) AddPendingAction(pa *PendingAction) {
	//if pa.NextActionAt < sim.CurrentTime {
	//	panic(fmt.Sprintf("Cant add action in the past: %s", pa.NextActionAt))
	//}
	pa.consumed = false
	for index, v := range sim.pendingActions[1:] {
		if v.NextActionAt < pa.NextActionAt || (v.NextActionAt == pa.NextActionAt && v.Priority >= pa.Priority) {
			//if sim.Log != nil {
			//	sim.Log("Adding action at index %d for time %s", index - len(sim.pendingActions), pa.NextActionAt)
			//	for i := index; i < len(sim.pendingActions); i++ {
			//		sim.Log("Upcoming action at %s", sim.pendingActions[i].NextActionAt)
			//	}
			//}
			sim.pendingActions = append(sim.pendingActions, pa)
			copy(sim.pendingActions[index+2:], sim.pendingActions[index+1:])
			sim.pendingActions[index+1] = pa
			return
		}
	}
	//if sim.Log != nil {
	//	sim.Log("Adding action at end for time %s", pa.NextActionAt)
	//}
	sim.pendingActions = append(sim.pendingActions, pa)
}

func (sim *Simulation) RegisterExecutePhaseCallback(callback func(sim *Simulation, isExecute int32)) {
	sim.executePhaseCallbacks = append(sim.executePhaseCallbacks, callback)
}
func (sim *Simulation) IsExecutePhase20() bool {
	return sim.executePhase <= 20
}
func (sim *Simulation) IsExecutePhase25() bool {
	return sim.executePhase <= 25
}
func (sim *Simulation) IsExecutePhase35() bool {
	return sim.executePhase <= 35
}

func (sim *Simulation) GetRemainingDuration() time.Duration {
	if sim.Encounter.EndFightAtHealth > 0 {
		if !sim.Encounter.DurationIsEstimate || sim.CurrentTime < time.Second*5 {
			return sim.Duration - sim.CurrentTime
		}

		// Estimate time remaining via avg dps
		dps := sim.Encounter.DamageTaken / sim.CurrentTime.Seconds()
		dur := time.Duration((sim.Encounter.EndFightAtHealth-sim.Encounter.DamageTaken)/dps) * time.Second
		return dur
	}
	return sim.Duration - sim.CurrentTime
}

// Returns the percentage of time remaining in the current iteration, as a value from 0-1.
func (sim *Simulation) GetRemainingDurationPercent() float64 {
	if sim.Encounter.EndFightAtHealth > 0 {
		return 1.0 - sim.Encounter.DamageTaken/sim.Encounter.EndFightAtHealth
	}
	return float64(sim.Duration-sim.CurrentTime) / float64(sim.Duration)
}
