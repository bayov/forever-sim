package hunter

import (
	"fmt"
	"time"

	"github.com/wowsims/classic/sim/core"
)

// VolleyCooldown is Forever's Volley cooldown since Blizzard's 2026-12-04 class tuning (t/2438971),
// live Dec 4 (none before).
const VolleyCooldown = 30 * time.Second

// VolleyRAPPerTick is the ranged attack power share of each Forever Volley tick (getVolleyConfig).
const VolleyRAPPerTick = 0.03

func (hunter *Hunter) registerVolleySpell() {
	for rank := 3; rank >= 1; rank-- {
		config := hunter.getVolleyConfig(rank)

		if config.RequiredLevel <= int(hunter.Level) {
			hunter.Volley = hunter.GetOrRegisterSpell(config)
			return
		}
	}
}

// Forever's Volley (beta client, build 1.60.1.70338) had no cooldown (Classic 1 min); Blizzard
// 2026-12-04 class tuning (t/2438971), live Dec 4, gives it a 30 sec cooldown. It hits
// harder: 70/91/112 a second by rank (Classic 50/65/80), from the spells it fires each tick
// (1279721, 1279719 and 1279715), plus 0.03 x ranged attack power, the client's coefficient on
// the cast spell's first effect, read when the channel starts as the base is (user ruling
// 2026-12-23, Forever's Warcraft Logs: 11 hunters, 120 channels, 1,901 ticks fit within 0.6%, 10
// of 11; before, it took Classic's 0.056 x spell power, which a hunter doesn't have). Each tick is
// a ranged attack that can crit, so Mortal Shots and Barrage count; Ranged Weapon Specialization
// doesn't (talents.go).
// Volley activates no procs (Blizzard hotfix 2026-11-11), its cast or its ticks: before it, Touch
// of the Grave (CallbackOnCastComplete, ProcMaskDirect) could go off on the cast. It keeps
// ProcMaskRangedSpecial. Moving cancels the channel (movement.go), as the hotfix says.
func (hunter *Hunter) getVolleyConfig(rank int) core.SpellConfig {
	spellId := [4]int32{0, 1510, 14294, 14295}[rank]
	baseDamage := [4]float64{0, 70, 91, 112}[rank]
	manaCost := [4]float64{0, 350, 420, 490}[rank]
	level := [4]int{0, 40, 50, 58}[rank]
	cd := core.Cooldown{}
	bonusCoefficient, rapPerTick := .056, 0.0
	if hunter.Env.IsForever() {
		cd = core.Cooldown{Timer: hunter.NewTimer(), Duration: VolleyCooldown}
		bonusCoefficient, rapPerTick = 0, VolleyRAPPerTick
	}

	return core.SpellConfig{
		SpellCode:   SpellCode_HunterVolley,
		ActionID:    core.ActionID{SpellID: spellId},
		SpellSchool: core.SpellSchoolArcane,
		DefenseType: core.DefenseTypeRanged,
		ProcMask:    core.ProcMaskRangedSpecial,
		Flags:       core.SpellFlagChanneled | core.SpellFlagAPL | core.SpellFlagNoProcs,

		RequiredLevel: level,
		Rank:          rank,

		ManaCost: core.ManaCostOptions{
			FlatCost: manaCost,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
			CD: cd,
		},
		ExtraCastCondition: func(sim *core.Simulation, target *core.Unit) bool {
			return hunter.inRangedRange()
		},

		Dot: core.DotConfig{
			IsAOE: true,
			Aura: core.Aura{
				Label: fmt.Sprintf("Volley (Rank %d)", rank),
			},
			NumberOfTicks: 6,
			TickLength:    time.Second * 1,
			// Under Forever the channel keeps its full 6 s under haste: cast speed only shortens the tick
			// period, and Volley ticks every hasted period while the 6 s last, floor(6 s / period) times
			// (user ruling 2026-12-22; our Forever logs under Warchief's Blessing, 15% cast speed: 215 of
			// 237 channels tick at 0.87 s against 5 of 874 without it, the channel aura still lasts 6.0 s,
			// full channels mostly have 6 ticks, 53 against 20 with 7, and a hunter at 16.7% gets 7).
			// Ranged haste (Quick Shots, Rapid Fire) does nothing to it. Before, and in wowsims/forever's
			// volley.go (HasteReducesDuration), the 6 waves stayed and the channel ended sooner.
			AffectedByCastSpeed:     hunter.Env.IsForever(),
			KeepsDurationUnderHaste: true,
			BonusCoefficient:        bonusCoefficient,
			OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
				dot.Snapshot(target, baseDamage+rapPerTick*dot.Spell.RangedAttackPower(target, false), isRollover)
			},
			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				for _, aoeTarget := range sim.Encounter.ActiveTargetUnits {
					dot.CalcAndDealPeriodicSnapshotDamage(sim, aoeTarget, dot.OutcomeTickPhysicalCrit)
				}
			},
		},

		CritDamageBonus:  hunter.mortalShots(),
		DamageMultiplier: hunter.barrageMultiplier(),
		ThreatMultiplier: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			// Auto Shot waits out the whole channel, its full 6 s under haste too.
			hunter.Unit.AutoAttacks.DelayRangedUntil(sim, sim.CurrentTime+spell.AOEDot().FreshDuration())
			spell.AOEDot().Apply(sim)
		},
	}
}
