package core

import (
	"strconv"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

type Encounter struct {
	Duration          time.Duration
	DurationVariation time.Duration
	Targets           []*Target
	TargetUnits       []*Unit
	// The targets still alive, in TargetUnits' order. In a health fight a target dies when
	// its health runs out (target_death.go). In a timed fight none do, and this is always
	// TargetUnits.
	ActiveTargetUnits []*Unit

	ExecuteProportion_20 float64
	ExecuteProportion_25 float64
	ExecuteProportion_35 float64

	EndFightAtHealth float64
	// DamageTaken is used to track health fights instead of duration fights.
	//  Once primary target has taken its health worth of damage, fight ends.
	DamageTaken float64
	// In health fight: set to true until we get something to base on
	DurationIsEstimate bool

	// The grinding session in leveling mode (leveling.go), nil otherwise.
	leveling *levelingSession
	// A dungeon replay (dungeon_replay.go), or nil.
	replay *dungeonReplay

	// PvP mode, and the share of the fight out of melee range (in PvP or not), see pvp.go.
	PvP              bool
	PvPMeleeDowntime float64

	// The raid damage on the players the boss isn't tanking, see raid_hits.go.
	RaidDamageHitsPerMinute float64
	RaidDamagePerHit        float64

	// The fight is in a zone where Forever's natural flasks give their bonus beyond Stamina.
	NaturalFlaskZone bool

	// The kind of outdoor area the fight is in, for the item effects that grow there (Golden
	// Banana, Frozen Heart of the Mountain). None in a dungeon or raid.
	OutdoorTerrain proto.OutdoorTerrain
	// The fight isn't in a raid instance (Encounter.outside_raid), see Environment.ForeverRaidInstance.
	OutsideRaid bool

	// A healing fight: every player's health is tracked and a player can die (health.go,
	// player_death.go). docs/healing_sim.md.
	TrackHealth bool
	// The boss's abilities on the raid in a healing fight (raid_damage.go).
	RaidDamage []*proto.RaidDamageEvent
	// How close the raid stands, for the heals that jump (Encounter.reach, heal_targets.go). Nil is
	// everyone in reach.
	Reach *proto.Reach
}

func NewEncounter(options *proto.Encounter) Encounter {
	options.ExecuteProportion_25 = max(options.ExecuteProportion_25, options.ExecuteProportion_20)
	options.ExecuteProportion_35 = max(options.ExecuteProportion_35, options.ExecuteProportion_25)

	encounter := Encounter{
		Duration:             DurationFromSeconds(options.Duration),
		DurationVariation:    DurationFromSeconds(options.DurationVariation),
		ExecuteProportion_20: max(options.ExecuteProportion_20, 0),
		ExecuteProportion_25: max(options.ExecuteProportion_25, 0),
		ExecuteProportion_35: max(options.ExecuteProportion_35, 0),
		PvP:                  options.Pvp,
		PvPMeleeDowntime:     min(max(options.PvpMeleeDowntime, 0), 1),
		Targets:              []*Target{},

		RaidDamageHitsPerMinute: max(options.RaidDamageHitsPerMinute, 0),
		RaidDamagePerHit:        max(options.RaidDamagePerHit, 0),
		NaturalFlaskZone:        options.NaturalFlaskZone,
		OutdoorTerrain:          options.OutdoorTerrain,
		OutsideRaid:             options.OutsideRaid,
		TrackHealth:             options.TrackHealth,
		RaidDamage:              options.RaidDamage,
		Reach:                   options.Reach,
	}
	// If UseHealth is set, we use the sum of targets health.
	if options.UseHealth {
		for _, t := range options.Targets {
			encounter.EndFightAtHealth += t.Stats[stats.Health]
		}
		if encounter.EndFightAtHealth == 0 {
			encounter.EndFightAtHealth = 1 // default to something so we don't instantly end without anything.
		}
		// The fight ends when the targets die, so its length doesn't vary on its own. A
		// variation would only move the end of fight the rotations see.
		encounter.DurationVariation = 0
	}

	for targetIndex, targetOptions := range options.Targets {
		target := NewTarget(targetOptions, int32(targetIndex))
		encounter.Targets = append(encounter.Targets, target)
		encounter.TargetUnits = append(encounter.TargetUnits, &target.Unit)
	}
	if len(encounter.Targets) == 0 {
		// Add a dummy target. The only case where targets aren't specified is when
		// computing character stats, and targets won't matter there.
		target := NewTarget(&proto.Target{}, 0)
		encounter.Targets = append(encounter.Targets, target)
		encounter.TargetUnits = append(encounter.TargetUnits, &target.Unit)
	}

	encounter.ActiveTargetUnits = make([]*Unit, 0, len(encounter.TargetUnits))
	encounter.ActiveTargetUnits = append(encounter.ActiveTargetUnits, encounter.TargetUnits...)

	if encounter.EndFightAtHealth > 0 {
		// Until we pre-sim set duration to 10m
		encounter.Duration = time.Minute * 10
		encounter.DurationIsEstimate = true
	}

	return encounter
}

// AOECapMultiplier is the damage multiplier of an ability that splits its damage past 10
// targets (aoe.go), for the targets alive now.
func (encounter *Encounter) AOECapMultiplier() float64 {
	return AoESoftCapMultiplier(int32(len(encounter.ActiveTargetUnits)), 10, AoESoftCapSplit)
}

func (encounter *Encounter) doneIteration(sim *Simulation) {
	if encounter.leveling != nil {
		encounter.leveling.doneIteration(sim)
	}
	if encounter.replay != nil {
		encounter.replay.doneIteration(sim)
	}
	for i := range encounter.Targets {
		target := encounter.Targets[i]
		target.doneIteration(sim)
	}
}

func (encounter *Encounter) GetMetricsProto() *proto.EncounterMetrics {
	metrics := &proto.EncounterMetrics{
		Targets: make([]*proto.UnitMetrics, len(encounter.Targets)),
	}

	i := 0
	for _, target := range encounter.Targets {
		metrics.Targets[i] = target.GetMetricsProto()
		i++
	}
	if encounter.leveling != nil {
		metrics.Leveling = encounter.leveling.metrics()
	}
	if encounter.replay != nil {
		metrics.DungeonReplay = encounter.replay.metrics()
	}

	return metrics
}

// Target is an enemy/boss that can be the target of player attacks/spells.
type Target struct {
	Unit

	AI TargetAI

	// Target.tank_swap_seconds: how often it turns to the next tank (player_death.go).
	tankSwapEvery time.Duration
	// Target.tank_swap_stretch_seconds and tank_swap_gap_seconds, each [10th, 50th, 90th]
	// percentile, and main_tank_share: the logs' stretches and gaps in place of the timer.
	tankSwapStretch, tankSwapGap []float64
	mainTankShare                float64
	// Target.tank_swap_handoff_health: a stretch ends when its tank's health share falls under it.
	tankSwapHandoff float64
}

func NewTarget(options *proto.Target, targetIndex int32) *Target {
	unitStats := stats.Stats{}
	if options.Stats != nil {
		copy(unitStats[:], options.Stats)
	}

	target := &Target{
		Unit: Unit{
			Type:        EnemyUnit,
			Index:       targetIndex,
			Label:       "Target " + strconv.Itoa(int(targetIndex)+1),
			Level:       options.Level,
			MobType:     options.MobType,
			MobFamily:   options.MobFamily,
			auraTracker: newAuraTracker(),
			stats:       unitStats,
			PseudoStats: stats.NewPseudoStats(),
			Metrics:     NewUnitMetrics(),

			StatDependencyManager: stats.NewStatDependencyManager(),
		},
	}
	defaultRaidBossLevel := int32(CharacterMaxLevel + 3)
	target.GCD = target.NewTimer()
	if target.Level == 0 {
		target.Level = defaultRaidBossLevel
	}
	// A raid boss can't be stunned: a stun explosive comes back immune under Forever, its damage
	// included (wowsims/forever EV-0088: Thorium Grenade 7 of 7 immune with no damage on bosses).
	// Like theirs, a target at the raid boss level or above counts as one.
	target.StunImmune = target.Level >= defaultRaidBossLevel

	target.AddStatDependency(stats.Defense, stats.Dodge, MissDodgeParryBlockCritChancePerDefense)
	target.AddStatDependency(stats.Defense, stats.Parry, MissDodgeParryBlockCritChancePerDefense)
	target.AddStatDependency(stats.Defense, stats.Block, MissDodgeParryBlockCritChancePerDefense)

	target.PseudoStats.CanBlock = true
	target.PseudoStats.CanParry = true
	target.PseudoStats.CanCrush = true
	target.PseudoStats.ParryHaste = options.ParryHaste
	target.PseudoStats.InFrontOfTarget = true
	target.PseudoStats.DamageSpread = options.DamageSpread
	target.tankSwapEvery = DurationFromSeconds(max(options.TankSwapSeconds, 0))
	if len(options.TankSwapStretchSeconds) == 3 && len(options.TankSwapGapSeconds) == 3 {
		target.tankSwapStretch = options.TankSwapStretchSeconds
		target.tankSwapGap = options.TankSwapGapSeconds
		target.mainTankShare = options.MainTankShare
		target.tankSwapHandoff = max(options.TankSwapHandoffHealth, 0)
	}
	target.PseudoStats.ClassicCrit = options.ClassicCrit
	target.PseudoStats.ForeverCrit = options.ForeverCrit
	target.UsesMana = options.UsesMana

	preset := GetPresetTargetWithID(options.Id)
	if preset != nil && preset.AI != nil {
		target.AI = preset.AI()
	}

	return target
}

func (target *Target) Reset(sim *Simulation) {
	target.Unit.reset(sim, nil)
	// A tank swap or a tank's death in the last iteration moved it (player_death.go).
	if target.defaultTarget != nil {
		target.CurrentTarget = target.defaultTarget
	}
	target.SetGCDTimer(sim, 0)
	if target.AI != nil {
		target.AI.Reset(sim)
	}
	// Full health after the AI's Reset, which can raise max health (as Character.reset).
	target.healthBar.reset(sim)
}

func (target *Target) NextTarget() *Target {
	nextIndex := target.Index + 1
	if nextIndex >= target.Env.GetNumTargets() {
		nextIndex = 0
	}
	return target.Env.GetTarget(nextIndex)
}

func (target *Target) GetMetricsProto() *proto.UnitMetrics {
	metrics := target.Metrics.ToProto()
	metrics.Name = target.Label
	metrics.UnitIndex = target.UnitIndex
	metrics.Auras = target.auraTracker.GetMetricsProto()
	return metrics
}

func (character *Character) IsTanking() bool {
	for _, target := range character.Env.Encounter.TargetUnits {
		if target.CurrentTarget == &character.Unit {
			return true
		}
	}
	return false
}

func GetWeaponSkill(unit *Unit, weapon *Item) float64 {
	if weapon == nil {
		return 0
	}

	if unit.PseudoStats.FeralCombatEnabled && unit.PseudoStats.FeralCombatSkill != 0 {
		return unit.PseudoStats.FeralCombatSkill
	}

	if weapon.HandType == proto.HandType_HandTypeTwoHand {
		switch weapon.WeaponType {
		case proto.WeaponType_WeaponTypeAxe:
			return unit.PseudoStats.TwoHandedAxesSkill
		case proto.WeaponType_WeaponTypeMace:
			return unit.PseudoStats.TwoHandedMacesSkill
		case proto.WeaponType_WeaponTypeSword:
			return unit.PseudoStats.TwoHandedSwordsSkill
		case proto.WeaponType_WeaponTypePolearm:
			return unit.PseudoStats.PolearmsSkill
		case proto.WeaponType_WeaponTypeStaff:
			return unit.PseudoStats.StavesSkill
		default:
			return 0
		}
	} else if weapon.RangedWeaponType != proto.RangedWeaponType_RangedWeaponTypeUnknown {
		switch weapon.RangedWeaponType {
		case proto.RangedWeaponType_RangedWeaponTypeBow:
			return unit.PseudoStats.BowsSkill
		case proto.RangedWeaponType_RangedWeaponTypeCrossbow:
			return unit.PseudoStats.CrossbowsSkill
		case proto.RangedWeaponType_RangedWeaponTypeGun:
			return unit.PseudoStats.GunsSkill
		case proto.RangedWeaponType_RangedWeaponTypeThrown:
			return unit.PseudoStats.ThrownSkill
		default:
			return 0
		}
	} else if weapon.HandType == proto.HandType_HandTypeMainHand || weapon.HandType == proto.HandType_HandTypeOneHand || weapon.HandType == proto.HandType_HandTypeOffHand {
		switch weapon.WeaponType {
		case proto.WeaponType_WeaponTypeAxe:
			return unit.PseudoStats.AxesSkill
		case proto.WeaponType_WeaponTypeFist:
			return unit.PseudoStats.UnarmedSkill
		case proto.WeaponType_WeaponTypeMace:
			return unit.PseudoStats.MacesSkill
		case proto.WeaponType_WeaponTypeSword:
			return unit.PseudoStats.SwordsSkill
		case proto.WeaponType_WeaponTypeDagger:
			return unit.PseudoStats.DaggersSkill
		default:
			return 0
		}
	} else if weapon.HandType == proto.HandType_HandTypeUnknown && weapon.RangedWeaponType == proto.RangedWeaponType_RangedWeaponTypeUnknown {
		// Needed for Paladin Hammer of Wrath to use 300 skill
		return float64(unit.Level) * 5.0
	} else {
		return 0
	}
}

// Holds cached values for outcome/damage calculations, for a specific attacker+defender pair.
// These are updated dynamically when attacker or defender stats change.
type AttackTable struct {
	Attacker *Unit
	Defender *Unit

	Weapon *Item

	BaseMissChance      float64
	HitSuppression      float64
	BaseSpellMissChance float64
	BaseBlockChance     float64
	BaseDodgeChance     float64
	BaseParryChance     float64
	BaseGlanceChance    float64
	BaseCritChance      float64
	BaseCrushChance     float64

	GlanceMultiplierMin  float64
	GlanceMultiplierMax  float64
	MeleeCritSuppression float64
	SpellCritSuppression float64

	// All "Apply Aura: Mod All Damage Done Against Creature" effects in Vanilla and TBC also increase the CritMultiplier.
	//  Explicitly for hunters' "Monster Slaying" and "Humanoid Slaying", but likewise for rogues' "Murder", or trolls' "Beastslaying".
	CritMultiplier float64

	DamageDealtMultiplier  float64 // attacker buff, applied in applyAttackerModifiers()
	DamageTakenMultiplier  float64 // defender debuff, applied in applyTargetModifiers()
	HealingDealtMultiplier float64

	BonusAttackPowerTaken float64 // For effects like mob type attack power bonuses.
	BonusSpellDamageTaken float64 // For effects like mob type spell damage bonuses.

	// This is for "Apply Aura: Mod Damage Done By Caster" effects.
	// If set, the damage taken multiplier is multiplied by the callbacks result.
	DamageDoneByCasterMultiplier func(spell *Spell, attackTable *AttackTable) float64
}

// spellMissChance is the chance a spell misses an enemy that many levels above the caster.
//
// It is 4% at our level, 5% and 6% at 1 and 2 levels above, 17% at 3 levels, and 11% more
// for every level past that, up to 99%. So a level 20 misses a level 25 enemy 39% of the
// time and a level 30 enemy 94% of the time.
//
// Below our level it drops 1% a level, to 3%, 2% and 1% at 1, 2 and 3 levels below, and
// it never goes under 1%.
func spellMissChance(levelDiff int32) float64 {
	if levelDiff < 0 {
		return max(0.04+0.01*float64(levelDiff), 0.01)
	}
	if levelDiff <= 3 {
		return UnitLevelFloat64(levelDiff, 0.04, 0.05, 0.06, 0.17)
	}
	return min(0.17+0.11*float64(levelDiff-3), 0.99)
}

// ForeverBossDodgeReduction is what a level 63 boss's dodge loses under Forever (6.5% to 4.6% at
// full skill). The UI's crit cap has the same number (FOREVER_BOSS_DODGE_REDUCTION in
// ui/core/constants/mechanics.ts).
const ForeverBossDodgeReduction = 0.019

func NewAttackTable(attacker *Unit, defender *Unit, weapon *Item) *AttackTable {
	return newWeaponAttackTable(attacker, defender, weapon, 0)
}

// creatureHealthByLevel is ExpectedStat's CreatureHealth (ExpansionID -2, ContentSetID 0) at levels 1
// to 63, index 0 is level 1 (client 1.60.1.71619 on wago.tools).
var creatureHealthByLevel = [63]float64{
	42, 55, 71, 86, 102, 120, 137, 156, 180, 208,
	239, 272, 307, 345, 385, 427, 473, 521, 572, 629,
	677, 731, 787, 846, 909, 975, 1040, 1109, 1177, 1242,
	1308, 1374, 1443, 1512, 1586, 1660, 1737, 1814, 1897, 1981,
	2061, 2146, 2231, 2317, 2402, 2495, 2587, 2681, 2779, 2909,
	3040, 3174, 3317, 3458, 3602, 3755, 3909, 4105, 4234, 4365,
	4496, 4629, 4763,
}

// LevelPayoutShare is the share that Forever keeps of what is made of a hit's damage (an Ignite, a
// copy, a shield, the heal of a leech) on a target above the attacker's level: a creature's health at
// the attacker's level over one at the target's, up to 3 levels above. For a level 60 it is 0.9709,
// 0.9430 and 0.9164 at 61, 62 and 63.
//
// User ruling 2027-01-02, Forever's Warcraft Logs (level 60 players in raids): Siphon Life's heal is
// 0.9126 of its tick at level 63 (5,984 ticks), 0.9397 at 62, 0.9752 at 61 and all of it at 60, each
// payout rounded down; wowsims/forever's EV-0355 has the same rule. Before, it was 1/36 less a level,
// read off Ignite alone. Below 60 nobody has measured it.
func LevelPayoutShare(attackerLevel int32, targetLevel int32) float64 {
	top := int32(len(creatureHealthByLevel))
	attackerLevel = min(max(attackerLevel, 1), top)
	targetLevel = min(max(targetLevel, attackerLevel), attackerLevel+3, top)
	return creatureHealthByLevel[attackerLevel-1] / creatureHealthByLevel[targetLevel-1]
}

// RaidLevelPayoutShare is LevelPayoutShare where it was measured, a level 60 fighting in a raid under
// Forever, and 1 in a leveling session and below 60: open world mobs took nothing off these payouts in
// the same logs. Dungeons lose by the gap to their own base level (a level 60's payouts were cut on
// mobs under 60 too), which the sim doesn't know, so it takes them as raids.
func (unit *Unit) RaidLevelPayoutShare(target *Unit) float64 {
	if !unit.Env.IsForever() || unit.Level < 60 || unit.Env.Encounter.IsLeveling() {
		return 1
	}
	return LevelPayoutShare(unit.Level, target.Level)
}

// newWeaponAttackTable is the attack table for a weapon whose skill is skillGap below the most
// for the attacker's level.
func newWeaponAttackTable(attacker *Unit, defender *Unit, weapon *Item, skillGap float64) *AttackTable {
	// Source: https://github.com/magey/classic-warrior/wiki/Attack-table
	table := &AttackTable{
		Attacker: attacker,
		Defender: defender,
		Weapon:   weapon,

		CritMultiplier: 1,

		DamageDealtMultiplier:  1,
		DamageTakenMultiplier:  1,
		HealingDealtMultiplier: 1,
	}

	if defender.Type == EnemyUnit {
		baseWeaponSkill := float64(attacker.Level * 5)
		weaponSkill := baseWeaponSkill + GetWeaponSkill(attacker, weapon) - skillGap
		targetDefense := float64(defender.Level * 5)
		// Parry and glancing go by our weapon skill, but skill above the most for our level
		// doesn't lower them. So they take the lower of the two, and with full skill or more
		// that's the level's skill.
		cappedSkill := min(weaponSkill, baseWeaponSkill)

		if targetDefense-weaponSkill > 10 {
			table.HitSuppression = (targetDefense - weaponSkill - 10) * 0.002
			table.BaseMissChance = 0.05 + (targetDefense-weaponSkill)*0.002
		} else {
			table.HitSuppression = 0
			table.BaseMissChance = 0.05 + (targetDefense-weaponSkill)*0.001
		}
		// Forever has no hit suppression: every point of hit takes a point off the miss, so
		// the yellow cap against a level 63 boss at 300 skill is the 8% base miss. Its logs
		// show 4,259 white swings at 1% hit against +3 mobs missing 7.04% (wowsims/forever
		// 3af105fe16, Wilson 95% CI 6.31% to 7.85%), where suppression gives 8%.
		if attacker.Env != nil && attacker.Env.IsForever() {
			table.HitSuppression = 0
		}

		if targetDefense-cappedSkill > 10 {
			table.BaseParryChance = 0.05 + (targetDefense-cappedSkill)*0.006 // = 14
		} else {
			table.BaseParryChance = 0.05 + (targetDefense-cappedSkill)*0.001 // = 5 / 5.5 / 6
		}

		table.BaseSpellMissChance = spellMissChance(defender.Level - attacker.Level)
		table.BaseBlockChance = 0.05
		table.BaseDodgeChance = 0.05 + (targetDefense-weaponSkill)*0.001
		// Forever's level 63 raid bosses dodge 4.6% of a full-skill player's melee attacks, not
		// Classic's 6.5%, so we take 1.9 points off. Skill below the most for our level still
		// adds 0.1% a point on top.
		//
		// We counted it on Warcraft Logs (2026-12-13): 47 Warrior, Rogue, Feral and Enhancement
		// parses with no expertise, on Onyxia, Council of Thorns, Time-Lost Battalion, Ancient of
		// Decay and Nythus, dodged 4.6% of 17,798 attacks (95% bootstrap over parses 4.3 to 5.0).
		// Every boss glances 40% of white swings, so they are +3. Bosses differ a little, from
		// 3.8% on Nythus to 5.7% on Time-Lost Battalion. Top, rank 20+ and median parses agree.
		// Forever has no weapon skill racials, and no gear, buff or boss debuff in those fights
		// lowers dodge. Warcraft Logs matched our own combat log dodge for dodge on 24 boss pulls.
		//
		// Expertise still takes its tooltip's percent off (Spaulders of The Five Thunders:
		// "Reduces chance to be Dodged or Parried by 1.0%"). The logs read about 0.8 a point
		// (our own and Warcraft Logs pooled, 232 players, 95% 0.65 to 0.97), close enough
		// that 1 a point is kept (user ruling 2026-12-22).
		if attacker.Env != nil && attacker.Env.IsForever() && defender.Level == 63 {
			table.BaseDodgeChance -= ForeverBossDodgeReduction
		}
		// Glancing blows are capped at 40%, which a level 60 reaches against a level 63 boss.
		// Without the cap a level 20 against a level 30 enemy would glance 110% of the time.
		//
		// They also can't go below 0. Against a mob 2 or more levels below us the formula
		// turns negative (-40% at level 30 against a level 25), and on the one roll white
		// table that ate the block and crit chances after it. The SoD sim has the same gap.
		table.BaseGlanceChance = max(min(0.1+(targetDefense-cappedSkill)*0.02, 0.4), 0)

		table.GlanceMultiplierMin = max(min(1.3-0.05*(targetDefense-weaponSkill), 0.91), 0.01)
		table.GlanceMultiplierMax = max(min(1.2-0.03*(targetDefense-weaponSkill), 0.99), 0.2)

		if targetDefense > baseWeaponSkill {
			table.MeleeCritSuppression = (targetDefense - baseWeaponSkill) * 0.002
		} else {
			table.MeleeCritSuppression = (targetDefense - baseWeaponSkill) * 0.0004
		}

		// TODO (maybe): This is technically not correct, but it shouldn't matter outside of edge cases.
		// These 1.8% should only be subtracted from crit chance gained from auras,
		// i.e. talents, gear and buffs, NOT base crit and crit from agility!
		// See https://github.com/magey/classic-warrior/wiki/Attack-table#critical-strike
		// That means if a character with <2% crit from auras attacks a +3 level target the sim will be wrong.
		// The chance of that being the case once bosses are +3 in SoD should be very small though.
		// Most (all?) affected specs have crit in their talents to begin with.
		if (defender.Level - attacker.Level) >= 3 {
			table.MeleeCritSuppression += 0.018
		}
		// A weapon below full skill crits 0.04% less for each point, like the client's character
		// sheet shows (the beta's 10-10 export at Unarmed 85 of 150).
		table.MeleeCritSuppression += (baseWeaponSkill - cappedSkill) * 0.0004
		// Under Forever spells lose crit against a target above the caster's level: none at +1, 0.3
		// points at +2 and 2.1 at +3 (user ruling 2027-01-01, Forever's Warcraft Logs, two separate
		// checks: 441,000 hits crit 2.3 points less at level 63 [1.9, 2.7], about 0.6 less at 62 and
		// none at 61, and about 1,000 player-reports 1.9 less at 63 [1.5, 2.3] and 0 to 0.3 at 62; 0,
		// 1 and 3 points at 63 are ruled out). The target's level counts, not being a boss. DoT
		// ticks, item procs and poisons lose it too, heals don't. Before, and still in Classic, no
		// spell lost any (SpellCritChance); wowsims/forever has no such cut.
		if attacker.Env != nil && attacker.Env.IsForever() {
			table.SpellCritSuppression = UnitLevelFloat64(defender.Level-attacker.Level, 0, 0, 0.003, 0.021)
		}
	} else {

		levelDelta := 0.0004 * 5 * float64(defender.Level-attacker.Level)

		table.BaseSpellMissChance = 0.05

		// Apply base Parry
		if defender.PseudoStats.CanParry {
			table.BaseParryChance = levelDelta // + 0.05 applied as stats in character.go
		} else {
			table.BaseParryChance = 0
		}
		// Apply base Block
		if defender.PseudoStats.CanBlock {
			table.BaseBlockChance = levelDelta // + 0.05 applied as stats in character.go
		} else {
			table.BaseBlockChance = 0
		}

		table.BaseCrushChance = UnitLevelFloat64(attacker.Level-defender.Level, 0.0, 0.0, 0.0, 0.15)
		table.BaseMissChance = 0.05 + levelDelta
		table.BaseDodgeChance = levelDelta // base dodge applied with class base stats
		table.BaseCritChance = 0.05 - levelDelta
		// Under Forever every mob crits us at Classic's rate since 2026-12-02 (ForeverDec2MobCrit,
		// the user's own logs: world mobs, dungeon mobs and elites, at any level, 1 to 5 levels
		// under us too). Warcraft Logs (docs/tank_sim.md, Forever's boss crit) agree for the level 63
		// raid bosses, 5.6% less 0.04% a Defense point past 300 (149 tank kills, druids 3.11% ± 0.45
		// where Classic gives 3.03%), their adds and trash (42,500 swings, druid tanks 124 crits where
		// Classic gives 122) and dungeon mobs (34,200 swings, 828 crits where Classic gives 971, the
		// tanks' Shield Block and Holy Shield pushing crits off the table).
		//
		// Before that day they had no 5% base crit, only 0.2% for each level above us: in the
		// user's logs to 2026-12-02 world and dungeon mobs crit 144 times where Classic's rate
		// expects about 1,700; in the beta logs the level 30 shaman took about 2,900 swings from
		// mobs at or under its level and none crit, and mobs 1 to 5 levels above crit 4 times in
		// 745 swings, where this rule expects 4.6. The crit roll takes no less than 0, so mobs under
		// our level never crit. FOREVER_DATE before 2026-12-02 gives every mob that rule, and
		// forever_crit gives it one mob on any day; classic_crit wins over both. A raid boss's
		// melee abilities don't crit (foreverSpecialCrits).
		if attacker.Env != nil && attacker.Env.IsForever() && !attacker.PseudoStats.ClassicCrit &&
			(attacker.PseudoStats.ForeverCrit || !ForeverChangeLive(ForeverDec2MobCrit)) {
			table.BaseCritChance = -levelDelta
		}
	}

	return table
}

func ModNonMeleeAttackTable(table *AttackTable, attacker *Unit, defender *Unit, weapon *Item) {
	weaponSkill := float64(attacker.Level*5) + float64(GetWeaponSkill(attacker, weapon))

	table.BaseGlanceChance = 0.8 // min((float64(attacker.Level)-10)*0.03, 0.6)

	table.GlanceMultiplierMin = max(min(1.3-0.05*(float64(defender.Level*5)-weaponSkill)-0.7, 0.6), 0.01)
	table.GlanceMultiplierMax = max(min(1.2-0.03*(float64(defender.Level*5)-weaponSkill)-0.3, 0.99), 0.2)
}
