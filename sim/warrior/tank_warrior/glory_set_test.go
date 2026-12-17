package tankwarrior

import (
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
	"slices"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/warrior"
)

// TestForeverBattleplateOfGloryFive: the Protection 5 piece (1301722) takes 60 sec off Last Stand
// since client 71309, not 30 sec off Shield Wall (finding mechanics-20261205-3).
func TestForeverBattleplateOfGloryFive(t *testing.T) {
	sim, war := newTank(t, P1Talents, bulwark)
	lastStand := war.GetSpell(core.ActionID{SpellID: 12975})
	wall := war.GetSpell(core.ActionID{SpellID: 871})
	if lastStand == nil || wall == nil {
		t.Fatal("Last Stand or Shield Wall is missing")
	}
	wallBase := wall.CD.Duration
	warrior.ItemSetWarriorTankSyntheticPhase1.Bonuses[5](sim.Raid.Parties[0].Players[0])
	if got := lastStand.CD.Duration; got != 2*time.Minute {
		t.Errorf("Last Stand's cooldown is %v with 5 pieces, want 2m0s", got)
	}
	if wall.CD.Duration != wallBase {
		t.Errorf("Shield Wall's cooldown moved to %v with 5 pieces, want %v", wall.CD.Duration, wallBase)
	}
}

// TestForeverBattleplateOfGloryRegistered: the real Tier 1 Protection pieces (set 2103) carry the set,
// so two of them give the 2 piece's Defense 7 (until 2026-12-10 only the synthetic set had it).
func TestForeverBattleplateOfGloryRegistered(t *testing.T) {
	defense := func(pieces ...int32) float64 {
		items := make([]*proto.ItemSpec, 17)
		for i := range items {
			items[i] = &proto.ItemSpec{}
		}
		slots := []proto.ItemSlot{proto.ItemSlot_ItemSlotHands, proto.ItemSlot_ItemSlotFeet}
		for i, id := range pieces {
			items[slots[i]] = &proto.ItemSpec{Id: id}
		}
		player := &proto.Player{
			Race: proto.Race_RaceOrc, Class: proto.Class_ClassWarrior, Level: 60,
			Equipment: &proto.EquipmentSpec{Items: items}, TalentsString: P1Talents,
			Rotation: &proto.APLRotation{}, Spec: defensiveOptions,
		}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{core.NewDefaultTarget()}},
			SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
		}, simsignals.CreateSignals())
		char := sim.Raid.Parties[0].Players[0].GetCharacter()
		if len(pieces) == 2 && !slices.Contains(char.GetActiveSetBonusNames(), "Battleplate of Glory (2pc)") {
			t.Fatalf("Handguards and Sabatons of Glory don't carry Battleplate of Glory: %v", char.GetActiveSetBonusNames())
		}
		return char.GetStat(stats.Defense)
	}
	// Handguards (280905) and Sabatons (280906) have 10 Defense each (9 until the Dec 14 hotfix raised
	// them to item level 70, push 114977).
	one, two := defense(280905), defense(280905, 280906)
	if got := two - one; got != 10+7 {
		t.Errorf("the second piece adds %v Defense, want 17 (10 on the item, 7 from the 2 piece)", got)
	}
}
