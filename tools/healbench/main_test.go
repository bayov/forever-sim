package main

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/tools/healscore"
	googleProto "google.golang.org/protobuf/proto"
)

func init() { sim.RegisterAll() }

// raidBench is the bench's -role raid on a boss for a healer from req, with the defaults.
func raidBench(t *testing.T, healer, boss string) *healscore.Bench {
	t.Helper()
	f, err := healscore.LoadFight("../encounters/" + boss + ".json")
	if err != nil {
		t.Fatal(err)
	}
	o := healscore.Options{StopCast: 0.5, Reaction: 0.3, Role: "raid", Scale: 1, Healers: 2, Fillers: 7, Duration: f.KillSeconds}
	rsr := read("req/" + healer + ".json")
	return &healscore.Bench{O: o, Fight: f, Tank: healscore.FirstPlayer(read("../tankbench/req/warrior_protection.json")), Healer: healscore.FirstPlayer(rsr),
		Filler: healscore.FirstPlayer(read("../dps_report/req/mage__frost.json")), Buffs: rsr.Raid.Buffs, Debuffs: rsr.Raid.Debuffs}
}

// fightHps sims n fights from seed in one sim (one split of a concurrent run) and gives each
// fight's healing per second of the healers.
func fightHps(t *testing.T, b *healscore.Bench, seed int64, n int) []float64 {
	t.Helper()
	b.O.FirstSeed, b.O.Iterations, b.O.AllValues = seed, n, true
	req, err := b.Request(1, false)
	if err != nil {
		t.Fatal(err)
	}
	res := core.RunRaidSim(req)
	if res.Error != nil {
		t.Fatal(res.Error.Message)
	}
	hps := make([]float64, n)
	for pi, party := range res.RaidMetrics.Parties {
		for si, m := range party.Players {
			if b.Slots[pi][si] == healscore.RoleHealer {
				for i := range hps {
					hps[i] += m.Hps.AllValues[i]
				}
			}
		}
	}
	return hps
}

// A fight comes out the same whichever fights the sim ran before it, so a split's results don't
// depend on how many fights it has (or the machine's cores).
//
// A healer's rotation that found nothing to do skips its next checks until an action could be
// ready (apl_idle.go). It used to miss that a hit shows to the healer only a reaction time after it
// lands, with no event then, so it saw the hit late. Whether it skipped at all depends on how much
// skipping paid in the fights before (aplIdleTries), so a fight's healing depended on them.
func TestRaidFightsArePrefixStable(t *testing.T) {
	for _, c := range []struct {
		healer, boss string
		fights       int
	}{
		{"priest_holy_raid", "gharalis", 40},
		{"shaman_restoration_raid", "anara", 20},
	} {
		b := raidBench(t, c.healer, c.boss)
		const seed = 101
		together := fightHps(t, b, seed, c.fights)
		for i := range together {
			if alone := fightHps(t, b, seed+int64(i), 1)[0]; alone != together[i] {
				t.Errorf("%s on %s, fight %d (seed %d): %.3f HPS alone, %.3f after %d other fights",
					c.healer, c.boss, i, seed+int64(i), alone, together[i], i)
			}
		}
	}
}

// tankBench is the bench's -role tank on a boss for a healer request, with the defaults.
func tankBench(t *testing.T, rsr *proto.RaidSimRequest, boss string, fights int) *healscore.Bench {
	t.Helper()
	f, err := healscore.LoadFight("../encounters/" + boss + ".json")
	if err != nil {
		t.Fatal(err)
	}
	o := healscore.DefaultOptions("tank")
	o.Duration, o.Iterations = f.Duration("tank"), fights
	return &healscore.Bench{O: o, Fight: f, Tank: healscore.FirstPlayer(read("../tankbench/req/warrior_protection.json")), Healer: healscore.FirstPlayer(rsr),
		Filler: healscore.FirstPlayer(read("../dps_report/req/mage__frost.json")), Buffs: rsr.Raid.Buffs, Debuffs: rsr.Raid.Debuffs}
}

// isPace is the pace check: mana % at least the fight's remaining %.
func isPace(v *proto.APLValue) bool {
	c := v.GetCmp()
	return c != nil && c.Lhs.GetCurrentManaPercent() != nil && c.Rhs.GetRemainingTimePercent() != nil
}

// unpace drops the pace check from every And in a condition, and counts the ones it dropped.
func unpace(v *proto.APLValue) int {
	if v == nil {
		return 0
	}
	n := 0
	if and := v.GetAnd(); and != nil {
		kept := and.Vals[:0]
		for _, x := range and.Vals {
			if isPace(x) {
				n++
				continue
			}
			n += unpace(x)
			kept = append(kept, x)
		}
		and.Vals = kept
	}
	if or := v.GetOr(); or != nil {
		for _, x := range or.Vals {
			n += unpace(x)
		}
	}
	return n
}

// The priest tank healers run low alone on Sylvestris Dusksong's whole kill (310 s, both tanks): at
// the report's damage both end with about 3,000 mana (on Chromaggus, the Classic set's long stint, a
// few hundred: docs/healing_priest.md, Mana on Chromaggus). Their Flash Heal first lines (more healing
// a second for less a mana) only fire while the mana keeps pace with the fight, so the long fight
// spends less on them: more healing a mana than the same rotation without the pace check (Holy 3.97
// to 4.08, Discipline 4.09 to 4.17 at 200 fights, 2026-12-13 after the mixed team; before it, one
// tank for 240 s, 3.95 to 3.98 and 4.02 to 4.05; on Chromaggus 4.08 to 4.17 and 4.24 to 4.30). Since
// 2026-12-21 (HS4) only the Discipline tank healer has them: the Holy one leads with Greater Heal
// (4.75 to 4.79 for Discipline at 200 fights).
func TestPriestTankHealersPaceFlashHeal(t *testing.T) {
	for _, healer := range []string{"priest_discipline"} {
		paced := read("req/" + healer + ".json")
		unpaced := googleProto.Clone(paced).(*proto.RaidSimRequest)
		dropped := 0
		for _, item := range healscore.FirstPlayer(unpaced).Rotation.PriorityList {
			dropped += unpace(item.Action.GetCondition())
		}
		if dropped == 0 {
			t.Errorf("%s: no Flash Heal first line keeps pace with the fight", healer)
			continue
		}
		var perMana, manaEnd [2]float64
		for i, rsr := range []*proto.RaidSimRequest{unpaced, paced} {
			b := tankBench(t, rsr, "dusksong", 200)
			b.O.Healers = 1 // the healer alone, so its own mana decides
			r, err := b.Run(1, false)
			if err != nil {
				t.Fatal(err)
			}
			perMana[i], manaEnd[i] = r.Ehps*r.Duration/r.ManaSpent, r.ManaEnd
		}
		t.Logf("%s on Dusksong: %.3f -> %.3f healing a mana, %.0f -> %.0f mana left", healer, perMana[0], perMana[1], manaEnd[0], manaEnd[1])
		if perMana[1] <= perMana[0]+0.02 {
			t.Errorf("%s on Dusksong: paced %.3f healing a mana, not 0.02 above the unpaced %.3f", healer, perMana[1], perMana[0])
		}
	}
}

// The bench scores the preset as one healer of a mixed team, the role's share of the raid's 4
// healers (1 on the tanks, 3 on the raid): the preset first in a healer party with the stand-ins (a
// shaman among them in the raid role, for its Mana Tide), idle fillers up to the logs' 18 non-tanks,
// both tanks assigned in the tank role, and the deaths line from the logs.
func TestMixedTeam(t *testing.T) {
	stand := func(role string) []*proto.Player {
		ps, err := healscore.LoadStandIns("../..", role)
		if err != nil {
			t.Fatal(err)
		}
		return ps
	}
	for _, c := range []struct {
		role, boss string
	}{
		{"tank", "gharalis"}, {"tank", "dusksong"}, {"raid", "anara"}, {"raid", "kathris"},
	} {
		logs, err := healscore.ReadLogs("../encounters/" + c.boss + ".json")
		if err != nil {
			t.Fatal(err)
		}
		want := struct {
			tanks, healers, fillers int
			line                    float64
		}{2, 1, 0, 0} // no fillers in the tank role
		if c.boss == "dusksong" {
			want.healers = 2 // 39.5% of the logs' healing on her tanks since client 1.60.1.71619 (healscore TestSplitTeams)
		}
		if c.role == "tank" {
			want.line = healscore.TankLineDeaths
		} else {
			want.tanks, want.healers, want.fillers, want.line = 0, 3, logs.RaidSize-logs.Tanks-3, healscore.RaidLineDeaths
		}
		var b *healscore.Bench
		if c.role == "tank" {
			b = tankBench(t, read("req/druid_restoration.json"), c.boss, 10)
		} else {
			b = raidBench(t, "druid_restoration_raid", c.boss)
			b.O = healscore.DefaultOptions("raid")
			b.O.Duration = b.Fight.Duration("raid")
		}
		b.StandIns = stand(c.role)
		req, err := b.Request(1, false)
		if err != nil {
			t.Fatal(err)
		}
		if b.Tanks() != want.tanks || b.Healers() != want.healers || b.Fillers() != want.fillers {
			t.Errorf("%s %s: %d tanks, %d healers, %d fillers, want %d, %d, %d", c.role, c.boss, b.Tanks(), b.Healers(), b.Fillers(), want.tanks, want.healers, want.fillers)
		}
		if math.Abs(b.Line()-want.line) > 1e-9 || !(b.Line() > 0) {
			t.Errorf("%s %s: line %.4f deaths a fight, want %.4f", c.role, c.boss, b.Line(), want.line)
		}
		if got := b.Fight.Duration(c.role); got != healscore.KillSeconds("../encounters/"+c.boss+".json") {
			t.Errorf("%s %s: judged at %.0f s, not the logs' median kill", c.role, c.boss, got)
		}
		healerParty := -1
		shamans, presets := 0, 0
		for pi, party := range b.Slots {
			for si, r := range party {
				p := req.Raid.Parties[pi].Players[si]
				switch r {
				case healscore.RoleHealer, healscore.RoleStandIn:
					if r == healscore.RoleHealer {
						presets++
						healerParty = pi
						if si != 0 {
							t.Errorf("%s %s: the preset is in slot %d of its party, not first", c.role, c.boss, si)
						}
					} else if pi != healerParty {
						t.Errorf("%s %s: a stand-in in party %d, the preset's is %d", c.role, c.boss, pi, healerParty)
					}
					if p.Class == proto.Class_ClassShaman {
						shamans++
					}
					if want := 2 * map[string]int{"tank": 1}[c.role]; len(p.HealAssignment) != want {
						t.Errorf("%s %s: a healer assigned %d tanks, want %d", c.role, c.boss, len(p.HealAssignment), want)
					}
				case healscore.RoleFiller:
					if len(p.Rotation.GetPriorityList()) != 0 || len(p.Rotation.GetPrepullActions()) != 0 {
						t.Errorf("%s %s: a filler has a rotation (Ice Barrier soaks its damage)", c.role, c.boss)
					}
				}
			}
		}
		if presets != 1 || (shamans == 0) != (c.role == "tank") {
			t.Errorf("%s %s: %d presets and %d shamans in the healer party, want 1 and some in the raid role", c.role, c.boss, presets, shamans)
		}
		if c.boss == "gharalis" && c.role == "tank" && req.Encounter.Targets[0].TankSwapSeconds == 0 {
			t.Errorf("%s %s: the tanks don't trade the boss over the kill", c.role, c.boss)
		}
		// The boss trades the tanks by the logs' stretches and gaps over the kill, on every boss in the
		// tank role (Dusksong's main tank holding her alone), and nobody holds him in the raid role.
		if tg := req.Encounter.Targets[0]; c.role == "tank" && (len(tg.TankSwapStretchSeconds) != 3 || len(tg.TankSwapGapSeconds) != 3 || tg.MainTankShare <= 0 || tg.TankSwapSeconds <= 0) {
			t.Errorf("%s %s: no stretches and gaps (%v, %v, share %.2f, timer %.0f)", c.role, c.boss, tg.TankSwapStretchSeconds, tg.TankSwapGapSeconds, tg.MainTankShare, tg.TankSwapSeconds)
		}
		if tg := req.Encounter.Targets[0]; c.role == "raid" && len(tg.TankSwapStretchSeconds) != 0 {
			t.Errorf("%s %s: the untanked boss has stretches", c.role, c.boss)
		}
	}
}

// Two seeds share no fights: the bench spaces them a billion fights apart (seeds 101 and 202 used
// to share 899 of 1,000 fights).
func TestSeedsDisjoint(t *testing.T) {
	b := raidBench(t, "druid_restoration_raid", "anara")
	seeds := map[int64]int64{}
	for _, s := range []int64{101, 202} {
		b.O.Seed, b.O.Iterations = s, 1000
		req, err := b.Request(1, false)
		if err != nil {
			t.Fatal(err)
		}
		seeds[s] = req.SimOptions.RandomSeed
	}
	if d := seeds[202] - seeds[101]; d < 1000 && d > -1000 {
		t.Errorf("seeds 101 and 202 start %d fights apart: they share fights", d)
	}
}

// TestSafeStart: the safe carry's search starts between the highest scale with deaths in under 2% of
// fights and the next one simmed, and extrapolated past the ends the sims reached when none or all
// of them do.
func TestSafeStart(t *testing.T) {
	died := func(n int) healscore.Result {
		r := healscore.Result{Died: make([]float64, 100)}
		for i := 0; i < n; i++ {
			r.Died[i] = 1
		}
		return r
	}
	seen := map[float64]healscore.Result{0.5: died(0), 1: died(1), 2: died(4), 1.5: died(3)}
	if k := safeStart(seen); !(k > 1 && k < 1.5) {
		t.Errorf("start %.3f, want between 1 and 1.5", k)
	}
	if k := safeStart(map[float64]healscore.Result{1: died(5), 2: died(9)}); k >= 1 {
		t.Errorf("start %.3f with every scale over the line, want under 1", k)
	}
	if k := safeStart(map[float64]healscore.Result{1: died(0), 2: died(1)}); k != 2 {
		t.Errorf("start %.3f with no scale over the line, want 2", k)
	}
	if f := healscore.SafeFailure(died(2)); math.Abs(f-1) > 1e-9 {
		t.Errorf("SafeFailure of 2 deaths in 100 fights %.3f, want 1", f)
	}
}

// The both role trades the boss by the logs' stretches as the tank role does (it took the boss's
// melee unbroken before 2026-12-21): its tanks' damage on Gharalis is the tank role's within 5%, the
// raid's damage that lands on them included. Every player is topped off (the death floor's heal
// stream), so no death cuts a fight's damage short.
func TestBothRoleTradesTheBoss(t *testing.T) {
	dtps := map[string]float64{}
	for _, role := range []string{"tank", "both"} {
		b := tankBench(t, read("req/druid_restoration.json"), "gharalis", 40)
		b.O.Role = role
		req, err := b.Request(1, true)
		if err != nil {
			t.Fatal(err)
		}
		if tg := req.Encounter.Targets[0]; len(tg.TankSwapStretchSeconds) != 3 {
			t.Fatalf("%s: no stretches (%v)", role, tg.TankSwapStretchSeconds)
		}
		r, err := b.Run(1, true)
		if err != nil {
			t.Fatal(err)
		}
		dtps[role] = r.TankDtps
	}
	t.Logf("tank DTPS on Gharalis: tank role %.0f, both role %.0f", dtps["tank"], dtps["both"])
	if math.Abs(dtps["both"]/dtps["tank"]-1) > 0.05 {
		t.Errorf("tank DTPS on Gharalis: both role %.0f, %.1f%% off the tank role's %.0f", dtps["both"], 100*(dtps["both"]/dtps["tank"]-1), dtps["tank"])
	}
}

// Each healer keeps its request's own StopCast (a preset's knob, 2026-12-21): a request with none
// cancels at healscore.BenchStopCast, one with a negative value never (the sim reads it as 0), and
// -stopcast sets every healer's.
func TestStopCastPerRequest(t *testing.T) {
	b := raidBench(t, "priest_holy_raid", "kathris")
	b.O.Healers, b.O.Fillers = 3, 0
	stand, err := healscore.LoadStandIns("../..", "raid")
	if err != nil {
		t.Fatal(err)
	}
	b.StandIns = stand
	b.StandIns[0] = googleProto.Clone(stand[0]).(*proto.Player)
	b.StandIns[0].StopCastOverheal = 0.8
	b.StandIns[1] = googleProto.Clone(stand[1]).(*proto.Player)
	b.StandIns[1].StopCastOverheal = -1
	b.Healer = googleProto.Clone(b.Healer).(*proto.Player)
	b.Healer.StopCastOverheal = 0
	for _, c := range []struct {
		override float64
		want     []float64
	}{{-1, []float64{healscore.BenchStopCast, 0.8, -1}}, {0.75, []float64{0.75, 0.75, 0.75}}} {
		b.O.StopCast = c.override
		req, err := b.Request(1, false)
		if err != nil {
			t.Fatal(err)
		}
		var got []float64
		for pi, party := range b.Slots {
			for si, r := range party {
				if r == healscore.RoleHealer || r == healscore.RoleStandIn {
					got = append(got, req.Raid.Parties[pi].Players[si].StopCastOverheal)
				}
			}
		}
		if len(got) != 3 || got[0] != c.want[0] || got[1] != c.want[1] || got[2] != c.want[2] {
			t.Errorf("-stopcast %g: StopCast %v, want %v", c.override, got, c.want)
		}
	}
}

// A bench druid Innervates the team's priest, not itself (the logs' priests got 16 of 33 Innervates):
// its Innervate's target and its rotation's Innervate line point at the priest, and the priest has the
// aura. Alone in a team, it keeps Innervate on itself.
func TestDruidInnervatesThePriest(t *testing.T) {
	stand, err := healscore.LoadStandIns("../..", "raid")
	if err != nil {
		t.Fatal(err)
	}
	// Dusksong's whole kill at the logs' damage took the priest under the druid's line (35% mana) when it
	// ran 310 s; since client 1.60.1.71619 her kills run 197 s and the priest keeps its mana, so the fight
	// is the old kill's length.
	b := raidBench(t, "druid_restoration_raid", "dusksong")
	b.StandIns, b.O.Healers, b.O.Fillers, b.O.Iterations = stand, 3, 15, 5
	b.O.Duration = 310
	req, err := b.Request(1, false)
	if err != nil {
		t.Fatal(err)
	}
	druid, priest := int32(-1), int32(-1)
	for pi, party := range req.Raid.Parties {
		for si, p := range party.Players {
			if b.Slots[pi][si] == healscore.RoleHealer {
				druid = int32(pi*5 + si)
			} else if p.Class == proto.Class_ClassPriest {
				priest = int32(pi*5 + si)
			}
		}
	}
	dp := req.Raid.Parties[druid/5].Players[druid%5]
	if tg := dp.GetRestorationDruid().GetOptions().GetInnervateTarget(); tg.GetType() != proto.UnitReference_Player || tg.GetIndex() != priest {
		t.Fatalf("the druid Innervates %v, want the priest (player %d)", tg, priest)
	}
	lines := 0
	for _, item := range dp.Rotation.PriorityList {
		if cs := item.GetAction().GetCastSpell(); cs != nil && cs.SpellId.GetSpellId() == healscore.InnervateSpellID {
			lines++
			if cs.SpellId.Tag != druid {
				t.Errorf("the Innervate line casts tag %d, want the druid's index %d", cs.SpellId.Tag, druid)
			}
		}
	}
	if lines == 0 {
		t.Errorf("the druid's rotation has no Innervate line")
	}
	if self := healscore.FirstPlayer(read("req/druid_restoration_raid.json")).GetRestorationDruid().GetOptions().GetInnervateTarget(); self.GetType() != proto.UnitReference_Self {
		t.Errorf("the request's Innervate moved off the druid: %v", self)
	}
	res := core.RunRaidSim(req)
	if res.Error != nil {
		t.Fatal(res.Error.Message)
	}
	uptime := 0.0
	for _, a := range res.RaidMetrics.Parties[priest/5].Players[priest%5].Auras {
		if a.Id.GetSpellId() == healscore.InnervateSpellID {
			uptime += a.UptimeSecondsAvg
		}
	}
	t.Logf("Innervate on the priest: %.1f s a fight", uptime)
	if uptime <= 0 {
		t.Errorf("Innervate never lands on the priest")
	}

	alone := tankBench(t, read("req/druid_restoration.json"), "gharalis", 1)
	alone.StandIns, alone.O.Healers = stand, 1
	req, err = alone.Request(1, false)
	if err != nil {
		t.Fatal(err)
	}
	for pi, party := range alone.Slots {
		for si, r := range party {
			if r == healscore.RoleHealer {
				if tg := req.Raid.Parties[pi].Players[si].GetRestorationDruid().GetOptions().GetInnervateTarget(); tg.GetType() != proto.UnitReference_Self {
					t.Errorf("a druid alone Innervates %v, want itself", tg)
				}
			}
		}
	}
}
