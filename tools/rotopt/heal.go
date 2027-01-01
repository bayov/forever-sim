package main

import (
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/tools/healscore"
	goproto "google.golang.org/protobuf/proto"
)

//go:embed heal_scale.json
var healScaleJSON []byte

// healPoints is a healer's score per 1.0 of damage carried, the same for every healing spec
// (heal_scale.json says how it was picked).
var healPoints = func() float64 {
	var scale struct {
		PointsPerCarry float64 `json:"pointsPerCarry"`
	}
	if err := json.Unmarshal(healScaleJSON, &scale); err != nil {
		panic(fmt.Sprintf("heal_scale.json: %s", err))
	}
	if !(scale.PointsPerCarry > 0) {
		panic("heal_scale.json has no pointsPerCarry")
	}
	return scale.PointsPerCarry
}()

// The healer objective (-heal-roles, docs/healing_sim.md, The rotopt objective). A set is scored by
// the damage it carries in tools/healscore's bench, the score the Tanking and Healing report
// publishes, on one slot per role and boss. The score is healPoints times the mean carry over the
// slots, so it reads like DPS (heal_scale.json).
//
// A full carry is about 10 sims, too slow for a gear search. So the first set scored (the starting
// set) gets the full carry k on each slot and the failure's slope s there (healscore.Carry.Slope),
// and every set after is one sim at k: carry ≈ k + (1 - f)/s, with f the deaths over their line.
// When f is outside healTrust or nobody died, the line is too far for the slope, and the run
// brackets it from k instead (healFallback). The player is scored as one healer of the bench's mixed
// team (the logs' healer count, the rest stand-ins), on the bench's deaths-a-fight line.

var (
	healRoles        = flag.String("heal-roles", "", "score the player as a healer by the damage carried (docs/healing_sim.md): tank, raid or tank,raid, one slot per role and boss, the score their mean carry x heal_scale.json's pointsPerCarry")
	healEncounter    = flag.String("heal-encounter", "tools/encounters/gharalis.json,tools/encounters/kathris.json,tools/encounters/dusksong.json,tools/encounters/anara.json", "with -heal-roles: the boss files, comma separated (default: the report's, tankheal.py BOSSES)")
	healTank         = flag.String("heal-tank", healscore.DefaultTank, "with -heal-roles: the tank's request (healbench -tank)")
	healFiller       = flag.String("heal-filler", healscore.DefaultFiller, "with -heal-roles: the request whose first player fills the raid (healbench -filler)")
	healRaidSettings = flag.String("heal-raid-settings", "", "with -heal-roles raid: the raid preset's request (tools/healbench/req/*_raid.json), whose first player the raid slots sim with the search's gear on it")
	healSeed         = flag.Int64("heal-seed", healscore.DefaultSeed, "with -heal-roles: the healer sims' random seed, the same for every set (healbench -seed)")
	healRefIters     = flag.Int("heal-ref-iters", 1000, "with -heal-roles: the iterations of the starting set's full carry on each slot, which every later set is estimated around")
)

// The band of failures (deaths over their line) the linear estimate is trusted in.
const healTrustLo, healTrustHi = 0.3, 3.0

// healSlot is one role on one boss.
type healSlot struct {
	role, boss string
	bench      healscore.Bench
	// raid is the -heal-raid-settings request, for a raid slot: its player and buffs replace the
	// setup's, with the setup's gear.
	raid *proto.RaidSimRequest

	// The starting set's carry and the failure's slope there, set by healReference.
	ref   healscore.Carry
	slope float64
	// healerAt is the party and place of the healer scored in the slot's raid.
	healerAt [2]int
}

// healSlots are the healer objective's slots, nil without -heal-roles. Their index takes the place
// of a fight length in the search.
var healSlots []*healSlot

var healRefOnce sync.Once

// setupHeal reads the -heal-* flags into healSlots, and sets the fight lengths to the slots' indexes.
func setupHeal(durs *string, combined *bool) error {
	if *useDur > 0 {
		return fmt.Errorf("-heal-roles scores the uses inside the fights: run it with -use-dur 0")
	}
	var roles []string
	for _, r := range strings.Split(*healRoles, ",") {
		if r = strings.TrimSpace(r); r != "tank" && r != "raid" {
			return fmt.Errorf("-heal-roles is tank, raid or tank,raid, got %q", *healRoles)
		}
		roles = append(roles, r)
	}
	tankReq, err := healscore.ReadRequest(*healTank)
	if err != nil {
		return err
	}
	fillerReq, err := healscore.ReadRequest(*healFiller)
	if err != nil {
		return err
	}
	var raid *proto.RaidSimRequest
	for _, r := range roles {
		if r == "raid" && raid == nil {
			if *healRaidSettings == "" {
				return fmt.Errorf("-heal-roles raid needs -heal-raid-settings, the raid preset's request")
			}
			if raid, err = healscore.ReadRequest(*healRaidSettings); err != nil {
				return err
			}
		}
	}
	var labels []string
	for _, role := range roles {
		for _, path := range strings.Split(*healEncounter, ",") {
			path = strings.TrimSpace(path)
			fight, err := healscore.LoadFight(path)
			if err != nil {
				return err
			}
			o := healscore.DefaultOptions(role)
			o.Seed = *healSeed
			o.Duration = fight.Duration(role)
			standIns, err := healscore.LoadStandIns("", role)
			if err != nil {
				return err
			}
			slot := &healSlot{role: role, boss: strings.TrimSuffix(filepath.Base(path), ".json"),
				bench: healscore.Bench{O: o, Fight: fight, Tank: healscore.FirstPlayer(tankReq), Filler: healscore.FirstPlayer(fillerReq), StandIns: standIns}}
			if role == "raid" {
				slot.raid = raid
			}
			labels = append(labels, strconv.Itoa(len(healSlots)))
			healSlots = append(healSlots, slot)
		}
	}
	*durs = strings.Join(labels, ",")
	*combined = true
	fmt.Printf("healer objective: %g x the mean damage carried over %d slots (their index takes the fight length's place), roles %s\n", healPoints, len(healSlots), *healRoles)
	return nil
}

// healRequest is a slot's sim of the player in the setup request (its gear, talents and rotation
// already on it), at damage scale 1. A raid slot sims the raid preset's player in that gear.
func (slot *healSlot) healRequest(setupReq *proto.RaidSimRequest, iterations int32) *proto.RaidSimRequest {
	if slot.raid != nil {
		player := goproto.Clone(healscore.FirstPlayer(slot.raid)).(*proto.Player)
		player.Equipment = setupReq.Raid.Parties[0].Players[0].Equipment
		// The setup's bonus stats go along too (-bonus, the EP weights of -gear-ep-keep).
		if bonus := setupReq.Raid.Parties[0].Players[0].BonusStats; bonus != nil {
			if player.BonusStats == nil {
				player.BonusStats = &proto.UnitStats{}
			}
			for len(player.BonusStats.Stats) < len(bonus.Stats) {
				player.BonusStats.Stats = append(player.BonusStats.Stats, 0)
			}
			for i, v := range bonus.Stats {
				player.BonusStats.Stats[i] += v
			}
			for len(player.BonusStats.PseudoStats) < len(bonus.PseudoStats) {
				player.BonusStats.PseudoStats = append(player.BonusStats.PseudoStats, 0)
			}
			for i, v := range bonus.PseudoStats {
				player.BonusStats.PseudoStats[i] += v
			}
		}
		setupReq.Raid.Parties[0].Players[0] = player
		setupReq.Raid.Buffs, setupReq.Raid.Debuffs = slot.raid.Raid.Buffs, slot.raid.Raid.Debuffs
		// The raid preset's own rotation, with a synthetic trinket's use moved to the one worn.
		setRotation(setupReq, player.Rotation)
	}
	b := slot.bench
	b.Healer = setupReq.Raid.Parties[0].Players[0]
	b.Buffs, b.Debuffs = setupReq.Raid.Buffs, setupReq.Raid.Debuffs
	b.O.Iterations = int(iterations)
	req, err := b.Request(1, false)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	// The healer's party and place, the same in every request of the slot.
find:
	for pi, party := range b.Slots {
		for si, who := range party {
			if who == healscore.RoleHealer {
				slot.healerAt = [2]int{pi, si}
				break find
			}
		}
	}
	return req
}

// healReference measures each slot's full carry on the set in setupReq, the starting set, and the
// failure's slope there. Slots run side by side, like scoreAll's runs.
func healReference(setupReq *proto.RaidSimRequest) {
	var wg sync.WaitGroup
	errs := make([]error, len(healSlots))
	sem := make(chan struct{}, scoreParallel)
	for i, slot := range healSlots {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			req := slot.healRequest(goproto.Clone(setupReq).(*proto.RaidSimRequest), int32(*healRefIters))
			slot.ref, errs[i] = slot.fullCarry(req)
			slot.slope = slot.ref.Slope()
		}()
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			fmt.Fprintf(os.Stderr, "heal reference %s %s: %v\n", healSlots[i].role, healSlots[i].boss, err)
			os.Exit(1)
		}
	}
	for i, slot := range healSlots {
		fmt.Printf("heal slot %d, %s %s: reference carry %.3f, failure slope %.2f (failures %.2f at %.3f, %.2f at %.3f)\n",
			i, slot.role, slot.boss, slot.ref.K, slot.slope, slot.ref.FailLo, slot.ref.Lo, slot.ref.FailHi, slot.ref.Hi)
		if w := slot.ref.Warning(); w != "" {
			fmt.Fprintf(os.Stderr, "warning: heal slot %d, %s %s: %s\n", i, slot.role, slot.boss, w)
		}
	}
}

// fullCarry is healscore's carry of a slot request built at scale 1, as healbench finds it.
func (slot *healSlot) fullCarry(req *proto.RaidSimRequest) (healscore.Carry, error) {
	return healscore.CarrySearch(func(k float64) (float64, error) {
		run, err := slot.runAt(req, k)
		return run.fail, err
	})
}

// healRun is one sim of a slot at a scale: the failure, and each fight's failure in seed order.
type healRun struct {
	fail   float64
	fails  []float64
	healer *proto.UnitMetrics
}

// runAt sims a slot request (built at scale 1) at a scale of its damage.
func (slot *healSlot) runAt(req *proto.RaidSimRequest, scale float64) (healRun, error) {
	req = goproto.Clone(req).(*proto.RaidSimRequest)
	healscore.ScaleDamage(req.Encounter, scale)
	res := core.RunRaidSimConcurrent(req)
	if res.Error != nil {
		return healRun{}, fmt.Errorf("%s", res.Error.Message)
	}
	hf := res.RaidMetrics.HealingFight
	if hf == nil || hf.Fights == 0 {
		return healRun{}, fmt.Errorf("no healing fight metrics")
	}
	run := healRun{fails: slot.bench.FightFailures(hf)}
	for _, f := range run.fails {
		run.fail += f
	}
	run.fail /= float64(len(run.fails))
	run.healer = res.RaidMetrics.Parties[slot.healerAt[0]].Players[slot.healerAt[1]]
	return run, nil
}

// healPart is a slot's share of a set's score, for gainNoise: each fight's failure at the
// reference scale when the score is the linear estimate there.
type healPart struct {
	slot   *healSlot
	fails  []float64 // nil when the score came from the fallback bracket
	stderr float64
}

// estimate is the carry from one run at the reference scale: k + (1 - f)/s, when f is in the band
// the slope is trusted in. ok is false outside it.
func estimate(k, slope, f float64) (float64, bool) {
	if f <= 0 || f < healTrustLo || f > healTrustHi || !(slope > 0) || math.IsInf(slope, 0) {
		return 0, false
	}
	return k + (1-f)/slope, true
}

// failureErr is the standard error of a carry from each fight's failure at a failure slope: the
// error of the mean failure over the slope. With nobody dead it counts as one fight with one death
// (unit: the failure one death makes, 1 over the line).
func failureErr(fails []float64, unit, slope float64) float64 {
	n := float64(len(fails))
	se := healscore.PairedSE(fails, nil)
	if math.IsNaN(se) || n == 0 {
		return math.Inf(1)
	}
	return max(se, unit/n) / slope
}

// simulateHeal scores one slot: the linear estimate at the reference carry, or the fallback
// bracket around it. The score is healPoints x the carry.
func simulateHeal(req *proto.RaidSimRequest, slot *healSlot) (result, error) {
	k := slot.ref.K
	run, err := slot.runAt(req, k)
	if err != nil {
		return result{}, err
	}
	unit := 1 / slot.bench.Line()
	carry, ok := estimate(k, slot.slope, run.fail)
	var part healPart
	if ok {
		part = healPart{slot: slot, fails: run.fails, stderr: healPoints * failureErr(run.fails, unit, slot.slope)}
	} else {
		var c healscore.Carry
		var near []float64
		if c, near, err = slot.fallback(req, k, run); err != nil {
			return result{}, err
		}
		carry = c.K
		if w := c.Warning(); w != "" {
			fmt.Fprintf(os.Stderr, "warning: heal slot %s %s: %s\n", slot.role, slot.boss, w)
		}
		slope := c.Slope()
		if !(slope > 0) || math.IsInf(slope, 0) {
			slope = slot.slope
		}
		part = healPart{slot: slot, stderr: healPoints * failureErr(near, unit, slope)}
	}
	r := result{dps: healPoints * carry, stderr: part.stderr, healParts: []healPart{part}}
	if h := run.healer; h != nil {
		n := math.Sqrt(float64(len(run.fails)))
		r.mana, r.manaStderr, r.tto = h.ManaEnd.GetAvg(), h.ManaEnd.GetStdev()/n, h.Tto.GetAvg()
	}
	return r, nil
}

// fallback brackets the line from the reference scale k (healBracket), simming the slot.
func (slot *healSlot) fallback(req *proto.RaidSimRequest, k float64, first healRun) (healscore.Carry, []float64, error) {
	return healBracket(k, first.fail, first.fails, func(x float64) (float64, []float64, error) {
		run, err := slot.runAt(req, x)
		return run.fail, run.fails, err
	})
}

// healBracket finds the carry from a scale k whose failure f0 (from fails0, each fight's) is too far
// from the line for the linear estimate: up or down by 10% a step until the failure crosses 1, two
// bisections, and the interpolation between the two closest scales. It also gives each fight's
// failure at the closer of the two, for the error. failure sims a scale.
func healBracket(k, f0 float64, fails0 []float64, failure func(float64) (float64, []float64, error)) (healscore.Carry, []float64, error) {
	var err error
	fails := map[float64][]float64{k: fails0}
	f := func(x float64) float64 {
		if err != nil {
			return 0
		}
		var fx float64
		fx, fails[x], err = failure(x)
		return fx
	}
	lo, hi, flo, fhi := k, k, f0, f0
	if f0 < 1 {
		for i := 0; i < 50 && fhi < 1; i++ {
			lo, flo = hi, fhi
			hi *= 1.1
			fhi = f(hi)
		}
	} else {
		for i := 0; i < 50 && flo >= 1; i++ {
			hi, fhi = lo, flo
			lo /= 1.1
			flo = f(lo)
		}
	}
	for i := 0; i < 2; i++ {
		mid := (lo + hi) / 2
		if fm := f(mid); fm < 1 {
			lo, flo = mid, fm
		} else {
			hi, fhi = mid, fm
		}
	}
	near := lo
	if math.Abs(fhi-1) < math.Abs(1-flo) {
		near = hi
	}
	return healscore.Interpolate(lo, hi, flo, fhi), fails[near], err
}

// healGainNoise is the paired error of b's heal score less a's: where both slots scored by the
// estimate at the same scale, the error of the mean difference of their fights' failures, over the
// slope; elsewhere the two errors added up. ok is false when the results have no heal parts to
// pair.
func healGainNoise(a, b result) (float64, bool) {
	n := len(a.healParts)
	if n == 0 || n != len(b.healParts) {
		return 0, false
	}
	variance := 0.0
	for i := range a.healParts {
		pa, pb := a.healParts[i], b.healParts[i]
		if pa.fails == nil || len(pa.fails) != len(pb.fails) || pa.slot != pb.slot {
			variance += pa.stderr*pa.stderr + pb.stderr*pb.stderr
			continue
		}
		se := healscore.PairedSE(pb.fails, pa.fails) / pa.slot.slope
		variance += healPoints * healPoints * se * se
	}
	return math.Sqrt(variance) / float64(n), true
}
