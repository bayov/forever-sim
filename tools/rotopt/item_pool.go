package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/wowsims/classic/sim/core/proto"
	"google.golang.org/protobuf/encoding/protojson"
)

// The item pool (user ruling 2026-12-06): every item a level 60 gear search may consider, one
// row each, with where it comes from and the earliest Forever phase it can be had in. The gear
// search's candidates are the pool's items at or below a phase (-gear-pool, -gear-pool-phase),
// filtered by what the build can use (slot, armor and weapon type, class, profession, faction:
// loadGearPool). The next phase adds items by raising the phase, with no rebuild.
//
// tools/rotopt/item_pool.json is the pool, written by
//
//	go run --tags=with_db ./tools/rotopt -item-pool-write tools/rotopt/item_pool.json
//
// (bis_phase0.sh writes it again before every run, so it follows db.json). It is the one place
// to read what is open: each row has the item's slot, item level, armor or weapon type, its
// sources (dungeon, raid, world boss, quest, crafted, reputation, PvP reputation, PvP rank, world
// drop, vendor, auction house), its phase and why, its faction, the profession it needs, the classes
// it is for, its unique-equip category, and the hand check's note and doubt. Items that are not
// in Forever at all are in "excluded", with the reason.
//
// The rows come from the UI database (db.json) and the hand check of what is open,
// tools/rotopt/phase0_content.json, which keeps only what the data can't say: a note per item,
// "doubtful" when we don't know a way to get it yet, "include" for an item our data puts in
// a later Classic phase but Forever has now, a "faction" our data lacks, a "phase" for raid
// loot and later content our data doesn't place, a "raid" source (raid and boss) our data lacks,
// "out" for what Forever doesn't have, and "skipped" for an item the user leaves out for now (the
// list still ranks it, but never picks it).
//
// A Forever raid item whose stats the server still hides (db.json's hidden_stats "partial": its
// type and armor but none of its stats) is in "excluded" until players loot it and its stats
// reach us (2026-12-10: hidden raid loot isn't available yet, the pool fills in as it appears).
// An item on Classic's stats stays in at its phase, and a pick of it is flagged (standards 43,
// Effects).
//
// Phases:
//   - 0: Forever now (it opened 2026-11-04 with no raid): dungeons, quests, crafting,
//     reputation at every standing (Exalted too), PvP reputation, world drops, vendors and the
//     auction house. No acquisition budget: an item obtainable now is fair however long the
//     grind or high the price (user ruling 2026-12-06).
//   - 1: the first raids, opening 2026-12-09: Barrow Deeps, Hyjal Summit and Onyxia's Lair,
//     their quest rewards (Onyxia's head), the crafts that need their materials (Malleable
//     Essence of Nature) and PvP rank gear (pvp_rank.go).
//   - 2: Molten Core, which has no date yet: its loot, its quests and the crafts of its
//     materials.
//   - 3: later content, no date: Blackwing Lair, Zul'Gurub, Ahn'Qiraj, Naxxramas, the world
//     bosses and what Classic added in its phase 3 and later.

var (
	itemPoolWrite = flag.String("item-pool-write", "", "write the item pool (tools/rotopt/item_pool.json) from -db and the hand check (-gear-content, tools/rotopt/phase0_content.json by default) to this file, then stop")
	gearPoolPath  = flag.String("gear-pool", "", "gear search: take the candidates from this item pool (tools/rotopt/item_pool.json), the items of phase -gear-pool-phase and earlier, in place of -gear-phase, -gear-no-raids, -gear-min-ilvl and -gear-include")
	gearPoolPhase = flag.Int("gear-pool-phase", 0, "gear search with -gear-pool: the latest phase whose items are candidates (0 Forever now, 1 the raids of 2026-12-09, 2 Molten Core, 3 later)")
	raidLootPath  = flag.String("raid-loot", "assets/db_inputs/wowtbc_raid_loot.json", "with -item-pool-write: wowtbc.gg's Forever raid loot, the boss of each raid item our data doesn't place (raid_loot.go). Empty skips it")
)

const (
	phaseNow = iota
	phaseFirstRaids
	phaseMoltenCore
	phaseLater
)

var poolPhaseNames = map[int]string{
	phaseNow:        "Forever now: dungeons, quests, crafting, reputation (Exalted too), PvP reputation, world drops, vendors, the auction house",
	phaseFirstRaids: "the raids of 2026-12-09: Barrow Deeps, Hyjal Summit, Onyxia's Lair, their quest rewards and material crafts",
	phaseMoltenCore: "Molten Core, no date yet",
	phaseLater:      "later, no date: Blackwing Lair, Zul'Gurub, Ahn'Qiraj, Naxxramas, world bosses, Classic phase 3 and later",
}

// The zones whose drops are raid loot, by phase, and the zones that are dungeons or
// battlegrounds (db.json's zones).
var (
	// Hyjal Summit (16597) and Barrow Deeps (16871) are Forever's area IDs, which
	// tools/database/atlasloot.go gives their drops.
	raidZonePhase = map[int32]int{2159: phaseFirstRaids, 16597: phaseFirstRaids, 16871: phaseFirstRaids, 2717: phaseMoltenCore, 2677: phaseLater, 1977: phaseLater, 3429: phaseLater, 3428: phaseLater, 3456: phaseLater}
	dungeonZones  = []int32{209, 491, 717, 718, 719, 721, 722, 796, 1176, 1337, 1477, 1581, 1583, 1584, 2017, 2057, 2100, 2437, 2557, 16919}
	pvpZones      = []int32{2597, 3277, 3358, 16611}
	// The PvP reputations: the League of Arathor, the Defilers, the Frostwolf Clan, the
	// Stormpike Guard, the Warsong Outriders and the Silverwing Sentinels.
	pvpRepFactions = []int32{509, 510, 729, 730, 889, 890}
)

// The crafts of raidMaterialCrafts (phase0.go) by the raid their material comes from: Molten
// Core's (Fiery Core, Lava Core, Core Leather, Sulfuron Ingot) are phase 2, and the Scourge
// Invasion's Dark Rune is not in Forever. The rest (Zul'Gurub, Ahn'Qiraj, Naxxramas, the
// emerald dragons, Blackwing Lair's Elementium) are phase 3.
var (
	moltenCoreCrafts = []int32{16979, 16980, 16982, 16983, 16984, 16988, 16989, 17013, 17014, 17015, 17016, 17193, 18263, 18282, 19148, 19149, 19156, 19157, 19162, 19163, 19164, 19165, 19166, 19167, 19168, 19169, 19170, 20039}
	darkRuneCrafts   = []int32{20537, 20538, 20539, 20549, 20550, 20551}
)

// One source of an item: its kind and where.
type poolSource struct {
	Kind  string `json:"kind"`
	Where string `json:"where,omitempty"`
}

// One row of the pool.
type poolRow struct {
	ID       int32  `json:"id"`
	Name     string `json:"name"`
	Slot     string `json:"slot"`
	Ilvl     int32  `json:"ilvl"`
	ReqLevel int32  `json:"reqLevel,omitempty"`
	Quality  string `json:"quality"`
	// Type is the armor type (Plate), weapon type (Sword) or ranged type (Bow).
	Type    string       `json:"type,omitempty"`
	Phase   int          `json:"phase"`
	Why     string       `json:"phaseWhy"`
	Sources []poolSource `json:"sources"`
	// Faction is the one faction that can get the item, and FactionWhy what says so (faction.go).
	Faction    string `json:"faction,omitempty"`
	FactionWhy string `json:"factionWhy,omitempty"`
	// Profession is what the item needs: to be worn (goggles), or to be made when it binds on
	// pickup.
	Profession     string   `json:"profession,omitempty"`
	Classes        []string `json:"classes,omitempty"`
	Unique         bool     `json:"unique,omitempty"`
	UniqueCategory int32    `json:"uniqueCategory,omitempty"`
	Set            string   `json:"set,omitempty"`
	// Avail is "doubtful" when we don't know a way to get the item yet, or the hand check's
	// "skipped" when the user leaves it out for now: bis_phase0.sh never picks it, but the list
	// still ranks it.
	Avail string `json:"avail,omitempty"`
	// Pin is the hand check's "pin": the user's pick, which bis_phase0.sh keeps on its slot
	// (-gear-pin).
	Pin bool `json:"pin,omitempty"`
	// Doubt says what is unsure about the phase tag.
	Doubt string `json:"doubt,omitempty"`
	Note  string `json:"note,omitempty"`
}

type poolExcluded struct {
	ID     int32  `json:"id"`
	Name   string `json:"name"`
	Slot   string `json:"slot"`
	Ilvl   int32  `json:"ilvl"`
	Reason string `json:"reason"`
}

type itemPoolFile struct {
	About    string         `json:"about"`
	Phases   map[int]string `json:"phases"`
	Items    []poolRow      `json:"items"`
	Excluded []poolExcluded `json:"excluded"`
}

// The hand check's entry for an item (tools/rotopt/phase0_content.json).
type contentEntry struct {
	Avail   string `json:"avail"`
	Pin     bool   `json:"pin"`
	Phase   *int   `json:"phase"`
	Include bool   `json:"include"`
	Note    string `json:"note"`
	// Raid is a raid source our data lacks, "<raid>, <boss>" (from AllTheThings, the item's raid
	// icon on foreverchanges.pro, or the tier token a raid drops for it).
	Raid string `json:"raid"`
}

func readContent(path string) (map[int32]contentEntry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	raw := map[string]contentEntry{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	out := map[int32]contentEntry{}
	for k, v := range raw {
		id, err := strconv.Atoi(k)
		if err != nil {
			return nil, fmt.Errorf("%s: item %q: %w", path, k, err)
		}
		out[int32(id)] = v
	}
	return out, nil
}

// poolSlot names the slot an item goes in, "" when it isn't gear.
func poolSlot(item *proto.UIItem) string {
	switch item.Type {
	case proto.ItemType_ItemTypeWeapon:
		switch item.HandType {
		case proto.HandType_HandTypeMainHand:
			return "mainhand"
		case proto.HandType_HandTypeOffHand:
			return "offhand"
		case proto.HandType_HandTypeOneHand:
			return "onehand"
		case proto.HandType_HandTypeTwoHand:
			return "twohand"
		}
		return ""
	case proto.ItemType_ItemTypeRanged:
		return "ranged"
	case proto.ItemType_ItemTypeFinger:
		return "finger"
	case proto.ItemType_ItemTypeTrinket:
		return "trinket"
	}
	if item.Type >= proto.ItemType_ItemTypeHead && item.Type <= proto.ItemType_ItemTypeFeet {
		return gearSlotNames[item.Type-1]
	}
	return ""
}

func poolType(item *proto.UIItem) string {
	switch {
	case item.Type == proto.ItemType_ItemTypeWeapon:
		return strings.TrimPrefix(item.WeaponType.String(), "WeaponType")
	case item.Type == proto.ItemType_ItemTypeRanged:
		return strings.TrimPrefix(item.RangedWeaponType.String(), "RangedWeaponType")
	case item.ArmorType != proto.ArmorType_ArmorTypeUnknown:
		return strings.TrimPrefix(item.ArmorType.String(), "ArmorType")
	}
	return ""
}

// The names db.json gives zones, NPCs and reputations.
type poolNames struct {
	zones, npcs, factions map[int32]string
	npcZones              map[int32]int32
}

func newPoolNames(db *proto.UIDatabase) poolNames {
	n := poolNames{zones: map[int32]string{}, npcs: map[int32]string{}, factions: map[int32]string{}, npcZones: map[int32]int32{}}
	for _, z := range db.Zones {
		n.zones[z.Id] = z.Name
	}
	for _, npc := range db.Npcs {
		n.npcs[npc.Id] = npc.Name
		n.npcZones[npc.Id] = npc.ZoneId
	}
	for _, f := range db.Factions {
		n.factions[f.Id] = f.Name
	}
	return n
}

// dropZone is the zone of a drop: its own, or its NPC's.
func (n poolNames) dropZone(drop *proto.DropSource) int32 {
	if drop.ZoneId != 0 {
		return drop.ZoneId
	}
	return n.npcZones[drop.NpcId]
}

// describe is a source's kind and where.
func (n poolNames) describe(src *proto.UIItemSource) poolSource {
	join := func(parts ...string) string {
		return strings.Join(slices.DeleteFunc(parts, func(s string) bool { return s == "" }), ", ")
	}
	switch {
	case src.GetCrafted() != nil:
		return poolSource{"crafted", strings.TrimPrefix(src.GetCrafted().Profession.String(), "Profession")}
	case src.GetQuest() != nil:
		return poolSource{"quest", src.GetQuest().Name}
	case src.GetSoldBy() != nil:
		s := src.GetSoldBy()
		return poolSource{"vendor", join(s.NpcName, n.zones[s.ZoneId])}
	case src.GetRep() != nil:
		r := src.GetRep()
		kind := "reputation"
		if contains(pvpRepFactions, r.RepFactionId) {
			kind = "pvp reputation"
		}
		return poolSource{kind, join(n.factions[r.RepFactionId], strings.TrimPrefix(r.RepLevel.String(), "RepLevel"))}
	case src.GetDrop() != nil:
		d := src.GetDrop()
		zone := n.dropZone(d)
		who := n.npcs[d.NpcId]
		if who == "" {
			who = d.OtherName
		}
		where := join(n.zones[zone], who)
		switch {
		case contains(worldBosses, d.NpcId):
			return poolSource{"world boss", where}
		case raidZonePhase[zone] > 0:
			return poolSource{"raid", where}
		case factionVendors[d.NpcId] != proto.Faction_Unknown:
			return poolSource{"reputation", where}
		case contains(dungeonZones, zone):
			return poolSource{"dungeon", where}
		case contains(pvpZones, zone):
			return poolSource{"pvp", where}
		}
		return poolSource{"world drop", where}
	}
	return poolSource{Kind: "unknown"}
}

const arathiBasinWhy = "Arathi Basin reputation: PvP reputation is open now"

// itemPhase is the earliest phase the item can be had in, why, and what is unsure about it, or
// an exclusion reason when Forever doesn't have it at all. content is the hand check's entry,
// listed whether it has one.
func (n poolNames) itemPhase(item *proto.UIItem, content contentEntry, listed, unsourcedForever bool) (phase int, why, doubt, excluded string) {
	switch {
	case listed && content.Avail == "out":
		return 0, "", "", content.Note
	case listed && content.Phase != nil:
		phase, why = *content.Phase, "hand check: "+content.Note
	case listed && content.Include:
		return phaseNow, "hand check: open in Forever, whatever our Classic data says", "", ""
	case item.Quality >= proto.ItemQuality_ItemQualityLegendary:
		phase, why = phaseLater, "legendary"
		if item.Phase <= 2 {
			phase, why = phaseMoltenCore, "legendary from Molten Core"
		}
	case contains(raidQuestRewards, item.Id):
		phase, why = phaseFirstRaids, "Onyxia's head quest reward"
	case contains(darkRuneCrafts, item.Id):
		return 0, "", "", "craft that needs Dark Rune, a Scourge Invasion drop, and Forever has no invasion"
	case contains(moltenCoreCrafts, item.Id):
		phase, why = phaseMoltenCore, "craft that needs a Molten Core material"
	case contains(raidMaterialCrafts, item.Id):
		phase, why = phaseLater, "craft that needs a later raid's material"
	case len(item.Sources) > 0 && !slices.ContainsFunc(item.Sources, func(src *proto.UIItemSource) bool {
		d := src.GetDrop()
		return d == nil || raidZonePhase[n.dropZone(d)] == 0 && !contains(worldBosses, d.NpcId)
	}):
		// Every source is a raid or world boss drop: the earliest of them.
		phase = phaseLater
		for _, src := range item.Sources {
			d := src.GetDrop()
			if p, ok := raidZonePhase[n.dropZone(d)]; ok && p < phase {
				phase = p
			}
		}
		why = "raid or world boss drop only"
	case unsourcedForever && !listed && item.Ilvl >= 66:
		return phaseFirstRaids, "Forever item with no source at item level 66 and up, above what dungeons drop",
			"likely Barrow Deeps or Hyjal Summit loot, but nothing in our data says so", ""
	case slices.ContainsFunc(item.Sources, func(src *proto.UIItemSource) bool {
		return contains([]int32{509, 510}, src.GetRep().GetRepFactionId())
	}):
		// Classic added Arathi Basin in its phase 4, but PvP reputation is open now. We don't know
		// yet that Forever has Arathi Basin, so these are doubtful, like the Defilers' rewards the
		// hand check lists.
		return phaseNow, arathiBasinWhy, "Arathi Basin in Forever unconfirmed", ""
	case item.Phase > 2:
		phase, why = phaseLater, fmt.Sprintf("Classic phase %d content", item.Phase)
	default:
		if unsourcedForever {
			return phaseNow, "open", "Forever item with no source on wowhead yet", ""
		}
		return phaseNow, "open", "", ""
	}
	switch phase {
	case phaseMoltenCore:
		doubt = "Molten Core has no date yet"
	case phaseLater:
		doubt = "no date yet, and Forever may change or drop it"
	}
	return phase, why, doubt, ""
}

// buildItemPool makes the pool's rows from the database, what needs a PvP rank, Forever's
// unsourced items, the hand check, the faction check (with no build faction) and wowtbc.gg's raid
// loot. A raid item where our sources and wowtbc.gg's disagree is a line in disagree.
func buildItemPool(db *proto.UIDatabase, pvpRank, unsourcedItems map[int32]bool, content map[int32]contentEntry, factions *factionCheck,
	raidLoot map[int32]raidLootRow, disagree *[]string) *itemPoolFile {
	names := newPoolNames(db)
	pool := &itemPoolFile{
		About: "One row per item a level 60 gear search may consider, with its earliest Forever phase. " +
			"Written by `rotopt -item-pool-write` from db.json and tools/rotopt/phase0_content.json; " +
			"bis_phase0.sh reads it (PHASE). docs/bis_lists.md, The item pool.",
		Phases:   poolPhaseNames,
		Items:    []poolRow{},
		Excluded: []poolExcluded{},
	}
	for _, item := range db.Items {
		slot := poolSlot(item)
		entry, listed := content[item.Id]
		if neverPooled(item, entry) != "" {
			continue
		}
		rankGear := foreverRankGear(item)
		if pvpRank[item.Id] && !rankGear {
			pool.Excluded = append(pool.Excluded, poolExcluded{item.Id, item.Name, slot, item.Ilvl, rankGearClassic})
			continue
		}
		unsourced := len(item.Sources) == 0 && unsourcedItems[item.Id]
		phase, why, doubt, excluded := names.itemPhase(item, entry, listed, unsourced)
		if rankGear && excluded == "" {
			phase, why, doubt = phaseFirstRaids, rankGearWhy, ""
		}
		if excluded == "" && phase >= phaseFirstRaids && item.Id >= foreverFirstItemID &&
			item.HiddenStats == proto.UIItem_HIDDEN_STATS_PARTIAL {
			excluded = "raid loot whose stats Forever still hides: in once players loot it and its stats reach us"
		}
		if excluded != "" {
			pool.Excluded = append(pool.Excluded, poolExcluded{item.Id, item.Name, slot, item.Ilvl, excluded})
			continue
		}
		row := poolRow{ID: item.Id, Name: item.Name, Slot: slot, Ilvl: item.Ilvl, ReqLevel: item.RequiredLevel,
			Quality: strings.TrimPrefix(item.Quality.String(), "ItemQuality"), Type: poolType(item),
			Phase: phase, Why: why, Sources: []poolSource{}, Unique: item.Unique, UniqueCategory: item.UniqueCategory,
			Set: item.SetName, Doubt: doubt, Note: entry.Note}
		row.Avail = poolAvail(entry, why)
		row.Pin = entry.Pin
		if rankGear {
			// Wowhead's source for some of it is the vendor's NPC, told like a drop.
			row.Sources = append(row.Sources, poolSource{"pvp rank", rankGearWhy})
		} else {
			for _, src := range item.Sources {
				if s := names.describe(src); !slices.Contains(row.Sources, s) {
					row.Sources = append(row.Sources, s)
				}
			}
		}
		if entry.Raid != "" {
			if s := (poolSource{"raid", entry.Raid}); !slices.Contains(row.Sources, s) {
				row.Sources = append(row.Sources, s)
			}
			// AtlasLoot's raid with no boss says less than the hand check's raid and boss.
			raid, _, _ := strings.Cut(entry.Raid, ", ")
			row.Sources = slices.DeleteFunc(row.Sources, func(s poolSource) bool {
				return s.Kind == "raid" && s.Where == raid && raid != entry.Raid
			})
		}
		if loot, ok := raidLoot[item.Id]; ok {
			if line := placeRaidLoot(&row, loot); line != "" {
				*disagree = append(*disagree, line)
			}
		}
		// Two kinds our data doesn't record, from the hand check's note.
		if len(row.Sources) == 0 && strings.Contains(strings.ToLower(entry.Note), "world drop") {
			row.Sources = append(row.Sources, poolSource{Kind: "world drop"})
		}
		if strings.Contains(entry.Note, "AH") || strings.Contains(entry.Note, "auction house") {
			row.Sources = append(row.Sources, poolSource{Kind: "auction house"})
		}
		if f, fwhy := factions.itemFaction(item); f != proto.Faction_Unknown {
			row.Faction, row.FactionWhy = f.String(), fwhy
		}
		if item.RequiredProfession != proto.Profession_ProfessionUnknown {
			row.Profession = item.RequiredProfession.String() + " to wear"
		} else if p := craftedProfession(item); item.BindOnPickup && p != proto.Profession_ProfessionUnknown {
			row.Profession = p.String() + " to make (binds on pickup)"
		}
		for _, c := range item.ClassAllowlist {
			row.Classes = append(row.Classes, strings.TrimPrefix(c.String(), "Class"))
		}
		pool.Items = append(pool.Items, row)
	}
	sort.Slice(pool.Items, func(i, j int) bool { return pool.Items[i].ID < pool.Items[j].ID })
	sort.Slice(pool.Excluded, func(i, j int) bool { return pool.Excluded[i].ID < pool.Excluded[j].ID })
	return pool
}

// neverPooled is why the pool has no row for the item at all, or "": what a level 60 search never
// looks at. Not gear, under uncommon quality, another expansion's or a higher level's, the made up
// Phase 1 items, the client's Season of Discovery items Forever doesn't use, and items under item
// level 50 (they can't compete at 60, and their random suffix rolls would make the search hours
// long), unless the hand check lets them in, like Manual Crowd Pummeler (item level 34).
func neverPooled(item *proto.UIItem, entry contentEntry) string {
	switch {
	case poolSlot(item) == "":
		return "no gear slot takes it"
	case item.Quality < proto.ItemQuality_ItemQualityUncommon:
		return "its quality is under uncommon"
	case item.Expansion > proto.Expansion_ExpansionVanilla:
		return "an item of a later expansion"
	case item.RequiredLevel > 60:
		return fmt.Sprintf("needs level %d", item.RequiredLevel)
	case isSyntheticItem(item.Id):
		return "a made up item, not in the game"
	case isSodItem(item.Id) && !entry.Include:
		return "a Season of Discovery item, and the hand check doesn't say Forever has it"
	case item.Ilvl < 50 && !entry.Include:
		return fmt.Sprintf("item level %d, under the floor of 50, and the hand check doesn't let it in", item.Ilvl)
	}
	return ""
}

// poolAvail is a pool row's avail: the hand check's "skipped" (the user leaves the item out for
// now), or "doubtful" when we don't know a way to get it yet.
func poolAvail(entry contentEntry, why string) string {
	switch {
	case entry.Avail == "skipped":
		return "skipped"
	case entry.Avail == "doubtful" || why == arathiBasinWhy:
		return "doubtful"
	}
	return ""
}

// writeItemPool builds the pool and writes it, one row a line so a diff reads.
func writeItemPool(path, dbPath, levelsPath, foreverPath, contentPath string) error {
	data, err := os.ReadFile(dbPath)
	if err != nil {
		return err
	}
	db := &proto.UIDatabase{}
	if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(data, db); err != nil {
		return err
	}
	pvpRank, err := loadPvpRankItems(levelsPath)
	if err != nil {
		return err
	}
	unsourced, err := loadUnsourcedItems(foreverPath)
	if err != nil {
		return err
	}
	content, err := readContent(contentPath)
	if err != nil {
		return err
	}
	factions, err := newFactionCheck(proto.Race_RaceUnknown, contentPath, *questSidesPath)
	if err != nil {
		return err
	}
	factions.rank = rankGearFactions(db.Items)
	raidLoot, err := readRaidLoot(*raidLootPath)
	if err != nil {
		return err
	}
	var disagree []string
	pool := buildItemPool(db, pvpRank, unsourced, content, factions, raidLoot, &disagree)
	if len(disagree) > 0 {
		fmt.Fprintf(os.Stderr, "Raid items where our sources and wowtbc.gg's (%s) disagree, kept as ours:\n", *raidLootPath)
		for _, line := range disagree {
			fmt.Fprintf(os.Stderr, "  %s\n", line)
		}
	}
	var buf bytes.Buffer
	head, _ := json.Marshal(pool.About)
	phases, _ := json.Marshal(pool.Phases)
	fmt.Fprintf(&buf, "{\n\"about\": %s,\n\"phases\": %s,\n\"items\": [\n", head, phases)
	for i, row := range pool.Items {
		line, _ := json.Marshal(row)
		buf.Write(line)
		if i < len(pool.Items)-1 {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	buf.WriteString("],\n\"excluded\": [\n")
	for i, row := range pool.Excluded {
		line, _ := json.Marshal(row)
		buf.Write(line)
		if i < len(pool.Excluded)-1 {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	buf.WriteString("]\n}\n")
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// searchPool is the gear search's pool when -gear-pool is given: the phase of each item, the
// excluded ones left out.
var searchPool map[int32]int

func readItemPool(path string) (map[int32]int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var file itemPoolFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	phases := map[int32]int{}
	for _, row := range file.Items {
		phases[row.ID] = row.Phase
	}
	return phases, nil
}

// poolOpen says whether the item is a candidate of the search's pool at maxPhase.
func poolOpen(id int32, maxPhase int) bool {
	p, ok := searchPool[id]
	return ok && p <= maxPhase
}
