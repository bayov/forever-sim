package paladin

import (
	"time"

	"github.com/wowsims/classic/sim/common/guardians"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// The Forever trees of client 1.60.1.70707 with the launch realms' October 30 hotfix
// (1.60.1.70707+hf): 17 talents in each.
var TalentTreeSizes = [3]int{17, 17, 17}

const (
	SpellFlag_Forbearance = core.SpellFlagAgentReserved1
)

const (
	SpellCode_PaladinNone = iota

	SpellCode_PaladinExorcism
	SpellCode_PaladinHolyShock
	SpellCode_PaladinHolyWrath
	SpellCode_PaladinJudgementOfCommand
	SpellCode_PaladinJudgementOfRighteousness
	SpellCode_PaladinConsecration
	SpellCode_PaladinHolyShield
	SpellCode_PaladinHolyShieldProc
	SpellCode_PaladinLayOnHands
	SpellCode_PaladinHammerOfWrath
	SpellCode_PaladinHolyStrike
	SpellCode_PaladinSealOfRighteousnessProc
	SpellCode_PaladinSealOfFuryProc
	SpellCode_PaladinJudgementOfFury

	SpellCode_PaladinHolyLight
	SpellCode_PaladinFlashOfLight
	SpellCode_PaladinHolyShockHeal
	SpellCode_PaladinLightsVigil
	SpellCode_PaladinLightsVigilHeal
	SpellCode_PaladinOathOfLight
)

type SealJudgeCode uint8

const (
	SealJudgeCodeNone            SealJudgeCode = 0
	SealJudgeOfRighteousnessCode SealJudgeCode = 1 << iota
	SealJudgeOfCommandCode
	SealJudgeOfTheCrusaderCode
)

type Paladin struct {
	core.Character

	Talents *proto.PaladinTalents
	Options *proto.PaladinOptions

	primarySeal        *core.Spell // the seal configured in options, available via "Cast Primary Seal"
	primaryPaladinAura proto.PaladinAura
	currentPaladinAura *core.Aura

	currentSeal  *core.Aura
	allSealAuras [][]*core.Aura
	aurasSoR     []*core.Aura
	aurasSoC     []*core.Aura
	aurasSotC    []*core.Aura
	aurasSoW     []*core.Aura
	aurasSoF     []*core.Aura

	currentJudgement *core.Spell
	// The seal spell whose aura is up, for Sanctified Judgement's refund of its cost.
	currentSealSpell *core.Spell
	allJudgeSpells   [][]*core.Spell
	spellsJoR        []*core.Spell
	spellsJoC        []*core.Spell
	spellsJotC       []*core.Spell
	spellsJoW        []*core.Spell
	spellsJoF        []*core.Spell

	// Seal of Wisdom is registered only for a rotation that names it (sow.go).
	usesSealOfWisdom       bool
	judgementOfWisdomAuras core.AuraArray

	// Active abilities and shared cooldowns that are externally manipulated.
	exorcism       []*core.Spell
	judgement      *core.Spell
	holyShieldAura [4]*core.Aura
	holyShieldProc [4]*core.Spell
	// Each rank's block damage, and Shieldsworn's strike (456544), which deals the active rank's.
	holyShieldDamage        [4]float64
	shieldswornStrikeSpell  *core.Spell
	shieldswornStrikeDamage float64
	redoubtAura             *core.Aura
	holyWrath               []*core.Spell

	// highest rank seal spell if available
	sealOfRighteousness *core.Spell
	sealOfCommand       *core.Spell
	sealOfFury          *core.Spell

	// Seal of Fury's absorb (seal_of_fury.go) and Templar's Bulwark's (templars_bulwark.go).
	sealOfFuryShield      *core.Absorb
	templarsBulwarkShield *core.Absorb

	// Consecration's mark on the first four enemies in it, which takes its extra damage and
	// Consecrated Ground's bonus.
	consecrationMarks core.AuraArray

	// Unsealed Wrath's Echoes, see unsealed_wrath.go. Nil without the talent.
	echoOfCommand       *core.Aura
	echoOfRighteousness *core.Aura
	sealEchoes          map[*core.Aura]sealEcho
	// The effect each Echo applies, the rank of the seal that stored the last copy.
	echoApply map[*core.Aura]func(sim *core.Simulation, target *core.Unit)

	// Shield Specialization's mana on a block, for Shieldsworn's Holy Strike (talents.go). Nil
	// without the talent.
	shieldSpecializationMana func(sim *core.Simulation)

	// Flat Holy damage taken added to Judgement of the Crusader by the PvP gloves (items.go).
	judgementOfTheCrusaderBonus float64
	// Time taken off Forbearance by Justice Battleplate's 5-piece bonus.
	forbearanceReduction time.Duration

	// The heals by rank, nil where the paladin doesn't know the rank (healing.go).
	HolyLight    []*core.Spell
	FlashOfLight []*core.Spell

	// Illumination's mana on a heal's crit (holy_talents.go), a no-op without the talent, and the
	// base cost of the heals whose cost is their cast spell's (Holy Shock's heal).
	illuminate           func(sim *core.Simulation, baseCost float64)
	illuminationBaseCost map[*core.Spell]float64
	// What Infusion of Light takes off the next Holy Light while its buff is up.
	infusionReduction time.Duration
	// What Libram of Holy Alacrity takes off the next Holy Light while its buff is up.
	alacrityReduction time.Duration
	// Our Oath of Light on each player, nil without the talent.
	oathAuras core.AuraArray
	// Our Light's Vigil on each player, the rank each was cast at, and the rank's heal.
	vigilMarks core.AuraArray
	vigilRank  []int
	vigilHeals []*core.Spell
}

// Implemented by each Paladin spec.
type PaladinAgent interface {
	GetPaladin() *Paladin
}

func (paladin *Paladin) GetCharacter() *core.Character {
	return &paladin.Character
}

func (paladin *Paladin) GetPaladin() *Paladin {
	return paladin
}

func (paladin *Paladin) AddRaidBuffs(_ *proto.RaidBuffs) {
	// Buffs are handled explicitly through APLs now
}

func (paladin *Paladin) AddPartyBuffs(_ *proto.PartyBuffs) {
}

func (paladin *Paladin) Initialize() {
	paladin.registerRighteousFury()
	// Judgement and Seals
	paladin.registerJudgement()
	paladin.registerSwiftJudgement()
	paladin.registerUnsealedWrath()

	paladin.registerSealOfRighteousness()
	paladin.registerSealOfCommand()
	paladin.registerSealOfTheCrusader()
	paladin.registerSealOfWisdom()
	if paladin.Env.IsForever() {
		paladin.registerSealOfFury()
	}

	paladin.allJudgeSpells = append(paladin.allJudgeSpells, paladin.spellsJoR)
	paladin.allJudgeSpells = append(paladin.allJudgeSpells, paladin.spellsJoC)
	paladin.allJudgeSpells = append(paladin.allJudgeSpells, paladin.spellsJotC)
	paladin.allJudgeSpells = append(paladin.allJudgeSpells, paladin.spellsJoW)
	paladin.allJudgeSpells = append(paladin.allJudgeSpells, paladin.spellsJoF)

	paladin.allSealAuras = append(paladin.allSealAuras, paladin.aurasSoR)
	paladin.allSealAuras = append(paladin.allSealAuras, paladin.aurasSoC)
	paladin.allSealAuras = append(paladin.allSealAuras, paladin.aurasSotC)
	paladin.allSealAuras = append(paladin.allSealAuras, paladin.aurasSoW)
	paladin.allSealAuras = append(paladin.allSealAuras, paladin.aurasSoF)

	// Active abilities
	paladin.registerForbearance()
	paladin.registerConsecration()
	paladin.registerHealingSpells()
	paladin.applyHealingTalents()
	paladin.registerHolyShock()
	paladin.registerLightsVigil()
	paladin.registerExorcism()
	paladin.registerDivineFavor()
	paladin.registerHammerOfWrath()
	paladin.registerHolyWrath()
	paladin.registerHolyShield()
	paladin.registerTemplarsBulwark()
	paladin.registerDivineShieldAndProtection()
	paladin.registerBlessingOfSanctuary()
	paladin.registerLayOnHands()
	paladin.registerHolyStrike()
	paladin.registerRetributionAura()
	paladin.registerConcentrationAura()

	paladin.registerStopAttackMacros()

	paladin.ResetCurrentPaladinAura()
}

func (paladin *Paladin) Reset(_ *core.Simulation) {
	paladin.ResetCurrentPaladinAura()
	paladin.ResetPrimarySeal(paladin.Options.PrimarySeal)
}

// maybe need to add stat dependencies
func NewPaladin(character *core.Character, options *proto.Player, paladinOptions *proto.PaladinOptions) *Paladin {
	paladin := &Paladin{
		Character:            *character,
		Talents:              &proto.PaladinTalents{},
		Options:              paladinOptions,
		illuminate:           func(*core.Simulation, float64) {},
		illuminationBaseCost: map[*core.Spell]float64{},
	}
	paladin.FillTalents(paladin.Talents.ProtoReflect(), options.TalentsString, TalentTreeSizes)
	paladin.usesSealOfWisdom = core.RotationReferencesSpell(options.GetRotation(), SealOfWisdomSpellId[1:]...)

	paladin.primaryPaladinAura = paladin.Options.Aura

	paladin.PseudoStats.CanParry = true
	paladin.EnableManaBar()
	paladin.AddStatDependency(stats.Strength, stats.AttackPower, core.APPerStrength[character.Class])
	paladin.AddStatDependency(stats.Agility, stats.MeleeCrit, core.CritPerAgi(character.Class, character.Level)*core.CritRatingPerCritChance)
	paladin.AddStatDependency(stats.Agility, stats.Dodge, core.CritPerAgi(character.Class, character.Level)*core.CritRatingPerCritChance)
	paladin.AddStatDependency(stats.Intellect, stats.SpellCrit, core.CritPerInt(character.Class, character.Level)*core.SpellCritRatingPerCritChance)

	// Paladins get 1 block value per 20 str
	paladin.PseudoStats.BlockValuePerStrength = 0.05

	// Bonus Armor and Armor are treated identically for Paladins
	paladin.AddStatDependency(stats.BonusArmor, stats.Armor, 1)

	guardians.ConstructGuardians(&paladin.Character)

	return paladin
}

func (paladin *Paladin) has2hEquipped() bool {
	return paladin.MainHand().HandType == proto.HandType_HandTypeTwoHand
}

func (paladin *Paladin) ResetPrimarySeal(primarySeal proto.PaladinSeal) {
	paladin.currentSeal = nil
	paladin.primarySeal = paladin.getPrimarySealSpell(primarySeal)
}

func (paladin *Paladin) registerStopAttackMacros() {
	for _, spellsJoX := range paladin.allJudgeSpells {
		for _, v := range spellsJoX {
			if v != nil && paladin.Options.IsUsingJudgementStopAttack {
				v.Flags |= core.SpellFlagBatchStopAttackMacro
			}
		}
	}
}

// Sanctity Aura is gone under Forever (Retribution Aura is the paladin's own damage
// aura there, see retribution_aura.go), so the option only does something under Classic.
func (paladin *Paladin) ResetCurrentPaladinAura() {
	paladin.currentPaladinAura = nil
	if paladin.primaryPaladinAura == proto.PaladinAura_SanctityAura && !paladin.Env.IsForever() {
		paladin.currentPaladinAura = core.SanctityAuraAura(paladin.GetCharacter())
	}
}

func (paladin *Paladin) getPrimarySealSpell(primarySeal proto.PaladinSeal) *core.Spell {
	// Used in the Cast Primary Seal APLAction to get the max rank spell for the level.
	switch primarySeal {
	case proto.PaladinSeal_Command:
		return paladin.sealOfCommand
	case proto.PaladinSeal_Righteousness:
		return paladin.sealOfRighteousness
	case proto.PaladinSeal_Fury:
		if paladin.sealOfFury != nil {
			return paladin.sealOfFury
		}
		return paladin.sealOfRighteousness
	default:
		return paladin.sealOfRighteousness
	}
}

func (paladin *Paladin) applySeal(newSeal *core.Aura, judgement *core.Spell, sealSpell *core.Spell, sim *core.Simulation) {
	if paladin.currentSeal != nil {
		paladin.currentSeal.Deactivate(sim)
	}

	paladin.currentSeal = newSeal
	paladin.currentJudgement = judgement
	paladin.currentSealSpell = sealSpell
	paladin.currentSeal.Activate(sim)
}

func (paladin *Paladin) getLibramSealCostReduction() float64 {
	// if paladin.Ranged().ID == LibramOfBenediction {
	// 	return 10
	// }
	if paladin.Ranged().ID == LibramOfHope {
		return 20
	}
	return 0
}
