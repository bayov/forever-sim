package core

import "sync"

// Spell rank families. A rotation written at level 60 names the top rank of each ability,
// and a lower level character knows a lower rank under another spell ID. A class registers
// every rank of an ability as one family, and an APL lookup that misses by exact ID then
// takes whichever rank of that family the unit knows.

var spellRankFamilies = map[int32]int32{}

// The top rank of each family, by the family's first ID.
var spellRankTops = map[int32]int32{}

// Every character registers its ranks as it is built, and sims build characters in
// parallel, so the registry is locked. Lookups happen when a rotation is built.
var spellRankMutex sync.RWMutex

// RegisterSpellRanks marks the spell IDs as ranks of one ability.
func RegisterSpellRanks(spellIDs ...int32) {
	if len(spellIDs) == 0 {
		return
	}
	spellRankMutex.Lock()
	defer spellRankMutex.Unlock()
	head := spellIDs[0]
	for _, id := range spellIDs {
		if existing, ok := spellRankFamilies[id]; ok {
			head = existing
			break
		}
	}
	for _, id := range spellIDs {
		spellRankFamilies[id] = head
	}
	// The class tables list ranks from the lowest to the highest.
	spellRankTops[head] = spellIDs[len(spellIDs)-1]
}

// TopRankID is the spell ID of the highest rank of the ability, 0 when it has no ranks.
//
// A rotation that names it casts the highest rank the character knows, whatever its level
// (getSpellByRankFamily). That's how a rotation asks for the highest rank, where naming a
// lower rank the character knows casts that rank, to downrank on purpose.
func TopRankID(spellID int32) int32 {
	spellRankMutex.RLock()
	defer spellRankMutex.RUnlock()
	if head, ok := spellRankFamilies[spellID]; ok {
		return spellRankTops[head]
	}
	return 0
}

// SameRankFamily is true when both IDs are ranks of the same ability.
func SameRankFamily(a, b int32) bool {
	if a == b {
		return true
	}
	spellRankMutex.RLock()
	defer spellRankMutex.RUnlock()
	fa, ok := spellRankFamilies[a]
	fb, ok2 := spellRankFamilies[b]
	return ok && ok2 && fa == fb
}

// The unit's spell from the same rank family as the action, when the exact ID is unknown.
// A class that registers every rank it has learned (shaman) gets the highest one.
func (unit *Unit) getSpellByRankFamily(actionID ActionID) *Spell {
	if actionID.SpellID == 0 {
		return nil
	}
	var best *Spell
	for _, spell := range unit.Spellbook {
		if spell.ActionID.Tag == actionID.Tag && SameRankFamily(spell.ActionID.SpellID, actionID.SpellID) {
			if best == nil || spell.Rank > best.Rank {
				best = spell
			}
		}
	}
	return best
}

func (at *auraTracker) getAuraByRankFamily(actionID ActionID) *Aura {
	if actionID.SpellID == 0 {
		return nil
	}
	var best *Aura
	for _, aura := range at.auras {
		if aura.ActionID.Tag == actionID.Tag && SameRankFamily(aura.ActionID.SpellID, actionID.SpellID) {
			if best == nil || aura.ActionID.SpellID > best.ActionID.SpellID {
				best = aura
			}
		}
	}
	return best
}

// getAuraByRankFamilyFor is getAuraByRankFamily among the auras owner made or nobody made.
func (at *auraTracker) getAuraByRankFamilyFor(actionID ActionID, owner *Unit) *Aura {
	if actionID.SpellID == 0 {
		return nil
	}
	var best *Aura
	for _, aura := range at.auras {
		if aura.Owner != nil && aura.Owner != owner {
			continue
		}
		if aura.ActionID.Tag == actionID.Tag && SameRankFamily(aura.ActionID.SpellID, actionID.SpellID) {
			if best == nil || aura.ActionID.SpellID > best.ActionID.SpellID {
				best = aura
			}
		}
	}
	return best
}

// RankScaling is how a vanilla spell rank grows with the character's level. A rank is
// PerLevel weaker for every level the character is below MaxLevel, down to the level the
// trainer teaches it at. A zero MaxLevel means the rank does not scale.
type RankScaling struct {
	MaxLevel int32
	PerLevel float64
}

// At is the rank's value at the character's level, from the value the rank has at its
// MaxLevel (which is what its tooltip shows at 60, and what the class tables hold).
func (s RankScaling) At(maxValue float64, level int32) float64 {
	if s.MaxLevel == 0 || level >= s.MaxLevel {
		return maxValue
	}
	return maxValue - s.PerLevel*float64(s.MaxLevel-level)
}

// HighestRankAt is the highest rank whose learn level the character has reached, from a
// table indexed by rank with a zero entry first. Zero when no rank is known yet.
func HighestRankAt[L int | int32](level int32, learnLevels []L) int {
	rank := 0
	for r := 1; r < len(learnLevels); r++ {
		if int32(learnLevels[r]) <= level {
			rank = r
		}
	}
	return rank
}

func untrainedSpells(ids []int32) map[int32]bool {
	if len(ids) == 0 {
		return nil
	}
	untrained := make(map[int32]bool, len(ids))
	for _, id := range ids {
		untrained[id] = true
	}
	return untrained
}

// The heal ranks that only Ahn'Qiraj books teach, which no sim under Forever knows
// (Environment.IncludeAQRanks, standards 8a). Client 1.60.1.70338 has the books (tier 1) and no
// trainer teaches the ranks; their only source in our inputs is AtlasLoot Forever v1.6.5's Ruins
// of Ahn'Qiraj (zone 3429) "Class books" drop, a raid Forever hasn't opened. Wowhead's Forever
// items, foreverchanges loot and the items seen in game have none of them, and 177 healer kills
// on Warcraft Logs cast none of these ranks. Each rank's book is in its comment.
var aqBookRanks = map[int32]bool{
	25292: true, // Holy Light 9, Libram: Holy Light IX (21290)
	25314: true, // Greater Heal 5, Codex of Greater Heal V (21284)
	25315: true, // Renew 10, Codex of Renew X (21285)
	25316: true, // Prayer of Healing 5, Codex of Prayer of Healing V (21287)
	25297: true, // Healing Touch 11, Book of Healing Touch XI (21294)
	25299: true, // Rejuvenation 11, Book of Rejuvenation XI (21296)
	25357: true, // Healing Wave 10, Tablet of Healing Wave X (21291)
}

// KnowsRank is whether the character knows a spell rank: its level has reached the rank's,
// it isn't one we left untrained (Player.untrained_spells), and it isn't an Ahn'Qiraj book
// rank the ruleset leaves out (aqBookRanks).
func (character *Character) KnowsRank(spellID int32, learnLevel int32) bool {
	if aqBookRanks[spellID] && character.Env != nil && !character.Env.IncludeAQRanks() {
		return false
	}
	return learnLevel <= character.Level && !character.untrained[spellID]
}

// HighestKnownRank is the highest rank the character knows (KnowsRank), from a table of learn
// levels and one of spell IDs by rank, with rank 0 unused in both. 0 when it knows none.
func HighestKnownRank[L int | int32](character *Character, learnLevels []L, spellIDs []int32) int {
	rank := 0
	for r := 1; r < len(learnLevels); r++ {
		if character.KnowsRank(spellIDs[r], int32(learnLevels[r])) {
			rank = r
		}
	}
	return rank
}
