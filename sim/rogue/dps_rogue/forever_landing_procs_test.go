package dpsrogue

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// Death Mark rolls no poison: it has Suppress Weapon Procs (Attributes[4] 0x800000), where Rupture,
// another landing that deals no damage, rolls them (user ruling 2026-12-27, Forever's Warcraft Logs:
// Instant Poison 0 of 508 marks against 75.6 due, Deadly Poison 0 of 507 against 41.8).
func TestForeverDeathMarkRollsNoPoisons(t *testing.T) {
	for _, poison := range []proto.WeaponImbue{proto.WeaponImbue_InstantPoison, proto.WeaponImbue_DeadlyPoison} {
		options := DefaultRogue.Rogue.Options
		DefaultRogue.Rogue.Options = &proto.RogueOptions{MainHandPoison: poison}
		sim, rogue := newForeverRogueSim(t, "-3-000000000000000001", 18805, 18805, 1) // Death Mark; Core Hound Tooth
		DefaultRogue.Rogue.Options = options
		if rogue.DeathMark == nil {
			t.Fatal("the talents give no Death Mark")
		}
		target := rogue.CurrentTarget
		rogue.AddStatDynamic(sim, stats.MeleeHit, 20*core.MeleeHitRatingPerHitChance)
		rogue.AddStatDynamic(sim, stats.SpellHit, 20*core.SpellHitRatingPerHitChance)
		procSpell := core.Ternary(poison == proto.WeaponImbue_InstantPoison, rogue.InstantPoison, rogue.DeadlyPoison)
		casts := func() int32 {
			return procSpell.SpellMetrics()[target.UnitIndex].Casts
		}
		rolled := func(finisher *core.Spell) int32 {
			before := casts()
			for range 200 {
				rogue.AddComboPoints(sim, 5-rogue.ComboPoints(), target, finisher.ComboPointMetrics())
				rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
				rogue.SetGCDTimer(sim, sim.CurrentTime)
				if finisher.CD.Timer != nil {
					finisher.CD.Reset()
				}
				finisher.Cast(sim, target)
			}
			return casts() - before
		}
		if got := rolled(rogue.DeathMark); got != 0 {
			t.Errorf("%v: 200 Death Marks rolled the poison %d times, want never", poison, got)
		}
		if got := rolled(rogue.Rupture); got == 0 {
			t.Errorf("%v: 200 Ruptures never rolled the poison", poison)
		}
	}
}

// Under Forever a Deadly Poison tick reads Venom's 30% as it stands at the tick, not as the last dose
// found it (user ruling 2026-12-27, Forever's Warcraft Logs: ticks 3 to 9 sec after Venom faded came
// to 0.770 of the Venom-up ticks, 66 ticks from 8 rogues).
func TestForeverDeadlyPoisonReadsVenomAtTheTick(t *testing.T) {
	sim, rogue := newForeverRogueSim(t, "00000000000001", 18805, 18816, 1) // Venom only
	if rogue.VenomAura == nil {
		t.Fatal("the talents give no Venom")
	}
	target := rogue.CurrentTarget
	rogue.AddStatDynamic(sim, stats.SpellHit, 100*core.SpellHitRatingPerHitChance)
	tickSpell := rogue.GetSpell(core.ActionID{SpellID: rogue.DeadlyPoison.SpellID, Tag: 100})
	dot := tickSpell.Dot(target)
	for i := 0; i < 50 && dot.GetStacks() < 5; i++ {
		rogue.DeadlyPoison.Cast(sim, target)
	}
	if dot.GetStacks() != 5 {
		t.Fatalf("Deadly Poison has %d stacks, want 5", dot.GetStacks())
	}
	dot.TickOnce(sim)
	base := dot.SnapshotAttackerMultiplier

	// Venom comes up after the last dose: the next tick has it.
	rogue.VenomAura.Activate(sim)
	dot.TickOnce(sim)
	if got := dot.SnapshotAttackerMultiplier / base; math.Abs(got-1.3) > 1e-9 {
		t.Errorf("a tick with Venom up after the last dose is %.3f of one without, want 1.300", got)
	}

	// A dose under Venom, then Venom fades: the next tick loses it.
	rogue.DeadlyPoison.Cast(sim, target)
	rogue.VenomAura.Deactivate(sim)
	dot.TickOnce(sim)
	if got := dot.SnapshotAttackerMultiplier / base; math.Abs(got-1) > 1e-9 {
		t.Errorf("a tick after Venom faded is %.3f of one without, want 1.000", got)
	}
}
