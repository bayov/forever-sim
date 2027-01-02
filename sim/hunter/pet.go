package hunter

import (
	"fmt"
	"math"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

type HunterPet struct {
	core.Pet

	config PetConfig

	hunterOwner *Hunter

	specialAbility *core.Spell
	focusDump      *core.Spell

	// Under Forever: what the pet casts in melee range, longest cooldown first, and what it casts
	// to close in (pet_forever.go). Autocast picks among the actions evenly, in 0.8 sec steps.
	foreverActions []foreverPetAction
	autocastReady  []*core.Spell
	nextAutocast   time.Duration
	closers        []*core.Spell
	charge         *core.Spell
	closerCD       *core.Timer

	uptimePercent    float64
	hasOwnerCooldown bool

	// Under Forever, the attack power inherited at the summon, kept while the pet is out.
	summonAttackPower float64
	// What the pet takes from the hunter's stats (makeStatInheritance).
	inherit core.PetStatInheritance
}

func (hunter *Hunter) NewHunterPet() *HunterPet {
	if hunter.Options.PetType == proto.Hunter_Options_PetNone {
		return nil
	}
	if hunter.Options.PetUptime <= 0 {
		return nil
	}
	petConfig := PetConfigs[hunter.Options.PetType]

	hunterPetBaseStats := stats.Stats{}

	baseMinDamage := 0.0
	baseMaxDamage := 0.0
	attackSpeed := 2.0

	switch hunter.Options.PetAttackSpeed {
	case proto.Hunter_Options_One:
		attackSpeed = 1.0
	case proto.Hunter_Options_OneTwo:
		attackSpeed = 1.2
	case proto.Hunter_Options_OneThree:
		attackSpeed = 1.3
	case proto.Hunter_Options_OneFour:
		attackSpeed = 1.4
	case proto.Hunter_Options_OneFive:
		attackSpeed = 1.5
	case proto.Hunter_Options_OneSix:
		attackSpeed = 1.6
	case proto.Hunter_Options_OneSeven:
		attackSpeed = 1.7
	case proto.Hunter_Options_Two:
		attackSpeed = 2
	case proto.Hunter_Options_TwoFour:
		attackSpeed = 2.4
	case proto.Hunter_Options_TwoFive:
		attackSpeed = 2.5
	case proto.Hunter_Options_TwoSeven:
		attackSpeed = 2.7
	}

	// Classic's pet weapon and stats. Forever's weapon and attack power are set in applyForeverRules.
	baseMinDamage = 18.17 * attackSpeed
	baseMaxDamage = 27.66 * attackSpeed

	hunterPetBaseStats = stats.Stats{
		stats.Strength:  136,
		stats.Agility:   100,
		stats.Stamina:   274,
		stats.Intellect: 50,
		stats.Spirit:    80,

		stats.AttackPower: -20,
	}

	hp := &HunterPet{
		config:      petConfig,
		hunterOwner: hunter,

		hasOwnerCooldown: petConfig.SpecialAbility == FuriousHowl,
	}
	inherit := hunter.makeStatInheritance()
	hp.inherit = inherit
	hp.Pet = core.NewPet(petConfig.Name, &hunter.Character, hunterPetBaseStats, func(ownerStats stats.Stats) stats.Stats {
		return hp.keepSummonStats(inherit(ownerStats))
	}, true, false)

	hp.Pet.MobType = petConfig.MobType
	// Blizzard's hunter deep dive: under Forever pets no longer take player buffs that raise their
	// stats. Set here, the buffs go on before Initialize.
	hp.IgnoresPlayerBuffs = true

	hp.EnableAutoAttacks(hp, core.AutoAttackOptions{
		MainHand: core.Weapon{
			BaseDamageMin: baseMinDamage,
			BaseDamageMax: baseMaxDamage,
			SwingSpeed:    attackSpeed,
		},
		AutoSwingMelee: true,
	})

	// Happiness
	hp.PseudoStats.DamageDealtMultiplier *= 1.25

	// Family scalars
	hp.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical] *= hp.config.Damage
	hp.PseudoStats.ArmorMultiplier *= hp.config.Armor
	hp.MultiplyStat(stats.Health, hp.config.Health)

	hunter.AddPet(hp)

	return hp
}

func (hp *HunterPet) GetPet() *core.Pet {
	return &hp.Pet
}

func (hp *HunterPet) Initialize() {
	// Here rather than at construction, which doesn't know the ruleset yet.
	core.ApplyPetConsumeEffects(&hp.Character, hp.hunterOwner.Consumes)

	if hp.Env.IsForever() {
		hp.initForeverAbilities()
	} else {
		hp.specialAbility = hp.NewPetAbility(hp.config.SpecialAbility, true)
		hp.focusDump = hp.NewPetAbility(hp.config.FocusDump, false)
	}

	// Bestial Discipline: 10% focus regen a rank.
	hp.EnableFocusBar(1+0.1*float64(hp.hunterOwner.Talents.BestialDiscipline), func(sim *core.Simulation) {
		if hp.GCD.IsReady(sim) {
			hp.OnGCDReady(sim)
		}
	})

	if hp.Env.IsForever() {
		hp.applyForeverRules()
	} else {
		// Classic's pet: warrior attack power and crit scaling.
		hp.AddStatDependency(stats.Strength, stats.AttackPower, 2)
		hp.AddStatDependency(stats.Agility, stats.MeleeCrit, core.CritPerAgiAtLevel[proto.Class_ClassWarrior]*core.CritRatingPerCritChance)
		hp.AddStatDependency(stats.Intellect, stats.SpellCrit, core.CritPerIntAtLevel[proto.Class_ClassWarrior]*core.SpellCritRatingPerCritChance)
	}
}

// ForeverPetHitScalesWithSpeed: under Forever a pet's white hit scales with its attack speed, as in
// Classic (report assumption hunter_pet_speed, user ruling 2026-10-15). False gives the beta's
// behaviour, where every pet hits like a 2.0 sec pet.
const ForeverPetHitScalesWithSpeed = true

// ForeverPetAutoAttackMultiplier: Hunter Pet Scaling's -17% to the pet's auto attack damage since server
// hotfix push 114915 (2026-12-09, -20% since the hotfixes of 2026-12-08; applyForeverRules).
const ForeverPetAutoAttackMultiplier = 0.83

// The creature auto attack dps for level 60 in ExpectedStat (ExpansionID -2), as Blizzard's hotfix of
// 2026-12-01 (server push 114504) set it: 72.5435, 1.2 of the client's 60.4529 (wowsims/forever
// 4f9dcac2b1 takes the same row). A pet's weapon and its own attack power both come from it.
const creatureAutoAttackDps60 = 72.5435

// A Forever pet's own attack power is 30% of the creature dps for its level as attack power (14 a
// point of dps), 304.7 at 60, with nothing from Strength: beta pet sheets read 36, 61 and 103 at
// levels 11, 17 and 30, each the creature dps x 4.2, beside the hunter's 10% (wowsims/forever
// 643d636345). Forever's Warcraft Logs show the push 114504 step (user ruling 2026-12-23): level 60
// pets' logged attack power rose about 362 to 430 on Dec 2, +55 after the hunter's share against
// the +51 that 0.3 x 14 x (72.5435 - 60.4529) predicts, with Claw and Bite unchanged. Before, the
// sim took the client's 60.4529, 253.9 at 60.
//
// Its swing before attack power, at 2.0 sec, is the rest of the creature dps: (dps - own attack
// power / 14) x 2, 20% either side, 101.56 on average at 60 (81 to 122). The creature dps is the
// whole of a creature's damage, its own attack power included, so counting it all as the weapon and
// adding the attack power on top counted the pet's own attack power twice. wowsims/forever's fit to
// 152 logged swings of a level 30 Cat (71d4f46012: 42-55 and 46-59 before armor at 119 and 146 attack
// power, 1.2 sec, Unleashed Fury 5/5, the pet taken as Happy) puts every swing in this range, where
// the whole creature dps as the weapon put 131 of them above it, about 32% high. The pet sheets'
// damage range shows the whole creature dps, so they fit both. User ruling 2026-11-01.
//
// The hotfix's x1.2 is what Forever's Warcraft Logs of 2026-12-21 found in the swing (user ruling
// 2026-12-21, after push 114915): 1,488 non-crit white hits, before armor, of 12 level 60 Cats in 24
// Hyjal Summit kills, outside Bestial Wrath, Intimidation, Furious Howl and Hyjal's Guidance buffs,
// read 1.12 of the sim's hit on 60.4529 with Happy, the Cat's 1.10, the 0.83, Unleashed Fury and
// Focused Fire all applied (11 pets 1.10 to 1.16, 95% 1.11 to 1.14). The hits' spread, at 20% either
// side, put the whole gap in the swing (1.20, sd 0.08 across pets, which the sim took as a fitted
// x1.20 until 2026-12-23) and none in the attack power (1.01). The pets are taken as Happy: logs
// can't show it, and one pet's 0.94 reads as a Content one.
const (
	foreverPetAttackPower  = 0.3 * 14 * creatureAutoAttackDps60
	foreverPetSwingAverage = (creatureAutoAttackDps60 - foreverPetAttackPower/14) * 2
)

// Under Forever every pet swings every 2.0 sec, and the beast's Faster Attack or Slower Attack
// passive speeds that up by its row's percent (client 1.60.1.70532, skill line 270 "Pet - Generic"):
// Faster Attack VII to I (1263110, 1263109, 1263107, 1263104, 1263102, 1263100, 1263099) are 100,
// 67, 54, 43, 33, 25 and 17%, Slower Attack II and III (1263113, 1263114) -20 and -26%. Classic's
// 2.4 sec option takes Slower Attack I's row (1263111, -17%), which is on no skill line.
var foreverPetAttackSpeedPercent = map[proto.Hunter_Options_PetAttackSpeed]float64{
	proto.Hunter_Options_One:      100,
	proto.Hunter_Options_OneTwo:   67,
	proto.Hunter_Options_OneThree: 54,
	proto.Hunter_Options_OneFour:  43,
	proto.Hunter_Options_OneFive:  33,
	proto.Hunter_Options_OneSix:   25,
	proto.Hunter_Options_OneSeven: 17,
	proto.Hunter_Options_Two:      0,
	proto.Hunter_Options_TwoFour:  -17,
	proto.Hunter_Options_TwoFive:  -20,
	proto.Hunter_Options_TwoSeven: -26,
}

// Beast Training's Cobra Reflexes (25076, which 25077 on skill line 261 teaches): 30% attack speed.
// The tooltip's "but reduces damage" states no number. Report assumption hunter_pet_speed's reading
// (user ruling 2026-10-23, back since 2026-12-22) has its hits shrink with the speed, as a faster
// beast's do. From 2026-12-21 to 2026-12-22 the sim cut nothing, from four Cats of Forever's Warcraft
// Logs that swing every 0.77 sec and hit like 1.0 sec Cats; a re-check found them plain 1.0 sec Cats
// sped up by their owners' Quick Strikes (0.75 to 0.78 sec with it up, 0.97 to 1.0 without), so the
// logs show no Cobra Reflexes pet and can't tell its cut (user ruling 2026-12-22).
const foreverCobraReflexesSpeedPercent = 30.0

// The pet's swing under Forever: 2.0 sec sped up by the beast's passive and Cobra Reflexes.
func (hp *HunterPet) foreverSwingSpeed() float64 {
	swing := 2 / (1 + foreverPetAttackSpeedPercent[hp.hunterOwner.Options.PetAttackSpeed]/100)
	if hp.hunterOwner.Options.CobraReflexes {
		swing /= 1 + foreverCobraReflexesSpeedPercent/100
	}
	return swing
}

// What Forever changed about pets.
func (hp *HunterPet) applyForeverRules() {
	hp.AutoAttacks.MH().SwingSpeed = hp.foreverSwingSpeed()

	// EV-0134: since Blizzard's hotfix of about 02:10 UTC on 2026-11-24 the white swing takes the crit
	// the pet inherits from the hunter, as its abilities do (wowsims/forever a67b8e36d9: at Ferocity
	// 5/5 white swings crit 28.7% of 53,245 landed, the 12.8% before plus the owners' 16.1%). From
	// 2026-11-17 to this hotfix the sim took the inherited crit back off each white swing, from the
	// logs before it (0.6% of 154,361 at Ferocity 0).

	// Since about Dec 2 the swing also has 5% crit of its own, which the abilities don't, and the
	// abilities take no level cut off their crit, where the swing takes it all (user ruling
	// 2027-01-02, core.PetSwingBaseCritRating). Forever's Warcraft Logs, 53 level 60 hunters: 25,860
	// Claws, Bites and other specials at level 63 crit the owner's sheet crit plus Ferocity, -0.5
	// points off it [-1.2, +0.3], where the owners' own Auto Shots lost 3.9. wowsims/forever takes the
	// whole cut off both.
	hp.AutoAttacks.MHConfig().BonusCritRating += core.PetSwingBaseCritRating
	hp.AbilitiesSkipLevelCritCut = true

	// The pet swings at its owner's melee and attack speed on top of its own: in wowsims/forever's
	// Nov 8 combat log (d729b13992) a pet swings every 1.965 sec over its owner's 2% Wind Blessed,
	// 1.40 sec with the owner's Rapid Fire up (+40% melee haste) and 1.08 sec with its own Frenzy as
	// well, the two multiplied. The owner's ranged haste (Quick Shots) leaves it at 1.965 sec. The
	// speed shortens the swing without shrinking the hit, which is set from the swing above. User
	// ruling 2026-11-12.
	hp.FollowsOwnerMeleeSpeed = true

	// Blizzard's hotfixes of 2026-12-08: "Pet auto attack damage reduced by 20%. This is a fix to a bug
	// that caused pets to unintentionally receive an increase". Server hotfix push 114672 (build 71346,
	// wago.tools) gives Hunter Pet Scaling (415429) a new aura 344 effect (SpellEffect 1377932) of -20,
	// mod auto attack damage percent: the white swing only, not the pet's abilities. Push 114915
	// (2026-12-09 22:09 UTC, no Blizzard note) sends the same row at -17. The hawk scales
	// from its own row (summon_hawk.go) and its swing is fitted to logs, so it keeps its damage.
	hp.AutoAttacks.MHConfig().DamageMultiplier *= ForeverPetAutoAttackMultiplier

	// Every pet swings every 2.0 sec, and a passive the beast brings (Faster Attack I to VII, Slower
	// Attack II and III) moves that to the beast's Classic speed. On the beta its hits stay the size
	// of a 2.0 sec pet's, so a fast pet deals more damage (beta players, gathered on ForeverChanges'
	// hunter pets page and the forever-hunter wiki).
	//
	// Report assumption hunter_pet_speed, user ruling 2026-10-15: the beta's behaviour is treated as
	// a bug, so the hit scales with the swing as in Classic (a 1.0 sec pet's hit is half a 2.0 sec
	// pet's), and every pet's white damage a second is the same.
	scales := ForeverPetHitScalesWithSpeed
	hitSeconds := hp.AutoAttacks.MH().SwingSpeed
	if !scales {
		hitSeconds = 2
	}
	if v, ok := core.AssumeOk("hunter_cobra_damage"); ok && hp.hunterOwner.Options.CobraReflexes {
		// DPS Report assumption knob: a Cobra Reflexes hit is v of the hit the pet has without it
		// (wowsims/forever's 0.85, TBC's cut), not a hit that shrinks with the faster swing. The faster
		// SwingSpeed shrinks both the base above and the attack power's share (attack power / 14 x
		// SwingSpeed), so the whole hit is scaled back up by the speed gain first.
		if scales {
			v *= 1 + foreverCobraReflexesSpeedPercent/100
		}
		hp.AutoAttacks.MHConfig().DamageMultiplier *= v
	}
	mh := hp.AutoAttacks.MH()
	mh.BaseDamageMin = foreverPetSwingAverage * (1 - 0.2) * hitSeconds / 2
	mh.BaseDamageMax = foreverPetSwingAverage * (1 + 0.2) * hitSeconds / 2

	// The pet's attack power is its own fixed share and the hunter's 10% (makeStatInheritance), with
	// none from Strength; Classic's 2 a point less 20 is not added (Initialize). Its crit is the
	// hunter's (and the swing's own 5%, above), with none from Agility: wowsims/forever's Ragefire Chasm logs of a level 30 pet
	// (e56aaeb1a9) read the owner's sheet crit plus the pet's skill over the mobs' defense and nothing
	// of the pet's own (a staff at 1 skill and a bow at 150: pet 3.5% in 964 swings, a knife and a bow
	// at 150 with 5.96% on the sheet: 9.6% in 2,516).
	hp.AddStat(stats.AttackPower, 20+foreverPetAttackPower)

	// No Pet Aggression. Its ranks (6311, 6314 to 6317, 8 physical damage a hit at rank 5) are on
	// skill line 270, but no trainer teaches them: their teaching spells (6312, 6318 to 6321) are on
	// no skill line, and Beast Training's line (261) has no Pet Aggression, in 70707 as in Era, where
	// it was never trainable (wowsims/forever 8aa26ccb4d dropped it too; user ruling 2026-11-01).

	// The pet starts at the hunter's distance and runs in at the pull (wowsims/forever pets.go,
	// StartsAtOwnerDistance), not swinging or casting till it is in melee range.
	hp.StartDistanceFromTarget = hp.hunterOwner.StartDistanceFromTarget

	// Focus comes back 10 a second, continuously (client PowerType Focus RegenCombat 10, and beta
	// logs where busy pets spend 9.5+ a second). Classic's is 26.25 every 5.25 sec.
	hp.SetFocusRegen(2.5, time.Millisecond*250)

	// It comes back faster by each of the hunter's ranged haste auras while they last, times
	// Bestial Discipline: Quick Shots x1.3, Rapid Fire x1.4, Berserking x1.1, multiplied. The
	// quiver's haste does not count, nor the pet's own Frenzy or Bestial Wrath (EV-0072: 490 level
	// 60 pets in 411 Warcraft Logs reports of 2026-11-11 to 11-26, focus regained between two casts
	// over 10/s x Bestial Discipline, median 1.290 under Quick Shots in 58,017 pairs, 1.391 under
	// Rapid Fire in 15,448, 1.797 under both, 1.088 under Berserking, 0.991 under none). Here that
	// is every aura that hastes the hunter's ranged attacks, so the gear's haste is out with the
	// quiver's.
	owner := hp.hunterOwner
	hp.SetFocusRegenHaste(owner.RangedSpeedFromAuras)
}

func (hp *HunterPet) Reset(_ *core.Simulation) {
	hp.uptimePercent = min(1, max(0, hp.hunterOwner.Options.PetUptime))
	hp.nextAutocast = 0
}

func (hp *HunterPet) ExecuteCustomRotation(sim *core.Simulation) {
	percentRemaining := sim.GetRemainingDurationPercent()
	if percentRemaining < 1.0-hp.uptimePercent { // once fight is % completed, disable pet.
		hp.Disable(sim)
		return
	}

	if sim.IsForever() {
		hp.foreverRotation(sim)
		return
	}

	if hp.hasOwnerCooldown && hp.CurrentFocus() < 50 {
		// When a major ability (Furious Howl or Savage Rend) is ready, pool enough
		// energy to use on-demand.
		return
	}

	if hp.DistanceFromTarget > core.MaxMeleeAttackDistance {
		hp.runIn(sim)
		return
	}

	target := hp.CurrentTarget

	// using Cast() directly is very expensive, since cast failures are logged, involving string operations
	tryCast := func(spell *core.Spell) bool {
		if !spell.CanCast(sim, target) {
			return false
		}
		if !spell.Cast(sim, target) {
			panic(fmt.Sprintf("Cast failed after CanCast() for spell %d", spell.SpellID))
		}
		return true
	}

	if hp.focusDump == nil {
		if !tryCast(hp.specialAbility) && hp.GCD.IsReady(sim) {
			hp.WaitUntil(sim, sim.CurrentTime+time.Millisecond*500)
		}
		return
	}
	if hp.specialAbility == nil {
		if !tryCast(hp.focusDump) && hp.GCD.IsReady(sim) {
			hp.WaitUntil(sim, sim.CurrentTime+time.Millisecond*500)
		}
		return
	}

	if hp.config.CustomRotation != nil {
		hp.config.CustomRotation(sim, hp, tryCast)
	} else {
		if hp.specialAbility.IsReady(sim) {
			if !tryCast(hp.specialAbility) && hp.GCD.IsReady(sim) {
				hp.WaitUntil(sim, sim.CurrentTime+time.Millisecond*500)
			}
		} else if hp.focusDump.IsReady(sim) {
			if !tryCast(hp.focusDump) && hp.GCD.IsReady(sim) {
				hp.WaitUntil(sim, sim.CurrentTime+time.Millisecond*500)
			}
		}
	}
}

// Runs the pet into melee range.
func (hp *HunterPet) runIn(sim *core.Simulation) {
	if hp.IsMoving() {
		return
	}
	hp.moveToward(sim, core.MaxMeleeAttackDistance)
}

// Moves the pet to within distance yd of the target in whole yards, the steps MoveTo takes, and has
// it act again when it gets there, or when its global cooldown ends if that is later.
func (hp *HunterPet) moveToward(sim *core.Simulation, distance float64) {
	yards := math.Ceil(hp.DistanceFromTarget - distance)
	hp.MoveTo(hp.DistanceFromTarget-yards, sim)
	arrival := sim.CurrentTime + time.Duration(yards)*time.Millisecond*time.Duration(1000/hp.MovementHandler.MoveSpeed)
	hp.WaitUntil(sim, max(arrival, hp.GCD.ReadyAt()))
}

// Forever's pets scale with the hunter's gear (Blizzard's hunter deep dive). The numbers are beta
// testing on the forever-hunter wiki: 10% of the hunter's highest attack power and all of the
// hunter's crit chance (and 2 health a Stamina point and 30% of armor, which change no damage). The
// hunter's ranged attack power is the highest at the pull in every build here (Survival's 1619
// against 1537 melee), so the pet takes 10% of that, kept from the summon (keepSummonStats).
// The crit is the higher of the hunter's melee and ranged crit (wowsims/forever 684209eb0a, after
// e56aaeb1a9's Ragefire Chasm logs). Here both are the hunter's MeleeCrit: the only ranged-only crit
// is a per-spell bonus, and the only one a hunter can have is Elemental Sharpening Stone's -2%, which
// leaves melee the higher. Their 0.04% off a point of weapon skill below the level's maximum is
// always 0 here, where every weapon skill is at the maximum.
// The pet takes the hunter's ranged hit as melee hit and 17/8 of it as spell hit, so Lightning Breath
// doesn't roll from 0% hit (forever-bugs #394, wowsims/forever 9ce48b6aba). The hunter's ranged hit
// is its MeleeHit plus its ranged-only hit (BonusRangedHitRating: Biznick's Accurascope and Trueaim
// Gauntlets 3%, Marksman Bands, Stoneshatter, Sash of the Grand Hunt and Infernal Trickster
// Leggings 1% each), as wowsims/forever's inheritedHit has it (user ruling 2026-12-28, Forever's
// Warcraft Logs: with each hunter's full hit rebuilt, pets' base miss fits 8.1% [7.95, 8.2] with
// the ranged-only hit counted and worse without it, and a hunter at 8.6% hit, 4 of it ranged-only,
// had 0 of 3,074 pet swings miss, where 3.4% would without it). Before, it didn't reach the pet.
// Classic pets inherit nothing.
func (hunter *Hunter) makeStatInheritance() core.PetStatInheritance {
	return func(ownerStats stats.Stats) stats.Stats {
		if !hunter.Env.IsForever() {
			return stats.Stats{}
		}
		hit := ownerStats[stats.MeleeHit] + hunter.BonusRangedHitRating()
		hitPercent := hit / core.MeleeHitRatingPerHitChance
		return stats.Stats{
			stats.AttackPower: 0.1 * ownerStats[stats.RangedAttackPower],
			stats.MeleeCrit:   ownerStats[stats.MeleeCrit],
			stats.MeleeHit:    hit,
			stats.SpellHit:    hitPercent * 17 / 8 * core.SpellHitRatingPerHitChance,
			// The 15 October dev notes: "Pets now correctly benefit from Expertise." No hunter gear
			// or talent gives any, so this is worth nothing today.
			stats.Expertise: ownerStats[stats.Expertise],
		}
	}
}

// Under Forever the attack power the pet inherits at the summon stays until it is dismissed; the rest
// follows the owner. In wowsims/forever's combat logs of 7 and 8 November (EV-0072, 8223020463; pets
// at levels 5 to 48) the pet's attack power holds through 20 Aspect of the Hawk toggles and a gear
// swap in one summon, so the owner's procs and buffs in the fight don't reach it either. The same logs
// hold the pet's health through the owner's Stamina changes while its armor follows each gear swap;
// the pet inherits neither here (makeStatInheritance).
// The summon is Enable, which snapshots the owner before it marks the pet enabled. The pet is enabled
// at the reset, as theirs is: the owner's permanent buffs (raid buffs, consumables, Trueshot Aura) are
// up, and what the APL casts before the pull is not, except Aspect of the Hawk (summonedWithHawk).
// A pet the sim dismisses and summons again takes a new snapshot.
func (hp *HunterPet) keepSummonStats(inherited stats.Stats) stats.Stats {
	if !hp.IsEnabled() {
		hp.summonAttackPower = inherited[stats.AttackPower]
	}
	inherited[stats.AttackPower] = hp.summonAttackPower
	return inherited
}

// The hunter summons the pet with their usual aspect up, since that's the one a player keeps on
// (sensible default, the user's ruling of 2026-11-23; notes.md To Verify). So Aspect of the Hawk going
// up or down before the pull, as the APL's prepull Aspect of the Hawk does, moves the summon's attack
// power too: the pet takes 10% of the aspect's ranged attack power. In the fight it doesn't. Called
// before the hunter's stat changes, so the pet's update picks up the new snapshot.
func (hp *HunterPet) summonedWithHawk(sim *core.Simulation, rangedAttackPower float64) {
	if hp == nil || !hp.IsEnabled() || sim.CurrentTime > 0 {
		return
	}
	hp.summonAttackPower += hp.inherit(stats.Stats{stats.RangedAttackPower: rangedAttackPower})[stats.AttackPower]
}

type PetConfig struct {
	Name    string
	MobType proto.MobType

	SpecialAbility PetAbilityType
	FocusDump      PetAbilityType

	// Under Forever, the abilities the family's skill line teaches (client 1.60.1.70532
	// SkillLineAbility, "Pet - <family>"), in its order. Prowl and Shell Shield change nothing
	// the sim measures and are left out.
	ForeverAbilities []PetAbilityType

	Health float64
	Armor  float64
	Damage float64

	CustomRotation func(*core.Simulation, *HunterPet, func(*core.Spell) bool)
}

// Abilities reference: https://wotlk.wowhead.com/hunter-pets
// https://wotlk.wowhead.com/guides/hunter-dps-best-pets-taming-loyalty-burning-crusade-classic
var PetConfigs = map[proto.Hunter_Options_PetType]PetConfig{
	proto.Hunter_Options_Cat: {
		Name:    "Cat",
		MobType: proto.MobType_MobTypeBeast,

		// Skill line 209.
		ForeverAbilities: []PetAbilityType{Bite, Claw, Dash},

		SpecialAbility: Bite,
		FocusDump:      Claw,

		Health: 0.98,
		Armor:  1.00,
		Damage: 1.10,

		CustomRotation: func(sim *core.Simulation, hp *HunterPet, tryCast func(*core.Spell) bool) {
			// Forever's 10 focus a second always pays for Bite on cooldown.
			if hp.specialAbility.CD.IsReady(sim) && (sim.IsForever() || hp.CurrentFocusPerSecond() > hp.focusDump.Cost.BaseCost/1.6) {
				if !tryCast(hp.specialAbility) && hp.GCD.IsReady(sim) {
					hp.WaitUntil(sim, sim.CurrentTime+time.Millisecond*500)
				}
			} else {
				if !tryCast(hp.focusDump) && hp.GCD.IsReady(sim) {
					hp.WaitUntil(sim, sim.CurrentTime+time.Millisecond*500)
				}
			}
		},
	},
	proto.Hunter_Options_WindSerpent: {
		Name:    "Wind Serpent",
		MobType: proto.MobType_MobTypeBeast,

		// Skill line 656.
		ForeverAbilities: []PetAbilityType{Bite, Dive, LightningBreath},

		SpecialAbility: Bite,
		FocusDump:      LightningBreath,

		Health: 1.00,
		Armor:  1.00,
		Damage: 1.07,
	},
	proto.Hunter_Options_Bat: {
		Name:    "Bat",
		MobType: proto.MobType_MobTypeBeast,

		// Skill line 653 and 3015. Sonic Blast, on 653, is taught by no hunter family.
		ForeverAbilities: []PetAbilityType{Bite, Dive},

		SpecialAbility: Bite,
		FocusDump:      Screech,

		Health: 1.00,
		Armor:  1.00,
		Damage: 1.07,

		CustomRotation: func(sim *core.Simulation, hp *HunterPet, tryCast func(*core.Spell) bool) {
			if hp.specialAbility.CD.IsReady(sim) {
				if !tryCast(hp.specialAbility) && hp.GCD.IsReady(sim) {
					hp.WaitUntil(sim, sim.CurrentTime+time.Millisecond*500)
				}
			} else {
				if !tryCast(hp.focusDump) && hp.GCD.IsReady(sim) {
					hp.WaitUntil(sim, sim.CurrentTime+time.Millisecond*500)
				}
			}
		},
	},
	proto.Hunter_Options_Bear: {
		Name:    "Bear",
		MobType: proto.MobType_MobTypeBeast,

		// Skill line 210.
		ForeverAbilities: []PetAbilityType{Bite, Claw, Dash, Swipe},

		SpecialAbility: Bite,
		FocusDump:      Claw,

		Health: 1.08,
		Armor:  1.05,
		Damage: 0.91,
	},
	proto.Hunter_Options_Boar: {
		Name:    "Boar",
		MobType: proto.MobType_MobTypeBeast,

		// Skill line 211.
		ForeverAbilities: []PetAbilityType{Bite, Charge, Dash},

		FocusDump: Bite,

		Health: 1.04,
		Armor:  1.09,
		Damage: 0.90,
	},
	proto.Hunter_Options_CarrionBird: {
		Name:    "Carrion Bird",
		MobType: proto.MobType_MobTypeBeast,

		// Skill line 213.
		ForeverAbilities: []PetAbilityType{Bite, Claw, Screech, Dive},

		SpecialAbility: Bite,
		FocusDump:      Claw,

		Health: 1.00,
		Armor:  1.05,
		Damage: 1.00,
	},
	proto.Hunter_Options_Owl: {
		Name:    "Owl",
		MobType: proto.MobType_MobTypeBeast,

		// Skill line 655, Bird of Prey.
		ForeverAbilities: []PetAbilityType{Claw, Dive, Mine},

		FocusDump: Claw,

		Health: 1.00,
		Armor:  1.00,
		Damage: 1.07,
	},
	proto.Hunter_Options_Crab: {
		Name:    "Crab",
		MobType: proto.MobType_MobTypeBeast,

		// Skill line 214.
		ForeverAbilities: []PetAbilityType{Claw, Dash, Pinch},

		FocusDump: Claw,

		Health: 0.96,
		Armor:  1.13,
		Damage: 0.95,
	},
	proto.Hunter_Options_Crocolisk: {
		Name:    "Crocolisk",
		MobType: proto.MobType_MobTypeBeast,

		// Skill line 212.
		ForeverAbilities: []PetAbilityType{Bite, Dash, Dismember},

		FocusDump: Bite,

		Health: 0.95,
		Armor:  1.10,
		Damage: 1.00,
	},
	proto.Hunter_Options_Gorilla: {
		Name:    "Gorilla",
		MobType: proto.MobType_MobTypeBeast,

		// Skill line 215.
		ForeverAbilities: []PetAbilityType{Bite, Dash, Thunderstomp},

		FocusDump: Bite,

		Health: 1.04,
		Armor:  1.00,
		Damage: 1.02,
	},
	proto.Hunter_Options_Hyena: {
		Name:    "Hyena",
		MobType: proto.MobType_MobTypeBeast,

		// Skill line 654.
		ForeverAbilities: []PetAbilityType{Bite, Dash, TendonRip},

		FocusDump: Bite,

		Health: 1.00,
		Armor:  1.05,
		Damage: 1.00,
	},
	proto.Hunter_Options_Raptor: {
		Name:    "Raptor",
		MobType: proto.MobType_MobTypeBeast,

		// Skill line 217.
		ForeverAbilities: []PetAbilityType{Bite, Claw, Dash, SavageRend},

		SpecialAbility: Bite,
		FocusDump:      Claw,

		Health: 0.95,
		Armor:  1.03,
		Damage: 1.10,
	},
	proto.Hunter_Options_Scorpid: {
		Name:    "Scorpid",
		MobType: proto.MobType_MobTypeBeast,

		// Skill line 236.
		ForeverAbilities: []PetAbilityType{Claw, Dash, ScorpidPoison},

		SpecialAbility: ScorpidPoison,
		FocusDump:      Claw,

		Health: 1.00,
		Armor:  1.10,
		Damage: 0.94,

		CustomRotation: func(sim *core.Simulation, hp *HunterPet, tryCast func(*core.Spell) bool) {
			target := hp.CurrentTarget

			if (hp.specialAbility.Dot(target).GetStacks() < hp.specialAbility.Dot(target).MaxStacks || hp.specialAbility.Dot(target).RemainingDuration(sim) < time.Second*3) && hp.CurrentFocus() < 90 {
				if !tryCast(hp.specialAbility) && hp.GCD.IsReady(sim) {
					hp.WaitUntil(sim, sim.CurrentTime+time.Millisecond*500)
				}
			} else {
				if !tryCast(hp.focusDump) && hp.GCD.IsReady(sim) {
					hp.WaitUntil(sim, sim.CurrentTime+time.Millisecond*500)
				}
			}
		},
	},
	proto.Hunter_Options_Spider: {
		Name:    "Spider",
		MobType: proto.MobType_MobTypeBeast,

		// Skill line 203.
		ForeverAbilities: []PetAbilityType{Bite, Dash, Web},

		FocusDump: Bite,

		Health: 1.00,
		Armor:  1.00,
		Damage: 1.07,
	},
	proto.Hunter_Options_Tallstrider: {
		Name:    "Tallstrider",
		MobType: proto.MobType_MobTypeBeast,

		// Skill line 218.
		ForeverAbilities: []PetAbilityType{Bite, Dash, DustCloud},

		FocusDump: Bite,

		Health: 1.05,
		Armor:  1.00,
		Damage: 1.00,
	},
	proto.Hunter_Options_Turtle: {
		Name:    "Turtle",
		MobType: proto.MobType_MobTypeBeast,

		// Skill line 251.
		ForeverAbilities: []PetAbilityType{Bite, Dash},

		FocusDump: Bite,

		Health: 1.00,
		Armor:  1.13,
		Damage: 0.90,
	},
	proto.Hunter_Options_Wolf: {
		Name:    "Wolf",
		MobType: proto.MobType_MobTypeBeast,

		// Skill line 208.
		ForeverAbilities: []PetAbilityType{Bite, Dash, FuriousHowl},

		FocusDump: Bite,

		Health: 1.00,
		Armor:  1.05,
		Damage: 1.00,
	},
	proto.Hunter_Options_Fox: {
		Name:    "Fox",
		MobType: proto.MobType_MobTypeBeast,

		// Forever's new family, on skill line 3016, with the Wolf's Tamed Pet Passive (17223).
		ForeverAbilities: []PetAbilityType{Bite, Dash, TrickstersDance},

		FocusDump: Bite,

		Health: 1.00,
		Armor:  1.05,
		Damage: 1.00,
	},
}
