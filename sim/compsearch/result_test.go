package compsearch

import (
	"os"
	"path/filepath"
	"testing"
)

// The report's next build has its assumption DPS in dps170 instead of dps180. A wrong column would
// only leave the shifts out, so nothing else would tell us.
func TestAssumptionShiftsReadTheReportsFightLength(t *testing.T) {
	root := t.TempDir()
	data := filepath.Join(root, "ui", "dps_report", "data")
	if err := os.MkdirAll(data, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"builds.json": `[{"id": "a", "fightSecs": 170}]`,
		"assumption_dps.json": `[{"build": "a", "combo": "", "kind": "base", "dps170": 100, "dps300": 90},
			{"build": "a", "combo": "k=low", "kind": "single", "dps170": 104, "dps300": 91}]`,
	} {
		if err := os.WriteFile(filepath.Join(data, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := loadAssumptionShifts(root)["a"]["k=low"]; got != 4 {
		t.Errorf("shift = %v, want 4", got)
	}
	// the published report, at whatever length it was simmed
	if got := loadAssumptionShifts(filepath.Join("..", "..")); len(got) == 0 {
		t.Error("the published report gives no shifts")
	}
}
