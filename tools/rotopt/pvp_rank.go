package main

import (
	"regexp"

	"github.com/wowsims/classic/sim/core/proto"
)

// PvP rank gear counts for the gear searches (user ruling 2027-01-02, docs/user_rulings.md):
// the weapons and armor Forever's vendors sell for honor once a player has the rank. It is open
// from Phase 1, since rank 14 takes weeks of capped rank points.
//
// Only Forever's own pieces count. Classic's (High Warlord's Greatsword, item level 78) are in
// the client's files too, but Forever sells its "Premier" ones in their place, and none of
// Classic's has been seen in game.

const (
	rankGearWhy     = "PvP rank gear, bought with honor at its rank"
	rankGearClassic = "Classic's PvP rank gear: Forever sells its own version (the Premier pieces) in its place"
)

// rankTitles are the PvP rank titles in the names of rank gear, with the faction that has the
// rank. Both have Sergeants.
var rankTitles = map[string]proto.Faction{
	"Scout": proto.Faction_Horde, "Grunt": proto.Faction_Horde, "Senior Sergeant": proto.Faction_Horde,
	"First Sergeant": proto.Faction_Horde, "Stone Guard": proto.Faction_Horde, "Blood Guard": proto.Faction_Horde,
	"Legionnaire": proto.Faction_Horde, "Centurion": proto.Faction_Horde, "Champion": proto.Faction_Horde,
	"Lieutenant General": proto.Faction_Horde, "General": proto.Faction_Horde, "Warlord": proto.Faction_Horde,
	"High Warlord": proto.Faction_Horde,

	"Private": proto.Faction_Alliance, "Corporal": proto.Faction_Alliance, "Master Sergeant": proto.Faction_Alliance,
	"Sergeant Major": proto.Faction_Alliance, "Knight": proto.Faction_Alliance, "Knight-Lieutenant": proto.Faction_Alliance,
	"Knight-Captain": proto.Faction_Alliance, "Knight-Champion": proto.Faction_Alliance,
	"Lieutenant Commander": proto.Faction_Alliance, "Commander": proto.Faction_Alliance, "Marshal": proto.Faction_Alliance,
	"Field Marshal": proto.Faction_Alliance, "Grand Marshal": proto.Faction_Alliance,

	"Sergeant": proto.Faction_Unknown,
}

// rankGearName splits a name into "Premier", the rank title and the first word after them, the
// armor's material: "Premier Warlord's Magus Cowl", and "Premier Magus Cowl" at the low ranks,
// which carry no title.
var rankGearName = regexp.MustCompile(`^(Premier )?(?:([A-Z][a-z]+(?:[ -][A-Z][a-z]+)?)'s )?(\S+)`)

// foreverRankGear says whether the item is Forever's PvP rank gear. Nothing but its name tells:
// the client gives it no rank and Wowhead no source. A crafted piece or a quest reward with a
// rank title is not it (Champion's Legplates, Scout's Dagger).
func foreverRankGear(item *proto.UIItem) bool {
	if item.Id < foreverFirstItemID {
		return false
	}
	for _, src := range item.Sources {
		if src.GetCrafted() != nil || src.GetQuest() != nil {
			return false
		}
	}
	m := rankGearName.FindStringSubmatch(item.Name)
	if m == nil {
		return false
	}
	_, titled := rankTitles[m[2]]
	return m[1] != "" || titled
}

// rankGearFactions is the one faction that can buy each piece of Forever's rank gear, by item ID:
// its title's, or for a low rank piece with no title the one whose titled pieces are of the same
// material (each material belongs to one faction). A piece open to both has no entry.
func rankGearFactions(items []*proto.UIItem) map[int32]proto.Faction {
	materials := map[string]proto.Faction{}
	factions := map[int32]proto.Faction{}
	for _, titled := range []bool{true, false} {
		for _, item := range items {
			if !foreverRankGear(item) {
				continue
			}
			m := rankGearName.FindStringSubmatch(item.Name)
			if (m[2] != "") != titled {
				continue
			}
			f := rankTitles[m[2]]
			if titled && m[1] != "" && f != proto.Faction_Unknown {
				materials[m[3]] = f
			} else if !titled {
				f = materials[m[3]]
			}
			if f != proto.Faction_Unknown {
				factions[item.Id] = f
			}
		}
	}
	return factions
}
