package sim

// Needs the item database: go test -tags with_db.

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"google.golang.org/protobuf/encoding/protojson"
)

// Every tank preset of the tank bench starts the pull at full health, on a few seeds.
// A bear used to start 2,815 short: Unit.reset filled the bar before the bear's Reset took Dire Bear
// Form, whose health and Heart of the Wild's Stamina raised the max but not the health (tank_impl
// audit, 2026-12-13).
func TestTankPresetsStartThePullAtFullHealth(t *testing.T) {
	files, err := filepath.Glob("../tools/tankbench/req/*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 4 {
		t.Fatalf("found only %d tank bench requests", len(files))
	}
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			data, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			rsr := &proto.RaidSimRequest{}
			if err := protojson.Unmarshal(data, rsr); err != nil {
				t.Fatal(err)
			}
			for iteration := 0; iteration < 3; iteration++ {
				if rsr.SimOptions == nil {
					rsr.SimOptions = &proto.SimOptions{}
				}
				rsr.SimOptions.RandomSeed = int64(1 + iteration)
				sim := core.NewSim(rsr, simsignals.CreateSignals())
				tank := sim.Raid.Parties[0].Players[0].GetCharacter()
				sim.Reset()
				if got, want := tank.CurrentHealth(), tank.MaxHealth(); got != want {
					t.Errorf("seed %d: %.1f of %.1f health after the reset", 1+iteration, got, want)
				}
				// Everything before the pull (the prepull casts, a bear's Dire Bear Form among them),
				// and nothing at it.
				sim.PrePull()
				const justBefore = -time.Nanosecond
				reached := false
				sim.AddPendingAction(&core.PendingAction{NextActionAt: justBefore, Priority: core.ActionPriorityLow,
					OnAction: func(*core.Simulation) { reached = true }})
				for i := 0; !reached; i++ {
					if i > 100000 {
						t.Fatalf("the sim did not reach the pull")
					}
					sim.Step()
				}
				if got, want := tank.CurrentHealth(), tank.MaxHealth(); got != want {
					t.Errorf("seed %d: starts the pull at %.1f of %.1f health (%.1f short)", 1+iteration, got, want, want-got)
				}
			}
		})
	}
}
