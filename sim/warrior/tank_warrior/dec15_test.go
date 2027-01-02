package tankwarrior

import (
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/stats"
	"github.com/wowsims/classic/sim/warrior"
)

// The Warrior lines of the 2026-12-15 tuning (core.ForeverDec15Tuning; sim/warrior/spearing_strike.go,
// mortal_strike.go and talents.go applyEnrage), each against the game of 2026-12-14.

// dec15Tank is newTank in the game of the given day (FOREVER_DATE), "" for every change we know of.
func dec15Tank(t *testing.T, day, talents string) (*core.Simulation, *warrior.Warrior) {
	t.Helper()
	core.ForeverDateForTest(day)
	t.Cleanup(func() { core.ForeverDateForTest("") })
	return newTank(t, talents, bulwark)
}

// TestDec15SpearingStrike: Spearing Strike gives 15 Rage on a 15 sec cooldown, hit or miss; it cost
// 15 Rage on a 20 sec cooldown before.
func TestDec15SpearingStrike(t *testing.T) {
	for _, c := range []struct {
		day      string
		rage     float64
		cooldown time.Duration
	}{{"", 15, 15 * time.Second}, {"2026-12-14", -15, 20 * time.Second}} {
		sim, war := dec15Tank(t, c.day, "000000001")
		war.Stance = warrior.BattleStance
		spell := war.SpearingStrike
		if spell == nil {
			t.Fatal("no Spearing Strike")
		}
		war.AddRage(sim, 50, war.RageRefundMetrics)
		war.GCD.Reset()
		before := war.CurrentRage()
		if !spell.Cast(sim, war.CurrentTarget) {
			t.Fatalf("%q: Spearing Strike didn't cast", c.day)
		}
		got := war.CurrentRage() - before
		if c.rage < 0 && got > -15+1e-9 { // a miss refunds 80% of the cost before Dec 15
			near(t, "Rage from a missed Spearing Strike on "+c.day, got, -3, 1e-9)
		} else {
			near(t, "Rage from Spearing Strike on "+c.day, got, c.rage, 1e-9)
		}
		if spell.CD.Duration != c.cooldown {
			t.Errorf("%q: Spearing Strike's cooldown is %s, want %s", c.day, spell.CD.Duration, c.cooldown)
		}
	}
}

// bossHit is a spell of the boss's, for a hit the warrior takes.
func bossHit(war *warrior.Warrior) *core.Spell { return &core.Spell{Unit: war.CurrentTarget} }

// TestEnrageSelfDamage checks that damage the warrior does to itself never gives Enrage, crits
// included (user ruling 2027-01-01, Forever's Warcraft Logs: 0 of about 560 self-hits).
func TestEnrageSelfDamage(t *testing.T) {
	sim, war := dec15Tank(t, "", "-00000005")
	trigger := war.GetAura("Enrage Trigger")
	self := &core.Spell{Unit: &war.Unit}
	for i := 0; i < 200; i++ {
		for _, outcome := range []core.HitOutcome{core.OutcomeHit, core.OutcomeCrit} {
			trigger.OnSpellHitTaken(trigger, sim, self, &core.SpellResult{Damage: 500, Outcome: outcome})
		}
	}
	if war.EnrageAura.IsActive() {
		t.Error("a self-hit gave Enrage")
	}
	trigger.OnSpellHitTaken(trigger, sim, bossHit(war), &core.SpellResult{Damage: 500, Outcome: core.OutcomeCrit})
	if !war.EnrageAura.IsActive() {
		t.Error("the boss's crit gave no Enrage")
	}
}

// TestDec15Enrage: a crit taken gives the strong Enrage (5% a point), any other damaging hit the 30%
// chance at 2% a point, and a weaker proc replaces the strong one only with under 3 sec of it left.
// Before, a crit was a hit like any other.
func TestDec15Enrage(t *testing.T) {
	crit := &core.SpellResult{Damage: 100, Outcome: core.OutcomeCrit}
	hit := &core.SpellResult{Damage: 100, Outcome: core.OutcomeHit}
	mult := func(war *warrior.Warrior) float64 {
		return war.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical]
	}
	// hitUntilProc takes hits until the 30% roll fires (the trigger is a permanent aura).
	hitUntilProc := func(sim *core.Simulation, war *warrior.Warrior, trigger *core.Aura, procs func() bool) {
		for i := 0; i < 200 && !procs(); i++ {
			trigger.OnSpellHitTaken(trigger, sim, bossHit(war), hit)
		}
	}

	for points := 1; points <= 5; points++ {
		talents := "-0000000" + string(rune('0'+points))
		sim, war := dec15Tank(t, "", talents)
		trigger := war.GetAura("Enrage Trigger")
		base := mult(war)

		trigger.OnSpellHitTaken(trigger, sim, bossHit(war), crit)
		near(t, "crit Enrage with "+talents, mult(war)/base, 1+0.05*float64(points), 1e-9)

		// A weak proc 9.5 sec into it (2.5 sec left) replaces it, as a fresh 12 sec one.
		advance(sim, 9500*time.Millisecond)
		hitUntilProc(sim, war, trigger, func() bool { return war.EnrageAura.RemainingDuration(sim) > 11*time.Second })
		near(t, "weak Enrage over a fading strong one", mult(war)/base, 1+0.02*float64(points), 1e-9)

		// A crit puts the strong one back, and a weak proc with 3+ sec left leaves it alone.
		trigger.OnSpellHitTaken(trigger, sim, bossHit(war), crit)
		advance(sim, 2*time.Second)
		for i := 0; i < 50; i++ {
			trigger.OnSpellHitTaken(trigger, sim, bossHit(war), hit)
		}
		near(t, "strong Enrage kept against weak procs", mult(war)/base, 1+0.05*float64(points), 1e-9)
		if r := war.EnrageAura.RemainingDuration(sim); r != 10*time.Second {
			t.Errorf("strong Enrage has %s left after weak procs, want 10s", r)
		}
		advance(sim, 11*time.Second)
		near(t, "Physical damage after Enrage", mult(war), base, 1e-9)
	}

	// 2026-12-14: no crit Enrage, a crit only rolls the 30%.
	sim, war := dec15Tank(t, "2026-12-14", "-00000005")
	trigger := war.GetAura("Enrage Trigger")
	base := mult(war)
	for i := 0; i < 200 && !war.EnrageAura.IsActive(); i++ {
		trigger.OnSpellHitTaken(trigger, sim, bossHit(war), crit)
	}
	near(t, "crit Enrage on 2026-12-14", mult(war)/base, 1.10, 1e-9)
}
