package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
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
// has at least those, and why it fell back otherwise, and the names of the log's talents that
// aren't in the sim's tree.
func parseTalents(r *record, client *clientTables) (talents string, perTree *[3]int, note string, unmapped []string) {
	raw := r.TalentsRaw
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil, "the log has no talents", nil
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		if regexp.MustCompile(`^[0-9]*(-[0-9]*){0,2}$`).MatchString(s) && talentPoints(s) > 0 {
			return strings.TrimRight(s, "-"), nil, "", nil
		}
		return "", nil, fmt.Sprintf("talents %q aren't a talent string", s), nil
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
		return "", nil, "talents object with no talents in it", nil
	}
	var list []map[string]any
	if err := json.Unmarshal(raw, &list); err == nil && len(list) == 0 {
		return "", nil, "the log has no talents", nil
	} else if err != nil {
		var nums []float64
		if json.Unmarshal(raw, &nums) == nil && len(nums) == 3 {
			return "", &[3]int{int(nums[0]), int(nums[1]), int(nums[2])}, "the log has only points per tree", nil
		}
		return "", nil, "talents in a form we don't read", nil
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
			return "", &pts, "the log has only points per tree", nil
		}
	}
	// Learned talents.
	trees, err := loadTrees(r.Class)
	if err != nil {
		return "", nil, err.Error(), nil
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
	var unknownNames []string
	for _, e := range list {
		rank, hasRank := num(e, "rank", "points")
		at, found := [2]int{}, false
		name, _ := e["name"].(string)
		if id, ok := num(e, "spellID", "spellId", "spell", "id"); ok {
			at, found = bySpell[id]
			// A Forever log's talentTree: a TraitNodeEntry ID, whose definition names the talent
			// and has its spell. The name comes first, since our trees' spell IDs aren't all the
			// client's: Mutilate's (1310707) is a rank a hotfix deleted, Venom's (1310703) is now
			// its aura, and Dirty Tricks' were Dirty Deeds' 14082 and 14083, so Dirty Deeds' points
			// went to Dirty Tricks.
			if _, isNode := e["nodeID"]; (isNode || !found) && client != nil {
				if isNode {
					found = false // a TraitNodeEntry ID, not a spell
				}
				if n, ok := client.traitName[int32(id)]; ok {
					name = n
					at, found = byName[strings.ToLower(n)]
				}
				if spell, ok := client.traitSpell[int32(id)]; !found && ok && spell != 0 {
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
		if !found && name != "" {
			at, found = byName[strings.ToLower(name)]
		}
		if !found {
			if name == "" {
				name = fmt.Sprint(e["id"])
			}
			unknownNames = append(unknownNames, name)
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
		return "", nil, fmt.Sprintf("only %d talent points mapped onto the sim's tree (%d entries unknown)", points, unknown), unknownNames
	}
	parts := make([]string, len(digits))
	for i, d := range digits {
		parts[i] = strings.TrimRight(string(d), "0")
	}
	return strings.TrimRight(strings.Join(parts, "-"), "-"), nil, "", unknownNames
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

// activeTalents are the class's talents that teach an ability (the client trees'
// tools/forever_talents/client, `passive: false`), as positions in the sim's tree. A build is
// mostly these: a Mutilate rogue simmed on a preset whose rotation never casts Mutilate is no
// comparison, however near its points per tree are.
var activeTalents = func() func(class string) map[[2]int]string {
	var mu sync.Mutex
	cache := map[string]map[[2]int]string{}
	return func(class string) map[[2]int]string {
		mu.Lock()
		defer mu.Unlock()
		class = strings.ToLower(class)
		if m, ok := cache[class]; ok {
			return m
		}
		m := map[[2]int]string{}
		cache[class] = m
		trees, err := loadTrees(class)
		if err != nil {
			return m
		}
		data, err := os.ReadFile(filepath.Join("tools/forever_talents/client", class+".json"))
		if err != nil {
			return m
		}
		var client struct {
			Trees []struct {
				Talents []struct {
					Name    string `json:"name"`
					Passive *bool  `json:"passive"`
				} `json:"talents"`
			} `json:"trees"`
		}
		if json.Unmarshal(data, &client) != nil {
			return m
		}
		active := map[string]bool{}
		for _, tr := range client.Trees {
			for _, t := range tr.Talents {
				if t.Passive != nil && !*t.Passive {
					active[strings.ToLower(t.Name)] = true
				}
			}
		}
		for ti, tree := range trees {
			for i, t := range tree.Talents {
				if active[strings.ToLower(t.Name)] {
					m[[2]int{ti, i}] = t.Name
				}
			}
		}
		return m
	}
}()

// hasTalent says whether a talent string has a point in the talent at a tree position.
func hasTalent(talents string, at [2]int) bool {
	parts := strings.Split(talents, "-")
	return at[0] < len(parts) && at[1] < len(parts[at[0]]) && parts[at[0]][at[1]] != '0'
}

// activesMissing lists the log's active talents that a preset's talents don't take.
func activesMissing(class, logTalents, presetTalents string) []string {
	var out []string
	for at, name := range activeTalents(class) {
		if hasTalent(logTalents, at) && !hasTalent(presetTalents, at) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}
