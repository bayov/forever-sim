package druid

import (
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/stats"
)

// The Forever talents (client 1.60.1.70338, wago.tools TraitDefinitionEffectPoints for the
// value of every rank; the trees of build 70707 with the launch realms' 2026-10-30 hotfix rows,
// tools/forever_talents/client/druid.json). Each spell modifier names the spells it touches by class mask, and
// those are the spells listed with it here.
func (druid *Druid) ApplyTalents() {
	// Balance
	druid.registerMoonkinFormSpell()
	druid.applyOmenOfClarity()
	druid.applyStarlightWrath()
	druid.applyGenesis()
	druid.applyMoonglow()
	druid.applySubtlety()
	druid.applyMoonAndStars()
	druid.applyVengeance()
	druid.applyNaturesGrace()
	druid.applyEclipse()

	// Nature's Majesty: 2% crit a point with spells and attacks.
	druid.AddStats(stats.Stats{
		stats.MeleeCrit: 2 * float64(druid.Talents.NaturesMajesty) * core.CritRatingPerCritChance,
		stats.SpellCrit: 2 * float64(druid.Talents.NaturesMajesty) * core.SpellCritRatingPerCritChance,
	})
	// Nature's Reach: 2% hit a point with spells and attacks.
	druid.AddStats(stats.Stats{
		stats.MeleeHit: 2 * float64(druid.Talents.NaturesReach) * core.MeleeHitRatingPerHitChance,
		stats.SpellHit: 2 * float64(druid.Talents.NaturesReach) * core.SpellHitRatingPerHitChance,
	})
	// Dreamstate (408258), on Moonfury's square since hotfix push 114344, gives the druid a share of
	// an Innervate cast on someone else (innervate.go). Moonfury's 2% a point Arcane and Nature damage
	// went with it; Moonkin Form carries 10% now (forms.go).

	// Feral
	druid.applySavageFury()
	druid.applyBloodFrenzy()
	druid.applyNaturalInstinct()

	// Heart of the Wild: 2% Intellect a point (its Cat Form Strength is in forms.go).
	if druid.Talents.HeartOfTheWild > 0 {
		druid.MultiplyStat(stats.Intellect, 1+0.02*float64(druid.Talents.HeartOfTheWild))
	}
	// Natural Reaction: 1% dodge a point, 2% under Forever (Blizzard 2026-12-04 class tuning
	// (t/2438971), live Dec 7: 2/4/6/8/10%, was 1/2/3/4/5%). Its Rage on a dodge is a bear's.
	naturalReactionDodge := core.TernaryFloat64(druid.Env.IsForever(), naturalReactionDodgeDec7, 1)
	druid.AddStat(stats.Dodge, naturalReactionDodge*float64(druid.Talents.NaturalReaction)*core.DodgeRatingPerDodgeChance)
	// Thick Hide: 1 base armor a level a point in the forms. The defense skill part (1 a point of
	// Defense a talent point under Forever from Dec 7, 0.67 before) is a tank's, and the form armor
	// multipliers are left out. The bear's, scaled by its form, is
	// in bear.go.
	if druid.Talents.ThickHide > 0 && druid.StartingForm.Matches(Cat|Moonkin) {
		druid.AddStat(stats.Armor, float64(druid.Talents.ThickHide)*float64(druid.Level))
	}

	// Restoration
	druid.applyFuror()

	// Naturalist: 2% a point more damage of every school (1% before the launch realms' 2026-10-30
	// hotfix, which doubled its TraitDefinitionEffectPoints curve 85363; its cast time cut now covers
	// Wild Growth too, a heal the sim doesn't cast). Heart of the Wild and Furor swapped trees in the
	// same hotfix, with their values unchanged.
	druid.PseudoStats.DamageDealtMultiplier *= 1 + 0.02*float64(druid.Talents.Naturalist)
	// Reflection: 17, 33 or 50% of mana regeneration goes on while casting.
	druid.PseudoStats.SpiritRegenRateCasting += []float64{0, 0.17, 0.33, 0.5}[druid.Talents.Reflection]
	// Living Spirit: 5% Spirit a point.
	if druid.Talents.LivingSpirit > 0 {
		druid.MultiplyStat(stats.Spirit, 1+0.05*float64(druid.Talents.LivingSpirit))
	}
}

// Spells whose rank list is kept per rank. Moonfire's list holds only the ranks the level
// knows, the others hold nil for the rest.
// naturalReactionDodgeDec7 is Natural Reaction's dodge a point under Forever: Blizzard 2026-12-04
// class tuning (t/2438971), live Dec 7.
const naturalReactionDodgeDec7 = 2.0

func (druid *Druid) balanceSpells(lists ...[]*DruidSpell) []*DruidSpell {
	return core.FilterSlice(core.Flatten(lists), func(spell *DruidSpell) bool { return spell != nil })
}

// Wrath, Moonfire, Starfire, Insect Swarm and Hurricane, the damage spells most Balance
// modifiers name.
func (druid *Druid) damageSpells() []*DruidSpell {
	return druid.balanceSpells(druid.Wrath, druid.Moonfire, druid.Starfire, druid.InsectSwarm, druid.Hurricane)
}

// addPercentMod puts one of the client's percent damage rows (SPELLMOD_DAMAGE or SPELLMOD_DOT,
// 0.1 for 10%) on a spell's multiplier. Under Forever each row is its own factor (user ruling
// 2026-10-23 on wowsims/forever fef2bcaebd and 810101380a; user ruling 2026-12-27 for the druid's,
// from the 2026-12-26 comparison), so Moon and Stars 2 and Genesis 5 make Moonfire's ticks 1.1 x 1.1
// = 1.21, not 1.20. Elsewhere the rows add, as they did under Forever before 2026-12-27.
func (druid *Druid) addPercentMod(multiplier *float64, bonus float64) {
	if druid.Env.IsForever() {
		*multiplier *= 1 + bonus
	} else {
		*multiplier += bonus
	}
}

func (druid *Druid) onInit(label string, apply func()) {
	druid.RegisterAura(core.Aura{
		Label: label,
		OnInit: func(aura *core.Aura, sim *core.Simulation) {
			apply()
		},
	})
}

// Starlight Wrath (16814, Improved Wrath before hotfix push 114344): 0.1 sec a point off the cast of
// Wrath and Starfire, and 10% a point off Wrath's cost. The push widens the cast time row 695185
// (aura 107, misc 10, -100 a point) from Wrath's class mask 1 to 5, Wrath and Starfire (wago.tools
// hotfixes, build 71139); the cost row 1338352 keeps Wrath alone.
func (druid *Druid) applyStarlightWrath() {
	points := druid.Talents.StarlightWrath
	if points == 0 {
		return
	}
	druid.onInit("Starlight Wrath", func() {
		cut := time.Millisecond * 100 * time.Duration(points)
		for _, spell := range druid.balanceSpells(druid.Wrath) {
			spell.DefaultCast.CastTime -= cut
			spell.Cost.Factor *= 1 - 0.1*float64(points)
		}
		for _, spell := range druid.balanceSpells(druid.Starfire) {
			spell.DefaultCast.CastTime -= cut
		}
	})
}

// Genesis: 2% a point more periodic damage from Moonfire, Insect Swarm, Rake and Rip, and 2% a point
// more damage from Hurricane (its healing over time, on Tranquility and on Swiftmend is
// genesisHealingMultiplier in healing.go). 1% a point before the launch realms' 2026-10-30 hotfix
// doubled its TraitDefinitionEffectPoints curves (85325, 97153; wago.tools hotfixes, region 91,
// build 70707). Hurricane since server push 114405 (2026-11-25): SpellEffect 1291838, the modifier on
// all of the spell, EffectSpellClassMask_0 0 → 4194304 (Hurricane 16914).
func (druid *Druid) applyGenesis() {
	points := druid.Talents.Genesis
	if points == 0 {
		return
	}
	druid.onInit("Genesis", func() {
		spells := druid.balanceSpells(druid.Moonfire, druid.InsectSwarm, []*DruidSpell{druid.Rake, druid.Rip})
		for _, spell := range spells {
			druid.addPercentMod(&spell.PeriodicDamageMultiplierAdditive, 0.02*float64(points))
		}
		for _, spell := range druid.balanceSpells(druid.Hurricane) {
			druid.addPercentMod(&spell.DamageMultiplierAdditive, 0.02*float64(points))
		}
	})
}

// Subtlety under Forever: 10% a point less threat from our Nature and Arcane spells (client
// 1.60.1.70630, spell 17118). Earlier clients had it on healing threat.
func (druid *Druid) applySubtlety() {
	if druid.Talents.Subtlety == 0 || !druid.Env.IsForever() {
		return
	}
	threatMultiplier := 1 - 0.1*float64(druid.Talents.Subtlety)
	druid.OnSpellRegistered(func(spell *core.Spell) {
		if spell.SpellSchool.Matches(core.SpellSchoolNature | core.SpellSchoolArcane) {
			spell.ThreatMultiplier *= threatMultiplier
		}
	})
}

// Moonglow: 8, 17 or 25% off the cost of the damage spells. The client's cost modifiers
// multiply each other (shaman_audit.md 8.1), so it multiplies with Improved Wrath.
func (druid *Druid) applyMoonglow() {
	points := druid.Talents.Moonglow
	if points == 0 {
		return
	}
	factor := 1 - []float64{0, 0.08, 0.17, 0.25}[points]
	druid.onInit("Moonglow", func() {
		for _, spell := range druid.damageSpells() {
			spell.Cost.Factor *= factor
		}
	})
}

// Moon and Stars (16821, Improved Moonfire before hotfix push 114344): 5% a point more crit chance,
// hit damage and periodic damage on Moonfire, and since the push a 50% chance a point that a hit
// taken doesn't push back Starfire (row 1375503: aura 108, misc 9, Starfire's class mask 4). It adds
// to Nature's Focus's chance. Its damage rows multiply with Genesis's under Forever (addPercentMod).
func (druid *Druid) applyMoonAndStars() {
	points := float64(druid.Talents.MoonAndStars)
	if points == 0 {
		return
	}
	druid.onInit("Moon and Stars", func() {
		for _, spell := range druid.balanceSpells(druid.Moonfire) {
			spell.BonusCritRating += 5 * points * core.SpellCritRatingPerCritChance
			druid.addPercentMod(&spell.ImpactDamageMultiplierAdditive, 0.05*points)
			druid.addPercentMod(&spell.PeriodicDamageMultiplierAdditive, 0.05*points)
		}
		for _, spell := range druid.balanceSpells(druid.Starfire) {
			spell.PushbackReduction = min(1, spell.PushbackReduction+0.5*points)
		}
	})
}

// Vengeance: 20% a point more crit damage bonus on the Arcane and Nature damage spells.
func (druid *Druid) applyVengeance() {
	points := float64(druid.Talents.Vengeance)
	if points == 0 {
		return
	}
	druid.onInit("Vengeance", func() {
		for _, spell := range druid.damageSpells() {
			spell.CritDamageBonus += 0.2 * points
		}
	})
}

// Improved Starfire: since hotfix push 114344 2 ranks and only an 8 or 15% chance to stun, which
// does nothing to a boss. The push turns its cast time row 695079 into a dummy (aura 107 -> 4), which
// Starlight Wrath took over.

// Nature's Grace under Forever (16880, 16886): a spell crit that is not periodic gives 10%
// cast speed and 10% off the global cooldown of the Balance spells for 3 sec. 1.12 took 0.5
// sec off the next cast instead.
//
// Under Forever the crit's damage grants it, so a Wrath's at impact, and the buff comes a spell
// batch later. A cast's time is fixed when it starts, so the cast queued at the crit's instant,
// as the one behind a Starfire is, is not hasted (wowsims/forever e003c2dca9: a Forever combat log
// of 409 Wrath and 123 Starfire casts shows the buff 0-33 ms after the crit's damage). Outside
// Forever a Wrath crit grants it at once when the cast finishes.
func (druid *Druid) applyNaturesGrace() {
	if !druid.Talents.NaturesGrace {
		return
	}

	var affectedSpells []*DruidSpell
	gcdCut := core.GCDDefault / 10
	druid.NaturesGraceProcAura = druid.RegisterAura(core.Aura{
		Label:    "Natures Grace Proc",
		ActionID: core.ActionID{SpellID: 16886},
		Duration: time.Second * 3,
		OnInit: func(aura *core.Aura, sim *core.Simulation) {
			// The global cooldown cut's class mask (16886) names the heals too.
			affectedSpells = append(druid.damageSpells(), druid.healSpells()...)
		},
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			if druid.Env.IsForever() {
				druid.AddCastSpeedNotStack(1.1) // aura 65, which doesn't stack
			} else {
				druid.MultiplyCastSpeed(1.1)
			}
			for _, spell := range affectedSpells {
				spell.DefaultCast.GCD -= gcdCut
			}
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			if druid.Env.IsForever() {
				druid.RemoveCastSpeedNotStack(1.1)
			} else {
				druid.MultiplyCastSpeed(1 / 1.1)
			}
			for _, spell := range affectedSpells {
				spell.DefaultCast.GCD += gcdCut
			}
		},
	})

	onCrit := func(sim *core.Simulation, spell *core.Spell) {
		if !sim.IsForever() {
			// Spells with travel times have their own implementation because the proc occurs as the cast finishes
			if spell.MissileSpeed == 0 {
				druid.NaturesGraceProcAura.Activate(sim)
			}
			return
		}
		core.StartDelayedAction(sim, core.DelayedActionOptions{
			DoAt:     sim.CurrentTime + core.SpellBatchWindow,
			Priority: core.ActionPriorityDOT,
			OnAction: func(sim *core.Simulation) {
				druid.NaturesGraceProcAura.Activate(sim)
			},
		})
	}

	core.MakePermanent(druid.RegisterAura(core.Aura{
		Label: "Natures Grace",
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if spell.ProcMask.Matches(core.ProcMaskSpellDamage) && result.DidCrit() {
				onCrit(sim, spell)
			}
		},
		// Its proc flags take in helpful spells too (16880: 0x4000 and 0x10000), so a heal's crit
		// grants it. A HoT's tick is periodic and doesn't.
		OnHealDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if spell.ProcMask.Matches(core.ProcMaskSpellHealing) && result.DidCrit() {
				onCrit(sim, spell)
			}
		},
	}))
}

// Eclipse (408248, 408255): each Wrath that lands gives 2 charges, at most 4, for 15 sec.
// Each charge takes 0.17, 0.33 or 0.5 sec off one Starfire's cast. Under Forever the charges come
// when the Wrath is cast, from its hit roll, not when the bolt lands (user ruling 2026-12-23,
// Forever's Warcraft Logs: 95 of 95 landed Wraths with over 150 ms of travel put the buff up
// within 60 ms of the cast, 8 of 8 misses gave none, and the raw logs show 339 at the cast only
// and 0 at the impact only, where Nature's Grace in the same fights waits for the impact; as
// wowsims/forever has it). Before, the sim gave them when the Wrath landed (its proc flag is a
// magic damage hit), so a Starfire begun while a Wrath flew kept its full cast. Since hotfix push 114344 it
// also gives Wrath 7, 13 or 20% crit at all times (its new effect 4, row 1375522: aura 107, misc 7,
// Wrath's class mask 1).
func (druid *Druid) applyEclipse() {
	points := druid.Talents.Eclipse
	if points == 0 {
		return
	}
	cut := time.Millisecond * time.Duration([]int{0, 170, 330, 500}[points])
	wrathCrit := []float64{0, 7, 13, 20}[points]
	druid.onInit("Eclipse Wrath Crit", func() {
		for _, spell := range druid.balanceSpells(druid.Wrath) {
			spell.BonusCritRating += wrathCrit * core.SpellCritRatingPerCritChance
		}
	})

	var starfires []*DruidSpell
	druid.EclipseAura = druid.RegisterAura(core.Aura{
		Label:     "Eclipse",
		ActionID:  core.ActionID{SpellID: 408255},
		Duration:  time.Second * 15,
		MaxStacks: 4,
		OnInit: func(aura *core.Aura, sim *core.Simulation) {
			starfires = druid.balanceSpells(druid.Starfire)
		},
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			for _, spell := range starfires {
				spell.DefaultCast.CastTime -= cut
			}
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			for _, spell := range starfires {
				spell.DefaultCast.CastTime += cut
			}
		},
		OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
			// A charge goes with the Starfire it made shorter. One that started before the
			// charges came (outside Forever, a Wrath landing mid-cast) keeps them for the next.
			if spell.SpellCode == SpellCode_DruidStarfire && sim.CurrentTime-spell.CurCast.CastTime >= aura.StartedAt() {
				aura.RemoveStack(sim)
			}
		},
	})

	// Under Forever Wrath's cast gives them (newWrathSpellConfig).
	if druid.Env.IsForever() {
		return
	}
	core.MakePermanent(druid.RegisterAura(core.Aura{
		Label: "Eclipse Trigger",
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if spell.SpellCode == SpellCode_DruidWrath && result.Landed() {
				druid.gainEclipseCharges(sim)
			}
		},
	}))
}

// gainEclipseCharges gives the 2 charges a Wrath that lands brings, at most 4.
func (druid *Druid) gainEclipseCharges(sim *core.Simulation) {
	druid.EclipseAura.Activate(sim)
	druid.EclipseAura.SetStacks(sim, min(druid.EclipseAura.MaxStacks, druid.EclipseAura.GetStacks()+2))
}

// Savage Fury: 5% a point more damage from Claw, Rake and Shred, and from Rake's bleed (two
// modifiers in the client, one for the hits and one for the periodic part). Under Forever the bleed's
// row multiplies with Genesis's (addPercentMod).
func (druid *Druid) applySavageFury() {
	points := float64(druid.Talents.SavageFury)
	if points == 0 {
		return
	}
	druid.onInit("Savage Fury", func() {
		for _, spell := range []*DruidSpell{druid.Claw, druid.Rake, druid.Shred, druid.Maul, druid.SwipeBear} {
			if spell != nil {
				druid.addPercentMod(&spell.ImpactDamageMultiplierAdditive, 0.05*points)
			}
		}
		if druid.Rake != nil {
			druid.addPercentMod(&druid.Rake.PeriodicDamageMultiplierAdditive, 0.05*points)
		}
	})
}

// Natural Instinct: 10% a point more crit damage bonus on the melee abilities (its healing
// part does nothing here). The modifier's class mask (1223242, word 0 0x839800) takes in Ravage
// (0x10000), and Rip through the bit it shares with Ferocious Bite (0x800000), so Rip's ticks,
// which crit under Forever, get it too. The bear's attacks too: Maul and Swipe (0x800), and in word
// 1 (0x540) Primal Bite (0x40) and Lacerate (0x100).
func (druid *Druid) applyNaturalInstinct() {
	points := float64(druid.Talents.NaturalInstinct)
	if points == 0 {
		return
	}
	druid.onInit("Natural Instinct", func() {
		for _, spell := range []*DruidSpell{druid.Claw, druid.Rake, druid.Shred, druid.Ravage, druid.FerociousBite, druid.Rip,
			druid.Maul, druid.SwipeBear, druid.PrimalBite, druid.Lacerate} {
			if spell != nil {
				spell.CritDamageBonus += 0.1 * points
			}
		}
	})
}

// Rend and Tear: 2% a point more damage (3% under Forever, from the November 2 development notes; the
// client tables still have 2%, and the talent tree shows 3% through notes/druid.json, see
// tuning_70753.go) from the melee abilities on a bleeding target. The
// effect is a dummy the server runs. The sim takes it as a multiplier on the hits of Claw,
// Shred, Ravage, Rake and Ferocious Bite and on the Rake and Rip ticks, not on white hits, while our
// Rake or Rip is up or the spec assumes another bleed on the target. The ticks are from a
// tester's table on wowsims/forever PR #149 (921f40098f): Rake and Rip ticks, Rake's hit and
// Claw rise by the talent's percent with a bleed on the target.
func (druid *Druid) RendAndTearMultiplier(target *core.Unit) float64 {
	if druid.Talents.RendAndTear == 0 {
		return 1
	}
	bleeding := druid.AssumeBleedActive ||
		(druid.Rake != nil && druid.Rake.Dot(target).IsActive()) ||
		(druid.Rip != nil && druid.Rip.Dot(target).IsActive()) ||
		(druid.Lacerate != nil && druid.Lacerate.Dot(target).IsActive())
	perPoint := core.TernaryFloat64(druid.Env.IsForever(), 0.03, 0.02)
	return core.TernaryFloat64(bleeding, 1+perPoint*float64(druid.Talents.RendAndTear), 1)
}

// Blood Frenzy under Forever (16958): a crit from a combo point builder has a 50% chance a
// point to give a second combo point (1.12's Blood Frenzy was a haste buff, this is 1.12's
// Primal Fury cat half).
func (druid *Druid) applyBloodFrenzy() {
	if druid.Talents.BloodFrenzy == 0 {
		return
	}

	procChance := 0.5 * float64(druid.Talents.BloodFrenzy)
	actionID := core.ActionID{SpellID: 16958}
	cpMetrics := druid.NewComboPointMetrics(actionID)

	core.MakePermanent(druid.RegisterAura(core.Aura{
		Label: "Blood Frenzy",
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if druid.InForm(Cat) &&
				result.Target == aura.Unit.CurrentTarget &&
				spell.Flags.Matches(SpellFlagBuilder) &&
				result.Outcome.Matches(core.OutcomeCrit) &&
				sim.Proc(procChance, "Blood Frenzy") {
				druid.AddComboPoints(sim, 1, result.Target, cpMetrics)
			}
		},
	}))
}

// We're using an aura so that the APL can know if the Druid has furor
func (druid *Druid) applyFuror() {
	if druid.Talents.Furor == 0 {
		return
	}

	spellID := []int32{0, 17056, 17058, 17059, 17060, 17061}[druid.Talents.Furor]

	druid.FurorAura = druid.RegisterAura(core.Aura{
		Label:    "Furor",
		ActionID: core.ActionID{SpellID: spellID},
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
	})
}

// Omen of Clarity is a baseline passive under Forever, learned at 20 (16864): spells and
// attacks give Clearcasting (16870), so the next damage or healing spell or ability other
// than Wrath costs nothing, with a 10 sec cooldown. Moonkin Form doubles the chance and
// halves the cooldown (its spell modifiers on Omen of Clarity, +100% chance and -50%).
//
// The client leaves the chance to the server. The sim keeps 1.12's 2 procs a minute on
// melee hits, and gives a spell that lands the same rate over its cast time,
// 2 * max(cast time, 1.5 sec) / 60 a cast, an instant at 1.5 sec as in wowsims/forever. Under
// Forever white hits and specials both roll at the swing speed, 1.0 sec in Cat Form:
// wowsims/forever (ca7b3ab462, af6df6c0e4, their issue #225) has rolling specials at the
// equipped weapon's speed, as 1.12 did, as "a game bug fixed in the next beta build". Outside
// Forever specials keep the weapon's speed.
func (druid *Druid) applyOmenOfClarity() {
	if druid.Level < 20 {
		return
	}

	var affectedSpells []*core.Spell
	druid.ClearcastingAura = druid.RegisterAura(core.Aura{
		Label:    "Clearcasting",
		ActionID: core.ActionID{SpellID: 16870},
		Duration: time.Second * 15,
		OnInit: func(aura *core.Aura, sim *core.Simulation) {
			affectedSpells = core.FilterSlice(druid.Spellbook, func(spell *core.Spell) bool {
				return spell.Flags.Matches(SpellFlagOmen) && spell.SpellCode != SpellCode_DruidWrath
			})
		},
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			for _, spell := range affectedSpells {
				spell.Cost.Multiplier -= 100
			}
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			for _, spell := range affectedSpells {
				spell.Cost.Multiplier += 100
			}
		},
		OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
			// OnCastComplete is called after OnSpellHitDealt / etc, so don't deactivate if it was just activated.
			if aura.RemainingDuration(sim) == aura.Duration {
				return
			}

			if !spell.Flags.Matches(SpellFlagOmen) || spell.SpellCode == SpellCode_DruidWrath || spell.DefaultCast.Cost <= 0 {
				return
			}
			if sim.CurrentTime-spell.CurCast.CastTime >= aura.StartedAt() {
				aura.Deactivate(sim)
				return
			}
			// A cast that started before the proc does not use it up. In the game it paid its
			// mana when it started; the sim charges at completion, when Clearcasting has made
			// it free, so charge the full cost here.
			if spell.CurCast.Cost == 0 && spell.Cost != nil {
				if manaCost, ok := spell.Cost.SpellCostFunctions.(*core.ManaCost); ok {
					spell.Cost.Multiplier += 100
					cost := spell.Cost.GetCurrentCost()
					spell.Cost.Multiplier -= 100
					druid.SpendMana(sim, min(cost, druid.CurrentMana()), manaCost.ResourceMetrics)
				}
			}
		},
	})

	ppmm := druid.AutoAttacks.NewPPMManager(2.0, core.ProcMaskMelee)
	druid.omenICD = core.Cooldown{
		Timer:    druid.NewTimer(),
		Duration: time.Second * 10,
	}
	icd := &druid.omenICD
	inMoonkin := func() bool { return druid.MoonkinFormAura != nil && druid.MoonkinFormAura.IsActive() }

	druid.RegisterAura(core.Aura{
		Label:    "Omen of Clarity",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() || !icd.IsReady(sim) {
				return
			}
			procced := false
			if spell.ProcMask.Matches(core.ProcMaskMelee) {
				if sim.IsForever() {
					procced = sim.Proc(2*druid.AutoAttacks.MH().SwingSpeed/60, "Omen of Clarity")
				} else {
					procced = ppmm.ProcWithWeaponSpecials(sim, spell.ProcMask, "Omen of Clarity")
				}
			} else if spell.ProcMask.Matches(core.ProcMaskSpellDamage) && druid.rollsOmenOnSpell(sim, spell) {
				chance := 2 * max(spell.DefaultCast.CastTime, core.GCDDefault).Seconds() / 60
				if inMoonkin() {
					chance *= 2
				}
				procced = sim.Proc(chance, "Omen of Clarity")
			}
			if procced {
				icd.Use(sim)
				if inMoonkin() {
					icd.Timer.Set(sim.CurrentTime + icd.Duration/2)
				}
				druid.ClearcastingAura.Activate(sim)
			}
		},
		// Its proc flags take in helpful spells (16864: 0x4000), and Clearcasting's class mask names the
		// heals, so a heal rolls at the same rate over its cast time when it's cast (a HoT has no hit
		// of its own to roll on).
		OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if !spell.ProcMask.Matches(core.ProcMaskSpellHealing) || !spell.Flags.Matches(SpellFlagOmen) || !icd.IsReady(sim) {
				return
			}
			if sim.Proc(2*max(spell.DefaultCast.CastTime, core.GCDDefault).Seconds()/60, "Omen of Clarity") {
				icd.Use(sim)
				druid.ClearcastingAura.Activate(sim)
			}
		},
	})
}

// PrepullClearcasting has the druid fish for Clearcasting out of combat (wowsims/forever
// b324dba843): any druid spell rolls Omen of Clarity, so the fight opens with Clearcasting up
// and Omen's cooldown started. The shift back to Cat Form takes a global cooldown before the
// pull, so the proc lands at -1.5 sec at the latest.
func (druid *Druid) PrepullClearcasting() {
	if druid.ClearcastingAura == nil {
		return
	}
	druid.RegisterPrepullAction(-core.GCDDefault, func(sim *core.Simulation) {
		druid.ClearcastingAura.Activate(sim)
		druid.omenICD.Use(sim)
	})
}

// rollsOmenOnSpell is whether a druid spell that lands rolls Omen of Clarity. Under Forever any
// landed druid spell does, caster Faerie Fire too though it deals no damage (wowsims/forever
// 1a2f22fe3f, their issue #225: logs list Faerie Fire in 23 of 365 procs), but not Faerie Fire
// cast in Cat, Bear or Dire Bear Form (a51a807bf4, the development notes of 15 October). Caster
// Faerie Fire is still not one Clearcasting makes free: 16870's mask leaves it out.
func (druid *Druid) rollsOmenOnSpell(sim *core.Simulation, spell *core.Spell) bool {
	if spell.Flags.Matches(SpellFlagOmen) {
		return true
	}
	return sim.IsForever() && spell.SpellCode == SpellCode_DruidFaerieFire && !druid.InForm(Cat|Bear)
}

// Nature's Focus (client 1.60.1.70425, spell 17063): aura 108 (a percent spell modifier) with misc
// value 9 (no lost casting time), 14% a point, so a 70% chance at 5 points to avoid the pushback a
// hit taken does. Its class mask (set 7) covers Wrath, Starfire, Hurricane, Entangling Roots,
// Healing Touch, Regrowth, Tranquility and Hibernate; the sim casts Wrath, Starfire and Hurricane.
// The sim only pushes back hardcasts, so Hurricane's channel takes it for completeness.
func (druid *Druid) naturesFocusChance() float64 {
	return 0.14 * float64(druid.Talents.NaturesFocus)
}
