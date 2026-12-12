package main

import (
	"strings"
	"testing"

	"github.com/wowsims/classic/assets/database"
	"github.com/wowsims/classic/sim"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/priest"
	"google.golang.org/protobuf/encoding/protojson"
)

// TestWithHealer: the lead's rest and pull lines read its health plus the healer's mana, and the
// other lines are left alone.
func TestWithHealer(t *testing.T) {
	rotation := &proto.APLRotation{}
	err := protojson.Unmarshal([]byte(`{"type": "TypeAPL", "priorityList": [
		{"action": {"condition": {"cmp": {"op": "OpLt", "lhs": {"currentHealthPercent": {}}, "rhs": {"const": {"val": "0.4"}}}},
			"levelingRest": {"eat": true}}},
		{"action": {"condition": {"cmp": {"op": "OpGt", "lhs": {"currentHealthPercent": {}}, "rhs": {"const": {"val": "0.4"}}}},
			"castSpell": {"spellId": {"spellId": 11578}, "target": {"type": "PullTarget"}}}},
		{"action": {"condition": {"cmp": {"op": "OpLt", "lhs": {"currentHealthPercent": {}}, "rhs": {"const": {"val": "0.5"}}}},
			"castSpell": {"spellId": {"spellId": 12975}}}},
		{"action": {"condition": {"cmp": {"op": "OpLt", "lhs": {"currentHealthPercent": {"sourceUnit": {"type": "CurrentTarget"}}}, "rhs": {"const": {"val": "0.2"}}}},
			"levelingLookForMob": {}}}
	]}`), rotation)
	if err != nil {
		t.Fatal(err)
	}
	healer := &proto.UnitReference{Type: proto.UnitReference_Player, Index: 1}
	out := withHealer(rotation, healer, 0.5)
	text := func(i int) string { return protojson.Format(out.PriorityList[i].Action.Condition) }
	for _, i := range []int{0, 1} {
		if !strings.Contains(text(i), "currentManaPercent") || !strings.Contains(text(i), `"0.5"`) {
			t.Errorf("line %d doesn't count the healer's mana: %s", i, text(i))
		}
	}
	if strings.Contains(text(2), "currentManaPercent") {
		t.Errorf("Last Stand's line changed: %s", text(2))
	}
	if strings.Contains(text(3), "currentManaPercent") {
		t.Errorf("the target's health changed: %s", text(3))
	}
	if strings.Contains(protojson.Format(rotation), "currentManaPercent") {
		t.Errorf("withHealer changed its input")
	}
}

// TestDuoRequest: a config with a partner makes a session of both, the warrior leading as the
// raid's tank with the warrior's leveling options, both at the level with their own talents.
func TestDuoRequest(t *testing.T) {
	exampleRequest(t, "undead_priest_leveling_duo")
	sim.RegisterAll()
	req, partner, worth, err := readPlanRequests("configs/undead_priest_leveling_duo.json")
	if err != nil {
		t.Fatal(err)
	}
	if partner == nil || worth != defaultHealerWorth {
		t.Fatalf("partner %v, healer worth %v", partner != nil, worth)
	}
	db := database.Load()
	p, err := newPlanner(req, db)
	if err != nil {
		t.Fatal(err)
	}
	if p.partner, err = newPlanner(partner, db); err != nil {
		t.Fatal(err)
	}
	p.healerWorth = worth
	request := p.request(levelJob{level: 30, talents: planTalentsAt(p.plan, 30, p.shape)}, 20, 1)
	players := request.Raid.Parties[0].Players
	if len(players) != 2 || players[0].Class != proto.Class_ClassWarrior || players[1].Class != proto.Class_ClassPriest {
		t.Fatalf("want the warrior then the priest, got %d players", len(players))
	}
	if players[0].Level != 30 || players[1].Level != 30 || players[1].TalentsString != planTalentsAt(p.plan, 30, p.shape) ||
		players[0].TalentsString != planTalentsAt(p.partner.plan, 30, p.partner.shape) {
		t.Errorf("levels %d and %d, talents %q and %q", players[0].Level, players[1].Level, players[0].TalentsString, players[1].TalentsString)
	}
	if request.Encounter.GetLeveling().GetRecoveryFromLevel() != 20 {
		t.Errorf("the session doesn't have the warrior's leveling options")
	}
	res := core.RunRaidSim(request)
	if res.Error != nil {
		t.Fatal(res.Error.Message)
	}
	m := res.EncounterMetrics.GetLeveling()
	if m.GetFollower() == nil || m.Follower.Xp <= 0 || m.Xp <= 0 {
		t.Fatalf("no follower XP: %v", m)
	}
}

// TestSpellUses: the follower's casts, healing and mana by spell and rank, Prayer of Mending's heal
// by the rank in its tag, and the report's columns put the ranks of a heal together.
func TestSpellUses(t *testing.T) {
	heal3 := priest.HealRanks[3].SpellID()
	player := &proto.UnitMetrics{
		Actions: []*proto.ActionMetrics{
			{Id: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: heal3}}, Targets: []*proto.TargetedActionMetrics{{Casts: 20, Healing: 4000, Overhealing: 1000}}},
			{Id: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: priest.PrayerOfMendingHealID}, Tag: 2}, Targets: []*proto.TargetedActionMetrics{{Healing: 600}}},
			{Id: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: priest.SmiteSpellId[6]}}, Targets: []*proto.TargetedActionMetrics{{Casts: 40, Damage: 8000}}},
		},
		Resources: []*proto.ResourceMetrics{
			{Id: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: heal3}}, Type: proto.ResourceType_ResourceTypeMana, Gain: -5100},
			{Id: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: 1}}, Type: proto.ResourceType_ResourceTypeMana, Gain: 300},
		},
	}
	uses := spellUses(player, 10)
	if u := uses["Heal 3"]; u == nil || u.casts != 2 || u.healing != 400 || u.overhealing != 100 || u.mana != 510 {
		t.Errorf("Heal 3: %+v", u)
	}
	if u := uses["Prayer of Mending 2"]; u == nil || u.healing != 60 {
		t.Errorf("Prayer of Mending 2: %+v", u)
	}
	if u := uses["Smite 6"]; u == nil || u.casts != 4 || u.damage != 800 {
		t.Errorf("Smite 6: %+v", u)
	}
	if !isHeal("Heal 3") || isHeal("Smite 6") || family("Power Word: Shield 10") != "Power Word: Shield" || family("Shoot") != "Shoot" {
		t.Error("isHeal or family")
	}
	cell := rankCell(map[string]spellRow{"Heal 3": {CastsPerHour: 2}, "Heal 4": {CastsPerHour: 1}, "Greater Heal 1": {CastsPerHour: 5}}, "Heal", true)
	if cell != "4: 1.0, 3: 2.0" {
		t.Errorf("Heal's cell %q", cell)
	}
}
