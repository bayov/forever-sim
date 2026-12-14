package sim

// The dungeon replay (sim/core/dungeon_replay.go, docs/dungeon_healing_design.md): logged hits on
// a party of target dummies at their logged times, deaths and wipes, and the healer drinking
// between pulls while the group waits. Needs the item database: go test -tags with_db.

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// replayRaid is the priest (raid index 0) and four dummies (1 to 4, the first the tank) with 1000
// health each, playing these pulls.
func replayRaid(priest *proto.Player, pulls ...*proto.ReplayPull) *proto.RaidSimRequest {
	replay := &proto.DungeonReplay{Pulls: pulls}
	for i := int32(1); i <= 4; i++ {
		replay.Slots = append(replay.Slots, &proto.ReplaySlot{RaidIndex: i, MaxHealth: 1000, Tank: i == 1})
	}
	return &proto.RaidSimRequest{
		Raid: &proto.Raid{
			Parties:          []*proto.Party{{Players: []*proto.Player{priest}}},
			NumActiveParties: 1,
			TargetDummies:    4,
			Tanks:            []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 1}},
		},
		Encounter: &proto.Encounter{
			Duration:      3600,
			TrackHealth:   true,
			OutsideRaid:   true,
			Targets:       []*proto.Target{{Name: "Logged mobs", Level: 62, MobType: proto.MobType_MobTypeHumanoid, TankIndex: -1}},
			DungeonReplay: replay,
		},
		SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1},
	}
}

func hit(at float64, slot int32, amount float64) *proto.ReplayHit {
	return &proto.ReplayHit{AtSeconds: at, Slot: slot, Amount: amount, PreMitigation: amount}
}

func runReplay(t *testing.T, req *proto.RaidSimRequest) *proto.DungeonReplayMetrics {
	t.Helper()
	res := core.RunRaidSim(req)
	if res.Error != nil {
		t.Fatal(res.Error.Message)
	}
	return res.EncounterMetrics.DungeonReplay
}

// Every hit lands on its slot whole, with no armor or resistance of the dummy's, and nobody heals.
// The fight ends with the last pull: two pulls of 10 sec with a 5 sec gap (under the 10 sec cap)
// and the 50 sec logged gap cut to 10.
func TestDungeonReplayHitsLand(t *testing.T) {
	priest := testPriest("")
	req := replayRaid(priest,
		&proto.ReplayPull{DurationSeconds: 10, Hits: []*proto.ReplayHit{hit(1, 0, 300), hit(2, 1, 200), hit(9, 0, 100)}},
		&proto.ReplayPull{GapBeforeSeconds: 50, DurationSeconds: 10, Hits: []*proto.ReplayHit{
			{AtSeconds: 3, Slot: 2, Amount: 400, School: proto.SpellSchool_SpellSchoolFire}, hit(10, 3, 50)}},
	)
	m := runReplay(t, req)
	want := []float64{400, 200, 400, 50}
	for i, w := range want {
		if math.Abs(m.SlotDamageTaken[i]-w) > 1e-6 {
			t.Errorf("slot %d took %.1f, want %.1f", i, m.SlotDamageTaken[i], w)
		}
	}
	if m.Pulls != 2 || m.Deaths != 0 || m.Wipes != 0 {
		t.Errorf("pulls %.0f, deaths %.0f, wipes %.0f: want 2, 0, 0", m.Pulls, m.Deaths, m.Wipes)
	}
	if m.Seconds < 30 || m.Seconds > 30.1 {
		t.Errorf("the run took %.2f sec, want 30 (two pulls of 10 and a gap cut to 10)", m.Seconds)
	}
	if m.SecondsLost != 0 {
		t.Errorf("lost %.1f sec with nobody dead and full mana, want 0", m.SecondsLost)
	}
}

// A member who dies takes no more hits and comes back at full health for the next pull, at a
// death's cost. The tank's death is a wipe: the pull ends there and plays again once, and its
// second wipe moves on.
func TestDungeonReplayDeathsAndWipes(t *testing.T) {
	priest := testPriest("")
	req := replayRaid(priest,
		&proto.ReplayPull{DurationSeconds: 10, Hits: []*proto.ReplayHit{hit(1, 2, 1500), hit(2, 2, 300)}},
		&proto.ReplayPull{DurationSeconds: 10, Hits: []*proto.ReplayHit{hit(1, 2, 300), hit(2, 0, 2000), hit(3, 3, 100)}},
	)
	m := runReplay(t, req)
	if m.Deaths != 1 || m.Wipes != 2 || m.Pulls != 3 {
		t.Errorf("deaths %.0f, wipes %.0f, pulls %.0f: want 1, 2, 3", m.Deaths, m.Wipes, m.Pulls)
	}
	// Slot 2: 1000 (its health, the 1500 hit) and the 300 of each try of pull 2. Slot 3: nothing,
	// the wipe ends the pull first.
	if math.Abs(m.SlotDamageTaken[2]-1600) > 1e-6 || m.SlotDamageTaken[3] != 0 {
		t.Errorf("slots 2 and 3 took %.0f and %.0f, want 1600 and 0", m.SlotDamageTaken[2], m.SlotDamageTaken[3])
	}
	// 60 for the death, and 180 and the 2 sec it took for each wipe.
	if want := 60.0 + 2*(180+2); math.Abs(m.SecondsLost-want) > 0.1 {
		t.Errorf("lost %.1f sec, want %.1f", m.SecondsLost, want)
	}
}

// A healer that ends a pull low on mana drinks in the gap, and the group waits for it at the end
// of the gap until it has 80% of its mana.
func TestDungeonReplayDrinkAndWait(t *testing.T) {
	priest := testPriest("")
	priest.BonusStats.Stats[proto.Stat_StatMana] = 0
	priest.Level = 60
	// Greater Heal (rank 5) on whoever is hurt, whenever we can.
	priest.Rotation = &proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: []*proto.APLListItem{{
		Action: &proto.APLAction{Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{
			SpellId: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: 25314}},
			Target:  &proto.UnitReference{Type: proto.UnitReference_MostHurt},
		}}},
	}}}
	var hits []*proto.ReplayHit
	for at := 1.0; at < 60; at += 2 {
		hits = append(hits, hit(at, 0, 900))
	}
	req := replayRaid(priest,
		&proto.ReplayPull{DurationSeconds: 60, Hits: hits},
		&proto.ReplayPull{GapBeforeSeconds: 10, DurationSeconds: 5, Hits: []*proto.ReplayHit{hit(1, 1, 10)}},
	)
	req.Encounter.DungeonReplay.Slots[0].MaxHealth = 1e6
	m := runReplay(t, req)
	if m.Drinks < 1 || m.SecondsDrinking <= 0 || m.SecondsWaited <= 0 {
		t.Errorf("drinks %.1f, %.1f sec drinking, waited %.1f sec: want the priest to drink and the group to wait",
			m.Drinks, m.SecondsDrinking, m.SecondsWaited)
	}
	if m.SecondsLost != m.SecondsWaited {
		t.Errorf("lost %.1f sec, want the wait (%.1f)", m.SecondsLost, m.SecondsWaited)
	}
}

// The rest of the party's heals land as effective healing on the living, at their times from the
// pull's start, the gap after it included. A dead member takes none.
func TestDungeonReplayOthersHeal(t *testing.T) {
	priest := testPriest("")
	req := replayRaid(priest,
		&proto.ReplayPull{DurationSeconds: 10, Hits: []*proto.ReplayHit{hit(1, 1, 300), hit(2, 2, 1200)},
			Heals: []*proto.ReplayHeal{
				{AtSeconds: 3, Slot: 1, Amount: 100},  // 100 effective
				{AtSeconds: 4, Slot: 2, Amount: 500},  // dead
				{AtSeconds: 12, Slot: 1, Amount: 500}, // in the gap: 200 effective
			}},
		&proto.ReplayPull{GapBeforeSeconds: 5, DurationSeconds: 5},
	)
	m := runReplay(t, req)
	if math.Abs(m.OthersHealing-300) > 1e-6 {
		t.Errorf("the others healed %.1f, want 300", m.OthersHealing)
	}
	if len(m.PullHealing) != 2 || m.PullHealing[0] != 0 {
		t.Errorf("the healer's healing by pull is %v, want [0 0] (a priest with no rotation)", m.PullHealing)
	}
}
