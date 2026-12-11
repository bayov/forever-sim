package database

import "testing"

// A Wowhead Forever listing row brings its set ID along. The crafted Tier 1 pieces need it,
// because the client tables hide them: Spiritcaller Leggings (273932) counts toward The
// Spiritcaller's Rage (2110) only through Wowhead and our client's hotfix cache.
func TestForeverWowheadItemSetID(t *testing.T) {
	db := ParseForeverWowheadDB(`{"items": [
		{"id": 273932, "name": "Spiritcaller Leggings", "quality": 4, "level": 60, "reqlevel": 60,
		 "slot": 7, "classs": 4, "subclass": 3, "reqclass": 64,
		 "eq": {"armor": 338, "str": 18, "itemset": 2110, "slotbak": 7}},
		{"id": 1, "name": "No Set", "quality": 2, "level": 10, "slot": 7, "classs": 4, "subclass": 3,
		 "eq": {"armor": 10, "slotbak": 7}}
	]}`)
	want := map[int32]int32{273932: 2110, 1: 0}
	for _, wi := range db.Items {
		item, _ := wi.ToProto()
		if item == nil {
			t.Fatalf("%d %s: no item", wi.ID, wi.Name)
		}
		if item.SetId != want[wi.ID] {
			t.Errorf("%d %s: set %d, want %d", wi.ID, wi.Name, item.SetId, want[wi.ID])
		}
	}
}
