package main

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// gearSet is one set of gear we wore in the window, and the stretches of the window we wore it.
//
// The user's addon swaps trinkets all through a fight (an on-use trinket goes on when its use is
// ready and comes off after), and BayovCore's history records each swap. So the report sims the
// window once for each set of gear, with the casts and the swings of the whole window, and keeps
// only what that sim did while the log wore that set. Together the sets' sims cover the window
// once, each moment in the gear the log had then.
//
// We sim the whole window for each set, not only its own stretches, so the swing timer, the
// totems, the buffs and the DoTs carry over a swap the way they do in game. What a sim can't
// carry over is a use's buff from a trinket that the set doesn't wear: we use Smokey's Lighter,
// swap it out, and its buff stays up. The buff is in the log, so the set without the trinket
// takes it from the log like a buff from others (windowBuffs).
type gearSet struct {
	ex   *export
	char *character
	// spans are the stretches of the window in this gear, from the window's start. The first
	// set's starts before the window and the last one's ends after it.
	spans [][2]time.Duration
	// simSpells are the spells its sim can cast (simSpellIDs), and steps the buffs from others
	// on us (windowBuffs), which leave out what its sim casts itself.
	simSpells map[int32]bool
	steps     []buffStep
}

// gearSwapLag is how long after a gear swap BayovCore records it, usually. It waits for 2
// seconds of quiet (SETTLE in its Modules/Export.lua), so we put the swap 2 seconds before the
// record.
const gearSwapLag = 2 * time.Second

// gearSets splits the window into the sets of gear we wore in it, from the character's exports
// around it (exportsAround). Only a swap between two history records has a time we know, so a
// pasted export or a record of another change doesn't start a set. With no swap in the window,
// it's one set of ex, the export logcheck picks by default.
//
// A set we wore more than once (Heart of Wyrmthalak, then Smokey's Lighter, then Heart again) is
// one set with more stretches, so a window with many swaps between a few trinkets still takes a
// few sims. Each set takes the export of its first stretch.
//
// follows says the sets follow every gear swap between two history records in the window. It's
// true with one set too, when the only swap is at the window's start (ex has that gear) or there
// is none. It's false when no export comes before the window, so we can't follow from its start.
func gearSets(around []*export, ex *export, from, to time.Time) (sets []*gearSet, follows bool) {
	if len(around) == 0 || around[0].time.After(from) {
		return []*gearSet{{ex: ex}}, false
	}
	gearKey := func(e *export) string {
		var parts []string
		for _, item := range e.Gear {
			parts = append(parts, fmt.Sprintf("%d:%d", item.ID, item.Enchant))
		}
		return strings.Join(parts, ",")
	}
	byKey := map[string]*gearSet{}
	current := around[0]
	start := time.Duration(-1 << 62)
	end := func(set *gearSet, at time.Duration) {
		set.spans = append(set.spans, [2]time.Duration{start, at})
		start = at
	}
	setOf := func(e *export) *gearSet {
		set := byKey[gearKey(e)]
		if set == nil {
			set = &gearSet{ex: e}
			byKey[gearKey(e)] = set
			sets = append(sets, set)
		}
		return set
	}
	set := setOf(current)
	for i := 1; i < len(around); i++ {
		a, b := around[i-1], around[i]
		swap := b.time.Add(-gearSwapLag)
		if !swap.Before(to) {
			break
		}
		if !a.history || !b.history || len(gearChanges(a, b)) == 0 {
			continue
		}
		// A swap in the window's first seconds starts it in the new gear.
		if at := swap.Sub(from); at > 0 {
			end(set, at)
		}
		set = setOf(b)
	}
	end(set, 1<<62)
	sets = slices.DeleteFunc(sets, func(set *gearSet) bool { return len(set.spans) == 0 })
	if len(sets) == 1 {
		return []*gearSet{{ex: ex}}, true
	}
	return sets, true
}

// share is how much of the window from start to end the set covers.
func (set *gearSet) share(window time.Duration) time.Duration {
	var total time.Duration
	for _, s := range set.spans {
		total += min(s[1], window) - max(s[0], 0)
	}
	return total
}

// wears says whether we wore the set at this time from the window's start. A set with no spans
// is the only one, so it's always on.
func (set *gearSet) wears(at time.Duration) bool {
	if len(set.spans) == 0 {
		return true
	}
	for _, s := range set.spans {
		if at >= s[0] && at < s[1] {
			return true
		}
	}
	return false
}

// planFor is the plan of one mob level for one set: its own buffs from others, the casts its sim
// knows or that we cast while wearing it, and only its stretches recorded.
func (set *gearSet) planFor(p *plan, tables *clientTables) *plan {
	q := *p
	q.buffs = nil
	for _, step := range set.steps {
		q.buffs = append(q.buffs, timedStats{at: step.at, stats: tables.buffTotal(step.ids, step.levels, set.char.unbuffed, set.char.camp)})
	}
	if len(set.spans) == 0 {
		return &q
	}
	q.casts = nil
	for _, c := range p.casts {
		// A trinket's use we cast while wearing another set fails in this set's sim, but it
		// isn't this set's to report.
		if set.simSpells[c.spellID] || set.wears(c.at) {
			q.casts = append(q.casts, c)
		}
	}
	q.record = set.spans
	return &q
}

// replaySets replays the plan in each set and puts together what each did in its own
// stretches. The runs add up to one window, so the result counts the iterations once.
func replaySets(sets []*gearSet, p *plan, tables *clientTables, iterations int) (*tallies, *replayStats) {
	total := newTallies()
	stats := &replayStats{failed: map[string]int{}, missing: map[string]int32{}}
	known := map[int32]bool{}
	for _, set := range sets {
		for id := range set.simSpells {
			known[id] = true
		}
	}
	for _, set := range sets {
		t, s := replay(set.char.player, set.planFor(p, tables), iterations)
		total.merge(t)
		stats.cast += s.cast
		stats.late += s.late
		for name, n := range s.failed {
			stats.failed[name] += n
		}
		for name, id := range s.missing {
			if len(sets) == 1 || !known[id] {
				stats.missing[name] = id
			}
		}
	}
	total.iterations = iterations
	return total, stats
}

// setLines lists the sets for the header: each one's share of the window and what it wears
// that the first one doesn't.
func setLines(sets []*gearSet, window time.Duration) []string {
	var lines []string
	for i, set := range sets {
		what := "the gear at the window's start"
		if i > 0 {
			what = strings.Join(gearChanges(sets[0].ex, set.ex), ", ")
		}
		var starts []string
		for _, s := range set.spans {
			if s[0] > 0 && s[0] < window {
				starts = append(starts, s[0].Round(time.Second).String())
			}
		}
		line := fmt.Sprintf("set %d, %s of the window: %s", i+1, set.share(window).Round(time.Second), what)
		if len(starts) > 0 && len(starts) <= 6 {
			line += " (from " + strings.Join(starts, ", ") + " in)"
		} else if len(starts) > 6 {
			line += fmt.Sprintf(" (%d stretches)", len(set.spans))
		}
		lines = append(lines, line)
	}
	return lines
}
