package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"sync"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/tools/healscore"
)

// -heal-variants scores small changes to a healer: more of one stat, or another consumable. Every
// variant runs the same fights as the base (-settings) and is read at the base's reference carry, so
// the difference to the base is far less noisy than either score. A process per variant would find a
// reference carry of its own each time, and that search's steps are bigger than what a flask adds.
var (
	healVariants    = flag.String("heal-variants", "", "with -heal-roles: score each request of this JSON file ({\"variants\":[{\"name\":...,\"settings\":path,\"raid\":path}]}, raid its -heal-raid-settings when it changes that too) at -confirm-iters against -settings, and write the scores to -heal-variants-out")
	healVariantsOut = flag.String("heal-variants-out", "", "where -heal-variants writes [{name, score, se, diff, diffSe}], the base first")
)

type healVariant struct {
	Name     string `json:"name"`
	Settings string `json:"settings"`
	Raid     string `json:"raid,omitempty"`
}

// healVariantScore is one variant's score, and its difference to the base with the paired error.
type healVariantScore struct {
	Name   string  `json:"name"`
	Score  float64 `json:"score"`
	SE     float64 `json:"se"`
	Diff   float64 `json:"diff"`
	DiffSE float64 `json:"diffSe"`
}

// scoreHealVariants scores base and every variant in the file, and writes them to out.
func scoreHealVariants(base *setup, file, out string, iterations int32) error {
	if healSlots == nil {
		return fmt.Errorf("it needs -heal-roles")
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	var in struct {
		Variants []healVariant `json:"variants"`
	}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	requests := []*setup{base}
	raids := []*proto.RaidSimRequest{nil}
	names := []string{"base"}
	for _, v := range in.Variants {
		s, err := loadSetup(v.Settings)
		if err != nil {
			return fmt.Errorf("%s: %v", v.Name, err)
		}
		var raid *proto.RaidSimRequest
		if v.Raid != "" {
			if raid, err = healscore.ReadRequest(v.Raid); err != nil {
				return fmt.Errorf("%s: %v", v.Name, err)
			}
		}
		requests, raids, names = append(requests, s), append(raids, raid), append(names, v.Name)
	}
	healRefOnce.Do(func() { healReference(base.clone()) })

	results := make([]result, len(requests))
	errs := make([]error, len(requests))
	sem := make(chan struct{}, scoreParallel)
	var wg sync.WaitGroup
	for i := range requests {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			results[i], errs[i] = scoreHealVariant(requests[i], raids[i], iterations)
		}()
	}
	wg.Wait()
	var scores []healVariantScore
	for i, r := range results {
		if errs[i] != nil {
			return fmt.Errorf("%s: %v", names[i], errs[i])
		}
		s := healVariantScore{Name: names[i], Score: r.dps, SE: r.stderr, Diff: r.dps - results[0].dps}
		if noise, ok := healGainNoise(results[0], r); ok && i > 0 {
			s.DiffSE = noise
		}
		scores = append(scores, s)
	}
	b, err := json.MarshalIndent(scores, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(out, append(b, '\n'), 0644)
}

// scoreHealVariant is a request's mean score over the slots. raid, when set, takes the place of the
// slots' raid preset.
func scoreHealVariant(s *setup, raid *proto.RaidSimRequest, iterations int32) (result, error) {
	var out result
	variance := 0.0
	for _, slot := range healSlots {
		// The slot's own copy: healRequest notes the healer's place in it, and variants run side by side.
		own := *slot
		if raid != nil && own.raid != nil {
			own.raid = raid
		}
		request := s.clone()
		setRotation(request, request.Raid.Parties[0].Players[0].Rotation)
		r, err := simulateHeal(own.healRequest(request, iterations), &own)
		if err != nil {
			return result{}, err
		}
		for i := range r.healParts {
			r.healParts[i].slot = slot // the pairing in healGainNoise goes by the shared slot
		}
		out.dps += r.dps
		variance += r.stderr * r.stderr
		out.healParts = append(out.healParts, r.healParts...)
	}
	n := float64(len(healSlots))
	out.dps /= n
	out.stderr = math.Sqrt(variance) / n
	return out, nil
}
