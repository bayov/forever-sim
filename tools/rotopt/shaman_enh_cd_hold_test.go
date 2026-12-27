package main

import (
	"regexp"
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
)

// stormstrikeCdHold puts its hold on every cast below the Stormstrike line, none above it, and
// stormstrikeCdHoldBolt 0 leaves the Maelstrom Weapon Lightning Bolt out.
func TestEnhStormstrikeCdHold(t *testing.T) {
	defer func(level int32, points int) { playerLevel, maxTalentPoints = level, points }(playerLevel, maxTalentPoints)
	playerLevel, maxTalentPoints = 60, 51
	build := func(knobs map[string]float64) []string {
		k := Knobs{}
		for _, knob := range (shamanEnh{}).Knobs() {
			k[knob.Name] = knob.Default
		}
		for name, v := range map[string]float64{"shock": 4, "airTotem": 2, "fireTotem": 2, "fireNova": 2, "stormstrikeWfHold": 1.5, "stormstrikeWfIdle": 0} {
			k[name] = v
		}
		for name, v := range knobs {
			k[name] = v
		}
		var lines []string
		for _, item := range (shamanEnh{}).Build(k).PriorityList {
			lines = append(lines, protojson.Format(item.Action))
		}
		return lines
	}
	holdRe := regexp.MustCompile(`"spellTimeToReady":\s*\{\s*"spellId":\s*\{\s*"spellId":\s*17364`)
	held := func(line string) bool { return holdRe.MatchString(line) }
	for _, bolt := range []float64{1, 0} {
		lines := build(map[string]float64{"stormstrikeCdHold": 0.2, "stormstrikeCdHoldBolt": bolt})
		below := false
		for i, line := range lines {
			cast := strings.Contains(line, `"castSpell"`)
			ss := cast && regexp.MustCompile(`"castSpell":\s*\{\s*"spellId":\s*\{\s*"spellId":\s*17364`).MatchString(line)
			bolted := strings.Contains(line, "15208") && strings.Contains(line, "408505")
			switch {
			case !below && held(line):
				t.Errorf("bolt %v: line %d above Stormstrike holds for it: %s", bolt, i, line)
			case below && cast && bolted && bolt == 0 && held(line):
				t.Errorf("bolt 0: the Maelstrom bolt holds: %s", line)
			case below && cast && !(bolted && bolt == 0) && !held(line):
				t.Errorf("bolt %v: line %d below Stormstrike doesn't hold: %s", bolt, i, line)
			}
			if ss {
				below = true
			}
		}
		if !below {
			t.Fatalf("no Stormstrike line in %v", lines)
		}
	}
	for _, line := range build(nil) {
		if held(line) {
			t.Errorf("stormstrikeCdHold 0 holds a line: %s", line)
		}
	}
}
