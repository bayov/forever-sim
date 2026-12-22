package tankscore

import (
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
)

// The survival replay's emergency buttons (core/tank_score_reactive.go) on the presets: a button
// the replay presses is never cast in the live run (without one, a preset with a timer line casts it there),
// so the live run (threat, damage taken) is the same whether the replay presses it at 50% health or
// never (a threshold no living tank is under), and pressing it never needs more healing. MakeTank
// keeps the request's buttons.
func TestEmergencyButtonsInReplay(t *testing.T) {
	for _, c := range []struct {
		path    string
		spellID int32
		set     func(s *proto.TankScoring, below float64)
		race    proto.Race // a race row in place of the preset's race (Stoneform: a Dwarf's)
	}{
		{"../tankbench/req/warrior_protection_balanced.json", 871, func(s *proto.TankScoring, below float64) { s.ShieldWallBelow = below }, 0},
		{"../tankbench/req/druid_bear_balanced.json", 22812, func(s *proto.TankScoring, below float64) { s.BarkskinBelow = below }, 0},
		{"../tankbench/req/paladin_protection_balanced.json", 1311015, func(s *proto.TankScoring, below float64) { s.TemplarsBulwarkBelow = below }, 0},
		{"../tankbench/req/shaman_warden_balanced.json", 20594, func(s *proto.TankScoring, below float64) { s.StoneformBelow = below }, proto.Race_RaceDwarf},
	} {
		var threat, needed [3]float64
		for i, below := range []float64{1e-12, 0.5, 0} {
			rsr := scoredRequest(t, c.path, 600)
			tank := rsr.Raid.Parties[0].Players[0]
			if c.race != 0 {
				tank.Race = c.race
			}
			// A preset that has the button (the request's tankScoring) has no timer line for it.
			timer := false
			for _, item := range tank.Rotation.GetPriorityList() {
				if item.GetAction().GetCastSpell().GetSpellId().GetSpellId() == c.spellID {
					timer = true
				}
			}
			own := &proto.TankScoring{}
			c.set(own, below)
			tank.TankScoring = own
			MakeTank(rsr, tank.HealingModel, &proto.TankScoring{DpsStart: 2})
			if tank.TankScoring.DpsStart != 2 {
				t.Fatalf("%s: MakeTank lost the bench's scoring", c.path)
			}
			m := runScored(t, rsr)
			casts := int32(0)
			for _, action := range m.Actions {
				if action.Id.GetSpellId() == c.spellID {
					for _, target := range action.Targets {
						casts += target.Casts
					}
				}
			}
			// Without the button, a preset's rotation with a timer line casts it on its timer.
			if below > 0 && casts != 0 || below == 0 && timer && casts == 0 {
				t.Errorf("%s: below %v, the live run cast %d %d times", c.path, below, c.spellID, casts)
			}
			threat[i] = m.Threat.Avg
			for _, v := range m.TankScore.SurviveHps {
				needed[i] += v
			}
		}
		if threat[0] != threat[1] {
			t.Errorf("%s: the live run's threat moved with the replay's threshold: %v, %v", c.path, threat[0], threat[1])
		}
		if !(needed[1] < needed[0]) {
			t.Errorf("%s: pressing the button at 50%% health didn't lower the healing the fights need: %v, %v", c.path, needed[1], needed[0])
		}
		t.Logf("%s: the fights' least HPS summed %.0f without the button, %.0f with it", c.path, needed[0], needed[1])
	}
}
