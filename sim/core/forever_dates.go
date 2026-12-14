package core

import "os"

// Forever's changes that Blizzard announced for a later day. Each one is on from its day, and the
// sim plays every change we know of unless FOREVER_DATE (report_switches.go) names an earlier day.
// So a sim run today already has tomorrow's announced changes, which is what the user plays on
// once they go live, and FOREVER_DATE=2026-12-14 gives the game as it was before them.
//
// A change keeps its switch until nobody needs the old numbers. Then the switch goes and the new
// value stays.

// ForeverDec15Tuning is the class tuning announced 2026-12-12 for the maintenance of 2026-12-15
// (Blizzard's post t/2447984 lists only Warrior; the Priest lines are from foreverchanges.pro's
// list of that update, which gives no numbers beyond the ones we use):
//
//   - Penance's base healing doubles (sim/priest/penance.go).
//   - Soul Warding takes 60% off Power Word: Shield's mana cost, was 15% (healing_talents.go).
//   - Power Infusion always applies to the Priest too, and Power Word: Shield benefits from it
//     (PowerInfusionAura). Our Priest casts it only on itself, so only the shield part changes
//     anything here.
const ForeverDec15Tuning = "2026-12-15"

// ForeverChangeLive is whether a Forever change announced for day (YYYY-MM-DD) is in the game the
// sim plays.
func ForeverChangeLive(day string) bool {
	d := reportSwitches.foreverDate
	return d == "" || d >= day
}

// ForeverDateForTest reloads the report switches with FOREVER_DATE set to day (empty for every
// change). Tests only.
func ForeverDateForTest(day string) {
	if day == "" {
		os.Unsetenv("FOREVER_DATE")
	} else {
		os.Setenv("FOREVER_DATE", day)
	}
	ReloadReportSwitches()
}
