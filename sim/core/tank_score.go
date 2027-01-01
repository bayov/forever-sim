package core

import (
	"math"
	"sort"

	"github.com/wowsims/classic/sim/core/proto"
)

// The tank score (Player.tank_scoring, docs/tank_sim.md, The optimizer's objective): what the tank
// optimizer weighs, threat against survival.
//
//   - Survival: each iteration's least stand-in HPS the tank lives through. Without
//     Encounter.track_health the damage the tank takes and the stand-in healer's timing don't depend
//     on the healer's HPS, only the heals' sizes do (each is the HPS times the gap since the last).
//     So the iteration's damage and heals are recorded and replayed at any HPS after it ends. The
//     share of iterations whose least HPS is over h is the chance of death at h, and healing needed
//     is a percentile of them (TankScoreSummary). It holds only while nothing the tank does reads
//     its health: a health potion, a defensive at a health share, an APL condition on health.
//   - Threat: SafeDPS, the steady DPS a reference DPS member could do without passing the tank on
//     the boss at any moment. The member starts dps_start seconds after the pull and makes
//     threat_per_damage threat a point of damage, so at time t it has threat_per_damage × DPS ×
//     (t − dps_start), and it passes at pull_ratio times the tank's threat. Threat only grows when
//     it's booked, so the tightest moment is just before a booking or at the end.
type tankScore struct {
	dpsStart        float64
	threatPerDamage float64
	pullRatio       float64

	// The replay, when the tank has the stand-in healer and no healing fight.
	replay        bool
	hps           float64
	streamMetrics *ResourceMetrics
	startHealth   float64
	events        []tankReplayEvent
	// The emergency buttons the replay presses (tank_score_reactive.go), and a replay's state of them.
	buttons     []*tankButton
	buttonState buttonState
	// The school and the blocked amount of the boss's hit being taken now, for damageTaken.
	hitSchool  SpellSchool
	hitBlocked float64

	// This iteration's threat on the boss since the pull, and the lowest SafeDPS so far.
	threat  float64
	safeMin float64

	// The logs' reactive healing (HealingModel.reactive): this iteration's boss swings at the tank
	// and its bleed ticks, which set its state at each stand-in heal, and over the iterations the
	// least scale of the state's rates it lives through and the rates' mean.
	reactive    *proto.ReactiveHealing
	bleeds      map[int32]bool
	swingTimes  []float64
	bleedTimes  []float64
	scale       []float64
	reactiveHps []float64

	// Over the iterations.
	survive  []float64
	safe     DistributionMetrics
	safeEach []float64
}

// tankReplayEvent is damage taken, a heal of a fixed size, or a stand-in heal of units times the
// HPS, each capped at the max health then. Damage carries the max health too: when max health drops
// (Last Stand ending), the live run cuts current health to it (unit.go, processDynamicBonus), so the
// replay does the same before taking the damage.
//
// Damage the boss deals also carries its school and the block taken off it, for the emergency
// buttons' cuts (tank_score_reactive.go); a health cost the tank pays has no school.
type tankReplayEvent struct {
	damage    float64
	heal      float64
	units     float64
	lost      float64 // max health that runs out, and as much health with it (LoseMaxHealth)
	maxHealth float64
	at        float64 // seconds into the fight
	blocked   float64
	school    SpellSchool
}

// setupTankScore gives a tank the boss attacks its score, when the player asks for one. It comes
// after trackChanceOfDeath, which sets up the stand-in healer.
func (character *Character) setupTankScore(scoring *proto.TankScoring, healingModel *proto.HealingModel) {
	if scoring == nil || !character.Metrics.isTanking {
		return
	}
	ts := &tankScore{
		dpsStart:        scoring.DpsStart,
		threatPerDamage: scoring.ThreatPerDamage,
		pullRatio:       scoring.PullRatio,
		safe:            NewDistributionMetrics(),
	}
	if ts.dpsStart == 0 {
		ts.dpsStart = 2
	}
	if ts.threatPerDamage == 0 {
		// 1 threat a point of damage: Forever removed Blessing of Salvation (the October 30 hotfix,
		// and the November 2 notes), which was 0.7.
		ts.threatPerDamage = 1
	}
	if ts.pullRatio == 0 {
		ts.pullRatio = MeleePullRatio
	}
	if healingModel != nil && healingModel.Hps > 0 && character.healingModelMetrics != nil &&
		!character.Env.Encounter.TrackHealth && character.Env.Encounter.leveling == nil {
		ts.replay = true
		ts.hps = healingModel.Hps
		ts.streamMetrics = character.healingModelMetrics
		if r := healingModel.Reactive; r != nil && r.Tanking > 0 && r.Off > 0 {
			ts.setupReactive(character, r)
		}
		ts.setupButtons(character, scoring)
	}
	character.Unit.tankScore = ts
}

// setupReactive records what sets the tank's state for the logs' reactive healing: the boss's
// white swings at it, whatever their outcome, and the ticks of the bleeds.
func (ts *tankScore) setupReactive(character *Character, r *proto.ReactiveHealing) {
	ts.reactive = r
	ts.bleeds = map[int32]bool{}
	for _, id := range r.BleedSpellIds {
		ts.bleeds[id] = true
	}
	character.RegisterAura(Aura{
		Label:    "Tank Score Reactive Healing",
		Duration: NeverExpires,
		OnReset: func(aura *Aura, sim *Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if spell.Unit.Type == EnemyUnit && spell.ActionID.OtherID == proto.OtherAction_OtherActionAttack {
				ts.swingTimes = append(ts.swingTimes, sim.CurrentTime.Seconds())
			}
		},
		OnPeriodicDamageTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if spell.Unit.Type == EnemyUnit && ts.bleeds[spell.ActionID.SpellID] {
				ts.bleedTimes = append(ts.bleedTimes, sim.CurrentTime.Seconds())
			}
		},
	})
}

// near is whether a time in the sorted times is within w seconds of t.
func near(times []float64, t, w float64) bool {
	i := sort.SearchFloat64s(times, t)
	return (i < len(times) && times[i]-t < w) || (i > 0 && t-times[i-1] < w)
}

// reactiveRate is the logs' healing a second in the tank's state at t, as wclcli.py's heal_states
// samples it: tanking when the boss swung at it within 2 s, bleeding when a bleed ticked on it
// within 1 s.
func (ts *tankScore) reactiveRate(t float64) float64 {
	r := ts.reactive
	tanking, bleeding := near(ts.swingTimes, t, 2), near(ts.bleedTimes, t, 1)
	switch {
	case tanking && bleeding && r.TankingBleeding > 0:
		return r.TankingBleeding
	case tanking:
		return r.Tanking
	case bleeding && r.OffBleeding > 0:
		return r.OffBleeding
	}
	return r.Off
}

// atLogsRates turns the iteration's stand-in heals into the logs' rate for the tank's state then
// (their units, the seconds since the last heal, times the rate), so its replay's HPS is a scale k
// of the logs' healing. It returns the rates' mean over the fight, weighed by the seconds.
func (ts *tankScore) atLogsRates() float64 {
	healed, seconds := 0.0, 0.0
	for i := range ts.events {
		e := &ts.events[i]
		if e.units > 0 {
			r := ts.reactiveRate(e.at)
			healed += r * e.units
			seconds += e.units
			e.units *= r
		}
	}
	if seconds <= 0 {
		return 0
	}
	return healed / seconds
}

// readsNoHealth is whether the unit is scored by a tank score's replay, where nothing may read its
// health: the score replays the iteration at other HPS, so a choice made on this run's health
// wouldn't follow (docs/tank_sim.md).
func (unit *Unit) readsNoHealth() bool {
	return unit.tankScore != nil && unit.tankScore.replay
}

func (ts *tankScore) reset() {
	ts.events = ts.events[:0]
	ts.swingTimes = ts.swingTimes[:0]
	ts.bleedTimes = ts.bleedTimes[:0]
	ts.threat = 0
	ts.safeMin = math.Inf(1)
}

// startPull is the health the iteration starts the fight with, after the fight's permanent auras.
func (ts *tankScore) startPull(unit *Unit) {
	ts.startHealth = unit.CurrentHealth()
	ts.startButtons(unit)
}

// bossHit says the damage taken next is a hit of the school with blocked taken off by a block,
// from the boss's spell (trackChanceOfDeath).
func (ts *tankScore) bossHit(spell *Spell, result *SpellResult) {
	ts.hitSchool = spell.SpellSchool
	ts.hitBlocked = 0
	if result.DidBlock() {
		ts.hitBlocked = result.Target.BlockValue()
	}
}

func (ts *tankScore) damageTaken(sim *Simulation, unit *Unit, amount float64) {
	if ts.replay {
		ts.events = append(ts.events, tankReplayEvent{damage: amount, maxHealth: unit.MaxHealth(), at: sim.CurrentTime.Seconds(),
			school: ts.hitSchool, blocked: ts.hitBlocked})
	}
	ts.hitSchool, ts.hitBlocked = 0, 0
}

func (ts *tankScore) healTaken(sim *Simulation, unit *Unit, amount float64, metrics *ResourceMetrics) {
	if !ts.replay {
		return
	}
	at := sim.CurrentTime.Seconds()
	if metrics == ts.streamMetrics {
		ts.events = append(ts.events, tankReplayEvent{units: amount / ts.hps, maxHealth: unit.MaxHealth(), at: at})
	} else {
		ts.events = append(ts.events, tankReplayEvent{heal: amount, maxHealth: unit.MaxHealth(), at: at})
	}
}

func (ts *tankScore) maxHealthLost(sim *Simulation, unit *Unit, amount float64) {
	if ts.replay {
		ts.events = append(ts.events, tankReplayEvent{lost: amount, maxHealth: unit.MaxHealth(), at: sim.CurrentTime.Seconds()})
	}
}

// checkSafe takes the SafeDPS of this moment, with the tank's threat so far.
func (ts *tankScore) checkSafe(t float64) {
	if t > ts.dpsStart {
		ts.safeMin = min(ts.safeMin, ts.pullRatio*ts.threat/(ts.threatPerDamage*(t-ts.dpsStart)))
	}
}

func (ts *tankScore) threatBooked(sim *Simulation, threat float64) {
	ts.checkSafe(sim.CurrentTime.Seconds())
	ts.threat += threat
}

func (ts *tankScore) doneIteration(sim *Simulation) {
	ts.checkSafe(sim.Duration.Seconds())
	if math.IsInf(ts.safeMin, 1) {
		ts.safeMin = 0
	}
	// DistributionMetrics divides by the fight length.
	ts.safe.Total = ts.safeMin * sim.Duration.Seconds()
	ts.safe.doneIteration(sim)
	ts.safeEach = append(ts.safeEach, ts.safeMin)
	switch {
	case ts.replay && ts.reactive != nil:
		ts.reactiveHps = append(ts.reactiveHps, ts.atLogsRates())
		ts.scale = append(ts.scale, ts.leastHps(1))
	case ts.replay:
		ts.survive = append(ts.survive, ts.leastHps(ts.hps))
	}
}

// replayFrom replays the iteration at the HPS from event `from` at health h0: whether the tank's health
// stays over 0, and the last point before any death where its health was set to the max health (the
// event after it and the health then). Health at every event only grows with the HPS, so any higher
// HPS is capped at that point too and its replay can start there with the same state, bit for bit.
// A hit taken at full health is such a point only when the tank lives through it: a one-shot from
// full kills at every HPS, so a restart after it would skip the death and let a higher HPS live.
func (ts *tankScore) replayFrom(hps float64, from int, h0 float64) (bool, int, float64) {
	health := h0
	at, ah := from, h0
	for i := from; i < len(ts.events); i++ {
		e := &ts.events[i]
		switch {
		case e.damage > 0:
			if health >= e.maxHealth {
				health = e.maxHealth - e.damage
				if health > 0 {
					at, ah = i+1, health
				}
			} else {
				health -= e.damage
			}
			if health <= 0 {
				return false, at, ah
			}
		case e.units > 0:
			if v := health + hps*e.units; v >= e.maxHealth {
				health = e.maxHealth
				at, ah = i+1, health
			} else {
				health = v
			}
		case e.heal > 0:
			if v := health + e.heal; v >= e.maxHealth {
				health = e.maxHealth
				at, ah = i+1, health
			} else {
				health = v
			}
		case e.lost > 0:
			health = afterMaxHealthLoss(health, e.lost)
		}
	}
	return true, at, ah
}

func (ts *tankScore) lives(hps float64) bool {
	ok, _, _ := ts.replay1(hps, 0, ts.startHealth)
	return ok
}

// replay1 is replayFrom, or with emergency buttons a replay from the pull that gives no restart
// point (tank_score_reactive.go).
func (ts *tankScore) replay1(hps float64, from int, h0 float64) (bool, int, float64) {
	if len(ts.buttons) > 0 {
		return ts.replayButtons(hps), 0, ts.startHealth
	}
	return ts.replayFrom(hps, from, h0)
}

// leastHps is the least stand-in HPS the iteration lives through (with the logs' rates, the least
// scale of them), to a millionth, +Inf when every heal topping the tank off still isn't enough. The
// search starts its doubling from guess.
func (ts *tankScore) leastHps(guess float64) float64 {
	ok, from, h0 := ts.replay1(0, 0, ts.startHealth)
	if ok {
		return 0
	}
	if ok, _, _ := ts.replay1(math.Inf(1), from, h0); !ok {
		return math.Inf(1)
	}
	lo, hi := 0.0, max(guess, 1e-3)
	for {
		ok, f, h := ts.replay1(hi, from, h0)
		if ok {
			break
		}
		lo, hi, from, h0 = hi, 2*hi, f, h
	}
	for hi-lo > 1e-6*hi {
		mid := (lo + hi) / 2
		if ok, f, h := ts.replay1(mid, from, h0); ok {
			hi = mid
		} else {
			lo, from, h0 = mid, f, h
		}
	}
	return hi
}

func (ts *tankScore) toProto() *proto.TankScore {
	return &proto.TankScore{
		SurviveHps:  append([]float64(nil), ts.survive...),
		SafeDps:     ts.safe.ToProto(),
		SafeDpsEach: append([]float64(nil), ts.safeEach...),

		SurviveScale: append([]float64(nil), ts.scale...),
		ReactiveHps:  append([]float64(nil), ts.reactiveHps...),
	}
}

// TankScoreSummary is healing needed, the stand-in HPS at which the tank dies in at most death of
// the iterations, with its standard error from the order statistics, and the death floor, the
// share no healing saves. Healing needed is -1 when the floor is over death.
func TankScoreSummary(score *proto.TankScore, death float64) (needed, stdErr, floor float64) {
	values := append([]float64(nil), score.GetSurviveHps()...)
	n := len(values)
	if n == 0 {
		return 0, 0, 0
	}
	sort.Float64s(values)
	for _, v := range values {
		if math.IsInf(v, 1) {
			floor++
		}
	}
	floor /= float64(n)
	if floor > death {
		return -1, 0, floor
	}
	// The (1 − death) quantile, and the order statistics 1.96 binomial standard errors either side
	// for its 95% interval.
	at := func(k float64) float64 {
		i := int(math.Ceil(k)) - 1
		return values[max(0, min(n-1, i))]
	}
	q := (1 - death) * float64(n)
	needed = at(q)
	spread := 1.96 * math.Sqrt(float64(n)*death*(1-death))
	stdErr = (at(q+spread) - at(q-spread)) / (2 * 1.96)
	return needed, stdErr, floor
}
