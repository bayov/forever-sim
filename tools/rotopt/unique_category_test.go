package main

import (
	"os"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/wowsims/classic/sim/core/proto"
)

// Blizzard's Dec 1 hotfix (push 114407): Don Julio's Band and Don Rodrigo's Band share a
// unique-equip category, so the ring pair never holds both. The database carries the category
// (tools/database/gen_db, uniqueCategoryOverrides) and every ring and trinket pair check in
// the search, the BiS list and the trade-off table goes through sameUnique.
func TestDonBandsShareUniqueCategory(t *testing.T) {
	const julio, rodrigo = 19325, 21563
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
	a, b := itemsByID[julio], itemsByID[rodrigo]
	if a == nil || b == nil {
		t.Fatalf("db.json lacks a band: Don Julio's %v, Don Rodrigo's %v", a != nil, b != nil)
	}
	if a.UniqueCategory == 0 || a.UniqueCategory != b.UniqueCategory {
		t.Fatalf("unique categories %d and %d, want one shared nonzero category", a.UniqueCategory, b.UniqueCategory)
	}
	if !sameUnique(julio, rodrigo) || !sameUnique(rodrigo, julio) {
		t.Errorf("the ring pair may hold both bands")
	}
	if !sameUnique(julio, julio) {
		t.Errorf("the ring pair may hold two Don Julio's Bands")
	}

	// A ring of no category still goes next to either band.
	other := &proto.UIItem{Id: 9900001, Name: "Plain Ring"}
	itemsByID[other.Id] = other
	if sameUnique(julio, other.Id) || sameUnique(other.Id, rodrigo) {
		t.Errorf("a ring with no category clashes with a band")
	}

	// The pool's options: with Don Julio's Band in one ring slot, the search's pair check
	// turns Don Rodrigo's Band away from the other.
	f1, f2 := int(proto.ItemSlot_ItemSlotFinger1), int(proto.ItemSlot_ItemSlotFinger2)
	best := make([]*proto.ItemSpec, len(gearSlotNames))
	best[f1] = &proto.ItemSpec{Id: julio}
	if p := pairedSlot(f2); p != f1 || !sameUnique(best[p].Id, rodrigo) {
		t.Errorf("finger 2 would take Don Rodrigo's Band next to Don Julio's")
	}
}
