package core

import (
	"slices"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
)

type EnvironmentState int

const (
	Created EnvironmentState = iota
	Constructed
	Initialized
	Finalized
)

// Callback for doing something after finalization.
type PostFinalizeEffect func()

// Callback for doing something on prepull.
type PrepullAction struct {
	DoAt   time.Duration
	Action func(*Simulation)
}

type Environment struct {
	State EnvironmentState

	// Which set of rules the sim is running under. Read during the build phases as
	// well as during the sim, so it lives here rather than only on Simulation.
	Ruleset proto.Ruleset

	// Whether stats are currently being measured. Used to disable some validation
	// checks which are otherwise helpful.
	MeasuringStats bool

	Raid      *Raid
	Encounter Encounter
	AllUnits  []*Unit

	BaseDuration      time.Duration // base duration
	DurationVariation time.Duration // variation per duration
	// The length's 10th, 50th and 90th percentiles (Encounter.duration_quantiles), nil for base ± variation.
	DurationQuantiles []float64

	// Each target's Judgement of the Crusader, which every paladin shares (debuffs.go).
	judgementsOfTheCrusader map[*Unit]*judgementOfTheCrusader
	// And each target's Judgement of Wisdom, once a paladin can judge it.
	judgementsOfWisdom map[*Unit]*judgementOfWisdom

	// Effects to invoke when the Env is finalized.
	preFinalizeEffects  []PostFinalizeEffect
	postFinalizeEffects []PostFinalizeEffect

	prepullActions []PrepullAction

	// The raid's tanks (Raid.tanks), in order. A missing player leaves a nil.
	RaidTanks []*Unit

	// The holder's threat on a boss that swaps tanks, for the scored tank's SafeDPS
	// (tank_swap_threat.go). Nil without a swap or a scored tank.
	swapThreat *swapThreat
	// The virtual second tank of a tank score's swap boss (tank_swap_partner.go), nil without one.
	swapPartner *swapPartner
	// How the partner takes each raid damage spell the scored tank takes; partnerTape when absent.
	partnerKinds map[*Spell]partnerKind

	// The bosses melee nobody now: a gap between the logs' stretches (player_death.go).
	swapGap map[*Unit]bool

	// The simulation running in this environment, for what reads the time without being handed it
	// (heal_comm.go). Set as each iteration starts.
	sim *Simulation
}

func NewEnvironment(raidProto *proto.Raid, encounterProto *proto.Encounter, ruleset proto.Ruleset, runFakePrepull bool) (*Environment, *proto.RaidStats, *proto.EncounterStats) {
	env := &Environment{
		State:   Created,
		Ruleset: ruleset,
	}

	raidProto = prepareLevelingRaid(raidProto, encounterProto)
	encounterProto = prepareLevelingEncounter(raidProto, encounterProto, ruleset)
	env.construct(raidProto, encounterProto)
	raidStats := env.initialize(raidProto, encounterProto)
	env.finalize(raidProto, encounterProto, raidStats, runFakePrepull)

	encounterStats := &proto.EncounterStats{}
	for _, target := range env.Encounter.Targets {
		encounterStats.Targets = append(encounterStats.Targets, &proto.TargetStats{
			Metadata: target.GetMetadata(),
		})
	}

	return env, raidStats, encounterStats
}

// The construction phase.
func (env *Environment) construct(raidProto *proto.Raid, encounterProto *proto.Encounter) {
	env.Encounter = NewEncounter(encounterProto)
	env.BaseDuration = env.Encounter.Duration
	env.DurationVariation = env.Encounter.DurationVariation
	if q := encounterProto.GetDurationQuantiles(); len(q) == 3 && q[1] > 0 && !env.Encounter.DurationIsEstimate {
		env.DurationQuantiles = q
	}
	env.Raid = NewRaid(raidProto)

	env.Raid.updatePlayersAndPets()
	env.Raid.setupThreatCheck(raidProto.ThreatCheck)

	env.AllUnits = append(env.Encounter.TargetUnits, env.Raid.AllUnits...)

	for unitIndex, unit := range env.AllUnits {
		unit.Env = env
		unit.UnitIndex = int32(unitIndex)
		unit.FloorAttributes = env.IsForever()
	}

	for _, unit := range env.Raid.AllUnits {
		unit.CurrentTarget = env.Encounter.TargetUnits[0]
	}

	// In a health fight or a leveling session each target with health dies on its own
	// (target_death.go).
	if env.Encounter.EndFightAtHealth > 0 || encounterProto.Leveling != nil {
		for _, target := range env.Encounter.TargetUnits {
			if target.stats[stats.Health] > 0 {
				target.EnableHealthBar()
			}
		}
	}

	// Apply extra debuffs from raid.
	if raidProto.Debuffs != nil && len(env.Encounter.TargetUnits) > 0 {
		for targetIdx, targetUnit := range env.Encounter.TargetUnits {
			applyDebuffEffects(targetUnit, targetIdx, raidProto.Debuffs, raidProto)
		}
	}

	for _, ref := range raidProto.Tanks {
		env.RaidTanks = append(env.RaidTanks, env.GetUnit(ref, nil))
	}

	// Assign target or target using Tanks field.
	for _, target := range env.Encounter.Targets {
		if target.Index < int32(len(encounterProto.Targets)) {
			targetProto := encounterProto.Targets[target.Index]
			if targetProto.TankIndex >= 0 && targetProto.TankIndex < int32(len(raidProto.Tanks)) {
				raidTargetProto := raidProto.Tanks[targetProto.TankIndex]
				if raidTargetProto != nil {
					raidTarget := env.GetUnit(raidTargetProto, nil)
					if raidTarget != nil {
						target.CurrentTarget = raidTarget
					}
				}
			}
		}
	}

	// A leveling session: every mob in its pool goes for us (leveling.go).
	if encounterProto.Leveling != nil {
		env.Encounter.leveling = newLevelingSession(env, encounterProto)
	}

	// A dungeon replay: logged pulls on the party (dungeon_replay.go).
	if encounterProto.DungeonReplay != nil && encounterProto.Leveling == nil {
		env.Encounter.replay = newDungeonReplay(env, encounterProto.DungeonReplay)
	}

	env.State = Constructed
}

// The initialization phase.
func (env *Environment) initialize(raidProto *proto.Raid, encounterProto *proto.Encounter) *proto.RaidStats {
	for _, target := range env.Encounter.Targets {
		if target.Index < int32(len(encounterProto.Targets)) {
			target.initialize(encounterProto.Targets[target.Index])
		} else {
			target.initialize(nil)
		}
	}

	for _, party := range env.Raid.Parties {
		for _, playerOrPet := range party.PlayersAndPets {
			playerOrPet.GetCharacter().initialize(playerOrPet)
		}
	}

	raidStats := env.Raid.applyCharacterEffects(raidProto)

	for _, party := range env.Raid.Parties {
		for _, playerOrPet := range party.PlayersAndPets {
			playerOrPet.Initialize()
		}
	}

	if env.Encounter.replay != nil {
		env.Encounter.replay.initialize()
	}
	env.registerRaidDamageHits()
	env.registerRaidDamage()
	env.registerTankSwaps()

	env.State = Initialized
	return raidStats
}

// EnvHooks run on every new Environment right before it's finalized, while auras can still be
// registered.
//
// The sim itself never sets any. They are for tools that watch a sim from outside, like
// tools/logcheck, which records every spell result to compare with a combat log. Set them
// before the first sim starts, because nothing guards them against concurrent changes.
var EnvHooks []func(env *Environment)

// The finalization phase.
func (env *Environment) finalize(raidProto *proto.Raid, _ *proto.Encounter, raidStats *proto.RaidStats, runFakePrepull bool) {
	for _, hook := range EnvHooks {
		hook(env)
	}

	for _, finalizeEffect := range env.preFinalizeEffects {
		finalizeEffect()
	}
	env.preFinalizeEffects = nil

	for _, target := range env.Encounter.Targets {
		target.finalize()
		if target.AI != nil {
			target.Rotation = target.newCustomRotation()
		}
	}

	for _, party := range env.Raid.Parties {
		for _, player := range party.Players {
			character := player.GetCharacter()
			character.Finalize()
			for _, pet := range character.Pets {
				pet.Finalize()
				pet.Rotation = pet.newCustomRotation()
			}
		}
	}

	for _, party := range env.Raid.Parties {
		partyProto := raidProto.Parties[party.Index]
		for _, player := range party.Players {
			if _, ok := player.(*TargetDummy); ok {
				continue
			}
			char := player.GetCharacter()
			playerProto := partyProto.Players[char.PartyIndex]
			char.Rotation = char.newAPLRotation(playerProto.Rotation)
		}
	}

	env.setupAttackTables()

	for _, finalizeEffect := range env.postFinalizeEffects {
		finalizeEffect()
	}
	env.postFinalizeEffects = nil

	dumpAuraNames(env) // DASH_NAMES, for the DPS Report
	env.State = Finalized

	slices.SortStableFunc(env.prepullActions, func(a1, a2 PrepullAction) int {
		return int(a1.DoAt - a2.DoAt)
	})

	if runFakePrepull {
		// Runs prepull only, for a single iteration. This lets us detect misconfigured
		// prepull spells (e.g. GCD not available) in APL.
		sim := newSimWithEnv(env, &proto.SimOptions{
			Iterations: 1,
		}, simsignals.CreateSignals())
		sim.reset()
		sim.PrePull()
		sim.Cleanup()
	}

	for _, party := range env.Raid.Parties {
		for _, player := range party.Players {
			character := player.GetCharacter()
			character.FillPlayerStats(raidStats.Parties[party.Index].Players[character.PartyIndex])
		}
	}
}

func (env *Environment) setupAttackTables() {
	raidUnits := env.Raid.AllUnits
	if len(raidUnits) == 0 {
		return
	}

	for _, attacker := range env.AllUnits {
		attacker.AttackTables = make([]map[proto.CastType]*AttackTable, len(env.AllUnits))
		for idx, defender := range env.AllUnits {
			if attacker.AttackTables[idx] == nil {
				attacker.AttackTables[idx] = make(map[proto.CastType]*AttackTable)
			}

			if attacker.Type == PlayerUnit {
				character := env.Raid.GetPlayerFromUnit(attacker).GetCharacter()
				weapons := []*Item{character.GetMHWeapon(), character.GetOHWeapon(), character.GetRangedWeapon()}

				if character.Class == proto.Class_ClassMage || character.Class == proto.Class_ClassPriest || character.Class == proto.Class_ClassWarlock {
					attacker.AttackTables[idx][proto.CastType_CastTypeMainHand] = NewAttackTable(attacker, defender, weapons[0])
					ModNonMeleeAttackTable(attacker.AttackTables[idx][proto.CastType_CastTypeMainHand], attacker, defender, weapons[0])
					// Forever's wand shots roll the ranged weapon table at wand skill (Shoot, wand.go), and
					// so does a weapon proc with the ranged DefenseType, wand or not
					// (itemhelpers.ProcCastType).
					if env.IsForever() {
						attacker.AttackTables[idx][proto.CastType_CastTypeRanged] = NewAttackTable(attacker, defender, weapons[2])
					}
				} else {
					for i, weapon := range weapons {
						var weaponSlot proto.CastType
						switch i {
						case 0:
							weaponSlot = proto.CastType_CastTypeMainHand
						case 1:
							weaponSlot = proto.CastType_CastTypeOffHand
						case 2:
							weaponSlot = proto.CastType_CastTypeRanged
						}
						attacker.AttackTables[idx][weaponSlot] = newWeaponAttackTable(attacker, defender, weapon, character.weaponSkillGaps[weaponSlot])
					}
				}
			} else {
				attacker.AttackTables[idx][proto.CastType_CastTypeMainHand] = NewAttackTable(attacker, defender, nil)
				// A dual wielding boss's off hand swings roll the same table.
				attacker.AttackTables[idx][proto.CastType_CastTypeOffHand] = attacker.AttackTables[idx][proto.CastType_CastTypeMainHand]
			}

			// An enemy player is not a mob, so white hits on it never glance.
			if env.Encounter.PvP && attacker.Type != EnemyUnit && defender.Type == EnemyUnit {
				for _, table := range attacker.AttackTables[idx] {
					table.BaseGlanceChance = 0
				}

				// A boss dodges, parries and blocks 5% of the time each, from its level. An
				// enemy player varies a lot more: a level 30 rogue dodges about 14%, a cloth
				// caster can't parry, and only a shield can block. So when the target has
				// any of its Dodge, Parry or Block stats set (in percent), we use those
				// three in place of the level based chances. A target with none of them
				// set keeps the 5% each.
				dodge, parry, block := defender.stats[stats.Dodge], defender.stats[stats.Parry], defender.stats[stats.Block]
				if dodge != 0 || parry != 0 || block != 0 {
					for _, table := range attacker.AttackTables[idx] {
						table.BaseDodgeChance = dodge / 100
						table.BaseParryChance = parry / 100
						table.BaseBlockChance = block / 100
					}
				}
			}
		}
	}
}

func (env *Environment) IsFinalized() bool {
	return env.State >= Finalized
}

func (env *Environment) reset(sim *Simulation) {
	env.sim = sim
	// Reset primary targets damage taken for tracking health fights.
	env.Encounter.DamageTaken = 0
	env.Encounter.ActiveTargetUnits = append([]*Unit(nil), env.Encounter.TargetUnits...)

	// Targets need to be reset before the raid, so that players can check for
	// the presence of permanent target auras in their Reset handlers.
	for _, target := range env.Encounter.Targets {
		target.Reset(sim)
	}

	env.Raid.reset(sim)

	env.startPvPDowntime(sim)

	if env.Encounter.leveling != nil {
		env.Encounter.leveling.reset(sim)
	}
}

// The maximum possible duration for any iteration.
func (env *Environment) GetMaxDuration() time.Duration {
	if q := env.DurationQuantiles; q != nil {
		return max(env.BaseDuration, DurationFromSeconds(quantileDraw(q, 2.5)))
	}
	return env.BaseDuration + env.DurationVariation
}

// MinFightDuration is the shortest an iteration's drawn length can be: a wide variation around a short
// base can't make a fight of no length or a negative one.
const MinFightDuration = time.Second

// quantileDraw is the length at normal deviate z from its 10th, 50th and 90th percentiles: linear in
// z on each side of the median, so a skewed spread stays skewed, z kept within ±2.5, at 0 or more.
func quantileDraw(q []float64, z float64) float64 {
	z = max(-2.5, min(2.5, z))
	const z90 = 1.2815515655446004
	if z < 0 {
		return max(0, q[1]+z/z90*(q[1]-q[0]))
	}
	return q[1] + z/z90*(q[2]-q[1])
}

func (env *Environment) GetNumTargets() int32 {
	return int32(len(env.Encounter.Targets))
}

func (env *Environment) GetTarget(index int32) *Target {
	return env.Encounter.Targets[index]
}
func (env *Environment) GetTargetUnit(index int32) *Unit {
	return &env.Encounter.Targets[index].Unit
}

// NextTarget is the next living target after target, wrapping around, or target itself when
// no other one is alive. In a leveling session it's the next one an area ability reaches.
func (env *Environment) NextTarget(target *Unit) *Target {
	next := env.Encounter.Targets[target.Index].NextTarget()
	leveling := env.Encounter.leveling
	for &next.Unit != target && (next.dead || (leveling != nil && !leveling.inArea(&next.Unit))) {
		next = next.NextTarget()
	}
	return next
}
func (env *Environment) NextTargetUnit(target *Unit) *Unit {
	return &env.NextTarget(target).Unit
}
func (env *Environment) GetAgentFromUnit(unit *Unit) Agent {
	raidAgent := env.Raid.GetPlayerFromUnit(unit)
	if raidAgent != nil {
		return raidAgent
	}

	for _, target := range env.Encounter.Targets {
		if unit == &target.Unit {
			return target
		}
	}

	return nil
}

func (env *Environment) GetUnit(ref *proto.UnitReference, contextUnit *Unit) *Unit {
	if ref == nil {
		return nil
	}

	switch ref.Type {
	case proto.UnitReference_Player:
		raidIndex := ref.Index
		for _, party := range env.Raid.Parties {
			if party.Index != int(raidIndex/5) {
				continue
			}
			for _, player := range party.Players {
				if player.GetCharacter().Index == raidIndex {
					return &player.GetCharacter().Unit
				}
			}
		}
	case proto.UnitReference_Pet:
		ownerAgent := env.Raid.GetPlayerFromUnit(env.GetUnit(ref.Owner, contextUnit))
		if ownerAgent == nil {
			return nil
		}
		pets := ownerAgent.GetCharacter().PetAgents
		if int(ref.Index) < len(pets) {
			return &pets[ref.Index].GetCharacter().Unit
		} else {
			return nil
		}
	case proto.UnitReference_Target:
		if int(ref.Index) < len(env.Encounter.TargetUnits) {
			return env.Encounter.TargetUnits[ref.Index]
		} else {
			return nil
		}
	case proto.UnitReference_Self:
		return contextUnit
	case proto.UnitReference_Tank:
		if ref.Index >= 0 && int(ref.Index) < len(env.RaidTanks) {
			return env.RaidTanks[ref.Index]
		}
		return nil
	case proto.UnitReference_CurrentTarget:
		if contextUnit == nil {
			return nil
		}
		return contextUnit.CurrentTarget
	}

	return nil
}

// Registers a callback to this Character which will be invoked BEFORE all Units
// are finalized, but after they are all initialized and have other effects applied.
func (env *Environment) RegisterPreFinalizeEffect(preFinalizeEffect PostFinalizeEffect) {
	if env.IsFinalized() {
		panic("Pre-Finalize effects may not be added once finalized!")
	}

	env.preFinalizeEffects = append(env.preFinalizeEffects, preFinalizeEffect)
}

// Registers a callback to this Character which will be invoked AFTER all Units
// are finalized.
func (env *Environment) RegisterPostFinalizeEffect(postFinalizeEffect PostFinalizeEffect) {
	if env.IsFinalized() {
		panic("Post-Finalize effects may not be added once finalized!")
	}

	env.postFinalizeEffects = append(env.postFinalizeEffects, postFinalizeEffect)
}

// Registers a callback to this Unit which will be invoked on the prepull at the specified
// negative time.
func (unit *Unit) RegisterPrepullAction(doAt time.Duration, action func(*Simulation)) {
	env := unit.Env
	if env.IsFinalized() {
		panic("Prepull actions may not be added once finalized!")
	}
	if doAt > 0 {
		panic("Prepull DoAt must not be positive!")
	}

	env.prepullActions = append(env.prepullActions, PrepullAction{
		DoAt:   doAt,
		Action: action,
	})
}

func (env *Environment) PrepullStartTime() time.Duration {
	if !env.IsFinalized() {
		panic("Env not yet finalized")
	}

	if len(env.prepullActions) == 0 {
		return 0
	} else {
		return env.prepullActions[0].DoAt
	}
}
