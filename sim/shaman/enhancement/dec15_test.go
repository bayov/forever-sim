package enhancement

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/shaman"
)

// The Shaman lines of the class tuning of 2026-12-15 (Blizzard's post t/2447984, first post;
// live in hotfix push 115007 and the hotfix post t/2403040/26), core.ForeverDec15Tuning.

// beforeDec15 plays the game of 2026-12-14, before the tuning, for the rest of the test.
func beforeDec15(t *testing.T) {
	t.Helper()
	core.ForeverDateForTest("2026-12-14")
	t.Cleanup(func() { core.ForeverDateForTest("") })
}

const restoPurification = "--000000000000005"

// TestDec15Riptide: rank 3 heals 161 + 20% of healing power a tick (was 10%), one tick at the
// cast and five on the 3 sec period (was five), with Purification's 10%; an 8 sec cooldown (was
// 12); a Chain Heal at its target heals 50% more (was 25%).
func TestDec15Riptide(t *testing.T) {
	sim, enh := healSim(t, 60, restoRiptidePurif, 100, 0)
	r3 := enh.RiptideRanks[3]
	if got := r3.CD.Duration; got != 8*time.Second {
		t.Errorf("Riptide's cooldown is %s, want 8s", got)
	}
	if got := r3.Hot(&enh.Unit).BonusCoefficient; math.Abs(got-0.2) > 1e-9 {
		t.Errorf("Riptide rank 3's tick coefficient is %.3f, want 0.2", got)
	}
	tick := (161 + 0.2*100) * 1.1
	atOnce := healOnce(t, sim, enh, r3, 1, 0)
	var start float64
	at(sim, 1.15, func(sim *core.Simulation) { start = enh.CurrentHealth() })
	at(sim, 16.5, func(sim *core.Simulation) {
		if math.Abs(*atOnce-tick) > 1 {
			t.Errorf("Riptide healed %.1f at the cast, want one tick, %.1f", *atOnce, tick)
		}
		if got := enh.CurrentHealth() - start; math.Abs(got-5*tick) > 1 {
			t.Errorf("Riptide's ticks after the cast healed %.1f, want 5 ticks, %.1f", got, 5*tick)
		}
	})
	at(sim, 8.9, func(sim *core.Simulation) {
		if r3.CD.IsReady(sim) {
			t.Error("Riptide is ready 7.9 sec after the cast")
		}
	})
	at(sim, 9.01, func(sim *core.Simulation) {
		if !r3.CD.IsReady(sim) {
			t.Error("Riptide isn't ready 8 sec after the cast")
		}
	})
	runSim(sim)

	chain := func(withRiptide bool) float64 {
		sim, enh := healSim(t, 60, restoRiptidePurif, 0, 0)
		if withRiptide {
			at(sim, 0.5, func(sim *core.Simulation) {
				enh.AddMana(sim, enh.MaxMana(), enh.GetManaNotCastingMetrics())
				castNow(t, sim, enh, enh.Riptide)
			})
		}
		// Purification takes Chain Heal's cast to 2 sec; Riptide's next ticks are at 3.5 and 6.5.
		got := healOnce(t, sim, enh, enh.ChainHeal[3], 1.2, 2)
		runSim(sim)
		return *got
	}
	low, high := shaman.ChainHealRanks[3].At(60)
	if got := chain(true); got < low*1.1*1.5-0.5 || got > high*1.1*1.5+0.5 {
		t.Errorf("Chain Heal with Riptide up healed %.1f, want %.1f to %.1f", got, low*1.1*1.5, high*1.1*1.5)
	}
}

// TestDec15Purification: Purification takes 0.1 sec a point off Healing Wave's and Chain Heal's
// cast, none off Lesser Healing Wave's, from 2026-12-15, and none before.
func TestDec15Purification(t *testing.T) {
	casts := func() (hw, ch, lhw time.Duration) {
		_, enh := healSim(t, 60, restoPurification, 0, 0)
		return enh.HealingWave[10].DefaultCast.CastTime, enh.ChainHeal[3].DefaultCast.CastTime, enh.LesserHealingWave[6].DefaultCast.CastTime
	}
	if hw, ch, lhw := casts(); hw != 2500*time.Millisecond || ch != 2000*time.Millisecond || lhw != 1500*time.Millisecond {
		t.Errorf("Purification 5: Healing Wave %s, Chain Heal %s, Lesser Healing Wave %s; want 2.5s, 2s, 1.5s", hw, ch, lhw)
	}
	_, onePoint := healSim(t, 60, "--000000000000001", 0, 0)
	if got := onePoint.HealingWave[10].DefaultCast.CastTime; got != 2900*time.Millisecond {
		t.Errorf("Purification 1: Healing Wave %s, want 2.9s", got)
	}
	beforeDec15(t)
	if hw, ch, _ := casts(); hw != 3*time.Second || ch != 2500*time.Millisecond {
		t.Errorf("FOREVER_DATE=2026-12-14, Purification 5: Healing Wave %s, Chain Heal %s; want 3s, 2.5s", hw, ch)
	}
}

// TestDec15TidalFocus: Tidal Focus takes 2% a point off our heals' mana (was 1%).
func TestDec15TidalFocus(t *testing.T) {
	cost := func() float64 {
		_, enh := healSim(t, 60, "--05", 0, 0)
		return enh.HealingWave[10].Cost.GetCurrentCost()
	}
	if got := cost(); math.Abs(got-620*0.9) > 0.01 {
		t.Errorf("Healing Wave costs %.1f with Tidal Focus 5, want %.1f", got, 620*0.9)
	}
	beforeDec15(t)
	if got := cost(); math.Abs(got-620*0.95) > 0.01 {
		t.Errorf("FOREVER_DATE=2026-12-14: Healing Wave costs %.1f with Tidal Focus 5, want %.1f", got, 620*0.95)
	}
}

// TestDec15ManaTide: each rank gives 25% more mana a tick: 110, 166, 246 and 363.
func TestDec15ManaTide(t *testing.T) {
	for _, c := range []struct {
		level int32
		tick  float64
	}{{25, 110}, {38, 166}, {48, 246}, {58, 363}} {
		sim, enh := newShamanSim(newOrcShaman(c.level, "--000000000001", &proto.EnhancementShaman_Options{}), &proto.Debuffs{}, 10)
		manaTide := topRank(t, "Mana Tide Totem", enh.ManaTideTotem)
		at(sim, 1, func(sim *core.Simulation) {
			enh.SpendMana(sim, enh.CurrentMana()-100, enh.GetManaNotCastingMetrics())
			castNow(t, sim, enh, manaTide)
		})
		var before float64
		at(sim, 3.999, func(sim *core.Simulation) { before = enh.CurrentMana() })
		at(sim, 4.001, func(sim *core.Simulation) {
			if got := enh.CurrentMana() - before; math.Abs(got-c.tick) > 0.1 {
				t.Errorf("level %d: the first tick gave %.2f mana, want %.0f", c.level, got, c.tick)
			}
		})
		runSim(sim)
	}
}
