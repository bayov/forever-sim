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
// Sitting adds a third to Spirit's health regen (sittingHealthRegenMultiplier). Food and water
// come on top of Spirit's regen, health and mana alike. While we sit or bandage the rotation
// does nothing: anything else would stand us up.
//
// The food, water and bandage are spells of ours, like in the game's combat log. Each food or
// drink we start and each bandage is a cast, with an aura while it lasts (Food, Drink and First
// Aid, then Recently Bandaged), and the food and bandage heal in ticks. So they show in the
// log, the healing metrics and the replay's action history like any other spell.

// levelingRest is what we sit down for: eating, drinking, or just sitting, until health and
// mana are at these shares of max, with another food or drink when one runs out short.
type levelingRest struct {
	eat, drink             bool
	healthUntil, manaUntil float64
}

// levelingSeat is one player's side of resting: the food, water and bandage it has, what it sits
// down for and how much of it is left, and what it used. The lead's is the session's own, and a
// duo's follower has one too (leveling_duo.go).
type levelingSeat struct {
	character *Character
	player    *Unit

	// The current rest, with the food, water and bandage left on it.
	rest                             levelingRest
	foodLeft, drinkLeft, bandageLeft time.Duration
	food, drink, bandage             restorer
	bandageReadyAt                   time.Duration
	// Food, water and bandages used this session, and the time food and water were going.
	foods, drinks, bandages int
	eating, drinking        time.Duration

	healthMetrics, reviveHealthMetrics *ResourceMetrics
	drinkMetrics, reviveManaMetrics    *ResourceMetrics
	// Thrill of Adventure's mana (leveling_heals.go), nil without it.
	thrillManaMetrics *ResourceMetrics
	// The food, water and bandage as spells of ours, with their auras (registerRestSpells).
	foodSpell, drinkSpell, bandageSpell                    *Spell
	foodAura, drinkAura, bandageAura, recentlyBandagedAura *Aura
}

// initSeat gives the seat's player the best food, water and bandage of its level, and their spells.
func (seat *levelingSeat) initSeat(env *Environment, level int32) {
	seat.food = bestRestorer(levelingFood, level)
	seat.drink = bestRestorer(levelingWater, level)
	seat.bandage = bestRestorer(levelingBandages, level)
	if env.IsForever() {
		seat.food = foreverRestorer(seat.food, 5*time.Second)
		seat.drink = foreverRestorer(seat.drink, 5*time.Second)
		seat.bandage = foreverRestorer(seat.bandage, time.Second)
	}

	c := seat.character
	seat.healthMetrics = c.NewHealthMetrics(ActionID{SpellID: 20577, Tag: 1}) // Health regen out of combat.
	seat.reviveHealthMetrics = c.NewHealthMetrics(ActionID{SpellID: 8326})    // Ghost
	if c.HasManaBar() {
		seat.drinkMetrics = c.NewManaMetrics(ActionID{ItemID: seat.drink.itemID})
		seat.reviveManaMetrics = c.NewManaMetrics(ActionID{SpellID: 8326})
	}
	seat.registerRestSpells()
}

// resetSeat is the start of an iteration.
func (seat *levelingSeat) resetSeat() {
	seat.rest = levelingRest{}
	seat.foodLeft, seat.drinkLeft, seat.bandageLeft = 0, 0, 0
	seat.bandageReadyAt = 0
	seat.foods, seat.drinks, seat.bandages = 0, 0, 0
	seat.eating, seat.drinking = 0, 0
}

func (seat *levelingSeat) manaPercent() float64 {
	if !seat.player.HasManaBar() {
		return 1
	}
	return seat.player.CurrentManaPercent()
}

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

// needsRest is whether a rest would do anything: health or mana short of its share.
func (seat *levelingSeat) needsRest(rest levelingRest) bool {
	healthShort := seat.player.CurrentHealthPercent() < rest.healthUntil
	manaShort := seat.player.HasManaBar() && seat.manaPercent() < rest.manaUntil
	switch {
	case rest.eat && rest.drink:
		return healthShort || manaShort
	case rest.eat:
		return healthShort
	case rest.drink:
		return manaShort
	}
	return healthShort || manaShort
}

// startRest sits us down.
func (s *levelingSession) startRest(sim *Simulation, rest levelingRest) {
	s.setState(sim, levelingResting)
	s.move(sim, goalNone, Vec2{}, 0, nil)
	s.sitDown(sim, rest)
	if sim.Log != nil {
		s.player.Log(sim, "Leveling: sitting down (eat: %v, drink: %v) at %.0f%% health and %.0f%% mana", rest.eat, rest.drink,
			100*s.player.CurrentHealthPercent(), 100*s.manaPercent())
	}
	s.busy(sim, time.Second)
}

// sitDown starts a rest: the first food and drink it wants.
func (seat *levelingSeat) sitDown(sim *Simulation, rest levelingRest) {
	seat.rest = rest
	seat.foodLeft, seat.drinkLeft = 0, 0
	seat.refill(sim)
}

// refill starts the next food or drink when the last one has run out and we still want it.
func (seat *levelingSeat) refill(sim *Simulation) {
	r := &seat.rest
	if r.eat && seat.foodLeft <= 0 && seat.player.CurrentHealthPercent() < r.healthUntil {
		seat.foodLeft = seat.food.duration
		seat.foods++
		seat.foodSpell.Cast(sim, seat.player)
	}
	if r.drink && seat.drinkLeft <= 0 && seat.player.HasManaBar() && seat.manaPercent() < r.manaUntil {
		seat.drinkLeft = seat.drink.duration
		seat.drinks++
		seat.drinkSpell.Cast(sim, seat.player)
	}
}

// feed is a tick of food and water, and whether the rest is done.
func (seat *levelingSeat) feed(sim *Simulation, dt time.Duration) bool {
	p := seat.player
	seconds := dt.Seconds()
	if seat.foodLeft > 0 {
		seat.healTick(sim, seat.foodSpell, seat.food.amount*seconds/seat.food.duration.Seconds())
		seat.foodLeft -= dt
		seat.eating += dt
	}
	if seat.drinkLeft > 0 && p.HasManaBar() {
		p.AddMana(sim, min(seat.drink.amount*seconds/seat.drink.duration.Seconds(), p.MaxMana()-p.CurrentMana()), seat.drinkMetrics)
		seat.drinkLeft -= dt
		seat.drinking += dt
	}
	r := &seat.rest
	seat.refill(sim)
	healthDone := p.CurrentHealthPercent() >= r.healthUntil
	manaDone := !p.HasManaBar() || seat.manaPercent() >= r.manaUntil
	if r.eat && !r.drink {
		manaDone = true
	} else if r.drink && !r.eat {
		healthDone = true
	}
	return healthDone && manaDone
}

// standUp ends the food and water.
func (seat *levelingSeat) standUp(sim *Simulation) {
	if sim.Log != nil {
		seat.player.Log(sim, "Leveling: standing up at %.0f%% health and %.0f%% mana", 100*seat.player.CurrentHealthPercent(), 100*seat.manaPercent())
	}
	seat.foodLeft, seat.drinkLeft = 0, 0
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

// registerRestSpells makes the food, water and bandage spells of ours, each with its aura.
// They go off the rotation's global cooldown and don't proc anything: we're sitting.
func (seat *levelingSeat) registerRestSpells() {
	c := seat.character
	restSpell := func(r restorer, label string) (*Spell, *Aura) {
		actionID := ActionID{ItemID: r.itemID}
		aura := c.RegisterAura(Aura{Label: label, ActionID: actionID, Duration: r.duration})
		spell := c.RegisterSpell(SpellConfig{
			ActionID:    actionID,
			SpellSchool: SpellSchoolPhysical,
			ProcMask:    ProcMaskEmpty,
			// Food and bandages heal what they say, whatever our healing modifiers.
			Flags:            SpellFlagHelpful | SpellFlagIgnoreModifiers | SpellFlagNoOnCastComplete,
			DamageMultiplier: 1,
			ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
				aura.Activate(sim)
			},
		})
		return spell, aura
	}
	seat.foodSpell, seat.foodAura = restSpell(seat.food, "Food")
	seat.drinkSpell, seat.drinkAura = restSpell(seat.drink, "Drink")
	seat.bandageSpell, seat.bandageAura = restSpell(seat.bandage, "First Aid")
	seat.recentlyBandagedAura = c.RegisterAura(Aura{
		Label:    "Recently Bandaged",
		ActionID: ActionID{SpellID: 11196},
		Duration: recentlyBandagedDuration,
	})
}

// healTick heals us by a tick of food or a bandage, up to our max health.
func (seat *levelingSeat) healTick(sim *Simulation, spell *Spell, amount float64) {
	amount = min(amount, seat.player.MaxHealth()-seat.player.CurrentHealth())
	if amount <= 0 {
		return
	}
	spell.DealPeriodicHealing(sim, spell.CalcHealing(sim, seat.player, amount, spell.OutcomeHealing))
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
	rest := levelingRest{eat: eat, drink: drink, healthUntil: healthUntil, manaUntil: manaUntil}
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
	rest := levelingRest{eat: eat, drink: drink, healthUntil: healthUntil, manaUntil: manaUntil}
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
