package mage

import (
	"fmt"
	"time"

	"github.com/wowsims/classic/sim/core"
)

const FlamestrikeRanks = 6

var FlamestrikeSpellId = [FlamestrikeRanks + 1]int32{0, 2120, 2121, 8422, 8423, 10215, 10216}

// Damage at each rank's cap and its growth per level up to there, from the Forever client
// (1.60.1.70338), and the DoT from its tooltips. Rank 6 is 381 to 466 plus 332 over 8 sec
// (Classic 340), and rank 1 has the full 15.7%. The DoT's ticks are the area trigger's own spells
// (1279983 to 1279990), 3.2% a tick on every rank.
var FlamestrikeBaseDamage = [FlamestrikeRanks + 1][]float64{{0}, {54.6, 71.4}, {99.52, 126.48}, {158.45, 197.55}, {225.81, 279.19}, {297.72, 367.28}, {381.12, 466.48}}
var FlamestrikeScaling = [FlamestrikeRanks + 1]core.RankScaling{{}, {21, 0.6}, {29, 0.8}, {37, 1}, {45, 1.3}, {53, 1.5}, {60, 1.7}}
var FlamestrikeDotDamage = [FlamestrikeRanks + 1]float64{0, 44, 84, 132, 188, 256, 332}
var FlamestrikeSpellCoeff = [FlamestrikeRanks + 1]float64{0, .157, .157, .157, .157, .157, .157}
var FlamestrikeDotCoeff = [FlamestrikeRanks + 1]float64{0, .032, .032, .032, .032, .032, .032}
var FlamestrikeManaCost = [FlamestrikeRanks + 1]float64{0, 195, 330, 490, 650, 815, 990}
var FlamestrikeLevel = [FlamestrikeRanks + 1]int{0, 16, 24, 32, 40, 48, 56}

func (mage *Mage) registerFlamestrikeSpell() {
	mage.Flamestrike = make([]*core.Spell, FlamestrikeRanks+1)

	for rank := 1; rank <= FlamestrikeRanks; rank++ {
		config := mage.newFlamestrikeSpellConfig(rank)

		if config.RequiredLevel <= int(mage.Level) {
			mage.Flamestrike[rank] = mage.GetOrRegisterSpell(config)
		}
	}
}

func (mage *Mage) newFlamestrikeSpellConfig(rank int) core.SpellConfig {
	numTicks := int32(4)
	tickLength := time.Second * 2

	spellId := FlamestrikeSpellId[rank]
	baseDamageLow := FlamestrikeScaling[rank].At(FlamestrikeBaseDamage[rank][0], mage.Level)
	baseDamageHigh := FlamestrikeScaling[rank].At(FlamestrikeBaseDamage[rank][1], mage.Level)
	baseDotDamage := FlamestrikeDotDamage[rank] / float64(numTicks)
	spellCoeff := FlamestrikeSpellCoeff[rank]
	dotCoeff := FlamestrikeDotCoeff[rank]
	manaCost := FlamestrikeManaCost[rank]
	level := FlamestrikeLevel[rank]

	castTime := time.Second * 3

	// Under Forever the cast's own hit (10216 at rank 6) is binary: its hit roll resists it whole and
	// one that lands takes no partial resist, as wowsims/forever derives from its area trigger effect
	// (spelldata IsBinary, EV-0142). The ground ticks still meet a tenth of the resist (user ruling
	// 2026-12-22; Forever's Warcraft Logs: 82 of 277 hits on resisting mobs resisted in full, none in
	// part). Before that the hit could not miss and rolled partial resists.
	flags := SpellFlagMage | core.SpellFlagAPL | core.SpellFlagKeepsSwingTimer // Do Not Reset Combat Timers in the client (Attributes[2] 0x20000 on every rank)
	isForever := mage.Env.IsForever()
	if isForever {
		flags |= core.SpellFlagBinary | core.SpellFlagBinaryPartialTicks
	}

	return core.SpellConfig{
		ActionID:    core.ActionID{SpellID: spellId},
		SpellSchool: core.SpellSchoolFire,
		DefenseType: core.DefenseTypeMagic,
		ProcMask:    core.ProcMaskSpellDamage,
		Flags:       flags,
		SpellCode:   SpellCode_MageFlamestrike,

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

		BonusCritRating: float64(5 * mage.Talents.ImprovedFlamestrike * core.CritRatingPerCritChance),

		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		BonusCoefficient: spellCoeff,

		Dot: core.DotConfig{
			IsAOE: true,
			Aura: core.Aura{
				Label: fmt.Sprintf("Flamestrike (Rank %d)", rank),
			},
			NumberOfTicks:    numTicks,
			TickLength:       tickLength,
			BonusCoefficient: dotCoeff,
			OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
				dot.Snapshot(target, baseDotDamage, isRollover)
			},
			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				for _, aoeTarget := range sim.Encounter.ActiveTargetUnits {
					// The burn gets no Fire Power (Forever's Warcraft Logs, 2026-12-21: 1279990 ticks the
					// same with up to 3 Fire effects on the target).
					mage.flamestrikeBurn = true
					result := dot.CalcSnapshotDamage(sim, aoeTarget, dot.OutcomeTick)
					mage.flamestrikeBurn = false
					dot.Spell.DealPeriodicDamage(sim, result)
				}
			},
		},

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			outcome := core.Ternary(isForever, spell.OutcomeMagicHitAndCrit, spell.OutcomeMagicCrit)
			for _, aoeTarget := range sim.Encounter.ActiveTargetUnits {
				baseDamage := sim.Roll(baseDamageLow, baseDamageHigh)
				spell.CalcAndDealDamage(sim, aoeTarget, baseDamage, outcome)
			}
			spell.AOEDot().Apply(sim)
		},
	}
}
