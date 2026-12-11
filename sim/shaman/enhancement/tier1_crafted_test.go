package enhancement

import (
	"slices"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/shaman"
)

// TestSpiritcallersRageCraftedPieces checks that the crafted Leatherworking pieces count toward
// The Spiritcaller's Rage (2110) with the raid pieces. Wowhead's Forever tooltip of Spiritcaller
// Leggings (273932) shows the set, and so does our client's hotfix cache, but the client tables
// hide the item and the ItemSet table lists only the raid pieces, so the item database had no
// set ID for it before 2026-12-11.
func TestSpiritcallersRageCraftedPieces(t *testing.T) {
	equip := func(legs, hands int32) *proto.Player {
		player := newOrcShaman(60, "", &proto.EnhancementShaman_Options{})
		items := make([]*proto.ItemSpec, 17)
		for i := range items {
			items[i] = &proto.ItemSpec{}
		}
		items[proto.ItemSlot_ItemSlotLegs] = &proto.ItemSpec{Id: legs}
		items[proto.ItemSlot_ItemSlotHands] = &proto.ItemSpec{Id: hands}
		player.Equipment = &proto.EquipmentSpec{Items: items}
		return player
	}

	for _, tc := range []struct {
		name        string
		legs, hands int32
		want        bool
	}{
		{"crafted legs and raid grips", 273932, 280952, true},
		{"crafted legs and crafted grips", 273932, 273933, true},
		{"crafted legs alone", 273932, 0, false},
	} {
		_, enh := newShamanSim(equip(tc.legs, tc.hands), &proto.Debuffs{}, 2)
		got := slices.ContainsFunc(enh.GetActiveSetBonuses(), func(b core.ActiveSetBonus) bool {
			return b.Set == shaman.ItemSetSpiritcallersRage && b.NumPieces == 2
		})
		if got != tc.want {
			t.Errorf("%s: 2 piece %v, want %v", tc.name, got, tc.want)
		}
	}
}
