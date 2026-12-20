package druid

import (
	"slices"
	"testing"

	"github.com/wowsims/classic/sim/core"
)

// TestGrovekeeperSetsByID: Forever's four Tier 1 druid sets are registered by the client's set ID
// (ItemSet and ItemSetSpell, client 1.60.1.71427) with a bonus at 2, 3, 4 and 5 pieces, and every
// raid and crafted piece in the item database carries its set's ID.
func TestGrovekeeperSetsByID(t *testing.T) {
	for _, c := range []struct {
		set    *core.ItemSet
		id     int32
		name   string
		pieces []int32
	}{
		{ItemSetGrovekeeperRaiment, 2112, "Grovekeeper Raiment", []int32{280965, 280967, 280971, 280974, 280976, 280977, 273892, 273893, 273894, 273895}},
		{ItemSetGrovekeeperRage, 2113, "Grovekeeper Rage", []int32{280986, 280987, 280988, 280989, 280990, 280991, 273896, 273897, 273898, 273899}},
		{ItemSetGrovekeeperEclipse, 2114, "Grovekeeper Eclipse", []int32{280998, 280999, 281000, 281001, 281002, 281003, 273884, 273885, 273886, 273887}},
		{ItemSetGrovekeeperFerocity, 2115, "Grovekeeper Ferocity", []int32{280992, 280993, 280994, 280995, 280996, 280997, 273888, 273889, 273890, 273891}},
	} {
		if got := core.ItemSetByID(c.id); got != c.set || got.Name != c.name {
			t.Errorf("set %d: registered as %+v, want %s", c.id, got, c.name)
			continue
		}
		var counts []int32
		for n := range c.set.Bonuses {
			counts = append(counts, n)
		}
		slices.Sort(counts)
		if !slices.Equal(counts, []int32{2, 3, 4, 5}) {
			t.Errorf("%s: bonuses at %v pieces, want 2, 3, 4 and 5", c.name, counts)
		}
		for _, id := range c.pieces {
			item, ok := core.ItemsByID[id]
			if !ok {
				t.Errorf("%s: no item %d in the database", c.name, id)
				continue
			}
			if item.SetID != c.id || core.ItemSetOf(item) != c.set {
				t.Errorf("%s: item %d (%s) is in set %d", c.name, id, item.Name, item.SetID)
			}
		}
	}
}
