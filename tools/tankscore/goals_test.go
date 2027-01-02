package tankscore

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
)

// Every tank spec's goals are its own setup's, and only the Protection Warrior has Max DPS.
func TestClassGoals(t *testing.T) {
	goals, err := LoadClassGoals(filepath.Join("..", "..", SpecsFile))
	if err != nil {
		t.Fatal(err)
	}
	for class, setups := range goals {
		for setup, preset := range setups {
			if name := strings.TrimSuffix(preset, "+dps"); name != strings.ReplaceAll(setup, "_", "-") {
				t.Errorf("a %s's %s is scored on %s, another setup's goals", class, setup, preset)
			}
		}
		for _, setup := range Setups {
			if _, ok := setups[setup.Name]; ok != (setup.Name != "max_dps" || class == "warrior") {
				t.Errorf("a %s has %s: %t", class, setup.Name, ok)
			}
		}
	}
	for _, class := range []proto.Class{proto.Class_ClassWarrior, proto.Class_ClassPaladin, proto.Class_ClassDruid, proto.Class_ClassShaman} {
		if _, err := goals.Of(&proto.Player{Class: class}); err != nil {
			t.Error(err)
		}
	}
	if _, err := goals.Of(&proto.Player{Class: proto.Class_ClassRogue}); err == nil {
		t.Error("a rogue has goals")
	}
}

// One class on the old goals and another on the new ones, and the rows that can't be read.
func TestLoadClassGoals(t *testing.T) {
	load := func(specs string) (ClassGoals, error) {
		path := filepath.Join(t.TempDir(), "specs.json")
		if err := os.WriteFile(path, []byte(`{"specs": {`+specs+`}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		return LoadClassGoals(path)
	}
	goals, err := load(`"shaman_warden_balanced": {"bench": "tank", "tankPreset": "balanced"},
		"druid_bear_balanced": {"bench": "tank", "tankPreset": "balanced+dps"}, "priest_holy": {"bench": "heal"}, "mage_frost": {}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(goals) != 2 || goals["shaman"]["balanced"] != "balanced" || goals["druid"]["balanced"] != "balanced+dps" {
		t.Errorf("goals %v", goals)
	}
	for _, bad := range []string{
		`"druid_bear_tanky": {"bench": "tank", "tankPreset": "balanced"}`,
		`"druid_bear_balanced": {"bench": "tank", "tankPreset": "balancd"}`,
		`"druid_bear_balanced": {"bench": "tank"}`,
		`"druid_bear_balanced": {"bench": "tank", "tankPreset": "balanced"}, "druid_cat_balanced": {"bench": "tank", "tankPreset": "balanced+dps"}`,
	} {
		if goals, err := load(bad); err == nil {
			t.Errorf("%s read as %v", bad, goals)
		}
	}
}

func TestSetupOf(t *testing.T) {
	for build, want := range map[string]string{"druid_bear_max_threat": "max_threat", "warrior_protection_max_dps": "max_dps",
		"shaman_warden_balanced": "balanced", "warrior_protection": "", "a_unbalanced": ""} {
		if got := SetupOf(build); got != want {
			t.Errorf("%s is the setup %q, want %q", build, got, want)
		}
	}
}
