package holy

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
)

// The Holy lines of Blizzard's Dec 15 class tuning (t/2447984, core.ForeverDec15Tuning). The tests
// pinned with beforeDec15 hold the numbers of the game before it.

// beforeDec15 plays the game of 2026-12-14 for the rest of the test.
func beforeDec15(t *testing.T) {
	t.Helper()
	core.ForeverDateForTest("2026-12-14")
	t.Cleanup(func() { core.ForeverDateForTest("") })
}

// TestHolyShockDec15: Holy Shock's base heal doubles on top of Dec 7's 20% (rank 1 137 -> 274, rank 4
// 384 -> 768); the damage spell stays 334 to 362 (TestHolyShockHealDec7 checks it before Dec 15).
func TestHolyShockDec15(t *testing.T) {
	for _, c := range []struct {
		cast, heal int32
		base       float64
		learn      int
		perLevel   float64
		variance   float64
	}{
		{1311606, 1311605, 137 * 2, 0, 0, 0.07547169924},
	} {
		sim, pal, units := newHolySim(t, holyOpts{talents: talentHolyShock})
		noCrit(sim, pal, 0)
		noHealingPower(sim, pal, 0)
		hs, heal := spell(t, pal, c.cast), spell(t, pal, c.heal)
		low, high := c.base*(1-c.variance/2), c.base*(1+c.variance/2)
		checkSpan(t, "Holy Shock 1", sim, hs, heal, units[1], math.Round(low), math.Round(high), 0.06)
	}
	sim, pal, units := newHolySim(t, holyOpts{talents: talentHolyShock})
	noCrit(sim, pal, 0)
	noHealingPower(sim, pal, 0)
	hs, heal := spell(t, pal, 20930), spell(t, pal, 25903)
	low, high := docAt60(320, 0, 56, 60, 0.07894736528)
	checkSpan(t, "Holy Shock 4", sim, hs, heal, units[1], math.Round(2.4*low), math.Round(2.4*high), 0.06)
}

// TestOathOfLightDec15: the Oath costs nothing and adds 600 to Holy Light (unchanged), 350 to Flash
// of Light (was 175) and 600 to Holy Shock (was 345) on its target.
func TestOathOfLightDec15(t *testing.T) {
	sim, pal, units := holySim(t, talentOath, 0, 3)
	noCrit(sim, pal, 0)
	if mana, _ := castAt(t, sim, pal, spell(t, pal, 1328548), units[1]); mana != 0 {
		t.Errorf("Oath of Light cost %.2f, want 0", mana)
	}
	mean := func(s *core.Spell, target *core.Unit) float64 {
		total := 0.0
		for range 2000 {
			h, _ := healOf(sim, s, target)
			total += h
		}
		return total / 2000
	}
	for _, c := range []struct {
		id    int32
		bonus float64
	}{{25292, 600}, {19943, 350}, {20930, 600}} {
		s := spell(t, pal, c.id)
		if d := mean(s, units[1]) - mean(s, units[2]); math.Abs(d-c.bonus) > 0.03*c.bonus {
			t.Errorf("%d heals %.1f more on the Oath's target, want %.1f", c.id, d, c.bonus)
		}
	}
}

// TestInfusionOfLightDec15: no charges. After a Flash of Light crit every Holy Light in the next 15
// sec takes 1.5 s, and the one after takes 2.5 s again.
func TestInfusionOfLightDec15(t *testing.T) {
	sim, pal, units := holySim(t, talentInfusion, 0, 2)
	hl := spell(t, pal, 25292)
	noCrit(sim, pal, 100)
	castAt(t, sim, pal, spell(t, pal, 19943), units[1])
	noCrit(sim, pal, 0)
	for i := range 3 {
		if _, ct := castAt(t, sim, pal, hl, units[1]); ct != 1500*time.Millisecond {
			t.Errorf("Holy Light %d after the Flash of Light crit took %s, want 1.5 s", i+1, ct)
		}
	}
	advance(sim, 15*time.Second)
	if _, ct := castAt(t, sim, pal, hl, units[1]); ct != 2500*time.Millisecond {
		t.Errorf("Holy Light after the buff ran out took %s, want 2.5 s", ct)
	}
}

// TestIlluminationDec15: a crit gives back 70% of the base cost (was 50%): Holy Light 9's 660 -> 462,
// Flash of Light 6's 140 -> 98, Holy Shock 4's 325 -> 227.5.
func TestIlluminationDec15(t *testing.T) {
	for _, c := range []struct {
		id     int32
		refund float64
	}{{25292, 462}, {19943, 98}, {20930, 227.5}} {
		sim, pal, units := holySim(t, talentIllumination, 0, 2)
		s := spell(t, pal, c.id)
		pal.SpendMana(sim, 2000, pal.GetManaNotCastingMetrics())
		noCrit(sim, pal, 100)
		before := pal.CurrentMana()
		s.ApplyEffects(sim, units[1], s)
		if got := pal.CurrentMana() - before; math.Abs(got-c.refund) > 0.01 {
			t.Errorf("%d crit gave back %.2f mana, want %.2f", c.id, got, c.refund)
		}
	}
}

// TestLightsVigilDec15: every rank costs 20% less: 730 / 1000 / 1340 -> 584 / 800 / 1072.
func TestLightsVigilDec15(t *testing.T) {
	for _, c := range []struct {
		id   int32
		mana float64
	}{{1310911, 584}, {1311590, 800}, {1311595, 1072}} {
		sim, pal, units := holySim(t, talentVigil, 0, 2)
		if mana, _ := castAt(t, sim, pal, spell(t, pal, c.id), units[1]); math.Abs(mana-c.mana) > 0.5 {
			t.Errorf("Light's Vigil %d cost %.1f, want %.0f", c.id, mana, c.mana)
		}
	}
}
