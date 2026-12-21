package sim

import (
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// The raid's Thorns and Retribution Aura scale with their caster's spell power on Forever (client
// 71346: Thorns 9910 base 18, Retribution Aura 10301 base 20). Warcraft Logs' median procs over the
// log tanks' kills are about 32 for Thorns (45 kills) and 56 for Retribution Aura (14 kills), so the
// raid copies carry a nominal caster power (buffs.go): 18 + 6% x 235 and 20 + 6% x 600.
func TestRaidForeverThornsRetributionProcs(t *testing.T) {
	rsr := raidOf(t, "rogue__subtlety", []*proto.Player{idle(raidPlayer(t, "rogue__subtlety"))}, 1)
	rsr.Raid.Buffs.Thorns = proto.TristateEffect_TristateEffectImproved
	rsr.Raid.Buffs.RetributionAura = proto.TristateEffect_TristateEffectImproved
	sim := stepRaid(rsr)
	char := member(sim, 0, 0)
	target := char.CurrentTarget

	// The same multipliers (the boss's debuffs, the caster's) apply to the base and the bonus, so the
	// proc's ratio to a bare-base hit through the same spell is what the nominal power sets (the
	// game floors a hit's damage).
	check := func(id int32, base, want float64) {
		t.Helper()
		spell := char.GetSpell(core.ActionID{SpellID: id})
		if spell == nil {
			t.Fatalf("no spell %d", id)
		}
		spell.BonusHitRating = 1e6
		bare := spell.CalcDamage(sim, target, base, spell.OutcomeMagicHit).Damage
		castFree(sim, spell)
		got := spell.SpellMetrics()[target.UnitIndex].TotalDamage
		if bare == 0 || got > bare/base*want || got <= bare/base*want-1 {
			t.Errorf("spell %d: proc %.3f over a bare base hit %.3f, want %.3f (floored)", id, got, bare, bare/base*want)
		}
	}
	raidAt(sim, 1, func(sim *core.Simulation) {
		check(9910, 18, 18+0.06*235)
		check(10301, 20, 20+0.06*600)
	})
	runSteps(sim)
}
