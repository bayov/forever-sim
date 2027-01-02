package main

import (
	"os"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/wowsims/classic/sim/core/proto"
)

// The rank gear of db.json: every Forever piece but the few cloaks and trinkets both factions'
// sergeants can have belongs to one faction, and the names we know fall where they should.
func TestRankGearFactions(t *testing.T) {
	data, err := os.ReadFile("../../assets/database/db.json")
	if err != nil {
		t.Fatal(err)
	}
	db := &proto.UIDatabase{}
	if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(data, db); err != nil {
		t.Fatal(err)
	}
	factions := rankGearFactions(db.Items)
	byID := map[int32]*proto.UIItem{}
	counts := map[proto.Faction]int{}
	for _, item := range db.Items {
		byID[item.Id] = item
		if foreverRankGear(item) {
			counts[factions[item.Id]]++
			if rankGearName.FindStringSubmatch(item.Name)[2] != "Sergeant" && factions[item.Id] == proto.Faction_Unknown {
				t.Errorf("%s (%d): no faction", item.Name, item.Id)
			}
		}
	}
	// The two factions have the same number of Premier pieces.
	if h, a := counts[proto.Faction_Horde], counts[proto.Faction_Alliance]; h < 260 || a < 260 {
		t.Errorf("%d Horde and %d Alliance pieces, want about 265 each", h, a)
	}
	for id, want := range map[int32]proto.Faction{
		272604: proto.Faction_Horde,    // Premier High Warlord's Greatsword
		272843: proto.Faction_Alliance, // Premier Grand Marshal's Dirk
		272458: proto.Faction_Horde,    // Premier Magus Pants
		272725: proto.Faction_Alliance, // Premier Silk Crown
	} {
		if !foreverRankGear(byID[id]) || factions[id] != want {
			t.Errorf("%s (%d): rank gear %v of %v, want %v", byID[id].GetName(), id, foreverRankGear(byID[id]), factions[id], want)
		}
	}
	for _, id := range []int32{250598, 260180, 18877} { // Champion's Legplates, Scout's Dagger, High Warlord's Greatsword
		if foreverRankGear(byID[id]) {
			t.Errorf("%s (%d) is not Forever's rank gear", byID[id].GetName(), id)
		}
	}
}
