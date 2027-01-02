// Package tankscore is the tank optimizer's objective (docs/tank_sim.md, The optimizer's
// objective), shared by tools/tankbench and rotopt's -tank: the encounter files
// (tools/encounters), setting a request up to score its first player as the tank, and the score.
//
// The score is ScoreScale × (threat members × f(SafeDPS) − w × DPS slot × healing needed / HealerHPS): the
// bracket is raid DPS, and the frozen ScoreScale puts a good set near a DPS spec's numbers,
// with f(x) = E[min(x, D)], D the threat the hungriest DPS members need (ThreatNeeds). A healer on the
// tank costs one DPS slot, and each point of SafeDPS frees the DPS of the raid members close to the
// tank's threat as often as one of them needs it, so threat past every need earns nothing. SafeDPS
// is its 5th percentile over the fights, a bad case like healing needed's 95th. The presets weigh
// survival by w: Max threat 1/3, Balanced 1, Max survival 3 (the user's ruling, 2026-11-02). Only
// gaps between two scores mean anything: the zero point is arbitrary.
//
// The "+dps" presets and max-dps also count the tank's own damage, and keep every set a tank (the floors
// of Objective.Floors), so each values survival, threat and damage and only the emphasis moves (the user's
// ruling, 2027-01-01).
package tankscore

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"sort"
	"strconv"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"google.golang.org/protobuf/encoding/protojson"
	googleProto "google.golang.org/protobuf/proto"
)

// Presets are the survival weights of the three tank presets.
var Presets = map[string]float64{"max-threat": 1.0 / 3, "balanced": 1, "max-survival": 3}

// Weights are what a preset weighs next to threat, which counts once in all of them.
type Weights struct {
	Survival float64 // w, the survival weight
	OwnDps   float64 // the tank's own DPS, 1 is at its full value in raid DPS
	Floors   bool    // Objective.Floors
}

// AllGoals are the presets that value survival, threat and the tank's own DPS: balanced counts the three at
// their value in raid DPS, and each other one counts its own goal three times the other two. The lists of
// Protection Warrior, bear and Protection Paladin use them (tankPreset in tools/rotopt/phase0_specs.json), the
// Warden still Presets: no Warden set meets Floors' healing limit at Dusksong.
var AllGoals = map[string]Weights{
	"balanced+dps":     {Survival: 1, OwnDps: 1, Floors: true},
	"max-threat+dps":   {Survival: 1.0 / 3, OwnDps: 1.0 / 3, Floors: true},
	"max-survival+dps": {Survival: 3, OwnDps: 1, Floors: true},
	"max-dps":          {Survival: 1, OwnDps: 3, Floors: true},
}

// PresetWeights are the weights of a preset of either table by its name, or of a bare survival weight.
func PresetWeights(name string) (Weights, error) {
	if w, ok := AllGoals[name]; ok {
		return w, nil
	}
	if w, ok := Presets[name]; ok {
		return Weights{Survival: w}, nil
	}
	w, err := strconv.ParseFloat(name, 64)
	if err != nil {
		return Weights{}, fmt.Errorf("no tank preset or survival weight %q", name)
	}
	return Weights{Survival: w}, nil
}

// floorPrice is how many times its usual price each point past a floor costs (Objective.Floors): steep enough
// that no set goes past one for damage, and finite so a search starting past it climbs back.
const floorPrice = 10

// HealerHPS is one healer's effective healing per second on a tank: what a point of healing needed
// costs, one DPS slot for every HealerHPS (Objective.HealerEach). One number for every boss: the
// encounter files' hpsEach (170 to 212) is the logs' healing on the tank split over however many
// healers had 5% of it, a headcount artifact, not what a healer can do (the tank score audit,
// 2026-12-13). This is the healing sim's tank healers' useful HPS at the bosses' own damage, the
// median of its five tank-healer presets (Restoration Shaman's 599; the others 575 to 730, the DPS
// Report's Healing mode, run 20261213-27010c8), rounded. The encounters' hpsEach stays the stand-in
// healer's stream, the healing those raids put on their tank (Healing.Model).
const HealerHPS float64 = 600

// SafeShare is the share of fights SafeDPS is the bad case of: its 5th percentile, so a raid's
// top DPS holds back to it in all but 1 fight in 20, as healing needed is the healing the tank
// lives on in all but 1 fight in 20.
const SafeShare = 0.05

// Encounter is a tank encounter file (tools/encounters/README.md).
type Encounter struct {
	Name    string          `json:"name"`
	Source  string          `json:"source"`
	Notes   string          `json:"notes"`
	Raw     json.RawMessage `json:"encounter"`
	Healing *Healing        `json:"healing"`
	// The logs' tank swaps, when the file has them.
	TankSwaps *TankSwaps `json:"tankSwaps"`
	// The logs' healing on the main tank in each state, when the file has it.
	ReactiveHealing *ReactiveHealing `json:"reactiveHealing"`

	Encounter *proto.Encounter `json:"-"`
}

// ReactiveHealing is the healing the logs' raids put on their main tank a second, with overheal, in
// each of its states over the kill (wclcli.py's heal_states): tanking the boss and bleeding, tanking
// clean, off the boss and bleeding, off the boss. Real healers react, so a tank that takes a bite
// and its bleed gets more. The tank bench's death chance replays its stand-in heals at these rates
// (HealingModel.reactive); "healing needed" stays on the flat stream, to compare builds.
type ReactiveHealing struct {
	Tanking         float64 `json:"tanking"`
	TankingBleeding float64 `json:"tankingBleeding"`
	Off             float64 `json:"off"`
	OffBleeding     float64 `json:"offBleeding"`
	// The bleeds whose ticks make the tank bleeding.
	BleedSpellIds []int32 `json:"bleedSpellIds"`
	Source        string  `json:"source"`
}

// Model is the rates as the engine takes them, or nil without both a tanking and an off rate.
func (r *ReactiveHealing) Model() *proto.ReactiveHealing {
	if r == nil || r.Tanking <= 0 || r.Off <= 0 {
		return nil
	}
	return &proto.ReactiveHealing{Tanking: r.Tanking, TankingBleeding: r.TankingBleeding, Off: r.Off,
		OffBleeding: r.OffBleeding, BleedSpellIds: r.BleedSpellIds}
}

// HealingModel is the stand-in stream for h (Healing.Model) with the encounter's reactive rates, the
// logs' healing in each state, when the file has them: the bench's badge deaths and the swap
// handoffs' health (sim/core/tank_swap_stretches.go) run at those. Every tank score's setup uses it,
// so rotopt, abtest and the bench score the same fight.
func (e *Encounter) HealingModel(h Healing) *proto.HealingModel {
	m := h.Model()
	if e != nil {
		m.Reactive = e.ReactiveHealing.Model()
	}
	return m
}

// DiesAtLogsHealing is the share of iterations the tank died in with its stand-in heals at the logs'
// reactive rates (ReactiveHealing): its least scale of them over 1. ok is whether the run had them.
func DiesAtLogsHealing(m *proto.UnitMetrics) (float64, bool) {
	d := m.GetTankScore().GetSurviveScale()
	if len(d) == 0 {
		return 0, false
	}
	n := 0
	for _, k := range d {
		if k > 1 {
			n++
		}
	}
	return float64(n) / float64(len(d)), true
}

// Survival is each iteration's least healing it lives through and what one unit of it is in HPS:
// the stand-in HPS and 1 on a boss with the flat stream; on one with the logs' reactive rates the
// scale k of them and the rates' mean over the fights (TankScore.survive_scale, reactive_hps), so
// healing needed is k's quantile times that mean (docs/tank_sim.md, Healing needed).
func Survival(ts *proto.TankScore) (values []float64, perUnit float64) {
	if k := ts.GetSurviveScale(); len(k) > 0 {
		sum := 0.0
		for _, r := range ts.GetReactiveHps() {
			sum += r
		}
		return k, sum / float64(max(1, len(ts.GetReactiveHps())))
	}
	return ts.GetSurviveHps(), 1
}

// TankSwaps is an encounter file's tank swap figures from the logs (tools/encounters/README.md), each
// [10th, 50th, 90th] percentile over the kills: the kills' lengths, his stretches on one tank and
// the gaps between them, when he melees nobody, and the main tank's share of his melee.
type TankSwaps struct {
	KillSeconds    []float64 `json:"killSeconds"`
	StretchSeconds []float64 `json:"stretchSeconds"`
	GapSeconds     []float64 `json:"gapSeconds"`
	MeleeSeconds   []float64 `json:"meleeSeconds"`
	MainTankShare  float64   `json:"mainTankShare"`
	// The health share under which a stretch's tank hands him over at once
	// (Target.tank_swap_handoff_health), 0 for none.
	HandoffBelow float64 `json:"handoffBelow"`
}

// SwapFight sets a fight whose boss trades tanks (a target's tank_swap_seconds) to the whole kill,
// each iteration's length drawn from the logs' 10th, 50th and 90th percentile kills (Encounter.
// duration_quantiles: skewed like the logs', where a uniform ± half their spread had 0.8 of it), and has
// the boss trade the two tanks (SwapTanks) the way the logs' raids did: a stretch on one tank, a gap
// on nobody, the next stretch on the main tank with the logs' main tank share of his melee, else
// on the other (Target.tank_swap_stretch_seconds, docs/tank_sim.md, Tank swaps). Without stretches
// and gaps the tanks trade him on the swap timer. A file's own duration is one tank's time on him,
// which a single tank was scored on before. Without swaps or the figures it changes nothing and
// returns false.
func SwapFight(fight *proto.Encounter, swaps *TankSwaps) bool {
	if swaps == nil || len(swaps.KillSeconds) != 3 || swaps.KillSeconds[1] <= 0 {
		return false
	}
	for _, target := range fight.GetTargets() {
		if target.TankSwapSeconds > 0 {
			fight.Duration = swaps.KillSeconds[1]
			fight.DurationVariation = max(0, swaps.KillSeconds[2]-swaps.KillSeconds[0]) / 2
			if k := swaps.KillSeconds; k[0] > 0 && k[0] <= k[1] && k[1] <= k[2] {
				fight.DurationQuantiles = append([]float64(nil), k...)
			}
			if len(swaps.StretchSeconds) == 3 && len(swaps.GapSeconds) == 3 && swaps.MainTankShare > 0 {
				target.TankSwapStretchSeconds = swaps.StretchSeconds
				target.TankSwapGapSeconds = swaps.GapSeconds
				target.MainTankShare = swaps.MainTankShare
				target.TankSwapHandoffHealth = swaps.HandoffBelow
			}
			return true
		}
	}
	return false
}

// Healing is the healers a raid puts on its tank: how many, each one's healing per second on it,
// and their heals' cast time.
type Healing struct {
	Healers     float64 `json:"healers"`
	HpsEach     float64 `json:"hpsEach"`
	CastSeconds float64 `json:"castSeconds"`
	Notes       string  `json:"notes"`
}

// Model is the stand-in stream for the healers: their HPS added up, a heal every cast time over
// the healers, each about one healer's heal, the timing spread by half the cadence.
func (h Healing) Model() *proto.HealingModel {
	cadence := h.CastSeconds / h.Healers
	return &proto.HealingModel{Hps: h.Healers * h.HpsEach, CadenceSeconds: cadence, CadenceVariation: cadence / 2, BurstWindow: 6}
}

func LoadEncounter(path string) (*Encounter, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	enc := &Encounter{}
	if err := json.Unmarshal(data, enc); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	enc.Encounter = &proto.Encounter{}
	if err := protojson.Unmarshal(enc.Raw, enc.Encounter); err != nil {
		return nil, fmt.Errorf("%s: encounter: %w", path, err)
	}
	if len(enc.Encounter.Targets) == 0 {
		return nil, fmt.Errorf("%s: the encounter has no boss", path)
	}
	return enc, nil
}

// UseEncounter puts the encounter's fight in the request, keeping what the file leaves unset of the
// request's own fight setup (the execute phases, the natural flask zone).
func UseEncounter(request *proto.RaidSimRequest, enc *Encounter) {
	fight := googleProto.Clone(enc.Encounter).(*proto.Encounter)
	if old := request.Encounter; old != nil {
		if fight.ExecuteProportion_20 == 0 && fight.ExecuteProportion_25 == 0 && fight.ExecuteProportion_35 == 0 {
			fight.ExecuteProportion_20 = old.ExecuteProportion_20
			fight.ExecuteProportion_25 = old.ExecuteProportion_25
			fight.ExecuteProportion_35 = old.ExecuteProportion_35
		}
		fight.NaturalFlaskZone = fight.NaturalFlaskZone || old.NaturalFlaskZone
	}
	SwapFight(fight, enc.TankSwaps)
	request.Encounter = fight
}

// MakeTank makes the request's first player the tank every boss attacks, healed by the stand-in
// stream and scored.
func MakeTank(request *proto.RaidSimRequest, healing *proto.HealingModel, scoring *proto.TankScoring) {
	request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
	for _, target := range request.Encounter.Targets {
		target.TankIndex = 0
	}
	tank := request.Raid.Parties[0].Players[0]
	// The tank faces the boss: the boss parries and blocks its attacks (and its parries haste the
	// boss's swing), which a player behind it never sees.
	tank.InFrontOfTarget = true
	tank.HealingModel = googleProto.Clone(healing).(*proto.HealingModel)
	// An HPS of 0 asks the engine for its presim healer.
	tank.HealingModel.Hps = max(tank.HealingModel.Hps, 1e-9)
	tank.TankScoring = KeepButtons(scoring, tank.TankScoring)
	OwnDebuffs(request)
	SwapTanks(request)
}

// KeepButtons is scoring with the emergency buttons (TankScoring.*_below,
// core/tank_score_reactive.go) of the request's own, where scoring sets none: a preset's buttons
// are part of how it plays, like its rotation, while the bench or the search sets the rest.
func KeepButtons(scoring, request *proto.TankScoring) *proto.TankScoring {
	if request == nil {
		return scoring
	}
	if scoring == nil {
		scoring = &proto.TankScoring{}
	} else {
		scoring = googleProto.Clone(scoring).(*proto.TankScoring)
	}
	keep := func(to *float64, from float64) {
		if *to == 0 {
			*to = from
		}
	}
	keep(&scoring.LastStandBelow, request.LastStandBelow)
	keep(&scoring.ShieldWallBelow, request.ShieldWallBelow)
	keep(&scoring.BarkskinBelow, request.BarkskinBelow)
	keep(&scoring.TemplarsBulwarkBelow, request.TemplarsBulwarkBelow)
	keep(&scoring.StoneformBelow, request.StoneformBelow)
	return scoring
}

// SwapTankName names the copy SwapTanks adds.
const SwapTankName = "Swap tank"

// SimmedPartner has SwapTanks add the simmed copy even for a boss with the logs' stretches, where the
// engine's virtual partner (sim/core/tank_swap_partner.go) otherwise stands in for it: for checking
// one against the other (tankbench -simmed-partner).
var SimmedPartner = false

// SwapTanks gives a boss that trades tanks on the swap timer alone (Target.tank_swap_seconds, no
// stretches) a second tank to trade with; a boss with the logs' stretches and gaps trades with the
// engine's virtual partner instead (sim/core/tank_swap_partner.go, the user's ruling of 2026-12-14),
// which mirrors the scored tank without simming it, unless SimmedPartner. The second tank is
// a copy of the scored tank (the request's first player) in the first free raid slot, second in
// Raid.tanks, so the boss turns from one to the other on the swap timer (core's registerTankSwaps)
// for the whole fight. The copy isn't scored and has no healer: it can't die. The scored tank keeps
// its healer off the boss, as raids keep healing a tank waiting to taunt back, and keeps taking
// what the boss puts on every tank (a Tanks raid damage event). Its SafeDPS follows the holder's
// threat under taunt rules (sim/core/tank_swap_threat.go). Without a swap, or with a second tank
// already, it does nothing and returns false (docs/tank_sim.md, Tank swaps). A copy an earlier call
// made (a request set up again for another encounter, or after a search changed the tank) is taken
// out first, so the copy is always the tank as it is now.
func SwapTanks(request *proto.RaidSimRequest) bool {
	raid := request.GetRaid()
	if raid == nil || len(raid.Parties) == 0 || len(raid.Parties[0].Players) == 0 {
		return false
	}
	for _, party := range raid.Parties {
		for slot, pl := range party.Players {
			if pl != nil && pl.Name == SwapTankName {
				party.Players[slot] = &proto.Player{}
				if len(raid.Tanks) == 2 {
					raid.Tanks = raid.Tanks[:1]
				}
			}
		}
	}
	swaps, stretches := false, true
	for _, target := range request.GetEncounter().GetTargets() {
		if target.TankSwapSeconds > 0 {
			swaps = true
			stretches = stretches && len(target.TankSwapStretchSeconds) == 3 && len(target.TankSwapGapSeconds) == 3
		}
	}
	if !swaps || len(raid.Tanks) > 1 || (stretches && !SimmedPartner) {
		return false
	}
	tank := raid.Parties[0].Players[0]
	other := googleProto.Clone(tank).(*proto.Player)
	other.Name = SwapTankName
	other.TankScoring = nil
	other.HealingModel = nil
	other.InFrontOfTarget = true
	index := -1
	for p, party := range raid.Parties {
		for len(party.Players) < 5 {
			party.Players = append(party.Players, &proto.Player{})
		}
		for slot, pl := range party.Players {
			if index < 0 && (pl == nil || pl.Class == proto.Class_ClassUnknown) && !(p == 0 && slot == 0) {
				party.Players[slot] = other
				index = 5*p + slot
			}
		}
	}
	if index < 0 {
		raid.Parties = append(raid.Parties, &proto.Party{Players: []*proto.Player{other}})
		index = 5 * (len(raid.Parties) - 1)
	}
	raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}, {Type: proto.UnitReference_Player, Index: int32(index)}}
	return true
}

// OwnDebuffs takes off the raid's debuffs the tank keeps up itself (the user's ruling, 2026-11-02:
// a main tank applies its own), so its rotation pays their Rage and GCDs, makes their threat and gets
// its talents' worth for them (Improved Thunder Clap, Booming Voice). A warrior tank keeps Thunder
// Clap and Demoralizing Shout up, and Demoralizing Roar goes with the Shout since the two don't
// stack: the boss has the tank's attack power cut. A bear keeps Demoralizing Roar up the same way.
// Other tanks leave the raid's debuffs as they are.
func OwnDebuffs(request *proto.RaidSimRequest) {
	tank := request.Raid.Parties[0].Players[0]
	debuffs := request.Raid.Debuffs
	if debuffs == nil {
		return
	}
	switch tank.Spec.(type) {
	case *proto.Player_TankWarrior:
		debuffs.ThunderClap = proto.TristateEffect_TristateEffectMissing
		debuffs.DemoralizingShout = proto.TristateEffect_TristateEffectMissing
		debuffs.DemoralizingRoar = proto.TristateEffect_TristateEffectMissing
		// The warrior tank's Sunder Armor ramp is this warrior's own Sunders: its rotation builds
		// and keeps the stacks, paying their Rage and GCDs. Other warriors' pull Sunders stay.
		if ramp := debuffs.SunderRamp; ramp != nil {
			ramp.Tank = false
		}
	case *proto.Player_FeralTankDruid:
		// A bear keeps Demoralizing Roar up, and the raid's Shout goes with it (they don't stack).
		debuffs.DemoralizingShout = proto.TristateEffect_TristateEffectMissing
		debuffs.DemoralizingRoar = proto.TristateEffect_TristateEffectMissing
	}
}

// Objective is how the score is weighed.
type Objective struct {
	Weight        float64      // w, the survival weight
	ThreatMembers float64      // raid members close to the tank's threat
	DpsSlot       float64      // a raid DPS member's DPS
	HealerEach    float64      // one healer's HPS on the tank (HealerHPS)
	Threat        *ThreatCurve // f, what a SafeDPS counts for (ThreatNeeds); nil counts it all
	Death         float64      // the chance of death healing needed aims at (5% for tanks)
	OwnDps        float64      // the weight of the tank's own DPS, 0 leaves it out
	// Floors keeps a set a tank's whatever the weights: on each boss one healer keeps it alive (healing
	// needed up to HealerEach), and an average DPS member (DpsSlot) never has to hold back (SafeDPS). Each
	// point past either costs floorPrice times as much.
	Floors bool
}

// Default is the objective at survival weight w with the ruled numbers: ThreatMembers, DpsSlot,
// HealerHPS, ThreatNeeds and 5% deaths.
func Default(w float64) Objective {
	return Objective{Weight: w, ThreatMembers: ThreatMembers, DpsSlot: DpsSlot, HealerEach: HealerHPS, Threat: ThreatNeeds, Death: 0.05}
}

// Score is a tank's score from its metrics.
type Score struct {
	Value, StdErr       float64
	SafeDps, SafeDpsErr float64 // SafeDPS's 5th percentile over the fights (SafeShare)
	SafeDpsMean         float64 // and its mean, for reference
	Needed, NeededErr   float64 // healing needed, -1 when no healing saves it
	// NearFloor: healing needed sits so near the death floor that its 95% interval reaches it, so
	// its upper side is infinite. NeededErr is then the lower side's, a finite stand-in, and the
	// value is flagged.
	NearFloor              bool
	DeathFloor, Iterations float64
	// On a boss with the logs' reactive rates: healing needed as a scale of the logs' healing (k at
	// the death share, 1 is what real raids gave) and its error, and the rates' mean in HPS, which
	// turns k into healing needed.
	Reactive        bool
	Scale, ScaleErr float64
	LogsHps         float64
}

// MoreThanLogs is whether the tank needs more healing than the logs' raids gave, beyond its noise:
// k − 2 SE > 1 (the badge).
func (s Score) MoreThanLogs() bool {
	return s.Reactive && (s.Needed < 0 || s.Scale-2*s.ScaleErr > 1)
}

// Rejected is the score of a tank no healing saves at the death share: far below any real score,
// and lower the more often it dies, so a search still climbs out of it.
const Rejected = -1e6

func (o Objective) Score(m *proto.UnitMetrics, iterations int32) Score {
	ts := m.GetTankScore()
	s := Score{Iterations: float64(iterations)}
	if ts == nil {
		return Score{Value: math.NaN()}
	}
	survive, perUnit := Survival(ts)
	mustHaveHealing(survive, iterations)
	s.Needed, s.NeededErr, s.DeathFloor, s.NearFloor = Needed(survive, o.Death)
	if len(ts.GetSurviveScale()) > 0 {
		s.Reactive, s.LogsHps = true, perUnit
		s.Scale, s.ScaleErr = s.Needed, s.NeededErr
		if s.Needed >= 0 {
			s.Needed, s.NeededErr = s.Needed*perUnit, s.NeededErr*perUnit
		}
	}
	s.SafeDpsMean = ts.SafeDps.GetAvg()
	s.SafeDps, s.SafeDpsErr = LowQuantile(ts.GetSafeDpsEach(), SafeShare)
	if len(ts.GetSafeDpsEach()) == 0 {
		s.SafeDps, s.SafeDpsErr = s.SafeDpsMean, ts.SafeDps.GetStdev()/math.Sqrt(float64(iterations))
	}
	if s.Needed < 0 {
		s.Value = Rejected * (1 + s.DeathFloor)
		return s
	}
	threat, threatErr := o.threat(s.SafeDps, s.SafeDpsErr)
	perHps := o.Weight * o.DpsSlot / o.HealerEach
	s.Value = ScoreScale * (o.ThreatMembers*threat - perHps*s.Needed - o.pastFloors(s.SafeDps, s.Needed))
	s.StdErr = ScoreScale * math.Hypot(o.ThreatMembers*threatErr, perHps*s.NeededErr)
	if o.OwnDps != 0 {
		s.Value += ScoreScale * o.OwnDps * m.Dps.GetAvg()
		s.StdErr = math.Hypot(s.StdErr, ScoreScale*o.OwnDps*m.Dps.GetStdev()/math.Sqrt(float64(iterations)))
	}
	return s
}

// pastFloors is what a set past a floor pays in raid DPS, 0 without Floors or within both.
func (o Objective) pastFloors(safe, needed float64) float64 {
	if !o.Floors {
		return 0
	}
	return floorPrice * (o.ThreatMembers*max(0, o.DpsSlot-safe) + o.DpsSlot/o.HealerEach*max(0, needed-o.HealerEach))
}

// threat is the SafeDPS the score counts and its error: f(SafeDPS) and SafeDPS's error times f's
// slope there.
func (o Objective) threat(safe, err float64) (float64, float64) {
	if o.Threat == nil {
		return safe, err
	}
	return o.Threat.Value(safe), err * o.Threat.Slope(safe)
}

// LowQuantile is the p quantile of values (the k-th smallest, k = ceil(p × n)) and its standard
// error from the order statistics 1.96 binomial standard errors either side, as
// core.TankScoreSummary does for healing needed.
func LowQuantile(values []float64, p float64) (q, stdErr float64) {
	n := len(values)
	if n == 0 {
		return 0, 0
	}
	v := append([]float64(nil), values...)
	sort.Float64s(v)
	at := func(k float64) float64 {
		i := int(math.Ceil(k)) - 1
		return v[max(0, min(n-1, i))]
	}
	k := p * float64(n)
	spread := 1.96 * math.Sqrt(float64(n)*p*(1-p))
	return at(k), (at(k+spread) - at(k-spread)) / (2 * 1.96)
}

// Needed is core.TankScoreSummary's healing needed, its error and the death floor, with the error
// kept finite: within 1.96 standard errors of the death floor the 95% interval's upper end is a fight
// no healing saves, and the error would be infinite (the tank score audit: a floor of 3.7 to 5% made
// the report's score unreadable). There the error is the interval's lower half, doubled to stand
// for both, and nearFloor says so.
func Needed(survive []float64, death float64) (needed, stdErr, floor float64, nearFloor bool) {
	needed, stdErr, floor = core.TankScoreSummary(&proto.TankScore{SurviveHps: survive}, death)
	if needed < 0 || !math.IsInf(stdErr, 0) && !math.IsNaN(stdErr) {
		return needed, stdErr, floor, false
	}
	v := append([]float64(nil), survive...)
	sort.Float64s(v)
	n := len(v)
	q := (1 - death) * float64(n)
	spread := 1.96 * math.Sqrt(float64(n)*death*(1-death))
	lo := v[max(0, min(n-1, int(math.Ceil(q-spread))-1))]
	return needed, (needed - lo) / 1.96, floor, true
}

// pairedResamples is how many bootstrap resamples PairedDiff draws: its standard error is good to
// about 1 / sqrt(2 × 400), 4%.
const pairedResamples = 400

// PairedDiff is the score of b less the score of a and that difference's standard error, from two
// runs with the same seed and iterations, so iteration k of each had the same random rolls up to
// where the builds differ. Two candidates' scores move together from one seed to the next, and the
// error of their difference is far below their two errors added up, which is what a search's
// noise test needs (docs/tank_sim.md, The optimizer's objective). The error is a bootstrap: the
// same resampled iterations for both. ok is false when the runs don't pair (other iteration
// counts, no per-iteration SafeDPS) or either one is rejected, and the caller falls back to the
// two errors added up.
//
// An objective that counts the tank's own DPS needs each iteration's too (SimOptions.SaveAllValues), or the
// runs don't pair.
func (o Objective) PairedDiff(a, b *proto.TankScore, dpsA, dpsB []float64) (diff, stdErr float64, ok bool) {
	n := len(a.GetSafeDpsEach())
	sa, _ := Survival(a)
	sb, _ := Survival(b)
	if n < 2 || len(b.GetSafeDpsEach()) != n || len(sa) != len(sb) || (len(sa) != 0 && len(sa) != n) {
		return 0, 0, false
	}
	if o.OwnDps != 0 && (len(dpsA) != n || len(dpsB) != n) {
		return 0, 0, false
	}
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	va, okA := o.resampled(a, dpsA, idx)
	vb, okB := o.resampled(b, dpsB, idx)
	if !okA || !okB {
		return 0, 0, false
	}
	diff = vb - va
	rng := rand.New(rand.NewPCG(1, 2))
	// A resample past the death floor has no score: it's left out, and when more than a tenth are,
	// the pair is too close to the floor for the bootstrap.
	var sum, sumSq, kept float64
	for range pairedResamples {
		for i := range idx {
			idx[i] = rng.IntN(n)
		}
		ra, okA := o.resampled(a, dpsA, idx)
		rb, okB := o.resampled(b, dpsB, idx)
		if !okA || !okB {
			continue
		}
		d := rb - ra
		sum += d
		sumSq += d * d
		kept++
	}
	if kept < 0.9*pairedResamples {
		return 0, 0, false
	}
	mean := sum / kept
	return diff, math.Sqrt(max(0, sumSq/kept-mean*mean)), true
}

// resampled is the score over the iterations idx (repeats allowed), false when no healing saves the
// tank at the death share.
func (o Objective) resampled(ts *proto.TankScore, dps []float64, idx []int) (float64, bool) {
	safe := make([]float64, len(idx))
	for k, i := range idx {
		safe[k] = ts.SafeDpsEach[i]
	}
	low, _ := LowQuantile(safe, SafeShare)
	threat, _ := o.threat(low, 0)
	needed := 0.0
	if survive, perUnit := Survival(ts); len(survive) > 0 {
		hps := make([]float64, len(idx))
		for k, i := range idx {
			hps[k] = survive[i]
		}
		needed, _, _ = core.TankScoreSummary(&proto.TankScore{SurviveHps: hps}, o.Death)
		if needed < 0 {
			return 0, false
		}
		needed *= perUnit
	}
	own := 0.0
	if o.OwnDps != 0 {
		for _, i := range idx {
			own += dps[i]
		}
		own *= o.OwnDps / float64(len(idx))
	}
	return ScoreScale * (o.ThreatMembers*threat + own - o.Weight*o.DpsSlot/o.HealerEach*needed - o.pastFloors(low, needed)), true
}
