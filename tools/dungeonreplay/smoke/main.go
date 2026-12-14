// smoke plays one logged dungeon visit with a level-N Priest healing it, or checks the replay
// against the logs (-validate). Phase 1 of docs/dungeon_healing_design.md: the dungeon bench
// (phase 2) does the real runs.
//
// The Priest comes from a levelingplan level request (levelingplan -in CONFIG -level-requests DIR
// writes DIR/level_NN.json), with a plain party-healing rotation in place of its leveling one.
//
//	go run --tags=with_db ./tools/dungeonreplay/smoke -priest DIR/level_53.json -visit 111326_101810_02
//	go run --tags=with_db ./tools/dungeonreplay/smoke -priest DIR/level_53.json -validate
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"os"

	"github.com/wowsims/classic/sim"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/tools/dungeonreplay"
	"google.golang.org/protobuf/encoding/protojson"
)

func main() {
	dir := flag.String("dir", dungeonreplay.DefaultDir(), "the pull files (tools/dungeon_logs/extract.py)")
	curvePath := flag.String("curve", "tools/dungeon_logs/health_curve.json", "the party's health by level")
	priestPath := flag.String("priest", "", "a levelingplan level request (level_NN.json): the Priest is its first player")
	visitID := flag.String("visit", "", "the visit to play (an id in index.json)")
	level := flag.Int("level", 0, "our level (the Priest's when 0)")
	iterations := flag.Int("iterations", 20, "iterations")
	maxGap := flag.Float64("max-gap", 0, "the longest gap between pulls, seconds (0 takes 10, under 0 the logged gaps)")
	validate := flag.Bool("validate", false, "check the replay against every visit's log with nobody healing")
	debug := flag.Bool("debug", false, "print the first iteration's log")
	verbose = flag.Bool("v", false, "with -validate, print each slot that fails")
	flag.Parse()
	sim.RegisterAll()

	priest, err := loadPriest(*priestPath)
	if err != nil {
		log.Fatal(err)
	}
	if *validate {
		if err := validateAll(*dir, priest); err != nil {
			log.Fatal(err)
		}
		return
	}

	curve, err := dungeonreplay.LoadHealthCurve(*curvePath)
	if err != nil {
		log.Fatal(err)
	}
	v, err := dungeonreplay.LoadVisit(*dir, *visitID)
	if err != nil {
		log.Fatal(err)
	}
	if v.Healer == nil || v.Tank == nil {
		log.Fatalf("%s has no healer or tank", v.ID)
	}
	ourLevel := int32(*level)
	if ourLevel == 0 {
		ourLevel = priest.Level
	}
	priest.Rotation = PartyHealAPL()
	o := dungeonreplay.Options{Level: ourLevel, Curve: curve, MaxGapSeconds: *maxGap}
	st, err := dungeonreplay.HealerStats(dungeonreplay.Request(priest, dungeonreplay.Replay(v, o), 1, 1))
	if err != nil {
		log.Fatal(err)
	}
	healerHealth := st[proto.Stat_StatHealth]
	o.HealerHealth = healerHealth
	req := dungeonreplay.Request(priest, dungeonreplay.Replay(v, o), int32(*iterations), 1)
	req.SimOptions.Debug = *debug
	if *debug {
		req.SimOptions.Iterations = 1
	}
	res := core.RunRaidSimConcurrent(req)
	if res.Error != nil {
		log.Fatal(res.Error.Message)
	}
	if *debug {
		fmt.Println(res.Logs)
	}
	m := res.EncounterMetrics.DungeonReplay
	p := res.RaidMetrics.Parties[0].Players[0]
	fmt.Printf("%s, %s, logged at %d with a %s healer and a %s tank; our Priest at %d (%.0f health), %d iterations\n",
		v.ID, v.Dungeon, v.Level, v.Members[*v.Healer].Class, v.Members[*v.Tank].Class, ourLevel, healerHealth, *iterations)
	fmt.Printf("  Priest: %.0f mana, %.0f Intellect, %.0f Spirit, %.0f healing power, %.0f MP5\n", st[proto.Stat_StatMana],
		st[proto.Stat_StatIntellect], st[proto.Stat_StatSpirit], st[proto.Stat_StatHealingPower]+st[proto.Stat_StatSpellPower], st[proto.Stat_StatMP5])
	fmt.Printf("  slots' health: ")
	for _, s := range req.Encounter.DungeonReplay.Slots {
		fmt.Printf("%.0f%s ", s.MaxHealth, map[bool]string{true: " (tank)"}[s.Tank])
	}
	fmt.Println()
	fmt.Printf("  run %.1f min (%.1f in %0.f pulls), lost %.0f s (%.0f s an hour): waited %.0f s on mana, %.2f deaths, %.2f wipes\n",
		m.Seconds/60, m.SecondsInPulls/60, m.Pulls, m.SecondsLost, m.SecondsLostPerHour, m.SecondsWaited, m.Deaths, m.Wipes)
	fmt.Printf("  mana: spent %.0f, %.0f%% at pulls' end on average, %.1f pulls ended under 10%%; drank %.0f s in %.1f drinks\n",
		m.ManaSpent, 100*m.ManaAtPullEnd, m.LowManaPulls, m.SecondsDrinking, m.Drinks)
	fmt.Printf("  effective healing %.0f (EHPS %.1f, HPS with overheal %.1f), damage taken %.0f; slots' damage: %v\n",
		p.Ehps.GetAvg()*m.Seconds, p.Ehps.GetAvg(), p.Hps.GetAvg(), m.DamageTaken, rounded(m.SlotDamageTaken))
}

var verbose *bool

func rounded(xs []float64) []int {
	out := make([]int, len(xs))
	for i, x := range xs {
		out[i] = int(math.Round(x))
	}
	return out
}

func loadPriest(path string) (*proto.Player, error) {
	if path == "" {
		return nil, fmt.Errorf("-priest is needed: a levelingplan level request (levelingplan -in CONFIG -level-requests DIR)")
	}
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

// validateAll is validation 1 of the design: per visit, (1) the damage each slot takes with
// health enough to never die equals the logged damage (what landed plus what shields took), and
// (2) at the logged health with nobody healing, each slot that died in the log dies in the sim
// too, no later than it did in the log. Gaps are the logged ones, so the sim's clock is the log's.
func validateAll(dir string, priest *proto.Player) error {
	index, err := dungeonreplay.LoadIndex(dir)
	if err != nil {
		return err
	}
	priest.Rotation = &proto.APLRotation{Type: proto.APLRotation_TypeAPL}
	var hitsOK, hitsAll, deathsOK, deathsAll, late int
	worst := 0.0
	for _, e := range index {
		v, err := dungeonreplay.LoadVisit(dir, e.ID)
		if err != nil {
			return err
		}
		// (1) Damage.
		o := dungeonreplay.Options{AllDummies: true, DummyHealth: 1e9, MaxGapSeconds: -1, WipeRetries: -1}
		replay := dungeonreplay.Replay(v, o)
		res := core.RunRaidSimConcurrent(dungeonreplay.Request(priest, replay, 1, 1))
		if res.Error != nil {
			return fmt.Errorf("%s: %s", v.ID, res.Error.Message)
		}
		slots := dungeonreplay.Slots(v, o)
		logged := make([]float64, len(slots))
		slotOf := map[int]int{}
		for si, s := range slots {
			for _, mi := range s.Members {
				slotOf[mi] = si
			}
		}
		for _, p := range v.Pulls {
			for _, h := range p.Hits {
				logged[slotOf[int(h[dungeonreplay.HitMember])]] += h[dungeonreplay.HitAmount] + h[dungeonreplay.HitAbsorbed]
			}
		}
		got := res.EncounterMetrics.DungeonReplay.SlotDamageTaken
		for i := range logged {
			hitsAll++
			off := math.Abs(got[i]-logged[i]) / math.Max(logged[i], 1)
			worst = math.Max(worst, off)
			if off < 1e-6 {
				hitsOK++
			}
		}

		// (2) Deaths at the logged health, nobody healing.
		// No tank, so no wipes: every hit lands as logged, as long as its target lives.
		o = dungeonreplay.Options{AllDummies: true, MaxGapSeconds: -1, WipeRetries: -1}
		replay = dungeonreplay.Replay(v, o)
		for _, s := range replay.Slots {
			s.Tank = false
		}
		res = core.RunRaidSimConcurrent(dungeonreplay.Request(priest, replay, 1, 1))
		if res.Error != nil {
			return fmt.Errorf("%s: %s", v.ID, res.Error.Message)
		}
		first := res.EncounterMetrics.DungeonReplay.SlotFirstDeath
		loggedFirst := map[int]float64{}
		for _, d := range v.Deaths {
			si := slotOf[int(d[1])]
			if t, ok := loggedFirst[si]; !ok || d[0] < t {
				loggedFirst[si] = d[0]
			}
		}
		for si, t := range loggedFirst {
			deathsAll++
			if first[si] >= 0 && first[si] <= t+1 {
				deathsOK++
			} else if first[si] >= 0 {
				late++
			}
			if *verbose && !(first[si] >= 0 && first[si] <= t+1) {
				fmt.Printf("  %s %s slot %d (%s): died at %.1f in the log, %.1f in the sim\n", v.ID, v.Dungeon, si,
					v.Members[slots[si].Members[0]].Class, t, first[si])
			}
		}
	}
	fmt.Printf("damage: %d of %d slots take the logged damage exactly (worst off by %.2g)\n", hitsOK, hitsAll, worst)
	fmt.Printf("deaths: %d of %d slots that died in the log die in the sim no later, with nobody healing (%d later, %d never)\n",
		deathsOK, deathsAll, late, deathsAll-deathsOK-late)
	return nil
}

// Spell ranks, top first: a rotation lists every rank, and the ones we don't know drop out, so
// each line casts the best rank we know.
var (
	flashHeal   = []int32{10917, 10916, 10915, 9474, 9473, 9472, 2061}
	greaterHeal = []int32{25314, 10965, 10964, 10963, 2060}
	heal        = []int32{6064, 6063, 2055, 2054}
	lesserHeal  = []int32{2053, 2052, 2050}
	renew       = []int32{25315, 10929, 10928, 10927, 6078, 6077, 6076, 6075, 6074, 139}
	shield      = []int32{10901, 10900, 10899, 10898, 6066, 6065, 3747, 600, 592, 17}
	mending     = []int32{1240827}
)

// PartyHealAPL is a plain party healer for the smoke run, until phase 2's holy_dungeon: Flash
// Heal on anyone under 40%, Power Word: Shield on the tank under 60%, Prayer of Mending on a hurt
// tank, Renew on the tank under 95% and on the most hurt under 80%, the biggest heal on the tank
// under 50%, then the biggest heal whose healing the most hurt member's missing health covers (80%
// of it), Greater Heal, Heal and Lesser Heal ranks alike.
func PartyHealAPL() *proto.APLRotation {
	var list []*proto.APLListItem
	add := func(ids []int32, target *proto.UnitReference, cond func(id int32) string) {
		for _, id := range ids {
			item := fmt.Sprintf(`{"action":{"castSpell":{"spellId":{"spellId":%d},"target":%s},"condition":%s}}`,
				id, unitJSON(target), cond(id))
			parsed := &proto.APLListItem{}
			if err := protojson.Unmarshal([]byte(item), parsed); err != nil {
				panic(err)
			}
			list = append(list, parsed)
		}
	}
	tank := &proto.UnitReference{Type: proto.UnitReference_Tank}
	lowest := &proto.UnitReference{Type: proto.UnitReference_LowestHealth}
	hurt := &proto.UnitReference{Type: proto.UnitReference_MostHurt}
	under := func(unit *proto.UnitReference, share float64) string {
		return fmt.Sprintf(`{"cmp":{"op":"OpLt","lhs":{"currentHealthPercent":{"sourceUnit":%s}},"rhs":{"const":{"val":"%g"}}}}`, unitJSON(unit), share)
	}
	noRenew := func(unit *proto.UnitReference, share float64) func(int32) string {
		return func(id int32) string {
			return fmt.Sprintf(`{"and":{"vals":[%s,{"not":{"val":{"dotIsActive":{"spellId":{"spellId":%d},"targetUnit":%s}}}}]}}`, under(unit, share), id, unitJSON(unit))
		}
	}
	add(flashHeal, lowest, func(int32) string { return under(lowest, 0.4) })
	add(shield, tank, func(int32) string { return under(tank, 0.6) })
	add(mending, tank, func(int32) string { return under(tank, 0.95) })
	add(greaterHeal, tank, func(int32) string { return under(tank, 0.5) })
	add(renew, tank, noRenew(tank, 0.95))
	add(renew, hurt, noRenew(hurt, 0.8))
	covers := func(id int32) string {
		return fmt.Sprintf(`{"cmp":{"op":"OpGe","lhs":{"healthMissing":{"sourceUnit":%s}},"rhs":{"math":{"op":"OpMul","lhs":{"spellExpectedHealing":{"spellId":{"spellId":%d},"targetUnit":%s}},"rhs":{"const":{"val":"0.8"}}}}}}`,
			unitJSON(hurt), id, unitJSON(hurt))
	}
	for _, ids := range [][]int32{greaterHeal, heal, lesserHeal} {
		add(ids, hurt, covers)
	}
	return &proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: list}
}

func unitJSON(u *proto.UnitReference) string {
	data, _ := json.Marshal(map[string]string{"type": u.Type.String()})
	return string(data)
}
