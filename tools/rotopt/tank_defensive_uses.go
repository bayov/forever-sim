package main

import (
	"fmt"

	"github.com/wowsims/classic/sim/common"
	"github.com/wowsims/classic/sim/core/proto"
)

// The defensive on-use gear a tank can wear in the open phases (item_pool.json). Its use is a
// CooldownTypeSurvival, which the cooldown autocast never presses in a tank score (the score may
// not read the tank's health, core/major_cooldown.go), so a gear search would value the item at
// its stats alone. Each of the bear, paladin, Warden and warrior rotations has a line for each of them, in
// case the set wears it: a line for an item that isn't worn does nothing.
// TestTankDefensiveUses finds the items by their cooldown's type and fails when this list or a
// shipped rotation lacks one.
var tankDefensiveUses = []struct {
	id   int32
	name string
}{
	{common.VigilanceCharm, "Vigilance Charm"},
}

// When each spec presses them: with this many seconds or less of the fight left, 0 as soon as
// they're ready, so at the pull (docs/tank_sim.md, Defensive trinkets, has the measurement).
const (
	bearDefensiveUseAt    = 60
	paladinDefensiveUseAt = 60
	wardenDefensiveUseAt  = 0
	warriorDefensiveUseAt = 60
)

// tankDefensiveUseLines go right above the autocast line.
func tankDefensiveUseLines(at float64) []*proto.APLListItem {
	var when value
	then := "as soon as it's ready"
	if at > 0 {
		when = le(remainingTime(), seconds(at))
		then = fmt.Sprintf("in the last %.0f sec", at)
	}
	var items []*proto.APLListItem
	for _, use := range tankDefensiveUses {
		items = append(items, cast(itemID(use.id), when,
			fmt.Sprintf("When %s is worn, it's pressed %s. Without it ignore the warning on this line.", use.name, then)))
	}
	return items
}
