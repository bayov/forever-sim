package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/wowsims/classic/sim/core/proto"
	goproto "google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// A duo plan (docs/duo_leveling_design.md, phase 2): a config names its partner's config, and
// each level plays both plans in one leveling session. The tank (the warrior) leads and the other
// follows and heals it.
//
// Only the requests and -hours know about the partner. The search, the training and the weights
// stay single.

// defaultHealerWorth is how much of the lead's health a full healer's mana counts for in the
// lead's "With healer" rotation (withHealer). Hand-set: a fresh priest is worth half a health bar.
const defaultHealerWorth = 0.5

// duoConfig is what a config file says about its partner.
type duoConfig struct {
	Partner     string   `json:"partner"`
	HealerWorth *float64 `json:"healerWorth"`
}

// readPlanRequests reads a request or a config, and the request of the config's partner when it
// names one.
func readPlanRequests(path string) (req, partner *proto.LevelingPlanSearchRequest, worth float64, err error) {
	req, err = readPlanRequest(path)
	if err != nil {
		return nil, nil, 0, err
	}
	worth = defaultHealerWorth
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, 0, err
	}
	var duo duoConfig
	if err := json.NewDecoder(bytes.NewReader(data)).Decode(&duo); err != nil || duo.Partner == "" {
		return req, nil, worth, nil
	}
	if duo.HealerWorth != nil {
		worth = *duo.HealerWorth
	}
	partnerPath := duo.Partner
	if !filepath.IsAbs(partnerPath) {
		partnerPath = filepath.Join(filepath.Dir(path), partnerPath)
	}
	partner, err = requestFromConfig(partnerPath)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("partner: %w", err)
	}
	return req, partner, worth, nil
}

// isTank is whether the player plays a tank spec, which leads a duo.
func isTank(player *proto.Player) bool {
	m := player.ProtoReflect()
	field := m.WhichOneof(m.Descriptor().Oneofs().ByName("spec"))
	return field != nil && len(field.Name()) > 4 && field.Name()[:4] == "tank"
}

// isHealer is whether the player plays a healing spec.
func isHealer(player *proto.Player) bool {
	m := player.ProtoReflect()
	field := m.WhichOneof(m.Descriptor().Oneofs().ByName("spec"))
	return field != nil && len(field.Name()) > 7 && field.Name()[:7] == "healing"
}

// mainIsFollower is whether the plan's own player follows its partner: the partner tanks and we
// don't.
func (p *planner) mainIsFollower() bool {
	if p.partner == nil {
		return false
	}
	mine := p.req.Base.GetRaid().GetParties()[0].GetPlayers()[0]
	theirs := p.partner.req.Base.GetRaid().GetParties()[0].GetPlayers()[0]
	return isTank(theirs) && !isTank(mine)
}

// addPartner puts the partner's player at this level in the request's party: the lead first,
// as the raid's tank, and the follower second. The session takes the lead's leveling options,
// with the duo's own options (rest sync, the lead's death, the stand-up health) from our config
// when it sets them.
func (p *planner) addPartner(request *proto.RaidSimRequest, level, iterations int32, seed int64) {
	partner := p.partner.request(levelJob{level: level, talents: planTalentsAt(p.partner.plan, level, p.partner.shape)}, iterations, seed)
	mine := request.Raid.Parties[0].Players[0]
	theirs := partner.Raid.Parties[0].Players[0]
	lead, follower := mine, theirs
	if p.mainIsFollower() {
		lead, follower = theirs, mine
		ours := request.Encounter.GetLeveling()
		request.Encounter = partner.Encounter
		if leveling := request.Encounter.GetLeveling(); leveling != nil && ours != nil {
			if ours.RestSync != 0 {
				leveling.RestSync = ours.RestSync
			}
			if ours.LeadDeath != 0 {
				leveling.LeadDeath = ours.LeadDeath
			}
			if ours.FollowerStandUpHealth != 0 {
				leveling.FollowerStandUpHealth = ours.FollowerStandUpHealth
			}
		}
	}
	request.Raid.Parties[0].Players = []*proto.Player{lead, follower}
	request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
	if isHealer(follower) && lead.Rotation != nil {
		lead.Rotation = withHealer(lead.Rotation, &proto.UnitReference{Type: proto.UnitReference_Player, Index: 1}, p.healerWorth)
	}
}

// withHealer is the lead's "With healer" rotation: its own rotation, but where its rest, bandage
// and pull lines look at its own health, they look at its health plus healerWorth times the
// healer's mana share.
//
// So with a fresh priest behind it the warrior pulls and chain pulls as if it had half a health
// bar more, and it eats only once the priest runs dry. Its defensive cooldowns (Last Stand, Shield
// Wall) and everything else stay as they are, because they keep it alive in the fight it's in.
func withHealer(rotation *proto.APLRotation, healer *proto.UnitReference, worth float64) *proto.APLRotation {
	out := goproto.Clone(rotation).(*proto.APLRotation)
	if worth == 0 {
		return out
	}
	for _, item := range out.PriorityList {
		action := item.GetAction()
		if action.GetCondition() == nil || !restOrPull(action) {
			continue
		}
		rewriteValues(action.Condition.ProtoReflect(), func(v *proto.APLValue) bool {
			own := v.GetCurrentHealthPercent()
			if own == nil || !isSelf(own.SourceUnit) {
				return false
			}
			v.Value = &proto.APLValue_Math{Math: &proto.APLValueMath{
				Op:  proto.APLValueMath_OpAdd,
				Lhs: &proto.APLValue{Value: &proto.APLValue_CurrentHealthPercent{CurrentHealthPercent: own}},
				Rhs: &proto.APLValue{Value: &proto.APLValue_Math{Math: &proto.APLValueMath{
					Op:  proto.APLValueMath_OpMul,
					Lhs: &proto.APLValue{Value: &proto.APLValue_CurrentManaPercent{CurrentManaPercent: &proto.APLValueCurrentManaPercent{SourceUnit: healer}}},
					Rhs: &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: strconv.FormatFloat(worth, 'f', -1, 64)}}},
				}}},
			}}
			return true
		})
		if item.Notes != "" {
			item.Notes += " (With healer: our health counts the priest's mana.)"
		}
	}
	return out
}

// restOrPull is whether the line rests, bandages, looks for a mob or pulls one.
func restOrPull(action *proto.APLAction) bool {
	switch a := action.Action.(type) {
	case *proto.APLAction_LevelingRest, *proto.APLAction_LevelingBandage, *proto.APLAction_LevelingWalkToPullTarget,
		*proto.APLAction_LevelingLookForMob:
		return true
	case *proto.APLAction_CastSpell:
		return a.CastSpell.GetTarget().GetType() == proto.UnitReference_PullTarget
	}
	return false
}

func isSelf(unit *proto.UnitReference) bool {
	return unit == nil || unit.Type == proto.UnitReference_Unknown || unit.Type == proto.UnitReference_Self
}

// rewriteValues calls f on every APLValue in the message, and goes on into the ones f leaves.
func rewriteValues(m protoreflect.Message, f func(*proto.APLValue) bool) {
	visit := func(m protoreflect.Message) {
		if v, ok := m.Interface().(*proto.APLValue); ok && f(v) {
			return
		}
		rewriteValues(m, f)
	}
	m.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		switch {
		case fd.IsMap() || fd.Message() == nil:
		case fd.IsList():
			for i := 0; i < v.List().Len(); i++ {
				visit(v.List().Get(i).Message())
			}
		default:
			visit(v.Message())
		}
		return true
	})
}

// duoSim is what a duo's sim adds to its hoursSim: the follower's own metrics, and each one's
// damage a session.
type duoSim struct {
	follower                   *proto.LevelingMetrics
	leadDamage, followerDamage float64
	// What the follower did with each spell a session (duo_report.go).
	spells map[string]*spellUse
}

func duoSimOf(res *proto.RaidSimResult, sessions int32) *duoSim {
	m := res.EncounterMetrics.GetLeveling()
	out := &duoSim{follower: m.GetFollower()}
	if out.follower == nil {
		out.follower = &proto.LevelingMetrics{}
	}
	session := m.Xp / m.XpPerHour * 3600
	if players := res.GetRaidMetrics().GetParties()[0].GetPlayers(); len(players) >= 2 {
		out.leadDamage = players[0].GetDps().GetAvg() * session
		out.followerDamage = players[1].GetDps().GetAvg() * session
		out.spells = spellUses(players[1], float64(sessions))
	}
	return out
}

// duoRow is a duo's level or band: the follower's deaths, its drinking and healing, how much of
// the killing it did, and the lead's eating and waiting.
type duoRow struct {
	FollowerDeaths float64 `json:"followerDeaths"`
	// Parts of the time, of 1.
	FollowerDrinkShare float64 `json:"followerDrinkShare"`
	LeadEatShare       float64 `json:"leadEatShare"`
	LeadWaitShare      float64 `json:"leadWaitShare"`
	FollowerDrinks     float64 `json:"followerDrinks"`
	LeadFood           float64 `json:"leadFood"`
	// The follower's healing an hour (overhealing included, shields not), the part of it that
	// overhealed, and its mana spent an hour.
	HealingPerHour   float64 `json:"healingPerHour"`
	OverhealShare    float64 `json:"overhealShare"`
	ManaSpentPerHour float64 `json:"manaSpentPerHour"`
	// The follower's damage an hour, and its part of the duo's damage.
	FollowerDamagePerHour float64 `json:"followerDamagePerHour"`
	FollowerDamageShare   float64 `json:"followerDamageShare"`
	// Mobs an hour on which the follower's threat passed 130% of the lead's.
	ThreatPassesPerHour float64 `json:"threatPassesPerHour"`
	// Where the follower's mana came from, an hour, and the part of its mana spent on heals.
	Mana          manaSources `json:"mana"`
	HealManaShare float64     `json:"healManaShare"`
	// The follower's effective healing an hour (less overhealing, shields included), and its part
	// of the follower's output (that healing and its damage).
	EffectiveHealingPerHour float64 `json:"effectiveHealingPerHour"`
	HealingOutputShare      float64 `json:"healingOutputShare"`
	// The follower's spells by name and rank, like "Heal 3".
	Spells map[string]spellRow `json:"spells,omitempty"`
}

// manaSources is the follower's mana an hour: regen inside the five-second rule (MP5 and
// Meditation's share of Spirit), regen outside it, drinks, Thrill of Adventure, and the rest.
type manaSources struct {
	RegenCasting    float64 `json:"regenCasting"`
	RegenNotCasting float64 `json:"regenNotCasting"`
	Drinks          float64 `json:"drinks"`
	Thrill          float64 `json:"thrill"`
	Other           float64 `json:"other"`
}

type duoTotals struct {
	sums                      duoRow
	healing, overheal         float64
	leadDamage, followerDmg   float64
	drinking, eating, waiting float64
	mana, passes              float64
	sources                   manaSources
	spells                    map[string]*spellUse
	any                       bool
}

// add takes a level's sim, played for sessions sessions, on one of seeds gear seeds.
func (t *duoTotals) add(s hoursSim, sessions, seeds float64) {
	t.any = true
	f, lead := s.duo.follower, s.metrics
	t.sums.FollowerDeaths += f.Deaths * sessions / seeds
	t.sums.FollowerDrinks += f.Drinks * sessions / seeds
	t.sums.LeadFood += lead.Food * sessions / seeds
	t.drinking += f.SecondsDrinking / s.session * s.hours
	t.eating += lead.SecondsEating / s.session * s.hours
	t.waiting += lead.SecondsWaited / s.session * s.hours
	t.healing += f.Healing * sessions
	t.overheal += f.Overhealing * sessions
	t.mana += f.ManaSpent * sessions
	t.passes += f.ThreatPasses * sessions
	t.leadDamage += s.duo.leadDamage * sessions
	t.followerDmg += s.duo.followerDamage * sessions
	t.sources.RegenCasting += f.ManaRegenCasting * sessions
	t.sources.RegenNotCasting += f.ManaRegenNotCasting * sessions
	t.sources.Drinks += f.ManaFromDrinks * sessions
	t.sources.Thrill += f.ManaFromThrill * sessions
	t.sources.Other += f.ManaOther * sessions
	if t.spells == nil {
		t.spells = map[string]*spellUse{}
	}
	for name, u := range s.duo.spells {
		sum := t.spells[name]
		if sum == nil {
			sum = &spellUse{}
			t.spells[name] = sum
		}
		sum.casts += u.casts * sessions
		sum.healing += u.healing * sessions
		sum.overhealing += u.overhealing * sessions
		sum.shielding += u.shielding * sessions
		sum.damage += u.damage * sessions
		sum.mana += u.mana * sessions
	}
}

// row is the band's, over total hours (all gear seeds).
func (t *duoTotals) row(total float64) *duoRow {
	if !t.any {
		return nil
	}
	out := t.sums
	out.FollowerDrinkShare, out.LeadEatShare, out.LeadWaitShare = t.drinking/total, t.eating/total, t.waiting/total
	out.HealingPerHour, out.ManaSpentPerHour, out.ThreatPassesPerHour = t.healing/total, t.mana/total, t.passes/total
	if t.healing > 0 {
		// The session books healing whole, overhealing included.
		out.OverhealShare = t.overheal / t.healing
	}
	out.FollowerDamagePerHour = t.followerDmg / total
	if t.leadDamage+t.followerDmg > 0 {
		out.FollowerDamageShare = t.followerDmg / (t.leadDamage + t.followerDmg)
	}
	out.Mana = manaSources{t.sources.RegenCasting / total, t.sources.RegenNotCasting / total, t.sources.Drinks / total,
		t.sources.Thrill / total, t.sources.Other / total}
	out.Spells = map[string]spellRow{}
	healMana, allMana, effective := 0.0, 0.0, 0.0
	for name, u := range t.spells {
		row := spellRow{CastsPerHour: u.casts / total, ManaPerHour: u.mana / total, DamagePerHour: u.damage / total,
			HealingPerHour: (u.healing - u.overhealing + u.shielding) / total}
		if row.CastsPerHour == 0 && row.DamagePerHour == 0 && row.HealingPerHour == 0 {
			continue
		}
		out.Spells[name] = row
		allMana += u.mana
		if isHeal(name) {
			healMana += u.mana
			effective += u.healing - u.overhealing + u.shielding
		}
	}
	if allMana > 0 {
		out.HealManaShare = healMana / allMana
	}
	out.EffectiveHealingPerHour = effective / total
	if effective+t.followerDmg > 0 {
		out.HealingOutputShare = effective / (effective + t.followerDmg)
	}
	return &out
}
