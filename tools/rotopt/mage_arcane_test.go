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

// TestMageArcaneTemplateMatchesPreset: the mage_arcane template with the knobs of mage_presets.sh
// builds the shipped Arcane rotation, with Fire Blast on cooldown and Pyroblast on 3 Heating Up
// stacks as the top players' Warcraft Logs show (2026-12-30).
func TestMageArcaneTemplateMatchesPreset(t *testing.T) {
	script, err := os.ReadFile("mage_presets.sh")
	if err != nil {
		t.Fatal(err)
	}
	var knobs string
	for _, line := range strings.Split(string(script), "\n") {
		if v, ok := strings.CutPrefix(line, `gen mage_arcane level60_arcane "`); ok {
			knobs = strings.TrimSuffix(v, `"`)
		}
	}
	if knobs == "" {
		t.Fatal("no mage_arcane line in mage_presets.sh")
	}
	k := defaultKnobs(mageArcane{})
	for _, kv := range strings.Split(knobs, ",") {
		name, val, _ := strings.Cut(kv, "=")
		if _, ok := k[name]; !ok {
			t.Fatalf("unknown knob %q", name)
		}
		k[name], _ = strconv.ParseFloat(val, 64)
	}
	if k["pyroStacks"] != 3 || k["fireBlastMana"] == 0 {
		t.Errorf("the Arcane preset has pyroStacks=%v fireBlastMana=%v, want Pyroblast on 3 stacks and Fire Blast on cooldown", k["pyroStacks"], k["fireBlastMana"])
	}
	got := mageArcane{}.Build(k)
	// mage_presets.sh writes it against the report request, whose on-use trinket is item 10455.
	replaceSyntheticItems(got.ProtoReflect(), []int32{10455})

	data, err := os.ReadFile("../../ui/mage/apls/level60_arcane.apl.json")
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
