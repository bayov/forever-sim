package database

import (
	"encoding/json"
	"log"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/wowsims/classic/sim/core/proto"
)

// Raid tier tokens, and the set pieces we get for them.
//
// Forever's raid sets (the Hyjal Summit ones on 2026-12-11) don't drop. A boss drops a
// token like Corrupted Helm of the Warden, and we hand it in at Loren Ravenlock for the
// helm of our class's set. Wowhead lists the turn-in quests with no rewards yet, so the
// pieces had no source at all, and the gear search took them for unconfirmed.
//
// We work the pieces out from the raid loot (foreverchanges_loot.json), so a raid of a
// later phase needs no edit here:
//
//   - A token is a raid drop that isn't gear, that some classes can use but not all
//     (its tooltip's "Classes:" line), and whose name says a slot (tokenSlots).
//   - The token's siblings are the items named the same with another slot word
//     (Corrupted Gloves of the Warden next to Corrupted Helm of the Warden). They are
//     tokens too, even when no raid lists them yet. We find them among the revealed
//     client rows (forever_revealed.json), with their classes.
//   - A piece is a set item of the token's slot whose classes are all the token's, of
//     the token's quality, that no other way gives (a drop, vendor, craft, rep or a
//     quest of its own). A piece takes a token only when exactly one fits.
//   - A quest that rewards pieces of more than one set doesn't count as the piece's
//     own. That's what the token's turn-in at Loren Ravenlock will look like when
//     wowhead lists its rewards (98969 The Eyes of the Spire), and the piece should
//     keep its token then. Classic's turn-ins give one piece each (Conqueror's Crown
//     from 8561), so the Ahn'Qiraj sets, which fit the same slots and classes, stay out.
//   - Forever's PvP sets (Premier Warlord's Mortarplate Armor) fit the tokens by slot,
//     class and quality and have no source in our inputs, so a piece named for PvP
//     (pvpPiece) is never a token piece.
//   - A set is a raid's when at least half the pieces nothing else gives drop there or
//     come from its tokens. Only the pieces of such sets get a token source. Manaflare
//     Robes' set also has the Tailoring pieces of the same names, which don't count.
//
// bayovui's build/wikicollections.py (raid_sets) works out the same sets for the wiki.

// The slots a token's name says, by the word in it.
var tokenSlots = map[string][]proto.ItemType{
	"Helm": {proto.ItemType_ItemTypeHead}, "Helmet": {proto.ItemType_ItemTypeHead},
	"Circlet": {proto.ItemType_ItemTypeHead}, "Crown": {proto.ItemType_ItemTypeHead},
	"Headpiece": {proto.ItemType_ItemTypeHead},
	"Pauldrons": {proto.ItemType_ItemTypeShoulder}, "Shoulderpads": {proto.ItemType_ItemTypeShoulder},
	"Spaulders": {proto.ItemType_ItemTypeShoulder}, "Mantle": {proto.ItemType_ItemTypeShoulder},
	"Chestguard": {proto.ItemType_ItemTypeChest}, "Breastplate": {proto.ItemType_ItemTypeChest},
	"Tunic": {proto.ItemType_ItemTypeChest}, "Robe": {proto.ItemType_ItemTypeChest},
	"Vestments": {proto.ItemType_ItemTypeChest},
	"Bracers":   {proto.ItemType_ItemTypeWrist}, "Wristguards": {proto.ItemType_ItemTypeWrist},
	"Bindings": {proto.ItemType_ItemTypeWrist},
	"Gloves":   {proto.ItemType_ItemTypeHands}, "Gauntlets": {proto.ItemType_ItemTypeHands},
	"Handguards": {proto.ItemType_ItemTypeHands},
	"Belt":       {proto.ItemType_ItemTypeWaist}, "Girdle": {proto.ItemType_ItemTypeWaist},
	"Waistguard": {proto.ItemType_ItemTypeWaist},
	"Leggings":   {proto.ItemType_ItemTypeLegs}, "Legguards": {proto.ItemType_ItemTypeLegs},
	"Legplates": {proto.ItemType_ItemTypeLegs},
	"Boots":     {proto.ItemType_ItemTypeFeet}, "Sabatons": {proto.ItemType_ItemTypeFeet},
	"Sandals": {proto.ItemType_ItemTypeFeet},
}

var tokenWord = regexp.MustCompile(`[A-Za-z']+`)

// pvpPiece matches the names of PvP gear: Forever's Premier pieces ("Premier Dreamhide
// Gloves", "Premier Warlord's Mortarplate Armor") and Classic's rank pieces.
var pvpPiece = regexp.MustCompile(`^Premier |(Champion|Lieutenant Commander|Warlord|Field Marshal|Blood Guard|Knight-Lieutenant|Knight Lieutenant|Legionnaire|Marshal|General)'s `)

// tokenSlot is the slot word in a name and its slots, or "" when it has none.
func tokenSlot(name string) (string, []proto.ItemType) {
	for _, w := range tokenWord.FindAllString(name, -1) {
		if slots, ok := tokenSlots[w]; ok {
			return w, slots
		}
	}
	return "", nil
}

// tokenFamily is the name with its slot word taken out, the same for all of a token's
// siblings.
func tokenFamily(name, word string) string {
	return regexp.MustCompile(`\b`+regexp.QuoteMeta(word)+`\b`).ReplaceAllString(name, "{}")
}

// RevealedItem is what we read of a revealed client row: its name, classes and quality.
type RevealedItem struct {
	Name      string
	ClassMask int
	Quality   proto.ItemQuality
}

// ReadRevealedItems reads forever_revealed.json (tools/sources/revealed.py).
func ReadRevealedItems(contents string) map[int32]RevealedItem {
	var file struct {
		Items map[string]struct {
			Row map[string]string `json:"row"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(contents), &file); err != nil {
		log.Fatalf("failed to parse forever_revealed.json: %s", err)
	}
	out := make(map[int32]RevealedItem, len(file.Items))
	for key, item := range file.Items {
		id, err := strconv.Atoi(key)
		if err != nil {
			continue
		}
		mask, _ := strconv.Atoi(item.Row["AllowableClass"])
		quality, _ := strconv.Atoi(item.Row["OverallQualityID"])
		out[int32(id)] = RevealedItem{Name: strings.TrimSpace(item.Row["Display_lang"]), ClassMask: mask, Quality: proto.ItemQuality(quality)}
	}
	return out
}

type raidToken struct {
	id      int32
	name    string
	slots   []proto.ItemType
	classes []proto.Class
	// 0 when we don't know it: a token no revealed row has.
	quality proto.ItemQuality
	// The raid rows that drop it, none for a sibling no raid lists yet.
	drops []ForeverChangesDrop
}

// The classes of a tooltip's "Classes: Warrior, Shaman, Warlock" line.
func tooltipClasses(tooltip []string) []proto.Class {
	for _, line := range tooltip {
		rest, ok := strings.CutPrefix(line, "Classes: ")
		if !ok {
			continue
		}
		var out []proto.Class
		for _, name := range strings.Split(rest, ",") {
			if c, ok := proto.Class_value["Class"+strings.ReplaceAll(strings.TrimSpace(name), " ", "")]; ok {
				out = append(out, proto.Class(c))
			}
		}
		return out
	}
	return nil
}

// someClasses says whether a class list is some of the classes, but not none or all.
func someClasses(classes []proto.Class) bool {
	return len(classes) > 0 && len(classes) < len(proto.Class_name)-1
}

// RaidTokens finds the raid tokens: the ones the raids drop and their siblings. `items`
// is the gear, which is never a token.
func RaidTokens(loot ForeverChangesLoot, items map[int32]*proto.UIItem, revealed map[int32]RevealedItem) map[int32]*raidToken {
	tokens := map[int32]*raidToken{}
	families := map[string]bool{}
	for _, d := range loot.Items {
		if !d.Raid {
			continue
		}
		if _, gear := items[d.ID]; gear {
			continue
		}
		word, slots := tokenSlot(d.Name)
		classes := tooltipClasses(d.Tooltip)
		if word == "" || !someClasses(classes) {
			continue
		}
		t := tokens[d.ID]
		if t == nil {
			t = &raidToken{id: d.ID, name: d.Name, slots: slots, classes: classes, quality: revealed[d.ID].Quality}
			tokens[d.ID] = t
			families[tokenFamily(d.Name, word)] = true
		}
		t.drops = append(t.drops, d)
	}
	for id, r := range revealed {
		if _, ok := tokens[id]; ok {
			continue
		}
		if _, gear := items[id]; gear {
			continue
		}
		word, slots := tokenSlot(r.Name)
		if word == "" || !families[tokenFamily(r.Name, word)] {
			continue
		}
		classes := WowheadItem{ClassMask: uint16(r.ClassMask & allClassesMask)}.getClassRestriction()
		if r.ClassMask <= 0 || !someClasses(classes) {
			continue
		}
		tokens[id] = &raidToken{id: id, name: r.Name, slots: slots, classes: classes, quality: r.Quality}
	}
	return tokens
}

// ownSource says whether an item has a way to get it other than a token, or a quest
// that rewards pieces of more than one set (`shared`).
func ownSource(item *proto.UIItem, shared map[int32]bool) bool {
	for _, s := range item.Sources {
		if q := s.GetQuest(); q != nil && shared[q.Id] {
			continue
		}
		if d := s.GetDrop(); d != nil && d.TokenId != 0 {
			continue
		}
		return true
	}
	return false
}

// tokenFits says whether a token is for a set piece: its slot, all the piece's classes,
// and the same quality when we know the token's.
func tokenFits(t *raidToken, item *proto.UIItem) bool {
	if !slices.Contains(t.slots, item.Type) || len(item.ClassAllowlist) == 0 {
		return false
	}
	for _, c := range item.ClassAllowlist {
		if !slices.Contains(t.classes, c) {
			return false
		}
	}
	return t.quality == 0 || t.quality == item.Quality
}

// RaidTokenPieces is each raid set piece and its token: {piece: token}.
func RaidTokenPieces(loot ForeverChangesLoot, items map[int32]*proto.UIItem, tokens map[int32]*raidToken) map[int32]int32 {
	var tokenIDs []int32
	for id := range tokens {
		tokenIDs = append(tokenIDs, id)
	}
	slices.Sort(tokenIDs)

	// The raids each item drops in, by the raid's page.
	dropsIn := map[int32]map[string]bool{}
	var raids []string
	for _, d := range loot.Items {
		if !d.Raid {
			continue
		}
		if dropsIn[d.ID] == nil {
			dropsIn[d.ID] = map[string]bool{}
		}
		dropsIn[d.ID][d.Dungeon] = true
		if !slices.Contains(raids, d.Dungeon) {
			raids = append(raids, d.Dungeon)
		}
	}

	// The quests that reward pieces of more than one set.
	questSets := map[int32]map[int32]bool{}
	for _, item := range items {
		for _, s := range item.Sources {
			if q := s.GetQuest(); q != nil && item.SetId > 0 {
				if questSets[q.Id] == nil {
					questSets[q.Id] = map[int32]bool{}
				}
				questSets[q.Id][item.SetId] = true
			}
		}
	}
	shared := map[int32]bool{}
	for q, sets := range questSets {
		shared[q] = len(sets) > 1
	}

	// Each set's pieces that nothing else gives, and the token of each that has one.
	pieceToken := map[int32]int32{}
	sets := map[int32][]int32{}
	for id, item := range items {
		if item.SetId <= 0 || pvpPiece.MatchString(item.Name) || ownSource(item, shared) {
			continue
		}
		sets[item.SetId] = append(sets[item.SetId], id)
		var fit []int32
		for _, tid := range tokenIDs {
			if tokenFits(tokens[tid], item) {
				fit = append(fit, tid)
			}
		}
		if len(fit) == 1 {
			pieceToken[id] = fit[0]
		}
	}

	out := map[int32]int32{}
	for _, pieces := range sets {
		count := map[string]int{}
		for _, p := range pieces {
			from := map[string]bool{}
			for raid := range dropsIn[p] {
				from[raid] = true
			}
			if tid, ok := pieceToken[p]; ok {
				for _, d := range tokens[tid].drops {
					from[d.Dungeon] = true
				}
			}
			for raid := range from {
				count[raid]++
			}
		}
		best := 0
		for _, raid := range raids {
			best = max(best, count[raid])
		}
		if best == 0 || 2*best < len(pieces) {
			continue
		}
		for _, p := range pieces {
			if tid, ok := pieceToken[p]; ok {
				out[p] = tid
			}
		}
	}
	return out
}

// TokenSources are a piece's sources from its token: one for each boss that drops it,
// or one with no zone and no boss when no raid lists the token yet.
func (t *raidToken) TokenSources() []*proto.UIItemSource {
	if len(t.drops) == 0 {
		return []*proto.UIItemSource{{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{TokenId: t.id, TokenName: t.name}}}}
	}
	var out []*proto.UIItemSource
	seen := map[string]bool{}
	for _, d := range t.drops {
		key := d.Dungeon + "\x00" + d.Boss
		if seen[key] {
			continue
		}
		seen[key] = true
		src := d.Source()
		src.GetDrop().TokenId = t.id
		src.GetDrop().TokenName = t.name
		out = append(out, src)
	}
	return out
}

// AttachRaidTokenSources gives each raid set piece its token's sources, after the
// sources it has (a quest, when wowhead lists the turn-in). It returns the pieces by
// token, for the log.
func AttachRaidTokenSources(items map[int32]*proto.UIItem, loot ForeverChangesLoot, revealed map[int32]RevealedItem) map[int32][]int32 {
	tokens := RaidTokens(loot, items, revealed)
	byToken := map[int32][]int32{}
	for piece, tid := range RaidTokenPieces(loot, items, tokens) {
		items[piece].Sources = append(items[piece].Sources, tokens[tid].TokenSources()...)
		byToken[tid] = append(byToken[tid], piece)
	}
	for _, pieces := range byToken {
		sort.Slice(pieces, func(i, j int) bool { return pieces[i] < pieces[j] })
	}
	return byToken
}
