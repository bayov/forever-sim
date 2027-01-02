package dpswarrior

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
	"github.com/wowsims/classic/sim/warrior"
)

// newForeverWarrior builds a naked level 60 Tauren warrior with no rotation (no racial procs), so
// only what a test does happens.
func newForeverWarrior(t *testing.T, talents string) (*core.Simulation, *warrior.Warrior) {
	player := &proto.Player{
		Race:          proto.Race_RaceTauren,
		Class:         proto.Class_ClassWarrior,
		Level:         60,
		Equipment:     &proto.EquipmentSpec{},
		TalentsString: talents,
		Rotation:      &proto.APLRotation{},
		Spec:          &proto.Player_Warrior{Warrior: &proto.Warrior{Options: &proto.Warrior_Options{}}},
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{core.NewDefaultTarget()}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(*DpsWarrior).GetWarrior()
}

// newForeverWarriorArmed is newForeverWarrior with weapons: the synthetic Fury main hand and off
// hand (991014, a 2.8 sec sword, and 991015, a 1.7 sec axe) or the synthetic Arms two-hander
// (991016, a 3.7 sec axe).
func newForeverWarriorArmed(t *testing.T, talents string, mainHand, offHand int32) (*core.Simulation, *warrior.Warrior) {
	return newForeverWarriorTargets(t, talents, mainHand, offHand, 1)
}

// newForeverWarriorTargets is newForeverWarriorArmed against numTargets bosses.
func newForeverWarriorTargets(t *testing.T, talents string, mainHand, offHand int32, numTargets int) (*core.Simulation, *warrior.Warrior) {
	return newForeverWarriorRaidDamage(t, talents, mainHand, offHand, numTargets, nil)
}

// newForeverWarriorRaidDamage is newForeverWarriorTargets with these raid damage events on the
// first boss and, with any, the warrior tanking it.
func newForeverWarriorRaidDamage(t *testing.T, talents string, mainHand, offHand int32, numTargets int, raidDamage []*proto.RaidDamageEvent) (*core.Simulation, *warrior.Warrior) {
	// Bosses that swing, for Rage from damage taken.
	targets := make([]*proto.Target, numTargets)
	for i := range targets {
		targets[i] = core.NewDefaultTarget()
		targets[i].MinBaseDamage = 3000
		targets[i].SwingSpeed = 2
	}
	items := make([]*proto.ItemSpec, 17)
	for i := range items {
		items[i] = &proto.ItemSpec{}
	}
	items[proto.ItemSlot_ItemSlotMainHand] = &proto.ItemSpec{Id: mainHand}
	items[proto.ItemSlot_ItemSlotOffHand] = &proto.ItemSpec{Id: offHand}
	player := &proto.Player{
		Race:          proto.Race_RaceTauren,
		Class:         proto.Class_ClassWarrior,
		Level:         60,
		Equipment:     &proto.EquipmentSpec{Items: items},
		TalentsString: talents,
		Rotation:      &proto.APLRotation{},
		Spec:          &proto.Player_Warrior{Warrior: &proto.Warrior{Options: &proto.Warrior_Options{}}},
	}
	raid := core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	if raidDamage != nil {
		// The boss attacks the warrior, so it has a white melee hit to take.
		raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  &proto.Encounter{Duration: 60, Targets: targets, RaidDamage: raidDamage},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(*DpsWarrior).GetWarrior()
}

// whiteRage is the Rage one white hit with this outcome and damage gives, from an empty bar.
func whiteRage(sim *core.Simulation, war *warrior.Warrior, auto *core.Spell, outcome core.HitOutcome, damage float64) float64 {
	war.SpendRage(sim, war.CurrentRage(), war.RageRefundMetrics)
	result := auto.NewResult(war.CurrentTarget)
	result.Outcome = outcome
	result.Damage = damage
	result.PreOutcomeDamage = damage
	auto.DealDamage(sim, result)
	return war.CurrentRage()
}

// TestForeverWarriorNormalizedRage checks standards 21: under Forever a landed white hit gives
// k × the weapon's swing speed in Rage, whatever its damage (Blizzard's Priest & Warrior deep dive:
// "Rage gained is now based on the speed of the weapon that dealt the damage"), with k = 3.46 for
// a one-hander and 4.5 for a two-hander, the off hand at half the rate (measured, see
// core.ForeverNormalizedRageOffHand) and 100% more on a crit (the 2 October post,
// https://us.forums.blizzard.com/en/wow/t/2369360). A two-hander's crit doubles its whole Rage, so
// 9 × speed (Forever combat logs, wowsims/forever 7c28cfa731; Rule of Rage 1322574).
// Misses, dodges and parries give nothing (wowsims/forever f9f9f21883, level 8 and 9 logs).
// Abilities and Deep Wounds give no Rage for their damage.
func TestForeverWarriorNormalizedRage(t *testing.T) {
	near := func(name string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 1e-6 {
			t.Errorf("%s gave %.3f Rage, want %.3f", name, got, want)
		}
	}

	// k is flat (s = 0, user ruling 2026-10-25): at level 60 it is its level 30 value.
	const l60 = 1.0
	sim, war := newForeverWarriorArmed(t, "", 991014, 991015)
	mh, oh := war.AutoAttacks.MHAuto(), war.AutoAttacks.OHAuto()
	near("a 300 damage main hand hit", whiteRage(sim, war, mh, core.OutcomeHit, 300), l60*3.46*2.8)
	near("a 900 damage main hand hit", whiteRage(sim, war, mh, core.OutcomeHit, 900), l60*3.46*2.8)
	near("a main hand crit", whiteRage(sim, war, mh, core.OutcomeCrit, 600), 2*l60*3.46*2.8)
	near("a dodged main hand swing", whiteRage(sim, war, mh, core.OutcomeDodge, 0), 0)
	near("a parried main hand swing", whiteRage(sim, war, mh, core.OutcomeParry, 0), 0)
	near("a glancing main hand swing", whiteRage(sim, war, mh, core.OutcomeGlance, 200), l60*3.46*2.8)
	near("a missed main hand swing", whiteRage(sim, war, mh, core.OutcomeMiss, 0), 0)
	near("an off hand hit", whiteRage(sim, war, oh, core.OutcomeHit, 150), 0.5*l60*3.46*2.9)
	near("an off hand crit", whiteRage(sim, war, oh, core.OutcomeCrit, 300), 2*0.5*l60*3.46*2.9)

	// Dual Wield Specialization adds no off hand Rage (logs, user ruling 2026-12-23).
	sim, war = newForeverWarriorArmed(t, "-000000005", 991014, 991015)
	near("an off hand hit with Dual Wield Specialization 5/5", whiteRage(sim, war, war.AutoAttacks.OHAuto(), core.OutcomeHit, 150), 0.5*l60*3.46*2.9)

	sim, war = newForeverWarriorArmed(t, "", 991016, 0)
	near("a two-hander hit", whiteRage(sim, war, war.AutoAttacks.MHAuto(), core.OutcomeHit, 500), l60*4.5*3.7)
	near("a two-hander crit", whiteRage(sim, war, war.AutoAttacks.MHAuto(), core.OutcomeCrit, 1000), 2*l60*4.5*3.7)

	// Only white hits make Rage: an ability's damage and Deep Wounds' ticks make none.
	sim, war = newForeverWarriorArmed(t, "00305003", 991014, 991015)
	near("a Hamstring hit", whiteRage(sim, war, war.Hamstring.Spell, core.OutcomeHit, 500), 0)
	near("a Deep Wounds hit", whiteRage(sim, war, war.DeepWounds.Spell, core.OutcomeHit, 500), 0)
}

// TestForeverWarriorNormalizedRageLevels checks standards 21's level scaling: k(L) = k30 × (1 + s ×
// (L − 30) / 30) above level 30, with the default s = 0 (flat, user ruling 2026-10-25: a level 13
// log gives the level 30 k), so ×1 at every level.
func TestForeverWarriorNormalizedRageLevels(t *testing.T) {
	if core.ForeverNormalizedRageScaling != 0 {
		t.Fatalf("the default s is %g, want 0", core.ForeverNormalizedRageScaling)
	}
	sword := &core.Weapon{SwingSpeed: 2.6, NormalizedSwingSpeed: 2.4}
	twoHander := &core.Weapon{SwingSpeed: 3.4, NormalizedSwingSpeed: 3.3}
	for _, c := range []struct {
		level  int32
		factor float64
	}{{13, 1}, {20, 1}, {30, 1}, {45, 1}, {60, 1}} {
		if got, want := core.ForeverNormalizedRage(sword, c.level), c.factor*3.46*2.6; math.Abs(got-want) > 1e-9 {
			t.Errorf("a 2.6 sec one-hander at level %d gives %.4f Rage, want %.4f", c.level, got, want)
		}
		if got, want := core.ForeverNormalizedRage(twoHander, c.level), c.factor*4.5*3.4; math.Abs(got-want) > 1e-9 {
			t.Errorf("a 3.4 sec two-hander at level %d gives %.4f Rage, want %.4f", c.level, got, want)
		}
	}
}

// TestForeverWarriorDamageTakenRage checks Forever's Rage from taking damage (standards 21). A
// boss's white melee hit gives 2.5 × (1 − A) × damage / the Rage conversion at the attacker's
// level, with A the armor assumed for a level 63 attacker (38%, Warcraft Logs, findings/TB3.md), so
// 6.4 Rage for 1000 damage (wowsims/forever ee2d69b16a, 73b317c7cf, de550b7df9). The damage is the attacker's, times every
// damage taken modifier of ours, before armor and the block, as the user's Forever logs show
// (build 1.60.1: Shield Wall 0.411 of the same mob's rate against a damage share of 0.401, blocked
// hits 1.000): Defensive Stance gives 0.9 of Battle Stance's Rage, Berserker Stance 1.1, Shield
// Wall its share. A block and an absorb take no Rage away. A crushing blow counts at 1.5.
// Berserker Rage doubles nothing: it adds 0.4 to each landed Physical melee hit, white or special,
// and nothing to a spell or a tick (user ruling 2026-12-26, Forever's Warcraft Logs).
//
// An attacker that uses mana gives 0.57 of it, but the full amount for a Physical special (the
// user's Forever logs, build 1.60.1).
//
// Every other hit gives twice that (wowsims/forever EV-0052, EV-0118) on the damage that landed,
// after armor and resists, our modifiers and the block, before absorbs: a Physical special (a melee
// ability of the raid damage model), a spell hit and every tick, Physical ones too (Warcraft Logs,
// findings/TB3.md: a Rupture tick of 600 before armor and 195 landed gives 2.5 Rage, a Haunt hit
// scales with what landed after its resist).
func TestForeverWarriorDamageTakenRage(t *testing.T) {
	perPoint := 2.5 * (1 - 0.38) / core.GetRageConversion(63)
	const (
		battle = iota
		defensive
		berserker
	)
	const (
		white   = iota // the boss's white melee hit
		fire           // a direct Fire hit of the raid damage model
		special        // a Physical melee ability of the raid damage model
		fireTick
		physicalTick
		shadow // a direct Shadow hit of the raid damage model
	)
	cases := []struct {
		name       string
		kind       int
		stance     int
		outcome    core.HitOutcome
		landed     float64 // the damage after all of our mitigation, before absorbs
		takenMulti float64 // our damage taken multiplier past the stance's while the hit lands
		absorbed   bool    // an absorb takes all that landed
		berserker  bool    // Berserker Rage up
		want       float64 // Rage, for 1000 attacker damage, before Berserker Rage's flat Rage
		attacker   float64 // the attacker's damage in place of 1000
	}{
		{"a hit in Battle Stance", white, battle, core.OutcomeHit, 600, 1, false, false, 1000 * perPoint, 0},
		{"a hit in Defensive Stance", white, defensive, core.OutcomeHit, 540, 1, false, false, 0.9 * 1000 * perPoint, 0},
		{"a hit in Berserker Stance", white, berserker, core.OutcomeHit, 660, 1, false, false, 1.1 * 1000 * perPoint, 0},
		{"a hit under Shield Wall", white, battle, core.OutcomeHit, 240, 0.4, false, false, 0.4 * 1000 * perPoint, 0},
		{"a hit under Shield Wall in Defensive Stance", white, defensive, core.OutcomeHit, 216, 0.4, false, false, 0.4 * 0.9 * 1000 * perPoint, 0},
		{"a hit fully absorbed", white, battle, core.OutcomeHit, 600, 1, true, false, 1000 * perPoint, 0},
		{"a blocked hit", white, battle, core.OutcomeBlock, 300, 1, false, false, 1000 * perPoint, 0},
		{"a blocked hit in Defensive Stance", white, defensive, core.OutcomeBlock, 240, 1, false, false, 0.9 * 1000 * perPoint, 0},
		{"a crushing blow", white, battle, core.OutcomeCrush, 900, 1, false, false, 1500 * perPoint, 0},
		{"a dodge", white, battle, core.OutcomeDodge, 0, 1, false, false, 0, 0},
		{"a hit under Berserker Rage", white, battle, core.OutcomeHit, 600, 1, false, true, 1000 * perPoint, 0},
		{"a crushing blow under Berserker Rage", white, battle, core.OutcomeCrush, 900, 1, false, true, 1500 * perPoint, 0},
		{"a blocked hit under Berserker Rage", white, battle, core.OutcomeBlock, 300, 1, false, true, 1000 * perPoint, 0},
		{"a dodge under Berserker Rage", white, battle, core.OutcomeDodge, 0, 1, false, true, 0, 0},
		{"a special under Berserker Rage", special, battle, core.OutcomeHit, 600, 1, false, true, 2 * 600 * perPoint, 0},
		{"a Fire hit under Berserker Rage", fire, battle, core.OutcomeHit, 1000, 1, false, true, 2 * 1000 * perPoint, 0},
		{"a Physical tick under Berserker Rage", physicalTick, battle, core.OutcomeHit, 1000, 1, false, true, 2 * 1000 * perPoint, 0},
		{"a Fire hit in Battle Stance", fire, battle, core.OutcomeHit, 1000, 1, false, false, 2 * 1000 * perPoint, 0},
		{"a Fire hit in Berserker Stance", fire, berserker, core.OutcomeHit, 1100, 1, false, false, 2 * 1.1 * 1000 * perPoint, 0},
		{"a Fire hit under Shield Wall in Defensive Stance", fire, defensive, core.OutcomeHit, 360, 0.4, false, false, 2 * 0.4 * 0.9 * 1000 * perPoint, 0},
		{"a Fire tick", fireTick, battle, core.OutcomeHit, 1000, 1, false, false, 2 * 1000 * perPoint, 0},
		{"a Physical tick in Defensive Stance", physicalTick, defensive, core.OutcomeHit, 900, 1, false, false, 2 * 0.9 * 1000 * perPoint, 0},
		{"a special in Battle Stance", special, battle, core.OutcomeHit, 600, 1, false, false, 2 * 600 * perPoint, 0},
		{"a special in Defensive Stance", special, defensive, core.OutcomeHit, 540, 1, false, false, 2 * 540 * perPoint, 0},
		{"a special under Shield Wall in Defensive Stance", special, defensive, core.OutcomeHit, 216, 0.4, false, false, 2 * 216 * perPoint, 0},
		{"a special partly blocked", special, battle, core.OutcomeBlock, 400, 1, false, false, 2 * 400 * perPoint, 0},
		{"a special blocked in full", special, battle, core.OutcomeBlock, 0, 1, false, false, 0, 0},
		{"a special fully absorbed", special, battle, core.OutcomeHit, 600, 1, true, false, 2 * 600 * perPoint, 0},
		{"a Rupture-like Physical tick, 600 before armor, 195 landed", physicalTick, defensive, core.OutcomeHit, 195, 1, false, false, 2 * 195 * perPoint, 600},
		{"a Haunt-like Shadow hit, 1000 before its resist, 620 landed", shadow, defensive, core.OutcomeHit, 620, 1, false, false, 2 * 620 * perPoint, 0},
		{"a Shadow hit fully absorbed", shadow, battle, core.OutcomeHit, 800, 1, true, false, 2 * 800 * perPoint, 0},
	}
	// The raid damage events never come on their own here: their first is past the fight.
	raidDamage := []*proto.RaidDamageEvent{
		{School: proto.SpellSchool_SpellSchoolFire, MinDamage: 1000, Who: proto.RaidDamageEvent_BossTarget, FirstAt: 1000},
		{School: proto.SpellSchool_SpellSchoolPhysical, MinDamage: 1000, Who: proto.RaidDamageEvent_BossTarget, FirstAt: 1000, Melee: true},
		{School: proto.SpellSchool_SpellSchoolFire, MinDamage: 1000, Who: proto.RaidDamageEvent_BossTarget, FirstAt: 1000, Ticks: 3, TickSeconds: 1},
		{School: proto.SpellSchool_SpellSchoolPhysical, MinDamage: 1000, Who: proto.RaidDamageEvent_BossTarget, FirstAt: 1000, Ticks: 3, TickSeconds: 1},
		{School: proto.SpellSchool_SpellSchoolShadow, MinDamage: 1000, Who: proto.RaidDamageEvent_BossTarget, FirstAt: 1000},
	}
	for _, mana := range []bool{false, true} {
		for _, c := range cases {
			sim, war := newForeverWarriorRaidDamage(t, "", 991014, 991015, 1, raidDamage)
			boss := war.CurrentTarget
			boss.UsesMana = mana
			if mana && c.kind != special {
				c.want *= core.ForeverManaAttackerRageFactor
				c.name += " from a mana user"
			}
			// Berserker Rage's 0.4 for a landed Physical melee hit, past the mana user's share.
			if c.berserker && (c.kind == white || c.kind == special) && c.outcome != core.OutcomeDodge {
				c.want += warrior.ForeverBerserkerRageHitTakenRage
			}
			eventSpell := func(i int) *core.Spell {
				return boss.GetSpell(core.ActionID{OtherID: proto.OtherAction_OtherActionDamageTaken, Tag: int32(i + 1)})
			}
			attack := map[int]*core.Spell{
				white: boss.AutoAttacks.MHAuto(), fire: eventSpell(0), special: eventSpell(1),
				fireTick: eventSpell(2), physicalTick: eventSpell(3), shadow: eventSpell(4),
			}[c.kind]
			if attack == nil {
				t.Fatalf("%s: no spell", c.name)
			}
			[]*core.Aura{war.BattleStanceAura, war.DefensiveStanceAura, war.BerserkerStanceAura}[c.stance].Activate(sim)
			if c.berserker {
				war.BerserkerRageAura.Activate(sim)
			}
			war.SpendRage(sim, war.CurrentRage(), war.RageRefundMetrics)
			war.PseudoStats.DamageTakenMultiplier *= c.takenMulti
			result := attack.NewResult(&war.Unit)
			result.Outcome = c.outcome
			result.AttackerDamage = 1000
			if c.attacker > 0 {
				result.AttackerDamage = c.attacker
			}
			result.PreAbsorbDamage = c.landed
			result.Damage = c.landed
			if c.absorbed {
				result.Damage = 0
			}
			if c.kind == fireTick || c.kind == physicalTick {
				attack.DealPeriodicDamage(sim, result)
			} else {
				attack.DealDamage(sim, result)
			}
			if got := war.CurrentRage(); math.Abs(got-c.want) > 1e-6 {
				t.Errorf("%s gave %.3f Rage, want %.3f", c.name, got, c.want)
			}
		}
	}
}

// TestForeverSelfDamageNoRage checks that damage done to oneself, a Goblin Sapper Charge's or a
// Conflagration's, gives no Rage, as a hit or as a tick (user ruling 2027-01-01, Forever's Warcraft
// Logs: 25 clean Goblin Sapper Charge self-hits and 68 of Conflagration gave 0), and that the same
// damage from the boss still does. Warriors and bears share the rule (core.ForeverDamageTakenRage).
func TestForeverSelfDamageNoRage(t *testing.T) {
	_, war := newForeverWarrior(t, "")
	for _, c := range []struct {
		name     string
		attacker *core.Unit
		rage     bool
	}{
		{"the warrior's own", &war.Unit, false},
		{"the boss's", war.CurrentTarget, true},
	} {
		spell := &core.Spell{Unit: c.attacker, SpellSchool: core.SpellSchoolFire, ProcMask: core.ProcMaskSpellDamage}
		result := &core.SpellResult{Target: &war.Unit, Outcome: core.OutcomeHit, Damage: 600}
		for _, periodic := range []bool{false, true} {
			if got := core.ForeverDamageTakenRage(spell, result, periodic); (got > 0) != c.rage {
				t.Errorf("%s 600 damage (tick %v) gives %.2f Rage", c.name, periodic, got)
			}
		}
	}
}

// TestForeverWarriorSpellValues checks the Forever client values (1.60.1.70338) that are easy to get
// wrong: Slam's cooldown and the talent Rage discounts.
func TestForeverWarriorSpellValues(t *testing.T) {
	// Improved Slam 2/2 and Improved Execute 2/2, Booming Voice 5/5. Raging Blows is gone (hotfix push
	// 113539), so Whirlwind and Cleave keep their full cost.
	_, war := newForeverWarrior(t, "000000000000002-50000000002")
	// 15 sec less 2.5 sec a point of Improved Slam (development notes post 9, 2026-11-02).
	if got := war.Slam.CD.Duration; got != 10*time.Second {
		t.Errorf("Slam with Improved Slam 2/2 has a %s cooldown, want 10s", got)
	}
	costs := []struct {
		name  string
		spell *warrior.WarriorSpell
		want  float64
	}{
		{"Execute", war.Execute, 10},
		{"Whirlwind", war.Whirlwind, 25},
		{"Cleave", war.Cleave, 20},
		{"Battle Shout", war.BattleShout, 7.5},
	}
	for _, c := range costs {
		if got := c.spell.DefaultCast.Cost; got != c.want {
			t.Errorf("%s costs %g Rage, want %g", c.name, got, c.want)
		}
	}

	_, war = newForeverWarrior(t, "")
	if got := war.Slam.CD.Duration; got != 15*time.Second {
		t.Errorf("Slam has a %s cooldown, want 15s", got)
	}
	_, war = newForeverWarrior(t, "00000000000000100")
	if got := war.Slam.CD.Duration; got != 12500*time.Millisecond {
		t.Errorf("Slam with Improved Slam 1/2 has a %s cooldown, want 12.5s", got)
	}
}

// TestForeverWarriorRefundsPaidRage checks that a miss refunds 80% of the Rage the cast paid,
// after Improved Execute's discount, not 80% of the base cost (wowsims/forever's RageCost
// refunds Refund * CurCast.Cost).
func TestForeverWarriorRefundsPaidRage(t *testing.T) {
	sim, war := newForeverWarrior(t, "000000000000002-50000000002")
	execute := war.Execute.Spell
	war.SpendRage(sim, war.CurrentRage(), war.RageRefundMetrics)
	execute.CurCast.Cost = execute.Cost.GetCurrentCost()
	execute.IssueRefund(sim)
	if got := war.CurrentRage(); math.Abs(got-8) > 1e-9 {
		t.Errorf("a missed 10 Rage Execute refunded %.3f Rage, want 8", got)
	}
}

// TestForeverWarriorAvoidedExecuteKeepsRage checks that under Forever an avoided Execute keeps the
// rage above its base cost and refunds none of the base cost, while a landed one spends it all
// (36 avoided Executes in 1.60.1.70862 logs, wowsims/forever 7025f28b98).
func TestForeverWarriorAvoidedExecuteKeepsRage(t *testing.T) {
	sim, war := newForeverWarrior(t, "000000000000002-50000000002")
	execute := war.Execute.Spell
	target := war.CurrentTarget
	metrics := &execute.SpellMetrics()[target.UnitIndex]
	avoided, landed := 0, 0
	for i := 0; i < 400; i++ {
		war.SpendRage(sim, war.CurrentRage(), war.RageRefundMetrics)
		war.AddRage(sim, 40, war.RageRefundMetrics)
		execute.CurCast.Cost = 10
		before := *metrics
		execute.ApplyEffects(sim, target, execute)
		if metrics.Hits+metrics.Crits+metrics.Blocks > before.Hits+before.Crits+before.Blocks {
			landed++
			if got := war.CurrentRage(); got > 1e-9 {
				t.Fatalf("a landed Execute left %.3f Rage, want 0", got)
			}
			continue
		}
		avoided++
		if got := war.CurrentRage(); math.Abs(got-40) > 1e-9 {
			t.Fatalf("an avoided Execute on 40 extra Rage left %.3f Rage, want the 40 kept and no refund", got)
		}
	}
	if avoided == 0 || landed == 0 {
		t.Fatalf("got %d avoided and %d landed Executes, want some of each", avoided, landed)
	}
}

// TestForeverWarriorDeepWoundsAndFlurry checks two client 70338 values: Deep Wounds' damage spell
// (412613) cannot crit, so its ticks never do, and the Flurry buff (12966) lasts 15 sec.
func TestForeverWarriorDeepWoundsAndFlurry(t *testing.T) {
	_, war := newForeverWarrior(t, "30303013002-250530015021100031-2")
	if war.DeepWounds == nil {
		t.Fatal("the talents should give Deep Wounds")
	}
	if !war.DeepWounds.Flags.Matches(core.SpellFlagNoPeriodicCrit) {
		t.Error("Deep Wounds ticks should not be able to crit under Forever")
	}
	// Forever's Flurry has 3 points (development notes post 9, 2026-11-02).
	flurry := war.GetAura("Flurry Proc (12972)")
	if flurry == nil {
		t.Fatal("the talents should give 3 points of Flurry")
	}
	if flurry.Duration != 15*time.Second {
		t.Errorf("Flurry lasts %v, want 15s", flurry.Duration)
	}
}

// TestForeverWarriorDeepWoundsRolls checks the 8 October development notes: under Forever, Deep
// Wounds doesn't scale with attack power, and it is a rolling DoT, so a crit while it is up adds
// the damage not yet ticked to the new one. It also checks wowsims/forever's EV-0139, from Forever
// combat logs: the critting hand's average weapon damage sizes the bleed (an off-hand crit's
// without the off-hand penalty), the warrior's damage bonuses don't scale the ticks, and a Thunder
// Clap crit starts none.
func TestForeverWarriorDeepWoundsRolls(t *testing.T) {
	sim, war := newForeverWarriorArmed(t, "00305003", 991014, 991015)
	war.AutoAttacks.CancelAutoSwing(sim)
	target := war.CurrentTarget
	dot := war.DeepWounds.Dot(target)
	crit := func(spell *core.Spell) float64 {
		result := spell.NewResult(target)
		result.Outcome = core.OutcomeCrit
		result.Damage = 300
		spell.DealDamage(sim, result)
		return dot.SnapshotBaseDamage
	}

	mh := war.AutoAttacks.MH().AverageDamage() * 0.6 / 4
	oh := war.AutoAttacks.OH().AverageDamage() * 0.6 / 4
	if oh == mh {
		t.Fatalf("the test needs two weapons of different damage")
	}
	war.PseudoStats.DamageDealtMultiplier *= 1.2
	if got := crit(war.AutoAttacks.MHAuto()); math.Abs(got-mh) > 1e-6 {
		t.Errorf("a main hand crit stored a %.3f tick, want the main hand's weapon damage only: %.3f", got, mh)
	}
	if got := crit(war.AutoAttacks.OHAuto()); math.Abs(got-(mh+oh)) > 1e-6 {
		t.Errorf("an off hand crit before any tick gave a %.3f tick, want the first's 4 ticks and the off hand's share: %.3f", got, mh+oh)
	}

	metrics := &war.DeepWounds.SpellMetrics()[target.UnitIndex]
	before := metrics.TotalDamage
	dot.TickOnce(sim)
	// Forever rounds damage to whole numbers.
	if got := metrics.TotalDamage - before; math.Abs(got-(mh+oh)) > 0.5 {
		t.Errorf("a tick dealt %.3f under a 20%% damage bonus, want the stored %.3f", got, mh+oh)
	}

	dot.Cancel(sim)
	war.AddStatDynamic(sim, stats.AttackPower, 1000)
	if got := crit(war.AutoAttacks.MHAuto()); math.Abs(got-mh) > 1e-6 {
		t.Errorf("with 1000 more attack power a crit gave a %.3f tick, want %.3f", got, mh)
	}

	dot.Cancel(sim)
	crit(war.ThunderClap.Spell)
	if dot.IsActive() {
		t.Errorf("a Thunder Clap crit started Deep Wounds")
	}
}

// TestForeverWarriorDeepWoundsKeepsTimer checks that under Forever a crit while Deep Wounds is up
// keeps the first application's 3 sec tick timer and gives it 4 ticks from the next one
// (wowsims/forever c4a5402aa9, from a Forever combat log). The second crit lands at 4 sec, after
// the first tick, so a restarted timer (next tick at 7 sec, the end at 16) or a bleed that isn't
// extended (the end at 12, 4 ticks in all) both fail.
func TestForeverWarriorDeepWoundsKeepsTimer(t *testing.T) {
	sim, war := newForeverWarrior(t, "00305003")
	war.AutoAttacks.CancelAutoSwing(sim)
	war.AutoAttacks.MH().BaseDamageMin = 100
	war.AutoAttacks.MH().BaseDamageMax = 200
	target := war.CurrentTarget
	dot := war.DeepWounds.Dot(target)
	crit := func(sim *core.Simulation) {
		mh := war.AutoAttacks.MHAuto()
		result := mh.NewResult(target)
		result.Outcome = core.OutcomeCrit
		result.Damage = 300
		mh.DealDamage(sim, result)
	}

	start := sim.CurrentTime
	crit(sim)
	sim.AddPendingAction(&core.PendingAction{NextActionAt: start + 4*time.Second, OnAction: crit})
	for !sim.Step() && sim.CurrentTime < start+4*time.Second {
	}
	if got := war.DeepWounds.SpellMetrics()[target.UnitIndex].Ticks; got != 1 {
		t.Fatalf("the bleed ticked %d times before the second crit, want 1", got)
	}
	if got, want := dot.NextTickAt(), start+6*time.Second; got != want {
		t.Errorf("after the second crit the next tick is at %s, want the first's timer: %s", got, want)
	}
	if got, want := dot.ExpiresAt(), start+15*time.Second; got != want {
		t.Errorf("after the second crit the bleed ends at %s, want 4 ticks from the next one: %s", got, want)
	}

	sim.AddPendingAction(&core.PendingAction{NextActionAt: start + 20*time.Second, OnAction: func(*core.Simulation) {}})
	for !sim.Step() && sim.CurrentTime < start+20*time.Second {
	}
	if got := war.DeepWounds.SpellMetrics()[target.UnitIndex].Ticks; got != 5 {
		t.Errorf("the bleed ticked %d times, want 5: 1 before the second crit and 4 after", got)
	}
}

// TestForeverWarriorRendAttackPower checks Rend's attack power share (user ruling 2026-10-15,
// settled by logs 2026-12-09): under Forever each Rend tick adds 2% of attack power to rank 7's 21, read when the
// tick lands with the damage modifiers of that moment (wowsims/forever 1172f1c745, 36cfc58328).
// Its ticks crit, with Impale (872e6def91).
func TestForeverWarriorRendAttackPower(t *testing.T) {
	sim, war := newForeverWarrior(t, "00305003032")
	target := war.CurrentTarget
	dot := war.Rend.Dot(target)
	dot.Apply(sim)
	metrics := &war.Rend.SpellMetrics()[target.UnitIndex]
	tick := func() float64 {
		before := metrics.TotalDamage
		dot.TickOnce(sim)
		return metrics.TotalDamage - before
	}

	war.Rend.BonusCritRating -= 1000 * core.CritRatingPerCritChance
	for _, extra := range []float64{0, 1000} {
		war.AddStatDynamic(sim, stats.AttackPower, extra)
		war.PseudoStats.DamageDealtMultiplier *= 1.1
		ap := war.Rend.MeleeAttackPower(target)
		multiplier := war.Rend.AttackerDamageMultiplier(war.AttackTables[target.UnitIndex][proto.CastType_CastTypeMainHand], true)
		want := (21 + 0.02*ap) * multiplier
		// A tick rounds up with a chance equal to its fraction (sim.go roundDamage), so it is within 1.
		if got := tick(); math.Abs(got-want) >= 1 {
			t.Errorf("Rend at %.0f attack power ticks for %.3f, want %.3f", ap, got, want)
		}
	}

	if got := war.Rend.CritDamageBonus; got != 1.2 {
		t.Errorf("Rend's crit damage bonus is %.2f, want 1.2 with 2 points of Impale", got)
	}
	war.Rend.BonusCritRating += 2000 * core.CritRatingPerCritChance
	before := metrics.CritTicks
	tick()
	if metrics.CritTicks != before+1 {
		t.Error("a Rend tick at 100% crit chance didn't crit")
	}
}

// TestForeverWarriorBloodthrillSources checks that Bloodthrill procs only from main hand white
// swings, Heroic Strike and Cleave (wowsims/forever 788f62ce0f: Hamstring 0/99, Overpower 0/9,
// Execute 0/7, off hand 0/200 in their logs).
func TestForeverWarriorBloodthrillSources(t *testing.T) {
	sim, war := newForeverWarriorArmed(t, armsPresetTalents, 991014, 991015)
	war.AutoAttacks.CancelAutoSwing(sim)
	target := war.CurrentTarget
	war.Rend.Dot(target).Apply(sim)
	procs := func(spell *core.Spell) int {
		n := 0
		for i := 0; i < 200; i++ {
			war.BloodthrillAura.Deactivate(sim)
			result := spell.NewResult(target)
			result.Outcome = core.OutcomeHit
			result.Damage = 100
			spell.DealDamage(sim, result)
			if war.BloodthrillAura.IsActive() {
				n++
			}
		}
		return n
	}
	for _, spell := range []*core.Spell{war.AutoAttacks.MHAuto(), war.HeroicStrike.Spell, war.Cleave.Spell} {
		if procs(spell) == 0 {
			t.Errorf("%s never procced Bloodthrill in 200 hits", spell.ActionID)
		}
	}
	for _, spell := range []*core.Spell{war.AutoAttacks.OHAuto(), war.Hamstring.Spell, war.Overpower.Spell, war.MortalStrike.Spell} {
		if n := procs(spell); n != 0 {
			t.Errorf("%s procced Bloodthrill %d times in 200 hits, want none", spell.ActionID, n)
		}
	}
}

// TestForeverWarriorSweepingStrikesAndCharge checks two client rows: Sweeping Strikes lasts 20 sec
// (12292), and Charge gives 15 Rage (11578), 3 more a point of Improved Charge (12285), before the
// pull only.
func TestForeverWarriorSweepingStrikesAndCharge(t *testing.T) {
	sim, war := newForeverWarrior(t, "00020000000010001")
	if ss := war.GetAura("Sweeping Strikes"); ss == nil || ss.Duration != 20*time.Second {
		t.Errorf("Sweeping Strikes should last 20s, got %v", ss)
	}
	if war.Charge == nil {
		t.Fatal("no Charge at 60")
	}
	war.Stance = warrior.BattleStance
	war.SpendRage(sim, war.CurrentRage(), war.RageRefundMetrics)
	if !war.Charge.Cast(sim, war.CurrentTarget) {
		t.Fatal("Charge should cast in Battle Stance before the pull")
	}
	if got := war.CurrentRage(); got != 21 {
		t.Errorf("Charge with 2 points of Improved Charge gave %.0f Rage, want 21", got)
	}
	sim.AddPendingAction(&core.PendingAction{NextActionAt: 20 * time.Second, OnAction: func(*core.Simulation) {}})
	for !sim.Step() && sim.CurrentTime < 20*time.Second {
	}
	if war.Charge.CanCast(sim, war.CurrentTarget) {
		t.Error("Charge should not be usable in combat")
	}
}

// landedRange casts the spell's effects n times and returns the lowest and highest damage of its
// plain hits (no crit, block or avoid).
func landedRange(sim *core.Simulation, spell *core.Spell, target *core.Unit, n int) (float64, float64) {
	low, high := math.Inf(1), math.Inf(-1)
	metrics := &spell.SpellMetrics()[target.UnitIndex]
	for i := 0; i < n; i++ {
		before := *metrics
		spell.ApplyEffects(sim, target, spell)
		if metrics.Hits == before.Hits || metrics.Crits != before.Crits || metrics.Blocks != before.Blocks {
			continue
		}
		damage := metrics.TotalDamage - before.TotalDamage
		low, high = min(low, damage), max(high, damage)
	}
	return low, high
}

// TestForeverWarriorProtectionValues checks the Protection rows under Forever (client 70425):
// Revenge rank 5 rolls 97 to 145 plus 25% of attack power (11601; the 70707 tooltip as wowsims/forever
// d7a38ae, to verify by a level 60 Revenge log after 70707: user ruling 2026-11-04, standards 40),
// Shield Slam 625 to 685 plus twice the block value (EV-0004) and no attack power (23925), Thunder Clap 103
// plus 7% of attack power (11581; 1172f1c745), Demoralizing Shout lasts 45 sec (11556), and
// Bastion raises Physical damage only (16538).
func TestForeverWarriorProtectionValues(t *testing.T) {
	sim, war := newForeverWarriorArmed(t, "--251533120331221351", 991014, 19349)
	war.AutoAttacks.CancelAutoSwing(sim)
	target := war.CurrentTarget
	target.AddStatDynamic(sim, stats.Armor, -target.GetStat(stats.Armor))
	war.AddStatDynamic(sim, stats.AttackPower, 1000)
	at := war.AttackTables[target.UnitIndex][proto.CastType_CastTypeMainHand]

	if got := war.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical]; math.Abs(got-1.1) > 1e-9 {
		t.Errorf("Bastion 5/5 with a shield raises Physical damage by %.3f, want 1.1", got)
	}
	if got := war.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexFire]; got != 1 {
		t.Errorf("Bastion raises Fire damage by %.3f, want nothing", got)
	}

	check := func(name string, spell *core.Spell, low, high, apCoef float64) {
		t.Helper()
		spell.BonusCritRating -= 200 * core.CritRatingPerCritChance
		ap := spell.MeleeAttackPower(target)
		m := spell.AttackerDamageMultiplier(at, false)
		wantLow, wantHigh := (low+apCoef*ap)*m, (high+apCoef*ap)*m
		gotLow, gotHigh := landedRange(sim, spell, target, 600)
		// Forever rounds damage to whole numbers (before the last multipliers, so within 1), and 600
		// rolls come within 1% of the ends.
		slack := 1 + 0.01*(wantHigh-wantLow)
		if gotLow < wantLow-1 || gotLow > wantLow+slack || gotHigh > wantHigh+1 || gotHigh < wantHigh-slack {
			t.Errorf("%s at %.0f attack power hits for %.1f to %.1f, want %.1f to %.1f", name, ap, gotLow, gotHigh, wantLow, wantHigh)
		}
	}
	check("Revenge", war.Revenge.Spell, 97, 145, 0.25)
	check("Shield Slam", war.ShieldSlam.Spell, 625+2*war.BlockValue(), 685+2*war.BlockValue(), 0) // EV-0004
	check("Thunder Clap", war.ThunderClap.Spell, 103, 103, 0.07)

	if got := war.Revenge.FlatThreatBonus; got != 0 {
		t.Errorf("Revenge has %.0f flat threat, want none on top of 2.25 times its damage", got)
	}
	if got := war.DemoralizingShoutAuras.Get(target).Duration; got != 45*time.Second {
		t.Errorf("Demoralizing Shout lasts %s, want 45s", got)
	}
}

// TestForeverWarriorTwoHandedSpecialization checks that under Forever Two-Handed Weapon
// Specialization raises all Physical damage with a two-hander and nothing else (client 70425, spell
// 12163), but not Rend's ticks (user ruling 2026-12-26, Forever's Warcraft Logs: 849 rank 7 ticks
// of 29 two-handed Arms warriors at 3/3 read 1.0007 of the tick without it) nor Thunder Clap (user
// ruling 2026-12-27: 24 non-crit hits of 5 players read 0.998), while Execute, Hamstring and
// Overpower keep it (Execute 1.06, Hamstring 47 against 45).
func TestForeverWarriorTwoHandedSpecialization(t *testing.T) {
	// 2/4/6% (development notes post 9, 2026-11-02; was 1/2/3%).
	_, war := newForeverWarriorArmed(t, "0000000003", 991016, 0)
	if got := war.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical]; math.Abs(got-1.06) > 1e-9 {
		t.Errorf("3 points with a two-hander raise Physical damage by %.3f, want 1.06", got)
	}
	if got := war.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexFire]; got != 1 {
		t.Errorf("3 points raise Fire damage by %.3f, want nothing", got)
	}
	physical := war.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical]
	if got := war.Rend.DamageMultiplier * physical; math.Abs(got-1) > 1e-9 {
		t.Errorf("Rend's ticks get %.3f from the talent, want none", got)
	}
	if got := war.ThunderClap.DamageMultiplier * physical; math.Abs(got-1) > 1e-9 {
		t.Errorf("Thunder Clap gets %.3f from the talent, want none", got)
	}
	for _, spell := range []*warrior.WarriorSpell{war.Execute, war.Hamstring, war.Overpower} {
		if got := spell.DamageMultiplier * physical; math.Abs(got-1.06) > 1e-9 {
			t.Errorf("%v gets %.3f from the talent, want 1.06", spell.ActionID, got)
		}
	}
}

// TestForeverWarriorSweepingStrikesCopiesFinalDamage checks that under Forever Sweeping Strikes
// copies the first hit's damage to the second target and the attacker's damage bonuses apply to the
// copy a second time (wowsims/forever EV-0182: Enrage counts twice). The two bosses have the same
// armor, so the copy is the hit times the attacker's Physical multiplier and the level share, 0.9164
// on a boss (core.LevelPayoutShare; user ruling 2027-01-02).
func TestForeverWarriorSweepingStrikesCopiesFinalDamage(t *testing.T) {
	sim, war := newForeverWarriorTargets(t, "00000000000010000", 991016, 0, 2) // Sweeping Strikes, a two-hander
	war.AutoAttacks.CancelAutoSwing(sim)
	first, second := sim.Encounter.TargetUnits[0], sim.Encounter.TargetUnits[1]
	ss := war.GetAura("Sweeping Strikes")
	war.PseudoStats.DamageDealtMultiplier *= 1.5
	attacker := war.PseudoStats.DamageDealtMultiplier * war.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical] * 4365 / 4763

	slam := war.Slam.Spell
	copies := 0
	for i := 0; i < 50; i++ {
		ss.Activate(sim)
		ss.SetStacks(sim, ss.MaxStacks)
		before := slam.SpellMetrics()[first.UnitIndex].TotalDamage
		slam.ApplyEffects(sim, first, slam)
		if slam.SpellMetrics()[first.UnitIndex].TotalDamage > before {
			copies++
		}
	}

	hit := slam.SpellMetrics()[first.UnitIndex].TotalDamage
	copied := war.GetSpell(core.ActionID{SpellID: 12723}).SpellMetrics()[second.UnitIndex].TotalDamage
	// Forever rounds damage to whole numbers, so each copy comes within 1 of its share.
	if copies == 0 || math.Abs(copied-hit*attacker) > float64(copies) {
		t.Errorf("Sweeping Strikes copied %.1f damage of %.1f over %d hits, want %.1f (x%.2f)", copied, hit, copies, hit*attacker, attacker)
	}
}

// TestForeverWarriorSweepingStrikesNormalizedHitRollsWeaponProcs checks that Sweeping Strikes'
// normalized hit 26654 is a main-hand special a chance-on-hit weapon rolls on, while the copied hit
// 12723 rolls none (R-0042, EV-0007).
func TestForeverWarriorSweepingStrikesNormalizedHitRollsWeaponProcs(t *testing.T) {
	_, war := newForeverWarriorTargets(t, "00000000000010000", 991016, 0, 2)
	if got := war.GetSpell(core.ActionID{SpellID: 26654}).ProcMask; got != core.ProcMaskMeleeMHSpecial {
		t.Errorf("the normalized hit's proc mask is %v, want the main-hand special mask", got)
	}
	if got := war.GetSpell(core.ActionID{SpellID: 12723}).ProcMask; got != core.ProcMaskEmpty {
		t.Errorf("the copied hit's proc mask is %v, want none", got)
	}
}

// TestForeverWarriorSweepingStrikesKeepsCharges checks that a hit with no second target to copy to
// leaves Sweeping Strikes' charges (Blizzard hotfixes of 2026-11-10), and that a copy uses one.
func TestForeverWarriorSweepingStrikesKeepsCharges(t *testing.T) {
	for _, targets := range []int{1, 2} {
		sim, war := newForeverWarriorTargets(t, "00000000000010000", 991016, 0, targets)
		war.AutoAttacks.CancelAutoSwing(sim)
		ss := war.GetAura("Sweeping Strikes")
		ss.Activate(sim)
		first := sim.Encounter.TargetUnits[0]
		slam := war.Slam.Spell
		for i := 0; i < 3; i++ {
			slam.ApplyEffects(sim, first, slam)
		}
		landed := int32(slam.SpellMetrics()[first.UnitIndex].Hits + slam.SpellMetrics()[first.UnitIndex].Crits)
		if landed == 0 {
			t.Fatalf("%d targets: no Slam landed", targets)
		}
		want := int32(5)
		if targets > 1 {
			want -= landed
		}
		if got := ss.GetStacks(); got != want {
			t.Errorf("%d targets: Sweeping Strikes has %d charges after %d landed hits, want %d", targets, got, landed, want)
		}
	}
}

// TestForeverWarriorSweepingStrikesWhirlwindUsesOneCharge checks that under Forever a Whirlwind
// that hits two targets uses one charge, and copies the normalized hit (Warcraft Logs, 2026-12-21).
func TestForeverWarriorSweepingStrikesWhirlwindUsesOneCharge(t *testing.T) {
	sim, war := newForeverWarriorTargets(t, "00000000000010000", 991016, 0, 2)
	war.AutoAttacks.CancelAutoSwing(sim)
	ss := war.GetAura("Sweeping Strikes")
	ss.Activate(sim)
	first := sim.Encounter.TargetUnits[0]
	whirlwind := war.Whirlwind.Spell
	whirlwind.ApplyEffects(sim, first, whirlwind)

	landed := int32(0)
	for _, metrics := range whirlwind.SpellMetrics() {
		landed += metrics.Hits + metrics.Crits
	}
	if landed != 2 {
		t.Fatalf("Whirlwind landed %d hits, want 2", landed)
	}
	if got := ss.GetStacks(); got != 4 {
		t.Errorf("Sweeping Strikes has %d charges after a Whirlwind on two targets, want 4", got)
	}
}

// TestForeverWarriorSweepingStrikesDualWieldWhirlwind checks that under Forever a dual wielder's
// Whirlwind brings one 26654 and a 462890 for each off-hand strike, each using a charge until none
// are left (user ruling 2026-12-22; Warcraft Logs, wowsims/forever EV-0216).
func TestForeverWarriorSweepingStrikesDualWieldWhirlwind(t *testing.T) {
	sim, war := newForeverWarriorTargets(t, "00000000000010000", 991014, 991015, 3)
	war.AutoAttacks.CancelAutoSwing(sim)
	ss := war.GetAura("Sweeping Strikes")
	ss.Activate(sim)
	first := sim.Encounter.TargetUnits[0]
	whirlwind := war.Whirlwind.Spell
	strikes := func(spellID int32) int32 {
		n := int32(0)
		for _, metrics := range war.GetSpell(core.ActionID{SpellID: spellID}).SpellMetrics() {
			n += metrics.Hits + metrics.Crits + metrics.Misses + metrics.Dodges + metrics.Parries
		}
		return n
	}

	// 5 charges: the 26654 and 3 of 462890, one for each target's off-hand strike.
	whirlwind.ApplyEffects(sim, first, whirlwind)
	if normalized, offHand, charges := strikes(26654), strikes(462890), ss.GetStacks(); normalized != 1 || offHand != 3 || charges != 1 {
		t.Errorf("first Whirlwind brought %d of 26654 and %d of 462890, leaving %d charges, want 1, 3 and 1", normalized, offHand, charges)
	}
	// 1 charge, a cast later: the 26654 alone.
	core.StartDelayedAction(sim, core.DelayedActionOptions{
		DoAt:     time.Second,
		OnAction: func(sim *core.Simulation) { whirlwind.ApplyEffects(sim, first, whirlwind) },
	})
	for sim.CurrentTime <= time.Second && !sim.Step() {
	}
	if normalized, offHand, charges := strikes(26654), strikes(462890), ss.GetStacks(); normalized != 2 || offHand != 3 || charges != 0 {
		t.Errorf("after the second Whirlwind %d of 26654 and %d of 462890, leaving %d charges, want 2, 3 and 0", normalized, offHand, charges)
	}
}

// TestForeverWarriorSweepingStrikesExecuteOnHealthyTarget checks that under Forever an Execute's
// copy onto a target above execute range is the normalized hit (Warcraft Logs, 2026-12-21).
func TestForeverWarriorSweepingStrikesExecuteOnHealthyTarget(t *testing.T) {
	sim, war := newForeverWarriorTargets(t, "00000000000010000", 991016, 0, 2)
	war.AutoAttacks.CancelAutoSwing(sim)
	war.GetAura("Sweeping Strikes").Activate(sim)
	first, second := sim.Encounter.TargetUnits[0], sim.Encounter.TargetUnits[1]
	// The fight starts above execute range, so only a direct call makes an Execute here.
	execute := war.Execute.Spell
	for i := 0; i < 5; i++ {
		execute.ApplyEffects(sim, first, execute)
	}

	normalized := war.GetSpell(core.ActionID{SpellID: 26654}).SpellMetrics()[second.UnitIndex].TotalDamage
	copied := war.GetSpell(core.ActionID{SpellID: 12723}).SpellMetrics()[second.UnitIndex].TotalDamage
	if normalized <= 0 || copied != 0 {
		t.Errorf("an Execute onto a healthy target did %.0f normalized and %.0f copied damage, want only normalized", normalized, copied)
	}
}

// TestForeverWarriorRageGainThreat checks the Forever rage threat the owner measured in game
// (wowsims/forever 913a5bcf69, 6067c8469d): 5 threat a Rage, times the threat multiplier when the
// Rage comes, split between the targets in combat; none from Charge, from hits dealt or taken, or
// from refunds.
func TestForeverWarriorRageGainThreat(t *testing.T) {
	sim, war := newForeverWarriorTargets(t, "00020000000010001", 991016, 0, 2) // Improved Charge 2/2
	war.AutoAttacks.CancelAutoSwing(sim)
	rageGain := war.GetSpell(core.ActionID{OtherID: proto.OtherAction_OtherActionRageGain})
	threat := func() (float64, float64) {
		targets := sim.Encounter.TargetUnits
		return rageGain.SpellMetrics()[targets[0].UnitIndex].TotalThreat, rageGain.SpellMetrics()[targets[1].UnitIndex].TotalThreat
	}

	war.Stance = warrior.BattleStance
	war.SpendRage(sim, war.CurrentRage(), war.RageRefundMetrics)
	if !war.Charge.Cast(sim, war.CurrentTarget) {
		t.Fatal("Charge should cast in Battle Stance before the pull")
	}
	war.AddRage(sim, 10, war.RageRefundMetrics)
	whiteRage(sim, war, war.AutoAttacks.MHAuto(), core.OutcomeHit, 500)
	if a, b := threat(); a != 0 || b != 0 {
		t.Errorf("Charge, a refund and a white hit made %.2f and %.2f rage threat, want none", a, b)
	}

	war.SpendRage(sim, war.CurrentRage(), war.RageRefundMetrics)
	war.PseudoStats.ThreatMultiplier = 1.3
	war.AddRage(sim, 10, war.NewRageMetrics(core.ActionID{SpellID: 2687}))
	want := 10 * 5 * 1.3 / 2
	if a, b := threat(); math.Abs(a-want) > 1e-9 || math.Abs(b-want) > 1e-9 {
		t.Errorf("10 Rage at a 1.3 threat multiplier made %.2f and %.2f threat on the two targets, want %.2f each", a, b, want)
	}
}

// TestForeverWarriorCleaveSplitsFlatThreat checks that under Forever Cleave's flat threat is split
// between the targets it lands on (wowsims/forever 913a5bcf69, the owner's in-game measurements).
func TestForeverWarriorCleaveSplitsFlatThreat(t *testing.T) {
	sim, war := newForeverWarriorTargets(t, "", 991016, 0, 2)
	war.AutoAttacks.CancelAutoSwing(sim)
	cleave := war.Cleave.Spell
	targets := sim.Encounter.TargetUnits
	threatMultiplier := war.PseudoStats.ThreatMultiplier
	flat := cleave.FlatThreatBonus

	both, one := 0, 0
	for i := 0; i < 200 && (both == 0 || one == 0); i++ {
		var before [2]core.SpellMetrics
		for j, target := range targets {
			before[j] = cleave.SpellMetrics()[target.UnitIndex]
		}
		cleave.ApplyEffects(sim, targets[0], cleave)
		landed := 0
		var flats []float64
		for j, target := range targets {
			after := cleave.SpellMetrics()[target.UnitIndex]
			if after.Hits+after.Crits == before[j].Hits+before[j].Crits {
				continue
			}
			landed++
			flats = append(flats, (after.TotalThreat-before[j].TotalThreat)/threatMultiplier-(after.TotalDamage-before[j].TotalDamage))
		}
		if landed == 0 {
			continue
		}
		if landed == 2 {
			both++
		} else {
			one++
		}
		for _, got := range flats {
			// Forever rounds the damage dealt, after the threat is worked out.
			if want := flat / float64(landed); math.Abs(got-want) > 1 {
				t.Errorf("Cleave landing on %d targets gave %.2f flat threat each, want %.2f", landed, got, want)
			}
		}
	}
	if both == 0 || one == 0 {
		t.Fatalf("Cleave landed on both targets %d times and on one %d times", both, one)
	}
}

// abilityRage is the Rage that n landed hits of the spell, each dealing the damage, give from an
// empty bar on average.
func abilityRage(sim *core.Simulation, war *warrior.Warrior, spell *core.Spell, damage float64, n int) float64 {
	total := 0.0
	for i := 0; i < n; i++ {
		war.SpendRage(sim, war.CurrentRage(), war.RageRefundMetrics)
		result := spell.NewResult(war.CurrentTarget)
		result.Outcome = core.OutcomeHit
		result.Damage = damage
		result.PreOutcomeDamage = damage
		spell.DealDamage(sim, result)
		total += war.CurrentRage()
	}
	return total / float64(n)
}

// TestForeverUnbridledWrathOnAbilities checks that under Forever Unbridled Wrath's 1 Rage at its 12%
// a rank procs on Heroic Strike (a queued swing, as a white hit) and on no other ability, whatever
// push 114097's mask 20 says. The user's logs from Nov 17 (build 1.60.1): Heroic Strike 0.607 a roll
// on 968, Bloodthirst 0 of 1,012, Execute 0 of 573, Hamstring 0 of 134, Overpower 0 of 72, Mortal
// Strike 0 of 71, Slam 0 of 28, and wowsims/forever's EV-0148 Shield Slam 0 of 977 and Revenge 0 of 601.
func TestForeverUnbridledWrathOnAbilities(t *testing.T) {
	sim, war := newForeverWarriorArmed(t, P1Talents, 991014, 991015)
	if war.Talents.UnbridledWrath == 0 || war.Bloodthirst == nil {
		t.Fatalf("the talents give Unbridled Wrath %d/5 and Bloodthirst %v, want both", war.Talents.UnbridledWrath, war.Bloodthirst != nil)
	}
	chance := 0.12 * float64(war.Talents.UnbridledWrath)
	whirlwindOH := war.GetSpell(core.ActionID{SpellID: 1680}.WithTag(2))
	type abilityCase struct {
		name   string
		spell  *core.Spell
		damage float64
		want   float64
	}
	cases := []abilityCase{
		{"Bloodthirst", war.Bloodthirst.Spell, 500, 0},
		{"Heroic Strike", war.HeroicStrike.Spell, 500, chance},
		{"Whirlwind", war.Whirlwind.Spell, 500, 0},
		{"Whirlwind's off-hand strike", whirlwindOH, 500, 0},
		{"Revenge", war.Revenge.Spell, 500, 0},
	}
	if war.ShieldSlam != nil {
		cases = append(cases, abilityCase{"Shield Slam", war.ShieldSlam.Spell, 500, 0})
	}
	for _, a := range []struct {
		name  string
		spell *warrior.WarriorSpell
	}{{"Execute", war.Execute}, {"Hamstring", war.Hamstring}, {"Overpower", war.Overpower}, {"Mortal Strike", war.MortalStrike}, {"Slam", war.Slam}} {
		if a.spell != nil {
			cases = append(cases, abilityCase{a.name, a.spell.Spell, 500, 0})
		}
	}
	for _, c := range cases {
		if got := abilityRage(sim, war, c.spell, c.damage, 4000); math.Abs(got-c.want) > 0.03 {
			t.Errorf("%s gives %.3f Rage a hit from Unbridled Wrath, want %.2f", c.name, got, c.want)
		}
	}
}

// TestForeverRecklessSwingsCleaveOnce checks that a Cleave uses one Reckless Swings charge for its
// 5 Rage however many targets it hits (wowsims/forever's EV-0138 log, after push 114097's mask 20),
// and the next Cleave another, but none when it misses every target.
func TestForeverRecklessSwingsCleaveOnce(t *testing.T) {
	sim, war := newForeverWarriorTargets(t, "-0000000001", 991014, 991015, 2) // Reckless Swings alone
	if war.RecklessSwingsAura == nil {
		t.Fatal("the talents give no Reckless Swings")
	}
	cleave := war.Cleave.Spell
	for i, wantStacks := range []int32{3, 2} {
		for sim.CurrentTime < time.Duration(i+1)*time.Second && !sim.Step() {
		}
		if i == 0 {
			war.RecklessSwingsAura.Activate(sim)
		}
		war.SpendRage(sim, war.CurrentRage(), war.RageRefundMetrics)
		for _, target := range sim.Encounter.ActiveTargetUnits {
			result := cleave.NewResult(target)
			result.Outcome = core.OutcomeHit
			result.Damage = 500
			result.PreOutcomeDamage = 500
			cleave.DealDamage(sim, result)
		}
		if got := war.RecklessSwingsAura.GetStacks(); got != wantStacks {
			t.Errorf("Cleave %d on 2 targets left %d charges, want %d", i+1, got, wantStacks)
		}
		if got := war.CurrentRage(); math.Abs(got-5) > 1e-9 {
			t.Errorf("Cleave %d on 2 targets gave %.1f Rage, want 5", i+1, got)
		}
	}
	// A Cleave that misses every target uses none (the user's logs from Nov 19: 0 of 19), one that
	// lands on one of two uses one (27 of 27).
	for i, c := range []struct {
		outcomes   []core.HitOutcome
		wantStacks int32
	}{
		{[]core.HitOutcome{core.OutcomeDodge, core.OutcomeMiss}, 2},
		{[]core.HitOutcome{core.OutcomeParry, core.OutcomeHit}, 1},
	} {
		for sim.CurrentTime < time.Duration(i+3)*time.Second && !sim.Step() {
		}
		for j, target := range sim.Encounter.ActiveTargetUnits {
			result := cleave.NewResult(target)
			result.Outcome = c.outcomes[j]
			if c.outcomes[j].Matches(core.OutcomeLanded) {
				result.Damage = 500
				result.PreOutcomeDamage = 500
			}
			cleave.DealDamage(sim, result)
		}
		if got := war.RecklessSwingsAura.GetStacks(); got != c.wantStacks {
			t.Errorf("Cleave %v left %d charges, want %d", c.outcomes, got, c.wantStacks)
		}
	}
}

// TestForeverFlurrySpentByHeroicStrikeAndCleave checks wowsims/forever's EV-0138 log (2026-11-16,
// build 70938 with hotfixes to push 114115): under Forever a Heroic Strike or Cleave spends one
// Flurry charge a cast, landed or not, on one target or two, and a crit then sets Flurry to 3.
// Bloodthirst spends none, and each white swing spends its own.
func TestForeverFlurrySpentByHeroicStrikeAndCleave(t *testing.T) {
	sim, war := newForeverWarriorTargets(t, P1Talents, 991014, 991015, 2)
	flurry := war.GetAura("Flurry Proc (12972)")
	if flurry == nil {
		t.Fatal("the talents should give 3 points of Flurry")
	}
	hit := func(spell *core.Spell, target *core.Unit, outcome core.HitOutcome) {
		result := spell.NewResult(target)
		result.Outcome = outcome
		result.Damage = 500
		result.PreOutcomeDamage = 500
		spell.DealDamage(sim, result)
	}
	step := func() { // each cast at a time of its own
		for now := sim.CurrentTime; sim.CurrentTime < now+time.Second && !sim.Step(); {
		}
		flurry.Activate(sim)
		flurry.SetStacks(sim, 3)
	}
	targets := sim.Encounter.ActiveTargetUnits

	step()
	hit(war.HeroicStrike.Spell, targets[0], core.OutcomeHit)
	if got := flurry.GetStacks(); got != 2 {
		t.Errorf("a landed Heroic Strike left Flurry at %d charges, want 2", got)
	}
	step()
	hit(war.HeroicStrike.Spell, targets[0], core.OutcomeDodge)
	if got := flurry.GetStacks(); got != 2 {
		t.Errorf("a dodged Heroic Strike left Flurry at %d charges, want 2", got)
	}
	step()
	hit(war.Cleave.Spell, targets[0], core.OutcomeHit)
	hit(war.Cleave.Spell, targets[1], core.OutcomeHit)
	if got := flurry.GetStacks(); got != 2 {
		t.Errorf("a Cleave on 2 targets left Flurry at %d charges, want 2", got)
	}
	// A white swing right after a Cleave still spends its own.
	hit(war.AutoAttacks.MHAuto(), targets[0], core.OutcomeHit)
	if got := flurry.GetStacks(); got != 1 {
		t.Errorf("a white swing after a Cleave left Flurry at %d charges, want 1", got)
	}
	step()
	flurry.SetStacks(sim, 2)
	hit(war.Cleave.Spell, targets[0], core.OutcomeCrit)
	hit(war.Cleave.Spell, targets[1], core.OutcomeHit)
	if got := flurry.GetStacks(); got != 3 {
		t.Errorf("a Cleave crit at 2 charges left Flurry at %d, want 3", got)
	}
	step()
	hit(war.Bloodthirst.Spell, targets[0], core.OutcomeHit)
	if got := flurry.GetStacks(); got != 3 {
		t.Errorf("Bloodthirst left Flurry at %d charges, want 3", got)
	}
	// Two white swings at once spend a charge each (the user's logs, build 1.60.1: 345 of 353 pairs
	// within 0.5 sec spent 2).
	step()
	hit(war.AutoAttacks.MHAuto(), targets[0], core.OutcomeHit)
	hit(war.AutoAttacks.MHAuto(), targets[0], core.OutcomeHit)
	if got := flurry.GetStacks(); got != 1 {
		t.Errorf("two white swings at once left Flurry at %d charges, want 1", got)
	}
}

// TestForeverRecklessSwingsHeroicStrikeAvoided checks that a Heroic Strike uses a Reckless Swings
// charge and gives its 5 Rage only when it lands, as a white swing does (the user's logs from Nov 19,
// build 1.60.1: landed Heroic Strike 71 of 71, a queued swing that missed every target 0 of 19;
// wowsims/forever's EV-0138: landed white swings 106 of 106, missed 0 of 22), and Bloodthirst,
// Whirlwind and Hamstring use none.
func TestForeverRecklessSwingsHeroicStrikeAvoided(t *testing.T) {
	sim, war := newForeverWarriorArmed(t, "30313013-250530055121100031", 991014, 991015) // P1Talents with Reckless Swings
	if war.RecklessSwingsAura == nil {
		t.Fatal("the talents give no Reckless Swings")
	}
	for _, c := range []struct {
		name    string
		spell   *core.Spell
		outcome core.HitOutcome
		want    int32
	}{
		{"a dodged Heroic Strike", war.HeroicStrike.Spell, core.OutcomeDodge, 4},
		{"a landed Heroic Strike", war.HeroicStrike.Spell, core.OutcomeHit, 3},
		{"a missed white swing", war.AutoAttacks.MHAuto(), core.OutcomeMiss, 4},
		{"a landed white swing", war.AutoAttacks.MHAuto(), core.OutcomeHit, 3},
		{"Bloodthirst", war.Bloodthirst.Spell, core.OutcomeHit, 4},
		{"Whirlwind", war.Whirlwind.Spell, core.OutcomeHit, 4},
		{"Hamstring", war.Hamstring.Spell, core.OutcomeHit, 4},
	} {
		for now := sim.CurrentTime; sim.CurrentTime < now+time.Second && !sim.Step(); {
		}
		war.RecklessSwingsAura.Deactivate(sim)
		war.RecklessSwingsAura.Activate(sim)
		war.SpendRage(sim, war.CurrentRage(), war.RageRefundMetrics)
		result := c.spell.NewResult(war.CurrentTarget)
		result.Outcome = c.outcome
		result.Damage = core.TernaryFloat64(c.outcome.Matches(core.OutcomeLanded), 500, 0)
		before := war.RecklessSwingsAura.GetStacks()
		c.spell.DealDamage(sim, result)
		if got := war.RecklessSwingsAura.GetStacks(); got != c.want {
			t.Errorf("%s left Reckless Swings at %d charges from %d, want %d", c.name, got, before, c.want)
		}
	}
}

// TestForeverWarriorExecuteRollsWeaponmasterTwice: under Forever an Execute's cast makes a strike
// of its own that rolls Weaponmaster's sword extra attack whether or not the Execute lands, and
// the landed damage rolls it again (user ruling 2026-12-27; Forever's Warcraft Logs: 2.38 times
// one roll's rate on landed Executes, 38 players; wowsims/forever's EV-0272: 26 extras on 597
// avoided ones). Within the 200 ms cooldown a landed Execute gives 1 - 0.95^2 at 5 points, about
// twice another special's 5%, and an avoided one 5%.
func TestForeverWarriorExecuteRollsWeaponmasterTwice(t *testing.T) {
	sim, war := newForeverWarriorArmed(t, "00000000000005", 991014, 0)
	war.AutoAttacks.CancelAutoSwing(sim)
	if war.WeaponmasterAura == nil || war.WeaponmasterAura.Icd == nil {
		t.Fatal("no Weaponmaster sword extra attack with the talent and a sword")
	}
	target := war.CurrentTarget
	// rate casts spell n times, 1 sec apart, and returns the share of landed and of avoided casts
	// that gave an extra attack (the cooldown is busy right after one).
	rate := func(spell *core.Spell, n int) (landedRate, avoidedRate float64) {
		metrics := &spell.SpellMetrics()[target.UnitIndex]
		var landed, avoided, landedProcs, avoidedProcs int
		for range n {
			sim.CurrentTime += time.Second
			war.AddRage(sim, 30, war.RageRefundMetrics)
			before := *metrics
			spell.ApplyEffects(sim, target, spell)
			proc := !war.WeaponmasterAura.Icd.IsReady(sim)
			if metrics.Hits+metrics.Crits+metrics.Blocks > before.Hits+before.Crits+before.Blocks {
				landed++
				if proc {
					landedProcs++
				}
			} else {
				avoided++
				if proc {
					avoidedProcs++
				}
			}
		}
		if landed == 0 || avoided == 0 {
			t.Fatalf("%s: %d landed and %d avoided casts, want some of each", spell.ActionID, landed, avoided)
		}
		return float64(landedProcs) / float64(landed), float64(avoidedProcs) / float64(avoided)
	}
	const n = 30000
	execLanded, execAvoided := rate(war.Execute.Spell, n)
	hamLanded, hamAvoided := rate(war.Hamstring.Spell, n)
	t.Logf("extra attack a cast: Execute %.4f landed, %.4f avoided; Hamstring %.4f landed, %.4f avoided",
		execLanded, execAvoided, hamLanded, hamAvoided)
	if want := 1 - 0.95*0.95; math.Abs(execLanded-want) > 0.01 {
		t.Errorf("a landed Execute gave an extra attack %.4f of the time, want %.4f (two rolls)", execLanded, want)
	}
	if math.Abs(execAvoided-0.05) > 0.015 {
		t.Errorf("an avoided Execute gave an extra attack %.4f of the time, want 0.05 (the cast's roll)", execAvoided)
	}
	if math.Abs(hamLanded-0.05) > 0.01 || hamAvoided != 0 {
		t.Errorf("Hamstring gave an extra attack %.4f landed and %.4f avoided, want 0.05 and 0", hamLanded, hamAvoided)
	}
	if ratio := execLanded / hamLanded; ratio < 1.6 || ratio > 2.3 {
		t.Errorf("a landed Execute's extra attack rate is %.2f times Hamstring's, want about 2", ratio)
	}
}
