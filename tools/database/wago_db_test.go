package database

import (
	"os"
	"slices"
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
	"google.golang.org/protobuf/encoding/protojson"
)

// The Forever client's ItemSparse class mask goes over Classic's, a row only the ItemSet
// table lists keeps Classic's, and a mask with every class limits nothing.
func TestForeverClientClassMask(t *testing.T) {
	wago := map[int32]WagoDbItem{
		1: {ClassMask: 16},
		2: {ClassMask: 4},
	}
	OverlayForeverClientItems(wago, "ID,Name,ItemLevel,Flags_1,RequiredPVPRank,ItemSet,DamageType,AllowableClass\n"+
		"289296,Benediction,40,0,0,0,0,16\n"+
		"1,Open,40,0,0,0,0,-1\n"+
		"2,,,,,0,,\n"+
		"3,Everyone,40,0,0,0,0,1535\n")

	if got := wago[289296].ClassAllowlist(); !slices.Equal(got, []proto.Class{proto.Class_ClassPriest}) {
		t.Errorf("Benediction's limit is %v, want priests", got)
	}
	if got := wago[1].ClassAllowlist(); got != nil {
		t.Errorf("an item the Forever client lets every class wear has limit %v", got)
	}
	if got := wago[2].ClassAllowlist(); !slices.Equal(got, []proto.Class{proto.Class_ClassHunter}) {
		t.Errorf("an ItemSet only row lost Classic's limit: %v", got)
	}
	if got := wago[3].ClassAllowlist(); got != nil {
		t.Errorf("a mask with every class has limit %v", got)
	}
}

// An item is unique when its ItemSparse row has MaxCount 1 ("Unique") or the
// "Unique-Equipped" flag, and the Forever client's row goes over Classic's both ways.
func TestForeverClientUnique(t *testing.T) {
	wago := map[int32]WagoDbItem{
		1: {Unique: true, HasUnique: true},
		2: {Unique: true, HasUnique: true},
	}
	OverlayForeverClientItems(wago, "ID,Name,ItemLevel,Flags_1,RequiredPVPRank,ItemSet,DamageType,AllowableClass,LimitCategory,MaxCount,Flags_0\n"+
		"1,Dropped,40,0,0,0,0,-1,0,0,0\n"+
		"2,,,,,0,,,,,\n"+
		"12590,Felstriker,40,0,0,0,0,-1,0,0,524288\n"+
		"3,Carried once,40,0,0,0,0,-1,0,1,0\n"+
		"4,Signed flags,40,0,0,0,0,-1,0,0,-2146959360\n")

	for id, want := range map[int32]bool{1: false, 2: true, 12590: true, 3: true, 4: true} {
		if got := wago[id]; !got.HasUnique || got.Unique != want {
			t.Errorf("item %d: unique %v (known %v), want %v", id, got.Unique, got.HasUnique, want)
		}
	}
}

// The built database takes each item's unique flag from the client.
func TestDatabaseUniqueFromClient(t *testing.T) {
	read := func(path string) string {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	wago := ParseWagoDB(read("../../assets/db_inputs/wago_db2_items.csv"))
	OverlayForeverClientItems(wago, read("../../assets/db_inputs/forever_client_items.csv"))
	db := &proto.UIDatabase{}
	if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal([]byte(read("../../assets/database/db.json")), db); err != nil {
		t.Fatal(err)
	}
	wrong := 0
	for _, item := range db.Items {
		if w, ok := wago[item.Id]; ok && w.HasUnique && w.Unique != item.Unique {
			wrong++
			if wrong <= 5 {
				t.Errorf("%d %s: unique %v, the client says %v", item.Id, item.Name, item.Unique, w.Unique)
			}
		}
	}
	if wrong > 0 {
		t.Errorf("%d items differ from the client", wrong)
	}
}
