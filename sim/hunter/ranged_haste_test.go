package hunter

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
	googleProto "google.golang.org/protobuf/proto"
)

// A Forever hunter on the synthetic ranged set (15% quiver), changed by edit, before the pull.
func newHasteHunter(t *testing.T, edit func(*proto.Player)) *Hunter {
	t.Helper()
	_, hunter := newHasteSim(t, edit)
	return hunter
}

func newHasteSim(t *testing.T, edit func(*proto.Player)) (*core.Simulation, *Hunter) {
	t.Helper()
	player := &proto.Player{
		Class:              proto.Class_ClassHunter,
		Race:               proto.Race_RaceOrc,
		Level:              60,
		Equipment:          googleProto.Clone(core.GetGearSet("../../ui/hunter/gear_sets", "level60_phase1_synthetic_ranged").GearSet).(*proto.EquipmentSpec),
		TalentsString:      MarksmanshipTalents,
		Spec:               PlayerOptionsNoPet,
		Rotation:           &proto.APLRotation{},
		DistanceFromTarget: 20,
	}
	if edit != nil {
		edit(player)
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{core.NewDefaultTarget()}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(HunterAgent).GetHunter()
}

func withBonusHaste(percent float64) func(*proto.Player) {
	return func(player *proto.Player) {
		stats := make([]float64, len(proto.Stat_name))
		stats[proto.Stat_StatMeleeHaste] = percent
		player.BonusStats = &proto.UnitStats{Stats: stats}
	}
}

func withEnchant(slot proto.ItemSlot, effectID int32) func(*proto.Player) {
	return func(player *proto.Player) {
		player.Equipment.Items[slot].Enchant = effectID
	}
}

// Gear haste counts once on ranged, as on melee: it is in the ranged speed multiplier, and
// RangedSwingSpeed no longer multiplies the MeleeHaste stat on top (2026-12-01 sweep).
func TestRangedHasteCountsOnce(t *testing.T) {
	base := newHasteHunter(t, nil)
	// Lightbreaker Grips (239514): 2% haste.
	gear := newHasteHunter(t, func(player *proto.Player) {
		player.Equipment.Items[proto.ItemSlot_ItemSlotHands] = &proto.ItemSpec{Id: 239514}
	})
	bonus := newHasteHunter(t, withBonusHaste(2))
	// Their 2% spell haste counts once too: updateCastSpeed no longer multiplies the SpellHaste
	// stat on top of the cast speed multiplier that holds it. Bonus stats' melee and spell haste
	// go into the multipliers, so the stat weights and rotopt's EP see them.
	bonusSpell := newHasteHunter(t, func(player *proto.Player) {
		stats := make([]float64, len(proto.Stat_name))
		stats[proto.Stat_StatSpellHaste] = 2
		player.BonusStats = &proto.UnitStats{Stats: stats}
	})
	for _, c := range []struct {
		name      string
		got, want float64
	}{
		{"gear's ranged", gear.RangedSwingSpeed() / base.RangedSwingSpeed(), 1.02},
		{"gear's melee", gear.SwingSpeed() / base.SwingSpeed(), 1.02},
		{"gear's spell", base.CastSpeed / gear.CastSpeed, 1.02},
		{"bonus stats' ranged", bonus.RangedSwingSpeed() / base.RangedSwingSpeed(), 1.02},
		{"bonus stats' melee", bonus.SwingSpeed() / base.SwingSpeed(), 1.02},
		{"bonus stats' spell", base.CastSpeed / bonusSpell.CastSpeed, 1.02},
	} {
		if math.Abs(c.got-c.want) > 1e-9 {
			t.Errorf("2%% of the %s haste makes the speed x%.6f, want x%.2f", c.name, c.got, c.want)
		}
	}
}

// Iron Counterweight (effect 34, Weapon Counterweight 7217) is aura 319 alone: melee attack speed,
// not ranged. Arcanum of Rapidity (2543, 22841) is auras 319 and 140: both.
func TestMeleeOnlyHasteEnchant(t *testing.T) {
	base := newHasteHunter(t, nil)
	for _, c := range []struct {
		name          string
		slot          proto.ItemSlot
		effectID      int32
		melee, ranged float64
	}{
		{"Iron Counterweight", proto.ItemSlot_ItemSlotMainHand, 34, 1.03, 1},
		{"Arcanum of Rapidity", proto.ItemSlot_ItemSlotHead, 2543, 1.01, 1.01},
	} {
		hunter := newHasteHunter(t, withEnchant(c.slot, c.effectID))
		if got := hunter.SwingSpeed() / base.SwingSpeed(); math.Abs(got-c.melee) > 1e-9 {
			t.Errorf("%s makes the melee speed x%.6f, want x%.2f", c.name, got, c.melee)
		}
		if got := hunter.RangedSwingSpeed() / base.RangedSwingSpeed(); math.Abs(got-c.ranged) > 1e-9 {
			t.Errorf("%s makes the ranged speed x%.6f, want x%.2f", c.name, got, c.ranged)
		}
	}
}

// Casting speed from aura 65 (A_MOD_CASTING_SPEED_NOT_STACK) doesn't stack: Arcanum of Rapidity
// on head and legs (22841) and Minor Haste on the gloves (13928) give 1% casting speed together,
// and none beside the synthetic set's 2-piece (1300945, also 1%), while their melee and ranged
// haste (aura 342) stacks, 1.01 each. Berserking's 10% then takes over from the 1%.
func TestCastingHasteDoesNotStack(t *testing.T) {
	strip := func(player *proto.Player) {
		player.Equipment = &proto.EquipmentSpec{Items: make([]*proto.ItemSpec, 17)}
		for i := range player.Equipment.Items {
			player.Equipment.Items[i] = &proto.ItemSpec{}
		}
		// Warleader's Crown, Leggings and Gauntlets: no set bonus, no haste.
		player.Equipment.Items[proto.ItemSlot_ItemSlotHead].Id = 14866
		player.Equipment.Items[proto.ItemSlot_ItemSlotLegs].Id = 14867
		player.Equipment.Items[proto.ItemSlot_ItemSlotHands].Id = 14863
	}
	base := newHasteHunter(t, strip)
	enchanted := func(player *proto.Player) {
		strip(player)
		player.Equipment.Items[proto.ItemSlot_ItemSlotHead].Enchant = 2543
		player.Equipment.Items[proto.ItemSlot_ItemSlotLegs].Enchant = 2543
		player.Equipment.Items[proto.ItemSlot_ItemSlotHands].Enchant = 931
	}
	sim, hunter := newHasteSim(t, enchanted)
	if got := hunter.PseudoStats.CastSpeedMultiplier / base.PseudoStats.CastSpeedMultiplier; math.Abs(got-1.01) > 1e-9 {
		t.Errorf("two Arcanums and Minor Haste make the casting speed x%.6f, want x1.01", got)
	}
	// The SpellHaste stat, which the stat sheets show, counts them once too.
	if got := hunter.GetStat(stats.SpellHaste) - base.GetStat(stats.SpellHaste); got != 1 {
		t.Errorf("two Arcanums and Minor Haste show %.1f%% spell haste, want 1%%", got)
	}
	if got, want := hunter.SwingSpeed()/base.SwingSpeed(), 1.01*1.01*1.01; math.Abs(got-want) > 1e-9 {
		t.Errorf("two Arcanums and Minor Haste make the melee speed x%.6f, want x%.6f", got, want)
	}
	if got, want := hunter.RangedSwingSpeed()/base.RangedSwingSpeed(), 1.01*1.01*1.01; math.Abs(got-want) > 1e-9 {
		t.Errorf("two Arcanums and Minor Haste make the ranged speed x%.6f, want x%.6f", got, want)
	}

	set := newHasteHunter(t, nil)
	setEnchanted := newHasteHunter(t, func(player *proto.Player) {
		player.Equipment.Items[proto.ItemSlot_ItemSlotHead].Enchant = 2543
	})
	if got := setEnchanted.PseudoStats.CastSpeedMultiplier / set.PseudoStats.CastSpeedMultiplier; math.Abs(got-1) > 1e-9 {
		t.Errorf("Arcanum beside the set's 1%% makes the casting speed x%.6f more, want x1", got)
	}

	before := hunter.CastSpeed
	hunter.AddCastSpeedNotStack(1.1)
	if got := before / hunter.CastSpeed; math.Abs(got-1.1/1.01) > 1e-9 {
		t.Errorf("a 10%% aura 65 effect over the enchants' 1%% makes casts x%.6f faster, want x%.6f", got, 1.1/1.01)
	}
	hunter.RemoveCastSpeedNotStack(1.1)
	if math.Abs(hunter.CastSpeed-before) > 1e-12 {
		t.Errorf("the cast speed is %.6f after the 10%% went, want %.6f", hunter.CastSpeed, before)
	}
	_ = sim
}

// A Forever pet's focus comes back 10 a second times Bestial Discipline, faster by each of the
// hunter's ranged haste auras while they last (EV-0072: Quick Shots 1.290, Rapid Fire 1.391, both
// 1.797 of 490 pets' regen). The quiver's 15% and the gear's haste don't count.
func TestForeverPetFocusFollowsRangedHasteAuras(t *testing.T) {
	sim, hunter := newHasteSim(t, func(player *proto.Player) {
		player.Spec = PlayerOptionsCat
		player.Equipment.Items[proto.ItemSlot_ItemSlotHands] = &proto.ItemSpec{Id: 239514}
	})
	pet := hunter.pet
	discipline := 1 + 0.1*float64(hunter.Talents.BestialDiscipline)
	perSecond := func() float64 { return pet.CurrentFocusPerSecond() / discipline }
	if got := perSecond(); math.Abs(got-10) > 1e-9 {
		t.Errorf("with a 15%% quiver and 2%% gear haste the pet regains %.4f focus a second over Bestial Discipline, want 10", got)
	}
	hunter.RapidFireAura.Activate(sim)
	if got := perSecond(); math.Abs(got-14) > 1e-9 {
		t.Errorf("under Rapid Fire the pet regains %.4f focus a second over Bestial Discipline, want 14", got)
	}
	hunter.MultiplyRangedSpeed(sim, 1.3) // Quick Shots
	if got := perSecond(); math.Abs(got-18.2) > 1e-9 {
		t.Errorf("under Rapid Fire and Quick Shots the pet regains %.4f focus a second over Bestial Discipline, want 18.2", got)
	}
	hunter.MultiplyRangedSpeed(sim, 1/1.3)
	hunter.RapidFireAura.Deactivate(sim)
	if got := perSecond(); math.Abs(got-10) > 1e-9 {
		t.Errorf("after Rapid Fire the pet regains %.4f focus a second over Bestial Discipline, want 10", got)
	}
}
