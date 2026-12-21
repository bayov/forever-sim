//go:build with_db

package common_test

import (
	"testing"
	"time"

	"github.com/wowsims/classic/sim/common"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// The Left Tusk of Umbrinoth's Shadowflame proc only goes off against Demons. 2000 Fire Blasts
// at 2.8 PPM on the 1.5 sec global cooldown give about 140 procs against a Demon, and none against
// anything else.
func TestForeverLeftTuskOfUmbrinoth(t *testing.T) {
	for _, c := range []struct {
		mobType proto.MobType
		min     int32
		max     int32
	}{
		{proto.MobType_MobTypeHumanoid, 0, 0},
		{proto.MobType_MobTypeDemon, 90, 200},
	} {
		s, m := newForeverMage(t, common.LeftTuskOfUmbrinoth)
		m.CurrentTarget.MobType = c.mobType
		proc := m.GetSpell(core.ActionID{SpellID: 1309321})
		if proc == nil {
			t.Fatal("no Left Tusk of Umbrinoth proc spell")
		}
		var fireBlast *core.Spell
		for _, rank := range m.FireBlast {
			if rank != nil {
				fireBlast = rank
			}
		}
		refill := &core.ResourceMetrics{Type: proto.ResourceType_ResourceTypeMana}
		for range 2000 {
			s.CurrentTime += 10 * time.Second
			m.AddMana(s, m.MaxMana(), refill)
			if !fireBlast.Cast(s, m.CurrentTarget) {
				t.Fatal("Fire Blast didn't cast")
			}
		}
		casts := proc.SpellMetrics()[m.CurrentTarget.UnitIndex].Casts
		if casts < c.min || casts > c.max {
			t.Errorf("%s: %d procs, want %d to %d", c.mobType, casts, c.min, c.max)
		}
	}
}
