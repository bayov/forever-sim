package main

import (
	"github.com/wowsims/classic/sim/core/proto"
)

// Subtlety under Forever rules. It is the Backstab template with the Subtlety lines on:
// Ghostly Strike whenever Garrote has stopped ticking, so its 7 sec window lets Garrote go out
// without Stealth (the way the top Subtlety logs on Hyjal's Ancient of Decay play it, every one
// of 29 with a 95+ parse, December 2026), Hemorrhage before a Rupture (Forever's Hemorrhage
// makes the rogue's own Rupture and Garrote hit harder), Premeditation out of Stealth and
// Rupture at 5 points for Serrated Blades. The talent and knob searches decide which of them
// stay.
type rogueSub struct{}

func init() {
	templates["rogue_sub"] = rogueSub{}
}

func (rogueSub) Knobs() []Knob {
	return withDefaults(rogueBS{}.Knobs(), map[string]float64{
		"ghostly":        1,
		"ghostlyWait":    1,
		"ghostlyGarrote": 1,
		"ghostlyAmbush":  0,
		"hemoForRupture": 1,
		"ruptureCp":      5,
		"premedCp":       3,
		// No Adrenaline Rush or Blade Flurry in the build, see rogue_mut.go.
		"arSnd": 0,
		"bfSnd": 0,
		// Keep the energy for an Ambush while Vanish is ready (rotation audit 2026-10-12). The
		// fight does not open from Stealth (the user's ruling, a raid rogue rarely does), so
		// Stealth only comes from Vanish.
		"vanishPool": 1,
	})
}

func (rogueSub) Build(k Knobs) *proto.APLRotation {
	return rogueBS{}.Build(k)
}
