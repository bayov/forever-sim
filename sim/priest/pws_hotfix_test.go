package priest

import (
	"math"
	"testing"
)

// TestPowerWordShieldDec11Hotfix: Blizzard's hotfix of 2026-12-11 (t/2403040 post 24; wago.tools
// hotfix push 114738) raises the base absorb of ranks 1-6 by 30%, rank 7 by 20%, rank 8 by 15% and
// rank 9 by 7%, and leaves rank 10. Client 1.60.1.71427's base points are the old ones.
func TestPowerWordShieldDec11Hotfix(t *testing.T) {
	client := []float64{0, 44, 86, 154, 226, 291, 368, 470, 591, 749, 928}
	raise := []float64{0, .30, .30, .30, .30, .30, .30, .20, .15, .07, 0}
	hotfix := []float64{0, 57, 112, 200, 294, 378, 478, 564, 680, 801, 928}
	for rank := 1; rank < len(PowerWordShieldRanks); rank++ {
		got := PowerWordShieldRanks[rank].base
		if got != hotfix[rank] {
			t.Errorf("rank %d absorbs %.0f at base, want the hotfix's %.0f", rank, got, hotfix[rank])
		}
		// The hotfix's base points are the client's raised by the stated share, rounded.
		if want := math.Round(client[rank] * (1 + raise[rank])); math.Abs(got-want) > 1 {
			t.Errorf("rank %d: %.0f is not %.0f%% over the client's %.0f (%.0f)", rank, got, 100*raise[rank], client[rank], want)
		}
	}
}
