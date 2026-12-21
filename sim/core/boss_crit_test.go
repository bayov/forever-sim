package core

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// TestForeverBossCrit checks the chance a mob's white swing crits a level 60 player under Forever
// (newWeaponAttackTable, docs/tank_sim.md, Forever's boss crit): a level 63 raid boss crits at
// Classic's 5.6% less 0.04% a Defense point past 300, as the Warcraft Logs tank kills show, while a
// lower mob crits only by the level gap, 0.2% a level, as the leveling logs show. Target.classic_crit
// forces Classic's at any level, Target.forever_crit the normal mobs' rule at 63 too.
func TestForeverBossCrit(t *testing.T) {
	cases := []struct {
		name                     string
		ruleset                  proto.Ruleset
		mobLevel                 int32
		classicCrit, foreverCrit bool
		bonusDefense             float64
		want                     float64 // percent
	}{
		{"raid boss", proto.Ruleset_RulesetForever, 63, false, false, 0, 5.6},
		{"raid boss at 400 Defense", proto.Ruleset_RulesetForever, 63, false, false, 100, 1.6},
		{"raid boss at 440 Defense", proto.Ruleset_RulesetForever, 63, false, false, 140, 0},
		{"raid boss at 460 Defense", proto.Ruleset_RulesetForever, 63, false, false, 160, 0},
		{"level 62", proto.Ruleset_RulesetForever, 62, false, false, 0, 0.4},
		{"level 62 at 310 Defense", proto.Ruleset_RulesetForever, 62, false, false, 10, 0},
		{"level 60", proto.Ruleset_RulesetForever, 60, false, false, 0, 0},
		{"level 58", proto.Ruleset_RulesetForever, 58, false, false, 0, 0},
		// forever_crit: the sim's rule before the logs, 0.6% at 63 and gone at 315 Defense.
		{"raid boss, forever_crit", proto.Ruleset_RulesetForever, 63, false, true, 0, 0.6},
		{"raid boss, forever_crit, 310 Defense", proto.Ruleset_RulesetForever, 63, false, true, 10, 0.2},
		{"raid boss, forever_crit, 315 Defense", proto.Ruleset_RulesetForever, 63, false, true, 15, 0},
		// classic_crit: Classic's at any level, and it wins over forever_crit.
		{"level 62, classic_crit", proto.Ruleset_RulesetForever, 62, true, false, 0, 5.4},
		{"level 60, classic_crit", proto.Ruleset_RulesetForever, 60, true, false, 0, 5},
		{"raid boss, both", proto.Ruleset_RulesetForever, 63, true, true, 0, 5.6},
		// Classic's ruleset ignores both.
		{"Classic, level 62", proto.Ruleset_RulesetClassic, 62, false, false, 0, 5.4},
		{"Classic, raid boss, forever_crit", proto.Ruleset_RulesetClassic, 63, false, true, 0, 5.6},
	}
	for _, c := range cases {
		env := &Environment{Ruleset: c.ruleset}
		attacker := &Unit{Type: EnemyUnit, Level: c.mobLevel, Env: env, stats: stats.Stats{}}
		attacker.PseudoStats.ClassicCrit = c.classicCrit
		attacker.PseudoStats.ForeverCrit = c.foreverCrit
		defender := &Unit{Type: PlayerUnit, Level: 60, Env: env, stats: stats.Stats{}}
		defender.stats[stats.Defense] = c.bonusDefense * DefenseRatingPerDefense
		table := NewAttackTable(attacker, defender, nil)

		// The combat roll's own crit chance: a roll of 1 never crits, and leaves the chance it added.
		result := &SpellResult{Target: defender, Damage: 1}
		chance := 0.0
		if result.applyEnemyAttackTableCrit(&Spell{}, table, 1, &chance, false) {
			t.Fatalf("%s: a roll of 1 crit", c.name)
		}
		if math.Abs(100*chance-c.want) > 1e-9 {
			t.Errorf("%s: crit %.3f%%, want %.3f%%", c.name, 100*chance, c.want)
		}
	}
}
