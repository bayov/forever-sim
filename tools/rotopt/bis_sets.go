package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"google.golang.org/protobuf/encoding/protojson"
)

// Scoring many full gear sets in one run, for tools/rotopt/bis_sets.py, which looks for every set
// within a few tenths of a percent of a BiS list's picks.
//
// Each set is scored like the BiS list scores one (with -use-dur, the use values of use_values.go),
// at -confirm-iters iterations and the -seed seed. All sets run on the same random numbers, so the
// difference between two sets is far less noisy than each set's own standard error. The use values
// are measured once for each group of uses, on the first set that holds it, the way the list's
// ranking measures them on its picks. So the picks should come first.
var (
	gearEvalSets    = flag.String("gear-eval-sets", "", "score each full gear set of this JSON file ({\"sets\":[{\"name\":...,\"items\":[17 ItemSpecs]}]}) at -confirm-iters, and write the scores to -gear-eval-out (tools/rotopt/bis_sets.py)")
	gearEvalOut     = flag.String("gear-eval-out", "", "where -gear-eval-sets writes its scores")
	gearEvalLabeled = flag.Bool("gear-eval-labeled-rands", false, "-gear-eval-sets: give each kind of roll its own random source (SimOptions.use_labeled_rands), so two sets' runs stay on the same rolls and their difference is less noisy")
)

type evalSet struct {
	Name  string            `json:"name"`
	Items []json.RawMessage `json:"items"`
}

type evalScore struct {
	Name string  `json:"name"`
	DPS  float64 `json:"dps"`
	SE   float64 `json:"se"`
	// Hit is the player's final melee hit in percent, with talents and buffs.
	Hit  float64            `json:"hit"`
	Uses map[string]float64 `json:"uses,omitempty"`
}

func evalGearSets(s *searcher, knobs Knobs, in, out string) error {
	data, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	var file struct {
		Sets []evalSet `json:"sets"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return fmt.Errorf("%s: %v", in, err)
	}
	var pending []*pendingScore
	var hits []float64
	for _, set := range file.Sets {
		var gear []*proto.ItemSpec
		for _, raw := range set.Items {
			item := &proto.ItemSpec{}
			if err := protojson.Unmarshal(raw, item); err != nil {
				return fmt.Errorf("%s, set %s: %v", in, set.Name, err)
			}
			gear = append(gear, item)
		}
		s.setGear(gear)
		hits = append(hits, s.setup.meleeHit())
		pending = append(pending, s.prepare(knobs))
	}
	var scores []evalScore
	for i, r := range s.scoreAll(pending) {
		e := evalScore{Name: file.Sets[i].Name, DPS: r.dps, SE: r.stderr, Hit: hits[i]}
		if len(r.uses) > 0 {
			e.Uses = map[string]float64{}
			for id, v := range r.uses {
				e.Uses[fmt.Sprint(id)] = v
			}
		}
		scores = append(scores, e)
	}
	b, err := json.MarshalIndent(scores, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(out, append(b, '\n'), 0644)
}

// meleeHit is the player's final melee hit in percent on the gear the setup wears.
func (s *setup) meleeHit() float64 {
	request := s.clone()
	stats := core.ComputeStats(&proto.ComputeStatsRequest{Raid: request.Raid, Encounter: request.Encounter, Ruleset: request.SimOptions.Ruleset})
	return stats.RaidStats.Parties[0].Players[0].FinalStats.Stats[proto.Stat_StatMeleeHit]
}
