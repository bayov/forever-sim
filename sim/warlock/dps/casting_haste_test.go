package dps

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
)

// Spellstone's haste and Berserking are both aura 65, which multiplies with every other casting
// speed under Forever (Unit.MultiplyCastSpeed; the logs show it for the haste enchants, not for
// this pair).
func TestSpellstoneStacksWithBerserking(t *testing.T) {
	newTroll := func(imbue proto.WarlockOptions_WeaponImbue) (*core.Simulation, *DpsWarlock) {
		player := &proto.Player{
			Race:      proto.Race_RaceTroll,
			Class:     proto.Class_ClassWarlock,
			Level:     60,
			Equipment: &proto.EquipmentSpec{},
			Rotation:  &proto.APLRotation{},
			Spec:      &proto.Player_Warlock{Warlock: &proto.Warlock{Options: &proto.WarlockOptions{WeaponImbue: imbue}}},
		}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  &proto.Encounter{Duration: 120, Targets: []*proto.Target{core.NewDefaultTarget()}},
			SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()
		return sim, sim.Raid.Parties[0].Players[0].(*DpsWarlock)
	}

	_, base := newTroll(proto.WarlockOptions_NoWeaponImbue)
	sim, lock := newTroll(proto.WarlockOptions_Spellstone)
	speed := func() float64 { return base.CastSpeed / lock.CastSpeed }
	if got := speed(); math.Abs(got-1.02) > 1e-9 {
		t.Errorf("Spellstone makes casts x%.6f faster, want x1.02", got)
	}
	berserking := lock.GetAura("Berserking (10)")
	berserking.Activate(sim)
	if got := speed(); math.Abs(got-1.02*1.1) > 1e-9 {
		t.Errorf("Spellstone and Berserking make casts x%.6f faster, want x%.4f", got, 1.02*1.1)
	}
	berserking.Deactivate(sim)
	if got := speed(); math.Abs(got-1.02) > 1e-9 {
		t.Errorf("after Berserking casts are x%.6f faster, want x1.02", got)
	}
}
