package main

import (
	"os"
	"slices"
	"strings"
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

func TestPlaceRaidLoot(t *testing.T) {
	stale := "Forever raid loot, boss not known yet (item ID among Hyjal, Barrow and Onyxia loot) (no source in our data yet) · revealed by 2026-12-10, stats from foreverchanges.pro"
	cases := []struct {
		name     string
		row      poolRow
		loot     raidLootRow
		sources  []poolSource
		note     string
		disagree bool
	}{
		{name: "no source, boss not known",
			row:     poolRow{ID: 1, Note: stale, Why: "hand check: " + stale, Sources: []poolSource{}},
			loot:    raidLootRow{ID: 1, Raid: "Barrow Deeps", Boss: "Chillhowl"},
			sources: []poolSource{{"raid", "Barrow Deeps, Chillhowl"}},
			note:    "Barrow Deeps, Chillhowl (wowtbc.gg) · revealed by 2026-12-10, stats from foreverchanges.pro"},
		{name: "AtlasLoot's raid with no boss",
			row:     poolRow{ID: 2, Sources: []poolSource{{"raid", "Hyjal Summit"}}},
			loot:    raidLootRow{ID: 2, Raid: "Hyjal Summit", Boss: "Bandalar"},
			sources: []poolSource{{"raid", "Hyjal Summit, Bandalar"}}},
		{name: "raid with no boss, from the item DB",
			row:     poolRow{ID: 3, Note: "Hyjal Summit raid drop, boss not known yet (item DB source)", Sources: []poolSource{{"raid", "Hyjal Summit"}}},
			loot:    raidLootRow{ID: 3, Raid: "Hyjal Summit", Boss: "Elder Minderel"},
			sources: []poolSource{{"raid", "Hyjal Summit, Elder Minderel"}},
			note:    "Hyjal Summit, Elder Minderel (wowtbc.gg)"},
		{name: "same boss already, other facts kept",
			row:     poolRow{ID: 4, Note: "Hyjal Summit, Bandalar (AllTheThings)", Sources: []poolSource{{"world boss", "Azuregos"}, {"raid", "Hyjal Summit, Bandalar"}}},
			loot:    raidLootRow{ID: 4, Raid: "Hyjal Summit", Boss: "Bandalar"},
			sources: []poolSource{{"world boss", "Azuregos"}, {"raid", "Hyjal Summit, Bandalar"}},
			note:    "Hyjal Summit, Bandalar (AllTheThings)"},
		{name: "another boss of the raid",
			row:      poolRow{ID: 5, Note: stale, Sources: []poolSource{{"raid", "Barrow Deeps, Well of Sorrow"}}},
			loot:     raidLootRow{ID: 5, Raid: "Barrow Deeps", Boss: "Khalith the Dreadspinner"},
			sources:  []poolSource{{"raid", "Barrow Deeps, Well of Sorrow"}},
			note:     stale,
			disagree: true},
		{name: "only another raid",
			row:      poolRow{ID: 6, Sources: []poolSource{{"raid", "Molten Core, Magmadar"}}},
			loot:     raidLootRow{ID: 6, Raid: "Hyjal Summit", Boss: "Bandalar"},
			sources:  []poolSource{{"raid", "Molten Core, Magmadar"}},
			disagree: true},
	}
	for _, c := range cases {
		row := c.row
		line := placeRaidLoot(&row, c.loot)
		if (line != "") != c.disagree {
			t.Errorf("%s: disagreement %q, want %v", c.name, line, c.disagree)
		}
		if !slices.Equal(row.Sources, c.sources) {
			t.Errorf("%s: sources %v, want %v", c.name, row.Sources, c.sources)
		}
		if c.row.Why != "" && row.Why != "hand check: "+c.note {
			t.Errorf("%s: why %q, want the note", c.name, row.Why)
		}
		if row.Note != c.note {
			t.Errorf("%s: note %q, want %q", c.name, row.Note, c.note)
		}
	}
}

// The hand check writes each raid boss by the game's name, never by the name another site uses.
func TestHandCheckBossNames(t *testing.T) {
	data, err := os.ReadFile("phase0_content.json")
	if err != nil {
		t.Fatal(err)
	}
	for other, game := range otherBossNames {
		if strings.Contains(string(data), other) {
			t.Errorf("phase0_content.json says %q: write the game's name, %q", other, game)
		}
	}
}
