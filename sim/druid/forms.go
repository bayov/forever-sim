package druid

import (
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

type DruidForm uint8

const (
	Humanoid DruidForm = 1 << iota
	Bear
	Cat
	Moonkin
	Any = Humanoid | Bear | Cat | Moonkin
)

func (form DruidForm) Matches(other DruidForm) bool {
	return (form & other) != 0
}

func (druid *Druid) GetForm() DruidForm {
	return druid.form
}

func (druid *Druid) InForm(form DruidForm) bool {
	return druid.form.Matches(form)
}

// GetCatWeapon is what Cat Form attacks with. Under Forever the cat swings its equipped
// weapon's DPS at a 1.0 sec speed, and weapon damage abilities (Shred, Claw) use the same
// values: "While Shapeshifted, the Druid's melee auto attack DPS (Damage Per Second) while in
// Bear Form, Cat Form, or Dire Bear Form is now the same as the DPS of the Druid's equipped
// weapon. But the speed of attack is changed to 1.0 or 2.5 seconds, depending on the form.
// Abilities that deal weapon damage likewise use these damage values." (Blizzard's World of
// Warcraft: Forever class deep dive, Druid; client 1.60.1.70338 SpellShapeshiftForm gives Cat
// Form a 1000 ms CombatRoundTime.) The swing averages the weapon's DPS times 1.0 sec and
// spreads 20% either side of that: the client's DamageVariance of 0.4 for Cat Form (an
// assumption, as nothing shows the server's range; most weapons spread about that much
// anyway). The flat damage of weapon enchants (Striking, Impact) and stones goes on whole,
// after the scaling, as wowsims/forever has it (b5d2e0b992, a560405a65). Without a weapon, or
// outside Forever, the cat keeps the 1.12 paw. The Env is not set yet when the feral druid is
// built, so the feral spec swaps the paw for this in Initialize.
func (druid *Druid) GetCatWeapon() core.Weapon {
	if druid.Env != nil && druid.Env.IsForever() && druid.HasMHWeapon() {
		weapon := druid.WeaponFromMainHand()
		if weapon.SwingSpeed > 0 {
			average := weapon.DPS() * catSwingSpeed
			return core.Weapon{
				BaseDamageMin:        average*(1-catDamageVariance/2) + druid.catFlatWeaponDamage,
				BaseDamageMax:        average*(1+catDamageVariance/2) + druid.catFlatWeaponDamage,
				SwingSpeed:           catSwingSpeed,
				NormalizedSwingSpeed: catSwingSpeed,
				AttackPowerPerDPS:    core.DefaultAttackPowerPerDPS,
			}
		}
	}
	return classicCatPaw
}

// classicCatPaw is 1.12's Cat Form weapon, and the placeholder the feral druid is built with.
var classicCatPaw = core.Weapon{
	BaseDamageMin:        43.84,
	BaseDamageMax:        65.76,
	SwingSpeed:           1.0,
	NormalizedSwingSpeed: 1.0,
	AttackPowerPerDPS:    core.DefaultAttackPowerPerDPS,
}

// KeepFlatWeaponDamage takes the flat damage that weapon enchants and stones added to the
// placeholder paw (they are applied before Initialize), for GetCatWeapon to add whole.
func (druid *Druid) KeepFlatWeaponDamage() {
	druid.catFlatWeaponDamage = druid.AutoAttacks.MH().BaseDamageMin - classicCatPaw.BaseDamageMin
}

// humanoidWeapon is what the druid swings out of Cat Form: the equipped weapon with the flat
// damage of its enchant and stone, which KeepFlatWeaponDamage took off the paw.
func (druid *Druid) humanoidWeapon() core.Weapon {
	weapon := druid.WeaponFromMainHand()
	weapon.BaseDamageMin += druid.catFlatWeaponDamage
	weapon.BaseDamageMax += druid.catFlatWeaponDamage
	return weapon
}

// Func (druid *Druid) GetBearWeapon() core.Weapon {
// 	return core.Weapon{
// 		BaseDamageMin:        109,
// 		BaseDamageMax:        165,
// 		SwingSpeed:           2.5,
// 		NormalizedSwingSpeed: 2.5,
// 		AttackPowerPerDPS:    core.DefaultAttackPowerPerDPS,
// 	}
// }

// catSwingSpeed is Cat Form's attack speed, 1.0 sec.
const catSwingSpeed = 1.0

// catDamageVariance is Cat Form's DamageVariance in client 1.60.1.70338 (SpellShapeshiftForm 1).
const catDamageVariance = 0.4

// Predatory Strikes gives 50% of the level a point as attack power and Sharpened Claws 3%
// crit a point in the feral forms (1.60.1.70338, wago.tools rank curves). Sharpened Claws (16942)
// is aura 290, A_MOD_CRIT_PCT, so the crit is melee and spell crit both.
func (druid *Druid) GetFormShiftStats() stats.Stats {
	s := stats.Stats{
		stats.AttackPower: float64(druid.Talents.PredatoryStrikes) * 0.5 * float64(druid.Level),
		stats.MeleeCrit:   float64(druid.Talents.SharpenedClaws) * 3 * core.CritRatingPerCritChance,
		stats.SpellCrit:   float64(druid.Talents.SharpenedClaws) * 3 * core.SpellCritRatingPerCritChance,
	}
	/*
		if weapon := druid.GetMHWeapon(); weapon != nil {
			dps := (weapon.WeaponDamageMax+weapon.WeaponDamageMin)/2.0/weapon.SwingSpeed + druid.PseudoStats.BonusMHDps
			weapAp := weapon.Stats[stats.AttackPower] + weapon.Enchant.Stats[stats.AttackPower]
			fap := math.Floor((dps - 54.8) * 14)

			s[stats.AttackPower] += fap
			s[stats.AttackPower] += (fap + weapAp) * ((0.2 / 3) * float64(druid.Talents.PredatoryStrikes))
		}
	*/

	return s
}

func (druid *Druid) GetDynamicPredStrikeStats() stats.Stats {
	// Accounts for ap bonus for 'dynamic' enchants
	// just scourgebane currently, this is a bit hacky but is needed as the bonus varies based on current target
	// so has to be 'cached' differently
	s := stats.Stats{}
	if weapon := druid.GetMHWeapon(); weapon != nil {
		bonusAp := 0.0
		if weapon.Enchant.EffectID == 3247 && druid.CurrentTarget.MobType == proto.MobType_MobTypeUndead {
			bonusAp += 140
		}
		s[stats.AttackPower] += bonusAp * ((0.2 / 3) * float64(druid.Talents.PredatoryStrikes))
	}
	return s
}

// TODO: Classic feral and bear
func (druid *Druid) registerCatFormSpell() {
	actionID := core.ActionID{SpellID: 768}

	statBonus := druid.GetFormShiftStats().Add(stats.Stats{
		stats.AttackPower: float64(druid.Level) * 2,
	})

	agiApDep := druid.NewDynamicStatDependency(stats.Agility, stats.AttackPower, 1)
	feralApDep := druid.NewDynamicStatDependency(stats.FeralAttackPower, stats.AttackPower, 1)

	var hotwDep *stats.StatDependency
	if druid.Talents.HeartOfTheWild > 0 {
		// Forever's Heart of the Wild gives Cat Form 2% Strength a point (1.12 has 4%).
		hotwDep = druid.NewDynamicMultiplyStat(stats.Strength, 1.0+0.02*float64(druid.Talents.HeartOfTheWild))
	}

	clawWeapon := druid.GetCatWeapon()

	predBonus := stats.Stats{}

	druid.CatFormAura = druid.RegisterAura(core.Aura{
		Label:      "Cat Form",
		ActionID:   actionID,
		Duration:   core.NeverExpires,
		BuildPhase: core.Ternary(druid.StartingForm.Matches(Cat), core.CharacterBuildPhaseBase, core.CharacterBuildPhaseNone),
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			if !druid.Env.MeasuringStats && druid.form != Humanoid {
				druid.CancelShapeshift(sim)
			}
			druid.form = Cat
			druid.SetCurrentPowerBar(core.EnergyBar)

			druid.AutoAttacks.SetMH(clawWeapon)

			druid.PseudoStats.ThreatMultiplier *= 0.71
			druid.AddStatDynamic(sim, stats.Dodge, 2*float64(druid.Talents.FeralSwiftness))
			druid.SetShapeshift(aura)

			// A shift keeps the health share (core.KeepHealthShare), as Bear Form's does (bear.go).
			druid.KeepHealthShare(sim, func() {
				predBonus = druid.GetDynamicPredStrikeStats()
				druid.AddStatsDynamic(sim, predBonus)
				druid.AddStatsDynamic(sim, statBonus)
				druid.EnableDynamicStatDep(sim, agiApDep)
				druid.EnableDynamicStatDep(sim, feralApDep)
				if hotwDep != nil {
					druid.EnableDynamicStatDep(sim, hotwDep)
				}
			})

			if !druid.Env.MeasuringStats {
				druid.AutoAttacks.SetReplaceMHSwing(nil)
				druid.AutoAttacks.EnableAutoSwing(sim)
				druid.manageCooldownsEnabled()
				druid.UpdateManaRegenRates()
			}
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			druid.form = Humanoid
			druid.SetCurrentPowerBar(core.ManaBar)
			druid.lastCatEnergy = druid.CurrentEnergy()
			druid.leftCatAt = sim.CurrentTime

			if druid.TigersFuryAura != nil {
				druid.TigersFuryAura.Deactivate(sim)
			}

			druid.AutoAttacks.SetMH(druid.humanoidWeapon())

			druid.PseudoStats.ThreatMultiplier /= 0.71
			druid.AddStatDynamic(sim, stats.Dodge, -2*float64(druid.Talents.FeralSwiftness))
			druid.SetShapeshift(nil)

			druid.KeepHealthShare(sim, func() {
				druid.AddStatsDynamic(sim, predBonus.Invert())
				druid.AddStatsDynamic(sim, statBonus.Invert())
				druid.DisableDynamicStatDep(sim, agiApDep)
				druid.DisableDynamicStatDep(sim, feralApDep)
				if hotwDep != nil {
					druid.DisableDynamicStatDep(sim, hotwDep)
				}
			})

			if !druid.Env.MeasuringStats {
				druid.AutoAttacks.SetReplaceMHSwing(nil)
				druid.AutoAttacks.EnableAutoSwing(sim)
				druid.manageCooldownsEnabled()
				druid.UpdateManaRegenRates()

				//druid.TigersFuryAura.Deactivate(sim)
			}
		},
	})

	energyMetrics := druid.NewEnergyMetrics(actionID)

	// Forever's Furor (1.60.1.70338) gives back 20% a point of the Energy we had when we
	// left Cat Form, plus 2 Energy a point for each second out of it, up to 20 a point. 1.12
	// gave a 20% chance a point at 40 Energy, which powershifting was built on. Shifting
	// Power takes its place.
	furorShare := 0.2 * float64(druid.Talents.Furor)
	furorPerSecond := 2 * float64(druid.Talents.Furor)
	furorCap := 20 * float64(druid.Talents.Furor)

	// Forever's Wolfshead Helm gives its Energy on Shifting Power instead (shifting_power.go).
	hasWolfheadBonus := !druid.Env.IsForever() && druid.hasWolfsheadHelm()

	druid.CatForm = druid.RegisterSpell(Any, core.SpellConfig{
		ActionID: actionID,
		Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagAPL,

		ManaCost: core.ManaCostOptions{
			BaseCost: 0.55,
			Factor:   druid.naturalShapeshifterFactor(),
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
			IgnoreHaste: true,
			ModifyCast: func(sim *core.Simulation, spell *core.Spell, cast *core.Cast) {
				if druid.CatFormAura.IsActive() {
					cast.GCD = 0
					spell.Cost.Multiplier -= 100
				}
			},
		},

		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
			if druid.CatFormAura.IsActive() {
				druid.CancelShapeshift(sim)
				spell.Cost.Multiplier += 100
			} else {
				shiftEnergy := 0.0
				if druid.Talents.Furor > 0 && druid.leftCatAt >= 0 {
					outside := (sim.CurrentTime - druid.leftCatAt).Seconds()
					shiftEnergy = min(furorCap, furorShare*druid.lastCatEnergy+furorPerSecond*outside)
				}
				shiftEnergy = core.TernaryFloat64(hasWolfheadBonus, shiftEnergy+20, shiftEnergy)
				energyDelta := shiftEnergy - druid.CurrentEnergy()

				if energyDelta > 0 {
					druid.AddEnergy(sim, energyDelta, energyMetrics)
				} else {
					druid.SpendEnergy(sim, -energyDelta, energyMetrics)
				}

				druid.CatFormAura.Activate(sim)
			}
		},
	})
}

// func (druid *Druid) registerBearFormSpell() {
// 	actionID := core.ActionID{SpellID: 9634}
// 	healthMetrics := druid.NewHealthMetrics(actionID)

// 	statBonus := druid.GetFormShiftStats().Add(stats.Stats{
// 		stats.AttackPower: 3 * float64(druid.Level),
// 	})

// 	stamDep := druid.NewDynamicMultiplyStat(stats.Stamina, 1.25)

// 	var potpDep *stats.StatDependency
// 	if druid.Talents.ProtectorOfThePack > 0 {
// 		potpDep = druid.NewDynamicMultiplyStat(stats.AttackPower, 1.0+0.02*float64(druid.Talents.ProtectorOfThePack))
// 	}

// 	var hotwDep *stats.StatDependency
// 	if druid.Talents.HeartOfTheWild > 0 {
// 		hotwDep = druid.NewDynamicMultiplyStat(stats.Stamina, 1.0+0.02*float64(druid.Talents.HeartOfTheWild))
// 	}

// 	potpdtm := 1 - 0.04*float64(druid.Talents.ProtectorOfThePack)

// 	clawWeapon := druid.GetBearWeapon()
// 	predBonus := stats.Stats{}

// 	druid.BearFormAura = druid.RegisterAura(core.Aura{
// 		Label:      "Bear Form",
// 		ActionID:   actionID,
// 		Duration:   core.NeverExpires,
// 		BuildPhase: core.Ternary(druid.StartingForm.Matches(Bear), core.CharacterBuildPhaseBase, core.CharacterBuildPhaseNone),
// 		OnGain: func(aura *core.Aura, sim *core.Simulation) {
// 			if !druid.Env.MeasuringStats && druid.form != Humanoid {
// 				druid.CancelShapeshift(sim)
// 			}
// 			druid.form = Bear
// 			druid.SetCurrentPowerBar(core.RageBar)

// 			druid.AutoAttacks.SetMH(clawWeapon)

// 			druid.PseudoStats.ThreatMultiplier *= 2.1021
// 			druid.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical] *= 1.0 + 0.02*float64(druid.Talents.MasterShapeshifter)
// 			druid.PseudoStats.DamageTakenMultiplier *= potpdtm
//			Switch to using AddStat as PseudoStat is being removed
// 			druid.PseudoStats.BaseDodge += 0.02 * float64(druid.Talents.FeralSwiftness+druid.Talents.NaturalReaction)

// 			predBonus = druid.GetDynamicPredStrikeStats()
// 			druid.AddStatsDynamic(sim, predBonus)
// 			druid.AddStatsDynamic(sim, statBonus)
// 			druid.ApplyDynamicEquipScaling(sim, stats.Armor, druid.BearArmorMultiplier())
// 			if potpDep != nil {
// 				druid.EnableDynamicStatDep(sim, potpDep)
// 			}

// 			// Preserve fraction of max health when shifting
// 			healthFrac := druid.CurrentHealth() / druid.MaxHealth()
// 			druid.EnableDynamicStatDep(sim, stamDep)
// 			if hotwDep != nil {
// 				druid.EnableDynamicStatDep(sim, hotwDep)
// 			}
// 			druid.GainHealth(sim, healthFrac*druid.MaxHealth()-druid.CurrentHealth(), healthMetrics)

// 			if !druid.Env.MeasuringStats {
// 				druid.AutoAttacks.SetReplaceMHSwing(druid.ReplaceBearMHFunc)
// 				druid.AutoAttacks.EnableAutoSwing(sim)

// 				druid.manageCooldownsEnabled()
// 				druid.UpdateManaRegenRates()
// 			}
// 		},
// 		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
// 			druid.form = Humanoid
// 			druid.AutoAttacks.SetMH(druid.WeaponFromMainHand())

// 			druid.PseudoStats.ThreatMultiplier /= 2.1021
// 			druid.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical] /= 1.0 + 0.02*float64(druid.Talents.MasterShapeshifter)
// 			druid.PseudoStats.DamageTakenMultiplier /= potpdtm
//			Switch to using AddStat as PseudoStat is being removed
// 			druid.PseudoStats.BaseDodge -= 0.02 * float64(druid.Talents.FeralSwiftness+druid.Talents.NaturalReaction)

// 			druid.AddStatsDynamic(sim, predBonus.Invert())
// 			druid.AddStatsDynamic(sim, statBonus.Invert())
// 			druid.RemoveDynamicEquipScaling(sim, stats.Armor, druid.BearArmorMultiplier())
// 			if potpDep != nil {
// 				druid.DisableDynamicStatDep(sim, potpDep)
// 			}

// 			healthFrac := druid.CurrentHealth() / druid.MaxHealth()
// 			druid.DisableDynamicStatDep(sim, stamDep)
// 			if hotwDep != nil {
// 				druid.DisableDynamicStatDep(sim, hotwDep)
// 			}
// 			druid.RemoveHealth(sim, druid.CurrentHealth()-healthFrac*druid.MaxHealth())

// 			if !druid.Env.MeasuringStats {
// 				druid.AutoAttacks.SetReplaceMHSwing(nil)
// 				druid.AutoAttacks.EnableAutoSwing(sim)

// 				druid.manageCooldownsEnabled()
// 				druid.UpdateManaRegenRates()
// 				druid.EnrageAura.Deactivate(sim)
// 				druid.MaulQueueAura.Deactivate(sim)
// 			}
// 		},
// 	})

// 	rageMetrics := druid.NewRageMetrics(actionID)

// 	furorProcChance := []float64{0, 0.2, 0.4, 0.6, 0.8, 1}[druid.Talents.Furor]

// 	druid.BearForm = druid.RegisterSpell(Any, core.SpellConfig{
// 		ActionID: actionID,
// 		Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagAPL,

// 		ManaCost: core.ManaCostOptions{
// 			BaseCost:   0.55,
// 			Multiplier: (1 - 0.2*float64(druid.Talents.KingOfTheJungle)) * (1 - 0.1*float64(druid.Talents.NaturalShapeshifter)),
// 		},
// 		Cast: core.CastConfig{
// 			DefaultCast: core.Cast{
// 				GCD: core.GCDDefault,
// 			},
// 			IgnoreHaste: true,
// 		},

// 		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
// 			rageDelta := 0 - druid.CurrentRage()
// 			if sim.Proc(furorProcChance, "Furor") {
// 				rageDelta += 10
// 			}
// 			if rageDelta > 0 {
// 				druid.AddRage(sim, rageDelta, rageMetrics)
// 			} else if rageDelta < 0 {
// 				druid.SpendRage(sim, -rageDelta, rageMetrics)
// 			}
// 			druid.BearFormAura.Activate(sim)
// 		},
// 	})
// }

func (druid *Druid) manageCooldownsEnabled() {
	// Disable cooldowns not usable in form and/or delay others
	if druid.StartingForm.Matches(Cat | Bear) {
		for _, mcd := range druid.disabledMCDs {
			mcd.Enable()
		}
		druid.disabledMCDs = nil

		if druid.InForm(Humanoid) {
			// Disable cooldown that incurs a gcd, so we dont get stuck out of form when we dont need to (Greater Drums)
			for _, mcd := range druid.GetMajorCooldowns() {
				if mcd.Spell.DefaultCast.GCD > 0 {
					mcd.Disable()
					druid.disabledMCDs = append(druid.disabledMCDs, mcd)
				}
			}
		}
	}
}

// Moonkin Form under Forever (1.60.1.70338, wago.tools 24858): 35% of base mana, 360% more
// armor from items, the party's 3% crit aura (the raid buff, see AddRaidBuffs), and Omen of
// Clarity procs twice as often with half its cooldown (see applyOmenOfClarity). Since hotfix push
// 114344 Moonkin Form (Passive) 24905 also gives 10% more Arcane and Nature damage done (its new row
// 1375519: aura 79, misc 72, 10), which Moonfury's 2% a point used to give in any form.
func (druid *Druid) registerMoonkinFormSpell() {
	if !druid.Talents.MoonkinForm {
		return
	}

	actionID := core.ActionID{SpellID: 24858}
	const moonkinSchoolDamage = 1.1

	druid.MoonkinFormAura = druid.RegisterAura(core.Aura{
		Label:    "Moonkin Form",
		ActionID: actionID,
		Duration: core.NeverExpires,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			if !druid.Env.MeasuringStats && druid.form != Humanoid {
				druid.CancelShapeshift(sim)
			}
			druid.form = Moonkin
			druid.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexArcane] *= moonkinSchoolDamage
			druid.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexNature] *= moonkinSchoolDamage
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			druid.form = Humanoid
			druid.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexArcane] /= moonkinSchoolDamage
			druid.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexNature] /= moonkinSchoolDamage
		},
	})

	druid.MoonkinForm = druid.RegisterSpell(Any, core.SpellConfig{
		ActionID: actionID,
		Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagAPL,

		ManaCost: core.ManaCostOptions{
			BaseCost: 0.35,
			Factor:   druid.naturalShapeshifterFactor(),
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
			IgnoreHaste: true,
		},

		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
			druid.MoonkinFormAura.Activate(sim)
		},
	})
}
