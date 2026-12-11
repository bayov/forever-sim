package database

import (
	"encoding/json"
	"fmt"
	"log"
	"slices"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// The dungeon and raid loot tables of https://foreverchanges.pro, scraped by
// tools/database/foreverchanges/scrape.py.
//
// wowhead's Forever database has the stats of the items Forever added to the low level
// dungeons, but no drop data for most of them. Without a source the gear search treats
// an item as unconfirmed and we leave it out of the shipped sets, which is how First
// Mate Band (Mr. Smite) and every Ruins of Lordaeron drop stayed out of the level 20
// presets. ForeverChanges lists each boss with its loot, so the items get their drop
// source from here.
type ForeverChangesLoot struct {
	Items []ForeverChangesDrop `json:"items"`
}

type ForeverChangesDrop struct {
	// The dungeon's or raid's page slug, e.g. "ruins-of-lordaeron" or "hyjal-summit".
	Dungeon string `json:"dungeon"`
	// Whether the page is one of the site's raids.
	Raid bool `json:"raid"`
	// The instance's zone, and its name in the client. scrape.py finds it in the
	// client's AreaTable by the page's name, so a new dungeon or raid comes in with
	// its zone. The Classic dungeons keep their Classic zones (Dire Maul 2557, Blackrock
	// Spire 1583), which is what the Classic drop data uses.
	Zone     int32  `json:"zone"`
	ZoneName string `json:"zoneName"`
	// The boss name, "Trash mobs" for trash drops.
	Boss string `json:"boss"`
	// boss, trash, rare or object.
	Kind     string `json:"kind"`
	ID       int32  `json:"id"`
	Name     string `json:"name"`
	ReqLevel int32  `json:"reqlevel"`
	// new, changed or same, compared with Classic.
	Status  string   `json:"status"`
	Tooltip []string `json:"tooltip"`
}

func ParseForeverChangesLoot(contents string) ForeverChangesLoot {
	var loot ForeverChangesLoot
	if err := json.Unmarshal([]byte(contents), &loot); err != nil {
		log.Fatalf("failed to parse foreverchanges loot: %s", err)
	}
	fmt.Printf("\n--\nForeverChanges dungeon drops loaded: %d\n--\n", len(loot.Items))
	return loot
}

// ForeverZones are zones the Classic inputs do not carry, for the Forever rares whose
// drops we enter by hand. The Forever dungeons and raids come from the ForeverChanges
// rows (ForeverChangesLoot.Zones).
var ForeverZones = []*proto.UIZone{
	{Id: 17, Name: "The Barrens", Expansion: proto.Expansion_ExpansionVanilla},
	{Id: 11, Name: "Wetlands", Expansion: proto.Expansion_ExpansionVanilla},
}

// Source is the drop source for the item. We have no NPC IDs for the Forever bosses,
// so the boss goes in by name next to the dungeon.
func (d ForeverChangesDrop) Source() *proto.UIItemSource {
	if d.Zone == 0 {
		log.Fatalf("foreverchanges: no zone for dungeon %q, rerun tools/database/foreverchanges/scrape.py", d.Dungeon)
	}
	return &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{ZoneId: d.Zone, OtherName: d.Boss}}}
}

// Zones are the zones of the dungeons and raids in the rows, once each, named as the
// client names them.
func (loot ForeverChangesLoot) Zones() []*proto.UIZone {
	var zones []*proto.UIZone
	seen := map[int32]bool{}
	for _, d := range loot.Items {
		if !seen[d.Zone] {
			seen[d.Zone] = true
			zones = append(zones, &proto.UIZone{Id: d.Zone, Name: d.ZoneName, Expansion: proto.Expansion_ExpansionVanilla})
		}
	}
	return zones
}

// The random suffixes the beta client gives each item that Classic wowhead never saw on
// it, scraped by tools/database/foreverchanges/suffixes.py. Suffixes that match no wowhead
// suffix come with their stats (IDs from 990000 up), the rest are wowhead IDs.
type ForeverChangesSuffixes struct {
	Suffixes []struct {
		ID    int32           `json:"id"`
		Name  string          `json:"name"`
		Stats map[int]float64 `json:"stats"`
	} `json:"suffixes"`
	Items map[int32][]int32 `json:"items"`
}

func ParseForeverChangesSuffixes(contents string) ForeverChangesSuffixes {
	var suffixes ForeverChangesSuffixes
	if err := json.Unmarshal([]byte(contents), &suffixes); err != nil {
		log.Fatalf("failed to parse foreverchanges suffixes: %s", err)
	}
	return suffixes
}

// AttachForeverChangesSuffixes adds the suffixes to the items' options and puts the new
// suffixes in the database. The wowhead ones are filled in with the rest of the item
// options later.
func (db *WowDatabase) AttachForeverChangesSuffixes(suffixes ForeverChangesSuffixes) {
	for _, suffix := range suffixes.Suffixes {
		var s stats.Stats
		for stat, value := range suffix.Stats {
			s[stat] = value
		}
		db.RandomSuffixes[suffix.ID] = &proto.ItemRandomSuffix{Id: suffix.ID, Name: suffix.Name, Stats: s.ToFloatArray()}
	}
	added := 0
	for itemID, options := range suffixes.Items {
		item, ok := db.Items[itemID]
		if !ok {
			continue
		}
		for _, option := range options {
			if !slices.Contains(item.RandomSuffixOptions, option) {
				item.RandomSuffixOptions = append(item.RandomSuffixOptions, option)
				added++
			}
		}
	}
	fmt.Printf("ForeverChanges random suffixes added: %d\n", added)
}
