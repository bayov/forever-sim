package database

import (
	"encoding/csv"
	"io"
	"log"
	"strconv"
	"strings"

	"github.com/wowsims/classic/sim/core/proto"
)

const (
	itemIDHeader  = "ID"
	flags1Header  = "Flags_1"
	itemSetHeader = "ItemSet"
	// The weapon's damage school, in the game files' order (DamageTypeSchool).
	damageTypeHeader = "DamageType"
	// The classes that can wear the item, as a class mask (-1 for all).
	allowableClassHeader = "AllowableClass"
	// The item's ItemLimitCategory: a character wears at most one item of a category.
	// Classic's file has it, and the Forever client file since 2026-12-10 (itemsparse.py).
	limitCategoryHeader = "LimitCategory"
	maxCountHeader      = "MaxCount"
	flags0Header        = "Flags_0"

	flag1AllianceOnly = 0x6002
	flag1HordeOnly    = 0x6001
)

type WagoDbItem struct {
	FactionRestriction proto.UIItem_FactionRestriction
	ItemSetID          int32
	// Only an item with an ItemSparse row has a damage type.
	DamageType    int
	HasDamageType bool
	// The ItemSparse class mask, 0 when the row has none.
	ClassMask int
	// The ItemSparse LimitCategory, 0 when the item has none.
	LimitCategory int32
	// Whether a character can wear only one copy: "Unique" (MaxCount 1) or "Unique-Equipped"
	// (a Flags_0 bit). Only an item with an ItemSparse row says.
	Unique    bool
	HasUnique bool
}

// ItemSparse's Flags_0 bit for "Unique-Equipped".
const flag0UniqueEquipped = 0x80000

// parseUnique reads the MaxCount and Flags_0 cells, which are blank for an item only the
// ItemSet table lists.
func parseUnique(item *WagoDbItem, header map[string]int, row []string) {
	maxCountCol, ok1 := header[maxCountHeader]
	flags0Col, ok2 := header[flags0Header]
	if !ok1 || !ok2 || row[maxCountCol] == "" || row[flags0Col] == "" {
		return
	}
	maxCount, err := strconv.Atoi(row[maxCountCol])
	if err != nil {
		log.Fatalf("Cannot parse MaxCount from row %v: %v", row, err)
	}
	flags0, err := strconv.ParseInt(row[flags0Col], 10, 64)
	if err != nil {
		log.Fatalf("Cannot parse Flags_0 from row %v: %v", row, err)
	}
	item.Unique = maxCount == 1 || flags0&flag0UniqueEquipped != 0
	item.HasUnique = true
}

// The class bits of the nine classes Classic has. A mask with all of them limits nothing.
const allClassesMask = int(ClassMaskWarrior | ClassMaskPaladin | ClassMaskHunter | ClassMaskRogue | ClassMaskPriest |
	ClassMaskShaman | ClassMaskMage | ClassMaskWarlock | ClassMaskDruid)

// ClassAllowlist is the item's class limit from its ItemSparse class mask, or nil when the
// mask lets every class wear it (-1, 0 or a mask with all nine).
func (item WagoDbItem) ClassAllowlist() []proto.Class {
	if item.ClassMask <= 0 || item.ClassMask&allClassesMask == allClassesMask {
		return nil
	}
	return WowheadItem{ClassMask: uint16(item.ClassMask & allClassesMask)}.getClassRestriction()
}

// parseClassMask reads an AllowableClass cell, which is blank for an item only the ItemSet
// table lists.
func parseClassMask(item *WagoDbItem, cell string, row []string) {
	if cell == "" {
		return
	}
	mask, err := strconv.Atoi(cell)
	if err != nil {
		log.Fatalf("Cannot parse AllowableClass from row %v: %v", row, err)
	}
	item.ClassMask = mask
}

// ItemSparse's DamageType numbers the schools 0 physical, 1 holy, 2 fire, 3 nature, 4 frost,
// 5 shadow and 6 arcane, an order the proto enum doesn't share. Wowhead's dmgtype1 uses the same
// numbers.
var damageTypeSchools = [...]proto.SpellSchool{
	proto.SpellSchool_SpellSchoolPhysical,
	proto.SpellSchool_SpellSchoolHoly,
	proto.SpellSchool_SpellSchoolFire,
	proto.SpellSchool_SpellSchoolNature,
	proto.SpellSchool_SpellSchoolFrost,
	proto.SpellSchool_SpellSchoolShadow,
	proto.SpellSchool_SpellSchoolArcane,
}

func DamageTypeSchool(damageType int) proto.SpellSchool {
	if damageType < 0 || damageType >= len(damageTypeSchools) {
		return proto.SpellSchool_SpellSchoolPhysical
	}
	return damageTypeSchools[damageType]
}

// parseDamageType reads a DamageType cell, which is blank for an item only the ItemSet table lists.
func parseDamageType(item *WagoDbItem, cell string, row []string) {
	if cell == "" {
		return
	}
	damageType, err := strconv.Atoi(cell)
	if err != nil {
		log.Fatalf("Cannot parse DamageType from row %v: %v", row, err)
	}
	item.DamageType = damageType
	item.HasDamageType = true
}

func flags1ToFactionRestriction(flags1 int) proto.UIItem_FactionRestriction {
	switch flags1 {
	case flag1AllianceOnly:
		return proto.UIItem_FACTION_RESTRICTION_ALLIANCE_ONLY
	case flag1HordeOnly:
		return proto.UIItem_FACTION_RESTRICTION_HORDE_ONLY
	default:
		return proto.UIItem_FACTION_RESTRICTION_UNSPECIFIED
	}
}

func ParseWagoDB(dbContents string) map[int32]WagoDbItem {
	r := csv.NewReader(strings.NewReader(dbContents))
	rawHeaders, err := r.Read()
	if err != nil {
		log.Fatalf("Cannot read wago csv header row: %v", err)
	}

	headerMap := map[string]int{}
	for i, name := range rawHeaders {
		headerMap[name] = i
	}

	if _, ok := headerMap[itemIDHeader]; !ok {
		log.Fatalf("The wago csv does not have an ID header column. All columns: %#v", headerMap)
	}
	if _, ok := headerMap[flags1Header]; !ok {
		log.Fatalf("The wago csv does not have a Flags_1 header column. All columns: %#v", headerMap)
	}
	if _, ok := headerMap[itemSetHeader]; !ok {
		log.Fatalf("The wago csv does not have a ItemSet header column. All columns: %#v", headerMap)
	}
	if _, ok := headerMap[damageTypeHeader]; !ok {
		log.Fatalf("The wago csv does not have a DamageType header column. All columns: %#v", headerMap)
	}
	if _, ok := headerMap[allowableClassHeader]; !ok {
		log.Fatalf("The wago csv does not have an AllowableClass header column. All columns: %#v", headerMap)
	}

	result := map[int32]WagoDbItem{}
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("Cannot read wago csv row: %v", err)
		}

		itemID, err := strconv.Atoi(row[headerMap[itemIDHeader]])
		if err != nil {
			log.Fatalf("Cannot parse ItemID from row %v: %v", row, err)
		}

		flags1, err := strconv.Atoi(row[headerMap[flags1Header]])
		if err != nil {
			log.Fatalf("Cannot parse Flags_1 from row %v: %v", row, err)
		}

		itemSet, err := strconv.Atoi(row[headerMap[itemSetHeader]])
		if err != nil {
			log.Fatalf("Cannot parse ItemSet from row %v: %v", row, err)
		}

		item := WagoDbItem{
			FactionRestriction: flags1ToFactionRestriction(flags1),
			ItemSetID:          int32(itemSet),
		}
		parseDamageType(&item, row[headerMap[damageTypeHeader]], row)
		parseClassMask(&item, row[headerMap[allowableClassHeader]], row)
		if col, ok := headerMap[limitCategoryHeader]; ok && row[col] != "" {
			category, err := strconv.Atoi(row[col])
			if err != nil {
				log.Fatalf("Cannot parse LimitCategory from row %v: %v", row, err)
			}
			item.LimitCategory = int32(category)
		}
		parseUnique(&item, headerMap, row)
		result[int32(itemID)] = item
	}

	return result
}

// OverlayForeverClientItems lays the Forever client's item facts over Classic's.
//
// wagoItems is Classic 1.15.3's ItemSparse (wago_db2_items.csv), and contents is
// forever_client_items.csv from tools/sources/itemsparse.py. An item in the Forever file
// takes its set from there, and its faction, damage type and class mask too when the file
// has its ItemSparse row (those columns are blank for an item only the ItemSet table lists).
// Every other item keeps Classic's, because the Forever ItemSparse on wago.tools lacks most
// Classic items.
func OverlayForeverClientItems(wagoItems map[int32]WagoDbItem, contents string) {
	r := csv.NewReader(strings.NewReader(contents))
	header, err := r.Read()
	if err != nil {
		log.Fatalf("Cannot read forever_client_items.csv header row: %v", err)
	}
	col := map[string]int{}
	for i, name := range header {
		col[name] = i
	}
	for _, name := range []string{itemIDHeader, flags1Header, itemSetHeader, damageTypeHeader, allowableClassHeader} {
		if _, ok := col[name]; !ok {
			log.Fatalf("forever_client_items.csv has no %s column. All columns: %#v", name, header)
		}
	}
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("Cannot read forever_client_items.csv row: %v", err)
		}
		itemID, err := strconv.Atoi(row[col[itemIDHeader]])
		if err != nil {
			log.Fatalf("Cannot parse ID from row %v: %v", row, err)
		}
		item := wagoItems[int32(itemID)]
		if flags := row[col[flags1Header]]; flags != "" {
			flags1, err := strconv.Atoi(flags)
			if err != nil {
				log.Fatalf("Cannot parse Flags_1 from row %v: %v", row, err)
			}
			item.FactionRestriction = flags1ToFactionRestriction(flags1)
		}
		itemSet, err := strconv.Atoi(row[col[itemSetHeader]])
		if err != nil {
			log.Fatalf("Cannot parse ItemSet from row %v: %v", row, err)
		}
		item.ItemSetID = int32(itemSet)
		parseDamageType(&item, row[col[damageTypeHeader]], row)
		parseClassMask(&item, row[col[allowableClassHeader]], row)
		// The Forever client's unique-equip category, when the file has the column (itemsparse.py
		// since 2026-12-10) and the item's ItemSparse row.
		if i, ok := col[limitCategoryHeader]; ok && row[i] != "" {
			category, err := strconv.Atoi(row[i])
			if err != nil {
				log.Fatalf("Cannot parse LimitCategory from row %v: %v", row, err)
			}
			item.LimitCategory = int32(category)
		}
		parseUnique(&item, col, row)
		wagoItems[int32(itemID)] = item
	}
}
