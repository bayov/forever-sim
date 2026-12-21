//go:build with_db

package sim

// A leveling duo (docs/duo_leveling_design.md, phase 1, sim/core/leveling_duo.go): the level 30
// Protection warrior of the Prot plan (tools/levelingplan/configs/undead_warrior_leveling_prot.json)
// grinds, and the level 30 Holy priest of the Holy plan follows it with the tank healer rotation
// (ui/healing_priest/apls/holy_tank_healer.apl.json). testdata/leveling_duo_30.json is both plans'
// level 30 requests (levelingplan -level-requests) put together. Needs the item database: go test
// -tags with_db.

import (
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"google.golang.org/protobuf/encoding/protojson"
)

func duoRequest(t *testing.T, edit func(req *proto.RaidSimRequest)) *proto.RaidSimRequest {
	t.Helper()
	data, err := os.ReadFile("testdata/leveling_duo_30.json")
	if err != nil {
		t.Fatal(err)
	}
	req := &proto.RaidSimRequest{}
	if err := protojson.Unmarshal(data, req); err != nil {
		t.Fatal(err)
	}
	if edit != nil {
		edit(req)
	}
	return req
}

func duoPriest(req *proto.RaidSimRequest) *proto.Player {
	return req.Raid.Parties[0].Players[1]
}

// solo takes the priest out, so the warrior grinds alone.
func solo(req *proto.RaidSimRequest) {
	req.Raid.Parties[0].Players = req.Raid.Parties[0].Players[:1]
}

// soloBuffed is the warrior alone with the buffs a priest in its party gives (Priest.AddRaidBuffs).
func soloBuffed(req *proto.RaidSimRequest) {
	solo(req)
	req.Raid.Buffs = &proto.RaidBuffs{PowerWordFortitude: proto.TristateEffect_TristateEffectRegular, DivineSpirit: true, ShadowProtection: true}
}

// quietPriest is a priest that never casts.
func quietPriest(req *proto.RaidSimRequest) {
	duoPriest(req).Rotation = &proto.APLRotation{}
}

// priestDrinks has the priest heal more and drink to full between pulls once its mana is under 90%, with the
// warrior pulling one mob at a time out in the open. In its camps (camp_mobs), and looking for the
// next mob while it fights (Look For Mob), the Prot plan's warrior is hardly ever out of combat, and
// the priest never gets to drink.
func priestDrinks(req *proto.RaidSimRequest) {
	req.Encounter.Leveling.CampMobs = 0
	warrior := req.Raid.Parties[0].Players[0].Rotation
	var kept []*proto.APLListItem
	for _, item := range warrior.PriorityList {
		if item.GetAction().GetLevelingLookForMob() == nil {
			kept = append(kept, item)
		}
	}
	warrior.PriorityList = kept
	rest := &proto.APLListItem{Action: &proto.APLAction{
		Condition: &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{
			Op:  proto.APLValueCompare_OpLt,
			Lhs: &proto.APLValue{Value: &proto.APLValue_CurrentManaPercent{CurrentManaPercent: &proto.APLValueCurrentManaPercent{}}},
			Rhs: &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: "0.9"}}},
		}}},
		Action: &proto.APLAction_LevelingRest{LevelingRest: &proto.APLActionLevelingRest{
			Drink:     true,
			ManaUntil: &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: "1"}}},
		}},
	}}
	// Heal, its top rank at our level, on the warrior all through each fight, overhealing or not,
	// so the priest runs low. The tank healer rotation alone barely spends mana at level 30: it only
	// has Renew, Flash Heal under 50% and heals the priest doesn't know yet.
	tank := &proto.UnitReference{Type: proto.UnitReference_Tank}
	heal := &proto.APLListItem{Action: &proto.APLAction{
		Condition: &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{
			Op:  proto.APLValueCompare_OpGe,
			Lhs: &proto.APLValue{Value: &proto.APLValue_LevelingMobsOnUs{LevelingMobsOnUs: &proto.APLValueLevelingMobsOnUs{}}},
			Rhs: &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: "1"}}},
		}}},
		Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{SpellId: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: 6064}}, Target: tank}},
	}}
	rot := duoPriest(req).Rotation
	rot.PriorityList = append([]*proto.APLListItem{rest, heal}, rot.PriorityList...)
}

func runDuo(t *testing.T, req *proto.RaidSimRequest) *proto.LevelingMetrics {
	t.Helper()
	result := core.RunRaidSim(req)
	if result.Error != nil {
		t.Fatal(result.Error.Message)
	}
	return result.EncounterMetrics.Leveling
}

func closeTo(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol*max(1, math.Abs(a), math.Abs(b))
}

// TestLevelingDuoQuietPriest: a priest that never casts, with the warrior pulling whatever it does,
// changes nothing for the warrior but its buffs, and halves its XP. The two halves add up to the solo
// XP.
//
// The sessions aren't the same event for event: the priest's own events make the warrior's rotation
// look at other moments (apl_idle.go), and its walks go a little differently. So we compare 300
// sessions within 3 standard errors.
func TestLevelingDuoQuietPriest(t *testing.T) {
	many := func(req *proto.RaidSimRequest) { req.SimOptions.Iterations = 300 }
	alone := runDuo(t, duoRequest(t, func(req *proto.RaidSimRequest) { soloBuffed(req); many(req) }))
	duo := runDuo(t, duoRequest(t, func(req *proto.RaidSimRequest) {
		quietPriest(req)
		many(req)
		req.Encounter.Leveling.RestSync = proto.LevelingRestSync_RestSyncPullWhileDrinking
	}))
	if duo.Follower == nil {
		t.Fatal("no follower metrics")
	}
	se := math.Sqrt(alone.MobsKilledStdev*alone.MobsKilledStdev+duo.MobsKilledStdev*duo.MobsKilledStdev) / math.Sqrt(300)
	if math.Abs(duo.MobsKilled-alone.MobsKilled) > 3*se {
		t.Errorf("duo kills %.2f, alone %.2f (standard error %.2f)", duo.MobsKilled, alone.MobsKilled, se)
	}
	if !closeTo(duo.Xp, duo.Follower.Xp, 1e-9) || !closeTo((duo.Xp+duo.Follower.Xp)/duo.MobsKilled, alone.Xp/alone.MobsKilled, 0.005) {
		t.Errorf("XP %.1f + %.1f for %.2f kills, alone %.1f for %.2f", duo.Xp, duo.Follower.Xp, duo.MobsKilled, alone.Xp, alone.MobsKilled)
	}
	if duo.Follower.Healing != 0 || duo.Follower.ManaSpent != 0 || duo.Follower.Drinks != 0 {
		t.Errorf("a quiet priest healed %.0f, spent %.0f mana and drank %.1f", duo.Follower.Healing, duo.Follower.ManaSpent, duo.Follower.Drinks)
	}
}

// TestLevelingDuoHeals: the priest's heals land on the warrior, it pays for them in mana and drinks
// it back, and every point of mana it gains is booked to a source.
func TestLevelingDuoHeals(t *testing.T) {
	alone := runDuo(t, duoRequest(t, func(req *proto.RaidSimRequest) {
		priestDrinks(req)
		soloBuffed(req)
	}))
	duo := runDuo(t, duoRequest(t, priestDrinks))
	f := duo.Follower
	if f.Healing <= 0 || f.ManaSpent <= 0 || f.Drinks <= 0 || f.ManaFromDrinks <= 0 {
		t.Fatalf("priest healed %.0f, spent %.0f mana, drank %.1f for %.0f", f.Healing, f.ManaSpent, f.Drinks, f.ManaFromDrinks)
	}
	gained := f.ManaRegenCasting + f.ManaRegenNotCasting + f.ManaFromDrinks + f.ManaFromThrill + f.ManaOther
	// The other gain is Holy talents' refunds (Litany, 1317006).
	if f.ManaOther < 0 || f.ManaOther > 0.05*gained || f.ManaRegenNotCasting <= 0 || f.ManaFromThrill <= 0 {
		t.Errorf("mana gained: %.0f casting, %.0f not casting, %.0f drinks, %.0f Thrill, %.0f other",
			f.ManaRegenCasting, f.ManaRegenNotCasting, f.ManaFromDrinks, f.ManaFromThrill, f.ManaOther)
	}
	// The mana balances: spent is gained less the change of the bar, at most the priest's 1607 mana.
	if math.Abs(f.ManaSpent-gained) > 1607 {
		t.Errorf("spent %.0f mana, gained %.0f", f.ManaSpent, gained)
	}
	if f.Overhealing < 0 || f.Overhealing > f.Healing {
		t.Errorf("overhealing %.0f of %.0f", f.Overhealing, f.Healing)
	}
	if !closeTo(duo.Xp, f.Xp, 1e-9) {
		t.Errorf("XP %.1f and %.1f, want half each", duo.Xp, f.Xp)
	}
	if duo.Deaths > alone.Deaths || duo.SecondsResting > alone.SecondsResting {
		t.Errorf("with a healer %.2f deaths and %.0f sec resting, alone %.2f and %.0f",
			duo.Deaths, duo.SecondsResting, alone.Deaths, alone.SecondsResting)
	}
	t.Logf("alone %.1f kills, %.0f XP an hour, %.2f deaths; duo %.1f kills, %.0f XP an hour each, %.2f deaths, "+
		"%.0f sec waited, priest %.1f drinks, %.0f sec drinking, %.0f%% overheal, %.1f threat passes",
		alone.MobsKilled, alone.XpPerHour, alone.Deaths, duo.MobsKilled, duo.XpPerHour, duo.Deaths,
		duo.SecondsWaited, f.Drinks, f.SecondsDrinking, 100*f.Overhealing/f.Healing, f.ThreatPasses)
}

// TestLevelingDuoRestSync: waiting, the warrior waits on the priest's drinks; pulling while it
// drinks, it never does; eating too, it eats while it waits.
func TestLevelingDuoRestSync(t *testing.T) {
	sync := func(mode proto.LevelingRestSync) *proto.LevelingMetrics {
		return runDuo(t, duoRequest(t, func(req *proto.RaidSimRequest) {
			priestDrinks(req)
			req.Encounter.Leveling.RestSync = mode
		}))
	}
	wait := sync(proto.LevelingRestSync_RestSyncWait)
	pull := sync(proto.LevelingRestSync_RestSyncPullWhileDrinking)
	eat := sync(proto.LevelingRestSync_RestSyncEatToo)
	if wait.SecondsWaited <= 0 || pull.SecondsWaited != 0 {
		t.Errorf("waited %.0f sec waiting and %.0f pulling while the priest drinks", wait.SecondsWaited, pull.SecondsWaited)
	}
	if eat.SecondsEating <= wait.SecondsEating {
		t.Errorf("ate %.0f sec eating too and %.0f waiting", eat.SecondsEating, wait.SecondsEating)
	}
	for _, m := range []*proto.LevelingMetrics{wait, pull, eat} {
		t.Logf("%.1f kills, %.0f sec waited, warrior %.0f sec eating, priest %.0f sec drinking, %.2f deaths",
			m.MobsKilled, m.SecondsWaited, m.SecondsEating, m.Follower.SecondsDrinking, m.Deaths)
	}
}

// TestLevelingDuoDeaths: mobs 3 levels up kill a warrior whose priest doesn't heal. In a wipe the
// priest dies each time too and both make the corpse run. With Resurrect the priest lives, pays for
// Resurrection and has the warrior up long before a corpse run would.
func TestLevelingDuoDeaths(t *testing.T) {
	deadly := func(death proto.LevelingLeadDeath) *proto.LevelingMetrics {
		return runDuo(t, duoRequest(t, func(req *proto.RaidSimRequest) {
			quietPriest(req)
			// Not Undead: Touch of the Grave's drain heals the warrior.
			req.Raid.Parties[0].Players[0].Race = proto.Race_RaceHuman
			req.Encounter.Leveling.MobLevelOffset = 3
			req.Encounter.Leveling.LeadDeath = death
		}))
	}
	wipe := deadly(proto.LevelingLeadDeath_LeadDeathWipe)
	res := deadly(proto.LevelingLeadDeath_LeadDeathResurrect)
	if wipe.Deaths <= 0 || res.Deaths <= 0 {
		t.Fatalf("the warrior died %.2f and %.2f times", wipe.Deaths, res.Deaths)
	}
	if !closeTo(wipe.Follower.Deaths, wipe.Deaths, 1e-9) || !closeTo(wipe.Follower.SecondsDead, wipe.SecondsDead, 0.01) {
		t.Errorf("wipe: priest died %.2f times for %.0f sec, warrior %.2f for %.0f",
			wipe.Follower.Deaths, wipe.Follower.SecondsDead, wipe.Deaths, wipe.SecondsDead)
	}
	if res.Follower.Deaths != 0 || res.Follower.ManaSpent <= 0 {
		t.Errorf("resurrect: priest died %.2f times and spent %.0f mana", res.Follower.Deaths, res.Follower.ManaSpent)
	}
	// 5 sec to get away and a 10 sec cast, against the 180 sec corpse run.
	if perDeath := res.SecondsDead / res.Deaths; perDeath < 15 || perDeath > 60 {
		t.Errorf("resurrect: %.0f sec dead a death", perDeath)
	}
}

var (
	duoLogTime = regexp.MustCompile(`^\[(-?[0-9.]+)\] \[([^\]]*)\] (.*)$`)
)

// TestLevelingDuoDrinking: in the log, the priest never sits down while it's in combat, and casts
// nothing while it sits. The warrior pulls while it drinks, and with follower_stand_up_health at 99%
// the priest stands up to heal it at its first hit.
func TestLevelingDuoDrinking(t *testing.T) {
	for _, standUp := range []float64{0.5, 0.99} {
		duoDrinking(t, standUp)
	}
}

func duoDrinking(t *testing.T, standUp float64) {
	req := duoRequest(t, func(req *proto.RaidSimRequest) {
		priestDrinks(req)
		req.Encounter.Leveling.FollowerStandUpHealth = standUp
		req.Encounter.Leveling.RestSync = proto.LevelingRestSync_RestSyncPullWhileDrinking
		req.SimOptions.Iterations = 1
		req.SimOptions.Debug = true
	})
	result := core.RunRaidSim(req)
	if result.Error != nil {
		t.Fatal(result.Error.Message)
	}
	priest := duoPriestLabel(t, result.Logs)
	inCombat, sitting := false, false
	sits, combats, standsInFight := 0, 0, 0
	for _, line := range strings.Split(result.Logs, "\n") {
		m := duoLogTime.FindStringSubmatch(line)
		if m == nil || m[2] != priest {
			continue
		}
		at, _ := strconv.ParseFloat(m[1], 64)
		switch msg := m[3]; {
		case msg == "Leveling: in combat":
			inCombat = true
			combats++
		case msg == "Leveling: out of combat":
			inCombat = false
		case strings.HasPrefix(msg, "Leveling: sitting down"):
			if inCombat {
				t.Errorf("%.2f: sat down in combat", at)
			}
			sitting = true
			sits++
		case strings.HasPrefix(msg, "Leveling: standing up"):
			sitting = false
		case strings.HasPrefix(msg, "Leveling: ") && strings.Contains(msg, "% health"):
			standsInFight++
		case strings.HasPrefix(msg, "Casting "):
			if sitting {
				t.Errorf("%.2f: cast while sitting: %s", at, msg)
			}
		}
	}
	if sits == 0 || combats == 0 || (standUp > 0.9) != (standsInFight > 0) {
		t.Errorf("standing up under %.0f%%: the priest sat down %d times, stood up for the warrior %d times and was in combat %d times",
			100*standUp, sits, standsInFight, combats)
	}
	t.Logf("standing up under %.0f%%: priest sat %d times, stood up for the warrior %d times, in combat %d times",
		100*standUp, sits, standsInFight, combats)
}

// duoPriestLabel is the priest's label in the log: the one that drinks.
func duoPriestLabel(t *testing.T, logs string) string {
	t.Helper()
	for _, line := range strings.Split(logs, "\n") {
		if m := duoLogTime.FindStringSubmatch(line); m != nil && strings.HasPrefix(m[3], "Leveling: sitting down (eat: false, drink: true)") {
			return m[2]
		}
	}
	t.Fatal("no one drank")
	return ""
}

// TestLevelingDuoLevels: the two must be one level.
func TestLevelingDuoLevels(t *testing.T) {
	result := core.RunRaidSim(duoRequest(t, func(req *proto.RaidSimRequest) { duoPriest(req).Level = 29 }))
	if result.Error == nil || !strings.Contains(result.Error.Message, "one level") {
		t.Errorf("a level 29 priest with a level 30 warrior: %v", result.Error)
	}
}

// TestLevelingDuoChannelCutShort: a Penance cut short by its target's death doesn't leave the
// priest idle. Its last tick, which would wake the rotation, never comes, so before
// killTarget woke it, a kill in the channel's last half second stopped the priest for good and
// the warrior waited on it for the rest of the session.
func TestLevelingDuoChannelCutShort(t *testing.T) {
	req := duoRequest(t, func(req *proto.RaidSimRequest) {
		req.SimOptions.Iterations = 40
		priest := duoPriest(req)
		priest.TalentsString = "005005031330011531"
		penance := &proto.APLListItem{Action: &proto.APLAction{
			Condition: &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{
				Op:  proto.APLValueCompare_OpGe,
				Lhs: &proto.APLValue{Value: &proto.APLValue_LevelingMobsOnUs{LevelingMobsOnUs: &proto.APLValueLevelingMobsOnUs{}}},
				Rhs: &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: "1"}}},
			}}},
			Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{SpellId: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: 402174}}}},
		}}
		priest.Rotation.PriorityList = append([]*proto.APLListItem{penance}, priest.Rotation.PriorityList...)
	})
	m := runDuo(t, req)
	if m.Follower.ManaSpent == 0 {
		t.Fatal("the priest spent no mana, so it never cast Penance")
	}
	if m.SecondsWaited > 60 {
		t.Errorf("the warrior waited %.0f sec a session on the priest", m.SecondsWaited)
	}
	t.Logf("waited %.1f sec, %.1f kills a session", m.SecondsWaited, m.MobsKilled)
}
