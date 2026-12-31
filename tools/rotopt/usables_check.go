package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

// -usables-check: how far the formula is from direct sims, on fights the file wasn't measured on.
// Each case is one item on one fight length and enemy count: the DPS the set gains with the item
// over the same set without its effects, against usablesItem.score. On one exact length the error also
// holds what that length adds, like a last cast that just fits. -usables-check-spread leaves that out.

// atPull is how many seconds into the fight a use still counts as one at the pull, where the first
// use's own damage holds (BayovCore's Usables.lua has the same number).
const atPull = 5

// score is the DPS the item adds on a fight of T seconds against n enemies, with its use ready r
// seconds after the pull. It lives here, out of the files the usables are stale by, since nothing
// measures with it.
func (it *usablesItem) score(T float64, n int, r float64) float64 {
	total := it.passiveOn(n) * T
	if u := it.Use; u != nil {
		for i := range useCount(T-u.Delay, r, u.CD) {
			damage := u.Damage
			if i == 0 && r <= atPull && u.First != nil {
				damage = *u.First
			}
			total += useClip(T, r, u.CD, u.Secs, i)*damage*u.enemies(n) - u.Cost
		}
	}
	return total / T
}

type usablesCase struct {
	ID      int32   `json:"id"`
	Name    string  `json:"name"`
	Secs    float64 `json:"secs"`
	Enemies int     `json:"enemies"`
	Formula float64 `json:"formula"`
	Sim     float64 `json:"sim"`
	SE      float64 `json:"se"`
}

func numbers(list string) []float64 {
	var out []float64
	for _, s := range strings.Split(list, ",") {
		if v, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil {
			out = append(out, v)
		}
	}
	return out
}

func (u *usablesRunner) check(file *usablesFile, path string) error {
	sources, err := u.sources()
	if err != nil {
		return err
	}
	only := numbers(*usablesOnly)
	var cases []usablesCase
	report := func(name string, cases []usablesCase) {
		var sum, worst, se float64
		var at usablesCase
		for _, c := range cases {
			e := math.Abs(c.Formula - c.Sim)
			sum, se = sum+e, se+c.SE
			if e >= worst {
				worst, at = e, c
			}
		}
		n := float64(len(cases))
		fmt.Printf("  %-30s mean error %.2f DPS (noise %.2f), worst %.2f: %gs against %d, formula %.1f, sim %.1f ± %.1f\n",
			name, sum/n, se/n, worst, at.Secs, at.Enemies, at.Formula, at.Sim, at.SE)
	}
	for _, src := range sources {
		it := file.Items[keyOf(src.id)]
		if it == nil || (len(only) > 0 && !slices.Contains(only, float64(src.id))) || (it.Use == nil && it.Passive == 0) {
			continue
		}
		var mine []usablesCase
		for _, secs := range numbers(*usablesDurs) {
			for _, n := range numbers(*usablesTargets) {
				w := window{secs - *usablesSpread, secs + *usablesSpread}
				gain, se := u.pair(u.run(u.request(nil, src.on), w, int(n)), u.run(u.request(nil, src.off), w, int(n)), 0.35, 2**usablesBudget)
				if u.err != nil {
					return u.err
				}
				mine = append(mine, usablesCase{ID: src.id, Name: it.Name, Secs: secs, Enemies: int(n),
					Formula: round2(w.mean(func(T float64) float64 { return it.score(T, int(n), 0) })), Sim: round2(gain), SE: round2(se)})
			}
		}
		report(it.Name, mine)
		cases = append(cases, mine...)
		u.dropRuns()
	}
	if len(cases) == 0 {
		return fmt.Errorf("nothing to check")
	}
	report("all of them", cases)
	fmt.Printf("usables: %d cases in %s\n", len(cases), time.Since(u.started).Round(time.Second))
	data, err := json.MarshalIndent(cases, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}
