package main

import (
	"fmt"
	"slices"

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
	{common.DefendersGripStabilizer, "Defender's Grip Stabilizer"},
	{common.LuckyShovelnoseTuft, "Lucky Shovelnose Tuft"},
	{common.ToySoldier, "Toy Soldier"},
	{common.SmokingHeart, "Smoking Heart of the Mountain"},
	{common.Prismcharm, "Prismcharm"},
	{common.GlimmeringMithrilInsignia, "Glimmering Mithril Insignia"},
	{common.SeedOfEternity, "Seed of Eternity"},
	{common.MarkOfTyranny, "Mark of Tyranny"},
	{common.ArenaGrandMaster, "Arena Grand Master"},
	{common.MarkOfResolution, "Mark of Resolution"},
	{common.TalismanOfArathor, "Talisman of Arathor"},
	{common.DefilersTalisman, "Defiler's Talisman"},
	{common.TalismanOfArathor48, "Talisman of Arathor (level 48)"},
	{common.DefilersTalisman48, "Defiler's Talisman (level 48)"},
	{common.Lifestone, "Lifestone"},
	{common.AnkhOfLife, "Ankh of Life"},
	{common.BehemothBones, "Behemoth Bones"},
	{common.MajorRecombobulator, "Major Recombobulator"},
}

// defensiveUseTiming is when a spec presses them: with at seconds or less of the fight left, 0 as
// soon as they're ready, so at the pull. The atPull items go off at the pull whatever at is. A spec
// with only has lines for those items alone.
type defensiveUseTiming struct {
	at     float64
	atPull []int32
	only   []int32
}

// Each spec's best timing on the tank score (docs/tank_sim.md, Defensive trinkets, has the
// measurement). The paladin's block is worth more at the pull, where the threat of what it blocks
// counts most.
var (
	bearDefensiveUses    = defensiveUseTiming{at: 60}
	paladinDefensiveUses = defensiveUseTiming{at: 60, atPull: []int32{common.DefendersGripStabilizer}}
	wardenDefensiveUses  = defensiveUseTiming{at: 0}
	// The warrior's rotations have Vigilance Charm's line alone: the other uses' best timing isn't
	// measured on them yet.
	warriorDefensiveUseAt = defensiveUseTiming{at: 60, only: []int32{common.VigilanceCharm}}
)

func (t defensiveUseTiming) has(id int32) bool {
	return len(t.only) == 0 || slices.Contains(t.only, id)
}

// tankDefensiveUseLines go right above the autocast line.
func tankDefensiveUseLines(timing defensiveUseTiming) []*proto.APLListItem {
	var items []*proto.APLListItem
	for _, use := range tankDefensiveUses {
		if !timing.has(use.id) {
			continue
		}
		var when value
		then := "as soon as it's ready"
		if timing.at > 0 && !slices.Contains(timing.atPull, use.id) {
			when = le(remainingTime(), seconds(timing.at))
			then = fmt.Sprintf("in the last %.0f sec", timing.at)
		}
		items = append(items, cast(itemID(use.id), when,
			fmt.Sprintf("When %s is worn, it's pressed %s. Without it ignore the warning on this line.", use.name, then)))
	}
	return items
}
