package tankscore

import (
	"path/filepath"
	"testing"
)

// Every boss of a set of encounter files has a seed window of its own (BossSeed), so the bosses run
// different iterations, and the windows of two user seeds and two bosses don't overlap.
func TestBossSlotsDistinct(t *testing.T) {
	for _, dir := range []string{"../encounters", "../encounters/classic", "../encounters/classic/sod"} {
		paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
		if err != nil || len(paths) == 0 {
			t.Fatalf("%s: no encounter files (%v)", dir, err)
		}
		slot := map[int64]string{}
		for _, p := range paths {
			enc, err := LoadEncounter(p)
			if err != nil {
				t.Fatal(err)
			}
			if enc.Name == "" {
				t.Errorf("%s has no name to pick its seed by", p)
				continue
			}
			s := BossSlot(enc.Name)
			if other, ok := slot[s]; ok && other != enc.Name {
				t.Errorf("%s: %s and %s share seed slot %d; rename one or change BossSlot", dir, other, enc.Name, s)
			}
			slot[s] = enc.Name
		}
	}
	if BossSeed(1, "") != Seed(1) {
		t.Errorf("no boss: BossSeed(1, \"\") = %d, want Seed(1)", BossSeed(1, ""))
	}
	// The last slot's window ends before the next user seed's first.
	if Seed(1)+(BossSlots-1)*BossStride+BossStride > Seed(2) {
		t.Errorf("seed 1's last boss window runs into seed 2's")
	}
}
