package main

import (
	"fmt"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// Uses against several mobs (docs/bis_lists.md). A dungeon pull is often several mobs, and some
// uses hit them all: Smokey's Lighter breathes fire in a cone, and Chained Essence of Eranikus
// leaves a poison cloud. The list is ranked on one boss, where they hit only the boss.
//
// So with -use-aoe-targets 4 an item with a use gets one more conditional rank, "vs 4 mobs". Only
// its use counts against the 4 mobs: the use runs at -use-dur fight 4 copies of the boss, all
// alive for the whole fight, and the rest of the score stays on the one boss at -durs. That is
// what the use adds on a pull, and we don't switch the rotation or the gear to an AoE build for
// it. The rotation still hits the 4 mobs where it can (Magma Totem, Fire Nova), but a use value
// is the run with the use less the run without it, both against the 4 mobs, so that part
// cancels out. What stays is what the use adds to the AoE damage. A haste use like Manual Crowd
// Pummeler's gains a few DPS that way, since more swings give more Dragonbreath Chili procs, and
// the chili's fire hits all 4 mobs.
//
// Most uses gain little or nothing on 4 mobs. A line for them would only repeat the normal rank,
// so an item gets the line only when its use is worth more than useMinGain more against the 4
// mobs than against the boss.
//
// Uses on a boss. The user's fights are DUR long (170s since 2026-12-21), but a use counts for
// what it adds on the -use-dur fight (90s), for the short pulls and the 30s equip cooldown a
// swapped in usable item gets. On a boss we have the item on from the pull and the fight is long,
// so with -use-boss-dur 170 an item with a use gets the conditional rank "vs boss" too. Its use
// counts on a fight of that length, against the same one boss, and the rest of the score stays at
// -durs. A long cooldown use can be worth less on the longer fight (one press in 90s, and
// still one in 170s), so the item gets the line only when its use is worth more than useMinGain more there,
// as for the mobs.

// useMinGain is how much more a use must be worth under a use condition ("vs N mobs", "vs boss")
// than on its normal fight before its item gets the line. Use values are about 0.1 to 0.3 DPS
// apart from one run to the next at -use-iters (2026-11-20), so a gain over 1 DPS is real.
const useMinGain = 1.0

// bisCondition is a condition the BiS list ranks an item under: one of the sim's item conditions
// (vs Undead, in snow), its use against several mobs, or its use on a boss.
type bisCondition struct {
	item core.ItemCondition
	// useTargets is how many mobs the use runs fight, for the "vs N mobs" condition. 0 for the
	// others.
	useTargets int
	// useDur is the length of the use runs' fight, for the "vs boss" condition. 0 for the
	// others, whose use runs are at -use-dur.
	useDur float64
}

func (c bisCondition) label() string {
	if c.useTargets > 0 {
		return fmt.Sprintf("vs %d mobs", c.useTargets)
	}
	if c.useDur > 0 {
		return "vs boss"
	}
	return c.item.Label
}

// onUse says the condition changes only how the use is valued ("vs N mobs", "vs boss"), so only
// an item with a use is ranked under it, and only gets the line when its use gains (useGains).
func (c bisCondition) onUse() bool {
	return c.useTargets > 0 || c.useDur > 0
}

// useConditions is the use conditions that are on: "vs N mobs" with -use-aoe-targets, and "vs
// boss" with -use-boss-dur.
func useConditions() []bisCondition {
	var out []bisCondition
	if *useAoeTargets > 0 {
		out = append(out, bisCondition{useTargets: *useAoeTargets})
	}
	if *useBossDur > 0 {
		out = append(out, bisCondition{useDur: *useBossDur})
	}
	return out
}

// itemBisConditions is the conditions the item is ranked under, but not the ones the fight
// already meets: its item conditions, and the use conditions when it has a use. The item must
// have been in a sim run before, so core.ItemHasUse knows it.
func itemBisConditions(id int32, encounter *proto.Encounter) []bisCondition {
	var out []bisCondition
	for _, c := range core.ItemConditions(id) {
		if !c.MetBy(encounter) {
			out = append(out, bisCondition{item: c})
		}
	}
	if core.ItemHasUse(id) {
		out = append(out, useConditions()...)
	}
	return out
}

// meet sets up the runs we prepare next with the condition met, on the fight's own encounter.
// The zero condition sets the fight back as it was.
func (s *searcher) meet(c bisCondition, encounter *proto.Encounter) {
	s.setup.request.Encounter = encounter
	if c.item != (core.ItemCondition{}) {
		s.setup.request.Encounter = c.item.Apply(encounter)
	}
	s.useTargets = c.useTargets
	s.useRunDur = c.useDur
}

// useGains says whether a use worth normal on its normal fight gains enough under a use
// condition, where it is worth met, to get the condition's line.
func useGains(normal, met float64) bool {
	return met-normal > useMinGain
}
