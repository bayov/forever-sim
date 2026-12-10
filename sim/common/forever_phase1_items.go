package common

import (
	"fmt"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// Phase 1 raid items (Hyjal Summit, Barrow Deeps, Onyxia's Lair, opened 2026-12-09) whose equip
// effects the sim can model. The values are from Wowhead's Forever tooltips (dataEnv 16,
// 2026-12-10), since the client data we have doesn't carry these items' spells yet.
//
// Most of them only count against one creature type. The generic boss has no type, so they add
// nothing to a list's main rank, but the BiS lists rank each of them a second time with its
// condition met (core.RegisterItemConditions), like "vs Elementals" for Gemcutter's Grips.
const (
	TheTangleclaw              = 278668
	TunicOfTheRestless         = 278449
	VestOfUnshackledBeasts     = 278541
	BlightbarkHauberk          = 278251
	Legionstriders             = 278266
	FootwrapsOfTheFallenWatch  = 278254
	GodhunterGrips             = 278390
	MoonGuardWarhelm           = 278524
	KaldoreiResistanceLeggings = 278511
	DreadmireHatchet           = 278227
	BandalarsGrasp             = 278209
	OldGloomlurkerEye          = 278419
	SkyShornBracers            = 278473
	BandsOfTheAbyss            = 278435
	WildfangChainmail          = 278544
	PulsewalkerBoots           = 278919
	BandOfTheBoundWyrm         = 278395
	VaeloriansClutches         = 278264
	GemcuttersGrips            = 278918
	PrestorsStride             = 278553
	GharalisNightmare          = 278504
	DeepscarKnucklebreaker     = 278555
	Beastbreaker               = 278222
	WildGodsFavor              = 278487
	WyrraendorTheRotcleaver    = 278217
)

// registerIfKnown runs register only when the item database has the item. A Phase 1 item whose
// stats Forever still hides isn't in it yet, and core.NewItemEffect panics on an unknown ID.
func registerIfKnown(itemID int32, register func()) {
	if core.WITH_DB {
		if _, ok := core.ItemsByID[itemID]; !ok {
			return
		}
	}
	register()
}

func init() {
	beast := []proto.MobType{proto.MobType_MobTypeBeast}
	demon := []proto.MobType{proto.MobType_MobTypeDemon}
	dragonkin := []proto.MobType{proto.MobType_MobTypeDragonkin}
	elemental := []proto.MobType{proto.MobType_MobTypeElemental}
	humanoid := []proto.MobType{proto.MobType_MobTypeHumanoid}
	undead := []proto.MobType{proto.MobType_MobTypeUndead}

	// "Equip: +N Attack Power against <type>."
	for _, e := range []struct {
		id    int32
		types []proto.MobType
		ap    float64
	}{
		{TunicOfTheRestless, undead, 21},
		{Legionstriders, demon, 18},
		{GodhunterGrips, beast, 15},
		{MoonGuardWarhelm, demon, 21},
		{KaldoreiResistanceLeggings, demon, 30},
		{DreadmireHatchet, elemental, 21},
		{SkyShornBracers, dragonkin, 15},
		{BandsOfTheAbyss, undead, 24},
		{WildfangChainmail, beast, 21},
		{PulsewalkerBoots, elemental, 18},
		{VaeloriansClutches, demon, 33},
		{GemcuttersGrips, elemental, 18},
		{PrestorsStride, humanoid, 30},
		{DeepscarKnucklebreaker, humanoid, 15},
		{Beastbreaker, beast, 15},
		{WildGodsFavor, beast, 81},
	} {
		registerIfKnown(e.id, func() { core.NewMobTypeAttackPowerEffect(e.id, e.types, e.ap) })
	}

	// "Equip: Increases damage done to <type> by magical spells and effects by up to N."
	for _, e := range []struct {
		id    int32
		types []proto.MobType
		sp    float64
	}{
		{TheTangleclaw, beast, 14},
		{VestOfUnshackledBeasts, humanoid, 11},
		{BlightbarkHauberk, elemental, 16},
		{FootwrapsOfTheFallenWatch, undead, 19},
		{BandalarsGrasp, demon, 18},
		{OldGloomlurkerEye, elemental, 35},
		{BandOfTheBoundWyrm, demon, 12},
	} {
		registerIfKnown(e.id, func() { core.NewMobTypeSpellPowerEffect(e.id, e.types, e.sp) })
	}

	// Gharalis' Nightmare: +42 Attack Power and up to 23 spell damage against Undead. One item can
	// hold one effect, so both go in one aura here.
	registerIfKnown(GharalisNightmare, func() {
		core.RegisterItemConditions(GharalisNightmare, core.MobTypeCondition(proto.MobType_MobTypeUndead))
		core.NewItemEffect(GharalisNightmare, func(agent core.Agent) {
			character := agent.GetCharacter()
			addMobTypeAttackPower(character, GharalisNightmare, undead, 42)
			addMobTypeSpellPower(character, GharalisNightmare, undead, 23)
		})
	})

	// Wyr'raendor, the Rotcleaver: +30 Attack Power against Elementals, and a chance on hit
	// (spell 1306622) to deal 105 to 147 Nature damage to the target and its nearest ally, three
	// times as much to Plants and Undead. Neither the client data we have nor wowsims/forever gives
	// its rate, so it is the 1 PPM of a usual Classic weapon proc (Need to Verify). A boss fight
	// has no nearest ally, so we deal the damage to the target only.
	registerIfKnown(WyrraendorTheRotcleaver, func() {
		core.RegisterItemConditions(WyrraendorTheRotcleaver, core.MobTypeCondition(proto.MobType_MobTypeElemental),
			core.MobTypeCondition(proto.MobType_MobTypeUndead), core.ConditionVsPlants)
		plantOrUndead := isMobFamily(proto.MobFamily_MobFamilyPlant)
		newForeverWeaponProc(WyrraendorTheRotcleaver, "Wyr'raendor, the Rotcleaver", foreverProc{PPM: 1, SpellID: 1306622,
			School: core.SpellSchoolNature, DefenseType: core.DefenseTypeMagic, DmgMin: 105, DmgRange: 42,
			VsMultiplier: 3, Vs: func(target *core.Unit) bool {
				return target.MobType == proto.MobType_MobTypeUndead || plantOrUndead(target)
			},
			OnEquip: func(character *core.Character) {
				addMobTypeAttackPower(character, WyrraendorTheRotcleaver, elemental, 30)
			}})
	})
}

// addMobTypeAttackPower gives the character bonus attack power against targets of the types, for
// an item that holds that and another effect (core.NewMobTypeAttackPowerEffect is the item's only
// effect).
func addMobTypeAttackPower(character *core.Character, itemID int32, mobTypes []proto.MobType, bonus float64) {
	targets := mobTypeTargets(character, mobTypes)
	core.MakePermanent(character.GetOrRegisterAura(core.Aura{
		Label: fmt.Sprintf("Mob type Attack Power Bonus - %s (%d)", mobTypes, itemID),
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			for _, target := range targets {
				for _, at := range character.AttackTables[target.UnitIndex] {
					at.BonusAttackPowerTaken += bonus
				}
			}
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			for _, target := range targets {
				for _, at := range character.AttackTables[target.UnitIndex] {
					at.BonusAttackPowerTaken -= bonus
				}
			}
		},
	}))
}

// addMobTypeSpellPower is addMobTypeAttackPower for spell damage.
func addMobTypeSpellPower(character *core.Character, itemID int32, mobTypes []proto.MobType, bonus float64) {
	targets := mobTypeTargets(character, mobTypes)
	core.MakePermanent(character.GetOrRegisterAura(core.Aura{
		Label: fmt.Sprintf("Mob type Spell Power Bonus - %s (%d)", mobTypes, itemID),
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			for _, target := range targets {
				for _, at := range character.AttackTables[target.UnitIndex] {
					at.BonusSpellDamageTaken += bonus
				}
			}
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			for _, target := range targets {
				for _, at := range character.AttackTables[target.UnitIndex] {
					at.BonusSpellDamageTaken -= bonus
				}
			}
		},
	}))
}

func mobTypeTargets(character *core.Character, mobTypes []proto.MobType) []*core.Unit {
	return core.FilterSlice(character.Env.Encounter.TargetUnits, func(unit *core.Unit) bool {
		for _, mobType := range mobTypes {
			if unit.MobType == mobType {
				return true
			}
		}
		return false
	})
}
