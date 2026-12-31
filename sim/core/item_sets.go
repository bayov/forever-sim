package core

import (
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"math"
	"reflect"
	"slices"
	"sync"
	"unsafe"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

type ItemSet struct {
	ID              int32
	Name            string
	AlternativeName string

	// Maps set piece requirement to an ApplyEffect function that will be called
	// before the Sim starts.
	//
	// The function should apply any benefits provided by the set bonus.
	Bonuses map[int32]ApplyEffect
}

func (set *ItemSet) Items() []Item {
	var items []Item
	for _, item := range ItemsByID {
		if findItemSet(item) == set {
			items = append(items, item)
		}
	}
	// Sort so the order of IDs is always consistent, for tests.
	slices.SortFunc(items, func(a, b Item) int {
		return int(a.ID - b.ID)
	})
	return items
}

var sets []*ItemSet

// ItemSets returns every registered set, in the order they were registered.
func ItemSets() []*ItemSet {
	return slices.Clone(sets)
}

// The set IDs and set names the items carry, so registering a set (193 of them at start-up)
// doesn't scan all the items each time. Built at the first set registered, after the database
// loaded. A set it doesn't find is looked for in the items again (findSetItems), in case items
// were added since; that set panics anyway with the database.
var (
	setIndexOnce sync.Once
	itemSetIDs   map[int32]bool
	itemSetNames map[string]bool
)

func indexItemSets() {
	itemSetIDs, itemSetNames = map[int32]bool{}, map[string]bool{}
	for _, item := range ItemsByID {
		if item.SetID > 0 {
			itemSetIDs[item.SetID] = true
		}
		if item.SetName != "" {
			itemSetNames[item.SetName] = true
		}
	}
}

// findSetItems tells whether any item has the set's ID (or the set has none), its name, and its
// alternative name (or the set has none), by scanning every item.
func findSetItems(set *ItemSet) (foundID, foundName, foundAlternativeName bool) {
	foundID = set.ID == 0
	foundAlternativeName = set.AlternativeName == ""
	for _, item := range ItemsByID {
		if item.SetName == "" && item.SetID == 0 {
			continue
		}
		foundID = foundID || (item.SetID > 0 && item.SetID == set.ID)
		foundName = foundName || (item.SetName != "" && item.SetName == set.Name)
		foundAlternativeName = foundAlternativeName || (item.SetName != "" && item.SetName == set.AlternativeName)
		if foundID && foundName && foundAlternativeName {
			break
		}
	}
	return
}

// Registers a new ItemSet with item IDs populated.
func NewItemSet(set ItemSet) *ItemSet {
	setIndexOnce.Do(indexItemSets)
	foundID := set.ID == 0 || itemSetIDs[set.ID]
	foundName := set.Name != "" && itemSetNames[set.Name]
	foundAlternativeName := set.AlternativeName == "" || itemSetNames[set.AlternativeName]
	// A set Forever added has only pieces the client puts in it by ID, and no piece carries its
	// name (item names come from Wowhead's Classic tooltips).
	foundName = foundName || (set.ID > 0 && foundID)
	if !foundID || !foundName || !foundAlternativeName {
		foundID, foundName, foundAlternativeName = findSetItems(&set)
		foundName = foundName || (set.ID > 0 && foundID)
	}

	if WITH_DB {
		if !foundID {
			panic(fmt.Sprintf("No items found for set id %d", set.ID))
		}
		if !foundName {
			panic("No items found for set " + set.Name)
		}
		if len(set.AlternativeName) > 0 && !foundAlternativeName {
			panic("No items found for set alternative " + set.AlternativeName)
		}
	}

	sets = append(sets, &set)
	return &set
}

func (character *Character) HasSetBonus(set *ItemSet, numItems int32) bool {
	if character.Env != nil && character.Env.IsFinalized() {
		panic("HasSetBonus is very slow and should never be called after finalization. Try caching the value during construction instead!")
	}

	if _, ok := set.Bonuses[numItems]; !ok {
		panic(fmt.Sprintf("Item set %s does not have a bonus with %d pieces.", set.Name, numItems))
	}

	var count int32
	for _, item := range character.Equipment {
		if item.SetName == "" && item.SetID == 0 {
			continue
		}
		if (item.SetName != "" && (item.SetName == set.Name || item.SetName == set.AlternativeName)) || (item.SetID > 0 && item.SetID == set.ID) {
			count++
			if count >= numItems {
				return true
			}
		}
	}

	return false
}

type ActiveSetBonus struct {
	// Name of the set.
	Name string
	Set  *ItemSet

	// Number of pieces required for this bonus.
	NumPieces int32

	// Function for applying the effects of this set bonus.
	BonusEffect ApplyEffect
}

// The set an item counts toward: the set registered with the client's set ID for it when there is
// one, so sets with different names but a shared ID count together, and otherwise the set of its
// name. Forever's new pieces, like the Imperial Plate Gauntlets and the Premier PvP pieces, carry
// only the client's set ID, since an item's set name comes from Wowhead's Classic tooltips.
func findItemSet(item Item) *ItemSet {
	if item.SetID > 0 {
		for _, set := range sets {
			if set.ID == item.SetID {
				return set
			}
		}
	}
	if item.SetName != "" {
		for _, set := range sets {
			if set.Name == item.SetName || set.AlternativeName == item.SetName {
				return set
			}
		}
	}
	return nil
}

// ItemSetOf returns the set an item counts toward, or nil. The rotopt gear search uses it to try
// whole sets, since a set piece alone often loses to the item in its slot.
func ItemSetOf(item Item) *ItemSet {
	return findItemSet(item)
}

// Returns a list describing all active set bonuses.
func (character *Character) GetActiveSetBonuses() []ActiveSetBonus {
	var activeBonuses []ActiveSetBonus

	setItemCount := make(map[*ItemSet]int32)
	for _, item := range character.Equipment {
		foundSet := findItemSet(item)
		if foundSet != nil {
			setItemCount[foundSet]++
			if bonusEffect, ok := foundSet.Bonuses[setItemCount[foundSet]]; ok {
				activeBonuses = append(activeBonuses, ActiveSetBonus{
					Name:        foundSet.Name,
					Set:         foundSet,
					NumPieces:   setItemCount[foundSet],
					BonusEffect: bonusEffect,
				})
			}
		}
	}

	return activeBonuses
}

// Apply effects from item set bonuses.
//
// A bonus forced off (Player.set_bonuses_off) is left out even when we wear its pieces. A bonus
// forced on (Player.set_bonuses_on) applies whatever we wear, once, after the bonuses we wear.
// For each one forced on we also note what it did (SetBonusKindOf).
func (character *Character) applyItemSetBonusEffects(agent Agent) {
	listed := func(tiers []*proto.SetBonusTier, set *ItemSet, pieces int32) bool {
		return slices.ContainsFunc(tiers, func(t *proto.SetBonusTier) bool {
			return t.Pieces == pieces && ItemSetByID(t.SetId) == set
		})
	}
	for _, activeSetBonus := range character.GetActiveSetBonuses() {
		set, pieces := activeSetBonus.Set, activeSetBonus.NumPieces
		if listed(character.setBonusesOff, set, pieces) || listed(character.setBonusesOn, set, pieces) {
			continue
		}
		activeSetBonus.BonusEffect(agent)
	}

	for _, tier := range character.setBonusesOn {
		kind := SetBonusKindMissing
		if set := ItemSetByID(tier.SetId); set != nil && set.Bonuses[tier.Pieces] != nil {
			kind = applyAndWatch(agent, set.Bonuses[tier.Pieces])
		}
		if character.setBonusKinds == nil {
			character.setBonusKinds = map[[2]int32]SetBonusKind{}
		}
		character.setBonusKinds[[2]int32{tier.SetId, tier.Pieces}] = kind
	}
}

// The sets by the client's set ID, kept once found (ItemSetByID). We don't keep a miss, since a
// player's own database can add the pieces later (NewCharacter).
var setsByID sync.Map

// ItemSetByID returns the set whose pieces carry the client's set ID id, or nil. That is the set
// registered with the ID, or for a set registered by its name only (most Classic sets), the set
// of the pieces that carry the ID.
func ItemSetByID(id int32) *ItemSet {
	if found, ok := setsByID.Load(id); ok {
		return found.(*ItemSet)
	}
	var found *ItemSet
	for _, set := range sets {
		if set.ID == id {
			found = set
			break
		}
	}
	if found == nil && id > 0 {
		for _, item := range ItemsByID {
			if item.SetID == id {
				if found = findItemSet(item); found != nil {
					break
				}
			}
		}
	}
	if found != nil {
		setsByID.Store(id, found)
	}
	return found
}

// SetBonusKind is what a set bonus forced on did to the character when we applied it.
type SetBonusKind int

const (
	// The bonus wasn't forced on, or the sim has no bonus at that piece count (none at all, or
	// none under this ruleset).
	SetBonusKindMissing SetBonusKind = iota
	// The bonus changed nothing: the sim lists it but doesn't model it ("Nothing to do").
	SetBonusKindEmpty
	// The bonus only added stats (AddStat, AddResistances and the like).
	SetBonusKindStats
	// The bonus did something else, with or without stats: an aura or a proc, a change to a
	// spell, a pseudo stat, a handler.
	SetBonusKindEffect
)

// SetBonusKindOf tells what the bonus forced on with Player.set_bonuses_on did when we applied
// it, by the client's set ID and its piece count. rotopt uses it to tell the bonuses of plain
// stats, which BayovCore prices with stat weights, from the ones it measures.
func (character *Character) SetBonusKindOf(setID, pieces int32) SetBonusKind {
	return character.setBonusKinds[[2]int32{setID, pieces}]
}

// applyAndWatch applies a set bonus and tells what it did.
//
// We can't see inside a bonus, so we compare the agent before and after it. We look at every
// plain value of the agent's struct (numbers, flags, arrays like the stats and the pseudo
// stats), the length of every slice and map (the auras, the spell handlers, the reset effects)
// and whether every pointer is set. We follow the pointers the agent embeds, like an
// ElementalShaman's *Shaman, but no others, and we look at the environment's own fields too (a
// bonus can register a finalize effect there). The stats arrays count as stats and all the rest
// as something else.
func applyAndWatch(agent Agent, bonus ApplyEffect) SetBonusKind {
	statsBefore, otherBefore := footprint(agent)
	bonus(agent)
	statsAfter, otherAfter := footprint(agent)
	switch {
	case otherAfter != otherBefore:
		return SetBonusKindEffect
	case statsAfter != statsBefore:
		return SetBonusKindStats
	default:
		return SetBonusKindEmpty
	}
}

var statsType = reflect.TypeOf(stats.Stats{})

// footprint hashes what applyAndWatch compares: the stats arrays in one hash, all the rest in
// the other.
func footprint(agent Agent) (uint64, uint64) {
	statsHash, otherHash := fnv.New64a(), fnv.New64a()
	var buf [8]byte
	write := func(h interface{ Write([]byte) (int, error) }, x uint64) {
		binary.LittleEndian.PutUint64(buf[:], x)
		h.Write(buf[:])
	}
	seen := map[uintptr]bool{}
	var walk func(v reflect.Value, inStats bool)
	walk = func(v reflect.Value, inStats bool) {
		h := otherHash
		if inStats {
			h = statsHash
		}
		switch v.Kind() {
		case reflect.Bool:
			if v.Bool() {
				write(h, 1)
			} else {
				write(h, 0)
			}
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			write(h, uint64(v.Int()))
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			write(h, v.Uint())
		case reflect.Float32, reflect.Float64:
			write(h, math.Float64bits(v.Float()))
		case reflect.String:
			h.Write([]byte(v.String()))
			write(h, uint64(v.Len()))
		case reflect.Array:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i), inStats)
			}
		case reflect.Struct:
			t := v.Type()
			for i := 0; i < v.NumField(); i++ {
				f := v.Field(i)
				if t.Field(i).Anonymous && f.Kind() == reflect.Pointer && !f.IsNil() && f.Elem().Kind() == reflect.Struct && !seen[f.Pointer()] {
					seen[f.Pointer()] = true
					walk(f.Elem(), inStats)
					continue
				}
				walk(f, inStats || f.Type() == statsType)
			}
		case reflect.Slice, reflect.Map:
			write(h, uint64(v.Len()))
		default: // pointers, funcs, interfaces, channels
			if v.IsNil() {
				write(h, 0)
			} else {
				write(h, 1)
			}
		}
	}
	root := reflect.ValueOf(agent)
	if root.Kind() == reflect.Pointer && !root.IsNil() {
		seen[root.Pointer()] = true
		root = root.Elem()
	}
	walk(root, false)
	if env := agent.GetCharacter().Env; env != nil {
		walk(reflect.ValueOf(env).Elem(), false)
	}
	return statsHash.Sum64(), otherHash.Sum64()
}

// Returns the names of all active set bonuses.
func (character *Character) GetActiveSetBonusNames() []string {
	activeSetBonuses := character.GetActiveSetBonuses()

	names := make([]string, len(activeSetBonuses))
	for i, activeSetBonus := range activeSetBonuses {
		names[i] = fmt.Sprintf("%s (%dpc)", activeSetBonus.Name, activeSetBonus.NumPieces)
	}
	return names
}

// The bonuses of a set Forever reworked: the forever ones under the Forever ruleset and the
// classic ones under any other. The two may grant their bonuses at different piece counts.
func RulesetSetBonuses(classic, forever map[int32]ApplyEffect) map[int32]ApplyEffect {
	bonuses := make(map[int32]ApplyEffect, len(classic)+len(forever))
	rulesetLayoutsMu.Lock()
	rulesetLayouts[reflect.ValueOf(bonuses).UnsafePointer()] = [2][]int32{piecesOf(classic), piecesOf(forever)}
	rulesetLayoutsMu.Unlock()
	for _, layout := range []map[int32]ApplyEffect{classic, forever} {
		for numPieces := range layout {
			bonuses[numPieces] = func(agent Agent) {
				bonus := classic[numPieces]
				if agent.GetCharacter().Env.IsForever() {
					bonus = forever[numPieces]
				}
				if bonus != nil {
					bonus(agent)
				}
			}
		}
	}
	return bonuses
}

// The piece counts of the two layouts of each map RulesetSetBonuses made, classic then forever,
// by the map's pointer.
var (
	rulesetLayoutsMu sync.Mutex
	rulesetLayouts   = map[unsafe.Pointer][2][]int32{}
)

func piecesOf(layout map[int32]ApplyEffect) []int32 {
	pieces := make([]int32, 0, len(layout))
	for n, bonus := range layout {
		if bonus != nil {
			pieces = append(pieces, n)
		}
	}
	slices.Sort(pieces)
	return pieces
}

// Pieces returns the piece counts the set has a bonus at under a ruleset, in order: for a set whose
// bonuses RulesetSetBonuses made, those of the layout of that ruleset, and otherwise all of them.
func (set *ItemSet) Pieces(forever bool) []int32 {
	rulesetLayoutsMu.Lock()
	layouts, ok := rulesetLayouts[reflect.ValueOf(set.Bonuses).UnsafePointer()]
	rulesetLayoutsMu.Unlock()
	if !ok {
		return piecesOf(set.Bonuses)
	}
	if forever {
		return layouts[1]
	}
	return layouts[0]
}

// A set bonus that only adds stats.
func SetBonusStats(bonus stats.Stats) ApplyEffect {
	return func(agent Agent) {
		agent.GetCharacter().AddStats(bonus)
	}
}

// The second 4-piece bonus server hotfix push 114864 (2026-12-09, build 71346, wago.tools) gave
// eleven of Forever's Tier 1 sets, as new ItemSetSpell rows at threshold 4. The physical sets
// (2099, 2101, 2102, 2106, 2110, 2115) get Attack Power 24 (1335843: aura 99 and aura 124 at 24,
// melee and ranged), the caster sets (2098, 2100, 2105, 2111, 2114) Increase Spell Dam 14
// (1335846: aura 13 at 14 on school mask 126 and aura 135 at 14, damage and healing).
var (
	ForeverTier1AttackPower = stats.Stats{stats.AttackPower: 24, stats.RangedAttackPower: 24}
	ForeverTier1SpellPower  = stats.Stats{stats.SpellDamage: 14, stats.HealingPower: 14}
)
