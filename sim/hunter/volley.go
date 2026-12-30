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
			// Cast speed doesn't shorten the waves: 6 waves 1 s apart over 6 s, haste or not (user ruling
			// 2026-12-30). In Forever's Warcraft Logs since the Dec 17 hotfix, two audits, the waves under
			// Warchief's Blessing (15% cast speed) come 999.9 to 1000.5 ms apart, 6 of them, the last at
			// 6.015 s, and a wave hits as hard hasted as not (0.989 [0.965, 1.008]). Our logs before it had
			// them every 0.87 s with the channel still 6 s (user ruling 2026-12-22), as ours did from then
			// to 2026-12-30. wowsims/forever's volley.go hastes them and shortens the channel.
			BonusCoefficient: bonusCoefficient,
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
			// Auto Shot waits out the whole channel.
			hunter.Unit.AutoAttacks.DelayRangedUntil(sim, sim.CurrentTime+spell.AOEDot().FreshDuration())
			spell.AOEDot().Apply(sim)
		},
	}
}
