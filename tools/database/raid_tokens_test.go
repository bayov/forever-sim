package database

import (
	"maps"
	"slices"
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
)

// The set pieces we get for raid tokens come from the raid loot alone, so a raid of a
// later phase (here an Ahn'Qiraj with a token family we never named) needs no edit.
func TestRaidTokenPieces(t *testing.T) {
	const hyjal, ony, aq = 16597, 2159, 3428
	warden := []string{"Binds when picked up", "\tJunk", "Classes: Hunter, Mage, Druid", "Requires Level 60"}
	loot := ForeverChangesLoot{Items: []ForeverChangesDrop{
		{Dungeon: "hyjal-summit", Raid: true, Zone: hyjal, Boss: "The Wild King", ID: 9001, Name: "Corrupted Chestguard of the Warden", Tooltip: warden},
		{Dungeon: "hyjal-summit", Raid: true, Zone: hyjal, Boss: "Tracker Stillwind", ID: 9002, Name: "Corrupted Boots of the Warden", Tooltip: warden},
		{Dungeon: "onyxias-lair", Raid: true, Zone: ony, Boss: "Onyxia", ID: 9003, Name: "Corrupted Helm of the Warden", Tooltip: warden},
		{Dungeon: "temple-of-ahnqiraj", Raid: true, Zone: aq, Boss: "The Prophet Skeram", ID: 9101, Name: "Qiraji Bindings of Command",
			Tooltip: []string{"Binds when picked up", "Classes: Warrior, Shaman, Warlock"}},
		// A dungeon's drop isn't a raid token, and neither is gear or an item for every class.
		{Dungeon: "scholomance", Zone: 2057, Boss: "Ras Frostwhisper", ID: 9201, Name: "Frosted Helm of the Warden", Tooltip: warden},
		{Dungeon: "hyjal-summit", Raid: true, Zone: hyjal, Boss: "The Wild King", ID: 104, Name: "Ember Boots", Tooltip: warden},
		{Dungeon: "hyjal-summit", Raid: true, Zone: hyjal, Boss: "The Wild King", ID: 9301, Name: "Shard of Everyone's Helm",
			Tooltip: []string{"Classes: Warrior, Paladin, Hunter, Rogue, Priest, Shaman, Mage, Warlock, Druid"}},
	}}
	// The gloves token drops in no raid we know of yet. Its family has a dropped token.
	revealed := map[int32]RevealedItem{
		9001: {Name: "Corrupted Chestguard of the Warden", ClassMask: 1156, Quality: proto.ItemQuality_ItemQualityEpic},
		9004: {Name: "Corrupted Gloves of the Warden", ClassMask: 1156, Quality: proto.ItemQuality_ItemQualityEpic},
		9005: {Name: "Tarnished Gloves of the Watcher", ClassMask: 1156, Quality: proto.ItemQuality_ItemQualityEpic},
	}
	mage := []proto.Class{proto.Class_ClassMage}
	epic := proto.ItemQuality_ItemQualityEpic
	quest := func(id int32) []*proto.UIItemSource {
		return []*proto.UIItemSource{{Source: &proto.UIItemSource_Quest{Quest: &proto.QuestSource{Id: id}}}}
	}
	piece := func(id, set int32, name string, slot proto.ItemType, classes []proto.Class, sources []*proto.UIItemSource) *proto.UIItem {
		return &proto.UIItem{Id: id, Name: name, Type: slot, SetId: set, Quality: epic, ClassAllowlist: classes, Sources: sources}
	}
	items := map[int32]*proto.UIItem{
		// A Mage set: chest and boots from Hyjal's tokens, the helm from Onyxia's and the
		// gloves from a token no raid lists. The Tailoring gloves of the same set don't count.
		101: piece(101, 900, "Ember Robes", proto.ItemType_ItemTypeChest, mage, nil),
		102: piece(102, 900, "Ember Hood", proto.ItemType_ItemTypeHead, mage, nil),
		103: piece(103, 900, "Ember Gloves", proto.ItemType_ItemTypeHands, mage, nil),
		104: piece(104, 900, "Ember Boots", proto.ItemType_ItemTypeFeet, mage, nil),
		105: piece(105, 900, "Ember Gloves", proto.ItemType_ItemTypeHands, mage,
			[]*proto.UIItemSource{{Source: &proto.UIItemSource_Crafted{Crafted: &proto.CraftedSource{SpellId: 1}}}}),
		// A PvP piece fits the chest token but comes from honor.
		201: piece(201, 901, "Premier Warlord's Silk Robe", proto.ItemType_ItemTypeChest, mage, nil),
		// A Classic turn-in gives this one piece, so it isn't the token's.
		301: piece(301, 902, "Conqueror's Robe", proto.ItemType_ItemTypeChest, mage, quest(8000)),
		// A quest that gives pieces of two sets is a token's turn-in, and the pieces keep it.
		401: piece(401, 903, "Hunter Hauberk", proto.ItemType_ItemTypeChest, []proto.Class{proto.Class_ClassHunter}, quest(98000)),
		501: piece(501, 904, "Druid Vest", proto.ItemType_ItemTypeChest, []proto.Class{proto.Class_ClassDruid}, quest(98000)),
		// A rare set isn't the epic token's.
		601: {Id: 601, Name: "Blue Robes", Type: proto.ItemType_ItemTypeChest, SetId: 905, Quality: proto.ItemQuality_ItemQualityRare, ClassAllowlist: mage},
		// The next phase's raid and its own token family.
		701: piece(701, 906, "Bracers of Command", proto.ItemType_ItemTypeWrist, []proto.Class{proto.Class_ClassWarrior}, nil),
		// A Rogue piece fits no Warden token.
		801: piece(801, 907, "Rogue Tunic", proto.ItemType_ItemTypeChest, []proto.Class{proto.Class_ClassRogue}, nil),
	}

	tokens := RaidTokens(loot, items, revealed)
	if got, want := len(tokens), 5; got != want {
		t.Errorf("%d tokens, want %d (four dropped, the gloves sibling): %v", got, want, slices.Sorted(maps.Keys(tokens)))
	}
	got := RaidTokenPieces(loot, items, tokens)
	want := map[int32]int32{101: 9001, 102: 9003, 103: 9004, 104: 9002, 401: 9001, 501: 9001, 701: 9101}
	if !maps.Equal(got, want) {
		t.Fatalf("pieces %v, want %v", got, want)
	}

	AttachRaidTokenSources(items, loot, revealed)
	drop := func(id int32, i int) *proto.DropSource {
		if len(items[id].Sources) <= i {
			t.Fatalf("%d has %d sources: %v", id, len(items[id].Sources), items[id].Sources)
		}
		return items[id].Sources[i].GetDrop()
	}
	if d := drop(102, 0); d.ZoneId != ony || d.OtherName != "Onyxia" || d.TokenId != 9003 || d.TokenName != "Corrupted Helm of the Warden" {
		t.Errorf("Ember Hood's source is %v, want Onyxia's helm token", d)
	}
	if d := drop(103, 0); d.ZoneId != 0 || d.OtherName != "" || d.TokenId != 9004 || d.TokenName != "Corrupted Gloves of the Warden" {
		t.Errorf("Ember Gloves' source is %v, want the gloves token with no boss", d)
	}
	if d := drop(701, 0); d.ZoneId != aq || d.TokenId != 9101 {
		t.Errorf("Bracers of Command's source is %v, want Ahn'Qiraj's token", d)
	}
	if items[401].Sources[0].GetQuest() == nil || drop(401, 1).TokenId != 9001 {
		t.Errorf("Hunter Hauberk's sources are %v, want its quest, then the chest token", items[401].Sources)
	}
	for _, id := range []int32{105, 201, 301, 601, 801} {
		for _, s := range items[id].Sources {
			if s.GetDrop().GetTokenId() != 0 {
				t.Errorf("%d %s got a token source", id, items[id].Name)
			}
		}
	}
}
