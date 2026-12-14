package core

import (
	"strconv"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// A dungeon run replayed from the combat logs (Encounter.dungeon_replay,
// docs/dungeon_healing_design.md).
//
// The logged pulls play in order. Each hit lands on its party member at its logged time from the
// pull's start, as a spell of the encounter's first target that ignores the member's armor,
// resistances and damage taken modifiers (the logged amount already has the real member's), but
// not its shields. The party is the healer we sim and target dummies with a fixed max health for
// the others. A dead member takes no more hits: in the log the mobs moved on to someone else, and
// those hits are in the log already.
//
// A pull lasts its logged length. When it ends, the dead come back at full health, each death
// costing the group DungeonReplay.death_seconds. When the tank dies it's a wipe: the pull ends
// there, everyone comes back at full health and the healer at full mana, the group pays
// wipe_seconds and the time the pull took, and the pull plays again (wipe_retries times at most).
//
// Between pulls comes the logged gap, cut to max_gap_seconds (chain pulling). The healer's
// rotation tops the party up, and once it has nothing to do it sits down to drink below
// drink_below of its mana (restSeat, as a leveling session drinks). When the gap is over the next
// pull starts if the healer has start_mana of its mana. Otherwise the group waits while it drinks,
// and every second of that wait counts against the healer. The healer stands up when a pull
// starts. Health and mana don't come back in the sim for the deaths' and wipes' costs: those are
// only in the score.
//
// The fight ends when the last pull does, so Encounter.duration only has to be long enough.
type dungeonReplay struct {
	env    *Environment
	config *proto.DungeonReplay

	maxGap                    time.Duration // under 0 keeps the logged gaps
	startMana, drinkBelow     float64
	deathSeconds, wipeSeconds float64
	wipeRetries               int

	slots  []*replaySlot
	healer *Character
	seat   restSeat
	mob    *Unit
	// One spell a school (by proto.SpellSchool), for the hits.
	hitSpells    [7]*Spell
	hitAmount    float64
	reviveHealth *ResourceMetrics
	// The rest of the party's heals (ReplayPull.heals).
	othersHealth *ResourceMetrics

	// The iteration.
	pull, tries     int
	pullStart       time.Duration
	inPull, waiting bool
	wiping          bool // the tank died, and the pull ends
	sitting         bool
	waitStart       time.Duration
	hitIndex        int
	healPull        int // the pull whose heals land, -1 for none
	healIndex       int
	healAction      *PendingAction
	next, hitAction *PendingAction
	// The healer's effective healing when the current pull started.
	healedAtStart float64
	tick          *PendingAction
	sitSince      time.Duration

	cur, agg replayTotals
	n        int
	// The healer's effective healing by pull, summed over the iterations.
	pullHealing []float64
	// Each slot's first death in the first iteration, in seconds, or -1.
	firstDeaths []float64
}

type replaySlot struct {
	unit       *Unit
	maxHealth  float64
	tank       bool
	damage     float64
	firstDeath time.Duration
}

// replayTotals is an iteration's numbers, and their sums over the iterations.
type replayTotals struct {
	seconds, inPulls, waited, drinking     float64
	pulls, drinks, deaths, wipes, lowMana  float64
	wipedPullSeconds, manaSpent, manaAtEnd float64
	damage, othersHealing                  float64
	slotDamage                             []float64
}

const replayTick = time.Second

func newDungeonReplay(env *Environment, config *proto.DungeonReplay) *dungeonReplay {
	r := &dungeonReplay{env: env, config: config}
	r.maxGap = DurationFromSeconds(10)
	if config.MaxGapSeconds > 0 {
		r.maxGap = DurationFromSeconds(config.MaxGapSeconds)
	} else if config.MaxGapSeconds < 0 {
		r.maxGap = -1
	}
	r.startMana = orDefault(config.StartMana, 0.8)
	r.drinkBelow = orDefault(config.DrinkBelow, 0.95)
	r.deathSeconds = orDefault(config.DeathSeconds, 60)
	r.wipeSeconds = orDefault(config.WipeSeconds, 180)
	r.wipeRetries = 1
	if config.WipeRetries > 0 {
		r.wipeRetries = int(config.WipeRetries)
	} else if config.WipeRetries < 0 {
		r.wipeRetries = 0
	}
	return r
}

func orDefault(v, def float64) float64 {
	if v == 0 {
		return def
	}
	return v
}

func (r *dungeonReplay) playerAt(raidIndex int32) *Unit {
	for _, unit := range r.env.Raid.AllPlayerUnits {
		if unit.Index == raidIndex {
			return unit
		}
	}
	return nil
}

// initialize finds the party, gives the dummies their health and health bars, and makes the hit
// spells. After the players' own initialization, before they're finalized.
func (r *dungeonReplay) initialize() {
	env := r.env
	if len(env.Encounter.TargetUnits) == 0 {
		panic("a dungeon replay needs a target to deal its hits")
	}
	r.mob = env.Encounter.TargetUnits[0]
	for _, slot := range r.config.Slots {
		unit := r.playerAt(slot.RaidIndex)
		if unit == nil {
			panic("dungeon replay: no player at raid index " + strconv.Itoa(int(slot.RaidIndex)))
		}
		s := &replaySlot{unit: unit, maxHealth: slot.MaxHealth, tank: slot.Tank}
		if dummy, ok := env.Raid.GetPlayerFromUnit(unit).(*TargetDummy); ok {
			c := dummy.GetCharacter()
			c.AddStat(stats.Health, slot.MaxHealth-c.stats[stats.Health])
			c.EnableHealthBar()
			c.trackChanceOfDeath(nil)
		}
		r.slots = append(r.slots, s)
	}
	healer := r.playerAt(r.config.HealerIndex)
	if healer == nil {
		panic("dungeon replay: no healer at raid index " + strconv.Itoa(int(r.config.HealerIndex)))
	}
	r.healer = env.Raid.GetPlayerFromUnit(healer).GetCharacter()
	r.seat = restSeat{character: r.healer, player: &r.healer.Unit}
	r.seat.initSeat(env, r.healer.Level)
	r.reviveHealth = r.healer.NewHealthMetrics(ActionID{SpellID: 2006}) // Resurrection
	r.othersHealth = r.healer.NewHealthMetrics(ActionID{OtherID: proto.OtherAction_OtherActionHealingModel})
	r.pullHealing = make([]float64, len(r.config.Pulls))

	for i := range r.hitSpells {
		r.hitSpells[i] = r.mob.RegisterSpell(SpellConfig{
			ActionID:    ActionID{OtherID: proto.OtherAction_OtherActionDamageTaken, Tag: int32(100 + i)},
			SpellSchool: SpellSchoolFromProto(proto.SpellSchool(i)),
			DefenseType: DefenseTypeMagic,
			ProcMask:    ProcMaskSpellDamage,
			Flags:       SpellFlagNoOnCastComplete | SpellFlagPassiveSpell | SpellFlagIgnoreResists | SpellFlagIgnoreModifiers,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
				spell.CalcAndDealDamage(sim, target, r.hitAmount, spell.OutcomeAlwaysHit)
			},
		})
	}

	r.mob.RegisterResetEffect(func(sim *Simulation) {
		r.reset(sim)
	})
}

func (r *dungeonReplay) reset(sim *Simulation) {
	r.pull, r.tries = 0, 0
	r.inPull, r.waiting, r.sitting, r.wiping = false, false, false, false
	r.next, r.hitAction, r.tick, r.healAction = nil, nil, nil, nil
	r.healPull = -1
	r.seat.resetSeat()
	r.cur = replayTotals{slotDamage: make([]float64, len(r.slots))}
	for _, s := range r.slots {
		s.damage = 0
		s.firstDeath = -1
	}
	r.after(sim, &r.next, 0, r.startPull)
}

func (r *dungeonReplay) after(sim *Simulation, slot **PendingAction, delay time.Duration, fn func(*Simulation)) {
	cancel(sim, slot)
	pa := &PendingAction{NextActionAt: sim.CurrentTime + delay, Priority: ActionPriorityGCD + 1}
	pa.OnAction = func(sim *Simulation) {
		if *slot == pa {
			*slot = nil
		}
		fn(sim)
	}
	*slot = pa
	sim.AddPendingAction(pa)
}

func (r *dungeonReplay) startPull(sim *Simulation) {
	r.standUp(sim)
	r.waiting = false
	r.inPull = true
	r.bookPullHealing()
	r.pullStart = sim.CurrentTime
	r.healedAtStart = r.healerHealing()
	r.hitIndex = 0
	r.cur.pulls++
	cancel(sim, &r.healAction)
	r.healPull, r.healIndex = r.pull, 0
	r.scheduleHeals(sim)
	pull := r.config.Pulls[r.pull]
	if sim.Log != nil {
		r.healer.Log(sim, "Dungeon replay: pull %d of %d (try %d), %d hits over %.1f s, at %.0f%% mana", r.pull+1,
			len(r.config.Pulls), r.tries+1, len(pull.Hits), pull.DurationSeconds, 100*r.healer.CurrentManaPercent())
	}
	r.scheduleHits(sim)
	end := pull.DurationSeconds
	if n := len(pull.Hits); n > 0 {
		end = max(end, pull.Hits[n-1].AtSeconds)
	}
	r.after(sim, &r.next, DurationFromSeconds(end)+time.Millisecond, r.endPull)
}

// scheduleHits wakes up at the next hit's time.
func (r *dungeonReplay) scheduleHits(sim *Simulation) {
	hits := r.config.Pulls[r.pull].Hits
	if r.wiping || r.hitIndex >= len(hits) {
		return
	}
	at := r.pullStart + DurationFromSeconds(hits[r.hitIndex].AtSeconds)
	r.after(sim, &r.hitAction, max(at-sim.CurrentTime, 0), r.landHits)
}

// landHits lands every hit that's due, on the living.
func (r *dungeonReplay) landHits(sim *Simulation) {
	hits := r.config.Pulls[r.pull].Hits
	for r.inPull && !r.wiping && r.hitIndex < len(hits) {
		hit := hits[r.hitIndex]
		if r.pullStart+DurationFromSeconds(hit.AtSeconds) > sim.CurrentTime {
			break
		}
		r.hitIndex++
		if hit.Slot < 0 || int(hit.Slot) >= len(r.slots) || hit.Amount <= 0 {
			continue
		}
		s := r.slots[hit.Slot]
		if s.unit.dead {
			continue
		}
		before := s.unit.CurrentHealth()
		r.hitAmount = hit.Amount
		// More armor on the member than the logged one had (Inspiration) cuts a physical hit by
		// the armor the log implies: a share dr of it mitigated at armor A makes armor m·A leave
		// 1/(1+(m-1)·dr) of what landed, with no need to know the mob's level.
		if m := s.unit.PseudoStats.ArmorMultiplier; m != 1 && hit.School == proto.SpellSchool_SpellSchoolPhysical && hit.PreMitigation > hit.Amount {
			dr := min(1-hit.Amount/hit.PreMitigation, 0.75)
			r.hitAmount = hit.Amount / (1 + (m-1)*dr)
		}
		school := int(hit.School)
		if school < 0 || school >= len(r.hitSpells) {
			school = 0
		}
		r.hitSpells[school].Cast(sim, s.unit)
		taken := before - s.unit.CurrentHealth()
		s.damage += taken
		r.cur.damage += taken
	}
	r.scheduleHits(sim)
}

// onDeath: a party member's health ran out (Character.died). It stops acting and takes no more
// hits or heals until the pull is over.
func (r *dungeonReplay) onDeath(sim *Simulation, unit *Unit) {
	if unit.dead {
		return
	}
	unit.dead = true
	sim.sightEpoch++
	if unit.IsCasting(sim) {
		unit.interruptHardcast(sim)
	}
	if unit == &r.healer.Unit {
		r.standUp(sim)
		r.healer.CancelGCDTimer(sim)
	}
	for _, other := range r.env.Raid.AllUnits {
		if other != unit && other.Hardcast.Target == unit && other.IsCasting(sim) {
			other.interruptHardcast(sim)
		}
	}
	for _, s := range r.slots {
		if s.unit != unit {
			continue
		}
		if s.firstDeath < 0 {
			s.firstDeath = sim.CurrentTime
		}
		// The tank's death is a wipe: the pull ends now.
		if s.tank && r.inPull && !r.wiping {
			r.wiping = true
			cancel(sim, &r.hitAction)
			r.after(sim, &r.next, 0, r.endPull)
		}
	}
	if sim.Log != nil {
		unit.Log(sim, "Dungeon replay: dead")
	}
}

func (r *dungeonReplay) revive(sim *Simulation, unit *Unit) {
	if unit.dead {
		unit.dead = false
		sim.sightEpoch++
		if unit == &r.healer.Unit {
			unit.WaitUntil(sim, sim.CurrentTime)
		}
	}
	if missing := unit.MaxHealth() - unit.CurrentHealth(); missing > 0 {
		unit.GainHealth(sim, missing, r.reviveHealth)
	}
}

func (r *dungeonReplay) endPull(sim *Simulation) {
	cancel(sim, &r.hitAction)
	r.inPull = false
	r.wiping = false
	pull := r.config.Pulls[r.pull]
	length := (sim.CurrentTime - r.pullStart).Seconds()
	r.cur.inPulls += length
	if r.healer.HasManaBar() {
		r.cur.manaAtEnd += r.healer.CurrentManaPercent()
		if r.healer.CurrentManaPercent() < 0.1 {
			r.cur.lowMana++
		}
	}

	wiped := false
	for _, s := range r.slots {
		if s.tank && s.unit.dead {
			wiped = true
		}
	}
	if wiped {
		r.cur.wipes++
		r.cur.wipedPullSeconds += length
		for _, s := range r.slots {
			r.revive(sim, s.unit)
		}
		r.revive(sim, &r.healer.Unit)
		if r.healer.HasManaBar() {
			r.healer.AddMana(sim, r.healer.MaxMana()-r.healer.CurrentMana(), r.seat.reviveManaMetrics)
		}
		if sim.Log != nil {
			r.healer.Log(sim, "Dungeon replay: wipe on pull %d", r.pull+1)
		}
		if r.tries < r.wipeRetries {
			r.tries++
			r.gap(sim, pull.GapBeforeSeconds)
			return
		}
	} else {
		for _, s := range r.slots {
			if s.unit.dead {
				r.cur.deaths++
				r.revive(sim, s.unit)
			}
		}
		if r.healer.dead {
			r.cur.deaths++
			r.revive(sim, &r.healer.Unit)
		}
	}

	r.pull++
	r.tries = 0
	if r.pull >= len(r.config.Pulls) {
		r.finish(sim)
		return
	}
	r.gap(sim, r.config.Pulls[r.pull].GapBeforeSeconds)
}

// gap is the time between pulls: the logged one, at most maxGap.
func (r *dungeonReplay) gap(sim *Simulation, logged float64) {
	d := DurationFromSeconds(max(logged, 0))
	if r.maxGap >= 0 {
		d = min(d, r.maxGap)
	}
	r.after(sim, &r.next, d, r.gapOver)
	r.startTicks(sim)
}

// gapOver: the next pull starts if the healer has the mana for it, or the group waits.
func (r *dungeonReplay) gapOver(sim *Simulation) {
	if r.readyToPull() {
		r.startPull(sim)
		return
	}
	r.waiting = true
	r.waitStart = sim.CurrentTime
	if sim.Log != nil {
		r.healer.Log(sim, "Dungeon replay: waiting on the healer's mana (%.0f%%)", 100*r.healer.CurrentManaPercent())
	}
	r.trySit(sim)
}

func (r *dungeonReplay) readyToPull() bool {
	return r.healer.dead || !r.healer.HasManaBar() || r.healer.CurrentManaPercent() >= r.startMana
}

// startTicks runs the second-by-second tick of a gap: the food and water, and the wait.
func (r *dungeonReplay) startTicks(sim *Simulation) {
	if r.tick != nil {
		return
	}
	r.tick = StartPeriodicAction(sim, PeriodicActionOptions{
		Period:   replayTick,
		Priority: ActionPriorityGCD + 1,
		OnAction: func(sim *Simulation) {
			if r.inPull {
				r.tick.Cancel(sim)
				r.tick = nil
				return
			}
			r.onTick(sim)
		},
	})
}

func (r *dungeonReplay) onTick(sim *Simulation) {
	if r.sitting {
		if r.seat.feed(sim, replayTick) {
			r.standUp(sim)
		} else {
			r.busy(sim, replayTick)
		}
	}
	if !r.waiting {
		return
	}
	if r.readyToPull() || sim.CurrentTime-r.waitStart >= replayMaxWait {
		r.cancelWait(sim)
		r.startPull(sim)
		return
	}
	r.trySit(sim)
}

// A group never waits longer than this on one gap.
const replayMaxWait = 10 * time.Minute

func (r *dungeonReplay) cancelWait(sim *Simulation) {
	if r.waiting {
		r.cur.waited += (sim.CurrentTime - r.waitStart).Seconds()
		r.waiting = false
	}
	cancel(sim, &r.next)
}

// trySit sits the healer down to drink to full, if it can: between pulls, alive, not casting.
// While the group waits on it, it stops a cast to sit down.
func (r *dungeonReplay) trySit(sim *Simulation) {
	h := r.healer
	if r.sitting || r.inPull || h.dead || !h.HasManaBar() || h.CurrentManaPercent() >= 1 {
		return
	}
	if h.IsCasting(sim) {
		if !r.waiting {
			return
		}
		h.interruptHardcast(sim)
	}
	r.sitting = true
	r.sitSince = sim.CurrentTime
	r.seat.sitDown(sim, restGoal{drink: true, manaUntil: 1})
	if r.seat.drinkLeft > 0 {
		r.cur.drinks++
	}
	if sim.Log != nil {
		h.Log(sim, "Dungeon replay: sitting down to drink at %.0f%% mana", 100*h.CurrentManaPercent())
	}
	r.busy(sim, replayTick)
}

func (r *dungeonReplay) busy(sim *Simulation, d time.Duration) {
	r.healer.WaitUntil(sim, sim.CurrentTime+d)
}

func (r *dungeonReplay) standUp(sim *Simulation) {
	if !r.sitting {
		return
	}
	r.sitting = false
	r.cur.drinking += (sim.CurrentTime - r.sitSince).Seconds()
	r.seat.standUp(sim)
	if !r.healer.dead {
		r.healer.WaitUntil(sim, sim.CurrentTime)
	}
}

// onRotationIdle: the healer's rotation looked and found nothing to do. In a gap, below
// drink_below, it sits down to drink.
func (r *dungeonReplay) onRotationIdle(sim *Simulation, unit *Unit) {
	if unit != &r.healer.Unit || r.inPull || r.sitting || !unit.HasManaBar() {
		return
	}
	if r.waiting || unit.CurrentManaPercent() < r.drinkBelow {
		r.trySit(sim)
	}
}

// finish ends the fight with the last pull.
func (r *dungeonReplay) finish(sim *Simulation) {
	cancel(sim, &r.next)
	cancel(sim, &r.healAction)
	r.bookPullHealing()
	r.healPull = -1
	if r.tick != nil {
		r.tick.Cancel(sim)
		r.tick = nil
	}
	r.standUp(sim)
	sim.Duration = sim.CurrentTime
	sim.endOfCombatDuration = sim.CurrentTime
}

func (r *dungeonReplay) doneIteration(sim *Simulation) {
	if r.waiting {
		r.cur.waited += (sim.CurrentTime - r.waitStart).Seconds()
	}
	r.standUp(sim)
	r.bookPullHealing()
	c := &r.cur
	c.seconds = sim.CurrentTime.Seconds()
	c.manaSpent = r.healer.Metrics.ManaSpent
	for i, s := range r.slots {
		c.slotDamage[i] = s.damage
	}
	a := &r.agg
	if a.slotDamage == nil {
		a.slotDamage = make([]float64, len(r.slots))
		for _, s := range r.slots {
			firstDeath := -1.0
			if s.firstDeath >= 0 {
				firstDeath = s.firstDeath.Seconds()
			}
			r.firstDeaths = append(r.firstDeaths, firstDeath)
		}
	}
	a.seconds += c.seconds
	a.inPulls += c.inPulls
	a.waited += c.waited
	a.drinking += c.drinking
	a.pulls += c.pulls
	a.drinks += c.drinks
	a.deaths += c.deaths
	a.wipes += c.wipes
	a.lowMana += c.lowMana
	a.wipedPullSeconds += c.wipedPullSeconds
	a.manaSpent += c.manaSpent
	a.manaAtEnd += c.manaAtEnd
	a.damage += c.damage
	a.othersHealing += c.othersHealing
	for i := range a.slotDamage {
		a.slotDamage[i] += c.slotDamage[i]
	}
	r.n++
}

func (r *dungeonReplay) metrics() *proto.DungeonReplayMetrics {
	if r.n == 0 {
		return &proto.DungeonReplayMetrics{}
	}
	a := &r.agg
	n := float64(r.n)
	lost := (a.waited + a.deaths*r.deathSeconds + a.wipes*r.wipeSeconds + a.wipedPullSeconds) / n
	run := a.seconds/n + (a.deaths*r.deathSeconds+a.wipes*r.wipeSeconds)/n
	m := &proto.DungeonReplayMetrics{
		SecondsLost:     lost,
		Seconds:         a.seconds / n,
		SecondsInPulls:  a.inPulls / n,
		SecondsWaited:   a.waited / n,
		SecondsDrinking: a.drinking / n,
		Pulls:           a.pulls / n,
		Drinks:          a.drinks / n,
		Deaths:          a.deaths / n,
		Wipes:           a.wipes / n,
		LowManaPulls:    a.lowMana / n,
		ManaSpent:       a.manaSpent / n,
		DamageTaken:     a.damage / n,
		OthersHealing:   a.othersHealing / n,
		SlotFirstDeath:  r.firstDeaths,
	}
	if run > 0 {
		m.SecondsLostPerHour = lost * 3600 / run
	}
	if a.pulls > 0 {
		m.ManaAtPullEnd = a.manaAtEnd / a.pulls
	}
	for _, d := range a.slotDamage {
		m.SlotDamageTaken = append(m.SlotDamageTaken, d/n)
	}
	for _, h := range r.pullHealing {
		m.PullHealing = append(m.PullHealing, h/n)
	}
	return m
}

// healerHealing is the healer's effective healing so far this iteration, its shields' absorbs
// included (absorb.go books them as healing as they absorb).
func (r *dungeonReplay) healerHealing() float64 {
	total := 0.0
	for _, spell := range r.healer.Spellbook {
		for i := range spell.metrics {
			total += spell.metrics[i].TotalHealing - spell.metrics[i].TotalOverhealing
		}
	}
	return total
}

// bookPullHealing books the healer's healing since the last pull started to that pull.
func (r *dungeonReplay) bookPullHealing() {
	if r.cur.pulls == 0 || r.healPull < 0 {
		return
	}
	r.pullHealing[r.healPull] += r.healerHealing() - r.healedAtStart
	r.healedAtStart = r.healerHealing()
}

// scheduleHeals wakes up at the next of the rest of the party's heals.
func (r *dungeonReplay) scheduleHeals(sim *Simulation) {
	if r.healPull < 0 {
		return
	}
	heals := r.config.Pulls[r.healPull].Heals
	if r.healIndex >= len(heals) {
		return
	}
	at := r.pullStart + DurationFromSeconds(heals[r.healIndex].AtSeconds)
	r.after(sim, &r.healAction, max(at-sim.CurrentTime, 0), r.landHeals)
}

// landHeals lands every heal of the rest of the party that's due, on the living, as effective
// healing (what they healed in the log).
func (r *dungeonReplay) landHeals(sim *Simulation) {
	heals := r.config.Pulls[r.healPull].Heals
	for r.healIndex < len(heals) {
		heal := heals[r.healIndex]
		if r.pullStart+DurationFromSeconds(heal.AtSeconds) > sim.CurrentTime {
			break
		}
		r.healIndex++
		if heal.Slot < 0 || int(heal.Slot) >= len(r.slots) || heal.Amount <= 0 {
			continue
		}
		u := r.slots[heal.Slot].unit
		if u.dead {
			continue
		}
		amount := min(heal.Amount, u.MaxHealth()-u.CurrentHealth())
		if amount > 0 {
			u.GainHealth(sim, amount, r.othersHealth)
			r.cur.othersHealing += amount
		}
	}
	r.scheduleHeals(sim)
}
