//go:build with_db

package healing

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"google.golang.org/protobuf/encoding/protojson"
)

// An Undead healing priest grinding alone (docs/leveling_priest.md), with no gear but the ranged
// slot's item, on mobs low enough for a naked priest to kill, and the rotation given after a rest line: sit to eat and
// drink when health or mana is low.
func priestLevelingRequest(t *testing.T, level, mobLevelOffset, ranged int32, rotation string) *proto.RaidSimRequest {
	t.Helper()
	rotation = strings.Replace(rotation, `"priorityList":[`, `"priorityList":[`+priestRestLine+`,`, 1)
	apl := &proto.APLRotation{}
	if err := protojson.Unmarshal([]byte(rotation), apl); err != nil {
		t.Fatal(err)
	}
	player := &proto.Player{
		Race:      proto.Race_RaceUndead,
		Class:     proto.Class_ClassPriest,
		Level:     level,
		Equipment: &proto.EquipmentSpec{},
		Rotation:  apl,
		Spec:      &proto.Player_HealingPriest{HealingPriest: &proto.HealingPriest{Options: &proto.HealingPriest_Options{}}},
	}
	for range proto.ItemSlot_ItemSlotRanged {
		player.Equipment.Items = append(player.Equipment.Items, &proto.ItemSpec{})
	}
	player.Equipment.Items = append(player.Equipment.Items, &proto.ItemSpec{Id: ranged})
	raid := core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	return &proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  &proto.Encounter{Duration: 600, UseHealth: true, Leveling: &proto.LevelingOptions{MobLevelOffset: mobLevelOffset}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1, Iterations: 1, Debug: true},
	}
}

func runPriestLeveling(t *testing.T, req *proto.RaidSimRequest) *proto.RaidSimResult {
	t.Helper()
	result := core.RunRaidSim(req)
	if result.Error != nil {
		t.Fatal(result.Error.Message)
	}
	if result.EncounterMetrics.Leveling == nil {
		t.Fatal("no leveling metrics")
	}
	return result
}

const priestRestLine = `{"action":{"condition":{"and":{"vals":[
	{"cmp":{"op":"OpEq","lhs":{"levelingMobsOnUs":{}},"rhs":{"const":{"val":"0"}}}},
	{"cmp":{"op":"OpEq","lhs":{"levelingMobsRunningIn":{}},"rhs":{"const":{"val":"0"}}}},
	{"or":{"vals":[{"cmp":{"op":"OpLt","lhs":{"currentHealthPercent":{}},"rhs":{"const":{"val":"60%"}}}},
		{"cmp":{"op":"OpLt","lhs":{"currentManaPercent":{}},"rhs":{"const":{"val":"40%"}}}}]}}]}},
	"levelingRest":{"eat":true,"drink":true,"healthUntil":{"const":{"val":"0.9"}},"manaUntil":{"const":{"val":"0.9"}}}}}`

var (
	priestLogTime   = regexp.MustCompile(`^\[(-?[0-9.]+)\] `)
	priestFound     = regexp.MustCompile(`Leveling: found (Target \d+) \(level \d+\) (\d+) yards away`)
	priestPulled    = regexp.MustCompile(`Leveling: pulled (Target \d+) \(level \d+\) from (\d+) yards`)
	priestOurCast   = regexp.MustCompile(`\] \[ \(#1\)\] Casting \{SpellID: (\d+)\}`)
	priestDeathLine = regexp.MustCompile(`Leveling: now dead`)
)

// castCounts is how many times we started casting each spell in the session's log.
func castCounts(logs string) map[string]int {
	casts := map[string]int{}
	for _, line := range strings.Split(logs, "\n") {
		if m := priestOurCast.FindStringSubmatch(line); m != nil {
			casts[m[1]]++
		}
	}
	return casts
}

// TestLevelingSmiteRange: Smite reaches 30 yards, so a rotation that walks up to the mob we found
// until it's 30 yards away and then smites it pulls every mob found further out from 30 yards.
// The rotation names Smite's top rank (10934), and at 10 we cast rank 2 (591), the highest we know.
func TestLevelingSmiteRange(t *testing.T) {
	req := priestLevelingRequest(t, 10, -3, 0, `{"type":"TypeAPL","priorityList":[
		{"action":{"castSpell":{"spellId":{"spellId":10934},"target":{"type":"PullTarget"}}}},
		{"action":{"levelingWalkToPullTarget":{"within":{"const":{"val":"30"}}}}},
		{"action":{"castSpell":{"spellId":{"spellId":10934}}}}
	]}`)
	result := runPriestLeveling(t, req)

	found := map[string]int{}
	far := 0
	for _, line := range strings.Split(result.Logs, "\n") {
		m := priestLogTime.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		if f := priestFound.FindStringSubmatch(line); f != nil {
			found[f[1]], _ = strconv.Atoi(f[2])
		} else if p := priestPulled.FindStringSubmatch(line); p != nil {
			from, _ := strconv.Atoi(p[2])
			if found[p[1]] > 30 {
				far++
				if from != 30 {
					t.Errorf("at %s %s found %d yards away was pulled from %d, want 30", m[1], p[1], found[p[1]], from)
				}
			}
		}
	}
	if far < 3 {
		t.Errorf("%d mobs found beyond 30 yards, want a few", far)
	}
	casts := castCounts(result.Logs)
	if casts["591"] == 0 || casts["10934"] > 0 || casts["585"] > 0 {
		t.Errorf("Smite casts by spell ID %v, want rank 2 (591) only", casts)
	}
	if mobs := result.EncounterMetrics.Leveling.MobsKilled; mobs < 10 {
		t.Errorf("killed %.1f mobs with Smite, want a steady stream", mobs)
	}
}

// TestLevelingWand: with a wand in the ranged slot, Shoot kills mobs on its own after a Smite pull. Flaming Incinerator (5326) is a level 18 wand from the
// leveling gear plan.
func TestLevelingWand(t *testing.T) {
	req := priestLevelingRequest(t, 20, -5, 5326, `{"type":"TypeAPL","priorityList":[
		{"action":{"castSpell":{"spellId":{"spellId":10934},"target":{"type":"PullTarget"}}}},
		{"action":{"levelingWalkToPullTarget":{"within":{"const":{"val":"30"}}}}},
		{"action":{"castSpell":{"spellId":{"spellId":5019}}}}
	]}`)
	result := runPriestLeveling(t, req)

	casts := castCounts(result.Logs)
	if casts["5019"] < 10 {
		t.Errorf("Shoot cast %d times, want the wand to do the killing", casts["5019"])
	}
	if mobs := result.EncounterMetrics.Leveling.MobsKilled; mobs < 10 {
		t.Errorf("killed %.1f mobs with the wand, want a steady stream", mobs)
	}
	if deaths := len(priestDeathLine.FindAllString(result.Logs, -1)); deaths > 2 {
		t.Errorf("died %d times wanding mobs 5 levels below us, want few", deaths)
	}
}
