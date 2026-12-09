//go:build with_db

package common_test

import (
	"testing"

	"github.com/wowsims/classic/sim/common"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// Blizzard's hotfixes of 2026-12-08: Iceblade Hacker's and Warblade of Caer Darrow's equips go off only
// on an attack that deals damage, not on a landed non-damaging one such as Sunder Armor.
func TestForeverOnHitNeedsDamage(t *testing.T) {
	for _, c := range []struct {
		name    string
		item    int32
		spellID int32
	}{
		{"Iceblade Hacker", common.IcebladeHacker, 1298414},
		{"Warblade of Caer Darrow", common.WarbladeOfCaerDarrow, 1298499},
	} {
		s, char := newWarriorWith(t, proto.Ruleset_RulesetForever, c.item, proto.MobFamily_MobFamilyUnknown)
		proc := char.GetSpell(core.ActionID{SpellID: c.spellID})
		if proc == nil {
			t.Fatalf("%s: no spell %d", c.name, c.spellID)
		}
		mhAuto := char.AutoAttacks.MHAuto()
		target := s.GetTargetUnit(0)
		char.OnSpellHitDealt(s, mhAuto, &core.SpellResult{Target: target, Outcome: core.OutcomeHit})
		if n := proc.SpellMetrics()[0].Casts; n != 0 {
			t.Errorf("%s: %d casts from a landed hit for no damage, want 0", c.name, n)
		}
		char.OnSpellHitDealt(s, mhAuto, &core.SpellResult{Target: target, Outcome: core.OutcomeHit, Damage: 100})
		if n := proc.SpellMetrics()[0].Casts; n != 1 {
			t.Errorf("%s: %d casts from a landed hit for 100 damage, want 1", c.name, n)
		}
	}
}
