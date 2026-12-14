package core

import (
	"slices"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
)

// swapPartner is the second tank of a tank score's boss that trades tanks (docs/tank_sim.md, Tank
// swaps), kept virtual so the bench doesn't sim a second tank (the user's ruling, 2026-12-14: "fake
// second tank to avoid wasting performance on simming it"). It mirrors the scored tank, as the copy
// it replaces did: the same spec, stats and rotation, so the same intake and threat.
//
//   - Health (the handoffs, Target.tank_swap_handoff_health): a swapHealth like the scored tank's, at
//     its max health and healing taken, healed at the logs' rate for its state. While it holds the
//     boss he swings at it on his own swing timer (kept across a handoff, at once after a gap, as
//     he swung at the copy), each swing the next of the tape: what the scored tank took from his
//     swings while it held him (misses, dodges, parries and blocks included), in order, from a
//     random point of it. His BossTarget events
//     land on it live on their own timers (raid_damage.go), each the scored tank's mitigation of that
//     hit, rolled on the scored tank without dealing it, and their dots tick on it after it hands
//     him back, as on a real tank. What lands on every tank (Tanks and Everyone events) it takes when
//     the scored tank does, the same amount.
//   - Stacks (RaidDamageEvent.stack_multiplier, Kathris's bolts): its own count, for its own hits.
//   - Threat (swapThreat): its own, accruing at the scored tank's own rate so far in the same state
//     (holding him or not, in a gap or not), so a taunt back costs the scored tank what it did with
//     the copy.
//
//   - Debuffs (mirrorDebuffs): the scored tank's own debuffs on the boss, landed again on a schedule
//     mirrored from its casts, as the copy kept its own up.
//
// It exists only in a tank score's replay (the scored tank's health is replayed, tankScore.replay)
// with one raid tank and a boss with stretches (Target.tank_swap_stretch_seconds); a healing fight's
// two real tanks keep registerSwapStretches.
type swapPartner struct {
	boss, tank *Unit
	ts         *tankScore
	// key stands for the partner in swapThreat's map. It is never simmed.
	key    *Unit
	health *swapHealth
	// The scored tank's health, for the handoffs.
	own *swapHealth

	// holds: the boss's stretch is the partner's; held: the partner held him last (in a gap).
	holds, held bool

	// The tape: the boss's swings at the scored tank while it holds him outside a gap, each what it
	// took (0 for a miss, dodge or parry), in order.
	tape   []float64
	taping bool
	// The replay: the tape's swings on the partner at the boss's swing timer, the next from pos.
	replay *PendingAction
	pos    int

	// The scored tank's own threat (taunts left out) and time by state: [it holds or held him
	// last][a gap], the state it is in now and since when.
	ownThreat, ownTime [2][2]float64
	scoredHolder, gap  bool
	stateFrom          float64
	threatAt           float64
	ticker             *PendingAction

	hit func(sim *Simulation)
	// Its dots from the boss's events, by event, each a tick's pending action.
	dots map[int]*PendingAction
}

// partnerKind is how the partner takes a spell the scored tank takes (raid_damage.go marks them).
type partnerKind int8

const (
	partnerTape   partnerKind = iota // the boss's melee: on the tape
	partnerMirror                    // on every tank: the partner takes the same at once
	partnerLive                      // a BossTarget event: dealt to the partner live when it's its
)

// SwapPartnerLabel names the virtual partner in the logs, as the copy was named.
const SwapPartnerLabel = "Swap tank"

const partnerThreatTick = 250e-3

// newSwapPartner is the virtual partner when the setup has one tank in a tank score's replay and the
// target trades tanks in stretches; nil otherwise.
func (env *Environment) newSwapPartner(target *Target) *swapPartner {
	if len(env.RaidTanks) != 1 || env.RaidTanks[0] == nil || target.tankSwapStretch == nil || target.UnitIndex != 0 {
		return nil
	}
	tank := env.RaidTanks[0]
	ts := tank.tankScore
	if ts == nil || !ts.replay {
		return nil
	}
	p := &swapPartner{boss: &target.Unit, tank: tank, ts: ts, key: &Unit{Label: SwapPartnerLabel}}
	p.health = &swapHealth{unit: tank, rates: ts.reactive, flat: ts.hps, bleeds: ts.bleeds}
	p.own = &swapHealth{unit: tank, rates: ts.reactive, flat: ts.hps, bleeds: ts.bleeds}
	env.swapPartner = p
	return p
}

func (p *swapPartner) reset(sim *Simulation) {
	p.health.reset(sim)
	p.own.reset(sim)
	p.holds, p.held = false, false
	p.tape = p.tape[:0]
	p.taping = true
	p.replay = nil
	p.ownThreat, p.ownTime = [2][2]float64{}, [2][2]float64{}
	p.stateFrom = sim.CurrentTime.Seconds()
	p.scoredHolder, p.gap = true, false
	p.threatAt = sim.CurrentTime.Seconds()
	p.ticker = nil
	clear(p.dots)
}

// recording turns the tape on while the scored tank holds the boss outside a gap, off otherwise.
func (p *swapPartner) recording(on bool) {
	p.taping = on
}

// tookHit is the scored tank taking an enemy's hit or tick: on the tape if it's the holder's, the
// same on the partner if it's on every tank.
func (p *swapPartner) tookHit(sim *Simulation, kind partnerKind, from ActionID, damage float64, swing, bleed bool) {
	switch kind {
	case partnerTape:
		if p.taping && swing {
			p.tape = append(p.tape, damage)
		}
	case partnerMirror:
		if damage > 0 {
			p.take(sim, from, damage, false, bleed)
		}
	}
}

// take is a hit or tick on the partner from an enemy's spell.
func (p *swapPartner) take(sim *Simulation, from ActionID, damage float64, swing, bleed bool) {
	h := p.health
	h.advance(sim)
	now := sim.CurrentTime.Seconds()
	if swing {
		h.lastSwing = now
	}
	if bleed {
		h.lastBleed = now
	}
	if damage > 0 {
		h.damage(sim, damage)
		if sim.Log != nil {
			p.boss.Log(sim, "%s takes %.0f from %s (at %.2f health)", SwapPartnerLabel, damage, from, h.share(sim))
		}
		p.hit(sim)
	}
}

// startReplay swings the boss at the partner from first on, at his swing timer, each swing the
// tape's next from a random point of it, wrapping around (none while the tape is empty).
func (p *swapPartner) startReplay(sim *Simulation, first time.Duration) {
	p.stopReplay(sim)
	p.pos = 0
	if len(p.tape) > 0 {
		p.pos = int(sim.RandomFloat("Swap Partner Tape") * float64(len(p.tape)))
	}
	p.replay = &PendingAction{NextActionAt: max(first, sim.CurrentTime)}
	p.replay.OnAction = func(sim *Simulation) {
		mh := &p.boss.AutoAttacks.mh
		p.replay.NextActionAt = sim.CurrentTime + DurationFromSeconds(mh.SwingSpeed/p.boss.SwingSpeed())
		sim.AddPendingAction(p.replay)
		if len(p.tape) == 0 {
			return
		}
		p.pos %= len(p.tape)
		damage := p.tape[p.pos]
		p.pos++
		p.take(sim, p.boss.AutoAttacks.MHAuto().ActionID, damage, true, false)
	}
	sim.AddPendingAction(p.replay)
}

// stopReplay ends the replay and returns when the boss would have swung next.
func (p *swapPartner) stopReplay(sim *Simulation) time.Duration {
	if p.replay == nil {
		return 0
	}
	next := p.replay.NextActionAt
	p.replay.Cancel(sim)
	p.replay = nil
	return next
}

// produced is the scored tank's own threat (not a taunt's raise), for the partner's rates.
func (p *swapPartner) produced(threat float64) {
	p.ownThreat[b2i(p.scoredHolder)][b2i(p.gap)] += threat
}

// rate is the scored tank's own threat a second so far this fight in a state, holding the boss (or
// having held him last, in a gap) or not, in a gap or not; in a state it hasn't been in yet, the
// rate of the same holding in or out of a gap.
func (p *swapPartner) rate(sim *Simulation, holder, gap bool) float64 {
	at := func(gap bool) (float64, float64) {
		threat, time := p.ownThreat[b2i(holder)][b2i(gap)], p.ownTime[b2i(holder)][b2i(gap)]
		if p.scoredHolder == holder && p.gap == gap {
			time += sim.CurrentTime.Seconds() - p.stateFrom
		}
		return threat, time
	}
	threat, time := at(gap)
	if time <= 0 {
		threat, time = at(!gap)
	}
	if time <= 0 {
		return 0
	}
	return threat / time
}

// accrue adds the partner's threat up to now at the scored tank's rate for the partner's state; the
// holder's threat is the scored tank's SafeDPS threat (swapThreat).
func (p *swapPartner) accrue(sim *Simulation, st *swapThreat) {
	now := sim.CurrentTime.Seconds()
	if now <= p.threatAt {
		return
	}
	holder := st.holder == p.key
	threat := p.rate(sim, !p.scoredHolder, p.gap) * (now - max(p.threatAt, 0))
	p.threatAt = now
	if sim.CurrentTime < 0 || threat <= 0 {
		return
	}
	st.threat[p.key] += threat
	if holder {
		p.ts.threatBooked(sim, threat)
	}
}

// holderChanged is the boss turning between the scored tank and the partner (swapThreat.taunt).
func (p *swapPartner) holderChanged(sim *Simulation, st *swapThreat, scoredHolder bool) {
	p.setState(sim, st, scoredHolder, p.gap)
	if p.ticker != nil {
		p.ticker.Cancel(sim)
		p.ticker = nil
	}
	if !scoredHolder {
		// The partner's threat moves SafeDPS while it holds the boss: book it in small steps.
		p.ticker = &PendingAction{NextActionAt: sim.CurrentTime + DurationFromSeconds(partnerThreatTick)}
		p.ticker.OnAction = func(sim *Simulation) {
			p.accrue(sim, st)
			p.ticker.NextActionAt = sim.CurrentTime + DurationFromSeconds(partnerThreatTick)
			sim.AddPendingAction(p.ticker)
		}
		sim.AddPendingAction(p.ticker)
	}
}

// setState moves the scored tank to a state for the rates, the partner's threat accrued up to now
// in the one it leaves.
func (p *swapPartner) setState(sim *Simulation, st *swapThreat, scoredHolder, gap bool) {
	p.accrue(sim, st)
	now := sim.CurrentTime.Seconds()
	p.ownTime[b2i(p.scoredHolder)][b2i(p.gap)] += now - p.stateFrom
	p.stateFrom = now
	p.scoredHolder, p.gap = scoredHolder, gap
}

// liveHit deals a BossTarget event's hit to the partner: the scored tank's mitigation of it (avoidance
// and resistances, rolled on the scored tank without dealing it) at the partner's stacks.
func (p *swapPartner) liveHit(sim *Simulation, spell *Spell, damage float64, outcome OutcomeApplier) bool {
	result := spell.CalcDamage(sim, p.tank, damage, outcome)
	landed, dealt := result.Landed(), result.Damage
	if sim.Log != nil {
		p.boss.Log(sim, "%s on %s: %s for %.0f", spell.ActionID, SwapPartnerLabel, result.Outcome, dealt)
	}
	spell.DisposeResult(result)
	p.take(sim, spell.ActionID, dealt, false, false)
	return landed
}

// startDot puts an event's dot on the partner (replacing its last one from the event, as a
// refresh does): ticks of the scored tank's mitigation of the snapshot damage, through armor for
// a physical tick as the spell's flags say; a bleed among the logs' heal states' bleeds makes it
// bleeding for its healing rate.
func (p *swapPartner) startDot(sim *Simulation, event int, spell *Spell, snapshot float64, ticks int32, every time.Duration) {
	bleed := p.health.bleeds[spell.ActionID.SpellID]
	if p.dots == nil {
		p.dots = map[int]*PendingAction{}
	}
	if pa := p.dots[event]; pa != nil {
		pa.Cancel(sim)
	}
	left := ticks
	pa := &PendingAction{NextActionAt: sim.CurrentTime + every}
	pa.OnAction = func(sim *Simulation) {
		result := spell.CalcPeriodicDamage(sim, p.tank, snapshot, spell.OutcomeAlwaysHitNoHitCounter)
		dealt := result.Damage
		spell.DisposeResult(result)
		left--
		if left > 0 {
			pa.NextActionAt = sim.CurrentTime + every
			sim.AddPendingAction(pa)
		} else {
			delete(p.dots, event)
		}
		p.take(sim, spell.ActionID, dealt, false, bleed)
	}
	p.dots[event] = pa
	sim.AddPendingAction(pa)
}

// registerPartnerStretches is registerSwapStretches with the virtual partner as the second tank.
// mirrorDebuffs keeps up the scored tank's debuffs on the boss for the partner, as the copy cast its
// own (the user, 2026-12-14): each time one of the scored tank's spells lands one of its debuffs on
// him (a boss aura of the spell's ID that isn't a DoT), the partner lands the same one, a stacking one
// at once (another stack, so Sunder Armor stacks twice as fast at the pull) and any other half its
// duration later (the two tanks' refreshes staggered, so the scored tank's own come half as often).
// No threat is booked for them: the partner's threat is its rate's (accrue).
func (p *swapPartner) mirrorDebuffs(boss *Unit) {
	main := p.tank
	var debuffs map[*Spell]*Aura
	find := func() {
		debuffs = map[*Spell]*Aura{}
		for _, aura := range boss.GetAuras() {
			if aura.ActionID.SpellID == 0 {
				continue
			}
			for _, spell := range main.Spellbook {
				if spell.ActionID.SpellID != aura.ActionID.SpellID {
					continue
				}
				if slices.ContainsFunc(spell.dots, func(d *Dot) bool { return d != nil && d.Aura == aura }) {
					continue
				}
				if len(aura.ExclusiveEffects) == 0 || aura.MaxStacks <= 1 && (aura.Duration <= 0 || aura.Duration == NeverExpires) {
					continue
				}
				debuffs[spell] = aura
			}
		}
	}
	main.RegisterAura(Aura{
		Label:    "Swap Partner Debuffs",
		Duration: NeverExpires,
		OnReset: func(aura *Aura, sim *Simulation) {
			if debuffs == nil {
				find()
			}
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			d := debuffs[spell]
			if d == nil || result.Target != boss || !result.Landed() || sim.CurrentTime < 0 {
				return
			}
			delay := time.Duration(0)
			if d.MaxStacks <= 1 {
				delay = d.Duration / 2
			}
			sim.AddPendingAction(&PendingAction{
				NextActionAt: sim.CurrentTime + delay,
				OnAction: func(sim *Simulation) {
					if d.IsActive() {
						d.Refresh(sim)
					} else {
						d.Activate(sim)
					}
					if d.MaxStacks > 1 {
						d.AddStack(sim)
					}
					if sim.Log != nil {
						boss.Log(sim, "%s keeps up %s", SwapPartnerLabel, d.ActionID)
					}
				},
			})
		},
	})
}

func (env *Environment) registerPartnerStretches(target *Target, st *swapThreat, p *swapPartner) {
	unit := &target.Unit
	if env.swapGap == nil {
		env.swapGap = map[*Unit]bool{}
	}
	main := p.tank
	p.mirrorDebuffs(unit)
	st.partner = p
	st.threat[p.key] = 0
	stopped := false
	afterHit := map[bool]float64{}
	label := func(partner bool) string {
		if partner {
			return SwapPartnerLabel
		}
		return main.Label
	}
	share := func(sim *Simulation, partner bool) float64 {
		if partner {
			return p.health.share(sim)
		}
		return p.own.share(sim)
	}
	var pa *PendingAction
	schedule := func(sim *Simulation, wait float64, action func(sim *Simulation)) {
		pa = &PendingAction{NextActionAt: sim.CurrentTime + DurationFromSeconds(wait), OnAction: action}
		sim.AddPendingAction(pa)
	}
	var endStretch func(sim *Simulation)
	// startStretch turns him to the partner or the scored tank; draw: the main tank share picks.
	startStretch := func(sim *Simulation, draw, partner bool) {
		if draw {
			partner = sim.RandomFloat("Tank Swap Holder") >= target.mainTankShare
		}
		// Handed straight over, the boss keeps his swing timer, as he did turning to and from the
		// copy: his next swing comes when it was due, not at once. After a gap he swings at once.
		keepPhase := p.holds && stopped
		p.setState(sim, st, p.scoredHolder, false)
		if partner != p.held {
			if sim.Log != nil {
				unit.Log(sim, "Turns to %s", label(partner))
			}
			if partner {
				st.taunt(sim, main, p.key)
			} else {
				st.taunt(sim, p.key, main)
			}
		}
		p.held, p.holds = partner, partner
		unit.CurrentTarget = main
		env.swapGap[unit] = false
		// The tape closes before the partner plays it, so a handoff straight from the scored tank
		// plays its last holding too.
		p.recording(!partner)
		next := p.stopReplay(sim)
		mh := &unit.AutoAttacks.mh
		if partner {
			first := sim.CurrentTime
			if aa := &unit.AutoAttacks; aa.enabled && !stopped {
				first = mh.swingAt
				aa.CancelAutoSwing(sim)
				stopped = true
			}
			p.startReplay(sim, first)
		} else if stopped {
			stopped = false
			if keepPhase {
				mh.swingAt = next
			}
			unit.AutoAttacks.EnableAutoSwing(sim)
		}
		if sim.Log != nil {
			unit.Log(sim, "Melees %s (at %.2f health)", label(partner), share(sim, partner))
		}
		schedule(sim, swapLength(sim, "Tank Swap Stretch", target.tankSwapStretch), endStretch)
	}
	endStretch = func(sim *Simulation) {
		env.swapGap[unit] = true
		p.setState(sim, st, p.scoredHolder, true)
		p.holds = false
		p.stopReplay(sim)
		p.recording(false)
		if aa := &unit.AutoAttacks; aa.enabled && !stopped {
			aa.CancelAutoSwing(sim)
			stopped = true
		}
		if sim.Log != nil {
			unit.Log(sim, "Melees nobody (%s at %.2f health)", label(p.held), afterHit[p.held])
		}
		schedule(sim, swapLength(sim, "Tank Swap Gap", target.tankSwapGap), func(sim *Simulation) { startStretch(sim, true, false) })
	}

	handoff := target.tankSwapHandoff
	hit := func(sim *Simulation, partner bool) {
		if sim.Log != nil {
			afterHit[partner] = share(sim, partner)
		}
		if handoff <= 0 || sim.CurrentTime < 0 || env.swapGap[unit] || p.held != partner {
			return
		}
		mine := share(sim, partner)
		if mine >= handoff || share(sim, !partner) <= mine {
			return
		}
		if sim.Log != nil {
			unit.Log(sim, "Hands off (%s at %.2f health)", label(partner), mine)
		}
		pa.Cancel(sim)
		startStretch(sim, false, !partner)
	}
	p.hit = func(sim *Simulation) { hit(sim, true) }

	kind := func(spell *Spell) partnerKind {
		return env.partnerKinds[spell]
	}
	main.RegisterAura(Aura{
		Label:    "Tank Swap Health",
		Duration: NeverExpires,
		OnReset: func(aura *Aura, sim *Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if spell.Unit.Type != EnemyUnit {
				return
			}
			h := p.own
			h.advance(sim)
			swing := spell.ActionID.OtherID == proto.OtherAction_OtherActionAttack
			if swing {
				h.lastSwing = sim.CurrentTime.Seconds()
			}
			p.tookHit(sim, kind(spell), spell.ActionID, result.Damage, swing, false)
			if result.Damage > 0 {
				h.damage(sim, result.Damage)
				hit(sim, false)
			}
		},
		OnPeriodicDamageTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if spell.Unit.Type != EnemyUnit {
				return
			}
			h := p.own
			h.advance(sim)
			bleed := h.bleeds[spell.ActionID.SpellID]
			if bleed {
				h.lastBleed = sim.CurrentTime.Seconds()
			}
			p.tookHit(sim, kind(spell), spell.ActionID, result.Damage, false, bleed)
			if result.Damage > 0 {
				h.damage(sim, result.Damage)
				hit(sim, false)
			}
		},
	})

	unit.RegisterResetEffect(func(sim *Simulation) {
		st.reset()
		st.threat[p.key] = 0
		p.reset(sim)
		env.swapGap[unit] = false
		stopped = false
		clear(afterHit)
		// The main tank holds him first (Target.Reset puts him back on tank_index's tank).
		schedule(sim, swapLength(sim, "Tank Swap Stretch", target.tankSwapStretch), endStretch)
	})
}

// holdsFor is whether an event on the boss's target is the partner's (raid_damage.go): in a stretch
// of its own, or in a gap after one for an event he casts in the gaps too. A holder's event that
// doesn't stack is on the tape, so nothing is dealt for it live; a stacking one is (liveHit).
func (p *swapPartner) holdsFor(event *proto.RaidDamageEvent, gap bool) bool {
	if p == nil || event.Who != proto.RaidDamageEvent_BossTarget {
		return false
	}
	if gap {
		return event.InGaps && p.held
	}
	return p.holds
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
