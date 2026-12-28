package main

import "github.com/wowsims/classic/sim/core/proto"

// The three hunter specs share ui/hunter. Beast Mastery and Marksmanship shoot from range,
// Survival is the melee spec under Forever (Strider Kick, Mongoose Bite through Expose Prey,
// Lacerating Strikes, Predator's Edge) and stands at the boss.
//
// A weaving hunter stands where weaving does best (standards 33, user ruling 2026-11-02). Every
// ranged rotation walks to 12 yd 6 sec before the pull and shoots from there, just outside
// Forever's 11.67 yd deadzone, so the distance here is only where the hunter and its pet start.
// Searched 2026-11-02 from 12 to 35 yd (orchestration/caster_distance.md): Lone Wolf is
// bit-identical everywhere; Beast Mastery's pet, which starts at the hunter's side, is +3.0 to
// +4.3 at 120 + 180 + 300 sec from 12 yd against 25 on both seeds (12 to 18 tie); Marksmanship's
// +0.3 to +1.7 is inside 2 standard errors, so it stays at 25.
func init() {
	specs["hunter_bm"] = hunterSpec(12, false, hunterRangedRaid)
	specs["hunter_mm"] = hunterSpec(25, false, hunterRangedRaid)
	// Lone Wolf is Marksmanship with the pet dismissed (Lone Wolf's 20% needs no pet out).
	lw := hunterSpec(25, false, hunterRangedRaid)
	withCat := lw.withSpec
	lwConsumes := lw.consumes
	lw.consumes = func() *proto.Consumes {
		c := lwConsumes()
		c.MainHandImbue = proto.WeaponImbue_BrilliantManaOil
		return c
	}
	lw.withSpec = func(player *proto.Player) {
		withCat(player)
		player.GetHunter().Options.PetType = proto.Hunter_Options_PetNone
	}
	specs["hunter_lw"] = lw
	specs["hunter_sv"] = hunterSpec(5, true, hunterMeleeRaid)
}

// A ranged hunter's raid: no Hunter's Mark of the raid's (standards 23, user ruling 2026-10-25: every
// hunter keeps up its own, the rotation's markPrepull and mark line), Blessing of Wisdom next to Might (a mana user),
// and a shaman in its group for Grace of Air (Agility is two ranged attack power and crit) and
// Mana Spring. Trueshot Aura from the raid's Marksmanship hunter, as for every other class: client
// 1.60.1.70425 made it a raid aura (it was a party aura, so hunters went without it). The melee
// debuffs and Faerie Fire stay, the physical shots go through armor.
func hunterRangedRaid(raidBuffs *proto.RaidBuffs, buffs *proto.IndividualBuffs, debuffs *proto.Debuffs) {
	raidBuffs.GraceOfAirTotem = proto.TristateEffect_TristateEffectRegular
	raidBuffs.ManaSpringTotem = proto.TristateEffect_TristateEffectRegular
	debuffs.HuntersMark = proto.TristateEffect_TristateEffectMissing
}

// Survival melees, so it joins a melee group: Windfury Totem and Strength of Earth, plus Mana Spring,
// the raid's Trueshot Aura, and Grace of Air from the raid's second shaman (the user's ruling 2026-10-16, "both totems": client 1.60.1.70425 lets Grace of Air stack with Windfury Totem and makes both raid-wide).
// Like the ranged hunters it keeps up its own Hunter's Mark, with the raid's off.
func hunterMeleeRaid(raidBuffs *proto.RaidBuffs, buffs *proto.IndividualBuffs, debuffs *proto.Debuffs) {
	raidBuffs.TotemWeaponBuff = proto.TotemWeaponBuff_TotemWeaponBuffWindfury
	raidBuffs.GraceOfAirTotem = proto.TristateEffect_TristateEffectRegular
	raidBuffs.StrengthOfEarthTotem = proto.TristateEffect_TristateEffectRegular
	raidBuffs.ManaSpringTotem = proto.TristateEffect_TristateEffectRegular
	debuffs.HuntersMark = proto.TristateEffect_TristateEffectMissing
}

func hunterSpec(distance float64, melee bool, raid func(*proto.RaidBuffs, *proto.IndividualBuffs, *proto.Debuffs)) *specSetup {
	return &specSetup{
		uiDir: "ui/hunter",
		raid:  raid,
		consumes: func() *proto.Consumes {
			return hunterConsumes(melee)
		},
		professions: [2]proto.Profession{proto.Profession_Engineering, proto.Profession_Alchemy},
		withSpec: func(player *proto.Player) {
			player.Class = proto.Class_ClassHunter
			player.DistanceFromTarget = distance
			player.Spec = &proto.Player_Hunter{Hunter: &proto.Hunter{
				Options: &proto.Hunter_Options{
					Ammo:           proto.Hunter_Options_SwiftfeatherArrow,
					QuiverBonus:    proto.Hunter_Options_Speed15,
					PetType:        proto.Hunter_Options_Cat,
					PetAttackSpeed: proto.Hunter_Options_One,
					PetUptime:      1,
					CobraReflexes:  true,
				},
			}}
		},
	}
}

// The level 60 consumes. On 2026-10-12 we tried every consumable the sim applies in each slot,
// one at a time, on the Beast Mastery, Lone Wolf and Survival builds at 180 sec, and again with
// Forever's consumables after the shared consumables merge. All keep Elixir of the Mongoose (their
// one +2% crit elixir; +27 over none), Ground Scorpok Assay (+14), Juju Might (+8) and an
// explosive (Survival the Goblin Sapper, +4.7, and since 2026-11-25 the Goblin Land Mine; the ranged
// specs Dense Dynamite, see below),
// and take Juju Power (since 2026-12-07, fairness-20261207-4: under the one-elixir-per-stat rule
// Elixir of Ferocity's Agility adds nothing beside the Mongoose; Juju Power is +3.3 Survival, +0.5
// Beast Mastery and level on Marksmanship and Lone Wolf, paired 10k), Flank au Poivre (20 Agility: +4 to +6 over Grilled Squid; Mightfish Steak +0.2 to
// +1.6) and Elixir of Greater Intellect (+4 to +5 over Elixir of Wisdom). The ranged specs need
// Major Mana Potion and Demonic Rune (+28): Major Frenzy Potion is +5 at 120 and 180 sec for Beast
// Mastery but 19 behind at 300 sec once the mana runs out, and behind for Lone Wolf at every
// length. They take Greater Mageblood Elixir (ahead of Mageblood Potion)
// and Flask of Distilled Wisdom (+1.1). Survival never runs low on mana, takes Major Frenzy
// Potion (+5.9), Dragonbreath Chili (+3.2) and an Elemental Sharpening Stone on each weapon (+19.8
// to +20.9 over two Dense stones; the sim keeps Windfury Totem in its own slot). On the two-hander
// Beast Mastery takes the Elemental stone (+6.1 to +7.2) and Marksmanship too (+2.9 to +3.4); Lone
// Wolf takes Brilliant Mana Oil (+1.8, the stone +1.1).
// Fire-toasted Bun (+9 for Survival) is left out: Forever's is a seasonal item that expires 14
// days after looting (item 23327). No pet consumables: Forever pets take no player buffs, and
// Juju and the scrolls are player-cast buffs on the pet (orchestrator ruling; they were +17 for
// Beast Mastery).
func hunterConsumes(melee bool) *proto.Consumes {
	consumes := &proto.Consumes{
		AgilityElixir:   proto.AgilityElixir_ElixirOfTheMongoose,
		AttackPowerBuff: proto.AttackPowerBuff_JujuMight,
		Food:            proto.Food_FoodFlankAuPoivre,
		IntellectElixir: proto.IntellectElixir_ElixirOfGreaterIntellect,
		StrengthBuff:    proto.StrengthBuff_JujuPower,
		ZanzaBuff:       proto.ZanzaBuff_GroundScorpokAssay,
	}
	if melee {
		// The natural flasks (standards 11, ui/hunter/presets.ts): Precision for Survival, Aggression
		// for the ranged specs.
		consumes.Flask = proto.Flask_FlaskOfNaturalPrecision
		consumes.DefaultPotion = proto.Potions_MajorFrenzyPotion
		consumes.DragonBreathChili = true
		consumes.SapperExplosive = proto.SapperExplosive_SapperGoblinSapper
		// The Goblin Land Mine since 2026-11-25: its cast reset the swing and lost before (standards
		// 11, 2026-10-23), and a throw now keeps the swing (EV-0088).
		consumes.FillerExplosive = proto.Explosive_ExplosiveGoblinLandMine
		consumes.MainHandImbue = proto.WeaponImbue_ElementalSharpeningStone
		consumes.OffHandImbue = proto.WeaponImbue_ElementalSharpeningStone
	} else {
		// The stone's 2% melee crit counts for the pet and the weaves. Lone Wolf has no pet and takes
		// Brilliant Mana Oil instead (below).
		consumes.MainHandImbue = proto.WeaponImbue_ElementalSharpeningStone
		consumes.DefaultPotion = proto.Potions_MajorManaPotion
		consumes.DefaultConjured = proto.Conjured_ConjuredDemonicRune
		consumes.ManaRegenElixir = proto.ManaRegenElixir_GreaterMagebloodElixir
		consumes.Flask = proto.Flask_FlaskOfNaturalAggression
		// The ranged specs' filler explosive (Survival's is the Land Mine, above). Since 2026-11-01 the Goblin Land
		// Mine and the Goblin Sapper Charge only reach 10 yd, and the ranged specs stand at 12 yd
		// (Beast Mastery) or 25 yd (Marksmanship, Lone Wolf), so they throw Dense Dynamite: since
		// 2026-11-25 the EZ-Thro Dark Bomb, a stun, does nothing to a raid boss (EV-0088), and Dense
		// Dynamite is +7.9 to +11.9 over it and +2.6 to +8.4 over none at 180 sec (ui/hunter/presets.ts).
		// Laying the Land Mine in a weave loses 1.0
		// to 1.7 (its 1 sec cast costs Auto Shots). They take no Sapper (consumables-20261101-1): it
		// goes off only when a melee weave has the hunter within its 10 yd at its cooldown (in about
		// a third of Beast Mastery's fights), worth 0.4 Beast Mastery, 0.1 Marksmanship and 0.0 Lone
		// Wolf at 180 sec (0.7 to 0.9 at 120 sec, 20000 iterations, seed 1). Since 2026-12-07 they take
		// it (standards 11, the fair-comparison ruling: no cost limit, explosives when they gain): +0.8
		// Beast Mastery, 0.0 Marksmanship and Lone Wolf on the report requests (paired 10k,
		// fairness-20261125-2), so it never loses.
		consumes.FillerExplosive = proto.Explosive_ExplosiveDenseDynamite
		consumes.SapperExplosive = proto.SapperExplosive_SapperGoblinSapper
	}
	return consumes
}
