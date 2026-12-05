package dpswarrior

import (
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/warrior"
)

// Battlegear of Glory's 5 piece (1301721) takes 30 sec off Bloodrage since client 71309, not off
// Recklessness (finding mechanics-20261205-3).
func TestForeverBattlegearOfGloryFive(t *testing.T) {
	sim, war := newForeverWarrior(t, "")
	bloodrage := war.GetSpell(core.ActionID{SpellID: 2687})
	if bloodrage == nil {
		t.Fatal("no Bloodrage")
	}
	base := bloodrage.CD.Duration
	var reckBase time.Duration
	reck := war.GetSpell(core.ActionID{SpellID: 1719})
	if reck != nil {
		reckBase = reck.CD.Duration
	}
	warrior.ItemSetWarriorSyntheticPhase1.Bonuses[5](sim.Raid.Parties[0].Players[0])
	if got := bloodrage.CD.Duration; got != base-30*time.Second {
		t.Errorf("Bloodrage's cooldown is %v with 5 pieces, want %v", got, base-30*time.Second)
	}
	if reck != nil && reck.CD.Duration != reckBase {
		t.Errorf("Recklessness's cooldown moved to %v with 5 pieces, want %v", reck.CD.Duration, reckBase)
	}
}
