package hunter

import (
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
)

// Wildstalker Armor's 4-piece 36 attack power against Beasts counts for shots too (aura 131,
// client 1.60.1.71619).
func TestWildstalkerBeastAttackPowerIsRangedToo(t *testing.T) {
	// The beast mastery preset wears 5 Wildstalker pieces.
	gear := core.GetGearSet("../../ui/hunter/gear_sets", "level60_phase1_hunter_bm").GearSet
	target := core.NewDefaultTarget()
	target.MobType = proto.MobType_MobTypeBeast
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid: core.SinglePlayerRaidProto(&proto.Player{
			Class: proto.Class_ClassHunter, Race: proto.Race_RaceOrc, Level: 60, Equipment: gear,
			TalentsString: MarksmanshipTalents, Spec: PlayerOptionsNoPet, Rotation: &proto.APLRotation{},
		}, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{target}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	hunter := sim.Raid.Parties[0].Players[0].(HunterAgent).GetHunter()
	for _, castType := range []proto.CastType{proto.CastType_CastTypeMainHand, proto.CastType_CastTypeRanged} {
		if got := hunter.AttackTables[sim.Encounter.TargetUnits[0].UnitIndex][castType].BonusAttackPowerTaken; got != 36 {
			t.Errorf("%s attack power against the Beast is %.0f, want 36", castType, got)
		}
	}
}
