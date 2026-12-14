package tankscore

import (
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
			case strings.HasSuffix(line, "[Target 1] Melees nobody"):
				gap = true
			case swing.MatchString(line), strings.Contains(line, "[Target 1] Turns to"):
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
