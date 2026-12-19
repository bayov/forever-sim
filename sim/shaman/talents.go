package shaman

import (
	"fmt"
	"slices"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

func (shaman *Shaman) ApplyTalents() {
	// Elemental Talents
	shaman.applyConcussion()
	shaman.applyElementalWarding()
	shaman.applyCallOfFlame()
	shaman.applyElementalDevastation()
	shaman.applyElementalFocus()
	shaman.applyElementalFury()
	shaman.applyCallOfThunder()
	shaman.registerLightningMasteryCD()

	// Enhancement Talents
	shaman.applyFlurry()
	shaman.applyImprovedStormstrike()
	shaman.applyMaelstromWeapon()
	shaman.registerRageOfTheFarseerCD()

	if shaman.Talents.AncestralKnowledge > 0 {
		shaman.MultiplyStat(stats.Intellect, 1+.02*float64(shaman.Talents.AncestralKnowledge))
	}

	if shaman.Talents.MentalDexterity > 0 {
		// 33 / 66 / 100% of Intellect since Blizzard's class tuning of 2026-11-10 (was 50 / 100 /
		// 150% from the November 2 development notes). No server row for 415140 carries it yet,
		// so it is a notes-only value (standards 37). The beta client had 33 / 67 / 100%; we take
		// the post's 66.
		ratio := []float64{0, .33, .66, 1}[shaman.Talents.MentalDexterity]
		shaman.AddStatDependency(stats.Intellect, stats.AttackPower, ratio)
	}

	if shaman.Talents.MentalQuickness > 0 {
		shaman.AddStatDependency(stats.Intellect, stats.SpellPower, .15*float64(shaman.Talents.MentalQuickness))
	}

	shaman.AddStat(stats.MeleeCrit, core.CritRatingPerCritChance*float64(shaman.Talents.ThunderingStrikes))
	shaman.AddStat(stats.SpellCrit, core.SpellCritRatingPerCritChance*float64(shaman.Talents.ThunderingStrikes))

	shaman.AddStat(stats.Dodge, core.DodgeRatingPerDodgeChance*2*float64(shaman.Talents.Anticipation))

	if shaman.Talents.Toughness > 0 {
		shaman.MultiplyStat(stats.Stamina, 1+.02*float64(shaman.Talents.Toughness))
	}

	if shaman.Talents.SpiritWeapons {
		shaman.PseudoStats.CanParry = true

		// Rockbiter is the tanking imbue, so the threat modifier flips depending on which imbue is up.
		// Enhancement and the Warden pick their imbue in the class settings, the other specs in the
		// consumes.
		//
		// The client (70753, 16268) cuts all threat by 30% (effect 1) and adds 86 to the threat
		// effect of Rockbiter Weapon's passive (16313 effect 2, 0 on its own), so under Rockbiter
		// it's 0.7 x 1.86 = 1.302, the tooltip's 30% more (docs/tank_shaman.md).
		threat := spiritWeaponsThreatMultiplier(false)
		if shaman.Consumes.MainHandImbue == proto.WeaponImbue_RockbiterWeapon || shaman.ShamanImbue == proto.WeaponImbue_RockbiterWeapon {
			threat = spiritWeaponsThreatMultiplier(true)
		}
		shaman.PseudoStats.ThreatMultiplier *= threat
	}

	// Restoration Talents
	// Improved Healing Wave, Healing Way, Healing Focus and Purification are in the heals
	// themselves (healing.go).
	shaman.registerNaturesSwiftnessCD()
	shaman.applyAncestralHealing()

	shaman.PseudoStats.SpiritRegenRateCasting += []float64{0, .17, .33, .50}[shaman.Talents.Mindfulness]

	if shaman.Talents.ImprovedReincarnation > 0 {
		shaman.MultiplyStat(stats.Health, 1+.02*float64(shaman.Talents.ImprovedReincarnation))
	}

	if shaman.Talents.TidalFocus > 0 {
		shaman.OnSpellRegistered(func(spell *core.Spell) {
			if spell.Flags.Matches(SpellFlagShaman) && spell.ProcMask.Matches(core.ProcMaskSpellHealing) && spell.Cost != nil {
				spell.Cost.Factor *= 1 - shaman.tidalFocusCostCut()
			}
		})

		shaman.AddStat(stats.MeleeHit, core.MeleeHitRatingPerHitChance*float64(shaman.Talents.TidalFocus))
		shaman.AddStat(stats.SpellHit, core.SpellHitRatingPerHitChance*float64(shaman.Talents.TidalFocus))
	}

	// Natural Grace cuts the threat of everything we cast in a magic school.
	//
	// The client (70338, 29187) cuts threat by school (every school but physical), not by
	// shaman spell. So Stormstrike keeps its threat, and a magic item or trinket proc gets the
	// cut too.
	if shaman.Talents.NaturalGrace > 0 {
		threatMultiplier := 1 - .05*float64(shaman.Talents.NaturalGrace)
		shaman.OnSpellRegistered(func(spell *core.Spell) {
			if spell.SpellSchool&^core.SpellSchoolPhysical != 0 {
				spell.ThreatMultiplier *= threatMultiplier
			}
		})
	}

	if shaman.Talents.TidalMastery > 0 {
		critBonus := float64(shaman.Talents.TidalMastery) * core.SpellCritRatingPerCritChance
		shaman.OnSpellRegistered(func(spell *core.Spell) {
			if spell.Flags.Matches(SpellFlagShaman) && spell.ProcMask.Matches(core.ProcMaskSpellHealing) {
				spell.BonusCritRating += critBonus
			}
		})
	}
}

// spiritWeaponsThreatMultiplier is Spirit Weapons' threat multiplier, with Rockbiter Weapon on the
// main hand or without it.
func spiritWeaponsThreatMultiplier(rockbiter bool) float64 {
	if rockbiter {
		return 0.7 * 1.86
	}
	return 0.7
}

func (shaman *Shaman) applyConcussion() {
	if shaman.Talents.Concussion == 0 {
		return
	}

	additiveMultiplier := 0.01 * float64(shaman.Talents.Concussion)
	affectedSpellCodes := []int32{SpellCode_ShamanLightningBolt, SpellCode_ShamanChainLightning, SpellCode_ShamanEarthShock}

	shaman.OnSpellRegistered(func(spell *core.Spell) {
		if slices.Contains(affectedSpellCodes, spell.SpellCode) {
			spell.DamageMultiplierAdditive += additiveMultiplier
		}
	})
}

func (shaman *Shaman) applyElementalWarding() {
	if shaman.Talents.ElementalWarding == 0 {
		return
	}

	// 3 / 7 / 10% per the beta client.
	multiplier := 1 - []float64{0, .03, .07, .10}[shaman.Talents.ElementalWarding]
	for _, school := range []stats.SchoolIndex{stats.SchoolIndexFire, stats.SchoolIndexFrost, stats.SchoolIndexNature} {
		shaman.PseudoStats.SchoolDamageTakenMultiplier[school] *= multiplier
	}
}

// The fire totems apply this themselves so that it lands on their base damage.
func (shaman *Shaman) callOfFlameMultiplier() float64 {
	return 1 + .05*float64(shaman.Talents.CallOfFlame)
}

func (shaman *Shaman) applyCallOfFlame() {
	if shaman.Talents.CallOfFlame == 0 {
		return
	}

	affectedSpellCodes := []int32{SpellCode_ShamanFlameShock}
	multiplier := shaman.callOfFlameMultiplier()

	shaman.OnSpellRegistered(func(spell *core.Spell) {
		if slices.Contains(affectedSpellCodes, spell.SpellCode) {
			spell.DamageMultiplier *= multiplier
		}
	})
}

// Our cost talents multiply each other, each one a factor on the spell's cost.
//
// On the beta, with Convection 5 and Shamanistic Focus, Earth Shock rank 4 cost 72 of its 145
// (145 * 0.9 * 0.55) and Flame Shock rank 3 79 of its 160. Added up, they would cost 65 and 72
// (shaman_audit.md 8.1). The client gives them, Totemic Focus, Tidal Focus, Clearcasting and
// the Maelstrom Weapon buff the same kind of percent modifier. Clearcasting and Maelstrom
// Weapon stay in the cost multiplier, because at full they make the spell free either way.
func (shaman *Shaman) convectionFactor() float64 {
	return 1 - .02*float64(shaman.Talents.Convection)
}

func (shaman *Shaman) shamanisticFocusFactor() float64 {
	return core.TernaryFloat64(shaman.Talents.ShamanisticFocus, .55, 1)
}

// 0.17 / 0.33 / 0.50 sec per the beta client.
func (shaman *Shaman) elementalAlacrityReduction() time.Duration {
	return []time.Duration{0, 170, 330, 500}[shaman.Talents.ElementalAlacrity] * time.Millisecond
}

// eyeOfTheStormChance is the chance for a hit not to push back our Lightning Bolt or Chain
// Lightning cast.
//
// The beta client gives 23, 47 and 70% for 1, 2 and 3 points. No preset takes it today, and
// only the Level 30 encounters hit us while we cast, but an encounter that hits a caster often
// would need it.
func (shaman *Shaman) eyeOfTheStormChance() float64 {
	return []float64{0, .23, .47, .70}[shaman.Talents.EyeOfTheStorm]
}

func (shaman *Shaman) improvedFireNovaBonus() float64 {
	return .1 * float64(shaman.Talents.TrialByFire)
}

func (shaman *Shaman) improvedFireNovaCooldownReduction() time.Duration {
	return time.Second * 2 * time.Duration(shaman.Talents.TrialByFire)
}

func (shaman *Shaman) improvedFireNovaMagmaDuration() time.Duration {
	return time.Second * 10 * time.Duration(shaman.Talents.TrialByFire)
}

func (shaman *Shaman) applyElementalFocus() {
	if !shaman.Talents.ElementalFocus {
		return
	}

	var affectedSpells []*core.Spell

	shaman.ClearcastingAura = shaman.RegisterAura(core.Aura{
		Label:     "Clearcasting",
		ActionID:  core.ActionID{SpellID: 16246},
		Duration:  time.Second * 15,
		MaxStacks: 1,
		OnInit: func(aura *core.Aura, sim *core.Simulation) {
			affectedSpells = shaman.getClearcastingSpells()
		},
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			core.Each(affectedSpells, func(spell *core.Spell) {
				if spell.Cost != nil {
					spell.Cost.Multiplier -= 100
				}
			})
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			core.Each(affectedSpells, func(spell *core.Spell) {
				if spell.Cost != nil {
					spell.Cost.Multiplier += 100
				}
			})
		},
		OnStacksChange: func(aura *core.Aura, sim *core.Simulation, oldStacks, newStacks int32) {
			if newStacks == 0 {
				aura.Deactivate(sim)
			}
		},
		OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
			// OnCastComplete is called after OnSpellHitDealt / etc, so don't deactivate if it was just activated.
			if aura.RemainingDuration(sim) == aura.Duration {
				return
			}

			if shaman.clearcastingKeptBy == spell {
				shaman.clearcastingKeptBy = nil
				return
			}

			if aura.GetStacks() > 0 && shaman.isShamanDamagingSpell(spell) {
				aura.RemoveStack(sim)
			}
		},
	})

	core.MakePermanent(shaman.RegisterAura(core.Aura{
		Label: "Elemental Focus Trigger",
		OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if shaman.isShamanDamagingSpell(spell) {
				shaman.rollElementalFocus(sim)
			}
		},
	}))
}

// rollElementalFocus rolls Elemental Focus's 10% for one cast or overload launch.
func (shaman *Shaman) rollElementalFocus(sim *core.Simulation) {
	if shaman.ClearcastingAura == nil || !sim.Proc(0.10, "Elemental Focus") {
		return
	}
	shaman.ClearcastingAura.Activate(sim)
	shaman.ClearcastingAura.SetStacks(sim, shaman.ClearcastingAura.MaxStacks)
}

// noteClearcastingKept runs as a Lightning Bolt or Chain Lightning applies its effects, before the
// cast completes and takes off Maelstrom Weapon and Maelstrom Ready!. EV-0180: under Forever a
// Lightning Bolt that consumes five Maelstrom Weapon stacks keeps Clearcasting (a level 60
// Enhancement shaman's combat log of 2026-11-19: 7 of 7 five-stack bolts kept the charge). That log
// had Chain Lightning keep it too while Maelstrom Ready! was up (5 of 5), but Blizzard's Nov 25
// hotfixes fixed that as a bug: "Fixed an issue where Chain Lightning would not consume
// Clearcasting if the Shaman had both Clearcasting and 5 stacks of Maelstrom Weapon active at the
// same time." So Chain Lightning always spends it now.
func (shaman *Shaman) noteClearcastingKept(spell *core.Spell) {
	if spell.ActionID.Tag == CastTagLightningOverload {
		return
	}
	shaman.clearcastingKeptBy = nil
	if !shaman.Env.IsForever() {
		return
	}
	maelstrom := shaman.MaelstromWeaponAura
	if spell.SpellCode == SpellCode_ShamanLightningBolt && maelstrom != nil && maelstrom.IsActive() && maelstrom.GetStacks() == maelstrom.MaxStacks {
		shaman.clearcastingKeptBy = spell
	}
}

func (shaman *Shaman) isShamanDamagingSpell(spell *core.Spell) bool {
	return spell.Flags.Matches(SpellFlagShaman) && spell.ProcMask.Matches(core.ProcMaskSpellDamage)
}

func (shaman *Shaman) getClearcastingSpells() []*core.Spell {
	return core.FilterSlice(
		shaman.Spellbook,
		func(spell *core.Spell) bool {
			return spell != nil && shaman.isShamanDamagingSpell(spell)
		},
	)
}

func (shaman *Shaman) applyElementalDevastation() {
	if shaman.Talents.ElementalDevastation == 0 {
		return
	}

	// Forever has one buff (30165) for every rank, and the talent's rank sets its size. Classic
	// has a buff for each rank.
	spellID := []int32{0, 30165, 29177, 29178}[shaman.Talents.ElementalDevastation]
	if shaman.Env.IsForever() {
		spellID = 30165
	}
	critBonus := 3.0 * float64(shaman.Talents.ElementalDevastation) * core.CritRatingPerCritChance
	procAura := shaman.NewTemporaryStatsAura("Elemental Devastation Proc", core.ActionID{SpellID: spellID}, stats.Stats{stats.MeleeCrit: critBonus}, time.Second*10)

	shaman.RegisterAura(core.Aura{
		Label:    "Elemental Devastation",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		// Fire Nova's hits are a proc (fire_totems.go), so their crits don't give the buff.
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if spell.ProcMask.Matches(core.ProcMaskSpellDamage) && result.Outcome.Matches(core.OutcomeCrit) {
				procAura.Activate(sim)
			}
		},
	})
}
func (shaman *Shaman) applyElementalFury() {
	if shaman.Talents.ElementalFury == 0 {
		return
	}

	// 20% per rank, per the beta client.
	critDamageBonus := .2 * float64(shaman.Talents.ElementalFury)
	affectedSpellCodes := []int32{SpellCode_ShamanSearingTotem, SpellCode_ShamanMagmaTotem}

	shaman.OnSpellRegistered(func(spell *core.Spell) {
		if spell.DefenseType != core.DefenseTypeMagic {
			return
		}

		isElementalSpell := spell.Flags.Matches(SpellFlagShaman) && spell.SpellSchool.Matches(core.SpellSchoolFire|core.SpellSchoolFrost|core.SpellSchoolNature)
		if isElementalSpell || slices.Contains(affectedSpellCodes, spell.SpellCode) {
			spell.CritDamageBonus += critDamageBonus
		}
	})
}

func (shaman *Shaman) registerNaturesSwiftnessCD() {
	if !shaman.Talents.NaturesSwiftness {
		return
	}
	actionID := core.ActionID{SpellID: 16188}
	cdTimer := shaman.NewTimer()
	cd := time.Minute * 3

	var affectedSpells []*core.Spell

	nsAura := shaman.RegisterAura(core.Aura{
		Label:    "Natures Swiftness",
		ActionID: actionID,
		Duration: core.NeverExpires,
		OnInit: func(aura *core.Aura, sim *core.Simulation) {
			affectedSpells = core.FilterSlice(
				shaman.Spellbook,
				func(spell *core.Spell) bool {
					return spell != nil && spell.SpellSchool.Matches(core.SpellSchoolNature) && spell.DefaultCast.CastTime > 0
				},
			)
		},
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			core.Each(affectedSpells, func(spell *core.Spell) { spell.CastTimeMultiplier -= 1 })
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			core.Each(affectedSpells, func(spell *core.Spell) { spell.CastTimeMultiplier += 1 })
		},
		OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
			// The cast uses up the buff and starts the 3 min cooldown.
			//
			// The client (70338) flags Nature's Swiftness so its cooldown begins when the buff
			// ends (0x02000000 in the first attribute word). The cooldown we start at the press
			// only keeps us from pressing it again while the buff is up.
			if spell.SpellSchool.Matches(core.SpellSchoolNature) && spell.DefaultCast.CastTime > 0 {
				aura.Deactivate(sim)
				cdTimer.Set(sim.CurrentTime + cd)
				shaman.UpdateMajorCooldowns()
			}
		},
	})

	nsSpell := shaman.RegisterSpell(core.SpellConfig{
		ActionID: actionID,
		Flags:    core.SpellFlagNoOnCastComplete,
		Cast: core.CastConfig{
			CD: core.Cooldown{
				Timer:    cdTimer,
				Duration: cd,
			},
		},
		ExtraCastCondition: func(sim *core.Simulation, target *core.Unit) bool {
			// Don't use NS unless we're casting a full-length lightning bolt, which is
			// the only spell shamans have with a cast longer than GCD. It's a rotation
			// helper, so a player pressing it by hand (the practice room) skips it.
			return shaman.ManualControl || !shaman.HasTemporarySpellCastSpeedIncrease()
		},
		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
			nsAura.Activate(sim)
		},
	})

	shaman.AddMajorCooldown(core.MajorCooldown{
		Spell: nsSpell,
		Type:  core.CooldownTypeDPS,
	})
}

func (shaman *Shaman) applyFlurry() {
	if shaman.Talents.Flurry == 0 {
		return
	}

	talentAura := shaman.makeFlurryAura(shaman.Talents.Flurry)

	// Outside Forever this must be registered before the below trigger because in-game a crit weapon swing consumes a stack before the refresh, so you end up with:
	// 3 => 2
	// refresh
	// 2 => 3
	shaman.makeFlurryConsumptionTrigger(talentAura)

	shaman.RegisterAura(core.Aura{
		Label:    "Flurry Proc Trigger",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			// An item's chance on hit strike (Brain Hacker's hit, The Blackrock Slicer's Wound) gives
			// no Flurry under Forever when it crits, as it gives no Maelstrom Weapon stack. Settled
			// 2026-12-07 on the user's Brain Hacker logs (Nov 26 to 30, 5/5): 0 of 65 Brain Hacker
			// crits with no other melee crit within 150 ms gave Flurry, against 1,429 of 1,431 for
			// white swing and Stormstrike crits alike. wowsims/forever gives none either.
			if shaman.Env.IsForever() && spell.Flags.Matches(core.SpellFlagSuppressEquipProcs) {
				return
			}
			if spell.ProcMask.Matches(core.ProcMaskMelee) && result.Outcome.Matches(core.OutcomeCrit) {
				talentAura.Activate(sim)
				if talentAura.IsActive() {
					talentAura.SetStacks(sim, 3)
				}
				shaman.flurryGainedByImbue = shaman.isWindfuryWeaponHit(spell)
				return
			}
		},
	})
}

// These are separated out because of the T1 Shaman Tank 2P that can proc Flurry separately from the talent.
// It triggers the max-rank Flurry aura but with dodge, parry, or block.
func (shaman *Shaman) makeFlurryAura(points int32) *core.Aura {
	if points == 0 {
		return nil
	}

	// 6 / 12 / 18 / 24 / 30% since the November 2 development notes (5 to 25% in the beta
	// client, 1.60.1.70753 included). Classic's are 10 / 15 / 20 / 25 / 30% (standards 37:
	// notes-only values are gated under Forever).
	attackSpeed := []float64{1.06, 1.12, 1.18, 1.24, 1.30}[points-1]
	if !shaman.Env.IsForever() {
		attackSpeed = []float64{1.10, 1.15, 1.20, 1.25, 1.30}[points-1]
	}

	// The buff lasts 15 sec when we don't use up its 3 charges.
	//
	// It's 15 sec in both the Forever (70291) and Era (1.15.9) clients. We kept it forever
	// before, which only showed when white swings stop for long, like out of melee range in
	// PvP.
	//
	// Forever's client has one Flurry buff (16257) for every rank, and the talent sets its
	// size. Classic's rank 2 to 5 buffs (16277 to 16280) are gone from it, and Forever's
	// wowhead shows "Spell not found" for them.
	aura := shaman.GetOrRegisterAura(core.Aura{
		Label:     "Flurry Proc",
		ActionID:  core.ActionID{SpellID: 16257},
		Duration:  time.Second * 15,
		MaxStacks: 3,
	})

	aura.NewExclusiveEffect("Flurry", true, core.ExclusiveEffect{
		Priority: attackSpeed,
		OnGain: func(ee *core.ExclusiveEffect, sim *core.Simulation) {
			shaman.MultiplyMeleeSpeed(sim, attackSpeed)
		},
		OnExpire: func(ee *core.ExclusiveEffect, sim *core.Simulation) {
			shaman.MultiplyMeleeSpeed(sim, 1/(attackSpeed))
		},
	})

	return aura
}

// With the Warden T1 2pc it's possible to have 2 different Flurry auras if using less than 5/5 points in Flurry.
// The two different buffs don't stack whatsoever. Instead the stronger aura takes precedence and each one is only refreshed by the corresponding triggers.
func (shaman *Shaman) makeFlurryConsumptionTrigger(flurryAura *core.Aura) *core.Aura {
	icd := core.Cooldown{
		Timer:    shaman.NewTimer(),
		Duration: time.Millisecond * 500,
	}
	forever := shaman.Env.IsForever()
	return core.MakePermanent(shaman.GetOrRegisterAura(core.Aura{
		Label: fmt.Sprintf("Flurry Consume Trigger - %d", flurryAura.ActionID.SpellID),
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			// Under Forever (EV-0010, wowsims/forever's combat logs of a level 60 Enhancement shaman
			// on 2026-11-19 and 21, after push 114115): a white swing spends a charge whatever its
			// outcome, and so does a Windfury Weapon hit (one charge spent in 18 of 18 bundles of a
			// non-critting Stormstrike and Windfury Weapon hits), one per 0.5 sec. A Windfury Totem
			// hit spends none (0 of 23 after a Stormstrike, 0 of 58 after a crit; Blizzard's
			// November 17 hotfix, finding mechanics-20261118-1), nor do Stormstrike and spells. A
			// melee crit spends none and sets three (a crit with no hit after it ends at three 378 of
			// 385 times); a Windfury Weapon hit in its instant spends one (white crit then Windfury
			// Weapon hits: one spent 17 of 17), but none in the instant another Windfury Weapon hit's
			// crit gained them (47 of 47 at three), and a white swing in the instant of a gain spends
			// none.
			if forever {
				if !flurryAura.IsActive() || shaman.AutoAttacks.IsWindfuryTotemAttack() || !spell.ProcMask.Matches(core.ProcMaskMelee) ||
					result.Outcome.Matches(core.OutcomeCrit) {
					return
				}
				imbueHit := shaman.isWindfuryWeaponHit(spell)
				if !imbueHit && !spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) {
					return
				}
				gainedNow := flurryAura.RemainingDuration(sim) == flurryAura.Duration
				if gainedNow && (!imbueHit || shaman.flurryGainedByImbue) {
					return
				}
				if icd.IsReady(sim) {
					icd.Use(sim)
					flurryAura.RemoveStack(sim)
				}
				return
			}
			// Remove a stack.
			if flurryAura.IsActive() && spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) && icd.IsReady(sim) {
				icd.Use(sim)
				flurryAura.RemoveStack(sim)
			}
		},
	}))
}

// isWindfuryWeaponHit is whether spell is one of Windfury Weapon's extra hits.
func (shaman *Shaman) isWindfuryWeaponHit(spell *core.Spell) bool {
	return spell != nil && (spell == shaman.WindfuryWeaponMH || spell == shaman.WindfuryWeaponOH)
}

func (shaman *Shaman) applyImprovedStormstrike() {
	if !shaman.Talents.Stormstrike || shaman.Talents.ImprovedStormstrike == 0 {
		return
	}

	// The proc and reset chances grow with points but the regen does not. Both ranks
	// give 50% mana regeneration while casting.
	points := float64(shaman.Talents.ImprovedStormstrike)
	procChance := .5 * points
	resetChance := .5 * points
	regenRate := .5

	// The buff's own spell (client 70338), where the talent is 1223031.
	focusAura := shaman.RegisterAura(core.Aura{
		Label:    "Improved Stormstrike",
		ActionID: core.ActionID{SpellID: 1238931},
		Duration: time.Second * 15,
		// The mana tick amount is cached, so the rate change has to be pushed into it
		// the way Innervate does. Without this the talent never regenerated anything.
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			shaman.PseudoStats.SpiritRegenRateCasting += regenRate
			shaman.UpdateManaRegenRates()
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			shaman.PseudoStats.SpiritRegenRateCasting -= regenRate
			shaman.UpdateManaRegenRates()
		},
	})

	core.MakePermanent(shaman.RegisterAura(core.Aura{
		Label: "Improved Stormstrike Trigger",
		OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if spell.SpellCode == SpellCode_ShamanStormstrike && sim.Proc(procChance, "Improved Stormstrike") {
				focusAura.Activate(sim)
			}
		},
		OnSpellHitTaken: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Outcome.Matches(core.OutcomeDodge|core.OutcomeParry) && sim.Proc(resetChance, "Improved Stormstrike Reset") {
				shaman.Stormstrike.CD.Reset()
			}
		},
	}))
}

func (shaman *Shaman) applyMaelstromWeapon() {
	if shaman.Talents.MaelstromWeapon == 0 {
		return
	}

	// Under Forever it procs 6 / 7 / 8 / 9 / 10 times a minute by rank, and each stack takes 20% off
	// Lightning Bolt's cast time and mana at every rank (Blizzard's class tuning of 2026-11-10).
	// The tooltip's example: 60% a swing with a 3.6 speed main hand at 5/5, 33% at 2.0, which is
	// the usual PPM by main hand speed. Client 1.60.1.70959 carries it: 408498's second effect
	// (SpellEffect 1137418, 50 -> 2) is the PPM, set by rank through TraitDefinitionEffectPoints
	// 25235 (talent definition 134202) from curve 128299, 6 / 7 / 8 / 9 / 10 at ranks 1-5, and the
	// tooltip's chance is ($mws * $s2 / 60) * 100%. Before it no server row did (SpellAuraOptions
	// 223898 still ProcChance 100 with no PPM row at push 113380), and these were notes-only.
	// A stack's 20% is 408498's first effect (1072664, 20). The stacks all go on the one Lightning
	// Bolt they speed up, as Blizzard's November 16 hotfix has it ("Maelstrom Weapon could benefit
	// two casts", fixed; t/2403040 post 11).
	//
	// Before that every landed melee hit gave a stack (our logs of 2026-11-08 and 09: 2756 of
	// 2760 white swings, bcc5d6cd4), and each stack took 4% a rank. Misses, dodges and parries
	// gave none, and still roll nothing here.
	//
	// Under Forever Windfury Totem's extra swing gives no stack, while white swings, Stormstrike
	// and Windfury Weapon's strikes still do. Combat logs of 2026-11-13 and 14 (after push 114060,
	// 5/5) had 0 of 140 landed totem swings at totem ranks 1 and 2 and 0 of 121 at rank 3 give one,
	// against 0.59 a landed white swing, and a Warcraft Logs census after the 2026-11-14 hotfix
	// agrees (wowsims/forever EV-0009, 434723c516). Our audit of 2026-11-09 (428 of 430 Windfury
	// extra swings gave a stack) predates that. Only the totem's own swing is skipped: a hit it
	// sets off, like Windfury Weapon's strike, still rolls.
	//
	// Classic has no Maelstrom Weapon. Outside Forever it keeps the sim's 2 PPM a point.
	//
	// Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7: "Maelstrom Weapon now also
	// increases Spell Hit chance by 1/3/5/7/9% and increases damage done by Lightning Bolt per stack
	// of Maelstrom by 3/6/9/12/15%". Hotfix push 114623 (2026-12-05, client 1.60.1.71309) has both
	// by talent rank: 408498 gains a flat spell hit effect (index 3, aura 55, curve 129214:
	// 1/3/5/7/9) and a dummy (index 4, curve 129216: 3/6/9/12/15) that the buff's new damage
	// modifier (408505 index 2, aura 108 on Lightning Bolt's class mask) applies a stack. Its third
	// effect, the stack cap, gets curve 129215: 5 at every rank. The PPM (curve 128299) and the 20%
	// a stack are unchanged, and the in-game tooltip (Dec 6) reads 7% / 53% / 20% / 12% at 4/5 and
	// 9% / 58% / 20% / 15% at 5/5 (3.5 speed). The spell hit needs no stack. The damage goes on the
	// Lightning Bolt casts, not their overloads, as its own factor: 1.75 times Concussion's 1.05 at
	// five stacks, not 1.80. The client multiplies two percent damage modifiers (aura 108) on one
	// spell under Forever (the beta's Fire Nova, shaman_audit.md 5.6; notes.md, the mage's, settled
	// 2026-10-23), and wowsims/forever does the same (user's go, 2026-12-07; notes.md To Verify).
	points := float64(shaman.Talents.MaelstromWeapon)
	ppm := 2 * points
	castTimeReductionPerStack := .04 * points
	costReductionPerStack := int32(4 * points)
	damagePerStack := 0.0
	if shaman.Env.IsForever() {
		ppm = 5 + points
		castTimeReductionPerStack = .2
		costReductionPerStack = 20
		damagePerStack = MaelstromWeaponDamagePerStackPerRank * points
		shaman.AddStat(stats.SpellHit, MaelstromWeaponSpellHit[shaman.Talents.MaelstromWeapon]*core.SpellHitRatingPerHitChance)
	}
	ppmm := shaman.AutoAttacks.NewPPMManager(ppm, core.ProcMaskMelee)
	// lightningBoltChance is the chance that a landed Lightning Bolt gives a stack with Totem of
	// the Maelstrom.
	//
	// The relic's text says "with a 50% reduced chance", and its client spell (1291078) is only a
	// dummy with the value 50, so the server decides what the 50% comes off. We first gave half a
	// main hand swing's chance (29% with a 3.5 sec two-hander), like wowsims/forever does. But on
	// Forever's Warcraft Logs (Onyxia, Hyjal Summit and Barrow Deeps, cached on 2026-12-18) a landed
	// bolt with no melee hit within 60 ms gave a stack 55 times in 486 (11.3%, 95% interval 8.6 to
	// 14.4%) in 62 fights of relic wearers, and 0 times in 485 in 78 fights without it. Their white
	// swings gave stacks at the 5/5 rate (0.55 a swing at 3.6 sec, some lost at five stacks). It doesn't
	// follow the weapon speed: 5 of 48 (10.4%) with a 2.0 sec weapon, 35 of 334 (10.5%) at 3.6 sec
	// and 10 of 68 (14.7%) at 4.0 sec, where half a swing's chance gives 16.7%, 30% and 33%.
	//
	// A 5-agent recheck on 2026-12-19 settled it at 12.5% a landed bolt at 5/5:
	//   - A fresh Warcraft Logs count over 14 wearers: 248 of 1998 clean landed bolts (12.4%, 95%
	//     interval 11.0 to 13.9%), 1 of 971 for non-wearers. Flat across weapon speeds 3.0 to 4.0,
	//     crits and hard casts alike, one shared rate across players, no internal cooldown.
	//   - A raw combat log of 2026-12-11 (Onyxia, two wearers) gave 23 of 117 (19.7%). The same rules
	//     on both sources count the same thing, so that raid reads as a high draw. Pooled with the
	//     first Warcraft Logs count it's 12.2% (10.3 to 14.4%).
	//   - wowsims/forever's own count is 50 of 341 (15%), though their sim still gives half a swing.
	// 12.5% is half the talent's 10 PPM taken over the bolt's 1.5 sec global cooldown, the one rule
	// with a mechanism that fits. Below 5/5 we scale it with the talent's rate per minute, which that
	// rule also implies. Only one wearer at 4/5 exists in the logs (13 of 88), too few to test it.
	lightningBoltChance := 0.5 * ppm * 1.5 / 60

	// EV-0180: under Forever Maelstrom Ready! (408501) goes up as the stacks reach five and comes off
	// with them, or at the next Lightning Bolt, Chain Lightning, Healing Wave or Lesser Healing Wave,
	// the heals and Chain Lightning leaving the stacks in place (combat logs of 2026-11-13 to 19:
	// up at five stacks 179 of 179, 168 of 169 and 122 of 123 times).
	if shaman.Env.IsForever() {
		shaman.MaelstromReadyAura = shaman.RegisterAura(core.Aura{
			Label:    "Maelstrom Ready!",
			ActionID: core.ActionID{SpellID: 408501},
			Duration: core.NeverExpires,
			OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
				switch spell.SpellCode {
				case SpellCode_ShamanLightningBolt, SpellCode_ShamanChainLightning,
					SpellCode_ShamanHealingWave, SpellCode_ShamanLesserHealingWave:
					aura.Deactivate(sim)
				}
			},
		})
	}

	shaman.MaelstromWeaponAura = shaman.RegisterAura(core.Aura{
		Label:     "Maelstrom Weapon",
		ActionID:  core.ActionID{SpellID: 408505},
		Duration:  time.Second * 30,
		MaxStacks: 5,
		OnStacksChange: func(aura *core.Aura, sim *core.Simulation, oldStacks, newStacks int32) {
			stacks := newStacks - oldStacks
			for _, spell := range shaman.LightningBolt {
				if spell == nil || spell.Cost == nil {
					continue
				}

				spell.CastTimeMultiplier -= castTimeReductionPerStack * float64(stacks)
				spell.Cost.Multiplier -= costReductionPerStack * stacks
				spell.DamageMultiplier *= (1 + damagePerStack*float64(newStacks)) / (1 + damagePerStack*float64(oldStacks))
			}
			if shaman.MaelstromReadyAura != nil && newStacks == aura.MaxStacks && oldStacks < newStacks {
				shaman.MaelstromReadyAura.Activate(sim)
			}
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			if shaman.MaelstromReadyAura != nil {
				shaman.MaelstromReadyAura.Deactivate(sim)
			}
		},
		OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if spell.SpellCode == SpellCode_ShamanLightningBolt {
				aura.Deactivate(sim)
			}
		},
	})

	core.MakePermanent(shaman.RegisterAura(core.Aura{
		Label: "Maelstrom Weapon Trigger",
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() {
				return
			}
			if shaman.Env.IsForever() && spell.ProcMask == core.ProcMaskMeleeMHAuto && shaman.AutoAttacks.IsWindfuryTotemAttack() {
				return
			}
			// An item's chance on hit strike (The Blackrock Slicer's Wound, Brain Hacker's hit) gives
			// no stack under Forever. It sits on the melee table as a melee special, but it isn't a
			// melee attack of ours.
			//
			// Settled 2026-12-06 on the user's Brain Hacker logs (Dec 1 to 6, 4/5): a swing that also
			// procced Brain Hacker gave 0 double stacks in 289 (about 72 expected if the proc hit
			// rolled its own), and 176 stacks over 304 clean proc clusters against 183 expected
			// without a roll and 336 with one. wowsims/forever rolls it (at 97ea16a790 Brain Hacker's
			// hit carries a main-hand special's proc mask there: 6.7 DPS on the Enhancement preset,
			// 2026-12-07). Before this these hits rolled a stack, and
			// that was 8.6 DPS of The Blackrock Slicer's 5.3 DPS lead over Brain Hacker.
			if shaman.Env.IsForever() && spell.Flags.Matches(core.SpellFlagSuppressEquipProcs) {
				return
			}
			procced := ppmm.Proc(sim, spell.ProcMask, "Maelstrom Weapon")
			if spell.SpellCode == SpellCode_ShamanLightningBolt && spell.ProcMask.Matches(core.ProcMaskSpellDamage) && shaman.lightningBoltTriggersMaelstrom {
				procced = sim.RandomFloat("Maelstrom Weapon") < lightningBoltChance
			}
			if procced {
				shaman.MaelstromWeaponAura.Activate(sim)
				shaman.MaelstromWeaponAura.AddStack(sim)
			}
		},
	}))
}

// MaelstromWeaponSpellHit is Maelstrom Weapon's spell hit chance by rank under Forever (curve
// 129214), and MaelstromWeaponDamagePerStackPerRank its Lightning Bolt damage a stack for each rank
// (curve 129216: 3/6/9/12/15), both from hotfix push 114623 for the Dec 7 class tuning.
var MaelstromWeaponSpellHit = [6]float64{0, 1, 3, 5, 7, 9}

const MaelstromWeaponDamagePerStackPerRank = 0.03

func (shaman *Shaman) registerRageOfTheFarseerCD() {
	if !shaman.Talents.RageOfTheFarseer {
		return
	}

	actionID := core.ActionID{SpellID: 425336}
	multiplier := 1.30
	// Blizzard's Mage and Shaman deep dive (2026-10-07), the client (1.60.1.70338) and the
	// tooltip since build 70009 all give 3 minutes.
	cd := time.Minute * 3

	buffAura := shaman.RegisterAura(core.Aura{
		Label:    "Rage of the Farseer",
		ActionID: actionID,
		Duration: time.Second * 25,
		// Attack speed only. The 2026-09-24 beta build took the cast speed half away.
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			shaman.MultiplyMeleeSpeed(sim, multiplier)
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			shaman.MultiplyMeleeSpeed(sim, 1/multiplier)
		},
	})

	rageSpell := shaman.RegisterSpell(core.SpellConfig{
		ActionID: actionID,
		Flags:    core.SpellFlagNoOnCastComplete,
		Cast: core.CastConfig{
			CD: core.Cooldown{
				Timer:    shaman.NewTimer(),
				Duration: cd,
			},
		},
		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
			buffAura.Activate(sim)
		},
	})

	shaman.AddMajorCooldown(core.MajorCooldown{
		Spell: rageSpell,
		Type:  core.CooldownTypeDPS,
	})
}

// Call of Thunder (16120) takes Lava Burst's place in the Elemental tree under the November 2
// development notes (post 9; client 1.60.1.70753 unchanged, its tree still has Lava Burst):
// 5% more critical strike chance for Lightning Bolt and Chain Lightning, their overloads too.
//
// Under Forever it also halves the mana cost of every rank of both (Blizzard 2026-12-04 class
// tuning (t/2438971), live Dec 7: "Call of Thunder talent now also reduces the mana cost of
// Lightning Bolt and Chain Lightning by 50%"). Hotfix push 114623 gives 16120 a second effect, a
// -50% cost modifier (aura 108, misc 14) on class mask 3, Lightning Bolt and Chain Lightning. The
// talent has one rank (trait node entry max rank 1), so the 50% is the whole of it. It multiplies with Convection like our other cost talents.
func (shaman *Shaman) applyCallOfThunder() {
	if !shaman.Talents.CallOfThunder {
		return
	}
	halveCost := shaman.Env.IsForever()
	shaman.OnSpellRegistered(func(spell *core.Spell) {
		if spell.SpellCode == SpellCode_ShamanLightningBolt || spell.SpellCode == SpellCode_ShamanChainLightning {
			spell.BonusCritRating += 5 * core.SpellCritRatingPerCritChance
			if halveCost && spell.Cost != nil {
				spell.Cost.Factor *= CallOfThunderCostFactor
			}
		}
	})
}

// CallOfThunderCostFactor is Call of Thunder's cost cut under Forever (Blizzard 2026-12-04).
const CallOfThunderCostFactor = 0.5

// Lightning Mastery (16166, Elemental Mastery until the November 2 development notes renamed it
// and took Lava Burst out of it) is the Elemental tree's 30-point talent, needing Call of Thunder:
// for 15 sec Lightning Bolt casts 0.5 sec faster and Chain Lightning has no cooldown. 2 min
// cooldown under Forever (Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7: "Lightning
// Mastery cooldown reduced to 2 minutes (was 3 minutes)"), 3 min outside it; off the global cooldown. The cast time comes off before haste, like the client's flat
// cast time modifier. The spell keeps its id and its "Elemental Mastery" name in client 1.60.1.70753.
func (shaman *Shaman) registerLightningMasteryCD() {
	if !shaman.Talents.LightningMastery {
		return
	}

	actionID := core.ActionID{SpellID: 16166}
	reduction := time.Millisecond * 500

	var fasterSpells, chainLightnings []*core.Spell
	shaman.OnSpellRegistered(func(spell *core.Spell) {
		if !spell.Flags.Matches(core.SpellFlagAPL) {
			return
		}
		switch spell.SpellCode {
		case SpellCode_ShamanLightningBolt:
			fasterSpells = append(fasterSpells, spell)
		case SpellCode_ShamanChainLightning:
			chainLightnings = append(chainLightnings, spell)
		}
	})

	var chainLightningCooldown time.Duration
	buffAura := shaman.RegisterAura(core.Aura{
		Label:    "Lightning Mastery",
		ActionID: actionID,
		Duration: time.Second * 15,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			for _, spell := range fasterSpells {
				spell.DefaultCast.CastTime -= reduction
			}
			for _, spell := range chainLightnings {
				chainLightningCooldown = spell.CD.Duration
				spell.CD.Duration = 0
			}
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			for _, spell := range fasterSpells {
				spell.DefaultCast.CastTime += reduction
			}
			for _, spell := range chainLightnings {
				spell.CD.Duration = chainLightningCooldown
			}
		},
	})

	masterySpell := shaman.RegisterSpell(core.SpellConfig{
		ActionID: actionID,
		Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagAPL,
		Cast: core.CastConfig{
			CD: core.Cooldown{
				Timer:    shaman.NewTimer(),
				Duration: core.TernaryDuration(shaman.Env.IsForever(), time.Minute*2, time.Minute*3),
			},
		},
		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
			buffAura.Activate(sim)
		},
	})

	shaman.AddMajorCooldown(core.MajorCooldown{
		Spell: masterySpell,
		Type:  core.CooldownTypeDPS,
	})
}

func (shaman *Shaman) totemicFocusFactor() float64 {
	return 1 - .05*float64(shaman.Talents.TotemicFocus)
}

// restorativeTotemsModifier is Restorative Totems' bonus to Healing Stream Totem's healing.
//
// The talent's other half, 5% a point on Mana Spring Totem, is in water_totems.go for the
// totems we drop ourselves. Another shaman's Mana Spring is the raid buff in buffs.go, where
// "Improved" stands for that shaman's 5/5, and our own points don't touch it.
func (shaman *Shaman) restorativeTotemsModifier() float64 {
	return .1 * float64(shaman.Talents.RestorativeTotems)
}

// improvedHealingWaveReduction is Improved Healing Wave's 0.1 sec off Healing Wave's cast a
// point (unchanged in Forever, 16182).
func (shaman *Shaman) improvedHealingWaveReduction() time.Duration {
	return time.Duration(shaman.Talents.ImprovedHealingWave) * 100 * time.Millisecond
}

// healingWayMultiplier is Forever's Healing Way: Healing Wave heals 8, 17 or 25% more, always
// (the 70338 talent curve for 29206). Classic's stacking buff on the target is gone.
func (shaman *Shaman) healingWayMultiplier() float64 {
	return 1 + []float64{0, .08, .17, .25}[shaman.Talents.HealingWay]
}

// purificationMultiplier is Purification's 2% more healing a point on every heal (16178). It
// multiplies with Healing Way, as the sim does with the shaman's other percent bonuses of
// the same kind (shaman_audit.md 5.6).
func (shaman *Shaman) purificationMultiplier() float64 {
	return 1 + .02*float64(shaman.Talents.Purification)
}

// purificationCastTimeReduction is Purification's 0.1 sec off Healing Wave's and Chain Heal's
// cast a point, from the class tuning of 2026-12-15 (Blizzard's post t/2447984; hotfix push 115007
// adds 16178's effect 2, a flat cast time modifier of -500 ms on curve 129555: -100 to -500 ms by
// rank). Its 2% more healing a point stays. Behind core.ForeverDec15Tuning.
func (shaman *Shaman) purificationCastTimeReduction() time.Duration {
	if !shaman.dec15Tuning() {
		return 0
	}
	return time.Duration(shaman.Talents.Purification) * 100 * time.Millisecond
}

// tidalFocusCostCut is Tidal Focus's share off our healing spells' mana: 2% a point from the
// class tuning of 2026-12-15 (Blizzard's post t/2447984; hotfix push 115007 moves 16179's curve
// 85321 to -2 / -4 / -6 / -8 / -10), 1% before. Its hit chance is unchanged.
func (shaman *Shaman) tidalFocusCostCut() float64 {
	if shaman.dec15Tuning() {
		return .02 * float64(shaman.Talents.TidalFocus)
	}
	return .01 * float64(shaman.Talents.TidalFocus)
}

// healingFocusChance is Healing Focus's chance for a hit not to push back a heal: 23, 47 and
// 70% for 1 to 3 points in Forever (70338 curve for 16181; Classic had 5 points of 14%).
func (shaman *Shaman) healingFocusChance() float64 {
	return []float64{0, .23, .47, .70}[shaman.Talents.HealingFocus]
}

// applyAncestralHealing: after a crit from one of our heals, its target has 8, 17 or 25% more
// armor for 15 sec (curve 85318 for 16176). The buff 16177 is aura 101 (MOD_RESISTANCE_PCT) on
// armor, the priest's Inspiration (14893) aura, which raises all armor; the "from items" talents
// (Toughness 12299, 20143) are aura 142. 16177's tooltip says "from items", the talent's (16176)
// "Increases your target's armor value": the sim follows the aura (healer_mechanics-20261104-3;
// 2026-11-03 to 11-04 it raised armor from items only). The buff is one spell, so another
// shaman's on the same player is the same buff, refreshed.
func (shaman *Shaman) applyAncestralHealing() {
	if shaman.Talents.AncestralHealing == 0 {
		return
	}
	armorMultiplier := 1 + []float64{0, .08, .17, .25}[shaman.Talents.AncestralHealing]

	buffs := shaman.NewRaidAuraArray(func(target *core.Unit) *core.Aura {
		if shaman.Env.Raid.GetPlayerFromUnit(target) == nil {
			return nil
		}
		return target.GetOrRegisterAura(core.Aura{
			Label: "Ancestral Fortitude",
			// One buff spell for every rank in Forever (16177, 8% that the talent's curve scales).
			ActionID: core.ActionID{SpellID: 16177},
			Duration: time.Second * 15,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				aura.Unit.PseudoStats.ArmorMultiplier *= armorMultiplier
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				aura.Unit.PseudoStats.ArmorMultiplier /= armorMultiplier
			},
		})
	})

	core.MakePermanent(shaman.RegisterAura(core.Aura{
		Label: "Ancestral Healing",
		OnHealDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.DidCrit() && spell.ProcMask.Matches(core.ProcMaskSpellHealing) {
				if buff := buffs.Get(result.Target); buff != nil && !result.Target.IsDead() {
					buff.Activate(sim)
				}
			}
		},
	}))
}
