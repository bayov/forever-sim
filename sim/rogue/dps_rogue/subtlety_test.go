package dpsrogue

import (
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
)

// newSubtletyRogueSim starts a Forever sim of a level 60 rogue with 21 Subtlety points
// (Premeditation and Preparation) and an empty rotation.
func newSubtletyRogueSim() (*core.Simulation, *DpsRogue) {
	return newRogueSim("--005203031321001")
}

// newRogueSim starts a Forever sim of a level 60 rogue with the talents and an empty
// rotation, against a level 63 Humanoid.
func newRogueSim(talents string) (*core.Simulation, *DpsRogue) {
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotOffHand+1)
	for i := range items {
		items[i] = &proto.ItemSpec{}
	}
	items[proto.ItemSlot_ItemSlotMainHand] = &proto.ItemSpec{Id: 18832} // Brutality Blade
	player := &proto.Player{
		Race:          proto.Race_RaceHuman,
		Class:         proto.Class_ClassRogue,
		Level:         60,
		TalentsString: talents,
		Equipment:     &proto.EquipmentSpec{Items: items},
		Rotation:      &proto.APLRotation{},
		Spec:          DefaultRogue,
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{{Level: 63, MobType: proto.MobType_MobTypeHumanoid}}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	return sim, sim.Raid.Parties[0].Players[0].(*DpsRogue)
}

// TestPremeditationOutOfStealth checks that Forever's Premeditation needs no Stealth, and
// that Preparation brings it back.
func TestPremeditationOutOfStealth(t *testing.T) {
	sim, rogue := newSubtletyRogueSim()
	target := rogue.CurrentTarget

	if rogue.IsStealthed() {
		t.Fatalf("the rogue starts in Stealth")
	}
	if !rogue.Premeditation.Cast(sim, target) {
		t.Fatalf("Premeditation did not go out of Stealth")
	}
	if got := rogue.ComboPoints(); got != 2 {
		t.Errorf("Premeditation gave %d combo points, want 2", got)
	}
	if rogue.Premeditation.CD.IsReady(sim) {
		t.Fatalf("Premeditation has no cooldown")
	}
	if !rogue.Preparation.Cast(sim, target) {
		t.Fatalf("Preparation did not go out")
	}
	if !rogue.Premeditation.CD.IsReady(sim) {
		t.Errorf("Preparation did not reset Premeditation")
	}
}

// TestPoisonBesideSharpeningStone checks that a poison set in RogueOptions and a sharpening stone in
// the consumable imbue slot both go on the same weapon (Forever's poisons are class imbues), and that
// settings with the poisons in Consumes still get them.
func TestPoisonBesideSharpeningStone(t *testing.T) {
	newSim := func(options *proto.RogueOptions, consumes *proto.Consumes) *DpsRogue {
		items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotOffHand+1)
		for i := range items {
			items[i] = &proto.ItemSpec{}
		}
		items[proto.ItemSlot_ItemSlotMainHand] = &proto.ItemSpec{Id: 18832} // Brutality Blade, 90 - 168
		items[proto.ItemSlot_ItemSlotOffHand] = &proto.ItemSpec{Id: 18805}  // Core Hound Tooth, 57 - 107
		player := &proto.Player{
			Race:      proto.Race_RaceHuman,
			Class:     proto.Class_ClassRogue,
			Level:     60,
			Equipment: &proto.EquipmentSpec{Items: items},
			Consumes:  consumes,
			Rotation:  &proto.APLRotation{},
			Spec:      &proto.Player_Rogue{Rogue: &proto.Rogue{Options: options}},
		}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{{Level: 63}}},
			SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()
		return sim.Raid.Parties[0].Players[0].(*DpsRogue)
	}

	rogue := newSim(
		&proto.RogueOptions{MainHandPoison: proto.WeaponImbue_DeadlyPoison, OffHandPoison: proto.WeaponImbue_InstantPoison},
		&proto.Consumes{MainHandImbue: proto.WeaponImbue_DenseSharpeningStone, OffHandImbue: proto.WeaponImbue_DenseSharpeningStone},
	)
	if mh, oh := rogue.Poisons(); mh != proto.WeaponImbue_DeadlyPoison || oh != proto.WeaponImbue_InstantPoison {
		t.Errorf("poisons are %v and %v, want Deadly and Instant", mh, oh)
	}
	if got := rogue.AutoAttacks.MH().BaseDamageMin; got != 98 {
		t.Errorf("main hand minimum damage is %v, want 98 (90 and the stone's 8)", got)
	}
	if got := rogue.AutoAttacks.OH().BaseDamageMin; got != 65 {
		t.Errorf("off hand minimum damage is %v, want 65 (57 and the stone's 8)", got)
	}

	old := newSim(&proto.RogueOptions{}, &proto.Consumes{MainHandImbue: proto.WeaponImbue_DeadlyPoison, OffHandImbue: proto.WeaponImbue_InstantPoison})
	if mh, oh := old.Poisons(); mh != proto.WeaponImbue_DeadlyPoison || oh != proto.WeaponImbue_InstantPoison {
		t.Errorf("poisons from Consumes are %v and %v, want Deadly and Instant", mh, oh)
	}
}

// TestDirtyDeedsGarrote checks that Dirty Deeds 2/2 in the Subtlety preset's talents (client 1.60.1.71346:
// spell 14082's power cost modifier on Garrote and Cheap Shot, -10 and -20 by rank, curve 83003) takes
// Garrote from 50 to 30 Energy and lets it go out in front of the target, after Ghostly Strike's opening.
func TestDirtyDeedsGarrote(t *testing.T) {
	sim, rogue := newRogueSim("005320011-320003-025210231321101151")
	target := rogue.CurrentTarget
	if rogue.Talents.DirtyDeeds != 2 || !rogue.Talents.GhostlyStrike {
		t.Fatalf("the talents give Dirty Deeds %d and Ghostly Strike %v, want 2 and true", rogue.Talents.DirtyDeeds, rogue.Talents.GhostlyStrike)
	}
	rogue.PoisedAura.Deactivate(sim) // the pull's Poised takes 10 more off the first ability
	if got := rogue.Garrote.Cost.GetCurrentCost(); got != 30 {
		t.Errorf("Garrote costs %v Energy with Dirty Deeds 2/2, want 30", got)
	}
	rogue.PseudoStats.InFrontOfTarget = true
	rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
	rogue.GhostlyStrike.Cast(sim, target)
	rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
	rogue.SetGCDTimer(sim, sim.CurrentTime)
	if !rogue.Garrote.CanCast(sim, target) {
		t.Error("Garrote isn't castable in front of the target with Dirty Deeds, after Ghostly Strike")
	}
}
