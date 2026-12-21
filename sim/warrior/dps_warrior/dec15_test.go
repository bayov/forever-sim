package dpswarrior

import (
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// TestDec15MortalStrike: from the 2026-12-15 tuning (core.ForeverDec15Tuning, hotfix push 114967)
// Mortal Strike rank 4 deals 150% of (normalized weapon damage plus 160), the bonus under the percent
// (Warcraft Logs, 2026-12-21); it dealt 100% plus 160 before.
func TestDec15MortalStrike(t *testing.T) {
	for _, c := range []struct {
		day     string
		percent float64
	}{{"", 1.5}, {"2026-12-14", 1.0}} {
		core.ForeverDateForTest(c.day)
		sim, war := newForeverWarriorArmed(t, "30303213032215201", 991014, 0)
		war.AutoAttacks.CancelAutoSwing(sim)
		target := war.CurrentTarget
		target.AddStatDynamic(sim, stats.Armor, -target.GetStat(stats.Armor))
		war.AddStatDynamic(sim, stats.AttackPower, 1000)
		at := war.AttackTables[target.UnitIndex][proto.CastType_CastTypeMainHand]

		spell := war.MortalStrike.Spell
		spell.BonusCritRating -= 200 * core.CritRatingPerCritChance
		w := war.AutoAttacks.MH()
		ap := spell.MeleeAttackPower(target)
		norm := w.NormalizedSwingSpeed * ap / w.AttackPowerPerDPS
		m := spell.AttackerDamageMultiplier(at, false)
		wantLow := c.percent * (w.BaseDamageMin + norm + 160) * m
		wantHigh := c.percent * (w.BaseDamageMax + norm + 160) * m
		gotLow, gotHigh := landedRange(sim, spell, target, 600)
		slack := 1 + 0.01*(wantHigh-wantLow)
		if gotLow < wantLow-1 || gotLow > wantLow+slack || gotHigh > wantHigh+1 || gotHigh < wantHigh-slack {
			t.Errorf("%q: Mortal Strike hits for %.1f to %.1f, want %.1f to %.1f", c.day, gotLow, gotHigh, wantLow, wantHigh)
		}
	}
	core.ForeverDateForTest("")
}
