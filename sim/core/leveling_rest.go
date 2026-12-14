package core

import (
	"time"

	"github.com/wowsims/classic/sim/core/proto"
)

// Out of combat between pulls in a leveling session (leveling.go): resting and bandaging.
//
// When the last mob dies we're ready: the rotation can sit down to eat, drink or just rest
// (Rest (Leveling)), bandage (Bandage (Leveling)), heal or buff. Once it isn't casting and the
// global cooldown is up, we go on to the next pull. It can also rest while we search, or with
// a mob found and not pulled yet. Only the rotation rests: a rotation with no Rest or Bandage
// line gets default ones in front of its own (levelingDefaultRests).
//
// While we sit or bandage the rotation does nothing: anything else would stand us up. The food,
// water and the sitting itself are each player's own (restSeat, rest_seat.go).

// ready: out of combat, deciding. We search once the rotation has looked with its global
// cooldown up and found nothing to do (onRotationIdle), or after levelingReadyAtMost.
func (s *levelingSession) ready(sim *Simulation) {
	s.setState(sim, levelingReady)
	s.move(sim, goalNone, Vec2{}, 0, nil)
	if f := s.follower; f != nil {
		// We're out of combat, and so is the follower. It looks again before we go on.
		f.leaveCombat(sim)
		f.looked = false
	}
	s.after(sim, &s.next, levelingReadyAtMost, s.leaveReady)
}

// A rotation that keeps acting out of combat still searches after this.
const levelingReadyAtMost = 10 * time.Second

// onRotationIdle: the rotation looked and did nothing. Ready, we go on to the next pull.
func (s *levelingSession) onRotationIdle(sim *Simulation, unit *Unit) {
	if s.isFollower(unit) {
		s.follower.onIdle(sim)
		return
	}
	// A lead that waits on the follower goes on when the follower changes (followerChanged).
	if unit != s.player || s.state != levelingReady || s.player.IsCasting(sim) || s.waiting {
		return
	}
	s.after(sim, &s.next, 0, s.leaveReady)
}

// sitting is whether we're sitting, bandaging or dead: nothing else goes until that's over,
// since anything would stand us up.
func (s *levelingSession) sitting() bool {
	return s.state == levelingResting || s.state == levelingBandaging || s.state == levelingDead
}

// outOfCombatState is whether we're out of combat and free to rest or bandage.
func (s *levelingSession) outOfCombatState() bool {
	return s.state == levelingReady || s.state == levelingSearching || s.state == levelingPulling
}

// startRest sits us down.
func (s *levelingSession) startRest(sim *Simulation, rest restGoal) {
	s.setState(sim, levelingResting)
	s.move(sim, goalNone, Vec2{}, 0, nil)
	s.sitDown(sim, rest)
	if sim.Log != nil {
		s.player.Log(sim, "Leveling: sitting down (eat: %v, drink: %v) at %.0f%% health and %.0f%% mana", rest.eat, rest.drink,
			100*s.player.CurrentHealthPercent(), 100*s.manaPercent())
	}
	s.busy(sim, time.Second)
}

// restTick: a second of food and water, and standing up once we're done.
func (s *levelingSession) restTick(sim *Simulation, dt time.Duration) {
	if s.feed(sim, dt) {
		s.standUp(sim)
		s.outOfCombatDone(sim)
	} else {
		s.busy(sim, dt)
	}
}

// startBandage: a bandage heals its amount over its time, and we're Recently Bandaged for a
// minute.
func (s *levelingSession) startBandage(sim *Simulation) {
	s.setState(sim, levelingBandaging)
	s.move(sim, goalNone, Vec2{}, 0, nil)
	s.bandageLeft = s.bandage.duration
	s.bandageReadyAt = sim.CurrentTime + recentlyBandagedDuration
	s.bandages++
	s.bandageSpell.Cast(sim, s.player)
	s.recentlyBandagedAura.Activate(sim)
	s.busy(sim, s.bandage.duration)
	if sim.Log != nil {
		s.player.Log(sim, "Leveling: bandaging")
	}
	s.after(sim, &s.next, s.bandage.duration, s.outOfCombatDone)
}

// outOfCombatDone: a rest or bandage is over, and the rotation decides what's next.
func (s *levelingSession) outOfCombatDone(sim *Simulation) {
	s.ready(sim)
}

// The rotation's side (apl_values_leveling.go).

// LevelingCanRest is whether the unit, the lead or a duo's follower, can sit down for this rest
// now: out of combat, not casting, and short of health or mana for it.
func (encounter *Encounter) LevelingCanRest(sim *Simulation, unit *Unit, eat, drink bool, healthUntil, manaUntil float64) bool {
	s := encounter.leveling
	if s == nil {
		return false
	}
	rest := restGoal{eat: eat, drink: drink, healthUntil: healthUntil, manaUntil: manaUntil}
	if s.isFollower(unit) {
		return s.follower.canRest(sim, rest)
	}
	return unit == s.player && s.outOfCombatState() && !s.player.IsCasting(sim) && s.needsRest(rest)
}

// LevelingRest sits the unit down to eat, drink or just rest until health and mana are at these
// shares of max, with another food or drink whenever one runs out short of that.
func (encounter *Encounter) LevelingRest(sim *Simulation, unit *Unit, eat, drink bool, healthUntil, manaUntil float64) {
	if !encounter.LevelingCanRest(sim, unit, eat, drink, healthUntil, manaUntil) {
		return
	}
	rest := restGoal{eat: eat, drink: drink, healthUntil: healthUntil, manaUntil: manaUntil}
	if s := encounter.leveling; s.isFollower(unit) {
		s.follower.sit(sim, rest)
	} else {
		s.startRest(sim, rest)
	}
}

// LevelingBandageReady is whether we're out of combat and not Recently Bandaged. Only the lead
// bandages: a duo's follower takes no damage yet.
func (encounter *Encounter) LevelingBandageReady(sim *Simulation, unit *Unit) bool {
	s := encounter.leveling
	return s != nil && unit == s.player && s.outOfCombatState() && sim.CurrentTime >= s.bandageReadyAt
}

// LevelingCanBandage is whether a bandage would do anything now.
func (encounter *Encounter) LevelingCanBandage(sim *Simulation, unit *Unit) bool {
	s := encounter.leveling
	return encounter.LevelingBandageReady(sim, unit) && !s.player.IsCasting(sim) && s.player.CurrentHealth() < s.player.MaxHealth()
}

// LevelingBandage puts on a bandage.
func (encounter *Encounter) LevelingBandage(sim *Simulation, unit *Unit) {
	if encounter.LevelingCanBandage(sim, unit) {
		encounter.leveling.startBandage(sim)
	}
}

// levelingDefaultRests are the rest lines a leveling rotation gets in front of its own when it
// has no Rest or Bandage line, so that one written for a single fight still recovers between
// pulls: a bandage below 50% health, then eating and drinking to full below 50% health or 40%
// mana, never while we run (searching). They are the thresholds the eat_below and drink_below
// options had. Outside a session, for a pet, or for a rotation that rests itself, none. A
// disabled Rest or Bandage line counts too, so a rotation that never rests just has one
// switched off.
func (rot *APLRotation) levelingDefaultRests(config *proto.APLRotation) []*APLAction {
	s := rot.unit.Env.Encounter.leveling
	if s == nil || (rot.unit != s.player && !s.isFollower(rot.unit)) {
		return nil
	}
	for _, item := range config.PriorityList {
		if aplActionRests(item.Action) {
			return nil
		}
	}
	below := func(value *proto.APLValue, share string) *proto.APLValue {
		return &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{
			Op:  proto.APLValueCompare_OpLt,
			Lhs: value,
			Rhs: &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: share}}},
		}}}
	}
	and := func(vals ...*proto.APLValue) *proto.APLValue {
		return &proto.APLValue{Value: &proto.APLValue_And{And: &proto.APLValueAnd{Vals: vals}}}
	}
	standing := &proto.APLValue{Value: &proto.APLValue_Not{Not: &proto.APLValueNot{
		Val: &proto.APLValue{Value: &proto.APLValue_IsMoving{IsMoving: &proto.APLValueIsMoving{}}}}}}
	lowHealth := below(&proto.APLValue{Value: &proto.APLValue_CurrentHealthPercent{CurrentHealthPercent: &proto.APLValueCurrentHealthPercent{}}}, "50%")
	needRest := lowHealth
	if rot.unit.HasManaBar() {
		lowMana := below(&proto.APLValue{Value: &proto.APLValue_CurrentManaPercent{CurrentManaPercent: &proto.APLValueCurrentManaPercent{}}}, "40%")
		needRest = &proto.APLValue{Value: &proto.APLValue_Or{Or: &proto.APLValueOr{Vals: []*proto.APLValue{lowHealth, lowMana}}}}
	}
	configs := []*proto.APLAction{
		{Condition: and(standing, lowHealth), Action: &proto.APLAction_LevelingBandage{LevelingBandage: &proto.APLActionLevelingBandage{}}},
		{Condition: and(standing, needRest), Action: &proto.APLAction_LevelingRest{LevelingRest: &proto.APLActionLevelingRest{Eat: true, Drink: rot.unit.HasManaBar()}}},
	}
	var actions []*APLAction
	for _, config := range configs {
		rot.doAndRecordWarnings(nil, false, func() {
			if action := rot.newAPLAction(config); action != nil {
				action.Finalize(rot)
				actions = append(actions, action)
			}
		})
	}
	return actions
}

// aplActionRests is whether the action is a Rest or Bandage, or a sequence with one in it.
func aplActionRests(action *proto.APLAction) bool {
	switch {
	case action == nil:
		return false
	case action.GetLevelingRest() != nil, action.GetLevelingBandage() != nil:
		return true
	}
	var inner []*proto.APLAction
	if seq := action.GetSequence(); seq != nil {
		inner = seq.Actions
	} else if seq := action.GetStrictSequence(); seq != nil {
		inner = seq.Actions
	}
	for _, a := range inner {
		if aplActionRests(a) {
			return true
		}
	}
	return false
}
