package hunter

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
)

// Blizzard 2026-12-04 class tuning (t/2438971), live Dec 4 (hotfix post t/2403040/19): one test a
// hunter line. Hunter's Mark and Trueshot Aura are in sim/core's TestForeverBestLearnedRank and
// TestHuntersMarkDuty.

// Arcane Shot: hotfix push 114597's SpellEffect rows for 3044 and 14281-14287.
func TestForeverTuning20261204ArcaneShot(t *testing.T) {
	// 25 / 35 / 50 / 85 / 120 / 175 / 220 / 280 x0.7, rounded down (175 -> 122).
	for i, want := range []float64{18, 25, 35, 60, 84, 122, 154, 196} {
		if got := ArcaneShotBaseDamage[i+1]; got != want {
			t.Errorf("Arcane Shot rank %d: %v, want %v", i+1, got, want)
		}
	}
	if ArcaneShotBaseDamage[8] != 196 {
		t.Errorf("Arcane Shot rank 8: %v, want 196", ArcaneShotBaseDamage[8])
	}
}

// Lone Wolf: 15% damage done with no pet out (was 20%).
func TestForeverTuning20261204LoneWolf(t *testing.T) {
	multiplier := func(talents string) float64 {
		player := &proto.Player{
			Class:         proto.Class_ClassHunter,
			Race:          proto.Race_RaceHuman,
			Level:         60,
			Equipment:     core.GetGearSet("../../ui/hunter/gear_sets", "level60_phase1_synthetic_ranged").GearSet,
			TalentsString: talents,
			Spec:          PlayerOptionsNoPet,
		}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{core.NewDefaultTarget()}},
			SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()
		hunter := sim.Raid.Parties[0].Players[0].(HunterAgent).GetHunter()
		if hunter.pet != nil {
			t.Fatal("the no-pet hunter has a pet")
		}
		return hunter.PseudoStats.DamageDealtMultiplier
	}
	// The Lone Wolf preset, with and without the talent (Marksmanship row 7, the "1" of "2511").
	with, without := multiplier(LoneWolfTalents), multiplier("5-0053552501503051-5")
	if got := with / without; math.Abs(got-1.15) > 1e-9 {
		t.Errorf("Lone Wolf: damage done x%v, want x1.15", got)
	}
}

// Volley: a 30 sec cooldown.
func TestForeverTuning20261204Volley(t *testing.T) {
	sim, hunter, _ := newWeaveSim(t, "level60_phase1_synthetic_ranged", MarksmanshipTalents, 30)
	if hunter.Volley == nil || hunter.Volley.CD.Timer == nil {
		t.Fatal("no Volley or no Volley cooldown")
	}
	if got := hunter.Volley.CD.Duration; got != 30*time.Second {
		t.Errorf("Volley cooldown %v, want 30s", got)
	}
	if !hunter.Volley.Cast(sim, hunter.CurrentTarget) {
		t.Fatal("Volley didn't cast")
	}
	if got := hunter.Volley.TimeToReady(sim); got != 30*time.Second {
		t.Errorf("Volley ready in %v after the cast, want 30s", got)
	}
}

// Strider Kick: shares a cooldown with Aimed Shot and Multi-Shot.
func TestForeverTuning20261204StriderKickSharedCooldown(t *testing.T) {
	sim, hunter, _ := newWeaveSim(t, "level60_phase1_synthetic_survival", SurvivalTalents, 5)
	if hunter.StriderKick == nil || hunter.AimedShot == nil || hunter.MultiShot == nil {
		t.Fatal("missing Strider Kick, Aimed Shot or Multi-Shot")
	}
	if hunter.StriderKick.CD.Timer != hunter.AimedShot.CD.Timer || hunter.StriderKick.CD.Timer != hunter.MultiShot.CD.Timer {
		t.Fatal("Strider Kick doesn't share Aimed Shot's and Multi-Shot's cooldown")
	}
	if !hunter.StriderKick.Cast(sim, hunter.CurrentTarget) {
		t.Fatal("Strider Kick could not be cast")
	}
	for _, spell := range []*core.Spell{hunter.AimedShot, hunter.MultiShot} {
		if got := spell.TimeToReady(sim); got != 8*time.Second {
			t.Errorf("%v ready in %v after Strider Kick, want 8s", spell.ActionID, got)
		}
	}
}

// Summon Hawk: hotfix push 114597's SpellEffect rows: the dive bomb's base 32 / 47 / 85 / 108 ->
// 24 / 35 / 64 / 81 (effect 1) and its ranged attack power share 5% -> 4% (effect 4, $s4).
func TestForeverTuning20261204SummonHawk(t *testing.T) {
	for i, want := range []float64{24, 35, 64, 81} {
		if got := SummonHawkBaseDamage[i+1]; got != want {
			t.Errorf("Summon Hawk rank %d: %v, want %v", i+1, got, want)
		}
	}
	if summonHawkRAPCoefficient != 0.04 {
		t.Errorf("Summon Hawk ranged attack power share %v, want 0.04", summonHawkRAPCoefficient)
	}
}

// Tier 1 3-piece (client 71309, finding mechanics-20261205-3): every trap's cooldown 3 sec shorter,
// Immolation and Explosive Trap included.
func TestForeverTier1ThreePieceAllTraps(t *testing.T) {
	// No talents, so Survivalist's Discipline doesn't shorten the 30 sec.
	sim, hunter := newHunterSim(t, "", &proto.Debuffs{})
	agent := sim.Raid.Parties[0].Players[0]
	wildstalkerArmorBonuses[3](agent)
	for _, spell := range []*core.Spell{hunter.ImmolationTrap, hunter.ExplosiveTrap, hunter.FreezingTrap} {
		if spell == nil {
			t.Fatal("missing a trap")
		}
		if got := spell.CD.Duration; got != 27*time.Second {
			t.Errorf("%v cooldown %v with the 3-piece, want 27s", spell.ActionID, got)
		}
	}
}
