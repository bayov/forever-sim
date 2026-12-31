// logcheck compares a WoW Forever combat log with the sim.
//
// It takes a log window and the /bayov export of the character that played it, builds that
// character in the sim, and replays our casts at the times the log has them, against a mob of
// the same level, many times over. Then it compares the two side by side for each ability:
// how often it hit, crit, glanced, missed, was dodged and so on, its raw damage (before the
// mob's armor and resists), its partial resists, and how often each proc came per landed
// white swing. A row the sim can't explain gets a flag, so each new log rechecks everything
// we've settled so far.
//
//	go run --tags=with_db ./tools/logcheck -from 20:25:00 -to 21:10:00
//
// With no -log it stages the game's new logs first (tools/combat_log/archive.sh) and reads the
// newest one of the archive in ~/wow-combat-logs and the staged ones (logs.go). With no -export it takes the newest export taken before the
// window ends, from ~/forever-logs/exports and from BayovCore's history in
// ~/forever-logs/history (one export for each record). Save each pasted /bayov export in
// exports/ as export-<date>_<time>.json, with the date and time from its when.date.
//
// It has to run from the repo root, because it reads the talent trees and the item database
// from there.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/wowsims/classic/sim"
	"github.com/wowsims/classic/sim/core/proto"
)

var repoRoot = "."

func main() {
	home, _ := os.UserHomeDir()
	archive := flag.String("archive", filepath.Join(home, "forever-logs"), "our own archive: exports under exports/, BayovCore's history under history/, the audit's state under audit/")
	flag.StringVar(&logsDir, "logs", filepath.Join(home, "wow-combat-logs"), "the combat log archive, with <client>/WoWCombatLog-*.txt.xz (empty: read no logs)")
	flag.StringVar(&stagedDir, "staged", filepath.Join(home, ".cache", "forever-sim", "live-logs"), "the game's logs the archive doesn't hold in full yet, copied by tools/combat_log/archive.sh into <client>/")
	flavor := flag.String("flavor", "", "the client to read, forever or classic_beta (default: both)")
	logPath := flag.String("log", "", "the combat log to read, plain or .xz (default: the newest one)")
	exportPath := flag.String("export", "", "the /bayov export JSON of the character (default: the newest one before the window ends)")
	fromFlag := flag.String("from", "", "start of the window, HH:MM:SS on the log's first day (a time before the log starts is taken as the next day), or YYYY-MM-DD HH:MM:SS")
	toFlag := flag.String("to", "", "end of the window, like -from")
	iterations := flag.Int("iters", 200, "replays of the window per mob level")
	minAttempts := flag.Int("min", 5, "leave out abilities with fewer attempts than this in the log")
	rounding := flag.String("rounding", "floor", "how the server turns damage into whole points, floor or round")
	fullSkill := flag.Bool("full-skill", false, "sim full weapon skill instead of the export's")
	behind := flag.Bool("behind", false, "sim us behind the mob in every run, where it can't parry or block (by default we take the log's share of melee attempts from behind the mob, or in front with no positions)")
	charFlag := flag.String("char", "", "the character who played the window, as its GUID, or a Name or Name-Realm (default: the one of ours with lines in the window)")
	flagsOut := flag.String("flags-out", "", "also write the flagged list to this file as JSON")
	audit := flag.Bool("audit", false, "check every stretch of the archived logs we haven't checked yet (audit.go), instead of one window")
	redo := flag.Bool("redo", false, "with -audit, check again the windows the ledger already has, with the sim as it is now")
	mobs := flag.Bool("mobs", false, "measure the mobs that swung at our characters, in every archived log or -log, against the leveling sim's normal mob table (mobs.go), instead of one window")
	pacingFlag := flag.Bool("pacing", false, "measure how we paced our grinding (time from a kill to the next pull, pulls, run-ins, pack sizes) in every archived log or -log, within -from and -to, for the leveling sim's session defaults (pacing.go), instead of one window")
	playerOut := flag.String("player-out", "", "write the sim player built from -char's newest export (or -export) to this file as JSON and exit, without a log (player.go)")
	flag.Parse()
	sim.RegisterAll()

	if *rounding != "floor" && *rounding != "round" {
		log.Fatal("-rounding is floor or round")
	}
	if _, err := os.Stat(filepath.Join(repoRoot, "ui/core/talents/trees")); err != nil {
		log.Fatal("run logcheck from the repo root")
	}
	if err := addLeftoverItems(); err != nil {
		log.Fatal(err)
	}

	if *playerOut != "" {
		if err := writePlayer(*archive, *exportPath, *charFlag, *fullSkill, *playerOut); err != nil {
			log.Fatal(err)
		}
		return
	}

	if *mobs {
		if err := runMobs(*archive, *flavor, *logPath); err != nil {
			log.Fatal(err)
		}
		return
	}

	if *pacingFlag {
		if err := runPacing(*archive, *flavor, *logPath, *fromFlag, *toFlag); err != nil {
			log.Fatal(err)
		}
		return
	}

	if *audit {
		if err := runAudit(*archive, *flavor, *logPath, *iterations, *redo); err != nil {
			log.Fatal(err)
		}
		return
	}

	if *logPath == "" {
		runArchive()
		*logPath = newestLog(flavorLogs(*flavor))
		if *logPath == "" {
			log.Fatalf("no combat logs in %s or %s", logsDir, stagedDir)
		}
	}
	all, err := loadLog(*logPath)
	if err != nil {
		log.Fatal(err)
	}
	if len(all) == 0 {
		log.Fatalf("%s has no lines", *logPath)
	}
	from, err := parseWindow(*fromFlag, all[0].t, all[0].t)
	if err != nil {
		log.Fatal(err)
	}
	to, err := parseWindow(*toFlag, all[0].t, all[len(all)-1].t)
	if err != nil {
		log.Fatal(err)
	}

	exports, err := loadExports(*archive)
	if err != nil {
		log.Fatal(err)
	}
	var ex *export
	switch {
	case *exportPath != "":
		ex, err = loadExport(*exportPath)
	case *charFlag != "":
		var guid string
		if guid, err = findChar(exports, *charFlag); err == nil {
			ex, err = pickExport(exports, to, map[string]bool{guid: true})
		}
	default:
		// We may have played more than one of our characters in the log, so we take an export
		// of the one that played in the window.
		chars := ourChars(all, exports, from, to)
		if len(chars) == 0 {
			log.Fatal("none of the characters we have exports of played in the window")
		}
		if len(chars) > 1 {
			log.Fatalf("more than one of our characters played in the window (%s), pick one with -char",
				strings.Join(slices.Sorted(maps.Keys(chars)), ", "))
		}
		ex, err = pickExport(exports, to, chars)
	}
	if err != nil {
		log.Fatal(err)
	}

	cl, err := newCombatLog(all, ex.guid, from, to)
	if err != nil {
		log.Fatal(err)
	}
	build := fmt.Sprintf("%s.%d", ex.When.Version, ex.When.Build)
	tables, err := loadClientTables(wagoCache(), build)
	if err != nil {
		log.Fatal(err)
	}
	// The sim follows the gear swaps the history recorded in the window (gearSets), unless we
	// picked the export.
	around := exportsAround(exports, ex, from, to)
	sets, follows := []*gearSet{{ex: ex}}, false
	if *exportPath == "" {
		sets, follows = gearSets(around, ex, from, to)
	}
	for _, set := range sets {
		if set.char, err = buildPlayer(set.ex, tables); err != nil {
			log.Fatal(err)
		}
		if !*fullSkill {
			setSkillGaps(set.char.player, set.ex)
		}
		setImbue(set.char, all, cl, set.ex, tables)
	}

	r := &report{cl: cl, ex: sets[0].ex, char: sets[0].char, tables: tables, logPath: *logPath, minAttempts: *minAttempts, missing: map[string]bool{}, aliased: map[int32]bool{}, pooled: map[abilityKey]*pooledHits{}, rounding: *rounding}
	r.behind = *behind
	r.header()
	r.gearSets(sets)
	for i, set := range sets {
		r.ex, r.char, r.sheetPlayer, r.sheetWeapon = set.ex, set.char, nil, ""
		if len(sets) > 1 {
			fmt.Printf("--- Gear set %d: %s\n", i+1, filepath.Base(set.ex.path))
		}
		r.sheet()
		r.weaponSkills(*fullSkill)
		set.simSpells = simSpellIDs(set.char.player)
		set.steps = windowBuffs(all, cl, set.ex, tables, set.simSpells)
		r.windowBuffs(set.steps)
	}
	r.ex, r.char = sets[0].ex, sets[0].char
	r.exportChanges(around, follows)
	r.logNotes()

	logTallies := tallyLog(cl)
	sides := cl.meleeSides()
	for _, p := range plans(cl) {
		if s := sides[p.level]; s != nil {
			p.melee = *s
		}
		p.behind = p.melee.share()
		if *behind {
			p.behind = 1
		}
		simTallies, stats := replaySets(sets, p, tables, *iterations)
		r.level(p, logTallies, simTallies, stats)
	}
	r.amountAllLevels()
	fmt.Println()
	r.flags()
	if *flagsOut != "" {
		data, err := json.Marshal(runResult{Export: sets[0].ex.path, Findings: r.flagged})
		if err == nil {
			err = os.WriteFile(*flagsOut, data, 0o644)
		}
		if err != nil {
			log.Fatal(err)
		}
	}
}

// runResult is what -flags-out writes, for the audit.
type runResult struct {
	Export   string    `json:"export"`
	Findings []finding `json:"findings"`
}

func newestLog(paths []string) string {
	newest := ""
	var newestTime time.Time
	for _, path := range paths {
		if t := logStarted(path); !t.IsZero() && t.After(newestTime) {
			newest, newestTime = path, t
		}
	}
	return newest
}

// parseWindow reads a -from or -to value. An empty one gives def.
func parseWindow(value string, logStart, def time.Time) (time.Time, error) {
	if value == "" {
		return def, nil
	}
	if t, err := time.Parse(stampFormat, value); err == nil {
		return t, nil
	}
	clock, err := time.Parse("15:04:05", value)
	if err != nil {
		return time.Time{}, fmt.Errorf("window time %q: want HH:MM:SS or YYYY-MM-DD HH:MM:SS", value)
	}
	t := time.Date(logStart.Year(), logStart.Month(), logStart.Day(), clock.Hour(), clock.Minute(), clock.Second(), 0, time.UTC)
	if t.Before(logStart.Truncate(time.Second)) {
		t = t.AddDate(0, 0, 1)
	}
	return t, nil
}

// setImbue gives the sim our weapon imbue.
//
// Under Forever a shaman's imbue is a buff on the character, and the export doesn't see it, so
// we take the last imbue we cast before the window ends. An oil or a stone does show in the
// export as the weapon's temporary enchant.
func setImbue(char *character, all []*event, cl *combatLog, ex *export, tables *clientTables) {
	var imbue proto.WeaponImbue
	name := ""
	var during []string
	for _, e := range all {
		if e.kind != "SPELL_CAST_SUCCESS" || e.srcGUID != cl.me || e.t.After(cl.to) {
			continue
		}
		if value, ok := shamanImbueFromName(e.spell); ok {
			imbue, name = value, e.spell
			if !e.t.Before(cl.from) && !slices.Contains(during, e.spell) {
				during = append(during, e.spell)
			}
		}
	}
	// The imbue lasts an hour or more (Windfury Weapon held 58 minutes on Nov 13) and survives a
	// relog, so its cast can be in an earlier log file. Then its procs in the window tell which
	// one it is.
	if imbue == 0 {
		for _, e := range cl.events {
			if e.srcGUID != cl.me || !isAttack(e.kind) {
				continue
			}
			if value, ok := imbueProcs[e.spellID]; ok {
				imbue, name = value, e.spell+" procs in the window"
				break
			}
		}
	}
	// Rockbiter has no procs, so when it was cast in an earlier log file the window can't tell.
	// Then we take the main hand's imbue from the export. The client names it by rank
	// ("Rockbiter 3"), and no spell's enchant effect points at it, so we go by that name.
	if main, ok := ex.Imbues["main"]; ok && imbue == 0 {
		enchant := tables.enchants[main.Enchant].name
		if word, _, _ := strings.Cut(enchant, " "); !strings.Contains(enchant, "Totem") {
			if value, ok := imbueFromName(word + " Weapon"); ok {
				imbue, name = value, enchant+" on the main hand in the export"
			}
		}
	}
	if enh := char.player.GetEnhancementShaman(); enh != nil && imbue != 0 {
		enh.Options.ShamanImbue = imbue
		from := "from the log: "
		if strings.HasSuffix(name, "in the export") {
			from = "from the export: "
		}
		char.notes = append(char.notes, "shaman imbue "+from+strings.TrimSuffix(name, " in the export"))
	}
	if len(during) > 1 {
		char.notes = append(char.notes, "imbues changed in the window ("+strings.Join(during, ", ")+"), the sim keeps the last one for all of it")
	}

	for hand, temp := range ex.Imbues {
		for _, spell := range tables.enchantSpells[temp.Enchant] {
			value, ok := imbueFromName(tables.spellNames[spell])
			if _, shaman := shamanImbueFromName(tables.spellNames[spell]); !ok || shaman {
				continue
			}
			if hand == "off" {
				char.player.Consumes.OffHandImbue = value
			} else {
				char.player.Consumes.MainHandImbue = value
			}
			break
		}
	}

	// A shaman's oil or stone sits on the weapon next to the imbue, but the export shows only
	// one temporary enchant a weapon. On Nov 13 it showed Windfury 3 while Shadow Oil's Shadow
	// Bolt kept proccing. So when the export gives the main hand no oil or stone, we take the
	// last one we cast before the window ends. The oil lasted over an hour that day (cast at
	// 12:39, still proccing at 13:50), so we don't look for it running out.
	if char.player.Consumes.MainHandImbue == 0 && char.player.GetEnhancementShaman() != nil {
		var oil proto.WeaponImbue
		oilName := ""
		for _, e := range all {
			if e.kind != "SPELL_CAST_SUCCESS" || e.srcGUID != cl.me || e.t.After(cl.to) {
				continue
			}
			if _, shaman := shamanImbueFromName(e.spell); shaman {
				continue
			}
			if value, ok := imbueFromName(e.spell); ok {
				oil, oilName = value, e.spell
			}
		}
		if oil != 0 {
			char.player.Consumes.MainHandImbue = oil
			char.notes = append(char.notes, "main hand oil or stone from the log: "+oilName)
		}
	}
}

// imbueProcs are the spells our shaman imbues hit with, by the log's spell ID. Flametongue
// Totem's attack has the same name as the imbue's (16368 against 10444), so we go by ID.
var imbueProcs = map[int32]proto.WeaponImbue{
	439440: proto.WeaponImbue_WindfuryWeapon,
	10444:  proto.WeaponImbue_FlametongueWeapon,
}

// tallyLog counts our attacks on mobs in the window, by mob level.
func tallyLog(cl *combatLog) *tallies {
	ts := newTallies()
	ts.iterations = 1
	for _, e := range cl.events {
		if !cl.ours[e.srcGUID] || !isCreature(e.dstGUID) {
			continue
		}
		level := cl.levels[e.dstGUID]
		if level == 0 {
			continue
		}
		key := abilityKey{spell: e.spellID}
		switch e.kind {
		case "SWING_DAMAGE", "SWING_MISSED":
			key.spell = 0
		case "SPELL_DAMAGE", "SPELL_MISSED", "RANGE_DAMAGE", "RANGE_MISSED":
		case "SPELL_PERIODIC_DAMAGE", "SPELL_PERIODIC_MISSED":
			key.periodic = true
		default:
			continue
		}
		d, isDamage := e.damage()
		outcome := logOutcome(e, d, isDamage)
		// A mob that leashes back or resets evades everything we throw at it for a moment.
		// That's the fight, not the combat table, and the sim's mob never evades. So we leave
		// those attacks out (Nov 8 at 23:58: 2 of 23 swings evaded at level 42).
		if outcome == "evade" {
			continue
		}
		physical := key.spell == 0 || (isDamage && d.school == 1) || (!isDamage && len(e.f) > 11 && e.f[11] == "0x1")
		share := 0.0
		if isDamage && d.resisted > 0 {
			share = float64(d.resisted) / float64(d.amount+d.resisted+d.absorbed)
		}
		ts.add(level, key, outcome, float64(d.raw), physical, share)
		if isDamage && (outcome == "hit" || outcome == "crit") && d.resisted == 0 && d.blocked == 0 && d.absorbed == 0 {
			t := ts.get(level, key)
			t.hits = append(t.hits, landedHit{raw: float64(d.raw), amount: float64(d.amount), crit: d.crit})
		}
	}
	return ts
}

// plans builds one replay per mob level we fought.
func plans(cl *combatLog) []*plan {
	t0 := cl.from
	byLevel := map[int]*plan{}
	var levels []int
	for _, f := range cl.fights() {
		if f.level == 0 {
			continue
		}
		p := byLevel[f.level]
		if p == nil {
			p = &plan{level: f.level}
			byLevel[f.level] = p
			levels = append(levels, f.level)
		}
		p.fights = append(p.fights, f)
		p.windows = append(p.windows, [2]time.Duration{f.start.Sub(t0), f.end.Sub(t0)})
		p.duration = max(p.duration, f.end.Sub(t0)+2*time.Second)
	}
	slices.Sort(levels)

	// The spells that dealt damage themselves. Our other casts are buffs and totems. We go by
	// name, because a cast can hit under another ID (Fire Nova casts 408342 and hits with
	// 408424).
	damaging := map[string]bool{}
	for _, e := range cl.events {
		if e.srcGUID == cl.me && e.spellID != 0 && isAttack(e.kind) {
			damaging[e.spell] = true
		}
	}
	// A cast with a cast time goes from its SPELL_CAST_START.
	starts := map[int32]time.Time{}
	var result []*plan
	for _, level := range levels {
		p := byLevel[level]
		inFight := func(t time.Duration) bool {
			for _, w := range p.windows {
				if t >= w[0]-time.Second && t <= w[1]+time.Second {
					return true
				}
			}
			return false
		}
		clear(starts)
		for _, e := range cl.events {
			if e.srcGUID != cl.me {
				continue
			}
			if e.kind == "SPELL_CAST_START" {
				starts[e.spellID] = e.t
				continue
			}
			if e.kind != "SPELL_CAST_SUCCESS" {
				continue
			}
			if _, ok := imbueFromName(e.spell); ok {
				continue
			}
			start := e.t
			if s, ok := starts[e.spellID]; ok && e.t.Sub(s) < 5*time.Second {
				start = s
				delete(starts, e.spellID)
			}
			at := start.Sub(t0)
			if at > p.duration {
				continue
			}
			if damaging[e.spell] {
				if isCreature(e.dstGUID) {
					if cl.levels[e.dstGUID] != level {
						continue
					}
				} else if !inFight(at) {
					continue
				}
			}
			p.casts = append(p.casts, replayCast{at: at, spellID: e.spellID, name: e.spell})
		}

		hits := 0
		for _, e := range cl.events {
			if e.dstGUID == cl.me && isCreature(e.srcGUID) && strings.HasSuffix(e.kind, "_DAMAGE") && cl.levels[e.srcGUID] == level {
				hits++
			}
		}
		p.hitsPerMinute = float64(hits) / p.duration.Minutes()
		result = append(result, p)
	}
	return result
}
