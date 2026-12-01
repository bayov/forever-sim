package hunter

import (
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"google.golang.org/protobuf/encoding/protojson"
	googleProto "google.golang.org/protobuf/proto"
)

// A hunter with the ranged slot empty (a gear ranking sims the set without its ranged pick) has no
// Auto Shot. Its ranged swing duration was 0, so the swing came due again in the same instant and
// the sim never left it. With the shot at NeverExpires, a rotation that waits on it (the MM weave
// waits for a moment after the next Auto Shot) must wait out the fight, not overflow into the past
// and end its wait in the same instant forever.
func TestNoRangedWeaponFinishes(t *testing.T) {
	waitOnShot := &proto.APLRotation{}
	if err := protojson.Unmarshal([]byte(`{"priorityList": [{"action": {"wait": {"duration": {"math": {
		"lhs": {"const": {"val": "0.2s"}}, "op": "OpSub", "rhs": {"math": {
			"lhs": {"autoSwingTime": {"autoType": "Ranged"}}, "op": "OpSub",
			"rhs": {"autoTimeToNext": {"autoType": "Ranged"}}}}}}}}}]}`), waitOnShot); err != nil {
		t.Fatal(err)
	}
	for _, ruleset := range []proto.Ruleset{proto.Ruleset_RulesetForever, proto.Ruleset_RulesetClassic} {
		for _, rotation := range []*proto.APLRotation{{}, waitOnShot} {
			t.Run(ruleset.String(), func(t *testing.T) {
				gear := googleProto.Clone(core.GetGearSet("../../ui/hunter/gear_sets", "level60_phase1_synthetic_ranged").GearSet).(*proto.EquipmentSpec)
				gear.Items[proto.ItemSlot_ItemSlotRanged] = &proto.ItemSpec{}
				player := &proto.Player{
					Class:              proto.Class_ClassHunter,
					Race:               proto.Race_RaceDwarf,
					Level:              60,
					Equipment:          gear,
					Spec:               PlayerOptionsNoPet,
					Rotation:           rotation,
					DistanceFromTarget: 20,
				}
				done := make(chan *proto.RaidSimResult, 1)
				go func() {
					done <- core.RunRaidSim(&proto.RaidSimRequest{
						Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
						Encounter:  &proto.Encounter{Duration: 30, Targets: []*proto.Target{core.NewDefaultTarget()}},
						SimOptions: &proto.SimOptions{Ruleset: ruleset, RandomSeed: 1, Iterations: 2},
					})
				}()
				select {
				case res := <-done:
					if res.Error != nil {
						t.Fatalf("sim failed: %v", res.Error.Message)
					}
				case <-time.After(30 * time.Second):
					t.Fatalf("sim with an empty ranged slot did not finish")
				}
			})
		}
	}
}

// A thrown weapon shoots nothing for a hunter: Auto Shot (75) and the shots need a bow, gun or
// crossbow (SpellEquippedItems subclass mask 262156, thrown is 65536). Ankle Slicers (284587,
// thrown) gives its stats and no Auto Shot or Arcane Shot; the bow it replaced shoots.
func TestThrownWeaponShootsNothing(t *testing.T) {
	for _, c := range []struct {
		ranged int32
		shoots bool
	}{{284587, false}, {0, true}} {
		gear := googleProto.Clone(core.GetGearSet("../../ui/hunter/gear_sets", "level60_phase1_synthetic_ranged").GearSet).(*proto.EquipmentSpec)
		if c.ranged != 0 {
			gear.Items[proto.ItemSlot_ItemSlotRanged] = &proto.ItemSpec{Id: c.ranged}
		}
		player := &proto.Player{
			Class:              proto.Class_ClassHunter,
			Race:               proto.Race_RaceOrc,
			Level:              60,
			Equipment:          gear,
			TalentsString:      MarksmanshipTalents,
			Spec:               PlayerOptionsNoPet,
			Rotation:           &proto.APLRotation{},
			DistanceFromTarget: 20,
		}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{core.NewDefaultTarget()}},
			SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()
		sim.PrePull()
		hunter := sim.Raid.Parties[0].Players[0].(HunterAgent).GetHunter()
		if hunter.canShoot != c.shoots {
			t.Errorf("ranged %d: the hunter can shoot %v, want %v", c.ranged, hunter.canShoot, c.shoots)
		}
		if got := hunter.ArcaneShot.CanCast(sim, sim.GetTargetUnit(0)); got != c.shoots {
			t.Errorf("ranged %d: Arcane Shot castable %v, want %v", c.ranged, got, c.shoots)
		}
		if got := hunter.AutoAttacks.Ranged().SwingSpeed > 0; got != c.shoots {
			t.Errorf("ranged %d: Auto Shot has a weapon %v, want %v", c.ranged, got, c.shoots)
		}
	}
}
