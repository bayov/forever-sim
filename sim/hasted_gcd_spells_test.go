package sim

import (
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	googleProto "google.golang.org/protobuf/proto"
)

// TestHastedGCDSpells checks which of the DPS Report's builds' casts get a hasted GCD under
// Forever (core.Spell.HastesGCD). The buffs the client makes magic spells do (user ruling
// 2026-12-23, Forever's Warcraft Logs: 1.25 to 1.30s with Warchief's Blessing), shots, shouts
// and forms do not.
func TestHastedGCDSpells(t *testing.T) {
	ids := func(ids ...int32) []int32 { return ids }
	hasted := map[string][]int32{
		"Water Shield":       ids(408510),
		"Lightning Shield":   ids(324, 325, 905, 945, 8134, 10431, 10432),
		"Totemic Recall":     ids(36936),
		"Totemic Call":       ids(437009),
		"Holy Shield":        ids(20925, 20927, 20928),
		"Aspect of the Hawk": ids(13165, 14318, 14319, 14320, 14321, 14322, 25296),
		"Hunter's Mark":      ids(1130, 14323, 14324, 14325),
		"Innervate":          ids(29166),
		"Barkskin":           ids(22812),
		"Shadowform":         ids(15473),
		"Soul Link":          ids(19028),
		"Evocation":          ids(12051),
	}
	unhasted := map[string][]int32{
		"Arcane Shot":   ids(3044, 14281, 14282, 14283, 14284, 14285, 14286, 14287),
		"Serpent Sting": ids(1978, 13549, 13550, 13551, 13552, 13553, 13554, 13555, 25295),
		"Battle Shout":  ids(6673, 5242, 6192, 11549, 11550, 11551, 25289),
		"Moonkin Form":  ids(24858),
		"Cat Form":      ids(768),
	}

	prot := raidReq(t, "paladin__level_60")
	player := googleProto.Clone(prot.Raid.Parties[0].Players[0]).(*proto.Player)
	player.TalentsString = "-55302102513521531-052"
	player.Spec = &proto.Player_ProtectionPaladin{ProtectionPaladin: &proto.ProtectionPaladin{Options: &proto.PaladinOptions{}}}
	prot.Raid.Parties[0].Players[0] = player

	bear := raidReq(t, "druid__feral-cat")
	bearPlayer := googleProto.Clone(bear.Raid.Parties[0].Players[0]).(*proto.Player)
	bearPlayer.Spec = &proto.Player_FeralTankDruid{FeralTankDruid: &proto.FeralTankDruid{Options: &proto.FeralTankDruid_Options{}}}
	bear.Raid.Parties[0].Players[0] = bearPlayer

	requests := []*proto.RaidSimRequest{prot, bear}
	for _, name := range []string{"shaman__enhancement-water-shield", "shaman__elemental-level60", "hunter__survival",
		"druid__balance", "druid__feral-cat", "priest__shadow", "warlock__demonology", "mage__arcane", "warrior__fury"} {
		requests = append(requests, raidReq(t, name))
	}

	found := map[string]bool{}
	for _, rsr := range requests {
		sim := core.NewSim(rsr, simsignals.CreateSignals())
		sim.Reset()
		for _, party := range sim.Raid.Parties {
			for _, agent := range party.Players {
				for _, spell := range agent.GetCharacter().Spellbook {
					for want, spells := range map[bool]map[string][]int32{true: hasted, false: unhasted} {
						for name, ids := range spells {
							for _, id := range ids {
								if spell.ActionID.SpellID != id || spell.ActionID.Tag != 0 {
									continue
								}
								found[name] = true
								if got := spell.HastesGCD(); got != want {
									t.Errorf("%s (%d): hasted GCD %v, want %v", name, id, got, want)
								}
							}
						}
					}
				}
			}
		}
	}
	for name := range hasted {
		if !found[name] {
			t.Errorf("no build casts %s", name)
		}
	}
	for name := range unhasted {
		if !found[name] {
			t.Errorf("no build casts %s", name)
		}
	}
}
