package mage

import (
	"fmt"
	"time"

	"github.com/wowsims/classic/sim/core"
)

const FireballRanks = 12

var FireballSpellId = [FireballRanks + 1]int32{0, 133, 143, 145, 3140, 8400, 8401, 8402, 10148, 10149, 10150, 10151, 25306}

// Damage at each rank's cap (or at 60), its growth per level up to there, and the spell power
// coefficient, from the Forever client (1.60.1.70338, wago.tools SpellEffect and SpellLevels; the
// direct damage from 1.60.1.71542). Forever cut the top ranks: rank 12 is 480 to 612 (Classic 596
// to 760) with a 60 damage DoT (Classic 76), at the same full coefficient. The low ranks keep close
// to full coefficients instead of the 1.12 penalty for spells learned below level 20. The Dec 22
// hotfix (71542) raised every rank's direct damage and most ranks' growth per level, not the DoT:
// ranks 11 and 12 were 397 to 505 and 425 to 541 (user ruling 2026-12-27, Forever's Warcraft Logs:
// rank 11 447 -> 504 at 60; rank 12 not measured).
var FireballBaseDamage = [FireballRanks + 1][]float64{{0}, {16.18, 25.42}, {30.35, 44.05}, {51.15, 70.45}, {76.44, 105.56}, {121.43, 163.37}, {155.25, 206.75}, {191.38, 251.42}, {239.8, 312.2}, {305.39, 394.21}, {381.58, 489.22}, {448.44, 571.56}, {479.96, 612.04}}
var FireballScaling = [FireballRanks + 1]core.RankScaling{{}, {5, 0.2}, {10, 0.3}, {16, 0.7}, {22, 1}, {28, 1.6}, {34, 2}, {40, 2.6}, {46, 2.5}, {52, 2.7}, {58, 3.1}, {}, {}}
var FireballDotDamage = [FireballRanks + 1]float64{0, 2, 3, 6, 12, 16, 24, 24, 32, 40, 48, 56, 60}
var FireballSpellCoeff = [FireballRanks + 1]float64{0, .429, .571, .714, .857, 1, 1, 1, 1, 1, 1, 1, 1}
var FireballCastTime = [FireballRanks + 1]int32{0, 1500, 2000, 2500, 3000, 3500, 3500, 3500, 3500, 3500, 3500, 3500, 3500}
var FireballManaCost = [FireballRanks + 1]float64{0, 30, 45, 65, 95, 140, 185, 220, 260, 305, 350, 395, 410}
var FireballLevel = [FireballRanks + 1]int{0, 1, 6, 12, 18, 24, 30, 36, 42, 48, 54, 60, 60}

// The DoT ticks every 2 sec for the rank's duration (4 sec for rank 1, 6 sec for ranks 2 and 3, 8 sec after).
var FireballDotTicks = [FireballRanks + 1]int32{0, 2, 3, 3, 4, 4, 4, 4, 4, 4, 4, 4, 4}

func (mage *Mage) registerFireballSpell() {
	mage.Fireball = make([]*core.Spell, FireballRanks+1)

	maxRank := core.TernaryInt(mage.Env.IncludeAQRanks(), FireballRanks, FireballRanks-1)
	for rank := 1; rank <= maxRank; rank++ {
		config := mage.newFireballSpellConfig(rank)

		if config.RequiredLevel <= int(mage.Level) {
			mage.Fireball[rank] = mage.GetOrRegisterSpell(config)
		}
	}
}

func (mage *Mage) newFireballSpellConfig(rank int) core.SpellConfig {
	numTicks := FireballDotTicks[rank]
	tickLength := time.Second * 2

	spellId := FireballSpellId[rank]
	baseDamageLow := FireballScaling[rank].At(FireballBaseDamage[rank][0], mage.Level)
	baseDamageHigh := FireballScaling[rank].At(FireballBaseDamage[rank][1], mage.Level)
	baseDotDamage := FireballDotDamage[rank] / float64(numTicks)
	spellCoeff := FireballSpellCoeff[rank]
	castTime := FireballCastTime[rank]
	manaCost := FireballManaCost[rank]
	level := FireballLevel[rank]

	actionID := core.ActionID{SpellID: spellId}

	return core.SpellConfig{
		ActionID:     actionID,
		SpellCode:    SpellCode_MageFireball,
		SpellSchool:  core.SpellSchoolFire,
		DefenseType:  core.DefenseTypeMagic,
		ProcMask:     core.ProcMaskSpellDamage,
		Flags:        core.SpellFlagAPL | SpellFlagMage,
		MissileSpeed: 24,

		RequiredLevel: level,
		Rank:          rank,

		ManaCost: core.ManaCostOptions{
			FlatCost: manaCost,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD:      core.GCDDefault,
				CastTime: time.Millisecond*time.Duration(castTime) - time.Millisecond*100*time.Duration(mage.Talents.Accelerant),
			},
		},

		Dot: core.DotConfig{
			Aura: core.Aura{
				Label:    fmt.Sprintf("Fireball (Rank %d)", rank),
				ActionID: actionID.WithTag(1),
			},
			NumberOfTicks: numTicks,
			TickLength:    tickLength,
			OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
				dot.Snapshot(target, baseDotDamage, isRollover)
			},
			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
			},
		},

		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		BonusCoefficient: spellCoeff,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			baseDamage := sim.Roll(baseDamageLow, baseDamageHigh)
			result := spell.CalcDamage(sim, target, baseDamage, spell.OutcomeMagicHitAndCrit)
			spell.WaitTravelTime(sim, func(sim *core.Simulation) {
				spell.DealDamage(sim, result)

				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
			})
		},
	}
}
