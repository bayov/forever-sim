package sim

// Raids of the DPS Report's builds (tools/dps_report/req), for the raid sim's bug fixes and its
// buffs reaching their scope (docs/raid_sim.md, milestones B and M1b). Needs the item database:
// go test -tags with_db.

import (
	"crypto/sha256"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
	"github.com/wowsims/classic/sim/priest"
	"github.com/wowsims/classic/sim/shaman"
	"github.com/wowsims/classic/sim/warrior"
	"google.golang.org/protobuf/encoding/protojson"
	googleProto "google.golang.org/protobuf/proto"
)

const raidReqDir = "../tools/dps_report/req"

func raidReq(t testing.TB, name string) *proto.RaidSimRequest {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(raidReqDir, name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	rsr := &proto.RaidSimRequest{}
	if err := protojson.Unmarshal(data, rsr); err != nil {
		t.Fatal(err)
	}
	return rsr
}

func raidPlayer(t testing.TB, name string) *proto.Player {
	return raidReq(t, name).Raid.Parties[0].Players[0]
}

// raidReqNames is every request, or with base only the ones with no duty and no encounter
// variant (meta.json has neither "duty" nor "baseBuild").
func raidReqNames(t testing.TB, base bool) []string {
	files, _ := filepath.Glob(filepath.Join(raidReqDir, "*.json"))
	var names []string
	for _, f := range files {
		if strings.HasSuffix(f, ".meta.json") {
			continue
		}
		name := strings.TrimSuffix(filepath.Base(f), ".json")
		if base {
			meta, _ := os.ReadFile(filepath.Join(raidReqDir, name+".meta.json"))
			if strings.Contains(string(meta), `"duty"`) || strings.Contains(string(meta), `"baseBuild"`) {
				continue
			}
		}
		names = append(names, name)
	}
	slices.Sort(names)
	if len(names) == 0 {
		t.Fatal("no requests in " + raidReqDir)
	}
	return names
}

// raidOf puts players in parties of 5, in order, under the first request's buffs, debuffs
// and encounter.
func raidOf(t testing.TB, base string, players []*proto.Player, iterations int32) *proto.RaidSimRequest {
	var parties [][]*proto.Player
	for i, p := range players {
		if i%5 == 0 {
			parties = append(parties, nil)
		}
		parties[i/5] = append(parties[i/5], p)
	}
	return raidOfParties(t, base, parties, iterations)
}

// raidOfParties is raidOf with the parties given.
func raidOfParties(t testing.TB, base string, parties [][]*proto.Player, iterations int32) *proto.RaidSimRequest {
	rsr := raidReq(t, base)
	raid := &proto.Raid{Buffs: rsr.Raid.Buffs, Debuffs: rsr.Raid.Debuffs}
	for i, players := range parties {
		raid.Parties = append(raid.Parties, &proto.Party{})
		for j, p := range players {
			p.Name = fmt.Sprintf("%d", i*5+j)
			raid.Parties[i].Players = append(raid.Parties[i].Players, p)
		}
	}
	raid.NumActiveParties = int32(len(raid.Parties))
	rsr.Raid = raid
	rsr.SimOptions = &proto.SimOptions{Iterations: iterations, RandomSeed: 1}
	return rsr
}

func runRaid(t *testing.T, rsr *proto.RaidSimRequest) *proto.RaidSimResult {
	t.Helper()
	res := core.RunRaidSim(rsr)
	if res.Error != nil {
		msg := res.Error.Message
		t.Fatalf("raid sim failed: %s", msg[:min(len(msg), 400)])
	}
	return res
}

func memberDps(res *proto.RaidSimResult, party, slot int) *proto.DistributionMetrics {
	return res.RaidMetrics.Parties[party].Players[slot].GetDps()
}

// Bug: more than 200 auras on the boss panicked (aura.go registerAura). A fire mage puts 33
// there, so 6 failed.
func TestRaidForeverAuraCap(t *testing.T) {
	var players []*proto.Player
	for i := 0; i < 12; i++ {
		players = append(players, raidPlayer(t, "mage__fire"))
	}
	runRaid(t, raidOf(t, "mage__fire", players, 2))
}

// Check 3 and B's done-when: raids of 20 and 40 report builds run, a 40-player health
// fight included. Bugs: the aura cap, and presims indexed a 25-slot list by raid index.
func TestRaidForeverSize(t *testing.T) {
	base := raidReqNames(t, true)
	for _, size := range []int{20, 40} {
		for _, health := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d health=%v", size, health), func(t *testing.T) {
				var players []*proto.Player
				for i := 0; i < size; i++ {
					players = append(players, raidPlayer(t, base[i%len(base)]))
				}
				rsr := raidOf(t, "mage__fire", players, 2)
				if health {
					rsr.Encounter.UseHealth = true
					rsr.Encounter.Targets[0].Stats[stats.Health] = 6e6
				}
				res := runRaid(t, rsr)
				for p, party := range res.RaidMetrics.Parties {
					for s := range party.Players {
						if memberDps(res, p, s).Avg <= 0 {
							t.Errorf("member %d did no damage", p*5+s)
						}
					}
				}
			})
		}
	}
}

// Check 2: every base build twice in one raid, the second within noise of the build alone.
// Bugs: APL target-aura references found the first caster's aura with the spell id (Fire
// Vulnerability, Winter's Chill, Shadow Weaving, Light's Vigil, Hemorrhage), and two
// Enhancement shamans panicked on Stormstrike's fixed label.
func TestRaidForeverDoubles(t *testing.T) {
	if testing.Short() {
		t.Skip("about 45 s")
	}
	const iterations = 1000
	for _, name := range raidReqNames(t, true) {
		t.Run(name, func(t *testing.T) {
			alone := raidReq(t, name)
			alone.SimOptions.Iterations = iterations
			a := memberDps(runRaid(t, alone), 0, 0)
			d := memberDps(runRaid(t, raidOf(t, name, []*proto.Player{raidPlayer(t, name), raidPlayer(t, name)}, iterations)), 0, 1)
			limit := 4 * math.Sqrt(2) * a.Stdev / math.Sqrt(iterations)
			if diff := d.Avg - a.Avg; math.Abs(diff) > limit {
				t.Errorf("second %s: %+.1f DPS against alone, limit %.1f", name, diff, limit)
			}
		})
	}
}

// Bug: applyCharacterEffects and the rotation setup looked players up by their place in the
// party with the gaps taken out, and parties by their place with missing parties taken out.
// A nil player or party panicked.
func TestRaidForeverGaps(t *testing.T) {
	mage, fury := raidPlayer(t, "mage__fire"), raidPlayer(t, "warrior__fury")
	compact := raidOf(t, "warrior__fury", []*proto.Player{mage, fury}, 50)
	want := runRaid(t, googleProto.Clone(compact).(*proto.RaidSimRequest))

	check := func(t *testing.T, rsr *proto.RaidSimRequest, slots [][2]int) {
		res := runRaid(t, rsr)
		for i, s := range slots {
			if got, w := memberDps(res, s[0], s[1]).Avg, memberDps(want, 0, i).Avg; got != w {
				t.Errorf("member %d: %.3f DPS, %.3f without gaps", i, got, w)
			}
		}
	}
	t.Run("empty slots", func(t *testing.T) {
		rsr := googleProto.Clone(compact).(*proto.RaidSimRequest)
		p := rsr.Raid.Parties[0].Players
		rsr.Raid.Parties[0].Players = []*proto.Player{{}, p[0], nil, p[1]}
		check(t, rsr, [][2]int{{0, 1}, {0, 3}})
	})
	t.Run("missing party", func(t *testing.T) {
		rsr := googleProto.Clone(compact).(*proto.RaidSimRequest)
		rsr.Raid.Parties = []*proto.Party{nil, rsr.Raid.Parties[0]}
		rsr.Raid.NumActiveParties = 2
		res := runRaid(t, rsr)
		// The result keeps the parties where the request has them.
		if len(res.RaidMetrics.Parties) != 2 {
			t.Fatalf("%d parties in the result, want 2", len(res.RaidMetrics.Parties))
		}
		check(t, rsr, [][2]int{{1, 0}, {1, 1}})
	})
	t.Run("player reference past a missing party", func(t *testing.T) {
		rsr := googleProto.Clone(compact).(*proto.RaidSimRequest)
		rsr.Raid.Parties = []*proto.Party{nil, rsr.Raid.Parties[0]}
		rsr.Raid.NumActiveParties = 2
		env, _, _ := core.NewEnvironment(rsr.Raid, rsr.Encounter, rsr.SimOptions.Ruleset, false)
		unit := env.GetUnit(&proto.UnitReference{Type: proto.UnitReference_Player, Index: 6}, nil)
		if unit == nil || unit != &env.Raid.Parties[0].Players[1].GetCharacter().Unit {
			t.Errorf("raid index 6 found %v, want the warrior", unit)
		}
	})
}

// Bug: GetRaidBuffs wrote the class hooks' buffs (a mage's Arcane Brilliance) into the
// request.
func TestRaidForeverRequestUnchanged(t *testing.T) {
	rsr := raidOf(t, "mage__fire", []*proto.Player{raidPlayer(t, "mage__fire"), raidPlayer(t, "priest__shadow")}, 2)
	rsr.Raid.Buffs = &proto.RaidBuffs{}
	before := googleProto.Clone(rsr)
	runRaid(t, rsr)
	if !googleProto.Equal(before, rsr) {
		t.Errorf("the request changed: raid buffs %v", rsr.Raid.Buffs)
	}
}

// Bug: AddPartyBuffs ran twice for a class without its own (druid, shaman, warlock), so a
// druid's Atiesh counted double.
func TestRaidForeverAtiesh(t *testing.T) {
	druid := raidPlayer(t, "druid__balance")
	druid.Equipment.Items[proto.ItemSlot_ItemSlotMainHand] = &proto.ItemSpec{Id: 22632}
	druid.Equipment.Items[proto.ItemSlot_ItemSlotOffHand] = &proto.ItemSpec{}
	rsr := raidOf(t, "druid__balance", []*proto.Player{druid, raidPlayer(t, "mage__fire")}, 1)
	env, _, _ := core.NewEnvironment(rsr.Raid, rsr.Encounter, rsr.SimOptions.Ruleset, false)
	mage := env.Raid.Parties[0].Players[1].GetCharacter()
	if !mage.HasAura("Atiesh Greatstaff of the Guardian (MP5) 1") || mage.HasAura("Atiesh Greatstaff of the Guardian (MP5) 2") {
		t.Errorf("want one Atiesh on the druid's party")
	}
}

// Bug: the Imp's Blood Pact went raid-wide through the warlock's AddRaidBuffs. It's a party
// aura in Forever.
func TestRaidForeverBloodPact(t *testing.T) {
	stamina := func(raid *proto.Raid, party, slot int) float64 {
		res := core.ComputeStats(&proto.ComputeStatsRequest{Raid: raid, Encounter: raidReq(t, "rogue__subtlety").Encounter})
		return res.RaidStats.Parties[party].Players[slot].FinalStats.Stats[stats.Stamina]
	}
	lock := raidPlayer(t, "warlock__destruction")
	lock.GetWarlock().Options.Summon = proto.WarlockOptions_Imp
	players := []*proto.Player{lock, raidPlayer(t, "rogue__subtlety")}
	for i := 0; i < 3; i++ {
		players = append(players, raidPlayer(t, "mage__fire"))
	}
	players = append(players, raidPlayer(t, "rogue__subtlety")) // party 2
	rsr := raidOf(t, "rogue__subtlety", players, 1)
	rsr.Raid.Buffs.BloodPact = proto.TristateEffect_TristateEffectMissing
	alone := raidOf(t, "rogue__subtlety", []*proto.Player{raidPlayer(t, "rogue__subtlety")}, 1)
	alone.Raid.Buffs.BloodPact = proto.TristateEffect_TristateEffectMissing
	base := stamina(alone.Raid, 0, 0)
	if got := stamina(rsr.Raid, 0, 1); got <= base {
		t.Errorf("the warlock's party: %.0f Stamina, want more than %.0f", got, base)
	}
	if got := stamina(rsr.Raid, 1, 0); got != base {
		t.Errorf("another party: %.0f Stamina, want %.0f", got, base)
	}
}

// Bug: two warriors' Battle Shouts were one aura, so each receiver kept the first one's
// value. With 3 pieces of Battle Gear of Wrath a shout is 30 stronger.
func TestRaidForeverBattleShout(t *testing.T) {
	rsr := raidOf(t, "rogue__subtlety", []*proto.Player{raidPlayer(t, "rogue__subtlety")}, 1)
	rsr.Raid.Buffs.BattleShout = proto.TristateEffect_TristateEffectMissing
	ap := func(shouts ...bool) float64 {
		core.EnvHooks = []func(env *core.Environment){func(env *core.Environment) {
			unit := &env.Raid.Parties[0].Players[0].GetCharacter().Unit
			for _, wrath := range shouts {
				core.MakePermanent(core.BattleShoutAura(unit, 5, 0, wrath))
			}
		}}
		defer func() { core.EnvHooks = nil }()
		res := runRaid(t, googleProto.Clone(rsr).(*proto.RaidSimRequest))
		return res.RaidMetrics.Parties[0].Players[0].Dps.Avg
	}
	if strong, both := ap(true), ap(false, true); both != strong {
		t.Errorf("a shout and a stronger one: %.3f DPS, the stronger alone %.3f", both, strong)
	}
}

// Bug: a given Mana Tide (PartyBuffs.mana_tide_totems) paid every party member once for each
// member, five times in a party of 5.
func TestRaidForeverManaTide(t *testing.T) {
	var players []*proto.Player
	for i := 0; i < 5; i++ {
		players = append(players, raidPlayer(t, "mage__arcane"))
	}
	// 290 a tick before the class tuning of 2026-12-15, 363 (25% more) from it.
	t.Cleanup(func() { core.ForeverDateForTest("") })
	for _, c := range []struct {
		day  string
		tick int
	}{{"2026-12-14", 290}, {"", 363}} {
		core.ForeverDateForTest(c.day)
		rsr := raidOf(t, "mage__arcane", players, 20)
		rsr.Raid.Parties[0].Buffs = &proto.PartyBuffs{ManaTideTotems: 1}
		res := runRaid(t, rsr)
		for i, pl := range res.RaidMetrics.Parties[0].Players {
			gain := 0.0
			for _, r := range pl.Resources {
				if r.Id.GetSpellId() == core.ManaTideTotemActionID.SpellID {
					gain += r.Gain
				}
			}
			// One totem a fight (first at 60 s, 5 min cooldown), 4 ticks.
			if got := gain / 20; got != float64(4*c.tick) {
				t.Errorf("FOREVER_DATE %q: member %d gained %.0f mana from Mana Tide, want %d", c.day, i, got, 4*c.tick)
			}
		}
	}
}

// Bug: RaidBuffs.furious_howl was never read.
func TestRaidForeverFuriousHowl(t *testing.T) {
	dps := func(shout bool, howl bool) float64 {
		rsr := raidReq(t, "warrior__fury")
		rsr.SimOptions.Iterations = 50
		if !shout {
			rsr.Raid.Buffs.BattleShout = proto.TristateEffect_TristateEffectMissing
		}
		rsr.Raid.Buffs.FuriousHowl = howl
		return runRaid(t, rsr).RaidMetrics.Dps.Avg
	}
	if none, howl := dps(false, false), dps(false, true); howl <= none {
		t.Errorf("Furious Howl: %.1f DPS, none %.1f", howl, none)
	}
	// It shares Battle Shout's slot, and the shout is stronger.
	if shout, both := dps(true, false), dps(true, true); both != shout {
		t.Errorf("Battle Shout and Furious Howl: %.3f DPS, Battle Shout alone %.3f", both, shout)
	}
}

// Bug: in a health fight the duration variation still moved the end of fight the rotations
// see (GetRemainingDuration), and drew a random number each iteration.
func TestRaidForeverHealthFightVariation(t *testing.T) {
	run := func(variation float64) []byte {
		rsr := raidOf(t, "warlock__destruction", []*proto.Player{raidPlayer(t, "warlock__destruction"), raidPlayer(t, "rogue__subtlety")}, 30)
		rsr.Encounter.UseHealth = true
		rsr.Encounter.Targets[0].Stats[stats.Health] = 3e5
		rsr.Encounter.DurationVariation = variation
		b, _ := googleProto.MarshalOptions{Deterministic: true}.Marshal(runRaid(t, rsr).RaidMetrics.Dps)
		return b
	}
	if sha256.Sum256(run(20)) != sha256.Sum256(run(0)) {
		t.Errorf("a health fight's result depends on the duration variation")
	}
}

// crusaderPair is two paladins on Crusader duty, one with Libram of Fervor (194 Holy damage taken) and
// one without (161), in a raid with the settings' Judgement of the Crusader or without it.
func crusaderPair(t *testing.T, strongFirst bool, settings proto.TristateEffect) *proto.RaidSimRequest {
	strong := raidPlayer(t, "paladin__level_60_shock_ret-duty-crusader")
	strong.Equipment.Items[proto.ItemSlot_ItemSlotRanged] = &proto.ItemSpec{Id: 23203} // Libram of Fervor (the preset may wear another)
	weak := raidPlayer(t, "paladin__level_60_shock_ret-duty-crusader")
	weak.Equipment.Items[proto.ItemSlot_ItemSlotRanged] = &proto.ItemSpec{}
	players := []*proto.Player{strong, weak}
	if !strongFirst {
		players[0], players[1] = weak, strong
	}
	rsr := raidOf(t, "paladin__level_60_shock_ret-duty-crusader", players, 3)
	rsr.Raid.Debuffs.JudgementOfTheCrusader = settings
	return rsr
}

// The strongest Judgement of the Crusader counts (user ruling 2027-01-01, Forever's Warcraft Logs): once
// the stronger of two paladins has judged, the weaker one's judgements never lower the bonus,
// whichever of them registered first. Over the settings' permanent 161 it counts too.
func TestRaidForeverJudgementOfTheCrusader(t *testing.T) {
	for _, settings := range []proto.TristateEffect{proto.TristateEffect_TristateEffectMissing, proto.TristateEffect_TristateEffectImproved} {
		for strongSlot := range 2 {
			rsr := crusaderPair(t, strongSlot == 0, settings)
			judged, bad := map[string]int{}, 0
			core.EnvHooks = []func(env *core.Environment){func(env *core.Environment) {
				boss := env.Encounter.TargetUnits[0]
				strong := &env.Raid.Parties[0].Players[strongSlot].GetCharacter().Unit
				want := 0.0
				if settings != proto.TristateEffect_TristateEffectMissing {
					want = 161
				}
				core.MakePermanent(boss.RegisterAura(core.Aura{
					Label: "JotC check",
					OnSpellHitTaken: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) {
						// The judgement's own hit comes before it puts the debuff up.
						if want > 0 && math.Abs(boss.PseudoStats.SchoolBonusDamageTaken[stats.SchoolIndexHoly]-want) > 0.01 {
							bad++
						}
						if spell.ActionID.SpellID == 20303 {
							judged[spell.Unit.Label]++
							if spell.Unit == strong {
								want = 194
							} else if want == 0 {
								want = 161
							}
						}
					},
					OnReset: func(_ *core.Aura, _ *core.Simulation) {
						want = core.TernaryFloat64(settings == proto.TristateEffect_TristateEffectMissing, 0, 161)
					},
				}))
			}}
			runRaid(t, rsr)
			core.EnvHooks = nil
			if len(judged) != 2 || bad > 0 {
				t.Errorf("settings %v, the stronger in slot %d: judgements %v, %d hits with the wrong bonus", settings, strongSlot, judged, bad)
			}
		}
	}
}

// What each judgement does to the one up: a weaker one nothing, an equal one takes it over, a stronger
// one replaces it, and a weaker one goes on again once it ran out. The settings' permanent one
// comes back when a stronger paladin's runs out.
func TestRaidForeverJudgementOfTheCrusaderSteps(t *testing.T) {
	for _, settings := range []proto.TristateEffect{proto.TristateEffect_TristateEffectMissing, proto.TristateEffect_TristateEffectImproved} {
		rsr := crusaderPair(t, true, settings)
		for _, player := range rsr.Raid.Parties[0].Players[:2] {
			idle(player)
			player.DistanceFromTarget = 20 // no swings, which would refresh it
		}
		base := 0.0
		if settings != proto.TristateEffect_TristateEffectMissing {
			base = 161
		}
		sim := stepRaid(rsr)
		boss := sim.Encounter.TargetUnits[0]
		jotc := boss.GetAura("Judgement of the Crusader")
		a, b := &member(sim, 0, 0).Unit, &member(sim, 0, 1).Unit
		holy := func(at float64, label string, want float64) {
			if got := boss.PseudoStats.SchoolBonusDamageTaken[stats.SchoolIndexHoly]; math.Abs(got-want) > 0.01 {
				t.Errorf("settings %v at %.0f sec, %s: %.1f Holy damage taken, want %.1f", settings, at, label, got, want)
			}
		}
		// Every judgement here lasts 40 sec and nothing refreshes it.
		for _, step := range []struct {
			at     float64
			caster *core.Unit
			bonus  float64
			label  string
			want   float64
		}{
			{1, b, 161, "the first", 161},
			{5, a, 194, "a stronger one", 194},
			{10, b, 161, "a weaker one", 194},
			{44, nil, 0, "the stronger one still up", 194},
			{46, nil, 0, "the stronger one ran out", base},
			{50, b, 161, "a weaker one after it", 161},
			{60, a, 194, "the stronger one again", 194},
			{70, b, 194, "an equal one", 194},
			{105, nil, 0, "the equal one 35 sec in", 194},
			{111, nil, 0, "the equal one ran out", base},
		} {
			raidAt(sim, step.at, func(sim *core.Simulation) {
				if step.caster != nil {
					core.JudgeTheCrusader(sim, jotc, step.caster, step.bonus)
				}
				holy(step.at, step.label, step.want)
			})
		}
		runSteps(sim)
	}
}

// idle takes the player's rotation away, so only what a test casts happens.
func idle(p *proto.Player) *proto.Player {
	p.Rotation = &proto.APLRotation{}
	return p
}

// stepRaid starts the request's sim for a test to step through with raidAt.
func stepRaid(rsr *proto.RaidSimRequest) *core.Simulation {
	sim := core.NewSim(rsr, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	return sim
}

func raidAt(sim *core.Simulation, seconds float64, fn func(sim *core.Simulation)) {
	sim.AddPendingAction(&core.PendingAction{NextActionAt: core.DurationFromSeconds(seconds), OnAction: fn})
}

func runSteps(sim *core.Simulation) {
	for !sim.Step() {
	}
}

func member(sim *core.Simulation, party, slot int) *core.Character {
	return sim.Raid.Parties[party].Players[slot].GetCharacter()
}

// castFree puts out a spell's effects at once, without its cost, cast time or GCD.
func castFree(sim *core.Simulation, spell *core.Spell) {
	spell.ApplyEffects(sim, spell.Unit.CurrentTarget, spell)
}

func topRank(t *testing.T, ranks []*core.Spell) *core.Spell {
	t.Helper()
	for i := len(ranks) - 1; i >= 0; i-- {
		if ranks[i] != nil {
			return ranks[i]
		}
	}
	t.Fatal("no rank known")
	return nil
}

func auraUp(char *core.Unit, label string) bool {
	return char.GetAura(label).IsActive()
}

// Check 4: a party buff reaches only its own party, a raid buff every player and no pet.
// Strength of Earth Totem and Battle Shout reach the raid, and Mana Spring Totem and Dark
// Inspiration the caster's party.
func TestRaidForeverBuffScope(t *testing.T) {
	rsr := raidOfParties(t, "mage__fire", [][]*proto.Player{
		{idle(raidPlayer(t, "shaman__enhancement-level60")), raidPlayer(t, "priest__shadow"), idle(raidPlayer(t, "mage__fire"))},
		{idle(raidPlayer(t, "warrior__fury")), idle(raidPlayer(t, "mage__fire")), idle(raidPlayer(t, "warlock__destruction"))},
	}, 1)
	rsr.Raid.Buffs = &proto.RaidBuffs{}
	sim := stepRaid(rsr)
	sham := sim.Raid.Parties[0].Players[0].(shaman.ShamanAgent).GetShaman()
	shadow := sim.Raid.Parties[0].Players[1].(priest.PriestAgent).GetPriest()
	fury := sim.Raid.Parties[1].Players[0].(warrior.WarriorAgent).GetWarrior()
	everyone := []*core.Character{member(sim, 0, 0), member(sim, 0, 1), member(sim, 0, 2), member(sim, 1, 0), member(sim, 1, 1), member(sim, 1, 2)}
	imp := member(sim, 1, 2).Pets[0]

	raidAt(sim, 1, func(sim *core.Simulation) {
		castFree(sim, topRank(t, sham.StrengthOfEarthTotem))
		castFree(sim, topRank(t, sham.ManaSpringTotem))
		castFree(sim, fury.BattleShout.Spell)
	})
	raidAt(sim, 2, func(sim *core.Simulation) {
		for i, char := range everyone {
			for _, label := range []string{"Strength of Earth Totem", "Battle Shout"} {
				if !auraUp(&char.Unit, label) {
					t.Errorf("member %d has no %s", i, label)
				}
			}
		}
		for _, label := range []string{"Strength of Earth Totem", "Battle Shout"} {
			if auraUp(&imp.Unit, label) {
				t.Errorf("the warlock's pet has %s", label)
			}
		}
		// Mana Spring reaches the shaman's party's players with mana.
		for i, want := range []bool{true, true, true, false, false, false} {
			if got := auraUp(&everyone[i].Unit, "Mana Spring Totem (Rank 4)"); got != want {
				t.Errorf("member %d has Mana Spring: %v, want %v", i, got, want)
			}
		}
	})
	// The priest's Mind Blasts and Mind Flays put Dark Inspiration on the party's mage while
	// it's on the priest, and never on the other party's.
	up := 0
	for s := 3; s < 60; s++ {
		raidAt(sim, float64(s), func(sim *core.Simulation) {
			if on := shadow.DarkInspirationAura.IsActive(); on != auraUp(&member(sim, 0, 2).Unit, "Dark Inspiration") {
				t.Errorf("at %ds: Dark Inspiration up on the priest %v, on the party's mage %v", s, on, !on)
			} else if on {
				up++
			}
			if member(sim, 1, 1).GetAura("Dark Inspiration") != nil {
				t.Errorf("the other party's mage has Dark Inspiration")
			}
		})
	}
	runSteps(sim)
	if up == 0 {
		t.Errorf("Dark Inspiration never came up")
	}
}

// Check 4: a cast Battle Shout reaches the raid, and of two warriors' shouts the strongest
// counts, whichever came first. With 3 pieces of Battle Gear of Wrath a shout is 30 stronger.
// The rogue is in neither warrior's party, and wears nothing: its report set's procs give attack power too.
func TestRaidForeverCastBattleShout(t *testing.T) {
	wrath := raidPlayer(t, "warrior__fury")
	for slot, id := range map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotHead: 16963, proto.ItemSlot_ItemSlotShoulder: 16961, proto.ItemSlot_ItemSlotChest: 16966} {
		wrath.Equipment.Items[slot] = &proto.ItemSpec{Id: id}
	}
	bareRogue := raidPlayer(t, "rogue__subtlety")
	bareRogue.Equipment = &proto.EquipmentSpec{}
	gains := func(strongFirst bool) (first, second float64) {
		rsr := raidOfParties(t, "rogue__subtlety", [][]*proto.Player{
			{idle(raidPlayer(t, "warrior__fury"))}, {idle(googleProto.Clone(wrath).(*proto.Player))}, {idle(googleProto.Clone(bareRogue).(*proto.Player))},
		}, 1)
		rsr.Raid.Buffs.BattleShout = proto.TristateEffect_TristateEffectMissing
		sim := stepRaid(rsr)
		shouts := []*core.Spell{
			sim.Raid.Parties[0].Players[0].(warrior.WarriorAgent).GetWarrior().BattleShout.Spell,
			sim.Raid.Parties[1].Players[0].(warrior.WarriorAgent).GetWarrior().BattleShout.Spell,
		}
		if strongFirst {
			shouts[0], shouts[1] = shouts[1], shouts[0]
		}
		rogue := member(sim, 2, 0)
		var base float64
		raidAt(sim, 1, func(sim *core.Simulation) {
			base = rogue.GetStat(stats.AttackPower)
			castFree(sim, shouts[0])
			first = rogue.GetStat(stats.AttackPower) - base
		})
		raidAt(sim, 2, func(sim *core.Simulation) {
			castFree(sim, shouts[1])
			second = rogue.GetStat(stats.AttackPower) - base
		})
		runSteps(sim)
		return first, second
	}
	weak, both := gains(false)
	strong, bothReversed := gains(true)
	if weak <= 0 || strong <= weak {
		t.Errorf("a shout gives another party %.1f attack power, a Wrath shout %.1f", weak, strong)
	}
	if both != strong || bothReversed != strong {
		t.Errorf("both shouts give %.1f attack power (%.1f the other way round), the stronger %.1f", both, bothReversed, strong)
	}
}

// Check 4: a dropped totem's buff stays while a second shaman's identical totem still stands,
// on the receivers and on the first shaman. It ends with the last of them.
func TestRaidForeverTotemHolds(t *testing.T) {
	for _, firstEndsFirst := range []bool{true, false} {
		rsr := raidOfParties(t, "mage__fire", [][]*proto.Player{
			{idle(raidPlayer(t, "shaman__enhancement-level60"))}, {idle(raidPlayer(t, "shaman__enhancement-level60"))}, {idle(raidPlayer(t, "mage__fire"))},
		}, 1)
		rsr.Raid.Buffs = &proto.RaidBuffs{}
		sim := stepRaid(rsr)
		shamans := []*shaman.Shaman{
			sim.Raid.Parties[0].Players[0].(shaman.ShamanAgent).GetShaman(),
			sim.Raid.Parties[1].Players[0].(shaman.ShamanAgent).GetShaman(),
		}
		mage := member(sim, 2, 0)
		ends := []int{0, 1}
		if !firstEndsFirst {
			ends = []int{1, 0}
		}
		const soe, goa = "Strength of Earth Totem", "Grace of Air Totem"
		check := func(when string, units []*core.Unit, label string, want bool) {
			for _, unit := range units {
				if got := auraUp(unit, label); got != want {
					t.Errorf("%s: %s up on %s: %v, want %v", when, label, unit.Label, got, want)
				}
			}
		}
		raidAt(sim, 1, func(sim *core.Simulation) {
			castFree(sim, topRank(t, shamans[0].StrengthOfEarthTotem))
			castFree(sim, topRank(t, shamans[0].GraceOfAirTotem))
		})
		raidAt(sim, 2, func(sim *core.Simulation) {
			castFree(sim, topRank(t, shamans[1].StrengthOfEarthTotem))
			castFree(sim, topRank(t, shamans[1].GraceOfAirTotem))
		})
		raidAt(sim, 3, func(sim *core.Simulation) {
			// Stoneskin and Windwall take the slots of the first shaman to end theirs.
			castFree(sim, topRank(t, shamans[ends[0]].StoneskinTotem))
			castFree(sim, topRank(t, shamans[ends[0]].WindwallTotem))
			everyone := []*core.Unit{&shamans[0].Unit, &shamans[1].Unit, &mage.Unit}
			check("one totem left", everyone, soe, true)
			check("one totem left", everyone, goa, true)
			// The buff lasts as long as the totem left standing.
			want := core.DurationFromSeconds(float64(2-ends[0])) + 5*time.Minute
			if got := mage.GetAura(soe).ExpiresAt(); got != want {
				t.Errorf("the buff runs out at %s, want %s", got, want)
			}
		})
		raidAt(sim, 4, func(sim *core.Simulation) {
			castFree(sim, topRank(t, shamans[ends[1]].StoneskinTotem))
			castFree(sim, topRank(t, shamans[ends[1]].WindwallTotem))
			everyone := []*core.Unit{&shamans[0].Unit, &shamans[1].Unit, &mage.Unit}
			check("both totems gone", everyone, soe, false)
			check("both totems gone", everyone, goa, false)
		})
		runSteps(sim)
	}
}

// A wolf's cast Furious Howl reaches the raid's players in Battle Shout's slot, but not
// another hunter's pet.
func TestRaidForeverCastFuriousHowl(t *testing.T) {
	wolf := idle(raidPlayer(t, "hunter__beast-mastery"))
	wolf.GetHunter().Options.PetType = proto.Hunter_Options_Wolf
	rsr := raidOfParties(t, "rogue__subtlety", [][]*proto.Player{
		{wolf}, {idle(raidPlayer(t, "rogue__subtlety")), idle(raidPlayer(t, "hunter__beast-mastery"))},
	}, 1)
	rsr.Raid.Buffs.BattleShout = proto.TristateEffect_TristateEffectMissing
	sim := stepRaid(rsr)
	var howl *core.Spell
	for _, pet := range member(sim, 0, 0).Pets {
		if spell := pet.GetSpell(core.ActionID{SpellID: 24597}); spell != nil {
			howl = spell
		}
	}
	if howl == nil {
		t.Fatal("the wolf has no Furious Howl")
	}
	rogue := member(sim, 1, 0)
	raidAt(sim, 1, func(sim *core.Simulation) {
		ap := rogue.GetStat(stats.AttackPower)
		castFree(sim, howl)
		if got := rogue.GetStat(stats.AttackPower) - ap; got != 83 {
			t.Errorf("another party's rogue gains %.1f attack power from Furious Howl, want 83", got)
		}
		for _, pet := range member(sim, 1, 1).Pets {
			if auraUp(&pet.Unit, "Furious Howl") {
				t.Errorf("another hunter's pet has Furious Howl")
			}
		}
	})
	runSteps(sim)
}

// The weapon totem per receiver: a receiver takes one of Windfury and Flametongue Totem, the
// last one placed (the user saw them replace each other on the beta, 2026-11-08). That goes for
// everyone: a rogue, a mage it does nothing for, the Elemental shaman who dropped Windfury and
// the Enhancement shaman with Windfury Weapon (since Blizzard's hotfixes of 2026-11-10 it gets
// both procs). When Windfury Totem goes, everyone takes Flametongue.
func TestRaidForeverWeaponTotems(t *testing.T) {
	const windfury, flametongue = "Windfury Totem (Rank 3)", "Flametongue Totem (Rank 4)"
	for _, windfuryFirst := range []bool{true, false} {
		rsr := raidOfParties(t, "rogue__combat-swords", [][]*proto.Player{
			{idle(raidPlayer(t, "shaman__enhancement-level60"))},
			{idle(raidPlayer(t, "shaman__elemental-level60"))},
			{idle(raidPlayer(t, "rogue__combat-swords")), idle(raidPlayer(t, "mage__fire"))},
		}, 1)
		rsr.Raid.Buffs = &proto.RaidBuffs{}
		sim := stepRaid(rsr)
		enh := sim.Raid.Parties[0].Players[0].(shaman.ShamanAgent).GetShaman()
		ele := sim.Raid.Parties[1].Players[0].(shaman.ShamanAgent).GetShaman()
		rogue := member(sim, 2, 0)
		totems := []*core.Spell{topRank(t, ele.WindfuryTotem), topRank(t, enh.FlametongueTotem)}
		if !windfuryFirst {
			totems[0], totems[1] = totems[1], totems[0]
		}
		holds := func(when string, unit *core.Unit, want string) {
			for _, label := range []string{windfury, flametongue} {
				if got := auraUp(unit, label); got != (label == want) {
					t.Errorf("windfury first %v, %s: %s up on %s: %v", windfuryFirst, when, label, unit.Label, got)
				}
			}
		}
		raidAt(sim, 1, func(sim *core.Simulation) { castFree(sim, totems[0]) })
		last := flametongue
		if !windfuryFirst {
			last = windfury
		}
		raidAt(sim, 2, func(sim *core.Simulation) {
			castFree(sim, totems[1])
			holds("both totems", &rogue.Unit, last)
			holds("both totems", &member(sim, 2, 1).Unit, last)
			holds("both totems", &enh.Unit, last)
			holds("both totems", &ele.Unit, last)
		})
		raidAt(sim, 3, func(sim *core.Simulation) {
			castFree(sim, topRank(t, ele.GraceOfAirTotem))
			holds("Flametongue left", &rogue.Unit, flametongue)
			holds("Flametongue left", &ele.Unit, flametongue)
			holds("Flametongue left", &enh.Unit, flametongue)
		})
		runSteps(sim)
	}
}

// Player.raid_buffs replaces the raid's buffs whole, and the player's class hook doesn't
// run: a mage with its own empty set has no Arcane Brilliance, and a Balance druid with its own
// set gives the raid no Moonkin Aura.
func TestRaidForeverOwnRaidBuffs(t *testing.T) {
	encounter := raidReq(t, "mage__fire").Encounter
	final := func(raid *proto.Raid, party, slot int) stats.Stats {
		res := core.ComputeStats(&proto.ComputeStatsRequest{Raid: raid, Encounter: encounter})
		return stats.FromFloatArray(res.RaidStats.Parties[party].Players[slot].FinalStats.Stats)
	}
	raidWith := func(raidBuffs *proto.RaidBuffs, players ...*proto.Player) *proto.Raid {
		rsr := raidOf(t, "mage__fire", players, 1)
		rsr.Raid.Buffs = raidBuffs
		return rsr.Raid
	}
	mageWith := func(own *proto.RaidBuffs) *proto.Player {
		p := raidPlayer(t, "mage__fire")
		p.RaidBuffs = own
		return p
	}
	full := raidReq(t, "mage__fire").Raid.Buffs

	// Replaced whole: the raid's set doesn't matter.
	own := &proto.RaidBuffs{ArcaneBrilliance: true, GiftOfTheWild: proto.TristateEffect_TristateEffectRegular}
	if got, want := final(raidWith(full, mageWith(own), raidPlayer(t, "rogue__subtlety")), 0, 0), final(raidWith(own, raidPlayer(t, "mage__fire")), 0, 0); got != want {
		t.Errorf("a mage with its own buffs in a buffed raid: %v, alone with them as the raid's: %v", got, want)
	}
	// No hook: the mage's own Arcane Brilliance isn't there.
	if got, want := final(raidWith(full, mageWith(&proto.RaidBuffs{})), 0, 0)[stats.Intellect], final(raidWith(&proto.RaidBuffs{}, mageWith(&proto.RaidBuffs{ArcaneBrilliance: true})), 0, 0)[stats.Intellect]; got >= want {
		t.Errorf("a mage with its own empty buffs has %.0f Intellect, with Arcane Brilliance %.0f", got, want)
	}
	// The druid's hook gives Moonkin Aura to the raid, but not with its own set.
	crit := func(druidOwn *proto.RaidBuffs) float64 {
		druid := raidPlayer(t, "druid__balance")
		druid.RaidBuffs = druidOwn
		return final(raidWith(&proto.RaidBuffs{}, druid, raidPlayer(t, "mage__fire")), 0, 1)[stats.SpellCrit]
	}
	alone := final(raidWith(&proto.RaidBuffs{}, raidPlayer(t, "mage__fire")), 0, 0)[stats.SpellCrit]
	if hooked, owned := crit(nil), crit(&proto.RaidBuffs{}); hooked <= alone || owned != alone {
		t.Errorf("the mage's spell crit next to a Balance druid: %.2f, next to one with its own buffs %.2f, alone %.2f", hooked, owned, alone)
	}
}

// Two shamans with one rotation drop the air totems the raid assigned each of them.
func TestRaidForeverAssignedTotems(t *testing.T) {
	rotation := &proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: []*proto.APLListItem{{Action: &proto.APLAction{
		Condition: &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{
			Op:  proto.APLValueCompare_OpLe,
			Lhs: &proto.APLValue{Value: &proto.APLValue_TotemRemainingTime{TotemRemainingTime: &proto.APLValueTotemRemainingTime{TotemType: proto.ShamanTotems_Air}}},
			Rhs: &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: "0s"}}},
		}}},
		Action: &proto.APLAction_CastAssignedTotem{CastAssignedTotem: &proto.APLActionCastAssignedTotem{TotemType: proto.ShamanTotems_Air}},
	}}}}
	var players []*proto.Player
	for _, air := range []proto.AirTotem{proto.AirTotem_WindfuryTotem, proto.AirTotem_GraceOfAirTotem, proto.AirTotem_NoAirTotem} {
		p := raidPlayer(t, "shaman__enhancement-level60")
		p.Rotation = rotation
		p.AssignedTotems = &proto.AssignedTotems{Air: air}
		players = append(players, p)
	}
	res := runRaid(t, raidOf(t, "shaman__enhancement-level60", players, 1))
	casts := func(slot int, spellID int32) int32 {
		for _, action := range res.RaidMetrics.Parties[0].Players[slot].Actions {
			if action.Id.GetSpellId() == spellID {
				n := int32(0)
				for _, target := range action.Targets {
					n += target.Casts
				}
				return n
			}
		}
		return 0
	}
	const windfuryTotem, graceOfAir = 10614, 10627
	for slot, want := range [][2]bool{{true, false}, {false, true}, {false, false}} {
		if got := [2]bool{casts(slot, windfuryTotem) > 0, casts(slot, graceOfAir) > 0}; got != want {
			t.Errorf("shaman %d cast Windfury Totem, Grace of Air Totem: %v, want %v", slot, got, want)
		}
	}
}

// B's rule: none of the fixes moves a single-player number. With RAID_FOREVER_HASHES set,
// this writes a hash of each report request's whole result (metrics sorted, first iteration's
// logs included) at its own seed and iterations, to diff against the same run on the commit
// before.
func TestRaidForeverReportHashes(t *testing.T) {
	out := os.Getenv("RAID_FOREVER_HASHES")
	if out == "" {
		t.Skip("set RAID_FOREVER_HASHES to a file to write")
	}
	if err := os.WriteFile(out, []byte(reportHashes(t)), 0644); err != nil {
		t.Fatal(err)
	}
}

func reportHashes(t *testing.T) string {
	var lines []string
	for _, name := range raidReqNames(t, false) {
		rsr := raidReq(t, name)
		rsr.SimOptions.DebugFirstIteration = true
		lines = append(lines, fmt.Sprintf("%s %x", name, sha256.Sum256(canonicalResult(runRaid(t, rsr)))))
	}
	return strings.Join(lines, "\n") + "\n"
}

// The report requests' results against the committed hashes (testdata/report_hashes.txt): a change that
// moves a single-player result fails here. When a result moves on purpose, write the file again with
// RAID_FOREVER_HASHES=testdata/report_hashes.txt and say why in the commit.
func TestRaidForeverReportHashesStable(t *testing.T) {
	if testing.Short() {
		t.Skip("about 30 s")
	}
	want, err := os.ReadFile("testdata/report_hashes.txt")
	if err != nil {
		t.Fatal(err)
	}
	wantLines := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(string(want)), "\n") {
		if name, h, ok := strings.Cut(l, " "); ok {
			wantLines[name] = h
		}
	}
	for _, l := range strings.Split(strings.TrimSpace(reportHashes(t)), "\n") {
		name, h, _ := strings.Cut(l, " ")
		if w, ok := wantLines[name]; !ok {
			t.Errorf("%s isn't in testdata/report_hashes.txt", name)
		} else if w != h {
			t.Errorf("%s's result moved", name)
		}
	}
}

// canonicalResult marshals a result with its metric lists sorted, since actions, auras and
// resources come out in map order.
func canonicalResult(res *proto.RaidSimResult) []byte {
	res = googleProto.Clone(res).(*proto.RaidSimResult)
	mo := googleProto.MarshalOptions{Deterministic: true}
	key := func(m googleProto.Message) string { b, _ := mo.Marshal(m); return string(b) }
	var fix func(u *proto.UnitMetrics)
	fix = func(u *proto.UnitMetrics) {
		slices.SortFunc(u.Actions, func(a, b *proto.ActionMetrics) int { return strings.Compare(key(a), key(b)) })
		slices.SortFunc(u.Auras, func(a, b *proto.AuraMetrics) int { return strings.Compare(key(a), key(b)) })
		slices.SortFunc(u.Resources, func(a, b *proto.ResourceMetrics) int { return strings.Compare(key(a), key(b)) })
		for _, p := range u.Pets {
			fix(p)
		}
	}
	for _, party := range res.RaidMetrics.Parties {
		for _, player := range party.Players {
			fix(player)
		}
	}
	for _, target := range res.EncounterMetrics.GetTargets() {
		fix(target)
	}
	b, _ := mo.Marshal(res)
	return b
}

// Bug: self-targeted damage (Consecration, a Goblin Sapper's hit on its user) read the attack tables by
// raid index, not unit index (spell_result.go). A raid with gaps, like the resolver's, where placeholders
// aren't units, has raid indexes past the unit count, and that panicked.
func TestRaidForeverSelfDamageLaterGroups(t *testing.T) {
	rsr := raidOf(t, "mage__fire", []*proto.Player{raidPlayer(t, "mage__fire"), raidPlayer(t, "warrior__fury")}, 30)
	rsr.Raid.Parties = append(rsr.Raid.Parties, &proto.Party{Players: []*proto.Player{raidPlayer(t, "paladin__level_60"), raidPlayer(t, "mage__arcane")}})
	rsr.Raid.Parties[0].Players = append([]*proto.Player{{}, {}}, rsr.Raid.Parties[0].Players...) // slots 0 and 1 empty
	rsr.Raid.NumActiveParties = 2
	rsr.SimOptions.DebugFirstIteration = true
	runRaid(t, rsr)
}

// Every report build runs below level 60 with the raid's armor debuffs given, as the class sims' default
// debuffs do. A build's own cast debuff and the given one rank by level, and two ranks of one debuff
// under one label were an error (a warlock's Curse of Recklessness, a rogue's Expose Armor).
func TestRaidForeverLowLevelGivenDebuffs(t *testing.T) {
	for _, name := range raidReqNames(t, false) {
		for _, level := range []int32{30, 50, 55} {
			rsr := raidReq(t, name)
			rsr.SimOptions.Iterations = 1
			for _, party := range rsr.Raid.Parties {
				for _, p := range party.Players {
					p.Level = level
				}
			}
			d := rsr.Raid.Debuffs
			if d == nil {
				d = &proto.Debuffs{}
				rsr.Raid.Debuffs = d
			}
			d.CurseOfRecklessness, d.FaerieFire, d.SunderArmor = true, true, true
			d.ExposeArmor = proto.TristateEffect_TristateEffectRegular
			if res := core.RunRaidSim(rsr); res.Error != nil {
				msg := res.Error.Message
				t.Errorf("%s at %d: %s", name, level, msg[:min(len(msg), 200)])
			}
		}
	}
}

// A party with an empty slot gives the same raid DPS run serially and split across goroutines.
func TestRaidForeverEmptySlotConcurrent(t *testing.T) {
	rsr := raidReq(t, raidReqNames(t, false)[0])
	rsr.SimOptions.Iterations = 40
	pl := rsr.Raid.Parties[0].Players[0]
	rsr.Raid.Parties[0].Players = []*proto.Player{{}, pl}
	serial := runRaid(t, rsr)
	conc := core.RunRaidSimConcurrent(rsr)
	if conc.Error != nil {
		t.Fatal(conc.Error.Message)
	}
	if a, b := serial.RaidMetrics.Dps.Avg, conc.RaidMetrics.Dps.Avg; math.Abs(a-b) > 1e-6*a {
		t.Errorf("serial %.4f, concurrent %.4f", a, b)
	}
}

// The threat check (docs/raid_sim.md, Threat): a tank that makes no threat to speak of is passed
// by everyone at once, a tank far ahead by nobody, and the counts add up, pets included. Each
// split of a concurrent run adds its own passes.
func TestRaidForeverThreatCheck(t *testing.T) {
	players := []*proto.Player{raidPlayer(t, "mage__fire"), raidPlayer(t, "warrior__fury"), raidPlayer(t, "hunter__beast-mastery")}
	check := func(tps float64, concurrent bool) []*proto.UnitMetrics {
		rsr := raidOf(t, "mage__fire", players, 200)
		rsr.Raid.ThreatCheck = &proto.ThreatCheck{TankTps: tps, HeadStart: 2, Ranged: []int32{0, 2}}
		var res *proto.RaidSimResult
		if concurrent {
			res = core.RunRaidSimConcurrent(rsr)
		} else {
			res = runRaid(t, rsr)
		}
		if res.Error != nil {
			t.Fatal(res.Error.Message)
		}
		ps := res.RaidMetrics.Parties[0].Players
		return []*proto.UnitMetrics{ps[0], ps[1], ps[2], ps[2].Pets[0]}
	}
	for _, concurrent := range []bool{false, true} {
		for i, m := range check(1, concurrent) {
			if m.Aggro == nil || math.Abs(m.Aggro.Chance-1) > 1e-9 {
				t.Fatalf("concurrent %v: member %d against a tank with 1 TPS passes in %v of the fights", concurrent, i, m.Aggro.GetChance())
			}
			passes := int32(0)
			for _, n := range m.Aggro.FirstPass {
				passes += n
			}
			if passes != 200 {
				t.Errorf("concurrent %v: member %d has %d first passes, want 200", concurrent, i, passes)
			}
			if m.Aggro.Peak.Avg <= 1 {
				t.Errorf("concurrent %v: member %d peaks at %.2f of the pull", concurrent, i, m.Aggro.Peak.Avg)
			}
		}
		for i, m := range check(1e6, concurrent) {
			if m.Aggro.Chance != 0 || m.Aggro.Peak.Avg >= 0.01 {
				t.Errorf("concurrent %v: member %d against a tank with 1M TPS: %v", concurrent, i, m.Aggro)
			}
		}
	}
	ms := check(700, false)
	if ms[0].Aggro.PullRatio != core.RangedPullRatio || ms[1].Aggro.PullRatio != core.MeleePullRatio || ms[3].Aggro.PullRatio != core.MeleePullRatio {
		t.Errorf("pull ratios: mage %.1f, warrior %.1f, pet %.1f", ms[0].Aggro.PullRatio, ms[1].Aggro.PullRatio, ms[3].Aggro.PullRatio)
	}
	for i, m := range ms {
		t.Logf("member %d at 700 TPS: passes %.0f%%, peak %.2f, first passes by second %v", i, m.Aggro.Chance*100, m.Aggro.Peak.Avg, m.Aggro.FirstPass)
	}
	if res := runRaid(t, raidOf(t, "mage__fire", players[:1], 10)); res.RaidMetrics.Parties[0].Players[0].Aggro != nil {
		t.Error("a raid without a threat check has aggro metrics")
	}
}
