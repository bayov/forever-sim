package hunter

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
	googleProto "google.golang.org/protobuf/proto"
)

// newHunterSim builds a level 60 Forever hunter on the Survival set with the given talents.
func newHunterSim(t *testing.T, talents string, debuffs *proto.Debuffs) (*core.Simulation, *Hunter) {
	return newHunterSimAgainst(t, talents, debuffs, core.NewDefaultTarget())
}

func newHunterSimAgainst(t *testing.T, talents string, debuffs *proto.Debuffs, target *proto.Target) (*core.Simulation, *Hunter) {
	player := &proto.Player{
		Class:         proto.Class_ClassHunter,
		Race:          proto.Race_RaceHuman,
		Level:         60,
		Equipment:     core.GetGearSet("../../ui/hunter/gear_sets", "level60_phase1_synthetic_survival").GearSet,
		TalentsString: talents,
		Spec:          PlayerOptionsCat,
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, debuffs),
		Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{target}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(HunterAgent).GetHunter()
}

func costMultiplier(t *testing.T, hunter *Hunter, code int32) int32 {
	for _, spell := range hunter.Spellbook {
		if spell.SpellCode == code && spell.Cost != nil {
			return spell.Cost.Multiplier
		}
	}
	t.Fatalf("no spell with code %d and a cost", code)
	return 0
}

// TestEfficiencyClassMask checks that Efficiency (19416) cuts the costs its class mask names
// (Raptor Strike and Mongoose Bite share bit 2, Wing Clip 64, Lacerate word 1 bit 4096, inside
// Efficiency's 0x80081000; finding mechanics-20261031-1).
func TestEfficiencyClassMask(t *testing.T) {
	// Lethal Attacks 5 and Efficiency 5.
	_, hunter := newHunterSim(t, "-00505", &proto.Debuffs{})
	if hunter.Talents.Efficiency != 5 {
		t.Fatalf("Efficiency %d, want 5", hunter.Talents.Efficiency)
	}
	for _, c := range []struct {
		name string
		code int32
		want int32
	}{
		{"Raptor Strike", SpellCode_HunterRaptorStrike, 85},
		{"Mongoose Bite", SpellCode_HunterMongooseBite, 85},
		{"Wing Clip", SpellCode_HunterWingClip, 85},
		{"Lacerate", SpellCode_HunterLacerate, 85},
	} {
		if got := costMultiplier(t, hunter, c.code); got != c.want {
			t.Errorf("%s cost multiplier %d, want %d", c.name, got, c.want)
		}
	}
}

// TestResourcefulnessClassMask checks that Resourcefulness 1 (440529) takes 30% off the costs its
// mask names, Strider Kick included since client 1.60.1.70425 (mask word 2 bit 0x200000), and not
// Lacerate's (word 1 bit 4096).
func TestResourcefulnessClassMask(t *testing.T) {
	// The Survival preset's 34 points, with Resourcefulness 1 and Strider Kick.
	_, hunter := newHunterSim(t, "--500230230250122151", &proto.Debuffs{})
	if hunter.Talents.Resourcefulness != 1 || !hunter.Talents.StriderKick {
		t.Fatalf("Resourcefulness %d, Strider Kick %v, want 1 and true", hunter.Talents.Resourcefulness, hunter.Talents.StriderKick)
	}
	for _, c := range []struct {
		name string
		code int32
		want int32
	}{
		{"Raptor Strike", SpellCode_HunterRaptorStrike, 70},
		{"Mongoose Bite", SpellCode_HunterMongooseBite, 70},
		{"Wing Clip", SpellCode_HunterWingClip, 70},
		{"Strider Kick", SpellCode_HunterStriderKick, 70},
		{"Lacerate", SpellCode_HunterLacerate, 100},
	} {
		if got := costMultiplier(t, hunter, c.code); got != c.want {
			t.Errorf("%s cost multiplier %d, want %d", c.name, got, c.want)
		}
	}
}

// TestExposePreyWindow checks that Expose Prey (5% a rank) opens Mongoose Bite for 10 sec, as
// it has since build 70291, and only on a target with Hunter's Mark.
func TestExposePreyWindow(t *testing.T) {
	// The Survival preset's 34 points, with Expose Prey 2.
	const talents = "--500230230250122151"
	for _, mark := range []bool{true, false} {
		debuffs := &proto.Debuffs{}
		if mark {
			debuffs.HuntersMark = proto.TristateEffect_TristateEffectRegular
		}
		sim, hunter := newHunterSim(t, talents, debuffs)
		if hunter.Talents.ExposePrey != 2 {
			t.Fatalf("Expose Prey %d, want 2", hunter.Talents.ExposePrey)
		}
		target := hunter.CurrentTarget
		// 10% a hit, so 200 hits leave about 1 in 10^9 for no proc.
		for range 200 {
			hunter.WingClip.CalcAndDealDamage(sim, target, 1, hunter.WingClip.OutcomeAlwaysHit)
			if hunter.DefensiveState.IsActive() {
				break
			}
		}
		switch {
		case !mark && hunter.DefensiveState.IsActive():
			t.Errorf("Expose Prey opened Mongoose Bite without Hunter's Mark")
		case mark && !hunter.DefensiveState.IsActive():
			t.Errorf("Expose Prey never opened Mongoose Bite in 200 hits")
		case mark:
			if got := hunter.DefensiveState.RemainingDuration(sim); got != 10*time.Second {
				t.Errorf("Expose Prey opened Mongoose Bite for %v, want 10s", got)
			}
		}
	}
}

// TestDodgeKeepsExposePreyWindow checks that a dodge opens Mongoose Bite for 5 sec but never shortens
// an Expose Prey window with 5 sec or more left (user ruling 2026-12-31, Forever's Warcraft Logs: 5
// of 6 Expose Prey windows with a later dodge and no bite ran the full 10.0 sec).
func TestDodgeKeepsExposePreyWindow(t *testing.T) {
	sim, hunter := newHunterSim(t, "--500230230250122151", &proto.Debuffs{})
	// The trigger reads only the outcome, so any spell stands in for the mob's swing.
	dodge := func(at time.Duration) {
		sim.CurrentTime = at
		result := hunter.WingClip.NewResult(&hunter.Unit)
		result.Outcome = core.OutcomeDodge
		hunter.OnSpellHitTaken(sim, hunter.WingClip, result)
	}
	window := func() time.Duration {
		if !hunter.DefensiveState.IsActive() {
			return 0
		}
		return hunter.DefensiveState.RemainingDuration(sim)
	}

	// A dodge with no window open opens one for 5 sec.
	dodge(0)
	if got := window(); got != 5*time.Second {
		t.Errorf("a dodge opened Mongoose Bite for %v, want 5s", got)
	}
	hunter.DefensiveState.Deactivate(sim)

	// Expose Prey's 10 sec window, as its proc opens it.
	hunter.DefensiveState.Duration = 10 * time.Second
	hunter.DefensiveState.Activate(sim)
	for _, c := range []struct {
		at, want time.Duration
	}{
		{3 * time.Second, 7 * time.Second}, // 7 sec left: the dodge keeps the window to its end
		{5 * time.Second, 5 * time.Second}, // 5 sec left: unchanged either way
		{7 * time.Second, 5 * time.Second}, // 3 sec left: the dodge's 5 sec run longer
	} {
		dodge(c.at)
		if got := window(); got != c.want {
			t.Errorf("a dodge at %v into Expose Prey leaves Mongoose Bite open %v, want %v", c.at, got, c.want)
		}
	}
}

// TestImprovedTrackingGenericBoss checks that Improved Tracking's 5% counts against the generic
// Level 60 boss (type Unknown, standards 19), whose real type a hunter can always track, and
// against a Humanoid, but not against a Mechanical, which no tracking covers.
func TestImprovedTrackingGenericBoss(t *testing.T) {
	// Improved Tracking 5.
	const talents = "--5"
	for _, c := range []struct {
		mobType proto.MobType
		want    float64
	}{
		{proto.MobType_MobTypeUnknown, 1.05},
		{proto.MobType_MobTypeHumanoid, 1.05},
		{proto.MobType_MobTypeMechanical, 1},
	} {
		target := googleProto.Clone(core.NewDefaultTarget()).(*proto.Target)
		target.MobType = c.mobType
		_, hunter := newHunterSimAgainst(t, talents, &proto.Debuffs{}, target)
		if hunter.Talents.ImprovedTracking != 5 {
			t.Fatalf("Improved Tracking %d, want 5", hunter.Talents.ImprovedTracking)
		}
		for castType, at := range hunter.AttackTables[hunter.CurrentTarget.UnitIndex] {
			if at != nil && at.DamageDealtMultiplier != c.want {
				t.Errorf("%v, cast type %v: damage multiplier %.3f, want %.3f", c.mobType, castType, at.DamageDealtMultiplier, c.want)
			}
		}
	}
}

// TestPetAbilityDamage checks Claw's and Bite's damage at each level the pet has them against the
// client (build 1.60.1.70338): base points times 1 -/+ half the variance, rounded. Bite at 60 is
// 81 to 99 (17261: 90, variance 0.2), as in Classic.
func TestPetAbilityDamage(t *testing.T) {
	type effect struct{ basePoints, variance float64 }
	for _, c := range []struct {
		name   string
		table  map[int32][2]float64
		client map[int32]effect
	}{
		{"Claw", petClawDamage, map[int32]effect{25: {19, 0.31578946114}, 40: {31, 0.32258063555}, 50: {42, 0.33333334327}, 60: {51, 0.3137255013}}},
		{"Bite", petBiteDamage, map[int32]effect{25: {34, 0.17647059262}, 40: {54, 0.18518517911}, 50: {73, 0.19178082049}, 60: {90, 0.20000000298}}},
	} {
		for level, e := range c.client {
			want := [2]float64{math.Round(e.basePoints * (1 - e.variance/2)), math.Round(e.basePoints * (1 + e.variance/2))}
			if got := c.table[level]; got != want {
				t.Errorf("%s at level %d: %v, want %v", c.name, level, got, want)
			}
		}
	}
}

// TestForeverPetAbilityRows checks the level 60 Lightning Breath, Demoralizing Screech and Scorpid
// Poison under Forever against their client rows (25012, 24579, 24587): base points times 1 -/+
// half the variance, rounded, and the pet's 1.5 sec global cooldown.
func TestForeverPetAbilityRows(t *testing.T) {
	for _, c := range []struct {
		name                 string
		got                  [2]float64
		basePoints, variance float64
	}{
		{"Lightning Breath", foreverLightningBreath60, 92, 0.1320754736661911},
		{"Demoralizing Screech", foreverScreech60, 33, 0.5555555820465088},
	} {
		want := [2]float64{math.Round(c.basePoints * (1 - c.variance/2)), math.Round(c.basePoints * (1 + c.variance/2))}
		if c.got != want {
			t.Errorf("%s at level 60: %v, want %v", c.name, c.got, want)
		}
	}
	if foreverScorpidPoisonTick60 != 5 {
		t.Errorf("Scorpid Poison ticks for %v at 60, want 5", foreverScorpidPoisonTick60)
	}

	_, hunter := newHunterSim(t, "", &proto.Debuffs{})
	spells := hunter.pet.closers
	for _, action := range hunter.pet.foreverActions {
		spells = append(spells, action.spell)
	}
	for _, spell := range spells {
		if got := spell.DefaultCast.GCD; got != 1500*time.Millisecond {
			t.Errorf("%v: the pet's global cooldown is %v, want 1.5s", spell.ActionID, got)
		}
	}
}

// TestHuntersMarkDuty checks the hunter's own Hunter's Mark, which every preset casts with the raid's
// debuff off (standards 23, Mark duty assumed): it puts the same mark on the target as the
// debuff (90 ranged attack power at level 60 since Blizzard's 2026-12-04 class tuning, t/2438971,
// core.ForeverHuntersMarkRank4), for 2 min, at 60 mana.
func TestHuntersMarkDuty(t *testing.T) {
	sim, hunter := newHunterSim(t, "", &proto.Debuffs{})
	target := hunter.CurrentTarget
	table := hunter.AttackTables[target.UnitIndex][proto.CastType_CastTypeRanged]
	if table.BonusAttackPowerTaken != 0 {
		t.Fatalf("ranged attack power against the target before the mark: %v, want 0", table.BonusAttackPowerTaken)
	}
	if hunter.HuntersMark == nil {
		t.Fatal("no Hunter's Mark spell")
	}
	if got := hunter.HuntersMark.ActionID.SpellID; got != 14325 {
		t.Errorf("Hunter's Mark spell %d, want rank 4 (14325)", got)
	}
	mana := hunter.CurrentMana()
	if !hunter.HuntersMark.Cast(sim, target) {
		t.Fatal("Hunter's Mark didn't cast")
	}
	if spent := mana - hunter.CurrentMana(); spent != 60 {
		t.Errorf("Hunter's Mark cost %v mana, want 60", spent)
	}
	if core.ForeverHuntersMarkRank4 != 90 {
		t.Errorf("Hunter's Mark rank 4: %v, want 90 (Blizzard 2026-12-04, was 143)", core.ForeverHuntersMarkRank4)
	}
	if got := table.BonusAttackPowerTaken; got != core.ForeverHuntersMarkRank4 {
		t.Errorf("ranged attack power against the marked target: %v, want %v", got, core.ForeverHuntersMarkRank4)
	}
	if aura := target.GetActiveAuraWithTag(core.HuntersMarkAuraTag); aura == nil || aura.RemainingDuration(sim) != 2*time.Minute {
		t.Errorf("mark aura %v, want 2 min left", aura)
	}
}

// TestScorpidSting checks the hunter's own Scorpid Sting (no preset casts it since it is no duty,
// standards 23): 9% of base mana, 2% off the target's chance to hit for 20 sec, 65 with Improved
// Stings 3, and it takes the place of the hunter's Serpent Sting.
func TestScorpidSting(t *testing.T) {
	for _, c := range []struct {
		talents  string
		duration time.Duration
	}{
		{"", 20 * time.Second},
		// Lethal Attacks 5 and Improved Stings 3.
		{"-0053", 65 * time.Second},
	} {
		sim, hunter := newHunterSim(t, c.talents, &proto.Debuffs{})
		target := hunter.CurrentTarget
		hunter.DistanceFromTarget = 25
		if hunter.ScorpidSting == nil {
			t.Fatal("no Scorpid Sting spell")
		}
		hunter.SerpentSting.Dot(target).Apply(sim)
		miss := target.PseudoStats.IncreasedMissChance
		mana := hunter.CurrentMana()
		if !hunter.ScorpidSting.Cast(sim, target) {
			t.Fatal("Scorpid Sting didn't cast")
		}
		if spent, want := mana-hunter.CurrentMana(), 0.09*hunter.BaseMana; math.Abs(spent-want) > 1e-6 {
			t.Errorf("Scorpid Sting cost %v mana, want %v (9%% of base mana)", spent, want)
		}
		aura := hunter.scorpidStingAuras.Get(target)
		for !aura.IsActive() && sim.CurrentTime < 2*time.Second {
			if sim.Step() {
				break
			}
		}
		if !aura.IsActive() {
			t.Fatal("Scorpid Sting didn't land")
		}
		if got := aura.Duration; got != c.duration {
			t.Errorf("talents %q: Scorpid Sting lasts %v, want %v", c.talents, got, c.duration)
		}
		if got := target.PseudoStats.IncreasedMissChance - miss; math.Abs(got-0.02) > 1e-9 {
			t.Errorf("Scorpid Sting raised the target's miss chance by %v, want 0.02", got)
		}
		if hunter.SerpentSting.Dot(target).IsActive() {
			t.Error("Serpent Sting still up after Scorpid Sting")
		}
	}
}

// TestPushbackFlags checks the client's interrupt flags (1.60.1.70425): Multi-Shot's lack the
// pushback bit, Aimed Shot's carry it.
func TestPushbackFlags(t *testing.T) {
	_, hunter := newHunterSim(t, "", &proto.Debuffs{})
	if got := hunter.MultiShot.PushbackReduction; got != 1 {
		t.Errorf("Multi-Shot pushback reduction %v, want 1", got)
	}
	if got := hunter.AimedShot.PushbackReduction; got != 0 {
		t.Errorf("Aimed Shot pushback reduction %v, want 0", got)
	}
}

// TestSniperShotMarksmanshipTalents checks that Efficiency and Mortal Shots cover Sniper Shot since
// client 1.60.1.70425 (both masks gained its bit, word 3 0x800000), on the Lone Wolf build's
// Efficiency 5 and Mortal Shots 5.
func TestSniperShotMarksmanshipTalents(t *testing.T) {
	_, hunter := newHunterSim(t, "5-0053552511503051-5", &proto.Debuffs{})
	if hunter.SniperShot == nil || hunter.Talents.Efficiency != 5 || hunter.Talents.MortalShots != 5 {
		t.Fatalf("Sniper Shot %v, Efficiency %d, Mortal Shots %d, want a spell, 5 and 5", hunter.SniperShot != nil, hunter.Talents.Efficiency, hunter.Talents.MortalShots)
	}
	if got := costMultiplier(t, hunter, SpellCode_HunterSniperShot); got != 85 {
		t.Errorf("Sniper Shot cost multiplier %d, want 85", got)
	}
	// The same crit damage as Aimed Shot, which Mortal Shots has always covered (1.30 with rank 5).
	if got, want := hunter.SniperShot.CritDamageBonus, hunter.AimedShot.CritDamageBonus; math.Abs(got-want) > 1e-9 || math.Abs(want-1.30) > 1e-9 {
		t.Errorf("Sniper Shot crit damage %v, Aimed Shot %v, want both 1.30", got, want)
	}
}

// TestMultiShotCast checks that Multi-Shot has the 0.5 sec cast the report assumes (wowsims/forever
// 3fe8cfe64; client 1.60.1.70425's casting time index says none) and keeps the Auto Shot timer.
func TestMultiShotCast(t *testing.T) {
	_, hunter := newHunterSim(t, "", &proto.Debuffs{})
	if got := hunter.MultiShot.DefaultCast.CastTime; got != 500*time.Millisecond {
		t.Errorf("Multi-Shot cast time %v, want 500ms", got)
	}
	if !hunter.MultiShot.Flags.Matches(core.SpellFlagKeepsSwingTimer) {
		t.Errorf("Multi-Shot resets the Auto Shot timer, want it kept")
	}
}

// TestPredatorsEdgeRaptorStrike checks that Predator's Edge 5/5 reaches Raptor Strike's crit damage
// twice, compounded, for 2.69 times (wowsims/forever's raptor_strike.go, EV-0134: 2.690 over 497
// crits at 5/5), and Mongoose Bite's once, for 2.30.
func TestPredatorsEdgeRaptorStrike(t *testing.T) {
	_, hunter := newHunterSim(t, SurvivalTalents, &proto.Debuffs{})
	if hunter.Talents.PredatorsEdge != 5 {
		t.Fatalf("Predator's Edge %d/5 in the Survival talents, want 5/5", hunter.Talents.PredatorsEdge)
	}
	table := hunter.AttackTables[hunter.CurrentTarget.UnitIndex][proto.CastType_CastTypeMainHand]
	for _, c := range []struct {
		spell *core.Spell
		want  float64
	}{
		{hunter.RaptorStrikeHit, 2.69},
		{hunter.MongooseBite, 2.30},
	} {
		if got := c.spell.CritMultiplier(table); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%v crits for %.4f times, want %.2f", c.spell.ActionID, got, c.want)
		}
	}
}

// TestQueuedRaptorStrikeKeepsDualWieldPenalty checks that under Forever a queued Raptor Strike leaves
// the off hand's dual-wield miss penalty on, as Heroic Strike does since "Queueing Heroic Strike will
// no longer increase off-hand hit chance"; Classic's queue still lifts it.
func TestQueuedRaptorStrikeKeepsDualWieldPenalty(t *testing.T) {
	for ruleset, want := range map[proto.Ruleset]bool{proto.Ruleset_RulesetForever: false, proto.Ruleset_RulesetClassic: true} {
		sim, hunter := newHunterPetSim(t, proto.Hunter_Options_Two, ruleset)
		queued := hunter.GetAura("Raptor Strike Queued")
		if queued == nil {
			t.Fatalf("%v: no Raptor Strike queue aura", ruleset)
		}
		queued.Activate(sim)
		if got := hunter.PseudoStats.DisableDWMissPenalty; got != want {
			t.Errorf("%v: a queued Raptor Strike lifts the dual-wield miss penalty: %v, want %v", ruleset, got, want)
		}
		queued.Deactivate(sim)
		if hunter.PseudoStats.DisableDWMissPenalty {
			t.Errorf("%v: the penalty stays lifted after the queue ends", ruleset)
		}
	}
}

// TestForeverTrapsRollWithSpellHit checks that under Forever Immolation and Explosive Trap roll with
// the hunter's spell hit (wowsims/forever's traps.go), where Classic's traps ignored it: against a
// level 63 boss, 17% of them miss without hit and 1% with 20%.
func TestForeverTrapsRollWithSpellHit(t *testing.T) {
	const casts = 3000
	// Immolation Trap counts no hits or misses, so a miss is a cast that leaves no burn.
	immolationMisses := func(sim *core.Simulation, hunter *Hunter) float64 {
		spell, target := hunter.ImmolationTrap, hunter.CurrentTarget
		dot := spell.Dot(target)
		misses := 0
		for i := 0; i < casts; i++ {
			spell.ApplyEffects(sim, target, spell)
			for sim.NextEventTime() <= sim.CurrentTime && !sim.Step() {
			}
			if dot.IsActive() {
				dot.Deactivate(sim)
			} else {
				misses++
			}
		}
		return float64(misses) / casts
	}
	explosiveMisses := func(sim *core.Simulation, hunter *Hunter) float64 {
		spell, target := hunter.ExplosiveTrap, hunter.CurrentTarget
		for i := 0; i < casts; i++ {
			spell.ApplyEffects(sim, target, spell)
		}
		for sim.CurrentTime < time.Second && !sim.Step() {
		}
		return float64(spell.SpellMetrics()[target.UnitIndex].Misses) / casts
	}
	for name, misses := range map[string]func(*core.Simulation, *Hunter) float64{
		"Immolation Trap": immolationMisses,
		"Explosive Trap":  explosiveMisses,
	} {
		for _, c := range []struct{ hit, low, high float64 }{{0, 0.14, 0.20}, {20, 0, 0.025}} {
			sim, hunter := newHunterPetSim(t, proto.Hunter_Options_Two, proto.Ruleset_RulesetForever)
			hunter.AddStatDynamic(sim, stats.SpellHit, c.hit*core.SpellHitRatingPerHitChance)
			if got := misses(sim, hunter); got < c.low || got > c.high {
				t.Errorf("%s misses %.1f%% with %v%% spell hit, want %.1f%% to %.1f%%", name, got*100, c.hit, c.low*100, c.high*100)
			}
		}
	}
}
