package protection

import (
	"math"
	"os"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
	"google.golang.org/protobuf/encoding/protojson"
	googleProto "google.golang.org/protobuf/proto"
)

// The Protection paladin's tank abilities and talents under Forever (client 1.60.1.70753, the
// October 30 hotfix's rows; docs/tank_paladin.md has the audit). Each test checks that the
// mechanic moves exactly what the client says, against the same paladin without it.

const mirahsSong = 15806         // a one-handed sword
const draconianDeflector = 12602 // a shield, 7 Defense
const arcaniteReaper = 12784     // a two-hander

// protSim is a level 60 Human Protection paladin under Forever with a sword and a shield (or the
// items given), Righteous Fury on, no rotation, against a level 63 boss that attacks the paladin.
func protSim(t *testing.T, talents string, options *proto.PaladinOptions, items ...int32) (*core.Simulation, *ProtectionPaladin) {
	t.Helper()
	return protSimRuleset(t, proto.Ruleset_RulesetForever, talents, options, items...)
}

// protSimRuleset is protSim under the ruleset given.
func protSimRuleset(t *testing.T, ruleset proto.Ruleset, talents string, options *proto.PaladinOptions, items ...int32) (*core.Simulation, *ProtectionPaladin) {
	t.Helper()
	return protSimRace(t, ruleset, proto.Race_RaceHuman, talents, options, items...)
}

// protSimRace is protSim under the ruleset given, of the race given.
func protSimRace(t *testing.T, ruleset proto.Ruleset, race proto.Race, talents string, options *proto.PaladinOptions, items ...int32) (*core.Simulation, *ProtectionPaladin) {
	t.Helper()
	if options == nil {
		options = &proto.PaladinOptions{PrimarySeal: proto.PaladinSeal_Fury, RighteousFury: true}
	}
	if len(items) == 0 {
		items = []int32{mirahsSong, draconianDeflector}
	}
	equipment := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range equipment {
		equipment[i] = &proto.ItemSpec{}
	}
	equipment[proto.ItemSlot_ItemSlotMainHand].Id = items[0]
	if len(items) > 1 {
		equipment[proto.ItemSlot_ItemSlotOffHand].Id = items[1]
	}
	player := &proto.Player{
		Race:          race,
		Class:         proto.Class_ClassPaladin,
		Level:         60,
		Equipment:     &proto.EquipmentSpec{Items: equipment},
		TalentsString: talents,
		Rotation:      &proto.APLRotation{},
		Spec:          &proto.Player_ProtectionPaladin{ProtectionPaladin: &proto.ProtectionPaladin{Options: options}},
	}
	raid := core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
	target := googleProto.Clone(core.NewDefaultTarget()).(*proto.Target)
	target.Level = 63
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{target}},
		SimOptions: &proto.SimOptions{Ruleset: ruleset, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	return sim, sim.Raid.Parties[0].Players[0].(*ProtectionPaladin)
}

func near(t *testing.T, name string, got, want, tolerance float64) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Errorf("%s = %.4f, want %.4f", name, got, want)
	}
}

func spell(t *testing.T, pal *ProtectionPaladin, id int32) *core.Spell {
	t.Helper()
	s := pal.GetSpell(core.ActionID{SpellID: id})
	if s == nil {
		t.Fatalf("spell %d not registered", id)
	}
	return s
}

// bossHit is one boss melee swing of raw damage on the paladin that always lands as a plain hit,
// and what the paladin took from it.
func bossHit(sim *core.Simulation, pal *ProtectionPaladin, raw float64) float64 {
	boss := sim.Encounter.TargetUnits[0]
	swing := boss.AutoAttacks.MHAuto()
	return swing.CalcAndDealDamage(sim, &pal.Unit, raw, swing.OutcomeAlwaysHit).Damage
}

// TestHolyShieldRank4 checks Holy Shield's rank 4 at level 60 (1239570, the October 30 hotfix's new
// top rank): 240 mana, 30% block for 10 sec or 4 blocks, 221 Holy damage a block plus 8% of spell
// power at 1.2 times the threat (on top of Righteous Fury's), on the 10 sec cooldown the ranks share.
func TestHolyShieldRank4(t *testing.T) {
	sim, pal := protSim(t, "-00000000000001", nil)
	hs := spell(t, pal, 1239570)
	if got := hs.Cost.GetCurrentCost(); got != 240 {
		t.Errorf("Holy Shield rank 4 costs %.0f, want 240", got)
	}
	if hs.RequiredLevel != 60 || hs.CD.Duration != 10*time.Second {
		t.Errorf("Holy Shield rank 4: level %d, cooldown %s, want 60 and 10s", hs.RequiredLevel, hs.CD.Duration)
	}
	block := pal.GetStat(stats.Block)
	hs.Cast(sim, pal.CurrentTarget)
	aura := pal.GetAuraByID(core.ActionID{SpellID: 1239570})
	if aura == nil || !aura.IsActive() || aura.Duration != 10*time.Second || aura.GetStacks() != 4 {
		t.Fatalf("Holy Shield rank 4 aura: %v, want 10 sec and 4 charges", aura)
	}
	near(t, "Holy Shield block", pal.GetStat(stats.Block)-block, 30*core.BlockRatingPerBlockChance, 1e-6)
	if spell(t, pal, 20928).CD.IsReady(sim) {
		t.Errorf("rank 3 is ready right after rank 4, want the shared 10 sec cooldown")
	}

	proc := pal.GetSpell(core.ActionID{SpellID: 1239570, Tag: 1})
	if proc == nil {
		t.Fatalf("no rank 4 block damage spell")
	}
	// A reading of the damage that can't miss (it never crits): base 181 plus 6.5% of spell power
	// since Blizzard's Dec 4 class tuning (live Dec 7; hotfix push 114696, was 221 and 8%).
	pal.AddStatDynamic(sim, stats.SpellPower, 100)
	proc.BonusHitRating = 1e6
	m := &proc.SpellMetrics()[pal.CurrentTarget.UnitIndex]
	before := m.TotalDamage
	proc.ApplyEffects(sim, pal.CurrentTarget, proc)
	near(t, "Holy Shield block damage", m.TotalDamage-before,
		(181+0.065*pal.GetStat(stats.SpellPower))*pal.CurrentTarget.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexHoly], 1)
	proc.BonusHitRating = 0
	result := proc.CalcDamage(sim, pal.CurrentTarget, 181, proc.OutcomeAlwaysHit)
	// Threat: 1.2 for the shield, 1.9 for Righteous Fury's Holy threat, 1.8 for its all threat.
	near(t, "Holy Shield threat a point", result.Threat/result.Damage, 1.2*1.9*1.8, 1e-9)

	// A block spends a charge and deals the damage.
	boss := sim.Encounter.TargetUnits[0]
	swing := boss.AutoAttacks.MHAuto()
	blocked := swing.NewResult(&pal.Unit)
	blocked.Outcome = core.OutcomeBlock
	casts := proc.SpellMetrics()[pal.CurrentTarget.UnitIndex].Casts
	aura.OnSpellHitTaken(aura, sim, swing, blocked)
	if aura.GetStacks() != 3 || proc.SpellMetrics()[pal.CurrentTarget.UnitIndex].Casts != casts+1 {
		t.Errorf("a block left %d charges and %d damage casts, want 3 and 1", aura.GetStacks(), proc.SpellMetrics()[pal.CurrentTarget.UnitIndex].Casts-casts)
	}
}

// TestSealOfFury checks Seal of Fury rank 7 (20423): 200 mana, 30 sec; each landed white swing adds
// 29 Holy damage plus 8.2% of spell power (20418), and with a shield on, an absorb of all of it;
// Judgement of Fury (20414) does 125 + 2 × 3.03 Holy, an 8.76% spread, plus 35.2% of spell power.
// Those are the Dec 7 rows (Blizzard's Dec 4 class tuning, hotfix push 114696; was 35 + 10% and
// 153 + 3.69 a level + 42.9%). All of it is Holy, so Righteous Fury's 1.9 × 1.8 threat.
func TestSealOfFury(t *testing.T) {
	sim, pal := protSim(t, "", nil)
	seal := spell(t, pal, 20423)
	if got := seal.Cost.GetCurrentCost(); got != 200 {
		t.Errorf("Seal of Fury costs %.0f, want 200", got)
	}
	seal.Cast(sim, pal.CurrentTarget)
	aura := pal.GetAuraByID(core.ActionID{SpellID: 20423})
	if aura == nil || !aura.IsActive() || aura.Duration != 30*time.Second {
		t.Fatalf("Seal of Fury aura %v, want up for 30 sec", aura)
	}

	proc := spell(t, pal, 20418)
	pal.AddStatDynamic(sim, stats.SpellPower, 200)
	sp := pal.GetStat(stats.SpellPower)
	mh := pal.AutoAttacks.MHAuto()
	white := mh.NewResult(pal.CurrentTarget)
	white.Outcome = core.OutcomeHit
	shield := pal.GetAuraByID(core.ActionID{SpellID: 20423, Tag: 1})
	for i := 0; i < 20; i++ {
		before := proc.SpellMetrics()[pal.CurrentTarget.UnitIndex]
		aura.OnSpellHitDealt(aura, sim, mh, white)
		after := proc.SpellMetrics()[pal.CurrentTarget.UnitIndex]
		if after.Casts != before.Casts+1 {
			t.Fatalf("a white hit cast the seal's hit %d times, want once", after.Casts-before.Casts)
		}
		if after.Crits != before.Crits {
			continue
		}
		dealt := after.TotalDamage - before.TotalDamage
		near(t, "Seal of Fury hit", dealt, (29+0.082*sp)*pal.CurrentTarget.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexHoly], 2)
		// The hit's damage is booked in whole points and its threat on the unrounded hit, so
		// within half a point of a 45 point hit.
		near(t, "Seal of Fury threat a point", (after.TotalThreat-before.TotalThreat)/dealt, 1.9*1.8, 0.04)
		if !shield.IsActive() {
			t.Fatalf("no Seal of Fury absorb with a shield on")
		}
		// The absorb is the hit less the level share (core.LevelPayoutShare): a boss swing bigger than
		// it loses exactly that much.
		shield.Deactivate(sim)
		raw := bossHit(sim, pal, 1000)
		aura.OnSpellHitDealt(aura, sim, mh, white)
		near(t, "Seal of Fury absorb", raw-bossHit(sim, pal, 1000), dealt*4365/4763, 2)
		if shield.IsActive() {
			t.Errorf("the absorb is still up after a hit bigger than it")
		}
		break
	}
	missed := mh.NewResult(pal.CurrentTarget)
	missed.Outcome = core.OutcomeMiss
	casts := proc.SpellMetrics()[pal.CurrentTarget.UnitIndex].Casts
	aura.OnSpellHitDealt(aura, sim, mh, missed)
	if proc.SpellMetrics()[pal.CurrentTarget.UnitIndex].Casts != casts {
		t.Errorf("a missed swing cast the seal's hit")
	}

	judgement := spell(t, pal, 20414)
	low, high := math.Inf(1), 0.0
	// Roll the judgement itself and read its normal hits.
	judgement.BonusHitRating = 10000
	for i := 0; i < 400; i++ {
		before := judgement.SpellMetrics()[pal.CurrentTarget.UnitIndex]
		judgement.ApplyEffects(sim, pal.CurrentTarget, judgement)
		after := judgement.SpellMetrics()[pal.CurrentTarget.UnitIndex]
		if after.Crits != before.Crits {
			continue
		}
		d := (after.TotalDamage - before.TotalDamage) / pal.CurrentTarget.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexHoly]
		low, high = min(low, d), max(high, d)
	}
	base := 125 + 2*3.03
	near(t, "Judgement of Fury lowest", low, base*(1-0.08759/2)+0.352*sp, 3)
	near(t, "Judgement of Fury highest", high, base*(1+0.08759/2)+0.352*sp, 3)

	// Judgement judges the active seal.
	jud := spell(t, pal, 20271)
	before := judgement.SpellMetrics()[pal.CurrentTarget.UnitIndex].Casts
	jud.Cast(sim, pal.CurrentTarget)
	if judgement.SpellMetrics()[pal.CurrentTarget.UnitIndex].Casts != before+1 {
		t.Errorf("Judgement under Seal of Fury didn't cast Judgement of Fury")
	}

	// Forever's downranking penalty hits heals only (user ruling, 2026-11-08), so every rank of
	// the seal keeps its full coefficients.
	near(t, "rank 7 hit's coefficient", proc.BonusCoefficient, 0.082, 1e-9)
	near(t, "Judgement of Fury rank 7's coefficient", judgement.BonusCoefficient, 0.352, 1e-9)
	near(t, "rank 4 hit's coefficient", spell(t, pal, 20415).BonusCoefficient, 0.082, 1e-9)
	near(t, "Judgement of Fury rank 4's coefficient", spell(t, pal, 20411).BonusCoefficient, 0.352, 1e-9)

	// When the penalty takes damage spells too, the seal's hit and judgement are rank-less
	// sub-spells that still carry their seal rank's learn level. The top rank (58) keeps its
	// coefficients at 60, and rank 4 (34: its hit 20415, its judgement 20411) keeps
	// 1 - 5% x (60 - 17 - 34) = 55% of them.
	defer func(scope core.DownrankKind) { core.ForeverDownrankScope = scope }(core.ForeverDownrankScope)
	core.ForeverDownrankScope = core.DownrankHeal | core.DownrankDamage
	_, dr := protSim(t, "", nil)
	near(t, "rank 7 hit's coefficient with damage downranked", spell(t, dr, 20418).BonusCoefficient, 0.082, 1e-9)
	near(t, "Judgement of Fury rank 7's coefficient with damage downranked", spell(t, dr, 20414).BonusCoefficient, 0.352, 1e-9)
	near(t, "rank 4 hit's coefficient with damage downranked", spell(t, dr, 20415).BonusCoefficient, 0.082*0.55, 1e-9)
	near(t, "Judgement of Fury rank 4's coefficient with damage downranked", spell(t, dr, 20411).BonusCoefficient, 0.352*0.55, 1e-9)
}

// TestJudgementOfFuryRanged checks Judgement of Fury (20414) after the November 11 hotfixes'
// "Judgement changed to now be considered a Ranged Attack" (t/2403040 post 8): a ranged special
// that melee-keyed procs miss, rolled on the ranged attack table, and still the seal hit's threat
// a point of damage (Righteous Fury on Holy, no threat of its own).
func TestJudgementOfFuryRanged(t *testing.T) {
	sim, pal := protSim(t, "", nil)
	judgement := spell(t, pal, 20414)
	if judgement.ProcMask != core.ProcMaskRangedSpecial || judgement.ProcMask.Matches(core.ProcMaskMelee) ||
		judgement.CastType != proto.CastType_CastTypeRanged || judgement.DefenseType != core.DefenseTypeRanged {
		t.Fatalf("Judgement of Fury proc mask %v, cast type %v, defense %v, want a ranged special",
			judgement.ProcMask, judgement.CastType, judgement.DefenseType)
	}

	tables := pal.AttackTables[pal.CurrentTarget.UnitIndex]
	ranged, mh := tables[proto.CastType_CastTypeRanged], tables[proto.CastType_CastTypeMainHand]
	metrics := &judgement.SpellMetrics()[pal.CurrentTarget.UnitIndex]
	ranged.BaseMissChance, mh.BaseMissChance = 2, -1
	for range 20 {
		judgement.ApplyEffects(sim, pal.CurrentTarget, judgement)
	}
	if metrics.Misses != 20 {
		t.Errorf("Judgement of Fury missed %d of 20 with the ranged table always missing, want 20", metrics.Misses)
	}
	ranged.BaseMissChance, mh.BaseMissChance = -1, 2
	before := *metrics
	for range 20 {
		judgement.ApplyEffects(sim, pal.CurrentTarget, judgement)
	}
	if metrics.Misses != before.Misses {
		t.Errorf("Judgement of Fury missed %d of 20 with only the main hand table always missing, want 0", metrics.Misses-before.Misses)
	}
	dealt := metrics.TotalDamage - before.TotalDamage
	// Whole points of damage against unrounded threat, over 20 hits.
	near(t, "Judgement of Fury threat a point", (metrics.TotalThreat-before.TotalThreat)/dealt, 1.9*1.8, 0.01)
}

// TestSealOfFuryNeedsShield checks that without a shield the seal's hit gives no absorb.
func TestSealOfFuryNeedsShield(t *testing.T) {
	sim, pal := protSim(t, "", nil, arcaniteReaper)
	spell(t, pal, 20423).Cast(sim, pal.CurrentTarget)
	aura := pal.GetAuraByID(core.ActionID{SpellID: 20423})
	mh := pal.AutoAttacks.MHAuto()
	white := mh.NewResult(pal.CurrentTarget)
	white.Outcome = core.OutcomeHit
	aura.OnSpellHitDealt(aura, sim, mh, white)
	if pal.GetAuraByID(core.ActionID{SpellID: 20423, Tag: 1}).IsActive() {
		t.Errorf("a Seal of Fury absorb with a two-hander, want none")
	}
}

// TestTemplarsBulwark checks Templar's Bulwark (1311015): an absorb of the paladin's whole health for
// 8 sec, 110 mana, off the global cooldown, a 5 min cooldown less 30 sec a rank of Sacred Duty, and
// Forbearance, under which it can't be cast.
func TestTemplarsBulwark(t *testing.T) {
	sim, pal := protSim(t, "-000001", nil)
	tb := spell(t, pal, 1311015)
	if tb.CD.Duration != 5*time.Minute || tb.Cost.GetCurrentCost() != 110 || tb.DefaultCast.GCD != 0 {
		t.Errorf("Templar's Bulwark: cooldown %s, cost %.0f, GCD %s; want 5m, 110 and none", tb.CD.Duration, tb.Cost.GetCurrentCost(), tb.DefaultCast.GCD)
	}
	raw := bossHit(sim, pal, 1000)
	if !tb.Cast(sim, pal.CurrentTarget) {
		t.Fatalf("Templar's Bulwark didn't cast")
	}
	aura := pal.GetAuraByID(core.ActionID{SpellID: 1311015})
	if !aura.IsActive() || aura.Duration != 8*time.Second {
		t.Fatalf("Templar's Bulwark aura %v, want 8 sec", aura)
	}
	if !pal.GetAura("Forbearance").IsActive() {
		t.Errorf("no Forbearance after Templar's Bulwark")
	}
	// The absorb holds the paladin's max health in raw-sized hits.
	health := pal.MaxHealth()
	hits := 0
	taken := 0.0
	for aura.IsActive() && hits < 1000 {
		taken += bossHit(sim, pal, 1000)
		hits++
	}
	// Within the rounding the engine does to a hit after its damage taken modifiers.
	near(t, "damage the Bulwark absorbed", float64(hits)*raw-taken, health, float64(hits))

	tb.CD.Reset()
	if tb.CanCast(sim, pal.CurrentTarget) {
		t.Errorf("Templar's Bulwark can be cast under Forbearance")
	}

	_, sd := protSim(t, "-000021", nil)
	if got := spell(t, sd, 1311015).CD.Duration; got != 4*time.Minute {
		t.Errorf("Templar's Bulwark's cooldown with Sacred Duty 2/2 is %s, want 4m", got)
	}
	if got := sd.GetAura("Forbearance").Duration; got != 50*time.Second {
		t.Errorf("Forbearance with Sacred Duty 2/2 lasts %s, want 50s", got)
	}
	_, none := protSim(t, "", nil)
	if none.GetSpell(core.ActionID{SpellID: 1311015}) != nil {
		t.Errorf("Templar's Bulwark without the talent")
	}
}

// TestDivineShieldAndProtection checks the two immunities: Divine Shield rank 2 (1020) takes every
// hit to 0 for 12 sec and halves the paladin's damage, Divine Protection rank 2 (5573) takes every
// hit to 0 for 8 sec and stops the swings; they share a 5 min cooldown (Sacred Duty 2/2: 4 min) and
// Forbearance.
func TestDivineShieldAndProtection(t *testing.T) {
	sim, pal := protSim(t, "-00002", nil)
	ds := spell(t, pal, 1020)
	dp := spell(t, pal, 5573)
	if ds.CD.Duration != 4*time.Minute || ds.Cost.GetCurrentCost() != 110 || dp.Cost.GetCurrentCost() != 35 {
		t.Errorf("Divine Shield cooldown %s and cost %.0f, Divine Protection cost %.0f; want 4m, 110 and 35", ds.CD.Duration, ds.Cost.GetCurrentCost(), dp.Cost.GetCurrentCost())
	}
	dealt := pal.PseudoStats.DamageDealtMultiplier
	if !ds.Cast(sim, pal.CurrentTarget) {
		t.Fatalf("Divine Shield didn't cast")
	}
	if got := pal.GetAuraByID(core.ActionID{SpellID: 1020}).Duration; got != 12*time.Second {
		t.Errorf("Divine Shield lasts %s, want 12s", got)
	}
	if got := bossHit(sim, pal, 1000); got != 0 {
		t.Errorf("a hit under Divine Shield did %.0f, want 0", got)
	}
	near(t, "damage dealt under Divine Shield", pal.PseudoStats.DamageDealtMultiplier/dealt, 0.5, 1e-9)
	if dp.CD.IsReady(sim) {
		t.Errorf("Divine Protection ready after Divine Shield, want the shared cooldown")
	}
	pal.GetAuraByID(core.ActionID{SpellID: 1020}).Deactivate(sim)
	near(t, "damage dealt after Divine Shield", pal.PseudoStats.DamageDealtMultiplier, dealt, 1e-9)

	sim, pal = protSim(t, "", nil)
	dp = spell(t, pal, 5573)
	swings := func(until time.Duration) int32 {
		mh := pal.AutoAttacks.MHAuto()
		before := mh.SpellMetrics()[pal.CurrentTarget.UnitIndex].Casts
		sim.AddPendingAction(&core.PendingAction{NextActionAt: until, OnAction: func(*core.Simulation) {}})
		for !sim.Step() && sim.CurrentTime < until {
		}
		return mh.SpellMetrics()[pal.CurrentTarget.UnitIndex].Casts - before
	}
	if got := swings(time.Second); got == 0 { // the pull starts the swings
		t.Fatalf("no swings in the first second")
	}
	if !dp.Cast(sim, pal.CurrentTarget) {
		t.Fatalf("Divine Protection didn't cast")
	}
	if got := bossHit(sim, pal, 1000); got != 0 {
		t.Errorf("a hit under Divine Protection did %.0f, want 0", got)
	}
	if got := swings(sim.CurrentTime + 7*time.Second); got != 0 {
		t.Errorf("the paladin swung %d times under Divine Protection, want 0", got)
	}
	if got := swings(sim.CurrentTime + 8*time.Second); got == 0 {
		t.Errorf("the paladin doesn't swing again after Divine Protection")
	}
}

// TestRighteousFuryThreat checks Righteous Fury (25780): 80% more of all threat (a white swing,
// Blizzard's Dec 4 class tuning, live Dec 7; 33% before) and 90% more again on Holy (Holy Strike),
// and Improved Righteous Fury's 4% less damage taken a rank (3% before Dec 7).
func TestRighteousFuryThreat(t *testing.T) {
	_, off := protSim(t, "", &proto.PaladinOptions{PrimarySeal: proto.PaladinSeal_Fury})
	_, on := protSim(t, "", nil)
	near(t, "all threat", on.PseudoStats.ThreatMultiplier/off.PseudoStats.ThreatMultiplier, 1.8, 1e-9)
	near(t, "Holy Strike threat", spell(t, on, 10333).ThreatMultiplier/spell(t, off, 10333).ThreatMultiplier, 1.9, 1e-9)
	near(t, "white swing threat", on.AutoAttacks.MHAuto().ThreatMultiplier/off.AutoAttacks.MHAuto().ThreatMultiplier, 1, 1e-9)
	near(t, "damage taken with Righteous Fury alone", on.PseudoStats.DamageTakenMultiplier/off.PseudoStats.DamageTakenMultiplier, 1, 1e-9)
	_, irf := protSim(t, "-00000000003", nil)
	near(t, "Improved Righteous Fury 3/3", irf.PseudoStats.DamageTakenMultiplier/on.PseudoStats.DamageTakenMultiplier, 0.88, 1e-9)
	_, irfOff := protSim(t, "-00000000003", &proto.PaladinOptions{PrimarySeal: proto.PaladinSeal_Fury})
	near(t, "Improved Righteous Fury without Righteous Fury", irfOff.PseudoStats.DamageTakenMultiplier/off.PseudoStats.DamageTakenMultiplier, 1, 1e-9)
}

// TestProtectionStatTalents checks the talents that move the tank sheet: Anticipation 4 Defense a
// rank, Toughness 2% armor from items a rank, Redoubt's 6% block a rank for 10 sec or 5 blocks,
// Shield Specialization's 15% block value a rank, Precision's 1% hit a rank, Divine Intellect's 2%
// Intellect a rank, Divine Strength's 2% Strength a rank (20262, trait curve 2 to 10%,
// forever-wiki/classes/paladin.md) and Deflection's 1% parry a rank (20060, docs/tank_paladin.md).
func TestProtectionStatTalents(t *testing.T) {
	_, base := protSim(t, "", nil)
	sheet := func(pal *ProtectionPaladin) *proto.TankSheet {
		return core.TankSheet(&pal.Unit, pal.Env.Encounter.TargetUnits[0])
	}
	_, anticipation := protSim(t, "-000000000005", nil)
	near(t, "Anticipation 5/5 Defense", anticipation.GetStat(stats.Defense)-base.GetStat(stats.Defense), 20, 1e-9)
	near(t, "Anticipation 5/5 dodge on the sheet", sheet(anticipation).Dodge-sheet(base).Dodge, 20*0.0004, 1e-9)

	_, toughness := protSim(t, "-000000005", nil)
	near(t, "Toughness 5/5 armor", toughness.GetStat(stats.Armor)-base.GetStat(stats.Armor), 0.1*base.Equipment.Stats()[stats.Armor], 1e-6)

	sim, redoubt := protSim(t, "-05", nil)
	block := redoubt.GetStat(stats.Block)
	aura := redoubt.GetAuraByID(core.ActionID{SpellID: 20128})
	aura.Activate(sim)
	aura.SetStacks(sim, 5)
	near(t, "Redoubt 5/5 block", redoubt.GetStat(stats.Block)-block, 30*core.BlockRatingPerBlockChance, 1e-6)
	if aura.Duration != 10*time.Second {
		t.Errorf("Redoubt lasts %s, want 10s", aura.Duration)
	}
	boss := sim.Encounter.TargetUnits[0]
	blocked := boss.AutoAttacks.MHAuto().NewResult(&redoubt.Unit)
	blocked.Outcome = core.OutcomeBlock
	for range 5 {
		aura.OnSpellHitTaken(aura, sim, boss.AutoAttacks.MHAuto(), blocked)
	}
	if aura.IsActive() {
		t.Errorf("Redoubt still up after 5 blocks")
	}
	// It procs on 10% of the melee hits taken.
	procs := 0
	const swings = 20000
	for range swings {
		aura.Deactivate(sim)
		bossHit(sim, redoubt, 100)
		if aura.IsActive() {
			procs++
		}
	}
	near(t, "Redoubt proc rate", float64(procs)/swings, 0.1, 0.01)
	// And on 10% of the dodged ones (EV-0022).
	procs = 0
	swing := boss.AutoAttacks.MHAuto()
	for range swings {
		aura.Deactivate(sim)
		swing.CalcAndDealOutcome(sim, &redoubt.Unit, func(_ *core.Simulation, result *core.SpellResult, _ *core.AttackTable) {
			result.Outcome = core.OutcomeDodge
		})
		if aura.IsActive() {
			procs++
		}
	}
	near(t, "Redoubt proc rate on dodged swings", float64(procs)/swings, 0.1, 0.01)

	_, shieldSpec := protSim(t, "-05000002", nil)
	_, redoubtOnly := protSim(t, "-05", nil)
	// The shield's block value takes the 30%; the part from Strength doesn't (core Unit.BlockValue).
	near(t, "Shield Specialization 2/2 block value", shieldSpec.BlockValue()-redoubtOnly.BlockValue(), 0.3*redoubtOnly.GetStat(stats.BlockValue), 1e-6)

	_, precision := protSim(t, "-003", nil)
	near(t, "Precision 3/3 melee hit", precision.GetStat(stats.MeleeHit)-base.GetStat(stats.MeleeHit), 3*core.MeleeHitRatingPerHitChance, 1e-9)
	near(t, "Precision 3/3 spell hit", precision.GetStat(stats.SpellHit)-base.GetStat(stats.SpellHit), 3*core.SpellHitRatingPerHitChance, 1e-9)

	_, di := protSim(t, "-5", nil)
	near(t, "Divine Intellect 5/5", di.GetStat(stats.Intellect)/base.GetStat(stats.Intellect), 1.1, 1e-2)

	// Strength is a whole number on the sheet (114 x 1.1 = 125.4 shows 125), so within a point.
	_, ds := protSim(t, "05", nil)
	near(t, "Divine Strength 5/5", ds.GetStat(stats.Strength), 1.1*base.GetStat(stats.Strength), 1)
	_, ds2 := protSim(t, "02", nil)
	near(t, "Divine Strength 2/5", ds2.GetStat(stats.Strength), 1.04*base.GetStat(stats.Strength), 1)

	_, deflection := protSim(t, "--5", nil)
	near(t, "Deflection 5/5 parry", deflection.GetStat(stats.Parry)-base.GetStat(stats.Parry), 5*core.ParryRatingPerParryChance, 1e-9)
	near(t, "Deflection 5/5 parry on the sheet", sheet(deflection).Parry-sheet(base).Parry, 0.05, 1e-9)
}

// TestJudgementCooldownAndCost checks Judgement (20271): 6% of base mana (90.72 of a level 60
// paladin's 1512) on a 10 sec cooldown (client, docs/tank_paladin.md's Abilities), and Improved
// Judgement taking 1 sec a rank off that cooldown (25956 / 25957, the trait's -1 / -2 sec,
// forever-wiki/classes/paladin.md and docs/tank_paladin.md's Talents).
func TestJudgementCooldownAndCost(t *testing.T) {
	_, pal := protSim(t, "", nil)
	jud := spell(t, pal, 20271)
	near(t, "Judgement's cost", jud.Cost.GetCurrentCost(), 0.06*pal.BaseMana, 1e-6)
	near(t, "Judgement's cost at 60", jud.Cost.GetCurrentCost(), 90.72, 1e-6)
	if jud.CD.Duration != 10*time.Second {
		t.Errorf("Judgement's cooldown is %s, want 10s", jud.CD.Duration)
	}
	for _, c := range []struct {
		talents string
		want    time.Duration
	}{{"--001", 9 * time.Second}, {"--002", 8 * time.Second}} {
		_, ij := protSim(t, c.talents, nil)
		if got := spell(t, ij, 20271).CD.Duration; got != c.want {
			t.Errorf("Judgement's cooldown with Improved Judgement %s is %s, want %s", c.talents, got, c.want)
		}
	}
}

// TestImprovedSealsOnSealOfFury checks that Improved Seals (20224: 3% a rank of 5 since the October
// 30 hotfix, talents.go) raises both Seal of Fury's hit (20418) and Judgement of Fury (20414): its
// class mask names both (seal_of_fury.go).
func TestImprovedSealsOnSealOfFury(t *testing.T) {
	_, base := protSim(t, "", nil)
	for _, c := range []struct {
		talents string
		want    float64
	}{{"00002", 1.06}, {"00005", 1.15}} {
		_, pal := protSim(t, c.talents, nil)
		for _, id := range []int32{20418, 20414} {
			got := spell(t, pal, id).DamageMultiplier / spell(t, base, id).DamageMultiplier
			near(t, "Improved Seals "+c.talents+" on "+map[int32]string{20418: "Seal of Fury's hit", 20414: "Judgement of Fury"}[id], got, c.want, 1e-9)
		}
	}
}

// TestConsecrationAndHolyStrikeCosts checks Consecration rank 5 (20924): 565 mana, an 8 sec
// cooldown, 8 ticks a second apart; and Holy Strike rank 8 (10333): 20 mana on a 10 sec cooldown
// (client, docs/tank_paladin.md's Abilities).
func TestConsecrationAndHolyStrikeCosts(t *testing.T) {
	_, pal := protSim(t, "", nil)
	cons := spell(t, pal, 20924)
	if got := cons.Cost.GetCurrentCost(); got != 565 {
		t.Errorf("Consecration rank 5 costs %.0f, want 565", got)
	}
	if cons.CD.Duration != 8*time.Second {
		t.Errorf("Consecration's cooldown is %s, want 8s", cons.CD.Duration)
	}
	if dot := cons.AOEDot(); dot.NumberOfTicks != 8 || dot.TickLength != time.Second {
		t.Errorf("Consecration ticks %d times every %s, want 8 every 1s", dot.NumberOfTicks, dot.TickLength)
	}
	hs := spell(t, pal, 10333)
	if got := hs.Cost.GetCurrentCost(); got != 20 {
		t.Errorf("Holy Strike rank 8 costs %.0f, want 20", got)
	}
	if hs.CD.Duration != 10*time.Second {
		t.Errorf("Holy Strike's cooldown is %s, want 10s", hs.CD.Duration)
	}
}

// TestShieldSpecializationMakesNoThreat checks that Shield Specialization's mana (1310925, the no
// threat attribute) books no threat, where Forever's other mana gains make half a threat a mana.
func TestShieldSpecializationMakesNoThreat(t *testing.T) {
	sim, pal := protSim(t, "-05000002", nil)
	aura := pal.GetAura("Shield Specialization Mana")
	pal.SpendMana(sim, 0.5*pal.MaxMana(), pal.NewManaMetrics(core.ActionID{OtherID: 1}))
	boss := sim.Encounter.TargetUnits[0]
	blocked := boss.AutoAttacks.MHAuto().NewResult(&pal.Unit)
	blocked.Outcome = core.OutcomeBlock
	before := pal.CurrentMana()
	manaGain := pal.GetSpell(core.ActionID{OtherID: proto.OtherAction_OtherActionManaGain})
	threat := manaGain.SpellMetrics()[pal.CurrentTarget.UnitIndex].TotalThreat
	aura.OnSpellHitTaken(aura, sim, boss.AutoAttacks.MHAuto(), blocked)
	near(t, "Shield Specialization mana", pal.CurrentMana()-before, 0.04*pal.MaxMana(), 1e-6)
	if got := manaGain.SpellMetrics()[pal.CurrentTarget.UnitIndex].TotalThreat - threat; got != 0 {
		t.Errorf("Shield Specialization's mana made %.1f threat, want none", got)
	}
	// Another mana gain does make threat: half a threat a mana, which Righteous Fury does not multiply.
	pal.AddMana(sim, 100, pal.NewManaMetrics(core.ActionID{SpellID: 1}))
	near(t, "threat of 100 other mana", manaGain.SpellMetrics()[pal.CurrentTarget.UnitIndex].TotalThreat-threat, 100*0.5, 1e-6)
}

// TestIronCreedAndShieldsworn checks Iron Creed 3/3 (1311034: 30% Holy Strike threat, and with
// Righteous Fury 6% less damage taken for 6 sec after any Holy Strike, a missed one too) and
// Shieldsworn (1328544: Holy Strike 4 sec faster; a landed one deals Holy Shield's damage without
// a charge).
func TestIronCreedAndShieldsworn(t *testing.T) {
	_, base := protSim(t, "", nil)
	sim, pal := protSim(t, "-0000000000000103", nil)
	hs := spell(t, pal, 10333)
	near(t, "Iron Creed 3/3 threat", hs.ThreatMultiplier/spell(t, base, 10333).ThreatMultiplier, 1.3, 1e-9)
	hs.BonusHitRating = -100000 // every Holy Strike misses
	taken := pal.PseudoStats.DamageTakenMultiplier
	hs.ApplyEffects(sim, pal.CurrentTarget, hs)
	ic := pal.GetAura("Iron Creed")
	if ic == nil || !ic.IsActive() || ic.Duration != 6*time.Second {
		t.Fatalf("no 6 sec Iron Creed after a missed Holy Strike")
	}
	near(t, "Iron Creed 3/3 damage taken", pal.PseudoStats.DamageTakenMultiplier/taken, 0.94, 1e-9)

	_, noRF := protSim(t, "-0000000000000103", &proto.PaladinOptions{PrimarySeal: proto.PaladinSeal_Fury})
	if noRF.GetAura("Iron Creed") != nil {
		t.Errorf("Iron Creed's damage cut without Righteous Fury")
	}

	sim, sw := protSim(t, "-00000000000001031", nil)
	strike := spell(t, sw, 10333)
	if strike.CD.Duration != 6*time.Second {
		t.Errorf("Holy Strike with Shieldsworn: %s cooldown, want 6s", strike.CD.Duration)
	}
	spell(t, sw, 1239570).Cast(sim, sw.CurrentTarget)
	proc := sw.GetSpell(core.ActionID{SpellID: 1239570, Tag: 1})
	shield := spell(t, sw, 456544)
	strike.BonusHitRating = 100000
	casts := proc.SpellMetrics()[sw.CurrentTarget.UnitIndex].Casts
	strikes := shield.SpellMetrics()[sw.CurrentTarget.UnitIndex].Casts
	strike.ApplyEffects(sim, sw.CurrentTarget, strike)
	if got := shield.SpellMetrics()[sw.CurrentTarget.UnitIndex].Casts - strikes; got != 1 {
		t.Errorf("Shieldsworn Holy Strike cast its shield strike (456544) %d times, want 1", got)
	}
	if got := proc.SpellMetrics()[sw.CurrentTarget.UnitIndex].Casts - casts; got != 0 {
		t.Errorf("Shieldsworn Holy Strike cast the block damage %d times, want 0 (its own spell 456544)", got)
	}
	if got := sw.GetAuraByID(core.ActionID{SpellID: 1239570}).GetStacks(); got != 4 {
		t.Errorf("Holy Shield has %d charges after a Shieldsworn Holy Strike, want 4", got)
	}
}

// TestHolyShieldOutcomes checks the rolls of Holy Shield's damage under Forever (user ruling
// 2026-12-25, Forever's Warcraft Logs): the block damage rolls spell hit and never crits (0 crits in
// 8,831 + 14,571 landed block hits, 9.4% full resists at level 63), while Shieldsworn's strike
// (456544) rolls spell hit and crit (17.2% crits, 10.7% misses at 63). Classic keeps a block crit
// roll that can't miss.
func TestHolyShieldOutcomes(t *testing.T) {
	const n = 20000
	// rolls casts by (s itself if by is nil) n times and reads s's crit and miss rates.
	rolls := func(sim *core.Simulation, pal *ProtectionPaladin, s, by *core.Spell) (crits, misses float64) {
		if by == nil {
			by = s
		}
		m := &s.SpellMetrics()[pal.CurrentTarget.UnitIndex]
		for range n {
			by.ApplyEffects(sim, pal.CurrentTarget, by)
		}
		return float64(m.Crits) / n, float64(m.Misses) / n
	}

	sim, pal := protSim(t, "-00000000000001031", nil)
	spell(t, pal, 1239570).Cast(sim, pal.CurrentTarget)
	block := pal.GetSpell(core.ActionID{SpellID: 1239570, Tag: 1})
	strike := spell(t, pal, 456544)
	holyStrike := spell(t, pal, 10333)
	holyStrike.BonusHitRating = 1e6
	want := block.SpellChanceToMiss(block.Unit.AttackTables[pal.CurrentTarget.UnitIndex][block.CastType])
	if want <= 0.03 {
		t.Fatalf("the spell miss chance against the level 63 boss is %v, want a few percent", want)
	}
	if crits, misses := rolls(sim, pal, block, nil); crits != 0 || math.Abs(misses-want) > 0.01 {
		t.Errorf("Forever block damage: %.3f crits, %.3f misses, want 0 and %.3f", crits, misses, want)
	}
	// The crit roll comes after the hit roll.
	wantCrits := strike.SpellCritChance(pal.CurrentTarget) * (1 - want)
	if wantCrits <= 0.01 {
		t.Fatalf("Shieldsworn's strike crits %v of the time against the level 63 boss, want a few percent", wantCrits)
	}
	if crits, misses := rolls(sim, pal, strike, holyStrike); math.Abs(crits-wantCrits) > 0.007 || math.Abs(misses-want) > 0.01 {
		t.Errorf("Shieldsworn's strike: %.3f crits, %.3f misses, want %.3f and %.3f", crits, misses, wantCrits, want)
	}

	sim, classic := protSimRuleset(t, proto.Ruleset_RulesetClassic, "-00000000000001", nil)
	if crits, misses := rolls(sim, classic, spell(t, classic, 20957), nil); crits < 0.03 || misses != 0 {
		t.Errorf("Classic block damage: %.3f crits, %.3f misses, want some crits and none", crits, misses)
	}
}

// TestHolyShieldSetsOffNoTouchOfTheGrave checks that Holy Shield's block damage never sets off an
// Undead paladin's Touch of the Grave (user ruling 2026-12-25, Forever's Warcraft Logs: 0 drains
// after 1,120 lone, ready block hits of 25 Undead paladins, whose other hits drain about 20%), while
// a landed Holy Strike does. With the 15 sec cooldown ready, 200 block hits drain never and 200
// Holy Strikes drain once.
func TestHolyShieldSetsOffNoTouchOfTheGrave(t *testing.T) {
	sim, pal := protSimRace(t, proto.Ruleset_RulesetForever, proto.Race_RaceUndead, "-00000000000001", nil)
	spell(t, pal, 1239570).Cast(sim, pal.CurrentTarget)
	block := pal.GetSpell(core.ActionID{SpellID: 1239570, Tag: 1})
	drain := spell(t, pal, 1260189)
	block.BonusHitRating = 1e6
	drains := func() (n int) {
		for _, m := range drain.SpellMetrics() {
			n += int(m.Casts)
		}
		return n
	}
	for range 200 {
		block.Cast(sim, pal.CurrentTarget)
	}
	if hits := block.SpellMetrics()[pal.CurrentTarget.UnitIndex].Hits; hits != 200 {
		t.Fatalf("%d of 200 block hits landed, want all", hits)
	}
	if got := drains(); got != 0 {
		t.Errorf("Holy Shield's block damage set off Touch of the Grave %d times, want 0", got)
	}
	holyStrike := spell(t, pal, 10333)
	holyStrike.BonusHitRating = 1e6
	for range 200 {
		holyStrike.ApplyEffects(sim, pal.CurrentTarget, holyStrike)
	}
	if got := drains(); got != 1 {
		t.Errorf("200 landed Holy Strikes set off Touch of the Grave %d times, want 1 (the 15 sec cooldown)", got)
	}
}

// TestSealHitsAndTouchOfTheGrave checks that Seal of Fury's and Seal of Righteousness's hits never
// set off an Undead paladin's Touch of the Grave while Seal of Command's does (user ruling
// 2027-01-01, Forever's Warcraft Logs: swings with the first two's hit beside them drain no more
// often than plain ones, swings with Seal of Command's 31.8% of the time).
func TestSealHitsAndTouchOfTheGrave(t *testing.T) {
	for _, c := range []struct {
		name    string
		talents string
		procID  int32
		want    int
	}{
		{"Seal of Fury", "", 20418, 0},
		{"Seal of Righteousness", "", 25713, 0},
		{"Seal of Command", "--00000001", 20947, 1},
	} {
		sim, pal := protSimRace(t, proto.Ruleset_RulesetForever, proto.Race_RaceUndead, c.talents, nil)
		var proc *core.Spell
		for _, s := range pal.Spellbook {
			if s.ActionID.SpellID == c.procID && s.ProcMask.Matches(core.ProcMaskMeleeMHSpecial) {
				proc = s
			}
		}
		if proc == nil {
			t.Fatalf("no %s hit %d", c.name, c.procID)
		}
		for range 200 {
			proc.CalcAndDealDamage(sim, pal.CurrentTarget, 100, proc.OutcomeAlwaysHit)
		}
		got := 0
		for _, m := range spell(t, pal, 1260189).SpellMetrics() {
			got += int(m.Casts)
		}
		if got != c.want {
			t.Errorf("200 hits of %s set off Touch of the Grave %d times, want %d", c.name, got, c.want)
		}
	}
}

// TestTouchOfTheGraveHeal checks the drain's damage, 4% of maximum health, and its heal: 1.25 times
// the damage on a level 60 target and 0.9164 of that on a level 63 one (user ruling 2027-01-01,
// Forever's Warcraft Logs).
func TestTouchOfTheGraveHeal(t *testing.T) {
	for _, c := range []struct {
		level int32
		want  float64
	}{{60, 1.25}, {63, 1.25 * 4365 / 4763}} {
		sim, pal := protSimRace(t, proto.Ruleset_RulesetForever, proto.Race_RaceUndead, "", nil)
		target := pal.CurrentTarget
		target.Level = c.level
		drain := spell(t, pal, 1260189)
		drain.BonusHitRating = 1e6
		pal.RemoveHealth(sim, pal.MaxHealth()/2)
		before := pal.CurrentHealth()
		drain.ApplyEffects(sim, target, drain)
		damage := drain.SpellMetrics()[target.UnitIndex].TotalDamage
		if want := pal.MaxHealth() * 0.04; math.Abs(damage-want) > 0.5 { // a whole number
			t.Errorf("level %d: the drain does %.2f, want %.2f", c.level, damage, want)
		}
		if got := (pal.CurrentHealth() - before) / damage; math.Abs(got-c.want) > 1e-6 {
			t.Errorf("level %d: the drain heals %.4f times its damage, want %.4f", c.level, got, c.want)
		}
	}
}

// TestReckoning checks Reckoning 5/5 (20177): a crit taken always stores an extra attack, a block
// 40% of the time and at most once every 1.5 sec.
func TestReckoning(t *testing.T) {
	sim, pal := protSim(t, "-000000000000005", nil)
	trigger := pal.GetAura("Reckoning Trigger")
	boss := sim.Encounter.TargetUnits[0]
	swing := boss.AutoAttacks.MHAuto()
	stored := pal.GetAuraByID(core.ActionID{SpellID: 21919})
	result := swing.NewResult(&pal.Unit)
	result.Outcome = core.OutcomeBlock
	n, charges := 0, 0
	for range 4000 {
		stored.SetStacks(sim, 0)
		sim.CurrentTime += 2 * time.Second // past the block cooldown
		trigger.OnSpellHitTaken(trigger, sim, swing, result)
		if stored.GetStacks() > 0 {
			charges++
		}
		n++
	}
	near(t, "Reckoning 5/5 block chance", float64(charges)/float64(n), 0.4, 0.03)

	// A spell's crit counts too (20177's proc flags 0x202A8 take harmful magic spells; "the
	// victim of a non-periodic critical strike"), a melee crit as before, and a magic spell
	// can't give a block's charge.
	magic := *swing
	magic.ProcMask = core.ProcMaskSpellDamage
	for _, c := range []struct {
		name    string
		spell   *core.Spell
		outcome core.HitOutcome
		want    bool
	}{
		{"melee crit", swing, core.OutcomeCrit, true},
		{"spell crit", &magic, core.OutcomeCrit, true},
		{"spell hit", &magic, core.OutcomeHit, false},
		{"spell block", &magic, core.OutcomeBlock, false},
	} {
		stored.SetStacks(sim, 0)
		sim.CurrentTime += 2 * time.Second
		r := c.spell.NewResult(&pal.Unit)
		r.Outcome = c.outcome
		trigger.OnSpellHitTaken(trigger, sim, c.spell, r)
		if got := stored.GetStacks() > 0; got != c.want {
			t.Errorf("Reckoning 5/5 on a %s: charge %v, want %v", c.name, got, c.want)
		}
	}

	// A periodic crit taken gives no charge ("non-periodic critical strike"), and a direct one
	// does, both dealt through the core: it routes a tick to OnPeriodicDamageTaken, which
	// Reckoning doesn't hook (spell_result.go, tank_mechanics-20261104-11).
	for _, c := range []struct {
		name     string
		periodic bool
		want     bool
	}{{"periodic crit", true, false}, {"direct spell crit", false, true}} {
		stored.SetStacks(sim, 0)
		sim.CurrentTime += 2 * time.Second
		r := magic.NewResult(&pal.Unit)
		r.Outcome = core.OutcomeCrit
		r.Damage = 1
		if c.periodic {
			magic.DealPeriodicDamage(sim, r)
		} else {
			magic.DealDamage(sim, r)
		}
		if got := stored.GetStacks() > 0; got != c.want {
			t.Errorf("Reckoning 5/5 on a %s dealt by the core: charge %v, want %v", c.name, got, c.want)
		}
	}
}

// TestBlessingOfSanctuaryGone checks that Forever has no Blessing of Sanctuary (no client row).
func TestBlessingOfSanctuaryGone(t *testing.T) {
	_, pal := protSim(t, "", &proto.PaladinOptions{PrimarySeal: proto.PaladinSeal_Fury, RighteousFury: true, PersonalBlessing: proto.Blessings_BlessingOfSanctuary})
	if pal.GetAura("Blessing of Sanctuary Trigger") != nil {
		t.Errorf("Blessing of Sanctuary under Forever")
	}
}

// TestForeverProtTankScore runs the tank bench's Max survival request (Seal of Fury, the paladin_tank
// rotation) as a scored tank: the replay agrees with the run, and the rotation keeps Holy Shield up and casts Seal of
// Fury's hits and Judgement of Fury. Templar's Bulwark is the survival replay's button since 2026-12-21
// (TankScoring.templars_bulwark_below, core/tank_score_reactive.go), so the request has no line for it and the live
// run never casts it.
func TestForeverProtTankScore(t *testing.T) {
	data, err := os.ReadFile("../../../tools/tankbench/req/paladin_protection_max_survival.json")
	if err != nil {
		t.Fatal(err)
	}
	rsr := &proto.RaidSimRequest{}
	if err := protojson.Unmarshal(data, rsr); err != nil {
		t.Fatal(err)
	}
	const iterations, seconds, hps = 300, 120, 500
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
	over := 0
	for _, h := range m.TankScore.GetSurviveHps() {
		if h > hps {
			over++
		}
	}
	near(t, "the run's deaths against the replay's", m.ChanceOfDeath, float64(over)/iterations, 1e-9)

	casts := map[int32]float64{}
	for _, a := range m.Actions {
		// Holy Shield rank 4's block damage carries its spell ID with tag 1, so only tag 0 is a cast.
		if id := a.Id.GetSpellId(); id != 0 && a.Id.GetTag() == 0 {
			for _, tgt := range a.Targets {
				casts[id] += float64(tgt.Casts) / iterations
			}
		}
	}
	// Holy Shield every 10 sec, Holy Strike every 6, Judgement every 8 and Swift Judgement's every 60
	// (both judge Seal of Fury), and no Bulwark.
	for _, c := range []struct {
		name     string
		id       int32
		min, max float64
	}{
		{"Holy Shield rank 4", 1239570, 10, 13},
		{"Holy Strike", 10333, 16, 21},
		{"Judgement of Fury", 20414, 15, 19},
		{"Templar's Bulwark", 1311015, 0, 0},
		{"Seal of Fury's hits", 20418, 40, 200},
	} {
		if got := casts[c.id]; got < c.min || got > c.max {
			t.Errorf("%s: %.1f casts a fight, want %.0f to %.0f", c.name, got, c.min, c.max)
		}
	}
}
