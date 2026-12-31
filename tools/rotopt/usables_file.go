package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

// The usables file (docs/usables.md): what each trinket and consumable is worth, measured once a
// spec in numbers that hold for any fight length and enemy count, and the formula that turns them
// into a score. BayovCore reads the file and has the same formula in Lua.

type usablesFile struct {
	Spec   string  `json:"spec"`
	List   string  `json:"list"`
	Made   string  `json:"made"`
	Sim    string  `json:"sim"`
	Client string  `json:"client"`
	DPS    float64 `json:"dps"`
	// Inputs is the fingerprint of everything the numbers depend on
	// (tools/dps_report/stale.mjs --usables).
	Inputs json.RawMessage         `json:"inputs,omitempty"`
	Items  map[string]*usablesItem `json:"items"`
}

type usablesItem struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	// Passive is the DPS of its effects with the use never pressed, without its plain stats.
	Passive float64 `json:"passive"`
	// PassiveHits is "all" when Passive is on each enemy near it, up to PassiveCap of them, and left
	// out when it's the same against any number.
	PassiveHits usesHits             `json:"passiveHits,omitempty"`
	PassiveCap  int                  `json:"passiveCap,omitempty"`
	Note        string               `json:"note,omitempty"`
	Use         *usablesUse          `json:"use,omitempty"`
	Conditional []usablesConditional `json:"conditional,omitempty"`
	SE          usablesSE            `json:"se"`
}

type usablesUse struct {
	CD      float64 `json:"cd"`
	Group   string  `json:"group,omitempty"`
	GroupCD float64 `json:"groupCd,omitempty"`
	Secs    float64 `json:"secs"`
	// Delay is how long after the press the damage comes, all at once (the land mine's fuse). A use
	// too late for it does nothing, so it isn't pressed.
	Delay  float64 `json:"delay,omitempty"`
	Damage float64 `json:"damage"`
	// First is the first use's damage, when it differs from the later ones' beyond noise.
	First  *float64 `json:"first,omitempty"`
	Hits   usesHits `json:"hits"`
	Cap    int      `json:"cap,omitempty"`
	Radius float64  `json:"radius,omitempty"`
	Cost   float64  `json:"cost,omitempty"`
	Health float64  `json:"health,omitempty"`
	Stat   string   `json:"stat,omitempty"`
	Amount float64  `json:"amount,omitempty"`
	Note   string   `json:"note,omitempty"`
}

// usablesConditional is the values that replace the item's own with a condition met.
type usablesConditional struct {
	Label   string   `json:"label"`
	Passive float64  `json:"passive"`
	Damage  *float64 `json:"damage,omitempty"`
	First   *float64 `json:"first,omitempty"`
}

type usablesSE struct {
	Damage  float64 `json:"damage,omitempty"`
	First   float64 `json:"first,omitempty"`
	Cost    float64 `json:"cost,omitempty"`
	Passive float64 `json:"passive"`
}

// usesHits is 1 for a use that works on one enemy, or "all" (hitsAll in Go).
type usesHits bool

const hitsAll usesHits = true

func (h usesHits) MarshalJSON() ([]byte, error) {
	if h == hitsAll {
		return []byte(`"all"`), nil
	}
	return []byte("1"), nil
}

func (h *usesHits) UnmarshalJSON(data []byte) error {
	*h = string(data) == `"all"`
	return nil
}

// useCount is how many times a use goes off in a fight of T seconds when it's ready r seconds after
// the pull. It's a whole number (user ruling, 2026-12-30): a 5 min use goes off once in 300 seconds
// and twice in 301.
func useCount(T, r, cd float64) int {
	if r >= T {
		return 0
	}
	if cd <= 0 {
		return 1
	}
	return int(math.Ceil((T - r) / cd))
}

// useClip is the share of use i (from 0) that fits before the fight ends.
func useClip(T, r, cd, secs float64, i int) float64 {
	if secs <= 0 {
		return 1
	}
	return min(1, (T-r-float64(i)*cd)/secs)
}

// enemies is how many enemies' worth of damage a use does against n of them.
func (u *usablesUse) enemies(n int) float64 { return enemiesHit(u.Hits, u.Cap, n) }

// passiveOn is the DPS of the item's passive against n enemies.
func (it *usablesItem) passiveOn(n int) float64 {
	return it.Passive * enemiesHit(it.PassiveHits, it.PassiveCap, n)
}

func enemiesHit(hits usesHits, limit, n int) float64 {
	if hits != hitsAll {
		return 1
	}
	if limit > 0 {
		n = min(n, limit)
	}
	return float64(n)
}

// keyOf is an item's key in the file.
func keyOf(id int32) string { return strconv.Itoa(int(id)) }

func readUsables(path string) (*usablesFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	f := &usablesFile{}
	if err := json.Unmarshal(data, f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return f, nil
}

// ids is the file's items in ID order.
func (f *usablesFile) ids() []int32 {
	var ids []int32
	for key := range f.Items {
		var id int32
		fmt.Sscan(key, &id)
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// write writes the file with one item a line in ID order, so a diff of two runs reads item by item.
func (f *usablesFile) write(path string) error {
	head := *f
	head.Items = nil
	data, err := json.MarshalIndent(head, "", " ")
	if err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString(strings.TrimSuffix(string(data), "null\n}"))
	b.WriteString("{")
	for i, id := range f.ids() {
		line, err := json.Marshal(f.Items[keyOf(id)])
		if err != nil {
			return err
		}
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, "\n  \"%d\": %s", id, line)
	}
	b.WriteString("\n }\n}\n")
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// keepOld puts the last file's numbers back where a new measure differs from them by less than its
// noise, so a rerun doesn't shuffle items that didn't change. A use's damage, first use and cost
// are measured together (more damage with more cost is the same item), so they stay or go together.
// Facts (cooldown, group, reach) are always the new ones, and when they changed so are the numbers.
func (it *usablesItem) keepOld(old *usablesItem) {
	if old == nil {
		return
	}
	near := func(a, b, seA, seB float64) bool { return math.Abs(a-b) <= 2*math.Hypot(seA, seB) }
	kept := true
	if it.PassiveHits == old.PassiveHits && near(it.Passive, old.Passive, it.SE.Passive, old.SE.Passive) {
		it.Passive, it.SE.Passive = old.Passive, old.SE.Passive
	} else {
		kept = false
	}
	if u, o := it.Use, old.Use; u != nil && o != nil {
		value := func(p *float64, or float64) float64 {
			if p != nil {
				return *p
			}
			return or
		}
		same := u.CD == o.CD && u.Secs == o.Secs && u.Delay == o.Delay && u.Hits == o.Hits && u.Cap == o.Cap && u.Stat == o.Stat && u.Amount == o.Amount
		if same && near(u.Damage, o.Damage, it.SE.Damage, old.SE.Damage) && near(u.Cost, o.Cost, it.SE.Cost, old.SE.Cost) &&
			near(value(u.First, u.Damage), value(o.First, o.Damage), max(it.SE.First, it.SE.Damage), max(old.SE.First, old.SE.Damage)) {
			u.Damage, u.First, u.Cost = o.Damage, o.First, o.Cost
			it.SE.Damage, it.SE.First, it.SE.Cost = old.SE.Damage, old.SE.First, old.SE.Cost
		} else {
			kept = false
		}
	} else if (u == nil) != (o == nil) {
		kept = false
	}
	// A condition's values are the item's own times what the condition does, so they stay with it.
	if kept && len(it.Conditional) == len(old.Conditional) {
		for i := range it.Conditional {
			c, o := &it.Conditional[i], old.Conditional[i]
			if c.Label != o.Label || (c.Damage == nil) != (o.Damage == nil) || !near(c.Passive, o.Passive, it.SE.Passive, old.SE.Passive) ||
				(c.Damage != nil && !near(*c.Damage, *o.Damage, it.SE.Damage, old.SE.Damage)) {
				return
			}
		}
		it.Conditional = old.Conditional
	}
}
