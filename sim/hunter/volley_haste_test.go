package hunter

import (
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
)

// Under Forever Volley's channel keeps its full 6 s under haste: cast speed only shortens the tick
// period, rounded to the ms, and Volley ticks every hasted period while the 6 s last, floor(6 s /
// period) times (user ruling 2026-12-22, from our Forever logs: under Warchief's Blessing's 15% the
// ticks come every 0.87 s, the channel aura still lasts 6.0 s, full channels mostly tick 6 times, and
// a hunter at 16.7%, 0.857 s, gets 7). Auto Shot waits the whole channel. Ranged haste does not
// shorten the ticks, and under Classic rules Volley is unhasted.
func TestVolleyCastSpeed(t *testing.T) {
	cases := []struct {
		name        string
		ruleset     proto.Ruleset
		castSpeed   float64
		rangedSpeed float64
		wantPeriod  time.Duration
		wantTicks   int32
	}{
		{"Forever unhasted", proto.Ruleset_RulesetForever, 1, 1, time.Second, 6},
		{"Forever 15% cast speed", proto.Ruleset_RulesetForever, 1.15, 1, 870 * time.Millisecond, 6},
		{"Forever 16.7% cast speed", proto.Ruleset_RulesetForever, 1.167, 1, 857 * time.Millisecond, 7},
		{"Forever 20% cast speed", proto.Ruleset_RulesetForever, 1.2, 1, 833 * time.Millisecond, 7},
		{"Forever 20% ranged haste", proto.Ruleset_RulesetForever, 1, 1.2, time.Second, 6},
		{"Classic 20% cast speed", proto.Ruleset_RulesetClassic, 1.2, 1, time.Second, 6},
	}
	const wantDuration = 6 * time.Second
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			player := &proto.Player{
				Class:              proto.Class_ClassHunter,
				Race:               proto.Race_RaceDwarf,
				Level:              60,
				Equipment:          core.GetGearSet("../../ui/hunter/gear_sets", "level60_phase1_synthetic_ranged").GearSet,
				Spec:               PlayerOptionsNoPet,
				Rotation:           &proto.APLRotation{},
				DistanceFromTarget: 20,
			}
			sim := core.NewSim(&proto.RaidSimRequest{
				Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
				Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{core.NewDefaultTarget()}},
				SimOptions: &proto.SimOptions{Ruleset: c.ruleset, RandomSeed: 1},
			}, simsignals.CreateSignals())
			sim.Reset()
			sim.PrePull()
			hunter := sim.Raid.Parties[0].Players[0].(HunterAgent).GetHunter()
			target := sim.GetTargetUnit(0)
			// The gear's haste rating already speeds casts up: scale to exactly c.castSpeed.
			hunter.MultiplyCastSpeed(c.castSpeed * hunter.CastSpeed)
			hunter.PseudoStats.RangedSpeedMultiplier *= c.rangedSpeed

			hunter.Volley.Cost.Multiplier = 0
			hunter.SetGCDTimer(sim, sim.CurrentTime)
			if !hunter.Volley.Cast(sim, target) {
				t.Fatalf("Volley not cast")
			}
			start := sim.CurrentTime
			dot := hunter.Volley.AOEDot()
			if got := dot.TickPeriod(); got != c.wantPeriod {
				t.Errorf("Volley ticks every %v, want %v", got, c.wantPeriod)
			}
			if got := dot.Duration; got != wantDuration {
				t.Errorf("Volley lasts %v, want %v", got, wantDuration)
			}
			if got := hunter.AutoAttacks.NextRangedAttackAt(); got < start+wantDuration {
				t.Errorf("Auto Shot due at %v, before the channel ends at %v", got, start+wantDuration)
			}
			runUntil := func(until time.Duration) {
				sim.AddPendingAction(&core.PendingAction{NextActionAt: until, OnAction: func(*core.Simulation) {}})
				for sim.CurrentTime < until && !sim.Step() {
				}
			}
			// Past the last tick the channel still runs until its 6 s are up.
			runUntil(start + c.wantPeriod*time.Duration(c.wantTicks) + time.Microsecond)
			if got := dot.TickCount; got != c.wantTicks {
				t.Errorf("Volley sent %d waves by its last tick, want %d", got, c.wantTicks)
			}
			if c.wantPeriod*time.Duration(c.wantTicks) < wantDuration && !hunter.IsChanneling(sim) {
				t.Errorf("Volley's channel ended at its last tick, before its 6 s")
			}
			runUntil(start + 7*time.Second)
			if got := dot.TickCount; got != c.wantTicks {
				t.Errorf("Volley sent %d waves, want %d", got, c.wantTicks)
			}
			if hunter.IsChanneling(sim) {
				t.Errorf("Volley still channels after its 6 s")
			}
		})
	}
}

// The rotation waits out a hasted Volley's whole channel, past its last tick, and goes on when the 6 s
// are up: under 15% cast speed the 6th and last wave comes at 5.22 s, and the next cast, Arcane Shot,
// goes at the channel's end.
func TestVolleyHastedChannelRotationWaits(t *testing.T) {
	spell := func(id int32) *proto.APLListItem {
		return &proto.APLListItem{Action: &proto.APLAction{Action: &proto.APLAction_CastSpell{
			CastSpell: &proto.APLActionCastSpell{SpellId: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: id}}},
		}}}
	}
	player := &proto.Player{
		Class:              proto.Class_ClassHunter,
		Race:               proto.Race_RaceDwarf,
		Level:              60,
		Equipment:          core.GetGearSet("../../ui/hunter/gear_sets", "level60_phase1_synthetic_ranged").GearSet,
		Spec:               PlayerOptionsNoPet,
		Rotation:           &proto.APLRotation{PriorityList: []*proto.APLListItem{spell(14295), spell(14287)}},
		DistanceFromTarget: 20,
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{core.NewDefaultTarget()}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	hunter := sim.Raid.Parties[0].Players[0].(HunterAgent).GetHunter()
	hunter.MultiplyCastSpeed(1.15 * hunter.CastSpeed)
	sim.PrePull()

	var volleyAt, arcaneAt time.Duration = -1, -1
	for i := 0; sim.CurrentTime < 10*time.Second && arcaneAt < 0; i++ {
		if i > 100000 {
			t.Fatalf("the sim did not reach 10 s")
		}
		sim.Step()
		if volleyAt < 0 && hunter.Volley.AOEDot().IsActive() {
			volleyAt = sim.CurrentTime
		}
		if arcaneAt < 0 && !hunter.ArcaneShot.IsReady(sim) {
			arcaneAt = sim.CurrentTime
		}
	}
	if volleyAt < 0 {
		t.Fatalf("Volley was never cast")
	}
	if got := hunter.Volley.AOEDot().TickPeriod(); got != 870*time.Millisecond {
		t.Fatalf("Volley ticks every %v, want 870ms", got)
	}
	end := volleyAt + 6*time.Second
	if arcaneAt < end || arcaneAt > end+time.Second {
		t.Errorf("Arcane Shot cast at %v, want at the channel's end at %v (Volley cast at %v)", arcaneAt, end, volleyAt)
	}
}
