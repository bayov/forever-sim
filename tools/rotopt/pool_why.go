package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"slices"
	"strconv"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// Why the gear search of a spec does or doesn't consider an item (tools/rotopt/online_bis.py, which
// compares online BiS lists with ours). It reads the search's own rules, so a list's pool and the
// reasons here can't disagree: loadGearPool's (gearWhys), the faction check, the weapon setup and
// the item pool.
var (
	gearPoolWhy    = flag.String("gear-pool-why", "", "gear search dry run: the item IDs -gear-pool-why-out explains, comma separated")
	gearPoolWhyOut = flag.String("gear-pool-why-out", "", "gear search dry run: write why each -gear-pool-why item is or isn't a candidate to this JSON file, then stop")
)

// whyRow is what we know of one item for one spec's search.
type whyRow struct {
	ID   int32  `json:"id"`
	Name string `json:"name,omitempty"`
	// InDB is whether our item database has it. Without it the sim can't wear it.
	InDB bool `json:"inDB"`
	// Slots is the gear slots the class can wear it in (gearSlotNames), whatever the rules below say.
	Slots []string `json:"slots"`
	// InPool is whether the search considers it, with every rule applied.
	InPool bool `json:"inPool"`
	// PoolSlots is the slots the search considers it in: a sword stays an off hand candidate when
	// -gear-mh-types wants a dagger in the main hand.
	PoolSlots []string `json:"poolSlots"`
	// Reasons is every rule that leaves it out, none when it's a candidate.
	Reasons []gearWhy `json:"reasons"`
	// Once marks an item a character can only hold one of (heldOnce).
	Once bool `json:"once,omitempty"`
	// Suffixes is its random suffix rolls worth a sim (bestRolls).
	Suffixes []int32 `json:"suffixes,omitempty"`
	// Effect says what the sim may lack of it: "not modelled: Use", or "no tooltip" when the sim
	// has no effect for it and we have no tooltip to check that against.
	Effect string `json:"effect,omitempty"`
	// Hidden is "classic" or "partial" when Forever hides its real stats.
	Hidden string `json:"hidden,omitempty"`
}

// writePoolWhy explains each item of ids for the search's pool, whose weapon setup is weapons.
func writePoolWhy(path string, ids []int32, pool [][]gearOption, factions *factionCheck, player *proto.Player, weapons string) error {
	tooltips, err := readTooltips(*itemTooltips)
	if err != nil {
		return err
	}
	content := map[int32]contentEntry{}
	if *gearContent != "" {
		if content, err = readContent(*gearContent); err != nil {
			return err
		}
	}
	rows, excluded := map[int32]poolRow{}, map[int32]poolExcluded{}
	if *gearPoolPath != "" {
		data, err := os.ReadFile(*gearPoolPath)
		if err != nil {
			return err
		}
		var file itemPoolFile
		if err := json.Unmarshal(data, &file); err != nil {
			return fmt.Errorf("%s: %w", *gearPoolPath, err)
		}
		for _, r := range file.Items {
			rows[r.ID] = r
		}
		for _, r := range file.Excluded {
			excluded[r.ID] = r
		}
	}
	armor := armorTypesFor(player.Class, core.CharacterMaxLevel)
	out := map[string]whyRow{}
	for _, id := range ids {
		row := whyRow{ID: id, Slots: []string{}, PoolSlots: []string{}, Reasons: []gearWhy{}}
		item := itemsByID[id]
		if item == nil {
			out[strconv.Itoa(int(id))] = row
			continue
		}
		row.Name, row.InDB, row.Once = item.Name, true, heldOnce(item)
		slots, _ := gearSlotsFor(player.Class, armor, item)
		for _, slot := range slots {
			row.Slots = append(row.Slots, gearSlotNames[slot])
			if slices.ContainsFunc(pool[slot], func(o gearOption) bool { return o.spec.Id == id }) {
				row.InPool = true
				row.PoolSlots = append(row.PoolSlots, gearSlotNames[slot])
			}
		}
		for _, w := range gearWhys[id] {
			// What the item pool says of an item that isn't open.
			if w.Rule == "open" && *gearPoolPath != "" {
				if r, ok := rows[id]; ok {
					w = gearWhy{"phase", fmt.Sprintf("phase %d: %s", r.Phase, r.Why)}
				} else if r, ok := excluded[id]; ok {
					w = gearWhy{"excluded", r.Reason}
				} else if why := neverPooled(item, content[id]); why != "" {
					w = gearWhy{"never pooled", why}
				} else {
					w = gearWhy{"never pooled", "no row in the item pool"}
				}
			}
			row.Reasons = append(row.Reasons, w)
		}
		if why := factions.otherFaction(item); why != "" {
			row.Reasons = append(row.Reasons, gearWhy{"faction", "only the other faction gets it (" + why + ")"})
		}
		if !row.InPool && len(row.Reasons) == 0 {
			row.Reasons = append(row.Reasons, gearWhy{"weapon setup", "the spec's weapon setup (" + weapons + ") leaves it out"})
			if len(item.RandomSuffixOptions) > 0 {
				row.Reasons[0] = gearWhy{"suffix", "none of its random suffixes has a stat the class uses"}
			}
		}
		row.Suffixes = suffixRolls(item, player.Class)
		if !core.HasItemEffect(id) && !core.HasWeaponEffect(id) {
			tip, ok := tooltips[id]
			if what := unmodelledEffect(id, tip); what != "" {
				row.Effect = "not modelled: " + what
			} else if equipProc.MatchString(tip) {
				row.Effect = "not modelled: Equip proc"
			} else if !ok {
				row.Effect = "no tooltip"
			}
		}
		switch item.HiddenStats {
		case proto.UIItem_HIDDEN_STATS_CLASSIC:
			row.Hidden = "classic"
		case proto.UIItem_HIDDEN_STATS_PARTIAL:
			row.Hidden = "partial"
		}
		out[strconv.Itoa(int(id))] = row
	}
	data, err := json.MarshalIndent(out, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// suffixRolls is the item's random suffix rolls the class has a use for, without the weaker rolls of
// each suffix.
func suffixRolls(item *proto.UIItem, class proto.Class) []int32 {
	var options []gearOption
	for _, id := range item.RandomSuffixOptions {
		if s, ok := randomSuffixes[id]; ok && usefulSuffix(class, s) {
			options = append(options, gearOption{spec: &proto.ItemSpec{Id: item.Id, RandomSuffix: id}, name: s.Name, suffixStats: s.Stats})
		}
	}
	var out []int32
	for _, o := range bestRolls(options) {
		out = append(out, o.spec.RandomSuffix)
	}
	return out
}
