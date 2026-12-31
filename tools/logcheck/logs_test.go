package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// TestLogSources: we read the archive's .xz logs through xz and the staged plain ones as they
// are. A staged copy wins over the archive's copy of the same log, and when archive.sh drops a
// staged copy after we listed it, we read the archive's copy instead.
func TestLogSources(t *testing.T) {
	if _, err := exec.LookPath("xz"); err != nil {
		t.Skip("no xz")
	}
	stamp := func(sec int) string {
		return time.Date(2026, 12, 2, 18, 0, sec, 0, time.UTC).Format("1/2/2006 15:04:05.0000")
	}
	line := func(sec int, guid string) string {
		return stamp(sec) + `  SPELL_CAST_SUCCESS,` + guid + `,"Bayov-Realm-",0x511,0x0,0000000000000000,nil,0x80000000,0x80000000,403,"Lightning Bolt",0x8` + "\n"
	}
	root := t.TempDir()
	oldLogs, oldStaged := logsDir, stagedDir
	logsDir, stagedDir = filepath.Join(root, "wcl"), filepath.Join(root, "staged")
	defer func() { logsDir, stagedDir = oldLogs, oldStaged }()

	write := func(path, text string) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	archive := func(path, text string) {
		write(path, text)
		if out, err := exec.Command("xz", path).CombinedOutput(); err != nil {
			t.Fatalf("xz: %v: %s", err, out)
		}
	}
	short := line(0, "Player-1-A")
	full := short + line(5, "Player-1-A")
	archive(filepath.Join(logsDir, "forever", "WoWCombatLog-120226_180000.txt"), short)
	write(filepath.Join(stagedDir, "forever", "WoWCombatLog-120226_180000.txt"), full)
	archive(filepath.Join(logsDir, "forever", "WoWCombatLog-120126_100000.txt"), line(1, "Player-1-B"))
	archive(filepath.Join(logsDir, "classic_beta", "WoWCombatLog-101026_100000.txt"), line(2, "Player-1-C"))
	archive(filepath.Join(logsDir, "anniversary", "WoWCombatLog-082726_175202.txt"), line(3, "Player-1-D"))

	logs := flavorLogs("_forever_")
	if len(logs) != 2 || filepath.Dir(logs[1]) != filepath.Join(stagedDir, "forever") || logName(logs[0]) != "WoWCombatLog-120126_100000.txt" {
		t.Fatalf("forever logs %v, want the archived 120126 and the staged 120226", logs)
	}
	if all := allArchivedLogs(); len(all) != 3 {
		t.Errorf("all logs %v, want the beta's and forever's, not anniversary's", all)
	}
	if got := newestLog(allArchivedLogs()); got != logs[1] {
		t.Errorf("newest log %s, want %s", got, logs[1])
	}

	events, err := loadLog(logs[0])
	if err != nil || len(events) != 1 || events[0].srcGUID != "Player-1-B" {
		t.Fatalf("archived log: %d events, %v", len(events), err)
	}
	if size, err := rawSize(logs[0]); err != nil || size != int64(len(line(1, "Player-1-B"))) {
		t.Errorf("archived raw size %d, %v", size, err)
	}
	if events, err := loadLog(logs[1]); err != nil || len(events) != 2 {
		t.Fatalf("staged log: %d events, %v, want 2", len(events), err)
	}

	// archive.sh drops the staged copy once the archive has the log in full.
	archive(filepath.Join(root, "full", "WoWCombatLog-120226_180000.txt"), full)
	if err := os.Rename(filepath.Join(root, "full", "WoWCombatLog-120226_180000.txt.xz"), filepath.Join(logsDir, "forever", "WoWCombatLog-120226_180000.txt.xz")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(logs[1]); err != nil {
		t.Fatal(err)
	}
	if events, err := loadLog(logs[1]); err != nil || len(events) != 2 {
		t.Errorf("dropped staged log: %d events, %v, want the archive's 2", len(events), err)
	}
	if size, err := rawSize(logs[1]); err != nil || size != int64(len(full)) {
		t.Errorf("dropped staged raw size %d, %v, want %d", size, err, len(full))
	}

	logsDir = ""
	if logs := allArchivedLogs(); len(logs) != 0 {
		t.Errorf("-logs '' still reads %v", logs)
	}
}
