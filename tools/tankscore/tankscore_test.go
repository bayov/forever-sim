package tankscore

import (
	"math"
	"os"
	"testing"

	"github.com/wowsims/classic/sim"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"google.golang.org/protobuf/encoding/protojson"
	googleProto "google.golang.org/protobuf/proto"
)

var tankRequests = []string{
	"../tankbench/req/shaman_warden_balanced.json",
	"../tankbench/req/druid_bear_balanced.json",
	"../tankbench/req/paladin_protection_balanced.json",
	"../tankbench/req/warrior_protection_balanced.json",
}

func init() {
	sim.RegisterAll()
}

func scoredRequest(t *testing.T, path string, hps float64) *proto.RaidSimRequest {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	rsr := &proto.RaidSimRequest{}
	if err := protojson.Unmarshal(data, rsr); err != nil {
		t.Fatal(err)
	}
	rsr.SimOptions.Iterations = 20
	rsr.SimOptions.RandomSeed = 7
	MakeTank(rsr, &proto.HealingModel{Hps: hps, CadenceSeconds: 2, CadenceVariation: 1}, &proto.TankScoring{})
	return rsr
}

func runScored(t *testing.T, rsr *proto.RaidSimRequest) *proto.UnitMetrics {
	t.Helper()
	res := core.RunRaidSim(rsr)
	if res.Error != nil {
		t.Fatal(res.Error.Message)
	}
	return res.RaidMetrics.Parties[0].Players[0]
}

// A scored tank faces the boss, whatever its request says: the boss parries and blocks its attacks
// (tank_mechanics-20261104-1).
func TestMakeTankInFront(t *testing.T) {
	rsr := scoredRequest(t, "../tankbench/req/warrior_protection_balanced.json", 600)
	rsr.Raid.Parties[0].Players[0].InFrontOfTarget = false
	MakeTank(rsr, rsr.Raid.Parties[0].Players[0].HealingModel, &proto.TankScoring{})
	if !rsr.Raid.Parties[0].Players[0].InFrontOfTarget {
		t.Fatal("MakeTank left the tank behind the boss")
	}
	var parries, blocks int32
	for _, action := range runScored(t, rsr).Actions {
		for _, target := range action.Targets {
			parries += target.Parries
			blocks += target.Blocks
		}
	}
	if parries == 0 {
		t.Errorf("the boss parried none of the scored tank's attacks")
	}
	t.Logf("boss parried %d and blocked %d of the tank's attacks", parries, blocks)
}

// Nothing in a scoring run reads the tank's health, so its threat and damage taken don't depend on
// the stand-in healer's HPS, even with a survival cooldown (Greater Stoneshield Potion) set to fire
// under 90% health (tank_mechanics-20261104-8). The warrior pays health for Bloodrage and casts Shield
// Wall on a timer, neither of which may read its health either.
func TestScoringRunReadsNoHealth(t *testing.T) {
	for _, path := range tankRequests {
		var dtps, safe []float64
		for _, hps := range []float64{200, 5000} {
			rsr := scoredRequest(t, path, hps)
			tank := rsr.Raid.Parties[0].Players[0]
			tank.Cooldowns = &proto.Cooldowns{HpPercentForDefensives: 0.9}
			tank.Consumes.DefaultPotion = proto.Potions_GreaterStoneshieldPotion
			// The warrior's APL drinks its potion at the pull and has no Autocast Other Cooldowns, so
			// no major cooldown of its fires on its own: drop the potion line and add the autocast,
			// and the potion is due at the health share as it is for the other tanks.
			autocast := false
			list := tank.Rotation.PriorityList[:0]
			for _, item := range tank.Rotation.PriorityList {
				autocast = autocast || item.GetAction().GetAutocastOtherCooldowns() != nil
				if item.GetAction().GetCastSpell().GetSpellId().GetOtherId() != proto.OtherAction_OtherActionPotion {
					list = append(list, item)
				}
			}
			if !autocast {
				list = append([]*proto.APLListItem{{Action: &proto.APLAction{
					Action: &proto.APLAction_AutocastOtherCooldowns{AutocastOtherCooldowns: &proto.APLActionAutocastOtherCooldowns{}},
				}}}, list...)
			}
			tank.Rotation.PriorityList = list
			m := runScored(t, rsr)
			dtps = append(dtps, m.Dtps.Avg)
			safe = append(safe, m.TankScore.SafeDps.Avg)
		}
		if dtps[0] != dtps[1] || safe[0] != safe[1] {
			t.Errorf("%s: DTPS %v and SafeDPS %v move with the HPS", path, dtps, safe)
		}
	}
}

// An APL condition on the tank's health reads it as at full health in a scoring run, as a survival
// cooldown's health share does: a rotation that stops for a second whenever the tank is hurt keeps
// the same threat and damage taken at any stand-in HPS (tank_mechanics-20261104-14).
func TestScoringRunAPLReadsNoHealth(t *testing.T) {
	conditions := map[string]string{
		"Current Health %": `{"cmp": {"op": "OpLt", "lhs": {"currentHealthPercent": {}}, "rhs": {"const": {"val": "90%"}}}}`,
		"Current Health":   `{"cmp": {"op": "OpLt", "lhs": {"currentHealth": {}}, "rhs": {"maxHealth": {}}}}`,
		"Health Missing":   `{"cmp": {"op": "OpGt", "lhs": {"healthMissing": {}}, "rhs": {"const": {"val": "0"}}}}`,
	}
	for name, condition := range conditions {
		item := &proto.APLListItem{}
		if err := protojson.Unmarshal([]byte(`{"action": {"condition": `+condition+
			`, "wait": {"duration": {"const": {"val": "1s"}}}}}`), item); err != nil {
			t.Fatal(err)
		}
		for _, path := range tankRequests {
			var dtps, safe []float64
			for _, hps := range []float64{200, 5000} {
				rsr := scoredRequest(t, path, hps)
				rotation := rsr.Raid.Parties[0].Players[0].Rotation
				rotation.PriorityList = append([]*proto.APLListItem{item}, rotation.PriorityList...)
				m := runScored(t, rsr)
				dtps = append(dtps, m.Dtps.Avg)
				safe = append(safe, m.TankScore.SafeDps.Avg)
			}
			if dtps[0] != dtps[1] || safe[0] != safe[1] {
				t.Errorf("%s, %s: DTPS %v and SafeDPS %v move with the HPS", name, path, dtps, safe)
			}
		}
	}
}

// A scored tank's attacks the boss parries haste the boss's next swing when the encounter says so:
// with parryHaste on the boss swings more often and the tank takes more damage than with it off,
// the same seed otherwise (tank_mechanics-20261104-11).
func TestMakeTankParryHaste(t *testing.T) {
	for _, path := range []string{
		"../tankbench/req/warrior_protection_balanced.json",
		"../tankbench/req/druid_bear_balanced.json",
	} {
		var dtps []float64
		var swings []int32
		for _, haste := range []bool{false, true} {
			rsr := scoredRequest(t, path, 600)
			// The bear's DTPS gap is under the noise of scoredRequest's 20 iterations.
			rsr.SimOptions.Iterations = 500
			for _, target := range rsr.Encounter.Targets {
				target.ParryHaste = haste
			}
			res := core.RunRaidSim(rsr)
			if res.Error != nil {
				t.Fatal(res.Error.Message)
			}
			var n int32
			for _, action := range res.EncounterMetrics.Targets[0].Actions {
				if action.Id.GetOtherId() == proto.OtherAction_OtherActionAttack {
					for _, target := range action.Targets {
						n += target.Casts
					}
				}
			}
			dtps = append(dtps, res.RaidMetrics.Parties[0].Players[0].Dtps.Avg)
			swings = append(swings, n)
		}
		if swings[1] <= swings[0] || dtps[1] <= dtps[0] {
			t.Errorf("%s: parry haste off/on: boss swings %v, DTPS %v; on should be more", path, swings, dtps)
		}
		t.Logf("%s: parry haste off/on: boss swings %v, DTPS %v", path, swings, dtps)
	}
}

// OwnDebuffs takes off the raid's debuffs a warrior or bear tank keeps up itself, and only those.
func TestOwnDebuffs(t *testing.T) {
	full := func() *proto.Debuffs {
		return &proto.Debuffs{
			ThunderClap:       proto.TristateEffect_TristateEffectImproved,
			DemoralizingShout: proto.TristateEffect_TristateEffectImproved,
			DemoralizingRoar:  proto.TristateEffect_TristateEffectImproved,
			SunderRamp:        &proto.SunderRamp{PullSunders: 2, Tank: true},
			FaerieFire:        true,
		}
	}
	request := func(spec any) *proto.RaidSimRequest {
		player := &proto.Player{}
		switch s := spec.(type) {
		case *proto.Player_TankWarrior:
			player.Spec = s
		case *proto.Player_FeralTankDruid:
			player.Spec = s
		case *proto.Player_ProtectionPaladin:
			player.Spec = s
		}
		return &proto.RaidSimRequest{Raid: &proto.Raid{
			Parties: []*proto.Party{{Players: []*proto.Player{player}}},
			Debuffs: full(),
		}}
	}
	missing := proto.TristateEffect_TristateEffectMissing

	rsr := request(&proto.Player_TankWarrior{})
	OwnDebuffs(rsr)
	d := rsr.Raid.Debuffs
	if d.ThunderClap != missing || d.DemoralizingShout != missing || d.DemoralizingRoar != missing {
		t.Errorf("warrior: Thunder Clap %v, Demoralizing Shout %v, Roar %v, want all missing", d.ThunderClap, d.DemoralizingShout, d.DemoralizingRoar)
	}
	if d.SunderRamp.Tank || d.SunderRamp.PullSunders != 2 {
		t.Errorf("warrior: Sunder ramp %v, want the tank's ramp off and the 2 pull Sunders kept", d.SunderRamp)
	}
	if !d.FaerieFire {
		t.Error("warrior: Faerie Fire went, want it kept")
	}

	rsr = request(&proto.Player_FeralTankDruid{})
	OwnDebuffs(rsr)
	d = rsr.Raid.Debuffs
	if d.DemoralizingShout != missing || d.DemoralizingRoar != missing {
		t.Errorf("bear: Demoralizing Shout %v, Roar %v, want both missing", d.DemoralizingShout, d.DemoralizingRoar)
	}
	if d.ThunderClap == missing || !d.SunderRamp.Tank || !d.FaerieFire {
		t.Errorf("bear: took off Thunder Clap, the Sunder ramp or Faerie Fire: %v", d)
	}

	rsr = request(&proto.Player_ProtectionPaladin{})
	OwnDebuffs(rsr)
	if !googleProto.Equal(rsr.Raid.Debuffs, full()) {
		t.Errorf("paladin: debuffs changed to %v, want them as they were", rsr.Raid.Debuffs)
	}

	rsr = request(&proto.Player_TankWarrior{})
	rsr.Raid.Debuffs = nil
	OwnDebuffs(rsr) // no debuffs: nothing to take off, and no panic
}

// MakeTank makes the first player the tank of every boss, healed by a copy of the stand-in
// stream (an HPS of 0 kept just above 0, so the engine doesn't put in its presim healer), scored,
// and keeping its own debuffs.
func TestMakeTankSetup(t *testing.T) {
	rsr := &proto.RaidSimRequest{
		Raid: &proto.Raid{
			Parties: []*proto.Party{{Players: []*proto.Player{{Spec: &proto.Player_TankWarrior{}}, {}}}},
			Debuffs: &proto.Debuffs{ThunderClap: proto.TristateEffect_TristateEffectRegular},
		},
		Encounter: &proto.Encounter{Targets: []*proto.Target{{TankIndex: 3}, {TankIndex: 2}}},
	}
	healing := &proto.HealingModel{Hps: 0, CadenceSeconds: 2}
	scoring := &proto.TankScoring{DpsStart: 4}
	MakeTank(rsr, healing, scoring)

	if len(rsr.Raid.Tanks) != 1 || rsr.Raid.Tanks[0].Type != proto.UnitReference_Player || rsr.Raid.Tanks[0].Index != 0 {
		t.Errorf("tanks %v, want the first player alone", rsr.Raid.Tanks)
	}
	for i, target := range rsr.Encounter.Targets {
		if target.TankIndex != 0 {
			t.Errorf("boss %d attacks tank %d, want 0", i, target.TankIndex)
		}
	}
	tank := rsr.Raid.Parties[0].Players[0]
	if !tank.InFrontOfTarget || tank.TankScoring != scoring {
		t.Errorf("tank in front %v, scoring %v: want in front and scored", tank.InFrontOfTarget, tank.TankScoring)
	}
	if tank.HealingModel == healing || tank.HealingModel.CadenceSeconds != 2 || tank.HealingModel.Hps <= 0 || tank.HealingModel.Hps > 1e-6 {
		t.Errorf("healing model %v, want a copy with an HPS just above 0", tank.HealingModel)
	}
	if healing.Hps != 0 {
		t.Error("MakeTank changed the caller's healing model")
	}
	if rsr.Raid.Debuffs.ThunderClap != proto.TristateEffect_TristateEffectMissing {
		t.Error("MakeTank left the warrior's Thunder Clap to the raid")
	}
	if rsr.Raid.Parties[0].Players[1].HealingModel != nil || rsr.Raid.Parties[0].Players[1].InFrontOfTarget {
		t.Error("MakeTank touched the second player")
	}
}

// Score is threat members × SafeDPS less w × DPS slot / one healer's HPS × healing needed, with the
// two errors added in quadrature; a tank no healing saves gets Rejected, worse the more it dies.
func TestScore(t *testing.T) {
	o := Objective{Weight: 1, ThreatMembers: 10, DpsSlot: 1000, HealerEach: 500, Death: 0.05}
	hps := make([]float64, 100)
	for i := range hps {
		hps[i] = 300
	}
	m := &proto.UnitMetrics{TankScore: &proto.TankScore{SurviveHps: hps, SafeDps: &proto.DistributionMetrics{Avg: 800, Stdev: 50}}}
	s := o.Score(m, 100)
	if want := ScoreScale * (10*800 - 1000.0/500*300); math.Abs(s.Value-want) > 1e-9 {
		t.Errorf("score %.3f, want %.3f", s.Value, want)
	}
	if math.Abs(s.SafeDpsErr-5) > 1e-9 || math.Abs(s.StdErr-ScoreScale*50) > 1e-9 {
		t.Errorf("SafeDPS error %.3f and score error %.3f, want 5 and 50 (no spread in healing needed)", s.SafeDpsErr, s.StdErr)
	}
	o.Weight = 3
	if got := o.Score(m, 100).Value; math.Abs(got-ScoreScale*(8000-3*600)) > 1e-9 {
		t.Errorf("at w = 3 the score is %.3f, want %.3f", got, ScoreScale*(8000.0-3*600))
	}

	// 10% of the iterations die whatever the healing: rejected, and lower at 20%.
	for i := range 10 {
		hps[i] = math.Inf(1)
	}
	at10 := o.Score(m, 100)
	for i := range 20 {
		hps[i] = math.Inf(1)
	}
	at20 := o.Score(m, 100)
	if at10.Value >= Rejected || at20.Value >= at10.Value || at10.Needed >= 0 {
		t.Errorf("rejected scores %.0f at a 10%% death floor, %.0f at 20%%: want under Rejected and falling", at10.Value, at20.Value)
	}

	if s := o.Score(&proto.UnitMetrics{}, 100); !math.IsNaN(s.Value) {
		t.Errorf("no tank score gives %v, want NaN", s.Value)
	}
}

// PairedDiff is the score of b less a's; a shift every iteration shares has no error, and runs that
// don't pair fall back.
func TestPairedDiff(t *testing.T) {
	o := Objective{Weight: 1, ThreatMembers: 10, DpsSlot: 1000, HealerEach: 500, Death: 0.05}
	n := 200
	a := &proto.TankScore{SafeDpsEach: make([]float64, n), SurviveHps: make([]float64, n)}
	b := &proto.TankScore{SafeDpsEach: make([]float64, n), SurviveHps: make([]float64, n)}
	for i := range n {
		a.SafeDpsEach[i] = 500 + float64(i%17)*20
		b.SafeDpsEach[i] = a.SafeDpsEach[i] + 30
		a.SurviveHps[i] = 300
		b.SurviveHps[i] = 300
	}
	diff, stdErr, ok := o.PairedDiff(a, b, nil, nil)
	if !ok || math.Abs(diff-ScoreScale*300) > 1e-9 || stdErr > 1e-9 {
		t.Errorf("a 30 SafeDPS shift: diff %.3f ± %.3f (ok %v), want %.0f ± 0", diff, stdErr, ok, ScoreScale*300)
	}
	// Against the unpaired errors, which see the iterations' spread.
	sa := Objective.Score(o, &proto.UnitMetrics{TankScore: &proto.TankScore{SurviveHps: a.SurviveHps, SafeDps: &proto.DistributionMetrics{Stdev: 100}}}, int32(n))
	if stdErr >= sa.StdErr {
		t.Errorf("paired error %.3f not under one run's %.3f", stdErr, sa.StdErr)
	}

	// b's healing needed spreads over its iterations: its 95th percentile moves from one resample
	// to the next, so the difference has an error now.
	for i := range n {
		b.SurviveHps[i] = 300 + float64(i)
	}
	diff, stdErr, ok = o.PairedDiff(a, b, nil, nil)
	if !ok || stdErr <= 0 {
		t.Errorf("diff %.3f ± %.3f (ok %v), want an error above 0", diff, stdErr, ok)
	}

	if _, _, ok := o.PairedDiff(a, &proto.TankScore{SafeDpsEach: b.SafeDpsEach[:n-1], SurviveHps: b.SurviveHps[:n-1]}, nil, nil); ok {
		t.Error("runs of other iteration counts paired")
	}
	dead := &proto.TankScore{SafeDpsEach: b.SafeDpsEach, SurviveHps: make([]float64, n)}
	for i := range n {
		dead.SurviveHps[i] = math.Inf(1)
	}
	if _, _, ok := o.PairedDiff(a, dead, nil, nil); ok {
		t.Error("a rejected run paired")
	}
}

// SafeDPS is its 5th percentile over the fights, counted as f(x) = E[min(x, D)]: in full below every
// need, nothing more past every one, and its error times the slope P(D > x).
func TestScoreThreatCurve(t *testing.T) {
	o := Default(1)
	n := 1000
	each := func(base float64) []float64 {
		v := make([]float64, n)
		for i := range v {
			v[i] = base + float64(i) // the 5th percentile: base + 49
		}
		return v
	}
	hps := make([]float64, n)
	for i := range hps {
		hps[i] = 600
	}
	score := func(base float64) Score {
		return o.Score(&proto.UnitMetrics{TankScore: &proto.TankScore{SurviveHps: hps, SafeDpsEach: each(base), SafeDps: &proto.DistributionMetrics{Avg: base + 500}}}, int32(n))
	}
	low := score(500)
	if low.SafeDps != 549 || low.SafeDpsMean != 1000 {
		t.Errorf("SafeDPS %.0f (mean %.0f), want the 5th percentile 549 (mean 1000)", low.SafeDps, low.SafeDpsMean)
	}
	if want := ScoreScale * (2*549 - o.DpsSlot/HealerHPS*600); math.Abs(low.Value-want) > 1e-9 {
		t.Errorf("under every need: score %.1f, want %.1f", low.Value, want)
	}
	c := ThreatNeeds
	q := c.Table.Quantiles
	top := q[len(q)-1]
	high, higher := score(top), score(2*top)
	if want := ScoreScale * (2*c.Mean() - o.DpsSlot); math.Abs(high.Value-want) > 1e-9 || math.Abs(higher.Value-high.Value) > 1e-9 {
		t.Errorf("past every need: %.1f and %.1f, want E[D] twice less the healing, %.1f", high.Value, higher.Value, want)
	}
	if math.Abs(high.StdErr-ScoreScale*o.DpsSlot/HealerHPS*high.NeededErr) > 1e-9 {
		t.Errorf("past every need threat has no error left: %.3f", high.StdErr)
	}
	// E[D] is the mean of the percentiles' steps' midpoints.
	mean := 0.0
	for i := 0; i+1 < len(q); i++ {
		mean += (q[i] + q[i+1]) / 2 / float64(len(q)-1)
	}
	if math.Abs(c.Mean()-mean) > 1e-9 {
		t.Errorf("E[D] %.3f, want %.3f", c.Mean(), mean)
	}
	// The slope is P(D > x), f's derivative: 1/2 at the median, and f under x.
	med := q[(len(q)-1)/2]
	if s := c.Slope(med); math.Abs(s-0.5) > 1e-9 {
		t.Errorf("slope at D's median %.4f, want 0.5", s)
	}
	for _, x := range []float64{q[0] - 100, q[3] + 7, med, q[90] + 3} {
		h := 1e-4
		if d := (c.Value(x+h) - c.Value(x-h)) / (2 * h); math.Abs(d-c.Slope(x)) > 1e-6 {
			t.Errorf("at %.0f the slope %.6f, f's derivative %.6f", x, c.Slope(x), d)
		}
		if c.Value(x) > x+1e-9 {
			t.Errorf("f(%.0f) = %.1f, over x", x, c.Value(x))
		}
	}
	if math.Abs(c.Value(q[0])-q[0]) > 1e-9 {
		t.Error("under every need the threat counts in full")
	}
	mid := score(med - 49)
	if r := mid.StdErr / ScoreScale / math.Hypot(2*mid.SafeDpsErr*0.5, o.DpsSlot/HealerHPS*mid.NeededErr); math.Abs(r-1) > 1e-9 {
		t.Errorf("at the median the threat error should halve: ratio %.4f", r)
	}
}

// Within its error of the death floor, healing needed's error is finite and flagged, not +Inf
// (a 3.7 to 5% floor made the report's score unreadable).
func TestNeededNearFloor(t *testing.T) {
	n := 1000
	surv := make([]float64, n)
	for i := range surv {
		surv[i] = 300 + float64(i)
	}
	for i := n - 45; i < n; i++ { // a 4.5% floor
		surv[i] = math.Inf(1)
	}
	needed, se, floor, near := Needed(surv, 0.05)
	if needed < 0 || math.IsInf(se, 0) || math.IsNaN(se) || se <= 0 || !near || math.Abs(floor-0.045) > 1e-9 {
		t.Errorf("needed %.1f ± %.1f, floor %.3f, near %v: want a finite flagged error", needed, se, floor, near)
	}
	for i := n - 45; i < n; i++ {
		surv[i] = 2000
	}
	if _, _, _, near := Needed(surv, 0.05); near {
		t.Error("flagged with no death floor")
	}
}

// A boss that trades tanks gets a copy of the tank to trade with; the copy takes the boss's swings on
// its turns, and the scored tank's SafeDPS follows the holder's threat.
func TestSwapTanks(t *testing.T) {
	rsr := scoredRequest(t, "../tankbench/req/warrior_protection_balanced.json", 600)
	if SwapTanks(rsr) {
		t.Fatal("a boss with no swap timer got a second tank")
	}
	rsr = scoredRequest(t, "../tankbench/req/warrior_protection_balanced.json", 600)
	rsr.Encounter.Duration = 60
	rsr.Encounter.Targets[0].TankSwapSeconds = 15
	if !SwapTanks(rsr) || len(rsr.Raid.Tanks) != 2 {
		t.Fatalf("no second tank: %v", rsr.Raid.Tanks)
	}
	// Set up again (another encounter, a changed tank): still one copy, of the tank as it is now.
	rsr.Raid.Parties[0].Players[0].Race = proto.Race_RaceDwarf
	MakeTank(rsr, rsr.Raid.Parties[0].Players[0].HealingModel, &proto.TankScoring{})
	copies := 0
	for _, pl := range rsr.Raid.Parties[0].Players {
		if pl.Name == SwapTankName {
			copies++
		}
	}
	if copies != 1 || rsr.Raid.Parties[0].Players[1].Race != proto.Race_RaceDwarf || len(rsr.Raid.Tanks) != 2 {
		t.Fatalf("set up again: %d copies, tanks %v", copies, rsr.Raid.Tanks)
	}
	other := rsr.Raid.Parties[0].Players[1]
	if other.TankScoring != nil || other.HealingModel != nil || other.Class != rsr.Raid.Parties[0].Players[0].Class {
		t.Fatal("the copy is scored, healed or another class")
	}
	res := core.RunRaidSim(rsr)
	if res.Error != nil {
		t.Fatal(res.Error.Message)
	}
	main, copy := res.RaidMetrics.Parties[0].Players[0], res.RaidMetrics.Parties[0].Players[1]
	var onMain, onCopy int32
	for _, a := range res.EncounterMetrics.Targets[0].Actions {
		for _, tg := range a.Targets {
			n := tg.Hits + tg.Crits + tg.Crushes + tg.Blocks + tg.Misses + tg.Dodges + tg.Parries
			if tg.UnitIndex == main.UnitIndex {
				onMain += n
			} else if tg.UnitIndex == copy.UnitIndex {
				onCopy += n
			}
		}
	}
	if onMain == 0 || onCopy == 0 {
		t.Errorf("the boss swung %d times at the tank and %d at the copy: want both", onMain, onCopy)
	}
	if main.TankScore == nil || main.TankScore.SafeDps.GetAvg() <= 0 {
		t.Error("no SafeDPS with swaps")
	}
}

// A boss that trades tanks is fought for the logs' whole kill; without swaps the file's length stays.
func TestSwapFight(t *testing.T) {
	swaps := &TankSwaps{KillSeconds: []float64{198, 210, 289}}
	fight := &proto.Encounter{Duration: 25, DurationVariation: 8, Targets: []*proto.Target{{TankSwapSeconds: 28}}}
	if !SwapFight(fight, swaps) || fight.Duration != 210 || fight.DurationVariation != 45.5 {
		t.Errorf("with swaps: %g ± %g s, want 210 ± 45.5", fight.Duration, fight.DurationVariation)
	}
	if got := fight.Targets[0].TankSwapStretchSeconds; got != nil {
		t.Errorf("stretches from no figures: %v", got)
	}
	swaps.StretchSeconds, swaps.GapSeconds, swaps.MainTankShare = []float64{6, 11.3, 23.6}, []float64{0.2, 6, 43.1}, 0.72
	if SwapFight(fight, swaps); fight.Targets[0].MainTankShare != 0.72 || len(fight.Targets[0].TankSwapGapSeconds) != 3 {
		t.Errorf("the logs' stretches not set: %v", fight.Targets[0])
	}
	single := &proto.Encounter{Duration: 240, Targets: []*proto.Target{{}}}
	if SwapFight(single, swaps) || single.Duration != 240 {
		t.Errorf("without swaps the length moved to %g", single.Duration)
	}
	if SwapFight(fight, nil) {
		t.Error("no figures, still set")
	}
}

// On a boss with the logs' reactive rates healing needed is the least scale k of them at 5% deaths
// times their mean over the fights, and the badge is k: marked when k − 2 SE > 1.
func TestNeededOnTheReactiveShape(t *testing.T) {
	n := 1000
	ts := &proto.TankScore{SafeDpsEach: make([]float64, n), SafeDps: &proto.DistributionMetrics{}}
	for i := range n {
		ts.SurviveScale = append(ts.SurviveScale, 0.5+float64(i)/1000) // the 95th percentile: 1.449
		ts.ReactiveHps = append(ts.ReactiveHps, 500+float64(i%3)*100)  // mean 600
	}
	o := Default(1)
	s := o.Score(&proto.UnitMetrics{TankScore: ts}, int32(n))
	if !s.Reactive || math.Abs(s.Scale-1.449) > 1e-9 || math.Abs(s.LogsHps-600) > 0.5 {
		t.Fatalf("k %.4f at %.1f HPS, want 1.449 at 600", s.Scale, s.LogsHps)
	}
	if math.Abs(s.Needed-s.Scale*s.LogsHps) > 1e-9 || math.Abs(s.NeededErr-s.ScaleErr*s.LogsHps) > 1e-9 || s.ScaleErr <= 0 {
		t.Errorf("healing needed %.1f ± %.2f, want k × the rates' mean %.1f ± %.2f", s.Needed, s.NeededErr, s.Scale*s.LogsHps, s.ScaleErr*s.LogsHps)
	}
	if !s.MoreThanLogs() {
		t.Error("k 1.45 well over 1: should be marked")
	}
	if d, ok := DiesAtLogsHealing(&proto.UnitMetrics{TankScore: ts}); !ok || math.Abs(d-0.499) > 1e-9 {
		t.Errorf("deaths at the logs' healing %.3f, want the share of k over 1, 0.499", d)
	}
	for i := range ts.SurviveScale {
		ts.SurviveScale[i] -= 0.45 // k 0.999
	}
	if s := o.Score(&proto.UnitMetrics{TankScore: ts}, int32(n)); s.MoreThanLogs() {
		t.Errorf("k %.3f ± %.3f isn't over 1 beyond its noise", s.Scale, s.ScaleErr)
	}
	// Paired runs pair on k.
	if _, _, ok := o.PairedDiff(ts, ts, nil, nil); !ok {
		t.Error("two reactive runs should pair")
	}
}

// Every list keeps all three goals: none weighs one at zero, each counts its own three times the others, and
// the floors outweigh any damage (the user's ruling, 2027-01-01).
func TestAllGoals(t *testing.T) {
	ratio := map[string][3]float64{"balanced+dps": {1, 1, 1}, "max-threat+dps": {3, 1, 1}, "max-dps": {1, 3, 1}, "max-survival+dps": {1, 1, 3}}
	if len(ratio) != len(AllGoals) {
		t.Fatalf("%d presets, want %d", len(AllGoals), len(ratio))
	}
	for name, want := range ratio {
		w := AllGoals[name]
		least := min(1, w.OwnDps, w.Survival)
		got := [3]float64{1 / least, w.OwnDps / least, w.Survival / least}
		for i := range got {
			if math.Abs(got[i]-want[i]) > 1e-9 {
				t.Errorf("%s weighs threat, damage, survival %v, want %v", name, got, want)
				break
			}
		}
		if !w.Floors {
			t.Errorf("%s has no floors", name)
		}
	}
}

func TestOwnDpsAndFloors(t *testing.T) {
	const n = 400
	tank := func(safe, hps, dps float64) (*proto.UnitMetrics, []float64) {
		m := &proto.UnitMetrics{Dps: &proto.DistributionMetrics{Avg: dps}, TankScore: &proto.TankScore{SafeDps: &proto.DistributionMetrics{Avg: safe}}}
		each := make([]float64, n)
		for i := range each {
			each[i] = dps
			m.TankScore.SafeDpsEach = append(m.TankScore.SafeDpsEach, safe)
			m.TankScore.SurviveHps = append(m.TankScore.SurviveHps, hps)
		}
		return m, each
	}
	o := Default(1)
	o.OwnDps, o.Floors = 3, true
	value := func(safe, hps, dps float64) float64 {
		m, _ := tank(safe, hps, dps)
		return o.Score(m, n).Value
	}
	if got, want := value(1500, 300, 600)-value(1500, 300, 500), ScoreScale*3*100; math.Abs(got-want) > 1e-6 {
		t.Errorf("100 DPS more is worth %.2f, want %.2f", got, want)
	}
	// 100 DPS doesn't buy 50 healing past one healer, nor 50 SafeDPS under an average DPS member's.
	if value(1500, HealerHPS+50, 600) >= value(1500, HealerHPS, 500) {
		t.Error("damage bought healing past one healer")
	}
	if value(DpsSlot-50, 300, 600) >= value(DpsSlot, 300, 500) {
		t.Error("damage bought threat under an average DPS member's")
	}
	a, da := tank(1500, 300, 500)
	b, db := tank(1500, 300, 600)
	diff, _, ok := o.PairedDiff(a.TankScore, b.TankScore, da, db)
	if want := o.Score(b, n).Value - o.Score(a, n).Value; !ok || math.Abs(diff-want) > 1e-6 {
		t.Errorf("paired %.2f (%t), want the scores' difference %.2f", diff, ok, want)
	}
	if _, _, ok := o.PairedDiff(a.TankScore, b.TankScore, nil, nil); ok {
		t.Error("paired without each fight's own DPS")
	}
}
