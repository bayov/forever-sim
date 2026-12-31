// Package wagocache picks the client tables to read from the shared wago.tools cache,
// <root>/<version>/<Table>.csv. tools/sources/wago.py has the same rule in Python:
//
//   - only Forever's folders, 1.60.x and their +hf (hotfixes applied) copies, never Classic's
//     1.15.x or the hotfixes folder;
//   - the build the repo pins as current first (foreverClientBuild in
//     .agents/skills/dps-report/state.json), its +hf copy before the plain one;
//   - then, table by table, the newest build that has it.
package wagocache

import (
	"cmp"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

// Root is ~/.cache/wow-data/wago, or wago/ under $WOW_DATA_CACHE when that's set.
func Root() string {
	root := os.Getenv("WOW_DATA_CACHE")
	if root == "" {
		home, _ := os.UserHomeDir()
		root = filepath.Join(home, ".cache", "wow-data")
	}
	return filepath.Join(root, "wago")
}

var folder = regexp.MustCompile(`^1\.60\.\d+\.(\d+)(\+hf)?$`)

const stateFile = ".agents/skills/dps-report/state.json"

// Pinned is the client build the repo records as current, "" when we can't find it.
func Pinned() string {
	var roots []string
	// The source tree we were built from, then the folders above the working one.
	if _, file, _, ok := runtime.Caller(0); ok && filepath.IsAbs(file) {
		roots = append(roots, filepath.Join(filepath.Dir(file), "..", ".."))
	}
	if dir, err := os.Getwd(); err == nil {
		for {
			roots = append(roots, dir)
			if parent := filepath.Dir(dir); parent != dir {
				dir = parent
				continue
			}
			break
		}
	}
	for _, root := range roots {
		if data, err := os.ReadFile(filepath.Join(root, stateFile)); err == nil {
			return pinnedIn(data)
		}
	}
	return ""
}

func pinnedIn(data []byte) string {
	var state struct {
		ForeverClientBuild string `json:"foreverClientBuild"`
	}
	_ = json.Unmarshal(data, &state)
	return state.ForeverClientBuild
}

// Builds lists the Forever folders under root that have the table, best first.
func Builds(root, table, pinned string) []string {
	entries, _ := os.ReadDir(root)
	var builds []string
	for _, entry := range entries {
		if folder.MatchString(entry.Name()) {
			if _, err := os.Stat(filepath.Join(root, entry.Name(), table+".csv")); err == nil {
				builds = append(builds, entry.Name())
			}
		}
	}
	rank := func(build string) (int, int, string, int) {
		base, hotfixed := strings.CutSuffix(build, "+hf")
		current, hf := 0, 0
		if base == pinned {
			current = 1
		}
		if hotfixed {
			hf = 1
		}
		number, _ := strconv.Atoi(folder.FindStringSubmatch(build)[1])
		return current, number, base, hf
	}
	slices.SortFunc(builds, func(a, b string) int {
		ac, an, ab, ah := rank(a)
		bc, bn, bb, bh := rank(b)
		return cmp.Or(cmp.Compare(bc, ac), cmp.Compare(bn, an), cmp.Compare(bb, ab), cmp.Compare(bh, ah))
	})
	return builds
}

// Table is the table's CSV from the best folder under root, and that folder's build.
func Table(root, table string) (path, build string, ok bool) {
	builds := Builds(root, table, Pinned())
	if len(builds) == 0 {
		return "", "", false
	}
	return filepath.Join(root, builds[0], table+".csv"), builds[0], true
}
