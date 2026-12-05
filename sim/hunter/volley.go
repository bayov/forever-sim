package hunter

import (
	"fmt"
	"time"

	"github.com/wowsims/classic/sim/core"
)

// VolleyCooldown is Forever's Volley cooldown since Blizzard's 2026-12-04 class tuning (t/2438971),
// live Dec 4 (none before).
const VolleyCooldown = 30 * time.Second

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
// (1279721, 1279719 and 1279715). Each tick is a ranged attack that can crit, so Mortal Shots and
// Barrage count. The spell power coefficient is Classic's, a hunter has no spell power.
// Volley activates no procs (Blizzard hotfix 2026-11-11), its cast or its ticks: before it, Touch
// of the Grave (CallbackOnCastComplete, ProcMaskDirect) could go off on the cast. It keeps
// ProcMaskRangedSpecial, which Ranged Weapon Specialization reads. Moving cancels the channel
// (movement.go), as the hotfix says.
func (hunter *Hunter) getVolleyConfig(rank int) core.SpellConfig {
	spellId := [4]int32{0, 1510, 14294, 14295}[rank]
	baseDamage := [4]float64{0, 70, 91, 112}[rank]
	manaCost := [4]float64{0, 350, 420, 490}[rank]
	level := [4]int{0, 40, 50, 58}[rank]
	cd := core.Cooldown{}
	if hunter.Env.IsForever() {
		cd = core.Cooldown{Timer: hunter.NewTimer(), Duration: VolleyCooldown}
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
			// Under Forever, cast speed shortens the ticks and the channel with them, and the wave count
			// stays 6 (wowsims/forever's volley.go sets AffectedByCastSpeed and HasteReducesDuration).
			// Ranged haste does not. The user's ruling of 2026-11-18; to verify against a log.
			AffectedByCastSpeed:  hunter.Env.IsForever(),
			HasteReducesDuration: true,
			BonusCoefficient:     .056,
			OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
				dot.Snapshot(target, baseDamage, isRollover)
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
			// Auto Shot waits out the channel, hasted or not.
			hunter.Unit.AutoAttacks.DelayRangedUntil(sim, sim.CurrentTime+spell.AOEDot().FreshDuration())
			spell.AOEDot().Apply(sim)
		},
	}
}
