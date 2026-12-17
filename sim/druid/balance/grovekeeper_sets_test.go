package balance

import (
	"math"
	"slices"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// TestGrovekeeperFourPieceStats: four pieces of each Tier 1 druid set give its 4-piece stats over
// three pieces, less what the fourth piece's own stats give alone (the legs' Strength feeds attack
// power). Eclipse and Ferocity carry push 114864's second 4-piece bonus (+14 spell damage and
// healing, +24 attack power), Raiment its 26 healing and 9 damage, Rage 1.2% expertise.
func TestGrovekeeperFourPieceStats(t *testing.T) {
	for _, c := range []struct {
		name                  string
		head, shoulder, chest int32
		legs                  int32
		want                  stats.Stats
	}{
		{"Grovekeeper Eclipse", 280998, 280999, 281000, 281001, stats.Stats{stats.SpellDamage: 14, stats.HealingPower: 14}},
		{"Grovekeeper Ferocity", 280992, 280993, 280994, 280995, stats.Stats{stats.AttackPower: 24, stats.RangedAttackPower: 24}},
		{"Grovekeeper Raiment", 280977, 280976, 280974, 280971, stats.Stats{stats.HealingPower: 17, stats.SpellPower: 9}},
		{"Grovekeeper Rage", 280986, 280987, 280988, 280989, stats.Stats{stats.Expertise: 1.2 * core.ExpertiseRatingPerExpertiseChance}},
	} {
		wearing := func(head, shoulder, chest, legs int32) (*BalanceDruid, stats.Stats) {
			_, moonkin := newMoonkinSimWearing(t, map[proto.ItemSlot]int32{
				proto.ItemSlot_ItemSlotHead:     head,
				proto.ItemSlot_ItemSlotShoulder: shoulder,
				proto.ItemSlot_ItemSlotChest:    chest,
				proto.ItemSlot_ItemSlotLegs:     legs,
			})
			return moonkin, moonkin.GetStats()
		}
		_, none := wearing(0, 0, 0, 0)
		_, legsAlone := wearing(0, 0, 0, c.legs)
		_, three := wearing(c.head, c.shoulder, c.chest, 0)
		moonkin, four := wearing(c.head, c.shoulder, c.chest, c.legs)
		if names := moonkin.GetActiveSetBonusNames(); !slices.Contains(names, c.name+" (4pc)") {
			t.Errorf("%s: active set bonuses %v, want the 4 piece", c.name, names)
		}
		for _, stat := range []stats.Stat{stats.SpellDamage, stats.HealingPower, stats.SpellPower, stats.AttackPower, stats.RangedAttackPower, stats.Expertise} {
			if got := four[stat] - three[stat] - (legsAlone[stat] - none[stat]); math.Abs(got-c.want[stat]) > 1e-6 {
				t.Errorf("%s: the 4 piece gives %.2f %s, want %.2f", c.name, got, stat.StatName(), c.want[stat])
			}
		}
	}
}
