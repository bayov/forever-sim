package main

import (
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
)

func TestItemPhase(t *testing.T) {
	n := poolNames{zones: map[int32]string{}, npcs: map[int32]string{}, factions: map[int32]string{}, npcZones: map[int32]int32{}}
	drop := func(zone int32) *proto.UIItemSource {
		return &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{ZoneId: zone}}}
	}
	dungeon := int32(1583) // Blackrock Spire
	two := 2
	cases := []struct {
		name     string
		item     *proto.UIItem
		content  contentEntry
		listed   bool
		unsrc    bool
		phase    int
		excluded bool
	}{
		{name: "dungeon drop", item: &proto.UIItem{Id: 1, Ilvl: 63, Phase: 1, Sources: []*proto.UIItemSource{drop(dungeon)}}, phase: phaseNow},
		{name: "Onyxia drop", item: &proto.UIItem{Id: 2, Ilvl: 74, Phase: 1, Sources: []*proto.UIItemSource{drop(2159)}}, phase: phaseFirstRaids},
		{name: "Molten Core drop", item: &proto.UIItem{Id: 3, Ilvl: 66, Phase: 1, Sources: []*proto.UIItemSource{drop(2717)}}, phase: phaseMoltenCore},
		{name: "raid and dungeon drop", item: &proto.UIItem{Id: 4, Ilvl: 63, Phase: 1, Sources: []*proto.UIItemSource{drop(2717), drop(dungeon)}}, phase: phaseNow},
		{name: "Onyxia head reward", item: &proto.UIItem{Id: 18404, Ilvl: 74, Phase: 1}, phase: phaseFirstRaids},
		{name: "Classic phase 5", item: &proto.UIItem{Id: 5, Ilvl: 60, Phase: 5, Sources: []*proto.UIItemSource{drop(dungeon)}}, phase: phaseLater},
		{name: "unsourced Forever 66+", item: &proto.UIItem{Id: 6, Ilvl: 70, Phase: 1}, unsrc: true, phase: phaseFirstRaids},
		{name: "unsourced Forever below 66", item: &proto.UIItem{Id: 7, Ilvl: 60, Phase: 1}, unsrc: true, phase: phaseNow},
		{name: "hand include", item: &proto.UIItem{Id: 8, Ilvl: 60, Phase: 5}, content: contentEntry{Include: true}, listed: true, phase: phaseNow},
		{name: "hand phase", item: &proto.UIItem{Id: 9, Ilvl: 60, Phase: 1}, content: contentEntry{Phase: &two}, listed: true, phase: phaseMoltenCore},
		{name: "hand out", item: &proto.UIItem{Id: 10, Ilvl: 60, Phase: 1}, content: contentEntry{Avail: "out", Note: "not in Forever"}, listed: true, excluded: true},
	}
	for _, c := range cases {
		phase, _, _, excluded := n.itemPhase(c.item, c.content, c.listed, c.unsrc)
		if (excluded != "") != c.excluded || !c.excluded && phase != c.phase {
			t.Errorf("%s: phase %d excluded %q, want phase %d excluded %v", c.name, phase, excluded, c.phase, c.excluded)
		}
	}
}

func TestPoolAvail(t *testing.T) {
	cases := []struct {
		entry contentEntry
		why   string
		want  string
	}{
		{contentEntry{}, "", ""},
		{contentEntry{Avail: "doubtful"}, "", "doubtful"},
		{contentEntry{}, arathiBasinWhy, "doubtful"},
		// A skipped item stays in the pool (ranked, never picked), even when it is also doubtful.
		{contentEntry{Avail: "skipped"}, arathiBasinWhy, "skipped"},
	}
	for _, c := range cases {
		if got := poolAvail(c.entry, c.why); got != c.want {
			t.Errorf("poolAvail(%+v, %q) = %q, want %q", c.entry, c.why, got, c.want)
		}
	}
	n := poolNames{zones: map[int32]string{}, npcs: map[int32]string{}, factions: map[int32]string{}, npcZones: map[int32]int32{}}
	item := &proto.UIItem{Id: 13285, Ilvl: 63, Phase: 1}
	if _, _, _, excluded := n.itemPhase(item, contentEntry{Avail: "skipped"}, true, false); excluded != "" {
		t.Errorf("a skipped item is excluded (%q), want it in the pool", excluded)
	}
}

func TestPoolOpen(t *testing.T) {
	saved := searchPool
	defer func() { searchPool = saved }()
	searchPool = map[int32]int{1: 0, 2: 1}
	if !poolOpen(1, 0) || poolOpen(2, 0) || !poolOpen(2, 1) || poolOpen(3, 3) {
		t.Error("poolOpen: wrong phase gating")
	}
}
