package main

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
	"google.golang.org/protobuf/encoding/protojson"
	gproto "google.golang.org/protobuf/proto"
)

// TestWarlockAfflictionTemplateMatchesPreset: the warlock template with the Affliction knobs of
// warlock_presets.sh builds the shipped Affliction rotation, with Shadow Bolt under Shadow Trance
// above Wrack and Wrack cut when Corruption or Bane of Agony drops (user ruling 2026-12-28).
func TestWarlockAfflictionTemplateMatchesPreset(t *testing.T) {
	script, err := os.ReadFile("warlock_presets.sh")
	if err != nil {
		t.Fatal(err)
	}
	var base, aff string
	for _, line := range strings.Split(string(script), "\n") {
		if v, ok := strings.CutPrefix(line, `base="`); ok {
			base = strings.TrimSuffix(v, `"`)
		}
		if v, ok := strings.CutPrefix(line, `K_affliction="$base,`); ok {
			aff = strings.TrimSuffix(v, `"`)
		}
	}
	if base == "" || aff == "" {
		t.Fatal("no base or K_affliction knobs in warlock_presets.sh")
	}
	k := defaultKnobs(warlockRotation{})
	for _, kv := range strings.Split(base+","+aff, ",") {
		name, val, _ := strings.Cut(kv, "=")
		if _, ok := k[name]; !ok {
			t.Fatalf("unknown knob %q", name)
		}
		k[name], _ = strconv.ParseFloat(val, 64)
	}
	got := warlockRotation{}.Build(k)

	data, err := os.ReadFile("../../ui/warlock/apls/level60_affliction.apl.json")
	if err != nil {
		t.Fatal(err)
	}
	want := &proto.APLRotation{}
	if err := protojson.Unmarshal(data, want); err != nil {
		t.Fatal(err)
	}
	if len(got.PriorityList) != len(want.PriorityList) {
		t.Fatalf("the template builds %d lines, the preset has %d", len(got.PriorityList), len(want.PriorityList))
	}
	for i := range want.PriorityList {
		if !gproto.Equal(got.PriorityList[i], want.PriorityList[i]) {
			t.Errorf("line %d: the template builds %v, the preset has %v", i+1, got.PriorityList[i], want.PriorityList[i])
		}
	}
}
