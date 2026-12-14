package dungeonreplay

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/priest"
	"google.golang.org/protobuf/encoding/protojson"
)

// The dungeon healing rotations, holy_dungeon and disc_dungeon (docs/dungeon_healing_design.md,
// "The Priest"). They're made for a level, since the heals bind the top 4 ranks known there (the
// user's ruling of 2026-11-02: at most 4 bound ranks a heal, each on its own missing-health
// condition), and for the replay's party: the healer at raid index 0 and the other four at 1 to 4.
//
// Holy, top first:
//
//  1. Flash Heal on anyone under 30% (Heal before Flash Heal is known at 20).
//  2. Power Word: Shield on anyone under 30% (Weakened Soul keeps it to once in 15 sec).
//  3. Prayer of Mending on the tank whenever it's ready and the tank is hurt.
//  4. Under 50% the tank gets the biggest heal we know, after Inner Focus (and Power Infusion
//     for Discipline) when the heal's whole amount is missing.
//  5. Renew on the tank under 80%.
//  6. Prayer of Healing when 3 or more of the party are under 75%, after Inner Focus when 4 are
//     under 60%.
//  7. Greater Heal, Heal or Lesser Heal on the tank, the biggest whose heal its missing health
//     covers twice (APLKnobs.Covers).
//  8. Renew on any other member under 70% who has none.
//  9. The same deficit heals on the most hurt member.
//
// Discipline is the same with Power Word: Shield on the tank whenever Weakened Soul is off (so
// before the pull's hits too) while mana is over 35% or the tank under 70%, Penance on the tank,
// then the most hurt, whenever its heal is all missing, and no Prayer of Mending (the route has
// no 31 point Holy talent).
//
// Neither Smites or wands (the user's default: heal only). Drinking between pulls is the
// replay's (DungeonReplay.drink_below, start_mana).
//
// DungeonAPL plays the knobs phase 5 searched for each route every 5 levels (TunedKnobs,
// tuned_knobs.json): the thresholds above and which ranks each heal binds (RankSet). They wait
// for more missing health than the defaults, bind lower ranks of Renew and Prayer of Mending, and
// save mana under 35%. DefaultKnobs are phase 2's, tuned by hand.

// RankSet is which ranks of a heal the rotation binds: N ranks, from Skip below the top rank known
// at the level (0 the top). When Skip passes the lowest rank, the lowest is bound.
type RankSet struct {
	Skip, N int
}

func pickRanks(ranks []priestRank, level int32, set RankSet) []int32 {
	var known []int32
	for i := len(ranks) - 1; i >= 1; i-- {
		if ranks[i].LearnLevel() <= level {
			known = append(known, ranks[i].SpellID())
		}
	}
	if len(known) == 0 || set.N <= 0 {
		return nil
	}
	from := min(set.Skip, len(known)-1)
	return known[from:min(from+set.N, len(known))]
}

type priestRank interface {
	SpellID() int32
	LearnLevel() int32
}

func asRanks[T priestRank](ranks []T) []priestRank {
	out := make([]priestRank, len(ranks))
	for i, r := range ranks {
		out[i] = r
	}
	return out
}

const (
	innerFocusID    = 14751
	powerInfusionID = 10060
)

// APLKnobs are the rotations' thresholds, as shares of health or mana.
type APLKnobs struct {
	Urgent         float64 // Flash Heal on anyone under this
	ShieldAny      float64 // Power Word: Shield on anyone under this
	DiscShieldMana float64 // Discipline shields the tank whenever it can over this much mana
	DiscShieldTank float64 // or when the tank is under this
	Big            float64 // the tank under this gets the biggest heal
	TankRenew      float64 // Renew on the tank under this
	OtherRenew     float64 // Renew on the others under this
	PoH            float64 // Prayer of Healing on 3 under this
	Covers         float64 // a deficit heal when the missing health is this share of its heal
	// Penance when the missing health is this share of its heal. 0 takes 1 before Forever's
	// 2026-12-15 tuning and 0.35 after it (APLKnobs.penance).
	Penance float64
	// Under this much mana, Renew goes only on the tank and the deficit heals skip Greater Heal
	// and Flash Heal (0 never).
	LowMana float64
	// Leaves Lesser Heal out once Heal is known (16).
	NoLesserHeal bool

	// Phase 4 and 5 (2026-12-14): the deficit heals on the tank wait for this share of their heal
	// missing (0 takes Covers), and Greater Heal for this share (0 takes the tank's).
	CoversTank, CoversGreater float64
	// Prayer of Mending on the tank whenever it's ready, hurt or not (logged Priests do).
	PoMAlways bool
	// Flash Heal's bound ranks heal by deficit too, after the slower heals.
	FlashDeficit bool
	// Keeps Lesser Heal once Greater Heal is known (40).
	KeepLesser bool
	// The ranks bound: N from Skip below the top known (RankSet). An empty set takes the
	// default: the top 4 of Heal, Greater Heal and Flash Heal (Flash Heal's top one for the
	// urgent line), and the top one of the rest.
	Heal, Greater, Lesser, Flash                         RankSet
	RenewDown, ShieldDown, PoHDown, PenanceDown, PoMDown int
}

func (s RankSet) or(def RankSet) RankSet {
	if s.N == 0 && s.Skip == 0 {
		return def
	}
	return s
}

// penance is the Penance knob. Once Forever's 2026-12-15 tuning doubles Penance's heal
// (core.ForeverDec15Tuning), waiting for all of it to be missing left Penance at a third of its
// casts. Tuned by hand at 30 to 60 (2026-12-14): 1, 0.7, 0.5, 0.35 and 0.25 lost 4630, 4366,
// 4273, 4194 and 4368 s/h summed over 30, 40, 50 and 60 at ×1 and ×0.7.
func (k APLKnobs) penance() float64 {
	switch {
	case k.Penance != 0:
		return k.Penance
	case core.ForeverChangeLive(core.ForeverDec15Tuning):
		return 0.35
	}
	return 1
}

// DefaultKnobs are phase 2's knobs, tuned by hand at 30, 50 and 60 (2026-12-14), and what the
// tuned knobs change (TunedKnobs). The leveling Priest runs out of mana, so the deficit heals wait for twice their heal missing (Renew, Prayer
// of Mending and the rest of the party's heals fill much of it): that lost 15 to 30% less time
// than 0.9, and 2.5 no better. Renew on the tank under 80% and on the others under 70%, and
// Power Word: Shield on anyone under 30%, gained a little each.
var DefaultKnobs = APLKnobs{Urgent: 0.3, ShieldAny: 0.3, DiscShieldMana: 0.35, DiscShieldTank: 0.7, Big: 0.5,
	TankRenew: 0.8, OtherRenew: 0.7, PoH: 0.75, Covers: 2}

// DungeonAPL is holy_dungeon (disc false) or disc_dungeon at a level, for a party of the healer
// and members at raid indexes 1 to others, with the knobs tuned for that level (TunedKnobs).
func DungeonAPL(disc bool, level int32, others int) *proto.APLRotation {
	return DungeonAPLWith(disc, level, others, TunedKnobs(disc, level))
}

// tuned_knobs.json holds the knobs phase 5's search (dungeonbench -search, 2026-12-14) found best
// for each route every 5 levels, as changes to DefaultKnobs.
//
//go:embed tuned_knobs.json
var tunedKnobsJSON []byte

// TunedKnobs are the searched knobs of the route at the tuned level at or below ours (the lowest
// tuned level below that). Without a tuned level they are DefaultKnobs.
func TunedKnobs(disc bool, level int32) APLKnobs {
	var file map[string]map[string]json.RawMessage
	if err := json.Unmarshal(tunedKnobsJSON, &file); err != nil {
		panic(err)
	}
	route := "holy"
	if disc {
		route = "disc"
	}
	best, bestLevel := json.RawMessage(nil), int32(-1)
	lowest, lowestLevel := json.RawMessage(nil), int32(1000)
	for key, raw := range file[route] {
		var l int32
		fmt.Sscan(key, &l)
		if l <= level && l > bestLevel {
			best, bestLevel = raw, l
		}
		if l < lowestLevel {
			lowest, lowestLevel = raw, l
		}
	}
	if best == nil {
		best = lowest
	}
	k := DefaultKnobs
	if best != nil {
		if err := json.Unmarshal(best, &k); err != nil {
			panic(err)
		}
	}
	return k
}

// DungeonAPLWith is DungeonAPL with other knobs.
func DungeonAPLWith(disc bool, level int32, others int, k APLKnobs) *proto.APLRotation {
	b := &aplBuilder{}
	flash := pickRanks(asRanks(priest.FlashHealRanks), level, k.Flash.or(RankSet{N: 4}))
	greater := pickRanks(asRanks(priest.GreaterHealRanks), level, k.Greater.or(RankSet{N: 4}))
	heal := pickRanks(asRanks(priest.HealRanks), level, k.Heal.or(RankSet{N: 4}))
	lesser := pickRanks(asRanks(priest.LesserHealRanks), level, k.Lesser.or(RankSet{N: 1}))
	// Lesser Heal goes once Greater Heal comes (40): by then its rank 3 heals with a tenth of
	// our +healing (downranking), and it would take a third of the healing at 40 to 60.
	if len(greater) > 0 && !k.KeepLesser || len(heal) > 0 && k.NoLesserHeal {
		lesser = nil
	}
	renew := pickRanks(asRanks(priest.RenewRanks), level, RankSet{Skip: k.RenewDown, N: 1})
	shield := pickRanks(asRanks(priest.PowerWordShieldRanks), level, RankSet{Skip: k.ShieldDown, N: 1})
	poh := pickRanks(asRanks(priest.PrayerOfHealingRanks), level, RankSet{Skip: k.PoHDown, N: 1})
	pom := pickRanks(asRanks(priest.PrayerOfMendingRanks), level, RankSet{Skip: k.PoMDown, N: 1})
	var penance []int32
	var knownPenance []int32
	for r := len(priest.PenanceSpellId) - 1; r >= 1; r-- {
		if int32(priest.PenanceLevel[r]) <= level {
			knownPenance = append(knownPenance, priest.PenanceSpellId[r])
		}
	}
	if len(knownPenance) > 0 {
		penance = []int32{knownPenance[min(k.PenanceDown, len(knownPenance)-1)]}
	}
	coversTank := k.Covers
	if k.CoversTank > 0 {
		coversTank = k.CoversTank
	}
	coversGreater := coversTank
	if k.CoversGreater > 0 {
		coversGreater = k.CoversGreater
	}
	isGreater := map[int32]bool{}
	for _, id := range greater {
		isGreater[id] = true
	}

	tank := unit("Tank", 0)
	lowest := unit("LowestHealth", 0)
	hurt := unit("MostHurt", 0)
	party := []string{unit("Player", 0)}
	for i := 1; i <= others; i++ {
		party = append(party, unit("Player", i))
	}
	tankHurt := func(share float64) string { return b.under(tank, share) }

	// 1. Urgent.
	urgent := flash
	if len(urgent) == 0 {
		urgent = append(append([]int32{}, heal...), lesser...)
	}
	if len(urgent) > 0 {
		b.cast(urgent[0], lowest, b.under(lowest, k.Urgent), "Flash Heal on anyone in danger")
	}
	if len(shield) > 0 {
		b.cast(shield[0], lowest, b.under(lowest, k.ShieldAny), "Power Word: Shield on anyone in danger")
		if disc {
			b.cast(shield[0], tank, or(b.manaOver(k.DiscShieldMana), tankHurt(k.DiscShieldTank)),
				"Discipline: Power Word: Shield on the tank whenever Weakened Soul is off, so before the hits")
		}
	}
	if len(pom) > 0 {
		cond := tankHurt(0.98)
		if k.PoMAlways {
			cond = b.alive(tank)
		}
		b.cast(pom[0], tank, cond, "Prayer of Mending on the tank whenever it's ready")
	}

	// 4. The tank under 50%: the biggest heal, after Inner Focus (and Power Infusion).
	big := append(append(append([]int32{}, greater...), heal...), lesser...)
	if len(big) > 0 {
		covers := and(tankHurt(k.Big), b.covers(tank, big[0], 1))
		if disc {
			b.castSelf(powerInfusionID, covers, "Power Infusion before the big heal")
		}
		b.castSelf(innerFocusID, covers, "Inner Focus before the big heal")
		b.cast(big[0], tank, tankHurt(k.Big), "The tank in danger: the biggest heal")
	}
	if disc {
		for _, id := range penance {
			b.cast(id, tank, b.covers(tank, id, k.penance()), "Penance on the tank when its heal is missing")
		}
	}
	if len(renew) > 0 {
		b.cast(renew[0], tank, and(tankHurt(k.TankRenew), not(b.dot(renew[0], tank))), "Renew on the tank")
	}
	if len(poh) > 0 {
		self := unit("Self", 0)
		b.castSelf(innerFocusID, b.atLeast(party, 4, 0.6), "Inner Focus before Prayer of Healing on 4 hurt")
		b.cast(poh[0], self, b.atLeast(party, 3, k.PoH), "Prayer of Healing on 3 or more hurt")
	}
	lowMana := `{"const":{"val":"false"}}`
	if k.LowMana > 0 {
		lowMana = not(b.manaOver(k.LowMana))
	}
	expensive := map[int32]bool{}
	for _, id := range append(append([]int32{}, greater...), flash...) {
		expensive[id] = true
	}
	deficit := func(u string, id int32, share float64) string {
		if expensive[id] {
			return and(not(lowMana), b.covers(u, id, share))
		}
		return b.covers(u, id, share)
	}
	tankShare := func(id int32) float64 {
		if isGreater[id] {
			return coversGreater
		}
		return coversTank
	}
	if k.FlashDeficit {
		big = append(big, flash...)
	}
	for _, id := range big {
		b.cast(id, tank, deficit(tank, id, tankShare(id)), "The tank by deficit")
	}
	for i, p := range party {
		if i == 1 || len(renew) == 0 {
			continue // the tank is at raid index 1
		}
		b.cast(renew[0], p, and(not(lowMana), b.alive(p), b.under(p, k.OtherRenew), not(b.dot(renew[0], p))), "Renew on the others who are hurt")
	}
	if disc {
		for _, id := range penance {
			b.cast(id, hurt, b.covers(hurt, id, k.penance()), "Penance on the most hurt")
		}
	}
	small := append(append(append([]int32{}, heal...), lesser...), greater...)
	if k.FlashDeficit {
		small = append(small, flash...)
	}
	for _, id := range small {
		b.cast(id, hurt, deficit(hurt, id, k.Covers), "The most hurt by deficit")
	}
	return &proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: b.list}
}

type aplBuilder struct {
	list []*proto.APLListItem
}

func unit(kind string, index int) string {
	if kind == "Player" {
		return fmt.Sprintf(`{"type":"Player","index":%d}`, index)
	}
	return fmt.Sprintf(`{"type":%q}`, kind)
}

func (b *aplBuilder) add(item string) {
	parsed := &proto.APLListItem{}
	if err := protojson.Unmarshal([]byte(item), parsed); err != nil {
		panic(fmt.Sprintf("%v: %s", err, item))
	}
	b.list = append(b.list, parsed)
}

func notes(s string) string {
	data, _ := json.Marshal(s)
	return string(data)
}

func (b *aplBuilder) cast(id int32, target, cond, note string) {
	b.add(fmt.Sprintf(`{"action":{"castSpell":{"spellId":{"spellId":%d},"target":%s},"condition":%s},"notes":%s}`, id, target, cond, notes(note)))
}

func (b *aplBuilder) castSelf(id int32, cond, note string) {
	b.add(fmt.Sprintf(`{"action":{"castSpell":{"spellId":{"spellId":%d}},"condition":%s},"notes":%s}`, id, cond, notes(note)))
}

func (b *aplBuilder) under(u string, share float64) string {
	return fmt.Sprintf(`{"cmp":{"op":"OpLt","lhs":{"currentHealthPercent":{"sourceUnit":%s}},"rhs":{"const":{"val":"%g"}}}}`, u, share)
}

func (b *aplBuilder) alive(u string) string {
	return fmt.Sprintf(`{"cmp":{"op":"OpGt","lhs":{"currentHealth":{"sourceUnit":%s}},"rhs":{"const":{"val":"0"}}}}`, u)
}

func (b *aplBuilder) manaOver(share float64) string {
	return fmt.Sprintf(`{"cmp":{"op":"OpGt","lhs":{"currentManaPercent":{}},"rhs":{"const":{"val":"%g"}}}}`, share)
}

func (b *aplBuilder) dot(id int32, u string) string {
	return fmt.Sprintf(`{"dotIsActive":{"spellId":{"spellId":%d},"targetUnit":%s}}`, id, u)
}

// covers: u's missing health is at least share of the spell's expected heal on it.
func (b *aplBuilder) covers(u string, id int32, share float64) string {
	return fmt.Sprintf(`{"cmp":{"op":"OpGe","lhs":{"healthMissing":{"sourceUnit":%s}},"rhs":{"math":{"op":"OpMul","lhs":{"spellExpectedHealing":{"spellId":{"spellId":%d},"targetUnit":%s}},"rhs":{"const":{"val":"%g"}}}}}}`,
		u, id, u, share)
}

// atLeast: n or more of the party are alive and under share of their health. The APL has no
// count, so it's an or of every n-member group.
func (b *aplBuilder) atLeast(party []string, n int, share float64) string {
	var groups []string
	var pick func(start int, chosen []string)
	pick = func(start int, chosen []string) {
		if len(chosen) == n {
			var conds []string
			for _, u := range chosen {
				conds = append(conds, b.alive(u), b.under(u, share))
			}
			groups = append(groups, and(conds...))
			return
		}
		for i := start; i < len(party); i++ {
			pick(i+1, append(chosen, party[i]))
		}
	}
	pick(0, nil)
	if len(groups) == 0 {
		return `{"const":{"val":"false"}}`
	}
	return or(groups...)
}

func and(vals ...string) string {
	return fmt.Sprintf(`{"and":{"vals":[%s]}}`, strings.Join(vals, ","))
}

func or(vals ...string) string {
	return fmt.Sprintf(`{"or":{"vals":[%s]}}`, strings.Join(vals, ","))
}

func not(val string) string {
	return fmt.Sprintf(`{"not":{"val":%s}}`, val)
}
