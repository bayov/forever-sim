//go:build with_db

package common_test

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/common"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
	"github.com/wowsims/classic/sim/mage"
)

// takeSwing lands one of the target's white swings on m with the outcome.
func takeSwing(sim *core.Simulation, m *mage.Mage, outcome core.HitOutcome) {
	result := m.CurrentTarget.AutoAttacks.MHAuto().CalcAndDealDamage(sim, &m.Unit, 1, func(_ *core.Simulation, result *core.SpellResult, _ *core.AttackTable) {
		result.Outcome = outcome
		if !result.Landed() {
			result.Damage = 0
		}
	})
	m.GainHealth(sim, result.Damage, m.NewHealthMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionHealingModel}))
}

// Vigilance Charm (1302264): 20% Dodge for 20 sec or until 3 dodges, 6 min cooldown, 20 sec on the
// defensive trinkets' shared one.
func TestForeverVigilanceCharm(t *testing.T) {
	sim, m := newForeverMageTank(t, common.VigilanceCharm)
	use := m.GetMajorCooldown(core.ActionID{ItemID: common.VigilanceCharm})
	if use == nil || !use.Type.Matches(core.CooldownTypeSurvival) {
		t.Fatal("no defensive use on Vigilance Charm")
	}
	if use.Spell.CD.Duration != 6*time.Minute || use.Spell.SharedCD.Duration != 20*time.Second || use.Spell.SharedCD.Timer != m.GetDefensiveTrinketCD() {
		t.Errorf("Vigilance Charm's cooldowns are %v and %v shared, want 6 min and 20 sec on the defensive trinkets", use.Spell.CD.Duration, use.Spell.SharedCD.Duration)
	}
	buff := m.GetAura("Vigilant")
	before := m.GetStat(stats.Dodge)
	dodge := func() float64 { return m.GetStat(stats.Dodge) - before }
	if !use.Spell.Cast(sim, &m.Unit) {
		t.Fatal("Vigilance Charm didn't cast")
	}
	if got := dodge(); math.Abs(got-20) > 1e-9 || buff.Duration != 20*time.Second {
		t.Errorf("Vigilant gives %.1f Dodge for %v, want 20 for 20 sec", got, buff.Duration)
	}
	for _, outcome := range []core.HitOutcome{core.OutcomeHit, core.OutcomeMiss, core.OutcomeParry, core.OutcomeBlock} {
		takeSwing(sim, m, outcome)
	}
	if got := buff.GetStacks(); got != 3 {
		t.Fatalf("%d dodges left after attacks we didn't dodge, want 3", got)
	}
	takeSwing(sim, m, core.OutcomeDodge)
	takeSwing(sim, m, core.OutcomeDodge)
	if got := dodge(); !buff.IsActive() || math.Abs(got-20) > 1e-9 {
		t.Errorf("after 2 dodges Vigilant gives %.1f Dodge, want 20 still", got)
	}
	takeSwing(sim, m, core.OutcomeDodge)
	if got := dodge(); buff.IsActive() || math.Abs(got) > 1e-9 {
		t.Errorf("after 3 dodges Vigilant gives %.1f Dodge, want it gone", got)
	}
}

// The Lion Horn of Stormwind (20847): 5% on each melee hit taken, once in 60 sec, for 725 bonus armor
// over 30 sec (18946).
func TestForeverLionHornOfStormwind(t *testing.T) {
	sim, m := newForeverMageTank(t, common.LionHornOfStormwind)
	buff := m.GetAura("The Lion Horn of Stormwind")
	if buff == nil || buff.Duration != 30*time.Second {
		t.Fatal("no 30 sec Lion Horn buff")
	}
	before := m.GetStat(stats.Armor)
	const hits = 20000
	procs := 0
	for range hits {
		sim.CurrentTime += 61 * time.Second // past the cooldown every time
		takeSwing(sim, m, core.OutcomeDodge)
		if buff.IsActive() {
			t.Fatal("a dodged swing procced the horn")
		}
		takeSwing(sim, m, core.OutcomeHit)
		if !buff.IsActive() {
			continue
		}
		procs++
		if got := m.GetStat(stats.Armor) - before; math.Abs(got-725) > 1e-6 {
			t.Fatalf("the horn gives %.1f armor, want 725", got)
		}
		buff.Deactivate(sim)
		for range 50 {
			takeSwing(sim, m, core.OutcomeHit)
		}
		if buff.IsActive() {
			t.Fatal("the horn procced again within its 60 sec cooldown")
		}
	}
	if rate := float64(procs) / hits; math.Abs(rate-0.05) > 0.007 {
		t.Errorf("the horn procced on %.2f%% of melee hits taken, want 5%%", 100*rate)
	}
}
