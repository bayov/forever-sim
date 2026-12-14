package main

import (
	"testing"

	"github.com/wowsims/classic/tools/tankscore"
)

// A single swap boss runs at its whole kill, as several do, and every tank run's stand-in healer
// has the encounter's reactive rates, as the bench's (the audit of 2026-12-14: rotopt ran Gharalis
// alone over its 25 s stint ± 45.5 s, and with a flat 800 HPS for the handoffs).
func TestTankSlotFight(t *testing.T) {
	if !useTankSlots([]string{"a.json"}, false) || useTankSlots([]string{"a.json"}, true) || !useTankSlots([]string{"a.json", "b.json"}, true) || useTankSlots([]string{""}, false) {
		t.Fatal("useTankSlots: one file without -durs, or several, run as slots")
	}
	enc, err := tankscore.LoadEncounter("../encounters/gharalis.json")
	if err != nil {
		t.Fatal(err)
	}
	s, err := loadSetup("../tankbench/req/warrior_protection_balanced.json")
	if err != nil {
		t.Fatal(err)
	}
	saved := tankSlots
	defer func() { tankSlots = saved }()
	tankSlots = []tankSlot{{enc: enc, healing: *enc.Healing}}
	req := s.runRequest(s.request.Raid.Parties[0].Players[0].Rotation, 0, 10)
	kill := enc.TankSwaps.KillSeconds
	if e := req.Encounter; e.Duration != kill[1] || len(e.DurationQuantiles) != 3 || e.DurationQuantiles[0] != kill[0] || e.DurationQuantiles[2] != kill[2] {
		t.Errorf("fight %.0f s, quantiles %v; want the kill's %v", e.Duration, e.DurationQuantiles, kill)
	}
	r := req.Raid.Parties[0].Players[0].GetHealingModel().GetReactive()
	if r == nil || r.Tanking != enc.ReactiveHealing.Tanking || r.Off != enc.ReactiveHealing.Off {
		t.Errorf("the stand-in healer's reactive rates %v, want the encounter's", r)
	}
}
