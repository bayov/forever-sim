package dps

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// TestWarlockChannelCutHasNoDelay: a channel that runs to its end is followed by the channel clip
// delay (115 ms here, as on the report), but one the rotation cuts to cast something else is
// followed by that cast at once (user ruling 2026-12-28: a logged cut is the next cast's start).
// Drain Life is channelled back to back and cut when Corruption drops, to put Corruption up again
// (rank 1 of each, so the mana lasts).
func TestWarlockChannelCutHasNoDelay(t *testing.T) {
	player := &proto.Player{
		Race:               proto.Race_RaceOrc,
		Class:              proto.Class_ClassWarlock,
		Level:              60,
		Equipment:          &proto.EquipmentSpec{},
		ChannelClipDelayMs: 115,
		Rotation: core.APLRotationFromJsonString(`{"type":"TypeAPL","priorityList":[
			{"action":{"condition":{"not":{"val":{"dotIsActive":{"spellId":{"spellId":172}}}}},"castSpell":{"spellId":{"spellId":172}}}},
			{"action":{"channelSpell":{"spellId":{"spellId":689},"interruptIf":{"not":{"val":{"dotIsActive":{"spellId":{"spellId":172}}}}}}}}
		]}`),
		Spec: &proto.Player_Warlock{Warlock: &proto.Warlock{Options: &proto.WarlockOptions{}}},
	}
	raid := core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  &proto.Encounter{Duration: 120, Targets: []*proto.Target{core.NormalMobTarget(60, proto.MobType_MobTypeBeast, 1)}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1, Iterations: 1, Debug: true},
	})
	if result.Error != nil {
		t.Fatal(result.Error.Message)
	}

	logTime := regexp.MustCompile(`^\[(-?[0-9.]+)\] \[ \(#1\)\] (.*)$`)
	channeling := regexp.MustCompile(`^Channeling {SpellID: 689} until ([0-9.]+)`)
	var channelUntil, channelEnd float64
	cuts, full := 0, 0
	for _, line := range strings.Split(result.Logs, "\n") {
		m := logTime.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		now, _ := strconv.ParseFloat(m[1], 64)
		msg := m[2]
		if c := channeling.FindStringSubmatch(msg); c != nil {
			channelUntil, _ = strconv.ParseFloat(c[1], 64)
			continue
		}
		if strings.HasPrefix(msg, "Channel {SpellID: 689} ended") {
			channelEnd = now
			continue
		}
		// Out of mana: the next cast waits for it, not for the channel.
		if msg == "No available actions!" {
			channelEnd = 0
			continue
		}
		if !strings.HasPrefix(msg, "Casting {SpellID: ") || channelEnd == 0 {
			continue
		}
		// The log rounds its times to 10 ms. A cut comes at a tick, a second or more before the end.
		gap := now - channelEnd
		if channelEnd < channelUntil-0.5 {
			cuts++
			if gap > 0.0001 {
				t.Errorf("a cast %.3f sec after the Drain Life cut at %.3f, want none", gap, channelEnd)
			}
		} else {
			full++
			if gap < 0.1 || gap > 0.13 {
				t.Errorf("a cast %.3f sec after the full Drain Life ended at %.3f, want 0.115", gap, channelEnd)
			}
		}
		channelEnd = 0
	}
	if cuts < 3 || full < 3 {
		t.Fatalf("%d cut and %d full Drain Lifes in 2 min, want 3 of each", cuts, full)
	}
}
