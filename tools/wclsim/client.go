package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// clientTables is the little of the client's tables (the shared wago cache, see
// tools/logcheck/wago.go) we need: which spells put an enchant on an item, what an enchant is
// called and what it adds.
type clientTables struct {
	enchantSpells map[int32][]int32
	spellNames    map[int32]string
	enchants      map[int32]clientEnchant
	// traitSpell is a talent's spell by its TraitNodeEntry ID, which a Forever log's
	// combatantinfo talentTree carries.
	traitSpell map[int32]int32
	// traitName is the talent's name by the same ID: the definition's override name, else its
	// spell's. Our trees' spell IDs aren't always the client's (Mutilate's was a rank a hotfix
	// deleted, Dirty Tricks held Dirty Deeds'), so the name is what maps a log's talent.
	traitName map[int32]string
	// bonusShares and randPropPoints give a random suffix's stats (tools/logcheck/wago.go).
	bonusShares    map[int32][][2]int32
	randPropPoints map[int32][3][5]float64
}

type clientEnchant struct {
	name    string
	effects [3][3]int32 // kind, amount, arg
}

type statAdd struct {
	stat   proto.Stat
	amount float64
}

func wagoDir() (string, error) {
	root := os.Getenv("WOW_DATA_CACHE")
	if root == "" {
		home, _ := os.UserHomeDir()
		root = filepath.Join(home, ".cache", "wow-data")
	}
	builds, _ := filepath.Glob(filepath.Join(root, "wago", "*", "SpellItemEnchantment.csv"))
	if len(builds) == 0 {
		return "", fmt.Errorf("no client tables under %s/wago (tools/sources/wago.py fetches them)", root)
	}
	slices.Sort(builds)
	return filepath.Dir(builds[len(builds)-1]), nil
}

func readCSV(path string, fn func(get func(string) string)) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	rd := csv.NewReader(f)
	rd.FieldsPerRecord = -1
	header, err := rd.Read()
	if err != nil {
		return err
	}
	col := map[string]int{}
	for i, h := range header {
		col[h] = i
	}
	for {
		row, err := rd.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		fn(func(c string) string {
			if i, ok := col[c]; ok && i < len(row) {
				return row[i]
			}
			return ""
		})
	}
}

func atoi(s string) int32 { n, _ := strconv.Atoi(s); return int32(n) }

func loadClient() (*clientTables, error) {
	dir, err := wagoDir()
	if err != nil {
		return nil, err
	}
	t := &clientTables{enchantSpells: map[int32][]int32{}, spellNames: map[int32]string{}, enchants: map[int32]clientEnchant{}}
	if err := readCSV(filepath.Join(dir, "SpellEffect.csv"), func(get func(string) string) {
		// 53 puts a permanent enchant on an item, 54 a temporary one.
		if e := get("Effect"); e == "53" || e == "54" {
			id := atoi(get("EffectMiscValue_0"))
			t.enchantSpells[id] = append(t.enchantSpells[id], atoi(get("SpellID")))
		}
	}); err != nil {
		return nil, err
	}
	if err := readCSV(filepath.Join(dir, "SpellName.csv"), func(get func(string) string) {
		t.spellNames[atoi(get("ID"))] = get("Name_lang")
	}); err != nil {
		return nil, err
	}
	if err := readCSV(filepath.Join(dir, "SpellItemEnchantment.csv"), func(get func(string) string) {
		e := clientEnchant{name: get("Name_lang")}
		for i := range 3 {
			e.effects[i] = [3]int32{atoi(get(fmt.Sprintf("Effect_%d", i))), atoi(get(fmt.Sprintf("EffectPointsMin_%d", i))), atoi(get(fmt.Sprintf("EffectArg_%d", i)))}
		}
		t.enchants[atoi(get("ID"))] = e
	}); err != nil {
		return nil, err
	}
	definitions := map[int32]int32{}
	defNames := map[int32]string{}
	if err := readCSV(filepath.Join(dir, "TraitDefinition.csv"), func(get func(string) string) {
		definitions[atoi(get("ID"))] = atoi(get("SpellID"))
		if n := get("OverrideName_lang"); n != "" {
			defNames[atoi(get("ID"))] = n
		}
	}); err != nil {
		fmt.Fprintln(os.Stderr, "talents from a log's talentTree won't map:", err)
	}
	t.traitSpell = map[int32]int32{}
	t.traitName = map[int32]string{}
	_ = readCSV(filepath.Join(dir, "TraitNodeEntry.csv"), func(get func(string) string) {
		def := atoi(get("TraitDefinitionID"))
		t.traitSpell[atoi(get("ID"))] = definitions[def]
		if n := defNames[def]; n != "" {
			t.traitName[atoi(get("ID"))] = n
		} else if n := t.spellNames[definitions[def]]; n != "" {
			t.traitName[atoi(get("ID"))] = n
		}
	})
	t.bonusShares = map[int32][][2]int32{}
	if err := readCSV(filepath.Join(dir, "ItemBonus.csv"), func(get func(string) string) {
		// Type 2 is a stat: Value_0 is the ItemModType and Value_1 its share of the budget.
		if get("Type") == "2" {
			list := atoi(get("ParentItemBonusListID"))
			t.bonusShares[list] = append(t.bonusShares[list], [2]int32{atoi(get("Value_0")), atoi(get("Value_1"))})
		}
	}); err != nil {
		fmt.Fprintln(os.Stderr, "random suffixes will be left off:", err)
	}
	t.randPropPoints = map[int32][3][5]float64{}
	_ = readCSV(filepath.Join(dir, "RandPropPoints.csv"), func(get func(string) string) {
		var budget [3][5]float64
		for q, column := range []string{"Good", "Superior", "Epic"} {
			for i := range 5 {
				budget[q][i], _ = strconv.ParseFloat(get(fmt.Sprintf("%s_%d", column, i)), 64)
			}
		}
		t.randPropPoints[atoi(get("ID"))] = budget
	})
	return t, nil
}

// budgetSlot is RandPropPoints' column for an item (tools/logcheck/wago.go).
func budgetSlot(item core.Item) (int, bool) {
	switch item.Type {
	case proto.ItemType_ItemTypeHead, proto.ItemType_ItemTypeChest, proto.ItemType_ItemTypeLegs:
		return 0, true
	case proto.ItemType_ItemTypeShoulder, proto.ItemType_ItemTypeWaist, proto.ItemType_ItemTypeFeet,
		proto.ItemType_ItemTypeHands, proto.ItemType_ItemTypeTrinket:
		return 1, true
	case proto.ItemType_ItemTypeNeck, proto.ItemType_ItemTypeWrist, proto.ItemType_ItemTypeFinger,
		proto.ItemType_ItemTypeBack:
		return 2, true
	case proto.ItemType_ItemTypeRanged:
		return 4, true
	case proto.ItemType_ItemTypeWeapon:
		switch {
		case item.HandType == proto.HandType_HandTypeTwoHand:
			return 0, true
		case item.WeaponType == proto.WeaponType_WeaponTypeShield || item.WeaponType == proto.WeaponType_WeaponTypeOffHand:
			return 2, true
		}
		return 3, true
	}
	return 0, false
}

// bonusStats is what an item's bonus lists (its random suffix) add, as tools/logcheck has it.
// ok is false when a list has stats we can't place.
func (t *clientTables) bonusStats(item core.Item, lists []int32) (out []statAdd, ok bool) {
	if t == nil {
		return nil, false
	}
	for _, list := range lists {
		shares := t.bonusShares[list]
		if len(shares) == 0 {
			continue
		}
		slot, hasSlot := budgetSlot(item)
		db := dbItems()[item.ID]
		budgets, hasLevel := t.randPropPoints[db.Ilvl]
		quality := int(db.Quality) - int(proto.ItemQuality_ItemQualityUncommon)
		if !hasSlot || !hasLevel || quality < 0 || quality > 2 {
			return nil, false
		}
		for _, share := range shares {
			stat, known := clientStats[share[0]]
			if !known {
				return nil, false
			}
			out = append(out, statAdd{stat, math.Floor(budgets[quality][slot]*float64(share[1])/10000 + 0.5)})
		}
	}
	return out, true
}

func (t *clientTables) enchantName(id int32) string {
	if t == nil {
		return "?"
	}
	if e, ok := t.enchants[id]; ok {
		return e.name
	}
	return "not in the client"
}

// The client's ItemModType and resistance school as sim stats (as tools/logcheck has them).
var (
	clientStats = map[int32]proto.Stat{
		0: proto.Stat_StatMana, 1: proto.Stat_StatHealth, 3: proto.Stat_StatAgility, 4: proto.Stat_StatStrength,
		5: proto.Stat_StatIntellect, 6: proto.Stat_StatSpirit, 7: proto.Stat_StatStamina, 38: proto.Stat_StatAttackPower,
		// Defense, as Forever's armor enchants give it ("Defense +$k1 and Stamina +$k2", 8719), and block value.
		12: proto.Stat_StatDefense, 48: proto.Stat_StatBlockValue,
		41: proto.Stat_StatHealingPower, 42: proto.Stat_StatSpellDamage, 43: proto.Stat_StatMP5, 45: proto.Stat_StatSpellPower,
		50: proto.Stat_StatBonusArmor, 51: proto.Stat_StatFireResistance, 52: proto.Stat_StatFrostResistance,
		54: proto.Stat_StatShadowResistance, 55: proto.Stat_StatNatureResistance, 56: proto.Stat_StatArcaneResistance,
		// A school's spell damage, as random suffixes like "of Shadow Wrath" give it.
		84: proto.Stat_StatHolyPower, 85: proto.Stat_StatFirePower, 86: proto.Stat_StatNaturePower,
		87: proto.Stat_StatFrostPower, 88: proto.Stat_StatShadowPower, 89: proto.Stat_StatArcanePower,
	}
	clientResistances = map[int32]proto.Stat{
		0: proto.Stat_StatBonusArmor, 2: proto.Stat_StatFireResistance, 3: proto.Stat_StatNatureResistance,
		4: proto.Stat_StatFrostResistance, 5: proto.Stat_StatShadowResistance, 6: proto.Stat_StatArcaneResistance,
	}
)

// statEnchant is an enchant the sim's database lacks, when all it does is add stats directly.
func (t *clientTables) statEnchant(id int32) (out [3]statAdd, name string, ok bool) {
	if t == nil {
		return out, "", false
	}
	e, found := t.enchants[id]
	if !found {
		return out, "", false
	}
	any := false
	for i, eff := range e.effects {
		var stat proto.Stat
		switch eff[0] {
		case 0:
			continue
		case 4:
			stat, found = clientResistances[eff[2]]
		case 5:
			stat, found = clientStats[eff[2]]
		default:
			found = false
		}
		if !found {
			return out, e.name, false
		}
		out[i] = statAdd{stat, float64(eff[1])}
		any = true
	}
	return out, e.name, any
}

// The temporary enchants we model, by the client's enchant ID. Imbue scrolls are found by their
// spell's name ("Imbue Spark" is ScrollOfImbueSpark).
var tempEnchants = map[int32]proto.WeaponImbue{
	2623: proto.WeaponImbue_MinorWizardOil, 2626: proto.WeaponImbue_LesserWizardOil, 2627: proto.WeaponImbue_WizardOil,
	2628: proto.WeaponImbue_BrilliantWizardOil, 2685: proto.WeaponImbue_BlessedWizardOil,
	2624: proto.WeaponImbue_MinorManaOil, 2625: proto.WeaponImbue_LesserManaOil, 2629: proto.WeaponImbue_BrilliantManaOil,
	483: proto.WeaponImbue_SolidSharpeningStone, 1643: proto.WeaponImbue_DenseSharpeningStone,
	2506: proto.WeaponImbue_ElementalSharpeningStone, 2684: proto.WeaponImbue_ConsecratedSharpeningStone,
	484: proto.WeaponImbue_SolidWeightstone, 1703: proto.WeaponImbue_DenseWeightstone,
	25: proto.WeaponImbue_ShadowOil, 26: proto.WeaponImbue_FrostOil,
	323: proto.WeaponImbue_InstantPoison, 324: proto.WeaponImbue_InstantPoison, 325: proto.WeaponImbue_InstantPoison,
	623: proto.WeaponImbue_InstantPoison, 624: proto.WeaponImbue_InstantPoison, 625: proto.WeaponImbue_InstantPoison,
	7: proto.WeaponImbue_DeadlyPoison, 8: proto.WeaponImbue_DeadlyPoison, 626: proto.WeaponImbue_DeadlyPoison,
	627: proto.WeaponImbue_DeadlyPoison, 2630: proto.WeaponImbue_DeadlyPoison,
	703: proto.WeaponImbue_WoundPoison, 704: proto.WeaponImbue_WoundPoison, 705: proto.WeaponImbue_WoundPoison, 706: proto.WeaponImbue_WoundPoison,
}

func (t *clientTables) imbue(id int32) (proto.WeaponImbue, bool) {
	if v, ok := tempEnchants[id]; ok {
		return v, true
	}
	if t == nil {
		return 0, false
	}
	for _, spell := range t.enchantSpells[id] {
		name := strings.TrimPrefix(t.spellNames[spell], "Imbue ")
		key := "ScrollOfImbue" + strings.ReplaceAll(name, " ", "")
		if v, ok := proto.WeaponImbue_value[key]; ok {
			return proto.WeaponImbue(v), true
		}
	}
	return 0, false
}

// dbEnchant is an enchant in assets/database/db.json, keyed there by its effect ID or (for the
// newer entries) the spell that applies it.
type dbEnchant struct {
	EffectID   int32            `json:"effectId"`
	SpellID    int32            `json:"spellId"`
	Type       proto.ItemType   `json:"type"`
	ExtraTypes []proto.ItemType `json:"extraTypes"`
}

// dbItem is an item's level and quality, which the sim's item table doesn't keep.
type dbItem struct {
	ID      int32 `json:"id"`
	Ilvl    int32 `json:"ilvl"`
	Quality int32 `json:"quality"`
}

var (
	dbOnce        sync.Once
	dbEnchantList []dbEnchant
	dbItemMap     map[int32]dbItem
)

func loadDB() {
	dbOnce.Do(func() {
		var db struct {
			Enchants []dbEnchant `json:"enchants"`
			Items    []dbItem    `json:"items"`
		}
		data, err := os.ReadFile("assets/database/db.json")
		if err == nil {
			err = json.Unmarshal(data, &db)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "reading assets/database/db.json:", err)
		}
		dbEnchantList = db.Enchants
		dbItemMap = map[int32]dbItem{}
		for _, it := range db.Items {
			dbItemMap[it.ID] = it
		}
	})
}

func dbEnchants() []dbEnchant   { loadDB(); return dbEnchantList }
func dbItems() map[int32]dbItem { loadDB(); return dbItemMap }

// findEnchant is tools/logcheck's: the enchant ID first, then each spell that applies it, keeping
// one that fits the item.
func (ctx *context) findEnchant(id int32, item core.Item) (int32, bool) {
	fits := func(e dbEnchant) bool { return e.Type == item.Type || slices.Contains(e.ExtraTypes, item.Type) }
	for _, e := range dbEnchants() {
		if e.EffectID == id && fits(e) {
			return id, true
		}
	}
	if ctx.client != nil {
		for _, spell := range ctx.client.enchantSpells[id] {
			for _, e := range dbEnchants() {
				if e.SpellID == spell && fits(e) {
					return e.EffectID, true
				}
			}
		}
	}
	return 0, false
}

// anySlotEnchant is the sim's enchant with that effect ID on another slot's item: Forever lets
// some go where Classic didn't (Agility +7, 1887, is a glove and boot enchant there and shows up
// on bracers). The effect's stats are the same.
func anySlotEnchant(id int32) (string, bool) {
	for _, e := range dbEnchants() {
		if e.EffectID == id {
			if _, ok := core.EnchantsByEffectID[id]; ok {
				return fmt.Sprintf("type %d", e.Type), true
			}
		}
	}
	return "", false
}
