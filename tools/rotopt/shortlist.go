package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	goproto "google.golang.org/protobuf/proto"
)

// The scored pre-filter of the gear search (-gear-shortlist, gear pick rework of 2026-12-06,
// orchestration/round_notes_2026-11-11/gear_pick_1206/scorer.md).
//
// A slot's pool holds 500 to 2500 options (random suffix rolls), and the old screen ran every
// one of them at 300 iterations in every round. The shortlist scores the pool instead, from
// values the sim measures once per spec on the spec's current set, and hands the search only
// each slot's best few plus what a score can't judge. The full sims still pick (screen, 2
// paired standard errors, 20000 iteration confirms, set search, enchants).
//
// An option's score is the sum of
//   - stats: its stats times the spec's stat weights (epWeights' runs, on the current set),
//     one weight vector per regime: the set as it is, and below and above each stat cap the
//     spec can sit at (hit 8% or 17%, the tanks' 440 Defense), so an item near a cap is
//     judged on each side of it (statCap);
//   - effects: what its modelled effects (procs, uses, equip effects) add, the item on the
//     current set with its effects on less off (Player.item_effects_off), one paired run each;
//   - weapon: for a weapon, what it adds past its stats (damage, speed, what scales with
//     speed, weapon skill): the weapon in the current set with its effects off, less the set
//     with its own weapon's effects off, less the stat difference by the weights. The same
//     for an armor piece with weapon skill;
//   - set: its share of its set's bonuses, each bonus measured at each piece count (forced
//     on less off, Player.set_bonuses_on and _off), the best per-piece share of the bonuses
//     the pool can complete (setCredit).
//
// Each slot keeps the top -gear-shortlist-n items by score under each regime (and in a hand
// the top half of that of each weapon class), the guide items (-gear-shortlist-guides), the
// current pick (the starting gear and -gear-shortlist-current's picks), every item with an
// effect the scorer can't value (an unmodelled use or proc, an unmodelled or clashing set
// bonus), and the other pieces of a valued set with a piece on the shortlist, so the set
// search can complete it.
//
// With -gear-rank-conditions it also keeps every item with a condition (core.ItemConditions:
// vs Demons, vs Undead, in snow). The score is on a plain boss, where Warhide Vest's 33 attack
// power vs Demons counts for nothing, so on 2026-12-22 the vest (chest rank 40) and Felclaw
// Gauntlets (hands rank 58) missed the shortlist. The ranking only sees the shortlist, so they
// got no conditional rank at all.
//
// Every measured value is cached in -gear-shortlist-cache, keyed by a hash of the rotopt
// binary (the sim and the item data are compiled in) and of the spec's settings (the request
// with the current set, the rotation, fight lengths, scoring flags, iterations and caps). A
// sim, item, talent or set change makes a new key, so nothing stale is read.

var (
	gearShortlist         = flag.Bool("gear-shortlist", false, "gear search: replace the pool with each slot's scored shortlist before the search (shortlist.go)")
	gearShortlistN        = flag.Int("gear-shortlist-n", 20, "with -gear-shortlist: how many items each slot keeps by score under each regime")
	gearShortlistSettings = flag.String("gear-shortlist-settings", "", "with -gear-shortlist: a settings or request file whose first player's gear is the current set the values are measured on (the -settings start set by default)")
	gearShortlistIters    = flag.Int("gear-shortlist-iters", 1000, "with -gear-shortlist: the iterations of each measuring run (paired seeds)")
	gearShortlistCaps     = flag.String("gear-shortlist-caps", "", "with -gear-shortlist: the stat caps whose sides get their own weights, comma separated: melee:8, ranged:8, spell:17, defense:440, uncrushable:102.4 (a shield tank's miss + dodge + parry + block on the character sheet)")
	gearShortlistWeapons  = flag.String("gear-shortlist-weapon-slots", "mainhand,offhand", "with -gear-shortlist: the slots whose weapons get a measured weapon value (damage, speed, skill); empty for a spec whose weapon damage does nothing")
	gearShortlistGuides   = flag.String("gear-shortlist-guides", "", "with -gear-shortlist: a JSON file {\"<spec>\": [item ids]} of the BiS guides' items, all of which join the shortlist")
	gearShortlistSpec     = flag.String("gear-shortlist-spec", "", "with -gear-shortlist: the spec's key in the guides file and cache")
	gearShortlistCurrent  = flag.String("gear-shortlist-current", "", "with -gear-shortlist: the spec's current BiS list, whose picks join the shortlist (and -gear-shortlist-check reads)")
	gearShortlistOut      = flag.String("gear-shortlist-out", "", "with -gear-shortlist: write the per-slot score table to <this>.md and <this>.json")
	gearShortlistCache    = flag.String("gear-shortlist-cache", ".cache/rotopt_shortlist", "with -gear-shortlist: the directory of the measured values' cache")
	gearShortlistCheck    = flag.Bool("gear-shortlist-check", false, "with -gear-shortlist: build the shortlist, report how much of -gear-shortlist-current (its picks, the entries above a pick, every entry) and -gear-shortlist-require it holds, and stop")
	gearShortlistRequire  = flag.String("gear-shortlist-require", "", "with -gear-shortlist-check: more item ids that must be on the shortlist (the gear auditor's open items), comma separated")
	gearShortlistCapSets  = flag.Bool("gear-shortlist-cap-sets", true, "with -gear-shortlist: each search round also tries whole sets aimed at each side of each cap")
	gearShortlistNoise    = flag.Float64("gear-shortlist-noise", 0, "with -gear-shortlist-check: an entry counts as above a pick only if it beats the pick by more than this (the gear auditor's noise threshold, in the search's unit)")
)

// statCap is a threshold that changes a stat's worth: hit's 8% (melee and ranged) or 17%
// (spells) against a level 63 boss, 440 Defense for crit immunity against one, or a shield
// tank's uncrushable total.
type statCap struct {
	label string
	// stat is the stat the regimes' bonus stats move (block chance for uncrushable).
	stat proto.Stat
	// uncrush marks the uncrushable cap: its total is the tank sheet's, not a final stat
	// (uncrushTotal).
	uncrush bool
	// cap is in the stat's own units as the sim's final stats have them: hit in percent,
	// Defense in points over the level's 300.
	cap float64
	// delta is the weight runs' step, so the anchors keep the whole step on one side.
	delta float64
}

// parseCaps reads -gear-shortlist-caps.
func parseCaps(list string, level int32) ([]statCap, error) {
	var out []statCap
	for _, part := range strings.Split(list, ",") {
		if part = strings.TrimSpace(part); part == "" {
			continue
		}
		kind, val, ok := strings.Cut(part, ":")
		v, err := strconv.ParseFloat(val, 64)
		if !ok || err != nil {
			return nil, fmt.Errorf("cap %q: want melee:8, ranged:8, spell:17, defense:440 or uncrushable:102.4", part)
		}
		switch kind {
		case "melee", "ranged":
			out = append(out, statCap{label: fmt.Sprintf("%g%% hit", v), stat: proto.Stat_StatMeleeHit, cap: v, delta: 2})
		case "spell":
			out = append(out, statCap{label: fmt.Sprintf("%g%% spell hit", v), stat: proto.Stat_StatSpellHit, cap: v, delta: 2})
		case "defense":
			out = append(out, statCap{label: fmt.Sprintf("%g Defense", v), stat: proto.Stat_StatDefense, cap: v - float64(5*level), delta: 15})
		case "uncrushable":
			// The regimes move the set with block chance, the last of the four on the table, so
			// it moves the total point for point.
			out = append(out, statCap{label: "uncrushable", stat: proto.Stat_StatBlock, uncrush: true, cap: v, delta: 2})
		default:
			return nil, fmt.Errorf("cap %q: want melee, ranged, spell, defense or uncrushable", part)
		}
	}
	return out, nil
}

// slRegime is one set of stat weights: the current set as it is (cap nil), or the current set
// moved to one side of a cap by bonus stats.
type slRegime struct {
	Name string `json:"name"`
	cap  *statCap
	// side is -1 below the cap, +1 above it.
	side int
	// Shift is what the bonus stats add to the cap's stat to put the set at the anchor.
	Shift float64 `json:"shift"`
}

// anchor is where a regime's weight runs sit: below the cap by one and a half steps, so the
// step stays below it, or above it by half a step.
func (c statCap) anchor(side int) float64 {
	if side < 0 {
		return c.cap - 1.5*c.delta
	}
	return c.cap + 0.5*c.delta
}

// capShift adds the shift of a cap to the bonus stats the way an item's hit would come
// (addBonusStat): a hit cap's shift goes to the melee index, which Forever pays to spells too.
func capShift(stats []float64, c *statCap, shift float64, forever bool) {
	switch c.stat {
	case proto.Stat_StatMeleeHit, proto.Stat_StatSpellHit:
		addBonusStat(stats, int(proto.Stat_StatMeleeHit), shift, forever)
	default:
		stats[c.stat] += shift
	}
}

// slValue is a measured value and its paired standard error.
type slValue struct {
	V  float64 `json:"v"`
	SE float64 `json:"se"`
}

// slCache is what the cache file holds for one key.
type slCache struct {
	Key     string               `json:"key"`
	Spec    string               `json:"spec"`
	Made    string               `json:"made"`
	Stats   []int                `json:"stats"`
	Totals  map[string]float64   `json:"totals"`
	Weights map[string][]float64 `json:"weights"`
	// Effects, Weapons and Sets by "slot:id" and "set:pieces". A value the scorer couldn't
	// measure is in Unvalued with the reason.
	Effects  map[string]slValue `json:"effects"`
	Weapons  map[string]slValue `json:"weapons"`
	Sets     map[string]slValue `json:"sets"`
	Unvalued map[string]string  `json:"unvalued"`
}

// slRow is one option's score.
type slRow struct {
	Slot    string    `json:"slot"`
	ID      int32     `json:"id"`
	Suffix  int32     `json:"suffix,omitempty"`
	Name    string    `json:"name"`
	Stats   []float64 `json:"stats"` // by regime
	Effects float64   `json:"effects"`
	Weapon  float64   `json:"weapon"`
	Set     float64   `json:"set"`
	Total   []float64 `json:"total"` // by regime
	// Rank is the item's place in the slot by its best regime's total, 1 the best.
	Rank int `json:"rank"`
	// NeedN is the smallest -gear-shortlist-n that keeps the item by its score alone (its best
	// place under any regime, overall or in its weapon class), for the recall check.
	NeedN    int      `json:"needN"`
	Reasons  []string `json:"reasons,omitempty"`
	Unvalued string   `json:"unvalued,omitempty"`
	Picked   bool     `json:"picked,omitempty"`

	option gearOption
	class  string
	setID  int32
}

// shortlistState is the last shortlist, for the cap set search and the table's picks.
type shortlistState struct {
	regimes []slRegime
	caps    []statCap
	rows    [][]*slRow // by slot, every scored option
	kept    [][]*slRow // by slot, the shortlist
	cache   *slCache
	took    time.Duration
	spec    string
	totals  []string // the current set's capped stats, for the table
	final   []string // the final set's capped stats
}

var lastShortlist *shortlistState

// shortlistFullPool is the pool before the shortlist. The effects file (bis_effects.go) values
// every item with an effect for BayovCore, not only the shortlist's.
var shortlistFullPool [][]gearOption

// effectsPool is the pool the effects file values: the whole one.
func effectsPool(pool [][]gearOption) [][]gearOption {
	if shortlistFullPool != nil {
		return shortlistFullPool
	}
	return pool
}

// setCredit is a set piece's share of its set's bonuses: the best, over the piece counts the
// pool can reach (pieces), of the bonuses up to that count over the count.
func setCredit(tiers map[int32]float64, pieces int) float64 {
	var counts []int32
	for n := range tiers {
		counts = append(counts, n)
	}
	slices.Sort(counts)
	best, sum := 0.0, 0.0
	for _, n := range counts {
		if int(n) > pieces {
			break
		}
		sum += tiers[n]
		best = max(best, sum/float64(n))
	}
	return best
}

// selectShortlist picks a slot's shortlist from its scored rows: under each regime the top n
// items (each by its best roll under that regime), and in a hand the top n/2 (at least 5) of
// each weapon class, plus every row whose must reason isn't "". The rows' Reasons get why.
func selectShortlist(rows []*slRow, regimes, n int, must func(*slRow) string) []*slRow {
	kept := map[*slRow]bool{}
	reason := func(r *slRow, why string) {
		kept[r] = true
		if !slices.Contains(r.Reasons, why) {
			r.Reasons = append(r.Reasons, why)
		}
	}
	// need is each item's NeedN: the smallest n whose top n (or class top) has it.
	need := map[int32]int{}
	top := func(of []*slRow, reg, keep int, why string, perN func(place int) int) {
		best := map[int32]*slRow{}
		var order []int32
		for _, r := range of {
			if b, ok := best[r.ID]; !ok {
				best[r.ID] = r
				order = append(order, r.ID)
			} else if r.Total[reg] > b.Total[reg] {
				best[r.ID] = r
			}
		}
		sort.SliceStable(order, func(a, b int) bool { return best[order[a]].Total[reg] > best[order[b]].Total[reg] })
		for i, id := range order {
			if v, ok := need[id]; !ok || perN(i+1) < v {
				need[id] = perN(i + 1)
			}
		}
		for _, id := range order[:min(keep, len(order))] {
			reason(best[id], why)
		}
	}
	overall := func(place int) int { return place }
	// A class keeps max(5, n/2): its first 5 at any n, then place p from n = 2p.
	inClass := func(place int) int {
		if place <= 5 {
			return 1
		}
		return 2 * place
	}
	classes := map[string][]*slRow{}
	for _, r := range rows {
		if r.class != "" {
			classes[r.class] = append(classes[r.class], r)
		}
	}
	for reg := 0; reg < regimes; reg++ {
		top(rows, reg, n, "top", overall)
		if len(classes) > 1 {
			for c, of := range classes {
				top(of, reg, max(5, n/2), "top "+c, inClass)
			}
		}
	}
	for _, r := range rows {
		r.NeedN = need[r.ID]
	}
	for _, r := range rows {
		if why := must(r); why != "" {
			reason(r, why)
		}
	}
	var out []*slRow
	for _, r := range rows {
		if kept[r] {
			out = append(out, r)
		}
	}
	return out
}

// rankRows sets each row's Rank: its item's place by the best total over the regimes.
func rankRows(rows []*slRow) {
	best := map[int32]float64{}
	for _, r := range rows {
		v := slices.Max(r.Total)
		if b, ok := best[r.ID]; !ok || v > b {
			best[r.ID] = v
		}
	}
	var ids []int32
	for id := range best {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(a, b int) bool {
		if best[ids[a]] != best[ids[b]] {
			return best[ids[a]] > best[ids[b]]
		}
		return ids[a] < ids[b]
	})
	rank := map[int32]int{}
	for i, id := range ids {
		rank[id] = i + 1
	}
	for _, r := range rows {
		r.Rank = rank[r.ID]
	}
}

// slKey is a cache key for a slot and item: the pair's first slot stands for both.
func slKey(slot int, id int32) string {
	if p := pairedSlot(slot); p >= 0 && p < slot {
		slot = p
	}
	return fmt.Sprintf("%s:%d", gearSlotNames[slot], id)
}

// shortlistCacheKey hashes what the measured values depend on: the binary (sim, item data and
// this code), the request with the current set, the rotation, the fight lengths and the other
// scoring inputs. A flag that names a file counts by the file's contents.
func (s *searcher) shortlistCacheKey(request *proto.RaidSimRequest, rot *proto.APLRotation, caps string) (string, error) {
	h := sha256.New()
	if err := hashSimSources(h); err != nil {
		return "", err
	}
	for _, m := range []goproto.Message{request, rot} {
		data, err := goproto.MarshalOptions{Deterministic: true}.Marshal(m)
		if err != nil {
			return "", err
		}
		h.Write(data)
	}
	fmt.Fprintf(h, "|%v|%g|%d|%s|%s|%t|%d", s.durations, *useDur, *gearShortlistIters, caps, *gearShortlistWeapons, healSlots != nil, len(tankSlots))
	flag.Visit(func(f *flag.Flag) {
		name := f.Name
		if !strings.HasPrefix(name, "tank") && !strings.HasPrefix(name, "heal") && !strings.HasPrefix(name, "seed") &&
			name != "survival" && name != "health-weight" && name != "armor-weight" && name != "min-health" && name != "min-armor" {
			return
		}
		fmt.Fprintf(h, "|%s=", name)
		for _, path := range strings.Split(f.Value.String(), ",") {
			if data, err := os.ReadFile(path); err == nil {
				h.Write(data)
			} else {
				h.Write([]byte(path))
			}
		}
	})
	return hex.EncodeToString(h.Sum(nil))[:20], nil
}

// hashSimSources hashes the sim's version: run from the repo root, every Go file under sim/
// and tools/ but the shortlist's own and the tests, the healing scale, the item database and go.sum, so a change
// to the sim, the scoring code or the items makes a new key and a change to the table doesn't.
// Anywhere else it hashes the rotopt binary, which has all of that compiled in.
func hashSimSources(h io.Writer) error {
	if _, err := os.Stat("sim/core"); err != nil {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		f, err := os.Open(exe)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(h, f)
		return err
	}
	var files []string
	for _, root := range []string{"sim", "tools"} {
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			base := filepath.Base(path)
			if strings.HasSuffix(base, ".go") && !strings.HasSuffix(base, "_test.go") && !strings.HasPrefix(base, "shortlist") {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	files = append(files, "go.sum", "tools/rotopt/heal_scale.json", "assets/database/db.bin", "assets/database/leftover_db.bin")
	slices.Sort(files)
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		fmt.Fprintf(h, "%s %d\n", path, len(data))
		h.Write(data)
	}
	return nil
}

func loadSlCache(path, key string) *slCache {
	c := &slCache{}
	if data, err := os.ReadFile(path); err == nil && json.Unmarshal(data, c) == nil && c.Key == key {
		return c
	}
	return &slCache{Key: key}
}

func (c *slCache) init() {
	if c.Weights == nil {
		c.Weights = map[string][]float64{}
	}
	if c.Effects == nil {
		c.Effects = map[string]slValue{}
	}
	if c.Weapons == nil {
		c.Weapons = map[string]slValue{}
	}
	if c.Sets == nil {
		c.Sets = map[string]slValue{}
	}
	if c.Unvalued == nil {
		c.Unvalued = map[string]string{}
	}
	if c.Totals == nil {
		c.Totals = map[string]float64{}
	}
}

func (c *slCache) save(path string) error {
	data, err := json.MarshalIndent(c, "", " ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// capTotals is the gear's final value of each cap's stat, as the sim's stat sheet has it.
func (s *searcher) capTotals(caps []statCap, gear []*proto.ItemSpec, bonus *proto.UnitStats) []float64 {
	request := s.setup.clone()
	player := request.Raid.Parties[0].Players[0]
	e := &proto.EquipmentSpec{}
	for _, item := range gear {
		if item == nil {
			e.Items = append(e.Items, &proto.ItemSpec{})
		} else {
			e.Items = append(e.Items, item)
		}
	}
	player.Equipment = e
	player.BonusStats = bonus
	stats := core.ComputeStats(&proto.ComputeStatsRequest{Raid: request.Raid, Encounter: request.Encounter, Ruleset: request.SimOptions.Ruleset})
	final := stats.RaidStats.Parties[0].Players[0].FinalStats.Stats
	out := make([]float64, len(caps))
	for i, c := range caps {
		if c.uncrush {
			out[i] = uncrushTotal(request)
		} else if int(c.stat) < len(final) {
			out[i] = final[c.stat]
		}
	}
	return out
}

// uncrushTotal is a request's uncrushable total from the tank sheet of one iteration
// (sim/core/tank_sheet.go), in the character sheet's terms: miss + dodge + parry + block as the
// sheet shows them, which pushes crushing blows off a level 63 boss's table at 102.4% (each of
// the four loses 0.6% to the boss's 15 skill). The sim's coverage is against the boss already,
// so the total is 100 x (coverage + crit) + 2.4: crit sits before crush on the table, so it is
// 102.4 exactly where CrushGap reaches 0, and the sheet's own sum once Defense has crits at 0.
// NaN when the boss doesn't attack the player.
func uncrushTotal(request *proto.RaidSimRequest) float64 {
	request = goproto.Clone(request).(*proto.RaidSimRequest)
	request.SimOptions.Iterations = 1
	res := core.RunRaidSim(request)
	if res.Error != nil {
		return math.NaN()
	}
	sheet := res.RaidMetrics.Parties[0].Players[0].TankSheet
	if sheet == nil {
		return math.NaN()
	}
	return 100*(sheet.Coverage+sheet.Crit) + 2.4
}

// capLine is the caps' totals for the table and the log: "hit 7.0% (below 8% hit)".
func capLine(caps []statCap, totals []float64, level int32) []string {
	var out []string
	for i, c := range caps {
		side := "at"
		switch {
		case totals[i] < c.cap-1e-9:
			side = "below"
		case totals[i] > c.cap+1e-9:
			side = "above"
		}
		v := totals[i]
		unit := "%"
		name := "hit"
		switch {
		case c.uncrush:
			name = "miss+dodge+parry+block"
		case c.stat == proto.Stat_StatSpellHit:
			name = "spell hit"
		case c.stat == proto.Stat_StatDefense:
			v += float64(5 * level)
			unit, name = "", "Defense"
		}
		out = append(out, fmt.Sprintf("%s %.1f%s (%s %s)", name, v, unit, side, c.label))
	}
	return out
}

// buildShortlist measures what it doesn't have cached, scores the pool and returns the
// shortlist pool.
func (s *searcher) buildShortlist(pool [][]gearOption, knobs Knobs) ([][]gearOption, error) {
	started := time.Now()
	player := s.setup.player()
	startGear := goproto.Clone(player.Equipment).(*proto.EquipmentSpec)
	startBonus := player.BonusStats
	iterations, saveValues, labeled, uses := s.iterations, s.saveValues, s.labeledRands, *useIters
	defer func() {
		player.Equipment, player.BonusStats = startGear, startBonus
		s.iterations, s.saveValues, s.labeledRands, *useIters = iterations, saveValues, labeled, uses
		s.setItemSwitches(nil, nil)
		s.setBonusSwitches(nil, nil)
		s.cache = map[string]result{}
		s.resetUseValues()
	}()
	level := s.level
	if level == 0 {
		level = core.CharacterMaxLevel
	}
	caps, err := parseCaps(*gearShortlistCaps, level)
	if err != nil {
		return nil, err
	}
	// A healer's slots measure their reference carry on the first set they score, which must
	// be the starting set (heal.go, epWeights).
	if healSlots != nil {
		s.setGear(equipmentSlots(startGear))
		s.setup.runRequest(s.template.Build(knobs), 0, s.iterations)
	}

	refGear := startGear
	if *gearShortlistSettings != "" {
		r, err := loadSetup(*gearShortlistSettings)
		if err != nil {
			return nil, fmt.Errorf("-gear-shortlist-settings: %w", err)
		}
		refGear = r.player().Equipment
	}
	ref := equipmentSlots(refGear)
	for slot, item := range ref {
		if item != nil && item.Enchant != 0 {
			item.Enchant = s.carriedEnchant(slot, item.Id, item.Enchant)
		}
	}
	s.setGear(ref)
	rot := s.template.Build(knobs)
	request := s.setup.clone()
	setRotation(request, rot)
	key, err := s.shortlistCacheKey(request, rot, *gearShortlistCaps)
	if err != nil {
		return nil, err
	}
	spec := *gearShortlistSpec
	if spec == "" {
		spec = "spec"
	}
	cachePath := filepath.Join(*gearShortlistCache, spec+"-"+key+".json")
	cache := loadSlCache(cachePath, key)
	cache.init()
	cache.Spec = spec
	fmt.Printf("shortlist: cache %s (%d effects, %d weapons, %d set bonuses cached)\n", cachePath, len(cache.Effects), len(cache.Weapons), len(cache.Sets))

	// The regimes: the set as it is, and each side of each cap.
	totals := s.capTotals(caps, ref, startBonus)
	for i := len(caps) - 1; i >= 0; i-- {
		if math.IsNaN(totals[i]) {
			fmt.Printf("shortlist: no %s regimes: the boss doesn't attack the player, so it has no tank sheet\n", caps[i].label)
			caps = slices.Delete(caps, i, i+1)
			totals = slices.Delete(totals, i, i+1)
		}
	}
	regimes := []slRegime{{Name: "current"}}
	for i := range caps {
		c := &caps[i]
		cache.Totals[c.label] = totals[i]
		for _, side := range []int{-1, 1} {
			name := "below " + c.label
			if side > 0 {
				name = "above " + c.label
			}
			regimes = append(regimes, slRegime{Name: name, cap: c, side: side, Shift: c.anchor(side) - totals[i]})
		}
	}
	current := capLine(caps, totals, level)
	if len(current) > 0 {
		fmt.Printf("shortlist: the current set has %s\n", strings.Join(current, ", "))
	}

	s.iterations = int32(*gearShortlistIters)
	*useIters = *gearShortlistIters
	s.saveValues, s.labeledRands = true, true

	// The weights of every regime the cache doesn't have for these stats.
	statList := poolStatsInUse(pool)
	if !slices.Equal(statList, cache.Stats) {
		cache.Weights = map[string][]float64{}
		cache.Stats = statList
	}
	var need []slRegime
	for _, r := range regimes {
		if _, ok := cache.Weights[r.Name]; !ok {
			need = append(need, r)
		}
	}
	if len(need) > 0 {
		for i, w := range s.regimeWeights(ref, startBonus, need, statList, knobs) {
			cache.Weights[need[i].Name] = w
		}
	}
	weights := make([][]float64, len(regimes))
	for i, r := range regimes {
		weights[i] = cache.Weights[r.Name]
		var top []string
		order := slices.Clone(statList)
		sort.Slice(order, func(a, b int) bool { return math.Abs(weights[i][order[a]]) > math.Abs(weights[i][order[b]]) })
		for _, st := range order[:min(6, len(order))] {
			top = append(top, fmt.Sprintf("%s %.3f", epName(st), weights[i][st]))
		}
		fmt.Printf("shortlist: weights %-22s %s\n", r.Name, strings.Join(top, ", "))
	}

	tooltips, err := readTooltips(*itemTooltips)
	if err != nil {
		return nil, err
	}
	weaponSlots := map[int]bool{}
	for _, name := range strings.Split(*gearShortlistWeapons, ",") {
		if i := slices.Index(gearSlotNames, strings.TrimSpace(name)); i >= 0 {
			weaponSlots[i] = true
		}
	}
	if err := s.measureItems(pool, ref, startBonus, weaponSlots, tooltips, cache, knobs); err != nil {
		return nil, err
	}
	setTiers, err := s.measureSets(pool, ref, startBonus, cache, knobs)
	if err != nil {
		return nil, err
	}
	if err := cache.save(cachePath); err != nil {
		return nil, err
	}

	// Each set's pieces in the pool, by slot, for its credit.
	setSlots := map[int32]map[int]bool{}
	for slot, options := range pool {
		if p := pairedSlot(slot); p >= 0 && p < slot {
			continue
		}
		for _, o := range options {
			if item := core.ItemsByID[o.spec.Id]; item.SetID > 0 {
				if setSlots[item.SetID] == nil {
					setSlots[item.SetID] = map[int]bool{}
				}
				setSlots[item.SetID][slot] = true
			}
		}
	}

	// The current picks: the starting set's and the current list's.
	current_ := map[string]bool{}
	for _, item := range equipmentSlots(startGear) {
		if item != nil {
			current_[fmt.Sprintf("%d:%d", item.Id, item.RandomSuffix)] = true
		}
	}
	listPicks, _, err := readListEntries(*gearShortlistCurrent)
	if err != nil {
		return nil, err
	}
	for _, e := range listPicks {
		if e.BiS {
			current_[fmt.Sprintf("%d:%d", e.ID, e.Suffix)] = true
		}
	}
	guides, err := readGuides(*gearShortlistGuides, spec)
	if err != nil {
		return nil, err
	}

	state := &shortlistState{regimes: regimes, caps: caps, cache: cache, spec: spec, totals: current}
	state.rows = make([][]*slRow, len(pool))
	state.kept = make([][]*slRow, len(pool))
	out := make([][]gearOption, len(pool))
	for slot, options := range pool {
		var rows []*slRow
		for _, o := range options {
			id := o.spec.Id
			item := core.ItemsByID[id]
			r := &slRow{Slot: gearSlotNames[slot], ID: id, Suffix: o.spec.RandomSuffix, Name: o.name, option: o,
				class: weaponClass(slot, o), setID: item.SetID}
			k := slKey(slot, id)
			r.Effects = cache.Effects[k].V
			r.Weapon = cache.Weapons[k].V
			r.Unvalued = cache.Unvalued[k]
			if item.SetID > 0 {
				tiers := map[int32]float64{}
				for n, v := range setTiers[item.SetID] {
					tiers[n] = v
				}
				r.Set = setCredit(tiers, len(setSlots[item.SetID]))
				if why := cache.Unvalued[fmt.Sprintf("set:%d", item.SetID)]; why != "" && r.Unvalued == "" {
					r.Unvalued = why
				}
			}
			for _, w := range weights {
				st := epValue(o, w)
				r.Stats = append(r.Stats, st)
				r.Total = append(r.Total, st+r.Effects+r.Weapon+r.Set)
			}
			rows = append(rows, r)
		}
		rankRows(rows)
		state.rows[slot] = rows
		best := bestRolls0(rows)
		must := func(r *slRow) string {
			switch {
			case current_[fmt.Sprintf("%d:%d", r.ID, r.Suffix)]:
				return "current"
			case slices.Contains(guides, r.ID) && best[r.ID] == r:
				return "guide"
			case r.Unvalued != "" && best[r.ID] == r:
				return "unvalued"
			case *gearRankConditions && len(core.ItemConditions(r.ID)) > 0 && best[r.ID] == r:
				return "conditional"
			}
			return ""
		}
		state.kept[slot] = selectShortlist(rows, len(regimes), *gearShortlistN, must)
	}
	// The other pieces of a set with a value and a piece on the shortlist.
	partners := map[int32]bool{}
	for _, kept := range state.kept {
		for _, r := range kept {
			if r.setID > 0 && r.Set > 0 {
				partners[r.setID] = true
			}
		}
	}
	for slot, rows := range state.rows {
		best := bestRolls0(rows)
		for _, r := range rows {
			if partners[r.setID] && best[r.ID] == r && !slices.Contains(state.kept[slot], r) {
				r.Reasons = append(r.Reasons, "set partner")
				state.kept[slot] = append(state.kept[slot], r)
			}
		}
	}
	for slot, kept := range state.kept {
		for _, r := range kept {
			out[slot] = append(out[slot], r.option)
		}
		if len(pool[slot]) > 0 {
			fmt.Printf("shortlist: %-9s %4d options, %3d on the shortlist\n", gearSlotNames[slot], len(pool[slot]), len(out[slot]))
		}
	}
	state.took = time.Since(started)
	lastShortlist = state
	shortlistFullPool = pool
	fmt.Printf("shortlist: built in %s\n", state.took.Round(time.Second))
	return out, nil
}

// bestRolls0 is each item's best roll among rows by the current regime, the first of equals.
func bestRolls0(rows []*slRow) map[int32]*slRow {
	best := map[int32]*slRow{}
	for _, r := range rows {
		if b, ok := best[r.ID]; !ok || r.Total[0] > b.Total[0] {
			best[r.ID] = r
		}
	}
	return best
}

// regimeWeights measures each regime's weights: epWeights' runs with the regime's shift in
// the bonus stats.
func (s *searcher) regimeWeights(ref []*proto.ItemSpec, startBonus *proto.UnitStats, regimes []slRegime, statList []int, knobs Knobs) [][]float64 {
	player := s.setup.player()
	forever := s.forever()
	with := func(r slRegime, stat int, delta float64) *pendingScore {
		bonus := &proto.UnitStats{}
		if startBonus != nil {
			bonus = goproto.Clone(startBonus).(*proto.UnitStats)
		}
		for len(bonus.Stats) < len(proto.Stat_name) {
			bonus.Stats = append(bonus.Stats, 0)
		}
		if r.cap != nil {
			capShift(bonus.Stats, r.cap, r.Shift, forever)
		}
		if stat >= 0 {
			addBonusStat(bonus.Stats, stat, delta, forever)
		}
		s.setGear(ref)
		player.BonusStats = bonus
		return s.prepare(knobs)
	}
	deltas := make([]float64, len(statList))
	for i, stat := range statList {
		deltas[i] = epDefaultDelta
		if d, ok := epDeltas[proto.Stat(stat)]; ok {
			deltas[i] = d
		}
		if healSlots != nil {
			deltas[i] *= epHealScale
		}
	}
	var pending []*pendingScore
	for _, r := range regimes {
		pending = append(pending, with(r, -1, 0))
		for i, stat := range statList {
			pending = append(pending, with(r, stat, deltas[i]))
		}
	}
	results := s.scoreAll(pending)
	player.BonusStats = startBonus
	out := make([][]float64, len(regimes))
	per := len(statList) + 1
	for ri := range regimes {
		base := results[ri*per]
		w := make([]float64, len(proto.Stat_name))
		for i, stat := range statList {
			w[stat] = (s.objective(results[ri*per+1+i]) - s.objective(base)) / deltas[i]
		}
		out[ri] = w
	}
	return out
}

// shortlistPlace is the current set with o in slot, or nil when it can't go there: an off
// hand next to a two hander.
func shortlistPlace(ref []*proto.ItemSpec, slot int, o gearOption, enchant func(int, *proto.ItemSpec, *proto.ItemSpec) *proto.ItemSpec) ([]*proto.ItemSpec, int) {
	at := slot
	if p := pairedSlot(slot); p >= 0 {
		at = min(slot, p)
		other := pairedSlot(at)
		if ref[at] == nil || ref[at].Id != o.spec.Id {
			if ref[other] != nil && sameUnique(ref[other].Id, o.spec.Id) {
				at = other
			}
		}
	}
	mh, oh := int(proto.ItemSlot_ItemSlotMainHand), int(proto.ItemSlot_ItemSlotOffHand)
	if at == oh && ref[mh] != nil && twoHandItems[ref[mh].Id] {
		return nil, at
	}
	gear := slices.Clone(ref)
	gear[at] = enchant(at, o.spec, ref[at])
	if at == mh && o.twoHand {
		gear[oh] = nil
	}
	return gear, at
}

// measureItems measures the effects and weapon values the cache doesn't have.
func (s *searcher) measureItems(pool [][]gearOption, ref []*proto.ItemSpec, bonus *proto.UnitStats, weaponSlots map[int]bool, tooltips map[int32]string, cache *slCache, knobs Knobs) error {
	type job struct {
		key        string
		id         int32
		gear       []*proto.ItemSpec
		at         int
		effect     bool
		weapon     bool
		on, off    *pendingScore
		statsDelta []float64 // the option's stats less the slot's current item's
	}
	player := s.setup.player()
	run := func(gear []*proto.ItemSpec, off []int32) *pendingScore {
		s.setItemSwitches(nil, off)
		s.setGear(gear)
		player.BonusStats = bonus
		return s.prepare(knobs)
	}
	var jobs []*job
	seen := map[string]bool{}
	refStatsOf := map[int][]float64{}
	bases := map[int]*pendingScore{}
	for slot, options := range pool {
		for _, o := range options {
			id := o.spec.Id
			key := slKey(slot, id)
			if seen[key] {
				continue
			}
			seen[key] = true
			item := itemsByID[id]
			effect := core.HasItemEffect(id)
			if !effect {
				tip := tooltips[id]
				if what := unmodelledEffect(id, tip); what != "" {
					cache.Unvalued[key] = "unmodelled " + strings.ToLower(what)
				} else if equipProc.MatchString(tip) {
					cache.Unvalued[key] = "unmodelled equip proc"
				}
			}
			skill := slices.ContainsFunc(item.GetWeaponSkills(), func(v float64) bool { return v > 0 })
			weapon := (weaponSlots[slot] && weaponDPS(o) > 0) || skill
			_, haveE := cache.Effects[key]
			_, haveW := cache.Weapons[key]
			if (!effect || haveE) && (!weapon || haveW) {
				continue
			}
			gear, at := shortlistPlace(ref, slot, o, s.withEnchantOf)
			if gear == nil {
				continue
			}
			// The weapon value is of the item as a whole, so a suffix roll is measured with its
			// suffix and its stats come off with the weights.
			j := &job{key: key, id: id, gear: gear, at: at, effect: effect && !haveE, weapon: weapon && !haveW}
			if j.weapon {
				refStats, ok := refStatsOf[at]
				if r := ref[at]; !ok && r != nil {
					refStats = specStats(r, pool)
					refStatsOf[at] = refStats
				}
				j.statsDelta = epStats(o)
				for i := range refStats {
					if i < len(j.statsDelta) {
						j.statsDelta[i] -= refStats[i]
					}
				}
				if bases[at] == nil {
					var off []int32
					if r := ref[at]; r != nil && core.HasItemEffect(r.Id) {
						off = []int32{r.Id}
					}
					bases[at] = run(ref, off)
				}
			}
			jobs = append(jobs, j)
		}
	}
	for _, j := range jobs {
		if j.effect {
			j.on = run(j.gear, nil)
		}
		if j.weapon || j.effect {
			var off []int32
			if core.HasItemEffect(j.id) {
				off = []int32{j.id}
			}
			j.off = run(j.gear, off)
		}
	}
	s.setItemSwitches(nil, nil)
	if len(jobs) == 0 {
		return nil
	}
	fmt.Printf("shortlist: measuring %d items' effects and weapon values at %d iterations\n", len(jobs), s.iterations)
	// One scoreAll for every run, so they run side by side.
	var all []*pendingScore
	for _, p := range bases {
		all = append(all, p)
	}
	for _, j := range jobs {
		for _, p := range []*pendingScore{j.on, j.off} {
			if p != nil {
				all = append(all, p)
			}
		}
	}
	results := s.scoreAll(all)
	byPending := map[*pendingScore]result{}
	for i, p := range all {
		byPending[p] = results[i]
	}
	current := cache.Weights["current"]
	for _, j := range jobs {
		off := byPending[j.off]
		if j.effect {
			on := byPending[j.on]
			cache.Effects[j.key] = slValue{V: s.objective(on) - s.objective(off), SE: gainNoise(off, on)}
		}
		if j.weapon {
			base := byPending[bases[j.at]]
			stats := 0.0
			for i, x := range j.statsDelta {
				if i < len(current) {
					stats += x * current[i]
				}
			}
			cache.Weapons[j.key] = slValue{V: s.objective(off) - s.objective(base) - stats, SE: gainNoise(base, off)}
		}
	}
	return nil
}

// specStats is an equipped item's stats in epStats' terms, its suffix's from the pool's
// option of the same roll (none when the pool doesn't have it).
func specStats(spec *proto.ItemSpec, pool [][]gearOption) []float64 {
	o := gearOption{spec: spec}
	for _, options := range pool {
		for _, p := range options {
			if p.spec.Id == spec.Id && p.spec.RandomSuffix == spec.RandomSuffix {
				o.suffixStats = p.suffixStats
			}
		}
	}
	return epStats(o)
}

// measureSets measures every bonus of every set with a piece in the pool, and returns the
// values by set and piece count.
func (s *searcher) measureSets(pool [][]gearOption, ref []*proto.ItemSpec, bonus *proto.UnitStats, cache *slCache, knobs Knobs) (map[int32]map[int32]float64, error) {
	var setIDs []int32
	for _, options := range pool {
		for _, o := range options {
			if item := core.ItemsByID[o.spec.Id]; item.SetID > 0 && !slices.Contains(setIDs, item.SetID) {
				setIDs = append(setIDs, item.SetID)
			}
		}
	}
	slices.Sort(setIDs)
	player := s.setup.player()
	s.setGear(ref)
	player.BonusStats = bonus
	request := s.setup.runRequest(s.template.Build(knobs), s.durations[0], 1)
	type tier struct {
		set, pieces int32
		on, off     *pendingScore
	}
	var tiers []*tier
	out := map[int32]map[int32]float64{}
	for _, id := range setIDs {
		set := core.ItemSetByID(id)
		setKey := fmt.Sprintf("set:%d", id)
		if set == nil {
			cache.Unvalued[setKey] = "set not in the sim"
			continue
		}
		out[id] = map[int32]float64{}
		var pieces []int32
		for n := range set.Bonuses {
			pieces = append(pieces, n)
		}
		slices.Sort(pieces)
		var unvalued []string
		for _, n := range pieces {
			key := fmt.Sprintf("%d:%d", id, n)
			if v, ok := cache.Sets[key]; ok {
				out[id][n] = v.V
				continue
			}
			if why, ok := cache.Unvalued[key]; ok {
				unvalued = append(unvalued, why)
				continue
			}
			kind, err := setBonusKind(request, id, n, nil)
			switch {
			case err != nil:
				cache.Unvalued[key] = fmt.Sprintf("%d piece bonus clashes", n)
			case kind == core.SetBonusKindEmpty:
				cache.Unvalued[key] = fmt.Sprintf("%d piece bonus not modelled", n)
			case kind != core.SetBonusKindEffect && kind != core.SetBonusKindStats:
				cache.Unvalued[key] = fmt.Sprintf("%d piece bonus missing", n)
			default:
				t := &tier{set: id, pieces: n}
				on := []*proto.SetBonusTier{{SetId: id, Pieces: n}}
				s.setGear(ref)
				player.BonusStats = bonus
				s.setBonusSwitches(on, nil)
				t.on = s.prepare(knobs)
				s.setBonusSwitches(nil, on)
				t.off = s.prepare(knobs)
				s.setBonusSwitches(nil, nil)
				tiers = append(tiers, t)
				continue
			}
			unvalued = append(unvalued, cache.Unvalued[key])
		}
		if len(unvalued) > 0 {
			cache.Unvalued[setKey] = set.Name + ": " + strings.Join(unvalued, ", ")
		}
	}
	if len(tiers) > 0 {
		fmt.Printf("shortlist: measuring %d set bonuses\n", len(tiers))
		var all []*pendingScore
		for _, t := range tiers {
			all = append(all, t.on, t.off)
		}
		results := s.scoreAll(all)
		for i, t := range tiers {
			on, off := results[2*i], results[2*i+1]
			v := slValue{V: s.objective(on) - s.objective(off), SE: gainNoise(off, on)}
			cache.Sets[fmt.Sprintf("%d:%d", t.set, t.pieces)] = v
			out[t.set][t.pieces] = v.V
		}
	}
	return out, nil
}

// listEntry is a BiS list entry with its availability ("infeasible", "out", ...), which the
// gear auditor reads to leave an entry out of its open items.
type listEntry struct {
	bisEntry
	Avail string `json:"avail"`
}

// readListEntries reads a BiS list's entries, every slot's, and its slot names.
func readListEntries(path string) ([]listEntry, []string, error) {
	if path == "" {
		return nil, nil, nil
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil, nil
	} else if err != nil {
		return nil, nil, err
	}
	var list struct {
		Slots map[string][]listEntry `json:"slots"`
	}
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", path, err)
	}
	var entries []listEntry
	var slots []string
	for _, name := range bisSlotOrder {
		for _, e := range list.Slots[name] {
			entries = append(entries, e)
			slots = append(slots, name)
		}
	}
	return entries, slots, nil
}

// bisSlotOrder is the list's slots in equipment order.
var bisSlotOrder = []string{"head", "neck", "shoulder", "back", "chest", "wrist", "hands", "waist", "legs", "feet", "finger", "trinket", "mainhand", "offhand", "ranged"}

// readGuides reads the spec's guide items from the guides file, none when the file or the
// spec isn't there.
func readGuides(path, spec string) ([]int32, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var guides map[string][]int32
	if err := json.Unmarshal(data, &guides); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return guides[spec], nil
}
