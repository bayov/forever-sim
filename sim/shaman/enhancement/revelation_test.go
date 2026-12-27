package enhancement

import (
	"testing"

	"github.com/wowsims/classic/sim/common"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/shaman"
)

// TestOrcShamanFireNovaRevelation checks that Fire Nova rolls and spends Revelation under Forever
// (user ruling 2026-12-23, Forever's Warcraft Logs: 13 of 157 waves whose first hit didn't crit
// gave it, and all 8 waves cast with it up spent it), while the Searing Totem's attacks still
// neither roll nor spend it. A Fire Nova hit that crits rolls nothing, one that lands without a
// crit gives the charge, the next Fire Nova's hits get its +100% crit, and the cast spends it.
func TestOrcShamanFireNovaRevelation(t *testing.T) {
	defer func(old float64) { common.RevelationProcChance = old }(common.RevelationProcChance)
	common.RevelationProcChance = 1

	sim, enh := weaponSim{level: 60, weapon: &proto.ItemSpec{Id: darkEdge, Enchant: common.RevelationEffectID}, seconds: 30}.start()
	sim.PrePull()
	buff := enh.GetAura("Revelation")
	if buff == nil {
		t.Fatal("no Revelation aura")
	}
	fireNova := topRank(t, "Fire Nova", enh.FireNova)
	hits := topRank(t, "Fire Nova", enh.FireNovaHits)
	searingAttack := lastSpell(enh, shaman.SearingTotemAttackSpellId[:], 0)

	check := func(seconds float64, what string, want bool) {
		at(sim, seconds, func(sim *core.Simulation) {
			if buff.IsActive() != want {
				t.Errorf("at %s, %s: Revelation up %v, want %v", sim.CurrentTime, what, buff.IsActive(), want)
			}
		})
	}
	deal := func(seconds float64, spell *core.Spell, outcome core.HitOutcome) {
		at(sim, seconds, func(sim *core.Simulation) {
			spell.CalcAndDealDamage(sim, enh.CurrentTarget, 100, forcedOutcome(outcome))
		})
	}

	at(sim, 0.5, func(sim *core.Simulation) {
		enh.AutoAttacks.CancelAutoSwing(sim)
		castNow(t, sim, enh, topRank(t, "Searing Totem", enh.SearingTotem))
	})
	deal(1, searingAttack, core.OutcomeHit)
	check(1.5, "after a Searing Totem hit", false)
	deal(2, hits, core.OutcomeCrit)
	check(2.5, "after a Fire Nova crit", false)
	deal(3, hits, core.OutcomeHit)
	check(3.5, "after a Fire Nova hit without a crit", true)
	deal(4, searingAttack, core.OutcomeHit)
	check(4.5, "after a Searing Totem hit under it", true)
	// The next Fire Nova's hits crit by it (the crit goes on a spell only while its effects run).
	critsBefore := 0
	at(sim, 5, func(sim *core.Simulation) {
		critsBefore = int(hits.SpellMetrics()[enh.CurrentTarget.UnitIndex].Crits)
		castNow(t, sim, enh, fireNova)
		if crits := int(hits.SpellMetrics()[enh.CurrentTarget.UnitIndex].Crits); crits != critsBefore+1 {
			t.Errorf("Fire Nova's hit under Revelation: %d crits, want %d", crits, critsBefore+1)
		}
	})
	check(5.5, "after the next Fire Nova cast", false)
	at(sim, 5.5, func(sim *core.Simulation) {
		if hits.BonusCritRating != 0 {
			t.Errorf("Fire Nova's hits keep %.0f crit rating after the cast spent it", hits.BonusCritRating)
		}
	})
	runSim(sim)
}
