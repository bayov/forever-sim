package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// wowtbc.gg's Forever raid loot: the raid and the boss of each item of Hyjal Summit, the Barrow
// Deeps and Onyxia's Lair (assets/db_inputs/wowtbc_raid_loot.json, fetched by
// tools/database/wowtbc/raidloot.py).
//
// AtlasLoot 1.6.5 places only part of the raids' loot, and the hand check's notes said "boss not
// known yet" for the rest. The item pool takes the boss from wowtbc.gg for those. So when a later
// fetch lists a new item, the item gets its boss with no hand edit.
//
// The hand check (AllTheThings, foreverchanges.pro) and AtlasLoot still win. When they name
// another boss of the same raid, or only other raids, we keep theirs and print the item, so
// someone checks which is right.
type raidLootRow struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	Raid string `json:"raid"`
	Boss string `json:"boss"`
}

// otherBossNames are the names other sites give some raid bosses, with the game's name for each
// (the Dungeon Journal's, which wowtbc.gg uses too). AllTheThings names Sylvestris Dusksong's
// encounter "Sylvestris and Stormwraith", for one. The pool writes only the game's names (user
// ruling 2026-12-11), so the hand check must use them too, and TestHandCheckBossNames fails when
// one of these names comes back into phase0_content.json.
var otherBossNames = map[string]string{
	"Priestess of the Eclipse":   "Anara Chillwind",
	"Sylvestris and Stormwraith": "Sylvestris Dusksong",
	"The Restoration of Ala'ro":  "Elder Minderel",
}

// bossNotKnown is the part of a hand check note that says we don't know the item's boss. The
// note's other parts (" · " between them) are other facts and stay.
const bossNotKnown = "boss not known yet"

func readRaidLoot(path string) (map[int32]raidLootRow, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var file struct {
		Items []raidLootRow `json:"items"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	out := map[int32]raidLootRow{}
	for _, row := range file.Items {
		out[row.ID] = row
	}
	return out, nil
}

// placeRaidLoot gives a pool row wowtbc.gg's raid and boss for its item: a raid source, in place
// of AtlasLoot's raid with no boss, and the source in place of the "boss not known yet" part of
// the note and the phase's why. When our sources disagree, it changes nothing and returns a line that says how.
func placeRaidLoot(row *poolRow, loot raidLootRow) string {
	where := loot.Raid + ", " + loot.Boss
	placed := false
	var others []string
	sources := []poolSource{}
	for _, s := range row.Sources {
		switch {
		case s.Kind != "raid":
		case s.Where == loot.Raid:
			continue
		case s.Where == where:
			placed = true
		case strings.HasPrefix(s.Where, loot.Raid+", "):
			return fmt.Sprintf("%d %s: ours %s, wowtbc.gg %s", row.ID, row.Name, s.Where, where)
		default:
			others = append(others, s.Where)
		}
		sources = append(sources, s)
	}
	if !placed && len(others) > 0 {
		return fmt.Sprintf("%d %s: ours %s, wowtbc.gg %s", row.ID, row.Name, strings.Join(others, " and "), where)
	}
	if !placed {
		sources = append(sources, poolSource{"raid", where})
	}
	row.Sources = sources
	parts := strings.Split(row.Note, " · ")
	for i, part := range parts {
		if strings.Contains(part, bossNotKnown) {
			parts[i] = where + " (wowtbc.gg)"
		}
	}
	// The phase's why quotes the hand check's note when the note set the phase.
	if note := strings.Join(parts, " · "); note != row.Note {
		row.Why = strings.Replace(row.Why, row.Note, note, 1)
		row.Note = note
	}
	return ""
}
