package main

// The training search (docs/leveling_plan.md, Training): what each spell rank the plan casts is
// worth. We train every rank at its level (the user, 2026-12-12: gold isn't short anymore), so
// this only measures. The Training part of the tab and BayovCore's level rotation show it.
//
// A rank's worth at a level is the hours the level takes when we haven't trained it, less the
// hours with it, when it's our highest rank of the spell there. Both sims play the same
// sessions, so most of their noise cancels (Simulation.reseedWithin).

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"google.golang.org/protobuf/encoding/protojson"
)

// The trainer prices and each rank's level and source, from wowhead's class spell listings.
const classSpellsPath = "assets/db_inputs/forever_wowhead_class_spells.json"

const (
	// Honored with our capital takes 10% off the trainers (Forever's rule seen on the beta, see
	// BayovCore's RecipeSources.DISCOUNT). Our route gets there in the 20s, before most of the
	// gold is spent.
	trainerDiscount = 0.10
	// wowhead's source of a rank a class trainer teaches.
	trainerSource = 6
)

type spellRank struct {
	id     int32
	spell  string
	rank   int // 1 for the spell's first rank
	level  int32
	price  float64 // copper, after the discount
	bought bool    // a trainer sells it, so it has a price and a worth
}

type rankTable struct {
	bySpell map[string][]*spellRank // by rank, lowest first
	byID    map[int32]*spellRank
}

func loadRankTable(class proto.Class) (*rankTable, error) {
	data, err := os.ReadFile(classSpellsPath)
	if err != nil {
		return nil, err
	}
	var file struct {
		Classes map[string]map[string]struct {
			Cost   float64
			Level  int32
			Name   string
			Rank   string
			Source []int
		}
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	name := strings.ToUpper(strings.TrimPrefix(class.String(), "Class"))
	spells, ok := file.Classes[name]
	if !ok {
		return nil, fmt.Errorf("%s has no class %s", classSpellsPath, name)
	}
	t := &rankTable{bySpell: map[string][]*spellRank{}, byID: map[int32]*spellRank{}}
	for idText, s := range spells {
		// Talents (level 0) and spells wowhead has no source for (Season of Discovery's) aren't
		// a trainer's.
		if s.Level <= 0 || len(s.Source) == 0 {
			continue
		}
		id, err := strconv.Atoi(idText)
		if err != nil {
			return nil, err
		}
		// Every character of the class starts with the level 1 ranks (or gets them at once, like
		// the shaman's Rockbiter Weapon), so there's nothing to measure.
		r := &spellRank{id: int32(id), spell: s.Name, level: s.Level, bought: s.Level > 1 && slices.Contains(s.Source, trainerSource)}
		if r.bought {
			r.price = math.Round(s.Cost * (1 - trainerDiscount))
		}
		t.bySpell[s.Name] = append(t.bySpell[s.Name], r)
		t.byID[r.id] = r
	}
	for _, ranks := range t.bySpell {
		sort.Slice(ranks, func(i, j int) bool { return ranks[i].level < ranks[j].level })
		for i, r := range ranks {
			// wowhead's own number, since we leave out a first rank it has no source for, like
			// the Healing Wave every shaman starts with.
			r.rank = i + 1
			if n, err := strconv.Atoi(strings.TrimPrefix(spells[strconv.Itoa(int(r.id))].Rank, "Rank ")); err == nil {
				r.rank = n
			}
		}
	}
	return t, nil
}

// Our highest rank of a spell at a level, nil when we know none.
func (t *rankTable) top(spell string, level int32) *spellRank {
	var top *spellRank
	for _, r := range t.bySpell[spell] {
		if r.level <= level {
			top = r
		}
	}
	return top
}

// The spells of each imbue, which a range's options cast and the rotation doesn't.
var imbueSpells = map[proto.WeaponImbue]string{
	proto.WeaponImbue_RockbiterWeapon:   "Rockbiter Weapon",
	proto.WeaponImbue_WindfuryWeapon:    "Windfury Weapon",
	proto.WeaponImbue_FlametongueWeapon: "Flametongue Weapon",
	proto.WeaponImbue_FrostbrandWeapon:  "Frostbrand Weapon",
}

// worth is what we measured: the hours each level takes with every rank, and the hours we'd
// lose at each level without our highest rank of each spell the level casts.
type worth struct {
	hours map[int32]float64
	loss  map[int32]map[string]float64 // by level, then spell
	top   map[int32]map[string]int32   // the rank each loss is for
}

type trainingSearch struct {
	p        *planner
	ranks    *rankTable
	levels   []int32
	sessions int32
}

type trainingJob struct {
	level     int32
	spell     string // "" for the level with every rank
	untrained []int32
}

type trainingJobResult struct {
	hours float64
	casts map[int32]int32
	ok    bool
}

func (ts *trainingSearch) run(ctx context.Context, jobs []trainingJob) []trainingJobResult {
	results := make([]trainingJobResult, len(jobs))
	var next atomic.Int64
	var wg sync.WaitGroup
	for range runtime.NumCPU() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				i := int(next.Add(1) - 1)
				if i >= len(jobs) {
					return
				}
				job := jobs[i]
				lj := levelJob{level: job.level, talents: planTalentsAt(ts.p.plan, job.level, ts.p.shape), untrained: job.untrained}
				res := core.RunRaidSim(ts.p.request(lj, ts.sessions, levelSeed(ts.p.seed, job.level)))
				m := res.EncounterMetrics.GetLeveling()
				if res.Error != nil || m == nil {
					continue
				}
				r := trainingJobResult{hours: hoursAtLevel(job.level, m.XpPerHour), ok: true}
				if job.spell == "" {
					r.casts = map[int32]int32{}
					for _, action := range res.RaidMetrics.Parties[0].Players[0].Actions {
						for _, target := range action.Targets {
							r.casts[action.Id.GetSpellId()] += target.Casts
						}
					}
				}
				results[i] = r
				ts.p.sims.Add(1)
			}
		}()
	}
	wg.Wait()
	return results
}

// measure sims each level with every rank, then again without our highest rank of each spell
// the level casts.
func (ts *trainingSearch) measure(ctx context.Context) (*worth, error) {
	var jobs []trainingJob
	for _, level := range ts.levels {
		jobs = append(jobs, trainingJob{level: level})
	}
	base := ts.run(ctx, jobs)
	w := &worth{hours: map[int32]float64{}, loss: map[int32]map[string]float64{}, top: map[int32]map[string]int32{}}
	var capped []trainingJob
	var tops []*spellRank
	for i, level := range ts.levels {
		if !base[i].ok {
			return nil, fmt.Errorf("level %d didn't sim", level)
		}
		w.hours[level] = base[i].hours
		for _, spell := range ts.castSpells(level, base[i].casts) {
			top := ts.ranks.top(spell, level)
			if top == nil || !top.bought {
				continue
			}
			capped = append(capped, trainingJob{level: level, spell: spell, untrained: []int32{top.id}})
			tops = append(tops, top)
		}
	}
	results := ts.run(ctx, capped)
	for i, job := range capped {
		if !results[i].ok {
			return nil, fmt.Errorf("level %d without %s didn't sim", job.level, job.spell)
		}
		if w.loss[job.level] == nil {
			w.loss[job.level], w.top[job.level] = map[string]float64{}, map[string]int32{}
		}
		w.loss[job.level][job.spell] = results[i].hours - w.hours[job.level]
		w.top[job.level][job.spell] = tops[i].id
	}
	return w, ctx.Err()
}

// The spells a level casts that we train, and its imbue.
func (ts *trainingSearch) castSpells(level int32, casts map[int32]int32) []string {
	seen := map[string]bool{}
	for id, n := range casts {
		if r := ts.ranks.byID[id]; r != nil && n > 0 {
			seen[r.spell] = true
		}
	}
	if r := rangeAt(ts.p.plan, level); r != nil {
		if spell, ok := imbueSpells[r.Imbue]; ok {
			seen[spell] = true
		}
	}
	var spells []string
	for spell := range seen {
		spells = append(spells, spell)
	}
	sort.Strings(spells)
	return spells
}

// The ranks of the spells the plan casts at some level.
func (ts *trainingSearch) planRanks(w *worth) []*spellRank {
	spells := map[string]bool{}
	for _, bySpell := range w.loss {
		for spell := range bySpell {
			spells[spell] = true
		}
	}
	var ranks []*spellRank
	for spell := range spells {
		for _, r := range ts.ranks.bySpell[spell] {
			if r.bought && r.level <= maxPlanLevel {
				ranks = append(ranks, r)
			}
		}
	}
	sort.Slice(ranks, func(i, j int) bool { return ranks[i].id < ranks[j].id })
	return ranks
}

func totalHours(w *worth) float64 {
	total := 0.0
	for _, h := range w.hours {
		total += h
	}
	return total
}

// searchTraining measures each rank's worth with every rank trained at its level, and lists the
// ranks of the spells the plan doesn't cast.
func searchTraining(ctx context.Context, p *planner, sessions int32) (*proto.LevelingTrainingSettings, error) {
	ranks, err := loadRankTable(p.req.Base.Raid.Parties[0].Players[0].Class)
	if err != nil {
		return nil, err
	}
	settings := p.plan.GetTraining()
	if settings == nil {
		return nil, fmt.Errorf("the plan has no training settings")
	}
	ts := &trainingSearch{p: p, ranks: ranks, levels: planLevels(p.plan), sessions: sessions}

	full, err := ts.measure(ctx)
	if err != nil {
		return nil, err
	}
	planRanks := ts.planRanks(full)
	log.Printf("every rank at its level: %.2fh, %d ranks the plan casts", totalHours(full), len(planRanks))

	// A rank's worth: the hours we'd lose over the levels it's our highest rank.
	minutes := map[int32]float64{}
	for level, bySpell := range full.top {
		for spell, id := range bySpell {
			minutes[id] += 60 * full.loss[level][spell]
		}
	}
	var worthList []*proto.LevelingRankWorth
	planSpells := map[string]bool{}
	for _, r := range planRanks {
		planSpells[r.spell] = true
		worthList = append(worthList, &proto.LevelingRankWorth{SpellId: r.id, Level: r.level, Price: int32(r.price), Minutes: math.Round(minutes[r.id]*10) / 10, Rank: int32(r.rank), Spell: r.spell})
	}

	// The spells the plan doesn't cast, and the ones of them we train anyway.
	for _, spell := range settings.AlwaysSpells {
		if _, ok := ranks.bySpell[spell]; !ok {
			return nil, fmt.Errorf("the class has no spell %q to always train", spell)
		}
		if planSpells[spell] {
			return nil, fmt.Errorf("the plan casts %s, so it's trained like the plan's other spells", spell)
		}
	}
	var others []*proto.LevelingRankWorth
	for spell, spellRanks := range ranks.bySpell {
		if planSpells[spell] {
			continue
		}
		for _, r := range spellRanks {
			if r.bought && r.level <= maxPlanLevel {
				others = append(others, &proto.LevelingRankWorth{SpellId: r.id, Level: r.level, Price: int32(r.price), Rank: int32(r.rank), Spell: spell})
			}
		}
	}
	slices.SortFunc(others, func(a, b *proto.LevelingRankWorth) int { return int(a.SpellId - b.SpellId) })

	ts.report(planRanks, minutes)
	return &proto.LevelingTrainingSettings{Worth: worthList, AlwaysSpells: settings.AlwaysSpells, Others: others}, nil
}

// report prints the ranks by level, with their price and worth.
func (ts *trainingSearch) report(ranks []*spellRank, minutes map[int32]float64) {
	sorted := slices.Clone(ranks)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].level != sorted[j].level {
			return sorted[i].level < sorted[j].level
		}
		return sorted[i].spell < sorted[j].spell
	})
	fmt.Fprintf(os.Stderr, "%-4s %-26s %8s %8s\n", "lvl", "rank", "price", "minutes")
	for _, r := range sorted {
		fmt.Fprintf(os.Stderr, "%-4d %-26s %7.2fg %8.1f\n", r.level, fmt.Sprintf("%s %d", r.spell, r.rank), r.price/10000, minutes[r.id])
	}
}

func trainingFile(db *proto.UIDatabase, in, out string, sessions int32, alwaysSpells []string) error {
	req, err := readPlanRequest(in)
	if err != nil {
		return err
	}
	// The spells we always train are the plan's, unless we name others.
	if len(alwaysSpells) == 0 {
		alwaysSpells = req.Plan.GetTraining().GetAlwaysSpells()
	}
	req.Plan.Training = &proto.LevelingTrainingSettings{AlwaysSpells: alwaysSpells}
	p, err := newPlanner(req, db)
	if err != nil {
		return err
	}
	if err := routeProblem(p.plan, p.shape); err != nil {
		return err
	}
	result, err := searchTraining(context.Background(), p, sessions)
	if err != nil {
		return err
	}
	log.Printf("%d sims", p.sims.Load())
	data, err := protojson.MarshalOptions{Multiline: true}.Marshal(result)
	if err != nil {
		return err
	}
	if out == "" {
		_, err = os.Stdout.Write(data)
		return err
	}
	return os.WriteFile(out, data, 0o644)
}
