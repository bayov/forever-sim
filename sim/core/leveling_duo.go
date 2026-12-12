package core

import (
	"time"

	"github.com/wowsims/classic/sim/core/proto"
)

// A leveling duo (docs/duo_leveling_design.md, phase 1): two players in the session. The lead (the
// raid's first tank) grinds exactly as alone, and the follower follows it and heals it.
//
// The follower isn't in the 2D world (leveling_world.go). It stands with the lead, every heal
// reaches, and no mob ever turns to it, so it never takes damage. Its rotation runs as usual: its
// heals land on the lead, and its attacks go at the lead's target.
//
// Each of us rests on our own (levelingSeat), and the rest_sync option says how the two line up:
// whether the lead waits while the follower drinks, pulls anyway, or eats meanwhile. The follower
// can only sit down out of combat, and it's in combat once it heals or attacks in the lead's fight,
// until the lead leaves combat. While the follower sits it does nothing else, like the lead.
//
// Each kill's XP is split between the living by level (Classic's party split, with no bonus under
// three), so half each at one level. When the lead dies the follower either dies with it (a wipe),
// or gets away and resurrects it (lead_death).
//
// We turn on the encounter's health tracking, so the follower heals as a healer in a healing fight
// does: with its reaction time (Player.reaction_time_ms) and the heals in flight. The lead's deaths
// are still the session's (health.go).

// levelingFollower is the follower's side of a duo.
type levelingFollower struct {
	levelingSeat
	s *levelingSession

	// Sitting to eat or drink, dead in a wipe until the lead's corpse run is over, and in combat:
	// it healed or attacked in the lead's fight.
	sitting, dead, inCombat bool
	sitSince, deadSince     time.Duration
	// Its rotation looked and found nothing to do since the lead was last ready.
	looked bool
	// Resurrection at its level, nil without one, and whether we're waiting to cast it on the lead.
	resurrection *Spell
	raising      bool
	raiseAt      time.Duration
	// What it gives the lead back.
	resurrectHealth, resurrectMana float64

	xp                   float64
	deaths, threatPasses int
	sat, deadTime        time.Duration
	manaStart            float64
	healing, overhealing float64

	agg struct {
		xp, deaths, sat, dead, foods, drinks, eating, drinking float64
		manaSpent, regenCasting, regenNotCasting, drinkMana    float64
		thrillMana, otherMana, healing, overhealing, passes    float64
	}
}

// duoThreat is the threat the lead and the follower have on a mob, and whether the follower's
// passed the lead's yet.
type duoThreat struct {
	lead, follower float64
	passed         bool
}

// How long after the lead dies the follower starts to resurrect it, when lead_death says it does:
// the mobs walk back and the follower gets out of combat.
const duoResurrectAfter = 5 * time.Second

// priestResurrection is Resurrection's ranks (client 71091, SpellEffect; the wiki's ranks): the
// level it comes at and what it gives back. It costs 75% of base mana and takes 10 sec to cast.
var priestResurrection = []struct {
	spellID      int32
	level        int32
	health, mana float64
}{
	{2006, 10, 70, 135},
	{2010, 22, 160, 300},
	{10880, 34, 300, 520},
	{10881, 46, 500, 750},
	{20770, 58, 750, 1000},
}

func newLevelingFollower(s *levelingSession, c *Character) *levelingFollower {
	f := &levelingFollower{s: s}
	f.character, f.player = c, &c.Unit
	f.initSeat(s.env, s.level)
	f.registerResurrection()
	s.threat = make([]duoThreat, len(s.mobs))

	// The follower heals as in a healing fight (heal_comm.go). Health hits are still the session's.
	s.env.Encounter.TrackHealth = true

	// A hit on the lead stands the follower up when the lead is low (follower_stand_up_health).
	MakePermanent(s.character.RegisterAura(Aura{
		Label: "Duo Watch",
		OnSpellHitTaken: func(_ *Aura, sim *Simulation, _ *Spell, result *SpellResult) {
			if result.Damage > 0 && f.sitting && s.leadInTrouble() {
				if sim.Log != nil {
					f.player.Log(sim, "Leveling: %s is at %.0f%% health", s.player.Label, 100*s.player.CurrentHealthPercent())
				}
				f.stand(sim)
			}
		},
	}))
	// A heal in the lead's fight puts the follower in combat.
	joinFight := func(sim *Simulation) {
		if s.state == levelingCombat {
			f.joinCombat(sim)
		}
	}
	MakePermanent(c.RegisterAura(Aura{
		Label: "Duo Combat",
		OnHealDealt: func(_ *Aura, sim *Simulation, _ *Spell, _ *SpellResult) {
			joinFight(sim)
		},
		OnPeriodicHealDealt: func(_ *Aura, sim *Simulation, _ *Spell, _ *SpellResult) {
			joinFight(sim)
		},
	}))
	return f
}

// joinCombat: the follower healed or attacked in the lead's fight.
func (f *levelingFollower) joinCombat(sim *Simulation) {
	if f.inCombat {
		return
	}
	f.inCombat = true
	if sim.Log != nil {
		f.player.Log(sim, "Leveling: in combat")
	}
}

// leaveCombat: the lead's fight is over, or the lead died.
func (f *levelingFollower) leaveCombat(sim *Simulation) {
	if !f.inCombat {
		return
	}
	f.inCombat = false
	if sim.Log != nil {
		f.player.Log(sim, "Leveling: out of combat")
	}
}

// registerResurrection gives a priest of level 10 or more its top rank of Resurrection.
func (f *levelingFollower) registerResurrection() {
	if f.character.Class != proto.Class_ClassPriest || !f.player.HasManaBar() {
		return
	}
	for _, rank := range priestResurrection {
		if rank.level > f.s.level {
			break
		}
		f.resurrectHealth, f.resurrectMana = rank.health, rank.mana
		f.resurrection = f.character.RegisterSpell(SpellConfig{
			ActionID:    ActionID{SpellID: rank.spellID},
			SpellSchool: SpellSchoolHoly,
			ProcMask:    ProcMaskEmpty,
			Flags:       SpellFlagHelpful | SpellFlagNoOnCastComplete,
			ManaCost:    ManaCostOptions{BaseCost: 0.75},
			// No global cooldown: the session casts it, when the follower isn't casting.
			Cast: CastConfig{DefaultCast: Cast{CastTime: 10 * time.Second}},
			ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
				f.s.resurrected(sim)
			},
		})
	}
}

func (f *levelingFollower) reset(sim *Simulation) {
	f.resetSeat()
	f.sitting, f.dead, f.inCombat, f.looked, f.raising = false, false, false, false, false
	f.sitSince, f.deadSince = 0, 0
	f.xp, f.deaths, f.threatPasses = 0, 0, 0
	f.sat, f.deadTime = 0, 0
	f.healing, f.overhealing = 0, 0
	f.manaStart = 0
	if f.player.HasManaBar() {
		f.manaStart = f.player.CurrentMana()
	}
	s := f.s
	s.waiting, s.waitSince, s.waited = false, 0, 0
	clear(s.threat)
}

// isFollower is whether the unit is the duo's follower.
func (s *levelingSession) isFollower(unit *Unit) bool {
	return s.follower != nil && unit == s.follower.player
}

// seatOf is the unit's side of resting, nil for anyone but the lead and the follower.
func (s *levelingSession) seatOf(unit *Unit) *levelingSeat {
	if unit == s.player {
		return &s.levelingSeat
	}
	if s.isFollower(unit) {
		return &s.follower.levelingSeat
	}
	return nil
}

// deadFor is whether the unit, the lead or the follower, is dead.
func (s *levelingSession) deadFor(unit *Unit) bool {
	if s.isFollower(unit) {
		return s.follower.dead
	}
	return s.state == levelingDead
}

// blocksCast is whether the session keeps the spell from going: we do nothing while we sit,
// bandage or lie dead, and the follower heals nothing on a dead lead but Resurrection.
func (s *levelingSession) blocksCast(spell *Spell, target *Unit) bool {
	if spell.Unit == s.player {
		return s.sitting()
	}
	if f := s.follower; f != nil && spell.Unit == f.player {
		return f.sitting || f.dead || (target == s.player && s.state == levelingDead && spell != f.resurrection)
	}
	return false
}

// leadInTrouble is whether the lead fights under follower_stand_up_health.
func (s *levelingSession) leadInTrouble() bool {
	return s.state == levelingCombat && s.player.CurrentHealthPercent() < s.opts.followerStandUpHealth
}

// canRest is whether the follower can sit down for this rest now: out of combat, not casting and
// short of it, and not while the lead is low. Waiting for the follower (rest_sync Wait or Eat
// Too), the lead doesn't pull while it sits, so it doesn't sit down in the lead's pull or fight.
func (f *levelingFollower) canRest(sim *Simulation, rest levelingRest) bool {
	s := f.s
	if f.sitting || f.dead || f.inCombat || f.player.IsCasting(sim) || s.leadInTrouble() || !f.needsRest(rest) {
		return false
	}
	fighting := s.state == levelingCombat || s.state == levelingPulling
	return !fighting || s.opts.restSync == proto.LevelingRestSync_RestSyncPullWhileDrinking
}

// sit sits the follower down.
func (f *levelingFollower) sit(sim *Simulation, rest levelingRest) {
	f.sitting, f.sitSince = true, sim.CurrentTime
	f.sitDown(sim, rest)
	if sim.Log != nil {
		f.player.Log(sim, "Leveling: sitting down (eat: %v, drink: %v) at %.0f%% health and %.0f%% mana", rest.eat, rest.drink,
			100*f.player.CurrentHealthPercent(), 100*f.manaPercent())
	}
	f.player.WaitUntil(sim, sim.CurrentTime+time.Second)
	f.s.followerChanged(sim, false)
}

// stand stands the follower up, done or not, and its rotation goes on at once.
func (f *levelingFollower) stand(sim *Simulation) {
	if !f.sitting {
		return
	}
	f.standUp(sim)
	f.sitting = false
	f.sat += sim.CurrentTime - f.sitSince
	f.foodAura.Deactivate(sim)
	f.drinkAura.Deactivate(sim)
	f.player.WaitUntil(sim, sim.CurrentTime)
	f.s.followerChanged(sim, true)
}

// tick is a second of the follower's food and water, and whether anything happened.
func (f *levelingFollower) tick(sim *Simulation, dt time.Duration) bool {
	if !f.sitting {
		return false
	}
	if f.feed(sim, dt) {
		f.stand(sim)
	} else {
		f.player.WaitUntil(sim, sim.CurrentTime+dt)
	}
	return true
}

// onIdle: the follower's rotation looked and did nothing.
func (f *levelingFollower) onIdle(sim *Simulation) {
	if f.sitting || f.dead || f.player.IsCasting(sim) {
		return
	}
	f.looked = true
	f.s.followerChanged(sim, false)
}

// followerChanged: the follower sat down, stood up or went idle, which the lead may be waiting on.
// Standing up from a drink for Resurrection, it casts it.
func (s *levelingSession) followerChanged(sim *Simulation, stood bool) {
	switch {
	case s.state == levelingReady && s.waiting:
		s.after(sim, &s.next, 0, s.leaveReady)
	case s.state == levelingDead && s.follower.raising && stood:
		s.after(sim, &s.next, max(0, s.follower.raiseAt-sim.CurrentTime), s.tryResurrect)
	}
}

// holdsLead is whether the lead, ready to pull, waits on the follower (rest_sync): while it sits,
// and until its rotation has looked once since and found nothing to do, so it can sit down or top
// the lead up first. A follower that keeps casting holds the lead only levelingReadyAtMost.
func (f *levelingFollower) holdsLead(sim *Simulation) bool {
	s := f.s
	if f.dead {
		return true
	}
	if s.opts.restSync == proto.LevelingRestSync_RestSyncPullWhileDrinking {
		return false
	}
	if f.sitting {
		return true
	}
	if sim.CurrentTime-s.stateSince >= levelingReadyAtMost {
		return false
	}
	return !f.looked || f.player.IsCasting(sim)
}

// leaveReady: the lead is ready and done, and searches for the next mob, unless it waits on the
// follower. With rest_sync Eat Too it eats meanwhile.
func (s *levelingSession) leaveReady(sim *Simulation) {
	f := s.follower
	if f == nil || s.state != levelingReady || !f.holdsLead(sim) {
		s.search(sim)
		return
	}
	if !s.waiting {
		s.waiting, s.waitSince = true, sim.CurrentTime
		if sim.Log != nil {
			s.player.Log(sim, "Leveling: waiting on %s", f.player.Label)
		}
	}
	if s.opts.restSync == proto.LevelingRestSync_RestSyncEatToo && f.sitting {
		eat := levelingRest{eat: true, healthUntil: 1}
		if !s.player.IsCasting(sim) && s.needsRest(eat) {
			s.startRest(sim, eat)
		}
	}
}

// endWait: the lead stops waiting on the follower, as it moves on to anything else.
func (s *levelingSession) endWait(sim *Simulation) {
	if s.waiting {
		s.waited += sim.CurrentTime - s.waitSince
		s.waiting = false
	}
}

// followerOnLeadDeath: the lead died. The follower stops what it was doing. In a wipe it dies too
// and comes back with the lead. With lead_death Resurrect it gets away and raises the lead, and
// true says the session waits for that instead of the corpse run.
func (s *levelingSession) followerOnLeadDeath(sim *Simulation) bool {
	f := s.follower
	f.leaveCombat(sim)
	f.stand(sim)
	f.player.InterruptHardcast(sim)
	if s.opts.leadDeath == proto.LevelingLeadDeath_LeadDeathResurrect && f.resurrection != nil && !f.dead {
		f.raising, f.raiseAt = true, sim.CurrentTime+duoResurrectAfter
		s.after(sim, &s.next, duoResurrectAfter, s.tryResurrect)
		return true
	}
	if !f.dead {
		f.dead, f.deadSince = true, sim.CurrentTime
		f.deaths++
		if sim.Log != nil {
			f.player.Log(sim, "Leveling: died with %s", s.player.Label)
		}
		for _, effect := range f.character.levelingDeathEffects {
			effect(sim)
		}
		f.player.WaitUntil(sim, sim.CurrentTime+s.opts.deathPenalty)
	}
	return false
}

// tryResurrect: the follower casts Resurrection on the lead when it can, after drinking for its
// mana if it must.
func (s *levelingSession) tryResurrect(sim *Simulation) {
	f := s.follower
	if s.state != levelingDead || !f.raising || f.sitting {
		return
	}
	spell := f.resurrection
	if cost := spell.Cost.GetCurrentCost(); f.player.CurrentMana() < cost {
		f.sit(sim, levelingRest{drink: true, manaUntil: min(1, (cost+1)/f.player.MaxMana())})
		return
	}
	if f.player.IsCasting(sim) || !spell.Cast(sim, s.player) {
		s.after(sim, &s.next, 100*time.Millisecond, s.tryResurrect)
		return
	}
	if sim.Log != nil {
		f.player.Log(sim, "Leveling: resurrecting %s", s.player.Label)
	}
}

// resurrected: Resurrection landed, and the lead is back with its health and mana.
func (s *levelingSession) resurrected(sim *Simulation) {
	f := s.follower
	if s.state != levelingDead || !f.raising {
		return
	}
	f.raising = false
	p := s.player
	if p.CurrentHealth() < f.resurrectHealth {
		p.GainHealth(sim, f.resurrectHealth-p.CurrentHealth(), s.reviveHealthMetrics)
	}
	if p.HasManaBar() && p.CurrentMana() < f.resurrectMana {
		p.AddMana(sim, f.resurrectMana-p.CurrentMana(), s.reviveManaMetrics)
	}
	p.Metrics.Died = true
	s.campRevive(sim)
	s.ready(sim)
	p.WaitUntil(sim, sim.CurrentTime)
}

// revive: the corpse run of a wipe is over for the follower too.
func (f *levelingFollower) revive(sim *Simulation) {
	if !f.dead {
		return
	}
	f.dead = false
	f.deadTime += sim.CurrentTime - f.deadSince
	p := f.player
	fraction := f.s.opts.reviveFraction
	if p.CurrentHealth() < fraction*p.MaxHealth() {
		p.GainHealth(sim, fraction*p.MaxHealth()-p.CurrentHealth(), f.reviveHealthMetrics)
	}
	if p.HasManaBar() && p.CurrentMana() < fraction*p.MaxMana() {
		p.AddMana(sim, fraction*p.MaxMana()-p.CurrentMana(), f.reviveManaMetrics)
	}
	p.WaitUntil(sim, sim.CurrentTime)
}

// xpShares is each one's share of a kill's XP: Classic's party split by level among the living,
// with no bonus under three players.
func (s *levelingSession) xpShares() (lead, follower float64) {
	f := s.follower
	if f == nil {
		return 1, 0
	}
	leadLevel, followerLevel := float64(s.level), float64(f.player.Level)
	if s.state == levelingDead {
		leadLevel = 0
	}
	if f.dead {
		followerLevel = 0
	}
	sum := leadLevel + followerLevel
	if sum == 0 {
		return 0, 0
	}
	return leadLevel / sum, followerLevel / sum
}

// bookDuoThreat follows the lead's and the follower's threat on each mob, and counts the times
// the follower's passes the lead's by RangedPullRatio: it stands back, so that's when it would
// pull the mob in the game. The mobs still only hit the lead (until the design's phase 5).
func (s *levelingSession) bookDuoThreat(sim *Simulation, unit, target *Unit, threat float64) {
	if target.Type != EnemyUnit || int(target.Index) >= len(s.threat) {
		return
	}
	t := &s.threat[target.Index]
	switch {
	case unit == s.player:
		t.lead += threat
	case unit == s.follower.player:
		t.follower += threat
	default:
		return
	}
	if !t.passed && t.follower > RangedPullRatio*t.lead {
		t.passed = true
		s.follower.threatPasses++
		if sim.Log != nil {
			s.follower.player.Log(sim, "Leveling: would pull %s (%.0f threat, %s has %.0f)", target.Label, t.follower, s.player.Label, t.lead)
		}
	}
}

// onHeal books the follower's healing and overhealing, not its food.
func (f *levelingFollower) onHeal(spell *Spell, amount, overhealing float64) {
	if spell == f.foodSpell || spell == f.bandageSpell {
		return
	}
	f.healing += amount
	f.overhealing += overhealing
}

func (f *levelingFollower) doneIteration(sim *Simulation, partialXP float64) {
	if f.sitting {
		f.sat += sim.CurrentTime - f.sitSince
		f.sitSince = sim.CurrentTime
	}
	if f.dead {
		f.deadTime += sim.CurrentTime - f.deadSince
		f.deadSince = sim.CurrentTime
	}
	a := &f.agg
	a.xp += f.xp + partialXP
	a.deaths += float64(f.deaths)
	a.sat += f.sat.Seconds()
	a.dead += f.deadTime.Seconds()
	a.foods += float64(f.foods)
	a.drinks += float64(f.drinks)
	a.eating += f.eating.Seconds()
	a.drinking += f.drinking.Seconds()
	a.healing += f.healing
	a.overhealing += f.overhealing
	a.passes += float64(f.threatPasses)
	if c := f.character; c.HasManaBar() {
		gain := func(m *ResourceMetrics) float64 {
			if m == nil {
				return 0
			}
			return m.ActualGainForCurrentIteration()
		}
		casting, notCasting := gain(c.manaCastingMetrics), gain(c.manaNotCastingMetrics)
		drinks, thrill := gain(f.drinkMetrics), gain(f.thrillManaMetrics)
		a.manaSpent += c.Metrics.ManaSpent
		a.regenCasting += casting
		a.regenNotCasting += notCasting
		a.drinkMana += drinks
		a.thrillMana += thrill
		a.otherMana += c.Metrics.ManaGained - casting - notCasting - drinks - thrill
	}
}

// metrics is the follower's LevelingMetrics over n sessions of the given length.
func (f *levelingFollower) metrics(n float64, sessionSeconds float64) *proto.LevelingMetrics {
	a := &f.agg
	return &proto.LevelingMetrics{
		Xp:                  a.xp / n,
		XpPerHour:           a.xp / n * 3600 / sessionSeconds,
		Deaths:              a.deaths / n,
		SecondsResting:      a.sat / n,
		SecondsDead:         a.dead / n,
		Food:                a.foods / n,
		Drinks:              a.drinks / n,
		SecondsEating:       a.eating / n,
		SecondsDrinking:     a.drinking / n,
		ManaSpent:           a.manaSpent / n,
		ManaRegenCasting:    a.regenCasting / n,
		ManaRegenNotCasting: a.regenNotCasting / n,
		ManaFromDrinks:      a.drinkMana / n,
		ManaFromThrill:      a.thrillMana / n,
		ManaOther:           a.otherMana / n,
		Healing:             a.healing / n,
		Overhealing:         a.overhealing / n,
		ThreatPasses:        a.passes / n,
	}
}
