package core

// swapThreat follows the threat on a boss that trades tanks (Target.tank_swap_seconds) the way
// SafeDPS needs it (docs/tank_sim.md, Tank swaps): a raid member pulls the boss off whichever tank
// holds it, so the threat that counts is the holder's, not the scored tank's own.
//
// Taunt rules: the tank taking the boss taunts, which raises its threat to the highest on the boss,
// and from there it adds its own. So the holder's threat never drops at a swap, and it grows by
// what the holder makes. The scored tank's SafeDPS (tankScore.threat) follows the holder: its own
// threat while it holds the boss, the other tank's while that one does. The tank off the boss keeps
// its own threat, which counts again when it taunts back. The taunt itself costs no GCD here.
type swapThreat struct {
	boss *Unit
	// The scored tank's: its threat is the holder's.
	ts *tankScore
	// Each raid tank's own threat on the boss this iteration, the taunt's raises included.
	threat map[*Unit]float64
	// The tank holding the boss since the last taunt, nil for his current target.
	holder *Unit
	// The virtual partner (tank_swap_partner.go), nil with two real tanks.
	partner *swapPartner
}

// newSwapThreat follows the first boss's holder when a raid tank is scored (Player.tank_scoring);
// nil otherwise, and for any other target.
func (env *Environment) newSwapThreat(boss *Unit) *swapThreat {
	if boss.UnitIndex != 0 || env.swapThreat != nil {
		return nil
	}
	var ts *tankScore
	for _, tank := range env.RaidTanks {
		if tank != nil && tank.tankScore != nil {
			ts = tank.tankScore
			break
		}
	}
	if ts == nil {
		return nil
	}
	st := &swapThreat{boss: boss, ts: ts, threat: map[*Unit]float64{}}
	for _, tank := range env.RaidTanks {
		if tank != nil {
			st.threat[tank] = 0
		}
	}
	env.swapThreat = st
	return st
}

// tracks is whether unit is one of the raid tanks trading the boss.
func (st *swapThreat) tracks(unit *Unit) bool {
	if st == nil {
		return false
	}
	_, ok := st.threat[unit]
	return ok
}

func (st *swapThreat) reset() {
	if st == nil {
		return
	}
	for tank := range st.threat {
		st.threat[tank] = 0
	}
	st.holder = nil
}

// booked is a tank's threat on the boss: the holder's moves SafeDPS, the other's waits for its taunt.
func (st *swapThreat) booked(sim *Simulation, unit *Unit, threat float64) {
	st.threat[unit] += threat
	if st.partner != nil {
		st.partner.produced(threat)
	}
	holder := st.holder
	if holder == nil {
		holder = st.boss.CurrentTarget
	}
	if holder == unit {
		st.ts.threatBooked(sim, threat)
	}
}

// taunt is the boss turning from one tank to the next: the next one's threat rises to the highest on
// the boss, and SafeDPS follows it from there.
func (st *swapThreat) taunt(sim *Simulation, from, to *Unit) {
	if st == nil || sim.CurrentTime < 0 {
		return
	}
	if _, ok := st.threat[to]; !ok {
		return
	}
	if st.partner != nil {
		st.partner.accrue(sim, st)
	}
	top := st.threat[to]
	for _, t := range st.threat {
		top = max(top, t)
	}
	st.threat[to] = top
	st.holder = to
	// The holder's threat so far is the scored tank's tankScore.threat; the taunt adds the rest.
	st.ts.threatBooked(sim, max(0, top-st.ts.threat))
	if st.partner != nil {
		st.partner.holderChanged(sim, st, to != st.partner.key)
	}
}
