package core

import (
	"sort"
	"testing"
)

// The logs' stretches and gaps come back at their 10th, 50th and 90th percentiles, a skewed spread
// staying skewed and a gap never under 0 (registerSwapStretches).
func TestSwapLengthPercentiles(t *testing.T) {
	sim := &Simulation{rand: NewSplitMix(7)}
	for _, q := range [][]float64{{6, 11.3, 23.6}, {0.2, 6, 43.1}, {0, 7.6, 20.9}} {
		const n = 20000
		xs := make([]float64, n)
		for i := range xs {
			xs[i] = swapLength(sim, "Tank Swap Gap", q)
			if xs[i] < 0 {
				t.Fatalf("%v: drew %g", q, xs[i])
			}
		}
		sort.Float64s(xs)
		for k, at := range []int{n / 10, n / 2, 9 * n / 10} {
			if got := xs[at]; got < q[k]-0.05*q[2] || got > q[k]+0.05*q[2] {
				t.Errorf("%v: percentile %d is %.2f, want %g", q, k, got, q[k])
			}
		}
	}
}
