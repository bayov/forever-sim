package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"sync"
)

// -tank-variants scores small changes to a tank (another item) and says what each does to the three
// things the score is made of: the healing it needs, the threat it gives the raid and its own DPS. The
// score alone can't say whether an item that loses 3 points lives worse or hits softer.
var (
	tankVariants    = flag.String("tank-variants", "", "with -tank and -tank-encounter: score each request of this JSON file ({\"variants\":[{\"name\":...,\"settings\":path}]}) at -confirm-iters against -settings, each playing -settings' rotation, and write the scores to -tank-variants-out")
	tankVariantsOut = flag.String("tank-variants-out", "", "where -tank-variants writes [{name, score, diff, diffSe, healing, safeDps, dps}], the base first. healing (needed HPS), safeDps and dps are means over the encounters")
)

type tankVariantScore struct {
	Name    string  `json:"name"`
	Score   float64 `json:"score"`
	Diff    float64 `json:"diff"`
	DiffSE  float64 `json:"diffSe"`
	Healing float64 `json:"healing"`
	SafeDps float64 `json:"safeDps"`
	Dps     float64 `json:"dps"`
}

func scoreTankVariants(base *setup, file, out string, iterations int32) error {
	if tankSlots == nil {
		return fmt.Errorf("it needs -tank and -tank-encounter")
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	var in struct {
		Variants []struct {
			Name     string `json:"name"`
			Settings string `json:"settings"`
		} `json:"variants"`
	}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	baseResult, baseScore, err := scoreTankVariant(base, base, "base", iterations)
	if err != nil {
		return err
	}
	scores := make([]tankVariantScore, len(in.Variants))
	errs := make([]error, len(in.Variants))
	sem := make(chan struct{}, scoreParallel)
	var wg sync.WaitGroup
	for i, v := range in.Variants {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			s, err := loadSetup(v.Settings)
			if err != nil {
				errs[i] = err
				return
			}
			r, score, err := scoreTankVariant(s, base, v.Name, iterations)
			if err != nil {
				errs[i] = err
				return
			}
			score.Diff, score.DiffSE = r.dps-baseResult.dps, gainNoise(baseResult, r)
			scores[i] = score
		}()
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			return fmt.Errorf("%s: %v", in.Variants[i].Name, err)
		}
	}
	b, err := json.MarshalIndent(append([]tankVariantScore{baseScore}, scores...), "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(out, append(b, '\n'), 0644)
}

// scoreTankVariant is a request's mean over the encounters, playing base's rotation, with its trinkets
// in place of the rotation's synthetic ones (setRotation).
func scoreTankVariant(s, base *setup, name string, iterations int32) (result, tankVariantScore, error) {
	rot := base.request.Raid.Parties[0].Players[0].Rotation
	var out result
	score := tankVariantScore{Name: name}
	variance, n := 0.0, float64(len(tankSlots))
	for i := range tankSlots {
		request := s.runRequest(rot, float64(i), iterations)
		request.SimOptions.SaveAllValues = true
		r, err := simulateAt(request, float64(i))
		if err != nil {
			return result{}, score, err
		}
		out.dps += r.dps / n
		variance += r.stderr * r.stderr
		out.tankParts = append(out.tankParts, r.tankParts...)
		score.Healing += r.tank.Needed / n
		score.SafeDps += r.tank.SafeDps / n
		for _, d := range r.tankParts[0].dps {
			score.Dps += d / float64(len(r.tankParts[0].dps)) / n
		}
	}
	out.stderr = math.Sqrt(variance) / n
	score.Score = out.dps
	return out, score, nil
}
