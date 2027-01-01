package common

import (
	"fmt"
	"time"

	"github.com/wowsims/classic/sim/common/itemhelpers"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// Phase 1 raid items (Hyjal Summit, Barrow Deeps, Onyxia's Lair, opened 2026-12-09) whose equip
// effects the sim can model. The values are from Wowhead's Forever tooltips (dataEnv 16), since
// the client data we have doesn't carry these items' spells yet. The item rows name the bonus as
// its own stat (125 Attack Power against Humanoids, 126 Elementals, 128 Undead, 131 Beasts, 139
// spell damage to Beasts, and so on), and the item database has no stat for it, so the amounts
// live here.
//
// On 2026-12-18 we read the tooltips again, and most creature type bonuses were higher than our
// 2026-12-10 numbers (Sky-Shorn Bracers 39 against Dragonkin, not 15, Legionstriders 36 against
// Demons, not 18). foreverchanges.pro's item dump of build 1.60.1.71542 has the same numbers.
//
// Most of them only count against one creature type. The generic boss has no type, so they add
// nothing to a list's main rank, but the BiS lists rank each of them a second time with its
// condition met (core.RegisterItemConditions), like "vs Elementals" for Gemcutter's Grips.
const (
	TheTangleclaw               = 278668
	TunicOfTheRestless          = 278449
	VestOfUnshackledBeasts      = 278541
	BlightbarkHauberk           = 278251
	Legionstriders              = 278266
	FootwrapsOfTheFallenWatch   = 278254
	GodhunterGrips              = 278390
	MoonGuardWarhelm            = 278524
	KaldoreiResistanceLeggings  = 278511
	DreadmireHatchet            = 278227
	BandalarsGrasp              = 278209
	OldGloomlurkerEye           = 278419
	SkyShornBracers             = 278473
	BandsOfTheAbyss             = 278435
	WildfangChainmail           = 278544
	PulsewalkerBoots            = 278919
	BandOfTheBoundWyrm          = 278395
	VaeloriansClutches          = 278264
	GemcuttersGrips             = 278918
	PrestorsStride              = 278553
	GharalisNightmare           = 278504
	DeepscarKnucklebreaker      = 278555
	Beastbreaker                = 278222
	WildGodsFavor               = 278487
	WyrraendorTheRotcleaver     = 278217
	AbysswalkerGreathammer      = 280206
	PrismOfDuality              = 278304
	HighborneResearchTablet     = 260205
	SoulripStaff                = 278229
	SecarealasEdgeOfShattering  = 278461
	DemonWorshippersNecklace    = 287035
	LegguardsOfBitterCold       = 278611
	Snowrunners                 = 278656
	StillwaterStriders          = 278930
	LoopOfLingeringEchoes       = 278433
	EskhandarsPelt              = 18204
	FlickerstepTreads           = 278937
	WebwovenSash                = 278659
	PhantomspeakerMask          = 278450
	HuntersTrophy               = 278980
	SpauldersOfTheKingsHunt     = 278410
	FootpadsOfFinalJudgment     = 278976
	CounterattackLodestone      = 18537
	LeftTuskOfUmbrinoth         = 278990
	RightTuskOfUmbrinoth        = 280573
	FelclawGauntlets            = 278655
	WarhideVest                 = 278973
	PauldronsOfShatteredSummits = 278915
	Yjnraathma                  = 278224
	AmalgamationSplitter        = 280207
	BurizaDoKyanon              = 278957
	FeatherstormLongbow         = 278219
	EventideBlade               = 278221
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
		{TunicOfTheRestless, undead, 39},
		{Legionstriders, demon, 36},
		{GodhunterGrips, beast, 24},
		{MoonGuardWarhelm, demon, 63},
		{KaldoreiResistanceLeggings, demon, 45},
		{DreadmireHatchet, elemental, 42},
		{SkyShornBracers, dragonkin, 39},
		{BandsOfTheAbyss, undead, 39},
		{WildfangChainmail, beast, 45},
		{PulsewalkerBoots, elemental, 39},
		{VaeloriansClutches, demon, 33},
		{GemcuttersGrips, elemental, 33},
		{PrestorsStride, humanoid, 30},
		{DeepscarKnucklebreaker, humanoid, 42},
		{Beastbreaker, beast, 24},
		{WildGodsFavor, beast, 90},
		// From its Wowhead Forever tooltip (dataEnv 16, 2026-12-18), since the client has no public
		// ItemXItemEffect rows for it yet.
		{FlickerstepTreads, elemental, 33},
		{HuntersTrophy, humanoid, 33},
		{SpauldersOfTheKingsHunt, beast, 30},
		// Barrow Deeps items revealed on build 71542, from their Wowhead Forever tooltips (dataEnv
		// 16, 2026-12-21). foreverchanges.pro's loot pages read the same.
		{FelclawGauntlets, humanoid, 45},
		{WarhideVest, demon, 33},
	} {
		registerIfKnown(e.id, func() { core.NewMobTypeAttackPowerEffect(e.id, e.types, e.ap) })
	}

	// Eskhandar's Pelt (Chillhowl, Barrow Deeps) under Forever: "+15 Attack Power against Humanoids"
	// on its Wowhead Forever tooltip (dataEnv 16, 2026-12-18), the client's Humanoid Slaying 15
	// (1292025: aura 102 and 131 at 15 on creature mask 64). Classic's pelt has no such line.
	core.NewMobTypeAttackPowerEffectForever(EskhandarsPelt, humanoid, 0, 15)

	// Counterattack Lodestone under Forever: "+30 Attack Power, doubled against Mechanical units"
	// (Wowhead Forever tooltip, dataEnv 16, 2026-12-18). The 30 is in its stats, so 30 more against
	// Mechanicals. Classic's lodestone has none.
	core.NewMobTypeAttackPowerEffectForever(CounterattackLodestone, []proto.MobType{proto.MobType_MobTypeMechanical}, 0, 30)

	// "Equip: Increases damage done to <type> by magical spells and effects by up to N."
	for _, e := range []struct {
		id    int32
		types []proto.MobType
		sp    float64
	}{
		{TheTangleclaw, beast, 19},
		{VestOfUnshackledBeasts, humanoid, 21},
		{BlightbarkHauberk, elemental, 16},
		{FootwrapsOfTheFallenWatch, undead, 19},
		{BandalarsGrasp, demon, 26},
		{OldGloomlurkerEye, elemental, 35},
		{BandOfTheBoundWyrm, demon, 28},
		{DemonWorshippersNecklace, demon, 11},
		// From its Wowhead Forever tooltip (dataEnv 16, 2026-12-18).
		{WebwovenSash, beast, 28},
		{FootpadsOfFinalJudgment, humanoid, 30},
		// Eventide Blade (Anara Chillwind, Hyjal Summit): "up to 26" against Undead on its
		// foreverchanges.pro tooltip (build 1.60.1.71542), beside its 98 spell power. The sim left
		// it out until 2026-12-27 (user ruling 2026-12-27, from the 2026-12-26 comparison).
		{EventideBlade, undead, 26},
	} {
		registerIfKnown(e.id, func() { core.NewMobTypeSpellPowerEffect(e.id, e.types, e.sp) })
	}

	// Gharalis' Nightmare: +51 Attack Power and up to 30 spell damage against Undead. One item can
	// hold one effect, so both go in one aura here.
	registerIfKnown(GharalisNightmare, func() {
		core.RegisterItemConditions(GharalisNightmare, core.MobTypeCondition(proto.MobType_MobTypeUndead))
		core.NewItemEffect(GharalisNightmare, func(agent core.Agent) {
			character := agent.GetCharacter()
			addMobTypeAttackPower(character, GharalisNightmare, undead, 51)
			addMobTypeSpellPower(character, GharalisNightmare, undead, 30)
		})
	})

	// Wyr'raendor, the Rotcleaver: +30 Attack Power against Elementals, and a chance on hit
	// (spell 1306622) to deal 105 to 147 Nature damage to the target and its nearest ally, three
	// times as much to Plants and Undead. The client row states no rate, so the server sets it. A
	// boss fight has no nearest ally, so we deal the damage to the target only.
	//
	// It is 2 PPM on each landed melee hit (white swings, Stormstrike, Windfury attacks), priced on
	// the weapon's speed. wowsims/forever counted 13,624 procs on 117,964 hits of 89 wearers on
	// Forever's Warcraft Logs, 47 of them shamans (their EV-0293, 2.00 [1.98, 2.03], 2026-12-09 to
	// 12-16). Our own count of two shamans in the 2026-12-12 logs reads 1.95 (40 procs). We had
	// 2.9 before (2026-12-12), which was procs per minute of fight time. That counts the Windfury
	// and Stormstrike hits as if they were white swings, so it read about 45% high. The hotfix of
	// 2026-12-14 (71427) moved the weapon from 3.4 to 3.7 sec, and the rate held at 2 PPM.
	registerIfKnown(WyrraendorTheRotcleaver, func() {
		core.RegisterItemConditions(WyrraendorTheRotcleaver, core.MobTypeCondition(proto.MobType_MobTypeElemental),
			core.MobTypeCondition(proto.MobType_MobTypeUndead), core.ConditionVsPlants)
		plantOrUndead := isMobFamily(proto.MobFamily_MobFamilyPlant)
		newForeverWeaponProc(WyrraendorTheRotcleaver, "Wyr'raendor, the Rotcleaver", foreverProc{PPM: wyrraendorPPM, SpellID: 1306622,
			School: core.SpellSchoolNature, DefenseType: core.DefenseTypeMagic, DmgMin: 105, DmgRange: 42,
			VsMultiplier: 3, Vs: func(target *core.Unit) bool {
				return target.MobType == proto.MobType_MobTypeUndead || plantOrUndead(target)
			},
			OnEquip: func(character *core.Character) {
				addMobTypeAttackPower(character, WyrraendorTheRotcleaver, elemental, 30)
			}})
	})

	// Abysswalker Greathammer: +36 Attack Power against Undead (33 until the 2026-12-18 recheck),
	// and a chance on hit (Light in the Dark, 1307940) to deal 151 to 185 Holy damage, three times
	// as much to Undead and Demons. The client has 168 with variance 0.2 and no spell power
	// coefficient (client 1.60.1.70790 SpellEffect), and the Forever tooltip reads the same. Like
	// Wyr'raendor's, its row states no rate, so we take abysswalkerPPM.
	registerIfKnown(AbysswalkerGreathammer, func() {
		core.RegisterItemConditions(AbysswalkerGreathammer, core.MobTypeCondition(proto.MobType_MobTypeUndead),
			core.MobTypeCondition(proto.MobType_MobTypeDemon))
		newForeverWeaponProc(AbysswalkerGreathammer, "Abysswalker Greathammer", foreverProc{PPM: abysswalkerPPM, SpellID: 1307940,
			School: core.SpellSchoolHoly, DefenseType: core.DefenseTypeMagic, DmgMin: 168 * 0.9, DmgRange: 168 * 0.2,
			VsMultiplier: 3, Vs: func(target *core.Unit) bool {
				return target.MobType == proto.MobType_MobTypeUndead || target.MobType == proto.MobType_MobTypeDemon
			},
			OnEquip: func(character *core.Character) {
				addMobTypeAttackPower(character, AbysswalkerGreathammer, undead, 36)
			}})
	})

	// Secare'alas, Edge of Shattering Skies: a chance on hit (1307696) to deal 51 to 71 Nature
	// damage (61 with variance 0.33), three times as much to Dragonkin and Winged enemies. The sim
	// has no Winged family, so only Dragonkin get the triple.
	registerIfKnown(SecarealasEdgeOfShattering, func() {
		core.RegisterItemConditions(SecarealasEdgeOfShattering, core.MobTypeCondition(proto.MobType_MobTypeDragonkin))
		newForeverWeaponProc(SecarealasEdgeOfShattering, "Secare'alas, Edge of Shattering Skies", foreverProc{PPM: secarealasPPM,
			SpellID: 1307696, School: core.SpellSchoolNature, DefenseType: core.DefenseTypeMagic,
			DmgMin: 61 * (1 - 0.33/2), DmgRange: 61 * 0.33,
			VsMultiplier: 3, Vs: isMobType(proto.MobType_MobTypeDragonkin)})
	})

	// Yjn'raathma, Sword of the Still Wind: "Chance on hit: Blasts a target for 84 Frost damage. In
	// Snowy areas, also deals an additional 84 Fire damage." The Frost is 1306933, 84 with no
	// variance, and the Fire 1306934, 84 with variance 1.97 (1.3 to 166.7), both spells on the magic
	// table (wowsims/forever's spell data at 38e7a8bce8). The game files tie the Fire to no area, so
	// like wowsims/forever we take the tooltip's Snowy areas: the encounter's outdoor terrain.
	// Forever's Warcraft Logs show the Frost at 83.5 on average (75 to 96), crits at about 11%, the
	// wearer's spell crit (user ruling 2026-12-27).
	registerIfKnown(Yjnraathma, func() {
		core.RegisterItemConditions(Yjnraathma, core.ConditionInSnow)
		itemhelpers.CreateWeaponProcSpellByRuleset(Yjnraathma, "Yjn'raathma, Sword of the Still Wind", 0, yjnraathmaPPM, func(character *core.Character) *core.Spell {
			var fire *core.Spell
			if character.Env.Encounter.OutdoorTerrain == proto.OutdoorTerrain_OutdoorTerrainSnow {
				fire = character.RegisterSpell(core.SpellConfig{
					ActionID:         core.ActionID{SpellID: 1306934},
					SpellSchool:      core.SpellSchoolFire,
					DefenseType:      core.DefenseTypeMagic,
					ProcMask:         core.ProcMaskEmpty,
					Flags:            core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,
					DamageMultiplier: 1,
					ThreatMultiplier: 1,
					ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
						damage := 84*(1-1.97/2) + sim.RandomFloat("Yjn'raathma Fire")*84*1.97
						spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMagicHitAndCrit)
					},
				})
			}
			return character.RegisterSpell(core.SpellConfig{
				ActionID:         core.ActionID{SpellID: 1306933},
				SpellSchool:      core.SpellSchoolFrost,
				DefenseType:      core.DefenseTypeMagic,
				ProcMask:         core.ProcMaskEmpty,
				DamageMultiplier: 1,
				ThreatMultiplier: 1,
				ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
					spell.CalcAndDealDamage(sim, target, 84, spell.OutcomeMagicHitAndCrit)
					if fire != nil {
						fire.Cast(sim, target)
					}
				},
			})
		})
	})

	// Amalgamation Splitter: "Chance on hit: Split the target in two, inflicting 70 Shadow damage
	// over 5s. Deals 3 times as much damage if applied while in front of the target." Split
	// (1308463) is 14 Shadow every sec for 5 sec on the magic table, and its second effect is the 3
	// (wowsims/forever's spell data at 38e7a8bce8, and their EV-0299 for the front bonus). Forever's
	// Warcraft Logs show 5 ticks of 14, 42 from the front, and ticks that crit (user ruling
	// 2026-12-27).
	registerIfKnown(AmalgamationSplitter, func() {
		newForeverWeaponProc(AmalgamationSplitter, "Amalgamation Splitter", foreverProc{PPM: amalgamationSplitterPPM, SpellID: 1308463,
			School: core.SpellSchoolShadow, DefenseType: core.DefenseTypeMagic,
			Tick: 14, Ticks: 5, TickLength: time.Second, FrontMultiplier: 3})
	})

	// Buriza-Do Kyanon: "Chance on hit: Deal 54 Frost damage and slow movement speed by 40% for 5s.
	// Strikes up to 2 additional nearby enemies, may strike the original target multiple times."
	// Buriza-Do Spike (1309005) is 54 Frost with variance 0.23 (47.8 to 60.2), up to 3 strikes
	// (wowsims/forever's spell data at 38e7a8bce8). As wowsims/forever's EV-0314 read it off
	// Forever's Warcraft Logs, each strike lands on an enemy other than the one it struck last, so
	// one enemy takes one strike, two take A, B, A and three take A, B, C; and a strike misses as a
	// spell does, the level's spell miss less the wearer's ranged hit, and crits at the wearer's
	// ranged crit for 1.5 times a hit. Our own logs read the same (user ruling 2026-12-27): about 7%
	// misses on bosses, crits at the ranged rate, 57.5 on average (46 to 72).
	registerIfKnown(BurizaDoKyanon, func() {
		itemhelpers.CreateWeaponProcSpellByRuleset(BurizaDoKyanon, "Buriza-Do Kyanon", 0, burizaDoKyanonPPM, func(character *core.Character) *core.Spell {
			var outcome core.OutcomeApplier
			spell := character.RegisterSpell(core.SpellConfig{
				ActionID:         core.ActionID{SpellID: 1309005},
				SpellSchool:      core.SpellSchoolFrost,
				DefenseType:      core.DefenseTypeMagic,
				ProcMask:         core.ProcMaskEmpty,
				CastType:         proto.CastType_CastTypeRanged,
				DamageMultiplier: 1,
				ThreatMultiplier: 1,
				ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
					struck := target
					for strike := range 3 {
						if strike > 0 {
							next := sim.Environment.NextTargetUnit(struck)
							if next == struck {
								return
							}
							struck = next
						}
						damage := 54*(1-0.23/2) + sim.RandomFloat("Buriza-Do Kyanon")*54*0.23
						spell.CalcAndDealDamage(sim, struck, damage, outcome)
					}
				},
			})
			outcome = spellMissRangedCrit(spell)
			return spell
		})
	})

	// Featherstorm Longbow: "Chance on hit: Storm Shot" (1306765), 112 Nature with variance 0.39 (90
	// to 134) on the magic table (wowsims/forever's spell data at 38e7a8bce8). Forever's Warcraft
	// Logs show 119 on average (86 to 150), with rare crits (user ruling 2026-12-27).
	registerIfKnown(FeatherstormLongbow, func() {
		newForeverWeaponProc(FeatherstormLongbow, "Featherstorm Longbow", foreverProc{PPM: featherstormLongbowPPM, SpellID: 1306765,
			School: core.SpellSchoolNature, DefenseType: core.DefenseTypeMagic, DmgMin: 112 * (1 - 0.39024388790/2), DmgRange: 112 * 0.39024388790})
	})

	// Prism of Duality: "Chance on harmful spellcast to deal 123 to 185 Nature or Arcane damage.
	// Deals 3 times as much damage to Elves. (100ms cooldown)" (1308128). We pick the school at
	// random for each proc.
	registerIfKnown(PrismOfDuality, func() {
		core.RegisterItemConditions(PrismOfDuality, core.ConditionVsElves)
		newForeverSpellcastProc(PrismOfDuality, foreverSpellcastProc{Name: "Prism of Duality", SpellID: 1308128,
			Schools: []core.SpellSchool{core.SpellSchoolNature, core.SpellSchoolArcane},
			DmgMin:  123, DmgRange: 62, PPM: prismOfDualityPPM, ICD: time.Millisecond * 100,
			VsMultiplier: 3, Vs: isMobFamily(proto.MobFamily_MobFamilyElf)})
	})

	// Highborne Research Tablet: "Chance on hit to deal 69 to 81 Arcane damage. Deals 2 times as much
	// damage to Naga and Satyrs" (1318159, which casts 1265634, no coefficient). Its row states no rate,
	// so we take wowsims/forever's count on 617 wearers of Forever's Warcraft Logs (EV-0131; user ruling
	// 2027-01-01, not checked on our own logs). Weapon hits that deal damage roll it on their weapon's
	// speed, Auto Shot too, and spells on their cast time. Ticks, damage shields and Thunder Clap never
	// do. We have no Naga or Satyr family for a target, so the double damage isn't modelled.
	registerIfKnown(HighborneResearchTablet, func() {
		newForeverSpellcastProc(HighborneResearchTablet, foreverSpellcastProc{Name: "Highborne Research Tablet", SpellID: 1265634,
			Schools: []core.SpellSchool{core.SpellSchoolArcane},
			DmgMin:  69, DmgRange: 12, PPM: highborneResearchTabletPPM,
			WeaponHits: true})
	})

	// Soulrip Staff: "Chance on harmful spell cast to deal 82 to 114 Shadow damage to the target and
	// drain 98 Mana. Deals 3 times as much damage to Undead. (1s cooldown)" (1307315). A boss has
	// no mana for us to take, so we leave the drain out.
	registerIfKnown(SoulripStaff, func() {
		core.RegisterItemConditions(SoulripStaff, core.MobTypeCondition(proto.MobType_MobTypeUndead))
		newForeverSpellcastProc(SoulripStaff, foreverSpellcastProc{Name: "Soulrip Staff", SpellID: 1307288,
			Schools: []core.SpellSchool{core.SpellSchoolShadow},
			DmgMin:  82, DmgRange: 32, PPM: soulripStaffPPM, ICD: time.Second,
			VsMultiplier: 3, Vs: isMobType(proto.MobType_MobTypeUndead), RollsOnAreaCast: true})
	})

	// The Tusks of Umbrinoth (Barrow Deeps, revealed on build 71542). Both are unique-equipped in one
	// group, so a character wears one of them. Each one's proc only goes off against Demons and deals
	// 368 to 416 Shadowflame damage (Shadow and Fire) with no spell power coefficient. That is 392
	// with a variance of 0.123 in the Left Tusk's client row (1309321), and both Wowhead Forever
	// tooltips (dataEnv 16, 2026-12-21) give the same range for the Right Tusk too, though its row
	// (1309323) says 0.25.
	//
	// Left Tusk: 1.1% hit, and "Harmful spell casts against Demons have a chance to deal 368 to 416
	// Shadowflame damage. (100ms cooldown)" (1309320).
	registerIfKnown(LeftTuskOfUmbrinoth, func() {
		core.RegisterItemConditions(LeftTuskOfUmbrinoth, core.MobTypeCondition(proto.MobType_MobTypeDemon))
		newForeverSpellcastProc(LeftTuskOfUmbrinoth, foreverSpellcastProc{Name: "Left Tusk of Umbrinoth", SpellID: 1309321,
			Schools: []core.SpellSchool{core.SpellSchoolShadow | core.SpellSchoolFire},
			DmgMin:  368, DmgRange: 48, PPM: leftTuskPPM, ICD: time.Millisecond * 100,
			Vs: isMobType(proto.MobType_MobTypeDemon), OnlyVs: true})
	})

	// Right Tusk: 1.1% expertise, and "Melee and ranged attacks against Demons have a chance to deal
	// 368 to 416 Shadowflame damage. (100ms cooldown)" (1309322).
	registerIfKnown(RightTuskOfUmbrinoth, func() {
		core.RegisterItemConditions(RightTuskOfUmbrinoth, core.MobTypeCondition(proto.MobType_MobTypeDemon))
		core.NewItemEffect(RightTuskOfUmbrinoth, func(agent core.Agent) {
			character := agent.GetCharacter()
			if !character.Env.IsForever() {
				return
			}
			isDemon := isMobType(proto.MobType_MobTypeDemon)
			proc := character.RegisterSpell(core.SpellConfig{
				ActionID:         core.ActionID{SpellID: 1309323},
				SpellSchool:      core.SpellSchoolShadow | core.SpellSchoolFire,
				DefenseType:      core.DefenseTypeMagic,
				ProcMask:         core.ProcMaskSpellDamageProc,
				Flags:            core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,
				DamageMultiplier: 1,
				ThreatMultiplier: 1,
				ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
					damage := 368 + sim.RandomFloat("Right Tusk of Umbrinoth")*48
					spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMagicHitAndCrit)
				},
			})
			core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
				Name:     "Right Tusk of Umbrinoth Trigger",
				Callback: core.CallbackOnSpellHitDealt,
				Outcome:  core.OutcomeLanded,
				ProcMask: core.ProcMaskMeleeOrRanged,
				PPM:      rightTuskPPM,
				ICD:      time.Millisecond * 100,
				Handler: func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
					if isDemon(result.Target) {
						proc.Cast(sim, result.Target)
					}
				},
			})
		})
	})

	// The items whose equip is doubled (or grows) in one kind of area. The item's stats carry the
	// base value, and we add the rest when the encounter's outdoor_terrain is that area.
	//
	// Legguards of Bitter Cold: 1% crit, "doubled in Snowy areas" (1308516).
	// Snowrunners: 21 spell damage and healing, "doubled in Snowy areas" (1308351).
	// Stillwater Striders: 1% crit, "doubled while in or on Water" (1308816).
	// Loop of Lingering Echoes: 38 Attack Power, "In Haunted areas, gain an additional 12" (1318328
	// and 1307199 at 12).
	// Pauldrons of Shattered Summits: 23 Strength, "Strength increased by 6 in Mountainous areas".
	// Wowhead's listing gives 29 Strength, the two added up, so its stats come from
	// foreverchanges.pro (forever_seen_in_game.json).
	// Phantomspeaker Mask: "Increases healing done by up to 18 and damage done by up to 6 for all
	// magical spells and effects while in Haunted areas" (1307334: aura 135 at 18 and aura 13 at 6),
	// which is 6 spell power and 12 more healing.
	crit := stats.Stats{stats.MeleeCrit: 1 * core.CritRatingPerCritChance, stats.SpellCrit: 1 * core.SpellCritRatingPerCritChance}
	for _, e := range []struct {
		id        int32
		bonus     stats.Stats
		terrain   proto.OutdoorTerrain
		condition core.ItemCondition
	}{
		{LegguardsOfBitterCold, crit, proto.OutdoorTerrain_OutdoorTerrainSnow, core.ConditionInSnow},
		{Snowrunners, stats.Stats{stats.SpellPower: 21}, proto.OutdoorTerrain_OutdoorTerrainSnow, core.ConditionInSnow},
		{StillwaterStriders, crit, proto.OutdoorTerrain_OutdoorTerrainWater, core.ConditionInWater},
		{LoopOfLingeringEchoes, stats.Stats{stats.AttackPower: 12, stats.RangedAttackPower: 12},
			proto.OutdoorTerrain_OutdoorTerrainHaunted, core.ConditionInHauntedAreas},
		{PhantomspeakerMask, stats.Stats{stats.SpellPower: 6, stats.HealingPower: 12},
			proto.OutdoorTerrain_OutdoorTerrainHaunted, core.ConditionInHauntedAreas},
		{PauldronsOfShatteredSummits, stats.Stats{stats.Strength: 6}, proto.OutdoorTerrain_OutdoorTerrainMountains,
			core.ConditionInMountains},
	} {
		registerIfKnown(e.id, func() {
			core.RegisterItemConditions(e.id, e.condition)
			core.NewItemEffect(e.id, func(agent core.Agent) {
				addTerrainStats(agent.GetCharacter(), e.bonus, e.terrain)
			})
		})
	}
}

// The rates of the Phase 1 procs. Their client rows state 100% and no rate (client 1.60.1.71346
// SpellAuraOptions), so the server sets them.
//
// A weapon's rate is per landed melee hit, priced on the weapon's speed: white swings, abilities and
// Windfury attacks all roll. Our first pass (2026-12-12) took procs per minute of the wearer's
// fight time instead. For a shaman that counts each Windfury and Stormstrike hit as one more white
// swing, so those rates read 45 to 60% high.
//
// Abysswalker Greathammer is 1.5 PPM: wowsims/forever counted 11,391 procs on 126,717 hits of 90
// wearers on Forever's Warcraft Logs, 29 of them shamans (their EV-0286, 1.50 [1.47, 1.53],
// 2026-12-09 to 12-16), and our count of one shaman in the 2026-12-12 logs reads 1.56 (60 procs on
// 643 hits).
//
// Secare'alas is 2.9 PPM (user ruling 2026-12-23), as wowsims/forever measured it (EV-0293: 3,331
// procs of 20 wearers). Our own count of one warrior over 23 fights reads 2.8 to 3.4 PPM: 309
// procs, on about 9% of white swings and 7.5% of Heroic Strikes with a 1.6 sec dagger, with gaps
// down to 25 ms, so no cooldown. Shield Slam (3 of 428) and Thunder Clap (2 of 186) don't roll it,
// as ours has it: Shield Slam suppresses weapon procs and Thunder Clap is a spell. It was 1 PPM,
// the rate of a usual Classic proc, while no log had a wearer.
//
// Soulrip Staff is 2 procs a minute of cast time (user ruling 2026-12-23), as wowsims/forever
// measured it (EV-0297: 7,714 procs of 115 casters, 1.978 [1.935, 2.021]). Our own count of 8
// wearers reads 1.80 [1.22, 2.32] (214 procs on 4,701 landings). It was 0.6, from 39 procs of 2
// warlocks.
//
// Prism of Duality is 2.6 procs a minute on the cast time of the spell that lands, at least 1.5
// sec (user ruling 2026-12-23), wowsims/forever's current count (8,850 procs; EV-0297). It was 2.8,
// their first count (25 wearers, 2,709 procs on 37,122 landings, 2026-12-09 to 12), which also
// found that a rate on cast time fits the procs better than a flat chance a landing. We haven't
// measured it ourselves: our logs have had no wearer.
//
// The Tusks of Umbrinoth came on 2026-12-21 with no logs yet (Need to Verify). The Left Tusk is a
// chance on harmful spellcast with a 100ms cooldown like Prism of Duality's, so we take Prism's
// rate. The Right Tusk is a chance on melee and ranged hits, so it takes the 1 PPM of a usual
// Classic proc. It stays at 1 (user ruling 2026-12-27): wowsims/forever's EV-0337 reads 1.76 [1.42,
// 2.18] from one rogue's 87 procs, too few to move it (notes.md, to verify).
// The weapons below came with no rate in ours until the 2026-12-27 log check (user ruling
// 2026-12-27). Each is per landed hit of the weapon, priced on its speed: white swings and melee
// abilities for the melee ones, a main hand's never on the off hand's swings, and shots for the
// ranged ones.
//
// Yjn'raathma is 2 PPM and Amalgamation Splitter 2.25, as wowsims/forever has them, which our counts
// on Forever's Warcraft Logs fit. Buriza-Do Kyanon is 3 PPM, each proc one chain, as
// wowsims/forever's EV-0314 counts it, priced on the gun's 3.1 sec. Featherstorm Longbow is 1.95,
// wowsims/forever's count of 46 hunters; our own count of 3 reads 2.41.
const (
	abysswalkerPPM    = 1.5
	wyrraendorPPM     = 2.0
	secarealasPPM     = 2.9
	prismOfDualityPPM = 2.6
	soulripStaffPPM   = 2.0
	leftTuskPPM       = prismOfDualityPPM
	rightTuskPPM      = 1.0

	highborneResearchTabletPPM = 2.95

	yjnraathmaPPM           = 2.0
	amalgamationSplitterPPM = 2.25
	burizaDoKyanonPPM       = 3.0
	featherstormLongbowPPM  = 1.95
)

// spellMissRangedCrit is Buriza-Do Spike's hit table (wowsims/forever's EV-0314): the spell
// table's miss for the target's level less the wearer's ranged hit, with no floor under Forever,
// then the wearer's ranged crit for the spell's 1.5 times a hit. It has no dodge, parry or block.
func spellMissRangedCrit(spell *core.Spell) core.OutcomeApplier {
	return func(sim *core.Simulation, result *core.SpellResult, attackTable *core.AttackTable) {
		metrics := &spell.SpellMetrics()[result.Target.UnitIndex]
		resisted := result.DidResist()
		miss := max(0, attackTable.BaseSpellMissChance-spell.PhysicalHitChance(attackTable))
		if !sim.Proc(1-miss, "Magical Hit Roll") {
			result.Outcome = core.OutcomeMiss
			result.Damage = 0
			metrics.Misses++
			return
		}
		if spell.PhysicalCritCheck(sim, attackTable) {
			result.Outcome = core.OutcomeCrit
			result.Damage *= spell.CritMultiplier(attackTable)
			metrics.Crits++
			if resisted {
				metrics.ResistedCrits++
			}
			return
		}
		result.Outcome = core.OutcomeHit
		metrics.Hits++
		if resisted {
			metrics.ResistedHits++
		}
	}
}

// foreverSpellcastProc is a Forever "chance on harmful spellcast" to deal DmgMin to DmgMin +
// DmgRange in one of Schools, picked at random, VsMultiplier times as much against a target Vs
// matches. Like Blade of Eternal Darkness's (EV-0025), each harmful spell that lands rolls it at
// PPM a minute, priced on its cast time and at least the global cooldown. Ticks, an area channel's
// waves and spells that a proc fires don't roll.
type foreverSpellcastProc struct {
	Name    string
	SpellID int32
	Schools []core.SpellSchool

	DmgMin, DmgRange float64
	PPM              float64
	ICD              time.Duration

	VsMultiplier float64
	Vs           func(target *core.Unit) bool
	// OnlyVs is for a proc that only goes off against a target Vs matches (the Left Tusk of
	// Umbrinoth's against Demons). VsMultiplier doesn't apply then.
	OnlyVs bool

	// RollsOnAreaCast is for a proc that the cast of Blizzard or Rain of Fire rolls once for each
	// enemy it lands on, priced on 1 sec (Soulrip Staff's).
	RollsOnAreaCast bool

	// WeaponHits is for a "chance on hit": melee and ranged hits that deal damage roll PPM too, on their
	// weapon's speed. A spell's hit then needs damage as well, and a Physical one (Thunder Clap) rolls nothing.
	WeaponHits bool
}

func newForeverSpellcastProc(itemID int32, p foreverSpellcastProc) {
	core.NewItemEffect(itemID, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}
		spells := make([]*core.Spell, len(p.Schools))
		for i, school := range p.Schools {
			spells[i] = character.RegisterSpell(core.SpellConfig{
				ActionID:         core.ActionID{SpellID: p.SpellID, Tag: int32(i)},
				SpellSchool:      school,
				DefenseType:      core.DefenseTypeMagic,
				ProcMask:         core.ProcMaskSpellDamageProc,
				Flags:            core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,
				DamageMultiplier: 1,
				ThreatMultiplier: 1,
				ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
					damage := p.DmgMin + sim.RandomFloat(p.Name)*p.DmgRange
					if !p.OnlyVs && p.Vs != nil && p.Vs(target) {
						damage *= p.VsMultiplier
					}
					spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMagicHitAndCrit)
				},
			})
		}
		icd := core.Cooldown{Timer: character.NewTimer(), Duration: p.ICD}
		fire := func(sim *core.Simulation, target *core.Unit) {
			icd.Use(sim)
			proc := spells[0]
			if len(spells) > 1 {
				proc = spells[int(sim.RandomFloat(p.Name+" School")*float64(len(spells)))%len(spells)]
			}
			proc.Cast(sim, target)
		}
		roll := func(sim *core.Simulation, target *core.Unit, castTime time.Duration) {
			if !icd.IsReady(sim) || (p.OnlyVs && !p.Vs(target)) {
				return
			}
			if sim.Proc(p.PPM*castTime.Seconds()/60, p.Name) {
				fire(sim, target)
			}
		}
		if p.WeaponHits {
			core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
				Name:              p.Name + " Weapon Trigger",
				Callback:          core.CallbackOnSpellHitDealt,
				Outcome:           core.OutcomeLanded,
				ProcMask:          core.ProcMaskMeleeOrRanged,
				SpellFlagsExclude: core.SpellFlagSuppressEquipProcs,
				Harmful:           true,
				PPM:               p.PPM,
				Handler: func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
					if icd.IsReady(sim) && (!p.OnlyVs || p.Vs(result.Target)) {
						fire(sim, result.Target)
					}
				},
			})
		}
		core.MakePermanent(character.RegisterAura(core.Aura{
			Label: p.Name + " Trigger",
			OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				// An area channel's waves roll nothing (user ruling 2026-12-23): Rain of Fire's are
				// hits, but no Soulrip Staff proc in 54 channels of the logs needs one (rolling on
				// their ~1,430 waves would give dozens).
				if !result.Landed() || !spell.ProcMask.Matches(core.ProcMaskSpellDamage) ||
					spell.ProcMask.Matches(core.ProcMaskProc|core.ProcMaskSpellDamageProc) ||
					spell.Flags.Matches(core.SpellFlagPassiveSpell) || spell.IsAreaChannel() ||
					(p.WeaponHits && (result.Damage <= 0 || spell.SpellSchool == core.SpellSchoolPhysical)) {
					return
				}
				roll(sim, result.Target, max(spell.CurCast.CastTime, core.GCDDefault))
			},
		}))
		// The cast of Blizzard or Rain of Fire rolls Soulrip Staff once for each enemy it lands on,
		// priced on 1 sec, as wowsims/forever has it (EV-0297, Moonshadow Stave's pricing on Hurricane
		// in EV-0115), and its 1 sec cooldown keeps that to one proc a cast (user ruling 2026-12-23;
		// Forever's Warcraft Logs: 54 channels on 222 enemies read 0.22 procs a cast in the cast's
		// window against 2 in all in an equal window before, and each proc during a channel followed
		// another hit of the wearer's). Before it, the waves rolled it and the cast rolled nothing.
		// wowsims/forever's data has Prism of Duality roll nothing on that cast; the Left Tusk has
		// none, so it takes Prism's rule.
		if p.RollsOnAreaCast {
			character.OnAreaChannelCastHit(func(sim *core.Simulation, spell *core.Spell, target *core.Unit) {
				roll(sim, target, time.Second)
			})
		}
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
