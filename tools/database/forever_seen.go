package database

import (
	"encoding/json"
	"log"
	"sort"
	"strconv"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
	"github.com/wowsims/classic/tools"
)

// The items whose stats we saw in game, from assets/db_inputs/forever_seen_in_game.json.
//
// The beta server sends some items to the game with stats that differ from Wowhead's
// Forever listing, and Forever hides others until someone finds them. BayovCore records
// the weapons and armor the user sees in game, and bayovui's build/seen_items.py (run by
// the sync skill) writes the ones whose stats differ from our database, or that it lacks,
// into the file. Entries with "by": "hand" are the ones we typed in before, from
// foreverchanges.pro and our own tooltips, or for an item a Blizzard hotfix changed before
// the Wowhead listing caught up (Earthen Silk Slippers, hotfixes of 2026-11-10 and wago.tools
// push 113944). Drop such an entry once the listing has the change. gen_db merges them after
// the Wowhead listing, so they win.
//
// A hand entry also has to replace a recording that a hotfix made out of date, even when the
// listing already has the change. Otherwise the old recording comes back with the next sync,
// because seen_items.py keeps any recording that differs from the listing. The crafted
// Spiritcaller Leggings, Grips, Spaulders and Treads (273932 to 273935) are like that: we saw
// them in game on 2026-11-24, and push 114977 (first sent 2026-12-14, still the live row on
// client 1.60.1.71542) gave them new stats. Their hand entries come from those ItemSparse rows,
// and Wowhead's Forever tooltips (dataEnv 16) of 2026-12-18 agree.
//
// An item the database already has takes only the fields the entry gives, and its type
// too when the entry has an inventoryType. An item it doesn't have yet needs that slot and
// type, from the entry's inventoryType, classID and subclassID (the game's own numbers,
// which are also Wowhead's), or it's left out.

type foreverSeenItem struct {
	Name            string             `json:"name"`
	Ilvl            int32              `json:"ilvl"`
	RequiredLevel   int32              `json:"requiredLevel"`
	Quality         int32              `json:"quality"`
	Stats           map[string]float64 `json:"stats"`
	WeaponDamageMin float64            `json:"weaponDamageMin"`
	WeaponDamageMax float64            `json:"weaponDamageMax"`
	WeaponSpeed     float64            `json:"weaponSpeed"`
	HitRating       float64            `json:"hitRating"`
	CritRating      float64            `json:"critRating"`
	// "+2 Weapon Damage" and "+7 to All Resistances", which the stats can't hold. An entry
	// without them takes foreverEquipStats' instead, since a sweep can miss an Equip line.
	BonusPhysicalDamage float64 `json:"bonusPhysicalDamage"`
	AllResistances      float64 `json:"allResistances"`
	InventoryType       int32   `json:"inventoryType"`
	ClassID             int32   `json:"classID"`
	SubclassID          int32   `json:"subclassID"`
	By                  string  `json:"by"`
}

// ReadForeverSeenInGame reads the file into items for MergeItems, with the database's
// items so it can tell a new item, which needs a slot, from one it overrides. It stops
// gen_db on a stat name the sim doesn't have, since that stat would be lost silently.
func ReadForeverSeenInGame(path string, have map[int32]*proto.UIItem) []*proto.UIItem {
	var file struct {
		Items map[string]foreverSeenItem `json:"items"`
	}
	if err := json.Unmarshal([]byte(tools.ReadFile(path)), &file); err != nil {
		log.Fatalf("Cannot parse %s: %v", path, err)
	}
	byName := map[string]stats.Stat{}
	for s := stats.Stat(0); s < stats.Len; s++ {
		byName[s.StatName()] = s
	}
	var out []*proto.UIItem
	for key, e := range file.Items {
		id, err := strconv.Atoi(key)
		if err != nil {
			log.Fatalf("%s: item key %q isn't a number", path, key)
		}
		var s stats.Stats
		for name, value := range e.Stats {
			stat, ok := byName[name]
			if !ok {
				log.Fatalf("%s: item %d (%s) has %s, which the sim has no stat for", path, id, e.Name, name)
			}
			s[stat] = value
		}
		item := &proto.UIItem{
			Id: int32(id), Name: e.Name, Stats: s.ToFloatArray(),
			WeaponDamageMin: e.WeaponDamageMin, WeaponDamageMax: e.WeaponDamageMax, WeaponSpeed: e.WeaponSpeed,
			HitRating: e.HitRating, CritRating: e.CritRating,
			Ilvl: e.Ilvl, RequiredLevel: e.RequiredLevel, Quality: proto.ItemQuality(e.Quality),
		}
		equip := foreverEquipStats[int32(id)]
		if e.BonusPhysicalDamage != 0 {
			equip.weaponDamage = e.BonusPhysicalDamage
		}
		if e.AllResistances != 0 {
			equip.allResistances = e.AllResistances
		}
		equip.apply(item)
		// The game shows weapon skill as a stat, but the file doesn't carry it, so an
		// item's Forever skill comes from foreverWeaponSkills (or it keeps Classic's).
		if skills, ok := foreverWeaponSkills[int32(id)]; ok {
			item.WeaponSkills = foreverWeaponSkillSlice(skills)
		}
		old, known := have[int32(id)]
		// MergeItem takes no faction restriction to mean none, and the game doesn't
		// tell us an item's faction. So an item keeps the one it has (Ring of Scorn
		// is Horde only).
		if known {
			item.FactionRestriction = old.FactionRestriction
			// An entry has all the item's stats, so no hit or crit in it means the item has
			// none. MergeItem can't clear a field with a zero, so we clear them here first.
			// Blessed Band of Light lost its hit in the 2026-11-13 hotfixes and kept it
			// in the database until we did this.
			old.HitRating, old.CritRating = 0, 0
		}
		if !known || e.InventoryType != 0 {
			wi := ForeverWowheadItem{ID: int32(id), Slot: e.InventoryType, Class: e.ClassID, Subclass: e.SubclassID}
			itemType, handType, ok := wi.itemType()
			if !ok {
				log.Printf("%s: item %d (%s) is new to the database and has no slot we know, so it's left out", path, id, e.Name)
				continue
			}
			item.Type, item.HandType = itemType, handType
			item.ArmorType, item.WeaponType, item.RangedWeaponType = wi.armorType(), wi.weaponType(), wi.rangedWeaponType()
			if !known {
				item.Phase, item.Expansion = 1, proto.Expansion_ExpansionVanilla
			}
		}
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Id < out[j].Id })
	return out
}
