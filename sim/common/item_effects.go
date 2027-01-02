package common

import (
	"fmt"
	"slices"
	"time"

	"github.com/wowsims/classic/sim/common/guardians"
	"github.com/wowsims/classic/sim/common/itemhelpers"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// chainedEssenceRadius is how many yards the cloud of Chained Essence of Eranikus reaches from where
// it was dropped (user ruling 2027-01-01). The client's area trigger has it: AreaTriggerSphere 1150,
// through AreaTriggerCreateProperties 43368, MaxRadius 6. Two checks of the logs agree. In our raw
// logs (445 uses, 7,559 ticks) none landed past 8 yd of the spot and 97% of the debuffs came within
// 7. On Warcraft Logs none of 522 ticks from ranged wearers landed past 7.0. The cloud doesn't
// follow us, and a boss's big hitbox doesn't bring it into reach (Onyxia, Nythus).
//
// assets/db_inputs/forever_use_items.json has the client's number, see TestChainedEssenceRadius.
const chainedEssenceRadius = 6

// HeadmastersCharge sits apart so the block below keeps its alignment.
const HeadmastersCharge = 13937

// Ordered by ID
const (
	Destiny                   = 647
	ShortswordOfVengeance     = 754
	FieryWarAxe               = 870
	Bloodrazor                = 809
	HammerOfTheNorthernWind   = 810
	AxeOfTheDeepWoods         = 811
	FlurryAxe                 = 871
	SkullflameShield          = 1168
	TeebusBlazingLongsword    = 1728
	Nightblade                = 1982
	Shadowblade               = 2163
	GutRipper                 = 2164
	HandOfEdwardTheOdd        = 2243
	KangTheDecapitator        = 2291
	BladeOfHanna              = 2801
	BowOfSearingArrows        = 2825
	LordSakrasisScepter       = 5028
	Gutwrencher               = 5616
	SwordOfZeal               = 6622
	Ravager                   = 7717
	PhantomBlade              = 7961
	HanzoSword                = 8190
	TheJackhammer             = 9423
	PendulumOfDoom            = 9425
	ManualCrowdPummeler       = 9449
	TheChiefsEnforcer         = 9477
	BloodletterScalpel        = 9511
	TheHandOfAntusul          = 9639
	GryphonRidersStormhammer  = 9651
	ChainedEssenceOfEranikus  = 10455
	Ragehammer                = 10626
	EnchantedAzshariteSword   = 10696
	ColdrageDagger            = 10761
	Firebreather              = 10797
	DragonsCall               = 10847
	VilerendSlicer            = 11603
	HookfangShanker           = 11635
	Naglering                 = 11669
	Ironfoe                   = 11684
	Bloodfist                 = 11744
	FlameWrath                = 11809
	HandOfJustice             = 11815
	LordGeneralsSword         = 11817
	SecondWind                = 11819
	BurstOfKnowledge          = 11832
	WraithScythe              = 11920
	LinkensSwordOfMastery     = 11902
	LinkensBoomerang          = 11905
	CloakOfFire               = 14134
	SearingNeedle             = 12531
	KerisOfZulSerak           = 12582
	BlackhandDoomsaw          = 12583
	BlackbladeOfShahram       = 12592
	BarmanShanker             = 12791
	VolcanicHammer            = 12792
	SeepingWillow             = 12969
	Felstriker                = 12590
	PipsSkinner               = 12709
	BlazingRapier             = 12777
	ArcaniteChampion          = 12790
	MasterworkStormhammer     = 12794
	BloodTalon                = 12795
	Frostguard                = 12797
	Annihlator                = 12798
	SerpentSlicer             = 13035
	HeartseekingCrossbow      = 13040
	Witchfury                 = 13051
	BlackhandsBreadth         = 13965
	EyeOfTheBeast             = 13968
	Doombringer               = 13053
	GrimReaper                = 13054
	TheNeedler                = 13060
	Chillpike                 = 13148
	Venomspitter              = 13183
	Bashguuder                = 13204
	SealOfTheDawn             = 13209
	SmolderwebsEye            = 13213
	FangOfTheCrystalSpider    = 13218
	ArgentAvenger             = 13246
	Rivenspike                = 13286
	SkullforgeReaver          = 13361
	TheCruelHandOfTimmy       = 13401
	RunebladeOfBaronRivendare = 13505
	// HeadmastersCharge is declared apart, above.
	GravestoneWarAxe           = 13983
	Darrowspike                = 13984
	Frightalon                 = 14024
	BonechillHammer            = 14487
	EbonHiltOfMarduk           = 14576
	FrightskullShaft           = 14531
	BarovianFamilySword        = 14541
	CloudkeeperLegplates       = 14554
	AlcorsSunrazor             = 14555
	HameyasSlayer              = 15814
	JoonhosMercy               = 17054
	DrillborerDisk             = 17066
	Deathbringer               = 17068
	GutgoreRipper              = 17071
	Shadowstrike               = 17074
	ViskagTheBloodletter       = 17075
	BonereaversEdge            = 17076
	BlazefuryMedallion         = 17111
	EmpyreanDemolisher         = 17112
	SulfurasHandOfRagnaros     = 17182
	SulfuronHammer             = 17193
	Thunderstrike              = 17223
	ThrashBlade                = 17705
	SatyrsLash                 = 17752
	MarkOfTheChosen            = 17774
	BladeOfEternalDarkness     = 17780
	ForceReactiveDisk          = 18168
	EskhandarsLeftClaw         = 18202
	EskhandarsRightClaw        = 18203
	MarksmanBands              = 18296
	TrueaimGauntlets           = 13255
	InfernalTricksterLeggings  = 17754
	FiendishMachete            = 18310
	RazorGauntlets             = 18326
	QuelSerrar                 = 18348
	Stoneshatter               = 18388
	BaronCharrsSceptre         = 18671
	TalismanOfEphemeralPower   = 18820
	EssenceOfThePureFlame      = 18815
	PerditionsBlade            = 18816
	Thunderfury                = 19019
	GlacialBlade               = 19099
	ElectrifiedDagger          = 19100
	Nightfall                  = 19169
	EbonHand                   = 19170
	DarkmoonCardHeroism        = 19287
	DarkmoonCardBlueDragon     = 19288
	DarkmoonCardMaelstrom      = 19289
	TheLobotomizer             = 19324
	TheUntamedBlade            = 19334
	DrakeTalonCleaver          = 19353
	RuneOfTheDawn              = 19812
	HalberdOfSmiting           = 19874
	ZulianSlicer               = 19901
	JekliksCrusher             = 19918
	TigulesHarpoon             = 19946
	NatPaglesBrokenReel        = 19947
	ZandalariHeroBadge         = 19948
	ZandalariHeroMedallion     = 19949
	ZandalariHeroCharm         = 19950
	GrileksGrinder             = 19961
	GrileksCarver              = 19962
	PitchforkOfMadness         = 19963
	EmeraldDragonfang          = 20578
	Earthstrike                = 21180
	SashOfTheGrandHunt         = 22207
	WrathOfCenarius            = 21190
	EyeOfMoam                  = 21473
	ScarabBrooch               = 21625
	BadgeOfTheSwarmguard       = 21670
	KalimdorsRevenge           = 21679
	DraconicInfusedEmblem      = 22268
	HeartOfWyrmthalak          = 22321
	TalismanOfAscendance       = 22678
	GauntletsOfUndeadSlaying   = 23078
	HandwrapsOfUndeadSlaying   = 23081
	HandguardsOfUndeadSlaying  = 23082
	GlovesOfUndeadCleansing    = 23084
	RobeOfUndeadCleansing      = 23085
	BreastplateOfUndeadSlaying = 23087
	ChestguardOfUndeadSlaying  = 23088
	TunicOfUndeadSlaying       = 23089
	BracersOfUndeadSlaying     = 23090
	BracersOfUndeadCleansing   = 23091
	WristguardsOfUndeadSlaying = 23092
	WristwrapsOfUndeadSlaying  = 23093
	MarkOfTheChampionPhys      = 23206
	MarkOfTheChampionSpell     = 23207
	MisplacedServoArm          = 23221
	JomGabbar                  = 23570

	// Forever
	BrainHacker               = 1263
	BriarwoodReed             = 12930
	SmokeysLighter            = 13171
	CannonballRunner          = 13382
	TreantsBane               = 18538
	RuneOfTheGuardCaptain     = 19120
	CouriersClasp             = 279833
	DraconianAegisOfTheLegion = 22336
	FrozenHeartOfTheMountain  = 249469
	MoltenHeartOfTheMountain  = 249470
	JewelOfTheGuardCaptain    = 270225
	CleansedVilebranchIcon    = 270276 // the Alliance twin of Jewel of the Guard Captain
	GoldenBanana              = 270226
	AdaptiveCombatAssistant   = 272437
	WeaknessAnalyzer          = 272438
	GraverobbersShovel        = 273817
	EverlookPathcarver        = 274759
	EverlookDeliveryBot       = 274760
	BoltsChargedEyeball       = 280032
	DullSawblade              = 285292
	SilithidQueensHusk        = 286590
	CannibalsCleaver          = 286641
	BladewhispersNamesake     = 287072
)

func init() {
	core.AddEffectsToTest = false

	// ! Please keep items ordered alphabetically within a given category !

	// Many referenced from Classic WoW Armaments - https://discord.gg/w95B2hXfBF

	///////////////////////////////////////////////////////////////////////////
	//                                 Weapons
	///////////////////////////////////////////////////////////////////////////

	// https://www.wowhead.com/classic/item=14555/alcors-sunrazor
	// Chance on hit: Blasts a target for 75 to 105 Fire damage.
	// 1 PPM from Armaments Discord
	// Forever: Firebolt (18833) is 105 with variance 0.2, 94.5 to 115.5, since client 1.60.1.70425
	// (90 with variance 0.333, 75 to 105, through 70374). Not in the development notes.
	// EV-0221: under Forever it procs 1.95 times a minute, measured 1.95 [1.84, 1.99] on 595 procs
	// in 14,084 hits of 6 wearers (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponCoHProcByRuleset(AlcorsSunrazor, "Alcor's Sunrazor", core.SpellSchoolFire,
		itemhelpers.WeaponProc{PPM: 1.0, SpellID: 18833, DmgMin: 75, DmgRange: 30},
		itemhelpers.WeaponProc{PPM: 1.95, SpellID: 18833, DmgMin: 94.5, DmgRange: 21},
		0, core.DefenseTypeMagic)

	//https://www.wowhead.com/classic/item=12798/annihilator
	// Chance on hit: Reduces an enemy's armor by 200.  Stacks up to 3 times.
	// 1 PPM from Armaments Discord but may be higher
	// Forever: Armor Shatter (16928) is 165 a stack, and the item's chance-on-hit entry carries
	// 1 PPM (wowsims/forever's client store and db.json).
	itemhelpers.CreateWeaponProcSpell(Annihlator, "Annihlator", 1.0, func(character *core.Character) *core.Spell {
		armorShatterAuras := character.NewEnemyAuraArray(ArmorShatterAuras)

		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 16928},
			SpellSchool:      core.SpellSchoolPhysical,
			DefenseType:      core.DefenseTypeMelee,
			ProcMask:         core.ProcMaskEmpty,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				activateAura := armorShatterAuras.Get(target)
				activateAura.Activate(sim)

				if activateAura.IsActive() {
					activateAura.AddStack(sim)
				}
			},
		})
	})

	// https://www.wowhead.com/classic/spell=16916/strength-of-the-champion
	// Chance on hit: Heal self for 270 to 450 and Increases Strength by 120 for 30 sec.
	// TODO: Proc rate assumed and needs testing
	itemhelpers.CreateWeaponProcAura(ArcaniteChampion, "Arcanite Champion", 1.0, func(character *core.Character) *core.Aura {
		actionID := core.ActionID{SpellID: 16916}
		healthMetrics := character.NewHealthMetrics(actionID)
		return character.GetOrRegisterAura(core.Aura{
			Label:    "Strength of the Champion",
			ActionID: actionID,
			Duration: time.Second * 30,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				character.GainHealth(sim, sim.Roll(270, 450), healthMetrics)
				character.AddStatDynamic(sim, stats.Strength, 120)
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				character.AddStatDynamic(sim, stats.Strength, -120)
			},
		})
	})

	// https://www.wowhead.com/classic/item=13246/argent-avenger
	// Chance on hit: Increases Attack Power against Undead by 200 for 10 sec.
	// 1 PPM from Armaments Discord
	// Forever's 17352 gives everyone 100 attack power and 100 ranged attack power for 10 sec, and
	// 100 more attack power against Undead. The sword also has a lasting 12 attack power against
	// Undead (client 1.60.1.71037 ItemSparse: stat 128 at share 8000, beside its 14 Attack Power
	// at share 9333).
	core.RegisterItemConditions(ArgentAvenger, core.MobTypeCondition(proto.MobType_MobTypeUndead))
	// EV-0126: under Forever it procs 1.05 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcAuraByRuleset(ArgentAvenger, "Argent Avenger", 1.0, 1.05, func(character *core.Character) *core.Aura {
		matchingTargets := core.FilterSlice(
			character.Env.Encounter.TargetUnits,
			func(unit *core.Unit) bool { return unit.MobType == proto.MobType_MobTypeUndead },
		)
		forever := character.Env.IsForever()
		vsUndead := core.TernaryFloat64(forever, 100, 200)
		addVsUndead := func(bonus float64) {
			for _, target := range matchingTargets {
				for _, at := range character.AttackTables[target.UnitIndex] {
					at.BonusAttackPowerTaken += bonus
				}
			}
		}
		allStats := stats.Stats{stats.AttackPower: 100, stats.RangedAttackPower: 100}

		if forever {
			core.MakePermanent(character.GetOrRegisterAura(core.Aura{
				Label:    "Argent Avenger vs Undead",
				OnGain:   func(aura *core.Aura, sim *core.Simulation) { addVsUndead(12) },
				OnExpire: func(aura *core.Aura, sim *core.Simulation) { addVsUndead(-12) },
			}))
		}

		return character.GetOrRegisterAura(core.Aura{
			ActionID: core.ActionID{SpellID: 17352},
			Label:    "Argent Avenger",
			Duration: time.Second * 10,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				addVsUndead(vsUndead)
				if forever {
					character.AddStatsDynamic(sim, allStats)
				}
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				addVsUndead(-vsUndead)
				if forever {
					character.AddStatsDynamic(sim, allStats.Invert())
				}
			},
		})
	})

	// https://www.wowhead.com/forever/item=811/axe-of-the-deep-woods
	// Forever: Chance on hit: Blasts a target for 105 to 147 Nature damage. 18104 deals 126 with
	// variance 0.333 (client 1.60.1.71037), at the 1.7 PPM the item's entry carries (wowsims/forever's
	// client store). Not simulated under Classic.
	// EV-0146: under Forever it procs 1.9 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponCoHProcByRuleset(AxeOfTheDeepWoods, "Axe of the Deep Woods", core.SpellSchoolNature,
		itemhelpers.WeaponProc{},
		itemhelpers.WeaponProc{PPM: 1.9, SpellID: 18104, DmgMin: 105, DmgRange: 42},
		0, core.DefenseTypeMagic)

	// https://www.wowhead.com/classic/item=12791/barman-shanker
	// Chance on hit: Wounds the target causing them to bleed for 100 damage over 30 sec.
	// Assumed 1 PPM
	// EV-0146: under Forever it procs 1.95 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcSpellByRuleset(BarmanShanker, "Barman Shanker", 1.0, 1.95, func(character *core.Character) *core.Spell {
		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 13318},
			SpellSchool:      core.SpellSchoolPhysical,
			DefenseType:      core.DefenseTypeMelee,
			ProcMask:         core.ProcMaskEmpty,
			Flags:            core.SpellFlagPureDot,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				result := spell.CalcAndDealOutcome(sim, target, spell.OutcomeMeleeSpecialHit)
				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
			},
			Dot: core.DotConfig{
				NumberOfTicks: 10,
				TickLength:    time.Second * 3,
				Aura: core.Aura{
					Label: "Rend (Barman Shanker)",
				},
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.Spell.CalcAndDealPeriodicDamage(sim, target, 10, dot.OutcomeTick)
				},
			},
		})
	})

	// https://www.wowhead.com/classic/item=18671/baron-charrs-sceptre
	// Chance on hit: Blasts a target for 35 Fire damage.
	// 1 PPM assumed
	// Forever: Firebolt (13442) is 90 (wowsims/forever's client store). The item's entry states no rate.
	itemhelpers.CreateWeaponCoHProcDamageByRuleset(BaronCharrsSceptre, "Baron Charr's Sceptre", 1.0, 13442, core.SpellSchoolFire,
		[2]float64{35, 0}, [2]float64{90, 0}, 0, core.DefenseTypeMagic)

	// https://www.wowhead.com/classic/item=14541/barovian-family-sword
	// Chance on hit: Deals 30 Shadow damage every 3 sec for 15 sec. All damage done is then transferred to the caster.
	// TODO: Proc rate assumed and needs testing
	// EV-0179: under Forever it procs 1.9 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcSpellByRuleset(BarovianFamilySword, "Barovian Family Sword", 0.5, 1.9, func(character *core.Character) *core.Spell {
		actionID := core.ActionID{SpellID: 18652}

		// Keep track of damage taken by each enemy
		enemyDamageTaken := map[int32]float64{}
		for _, target := range character.Env.Encounter.TargetUnits {
			enemyDamageTaken[target.UnitIndex] = 0
		}

		healthMetrics := character.NewHealthMetrics(actionID)

		// EV-0179: under Forever each tick heals the wearer through Siphon Health (18653) for the
		// 49 the drain's row states, whatever the tick dealt, and the heal crits on its own roll
		// (wowsims/forever, Warcraft Logs). Classic heals what the drain dealt when it ends.
		forever := character.Env.IsForever()
		var tickHeal *core.Spell
		if forever {
			tickHeal = character.RegisterSpell(core.SpellConfig{
				ActionID:         core.ActionID{SpellID: 18653},
				SpellSchool:      core.SpellSchoolShadow,
				DefenseType:      core.DefenseTypeMagic,
				ProcMask:         core.ProcMaskSpellHealing,
				Flags:            core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell | core.SpellFlagHelpful,
				DamageMultiplier: 1,
				ThreatMultiplier: 1,
				ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
					spell.CalcAndDealHealing(sim, target, BarovianFamilySwordForeverTickHeal, spell.OutcomeHealingCrit)
				},
			})
		}

		spell := character.RegisterSpell(core.SpellConfig{
			ActionID:    actionID,
			SpellSchool: core.SpellSchoolShadow,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagPureDot,

			Dot: core.DotConfig{
				NumberOfTicks: 5,
				TickLength:    time.Second * 3,
				Aura: core.Aura{
					Label: "Siphon Health (Barovian Family Sword)",
				},
				OnSnapshot: func(_ *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
					enemyDamageTaken[target.UnitIndex] = 0
					dot.Snapshot(target, 30, isRollover)
				},
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					result := dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
					enemyDamageTaken[target.UnitIndex] += result.Damage
					if forever {
						tickHeal.Cast(sim, &character.Unit)
					}
				},
			},

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				enemyDamageTaken[target.UnitIndex] = 0
				spell.Dot(target).Apply(sim)
			},
		})

		// The healing is applied at the end of the DoT and can crit according to old comments
		for _, dot := range spell.Dots() {
			if dot != nil && !forever {
				unit := dot.Unit
				dot.ApplyOnExpire(func(aura *core.Aura, sim *core.Simulation) {
					// TODO: This may not be quite correct but it's close enough
					result := spell.CalcDamage(sim, unit, enemyDamageTaken[unit.UnitIndex], spell.OutcomeHealingCrit)
					character.GainHealth(sim, result.Damage, healthMetrics)
				})
			}
		}

		return spell
	})

	// https://www.wowhead.com/classic/item=13204/bashguuder
	// Chance on hit: Punctures target's armor lowering it by 200. Can be applied up to 3 times.
	// 2 PPM from Armaments Discord - same proc as Rivenspike
	// EV-0136: under Forever it procs 3 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcSpellByRuleset(Bashguuder, "Bashguuder", 2.0, 3, func(character *core.Character) *core.Spell {
		punctureArmorAuras := character.NewEnemyAuraArray(PunctureArmorAura)

		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 17315},
			SpellSchool:      core.SpellSchoolPhysical,
			DefenseType:      core.DefenseTypeMelee,
			ProcMask:         core.ProcMaskEmpty,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				// EV-0152: under Forever Puncture Armor rolls the melee hit table and fails on a
				// miss, a dodge or a parry (wowsims/forever, Warcraft Logs).
				if character.Env.IsForever() && !spell.CalcOutcome(sim, target, spell.OutcomeMeleeSpecialHit).Landed() {
					return
				}
				activateAura := punctureArmorAuras.Get(target)
				activateAura.Activate(sim)

				if activateAura.IsActive() {
					activateAura.AddStack(sim)
				}
			},
		})
	})

	// https://www.wowhead.com/classic/item=228606/blackblade-of-shahram
	// Chance on hit: Summons the infernal spirit of Shahram.
	// Summons an NPC "Shahram" who has an equal chance to cast one of 6 spells:
	// Curse of Shahram: -50% movement speed and -25% attack speed on all enemies within 10 yards of Shahram for 10 seconds.
	// Might of Shahram: 5-second stun on all enemies within 10 yards of Shahram.
	// Fist of Shahram: +30% Melee Attack Speed for all party members within 30 yards of Shahram for 8 seconds.
	// Blessing of Shahram: Restores 50 health and mana every 5 seconds for all party members within 30 yards of Shahram for 20 seconds. The Healing portion of this effect scales at 100% of self-healing buffs such as Amplify Magic.
	// Will of Shahram: +50 all stats for yourself for 20 seconds.
	// Flames of Shahram: Deals 100-150 Fire damage to all enemies within 10 yards of Shahram. Damage scales at 100% with +spelldmg debuffs placed on enemies such as Flame Buffet.
	//
	// Implementing this without the guardian as it seems to just cast a spell and depart and guardians are expensive
	// All spells use ProcMaskEmpty because they're not actually cast by the player
	core.NewItemEffect(BlackbladeOfShahram, func(agent core.Agent) {
		character := agent.GetCharacter()

		curseOfShahramAuras := character.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
			aura := target.GetOrRegisterAura(core.Aura{
				ActionID: core.ActionID{SpellID: 16597},
				Label:    "Curse of Shahram",
				Duration: time.Second * 10,
				OnGain: func(aura *core.Aura, sim *core.Simulation) {
					aura.Unit.MultiplyAttackSpeed(sim, 1/1.25)
				},
				OnExpire: func(aura *core.Aura, sim *core.Simulation) {
					aura.Unit.MultiplyAttackSpeed(sim, 1.25)
				},
			})
			core.AtkSpeedReductionEffect(aura, 1.25)
			return aura
		})

		// Under Forever the Curse goes to every enemy near Shahram (2.35 a cast over 278 casts), each with
		// Shahram's own miss as the Flames' below (shahramOutcome; user ruling 2027-01-02, two checks of
		// Forever's Warcraft Logs: 46 of 222 missed at level 63, 9 of 391 at 60 to 62, whatever the
		// wearer's hit). Before, it took the proc's target alone and never missed; wowsims/forever takes
		// every enemy and rolls the wearer's hit.
		curseOfShahram := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 16597},
			SpellSchool: core.SpellSchoolArcane,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				if !sim.IsForever() {
					curseOfShahramAuras.Get(target).Activate(sim)
					return
				}
				for _, aoeTarget := range sim.Encounter.ActiveTargetUnits {
					if result := spell.CalcAndDealOutcome(sim, aoeTarget, shahramOutcome(spell, 0)); result.Landed() {
						curseOfShahramAuras.Get(aoeTarget).Activate(sim)
					}
				}
			},
		})

		mightOfShahramAuras := character.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
			return target.GetOrRegisterAura(core.Aura{
				ActionID: core.ActionID{SpellID: 16600},
				Label:    "Might of Shahram",
				Duration: time.Second * 5,
				OnGain: func(aura *core.Aura, sim *core.Simulation) {
					aura.Unit.PseudoStats.Stunned = true
				},
				OnExpire: func(aura *core.Aura, sim *core.Simulation) {
					aura.Unit.PseudoStats.Stunned = false
				},
			})
		})

		mightOfShahram := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 16600},
			SpellSchool: core.SpellSchoolArcane,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				for _, aoeTarget := range sim.Encounter.ActiveTargetUnits {
					// A raid boss is stun immune under Forever (EV-0088, as the explosives' stuns in
					// consumes.go): the stun misses it, so it keeps its dodge, parry and block.
					if aoeTarget.StunImmune && sim.IsForever() {
						continue
					}
					mightOfShahramAuras.Get(aoeTarget).Activate(sim)
				}
			},
		})

		// This isn't explicit in-game but using a safe value that will likely never be hit
		numFistOfShahramAuras := 8
		fistOfShahramAuras := []*core.Aura{}
		for i := 0; i < numFistOfShahramAuras; i++ {
			fistOfShahramAuras = append(fistOfShahramAuras, character.RegisterAura(core.Aura{
				ActionID: core.ActionID{SpellID: 16601},
				Label:    fmt.Sprintf("Fist of Shahram (%d)", i),
				Duration: time.Second * 8,
			}).AttachMultiplyAttackSpeed(&character.Unit, 1.3))
		}

		fistOfShahram := character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 16601},
			SpellSchool: core.SpellSchoolArcane,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				for i := 0; i < numFistOfShahramAuras; i++ {
					if aura := fistOfShahramAuras[i]; !aura.IsActive() {
						aura.Activate(sim)
						break
					}
				}
			},
		})

		blessingOfShahramManaMetrics := character.NewPartyManaMetrics(core.ActionID{SpellID: 16599})
		blessingOfShahram := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 16599},
			SpellSchool: core.SpellSchoolArcane,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagIgnoreAttackerModifiers | core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,

			Hot: core.DotConfig{
				Aura: core.Aura{
					Label: "Blessing of Shahram",
				},
				NumberOfTicks: 4,
				TickLength:    time.Second * 5,
				OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, _ bool) {
					dot.SnapshotBaseDamage = 50
				},
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.CalcAndDealPeriodicSnapshotHealing(sim, target, dot.OutcomeTick)
					if target.HasManaBar() {
						target.AddMana(sim, 50, blessingOfShahramManaMetrics[target.UnitIndex])
					}
				},
			},

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				for _, agent := range character.Party.PlayersAndPets {
					spell.Hot(&agent.GetCharacter().Unit).Apply(sim)
				}
			},
		})

		// This isn't explicit in-game but using a safe value that will likely never be hit
		numWillOfShahramAuras := 8
		willOfShahramAuras := []*core.Aura{}
		willOfShahramStats := stats.Stats{
			stats.Agility:   50,
			stats.Intellect: 50,
			stats.Stamina:   50,
			stats.Spirit:    50,
			stats.Strength:  50,
		}

		for i := 0; i < numWillOfShahramAuras; i++ {
			willOfShahramAuras = append(willOfShahramAuras, character.GetOrRegisterAura(core.Aura{
				ActionID: core.ActionID{SpellID: 16598},
				Label:    fmt.Sprintf("Will of Shahram (%d)", i),
				Duration: time.Second * 20,
				OnGain: func(aura *core.Aura, sim *core.Simulation) {
					character.AddStatsDynamic(sim, willOfShahramStats)
				},
				OnExpire: func(aura *core.Aura, sim *core.Simulation) {
					character.AddStatsDynamic(sim, willOfShahramStats.Invert())
				},
			}))
		}

		willOfShahram := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 16598},
			SpellSchool: core.SpellSchoolArcane,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				for i := 0; i < numWillOfShahramAuras; i++ {
					if aura := willOfShahramAuras[i]; !aura.IsActive() {
						aura.Activate(sim)
						break
					}
				}
			},
		})

		// Under Forever Shahram itself casts the Flames: 90 to 160 damage, with the creature's own miss
		// (shahramMissChance) and 5% crit for 1.5 times, nothing of the wearer's (user ruling 2027-01-02,
		// two checks of Forever's Warcraft Logs, 47 wearers in 43 reports: 221 of 1,307 missed at level
		// 63 whatever the wearer's hit). Before, 90 flat that never missed, on the wearer's crit;
		// wowsims/forever rolls the wearer's hit and crit.
		flamesOfShahram := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 16596},
			SpellSchool: core.SpellSchoolFire,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagIgnoreAttackerModifiers | core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				for _, aoeTarget := range sim.Encounter.ActiveTargetUnits {
					if sim.IsForever() {
						spell.CalcAndDealDamage(sim, aoeTarget, sim.Roll(90, 160), shahramOutcome(spell, shahramCritChance))
						continue
					}
					spell.CalcAndDealDamage(sim, aoeTarget, 90, spell.OutcomeMagicCrit)
				}
			},
		})

		castableSpells := []*core.Spell{curseOfShahram, mightOfShahram, fistOfShahram, blessingOfShahram, willOfShahram, flamesOfShahram}
		forever := character.Env.IsForever()
		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:              "Summon Shahram",
			Callback:          core.CallbackOnSpellHitDealt,
			Outcome:           core.OutcomeLanded,
			ProcMask:          core.ProcMaskMelee,
			SpellFlagsExclude: core.SpellFlagSuppressWeaponProcs,
			PPM:               1,
			Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if forever {
					castableSpells[ShahramForeverSpell(sim.RandomFloat("Damage Roll"))].Cast(sim, result.Target)
					return
				}
				spellIdx := int32(sim.RandomFloat("Damage Roll") * 6)
				castableSpells[spellIdx].Cast(sim, result.Target)
			},
		})
	})

	// https://www.wowhead.com/classic/item=12583/blackhand-doomsaw
	// Chance on hit: Wounds the target for 324 to 540 damage.
	// TODO: Proc rate based on the original item
	// EV-0178: under Forever it procs once a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponCoHProcByRuleset(BlackhandDoomsaw, "Blackhand Doomsaw", core.SpellSchoolPhysical,
		itemhelpers.WeaponProc{PPM: 0.4, SpellID: 16549, DmgMin: 324, DmgRange: 216},
		itemhelpers.WeaponProc{PPM: 1, SpellID: 16549, DmgMin: 324, DmgRange: 216},
		0, core.DefenseTypeMelee)

	// https://www.wowhead.com/classic/item=17780/blade-of-eternal-darkness
	// Equip: Chance on landing a damaging spell to deal 100 Shadow damage and restore 100 mana to you. (Proc chance: 10%)
	core.NewItemEffect(BladeOfEternalDarkness, func(agent core.Agent) {
		character := agent.GetCharacter()

		actionID := core.ActionID{SpellID: 27860}
		manaMetrics := character.NewManaMetrics(actionID)

		if character.Env.IsForever() {
			// EV-0025: under Forever every harmful spell that lands rolls it, damage or not, at 1.8
			// procs a minute on the cast time of the cast that launched it, at least 1.5 s. Ticks,
			// Ignite, wand shots and spells fired as a proc never roll (wowsims/forever, Warcraft
			// Logs). Engulfing Shadows (27860) deals the row's 112 Shadow on the spell table, and
			// EV-0108: its 104 mana comes with every proc, whether the damage lands or is resisted.
			procSpell := character.RegisterSpell(core.SpellConfig{
				ActionID:         actionID,
				SpellSchool:      core.SpellSchoolShadow,
				DefenseType:      core.DefenseTypeMagic,
				ProcMask:         core.ProcMaskSpellDamageProc,
				Flags:            core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,
				DamageMultiplier: 1,
				ThreatMultiplier: 1,
				ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
					spell.CalcAndDealDamage(sim, target, 112, spell.OutcomeMagicHitAndCrit)
					character.AddMana(sim, 104, manaMetrics)
				},
			})
			core.MakePermanent(character.RegisterAura(core.Aura{
				Label: "Engulfing Shadows",
				OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
					if !result.Landed() || !spell.ProcMask.Matches(core.ProcMaskSpellDamage) ||
						spell.ProcMask.Matches(core.ProcMaskProc|core.ProcMaskSpellDamageProc) ||
						spell.Flags.Matches(core.SpellFlagPassiveSpell) || spell == procSpell {
						return
					}
					if sim.Proc(BladeOfEternalDarknessChance(spell.CurCast.CastTime), "Engulfing Shadows") {
						procSpell.Cast(sim, result.Target)
					}
				},
			}))
			return
		}

		procSpell := character.RegisterSpell(core.SpellConfig{
			ActionID:    actionID,
			SpellSchool: core.SpellSchoolShadow,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.CalcAndDealDamage(sim, target, 100, spell.OutcomeAlwaysHit)
				character.AddMana(sim, 100, manaMetrics)
			},
		})

		handler := func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Damage > 0 {
				procSpell.Cast(sim, character.CurrentTarget)
			}
		}

		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:       "Engulfing Shadows",
			Callback:   core.CallbackOnSpellHitDealt,
			ProcMask:   core.ProcMaskSpellDamage,
			ProcChance: .10,
			Handler:    handler,
		})
	})

	// https://www.wowhead.com/forever/item=2801/blade-of-hanna
	// Forever: Equip: Each melee hit grants you a stack of Improving Form. At 30 stacks perfect your
	// form, inflicting 490 Physical damage to your current target and increasing all your stats by 20
	// for 20 sec. Improving Form (1325535) adds a stack of 1325509 on each landed auto attack; at the
	// 30 its second effect names, Perfected Form (1325508) strikes on the melee table, gives the
	// stats and takes the stacks (wowsims/forever's client store). No row states a cooldown. The
	// Classic sword has stats and no effect.
	core.NewItemEffect(BladeOfHanna, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}

		perfectedFormAura := character.NewTemporaryStatsAura("Perfected Form", core.ActionID{SpellID: 1325508}, stats.Stats{
			stats.Strength:  20,
			stats.Agility:   20,
			stats.Stamina:   20,
			stats.Intellect: 20,
			stats.Spirit:    20,
		}, time.Second*20)

		perfectedForm := character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 1325508},
			SpellSchool: core.SpellSchoolPhysical,
			DefenseType: core.DefenseTypeMelee,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.CalcAndDealDamage(sim, target, 490, spell.OutcomeMeleeSpecialHitAndCrit)
				perfectedFormAura.Activate(sim)
			},
		})

		improvingForm := character.RegisterAura(core.Aura{
			Label:     "Improving Form",
			ActionID:  core.ActionID{SpellID: 1325509},
			Duration:  core.NeverExpires,
			MaxStacks: 30,
		})

		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:     "Blade of Hanna",
			Callback: core.CallbackOnSpellHitDealt,
			ProcMask: core.ProcMaskMeleeWhiteHit,
			Outcome:  core.OutcomeLanded,
			Handler: func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
				improvingForm.Activate(sim)
				improvingForm.AddStack(sim)
				if improvingForm.GetStacks() >= improvingForm.MaxStacks {
					improvingForm.Deactivate(sim)
					perfectedForm.Cast(sim, result.Target)
				}
			},
		})
	})

	// https://www.wowhead.com/classic/item=12777/blazing-rapier
	// Chance on hit: Burns the enemy for 100 damage over 30 sec.
	// 1 PPM Assumed
	// Forever: Blaze (16898) burns for 20 every 3 sec, 200 over 30 sec, at 1 PPM (wowsims/forever's
	// client store and db.json).
	itemhelpers.CreateWeaponProcSpell(BlazingRapier, "Blazing Rapier", 1.0, func(character *core.Character) *core.Spell {
		tickDamage := core.TernaryFloat64(character.Env.IsForever(), 20, 10)
		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 16898},
			SpellSchool:      core.SpellSchoolFire,
			DefenseType:      core.DefenseTypeMagic,
			ProcMask:         core.ProcMaskEmpty,
			Flags:            core.SpellFlagPureDot,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				result := spell.CalcAndDealOutcome(sim, target, spell.OutcomeMeleeSpecialHit)
				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
			},
			Dot: core.DotConfig{
				NumberOfTicks: 10,
				TickLength:    time.Second * 3,
				Aura: core.Aura{
					Label: "Blaze",
				},
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.Spell.CalcAndDealPeriodicDamage(sim, target, tickDamage, dot.OutcomeTick)
				},
			},
		})
	})

	// https://www.wowhead.com/classic/item=11744/bloodfist
	// Chance on hit: Wounds the target for 20 damage.
	// 4 PPM from Armaments Discord
	// EV-0003: under Forever it procs 3.2 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponCoHProcByRuleset(Bloodfist, "Bloodfist", core.SpellSchoolPhysical,
		itemhelpers.WeaponProc{PPM: 4, SpellID: 16433, DmgMin: 20, DmgRange: 0},
		itemhelpers.WeaponProc{PPM: 3.2, SpellID: 16433, DmgMin: 20, DmgRange: 0},
		0, core.DefenseTypeMelee)

	// https://www.wowhead.com/classic/item=9511/bloodletter-scalpel
	itemhelpers.CreateWeaponCoHProcDamage(BloodletterScalpel, "Bloodletter Scalpel", 1.0, 18081, core.SpellSchoolPhysical, 60, 10, 0, core.DefenseTypeMelee)

	// https://www.wowhead.com/classic/item=809/bloodrazor
	itemhelpers.CreateWeaponProcSpell(Bloodrazor, "Bloodrazor", 1.0, func(character *core.Character) *core.Spell {
		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 17504},
			SpellSchool:      core.SpellSchoolPhysical,
			DefenseType:      core.DefenseTypeMelee,
			ProcMask:         core.ProcMaskEmpty,
			Flags:            core.SpellFlagPureDot,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				result := spell.CalcAndDealOutcome(sim, target, spell.OutcomeMeleeSpecialHit)
				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
			},
			Dot: core.DotConfig{
				NumberOfTicks: 10,
				TickLength:    time.Second * 3,
				Aura: core.Aura{
					Label: "Rend (Bloodrazor)",
				},
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.Spell.CalcAndDealPeriodicDamage(sim, target, 12, dot.OutcomeTick)
				},
			},
		})
	})

	// https://www.wowhead.com/classic/item=12795/blood-talon
	// Chance on hit: Wounds the target causing them to bleed for 100 damage over 30 sec.
	// Assumed 1 PPM
	itemhelpers.CreateWeaponProcSpell(BloodTalon, "Blood Talon", 1.0, func(character *core.Character) *core.Spell {
		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 13318},
			SpellSchool:      core.SpellSchoolPhysical,
			DefenseType:      core.DefenseTypeMelee,
			ProcMask:         core.ProcMaskEmpty,
			Flags:            core.SpellFlagPureDot,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				result := spell.CalcAndDealOutcome(sim, target, spell.OutcomeMeleeSpecialHit)
				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
			},
			Dot: core.DotConfig{
				NumberOfTicks: 10,
				TickLength:    time.Second * 3,
				Aura: core.Aura{
					Label: "Rend (Blood Talon)",
				},
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.Spell.CalcAndDealPeriodicDamage(sim, target, 10, dot.OutcomeTick)
				},
			},
		})
	})

	// https://www.wowhead.com/classic/item=14487/bonechill-hammer
	// Chance on hit: Blasts a target for 90 Frost damage.
	// 1 PPM from Armaments Discord. Forever's Frost Blast (18276) deals 105 (client 1.60.1.71037).
	// EV-0136: under Forever it procs 1.95 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponCoHProcByRuleset(BonechillHammer, "Bonechill Hammer", core.SpellSchoolFrost,
		itemhelpers.WeaponProc{PPM: 1.0, SpellID: 18276, DmgMin: 90, DmgRange: 0},
		itemhelpers.WeaponProc{PPM: 1.95, SpellID: 18276, DmgMin: 105, DmgRange: 0},
		0, core.DefenseTypeMagic)

	// https://www.wowhead.com/classic/item=17076/bonereavers-edge
	// Chance on hit: Your attacks ignore 700 of your enemies' armor for 10 sec. This effect stacks up to 3 times.
	itemhelpers.CreateWeaponProcSpell(BonereaversEdge, "Bonereaver's Edge", 2.0, func(character *core.Character) *core.Spell {
		actionID := core.ActionID{SpellID: 21153}
		buffAura := character.RegisterAura(core.Aura{
			ActionID:  actionID,
			Label:     "Bonereaver's Edge",
			Duration:  time.Second * 10,
			MaxStacks: 3,
			OnStacksChange: func(aura *core.Aura, sim *core.Simulation, oldStacks, newStacks int32) {
				for _, target := range sim.Encounter.ActiveTargetUnits {
					target.AddStatDynamic(sim, stats.Armor, 700*float64(oldStacks))
					target.AddStatDynamic(sim, stats.Armor, -700*float64(newStacks))
				}
			},
		})
		return character.RegisterSpell(core.SpellConfig{
			ActionID:    actionID,
			SpellSchool: core.SpellSchoolShadow,
			ProcMask:    core.ProcMaskEmpty,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				buffAura.Activate(sim)
				buffAura.AddStack(sim)
			},
		})
	})

	// https://www.wowhead.com/classic/item=2825/bow-of-searing-arrows
	// Equip: Chance to strike your ranged target with a Searing Arrow for 18 to 26 Fire damage.
	// Forever: Searing Arrow (29638) is 28 with variance 0.364, 23 to 33 (wowsims/forever's client store).
	// EV-0136: under Forever it procs 4.9 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcSpellByRuleset(BowOfSearingArrows, "Bow of Searing Arrows", 3.35, 4.9, func(character *core.Character) *core.Spell {
		minDamage, maxDamage := 18.0, 26.0
		if character.Env.IsForever() {
			minDamage, maxDamage = 23, 33
		}
		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 29638},
			SpellSchool: core.SpellSchoolFire,
			DefenseType: core.DefenseTypeRanged,
			CastType:    itemhelpers.ProcCastType(character, core.DefenseTypeRanged),
			ProcMask:    core.ProcMaskEmpty,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				dmg := sim.Roll(minDamage, maxDamage)
				spell.CalcAndDealDamage(sim, target, dmg, spell.OutcomeRangedCritOnly)
			},
		})
	})

	// https://www.wowhead.com/forever/item=1263/brain-hacker
	// Forever: Chance on hit: Brain Hacker (17148) deals 250 Physical with variance 0.4 and makes
	// the target's spells take 30% longer to cast for 30 sec (client 1.60.1.70959 SpellEffect: a
	// school damage effect and aura 65). It is on the melee table (DefenseType 2). It rolls 200 to
	// 300, the tooltip's range (half the variance either side): 58 procs on Forever's Warcraft Logs
	// (2026-12-21, 5 Enhancement shamans) read 201 to 296 before mitigation, none outside it. We
	// rolled 150 to 350 before, the whole variance either side, as Gut Ripper's Wound still does.
	// The client's proc chance reads the 101 placeholder.
	//
	// The slower casting is on the target, so it does nothing for our damage. Classic's
	// Brain Hacker (200 damage and -25 Intellect) has no proc here.
	// EV-0132: under Forever it procs 0.95 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponCoHProcByRuleset(BrainHacker, "Brain Hacker", core.SpellSchoolPhysical,
		itemhelpers.WeaponProc{},
		itemhelpers.WeaponProc{PPM: 0.95, SpellID: 17148, DmgMin: 200, DmgRange: 100},
		0, core.DefenseTypeMelee)

	// https://www.wowhead.com/classic/item=13148/chillpike
	// Chance on hit: Blasts a target for 160 to 250 Frost damage.
	// TODO: Proc rate assumed and needs testing
	itemhelpers.CreateWeaponCoHProcDamage(Chillpike, "Chillpike", 1.0, 19260, core.SpellSchoolFrost, 160, 90, 0, core.DefenseTypeMagic)

	// https://www.wowhead.com/classic/item=10761/coldrage-dagger
	// Chance on hit: Launches a bolt of frost at the enemy causing 20 to 30 Frost damage and slowing movement speed by 50% for 5 sec.
	// 2.2 PPM from Armaments Discord
	// EV-0136: under Forever it procs 2.95 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponCoHProcByRuleset(ColdrageDagger, "Coldrage Dagger", core.SpellSchoolFrost,
		itemhelpers.WeaponProc{PPM: 2.2, SpellID: 13439, DmgMin: 20, DmgRange: 10},
		itemhelpers.WeaponProc{PPM: 2.95, SpellID: 13439, DmgMin: 20, DmgRange: 10},
		0, core.DefenseTypeMagic)

	// https://www.wowhead.com/classic/item=13984/darrowspike
	// Chance on hit: Blasts a target for 90 Frost damage.
	// 1 PPM from Armaments Discord
	// EV-0136: under Forever it procs 2 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponCoHProcByRuleset(Darrowspike, "Darrowspike", core.SpellSchoolFrost,
		itemhelpers.WeaponProc{PPM: 1.0, SpellID: 18276, DmgMin: 90, DmgRange: 0},
		itemhelpers.WeaponProc{PPM: 2, SpellID: 18276, DmgMin: 90, DmgRange: 0},
		0, core.DefenseTypeMagic)

	// https://www.wowhead.com/classic/item=17068/deathbringer
	// Chance on hit: Sends a shadowy bolt at the enemy causing 110 to 140 Shadow damage.
	//
	// Forever: its chance on hit is 1305398, 140 Shadow with variance 0.5, 105 to 175 (client
	// 1.60.1.70790 SpellEffect, and the Forever tooltip), at 2 procs a minute (user ruling
	// 2026-12-27): our count of 6 wearers on Forever's Warcraft Logs reads 1.93 [1.81, 2.14] (464
	// procs), and wowsims/forever's EV-0292 reads 1.988 over 118 wearers. It was 1.
	itemhelpers.CreateWeaponCoHProcByRuleset(Deathbringer, "Deathbringer", core.SpellSchoolShadow,
		itemhelpers.WeaponProc{PPM: 1, SpellID: 18138, DmgMin: 110, DmgRange: 30},
		itemhelpers.WeaponProc{PPM: 2, SpellID: 1305398, DmgMin: 105, DmgRange: 70},
		0, core.DefenseTypeMagic)

	// https://www.wowhead.com/classic/item=647/destiny
	// Under Forever it procs 1 time a minute (user ruling 2026-12-27): our count of 14 wearers on
	// Forever's Warcraft Logs reads 0.98 (1,442 procs), in line with wowsims/forever's EV-0132. It
	// was 1.05.
	// Under Forever the buff lasts 12 sec: SpellMisc of 17152 has DurationIndex 29 (12 sec) in
	// clients 70938 and 71091, where Classic's is 10 sec, and Forever's tooltip says "for 12 sec"
	// (tools/dps_report/forever_tt_cache/forever/spell/17152.json).
	itemhelpers.CreateWeaponProcAuraByRuleset(Destiny, "Destiny", 1.0, 1.0, func(character *core.Character) *core.Aura {
		return character.RegisterAura(core.Aura{
			ActionID: core.ActionID{SpellID: 17152},
			Label:    "Destiny",
			Duration: core.Ternary(character.Env.IsForever(), time.Second*12, time.Second*10),
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				character.AddStatDynamic(sim, stats.Strength, 200)
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				character.AddStatDynamic(sim, stats.Strength, -200)
			},
		})
	})

	// https://www.wowhead.com/forever/item=13053/doombringer
	// Forever: Chance on hit: Shadow Bolt (18211), 231 with variance 0.609, 161 to 301, at 0.95 PPM
	// (user ruling 2026-12-27): our count of 3 wearers on Forever's Warcraft Logs reads 0.97 (160
	// procs), and wowsims/forever's EV-0318 has 0.95. It was 0.75, the rate the item's chance-on-hit
	// entry carried in their db.json. Not simulated under Classic.
	itemhelpers.CreateWeaponCoHProcByRuleset(Doombringer, "Doombringer", core.SpellSchoolShadow,
		itemhelpers.WeaponProc{},
		itemhelpers.WeaponProc{PPM: 0.95, SpellID: 18211, DmgMin: 161, DmgRange: 140},
		0, core.DefenseTypeMagic)

	// https://www.wowhead.com/classic/item=10847/dragons-call
	// Chance on hit: Calls forth an Emerald Dragon Whelp to protect you in battle for a short period of time.
	core.NewItemEffect(DragonsCall, func(agent core.Agent) {
		character := agent.GetCharacter()

		procMask := character.GetProcMaskForItem(DragonsCall)

		// EV-0021: under Forever it procs 4.5 times a minute behind a 45 s cooldown (wowsims/forever,
		// a level 57 combat log). Classic keeps 1 PPM with no cooldown.
		ppm, icd := 1.0, time.Duration(0) // Reported by armaments discord
		if character.Env.IsForever() {
			ppm, icd = DragonsCallForeverPPM, DragonsCallForeverICD
		}
		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:              "Emerald Dragon Whelp Proc",
			Callback:          core.CallbackOnSpellHitDealt,
			Outcome:           core.OutcomeLanded,
			ProcMask:          procMask,
			SpellFlagsExclude: core.SpellFlagSuppressEquipProcs,
			PPM:               ppm,
			ICD:               icd,
			Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				for _, petAgent := range character.PetAgents {
					if whelp, ok := petAgent.(*guardians.EmeraldDragonWhelp); ok {
						whelp.EnableWithTimeout(sim, whelp, time.Second*15)
						break
					}
				}
			},
		})
	})

	// https://www.wowhead.com/forever/item=14022/barov-peasant-caller
	// Use: Calls forth three Servants of Alexi Barov to fight for you for 15 sec. (6 Min Cooldown)
	// The servants and the numbers behind them are in guardians/barov_servant.go. The log doesn't
	// show whether the use shares a cooldown with other trinkets, so we don't give it one.
	barovPeasantCaller := func(agent core.Agent) {
		character := agent.GetCharacter()

		spell := character.RegisterSpell(core.SpellConfig{
			ActionID: core.ActionID{SpellID: 18307},
			Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,
			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 6,
				},
			},
			ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
				for _, petAgent := range character.PetAgents {
					if servant, ok := petAgent.(*guardians.BarovServant); ok {
						servant.EnableWithTimeout(sim, servant, time.Second*15)
					}
				}
			},
		})

		character.AddMajorCooldown(core.MajorCooldown{
			Type:  core.CooldownTypeDPS,
			Spell: spell,
		})
	}
	core.NewItemEffect(guardians.BarovPeasantCallerHorde, barovPeasantCaller)
	core.NewItemEffect(guardians.BarovPeasantCallerAlliance, barovPeasantCaller)

	// https://www.wowhead.com/forever/item=17067/ancient-cornerstone-grimoire
	// Use: Summons a Skeleton that will protect you for 1 min. (15 Min Cooldown)
	// Book of the Dead casts the same summon (17490). Under Forever only (user ruling 2026-12-30);
	// the skeleton and the log numbers behind it are in guardians/summoned_skeleton.go. The use is
	// instant and off the GCD. Its 60 sec cooldown on category 94 is shared only with uses we don't
	// model (Arcanite Dragonling), so it has none here.
	skeletonSummoner := func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() || !guardians.HoldsSkeletonSummoner(character) {
			return
		}

		spell := character.RegisterSpell(core.SpellConfig{
			ActionID: core.ActionID{ItemID: character.OffHand().ID},
			ProcMask: core.ProcMaskEmpty,
			Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,
			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 15,
				},
			},
			ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
				for _, petAgent := range character.PetAgents {
					if skeleton, ok := petAgent.(*guardians.SummonedSkeleton); ok {
						skeleton.EnableWithTimeout(sim, skeleton, time.Minute)
					}
				}
			},
		})

		character.AddMajorCooldown(core.MajorCooldown{
			Type:  core.CooldownTypeDPS,
			Spell: spell,
		})
	}
	core.NewItemEffect(guardians.AncientCornerstoneGrimoire, skeletonSummoner)
	core.NewItemEffect(guardians.BookOfTheDead, skeletonSummoner)

	// https://foreverchanges.pro/item/285292
	// Equip: +9 Attack Power Vs Humanoids. Forever build 70009 gave the Deadmines thrown
	// weapon this in place of a point of Agility.
	core.NewMobTypeAttackPowerEffect(DullSawblade, []proto.MobType{proto.MobType_MobTypeHumanoid}, 9)

	// https://foreverchanges.pro/item/287072
	// Equip: +8 Attack Power Vs Humanoids. A Forever thrown weapon, revealed 2026-11-05.
	core.NewMobTypeAttackPowerEffect(BladewhispersNamesake, []proto.MobType{proto.MobType_MobTypeHumanoid}, 8)

	// https://foreverchanges.pro/item/286590
	// Equip: +29 Attack Power Vs Humanoids. A Forever plate chest, revealed 2026-11-12 to 13 (client
	// 1.60.1.70938 tooltip); its +24 Attack Power and +14 crit rating are on the item.
	core.NewMobTypeAttackPowerEffect(SilithidQueensHusk, []proto.MobType{proto.MobType_MobTypeHumanoid}, 29)

	// https://foreverchanges.pro/item/286641
	// Equip: +25 Attack Power Vs Humanoids. A Forever two-handed axe, revealed 2026-11-16 (client
	// 1.60.1.70938 tooltip, Wowhead's Forever tooltip agrees); its +17 Attack Power is on the item.
	core.NewMobTypeAttackPowerEffect(CannibalsCleaver, []proto.MobType{proto.MobType_MobTypeHumanoid}, 25)

	// https://foreverchanges.pro/item/22336
	// Equip: +9 Spell Damage Vs Dragonkin. Forever's Draconian Aegis of the Legion, revealed
	// 2026-11-16 (client 1.60.1.70938 tooltip, Wowhead's Forever tooltip agrees). Classic's has no
	// such effect, and its +18 Spell Power is on the item (assets/db_inputs/forever_seen_in_game.json).
	core.NewMobTypeSpellPowerEffectForever(DraconianAegisOfTheLegion, []proto.MobType{proto.MobType_MobTypeDragonkin}, 0, 9)

	// https://www.wowhead.com/forever/item=279833/couriers-clasp
	// EV-0141: a Forever necklace whose +10 spell damage against Humanoids reaches every damage
	// spell and tick (wowsims/forever, combat logs of a Balance druid, an Elemental shaman and a
	// Protection paladin: +10.8 spell power read on Humanoids). Its +8 Spell Power is on the item.
	// Thorns, Retribution Aura and Seal of Fury, which take none of it in game, still do here.
	core.NewMobTypeSpellPowerEffectForever(CouriersClasp, []proto.MobType{proto.MobType_MobTypeHumanoid}, 0, 10)

	// https://www.wowhead.com/classic/item=19353/drake-talon-cleaver
	// Chance on hit: Delivers a fatal wound for 240 damage.
	// Original proc rate 1.0 increased to approximately 1.60 in SoD phase 5
	itemhelpers.CreateWeaponCoHProcDamage(DrakeTalonCleaver, "Drake Talon Cleaver", 1.0, 467167, core.SpellSchoolPhysical, 240, 0, 0.0, core.DefenseTypeMelee) // TBD confirm 1 ppm in SoD

	// https://www.wowhead.com/classic/item=19170/ebon-hand
	// Chance on hit: Sends a shadowy bolt at the enemy causing 125 to 275 Shadow damage.
	// TODO: Proc rate assumed and needs testing
	// Forever: Shadow Bolt (18211) is 231 with variance 0.609, 161 to 301, and the item's
	// chance-on-hit entry carries 0.4 PPM (wowsims/forever's client store and db.json).
	itemhelpers.CreateWeaponCoHProcByRuleset(EbonHand, "Ebon Hand", core.SpellSchoolShadow,
		itemhelpers.WeaponProc{PPM: 1.0, SpellID: 18211, DmgMin: 125, DmgRange: 150},
		itemhelpers.WeaponProc{PPM: 0.4, SpellID: 18211, DmgMin: 161, DmgRange: 140},
		0, core.DefenseTypeMagic)

	// https://www.wowhead.com/classic/item=14576/ebon-hilt-of-marduk
	// Chance on hit: Corrupts the target, causing 210 damage over 3 sec.
	// Forever (revealed Nov 11-12, 1.60.1.70888): the same spell 18656 deals 84 over 9 sec,
	// 28 every 3 sec (SpellEffect base points 28, period 3000 ms).
	// Classic's proc rate is assumed. EV-0234: under Forever it procs 1.95 times a minute, measured
	// 1.96 [1.84, 2.02] on 804 procs in 9,105 hits of 8 wearers (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcSpellByRuleset(EbonHiltOfMarduk, "Ebon Hilt of Marduk", 1.0, 1.95, func(character *core.Character) *core.Spell {
		tickLength, tickDamage := time.Second, 70.0
		if character.Env.IsForever() {
			tickLength, tickDamage = 3*time.Second, 28.0
		}
		return character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 18656},
			SpellSchool: core.SpellSchoolShadow,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagPureDot,

			Dot: core.DotConfig{
				Aura: core.Aura{
					Label: "Corruption (Ebon Hilt of Marduk)",
				},
				TickLength:    tickLength,
				NumberOfTicks: 3,

				OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
					dot.Snapshot(target, tickDamage, isRollover)
				},

				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
				},
			},

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.Dot(target).Apply(sim)
			},
		})
	})

	// https://www.wowhead.com/classicaitem=19100/electrified-dagger
	// Chance on hit: Blasts a target for 45 Nature damage.
	// 1.4 PPM from Armaments Discord - assumed same as horde Glacial Dagger
	// EV-0183: under Forever it procs 1.35 times a minute, 1.36 [1.27, 1.46] on 979 procs in
	// 24,050 hits of 15 wearers (wowsims/forever's count of 2026-11-13 to 11-26, Warcraft Logs).
	itemhelpers.CreateWeaponCoHProcByRuleset(ElectrifiedDagger, "Electrified Dagger", core.SpellSchoolNature,
		itemhelpers.WeaponProc{PPM: 1.4, SpellID: 23592, DmgMin: 45, DmgRange: 0},
		itemhelpers.WeaponProc{PPM: 1.35, SpellID: 23592, DmgMin: 45, DmgRange: 0},
		0, core.DefenseTypeMagic)

	// https://www.wowhead.com/classic/item=20578/emerald-dragonfang
	// Chance on hit: Blasts the enemy with acid for 87 to 105 Nature damage.
	// Chance on Hit Assumed: 1 PPM
	itemhelpers.CreateWeaponCoHProcDamage(EmeraldDragonfang, "Emerald Dragonfang", 1.0, 24993, core.SpellSchoolNature, 87, 18, 0, core.DefenseTypeMagic)

	// https://www.wowhead.com/classic/item=17112/empyrean-demolisher
	// Chance on hit: Increases your attack speed by 20% for 10 sec.
	itemhelpers.CreateWeaponProcAura(EmpyreanDemolisher, "Empyrean Demolisher", 1.0, func(character *core.Character) *core.Aura {
		return character.GetOrRegisterAura(core.Aura{
			Label:    "Empyrean Demolisher Haste Aura",
			ActionID: core.ActionID{SpellID: 21165},
			Duration: time.Second * 10,
		}).AttachMultiplyAttackSpeed(&character.Unit, 1.2)
	})

	// https://www.wowhead.com/classic/item=10696/enchanted-azsharite-felbane-sword
	// Equip: +33 Attack Power when fighting Demons. Forever's is 15 (client 1.60.1.71037
	// ItemSparse: stat 127 at share 13636, beside its 18 Attack Power at share 16363).
	core.NewMobTypeAttackPowerEffectForever(EnchantedAzshariteSword, []proto.MobType{proto.MobType_MobTypeDemon}, 33, 15)

	// https://www.wowhead.com/classic/item=18202/eskhandars-left-claw
	// Chance on hit: Slows enemy's movement by 60% and causes them to bleed for 150 damage over 30 sec.
	//
	// Forever: 2 procs a minute, rolled only by the claw's own (off hand) hits, and a bleed of 21 every
	// 1 sec for 5 sec (the Forever tooltip "105 damage over 5 sec"; user ruling 2026-12-26). Forever's
	// Warcraft Logs (20 wearers): 2.13 PPM on white swings, a lone 1.5 speed Shank procs it 5.6% of the
	// time (2 PPM gives 5.0%), main hand yellows 0 of 11,712; 677 of about 740 unrefreshed rakes ticked 5
	// times; a new rake restarts the duration; the strike is dodged or parried 4.5%; and the ticks crit
	// for double, 31.5% of 4,455 (OutcomeTick crits under Forever). wowsims/forever: 2 PPM (EV-0293,
	// 2.018 on 129 wearers) and 21 x 5 from the client row.
	itemhelpers.CreateWeaponProcSpellByRuleset(EskhandarsLeftClaw, "Eskhandar's Left Claw", 1.0, 2.0, func(character *core.Character) *core.Spell {
		tick, ticks, tickLength := 15.0, int32(10), time.Second*3
		if character.Env.IsForever() {
			tick, ticks, tickLength = 21.0, int32(5), time.Second
		}
		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 22639},
			SpellSchool: core.SpellSchoolPhysical,
			DefenseType: core.DefenseTypeMelee,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagPureDot,
			Dot: core.DotConfig{
				Aura: core.Aura{
					Label: "Eskhandar's Rake",
				},
				TickLength:    tickLength,
				NumberOfTicks: ticks,

				OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
					dot.Snapshot(target, tick, isRollover)
				},

				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
				},
			},
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				result := spell.CalcAndDealOutcome(sim, target, spell.OutcomeMeleeSpecialHit)
				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
			},
		})
	})

	// https://www.wowhead.com/classic/item=18203/eskhandars-right-claw
	// Chance on hit: Increases your attack speed by 30% for 5 sec.
	//
	// Forever: "Increases your Attack Speed by 10% for 6 sec" (the Forever tooltip, and 22640's bp
	// 10 in client 1.60.1.70790).
	itemhelpers.CreateWeaponProcAura(EskhandarsRightClaw, "Eskhandar's Right Claw", 1.0, func(character *core.Character) *core.Aura {
		haste, duration := 1.3, time.Second*5
		if character.Env.IsForever() {
			haste, duration = 1.1, time.Second*6
		}
		return character.GetOrRegisterAura(core.Aura{
			Label:    "Eskhandar's Rage",
			ActionID: core.ActionID{SpellID: 22640},
			Duration: duration,
		}).AttachMultiplyAttackSpeed(&character.Unit, haste)
	})

	// https://www.wowhead.com/classic/item=13218/fang-of-the-crystal-spider
	// Chance on hit: Slows target enemy's casting speed and increases the time between melee and ranged attacks by 10% for 10 sec.
	// TODO: Proc rate assumed and needs testing
	core.NewItemEffect(FangOfTheCrystalSpider, func(agent core.Agent) {
		character := agent.GetCharacter()

		debuffAuras := character.NewEnemyAuraArray(func(unit *core.Unit) *core.Aura {
			aura := unit.GetOrRegisterAura(core.Aura{
				ActionID: core.ActionID{SpellID: 17331},
				Label:    "Fang of the Crystal Spider",
				Duration: time.Second * 10,
			})
			core.AtkSpeedReductionEffect(aura, 1.10)
			return aura
		})

		procMask := character.GetProcMaskForItem(FangOfTheCrystalSpider)
		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:              "Fang of the Crystal Spider Trigger",
			Callback:          core.CallbackOnSpellHitDealt,
			Outcome:           core.OutcomeLanded,
			ProcMask:          procMask,
			SpellFlagsExclude: core.SpellFlagSuppressWeaponProcs,
			PPM:               1,
			Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				debuffAuras.Get(result.Target).Activate(sim)
			},
		})
	})

	// https://www.wowhead.com/classic/item=12590/felstriker
	// Chance on hit: All attacks are guaranteed to land and will be critical strikes for the next 3 sec.
	core.NewItemEffect(Felstriker, func(agent core.Agent) {
		character := agent.GetCharacter()

		effectAura := character.NewTemporaryStatsAura("Felstriker", core.ActionID{SpellID: 16551}, stats.Stats{stats.MeleeCrit: 100 * core.CritRatingPerCritChance, stats.MeleeHit: 100 * core.MeleeHitRatingPerHitChance}, time.Second*3)
		procMask := character.GetProcMaskForItem(Felstriker)
		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:              "Felstriker Trigger",
			Callback:          core.CallbackOnSpellHitDealt,
			Outcome:           core.OutcomeLanded,
			ProcMask:          procMask,
			SpellFlagsExclude: core.SpellFlagSuppressWeaponProcs,
			// EV-0136: 0.5 procs a minute under Forever, measured 0.52 [0.51, 0.53] on 10,971 procs in
			// 743,591 hits of 397 wearers (wowsims/forever's count of 2026-11-15 to 12-01).
			PPM: core.TernaryFloat64(character.Env.IsForever(), 0.5, 1),
			Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				effectAura.Activate(sim)
			},
		})
	})

	// https://www.wowhead.com/classic/item=18310/fiendish-machete
	// Equip: +36 Attack Power when fighting Elementals. Forever's is 18 (client 1.60.1.71037
	// ItemSparse: stat 126 at share 12857, the same as its 18 Attack Power).
	core.NewMobTypeAttackPowerEffectForever(FiendishMachete, []proto.MobType{proto.MobType_MobTypeElemental}, 36, 18)

	// https://www.wowhead.com/classic/item=870/fiery-war-axe
	// Forever: Fireball (18796) is 262 with variance 0.239, 231 to 293, and 20 every 2 sec for 6 sec
	// (wowsims/forever's client store).
	// EV-0136: under Forever it procs 0.9 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcSpellByRuleset(FieryWarAxe, "Fiery War Axe", 1.0, 0.9, func(character *core.Character) *core.Spell {
		minDamage, maxDamage, tickDamage := 155.0, 197.0, 8.0
		if character.Env.IsForever() {
			minDamage, maxDamage, tickDamage = 231, 293, 20
		}
		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 18796},
			SpellSchool: core.SpellSchoolFire,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			Dot: core.DotConfig{
				Aura: core.Aura{
					Label: "Fiery War Axe Fireball",
				},
				TickLength:    2 * time.Second,
				NumberOfTicks: 3,

				OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
					dot.Snapshot(target, tickDamage, isRollover)
				},

				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
				},
			},

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				dmg := sim.Roll(minDamage, maxDamage)
				result := spell.CalcAndDealDamage(sim, target, dmg, spell.OutcomeMagicHitAndCrit)
				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
			},
		})
	})

	// EV-0136: under Forever it procs 2.05 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcSpellByRuleset(Firebreather, "Firebreather", 1.0, 2.05, func(character *core.Character) *core.Spell {
		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 16413},
			SpellSchool:      core.SpellSchoolFire,
			DefenseType:      core.DefenseTypeMagic,
			ProcMask:         core.ProcMaskEmpty,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				result := spell.CalcAndDealDamage(sim, target, 70, spell.OutcomeMagicHitAndCrit)
				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
			},
			Dot: core.DotConfig{
				NumberOfTicks: 3,
				TickLength:    time.Second * 2,
				Aura: core.Aura{
					Label: "Fireball",
				},
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.Spell.CalcAndDealPeriodicDamage(sim, target, 3, dot.OutcomeTick)
				},
			},
		})
	})

	// https://www.wowhead.com/classic/item=11809/flame-wrath
	// Chance on hit: Envelops the caster with a Fire shield for 15 sec and shoots a ring of fire dealing 130 to 170 damage to all nearby enemies.
	// Estimated based on data from WoW Armaments Discord
	// EV-0136: under Forever it procs 1.9 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcSpellByRuleset(FlameWrath, "Flame Wrath", 1.0, 1.9, func(character *core.Character) *core.Spell {
		forever := character.Env.IsForever()
		shieldActionID := core.ActionID{SpellID: 461152}
		shieldSpell := character.RegisterSpell(core.SpellConfig{
			ActionID:         shieldActionID,
			SpellSchool:      core.SpellSchoolFire,
			DefenseType:      core.DefenseTypeMagic,
			ProcMask:         core.ProcMaskEmpty,
			Flags:            core.SpellFlagNoPartialResist, // Forever's damage shields are never partially resisted (wowsims/forever 78adad9607).
			BonusCoefficient: 1,                             // Only the shield portion has scaling
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.CalcAndDealDamage(sim, target, 10, spell.OutcomeAlwaysHit)
			},
		})
		shieldAura := character.RegisterAura(core.Aura{
			ActionID: shieldActionID,
			Label:    "Flame Wrath",
			Duration: time.Second * 15,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				aura.Unit.AddStatDynamic(sim, stats.FireResistance, 30)
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				aura.Unit.AddStatDynamic(sim, stats.FireResistance, -30)
			},
			// Damage the wearer deals to itself (a warrior's self-damage, say) doesn't reflect, or
			// the shield would hit the wearer and set itself off again without end.
			OnSpellHitTaken: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if result.Landed() && spell.Unit != aura.Unit && spell != shieldSpell {
					shieldSpell.Cast(sim, spell.Unit)
				}
			},
		})
		return character.RegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 461151},
			SpellSchool:      core.SpellSchoolFire,
			DefenseType:      core.DefenseTypeMagic,
			ProcMask:         core.ProcMaskEmpty,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				shieldAura.Activate(sim)

				// EV-0151: under Forever the ring (16559) deals the row's 154 with variance 0.267,
				// 133.5 to 174.5, with no spell power, and crits at the wearer's spell crit
				// (wowsims/forever, Warcraft Logs).
				if forever {
					for _, aoeTarget := range sim.Encounter.ActiveTargetUnits {
						spell.CalcAndDealDamage(sim, aoeTarget, sim.Roll(FlameWrathForeverMin, FlameWrathForeverMax), spell.OutcomeMagicHitAndCrit)
					}
					return
				}
				for _, aoeTarget := range sim.Encounter.ActiveTargetUnits {
					spell.CalcAndDealDamage(sim, aoeTarget, sim.Roll(130, 170), spell.OutcomeMagicHit)
				}
			},
		})
	})

	// PPM from Armaments discord
	// EV-0120: under Forever it procs 1.75 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcSpellByRuleset(FlurryAxe, "Flurry Axe", 1.9, 1.75, func(character *core.Character) *core.Spell {
		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 18797},
			SpellSchool:      core.SpellSchoolPhysical,
			DefenseType:      core.DefenseTypeMelee,
			ProcMask:         core.ProcMaskEmpty,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				character.AutoAttacks.ExtraMHAttackProc(sim, 1, core.ActionID{SpellID: 18797}, spell)
			},
		})
	})

	// https://www.wowhead.com/classic/item=14024/frightalon
	// Chance on hit: Lowers all attributes of target by 10 for 1 min.
	// TODO: Proc rate assumed and needs testing
	// Forever's 19755 only makes the target's fears last 25% longer (aura 232 in client
	// 1.60.1.71037), so it does nothing there.
	core.NewItemEffect(Frightalon, func(agent core.Agent) {
		character := agent.GetCharacter()
		if character.Env.IsForever() {
			return
		}
		procMask := character.GetProcMaskForItem(Frightalon)

		debuffAuraArray := character.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
			return target.GetOrRegisterAura(core.Aura{
				ActionID: core.ActionID{SpellID: 19755},
				Label:    "Frightalon",
				Duration: time.Minute * 1,
				OnGain: func(aura *core.Aura, sim *core.Simulation) {
					aura.Unit.AddStatsDynamic(sim, stats.Stats{
						stats.Agility:   -10,
						stats.Intellect: -10,
						stats.Stamina:   -10,
						stats.Spirit:    -10,
						stats.Strength:  -10,
					})
				},
				OnExpire: func(aura *core.Aura, sim *core.Simulation) {
					aura.Unit.AddStatsDynamic(sim, stats.Stats{
						stats.Agility:   10,
						stats.Intellect: 10,
						stats.Stamina:   10,
						stats.Spirit:    10,
						stats.Strength:  10,
					})
				},
			})
		})

		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:              "Frightalon Trigger",
			Callback:          core.CallbackOnSpellHitDealt,
			Outcome:           core.OutcomeLanded,
			ProcMask:          procMask,
			SpellFlagsExclude: core.SpellFlagSuppressWeaponProcs,
			PPM:               1.0,
			Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				debuffAuraArray.Get(result.Target).Activate(sim)
			},
		})
	})

	// https://www.wowhead.com/classic/item=14531/frightskull-shaft
	// Chance on hit: Deals 8 Shadow damage every 2 sec for 30 sec and lowers their Strength for the duration of the disease.
	// (Classic's tooltip; Forever's below.)
	// The Classic rate is a guess. Under Forever it is 3.9 PPM: our Nov 13 log has the disease
	// on 21.8% of landed white swings (190/873) and 22.8% of Stormstrikes (61/268), with the
	// 3.4 sec shaft. The client has no rate (ProcChance 101, no PPM row).
	itemhelpers.CreateWeaponProcSpellByRuleset(FrightskullShaft, "Frightskull Shaft", 0.5, 3.9, func(character *core.Character) *core.Spell {
		// Under Forever the client's disease deals 15 every 2 sec for 14 sec (wago 1.60.1.70425:
		// SpellEffect base 15, SpellDuration 305). Our Nov 13 log fits it: ticks of 15 (14 on
		// dungeon mobs), and the next tick comes 2 sec after each refresh.
		// The client's second effect (aura 99) lowers the target's attack power by 92 under Forever
		// (1.60.1.70938); Classic's lowers Strength by 50.
		weakStat, weakBy := stats.Strength, 50.0
		tickDamage, numTicks := 8.0, int32(15)
		if character.Env.IsForever() {
			tickDamage, numTicks = 15, 7
		}
		if character.Env.IsForever() {
			weakStat, weakBy = stats.AttackPower, 92
		}
		return character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 18633},
			SpellSchool: core.SpellSchoolShadow,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagPureDot | core.SpellFlagDisease,

			Dot: core.DotConfig{
				NumberOfTicks: numTicks,
				TickLength:    time.Second * 2,
				Aura: core.Aura{
					Label: "Weakening Disease",
					OnGain: func(aura *core.Aura, sim *core.Simulation) {
						aura.Unit.AddStatDynamic(sim, weakStat, -weakBy)
					},
					OnExpire: func(aura *core.Aura, sim *core.Simulation) {
						aura.Unit.AddStatDynamic(sim, weakStat, weakBy)
					},
				},
				OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
					dot.Snapshot(target, tickDamage, isRollover)
				},
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
				},
			},

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.Dot(target).Apply(sim)
			},
		})
	})

	// https://www.wowhead.com/classic/item=12797/frostguard#comments
	// Chance on hit: Target's movement slowed by 30% and increasing the time between attacks by 25% for 5 sec.
	// TODO: Proc rate assumed and needs testing
	core.NewItemEffect(Frostguard, func(agent core.Agent) {
		character := agent.GetCharacter()
		debuffAuras := character.NewEnemyAuraArray(func(unit *core.Unit) *core.Aura {
			aura := unit.GetOrRegisterAura(core.Aura{
				ActionID: core.ActionID{SpellID: 16927},
				Label:    "Chilled (Frostguard)",
				Duration: time.Second * 5,
				OnGain: func(aura *core.Aura, sim *core.Simulation) {
					aura.Unit.AddMoveSpeedModifier(&aura.ActionID, 0.30)
				},
				OnExpire: func(aura *core.Aura, sim *core.Simulation) {
					aura.Unit.RemoveMoveSpeedModifier(&aura.ActionID)
				},
			})
			core.AtkSpeedReductionEffect(aura, 1.25)
			return aura
		})

		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:              "Frostguard",
			Callback:          core.CallbackOnSpellHitDealt,
			Outcome:           core.OutcomeLanded,
			ProcMask:          core.ProcMaskMeleeMH,
			SpellFlagsExclude: core.SpellFlagSuppressWeaponProcs,
			PPM:               1, // Estimated based on data from WoW Armaments Discord
			Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				debuffAuras.Get(result.Target).Activate(sim)
			},
		})
	})

	// https://www.wowhead.com/classic/item=19099/glacial-blade
	// Chance on hit: Blasts a target for 45 Frost damage.
	// 1.4 PPM from Armaments Discord
	// EV-0183: under Forever it procs 1.3 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponCoHProcByRuleset(GlacialBlade, "Glacial Blade", core.SpellSchoolFrost,
		itemhelpers.WeaponProc{PPM: 1.4, SpellID: 18398, DmgMin: 45, DmgRange: 0},
		itemhelpers.WeaponProc{PPM: 1.3, SpellID: 18398, DmgMin: 45, DmgRange: 0},
		0, core.DefenseTypeMagic)

	// https://www.wowhead.com/forever/item=273817/graverobbers-shovel
	// Forever: Equip 1319047 gives 12 attack power and 12 ranged attack power, which the item's
	// stats carry, and 12 more of each against Undead (its effects 3 and 4, wowsims/forever's
	// client store).
	core.NewMobTypeAttackPowerEffect(GraverobbersShovel, []proto.MobType{proto.MobType_MobTypeUndead}, 12)

	// https://www.wowhead.com/classic/item=13983/gravestone-war-axe
	// Chance on hit: Diseases target enemy for 55 Nature damage every 3 sec for 15 sec.
	// TODO: Proc rate assumed and needs testing
	//
	// Forever: Creeping Mold (18289) deals 42 Nature every 3 sec for 12 sec (client 1.60.1.70959
	// SpellEffect bp 42, SpellMisc DurationIndex 29). So that is 4 ticks of 42 in place of
	// Classic's 55 every 3 sec. We proc it at 1.9 PPM, the rate wowsims/forever measured on 116
	// procs in Forever dungeon logs (their EV-0003). The client has no proc row for it.
	//
	// Classic keeps its 15 ticks, though its tooltip says 15 sec (5 ticks).
	itemhelpers.CreateWeaponProcSpellByRuleset(GravestoneWarAxe, "Gravestone War Axe", 0.5, 1.9, func(character *core.Character) *core.Spell {
		tickDamage, numTicks := 55.0, int32(15)
		if character.Env.IsForever() {
			tickDamage, numTicks = 42, 4
		}
		return character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 18289},
			SpellSchool: core.SpellSchoolNature,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagDisease | core.SpellFlagPureDot,

			Dot: core.DotConfig{
				NumberOfTicks: numTicks,
				TickLength:    time.Second * 3,
				Aura: core.Aura{
					Label: "Creeping Mold",
				},
				OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
					dot.Snapshot(target, tickDamage, isRollover)
				},
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
				},
			},

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.Dot(target).Apply(sim)
			},
		})
	})

	// https://www.wowhead.com/classic/item=19962/grileks-carver
	// +117 Attack Power when fighting Dragonkin.
	core.NewMobTypeAttackPowerEffect(GrileksCarver, []proto.MobType{proto.MobType_MobTypeDragonkin}, 117)

	// https://www.wowhead.com/classic/item=19961/grileks-grinder
	// +48 Attack Power when fighting Dragonkin.
	core.NewMobTypeAttackPowerEffect(GrileksGrinder, []proto.MobType{proto.MobType_MobTypeDragonkin}, 48)

	// https://www.wowhead.com/forever/item=13054/grim-reaper
	// Forever: Chance on hit: Wound (14126), 130 Physical on the melee table (wowsims/forever's
	// client store). Not simulated under Classic.
	// EV-0136: under Forever it procs 0.9 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponCoHProcByRuleset(GrimReaper, "Grim Reaper", core.SpellSchoolPhysical,
		itemhelpers.WeaponProc{},
		itemhelpers.WeaponProc{PPM: 0.9, SpellID: 14126, DmgMin: 130},
		0, core.DefenseTypeMelee)

	// https://www.wowhead.com/classic/item=9651/gryphon-riders-stormhammer
	// Forever: Lightning Bolt (18081) is 91 with variance 0.315, 77 to 105, in place of Classic's 91
	// to 125 (wowsims/forever's client store and db.json, 1 PPM).
	// EV-0136: under Forever it procs 1.9 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponCoHProcByRuleset(GryphonRidersStormhammer, "Gryphon Rider's Stormhammer", core.SpellSchoolNature,
		itemhelpers.WeaponProc{PPM: 1.0, SpellID: 18081, DmgMin: 91, DmgRange: 34},
		itemhelpers.WeaponProc{PPM: 1.9, SpellID: 18081, DmgMin: 77, DmgRange: 28},
		0, core.DefenseTypeMagic)

	// https://www.wowhead.com/classic/item=17071/gutgore-ripper
	// Chance on hit: Sends a shadowy bolt at the enemy causing 75 Shadow damage and lowering all stats by 25 for 30 sec.
	itemhelpers.CreateWeaponProcSpell(GutgoreRipper, "Gutgore Ripper", 1.0, func(character *core.Character) *core.Spell {
		procAuras := character.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
			return target.GetOrRegisterAura(core.Aura{
				ActionID: core.ActionID{SpellID: 461682},
				Label:    "Gutgore Ripper",
				Duration: time.Second * 30,
				OnGain: func(aura *core.Aura, sim *core.Simulation) {
					aura.Unit.AddStatsDynamic(sim, stats.Stats{
						stats.Agility:   -25,
						stats.Intellect: -25,
						stats.Stamina:   -25,
						stats.Spirit:    -25,
						stats.Strength:  -25,
					})
				},
				OnExpire: func(aura *core.Aura, sim *core.Simulation) {
					aura.Unit.AddStatsDynamic(sim, stats.Stats{
						stats.Agility:   25,
						stats.Intellect: 25,
						stats.Stamina:   25,
						stats.Spirit:    25,
						stats.Strength:  25,
					})
				},
			})
		})

		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 461682},
			SpellSchool:      core.SpellSchoolShadow,
			DefenseType:      core.DefenseTypeMagic,
			ProcMask:         core.ProcMaskEmpty,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				result := spell.CalcAndDealDamage(sim, target, 75, spell.OutcomeMagicHitAndCrit)
				if result.Landed() {
					procAuras.Get(target).Activate(sim)
				}
			},
		})
	})

	// https://www.wowhead.com/classic/item=5616/gutwrencher
	itemhelpers.CreateWeaponProcSpell(Gutwrencher, "Gutwrencher", 1.0, func(character *core.Character) *core.Spell {
		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 16406},
			SpellSchool:      core.SpellSchoolPhysical,
			DefenseType:      core.DefenseTypeMelee,
			ProcMask:         core.ProcMaskEmpty,
			Flags:            core.SpellFlagPureDot,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				result := spell.CalcAndDealOutcome(sim, target, spell.OutcomeMeleeSpecialHit)
				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
			},
			Dot: core.DotConfig{
				NumberOfTicks: 10,
				TickLength:    time.Second * 3,
				Aura: core.Aura{
					Label: "Rend (Gutwrencher)",
				},
				OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
					dot.Snapshot(target, 8, isRollover)
				},
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
				},
			},
		})
	})

	// https://www.wowhead.com/classic/item=2164/gut-ripper
	// Forever: Wound (18107) is 105, rolled by its variance 0.241 either side as a physical hit,
	// 80 to 130, and its other two effects double it on a target below 25% health (wowsims/forever's
	// client store: "Deals 100% increased damage to targets below 25% health").
	// EV-0136: under Forever it procs 1.5 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponCoHProcByRuleset(GutRipper, "Gut Ripper", core.SpellSchoolPhysical,
		itemhelpers.WeaponProc{PPM: 1.0, SpellID: 18107, DmgMin: 95, DmgRange: 26},
		itemhelpers.WeaponProc{PPM: 1.5, SpellID: 18107, DmgMin: 80, DmgRange: 50, ExecuteMultiplier: 2},
		0, core.DefenseTypeMelee)

	// https://www.wowhead.com/classic/item=19874/halberd-of-smiting
	// Equip: Chance to decapitate the target on a melee swing, causing 452 to 676 damage.
	itemhelpers.CreateWeaponEquipProcDamage(HalberdOfSmiting, "Halberd of Smiting", 2.1, 467819, core.SpellSchoolPhysical, 452, 224, 0.0, core.DefenseTypeMelee) // Works as phantom strike

	// https://www.wowhead.com/classic/item=15814/hameyas-slayer
	// Chance on hit: Wounds the target causing them to bleed for 80 damage over 30 sec.
	// Assumed 1 PPM
	// EV-0136: under Forever it procs 1.05 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcSpellByRuleset(HameyasSlayer, "Hameya's Slayer", 1.0, 1.05, func(character *core.Character) *core.Spell {
		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 16406},
			SpellSchool:      core.SpellSchoolPhysical,
			DefenseType:      core.DefenseTypeMelee,
			ProcMask:         core.ProcMaskEmpty,
			Flags:            core.SpellFlagPureDot,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				result := spell.CalcAndDealOutcome(sim, target, spell.OutcomeMeleeSpecialHit)
				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
			},
			Dot: core.DotConfig{
				NumberOfTicks: 10,
				TickLength:    time.Second * 3,
				Aura: core.Aura{
					Label: "Rend (Hameya's Slayer)",
				},
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.Spell.CalcAndDealPeriodicDamage(sim, target, 8, dot.OutcomeTick)
				},
			},
		})
	})

	// https://www.wowhead.com/classic/item=810/hammer-of-the-northern-wind
	// Forever: Frostbolt (13439) is 50 with variance 0.4, 40 to 60 (wowsims/forever's client store).
	// EV-0136: under Forever it procs 4.6 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponCoHProcByRuleset(HammerOfTheNorthernWind, "Hammer of the Northern Wind", core.SpellSchoolFrost,
		itemhelpers.WeaponProc{PPM: 3.5, SpellID: 13439, DmgMin: 20, DmgRange: 10},
		itemhelpers.WeaponProc{PPM: 4.6, SpellID: 13439, DmgMin: 40, DmgRange: 20},
		0, core.DefenseTypeMagic)

	// https://www.wowhead.com/classic/item=2243/hand-of-edward-the-odd
	// Chance on hit: Next spell cast within 4 sec will cast instantly.
	// EV-0234: under Forever it procs 1.15 times a minute, observed 1.17 [1.02, 1.37] on 123 procs in
	// 3,930 hits of 19 wearers (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcAuraByRuleset(HandOfEdwardTheOdd, "Hand of Edward the Odd", 1.0, 1.15, func(character *core.Character) *core.Aura {
		return character.GetOrRegisterAura(core.Aura{
			ActionID: core.ActionID{SpellID: 18803},
			Label:    "Focus (Hand of Edward the Odd)",
			Duration: time.Second * 4,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				character.MultiplyCastSpeed(100000)
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				character.MultiplyCastSpeed(1 / 100000.0)
			},
			OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
				aura.Deactivate(sim)
			},
		})
	})

	// https://www.wowhead.com/classic/item=8190/hanzo-sword
	itemhelpers.CreateWeaponCoHProcDamage(HanzoSword, "Hanzo Sword", 1.0, 16405, core.SpellSchoolPhysical, 75, 0, 0, core.DefenseTypeMelee)

	// https://www.wowhead.com/classic/item=13937/headmasters-charge
	// Use: Gives 20 additional intellect to party members within 30 yards. (10 Min Cooldown)
	// Client 1.60.1.71037: spell 18264, +20 Intellect for 900000 ms, 600000 ms cooldown. The sim
	// gives it to the wearer only. It lasts longer than its cooldown, so it stays up all fight.
	core.NewSimpleStatItemEffect(HeadmastersCharge, stats.Stats{stats.Intellect: 20}, time.Minute*15, time.Minute*10, 0)

	// https://www.wowhead.com/forever/item=13040/heartseeking-crossbow
	// Forever: Equip: Chance to strike your ranged target with a Shadowbolt for 13 to 19 Shadow
	// damage. 29626 procs 29640, 16 with variance 0.375 on the ranged table, at the 3 PPM the item's
	// entry carries (wowsims/forever's client store and db.json). Not simulated under Classic.
	// EV-0119: under Forever it procs 2.7 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponCoHProcByRuleset(HeartseekingCrossbow, "Heartseeking Crossbow", core.SpellSchoolShadow,
		itemhelpers.WeaponProc{},
		itemhelpers.WeaponProc{PPM: 2.7, SpellID: 29640, DmgMin: 13, DmgRange: 6},
		0, core.DefenseTypeRanged)

	// https://www.wowhead.com/classic/item=11635/hookfang-shanker
	// EV-0177: under Forever it procs 1.95 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcSpellByRuleset(HookfangShanker, "Hookfang Shanker", 1.0, 1.95, func(character *core.Character) *core.Spell {
		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 13526},
			SpellSchool:      core.SpellSchoolNature,
			DefenseType:      core.DefenseTypeMagic,
			ProcMask:         core.ProcMaskEmpty,
			Flags:            core.SpellFlagPoison | core.SpellFlagPureDot,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				result := spell.CalcAndDealOutcome(sim, target, spell.OutcomeMagicHit)
				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
			},
			Dot: core.DotConfig{
				NumberOfTicks: 10,
				TickLength:    time.Second * 3,
				Aura: core.Aura{
					Label: "Corrosive Poison",
					OnGain: func(aura *core.Aura, sim *core.Simulation) {
						aura.Unit.AddStatsDynamic(sim, stats.Stats{stats.Armor: -50})
					},
					OnExpire: func(aura *core.Aura, sim *core.Simulation) {
						aura.Unit.AddStatsDynamic(sim, stats.Stats{stats.Armor: 50})
					},
				},
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.Spell.CalcAndDealPeriodicDamage(sim, target, 7, dot.OutcomeTick)
				},
			},
		})
	})

	// https://www.wowhead.com/classic/item=11684/ironfoe
	// Chance on hit: Grants 2 extra attacks on your next swing.
	// EV-0119: under Forever it is a flat chance per landed hit, not a rate: 3%, and 6% against an
	// Orc (wowsims/forever, Warcraft Logs). Classic keeps 0.8 PPM.
	ironfoeSpell := func(character *core.Character) *core.Spell {
		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 15494},
			SpellSchool:      core.SpellSchoolPhysical,
			DefenseType:      core.DefenseTypeMelee,
			ProcMask:         core.ProcMaskEmpty,
			Flags:            core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				character.AutoAttacks.ExtraMHAttackProc(sim, 2, core.ActionID{SpellID: 15494}, spell)
			},
		})
	}
	core.NewItemEffect(Ironfoe, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			procSpell := ironfoeSpell(character)
			ppmm := character.NewItemPPMManager(Ironfoe, 0.8)
			core.MakePermanent(character.GetOrRegisterAura(core.Aura{
				Label: "Ironfoe Proc Aura",
				OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
					if spell.Flags.Matches(core.SpellFlagSuppressWeaponProcs) {
						return
					}
					if result.Landed() && ppmm.Proc(sim, spell.ProcMask, "Ironfoe Proc") {
						procSpell.Cast(sim, result.Target)
					}
				},
			}))
			return
		}
		procSpell := ironfoeSpell(character)
		core.MakePermanent(character.GetOrRegisterAura(core.Aura{
			Label: "Ironfoe Proc Aura",
			OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				// The hands that hold it now, which an item swap can change.
				procMask := character.GetProcMaskForItem(Ironfoe)
				if spell.Flags.Matches(core.SpellFlagSuppressWeaponProcs) || !spell.ProcMask.Matches(procMask) || !result.Landed() {
					return
				}
				if sim.Proc(IronfoeForeverChance(result.Target), "Ironfoe Proc") {
					procSpell.Cast(sim, result.Target)
				}
			},
		}))
	})

	// https://www.wowhead.com/classic/item=19918/jekliks-crusher
	// Chance on hit: Wounds the target for 200 to 220 damage.
	// Original proc rate 4.0 lowered to 1.5 in SoD phase 5
	itemhelpers.CreateWeaponCoHProcDamage(JekliksCrusher, "Jeklik's Crusher", 4.0, 467642, core.SpellSchoolPhysical, 200, 20, 0.0, core.DefenseTypeMelee)

	// https://www.wowhead.com/classic/item=17054/joonhos-mercy
	itemhelpers.CreateWeaponCoHProcDamage(JoonhosMercy, "Joonho's Mercy", 1.0, 20883, core.SpellSchoolArcane, 70, 0, 0, core.DefenseTypeMagic)

	// https://www.wowhead.com/classic/item=21679/kalimdors-revenge
	itemhelpers.CreateWeaponCoHProcDamage(KalimdorsRevenge, "Kalimdor's Revenge", 1.25, 26415, core.SpellSchoolNature, 239, 38, 0, core.DefenseTypeMagic) // TODO Update PPM/scaling from PTR

	// https://www.wowhead.com/classic/item=2291/kang-the-decapitator
	// Chance on hit: Wounds the target for 560 damage over 30 sec.
	// 1 PPM assumed: neither client has an ItemEffect row with a rate.
	// Forever: Rend (17153) bleeds for 100 every 3 sec for 15 sec, 500 in all (client 70658 SpellEffect
	// 694561, DurationIndex 8; foreverchanges.pro item 2291). Classic: 56 every 3 sec for 30 sec.
	// EV-0136: under Forever it procs 0.95 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcSpellByRuleset(KangTheDecapitator, "Kang the Decapitator", 1.0, 0.95, func(character *core.Character) *core.Spell {
		forever := character.Env.IsForever()
		tickDamage := core.TernaryFloat64(forever, 100, 56)
		numTicks := core.TernaryInt32(forever, 5, 10)
		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 17153},
			SpellSchool:      core.SpellSchoolPhysical,
			DefenseType:      core.DefenseTypeMelee,
			ProcMask:         core.ProcMaskEmpty,
			Flags:            core.SpellFlagPureDot,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				result := spell.CalcAndDealOutcome(sim, target, spell.OutcomeMeleeSpecialHit)
				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
			},
			Dot: core.DotConfig{
				NumberOfTicks: numTicks,
				TickLength:    time.Second * 3,
				Aura: core.Aura{
					Label: "Rend (Kang the Decapitator)",
				},
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.Spell.CalcAndDealPeriodicDamage(sim, target, tickDamage, dot.OutcomeTick)
				},
			},
		})
	})

	// https://www.wowhead.com/classic/item=12582/keris-of-zulserak
	// Chance on hit: Inflicts numbing pain that deals 10 Nature damage every 2 sec and increases time between target's attacks by 10% for 10 sec.
	// 1 PPM assumed and needs testing
	// EV-0003: under Forever it procs 1.7 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcSpellByRuleset(KerisOfZulSerak, "Keris of Zul'Serak", 1.0, 1.7, func(character *core.Character) *core.Spell {
		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 16528},
			SpellSchool:      core.SpellSchoolNature,
			DefenseType:      core.DefenseTypeMagic,
			ProcMask:         core.ProcMaskEmpty,
			Flags:            core.SpellFlagPoison | core.SpellFlagPureDot,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				result := spell.CalcAndDealOutcome(sim, target, spell.OutcomeMagicHit)
				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
			},
			Dot: core.DotConfig{
				NumberOfTicks: 5,
				TickLength:    time.Second * 2,
				Aura: core.Aura{
					Label: "Numbing Pain",
					OnGain: func(aura *core.Aura, sim *core.Simulation) {
						core.AtkSpeedReductionEffect(aura, 1.10)
					},
				},
				OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
					dot.Snapshot(target, 8, isRollover)
				},
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
				},
			},
		})
	})

	// https://www.wowhead.com/classic/item=11902/linkens-sword-of-mastery
	// Forever: Lightning Bolt (18089) is 98 with variance 0.5, 74 to 122 (wowsims/forever's client store).
	// EV-0136: under Forever it procs 2 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponCoHProcByRuleset(LinkensSwordOfMastery, "Linken's Sword of Mastery", core.SpellSchoolNature,
		itemhelpers.WeaponProc{PPM: 1.0, SpellID: 18089, DmgMin: 45, DmgRange: 30},
		itemhelpers.WeaponProc{PPM: 2, SpellID: 18089, DmgMin: 74, DmgRange: 48},
		0, core.DefenseTypeMagic)

	//https://www.wowhead.com/classic/item=19324/the-lobotomizer
	// Chance on hit: Wounds the target for 200 to 300 damage and lowers Intellect of target by 25 for 30 sec.
	// 0.4 PPM from Armaments Disc
	// Forever: Brain Damage is a new row, 1290950: 250 Shadow damage with variance 0.4, 200 to 300,
	// and 25% slower casting on the target for 30 sec in place of the Intellect, at 0.4 PPM
	// (wowsims/forever's client store and db.json). The target's casting is not simulated.
	// EV-0177: under Forever it procs 0.55 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcSpellByRuleset(TheLobotomizer, "The Lobotomizer", .4, 0.55, func(character *core.Character) *core.Spell {
		isForever := character.Env.IsForever()
		actionID := core.ActionID{SpellID: core.TernaryInt32(isForever, 1290950, 24388)}
		procAuras := character.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
			if isForever {
				return target.GetOrRegisterAura(core.Aura{
					ActionID: actionID,
					Label:    "Brain Damage",
					Duration: time.Second * 30,
				})
			}
			return target.GetOrRegisterAura(core.Aura{
				ActionID: actionID,
				Label:    "Brain Damage",
				Duration: time.Second * 30,
				OnGain: func(aura *core.Aura, sim *core.Simulation) {
					aura.Unit.AddStatsDynamic(sim, stats.Stats{
						stats.Intellect: -25,
					})
				},
				OnExpire: func(aura *core.Aura, sim *core.Simulation) {
					aura.Unit.AddStatsDynamic(sim, stats.Stats{
						stats.Intellect: 25,
					})
				},
			})
		})

		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:         actionID,
			SpellSchool:      core.Ternary(isForever, core.SpellSchoolShadow, core.SpellSchoolPhysical),
			DefenseType:      core.Ternary(isForever, core.DefenseTypeMagic, core.DefenseTypeMelee),
			ProcMask:         core.ProcMaskEmpty,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				damageRoll := sim.Roll(200, 300)
				result := spell.CalcAndDealDamage(sim, target, damageRoll, spell.OutcomeMagicHitAndCrit)
				if result.Landed() {
					procAuras.Get(target).Activate(sim)
				}
			},
		})
	})

	// https://www.wowhead.com/classic/item=11817/lord-generals-sword
	// Chance on hit: Increases attack power by 50 for 30 sec.
	// // TODO: Proc rate assumed and needs testing
	// EV-0136: under Forever it procs 2 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcAuraByRuleset(LordGeneralsSword, "Lord General's Sword", 1.0, 2, func(character *core.Character) *core.Aura {
		return character.RegisterAura(core.Aura{
			ActionID: core.ActionID{SpellID: 15602},
			Label:    "Lord General's Sword",
			Duration: time.Second * 30,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				character.AddStatsDynamic(sim, stats.Stats{
					stats.AttackPower:       50,
					stats.RangedAttackPower: 50,
				})
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				character.AddStatsDynamic(sim, stats.Stats{
					stats.AttackPower:       -50,
					stats.RangedAttackPower: -50,
				})
			},
		})
	})

	// https://www.wowhead.com/forever/item=5028/lord-sakrasis-scepter
	// Forever: each harmful spell cast smites the target for 56 Holy damage. 1326019 procs Holy Smite
	// (1312330) every time on the done-harmful-spell flags (0x11000), with no cooldown and no spell
	// power coefficient (wowsims/forever's client store). The Classic off hand has no effect.
	core.NewItemEffect(LordSakrasisScepter, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}

		holySmite := character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 1312330},
			SpellSchool: core.SpellSchoolHoly,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.CalcAndDealDamage(sim, target, 56, spell.OutcomeMagicHitAndCrit)
			},
		})

		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:     "Lord Sakrasis' Scepter",
			Callback: core.CallbackOnCastComplete,
			ProcMask: core.ProcMaskSpellDamage,
			Handler: func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
				holySmite.Cast(sim, character.CurrentTarget)
			},
		})
	})

	// https://www.wowhead.com/classic/item=9449/manual-crowd-pummeler
	//
	// Forever's tooltip (Wowhead, 2026-11-17) has a 3 min cooldown on the haste and 3 charges.
	// Classic 1.12 had no cooldown, so we used to give the haste again every 30 sec, which made it
	// last the whole fight. A 9-60 Battery Pack (274048) charges it again, so we don't count the
	// charges.
	//
	// The haste ends when we take the Pummeler off (the user, 2026-12-01), so an opener that swaps
	// back to the main weapon loses what's left of it. Its use works only while we wear it, and
	// putting it on starts the use's cooldown (ItemSwap).

	core.NewItemEffect(ManualCrowdPummeler, func(agent core.Agent) {
		character := agent.GetCharacter()
		actionID := core.ActionID{SpellID: 13494}
		duration := time.Second * 30

		mcpAura := character.GetOrRegisterAura(core.Aura{
			Label:    "Haste",
			ActionID: actionID,
			Duration: duration,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				character.MultiplyAttackSpeed(sim, 1.5)
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				character.MultiplyAttackSpeed(sim, 1.0/1.5)
			},
		})

		spell := character.RegisterSpell(core.SpellConfig{
			ActionID: actionID,
			Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,
			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 3,
				},
			},
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				mcpAura.Activate(sim)
			},
		})
		character.AddMajorCooldown(core.MajorCooldown{
			Type:  core.CooldownTypeDPS,
			Spell: spell,
		})
		character.RegisterOnItemSwap(func(sim *core.Simulation) {
			if character.MainHand().ID != ManualCrowdPummeler {
				mcpAura.Deactivate(sim)
			}
		})
	})

	// https://www.wowhead.com/classic/item=12794/masterwork-stormhammer
	// Chance on hit: Blasts up to 3 targets for 105 to 145 Nature damage.
	// Estimated based on data from WoW Armaments Discord
	// EV-0184: under Forever it procs 0.9 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcSpellByRuleset(MasterworkStormhammer, "Masterwork Stormhammer", 0.5, 0.9, func(character *core.Character) *core.Spell {
		forever := character.Env.IsForever()
		return character.RegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 463946},
			SpellSchool:      core.SpellSchoolNature,
			DefenseType:      core.DefenseTypeMagic,
			ProcMask:         core.ProcMaskEmpty,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				// EV-0184: under Forever each jump deals 70% of the one before, rolled on its own
				// (wowsims/forever, Warcraft Logs).
				jumpMultiplier := 1.0
				for numHits := int32(0); numHits < sim.Encounter.AoETargetCount(3); numHits++ {
					spell.CalcAndDealDamage(sim, target, sim.Roll(105, 145)*jumpMultiplier, spell.OutcomeMagicHitAndCrit)
					target = character.Env.NextTargetUnit(target)
					if forever {
						jumpMultiplier *= MasterworkStormhammerForeverJump
					}
				}
			},
		})
	})

	// https://www.wowhead.com/classic/item=23221/misplaced-servo-arm
	// Equip: Chance to discharge electricity causing 100 to 150 Nature damage to your target.
	// If dual-wielding, your other weapon can proc the Misplaced Servo Arm when it strikes as well.
	// Chance-on-hit for the other weapon is determined by it's base weapon speed, set to 2PPM.
	// Same interaction when dual-wielding two Misplaced Servo Arms, one melee from one Arm has a chance to proc both Arms.

	core.NewItemEffect(MisplacedServoArm, func(agent core.Agent) {
		character := agent.GetCharacter()
		actionID := core.ActionID{SpellID: 29150}
		label := "Electric Discharge Trigger"
		ppm := 2.0
		procMask := character.GetProcMaskForItem(MisplacedServoArm)
		if procMask == core.ProcMaskMelee {
			ppm = 4.0
		}
		ppmm := character.AutoAttacks.NewPPMManager(ppm, core.ProcMaskMelee)

		procSpell := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    actionID,
			SpellSchool: core.SpellSchoolNature,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.CalcAndDealDamage(sim, target, sim.Roll(100, 150), spell.OutcomeMagicHitAndCrit)
			},
		})

		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:              label,
			Callback:          core.CallbackOnSpellHitDealt,
			Outcome:           core.OutcomeLanded,
			ProcMask:          core.ProcMaskMelee,
			SpellFlagsExclude: core.SpellFlagSuppressEquipProcs,
			Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if ppmm.Proc(sim, spell.ProcMask, label) {
					procSpell.Cast(sim, result.Target)
				}
			},
		})
	})

	// https://www.wowhead.com/classic/item=1982/nightblade
	// Forever: Shadow Bolt (18211) is 231 with variance 0.609, 161 to 301 (wowsims/forever's client store).
	// EV-0136: under Forever it procs 1.8 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponCoHProcByRuleset(Nightblade, "Nightblade", core.SpellSchoolShadow,
		itemhelpers.WeaponProc{PPM: 1.0, SpellID: 18211, DmgMin: 125, DmgRange: 150},
		itemhelpers.WeaponProc{PPM: 1.8, SpellID: 18211, DmgMin: 161, DmgRange: 140},
		0, core.DefenseTypeMagic)

	// https://www.wowhead.com/classic/item=19169/nightfall
	// Chance on hit: Spell damage taken by target increased by 15% for 5 sec.
	// Spell Vulnerability (23605) is A_MOD_DAMAGE_PERCENT_TAKEN 15 for the six magic schools
	// (misc 126), at 2 PPM in both rulesets (wowsims/forever's client store and db.json). It is a
	// multiplier on the target's damage taken, so it stacks with Curse of the Elements.
	core.NewItemEffect(Nightfall, func(agent core.Agent) {
		character := agent.GetCharacter()

		procAuras := character.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
			return target.GetOrRegisterAura(core.Aura{
				Label:    "Spell Vulnerability",
				ActionID: core.ActionID{SpellID: 23605},
				Duration: time.Second * 5,
				OnGain: func(aura *core.Aura, sim *core.Simulation) {
					for school := stats.SchoolIndexArcane; school < stats.SchoolLen; school++ {
						aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[school] *= 1.15
					}
				},
				OnExpire: func(aura *core.Aura, sim *core.Simulation) {
					for school := stats.SchoolIndexArcane; school < stats.SchoolLen; school++ {
						aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[school] /= 1.15
					}
				},
			})
		})

		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:              "Nightfall Trigger",
			Callback:          core.CallbackOnSpellHitDealt,
			Outcome:           core.OutcomeLanded,
			ProcMask:          core.ProcMaskMelee,
			SpellFlagsExclude: core.SpellFlagSuppressWeaponProcs,
			PPM:               2,
			Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				procAuras.Get(result.Target).Activate(sim)
			},
		})
	})

	// https://www.wowhead.com/classic/item=9425/pendulum-of-doom
	// Forever: Fatal Wound (10373) is 311, rolled by its variance 0.333 either side as a physical
	// hit, 207 to 415, and 50% more on a target below 25% health (wowsims/forever's client store).
	// Its new equip effect (1293881, each swing
	// alternates the attack speed between 100% faster and 50% slower) is not simulated.
	// EV-0136: under Forever it procs once a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponCoHProcByRuleset(PendulumOfDoom, "Pendulum of Doom", core.SpellSchoolPhysical,
		itemhelpers.WeaponProc{PPM: 0.5, SpellID: 10373, DmgMin: 250, DmgRange: 100},
		itemhelpers.WeaponProc{PPM: 1, SpellID: 10373, DmgMin: 207, DmgRange: 208, ExecuteMultiplier: 1.5},
		0, core.DefenseTypeMelee)

	// https://www.wowhead.com/classic/item=12709/pips-skinner
	// +45 Attack Power when fighting Beasts. Forever's is 30 (client 1.60.1.71037 ItemSparse: stat
	// 131 at share 20000, beside its 20 Attack Power at share 13333).
	core.NewMobTypeAttackPowerEffectForever(PipsSkinner, []proto.MobType{proto.MobType_MobTypeBeast}, 45, 30)

	// https://www.wowhead.com/classic/item=18816/perditions-blade
	// Chance on hit: Blasts a target for 40 to 56 Fire damage.
	itemhelpers.CreateWeaponCoHProcDamage(PerditionsBlade, "Perdition's Blade", 2.8, 23267, core.SpellSchoolFire, 40, 56, 0, core.DefenseTypeMagic)

	// https://www.wowhead.com/forever/item=7961/phantom-blade
	// Forever: Chance on hit: Phantom Strike (9806) takes 100 armor from the target for 20 sec, at
	// the 1 PPM the item's chance-on-hit entry carries (wowsims/forever's client store and db.json).
	// The debuff is its own row, so it stacks with Sunder Armor and Faerie Fire. Not simulated under
	// Classic.
	// EV-0136: under Forever it procs 2 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcSpellByRuleset(PhantomBlade, "Phantom Blade", 0, 2, func(character *core.Character) *core.Spell {
		phantomStrikeAuras := character.NewEnemyAuraArray(PhantomStrikeAura)

		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 9806},
			SpellSchool: core.SpellSchoolNature,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				phantomStrikeAuras.Get(target).Activate(sim)
			},
		})
	})

	// https://www.wowhead.com/classic/item=19963/pitchfork-of-madness
	// +117 Attack Power when fighting Demons.
	core.NewMobTypeAttackPowerEffect(PitchforkOfMadness, []proto.MobType{proto.MobType_MobTypeDemon}, 117)

	// https://www.wowhead.com/classic/item=18348/quelserrar
	// Chance on hit: When active, grants the wielder 13 defense and 300 armor for 10 sec.
	// Proc rate estimated based on data from WoW Armaments Discord for the original item
	itemhelpers.CreateWeaponProcAura(QuelSerrar, "Quel'Serrar", 2.0, func(character *core.Character) *core.Aura {
		return character.RegisterAura(core.Aura{
			ActionID: core.ActionID{SpellID: 463105},
			Label:    "Sanctuary",
			Duration: time.Second * 10,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				character.AddStatsDynamic(sim, stats.Stats{
					stats.Defense:    13,
					stats.BonusArmor: 300,
				})
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				character.AddStatsDynamic(sim, stats.Stats{
					stats.Defense:    -13,
					stats.BonusArmor: -300,
				})
			},
		})
	})

	// https://www.wowhead.com/classic/item=10626/ragehammer
	// Chance on hit: Increases damage done by 20 and attack speed by 5% for 15 sec.
	// TODO: Proc rate assumed and needs testing
	// EV-0186: under Forever it procs 2 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcAuraByRuleset(Ragehammer, "Ragehammer", 1.0, 2, func(character *core.Character) *core.Aura {
		return character.GetOrRegisterAura(core.Aura{
			ActionID: core.ActionID{SpellID: 12686},
			Label:    "Enrage (12686)",
			Duration: time.Second * 15,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				character.PseudoStats.BonusPhysicalDamage += 20
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				character.PseudoStats.BonusPhysicalDamage -= 20
			},
		}).AttachMultiplyAttackSpeed(&character.Unit, 1.05)
	})

	// https://www.wowhead.com/classic/item=7717/ravager
	itemhelpers.CreateWeaponProcAura(Ravager, "Ravager", 1.0, func(character *core.Character) *core.Aura {
		tickActionID := core.ActionID{SpellID: 9633}
		procActionID := core.ActionID{SpellID: 9632}
		//Used as part of a canceling ravager APL
		auraActionID := core.ActionID{SpellID: 433801}

		ravegerBladestormTickSpell := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    tickActionID,
			SpellSchool: core.SpellSchoolPhysical,
			DefenseType: core.DefenseTypeMelee,
			ProcMask:    core.ProcMaskMeleeMHSpecial,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,

			DamageMultiplier: 1,
			BonusCoefficient: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				damage := 5.0 + spell.Unit.MHNormalizedWeaponDamage(sim, spell.MeleeAttackPower(target))
				for _, aoeTarget := range sim.Encounter.ActiveTargetUnits {
					spell.CalcAndDealDamage(sim, aoeTarget, damage, spell.OutcomeMeleeSpecialHitAndCrit)
				}
			},
		})

		character.GetOrRegisterSpell(core.SpellConfig{
			SpellSchool: core.SpellSchoolPhysical,
			ActionID:    procActionID,
			ProcMask:    core.ProcMaskMeleeMHSpecial,
			Flags:       core.SpellFlagChanneled,
			Dot: core.DotConfig{
				IsAOE: true,
				Aura: core.Aura{
					Label: "Ravager Whirlwind",
				},
				NumberOfTicks:       3,
				TickLength:          time.Second * 3,
				AffectedByCastSpeed: false,
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					ravegerBladestormTickSpell.Cast(sim, target)
				},
			},
		})

		return character.GetOrRegisterAura(core.Aura{
			Label:    "Ravager Bladestorm",
			ActionID: auraActionID,
			Duration: time.Second * 9,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				character.AutoAttacks.CancelAutoSwing(sim)
				dotSpell := character.GetSpell(procActionID)
				dotSpell.AOEDot().Apply(sim)
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				character.AutoAttacks.EnableAutoSwing(sim)
				dotSpell := character.GetSpell(procActionID)
				dotSpell.AOEDot().Cancel(sim)
			},
		})
	})

	// https://www.wowhead.com/classic/item=13286/rivenspike
	// Chance on hit: Punctures target's armor lowering it by 200. Can be applied up to 3 times.
	// 2 PPM - Armaments Discord has 1 PPM recorded before it could record refreshes.  Bashguuder with same effect is recorded at 2PPM so setting to match
	// EV-0136: under Forever it procs 1.95 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcSpellByRuleset(Rivenspike, "Rivenspike", 2.0, 1.95, func(character *core.Character) *core.Spell {
		punctureArmorAuras := character.NewEnemyAuraArray(PunctureArmorAura)

		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 17315},
			SpellSchool:      core.SpellSchoolPhysical,
			DefenseType:      core.DefenseTypeMelee,
			ProcMask:         core.ProcMaskEmpty,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				// EV-0152: under Forever Puncture Armor rolls the melee hit table and fails on a
				// miss, a dodge or a parry (wowsims/forever, Warcraft Logs).
				if character.Env.IsForever() && !spell.CalcOutcome(sim, target, spell.OutcomeMeleeSpecialHit).Landed() {
					return
				}
				activateAura := punctureArmorAuras.Get(target)
				activateAura.Activate(sim)

				if activateAura.IsActive() {
					activateAura.AddStack(sim)
				}
			},
		})
	})

	// https://www.wowhead.com/classic/item=13505/runeblade-of-baron-rivendare
	// Equip: Increases movement speed and life regeneration rate.
	// TODO: Movement speed not implemented
	core.NewItemEffect(RunebladeOfBaronRivendare, func(agent core.Agent) {
		character := agent.GetCharacter()
		actionID := core.ActionID{SpellID: 17625}
		healthMetrics := character.NewHealthMetrics(actionID)
		character.RegisterAura(core.Aura{
			ActionID: actionID,
			Label:    "Unholy Aura",
			OnReset: func(aura *core.Aura, sim *core.Simulation) {
				core.StartPeriodicAction(sim, core.PeriodicActionOptions{
					Period:   time.Second * 5,
					Priority: core.ActionPriorityAuto,
					OnAction: func(sim *core.Simulation) {
						character.GainHealth(sim, 20, healthMetrics)
					},
				})
			},
		})
	})

	// https://www.wowhead.com/classic/item=17752/satyrs-lash
	// EV-0136: under Forever it procs 1.95 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponCoHProcByRuleset(SatyrsLash, "Satyr's Lash", core.SpellSchoolShadow,
		itemhelpers.WeaponProc{PPM: 1.0, SpellID: 18205, DmgMin: 55, DmgRange: 30},
		itemhelpers.WeaponProc{PPM: 1.95, SpellID: 18205, DmgMin: 55, DmgRange: 30},
		0, core.DefenseTypeMagic)

	// TODO Searing Needle adds an "Apply Aura: Mod Damage Done (Fire): 10" aura to the /target/, buffing it; not currently modelled
	// EV-0183: under Forever it procs 2.8 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponCoHProcByRuleset(SearingNeedle, "Searing Needle", core.SpellSchoolFire,
		itemhelpers.WeaponProc{PPM: 1.0, SpellID: 16454, DmgMin: 60, DmgRange: 0},
		itemhelpers.WeaponProc{PPM: 2.8, SpellID: 16454, DmgMin: 60, DmgRange: 0},
		0, core.DefenseTypeMagic)

	// https://www.wowhead.com/classic/item=12969/seeping-willow
	// Chance on hit: Lowers all stats by 20 and deals 20 Nature damage every 3 sec to all enemies within an 8 yard radius of the caster for 30 sec.
	// TODO: Proc rate assumed and needs testing
	//
	// Forever: Seeping Willow (17196) deals 51 Nature every 2 sec for 10 sec to every enemy
	// around us, and it no longer lowers their stats (client 1.60.1.70959 SpellEffect has only
	// the periodic damage, bp 51, period 2000, DurationIndex 1). We proc it at 2.1 PPM, the rate
	// wowsims/forever's EV-0003 reads on a paladin's combat log of 2026-11-25 (237 procs, 2.10
	// [1.84, 2.39], white swings, Holy Strikes, Judgements of Command and the seals' strikes all
	// rolling, as here); its earlier 0.9 came from cat druids, whose paw swings roll it. The
	// client's proc chance reads the 101 placeholder.
	itemhelpers.CreateWeaponProcSpellByRuleset(SeepingWillow, "Seeping Willow", 0.5, 2.1, func(character *core.Character) *core.Spell {
		forever := character.Env.IsForever()
		tickDamage, numTicks, tickLength := 20.0, int32(10), time.Second*3
		if forever {
			tickDamage, numTicks, tickLength = 51, 5, time.Second*2
		}
		stats := stats.Stats{
			stats.Agility:   20,
			stats.Intellect: 20,
			stats.Stamina:   20,
			stats.Spirit:    20,
			stats.Strength:  20,
		}
		debuffAuras := character.NewEnemyAuraArray(func(unit *core.Unit) *core.Aura {
			return unit.GetOrRegisterAura(core.Aura{
				ActionID: core.ActionID{SpellID: 17196},
				Label:    "Seeping Willow",
				Duration: time.Second * 30,
				OnGain: func(aura *core.Aura, sim *core.Simulation) {
					unit.AddStatsDynamic(sim, stats.Multiply(-1))
				},
				OnExpire: func(aura *core.Aura, sim *core.Simulation) {
					unit.AddStatsDynamic(sim, stats)
				},
			})
		})

		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 17196},
			SpellSchool: core.SpellSchoolNature,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			// Its ticks meet the target's full resistance (EV-0142: 156 of 156 partly resisted, 0.99 of
			// the share).
			Flags: core.SpellFlagPoison | core.SpellFlagPureDot | core.SpellFlagFullResistanceTicks,
			Dot: core.DotConfig{
				Aura: core.Aura{
					Label: "Seeping Willow Poison",
				},
				NumberOfTicks: numTicks,
				TickLength:    tickLength,
				OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
					dot.Snapshot(target, tickDamage, isRollover)
					if !forever {
						debuffAuras.Get(target).Activate(sim)
					}
				},
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
				},
			},
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				for _, aoeTarget := range sim.Encounter.ActiveTargetUnits {
					result := spell.CalcAndDealOutcome(sim, aoeTarget, spell.OutcomeMagicHit)
					if result.Landed() {
						spell.Dot(aoeTarget).Apply(sim)
					}
				}
			},
		})
	})

	// https://www.wowhead.com/classic/item=13035/serpent-slicer
	// Chance on hit: Poisons target for 8 Nature damage every 2 sec for 20 sec.
	itemhelpers.CreateWeaponProcSpell(SerpentSlicer, "Serpent Slicer", 1.0, func(character *core.Character) *core.Spell {
		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 17511},
			SpellSchool:      core.SpellSchoolNature,
			DefenseType:      core.DefenseTypeMagic,
			ProcMask:         core.ProcMaskEmpty,
			Flags:            core.SpellFlagPoison | core.SpellFlagPureDot,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				result := spell.CalcAndDealOutcome(sim, target, spell.OutcomeMagicHit)
				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
			},
			Dot: core.DotConfig{
				NumberOfTicks: 10,
				TickLength:    time.Second * 2,
				Aura: core.Aura{
					Label: "Poison (Serpent Slicer)",
				},
				OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
					dot.Snapshot(target, 8, isRollover)
				},
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
				},
			},
		})
	})

	// https://www.wowhead.com/classic/item=2163/shadowblade
	// EV-0136: under Forever it procs 1.05 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponCoHProcByRuleset(Shadowblade, "Shadowblade", core.SpellSchoolShadow,
		itemhelpers.WeaponProc{PPM: 1.0, SpellID: 18138, DmgMin: 110, DmgRange: 30},
		itemhelpers.WeaponProc{PPM: 1.05, SpellID: 18138, DmgMin: 110, DmgRange: 30},
		0, core.DefenseTypeMagic)

	// https://www.wowhead.com/classic/item=17074/shadowstrike
	// Chance on hit: Steals 100 to 180 life from target enemy.
	// Estimated based on data from WoW Armaments Discord
	itemhelpers.CreateWeaponProcSpell(Shadowstrike, "Shadowstrike", 2.2, func(character *core.Character) *core.Spell {
		actionID := core.ActionID{SpellID: 461683}
		healthMetrics := character.NewHealthMetrics(actionID)
		return character.RegisterSpell(core.SpellConfig{
			ActionID:         actionID,
			SpellSchool:      core.SpellSchoolShadow,
			DefenseType:      core.DefenseTypeMagic,
			ProcMask:         core.ProcMaskEmpty,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			// The Forever client gives the item's Drain Life (21170, 100 to 180) no spell power
			// since 1.60.1.70009 (EffectBonusCoefficient 1 to 0).
			BonusCoefficient: core.TernaryFloat64(character.Env.IsForever(), 0, 1.0),
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				result := spell.CalcAndDealDamage(sim, target, sim.Roll(100, 180), spell.OutcomeMagicHit)
				character.GainHealth(sim, result.Damage*character.RaidLevelPayoutShare(target), healthMetrics)
			},
		})
	})

	// https://www.wowhead.com/classic/item=754/shortsword-of-vengeance
	itemhelpers.CreateWeaponCoHProcDamage(ShortswordOfVengeance, "Shortsword of Vengeance", 1.0, 13519, core.SpellSchoolHoly, 30, 0, 0, core.DefenseTypeMagic)

	// https://www.wowhead.com/classic/item=13361/skullforge-reaver
	// Equip: Drains target for 2 Shadow damage every 1 sec and transfers it to the caster. Lasts for 30 sec.
	// Estimated based on data from WoW Armaments Discord
	// EV-0121: under Forever it procs 1.9 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcSpellByRuleset(SkullforgeReaver, "Skullforge Reaver", 1.7, 1.9, func(character *core.Character) *core.Spell {
		procMask := character.GetProcMaskForItem(SkullforgeReaver)
		actionID := core.ActionID{SpellID: 17484}
		healthMetrics := character.NewHealthMetrics(actionID)
		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    actionID,
			SpellSchool: core.SpellSchoolShadow,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    procMask,
			Flags:       core.SpellFlagPureDot,
			Dot: core.DotConfig{
				NumberOfTicks: 30,
				TickLength:    time.Second,
				Aura: core.Aura{
					Label: "Skullforge Brand",
				},
				OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
					dot.Snapshot(target, 2, isRollover)
				},
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					result := dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
					character.GainHealth(sim, result.Damage*character.RaidLevelPayoutShare(target), healthMetrics)
				},
			},
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.Dot(target).Apply(sim)
			},
		})
	})

	// https://www.wowhead.com/classic/item=17182/sulfuras-hand-of-ragnaros
	// Chance on hit: Hurls a fiery ball that causes 273 to 333 Fire damage and an additional 75 damage over 10 sec.
	// Equip: Deals 5 Fire damage to anyone who strikes you with a melee attack.
	// Forever: the item's chance-on-hit entry carries 0.7 PPM for the Fireball (wowsims/forever's
	// db.json); its rows are Classic's.
	core.NewItemEffect(SulfurasHandOfRagnaros, func(agent core.Agent) {
		character := agent.GetCharacter()

		immolationActionID := core.ActionID{SpellID: 21142}

		immolationSpell := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    immolationActionID,
			SpellSchool: core.SpellSchoolFire,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoPartialResist, // Forever's damage shields are never partially resisted (wowsims/forever 78adad9607).

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.CalcAndDealDamage(sim, target, 5, spell.OutcomeMagicHit)
			},
		})

		character.GetOrRegisterAura(core.Aura{
			ActionID: immolationActionID,
			Label:    "Immolation (Hand of Ragnaros)",
			Duration: core.NeverExpires,
			OnReset: func(aura *core.Aura, sim *core.Simulation) {
				aura.Activate(sim)
			},
			OnSpellHitTaken: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if result.Landed() && spell.ProcMask.Matches(core.ProcMaskMelee) {
					immolationSpell.Cast(sim, spell.Unit)
				}
			},
		})

		fireballSpell := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 21162},
			SpellSchool: core.SpellSchoolFire,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			Dot: core.DotConfig{
				Aura: core.Aura{
					Label: "Fireball (Hand of Ragnaros)",
				},
				TickLength:    2 * time.Second,
				NumberOfTicks: 5,

				OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
					dot.Snapshot(target, 15, isRollover)
				},

				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
				},
			},

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				result := spell.CalcAndDealDamage(sim, target, sim.Roll(273, 333), spell.OutcomeMagicHitAndCrit)
				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
			},
		})

		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:     "Hand of Ragnaros Trigger",
			Callback: core.CallbackOnSpellHitDealt,
			Outcome:  core.OutcomeLanded,
			ProcMask: core.ProcMaskMelee,
			PPM:      core.TernaryFloat64(character.Env.IsForever(), 0.7, 1), // Classic's estimated based on data from WoW Armaments Discord
			Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				fireballSpell.Cast(sim, result.Target)
			},
		})
	})

	// https://www.wowhead.com/classic/item=17193/sulfuron-hammer
	// Chance on hit: Hurls a fiery ball that causes 83 to 101 Fire damage and an additional 16 damage over 8 sec.
	core.NewItemEffect(SulfuronHammer, func(agent core.Agent) {
		character := agent.GetCharacter()

		fireballSpell := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 21159},
			SpellSchool: core.SpellSchoolFire,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			Dot: core.DotConfig{
				Aura: core.Aura{
					Label: "Fireball (Sulfuron Hammer)",
				},
				TickLength:    2 * time.Second,
				NumberOfTicks: 4,

				OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
					dot.Snapshot(target, 4, isRollover)
				},

				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
				},
			},

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				result := spell.CalcAndDealDamage(sim, target, sim.Roll(83, 101), spell.OutcomeMagicHitAndCrit)
				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
			},
		})

		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:     "Sulfuron Hammer Trigger",
			Callback: core.CallbackOnSpellHitDealt,
			Outcome:  core.OutcomeLanded,
			ProcMask: core.ProcMaskMelee,
			PPM:      1, // TODO: Armaments Discord didn't have any data on Sulfuron Hammer
			Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				fireballSpell.Cast(sim, result.Target)
			},
		})
	})

	// https://www.wowhead.com/classic/item=6622/sword-of-zeal
	// Chance on hit: A burst of energy fills the caster, increasing his damage by 10 and armor by 150 for 15 sec.
	// 1.8 PPM from Armaments discord
	// Forever: the item's chance-on-hit entry carries 1.8 PPM (wowsims/forever's db.json).
	// EV-0175: under Forever it procs 2 times a minute, measured 1.99 [1.96, 2.03] on 9,519 procs in
	// 102,544 hits of 48 wearers (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcAuraByRuleset(SwordOfZeal, "Sword of Zeal", 1.0, 2, func(character *core.Character) *core.Aura {
		return character.GetOrRegisterAura(core.Aura{
			ActionID: core.ActionID{SpellID: 8191},
			Label:    "Zeal",
			Duration: time.Second * 15,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				character.PseudoStats.BonusPhysicalDamage += 10
				character.AddStatsDynamic(sim, stats.Stats{stats.Armor: 150})
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				character.PseudoStats.BonusPhysicalDamage -= 10
				character.AddStatsDynamic(sim, stats.Stats{stats.Armor: -150})
			},
		})
	})

	// https://www.wowhead.com/classic/item=1728/teebus-blazing-longsword
	// Chance on hit: Blasts a target for 150 Fire damage.
	// Chance on Hit Assumed: 1 PPM
	// Forever: the item casts a new Firebolt, 1300753, for 140 (wowsims/forever's client store), at
	// 1.95 PPM (user ruling 2026-12-27): our count of 4 wearers on Forever's Warcraft Logs reads 1.91
	// (344 procs), and wowsims/forever has 1.95. It was 1.
	itemhelpers.CreateWeaponCoHProcByRuleset(TeebusBlazingLongsword, "Teebu's Blazing Longsword", core.SpellSchoolFire,
		itemhelpers.WeaponProc{PPM: 1.0, SpellID: 18086, DmgMin: 150},
		itemhelpers.WeaponProc{PPM: 1.95, SpellID: 1300753, DmgMin: 140},
		0, core.DefenseTypeMagic)

	// https://www.wowhead.com/forever/item=9477/the-chiefs-enforcer
	// Forever: Chance on hit: Farraki Enforcement (1294339) deals 294 Physical damage and stuns for
	// 1.5 sec. Trolls take twice the damage and twice the stun.
	//
	// The client states no rate for it. It procs at 1 PPM: wowsims/forever's EV-0136 measured 1.01
	// [0.92, 1.11] on 422 procs from 7 wearers (2026-11-10 to 11-16), and the user ruled on
	// 2026-12-01 to take it over the 1.14 of their own Nov 10 log. In the 2.4 hours the history
	// shows it in the main hand there, 69 procs came from 1071 landed melee hits, 6.4% a hit (95%
	// interval 5.1% to 8.1%), or 1.14 PPM at the staff's 3.4 speed, which 1 PPM (5.7%) fits too.
	// White swings, Stormstrike and Windfury Totem's extra swings all proc it, at the same rate
	// within the noise. None of the 285 misses, dodges and parries did.
	//
	// The proc rolls its own melee table. 13 of the 69 were dodged, parried or missed, and 6 of the
	// 56 that landed were crits. Armor takes the same share off it as off Stormstrike on the same
	// mob. It never procced off its own hit. At 6.4% we'd expect about 3.6 of the 56 landed procs
	// to chain into another one, and there were none.
	//
	// The stun is not simulated. The sim's target has no notion of a Troll, so we always deal the
	// 294 and never the 588 trolls take.
	itemhelpers.CreateWeaponCoHProcByRuleset(TheChiefsEnforcer, "The Chief's Enforcer", core.SpellSchoolPhysical,
		itemhelpers.WeaponProc{},
		itemhelpers.WeaponProc{PPM: 1, SpellID: 1294339, DmgMin: 294, NoSelfProc: true},
		0, core.DefenseTypeMelee)

	// https://www.wowhead.com/classic/item=13401/the-cruel-hand-of-timmy
	// Chance on hit: Lowers all attributes of target by 15 for 1 min.
	// 0.65 PPM from Armaments Discord
	core.NewItemEffect(TheCruelHandOfTimmy, func(agent core.Agent) {
		character := agent.GetCharacter()
		procMask := character.GetProcMaskForItem(TheCruelHandOfTimmy)

		debuffAuraArray := character.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
			return target.GetOrRegisterAura(core.Aura{
				ActionID: core.ActionID{SpellID: 17505},
				Label:    "Curse of Timmy",
				Duration: time.Minute * 1,
				OnGain: func(aura *core.Aura, sim *core.Simulation) {
					aura.Unit.AddStatsDynamic(sim, stats.Stats{
						stats.Agility:   -15,
						stats.Intellect: -15,
						stats.Stamina:   -15,
						stats.Spirit:    -15,
						stats.Strength:  -15,
					})
				},
				OnExpire: func(aura *core.Aura, sim *core.Simulation) {
					aura.Unit.AddStatsDynamic(sim, stats.Stats{
						stats.Agility:   15,
						stats.Intellect: 15,
						stats.Stamina:   15,
						stats.Spirit:    15,
						stats.Strength:  15,
					})
				},
			})
		})

		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:              "Curse of Timmy Trigger",
			Callback:          core.CallbackOnSpellHitDealt,
			Outcome:           core.OutcomeLanded,
			ProcMask:          procMask,
			SpellFlagsExclude: core.SpellFlagSuppressWeaponProcs,
			// EV-0136: 2.15 procs a minute under Forever (wowsims/forever, Warcraft Logs).
			PPM: core.TernaryFloat64(character.Env.IsForever(), 2.15, 0.65),
			Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				debuffAuraArray.Get(result.Target).Activate(sim)
			},
		})
	})

	// https://www.wowhead.com/classic/item=9639/the-hand-of-antusul
	// EV-0022: under Forever it procs 2 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcSpellByRuleset(TheHandOfAntusul, "The Hand of Antu'sul", 1.0, 2, func(character *core.Character) *core.Spell {
		debuffAuras := character.NewEnemyAuraArray(func(unit *core.Unit) *core.Aura {
			aura := unit.GetOrRegisterAura(core.Aura{
				Label:    "ThunderClap-Antu'sul",
				ActionID: core.ActionID{SpellID: 13532},
				Duration: time.Second * 10,
			})
			core.AtkSpeedReductionEffect(aura, 1.11)
			return aura
		})

		results := make([]*core.SpellResult, min(4, character.Env.GetNumTargets()))

		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 13532},
			SpellSchool:      core.SpellSchoolNature,
			DefenseType:      core.DefenseTypeMagic,
			ProcMask:         core.ProcMaskEmpty,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				hits := results[:sim.Encounter.AoETargetCount(int32(len(results)))]
				for idx := range hits {
					results[idx] = spell.CalcDamage(sim, target, 7, spell.OutcomeMagicHitAndCrit)
					target = character.Env.NextTargetUnit(target)
				}
				for _, result := range hits {
					spell.DealDamage(sim, result)
					if result.Landed() {
						debuffAuras.Get(result.Target).Activate(sim)
					}
				}
			},
		})
	})

	// https://www.wowhead.com/classic/item=9423/the-jackhammer
	itemhelpers.CreateWeaponProcAura(TheJackhammer, "The Jackhammer", 1.0, func(character *core.Character) *core.Aura {
		return character.GetOrRegisterAura(core.Aura{
			Label:    "The Jackhammer Haste Aura",
			ActionID: core.ActionID{SpellID: 13533},
			Duration: time.Second * 10,
		}).AttachMultiplyAttackSpeed(&character.Unit, 1.3)
	})

	// https://www.wowhead.com/classic/item=13060/the-needler
	itemhelpers.CreateWeaponCoHProcDamage(TheNeedler, "The Needler", 3.0, 13060, core.SpellSchoolPhysical, 75, 0, 0, core.DefenseTypeMelee)

	// https://www.wowhead.com/classic/item=19334/the-untamed-blade
	// Chance on hit: Increases Strength by 300 for 8 sec.
	// Estimated based on data from WoW Armaments Discord
	// Original proc rate 1.0 lowered to approximately 0.55 in SoD phase 5
	itemhelpers.CreateWeaponProcAura(TheUntamedBlade, "The Untamed Blade", 1.0, func(character *core.Character) *core.Aura {
		return character.RegisterAura(core.Aura{
			ActionID: core.ActionID{SpellID: 23719},
			Label:    "Untamed Fury",
			Duration: time.Second * 8,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				aura.Unit.AddStatsDynamic(sim, stats.Stats{stats.Strength: 300})
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				aura.Unit.AddStatsDynamic(sim, stats.Stats{stats.Strength: -300})
			},
		})
	})

	// https://www.wowhead.com/classic/item=17705/thrash-blade
	itemhelpers.CreateWeaponProcSpell(ThrashBlade, "Thrash Blade", 1.0, func(character *core.Character) *core.Spell {
		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 21919},
			SpellSchool:      core.SpellSchoolPhysical,
			DefenseType:      core.DefenseTypeMelee,
			ProcMask:         core.ProcMaskEmpty,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				character.AutoAttacks.ExtraMHAttackProc(sim, 1, core.ActionID{SpellID: 21919}, spell)
			},
		})
	})

	// https://www.wowhead.com/classic/item=19019/thunderfury-blessed-blade-of-the-windseeker
	// Chance on hit: Blasts your enemy with lightning, dealing 300 Nature damage and then jumping to additional nearby enemies.
	// Each jump reduces that victim's Nature resistance by 25. Affects 5 targets.
	// Your primary target is also consumed by a cyclone, slowing its attack speed by 20% for 12 sec.
	core.NewItemEffect(Thunderfury, func(agent core.Agent) {
		character := agent.GetCharacter()

		ppmm := character.NewItemPPMManager(Thunderfury, 6.0)
		thunderfuryASAuras := character.NewEnemyAuraArray(core.ThunderfuryASAura)
		procActionID := core.ActionID{SpellID: 21992}

		singleTargetSpell := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    procActionID.WithTag(1),
			SpellSchool: core.SpellSchoolNature,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskSpellProc | core.ProcMaskSpellDamageProc,
			Flags:       core.SpellFlagIgnoreAttackerModifiers,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			FlatThreatBonus:  126,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.CalcAndDealDamage(sim, target, 300, spell.OutcomeMagicHitAndCrit)
				thunderfuryASAuras.Get(target).Activate(sim)
			},
		})

		debuffAuras := character.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
			return target.GetOrRegisterAura(core.Aura{
				Label:    "Thunderfury",
				ActionID: procActionID,
				Duration: time.Second * 12,
				OnGain: func(aura *core.Aura, sim *core.Simulation) {
					target.AddStatDynamic(sim, stats.NatureResistance, -25)
				},
				OnExpire: func(aura *core.Aura, sim *core.Simulation) {
					target.AddStatDynamic(sim, stats.NatureResistance, 25)
				},
			})
		})

		results := make([]*core.SpellResult, min(5, character.Env.GetNumTargets()))

		bounceSpell := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    procActionID.WithTag(2),
			SpellSchool: core.SpellSchoolNature,
			ProcMask:    core.ProcMaskEmpty,

			ThreatMultiplier: 1,
			FlatThreatBonus:  126,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				hits := results[:sim.Encounter.AoETargetCount(int32(len(results)))]
				for idx := range hits {
					results[idx] = spell.CalcDamage(sim, target, 0, spell.OutcomeMagicHit)
					target = sim.Environment.NextTargetUnit(target)
				}
				for _, result := range hits {
					if result.Landed() {
						debuffAuras[result.Target.Index].Activate(sim)
					}
					spell.DealDamage(sim, result)
				}
			},
		})

		core.MakePermanent(character.GetOrRegisterAura(core.Aura{
			Label: "Thunderfury Trigger",
			OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if result.Landed() && ppmm.Proc(sim, spell.ProcMask, "Thunderfury") {
					singleTargetSpell.Cast(sim, result.Target)
					bounceSpell.Cast(sim, result.Target)
				}
			},
		}))
	})

	// https://www.wowhead.com/classic/item=17223/thunderstrike
	// Chance on hit: Blasts up to 3 targets for 150 to 250 Nature damage. Each target after the first takes less damage.
	// Each blast goes to a different target, so one target takes one. Forever's is Chain Lightning
	// 21179 at 1.5 PPM: 200 with variance 0.5, 150 to 250, to 3 targets, each jump keeping 70% of
	// the damage (EffectChainAmplitude 0.7), and each target rolls its own hit (wowsims/forever's
	// client store and db.json).
	// TODO: Classic's proc rate assumed and needs testing
	itemhelpers.CreateWeaponProcSpell(Thunderstrike, "Thunderstrike", 1.5, func(character *core.Character) *core.Spell {
		forever := character.Env.IsForever()
		spellID := core.TernaryInt32(forever, 21179, 461686)
		jumpMultiplier := core.TernaryFloat64(forever, 0.7, 0.65)
		return character.RegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: spellID},
			SpellSchool:      core.SpellSchoolNature,
			DefenseType:      core.DefenseTypeMagic,
			ProcMask:         core.ProcMaskEmpty,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				numTargets := sim.Encounter.AoETargetCount(3)
				if forever {
					damageMultiplier := 1.0
					for range numTargets {
						spell.CalcAndDealDamage(sim, target, sim.Roll(150, 250)*damageMultiplier, spell.OutcomeMagicHitAndCrit)
						target = sim.Environment.NextTargetUnit(target)
						damageMultiplier *= jumpMultiplier
					}
					return
				}
				initialResult := spell.CalcOutcome(sim, target, spell.OutcomeMagicHit)
				// Only the initial hit can be fully resisted according to a wowhead comment
				if initialResult.Landed() {
					damageMultiplier := 1.0
					for range numTargets {
						spell.CalcAndDealDamage(sim, target, sim.Roll(150, 250)*damageMultiplier, spell.OutcomeMagicCrit)
						target = sim.Environment.NextTargetUnit(target)
						// TODO: Couldn't find information on what the multiplier actually is
						damageMultiplier *= jumpMultiplier
					}
				}
			},
		})
	})

	// https://www.wowhead.com/classic/item=19946/tigules-harpoon
	// +60 Attack Power when fighting Beasts.
	core.NewMobTypeAttackPowerEffect(TigulesHarpoon, []proto.MobType{proto.MobType_MobTypeBeast}, 60)

	// https://www.wowhead.com/forever/item=18538/treants-bane
	// Forever: Chance on hit: Treant Slayer (1302354) deals 175 Fire with variance 0.42, 138 to
	// 212, and "Deals 3 times as much damage to Plants" (client 1.60.1.70959 SpellEffect: school
	// damage bp 175, then a dummy effect bp 3). It has no spell power coefficient. A Plant is a
	// target with mob_family Plant.
	//
	// The client has no rate for it. It is 2.05 PPM on each landed melee hit, priced on the weapon's
	// speed. wowsims/forever counted 12,441 procs on 135,980 hits of 52 wearers on Forever's Warcraft
	// Logs (their EV-0271, 2.03 [2.00, 2.07]), and our count of one shaman in the 2026-12-12 logs
	// reads 2.08 (185 procs on 1,972 hits). We had 2.6 before (2026-12-12), which was procs per
	// minute of fight time and so counted the Windfury and Stormstrike hits as white swings.
	// Classic's Treant's Bane has no proc.
	itemhelpers.CreateWeaponProcSpellByRuleset(TreantsBane, "Treant's Bane", 0, 2.05, func(character *core.Character) *core.Spell {
		return character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 1302354},
			SpellSchool: core.SpellSchoolFire,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				damage := sim.Roll(175*(1-0.21), 175*(1+0.21))
				if target.MobFamily == proto.MobFamily_MobFamilyPlant {
					damage *= 3
				}
				spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMagicHitAndCrit)
			},
		})
	})
	core.RegisterItemConditions(TreantsBane, core.ConditionVsPlants)

	// https://www.wowhead.com/classic/item=13183/venomspitter
	// Chance on hit: Poisons target for 7 Nature damage every 2 sec for 30 sec.
	// TODO: Proc rate assumed and needs testing
	// EV-0003: under Forever it procs 1.7 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcSpellByRuleset(Venomspitter, "Venomspitter", 1.0, 1.7, func(character *core.Character) *core.Spell {
		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 18203},
			SpellSchool: core.SpellSchoolNature,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagPoison | core.SpellFlagPureDot,
			Dot: core.DotConfig{
				Aura: core.Aura{
					Label: "Poison (Venomspitter)",
				},
				TickLength:    time.Second * 2,
				NumberOfTicks: 15,

				OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
					dot.Snapshot(target, 7, isRollover)
				},

				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
				},
			},
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				result := spell.CalcAndDealOutcome(sim, target, spell.OutcomeMagicHit)
				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
			},
		})
	})

	// https://www.wowhead.com/classic/item=11603/vilerend-slicer
	// Forever: the proc wounds for 225, not Classic's 75 (foreverchanges.pro item 11603 and Wowhead Forever tooltip, spell 1320808, revealed Nov 18–19).
	itemhelpers.CreateWeaponCoHProcDamage(VilerendSlicer, "Vilerend Slicer", 1.0, 16405, core.SpellSchoolPhysical, 225, 0, 0, core.DefenseTypeMelee)

	// https://www.wowhead.com/classic/item=17075/viskag-the-bloodletter
	itemhelpers.CreateWeaponCoHProcDamage(ViskagTheBloodletter, "Vis'kag the Bloodletter", 0.6, 21140, core.SpellSchoolPhysical, 240, 0, 0, core.DefenseTypeMelee)

	// https://www.wowhead.com/classic/item=12792/volcanic-hammer
	// Chance on hit: Hurls a fiery ball that causes 100 to 128 Fire damage and an additional 18 damage over 6 sec.
	// Assumed 1 PPM
	// Forever: Fireball (18082) is 228 with variance 0.246, 200 to 256, and 12 every 2 sec for 6 sec,
	// at 1 PPM (wowsims/forever's client store and db.json).
	itemhelpers.CreateWeaponProcSpell(VolcanicHammer, "Volcanic Hammer", 1.0, func(character *core.Character) *core.Spell {
		minDamage, maxDamage, tickDamage := 100.0, 128.0, 6.0
		if character.Env.IsForever() {
			minDamage, maxDamage, tickDamage = 200, 256, 12
		}
		return character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 18082},
			SpellSchool: core.SpellSchoolFire,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			Dot: core.DotConfig{
				Aura: core.Aura{
					Label: "Fireball (Volcanic Hammer)",
				},
				TickLength:    2 * time.Second,
				NumberOfTicks: 3,

				OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
					dot.Snapshot(target, tickDamage, isRollover)
				},

				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
				},
			},

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				dmg := sim.Roll(minDamage, maxDamage)
				result := spell.CalcAndDealDamage(sim, target, dmg, spell.OutcomeMagicHitAndCrit)
				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
			},
		})
	})

	// https://www.wowhead.com/forever/item=13051/witchfury
	// Forever: Chance on hit: Shadow Bolt (18214), 150 Shadow. The item's chance-on-hit entry
	// carries 1.25 PPM (wowsims/forever's client store and db.json), but EV-0136 observes 1 PPM,
	// 1.02 [0.87, 1.16] on 215 procs in 4,525 hits of 6 wearers (Warcraft Logs). Not simulated
	// under Classic.
	itemhelpers.CreateWeaponCoHProcByRuleset(Witchfury, "Witchfury", core.SpellSchoolShadow,
		itemhelpers.WeaponProc{},
		itemhelpers.WeaponProc{PPM: 1, SpellID: 18214, DmgMin: 150},
		0, core.DefenseTypeMagic)

	// https://www.wowhead.com/classic/item=11920/wraith-scythe
	// Chance on hit: Steals 45 life from target enemy.
	// Forever's Drain Life (16414) steals 49 with no spell power coefficient, and twice as much
	// from Undead (effect 2, client 1.60.1.71037).
	core.RegisterItemConditions(WraithScythe, core.MobTypeCondition(proto.MobType_MobTypeUndead))
	// EV-0153: under Forever it procs 3.65 times a minute (wowsims/forever, Warcraft Logs).
	itemhelpers.CreateWeaponProcSpellByRuleset(WraithScythe, "Wraith Scythe", 1.0, 3.65, func(character *core.Character) *core.Spell {
		actionID := core.ActionID{SpellID: 16414}
		healthMetrics := character.NewHealthMetrics(actionID)
		forever := character.Env.IsForever()

		return character.RegisterSpell(core.SpellConfig{
			ActionID:         actionID,
			SpellSchool:      core.SpellSchoolShadow,
			DefenseType:      core.DefenseTypeMagic,
			ProcMask:         core.ProcMaskEmpty,
			BonusCoefficient: core.TernaryFloat64(forever, 0, 0.3),
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				damage := 45.0
				if forever {
					damage = core.TernaryFloat64(target.MobType == proto.MobType_MobTypeUndead, 98, 49)
				}
				result := spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeAlwaysHit)
				character.GainHealth(sim, result.Damage*character.RaidLevelPayoutShare(target), healthMetrics)
			},
		})
	})

	// https://www.wowhead.com/classic/item=19901/zulian-slicer
	// Chance on hit: Slices the enemy for 72 to 96 Nature damage.
	// The Forever item casts the original Zulian Slice (24251, ItemEffect 102799), not Season of
	// Discovery's 467738, and client 1.60.1.71619 dropped its spell power coefficient (1 to 0).
	itemhelpers.CreateWeaponCoHProcByRuleset(ZulianSlicer, "Zulian Slicer", core.SpellSchoolNature,
		itemhelpers.WeaponProc{PPM: 1.2, SpellID: 467738, DmgMin: 72, DmgRange: 24},
		itemhelpers.WeaponProc{PPM: 1.2, SpellID: 24251, DmgMin: 72, DmgRange: 24, NoSpellPower: true},
		0.35, core.DefenseTypeMelee)

	///////////////////////////////////////////////////////////////////////////
	//                                 Trinkets
	///////////////////////////////////////////////////////////////////////////

	// https://www.wowhead.com/forever/item=272437/adaptive-combat-assistant
	// Forever: Use: Damage Sigmoid (1291097) puts a shield on us that absorbs 450 damage of any
	// school for 15 sec. When the shield runs out before the 15 sec are up, Sigmoid Revenge
	// (1291099) deals 100 Nature damage with variance 0.2, 90 to 110, to the enemies in front of
	// us in melee range. 5 min
	// cooldown, and 15 sec on category 1141 ("Item - Burst Trinket") that the other Forever burst
	// trinkets share (client 1.60.1.70959 ItemEffect 232251, SpellEffect, SpellMisc and
	// SpellTargetRestrictions). The cooldown is the 5 min of server hotfix push 113769.
	//
	// The 15 sec is SpellMisc's DurationIndex 8, which SpellDuration has as 15000 ms. It isn't 8
	// sec. The tooltip reads "If this shield expires before $d", and $d is the shield's whole
	// duration, so the damage comes when hits use up the shield early. A shield that lasts its
	// full 15 sec does nothing.
	//
	// Sigmoid Revenge is a magic attack with no spell power coefficient, so it can miss and crit
	// like a spell. Its cone has no target cap, and we take it that every enemy is in front of us,
	// as we do for Chained Essence of Eranikus' cloud.
	//
	// The shield only breaks when we take damage. The DPS sim only hits us when the boss tanks us
	// or the encounter sets raid damage (raid_damage_hits_per_minute and raid_damage_per_hit), so
	// we only use it then. Without either it would do nothing but put the other burst trinkets on
	// their 15 sec cooldown.
	//
	// It goes after the other burst trinkets. At the pull we press the damage one first (Chained
	// Essence of Eranikus, Blackhand's Breadth) and the shield once the shared 15 sec are up, as a
	// player would. Pressed first, the shield cost about 4 DPS next to Chained Essence in a 45 sec
	// fight, because it held the cloud back for 15 sec.
	core.NewItemEffect(AdaptiveCombatAssistant, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}

		revenge := character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 1291099},
			SpellSchool: core.SpellSchoolNature,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
				for _, target := range sim.Encounter.ActiveTargetUnits {
					spell.CalcAndDealDamage(sim, target, sim.Roll(90, 110), spell.OutcomeMagicHitAndCrit)
				}
			},
		})

		shieldDuration := time.Second * 15
		shields := character.NewAbsorbArray(core.Aura{
			Label:    "Damage Sigmoid",
			ActionID: core.ActionID{SpellID: 1291097},
			Duration: shieldDuration,
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				// The shield ran out early when it goes before its 15 sec are up. At the end of
				// the fight every aura goes too, and that is not the shield breaking.
				if sim.CurrentTime < aura.StartedAt()+shieldDuration && sim.CurrentTime < sim.Duration {
					revenge.Cast(sim, character.CurrentTarget)
				}
			},
		})
		shield := shields.Get(&character.Unit)

		spell := character.RegisterSpell(core.SpellConfig{
			ActionID: core.ActionID{ItemID: AdaptiveCombatAssistant},
			ProcMask: core.ProcMaskEmpty,
			Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,

			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 5,
				},
				SharedCD: core.Cooldown{
					Timer:    character.GetOffensiveTrinketCD(),
					Duration: time.Second * 15,
				},
			},

			ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
				shield.Apply(sim, spell, 450)
			},
		})

		character.AddMajorCooldown(core.MajorCooldown{
			Type:     core.CooldownTypeDPS,
			Spell:    spell,
			Priority: core.CooldownPriorityLow,
			ShouldActivate: func(sim *core.Simulation, character *core.Character) bool {
				return takesHits(character)
			},
		})
	})

	// https://www.wowhead.com/forever/item=13965/blackhands-breadth
	// Forever: Equip: 1% crit with melee and ranged attacks (1318954, the item's stats). Use: Marks
	// the target (1318944), and our melee, ranged and spell hits on it crit 5% more often for 20
	// sec. "This effect is doubled against Orcs and Ogres." 5 min cooldown, and 20 sec on category
	// 1141 ("Item - Burst Trinket") that the other Forever burst trinkets share (client
	// 1.60.1.70959 ItemEffect 231535, SpellEffect and SpellCategories, and the user's in-game
	// tooltip of 2026-11-20).
	//
	// The mark is aura 306 (crit chance taken from the caster), with no school or attack type in
	// its effect. The game adds that aura to the caster's melee, ranged and spell crit rolls alike,
	// so our Lightning Bolts and Flame Shock ticks crit more on the marked target too. Only our
	// own hits count, not those of the rest of the raid.
	//
	// Server hotfix push 114402 (Blizzard's Nov 25 hotfixes: "can no longer be resisted") makes
	// the mark Physical (SpellMisc 864728 SchoolMask 32 -> 1) with no defense type (SpellCategories
	// 188830 DefenseType 1 -> 0), so it no longer rolls hit and always lands. The 10% against Orcs and
	// Ogres follows the target's mob_family. The client has no number for it, so we take the
	// tooltip's word that it doubles.
	//
	// Classic's Blackhand's Breadth (2% crit, no use) gets no use effect here.
	core.RegisterItemConditions(BlackhandsBreadth, core.ConditionVsOrcsOrOgres)
	core.NewItemEffect(BlackhandsBreadth, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}

		marks := character.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
			bonus := 0.05
			if target.MobFamily == proto.MobFamily_MobFamilyOrc || target.MobFamily == proto.MobFamily_MobFamilyOgre {
				bonus *= 2
			}
			return target.GetOrRegisterAura(core.Aura{
				Label:    fmt.Sprintf("Blackhand's Breadth-%d", character.UnitIndex),
				ActionID: core.ActionID{SpellID: 1318944},
				Duration: time.Second * 20,
				OnGain: func(aura *core.Aura, sim *core.Simulation) {
					character.AddCritChanceAgainst(aura.Unit, bonus)
				},
				OnExpire: func(aura *core.Aura, sim *core.Simulation) {
					character.AddCritChanceAgainst(aura.Unit, -bonus)
				},
			})
		})

		spell := character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{ItemID: BlackhandsBreadth},
			SpellSchool: core.SpellSchoolPhysical,
			DefenseType: core.DefenseTypeNone,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,

			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 5,
				},
				SharedCD: core.Cooldown{
					Timer:    character.GetOffensiveTrinketCD(),
					Duration: time.Second * 20,
				},
			},

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.CalcAndDealOutcome(sim, target, spell.OutcomeAlwaysHit)
				marks.Get(target).Activate(sim)
			},
		})

		character.AddMajorCooldown(core.MajorCooldown{
			Type:  core.CooldownTypeDPS,
			Spell: spell,
		})
	})

	// https://www.wowhead.com/forever/item=280032/bolts-charged-eyeball
	// Forever: Equip: Grounded Electroshocks (1311505). Dealing damage has a chance, at most once
	// every 3 sec, to deal 60 Nature damage (Grounded Electroshock, 1315996) to you or your current
	// target (client 1.60.1.70938 SpellAuraOptions and SpellEffect).
	//
	// The client data says 15%, but the game procs it at half that. In the user's Enhancement log of
	// 2026-11-19 (BRS, 1518 hits and ticks off cooldown), 117 of them procced, which is 7.7%. Swings,
	// spells, imbue procs and Flame Shock ticks all procced at about the same rate. So we use 7.5%.
	//
	// The aura's proc flags count melee and ranged attacks, harmful spells and periodic damage, so
	// we let every damaging hit and tick of ours roll, but not the item procs that suppress equip
	// procs. The shock is a magic attack with no spell power coefficient, so it can miss and crit
	// like a spell.
	//
	// In the same log, 36 of the 117 shocks hit us and 81 hit the target (30%, 95% 22 to 39%). We send
	// 25% of the shocks at us since 2026-12-22 (the Handler below). A shock
	// that hits us only costs the 60 damage it would have dealt, because the DPS sim does not
	// track our health against it, so we skip it.
	//
	// The shock deals 3 times as much (180) to a Dinosaur target (Target.mob_family). The client
	// has the 3 as the second effect of Grounded Electroshocks (1311505), and the tooltip says
	// "Deals 3 times as much damage to Dinosaurs".
	core.RegisterItemConditions(BoltsChargedEyeball, core.ConditionVsDinosaurs)
	core.NewItemEffect(BoltsChargedEyeball, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}

		shock := character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 1315996},
			SpellSchool: core.SpellSchoolNature,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				damage := 60.0
				if target.MobFamily == proto.MobFamily_MobFamilyDinosaur {
					damage *= 3
				}
				spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMagicHitAndCrit)
			},
		})

		core.MakePermanent(core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:              "Grounded Electroshocks",
			ActionID:          core.ActionID{SpellID: 1311505},
			Callback:          core.CallbackOnSpellHitDealt | core.CallbackOnPeriodicDamageDealt,
			Outcome:           core.OutcomeLanded,
			ProcMask:          core.ProcMaskDirect | core.ProcMaskDamageProc,
			SpellFlagsExclude: core.SpellFlagSuppressEquipProcs,
			ProcChance:        0.075,
			ICD:               time.Second * 3,
			Handler: func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
				// 25% of procs hit the wielder (user ruling 2026-12-22): Forever's Warcraft Logs read 25.7%
				// (20.6 to 31.6) and wowsims/forever's EV-0202 26.3% of 6,831; it was 30%.
				if sim.Proc(0.25, "Grounded Electroshock hits the wielder") {
					return
				}
				shock.Cast(sim, character.CurrentTarget)
			},
		}))
	})

	// https://www.wowhead.com/forever/item=12930/briarwood-reed
	// Forever: Equip 1318326 gives 15 spell damage and healing, which the item's stats carry.
	// "This effect is doubled in Marsh and Swamp areas." The client does that with a second
	// equip (1318327), 15 more, that only works in area group 9162 (Dustwallow Marsh, Swamp of
	// Sorrows, Wetlands and other wet zones, client 1.60.1.70959 SpellCastingRequirements). So we
	// add 15 when the encounter's outdoor_terrain is Swamp.
	core.NewItemEffect(BriarwoodReed, func(agent core.Agent) {
		addTerrainStats(agent.GetCharacter(), stats.Stats{stats.SpellPower: 15}, proto.OutdoorTerrain_OutdoorTerrainSwamp)
	})
	core.RegisterItemConditions(BriarwoodReed, core.ConditionInMarshOrSwamp)

	// https://www.wowhead.com/classic/item=11832/burst-of-knowledge
	// Use: Reduces mana cost of all spells by 100 for 10 sec. 6 min cooldown under Forever (client
	// 1.60.1.71619 ItemEffect), 15 min before.
	core.NewItemEffect(BurstOfKnowledge, func(agent core.Agent) {
		character := agent.GetCharacter()
		cooldown := core.TernaryDuration(character.Env.IsForever(), time.Minute*6, time.Minute*15)

		aura := character.GetOrRegisterAura(core.Aura{
			ActionID: core.ActionID{ItemID: BurstOfKnowledge},
			Label:    "Burst of Knowledge",
			Duration: time.Second * 10,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				for _, spell := range aura.Unit.Spellbook {
					if spell.Cost != nil && spell.Cost.CostType() == core.CostTypeMana {
						spell.Cost.FlatModifier -= 100
					}
				}
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				for _, spell := range aura.Unit.Spellbook {
					if spell.Cost != nil && spell.Cost.CostType() == core.CostTypeMana {
						spell.Cost.FlatModifier += 100
					}
				}
			},
		})

		spell := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID: core.ActionID{ItemID: BurstOfKnowledge},
			ProcMask: core.ProcMaskEmpty,
			Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,

			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: cooldown,
				},
			},

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				aura.Activate(sim)
			},
		})

		character.AddMajorCooldown(core.MajorCooldown{
			Type:  core.CooldownTypeMana,
			Spell: spell,
		})
	})

	// https://www.wowhead.com/forever/item=10455/chained-essence-of-eranikus
	// Forever: Use: Cloud of Chained Essence (12766) puts a poison cloud around us for 20 sec, and
	// every enemy inside takes 140 Nature damage every 2 sec (1300240). 10 min cooldown, and 20 sec
	// on category 1141 ("Item - Burst Trinket"), which the other Forever on-use trinkets share
	// (client 1.60.1.70938 ItemEffect 99093, SpellEffect and SpellDuration).
	//
	// The cloud ends at 20 sec, just before a 10th tick would land. In our logs of Nov 12 and
	// 13 the cloud put its debuff on each enemy about 0.1 sec after the use, and each enemy took 9
	// ticks of 140 before the debuff went with the cloud. The ticks have no spell power coefficient.
	//
	// The ticks crit for 1.5x (210), but far less often than our spells. Over our logs of Nov 12
	// to 24, 57 of 2151 ticks crit (2.7%) while our spell crit was about 17%, so the chance doesn't
	// come from our crit. We roll a fixed 2.7% (the 2026-11-26 log audit).
	//
	// The cloud's debuff never misses. Its spell has no defense type in the client (no
	// SpellCategories row), and in the Nov 13 log it landed on all 85 enemies it was cast on.
	//
	// The ticks are never resisted in part either. Over our logs of Nov 11 to Dec 2, none of 3665
	// ticks lost any damage to a resist, so each tick deals its full 140.
	//
	// The cloud has no target cap, so it hits every enemy in it. It stays where we dropped it and
	// reaches chainedEssenceRadius from there, so from further away it hits nothing and we never
	// press it on our own. In melee we take it that the boss stays in it for the whole 20 sec.
	//
	// A Troll target (Target.mob_family) takes twice as much from each tick (280). The client has
	// the 2 as the second effect of the tick spell (1300240), and the tooltip says "Deals 2 times
	// as much damage to Trolls".
	//
	// Classic's version (Poison Cloud, 50 Nature every 5 sec for 45 sec, a 1 sec cast and a 15 min
	// cooldown) is not modeled.
	core.RegisterItemConditions(ChainedEssenceOfEranikus, core.ConditionVsTrolls)
	core.NewItemEffect(ChainedEssenceOfEranikus, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}

		const tickCritChance = 57.0 / 2151
		// The enemies in reach when we drop the cloud. In a raid fight every enemy stands at the
		// target, DistanceFromTarget from us. In a leveling session TargetsNear measures each mob.
		inCloud := func(sim *core.Simulation) []*core.Unit {
			if !sim.Encounter.IsLeveling() && character.DistanceFromTarget > chainedEssenceRadius {
				return nil
			}
			return sim.Encounter.TargetsNear(sim, nil, chainedEssenceRadius)
		}
		var cloud *core.Spell
		tickOutcome := func(sim *core.Simulation, result *core.SpellResult, _ *core.AttackTable) {
			metrics := &cloud.SpellMetrics()[result.Target.UnitIndex]
			resisted := result.DidResist()
			if sim.Proc(tickCritChance, "Cloud of Chained Essence Crit") {
				result.Outcome = core.OutcomeCrit
				result.Damage *= 1.5
				metrics.CritTicks++
				if resisted {
					metrics.ResistedCritTicks++
				}
				return
			}
			result.Outcome = core.OutcomeHit
			metrics.Ticks++
			if resisted {
				metrics.ResistedTicks++
			}
		}

		cloud = character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 1300240},
			SpellSchool: core.SpellSchoolNature,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell | core.SpellFlagPureDot | core.SpellFlagIgnoreResists,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			Dot: core.DotConfig{
				Aura: core.Aura{
					Label: "Cloud of Chained Essence",
				},
				NumberOfTicks: 9,
				TickLength:    time.Second * 2,
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					damage := 140.0
					if target.MobFamily == proto.MobFamily_MobFamilyTroll {
						damage *= 2
					}
					dot.Spell.CalcAndDealPeriodicDamage(sim, target, damage, tickOutcome)
				},
			},

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.CalcAndDealOutcome(sim, target, spell.OutcomeAlwaysHit)
				spell.Dot(target).Apply(sim)
			},
		})

		spell := character.RegisterSpell(core.SpellConfig{
			ActionID: core.ActionID{ItemID: ChainedEssenceOfEranikus},
			ProcMask: core.ProcMaskEmpty,
			Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,

			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 10,
				},
				SharedCD: core.Cooldown{
					Timer:    character.GetOffensiveTrinketCD(),
					Duration: time.Second * 20,
				},
			},

			ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
				for _, target := range inCloud(sim) {
					cloud.Cast(sim, target)
				}
			},
		})

		character.AddMajorCooldown(core.MajorCooldown{
			Type:  core.CooldownTypeDPS,
			Spell: spell,
			ShouldActivate: func(sim *core.Simulation, _ *core.Character) bool {
				return len(inCloud(sim)) > 0
			},
		})
	})

	// https://www.wowhead.com/classic/item=22268/draconic-infused-emblem
	// Use: Increases your spell damage by up to 100 and your healing by up to 190 for 15 sec. (1 Min, 30 Sec Cooldown)
	//
	// Forever has no use. Its equip (1318931) is "Chance on harmful spellcast to increase your
	// spell damage and healing by up to 35 for 10 sec. This spell damage increase is doubled
	// against Dragonkin." The buff (1318930) gives 35 spell damage and 35 healing, and 35 more
	// spell damage against Dragonkin (aura 180 with creature type mask 2). It lasts 10 sec
	// (DurationIndex 1) and the proc has no cooldown (client 1.60.1.70959).
	//
	// The client's proc chance reads 100, a placeholder the tooltip's "chance" contradicts. We use
	// the 8% that wowsims/forever measured in Forever dungeon logs (their EV-0115). It rolls once
	// for each target a harmful spell of ours lands on. Damage over time ticks and spells that
	// come from a proc, like Flametongue Weapon's, don't roll.
	core.NewItemEffect(DraconicInfusedEmblem, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			core.RegisterTemporaryStatsOnUseCD(character, fmt.Sprintf("ItemActive-%d", DraconicInfusedEmblem),
				stats.Stats{stats.SpellDamage: 100, stats.HealingPower: 190}, time.Second*15, core.SpellConfig{
					ActionID: core.ActionID{ItemID: DraconicInfusedEmblem},
					Flags:    core.SpellFlagOffensiveEquipment,
					Cast: core.CastConfig{
						CD: core.Cooldown{
							Timer:    character.NewTimer(),
							Duration: time.Second * 90,
						},
						SharedCD: core.Cooldown{
							Timer:    character.GetOffensiveTrinketCD(),
							Duration: time.Second * 15,
						},
					},
				})
			return
		}

		dragonkin := core.FilterSlice(character.Env.Encounter.TargetUnits, func(unit *core.Unit) bool {
			return unit.MobType == proto.MobType_MobTypeDragonkin
		})
		bonus := stats.Stats{stats.SpellPower: 35}
		buff := character.RegisterAura(core.Aura{
			ActionID: core.ActionID{SpellID: 1318930},
			Label:    "Draconic Infused Emblem",
			Duration: time.Second * 10,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				character.AddStatsDynamic(sim, bonus)
				for _, target := range dragonkin {
					for _, at := range character.AttackTables[target.UnitIndex] {
						at.BonusSpellDamageTaken += 35
					}
				}
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				character.AddStatsDynamic(sim, bonus.Multiply(-1))
				for _, target := range dragonkin {
					for _, at := range character.AttackTables[target.UnitIndex] {
						at.BonusSpellDamageTaken -= 35
					}
				}
			},
		})

		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:       "Draconic Infused Emblem Trigger",
			Callback:   core.CallbackOnSpellHitDealt,
			ProcMask:   core.ProcMaskSpellDamage,
			Outcome:    core.OutcomeLanded,
			ProcChance: 0.08,
			Handler: func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
				buff.Activate(sim)
			},
		})
	})
	core.RegisterItemConditions(DraconicInfusedEmblem, core.MobTypeCondition(proto.MobType_MobTypeDragonkin))

	// https://www.wowhead.com/classic/item=19288/darkmoon-card-blue-dragon
	// Equip: 2% chance on successful spellcast to allow 100% of your Mana regeneration to continue while casting for 15 sec.
	// Forever: Aura of the Blue Dragon (23684) raises Spirit by 150 for 15 sec instead (wowsims/forever's
	// client store: A_MOD_STAT misc 4, 150). Wago hotfix push 114044 (2026-11-16) raised the trigger's
	// (23688) ProcChance from 2 to 3. The same push set the buff's own ProcChance (23684) from 100 to 2,
	// but the buff has no proc flags, so that number only feeds its tooltip.
	core.NewItemEffect(DarkmoonCardBlueDragon, func(agent core.Agent) {
		character := agent.GetCharacter()

		actionID := core.ActionID{SpellID: 23688}

		procAura := character.GetOrRegisterAura(core.Aura{
			Label:    "Aura of the Blue Dragon",
			ActionID: actionID,
			Duration: time.Second * 15,
		})
		if character.Env.IsForever() {
			procAura.AttachStatBuff(stats.Spirit, 150)
		} else {
			procAura.AttachAdditivePseudoStatBuff(&character.PseudoStats.SpiritRegenRateCasting, 1)
		}

		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:       "Aura of the Blue Dragon Trigger",
			Callback:   core.CallbackOnCastComplete,
			ProcMask:   core.ProcMaskSpellDamage | core.ProcMaskSpellHealing,
			ProcChance: core.TernaryFloat64(character.Env.IsForever(), .03, .02),
			Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				procAura.Activate(sim)
			},
		})
	})

	// https://www.wowhead.com/classic/item=19287/darkmoon-card-heroism
	// Equip: Sometimes heals bearer of 120 to 180 damage when damaging an enemy in melee.
	// Forever: wago hotfix push 114044 (2026-11-16) raised the heal's (23682) EffectBasePointsF from 150
	// to 198 and kept its Variance of 0.4, which rolls base * (1 +- 0.2): 150 gave the old 120 to 180,
	// and 198 gives 158.4 to 237.6, so 158 to 238. The push also says it procs twice as often in
	// Strongholds and Cities, which our raid and dungeon fights aren't, so the rate stays as it is.
	core.NewItemEffect(DarkmoonCardHeroism, func(agent core.Agent) {
		character := agent.GetCharacter()
		healMin, healMax := 120.0, 180.0
		if character.Env.IsForever() {
			healMin, healMax = 158, 238
		}

		actionID := core.ActionID{SpellID: 23689}
		healthMetrics := character.NewHealthMetrics(actionID)

		procSpell := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    actionID,
			SpellSchool: core.SpellSchoolHoly,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				character.GainHealth(sim, sim.Roll(healMin, healMax), healthMetrics)
			},
		})

		// Under Forever only a melee hit that deals damage rolls, and Lacerate's direct hit never does
		// (user ruling 2026-12-28, Forever's Warcraft Logs): no procs from Sunder Armor (0 of 666),
		// Demoralizing Shout or Roar (0 of 370), Faerie Fire (0 of 56), Taunt or Growl (0 of 90),
		// fully absorbed white swings (0 of 47), Lacerate's hit (0 of 186) or its ticks (0 of 461),
		// Thorns (0 of 637) or Deep Wounds (0 of 328). Ticks and Thorns don't roll in the sim anyway.
		// Before, every landed melee hit rolled, a hit for 0 damage too.
		forever := character.Env.IsForever()
		trigger := core.ProcTrigger{
			Name:              "Heroism Trigger",
			Callback:          core.CallbackOnSpellHitDealt,
			Outcome:           core.OutcomeLanded,
			ProcMask:          core.ProcMaskMelee,
			SpellFlagsExclude: core.SpellFlagSuppressEquipProcs,
			Harmful:           forever,
			PPM:               2,
			Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				procSpell.Cast(sim, spell.Unit)
			},
		}
		aura := core.Aura{
			Label:    trigger.Name,
			Duration: core.NeverExpires,
			OnReset: func(aura *core.Aura, sim *core.Simulation) {
				aura.Activate(sim)
			},
		}
		core.ApplyProcTriggerCallback(&character.Unit, &aura, trigger)
		if forever {
			roll := aura.OnSpellHitDealt
			aura.OnSpellHitDealt = func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if !slices.Contains(foreverLacerateSpellIDs, spell.ActionID.SpellID) {
					roll(aura, sim, spell, result)
				}
			}
		}
		character.GetOrRegisterAura(aura)
	})

	// https://www.wowhead.com/classic/item=19289/darkmoon-card-maelstrom
	// Equip: Chance to strike your melee target with lightning for 200 to 300 Nature damage.
	// Forever: wago hotfix push 114044 (2026-11-16) added a second effect to 23686 (dummy aura, 2) that
	// doubles the damage to Aquatic enemies. No boss we sim is Aquatic, so it's left out. The same push
	// dropped the damage spell's (23687) own ProcChance row, which never set the trigger's rate.
	core.NewItemEffect(DarkmoonCardMaelstrom, func(agent core.Agent) {
		character := agent.GetCharacter()

		actionID := core.ActionID{SpellID: 23686}

		procSpell := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    actionID,
			SpellSchool: core.SpellSchoolNature,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.CalcAndDealDamage(sim, target, sim.Roll(200, 300), spell.OutcomeMagicHitAndCrit)
			},
		})

		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:              "Lightning Strike Trigger",
			Callback:          core.CallbackOnSpellHitDealt,
			Outcome:           core.OutcomeLanded,
			ProcMask:          core.ProcMaskMelee,
			SpellFlagsExclude: core.SpellFlagSuppressEquipProcs,
			PPM:               1.0,
			Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				procSpell.Cast(sim, result.Target)
			},
		})
	})

	// https://www.wowhead.com/classic/item=21180/earthstrike
	// Use: Increases your melee and ranged attack power by 280.  Effect lasts for 20 sec. (2 Min Cooldown)
	core.NewSimpleStatOffensiveTrinketEffect(Earthstrike, stats.Stats{stats.AttackPower: 280, stats.RangedAttackPower: 280}, time.Second*20, time.Second*120)

	// https://www.wowhead.com/classic/item=18815/essence-of-the-pure-flame
	// Equip: When struck in combat inflicts 13 Fire damage to the attacker.
	core.NewItemEffect(EssenceOfThePureFlame, func(agent core.Agent) {
		character := agent.GetCharacter()

		procSpell := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 23266},
			SpellSchool: core.SpellSchoolFire,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.CalcAndDealDamage(sim, target, 13, spell.OutcomeAlwaysHit)
			},
		})

		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:     "Fiery Aura Proc",
			Callback: core.CallbackOnSpellHitTaken,
			Outcome:  core.OutcomeLanded,
			ProcMask: core.ProcMaskMelee, // TODO: Unsure if this means melee attacks or all attacks
			Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				procSpell.Cast(sim, spell.Unit)
			},
		})
	})

	// https://www.wowhead.com/forever/item=274760/everlook-delivery-bot
	// Forever: Use: marks the target for 20 sec (1295271), and once 6 to 8 spells or attacks have
	// landed on it, the bot delivers 467 Fire damage (1295633) and the mark goes. The count is
	// rolled as the mark goes on, between its first two effects, and the mark's proc flags count
	// every landed direct melee, ranged and harmful spell hit taken, from anyone. The delivery
	// cannot crit and flies at 10 yards a second. 5 min cooldown, and 20 sec on category 1141, which
	// the other Forever on-use trinkets share (wowsims/forever's client store and db.json). The
	// tooltip halves the count in snowy areas, which the row names no area for, so the sim does
	// not.
	core.NewItemEffect(EverlookDeliveryBot, func(agent core.Agent) {
		character := agent.GetCharacter()

		delivery := character.RegisterSpell(core.SpellConfig{
			ActionID:     core.ActionID{SpellID: 1295633},
			SpellSchool:  core.SpellSchoolFire,
			DefenseType:  core.DefenseTypeMagic,
			ProcMask:     core.ProcMaskEmpty,
			Flags:        core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,
			MissileSpeed: 10,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				result := spell.CalcDamage(sim, target, 467, spell.OutcomeMagicHit)
				spell.WaitTravelTime(sim, func(sim *core.Simulation) {
					spell.DealDamage(sim, result)
				})
			},
		})

		marks := character.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
			var needed int32
			return target.RegisterAura(core.Aura{
				Label:     "Everlook Delivery Bot-" + character.Label,
				ActionID:  core.ActionID{SpellID: 1295271},
				Duration:  time.Second * 20,
				MaxStacks: 99,
				OnGain: func(aura *core.Aura, sim *core.Simulation) {
					needed = 6 + int32(sim.RandomFloat("Everlook Delivery Bot")*3)
				},
				OnSpellHitTaken: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
					if !result.Landed() || spell == delivery {
						return
					}
					aura.AddStack(sim)
					if aura.GetStacks() >= needed {
						aura.Deactivate(sim)
						delivery.Cast(sim, aura.Unit)
					}
				},
			})
		})

		spell := character.RegisterSpell(core.SpellConfig{
			ActionID: core.ActionID{ItemID: EverlookDeliveryBot},
			ProcMask: core.ProcMaskEmpty,
			Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,

			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 5,
				},
				SharedCD: core.Cooldown{
					Timer:    character.GetOffensiveTrinketCD(),
					Duration: time.Second * 20,
				},
			},

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				marks.Get(target).Activate(sim)
			},
		})

		character.AddMajorCooldown(core.MajorCooldown{
			Type:  core.CooldownTypeDPS,
			Spell: spell,
		})
	})

	// Weapon effects we leave unmodelled (Phase 0 check, client 1.60.1.71037):
	//   - Book of the Dead's (13353) Forever equip aura (1298517) is a dummy whose effect the client
	//     doesn't say. Its skeleton is modelled since 2026-12-30, below Barov Peasant Caller.
	//   - Demonfork (12621) drains 10 health a second for 5s (16603): 50 damage a proc at an
	//     unknown rate.
	//   - Julie's Dagger (6660) heals, and Hammer of the Titans (12796) and The Unstoppable Force
	//     (19323) only stun, so they deal nothing to a boss.
	// Jewelry uses we leave unmodelled (Phase 0 check, client 1.60.1.71037):
	//   - Arcanite Dragonling (16022) summons a dragonling for 60s. The client has neither its
	//     spells nor its cast rate, so we can't say what it deals. (Cannonball Runner's cannon is
	//     modelled from logs since 2026-12-18, below Smokey's Lighter.)
	//   - Six Demon Bag (7734) picks its spell on the server. The client has only a dummy effect.
	//   - Ramstein's Lightning Bolts (13515) is a 2s stun in Forever (1299443), no damage.
	//   - The rest are defensive or out of combat: absorbs, heals, reflectors, resistances,
	//     dispels, teleports, speed, roots and fishing.
	// https://www.wowhead.com/classic/item=11905/linkens-boomerang
	// Forever: Use: Linken's Boomerang (15712) deals 150 Physical damage, varying by 49% (113 to
	// 187), and disarms the target for 10 sec and knocks it down for 2 sec. 3 min cooldown, and 10
	// sec on category 1141 ("Item - Burst Trinket"), which the other on-use trinkets share (client
	// 1.60.1.71037 ItemEffect, SpellEffect). The spell has no SpellCategories row, so no defense
	// type: it can't miss or crit. Armor still reduces it. The disarm and knockdown do nothing
	// to a boss in the sim, so we leave them out.
	core.NewItemEffect(LinkensBoomerang, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}

		spell := character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{ItemID: LinkensBoomerang},
			SpellSchool: core.SpellSchoolPhysical,
			DefenseType: core.DefenseTypeNone,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 3,
				},
				SharedCD: core.Cooldown{
					Timer:    character.GetOffensiveTrinketCD(),
					Duration: time.Second * 10,
				},
			},

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.CalcAndDealDamage(sim, target, sim.Roll(113, 187), spell.OutcomeAlwaysHit)
			},
		})

		character.AddMajorCooldown(core.MajorCooldown{
			Type:  core.CooldownTypeDPS,
			Spell: spell,
		})
	})

	// https://www.wowhead.com/classic/item=14134/cloak-of-fire
	// Forever: Use: Cloak of Fire (18364) burns every enemy near you for 25 Fire damage every 5 sec
	// for 15 sec (18374, 3 ticks). 2 min cooldown, no shared category (client 1.60.1.71037
	// ItemEffect, SpellEffect). 18374 has no SpellCategories row, so no defense type: the ticks
	// can't miss or crit. We give it the magic one anyway, since a tick's crit check needs one
	// whenever an effect lets ticks crit. We burn every target, as for the other area uses.
	core.NewItemEffect(CloakOfFire, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}

		burn := character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 18374},
			SpellSchool: core.SpellSchoolFire,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell | core.SpellFlagPureDot,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			Dot: core.DotConfig{
				Aura: core.Aura{
					Label: "Cloak of Fire",
				},
				NumberOfTicks: 3,
				TickLength:    time.Second * 5,
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.Spell.CalcAndDealPeriodicDamage(sim, target, 25, dot.OutcomeTick)
				},
			},

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.CalcAndDealOutcome(sim, target, spell.OutcomeAlwaysHit)
				spell.Dot(target).Apply(sim)
			},
		})

		spell := character.RegisterSpell(core.SpellConfig{
			ActionID: core.ActionID{ItemID: CloakOfFire},
			ProcMask: core.ProcMaskEmpty,
			Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,

			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 2,
				},
			},

			ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
				for _, target := range sim.Encounter.ActiveTargetUnits {
					burn.Cast(sim, target)
				}
			},
		})

		character.AddMajorCooldown(core.MajorCooldown{
			Type:  core.CooldownTypeDPS,
			Spell: spell,
		})
	})

	// https://www.wowhead.com/forever/item=274759/everlook-pathcarver
	// Forever: Use: Prototype Pathcarver (1295270) deals 607 Physical damage split between up to 4
	// enemies within 4 yards of the target, from up to 8 yards away. 5 min cooldown, and 15 sec on
	// category 1141 ("Item - Burst Trinket"), which the other Forever on-use trinkets share (client
	// 1.60.1.70938 ItemEffect 234057, SpellEffect, SpellRange 484 and SpellRadius 26).
	//
	// The spell is Physical but has the magic defense type (SpellCategories DefenseType 1), so it
	// rolls spell hit and spell crit and deals 150% on a crit, and armor still reduces it. It has
	// no attack power or spell power coefficient. We leave out the doubled damage to Plants, since
	// our targets have no such type.
	core.NewItemEffect(EverlookPathcarver, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}

		results := make([]*core.SpellResult, 4)

		spell := character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{ItemID: EverlookPathcarver},
			SpellSchool: core.SpellSchoolPhysical,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 5,
				},
				SharedCD: core.Cooldown{
					Timer:    character.GetOffensiveTrinketCD(),
					Duration: time.Second * 15,
				},
			},

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				hits := results[:sim.Encounter.AoETargetCount(int32(len(results)))]
				damage := 607 / float64(len(hits))
				for idx := range hits {
					hits[idx] = spell.CalcDamage(sim, target, damage, spell.OutcomeMagicHitAndCrit)
					target = character.Env.NextTargetUnit(target)
				}
				for _, result := range hits {
					spell.DealDamage(sim, result)
				}
			},
		})

		character.AddMajorCooldown(core.MajorCooldown{
			Type:  core.CooldownTypeDPS,
			Spell: spell,
		})
	})

	// https://www.wowhead.com/classic/item=21473/eye-of-moam
	// Use: Increases damage done by magical spells and effects by up to 50, and decreases the magical resistances of your spell targets by 100 for 30 sec. (3 Min Cooldown)
	core.NewSimpleStatOffensiveTrinketEffect(EyeOfMoam, stats.Stats{stats.SpellDamage: 50, stats.SpellPenetration: 100}, time.Second*30, time.Minute*3)

	// https://www.wowhead.com/forever/item=13968/eye-of-the-beast
	// Forever: Equip: 1% spell crit (1318956, the item's stats). Use: 7% spell hit for 20 sec
	// (1287840, aura 55). 5 min cooldown, and 20 sec on category 1141 ("Item - Burst Trinket")
	// that the other Forever burst trinkets share (client 1.60.1.70959 ItemEffect 231536 and
	// SpellEffect). Our log of 2026-11-14 shows another player wearing the buff. Classic's Eye of
	// the Beast (2% spell crit, no use) gets no use effect here.
	core.NewItemEffect(EyeOfTheBeast, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}
		registerForeverStatTrinket(character, EyeOfTheBeast, stats.Stats{stats.SpellHit: 7 * core.SpellHitRatingPerHitChance},
			time.Second*20, time.Minute*5, time.Second*20)
	})

	// Hand of Justice procs on 1% of landed melee hits under Forever, and 2% in Classic.
	//
	// wowhead Forever's spell tooltip says "1% chance on Melee hit to gain 1 extra attack.
	// Attacks against Dwarves are 3 times as likely to activate this effect." The Forever
	// client (70291) gives the proc 3% with the 2 sec cooldown, so we take it that the
	// server keeps a third of the procs against anyone but Dwarves (the user, 2026-10-10).
	//
	// A target with the Dwarf family gets the full 3%. We take it that Dark Iron Dwarves count,
	// as in Blackrock Depths, but that is not confirmed (notes.md, Need to Verify).
	handOfJusticeChance := func(sim *core.Simulation, target *core.Unit) float64 {
		if !sim.IsForever() {
			return 0.02
		}
		if target.MobFamily == proto.MobFamily_MobFamilyDwarf {
			return 0.03
		}
		return 0.01
	}
	core.RegisterItemConditions(HandOfJustice, core.ConditionVsDwarves)
	core.NewItemEffect(HandOfJustice, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.AutoAttacks.AutoSwingMelee {
			return
		}

		icd := core.Cooldown{
			Timer:    character.NewTimer(),
			Duration: time.Second * 2,
		}

		character.GetOrRegisterAura(core.Aura{
			Label:    "Hand of Justice",
			Duration: core.NeverExpires,
			OnReset: func(aura *core.Aura, sim *core.Simulation) {
				aura.Activate(sim)
			},
			OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if spell.Flags.Matches(core.SpellFlagSuppressEquipProcs) {
					return
				}
				// Under Forever only a landed hit that deals damage rolls it, so Sunder Armor, Rend's,
				// Rupture's and Garrote's landings and Death Mark don't (user ruling 2026-12-27;
				// Forever's Warcraft Logs: 0 of 971 lone Sunder Armors against 13.8 due, 0 of 118
				// Rends; wowsims/forever's RequireDamageDealt, EV-0195).
				if sim.IsForever() && result.Damage <= 0 {
					return
				}
				if result.Landed() && spell.ProcMask.Matches(core.ProcMaskMelee) && icd.IsReady(sim) && sim.Proc(handOfJusticeChance(sim, result.Target), "HandOfJustice") {
					icd.Use(sim)
					aura.Unit.AutoAttacks.ExtraMHAttackProc(sim, 1, core.ActionID{SpellID: 15600}, spell)
				}
			},
		})
	})

	// https://www.wowhead.com/forever/item=249469/frozen-heart-of-the-mountain
	// Forever: Use: Chthonic Power (1249110), 29 Frost and Shadow damage (misc 48) for 15 sec. 5 min
	// cooldown, 15 sec on the shared trinket category (wowsims/forever's client store and db.json).
	//
	// "This effect is doubled in Snowy areas" (the spell's tooltip, client 1.60.1.70959). So we
	// give 58 when the encounter's outdoor_terrain is Snow.
	core.RegisterItemConditions(FrozenHeartOfTheMountain, core.ConditionInSnow)
	core.NewItemEffect(FrozenHeartOfTheMountain, func(agent core.Agent) {
		character := agent.GetCharacter()
		bonus := 29.0
		if character.Env.Encounter.OutdoorTerrain == proto.OutdoorTerrain_OutdoorTerrainSnow {
			bonus *= 2
		}
		registerForeverStatTrinket(character, FrozenHeartOfTheMountain, stats.Stats{stats.FrostPower: bonus, stats.ShadowPower: bonus},
			time.Second*15, time.Minute*5, time.Second*15)
	})

	// https://www.wowhead.com/forever/item=270226/golden-banana
	// Forever: Use: Monkey Business (1287571), 16 to all stats for 15 sec. 5 min cooldown, 15 sec on
	// the shared trinket category (wowsims/forever's client store and db.json).
	//
	// "Effect and duration are doubled in Forest and Grassland areas" (the spell's tooltip, client
	// 1.60.1.70959). So when the encounter's outdoor_terrain is Forest or Grassland we give 32 to
	// all stats for 30 sec. The other burst trinkets still wait only the category's 15 sec
	// (ItemEffect 231489), since the doubling is on the buff and not on the item.
	core.RegisterItemConditions(GoldenBanana, core.ConditionInForestOrGrassland)
	core.NewItemEffect(GoldenBanana, func(agent core.Agent) {
		character := agent.GetCharacter()
		bonus, duration := 16.0, time.Second*15
		switch character.Env.Encounter.OutdoorTerrain {
		case proto.OutdoorTerrain_OutdoorTerrainForest, proto.OutdoorTerrain_OutdoorTerrainGrassland:
			bonus, duration = bonus*2, duration*2
		}
		registerForeverStatTrinket(character, GoldenBanana, stats.Stats{
			stats.Strength:  bonus,
			stats.Agility:   bonus,
			stats.Stamina:   bonus,
			stats.Intellect: bonus,
			stats.Spirit:    bonus,
		}, duration, time.Minute*5, time.Second*15)
	})

	// https://www.wowhead.com/classic/item=22321/heart-of-wyrmthalak
	// Equip: Chance to bathe your melee target in flames for 120 to 180 Fire damage.
	// TODO: Proc rate assumed from a wowhead comment and needs testing
	// Forever's Flame Lash (27655) deals 140 with variance 0.4 (112 to 168), procs from melee and
	// ranged attacks, and deals three times as much to Orcs (27656 effect 2, client 1.60.1.71037).
	core.RegisterItemConditions(HeartOfWyrmthalak, core.ConditionVsOrcs)
	core.NewItemEffect(HeartOfWyrmthalak, func(agent core.Agent) {
		character := agent.GetCharacter()
		forever := character.Env.IsForever()
		spell := character.RegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 27656},
			SpellSchool:      core.SpellSchoolFire,
			DefenseType:      core.DefenseTypeMagic,
			ProcMask:         core.ProcMaskEmpty,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				if !forever {
					spell.CalcAndDealDamage(sim, target, sim.Roll(120, 180), spell.OutcomeMagicHitAndCrit)
					return
				}
				damage := sim.Roll(112, 168)
				if target.MobFamily == proto.MobFamily_MobFamilyOrc {
					damage *= 3
				}
				spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMagicHitAndCrit)
			},
		})
		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:              "Heart of Wyrmthalak Trigger",
			Callback:          core.CallbackOnSpellHitDealt,
			Outcome:           core.OutcomeLanded,
			ProcMask:          core.Ternary(forever, core.ProcMaskMeleeOrRanged, core.ProcMaskMelee),
			SpellFlagsExclude: core.SpellFlagSuppressEquipProcs,
			// Under Forever only a landed hit that deals damage rolls it (user ruling 2026-12-27;
			// Forever's Warcraft Logs, lone casts: Sunder Armor 3 of 405 against 37.5 due and 2 from
			// the background, Rupture 0 of 255 against 21.7, Death Mark 0 of 420 against 35.9;
			// wowsims/forever's RequireDamageDealt, EV-0133). Weapon procs and enchants still roll on
			// those landings.
			Harmful: forever,
			// EV-0133: 1.95 procs a minute under Forever, measured on 256 Warcraft Logs reports.
			PPM: core.TernaryFloat64(forever, 1.95, 0.4),
			Handler: func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
				spell.Cast(sim, result.Target)
			},
		})
	})

	// https://www.wowhead.com/forever/item=270225/jewel-of-the-guard-captain
	// Forever: Equip 1287561 gives 8 spell damage and healing, which the item's stats carry.
	// "This effect is tripled in Forest and Grassland areas." The client does that with a second
	// equip (1318002), 16 more, that only works in area group 9161 (client 1.60.1.70959
	// SpellCastingRequirements). So we add 16 when the encounter's outdoor_terrain is Forest or
	// Grassland.
	//
	// Cleansed Vilebranch Icon (270276, the Alliance quest's) is its twin: Equip 1318004, 8 spell
	// damage and healing, and 1318003, 16 more in the same areas.
	for _, id := range []int32{JewelOfTheGuardCaptain, CleansedVilebranchIcon} {
		core.NewItemEffect(id, func(agent core.Agent) {
			addTerrainStats(agent.GetCharacter(), stats.Stats{stats.SpellPower: 16},
				proto.OutdoorTerrain_OutdoorTerrainForest, proto.OutdoorTerrain_OutdoorTerrainGrassland)
		})
		core.RegisterItemConditions(id, core.ConditionInForestOrGrassland)
	}

	// https://www.wowhead.com/classic/item=23570/jom-gabbar
	// Use: Increases attack power by 65 and an additional 65 every 2 sec.  Lasts 20 sec. (2 Min Cooldown)
	core.NewItemEffect(JomGabbar, func(agent core.Agent) {
		character := agent.GetCharacter()
		actionID := core.ActionID{SpellID: 29602}
		duration := time.Second * 20
		bonusPerStack := stats.Stats{
			stats.AttackPower:       65,
			stats.RangedAttackPower: 65,
		}

		jomGabbarAura := character.GetOrRegisterAura(core.Aura{
			Label:     "Jom Gabbar",
			ActionID:  actionID,
			Duration:  duration,
			MaxStacks: 10,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				core.StartPeriodicAction(sim, core.PeriodicActionOptions{
					Period:          time.Second * 2,
					NumTicks:        10,
					Priority:        core.ActionPriorityAuto,
					TickImmediately: true,
					OnAction: func(sim *core.Simulation) {
						aura.AddStack(sim)
					},
				})
			},
			OnStacksChange: func(aura *core.Aura, sim *core.Simulation, oldStacks, newStacks int32) {
				bonusStats := bonusPerStack.Multiply(float64(newStacks - oldStacks))
				character.AddStatsDynamic(sim, bonusStats)
			},
		})
		spell := character.RegisterSpell(core.SpellConfig{
			ActionID: actionID,
			Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,
			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 2,
				},
				SharedCD: core.Cooldown{
					Timer:    character.GetOffensiveTrinketCD(),
					Duration: duration,
				},
			},
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				jomGabbarAura.Activate(sim)
			},
		})
		character.AddMajorCooldown(core.MajorCooldown{
			Type:  core.CooldownTypeDPS,
			Spell: spell,
		})
	})

	// https://www.wowhead.com/classic/item=17774/mark-of-the-chosen
	core.NewItemEffect(MarkOfTheChosen, func(agent core.Agent) {
		character := agent.GetCharacter()
		statIncrease := float64(25)
		markProcChance := 0.02

		procAura := character.GetOrRegisterAura(core.Aura{
			Label:    "Mark of the Chosen Effect",
			ActionID: core.ActionID{SpellID: 21970},
			Duration: time.Minute,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				character.AddStatsDynamic(sim, stats.Stats{
					stats.Stamina:   statIncrease,
					stats.Agility:   statIncrease,
					stats.Strength:  statIncrease,
					stats.Intellect: statIncrease,
					stats.Spirit:    statIncrease,
				})
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				character.AddStatsDynamic(sim, stats.Stats{
					stats.Stamina:   -statIncrease,
					stats.Agility:   -statIncrease,
					stats.Strength:  -statIncrease,
					stats.Intellect: -statIncrease,
					stats.Spirit:    -statIncrease,
				})
			},
		})

		core.MakePermanent(character.GetOrRegisterAura(core.Aura{
			Label: "Mark of the Chosen",
			OnSpellHitTaken: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if result.Landed() && spell.ProcMask.Matches(core.ProcMaskMelee) && sim.RandomFloat("Mark of the Chosen") < markProcChance {
					procAura.Activate(sim)
				}
			},
		}))
	})

	// https://www.wowhead.com/forever/item=249470/molten-heart-of-the-mountain
	// Forever: Use: Molten Fury (1249113), 55 attack power and 55 ranged attack power for 15 sec.
	// 5 min cooldown, 15 sec on the shared trinket category (wowsims/forever's client store and
	// db.json). The doubling in volcanic areas is left out.
	core.NewSimpleStatOffensiveTrinketEffect(MoltenHeartOfTheMountain, stats.Stats{stats.AttackPower: 55, stats.RangedAttackPower: 55}, time.Second*15, time.Minute*5)

	// https://www.wowhead.com/classic/item=19947/nat-pagles-broken-reel
	core.NewSimpleStatOffensiveTrinketEffect(NatPaglesBrokenReel, stats.Stats{
		stats.SpellHit: 10 * core.SpellHitRatingPerHitChance,
		stats.MeleeHit: 10 * core.MeleeHitRatingPerHitChance,
	}, time.Second*15, time.Second*90)

	// https://www.wowhead.com/classic/item=19812/rune-of-the-dawn
	// Equip: Increases damage done to Undead by magical spells and effects by up to 48.
	// Forever: client 1.60.1.70938 ItemXItemEffect links the item to 24198, 46 spell damage
	// against Undead (SpellEffect #0, aura 180).
	core.NewMobTypeSpellPowerEffectForever(RuneOfTheDawn, []proto.MobType{proto.MobType_MobTypeUndead}, 48, 46)

	// https://www.wowhead.com/forever/item=19120/rune-of-the-guard-captain
	// Forever: Equip 1318000 gives 14 attack power and 14 ranged attack power, which the item's
	// stats carry. "This effect is tripled in Forest and Grassland areas." The client does that
	// with a second equip (1287704), 28 more of each, that only works in area group 9161 (client
	// 1.60.1.70959 SpellCastingRequirements). So we add 28 when the encounter's outdoor_terrain
	// is Forest or Grassland.
	core.NewItemEffect(RuneOfTheGuardCaptain, func(agent core.Agent) {
		addTerrainStats(agent.GetCharacter(), stats.Stats{stats.AttackPower: 28, stats.RangedAttackPower: 28},
			proto.OutdoorTerrain_OutdoorTerrainForest, proto.OutdoorTerrain_OutdoorTerrainGrassland)
	})
	core.RegisterItemConditions(RuneOfTheGuardCaptain, core.ConditionInForestOrGrassland)

	// https://www.wowhead.com/classic/item=21625/scarab-brooch
	core.NewItemEffect(ScarabBrooch, func(agent core.Agent) {
		character := agent.GetCharacter()
		actionID := core.ActionID{ItemID: ScarabBrooch}

		shieldSpell := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 26470},
			SpellSchool: core.SpellSchoolNature,
			ProcMask:    core.ProcMaskSpellHealing,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell | core.SpellFlagHelpful,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			Shield: core.ShieldConfig{
				Aura: core.Aura{
					Label:    "Scarab Brooch Shield",
					Duration: time.Second * 30,
				},
			},
		})

		activeAura := core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:     "Persistent Shield",
			Callback: core.CallbackOnHealDealt,
			Duration: time.Second * 30,
			Handler: func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
				shieldSpell.Shield(result.Target).Apply(sim, result.Damage*0.15)
			},
		})

		spell := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID:    actionID,
			SpellSchool: core.SpellSchoolPhysical,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,

			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 3,
				},
			},

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				activeAura.Activate(sim)
			},
		})

		character.AddMajorCooldown(core.MajorCooldown{
			Type:  core.CooldownTypeDPS,
			Spell: spell,
		})
	})

	// https://www.wowhead.com/classic/item=11819/second-wind
	// Use: Restores 30 mana every 1 sec for 10 sec. (15 Min Cooldown)
	//
	// Forever: Second Wind (15604) restores 63 mana every sec for 10 sec. "This effect is doubled
	// in Mountainous areas", so we give 126 when the encounter's outdoor_terrain is Mountains.
	// The cooldown stays 15 min (client 1.60.1.70959 ItemEffect 102627 and SpellEffect bp 63).
	//
	// Using it also puts category 2554 on cooldown for 10 sec. 18 other items are in that
	// category, such as Burst of Knowledge, Spectral Essence and Vigilance Charm. We don't sim
	// that shared cooldown, so a Second Wind right next to one of them comes too early.
	core.NewItemEffect(SecondWind, func(agent core.Agent) {
		character := agent.GetCharacter()
		manaPerTick := 30.0
		if character.Env.IsForever() {
			manaPerTick = 63
			if character.Env.Encounter.OutdoorTerrain == proto.OutdoorTerrain_OutdoorTerrainMountains {
				manaPerTick *= 2
			}
		}
		actionID := core.ActionID{SpellID: 15604}
		manaMetrics := character.NewManaMetrics(actionID)
		spell := character.RegisterSpell(core.SpellConfig{
			ActionID: actionID,
			ProcMask: core.ProcMaskEmpty,
			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 15,
				},
			},
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				core.StartPeriodicAction(sim, core.PeriodicActionOptions{
					Period:   time.Second * 1,
					NumTicks: 10,
					Priority: core.ActionPriorityAuto,
					OnAction: func(sim *core.Simulation) {
						character.AddMana(sim, manaPerTick, manaMetrics)
					},
				})
			},
		})
		character.AddMajorCooldown(core.MajorCooldown{
			Type:  core.CooldownTypeDPS,
			Spell: spell,
		})
	})
	core.RegisterItemConditions(SecondWind, core.ConditionInMountains)

	// https://www.wowhead.com/forever/item=13171/smokeys-lighter
	// Forever: Use: Flick the lighter (17283) for 210 Fire damage to every enemy in a cone in
	// front of us, and "2 times as much damage to Plants". 90 sec cooldown, and 10 sec on category
	// 1141 that the other Forever burst trinkets share (client 1.60.1.70959 ItemEffect 98849,
	// SpellEffect bp 210 with no variance or spell power coefficient, then a bp 2 effect for the
	// Plants). The user's log of 2026-11-19 shows the 210, 315 on a crit, on several mobs at once.
	//
	// We take it that every enemy is in front of us, as we do for Adaptive Combat Assistant. A
	// Plant is a target with mob_family Plant. Classic's lighter (125 Fire, 5 min) has no use here.
	//
	// The flick rolls the wearer's spell hit and crit (1.5x) and is never resisted in part (user ruling
	// 2027-01-02, Forever's Warcraft Logs: 26 of 300 missed at level 63; wowsims/forever rolls the
	// same). Before, it never missed: in the user's logs of 2026-12-01 and 02 it hit 347 times with no
	// miss and no partial resist, but only about 70 of them on mobs of level 59 to 62 and none higher.
	core.NewItemEffect(SmokeysLighter, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}

		spell := character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{ItemID: SmokeysLighter},
			SpellSchool: core.SpellSchoolFire,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment | core.SpellFlagIgnoreResists,

			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Second * 90,
				},
				SharedCD: core.Cooldown{
					Timer:    character.GetOffensiveTrinketCD(),
					Duration: time.Second * 10,
				},
			},

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
				for _, target := range sim.Encounter.ActiveTargetUnits {
					damage := 210.0
					if target.MobFamily == proto.MobFamily_MobFamilyPlant {
						damage *= 2
					}
					spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMagicHitAndCrit)
				}
			},
		})

		character.AddMajorCooldown(core.MajorCooldown{
			Type:  core.CooldownTypeDPS,
			Spell: spell,
		})
	})
	core.RegisterItemConditions(SmokeysLighter, core.ConditionVsPlants)

	// Forever: Use: Summons a Scarlet Cannon that fires at targets, dealing 85 to 139 Holy damage.
	// This effect deals 2 times as much damage to Undead enemies. (5 Min Cooldown)
	//
	// The client has the summon (6251: creature 11199 for 10 sec, ItemEffect 99780 with a 5 min
	// cooldown and 10 sec on category 1141, the burst trinket category) and the cannon's spell,
	// Cannon Fire (17501: a 1 sec cast, 112 Holy, varying by 48%, so 85 to 139, with no spell
	// power coefficient). The client 1.60.1.71542 tables don't say how often the cannon casts, so
	// we take it from the logs.
	//
	// In the user's logs of 2026-12-09 and 10 (UBRS and Barrow Deeps), 7 summons cast Cannon Fire 6
	// times each, unless the mobs died first. The first cast lands about 1.3 sec after the summon
	// and the next ones every 1.625 sec, so the last lands at about 9.4 sec, just before the
	// cannon goes away. Five Warcraft Logs Forever reports with a summon show the same 6 casts 1.62
	// sec apart. Each shot also hits the mobs next to its target, up to 5 in our logs, so we hit
	// every enemy.
	//
	// The cannon's crit doesn't come from us, and crits deal twice the damage (206 from 103). It
	// crits 0.5% of the time (user ruling 2026-12-22): Forever's Warcraft Logs of 2026-12-22 read 12
	// crits in 2,597 dungeon hits (0.46%) and 4 in 131 raid hits (3.1%), and wowsims/forever's count
	// 11 in 2,243. It was 4.8%, 7 of the 146 hits in our logs and the first Warcraft Logs reports. None of them missed or lost damage to a resist, on mobs
	// up to level 62. Our damage bonuses don't count, since the cannon deals the damage. The
	// target's debuffs do.
	//
	// An Undead target takes twice as much (170 to 278 on the Barrow Deeps Undead in the log of
	// 2026-12-10). Classic's cannon fires only at enemies attacking us, and we leave it out.
	core.RegisterItemConditions(CannonballRunner, core.MobTypeCondition(proto.MobType_MobTypeUndead))
	core.NewItemEffect(CannonballRunner, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}

		const (
			shots       = 6
			firstShot   = 1300 * time.Millisecond
			shotGap     = 1625 * time.Millisecond
			critChance  = 0.005
			critDamage  = 2.0
			undeadBonus = 2.0
		)

		var cannonFire *core.Spell
		shotOutcome := func(sim *core.Simulation, result *core.SpellResult, _ *core.AttackTable) {
			metrics := &cannonFire.SpellMetrics()[result.Target.UnitIndex]
			if sim.Proc(critChance, "Cannon Fire Crit") {
				result.Outcome = core.OutcomeCrit
				result.Damage *= critDamage
				metrics.Crits++
				return
			}
			result.Outcome = core.OutcomeHit
			metrics.Hits++
		}

		cannonFire = character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 17501},
			SpellSchool: core.SpellSchoolHoly,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell | core.SpellFlagIgnoreAttackerModifiers | core.SpellFlagIgnoreResists,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
				for _, target := range sim.Encounter.ActiveTargetUnits {
					damage := sim.RollWithLabel(85, 139, "Cannon Fire")
					if target.MobType == proto.MobType_MobTypeUndead {
						damage *= undeadBonus
					}
					spell.CalcAndDealDamage(sim, target, damage, shotOutcome)
				}
			},
		})

		spell := character.RegisterSpell(core.SpellConfig{
			ActionID: core.ActionID{ItemID: CannonballRunner},
			ProcMask: core.ProcMaskEmpty,
			Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,

			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 5,
				},
				SharedCD: core.Cooldown{
					Timer:    character.GetOffensiveTrinketCD(),
					Duration: time.Second * 10,
				},
			},

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
				for i := 0; i < shots; i++ {
					core.StartDelayedAction(sim, core.DelayedActionOptions{
						DoAt: sim.CurrentTime + firstShot + time.Duration(i)*shotGap,
						OnAction: func(sim *core.Simulation) {
							cannonFire.Cast(sim, target)
						},
					})
				}
			},
		})

		character.AddMajorCooldown(core.MajorCooldown{
			Type:  core.CooldownTypeDPS,
			Spell: spell,
		})
	})

	// https://www.wowhead.com/classic/item=13213/smolderwebs-eye
	// Use: Poisons target for 20 Nature damage every 2 sec for 20 sec. (2 Min Cooldown)
	//
	// Forever has no poison. Its only use is Mother's Watch (1308917), which removes a Disarm
	// from an ally, on an 8 min cooldown (client 1.60.1.70959 ItemEffect 99680). That does
	// nothing for our damage, so under Forever the trinket has no use here.
	core.NewItemEffect(SmolderwebsEye, func(agent core.Agent) {
		character := agent.GetCharacter()
		if character.Env.IsForever() {
			return
		}
		spell := character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 17330},
			SpellSchool: core.SpellSchoolNature,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagPoison | core.SpellFlagPureDot | core.SpellFlagNoOnCastComplete,
			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 2,
				},
			},
			Dot: core.DotConfig{
				NumberOfTicks: 10,
				TickLength:    time.Second * 2,
				Aura: core.Aura{
					Label: "Poison (Smolderweb's Eye)",
				},
				OnSnapshot: func(_ *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
					dot.Snapshot(target, 20, isRollover)
				},
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
				},
			},
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.Dot(target).Apply(sim)
			},
		})

		character.AddMajorCooldown(core.MajorCooldown{
			Type:  core.CooldownTypeDPS,
			Spell: spell,
		})
	})

	// https://www.wowhead.com/classic/item=13209/seal-of-the-dawn
	// Equip: +81 Attack Power when fighting Undead.
	// Forever: client 1.60.1.70938 ItemXItemEffect links the item to 23930, 78 attack power and 78
	// ranged attack power against Undead (SpellEffect #0 aura 102, #1 aura 131).
	core.NewMobTypeAttackPowerEffectForever(SealOfTheDawn, []proto.MobType{proto.MobType_MobTypeUndead}, 81, 78)

	// https://www.wowhead.com/classic/item=237283/talisman-of-ascendance
	// Use: Your next 5 damage or healing spells cast within 20 seconds will grant a bonus of up to 40 damage and up to 75 healing, stacking up to 5 times.
	// Expires after 6 damage or healing spells or 20 seconds, whichever occurs first. (1 Min Cooldown)
	//
	// The use (28200, 20 sec) is aura 42, a proc trigger with ProcTypeMask 87376 (0x15550): melee
	// and ranged class spells, ranged auto attacks, and every helpful and harmful spell, of no
	// damage class or magic, but not melee auto attacks (classic 1.15.7.61186 and Forever
	// 1.60.1.71139 SpellAuraOptions and SpellEffect). Each proc gives a stack of 28204, 40 spell
	// damage and 75 healing (aura 13 and 135, base points 39 plus a 1 sided die), up to 5
	// (CumulativeAura 5). 28204 has no duration of its own and goes with the use, at its 6th proc or
	// its 20 sec. The 6 casts come from the tooltip alone: the client tables hold no charges
	// (SpellAuraOptions ProcCharges 0 on 28200, ItemEffect Charges 0 on 22678), so a combat log of
	// the trinket would settle whether the use really ends at the 6th cast.
	//
	// So any spell we cast eats a charge, a seal, a Judgement, Holy Strike or a curse as well as a
	// damage or healing spell, not only the spells with a damage or healing proc mask. Those are our
	// APL spells. Procs and other spells that go off from another (a seal's hits, Judgement's
	// damage) aren't casts of ours and the proc doesn't see them. A proc comes after the hit, so the
	// first spell gains nothing and the 6th the full 200: OnCastComplete runs after the effects.
	core.NewItemEffect(TalismanOfAscendance, func(agent core.Agent) {
		character := agent.GetCharacter()

		actionID := core.ActionID{ItemID: TalismanOfAscendance}
		duration := time.Second * 20
		bonusPerStack := stats.Stats{
			stats.SpellDamage:  40,
			stats.HealingPower: 75,
		}

		buffAura := character.GetOrRegisterAura(core.Aura{
			ActionID:  actionID,
			Label:     "Ascendance",
			Duration:  duration,
			MaxStacks: 5,
			OnStacksChange: func(aura *core.Aura, sim *core.Simulation, oldStacks, newStacks int32) {
				bonusStats := bonusPerStack.Multiply(float64(newStacks - oldStacks))
				character.AddStatsDynamic(sim, bonusStats)
			},
			OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
				if !spell.Flags.Matches(core.SpellFlagAPL) || spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) {
					return
				}

				if aura.GetStacks() == 5 {
					aura.Deactivate(sim)
				} else {
					aura.AddStack(sim)
				}
			},
		})

		cdSpell := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID: actionID,
			Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,

			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute,
				},
				SharedCD: core.Cooldown{
					Timer:    character.GetOffensiveTrinketCD(),
					Duration: duration,
				},
			},

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				buffAura.Activate(sim)
			},
		})

		character.AddMajorCooldown(core.MajorCooldown{
			Spell: cdSpell,
			Type:  core.CooldownTypeDPS,
		})
	})

	// https://www.wowhead.com/forever/item=272438/weakness-analyzer
	// Forever: Use: Analyzing Weaknesses (1291101) raises our crit chance with all spells and
	// attacks by 5% for 20 sec, or until we deal a crit that isn't a periodic tick. 6 min cooldown
	// (server hotfix push 113769), and 20 sec on category 1141 ("Item - Burst Trinket") that the
	// other Forever burst trinkets share (client 1.60.1.70959 ItemEffect 232252, SpellEffect and
	// SpellAuraOptions).
	//
	// The buff is aura 290 (crit chance with everything) with one charge. Its proc flags are
	// every kind of hit we deal except periodic ones, so the first melee, ranged or spell crit of
	// ours that isn't a tick takes it off. That crit still had the 5%. A totem's attack (Searing
	// Totem's bolt) is the totem's hit, not ours, so its crit leaves the charge (user ruling
	// 2026-12-27, as wowsims/forever has it: the totem's attack carries no proc mask the charge hears).
	core.NewItemEffect(WeaknessAnalyzer, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}

		aura := character.NewTemporaryStatsAuraWrapped("Analyzing Weaknesses", core.ActionID{SpellID: 1291101},
			stats.Stats{stats.MeleeCrit: 5 * core.CritRatingPerCritChance, stats.SpellCrit: 5 * core.SpellCritRatingPerCritChance},
			time.Second*20, func(aura *core.Aura) {
				aura.OnSpellHitDealt = func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
					if result.DidCrit() && !spell.Flags.Matches(core.SpellFlagCastFromTotem) {
						aura.Deactivate(sim)
					}
				}
			})

		spell := character.RegisterSpell(core.SpellConfig{
			ActionID: core.ActionID{ItemID: WeaknessAnalyzer},
			ProcMask: core.ProcMaskEmpty,
			Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,

			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 6,
				},
				SharedCD: core.Cooldown{
					Timer:    character.GetOffensiveTrinketCD(),
					Duration: time.Second * 20,
				},
			},

			ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
				aura.Activate(sim)
			},
		})

		character.AddMajorCooldown(core.MajorCooldown{
			Type:  core.CooldownTypeDPS,
			Spell: spell,
		})
	})

	// Forever on-use trinkets whose use we leave out, so they give only their stats:
	//
	// - 276337 Thaelemaches' Talisman: Demonbane (1299440) fears the Demons around us for 6 sec.
	//   Crowd control is outside the DPS sim.
	// - 276744 Zarla's Snack Pouch: summons a Black Dragon Whelp (NPC 274297) for 15 sec, which
	//   melees and casts Fireball (9053). The whelp's damage, attack speed and level scaling are
	//   server data the client doesn't have. Our logs of 2026-11-11 to 2026-11-14 hold five
	//   summons by another player, with one Fireball and two swings between them, and that is too
	//   little to build a pet from.
	// - 280060 Lucky Shovelnose Tuft: 5% dodge for 15 sec (1315844), a defensive use.
	// - 280065 Behemoth Bones: heals us and the nearest ally for 505 (1315849).
	// - 280074 Scalding Flamehoof: 14% more Fire damage taken and 14% movement speed for 20 sec
	//   (1309551), on ourselves. It only costs us, and the DPS sim has no fire on us or movement.
	//
	// (client 1.60.1.70959 ItemEffect, SpellEffect and SpellTargetRestrictions)

	// Mail and plate armor whose use we leave out, so it gives only its stats:
	//
	// - 8367 Dragonscale Breastplate: absorbs 600 magical damage for 2 min (1 hour cooldown), a
	//   defensive use.

	// https://www.wowhead.com/classic/item=23078/gauntlets-of-undead-slaying
	// +60 Attack Power when fighting Undead. Forever's is 30 (client 1.60.1.71037 ItemSparse:
	// stat 128 at share 11111, the same as its 30 Attack Power).
	core.NewMobTypeAttackPowerEffectForever(GauntletsOfUndeadSlaying, []proto.MobType{proto.MobType_MobTypeUndead}, 60, 30)

	// https://www.wowhead.com/classic/item=23081/handwraps-of-undead-slaying
	// +60 Attack Power when fighting Undead. Forever's is 30 (client 1.60.1.71037 ItemSparse:
	// stat 128 at share 11111, the same as its 30 Attack Power).
	core.NewMobTypeAttackPowerEffectForever(HandwrapsOfUndeadSlaying, []proto.MobType{proto.MobType_MobTypeUndead}, 60, 30)

	// https://www.wowhead.com/classic/item=23082/handguards-of-undead-slaying
	// +60 Attack Power when fighting Undead. Forever's is 30 (client 1.60.1.71037 ItemSparse:
	// stat 128 at share 11111, the same as its 30 Attack Power).
	core.NewMobTypeAttackPowerEffectForever(HandguardsOfUndeadSlaying, []proto.MobType{proto.MobType_MobTypeUndead}, 60, 30)

	// https://www.wowhead.com/classic/item=23084/gloves-of-undead-cleansing
	// Increases damage done to Undead by magical spells and effects by up to 35. Forever's is 18
	// (client 1.60.1.71037 ItemSparse: stat 136 at share 6666, the same as its 18 spell power).
	core.NewMobTypeSpellPowerEffectForever(GlovesOfUndeadCleansing, []proto.MobType{proto.MobType_MobTypeUndead}, 35, 18)

	// https://www.wowhead.com/classic/item=23085/robe-of-undead-cleansing
	// Increases damage done to Undead by magical spells and effects by up to 48.
	core.NewMobTypeSpellPowerEffect(RobeOfUndeadCleansing, []proto.MobType{proto.MobType_MobTypeUndead}, 48)

	// https://www.wowhead.com/classic/item=23087/breastplate-of-undead-slaying
	// +81 Attack Power when fighting Undead.
	core.NewMobTypeAttackPowerEffect(BreastplateOfUndeadSlaying, []proto.MobType{proto.MobType_MobTypeUndead}, 81)

	// https://www.wowhead.com/classic/item=23088/chestguard-of-undead-slaying
	// +81 Attack Power when fighting Undead.
	core.NewMobTypeAttackPowerEffect(ChestguardOfUndeadSlaying, []proto.MobType{proto.MobType_MobTypeUndead}, 81)

	// https://www.wowhead.com/classic/item=23089/tunic-of-undead-slaying
	// +81 Attack Power when fighting Undead.
	core.NewMobTypeAttackPowerEffect(TunicOfUndeadSlaying, []proto.MobType{proto.MobType_MobTypeUndead}, 81)

	// https://www.wowhead.com/classic/item=23090/bracers-of-undead-slaying
	// +45 Attack Power when fighting Undead.
	core.NewMobTypeAttackPowerEffect(BracersOfUndeadSlaying, []proto.MobType{proto.MobType_MobTypeUndead}, 45)

	// https://www.wowhead.com/classic/item=23091/bracers-of-undead-cleansing
	// Increases damage done to Undead by magical spells and effects by up to 26.
	core.NewMobTypeSpellPowerEffect(BracersOfUndeadCleansing, []proto.MobType{proto.MobType_MobTypeUndead}, 26)

	// https://www.wowhead.com/classic/item=23092/wristguards-of-undead-slaying
	// +45 Attack Power when fighting Undead.
	core.NewMobTypeAttackPowerEffect(WristguardsOfUndeadSlaying, []proto.MobType{proto.MobType_MobTypeUndead}, 45)

	// https://www.wowhead.com/classic/item=23093/wristwraps-of-undead-slaying
	// +45 Attack Power when fighting Undead.
	core.NewMobTypeAttackPowerEffect(WristwrapsOfUndeadSlaying, []proto.MobType{proto.MobType_MobTypeUndead}, 45)

	// https://www.wowhead.com/classic/item=18820/talisman-of-ephemeral-power
	// Use: Increases damage and healing done by magical spells and effects by up to 175 for 15 sec. (1 Min, 30 Sec Cooldown)
	core.NewSimpleStatOffensiveTrinketEffect(TalismanOfEphemeralPower, stats.Stats{stats.SpellPower: 175}, time.Second*15, time.Second*90)

	// https://www.wowhead.com/classic/item=19948/zandalarian-hero-badge
	// Increases your armor by 2000 and defense skill by 30 for 20 sec.
	// Every time you take melee or ranged damage, this bonus is reduced by 200 armor and 3 defense.
	core.NewItemEffect(ZandalariHeroBadge, func(agent core.Agent) {
		character := agent.GetCharacter()

		actionID := core.ActionID{ItemID: ZandalariHeroBadge}
		duration := time.Second * 20
		bonusPerStack := stats.Stats{
			stats.Armor:   200,
			stats.Defense: 3,
		}

		buffAura := character.GetOrRegisterAura(core.Aura{
			Label:     "Fragile Armor",
			ActionID:  actionID,
			Duration:  duration,
			MaxStacks: 10,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				aura.SetStacks(sim, aura.MaxStacks)
			},
			OnStacksChange: func(aura *core.Aura, sim *core.Simulation, oldStacks, newStacks int32) {
				bonusStats := bonusPerStack.Multiply(float64(newStacks - oldStacks))
				character.AddStatsDynamic(sim, bonusStats)
			},
			OnSpellHitTaken: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if spell.ProcMask.Matches(core.ProcMaskMeleeOrRanged) && result.Landed() {
					aura.RemoveStack(sim)
				}
			},
		})

		cdSpell := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID: actionID,
			Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,

			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 2,
				},
			},

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				buffAura.Activate(sim)
			},
		})

		character.AddMajorCooldown(core.MajorCooldown{
			Spell: cdSpell,
			Type:  core.CooldownTypeSurvival,
		})
	})

	// https://www.wowhead.com/classic/item=19950/zandalarian-hero-charm
	// Increases your spell damage by up to 204 and your healing by up to 408 for 20 sec.
	// Every time you cast a spell, the bonus is reduced by 17 spell damage and 34 healing.
	core.NewItemEffect(ZandalariHeroCharm, func(agent core.Agent) {
		character := agent.GetCharacter()

		actionID := core.ActionID{ItemID: ZandalariHeroCharm}
		duration := time.Second * 20
		bonusPerStack := stats.Stats{
			stats.SpellDamage:  17,
			stats.HealingPower: 34,
		}

		buffAura := character.GetOrRegisterAura(core.Aura{
			ActionID:  actionID,
			Label:     "Unstable Power",
			Duration:  duration,
			MaxStacks: 12,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				aura.SetStacks(sim, aura.MaxStacks)
			},
			OnStacksChange: func(aura *core.Aura, sim *core.Simulation, oldStacks, newStacks int32) {
				bonusStats := bonusPerStack.Multiply(float64(newStacks - oldStacks))
				character.AddStatsDynamic(sim, bonusStats)
			},
			OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
				if !spell.ProcMask.Matches(core.ProcMaskSpellDamage) {
					return
				}
				aura.RemoveStack(sim)
			},
		})

		cdSpell := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID: actionID,
			Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,

			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 2,
				},
				SharedCD: core.Cooldown{
					Timer:    character.GetOffensiveTrinketCD(),
					Duration: duration,
				},
			},

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				buffAura.Activate(sim)
			},
		})

		character.AddMajorCooldown(core.MajorCooldown{
			Spell: cdSpell,
			Type:  core.CooldownTypeDPS,
		})
	})

	// https://www.wowhead.com/classic/item=19949/zandalarian-hero-medallion
	core.NewItemEffect(ZandalariHeroMedallion, func(agent core.Agent) {
		character := agent.GetCharacter()

		actionID := core.ActionID{ItemID: ZandalariHeroMedallion}
		duration := time.Second * 20

		buffAura := character.GetOrRegisterAura(core.Aura{
			ActionID:  actionID,
			Label:     "Restless Strength",
			Duration:  duration,
			MaxStacks: 20,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				aura.SetStacks(sim, aura.MaxStacks)
			},
			OnStacksChange: func(aura *core.Aura, sim *core.Simulation, oldStacks, newStacks int32) {
				character.PseudoStats.BonusPhysicalDamage += 2 * float64(newStacks-oldStacks)
			},
			OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if result.Landed() && spell.ProcMask.Matches(core.ProcMaskMeleeOrRanged) {
					aura.RemoveStack(sim)
				}
			},
		})

		cdSpell := character.GetOrRegisterSpell(core.SpellConfig{
			ActionID: actionID,
			Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,

			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 2,
				},
				SharedCD: core.Cooldown{
					Timer:    character.GetOffensiveTrinketCD(),
					Duration: duration,
				},
			},

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				buffAura.Activate(sim)
			},
		})

		character.AddMajorCooldown(core.MajorCooldown{
			Spell: cdSpell,
			Type:  core.CooldownTypeDPS,
		})
	})

	///////////////////////////////////////////////////////////////////////////
	//                                 Other
	///////////////////////////////////////////////////////////////////////////

	// Equip: Improves your chance to hit with ranged weapons by 1.0%. Forever's Marksman Bands,
	// Stoneshatter and Sash of the Grand Hunt (client 1.60.1.70938 item sweep, and the Sash's
	// tooltip from a loot). The game sends no stat for the line, so the items carry no hit. It
	// is ranged only, like Biznick's Accurascope, and reaches the hunter's pets too (pet.go).
	for _, itemID := range []int32{MarksmanBands, Stoneshatter, SashOfTheGrandHunt} {
		core.NewItemEffect(itemID, func(agent core.Agent) {
			agent.GetCharacter().AddBonusRangedHitRating(1 * core.MeleeHitRatingPerHitChance)
		})
	}

	// Forever's Trueaim Gauntlets give 3% hit with ranged weapons and Infernal Trickster Leggings
	// 1% (client 1.60.1.71619: equip spells 1301127 and 1294769, "Increased Hit Chance - Ranged",
	// aura 54 of 3 and 1), in place of their Classic bow, crossbow and gun skill (user ruling
	// 2026-12-28; the sim had neither before).
	for _, item := range []struct {
		id  int32
		hit float64
	}{{TrueaimGauntlets, 3}, {InfernalTricksterLeggings, 1}} {
		core.NewItemEffect(item.id, func(agent core.Agent) {
			if character := agent.GetCharacter(); character.Env.IsForever() {
				character.AddBonusRangedHitRating(item.hit * core.MeleeHitRatingPerHitChance)
			}
		})
	}

	// https://www.wowhead.com/classic/item=17111/blazefury-medallion
	// Equip: Adds 2 fire damage to your melee attacks.
	//
	// Under Forever it can miss by the spell table, as the gauntlets' on-hit fire does
	// (newForeverOnHitDamage; user ruling 2027-01-01, by its client row: no log has one).
	core.NewItemEffect(BlazefuryMedallion, func(agent core.Agent) {
		character := agent.GetCharacter()

		procSpell := character.RegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 7712},
			SpellSchool:      core.SpellSchoolFire,
			DefenseType:      core.DefenseTypeMagic,
			ProcMask:         core.ProcMaskMeleeDamageProc,
			Flags:            core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.CalcAndDealDamage(sim, target, 2, core.Ternary(sim.IsForever(), spell.OutcomeMagicHitAndCrit, spell.OutcomeMagicCrit))
			},
		})

		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:              "Blazefury Medallion Trigger",
			Callback:          core.CallbackOnSpellHitDealt,
			Outcome:           core.OutcomeLanded,
			ProcMask:          core.ProcMaskMelee,
			SpellFlagsExclude: core.SpellFlagSuppressEquipProcs,
			Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if spell.ProcMask.Matches(core.ProcMaskMeleeSpecial) {
					procSpell.ProcMask = core.ProcMaskEmpty
				} else {
					procSpell.ProcMask = core.ProcMaskDamageProc // Both spell and melee procs
				}
				procSpell.Cast(sim, result.Target)
			},
		})
	})

	// https://www.wowhead.com/classic/item=14554/cloudkeeper-legplates
	// Use: Increases Attack Power by 100 for 30 sec. (15 Min Cooldown)
	core.NewSimpleStatOffensiveTrinketEffect(CloudkeeperLegplates, stats.Stats{stats.AttackPower: 100, stats.RangedAttackPower: 100}, time.Second*30, time.Minute*15)

	// https://www.wowhead.com/classic/item=228266/drillborer-disk
	// Equip: When struck in combat inflicts 3 Arcane damage to the attacker.
	core.NewItemEffect(DrillborerDisk, func(agent core.Agent) {
		thornsArcaneDamageEffect(agent, DrillborerDisk, "Drillborer Disk", 3)
	})

	// https://www.wowhead.com/classic/item=18168/force-reactive-disk
	// Equip: When the shield blocks it releases an electrical charge that damages all nearby enemies. (1s cooldown)
	core.NewItemEffect(ForceReactiveDisk, func(agent core.Agent) {
		character := agent.GetCharacter()

		procSpell := character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{ItemID: ForceReactiveDisk},
			SpellSchool: core.SpellSchoolNature,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				for _, aoeTarget := range sim.Encounter.ActiveTargetUnits {
					spell.CalcAndDealDamage(sim, aoeTarget, 25, spell.OutcomeMagicHitAndCrit)
				}
			},
		})

		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:     "Force Reactive Disk",
			Callback: core.CallbackOnSpellHitTaken,
			ProcMask: core.ProcMaskMelee,
			Outcome:  core.OutcomeBlock,
			ICD:      time.Second,
			Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				procSpell.Cast(sim, spell.Unit)
			},
		})
	})

	// https://www.wowhead.com/classic/item=11669/naglering
	// Equip: When struck in combat inflicts 3 Arcane damage to the attacker.
	core.NewItemEffect(Naglering, func(agent core.Agent) {
		thornsArcaneDamageEffect(agent, Naglering, "Naglering", 3)
	})

	// https://www.wowhead.com/classic/item=18326/razor-gauntlets
	// Equip: When struck in combat inflicts 3 Arcane damage to the attacker.
	core.NewItemEffect(RazorGauntlets, func(agent core.Agent) {
		thornsArcaneDamageEffect(agent, RazorGauntlets, "Razor Gauntlets", 3)
	})

	// https://www.wowhead.com/classic/item=1168/skullflame-shield
	// Equip: When struck in combat has a 3% chance of stealing 35 life from target enemy. (Proc chance: 3%)
	// Equip: When struck in combat has a 1% chance of dealing 75 to 125 Fire damage to all targets around you. (Proc chance: 1%)
	core.NewItemEffect(SkullflameShield, func(agent core.Agent) {
		character := agent.GetCharacter()

		drainLifeActionID := core.ActionID{SpellID: 18817}
		healthMetrics := character.NewHealthMetrics(drainLifeActionID)
		drainLifeSpell := character.RegisterSpell(core.SpellConfig{
			ActionID:    drainLifeActionID,
			SpellSchool: core.SpellSchoolShadow,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			BonusCoefficient: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				result := spell.CalcAndDealDamage(sim, target, 35, spell.OutcomeAlwaysHit)
				character.GainHealth(sim, result.Damage*character.RaidLevelPayoutShare(target), healthMetrics)
			},
		})

		flamestrikeSpell := character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 18818},
			SpellSchool: core.SpellSchoolFire,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				for _, aoeTarget := range sim.Encounter.ActiveTargetUnits {
					spell.CalcAndDealDamage(sim, aoeTarget, sim.Roll(75, 125), spell.OutcomeMagicHit)
				}
			},
		})

		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:       "Drain Life Trigger",
			Callback:   core.CallbackOnSpellHitTaken,
			Outcome:    core.OutcomeLanded,
			ProcMask:   core.ProcMaskMelee,
			ProcChance: 0.03,
			Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				drainLifeSpell.Cast(sim, spell.Unit)
			},
		})

		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:       "Flamestrike Trigger",
			Callback:   core.CallbackOnSpellHitTaken,
			Outcome:    core.OutcomeLanded,
			ProcMask:   core.ProcMaskMelee,
			ProcChance: 0.01,
			Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				flamestrikeSpell.Cast(sim, spell.Unit)
			},
		})
	})

	// https://www.wowhead.com/classic/item=21190/wrath-of-cenarius
	// Gives a chance when your harmful spells land to increase the damage of your spells and effects by 132 for 10 sec.
	// (Proc chance: 5%)
	core.NewItemEffect(WrathOfCenarius, func(agent core.Agent) {
		character := agent.GetCharacter()
		buffAura := character.RegisterAura(core.Aura{
			ActionID: core.ActionID{SpellID: 25906},
			Label:    "Spell Blasting",
			Duration: time.Second * 10,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				character.AddStatDynamic(sim, stats.SpellDamage, 132)
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				character.AddStatDynamic(sim, stats.SpellDamage, -132)
			},
		})

		core.MakeProcTriggerAura(&agent.GetCharacter().Unit, core.ProcTrigger{
			Name:       "Spell Blasting Trigger",
			Callback:   core.CallbackOnSpellHitDealt,
			Outcome:    core.OutcomeLanded,
			ProcMask:   core.ProcMaskSpellDamage,
			ProcChance: 0.05,
			Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				buffAura.Activate(sim)
			},
		})
	})

	// https://www.wowhead.com/classic/item=21670/badge-of-the-swarmguard
	// Use: Chance on melee or ranged attack to grant 200 armor pen stacks up to 6 times.  Lasts 30 sec. (3 Min Cooldown)
	core.NewItemEffect(BadgeOfTheSwarmguard, func(agent core.Agent) {
		character := agent.GetCharacter()

		procAura := character.RegisterAura(core.Aura{
			Label:     "Insight of the Qiraji",
			ActionID:  core.ActionID{SpellID: 26481},
			Duration:  core.NeverExpires,
			MaxStacks: 6,
			OnStacksChange: func(aura *core.Aura, sim *core.Simulation, oldStacks int32, newStacks int32) {
				character.AddStatDynamic(sim, stats.ArmorPenetration, 200*float64(newStacks-oldStacks))
			},
		})

		auraLabel := "Badge of the Swarmguard"
		actionID := core.ActionID{ItemID: BadgeOfTheSwarmguard}
		trinketAura := core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:              auraLabel,
			ActionID:          actionID,
			Duration:          time.Second * 30,
			Callback:          core.CallbackOnSpellHitDealt,
			Outcome:           core.OutcomeLanded,
			ProcMask:          core.ProcMaskMeleeOrRanged,
			SpellFlagsExclude: core.SpellFlagSuppressEquipProcs,
			PPM:               10.0,
			Handler: func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
				procAura.Activate(sim)
				procAura.AddStack(sim)
			},
		})

		spell := character.RegisterSpell(core.SpellConfig{
			ActionID: actionID,
			Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,

			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 3,
				},
			},
			ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
				trinketAura.Activate(sim)
			},
		})

		character.AddMajorCooldown(core.MajorCooldown{
			Spell: spell,
			Type:  core.CooldownTypeDPS,
		})
	})

	core.AddEffectsToTest = true
}

func thornsArcaneDamageEffect(agent core.Agent, itemID int32, itemName string, damage float64) {
	character := agent.GetCharacter()

	procSpell := character.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{ItemID: itemID},
		SpellSchool: core.SpellSchoolArcane,
		ProcMask:    core.ProcMaskEmpty,
		// Forever's damage shields are never partially resisted (wowsims/forever 78adad9607).
		Flags: core.SpellFlagBinary | core.SpellFlagNoPartialResist | core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMagicHit)
		},
	})

	core.MakePermanent(character.GetOrRegisterAura(core.Aura{
		Label: fmt.Sprintf("Thorns (%s)", itemName),
		OnSpellHitTaken: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Landed() && spell.ProcMask.Matches(core.ProcMaskMelee) {
				procSpell.Cast(sim, spell.Unit)
			}
		},
	}))
}

var minorArmorReductionEffectCategory = "MinorArmorReduction"

// foreverLacerateSpellIDs are Forever's Lacerate ranks (sim/druid/bear_attacks.go), whose direct
// hit never procs Darkmoon Card: Heroism.
var foreverLacerateSpellIDs = []int32{1328617, 1328616, 414644, 1235826, 1235827}

// PunctureArmorAura is Bashguuder's and Rivenspike's debuff (17315), in the minor armor slot with
// Faerie Fire and Curse of Recklessness. Under Forever it takes 100 a stack (client 1.60.1.70938,
// SpellEffect aura 674 at -100; Classic took 200), so even three stacks lose that slot to either,
// as the logs have it: Puncture Armor never lands while Faerie Fire or Curse of Recklessness is on
// the target, and either one landing removes it (wowsims/forever EV-0147).
func PunctureArmorAura(target *core.Unit) *core.Aura {
	arpen := float64(200)
	if target.Env.IsForever() {
		arpen = 100
	}

	var effect *core.ExclusiveEffect
	aura := target.GetOrRegisterAura(core.Aura{
		Label:     "Puncture Armor",
		ActionID:  core.ActionID{SpellID: 17315},
		Duration:  time.Second * 30,
		MaxStacks: 3,
		OnStacksChange: func(aura *core.Aura, sim *core.Simulation, oldStacks int32, newStacks int32) {
			effect.SetPriority(sim, arpen*float64(newStacks))
		},
	})

	effect = aura.NewExclusiveEffect(minorArmorReductionEffectCategory, true, core.ExclusiveEffect{
		Priority: 0,
		OnGain: func(ee *core.ExclusiveEffect, sim *core.Simulation) {
			ee.Aura.Unit.AddStatDynamic(sim, stats.Armor, -ee.Priority)
		},
		OnExpire: func(ee *core.ExclusiveEffect, sim *core.Simulation) {
			ee.Aura.Unit.AddStatDynamic(sim, stats.Armor, ee.Priority)
		},
	})

	return aura
}

// Phantom Blade's Phantom Strike (9806): 100 armor off for 20 sec, in no exclusive category.
func PhantomStrikeAura(target *core.Unit) *core.Aura {
	return target.GetOrRegisterAura(core.Aura{
		Label:    "Phantom Strike",
		ActionID: core.ActionID{SpellID: 9806},
		Duration: time.Second * 20,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			aura.Unit.AddStatDynamic(sim, stats.Armor, -100)
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			aura.Unit.AddStatDynamic(sim, stats.Armor, 100)
		},
	})
}

// ArmorShatterAuras is Annihilator's debuff (16928), in the minor armor slot with Faerie Fire and
// Curse of Recklessness. Forever's takes 165 a stack (client 16928), so with either of them up it
// adds nothing, and it stays beside Sunder Armor and Expose Armor. The logs settle the slot: Armor
// Shatter never lands while Faerie Fire or Curse of Recklessness is on the target, and Curse of
// Recklessness landing removes it (wowsims/forever EV-0147, 178 reports). Until 2026-11-25 it bid in
// a category of its own and stacked with both (their 4f557cea22, which EV-0147 overturned).
func ArmorShatterAuras(target *core.Unit) *core.Aura {
	arpen := float64(200)
	if target.Env.IsForever() {
		arpen = 165
	}
	category := minorArmorReductionEffectCategory

	var effect *core.ExclusiveEffect
	aura := target.GetOrRegisterAura(core.Aura{
		Label:     "Armor Shatter",
		ActionID:  core.ActionID{SpellID: 16928},
		Duration:  time.Second * 45,
		MaxStacks: 3,
		OnStacksChange: func(aura *core.Aura, sim *core.Simulation, oldStacks int32, newStacks int32) {
			effect.SetPriority(sim, arpen*float64(newStacks))
		},
	})

	effect = aura.NewExclusiveEffect(category, true, core.ExclusiveEffect{
		Priority: 0,
		OnGain: func(ee *core.ExclusiveEffect, sim *core.Simulation) {
			ee.Aura.Unit.AddStatDynamic(sim, stats.Armor, -ee.Priority)
		},
		OnExpire: func(ee *core.ExclusiveEffect, sim *core.Simulation) {
			ee.Aura.Unit.AddStatDynamic(sim, stats.Armor, ee.Priority)
		},
	})

	return aura
}

// registerForeverStatTrinket registers an on-use stat trinket on the shared burst trinket
// category (1141), the way core.NewSimpleStatOffensiveTrinketEffect does. The difference is that
// the stats and the duration come per character, for a trinket whose buff depends on the
// encounter (Golden Banana in a forest) or that only has its use under Forever (Eye of the Beast).
// categoryCooldown is how long the other burst trinkets wait after it.
func registerForeverStatTrinket(character *core.Character, itemID int32, bonus stats.Stats, duration, cooldown, categoryCooldown time.Duration) {
	core.RegisterTemporaryStatsOnUseCD(character, fmt.Sprintf("ItemActive-%d", itemID), bonus, duration, core.SpellConfig{
		ActionID: core.ActionID{ItemID: itemID},
		Flags:    core.SpellFlagOffensiveEquipment,
		Cast: core.CastConfig{
			CD: core.Cooldown{
				Timer:    character.NewTimer(),
				Duration: cooldown,
			},
			SharedCD: core.Cooldown{
				Timer:    character.GetOffensiveTrinketCD(),
				Duration: categoryCooldown,
			},
		},
	})
}

// addTerrainStats gives the character bonus for the whole fight under Forever when the
// encounter's outdoor_terrain is one of terrains. It is for the trinkets whose equip grows in
// some areas, like Rune of the Guard Captain in a forest.
func addTerrainStats(character *core.Character, bonus stats.Stats, terrains ...proto.OutdoorTerrain) {
	if character.Env.IsForever() && slices.Contains(terrains, character.Env.Encounter.OutdoorTerrain) {
		character.AddStats(bonus)
	}
}

// takesHits is whether anything in the encounter hits the character: the boss tanking it, or
// the raid damage on the players it isn't tanking (Encounter.raid_damage_hits_per_minute, or a
// healing fight's raid_damage).
func takesHits(character *core.Character) bool {
	encounter := &character.Env.Encounter
	if (encounter.RaidDamageHitsPerMinute > 0 && encounter.RaidDamagePerHit > 0) || len(encounter.RaidDamage) > 0 {
		return true
	}
	for _, target := range encounter.TargetUnits {
		if target.CurrentTarget == &character.Unit {
			return true
		}
	}
	return false
}

// EV-0119: Ironfoe's chance per landed hit under Forever, twice as likely against an Orc.
func IronfoeForeverChance(target *core.Unit) float64 {
	if target.MobFamily == proto.MobFamily_MobFamilyOrc {
		return 0.06
	}
	return 0.03
}

// EV-0021: Dragon's Call's rate and cooldown under Forever.
const (
	DragonsCallForeverPPM = 4.5
	DragonsCallForeverICD = 45 * time.Second
)

// EV-0025: Blade of Eternal Darkness's chance under Forever, 1.8 procs a minute on a cast of
// castTime, at least 1.5 s.
func BladeOfEternalDarknessChance(castTime time.Duration) float64 {
	return 1.8 * max(castTime, core.GCDDefault).Seconds() / 60
}

// EV-0151: Flame Wrath's ring of fire under Forever, 154 with the row's 0.267 variance.
const (
	FlameWrathForeverMin = 154 * (1 - 0.2666666805744171/2)
	FlameWrathForeverMax = 154 * (1 + 0.2666666805744171/2)
)

// EV-0184: the share of the previous jump's damage each Chain Lightning jump of Masterwork
// Stormhammer deals under Forever.
const MasterworkStormhammerForeverJump = 0.7

// EV-0179: the heal each tick of Barovian Family Sword's drain gives under Forever.
const BarovianFamilySwordForeverTickHeal = 49

// shahramMissChance is how often Shahram's own spells miss a target of that level, whatever the
// wearer's hit: 17% at 63 (Flames 221 of 1,307, Curse 46 of 222), 2% at 60 to 62 and never below (user
// ruling 2027-01-02, Forever's Warcraft Logs). It is a level 60 creature's roll, not the players' spell
// table. Might of Shahram, which raid bosses are immune to, doesn't roll it: its miss wasn't measured.
func shahramMissChance(targetLevel int32) float64 {
	switch {
	case targetLevel >= 63:
		return 0.17
	case targetLevel >= 60:
		return 0.02
	default:
		return 0
	}
}

// shahramCritChance is how often the Flames of Shahram crit, for 1.5 times.
const shahramCritChance = 0.05

// shahramOutcome rolls the miss and the crit of a spell Shahram casts, with nothing of the wearer's.
func shahramOutcome(spell *core.Spell, critChance float64) core.OutcomeApplier {
	return func(sim *core.Simulation, result *core.SpellResult, _ *core.AttackTable) {
		metrics := &spell.SpellMetrics()[result.Target.UnitIndex]
		switch {
		case sim.Proc(shahramMissChance(result.Target.Level), "Shahram Miss"):
			result.Outcome = core.OutcomeMiss
			result.Damage = 0
			metrics.Misses++
		case critChance > 0 && sim.Proc(critChance, "Shahram Crit"):
			result.Outcome = core.OutcomeCrit
			result.Damage *= 1.5
			metrics.Crits++
		default:
			result.Outcome = core.OutcomeHit
			metrics.Hits++
		}
	}
}

// EV-0125: under Forever Shahram picks Flames, Will, Might, Blessing, Fist and Curse about 7:5:2:2:2:2
// (wowsims/forever, Warcraft Logs). ShahramForeverSpell turns a roll in [0, 1) into the index in
// Blackblade of Shahram's castableSpells (Curse, Might, Fist, Blessing, Will, Flames).
func ShahramForeverSpell(roll float64) int {
	weights := [6]float64{2, 2, 2, 2, 5, 7}
	pick := roll * 20
	for i, w := range weights {
		if pick < w {
			return i
		}
		pick -= w
	}
	return 5
}
