//go:build with_db

package healing

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/priest"
)

// dec15Priest is a naked level 60 Discipline Priest in the game of the given day (FOREVER_DATE),
// "" for every change we know of.
func dec15Priest(t *testing.T, day string) (*core.Simulation, *priest.Priest) {
	t.Helper()
	core.ForeverDateForTest(day)
	t.Cleanup(func() { core.ForeverDateForTest("") })
	player := &proto.Player{
		Race:          proto.Race_RaceUndead,
		Class:         proto.Class_ClassPriest,
		Level:         60,
		Equipment:     &proto.EquipmentSpec{},
		TalentsString: DiscTalents,
		Rotation:      &proto.APLRotation{},
		Spec:          &proto.Player_HealingPriest{HealingPriest: &proto.HealingPriest{Options: &proto.HealingPriest_Options{}}},
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{core.NewDefaultTarget()}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(*HealingPriest).Priest
}

// Forever's 2026-12-15 Priest tuning (core.ForeverDec15Tuning): Penance heals twice its base,
// Soul Warding takes 60% off the shield's cost (was 15%), and Power Infusion makes shields absorb
// 20% more. Each is off in the game of 2026-12-14.
func TestForeverDec15PriestTuning(t *testing.T) {
	// Each game's numbers are read before the next one is built, since the day is global.
	shieldCost := func(p *priest.Priest) float64 {
		return p.PowerWordShield[len(p.PowerWordShield)-1].Cost.GetCurrentCost()
	}
	_, before := dec15Priest(t, "2026-12-14")
	penanceBefore, costBefore := before.PenanceBoltBaseHealing(4), shieldCost(before)
	sim, after := dec15Priest(t, "")

	if got := after.PenanceBoltBaseHealing(4) / penanceBefore; math.Abs(got-2) > 1e-9 {
		t.Errorf("Penance heals %.3f times as much after 12-15, want 2", got)
	}
	// Improved Power Word: Shield and other cuts multiply, so the ratio is Soul Warding's alone.
	if got, want := shieldCost(after)/costBefore, 0.40/0.85; math.Abs(got-want) > 0.01 {
		t.Errorf("the shield costs %.3f of before after 12-15, want %.3f", got, want)
	}

	self := &after.Unit
	pi := self.GetAuraByID(core.ActionID{SpellID: 10060, Tag: after.Index})
	if pi == nil {
		t.Fatal("no Power Infusion aura")
	}
	was := self.PseudoStats.ShieldDealtMultiplier
	pi.Activate(sim)
	if got := self.PseudoStats.ShieldDealtMultiplier / was; math.Abs(got-1.2) > 1e-9 {
		t.Errorf("Power Infusion makes shields %.3f, want 1.2", got)
	}
	pi.Deactivate(sim)
	if self.PseudoStats.ShieldDealtMultiplier != was {
		t.Errorf("Power Infusion left shields at %.3f of before", self.PseudoStats.ShieldDealtMultiplier/was)
	}
}
