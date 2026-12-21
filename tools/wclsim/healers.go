package main

// The healer mode (`wclsim heal`): sims Warcraft Logs healers on their own gear and talents in the
// healing bench (tools/healscore), against the encounter file of their boss, and dumps what the sim's
// healer did in the same terms tools/warcraftlogs/wclheal.py reads from the log: healing by spell
// (raw, effective, overheal, crits, casts, ticks, on the tanks or the rest), mana spent and gained by
// source, the time out of mana, and aura uptimes.
//
//	python3 tools/warcraftlogs/wclheal.py fetch --encounter 3345 -o heal_logs.json
//	go run -tags with_db ./tools/wclsim heal -in heal_logs.json -out heal_sims.json -roles both,raid,tank
//	go run -tags with_db ./tools/wclsim heal -presets -out heal_presets.json   # the presets as they ship
//
// Each record is simmed as the healbench preset of its class and spec for the role (Holy priest,
// Restoration druid, shaman and Holy paladin, the role's _raid request outside the tank role), with the
// log's talents and gear (wclsim's mapping, as for the DPS players) and the preset's rotation, consumes and
// race. Roles: tank (the bench's tank healers on both tanks), raid (the raid's damage on the non-tanks, no
// tanks), both (the raid's healers on the tanks and the raid, as the logs' healers heal).

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"
	"sync"

	"github.com/wowsims/classic/sim"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/tools/healscore"
	googleProto "google.golang.org/protobuf/proto"
)

// The bench's boss files by Warcraft Logs encounter.
var healEncounters = map[int]string{
	3345: "tools/encounters/gharalis.json",
	3346: "tools/encounters/kathris.json",
	3340: "tools/encounters/dusksong.json",
	3341: "tools/encounters/anara.json",
}

type healRecord struct {
	record
	Encounter int     `json:"encounter"`
	ID        int     `json:"id"`
	Secs      float64 `json:"secs"`
}

type healAction struct {
	SpellID     int32   `json:"spell_id,omitempty"`
	ItemID      int32   `json:"item_id,omitempty"`
	OtherID     string  `json:"other_id,omitempty"`
	Tag         int32   `json:"tag,omitempty"`
	Casts       float64 `json:"casts"`
	Hits        float64 `json:"hits"`
	Crits       float64 `json:"crits"`
	Ticks       float64 `json:"ticks"`
	CritTicks   float64 `json:"crit_ticks"`
	Raw         float64 `json:"raw"`
	Over        float64 `json:"over"`
	CritHealing float64 `json:"crit_healing"`
	EffTank     float64 `json:"eff_tank"`
	EffSelf     float64 `json:"eff_self"`
	EffRaid     float64 `json:"eff_raid"`
	CastSecs    float64 `json:"cast_secs"`
}

type healGain struct {
	SpellID int32   `json:"spell_id,omitempty"`
	ItemID  int32   `json:"item_id,omitempty"`
	OtherID string  `json:"other_id,omitempty"`
	Events  float64 `json:"events"`
	Gain    float64 `json:"gain"`
	Actual  float64 `json:"actual"`
}

type healSim struct {
	Role       string             `json:"role"`
	Preset     string             `json:"preset"`
	Talents    string             `json:"talents"`
	Duration   float64            `json:"duration"`
	Healers    int                `json:"healers"`
	Hps        float64            `json:"hps"`
	Ehps       float64            `json:"ehps"`
	ManaSpent  float64            `json:"mana_spent"`
	ManaEnd    float64            `json:"mana_end"`
	SecondsOom float64            `json:"seconds_oom"`
	Tto        float64            `json:"tto"`
	Actions    []healAction       `json:"actions"`
	Gains      []healGain         `json:"mana_gains"`
	Auras      map[string]float64 `json:"aura_uptime"`
	Stats      map[string]float64 `json:"stats"`
	Team       map[string]float64 `json:"team"`
	Error      string             `json:"error,omitempty"`
	Notes      []string           `json:"notes,omitempty"`
}

type healResult struct {
	Report    string     `json:"report,omitempty"`
	Fight     int        `json:"fight,omitempty"`
	ID        int        `json:"id,omitempty"`
	Name      string     `json:"name,omitempty"`
	Class     string     `json:"class"`
	Spec      string     `json:"spec"`
	Encounter int        `json:"encounter"`
	Sims      []*healSim `json:"sims"`
	Fallbacks []string   `json:"fallbacks,omitempty"`
	Missing   []string   `json:"missing_items,omitempty"`
	Enchants  []string   `json:"enchant_notes,omitempty"`
}

// healPreset is the healbench request of a class and spec for a role.
func healPreset(class, spec, role string) string {
	base := map[string]string{"priest": "priest_holy", "druid": "druid_restoration", "paladin": "paladin_holy",
		"shaman": "shaman_restoration"}[norm(class)]
	if norm(class) == "priest" && norm(spec) == "discipline" {
		if role == "tank" {
			return "tools/healbench/req/priest_discipline.json"
		}
		base = "priest_holy"
	}
	if base == "" {
		return ""
	}
	if role != "tank" {
		base += "_raid"
	}
	return "tools/healbench/req/" + base + ".json"
}

func healMain(args []string) {
	fs := flag.NewFlagSet("heal", flag.ExitOnError)
	in := fs.String("in", "", "healers from tools/warcraftlogs/wclheal.py fetch")
	out := fs.String("out", "heal_sims.json", "results file")
	iters := fs.Int("iters", 300, "fights a sim")
	roles := fs.String("roles", "both", "roles to sim each healer in, comma separated: tank, raid, both")
	presets := fs.Bool("presets", false, "sim the presets as they ship on each boss, in place of -in's healers")
	only := fs.String("only", "", "sim only the records whose name contains this")
	workers := fs.Int("workers", max(runtime.NumCPU()/2, 1), "sims at once (each sim runs concurrently too)")
	fs.Parse(args)
	sim.RegisterAll()

	ctx := &context{}
	var err error
	if ctx.client, err = loadClient(); err != nil {
		fmt.Fprintln(os.Stderr, "client tables:", err)
	}
	var recs []*healRecord
	if *presets {
		for enc := range healEncounters {
			for _, cs := range [][2]string{{"Priest", "Holy"}, {"Priest", "Discipline"}, {"Druid", "Restoration"},
				{"Paladin", "Holy"}, {"Shaman", "Restoration"}} {
				recs = append(recs, &healRecord{record: record{Class: cs[0], Spec: cs[1]}, Encounter: enc})
			}
		}
	} else {
		data, err := os.ReadFile(*in)
		if err != nil {
			log.Fatal(err)
		}
		if err := json.Unmarshal(data, &recs); err != nil {
			log.Fatalf("%s: %v", *in, err)
		}
		for _, r := range recs {
			r.KillSecs = r.Secs
		}
	}
	if *only != "" {
		var keep []*healRecord
		for _, r := range recs {
			if strings.Contains(r.Name, *only) {
				keep = append(keep, r)
			}
		}
		recs = keep
	}
	roleList := strings.Split(*roles, ",")
	results := make([]*healResult, len(recs))
	jobs := make(chan int)
	var wg sync.WaitGroup
	var mu sync.Mutex
	done := 0
	for range max(*workers, 1) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				results[i] = ctx.healRun(recs[i], roleList, *iters, *presets)
				mu.Lock()
				done++
				r := results[i]
				line := fmt.Sprintf("[%d/%d] %d %s %s %s:", done, len(recs), r.Encounter, r.Name, r.Class, r.Spec)
				for _, s := range r.Sims {
					line += fmt.Sprintf(" %s %.0f EHPS %.0f HPS%s", s.Role, s.Ehps, s.Hps, map[bool]string{true: " (" + s.Error + ")"}[s.Error != ""])
				}
				fmt.Fprintln(os.Stderr, line)
				mu.Unlock()
			}
		}()
	}
	for i := range recs {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	data, err := json.MarshalIndent(results, "", " ")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Fprintf(os.Stderr, "wrote %d results to %s\n", len(results), *out)
}

func (ctx *context) healRun(r *healRecord, roles []string, iters int, asPreset bool) *healResult {
	res := &healResult{Report: r.Report, Fight: r.Fight, ID: r.ID, Name: r.Name, Class: r.Class, Spec: r.Spec, Encounter: r.Encounter}
	path, ok := healEncounters[r.Encounter]
	if !ok {
		res.Fallbacks = append(res.Fallbacks, fmt.Sprintf("no boss file for encounter %d", r.Encounter))
		return res
	}
	fight, err := healscore.LoadFight(path)
	if err != nil {
		res.Fallbacks = append(res.Fallbacks, err.Error())
		return res
	}
	tank := healscore.FirstPlayer(mustRead(healscore.DefaultTank))
	filler := healscore.FirstPlayer(mustRead(healscore.DefaultFiller))
	for _, role := range roles {
		hs := &healSim{Role: role}
		res.Sims = append(res.Sims, hs)
		if asPreset && norm(r.Spec) == "discipline" && role != "tank" {
			hs.Error = "no Discipline preset outside the tank role"
			continue
		}
		reqPath := healPreset(r.Class, r.Spec, role)
		if reqPath == "" {
			hs.Error = "no preset for the class"
			continue
		}
		hs.Preset = reqPath
		rsr := mustRead(reqPath)
		player := googleProto.Clone(healscore.FirstPlayer(rsr)).(*proto.Player)
		if !asPreset {
			fake := &result{}
			talents, _, note, unmapped := parseTalents(&r.record, ctx.client)
			if talents != "" {
				player.TalentsString = talents
				if n := talentPoints(talents); n > 51 {
					player.BonusTalentPoints = int32(n - 51)
				}
			} else {
				hs.Notes = append(hs.Notes, "talents: preset's ("+note+")")
			}
			if len(unmapped) > 0 {
				hs.Notes = append(hs.Notes, "unmapped talents: "+strings.Join(unmapped, ", "))
			}
			if len(r.Gear) > 0 {
				ctx.equip(player, &r.record, fake)
			} else {
				hs.Notes = append(hs.Notes, "gear: preset's (the log has none)")
			}
			if role == roles[0] {
				res.Fallbacks, res.Missing, res.Enchants = fake.Fallbacks, fake.MissingItems, fake.Enchants
			}
		}
		hs.Talents = player.TalentsString
		standRole := role
		if standRole == "both" {
			standRole = "raid"
		}
		var stand []*proto.Player
		for _, p := range healscore.DefaultStandIns(standRole) {
			stand = append(stand, healscore.FirstPlayer(mustRead(p)))
		}
		o := healscore.DefaultOptions(role)
		// The logs' own team (4, Dusksong 5), as the logs' healers healed, not the score's split team.
		o.Team = healscore.TeamLogs
		o.Iterations = iters
		o.Duration = fight.Duration(role)
		b := &healscore.Bench{O: o, Fight: fight, Tank: tank, Healer: player, Filler: filler, StandIns: stand,
			Buffs: rsr.Raid.Buffs, Debuffs: rsr.Raid.Debuffs}
		req, err := b.Request(1, false)
		if err != nil {
			hs.Error = err.Error()
			continue
		}
		hs.Stats = healerStats(b, req)
		simRes := core.RunRaidSimConcurrent(req)
		if simRes.Error != nil {
			hs.Error = simRes.Error.Message
			continue
		}
		hs.read(b, simRes, float64(iters))
	}
	return res
}

func mustRead(path string) *proto.RaidSimRequest {
	rsr, err := healscore.ReadRequest(path)
	if err != nil {
		log.Fatal(err)
	}
	return rsr
}

// read takes the scored healer's metrics (the bench's RoleHealer slot) and the team's.
func (hs *healSim) read(b *healscore.Bench, res *proto.RaidSimResult, n float64) {
	hs.Duration = res.AvgIterationDuration
	hs.Healers = b.Healers()
	role := map[int32]healscore.Role{}
	for pi, party := range res.RaidMetrics.Parties {
		for si, m := range party.Players {
			role[m.UnitIndex] = b.Slots[pi][si]
		}
	}
	team := map[string]float64{}
	for pi, party := range res.RaidMetrics.Parties {
		for si, m := range party.Players {
			who := b.Slots[pi][si]
			if who == healscore.RoleHealer || who == healscore.RoleStandIn {
				team["ehps"] += m.Ehps.Avg
				team["hps"] += m.Hps.Avg
				for _, a := range m.Actions {
					for _, t := range a.Targets {
						eff := (t.Healing - t.Overhealing) / n / hs.Duration
						if role[t.UnitIndex] == healscore.RoleTank {
							team["ehps_on_tanks"] += eff
						} else if t.Healing > 0 {
							team["ehps_on_rest"] += eff
						}
					}
				}
			}
			if who == healscore.RoleTank {
				team["tank_dtps"] += m.Dtps.Avg
			} else {
				team["rest_dtps"] += m.Dtps.Avg
			}
			if who != healscore.RoleHealer {
				continue
			}
			hs.Hps, hs.Ehps = m.Hps.Avg, m.Ehps.Avg
			hs.ManaSpent, hs.ManaEnd, hs.SecondsOom, hs.Tto = m.ManaSpentAvg, m.ManaEnd.Avg, m.SecondsOomAvg, m.Tto.Avg
			for _, a := range m.Actions {
				ha := healAction{SpellID: a.Id.GetSpellId(), ItemID: a.Id.GetItemId(), Tag: a.Id.GetTag()}
				if o := a.Id.GetOtherId(); o != 0 {
					ha.OtherID = o.String()
				}
				for _, t := range a.Targets {
					ha.Casts += float64(t.Casts) / n
					ha.Hits += float64(t.Hits) / n
					ha.Crits += float64(t.Crits) / n
					ha.Ticks += float64(t.Ticks) / n
					ha.CritTicks += float64(t.CritTicks) / n
					ha.Raw += t.Healing / n
					ha.Over += t.Overhealing / n
					ha.CritHealing += t.CritHealing / n
					ha.CastSecs += t.CastTimeMs / 1000 / n
					eff := (t.Healing - t.Overhealing) / n
					switch {
					case role[t.UnitIndex] == healscore.RoleTank:
						ha.EffTank += eff
					case t.UnitIndex == m.UnitIndex:
						ha.EffSelf += eff
					default:
						ha.EffRaid += eff
					}
				}
				if ha.Casts > 0 || ha.Raw > 0 {
					hs.Actions = append(hs.Actions, ha)
				}
			}
			for _, rm := range m.Resources {
				if rm.Type != proto.ResourceType_ResourceTypeMana {
					continue
				}
				g := healGain{SpellID: rm.Id.GetSpellId(), ItemID: rm.Id.GetItemId(), Events: float64(rm.Events) / n,
					Gain: rm.Gain / n, Actual: rm.ActualGain / n}
				if o := rm.Id.GetOtherId(); o != 0 {
					g.OtherID = o.String()
				}
				hs.Gains = append(hs.Gains, g)
			}
			hs.Auras = map[string]float64{}
			for _, au := range m.Auras {
				key := fmt.Sprintf("%d", au.Id.GetSpellId())
				if au.Id.GetItemId() != 0 {
					key = fmt.Sprintf("item%d", au.Id.GetItemId())
				} else if o := au.Id.GetOtherId(); o != 0 {
					key = o.String()
				}
				hs.Auras[key] = au.UptimeSecondsAvg / hs.Duration
			}
		}
	}
	if hf := res.RaidMetrics.HealingFight; hf != nil && hf.Fights > 0 {
		team["tank_deaths"] = float64(hf.TankDeaths) / float64(hf.Fights)
		team["other_deaths"] = float64(hf.OtherDeaths) / float64(hf.Fights)
	}
	hs.Team = team
}

// healerStats is the scored healer's stats before the fight (core.ComputeStats): the whole sheet
// with the raid's buffs and consumes, and the gear's alone, to set beside the log's combatant info.
func healerStats(b *healscore.Bench, req *proto.RaidSimRequest) map[string]float64 {
	cs := core.ComputeStats(&proto.ComputeStatsRequest{Raid: req.Raid, Encounter: req.Encounter})
	if cs.ErrorResult != "" || cs.RaidStats == nil {
		return nil
	}
	out := map[string]float64{}
	for pi, party := range cs.RaidStats.Parties {
		for si, ps := range party.Players {
			if pi >= len(b.Slots) || si >= len(b.Slots[pi]) || b.Slots[pi][si] != healscore.RoleHealer {
				continue
			}
			for label, st := range map[string]*proto.UnitStats{"final": ps.FinalStats, "gear": ps.GearStats} {
				if st == nil {
					continue
				}
				for name, i := range map[string]proto.Stat{"int": proto.Stat_StatIntellect, "spirit": proto.Stat_StatSpirit,
					"mp5": proto.Stat_StatMP5, "healing": proto.Stat_StatHealingPower, "spell_power": proto.Stat_StatSpellPower,
					"spell_crit": proto.Stat_StatSpellCrit, "mana": proto.Stat_StatMana, "stamina": proto.Stat_StatStamina} {
					if int(i) < len(st.Stats) {
						out[label+"_"+name] = st.Stats[i]
					}
				}
			}
		}
	}
	return out
}
