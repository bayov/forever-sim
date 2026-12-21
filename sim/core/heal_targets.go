package core

import (
	"github.com/wowsims/classic/sim/core/proto"
)

// Heal targets for a healer's rotation (docs/healing_sim.md): Most Hurt and Lowest Health pick
// among the living players in the healer's assignment (Player.heal_assignment), or the whole raid
// without one. Nobody hurt gives none, so a heal on it waits.

// setHealAssignment resolves Player.heal_assignment once the raid is built. Player and Tank
// references only; others are skipped.
func (character *Character) setHealAssignment(refs []*proto.UnitReference) {
	character.healAssignment = nil
	for _, ref := range refs {
		if ref == nil || (ref.Type != proto.UnitReference_Player && ref.Type != proto.UnitReference_Tank) {
			continue
		}
		if unit := character.Env.GetUnit(ref, &character.Unit); unit != nil {
			character.healAssignment = append(character.healAssignment, unit)
		}
	}
}

// HealCandidates is who our heal targets pick from: our assignment, or the whole raid.
func (unit *Unit) HealCandidates() []*Unit {
	if len(unit.healAssignment) > 0 {
		return unit.healAssignment
	}
	return unit.Env.Raid.AllPlayerUnits
}

// pickHealTarget is the living, hurt player among our candidates missing the most health (Most
// Hurt) or at the lowest health percent (Lowest Health). Ties go to the first in order. Nil when
// nobody is hurt.
func (unit *Unit) pickHealTarget(pick proto.UnitReference_Type) *Unit {
	sim := unit.Env.sim
	// Within a rotation check, the pick made earlier in it (heal_sight.go).
	s := unit.sight(sim)
	if s != nil {
		if p := &s.picks[healSightIndex(pick)]; p.picked {
			return p.best
		}
	}
	var best *Unit
	bestScore, bestMissing := 0.0, 0.0
	// The other healers' heals in flight, found once for all the candidates.
	var buf [16]*Unit
	var casters []*Unit
	if s != nil {
		casters = s.casters
	} else if sim != nil && sim.Encounter.TrackHealth {
		casters = sim.healCasters(unit, buf[:0])
	}
	for _, player := range unit.HealCandidates() {
		if player.dead || !player.HasHealthBar() {
			continue
		}
		// As we see it: a reaction time late, less the other healers' heals in flight (heal_comm.go).
		missing := unit.seenMissingWith(player, casters)
		if missing <= 0 {
			continue
		}
		score := missing
		if pick == proto.UnitReference_LowestHealth {
			score = missing / player.MaxHealth()
		}
		if best == nil || score > bestScore {
			best, bestScore, bestMissing = player, score, missing
		}
	}
	if s != nil && s.current(sim) {
		s.picks[healSightIndex(pick)] = healSightPick{picked: true, best: best, missing: bestMissing}
	}
	return best
}

// fullHealTarget stands in for Most Hurt or Lowest Health when nobody is hurt, so health values
// read a full player's (current health = max health, nothing missing): the first living one
// among our candidates.
func (unit *Unit) fullHealTarget() *Unit {
	for _, player := range unit.HealCandidates() {
		if !player.dead && player.HasHealthBar() {
			return player
		}
	}
	return nil
}

// HealthUnit is the unit a health value reads: the reference's, or for Most Hurt or Lowest Health
// with nobody hurt, a full player (fullHealTarget).
func (ur UnitReference) HealthUnit() *Unit {
	if unit := ur.Get(); unit != nil || ur.healer == nil {
		return unit
	}
	return ur.healer.fullHealTarget()
}

// seenCurrentHealth is the health a health value reads for unit, the one HealthUnit gave: for a
// Most Hurt or Lowest Health reference, as its healer sees it (seenMissing, like the pick and
// Health Missing); otherwise the real one.
func (ur UnitReference) seenCurrentHealth(unit *Unit) float64 {
	if ur.healer == nil {
		return unit.CurrentHealth()
	}
	return unit.MaxHealth() - ur.healer.seenMissing(unit)
}

// MostHurtAmong is the living player in units missing the most health, leaving out skip, for a
// heal that jumps (Chain Heal). Nil when nobody else is hurt.
func MostHurtAmong(units []*Unit, skip ...*Unit) *Unit {
	best, _ := mostHurtAmong(units, skip)
	return best
}

// MostHurtOrFullAmong is MostHurtAmong, or when nobody else is hurt, the first living player in
// units, at full health: a Chain Heal jumps to someone in reach even at full health (below).
func MostHurtOrFullAmong(units []*Unit, skip ...*Unit) *Unit {
	best, full := mostHurtAmong(units, skip)
	if best == nil {
		return full
	}
	return best
}

func mostHurtAmong(units []*Unit, skip []*Unit) (best, full *Unit) {
	bestMissing := 0.0
outer:
	for _, player := range units {
		if player.dead || !player.HasHealthBar() {
			continue
		}
		for _, s := range skip {
			if s == player {
				continue outer
			}
		}
		if full == nil {
			full = player
		}
		if missing := player.MaxHealth() - player.CurrentHealth(); missing > bestMissing {
			best, bestMissing = player, missing
		}
	}
	return best, full
}

// The heals that jump reach this far from the player they jump from (yards): Chain Heal's jump
// radius and Prayer of Mending's (the client's radius indexes, docs/healing_sim.md).
const (
	ChainHealJumpYards       = 12.5
	PrayerOfMendingJumpYards = 20
)

// ReachShare is the share of the other players within yards of a player in this fight: the
// encounter's measured share for the nearest distance it has at or past yards (Encounter.reach),
// and 1, the whole raid, when the encounter leaves it unset or yards is past 30.
//
// [logs: Forever] measured per boss in tools/encounters (HR7, 2026-12-21): the positions of everyone
// healed within a second of each other, every 2 s over 40 kills.
func (encounter *Encounter) ReachShare(yards float64) float64 {
	r := encounter.Reach
	if r == nil {
		return 1
	}
	var share float64
	switch {
	case yards <= 12.5:
		share = r.Yards_12_5
	case yards <= 20:
		share = r.Yards_20
	case yards <= 30:
		share = r.Yards_30
	}
	if share <= 0 || share >= 1 {
		return 1
	}
	return share
}

// InReach is the units within yards of from, as the encounter's reach share draws them: from
// itself, and each other unit at random with the share's chance, one roll each in units' order (so
// every call draws as many). With a share of 1 it is units as given and draws nothing, so a fight
// that leaves reach unset plays as before. buf is reused for the result.
func (sim *Simulation) InReach(from *Unit, units []*Unit, yards float64, buf []*Unit) []*Unit {
	share := sim.Encounter.ReachShare(yards)
	if share >= 1 {
		return units
	}
	buf = buf[:0]
	for _, unit := range units {
		if unit == from || sim.RandomFloat("Heal Reach") < share {
			buf = append(buf, unit)
		}
	}
	return buf
}
