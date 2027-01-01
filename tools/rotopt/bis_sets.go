package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"google.golang.org/protobuf/encoding/protojson"
	goproto "google.golang.org/protobuf/proto"
)

// Scoring many full gear sets in one run, for tools/rotopt/bis_sets.py, which looks for every set
// within a few tenths of a percent of a BiS list's picks.
//
// Each set is scored like the BiS list scores one (with -use-dur, the use values of use_values.go),
// at -confirm-iters iterations and the -seed seed. All sets run on the same random numbers, so the
// difference between two sets is far less noisy than each set's own standard error. The use values
// are measured once for each group of uses, on the first set that holds it, the way the list's
// ranking measures them on its picks. So the picks should come first. A set with "freshUses" is
// scored like a list's own picks instead, with its use values measured on itself.
//
// A tank spec (-tank, -tank-encounter) or healer spec (-heal-roles) scores its sets the same way its
// list does, by the tank or healer score over the report's bosses (tools/rotopt/online_bis.py).
var (
	gearEvalSets    = flag.String("gear-eval-sets", "", "score each full gear set of this JSON file ({\"sets\":[{\"name\":...,\"items\":[17 ItemSpecs]}]}) at -confirm-iters, and write the scores to -gear-eval-out (tools/rotopt/bis_sets.py)")
	gearEvalOut     = flag.String("gear-eval-out", "", "where -gear-eval-sets writes its scores")
	gearEvalLabeled = flag.Bool("gear-eval-labeled-rands", false, "-gear-eval-sets: give each kind of roll its own random source (SimOptions.use_labeled_rands), so two sets' runs stay on the same rolls and their difference is less noisy")
	gearEvalPaired  = flag.Bool("gear-eval-paired", false, "-gear-eval-sets: also write diff_se, the paired standard error of each set's score less the first set's")
)

type evalSet struct {
	Name  string            `json:"name"`
	Items []json.RawMessage `json:"items"`
	// FreshUses measures the set's use values on the set itself (-use-dur), not on the first set
	// with the same uses.
	FreshUses bool `json:"freshUses"`
	// FitStones gives a hand the other Dense or Solid stone when the request's doesn't go on its
	// weapon: a Weightstone on a mace where the request has a Sharpening Stone.
	FitStones bool `json:"fitStones"`
}

type evalScore struct {
	Name string  `json:"name"`
	DPS  float64 `json:"dps"`
	SE   float64 `json:"se"`
	// Hit is the player's final melee hit in percent, with talents and buffs.
	Hit  float64            `json:"hit"`
	Uses map[string]float64 `json:"uses,omitempty"`
	// DiffSE is the paired standard error of the score less the first set's (-gear-eval-paired).
	DiffSE float64 `json:"diff_se,omitempty"`
	// Stones is the stones FitStones changed, by hand.
	Stones map[string]string `json:"stones,omitempty"`
}

// otherStone is the stone of the same rank for the other kind of weapon (core.ImbueFitsWeapon).
var otherStone = map[proto.WeaponImbue]proto.WeaponImbue{
	proto.WeaponImbue_DenseSharpeningStone: proto.WeaponImbue_DenseWeightstone,
	proto.WeaponImbue_DenseWeightstone:     proto.WeaponImbue_DenseSharpeningStone,
	proto.WeaponImbue_SolidSharpeningStone: proto.WeaponImbue_SolidWeightstone,
	proto.WeaponImbue_SolidWeightstone:     proto.WeaponImbue_SolidSharpeningStone,
}

// fitStones changes the player's stones to fit the weapons of gear, and returns what it changed.
func fitStones(player *proto.Player, gear []*proto.ItemSpec) map[string]string {
	changed := map[string]string{}
	fit := func(hand string, slot proto.ItemSlot, imbue *proto.WeaponImbue) {
		other, ok := otherStone[*imbue]
		if !ok || int(slot) >= len(gear) {
			return
		}
		weapon, ok := core.ItemsByID[gear[slot].GetId()]
		if ok && !core.ImbueFitsWeapon(*imbue, weapon.WeaponType) && core.ImbueFitsWeapon(other, weapon.WeaponType) {
			*imbue = other
			changed[hand] = other.String()
		}
	}
	if player.Consumes != nil {
		fit("mainhand", proto.ItemSlot_ItemSlotMainHand, &player.Consumes.MainHandImbue)
		fit("offhand", proto.ItemSlot_ItemSlotOffHand, &player.Consumes.OffHandImbue)
	}
	return changed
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
	var stones []map[string]string
	player := s.setup.player()
	consumes := player.Consumes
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
		var changed map[string]string
		if set.FitStones {
			player.Consumes = goproto.Clone(consumes).(*proto.Consumes)
			changed = fitStones(player, gear)
		}
		stones = append(stones, changed)
		hits = append(hits, s.setup.meleeHit())
		shared := s.useSets
		if set.FreshUses {
			s.useSets = nil
		}
		pending = append(pending, s.prepare(knobs))
		if set.FreshUses && shared != nil {
			s.useSets = shared
		}
		player.Consumes = consumes
	}
	var scores []evalScore
	results := s.scoreAll(pending)
	for i, r := range results {
		e := evalScore{Name: file.Sets[i].Name, DPS: r.dps, SE: r.stderr, Hit: hits[i], Stones: stones[i]}
		if *gearEvalPaired && i > 0 {
			e.DiffSE = gearDiffSE(results[0], r, pending[0].uses == pending[i].uses)
		}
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

// gearDiffSE is the standard error of b's score less a's. With -use-dur a score adds its use values,
// whose errors count too unless both sets took them from the same runs (sameUses).
func gearDiffSE(a, b result, sameUses bool) float64 {
	noise := gainNoise(a, b)
	variance := noise * noise
	if !sameUses {
		for _, r := range []result{a, b} {
			for _, se := range r.useErrs {
				variance += se * se
			}
		}
	}
	return math.Sqrt(variance)
}

// meleeHit is the player's final melee hit in percent on the gear the setup wears.
func (s *setup) meleeHit() float64 {
	request := s.clone()
	stats := core.ComputeStats(&proto.ComputeStatsRequest{Raid: request.Raid, Encounter: request.Encounter, Ruleset: request.SimOptions.Ruleset})
	return stats.RaidStats.Parties[0].Players[0].FinalStats.Stats[proto.Stat_StatMeleeHit]
}
