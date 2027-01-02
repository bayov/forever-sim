package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestLevel60RaidDamage checks every copy of the raid damage a DPS takes in a level 60 raid fight
// against the presets' own, LEVEL_60_RAID_DAMAGE in ui/core/preset_utils.tsx: this tool's, every
// request the DPS Report and the tank and healing benches sim, and the report's text about it.
func TestLevel60RaidDamage(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	source, err := os.ReadFile(filepath.Join(root, "ui", "core", "preset_utils.tsx"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`LEVEL_60_RAID_DAMAGE = \{ raidDamageHitsPerMinute: ([\d.]+), raidDamagePerHit: ([\d.]+) \}`).FindSubmatch(source)
	if m == nil {
		t.Fatal("no LEVEL_60_RAID_DAMAGE in ui/core/preset_utils.tsx")
	}
	hits, _ := strconv.ParseFloat(string(m[1]), 64)
	damage, _ := strconv.ParseFloat(string(m[2]), 64)
	if level60RaidDamageHitsPerMinute != hits || level60RaidDamagePerHit != damage {
		t.Errorf("mksettings has %d hits a minute of %d, the presets %g of %g",
			level60RaidDamageHitsPerMinute, level60RaidDamagePerHit, hits, damage)
	}

	checked := 0
	for _, pattern := range []string{"tools/dps_report/req/*.json", "tools/dps_report/req/races/*.json", "tools/tankbench/req/*.json", "tools/healbench/req/*.json"} {
		paths, _ := filepath.Glob(filepath.Join(root, filepath.FromSlash(pattern)))
		for _, path := range paths {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var request struct {
				Encounter struct {
					Hits   *float64 `json:"raidDamageHitsPerMinute"`
					Damage *float64 `json:"raidDamagePerHit"`
				} `json:"encounter"`
			}
			if strings.HasSuffix(path, ".meta.json") || json.Unmarshal(data, &request) != nil || request.Encounter.Hits == nil {
				continue // a meta file, or a race's own rotation with no encounter
			}
			checked++
			if e := request.Encounter; e.Damage == nil || *e.Hits != hits || *e.Damage != damage {
				t.Errorf("%s: its raid damage isn't the presets' %g hits a minute of %g", path, hits, damage)
			}
		}
	}
	if checked < 50 {
		t.Errorf("checked %d requests, want the DPS Report's and the benches'", checked)
	}

	text, err := os.ReadFile(filepath.Join(root, "tools", "dps_report", "assumptions_def.py"))
	if err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("%g hits a minute of %g damage", hits, damage); !strings.Contains(string(text), want) {
		t.Errorf("assumptions_def.py's raid_hits doesn't say %q", want)
	}
}
