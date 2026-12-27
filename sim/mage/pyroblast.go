package mage

import (
	"fmt"
	"time"

	"github.com/wowsims/classic/sim/core"
)

const PyroblastRanks = 8

var PyroblastSpellId = [PyroblastRanks + 1]int32{0, 11366, 12505, 12522, 12523, 12524, 12525, 12526, 18809}

// Damage at each rank's cap (or at 60) and its growth per level up to there, from the Forever
// client (1.60.1.70338; the direct damage from 1.60.1.71542). Rank 8 is 577 to 717 plus 212 over
// 12 sec (Classic 716 to 890 plus 268). The Dec 22 hotfix (71542) raised every rank's direct
// damage and growth per level, not the DoT: rank 8 was 520 to 646 (user ruling 2026-12-27,
// Forever's Warcraft Logs: 584 -> 657.6 at 60).
var PyroblastBaseDamage = [PyroblastRanks + 1][]float64{{0}, {110.74, 146.86}, {138.81, 181.99}, {197.87, 253.73}, {253.53, 322.87}, {320.47, 405.53}, {405.25, 508.35}, {494.94, 618.66}, {576.9, 717.1}}
var PyroblastScaling = [PyroblastRanks + 1]core.RankScaling{{}, {24, 1.7}, {30, 1.9}, {36, 2.3}, {42, 2.7}, {48, 3}, {54, 3.3}, {60, 3.8}, {}}
var PyroblastDotDamage = [PyroblastRanks + 1]float64{0, 44, 56, 76, 100, 124, 152, 184, 212}
var PyroblastManaCost = [PyroblastRanks + 1]float64{0, 125, 150, 195, 240, 285, 335, 385, 440}
var PyroblastLevel = [PyroblastRanks + 1]int{0, 20, 24, 30, 36, 42, 48, 54, 60}

func (mage *Mage) registerPyroblastSpell() {
	if !mage.Talents.Pyroblast {
		return
	}

	mage.Pyroblast = make([]*core.Spell, PyroblastRanks+1)

	for rank := 1; rank <= PyroblastRanks; rank++ {
		config := mage.newPyroblastSpellConfig(rank)

		if config.RequiredLevel <= int(mage.Level) {
			mage.Pyroblast[rank] = mage.GetOrRegisterSpell(config)
		}
	}
}

func (mage *Mage) newPyroblastSpellConfig(rank int) core.SpellConfig {

	numTicks := int32(4)
	tickLength := time.Second * 3

	spellId := PyroblastSpellId[rank]
	baseDamageLow := PyroblastScaling[rank].At(PyroblastBaseDamage[rank][0], mage.Level)
	baseDamageHigh := PyroblastScaling[rank].At(PyroblastBaseDamage[rank][1], mage.Level)
	baseDotDamage := PyroblastDotDamage[rank] / float64(numTicks)
	manaCost := PyroblastManaCost[rank]
	level := PyroblastLevel[rank]

	spellCoeff := 1.0
	// 15% a tick, the client's coefficient on the periodic effect.
	dotCoeff := .15
	castTime := time.Second * 6

	actionID := core.ActionID{SpellID: spellId}

	spellConfig := core.SpellConfig{
		ActionID:    actionID,
		SpellCode:   SpellCode_MagePyroblast,
		SpellSchool: core.SpellSchoolFire,
		DefenseType: core.DefenseTypeMagic,
		ProcMask:    core.ProcMaskSpellDamage,
		// EV-0092, EV-0142: its DoT's ticks meet the target's full resistance and take the Spell
		// Piercing bonus in full (175 of 632 ticks binned against the casters' 27.3% direct rate;
		// resisted share 0.98 of the target's), where other DoTs meet a tenth.
		Flags:        SpellFlagMage | core.SpellFlagAPL | core.SpellFlagFullResistanceTicks,
		MissileSpeed: 24,

		RequiredLevel: level,
		Rank:          rank,

		ManaCost: core.ManaCostOptions{
			FlatCost: manaCost,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD:      core.GCDDefault,
				CastTime: castTime,
			},
		},

		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		BonusCoefficient: spellCoeff,

		Dot: core.DotConfig{
			Aura: core.Aura{
				Label:    fmt.Sprintf("Pyroblast (Rank %d)", rank),
				ActionID: actionID.WithTag(1),
			},
			NumberOfTicks:    numTicks,
			TickLength:       tickLength,
			BonusCoefficient: dotCoeff,
			OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
				dot.Snapshot(target, baseDotDamage, isRollover)
			},
			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
			},
		},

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

	return spellConfig
}
