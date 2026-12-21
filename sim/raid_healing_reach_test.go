package sim

// The reach of the heals that jump (HR8, docs/healing_sim.md): the encounter's share of the raid
// within 12.5 and 20 yards draws who a Chain Heal or Prayer of Mending jump can reach, Prayer of
// Mending jumps to the most hurt in reach and heals what it was cast for, and Chain Heal isn't held
// to the party. Needs the item database: go test -tags with_db.

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
	"github.com/wowsims/classic/sim/priest"
	"github.com/wowsims/classic/sim/priest/healing"
)

// The share for a distance is the encounter's nearest at or past it, and 1 when unset or past 30 yd.
func TestHealingReachShare(t *testing.T) {
	var none core.Encounter
	if got := none.ReachShare(core.PrayerOfMendingJumpYards); got != 1 {
		t.Errorf("with no reach set, the share within 20 yd is %v, want 1", got)
	}
	e := core.Encounter{Reach: &proto.Reach{Yards_12_5: 0.24, Yards_20: 0.41, Yards_30: 0.65}}
	for _, c := range []struct{ yards, want float64 }{{5, 0.24}, {12.5, 0.24}, {20, 0.41}, {30, 0.65}, {40, 1}} {
		if got := e.ReachShare(c.yards); got != c.want {
			t.Errorf("the share within %v yd is %v, want %v", c.yards, got, c.want)
		}
	}
	if got := (&core.Encounter{Reach: &proto.Reach{Yards_20: 0.4}}).ReachShare(12.5); got != 1 {
		t.Errorf("with the 12.5 yd share unset, it is %v, want 1", got)
	}
}

// A share of 1 gives the units as they are and draws nothing; a share s draws each other unit with
// chance s and always keeps the unit the jump comes from.
func TestHealingReachDraws(t *testing.T) {
	simA, _, tank := quietPriestSim(t, nil, 8)
	simB, _, _ := quietPriestSim(t, nil, 8)
	units := simA.Raid.AllPlayerUnits
	got := simA.InReach(tank, units, core.ChainHealJumpYards, nil)
	if len(got) != len(units) || &got[0] != &units[0] {
		t.Errorf("with no reach set, InReach gave %d of %d units, want the same slice", len(got), len(units))
	}
	if a, b := simA.RandomFloat("check"), simB.RandomFloat("check"); a != b {
		t.Errorf("with no reach set, InReach drew random numbers (%v against %v)", a, b)
	}

	simA.Encounter.Reach = &proto.Reach{Yards_12_5: 0.4}
	var buf []*core.Unit
	others, n := 0, 2000
	for i := 0; i < n; i++ {
		buf = simA.InReach(tank, units, core.ChainHealJumpYards, buf)
		if !containsUnit(buf, tank) {
			t.Fatal("the unit the jump comes from isn't in its reach")
		}
		others += len(buf) - 1
	}
	if share := float64(others) / float64(n*(len(units)-1)); math.Abs(share-0.4) > 0.02 {
		t.Errorf("with a share of 0.4, %.3f of the others were in reach", share)
	}
}

func containsUnit(units []*core.Unit, unit *core.Unit) bool {
	for _, u := range units {
		if u == unit {
			return true
		}
	}
	return false
}

// pomOn is who carries the priest's Prayer of Mending, or nil.
func pomOn(sim *core.Simulation, hp *healing.HealingPriest) *core.Unit {
	for _, unit := range sim.Raid.AllPlayerUnits {
		for _, aura := range unit.GetAurasWithTag("PrayerOfMending") {
			if aura.IsActive() && aura.Label == "Prayer of Mending-"+hp.Label {
				return unit
			}
		}
	}
	return nil
}

// Prayer of Mending jumps to the player missing the most health, 232 ms after its heal; with nobody
// in reach the charge is gone.
func TestHealingPriestPrayerOfMendingJumpsToMostHurt(t *testing.T) {
	for _, reach := range []*proto.Reach{nil, {Yards_20: 1e-12}} {
		sim, hp, tank := quietPriestSim(t, map[string]int{"prayer_of_mending": 1}, 3)
		sim.Encounter.Reach = reach
		units := sim.Raid.AllPlayerUnits
		hurt, lessHurt := units[3], units[2]
		at(sim, map[time.Duration]func(*core.Simulation){
			time.Second: func(sim *core.Simulation) {
				top(hp.PrayerOfMending).Cast(sim, tank)
				lessHurt.RemoveHealth(sim, 700)
				hurt.RemoveHealth(sim, 1500)
				tank.RemoveHealth(sim, 3000)
			},
			// Taking health away isn't a hit, so this Flash Heal sets the charge off. It lands at 4 s.
			2500 * time.Millisecond: func(sim *core.Simulation) { hp.FlashHeal[7].Cast(sim, tank) },
			4100 * time.Millisecond: func(sim *core.Simulation) {
				if on := pomOn(sim, hp); on != nil {
					t.Errorf("reach %v: 100 ms after its heal Prayer of Mending is on %s, want in flight", reach, on.Label)
				}
			},
			4300 * time.Millisecond: func(sim *core.Simulation) {
				on := pomOn(sim, hp)
				if reach == nil && on != hurt {
					t.Errorf("Prayer of Mending jumped to %v, want the most hurt, %s", on, hurt.Label)
				}
				if reach != nil && on != nil {
					t.Errorf("with nobody in reach Prayer of Mending jumped to %s", on.Label)
				}
			},
		})
	}
}

// Prayer of Mending heals for the healing power the priest cast it with, not what the priest has
// when it heals.
func TestHealingPriestPrayerOfMendingSnapshots(t *testing.T) {
	// The heal's healing on the tank, with 1000 more healing power from before or after the cast.
	healing := func(boostAt time.Duration) float64 {
		sim, hp, tank := quietPriestSim(t, map[string]int{"prayer_of_mending": 1}, 2)
		heal := hp.GetSpell(core.ActionID{SpellID: priest.PrayerOfMendingHealID, Tag: 3})
		steps := map[time.Duration]func(*core.Simulation){
			time.Second:             func(sim *core.Simulation) { top(hp.PrayerOfMending).Cast(sim, tank) },
			2500 * time.Millisecond: func(sim *core.Simulation) { hp.FlashHeal[7].Cast(sim, tank) },
		}
		if boostAt > 0 {
			steps[boostAt] = func(sim *core.Simulation) { hp.AddStatDynamic(sim, stats.HealingPower, 1000) }
		}
		at(sim, steps)
		m := heal.SpellMetrics()[tank.UnitIndex]
		if m.Hits+m.Crits != 1 {
			t.Fatalf("Prayer of Mending healed the tank %d times, want 1", m.Hits+m.Crits)
		}
		return m.TotalHealing
	}
	base, after, before := healing(0), healing(2*time.Second), healing(500*time.Millisecond)
	if after != base {
		t.Errorf("with 1000 healing power gained after the cast, Prayer of Mending healed %.1f, want %.1f as without", after, base)
	}
	if before <= base+100 {
		t.Errorf("with 1000 healing power gained before the cast, Prayer of Mending healed %.1f, want well past %.1f", before, base)
	}
}

// Chain Heal at a player in the shaman's party jumps to the most hurt player in another party, then
// to a player at full health; with nobody in reach it heals its target alone.
func TestHealingFightChainHealReach(t *testing.T) {
	for _, reach := range []*proto.Reach{nil, {Yards_12_5: 1e-12}} {
		rsr := healingRaid(t, 1, 1, 6)
		rsr.Encounter.Targets[0].MinBaseDamage = 0
		rsr.Raid.Parties[0].Players[1].Rotation = &proto.APLRotation{}
		rsr.Encounter.Reach = reach
		sim := core.NewSim(rsr, simsignals.CreateSignals())
		sim.Reset()
		shaman := sim.Raid.Parties[0].Players[1].GetCharacter()
		tank := &sim.Raid.Parties[0].Players[0].GetCharacter().Unit
		other := &sim.Raid.Parties[1].Players[1].GetCharacter().Unit
		ch := shaman.GetSpell(core.ActionID{SpellID: 10623})
		at(sim, map[time.Duration]func(*core.Simulation){
			time.Second: func(sim *core.Simulation) {
				tank.RemoveHealth(sim, 3000)
				other.RemoveHealth(sim, 2000)
				ch.Cast(sim, tank)
			},
		})
		hits := map[int32]int32{}
		total := int32(0)
		for i, m := range ch.SpellMetrics() {
			if n := m.Hits + m.Crits; n > 0 {
				hits[int32(i)] = n
				total += n
			}
		}
		switch {
		case reach == nil && (total != 3 || hits[tank.UnitIndex] != 1 || hits[other.UnitIndex] != 1):
			t.Errorf("Chain Heal hit %d times (%v), want the tank, the hurt player in the other party and one more", total, hits)
		case reach != nil && (total != 1 || hits[tank.UnitIndex] != 1):
			t.Errorf("with nobody in reach Chain Heal hit %d times (%v), want the tank alone", total, hits)
		}
	}
}
