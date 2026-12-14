package core

import "time"

// Resting between fights, for one player: the food, water and bandage it carries, sitting down to
// eat or drink until health and mana are back to a share of max, and what it used. A leveling
// session rests its lead and a duo's follower with it (leveling_rest.go, leveling_duo.go), and a
// dungeon replay its healer (dungeon_replay.go).
//
// Sitting adds a third to Spirit's health regen (sittingHealthRegenMultiplier). Food and water come
// on top of Spirit's regen, health and mana alike. The food, water and bandage are spells of ours,
// like in the game's combat log: each food or drink we start and each bandage is a cast, with an
// aura while it lasts (Food, Drink and First Aid, then Recently Bandaged), and the food and bandage
// heal in ticks.

// restGoal is what we sit down for: eating, drinking, or just sitting, until health and
// mana are at these shares of max, with another food or drink when one runs out short.
type restGoal struct {
	eat, drink             bool
	healthUntil, manaUntil float64
}

// restSeat is one player's side of resting: the food, water and bandage it has, what it sits
// down for and how much of it is left, and what it used. The lead's is the session's own, and a
// duo's follower has one too (leveling_duo.go).
type restSeat struct {
	character *Character
	player    *Unit

	// The current rest, with the food, water and bandage left on it.
	rest                             restGoal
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
func (seat *restSeat) initSeat(env *Environment, level int32) {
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
func (seat *restSeat) resetSeat() {
	seat.rest = restGoal{}
	seat.foodLeft, seat.drinkLeft, seat.bandageLeft = 0, 0, 0
	seat.bandageReadyAt = 0
	seat.foods, seat.drinks, seat.bandages = 0, 0, 0
	seat.eating, seat.drinking = 0, 0
}

func (seat *restSeat) manaPercent() float64 {
	if !seat.player.HasManaBar() {
		return 1
	}
	return seat.player.CurrentManaPercent()
}

// needsRest is whether a rest would do anything: health or mana short of its share.
func (seat *restSeat) needsRest(rest restGoal) bool {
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

// sitDown starts a rest: the first food and drink it wants.
func (seat *restSeat) sitDown(sim *Simulation, rest restGoal) {
	seat.rest = rest
	seat.foodLeft, seat.drinkLeft = 0, 0
	seat.refill(sim)
}

// refill starts the next food or drink when the last one has run out and we still want it.
func (seat *restSeat) refill(sim *Simulation) {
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
func (seat *restSeat) feed(sim *Simulation, dt time.Duration) bool {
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
func (seat *restSeat) standUp(sim *Simulation) {
	if sim.Log != nil {
		seat.player.Log(sim, "Leveling: standing up at %.0f%% health and %.0f%% mana", 100*seat.player.CurrentHealthPercent(), 100*seat.manaPercent())
	}
	seat.foodLeft, seat.drinkLeft = 0, 0
}

// registerRestSpells makes the food, water and bandage spells of ours, each with its aura.
// They go off the rotation's global cooldown and don't proc anything: we're sitting.
func (seat *restSeat) registerRestSpells() {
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
func (seat *restSeat) healTick(sim *Simulation, spell *Spell, amount float64) {
	amount = min(amount, seat.player.MaxHealth()-seat.player.CurrentHealth())
	if amount <= 0 {
		return
	}
	spell.DealPeriodicHealing(sim, spell.CalcHealing(sim, seat.player, amount, spell.OutcomeHealing))
}
