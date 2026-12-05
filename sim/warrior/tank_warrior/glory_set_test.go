package tankwarrior

import (
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/warrior"
)

// TestForeverBattleplateOfGloryFive: the Protection 5 piece (1301722) takes 60 sec off Last Stand
// since client 71309, not 30 sec off Shield Wall (finding mechanics-20261205-3).
func TestForeverBattleplateOfGloryFive(t *testing.T) {
	sim, war := newTank(t, P1Talents, bulwark)
	lastStand := war.GetSpell(core.ActionID{SpellID: 12975})
	wall := war.GetSpell(core.ActionID{SpellID: 871})
	if lastStand == nil || wall == nil {
		t.Fatal("Last Stand or Shield Wall is missing")
	}
	wallBase := wall.CD.Duration
	warrior.ItemSetWarriorTankSyntheticPhase1.Bonuses[5](sim.Raid.Parties[0].Players[0])
	if got := lastStand.CD.Duration; got != 2*time.Minute {
		t.Errorf("Last Stand's cooldown is %v with 5 pieces, want 2m0s", got)
	}
	if wall.CD.Duration != wallBase {
		t.Errorf("Shield Wall's cooldown moved to %v with 5 pieces, want %v", wall.CD.Duration, wallBase)
	}
}
