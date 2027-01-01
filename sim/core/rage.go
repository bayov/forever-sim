package core

import (
	"fmt"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
)

const MaxRage = 100.0
const ThreatPerRageGained = 5

// OnRageChange is called any time rage is increased.
type OnRageChange func(aura *Aura, sim *Simulation, metrics *ResourceMetrics)

type rageBar struct {
	unit *Unit

	damageDealtMultiplier  float64 // Multiplier for rage generation from damage dealt
	damageTakenMultiplier  float64 // Multiplier for rage generation from damage taken
	offHandDealtMultiplier float64 // Extra multiplier for rage generation from off-hand damage dealt
	critDealtMultiplier    float64 // Extra multiplier for rage generation from critical auto attacks
	normalizedDealt        bool    // Forever: rage from auto attacks by weapon speed, not damage

	flatDamageDealtBonusRage float64
	flatDamageTakenBonusRage float64

	startingRage float64
	currentRage  float64
	maxRage      float64

	rageGainSpell *Spell // Holds the threat from Rage gains.

	RageRefundMetrics *ResourceMetrics
}

type RageBarOptions struct {
	StartingRage          float64
	DamageDealtMultiplier float64
	DamageTakenMultiplier float64
}

// Forever normalizes Rage from dealing damage: "Rage gained is now based on the speed of the
// weapon that dealt the damage" (Blizzard's Priest & Warrior deep dive). Blizzard gives no
// formula. A landed white hit gives k × the weapon's swing speed, with k measured by beta testers
// at level 30 (forum thread 2355684): about 3.46 a second for a one-hander and 4.5 for a
// two-hander. The off hand gets half: a beta log with advanced logging (Arlewow's
// gist a622100ad149f4fc31ddf95f9b3aab2c, linked from magey/forever-warrior issue 3, 20 September)
// shows a 1.8 sec main hand dagger giving 6.2 to 6.3 Rage a swing (3.46 × 1.8) and a 1.6 sec off
// hand dagger 2.7 to 2.8 (3.46 × 1.6 × 0.5), glancing blows included, on about 50 and 60 clean
// swings (assumptions audit, 2026-10-16). Talent multipliers (Dual Wield Specialization's 10% off
// hand Rage a point, client 1.60.1.70425 curve 111755) stay on top, and a crit doubles the swing's
// whole Rage (foreverWhiteHitRage). Misses, dodges and parries give nothing. The rest is
// an assumption until the beta test in orchestration/followups.md ("Rage needs a beta test"). k does
// not grow with level (standards 21; user ruling 2026-10-25, report row warr_rage_k): the same
// level 13 log gives 3.46 × speed, the k testers measured at level 30, so k didn't move from 13
// to 30, and wowsims/forever uses the flat constants too (their sim/core/rage.go
// BaseRageHitFactor 3.46 / 4.5). Flat at 60 it gives about half of Classic's Rage a swing. The
// level slope s stays as a variable, k(L) = k30 × (1 + s × (L − 30) / 30), at s = 0. The variables
// are for the dashboard's assumption runs (spec_assumptions.md, warr_rage_k).
var (
	ForeverNormalizedRageOneHand  = 3.46
	ForeverNormalizedRageTwoHand  = 4.5
	ForeverNormalizedRageK        = 1.0 // Multiplies both constants
	ForeverNormalizedRageOffHand  = 0.5 // Off hand factor (measured)
	ForeverNormalizedRageScaling  = 0.0 // s, how k grows from level 30 to 60: flat (user ruling 2026-10-25)
	foreverTwoHandNormalizedSpeed = 3.3
)

// ForeverNormalizedRageLevelFactor is k(level) / k(30): 1 up to level 30, then
// 1 + s × (level − 30) / 30.
func ForeverNormalizedRageLevelFactor(level int32) float64 {
	if level <= 30 {
		return 1
	}
	return 1 + reportSwitches.rageScaling*float64(level-30)/30 // ForeverNormalizedRageScaling unless DASH_ASSUME warr_rage_s sets it
}

// ForeverNormalizedRage is the Rage a landed white hit with this weapon gives a character of this
// level under Forever, before the off hand, crit and talent multipliers.
func ForeverNormalizedRage(weapon *Weapon, level int32) float64 {
	return foreverOneHandRateRage(weapon, level) * foreverTwoHandRageFactor(weapon)
}

// foreverOneHandRateRage is the Rage a landed white hit with this weapon would give at the
// one-hand rate.
func foreverOneHandRateRage(weapon *Weapon, level int32) float64 {
	return ForeverNormalizedRageOneHand * ForeverNormalizedRageK * ForeverNormalizedRageLevelFactor(level) * weapon.SwingSpeed
}

// foreverTwoHandRageFactor is 4.5 / 3.46 for a two-hander and 1 for a one-hander.
func foreverTwoHandRageFactor(weapon *Weapon) float64 {
	if weapon.RageAsTwoHand || weapon.NormalizedSwingSpeed >= foreverTwoHandNormalizedSpeed {
		return ForeverNormalizedRageTwoHand / ForeverNormalizedRageOneHand
	}
	return 1
}

// foreverWhiteHitRage is the Rage a white swing gives under Forever, before the flat bonus. Only a
// swing that lands makes Rage: misses, dodges and parries make none (wowsims/forever f9f9f21883,
// six level 8 and 9 combat logs). The off hand, Dual Wield Specialization and the other talent
// multipliers scale the swing's Rage at the one-hand rate, the two-hand factor then multiplies it,
// and a crit doubles the whole of it (the crit bonus, 100%, the game files' Rule of Rage (DND) row
// 1322574), the two-hand factor included: a two-hander crit gives 9 × speed. Forever combat logs
// from 9 October on show a two-hand white crit at exactly twice the swing's Rage (16.2 to 32.4 over
// 13 crits, 14.8 to 29.7 over 8; wowsims/forever 7c28cfa731, 31 October). Until 1 November the sim
// added the bonus at the one-hand rate, (4.5 + 3.46) × speed, after their earlier reading
// (5ac4ffbcb6), which that commit reverses.
func (unit *Unit) foreverWhiteHitRage(spell *Spell, result *SpellResult) float64 {
	if !result.Landed() {
		return 0
	}
	weapon := unit.AutoAttacks.MH()
	swingRage := unit.rageBar.damageDealtMultiplier
	if spell.ProcMask == ProcMaskMeleeOHAuto {
		weapon = unit.AutoAttacks.OH()
		swingRage *= ForeverNormalizedRageOffHand * unit.rageBar.offHandDealtMultiplier
	}
	swingRage *= foreverOneHandRateRage(weapon, unit.Level)

	generatedRage := swingRage * foreverTwoHandRageFactor(weapon)
	if result.DidCrit() {
		generatedRage *= unit.rageBar.critDealtMultiplier
	}
	return generatedRage
}

// ForeverDamageTakenRage is the Rage a hit or a periodic tick taken gives under Forever:
// 2.5 × (1 − A) × D / c, with c the Rage conversion at the attacker's level (230.6 at 60) and A
// the armor the game assumes in place of ours, by the attacker's level (see
// foreverDamageTakenRageArmor). Our level, health and armor play no part. wowsims/forever
// ee2d69b16a, 73b317c7cf and de550b7df9 fit it on combat logs from after the 8 October build:
// warriors at 18 and 20 and bears at 30, attackers from level 16 to 60, geared and naked alike,
// periodic ticks included (5ac4ffbcb6). At 60 a 1500 melee hit from a level 63 boss gives 9.5 Rage;
// Classic gave 15.4.
//
// For a melee auto attack, D is the attacker's hit before anything of ours touches it, times the
// crit or crushing blow multiplier. Blizzard's 8 October notes (us.forums.blizzard.com/en/wow/t/2360696, post 5) count
// "increased damage taken from combat multipliers, in particular from taking critical strikes or
// crushing blows" and ignore absorbs "as if the Warrior/Druid had no absorb active". The Warrior
// deep dive (news.blizzard.com/en-us/article/24301514) says "wearing Armor will no longer reduce
// the Rage you gain". Neither names stances, Shield Wall, talents or blocks. The user's Forever logs
// (build 1.60.1) settle it: D is the hit after every damage taken modifier of ours, before armor and
// the block (ForeverDamageTakenRageModsAll). Shield Wall's hits read 0.411 of the same mob's rate in
// Defensive Stance (58 hits, 27 mobs, 21 warriors) against a damage share of 0.401, Death Wish counts
// (21 hits, 8 warriors), and 289 blocked hits read 1.000. orchestration/rage_taken_by_stance.md had
// the stances alone: 0.878, 1.109 and 1.017 of the stance-free rule in Defensive, Berserker and
// Battle Stance on 2,306 melee hits from 157 warriors.
//
// That is a melee auto attack's Rage. Every other hit, of any school, direct or periodic, gives
// twice as much (wowsims/forever's SpellDamageTakenRageMultiplier, logs of warriors taking hits from
// Rage-using mobs, EV-0052 and EV-0118), and its D is the damage that landed: after armor and
// resists, our damage taken modifiers, the block and flat reductions, before absorbs
// (SpellResult.PreAbsorbDamage).
//   - Physical specials (a mob's special, Shoot, Throw, the raid damage model's melee abilities):
//     wowsims/forever EV-0118, 77c8d275e7, 3.83 on 166 such hits from 34 attackers at every armor
//     level, 3.66 partly blocked, against twice the rule's 3.91, where the damage before armor read
//     2.30 and fell as armor rose.
//   - Spells and ticks of every school, Physical bleeds included: [logs: Forever] Warcraft Logs'
//     Rage readings of 12 warrior and 13 bear tanks on the level 63 Hyjal bosses
//     (tools/warcraftlogs/wclrage.py, orchestration/tankheal_logs_plan/findings/TB3.md, 2026-12-21).
//     On what landed they read 1.00 to 1.03 of the rule in every ability (Rupture, Boiling Scream
//     and Vicious Bite ticks on 370, Lightning Aura, Haunt and Lunar Cascade on 150, Singularity,
//     Lunar Mark, Shadow Vent and Malady ticks on 150), and 0.31 to 0.40 on bleed ticks and 0.71 to
//     1.02 on spells on the damage before armor and resists, which the sim read until then: a
//     Rupture tick of 600 before armor, 195 landed, gave 2.5 Rage, not that rule's 6.6. wowsims/forever's
//     EV-0052 (Arcane and Fire swings 3.85 and 3.83, Poison and Rend ticks 3.75 and 3.76, builds 70862
//     to 70938) read the doubling on hits of low level mobs that armor and resists barely touch.
//
// Their logs were all in Defensive Stance, and the stance's share is in the reading.
//
// An attacker that uses mana gives 0.57 of all that, melee and spells alike (the user's Forever
// logs, build 1.60.1: melee 0.556 on 363 hits, spells 0.573 on 217, ticks 0.569 on 68, 62 of 66
// same-warrior same-window comparisons below 0.8, flat over mob levels 10 to 60; wowsims/forever
// saw about half, EV-0048, EV-0052), except its Physical specials, such as Shoot, which read 0.965
// and give the full amount. A Rage user or an attacker with no power gives the full amount. Energy
// users were not seen and give the full amount too.
//
// Damage a warrior or a bear does to itself gives no Rage (user ruling 2027-01-01, Forever's Warcraft
// Logs: 25 clean Goblin Sapper Charge self-hits of 14 players gave 0 and so did 68 of Conflagration,
// where NPCs' hits read by the same method gave about 1.0 of this rule). wowsims/forever gives it
// (sim/core/rage.go:102-131), and so did ours before.
func ForeverDamageTakenRage(spell *Spell, result *SpellResult, periodic bool) float64 {
	if !result.Landed() {
		return 0
	}
	// Damage done to oneself, a Goblin Sapper Charge's or a Conflagration's, gives none.
	if spell.Unit == result.Target {
		return 0
	}
	damage := foreverRageDamage(spell, result, periodic)
	if damage <= 0 {
		return 0
	}
	if !isForeverMeleeAuto(spell, periodic) {
		damage *= ForeverSpellDamageTakenRageMultiplier
	}
	if spell.Unit.UsesMana && !isForeverPhysicalSpecial(spell, periodic) {
		damage *= ForeverManaAttackerRageFactor
	}
	attackerLevel := spell.Unit.Level
	// reportSwitches.damageTakenRageFactor is ForeverDamageTakenRageFactor unless DASH_ASSUME warr_dt_rage_k sets it
	return reportSwitches.damageTakenRageFactor * (1 - foreverDamageTakenRageArmor(attackerLevel)) * damage / foreverRageConversion(attackerLevel)
}

// ForeverManaAttackerRageFactor is the share of the Rage a hit taken gives when the attacker uses
// mana (ForeverDamageTakenRage).
const ForeverManaAttackerRageFactor = 0.57

// isForeverMeleeAuto says whether a hit taken is a Physical melee auto attack, the one kind of hit
// whose Rage reads the damage before our armor (ForeverDamageTakenRage).
func isForeverMeleeAuto(spell *Spell, periodic bool) bool {
	return !periodic && spell.SpellSchool.Matches(SpellSchoolPhysical) && spell.ProcMask.Matches(ProcMaskMeleeWhiteHit)
}

// isForeverPhysicalSpecial says whether a hit taken is a Physical direct hit other than a melee
// auto attack: a mob's special, Shoot or Throw.
func isForeverPhysicalSpecial(spell *Spell, periodic bool) bool {
	return !periodic && spell.SpellSchool.Matches(SpellSchoolPhysical) && !spell.ProcMask.Matches(ProcMaskMeleeWhiteHit)
}

// ForeverSpellDamageTakenRageMultiplier is what a hit taken that isn't a Physical melee auto attack
// gives over one that is (wowsims/forever EV-0052 and EV-0118, ForeverDamageTakenRage).
const ForeverSpellDamageTakenRageMultiplier = 2.0

// ForeverDamageTakenRageFactor is the 2.5 of ForeverDamageTakenRage (report assumption
// warr_dt_rage_k).
const ForeverDamageTakenRageFactor = 2.5

// The armor ForeverDamageTakenRage assumes, by the attacker's level, as wowsims/forever measured it
// on warriors' and bears' logs of melee hits from Rage-using mobs: 21.8% up to 38 and 23.9% at 42
// (EV-0048: k 1.956 on the pooled hits up to 38, 1.903 at 42), 31% at 44 and 36% at 46 (EV-0048),
// .377 at 47 (EV-0034: .377, .381 and .379 at 47 to 49 on about 300 pairs each), 38% at 50 and .381
// at 55 (EV-0035: .369 to .382 at 50 to 55), 38% at 59 (EV-0050: k 1.544 to 1.559 at 55 to 59) and
// 38% at 63 ([logs: Forever] Warcraft Logs' Rage readings of warrior and bear tanks on the level 63
// Hyjal bosses: 0.381 ± 0.003 pooled over 634 hits, melee autos 0.376 and the rest 0.387 for the
// warriors, findings/TB3.md; wowsims/forever's de550b7df9 had 40%, the top of the notes' "20% to 40%
// range, varying by level", with no log from 60 to 63). Levels in between interpolate.
var foreverDamageTakenRageArmorRows = []struct {
	level     int32
	reduction float64
}{
	{38, 0.218},
	{42, 0.239},
	{44, 0.31},
	{46, 0.36},
	{47, 0.377},
	{50, 0.38},
	{55, 0.381},
	{59, 0.38},
	{63, 0.38},
}

func foreverDamageTakenRageArmor(attackerLevel int32) float64 {
	rows := foreverDamageTakenRageArmorRows
	if attackerLevel <= rows[0].level {
		return rows[0].reduction
	}
	for i := 1; i < len(rows); i++ {
		if attackerLevel <= rows[i].level {
			lo, hi := rows[i-1], rows[i]
			return lo.reduction + (hi.reduction-lo.reduction)*float64(attackerLevel-lo.level)/float64(hi.level-lo.level)
		}
	}
	return rows[len(rows)-1].reduction
}

// foreverRageConversion is the Rage conversion ForeverDamageTakenRage was fitted with: Classic's
// level 45 and up formula at every level.
func foreverRageConversion(level int32) float64 {
	l := float64(level)
	return 0.0091107836*l*l + 3.225598133*l + 4.2652911
}

// foreverRageDamage is the damage ForeverDamageTakenRage counts for a hit.
func foreverRageDamage(spell *Spell, result *SpellResult, periodic bool) float64 {
	if result.AttackerDamage <= 0 {
		// A result built by hand rather than by CalcDamage has no attacker damage: count what
		// landed, and for a melee auto what landed before our armor, which already carries its crit.
		if !isForeverMeleeAuto(spell, periodic) || result.ResistanceMultiplier <= 0 {
			return result.Damage
		}
		return result.Damage / result.ResistanceMultiplier
	}
	attackTable := spell.Unit.AttackTables[result.Target.UnitIndex][spell.CastType]
	if !isForeverMeleeAuto(spell, periodic) {
		// Any other hit or tick: the damage that landed, before absorbs, with our modifiers that
		// don't count taken out again.
		targetMultiplier := spell.TargetDamageMultiplier(attackTable, periodic)
		if targetMultiplier <= 0 {
			return 0
		}
		return result.PreAbsorbDamage / targetMultiplier * foreverRageModifier(spell, result, attackTable, periodic)
	}
	damage := result.AttackerDamage
	if result.DidCrit() && spell.DefenseType != DefenseTypeNone {
		damage *= spell.CritMultiplier(attackTable)
	} else if result.DidCrush() {
		damage *= 1.5
	}
	return damage * foreverRageModifier(spell, result, attackTable, periodic)
}

// foreverRageModifier is the part of our damage taken modifiers that counts toward the Rage from
// a hit taken, by ForeverDamageTakenRageMods.
func foreverRageModifier(spell *Spell, result *SpellResult, attackTable *AttackTable, periodic bool) float64 {
	switch ForeverDamageTakenRageMods {
	case ForeverDamageTakenRageModsStance:
		if spell.Flags.Matches(SpellFlagIgnoreTargetModifiers) {
			return 1
		}
		return result.Target.PseudoStats.StanceDamageTakenMultiplier
	case ForeverDamageTakenRageModsAll:
		return spell.TargetDamageMultiplier(attackTable, periodic)
	case ForeverDamageTakenRageModsIncreases:
		return max(1, spell.TargetDamageMultiplier(attackTable, periodic))
	}
	return 1
}

// Which of our damage taken modifiers (stances, Shield Wall, Recklessness, talents) change the
// Rage a hit gives. All is the settled rule (ForeverDamageTakenRage); the others stay for tests.
const (
	// None: a defensive choice costs no Rage, and Recklessness or Berserker Stance add none (the
	// rule from 2026-10-23 to 2026-11-25).
	ForeverDamageTakenRageModsNone = 0
	// All: the damage after our modifiers, before armor and the block (the user's logs, build 1.60.1).
	ForeverDamageTakenRageModsAll = 1
	// Increases only: Recklessness and the like add Rage, reductions take none away.
	ForeverDamageTakenRageModsIncreases = 2
	// Stance only: Defensive Stance's 0.9 and Berserker Stance's 1.1 (the rule from 2026-11-25 to
	// 2026-12-09).
	ForeverDamageTakenRageModsStance = 3
)

var ForeverDamageTakenRageMods = ForeverDamageTakenRageModsAll

func GetRageConversion(attacker_level int32) float64 {
	if attacker_level == 25 {
		return 82.25 // Tested
	} else if attacker_level == 40 {
		return 140.5 // Tested
	} else if attacker_level < 45 {
		// Poor fit, but better then current formula below 45
		return 0.0215*float64(attacker_level*attacker_level) + 2.66*float64(attacker_level) + 0.89
	} else {
		// Rage conversion is adjusted according to target stats (https://web.archive.org/web/20201118213002/https://blue.mmo-champion.com/topic/18325-the-new-rage-formula-by-kalgan/)\
		// So this is probably only the base value formula and will be slightly wrong for most target
		return 0.0091107836*float64(attacker_level*attacker_level) + 3.225598133*float64(attacker_level) + 4.2652911
	}
}

func (unit *Unit) EnableRageBar(options RageBarOptions) {
	rageFromDamageTakenMetrics := unit.NewRageMetrics(ActionID{OtherID: proto.OtherAction_OtherActionDamageTaken})
	rageConversion := GetRageConversion(unit.Level)

	unit.SetCurrentPowerBar(RageBar)
	unit.RegisterAura(Aura{
		Label:    "RageBar",
		Duration: NeverExpires,
		OnInit: func(aura *Aura, sim *Simulation) {
			// Initialize resource metrics for rage gain for auto attacks here to make sure tag is correct.
			// Extra attacks change the tag from 1 to 3 for mh hits.
			mhSpell := unit.AutoAttacks.MHAuto()
			if mhSpell != nil {
				mhSpell.ResourceMetrics = unit.NewRageMetrics(mhSpell.ActionID)
			}
			ohSpell := unit.AutoAttacks.OHAuto()
			if ohSpell != nil {
				ohSpell.ResourceMetrics = unit.NewRageMetrics(ohSpell.ActionID)
			}
		},
		OnReset: func(aura *Aura, sim *Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if unit.GetCurrentPowerBar() != RageBar {
				return
			}
			if result.Outcome.Matches(OutcomeMiss) {
				return
			}
			if spell.ProcMask != ProcMaskMeleeMHAuto && spell.ProcMask != ProcMaskMeleeOHAuto {
				return
			}

			var generatedRage float64
			if unit.rageBar.normalizedDealt {
				generatedRage = unit.foreverWhiteHitRage(spell, result)
				if generatedRage <= 0 {
					return
				}
			} else {
				damage := result.Damage
				if result.Outcome.Matches(OutcomeDodge | OutcomeParry) {
					// Rage is still generated for dodges/parries, based on the damage it WOULD have done.
					damage = result.PreOutcomeDamage
				}

				generatedRage = damage * 7.5 / rageConversion
				generatedRage *= unit.rageBar.damageDealtMultiplier
				if spell.ProcMask == ProcMaskMeleeOHAuto {
					generatedRage *= unit.rageBar.offHandDealtMultiplier
				}
				if result.Outcome.Matches(OutcomeCrit) {
					generatedRage *= unit.rageBar.critDealtMultiplier
				}
			}
			generatedRage += unit.rageBar.flatDamageDealtBonusRage

			var metrics *ResourceMetrics
			if spell.Cost != nil {
				metrics = spell.Cost.SpellCostFunctions.(*RageCost).ResourceMetrics
			} else {
				// Seems like only auto attacks are using this. See OnInit handler of this aura.
				if spell.ResourceMetrics == nil {
					panic(fmt.Sprintf("Spell ResourceMetrics are nil for spell %v", spell.ActionID))
				}
				metrics = spell.ResourceMetrics
			}
			unit.rageBar.addRage(sim, generatedRage, metrics, false)
		},
		OnSpellHitTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if unit.GetCurrentPowerBar() != RageBar {
				return
			}
			var generatedRage float64
			if sim.IsForever() {
				generatedRage = ForeverDamageTakenRage(spell, result, false)
			} else {
				generatedRage = result.Damage * 2.5 / GetRageConversion(spell.Unit.Level)
			}
			generatedRage *= unit.rageBar.damageTakenMultiplier
			generatedRage += unit.rageBar.flatDamageTakenBonusRage
			unit.rageBar.addRage(sim, generatedRage, rageFromDamageTakenMetrics, false)
		},
		// Under Forever a periodic tick taken gives Rage like a direct hit (wowsims/forever
		// 5ac4ffbcb6); Classic's ticks give none.
		OnPeriodicDamageTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if unit.GetCurrentPowerBar() != RageBar || !sim.IsForever() {
				return
			}
			generatedRage := ForeverDamageTakenRage(spell, result, true) * unit.rageBar.damageTakenMultiplier
			if generatedRage > 0 {
				unit.rageBar.addRage(sim, generatedRage, rageFromDamageTakenMetrics, false)
			}
		},
	})

	// Not a real spell, just holds metrics from rage gain threat.
	rageGainSpell := unit.RegisterSpell(SpellConfig{
		ActionID: ActionID{OtherID: proto.OtherAction_OtherActionRageGain},
	})

	unit.rageBar = rageBar{
		unit:                   unit,
		damageDealtMultiplier:  options.DamageDealtMultiplier,
		damageTakenMultiplier:  options.DamageTakenMultiplier,
		offHandDealtMultiplier: 1,
		critDealtMultiplier:    1,
		startingRage:           max(0, min(options.StartingRage, MaxRage)),
		maxRage:                MaxRage,
		rageGainSpell:          rageGainSpell,
		RageRefundMetrics:      unit.NewRageMetrics(ActionID{OtherID: proto.OtherAction_OtherActionRefund}),
	}
	unit.rageBar.RageRefundMetrics.NoThreat = true
}

func (unit *Unit) HasRageBar() bool {
	return unit.rageBar.unit != nil
}

func (unit *Unit) AddDamageDealtRageMultiplier(multi float64) {
	unit.rageBar.damageDealtMultiplier *= multi
}

func (unit *Unit) AddOffHandDealtRageMultiplier(multi float64) {
	unit.rageBar.offHandDealtMultiplier *= multi
}

// Forever gives Rage users more Rage from a critical auto attack (Kaivax's 2 October post,
// https://us.forums.blizzard.com/en/wow/t/2369360; an assumption until the beta test in
// orchestration/followups.md, "Rage needs a beta test") (the 1 October development
// notes: 100% more for warriors).
func (unit *Unit) AddCritDealtRageMultiplier(multi float64) {
	unit.rageBar.critDealtMultiplier *= multi
}

// EnableForeverNormalizedRage switches Rage from dealing damage to Forever's normalized Rage (see
// ForeverNormalizedRage). Rage from taking damage follows Forever's rule for any Rage bar under
// the Forever ruleset (ForeverDamageTakenRage).
func (unit *Unit) EnableForeverNormalizedRage() {
	if unit.Env.IsForever() {
		unit.rageBar.normalizedDealt = true
	}
}

func (unit *Unit) AddMaxRage(amount float64) {
	unit.rageBar.maxRage += amount
}

func (unit *Unit) AddDamageTakenRageMultiplier(multi float64) {
	unit.rageBar.damageTakenMultiplier *= multi
}

func (unit *Unit) AddDamageDealtRageBonus(bonus float64) {
	unit.rageBar.flatDamageDealtBonusRage += bonus
}

func (unit *Unit) AddDamageTakenRageBonus(bonus float64) {
	unit.rageBar.flatDamageTakenBonusRage += bonus
}

func (rb *rageBar) CurrentRage() float64 {
	return rb.currentRage
}

func (rb *rageBar) AddRage(sim *Simulation, amount float64, metrics *ResourceMetrics) {
	rb.addRage(sim, amount, metrics, !metrics.NoThreat)
}

// addRage adds Rage. Under Forever a gain that makes threat books it at once (foreverRageGainThreat);
// Rage from hits dealt or taken and from refunds makes none.
func (rb *rageBar) addRage(sim *Simulation, amount float64, metrics *ResourceMetrics, threat bool) {
	if amount < 0 {
		panic("Trying to add negative rage!")
	}

	newRage := min(rb.currentRage+amount, rb.maxRage)
	metrics.AddEvent(amount, newRage-rb.currentRage)

	if gain := newRage - rb.currentRage; gain > 0 && threat && sim.IsForever() {
		rb.foreverRageGainThreat(sim, gain, metrics)
	}

	if sim.Log != nil {
		rb.unit.Log(sim, "Gained %0.3f rage from %s (%0.3f --> %0.3f).", amount, metrics.ActionID, rb.currentRage, newRage)
	}

	rb.currentRage = newRage
	if !sim.Options.Interactive {
		rb.unit.Rotation.DoNextAction(sim)
	}
	StartDelayedAction(sim, DelayedActionOptions{
		DoAt: sim.CurrentTime + time.Millisecond*1,
		OnAction: func(sim *Simulation) {
			rb.unit.OnRageChange(sim, metrics)
		},
	})

}

func (rb *rageBar) SpendRage(sim *Simulation, amount float64, metrics *ResourceMetrics) {
	if amount < 0 {
		panic("Trying to spend negative rage!")
	}

	newRage := rb.currentRage - amount
	metrics.AddEvent(-amount, -amount)

	if sim.Log != nil {
		rb.unit.Log(sim, "Spent %0.3f rage from %s (%0.3f --> %0.3f).", amount, metrics.ActionID, rb.currentRage, newRage)
	}

	rb.currentRage = newRage

	rb.unit.OnRageChange(sim, metrics)
}

func (rb *rageBar) reset(_ *Simulation) {
	if rb.unit == nil {
		return
	}

	rb.currentRage = rb.startingRage
}

// foreverRageGainThreat books a Rage gain's threat under Forever: 5 threat a Rage, times the unit's
// threat multiplier at the time (a warrior's stance and Defiance), split between the targets in
// combat at the time. wowsims/forever 913a5bcf69 and c48ea6cea3 have it from the owner's in-game
// threat measurements; Classic gives 5 a Rage to every target, with no multiplier, at the end of the
// iteration (doneIteration).
//
// EV-0044: Rage gained before the pull makes no threat. EV-0043, EV-0044, EV-0045, EV-0174 and
// EV-0035: a source marked UnscaledThreat (Bloodrage's instant Rage, Shield Specialization, Master
// of Defense, Unbridled Wrath, Blood Frenzy) makes 5 a Rage without the multiplier; Bloodrage's
// ticks read 5 x stance x Defiance (10.8 a Rage in Defensive Stance with Defiance 3).
func (rb *rageBar) foreverRageGainThreat(sim *Simulation, gain float64, metrics *ResourceMetrics) {
	if sim.CurrentTime < 0 {
		return
	}
	targets := sim.Encounter.ActiveTargetUnits
	if len(targets) == 0 {
		return
	}
	threat := gain * ThreatPerRageGained / float64(len(targets))
	if !metrics.UnscaledThreat {
		threat *= rb.unit.PseudoStats.ThreatMultiplier
	}
	for _, target := range targets {
		rb.rageGainSpell.SpellMetrics()[target.UnitIndex].TotalThreat += threat
		rb.unit.watchThreat(sim, target, threat)
	}
	rb.rageGainSpell.SpellMetrics()[0].Casts++
}

func (rb *rageBar) doneIteration(sim *Simulation) {
	if rb.unit == nil || sim.IsForever() {
		return
	}

	rageGainSpell := rb.rageGainSpell

	for _, resourceMetrics := range rb.unit.Metrics.resources {
		if resourceMetrics.Type != proto.ResourceType_ResourceTypeRage {
			continue
		}
		if resourceMetrics.ActionID.SameActionIgnoreTag(ActionID{OtherID: proto.OtherAction_OtherActionDamageTaken}) {
			continue
		}
		if resourceMetrics.ActionID.SameActionIgnoreTag(ActionID{OtherID: proto.OtherAction_OtherActionRefund}) {
			continue
		}
		if resourceMetrics.ActualGainForCurrentIteration() <= 0 {
			continue
		}

		// Need to exclude rage gained from white hits. Rather than have a manual list of all IDs that would
		// apply here (autos, WF attack, sword spec procs, etc), just check if the effect caused any damage.
		sourceSpell := rb.unit.GetSpell(resourceMetrics.ActionID)
		if sourceSpell != nil && sourceSpell.SpellMetrics()[0].TotalDamage > 0 {
			continue
		}

		rageGainSpell.SpellMetrics()[0].Casts += resourceMetrics.EventsForCurrentIteration()
		rageGainSpell.ApplyAOEThreatIgnoreMultipliers(resourceMetrics.ActualGainForCurrentIteration() * ThreatPerRageGained)
	}
}

type RageCostOptions struct {
	Cost float64

	Refund        float64
	RefundMetrics *ResourceMetrics // Optional, will default to unit.RageRefundMetrics if not supplied.
}
type RageCost struct {
	Refund          float64 // The share of the cost a miss refunds.
	refundBase      float64 // The base cost Classic refunds that share of.
	RefundMetrics   *ResourceMetrics
	ResourceMetrics *ResourceMetrics
}

func newRageCost(spell *Spell, options RageCostOptions) *SpellCost {
	if options.Refund > 0 && options.RefundMetrics == nil {
		options.RefundMetrics = spell.Unit.RageRefundMetrics
	}

	return &SpellCost{
		spell:      spell,
		BaseCost:   options.Cost,
		Multiplier: 100,
		Factor:     1,
		SpellCostFunctions: &RageCost{
			Refund:          options.Refund,
			refundBase:      options.Cost,
			RefundMetrics:   options.RefundMetrics,
			ResourceMetrics: spell.Unit.NewRageMetrics(spell.ActionID),
		},
	}
}

func (rc *RageCost) CostType() CostType {
	return CostTypeRage
}

func (rc *RageCost) MeetsRequirement(_ *Simulation, spell *Spell) bool {
	spell.CurCast.Cost = spell.Cost.GetCurrentCost()
	return spell.Unit.CurrentRage() >= spell.CurCast.Cost
}
func (rc *RageCost) CostFailureReason(sim *Simulation, spell *Spell) string {
	return fmt.Sprintf("not enough rage (Current Rage = %0.03f, Rage Cost = %0.03f)", spell.Unit.CurrentRage(), spell.CurCast.Cost)
}
func (rc *RageCost) SpendCost(sim *Simulation, spell *Spell) {
	if spell.CurCast.Cost > 0 {
		spell.Unit.SpendRage(sim, spell.CurCast.Cost, rc.ResourceMetrics)
	}
}

// Under Forever a miss refunds its share of the rage the cast paid, after talents and other cost
// modifiers, as energy and focus do (wowsims/forever: Refund * CurCast.Cost, only when above 0).
func (rc *RageCost) IssueRefund(sim *Simulation, spell *Spell) {
	refund := rc.Refund * rc.refundBase
	if sim.IsForever() {
		refund = rc.Refund * spell.CurCast.Cost
	}
	if refund > 0 {
		spell.Unit.rageBar.addRage(sim, refund, rc.RefundMetrics, false)
	}
}

func (unit *Unit) MultiplyMaxRage(multiplier float64) {
	unit.rageBar.maxRage *= multiplier
}
