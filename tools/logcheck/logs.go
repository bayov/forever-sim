package main

// Where logcheck finds the combat logs.
//
// The archive is ~/wow-combat-logs (-logs). It holds every log our clients wrote, as
// <client>/WoWCombatLog-*.txt.xz, and the wow repo's /sync adds the new ones. But a /sync can
// be a week after we played, and the audit runs every day. So tools/combat_log/archive.sh
// also copies the game's logs that the archive lacks, or holds shorter, into
// ~/.cache/forever-sim/live-logs/<client>/ (-staged), and drops each copy once the archive
// holds that log in full. A staged copy is the newer one, so it wins over the archive's.
//
// We keep the staged copy on our own disk because a window reloads its whole log, and that
// is slow over the D: mount.

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// logsDir is the archive (-logs) and stagedDir the staged copies (-staged). An empty logsDir
// means we read no logs at all, which is what a tool wants when it only builds a player from a
// scratch history (tools/bis_page/bispage/gamegear.py).
var logsDir, stagedDir string

// logClients are the archive's client folders that hold Forever logs: the beta's and the
// release's.
var logClients = []string{"classic_beta", "forever"}

// clientOf turns a -flavor value into the archive's client folder. It takes the game folder's
// name too (_forever_), as we wrote it before the logs moved to the archive.
func clientOf(flavor string) string {
	return strings.Trim(flavor, "_")
}

// logName is a log's file name without the .xz of an archived one, so the ledger knows a log
// by one name, staged or archived.
func logName(path string) string {
	return strings.TrimSuffix(filepath.Base(path), ".xz")
}

// isArchived says whether path is a log in the archive, which holds only logs the game had
// stopped writing (or one it wrote more to later, which comes back as a staged copy).
func isArchived(path string) bool {
	return strings.HasSuffix(path, ".xz")
}

// clientLogs are one client's logs, archived and staged, in name order. A staged copy takes
// the place of the archive's copy of the same log.
func clientLogs(client string) []string {
	if logsDir == "" {
		return nil
	}
	byName := map[string]string{}
	archived, _ := filepath.Glob(filepath.Join(logsDir, client, "WoWCombatLog-*.txt.xz"))
	for _, path := range archived {
		byName[logName(path)] = path
	}
	if stagedDir != "" {
		staged, _ := filepath.Glob(filepath.Join(stagedDir, client, "WoWCombatLog-*.txt"))
		for _, path := range staged {
			byName[logName(path)] = path
		}
	}
	logs := slices.Collect(maps.Values(byName))
	slices.SortFunc(logs, func(a, b string) int { return strings.Compare(logName(a), logName(b)) })
	return logs
}

// allArchivedLogs are the logs of every Forever client.
func allArchivedLogs() []string {
	var logs []string
	for _, client := range logClients {
		logs = append(logs, clientLogs(client)...)
	}
	return logs
}

// flavorLogs are the logs of one client, or of every one when flavor is "".
func flavorLogs(flavor string) []string {
	if flavor == "" {
		return allArchivedLogs()
	}
	return clientLogs(clientOf(flavor))
}

// archivedCopy is where the archive keeps the log a staged copy is of. archive.sh drops a
// staged copy once the archive holds it in full, and it can do that between our listing the
// logs and reading one.
func archivedCopy(staged string) string {
	if logsDir == "" {
		return ""
	}
	return filepath.Join(logsDir, filepath.Base(filepath.Dir(staged)), filepath.Base(staged)+".xz")
}

// openLog opens a log to read: a staged copy as it is, an archived one through xz -dc (about
// a second for a 200 MB log).
func openLog(path string) (io.ReadCloser, error) {
	if !isArchived(path) {
		file, err := os.Open(path)
		if os.IsNotExist(err) {
			if old := archivedCopy(path); old != "" {
				if _, statErr := os.Stat(old); statErr == nil {
					return openLog(old)
				}
			}
		}
		return file, err
	}
	cmd := exec.Command("xz", "-dc", path)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("xz -dc %s: %w", path, err)
	}
	return &xzReader{out, cmd, &stderr, path}, nil
}

// xzReader is the output of xz -dc. Closing it before the end stops xz, and closing it at
// the end says whether xz read the whole file.
type xzReader struct {
	io.ReadCloser
	cmd    *exec.Cmd
	stderr *bytes.Buffer
	path   string
}

func (r *xzReader) Close() error {
	r.ReadCloser.Close()
	if err := r.cmd.Wait(); err != nil {
		return fmt.Errorf("xz -dc %s: %w: %s", r.path, err, strings.TrimSpace(r.stderr.String()))
	}
	return nil
}

var rawSizes sync.Map

// rawSize is the size of a log as the game wrote it: a staged copy's own size, or what an
// archived one decompresses to (xz keeps that in the file's index, so we don't decompress it).
func rawSize(path string) (int64, error) {
	if !isArchived(path) {
		info, err := os.Stat(path)
		if os.IsNotExist(err) {
			if old := archivedCopy(path); old != "" {
				return rawSize(old)
			}
		}
		if err != nil {
			return 0, err
		}
		return info.Size(), nil
	}
	if size, ok := rawSizes.Load(path); ok {
		return size.(int64), nil
	}
	out, err := exec.Command("xz", "--robot", "--list", path).Output()
	if err != nil {
		return 0, fmt.Errorf("xz --list %s: %w", path, err)
	}
	for _, line := range strings.Split(string(out), "\n") {
		if f := strings.Split(line, "\t"); len(f) > 4 && f[0] == "totals" {
			size, err := strconv.ParseInt(f[4], 10, 64)
			if err != nil {
				return 0, fmt.Errorf("xz --list %s: %w", path, err)
			}
			rawSizes.Store(path, size)
			return size, nil
		}
	}
	return 0, fmt.Errorf("xz --list %s: no totals line", path)
}

// logModTime is when the game last wrote the log. An archived log counts as long finished.
func logModTime(path string) time.Time {
	if isArchived(path) {
		return time.Time{}
	}
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}
	}
	return info.ModTime()
}

// logStarted is when the game started the log, from its name (WoWCombatLog-MMDDYY_HHMMSS),
// or zero for a name that has no time.
func logStarted(path string) time.Time {
	stamp := strings.TrimSuffix(strings.TrimPrefix(logName(path), "WoWCombatLog-"), ".txt")
	t, err := time.ParseInLocation("010206_150405", stamp, time.Local)
	if err != nil {
		return time.Time{}
	}
	return t
}

// runArchive runs tools/combat_log/archive.sh, which stages the game's logs that the archive
// doesn't hold in full yet and copies BayovCore's history. We go on without it when it fails,
// with the logs we already have.
func runArchive() {
	if logsDir == "" {
		return
	}
	cmd := exec.Command(filepath.Join(repoRoot, "tools/combat_log/archive.sh"))
	cmd.Env = append(os.Environ(), "WOW_COMBAT_LOGS="+logsDir, "STAGED_LOGS="+stagedDir)
	if out, err := cmd.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "archive.sh: %v: %s\n", err, strings.TrimSpace(string(out)))
	}
}
