package main

import (
	"os"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/wowsims/classic/sim/core/proto"
)

// Phase 1's 72 crafted Tier 1 pieces are Unique-Equipped: Artisan's Tier (ItemLimitCategory 708).
// The database carries the category on every one, and a set wears at most -artisan-tier-cap of
// them (2 with Rousing Seed Pod) across all slots: the search's swaps and set starts, the
// ranking's placements and the starting set all go through overUniqueLimit.
func TestArtisanTierCap(t *testing.T) {
	data, err := os.ReadFile("../../assets/database/db.json")
	if err != nil {
		t.Fatal(err)
	}
	db := &proto.UIDatabase{}
	if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(data, db); err != nil {
		t.Fatal(err)
	}
	saved := itemsByID
	itemsByID = map[int32]*proto.UIItem{}
	t.Cleanup(func() { itemsByID = saved })
	for _, item := range db.Items {
		itemsByID[item.Id] = item
	}
	var crafted []int32
	for id := int32(273884); id <= 273951; id++ {
		crafted = append(crafted, id)
	}
	crafted = append(crafted, 276538, 276539, 276540, 276541)
	for _, id := range crafted {
		item := itemsByID[id]
		if item == nil {
			t.Errorf("db.json lacks crafted tier item %d", id)
		} else if item.UniqueCategory != artisansTierCategory {
			t.Errorf("%s (%d) has unique category %d, want %d", item.Name, id, item.UniqueCategory, artisansTierCategory)
		}
	}

	savedCap := *artisanTierCap
	t.Cleanup(func() { *artisanTierCap = savedCap })
	*artisanTierCap = 2
	legs, hands, feet := int(proto.ItemSlot_ItemSlotLegs), int(proto.ItemSlot_ItemSlotHands), int(proto.ItemSlot_ItemSlotFeet)
	gear := make([]*proto.ItemSpec, len(gearSlotNames))
	gear[legs] = &proto.ItemSpec{Id: 273884}  // Grovekeeper Trousers
	gear[hands] = &proto.ItemSpec{Id: 273885} // Grovekeeper Grips
	if c := overUniqueLimit(gear); c != 0 {
		t.Errorf("two Artisan's Tier pieces break category %d at a cap of 2", c)
	}
	gear[feet] = &proto.ItemSpec{Id: 273887} // Grovekeeper Stompers
	if c := overUniqueLimit(gear); c != artisansTierCategory {
		t.Errorf("three Artisan's Tier pieces at a cap of 2: over category %d, want %d", c, artisansTierCategory)
	}
	// A plain item in the third slot keeps the cap.
	gear[feet] = &proto.ItemSpec{Id: 9900001}
	if c := overUniqueLimit(gear); c != 0 {
		t.Errorf("an item with no category breaks category %d", c)
	}

	*artisanTierCap = 1
	if c := overUniqueLimit(gear); c != artisansTierCategory {
		t.Errorf("two Artisan's Tier pieces at a cap of 1: over category %d, want %d", c, artisansTierCategory)
	}
	// The starting set keeps the earlier slot's piece and loses the later one.
	if emptied := keepUniqueLimits(gear); len(emptied) != 1 || emptied[0] != legs || gear[legs] != nil || gear[hands] == nil {
		t.Errorf("trimming at a cap of 1 emptied %v, want the legs (slot %d)", emptied, legs)
	}

	// Every other category allows one, across all slots.
	if uniqueLimit(722) != 1 || uniqueLimit(artisansTierCategory) != 1 {
		t.Errorf("limits %d and %d, want 1 and the cap", uniqueLimit(722), uniqueLimit(artisansTierCategory))
	}
}
