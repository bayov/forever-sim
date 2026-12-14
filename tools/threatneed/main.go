// threatneed measures what the hungriest DPS members need of a tank's threat, in SafeDPS terms (docs/tank_sim.md,
// The threat curve): each DPS request on each encounter, its threat need in every fight (the running peak of its
// threat a second, AggroMetrics.need_each), pooled into the distribution D that tankscore.ThreatCurve reads.
//
//	go run -tags=with_db ./tools/threatneed -iters 1000 tools/dps_report/req/warrior__fury_2h.json ...
//
// It prints each request's percentiles and the pooled ones, and with -out writes the pooled percentiles 0 to 100
// (tools/tankscore/threat_need.json, the one source of the curve for tankscore and bench_races.py).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/wowsims/classic/sim"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/tools/tankscore"
	"google.golang.org/protobuf/encoding/protojson"
	googleProto "google.golang.org/protobuf/proto"
)

// rangedSpecs are the request names (tools/dps_report/req) of members at range, who pull at 130%.
var rangedSpecs = []string{"hunter", "mage", "warlock", "priest", "balance", "elemental"}

func main() {
	iters := flag.Int("iters", 1000, "fights per request and encounter")
	encs := flag.String("encounters", "tools/encounters/gharalis.json,tools/encounters/kathris.json,tools/encounters/anara.json,tools/encounters/dusksong.json", "the encounters, comma-separated")
	seed := flag.Int64("seed", 1, "the first random seed")
	out := flag.String("out", "", "write the pooled percentiles here (tools/tankscore/threat_need.json)")
	flag.Parse()
	sim.RegisterAll()
	var encounters []*tankscore.Encounter
	for _, path := range strings.Split(*encs, ",") {
		enc, err := tankscore.LoadEncounter(path)
		if err != nil {
			log.Fatal(err)
		}
		encounters = append(encounters, enc)
	}
	type job struct {
		req   string
		enc   int
		needs []float64
	}
	var jobs []*job
	for _, path := range flag.Args() {
		for i := range encounters {
			jobs = append(jobs, &job{req: path, enc: i})
		}
	}
	work := make(chan *job)
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range work {
				raw, err := os.ReadFile(j.req)
				if err != nil {
					log.Fatal(err)
				}
				request := &proto.RaidSimRequest{}
				if err := protojson.Unmarshal(raw, request); err != nil {
					log.Fatalf("%s: %v", j.req, err)
				}
				request = googleProto.Clone(request).(*proto.RaidSimRequest)
				tankscore.UseEncounter(request, encounters[j.enc])
				check := &proto.ThreatCheck{TankTps: 1}
				name := filepath.Base(j.req)
				for _, r := range rangedSpecs {
					if strings.Contains(name, r) {
						check.Ranged = []int32{0}
					}
				}
				request.Raid.ThreatCheck = check
				request.SimOptions = &proto.SimOptions{Iterations: int32(*iters), RandomSeed: *seed}
				result := core.RunRaidSim(request)
				if result.Error != nil {
					log.Fatalf("%s: %s", j.req, result.Error.Message)
				}
				aggro := result.RaidMetrics.Parties[0].Players[0].Aggro
				j.needs = aggro.NeedEach
			}
		}()
	}
	for _, j := range jobs {
		work <- j
	}
	close(work)
	wg.Wait()

	qs := []float64{0.05, 0.1, 0.25, 0.5, 0.75, 0.9, 0.95}
	var pooled []float64
	byReq := map[string][]float64{}
	for _, j := range jobs {
		byReq[j.req] = append(byReq[j.req], j.needs...)
		pooled = append(pooled, j.needs...)
	}
	fmt.Printf("%-40s", "need at percentile")
	for _, q := range qs {
		fmt.Printf(" %5.0f", 100*q)
	}
	fmt.Println()
	var names []string
	for _, path := range flag.Args() {
		names = append(names, strings.TrimSuffix(filepath.Base(path), ".json"))
		fmt.Printf("%-40s", filepath.Base(path))
		for _, q := range qs {
			fmt.Printf(" %5.0f", quantile(byReq[path], q))
		}
		fmt.Println()
	}
	fmt.Printf("%-40s", "pooled")
	for _, q := range qs {
		fmt.Printf(" %5.0f", quantile(pooled, q))
	}
	fmt.Println()
	if *out == "" {
		return
	}
	table := tankscore.ThreatNeedTable{Presets: names, Fights: *iters, From: core.ThreatNeedFrom}
	for _, enc := range encounters {
		table.Encounters = append(table.Encounters, enc.Encounter.Targets[0].Name)
	}
	for i := 0; i <= 100; i++ {
		table.Quantiles = append(table.Quantiles, math.Round(10*quantile(pooled, float64(i)/100))/10)
	}
	raw, err := json.MarshalIndent(table, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*out, append(raw, '\n'), 0o644); err != nil {
		log.Fatal(err)
	}
}

func quantile(xs []float64, q float64) float64 {
	s := slices.Clone(xs)
	slices.Sort(s)
	if len(s) == 0 {
		return 0
	}
	pos := q * float64(len(s)-1)
	i := int(pos)
	if i >= len(s)-1 {
		return s[len(s)-1]
	}
	return s[i] + (pos-float64(i))*(s[i+1]-s[i])
}
