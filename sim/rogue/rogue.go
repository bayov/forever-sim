package rogue

import (
	"time"

	"github.com/wowsims/classic/sim/common/guardians"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

const (
	SpellFlagBuilder      = core.SpellFlagAgentReserved1
	SpellFlagColdBlooded  = core.SpellFlagAgentReserved2
	SpellFlagDeadlyBrewed = core.SpellFlagAgentReserved3
	SpellFlagCarnage      = core.SpellFlagAgentReserved4 // for Carnage
	SpellFlagRoguePoison  = core.SpellFlagAgentReserved5 // RogueT1
)

const (
	SpellCode_RogueNone int32 = iota

	SpellCode_RogueAmbush
	SpellCode_RogueAdrenalineRush
	SpellCode_RogueBackstab
	SpellCode_RogueBladeFlurry
	SpellCode_RogueEviscerate
	SpellCode_RogueExposeArmor
	SpellCode_RogueGarrote
	SpellCode_RogueGhostlyStrike
	SpellCode_RogueHemorrhage
	SpellCode_RogueMutilate
	SpellCode_RogueRupture
	SpellCode_RogueSinisterStrike
	SpellCode_RogueSliceandDice
	SpellCode_RogueVanish
	SpellCode_RogueVenom
	SpellCode_RogueShank
	SpellCode_RogueDeathMark
)

var TalentTreeSizes = [3]int{17, 19, 18}

type Rogue struct {
	core.Character

	Talents *proto.RogueTalents
	Options *proto.RogueOptions

	sliceAndDiceDurations [6]time.Duration

	AdrenalineRush *core.Spell
	Backstab       *core.Spell
	BladeFlurry    *core.Spell
	Feint          *core.Spell
	Riposte        *core.Spell
	Garrote        *core.Spell
	Ambush         *core.Spell
	Hemorrhage     *core.Spell
	GhostlyStrike  *core.Spell
	Mutilate       *core.Spell
	mutilateOH     *core.Spell
	SinisterStrike *core.Spell
	Shank          *core.Spell
	Shadowstep     *core.Spell
	Preparation    *core.Spell
	Premeditation  *core.Spell
	ColdBlood      *core.Spell
	Vanish         *core.Spell

	Eviscerate   *core.Spell
	ExposeArmor  *core.Spell
	Rupture      *core.Spell
	DeathMark    *core.Spell
	SliceAndDice *core.Spell
	Finishers    []*core.Spell

	Evasion *core.Spell

	DeadlyPoison     *core.Spell
	deadlyPoisonTick *core.Spell
	InstantPoison    *core.Spell
	WoundPoison      *core.Spell

	additivePoisonBonusChance float64
	venomPoisonChance         float64 // Venom: Instant, Deadly and Wound Poison (venom.go)

	AdrenalineRushAura      *core.Aura
	BladeFlurryAura         *core.Aura
	ExposeArmorAuras        core.AuraArray
	EvasionAura             *core.Aura
	HemorrhageAuras         core.AuraArray
	DeathMarkAuras          core.AuraArray
	SliceAndDiceAura        *core.Aura
	StealthAura             *core.Aura
	VanishAura              *core.Aura
	VenomAura               *core.Aura
	PoisedAura              *core.Aura
	BootKnifeAura           *core.Aura
	GhostlyStrikeOpenerAura *core.Aura

	woundPoisonDebuffAuras core.AuraArray
}

func (rogue *Rogue) GetCharacter() *core.Character {
	return &rogue.Character
}

func (rogue *Rogue) GetRogue() *Rogue {
	return rogue
}

func (rogue *Rogue) AddRaidBuffs(_ *proto.RaidBuffs)   {}
func (rogue *Rogue) AddPartyBuffs(_ *proto.PartyBuffs) {}

func (rogue *Rogue) finisherFlags() core.SpellFlag {
	return core.SpellFlagMeleeMetrics | core.SpellFlagAPL
}

// The share of a finisher's Energy a miss gives back. Every Forever rank of Eviscerate, Rupture,
// Expose Armor, Kidney Shot, Slice and Dice and Venom carries ATTR_EX_1_DISCOUNT_POWER_ON_MISS
// (0x8000000, client 1.60.1.70338), which refunds 80% as for the builders. The combo points stay.
func (rogue *Rogue) finisherMissRefund() float64 {
	return core.TernaryFloat64(rogue.Env.IsForever(), 0.8, 0)
}

func (rogue *Rogue) builderFlags() core.SpellFlag {
	return SpellFlagBuilder | SpellFlagColdBlooded | core.SpellFlagMeleeMetrics | core.SpellFlagAPL
}

func (rogue *Rogue) Initialize() {
	rogue.registerBackstabSpell()
	rogue.registerEviscerate()
	rogue.registerExposeArmorSpell()
	rogue.registerFeintSpell()
	rogue.registerGarrote()
	rogue.registerHemorrhageSpell()
	rogue.registerMutilateSpell()
	rogue.registerRupture()
	rogue.registerSinisterStrikeSpell()
	rogue.registerSliceAndDice()
	rogue.registerThistleTeaCD()

	// Eureka! buffs the next 3 abilities. Eviscerate and the two builders after it get the
	// most out of the damage bonus, so we hold it like Cold Blood. 8 seconds of Slice and
	// Dice covers those three casts.
	rogue.NextAbilityBuffCondition = func(sim *core.Simulation, _ *core.Character) bool {
		return rogue.ReadyForEviscerate(sim, time.Second*8)
	}
	rogue.registerAmbushSpell()
	rogue.registerVenom()
	rogue.registerShank()
	rogue.registerPoised()

	// Poisons
	rogue.registerInstantPoisonSpell()
	rogue.registerDeadlyPoisonSpell()
	rogue.registerWoundPoisonSpell()

	// Stealth
	rogue.registerStealthAura()
	rogue.registerVanishSpell()
}

func (rogue *Rogue) ApplyEnergyTickMultiplier(sim *core.Simulation, multiplier float64) {
	rogue.AddEnergyRegenMultiplier(sim, multiplier)
}

func (rogue *Rogue) Reset(_ *core.Simulation) {
	for _, mcd := range rogue.GetMajorCooldowns() {
		mcd.Disable()
	}
}

func NewRogue(character *core.Character, options *proto.Player, rogueOptions *proto.RogueOptions) *Rogue {
	rogue := &Rogue{
		Character: *character,
		Talents:   &proto.RogueTalents{},
		Options:   rogueOptions,
	}
	rogue.FillTalents(rogue.Talents.ProtoReflect(), options.TalentsString, TalentTreeSizes)

	// Passive rogue threat reduction: https://wotlk.wowhead.com/spell=21184/rogue-passive-dnd
	rogue.PseudoStats.ThreatMultiplier *= 0.71
	// TODO: Be able to Parry based on results
	rogue.PseudoStats.CanParry = true
	maxEnergy := 100.0 + 5*float64(rogue.Talents.Vigor)
	rogue.EnableEnergyBar(maxEnergy)

	rogue.EnableAutoAttacks(rogue, core.AutoAttackOptions{
		MainHand:       rogue.WeaponFromMainHand(),
		OffHand:        rogue.WeaponFromOffHand(),
		Ranged:         rogue.WeaponFromRanged(),
		AutoSwingMelee: true,
	})
	rogue.applyPoisons()

	rogue.AddStatDependency(stats.Strength, stats.AttackPower, core.APPerStrength[character.Class])
	rogue.AddStatDependency(stats.Agility, stats.AttackPower, 1)
	rogue.AddStatDependency(stats.Agility, stats.RangedAttackPower, 1)
	rogue.AddStatDependency(stats.Agility, stats.MeleeCrit, core.CritPerAgi(character.Class, character.Level)*core.CritRatingPerCritChance)
	rogue.AddStatDependency(stats.Agility, stats.Dodge, core.DodgePerAgi(character.Class, character.Level)*core.DodgeRatingPerDodgeChance)
	rogue.AddStatDependency(stats.BonusArmor, stats.Armor, 1)

	guardians.ConstructGuardians(&rogue.Character)

	return rogue
}

// Deactivate Stealth if it is active. This must be added to all abilities that cause Stealth to fade.
// A Night Elf's Shadowmeld goes with it, and restarts melee itself.
func (rogue *Rogue) BreakStealth(sim *core.Simulation) {
	if rogue.StealthAura.IsActive() {
		rogue.StealthAura.Deactivate(sim)
		rogue.AutoAttacks.EnableAutoSwing(sim)
	}
	rogue.BreakShadowmeld(sim)
}

// Does the rogue have a dagger equipped in the specified hand (main or offhand)?
func (rogue *Rogue) HasDagger(hand core.Hand) bool {
	if hand == core.MainHand {
		return rogue.MainHand().WeaponType == proto.WeaponType_WeaponTypeDagger
	}
	return rogue.OffHand().WeaponType == proto.WeaponType_WeaponTypeDagger
}

// Check if the rogue is considered in "stealth" for the purpose of casting abilities. Ambush,
// Garrote and Cheap Shot need the Stealth form (client 71309: ShapeshiftMask 0x20000000, applied
// by Stealth's aura 36, without Attributes_2 0x80000). A Night Elf's Shadowmeld (20580) applies
// only auras 16 and 103, not the form, so it doesn't count.
func (rogue *Rogue) IsStealthed() bool {
	return rogue.StealthAura.IsActive()
}

// Ambush and Garrote can be used without Stealth for 7 sec after a Ghostly Strike (ghostly_strike.go).
func (rogue *Rogue) canOpenWithoutStealth() bool {
	return rogue.GhostlyStrikeOpenerAura != nil && rogue.GhostlyStrikeOpenerAura.IsActive()
}

// Agent is a generic way to access underlying rogue on any of the agents.
type RogueAgent interface {
	GetRogue() *Rogue
}

func (rogue *Rogue) getImbueProcMask(imbue proto.WeaponImbue) core.ProcMask {
	mainHand, offHand := rogue.Poisons()
	var mask core.ProcMask
	if rogue.HasMHWeapon() && mainHand == imbue {
		mask |= core.ProcMaskMeleeMH
	}
	if rogue.HasOHWeapon() && offHand == imbue {
		mask |= core.ProcMaskMeleeOH
	}
	return mask
}

// Poisons returns the poison on each hand. Forever's poisons are class imbues that sit beside a
// sharpening stone, so they come from RogueOptions, with the Consumes imbue slots left for the
// stone. Settings from before that keep their poisons in Consumes, which is read when a hand's
// option is unset.
func (rogue *Rogue) Poisons() (mainHand, offHand proto.WeaponImbue) {
	mainHand, offHand = rogue.Consumes.MainHandImbue, rogue.Consumes.OffHandImbue
	if rogue.Options != nil {
		if rogue.Options.MainHandPoison != proto.WeaponImbue_WeaponImbueUnknown {
			mainHand = rogue.Options.MainHandPoison
		}
		if rogue.Options.OffHandPoison != proto.WeaponImbue_WeaponImbueUnknown {
			offHand = rogue.Options.OffHandPoison
		}
	}
	return mainHand, offHand
}
