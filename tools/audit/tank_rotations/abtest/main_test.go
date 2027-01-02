package main

import (
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/tools/tankscore"
)

func TestObjective(t *testing.T) {
	const specs = "../../../../" + tankscore.SpecsFile
	warrior, druid := &proto.Player{Class: proto.Class_ClassWarrior}, &proto.Player{Class: proto.Class_ClassDruid}
	for _, c := range []struct {
		preset string
		tank   *proto.Player
		goals  string
	}{
		{"max_threat", warrior, "max-threat+dps"},
		{"max_dps", warrior, "max-dps"},
		{"balanced", druid, "balanced+dps"},
		{"max-threat", druid, "max-threat"}, // the goals' own name
	} {
		o, goals, err := objective(c.preset, c.tank, specs)
		if err != nil {
			t.Fatal(err)
		}
		w, _ := tankscore.PresetWeights(c.goals)
		if goals != c.goals || o.Weight != w.Survival || o.OwnDps != w.OwnDps || o.Floors != w.Floors || o.HealerEach != tankscore.HealerHPS || o.Death != deathTarget {
			t.Errorf("%s is scored on %s, %+v, want %s", c.preset, goals, o, c.goals)
		}
	}
	for _, bad := range []string{"max_dps", "max_damage"} {
		if _, _, err := objective(bad, druid, specs); err == nil {
			t.Errorf("a druid has %s", bad)
		}
	}
}
