package core

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/reflect/protoreflect"
)

type CharacterBuildPhase uint8

func (cbp CharacterBuildPhase) Matches(other CharacterBuildPhase) bool {
	return (cbp & other) != 0
}

const (
	CharacterBuildPhaseNone CharacterBuildPhase = 0
	CharacterBuildPhaseBase CharacterBuildPhase = 1 << iota
	CharacterBuildPhaseGear
	CharacterBuildPhaseTalents
	CharacterBuildPhaseBuffs
	CharacterBuildPhaseConsumes
)

const CharacterBuildPhaseAll = CharacterBuildPhaseBase | CharacterBuildPhaseGear | CharacterBuildPhaseTalents | CharacterBuildPhaseBuffs | CharacterBuildPhaseConsumes

// Character is a data structure to hold all the shared values that all
// class logic shares.
// All players have stats, equipment, auras, etc
type Character struct {
	Unit

	Name  string // Different from Label, needed for returned results.
	Race  proto.Race
	Class proto.Class
	Spec  proto.Spec

	// Current gear.
	Equipment

	// The class's talents proto, for the rotation's Talent Points (see FillTalents).
	talents protoreflect.Message

	// The weapon buff from another shaman's Windfury or Flametongue Totem, nil without
	// one. A shaman's own totem's buff takes the slot from it.
	RaidTotemWeaponBuff *Aura
	// The main hand's totem slot under cast weapon totems (totem_weapon_buffs.go).
	totemWeaponSlot
	// The player's own raid buffs (Player.raid_buffs), nil when the raid's apply.
	ownRaidBuffs *proto.RaidBuffs
	// Problems with the setup found while building the character (PlayerStats.warnings).
	SetupWarnings []string
	// The Night Elf's Shadowmeld under Forever (registerShadowmeld), nil for other races.
	Shadowmeld     *Spell
	ShadowmeldAura *Aura
	//Item Swap Handler
	ItemSwap ItemSwap

	// What happens when we die in a leveling session (RegisterLevelingDeathEffect).
	levelingDeathEffects []func(sim *Simulation)
	// What a mob we killed there gives us (RegisterKillEffect).
	levelingKillEffects []func(sim *Simulation, target *Unit, gaveXP bool)
	// The stand-in healer's heals (applyHealingModel), nil without one.
	healingModelMetrics *ResourceMetrics

	// Consumables this Character will be using.
	Consumes *proto.Consumes

	// The Windfury Totem buffs' rolls for a cast's own strike (RollWindfuryTotemOnCast), Forever only.
	windfuryTotemCastRolls []windfuryTotemCastRoll

	// ISB External configuration
	IsbConfig IsbConfig
	// Stormstrike External Configuration
	StormstrikeConfig StormstrikeConfig

	// How far each weapon's skill is below the most for the level, by hand (Player.main_hand_skill_gap).
	weaponSkillGaps map[proto.CastType]float64

	// The ranks the level has reached but we haven't trained (Player.untrained_spells).
	untrained map[int32]bool

	// The items whose use we never press, and the items whose effects we leave out, by item
	// ID (Player.item_uses_off and Player.item_effects_off).
	itemUsesOff, itemEffectsOff map[int32]bool
	// The set bonuses forced on and off (Player.set_bonuses_on and Player.set_bonuses_off), and
	// what each one forced on did when we applied it (SetBonusKindOf).
	setBonusesOn, setBonusesOff []*proto.SetBonusTier
	setBonusKinds               map[[2]int32]SetBonusKind
	// applyingItem is the item whose effect we're applying, or 0. A major cooldown registered
	// meanwhile is that item's use (AddMajorCooldown).
	applyingItem int32
	// The uses of our items (AddMajorCooldown), each spell's itemUse its item.
	itemUses []*Spell

	// Base stats for this Character.
	baseStats stats.Stats

	// Handles scaling that only affects stats from items
	itemStatMultipliers stats.Stats
	// Used to track if we need to separately apply multipliers, because
	// equipment was already applied
	equipStatsApplied bool

	// Bonus stats for this Character, specified in the UI and/or EP
	// calculator
	bonusStats     stats.Stats
	bonusMHDps     float64
	bonusOHDps     float64
	bonusRangedDps float64

	professions [2]proto.Profession

	PrimaryTalentTree uint8

	// Provides major cooldown management behavior.
	majorCooldownManager

	// Up reference to this Character's Party.
	Party *Party

	// This character's index within its party [0-4].
	PartyIndex int

	defensiveTrinketCD  *Timer
	offensiveTrinketCD  *Timer
	conjuredCD          *Timer
	replenishCategoryCD *Timer
	// Used by Automatic Crowd Pummeler and Druid's Catnip
	fiftyPercentHasteBuffCD *Timer
	// Used by Rapid Fire and Juju Flurry for some strange reason
	attackSpeedBuffCD *Timer

	Pets []*Pet // cached in AddPet, for advance()

	ActiveShapeShift *Aura // Some things can't be used in shapeshift forms

	// NextAbilityBuffCondition gates cooldowns that buff the next few abilities rather
	// than a window of time, like the Gnome racial Eureka!. Those are wasted on filler,
	// so a spec sets this to say when its best hits are lined up (a rogue at 5 combo
	// points with the energy for Eviscerate). Nil means use on cooldown.
	NextAbilityBuffCondition CooldownActivationCondition
}

// The player's level, max level when the proto leaves it unset.
func playerLevel(player *proto.Player) int32 {
	if player.Level <= 0 || player.Level > CharacterMaxLevel {
		return CharacterMaxLevel
	}
	return player.Level
}

func NewCharacter(party *Party, partyIndex int, player *proto.Player) Character {
	if player.Database != nil {
		addToDatabase(player.Database)
	}

	character := Character{
		Unit: Unit{
			Type:        PlayerUnit,
			Index:       int32(party.Index*5 + partyIndex),
			Level:       playerLevel(player),
			auraTracker: newAuraTracker(),
			PseudoStats: stats.NewPseudoStats(),
			Metrics:     NewUnitMetrics(),

			StatDependencyManager: stats.NewStatDependencyManager(),

			ReactionTime:            max(0, time.Duration(player.ReactionTimeMs)*time.Millisecond),
			ChannelClipDelay:        max(0, time.Duration(player.ChannelClipDelayMs)*time.Millisecond),
			DistanceFromTarget:      player.DistanceFromTarget,
			StartDistanceFromTarget: player.DistanceFromTarget,
		},

		Name:  player.Name,
		Race:  player.Race,
		Class: player.Class,
		Spec:  PlayerProtoToSpec(player),

		Equipment: ProtoToEquipment(player.Equipment),

		professions: [2]proto.Profession{
			player.Profession1,
			player.Profession2,
		},

		Party:      party,
		PartyIndex: partyIndex,

		majorCooldownManager: newMajorCooldownManager(player.Cooldowns),

		weaponSkillGaps: map[proto.CastType]float64{
			proto.CastType_CastTypeMainHand: float64(max(0, player.MainHandSkillGap)),
			proto.CastType_CastTypeOffHand:  float64(max(0, player.OffHandSkillGap)),
		},

		untrained: untrainedSpells(player.UntrainedSpells),

		itemUsesOff:    idSet(player.ItemUsesOff),
		itemEffectsOff: idSet(player.ItemEffectsOff),

		setBonusesOn:  player.SetBonusesOn,
		setBonusesOff: player.SetBonusesOff,
	}

	// We drop an off-hand weapon from a class that can't hold one, so it adds no stats, swings
	// or procs. The UI doesn't let us pick one, but a gear set from elsewhere can have it, like
	// the one-handers rotopt's gear search put in a shaman's off hand before 2026-10-08.
	if !CanDualWield(character.Class) && character.HasOHWeapon() {
		character.Equipment[proto.ItemSlot_ItemSlotOffHand] = Item{}
	}

	character.GCD = character.NewTimer()

	character.Label = fmt.Sprintf("%s (#%d)", character.Name, character.Index+1)

	character.PrimaryTalentTree = GetPrimaryTalentTreeIndex(player.TalentsString)

	character.Consumes = &proto.Consumes{}
	if player.Consumes != nil {
		character.Consumes = player.Consumes
	}
	character.ownRaidBuffs = player.RaidBuffs

	character.createIsbConfig(player)
	character.createStormstrikeConfig(player)

	character.baseStats = getBaseStatsCombo(character.Race, character.Class, character.Level)

	character.AddStats(character.baseStats)
	character.addUniversalStatDependencies()
	for i := range character.itemStatMultipliers {
		character.itemStatMultipliers[i] = 1
	}

	if player.BonusStats != nil {
		if player.BonusStats.Stats != nil {
			character.bonusStats = stats.FromFloatArray(player.BonusStats.Stats)
		}
		if player.BonusStats.PseudoStats != nil {
			ps := player.BonusStats.PseudoStats
			character.bonusMHDps = ps[proto.PseudoStat_PseudoStatMainHandDps]
			character.bonusOHDps = ps[proto.PseudoStat_PseudoStatOffHandDps]
			character.bonusRangedDps = ps[proto.PseudoStat_PseudoStatRangedDps]
			character.PseudoStats.BonusMHDps += character.bonusMHDps
			character.PseudoStats.BonusOHDps += character.bonusOHDps
			character.PseudoStats.BonusRangedDps += character.bonusRangedDps
			character.PseudoStats.AxesSkill += ps[proto.PseudoStat_PseudoStatAxesSkill]
			character.PseudoStats.SwordsSkill += ps[proto.PseudoStat_PseudoStatSwordsSkill]
			character.PseudoStats.DaggersSkill += ps[proto.PseudoStat_PseudoStatDaggersSkill]
			character.PseudoStats.UnarmedSkill += ps[proto.PseudoStat_PseudoStatUnarmedSkill]
			character.PseudoStats.MacesSkill += ps[proto.PseudoStat_PseudoStatMacesSkill]
			character.PseudoStats.TwoHandedAxesSkill += ps[proto.PseudoStat_PseudoStatTwoHandedAxesSkill]
			character.PseudoStats.TwoHandedSwordsSkill += ps[proto.PseudoStat_PseudoStatTwoHandedSwordsSkill]
			character.PseudoStats.TwoHandedMacesSkill += ps[proto.PseudoStat_PseudoStatTwoHandedMacesSkill]
			character.PseudoStats.PolearmsSkill += ps[proto.PseudoStat_PseudoStatPolearmsSkill]
			character.PseudoStats.StavesSkill += ps[proto.PseudoStat_PseudoStatStavesSkill]
			character.PseudoStats.ThrownSkill += ps[proto.PseudoStat_PseudoStatThrownSkill]
			character.PseudoStats.BowsSkill += ps[proto.PseudoStat_PseudoStatBowsSkill]
			character.PseudoStats.CrossbowsSkill += ps[proto.PseudoStat_PseudoStatCrossbowsSkill]
			character.PseudoStats.GunsSkill += ps[proto.PseudoStat_PseudoStatGunsSkill]
			character.PseudoStats.BonusPhysicalDamage += ps[proto.PseudoStat_BonusPhysicalDamage]
		}
	}

	character.PseudoStats.CanBlock = character.OffHand().WeaponType == proto.WeaponType_WeaponTypeShield
	character.PseudoStats.InFrontOfTarget = player.InFrontOfTarget

	if player.EnableItemSwap && player.ItemSwap != nil {
		character.enableItemSwap(player.ItemSwap)
	}

	return character
}

func (character *Character) applyEquipScaling(stat stats.Stat, multiplier float64) float64 {
	var oldValue = character.BaseEquipStats()[stat]
	character.itemStatMultipliers[stat] *= multiplier
	var newValue = character.BaseEquipStats()[stat]
	return newValue - oldValue
}

func (character *Character) ApplyEquipScaling(stat stats.Stat, multiplier float64) {
	var statDiff stats.Stats
	statDiff[stat] = character.applyEquipScaling(stat, multiplier)
	// Equipment stats already applied, so need to manually at the bonus to
	// the character now to ensure correct values
	if character.equipStatsApplied {
		character.AddStats(statDiff)
	}
}

func (character *Character) ApplyDynamicEquipScaling(sim *Simulation, stat stats.Stat, multiplier float64) {
	statDiff := character.applyEquipScaling(stat, multiplier)
	character.AddStatDynamic(sim, stat, statDiff)
}

func (character *Character) RemoveEquipScaling(stat stats.Stat, multiplier float64) {
	var statDiff stats.Stats
	statDiff[stat] = character.applyEquipScaling(stat, 1/multiplier)
	// Equipment stats already applied, so need to manually at the bonus to
	// the character now to ensure correct values
	if character.equipStatsApplied {
		character.AddStats(statDiff)
	}
}

func (character *Character) RemoveDynamicEquipScaling(sim *Simulation, stat stats.Stat, multiplier float64) {
	statDiff := character.applyEquipScaling(stat, 1/multiplier)
	character.AddStatDynamic(sim, stat, statDiff)
}

func (character *Character) EquipStats() stats.Stats {
	var baseEquipStats = character.Equipment.Stats()
	var bonusEquipStats = baseEquipStats.Add(character.bonusStats)
	return bonusEquipStats.DotProduct(character.itemStatMultipliers)
}

func (character *Character) BaseEquipStats() stats.Stats {
	var baseEquipStats = character.Equipment.BaseStats()
	var bonusEquipStats = baseEquipStats.Add(character.bonusStats)
	return bonusEquipStats.DotProduct(character.itemStatMultipliers)
}

// The enchants whose attack speed is melee only. Iron Counterweight (effect 34) casts Weapon
// Counterweight (7217), aura 319 (melee haste) alone. The other two haste enchants haste ranged
// too, and casts: Arcanum of Rapidity (2543, spell 22841) is auras 342 (melee and ranged haste)
// and 65 (casting) since hotfix push 115234, Minor Haste (931, spell 13928) auras 342 and 65
// since at least client 70938. assets/db_inputs/forever_enchants.json, client 1.60.1.71619+hf;
// TestMeleeOnlyHasteEnchants and TestCastingHasteEnchants check every haste enchant of the
// database against it.
//
// An enchant's attack speed (342, 319, 140) stacks with every other. Its casting speed is
// aura 65, A_MOD_CASTING_SPEED_NOT_STACK: only the largest of those counts (Unit.
// AddCastSpeedNotStack), so Arcanum on head and legs with Minor Haste on the gloves is 1%, as is
// any of them beside a tier set's 1% (1300934, 1300945, 1300951, 1300957, 1300968).
var meleeOnlyHasteEnchants = map[int32]bool{34: true}

func (character *Character) applyEquipment() {
	if character.equipStatsApplied {
		panic("Equipment stats already applied to character!")
	}
	equipStats := character.EquipStats()
	if character.Env.IsForever() {
		equipStats = character.addEquipRatings(equipStats)
		equipStats = character.unifyEquipHitAndCrit(equipStats)
	}
	// The enchants' casting speed doesn't stack (AddCastSpeedNotStack below), so the SpellHaste
	// stat, which only shows it, counts the largest one too.
	sum, largest := 0.0, 0.0
	for _, item := range character.Equipment {
		sum += item.Enchant.Stats[stats.SpellHaste]
		largest = max(largest, item.Enchant.Stats[stats.SpellHaste])
	}
	equipStats[stats.SpellHaste] -= sum - largest
	character.AddStats(equipStats)
	character.equipStatsApplied = true

	for _, item := range character.Equipment {
		if item.Stats[stats.MeleeHaste] != 0 {
			character.PseudoStats.MeleeSpeedMultiplier *= 1 + item.Stats[stats.MeleeHaste]/100
			character.PseudoStats.RangedSpeedMultiplier *= 1 + item.Stats[stats.MeleeHaste]/100
		}

		if item.Enchant.Stats[stats.MeleeHaste] != 0 {
			character.PseudoStats.MeleeSpeedMultiplier *= 1 + item.Enchant.Stats[stats.MeleeHaste]/100
			if !meleeOnlyHasteEnchants[item.Enchant.EffectID] {
				character.PseudoStats.RangedSpeedMultiplier *= 1 + item.Enchant.Stats[stats.MeleeHaste]/100
			}
		}

		if item.Stats[stats.SpellHaste] != 0 {
			character.PseudoStats.CastSpeedMultiplier *= 1 + item.Stats[stats.SpellHaste]/100
		}

		if item.Enchant.Stats[stats.SpellHaste] != 0 {
			character.AddCastSpeedNotStack(1 + item.Enchant.Stats[stats.SpellHaste]/100)
		}

		character.PseudoStats.BonusPhysicalDamage += item.BonusPhysicalDamage
	}

	// Haste in the bonus stats (the stat weights' and rotopt's EP runs) hastes as gear haste does.
	// RangedSwingSpeed and the cast speed read the stats until they stopped counting gear haste
	// twice, and this keeps the weight they gave ranged and spell haste. Melee speed never read
	// the stat, so melee haste weighed 0 until it went in here too.
	if bonus := character.bonusStats[stats.MeleeHaste]; bonus != 0 {
		character.PseudoStats.MeleeSpeedMultiplier *= 1 + bonus/100
		character.PseudoStats.RangedSpeedMultiplier *= 1 + bonus/100
	}
	if bonus := character.bonusStats[stats.SpellHaste]; bonus != 0 {
		character.PseudoStats.CastSpeedMultiplier *= 1 + bonus/100
	}

}

func (character *Character) addUniversalStatDependencies() {
	character.AddStat(stats.Health, 20-10*20)
	character.AddStatDependency(stats.Stamina, stats.Health, 10)
	character.AddStatDependency(stats.Agility, stats.Armor, 2)
	character.AddStatDependency(stats.Defense, stats.Dodge, MissDodgeParryBlockCritChancePerDefense)
	character.AddStatDependency(stats.Defense, stats.Parry, MissDodgeParryBlockCritChancePerDefense)
	character.AddStatDependency(stats.Defense, stats.Block, MissDodgeParryBlockCritChancePerDefense)

	character.AddStat(stats.Parry, 5*ParryRatingPerParryChance)
	character.AddStat(stats.Block, 5*BlockRatingPerBlockChance)
}

// Under Forever each point of Stamina above 20 gives a player 15 health (was 10): Blizzard's
// "WoW Forever Hotfixes - December 1, 2026" (t/2403040), "Stamina now provides 15 health per point
// (was 10 health per point) of Stamina above 20 points of Stamina." The note names players, so a
// pet keeps addUniversalStatDependencies' 10 (it never comes through here; user ruling 2026-12-03,
// standards 45, notes.md Need to Verify). On top of those 10, so
// the first 20 Stamina still give 1 health each: 20 - 15*20 in all.
const ForeverHealthPerStamina = 15.0

func (character *Character) addForeverStaminaHealth() {
	extra := ForeverHealthPerStamina - 10
	character.AddStat(stats.Health, -extra*20)
	character.AddStatDependency(stats.Stamina, stats.Health, extra)
}

func (character *Character) applyWeaponSkills() {
	for _, item := range character.Equipment {
		character.PseudoStats.AxesSkill += item.WeaponSkills[int32(proto.WeaponSkill_WeaponSkillAxes)]
		character.PseudoStats.SwordsSkill += item.WeaponSkills[int32(proto.WeaponSkill_WeaponSkillSwords)]
		character.PseudoStats.MacesSkill += item.WeaponSkills[int32(proto.WeaponSkill_WeaponSkillMaces)]
		character.PseudoStats.DaggersSkill += item.WeaponSkills[int32(proto.WeaponSkill_WeaponSkillDaggers)]
		character.PseudoStats.UnarmedSkill += item.WeaponSkills[int32(proto.WeaponSkill_WeaponSkillUnarmed)]
		character.PseudoStats.TwoHandedAxesSkill += item.WeaponSkills[int32(proto.WeaponSkill_WeaponSkillTwoHandedAxes)]
		character.PseudoStats.TwoHandedSwordsSkill += item.WeaponSkills[int32(proto.WeaponSkill_WeaponSkillTwoHandedSwords)]
		character.PseudoStats.TwoHandedMacesSkill += item.WeaponSkills[int32(proto.WeaponSkill_WeaponSkillTwoHandedMaces)]
		character.PseudoStats.PolearmsSkill += item.WeaponSkills[int32(proto.WeaponSkill_WeaponSkillPolearms)]
		character.PseudoStats.StavesSkill += item.WeaponSkills[int32(proto.WeaponSkill_WeaponSkillStaves)]
		character.PseudoStats.ThrownSkill += item.WeaponSkills[int32(proto.WeaponSkill_WeaponSkillThrown)]
		character.PseudoStats.BowsSkill += item.WeaponSkills[int32(proto.WeaponSkill_WeaponSkillBows)]
		character.PseudoStats.CrossbowsSkill += item.WeaponSkills[int32(proto.WeaponSkill_WeaponSkillCrossbows)]
		character.PseudoStats.GunsSkill += item.WeaponSkills[int32(proto.WeaponSkill_WeaponSkillGuns)]
		character.PseudoStats.FeralCombatSkill += item.WeaponSkills[int32(proto.WeaponSkill_WeaponSkillFeralCombat)]
	}
}

// Returns a partially-filled PlayerStats proto for use in the CharacterStats api call.
func (character *Character) applyAllEffects(agent Agent, raidBuffs *proto.RaidBuffs, partyBuffs *proto.PartyBuffs, individualBuffs *proto.IndividualBuffs) *proto.PlayerStats {
	playerStats := &proto.PlayerStats{}

	measureStats := func() *proto.UnitStats {
		return &proto.UnitStats{
			Stats:       character.SortAndApplyStatDependencies(character.stats).ToFloatArray(),
			PseudoStats: character.GetPseudoStatsProto(),
		}
	}

	if character.Env.IsForever() {
		character.addForeverStaminaHealth()
	}
	applyRaceEffects(agent)
	character.applyBuildPhaseAuras(CharacterBuildPhaseBase)
	playerStats.BaseStats = measureStats()

	character.applyEquipment()
	character.applyWeaponSkills()
	character.applyItemEffects(agent)
	character.applyItemSetBonusEffects(agent)
	character.applyLevelingHeals()
	character.applyBuildPhaseAuras(CharacterBuildPhaseGear)
	playerStats.GearStats = measureStats()

	agent.ApplyTalents()
	character.applyBuildPhaseAuras(CharacterBuildPhaseTalents)
	playerStats.TalentsStats = measureStats()

	applyBuffEffects(agent, agent.GetCharacter().GetFaction(), raidBuffs, partyBuffs, individualBuffs)
	character.applyBuildPhaseAuras(CharacterBuildPhaseBuffs)
	playerStats.BuffsStats = measureStats()

	applyConsumeEffects(agent, raidBuffs)
	character.applyBuildPhaseAuras(CharacterBuildPhaseConsumes)
	playerStats.ConsumesStats = measureStats()
	character.clearBuildPhaseAuras(CharacterBuildPhaseAll)

	for _, petAgent := range character.PetAgents {
		applyPetBuffEffects(petAgent, character.GetFaction(), raidBuffs, partyBuffs, individualBuffs)
	}

	return playerStats
}
func (character *Character) applyBuildPhaseAuras(phase CharacterBuildPhase) {
	sim := Simulation{}
	character.Env.MeasuringStats = true
	for _, aura := range character.auras {
		if aura.BuildPhase.Matches(phase) {
			aura.Activate(&sim)
		}
	}
	character.Env.MeasuringStats = false
}
func (character *Character) clearBuildPhaseAuras(phase CharacterBuildPhase) {
	sim := Simulation{}
	character.Env.MeasuringStats = true
	for _, aura := range character.auras {
		if aura.BuildPhase.Matches(phase) {
			aura.Deactivate(&sim)
		}
	}
	character.Env.MeasuringStats = false
}

// Apply effects from all equipped core.
func (character *Character) applyItemEffects(agent Agent) {
	for slot, eq := range character.Equipment {
		if applyItemEffect, ok := itemEffects[eq.ID]; ok && !character.itemEffectsOff[eq.ID] {
			character.applyingItem = eq.ID
			applyItemEffect(agent)
			character.applyingItem = 0
		}

		if applyEnchantEffect, ok := enchantEffects[eq.Enchant.EffectID]; ok {
			applyEnchantEffect(agent)
		}

		if applyWeaponEffect, ok := weaponEffects[eq.Enchant.EffectID]; ok {
			character.Equipment[slot].weaponBonusDamage += character.applyWeaponEffect(agent, applyWeaponEffect, proto.ItemSlot(slot), true)
		}
	}

	// The swap set's weapons get their effects too: a weapon's proc goes by the hands that hold it
	// (NewItemPPMManager) and its use works only while we wear it (ItemSwap.finalize).
	if character.ItemSwap.IsEnabled() {
		offset := int(proto.ItemSlot_ItemSlotMainHand)
		for i := range character.ItemSwap.unEquippedItems {
			item := &character.ItemSwap.unEquippedItems[i]
			if applyItemEffect, ok := itemEffects[item.ID]; ok && !character.itemEffectsOff[item.ID] && !character.wearsWeapon(item.ID) {
				character.applyingItem = item.ID
				applyItemEffect(agent)
				character.applyingItem = 0
			}

			if applyEnchantEffect, ok := enchantEffects[item.Enchant.EffectID]; ok {
				applyEnchantEffect(agent)
			}

			if applyWeaponEffect, ok := weaponEffects[item.Enchant.EffectID]; ok {
				item.weaponBonusDamage += character.applyWeaponEffect(agent, applyWeaponEffect, proto.ItemSlot(offset+i), false)
			}
		}
	}
}

// applyWeaponEffect applies an enchant's weapon effect and returns the flat damage it added to
// the slot's swing weapon. For an enchant on a weapon of the swap set (keep false) we take the
// damage back off the weapon we wear, and the swap adds it when it puts that weapon on.
func (character *Character) applyWeaponEffect(agent Agent, effect ApplyWeaponEffect, slot proto.ItemSlot, keep bool) float64 {
	aa := &character.AutoAttacks
	mh, oh, ranged := *aa.MH(), *aa.OH(), *aa.Ranged()
	effect(agent, slot)

	bonus := 0.0
	switch slot {
	case proto.ItemSlot_ItemSlotMainHand:
		bonus = aa.MH().BaseDamageMin - mh.BaseDamageMin
	case proto.ItemSlot_ItemSlotOffHand:
		bonus = aa.OH().BaseDamageMin - oh.BaseDamageMin
	case proto.ItemSlot_ItemSlotRanged:
		bonus = aa.Ranged().BaseDamageMin - ranged.BaseDamageMin
	}
	if !keep {
		*aa.MH(), *aa.OH(), *aa.Ranged() = mh, oh, ranged
	}
	return bonus
}

func (character *Character) AddPet(pet PetAgent) {
	if character.Env != nil {
		panic("Pets must be added during construction!")
	}

	character.PetAgents = append(character.PetAgents, pet)
	character.Pets = append(character.Pets, pet.GetPet())
}

func (character *Character) GetBaseStats() stats.Stats {
	return character.baseStats
}

func (character *Character) AddRaidBuffs(_ *proto.RaidBuffs) {
}

const (
	AtieshGreatstaffMage    = 22589
	AtieshGreatstaffWarlock = 22630
	AtieshGreatstaffPriest  = 22631
	AtieshGreatstaffDruid   = 22632
)

func (character *Character) AddPartyBuffs(_ *proto.PartyBuffs) {
}

// addItemPartyBuffs adds what the character's items give the party (Atiesh). It runs once
// for each player, whether or not the class has its own AddPartyBuffs.
func (character *Character) addItemPartyBuffs(partyBuffs *proto.PartyBuffs) {
	switch character.MainHand().ID {
	case AtieshGreatstaffMage:
		partyBuffs.AtieshMage += 1
	case AtieshGreatstaffWarlock:
		partyBuffs.AtieshWarlock += 1
	case AtieshGreatstaffPriest:
		partyBuffs.AtieshPriest += 1
	case AtieshGreatstaffDruid:
		partyBuffs.AtieshDruid += 1
	}
}

func (character *Character) initialize(agent Agent) {
	character.majorCooldownManager.initialize(character)
	character.ItemSwap.initialize(character)

	character.gcdAction = &PendingAction{
		Priority: ActionPriorityGCD,
		OnAction: func(sim *Simulation) {
			if hc := &character.Hardcast; hc.Expires != startingCDTime && !character.IsCasting(sim) {
				// The cast that completes is another event, on top of this wake-up.
				sim.events++
				hc.Expires = startingCDTime
				sim.sightEpoch++
				if hc.OnComplete != nil {
					hc.OnComplete(sim, hc.Target)
				}
			}

			if sim.CurrentTime < 0 {
				return
			}

			if sim.Options.Interactive {
				if character.GCD.IsReady(sim) {
					sim.NeedsInput = true
				}
				return
			}

			if character.Rotation != nil {
				character.Rotation.doNextActionOnWakeUp(sim)
				return
			}
		},
	}
}

func (character *Character) Finalize() {
	if character.Env.IsFinalized() {
		return
	}

	character.PseudoStats.ParryHaste = character.PseudoStats.CanParry

	character.Unit.finalize()

	character.majorCooldownManager.finalize()
	character.ItemSwap.finalize()
}

func (character *Character) FillPlayerStats(playerStats *proto.PlayerStats) {
	if playerStats == nil {
		return
	}

	character.applyBuildPhaseAuras(CharacterBuildPhaseAll)
	playerStats.FinalStats = &proto.UnitStats{
		Stats:       character.GetStats().ToFloatArray(),
		PseudoStats: character.GetPseudoStatsProto(),
	}
	character.clearBuildPhaseAuras(CharacterBuildPhaseAll)
	playerStats.Sets = character.GetActiveSetBonusNames()

	playerStats.Metadata = character.GetMetadata()
	for _, pet := range character.Pets {
		playerStats.Pets = append(playerStats.Pets, &proto.PetStats{
			Metadata: pet.GetMetadata(),
		})
	}

	if character.Rotation != nil {
		playerStats.RotationStats = character.Rotation.getStats()
	}
	playerStats.Warnings = character.SetupWarnings
}

func (character *Character) reset(sim *Simulation, agent Agent) {
	character.Unit.reset(sim, agent)
	character.majorCooldownManager.reset(sim)
	character.ItemSwap.reset(sim)
	character.totemWeaponSlot.reset()
	character.CurrentTarget = character.defaultTarget

	agent.Reset(sim)

	for _, petAgent := range character.PetAgents {
		petAgent.GetPet().reset(sim, petAgent)
	}

	// Every unit starts the iteration at full health. Unit.reset filled the bar before the agent's
	// Reset, which can still raise max health (a bear's form, a stance or buff the class applies
	// there), and that would start the fight short of full.
	character.healthBar.reset(sim)
}

func (character *Character) HasProfession(prof proto.Profession) bool {
	return prof == character.professions[0] || prof == character.professions[1]
}

// idSet is the IDs as a set, or nil when there are none.
func idSet(ids []int32) map[int32]bool {
	if len(ids) == 0 {
		return nil
	}
	set := make(map[int32]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	return set
}

func (character *Character) HasTrinketEquipped(itemID int32) bool {
	return character.Trinket1().ID == itemID ||
		character.Trinket2().ID == itemID
}

func (character *Character) HasRingEquipped(itemID int32) bool {
	return character.Finger1().ID == itemID || character.Finger2().ID == itemID
}

// Returns the MH weapon if one is equipped, and null otherwise.
func (character *Character) GetMHWeapon() *Item {
	weapon := character.MainHand()
	if weapon.ID == 0 {
		return nil
	}
	return weapon
}
func (character *Character) HasMHWeapon() bool {
	return character.GetMHWeapon() != nil
}

// Returns the OH weapon if one is equipped, and null otherwise. Note that
// shields / Held-in-off-hand items are NOT counted as weapons in this function.
func (character *Character) GetOHWeapon() *Item {
	weapon := character.OffHand()
	if weapon.ID == 0 ||
		weapon.WeaponType == proto.WeaponType_WeaponTypeShield ||
		weapon.WeaponType == proto.WeaponType_WeaponTypeOffHand {
		return nil
	} else {
		return weapon
	}
}
func (character *Character) HasOHWeapon() bool {
	return character.GetOHWeapon() != nil
}

// CanDualWield tells whether the class can hold a weapon in the off hand.
//
// Only warriors, rogues and hunters can. The other classes hold only a shield or an item held
// in the off hand there. Forever keeps this for shamans and paladins (the user, 2026-10-08),
// and its shaman tree has no Dual Wield talent. The UI's canDualWield in
// ui/core/proto_utils/utils.ts has the same list.
func CanDualWield(class proto.Class) bool {
	return class == proto.Class_ClassWarrior || class == proto.Class_ClassRogue || class == proto.Class_ClassHunter
}

// Returns the ranged weapon if one is equipped, and null otherwise.
func (character *Character) GetRangedWeapon() *Item {
	weapon := character.Ranged()
	if weapon.ID == 0 ||
		weapon.RangedWeaponType == proto.RangedWeaponType_RangedWeaponTypeIdol ||
		weapon.RangedWeaponType == proto.RangedWeaponType_RangedWeaponTypeLibram ||
		weapon.RangedWeaponType == proto.RangedWeaponType_RangedWeaponTypeTotem {
		return nil
	} else {
		return weapon
	}
}
func (character *Character) HasRangedWeapon() bool {
	return character.GetRangedWeapon() != nil
}

func (character *Character) GetProcMaskForEnchant(effectID int32) ProcMask {
	return character.getProcMaskFor(func(weapon *Item) bool {
		return weapon.Enchant.EffectID == effectID
	})
}

func (character *Character) GetProcMaskForItem(itemID int32) ProcMask {
	return character.getProcMaskFor(func(weapon *Item) bool {
		return weapon.ID == itemID
	})
}

func (character *Character) GetProcMaskForTypes(weaponTypes ...proto.WeaponType) ProcMask {
	return character.getProcMaskFor(func(weapon *Item) bool {
		return weapon == nil || slices.Contains(weaponTypes, weapon.WeaponType)
	})
}

func (character *Character) getProcMaskFor(pred func(weapon *Item) bool) ProcMask {
	mask := ProcMaskUnknown
	if pred(character.MainHand()) {
		mask |= ProcMaskMeleeMH
	}
	if pred(character.OffHand()) {
		mask |= ProcMaskMeleeOH
	}
	if pred(character.Ranged()) {
		mask |= ProcMaskRanged
	}
	return mask
}

func (character *Character) doneIteration(sim *Simulation) {
	// Need to do pets first, so we can add their results to the owners.
	for _, pet := range character.Pets {
		pet.doneIteration(sim)
		character.Metrics.AddFinalPetMetrics(&pet.Metrics)
	}

	character.Unit.doneIteration(sim)
}

func (character *Character) GetPseudoStatsProto() []float64 {
	return []float64{
		proto.PseudoStat_PseudoStatMainHandDps:          character.AutoAttacks.MH().DPS(),
		proto.PseudoStat_PseudoStatOffHandDps:           character.AutoAttacks.OH().DPS(),
		proto.PseudoStat_PseudoStatRangedDps:            character.AutoAttacks.Ranged().DPS(),
		proto.PseudoStat_PseudoStatBlockValueMultiplier: character.PseudoStats.BlockValueMultiplier,
		proto.PseudoStat_PseudoStatAxesSkill:            float64(character.PseudoStats.AxesSkill),
		proto.PseudoStat_PseudoStatSwordsSkill:          float64(character.PseudoStats.SwordsSkill),
		proto.PseudoStat_PseudoStatMacesSkill:           float64(character.PseudoStats.MacesSkill),
		proto.PseudoStat_PseudoStatDaggersSkill:         float64(character.PseudoStats.DaggersSkill),
		proto.PseudoStat_PseudoStatUnarmedSkill:         float64(character.PseudoStats.UnarmedSkill),
		proto.PseudoStat_PseudoStatTwoHandedAxesSkill:   float64(character.PseudoStats.TwoHandedAxesSkill),
		proto.PseudoStat_PseudoStatTwoHandedSwordsSkill: float64(character.PseudoStats.TwoHandedSwordsSkill),
		proto.PseudoStat_PseudoStatTwoHandedMacesSkill:  float64(character.PseudoStats.TwoHandedMacesSkill),
		proto.PseudoStat_PseudoStatPolearmsSkill:        float64(character.PseudoStats.PolearmsSkill),
		proto.PseudoStat_PseudoStatStavesSkill:          float64(character.PseudoStats.StavesSkill),
		proto.PseudoStat_PseudoStatThrownSkill:          float64(character.PseudoStats.ThrownSkill),
		proto.PseudoStat_PseudoStatBowsSkill:            float64(character.PseudoStats.BowsSkill),
		proto.PseudoStat_PseudoStatCrossbowsSkill:       float64(character.PseudoStats.CrossbowsSkill),
		proto.PseudoStat_PseudoStatGunsSkill:            float64(character.PseudoStats.GunsSkill),
		proto.PseudoStat_PseudoStatFeralCombatSkill:     float64(character.PseudoStats.FeralCombatSkill),

		proto.PseudoStat_PseudoStatSchoolHitArcane: float64(character.PseudoStats.SchoolBonusHitChance[stats.SchoolIndexArcane]),
		proto.PseudoStat_PseudoStatSchoolHitFire:   float64(character.PseudoStats.SchoolBonusHitChance[stats.SchoolIndexFire]),
		proto.PseudoStat_PseudoStatSchoolHitFrost:  float64(character.PseudoStats.SchoolBonusHitChance[stats.SchoolIndexFrost]),
		proto.PseudoStat_PseudoStatSchoolHitHoly:   float64(character.PseudoStats.SchoolBonusHitChance[stats.SchoolIndexHoly]),
		proto.PseudoStat_PseudoStatSchoolHitNature: float64(character.PseudoStats.SchoolBonusHitChance[stats.SchoolIndexNature]),
		proto.PseudoStat_PseudoStatSchoolHitShadow: float64(character.PseudoStats.SchoolBonusHitChance[stats.SchoolIndexShadow]),

		proto.PseudoStat_PseudoStatMeleeSpeedMultiplier:  float64(character.PseudoStats.MeleeSpeedMultiplier),
		proto.PseudoStat_PseudoStatRangedSpeedMultiplier: float64(character.PseudoStats.RangedSpeedMultiplier),
		proto.PseudoStat_PseudoStatBlockValuePerStrength: float64(character.PseudoStats.BlockValuePerStrength),

		proto.PseudoStat_BonusPhysicalDamage: float64(character.PseudoStats.BonusPhysicalDamage),
	}
}

func (character *Character) GetMetricsProto() *proto.UnitMetrics {
	metrics := character.Metrics.ToProto()
	metrics.Name = character.Name
	metrics.UnitIndex = character.UnitIndex
	metrics.Auras = character.auraTracker.GetMetricsProto()
	if character.aggro != nil {
		metrics.Aggro = character.aggro.toProto()
	}
	if character.tankScore != nil {
		metrics.TankScore = character.tankScore.toProto()
	}

	metrics.Pets = make([]*proto.UnitMetrics, len(character.Pets))
	for i, pet := range character.Pets {
		metrics.Pets[i] = pet.GetMetricsProto()
	}

	return metrics
}

func (character *Character) GetDefensiveTrinketCD() *Timer {
	return character.GetOrInitTimer(&character.defensiveTrinketCD)
}
func (character *Character) GetOffensiveTrinketCD() *Timer {
	return character.GetOrInitTimer(&character.offensiveTrinketCD)
}
func (character *Character) GetConjuredCD() *Timer {
	return character.GetOrInitTimer(&character.conjuredCD)
}

// GetReplenishCategoryCD is spell category 30's timer: a 60 s cooldown that the mana gems, Demonic
// Rune and the Healthstones share (client 1.60.1.71037 SpellCategories and SpellCooldowns). The
// client puts Robe of the Archmage's Replenish Mana in it too, but Forever's logs show the robe
// waiting for none of them (user ruling 2026-12-25). The gems' and runes' own 2 min item category
// is the conjured timer.
func (character *Character) GetReplenishCategoryCD() *Timer {
	return character.GetOrInitTimer(&character.replenishCategoryCD)
}
func (character *Character) GetAttackSpeedBuffCD() *Timer {
	return character.GetOrInitTimer(&character.attackSpeedBuffCD)
}
func (character *Character) GetFiftyPercentHasteBuffCD() *Timer {
	return character.GetOrInitTimer(&character.fiftyPercentHasteBuffCD)
}

func (character *Character) IsShapeshifted() bool {
	return character.ActiveShapeShift != nil
}

// canUseItemsInForm says whether potions, runes and similar consumables can be used without
// leaving a shapeshift form. Forever allows it ("All potions and almost all similar consumables
// are now useable while shapeshifted and do not cancel the Druid's shapeshift", Blizzard's
// World of Warcraft: Forever class deep dive, Druid; client 1.60.1.70338 also flags Cat, Bear and
// Moonkin Form CanUseItems in SpellShapeshiftForm). Explosives flagged NOT_SHAPESHIFTED stay unusable in
// form (explosiveUsableInForm).
func (character *Character) canUseItemsInForm() bool {
	return !character.IsShapeshifted() || character.Env.IsForever()
}

func (character *Character) CancelShapeshift(sim *Simulation) {
	if character.ActiveShapeShift != nil {
		character.ActiveShapeShift.Deactivate(sim)
	}
}

func (character *Character) SetShapeshift(aura *Aura) {
	if aura != nil && character.ActiveShapeShift != nil {
		panic("Tried to set shapeshift while already shapeshifted!")
	}
	character.ActiveShapeShift = aura
}

// Returns the talent tree (0, 1, or 2) of the tree with the most points.
//
// talentStr is expected to be a wowhead-formatted talent string, e.g.
// "12123131-123123123-123123213"
func GetPrimaryTalentTreeIndex(talentStr string) uint8 {
	trees := strings.Split(talentStr, "-")
	bestTree := 0
	bestTreePoints := 0

	for treeIdx, treeStr := range trees {
		points := 0
		for talentIdx := 0; talentIdx < len(treeStr); talentIdx++ {
			v, _ := strconv.Atoi(string(treeStr[talentIdx]))
			points += v
		}

		if points > bestTreePoints {
			bestTreePoints = points
			bestTree = treeIdx
		}
	}

	return uint8(bestTree)
}

// Uses proto reflection to set fields in a talents proto (e.g. MageTalents,
// WarriorTalents) based on a talentsStr. treeSizes should contain the number
// of talents in each tree, usually around 30. This is needed because talent
// strings truncate 0's at the end of each tree, so we can't infer the start index
// of the tree from the string.
// FillTalents fills the class's talents from the talents string, like FillTalentsProto, and
// keeps them for the rotation's Talent Points.
func (character *Character) FillTalents(data protoreflect.Message, talentsStr string, treeSizes [3]int) {
	FillTalentsProto(data, talentsStr, treeSizes)
	character.talents = data
}

// TalentPoints is the points we have in a talent, by its field name in the class's talents
// proto ("maelstromWeapon" or "maelstrom_weapon"), and whether the class has that talent.
func (character *Character) TalentPoints(name string) (int32, bool) {
	if character.talents == nil {
		return 0, false
	}
	fields := character.talents.Descriptor().Fields()
	fd := fields.ByJSONName(name)
	if fd == nil {
		fd = fields.ByName(protoreflect.Name(name))
	}
	if fd == nil {
		return 0, false
	}
	value := character.talents.Get(fd)
	if fd.Kind() == protoreflect.BoolKind {
		if value.Bool() {
			return 1, true
		}
		return 0, true
	}
	return int32(value.Int()), true
}

func FillTalentsProto(data protoreflect.Message, talentsStr string, treeSizes [3]int) {
	treeStrs := strings.Split(talentsStr, "-")
	fieldDescriptors := data.Descriptor().Fields()

	var offset int
	for treeIdx, treeStr := range treeStrs {
		for talentIdx, talentValStr := range treeStr {
			talentVal, _ := strconv.Atoi(string(talentValStr))
			fd := fieldDescriptors.ByNumber(protowire.Number(offset + talentIdx + 1))
			if fd.Kind() == protoreflect.BoolKind {
				data.Set(fd, protoreflect.ValueOfBool(talentVal == 1))
			} else { // Int32Kind
				data.Set(fd, protoreflect.ValueOfInt32(int32(talentVal)))
			}
		}
		offset += treeSizes[treeIdx]
	}
}
