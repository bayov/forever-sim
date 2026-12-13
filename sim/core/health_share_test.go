package core

import (
	"testing"

	"github.com/wowsims/classic/sim/core/stats"
)

// A shapeshift keeps the health share (KeepHealthShare): full stays full as the max grows, and a
// unit at half health keeps half of the new max both ways.
func TestKeepHealthShare(t *testing.T) {
	env := &Environment{}
	sim := &Simulation{Environment: env}
	unit := &Unit{Env: env}
	unit.healthBar.unit = unit
	unit.stats[stats.Health] = 100
	unit.healthBar.reset(sim)
	unit.KeepHealthShare(sim, func() { unit.stats[stats.Health] = 160 })
	if got := unit.CurrentHealth(); got != 160 {
		t.Errorf("full health took a form to %v of 160", got)
	}
	unit.healthBar.currentHealth = 80
	unit.KeepHealthShare(sim, func() { unit.stats[stats.Health] = 100 })
	if got := unit.CurrentHealth(); got != 50 {
		t.Errorf("half health left the form at %v of 100, want 50", got)
	}
}
