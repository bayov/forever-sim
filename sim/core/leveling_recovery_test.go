package core

import (
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
)

// TestLevelingRecoveryOnLead: the Recovery option enchants the lead's main hand only, so a duo's
// priest doesn't get it on its mace.
func TestLevelingRecoveryOnLead(t *testing.T) {
	weapon := func() *proto.EquipmentSpec {
		items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotMainHand+1)
		for i := range items {
			items[i] = &proto.ItemSpec{}
		}
		items[proto.ItemSlot_ItemSlotMainHand].Id = 1
		return &proto.EquipmentSpec{Items: items}
	}
	raid := &proto.Raid{
		Parties: []*proto.Party{{Players: []*proto.Player{
			{Class: proto.Class_ClassPriest, Level: 30, Equipment: weapon()},
			{Class: proto.Class_ClassWarrior, Level: 30, Equipment: weapon()},
		}}},
		Tanks: []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 1}},
	}
	encounter := &proto.Encounter{Leveling: &proto.LevelingOptions{RecoveryFromLevel: 20}}
	out := prepareLevelingRaid(raid, encounter)
	enchant := func(i int) int32 {
		return out.Parties[0].Players[i].Equipment.Items[proto.ItemSlot_ItemSlotMainHand].Enchant
	}
	if enchant(0) != 0 || enchant(1) != recoveryEnchant {
		t.Errorf("enchants %d (priest) and %d (warrior, the tank), want 0 and %d", enchant(0), enchant(1), recoveryEnchant)
	}
	raid.Tanks = nil
	out = prepareLevelingRaid(raid, encounter)
	if enchant(0) != recoveryEnchant || enchant(1) != 0 {
		t.Errorf("without tanks, enchants %d and %d, want the first player's only", enchant(0), enchant(1))
	}
}
