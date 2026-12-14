package core

import (
	"math"

	"github.com/wowsims/classic/sim/core/proto"
)

// registerSwapStretches trades a boss between its tanks the way the logs' raids did
// (Target.tank_swap_stretch_seconds, docs/tank_sim.md, Tank swaps): it melees one tank for a
// stretch, then nobody for a gap, then the next stretch's tank. Each length is drawn from the logs'
// 10th, 50th and 90th percentiles. The first stretch is the main tank's (tank_index), each later one
// is with main_tank_share's chance, and otherwise the next living tank's, who taunts it (swapThreat).
// In a gap the boss's auto attacks stop, and its BossTarget and Tanks events don't land
// (raidDamageTargets): the abilities' rates are a second of tanking, so they come over his melee.
//
// With tank_swap_handoff_health a stretch also ends when a hit leaves its tank under that share of
// its health, if the other tank has more: that one taunts him at once for a stretch of its own, no
// gap between. The health is the real one in a healing fight. In a tank score's replay the tank's
// health is replayed at other HPS after the fight, so here it is the health the logs' healing keeps
// it at (swapHealth): the encounter's reactive rates when the scored tank has them, else its
// stand-in HPS, for every tank, the copy that has no healer too.
func (env *Environment) registerSwapStretches(target *Target, st *swapThreat) {
	unit := &target.Unit
	if env.swapGap == nil {
		env.swapGap = map[*Unit]bool{}
	}
	main := unit.CurrentTarget
	stopped := false
	var hit func(sim *Simulation, tank *Unit)
	shadows := env.swapShadows(target, func(sim *Simulation, tank *Unit) { hit(sim, tank) })
	share := func(sim *Simulation, tank *Unit) float64 {
		if h := shadows[tank]; h != nil {
			return h.share(sim)
		}
		return tank.CurrentHealth() / max(tank.MaxHealth(), 1)
	}
	// Each tank's health share after the last hit it took, for the log (the logs' handoffHealth).
	afterHit := map[*Unit]float64{}
	var pa *PendingAction
	schedule := func(sim *Simulation, wait float64, action func(sim *Simulation)) {
		pa = &PendingAction{NextActionAt: sim.CurrentTime + DurationFromSeconds(wait), OnAction: action}
		sim.AddPendingAction(pa)
	}
	var endStretch func(sim *Simulation)
	// startStretch turns him to holder, or with none to the tank the shares pick.
	startStretch := func(sim *Simulation, holder *Unit) {
		if holder == nil {
			holder = main
			if sim.RandomFloat("Tank Swap Holder") >= target.mainTankShare {
				holder = env.nextLivingTank(main)
			}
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
		if sim.Log != nil && unit.CurrentTarget != nil {
			unit.Log(sim, "Melees %s (at %.2f health)", unit.CurrentTarget.Label, share(sim, unit.CurrentTarget))
		}
		schedule(sim, swapLength(sim, "Tank Swap Stretch", target.tankSwapStretch), endStretch)
	}
	endStretch = func(sim *Simulation) {
		env.swapGap[unit] = true
		if aa := &unit.AutoAttacks; aa.enabled {
			aa.CancelAutoSwing(sim)
			stopped = true
		}
		if sim.Log != nil {
			if t := unit.CurrentTarget; t != nil {
				unit.Log(sim, "Melees nobody (%s at %.2f health)", t.Label, afterHit[t])
			}
		}
		schedule(sim, swapLength(sim, "Tank Swap Gap", target.tankSwapGap), func(sim *Simulation) { startStretch(sim, nil) })
	}

	// hit is a tank's health dropping: the stretch's tank under the handoff share hands him over.
	handoff := target.tankSwapHandoff
	hit = func(sim *Simulation, tank *Unit) {
		if sim.Log != nil {
			afterHit[tank] = share(sim, tank)
		}
		if handoff <= 0 || sim.CurrentTime < 0 || env.swapGap[unit] || unit.CurrentTarget != tank || tank.dead {
			return
		}
		mine := share(sim, tank)
		if mine >= handoff {
			return
		}
		other := env.nextLivingTank(tank)
		if other == nil || other == tank || share(sim, other) <= mine {
			return
		}
		if sim.Log != nil {
			unit.Log(sim, "Hands off (%s at %.2f health)", tank.Label, mine)
		}
		pa.Cancel(sim)
		startStretch(sim, other)
	}
	if shadows == nil {
		for _, tank := range env.RaidTanks {
			if tank != nil {
				tank := tank
				tank.swapDamaged = append(tank.swapDamaged, func(sim *Simulation, amount float64) { hit(sim, tank) })
			}
		}
	}

	unit.RegisterResetEffect(func(sim *Simulation) {
		st.reset()
		env.swapGap[unit] = false
		stopped = false
		for _, h := range shadows {
			h.reset(sim)
		}
		clear(afterHit)
		// The main tank holds him first (Target.Reset puts him back on tank_index's tank).
		schedule(sim, swapLength(sim, "Tank Swap Stretch", target.tankSwapStretch), endStretch)
	})
}

// swapHealth is a tank's health in a tank score's fight as the logs' healers would keep it, for the
// boss's handoffs (registerSwapStretches): it takes the tank's damage and heals it without a break
// at the logs' rate for its state, tanking (the boss swung at it in the last 2 s) or not, bleeding
// (a bleed ticked in the last second) or not. The logs' states (wclcli.py's heal_states) and
// tankScore.reactiveRate, which replays after the fight, look 2 s (1 s) either way; a fight can only
// look back, so here a stretch's tanking rate starts at its first swing, not 2 s before it, and a
// bleeding rate at the first tick. The difference is at most 2 s of the tanking rate's extra a stretch.
type swapHealth struct {
	unit   *Unit
	rates  *proto.ReactiveHealing
	flat   float64
	bleeds map[int32]bool

	health, last, lastSwing, lastBleed float64
}

// swapShadows gives each raid tank its swapHealth when a scored tank's health is a replay's, which
// takes the enemies' damage on it (the copy a tank score adds keeps its health: it has no healer)
// and calls hit after each; nil otherwise (a healing fight's tanks have real health).
func (env *Environment) swapShadows(target *Target, hit func(sim *Simulation, tank *Unit)) map[*Unit]*swapHealth {
	var ts *tankScore
	for _, tank := range env.RaidTanks {
		if tank != nil && tank.tankScore != nil && tank.tankScore.replay {
			ts = tank.tankScore
		}
	}
	if ts == nil {
		return nil
	}
	shadows := map[*Unit]*swapHealth{}
	for _, tank := range env.RaidTanks {
		if tank == nil {
			continue
		}
		h := &swapHealth{unit: tank, rates: ts.reactive, flat: ts.hps, bleeds: ts.bleeds}
		shadows[tank] = h
		tank.RegisterAura(Aura{
			Label:    "Tank Swap Health",
			Duration: NeverExpires,
			OnReset: func(aura *Aura, sim *Simulation) {
				aura.Activate(sim)
			},
			OnSpellHitTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
				if spell.Unit.Type != EnemyUnit {
					return
				}
				h.advance(sim)
				if spell.ActionID.OtherID == proto.OtherAction_OtherActionAttack {
					h.lastSwing = sim.CurrentTime.Seconds()
				}
				if result.Damage > 0 {
					h.damage(sim, result.Damage)
					hit(sim, h.unit)
				}
			},
			OnPeriodicDamageTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
				if spell.Unit.Type != EnemyUnit {
					return
				}
				h.advance(sim)
				if h.bleeds[spell.ActionID.SpellID] {
					h.lastBleed = sim.CurrentTime.Seconds()
				}
				if result.Damage > 0 {
					h.damage(sim, result.Damage)
					hit(sim, h.unit)
				}
			},
		})
	}
	return shadows
}

func (h *swapHealth) reset(sim *Simulation) {
	h.health = h.unit.MaxHealth()
	h.last = sim.CurrentTime.Seconds()
	h.lastSwing, h.lastBleed = math.Inf(-1), math.Inf(-1)
}

func (h *swapHealth) rate(tanking, bleeding bool) float64 {
	r := h.rates
	switch {
	case r == nil:
		return h.flat
	case tanking && bleeding && r.TankingBleeding > 0:
		return r.TankingBleeding
	case tanking:
		return r.Tanking
	case bleeding && r.OffBleeding > 0:
		return r.OffBleeding
	}
	return r.Off
}

// advance heals the tank up to now, the state changing where its last swing or tick runs out.
func (h *swapHealth) advance(sim *Simulation) {
	now := sim.CurrentTime.Seconds()
	for h.last < now {
		end := now
		tanking := h.last < h.lastSwing+2
		if tanking {
			end = min(end, h.lastSwing+2)
		}
		bleeding := h.last < h.lastBleed+1
		if bleeding {
			end = min(end, h.lastBleed+1)
		}
		h.health = min(h.unit.MaxHealth(), h.health+h.rate(tanking, bleeding)*(end-h.last)*h.unit.PseudoStats.HealingTakenMultiplier)
		h.last = end
	}
}

func (h *swapHealth) damage(sim *Simulation, amount float64) {
	h.advance(sim)
	h.health = max(0, h.health-amount)
}

func (h *swapHealth) share(sim *Simulation) float64 {
	h.advance(sim)
	return h.health / max(h.unit.MaxHealth(), 1)
}

// swapLength draws a length from its 10th, 50th and 90th percentiles: linear in the normal
// deviate on each side of the median, so a skewed spread stays skewed, kept within 2.5 deviates
// and at 0 or more.
func swapLength(sim *Simulation, label string, q []float64) float64 {
	return quantileDraw(q, math.Sqrt2*math.Erfinv(2*sim.RandomFloat(label)-1))
}
