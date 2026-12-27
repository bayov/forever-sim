//go:build with_db

package common_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/wowsims/classic/sim/common"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// Under Forever Hand of Justice and Heart of Wyrmthalak roll only on a landed hit that deals damage,
// so Sunder Armor or a bleed's landing doesn't roll them, where Classic rolls them on any landed hit
// (user ruling 2026-12-27, Forever's Warcraft Logs: Hand of Justice 0 of 971 lone Sunder Armors
// against 13.8 due; Flame Lash 0 of 420 Death Marks against 35.9; wowsims/forever's
// RequireDamageDealt, EV-0195 and EV-0133).
func TestForeverEquipProcsNeedDamage(t *testing.T) {
	const n = 2000
	for _, item := range []struct {
		name  string
		id    int32
		procs func(s *core.Simulation, c *core.Character) func() int
	}{
		{"Hand of Justice", common.HandOfJustice, func(s *core.Simulation, c *core.Character) func() int {
			// Each proc logs its extra attack; its 2 sec cooldown holds it to one proc here.
			extra := 0
			s.Log = func(message string, vals ...interface{}) {
				if strings.Contains(fmt.Sprintf(message, vals...), "extra main-hand attack") {
					extra++
				}
			}
			return func() int { return extra }
		}},
		{"Heart of Wyrmthalak", common.HeartOfWyrmthalak, func(s *core.Simulation, c *core.Character) func() int {
			flameLash := c.GetSpell(core.ActionID{SpellID: 27656})
			return func() int { return int(flameLash.SpellMetrics()[0].Casts) }
		}},
	} {
		for _, ruleset := range []proto.Ruleset{proto.Ruleset_RulesetForever, proto.Ruleset_RulesetClassic} {
			for _, damage := range []float64{0, 1} {
				specs := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
				for i := range specs {
					specs[i] = &proto.ItemSpec{}
				}
				specs[proto.ItemSlot_ItemSlotMainHand].Id = common.Destiny
				specs[proto.ItemSlot_ItemSlotTrinket1].Id = item.id
				s, c := newWarriorWearing(t, ruleset, specs, proto.MobFamily_MobFamilyUnknown)
				procs := item.procs(s, c)
				mhAuto := c.AutoAttacks.MHAuto()
				for range n {
					c.OnSpellHitDealt(s, mhAuto, &core.SpellResult{Target: s.GetTargetUnit(0), Outcome: core.OutcomeHit, Damage: damage})
				}
				got := procs()
				if want := ruleset == proto.Ruleset_RulesetClassic || damage > 0; want != (got > 0) {
					t.Errorf("%s on %v: %d procs from %d landed hits dealing %.0f, want procs %v", item.name, ruleset, got, n, damage, want)
				}
			}
		}
	}
}
