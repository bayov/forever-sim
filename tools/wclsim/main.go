// wclsim sims real Warcraft Logs players on their own gear, to compare a boss's logs with
// the sim (first for Ancient of Decay in Hyjal Summit, WoW Forever).
//
// Each record of -in (players.json, written by the log scraper) is a player on one kill: class,
// spec, race, gear, talents, buff uptimes and the boss's debuffs. For each we take the DPS
// Report's request for that class and spec (tools/dps_report/req) as the base, keep its rotation,
// consumes and raid buffs, put on the log's gear, enchants and weapon oils or stones, take the
// log's talents when they're whole and its race when it's known, and sim the kill's length:
//
//   - "preset": the report's raid buffs and debuffs.
//
//   - "logBuffs": the buffs the player had and the debuffs the boss had for at least half the
//     kill (-uptime), so we can see how much of a gap the buffs are.
//
//     go run -tags with_db ./tools/wclsim -in players.json -out results.json
//
// Then tools/wclsim/summary.py groups the results by spec. It runs from the repo root, since it
// reads the requests, the talent trees and the item database from there. tools/wclsim/README.md
// says what falls back to the preset and why.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/wowsims/classic/sim"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"google.golang.org/protobuf/encoding/protojson"
	googleProto "google.golang.org/protobuf/proto"
)

const reqDir = "tools/dps_report/req"

func main() {
	in := flag.String("in", "", "players.json from the log scraper")
	out := flag.String("out", "wclsim_results.json", "results file")
	kills := flag.String("kills", "", "kills.json with boss_debuffs and raid_comp per report:fight (default: kills.json next to -in, when it's there)")
	iters := flag.Int("iters", 1500, "iterations per sim (1500 gives about 1% error)")
	workers := flag.Int("workers", runtime.NumCPU(), "sims at once")
	uptime := flag.Float64("uptime", 50, "a buff or debuff counts as up from this uptime percent")
	only := flag.String("only", "", "sim only the records whose name contains this")
	variation := flag.Float64("variation", 0, "fight length variation in seconds")
	flag.BoolVar(&strictUptime, "strict-uptime", false, "in the log-buffs sim, turn in-combat raid buffs off when buff_uptime lacks them even if it has none of the raid's buffs")
	skip := flag.String("skip-specs", "Protection,Restoration,Holy,Discipline,Guardian,Warden,Justicar", "specs left out (tanks and healers)")
	flag.Parse()
	if *in == "" {
		log.Fatal("-in is required")
	}
	sim.RegisterAll()

	var records []*record
	data, err := os.ReadFile(*in)
	if err != nil {
		log.Fatal(err)
	}
	if err := json.Unmarshal(data, &records); err != nil {
		log.Fatalf("%s: %v", *in, err)
	}
	if *kills == "" {
		if p := filepath.Join(filepath.Dir(*in), "kills.json"); fileExists(p) {
			*kills = p
		}
	}
	if *kills != "" {
		if err := attachKills(records, *kills); err != nil {
			log.Fatal(err)
		}
	}
	skipped := 0
	records = slices.DeleteFunc(records, func(r *record) bool {
		s := slices.Contains(strings.Split(norm(*skip), ","), norm(r.Spec))
		if s {
			skipped++
		}
		return s
	})
	fmt.Fprintf(os.Stderr, "%d records, %d tanks and healers left out\n", len(records), skipped)
	if *only != "" {
		records = slices.DeleteFunc(records, func(r *record) bool { return !strings.Contains(r.Name, *only) })
	}

	presets, err := loadPresets()
	if err != nil {
		log.Fatal(err)
	}
	ctx := &context{presets: presets, iters: int32(*iters), uptime: *uptime, variation: *variation}
	if ctx.client, err = loadClient(); err != nil {
		// Without the client tables, enchants keyed by spell and the imbue scrolls aren't found.
		fmt.Fprintln(os.Stderr, "client tables:", err)
	}

	results := make([]*result, len(records))
	jobs := make(chan int)
	var wg sync.WaitGroup
	var mu sync.Mutex
	done := 0
	for range max(*workers, 1) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				results[i] = ctx.run(records[i])
				mu.Lock()
				done++
				r := results[i]
				fmt.Fprintf(os.Stderr, "[%d/%d] %s %s %s: log %.0f, sim %.0f (%s), ratio %.3f\n", done, len(records),
					r.Name, r.Class, r.Spec, r.LogDps, r.Preset.Dps, r.PresetName, r.Ratio)
				mu.Unlock()
			}
		}()
	}
	for i := range records {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	outData, err := json.MarshalIndent(results, "", " ")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*out, outData, 0644); err != nil {
		log.Fatal(err)
	}
	fmt.Fprintf(os.Stderr, "wrote %d results to %s\n", len(results), *out)
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

// record is one player on one kill, as players.json has it.
type record struct {
	Report        string          `json:"report"`
	Fight         int             `json:"fight"`
	Name          string          `json:"name"`
	Class         string          `json:"class"`
	Spec          string          `json:"spec"`
	Race          *string         `json:"race"`
	KillSecs      float64         `json:"kill_secs"`
	BossDamage    float64         `json:"boss_damage"`
	TotalDamage   float64         `json:"total_damage"`
	ActiveSecs    float64         `json:"active_secs"`
	PetBossDamage *float64        `json:"pet_boss_damage"`
	ParsePct      *float64        `json:"parse_pct"`
	Ilvl          *float64        `json:"ilvl"`
	Gear          []logItem       `json:"gear"`
	TalentsRaw    json.RawMessage `json:"talents_raw"`
	AurasAtPull   []aura          `json:"auras_at_pull"`
	BuffUptime    []aura          `json:"buff_uptime"`
	BossDebuffs   []aura          `json:"boss_debuffs"`
	RaidComp      map[string]int  `json:"raid_comp"`
	// The player's DamageDone table by ability, for the swing counts and Windfury Totem.
	Abilities []logAbility `json:"abilities"`
	ActorID   int          `json:"actor_id"` // the player's actor in the report, to tell its rows from its pets'
}

type logItem struct {
	Slot        int   `json:"slot"`
	ID          int32 `json:"id"`
	Enchant     int32 `json:"enchant"`
	TempEnchant int32 `json:"temp_enchant"`
	Gems        []any `json:"gems"`
	// Not in players.json's schema yet: a Forever log's random suffix as bonus lists.
	BonusIDs  []int32 `json:"bonus_ids"`
	BonusIDs2 []int32 `json:"bonusIDs"`
}

type aura struct {
	ID   int32   `json:"id"`
	Name string  `json:"name"`
	Pct  float64 `json:"pct"`
}

// attachKills fills in boss_debuffs and raid_comp from kills.json when players.json lacks them.
// kills.json is either a map keyed "report:fight" (or "report-fight") or a list of records with
// report and fight.
func attachKills(records []*record, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	type kill struct {
		Report      string         `json:"report"`
		Fight       int            `json:"fight"`
		BossDebuffs []aura         `json:"boss_debuffs"`
		RaidComp    map[string]int `json:"raid_comp"`
	}
	byKey := map[string]kill{}
	var asMap map[string]kill
	var asList []kill
	if err := json.Unmarshal(data, &asMap); err == nil {
		for k, v := range asMap {
			k = strings.ReplaceAll(k, "-", ":")
			byKey[k] = v
			if v.Report != "" {
				byKey[fmt.Sprintf("%s:%d", v.Report, v.Fight)] = v
			}
		}
	} else if err := json.Unmarshal(data, &asList); err == nil {
		for _, v := range asList {
			byKey[fmt.Sprintf("%s:%d", v.Report, v.Fight)] = v
		}
	} else {
		return fmt.Errorf("%s: neither a map nor a list of kills: %v", path, err)
	}
	for _, r := range records {
		k, ok := byKey[fmt.Sprintf("%s:%d", r.Report, r.Fight)]
		if !ok {
			continue
		}
		if len(r.BossDebuffs) == 0 {
			r.BossDebuffs = k.BossDebuffs
		}
		if len(r.RaidComp) == 0 {
			r.RaidComp = k.RaidComp
		}
	}
	return nil
}

// result is what we write for each record.
type result struct {
	Report        string   `json:"report"`
	Fight         int      `json:"fight"`
	Name          string   `json:"name"`
	Class         string   `json:"class"`
	Spec          string   `json:"spec"`
	PresetName    string   `json:"preset"`
	Race          string   `json:"race"`
	Talents       string   `json:"talents"`
	KillSecs      float64  `json:"kill_secs"`
	ParsePct      *float64 `json:"parse_pct,omitempty"`
	LogDps        float64  `json:"log_dps"`
	LogDpsActive  float64  `json:"log_dps_active"`
	Preset        simDps   `json:"sim_preset_buffs"`
	LogBuffs      simDps   `json:"sim_log_buffs"`
	ComparedTo    string   `json:"compared_to"` // "owner" when the log has no pet damage: the ratios leave the sim's pets out
	Ratio         float64  `json:"ratio"`       // log DPS / sim DPS with the preset's buffs
	RatioLogBuffs float64  `json:"ratio_log_buffs"`
	RatioActive   float64  `json:"ratio_active"` // log DPS over the player's active time / sim DPS with the preset's buffs // log DPS / sim DPS with the log's buffs
	MissingItems  []string `json:"missing_items"`
	Enchants      []string `json:"enchant_notes"`
	Fallbacks     []string `json:"fallbacks"`
	BuffsOn       []string `json:"log_buffs_on"`
	BuffsOff      []string `json:"log_buffs_off"`
	BuffsUnmapped []string `json:"log_buffs_unmapped"`
	BuffsKept     []string `json:"log_buffs_kept_from_preset"`
	Warnings      []string `json:"sim_warnings,omitempty"`
	// From the log's abilities (physical specs only): whether the player had Windfury Totem
	// strikes, and its swings against the log-buffs sim's.
	WFTotem   *bool      `json:"wf_totem,omitempty"`
	LogSwings *logSwings `json:"log_swings,omitempty"`
	// Log swing slots (white swings and on-next-swing attacks) / the log-buffs sim's, as the log
	// counts them (logSwings, simSwings), and the white swings alone.
	MeleeUptime     float64 `json:"melee_uptime,omitempty"`
	WhiteSwingRatio float64 `json:"white_swing_ratio,omitempty"`
	RangedUptime    float64 `json:"ranged_uptime,omitempty"`    // a hunter's Auto Shots / the sim's
	LogWFPerSwing   float64 `json:"log_wf_per_swing,omitempty"` // Windfury Totem strikes per swing slot
	SimWFPerSwing   float64 `json:"sim_wf_per_swing,omitempty"`
	Error           string  `json:"error,omitempty"`
}

type simDps struct {
	Dps    float64    `json:"dps"`
	Stderr float64    `json:"stderr"`
	PetDps float64    `json:"pet_dps"` // in dps
	Swings *simSwings `json:"swings,omitempty"`
}

type context struct {
	presets   []*preset
	client    *clientTables
	iters     int32
	uptime    float64
	variation float64
}

func (ctx *context) run(r *record) *result {
	res := &result{Report: r.Report, Fight: r.Fight, Name: r.Name, Class: r.Class, Spec: r.Spec, KillSecs: r.KillSecs, ParsePct: r.ParsePct}
	pet := 0.0
	if r.PetBossDamage != nil {
		pet = *r.PetBossDamage
	}
	if r.KillSecs > 0 {
		res.LogDps = (r.BossDamage + pet) / r.KillSecs
	}
	if r.ActiveSecs > 0 {
		res.LogDpsActive = (r.BossDamage + pet) / r.ActiveSecs
	}
	if r.KillSecs <= 0 {
		res.Error = "no kill_secs"
		return res
	}
	b, err := ctx.build(r, res)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	res.Preset, res.Warnings = ctx.sim(b.request(nil))
	logBuffs := b.withLogBuffs(r, ctx.uptime, res)
	res.LogBuffs, _ = ctx.sim(b.request(logBuffs))
	// Warcraft Logs' damage table counts a pet's damage in its owner's total (a warlock's entry
	// lists its pets, a hunter's doesn't even list them), so a log with no pet_boss_damage of
	// its own is compared with the sim's owner and pets together. Leaving the pets out made
	// Beast Mastery look 13% above the sim while its owner and pet together sit at about 77%,
	// as Lone Wolf does.
	compared := func(d simDps) float64 { return d.Dps }
	res.ComparedTo = "total"
	if d := compared(res.Preset); d > 0 {
		res.Ratio = res.LogDps / d
		res.RatioActive = res.LogDpsActive / d
	}
	if d := compared(res.LogBuffs); d > 0 {
		res.RatioLogBuffs = res.LogDps / d
	}
	if ls := swingsOf(r); ls != nil && physicalSpec(r.Class, r.Spec) {
		res.LogSwings = ls
		if ss := res.LogBuffs.Swings; ss != nil {
			if logSlots := float64(ls.Melee + ls.NextSwing); ss.Slots > 0 && logSlots > 0 {
				res.MeleeUptime = logSlots / ss.Slots
				if ss.Melee > 0 {
					res.WhiteSwingRatio = float64(ls.Melee) / ss.Melee
				}
				res.LogWFPerSwing = float64(ls.WFTotem) / logSlots
				res.SimWFPerSwing = ss.WFTotem / ss.Slots
			}
			if ss.Ranged > 0 && ls.AutoShot > 0 {
				res.RangedUptime = float64(ls.AutoShot) / ss.Ranged
			}
		}
	}
	return res
}

func (ctx *context) sim(rsr *proto.RaidSimRequest) (simDps, []string) {
	rsr.SimOptions = &proto.SimOptions{Iterations: ctx.iters, RandomSeed: 1}
	out := core.RunRaidSim(rsr)
	if out.Error != nil {
		msg := out.Error.Message
		return simDps{}, []string{"sim failed: " + msg[:min(len(msg), 300)]}
	}
	p := out.RaidMetrics.Parties[0].Players[0]
	d := simDps{Dps: p.Dps.Avg, Stderr: p.Dps.Stdev / math.Sqrt(float64(ctx.iters))}
	for _, pet := range p.Pets {
		d.PetDps += pet.Dps.Avg
	}
	d.Swings = swingsFromMetrics(p, ctx.iters)
	return d, nil
}

// built is a record's request with the preset's buffs, before the sim options.
type built struct {
	rsr *proto.RaidSimRequest
}

// request is a copy of the request, with the buffs replaced when given.
func (b *built) request(buffs *buffSet) *proto.RaidSimRequest {
	rsr := googleProto.Clone(b.rsr).(*proto.RaidSimRequest)
	if buffs != nil {
		rsr.Raid.Buffs = buffs.raid
		rsr.Raid.Debuffs = buffs.debuffs
		rsr.Raid.Parties[0].Players[0].Buffs = buffs.individual
		rsr.Raid.Parties[0].Players[0].Consumes = buffs.consumes
	}
	return rsr
}

func (ctx *context) build(r *record, res *result) (*built, error) {
	talents, perTree, talentNote := parseTalents(r, ctx.client)
	p := pickPreset(ctx.presets, r, perTree, talents)
	if p == nil {
		return nil, fmt.Errorf("no DPS Report preset for %s %s", r.Class, r.Spec)
	}
	res.PresetName = p.ID
	if norm(p.Spec) != norm(r.Spec) {
		res.Fallbacks = append(res.Fallbacks, fmt.Sprintf("spec: no %s %s preset, simmed as %s", r.Spec, r.Class, p.ID))
	}
	rsr := googleProto.Clone(p.req).(*proto.RaidSimRequest)
	player := rsr.Raid.Parties[0].Players[0]
	player.Name = r.Name

	// Fight: the kill's length against the report's boss (no armor for Ancient of Decay in the repo).
	rsr.Encounter.Duration = r.KillSecs
	rsr.Encounter.DurationVariation = ctx.variation
	res.Fallbacks = append(res.Fallbacks, "boss: the report's level 63 target (3731 armor), no Ancient of Decay armor in the repo")

	// Race.
	if r.Race != nil && *r.Race != "" {
		if race, ok := simRace(*r.Race); ok {
			player.Race = race
		} else {
			res.Fallbacks = append(res.Fallbacks, fmt.Sprintf("race %q has no sim race, preset's %s", *r.Race, player.Race))
		}
	} else {
		res.Fallbacks = append(res.Fallbacks, "race unknown, preset's "+strings.TrimPrefix(player.Race.String(), "Race"))
	}
	res.Race = strings.TrimPrefix(player.Race.String(), "Race")

	// Talents.
	if talents != "" {
		player.TalentsString = talents
		if n := talentPoints(talents); n > 51 {
			player.BonusTalentPoints = int32(n - 51)
		}
	} else {
		res.Fallbacks = append(res.Fallbacks, "talents: preset's "+player.TalentsString+" ("+talentNote+")")
	}
	res.Talents = player.TalentsString

	// Gear.
	ctx.equip(player, r, res)
	return &built{rsr: rsr}, nil
}

func talentPoints(s string) int {
	n := 0
	for _, c := range s {
		if c >= '0' && c <= '9' {
			n += int(c - '0')
		}
	}
	return n
}

func treePoints(s string) [3]int {
	var out [3]int
	for i, part := range strings.SplitN(s, "-", 3) {
		out[i] = talentPoints(part)
	}
	return out
}

// simRace reads a log's race ("Night Elf", "Undead", "Scourge", "NightElf").
func simRace(name string) (proto.Race, bool) {
	n := strings.NewReplacer(" ", "", "-", "", "'", "").Replace(name)
	if strings.EqualFold(n, "Scourge") {
		n = "Undead"
	}
	for k, v := range proto.Race_value {
		if strings.EqualFold(k, "Race"+n) {
			return proto.Race(v), true
		}
	}
	return 0, false
}

// The log's gear slots (a combatantinfo event's, the game's inventory slot less one) as ours.
var wclSlots = map[int]proto.ItemSlot{
	0: proto.ItemSlot_ItemSlotHead, 1: proto.ItemSlot_ItemSlotNeck, 2: proto.ItemSlot_ItemSlotShoulder,
	4: proto.ItemSlot_ItemSlotChest, 5: proto.ItemSlot_ItemSlotWaist, 6: proto.ItemSlot_ItemSlotLegs,
	7: proto.ItemSlot_ItemSlotFeet, 8: proto.ItemSlot_ItemSlotWrist, 9: proto.ItemSlot_ItemSlotHands,
	10: proto.ItemSlot_ItemSlotFinger1, 11: proto.ItemSlot_ItemSlotFinger2,
	12: proto.ItemSlot_ItemSlotTrinket1, 13: proto.ItemSlot_ItemSlotTrinket2,
	14: proto.ItemSlot_ItemSlotBack, 15: proto.ItemSlot_ItemSlotMainHand,
	16: proto.ItemSlot_ItemSlotOffHand, 17: proto.ItemSlot_ItemSlotRanged,
}

func (ctx *context) equip(player *proto.Player, r *record, res *result) {
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range items {
		items[i] = &proto.ItemSpec{}
	}
	consumes := player.Consumes
	if consumes == nil {
		consumes = &proto.Consumes{}
		player.Consumes = consumes
	}
	presetImbues := [2]proto.WeaponImbue{consumes.MainHandImbue, consumes.OffHandImbue}
	logImbues := [2]proto.WeaponImbue{}
	tempSeen := [2]bool{}
	for _, g := range r.Gear {
		slot, ok := wclSlots[g.Slot]
		if !ok || g.ID == 0 {
			continue // shirt, tabard, empty
		}
		item, ok := core.ItemsByID[g.ID]
		if !ok {
			res.MissingItems = append(res.MissingItems, fmt.Sprintf("%d (slot %d)", g.ID, g.Slot))
			continue
		}
		spec := &proto.ItemSpec{Id: g.ID}
		if g.Enchant != 0 {
			if e, ok := ctx.findEnchant(g.Enchant, item); ok {
				spec.Enchant = e
			} else if other, ok := anySlotEnchant(g.Enchant); ok {
				spec.Enchant = g.Enchant
				res.Enchants = append(res.Enchants, fmt.Sprintf("%d on %s: the sim has it for another slot (%s), used as is", g.Enchant, item.Name, other))
			} else if added, name, ok := ctx.client.statEnchant(g.Enchant); ok {
				addBonus(player, added)
				res.Enchants = append(res.Enchants, fmt.Sprintf("%d on %s (%s): not in the sim's db, added as bonus stats", g.Enchant, item.Name, name))
			} else {
				res.Enchants = append(res.Enchants, fmt.Sprintf("%d on %s (%s): not found, left off", g.Enchant, item.Name, ctx.client.enchantName(g.Enchant)))
			}
		}
		if lists := append(g.BonusIDs, g.BonusIDs2...); len(lists) > 0 {
			if added, ok := ctx.client.bonusStats(item, lists); ok {
				var three [3]statAdd
				for i := 0; i < len(added); i += 3 {
					copy(three[:], added[i:min(i+3, len(added))])
					addBonus(player, three)
					three = [3]statAdd{}
				}
			} else {
				res.Enchants = append(res.Enchants, fmt.Sprintf("random suffix of %s (bonus lists %v) not placed, left off", item.Name, lists))
			}
		}
		for _, gem := range g.Gems {
			if gem != nil && fmt.Sprint(gem) != "0" {
				res.Enchants = append(res.Enchants, fmt.Sprintf("gem %v on %s left off", gem, item.Name))
			}
		}
		if hand := int(slot - proto.ItemSlot_ItemSlotMainHand); (hand == 0 || hand == 1) && g.TempEnchant != 0 {
			tempSeen[hand] = true
			if imbue, ok := ctx.client.imbue(g.TempEnchant); ok {
				logImbues[hand] = imbue
			} else {
				res.Enchants = append(res.Enchants, fmt.Sprintf("temporary enchant %d on %s (%s): no sim imbue", g.TempEnchant, item.Name, ctx.client.enchantName(g.TempEnchant)))
			}
		}
		items[slot] = spec
	}
	player.Equipment = &proto.EquipmentSpec{Items: items}

	// Weapon imbues. A log shows one temporary enchant a weapon, but on Forever a rogue's
	// poison and a shaman's weapon spell go on top of a stone or oil (the report's presets carry
	// both). So a rogue's poison from the log goes in its options and a stone or oil in its
	// consumes, and whatever the log can't show stays the preset's. Any other class takes the
	// log's: a stone or oil we model, or none.
	ownImbue := r.Class == "Rogue" || r.Class == "Shaman"
	for hand, label := range []string{"main hand", "off hand"} {
		set := func(v proto.WeaponImbue) {
			if hand == 0 {
				consumes.MainHandImbue = v
			} else {
				consumes.OffHandImbue = v
			}
		}
		logImbue, preset := logImbues[hand], presetImbues[hand]
		switch {
		case isPoison(logImbue):
			if rogue := player.GetRogue(); rogue != nil && rogue.Options != nil {
				if hand == 0 {
					rogue.Options.MainHandPoison = logImbue
				} else {
					rogue.Options.OffHandPoison = logImbue
				}
			}
			if preset != 0 {
				res.Fallbacks = append(res.Fallbacks, fmt.Sprintf("%s stone or oil: preset's %s (under the log's %s, which hides it)", label, preset, logImbue))
			}
		case logImbue != 0:
			set(logImbue)
		case tempSeen[hand]:
			res.Fallbacks = append(res.Fallbacks, fmt.Sprintf("%s imbue: preset's %s (the log's isn't one we model)", label, preset))
		case ownImbue:
			if preset != 0 {
				res.Fallbacks = append(res.Fallbacks, fmt.Sprintf("%s imbue: preset's %s (none in the log)", label, preset))
			}
		case items[proto.ItemSlot_ItemSlotMainHand+proto.ItemSlot(hand)].Id != 0:
			set(proto.WeaponImbue_WeaponImbueUnknown)
			if preset != 0 {
				res.Enchants = append(res.Enchants, fmt.Sprintf("%s: no stone or oil in the log (preset's %s dropped)", label, preset))
			}
		}
	}
}

func isPoison(i proto.WeaponImbue) bool {
	return i == proto.WeaponImbue_InstantPoison || i == proto.WeaponImbue_DeadlyPoison || i == proto.WeaponImbue_WoundPoison
}

func addBonus(player *proto.Player, added [3]statAdd) {
	for _, a := range added {
		if a.amount == 0 {
			continue
		}
		if player.BonusStats == nil {
			player.BonusStats = &proto.UnitStats{Stats: make([]float64, len(proto.Stat_name))}
		}
		for len(player.BonusStats.Stats) <= int(a.stat) {
			player.BonusStats.Stats = append(player.BonusStats.Stats, 0)
		}
		player.BonusStats.Stats[a.stat] += a.amount
	}
}

// preset is one of the DPS Report's base requests (no duty, no encounter variant).
type preset struct {
	ID        string `json:"id"`
	Class     string `json:"class"`
	Spec      string `json:"spec"`
	IsDefault bool   `json:"isDefault"`
	Duty      any    `json:"duty"`
	BaseBuild string `json:"baseBuild"`
	req       *proto.RaidSimRequest
	points    [3]int
	mh        core.Item
	oh        core.Item
}

func loadPresets() ([]*preset, error) {
	metas, _ := filepath.Glob(filepath.Join(reqDir, "*.meta.json"))
	var out []*preset
	for _, m := range metas {
		data, err := os.ReadFile(m)
		if err != nil {
			return nil, err
		}
		p := &preset{}
		if err := json.Unmarshal(data, p); err != nil {
			return nil, fmt.Errorf("%s: %w", m, err)
		}
		if p.Duty != nil || p.BaseBuild != "" || p.Class == "" {
			continue
		}
		reqData, err := os.ReadFile(strings.TrimSuffix(m, ".meta.json") + ".json")
		if err != nil {
			continue
		}
		p.req = &proto.RaidSimRequest{}
		if err := protojson.Unmarshal(reqData, p.req); err != nil {
			return nil, fmt.Errorf("%s: %w", m, err)
		}
		player := p.req.Raid.Parties[0].Players[0]
		p.points = treePoints(player.TalentsString)
		if items := player.GetEquipment().GetItems(); len(items) > int(proto.ItemSlot_ItemSlotOffHand) {
			p.mh = core.ItemsByID[items[proto.ItemSlot_ItemSlotMainHand].GetId()]
			p.oh = core.ItemsByID[items[proto.ItemSlot_ItemSlotOffHand].GetId()]
		}
		out = append(out, p)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no requests in %s (run from the repo root)", reqDir)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func norm(s string) string { return strings.ToLower(strings.ReplaceAll(s, " ", "")) }

// pickPreset takes the class's presets of the log's spec (any of the class's when none has it)
// and picks the one nearest the log: talent points per tree, then the weapons (two-hander or
// not, dagger or not), then the report's default for the spec.
func pickPreset(presets []*preset, r *record, perTree *[3]int, talents string) *preset {
	var sameClass, sameSpec []*preset
	for _, p := range presets {
		if norm(p.Class) != norm(r.Class) {
			continue
		}
		sameClass = append(sameClass, p)
		if norm(p.Spec) == norm(r.Spec) {
			sameSpec = append(sameSpec, p)
		}
	}
	cands := sameSpec
	if len(cands) == 0 {
		cands = sameClass
	}
	if len(cands) == 0 {
		return nil
	}
	if talents != "" {
		pts := treePoints(talents)
		perTree = &pts
	}
	var mh, oh core.Item
	for _, g := range r.Gear {
		switch g.Slot {
		case 15:
			mh = core.ItemsByID[g.ID]
		case 16:
			oh = core.ItemsByID[g.ID]
		}
	}
	score := func(p *preset) float64 {
		s := 0.0
		if perTree != nil {
			for i := range 3 {
				s += math.Abs(float64(perTree[i] - p.points[i]))
			}
		}
		if mh.ID != 0 && p.mh.ID != 0 {
			if (mh.HandType == proto.HandType_HandTypeTwoHand) != (p.mh.HandType == proto.HandType_HandTypeTwoHand) {
				s += 20
			}
			if (mh.WeaponType == proto.WeaponType_WeaponTypeDagger) != (p.mh.WeaponType == proto.WeaponType_WeaponTypeDagger) {
				s += 8
			}
		}
		if (oh.ID != 0 && oh.WeaponType != proto.WeaponType_WeaponTypeShield && oh.WeaponType != proto.WeaponType_WeaponTypeOffHand) !=
			(p.oh.ID != 0 && p.oh.WeaponType != proto.WeaponType_WeaponTypeShield && p.oh.WeaponType != proto.WeaponType_WeaponTypeOffHand) {
			s += 6 // dual wield or not
		}
		if !p.IsDefault {
			s += 0.5
		}
		return s
	}
	best := cands[0]
	for _, p := range cands[1:] {
		if score(p) < score(best) {
			best = p
		}
	}
	return best
}
