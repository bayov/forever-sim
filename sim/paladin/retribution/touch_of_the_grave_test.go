package retribution

import (
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	googleProto "google.golang.org/protobuf/proto"
)

// Consecration's cast hits no enemy, so it never sets off Touch of the Grave: Warcraft Logs show 0
// drains after 49,856 lone Consecration casts of Undead paladins against 74,887 after their 952,079
// landed white swings (wowsims/forever EV-0115). Twenty Consecrations, each past the 15 sec
// cooldown, set off no drain; twenty Holy Strikes do.
func TestForeverConsecrationSetsOffNoTouchOfTheGrave(t *testing.T) {
	drains := func(spellID int32) int {
		player := &proto.Player{
			Race:      proto.Race_RaceUndead,
			Class:     proto.Class_ClassPaladin,
			Level:     60,
			Equipment: &proto.EquipmentSpec{},
			Rotation:  &proto.APLRotation{},
			Spec: &proto.Player_RetributionPaladin{RetributionPaladin: &proto.RetributionPaladin{
				Options: &proto.PaladinOptions{},
			}},
		}
		for slot := range proto.ItemSlot_ItemSlotRanged + 1 {
			id := int32(0)
			if slot == proto.ItemSlot_ItemSlotMainHand {
				id = arcaniteReaper
			}
			player.Equipment.Items = append(player.Equipment.Items, &proto.ItemSpec{Id: id})
		}
		target := googleProto.Clone(core.NewDefaultTarget()).(*proto.Target)
		target.Level = 60
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  &proto.Encounter{Duration: 600, Targets: []*proto.Target{target}},
			SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()
		sim.PrePull()
		ret := sim.Raid.Parties[0].Players[0].(*RetributionPaladin)
		spell := ret.GetSpell(core.ActionID{SpellID: spellID})
		if spell == nil {
			t.Fatalf("no spell %d", spellID)
		}
		manaMetrics := ret.NewManaMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionManaRegen})
		stepTo := func(at time.Duration) {
			sim.AddPendingAction(&core.PendingAction{NextActionAt: at, OnAction: func(*core.Simulation) {}})
			for i := 0; sim.CurrentTime < at; i++ {
				if i > 100000 {
					t.Fatalf("the sim did not reach %v", at)
				}
				sim.Step()
			}
		}
		stepTo(time.Second)
		for range 20 {
			// No white swings: Touch of the Grave also rolls on those.
			ret.AutoAttacks.CancelAutoSwing(sim)
			ret.AddMana(sim, ret.MaxMana(), manaMetrics)
			castNow(t, sim, ret, spell)
			ret.AutoAttacks.CancelAutoSwing(sim)
			stepTo(sim.CurrentTime + 16*time.Second)
		}
		drain := ret.GetSpell(core.ActionID{SpellID: 1260189})
		if drain == nil {
			t.Fatal("the Undead paladin has no Touch of the Grave")
		}
		casts := 0
		for _, m := range drain.SpellMetrics() {
			casts += int(m.Casts)
		}
		return casts
	}
	if got := drains(20924); got != 0 { // Consecration rank 5
		t.Errorf("Consecration set off Touch of the Grave %d times, want 0", got)
	}
	if got := drains(10333); got == 0 { // Holy Strike rank 8
		t.Errorf("Holy Strike never set off Touch of the Grave in 20 casts")
	}
}

// A Holy Strike that misses, dodges or parries sets off no Touch of the Grave, though a landed one
// does: Warcraft Logs show 0 drains after 451 missed abilities and 0 after 655 missed white swings
// with the cooldown ready (notes.md, 2026-12-21). Against a level 70 target, 120 Holy Strikes each
// past the 15 sec cooldown: none of the misses drained, some of the hits did.
func TestForeverMissedStrikeSetsOffNoTouchOfTheGrave(t *testing.T) {
	player := &proto.Player{
		Race:      proto.Race_RaceUndead,
		Class:     proto.Class_ClassPaladin,
		Level:     60,
		Equipment: &proto.EquipmentSpec{},
		Rotation:  &proto.APLRotation{},
		Spec: &proto.Player_RetributionPaladin{RetributionPaladin: &proto.RetributionPaladin{
			Options: &proto.PaladinOptions{},
		}},
	}
	for slot := range proto.ItemSlot_ItemSlotRanged + 1 {
		id := int32(0)
		if slot == proto.ItemSlot_ItemSlotMainHand {
			id = arcaniteReaper
		}
		player.Equipment.Items = append(player.Equipment.Items, &proto.ItemSpec{Id: id})
	}
	target := googleProto.Clone(core.NewDefaultTarget()).(*proto.Target)
	target.Level = 70
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: 3600, Targets: []*proto.Target{target}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	ret := sim.Raid.Parties[0].Players[0].(*RetributionPaladin)
	strike := ret.GetSpell(core.ActionID{SpellID: 10333}) // Holy Strike rank 8
	drain := ret.GetSpell(core.ActionID{SpellID: 1260189})
	if strike == nil || drain == nil {
		t.Fatal("the Undead paladin lacks Holy Strike or Touch of the Grave")
	}
	manaMetrics := ret.NewManaMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionManaRegen})
	count := func(spell *core.Spell, pick func(m core.SpellMetrics) int32) (n int) {
		for _, m := range spell.SpellMetrics() {
			n += int(pick(m))
		}
		return n
	}
	missed := func(m core.SpellMetrics) int32 { return m.Misses + m.Dodges + m.Parries }
	casts := func(m core.SpellMetrics) int32 { return m.Casts }
	stepTo := func(at time.Duration) {
		sim.AddPendingAction(&core.PendingAction{NextActionAt: at, OnAction: func(*core.Simulation) {}})
		for i := 0; sim.CurrentTime < at; i++ {
			if i > 100000 {
				t.Fatalf("the sim did not reach %v", at)
			}
			sim.Step()
		}
	}
	stepTo(time.Second)
	missedDrains, landedDrains, misses := 0, 0, 0
	for range 120 {
		ret.AutoAttacks.CancelAutoSwing(sim)
		ret.AddMana(sim, ret.MaxMana(), manaMetrics)
		missesBefore, drainsBefore := count(strike, missed), count(drain, casts)
		castNow(t, sim, ret, strike)
		ret.AutoAttacks.CancelAutoSwing(sim)
		drained := count(drain, casts) - drainsBefore
		if count(strike, missed) > missesBefore {
			misses++
			missedDrains += drained
		} else {
			landedDrains += drained
		}
		stepTo(sim.CurrentTime + 16*time.Second)
	}
	if misses == 0 {
		t.Fatal("no Holy Strike missed in 120 casts, the test checks nothing")
	}
	if missedDrains != 0 {
		t.Errorf("%d of %d missed Holy Strikes set off Touch of the Grave, want 0", missedDrains, misses)
	}
	if landedDrains == 0 {
		t.Errorf("no landed Holy Strike set off Touch of the Grave in %d casts", 120-misses)
	}
}
