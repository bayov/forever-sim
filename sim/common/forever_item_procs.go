package common

import (
	"time"

	"github.com/wowsims/classic/sim/common/itemhelpers"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// Items whose chance on hit, equip proc or use only the Forever client gives the sim. Classic's
// versions of them stay without effects. Every value is from client 1.60.1.71037 (ItemEffect,
// SpellEffect, SpellCategories, SpellMisc and SpellDuration on wago.tools). The client states no
// rate for these chances on hit (ProcChance 101, no SpellProcsPerMinute row), so a rate is the
// one wowsims/forever measured from Warcraft Logs where it has one (the EV id beside it), else the
// one the item's chance-on-hit entry carries in their db.json, and 1 PPM, the usual rate of a
// Classic weapon proc, where it has neither.
//
// A spell's damage with variance v is its base points times 1 - v/2 to 1 + v/2.
const (
	DwarvenHandCannon           = 2099
	Hurricane                   = 2824
	TaranIcebreaker             = 2915
	SulthrazeTheLasher          = 9372
	ForceOfMagma                = 11803
	AngerforgesBattleAxe        = 11816
	FieryPlateGauntlets         = 12631
	StormGauntlets              = 12632
	ShellLauncherShotgun        = 13146
	TheBlackrockSlicer          = 13285
	Demonshear                  = 13348
	GargoyleShredderTalons      = 13399
	SoulBreaker                 = 13408
	IcebladeHacker              = 13952
	WarbladeOfCaerDarrow        = 13982
	ShimmeringPlatinumWarhammer = 15418
	ForceOfWill                 = 11810
	Windreaper                  = 15853
	DarkIronRifle               = 16004
	IchorSpitter                = 17002
	Waveslicer                  = 18324
	ForceImbuedGauntlets        = 18383
	Hedgecutter                 = 18498
	XorothianFirestick          = 18755
	SerenityField               = 272439
	LightcrestHammer            = 276419
	FlamebreakTalisman          = 280071
	MalownsSlam                 = 13393
	MindtapTalisman             = 18371
	Bonecrusher                 = 18420
	RoyalSealOfEldreThalas      = 18471
	InfernalLasso               = 219345
	VigilanceCharm              = 18370
	LionHornOfStormwind         = 14557
)

// foreverProc is a Forever chance on hit: DmgMin to DmgMin + DmgRange when the spell lands, then
// Tick damage every TickLength for Ticks ticks. Against a target that Vs matches, the direct
// damage is VsMultiplier times as much.
type foreverProc struct {
	PPM         float64
	SpellID     int32
	School      core.SpellSchool
	DefenseType core.DefenseType

	DmgMin, DmgRange float64

	Tick       float64
	Ticks      int32
	TickLength time.Duration

	VsMultiplier float64
	Vs           func(target *core.Unit) bool

	// FrontMultiplier multiplies the damage and the ticks when the wearer stands in front of the
	// target (Amalgamation Splitter's).
	FrontMultiplier float64

	// OnEquip adds the item's other effects.
	OnEquip func(character *core.Character)
}

func newForeverWeaponProc(itemID int32, name string, p foreverProc) {
	itemhelpers.CreateWeaponProcSpellByRuleset(itemID, name, 0, p.PPM, func(character *core.Character) *core.Spell {
		if p.OnEquip != nil {
			p.OnEquip(character)
		}
		front := func() float64 {
			if p.FrontMultiplier > 0 && character.PseudoStats.InFrontOfTarget {
				return p.FrontMultiplier
			}
			return 1
		}
		config := core.SpellConfig{
			ActionID:         core.ActionID{SpellID: p.SpellID},
			SpellSchool:      p.School,
			DefenseType:      p.DefenseType,
			CastType:         itemhelpers.ProcCastType(character, p.DefenseType),
			ProcMask:         core.ProcMaskEmpty,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
		}
		if p.DefenseType == core.DefenseTypeMelee {
			// Like the other phantom strikes, it can't proc equip effects.
			config.ProcMask = core.ProcMaskMeleeSpecial
			config.Flags = core.SpellFlagSuppressEquipProcs | core.SpellFlagItemProcHit
		}
		if p.Ticks > 0 {
			config.Dot = core.DotConfig{
				Aura:          core.Aura{Label: name},
				NumberOfTicks: p.Ticks,
				TickLength:    p.TickLength,
				OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
					dot.Snapshot(target, p.Tick*front(), isRollover)
				},
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
				},
			}
		}
		if p.DmgMin == 0 {
			config.Flags |= core.SpellFlagPureDot
		}

		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			if p.DmgMin == 0 {
				result := spell.CalcAndDealOutcome(sim, target, foreverProcOutcome(spell, p.DefenseType, false))
				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
				return
			}
			damage := p.DmgMin
			if p.DmgRange > 0 {
				damage += sim.RandomFloat(name) * p.DmgRange
			}
			if p.Vs != nil && p.Vs(target) {
				damage *= p.VsMultiplier
			}
			damage *= front()
			result := spell.CalcAndDealDamage(sim, target, damage, foreverProcOutcome(spell, p.DefenseType, true))
			if p.Ticks > 0 && result.Landed() {
				spell.Dot(target).Apply(sim)
			}
		}
		return character.RegisterSpell(config)
	})
}

// foreverProcOutcome is the attack table a proc spell rolls on, by its defense type.
func foreverProcOutcome(spell *core.Spell, defenseType core.DefenseType, canCrit bool) core.OutcomeApplier {
	switch defenseType {
	case core.DefenseTypeMelee:
		return core.Ternary(canCrit, spell.OutcomeMeleeSpecialHitAndCrit, spell.OutcomeMeleeSpecialHit)
	case core.DefenseTypeRanged:
		return core.Ternary(canCrit, spell.OutcomeRangedHitAndCrit, spell.OutcomeRangedHit)
	default:
		return core.Ternary(canCrit, spell.OutcomeMagicHitAndCrit, spell.OutcomeMagicHit)
	}
}

// foreverDamagingOnlyOnHit are the on-hit equips that need an attack that deals damage.
var foreverDamagingOnlyOnHit = map[int32]bool{
	1298414: true, // Iceblade Hacker
	1298499: true, // Warblade of Caer Darrow
}

// newForeverOnHitDamage is a Forever equip that deals DmgMin to DmgMin + DmgRange with every
// landed attack in procMask (a weapon's own mask for "attacks with this weapon").
//
// The ones off the melee table can miss, and crit by their own table: Storm, Force Imbued and Fiery
// Plate Gauntlets roll spell hit and crit for 1.5 times, Hurricane ranged hit and crit for 2 times
// (user ruling 2027-01-01, Forever's Warcraft Logs: 349 of 4,297 gauntlet hits missed against level
// 63, 8.1% [7.3, 9.0], and 0 of 2,935 at 61 and 62; wowsims/forever's roll the same). Before, they
// always landed, and Hurricane's crit by spell crit for 1.5 times.
func newForeverOnHitDamage(itemID int32, name string, spellID int32, school core.SpellSchool, defenseType core.DefenseType,
	dmgMin, dmgRange float64, procMask func(character *core.Character) core.ProcMask) {

	core.NewItemEffect(itemID, func(agent core.Agent) {
		character := agent.GetCharacter()
		if character.Env.IsForever() {
			registerForeverOnHitDamage(character, name, spellID, school, defenseType, dmgMin, dmgRange, procMask(character))
		}
	})
}

func registerForeverOnHitDamage(character *core.Character, name string, spellID int32, school core.SpellSchool, defenseType core.DefenseType,
	dmgMin, dmgRange float64, mask core.ProcMask) {

	if mask == core.ProcMaskUnknown {
		return
	}
	flags := core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell | core.SpellFlagSuppressEquipProcs | core.SpellFlagSuppressWeaponProcs | core.SpellFlagItemProcHit
	// Blizzard's hotfixes of 2026-12-08: Iceblade Hacker's and Warblade of Caer Darrow's equips no
	// longer go off on non-damaging attacks (Sunder Armor) or twice on Execute. Our Execute is one
	// hit, so only the no-damage case needs a rule.
	damagingOnly := foreverDamagingOnlyOnHit[spellID]
	// A spell whose client row states Suppress Caster Procs gets SpellFlagNoProcs in RegisterSpell
	// (core/client_spell_attributes.go): Warblade of Caer Darrow's 1298499, none of whose 3,045 lone
	// crits refreshed the wearer's Vengeance where 36 to 53% of the other crits did (EV-0165), Iceblade
	// Hacker's 1298414, and the ranged procs such as Barbaric Crossbow's Wound.
	spell := character.RegisterSpell(core.SpellConfig{
		ActionID:         core.ActionID{SpellID: spellID},
		SpellSchool:      school,
		DefenseType:      defenseType,
		CastType:         itemhelpers.ProcCastType(character, defenseType),
		ProcMask:         core.Ternary(defenseType == core.DefenseTypeMelee, core.ProcMaskMeleeSpecial, core.ProcMaskEmpty),
		Flags:            flags,
		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			damage := dmgMin
			if dmgRange > 0 {
				damage += sim.RandomFloat(name) * dmgRange
			}
			outcome := foreverProcOutcome(spell, defenseType, true)
			if defenseType == core.DefenseTypeMelee {
				// EV-0164: Iceblade Hacker's and Warblade's rows are Always Hit: none of their
				// events in the logs missed or was dodged, parried or blocked, and they crit at the
				// wearer's melee crit for twice the damage.
				outcome = spell.OutcomeMeleeSpecialCritOnly
			}
			spell.CalcAndDealDamage(sim, target, damage, outcome)
		},
	})
	core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
		Name:              name + " Trigger",
		Callback:          core.CallbackOnSpellHitDealt,
		Outcome:           core.OutcomeLanded,
		ProcMask:          mask,
		SpellFlagsExclude: core.SpellFlagSuppressEquipProcs,
		Handler: func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
			if damagingOnly && result.Damage <= 0 {
				return
			}
			spell.Cast(sim, result.Target)
		},
	})
}

func itemMeleeMask(itemID int32) func(*core.Character) core.ProcMask {
	return func(character *core.Character) core.ProcMask {
		return character.GetProcMaskForItem(itemID) & core.ProcMaskMelee
	}
}

func allMeleeMask(*core.Character) core.ProcMask { return core.ProcMaskMelee }

func isMobType(mobType proto.MobType) func(*core.Unit) bool {
	return func(target *core.Unit) bool { return target.MobType == mobType }
}

func isMobFamily(families ...proto.MobFamily) func(*core.Unit) bool {
	return func(target *core.Unit) bool {
		for _, family := range families {
			if target.MobFamily == family {
				return true
			}
		}
		return false
	}
}

func init() {
	// Weapons, chance on hit

	// Angerforge's Battle Axe: Slaughter (1300783), 109 Physical on the melee table. Trolls and
	// Orcs take twice as much (effect 2) and are horrified, which a boss shrugs off.
	core.RegisterItemConditions(AngerforgesBattleAxe, core.ConditionVsTrollsOrOrcs)
	// EV-0153: 2 procs a minute (wowsims/forever, Warcraft Logs).
	newForeverWeaponProc(AngerforgesBattleAxe, "Angerforge's Battle Axe", foreverProc{PPM: 2, SpellID: 1300783,
		School: core.SpellSchoolPhysical, DefenseType: core.DefenseTypeMelee, DmgMin: 109,
		VsMultiplier: 2, Vs: isMobFamily(proto.MobFamily_MobFamilyTroll, proto.MobFamily_MobFamilyOrc)})

	// Demonshear: Shadow Bolt (17483), 150 Shadow, then 34 every 2 sec for 6 sec. 1.1 PPM.
	newForeverWeaponProc(Demonshear, "Demonshear", foreverProc{PPM: 1.1, SpellID: 17483,
		School: core.SpellSchoolShadow, DefenseType: core.DefenseTypeMagic, DmgMin: 150,
		Tick: 34, Ticks: 3, TickLength: time.Second * 2})

	// Force of Magma: Firebolt (18086), 182 Fire. 2 PPM.
	newForeverWeaponProc(ForceOfMagma, "Force of Magma", foreverProc{PPM: 2, SpellID: 18086,
		School: core.SpellSchoolFire, DefenseType: core.DefenseTypeMagic, DmgMin: 182})

	// Gargoyle Shredder Talons: Rend (1320824), a bleed of 20 every 2 sec for 14 sec.
	// EV-0183: 2.05 procs a minute (wowsims/forever, Warcraft Logs).
	newForeverWeaponProc(GargoyleShredderTalons, "Gargoyle Shredder Talons", foreverProc{PPM: 2.05, SpellID: 1320824,
		School: core.SpellSchoolPhysical, DefenseType: core.DefenseTypeMelee,
		Tick: 20, Ticks: 7, TickLength: time.Second * 2})

	// Hedgecutter (1302344): 42 Arcane, variance 0.42 (33.2 to 50.8). Plants take three times as
	// much (effect 2).
	core.RegisterItemConditions(Hedgecutter, core.ConditionVsPlants)
	// EV-0183: 1.95 procs a minute (wowsims/forever, Warcraft Logs).
	newForeverWeaponProc(Hedgecutter, "Hedgecutter", foreverProc{PPM: 1.95, SpellID: 1302344,
		School: core.SpellSchoolArcane, DefenseType: core.DefenseTypeMagic, DmgMin: 42 * 0.79, DmgRange: 42 * 0.42,
		VsMultiplier: 3, Vs: isMobFamily(proto.MobFamily_MobFamilyPlant)})

	// Iceblade Hacker: its Frostbolt (1298416), 105 Frost, variance 0.6 (73.5 to 136.5), and a 50%
	// slow. Its equip (1298414) deals 40.7 Frost with each melee attack of the axe, on the melee
	// table, which always lands (EV-0164). Its Frostbolt procs 2 times a minute (EV-0136, Warcraft
	// Logs).
	newForeverWeaponProc(IcebladeHacker, "Iceblade Hacker", foreverProc{PPM: 2, SpellID: 1298416,
		School: core.SpellSchoolFrost, DefenseType: core.DefenseTypeMagic, DmgMin: 73.5, DmgRange: 63,
		OnEquip: func(character *core.Character) {
			registerForeverOnHitDamage(character, "Iceblade Hacker Frost", 1298414, core.SpellSchoolFrost, core.DefenseTypeMelee,
				40.7, 0, itemMeleeMask(IcebladeHacker)(character))
		}})

	// Ichor Spitter: Poison (17511), 8 Nature every 2 sec for 20 sec.
	newForeverWeaponProc(IchorSpitter, "Ichor Spitter", foreverProc{PPM: 1, SpellID: 17511,
		School: core.SpellSchoolNature, DefenseType: core.DefenseTypeMagic,
		Tick: 8, Ticks: 10, TickLength: time.Second * 2})

	// Lightcrest Hammer: Smite (1299631), 105 Holy, twice as much to Undead (effect 2). 3.6 PPM.
	core.RegisterItemConditions(LightcrestHammer, core.MobTypeCondition(proto.MobType_MobTypeUndead))
	newForeverWeaponProc(LightcrestHammer, "Lightcrest Hammer", foreverProc{PPM: 3.6, SpellID: 1299631,
		School: core.SpellSchoolHoly, DefenseType: core.DefenseTypeMagic, DmgMin: 105,
		VsMultiplier: 2, Vs: isMobType(proto.MobType_MobTypeUndead)})

	// Shimmering Platinum Warhammer: Lightning Bolt (19874), 252 Nature, variance 0.3256 (211 to
	// 293).
	// EV-0177: 2.05 procs a minute, observed 2.03 [1.91, 2.16] on 924 procs in 8,797 hits of 6
	// wearers (wowsims/forever's count of 2026-11-13 to 11-26, Warcraft Logs).
	newForeverWeaponProc(ShimmeringPlatinumWarhammer, "Shimmering Platinum Warhammer", foreverProc{PPM: 2.05, SpellID: 19874,
		School: core.SpellSchoolNature, DefenseType: core.DefenseTypeMagic, DmgMin: 252 * (1 - 0.32558140159/2), DmgRange: 252 * 0.32558140159})

	// Soul Breaker (17506): 10 Shadow every sec for 10 sec, and as much mana.
	// EV-0234: 1.85 procs a minute, observed 1.87 [1.66, 2.04] on 380 procs in 7,617 hits of 7
	// wearers (wowsims/forever, Warcraft Logs).
	newForeverWeaponProc(SoulBreaker, "Soul Breaker", foreverProc{PPM: 1.85, SpellID: 17506,
		School: core.SpellSchoolShadow, DefenseType: core.DefenseTypeMagic,
		Tick: 10, Ticks: 10, TickLength: time.Second})

	// Sul'thraze the Lasher: Rage of Sul'thraze (1294430), 159 Shadow, variance 0.8 (95.4 to
	// 222.6), and 180 less attack power on the target for 15 sec. Shadow Lash (1294431) follows 5
	// sec later with 159 more. Trolls take twice the second part (effect 5), which we leave out.
	// EV-0136: 1.45 procs a minute (wowsims/forever, Warcraft Logs).
	newForeverWeaponProc(SulthrazeTheLasher, "Sul'thraze the Lasher", foreverProc{PPM: 1.45, SpellID: 1294430,
		School: core.SpellSchoolShadow, DefenseType: core.DefenseTypeMagic, DmgMin: 95.4, DmgRange: 127.2,
		Tick: 159, Ticks: 1, TickLength: time.Second * 5})

	// Taran Icebreaker: Fireball (16415), 300 Fire, variance 0.2 (270 to 330), then 25 every 2 sec
	// for 8 sec.
	// EV-0136: 0.95 procs a minute (wowsims/forever, Warcraft Logs).
	newForeverWeaponProc(TaranIcebreaker, "Taran Icebreaker", foreverProc{PPM: 0.95, SpellID: 16415,
		School: core.SpellSchoolFire, DefenseType: core.DefenseTypeMagic, DmgMin: 270, DmgRange: 60,
		Tick: 25, Ticks: 4, TickLength: time.Second * 2})

	// The Blackrock Slicer: Wound (17407), 100 Physical, variance 1 (50 to 150), on the melee
	// table, then 13 every sec for 10 sec.
	// EV-0136: 1.95 procs a minute (wowsims/forever, Warcraft Logs).
	newForeverWeaponProc(TheBlackrockSlicer, "The Blackrock Slicer", foreverProc{PPM: 1.95, SpellID: 17407,
		School: core.SpellSchoolPhysical, DefenseType: core.DefenseTypeMelee, DmgMin: 50, DmgRange: 100,
		Tick: 13, Ticks: 10, TickLength: time.Second})

	// Waveslicer (1302166): 70 Nature. Aquatic enemies take three times as much, and no boss we
	// sim is Aquatic.
	// EV-0136: 1.95 procs a minute (wowsims/forever, Warcraft Logs).
	newForeverWeaponProc(Waveslicer, "Waveslicer", foreverProc{PPM: 1.95, SpellID: 1302166,
		School: core.SpellSchoolNature, DefenseType: core.DefenseTypeMagic, DmgMin: 70})

	// Windreaper (20586): 21 Nature every 2 sec for 10 sec.
	newForeverWeaponProc(Windreaper, "Windreaper", foreverProc{PPM: 1, SpellID: 20586,
		School: core.SpellSchoolNature, DefenseType: core.DefenseTypeMagic,
		Tick: 21, Ticks: 5, TickLength: time.Second * 2})

	// Ranged weapons, chance on hit. Each spell rolls on the ranged table.

	// Dark Iron Rifle: Shadow Shot (29641), 26 Shadow, variance 0.364 (21.3 to 30.7).
	newForeverWeaponProc(DarkIronRifle, "Dark Iron Rifle", foreverProc{PPM: 1, SpellID: 29641,
		School: core.SpellSchoolShadow, DefenseType: core.DefenseTypeRanged, DmgMin: 26 * (1 - 0.36363637447/2), DmgRange: 26 * 0.36363637447})

	// Dwarven Hand Cannon: Flaming Cannonball (29639), 49 Fire, variance 0.39 (39.4 to 58.6).
	// EV-0136: 4 procs a minute (wowsims/forever, Warcraft Logs).
	newForeverWeaponProc(DwarvenHandCannon, "Dwarven Hand Cannon", foreverProc{PPM: 4, SpellID: 29639,
		School: core.SpellSchoolFire, DefenseType: core.DefenseTypeRanged, DmgMin: 49 * (1 - 0.3902438879/2), DmgRange: 49 * 0.3902438879})

	// Shell Launcher Shotgun: Flaming Shell (29647), 38.5 Fire, variance 0.364 (31.5 to 45.5).
	// EV-0209: 3.75 procs a minute, observed 3.75 [3.65, 3.87] on 4,519 procs in 31,398 hits of 22
	// wearers, Auto Shots, ranged abilities and Serpent Sting landings (wowsims/forever, Warcraft Logs).
	newForeverWeaponProc(ShellLauncherShotgun, "Shell Launcher Shotgun", foreverProc{PPM: 3.75, SpellID: 29647,
		School: core.SpellSchoolFire, DefenseType: core.DefenseTypeRanged, DmgMin: 31.5, DmgRange: 14})

	// Xorothian Firestick: Xorothian Fire (1302343), 14 Fire every sec for 3 sec.
	newForeverWeaponProc(XorothianFirestick, "Xorothian Firestick", foreverProc{PPM: 1, SpellID: 1302343,
		School: core.SpellSchoolFire, DefenseType: core.DefenseTypeRanged,
		Tick: 14, Ticks: 3, TickLength: time.Second})

	// Equips that deal damage with every landed attack (ProcChance 100)

	// Fiery Plate Gauntlets: Fire Strike (7714), 4 Fire with each melee attack.
	newForeverOnHitDamage(FieryPlateGauntlets, "Fiery Plate Gauntlets", 7714, core.SpellSchoolFire, core.DefenseTypeMagic, 4, 0, allMeleeMask)

	// Force Imbued Gauntlets: Force Imbued (1302247), 2 Arcane with each melee attack.
	newForeverOnHitDamage(ForceImbuedGauntlets, "Force Imbued Gauntlets", 1302247, core.SpellSchoolArcane, core.DefenseTypeMagic, 2, 0, allMeleeMask)

	// Hurricane: Frost Arrow (29502), 8 Frost, variance 0.5 (6 to 10), with each ranged auto shot,
	// on the ranged table (its client row's defense type).
	newForeverOnHitDamage(Hurricane, "Hurricane", 29502, core.SpellSchoolFrost, core.DefenseTypeRanged, 6, 4, func(character *core.Character) core.ProcMask {
		return character.GetProcMaskForItem(Hurricane) & core.ProcMaskRangedAuto
	})

	// Storm Gauntlets: Lightning Strike (16614), 3 Nature with each melee attack.
	newForeverOnHitDamage(StormGauntlets, "Storm Gauntlets", 16614, core.SpellSchoolNature, core.DefenseTypeMagic, 3, 0, allMeleeMask)

	// Warblade of Caer Darrow (1298499): 27.72 Frost, variance 0.4 (22.2 to 33.3), with each melee
	// attack of the sword, on the melee table, which always lands (EV-0164).
	newForeverOnHitDamage(WarbladeOfCaerDarrow, "Warblade of Caer Darrow", 1298499, core.SpellSchoolFrost, core.DefenseTypeMelee,
		27.72*0.8, 27.72*0.4, itemMeleeMask(WarbladeOfCaerDarrow))

	// Trinkets

	// Flamebreak Talisman: Use: 33 Agility for 30 sec, and 33 more with an elemental nearby
	// (1315878). 5 min cooldown, and 30 sec on the burst trinket category.
	core.RegisterItemConditions(FlamebreakTalisman, core.MobTypeCondition(proto.MobType_MobTypeElemental))
	core.NewItemEffect(FlamebreakTalisman, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}
		agility := 33.0
		for _, target := range character.Env.Encounter.TargetUnits {
			if target.MobType == proto.MobType_MobTypeElemental {
				agility = 66
			}
		}
		registerForeverStatTrinket(character, FlamebreakTalisman, stats.Stats{stats.Agility: agility},
			time.Second*30, time.Minute*5, time.Second*30)
	})

	// Serenity Field: Use: 72 Spirit for 15 sec (1291103). 6 min cooldown, and 15 sec on the burst
	// trinket category.
	core.NewItemEffect(SerenityField, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}
		registerForeverStatTrinket(character, SerenityField, stats.Stats{stats.Spirit: 72},
			time.Second*15, time.Minute*6, time.Second*15)
	})

	// Force of Will: equip aura 15594 rolls 6.2% on each melee hit taken that deals damage, a white
	// swing or a melee ability, on a 30 sec cooldown; its buff 15595 takes 51 off each Physical hit
	// for 10 sec, before armor, at most half the hit (EV-0154: 11,914 procs on 192,506 isolated
	// landed swings, 845 on 13,780 abilities, none on misses, dodges, parries or hits for 0; the
	// cut is 51 x the share armor lets through).
	core.NewItemEffect(ForceOfWill, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}
		buff := character.RegisterAura(core.Aura{
			Label:    "Force of Will",
			ActionID: core.ActionID{SpellID: 15595},
			Duration: time.Second * 10,
			OnGain: func(aura *core.Aura, _ *core.Simulation) {
				aura.Unit.PseudoStats.BonusPhysicalDamageTakenBeforeArmor -= 51
			},
			OnExpire: func(aura *core.Aura, _ *core.Simulation) {
				aura.Unit.PseudoStats.BonusPhysicalDamageTakenBeforeArmor += 51
			},
		})
		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:       "Force of Will Trigger",
			ActionID:   core.ActionID{SpellID: 15594},
			Callback:   core.CallbackOnSpellHitTaken,
			ProcMask:   core.ProcMaskMelee,
			Outcome:    core.OutcomeLanded,
			Harmful:    true,
			ProcChance: 0.062,
			ICD:        time.Second * 30,
			Handler: func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
				buff.Activate(sim)
			},
		})
	})

	// Vigilance Charm: Use: Vigilant (1302264), 20% Dodge for 20 sec or until we dodge 3 attacks.
	// 6 min cooldown, and 20 sec on category 2554, which the other defensive uses share (ItemEffect
	// 235432; SpellAuraOptions ProcCharges 3). The row's ProcFlags name hits taken, and the tooltip
	// says it's a dodge that spends a charge, so a hit, a miss, a parry or a block spends none
	// (wowsims/forever has it so too).
	core.NewItemEffect(VigilanceCharm, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}
		const dodge = 20 * core.DodgeRatingPerDodgeChance
		actionID := core.ActionID{ItemID: VigilanceCharm}
		buff := character.RegisterAura(core.Aura{
			Label:     "Vigilant",
			ActionID:  actionID,
			Duration:  time.Second * 20,
			MaxStacks: 3,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				character.AddStatDynamic(sim, stats.Dodge, dodge)
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				character.AddStatDynamic(sim, stats.Dodge, -dodge)
			},
			OnSpellHitTaken: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if result.Outcome.Matches(core.OutcomeDodge) {
					aura.RemoveStack(sim)
				}
			},
		})
		character.AddMajorCooldown(core.MajorCooldown{
			Type: core.CooldownTypeSurvival,
			Spell: character.RegisterSpell(core.SpellConfig{
				ActionID: actionID,
				Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagDefensiveEquipment,
				Cast: core.CastConfig{
					CD: core.Cooldown{
						Timer:    character.NewTimer(),
						Duration: time.Minute * 6,
					},
					SharedCD: core.Cooldown{
						Timer:    character.GetDefensiveTrinketCD(),
						Duration: time.Second * 20,
					},
				},
				ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
					buff.Activate(sim)
					buff.SetStacks(sim, buff.MaxStacks)
				},
			}),
		})
	})

	// The Lion Horn of Stormwind: equip aura 20847 rolls on a melee swing or ability that hits us
	// (ProcFlags 0x28), on a 60 sec cooldown (ProcCategoryRecovery), and its buff 18946 gives the
	// party 725 bonus armor (aura 674) for 30 sec. ProcChance is 10, which the tooltip prints halved
	// as 5%, "doubled in Strongholds and Cities", so a raid or dungeon fight rolls 5%
	// (wowsims/forever's R-0057 has it so too). We don't model the 30 yards it reaches, or pets.
	core.NewItemEffect(LionHornOfStormwind, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}
		const armor = 725
		buffs := character.NewPartyAuraArray(func(unit *core.Unit) *core.Aura {
			return unit.GetOrRegisterAura(core.Aura{
				Label:    "The Lion Horn of Stormwind",
				ActionID: core.ActionID{SpellID: 18946},
				Duration: time.Second * 30,
				OnGain: func(aura *core.Aura, sim *core.Simulation) {
					aura.Unit.AddStatDynamic(sim, stats.BonusArmor, armor)
				},
				OnExpire: func(aura *core.Aura, sim *core.Simulation) {
					aura.Unit.AddStatDynamic(sim, stats.BonusArmor, -armor)
				},
			})
		})
		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:       "The Lion Horn of Stormwind Trigger",
			ActionID:   core.ActionID{SpellID: 20847},
			Callback:   core.CallbackOnSpellHitTaken,
			ProcMask:   core.ProcMaskMelee,
			Outcome:    core.OutcomeLanded,
			ProcChance: 0.05,
			ICD:        time.Minute,
			Handler: func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
				for _, buff := range buffs {
					if buff != nil {
						buff.Activate(sim)
					}
				}
			},
		})
	})

	// Malown's Slam: "Knocks target silly for 2 sec and increases Strength by 53 for 20 sec" (17500,
	// the Forever tooltip). Classic's 50 for 30 sec has no effect in the sim, so only Forever gets it.
	// The row states no rate, so we take malownsSlamPPM.
	itemhelpers.CreateWeaponProcAuraByRuleset(MalownsSlam, "Malown's Slam", 0, malownsSlamPPM, func(character *core.Character) *core.Aura {
		return character.NewTemporaryStatsAura("Malown's Slam", core.ActionID{SpellID: 17500}, stats.Stats{stats.Strength: 53}, time.Second*20)
	})

	// Bonecrusher: "+30 Attack Power against Undead" under Forever. Classic's has none.
	core.NewMobTypeAttackPowerEffectForever(Bonecrusher, []proto.MobType{proto.MobType_MobTypeUndead}, 0, 30)

	// Royal Seal of Eldre'Thalas: "Grants an additional 18 spell damage against Demons" under Forever
	// (1318476, aura 180 with creature type mask 4). The 18 spell damage for every target is in the
	// item's stats.
	core.NewMobTypeSpellPowerEffectForever(RoyalSealOfEldreThalas, []proto.MobType{proto.MobType_MobTypeDemon}, 0, 18)

	// Mindtap Talisman: "Use: Tap your mind, restoring 1250 mana over 10 sec, but reducing Intellect
	// by 60 for 2 min. (7 Min Cooldown)" (1302205: 125 mana every sec for 10 sec). We press it once
	// we're 1250 mana short.
	core.NewItemEffect(MindtapTalisman, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() || !character.HasManaBar() {
			return
		}
		actionID := core.ActionID{SpellID: 1302205}
		manaMetrics := character.NewManaMetrics(actionID)
		intellectLoss := character.NewTemporaryStatsAura("Mindtap", core.ActionID{SpellID: 1302206},
			stats.Stats{stats.Intellect: -60}, time.Minute*2)
		spell := character.RegisterSpell(core.SpellConfig{
			ActionID: actionID,
			ProcMask: core.ProcMaskEmpty,
			Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagHelpful,
			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 7,
				},
			},
			ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
				intellectLoss.Activate(sim)
				core.StartPeriodicAction(sim, core.PeriodicActionOptions{
					Period:   time.Second,
					NumTicks: 10,
					OnAction: func(sim *core.Simulation) {
						character.AddMana(sim, 125, manaMetrics)
					},
				})
			},
		})
		character.AddMajorCooldown(core.MajorCooldown{
			Type:  core.CooldownTypeMana,
			Spell: spell,
			ShouldActivate: func(sim *core.Simulation, character *core.Character) bool {
				return character.MaxMana()-character.CurrentMana() >= 1250
			},
			ShouldActivateNeedsEvent: true,
		})
	})

	// Infernal Lasso: "Use: Deals 504 Fire damage over 12 sec. Demons and Beasts are Rooted in place
	// for 6 sec. (5 Min Cooldown)" (443265: 84 Fire every 2 sec, no spell power coefficient).
	//
	// Its use is a burst trinket. It puts the other burst trinkets (Blackhand's Breadth, Adaptive
	// Combat Assistant, Chained Essence of Eranikus) on a 12 sec cooldown, the way theirs put the
	// Lasso on theirs (client 1.60.1.71542 ItemEffect 183857: SpellCategoryID 1141 "Item - Burst
	// Trinket", CategoryCoolDownMSec 12000).
	core.NewItemEffect(InfernalLasso, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}
		lasso := character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 443265},
			SpellSchool: core.SpellSchoolFire,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPureDot | core.SpellFlagOffensiveEquipment,
			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 5,
				},
				SharedCD: core.Cooldown{
					Timer:    character.GetOffensiveTrinketCD(),
					Duration: time.Second * 12,
				},
			},
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			Dot: core.DotConfig{
				Aura:          core.Aura{Label: "Infernal Lasso"},
				NumberOfTicks: 6,
				TickLength:    time.Second * 2,
				OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
					dot.Snapshot(target, 84, isRollover)
				},
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
				},
			},
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				result := spell.CalcAndDealOutcome(sim, target, spell.OutcomeMagicHit)
				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
			},
		})
		character.AddMajorCooldown(core.MajorCooldown{
			Type:  core.CooldownTypeDPS,
			Spell: lasso,
		})
	})
}

// The rates of the procs above whose client rows state none, so the server sets them.
//
// Malown's Slam is 2 PPM (user ruling 2026-12-23), as wowsims/forever measured it (EV-0150: 1,175
// procs of 11 wearers, 2.01 [1.88, 2.14]). Our own count of one warrior reads 2.4 to 2.5: 110 of
// its Strength buffs (17499), on 39 of 245 white swings (16%) with a 3.8 sec mace. Both counts show
// the buff against bosses immune to the stun, so the buff doesn't need the stun to land, and ours
// gives it on every proc. It was 0.5, from 18 buffs of 2 players in the 2026-12-12 logs, which we
// read as the buff needing the stun.
const (
	malownsSlamPPM = 2.0
)
