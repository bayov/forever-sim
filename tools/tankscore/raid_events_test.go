package tankscore

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/wowsims/classic/sim/core"
)

// encounterLog sims one fight of the Balanced warrior on an encounter file, with the debug log.
func encounterLog(t *testing.T, file string, seed int64) string {
	t.Helper()
	rsr := scoredRequest(t, "../tankbench/req/warrior_protection_balanced.json", 800)
	enc, err := LoadEncounter(file)
	if err != nil {
		t.Fatal(err)
	}
	UseEncounter(rsr, enc)
	MakeTank(rsr, rsr.Raid.Parties[0].Players[0].HealingModel, rsr.Raid.Parties[0].Players[0].TankScoring)
	rsr.SimOptions.Iterations = 1
	rsr.SimOptions.Debug = true
	rsr.SimOptions.RandomSeed = seed
	res := core.RunRaidSim(rsr)
	if res.Error != nil {
		t.Fatal(res.Error.Message)
	}
	return res.Logs
}

// Vicious Bite's bleed (dotMinDamage) follows a bite that lands, blocked or not, and never a
// dodged, parried or missed one, as in the logs.
func TestDotOnLandedHit(t *testing.T) {
	bite := regexp.MustCompile(`^\[[\d.]+\] \[Target 1\] \[ \(#1\)\] \{SpellID: 1263129\} (\w+)`)
	bleed := regexp.MustCompile(`^\[[\d.]+\] \[ \(#1\)\] Aura gained: \{SpellID: 1263129, Tag: 1\}`)
	landed, avoided, bleeds := 0, 0, 0
	for seed := int64(1); seed <= 6; seed++ {
		for _, line := range strings.Split(encounterLog(t, "../encounters/gharalis.json", seed), "\n") {
			if m := bite.FindStringSubmatch(line); m != nil && m[1] != "tick" && !strings.Contains(line, "[DEBUG]") {
				switch m[1] {
				case "Dodge", "Parry", "Miss":
					avoided++
				default:
					landed++
				}
			}
			if bleed.MatchString(line) {
				bleeds++
			}
		}
	}
	if avoided == 0 || landed == 0 || bleeds != landed {
		t.Errorf("bites landed %d, avoided %d, bleeds %d: want a bleed for each landed bite only", landed, avoided, bleeds)
	}
}

// Shrouding Bolt (inGaps, stackMultiplier) lands while Kathris melees nobody, and grows with each
// landed bolt on the same tank.
func TestInGapsAndStacks(t *testing.T) {
	cast := regexp.MustCompile(`^\[([\d.]+)\] \[Target 1\] \[ \(#1\)\] \{SpellID: 1269404\} \[DEBUG\].*BaseDamage:([\d.]+)`)
	swing := regexp.MustCompile(`^\[[\d.]+\] \[Target 1\] \[[^\]]+\] \{OtherID: 7`)
	inGap, top := 0, 0.0
	for seed := int64(1); seed <= 6; seed++ {
		gap := false
		for _, line := range strings.Split(encounterLog(t, "../encounters/kathris.json", seed), "\n") {
			switch {
			case strings.Contains(line, "[Target 1] Melees nobody"):
				gap = true
			case swing.MatchString(line), strings.Contains(line, "[Target 1] Turns to"), strings.Contains(line, "[Target 1] Melees "):
				gap = false
			}
			if m := cast.FindStringSubmatch(line); m != nil {
				if gap {
					inGap++
				}
				d, _ := strconv.ParseFloat(m[2], 64)
				top = max(top, d)
			}
		}
	}
	if inGap == 0 {
		t.Error("no Shrouding Bolt landed in a gap")
	}
	if top <= 6790*1.05 {
		t.Errorf("the biggest bolt rolled %.0f, want past its roll's 6,790 by a stack", top)
	}
}

// Gharalis's tank hands him over at once when a hit leaves it under tankSwaps.handoffBelow of its
// health (the health the logs' healing keeps it at), and Kathris's bolts in a gap go to the tank
// with fewer of their stacks, so both tanks take them.
func TestHandoffAndFewestStacks(t *testing.T) {
	enc, err := LoadEncounter("../encounters/gharalis.json")
	if err != nil {
		t.Fatal(err)
	}
	if enc.TankSwaps.HandoffBelow <= 0 {
		t.Fatalf("gharalis.json has no handoffBelow")
	}
	// Since client 1.60.1.71619 cut his damage, a hit rarely leaves the bench's tank under the file's 0.1, so the
	// rule is tested on a copy with a higher threshold.
	const below = 0.5
	file := withHandoff(t, "../encounters/gharalis.json", below)
	hand := regexp.MustCompile(`\[Target 1\] Hands off \(.* at ([\d.]+) health\)`)
	handoffs := 0
	for seed := int64(1); seed <= 8; seed++ {
		for _, line := range strings.Split(encounterLog(t, file, seed), "\n") {
			if m := hand.FindStringSubmatch(line); m != nil {
				handoffs++
				if share, _ := strconv.ParseFloat(m[1], 64); share > below+0.005 {
					t.Errorf("handed off at %.2f health, over %.2f: %s", share, below, line)
				}
			}
		}
	}
	if handoffs == 0 {
		t.Errorf("no handoff in 8 Gharalis fights")
	}

	bolt := regexp.MustCompile(`^\[[\d.]+\] \[Target 1\] \[[^\]]*\((#\d)\)\] \{SpellID: 1269404\} \w+`)
	// A bolt on the virtual partner (sim/core/tank_swap_partner.go) is logged as dealt to it live.
	onPartner := regexp.MustCompile(`\[Target 1\] \{SpellID: 1269404\} on Swap tank: \w+`)
	on := map[string]int{}
	for seed := int64(1); seed <= 6; seed++ {
		for _, line := range strings.Split(encounterLog(t, "../encounters/kathris.json", seed), "\n") {
			if m := bolt.FindStringSubmatch(line); m != nil && !strings.Contains(line, "[DEBUG]") {
				on[m[1]]++
			} else if onPartner.MatchString(line) {
				on["#2"]++
			}
		}
	}
	if mt, other := on["#1"], on["#2"]; other == 0 || float64(mt)/float64(mt+other) > 0.65 {
		t.Errorf("Kathris's bolts: %d on the main tank, %d on the other; the fewest-stacks rule spreads them about evenly", mt, other)
	}
}

// withHandoff writes a copy of an encounter file with tankSwaps.handoffBelow set to below.
func withHandoff(t *testing.T, file string, below float64) string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var d map[string]any
	if err := json.Unmarshal(data, &d); err != nil {
		t.Fatal(err)
	}
	d["tankSwaps"].(map[string]any)["handoffBelow"] = below
	out, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), filepath.Base(file))
	if err := os.WriteFile(path, out, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}
