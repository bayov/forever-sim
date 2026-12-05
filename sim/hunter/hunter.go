package hunter

import (
	"time"

	"github.com/wowsims/classic/sim/common/guardians"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// The Forever tree from the client (tools/forever_talents/client/hunter.json, build 1.60.1.70707
// with the launch realms' 2026-10-30 hotfix: Pathfinding in row 3 column 1, Improved Revive Pet in
// row 2 column 3, so they swap places in the talent string). The client also parks Improved Serpent Sting and a second Lightning Reflexes
// far off the canvas, where no one can take them, so they are not in the tree.
var TalentTreeSizes = [3]int{16, 16, 18}

const (
	SpellFlagShot   = core.SpellFlagAgentReserved1
	SpellFlagStrike = core.SpellFlagAgentReserved2
	SpellFlagSting  = core.SpellFlagAgentReserved3
	SpellFlagTrap   = core.SpellFlagAgentReserved4
)

const (
	SpellCode_HunterNone int32 = iota

	// Shots
	SpellCode_HunterAimedShot
	SpellCode_HunterArcaneShot
	SpellCode_HunterMultiShot
	SpellCode_HunterSniperShot
	SpellCode_HunterSummonHawk

	// Strikes
	SpellCode_HunterRaptorStrike
	SpellCode_HunterRaptorStrikeHit
	SpellCode_HunterMongooseBite
	SpellCode_HunterStriderKick
	SpellCode_HunterWingClip
	SpellCode_HunterLacerate
	SpellCode_HunterLaceratingStrikes

	// Stings
	SpellCode_HunterSerpentSting
	SpellCode_HunterScorpidSting

	// Traps
	SpellCode_HunterExplosiveTrap
	SpellCode_HunterFreezingTrap
	SpellCode_HunterImmolationTrap

	// Other
	SpellCode_HunterVolley

	// Pet Spells
	SpellCode_HunterPetClaw
	SpellCode_HunterPetBite
	SpellCode_HunterPetLightningBreath
	SpellCode_HunterPetScreech
	SpellCode_HunterPetScorpidPoison
	SpellCode_HunterPetSavageRend
)

func RegisterHunter() {
	core.RegisterAgentFactory(
		proto.Player_Hunter{},
		proto.Spec_SpecHunter,
		func(character *core.Character, options *proto.Player) core.Agent {
			return NewHunter(character, options)
		},
		func(player *proto.Player, spec interface{}) {
			playerSpec, ok := spec.(*proto.Player_Hunter)
			if !ok {
				panic("Invalid spec value for Hunter!")
			}
			player.Spec = playerSpec
		},
	)
}

type Hunter struct {
	core.Character

	Talents *proto.HunterTalents
	Options *proto.Hunter_Options

	pet   *HunterPet
	hawks []*HawkPet // Summon Hawk's, summon_hawk.go

	// A bow, gun or crossbow in the ranged slot (shootableRangedWeapon). Without one the hunter
	// has no Auto Shot and casts none of its shots.
	canShoot bool

	AmmoDPS                   float64
	AmmoDamageBonus           float64
	NormalizedAmmoDamageBonus float64

	// Miscellaneous set bonuses that require extra logic inside of spells
	AspectOfTheHawkAPMultiplier float64

	curQueueAura       *core.Aura
	curQueuedAutoSpell *core.Spell

	AimedShot         *core.Spell
	ArcaneShot        *core.Spell
	ExplosiveTrap     *core.Spell
	ImmolationTrap    *core.Spell
	FreezingTrap      *core.Spell
	Lacerate          *core.Spell
	LaceratingStrikes *core.Spell
	MultiShot         *core.Spell
	RapidFire         *core.Spell
	RaptorStrike      *core.Spell
	RaptorStrikeHit   *core.Spell
	MongooseBite      *core.Spell
	SerpentSting      *core.Spell
	ScorpidSting      *core.Spell
	HuntersMark       *core.Spell
	SniperShot        *core.Spell
	StriderKick       *core.Spell
	SummonHawk        *core.Spell
	Volley            *core.Spell
	WingClip          *core.Spell

	scorpidStingAuras core.AuraArray

	Shots       []*core.Spell
	Strikes     []*core.Spell
	MeleeSpells []*core.Spell
	LastShot    *core.Spell

	// The aura that allows you to cast Mongoose Bite
	DefensiveState *core.Aura

	AspectOfTheHawkAura  *core.Aura
	AspectOfTheBeastAura *core.Aura
	RapidFireAura        *core.Aura
	BestialWrathPetAura  *core.Aura
}

func (hunter *Hunter) GetCharacter() *core.Character {
	return &hunter.Character
}

func (hunter *Hunter) GetHunter() *Hunter {
	return hunter
}

// Forever's Trueshot Aura is a raid aura the talent teaches (a party aura before client
// 1.60.1.70425), ranged attack power only.
func (hunter *Hunter) AddRaidBuffs(raidBuffs *proto.RaidBuffs) {
	if hunter.Talents.TrueshotAura {
		raidBuffs.TrueshotAura = true
	}
}

func (hunter *Hunter) AddPartyBuffs(_ *proto.PartyBuffs) {
}

// foreverHunterCritPerAgi is the hunter's crit chance in percent a point of Agility at levels 1 to
// 60 in Forever's game files (PlayerExpectedStat CritPerAgility, client 1.60.1.70532 on wago.tools,
// the table wowsims/forever generates its level 60 CritPerAgiMaxLevel from). Level 1's 0.2174 is
// what the beta's level 1 character sheets showed (notes.md, 10 October); the table falls to
// Classic's curve by level 40 and is Classic's 0.0189 (53 Agility a 1%) at 60, as are the other
// classes' level 60 values.
var foreverHunterCritPerAgi = [60]float64{
	0.2174, 0.2083, 0.2, 0.1852, 0.1786, 0.1724, 0.1667, 0.1613, 0.1515, 0.1471,
	0.1351, 0.119, 0.1087, 0.1, 0.0909, 0.0862, 0.0806, 0.0746, 0.0704, 0.0658,
	0.0633, 0.0595, 0.0568, 0.0538, 0.0515, 0.0495, 0.0472, 0.0455, 0.0435, 0.0417,
	0.0407, 0.0391, 0.0376, 0.0365, 0.0352, 0.0342, 0.0331, 0.0321, 0.0311, 0.0303,
	0.0296, 0.0287, 0.0279, 0.0272, 0.0265, 0.0259, 0.0253, 0.0245, 0.0239, 0.0234,
	0.0229, 0.0224, 0.0219, 0.0214, 0.0209, 0.0206, 0.0201, 0.0197, 0.0192, 0.0189,
}

// ForeverCritPerAgiScale is Forever's hunter crit per Agility over Classic's at this level: 1.22 at
// level 1, 1.18 at 10, 1.05 at 20, 1.015 at 30, within half a percent of 1 from 40 and 1 at 60
// (report row hunter_crit_per_agi, user ruling 2026-10-25; until then the level 1 ratio, 1.22, was
// carried to every level).
func ForeverCritPerAgiScale(level int32) float64 {
	if level < 1 || level >= core.CharacterMaxLevel {
		return 1
	}
	return foreverHunterCritPerAgi[level-1] / core.CritPerAgi(proto.Class_ClassHunter, level)
}

func (hunter *Hunter) Initialize() {
	if hunter.Env.IsForever() {
		// The stat dependencies add up, so this tops Classic's crit per Agility (NewHunter) up to
		// Forever's. At 60 the two are the same.
		if scale := core.Assume("hunter_crit_per_agi", ForeverCritPerAgiScale(hunter.Level)); scale != 1 { // DPS Report assumption knob
			hunter.AddStatDependency(stats.Agility, stats.MeleeCrit, (scale-1)*core.CritPerAgi(hunter.Class, hunter.Level)*core.CritRatingPerCritChance)
		}
		// Forever's Auto Shot keeps firing while the hunter casts Aimed Shot, Multi-Shot or Sniper Shot
		// (the forever-hunter wiki's beta testing, "Auto Shot can fire while the Hunter is casting
		// another spell with a cast time"). So it takes no aiming time of its own that a cast could
		// clip: it goes off every weapon swing, whatever the hunter is doing.
		ranged := hunter.AutoAttacks.RangedConfig()
		ranged.Flags &^= core.SpellFlagCastTimeNoGCD
		ranged.Flags |= core.SpellFlagCastWhileCasting
		ranged.Cast = core.CastConfig{}
		ranged.ExtraCastCondition = nil
	}

	hunter.OnSpellRegistered(func(spell *core.Spell) {
		if spell.Flags.Matches(SpellFlagShot) {
			hunter.Shots = append(hunter.Shots, spell)
		}
	})
	hunter.OnSpellRegistered(func(spell *core.Spell) {
		if spell.Flags.Matches(SpellFlagStrike) {
			hunter.Strikes = append(hunter.Strikes, spell)
		}
	})
	hunter.OnSpellRegistered(func(spell *core.Spell) {
		if spell.ProcMask.Matches(core.ProcMaskMeleeMHSpecial | core.ProcMaskMeleeOHSpecial) {
			hunter.MeleeSpells = append(hunter.MeleeSpells, spell)
		}
	})

	hunter.registerAspectOfTheHawkSpell()
	hunter.registerAspectOfTheBeastSpell()

	// Forever pairs Aimed Shot's cooldown with Multi-Shot ("Aimed Shot shares its cooldown with
	// Multi-Shot", client category 2 on both), and Summon Hawk's with Arcane Shot (category 1173).
	// Strider Kick joins Aimed Shot and Multi-Shot (Blizzard 2026-12-04 class tuning, t/2438971, live
	// Dec 4), each keeping its own duration on the one timer.
	multiShotTimer := hunter.NewTimer()
	arcaneShotTimer := hunter.NewTimer()

	hunter.registerSerpentStingSpell()

	hunter.registerArcaneShotSpell(arcaneShotTimer)
	hunter.registerSummonHawkSpell(arcaneShotTimer)
	hunter.registerAimedShotSpell(multiShotTimer)
	hunter.registerMultiShotSpell(multiShotTimer)
	hunter.registerSniperShotSpell()
	hunter.registerHuntersMarkSpell()
	hunter.registerScorpidStingSpell()

	hunter.registerRaptorStrikeSpell()
	hunter.registerMongooseBiteSpell()
	hunter.registerWingClipSpell()
	hunter.registerStriderKickSpell(multiShotTimer)
	hunter.registerLacerateSpell()
	hunter.registerVolleySpell()

	// Every trap shares one 30 sec cooldown under Forever: client 1.60.1.70753 moves Freezing and
	// Frost Trap from their own category (2183) into the Fire traps' 411, renamed "Hunter Traps"
	// (Blizzard's 11-02 notes). Before, Fire and Frost traps had a cooldown each.
	traps := hunter.NewTimer()

	hunter.registerExplosiveTrapSpell(traps)
	hunter.registerImmolationTrapSpell(traps)
	hunter.registerFreezingTrapSpell(traps)

	hunter.registerRapidFire()
}

func (hunter *Hunter) Reset(sim *core.Simulation) {
}

func NewHunter(character *core.Character, options *proto.Player) *Hunter {
	hunterOptions := options.GetHunter()

	hunter := &Hunter{
		Character: *character,
		Talents:   &proto.HunterTalents{},
		Options:   hunterOptions.Options,
	}
	hunter.FillTalents(hunter.Talents.ProtoReflect(), options.TalentsString, TalentTreeSizes)
	hunter.EnableManaBar()

	hunter.PseudoStats.CanParry = true

	// A thrown weapon (or an empty slot) shoots nothing: the slot's stats count, the weapon doesn't.
	rangedWeapon := core.Weapon{}
	hunter.canShoot = shootableRangedWeapon(hunter.GetRangedWeapon())
	if hunter.canShoot {
		rangedWeapon = hunter.WeaponFromRanged()
		// Ammo
		switch hunter.Options.Ammo {
		case proto.Hunter_Options_RazorArrow:
			hunter.AmmoDPS = 7.5
		case proto.Hunter_Options_SolidShot:
			hunter.AmmoDPS = 7.5
		case proto.Hunter_Options_JaggedArrow:
			hunter.AmmoDPS = 13
		case proto.Hunter_Options_AccurateSlugs:
			hunter.AmmoDPS = 13
		case proto.Hunter_Options_MithrilGyroShot:
			hunter.AmmoDPS = 15
		case proto.Hunter_Options_IceThreadedArrow:
			hunter.AmmoDPS = 16.5
		case proto.Hunter_Options_IceThreadedBullet:
			hunter.AmmoDPS = 16.5
		case proto.Hunter_Options_ThoriumHeadedArrow:
			hunter.AmmoDPS = 17.5
		case proto.Hunter_Options_ThoriumShells:
			hunter.AmmoDPS = 17.5
		case proto.Hunter_Options_RockshardPellets:
			hunter.AmmoDPS = 18
		case proto.Hunter_Options_Doomshot:
			hunter.AmmoDPS = 20
		case proto.Hunter_Options_MiniatureCannonBalls:
			hunter.AmmoDPS = 20.5
		case proto.Hunter_Options_SwiftfeatherArrow, proto.Hunter_Options_SwiftstrikeShot:
			// Forever's Engineering 300 ammo, items 274387 and 274388 (client 1.60.1.70532: item level
			// 65, epic; ItemDamageAmmo 24.62, which the tooltip and wowsims/forever's generated table
			// round down to 24.5).
			hunter.AmmoDPS = 24.5
		}
		hunter.AmmoDamageBonus = hunter.AmmoDPS * rangedWeapon.SwingSpeed
		hunter.NormalizedAmmoDamageBonus = hunter.AmmoDPS * 2.8

		// Quiver
		switch hunter.Options.QuiverBonus {
		case proto.Hunter_Options_Speed10:
			hunter.PseudoStats.RangedSpeedMultiplier *= 1.1
		case proto.Hunter_Options_Speed11:
			hunter.PseudoStats.RangedSpeedMultiplier *= 1.11
		case proto.Hunter_Options_Speed12:
			hunter.PseudoStats.RangedSpeedMultiplier *= 1.12
		case proto.Hunter_Options_Speed13:
			hunter.PseudoStats.RangedSpeedMultiplier *= 1.13
		case proto.Hunter_Options_Speed14:
			hunter.PseudoStats.RangedSpeedMultiplier *= 1.14
		case proto.Hunter_Options_Speed15:
			hunter.PseudoStats.RangedSpeedMultiplier *= 1.15
		}
	}

	hunter.EnableAutoAttacks(hunter, core.AutoAttackOptions{
		MainHand:        hunter.WeaponFromMainHand(),
		OffHand:         hunter.WeaponFromOffHand(),
		Ranged:          rangedWeapon,
		ReplaceMHSwing:  hunter.TryRaptorStrike,
		AutoSwingRanged: true,
		AutoSwingMelee:  true,
	})

	hunter.AutoAttacks.RangedConfig().Flags |= core.SpellFlagCastTimeNoGCD
	hunter.AutoAttacks.RangedConfig().Cast = core.CastConfig{
		DefaultCast: core.Cast{
			CastTime: time.Millisecond * 500,
		},
		ModifyCast: func(_ *core.Simulation, spell *core.Spell, cast *core.Cast) {
			cast.CastTime = spell.CastTime()
		},
		IgnoreHaste: true, // Hunter GCD is locked at 1.5s
		CastTime: func(spell *core.Spell) time.Duration {
			return time.Duration(float64(spell.DefaultCast.CastTime) / hunter.RangedSwingSpeed())
		},
	}
	hunter.AutoAttacks.RangedConfig().ExtraCastCondition = func(sim *core.Simulation, target *core.Unit) bool {
		return !hunter.IsCasting(sim)
	}
	hunter.AutoAttacks.RangedConfig().CritDamageBonus = hunter.mortalShots()
	hunter.AutoAttacks.RangedConfig().BonusCoefficient = 1
	hunter.AutoAttacks.RangedConfig().ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		baseDamage := hunter.RangedWeaponDamage(sim, spell.RangedAttackPower(target, false)) +
			hunter.AmmoDamageBonus
		result := spell.CalcDamage(sim, target, baseDamage, spell.OutcomeRangedHitAndCrit)

		spell.WaitTravelTime(sim, func(sim *core.Simulation) {
			spell.DealDamage(sim, result)
		})
	}

	hunter.pet = hunter.NewHunterPet()
	hunter.hawks = hunter.newHawks()

	hunter.AddStatDependency(stats.Strength, stats.AttackPower, core.APPerStrength[character.Class])
	hunter.AddStatDependency(stats.Agility, stats.AttackPower, 1)
	hunter.AddStatDependency(stats.Agility, stats.RangedAttackPower, 2)
	hunter.AddStatDependency(stats.Agility, stats.MeleeCrit, core.CritPerAgi(character.Class, character.Level)*core.CritRatingPerCritChance)
	hunter.AddStatDependency(stats.Intellect, stats.SpellCrit, core.CritPerInt(character.Class, character.Level)*core.SpellCritRatingPerCritChance)
	hunter.AddStatDependency(stats.BonusArmor, stats.Armor, 1)

	guardians.ConstructGuardians(&hunter.Character)

	return hunter
}

func (hunter *Hunter) OnGCDReady(_ *core.Simulation) {
}

// Auto Shot (75) and the hunter's shots need a bow, gun or crossbow equipped: their
// SpellEquippedItems subclass mask is 262156 (bows 4, guns 8, crossbows 262144; build 71037), and
// leaves out thrown (65536). The game casts none of them with a thrown weapon or an empty slot.
func shootableRangedWeapon(item *core.Item) bool {
	if item == nil {
		return false
	}
	switch item.RangedWeaponType {
	case proto.RangedWeaponType_RangedWeaponTypeBow, proto.RangedWeaponType_RangedWeaponTypeGun, proto.RangedWeaponType_RangedWeaponTypeCrossbow:
		return true
	}
	return false
}

// The hunter's ranged spells need the target out of melee range, its melee spells need it in.
// Forever's deadzone ends at core.ForeverMinRangedAttackDistance (see minRangedAttackDistance).
// The shots also need a bow, gun or crossbow (shootableRangedWeapon).
func (hunter *Hunter) inRangedRange() bool {
	if !hunter.canShoot {
		return false
	}
	if hunter.Env.IsForever() {
		return hunter.DistanceFromTarget >= core.ForeverMinRangedAttackDistance
	}
	return hunter.DistanceFromTarget >= core.MinRangedAttackDistance
}

func (hunter *Hunter) inMeleeRange() bool {
	return hunter.DistanceFromTarget <= core.MaxMeleeAttackDistance
}

// Agent is a generic way to access underlying hunter on any of the agents.
type HunterAgent interface {
	GetHunter() *Hunter
}
