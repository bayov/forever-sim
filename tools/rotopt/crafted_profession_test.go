package main

import (
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
)

// The craft gate holds only an item crafting is the only source of (2026-12-06).
func TestCraftedProfession(t *testing.T) {
	crafted := &proto.UIItemSource{Source: &proto.UIItemSource_Crafted{Crafted: &proto.CraftedSource{Profession: proto.Profession_Enchanting, SpellId: 1249154}}}
	drop := &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{NpcId: 227853, ZoneId: 33}}}
	cases := []struct {
		name    string
		sources []*proto.UIItemSource
		want    proto.Profession
	}{
		{"craft only", []*proto.UIItemSource{crafted}, proto.Profession_Enchanting},
		{"craft and drop", []*proto.UIItemSource{crafted, drop}, proto.Profession_ProfessionUnknown},
		{"drop then craft", []*proto.UIItemSource{drop, crafted}, proto.Profession_ProfessionUnknown},
		{"no sources", nil, proto.Profession_ProfessionUnknown},
	}
	for _, c := range cases {
		if got := craftedProfession(&proto.UIItem{Sources: c.sources}); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
