package core

import (
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
)

// Under Forever Dragonbreath Chili rolls only on a melee hit that deals damage, so Sunder Armor or a
// bleed's landing doesn't roll it, where Classic rolls it on any landed melee hit (user ruling
// 2026-12-27, as Hand of Justice and Heart of Wyrmthalak; a lean, since the logs don't show the buff).
func TestForeverDragonbreathChiliNeedsDamage(t *testing.T) {
	const n = 500 // the chili's 10 sec cooldown holds it to one proc here
	for _, ruleset := range []proto.Ruleset{proto.Ruleset_RulesetForever, proto.Ruleset_RulesetClassic} {
		for _, damage := range []float64{0, 1} {
			sim, character := setupProcSim(t, ruleset, &proto.Consumes{DragonBreathChili: true})
			chili := character.GetSpell(ActionID{SpellID: 15851})
			target := sim.GetTargetUnit(0)
			// A main hand melee special; only its mask and flags reach the chili.
			strike := &Spell{Unit: &character.Unit, ProcMask: ProcMaskMeleeMHSpecial}
			for range n {
				character.OnSpellHitDealt(sim, strike, &SpellResult{Target: target, Outcome: OutcomeHit, Damage: damage})
			}
			got := chili.SpellMetrics()[target.UnitIndex].Casts
			if want := ruleset == proto.Ruleset_RulesetClassic || damage > 0; want != (got > 0) {
				t.Errorf("%v: %d chilis from %d landed melee hits dealing %.0f, want procs %v", ruleset, got, n, damage, want)
			}
		}
	}
}
