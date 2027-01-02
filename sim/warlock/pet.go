package warlock

import (
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

type OnPetDisable func(sim *core.Simulation, isSacrifice bool)

type WarlockPet struct {
	core.Pet

	OnPetDisable OnPetDisable

	owner *Warlock

	primaryAbility   *core.Spell
	secondaryAbility *core.Spell

	SoulLinkAura *core.Aura

	// Summoning Disorientation: the demon out while the warlock summons another (registerSummonDemon)
	SummonStunAura *core.Aura

	LifeTapManaMetrics *core.ResourceMetrics

	manaPooling bool

	ownAttackPower float64 // the PetConfig's fixed attack power, in its Stats
	apPerStrength  float64 // the PetConfig's APPerStrength, outside Forever only
}

type PetConfig struct {
	Name             string
	ManaPerIntellect float64 // mana a point of the demon's own Intellect, on top of its base Mana
	Stats            stats.Stats
	AutoAttacks      core.AutoAttackOptions

	MP5PerOwnerIntellect float64 // MP5 a point of the warlock's Intellect (makeStatInheritance)
	APPerStrength        float64 // attack power a point of the demon's Strength outside Forever, 0 for a fixed attack power in Stats
	DamageMultiplier     float64 // on everything the demon deals, 0 for none
}

// A demon's own weapon is a fixed share of the creature auto attack dps for its level (ExpectedStat,
// ExpansionID -2: the client's 60.4529 at level 60), read off naked-warlock pet sheets at levels 20 and
// 30 by wowsims/forever (pets.go) in October, before hotfix push 114504 raised the table by 1.2
// (ForeverCreatureAutoAttackDpsHotfix, which Initialize applies under Forever). The level 60 weapons
// follow from those shares; they are not yet read at 60. The other levels keep 1.12's weapons.
const creatureAutoAttackDps60 = 60.4529

// The Sayaad's average swing before attack power: 0.698 of the creature dps at 2.0 sec, spanning 21.5%
// either side (b207517048: 22.8% at level 20, 20.7% at 30), 66 to 103 at 60 on the client's table
// (1.12 95 to 131), 79.5 to 123.1 under Forever on push 114504's 72.5435.
const sayaadSwingAverage = 0.698 * creatureAutoAttackDps60 * 2

// The Voidwalker's average swing before its melee is halved: 0.494 of the creature dps at 2.0 sec,
// spanning 26.4% either side (43fce5a834, the best fit to three level 30 sheets at attack power 96, 108
// and 116), 44 to 76 at 60 on the client's table (1.12 31 to 46), 52.7 to 90.6 under Forever.
const voidwalkerSwingAverage = 0.494 * creatureAutoAttackDps60 * 2

// The Sayaad's and the Voidwalker's own attack power is 3 x level + 6, with none from Strength
// (b207517048: "Attack Power 103 (96 + 7)" at level 30 and 66 at 20; 43fce5a834: 96 on a level 30
// Voidwalker, both October sheets). Outside Forever it stays that, 186 at 60; under Forever
// foreverDemonAttackPower replaces it.
func demonAttackPower(level int32) float64 {
	return 3*float64(level) + 6
}

// ForeverCreatureAutoAttackDpsHotfix: Blizzard's hotfix of 2026-12-01 (server push 114504) raised
// ExpectedStat's creature auto attack dps by 1.2 at every level, 60.4529 to 72.5435 at 60
// (wowsims/forever 4f9dcac2b1 takes the same row), and a demon's weapon and own attack power come from
// it (user ruling 2026-12-23, Forever's Warcraft Logs and our 151 advanced combat logs). Each demon's
// own attack power, its logged total less 0.17 of the warlock's spell damage, read 236 to Dec 1 and
// 283 from Dec 2 on the Succubus, Voidwalker and Felhunter (the Imp 185 to 222), the same x1.2 on the
// same date for every demon and owner; 81 to 99% of the rows sit on those bases. Its swing takes the
// x1.2 on the weapon alone: Succubi from Dec 9 hit 1.002 (95% 0.985 to 1.025) of (101.3 + attack power
// / 7) x 0.83 x talents, 5 owners and 804 non-crit hits, against 0.939 (0.926 to 0.961) for the whole
// swing x 1.2 x 0.83, under whose lowest roll 4 of the 5 hit; Dec 2 to 8, 2 owners and 350 hits read
// 1.000 on the raised weapon. The first fix of 2026-12-23 (ae9a3f79b) put the x1.2 on the whole swing,
// from 5 Succubi of which 3 were one raid and with Soul Link wrongly taken as up. Lash of Pain shows
// no x1.2.
const ForeverCreatureAutoAttackDpsHotfix = 72.5435 / creatureAutoAttackDps60

// foreverDemonAttackPower is a demon's own attack power under Forever, the same for the Succubus,
// Voidwalker and Felhunter (none from the Felhunter's Strength, user ruling 2026-12-23): 283 at level 60,
// as logged (wowsims/forever keeps 186). 236 before push 114504, not 3 x level + 6's 186, so the
// October sheets' rule doesn't reach 60. Both readings sit on 3.9 x the creature dps (235.8 and 282.9),
// as the October sheets do (66.7 and 96.3 at levels 20 and 30 on the client's 17.10 and 24.69), where a
// hunter pet's is 0.3 x 14 = 4.2 x it, 304.7 at 60; the sim keeps the logged 283, with no row behind
// the 3.9. Below 60, with no log, it is the October rule, read at levels 20 and 30, times the hotfix's
// 1.2, which raised the table at every level (3.9 x the dps would give more at 50: 230 against 187).
func foreverDemonAttackPower(level int32) float64 {
	if level == 60 {
		return 283
	}
	return demonAttackPower(level) * ForeverCreatureAutoAttackDpsHotfix
}

func (warlock *Warlock) setDefaultActivePet() {
	switch warlock.Options.Summon {
	case proto.WarlockOptions_Imp:
		warlock.ActivePet = warlock.Imp
	case proto.WarlockOptions_Felhunter:
		warlock.ActivePet = warlock.Felhunter
	case proto.WarlockOptions_Succubus:
		warlock.ActivePet = warlock.Succubus
	case proto.WarlockOptions_Voidwalker:
		warlock.ActivePet = warlock.Voidwalker
	}
}

func (warlock *Warlock) changeActivePet(sim *core.Simulation, newPet *WarlockPet, isSacrifice bool) {
	if warlock.ActivePet != nil {
		// Before the dismissal, so the stun ending does not set the dismissed demon going again
		warlock.ActivePet.SummonStunAura.Deactivate(sim)
		warlock.ActivePet.Disable(sim, isSacrifice)

		// Sacrificed pets lose all buffs
		if isSacrifice {
			for _, aura := range warlock.ActivePet.GetAuras() {
				aura.Deactivate(sim)
			}
		}

		if warlock.MasterDemonologistAura != nil {
			warlock.MasterDemonologistAura.Deactivate(sim)
		}
	}

	warlock.ActivePet = newPet

	if newPet != nil {
		newPet.Enable(sim, newPet)
	}
}

func (warlock *Warlock) registerPets() {
	warlock.Felhunter = warlock.makeFelhunter()
	warlock.Imp = warlock.makeImp()
	warlock.Succubus = warlock.makeSuccubus()
	warlock.Voidwalker = warlock.makeVoidwalker()

	warlock.BasePets = []*WarlockPet{warlock.Felhunter, warlock.Imp, warlock.Succubus, warlock.Voidwalker}
}

func (warlock *Warlock) makePet(cfg PetConfig, enabledOnStart bool) *WarlockPet {
	// A demon's melee and spell crit are the warlock's spell crit (makeStatInheritance), with none of
	// its own.
	cfg.Stats[stats.MeleeCrit] = 0
	cfg.Stats[stats.SpellCrit] = 0

	wp := &WarlockPet{
		Pet:          core.NewPet(cfg.Name, &warlock.Character, cfg.Stats, warlock.makeStatInheritance(cfg.MP5PerOwnerIntellect), enabledOnStart, false),
		owner:        warlock,
		OnPetDisable: func(sim *core.Simulation, isSacrifice bool) {},
	}

	// Forever's buffs are players only (client 70338 gives Gift of the Wild, Fortitude, Arcane
	// Brilliance, the Greater Blessings, Battle Shout, Leader of the Pack, Moonkin Aura, the stat
	// totems and the scrolls the players-only target flag, SPELL_ATTR3 0x100, and forever-bugs #27,
	// "Invalid Target" on a warlock pet, was closed as not a bug), so demons get none. They scale from
	// the warlock's stats instead, see makeStatInheritance. Debuffs on the target still count.
	wp.Pet.IgnoresPlayerBuffs = true

	// A demon's mana is its base Mana plus a share of its own Intellect, with none of the player's base
	// mana curve: the Imp's is 576 + 5 a point at level 60 (wowsims/forever's pet model, pets.go).
	modifier := cfg.ManaPerIntellect / 15
	wp.EnableManaBarWithModifier(modifier)
	wp.AddStat(stats.Mana, 15*20*modifier-20)

	// A demon's Spirit gives no regen: its regen is all MP5 from the warlock's Intellect, earned while
	// casting too (wowsims/forever f5b2f7ef33: at level 30 with 110 Intellect the pet panes read 33 MP5
	// for the Imp and 11 for the Voidwalker and Sayaad, nothing from the demon's own stats).
	wp.PseudoStats.SpiritRegenMultiplier = 0

	// Applied in Initialize, which knows the ruleset: under Forever a melee demon's own attack power is
	// foreverDemonAttackPower's, and none comes from Strength.
	wp.ownAttackPower = cfg.Stats[stats.AttackPower]
	wp.apPerStrength = cfg.APPerStrength
	if cfg.DamageMultiplier > 0 {
		wp.PseudoStats.DamageDealtMultiplier *= cfg.DamageMultiplier
	}

	// Imps don't melee
	if cfg.Name != "Imp" {
		wp.EnableAutoAttacks(wp, cfg.AutoAttacks)
	}

	// Summoning Disorientation (1249755): the demon out is stunned for 6 sec from the start of a summon's
	// cast. The development notes of the 2026-10-08 build say "A Warlock's current pet will now be stunned
	// while summoning a new pet", but the row has only dummy effects, so the stun is read from its name and
	// the notes, and the 6 sec from its duration (wowsims/forever d7968fbd13 does the same). A summon cast
	// in less, under Fel Domination or Master Summoner, dismisses the demon before the stun runs out.
	wp.SummonStunAura = wp.RegisterAura(core.Aura{
		Label:    "Summoning Disorientation",
		ActionID: core.ActionID{SpellID: 1249755},
		Duration: time.Second * 6,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			wp.InterruptHardcast(sim)
			wp.CancelGCDTimer(sim)
			wp.AutoAttacks.CancelAutoSwing(sim)
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			if wp.IsEnabled() {
				wp.AutoAttacks.EnableAutoSwing(sim)
				wp.SetGCDTimer(sim, sim.CurrentTime)
			}
		},
	})

	warlock.AddPet(wp)

	return wp
}

func (warlock *Warlock) registerPetAbilities() {
	warlock.Imp.registerImpFireboltSpell()
	warlock.Succubus.registerSuccubusLashOfPainSpell()
}

func (wp *WarlockPet) GetPet() *core.Pet {
	return &wp.Pet
}

// ForeverDemonAutoAttackHotfix: Blizzard's hotfixes of 2026-12-08, "Pet auto attack damage reduced
// by 20%. This is a fix to a bug that caused pets to unintentionally receive an increase". Server
// hotfix push 114854 (build 71346, wago.tools) gives Warlock Pet Scaling (416189) a new aura 344 effect
// (SpellEffect 1377933) of -20, mod auto attack damage percent: the demon's melee swing only, not its
// spells or abilities. Push 114915 (2026-12-09 22:09 UTC, no Blizzard note) sends the same row at -17.
const ForeverDemonAutoAttackHotfix = 0.83

// ForeverDemonAutoAttackMultiplier is the demon's melee swing under Forever, the hotfix's 0.83 alone:
// push 114504's x1.2 goes on the weapon (ForeverCreatureAutoAttackDpsHotfix), not on the swing
// (user ruling 2026-12-23).
const ForeverDemonAutoAttackMultiplier = ForeverDemonAutoAttackHotfix

func (wp *WarlockPet) Initialize() {
	// Here rather than at construction, which doesn't know the ruleset yet.
	core.ApplyPetConsumeEffects(&wp.Character, wp.Owner.Consumes)

	if wp.Env.IsForever() {
		// A demon casts at the warlock's cast speed and swings at its melee speed on top of its own
		// (user ruling 2026-12-27, Forever's Warcraft Logs): the Imp's Firebolt casts x0.91 under the
		// owner's Berserking (4 owners, 10 windows; wowsims/forever's EV-0302, 155 windows), and with
		// Minor Haste (931) on the owner Firebolt casts in 1983 ms against 2002 and the demons swing
		// every 1984 ms against 2000. wowsims/forever: pets.go HasDynamicMeleeSpeedInheritance and
		// HasDynamicCastSpeedInheritance. Before, a demon had neither.
		wp.FollowsOwnerCastSpeed = true
		// A higher level target takes nothing off the crit of a demon's spells (user ruling 2027-01-02,
		// two checks of Forever's Warcraft Logs: at level 63 -0.1 points [-1.4, +1.4] where the same
		// warlocks' own spells lose 2.4; wowsims/forever takes no cut off any spell). Its swings take
		// the whole melee cut.
		wp.AbilitiesSkipLevelCritCut = true
		wp.FollowsOwnerMeleeSpeed = wp.AutoAttacks.AutoSwingMelee
		if wp.AutoAttacks.AutoSwingMelee {
			// The weapon takes push 114504's x1.2: the Succubus's and Voidwalker's level 60 weapons are
			// their shares of 72.5435. The Felhunter's 70 to 97 becomes 84 to 116, an extrapolation: its
			// weapon was never read, and the one Felhunter logged since (Dec 16) hits as if on a weapon
			// of about 75 before the x1.2, not 83.5, one pet the sim doesn't follow. The Voidwalker and
			// Felhunter take the x1.2 as the Succubus did, since their attack power took it on the same
			// date (their melee samples predate Dec 2), and so do the weapons below 60, as the table rose
			// at every level.
			mh := wp.AutoAttacks.MH()
			mh.BaseDamageMin *= ForeverCreatureAutoAttackDpsHotfix
			mh.BaseDamageMax *= ForeverCreatureAutoAttackDpsHotfix
			wp.AutoAttacks.MHConfig().DamageMultiplier *= ForeverDemonAutoAttackMultiplier
			// The swing has the hunter pets' 5% crit of its own over the warlock's (user ruling
			// 2027-01-02, two sets of warlocks in Forever's Warcraft Logs; the second, 18 in 16 reports of
			// Dec 14 to Jan 2, 10,274 swings at level 63: crit less the owner's sheet spell crit -0.1
			// points [-0.9, +0.7], where the 5% and the cut of 4.8 give +0.2; the fitted base over all 42
			// owners is 4.5 [3.6, 5.5]). Read on the Succubus, Incubus and Felhunter, the Voidwalker by
			// analogy. Before, as in wowsims/forever, it had none.
			wp.AutoAttacks.MHConfig().BonusCritRating += core.PetSwingBaseCritRating
			wp.AddStat(stats.AttackPower, foreverDemonAttackPower(wp.owner.Level)-wp.ownAttackPower)
		}
	} else if wp.apPerStrength > 0 {
		wp.AddStatDependency(stats.Strength, stats.AttackPower, wp.apPerStrength)
	}
}

func (wp *WarlockPet) Reset(_ *core.Simulation) {
	wp.manaPooling = false
}

func (wp *WarlockPet) Disable(sim *core.Simulation, isSacrifice bool) {
	wp.Pet.Disable(sim)

	if wp.OnPetDisable != nil {
		wp.OnPetDisable(sim, isSacrifice)
	}
}

func (wp *WarlockPet) ApplyOnPetDisable(newOnPetDisable OnPetDisable) {
	oldOnPetDisable := wp.OnPetDisable
	if oldOnPetDisable == nil {
		wp.OnPetDisable = oldOnPetDisable
	} else {
		wp.OnPetDisable = func(sim *core.Simulation, isSacrifice bool) {
			oldOnPetDisable(sim, isSacrifice)
			newOnPetDisable(sim, isSacrifice)
		}
	}
}

func (wp *WarlockPet) ExecuteCustomRotation(sim *core.Simulation) {
	if !wp.IsEnabled() || wp.primaryAbility == nil || wp.SummonStunAura.IsActive() {
		return
	}

	if wp.manaPooling {
		maxPossibleCasts := sim.GetRemainingDuration().Seconds() / wp.primaryAbility.CurCast.CastTime.Seconds()

		if wp.CurrentMana() > (maxPossibleCasts*wp.primaryAbility.CurCast.Cost)*0.75 {
			wp.manaPooling = false
			wp.WaitUntil(sim, sim.CurrentTime+10*time.Millisecond)
			return
		}

		if wp.CurrentMana() >= wp.MaxMana()*0.94 {
			wp.manaPooling = false
			wp.WaitUntil(sim, sim.CurrentTime+10*time.Millisecond)
			return
		}

		if wp.manaPooling {
			return
		}
	}

	if !wp.primaryAbility.IsReady(sim) {
		wp.WaitUntil(sim, wp.primaryAbility.CD.ReadyAt())
		return
	}

	if wp.Unit.CurrentMana() >= wp.primaryAbility.CurCast.Cost {
		wp.primaryAbility.Cast(sim, wp.CurrentTarget)
	} else if !wp.owner.Options.PetPoolMana {
		wp.manaPooling = true
	}
}

// makeStatInheritance is the Warlock Pet Scaling aura (client 70338, spell 416189, which names health,
// attack power, damage done, resistances, armor, hit, crit, haste and mana regen; Blizzard's warlock deep
// dive of 2026-10-07: "pets now scale from their summoner's stats"). Every base point is 0 in the client,
// so the shares are wowsims/forever's, read off beta pet sheets and logs (pets.go):
//   - Attack power: 0.17 and spell damage 0.10 a point of the warlock's spell damage, its generic spell
//     damage plus the better of Shadow and Fire (c3d9ea9516: at 30 spell damage the warlock's tooltip reads
//     "Increases your pet's Attack Power by 5 and Spell Damage by 3", and a Sayaad logged with 3 Spell
//     Damage at the warlock's 30 and 9 at ~96; measured on the Sayaad only).
//   - Hit: the warlock's spell hit whole for the demon's spells and 8/17 of it as melee hit (9ce48b6aba,
//     forever-bugs #394). Forever's Warcraft Logs (2027-01-02) read 1.009 and 0.458 [0.421, 0.480].
//   - Health: 2 a point of the warlock's Stamina (Blizzard's development notes of 2026-11-02, "was 7.5",
//     which the 2026-10-13 Sayaad sheets had shown, 19922b122e). Armor: 35%
//     of the warlock's, Demon Armor included (7097a63bc9, a level 30 Imp's sheet).
//   - MP5: a share of the warlock's Intellect, 0.30 for the Imp and 0.10 for the others (f5b2f7ef33, level
//     30 pet panes). Forever's Warcraft Logs (2027-01-02) read the same at 60, the Felhunter's too.
//   - Crit: the warlock's spell crit as the demon's melee and spell crit, none of the demon's own but the
//     swing's 5% (Initialize). The
//     user's logs (build 1.60.1): after the 2026-11-24 hotfix a Succubus crit 297 of 2,888 swings
//     (10.28%, 1.00% before), a Voidwalker 7.82% and a Felhunter 7.60%, beside the same owners' Lash
//     of Pain at 7.9%. wowsims/forever models it the same (pets.go). Before the hotfix wowsims/forever's
//     EV-0081 read a level 30 Succubus's own 0.70% (fc9e608630), which the sim used from 2026-11-25.
//   - Haste: the warlock's melee and cast speed, as multipliers rather than stats (Initialize; user
//     ruling 2026-12-27, EV-0302).
//
// notes.md lists what is still unmeasured.
func (warlock *Warlock) makeStatInheritance(mp5PerOwnerIntellect float64) core.PetStatInheritance {
	return func(ownerStats stats.Stats) stats.Stats {
		ownerHitChance := ownerStats[stats.SpellHit] / core.SpellHitRatingPerHitChance
		ownerCritChance := ownerStats[stats.SpellCrit] / core.SpellCritRatingPerCritChance
		spellDamage := ownerStats[stats.SpellPower] + ownerStats[stats.SpellDamage] + max(ownerStats[stats.FirePower], ownerStats[stats.ShadowPower])

		// The notes' 2 a point is gated under Forever (standards 37); outside Forever the beta sheets'
		// 7.5 stays (Classic's pets don't scale from the warlock this way at all).
		healthPerStamina := 2.0
		if warlock.Env != nil && !warlock.Env.IsForever() {
			healthPerStamina = 7.5
		}

		return stats.Stats{
			stats.Health:      ownerStats[stats.Stamina] * healthPerStamina,
			stats.Armor:       ownerStats[stats.Armor] * 0.35,
			stats.MP5:         ownerStats[stats.Intellect] * mp5PerOwnerIntellect,
			stats.AttackPower: spellDamage * 0.17,
			stats.SpellDamage: spellDamage * 0.10,
			stats.SpellHit:    ownerHitChance * core.SpellHitRatingPerHitChance,
			stats.MeleeHit:    ownerHitChance * 8 / 17 * core.MeleeHitRatingPerHitChance,
			stats.SpellCrit:   ownerCritChance * core.SpellCritRatingPerCritChance,
			stats.MeleeCrit:   ownerCritChance * core.CritRatingPerCritChance,
		}
	}
}
