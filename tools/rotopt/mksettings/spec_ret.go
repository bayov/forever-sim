package main

import (
	"fmt"

	"github.com/wowsims/classic/sim/core/proto"
)

func init() {
	specs["ret"] = retSpec()
}

// retSpec is the Retribution setup. The deep Holy Shock builds had a spec of their own (ret_shock)
// for the Major Mana Potion until the October 30 hotfix made it the same as this one; they were
// dropped by the user's ruling (2026-11-02), and the spec with them.
func retSpec() *specSetup {
	return &specSetup{
		uiDir: "ui/retribution_paladin",
		// The paladin is in a melee group with a shaman. Enhancing Totems is not in Forever's tree,
		// so the totems are the regular ones: Windfury Totem, Mana Spring Totem, and Grace of Air
		// from the raid's second shaman (the user's ruling 2026-10-16, "both totems": client 1.60.1.70425 lets Grace of Air stack with Windfury Totem and makes both raid-wide).
		raid: func(raidBuffs *proto.RaidBuffs, _ *proto.IndividualBuffs, _ *proto.Debuffs) {
			raidBuffs.StrengthOfEarthTotem = proto.TristateEffect_TristateEffectRegular
			raidBuffs.TotemWeaponBuff = proto.TotemWeaponBuff_TotemWeaponBuffWindfury
			raidBuffs.ManaSpringTotem = proto.TristateEffect_TristateEffectRegular
			raidBuffs.GraceOfAirTotem = proto.TristateEffect_TristateEffectRegular
		},
		// The consumes the level 60 search kept, each tried slot by slot on the synthetic Phase 1
		// set at 180 and 300 sec (see the Level 60 consumes in ui/retribution_paladin/presets.ts).
		// No filler explosive (standards 11): every one loses on every Ret build.
		consumes: func() *proto.Consumes {
			consumes := &proto.Consumes{
				AgilityElixir:     proto.AgilityElixir_ElixirOfCunning,
				AttackPowerBuff:   proto.AttackPowerBuff_JujuMight,
				DefaultPotion:     proto.Potions_DragonfirePotion,
				DefaultConjured:   proto.Conjured_ConjuredDemonicRune,
				DragonBreathChili: true,
				FirePowerBuff:     proto.FirePowerBuff_ElixirOfGreaterFirepower,
				Flask:             proto.Flask_FlaskOfSupremePower,
				// The Shock and vs Undead requests keep Lobster Stew (they lose 1.2 and 1.8 to the Dumpling),
				// so set it by hand after making them.
				Food:            proto.Food_FoodSmokedDesertDumpling,
				IntellectElixir: proto.IntellectElixir_ElixirOfTheOwl,
				MainHandImbue:   proto.WeaponImbue_ElementalSharpeningStone,
				ManaRegenElixir: proto.ManaRegenElixir_GreaterMagebloodElixir,
				SapperExplosive: proto.SapperExplosive_SapperGoblinSapper,
				// Goblin Land Mine since 2026-12-07 (fairness-20261125-2, paired 10k): Ret +7.6, Shock
				// +7.2, Sub Holy +6.7.
				FillerExplosive: proto.Explosive_ExplosiveGoblinLandMine,
				SpellPowerBuff:  proto.SpellPowerBuff_GreaterArcaneElixir,
				SpiritElixir:    proto.SpiritElixir_ElixirOfGreaterSpirit,
				StrengthBuff:    proto.StrengthBuff_JujuPower,
				ZanzaBuff:       proto.ZanzaBuff_ROIDS,
			}
			return consumes
		},
		// The paladin's own blessing, one at a time, where everyone else assumes a paladin in
		// the group and takes Kings. Kings won the level 20 search (see the wiki), the flag is
		// there to check that again.
		lowLevel: func(blessing string) (lowLevelSetup, error) {
			low := lowLevelSetup{consumes: &proto.Consumes{}, tankSelf: true}
			switch blessing {
			case "kings":
				low.buffs = &proto.IndividualBuffs{BlessingOfKings: true}
			case "might":
				low.buffs = &proto.IndividualBuffs{BlessingOfMight: proto.TristateEffect_TristateEffectRegular}
			case "wisdom":
				low.buffs = &proto.IndividualBuffs{BlessingOfWisdom: proto.TristateEffect_TristateEffectRegular}
			default:
				return low, fmt.Errorf("unknown blessing %q", blessing)
			}
			return low, nil
		},
		// Engineering for the Goblin Sapper and the Land Mine, and Blacksmithing like the level 30
		// build.
		professions: [2]proto.Profession{proto.Profession_Engineering, proto.Profession_Blacksmithing},
		withSpec: func(player *proto.Player) {
			player.Class = proto.Class_ClassPaladin
			// The Level 60 presets run Concentration Aura (its pushback protection against the raid
			// hits; the raid already gives Retribution Aura). The level 20 and 30 builds solo and
			// are hit, so Retribution Aura fires for them.
			aura := proto.PaladinAura_RetributionAura
			if player.Level >= 60 {
				aura = proto.PaladinAura_ConcentrationAura
			}
			player.Spec = &proto.Player_RetributionPaladin{RetributionPaladin: &proto.RetributionPaladin{
				Options: &proto.PaladinOptions{PrimarySeal: proto.PaladinSeal_Righteousness, Aura: aura},
			}}
		},
	}
}
