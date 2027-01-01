package core

import (
	"github.com/wowsims/classic/sim/core/proto"
)

// The survival replay's emergency buttons (TankScoring.*_below, docs/tank_sim.md, Emergency
// buttons): a tank presses Last Stand, Shield Wall, Barkskin, Templar's Bulwark or the Dwarf's
// Stoneform when its health
// drops, which the live run can't follow (nothing there may read the tank's health, since the score
// replays the iteration at other healing). So the replay presses them: after a hit that leaves the
// replayed health under the button's share of max health, a button that is ready fires at once, as
// an ideal player watching their health would (the user's ruling 1, 2026-12-21: ideal play only).
// The button is then the replay's alone: the live run never casts it (neverCast), so its rotation's
// casts of it, on a timer, do nothing and its effect isn't counted twice.
//
// What a press does in the replay, as the live spells do (sim/warrior/shield_wall.go,
// sim/warrior/talents.go, sim/druid/barkskin.go, sim/paladin/templars_bulwark.go):
//
//   - Last Stand (12975): max health +30% of what it is then, and that much health, for 20 s; at the
//     end the max health falls back and the health is cut to it (unit.go, processDynamicBonus).
//   - Shield Wall (871): damage taken × 0.4 for 12 s. A blocked hit is cut before the block comes
//     off, as the sim's damage taken modifiers are (calcDamageInternal): 0.4 × (taken + block) − block.
//   - Barkskin (22812): Physical damage taken × 0.8 for 15 s, the same way.
//   - Templar's Bulwark (1311015): an absorb of the max health for 8 s, taking damage before the
//     health does.
//   - Stoneform (20594, the Dwarf racial, core/racials_forever.go): Physical damage taken × 0.9 for
//     8 s, as Barkskin. A race without it never presses it, so a class's presets can carry the
//     threshold for their Dwarf rows.
//
// The cooldowns are the live spells' (with their talents and set bonuses: Improved Shield Wall's 5.5
// min a point, Sacred Duty's 30 s, the warrior T-set 5-piece's 60 s off Last Stand), read when the
// fight starts, each ready at the pull. Only damage the boss deals is cut, not a health cost the tank
// pays (Bloodrage). What the replay leaves out: the global cooldown Shield Wall, Barkskin and Stoneform take in
// the live run (a press costs its GCD's threat there, about one a fight for Shield Wall and one a
// minute for Barkskin), Templar's Bulwark's 110 mana, and Forbearance (no tank rotation casts the
// paladin's other Forbearance spells).
//
// With a button the replay's health no longer only grows with the HPS: a lower HPS may press a
// button early that a higher one keeps for a later hit. So replayFrom's restart from the last
// top-off is off, each replay runs from the pull, and leastHps's bisection finds a boundary where
// the tank lives above and dies below, which is the least HPS it lives through when the presses
// don't cross over.

// tankButton is one emergency button in the replay.
type tankButton struct {
	spellID int32
	below   float64 // the health share under which it fires
	spell   *Spell  // the live spell, for its cooldown
	// Set when the fight starts, from the spell.
	cooldown float64
	known    bool

	duration float64
	// Damage taken × damageTaken while it lasts, on the schools (0: every school).
	damageTaken float64
	schools     SpellSchool
	// Last Stand: max health + this share of the max health then, and that much health.
	maxHealth float64
	// Templar's Bulwark: an absorb of this share of the max health then.
	absorb float64
}

// The buttons, by spell ID.
const (
	lastStandSpellID       = 12975
	shieldWallSpellID      = 871
	barkskinSpellID        = 22812
	templarsBulwarkSpellID = 1311015
	stoneformSpellID       = 20594
)

func newTankButtons(scoring *proto.TankScoring) []*tankButton {
	var buttons []*tankButton
	add := func(below float64, b tankButton) {
		if below > 0 {
			b.below = below
			buttons = append(buttons, &b)
		}
	}
	// Damage cuts first, so a hit that crosses two thresholds puts the cut on before Last Stand.
	add(scoring.ShieldWallBelow, tankButton{spellID: shieldWallSpellID, duration: 12, damageTaken: 0.4})
	add(scoring.BarkskinBelow, tankButton{spellID: barkskinSpellID, duration: 15, damageTaken: 0.8, schools: SpellSchoolPhysical})
	add(scoring.StoneformBelow, tankButton{spellID: stoneformSpellID, duration: 8, damageTaken: 0.9, schools: SpellSchoolPhysical})
	add(scoring.TemplarsBulwarkBelow, tankButton{spellID: templarsBulwarkSpellID, duration: 8, absorb: 1})
	add(scoring.LastStandBelow, tankButton{spellID: lastStandSpellID, duration: 20, maxHealth: 0.3})
	return buttons
}

// setupButtons takes the tank's buttons from its scoring, and keeps the live run from casting them.
func (ts *tankScore) setupButtons(character *Character, scoring *proto.TankScoring) {
	ts.buttons = newTankButtons(scoring)
	for _, b := range ts.buttons {
		character.OnSpellRegistered(func(spell *Spell) {
			if spell.ActionID.SpellID == b.spellID && spell.ActionID.Tag == 0 {
				b.spell = spell
				neverCast(spell)
			}
		})
	}
}

// startButtons reads each button's cooldown from its spell, once the spells and the set bonuses
// that change them are in. A button the tank doesn't have (no talent, no shield for Shield Wall)
// never fires.
func (ts *tankScore) startButtons(unit *Unit) {
	for _, b := range ts.buttons {
		b.known = b.spell != nil && (b.spellID != shieldWallSpellID || unit.PseudoStats.CanBlock)
		if b.spell != nil {
			b.cooldown = b.spell.CD.Duration.Seconds()
		}
	}
}

// buttonState is one replay's state of the buttons.
type buttonState struct {
	readyAt []float64
	until   []float64 // when each press runs out
	bonus   float64   // Last Stand's max health while it lasts
	absorb  float64   // Templar's Bulwark's shield left
}

func (s *buttonState) reset(n int) {
	s.readyAt = append(s.readyAt[:0], make([]float64, n)...)
	s.until = append(s.until[:0], make([]float64, n)...)
	for i := range s.until {
		s.until[i] = -1
	}
	s.bonus, s.absorb = 0, 0
}

// active is whether button i's press lasts at t.
func (s *buttonState) active(i int, t float64) bool {
	return t < s.until[i]
}

// maxHealth is the event's max health with Last Stand's bonus while it lasts.
func (ts *tankScore) maxHealthAt(s *buttonState, e *tankReplayEvent) float64 {
	for i, b := range ts.buttons {
		if b.maxHealth > 0 && s.active(i, e.at) {
			return e.maxHealth + s.bonus
		}
	}
	return e.maxHealth
}

// cut is the damage the event deals with the buttons' cuts and absorbs on it.
func (ts *tankScore) cut(s *buttonState, e *tankReplayEvent) float64 {
	if e.school == 0 {
		return e.damage
	}
	damage := e.damage
	for i, b := range ts.buttons {
		if !s.active(i, e.at) {
			continue
		}
		switch {
		case b.damageTaken > 0 && (b.schools == 0 || e.school.Matches(b.schools)):
			damage = max(0, b.damageTaken*(damage+e.blocked)-e.blocked)
		case b.absorb > 0 && s.absorb > 0:
			taken := min(damage, s.absorb)
			s.absorb -= taken
			damage -= taken
		}
	}
	return damage
}

// press fires every ready button whose threshold the health at t is under, and returns the health
// after (Last Stand's).
func (ts *tankScore) press(s *buttonState, e *tankReplayEvent, health float64) float64 {
	for i, b := range ts.buttons {
		if !b.known || e.at < s.readyAt[i] || health >= b.below*ts.maxHealthAt(s, e) {
			continue
		}
		s.readyAt[i] = e.at + b.cooldown
		s.until[i] = e.at + b.duration
		switch {
		case b.maxHealth > 0:
			s.bonus = b.maxHealth * ts.maxHealthAt(s, e)
			health += s.bonus
		case b.absorb > 0:
			s.absorb = b.absorb * ts.maxHealthAt(s, e)
		}
	}
	return health
}

// replayButtons replays the iteration at the HPS from the pull with the buttons: whether the tank's
// health stays over 0.
func (ts *tankScore) replayButtons(hps float64) bool {
	s := &ts.buttonState
	s.reset(len(ts.buttons))
	health := ts.startHealth
	for i := range ts.events {
		e := &ts.events[i]
		maxHealth := ts.maxHealthAt(s, e)
		switch {
		case e.damage > 0:
			health = min(health, maxHealth) - ts.cut(s, e)
			if health <= 0 {
				return false
			}
			health = ts.press(s, e, health)
		case e.units > 0:
			health = min(health+hps*e.units, maxHealth)
		case e.heal > 0:
			health = min(health+e.heal, maxHealth)
		case e.lost > 0:
			health = afterMaxHealthLoss(health, e.lost)
		}
	}
	return true
}
