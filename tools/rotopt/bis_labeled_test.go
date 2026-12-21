package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/wowsims/classic/sim"
	"github.com/wowsims/classic/sim/core/proto"
)

// The list's losses come from runs with labeled rands, the base set's run too. Without them a
// swap shifts every roll after the first one it changes, and the losses of the Enhancement
// Phase 1 list of 2026-12-21 were up to 4.6 DPS off a swap of the two sets at 150000 iterations.
//
// We rank only the back list, with two cloaks the Enhancement request's own cloak beats, and
// check each loss against the two sets scored on their own with labeled rands.
func TestRankLossesUseLabeledRands(t *testing.T) {
	sim.RegisterAll()
	dir := t.TempDir()
	from := filepath.Join(dir, "from.bis.json")
	if err := os.WriteFile(from, []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	defer func(slots, rankFrom string, only bool) { *gearRankSlots, *gearRankFrom, *gearRankOnly = slots, rankFrom, only }(*gearRankSlots, *gearRankFrom, *gearRankOnly)
	*gearRankSlots, *gearRankFrom, *gearRankOnly = "back", from, true

	setup, err := loadSetup("../dps_report/req/shaman__enhancement-level60.json")
	if err != nil {
		t.Fatal(err)
	}
	s := &searcher{setup: setup, template: fixedRotation{setup.player().Rotation}, durations: []float64{60},
		iterations: 300, confidence: 2, cache: map[string]result{}}
	best := slices.Clone(equipmentSlots(setup.player().Equipment))
	back := int(proto.ItemSlot_ItemSlotBack)
	pool := make([][]gearOption, len(best))
	for id, name := range map[int32]string{272411: "Arcanoweave Cloak", 278962: "Omenfur Pelt"} {
		pool[back] = append(pool[back], gearOption{spec: &proto.ItemSpec{Id: id}, name: name})
	}
	names, unsourced := make([]string, len(best)), make([]bool, len(best))
	path := filepath.Join(dir, "list.bis.json")
	if err := s.rankBis(path, pool, slices.Clone(best), names, unsourced, nil); err != nil {
		t.Fatal(err)
	}
	if s.labeledRands {
		t.Errorf("rankBis left labeledRands on")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var list struct {
		Slots map[string][]bisEntry `json:"slots"`
	}
	if err := json.Unmarshal(data, &list); err != nil {
		t.Fatal(err)
	}

	score := func(gear []*proto.ItemSpec, labeled bool) float64 {
		s.labeledRands = labeled
		defer func() { s.labeledRands = false }()
		s.setGear(gear)
		return s.score(nil).dps
	}
	base := score(best, true)
	checked := 0
	for _, e := range list.Slots["back"] {
		if e.BiS {
			continue
		}
		gear := slices.Clone(best)
		gear[back] = s.withEnchantOf(back, &proto.ItemSpec{Id: e.ID}, best[back])
		if want := round2(base - score(gear, true)); e.Loss != want {
			t.Errorf("%s loses %.2f on the list, want %.2f (labeled rands)", e.Name, e.Loss, want)
		}
		if unlabeled := round2(score(best, false) - score(gear, false)); e.Loss == unlabeled {
			t.Errorf("%s loses %.2f on the list, the same as without labeled rands", e.Name, e.Loss)
		}
		checked++
	}
	if checked != 2 {
		t.Errorf("checked %d cloaks, want 2: %+v", checked, list.Slots["back"])
	}
}
