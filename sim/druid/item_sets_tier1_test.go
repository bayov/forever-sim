//go:build with_db

package druid

import (
	"testing"

	"github.com/wowsims/classic/sim/core"
)

// The four Grovekeeper sets are registered by their client set ID once the Phase 1 item database has
// their pieces: six raid pieces and four crafted ones (shoulder, hands, legs, feet) each.
func TestGrovekeeperSetsRegisteredByID(t *testing.T) {
	for _, c := range []struct {
		id     int32
		set    *core.ItemSet
		pieces int
	}{
		{2114, ItemSetGrovekeeperEclipse, 10},
		{2115, ItemSetGrovekeeperFerocity, 10},
		{2112, ItemSetGrovekeeperRestoration, 10},
		{2113, ItemSetGrovekeeperRage, 10},
	} {
		if got := core.ItemSetByID(c.id); got != c.set {
			t.Errorf("set %d resolves to %v, want %s", c.id, got, c.set.Name)
		}
		if got := len(c.set.Items()); got != c.pieces {
			t.Errorf("%s has %d pieces in the database, want %d", c.set.Name, got, c.pieces)
		}
		if _, ok := c.set.Bonuses[4]; !ok {
			t.Errorf("%s has no 4-piece bonus", c.set.Name)
		}
	}
}
