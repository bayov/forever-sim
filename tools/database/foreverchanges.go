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

// The wowhead zone ID of each dungeon and raid page. The Forever dungeons use
// the IDs of wowhead's Forever zone listing, and the raids the area IDs
// atlasLootForeverRaids gives them.
var foreverChangesDungeonZones = map[string]int32{
	"ragefire-chasm":     2437,
	"the-deadmines":      1581,
	"wailing-caverns":    718,
	"hall-of-thanes":     16919,
	"ruins-of-lordaeron": 16611,
	"shadowfang-keep":    209,
	"blackfathom-deeps":  719,
	"the-stockade":       717,
	"gnomeregan":         721,
	"razorfen-kraul":     491,
	"razorfen-downs":     722,
	"uldaman":            1337,
	"zulfarrak":          1176,
	"maraudon":           2100,
	"sunken-temple":      1477,
	"blackrock-depths":   1584,
	"scholomance":        2057,
	// Dire Maul's wings share one zone, and so do Stratholme's two gates and
	// Lower and Upper Blackrock Spire.
	"dire-maul-east":          2557,
	"dire-maul-north":         2557,
	"dire-maul-west":          2557,
	"stratholme-main-gate":    2017,
	"stratholme-service-gate": 2017,
	"lower-blackrock-spire":   1583,
	"upper-blackrock-spire":   1583,
	// Forever's own dungeons, by their instance zone in the client's AreaTable.
	"excavation-site":    16732,
	"city-of-dalaran":    16544,
	"the-drowned-city":   16550,
	"kroldok-stronghold": 16842,
	"alcaz-prison":       16620,
	"blackmaw-hold":      16554,
	"shapers-terrace":    16667,
	// The four Scarlet Monastery wings share one zone.
	"scarlet-monastery-graveyard": 796,
	"scarlet-monastery-library":   796,
	"scarlet-monastery-armory":    796,
	"scarlet-monastery-cathedral": 796,
	// The raids, from the site's /raids page.
	"barrow-deeps": 16871,
	"hyjal-summit": 16597,
	"onyxias-lair": 2159,
}

// ForeverZones are zones the Classic inputs do not carry: the Forever dungeons, and
// the zones of the Forever rares whose drops we enter by hand.
var ForeverZones = []*proto.UIZone{
	{Id: 16611, Name: "Ruins of Lordaeron", Expansion: proto.Expansion_ExpansionVanilla},
	{Id: 16919, Name: "The Hall of Thanes", Expansion: proto.Expansion_ExpansionVanilla},
	{Id: 16732, Name: "Excavation Site: Wetlands", Expansion: proto.Expansion_ExpansionVanilla},
	{Id: 16544, Name: "City of Dalaran", Expansion: proto.Expansion_ExpansionVanilla},
	{Id: 16550, Name: "The Drowned City", Expansion: proto.Expansion_ExpansionVanilla},
	{Id: 16842, Name: "Krol'dok Stronghold", Expansion: proto.Expansion_ExpansionVanilla},
	{Id: 16620, Name: "Alcaz Prison", Expansion: proto.Expansion_ExpansionVanilla},
	{Id: 16554, Name: "Blackmaw Hold", Expansion: proto.Expansion_ExpansionVanilla},
	{Id: 16667, Name: "The Shaper's Terrace", Expansion: proto.Expansion_ExpansionVanilla},
	{Id: 17, Name: "The Barrens", Expansion: proto.Expansion_ExpansionVanilla},
	{Id: 11, Name: "Wetlands", Expansion: proto.Expansion_ExpansionVanilla},
}

// Source is the drop source for the item. We have no NPC IDs for the Forever bosses,
// so the boss goes in by name next to the dungeon.
func (d ForeverChangesDrop) Source() *proto.UIItemSource {
	zone, ok := foreverChangesDungeonZones[d.Dungeon]
	if !ok {
		log.Fatalf("foreverchanges: no zone for dungeon %q", d.Dungeon)
	}
	return &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{ZoneId: zone, OtherName: d.Boss}}}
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
