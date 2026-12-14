package tankscore

import (
	"regexp"
	"strconv"
	"testing"

	"github.com/wowsims/classic/sim/core"
)

// A shapeshift moves the bear's max health and keeps its health share (core.KeepHealthShare) without
// a tank score replay event, so the replay's health would miss the change. That holds only while a
// bear stays in its form from the prepull to the end: this guards it for the three presets.
func TestBearKeepsItsForm(t *testing.T) {
	form := regexp.MustCompile(`^\[([\d.-]+)\] \[ \(#1\)\] Aura (gained|faded): \{SpellID: (9634|5487|768|783|1066|24858)\}`)
	end := regexp.MustCompile(`^\[([\d.]+)\]`)
	for _, preset := range []string{"max_threat", "balanced", "max_survival"} {
		rsr := scoredRequest(t, "../tankbench/req/druid_bear_"+preset+".json", 800)
		enc, err := LoadEncounter("../encounters/gharalis.json")
		if err != nil {
			t.Fatal(err)
		}
		UseEncounter(rsr, enc)
		MakeTank(rsr, rsr.Raid.Parties[0].Players[0].HealingModel, rsr.Raid.Parties[0].Players[0].TankScoring)
		rsr.SimOptions.Iterations = 1
		rsr.SimOptions.Debug = true
		res := core.RunRaidSim(rsr)
		if res.Error != nil {
			t.Fatal(res.Error.Message)
		}
		lines := regexp.MustCompile("\n").Split(res.Logs, -1)
		last := 0.0
		for _, l := range lines {
			if m := end.FindStringSubmatch(l); m != nil {
				last, _ = strconv.ParseFloat(m[1], 64)
			}
		}
		for _, l := range lines {
			if m := form.FindStringSubmatch(l); m != nil {
				if at, _ := strconv.ParseFloat(m[1], 64); at > 0 && at < last-0.01 {
					t.Errorf("%s: a form change in the fight, which the tank score's replay doesn't record: %s", preset, l)
				}
			}
		}
	}
}
