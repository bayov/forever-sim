package hunter

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
)

// Under Forever each Volley tick deals the rank's base plus 0.03 x ranged attack power, both read when
// the channel starts, and Ranged Weapon Specialization doesn't reach it, as it doesn't reach Serpent
// Sting (user ruling 2026-12-23, Forever's Warcraft Logs: 11 hunters, 120 channels, 1,901 ticks fit
// within 0.6%, 10 of 11; 5/5 hunters read 0.996 to 1.000 without it). Classic rules keep 0.056 x spell
// power and the talent.
func TestVolleyTickDamage(t *testing.T) {
	for _, c := range []struct {
		ruleset    proto.Ruleset
		rapPerTick float64
		bonusCoef  float64
		rws        bool
	}{
		{proto.Ruleset_RulesetForever, 0.03, 0, false},
		{proto.Ruleset_RulesetClassic, 0, 0.056, true},
	} {
		player := &proto.Player{
			Class:              proto.Class_ClassHunter,
			Race:               proto.Race_RaceDwarf,
			Level:              60,
			Equipment:          core.GetGearSet("../../ui/hunter/gear_sets", "level60_phase1_synthetic_ranged").GearSet,
			TalentsString:      MarksmanshipTalents,
			Spec:               PlayerOptionsNoPet,
			Rotation:           &proto.APLRotation{},
			DistanceFromTarget: 20,
		}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{core.NewDefaultTarget()}},
			SimOptions: &proto.SimOptions{Ruleset: c.ruleset, RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()
		hunter := sim.Raid.Parties[0].Players[0].(HunterAgent).GetHunter()
		target := sim.GetTargetUnit(0)
		if hunter.Talents.RangedWeaponSpecialization != 5 || hunter.Volley.Rank != 3 {
			t.Fatalf("%v: Ranged Weapon Specialization %d, Volley rank %d, want 5 and 3", c.ruleset, hunter.Talents.RangedWeaponSpecialization, hunter.Volley.Rank)
		}

		rws := 1.05
		if !c.rws {
			rws = 1
		}
		if got, want := hunter.Volley.DamageMultiplier, hunter.barrageMultiplier()*rws; math.Abs(got-want) > 1e-9 {
			t.Errorf("%v: Volley's damage multiplier %.4f, want %.4f", c.ruleset, got, want)
		}
		if got := hunter.ArcaneShot.DamageMultiplier; got < 1.05-1e-9 {
			t.Errorf("%v: Arcane Shot's damage multiplier %.4f, want Ranged Weapon Specialization's 1.05 in it", c.ruleset, got)
		}

		dot := hunter.Volley.AOEDot()
		if dot.BonusCoefficient != c.bonusCoef {
			t.Errorf("%v: Volley's spell power coefficient %v, want %v", c.ruleset, dot.BonusCoefficient, c.bonusCoef)
		}
		hunter.Volley.Cost.Multiplier = 0
		hunter.SetGCDTimer(sim, sim.CurrentTime)
		if !hunter.Volley.Cast(sim, target) {
			t.Fatalf("%v: Volley not cast", c.ruleset)
		}
		rap := hunter.Volley.RangedAttackPower(target, false)
		want := (112 + c.rapPerTick*rap) * hunter.Volley.BaseDamageMultiplierAdditive
		if got := dot.SnapshotBaseDamage; math.Abs(got-want) > 1e-6 {
			t.Errorf("%v: Volley tick base %.3f at %.0f ranged attack power, want %.3f", c.ruleset, got, rap, want)
		}
		// The attack power is read at the start, as the base is: more of it mid-channel doesn't move the tick.
		hunter.AddStatDynamic(sim, stats.RangedAttackPower, 500)
		if got := dot.SnapshotBaseDamage; math.Abs(got-want) > 1e-6 {
			t.Errorf("%v: Volley tick base %.3f after +500 ranged attack power, want %.3f", c.ruleset, got, want)
		}
	}
}

// Below level 60 the hawk's fixed swing part scales with the creature auto attack dps of its level
// (user ruling 2026-12-23, our logs of Nov 6-9 at levels 19 to 35: 0.15 to 0.24 of it with no trend
// in level), and level 60's is the fit's own.
func TestHawkSwingByLevel(t *testing.T) {
	if creatureAutoAttackDpsByLevel[59] != creatureAutoAttackDps60 {
		t.Errorf("the table's level 60 creature dps %v, want pet.go's %v", creatureAutoAttackDpsByLevel[59], creatureAutoAttackDps60)
	}
	for i := 1; i < len(creatureAutoAttackDpsByLevel); i++ {
		if creatureAutoAttackDpsByLevel[i] <= creatureAutoAttackDpsByLevel[i-1] {
			t.Errorf("creature dps falls from level %d to %d", i, i+1)
		}
	}
	for _, c := range []struct {
		level int32
		dps   float64
	}{
		{60, 72.5435},
		{30, 29.6325},
		{25, 24.9942},
	} {
		want := 0.121 * 60.4529 * 2.5 / (1.15 * 1.02) * c.dps / 72.5435
		if got := hawkSwingAverageAt(c.level); math.Abs(got-want) > 1e-9 {
			t.Errorf("level %d hawk swing %.3f before attack power, want %.3f", c.level, got, want)
		}
	}
}
