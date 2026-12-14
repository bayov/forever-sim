package core

import (
	"math"
)

// registerSwapStretches trades a boss between its tanks the way the logs' raids did
// (Target.tank_swap_stretch_seconds, docs/tank_sim.md, Tank swaps): it melees one tank for a
// stretch, then nobody for a gap, then the next stretch's tank. Each length is drawn from the logs'
// 10th, 50th and 90th percentiles. The first stretch is the main tank's (tank_index), each later one
// is with main_tank_share's chance, and otherwise the next living tank's, who taunts it (swapThreat).
// In a gap the boss's auto attacks stop, and its BossTarget and Tanks events don't land
// (raidDamageTargets): the abilities' rates are a second of tanking, so they come over his melee.
func (env *Environment) registerSwapStretches(target *Target, st *swapThreat) {
	unit := &target.Unit
	if env.swapGap == nil {
		env.swapGap = map[*Unit]bool{}
	}
	main := unit.CurrentTarget
	stopped := false
	unit.RegisterResetEffect(func(sim *Simulation) {
		st.reset()
		env.swapGap[unit] = false
		stopped = false
		// The main tank holds him first (Target.Reset puts him back on tank_index's tank).
		pa := &PendingAction{NextActionAt: DurationFromSeconds(swapLength(sim, "Tank Swap Stretch", target.tankSwapStretch))}
		var startStretch func(sim *Simulation)
		endStretch := func(sim *Simulation) {
			env.swapGap[unit] = true
			if aa := &unit.AutoAttacks; aa.enabled {
				aa.CancelAutoSwing(sim)
				stopped = true
			}
			if sim.Log != nil {
				unit.Log(sim, "Melees nobody")
			}
			pa.NextActionAt = sim.CurrentTime + DurationFromSeconds(swapLength(sim, "Tank Swap Gap", target.tankSwapGap))
			pa.OnAction = startStretch
			sim.AddPendingAction(pa)
		}
		startStretch = func(sim *Simulation) {
			holder := main
			if sim.RandomFloat("Tank Swap Holder") >= target.mainTankShare {
				holder = env.nextLivingTank(main)
			}
			if holder == nil || holder.dead {
				holder = env.nextLivingTank(holder)
			}
			if holder != nil && holder != unit.CurrentTarget {
				if sim.Log != nil {
					unit.Log(sim, "Turns to %s", holder.Label)
				}
				st.taunt(sim, unit.CurrentTarget, holder)
				unit.CurrentTarget = holder
			}
			env.swapGap[unit] = false
			if stopped {
				stopped = false
				unit.AutoAttacks.EnableAutoSwing(sim)
			}
			pa.NextActionAt = sim.CurrentTime + DurationFromSeconds(swapLength(sim, "Tank Swap Stretch", target.tankSwapStretch))
			pa.OnAction = endStretch
			sim.AddPendingAction(pa)
		}
		pa.OnAction = endStretch
		sim.AddPendingAction(pa)
	})
}

// swapLength draws a length from its 10th, 50th and 90th percentiles: linear in the normal
// deviate on each side of the median, so a skewed spread stays skewed, kept within 2.5 deviates
// and at 0 or more.
func swapLength(sim *Simulation, label string, q []float64) float64 {
	z := math.Sqrt2 * math.Erfinv(2*sim.RandomFloat(label)-1)
	z = max(-2.5, min(2.5, z))
	const z90 = 1.2815515655446004
	if z < 0 {
		return max(0, q[1]+z/z90*(q[1]-q[0]))
	}
	return q[1] + z/z90*(q[2]-q[1])
}
