package main

import (
	"github.com/wowsims/classic/sim/core/proto"
)

func init() {
	specs["enh"] = &specSetup{
		uiDir: "ui/enhancement_shaman",
		// The shaman drops its own party's totems (withSpec), and the raid's second shaman, the one
		// whose Grace of Air every melee group gets, gives it Grace of Air too (the user's ruling 2026-10-16, "both totems": client 1.60.1.70425 lets Grace of Air stack with Windfury Totem and makes both raid-wide).
		raid: func(raidBuffs *proto.RaidBuffs, _ *proto.IndividualBuffs, _ *proto.Debuffs) {
			raidBuffs.GraceOfAirTotem = proto.TristateEffect_TristateEffectRegular
			// No Flametongue Totem from that second shaman. It and Windfury Totem replace each
			// other, the one placed last taking hold for the whole group (the user saw it on the
			// beta, 2026-11-08), and the group needs Windfury Totem.
		},
		consumes: func() *proto.Consumes {
			// The Level 60 preset's consumes (ui/enhancement_shaman/presets.ts). Under Forever the
			// shaman imbue is a class option, so the main hand holds Brilliant Wizard Oil beside it
			// (+7.3 over Wizard Oil; the Elemental Sharpening Stone is +4.5). The Goblin
			// Land Mine as the filler explosive since 2026-11-25: its cast reset the swing and lost
			// before (standards 11, 2026-10-23), and a throw now keeps the swing (EV-0088).
			return &proto.Consumes{
				AgilityElixir:     proto.AgilityElixir_ElixirOfCunning,
				AttackPowerBuff:   proto.AttackPowerBuff_JujuMight,
				DefaultPotion:     proto.Potions_MajorManaPotion,
				DefaultConjured:   proto.Conjured_ConjuredDemonicRune,
				DragonBreathChili: true,
				FillerExplosive:   proto.Explosive_ExplosiveGoblinLandMine,
				FirePowerBuff:     proto.FirePowerBuff_ElixirOfFirepower,
				Flask:             proto.Flask_FlaskOfSupremePower,
				Food:              proto.Food_FoodGrilledSquid,
				IntellectElixir:   proto.IntellectElixir_ElixirOfGreaterIntellect,
				MainHandImbue:     proto.WeaponImbue_BrilliantWizardOil,
				ManaRegenElixir:   proto.ManaRegenElixir_GreaterMagebloodElixir,
				NaturePowerBuff:   proto.NaturePowerBuff_ElixirOfNaturePower,
				SapperExplosive:   proto.SapperExplosive_SapperGoblinSapper,
				SpellPowerBuff:    proto.SpellPowerBuff_GreaterArcaneElixir,
				SpiritElixir:      proto.SpiritElixir_ElixirOfSages,
				StrengthBuff:      proto.StrengthBuff_JujuPower,
				ZanzaBuff:         proto.ZanzaBuff_ROIDS,
			}
		},
		// The Level 60 preset's professions.
		professions: [2]proto.Profession{proto.Profession_Engineering, proto.Profession_Leatherworking},
		lowLevel: func(string) (lowLevelSetup, error) {
			return lowLevelSetup{
				consumes: &proto.Consumes{MainHandImbue: proto.WeaponImbue_RockbiterWeapon},
				tankSelf: true,
			}, nil
		},
		withSpec: func(player *proto.Player) {
			player.Class = proto.Class_ClassShaman
			// The shaman drops its melee party's totems itself (standards 23: no totem duty, every
			// shaman puts its own down, like a warrior's Sunder): Strength of Earth, Windfury Totem
			// and Mana Spring, in the rotation's prepull actions. Since the 2026-11-10 hotfixes
			// Windfury Totem procs for the shaman too, next to its own Windfury Weapon.
			player.Spec = &proto.Player_EnhancementShaman{EnhancementShaman: &proto.EnhancementShaman{
				Options: &proto.EnhancementShaman_Options{
					SyncType:    proto.ShamanSyncType_Auto,
					ShamanImbue: proto.WeaponImbue_WindfuryWeapon,
				},
			}}
		},
	}
}
