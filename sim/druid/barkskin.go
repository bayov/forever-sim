package druid

import (
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/stats"
)

// registerBarkskinSpell is Barkskin under Forever (22812, level 44, client 1.60.1.70753): Physical
// damage taken 20% less for 15 sec (effect 1, aura 87 on school mask 1), no cost, a 1 min cooldown
// and the global cooldown (StartRecoveryTime 1500). It has no shapeshift row, so it's cast in any
// form, the bear forms too (Blizzard's class deep dive: "Barkskin ... can be used in form"). It
// doesn't stop auto attack (no such attribute), but under Forever it restarts the swing timer as
// the other restarting instants do, the off hand half a swing (user ruling 2026-12-28; our logs
// show it restarting 47 of 47 times; wowsims/forever EV-0334 lists it too). 1.12's was 20% of all
// damage for 12 sec, caster form only.
func (druid *Druid) registerBarkskinSpell() {
	if druid.Level < 44 {
		return
	}
	actionID := core.ActionID{SpellID: 22812}

	druid.BarkskinAura = druid.RegisterAura(core.Aura{
		Label:    "Barkskin",
		ActionID: actionID,
		Duration: time.Second * 15,
		OnGain: func(aura *core.Aura, _ *core.Simulation) {
			aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexPhysical] *= 0.8
		},
		OnExpire: func(aura *core.Aura, _ *core.Simulation) {
			aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexPhysical] /= 0.8
		},
	})

	flags := core.SpellFlagAPL | core.SpellFlagMagicGCD // Nature in the client: a spell's hasted GCD
	if druid.Env.IsForever() {
		flags |= core.SpellFlagResetAttackSwing
	}

	druid.Barkskin = druid.RegisterSpell(Any, core.SpellConfig{
		ActionID: actionID,
		Flags:    flags,
		Cast: core.CastConfig{
			DefaultCast: core.Cast{GCD: core.GCDDefault},
			CD: core.Cooldown{
				Timer:    druid.NewTimer(),
				Duration: time.Minute,
			},
		},
		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
			druid.BarkskinAura.Activate(sim)
		},
	})
}
