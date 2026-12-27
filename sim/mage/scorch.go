package mage

import (
	"time"

	"github.com/wowsims/classic/sim/core"
)

const ScorchRanks = 7

var ScorchSpellId = [ScorchRanks + 1]int32{0, 2948, 8444, 8445, 8446, 10205, 10206, 10207}

// Damage at each rank's cap (or at 60) and its growth per level up to there, from the Forever
// client (1.60.1.71542). Rank 7 is 186 to 220 at 60 (Classic 237 to 280). The Dec 22 hotfix
// (71542) raised every rank's damage and growth per level: rank 7 was 166 to 196 (user ruling
// 2026-12-27, Forever's Warcraft Logs: 185 -> 204 at 60).
var ScorchBaseDamage = [ScorchRanks + 1][]float64{{0}, {42.76, 52.44}, {60.15, 72.65}, {74, 88.8}, {99.48, 118.92}, {124.84, 147.96}, {159.23, 190.37}, {186.03, 219.57}}
var ScorchScaling = [ScorchRanks + 1]core.RankScaling{{}, {26, 0.9}, {32, 1.1}, {38, 1.1}, {44, 1.3}, {50, 1.6}, {56, 1.7}, {60, 1.9}}
var ScorchManaCost = [ScorchRanks + 1]float64{0, 50, 65, 80, 100, 115, 135, 150}
var ScorchLevel = [ScorchRanks + 1]int{0, 22, 28, 34, 40, 46, 52, 58}

func (mage *Mage) registerScorchSpell() {
	mage.Scorch = make([]*core.Spell, ScorchRanks+1)

	for rank := 1; rank <= ScorchRanks; rank++ {
		config := mage.getScorchConfig(rank)

		if config.RequiredLevel <= int(mage.Level) {
			mage.Scorch[rank] = mage.GetOrRegisterSpell(config)
		}
	}
}

func (mage *Mage) getScorchConfig(rank int) core.SpellConfig {
	spellId := ScorchSpellId[rank]
	baseDamageLow := ScorchScaling[rank].At(ScorchBaseDamage[rank][0], mage.Level)
	baseDamageHigh := ScorchScaling[rank].At(ScorchBaseDamage[rank][1], mage.Level)
	manaCost := ScorchManaCost[rank]
	level := ScorchLevel[rank]

	spellCoeff := .429
	debuffProcChance := []float64{0, .33, .67, 1}[mage.Talents.ImprovedScorch]

	return core.SpellConfig{
		ActionID:    core.ActionID{SpellID: spellId},
		SpellCode:   SpellCode_MageScorch,
		SpellSchool: core.SpellSchoolFire,
		DefenseType: core.DefenseTypeMagic,
		ProcMask:    core.ProcMaskSpellDamage,
		Flags:       core.SpellFlagAPL | SpellFlagMage,

		RequiredLevel: level,
		Rank:          rank,

		ManaCost: core.ManaCostOptions{
			FlatCost: manaCost,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD:      core.GCDDefault,
				CastTime: time.Millisecond * 1500,
			},
		},

		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		BonusCoefficient: spellCoeff,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			baseDamage := sim.Roll(baseDamageLow, baseDamageHigh)
			result := spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMagicHitAndCrit)

			// Since the 2026-09-24 build the vulnerability no longer rolls to be resisted on its
			// own, so it lands with every Scorch that hits.
			if result.Landed() && debuffProcChance > 0 && sim.RandomFloat("Improved Scorch") < debuffProcChance {
				aura := mage.ImprovedScorchAuras.Get(target)
				aura.Activate(sim)
				aura.AddStack(sim)
			}
		},

		RelatedAuras: []core.AuraArray{mage.ImprovedScorchAuras},
	}
}
