package sim

// The heal ranks only Ahn'Qiraj books teach (core.aqBookRanks): no Forever healer knows them, a
// Classic one does, and a Forever healer's top rank is the one before. Needs the item database:
// go test -tags with_db.

import (
	"os"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"google.golang.org/protobuf/encoding/protojson"
)

func TestHealingAQBookRanks(t *testing.T) {
	for _, c := range []struct {
		class string
		req   string
		// The book ranks and, for each, the rank a Forever healer tops out at.
		books map[int32]int32
	}{
		{"paladin", "paladin_holy", map[int32]int32{25292: 10329}},                           // Holy Light 9 -> 8
		{"priest", "priest_holy", map[int32]int32{25314: 10965, 25315: 10929, 25316: 10961}}, // Greater Heal 5, Renew 10, Prayer of Healing 5
		{"druid", "druid_restoration", map[int32]int32{25297: 9889, 25299: 9841}},            // Healing Touch 11, Rejuvenation 11
		{"shaman", "shaman_restoration", map[int32]int32{25357: 10396}},                      // Healing Wave 10 -> 9
	} {
		for _, ruleset := range []proto.Ruleset{proto.Ruleset_RulesetForever, proto.Ruleset_RulesetClassic} {
			data, err := os.ReadFile("../tools/healbench/req/" + c.req + ".json")
			if err != nil {
				t.Fatal(err)
			}
			rsr := &proto.RaidSimRequest{}
			if err := protojson.Unmarshal(data, rsr); err != nil {
				t.Fatal(err)
			}
			if level := rsr.Raid.Parties[0].Players[0].Level; level != 0 && level != 60 {
				t.Fatalf("%s's healer is level %d", c.req, level)
			}
			env, _, _ := core.NewEnvironment(rsr.Raid, rsr.Encounter, ruleset, false)
			healer := env.Raid.Parties[0].Players[0].GetCharacter()
			known := map[int32]bool{}
			for _, s := range healer.Spellbook {
				known[s.ActionID.SpellID] = true
			}
			forever := ruleset == proto.Ruleset_RulesetForever
			for book, top := range c.books {
				if known[book] == forever {
					t.Errorf("%s under %s: knows the Ahn'Qiraj book rank %d %v, want %v", c.class, ruleset, book, known[book], !forever)
				}
				if !known[top] {
					t.Errorf("%s under %s doesn't know rank %d", c.class, ruleset, top)
				}
				// A rotation naming the book rank casts the top rank the healer knows (rank families).
				if forever && core.TopRankID(top) != book {
					t.Errorf("%d's rank family tops out at %d, want %d", top, core.TopRankID(top), book)
				}
			}
		}
	}
}
