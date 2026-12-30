package core

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
	googleProto "google.golang.org/protobuf/proto"
)

type BuffName int32

const (
	// General Buffs
	ArcaneIntellect BuffName = iota
	BattleShout
	BlessingOfMight
	BlessingOfWisdom
	HornOfLordaeron
	BloodPact
	CommandingShout
	DevotionAura
	DivineSpirit
	GraceOfAir
	MarkOfTheWild
	PowerWordFortitude
	StrengthOfEarth
	Windfury
	SanctityAura
	BattleSquawk

	// Resistance
	AspectOfTheWild
	FireResistanceAura
	FireResistanceTotem
	FrostResistanceTotem
	FrostResistanceAura
	NatureResistanceTotem
	ShadowProtection
	ShadowResistanceAura

	// Scrolls
	ScrollOfAgility
	ScrollOfIntellect
	ScrollOfSpirit
	ScrollOfStrength
	ScrollOfStamina
	ScrollOfProtection
)

// Stats from buffs pre-tristate buffs
var BuffSpellValues = map[BuffName]stats.Stats{
	ArcaneIntellect: {
		stats.Intellect: 31,
	},
	DivineSpirit: {
		stats.Spirit: 40,
	},
	AspectOfTheWild: {
		stats.NatureResistance: 60,
	},
	BattleShout: {
		stats.AttackPower: TernaryFloat64(IncludeAQ, 232, 193),
	},
	BlessingOfMight: {
		stats.AttackPower: TernaryFloat64(IncludeAQ, 185, 155),
	},
	BlessingOfWisdom: {
		stats.MP5: TernaryFloat64(IncludeAQ, 33, 30),
	},
	HornOfLordaeron: {
		stats.Strength: TernaryFloat64(IncludeAQ, 89, 70.15),
		stats.Agility:  TernaryFloat64(IncludeAQ, 89, 70.15),
	},
	BloodPact: {
		stats.Stamina: 42,
	},
	CommandingShout: {
		stats.Stamina: 42,
	},
	DevotionAura: {
		stats.BonusArmor: 735,
	},
	// Forever's rank 3 gives 89 Agility, up from Classic's 77.
	GraceOfAir: {
		stats.Agility: 89,
	},
	FireResistanceAura: {
		stats.FireResistance: 60,
	},
	FireResistanceTotem: {
		stats.FireResistance: 60,
	},
	FrostResistanceAura: {
		stats.FrostResistance: 60,
	},
	FrostResistanceTotem: {
		stats.FrostResistance: 60,
	},
	MarkOfTheWild: {
		stats.BonusArmor:       285,
		stats.Stamina:          12,
		stats.Agility:          12,
		stats.Strength:         12,
		stats.Intellect:        12,
		stats.Spirit:           12,
		stats.ArcaneResistance: 20,
		stats.ShadowResistance: 20,
		stats.NatureResistance: 20,
		stats.FireResistance:   20,
		stats.FrostResistance:  20,
	},
	NatureResistanceTotem: {
		stats.NatureResistance: 60,
	},
	PowerWordFortitude: {
		stats.Stamina: 54,
	},
	ShadowProtection: {
		stats.ShadowResistance: 60,
	},
	ShadowResistanceAura: {
		stats.ShadowResistance: 60,
	},
	// Forever's rank 5 gives 53 Strength, down from Classic's 77.
	StrengthOfEarth: {
		stats.Strength: 53,
	},
	ScrollOfAgility: {
		stats.Agility: 17,
	},
	ScrollOfIntellect: {
		stats.Intellect: 16,
	},
	ScrollOfSpirit: {
		stats.Spirit: 15,
	},
	ScrollOfStamina: {
		stats.Stamina: 16,
	},
	ScrollOfStrength: {
		stats.Strength: 17,
	},
	ScrollOfProtection: {
		stats.BonusArmor: 240,
	},
}

type ExtraOnGain func(aura *Aura, sim *Simulation)
type ExtraOnExpire func(aura *Aura, sim *Simulation)

type BuffConfig struct {
	Category string
	Stats    []StatConfig
	// Hacky way to allow Pseudostat mods
	ExtraOnGain   ExtraOnGain
	ExtraOnExpire ExtraOnExpire
}

type StatConfig struct {
	Stat             stats.Stat
	Amount           float64
	IsMultiplicative bool
}

// Create an exclusive effect that tries to determine within-category priority based on the value of stats provided.
func makeExclusiveBuff(aura *Aura, config BuffConfig) {
	aura.BuildPhase = CharacterBuildPhaseBuffs

	startingStats := aura.Unit.GetStats()
	bonusStats := stats.Stats{}
	statDeps := []*stats.StatDependency{}
	for _, statConfig := range config.Stats {
		if statConfig.IsMultiplicative {
			startingStats[statConfig.Stat] *= statConfig.Amount
			statDeps = append(statDeps, aura.Unit.NewDynamicMultiplyStat(statConfig.Stat, statConfig.Amount))
		} else {
			startingStats[statConfig.Stat] += statConfig.Amount
			bonusStats[statConfig.Stat] += statConfig.Amount
		}
	}

	totalStats := 0.0
	for _, amount := range startingStats {
		totalStats += amount
	}

	aura.NewExclusiveEffect(config.Category, false, ExclusiveEffect{
		Priority: totalStats,
		OnGain: func(ee *ExclusiveEffect, sim *Simulation) {
			aura.Unit.AddBuildPhaseStatsDynamic(sim, bonusStats)

			for _, dep := range statDeps {
				ee.Aura.Unit.EnableBuildPhaseStatDep(sim, dep)
			}

			if config.ExtraOnGain != nil {
				config.ExtraOnGain(ee.Aura, sim)
			}
		},
		OnExpire: func(ee *ExclusiveEffect, sim *Simulation) {
			aura.Unit.AddBuildPhaseStatsDynamic(sim, bonusStats.Multiply(-1))

			for _, dep := range statDeps {
				ee.Aura.Unit.DisableBuildPhaseStatDep(sim, dep)
			}

			if config.ExtraOnExpire != nil {
				config.ExtraOnExpire(ee.Aura, sim)
			}
		},
	})
}

// Applies buffs that affect individual players.
func applyBuffEffects(agent Agent, playerFaction proto.Faction, raidBuffs *proto.RaidBuffs, partyBuffs *proto.PartyBuffs, individualBuffs *proto.IndividualBuffs) {
	character := agent.GetCharacter()
	isAlliance := playerFaction == proto.Faction_Alliance
	isHorde := playerFaction == proto.Faction_Horde
	// Forever has Paladins and Shamans on both sides (Dwarf Shaman, Undead Paladin), so
	// blessings and totems reach every raid. The faction only decides which races you
	// can pick.
	if character.Env.IsForever() {
		isAlliance, isHorde = true, true
	}
	bonusResist := float64(0)

	if raidBuffs.ArcaneBrilliance {
		if character.Env.IsForever() {
			character.AddStat(stats.Intellect, foreverArcaneIntellect[HighestRankAt(character.Level, foreverArcaneIntellectLevel[:])])
		} else {
			character.AddStats(BuffSpellValues[ArcaneIntellect])
		}
	} else if raidBuffs.ScrollOfIntellect {
		character.AddStat(stats.Intellect, scrollOfIntellect[HighestRankAt(character.Level, scrollOfIntellectLevel[:])])
	}

	if raidBuffs.GiftOfTheWild > 0 {
		updateStats := BuffSpellValues[MarkOfTheWild]
		if character.Env.IsForever() {
			updateStats = foreverMarkOfTheWild(character.Level)
		} else if raidBuffs.GiftOfTheWild == proto.TristateEffect_TristateEffectImproved {
			updateStats = updateStats.Multiply(1.35).Floor()
		}
		character.AddStats(updateStats)
		bonusResist = updateStats[stats.NatureResistance]
	}

	if raidBuffs.NatureResistanceTotem {
		updateStats := BuffSpellValues[NatureResistanceTotem]
		updateStats[stats.NatureResistance] = updateStats[stats.NatureResistance] - bonusResist
		character.AddStats(updateStats)
	} else if raidBuffs.AspectOfTheWild {
		updateStats := BuffSpellValues[AspectOfTheWild]
		updateStats[stats.NatureResistance] = updateStats[stats.NatureResistance] - bonusResist
		character.AddStats(updateStats)
	}

	if raidBuffs.FireResistanceAura {
		updateStats := BuffSpellValues[FireResistanceAura]
		if character.Env.IsForever() {
			updateStats = stats.Stats{stats.FireResistance: foreverResistanceBuff(character.Level, foreverFireResistanceAuraLevel)}
		}
		updateStats[stats.FireResistance] = max(0, updateStats[stats.FireResistance]-bonusResist)
		character.AddStats(updateStats)
	} else if raidBuffs.FireResistanceTotem {
		updateStats := BuffSpellValues[FireResistanceTotem]
		updateStats[stats.FireResistance] = updateStats[stats.FireResistance] - bonusResist
		character.AddStats(updateStats)
	}

	if raidBuffs.FrostResistanceAura {
		updateStats := BuffSpellValues[FrostResistanceAura]
		if character.Env.IsForever() {
			updateStats = stats.Stats{stats.FrostResistance: foreverResistanceBuff(character.Level, foreverFrostResistanceAuraLevel)}
		}
		updateStats[stats.FrostResistance] = max(0, updateStats[stats.FrostResistance]-bonusResist)
		character.AddStats(updateStats)
	} else if raidBuffs.FrostResistanceTotem {
		updateStats := BuffSpellValues[FrostResistanceTotem]
		updateStats[stats.FrostResistance] = updateStats[stats.FrostResistance] - bonusResist
		character.AddStats(updateStats)
	}

	if raidBuffs.Thorns != proto.TristateEffect_TristateEffectMissing {
		ThornsAura(character, GetTristateValueInt32(raidBuffs.Thorns, 0, 3))
	}

	// Forever: Moonkin Aura and Leader of the Pack are each 3% crit with everything, raid wide, and
	// the two don't stack (user ruling 2026-11-01). The launch realms' hotfix push 113283 on client
	// 70707 (SpellEffect 701335 for 24907 and 702727 for 24932: effect 65, aura 290, 3) made both
	// all crit; the client's own tables still have the Era split (auras 57 and 52).
	// Era: Moonkin Aura gives 3% spell crit and Leader of the Pack 3% melee and ranged crit.
	if character.Env.IsForever() {
		if raidBuffs.MoonkinAura || raidBuffs.LeaderOfThePack {
			character.AddStats(stats.Stats{
				stats.MeleeCrit: 3 * CritRatingPerCritChance,
				stats.SpellCrit: 3 * SpellCritRatingPerCritChance,
			})
		}
	} else {
		if raidBuffs.MoonkinAura {
			character.AddStat(stats.SpellCrit, 3*SpellCritRatingPerCritChance)
		}
		if raidBuffs.LeaderOfThePack {
			character.AddStats(stats.Stats{
				stats.MeleeCrit: 3 * CritRatingPerCritChance,
			})
		}
	}

	if raidBuffs.TrueshotAura {
		TrueshotAura(&character.Unit)
	}

	if raidBuffs.PowerWordFortitude > 0 {
		updateStats := BuffSpellValues[PowerWordFortitude]
		if character.Env.IsForever() {
			updateStats = stats.Stats{stats.Stamina: foreverFortitudeStamina[HighestRankAt(character.Level, foreverFortitudeLevel[:])]}
		} else if raidBuffs.PowerWordFortitude == proto.TristateEffect_TristateEffectImproved {
			updateStats = updateStats.Multiply(1.3).Floor()
		}
		character.AddStats(updateStats)
	} else if raidBuffs.ScrollOfStamina {
		if character.Env.IsForever() {
			character.AddStat(stats.Stamina, scrollOfStamina[HighestRankAt(character.Level, scrollOfStaminaLevel[:])])
		} else {
			character.AddStats(BuffSpellValues[ScrollOfStamina])
		}
	}

	// Forever's Improved Imp no longer raises Blood Pact, so we take an improved one as regular.
	if bloodPact := max(raidBuffs.BloodPact, partyBuffs.BloodPact); bloodPact > 0 {
		updateStats := BuffSpellValues[BloodPact]
		if character.Env.IsForever() {
			updateStats = stats.Stats{stats.Stamina: foreverBloodPact(character.Level)}
		} else if bloodPact == proto.TristateEffect_TristateEffectImproved {
			updateStats = updateStats.Multiply(1.3).Floor()
		}
		character.AddStats(updateStats)
	}

	if raidBuffs.ShadowResistanceAura {
		updateStats := BuffSpellValues[ShadowResistanceAura]
		updateStats[stats.ShadowResistance] = updateStats[stats.ShadowResistance] - bonusResist
		character.AddStats(updateStats)
	} else if raidBuffs.ShadowProtection {
		updateStats := BuffSpellValues[ShadowProtection]
		if character.Env.IsForever() {
			updateStats = stats.Stats{stats.ShadowResistance: foreverResistanceBuff(character.Level, foreverShadowProtectionLevel)}
		}
		updateStats[stats.ShadowResistance] = max(0, updateStats[stats.ShadowResistance]-bonusResist)
		character.AddStats(updateStats)
	}

	if raidBuffs.DivineSpirit {
		if character.Env.IsForever() {
			character.AddStat(stats.Spirit, foreverDivineSpirit[HighestRankAt(character.Level, foreverDivineSpiritLevel[:])])
		} else {
			character.AddStats(BuffSpellValues[DivineSpirit])
		}
	} else if raidBuffs.ScrollOfSpirit {
		character.AddStat(stats.Spirit, scrollOfSpirit[HighestRankAt(character.Level, scrollOfSpiritLevel[:])])
	}

	if individualBuffs.BlessingOfKings && isAlliance {
		MakePermanent(BlessingOfKingsAura(character))
	}

	// Salvation is a raid buff under Forever, outside the Blessings.
	if raidBuffs.Salvation && character.Env.IsForever() {
		MakePermanent(SalvationAura(character))
	}

	// Sanctity Aura is not in Forever's Retribution tree.
	if raidBuffs.SanctityAura && isAlliance && !character.Env.IsForever() {
		MakePermanent(SanctityAuraAura(character))
	}

	// TODO: Classic
	/*	if individualBuffs.BlessingOfSanctuary {
			character.PseudoStats.DamageTakenMultiplier *= 0.97
			BlessingOfSanctuaryAura(character)
		}
	*/

	if raidBuffs.DevotionAura != proto.TristateEffect_TristateEffectMissing && isAlliance {
		MakePermanent(DevotionAuraAura(&character.Unit, GetTristateValueInt32(raidBuffs.DevotionAura, 0, 2)))
	}

	if raidBuffs.StoneskinTotem != proto.TristateEffect_TristateEffectMissing && isHorde {
		MakePermanent(StoneskinTotemAura(&character.Unit, GetTristateValueInt32(raidBuffs.StoneskinTotem, 0, 2)))
	}

	if raidBuffs.RetributionAura != proto.TristateEffect_TristateEffectMissing && isAlliance {
		if character.Env.IsForever() {
			ForeverRaidRetributionAura(character)
		} else {
			RetributionAura(character, GetTristateValueInt32(raidBuffs.RetributionAura, 0, 2))
		}
	}

	if raidBuffs.BattleShout != proto.TristateEffect_TristateEffectMissing {
		MakePermanent(BattleShoutAura(&character.Unit, GetTristateValueInt32(raidBuffs.BattleShout, 0, 5), 0, false)) // Do we implement 3pc wrath for the other sims?
	}

	// A wolf's Furious Howl at the player's level (24597, 83 at 60), in Battle Shout's slot: the stronger
	// counts.
	if raidBuffs.FuriousHowl && character.Env.IsForever() {
		if spellID, ap, ok := ForeverFuriousHowlAt(character.Level); ok {
			MakePermanent(ForeverFuriousHowlAura(&character.Unit, spellID, ap))
		}
	}

	if individualBuffs.BlessingOfMight != proto.TristateEffect_TristateEffectMissing && isAlliance {
		MakePermanent(BlessingOfMightAura(&character.Unit, GetTristateValueInt32(individualBuffs.BlessingOfMight, 0, 5)))
	}

	// The improved Strength of Earth and Grace of Air come from Enhancing Totems. Forever took that
	// talent out of the tree, so under Forever an improved totem is the same as a regular one.
	enhancingTotemsMultiplier := func(effect proto.TristateEffect) float64 {
		if character.Env.IsForever() {
			return 1
		}
		return GetTristateValueFloat(effect, 1, 1.15)
	}

	if raidBuffs.StrengthOfEarthTotem != proto.TristateEffect_TristateEffectMissing && isHorde {
		MakePermanent(StrengthOfEarthTotemAura(&character.Unit, enhancingTotemsMultiplier(raidBuffs.StrengthOfEarthTotem)))
	}

	if raidBuffs.GraceOfAirTotem > 0 && isHorde && character.Level >= graceOfAirTotemLevels[1] {
		MakePermanent(GraceOfAirTotemAura(&character.Unit, enhancingTotemsMultiplier(raidBuffs.GraceOfAirTotem)))
	}

	if raidBuffs.TotemWeaponBuff != proto.TotemWeaponBuff_TotemWeaponBuffNone && isHorde && character.weaponEffectsWork() {
		applyRaidTotemWeaponBuff(character, raidBuffs.TotemWeaponBuff)
	}

	if individualBuffs.BlessingOfWisdom > 0 && isAlliance {
		updateStats := BuffSpellValues[BlessingOfWisdom]
		if character.Env.IsForever() {
			// Forever's ranks by level, Improved Blessing of Wisdom is gone.
			updateStats = stats.Stats{stats.MP5: foreverBlessingOfWisdomMP5[HighestRankAt(character.Level, foreverBlessingOfWisdomLevel[:])]}
		} else if individualBuffs.BlessingOfWisdom == proto.TristateEffect_TristateEffectImproved {
			updateStats = updateStats.Multiply(1.2)
		}
		character.AddStats(updateStats)
		// A periodic energize aura, which Innervate leaves unscaled (EV-0114).
		character.PseudoStats.EnergizeMP5 += updateStats[stats.MP5]
	}

	// Under Forever a raid can have both Blessing of Wisdom and another shaman's Mana Spring
	// Totem, and the two stack.
	if raidBuffs.ManaSpringTotem > 0 && isHorde {
		mp5 := manaSpringTotemMP5[HighestRankAt(character.Level, manaSpringTotemLevel[:])]
		if raidBuffs.ManaSpringTotem == proto.TristateEffect_TristateEffectImproved {
			mp5 *= 1.25
		}
		character.AddStat(stats.MP5, mp5)
		// Mana Spring 10491 is a periodic energize too, unscaled by Innervate (EV-0114).
		character.PseudoStats.EnergizeMP5 += mp5
	}

	if raidBuffs.BattleSquawk > 0 {
		numBattleSquawks := raidBuffs.BattleSquawk
		BattleSquawkAura(&character.Unit, numBattleSquawks)
	}

	// World Buffs. Under Forever they all do nothing in a raid instance.
	worldBuffsWork := !character.Env.ForeverRaidInstance()

	if worldBuffsWork {
		ApplyDragonslayerBuffs(&character.Unit, individualBuffs)
	}

	if individualBuffs.SpiritOfZandalar && worldBuffsWork {
		ApplySpiritOfZandalar(&character.Unit)
	}

	if individualBuffs.SongflowerSerenade && worldBuffsWork {
		ApplySongflowerSerenade(&character.Unit)
	}

	if worldBuffsWork {
		ApplyWarchiefsBuffs(&character.Unit, individualBuffs, isAlliance, isHorde)
	}

	// Dire Maul Buffs
	if individualBuffs.FengusFerocity && worldBuffsWork {
		ApplyFengusFerocity(&character.Unit)
	}

	if individualBuffs.MoldarsMoxie && worldBuffsWork {
		ApplyMoldarsMoxie(&character.Unit)
	}

	if individualBuffs.SlipkiksSavvy && worldBuffsWork {
		ApplySlipkiksSavvy(&character.Unit)
	}

	// Darkmoon Faire Buffs
	if individualBuffs.SaygesFortune != proto.SaygesFortune_SaygesUnknown && worldBuffsWork {
		ApplySaygesFortunes(character, individualBuffs.SaygesFortune)
	}

	applyCampBuffs(character, raidBuffs, individualBuffs)

	// TODO: Classic provide in APL?
	registerPowerInfusionCD(agent, individualBuffs.PowerInfusions)
	registerManaTideTotemCD(agent, partyBuffs.ManaTideTotems)
	registerInnervateCD(agent, individualBuffs.Innervates)

	// A Shadow priest's Dark Inspiration in the party, given at its measured uptime.
	if partyBuffs.DarkInspiration {
		character.MultiplyStat(stats.Spirit, 1+0.15*DarkInspirationUptime)
	}

	if partyBuffs.AtieshMage > 0 {
		for idx := int32(1); idx <= partyBuffs.AtieshMage; idx++ {
			AtieshSpellCritEffect(&character.Unit, idx)
		}
	}

	if partyBuffs.AtieshWarlock > 0 {
		for idx := int32(1); idx <= partyBuffs.AtieshWarlock; idx++ {
			AtieshSpellPowerEffect(&character.Unit, idx)
		}
	}

	if partyBuffs.AtieshPriest > 0 {
		for idx := int32(1); idx <= partyBuffs.AtieshPriest; idx++ {
			AtieshHealingEffect(&character.Unit, idx)
		}
	}

	if partyBuffs.AtieshDruid > 0 {
		for idx := int32(1); idx <= partyBuffs.AtieshDruid; idx++ {
			AtieshMp5Effect(&character.Unit, idx)
		}
	}
}

// Applies buffs to pets.
func applyPetBuffEffects(petAgent PetAgent, playerFaction proto.Faction, raidBuffs *proto.RaidBuffs, partyBuffs *proto.PartyBuffs, individualBuffs *proto.IndividualBuffs) {
	if petAgent.GetPet().TakesSingleTargetBuffs {
		applySingleTargetBuffEffects(petAgent, playerFaction, raidBuffs, individualBuffs)
		return
	}

	// Summoned pets, like Mage Water Elemental, aren't around to receive raid buffs.
	// Also assume that applicable world buffs are applied to the starting pet only
	if petAgent.GetPet().IsGuardian() || !petAgent.GetPet().enabledOnStart || (petAgent.GetPet().IgnoresPlayerBuffs && petAgent.GetPet().Env.IsForever()) {
		return
	}

	raidBuffs = googleProto.Clone(raidBuffs).(*proto.RaidBuffs)
	partyBuffs = googleProto.Clone(partyBuffs).(*proto.PartyBuffs)
	individualBuffs = googleProto.Clone(individualBuffs).(*proto.IndividualBuffs)

	// We need to modify the buffs a bit because some things are applied to pets by
	// the owner during combat or don't make sense for a pet.
	individualBuffs.Innervates = 0
	individualBuffs.PowerInfusions = 0
	// Pets don't sit at the campfire.
	raidBuffs.CampBuffs = nil

	// Pets only receive Onyxia, Rend, and ZG buffs because they're globally applied in their respective zones
	// SoD versions were removed from pets though
	individualBuffs.FengusFerocity = false
	individualBuffs.MoldarsMoxie = false
	individualBuffs.SaygesFortune = proto.SaygesFortune_SaygesUnknown
	individualBuffs.SongflowerSerenade = false
	individualBuffs.SlipkiksSavvy = false

	// Dark Inspiration has no players-only flag, but it doesn't reach pets until a launch
	// check says so (docs/raid_sim.md, Pets).
	partyBuffs.DarkInspiration = false

	applyBuffEffects(petAgent, playerFaction, raidBuffs, partyBuffs, individualBuffs)
}

// applySingleTargetBuffEffects gives a pet the single-target forms of the raid's stat buffs: Mark of
// the Wild when the raid has Gift of the Wild, and Blessing of Kings and Blessing of Might when the
// raid has paladins (the owner takes a blessing). Forever's players-only flag is on the raid-wide
// forms (applyPetBuffEffects' callers, the warlock's makePet), not on these: Forever's logs show
// Blessing of Kings (20217), Blessing of Might (19838) and Mark of the Wild (9885) put on an
// Infernal between pulls (Warcraft Logs KNhXLmHdwpYtqyZF; its melee hit about 43 harder with
// them). No party buff: they reach only the party's players and their pets.
func applySingleTargetBuffEffects(petAgent PetAgent, playerFaction proto.Faction, raidBuffs *proto.RaidBuffs, individualBuffs *proto.IndividualBuffs) {
	paladins := individualBuffs.BlessingOfKings ||
		individualBuffs.BlessingOfMight != proto.TristateEffect_TristateEffectMissing ||
		individualBuffs.BlessingOfWisdom != proto.TristateEffect_TristateEffectMissing
	single := &proto.IndividualBuffs{}
	if paladins {
		single.BlessingOfKings = true
		single.BlessingOfMight = proto.TristateEffect_TristateEffectRegular
	}
	applyBuffEffects(petAgent, playerFaction, &proto.RaidBuffs{GiftOfTheWild: raidBuffs.GiftOfTheWild}, &proto.PartyBuffs{}, single)
}

// DarkInspirationUptime is how much of a fight a Shadow priest's Dark Inspiration is up, 10 sec
// from each Mind Blast that lands and each fully channeled Mind Flay. The report's Shadow builds
// (tools/dps_report/req/priest__shadow.json and priest__shadow-holy.json, 5 points) keep it up
// 99.94% of their 180 sec fights at their own seed, 2026-10-29. The given form
// (PartyBuffs.dark_inspiration) gives its 15% Spirit at this share.
const DarkInspirationUptime = 0.999

// SalvationAura is Forever's Salvation (client 1.60.1.70425): "Reduces all threat generated by
// target party member by 30% for 1 hour." It changes threat only, so DPS stays the same.
func SalvationAura(character *Character) *Aura {
	return character.GetOrRegisterAura(Aura{
		Label:    "Salvation",
		ActionID: ActionID{SpellID: 1038},
		Duration: NeverExpires,
		OnReset: func(aura *Aura, sim *Simulation) {
			aura.Activate(sim)
		},
		OnGain: func(aura *Aura, sim *Simulation) {
			character.PseudoStats.ThreatMultiplier *= 0.7
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			character.PseudoStats.ThreatMultiplier /= 0.7
		},
	})
}

func SanctityAuraAura(character *Character) *Aura {
	return character.GetOrRegisterAura(Aura{
		Label:    "Sanctity Aura",
		ActionID: ActionID{SpellID: 20218},
		Duration: NeverExpires,
		OnReset: func(aura *Aura, sim *Simulation) {
			aura.Activate(sim)
		},
		OnGain: func(aura *Aura, sim *Simulation) {
			character.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexHoly] *= 1.1
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			character.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexHoly] /= 1.1
		},
	})
}

func BlessingOfKingsAura(character *Character) *Aura {
	statDeps := []*stats.StatDependency{
		character.NewDynamicMultiplyStat(stats.Stamina, 1.10),
		character.NewDynamicMultiplyStat(stats.Agility, 1.10),
		character.NewDynamicMultiplyStat(stats.Strength, 1.10),
		character.NewDynamicMultiplyStat(stats.Intellect, 1.10),
		character.NewDynamicMultiplyStat(stats.Spirit, 1.10),
	}

	return MakePermanent(character.RegisterAura(Aura{
		Label:      "Blessing of Kings",
		ActionID:   ActionID{SpellID: 20217},
		BuildPhase: CharacterBuildPhaseBuffs,
		OnGain: func(aura *Aura, sim *Simulation) {
			if aura.Unit.Env.MeasuringStats && aura.Unit.Env.State != Finalized {
				for _, dep := range statDeps {
					aura.Unit.StatDependencyManager.EnableDynamicStatDep(dep)
				}
			} else {
				for _, dep := range statDeps {
					aura.Unit.EnableDynamicStatDep(sim, dep)
				}
			}
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			if aura.Unit.Env.MeasuringStats && aura.Unit.Env.State != Finalized {
				for _, dep := range statDeps {
					aura.Unit.StatDependencyManager.DisableDynamicStatDep(dep)
				}
			} else {
				for _, dep := range statDeps {
					aura.Unit.DisableDynamicStatDep(sim, dep)
				}
			}
		},
	}))
}

// TODO: Classic
func InspirationAura(unit *Unit, points int32) *Aura {
	multiplier := 1 - []float64{0, .03, .07, .10}[points]

	return unit.GetOrRegisterAura(Aura{
		Label:    "Inspiration",
		ActionID: ActionID{SpellID: 15363},
		Duration: time.Second * 15,
		OnGain: func(aura *Aura, sim *Simulation) {
			aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexPhysical] *= multiplier
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexPhysical] /= multiplier
		},
	})
}

func ApplyInspiration(character *Character, uptime float64) {
	if uptime <= 0 {
		return
	}
	uptime = min(1, uptime)

	inspirationAura := InspirationAura(&character.Unit, 3)

	ApplyFixedUptimeAura(inspirationAura, uptime, time.Millisecond*2500, 1)
}

func DevotionAuraAura(unit *Unit, points int32) *Aura {
	updateStats := BuffSpellValues[DevotionAura]
	updateStats = updateStats.Multiply(1 + .125*float64(points))
	if unit.Env.IsForever() {
		// Forever took out Improved Devotion Aura, so we give the rank's armor alone.
		updateStats = stats.Stats{stats.BonusArmor: foreverDevotionAura[HighestRankAt(unit.Level, foreverDevotionAuraLevel[:])]}
	}

	return unit.RegisterAura(Aura{
		Label:    "Devotion Aura",
		ActionID: ActionID{SpellID: 10293},
		Duration: NeverExpires,
		OnGain: func(aura *Aura, sim *Simulation) {
			aura.Unit.AddStatsDynamic(sim, updateStats)
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			aura.Unit.AddStatsDynamic(sim, updateStats.Multiply(-1))
		},
	})
}

var stoneskinTotemLevels = []int32{0, 4, 14, 24, 34, 44, 54}

// Forever's ranks take 4, 7, 11, 16, 22 or 30 off each physical hit, where Classic took 30 off
// at every rank.
var stoneskinTotemReduction = []float64{0, 4, 7, 11, 16, 22, 30}
var stoneskinTotemAuraSpellId = []int32{0, 8072, 8156, 8157, 10403, 10404, 10405}

func StoneskinTotemAura(unit *Unit, points int32) *Aura {
	if unit.Env.IsForever() {
		return foreverStoneskinTotemAura(unit, points)
	}

	meleeDamageReduction := -30.0
	meleeDamageReduction *= 1 + .1*float64(points)
	meleeDamageReduction = math.Floor(meleeDamageReduction)

	// Our own totem's buff starts when we cast it and ends with the totem 5 min later (Forever,
	// Classic 2 min). Another shaman's totem in the raid buffs makes the aura permanent.
	return unit.GetOrRegisterAura(Aura{
		Label:    "Stoneskin",
		ActionID: ActionID{SpellID: 10408},
		Duration: time.Minute * 5,
		OnGain: func(aura *Aura, sim *Simulation) {
			aura.Unit.PseudoStats.BonusDamageTakenAfterModifiers[DefenseTypeMelee] += meleeDamageReduction
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			aura.Unit.PseudoStats.BonusDamageTakenAfterModifiers[DefenseTypeMelee] -= meleeDamageReduction
		},
	})
}

// foreverStoneskinTotemAura takes the rank's amount off each physical hit on us, before armor.
//
// The Forever client (70338) gives each rank its own amount on all Physical damage taken, so
// ranged hits too. On the beta our rank 3 totem's 11 fit the hits we took only when it comes
// off before armor, so a crit doubles what's left (shaman_audit.md 7.29). We give the top rank
// at our level, for our own totem and another shaman's alike, like Strength of Earth. Guardian
// Totems adds 10% a point, and we keep the fraction because we don't know how the server
// rounds it.
func foreverStoneskinTotemAura(unit *Unit, points int32) *Aura {
	rank := HighestRankAt(unit.Level, stoneskinTotemLevels)
	reduction := stoneskinTotemReduction[rank] * (1 + .1*float64(points))

	return unit.GetOrRegisterAura(Aura{
		Label:    "Stoneskin",
		ActionID: ActionID{SpellID: stoneskinTotemAuraSpellId[rank]},
		Duration: time.Minute * 5,
		OnGain: func(aura *Aura, sim *Simulation) {
			aura.Unit.PseudoStats.BonusPhysicalDamageTakenBeforeArmor -= reduction
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			aura.Unit.PseudoStats.BonusPhysicalDamageTakenBeforeArmor += reduction
		},
	})
}

// StoneskinTotemRankAura is the buff of our own Stoneskin Totem cast at a rank below the
// highest our level knows (Forever): that rank's amount, where StoneskinTotemAura gives the
// highest (as another shaman's totem would). A leveling rotation may drop a cheap rank.
func StoneskinTotemRankAura(unit *Unit, points int32, rank int) *Aura {
	reduction := stoneskinTotemReduction[rank] * (1 + .1*float64(points))
	return unit.GetOrRegisterAura(Aura{
		Label:    fmt.Sprintf("Stoneskin (Rank %d)", rank),
		ActionID: ActionID{SpellID: stoneskinTotemAuraSpellId[rank]},
		Duration: time.Minute * 5,
		OnGain: func(aura *Aura, sim *Simulation) {
			aura.Unit.PseudoStats.BonusPhysicalDamageTakenBeforeArmor -= reduction
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			aura.Unit.PseudoStats.BonusPhysicalDamageTakenBeforeArmor += reduction
		},
	})
}

// Forever's Retribution Aura ranks, for another paladin's aura on the character. The
// paladin's own is in sim/paladin/retribution_aura.go and does not stack with it.
//
// The 2026-10-08 beta build put the damage back to Vanilla's 5 / 8 / 12 / 16 / 20 (it was
// 7 / 12 / 18 / 24 / 30, Classic's with Improved Retribution Aura folded in), plus 6% of
// the paladin's spell power. Forever has no Improved Retribution Aura talent. We don't know
// another paladin's spell power, so their aura gets only the base damage.
var ForeverRetributionAuraLevel = [...]int{0, 16, 26, 36, 46, 56}
var ForeverRetributionAuraSpellId = [...]int32{0, 7294, 10298, 10299, 10300, 10301}
var ForeverRetributionAuraDamage = [...]float64{0, 5, 8, 12, 16, 20}

// ForeverRetributionAuraCoefficient is the share of the paladin's spell power the aura adds
// to each hit. The 2026-10-08 build cut it from 13.3% to 6%, and it now uses the casting
// paladin's spell power instead of the spell power of whoever was struck.
const ForeverRetributionAuraCoefficient = 0.06

// ForeverRetributionAura is the aura on the character. bonusCoefficient is
// ForeverRetributionAuraCoefficient when the character is the paladin who casts it, and 0
// for another paladin's aura.
func ForeverRetributionAura(character *Character, bonusCoefficient float64) *Aura {
	return foreverRetributionAura(character, bonusCoefficient, 0)
}

// Nominal spell power of the caster of a raid Thorns or Retribution Aura, which adds
// ForeverRetributionAuraCoefficient (6%) of it to each proc. Both scale with the caster's
// spell power on Forever (client 71346: Thorns 9910 base 18, Retribution Aura 10301 base 20;
// the coefficients are not in the client, so the 6% is the sim's). Warcraft Logs, 2026-12-12/13
// kills of the log tanks: the median Thorns proc is about 32 over 45 kills (18 is the bare base,
// the lowest kills sit on it) and Retribution Aura's about 56 over 14 kills. The power is set
// so the proc lands on that median: 6% x 235 = +14.1, 6% x 600 = +36.
const (
	nominalRaidThornsSpellPower      = 235.0
	nominalRaidRetributionSpellPower = 600.0
)

// ForeverRaidRetributionAura is another paladin's aura on the character: the base damage plus
// the nominal caster's spell power (an ideal raid paladin's).
func ForeverRaidRetributionAura(character *Character) *Aura {
	return foreverRetributionAura(character, 0, ForeverRetributionAuraCoefficient*nominalRaidRetributionSpellPower)
}

func foreverRetributionAura(character *Character, bonusCoefficient float64, flatBonus float64) *Aura {
	rank := HighestRankAt(character.Level, ForeverRetributionAuraLevel[:])
	if rank == 0 {
		return nil
	}
	return retributionAura(character, ForeverRetributionAuraSpellId[rank], ForeverRetributionAuraDamage[rank], bonusCoefficient, flatBonus)
}

func RetributionAura(character *Character, points int32) *Aura {
	baseDamage := 20.0
	damage := float64(baseDamage) * (1 + 0.25*float64(points))
	return retributionAura(character, 10301, damage, 0, 0)
}

// flatBonus is the nominal caster spell power's share, dropped when our own aura (a paladin's, with
// its real spell power) takes over the spell.
func retributionAura(character *Character, spellID int32, damage float64, bonusCoefficient float64, flatBonus float64) *Aura {
	// A raid paladin's aura and the character's own (a paladin) are the same buff. When
	// the raid buff came first, our own aura still adds our spell power to it.
	if aura := character.GetAura("Retribution Aura"); aura != nil {
		if spell := character.GetSpell(aura.ActionID); spell != nil && bonusCoefficient > 0 {
			spell.BonusCoefficient = bonusCoefficient
		}
		return aura
	}
	actionID := ActionID{SpellID: spellID}

	procSpell := character.RegisterSpell(SpellConfig{
		ActionID:    actionID,
		SpellSchool: SpellSchoolHoly,
		ProcMask:    ProcMaskEmpty,
		// Forever's damage shields are never partially resisted (wowsims/forever 78adad9607).
		Flags: SpellFlagBinary | SpellFlagNoPartialResist | SpellFlagNoOnCastComplete | SpellFlagPassiveSpell,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		BonusCoefficient: bonusCoefficient,

		ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
			dmg := damage
			if spell.BonusCoefficient == 0 {
				dmg += flatBonus
			}
			spell.CalcAndDealDamage(sim, target, dmg, spell.OutcomeMagicHit)
		},
	})

	return character.RegisterAura(Aura{
		Label:    "Retribution Aura",
		ActionID: actionID,
		Duration: NeverExpires,
		OnReset: func(aura *Aura, sim *Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if result.Landed() && spell.ProcMask.Matches(ProcMaskMelee) {
				procSpell.Cast(sim, spell.Unit)
			}
		},
	})
}

// Forever's Thorns ranks. Forever has no Improved Thorns talent, so the talent points do
// nothing under Forever.
//
// The 2026-10-08 beta build put the damage back to Vanilla's 3 / 6 / 9 / 12 / 15 / 18 (it
// was 4 / 9 / 11 / 13 / 16 / 22), plus 6% of the druid's spell power. The raid copy adds a
// nominal caster spell power (nominalRaidThornsSpellPower, from the logs' median proc).
var foreverThornsLevel = [...]int{0, 6, 14, 24, 34, 44, 54}
var foreverThornsSpellId = [...]int32{0, 467, 782, 1075, 8914, 9756, 9910}
var foreverThornsDamage = [...]float64{0, 3, 6, 9, 12, 15, 18}

func ThornsAura(character *Character, points int32) *Aura {
	baseDamage := 18.0

	actionID := ActionID{SpellID: 9910}
	damage := float64(baseDamage) * (1 + 0.25*float64(points))
	if character.Env.IsForever() {
		rank := HighestRankAt(character.Level, foreverThornsLevel[:])
		if rank == 0 {
			return nil
		}
		actionID = ActionID{SpellID: foreverThornsSpellId[rank]}
		damage = foreverThornsDamage[rank] + ForeverRetributionAuraCoefficient*nominalRaidThornsSpellPower
	}

	procSpell := character.RegisterSpell(SpellConfig{
		ActionID:    actionID,
		SpellSchool: SpellSchoolNature,
		ProcMask:    ProcMaskEmpty,
		// Forever's damage shields are never partially resisted (wowsims/forever 78adad9607).
		Flags: SpellFlagBinary | SpellFlagNoPartialResist | SpellFlagNoOnCastComplete | SpellFlagPassiveSpell,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
			spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMagicHit)
		},
	})

	return MakePermanent(character.RegisterAura(Aura{
		Label:    "Thorns",
		ActionID: actionID,
		OnSpellHitTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if result.Landed() && spell.ProcMask.Matches(ProcMaskMelee) {
				procSpell.Cast(sim, spell.Unit)
			}
		},
	}))
}

// func BlessingOfSanctuaryAura(character *Character) {
// 	physReduction := 24.0
// 	blockDamage := 35
// 	actionID := ActionID{SpellID: 20914}
// 	character.RegisterAura(Aura{
// 		Label:    "Blessing of Sanctuary",
// 		ActionID: actionID,
// 		Duration: NeverExpires,
// 		OnReset: func(aura *Aura, sim *Simulation) {
// 			aura.Activate(sim)
// 		},
// 		OnSpellHitTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
// 			if result.Outcome.Matches(OutcomeBlock | OutcomeDodge | OutcomeParry) {
// 			}
// 		},
// 	})
// }

// Used for approximating cooldowns applied by other players to you, such as
// bloodlust, innervate, power infusion, etc. This is specifically for buffs
// which can be consecutively applied multiple times to a single player.
type externalConsecutiveCDApproximation struct {
	ActionID         ActionID
	AuraTag          string
	CooldownPriority int32
	Type             CooldownType
	AuraDuration     time.Duration
	AuraCD           time.Duration

	// Callback for extra activation conditions.
	ShouldActivate CooldownActivationCondition

	// Holds the buff back while it returns true, whatever the cooldown's timings say: the source
	// waits rather than casts it then. Optional.
	Hold func(sim *Simulation, character *Character) bool

	// Applies the buff.
	AddAura CooldownActivation
}

// numSources is the number of other players assigned to apply the buff to this player.
// E.g. the number of other shaman in the group using bloodlust.
func registerExternalConsecutiveCDApproximation(agent Agent, config externalConsecutiveCDApproximation, numSources int32) {
	if numSources == 0 {
		panic("Need at least 1 source!")
	}
	character := agent.GetCharacter()

	var nextExternalIndex int

	externalTimers := make([]*Timer, numSources)
	for i := 0; i < int(numSources); i++ {
		externalTimers[i] = character.NewTimer()
	}
	sharedTimer := character.NewTimer()

	spell := character.RegisterSpell(SpellConfig{
		ActionID: config.ActionID,
		Flags:    SpellFlagNoOnCastComplete | SpellFlagNoMetrics | SpellFlagNoLogs,

		Cast: CastConfig{
			CD: Cooldown{
				Timer:    sharedTimer,
				Duration: config.AuraDuration, // Assumes that multiple buffs are different sources.
			},
		},
		ExtraCastCondition: func(sim *Simulation, target *Unit) bool {
			if !externalTimers[nextExternalIndex].IsReady(sim) {
				return false
			}

			if character.HasActiveAuraWithTag(config.AuraTag) {
				return false
			}

			if config.Hold != nil && config.Hold(sim, character) {
				return false
			}

			return true
		},

		ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
			config.AddAura(sim, character)
			externalTimers[nextExternalIndex].Set(sim.CurrentTime + config.AuraCD)

			nextExternalIndex = (nextExternalIndex + 1) % len(externalTimers)

			if externalTimers[nextExternalIndex].IsReady(sim) {
				sharedTimer.Set(sim.CurrentTime + config.AuraDuration)
			} else {
				sharedTimer.Set(sim.CurrentTime + externalTimers[nextExternalIndex].TimeToReady(sim))
			}
		},
	})

	character.AddMajorCooldown(MajorCooldown{
		Spell:    spell,
		Priority: config.CooldownPriority,
		Type:     config.Type,

		ShouldActivate: config.ShouldActivate,
	})
}

// var BloodlustActionID = ActionID{SpellID: 2825}

// const SatedAuraLabel = "Sated"
// const BloodlustAuraTag = "Bloodlust"
// const BloodlustDuration = time.Second * 40
// const BloodlustCD = time.Minute * 10

// func registerBloodlustCD(agent Agent) {
// 	character := agent.GetCharacter()
// 	bloodlustAura := BloodlustAura(character, -1)

// 	spell := character.RegisterSpell(SpellConfig{
// 		ActionID: bloodlustAura.ActionID,
// 		Flags:    SpellFlagNoOnCastComplete | SpellFlagNoMetrics | SpellFlagNoLogs,

// 		Cast: CastConfig{
// 			CD: Cooldown{
// 				Timer:    character.NewTimer(),
// 				Duration: BloodlustCD,
// 			},
// 		},

// 		ApplyEffects: func(sim *Simulation, target *Unit, _ *Spell) {
// 			if !target.HasActiveAura(SatedAuraLabel) {
// 				bloodlustAura.Activate(sim)
// 			}
// 		},
// 	})

// 	character.AddMajorCooldown(MajorCooldown{
// 		Spell:    spell,
// 		Priority: CooldownPriorityBloodlust,
// 		Type:     CooldownTypeDPS,
// 		ShouldActivate: func(sim *Simulation, character *Character) bool {
// 			// Haste portion doesn't stack with Power Infusion, so prefer to wait.
// 			return !character.HasActiveAuraWithTag(PowerInfusionAuraTag) && !character.HasActiveAura(SatedAuraLabel)
// 		},
// 	})
// }

// func BloodlustAura(character *Character, actionTag int32) *Aura {
// 	actionID := BloodlustActionID.WithTag(actionTag)

// 	sated := character.GetOrRegisterAura(Aura{
// 		Label:    SatedAuraLabel,
// 		ActionID: ActionID{SpellID: 57724},
// 		Duration: time.Minute * 10,
// 	})

// 	aura := character.GetOrRegisterAura(Aura{
// 		Label:    "Bloodlust-" + actionID.String(),
// 		Tag:      BloodlustAuraTag,
// 		ActionID: actionID,
// 		Duration: BloodlustDuration,
// 		OnGain: func(aura *Aura, sim *Simulation) {
// 			character.MultiplyAttackSpeed(sim, 1.3)
// 			for _, pet := range character.Pets {
// 				if pet.IsEnabled() && !pet.IsGuardian() {
// 					BloodlustAura(&pet.Character, actionTag).Activate(sim)
// 				}
// 			}

// 			if character.HasActiveAura(SatedAuraLabel) {
// 				aura.Deactivate(sim) // immediately remove it person already has sated.
// 				return
// 			}
// 		},
// 		OnExpire: func(aura *Aura, sim *Simulation) {
// 			character.MultiplyAttackSpeed(sim, 1.0/1.3)
// 			sated.Activate(sim)
// 		},
// 	})
// 	multiplyCastSpeedEffect(aura, 1.3)
// 	return aura
// }

var PowerInfusionActionID = ActionID{SpellID: 10060}
var PowerInfusionAuraTag = "PowerInfusion"

const PowerInfusionDuration = time.Second * 15
const PowerInfusionCD = time.Minute * 3

// ArcanePowerAuraTag tags a mage's Arcane Power aura (12042), which removes Power Infusion under
// Forever (see registerArcanePowerCD in sim/mage/talents.go).
const ArcanePowerAuraTag = "ArcanePower"

func registerPowerInfusionCD(agent Agent, numPowerInfusions int32) {
	if numPowerInfusions == 0 {
		return
	}

	piAura := PowerInfusionAura(&agent.GetCharacter().Unit, -1)

	registerExternalConsecutiveCDApproximation(
		agent,
		externalConsecutiveCDApproximation{
			ActionID:         PowerInfusionActionID.WithTag(-1),
			AuraTag:          PowerInfusionAuraTag,
			CooldownPriority: CooldownPriorityDefault,
			AuraDuration:     PowerInfusionDuration,
			AuraCD:           PowerInfusionCD,
			Type:             CooldownTypeDPS,

			// Under Forever, Arcane Power removes Power Infusion (user ruling 2026-12-25, Forever's
			// Warcraft Logs: 7 of 7 AP casts under PI removed it on the same millisecond). An
			// assumption, not seen in the logs (0 cases): a priest doesn't cast PI onto a mage whose
			// Arcane Power is up, but waits until it ends (7 PIs landed within 5 s after AP, the
			// closest 0.15 s). So the external PI holds while AP is up rather than being wasted.
			Hold: func(sim *Simulation, character *Character) bool {
				return sim.Environment.IsForever() && character.HasActiveAuraWithTag(ArcanePowerAuraTag)
			},

			AddAura: func(sim *Simulation, character *Character) { piAura.Activate(sim) },
		},
		numPowerInfusions)
}

func PowerInfusionAura(character *Unit, actionTag int32) *Aura {
	actionID := ActionID{SpellID: 10060, Tag: actionTag}
	shields := false
	aura := character.GetOrRegisterAura(Aura{
		Label:    "PowerInfusion-" + actionID.String(),
		Tag:      PowerInfusionAuraTag,
		ActionID: actionID,
		Duration: PowerInfusionDuration,
		// 20% more spell damage and healing (client 10060: auras 79 and 136). From Forever's
		// 2026-12-15 tuning it makes Power Word: Shield absorb 20% more too (ForeverDec15Tuning).
		OnGain: func(aura *Aura, sim *Simulation) {
			character.PseudoStats.SchoolDamageDealtMultiplier.MultiplyMagicSchools(1.2)
			character.PseudoStats.HealingDealtMultiplier *= 1.2
			shields = sim.Environment.IsForever() && ForeverChangeLive(ForeverDec15Tuning)
			if shields {
				character.PseudoStats.ShieldDealtMultiplier *= 1.2
			}
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			character.PseudoStats.SchoolDamageDealtMultiplier.MultiplyMagicSchools(1 / 1.2)
			character.PseudoStats.HealingDealtMultiplier /= 1.2
			if shields {
				character.PseudoStats.ShieldDealtMultiplier /= 1.2
			}
		},
	})
	return aura
}

// func multiplyCastSpeedEffect(aura *Aura, multiplier float64) *ExclusiveEffect {
// 	return aura.NewExclusiveEffect("MultiplyCastSpeed", false, ExclusiveEffect{
// 		Priority: multiplier,
// 		OnGain: func(ee *ExclusiveEffect, sim *Simulation) {
// 			ee.Aura.Unit.MultiplyCastSpeed(multiplier)
// 		},
// 		OnExpire: func(ee *ExclusiveEffect, sim *Simulation) {
// 			ee.Aura.Unit.MultiplyCastSpeed(1 / multiplier)
// 		},
// 	})
// }

// var TricksOfTheTradeAuraTag = "TricksOfTheTrade"

// const TricksOfTheTradeCD = time.Second * 3600 // CD is 30s from the time buff ends (so 40s with glyph) but that's in order to be able to set the number of TotT you'll have during the fight

// func registerTricksOfTheTradeCD(agent Agent, numTricksOfTheTrades int32) {
// 	if numTricksOfTheTrades == 0 {
// 		return
// 	}

// 	TotTAura := TricksOfTheTradeAura(&agent.GetCharacter().Unit, -1)

// 	registerExternalConsecutiveCDApproximation(
// 		agent,
// 		externalConsecutiveCDApproximation{
// 			ActionID:         ActionID{SpellID: 57933, Tag: -1},
// 			AuraTag:          TricksOfTheTradeAuraTag,
// 			CooldownPriority: CooldownPriorityDefault,
// 			AuraDuration:     TotTAura.Duration,
// 			AuraCD:           TricksOfTheTradeCD,
// 			Type:             CooldownTypeDPS,

// 			ShouldActivate: func(sim *Simulation, character *Character) bool {
// 				return !agent.GetCharacter().GetExclusiveEffectCategory("PercentDamageModifier").AnyActive()
// 			},
// 			AddAura: func(sim *Simulation, character *Character) { TotTAura.Activate(sim) },
// 		},
// 		numTricksOfTheTrades)
// }

// func TricksOfTheTradeAura(character *Unit, actionTag int32) *Aura {
// 	actionID := ActionID{SpellID: 57933, Tag: actionTag}

// 	aura := character.GetOrRegisterAura(Aura{
// 		Label:    "TricksOfTheTrade-" + actionID.String(),
// 		Tag:      TricksOfTheTradeAuraTag,
// 		ActionID: actionID,
// 		Duration: time.Second * 6,
// 		OnGain: func(aura *Aura, sim *Simulation) {
// 			character.PseudoStats.DamageDealtMultiplier *= 1.15
// 		},
// 		OnExpire: func(aura *Aura, sim *Simulation) {
// 			character.PseudoStats.DamageDealtMultiplier /= 1.15
// 		},
// 	})

// 	RegisterPercentDamageModifierEffect(aura, 1.15)
// 	return aura
// }

func RegisterPercentDamageModifierEffect(aura *Aura, percentDamageModifier float64) *ExclusiveEffect {
	return aura.NewExclusiveEffect("PercentDamageModifier", true, ExclusiveEffect{
		Priority: percentDamageModifier,
	})
}

// var DivineGuardianAuraTag = "DivineGuardian"

// const DivineGuardianDuration = time.Second * 6
// const DivineGuardianCD = time.Minute * 2

// var HandOfSacrificeAuraTag = "HandOfSacrifice"

// const HandOfSacrificeDuration = time.Millisecond * 10500 // subtract Divine Shield GCD
// const HandOfSacrificeCD = time.Minute * 5                // use Divine Shield CD here

// func registerHandOfSacrificeCD(agent Agent, numSacs int32) {
// 	if numSacs == 0 {
// 		return
// 	}

// 	hosAura := HandOfSacrificeAura(agent.GetCharacter(), -1)

// 	registerExternalConsecutiveCDApproximation(
// 		agent,
// 		externalConsecutiveCDApproximation{
// 			ActionID:         ActionID{SpellID: 6940, Tag: -1},
// 			AuraTag:          HandOfSacrificeAuraTag,
// 			CooldownPriority: CooldownPriorityLow,
// 			AuraDuration:     HandOfSacrificeDuration,
// 			AuraCD:           HandOfSacrificeCD,
// 			Type:             CooldownTypeSurvival,

// 			ShouldActivate: func(sim *Simulation, character *Character) bool {
// 				return true
// 			},
// 			AddAura: func(sim *Simulation, character *Character) {
// 				hosAura.Activate(sim)
// 			},
// 		},
// 		numSacs)
// }

// func HandOfSacrificeAura(character *Character, actionTag int32) *Aura {
// 	actionID := ActionID{SpellID: 6940, Tag: actionTag}

// 	return character.GetOrRegisterAura(Aura{
// 		Label:    "HandOfSacrifice-" + actionID.String(),
// 		Tag:      HandOfSacrificeAuraTag,
// 		ActionID: actionID,
// 		Duration: HandOfSacrificeDuration,
// 		OnGain: func(aura *Aura, sim *Simulation) {
// 			character.PseudoStats.DamageTakenMultiplier *= 0.7
// 		},
// 		OnExpire: func(aura *Aura, sim *Simulation) {
// 			character.PseudoStats.DamageTakenMultiplier /= 0.7
// 		},
// 	})
// }

// var PainSuppressionAuraTag = "PainSuppression"

// const PainSuppressionDuration = time.Second * 8
// const PainSuppressionCD = time.Minute * 3

// func registerPainSuppressionCD(agent Agent, numPainSuppressions int32) {
// 	if numPainSuppressions == 0 {
// 		return
// 	}

// 	psAura := PainSuppressionAura(agent.GetCharacter(), -1)

// 	registerExternalConsecutiveCDApproximation(
// 		agent,
// 		externalConsecutiveCDApproximation{
// 			ActionID:         ActionID{SpellID: 33206, Tag: -1},
// 			AuraTag:          PainSuppressionAuraTag,
// 			CooldownPriority: CooldownPriorityDefault,
// 			AuraDuration:     PainSuppressionDuration,
// 			AuraCD:           PainSuppressionCD,
// 			Type:             CooldownTypeSurvival,

// 			ShouldActivate: func(sim *Simulation, character *Character) bool {
// 				return true
// 			},
// 			AddAura: func(sim *Simulation, character *Character) { psAura.Activate(sim) },
// 		},
// 		numPainSuppressions)
// }

// func PainSuppressionAura(character *Character, actionTag int32) *Aura {
// 	actionID := ActionID{SpellID: 33206, Tag: actionTag}

// 	return character.GetOrRegisterAura(Aura{
// 		Label:    "PainSuppression-" + actionID.String(),
// 		Tag:      PainSuppressionAuraTag,
// 		ActionID: actionID,
// 		Duration: PainSuppressionDuration,
// 		OnGain: func(aura *Aura, sim *Simulation) {
// 			character.PseudoStats.DamageTakenMultiplier *= 0.6
// 		},
// 		OnExpire: func(aura *Aura, sim *Simulation) {
// 			character.PseudoStats.DamageTakenMultiplier /= 0.6
// 		},
// 	})
// }

// var GuardianSpiritAuraTag = "GuardianSpirit"

// const GuardianSpiritDuration = time.Second * 10
// const GuardianSpiritCD = time.Minute * 3

// func registerGuardianSpiritCD(agent Agent, numGuardianSpirits int32) {
// 	if numGuardianSpirits == 0 {
// 		return
// 	}

// 	character := agent.GetCharacter()
// 	gsAura := GuardianSpiritAura(character, -1)
// 	healthMetrics := character.NewHealthMetrics(ActionID{SpellID: 47788})

// 	character.AddDynamicDamageTakenModifier(func(sim *Simulation, _ *Spell, result *SpellResult) {
// 		if (result.Damage >= character.CurrentHealth()) && gsAura.IsActive() {
// 			result.Damage = character.CurrentHealth()
// 			character.GainHealth(sim, 0.5*character.MaxHealth(), healthMetrics)
// 			gsAura.Deactivate(sim)
// 		}
// 	})

// 	registerExternalConsecutiveCDApproximation(
// 		agent,
// 		externalConsecutiveCDApproximation{
// 			ActionID:         ActionID{SpellID: 47788, Tag: -1},
// 			AuraTag:          GuardianSpiritAuraTag,
// 			CooldownPriority: CooldownPriorityLow,
// 			AuraDuration:     GuardianSpiritDuration,
// 			AuraCD:           GuardianSpiritCD,
// 			Type:             CooldownTypeSurvival,

// 			ShouldActivate: func(sim *Simulation, character *Character) bool {
// 				return true
// 			},
// 			AddAura: func(sim *Simulation, character *Character) {
// 				gsAura.Activate(sim)
// 			},
// 		},
// 		numGuardianSpirits)
// }

// func GuardianSpiritAura(character *Character, actionTag int32) *Aura {
// 	actionID := ActionID{SpellID: 47788, Tag: actionTag}

// 	return character.GetOrRegisterAura(Aura{
// 		Label:    "GuardianSpirit-" + actionID.String(),
// 		Tag:      GuardianSpiritAuraTag,
// 		ActionID: actionID,
// 		Duration: GuardianSpiritDuration,
// 		OnGain: func(aura *Aura, sim *Simulation) {
// 			character.PseudoStats.HealingTakenMultiplier *= 1.4
// 		},
// 		OnExpire: func(aura *Aura, sim *Simulation) {
// 			character.PseudoStats.HealingTakenMultiplier /= 1.4
// 		},
// 	})
// }

// func registerRevitalizeHotCD(agent Agent, label string, hotID ActionID, ticks int, tickPeriod time.Duration, uptimeCount int32) {
// 	if uptimeCount == 0 {
// 		return
// 	}

// 	character := agent.GetCharacter()
// 	revActionID := ActionID{SpellID: 48545}

// 	manaMetrics := character.NewManaMetrics(revActionID)
// 	energyMetrics := character.NewEnergyMetrics(revActionID)
// 	rageMetrics := character.NewRageMetrics(revActionID)

// 	// Calculate desired downtime based on selected uptimeCount (1 count = 10% uptime, 0%-100%)
// 	totalDuration := time.Duration(ticks) * tickPeriod
// 	uptimePercent := float64(uptimeCount) / 100.0

// 	aura := character.GetOrRegisterAura(Aura{
// 		Label:    "Revitalize-" + label,
// 		ActionID: hotID,
// 		Duration: totalDuration,
// 		OnGain: func(aura *Aura, sim *Simulation) {
// 			pa := NewPeriodicAction(sim, PeriodicActionOptions{
// 				Period:   tickPeriod,
// 				NumTicks: ticks,
// 				OnAction: func(s *Simulation) {
// 					if s.RandomFloat("Revitalize Proc") < 0.15 {
// 						cpb := aura.Unit.GetCurrentPowerBar()
// 						if cpb == ManaBar {
// 							aura.Unit.AddMana(s, 0.01*aura.Unit.MaxMana(), manaMetrics)
// 						} else if cpb == EnergyBar {
// 							aura.Unit.AddEnergy(s, 8, energyMetrics)
// 						} else if cpb == RageBar {
// 							aura.Unit.AddRage(s, 4, rageMetrics)
// 						}
// 					}
// 				},
// 			})
// 			sim.AddPendingAction(pa)
// 		},
// 	})

// 	ApplyFixedUptimeAura(aura, uptimePercent, totalDuration, 1)
// }

const ShatteringThrowCD = time.Minute * 5

var InnervateAuraTag = "Innervate"

const InnervateDuration = time.Second * 20
const InnervateCD = time.Minute * 6

func InnervateManaThreshold(character *Character) float64 {
	if character.Class == proto.Class_ClassMage {
		// Mages burn mana really fast so they need a higher threshold.
		return character.MaxMana() * 0.7
	} else {
		return 1000
	}
}

// InnervateWaitsForEvocation is how much of the fight must be left for an Innervate to wait for the mage's
// own Evocation. The Fire, Frost and Arcane rotations cast Evocation only with more than 90 sec left.
const InnervateWaitsForEvocation = 90 * time.Second

func registerInnervateCD(agent Agent, numInnervates int32) {
	if numInnervates == 0 {
		return
	}

	character := agent.GetCharacter()
	innervateThreshold := 0.0
	innervateAura := InnervateAura(character, -1)
	var evocation *Spell

	character.Env.RegisterPostFinalizeEffect(func() {
		innervateThreshold = InnervateManaThreshold(character)
		evocation = character.GetSpell(ActionID{SpellID: 12051})
	})

	registerExternalConsecutiveCDApproximation(
		agent,
		externalConsecutiveCDApproximation{
			ActionID:         ActionID{SpellID: 29166, Tag: -1},
			AuraTag:          InnervateAuraTag,
			CooldownPriority: CooldownPriorityDefault,
			AuraDuration:     InnervateDuration,
			AuraCD:           InnervateCD,
			Type:             CooldownTypeMana,
			ShouldActivate: func(sim *Simulation, character *Character) bool {
				// A mage's own Evocation goes first while it's ready and the fight has time left for it, and
				// the Innervate comes at 10% mana only if the Evocation doesn't. At the mage's usual 70% it
				// came early, kept the mage above the Evocation's 20% until less than 90 sec were left, and so
				// took the Evocation's place. That cost a lean raid's Fire mage 14 DPS and a Frostfire mage
				// 39 (docs/raid_sim.md, Cooldowns given to someone else).
				if evocation != nil && evocation.IsReady(sim) && sim.GetRemainingDuration() > InnervateWaitsForEvocation {
					return character.CurrentMana() <= character.MaxMana()*0.1
				}
				// Only cast innervate when very low on mana, to make sure all other mana CDs are prioritized.
				return character.CurrentMana() <= innervateThreshold
			},
			AddAura: func(sim *Simulation, character *Character) {
				innervateAura.Activate(sim)
			},
		},
		numInnervates)
}

func InnervateAura(character *Character, actionTag int32) *Aura {
	actionID := ActionID{SpellID: 29166, Tag: actionTag}
	// TODO: Add metrics for increased regen from spirit (either add here and align ticks to mana tick or create mana tick hook?)
	// manaMetrics := character.NewManaMetrics(actionID)
	return character.GetOrRegisterAura(Aura{
		Label:    "Innervate-" + actionID.String(),
		Tag:      InnervateAuraTag,
		ActionID: actionID,
		Duration: InnervateDuration,
		OnGain: func(aura *Aura, sim *Simulation) {
			character.PseudoStats.SpiritRegenMultiplier += 4
			character.PseudoStats.MP5RegenMultiplier += innervateMP5Bonus(character)
			character.PseudoStats.ForceFullSpiritRegen = true
			character.UpdateManaRegenRates()
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			character.PseudoStats.SpiritRegenMultiplier -= 4
			character.PseudoStats.MP5RegenMultiplier -= innervateMP5Bonus(character)
			// A mage's Evocation still channeling keeps its full regen.
			evocation := character.GetAura(EvocationRegenLabel)
			character.PseudoStats.ForceFullSpiritRegen = evocation != nil && evocation.IsActive()
			character.UpdateManaRegenRates()
		},
	})
}

// Under Forever, Innervate's aura 110 multiplies the MP5 as well as the Spirit regen: a Tauren
// druid's ledger (wowsims/forever EV-0114, 1.60.1.70938) reads the regen under it as 5 × (Spirit
// regen + MP5) on 31 of 31 lines, and with Warchief's Blessing's MP5 up on 10 of 10, while
// Blessing of Wisdom's periodic energize ticks the same 30 mana under it (12 of 12). Classic's
// Innervate leaves MP5 alone.
func innervateMP5Bonus(character *Character) float64 {
	if character.Env != nil && character.Env.IsForever() {
		return 4
	}
	return 0
}

// EvocationRegenLabel is the mage's Evocation regen aura (sim/mage/evocation.go), which an Innervate ending
// mid-channel leaves its full regen.
const EvocationRegenLabel = "Evocation Regen"

var ManaTideTotemActionID = ActionID{SpellID: 16190}
var ManaTideTotemAuraTag = "ManaTideTotem"

// Mana Tide Totem stands for 13 sec under Forever and ticks every 3 sec, 4 times.
//
// The Forever client (70338) gives every rank 13 sec, where Classic's last 12. The ticks
// still come at 3, 6, 9 and 12 sec (shaman_audit.md 7.1).
const ManaTideTotemDuration = time.Second * 13
const ManaTideTotemTickPeriod = time.Second * 3
const ManaTideTotemCD = time.Minute * 5

func registerManaTideTotemCD(agent Agent, numManaTideTotems int32) {
	if numManaTideTotems == 0 {
		return
	}

	character := agent.GetCharacter()
	initialDelay := time.Duration(0)
	mttAura := ManaTideTotemAura(character, -1)

	character.Env.RegisterPostFinalizeEffect(func() {
		// Use first MTT at 60s, or halfway through the fight, whichever comes first.
		initialDelay = min(character.Env.BaseDuration/2, time.Second*60)
	})

	registerExternalConsecutiveCDApproximation(
		agent,
		externalConsecutiveCDApproximation{
			ActionID:         ManaTideTotemActionID.WithTag(-1),
			AuraTag:          ManaTideTotemAuraTag,
			CooldownPriority: CooldownPriorityDefault,
			AuraDuration:     ManaTideTotemDuration,
			AuraCD:           ManaTideTotemCD,
			Type:             CooldownTypeMana,
			ShouldActivate: func(sim *Simulation, character *Character) bool {
				// A normal resto shaman would wait to use MTT.
				return sim.CurrentTime >= initialDelay
			},
			AddAura: func(sim *Simulation, character *Character) {
				mttAura.Activate(sim)
			},
		},
		numManaTideTotems)
}

func ManaTideTotemAura(character *Character, actionTag int32) *Aura {
	actionID := ManaTideTotemActionID.WithTag(actionTag)

	// Each party member registers their own Mana Tide (PartyBuffs.mana_tide_totems), so the
	// totem pays only the member it's registered on.
	var metrics *ResourceMetrics
	if character.HasManaBar() {
		metrics = character.NewManaMetrics(actionID)
	}

	// Rank 4's 290 a tick, 363 from the class tuning of 2026-12-15 (25% more, hotfix push 115007;
	// sim/shaman/water_totems.go).
	manaPerTick := 290.0
	if character.Env.IsForever() && ForeverChangeLive(ForeverDec15Tuning) {
		manaPerTick = 363
	}

	return character.GetOrRegisterAura(Aura{
		Label:    "ManaTideTotem-" + actionID.String(),
		Tag:      ManaTideTotemAuraTag,
		ActionID: actionID,
		Duration: ManaTideTotemDuration,
		OnGain: func(aura *Aura, sim *Simulation) {
			StartPeriodicAction(sim, PeriodicActionOptions{
				Period:   ManaTideTotemTickPeriod,
				NumTicks: 4,
				OnAction: func(sim *Simulation) {
					if metrics != nil {
						character.AddMana(sim, manaPerTick, metrics)
					}
				},
			})
		},
	})
}

const ReplenishmentAuraDuration = time.Second * 15

// Creates the actual replenishment aura for a unit.
// func replenishmentAura(unit *Unit, _ ActionID) *Aura {
// 	if unit.ReplenishmentAura != nil {
// 		return unit.ReplenishmentAura
// 	}

// 	replenishmentDep := unit.NewDynamicStatDependency(stats.Mana, stats.MP5, 0.01)

// 	unit.ReplenishmentAura = unit.RegisterAura(Aura{
// 		Label:    "Replenishment",
// 		ActionID: ActionID{SpellID: 57669},
// 		Duration: ReplenishmentAuraDuration,
// 		OnGain: func(aura *Aura, sim *Simulation) {
// 			aura.Unit.EnableDynamicStatDep(sim, replenishmentDep)
// 		},
// 		OnExpire: func(aura *Aura, sim *Simulation) {
// 			aura.Unit.DisableDynamicStatDep(sim, replenishmentDep)
// 		},
// 	})

// 	return unit.ReplenishmentAura
// }

/* func spellPowerBonusEffect(aura *Aura, spellPowerBonus float64) *ExclusiveEffect {
	return aura.NewExclusiveEffect("SpellPowerBonus", false, ExclusiveEffect{
		Priority: spellPowerBonus,
		OnGain: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.AddStatsDynamic(sim, stats.Stats{
				stats.SpellPower: ee.Priority,
			})
		},
		OnExpire: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.AddStatsDynamic(sim, stats.Stats{
				stats.SpellPower: -ee.Priority,
			})
		},
	})
} */

// The rank the unit's level can have, so a level 20 character gets the 10 Strength of
// rank 1 rather than the 60 value.
var strengthOfEarthTotemLevels = []int32{0, 10, 24, 38, 52, 60}

// Forever's ranks, Classic gave 10, 20, 36, 61 and 77.
var strengthOfEarthTotemStrength = []float64{0, 7, 14, 25, 42, 53}

func StrengthOfEarthTotemAura(unit *Unit, multiplier float64) *Aura {
	rank := TernaryInt32(IncludeAQ, 5, 4)
	updateStats := BuffSpellValues[StrengthOfEarth].Multiply(multiplier).Floor()
	if unit.Level < CharacterMaxLevel {
		rank = int32(HighestRankAt(unit.Level, strengthOfEarthTotemLevels))
		updateStats = stats.Stats{stats.Strength: strengthOfEarthTotemStrength[rank]}.Multiply(multiplier).Floor()
	} else if !unit.Env.IncludeAQRanks() {
		// Rank 5 is taught by an Ahn'Qiraj tablet (21292), so Forever's launch has rank 4.
		rank = 4
		updateStats = stats.Stats{stats.Strength: strengthOfEarthTotemStrength[rank]}.Multiply(multiplier).Floor()
	}
	spellID := []int32{0, 8075, 8160, 8161, 10442, 25361}[rank]
	duration := time.Minute * 5 // Forever, Classic 2 min

	aura := unit.GetOrRegisterAura(Aura{
		Label:      "Strength of Earth Totem",
		ActionID:   ActionID{SpellID: spellID},
		Duration:   duration,
		BuildPhase: CharacterBuildPhaseBuffs,
		OnGain: func(aura *Aura, sim *Simulation) {
			if aura.Unit.Env.MeasuringStats && aura.Unit.Env.State != Finalized {
				unit.AddStats(updateStats)
			} else {
				unit.AddStatsDynamic(sim, updateStats)
			}
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			if aura.Unit.Env.MeasuringStats && aura.Unit.Env.State != Finalized {
				unit.AddStats(updateStats.Multiply(-1))
			} else {
				unit.AddStatsDynamic(sim, updateStats.Multiply(-1))
			}
		},
	})
	return aura
}

// StrengthOfEarthTotemRankAura is the buff of our own Strength of Earth Totem cast at a rank
// below the highest our level knows: that rank's Strength, where StrengthOfEarthTotemAura gives
// the highest (as another shaman's totem would). A leveling rotation may drop a cheap rank.
func StrengthOfEarthTotemRankAura(unit *Unit, rank int) *Aura {
	updateStats := stats.Stats{stats.Strength: strengthOfEarthTotemStrength[rank]}
	return unit.GetOrRegisterAura(Aura{
		Label:    fmt.Sprintf("Strength of Earth Totem (Rank %d)", rank),
		ActionID: ActionID{SpellID: []int32{0, 8075, 8160, 8161, 10442, 25361}[rank]},
		Duration: time.Minute * 5,
		OnGain: func(aura *Aura, sim *Simulation) {
			unit.AddStatsDynamic(sim, updateStats)
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			unit.AddStatsDynamic(sim, updateStats.Multiply(-1))
		},
	})
}

// The rank the unit's level can have. Forever's ranks give 49, 77 and 89 Agility, Classic
// gave 43, 67 and 77.
var graceOfAirTotemLevels = []int32{0, 42, 56, 60}
var graceOfAirTotemAgility = []float64{0, 49, 77, 89}

func GraceOfAirTotemAura(unit *Unit, multiplier float64) *Aura {
	rank := TernaryInt32(IncludeAQ, 3, 2)
	updateStats := BuffSpellValues[GraceOfAir].Multiply(multiplier).Floor()
	if unit.Level < CharacterMaxLevel {
		rank = int32(HighestRankAt(unit.Level, graceOfAirTotemLevels))
		updateStats = stats.Stats{stats.Agility: graceOfAirTotemAgility[rank]}.Multiply(multiplier).Floor()
	} else if !unit.Env.IncludeAQRanks() {
		// Rank 3 is taught by an Ahn'Qiraj tablet (21293), so Forever's launch has rank 2.
		rank = 2
		updateStats = stats.Stats{stats.Agility: graceOfAirTotemAgility[rank]}.Multiply(multiplier).Floor()
	}
	spellID := []int32{0, 8835, 10627, 25359}[rank]
	duration := time.Minute * 5 // Forever, Classic 2 min

	aura := unit.GetOrRegisterAura(Aura{
		Label:      "Grace of Air Totem",
		ActionID:   ActionID{SpellID: spellID},
		Duration:   duration,
		BuildPhase: CharacterBuildPhaseBuffs,
	})
	aura.NewExclusiveEffect(graceOfAirWindfuryCategory, false, ExclusiveEffect{
		Priority: 1,
		OnGain: func(_ *ExclusiveEffect, sim *Simulation) {
			unit.AddBuildPhaseStatsDynamic(sim, updateStats)
		},
		OnExpire: func(_ *ExclusiveEffect, sim *Simulation) {
			unit.AddBuildPhaseStatsDynamic(sim, updateStats.Multiply(-1))
		},
	})
	return aura
}

// graceOfAirWindfuryCategory holds Grace of Air's Agility, so two Grace of Air totems don't
// stack.
//
// Forever made Grace of Air and Windfury Totem exclusive, then undid it in client 1.60.1.70425
// ("Grace of Air Totem is no longer exclusive with Windfury Totem and Flametongue Totem",
// development notes 2026-10-15; Grace of Air's SpellMisc Attributes_11 lost 1024 on 10626 and
// 25360). Windfury Totem and Flametongue Totem stay exclusive (totem_weapon_buffs.go).
const graceOfAirWindfuryCategory = "GraceOfAirWindfury"

const BattleShoutRanks = 7

var BattleShoutSpellId = [BattleShoutRanks + 1]int32{0, 6673, 5242, 6192, 11549, 11550, 11551, 25289}
var BattleShoutBaseAP = [BattleShoutRanks + 1]float64{0, 20, 40, 57, 93, 138, 193, 232}
var BattleShoutLevel = [BattleShoutRanks + 1]int{0, 1, 12, 22, 32, 42, 52, 60}

// Forever's Battle Shout gives 60% of Classic's attack power by rank (139 at 60, Classic
// 232), because both factions now have blessings and totems on top of it. Improved Battle
// Shout is baseline, so its points do nothing under Forever.
var foreverBattleShoutAP = [BattleShoutRanks + 1]float64{0, 9, 21, 33, 51, 78, 111, 139}

// Each rank of Battle Shout also grows a little a level, from the level it's learned up to its
// max level (client 70338, SpellEffect and SpellLevels). Rank 3 gives 35 at level 30 and rank 6
// gives 115 at 60.
var foreverBattleShoutPerLevel = [BattleShoutRanks + 1]float64{0, 0.3, 0.3, 0.3, 0.6, 0.6, 0.6, 0.6}
var foreverBattleShoutMaxLevel = [BattleShoutRanks + 1]int32{0, 11, 21, 31, 41, 51, 61, 61}

func BattleShoutAura(unit *Unit, impBattleShout int32, boomingVoicePts int32, has3pcWrath bool) *Aura {
	rank := TernaryInt32(IncludeAQ, 7, 6)
	spellId := BattleShoutSpellId[rank]
	baseAP := BattleShoutBaseAP[rank]
	duration := time.Duration(float64(time.Minute*2) * (1 + 0.1*float64(boomingVoicePts)))
	if unit.Env.IsForever() {
		rank = int32(HighestRankAt(unit.Level, BattleShoutLevel[:]))
		if rank == BattleShoutRanks && !unit.Env.IncludeAQRanks() {
			// Rank 7 is taught by an Ahn'Qiraj book (21298), so Forever's launch has rank 6.
			rank = BattleShoutRanks - 1
		}
		spellId = BattleShoutSpellId[rank]
		baseAP = foreverBattleShoutAP[rank] + foreverBattleShoutPerLevel[rank]*float64(min(unit.Level, foreverBattleShoutMaxLevel[rank])-int32(BattleShoutLevel[rank]))
		impBattleShout = 0
		// 3 min (client 70338, spell 25289), and Booming Voice no longer adds to it.
		duration = time.Minute * 3
	}

	ap := math.Floor(baseAP*(1+0.05*float64(impBattleShout)) + TernaryFloat64(has3pcWrath, 30, 0))
	if unit.Env.IsForever() {
		// Keyed by its value, so a stronger shout from another warrior is its own aura and
		// the strongest counts (battleShoutCategory).
		label := "Battle Shout"
		if has3pcWrath {
			label = fmt.Sprintf("Battle Shout (%v)", ap)
		}
		aura := unit.GetOrRegisterAura(Aura{
			Label:      label,
			ActionID:   ActionID{SpellID: spellId},
			Duration:   duration,
			BuildPhase: CharacterBuildPhaseBuffs,
		})
		battleShoutEffect(aura, ap)
		return aura
	}

	return unit.GetOrRegisterAura(Aura{
		Label:      "Battle Shout",
		ActionID:   ActionID{SpellID: spellId},
		Duration:   duration,
		BuildPhase: CharacterBuildPhaseBuffs,
		OnGain: func(aura *Aura, sim *Simulation) {
			aura.Unit.AddStatsDynamic(sim, stats.Stats{stats.AttackPower: ap})
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			aura.Unit.AddStatsDynamic(sim, stats.Stats{stats.AttackPower: -ap})
		},
	})
}

// Under Forever a hunter pet's Furious Howl doesn't stack with Battle Shout: the two share one
// slot and only the stronger counts (wowsims/forever b1c943e9ac puts the howl in Battle Shout's
// category). Classic's shouts stack.
const battleShoutCategory = "BattleShout"

func battleShoutEffect(aura *Aura, ap float64) {
	aura.NewExclusiveEffect(battleShoutCategory, false, ExclusiveEffect{
		Priority: ap,
		OnGain: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.AddStatsDynamic(sim, stats.Stats{stats.AttackPower: ap})
		},
		OnExpire: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.AddStatsDynamic(sim, stats.Stats{stats.AttackPower: -ap})
		},
	})
}

// ForeverFuriousHowlAura is a hunter pet's Furious Howl on one ally: melee attack power for 60 sec,
// in Battle Shout's slot.
// ForeverFuriousHowlAt is the howl's rank at a level: its spell and its attack power, rounded down as
// Battle Shout's is. The rows are the wolf's (sim/hunter/pet_forever.go, foreverPetRanks), which a test
// there checks against these.
func ForeverFuriousHowlAt(level int32) (int32, float64, bool) {
	ranks := []struct {
		level, maxLevel, spellID int32
		base, perLevel           float64
	}{{10, 24, 24604, 5, 0.6}, {24, 40, 24605, 34, 0.02}, {40, 56, 24603, 60, 0.5}, {56, 60, 24597, 82, 0.4}}
	for i := len(ranks) - 1; i >= 0; i-- {
		if r := ranks[i]; r.level <= level {
			return r.spellID, math.Floor(r.base + r.perLevel*float64(min(level, r.maxLevel)-r.level)), true
		}
	}
	return 0, 0, false
}

func ForeverFuriousHowlAura(unit *Unit, spellID int32, ap float64) *Aura {
	// A howl below the top rank is an aura of its own, so a given howl and a pet's of another rank don't
	// share one (the exclusive effect would see two values for one aura).
	label := "Furious Howl"
	if ap != 83 {
		label = fmt.Sprintf("Furious Howl (%v)", ap)
	}
	aura := unit.GetOrRegisterAura(Aura{
		Label:    label,
		ActionID: ActionID{SpellID: spellID},
		Duration: time.Minute,
	})
	battleShoutEffect(aura, ap)
	return aura
}

// Forever's Trueshot Aura is a Marksmanship talent with five ranks from level 25. It only
// gives ranged attack power now, so a melee character gets nothing from it. The client (70338 to
// 70658) gave 30 / 40 / 50 / 75 / 50, and the launch realms' server hotfix of 2026-10-28 lowered
// ranks 1-4 to 15 / 22 / 30 / 40 (client 1.60.1.70753 has 15 / 22 / 30 / 40 / 50). The hotfix of
// 2026-11-03 (foreverchanges.pro, read from the realms' hotfix cache; Blizzard's 11-02 notes give
// the same values) raised them to 20 / 35 / 50 / 75 / 100. Blizzard 2026-12-04 class tuning
// (t/2438971), live Dec 4 (hotfix post t/2403040/19): 90 at max rank (was 100), lower ranks reduced
// proportionately: hotfix push 114597 gives 15 / 30 / 45 / 65 / 90 (1299346, 1299348, 19506, 20905,
// 20906), and rank 5 (20906, level 60) gives 90.
// A hunter still keeps every rank learned and casts the strongest (standards 8a; bestLearnedRank).
const ForeverTrueshotAuraRank5RAP = 90

var foreverTrueshotAuraLevel = [...]int{0, 25, 32, 40, 50, 60}
var foreverTrueshotAuraRAP = [...]float64{0, 15, 30, 45, 65, ForeverTrueshotAuraRank5RAP}

// bestLearnedRank is the strongest value among the ranks learned by level, for Forever spells
// whose top rank gives less than a lower one. Players can cast any rank they have learned.
func bestLearnedRank[L int | int32](level int32, learnLevels []L, values []float64) float64 {
	best := 0.0
	for r := 1; r <= HighestRankAt(level, learnLevels); r++ {
		best = max(best, values[r])
	}
	return best
}

func TrueshotAura(unit *Unit) *Aura {
	rangedAP := 100.0
	meleeAP := 100.0
	if unit.Env.IsForever() {
		rangedAP = bestLearnedRank(unit.Level, foreverTrueshotAuraLevel[:], foreverTrueshotAuraRAP[:])
		meleeAP = 0
		if unit.Level >= 60 {
			rangedAP = Assume("hunter_tsa60", rangedAP) // DPS Report assumption knob
		}
	}

	aura := MakePermanent(unit.RegisterAura(Aura{
		Label:    "Trueshot Aura",
		ActionID: ActionID{SpellID: 20906},
	}))

	makeExclusiveBuff(aura, BuffConfig{
		Category: "TrueshotAura",
		Stats: []StatConfig{
			{stats.AttackPower, meleeAP, false},
			{stats.RangedAttackPower, rangedAP, false},
		},
	})

	return aura
}

// Forever's Mark of the Wild and Gift of the Wild ranks, with Improved Mark of the Wild
// baseline (rank 7 gives 385 armor, 16 to every attribute and 27 to every resistance,
// Classic 285, 12 and 20). Gift of the Wild has ranks 6 and 7 only, at the same values.
var foreverMarkOfTheWildLevel = [...]int{0, 1, 10, 20, 30, 40, 50, 60}
var foreverMarkOfTheWildArmor = [...]float64{0, 34, 88, 142, 203, 263, 324, 385}
var foreverMarkOfTheWildStats = [...]float64{0, 0, 3, 5, 8, 11, 14, 16}
var foreverMarkOfTheWildResist = [...]float64{0, 0, 0, 0, 7, 14, 20, 27}

func foreverMarkOfTheWild(level int32) stats.Stats {
	rank := HighestRankAt(level, foreverMarkOfTheWildLevel[:])
	attr, resist := foreverMarkOfTheWildStats[rank], foreverMarkOfTheWildResist[rank]
	return stats.Stats{
		stats.BonusArmor:       foreverMarkOfTheWildArmor[rank],
		stats.Stamina:          attr,
		stats.Agility:          attr,
		stats.Strength:         attr,
		stats.Intellect:        attr,
		stats.Spirit:           attr,
		stats.ArcaneResistance: resist,
		stats.ShadowResistance: resist,
		stats.NatureResistance: resist,
		stats.FireResistance:   resist,
		stats.FrostResistance:  resist,
	}
}

// Forever's Power Word: Fortitude ranks, with Improved Power Word: Fortitude baseline (70
// Stamina at 60, Classic 54). Divine Spirit is baseline from level 30 at Classic's values.
var foreverFortitudeLevel = [...]int{0, 1, 12, 24, 36, 48, 60}
var foreverFortitudeStamina = [...]float64{0, 4, 10, 26, 42, 56, 70}
var foreverDivineSpiritLevel = [...]int{0, 30, 40, 50, 60}
var foreverDivineSpirit = [...]float64{0, 17, 23, 33, 40}

// Forever's Arcane Intellect ranks (client 70338). Arcane Brilliance is rank 5's 31.
var foreverArcaneIntellectLevel = [...]int{0, 1, 14, 28, 42, 56}
var foreverArcaneIntellect = [...]float64{0, 2, 7, 15, 22, 31}

// Forever's Devotion Aura ranks (client 70338). Improved Devotion Aura is gone.
var foreverDevotionAuraLevel = [...]int{0, 1, 10, 20, 30, 40, 50, 60}
var foreverDevotionAura = [...]float64{0, 55, 160, 275, 390, 505, 620, 735}

// Forever's Blood Pact ranks (client 70338). Each grows a little a level from the level it's
// learned up to its max level, so rank 5 gives 49 at 50 and 54 at 60, and rank 3 gives 22 at
// 30. The server drops the fraction, as it does for Battle Shout.
var foreverBloodPactLevel = [...]int{0, 4, 14, 26, 38, 50}
var foreverBloodPactBase = [...]float64{0, 3, 9, 21, 35, 49}
var foreverBloodPactPerLevel = [...]float64{0, 0.1, 0.3, 0.4, 0.4, 0.5}
var foreverBloodPactMaxLevel = [...]int32{0, 14, 24, 36, 48, 60}

func foreverBloodPact(level int32) float64 {
	rank := HighestRankAt(level, foreverBloodPactLevel[:])
	if rank == 0 {
		return 0
	}
	growth := foreverBloodPactPerLevel[rank] * float64(min(level, foreverBloodPactMaxLevel[rank])-int32(foreverBloodPactLevel[rank]))
	return math.Floor(foreverBloodPactBase[rank] + growth)
}

// Forever's Shadow Protection and the paladin's Fire and Frost Resistance Auras give 30 / 45 /
// 60 resistance by rank (client 70338). Only the levels they're learned at differ.
var foreverResistanceBuffValue = [...]float64{0, 30, 45, 60}
var foreverShadowProtectionLevel = [...]int{0, 30, 42, 56}
var foreverFireResistanceAuraLevel = [...]int{0, 36, 48, 60}
var foreverFrostResistanceAuraLevel = [...]int{0, 32, 44, 56}

func foreverResistanceBuff(level int32, rankLevels [4]int) float64 {
	return foreverResistanceBuffValue[HighestRankAt(level, rankLevels[:])]
}

// Scrolls of Stamina give 4 / 8 / 12 / 16 at ranks I to IV, which need level 5, 20, 35 and 50.
var scrollOfStaminaLevel = [...]int{0, 5, 20, 35, 50}
var scrollOfStamina = [...]float64{0, 4, 8, 12, 16}

// Scrolls of Intellect and Spirit by rank, at the best rank the character can read.
var scrollOfIntellectLevel = [...]int{0, 5, 20, 35, 50}
var scrollOfIntellect = [...]float64{0, 4, 8, 12, 16}
var scrollOfSpiritLevel = [...]int{0, 1, 15, 30, 45}
var scrollOfSpirit = [...]float64{0, 3, 7, 11, 15}

// Forever's blessings last an hour and the Improved Blessing talents are gone. Blessing
// of Might gives 14 / 25 / 40 / 61 / 83 / 112 / 133 attack power by rank, 72% of
// Classic's, and Blessing of Wisdom 12 / 18 / 24 / 30 / 36 / 40 mana per 5 sec, 120% of
// Classic's (wowhead's Forever database).
var foreverBlessingOfMightLevel = [...]int{0, 4, 12, 22, 32, 42, 52, 60}
var foreverBlessingOfMightSpellId = [...]int32{0, 19740, 19834, 19835, 19836, 19837, 19838, 25291}
var foreverBlessingOfMightAP = [...]float64{0, 14, 25, 40, 61, 83, 112, 133}
var foreverBlessingOfWisdomLevel = [...]int{0, 14, 24, 34, 44, 54, 60}
var foreverBlessingOfWisdomMP5 = [...]float64{0, 12, 18, 24, 30, 36, 40}

// Mana Spring Totem gives 4 / 6 / 8 / 10 mana every 2 sec by rank, the same as Classic
// (ForeverChanges spellbook). That is 10 / 15 / 20 / 25 mana per 5 sec. Improved is
// Restorative Totems 5/5 (25%).
var manaSpringTotemLevel = [...]int{0, 26, 36, 46, 56}
var manaSpringTotemMP5 = [...]float64{0, 10, 15, 20, 25}

func BlessingOfMightAura(unit *Unit, impBomPts int32) *Aura {
	spellID := TernaryInt32(IncludeAQ, 25291, 19838)

	bonusAP := math.Floor(BuffSpellValues[BlessingOfMight][stats.AttackPower] * (1 + 0.04*float64(impBomPts)))
	if unit.Env.IsForever() {
		rank := HighestRankAt(unit.Level, foreverBlessingOfMightLevel[:])
		spellID = foreverBlessingOfMightSpellId[rank]
		bonusAP = foreverBlessingOfMightAP[rank]
	}

	aura := MakePermanent(unit.GetOrRegisterAura(Aura{
		Label:      "Blessing of Might",
		ActionID:   ActionID{SpellID: spellID},
		Duration:   NeverExpires,
		BuildPhase: CharacterBuildPhaseBuffs,
	}))

	makeExclusiveBuff(aura, BuffConfig{
		Category: "Paladin Physical Buffs",
		Stats: []StatConfig{
			{stats.AttackPower, bonusAP, false},
		},
	})

	return aura
}

// TODO: Are there exclusive AP buffs in SoD?
// func attackPowerBonusEffect(aura *Aura, apBonus float64) *ExclusiveEffect {
// 	return aura.NewExclusiveEffect("AttackPowerBonus", false, ExclusiveEffect{
// 		Priority: apBonus,
// 		OnGain: func(ee *ExclusiveEffect, sim *Simulation) {
// 			ee.Aura.Unit.AddStatsDynamic(sim, stats.Stats{
// 				stats.AttackPower:       ee.Priority,
// 				stats.RangedAttackPower: ee.Priority,
// 			})
// 		},
// 		OnExpire: func(ee *ExclusiveEffect, sim *Simulation) {
// 			ee.Aura.Unit.AddStatsDynamic(sim, stats.Stats{
// 				stats.AttackPower:       -ee.Priority,
// 				stats.RangedAttackPower: -ee.Priority,
// 			})
// 		},
// 	})
// }

func BattleSquawkAura(character *Unit, stackcount int32) *Aura {
	aura := character.GetOrRegisterAura(Aura{
		Label:      "Battle Squawk",
		ActionID:   ActionID{SpellID: 23060},
		Duration:   time.Minute * 4,
		MaxStacks:  5,
		BuildPhase: CharacterBuildPhaseBuffs,
		OnReset: func(aura *Aura, sim *Simulation) {
			aura.Activate(sim)
		},
		OnGain: func(aura *Aura, sim *Simulation) {
			aura.SetStacks(sim, stackcount)
		},
		OnStacksChange: func(aura *Aura, sim *Simulation, oldStacks, newStacks int32) {
			character.MultiplyMeleeSpeed(sim, math.Pow(1.05, float64(newStacks-oldStacks)))
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			aura.SetStacks(sim, 0)
		},
	})
	return aura
}

// func healthBonusEffect(aura *Aura, healthBonus float64) *ExclusiveEffect {
// 	return aura.NewExclusiveEffect("HealthBonus", false, ExclusiveEffect{
// 		Priority: healthBonus,
// 		OnGain: func(ee *ExclusiveEffect, sim *Simulation) {
// 			ee.Aura.Unit.AddStatsDynamic(sim, stats.Stats{
// 				stats.Health: ee.Priority,
// 			})
// 		},
// 		OnExpire: func(ee *ExclusiveEffect, sim *Simulation) {
// 			ee.Aura.Unit.AddStatsDynamic(sim, stats.Stats{
// 				stats.Health: -ee.Priority,
// 			})
// 		},
// 	})
// }

// CreateExtraAttackAuraCommon returns the aura that procs the extra attacks. It is not
// active on its own: the caller makes it permanent or turns it on and off. While blocked
// returns true the aura procs nothing (nil means never blocked). Only landed hits that
// match procMask roll for a proc. The aura reports its metrics under actionID (none when
// empty), and each proc's short attack power buff is buffLabel, under buffActionID.
func CreateExtraAttackAuraCommon(character *Character, actionID ActionID, buffActionID ActionID, auraLabel string, buffLabel string, rank int32, getBonusAP func(aura *Aura, rank int32) float64, blocked func() bool, rollsOn func(spell *Spell) bool) *Aura {
	aura, _ := createExtraAttackAura(character, actionID, buffActionID, auraLabel, buffLabel, rank, getBonusAP, blocked, rollsOn, false)
	return aura
}

// createExtraAttackAura is CreateExtraAttackAuraCommon, and also returns the proc's roll for a
// spell's hit that counts, which the aura calls on each landed hit it hears. With apInOwnHit the
// bonus attack power goes into the proc's own extra attack alone (SetExtraAttackBonusAP), and the
// buff aura only marks the proc, with one charge that the next white swing to land takes.
func createExtraAttackAura(character *Character, actionID ActionID, buffActionID ActionID, auraLabel string, buffLabel string, rank int32, getBonusAP func(aura *Aura, rank int32) float64, blocked func() bool, rollsOn func(spell *Spell) bool, apInOwnHit bool) (*Aura, func(sim *Simulation, spell *Spell)) {
	var bonusAP float64

	apBuffAura := character.GetOrRegisterAura(Aura{
		Label:     buffLabel,
		ActionID:  buffActionID,
		Duration:  time.Millisecond * 1500,
		MaxStacks: 2,
		OnGain: func(aura *Aura, sim *Simulation) {
			if apInOwnHit {
				return
			}
			bonusAP = getBonusAP(aura, rank)
			aura.Unit.AddStatsDynamic(sim, stats.Stats{stats.AttackPower: bonusAP})
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			if apInOwnHit {
				return
			}
			aura.Unit.AddStatsDynamic(sim, stats.Stats{stats.AttackPower: -bonusAP})
		},
	})

	MakePermanent(character.GetOrRegisterAura(Aura{
		Label:     "Extra Attacks  (Main Hand)", // Tracks Stored Extra Attacks from all sources
		ActionID:  ActionID{SpellID: 21919},     // Thrash ID
		Duration:  NeverExpires,
		MaxStacks: 4, // Max is 4 extra attacks stored - more can proc after
		OnInit: func(aura *Aura, sim *Simulation) {
			aura.Unit.AutoAttacks.mh.extraAttacksAura = aura
		},
	}))

	icd := Cooldown{
		Timer:    character.NewTimer(),
		Duration: time.Millisecond * 1500,
	}

	apBuffAura.Icd = &icd
	if apInOwnHit {
		character.SetExtraAttackBonusAP(buffActionID, getBonusAP(apBuffAura, rank))
	}

	// roll is the proc's chance for a hit that counts: landed, and one the proc hears.
	roll := func(sim *Simulation, spell *Spell) {
		if !rollsOn(spell) || spell.Flags.Matches(SpellFlagSuppressEquipProcs) {
			return
		}
		if blocked != nil && blocked() {
			return
		}

		if icd.IsReady(sim) && sim.RandomFloat(auraLabel) < 0.2 {
			icd.Use(sim)
			apBuffAura.Activate(sim)
			// aura is up _before_ the triggering swing lands, so if triggered by an auto attack, the aura fades right after the extra attack lands.
			if apInOwnHit || spell.ProcMask == ProcMaskMeleeMHAuto || spell.ProcMask == ProcMaskMeleeOHAuto {
				apBuffAura.SetStacks(sim, 1)
			} else {
				apBuffAura.SetStacks(sim, 2)
			}

			character.AutoAttacks.ExtraMHAttackProc(sim, 1, buffActionID, spell)
		}
	}

	return character.GetOrRegisterAura(Aura{
		Label:    auraLabel,
		ActionID: actionID,
		Duration: NeverExpires,
		OnSpellHitDealt: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			// charges are removed by every auto or next melee, whether it lands or not
			//  this directly contradicts https://github.com/magey/classic-warrior/wiki/Windfury-Totem#triggered-by-melee-spell-while-an-on-next-swing-attack-is-queued
			//  but can be seen in both "vanilla" and "sod" era logs
			if apBuffAura.IsActive() && spell.ProcMask.Matches(ProcMaskMeleeWhiteHit) {
				apBuffAura.RemoveStack(sim)
			}

			if result.Landed() {
				roll(sim, spell)
			}
		},
	}), roll
}

func GetWildStrikesAP(aura *Aura, rank int32) float64 {
	return 0.2 * aura.Unit.GetStat(stats.AttackPower)
}

const WindfuryRanks = 3

var (
	// The totem spells, which the raid's totem reports its uptime under.
	WindfuryTotemSpellId = [WindfuryRanks + 1]int32{0, 8512, 10613, 10614}
	WindfuryBuffSpellId  = [WindfuryRanks + 1]int32{0, 8516, 10608, 10610}
	// Forever's totem gives less than Classic's 122, 229 and 315.
	WindfuryBuffBonusAP = [WindfuryRanks + 1]float64{0, 95, 179, 246}
)

// IsWindfuryTotemAttack says whether the extra attack being cast now came from Windfury Totem.
func (aa *AutoAttacks) IsWindfuryTotemAttack() bool {
	return isWindfuryTotemSource(aa.ExtraAttackSource())
}

// isWindfuryTotemSource says whether an extra attack's source is Windfury Totem's proc.
func isWindfuryTotemSource(source ActionID) bool {
	if source.SpellID == 0 {
		return false
	}
	for _, id := range WindfuryBuffSpellId[1:] {
		if source.SpellID == id {
			return true
		}
	}
	return false
}

func GetWindfuryAP(aura *Aura, rank int32) float64 {
	return WindfuryBuffBonusAP[rank]
}

// WindfuryTotemBuffAura is the Windfury Totem buff at the given rank. It is not active on
// its own. Since Blizzard's 2026-11-10 hotfixes it works next to Windfury Weapon on the main
// hand ("Weapon imbues and Weapon totems can now be used at the same time"): both can proc.
// Each keeps its own chance and internal cooldown, since the post says nothing of a shared one
// (report assumption wf_weapon_totem_icd).
// It reports its metrics under actionID (none when empty: a shaman's own totem reports its
// party aura instead, see air_totems.go). Each proc's attack power buff is "Windfury Attack"
// (with the label's rank), so it doesn't read as the totem's uptime. The label itself stays:
// tests roll each label's own random stream.
//
// Only main hand hits proc it, in Era and under Forever. Forever's totem is a raid aura with
// nothing in its proc data that ties it to a weapon (ProcTypeMask 0x14), but client 70425
// edited its description to "Each main hand hit has a 20% chance", and the user ruled for main
// hand only (2026-10-16; report assumption wf_totem_offhand, one value). The extra swing is a
// main hand one.
//
// Under Forever it rolls on every landed main hand melee hit, white or special
// (windfuryTotemRollsOnForever). Blizzard's hotfixes of November 13, 2026 (t/2403040): "Windfury
// Totem is now correctly activated by all melee abilities even if it doesn't involve your main
// hand weapon. Developers' notes: Strikes from abilities that involve your offhand weapon like
// Whirlwind or Mutilate do not have a chance to activate Windfury. The main-hand strike from those
// abilities still does." So Holy Strike, Stormstrike, Bloodthirst and a weaponless main hand
// melee special (Judgement of Command, melee again since the same hotfixes) roll it, where the
// client flag list of the November 12 rule (Attributes_3 0x400 / Attributes_0 0x4) left them out.
// Off-hand swings and strikes don't. Nor do Seal of Righteousness and Seal of Fury's on-hit procs,
// which are no melee ability, or Windfury Weapon's attacks since about Nov 17 (SpellFlagNoWindfuryTotem;
// sim/shaman/windfury_weapon.go has the counts). Seal of Command's hit does, at about a
// white swing's chance (wowsims/forever EV-0008: 0.89 of the same paladins' white swings, 53
// paladins, logs of 2026-11-25 to 11-27).
//
// Extra attack swings roll it like any main hand swing (Hand of Justice, Sword Specialization,
// Thrash, Reckoning, and an ability one of them swings): wowsims/forever EV-0008, logs after the
// 2026-11-13 hotfix, 34 of 216 extra attack swings rolled it. The totem's own extra swing can roll
// it too, but it lands in the same instant, inside the 100 ms cooldown its proc has just started,
// so it never chains into another (as wowsims/forever's drivers.go). From 2026-11-12 to 2026-11-25
// no extra attack rolled it, on the user's log audit of Nov 6-11 (before the hotfix; standards
// item 17); the user's ruling of 2026-11-25 replaced that with EV-0008's log.
func WindfuryTotemBuffAura(character *Character, rank int32, label string, actionID ActionID) *Aura {
	buffActionID := ActionID{SpellID: WindfuryBuffSpellId[rank]}
	buffLabel := strings.Replace(strings.TrimSuffix(label, " Raid"), "Windfury Totem", "Windfury Attack", 1)
	rollsOn := func(spell *Spell) bool { return spell.ProcMask.Matches(ProcMaskMeleeMH) }
	if character.Env.IsForever() {
		rollsOn = windfuryTotemRollsOnForever
	}
	aura, roll := createExtraAttackAura(character, actionID, buffActionID, label, buffLabel, rank, GetWindfuryAP, nil, rollsOn, character.Env.IsForever())
	if character.Env.IsForever() {
		character.addWindfuryTotemCastRoll(aura, roll)
		// Under Forever the attack power reaches only the totem's own hit: that extra swing gets it
		// for its cast alone (createExtraAttackAura's apInOwnHit), and the "Windfury Attack" buff
		// only marks the proc, so no ability, off-hand swing or later white swing gets it (user
		// ruling 2026-12-23, Forever's Warcraft Logs). Up to Nov 13 the logs show a real 1 sec buff that abilities got; since the
		// Nov 13-14 hotfixes the hit is a SPELL_DAMAGE strike (10610) and the sheet attack power
		// never rises with it (2 of about 14,300 later events show the +246), while the strike's
		// damage over the same warrior's white hits fits +230 to +300 attack power in most of 29
		// warrior logs (ranks 1 and 2 add none). wowsims/forever adds it inside the strike alone
		// (buffs/drivers.go newWindfuryTotemStrike). Before, a proc off an ability kept a second
		// charge for the next white swing within 1 sec (user rulings 2026-11-15, replaced).
		// Era keeps Classic's 1.5 sec buff with its charges.
		buff := character.GetAura(buffLabel)
		buff.Duration = time.Second
		// The proc's internal cooldown is 100 ms under Forever, the raid aura 10612's in the
		// client store wowsims/forever reads (2026-10-30), and the raid auras' ProcCategoryRecovery
		// in client 1.60.1.70959 (SpellAuraOptions 121576 / 124212 / 124158 for 8515 / 10609 /
		// 10612, 100 ms, 20%). Blizzard's November 16 hotfix ("Windfury Totem attacks ... had no
		// internal cooldown", fixed; t/2403040 post 11) gives no number. The Era sim's 1.5 sec
		// stays for Classic.
		//
		// Client 70959 also reshapes the buff spells (8516 / 10608 / 10610): no duration, no
		// charges, no extra-attack effect, and effect 0 is a weapon damage strike on the enemy;
		// the attack power moved to the raid auras' second effect. The sim keeps its white extra
		// swing, which never glances (spell_outcome.go), with the bonus attack power in that swing
		// alone (above).
		buff.Icd.Duration = time.Millisecond * 100
	}
	return aura
}

// addWindfuryTotemCastRoll keeps a Windfury Totem buff's roll for RollWindfuryTotemOnCast, once
// for each buff aura (a shaman's totem asks for its receivers' buffs again on each cast).
func (character *Character) addWindfuryTotemCastRoll(aura *Aura, roll func(sim *Simulation, spell *Spell)) {
	for _, r := range character.windfuryTotemCastRolls {
		if r.aura == aura {
			return
		}
	}
	character.windfuryTotemCastRolls = append(character.windfuryTotemCastRolls, windfuryTotemCastRoll{aura, roll})
}

type windfuryTotemCastRoll struct {
	aura *Aura
	roll func(sim *Simulation, spell *Spell)
}

// RollWindfuryTotemOnCast rolls each Windfury Totem buff the character has up once for spell's
// cast, apart from the roll its landed damage makes. It is for a cast that strikes on its own
// before its damage (Forever's Execute, sim/warrior/execute.go), so a landed cast rolls the totem
// twice. Both rolls come within the proc's 100 ms cooldown, so the second one counts only when
// the first misses: 36% of casts proc it, 1.8 times one roll's 20%.
func (character *Character) RollWindfuryTotemOnCast(sim *Simulation, spell *Spell) {
	for _, r := range character.windfuryTotemCastRolls {
		if r.aura.IsActive() {
			r.roll(sim, spell)
		}
	}
}

// windfuryTotemRollsOnForever says whether a landed hit rolls Windfury Totem under Forever: any
// main hand melee hit, white or special, but not an off-hand one, a seal's on-hit proc or
// Windfury Weapon's attacks (SpellFlagNoWindfuryTotem). A rogue's Shank is the off-hand exception
// (SpellFlagRollsWindfuryTotem): wowsims/forever's EV-0155 count of the 2026-11-20 to 11-27
// Warcraft Logs reports has 5,486 totem hits after 53,871 lone Shanks (10.18%, a Sinister
// Strike's rate), against 2 in 26,981 baselines 2 sec later; the hit it sets off strikes with the
// main hand like any other (EV-0230).
func windfuryTotemRollsOnForever(spell *Spell) bool {
	if spell.Flags.Matches(SpellFlagRollsWindfuryTotem) {
		return true
	}
	return spell.ProcMask.Matches(ProcMaskMeleeMH) && !spell.Flags.Matches(SpellFlagNoWindfuryTotem)
}

///////////////////////////////////////////////////////////////////////////
//                            World Buffs
///////////////////////////////////////////////////////////////////////////

// ForeverRaidInstance says whether a Forever fight is in a raid instance, where the world buffs do
// nothing. Blizzard confirmed it (the user, 2026-11-25), and in the Forever client (1.60.1.70959)
// the auras of Rallying Cry of the Dragonslayer (22888, Onyxia's and Nefarian's heads), Warchief's
// Blessing (16609), Songflower Serenade (15366), Fengus' Ferocity (22817), Mol'dar's Moxie (22818),
// Slip'kik's Savvy (22820) and every Sayge's Dark Fortune (23735 to 23738, 23766 to 23769) read
// "No effect while in a raid instance". Since client 1.60.1.71139 every one of them, Spirit of
// Zandalar (24425) included though its tooltip lacks the text, carries SpellMisc Attributes_6 0x800
// (not in raid instances), as does Warchief's Blessing's NPC variant (460939) and Battle Shout 25101.
// The sim has no zone to test that flag against, so the encounter says where the fight is: a leveling
// session, an outdoor fight (outdoor_terrain), a PvP fight or one marked outside_raid is outside a
// raid instance, and every other fight is a raid boss. Other rulesets have no such rule.
func (env *Environment) ForeverRaidInstance() bool {
	if !env.IsForever() {
		return false
	}
	enc := &env.Encounter
	return enc.leveling == nil && !enc.PvP && !enc.OutsideRaid && enc.OutdoorTerrain == proto.OutdoorTerrain_OutdoorTerrainNone
}

func ApplyDragonslayerBuffs(unit *Unit, buffs *proto.IndividualBuffs) {
	eeCategory := "DragonslayerBuff"
	if buffs.RallyingCryOfTheDragonslayer {
		ApplyRallyingCryOfTheDragonslayer(unit, eeCategory)
	}
}

func ApplyRallyingCryOfTheDragonslayer(unit *Unit, category string) {
	aura := MakePermanent(unit.RegisterAura(Aura{
		Label:      "Rallying Cry of the Dragonslayer",
		ActionID:   ActionID{SpellID: 22888},
		BuildPhase: CharacterBuildPhaseBuffs,
	}))

	makeExclusiveBuff(aura, BuffConfig{
		Category: category,
		Stats: []StatConfig{
			{stats.SpellCrit, 10 * SpellCritRatingPerCritChance, false},
			{stats.MeleeCrit, 5 * CritRatingPerCritChance, false},
			// TODO: {stats.RangedCrit, 5*CritRatingPerCritChance, false},
			{stats.AttackPower, 140, false},
			{stats.RangedAttackPower, 140, false},
		},
	})
}

func ApplySpiritOfZandalar(unit *Unit) {
	aura := MakePermanent(unit.RegisterAura(Aura{
		Label:      "Spirit of Zandalar",
		ActionID:   ActionID{SpellID: 24425},
		BuildPhase: CharacterBuildPhaseBuffs,
		OnInit: func(aura *Aura, sim *Simulation) {
			unit.AddMoveSpeedModifier(&aura.ActionID, 1.10)
		},
	}))

	makeExclusiveBuff(aura, BuffConfig{
		Category: "ZandalarBuff",
		Stats: []StatConfig{
			{stats.Agility, 1.15, true},
			{stats.Intellect, 1.15, true},
			{stats.Spirit, 1.15, true},
			{stats.Stamina, 1.15, true},
			{stats.Strength, 1.15, true},
		},
	})
}

func ApplySongflowerSerenade(unit *Unit) {
	aura := MakePermanent(unit.RegisterAura(Aura{
		Label:      "Songflower Serenade",
		ActionID:   ActionID{SpellID: 15366},
		BuildPhase: CharacterBuildPhaseBuffs,
	}))

	makeExclusiveBuff(aura, BuffConfig{
		Category: "SongflowerSerenade",
		Stats: []StatConfig{
			{stats.Agility, 15, false},
			{stats.Intellect, 15, false},
			{stats.Spirit, 15, false},
			{stats.Stamina, 15, false},
			{stats.Strength, 15, false},
			{stats.MeleeCrit, 5, false},
			// TODO: {stats.RangedCrit, 5, false},
			{stats.SpellCrit, 5, false},
		},
	})
}

func ApplyWarchiefsBuffs(unit *Unit, buffs *proto.IndividualBuffs, isAlliance bool, isHorde bool) {
	if buffs.WarchiefsBlessing /* && isHorde */ {
		ApplyWarchiefsBlessing(unit, "WarchiefsBuff")
	}
}

func ApplyWarchiefsBlessing(unit *Unit, category string) {
	aura := MakePermanent(unit.RegisterAura(Aura{
		Label:      "Warchief's Blessing",
		ActionID:   ActionID{SpellID: 16609},
		BuildPhase: CharacterBuildPhaseBuffs,
	}))

	makeExclusiveBuff(aura, BuffConfig{
		Category: category,
		Stats: []StatConfig{
			{stats.Health, 300, false},
			{stats.MP5, 10, false},
		},
		// Under Forever it hastes casts too: a combat log has Lightning Bolt cast in 1.30s with it
		// against 1.505s without (2026-11-18), and the spell GCD shortens with it (cast.go
		// hastedGCD). Classic's 16609 hastes melee only.
		ExtraOnGain: func(aura *Aura, sim *Simulation) {
			aura.Unit.PseudoStats.MeleeSpeedMultiplier *= 1.15
			if aura.Unit.Env.IsForever() {
				aura.Unit.PseudoStats.RangedSpeedMultiplier *= 1.15
				aura.Unit.MultiplyCastSpeed(1.15)
			}
		},
		ExtraOnExpire: func(aura *Aura, sim *Simulation) {
			aura.Unit.PseudoStats.MeleeSpeedMultiplier /= 1.15
			if aura.Unit.Env.IsForever() {
				aura.Unit.PseudoStats.RangedSpeedMultiplier /= 1.15
				aura.Unit.MultiplyCastSpeed(1 / 1.15)
			}
		},
	})
}

// Fengus' Ferocity: 200 attack power and ranged attack power. Under Forever it also gives 115
// spell damage and healing: the Forever client adds a 230 spell damage and healing row to 22817
// (dummy auras since 70707, so a script applies them), and the realms' hotfix of November 23
// halved it (foreverchanges.pro "Found in the game" for build 1.60.1.71091: "Fengus' Ferocity now
// increases spell damage and healing by up to 115 (was 230). Its 200 attack power is unchanged.";
// Blizzard's hotfixes of November 23, 2026: "was granting twice as much Spell Power as intended").
func ApplyFengusFerocity(unit *Unit) {
	aura := MakePermanent(unit.RegisterAura(Aura{
		Label:      "Fengus' Ferocity",
		ActionID:   ActionID{SpellID: 22817},
		BuildPhase: CharacterBuildPhaseBuffs,
	}))

	buffStats := []StatConfig{
		{stats.AttackPower, 200, false},
		{stats.RangedAttackPower, 200, false},
	}
	if unit.Env.IsForever() {
		buffStats = append(buffStats, StatConfig{stats.SpellPower, 115, false})
	}
	makeExclusiveBuff(aura, BuffConfig{
		Category: "FengusFerocity",
		Stats:    buffStats,
	})
}

func ApplyMoldarsMoxie(unit *Unit) {
	aura := MakePermanent(unit.RegisterAura(Aura{
		Label:      "Moldar's Moxie",
		ActionID:   ActionID{SpellID: 22818},
		BuildPhase: CharacterBuildPhaseBuffs,
	}))

	makeExclusiveBuff(aura, BuffConfig{
		Category: "MoldarsMoxie",
		Stats: []StatConfig{
			{stats.Stamina, 1.15, true},
		},
	})
}

func ApplySlipkiksSavvy(unit *Unit) {
	aura := MakePermanent(unit.RegisterAura(Aura{
		Label:      "Slip'kik's Savvy",
		ActionID:   ActionID{SpellID: 22820},
		BuildPhase: CharacterBuildPhaseBuffs,
	}))

	makeExclusiveBuff(aura, BuffConfig{
		Category: "SlipkiksSavvy",
		Stats: []StatConfig{
			{stats.SpellCrit, 3 * SpellCritRatingPerCritChance, false},
		},
	})
}

func ApplySaygesFortunes(character *Character, fortune proto.SaygesFortune) {
	var label string
	var spellID int32

	config := BuffConfig{
		Category: "SaygesFortune",
	}

	switch fortune {
	case proto.SaygesFortune_SaygesDamage:
		label = "Sayge's Dark Fortune of Damage"
		spellID = 23768
		config.ExtraOnGain = func(aura *Aura, sim *Simulation) {
			aura.Unit.PseudoStats.DamageDealtMultiplier *= 1.10
		}
		config.ExtraOnExpire = func(aura *Aura, sim *Simulation) {
			aura.Unit.PseudoStats.DamageDealtMultiplier /= 1.10
		}
	case proto.SaygesFortune_SaygesAgility:
		label = "Sayge's Dark Fortune of Agility"
		spellID = 23736
		addAgility := character.GetBaseStats()[stats.Agility] * 0.1
		config.Stats = []StatConfig{
			{stats.Agility, addAgility, false},
		}
	case proto.SaygesFortune_SaygesIntellect:
		label = "Sayge's Dark Fortune of Intellect"
		spellID = 23766
		addIntellect := character.GetBaseStats()[stats.Intellect] * 0.1
		config.Stats = []StatConfig{
			{stats.Intellect, addIntellect, false},
		}
	case proto.SaygesFortune_SaygesSpirit:
		label = "Sayge's Dark Fortune of Spirit"
		spellID = 23738
		addSpirit := character.GetBaseStats()[stats.Spirit] * 0.1
		config.Stats = []StatConfig{
			{stats.Spirit, addSpirit, false},
		}
	case proto.SaygesFortune_SaygesStamina:
		label = "Sayge's Dark Fortune of Stamina"
		spellID = 23737
		addStamina := character.GetBaseStats()[stats.Stamina] * 0.1
		config.Stats = []StatConfig{
			{stats.Stamina, addStamina, false},
		}
	}

	aura := MakePermanent(character.RegisterAura(Aura{
		Label:      label,
		ActionID:   ActionID{SpellID: spellID},
		BuildPhase: CharacterBuildPhaseBuffs,
	}))

	makeExclusiveBuff(aura, config)
}

// Equip: Restore 11 mana per 5 seconds to all party members within 30 yards by 2%.
func AtieshMp5Effect(unit *Unit, idx int32) *Aura {
	label := fmt.Sprintf("Atiesh Greatstaff of the Guardian (MP5) %d", idx)

	if unit.HasAura(label) {
		return unit.GetAura(label)
	}

	stats := stats.Stats{
		stats.MP5: 11,
	}

	return MakePermanent(unit.RegisterAura(Aura{
		ActionID:   ActionID{SpellID: 28145}.WithTag(idx),
		Label:      label,
		BuildPhase: CharacterBuildPhaseBuffs,
	}).AttachStatsBuff(stats))
}

// Equip: Increases healing done by up to 62 and damage done by up to 19 for all magical spells and effects of all party members within 30.
func AtieshHealingEffect(unit *Unit, idx int32) *Aura {
	label := fmt.Sprintf("Atiesh Greatstaff of the Guardian (Healing) %d", idx)

	if unit.HasAura(label) {
		return unit.GetAura(label)
	}

	stats := stats.Stats{
		stats.HealingPower: 62,
	}

	return MakePermanent(unit.RegisterAura(Aura{
		ActionID:   ActionID{SpellID: 28144}.WithTag(idx),
		Label:      label,
		BuildPhase: CharacterBuildPhaseBuffs,
	}).AttachStatsBuff(stats))
}

// Equip: Increases the spell critical chance of all party members within 30 yards by 2%.
func AtieshSpellCritEffect(unit *Unit, idx int32) *Aura {
	label := fmt.Sprintf("Atiesh Greatstaff of the Guardian (Mage) %d", idx)

	if unit.HasAura(label) {
		return unit.GetAura(label)
	}

	stats := stats.Stats{stats.SpellCrit: 2 * SpellCritRatingPerCritChance}

	return MakePermanent(unit.RegisterAura(Aura{
		ActionID:   ActionID{SpellID: 28142}.WithTag(idx),
		Label:      label,
		BuildPhase: CharacterBuildPhaseBuffs,
	}).AttachBuildPhaseStatsBuff(stats))
}

// Equip: Increases damage and healing done by magical spells and effects of all party members within 30 yards by up to 33.
func AtieshSpellPowerEffect(unit *Unit, idx int32) *Aura {
	label := fmt.Sprintf("Atiesh Greatstaff of the Guardian (Warlock) %d", idx)

	if unit.HasAura(label) {
		return unit.GetAura(label)
	}

	stats := stats.Stats{stats.SpellPower: 33}

	return MakePermanent(unit.RegisterAura(Aura{
		ActionID:   ActionID{SpellID: 28143}.WithTag(idx),
		Label:      label,
		BuildPhase: CharacterBuildPhaseBuffs,
	}).AttachBuildPhaseStatsBuff(stats))
}
