package core

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// TestForeverBossCrit checks the chance a mob's white swing crits a level 60 player under Forever
// (newWeaponAttackTable, docs/tank_sim.md, Forever's boss crit): from 2026-12-02 (ForeverDec2MobCrit)
// every mob crits at Classic's 5% plus 0.2% a level above us, less 0.04% a Defense point past 300,
// whatever its level, as the user's own logs show for world and dungeon mobs and Warcraft Logs for
// raid bosses, their adds and trash. Before that day, or with Target.forever_crit, a mob crits only by
// the level gap, 0.2% a level. Target.classic_crit wins over both.
func TestForeverBossCrit(t *testing.T) {
	defer ForeverDateForTest("")
	cases := []struct {
		name                     string
		ruleset                  proto.Ruleset
		date                     string // FOREVER_DATE, empty for today
		mobLevel                 int32
		classicCrit, foreverCrit bool
		bonusDefense             float64
		want                     float64 // percent
	}{
		{"raid boss", proto.Ruleset_RulesetForever, "", 63, false, false, 0, 5.6},
		{"raid boss at 400 Defense", proto.Ruleset_RulesetForever, "", 63, false, false, 100, 1.6},
		{"raid boss at 440 Defense", proto.Ruleset_RulesetForever, "", 63, false, false, 140, 0},
		{"raid boss at 460 Defense", proto.Ruleset_RulesetForever, "", 63, false, false, 160, 0},
		// Raid adds and trash, dungeon mobs and world mobs, at any level: Classic's.
		{"level 62 raid trash", proto.Ruleset_RulesetForever, "", 62, false, false, 0, 5.4},
		{"level 61 raid add", proto.Ruleset_RulesetForever, "", 61, false, false, 0, 5.2},
		{"level 61 raid add at 350 Defense", proto.Ruleset_RulesetForever, "", 61, false, false, 50, 3.2},
		{"level 60 dungeon elite", proto.Ruleset_RulesetForever, "", 60, false, false, 0, 5},
		{"level 58 dungeon mob", proto.Ruleset_RulesetForever, "", 58, false, false, 0, 4.6},
		{"level 55 world mob", proto.Ruleset_RulesetForever, "", 55, false, false, 0, 4},
		{"level 61 raid add on 2026-12-02", proto.Ruleset_RulesetForever, "2026-12-02", 61, false, false, 0, 5.2},
		// Before 2026-12-02: only the level gap, for every mob.
		{"level 62 before 2026-12-02", proto.Ruleset_RulesetForever, "2026-12-01", 62, false, false, 0, 0.4},
		{"level 62 at 310 Defense before 2026-12-02", proto.Ruleset_RulesetForever, "2026-12-01", 62, false, false, 10, 0},
		{"level 60 before 2026-12-02", proto.Ruleset_RulesetForever, "2026-12-01", 60, false, false, 0, 0},
		{"level 58 before 2026-12-02", proto.Ruleset_RulesetForever, "2026-12-01", 58, false, false, 0, 0},
		{"raid boss before 2026-12-02", proto.Ruleset_RulesetForever, "2026-12-01", 63, false, false, 0, 0.6},
		// forever_crit: the old rule on any day. On a raid boss, the sim's rule before the logs: 0.6%
		// at 63 and gone at 315 Defense.
		{"level 62, forever_crit", proto.Ruleset_RulesetForever, "", 62, false, true, 0, 0.4},
		{"level 58, forever_crit", proto.Ruleset_RulesetForever, "", 58, false, true, 0, 0},
		{"raid boss, forever_crit", proto.Ruleset_RulesetForever, "", 63, false, true, 0, 0.6},
		{"raid boss, forever_crit, 310 Defense", proto.Ruleset_RulesetForever, "", 63, false, true, 10, 0.2},
		{"raid boss, forever_crit, 315 Defense", proto.Ruleset_RulesetForever, "", 63, false, true, 15, 0},
		// classic_crit: Classic's on any day, and it wins over forever_crit.
		{"level 62, classic_crit, before 2026-12-02", proto.Ruleset_RulesetForever, "2026-12-01", 62, true, false, 0, 5.4},
		{"level 60, both", proto.Ruleset_RulesetForever, "", 60, true, true, 0, 5},
		{"raid boss, both", proto.Ruleset_RulesetForever, "", 63, true, true, 0, 5.6},
		// Classic's ruleset ignores both, and the date.
		{"Classic, level 62", proto.Ruleset_RulesetClassic, "", 62, false, false, 0, 5.4},
		{"Classic, level 60, forever_crit", proto.Ruleset_RulesetClassic, "", 60, false, true, 0, 5},
		{"Classic, raid boss, before 2026-12-02", proto.Ruleset_RulesetClassic, "2026-12-01", 63, false, false, 0, 5.6},
	}
	for _, c := range cases {
		ForeverDateForTest(c.date)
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

// TestForeverBossAbilityCritByDate checks foreverSpecialCrits: a level 63 raid boss's melee abilities
// never crit from 2026-12-02, and crit on their table before it (the old rule) or with either switch; a
// lower mob's always roll their table.
func TestForeverBossAbilityCritByDate(t *testing.T) {
	defer ForeverDateForTest("")
	env := &Environment{Ruleset: proto.Ruleset_RulesetForever}
	boss := &Unit{Type: EnemyUnit, Level: 63, Env: env}
	add := &Unit{Type: EnemyUnit, Level: 61, Env: env}
	ForeverDateForTest("")
	if foreverSpecialCrits(boss) || !foreverSpecialCrits(add) {
		t.Errorf("today: boss abilities crit %v (want false), add's %v (want true)", foreverSpecialCrits(boss), foreverSpecialCrits(add))
	}
	ForeverDateForTest("2026-12-01")
	if !foreverSpecialCrits(boss) {
		t.Error("before 2026-12-02 a boss's abilities don't crit")
	}
}
