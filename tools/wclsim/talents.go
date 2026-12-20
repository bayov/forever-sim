package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// parseTalents reads a record's talents_raw, which is whatever the log's combatantinfo had:
//
//   - a talent string like "0502052-555...-003": taken whole;
//   - three entries of points per tree ([{"id": 14}, {"id": 0}, {"id": 37}], as Warcraft Logs
//     gives for Classic): only enough to pick the preset, so the preset's talents stay;
//   - a list of learned talents with a spell ID (or name) and a rank: mapped onto the sim's
//     tree (ui/core/talents/trees) like tools/logcheck does with an export.
//
// It returns the talent string when the log has whole talents, the points per tree when it
// has at least those, and why it fell back otherwise.
func parseTalents(r *record, client *clientTables) (talents string, perTree *[3]int, note string) {
	raw := r.TalentsRaw
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil, "the log has no talents"
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		if regexp.MustCompile(`^[0-9]*(-[0-9]*){0,2}$`).MatchString(s) && talentPoints(s) > 0 {
			return strings.TrimRight(s, "-"), nil, ""
		}
		return "", nil, fmt.Sprintf("talents %q aren't a talent string", s)
	}
	var obj map[string]json.RawMessage
	if json.Unmarshal(raw, &obj) == nil {
		for _, k := range []string{"talentTree", "talents", "talentsString", "talent_string"} {
			if v, ok := obj[k]; ok && len(v) > 2 { // not [] or ""
				r2 := *r
				r2.TalentsRaw = v
				return parseTalents(&r2, client)
			}
		}
		return "", nil, "talents object with no talents in it"
	}
	var list []map[string]any
	if err := json.Unmarshal(raw, &list); err == nil && len(list) == 0 {
		return "", nil, "the log has no talents"
	} else if err != nil {
		var nums []float64
		if json.Unmarshal(raw, &nums) == nil && len(nums) == 3 {
			return "", &[3]int{int(nums[0]), int(nums[1]), int(nums[2])}, "the log has only points per tree"
		}
		return "", nil, "talents in a form we don't read"
	}
	num := func(m map[string]any, keys ...string) (int, bool) {
		for _, k := range keys {
			if v, ok := m[k].(float64); ok {
				return int(v), true
			}
		}
		return 0, false
	}
	// Points per tree: three entries with only a small id each.
	if len(list) == 3 {
		var pts [3]int
		ok := true
		for i, e := range list {
			_, hasRank := num(e, "rank", "points")
			id, hasID := num(e, "id")
			if hasRank || !hasID || id > 71 {
				ok = false
				break
			}
			pts[i] = id
		}
		if ok {
			return "", &pts, "the log has only points per tree"
		}
	}
	// Learned talents.
	trees, err := loadTrees(r.Class)
	if err != nil {
		return "", nil, err.Error()
	}
	digits := make([][]byte, len(trees))
	bySpell := map[int][2]int{}
	byName := map[string][2]int{}
	for t, tree := range trees {
		digits[t] = []byte(strings.Repeat("0", len(tree.Talents)))
		for i, tal := range tree.Talents {
			byName[strings.ToLower(tal.Name)] = [2]int{t, i}
			for rank, id := range tal.SpellIDs {
				bySpell[id] = [2]int{t, i}
				_ = rank
			}
		}
	}
	points, unknown := 0, 0
	for _, e := range list {
		rank, hasRank := num(e, "rank", "points")
		at, found := [2]int{}, false
		if id, ok := num(e, "spellID", "spellId", "spell", "id"); ok {
			at, found = bySpell[id]
			// A Forever log's talentTree: a TraitNodeEntry ID, whose definition has the spell.
			if _, isNode := e["nodeID"]; (isNode || !found) && client != nil {
				if spell, ok := client.traitSpell[int32(id)]; ok && spell != 0 {
					at, found = bySpell[int(spell)]
				}
			}
			if found && !hasRank {
				// A spell ID per rank: the rank is its place in the talent's list.
				for i, sid := range trees[at[0]].Talents[at[1]].SpellIDs {
					if sid == id {
						rank = i + 1
					}
				}
			}
		}
		if !found {
			if name, ok := e["name"].(string); ok {
				at, found = byName[strings.ToLower(name)]
			}
		}
		if !found || rank <= 0 || rank > 9 {
			unknown++
			continue
		}
		if cur := int(digits[at[0]][at[1]] - '0'); rank > cur {
			digits[at[0]][at[1]] = byte('0' + rank)
			points += rank - cur
		}
	}
	if points < 40 {
		return "", nil, fmt.Sprintf("only %d talent points mapped onto the sim's tree (%d entries unknown)", points, unknown)
	}
	parts := make([]string, len(digits))
	for i, d := range digits {
		parts[i] = strings.TrimRight(string(d), "0")
	}
	return strings.TrimRight(strings.Join(parts, "-"), "-"), nil, ""
}

type talentTree struct {
	Talents []struct {
		Name     string `json:"name"`
		SpellIDs []int  `json:"spellIds"`
	} `json:"talents"`
}

func loadTrees(class string) ([]talentTree, error) {
	data, err := os.ReadFile(filepath.Join("ui/core/talents/trees", strings.ToLower(class)+".json"))
	if err != nil {
		return nil, err
	}
	var trees []talentTree
	return trees, json.Unmarshal(data, &trees)
}
