package enhancement

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// TestOrcShamanLightningOverload checks the copies Lightning Overload casts (shaman_audit.md
// 8.13).
//
// With 3/3 each Lightning Bolt that lands has a 30% chance (10% before the November 2 notes) to cast a second one of the
// same rank on the same target, at the bolt's impact. The copy is free and deals half damage with no threat, and it never makes a
// copy of its own. We cast 2000 rank 10 bolts at level 60 and count the copies, then cast the
// copy itself 2000 times and want no more casts than that.
func TestOrcShamanLightningOverload(t *testing.T) {
	const casts = 2000
	// Lightning Overload 3.
	sim, enh := newShamanSim(newOrcShaman(60, "00000000000003", &proto.EnhancementShaman_Options{}), &proto.Debuffs{}, 2*casts*3+10)
	target := enh.CurrentTarget
	lb := topRank(t, "Lightning Bolt", enh.LightningBolt)
	overload := enh.LightningBoltOverload[lb.Rank]
	if overload == nil {
		t.Fatalf("no overload for Lightning Bolt rank %d", lb.Rank)
	}

	at(sim, 0.5, func(sim *core.Simulation) {
		if got := overload.ThreatMultiplier; got != 0 {
			t.Errorf("the overload's threat multiplier is %.2f, want 0", got)
		}
		bolt := lb.CalcDamage(sim, target, 100, forcedOutcome(core.OutcomeHit)).Damage
		overloadHit := overload.CalcDamage(sim, target, 100, forcedOutcome(core.OutcomeHit)).Damage
		if math.Abs(overloadHit-bolt/2) > 1e-9 {
			t.Errorf("a 100 damage overload hit deals %.4f, want half of the bolt's %.4f", overloadHit, bolt)
		}
		mana := enh.CurrentMana()
		overload.Cast(sim, target)
		if got := enh.CurrentMana(); got != mana {
			t.Errorf("the overload cost %.2f mana, want 0", mana-got)
		}
	})

	for i := range casts {
		at(sim, float64(1+3*i), func(sim *core.Simulation) {
			enh.AddMana(sim, enh.MaxMana(), enh.GetManaNotCastingMetrics())
			castNow(t, sim, enh, lb)
		})
	}
	var copies int32
	at(sim, float64(1+3*casts), func(sim *core.Simulation) {
		copies = overload.SpellMetrics()[target.UnitIndex].Casts - 1
		// Under Forever only a bolt that lands rolls (user ruling 2026-12-27).
		landed := casts - lb.SpellMetrics()[target.UnitIndex].Misses
		if rate := float64(copies) / float64(landed); math.Abs(rate-.30) > .03 {
			t.Errorf("%d of %d landed bolts overloaded (%.1f%%), want 30%%", copies, landed, rate*100)
		}
	})

	// The copy cast on its own makes no copy.
	for i := range casts {
		at(sim, float64(2+3*(casts+i)), func(sim *core.Simulation) {
			overload.Cast(sim, target)
		})
	}
	runSim(sim)
	if got := overload.SpellMetrics()[target.UnitIndex].Casts; got != 1+copies+casts {
		t.Errorf("casting the overload %d times made %d more", casts, got-1-copies-casts)
	}
}

// TestLightningOverloadAtImpact checks that under Forever a Lightning Bolt that misses never
// overloads, and that an overload goes off at its bolt's impact, a travel time after the cast
// ends (user ruling 2026-12-27; EV-0137: the overload hits a median 0.64 s after the bolt lands).
func TestLightningOverloadAtImpact(t *testing.T) {
	const casts = 300
	for _, lands := range []bool{false, true} {
		sim, enh := newShamanSim(newOrcShaman(60, "00000000000003", &proto.EnhancementShaman_Options{}), &proto.Debuffs{}, 3*casts+10)
		target := enh.CurrentTarget
		enh.DistanceFromTarget = 20 // 1 sec of travel at the bolt's speed 20
		lb := topRank(t, "Lightning Bolt", enh.LightningBolt)
		overload := enh.LightningBoltOverload[lb.Rank]
		travel := lb.TravelTime()
		if travel != time.Second {
			t.Fatalf("the bolt travels %s, want 1s", travel)
		}
		enh.AttackTables[target.UnitIndex][proto.CastType_CastTypeMainHand].BaseSpellMissChance = core.TernaryFloat64(lands, -1, 2)

		var castEnds, overloads []time.Duration
		boltEffects, overloadEffects := lb.ApplyEffects, overload.ApplyEffects
		lb.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			castEnds = append(castEnds, sim.CurrentTime)
			boltEffects(sim, target, spell)
		}
		overload.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			overloads = append(overloads, sim.CurrentTime)
			overloadEffects(sim, target, spell)
		}
		for i := range casts {
			at(sim, float64(1+3*i), func(sim *core.Simulation) {
				enh.AddMana(sim, enh.MaxMana(), enh.GetManaNotCastingMetrics())
				castNow(t, sim, enh, lb)
			})
		}
		runSim(sim)

		if !lands {
			if len(overloads) != 0 {
				t.Errorf("%d of %d bolts that missed overloaded, want none", len(overloads), casts)
			}
			continue
		}
		if len(overloads) < casts/5 {
			t.Fatalf("%d of %d landed bolts overloaded, want about 30%%", len(overloads), casts)
		}
		for _, when := range overloads {
			if !slices.Contains(castEnds, when-travel) {
				t.Errorf("an overload went off at %s, not a travel time after a cast ended", when)
				break
			}
		}
	}
}
