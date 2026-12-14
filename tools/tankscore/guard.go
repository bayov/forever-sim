package tankscore

import "fmt"

// mustHaveHealing stops a tool scoring a tank whose run replayed no healing. Without the per-fight
// least healing it lives through (Survival: TankScore.SurviveHps, or SurviveScale on a boss with the
// logs' reactive rates), healing needed reads 0 and the score is
// threat alone, which looks like a real score (the tank score audit, 2026-12-14). The engine skips
// the replay when the request has no healing model with HPS (tankbench -hps 0, MakeTank with nil),
// or its encounter tracks health (the leveling sims): a setup mistake for a tank score, never a
// result.
func mustHaveHealing(survive []float64, iterations int32) {
	if iterations > 0 && len(survive) == 0 {
		panic(fmt.Sprintf("tankscore: the tank's %d fights have no healing replay (no SurviveHps or SurviveScale: no healing model "+
			"with HPS, or an encounter that tracks health), so healing needed would read 0 and the score be threat alone", iterations))
	}
}
