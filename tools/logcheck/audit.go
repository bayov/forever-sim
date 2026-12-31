package main

// The audit checks every stretch of our archived logs that we haven't checked yet.
//
//	go run --tags=with_db ./tools/logcheck -audit
//
// It splits each log into windows where the sim's character holds still: one of our
// characters, with the same talents and level all through. It cuts at each level up or talent
// change that BayovCore's history records, at each change of our logged item level (a gear swap
// that has no history), at each logout or /reload, and at breaks of more than 30 minutes. A gear
// swap the history has doesn't cut, because the report follows it (gearSets). Then it runs
// logcheck on each window it hasn't run before, and saves the whole report in
// ~/forever-logs/audit/reports/. Each window goes in ~/forever-logs/audit/ledger.jsonl with what
// it flagged, so the next audit skips it and can tell which flags are new.
//
// A window waits until the history covers it. WoW saves the history only at logout and
// /reload, so while we play, a gear swap from 20 minutes ago may not be on disk yet. The addon
// writes a logout record just before WoW saves, and every record says the history is complete
// up to its time. So a window is ready once the character has a record from after it ends. A
// character with no history at all waits until the log hasn't changed for 30 minutes.
//
// A log the archive holds, with no window waiting, goes in ~/forever-logs/audit/settled.json
// with its raw size. The next audit doesn't read it again (the archive has about 6 GB of logs),
// unless it grew.
//
// With -redo it runs every window again, with the sim as it is now, and the newest run of a
// window is the one that counts.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
)

const (
	// auditBreak is the longest gap between two fights that stays in one window.
	auditBreak = 30 * time.Minute
	// auditIdle is how long a log has to stay unchanged before we check a character that has
	// no history.
	auditIdle = 30 * time.Minute
	// auditMinAttacks is the fewest attack lines of ours on mobs that make a window worth
	// running. A shorter one is too small for any row to flag, so we only note it.
	auditMinAttacks = 60
	// auditWorkers is how many windows run at once.
	auditWorkers = 4
)

// auditWindow is one stretch of one log where the sim's character holds still.
//
// Char is the character's GUID. Name is only for us to read, because the game can change it
// (characters.go). The ledger's windows from before 2026-10-16 had Name-Realm in Char, and
// fixLedgerChars moves those to the GUID.
type auditWindow struct {
	Log  string `json:"log"`
	Char string `json:"char"`
	Name string `json:"name,omitempty"`
	From string `json:"from"`
	To   string `json:"to"`
	// Ends says why the window ends: what changed, a break, a logout, or the end of the log.
	Ends    string `json:"ends"`
	Attacks int    `json:"attacks"`

	// skip says why the audit won't run logcheck on the window at all, like a class it
	// doesn't sim. It isn't saved: the ledger entry's Skipped has it.
	skip string
	// wait says why a window isn't ready yet, for the digest.
	wait string
}

func (w auditWindow) key() string { return w.Log + " " + w.Char + " " + w.From }

// who is the window's character for the digest: its name and GUID.
func (w auditWindow) who() string {
	if w.Name == "" {
		return w.Char
	}
	return w.Name + " (" + w.Char + ")"
}

// ledgerEntry is one line of the ledger: a window and what checking it found.
type ledgerEntry struct {
	auditWindow
	Ran    string `json:"ran"`
	Report string `json:"report,omitempty"`
	Export string `json:"export,omitempty"`
	// Skipped says why we didn't run logcheck on the window.
	Skipped  string    `json:"skipped,omitempty"`
	Error    string    `json:"error,omitempty"`
	Findings []finding `json:"findings,omitempty"`
	// Superseded says the window is gone from its log's plan, because the audit now cuts the
	// log another way (since 2026-12-31 gear swaps don't cut). The digest leaves it out.
	Superseded string `json:"superseded,omitempty"`
}

// cut is a stretch between two windows: what happened in it belongs to neither.
type cut struct {
	from, to time.Time
	why      string
}

func runAudit(archive, flavor, onlyLog string, iterations int, redo bool) error {
	dir := filepath.Join(archive, "audit")
	ledgerPath := filepath.Join(dir, "ledger.jsonl")
	if err := os.MkdirAll(filepath.Join(dir, "reports"), 0o755); err != nil {
		return err
	}
	// Two sessions could run the audit at once (the hourly one and one we start by hand), and
	// both would run the same windows. So the second one waits for the first.
	lock, err := os.OpenFile(filepath.Join(dir, ".lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}

	runArchive()
	ledger, err := readLedger(ledgerPath)
	if err != nil {
		return err
	}
	if ledger, err = fixLedgerChars(archive, ledgerPath, ledger); err != nil {
		return err
	}
	// A window whose last run failed (a table that didn't download, a crash) runs again, so a
	// passing error doesn't leave it out of the ledger for good. The newest entry for a window
	// wins. A window that now ends somewhere else (a gear swap used to end it) runs again too.
	latest := map[string]ledgerEntry{}
	for _, entry := range ledger {
		latest[entry.key()] = entry
	}
	done := func(w auditWindow) bool {
		entry, ok := latest[w.key()]
		return ok && entry.Error == "" && entry.Superseded == "" && entry.To == w.To
	}

	exports, err := loadExports(archive)
	if err != nil {
		return err
	}
	logs := []string{onlyLog}
	if onlyLog == "" {
		logs = flavorLogs(flavor)
	}
	settledPath := filepath.Join(dir, "settled.json")
	settledLogs, err := readSettled(settledPath)
	if err != nil {
		return err
	}

	var todo []auditWindow
	var superseded []ledgerEntry
	var waiting []string
	var settled []string // the archived logs this audit finished, for settled.json
	paths := map[string]string{}
	for _, path := range logs {
		size, err := rawSize(path)
		if err != nil {
			return err
		}
		if !redo && onlyLog == "" && settledLogs[logName(path)] == size {
			continue
		}
		paths[logName(path)] = path
		windows, wait, err := planLog(path, exports)
		if err != nil {
			return err
		}
		for _, w := range wait {
			waiting = append(waiting, w.wait)
		}
		if len(wait) == 0 && isArchived(path) {
			settledLogs[logName(path)] = size
			settled = append(settled, logName(path))
		}
		planned := map[string]bool{}
		for _, w := range windows {
			planned[w.key()] = true
			if redo || !done(w) {
				todo = append(todo, w)
			}
		}
		// A window that waits for history may have run before with another end. It stays as it
		// was until it's ready.
		for _, w := range wait {
			planned[w.key()] = true
		}
		for _, key := range slices.Sorted(maps.Keys(latest)) {
			entry := latest[key]
			if entry.Log == logName(path) && !planned[key] && entry.Superseded == "" {
				superseded = append(superseded, ledgerEntry{auditWindow: entry.auditWindow, Ran: time.Now().Format(stampFormat),
					Superseded: "no longer a window of its log"})
			}
		}
	}

	self, err := os.Executable()
	if err != nil {
		return err
	}
	results := make([]ledgerEntry, len(todo))
	var wg sync.WaitGroup
	next := make(chan int)
	for range auditWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				results[i] = runWindow(self, archive, paths[todo[i].Log], todo[i], iterations)
			}
		}()
	}
	for i := range todo {
		next <- i
	}
	close(next)
	wg.Wait()

	f, err := os.OpenFile(ledgerPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	for _, entry := range append(superseded, results...) {
		data, _ := json.Marshal(entry)
		if _, err := f.Write(append(data, '\n')); err != nil {
			f.Close()
			return err
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	var digest strings.Builder
	if err := printDigest(&digest, append(ledger, superseded...), results, waiting); err != nil {
		return err
	}
	fmt.Print(digest.String())

	// A window that failed runs again next time, so its log isn't settled yet.
	for _, entry := range results {
		if entry.Error != "" {
			delete(settledLogs, entry.Log)
		}
	}
	if len(settled) > 0 {
		if err := writeSettled(settledPath, settledLogs); err != nil {
			return err
		}
	}
	return nil
}

// readSettled reads settled.json: the archived logs whose every window is in the ledger, by
// name, with the raw size they had then.
func readSettled(path string) (map[string]int64, error) {
	settled := map[string]int64{}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return settled, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &settled); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return settled, nil
}

func writeSettled(path string, settled map[string]int64) error {
	data, err := json.MarshalIndent(settled, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// fixLedgerChars moves the ledger's windows from before 2026-10-16, whose Char is a Name-Realm,
// to the GUID that the log had as ours when the window starts. It rewrites the ledger when it
// moved any.
func fixLedgerChars(archive, path string, ledger []ledgerEntry) ([]ledgerEntry, error) {
	if !slices.ContainsFunc(ledger, func(e ledgerEntry) bool { return !strings.HasPrefix(e.Char, "Player-") }) {
		return ledger, nil
	}
	spans, err := archivedMeSpans(archive)
	if err != nil {
		return nil, err
	}
	var lines []byte
	for i, entry := range ledger {
		if !strings.HasPrefix(entry.Char, "Player-") {
			from, err := time.Parse(stampFormat, entry.From)
			if err != nil {
				return nil, err
			}
			ex := &export{time: from}
			placeExports([]*export{ex}, spans)
			if ex.guid == "" {
				return nil, fmt.Errorf("%s: no character of ours in the logs at %s", path, entry.From)
			}
			entry.Name, entry.Char = entry.Char, ex.guid
			ledger[i] = entry
		}
		line, err := json.Marshal(entry)
		if err != nil {
			return nil, err
		}
		lines = append(append(lines, line...), '\n')
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, lines, 0o644); err != nil {
		return nil, err
	}
	return ledger, os.Rename(tmp, path)
}

func readLedger(path string) ([]ledgerEntry, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var ledger []ledgerEntry
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1<<20), 1<<24)
	for line := 1; scanner.Scan(); line++ {
		var entry ledgerEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, line, err)
		}
		ledger = append(ledger, entry)
	}
	return ledger, scanner.Err()
}

// planLog splits one log into windows, for each of our characters that played in it. It
// returns the windows that are ready, and the ones that wait for history.
func planLog(path string, exports []*export) ([]auditWindow, []auditWindow, error) {
	all, err := loadLog(path)
	if err != nil || len(all) == 0 {
		return nil, nil, err
	}
	idle := time.Since(logModTime(path)) > auditIdle
	logStart, logEnd := all[0].t, all[len(all)-1].t

	var windows, waiting []auditWindow
	chars := ourChars(all, exports, logStart, logEnd)
	for _, char := range slices.Sorted(maps.Keys(chars)) {
		cl, err := newCombatLog(all, char, logStart, logEnd)
		if err != nil {
			return nil, nil, err
		}
		var history []*export
		name, class := "", ""
		for _, ex := range exports {
			if ex.guid != char {
				continue
			}
			if ex.history {
				history = append(history, ex)
			}
			name, class = ex.Who.Name+"-"+ex.Who.Realm, ex.Who.ClassFile
		}
		// logcheck would fail on every window of a class it doesn't sim, and the failed windows
		// would keep the log from settling. So those count as skipped.
		skip := ""
		if !simsClass(class) {
			skip = fmt.Sprintf("logcheck doesn't sim a %s yet", class)
		}
		slices.SortStableFunc(history, func(a, b *export) int { return a.time.Compare(b.time) })
		cuts := append(historyCuts(history), itemLevelCuts(cl, history)...)
		cuts = append(cuts, imbueCuts(cl)...)
		fights := cl.fights()
		for i := 1; i < len(fights); i++ {
			if gap := fights[i].start.Sub(fights[i-1].end); gap > auditBreak {
				cuts = append(cuts, cut{fights[i-1].end, fights[i].start, fmt.Sprintf("a break of %s", gap.Round(time.Minute))})
			}
		}
		slices.SortFunc(cuts, func(a, b cut) int { return a.from.Compare(b.from) })

		// The windows run from cut to cut, trimmed to the fights in them.
		start := logStart
		for i := 0; i <= len(cuts); i++ {
			end, ends := logEnd, "the end of the log"
			if i < len(cuts) {
				end, ends = cuts[i].from, cuts[i].why
			}
			from, to, attacks := fightSpan(cl, fights, start, end)
			if i < len(cuts) {
				start = cuts[i].to
			}
			if attacks == 0 {
				continue
			}
			// The window's times are whole seconds, so the end goes up to the next one.
			w := auditWindow{Log: logName(path), Char: char, Name: name, From: from.Format(stampFormat), To: to.Add(time.Second - 1).Format(stampFormat), Ends: ends, Attacks: attacks, skip: skip}
			switch {
			case len(history) > 0 && history[len(history)-1].time.Before(to):
				w.wait = fmt.Sprintf("%s %s %s to %s: its history ends at %s, /reload in game to save it",
					w.Log, w.who(), w.From, w.To, history[len(history)-1].time.Format(stampFormat))
				waiting = append(waiting, w)
				continue
			case len(history) == 0 && !idle:
				w.wait = fmt.Sprintf("%s %s %s to %s: the log is still growing", w.Log, w.who(), w.From, w.To)
				waiting = append(waiting, w)
				continue
			}
			windows = append(windows, w)
		}
	}
	return windows, waiting, nil
}

// historyCuts are the changes the character's history recorded that the sim can't follow
// inside a window: talents and level. And each logout, because the next login is a new session.
//
// Gear swaps don't cut, because the report sims each stretch of the window in the gear the
// history had then (gearSets). The user's addon swaps trinkets all the time: in the Dec 2 to 8
// audit most of the 490 windows under 60 attacks ended at a trinket swap (Heart of Wyrmthalak 99
// times, Adaptive Combat Assistant 85). Skill ups get a warning in the report instead, because
// low skill goes up every few swings.
func historyCuts(history []*export) []cut {
	var cuts []cut
	for i, ex := range history {
		if ex.kind == "logout" {
			cuts = append(cuts, cut{ex.time, ex.time, "a logout or /reload"})
			continue
		}
		if i == 0 {
			continue
		}
		if changes := otherChanges(history[i-1], ex); len(changes) > 0 {
			// The addon records a change about 2 sec after it, so we leave out the few
			// seconds before the record.
			cuts = append(cuts, cut{ex.time.Add(-historySettle), ex.time, strings.Join(changes, ", ")})
		}
	}
	return cuts
}

// itemLevelCuts are the gear swaps the history doesn't have. Each of our casts carries our
// item level, so a swap happened between the last cast with the old one and the first with the
// new one. The report follows a swap the history recorded in that stretch.
func itemLevelCuts(cl *combatLog, history []*export) []cut {
	var cuts []cut
	var lastTime time.Time
	lastLevel := ""
	for _, e := range cl.events {
		if e.kind != "SPELL_CAST_SUCCESS" || e.srcGUID != cl.me || len(e.f) <= spellInfo+infoLevel {
			continue
		}
		level := e.f[spellInfo+infoLevel]
		if lastLevel != "" && level != lastLevel {
			recorded := false
			for j := 1; j < len(history) && !recorded; j++ {
				ex := history[j]
				recorded = ex.kind == "change" && !ex.time.Before(lastTime) && !ex.time.After(e.t.Add(historySettle)) &&
					len(gearChanges(history[j-1], ex)) > 0
			}
			if !recorded {
				cuts = append(cuts, cut{lastTime, e.t, fmt.Sprintf("item level %s to %s", lastLevel, level)})
			}
		}
		lastTime, lastLevel = e.t, level
	}
	return cuts
}

// imbueCuts are the times we cast a different weapon imbue (or another rank of it) than the
// one we cast last in the log.
//
// The export doesn't see a shaman's imbue under Forever, and the sim keeps one imbue for the
// whole window (setImbue). On 2026-11-09 a window held 45 minutes of Rockbiter Weapon and then
// 16 of Flametongue Weapon, and the sim gave Flametongue procs for all of it.
//
// The imbue before the first cast in the log can be from an earlier session, since it lasts 30
// minutes and survives a relog. Flametongue and Windfury show by their procs, so we take it from
// the procs before the first cast, and cut there too when the cast is another imbue. On Nov 10
// Flametongue was still on from the night before, and we cast Rockbiter at 08:37:49.
func imbueCuts(cl *combatLog) []cut {
	var cuts []cut
	last, lastID := "", ""
	var procs proto.WeaponImbue
	procName := ""
	for _, e := range cl.events {
		if lastID == "" && e.srcGUID == cl.me && isAttack(e.kind) {
			if value, ok := imbueProcs[e.spellID]; ok {
				procs, procName = value, e.spell
			}
		}
		if e.kind != "SPELL_CAST_SUCCESS" || e.srcGUID != cl.me {
			continue
		}
		imbue, ok := shamanImbueFromName(e.spell)
		if !ok {
			continue
		}
		id := fmt.Sprint(e.spellID)
		if lastID == "" && procs != 0 && procs != imbue {
			cuts = append(cuts, cut{e.t.Add(-time.Second), e.t, fmt.Sprintf("%s procs to %s", procName, e.spell)})
		}
		if lastID != "" && id != lastID {
			// The window before ends a second early. Its end rounds up to the next whole
			// second, and setImbue takes the last imbue cast up to that end, so a cut right at
			// the cast gave the window before it the new imbue (Nov 9 23:46).
			cuts = append(cuts, cut{e.t.Add(-time.Second), e.t, fmt.Sprintf("%s to %s", last, e.spell)})
		}
		last, lastID = e.spell, id
	}
	return cuts
}

// fightSpan is the part of start to end that has fights in it, and how many attack lines of
// ours on mobs it has.
func fightSpan(cl *combatLog, fights []*fight, start, end time.Time) (from, to time.Time, attacks int) {
	for _, f := range fights {
		if f.end.Before(start) || f.start.After(end) {
			continue
		}
		s, e := f.start, f.end
		if s.Before(start) {
			s = start
		}
		if e.After(end) {
			e = end
		}
		if from.IsZero() || s.Before(from) {
			from = s
		}
		if e.After(to) {
			to = e
		}
	}
	if from.IsZero() {
		return from, to, 0
	}
	for _, e := range cl.events {
		if !e.t.Before(from) && !e.t.After(to) && cl.ours[e.srcGUID] && isCreature(e.dstGUID) && isAttack(e.kind) {
			attacks++
		}
	}
	return from, to, attacks
}

// runWindow runs logcheck on one window, as its own process, and saves its report.
func runWindow(self, archive, logPath string, w auditWindow, iterations int) ledgerEntry {
	entry := ledgerEntry{auditWindow: w, Ran: time.Now().Format(stampFormat)}
	if w.skip != "" {
		entry.Skipped = w.skip
		return entry
	}
	if w.Attacks < auditMinAttacks {
		entry.Skipped = fmt.Sprintf("only %d attacks", w.Attacks)
		return entry
	}
	name := fmt.Sprintf("%s_%s_%s", strings.TrimSuffix(w.Log, ".txt"), w.Char, strings.NewReplacer("-", "", ":", "", " ", "_").Replace(w.From))
	entry.Report = filepath.Join(archive, "audit", "reports", name+".txt")
	flagsPath := filepath.Join(archive, "audit", "reports", name+".json")
	cmd := exec.Command(self, "-archive", archive, "-logs", logsDir, "-staged", stagedDir, "-log", logPath, "-from", w.From, "-to", w.To,
		"-char", w.Char, "-iters", fmt.Sprint(iterations), "-flags-out", flagsPath)
	out, err := cmd.CombinedOutput()
	if writeErr := os.WriteFile(entry.Report, out, 0o644); writeErr != nil && err == nil {
		err = writeErr
	}
	if err != nil {
		entry.Error = fmt.Sprintf("%v: %s", err, lastLine(out))
		return entry
	}
	var result runResult
	data, err := os.ReadFile(flagsPath)
	if err == nil {
		err = json.Unmarshal(data, &result)
	}
	if err != nil {
		entry.Error = err.Error()
		return entry
	}
	os.Remove(flagsPath)
	entry.Export, entry.Findings = result.Export, result.Findings
	return entry
}

func lastLine(out []byte) string {
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	return lines[len(lines)-1]
}

// knownFlag is a flag we've looked into, from tools/logcheck/known.json. The digest marks it,
// so a new run shows what still needs a look.
type knownFlag struct {
	Kind    string `json:"kind"`
	Ability string `json:"ability,omitempty"`
	// Levels limits it to these mob levels. Empty is every level.
	Levels []int `json:"levels,omitempty"`
	// Why says what we found, and where it's tracked (a Need to Verify item in notes.md, a
	// sim fix, or a known limit of logcheck).
	Why string `json:"why"`
}

func readKnown() ([]knownFlag, error) {
	data, err := os.ReadFile(filepath.Join(repoRoot, "tools/logcheck/known.json"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var known []knownFlag
	if err := json.Unmarshal(data, &known); err != nil {
		return nil, fmt.Errorf("tools/logcheck/known.json: %w", err)
	}
	return known, nil
}

func knownWhy(known []knownFlag, f finding) (string, bool) {
	for _, k := range known {
		if k.Kind == f.Kind && k.Ability == f.Ability && (len(k.Levels) == 0 || slices.Contains(k.Levels, f.Level)) {
			return k.Why, true
		}
	}
	return "", false
}

// tainted says whether the character changed in the window in a way the sim can't follow. Its
// other flags may only show that, so the counts across the ledger leave them out.
func tainted(entry ledgerEntry) bool {
	return slices.ContainsFunc(entry.Findings, func(f finding) bool { return f.Kind == "change" })
}

// printDigest prints what this audit ran and found, and how often each flag came back across
// the whole ledger.
func printDigest(w io.Writer, earlier, now []ledgerEntry, waiting []string) error {
	known, err := readKnown()
	if err != nil {
		return err
	}
	// The newest run of each window counts, so a -redo replaces the older ones.
	latest := map[string]ledgerEntry{}
	var order []string
	for _, entry := range append(slices.Clone(earlier), now...) {
		if _, ok := latest[entry.key()]; !ok {
			order = append(order, entry.key())
		}
		latest[entry.key()] = entry
	}
	type seen struct {
		windows int
		last    string
	}
	before := map[string]bool{}
	for _, entry := range earlier {
		for _, f := range entry.Findings {
			before[f.Kind+" "+f.Ability] = true
		}
	}
	counts := map[string]*seen{}
	var countOrder []string
	ran, left := 0, 0
	for _, key := range order {
		entry := latest[key]
		if entry.Report == "" || entry.Error != "" {
			continue
		}
		if tainted(entry) {
			left++
			continue
		}
		ran++
		inWindow := map[string]bool{}
		for _, f := range entry.Findings {
			k := f.Kind + " " + f.Ability
			if inWindow[k] {
				continue
			}
			inWindow[k] = true
			if counts[k] == nil {
				counts[k] = &seen{}
				countOrder = append(countOrder, k)
			}
			counts[k].windows++
			counts[k].last = entry.Log + " " + entry.From
		}
	}

	if len(now) == 0 {
		fmt.Fprintln(w, "No new windows to check.")
	}
	for _, entry := range now {
		fmt.Fprintf(w, "\n%s  %s  %s to %s  (%d attacks, ends at %s)\n", entry.Log, entry.who(), entry.From, entry.To[11:], entry.Attacks, entry.Ends)
		switch {
		case entry.Skipped != "":
			fmt.Fprintf(w, "  skipped: %s\n", entry.Skipped)
			continue
		case entry.Error != "":
			fmt.Fprintf(w, "  ERROR: %s\n  report: %s\n", entry.Error, entry.Report)
			continue
		}
		fmt.Fprintf(w, "  export: %s\n  report: %s\n", entry.Export, entry.Report)
		if len(entry.Findings) == 0 {
			fmt.Fprintln(w, "  nothing flagged")
		}
		if tainted(entry) {
			fmt.Fprintln(w, "  the character changed in the window, so the other flags may only show that")
		}
		for _, f := range entry.Findings {
			mark := "      "
			if _, ok := knownWhy(known, f); ok {
				mark = "known "
			} else if !before[f.Kind+" "+f.Ability] {
				mark = "NEW   "
			}
			fmt.Fprintf(w, "  %s%s\n", mark, f.String())
		}
	}
	if len(waiting) > 0 {
		fmt.Fprintln(w, "\nWaiting:")
		for _, line := range waiting {
			fmt.Fprintln(w, "  "+line)
		}
	}
	if len(countOrder) > 0 {
		slices.SortStableFunc(countOrder, func(a, b string) int { return counts[b].windows - counts[a].windows })
		fmt.Fprintf(w, "\nFlags across the ledger, by how many of its %d windows had them", ran)
		if left > 0 {
			fmt.Fprintf(w, " (%d more windows left out, where the character changed)", left)
		}
		fmt.Fprintln(w, ":")
		for _, k := range countOrder {
			kind, ability, _ := strings.Cut(k, " ")
			what := kind
			if ability != "" {
				what = ability + ": " + kind
			}
			// A known flag can be limited to some levels, so the table only says when it's
			// known on every level.
			note := ""
			if why, ok := knownWhy(known, finding{Kind: kind, Ability: ability}); ok {
				note = "  known: " + why
			}
			fmt.Fprintf(w, "  %3d  %s (last %s)%s\n", counts[k].windows, what, counts[k].last, note)
		}
	}
	return nil
}
