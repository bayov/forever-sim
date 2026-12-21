package tankwarrior

import (
	"math"
	"os"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
	"github.com/wowsims/classic/sim/warrior"
	"google.golang.org/protobuf/encoding/protojson"
	googleProto "google.golang.org/protobuf/proto"
)

// newForeverTank builds a level 60 Orc warrior in Defensive Stance with a sword and a shield and
// no rotation.
func newForeverTank(t *testing.T, talents string) (*core.Simulation, *warrior.Warrior) {
	return newForeverTankOf(t, talents, false)
}

// newForeverTankOf is newForeverTank, with the boss attacking the warrior when tanked.
func newForeverTankOf(t *testing.T, talents string, tanked bool) (*core.Simulation, *warrior.Warrior) {
	items := make([]*proto.ItemSpec, 17)
	for i := range items {
		items[i] = &proto.ItemSpec{}
	}
	items[proto.ItemSlot_ItemSlotMainHand] = &proto.ItemSpec{Id: 991014}
	items[proto.ItemSlot_ItemSlotOffHand] = &proto.ItemSpec{Id: 19349} // Elementium Reinforced Bulwark
	player := &proto.Player{
		Race:          proto.Race_RaceOrc,
		Class:         proto.Class_ClassWarrior,
		Level:         60,
		Equipment:     &proto.EquipmentSpec{Items: items},
		TalentsString: talents,
		Rotation:      &proto.APLRotation{},
		Spec:          PlayerOptionsBasic,
	}
	raid := core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	if tanked {
		raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{core.NewDefaultTarget()}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	war := sim.Raid.Parties[0].Players[0].(*TankWarrior).GetWarrior()
	war.Stance = warrior.DefensiveStance
	return sim, war
}

// TestForeverShieldWallAndBlock checks the Forever rows (client 70425): Shield Wall takes 60% less
// damage for 12 sec on a 15 min cooldown and the global cooldown (871), less 5.5 min a point of
// Improved Shield Wall (12312), and Shield Block blocks 2 attacks over 7 sec (2565).
func TestForeverShieldWallAndBlock(t *testing.T) {
	sim, war := newForeverTank(t, P1Talents) // Improved Shield Wall 2/2

	wall := war.GetSpell(core.ActionID{SpellID: 871})
	if got, want := wall.CD.Duration, 4*time.Minute; got != want {
		t.Errorf("Shield Wall with Improved Shield Wall 2/2 has a %s cooldown, want %s", got, want)
	}
	if got := wall.DefaultCast.GCD; got != core.GCDDefault {
		t.Errorf("Shield Wall has a %s global cooldown, want %s", got, core.GCDDefault)
	}
	taken := war.PseudoStats.DamageTakenMultiplier
	if !wall.Cast(sim, war.CurrentTarget) {
		t.Fatal("Shield Wall didn't cast in Defensive Stance with a shield")
	}
	aura := war.GetAura("Shield Wall")
	if aura.Duration != 12*time.Second {
		t.Errorf("Shield Wall lasts %s, want 12s", aura.Duration)
	}
	if got := war.PseudoStats.DamageTakenMultiplier / taken; math.Abs(got-0.4) > 1e-9 {
		t.Errorf("Shield Wall leaves %.2f of the damage taken, want 0.4", got)
	}

	if got := war.ShieldBlockAura.Duration; got != 7*time.Second {
		t.Errorf("Shield Block lasts %s, want 7s", got)
	}
	if got := war.ShieldBlockAura.MaxStacks; got != 2 {
		t.Errorf("Shield Block blocks %d attacks, want 2", got)
	}
	if got := war.ShieldBlock.CD.Duration; got != 5*time.Second {
		t.Errorf("Shield Block has a %s cooldown, want 5s", got)
	}
}

// TestForeverShieldWallCutsRage checks that the Rage from the boss's white hit counts every damage
// taken modifier of ours: Defensive Stance takes 10% and Shield Wall its share (the user's Forever
// logs, build 1.60.1: Shield Wall 0.411 of the same mob's rate against a damage share of 0.401).
func TestForeverShieldWallCutsRage(t *testing.T) {
	sim, war := newForeverTankOf(t, P1Talents, true)
	war.DefensiveStanceAura.Activate(sim)
	hitRage := func() float64 {
		war.SpendRage(sim, war.CurrentRage(), war.RageRefundMetrics)
		attack := war.CurrentTarget.AutoAttacks.MHAuto()
		result := attack.NewResult(&war.Unit)
		result.Outcome = core.OutcomeHit
		result.AttackerDamage = 1000
		result.Damage = 600 * war.PseudoStats.DamageTakenMultiplier
		result.PreAbsorbDamage = result.Damage
		attack.DealDamage(sim, result)
		return war.CurrentRage()
	}
	formula := 1000 * 2.5 * (1 - 0.38) / core.GetRageConversion(63)
	stanceOnly := war.PseudoStats.DamageTakenMultiplier
	if got, want := hitRage(), 0.9*formula; math.Abs(got-want) > 1e-6 {
		t.Errorf("a 1000 hit in Defensive Stance gave %.3f Rage, want %.3f", got, want)
	}
	war.GetAura("Shield Wall").Activate(sim)
	share := war.PseudoStats.DamageTakenMultiplier / stanceOnly
	if share >= 1 {
		t.Fatalf("Shield Wall leaves %.2f of the damage, want less than 1", share)
	}
	if got, want := hitRage(), 0.9*share*formula; math.Abs(got-want) > 1e-6 {
		t.Errorf("a 1000 hit under Shield Wall gave %.3f Rage, want %.3f", got, want)
	}
}

// TestForeverShieldBlockRecastRefills checks that casting Shield Block while its buff is still up
// (7 sec on a 5 sec cooldown) refreshes it with both charges, as wowsims/forever's shield_block.go
// does.
func TestForeverShieldBlockRecastRefills(t *testing.T) {
	sim, war := newForeverTank(t, P1Talents)
	aura := war.ShieldBlockAura
	cast := func() {
		t.Helper()
		war.AddRage(sim, 100, war.RageRefundMetrics)
		if !war.ShieldBlock.Cast(sim, war.CurrentTarget) {
			t.Fatalf("Shield Block didn't cast at %s", sim.CurrentTime)
		}
	}

	cast()
	aura.RemoveStack(sim) // a block spends a charge
	if got := aura.GetStacks(); got != 1 {
		t.Fatalf("Shield Block has %d charges after a block, want 1", got)
	}
	sim.AddPendingAction(&core.PendingAction{NextActionAt: 5 * time.Second, OnAction: func(*core.Simulation) {}})
	for !sim.Step() && sim.CurrentTime < 5*time.Second {
	}
	if !aura.IsActive() {
		t.Fatal("Shield Block ended before its cooldown came back")
	}
	cast()
	if got := aura.GetStacks(); got != 2 {
		t.Errorf("Shield Block recast while up has %d charges, want 2", got)
	}
	if got, want := aura.ExpiresAt(), sim.CurrentTime+7*time.Second; got != want {
		t.Errorf("Shield Block recast at %s ends at %s, want %s", sim.CurrentTime, got, want)
	}
}

// TestForeverShieldSlamIsMainHandSpecial checks that under Forever Shield Slam is a main-hand
// special (R-0010, EV-0012: the main hand's equip procs hear it) that no weapon proc, combat enchant
// or Windfury Totem hears (R-0041, EV-0155), with the main hand's attack table, and that Dual Wield
// Specialization and Furious Precision leave it alone.
func TestForeverShieldSlamIsMainHandSpecial(t *testing.T) {
	_, bare := newForeverTank(t, "--251533120331221351")
	_, specced := newForeverTank(t, "-000030005-251533120331221351") // Furious Precision 3/3, Dual Wield Specialization 5/5
	slam := specced.ShieldSlam.Spell

	if slam.ProcMask != core.ProcMaskMeleeMHSpecial {
		t.Errorf("Shield Slam's proc mask is %v, want the main-hand special mask", slam.ProcMask)
	}
	if !slam.Flags.Matches(core.SpellFlagSuppressWeaponProcs) || !slam.Flags.Matches(core.SpellFlagNoWindfuryTotem) {
		t.Errorf("Shield Slam's flags %v should suppress weapon procs and Windfury Totem", slam.Flags)
	}
	if slam.CastType != proto.CastType_CastTypeMainHand {
		t.Errorf("Shield Slam uses the %v attack table, want the main hand's", slam.CastType)
	}
	if bareSlam := bare.ShieldSlam.Spell; slam.DamageMultiplier != bareSlam.DamageMultiplier || slam.BonusHitRating != bareSlam.BonusHitRating {
		t.Errorf("Shield Slam with the off-hand talents: damage %v, hit %v; want the untalented %v and %v",
			slam.DamageMultiplier, slam.BonusHitRating, bareSlam.DamageMultiplier, bareSlam.BonusHitRating)
	}

	// An equip proc on the main hand's hits rolls on it at the main hand's speed.
	mainHandOnly := specced.AutoAttacks.NewPPMManager(6, core.ProcMaskMeleeMH)
	if got, want := mainHandOnly.Chance(slam.ProcMask), specced.AutoAttacks.MH().SwingSpeed*6/60; math.Abs(got-want) > 1e-9 {
		t.Errorf("a 6 PPM main hand proc rolls on Shield Slam at %v, want the main hand's %v", got, want)
	}
}

// TestForeverTankSheet checks the tank sheet (core/tank_sheet.go) of an Orc warrior with only a
// sword and the Bulwark against a level 63 boss under Forever: the level gap takes 0.6% off each of miss, parry
// and block (0.2% a level), the raid boss crits at Classic's 5.6% (so 140 Defense stops it, 440 in
// all; the Warcraft Logs tank kills, docs/tank_sim.md, Forever's boss crit), and crushes 15%.
// Target.forever_crit gives back the normal mobs' 0.6%, which 15 Defense stops.
func TestForeverTankSheet(t *testing.T) {
	sim, war := newForeverTankOf(t, "", true)
	boss := sim.Encounter.TargetUnits[0]
	sheet := core.TankSheet(&war.Unit, boss)

	near := func(name string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("%s is %.5f, want %.5f", name, got, want)
		}
	}
	// The Bulwark's 7 Defense: 0.28% more miss, parry and block, 0.28% less crit.
	near("Defense", sheet.Defense, 307)
	near("Miss", sheet.Miss, 0.044+0.0028)
	near("Parry", sheet.Parry, 0.044+0.0028)
	near("Block", sheet.Block, 0.044+0.0028)
	near("Crit", sheet.Crit, 0.056-0.0028)
	near("Crush", sheet.Crush, 0.15)
	near("Defense to stop crits", sheet.DefenseCritImmune, 440)
	near("Coverage", sheet.Coverage, sheet.Miss+sheet.Dodge+sheet.Parry+sheet.Block)
	near("Crush gap", sheet.CrushGap, 1-sheet.Crit-sheet.Coverage)
	near("Table total", sheet.Miss+sheet.Dodge+sheet.Parry+sheet.Block+sheet.Crit+sheet.Crush+sheet.Hit, 1)
	if sheet.Dodge <= 0 || sheet.Dodge > 0.1 {
		t.Errorf("Dodge is %.4f, want a naked warrior's few percent", sheet.Dodge)
	}
	// 1104 boss armor would be the target's; ours is the warrior's own armor from Agility.
	near("Armor reduction", sheet.ArmorReduction, sheet.Armor/(sheet.Armor+400+85*63))
	near("Effective health", sheet.EffectiveHealth, sheet.Health/(1-sheet.ArmorReduction)/war.PseudoStats.DamageTakenMultiplier)

	// 20 more Defense: 0.8% less crit, and 0.8% more of each of miss, dodge, parry and block.
	war.AddStatDynamic(sim, stats.Defense, 20)
	more := core.TankSheet(&war.Unit, boss)
	near("Crit at 327 Defense", more.Crit, 0.056-0.0108)
	near("Defense to stop crits at 327", more.DefenseCritImmune, 440)
	near("Miss at 327 Defense", more.Miss, 0.044+0.0108)
	near("Coverage at 320 Defense", more.Coverage-sheet.Coverage, 4*0.008)

	// The test boss swings 4192.05 to 5589.3 before its 320 attack power (4192.05 * 320 / 2478 on
	// top). At 327 Defense it can still crit, so its biggest swing is a crit.
	top := 4192.05 * (1.3333 + 320.0/(14*177))
	near("Biggest hit at 327 Defense", more.BiggestHit, top*2*(1-more.ArmorReduction)*war.PseudoStats.DamageTakenMultiplier)
	near("Biggest hit", sheet.BiggestHit, top*2*(1-sheet.ArmorReduction)*war.PseudoStats.DamageTakenMultiplier)

	// With Forever's normal-mob crit (Target.forever_crit, the sim's rule before the logs) the
	// boss crits only by the level gap, 0.6%: 315 Defense stops it, and at 327 its biggest swing is
	// a crushing blow.
	boss.PseudoStats.ForeverCrit = true
	old := core.TankSheet(&war.Unit, boss)
	near("forever_crit crit at 327 Defense", old.Crit, 0)
	near("forever_crit Defense to stop crits", old.DefenseCritImmune, 315)
	near("forever_crit biggest hit at 327 Defense", old.BiggestHit, top*1.5*(1-old.ArmorReduction)*war.PseudoStats.DamageTakenMultiplier)

	// With Classic's crit (Target.classic_crit) the boss crits 5.6% less our Defense past 300, and
	// 440 Defense stops it, over forever_crit too.
	boss.PseudoStats.ClassicCrit = true
	classic := core.TankSheet(&war.Unit, boss)
	near("Classic crit at 327 Defense", classic.Crit, 0.056-27*0.0004)
	near("Classic Defense to stop crits", classic.DefenseCritImmune, 440)
	boss.PseudoStats.ClassicCrit = false
	boss.PseudoStats.ForeverCrit = false

	// Our side: 8% special miss against a level 63 boss with no hit (Forever has no hit
	// suppression), and the boss dodges and parries by its Defense over our weapon skill.
	near("Melee miss", sheet.MeleeMiss, war.AttackTables[boss.UnitIndex][proto.CastType_CastTypeMainHand].BaseMissChance)
	if sheet.BossParry < sheet.BossDodge {
		t.Errorf("the boss parries %.4f, under its dodge %.4f", sheet.BossParry, sheet.BossDodge)
	}
}

// TestArmorCap checks that armor takes off at most 75% of a boss's hit, at 17,265 armor against a
// level 63 boss (400 + 85 * 63 = 5,755, and 17,265 / (17,265 + 5,755) = 0.75).
func TestArmorCap(t *testing.T) {
	sim, war := newForeverTank(t, "")
	boss := sim.Encounter.TargetUnits[0]
	for _, c := range []struct{ armor, want float64 }{{5755, 0.5}, {17265, 0.75}, {30000, 0.75}} {
		war.AddStatDynamic(sim, stats.Armor, c.armor-war.Armor())
		if got := core.TankSheet(&war.Unit, boss).ArmorReduction; math.Abs(got-c.want) > 1e-6 {
			t.Errorf("%.0f armor takes off %.4f, want %.4f", c.armor, got, c.want)
		}
	}
}

// bossAbilityOutcomes runs TestForeverBossMeleeAbility's fight, with set's changes to the boss, and
// sums the ability's outcomes on the warrior.
func bossAbilityOutcomes(t *testing.T, set func(*proto.Target)) (*proto.TargetedActionMetrics, *proto.RaidSimResult) {
	t.Helper()
	player := &proto.Player{
		Race:          proto.Race_RaceOrc,
		Class:         proto.Class_ClassWarrior,
		Level:         60,
		Equipment:     core.GetGearSet("../../../ui/tank_warrior/gear_sets", "p0.bis_sword_board").GearSet,
		TalentsString: P1Talents,
		Rotation:      &proto.APLRotation{},
		Spec:          PlayerOptionsBasic,
	}
	raid := core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
	target := googleProto.Clone(core.NewDefaultTarget()).(*proto.Target)
	target.SwingSpeed = 100 // nearly no white swings, so the ability's outcomes stand alone
	set(target)
	target.DualWield = true
	res := core.RunRaidSim(&proto.RaidSimRequest{
		Raid: raid,
		Encounter: &proto.Encounter{Duration: 300, Targets: []*proto.Target{target}, RaidDamage: []*proto.RaidDamageEvent{{
			SpellId: 24573, School: proto.SpellSchool_SpellSchoolPhysical, MinDamage: 2000, MaxDamage: 2000,
			Who: proto.RaidDamageEvent_BossTarget, EverySeconds: 1, Melee: true,
			HealingTakenMultiplier: 0.5, DebuffSeconds: 5,
		}}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1, Iterations: 20},
	})
	if res.Error != nil {
		t.Fatal(res.Error.Message)
	}
	got := &proto.TargetedActionMetrics{}
	for _, a := range res.EncounterMetrics.Targets[0].Actions {
		if a.Id.GetSpellId() != 24573 {
			continue
		}
		for _, tm := range a.Targets {
			got.Misses += tm.Misses
			got.Dodges += tm.Dodges
			got.Parries += tm.Parries
			got.Blocks += tm.Blocks
			got.Hits += tm.Hits
			got.Crushes += tm.Crushes
			got.Crits += tm.Crits
			got.BlockedCrits += tm.BlockedCrits
		}
	}
	return got, res
}

// TestForeverBossAbilityNoCrit checks that under Forever a raid boss's melee ability never crits,
// as in the Warcraft Logs' Hyjal kills (foreverSpecialCrits), while its white swings do.
func TestForeverBossAbilityNoCrit(t *testing.T) {
	got, _ := bossAbilityOutcomes(t, func(*proto.Target) {})
	if got.Crits != 0 || got.BlockedCrits != 0 {
		t.Errorf("the ability crit %d times and %d blocked, want none", got.Crits, got.BlockedCrits)
	}
	if got.Hits == 0 || got.Blocks == 0 {
		t.Errorf("the ability hit %d and was blocked %d times, want both above 0", got.Hits, got.Blocks)
	}
}

// TestForeverBossMeleeAbility checks a boss's melee ability (RaidDamageEvent.melee, the core's
// OutcomeEnemyMeleeSpecial) on a tanked warrior: it misses, is dodged, parried and blocked like a
// white swing, never crushes, and a landed hit leaves its healing taken debuff. The boss crits at
// Classic's rate (a raid boss, and classic_crit besides) and dual wields, so blocked crits come up and must be booked once, and the special
// attack takes no dual wield miss.
func TestForeverBossMeleeAbility(t *testing.T) {
	got, res := bossAbilityOutcomes(t, func(target *proto.Target) { target.ClassicCrit = true })
	// One a second from 0 to 300 s in each of the 20 iterations (passive spells book no casts).
	uses := int32(20 * 301)
	if sum := got.Misses + got.Dodges + got.Parries + got.Blocks + got.Hits + got.Crits + got.BlockedCrits; sum != uses {
		t.Errorf("the ability's outcomes add up to %d, want its %d uses, each booked once", sum, uses)
	}
	if got.BlockedCrits == 0 {
		t.Error("no blocked crits, want some with Classic's crit")
	}
	if miss := float64(got.Misses) / float64(uses); miss > 0.15 {
		t.Errorf("the ability misses %.1f%%, want the white swing's miss without the dual wield 19%%", 100*miss)
	}
	if got.Misses == 0 || got.Dodges == 0 || got.Parries == 0 || got.Blocks == 0 || got.Hits == 0 {
		t.Errorf("the ability's outcomes miss %d, dodge %d, parry %d, block %d, hit %d: want each above 0", got.Misses, got.Dodges, got.Parries, got.Blocks, got.Hits)
	}
	if got.Crushes != 0 {
		t.Errorf("the ability crushed %d times, want none", got.Crushes)
	}
	var debuffUptime float64
	for _, aura := range res.RaidMetrics.Parties[0].Players[0].Auras {
		if aura.Id.GetSpellId() == 24573 {
			debuffUptime = aura.UptimeSecondsAvg
		}
	}
	if debuffUptime < 200 {
		t.Errorf("the healing taken debuff was up %.0f s of 300, want most of the fight", debuffUptime)
	}
}

// TestForeverTankScore checks the tank score (core/tank_score.go) on the tank bench's warrior with
// the stand-in healer: the replay's least HPS of each iteration must agree with the run itself (the
// iterations it died in are the ones whose least HPS is over the healer's), and SafeDPS can't be
// over what the tank's whole-fight threat allows at the end.
func TestForeverTankScore(t *testing.T) {
	// The tank bench's request: the Valor set with raid buffs and consumes, about 7,000 health.
	data, err := os.ReadFile("../../../tools/tankbench/req/warrior_protection.json")
	if err != nil {
		t.Fatal(err)
	}
	rsr := &proto.RaidSimRequest{}
	if err := protojson.Unmarshal(data, rsr); err != nil {
		t.Fatal(err)
	}
	const iterations, seconds, hps = 400, 120, 500
	rsr.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
	rsr.Encounter.Duration, rsr.Encounter.DurationVariation = seconds, 0
	rsr.SimOptions.Iterations = iterations
	player := rsr.Raid.Parties[0].Players[0]
	player.HealingModel = &proto.HealingModel{Hps: hps, CadenceSeconds: 2, CadenceVariation: 1}
	player.TankScoring = &proto.TankScoring{}
	res := core.RunRaidSimConcurrent(rsr)
	if res.Error != nil {
		t.Fatal(res.Error.Message)
	}
	m := res.RaidMetrics.Parties[0].Players[0]
	score := m.TankScore
	if got := len(score.GetSurviveHps()); got != iterations {
		t.Fatalf("the replay has %d iterations, want %d", got, iterations)
	}
	over := 0
	for _, h := range score.SurviveHps {
		if h > hps {
			over++
		}
	}
	if got, want := m.ChanceOfDeath, float64(over)/iterations; math.Abs(got-want) > 1e-9 {
		t.Errorf("the run died in %.4f of the iterations, the replay says %.4f", got, want)
	}
	if over == 0 || over == iterations {
		t.Errorf("%d of %d iterations need more than %d HPS: pick a healer the test can tell apart", over, iterations, hps)
	}
	needed, stdErr, floor := core.TankScoreSummary(score, 0.05)
	if needed <= 0 || stdErr <= 0 || floor != 0 {
		t.Errorf("healing needed %.1f ± %.1f with a death floor of %.3f, want a positive need and error and no floor", needed, stdErr, floor)
	}
	// At the end the reference member may do pull ratio × the tank's threat / (0.7 × (t − 2)).
	ceiling := core.MeleePullRatio * m.Threat.Avg * seconds / (0.7 * (seconds - 2))
	if safe := score.SafeDps.Avg; safe <= 0 || safe > ceiling*1.05 {
		t.Errorf("SafeDPS %.0f, want above 0 and at most about %.0f", safe, ceiling)
	}
	// Each iteration's SafeDPS, which the paired test reads, averages to the distribution's.
	if got := len(score.SafeDpsEach); got != iterations {
		t.Fatalf("%d iterations of SafeDPS, want %d", got, iterations)
	}
	sum := 0.0
	for _, x := range score.SafeDpsEach {
		sum += x
	}
	if got, want := sum/iterations, score.SafeDps.Avg; math.Abs(got-want) > 1e-6*want {
		t.Errorf("each iteration's SafeDPS averages %.3f, the distribution says %.3f", got, want)
	}
}

// TestForeverDefensiveStanceThreat checks the November 2 development notes' Defensive Stance 80%
// (was 30%) and Defiance 7/13/20% (was 5/10/15%) threat bonuses, which multiply (two A_MOD_THREAT
// auras, 7376 and 12792; clients 70753 and 70755 unchanged, standards 37): x1.8 without Defiance,
// x1.8 x 1.2 = x2.16 with Defiance 3/3 and a shield.
func TestForeverDefensiveStanceThreat(t *testing.T) {
	for talents, want := range map[string]float64{"35--": 1.8, P1Talents: 1.8 * 1.2} {
		sim, war := newForeverTank(t, talents)
		for _, stance := range []*core.Aura{war.BattleStanceAura, war.DefensiveStanceAura, war.BerserkerStanceAura} {
			stance.Deactivate(sim)
		}
		base := war.PseudoStats.ThreatMultiplier
		war.DefensiveStanceAura.Activate(sim)
		if got := war.PseudoStats.ThreatMultiplier / base; math.Abs(got-want) > 1e-9 {
			t.Errorf("talents %q: Defensive Stance threat x%.4f, want x%.4f", talents, got, want)
		}
	}
}
