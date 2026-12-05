package core

import "testing"

// TestForeverBestLearnedRank checks that Forever's Trueshot Aura and Hunter's Mark use the
// strongest rank learned by a level, not the highest (standards 8a: players cast any rank they
// know). Blizzard 2026-12-04 class tuning (t/2438971), live Dec 4: Trueshot Aura 90 at max rank
// (was 100) and Hunter's Mark 90 (was 143), lower ranks in proportion: 18 / 32 / 45 / 68 / 90 and
// 16 / 37 / 62 / 90, so the top ranks are cast.
func TestForeverBestLearnedRank(t *testing.T) {
	for _, c := range []struct {
		name   string
		levels []int
		values []float64
		level  int32
		want   float64
	}{
		{"Trueshot Aura", foreverTrueshotAuraLevel[:], foreverTrueshotAuraRAP[:], 24, 0},
		{"Trueshot Aura", foreverTrueshotAuraLevel[:], foreverTrueshotAuraRAP[:], 25, 18},
		{"Trueshot Aura", foreverTrueshotAuraLevel[:], foreverTrueshotAuraRAP[:], 32, 32},
		{"Trueshot Aura", foreverTrueshotAuraLevel[:], foreverTrueshotAuraRAP[:], 45, 45},
		{"Trueshot Aura", foreverTrueshotAuraLevel[:], foreverTrueshotAuraRAP[:], 50, 68},
		{"Trueshot Aura", foreverTrueshotAuraLevel[:], foreverTrueshotAuraRAP[:], 59, 68},
		{"Trueshot Aura", foreverTrueshotAuraLevel[:], foreverTrueshotAuraRAP[:], 60, 90},
		{"Hunter's Mark", foreverHuntersMarkLevel[:], foreverHuntersMark[:], 6, 16},
		{"Hunter's Mark", foreverHuntersMarkLevel[:], foreverHuntersMark[:], 30, 37},
		{"Hunter's Mark", foreverHuntersMarkLevel[:], foreverHuntersMark[:], 40, 62},
		{"Hunter's Mark", foreverHuntersMarkLevel[:], foreverHuntersMark[:], 57, 62},
		{"Hunter's Mark", foreverHuntersMarkLevel[:], foreverHuntersMark[:], 60, 90},
	} {
		if got := bestLearnedRank(c.level, c.levels, c.values); got != c.want {
			t.Errorf("%s at level %d: %.0f, want %.0f", c.name, c.level, got, c.want)
		}
	}
}
