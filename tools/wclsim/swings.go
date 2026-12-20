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
	Uses      *int    `json:"uses"` // casts, for the attacks the damage table can't show landing (Sunder Armor)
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
	// MeleeLanded is the landed share of Melee (hits, crits, glancing blows). Specials is the
	// landed main hand specials that roll Windfury Totem, Execute twice (wfSpecials).
	MeleeLanded int     `json:"melee_landed"`
	Specials    float64 `json:"wf_specials"`
}

// The main hand specials that roll Windfury Totem under Forever (sim/core/buffs.go,
// windfuryTotemRollsOnForever: any landed main hand hit, white or special, not an off hand one,
// a seal's proc or Windfury Weapon's), by name in the log and in the sim (the client's spell
// names), with how many rolls a landed one makes. Execute strikes before its damage and rolls on
// both (RollWindfuryTotemOnCast). Shank is the off hand exception. The log lists Mutilate's two
// halves under one name, one of them the off hand's, so each counts a half there; the sim's
// Mutilate is its main hand half alone (the off hand's is tag 2, which we skip).
var wfSpecials = map[string]float64{
	// Warrior
	"heroic strike": 1, "cleave": 1, "bloodthirst": 1, "whirlwind": 1, "mortal strike": 1, "slam": 1,
	"overpower": 1, "hamstring": 1, "execute": 2, "revenge": 1, "shield slam": 1, "sunder armor": 1,
	"rend": 1, "spearing strike": 1, "pummel": 1, "shield bash": 1, "mocking blow": 1,
	// Rogue
	"sinister strike": 1, "backstab": 1, "hemorrhage": 1, "ghostly strike": 1, "eviscerate": 1,
	"envenom": 1, "ambush": 1, "riposte": 1, "mutilate": 1, "shank": 1, "gouge": 1, "kidney shot": 1,
	"expose armor": 1, "rupture": 1, "garrote": 1, "cheap shot": 1, "kick": 1, "death mark": 1,
	// Paladin (Seal of Command's proc and its judgement roll it, EV-0008), Shaman
	"holy strike": 1, "crusader strike": 1, "seal of command": 1, "judgement of command": 1, "stormstrike": 1,
	// Druid (cat and bear)
	"shred": 1, "claw": 1, "rake": 1, "ferocious bite": 1, "ravage": 1, "pounce": 1, "rip": 1,
	"maul": 1, "swipe": 1, "mangle": 1,
	// Hunter
	"raptor strike": 1, "mongoose bite": 1, "wing clip": 1, "counterattack": 1, "strider kick": 1,
}

// The off hand rows the log gives a main hand special's name: Whirlwind's off hand strike.
var offHandGuids = map[int32]bool{462891: true}

// Attacks whose landing the damage table can't show, since they do no damage of their own or
// only over time: their landed casts are their uses less their misses.
var wfNoDamage = map[string]bool{"sunder armor": true, "rend": true, "rupture": true, "garrote": true,
	"expose armor": true, "kidney shot": true, "cheap shot": true, "gouge": true, "rip": true, "pounce": true,
	"death mark": true}

// The sim's spells that roll Windfury Totem under a Classic ID the Forever client doesn't name:
// Seal of Command's procs below rank 1 (Forever's is 20424).
var simSpellNames = map[int32]string{20944: "Seal of Command", 20945: "Seal of Command", 20946: "Seal of Command", 20947: "Seal of Command"}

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
		name := strings.ToLower(a.Name)
		if w, ok := wfSpecials[name]; ok && !offHandGuids[a.Guid] {
			landed := float64(a.HitCount)
			if wfNoDamage[name] && a.HitCount == 0 && a.Uses != nil {
				landed = float64(max(*a.Uses-a.MissCount, 0))
			}
			if name == "mutilate" {
				w = 0.5 // both halves listed, one of them the off hand's
			}
			s.Specials += w * landed
		}
		switch {
		case a.Guid == 1:
			s.Melee += n
			s.MeleeLanded += a.HitCount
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
	// Landed hits that roll Windfury Totem: the main hand's white swings, the extra swings but
	// Windfury Totem's own, and the main hand specials (wfSpecials).
	WFEligible float64 `json:"wf_eligible"`
}

// wfEligible is the log's landed hits that roll Windfury Totem: the main hand's landed white
// swings and the main hand specials (Execute twice), off hand ones left out. The log's Melee
// holds both hands' swings, so the off hand's share comes from the sim: its off hand swings and
// its extra swings (Hand of Justice, Sword Specialization) per swing slot, where a slot is a
// main hand white swing or an on-next-swing attack. The weapon speeds set that ratio, and haste
// changes both hands alike. The extra swings are main hand swings and roll it too.
func wfEligible(ls *logSwings, ss *simSwings) float64 {
	white := float64(ls.MeleeLanded)
	if all := float64(ls.Melee); ls.Melee > 0 && ss != nil && ss.Slots > 0 && ss.OH > 0 {
		oh := ss.OH / ss.Slots
		extra := max(ss.Extra-ss.WFTotem, 0) / ss.Slots
		slots := (all + float64(ls.NextSwing)) / (1 + oh + extra)
		white = max(all-oh*slots, 0) * float64(ls.MeleeLanded) / all
	}
	return white + ls.Specials
}

// The auto attacks' metric tags (sim/core/attack.go): main hand, off hand, and the extra-attack split.
const (
	tagMH    = 1
	tagOH    = 2
	tagExtra = 3
)

func swingsFromMetrics(p *proto.UnitMetrics, iters int32, spellNames map[int32]string) *simSwings {
	s := &simSwings{}
	n := float64(iters)
	var mhLanded, extraLanded float64
	specials := map[string]map[int32]float64{} // landed by name and tag
	for _, a := range p.Actions {
		casts, landed := 0.0, 0.0
		for _, t := range a.Targets {
			casts += float64(t.Casts)
			landed += float64(t.Hits + t.Crits + t.Glances + t.Blocks + t.BlockedCrits + t.Crushes)
		}
		landed /= n
		if a.Id.GetOtherId() == proto.OtherAction_OtherActionAttack {
			switch a.Id.Tag {
			case tagMH:
				mhLanded += landed
			case tagExtra:
				extraLanded += landed
			}
		}
		if id := a.Id.GetSpellId(); id != 0 {
			name := spellNames[id]
			if n, ok := simSpellNames[id]; ok {
				name = n
			}
			if name := strings.ToLower(name); wfSpecials[name] > 0 {
				if specials[name] == nil {
					specials[name] = map[int32]float64{}
				}
				if name == "death mark" {
					// It always hits, and the sim counts no landing for the mark, only its casts.
					specials[name][a.Id.Tag] += casts / n
				} else {
					specials[name][a.Id.Tag] += landed
				}
			}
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
	// A spell's tags are its combo points (Eviscerate, Rupture), its off hand half (Mutilate's
	// and Whirlwind's tag 2, left out), Death Mark's detonation (tag 1, no proc mask, left out:
	// a one point Death Mark is rare) or, for the on-next-swing attacks and Judgement of Command,
	// the cast and the hit, of which the hit is the one with landings (the most of them).
	for name, tags := range specials {
		landed := 0.0
		for tag, n := range tags {
			switch {
			case tag == 2 && (name == "mutilate" || name == "whirlwind"):
			case tag == 1 && name == "death mark":
			case nextSwingNames[name] || name == "judgement of command":
				landed = max(landed, n)
			default:
				landed += n
			}
		}
		s.WFEligible += wfSpecials[name] * landed
	}
	s.WFEligible += mhLanded
	if s.Extra > 0 {
		s.WFEligible += extraLanded * max(s.Extra-s.WFTotem, 0) / s.Extra
	}
	return s
}
