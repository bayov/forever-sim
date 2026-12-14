package tankscore

import (
	"strings"
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
)

// A tank whose run replayed no healing has no score: Score stops rather than give threat alone.
func TestScoreWithoutHealingStops(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil || !strings.Contains(r.(string), "no healing replay") {
			t.Errorf("Score of a run with no SurviveHps gave no error (recovered %v)", r)
		}
	}()
	m := &proto.UnitMetrics{TankScore: &proto.TankScore{SafeDpsEach: []float64{900, 1000}, SafeDps: &proto.DistributionMetrics{Avg: 950}}}
	Default(1).Score(m, 2)
}
