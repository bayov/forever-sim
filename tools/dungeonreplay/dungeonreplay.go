// Package dungeonreplay turns the pull files of tools/dungeon_logs/extract.py into dungeon replay
// sims (Encounter.dungeon_replay, sim/core/dungeon_replay.go, docs/dungeon_healing_design.md).
//
// A visit's party becomes five slots: the logged healer's is our healer (raid index 0), and target
// dummies stand in for the other four with the health of their role at our level, from
// tools/dungeon_logs/health_curve.json. Each hit is scaled by our slot's max health over the
// logged member's, so it keeps its share of the target's health.
package dungeonreplay

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"google.golang.org/protobuf/encoding/protojson"
	googleProto "google.golang.org/protobuf/proto"
)

// DefaultDir is where extract.py writes the pull files.
func DefaultDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cache", "forever-sim", "dungeon_pulls")
}

// Visit is one dungeon visit's pull file. Hits and heals are arrays, by the fields Visit.HitFields
// and HealFields name.
type Visit struct {
	ID       string   `json:"id"`
	Log      string   `json:"log"`
	Dungeon  string   `json:"dungeon"`
	Start    string   `json:"start"`
	Level    int32    `json:"level"`
	Duration float64  `json:"duration"`
	Healer   *int     `json:"healer"`
	Tank     *int     `json:"tank"`
	Members  []Member `json:"members"`
	Pulls    []Pull   `json:"pulls"`
	// [at, member] in seconds from the visit's start.
	Deaths [][2]float64 `json:"deaths"`
	// The logged healer's mana when it cast: [at, mana, max].
	Mana [][3]float64 `json:"mana"`
}

type Member struct {
	Name      string  `json:"name"`
	Class     string  `json:"class"`
	Level     int32   `json:"level"`
	MaxHealth float64 `json:"max_health"`
	Slot      int     `json:"slot"`
	Role      string  `json:"role"`
	First     float64 `json:"first"`
	Last      float64 `json:"last"`
}

type Pull struct {
	Start    float64  `json:"start"`
	Duration float64  `json:"duration"`
	GapAfter *float64 `json:"gap_after"`
	Tank     *int     `json:"tank"`
	// [name, level, max health]
	Mobs [][]any `json:"mobs"`
	// at, member, amount, pre_mitigation, school, absorbed, blocked, resisted, overkill, crit, mob, kind
	Hits [][]float64 `json:"hits"`
	// at, target, spell_id, spell, amount, overheal, crit
	Heals      [][]any            `json:"heals"`
	OtherHeals map[string]float64 `json:"other_heals"`
	// The rest of the party's heals in the pull: [at, target, effective].
	OtherHealEvents [][3]float64 `json:"other_heal_events"`
	// Effective healing in the gap after the pull by target: the healer's, and the rest's.
	GapHeals      map[string]float64 `json:"gap_heals"`
	GapOtherHeals map[string]float64 `json:"gap_other_heals"`
	ManaBefore    []float64          `json:"mana_before"`
	ManaAfter     []float64          `json:"mana_after"`
}

// Hit fields by index.
const (
	HitAt = iota
	HitMember
	HitAmount
	HitPre
	HitSchool
	HitAbsorbed
	HitBlocked
	HitResisted
	HitOverkill
	HitCrit
	HitMob
	HitKind
)

// IndexEntry is a line of index.json.
type IndexEntry struct {
	ID          string  `json:"id"`
	Dungeon     string  `json:"dungeon"`
	Level       int32   `json:"level"`
	Minutes     float64 `json:"minutes"`
	Pulls       int     `json:"pulls"`
	Members     int     `json:"members"`
	HealerClass string  `json:"healer_class"`
	TankClass   string  `json:"tank_class"`
	Deaths      int     `json:"deaths"`
}

func LoadIndex(dir string) ([]IndexEntry, error) {
	var index []IndexEntry
	data, err := os.ReadFile(filepath.Join(dir, "index.json"))
	if err != nil {
		return nil, fmt.Errorf("%w (make it with uv run tools/dungeon_logs/extract.py)", err)
	}
	return index, json.Unmarshal(data, &index)
}

func LoadVisit(dir, id string) (*Visit, error) {
	data, err := os.ReadFile(filepath.Join(dir, "visits", id+".json"))
	if err != nil {
		return nil, err
	}
	v := &Visit{}
	return v, json.Unmarshal(data, v)
}

// HealthCurve is tools/dungeon_logs/health_curve.json: the party's max health by level.
type HealthCurve struct {
	Fit map[string]struct {
		A, B, C float64
	} `json:"fit"`
}

func LoadHealthCurve(path string) (*HealthCurve, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	c := &HealthCurve{}
	return c, json.Unmarshal(data, c)
}

// Health is a tank's or another member's max health at a level.
func (c *HealthCurve) Health(level int32, tank bool) float64 {
	role := "other"
	if tank {
		role = "tank"
	}
	f := c.Fit[role]
	l := float64(level)
	return f.A*l*l + f.B*l + f.C
}

// Options say how a visit is played.
type Options struct {
	// Our level, for the health of the dummies (Curve). 0 plays the logged health at ×1 (Unscaled).
	Level int32
	Curve *HealthCurve
	// Our healer's max health, to scale the hits on its slot. 0 keeps the logged healer's.
	HealerHealth float64
	// Plays every slot on a dummy (raid indexes 1 to 5) and the healer apart at 0, which takes no
	// hits: for checking the replay against the log with nobody healing.
	AllDummies bool
	// A max health for every dummy, in place of the logged or the curve's (validation).
	DummyHealth float64

	// Every hit times this (0 takes 1), and the rest of the party's heals with them.
	DamageScale float64
	// Leaves out the rest of the party's heals (OthersHeals).
	NoOtherHeals bool

	MaxGapSeconds, StartMana, DrinkBelow, DeathSeconds, WipeSeconds float64
	WipeRetries                                                     int32
}

// Slots of a visit: the members in each, the slot's role and its raid index.
type Slot struct {
	Members   []int
	Tank      bool
	Healer    bool
	RaidIndex int32
	MaxHealth float64
}

// Slots lays the visit's party out: the healer's slot at raid index 0, the others after it.
func Slots(v *Visit, o Options) []Slot {
	n := 0
	for _, m := range v.Members {
		n = max(n, m.Slot+1)
	}
	slots := make([]Slot, n)
	for i, m := range v.Members {
		s := &slots[m.Slot]
		s.Members = append(s.Members, i)
		if m.Role == "tank" {
			s.Tank = true
		}
		if m.Role == "healer" {
			s.Healer = true
		}
	}
	next := int32(1)
	for i := range slots {
		s := &slots[i]
		if s.Healer && !o.AllDummies {
			s.RaidIndex = 0
		} else {
			s.RaidIndex = next
			next++
		}
		first := v.Members[s.Members[0]]
		switch {
		case o.DummyHealth > 0:
			s.MaxHealth = o.DummyHealth
		case s.Healer && !o.AllDummies && o.HealerHealth > 0:
			s.MaxHealth = o.HealerHealth
		case o.Level > 0 && o.Curve != nil:
			s.MaxHealth = o.Curve.Health(o.Level, s.Tank)
		default:
			s.MaxHealth = first.MaxHealth
		}
	}
	return slots
}

// The log's school mask to the sim's school, by its lowest school.
func school(mask int) proto.SpellSchool {
	switch {
	case mask&1 != 0:
		return proto.SpellSchool_SpellSchoolPhysical
	case mask&2 != 0:
		return proto.SpellSchool_SpellSchoolHoly
	case mask&4 != 0:
		return proto.SpellSchool_SpellSchoolFire
	case mask&8 != 0:
		return proto.SpellSchool_SpellSchoolNature
	case mask&16 != 0:
		return proto.SpellSchool_SpellSchoolFrost
	case mask&32 != 0:
		return proto.SpellSchool_SpellSchoolShadow
	case mask&64 != 0:
		return proto.SpellSchool_SpellSchoolArcane
	}
	return proto.SpellSchool_SpellSchoolPhysical
}

// Replay is the visit as an Encounter.dungeon_replay. Each hit is what landed plus what shields
// took, scaled by its slot's max health over its member's logged one.
func Replay(v *Visit, o Options) *proto.DungeonReplay {
	slots := Slots(v, o)
	r := &proto.DungeonReplay{
		MaxGapSeconds: o.MaxGapSeconds,
		StartMana:     o.StartMana,
		DrinkBelow:    o.DrinkBelow,
		DeathSeconds:  o.DeathSeconds,
		WipeSeconds:   o.WipeSeconds,
		WipeRetries:   o.WipeRetries,
	}
	scale := make([]float64, len(v.Members))
	slotOf := make([]int, len(v.Members))
	for si, s := range slots {
		r.Slots = append(r.Slots, &proto.ReplaySlot{RaidIndex: s.RaidIndex, MaxHealth: s.MaxHealth, Tank: s.Tank})
		for _, mi := range s.Members {
			slotOf[mi] = si
			scale[mi] = 1
			if logged := v.Members[mi].MaxHealth; logged > 0 && o.DummyHealth == 0 {
				scale[mi] = s.MaxHealth / logged
			}
		}
	}
	dscale := o.DamageScale
	if dscale == 0 {
		dscale = 1
	}
	var fill []float64
	if !o.NoOtherHeals {
		fill = FillShares(v)
	}
	gap := 0.0
	for i, p := range v.Pulls {
		pull := &proto.ReplayPull{GapBeforeSeconds: gap, DurationSeconds: p.Duration}
		if i == 0 {
			pull.GapBeforeSeconds = 0
		}
		for _, h := range p.Hits {
			mi := int(h[HitMember])
			if mi < 0 || mi >= len(v.Members) {
				continue
			}
			amount := (h[HitAmount] + h[HitAbsorbed]) * scale[mi] * dscale
			if amount <= 0 {
				continue
			}
			pull.Hits = append(pull.Hits, &proto.ReplayHit{
				AtSeconds:     h[HitAt],
				Slot:          int32(slotOf[mi]),
				Amount:        amount,
				PreMitigation: (h[HitPre] + h[HitAbsorbed]) * scale[mi] * dscale,
				School:        school(int(h[HitSchool])),
				Melee:         h[HitKind] == 0,
			})
		}
		sort.SliceStable(pull.Hits, func(a, b int) bool { return pull.Hits[a].AtSeconds < pull.Hits[b].AtSeconds })
		if !o.NoOtherHeals {
			pull.Heals = othersHeals(v, p, fill, scale, slotOf, dscale)
		}
		r.Pulls = append(r.Pulls, pull)
		gap = 0
		if p.GapAfter != nil {
			gap = *p.GapAfter
		}
	}
	return r
}

// Request is a sim of the replay with this healer: the healer in the first party, target dummies
// for the rest of the party, and one mob that deals the hits and does nothing else.
func Request(healer *proto.Player, replay *proto.DungeonReplay, iterations int32, seed int64) *proto.RaidSimRequest {
	healer = googleProto.Clone(healer).(*proto.Player)
	healer.HealAssignment = nil
	dummies := int32(0)
	var tanks []*proto.UnitReference
	length := 0.0
	for _, s := range replay.Slots {
		if s.RaidIndex != 0 {
			dummies++
		}
		if s.Tank {
			tanks = append(tanks, &proto.UnitReference{Type: proto.UnitReference_Player, Index: s.RaidIndex})
		}
	}
	for _, p := range replay.Pulls {
		length += p.DurationSeconds + p.GapBeforeSeconds
	}
	parties := []*proto.Party{{Players: []*proto.Player{healer}}}
	if dummies > 4 {
		parties = append(parties, &proto.Party{})
	}
	replay.HealerIndex = 0
	level := healer.Level
	if level == 0 {
		level = 60
	}
	return &proto.RaidSimRequest{
		Raid: &proto.Raid{
			Parties:          parties,
			NumActiveParties: int32(len(parties)),
			TargetDummies:    dummies,
			Tanks:            tanks,
			Buffs:            &proto.RaidBuffs{},
			Debuffs:          &proto.Debuffs{},
		},
		Encounter: &proto.Encounter{
			// Long enough for every pull, the logged gaps and the waits: the replay ends the fight.
			Duration:    math.Ceil(length*2 + 7200),
			TrackHealth: true,
			OutsideRaid: true,
			Targets: []*proto.Target{{
				Name:      "Logged mobs",
				Level:     level + 2,
				MobType:   proto.MobType_MobTypeHumanoid,
				Stats:     []float64{},
				TankIndex: -1,
			}},
			DungeonReplay: replay,
		},
		SimOptions: &proto.SimOptions{Iterations: iterations, RandomSeed: seed},
	}
}

// HealerStats is the healer's final stats in that request (by proto.Stat).
func HealerStats(req *proto.RaidSimRequest) ([]float64, error) {
	res := core.ComputeStats(&proto.ComputeStatsRequest{Raid: req.Raid, Encounter: req.Encounter})
	if res.ErrorResult != "" {
		return nil, fmt.Errorf("%s", res.ErrorResult)
	}
	return res.RaidStats.Parties[0].Players[0].FinalStats.Stats, nil
}

// FillShares is, for each member, the share of its damage that came back in the log without a
// heal we see: not the logged healer's heals or its gap heals, not the shields' absorbs, not the
// rest of the party's heals, and not the health its deaths took. Over the Priest-healed visits
// this is about nothing. It's large where the party was half of a raid (Blackrock Spire's 10
// players: heals from outside the party aren't in the party's log), so there the rest of the
// party heals it back too. At most 0.9.
func FillShares(v *Visit) []float64 {
	damage := make([]float64, len(v.Members))
	back := make([]float64, len(v.Members))
	add := func(m map[string]float64) {
		for k, x := range m {
			var mi int
			if _, err := fmt.Sscan(k, &mi); err == nil && mi >= 0 && mi < len(back) {
				back[mi] += x
			}
		}
	}
	for _, p := range v.Pulls {
		for _, h := range p.Hits {
			if mi := int(h[HitMember]); mi >= 0 && mi < len(damage) {
				damage[mi] += h[HitAmount] + h[HitAbsorbed]
				back[mi] += h[HitAbsorbed]
			}
		}
		for _, h := range p.Heals {
			if mi, ok := h[1].(float64); ok && int(mi) < len(back) {
				back[int(mi)] += num(h[4]) - num(h[5])
			}
		}
		add(p.OtherHeals)
		add(p.GapHeals)
		add(p.GapOtherHeals)
	}
	for _, d := range v.Deaths {
		if mi := int(d[1]); mi >= 0 && mi < len(back) {
			back[mi] += v.Members[mi].MaxHealth
		}
	}
	shares := make([]float64, len(v.Members))
	for i := range shares {
		if damage[i] > 0 {
			shares[i] = max(0, min(0.9, (damage[i]-back[i])/damage[i]))
		}
	}
	return shares
}

func num(x any) float64 {
	f, _ := x.(float64)
	return f
}

// othersHeals is the rest of the party's healing in a pull, as the replay lands it: their logged
// heals at their times, their heals in the gap after it 1 second after the pull, and each
// member's fill share (FillShares) of every hit on it 2 seconds after the hit, in 2 second lumps.
// Scaled as the hits are.
func othersHeals(v *Visit, p Pull, fill, scale []float64, slotOf []int, dscale float64) []*proto.ReplayHeal {
	var heals []*proto.ReplayHeal
	for _, h := range p.OtherHealEvents {
		mi := int(h[1])
		if mi < 0 || mi >= len(v.Members) || h[2] <= 0 {
			continue
		}
		heals = append(heals, &proto.ReplayHeal{AtSeconds: max(h[0], 0), Slot: int32(slotOf[mi]), Amount: h[2] * scale[mi] * dscale})
	}
	for k, x := range p.GapOtherHeals {
		var mi int
		if _, err := fmt.Sscan(k, &mi); err != nil || mi < 0 || mi >= len(v.Members) || x <= 0 {
			continue
		}
		heals = append(heals, &proto.ReplayHeal{AtSeconds: p.Duration + 1, Slot: int32(slotOf[mi]), Amount: x * scale[mi] * dscale})
	}
	type lump struct {
		slot int32
		at   int
	}
	lumps := map[lump]float64{}
	for _, h := range p.Hits {
		mi := int(h[HitMember])
		if mi < 0 || mi >= len(v.Members) || fill[mi] == 0 {
			continue
		}
		at := int((h[HitAt]+2)/2) * 2
		lumps[lump{int32(slotOf[mi]), at}] += (h[HitAmount] + h[HitAbsorbed]) * fill[mi] * scale[mi] * dscale
	}
	for l, x := range lumps {
		heals = append(heals, &proto.ReplayHeal{AtSeconds: float64(l.at), Slot: l.slot, Amount: x})
	}
	sort.SliceStable(heals, func(a, b int) bool {
		if heals[a].AtSeconds != heals[b].AtSeconds {
			return heals[a].AtSeconds < heals[b].AtSeconds
		}
		return heals[a].Slot < heals[b].Slot
	})
	return heals
}

// LoggedHealing is what the logged healer gave in each pull and the gap after it, scaled as the
// replay's hits are: its effective heals, what shields absorbed on the party in the pull (the
// healer's Power Word: Shield, mostly), and its heals in the gap. Validation 2 holds our healer's
// DungeonReplayMetrics.pull_healing against it.
func LoggedHealing(v *Visit, o Options) []float64 {
	slots := Slots(v, o)
	scale := make([]float64, len(v.Members))
	for _, s := range slots {
		for _, mi := range s.Members {
			scale[mi] = 1
			if logged := v.Members[mi].MaxHealth; logged > 0 && o.DummyHealth == 0 {
				scale[mi] = s.MaxHealth / logged
			}
		}
	}
	dscale := o.DamageScale
	if dscale == 0 {
		dscale = 1
	}
	out := make([]float64, len(v.Pulls))
	for i, p := range v.Pulls {
		for _, h := range p.Hits {
			if mi := int(h[HitMember]); mi >= 0 && mi < len(scale) {
				out[i] += h[HitAbsorbed] * scale[mi]
			}
		}
		for _, h := range p.Heals {
			if mi, ok := h[1].(float64); ok && int(mi) < len(scale) {
				out[i] += (num(h[4]) - num(h[5])) * scale[int(mi)]
			}
		}
		for k, x := range p.GapHeals {
			var mi int
			if _, err := fmt.Sscan(k, &mi); err == nil && mi >= 0 && mi < len(scale) {
				out[i] += x * scale[mi]
			}
		}
		out[i] *= dscale
	}
	return out
}

// LoadPriest is the first player of a levelingplan level request (levelingplan -in CONFIG
// -level-requests DIR writes DIR/level_NN.json).
func LoadPriest(path string) (*proto.Player, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	req := &proto.RaidSimRequest{}
	if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(data, req); err != nil {
		return nil, err
	}
	return req.Raid.Parties[0].Players[0], nil
}
