package mage

import (
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
)

// newLongMageSim is newMageSim with a fight long enough for thousands of casts.
func newLongMageSim(t *testing.T, talents string) (*core.Simulation, *Mage) {
	return newLongMageSimTargets(t, talents, 1)
}

func newLongMageSimTargets(t *testing.T, talents string, numTargets int) (*core.Simulation, *Mage) {
	targets := make([]*proto.Target, numTargets)
	for i := range targets {
		targets[i] = core.NewDefaultTarget()
	}
	player := &proto.Player{
		Race:          proto.Race_RaceGnome,
		Class:         proto.Class_ClassMage,
		Level:         60,
		TalentsString: talents,
		Equipment:     &proto.EquipmentSpec{},
		Spec:          &proto.Player_Mage{Mage: &proto.Mage{Options: &proto.Mage_Options{}}},
		Rotation:      &proto.APLRotation{},
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: 20000, Targets: targets},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	return sim, sim.Raid.Parties[0].Players[0].(*Mage)
}

func advanceMageSim(sim *core.Simulation, by time.Duration) {
	until := sim.CurrentTime + by
	sim.AddPendingAction(&core.PendingAction{NextActionAt: until, OnAction: func(*core.Simulation) {}})
	for sim.CurrentTime < until && !sim.Step() {
	}
}

// Arcane Concentration rolls its chance once per Arcane Missiles channel in all, split across the
// cast and every missile (Blizzard hotfixes of 2026-11-09), not the full chance on each missile.
func TestMageArcaneConcentrationSplitsAcrossMissiles(t *testing.T) {
	// Arcane Concentration 5.
	sim, mage := newLongMageSim(t, "000005")
	target := mage.CurrentTarget
	missiles := topRank(t, "Arcane Missiles", mage.ArcaneMissiles)
	missiles.Cost.Multiplier = 0

	const channels = 3000
	procced := 0
	for i := 0; i < channels; i++ {
		mage.ClearcastingAura.Deactivate(sim)
		mage.SetGCDTimer(sim, sim.CurrentTime)
		if !missiles.Cast(sim, target) {
			t.Fatalf("Arcane Missiles didn't cast (channel %d at %v)", i, sim.CurrentTime)
		}
		advanceMageSim(sim, 6*time.Second)
		if mage.ClearcastingAura.IsActive() {
			procced++
		}
	}
	// About 9.6% of channels (six rolls of 10%/6); the full 10% on each of five missiles was 41%.
	if rate := float64(procced) / channels; rate < 0.07 || rate > 0.125 {
		t.Errorf("Clearcasting after %.1f%% of Arcane Missiles channels, want about 9.6%%", 100*rate)
	}
}

// Flamestrike's burn doesn't use up Clearcasting (Blizzard hotfixes of 2026-11-09); only its cast does.
func TestMageFlamestrikeTicksKeepClearcasting(t *testing.T) {
	// Arcane Concentration 5.
	sim, mage := newMageSim(t, "000005")
	target := mage.CurrentTarget
	flamestrike := topRank(t, "Flamestrike", mage.Flamestrike)

	mage.SetGCDTimer(sim, sim.CurrentTime)
	if !flamestrike.Cast(sim, target) {
		t.Fatalf("Flamestrike didn't cast")
	}
	advanceMageSim(sim, 3500*time.Millisecond) // past the cast and into the burn
	mage.ClearcastingAura.Activate(sim)
	advanceMageSim(sim, 4*time.Second) // two more burn ticks
	if !mage.ClearcastingAura.IsActive() {
		t.Errorf("Flamestrike's burn used up Clearcasting")
	}
}

// A Blizzard cast rolls Arcane Concentration once, and its ticks never do (EV-0116).
func TestMageBlizzardRollsArcaneConcentrationOnce(t *testing.T) {
	// Arcane Concentration 5.
	sim, mage := newLongMageSim(t, "000005")
	target := mage.CurrentTarget
	blizzard := topRank(t, "Blizzard", mage.Blizzard)
	blizzard.Cost.Multiplier = 0

	const casts = 2000
	atCast, afterCast := 0, 0
	for i := 0; i < casts; i++ {
		mage.ClearcastingAura.Deactivate(sim)
		mage.SetGCDTimer(sim, sim.CurrentTime)
		if !blizzard.Cast(sim, target) {
			t.Fatalf("Blizzard didn't cast (cast %d at %v)", i, sim.CurrentTime)
		}
		if mage.ClearcastingAura.IsActive() {
			atCast++
			mage.ClearcastingAura.Deactivate(sim)
		}
		advanceMageSim(sim, 9*time.Second)
		if mage.ClearcastingAura.IsActive() {
			afterCast++
		}
	}
	if rate := float64(atCast) / casts; rate < 0.08 || rate > 0.12 {
		t.Errorf("Clearcasting at %.1f%% of Blizzard casts, want about 10%%", 100*rate)
	}
	if afterCast != 0 {
		t.Errorf("Blizzard's ticks gave Clearcasting %d times, want never", afterCast)
	}
}

// An area spell rolls Arcane Concentration once a cast however many enemies it hits, not once an
// enemy (user ruling 2026-12-25, Forever's logs: 14.6% on 1 target, 9.5% on 8 or more).
func TestMageArcaneExplosionRollsArcaneConcentrationOnce(t *testing.T) {
	// Arcane Concentration 5.
	sim, mage := newLongMageSimTargets(t, "000005", 8)
	explosion := topRank(t, "Arcane Explosion", mage.ArcaneExplosion)
	explosion.Cost.Multiplier = 0

	const casts = 3000
	procced := 0
	for i := 0; i < casts; i++ {
		mage.ClearcastingAura.Deactivate(sim)
		mage.SetGCDTimer(sim, sim.CurrentTime)
		if !explosion.Cast(sim, mage.CurrentTarget) {
			t.Fatalf("Arcane Explosion didn't cast (cast %d at %v)", i, sim.CurrentTime)
		}
		if mage.ClearcastingAura.IsActive() {
			procced++
		}
		advanceMageSim(sim, 1500*time.Millisecond) // past the 1 s internal cooldown
	}
	// About 10%; a roll on each of 8 targets was about 57%.
	if rate := float64(procced) / casts; rate < 0.07 || rate > 0.12 {
		t.Errorf("Clearcasting after %.1f%% of Arcane Explosions on 8 targets, want about 10%%", 100*rate)
	}
}
