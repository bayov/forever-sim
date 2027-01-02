package tankscore

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/wowsims/classic/sim/core/proto"
)

// Setup is a way to play a tank spec: a build's requests and lists end in its Name (druid_bear_max_threat), and
// Title is what the bench and the DPS Report call it.
type Setup struct{ Name, Title string }

// Setups are every setup, in the order the bench and the report show them. A class has the ones its specs in
// SpecsFile are for: only Protection Warrior has Max DPS. The DPS Report reads this list from here
// (tools/dps_report/score_scale.py), one setup a line.
var Setups = []Setup{
	{"max_threat", "Max threat"},
	{"balanced", "Balanced"},
	{"max_survival", "Max survival"},
	{"max_dps", "Max DPS"},
}

// SetupOf is the setup a build's name ends in, "" for none.
func SetupOf(build string) string {
	for _, s := range Setups {
		if strings.HasSuffix(build, "_"+s.Name) || build == s.Name {
			return s.Name
		}
	}
	return ""
}

// SpecsFile, from the repo root, says which goals each tank spec is scored on: its tankPreset, a name of AllGoals or
// Presets. rotopt's lists, tankbench, abtest and the DPS Report all read it there, so a spec changes goals in that
// one file.
const SpecsFile = "tools/rotopt/phase0_specs.json"

// ClassGoals are each tank class's goals: the preset's name (tankPreset) by class ("warrior") and setup ("max_threat").
type ClassGoals map[string]map[string]string

// LoadClassGoals reads the tank specs' goals from a SpecsFile.
func LoadClassGoals(path string) (ClassGoals, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var file struct {
		Specs map[string]struct {
			Bench      string `json:"bench"`
			TankPreset string `json:"tankPreset"`
		} `json:"specs"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	goals := ClassGoals{}
	for spec, row := range file.Specs {
		if row.Bench != "tank" {
			continue
		}
		class, _, _ := strings.Cut(spec, "_")
		setup := SetupOf(spec)
		if setup == "" {
			return nil, fmt.Errorf("%s: the tank spec %s ends in no setup of tankscore.Setups", path, spec)
		}
		if _, err := PresetWeights(row.TankPreset); err != nil {
			return nil, fmt.Errorf("%s: %s: %w", path, spec, err)
		}
		if goals[class] == nil {
			goals[class] = map[string]string{}
		}
		if old, ok := goals[class][setup]; ok && old != row.TankPreset {
			return nil, fmt.Errorf("%s: two goals for a %s's %s: %s and %s", path, class, setup, old, row.TankPreset)
		}
		goals[class][setup] = row.TankPreset
	}
	return goals, nil
}

// Of is the player's class's goals by setup, an error when the specs have none for it.
func (g ClassGoals) Of(player *proto.Player) (map[string]string, error) {
	class := strings.ToLower(strings.TrimPrefix(player.GetClass().String(), "Class"))
	if len(g[class]) == 0 {
		return nil, fmt.Errorf("%s has no tank spec for a %s, so no goals to score it on", SpecsFile, class)
	}
	return g[class], nil
}

// Objective is the objective these weights make with the ruled numbers (Default).
func (w Weights) Objective() Objective {
	o := Default(w.Survival)
	o.OwnDps, o.Floors = w.OwnDps, w.Floors
	return o
}
