package warlock

import (
	"strconv"
	"time"

	"github.com/wowsims/classic/sim/core"
)

// The talent teaches rank 1 and the trainer the other three (client: learned at 30, 38, 48
// and 58).
func (warlock *Warlock) getSiphonLifeBaseConfig(rank int) core.SpellConfig {
	data := siphonLifeRanks[rank]
	baseDamage := data.damageAt(warlock.Level)
	spellId := data.SpellID
	manaCost := data.Cost
	level := data.Level

	spellCoeff := data.Coef
	actionID := core.ActionID{SpellID: spellId}
	healthMetrics := warlock.NewHealthMetrics(actionID)

	// Binary in Classic. Under Forever its ticks are partly resisted in tenths like the other
	// damage over time spells, and its cast's hit roll is a plain spell's (user ruling 2026-12-22:
	// 9 of its ticks on resisting mobs lost exactly 9 to 10%, Warcraft Logs).
	binary := core.SpellFlagBinary
	if warlock.Env.IsForever() {
		binary = core.SpellFlagNone
	}

	return core.SpellConfig{
		ActionID:      actionID,
		SpellCode:     SpellCode_WarlockSiphonLife,
		SpellSchool:   core.SpellSchoolShadow,
		DefenseType:   core.DefenseTypeMagic,
		ProcMask:      core.ProcMaskSpellDamage,
		Flags:         core.SpellFlagAPL | core.SpellFlagResetAttackSwing | binary | WarlockFlagAffliction,
		RequiredLevel: level,
		Rank:          rank,

		ManaCost: core.ManaCostOptions{
			FlatCost: manaCost,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
		},

		DamageMultiplierAdditive: 1,
		DamageMultiplier:         1,
		ThreatMultiplier:         1,

		Dot: core.DotConfig{
			Aura: core.Aura{
				Label: "SiphonLife-" + warlock.Label + strconv.Itoa(rank),
			},
			NumberOfTicks:       10,
			TickLength:          3 * time.Second,
			AffectedByCastSpeed: false,
			BonusCoefficient:    spellCoeff,

			OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
				dot.Snapshot(target, baseDamage, isRollover)
			},
			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				// The target modifiers count per tick, like the warlock's other damage over time
				// spells, so the warlock's own Improved Shadow Bolt debuff only counts while it is
				// up (1.12's Siphon Life took them when it was cast).
				result := dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)

				// What it drains heals for less on a higher level target (core.LevelPayoutShare).
				health := result.Damage * warlock.RaidLevelPayoutShare(target)
				warlock.GainHealth(sim, health, healthMetrics)
			},
		},

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHitNoHitCounter)
			if result.Landed() {
				dot := spell.Dot(target)
				dot.Apply(sim)
			}
		},
		ExpectedTickDamage: func(sim *core.Simulation, target *core.Unit, spell *core.Spell, useSnapshot bool) *core.SpellResult {
			if useSnapshot {
				dot := spell.Dot(target)
				return dot.CalcSnapshotDamage(sim, target, spell.OutcomeExpectedMagicAlwaysHit)
			} else {
				return spell.CalcPeriodicDamage(sim, target, baseDamage, spell.OutcomeExpectedMagicAlwaysHit)
			}
		},
	}
}

func (warlock *Warlock) registerSiphonLifeSpell() {
	if !warlock.Talents.SiphonLife {
		return
	}

	warlock.SiphonLife = make([]*core.Spell, 0)
	for rank := 1; rank < len(siphonLifeRanks); rank++ {
		config := warlock.getSiphonLifeBaseConfig(rank)

		if config.RequiredLevel <= int(warlock.Level) {
			warlock.SiphonLife = append(warlock.SiphonLife, warlock.GetOrRegisterSpell(config))
		}
	}
}
