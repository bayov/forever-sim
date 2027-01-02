package core

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

type UnitType int
type SpellRegisteredHandler func(spell *Spell)

const (
	PlayerUnit UnitType = iota
	EnemyUnit
	PetUnit
)

type PowerBarType int

const (
	ManaBar PowerBarType = iota
	EnergyBar
	RageBar
)

type DynamicDamageTakenModifier func(sim *Simulation, spell *Spell, result *SpellResult)

// Unit is an abstraction of a Character/Boss/Pet/etc, containing functionality
// shared by all of them.
type Unit struct {
	Type UnitType

	// Index of this unit with its group.
	//  For Players, this is the 0-indexed raid index (0-24).
	//  For Enemies, this is its enemy index.
	//  For Pets, this is the same as the owner's index.
	Index int32

	// A target that died in a health fight (target_death.go), or a player that died in a
	// healing fight (player_death.go). It takes no more damage and isn't anyone's target.
	// Reset every iteration.
	dead bool

	// The stun a leveling session's mobs take (Stun), nil when nothing stuns them.
	stunAura *Aura

	// The players this one heals (Player.heal_assignment), which its rotation's Most Hurt and
	// Lowest Health pick from (heal_targets.go). Empty is the whole raid.
	healAssignment []*Unit
	// What this healer sees of the raid within one rotation check (heal_sight.go).
	healSight healSight
	// Player.stop_cast_overheal (heal_comm.go).
	stopCastOverheal float64

	// Unique index of this unit among all units in the environment.
	// This is used as the index for attack tables.
	UnitIndex int32

	// Unique label for logging.
	Label string

	Level int32 // Level of Unit, e.g. Bosses are 63.
	// StunImmune: a stun misses this unit whole, its damage included: a raid boss (EV-0088).
	StunImmune bool

	MobType proto.MobType
	// The target's race or creature family (Orc, Ogre, Troll, Dinosaur), for the item effects
	// that only count against some of them, like Blackhand's Breadth's doubled mark on Orcs.
	MobFamily proto.MobFamily
	// UsesMana: the unit has a mana bar, so under Forever its hits on a Rage user give less Rage
	// (ForeverManaAttackerRageFactor). Set for a mob from its target config.
	UsesMana bool

	// CritChanceAgainst holds our extra chance to crit each unit, by its UnitIndex, from a mark
	// we put on it (Blackhand's Breadth). It counts for our melee, ranged and spell hits. It
	// stays empty until a mark goes up (AddCritChanceAgainst), so the crit rolls of everyone
	// else only check its length.
	CritChanceAgainst []float64

	// AbilitiesSkipLevelCritCut: a higher level target takes nothing off the crit of this pet's
	// abilities and spells, only off its white swings' (spell.skipsLevelCritCut). Set on the pets it
	// was measured on, tamed hunter pets and warlock demons under Forever (user ruling 2027-01-02,
	// Forever's Warcraft Logs; each pet kind's numbers are where it is set). The hunter's hawks,
	// guardians and the other classes' pets keep the cut.
	AbilitiesSkipLevelCritCut bool

	// Amount of time it takes for the human agent to react to in-game events.
	// Used by certain APL values and actions.
	ReactionTime time.Duration

	// Amount of time following a post-GCD channel tick, to when the next action can be performed.
	ChannelClipDelay time.Duration

	// How far this unit is from its target(s). Measured in yards, this is used
	// for calculating spell travel time for certain spells.
	StartDistanceFromTarget float64
	DistanceFromTarget      float64

	// Set in a raid with a threat check (threat_check.go).
	aggro *aggroWatch
	// The tank score, for a tank with Player.tank_scoring (tank_score.go).
	tankScore *tankScore
	// Called after each loss of health, for a tank a boss trades by health (tank_swap_stretches.go).
	swapDamaged []func(sim *Simulation, amount float64)
	// Called for each enemy an area channel's cast lands on, under Forever (AreaChannelCastHits).
	areaCastHit []func(sim *Simulation, spell *Spell, target *Unit)

	MovementHandler *MovementHandler

	// Environment in which this Unit exists. This will be nil until after the
	// construction phase.
	Env *Environment

	// Whether this unit is able to perform actions.
	enabled bool

	// Stats this Unit will have at the very start of each Sim iteration.
	// Includes all equipment / buffs / permanent effects but not temporary
	// effects from items / abilities.
	initialStats            stats.Stats
	initialStatsWithoutDeps stats.Stats

	initialPseudoStats stats.PseudoStats

	// Cast speed without any temporary effects.
	initialCastSpeed float64

	// Melee swing speed without any temporary effects.
	initialMeleeSwingSpeed float64

	// Ranged swing speed without any temporary effects.
	initialRangedSwingSpeed float64

	// Provides aura tracking behavior.
	auraTracker

	// Current stats, including temporary effects but not dependencies.
	statsWithoutDeps stats.Stats

	// Current stats, including temporary effects and dependencies.
	stats stats.Stats

	// Provides stat dependency management behavior.
	stats.StatDependencyManager

	PseudoStats stats.PseudoStats

	// The ranged-only hit rating AddBonusRangedHitRating put on the unit's ranged spells, which a
	// Forever hunter's pets inherit too.
	bonusRangedHitRating float64

	currentPowerBar PowerBarType
	healthBar
	manaBar
	rageBar
	energyBar
	focusBar

	// All spells that can be cast by this unit.
	Spellbook                 []*Spell
	spellRegistrationHandlers []SpellRegisteredHandler

	// Pets owned by this Unit.
	PetAgents []PetAgent

	DynamicStatsPets       []*Pet
	DynamicMeleeSpeedPets  []*Pet
	DynamicRangedSpeedPets []*Pet
	DynamicCastSpeedPets   []*Pet

	// AutoAttacks is the manager for auto attack swings.
	// Must be enabled to use, with "EnableAutoAttacks()".
	AutoAttacks AutoAttacks

	// extraAttackBonuses is the attack power main hand extra attacks from each source get for their
	// own hit (SetExtraAttackBonusAP). Kept here, since EnableAutoAttacks replaces AutoAttacks.
	extraAttackBonuses []extraAttackBonus

	Rotation *APLRotation

	// ManualControl stops the rotation from ever acting for this unit, because a player presses
	// every cast by hand (the practice room). A cast that ends still lands. Nothing in a normal
	// sim sets it.
	ManualControl bool

	// Statistics describing the results of the sim.
	Metrics UnitMetrics

	cdTimers []*Timer

	AttackTables                []map[proto.CastType]*AttackTable
	DynamicDamageTakenModifiers []DynamicDamageTakenModifier

	// The shields up on us, oldest first (absorb.go).
	absorbs []*Absorb

	GCD *Timer

	// Used for applying the effect of a hardcast spell when casting finishes.
	// For channeled spells, only Expires is set.
	// No more than one cast may be active at any given time.
	Hardcast Hardcast
	// A swing under Forever lands through a cast that keeps the swing timer and through a channel
	// (WeaponAttack.swing).
	swingingThroughCast   bool
	swingSpellThroughCast *Spell

	// GCD-related PendingActions.
	gcdAction      *PendingAction
	hardcastAction *PendingAction

	// Cached mana return values per tick.
	manaTickWhileCasting    float64
	manaTickWhileNotCasting float64

	CastSpeed float64

	CurrentTarget *Unit
	defaultTarget *Unit

	// The currently-channeled DOT spell, otherwise nil.
	ChanneledDot *Dot
	// Whether a paid channel holds the five second rule to its end, and the rule's end its cost set
	// (mana.go holdFiveSecondRule).
	channelHoldsFSR  bool
	fsrBeforeChannel time.Duration

	// Forever's wand Shoot, nil without one (wand.go).
	wand *Wand
}

// Units can be disabled for several reasons:
//  1. Downtime for temporary pets (e.g. Water Elemental)
//  2. Enemy units in various phases (not yet implemented)
//  3. Dead units (not yet implemented)
func (unit *Unit) IsEnabled() bool {
	return unit.enabled
}

func (unit *Unit) IsActive() bool {
	return unit.IsEnabled() && unit.CurrentHealthPercent() > 0
}

func (unit *Unit) IsOpponent(other *Unit) bool {
	return (unit.Type == EnemyUnit) != (other.Type == EnemyUnit)
}

func (unit *Unit) GetOpponents() []*Unit {
	if unit.Type == EnemyUnit {
		return unit.Env.Raid.AllUnits
	} else {
		return unit.Env.Encounter.ActiveTargetUnits
	}
}

func (unit *Unit) LogLabel() string {
	return "[" + unit.Label + "]"
}

func (unit *Unit) Log(sim *Simulation, message string, vals ...interface{}) {
	sim.Log(unit.LogLabel()+" "+message, vals...)
}

func (unit *Unit) GetInitialStat(stat stats.Stat) float64 {
	return unit.initialStats[stat]
}
func (unit *Unit) GetStats() stats.Stats {
	return unit.stats
}
func (unit *Unit) GetStat(stat stats.Stat) float64 {
	return unit.stats[stat]
}

func (unit *Unit) AddStats(stat stats.Stats) {
	if unit.Env != nil && unit.Env.IsFinalized() {
		panic("Already finalized, use AddStatsDynamic instead!")
	}
	unit.stats = unit.stats.Add(stat)
}
func (unit *Unit) AddStat(stat stats.Stat, amount float64) {
	if unit.Env != nil && unit.Env.IsFinalized() {
		panic("Already finalized, use AddStatDynamic instead!")
	}
	unit.stats[stat] += amount
}

func (unit *Unit) AddResistances(amount float64) {
	unit.AddStats(stats.Stats{
		stats.ArcaneResistance: amount,
		stats.FireResistance:   amount,
		stats.FrostResistance:  amount,
		stats.NatureResistance: amount,
		stats.ShadowResistance: amount,
	})
}

func (unit *Unit) AddDynamicDamageTakenModifier(ddtm DynamicDamageTakenModifier) {
	if unit.Env != nil && unit.Env.IsFinalized() {
		panic("Already finalized, cannot add dynamic damage taken modifier!")
	}
	unit.DynamicDamageTakenModifiers = append(unit.DynamicDamageTakenModifiers, ddtm)
}

func (unit *Unit) AddStatsDynamic(sim *Simulation, bonus stats.Stats) {
	if unit.Env == nil {
		panic("Environment not constructed.")
	} else if !unit.Env.IsFinalized() && !unit.Env.MeasuringStats {
		panic("Not finalized, use AddStats instead!")
	}

	unit.statsWithoutDeps.AddInplace(&bonus)
	if sim != nil {
		sim.sightEpoch++
	}

	if unit.FloorAttributes && unit.Env.IsFinalized() && bonus.HasAttributes() {
		// Dropping the fraction from an attribute depends on the whole value, so we
		// can't convert the change on its own. 7 Strength under Blessing of Kings adds
		// 7 or 8 depending on what the character had before.
		newStats := unit.ApplyStatDependencies(unit.statsWithoutDeps)
		bonus = newStats.Subtract(unit.stats)
		unit.stats = newStats
	} else {
		bonus = unit.ApplyStatDependenciesToBonus(bonus)
		unit.stats.AddInplace(&bonus)
	}

	if sim.Log != nil {
		unit.Log(sim, "Dynamic stat change: %s", bonus.FlatString())
	}

	unit.processDynamicBonus(sim, bonus)
}

func (unit *Unit) AddBuildPhaseStatsDynamic(sim *Simulation, stats stats.Stats) {
	if unit.Env.MeasuringStats && unit.Env.State != Finalized {
		unit.AddStats(stats)
	} else {
		unit.AddStatsDynamic(sim, stats)
	}
}

func (unit *Unit) AddStatDynamic(sim *Simulation, stat stats.Stat, amount float64) {
	bonus := stats.Stats{}
	bonus[stat] = amount
	unit.AddStatsDynamic(sim, bonus)
}

func (unit *Unit) AddBuildPhaseStatDynamic(sim *Simulation, stat stats.Stat, amount float64) {
	if unit.Env.MeasuringStats && unit.Env.State != Finalized {
		unit.AddStat(stat, amount)
	} else {
		unit.AddStatDynamic(sim, stat, amount)
	}
}

func (unit *Unit) AddResistancesDynamic(sim *Simulation, amount float64) {
	unit.AddStatsDynamic(sim, stats.Stats{
		stats.ArcaneResistance: amount,
		stats.FireResistance:   amount,
		stats.FrostResistance:  amount,
		stats.NatureResistance: amount,
		stats.ShadowResistance: amount,
	})
}

func (unit *Unit) processDynamicBonus(sim *Simulation, bonus stats.Stats) {
	if bonus[stats.MP5] != 0 || bonus[stats.Intellect] != 0 || bonus[stats.Spirit] != 0 {
		unit.UpdateManaRegenRates()
	}
	if bonus[stats.MeleeHaste] != 0 {
		unit.AutoAttacks.UpdateSwingTimers(sim)
	}
	if bonus[stats.SpellHaste] != 0 {
		unit.updateCastSpeed()
	}
	// Losing max health (Last Stand ending) takes current health down with it, so the excess
	// neither soaks damage nor books a negative heal (healer_mechanics-20261104-8).
	if bonus[stats.Health] < 0 && unit.currentHealth > unit.MaxHealth() {
		unit.currentHealth = unit.MaxHealth()
	}

	for _, pet := range unit.DynamicStatsPets {
		pet.addOwnerStats(sim, bonus)
	}
}

func (unit *Unit) EnableDynamicStatDep(sim *Simulation, dep *stats.StatDependency) {
	if unit.StatDependencyManager.EnableDynamicStatDep(dep) {
		oldStats := unit.stats
		unit.stats = unit.ApplyStatDependencies(unit.statsWithoutDeps)
		unit.processDynamicBonus(sim, unit.stats.Subtract(oldStats))

		if sim.Log != nil {
			unit.Log(sim, "Dynamic dep enabled (%s): %s", dep.String(), unit.stats.Subtract(oldStats).FlatString())
		}
	}
}
func (unit *Unit) DisableDynamicStatDep(sim *Simulation, dep *stats.StatDependency) {
	if unit.StatDependencyManager.DisableDynamicStatDep(dep) {
		oldStats := unit.stats
		unit.stats = unit.ApplyStatDependencies(unit.statsWithoutDeps)
		unit.processDynamicBonus(sim, unit.stats.Subtract(oldStats))

		if sim.Log != nil {
			unit.Log(sim, "Dynamic dep disabled (%s): %s", dep.String(), unit.stats.Subtract(oldStats).FlatString())
		}
	}
}

func (unit *Unit) EnableBuildPhaseStatDep(sim *Simulation, dep *stats.StatDependency) {
	if unit.Env.MeasuringStats && unit.Env.State != Finalized {
		unit.StatDependencyManager.EnableDynamicStatDep(dep)
	} else {
		unit.EnableDynamicStatDep(sim, dep)
	}
}

func (unit *Unit) DisableBuildPhaseStatDep(sim *Simulation, dep *stats.StatDependency) {
	if unit.Env.MeasuringStats && unit.Env.State != Finalized {
		unit.StatDependencyManager.DisableDynamicStatDep(dep)
	} else {
		unit.DisableDynamicStatDep(sim, dep)
	}
}

// Returns whether the indicates stat is currently modified by a temporary bonus.
func (unit *Unit) HasTemporaryBonusForStat(stat stats.Stat) bool {
	return unit.initialStats[stat] != unit.stats[stat]
}

// Returns if spell casting has any temporary increases active.
func (unit *Unit) HasTemporarySpellCastSpeedIncrease() bool {
	return unit.CastSpeed != unit.initialCastSpeed
}

// Returns if melee swings have any temporary increases active.
func (unit *Unit) HasTemporaryMeleeSwingSpeedIncrease() bool {
	return unit.SwingSpeed() != unit.initialMeleeSwingSpeed
}

// Returns if ranged swings have any temporary increases active.
func (unit *Unit) HasTemporaryRangedSwingSpeedIncrease() bool {
	return unit.RangedSwingSpeed() != unit.initialRangedSwingSpeed
}

func (unit *Unit) IsCasting(sim *Simulation) bool {
	return unit.Hardcast.Expires > sim.CurrentTime
}

func (unit *Unit) IsChanneling(sim *Simulation) bool {
	return unit.ChanneledDot != nil
}

func (unit *Unit) InitialCastSpeed() float64 {
	return unit.initialCastSpeed
}

func (unit *Unit) SpellGCD() time.Duration {
	return max(GCDMin, unit.ApplyCastSpeed(GCDDefault))
}

// Gear and enchant spell haste (the SpellHaste stat) are in CastSpeedMultiplier already
// (Character.applyEquipment), so the stat isn't counted again. It was, which hasted a caster's
// spells twice by its gear's spell haste, as RangedSwingSpeed did Auto Shot (the 2026-12-01
// wowsims/forever sweep).
func (unit *Unit) updateCastSpeed() {
	unit.CastSpeed = 1 / unit.PseudoStats.CastSpeedMultiplier
}

// MultiplyCastSpeed multiplies the unit's cast speed by amount (1 + the percent / 100). Under
// Forever every casting speed effect multiplies with the others, the client's aura 65
// (A_MOD_CASTING_SPEED_NOT_STACK: the haste enchants, the tier 2-pieces' 1%, Berserking, the
// natural flask, Wind Blessed, Spellstone, Nature's Grace, Warchief's Blessing, Mind Quickening)
// too, despite its name. Forever's Warcraft Logs (notes.md, Mage): a 2.0 s Lightning Bolt or Chain
// Heal casts in 2000-2005 ms bare, 1984 with Minor Haste, 1962-1966 with an Arcanum of Rapidity on
// head and legs (4 shamans; no-stack would be 1984) and 1946 with all three (1.01^3; 1984 no-stack),
// as rank 10 Frostbolt reads 2505 / 2479 / 2456 / 2431 ms with none, one, two and three. The
// owner's pets that follow its cast speed (Pet.FollowsOwnerCastSpeed) get each change.
func (unit *Unit) MultiplyCastSpeed(amount float64) {
	unit.PseudoStats.CastSpeedMultiplier *= amount
	unit.updateCastSpeed()

	for _, pet := range unit.DynamicCastSpeedPets {
		pet.dynamicCastSpeedInheritance(amount)
	}
}
func (unit *Unit) ApplyCastSpeed(dur time.Duration) time.Duration {
	return time.Duration(float64(dur) * unit.CastSpeed)
}
func (unit *Unit) ApplyCastSpeedForSpell(dur time.Duration, spell *Spell) time.Duration {
	return time.Duration(float64(dur) * unit.CastSpeed * math.Max(spell.CastTimeMultiplier, 0))
}

func (unit *Unit) SwingSpeed() float64 {
	return unit.PseudoStats.MeleeSpeedMultiplier
}

func (unit *Unit) Armor() float64 {
	return max(unit.PseudoStats.ArmorMultiplier*unit.stats[stats.Armor], 0.0)
}

func (unit *Unit) BlockValue() float64 {
	// Shield block value gained from strength is offset by 1 and independent of the BlockValueMultiplier.
	strengthComponent := max(0., (unit.stats[stats.Strength]*unit.PseudoStats.BlockValuePerStrength)-1.)
	return strengthComponent + unit.PseudoStats.BlockValueMultiplier*unit.stats[stats.BlockValue]
}

func (unit *Unit) ArmorPenetrationPercentage(armorPenRating float64) float64 {
	return max(min(armorPenRating/ArmorPenPerPercentArmor, 100.0)*0.01, 0.0)
}

// The ranged speed, as SwingSpeed is the melee: gear and enchant haste (the MeleeHaste stat) are
// in RangedSpeedMultiplier already (Character.applyEquipment), so the stat isn't counted again.
// It was, which hasted a hunter's Auto Shot twice by its gear (Lone Wolf 35.5 DPS, the 2026-12-01
// wowsims/forever sweep).
func (unit *Unit) RangedSwingSpeed() float64 {
	return unit.PseudoStats.RangedSpeedMultiplier
}

// The ranged speed the unit's auras give it, over its speed at the start of the fight (gear and
// quiver): 1.3 under Quick Shots, 1.3 x 1.4 with Rapid Fire too.
func (unit *Unit) RangedSpeedFromAuras() float64 {
	if unit.initialRangedSwingSpeed == 0 { // before finalize
		return 1
	}
	return unit.RangedSwingSpeed() / unit.initialRangedSwingSpeed
}

// MultiplyMeleeSpeed will alter the attack speed multiplier and change swing speed of all autoattack swings in progress.
func (unit *Unit) MultiplyMeleeSpeed(sim *Simulation, amount float64) {
	unit.PseudoStats.MeleeSpeedMultiplier *= amount

	for _, pet := range unit.DynamicMeleeSpeedPets {
		pet.dynamicMeleeSpeedInheritance(sim, amount)
	}
	unit.AutoAttacks.UpdateSwingTimers(sim)
}

func (unit *Unit) MultiplyRangedSpeed(sim *Simulation, amount float64) {
	unit.PseudoStats.RangedSpeedMultiplier *= amount

	for _, pet := range unit.DynamicRangedSpeedPets {
		pet.dynamicRangedSpeedInheritance(sim, amount)
	}
	unit.AutoAttacks.UpdateSwingTimers(sim)
}

// Helper for when both MultiplyMeleeSpeed and MultiplyRangedSpeed are needed.
func (unit *Unit) MultiplyAttackSpeed(sim *Simulation, amount float64) {
	unit.PseudoStats.MeleeSpeedMultiplier *= amount
	unit.PseudoStats.RangedSpeedMultiplier *= amount
	unit.PseudoStats.AttackSpeedMultiplier *= amount

	for _, pet := range unit.DynamicMeleeSpeedPets {
		pet.dynamicMeleeSpeedInheritance(sim, amount)
	}
	unit.AutoAttacks.UpdateSwingTimers(sim)
}

// AddBonusRangedHitRating gives the unit's ranged spells amount more hit rating, which its hit
// stat doesn't show (BonusRangedHitRating keeps the total).
func (unit *Unit) AddBonusRangedHitRating(amount float64) {
	unit.bonusRangedHitRating += amount
	unit.OnSpellRegistered(func(spell *Spell) {
		if spell.CastType == proto.CastType_CastTypeRanged {
			spell.BonusHitRating += amount
		}
	})
}

// BonusRangedHitRating is the ranged-only hit rating AddBonusRangedHitRating gave the unit.
func (unit *Unit) BonusRangedHitRating() float64 {
	return unit.bonusRangedHitRating
}

func (unit *Unit) AddBonusRangedCritRating(amount float64) {
	unit.OnSpellRegistered(func(spell *Spell) {
		if spell.CastType == proto.CastType_CastTypeRanged {
			spell.BonusCritRating += amount
		}
	})
}

func (unit *Unit) SetCurrentPowerBar(bar PowerBarType) {
	unit.currentPowerBar = bar
}

func (unit *Unit) GetCurrentPowerBar() PowerBarType {
	return unit.currentPowerBar
}

func (unit *Unit) finalize() {
	if unit.Env.IsFinalized() {
		panic("Unit already finalized!")
	}

	// Make sure we don't accidentally set initial stats instead of stats.
	if !unit.initialStats.Equals(stats.Stats{}) {
		panic("Initial stats may not be set before finalized: " + unit.initialStats.String())
	}

	unit.defaultTarget = unit.CurrentTarget
	unit.applyParryHaste()
	unit.applySpellPushback()
	unit.updateCastSpeed()
	unit.initMovement()

	// All stats added up to this point are part of the 'initial' stats.
	unit.initialStatsWithoutDeps = unit.stats
	unit.initialPseudoStats = unit.PseudoStats
	unit.initialCastSpeed = unit.CastSpeed
	unit.initialMeleeSwingSpeed = unit.SwingSpeed()
	unit.initialRangedSwingSpeed = unit.RangedSwingSpeed()

	unit.StatDependencyManager.FinalizeStatDeps()
	unit.initialStats = unit.ApplyStatDependencies(unit.initialStatsWithoutDeps)
	unit.statsWithoutDeps = unit.initialStatsWithoutDeps
	unit.stats = unit.initialStats

	unit.AutoAttacks.finalize()

	for _, spell := range unit.Spellbook {
		spell.finalize()
	}

	// For now, restrict this optimization to rogues only. Ferals will require
	// some extra logic to handle their ExcessEnergy() calc.
	agent := unit.Env.Raid.GetPlayerFromUnit(unit)
	if agent != nil && agent.GetCharacter().Class == proto.Class_ClassRogue {
		unit.Env.RegisterPostFinalizeEffect(func() {
			unit.energyBar.setupEnergyThresholds()
		})
	}
}

func (unit *Unit) reset(sim *Simulation, _ Agent) {
	unit.enabled = true
	unit.dead = false
	unit.resetCDs(sim)
	unit.Hardcast.Expires = startingCDTime
	unit.ChanneledDot = nil
	unit.channelHoldsFSR = false
	unit.absorbs = unit.absorbs[:0]
	unit.Metrics.reset()
	if unit.tankScore != nil {
		unit.tankScore.reset()
	}
	if unit.aggro != nil {
		unit.aggro.reset()
	}
	unit.ResetStatDeps()
	unit.statsWithoutDeps = unit.initialStatsWithoutDeps
	unit.stats = unit.initialStats
	unit.PseudoStats = unit.initialPseudoStats
	unit.auraTracker.reset(sim)
	// Spellbook needs to be reset AFTER auras.
	for _, spell := range unit.Spellbook {
		spell.reset(sim)
	}

	unit.DistanceFromTarget = unit.StartDistanceFromTarget

	unit.manaBar.reset(sim)
	unit.focusBar.reset(sim)
	unit.healthBar.reset(sim)
	unit.UpdateManaRegenRates()

	unit.energyBar.reset(sim)
	unit.rageBar.reset(sim)

	unit.AutoAttacks.reset(sim)

	if unit.Rotation != nil {
		unit.Rotation.reset(sim)
	}

	unit.DynamicStatsPets = unit.DynamicStatsPets[:0]
	unit.DynamicMeleeSpeedPets = unit.DynamicMeleeSpeedPets[:0]
	unit.DynamicRangedSpeedPets = unit.DynamicRangedSpeedPets[:0]
	unit.DynamicCastSpeedPets = unit.DynamicCastSpeedPets[:0]

	if unit.Type != PetUnit {
		sim.addTracker(&unit.auraTracker)
	}
}

func (unit *Unit) startPull(sim *Simulation) {
	unit.AutoAttacks.startPull(sim)

	if unit.Type == PlayerUnit {
		unit.SetGCDTimer(sim, max(0, unit.GCD.ReadyAt()))
	}

	if sim.Log != nil {
		unit.logMaxResources(sim)
	}
}

// logMaxResources writes the size of each of the unit's bars at the pull, like
// `Max resources: {"Health": 4210.000,"Mana": 6055.000}`.
//
// The other log lines only say how much a bar changed, and the Replay view of the Events tab
// needs the size of the bar to draw it. Max health is the only way to know how full the
// player's health bar is when nothing hits them.
func (unit *Unit) logMaxResources(sim *Simulation) {
	var parts []string
	if unit.HasHealthBar() {
		parts = append(parts, fmt.Sprintf("\"Health\": %0.3f", unit.MaxHealth()))
	}
	if unit.HasManaBar() {
		parts = append(parts, fmt.Sprintf("\"Mana\": %0.3f", unit.MaxMana()))
	}
	if unit.HasEnergyBar() {
		parts = append(parts, fmt.Sprintf("\"Energy\": %0.3f", unit.MaxEnergy()))
	}
	if unit.HasRageBar() {
		parts = append(parts, fmt.Sprintf("\"Rage\": %0.3f", unit.rageBar.maxRage))
	}
	if len(parts) > 0 {
		unit.Log(sim, "Max resources: {%s}", strings.Join(parts, ","))
	}
}

func (unit *Unit) doneIteration(sim *Simulation) {
	unit.Hardcast = Hardcast{}

	unit.manaBar.doneIteration(sim)
	unit.rageBar.doneIteration(sim)

	unit.auraTracker.doneIteration(sim)
	for _, spell := range unit.Spellbook {
		spell.doneIteration()
	}
}

func (unit *Unit) GetSpellsMatchingSchool(school SpellSchool) []*Spell {
	var spells []*Spell
	for _, spell := range unit.Spellbook {
		if spell.SpellSchool.Matches(school) {
			spells = append(spells, spell)
		}
	}
	return spells
}

func (unit *Unit) GetUnit(ref *proto.UnitReference) *Unit {
	return unit.Env.GetUnit(ref, unit)
}

// highestRankID is the top rank's ID of the spell's ability when the spell is the highest
// rank of it we know and not the top rank itself, for the rotation editor's "highest rank"
// pick. 0 otherwise.
func (unit *Unit) highestRankID(actionID ActionID, rank int) int32 {
	top := TopRankID(actionID.SpellID)
	if top == 0 || top == actionID.SpellID {
		return 0
	}
	for _, other := range unit.Spellbook {
		if other.ActionID.Tag == actionID.Tag && other.Rank > rank && SameRankFamily(other.ActionID.SpellID, actionID.SpellID) {
			return 0
		}
	}
	return top
}

// highestAuraRankID is highestRankID for an aura. Auras have no rank, so the highest spell
// ID of the family stands for it, as when a rotation looks the aura up (getAuraByRankFamily).
func (unit *Unit) highestAuraRankID(actionID ActionID) int32 {
	top := TopRankID(actionID.SpellID)
	if top == 0 || top == actionID.SpellID || unit.getAuraByRankFamily(actionID) != unit.GetAuraByID(actionID) {
		return 0
	}
	return top
}

func (unit *Unit) GetMetadata() *proto.UnitMetadata {
	metadata := &proto.UnitMetadata{
		Name: unit.Label,
	}

	metadata.Spells = MapSlice(unit.Spellbook, func(spell *Spell) *proto.SpellStats {
		return &proto.SpellStats{
			Id: spell.ActionID.ToProto(),

			IsCastable:      spell.Flags.Matches(SpellFlagAPL),
			IsChanneled:     spell.Flags.Matches(SpellFlagChanneled),
			IsMajorCooldown: spell.Flags.Matches(SpellFlagMCD),
			HasDot:          spell.dots != nil || spell.aoeDot != nil,
			HasShield:       spell.shields != nil || spell.selfShield != nil,
			PrepullOnly:     spell.Flags.Matches(SpellFlagPrepullOnly),
			EncounterOnly:   spell.Flags.Matches(SpellFlagEncounterOnly),
			HighestRankId:   unit.highestRankID(spell.ActionID, spell.Rank),
		}
	})

	aplAuras := FilterSlice(unit.auras, func(aura *Aura) bool {
		return !aura.ActionID.IsEmptyAction()
	})
	metadata.Auras = MapSlice(aplAuras, func(aura *Aura) *proto.AuraStats {
		return &proto.AuraStats{
			Id:                 aura.ActionID.ToProto(),
			MaxStacks:          aura.MaxStacks,
			HasIcd:             aura.Icd != nil,
			HasExclusiveEffect: len(aura.ExclusiveEffects) > 0,
			HighestRankId:      unit.highestAuraRankID(aura.ActionID),
		}
	})

	return metadata
}

func (unit *Unit) ExecuteCustomRotation(_ *Simulation) {
	panic("Unimplemented ExecuteCustomRotation")
}
