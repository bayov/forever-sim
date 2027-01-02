package dpsrogue

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
)

func newForeverRogueSim(t *testing.T, talents string, mainHandID, offHandID int32, numTargets int) (*core.Simulation, *DpsRogue) {
	return newForeverRogueSimItems(t, talents, map[proto.ItemSlot]int32{
		proto.ItemSlot_ItemSlotMainHand: mainHandID,
		proto.ItemSlot_ItemSlotOffHand:  offHandID,
	}, numTargets)
}

func newForeverRogueSimItems(t *testing.T, talents string, itemIDs map[proto.ItemSlot]int32, numTargets int) (*core.Simulation, *DpsRogue) {
	return newForeverRogueSimRace(t, proto.Race_RaceHuman, talents, itemIDs, numTargets)
}

func newForeverRogueSimRace(t *testing.T, race proto.Race, talents string, itemIDs map[proto.ItemSlot]int32, numTargets int) (*core.Simulation, *DpsRogue) {
	return newForeverRogueSimBuffs(t, race, talents, itemIDs, numTargets, &proto.RaidBuffs{})
}

func newForeverRogueSimBuffs(t *testing.T, race proto.Race, talents string, itemIDs map[proto.ItemSlot]int32, numTargets int, raidBuffs *proto.RaidBuffs) (*core.Simulation, *DpsRogue) {
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotOffHand+1)
	for i := range items {
		items[i] = &proto.ItemSpec{Id: itemIDs[proto.ItemSlot(i)]}
	}
	player := &proto.Player{
		Race:          race,
		Class:         proto.Class_ClassRogue,
		Level:         60,
		TalentsString: talents,
		Equipment:     &proto.EquipmentSpec{Items: items},
		Rotation:      &proto.APLRotation{},
		Spec:          DefaultRogue,
	}
	targets := make([]*proto.Target, numTargets)
	for i := range targets {
		targets[i] = &proto.Target{Level: 63, MobType: proto.MobType_MobTypeHumanoid}
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, raidBuffs, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: 600, Targets: targets},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	return sim, sim.Raid.Parties[0].Players[0].(*DpsRogue)
}

// Under Forever Blade Flurry copies the first hit's damage to the second target on that target's armor,
// less the level share (0.9164 on a boss, core.LevelPayoutShare), and the damage multipliers that went
// into the hit don't apply a second time (user ruling 2027-01-02, Forever's Warcraft Logs). With no
// armor the second target takes the copy whole.
func TestForeverBladeFlurryCopiesDamage(t *testing.T) {
	sim, rogue := newForeverRogueSim(t, CombatSwordsTalents, 18832, 18805, 2) // Brutality Blade, Core Hound Tooth
	if rogue.BladeFlurryAura == nil {
		t.Fatal("the talents give no Blade Flurry")
	}
	first, second := sim.Encounter.TargetUnits[0], sim.Encounter.TargetUnits[1]
	rogue.PseudoStats.DamageDealtMultiplier *= 1.5
	rogue.BladeFlurryAura.Activate(sim)
	// The first hit meets the boss's armor; the second target has none.
	first.AddStatDynamic(sim, stats.Armor, 3731-first.GetStat(stats.Armor))
	armored := rogue.AttackTables[first.UnitIndex][proto.CastType_CastTypeMainHand].GetArmorDamageModifier()
	second.AddStatDynamic(sim, stats.Armor, -second.GetStat(stats.Armor))
	hits := 0
	for i := 0; i < 50; i++ {
		rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
		rogue.SetGCDTimer(sim, sim.CurrentTime)
		rogue.SinisterStrike.Cast(sim, first)
	}

	var meleeDamage float64
	for _, spell := range rogue.Spellbook {
		if spell.ProcMask.Matches(core.ProcMaskMelee) {
			meleeDamage += spell.SpellMetrics()[first.UnitIndex].TotalDamage
			hits += int(spell.SpellMetrics()[first.UnitIndex].Hits + spell.SpellMetrics()[first.UnitIndex].Crits)
		}
	}
	want := meleeDamage / armored * 4365 / 4763
	copied := rogue.GetSpell(core.ActionID{SpellID: 22482}).SpellMetrics()[second.UnitIndex].TotalDamage
	// Forever rounds damage to whole numbers, so each copy comes within 1 of its share.
	if meleeDamage == 0 || armored > 0.95 || math.Abs(copied-want) > float64(hits) {
		t.Errorf("Blade Flurry copied %.1f damage of %.1f past x%.3f armor, want %.1f", copied, meleeDamage, armored, want)
	}
}

// Every Forever finisher carries ATTR_EX_1_DISCOUNT_POWER_ON_MISS, so a missed Eviscerate gives
// back 80% of its Energy and keeps its combo points. No talents, so nothing else gives Energy or
// combo points back.
func TestForeverFinisherMissRefund(t *testing.T) {
	sim, rogue := newForeverRogueSim(t, "", 18832, 18805, 1)
	target := rogue.CurrentTarget
	misses, hits := 0, 0
	for i := 0; i < 400 && misses < 5; i++ {
		rogue.SpendComboPoints(sim, rogue.Eviscerate)
		rogue.AddComboPoints(sim, 3, target, rogue.Eviscerate.ComboPointMetrics())
		rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
		rogue.SetGCDTimer(sim, sim.CurrentTime)
		energy := rogue.CurrentEnergy()
		if !rogue.Eviscerate.Cast(sim, target) {
			t.Fatalf("Eviscerate didn't cast at %s", sim.CurrentTime)
		}
		cost, spent := rogue.Eviscerate.CurCast.Cost, energy-rogue.CurrentEnergy()
		if rogue.ComboPoints() == 0 {
			hits++
			if math.Abs(spent-cost) > 1e-6 {
				t.Errorf("a landed Eviscerate cost %.2f Energy, want %.0f", spent, cost)
			}
			continue
		}
		misses++
		if rogue.ComboPoints() != 3 {
			t.Errorf("a missed Eviscerate left %d combo points, want 3", rogue.ComboPoints())
		}
		if math.Abs(spent-0.2*cost) > 1e-6 {
			t.Errorf("a missed Eviscerate cost %.2f Energy, want %.2f (20%% of %.0f)", spent, 0.2*cost, cost)
		}
	}
	if misses == 0 || hits == 0 {
		t.Fatalf("%d Eviscerates landed and %d missed", hits, misses)
	}
}

// Forever's Instant Poison adds 1.2% of attack power a hit (1% in the November 2 development notes, doubled from
// wowsims/forever's 0.5%, "Confirmed by Zirene"). The Dec 7 tuning (Blizzard 2026-12-04 class tuning
// (t/2438971): Instant Poison damage +20%) raised the share from 1% to 1.2% with the base (Warcraft
// Logs, 2026-12-21). The same seed gives the same rolls, so 2000 more attack power adds 24 to every
// hit before the multipliers, and half as much again on a crit.
func TestForeverInstantPoisonAttackPower(t *testing.T) {
	const casts = 500
	damage := func(bonusAP float64) (float64, *core.Spell) {
		sim, rogue := newForeverRogueSim(t, "", 18832, 18805, 1)
		rogue.AddStatDynamic(sim, stats.AttackPower, bonusAP)
		for i := 0; i < casts; i++ {
			rogue.InstantPoison.Cast(sim, rogue.CurrentTarget)
		}
		return rogue.InstantPoison.SpellMetrics()[rogue.CurrentTarget.UnitIndex].TotalDamage, rogue.InstantPoison
	}
	base, _ := damage(0)
	more, poison := damage(2000)
	metrics := poison.SpellMetrics()[poison.Unit.CurrentTarget.UnitIndex]
	want := 0.012 * 2000 * poison.DamageMultiplier * (float64(metrics.Hits) + 1.5*float64(metrics.Crits))
	if got := more - base; math.Abs(got-want) > 0.01*want {
		t.Errorf("2000 attack power added %.1f Instant Poison damage over %d casts, want %.1f", got, casts, want)
	}
}

// Each Forever Deadly Poison tick adds 0.9% of attack power a stack, read when the tick lands
// (wowsims/forever's EV-0086 count: 955 Deadly Poison IV ticks of a level 60 rogue's log, build
// 71091, read 18 + 0.009 x attack power a stack and tick, not the 0.009 spread over the 4 ticks).
// Since the Dec 7 tuning (Blizzard 2026-12-04 class tuning (t/2438971): Deadly Poison damage +35%)
// rank 4's tick is 24 (server hotfix push 114623, 11354: 18 -> 24), and the share rose with it to
// 1.215% (Warcraft Logs, 2026-12-21).
func TestForeverDeadlyPoisonAttackPower(t *testing.T) {
	sim, rogue := newForeverRogueSim(t, "", 18832, 18805, 1)
	target := rogue.CurrentTarget
	rogue.AddStatDynamic(sim, stats.SpellHit, 100*core.SpellHitRatingPerHitChance)
	tickSpell := rogue.GetSpell(core.ActionID{SpellID: rogue.DeadlyPoison.SpellID, Tag: 100})
	dot := tickSpell.Dot(target)
	for i := 0; i < 50 && dot.GetStacks() < 3; i++ {
		rogue.DeadlyPoison.Cast(sim, target)
	}
	if dot.GetStacks() != 3 {
		t.Fatalf("Deadly Poison has %d stacks, want 3", dot.GetStacks())
	}
	for _, extra := range []float64{0, 1000} {
		rogue.AddStatDynamic(sim, stats.AttackPower, extra)
		dot.TickOnce(sim)
		ap := tickSpell.MeleeAttackPower(target)
		if got, want := dot.SnapshotBaseDamage, (24+0.01215*ap)*3; math.Abs(got-want) > 0.001 {
			t.Errorf("a 3 stack tick at %.0f attack power takes %.3f before modifiers, want %.3f", ap, got, want)
		}
	}
}

// Forever's Eviscerate adds 3.33% of attack power per combo point (Era's 3% with the Dec 7 +11%,
// from Forever's Warcraft Logs, user ruling 2026-12-22). The Dec 7 tuning (Blizzard 2026-12-04 class tuning (t/2438971): Eviscerate damage
// +11%) raised the client's base and per point values only (server hotfix push 114623), so the share
// stays. The same seed gives the same rolls, so 2000 more attack power adds 333 to every 5 point hit
// before the multipliers, and twice that on a crit. The target has no armor.
func TestForeverEviscerateAttackPower(t *testing.T) {
	const casts = 300
	damage := func(bonusAP float64) (float64, *core.Spell) {
		sim, rogue := newForeverRogueSim(t, "", 18832, 18805, 1)
		rogue.AddStatDynamic(sim, stats.AttackPower, bonusAP)
		target := rogue.CurrentTarget
		for i := 0; i < casts; i++ {
			rogue.SpendComboPoints(sim, rogue.Eviscerate)
			rogue.AddComboPoints(sim, 5, target, rogue.Eviscerate.ComboPointMetrics())
			rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
			rogue.SetGCDTimer(sim, sim.CurrentTime)
			if !rogue.Eviscerate.Cast(sim, target) {
				t.Fatalf("Eviscerate didn't cast at %s", sim.CurrentTime)
			}
		}
		return rogue.Eviscerate.SpellMetrics()[target.UnitIndex].TotalDamage, rogue.Eviscerate
	}
	base, _ := damage(0)
	more, eviscerate := damage(2000)
	metrics := eviscerate.SpellMetrics()[eviscerate.Unit.CurrentTarget.UnitIndex]
	if metrics.Hits+metrics.Crits < casts/2 {
		t.Fatalf("only %d of %d Eviscerates landed", metrics.Hits+metrics.Crits, casts)
	}
	want := 0.0333 * 5 * 2000 * eviscerate.DamageMultiplier * (float64(metrics.Hits) + 2*float64(metrics.Crits))
	if got := more - base; math.Abs(got-want) > 0.01*want {
		t.Errorf("2000 attack power added %.1f Eviscerate damage over %d casts, want %.1f", got, casts, want)
	}
}

// The Subtlety preset's talents (tools/dps_report/req/rogue__subtlety.json), with Hemorrhage and
// Serrated Blades.
const subtletyPresetTalents = "00530320201-31-005203131321021151"

// Under Forever Rupture's ticks read attack power, the damage modifiers and Hemorrhage when they
// land, and keep only the combo points from the cast (wowsims/forever 36cfc58328, "Periodic damage
// does not snapshot in Forever"). Since the Dec 7 tuning (Blizzard 2026-12-04 class tuning
// (t/2438971), server hotfix push 114623) rank 6's tick is 41 + 5.58 a point (was 35 + 4.73; Rupture
// damage +18%) and Hemorrhage x1.40 (was 1.15); the attack power part stays.
func TestForeverRuptureTicksOnLiveStats(t *testing.T) {
	sim, rogue := newForeverRogueSim(t, subtletyPresetTalents, 18805, 18805, 1) // Core Hound Tooth
	if rogue.HemorrhageAuras == nil {
		t.Fatal("the talents give no Hemorrhage")
	}
	target := rogue.CurrentTarget
	rogue.Rupture.BonusCritRating -= 1000 * core.CritRatingPerCritChance
	rogue.AddComboPoints(sim, 5, target, rogue.Rupture.ComboPointMetrics())
	rogue.AddStatDynamic(sim, stats.MeleeHit, 20*core.MeleeHitRatingPerHitChance)
	for !rogue.Rupture.Dot(target).IsActive() {
		rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
		rogue.SetGCDTimer(sim, sim.CurrentTime)
		rogue.Rupture.Cast(sim, target)
	}
	dot := rogue.Rupture.Dot(target)
	if dot.NumberOfTicks != 8 {
		t.Fatalf("a 5 point Rupture has %d ticks, want 8", dot.NumberOfTicks)
	}
	metrics := &rogue.Rupture.SpellMetrics()[target.UnitIndex]
	tick := func() float64 {
		before := metrics.TotalDamage
		dot.TickOnce(sim)
		return metrics.TotalDamage - before
	}

	for i, extra := range []float64{0, 1000, 0} {
		rogue.AddStatDynamic(sim, stats.AttackPower, extra)
		rogue.PseudoStats.DamageDealtMultiplier *= 1.1
		hemorrhage := 1.0
		if i == 2 {
			rogue.HemorrhageAuras.Get(target).Activate(sim)
			hemorrhage = 1.40
		}
		ap := rogue.Rupture.MeleeAttackPower(target)
		multiplier := rogue.Rupture.AttackerDamageMultiplier(rogue.AttackTables[target.UnitIndex][proto.CastType_CastTypeMainHand], true)
		want := (41 + 5.58*5 + 0.0354*ap) * hemorrhage * multiplier
		if got := tick(); math.Abs(got-want) >= 1 {
			t.Errorf("Rupture at %.0f attack power ticks for %.3f, want %.3f", ap, got, want)
		}
	}
}

// Under Forever Garrote's ticks read attack power and the damage modifiers when they land
// (wowsims/forever 36cfc58328). Since the Dec 7 tuning (Blizzard 2026-12-04 class tuning (t/2438971):
// Garrote damage +18%) rank 6's tick is 109 (server hotfix push 114623, 11290: 92 -> 109), and the
// attack power share rose with it to 3.54% (Warcraft Logs, 2026-12-21).
func TestForeverGarroteTicksOnLiveStats(t *testing.T) {
	sim, rogue := newForeverRogueSim(t, "", 18805, 18805, 1)
	target := rogue.CurrentTarget
	dot := rogue.Garrote.Dot(target)
	dot.Apply(sim)
	metrics := &rogue.Garrote.SpellMetrics()[target.UnitIndex]
	for _, extra := range []float64{0, 1000} {
		rogue.AddStatDynamic(sim, stats.AttackPower, extra)
		rogue.PseudoStats.DamageDealtMultiplier *= 1.1
		ap := rogue.Garrote.MeleeAttackPower(target)
		multiplier := rogue.Garrote.AttackerDamageMultiplier(rogue.AttackTables[target.UnitIndex][proto.CastType_CastTypeMainHand], true)
		want := (109 + 0.0354*ap) * multiplier
		before := metrics.TotalDamage
		dot.TickOnce(sim)
		if got := metrics.TotalDamage - before; math.Abs(got-want) >= 1 {
			t.Errorf("Garrote at %.0f attack power ticks for %.3f, want %.3f", ap, got, want)
		}
	}
}

// Under Forever Ambush needs the rogue behind the target, from Stealth and through Ghostly Strike's
// opening alike (wowsims/forever ambush.go).
func TestForeverAmbushFromBehind(t *testing.T) {
	sim, rogue := newForeverRogueSim(t, subtletyPresetTalents, 18805, 18805, 1)
	if rogue.GhostlyStrikeOpenerAura == nil {
		t.Fatal("the talents give no Ghostly Strike")
	}
	target := rogue.CurrentTarget
	rogue.GhostlyStrikeOpenerAura.Activate(sim)
	rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
	for _, inFront := range []bool{false, true} {
		rogue.PseudoStats.InFrontOfTarget = inFront
		if got := rogue.Ambush.CanCast(sim, target); got == inFront {
			t.Errorf("Ambush through Ghostly Strike with the rogue in front %v: castable %v", inFront, got)
		}
	}
	rogue.GhostlyStrikeOpenerAura.Deactivate(sim)
	rogue.StealthAura.Activate(sim)
	rogue.PseudoStats.InFrontOfTarget = true
	if rogue.Ambush.CanCast(sim, target) {
		t.Error("Ambush from Stealth in front of the target is castable")
	}
	rogue.PseudoStats.InFrontOfTarget = false
	if !rogue.Ambush.CanCast(sim, target) {
		t.Error("Ambush from Stealth behind the target isn't castable")
	}
}

// A Night Elf's Shadowmeld (20580) is not stealth for Ambush and Garrote: client 71309 gives them
// the Stealth form as a requirement (Cheap Shot too, which the sim doesn't have), and Shadowmeld
// applies only auras 16 and 103. With Stealth up both go, and Ambush ends it.
func TestForeverShadowmeldIsNotStealth(t *testing.T) {
	sim, rogue := newForeverRogueSimRace(t, proto.Race_RaceNightElf, "", map[proto.ItemSlot]int32{
		proto.ItemSlot_ItemSlotMainHand: 18805, // Core Hound Tooth
	}, 1)
	target := rogue.CurrentTarget
	rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
	rogue.SetGCDTimer(sim, sim.CurrentTime)
	if rogue.Ambush.CanCast(sim, target) || rogue.Garrote.CanCast(sim, target) {
		t.Fatal("Ambush or Garrote is castable out of stealth")
	}
	if !rogue.Shadowmeld.Cast(sim, target) || !rogue.IsShadowmelded() {
		t.Fatal("Shadowmeld didn't cast")
	}
	if rogue.IsStealthed() || rogue.Ambush.CanCast(sim, target) || rogue.Garrote.CanCast(sim, target) {
		t.Fatal("Ambush or Garrote is castable from Shadowmeld alone")
	}
	rogue.StealthAura.Activate(sim)
	if !rogue.IsStealthed() || !rogue.Ambush.CanCast(sim, target) || !rogue.Garrote.CanCast(sim, target) {
		t.Fatal("Ambush or Garrote isn't castable from Stealth")
	}
	if !rogue.Ambush.Cast(sim, target) || rogue.IsStealthed() {
		t.Error("Ambush didn't cast or left Stealth up")
	}
}

// The client's Grimstitch Armor pieces carry set ID 2099 and no set name, so they count toward
// the set registered with that ID: two pieces give 1% hit, on top of the pieces' own hit.
func TestForeverGrimstitchArmorBySetID(t *testing.T) {
	_, rogue := newForeverRogueSimItems(t, "", map[proto.ItemSlot]int32{
		proto.ItemSlot_ItemSlotHead:     280877, // Grimstitch Mask
		proto.ItemSlot_ItemSlotShoulder: 280876, // Grimstitch Spaulders
		proto.ItemSlot_ItemSlotChest:    280879, // Grimstitch Chestpiece
		proto.ItemSlot_ItemSlotHands:    280875, // Grimstitch Gloves
		proto.ItemSlot_ItemSlotLegs:     280872, // Grimstitch Pants
		proto.ItemSlot_ItemSlotFeet:     280878, // Grimstitch Boots
	}, 1)
	var pieces []int32
	for _, bonus := range rogue.GetActiveSetBonuses() {
		if bonus.Name == "Grimstitch Armor" {
			pieces = append(pieces, bonus.NumPieces)
		}
	}
	if len(pieces) != 4 {
		t.Errorf("six Grimstitch pieces give the bonuses at %v pieces, want 2, 3, 4 and 5", pieces)
	}
	// The pieces' own hit (revealed 2026-12-10) comes on top of the 2-piece's 1%.
	want := float64(core.MeleeHitRatingPerHitChance)
	for _, id := range []int32{280877, 280876, 280879, 280875, 280872, 280878} {
		want += core.ItemsByID[id].HitRating / core.HitRatingPerPercent * core.MeleeHitRatingPerHitChance
	}
	if got := rogue.GetStat(stats.MeleeHit); math.Abs(got-want) > 1e-9 {
		t.Errorf("six Grimstitch pieces give %.2f melee hit rating, want %.2f", got, want)
	}
}

// A sharpening stone goes on an edged weapon only, so on a mace it does nothing and the stats
// carry a warning; a weightstone fits the mace (the spells' SpellEquippedItems).
func TestSharpeningStoneNeedsAnEdgedWeapon(t *testing.T) {
	build := func(offHandImbue proto.WeaponImbue) (*core.Simulation, *proto.PlayerStats) {
		items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotOffHand+1)
		for i := range items {
			items[i] = &proto.ItemSpec{}
		}
		items[proto.ItemSlot_ItemSlotMainHand].Id = 994013 // Combat Swords' synthetic axe
		items[proto.ItemSlot_ItemSlotOffHand].Id = 994014  // and mace
		player := &proto.Player{
			Race:      proto.Race_RaceHuman,
			Class:     proto.Class_ClassRogue,
			Level:     60,
			Equipment: &proto.EquipmentSpec{Items: items},
			Consumes:  &proto.Consumes{MainHandImbue: proto.WeaponImbue_DenseSharpeningStone, OffHandImbue: offHandImbue},
			Rotation:  &proto.APLRotation{},
			Spec:      DefaultRogue,
		}
		raid := core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
		encounter := &proto.Encounter{Duration: 60, Targets: []*proto.Target{{Level: 63}}}
		stats := core.ComputeStats(&proto.ComputeStatsRequest{Raid: raid, Encounter: encounter, Ruleset: proto.Ruleset_RulesetForever})
		sim := core.NewSim(&proto.RaidSimRequest{Raid: raid, Encounter: encounter,
			SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1}}, simsignals.CreateSignals())
		return sim, stats.RaidStats.Parties[0].Players[0]
	}

	sim, stats := build(proto.WeaponImbue_DenseSharpeningStone)
	aa := &sim.Raid.Parties[0].Players[0].GetCharacter().AutoAttacks
	if aa.MH().BaseDamageMin != 111.6+8 || aa.OH().BaseDamageMin != 90 {
		t.Errorf("weapon minimums %.1f and %.1f, want the stone on the axe only (119.6 and 90)", aa.MH().BaseDamageMin, aa.OH().BaseDamageMin)
	}
	if len(stats.Warnings) != 1 {
		t.Errorf("warnings %q, want one for the stone on the mace", stats.Warnings)
	}

	sim, stats = build(proto.WeaponImbue_DenseWeightstone)
	aa = &sim.Raid.Parties[0].Players[0].GetCharacter().AutoAttacks
	if aa.OH().BaseDamageMin != 90+8 || len(stats.Warnings) != 0 {
		t.Errorf("a weightstone on the mace: minimum %.1f and warnings %q, want 98 and none", aa.OH().BaseDamageMin, stats.Warnings)
	}
}
