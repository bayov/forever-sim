//go:build with_db

package healing

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
	"github.com/wowsims/classic/sim/priest"
)

// darkSacrificePriest is a naked level 60 Undead Holy Priest, in a healing fight (every player's
// health tracked) or a DPS one.
func darkSacrificePriest(t *testing.T, trackHealth bool) (*core.Simulation, *priest.Priest) {
	t.Helper()
	player := &proto.Player{
		Race:          proto.Race_RaceUndead,
		Class:         proto.Class_ClassPriest,
		Level:         60,
		Equipment:     &proto.EquipmentSpec{},
		TalentsString: HolyTalents,
		Rotation:      &proto.APLRotation{},
		Spec:          &proto.Player_HealingPriest{HealingPriest: &proto.HealingPriest{Options: &proto.HealingPriest_Options{}}},
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: 60, TrackHealth: trackHealth, Targets: []*proto.Target{core.NewDefaultTarget()}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 7},
	}, simsignals.CreateSignals())
	sim.Reset()
	p := sim.Raid.Parties[0].Players[0].(*HealingPriest).Priest
	if p.DarkSacrifice == nil {
		t.Fatal("an Undead priest at 60 has no Dark Sacrifice")
	}
	return sim, p
}

// Dark Sacrifice (Undead, rank 5): 5 ticks of 320 health for 320 mana, the priest's Spirit on
// the first tick's mana (client 1.60.1.70338; forever-wiki classes/priest.md "gives up 1600
// health over 15 sec for 1600 mana plus the priest's Spirit"). The health is paid only where the
// sim keeps it, as the Demonic Rune's life cost.
func TestDarkSacrificeHealthAndMana(t *testing.T) {
	for _, track := range []bool{true, false} {
		sim, p := darkSacrificePriest(t, track)
		p.SpendMana(sim, p.CurrentMana(), p.NewManaMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionNone}))
		health, spirit := p.CurrentHealth(), p.GetStat(stats.Spirit)
		dot := p.DarkSacrifice.SelfHot()
		for i := int32(1); i <= 5; i++ {
			dot.TickCount = i
			dot.OnTick(sim, &p.Unit, dot)
		}
		if got, want := p.CurrentMana(), 1600+spirit; math.Abs(got-want) > 1e-6 {
			t.Errorf("track health %v: %.1f mana, want 1600 + Spirit %.1f", track, got, spirit)
		}
		lost := health - p.CurrentHealth()
		if want := map[bool]float64{true: 1600, false: 0}[track]; math.Abs(lost-want) > 1e-6 {
			t.Errorf("track health %v: lost %.1f health, want %.0f", track, lost, want)
		}
	}
}
