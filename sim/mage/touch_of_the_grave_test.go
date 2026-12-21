package mage

import (
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
)

// Touch of the Grave rolls once on each target an area attack lands on, not once on the cast
// (Warcraft Logs, 2026-12-21: drains follow 38% of Arcane Explosions that land on one target and
// 61% of those that land on two, where one roll gives 30%). An Undead mage's 300 Arcane
// Explosions, each past the 15 sec cooldown, set off the drain more often against four targets
// than against one.
func TestMageArcaneExplosionRollsTouchOfTheGravePerTarget(t *testing.T) {
	drains := func(targets int) int {
		player := &proto.Player{
			Race:      proto.Race_RaceUndead,
			Class:     proto.Class_ClassMage,
			Level:     60,
			Equipment: &proto.EquipmentSpec{},
			Spec:      &proto.Player_Mage{Mage: &proto.Mage{Options: &proto.Mage_Options{}}},
			Rotation:  &proto.APLRotation{},
		}
		var encounterTargets []*proto.Target
		for range targets {
			encounterTargets = append(encounterTargets, core.NewDefaultTarget())
		}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  &proto.Encounter{Duration: 20000, Targets: encounterTargets},
			SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()
		sim.PrePull()
		mage := sim.Raid.Parties[0].Players[0].(*Mage)
		explosion := topRank(t, "Arcane Explosion", mage.ArcaneExplosion)
		explosion.Cost.Multiplier = 0
		for range 300 {
			mage.SetGCDTimer(sim, sim.CurrentTime)
			if !explosion.Cast(sim, mage.CurrentTarget) {
				t.Fatalf("Arcane Explosion didn't cast at %v", sim.CurrentTime)
			}
			advanceMageSim(sim, 16*time.Second)
		}
		drain := mage.GetSpell(core.ActionID{SpellID: 1260201})
		if drain == nil {
			t.Fatal("the Undead mage has no Touch of the Grave")
		}
		casts := 0
		for _, m := range drain.SpellMetrics() {
			casts += int(m.Casts)
		}
		return casts
	}
	one, four := drains(1), drains(4)
	// One roll of 30% on 300 casts gives about 90 drains, and four give about 190 (1 - 0.7^4 = 76%
	// of casts, less the misses).
	if one < 50 || one > 125 {
		t.Errorf("%d drains in 300 casts on one target, want about 80", one)
	}
	if four < one+50 {
		t.Errorf("%d drains in 300 casts on four targets against %d on one, want many more", four, one)
	}
}
