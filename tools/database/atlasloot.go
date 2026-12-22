package database

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// ReadAtlasLootData reads the item sources of the AtlasLoot Forever addon installed in a client,
// from addonsDir (the client's Interface/AddOns). It's the CurseForge project 1422985, and its
// Forever tocs load these four files. We used to read a 2024 Season of Discovery fork from
// GitHub, which had none of Forever's own dungeons and items. A CurseForge update is now a quick
// refresh: run this again, then gen_db.
func ReadAtlasLootData(inputsDir, addonsDir string) *WowDatabase {
	db := NewWowDatabase()

	files := AtlasLootFiles(addonsDir)
	readAtlasLootSourceData(db, proto.Expansion_ExpansionVanilla, files[0])
	readAtlasLootDungeonData(db, proto.Expansion_ExpansionVanilla, files[1])
	readAtlasLootPVPData(db, proto.Expansion_ExpansionVanilla, files[2])
	readAtlasLootFactionData(db, proto.Expansion_ExpansionVanilla, files[3])

	readZoneData(db)
	readFactionData(db, inputsDir)

	return db
}

// AtlasLootFiles are the four files we read, in the order ReadAtlasLootData reads them.
// tools/sources/stale.py hashes the same four, in the same order.
func AtlasLootFiles(addonsDir string) []string {
	return []string{
		filepath.Join(addonsDir, "AtlasLootClassic_Data", "source.lua"),
		filepath.Join(addonsDir, "AtlasLootClassic_DungeonsAndRaids", "data.lua"),
		filepath.Join(addonsDir, "AtlasLootClassic_PvP", "data.lua"),
		filepath.Join(addonsDir, "AtlasLootClassic_Factions", "data.lua"),
	}
}

// AtlasLootHash is the first 12 hex digits of the SHA-256 of the four files, one after the
// other. The toc's version stays "Forever 1.60.1" across CurseForge updates, so this is how we
// tell that the installed copy changed.
func AtlasLootHash(addonsDir string) string {
	h := sha256.New()
	for _, path := range AtlasLootFiles(addonsDir) {
		data, err := os.ReadFile(path)
		if err != nil {
			log.Fatalf("Error reading atlasloot file %s", err)
		}
		h.Write(data)
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}

// AtlasLootVersion is the "## Version" of the installed AtlasLoot's Forever toc, like
// "Forever 1.60.1", for the meta file next to atlasloot_db.json.
func AtlasLootVersion(addonsDir string) string {
	toc, err := os.ReadFile(filepath.Join(addonsDir, "AtlasLootClassic", "AtlasLootClassic_Forever.toc"))
	if err != nil {
		log.Fatalf("Error reading the AtlasLoot toc: %s", err)
	}
	if m := regexp.MustCompile(`(?m)^## Version: (.+?)\s*$`).FindSubmatch(toc); m != nil {
		return string(m[1])
	}
	return ""
}

// readAtlasLootFile reads one of the addon's Lua files with Unix line endings. CurseForge
// ships them with Windows ones, and the patterns below match whole lines.
func readAtlasLootFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("Error reading atlasloot file %s", err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

func readAtlasLootSourceData(db *WowDatabase, expansion proto.Expansion, path string) {
	srcTxt := readAtlasLootFile(path)

	// The Forever copy indents its rows and puts a space after each comma, and its last row has
	// no comma. We skip its SOURCE_DATA["ItemData"][id] lines, which only apply before
	// Classic's phase 5.
	itemPattern := regexp.MustCompile(`^\s*\[([0-9]+)\] = {(.*)},?$`)
	typePattern := regexp.MustCompile(`\[3\] = (\d+),.*\[4\] = (\d+)`)
	lines := strings.Split(srcTxt, "\n")

	for _, line := range lines {
		match := itemPattern.FindStringSubmatch(line)
		if match != nil {
			idStr := match[1]
			id, _ := strconv.Atoi(idStr)
			item := &proto.UIItem{Id: int32(id), Expansion: expansion}
			if _, ok := db.Items[item.Id]; ok {
				continue
			}

			paramsStr := match[2]
			typeMatch := typePattern.FindStringSubmatch(paramsStr)
			if typeMatch != nil {
				itemType, _ := strconv.Atoi(typeMatch[1])
				spellID, _ := strconv.Atoi(typeMatch[2])
				if prof, ok := AtlasLootProfessionIDs[itemType]; ok {
					item.Sources = append(item.Sources, &proto.UIItemSource{
						Source: &proto.UIItemSource_Crafted{
							Crafted: &proto.CraftedSource{
								Profession: prof,
								SpellId:    int32(spellID),
							},
						},
					})
				}
			}

			db.MergeItem(item)
		}
	}
}

func readAtlasLootDungeonData(db *WowDatabase, expansion proto.Expansion, path string) {
	srcTxt := readAtlasLootFile(path)

	// Drop the lines that are only a comment. AtlasLoot Forever 1.7.4 comments out Classic's
	// Onyxia table line by line ("--data["Onyxia"] = {" down to "--}"). The table pattern below
	// still matched its first line, found no "}" line to end it, and ran on into the next table,
	// so all of Zul'Gurub's loot got Onyxia's Lair's MapID.
	srcTxt = regexp.MustCompile(`(?m)^[ \t]*--[^\n]*\n`).ReplaceAllString(srcTxt, "")

	// Convert newline to '@@@' so we can do regexes on the whole file as 1 line.
	regex := regexp.MustCompile(`\r?\n`)
	srcTxt = regex.ReplaceAllString(srcTxt, "@@@")
	srcTxt = strings.ReplaceAll(srcTxt, "Updated in SoD", "")

	dungeonPattern := regexp.MustCompile(`data\["([^"]+)"] = {(.*?)items = {(.*?)@@@}@@@`)
	mapIdRegexp := regexp.MustCompile(`MapID = (\d+),`)
	// A boss's name is AL["..."], or a plain string for Forever's own dungeons, which also have
	// no npcID or MapID yet.
	npcNameAndIDPattern := regexp.MustCompile(`^[^@]*?(?:AL\["(.*?)"\]|"(.*?)")\)?(.*?(@@@\s*npcID = {?(\d+),))?`)
	diffItemsPattern := regexp.MustCompile(`\[([A-Z0-9]+_DIFF)\] = (({.*?@@@\s*},?@@@)|(.*?@@@\s*\),?@@@))`)
	itemsPattern := regexp.MustCompile(`@@@\s+{(.*?)},`)
	itemParamPattern := regexp.MustCompile(`AL\["(.*?)"\]`)

	for _, dungeonMatch := range dungeonPattern.FindAllStringSubmatch(srcTxt, -1) {
		fmt.Printf("Zone: %s\n", dungeonMatch[1])

		zoneID := 0
		mapIDMatch := mapIdRegexp.FindStringSubmatch(dungeonMatch[2])
		if raid, ok := atlasLootForeverRaids[dungeonMatch[1]]; ok {
			// Forever's raids have no MapID in the addon yet, so their drops would carry a boss
			// name and no zone, and read as world drops.
			zoneID = int(raid.id)
			db.MergeZone(&proto.UIZone{Id: raid.id, Expansion: expansion, Name: raid.name})
		} else if len(mapIDMatch) > 0 {
			// A Map ID may be missing for non-instanced bosses like World Bosses
			zoneID, _ = strconv.Atoi(mapIDMatch[1])
			if zoneID != 0 {
				db.MergeZone(&proto.UIZone{
					Id:        int32(zoneID),
					Expansion: expansion,
				})
			}
		}

		npcSplits := strings.Split(dungeonMatch[3], "name = ")[1:]
		for _, npcSplit := range npcSplits {
			npcSplit = strings.ReplaceAll(npcSplit, "AtlasLoot:GetRetByFaction(", "")
			npcMatch := npcNameAndIDPattern.FindStringSubmatch(npcSplit)
			if npcMatch == nil {
				panic("No npc match: " + npcSplit)
			}
			npcName := npcMatch[1] + npcMatch[2]
			npcID, _ := strconv.Atoi(npcMatch[5])
			fmt.Printf("NPC: %s/%d\n", npcName, npcID)
			if npcID != 0 {
				db.MergeNpc(&proto.UINPC{
					Id:     int32(npcID),
					ZoneId: int32(zoneID),
					Name:   npcName,
				})
			}

			for _, difficultyMatch := range diffItemsPattern.FindAllStringSubmatch(npcSplit, -1) {
				difficulty, ok := AtlasLootDifficulties[difficultyMatch[1]]
				if !ok {
					log.Fatalf("Invalid difficulty for NPC %s: %s", npcName, difficultyMatch[1])
				}

				curCategory := ""
				curLocation := 0

				for _, itemMatch := range itemsPattern.FindAllStringSubmatch(difficultyMatch[0], -1) {
					itemParams := core.MapSlice(strings.Split(itemMatch[1], ","), strings.TrimSpace)
					location, _ := strconv.Atoi(itemParams[0]) // Location within AtlasLoot's menu.

					idStr := itemParams[1]
					if idStr[0] == 'n' || idStr[0] == '"' { // nil or "xxx"
						if len(itemParams) > 3 {
							if paramMatch := itemParamPattern.FindStringSubmatch(itemParams[3]); paramMatch != nil {
								curCategory = paramMatch[1]
								curLocation = location
							}
						}
						if len(itemParams) > 4 {
							if paramMatch := itemParamPattern.FindStringSubmatch(itemParams[4]); paramMatch != nil {
								curCategory = paramMatch[1]
								curLocation = location
							}
						}
					} else { // item ID
						itemID, _ := strconv.Atoi(idStr)
						//fmt.Printf("Item: %d\n", itemID)
						dropSource := &proto.DropSource{
							Difficulty: difficulty,
						}

						if zoneID != 0 {
							dropSource.ZoneId = int32(zoneID)
						}

						if npcID == 0 {
							dropSource.OtherName = npcName
						} else {
							dropSource.NpcId = int32(npcID)
						}

						if curCategory != "" && location == curLocation+1 {
							curLocation = location
							dropSource.Category = curCategory
						}

						item := &proto.UIItem{Id: int32(itemID), Sources: []*proto.UIItemSource{{
							Source: &proto.UIItemSource_Drop{
								Drop: dropSource,
							},
						}}}
						db.MergeItem(item)
					}
				}
			}
		}
	}
}

func readAtlasLootPVPData(db *WowDatabase, expansion proto.Expansion, path string) {
	srcTxt := readAtlasLootFile(path)

	// Convert newline to '@@@' so we can do regexes on the whole file as 1 line.
	regex := regexp.MustCompile(`\r?\n`)
	srcTxt = regex.ReplaceAllString(srcTxt, "@@@")
	srcTxt = strings.ReplaceAll(srcTxt, "Updated in SoD", "")

	bgPattern := regexp.MustCompile(`data\["([^"]+)"] = {.*?\sMapID = (\d+),.*?items = {(.*?)@@@}@@@`)
	repLevelPattern := regexp.MustCompile(`{ -- [\w]+Rep(Friendly|Honored|Revered|Exalted)@@@\s+name =(.*?@@@\s+},?@@@\s+},?)`)
	factionItemsPattern := regexp.MustCompile(`\[([A-Z0-9]+)_DIFF\] = (({.*?@@@\s*},?@@@)|(.*?@@@\s*\),?@@@))`)
	itemsPattern := regexp.MustCompile(`@@@\s+{(.*?)},`)
	for _, bgMatch := range bgPattern.FindAllStringSubmatch(srcTxt, -1) {
		fmt.Printf("BG: %s\n", bgMatch[1])
		zoneID, _ := strconv.Atoi(bgMatch[2])
		db.MergeZone(&proto.UIZone{
			Id:        int32(zoneID),
			Expansion: expansion,
		})

		for _, repLevelMatch := range repLevelPattern.FindAllStringSubmatch(bgMatch[3], -1) {
			repLevel := repLevelMatch[1]
			fmt.Printf("Reputation: %s\n", repLevel)

			for _, factionMatch := range factionItemsPattern.FindAllStringSubmatch(repLevelMatch[2], -1) {
				factionStr := factionMatch[1]
				factionID := AtlasLootPVPFactions[zoneID][factionStr]
				fmt.Printf("Faction: %d %s\n", factionID, factionStr)

				db.MergeFaction(&proto.UIFaction{
					Id:        int32(factionID),
					Expansion: expansion,
				})

				for _, itemMatch := range itemsPattern.FindAllStringSubmatch(factionMatch[0], -1) {
					itemParams := core.MapSlice(strings.Split(itemMatch[1], ","), strings.TrimSpace)

					idStr := itemParams[1]
					itemID, _ := strconv.Atoi(idStr)

					if itemID != 0 {
						// fmt.Printf("Item: %d\n", itemID)
						repSource := &proto.RepSource{
							RepFactionId:  factionID,
							RepLevel:      AtlasLootRepLevels[repLevel],
							PlayerFaction: core.Ternary(factionStr == "ALLIANCE", proto.Faction_Alliance, proto.Faction_Horde),
						}

						item := &proto.UIItem{Id: int32(itemID)}
						item.Sources = append(item.Sources, &proto.UIItemSource{
							Source: &proto.UIItemSource_Rep{
								Rep: repSource,
							},
						})

						existingItem := db.Items[int32(itemID)]

						// Add faction restrictions
						// Some PVP items occur twice under both Alliance and Horde, so if the item was already added check if it has the opposite
						// faction restriction already to avoid adding a faction restriction when an item is actually available to both factions.
						if existingItem != nil && ((factionStr == "ALLIANCE" && existingItem.FactionRestriction == proto.UIItem_FACTION_RESTRICTION_HORDE_ONLY) ||
							(factionStr == "HORDE" && existingItem.FactionRestriction == proto.UIItem_FACTION_RESTRICTION_ALLIANCE_ONLY)) {
							item.FactionRestriction = proto.UIItem_FACTION_RESTRICTION_UNSPECIFIED
						} else if factionStr == "ALLIANCE" {
							item.FactionRestriction = proto.UIItem_FACTION_RESTRICTION_ALLIANCE_ONLY
						} else if factionStr == "HORDE" {
							item.FactionRestriction = proto.UIItem_FACTION_RESTRICTION_HORDE_ONLY
						}

						db.MergeItem(item)
					}
				}
			}
		}
	}
}

func readAtlasLootFactionData(db *WowDatabase, expansion proto.Expansion, path string) {
	srcTxt := readAtlasLootFile(path)

	// Convert newline to '@@@' so we can do regexes on the whole file as 1 line.
	regex := regexp.MustCompile(`\r?\n`)
	srcTxt = regex.ReplaceAllString(srcTxt, "@@@")
	srcTxt = strings.ReplaceAll(srcTxt, "Updated in SoD", "")

	factionpattern := regexp.MustCompile(`data\["([^"]+)"] = {.*?\sFactionID = (\d+),.*?items = {(.*?)@@@}@@@`)
	repLevelPattern := regexp.MustCompile(`{ -- (Friendly|Honored|Revered|Exalted)[\d]?@@@\s+name =(.*?@@@\s+},?@@@\s+},?)`)
	itemsPattern := regexp.MustCompile(`@@@\s+{(.*?)},`)

	for _, factionMatch := range factionpattern.FindAllStringSubmatch(srcTxt, -1) {
		factionID, err := strconv.Atoi(factionMatch[2])
		if err != nil {
			fmt.Printf("Error reading faction %s\n", factionMatch[1])
			return
		}
		fmt.Printf("Faction: %s\n", factionMatch[1])

		db.MergeFaction(&proto.UIFaction{
			Id:        int32(factionID),
			Expansion: expansion,
		})

		for _, repLevelMatch := range repLevelPattern.FindAllStringSubmatch(factionMatch[3], -1) {
			repLevel := repLevelMatch[1]
			fmt.Printf("Reputation: %s\n", repLevel)

			for _, itemMatch := range itemsPattern.FindAllStringSubmatch(repLevelMatch[2], -1) {
				itemParams := core.MapSlice(strings.Split(itemMatch[1], ","), strings.TrimSpace)

				idStr := itemParams[1]
				itemID, _ := strconv.Atoi(idStr)

				if itemID != 0 {
					// fmt.Printf("Item: %d\n", itemID)
					repSource := &proto.RepSource{
						RepFactionId: int32(factionID),
						RepLevel:     AtlasLootRepLevels[repLevel],
					}

					item := &proto.UIItem{Id: int32(itemID)}
					item.Sources = append(item.Sources, &proto.UIItemSource{
						Source: &proto.UIItemSource_Rep{
							Rep: repSource,
						},
					})

					db.MergeItem(item)
				}
			}
		}
	}
}

// atlasLootForeverRaids are the zones of Forever's raids, by the addon's table name. The addon
// (1.6.5, 2026-12-10) gives them no MapID. The IDs are the raids' area IDs (AllTheThings'
// zoneTextAreaID), and Classic Wowhead has no tooltip for them, so they carry their names.
// Onyxia's Lair is Classic's zone, whose new table holds Forever's own Onyxia loot.
var atlasLootForeverRaids = map[string]struct {
	id   int32
	name string
}{
	"MountHyjal":      {16597, "Hyjal Summit"},
	"BarrowDeepsRaid": {16871, "Barrow Deeps"},
	"OnyxiasLairNew":  {2159, "Onyxia's Lair"},
}

func readZoneData(db *WowDatabase) {
	zoneIDs := make([]int32, 0, len(db.Zones))
	for zoneID, zone := range db.Zones {
		if zone.Name == "" {
			zoneIDs = append(zoneIDs, zoneID)
		}
	}
	zoneIDStrs := core.MapSlice(zoneIDs, func(zoneID int32) string { return strconv.Itoa(int(zoneID)) })

	zoneTM := &WowheadTooltipManager{
		TooltipManager{
			FilePath:   "",
			UrlPattern: "https://nether.wowhead.com/classic/tooltip/zone/%s",
		},
	}
	zoneTooltips := zoneTM.FetchFromWeb(zoneIDStrs)

	tooltipPattern := regexp.MustCompile(`{"name":"(.*?)",`)
	for i, zoneID := range zoneIDs {
		tooltip := zoneTooltips[zoneIDStrs[i]]
		match := tooltipPattern.FindStringSubmatch(tooltip)
		if match == nil {
			log.Fatalf("Error parsing zone tooltip %s", tooltip)
		}
		db.Zones[zoneID].Name = match[1]
	}
}

type FactionConfig struct {
	Id   int32  `json:"id"`
	Name string `json:"name"`
}

func readFactionData(db *WowDatabase, inputsDir string) {
	data, err := os.ReadFile(fmt.Sprintf("%s/factions.json", inputsDir))
	if err != nil {
		log.Fatalf("failed to load talent json file: %s", err)
	}

	var buf bytes.Buffer
	err = json.Compact(&buf, []byte(data))
	if err != nil {
		log.Fatalf("failed to compact json: %s", err)
	}

	var jsonFactions []FactionConfig

	err = json.Unmarshal(buf.Bytes(), &jsonFactions)
	if err != nil {
		log.Fatalf("failed to parse talent to json %s", err)
	}

	for _, factionConfig := range jsonFactions {
		if db.Factions[factionConfig.Id] != nil {
			db.Factions[factionConfig.Id].Name = factionConfig.Name
		}
	}
}

var AtlasLootProfessionIDs = map[int]proto.Profession{
	3: proto.Profession_Leatherworking,
	//4: proto.Profession_FirstAid,
	5: proto.Profession_Blacksmithing,
	6: proto.Profession_Leatherworking,
	7: proto.Profession_Alchemy,
	//9: proto.Profession_Cooking,
	10: proto.Profession_Mining,
	11: proto.Profession_Tailoring,
	12: proto.Profession_Engineering,
	13: proto.Profession_Enchanting,
}

var AtlasLootDifficulties = map[string]proto.DungeonDifficulty{
	"NORMAL_DIFF": proto.DungeonDifficulty_DifficultyNormal,
}

var AtlasLootPVPFactions = map[int]map[string]int32{
	3277: {
		// Silverwing Sentinels
		"ALLIANCE": 890,
		// Warsong Outriders
		"HORDE": 889,
	},
	3358: {
		// The League of Arathor
		"ALLIANCE": 509,
		// The Defilers
		"HORDE": 510,
	},
	2597: {
		// Stormpike Guard
		"ALLIANCE": 730,
		// Frostwolf Clan
		"HORDE": 729,
	},
}

var AtlasLootRepLevels = map[string]proto.RepLevel{
	"Hated":      proto.RepLevel_RepLevelHated,
	"Hostile":    proto.RepLevel_RepLevelHostile,
	"Unfriendly": proto.RepLevel_RepLevelUnfriendly,
	"Neutral":    proto.RepLevel_RepLevelNeutral,
	"Friendly":   proto.RepLevel_RepLevelFriendly,
	"Honored":    proto.RepLevel_RepLevelHonored,
	"Revered":    proto.RepLevel_RepLevelRevered,
	"Exalted":    proto.RepLevel_RepLevelExalted,
}
