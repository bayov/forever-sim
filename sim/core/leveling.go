package core

import (
	"fmt"
	"math"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
	googleProto "google.golang.org/protobuf/proto"
)

// A grinding session (Encounter.leveling, docs/leveling_sim.md): instead of one fight, we
// find a mob, pull it, maybe chain pull more, kill them, recover, and go again until the
// session ends. The score is how many mobs we kill.
//
// The mobs come from a pool built with the sim: max pack size normal mobs (the mob table,
// mob_stats.go) at each level of the spread, all of one creature type. A mob's level and type
// are fixed when the sim is built, because its attack tables and the talents and items that
// read its type are. A dead mob goes back to the pool and comes again in a later pull, with
// full health and its permanent auras back.
//
// Where things are: we, the mobs and our totems have positions on a 2D plane
// (leveling_world.go).
//
// One loop runs the session:
//   - Searching: we run around for a random 0 to 10 sec (search_min / search_max), so we
//     can't hard cast, and find a mob standing 10 to 40 yards away (found_min / found_max).
//     One that close to its aggro radius notices us at once.
//   - Pulling: the mob waits there, as our target and the rotation's Pull Target. A spell
//     that attacks it pulls it when it lands, and spells only reach it within their range
//     (Spell.MaxRange). The rotation can walk toward it (Walk To Pull Target). When it hasn't
//     pulled it, isn't casting and hasn't moved for a second, we walk up to it until it
//     notices us (a face pull). The rotation can still pull it on the way with an instant.
//   - Combat: a pulled mob runs at us at its level's speed, following us if we move. We can
//     cast at it on the way, but it can't hit us and we can't reach it in melee until it's
//     here. Its first swing comes at a random point of its swing timer. The rotation decides
//     whether to look for another mob (Look For Mob), and whether to run around for it with
//     the mobs on us following, when only instants and melee go out (0 to 3 sec), or stand
//     and keep fighting while we look (0 to 5 sec). It pulls what we find the same ways, or
//     leaves it for our next pull.
//   - When the last one dies, we're out of combat and ready (leveling_rest.go): the rotation
//     can bandage, sit to eat and drink, heal or buff. Once it has nothing to do, the mob we
//     found while fighting if there is one, or a new search.
//   - Death: the mobs on us leave, and after the corpse run we come back with part of our
//     health and mana and search again.
//
// Out of combat we regen health from Spirit (outOfCombatHealthRegen), a third more sitting,
// and mana goes on as in combat (the five-second rule). While no mob is on us the rotation can cast what helps us
// (buffs, shields, heals), but nothing harmful except at the mob it pulls.
type levelingSession struct {
	env  *Environment
	opts levelingOptions

	// The player who grinds, the lead of a duo: its character, unit and rest (leveling_rest.go).
	levelingSeat
	level int32
	// The one who follows the lead and heals it in a duo (leveling_duo.go), nil alone.
	follower *levelingFollower

	// The pool by level, and each target's state and position by Target.Index.
	pool   map[int32][]*Unit
	levels []int32
	mobs   []levelingMob

	// The mob we found and haven't pulled, out of combat or in.
	found   *Unit
	foundAt time.Duration

	// Where we are (leveling_world.go): our position at posAt, moving at vel yards a sec,
	// toward a goal, and when we last stopped. goalReached ends the walk, proximity is the
	// mob we found noticing us, and chaseTurn turns the mobs running at us while we move.
	pos, vel, goalPoint               Vec2
	goalWithin                        float64
	posAt, stoppedAt                  time.Duration
	goal                              levelingGoal
	goalMob                           *Unit
	goalReached, proximity, chaseTurn *PendingAction

	state      levelingState
	stateSince time.Duration
	seconds    [levelingStateCount]time.Duration

	// How fast the run we're on goes (speedChanged), whether we look ahead on it, and whether
	// the mob's swing being dealt came from behind, which may daze us (leveling_facing.go).
	runSpeed   float64
	runForward bool
	hitBehind  bool
	dazed      *Aura

	// The mob our last spell at a mob went at, for the mobs an area ability reaches around it
	// (inArea).
	areaTarget *Unit

	// The mobs around us when each has its own place (leveling_camp.go), nil otherwise, the
	// next time one of them notices us, whether the mobs next to a pulled one are coming along,
	// and how many dead ones we haven't looted.
	camp    []campMob
	notice  *PendingAction
	linking bool
	toLoot  int

	// How many mobs the current pull has taken, and the session's pulls and mobs pulled.
	pullMobs   int
	pulls      int
	mobsPulled int
	onUs       levelingOnUs
	// How many searches and chain searches the session has made, for the random sources'
	// reseed at each, and at the mob each finds (Simulation.reseedWithin).
	searches, chainSearches int
	// In a duo (leveling_duo.go): whether the lead, ready, waits on the follower, since when and
	// for how long this session, and the threat each has on each mob.
	waiting           bool
	waitSince, waited time.Duration
	threat            []duoThreat
	// A pending search, chain search or revive, cancelled when the state moves on.
	next      *PendingAction
	chainNext *PendingAction

	kills, xp float64
	deaths    int
	// The last session's score, mobs on us at the end counted by the share of their health
	// we took, for the iteration picks (lastIteration).
	lastKills float64

	gearRegenMetrics *ResourceMetrics

	// Sums over iterations, for LevelingMetrics.
	agg struct {
		n                                int
		kills, kills2, xp, deaths        float64
		pulls, pulled                    float64
		onUsSeconds, contact, peaks      float64
		combat, resting, searching, dead float64
		foods, drinks, bandages          float64
		eating, drinking, waited         float64
		// Each session's kills, kept only when the sim saves all values (stat weights).
		allKills []float64
	}
}

type levelingState int

const (
	levelingSearching levelingState = iota
	levelingPulling
	levelingCombat
	levelingResting
	levelingBandaging
	levelingDead
	// Out of combat and deciding: the rotation can rest, bandage or buff before we search.
	levelingReady
	levelingStateCount
)

// levelingOptions are the session's options with their defaults filled in.
type levelingOptions struct {
	sessionLength                  time.Duration
	mobLevelOffset, mobSpread      int32
	mobType                        proto.MobType
	armorMultiplier                float64
	maxPack                        int
	searchMin, searchMax           time.Duration
	chainSearchMin, chainSearchMax time.Duration
	// A chain search where we stand and keep fighting (Look For Mob's stand).
	standingSearchMin, standingSearchMax time.Duration
	foundMin, foundMax                   float64
	standingFoundMin, standingFoundMax   float64
	deathPenalty                         time.Duration
	reviveFraction                       float64

	ignoreFacing          bool
	surround, runForward  float64
	campMobs              int
	campOutside           float64
	respawnTime, lootTime time.Duration

	// Heals (leveling_heals.go).
	thrillOfAdventure, krolDokFromLevel int32
	healthRegenPer5                     float64

	// A duo (leveling_duo.go).
	restSync              proto.LevelingRestSync
	leadDeath             proto.LevelingLeadDeath
	followerStandUpHealth float64
}

func resolveLevelingOptions(o *proto.LevelingOptions, level int32) levelingOptions {
	or := func(v, def float64) float64 {
		if v > 0 {
			return v
		}
		return def
	}
	seconds := func(v, def float64) time.Duration { return DurationFromSeconds(or(v, def)) }
	opts := levelingOptions{
		sessionLength:     seconds(o.SessionLength, 1200),
		mobLevelOffset:    o.MobLevelOffset,
		mobSpread:         1,
		mobType:           o.MobType,
		armorMultiplier:   or(o.ArmorMultiplier, 1),
		maxPack:           int(max(o.MaxPackSize, 0)),
		searchMin:         seconds(o.SearchMin, 0),
		searchMax:         seconds(o.SearchMax, 10),
		chainSearchMin:    seconds(o.ChainSearchMin, 0),
		chainSearchMax:    seconds(o.ChainSearchMax, 3),
		standingSearchMin: seconds(o.ChainSearchStandingMin, 0),
		standingSearchMax: seconds(o.ChainSearchStandingMax, 5),
		foundMin:          math.Round(or(o.FoundMin, 10)),
		foundMax:          math.Round(or(o.FoundMax, 40)),
		standingFoundMin:  math.Round(or(o.FoundStandingMin, 20)),
		standingFoundMax:  math.Round(or(o.FoundStandingMax, 60)),
		deathPenalty:      seconds(o.DeathPenalty, 180),
		reviveFraction:    or(o.ReviveFraction, 0.5),
		ignoreFacing:      o.IgnoreFacing,
		surround:          1,
		runForward:        0.5,
		campMobs:          int(max(o.CampMobs, 0)),
		campOutside:       7,
		respawnTime:       seconds(o.Respawn, 300),
		lootTime:          time.Second,

		thrillOfAdventure: o.ThrillOfAdventure,
		krolDokFromLevel:  o.KrolDokSetFromLevel,
		healthRegenPer5:   o.HealthRegenPer5,

		restSync:              o.RestSync,
		leadDeath:             o.LeadDeath,
		followerStandUpHealth: or(o.FollowerStandUpHealth, 0.5),
	}
	if o.CampMobs < 0 {
		camp := usualCampAt(level)
		opts.campMobs, opts.campOutside, opts.respawnTime = camp.mobs, camp.outside, camp.respawn
		opts.respawnTime = seconds(o.Respawn, camp.respawn.Seconds())
	}
	if o.Surround != nil {
		opts.surround = max(*o.Surround, 0)
	}
	if o.RunForward != nil {
		opts.runForward = max(*o.RunForward, 0)
	}
	if o.CampOutsideMobs != nil {
		opts.campOutside = max(*o.CampOutsideMobs, 0)
	}
	if o.LootTime != nil {
		opts.lootTime = DurationFromSeconds(max(*o.LootTime, 0))
	}
	if opts.campMobs > 0 {
		// Looking around is quick, and the walk to the mob is where the time goes.
		opts.searchMax = seconds(o.SearchMax, 1)
		opts.chainSearchMax = seconds(o.ChainSearchMax, 1)
		opts.standingSearchMax = seconds(o.ChainSearchStandingMax, 1)
	}
	if o.MobLevelSpread != nil {
		opts.mobSpread = max(*o.MobLevelSpread, 0)
	}
	if opts.mobType == proto.MobType_MobTypeUnknown {
		opts.mobType = proto.MobType_MobTypeBeast
	}
	if opts.maxPack == 0 {
		opts.maxPack = 5
	}
	opts.foundMax = max(opts.foundMax, opts.foundMin)
	opts.standingFoundMax = max(opts.standingFoundMax, opts.standingFoundMin)
	return opts
}

// farthestFound is the furthest any search finds a mob. We stand that far from our target
// while we have none.
func (opts *levelingOptions) farthestFound() float64 {
	return max(opts.foundMax, opts.standingFoundMax)
}

// levelingPlayerLevel is the level of the raid's first player, the one who grinds.
func levelingPlayerLevel(raidProto *proto.Raid) int32 {
	for _, party := range raidProto.Parties {
		for _, player := range party.Players {
			if player != nil && player.Class != proto.Class_ClassUnknown {
				if player.Level == 0 {
					return CharacterMaxLevel
				}
				return player.Level
			}
		}
	}
	return CharacterMaxLevel
}

// ForeverOutdoorEnemyDamage is how much more damage every outdoor world enemy deals under Forever:
// Blizzard's "WoW Forever Hotfixes - December 1, 2026" (t/2403040), "Damage done by all outdoor
// world enemies increased by 20%", alongside 15 health per Stamina (user ruling 2026-12-03). The
// mob table (mob_stats_auto_gen.go) is the 1.12 world database's, from before it.
const ForeverOutdoorEnemyDamage = 1.2

// prepareLevelingEncounter turns a leveling encounter into one the sim can build: a timed
// fight of the session's length with the mob pool as its targets. Any other encounter comes
// back as it was.
func prepareLevelingEncounter(raidProto *proto.Raid, encounterProto *proto.Encounter, ruleset proto.Ruleset) *proto.Encounter {
	if encounterProto == nil || encounterProto.Leveling == nil {
		return encounterProto
	}
	level := levelingPlayerLevel(raidProto)
	opts := resolveLevelingOptions(encounterProto.Leveling, level)

	prepared := googleProto.Clone(encounterProto).(*proto.Encounter)
	prepared.Duration = opts.sessionLength.Seconds()
	prepared.DurationVariation = 0
	prepared.UseHealth = false
	// Execute phases go by time over the whole encounter, which says nothing about each mob's
	// health in a session, so they never start; and a session isn't a PvP fight.
	prepared.ExecuteProportion_20 = 0
	prepared.ExecuteProportion_25 = 0
	prepared.ExecuteProportion_35 = 0
	prepared.Pvp = false
	prepared.PvpMeleeDowntime = 0
	// The mobs we fight hit us themselves; there is no raid.
	prepared.RaidDamageHitsPerMinute = 0
	prepared.Targets = nil
	for _, mobLevel := range levelingMobLevels(level, opts) {
		for range opts.maxPack {
			mob := NormalMobTarget(mobLevel, opts.mobType, opts.armorMultiplier)
			if ruleset == proto.Ruleset_RulesetForever {
				mob.MinBaseDamage *= ForeverOutdoorEnemyDamage
			}
			mob.TankIndex = -1 // We tank them all, which newLevelingSession sets.
			prepared.Targets = append(prepared.Targets, mob)
		}
	}
	return prepared
}

// recoveryEnchant is Forever's Enchant Weapon - Recovery, by the game's own enchant ID.
const recoveryEnchant = 8721

// prepareLevelingRaid gives the lead the enchant the session's options ask for. The gear a
// leveling plan finds has no enchants.
//
// Only the lead gets it. Recovery heals on our own melee attacks that are dodged or parried, and
// in a duo the follower is the priest, who never swings its weapon. The options are the lead's.
func prepareLevelingRaid(raidProto *proto.Raid, encounterProto *proto.Encounter) *proto.Raid {
	from := encounterProto.GetLeveling().GetRecoveryFromLevel()
	if from <= 0 || levelingPlayerLevel(raidProto) < from {
		return raidProto
	}
	raid := googleProto.Clone(raidProto).(*proto.Raid)
	lead := levelingLeadProto(raid)
	if lead == nil {
		return raid
	}
	items := lead.GetEquipment().GetItems()
	if len(items) <= int(proto.ItemSlot_ItemSlotMainHand) {
		return raid
	}
	if weapon := items[proto.ItemSlot_ItemSlotMainHand]; weapon.GetId() != 0 && weapon.Enchant == 0 {
		weapon.Enchant = recoveryEnchant
	}
	return raid
}

// levelingLeadProto is the player levelingParty makes the lead: the raid's first tank when it is
// a player, else the first player.
func levelingLeadProto(raid *proto.Raid) *proto.Player {
	var first *proto.Player
	for p, party := range raid.Parties {
		for i, player := range party.Players {
			if player == nil || player.Class == proto.Class_ClassUnknown {
				continue
			}
			if first == nil {
				first = player
			}
			if len(raid.Tanks) > 0 && raid.Tanks[0].GetType() == proto.UnitReference_Player && raid.Tanks[0].Index == int32(p*5+i) {
				return player
			}
		}
	}
	return first
}

// levelingMobLevels are the mob levels of the session: the spread around our level plus the
// offset, kept within the mob table.
func levelingMobLevels(level int32, opts levelingOptions) []int32 {
	center := level + opts.mobLevelOffset
	var levels []int32
	for l := center - opts.mobSpread; l <= center+opts.mobSpread; l++ {
		if l >= 1 && l <= int32(len(normalMobStatsByLevel)) {
			levels = append(levels, l)
		}
	}
	if len(levels) == 0 {
		levels = append(levels, min(max(center, 1), int32(len(normalMobStatsByLevel))))
	}
	return levels
}

// newLevelingSession is built with the environment, once the raid is there.
func newLevelingSession(env *Environment, encounterProto *proto.Encounter) *levelingSession {
	session := &levelingSession{
		env:  env,
		pool: map[int32][]*Unit{},
	}
	lead, follower := levelingParty(env)
	session.character, session.player = lead, &lead.Unit
	// Every mob we attack is in front of us, and we're in front of it, whatever the 2D positions
	// in leveling_world.go say. A player turns and steps a little so the mobs they fight are in
	// front, and we don't sim those small moves. So our attacks can be parried and blocked, and
	// Backstab can't go, even when the In Front of Target setting is off.
	//
	// Some of the mobs' swings at us do come from behind, see leveling_facing.go. Our pets stay
	// behind, see NewPet.
	for _, unit := range env.Raid.AllPlayerUnits {
		unit.PseudoStats.InFrontOfTarget = true
	}
	session.level = session.player.Level
	session.opts = resolveLevelingOptions(encounterProto.Leveling, session.level)
	session.levels = levelingMobLevels(session.level, session.opts)
	session.mobs = make([]levelingMob, len(env.Encounter.Targets))
	for _, target := range env.Encounter.TargetUnits {
		session.pool[target.Level] = append(session.pool[target.Level], target)
		target.CurrentTarget = session.player
	}

	session.initSeat(env, session.level)
	session.registerDaze()
	if follower != nil {
		session.follower = newLevelingFollower(session, follower)
	}
	return session
}

// levelingParty is who grinds: the raid's first tank, or else its first player, and in a duo the
// one other player, who follows it (leveling_duo.go). More than two, or two of different levels,
// the session doesn't sim yet.
func levelingParty(env *Environment) (lead, follower *Character) {
	var players []*Character
	for _, unit := range env.Raid.AllPlayerUnits {
		if agent := env.Raid.GetPlayerFromUnit(unit); agent != nil {
			players = append(players, agent.GetCharacter())
		}
	}
	lead = players[0]
	if len(env.RaidTanks) > 0 && env.RaidTanks[0] != nil {
		for _, c := range players {
			if &c.Unit == env.RaidTanks[0] {
				lead = c
			}
		}
	}
	switch {
	case len(players) > 2:
		panic(fmt.Sprintf("a leveling session takes one player, or two for a duo, not %d", len(players)))
	case len(players) == 2:
		follower = players[0]
		if follower == lead {
			follower = players[1]
		}
		if follower.Level != lead.Level {
			panic(fmt.Sprintf("a leveling duo must be one level, not %d and %d", lead.Level, follower.Level))
		}
	}
	return lead, follower
}

// reset is the start of an iteration, after every unit's own reset: every mob back in the
// pool and none near us. Before the sim's pull at 0, so no mob starts swinging.
func (s *levelingSession) reset(sim *Simulation) {
	enc := &s.env.Encounter
	for _, target := range enc.TargetUnits {
		target.dead = true
		target.enabled = false
		s.mobs[target.Index] = levelingMob{}
	}
	enc.ActiveTargetUnits = nil
	s.found = nil
	s.pos, s.vel, s.posAt, s.stoppedAt = Vec2{}, Vec2{}, 0, 0
	s.goal, s.goalMob, s.goalReached, s.proximity, s.chaseTurn = goalNone, nil, nil, nil, nil
	s.player.MovementHandler.Moving = false
	s.player.DistanceFromTarget = s.opts.farthestFound()

	s.state, s.stateSince = levelingSearching, 0
	s.seconds = [levelingStateCount]time.Duration{}
	s.pullMobs, s.pulls, s.mobsPulled = 0, 0, 0
	s.onUs = levelingOnUs{}
	s.searches, s.chainSearches = 0, 0
	s.kills, s.xp, s.deaths = 0, 0, 0
	s.resetSeat()
	if s.follower != nil {
		s.follower.reset(sim)
	}
	s.next, s.chainNext = nil, nil
	s.areaTarget, s.hitBehind, s.runSpeed, s.runForward = nil, false, 0, false
	s.resetCamp(sim)

	sim.AddPendingAction(&PendingAction{
		NextActionAt: 0,
		Priority:     ActionPriorityPrePull - 1,
		OnAction:     s.search,
	})
	s.startTicks(sim)
}

// levelingStateNames are the states as the "Leveling: now ..." log lines say them, for the
// results' session strip.
var levelingStateNames = [levelingStateCount]string{
	levelingSearching: "searching",
	levelingPulling:   "pulling",
	levelingCombat:    "fighting",
	levelingResting:   "resting",
	levelingBandaging: "bandaging",
	levelingDead:      "dead",
	levelingReady:     "ready",
}

func (s *levelingSession) setState(sim *Simulation, state levelingState) {
	s.endWait(sim)
	s.seconds[s.state] += sim.CurrentTime - s.stateSince
	if sim.Log != nil && (state != s.state || sim.CurrentTime == 0) {
		s.player.Log(sim, "Leveling: now %s", levelingStateNames[state])
	}
	s.state, s.stateSince = state, sim.CurrentTime
	cancel(sim, &s.next)
	// Standing up, or a mob on us, ends the food, water and bandage.
	if state != levelingResting {
		s.foodAura.Deactivate(sim)
		s.drinkAura.Deactivate(sim)
	}
	if state != levelingBandaging {
		s.bandageAura.Deactivate(sim)
	}
}

func cancel(sim *Simulation, pa **PendingAction) {
	if *pa != nil {
		(*pa).Cancel(sim)
		*pa = nil
	}
}

func (s *levelingSession) after(sim *Simulation, slot **PendingAction, delay time.Duration, fn func(*Simulation)) {
	cancel(sim, slot)
	// Before the rotation at the same moment, so it acts on what the session just did.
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

func randomDuration(sim *Simulation, label string, lo, hi time.Duration) time.Duration {
	return lo + time.Duration(sim.RandomFloat(label)*float64(hi-lo))
}

func (s *levelingSession) idleMob(level int32) *Unit {
	for _, mob := range s.pool[level] {
		if s.mobs[mob.Index].state == mobInPool {
			return mob
		}
	}
	for _, l := range s.levels {
		for _, mob := range s.pool[l] {
			if s.mobs[mob.Index].state == mobInPool {
				return mob
			}
		}
	}
	return nil
}

// retarget makes the mob our target, in melee range once it has reached us.
func (s *levelingSession) retarget(sim *Simulation, mob *Unit) {
	s.player.CurrentTarget = mob
	for _, pet := range s.character.Pets {
		pet.CurrentTarget = mob
	}
	if f := s.follower; f != nil {
		f.player.CurrentTarget = mob
	}
	s.setPlayerDistance(sim, s.targetDistance(sim, mob))
}

func (s *levelingSession) setPlayerDistance(sim *Simulation, distance float64) {
	if math.IsInf(distance, 1) {
		distance = s.opts.farthestFound()
	}
	if s.player.DistanceFromTarget == distance {
		return
	}
	s.player.AutoAttacks.CancelAutoSwing(sim)
	s.player.DistanceFromTarget = distance
	s.player.AutoAttacks.EnableAutoSwing(sim)
}

// onMobDeath: a mob we pulled died (killTarget). It counts, our target has moved on to the
// next living one, and when it was the last one we're out of combat.
func (s *levelingSession) onMobDeath(sim *Simulation, mob *Unit) {
	s.kills++
	xp := mobKillXP(s.level, mob.Level)
	if f := s.follower; f != nil {
		lead, follower := s.xpShares()
		s.xp += xp * lead
		f.xp += xp * follower
	} else {
		s.xp += xp
	}
	s.campKilled(sim, mob)
	s.toPool(sim, mob)
	active := s.env.Encounter.ActiveTargetUnits
	if len(active) == 0 {
		cancel(sim, &s.chainNext)
		s.move(sim, goalNone, Vec2{}, 0, nil)
		// killTarget moved our target to the next living mob: the one we found, if there
		// is one, still where it stands, out of reach of a swing.
		if s.found != nil {
			s.retarget(sim, s.found)
		} else {
			s.setPlayerDistance(sim, s.opts.farthestFound())
		}
		// Like in the game, we leave combat a second or two after the last mob dies. Until
		// then we can't eat, drink or bandage, and get no out of combat regen.
		delay := leaveCombatMin + DurationFromSeconds((leaveCombatMax-leaveCombatMin).Seconds()*sim.RandomFloat("Leveling Leave Combat"))
		s.after(sim, &s.next, delay, s.leaveCombat)
		return
	}
	// killTarget moved our target to the next living mob, which may be one that's still on its
	// way while another stands next to us.
	target := s.player.CurrentTarget
	if target == nil || s.mobs[target.Index].state != mobArrived {
		for _, other := range active {
			if s.mobs[other.Index].state == mobArrived {
				target = other
				break
			}
		}
	}
	if target == nil || !s.pulled(target) {
		target = active[0]
	}
	s.retarget(sim, target)
}

// pulled is whether the mob is one we pulled, on its way or on us.
func (s *levelingSession) pulled(mob *Unit) bool {
	state := s.mobs[mob.Index].state
	return mob.Type == EnemyUnit && (state == mobRunning || state == mobArrived)
}

// toPool sends a mob back to the pool.
func (s *levelingSession) toPool(sim *Simulation, mob *Unit) {
	m := &s.mobs[mob.Index]
	if m.arrival != nil {
		m.arrival.Cancel(sim)
	}
	if s.goal == goalMob && s.goalMob == mob {
		s.move(sim, goalNone, Vec2{}, 0, nil)
	}
	s.campReturned(mob)
	if s.threat != nil {
		s.threat[mob.Index] = duoThreat{}
	}
	if m.state == mobArrived {
		s.countOnUs(sim, -1)
	}
	*m = levelingMob{}
	mob.enabled = false
	if s.found == mob {
		s.found = nil
	}
}

// How long after the last mob dies we leave combat.
const (
	leaveCombatMin = time.Second
	leaveCombatMax = 2 * time.Second
)

// leaveCombat: the last mob died a moment ago. When we pulled another one since, we're still
// fighting it.
func (s *levelingSession) leaveCombat(sim *Simulation) {
	if s.state != levelingCombat || len(s.env.Encounter.ActiveTargetUnits) > 0 {
		return
	}
	if sim.Log != nil {
		s.player.Log(sim, "Leveling: out of combat")
	}
	s.outOfCombat(sim)
}

// outOfCombat: the pull is over, and the rotation decides what's next (ready).
func (s *levelingSession) outOfCombat(sim *Simulation) {
	s.ready(sim)
}

// busy keeps the rotation from acting while we sit, bandage or run back as a ghost.
func (s *levelingSession) busy(sim *Simulation, d time.Duration) {
	if s.player.Hardcast.Expires > sim.CurrentTime {
		s.player.interruptHardcast(sim)
	}
	s.player.WaitUntil(sim, sim.CurrentTime+d)
}

// startTicks starts the session's 1 sec tick: health regen out of combat, food, water and
// bandage, and standing up when we're done resting.
func (s *levelingSession) startTicks(sim *Simulation) {
	StartPeriodicAction(sim, PeriodicActionOptions{
		Period: time.Second,
		OnAction: func(sim *Simulation) {
			s.tick(sim, time.Second)
		},
	})
}

func (s *levelingSession) tick(sim *Simulation, dt time.Duration) {
	p := s.player
	seconds := dt.Seconds()
	regen := outOfCombatHealthRegen(s.character.Class, s.level, p.GetStat(stats.Spirit)) * seconds
	if s.character.Race == proto.Race_RaceTroll {
		regen *= trollHealthRegenMultiplier
	}
	healed := false
	switch s.state {
	case levelingSearching, levelingPulling, levelingResting, levelingBandaging:
		if s.state == levelingResting {
			regen *= sittingHealthRegenMultiplier
		}
		healed = s.heal(sim, regen, s.healthMetrics)
	case levelingCombat:
		if s.character.Race == proto.Race_RaceTroll {
			healed = s.heal(sim, regen*trollCombatHealthRegen, s.healthMetrics)
		}
	}
	healed = s.gearRegen(sim, seconds) || healed
	if f := s.follower; f != nil {
		healed = f.tick(sim, dt) || healed
	}

	switch s.state {
	case levelingBandaging, levelingResting:
	default:
		// A tick that heals nothing, like each one in combat, changes nothing.
		if !healed {
			sim.NothingHappened()
		}
	}

	switch s.state {
	case levelingBandaging:
		if s.bandageLeft > 0 {
			s.healTick(sim, s.bandageSpell, s.bandage.amount*seconds/s.bandage.duration.Seconds())
			s.bandageLeft -= dt
		}
	case levelingResting:
		s.restTick(sim, dt)
	}
}

// heal heals us up to our max health, and says whether it healed anything.
func (s *levelingSession) heal(sim *Simulation, amount float64, metrics *ResourceMetrics) bool {
	amount = min(amount, s.player.MaxHealth()-s.player.CurrentHealth())
	if amount > 0 {
		s.player.GainHealth(sim, amount, metrics)
		return true
	}
	return false
}

// onPlayerDeath: the mobs on us leave, and we run back as a ghost.
func (s *levelingSession) onPlayerDeath(sim *Simulation) {
	if s.state == levelingDead {
		return
	}
	s.deaths++
	s.setState(sim, levelingDead)
	cancel(sim, &s.chainNext)
	s.move(sim, goalNone, Vec2{}, 0, nil)
	if sim.Log != nil {
		s.player.Log(sim, "Leveling: died, back in %s", s.opts.deathPenalty)
	}
	for _, effect := range s.character.levelingDeathEffects {
		effect(sim)
	}
	enc := &s.env.Encounter
	for len(enc.ActiveTargetUnits) > 0 {
		s.despawn(sim, enc.ActiveTargetUnits[0])
	}
	if s.found != nil {
		s.despawn(sim, s.found)
	}
	s.setPlayerDistance(sim, s.opts.farthestFound())
	s.busy(sim, s.opts.deathPenalty)
	if s.follower != nil && s.followerOnLeadDeath(sim) {
		return
	}
	s.after(sim, &s.next, s.opts.deathPenalty, s.revive)
}

// despawn sends a mob back to the pool without a kill.
func (s *levelingSession) despawn(sim *Simulation, mob *Unit) {
	if sim.Log != nil {
		s.player.Log(sim, "Leveling: %s left", mob.Label)
	}
	mob.dead = true
	mob.AutoAttacks.CancelAutoSwing(sim)
	mob.auraTracker.expireAll(sim)
	s.env.Encounter.removeActiveTarget(mob)
	s.toPool(sim, mob)
}

func (s *levelingSession) revive(sim *Simulation) {
	p := s.player
	target := s.opts.reviveFraction * p.MaxHealth()
	if p.CurrentHealth() < target {
		p.GainHealth(sim, target-p.CurrentHealth(), s.reviveHealthMetrics)
	}
	if p.HasManaBar() && p.CurrentMana() < s.opts.reviveFraction*p.MaxMana() {
		p.AddMana(sim, s.opts.reviveFraction*p.MaxMana()-p.CurrentMana(), s.reviveManaMetrics)
	}
	p.Metrics.Died = true
	if s.follower != nil {
		s.follower.revive(sim)
	}
	s.campRevive(sim)
	s.ready(sim)
}

// doneIteration adds the session to the totals: the mobs on us at the end count by the share
// of their health we took.
func (s *levelingSession) doneIteration(sim *Simulation) {
	s.seconds[s.state] += sim.CurrentTime - s.stateSince
	s.stateSince = sim.CurrentTime
	s.countOnUs(sim, 0)
	s.endPeak()
	s.endWait(sim)
	kills, xp := s.kills, s.xp
	followerXP := 0.0
	leadShare, followerShare := s.xpShares()
	for _, mob := range s.env.Encounter.ActiveTargetUnits {
		share := 1 - mob.CurrentHealth()/mob.MaxHealth()
		kills += share
		if s.follower != nil {
			xp += share * mobKillXP(s.level, mob.Level) * leadShare
			followerXP += share * mobKillXP(s.level, mob.Level) * followerShare
		} else {
			xp += share * mobKillXP(s.level, mob.Level)
		}
	}
	s.lastKills = kills
	if s.follower != nil {
		s.follower.doneIteration(sim, followerXP)
	}

	a := &s.agg
	a.n++
	a.kills += kills
	a.kills2 += kills * kills
	if sim.Options.SaveAllValues {
		a.allKills = append(a.allKills, kills)
	}
	a.xp += xp
	a.deaths += float64(s.deaths)
	a.pulls += float64(s.pulls)
	a.pulled += float64(s.mobsPulled)
	a.onUsSeconds += s.onUs.mobSeconds
	a.contact += s.onUs.contact
	a.peaks += s.onUs.peaks
	a.combat += s.seconds[levelingCombat].Seconds()
	a.resting += (s.seconds[levelingResting] + s.seconds[levelingBandaging]).Seconds()
	a.searching += (s.seconds[levelingSearching] + s.seconds[levelingPulling] + s.seconds[levelingReady]).Seconds()
	a.foods += float64(s.foods)
	a.drinks += float64(s.drinks)
	a.bandages += float64(s.bandages)
	a.dead += s.seconds[levelingDead].Seconds()
	a.eating += s.eating.Seconds()
	a.drinking += s.drinking.Seconds()
	a.waited += s.waited.Seconds()
}

func (s *levelingSession) metrics() *proto.LevelingMetrics {
	a := &s.agg
	if a.n == 0 {
		return &proto.LevelingMetrics{}
	}
	n := float64(a.n)
	mean := a.kills / n
	m := &proto.LevelingMetrics{
		MobsKilled:       mean,
		MobsKilledStdev:  math.Sqrt(max(a.kills2/n-mean*mean, 0)),
		Xp:               a.xp / n,
		XpPerHour:        a.xp / n * 3600 / s.opts.sessionLength.Seconds(),
		Deaths:           a.deaths / n,
		SecondsInCombat:  a.combat / n,
		SecondsResting:   a.resting / n,
		SecondsSearching: a.searching / n,
		SecondsDead:      a.dead / n,
		Food:             a.foods / n,
		Drinks:           a.drinks / n,
		Bandages:         a.bandages / n,
		SecondsEating:    a.eating / n,
		SecondsDrinking:  a.drinking / n,
		SecondsWaited:    a.waited / n,
		AllKills:         a.allKills,
	}
	if s.follower != nil {
		m.Follower = s.follower.metrics(n, s.opts.sessionLength.Seconds())
	}
	if a.pulls > 0 {
		m.MobsPerPull = a.pulled / a.pulls
		m.PeakMobs = a.peaks / a.pulls
	}
	if a.contact > 0 {
		m.MobsOnUs = a.onUsSeconds / a.contact
	}
	return m
}

// levelingOnUs counts the mobs swinging at us. MobsPerPull counts every mob of a fight, the chain
// pulled ones too, so this is what says how many we fight at once.
type levelingOnUs struct {
	mobs  int
	since time.Duration
	// The most at once this pull, and the sum of that over the pulls before it.
	peak  int
	peaks float64
	// Mobs times seconds, and the seconds with at least one mob on us.
	mobSeconds, contact float64
}

// countOnUs: a mob reached us (1) or left us (-1), and 0 just brings the time up to now.
func (s *levelingSession) countOnUs(sim *Simulation, change int) {
	o := &s.onUs
	seconds := (sim.CurrentTime - o.since).Seconds()
	o.mobSeconds += float64(o.mobs) * seconds
	if o.mobs > 0 {
		o.contact += seconds
	}
	o.since = sim.CurrentTime
	o.mobs += change
	o.peak = max(o.peak, o.mobs)
}

// endPeak: a new pull starts, or the session ends.
func (s *levelingSession) endPeak() {
	s.onUs.peaks += float64(s.onUs.peak)
	s.onUs.peak = s.onUs.mobs
}
