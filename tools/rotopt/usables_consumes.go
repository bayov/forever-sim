package main

import (
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// The consumables the usables file measures: the ones a fight presses for damage or a stat, and the
// ones we put up before it that proc all fight (passive), which have no use in the file. Mana
// potions, runes and gems aren't here, since what they add is mana, which is only worth damage on
// a fight that runs dry. That needs another method (docs/usables.md).
type usableConsume struct {
	id   int32
	name string
	// action is the use's action ID, when it isn't the item's.
	action core.ActionID
	group  string
	on     func(*proto.Consumes)
	// again says the sim presses it again as soon as its effect ends, not when its cooldown does.
	again bool
	// stuns: enemies that can't be stunned (raid bosses) are immune to all of it.
	stuns bool
	// passive: it's up from the start and procs all fight, so what it adds is the item's passive.
	passive bool
	note    string
}

func (c usableConsume) actionID() core.ActionID {
	if c.passive {
		return core.ActionID{}
	}
	if c.action != (core.ActionID{}) {
		return c.action
	}
	return core.ActionID{ItemID: c.id}
}

const (
	groupBurst     = "burst"
	groupDefensive = "defensive"
	groupExplosive = "explosive"
	groupPotion    = "potion"
	groupSpeed     = "attack speed"
	stunnableLabel = "vs enemies that can be stunned"
)

func filler(e proto.Explosive) func(*proto.Consumes) {
	return func(c *proto.Consumes) { c.FillerExplosive = e }
}

func drink(p proto.Potions) func(*proto.Consumes) {
	return func(c *proto.Consumes) { c.DefaultPotion = p }
}

func misc(set func(*proto.MiscConsumes)) func(*proto.Consumes) {
	return func(c *proto.Consumes) {
		if c.MiscConsumes == nil {
			c.MiscConsumes = &proto.MiscConsumes{}
		}
		set(c.MiscConsumes)
	}
}

// Stat potions are the two best of each kind: the lower ones give the same stat for less.
var usablesConsumables = []usableConsume{
	{id: 10646, name: "Goblin Sapper Charge", group: groupExplosive, on: func(c *proto.Consumes) { c.SapperExplosive = proto.SapperExplosive_SapperGoblinSapper }},
	{id: 4395, name: "Goblin Land Mine", group: groupExplosive, on: filler(proto.Explosive_ExplosiveGoblinLandMine)},
	{id: 18641, name: "Dense Dynamite", group: groupExplosive, on: filler(proto.Explosive_ExplosiveDenseDynamite)},
	{id: 10507, name: "Solid Dynamite", group: groupExplosive, on: filler(proto.Explosive_ExplosiveSolidDynamite)},
	{id: 15993, name: "Thorium Grenade", group: groupExplosive, stuns: true, on: filler(proto.Explosive_ExplosiveThoriumGrenade)},
	{id: 260817, name: "EZ-Thro Dark Bomb", group: groupExplosive, stuns: true, on: filler(proto.Explosive_ExplosiveEZThroDarkBomb)},
	{id: 260816, name: "EZ-Thro Thorium Grenade", group: groupExplosive, stuns: true, on: filler(proto.Explosive_ExplosiveEZThroThoriumGrenade)},
	{id: 284868, name: "Holy Hand Grenade of Alterac", group: groupExplosive, on: filler(proto.Explosive_ExplosiveHolyHandGrenade)},
	{id: 260814, name: "SAF-T Clever Dynamite", group: groupExplosive, on: filler(proto.Explosive_ExplosiveSAFTCleverDynamite)},
	{id: 8956, name: "Oil of Immolation", again: true, note: "press right after a main-hand swing",
		on: misc(func(m *proto.MiscConsumes) { m.OilOfImmolation = true })},
	{id: 12450, name: "Juju Flurry", action: core.ActionID{SpellID: 16322}, group: groupSpeed,
		on: misc(func(m *proto.MiscConsumes) { m.JujuFlurry = true })},
	{id: 250942, name: "Superior Frenzy Potion", group: groupPotion, on: drink(proto.Potions_SuperiorFrenzyPotion)},
	{id: 250943, name: "Major Frenzy Potion", group: groupPotion, on: drink(proto.Potions_MajorFrenzyPotion)},
	{id: 250936, name: "Superior Spellblasting Potion", group: groupPotion, on: drink(proto.Potions_SuperiorSpellblastingPotion)},
	{id: 250937, name: "Major Spellblasting Potion", group: groupPotion, on: drink(proto.Potions_MajorSpellblastingPotion)},
	{id: 250953, name: "Dragonfire Potion", group: groupPotion, on: drink(proto.Potions_DragonfirePotion)},
	{id: 250951, name: "Caustic Smog Potion", group: groupPotion, on: drink(proto.Potions_CausticSmogPotion)},
	{id: 12217, name: "Dragonbreath Chili", passive: true, on: func(c *proto.Consumes) { c.DragonBreathChili = true }},
	{id: 3824, name: "Shadow Oil", passive: true, note: "in the main hand, against no weapon buff there",
		on: func(c *proto.Consumes) { c.MainHandImbue = proto.WeaponImbue_ShadowOil }},
}

// clearGroup takes off what the request already uses of the consumable's kind, so it's measured
// against an empty slot.
func (c usableConsume) clearGroup(consumes *proto.Consumes) {
	switch c.group {
	case groupExplosive:
		consumes.SapperExplosive, consumes.FillerExplosive = proto.SapperExplosive_SapperUnknown, proto.Explosive_ExplosiveUnknown
	case groupPotion:
		consumes.DefaultPotion = proto.Potions_UnknownPotion
	}
	switch c.id {
	case 12217:
		consumes.DragonBreathChili = false
	case 3824:
		consumes.MainHandImbue = proto.WeaponImbue_WeaponImbueUnknown
	}
	if m := consumes.MiscConsumes; m != nil {
		switch c.id {
		case 8956:
			m.OilOfImmolation = false
		case 12450:
			m.JujuFlurry = false
		}
	}
}
