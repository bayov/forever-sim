package mage

import (
	"slices"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
)

// The cooldown the gems share goes to the biggest restore we have left: the Demonic Rune if we have
// one, else Ruby, Citrine, Jade and Agate, each used up before the next (user ruling 2027-01-01).
// None goes before we miss all it can restore, and the smaller ones wait for it.
func TestManaGemOrder(t *testing.T) {
	const rune, ruby, citrine, jade, agate = 12662, 8008, 8007, 5513, 5514
	for _, tc := range []struct {
		name     string
		conjured proto.Conjured
		want     []int32
	}{
		{"gems alone", proto.Conjured_ConjuredUnknown, []int32{ruby, citrine, jade, agate, 0}},
		{"with Demonic Runes", proto.Conjured_ConjuredDemonicRune, []int32{rune, rune, rune, rune, rune}},
		{"with a Minor Recombobulator", proto.Conjured_ConjuredMinorRecombobulator, []int32{ruby, citrine, jade, agate}},
	} {
		player := &proto.Player{
			Race:      proto.Race_RaceGnome,
			Class:     proto.Class_ClassMage,
			Level:     60,
			Equipment: &proto.EquipmentSpec{},
			Consumes:  &proto.Consumes{DefaultConjured: tc.conjured},
			Spec:      &proto.Player_Mage{Mage: &proto.Mage{Options: &proto.Mage_Options{}}},
			Rotation:  &proto.APLRotation{},
		}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  &proto.Encounter{Duration: 2000, Targets: []*proto.Target{core.NewDefaultTarget()}},
			SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()
		sim.PrePull()
		mage := sim.Raid.Parties[0].Players[0].(*Mage)

		// The mana items the rotation's autocast would use now.
		wanted := func() []int32 {
			var items []int32
			for _, mcd := range mage.GetMajorCooldowns() {
				id := mcd.Spell.ActionID.ItemID
				if slices.Contains([]int32{rune, ruby, citrine, jade, agate}, id) &&
					mcd.Spell.CanCast(sim, mage.CurrentTarget) && mcd.ShouldActivate(sim, mage.GetCharacter()) {
					items = append(items, id)
				}
			}
			return items
		}
		drain := mage.NewManaMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionNone})
		for i, want := range tc.want {
			// Missing enough for an Agate, a Jade or a Citrine but not for the biggest.
			mage.AddMana(sim, mage.MaxMana(), drain)
			if want == ruby || want == rune {
				mage.SpendMana(sim, 1000, drain)
				if got := wanted(); len(got) != 0 {
					t.Errorf("%s, use %d: uses %v while missing 1000 mana, want to wait for %d", tc.name, i+1, got, want)
				}
			}
			mage.SpendMana(sim, mage.CurrentMana(), drain)
			got := wanted()
			if want == 0 {
				if len(got) != 0 {
					t.Errorf("%s: uses %v with every gem used up", tc.name, got)
				}
				continue
			}
			if !slices.Equal(got, []int32{want}) {
				t.Fatalf("%s, use %d: uses %v, want %d", tc.name, i+1, got, want)
			}
			if !mage.GetMajorCooldown(core.ActionID{ItemID: want}).TryActivate(sim, mage.GetCharacter()) {
				t.Fatalf("%s, use %d: %d didn't go", tc.name, i+1, want)
			}
			sim.CurrentTime += 2 * time.Minute
		}
	}
}
