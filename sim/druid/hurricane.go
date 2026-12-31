package druid

import (
	"strconv"
	"time"

	"github.com/wowsims/classic/sim/core"
)

// Forever's Hurricane (1.60.1.70338, wago.tools): every tick is its own spell (1278965,
// 1278968, 1278759) with 68 + 0.2, 98 + 0.2 and 132 + 0.3 a level (1.12 has 70, 100 and 134),
// the same 3% coefficient a tick, and no cooldown (1.12 has 1 min).
func (druid *Druid) registerHurricaneSpell() {
	ranks := []struct {
		level      int32
		spellID    int32
		manaCost   float64
		scaleLevel int32
		damage     float64
		scale      float64
	}{
		{level: 40, spellID: 16914, manaCost: 880, scaleLevel: 46, damage: 68, scale: 0.2},
		{level: 50, spellID: 17401, manaCost: 1180, scaleLevel: 56, damage: 98, scale: 0.2},
		{level: 60, spellID: 17402, manaCost: 1495, scaleLevel: 66, damage: 132, scale: 0.3},
	}

	// Under Forever each wave is a direct-damage spell of its own (1278965, 1278968, 1278759) that
	// rolls hit and crit, at the druid's spell crit for x1.5 (x2.0 with Vengeance 5/5): a direct hit
	// crits unless its row is Can't Crit (Attributes_2 0x20000000), which these aren't, as in
	// wowsims/forever (hurricane.go, OutcomeMagicHitAndCrit when the tick rank can crit). User ruling
	// 2026-12-31, Forever's Warcraft Logs of Dec 18 to 29: rank 3's 1278759 crits 21.9% [20.4, 23.3]
	// of 36,265 hits by 31 druids (our raw logs before Dec 17: 11.2% [9.7, 13.9] of 3,256), and on
	// 10 druids 22.8% against their Starfire's 21.5% (+1.3 [-0.5, +2.8]). Until then they rolled
	// hit but never crit (SpellFlagNoPeriodicCrit, read off the rows' missing
	// SPELL_ATTR8_PERIODIC_CAN_CRIT, which only a periodic aura's ticks need). A wave is a tick in
	// the sim, so its crits reach no OnSpellHitDealt listener and give no Nature's Grace, as in the
	// logs (0 of 3,921 lone Hurricane crits against 2,589 of 2,682 Wrath and Starfire crits) and in
	// wowsims/forever (talents_balance.go leaves Hurricane's waves out).
	flags := SpellFlagOmen | core.SpellFlagChanneled | core.SpellFlagBinary | core.SpellFlagAPL
	tickRollsHit := druid.Env.IsForever()

	for i, rank := range ranks {
		if druid.Level < rank.level {
			break
		}

		damage := rank.damage + float64(min(druid.Level, rank.scaleLevel)-rank.level)*rank.scale
		spell := druid.RegisterSpell(Humanoid|Moonkin, core.SpellConfig{
			ActionID:    core.ActionID{SpellID: rank.spellID},
			SpellSchool: core.SpellSchoolNature,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskSpellDamage,
			Flags:       flags,

			PushbackReduction: druid.naturesFocusChance(),

			RequiredLevel: int(rank.level),
			Rank:          i + 1,

			ManaCost: core.ManaCostOptions{
				FlatCost: rank.manaCost,
			},
			Cast: core.CastConfig{
				DefaultCast: core.Cast{
					GCD: core.GCDDefault,
				},
			},

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			Dot: core.DotConfig{
				IsAOE: true,
				Aura: core.Aura{
					Label: "Hurricane" + druid.Label + strconv.Itoa(i+1),
				},
				NumberOfTicks: 10,
				TickLength:    time.Second * 1,
				// Cast speed doesn't shorten the waves: 10 waves 1 s apart over 10 s, haste or not (user
				// ruling 2026-12-30). In Forever's Warcraft Logs of Dec 18 to 29, two audits (26 druids, about
				// 900 channels), the waves come 1000.0 ms [999.3, 1000.4] apart, 10 to a full channel;
				// druids at 15% cast speed 1000.4 ms (hasted would be about 870 ms and 11 waves), with
				// Nature's Grace up 1000.3 ms, and a wave hits as hard hasted as not (0.9999 [0.9997,
				// 1.0003]). Our logs of Nov 7 to Dec 12 had them hasted, 0.85 to 0.87 s and 11 waves, as ours
				// did from the user's ruling of 2026-11-18 to 2026-12-30; wowsims/forever's hurricane.go
				// still hastes them.
				BonusCoefficient: 0.03,

				OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
					dot.Snapshot(target, damage, isRollover)
				},
				OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
					outcome := core.Ternary(tickRollsHit, dot.OutcomeMagicHitAndTick, dot.OutcomeTick)
					for _, aoeTarget := range sim.Encounter.ActiveTargetUnits {
						dot.CalcAndDealPeriodicSnapshotDamage(sim, aoeTarget, outcome)
					}
				},
			},

			ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
				druid.AutoAttacks.CancelAutoSwing(sim)
				spell.AOEDot().Apply(sim)
			},
		})

		druid.Hurricane = append(druid.Hurricane, spell)
	}
}
