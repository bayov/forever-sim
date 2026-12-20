package main

import (
	"strings"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// logAbility is one row of the player's DamageDone table by ability (sourceID = the player),
// as players.json's `abilities` has it. A hunter's or warlock's table also lists its pets'
// rows, with the pet as actor.
type logAbility struct {
	Guid      int32   `json:"guid"`
	Name      string  `json:"name"`
	Total     float64 `json:"total"`
	HitCount  int     `json:"hitCount"`
	MissCount int     `json:"missCount"`
	Actor     int     `json:"actor"`
	ActorType string  `json:"actorType"`
}

// Swing counts of the log, all outcomes (hits, crits, glancing blows, misses, dodges, parries).
//
//   - Melee: Warcraft Logs' "Melee" (ability 1), the player's SWING_DAMAGE and SWING_MISSED:
//     main hand and off hand together, and the extra swings of Hand of Justice, Sword
//     Specialization, Reckoning and the like. Not Windfury Totem's: under Forever its proc is a
//     SPELL_DAMAGE of its own named "Windfury Totem" (10610) with no swing (the user's log of
//     2026-12-12: 288 of 304 strikes had no swing of the same player in the next 0.5 sec).
//   - WFTotem, WFWeapon: "Windfury Totem" and "Windfury Weapon" strikes.
//   - NextSwing: the on-next-swing attacks (Heroic Strike, Cleave, Maul, Raptor Strike), each of
//     which takes a main hand swing's place. A player who queues fewer swings more white, so the
//     uptime counts both.
//   - AutoShot: a hunter's "Auto Shot" (75).
type logSwings struct {
	Melee     int `json:"melee"`
	NextSwing int `json:"next_swing"`
	WFTotem   int `json:"wf_totem"`
	WFWeapon  int `json:"wf_weapon"`
	AutoShot  int `json:"auto_shot"`
}

// The on-next-swing attacks, by name in the log and by every rank's spell in the sim.
var nextSwingNames = map[string]bool{"heroic strike": true, "cleave": true, "maul": true, "raptor strike": true}

var nextSwingSpells = func() map[int32]bool {
	m := map[int32]bool{}
	for _, id := range []int32{
		78, 284, 285, 1608, 11564, 11565, 11566, 11567, 25286, // Heroic Strike
		845, 7369, 11608, 11609, 20569, // Cleave
		6807, 6808, 6809, 8972, 9745, 9880, 9881, // Maul
		2973, 14260, 14261, 14262, 14263, 14264, 14265, 14266, // Raptor Strike
	} {
		m[id] = true
	}
	return m
}()

// physicalSpec is a spec that swings or shoots for most of its damage, which the log's totem
// evidence and swing counts are for.
func physicalSpec(class, spec string) bool {
	switch norm(class) {
	case "rogue", "hunter":
		return true
	case "warrior":
		return norm(spec) == "arms" || norm(spec) == "fury"
	case "paladin":
		return norm(spec) == "retribution"
	case "shaman":
		return norm(spec) == "enhancement"
	case "druid":
		return norm(spec) == "feral"
	}
	return false
}

// swingsOf counts the player's own rows (pets left out).
func swingsOf(r *record) *logSwings {
	if len(r.Abilities) == 0 {
		return nil
	}
	s := &logSwings{}
	for _, a := range r.Abilities {
		if a.ActorType == "Pet" || (a.Actor != 0 && r.ActorID != 0 && a.Actor != r.ActorID) {
			continue
		}
		n := a.HitCount + a.MissCount
		switch {
		case a.Guid == 1:
			s.Melee += n
		case a.Guid == 75:
			s.AutoShot += n
		case nextSwingNames[strings.ToLower(a.Name)]:
			s.NextSwing += n
		case strings.EqualFold(a.Name, "Windfury Totem"):
			s.WFTotem += n
		case strings.EqualFold(a.Name, "Windfury Weapon"):
			s.WFWeapon += n
		}
	}
	return s
}

// simSwings is the sim's swing count per iteration, all outcomes, counted as the log counts
// them: Melee is the main hand's and off hand's white swings and every extra swing except
// Windfury Totem's, which the log writes as a spell of its own (WFTotem). The sim plays
// Windfury Totem's proc as an extra main hand swing (tagged as an extra attack like Hand of
// Justice's), so its procs, the "Windfury Attack" aura's, come off the extra swings. An extra
// swing with Heroic Strike queued is a Heroic Strike in the sim, so the procs can outnumber the
// white extra swings: Slots, which counts the on-next-swing attacks too, is the count to compare.
type simSwings struct {
	MH      float64 `json:"mh"`
	OH      float64 `json:"oh"`
	Extra   float64 `json:"extra"`    // every extra main hand or off hand swing, Windfury Totem's too
	WFTotem float64 `json:"wf_totem"` // Windfury Totem's extra swings
	Melee   float64 `json:"melee"`    // MH + OH + Extra - WFTotem: what the log's "Melee" counts
	// Heroic Strike, Cleave, Maul and Raptor Strike casts, and the swing slots: Melee + NextSwing.
	NextSwing float64 `json:"next_swing"`
	Slots     float64 `json:"slots"`
	Ranged    float64 `json:"ranged"` // Auto Shot, its extra shots too
}

// The auto attacks' metric tags (sim/core/attack.go): main hand, off hand, and the extra-attack split.
const (
	tagMH    = 1
	tagOH    = 2
	tagExtra = 3
)

func swingsFromMetrics(p *proto.UnitMetrics, iters int32) *simSwings {
	s := &simSwings{}
	n := float64(iters)
	for _, a := range p.Actions {
		casts := 0.0
		for _, t := range a.Targets {
			casts += float64(t.Casts)
		}
		switch a.Id.GetOtherId() {
		case proto.OtherAction_OtherActionAttack:
			switch a.Id.Tag {
			case tagMH:
				s.MH += casts / n
			case tagOH:
				s.OH += casts / n
			case tagExtra:
				s.Extra += casts / n
			}
		case proto.OtherAction_OtherActionShoot:
			s.Ranged += casts / n
		}
		// Tag 0 is the attack that takes the swing's place; the queueing spells (Heroic Strike's and
		// Cleave's tag 1, Raptor Strike's tag 3) and Raptor Strike's hit (tag 1) would count it again.
		if nextSwingSpells[a.Id.GetSpellId()] && a.Id.Tag == 0 {
			s.NextSwing += casts / n
		}
	}
	for _, a := range p.Auras {
		for _, id := range core.WindfuryBuffSpellId[1:] {
			if a.Id.GetSpellId() == id {
				s.WFTotem += a.ProcsAvg
			}
		}
	}
	s.Melee = s.MH + s.OH + s.Extra - s.WFTotem
	s.Slots = s.Melee + s.NextSwing
	return s
}
