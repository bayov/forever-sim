package enhancement

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
	"github.com/wowsims/classic/sim/shaman"
)

// The shaman lines of Blizzard's 2026-12-04 class tuning (t/2438971), live Dec 7, one test each,
// and the Elemental Tier 1 5 piece that client 1.60.1.71309 redesigned (mechanics-20261205-3).

// TestOrcShamanCallOfThunderHalvesLightningCost checks "Call of Thunder talent now also reduces the
// mana cost of Lightning Bolt and Chain Lightning by 50%": every learned rank of both costs half with
// the talent (one rank in this client), and Earth Shock costs the same.
func TestOrcShamanCallOfThunderHalvesLightningCost(t *testing.T) {
	_, none := newShamanSim(newOrcShaman(60, "", &proto.EnhancementShaman_Options{}), &proto.Debuffs{}, 2)
	_, with := newShamanSim(newOrcShaman(60, "0000000000001", &proto.EnhancementShaman_Options{}), &proto.Debuffs{}, 2)
	if !with.Talents.CallOfThunder || none.Talents.CallOfThunder {
		t.Fatalf("Call of Thunder: %v with, %v without, want true and false", with.Talents.CallOfThunder, none.Talents.CallOfThunder)
	}
	for _, c := range []struct {
		name       string
		with, none []*core.Spell
		share      float64
	}{
		{"Lightning Bolt", with.LightningBolt, none.LightningBolt, .5},
		{"Chain Lightning", with.ChainLightning, none.ChainLightning, .5},
		{"Earth Shock", with.EarthShock, none.EarthShock, 1},
	} {
		ranks := 0
		for rank, spell := range c.with {
			if spell == nil || c.none[rank] == nil {
				continue
			}
			ranks++
			got, base := spell.Cost.GetCurrentCost(), c.none[rank].Cost.GetCurrentCost()
			if math.Abs(got-base*c.share) > 1e-9 {
				t.Errorf("%s rank %d costs %.2f with Call of Thunder, want %.2f of %.2f", c.name, rank, got, c.share, base)
			}
		}
		if ranks == 0 {
			t.Errorf("%s: no rank to check", c.name)
		}
	}
}

// TestOrcShamanLightningMasteryTwoMinutes checks "Lightning Mastery cooldown reduced to 2 minutes
// (was 3 minutes)". TestOrcShamanLightningMastery casts it and checks the rest of the talent.
func TestOrcShamanLightningMasteryTwoMinutes(t *testing.T) {
	_, enh := newShamanSim(newOrcShaman(60, "0000000000001001", &proto.EnhancementShaman_Options{}), &proto.Debuffs{}, 2)
	mastery := enh.GetSpell(core.ActionID{SpellID: 16166})
	if mastery == nil {
		t.Fatalf("no Lightning Mastery spell")
	}
	if got := mastery.CD.Duration; got != 2*time.Minute {
		t.Errorf("Lightning Mastery's cooldown is %s, want 2m", got)
	}
}

// TestOrcShamanMaelstromWeaponSpellHitAndBoltDamage checks "Maelstrom Weapon now also increases
// Spell Hit chance by 1/3/5/7/9% and increases damage done by Lightning Bolt per stack of Maelstrom
// by 3/6/9/12/15%", read as both by talent rank: a flat 1/3/5/7/9% spell hit, and 3% a stack per
// rank on the Lightning Bolt the stacks go into, gone once the bolt has used them. The bonus is a
// factor of its own, multiplying the others (Concussion), not added to them.
func TestOrcShamanMaelstromWeaponSpellHitAndBoltDamage(t *testing.T) {
	_, base := newShamanSim(newOrcShaman(60, "", &proto.EnhancementShaman_Options{}), &proto.Debuffs{}, 2)
	baseHit := base.GetStat(stats.SpellHit)
	for points := 1; points <= 5; points++ {
		// Maelstrom Weapon is the seventeenth Enhancement talent.
		sim, enh := newShamanSim(newOrcShaman(60, fmt.Sprintf("-0000000000000000%d", points), &proto.EnhancementShaman_Options{}), &proto.Debuffs{}, 10)
		wantHit := []float64{0, 1, 3, 5, 7, 9}[points]
		if got := (enh.GetStat(stats.SpellHit) - baseHit) / core.SpellHitRatingPerHitChance; math.Abs(got-wantHit) > 1e-9 {
			t.Errorf("Maelstrom Weapon %d gives %.2f%% spell hit, want %.0f%%", points, got, wantHit)
		}

		lb := topRank(t, "Lightning Bolt", enh.LightningBolt)
		mw := enh.MaelstromWeaponAura
		lbBase, lbAdditive := lb.DamageMultiplier, lb.DamageMultiplierAdditive
		at(sim, 0.5, func(sim *core.Simulation) {
			enh.AutoAttacks.CancelAutoSwing(sim)
			for stacks := 1; stacks <= 5; stacks++ {
				mw.Activate(sim)
				mw.SetStacks(sim, int32(stacks))
				want := 1 + .03*float64(points*stacks)
				if got := lb.DamageMultiplier / lbBase; math.Abs(got-want) > 1e-9 {
					t.Errorf("Maelstrom Weapon %d with %d stacks: Lightning Bolt deals x%.2f, want x%.2f", points, stacks, got, want)
				}
				if lb.DamageMultiplierAdditive != lbAdditive {
					t.Errorf("Maelstrom Weapon %d with %d stacks: Lightning Bolt's additive bonus moved to %.2f, want it a factor of its own", points, stacks, lb.DamageMultiplierAdditive)
				}
			}
			castNow(t, sim, enh, lb)
			if mw.IsActive() || math.Abs(lb.DamageMultiplier/lbBase-1) > 1e-9 {
				t.Errorf("Maelstrom Weapon %d: after the bolt, stacks up %v and its bonus x%.2f, want gone", points, mw.IsActive(), lb.DamageMultiplier/lbBase)
			}
		})
		runSim(sim)
	}
}

// TestOrcShamanElementalTier1FivePiece checks the Elemental Tier 1 5 piece as client 1.60.1.71309
// redesigned it (1301711, mechanics-20261205-3): Lightning Mastery's cooldown 30 sec shorter, 90 sec
// with the 2 min cooldown, and Chain Lightning's untouched. The synthetic set has two pieces, so we
// apply the bonus straight.
func TestOrcShamanElementalTier1FivePiece(t *testing.T) {
	sim, enh := newShamanSim(newOrcShaman(60, "0000000000001001", &proto.EnhancementShaman_Options{}), &proto.Debuffs{}, 5)
	mastery := enh.GetSpell(core.ActionID{SpellID: 16166})
	chain := topRank(t, "Chain Lightning", enh.ChainLightning)
	if mastery == nil {
		t.Fatalf("no Lightning Mastery spell")
	}
	chainCooldown := chain.CD.Duration
	shaman.ItemSetElementalSyntheticPhase1.Bonuses[5](enh)
	if got := mastery.CD.Duration; got != 90*time.Second {
		t.Errorf("with the 5 piece Lightning Mastery's cooldown is %s, want 1m30s", got)
	}
	if got := chain.CD.Duration; got != chainCooldown {
		t.Errorf("the 5 piece moved Chain Lightning's cooldown to %s, want %s", got, chainCooldown)
	}
	at(sim, 1, func(sim *core.Simulation) {
		castNow(t, sim, enh, mastery)
		if readyAt, want := mastery.ReadyAt(), sim.CurrentTime+90*time.Second; readyAt != want {
			t.Errorf("Lightning Mastery is ready again at %s, want %s", readyAt, want)
		}
	})
	runSim(sim)
}
