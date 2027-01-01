package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	goproto "google.golang.org/protobuf/proto"
)

// The usables file (docs/usables.md). The trinket ranks and the effect values are each measured on
// one fight length and one or four enemies. A 5 min use is worth twice as much a kill at 301
// seconds as at 299, so a number for one length is wrong for most fights. With -usables-out we
// measure each trinket and consumable once, in numbers that don't depend on the fight: what one use
// deals to each enemy it hits, what the use costs us, what the first use of a fight does, and what
// the item adds without its use. usablesItem.score puts them together for any fight.
//
// How each number is measured, on the set the request wears, always as the difference of two runs
// that share their seeds and give each kind of roll its own random source:
//
//   - The passive is the set with the item, its use never pressed, less the same with all of its
//     effects left out, at the list's fight length.
//   - A use is the set with the item, less the same with the use never pressed, on a short fight
//     with one use and on a longer one with several, each against 1 and 4 enemies. Against N enemies
//     a use that hits them all nets N times its damage less its cost, so the two enemy counts tell
//     damage from cost, and the two lengths tell the first use from the later ones (fitUse).
//
// Each run's fights differ in length by up to two minutes, all with the same number of uses. A
// use moves every later cast and the mana that's left, and on one exact length the last cast either
// still fits or doesn't: on a 60 second fight the land mine's 1 second cast cost an Earth Shock 30%
// of the time (336 damage), and at 50 seconds nothing. Over a window of lengths it costs what it
// costs on average. 24 seconds were too few: the Golden Banana's second use then came out at -329
// damage, from fights of 320 to 344 seconds where it's worth 1 to 2 DPS less than in the ones before
// and after (2026-12-30).

var (
	usablesOut      = flag.String("usables-out", "", "measure what each trinket and consumable is worth once, for any fight length and enemy count, on the gear in -settings, and write it to this file (docs/usables.md)")
	usablesLists    = flag.String("usables-lists", "", "with -usables-out: the BiS lists whose trinkets and other items with a use it covers, comma separated")
	usablesEffects  = flag.String("usables-effects", "", "with -usables-out: an effects file, whose items with a use it covers too")
	usablesClient   = flag.String("usables-client", "assets/db_inputs/forever_use_items.json", "with -usables-out: the client's facts about items with a use (tools/sources/use_items.py)")
	usablesInputs   = flag.String("usables-inputs", "", "with -usables-out: a JSON file with the fingerprint of the run's inputs (tools/dps_report/stale.mjs --usables-fingerprint), copied into the file")
	usablesOnly     = flag.String("usables-only", "", "with -usables-out: measure only these item IDs, comma separated, and keep the file's others as they are")
	usablesNoise    = flag.Float64("usables-se", 0.3, "with -usables-out: the standard error in DPS each run pair aims for")
	usablesVerbose  = flag.Bool("usables-verbose", false, "with -usables-out: print each run pair the uses are fitted to")
	usablesFresh    = flag.Bool("usables-fresh", false, "with -usables-out: take every new number, also one within noise of the last file's")
	usablesCheckOut = flag.String("usables-check", "", "score the formula of the file in -usables-out against direct sims at -usables-check-durs and -usables-check-targets, and write each case to this JSON file")
	usablesDurs     = flag.String("usables-check-durs", "45,110,240,420", "fight lengths of -usables-check")
	usablesTargets  = flag.String("usables-check-targets", "1,2,4", "enemy counts of -usables-check")
	usablesSpread   = flag.Float64("usables-check-spread", 0, "seconds -usables-check's fights are longer or shorter than -usables-check-durs, at random; 0 for that exact length")
	usablesBudget   = flag.Float64("usables-check-secs", 1e6, "simulated seconds of each -usables-check run")
)

// window is a range of fight lengths, uniform.
type window struct{ lo, hi float64 }

func (w window) mid() float64 { return (w.lo + w.hi) / 2 }

// mean is a function's mean over the window's fight lengths.
func (w window) mean(f func(T float64) float64) float64 {
	const steps = 200
	sum := 0.0
	for i := range steps {
		sum += f(w.lo + (w.hi-w.lo)*(float64(i)+0.5)/steps)
	}
	return sum / steps
}

const (
	usablesWidth = 24.0  // seconds between the shortest and longest fight of the passive's window
	usablesShort = 60.0  // the same for a use's short window, at most
	usablesLong  = 120.0 // and for its long one
	usablesMany  = 4     // the enemies of the runs that tell damage from cost
	usablesCrowd = 14    // the enemies of the run that finds a damage cap
)

// usableRun is one setup's fights so far, grown in rounds.
type usableRun struct {
	request *proto.RaidSimRequest
	chunk   int32
	values  []float64          // DPS of each iteration
	damage  map[string]float64 // damage to enemies by action, summed over the iterations
	self    map[string]float64 // damage to ourselves by action
	casts   map[string]float64
	pets    float64
}

type usablesRunner struct {
	setup    *setup
	rot      *proto.APLRotation
	client   *clientUses
	duration float64
	runs     map[string]*usableRun
	simSecs  float64
	started  time.Time
	err      error
}

// request is the setup's request with edit applied to its player.
func (u *usablesRunner) request(enc *proto.Encounter, edit func(*proto.Player)) *proto.RaidSimRequest {
	request := u.setup.clone()
	if enc != nil {
		request.Encounter = goproto.Clone(enc).(*proto.Encounter)
	}
	player := request.Raid.Parties[0].Players[0]
	if edit != nil {
		edit(player)
	}
	player.Rotation = u.rot
	return request
}

// run is the request's fights in the window against n enemies. Two calls with the same setup share
// one run.
func (u *usablesRunner) run(request *proto.RaidSimRequest, w window, n int) *usableRun {
	request = goproto.Clone(request).(*proto.RaidSimRequest)
	setTargetCount(request.Encounter, n)
	request.Encounter.Duration, request.Encounter.DurationVariation = w.mid(), (w.hi-w.lo)/2
	request.SimOptions.SaveAllValues, request.SimOptions.UseLabeledRands = true, true
	request.SimOptions.Iterations, request.SimOptions.RandomSeed = 0, 0
	key, err := goproto.MarshalOptions{Deterministic: true}.Marshal(request)
	if err != nil {
		panic(err)
	}
	r := u.runs[string(key)]
	if r == nil {
		r = &usableRun{request: request, chunk: int32(max(400, 250000/w.mid()/math.Sqrt(float64(n)))),
			damage: map[string]float64{}, self: map[string]float64{}, casts: map[string]float64{}}
		u.runs[string(key)] = r
	}
	return r
}

// grow runs r until it has n iterations. Each round has its own seeds, the same ones for every run.
func (u *usablesRunner) grow(r *usableRun, n int) {
	for len(r.values) < n && u.err == nil {
		request := goproto.Clone(r.request).(*proto.RaidSimRequest)
		request.SimOptions.Iterations = r.chunk
		request.SimOptions.RandomSeed = simSeed + int64(len(r.values))
		res := core.RunRaidSimConcurrent(request)
		if res.Error != nil {
			u.err = fmt.Errorf("%s", res.Error.Message)
			return
		}
		player := res.RaidMetrics.Parties[0].Players[0]
		r.values = append(r.values, player.Dps.AllValues...)
		u.simSecs += float64(r.chunk) * request.Encounter.Duration
		for _, a := range player.Actions {
			key := core.ProtoToActionID(a.Id).String()
			for _, t := range a.Targets {
				r.casts[key] += float64(t.Casts)
				if t.UnitIndex == player.UnitIndex {
					r.self[key] += t.Damage
				} else {
					r.damage[key] += t.Damage
				}
			}
		}
		for _, pet := range player.Pets {
			for _, a := range pet.Actions {
				for _, t := range a.Targets {
					r.pets += t.Damage
				}
			}
		}
	}
}

func (r *usableRun) per(m map[string]float64, keys map[string]bool) float64 {
	sum := 0.0
	for key := range keys {
		sum += m[key]
	}
	return sum / float64(len(r.values))
}

// pair measures the DPS on has over off, until its standard error is se or the pair has cost
// maxSecs simulated seconds.
func (u *usablesRunner) pair(on, off *usableRun, se, maxSecs float64) (gain, stderr float64) {
	limit := int(maxSecs / 2 / on.request.Encounter.Duration)
	for n := int(on.chunk); ; n += max(int(on.chunk), n/2) {
		u.grow(on, n)
		u.grow(off, n)
		if u.err != nil {
			return 0, 0
		}
		m := min(len(on.values), len(off.values))
		a, b := result{values: off.values[:m]}, result{values: on.values[:m]}
		for i := range m {
			gain += on.values[i] - off.values[i]
		}
		gain /= float64(m)
		stderr = gainNoise(a, b)
		if stderr <= se || m >= limit {
			return gain, stderr
		}
		gain = 0
	}
}

// useWindows are the fights of a use: a short one it's used once in, and longer ones it's used
// several times in. A use with a cast time costs something else on each length, so it gets a window for every number of uses.
func useWindows(f useFacts) []window {
	cd, secs := f.cd, f.secs+f.delay
	var short window
	short.lo = max(33, secs+5)
	short.hi = short.lo + usablesShort
	if cd > short.lo {
		short.hi = min(short.hi, cd-1)
	}
	windows := []window{short}
	several := func(uses float64) {
		w := window{lo: (uses-1)*cd + secs + 5}
		w.hi = min(w.lo+usablesLong, uses*cd-1)
		if w.hi < w.lo { // a use pressed again as soon as it ends
			w.hi = w.lo + usablesLong
		}
		// A fight over 15 minutes isn't one we rank for, so a longer cooldown is only used once.
		if w.hi < 900 {
			windows = append(windows, w)
		}
	}
	most := max(2, math.Ceil(270/cd))
	if f.cast > 0 {
		for uses := 2.0; uses < most; uses++ {
			several(uses)
		}
	}
	several(most)
	return windows
}

// useSample is one run pair of a use, for the fit.
type useSample struct {
	w      window
	n      int
	gain   float64 // DPS
	se     float64
	direct float64 // damage the use's own spells did to the enemies, a fight
}

// useFit is what a use is worth.
type useFit struct {
	first, later, cost       float64
	seFirst, seLater, seCost float64
	hits                     usesHits
	hasFirst                 bool
	direct                   bool // damage is the use's own spells', which the runs agree with
}

// useWeights is what the use's numbers count for in a fight's mean DPS: the first use, the later ones
// and the cost, against n enemies.
func useWeights(f useFacts, w window, enemies float64) [3]float64 {
	uses := func(T float64, from, to int) float64 {
		sum := 0.0
		for i := from; i < min(to, f.uses(T)); i++ {
			sum += useClip(T, 0, f.cd, f.secs, i)
		}
		return sum
	}
	return [3]float64{
		w.mean(func(T float64) float64 { return enemies * uses(T, 0, 1) / T }),
		w.mean(func(T float64) float64 { return enemies * uses(T, 1, math.MaxInt) / T }),
		w.mean(func(T float64) float64 { return -float64(f.uses(T)) / T }),
	}
}

// leastSquares solves for the parameters of rows (weights and a value with its error), and gives
// each one's standard error.
func leastSquares(rows [][]float64, y, se []float64) (x, stderr []float64, ok bool) {
	k := len(rows[0])
	a := make([][]float64, k) // the normal equations, with the identity to invert on the right
	for i := range a {
		a[i] = make([]float64, 2*k+1)
		a[i][k+1+i] = 1
	}
	for r, row := range rows {
		weight := 1 / math.Pow(max(se[r], 1e-3), 2)
		for i := range k {
			for j := range k {
				a[i][j] += weight * row[i] * row[j]
			}
			a[i][k] += weight * row[i] * y[r]
		}
	}
	for i := range k {
		pivot := i
		for r := i; r < k; r++ {
			if math.Abs(a[r][i]) > math.Abs(a[pivot][i]) {
				pivot = r
			}
		}
		a[i], a[pivot] = a[pivot], a[i]
		if math.Abs(a[i][i]) < 1e-12 {
			return nil, nil, false
		}
		div := a[i][i]
		for c := range a[i] {
			a[i][c] /= div
		}
		for r := range k {
			if m := a[r][i]; r != i && m != 0 {
				for c := range a[r] {
					a[r][c] -= m * a[i][c]
				}
			}
		}
	}
	for i := range k {
		x = append(x, a[i][k])
		stderr = append(stderr, math.Sqrt(a[i][k+1+i]))
	}
	return x, stderr, true
}

// fitUse splits the samples into the first use's damage, the later ones' and the cost of a use.
//
// A number that isn't clearly there stays out, and the rest are fitted again without it: a cost
// within 2 standard errors of 0, and a first use within 3 of the later ones. cost fixes the cost
// (a condition doesn't change it), nil to fit it.
//
// When a use that hits every enemy is only its spells' damage, or they dealt about what the fit says
// it adds, their damage takes its place: the sim counts it hit by hit, so its noise is far lower.
// What the runs then still differ by is what pressing it costs.
//
// A use with a cast time costs more at the pull, where it pushes back everything we open with, and
// more against more enemies. So its first use keeps the fitted number, below what its spells deal:
// one cost for every use put the Goblin Land Mine 6 DPS too high on a 45 second pull of 4 enemies.
func fitUse(f useFacts, samples []useSample, hits usesHits, cost *float64) useFit {
	fit := useFit{hits: hits}
	enemies := func(n int) float64 {
		if hits {
			return float64(n)
		}
		return 1
	}
	splitFirst := f.everyUseAt == 0 && slices.ContainsFunc(samples, func(s useSample) bool { return f.uses(s.w.mid()) > 1 })
	fitCost := bool(hits) && cost == nil
	if cost != nil {
		fit.cost = *cost
	}
	// The spells' own damage, when it takes the place of the fitted one, and whether the first use's
	// is fitted all the same.
	var fixed *[2]float64
	freeFirst := false
	solve := func() bool {
		var rows [][]float64
		var y, se []float64
		for _, s := range samples {
			w := useWeights(f, s.w, enemies(s.n))
			value := s.gain
			var row []float64
			switch {
			case freeFirst:
				value -= w[1] * fixed[1]
				row = append(row, w[0])
			case fixed != nil:
				value -= w[0]*fixed[0] + w[1]*fixed[1]
			case splitFirst:
				row = append(row, w[0], w[1])
			default:
				row = append(row, w[0]+w[1])
			}
			if fitCost {
				row = append(row, w[2])
			} else {
				value -= w[2] * fit.cost
			}
			rows, y, se = append(rows, row), append(y, value), append(se, s.se)
		}
		if len(rows[0]) == 0 {
			return true
		}
		x, e, ok := leastSquares(rows, y, se)
		if !ok {
			return false
		}
		if fitCost {
			last := len(x) - 1
			fit.cost, fit.seCost = x[last], e[last]
			x, e = x[:last], e[:last]
		}
		switch {
		case len(x) == 1 && freeFirst:
			fit.first, fit.seFirst = x[0], e[0]
		case len(x) == 1:
			fit.first, fit.later, fit.seFirst, fit.seLater = x[0], x[0], e[0], e[0]
		case len(x) == 2:
			fit.first, fit.later, fit.seFirst, fit.seLater = x[0], x[1], e[0], e[1]
		}
		return true
	}
	if !solve() {
		splitFirst = false
		solve()
	}

	agrees := func(direct, fitted, se float64) bool {
		// On one enemy the cost is in the number, so there it has to be the same within noise.
		return math.Abs(direct-fitted) <= 2.5*se || (bool(hits) && (f.pure || math.Abs(direct-fitted) <= 0.25*direct))
	}
	if first, later, ok := directDamage(f, samples, enemies, splitFirst); ok &&
		agrees(first, fit.first, fit.seFirst) && agrees(later, fit.later, fit.seLater) {
		fixed = &[2]float64{first, later}
		fit.direct, fit.first, fit.later = true, first, later
		// Its noise is that of a hit's own spread, about a third of a hit over the thousands of hits.
		fit.seFirst, fit.seLater = first*0.003, later*0.003
		freeFirst = f.cast > 0 && bool(hits) && splitFirst
		solve()
	}
	// Within 3 standard errors it's no cost, like the first use below. At 2, about one free use in 20 gets one.
	if fitCost && math.Abs(fit.cost) < 3*fit.seCost {
		fitCost, fit.cost = false, 0
		noise := fit.seCost
		solve()
		fit.seCost = noise
	}
	fit.hasFirst = splitFirst && math.Abs(fit.first-fit.later) > max(3*math.Hypot(fit.seFirst, fit.seLater), 0.03*math.Abs(fit.later))
	if !fit.hasFirst && splitFirst {
		splitFirst = false
		if freeFirst {
			freeFirst, fixed[0], fit.first = false, fixed[1], fixed[1]
		}
		if fixed != nil {
			mean := (fixed[0] + fixed[1]) / 2
			fixed[0], fixed[1], fit.first, fit.later = mean, mean, mean, mean
		}
		solve()
	}
	return fit
}

// directDamage is what the use's own spells dealt to each enemy, on the first use and the later
// ones, from the samples against the most enemies.
func directDamage(f useFacts, samples []useSample, enemies func(int) float64, split bool) (first, later float64, ok bool) {
	most := 0
	for _, s := range samples {
		most = max(most, s.n)
	}
	count := func(w window) (float64, float64) {
		sum := func(from, to int) float64 {
			return w.mean(func(T float64) float64 {
				t := 0.0
				for i := from; i < min(to, f.uses(T)); i++ {
					t += useClip(T, 0, f.cd, f.secs, i)
				}
				return t
			})
		}
		return sum(0, 1), sum(1, math.MaxInt)
	}
	var total, uses float64
	for _, s := range samples {
		if s.direct <= 0 {
			return 0, 0, false
		}
		if s.n != most && enemies(most) > 1 {
			continue
		}
		a, b := count(s.w)
		per := s.direct / enemies(s.n)
		switch {
		case !split:
			total, uses = total+per, uses+a+b
		case b == 0:
			first = per / a
		default:
			later = (per - first*a) / b
		}
	}
	if !split {
		return total / uses, total / uses, uses > 0
	}
	return first, later, first > 0 && later > 0
}

// usableSource is an item to measure: how the player looks with it, with its use never pressed, and
// without its effects.
type usableSource struct {
	id   int32
	name string
	kind string
	// action is the use, zero for none.
	action     core.ActionID
	consume    *usableConsume
	conditions []core.ItemCondition
	// on, useOff and off are the player's edits. A consumable's useOff is its off.
	on, useOff, off func(*proto.Player)
	passive         bool // it has effects in the sim
}

// measure fills in the item's entry.
func (u *usablesRunner) measure(src usableSource) (*usablesItem, []string) {
	it := &usablesItem{Name: src.name, Kind: src.kind}
	base := u.setup.request.Encounter
	stunnable := core.ItemCondition{Label: stunnableLabel}
	enc := base
	if src.consume != nil && src.consume.stuns {
		// Raid bosses can't be stunned (the sim's rule is their level), so we measure it on a target
		// that can, and a boss takes nothing.
		enc = goproto.Clone(base).(*proto.Encounter)
		for _, t := range enc.Targets {
			t.Level = min(t.Level, core.CharacterMaxLevel+2)
		}
	}

	at := window{u.duration - usablesWidth/2, u.duration + usablesWidth/2}
	passive := func(enc *proto.Encounter) (float64, float64) {
		return u.pair(u.run(u.request(enc, src.useOff), at, 1), u.run(u.request(enc, src.off), at, 1), *usablesNoise*2/3, 12e6)
	}
	if src.passive {
		it.Passive, it.SE.Passive = passive(enc)
	}
	if src.consume != nil && src.consume.passive {
		it.Note = src.consume.note
		u.passiveHits(it, u.request(enc, src.on), u.request(enc, src.off), at)
	}

	var notes []string
	var facts useFacts
	var fit useFit
	if src.action != (core.ActionID{}) {
		group := ""
		if src.consume != nil {
			group = src.consume.group
		}
		var err error
		facts, err = useFactsOf(u.request(enc, src.on), u.request(enc, src.useOff), u.request(enc, src.off),
			src.action, group, src.consume != nil && src.consume.again)
		if err != nil {
			u.err = fmt.Errorf("%s: %w", src.name, err)
			return it, nil
		}
		for _, m := range u.client.mismatches(src.id, facts) {
			if !(src.consume != nil && src.consume.again) || !strings.HasPrefix(m, "cooldown") {
				notes = append(notes, m)
			}
		}
		if facts.everyUseAt > 0 {
			facts.cd = facts.everyUseAt
		}
		fit = u.fit(src, facts, enc, nil, nil)
		facts.cd = math.Round(facts.cd)
		use := &usablesUse{CD: facts.cd, Group: facts.group, GroupCD: facts.groupCD, Secs: facts.secs, Delay: facts.delay, Hits: fit.hits, Stat: facts.stat, Amount: facts.amount}
		if src.consume != nil {
			use.Note = src.consume.note
		}
		if manaUses[src.id] {
			use.Note = "gives mana, worth more on a fight long enough to run dry"
		}
		use.set(&it.SE, fit)
		on := u.request(enc, src.on)
		short := useWindows(facts)[0]
		if fit.hits == hitsAll {
			use.Radius = u.client.Items[keyOf(src.id)].Radius
			use.Cap = u.damageCap(on, facts, short)
		}
		r := u.run(on, short, 1)
		if self := r.per(r.self, facts.spells) / max(1, r.per(r.casts, map[string]bool{facts.action.String(): true})); self > 0 {
			use.Health = math.Round(self)
		}
		it.Use = use
		if src.consume != nil && src.consume.stuns {
			damage := use.Damage
			it.Conditional = append(it.Conditional, usablesConditional{Label: stunnable.Label, Damage: &damage, First: use.First})
			if use.First != nil {
				first := *use.First - use.Damage // what the cast at the pull costs more, which stays
				use.First = &first
			}
			use.Damage = 0
			use.Note = strings.TrimPrefix(use.Note+", raid bosses are immune", ", ")
		}
	}
	for _, condition := range src.conditions {
		if condition.MetBy(base) {
			continue
		}
		met := condition.Apply(base)
		c := usablesConditional{Label: condition.Label}
		differs := false
		if src.passive {
			v, se := passive(met)
			c.Passive = it.Passive
			if math.Abs(v-it.Passive) > 2*math.Hypot(se, it.SE.Passive) {
				c.Passive, differs = v, true
			}
		}
		if it.Use != nil {
			f := u.fit(src, facts, met, &fit.hits, &fit.cost)
			var se usablesSE
			alt := usablesUse{}
			alt.set(&se, f)
			if math.Abs(f.later-fit.later) > 2*math.Hypot(f.seLater, fit.seLater) || math.Abs(f.first-fit.first) > 2*math.Hypot(f.seFirst, fit.seFirst) {
				differs = true
			} else {
				alt.Damage, alt.First = it.Use.Damage, it.Use.First
			}
			c.Damage, c.First = &alt.Damage, alt.First
			if c.First == nil && it.Use.First != nil {
				c.First = &alt.Damage // so the item's own first use doesn't stand in for it
			}
		}
		if differs {
			c.Passive = round1(c.Passive)
			it.Conditional = append(it.Conditional, c)
		}
	}
	it.Passive, it.SE.Passive = round1(it.Passive), round2(it.SE.Passive)
	return it, notes
}

// set writes the fit into the use, rounded to whole damage.
func (use *usablesUse) set(se *usablesSE, f useFit) {
	whole := func(x float64) float64 {
		if r := math.Round(x); r != 0 {
			return r
		}
		return 0
	}
	use.Damage, se.Damage = whole(f.later), max(whole(f.seLater), 1)
	if f.hasFirst {
		first := whole(f.first)
		use.First, se.First = &first, max(whole(f.seFirst), 1)
	}
	use.Cost = whole(f.cost)
	if f.hits == hitsAll {
		se.Cost = max(whole(f.seCost), 1)
	}
}

// fit measures the use against enc. hits and cost are the plain fight's for a condition, which then
// needs no runs against several enemies, and nil otherwise.
func (u *usablesRunner) fit(src usableSource, facts useFacts, enc *proto.Encounter, hits *usesHits, cost *float64) useFit {
	on, off := u.request(enc, src.on), u.request(enc, src.useOff)
	windows := useWindows(facts)
	action := map[string]bool{facts.action.String(): true}
	// A short fight's DPS is noisier, and it says a use's damage more precisely for the same noise.
	noise := func(w window) float64 { return *usablesNoise * max(1, math.Sqrt(u.duration/w.mid())) }
	sample := func(w window, n int, se float64) useSample {
		a, b := u.run(on, w, n), u.run(off, w, n)
		gain, stderr := u.pair(a, b, se, 40e6)
		if u.err != nil {
			return useSample{}
		}
		direct := a.per(a.damage, facts.spells) + a.pets/float64(len(a.values)) - b.pets/float64(len(b.values))
		if casts, want := a.per(a.casts, action), w.mean(func(T float64) float64 { return float64(useCount(T, 0, facts.cd)) }); math.Abs(casts-want) > 0.15*want {
			fmt.Printf("    %s: %.2f uses a fight of %.0f to %.0fs, the formula says %.2f\n", src.name, casts, w.lo, w.hi, want)
		}
		if *usablesVerbose {
			fmt.Printf("    %s: %.0f to %.0fs against %d: %+.2f ± %.2f DPS, its own spells %.0f damage a fight, %.2f uses, %d fights\n",
				src.name, w.lo, w.hi, n, gain, stderr, direct, a.per(a.casts, action), len(a.values))
		}
		return useSample{w: w, n: n, gain: gain, se: stderr, direct: direct}
	}
	var samples []useSample
	for _, w := range windows {
		samples = append(samples, sample(w, 1, noise(w)))
	}
	if hits == nil {
		many := sample(windows[0], usablesMany, 2*noise(windows[0]))
		h := usesHits(many.gain > 2*math.Abs(samples[0].gain) && many.gain-samples[0].gain > 3*math.Hypot(many.se, samples[0].se))
		hits = &h
		if h {
			samples = append(samples, many)
			for _, w := range windows[1:] {
				samples = append(samples, sample(w, usablesMany, 2*noise(w)))
			}
		} else if gain := many.gain - samples[0].gain; gain > 1 && gain > 3*math.Hypot(many.se, samples[0].se) {
			fmt.Printf("    %s: worth %+.1f DPS more against %d enemies than one, too little to count as hitting them all\n", src.name, gain, usablesMany)
		}
	}
	if u.err != nil {
		return useFit{}
	}
	if *hits == hitsAll || cost == nil {
		return fitUse(facts, samples, *hits, cost)
	}
	return fitUse(facts, samples, *hits, nil)
}

// passiveHits fills in the passive of a consumable that procs, and whether it reaches every enemy:
// against 4 it adds what it does against one, or about 4 times that. Both runs count then.
func (u *usablesRunner) passiveHits(it *usablesItem, on, off *proto.RaidSimRequest, w window) {
	one, seOne := u.pair(u.run(on, w, 1), u.run(off, w, 1), *usablesNoise/3, 40e6)
	many, seMany := u.pair(u.run(on, w, usablesMany), u.run(off, w, usablesMany), *usablesNoise*2/3, 40e6)
	if u.err != nil {
		return
	}
	if *usablesVerbose {
		fmt.Printf("    %s: %+.2f ± %.2f DPS against one, %+.2f ± %.2f against %d\n", it.Name, one, seOne, many, seMany, usablesMany)
	}
	it.Passive, it.SE.Passive = one, seOne
	if many <= 2*math.Abs(one) || many-one <= 3*math.Hypot(seOne, seMany) {
		return
	}
	it.PassiveHits = hitsAll
	each, seEach := many/usablesMany, seMany/usablesMany
	a, b := 1/(seOne*seOne), 1/(seEach*seEach)
	it.Passive, it.SE.Passive = (a*one+b*each)/(a+b), 1/math.Sqrt(a+b)
	gain := func(n int) float64 {
		v, _ := u.pair(u.run(on, w, n), u.run(off, w, n), *usablesNoise*2, 40e6)
		return v
	}
	if reach := int(math.Round(gain(usablesCrowd) / it.Passive)); reach < usablesCrowd-1 {
		it.PassiveCap = reach
	}
}

// damageCap is the enemies a use's total damage stops growing at, 0 for none, from what its spells
// deal to a crowd against what they deal to a few.
func (u *usablesRunner) damageCap(on *proto.RaidSimRequest, facts useFacts, w window) int {
	total := func(n int) float64 {
		r := u.run(on, w, n)
		u.grow(r, int(r.chunk))
		return r.per(r.damage, facts.spells)
	}
	few, crowd := total(usablesMany), total(usablesCrowd)
	if few <= 0 {
		return 0
	}
	if *usablesVerbose {
		fmt.Printf("    %.0f damage a use to %d enemies, %.0f to %d\n", few, usablesMany, crowd, usablesCrowd)
	}
	if reach := int(math.Round(usablesMany * crowd / few)); reach < usablesCrowd-1 {
		return reach
	}
	return 0
}

// manaUses give mana, or make spells cost less of it. The formula has what they add before we run
// dry, so they're worth more than it says on a long fight or against several enemies.
var manaUses = map[int32]bool{
	11819: true, // Second Wind
	11832: true, // Burst of Knowledge
	13937: true, // Headmaster's Charge
	18371: true, // Mindtap Talisman
}

// usablesSlots is where each item type goes on the character.
var usablesSlots = map[proto.ItemType][]proto.ItemSlot{
	proto.ItemType_ItemTypeHead:     {proto.ItemSlot_ItemSlotHead},
	proto.ItemType_ItemTypeNeck:     {proto.ItemSlot_ItemSlotNeck},
	proto.ItemType_ItemTypeShoulder: {proto.ItemSlot_ItemSlotShoulder},
	proto.ItemType_ItemTypeBack:     {proto.ItemSlot_ItemSlotBack},
	proto.ItemType_ItemTypeChest:    {proto.ItemSlot_ItemSlotChest},
	proto.ItemType_ItemTypeWrist:    {proto.ItemSlot_ItemSlotWrist},
	proto.ItemType_ItemTypeHands:    {proto.ItemSlot_ItemSlotHands},
	proto.ItemType_ItemTypeWaist:    {proto.ItemSlot_ItemSlotWaist},
	proto.ItemType_ItemTypeLegs:     {proto.ItemSlot_ItemSlotLegs},
	proto.ItemType_ItemTypeFeet:     {proto.ItemSlot_ItemSlotFeet},
	proto.ItemType_ItemTypeFinger:   {proto.ItemSlot_ItemSlotFinger1, proto.ItemSlot_ItemSlotFinger2},
	proto.ItemType_ItemTypeTrinket:  {proto.ItemSlot_ItemSlotTrinket1, proto.ItemSlot_ItemSlotTrinket2},
	proto.ItemType_ItemTypeWeapon:   {proto.ItemSlot_ItemSlotMainHand},
	proto.ItemType_ItemTypeRanged:   {proto.ItemSlot_ItemSlotRanged},
}

// probe builds the character once with the edit, so core.ItemHasUse knows its items.
func (u *usablesRunner) probe(edit func(*proto.Player)) *core.Character {
	request := u.setup.clone()
	edit(request.Raid.Parties[0].Players[0])
	request.Raid.Parties[0].Players[0].Rotation = u.rot
	character, _ := buildCharacter(request)
	return character
}

// gearSource is an item to equip. weaker is the slot of each pair the set loses less without, where
// a ring or trinket goes.
func (u *usablesRunner) gearSource(id int32, weaker map[proto.ItemType]proto.ItemSlot) (usableSource, bool) {
	item, ok := core.ItemsByID[id]
	slots := usablesSlots[item.Type]
	if !ok || slots == nil {
		return usableSource{}, false
	}
	slot := slots[0]
	if w, ok := weaker[item.Type]; ok {
		slot = w
	}
	worn := equipmentSlots(u.setup.player().Equipment)
	for _, s := range slots {
		if worn[s] != nil && worn[s].Id == id {
			slot = s // a pick stays where it is
		}
	}
	equip := func(p *proto.Player) {
		gear := equipmentSlots(p.Equipment)
		if gear[slot] == nil || gear[slot].Id != id {
			enchant := int32(0)
			if gear[slot] != nil {
				enchant = gear[slot].Enchant
			}
			gear[slot] = &proto.ItemSpec{Id: id, Enchant: enchant}
		}
		if item.HandType == proto.HandType_HandTypeTwoHand {
			gear[proto.ItemSlot_ItemSlotOffHand] = nil
		}
		e := &proto.EquipmentSpec{}
		for _, g := range gear {
			if g == nil {
				g = &proto.ItemSpec{}
			}
			e.Items = append(e.Items, g)
		}
		p.Equipment = e
	}
	action := core.ActionID{}
	if on := u.probe(equip); core.ItemHasUse(id) {
		action, _ = core.ItemUseActionID(id)
		if on.GetInitialMajorCooldown(action).Type.Matches(core.CooldownTypeSurvival) {
			// The sim holds a defensive use (Vigilance Charm's) for a health share, which is never by
			// default. At 1 it goes off as soon as it's ready, like every other use here.
			worn := equip
			equip = func(p *proto.Player) {
				worn(p)
				if p.Cooldowns == nil {
					p.Cooldowns = &proto.Cooldowns{}
				}
				p.Cooldowns.HpPercentForDefensives = 1
			}
		}
	}
	src := usableSource{id: id, name: item.Name, kind: "gear", passive: core.HasItemEffect(id), conditions: core.ItemConditions(id),
		on:     equip,
		useOff: func(p *proto.Player) { equip(p); p.ItemUsesOff = append(p.ItemUsesOff, id) },
		off:    func(p *proto.Player) { equip(p); p.ItemEffectsOff = append(p.ItemEffectsOff, id) },
	}
	if item.Type == proto.ItemType_ItemTypeTrinket {
		src.kind = "trinket"
	}
	src.action = action
	return src, true
}

func consumeSource(c *usableConsume) usableSource {
	off := func(p *proto.Player) { c.clearGroup(p.Consumes) }
	return usableSource{id: c.id, name: c.name, kind: "consumable", action: c.actionID(), consume: c,
		on: func(p *proto.Player) { off(p); c.on(p.Consumes) }, useOff: off, off: off}
}

// usablesListed is the lists' trinkets, and every item on them.
func usablesListed(paths string) (trinkets, all []int32, err error) {
	for _, path := range strings.Split(paths, ",") {
		if path == "" {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, nil, err
		}
		var list struct {
			Slots map[string][]struct {
				ID int32 `json:"id"`
			} `json:"slots"`
		}
		if err := json.Unmarshal(data, &list); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", path, err)
		}
		for slot, entries := range list.Slots {
			for _, e := range entries {
				if slot == "trinket" && !slices.Contains(trinkets, e.ID) {
					trinkets = append(trinkets, e.ID)
				}
				if !slices.Contains(all, e.ID) {
					all = append(all, e.ID)
				}
			}
		}
	}
	slices.Sort(trinkets)
	slices.Sort(all)
	return trinkets, all, nil
}

// sources is everything the file covers: the lists' trinkets, their other items with a use, the
// effects file's items with a use, and the consumables.
func (u *usablesRunner) sources() ([]usableSource, error) {
	trinkets, listed, err := usablesListed(*usablesLists)
	if err != nil {
		return nil, err
	}
	if *usablesEffects != "" {
		data, err := os.ReadFile(*usablesEffects)
		if err != nil {
			return nil, err
		}
		var effects struct {
			Items map[int32]effectsItem `json:"items"`
		}
		if err := json.Unmarshal(data, &effects); err != nil {
			return nil, fmt.Errorf("%s: %w", *usablesEffects, err)
		}
		for id, e := range effects.Items {
			if e.Cooldown != nil && !slices.Contains(listed, id) {
				listed = append(listed, id)
			}
		}
		slices.Sort(listed)
	}
	// A ring or trinket goes in place of the pick the set loses less without.
	weaker := map[proto.ItemType]proto.ItemSlot{}
	at := window{u.duration, u.duration}
	for _, kind := range []proto.ItemType{proto.ItemType_ItemTypeTrinket, proto.ItemType_ItemTypeFinger} {
		slots := usablesSlots[kind]
		var without [2]*usableRun
		for i, slot := range slots {
			without[i] = u.run(u.request(nil, func(p *proto.Player) { p.Equipment.Items[slot] = &proto.ItemSpec{} }), at, 1)
		}
		gain, _ := u.pair(without[1], without[0], *usablesNoise, 6e6)
		weaker[kind] = slots[0]
		if gain > 0 {
			weaker[kind] = slots[1]
		}
	}
	var out []usableSource
	for _, id := range listed {
		src, ok := u.gearSource(id, weaker)
		if ok && (slices.Contains(trinkets, id) || src.action != (core.ActionID{})) {
			out = append(out, src)
		}
	}
	for i := range usablesConsumables {
		out = append(out, consumeSource(&usablesConsumables[i]))
	}
	return out, u.err
}

// writeUsables measures the usables of the setup's gear and writes them to -usables-out.
func writeUsables(s *setup, rot *proto.APLRotation, duration float64) error {
	u := &usablesRunner{setup: s, rot: trinketRotation(rot), duration: duration, runs: map[string]*usableRun{}, started: time.Now()}
	var err error
	if u.client, err = readClientUses(*usablesClient); err != nil {
		return err
	}
	// The gear's slots all filled in, so an edit can index them.
	items := &proto.EquipmentSpec{}
	for _, item := range equipmentSlots(s.player().Equipment) {
		if item == nil {
			item = &proto.ItemSpec{}
		}
		items.Items = append(items.Items, item)
	}
	s.player().Equipment = items
	s.request.Encounter.DurationQuantiles = nil

	old, err := readUsables(*usablesOut)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if *usablesCheckOut != "" {
		if old == nil {
			return fmt.Errorf("no usables file at %s to check", *usablesOut)
		}
		return u.check(old, *usablesCheckOut)
	}
	sources, err := u.sources()
	if err != nil {
		return err
	}
	only := map[int32]bool{}
	for _, id := range strings.Split(*usablesOnly, ",") {
		var v int32
		if _, err := fmt.Sscan(id, &v); err == nil {
			only[v] = true
		}
	}
	file := &usablesFile{Spec: *gearRankSpec, Made: time.Now().Format("2006-01-02"), Sim: *gearRankSim, Client: u.client.Meta.Build, Items: map[string]*usablesItem{}}
	name, _, _ := strings.Cut((*usablesOut)[strings.LastIndex(*usablesOut, "/")+1:], ".usables.json")
	file.List = name
	if *usablesInputs != "" {
		data, err := os.ReadFile(*usablesInputs)
		if err != nil {
			return err
		}
		file.Inputs = data
	}
	if len(only) > 0 && old != nil {
		file = old
	}
	if file != old {
		base := u.run(u.request(nil, nil), window{duration, duration}, 1)
		u.grow(base, 20000)
		sum := 0.0
		for _, v := range base.values {
			sum += v
		}
		file.DPS = math.Round(sum/float64(len(base.values))*10) / 10
	}
	fmt.Printf("usables: %d items on %.1f DPS at %gs, aiming for %g DPS of noise a run\n", len(sources), file.DPS, duration, *usablesNoise)
	for i, src := range sources {
		if len(only) > 0 && !only[src.id] {
			continue
		}
		it, mismatches := u.measure(src)
		if u.err != nil {
			return u.err
		}
		key := keyOf(src.id)
		if old != nil && !*usablesFresh {
			it.keepOld(old.Items[key])
		}
		file.Items[key] = it
		fmt.Printf("  %2d/%d %5s  %s\n", i+1, len(sources), time.Since(u.started).Round(time.Second), it.line())
		for _, m := range mismatches {
			fmt.Printf("    the client differs: %s\n", m)
		}
		u.dropRuns()
	}
	if err := file.write(*usablesOut); err != nil {
		return err
	}
	fmt.Printf("usables: wrote %s, %d items in %s (%.0fM simulated seconds)\n", *usablesOut, len(file.Items), time.Since(u.started).Round(time.Second), u.simSecs/1e6)
	return nil
}

// dropRuns forgets the runs in other gear than the set's, which only one item uses and which hold
// every iteration's DPS. The consumables' runs without them are shared.
func (u *usablesRunner) dropRuns() {
	for key, r := range u.runs {
		if !goproto.Equal(r.request.Raid.Parties[0].Players[0].Equipment, u.setup.player().Equipment) {
			delete(u.runs, key)
		}
	}
}

func (it *usablesItem) line() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%-30s passive %+.1f ± %.1f", it.Name, it.Passive, it.SE.Passive)
	if it.PassiveHits == hitsAll {
		b.WriteString(" on every enemy")
		if it.PassiveCap > 0 {
			fmt.Fprintf(&b, " up to %d", it.PassiveCap)
		}
	}
	if use := it.Use; use != nil {
		fmt.Fprintf(&b, "  use %.0f ± %.0f", use.Damage, it.SE.Damage)
		if use.First != nil {
			fmt.Fprintf(&b, " (first %.0f ± %.0f)", *use.First, it.SE.First)
		}
		if use.Hits == hitsAll {
			b.WriteString(" on every enemy")
			if use.Cap > 0 {
				fmt.Fprintf(&b, " up to %d", use.Cap)
			}
		}
		fmt.Fprintf(&b, ", cost %.0f ± %.0f, every %gs", use.Cost, it.SE.Cost, use.CD)
		if use.Secs > 0 {
			fmt.Fprintf(&b, " for %gs", use.Secs)
		}
		if use.Stat != "" {
			fmt.Fprintf(&b, ", %s %+g", use.Stat, use.Amount)
		}
		if use.Health > 0 {
			fmt.Fprintf(&b, ", %g to us", use.Health)
		}
	}
	for _, c := range it.Conditional {
		fmt.Fprintf(&b, "; %s: passive %+.1f", c.Label, c.Passive)
		if c.Damage != nil {
			fmt.Fprintf(&b, " use %.0f", *c.Damage)
		}
	}
	return b.String()
}
