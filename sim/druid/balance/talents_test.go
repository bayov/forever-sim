package balance

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
	"github.com/wowsims/classic/sim/druid"
)

func newMoonkinSim(t *testing.T, talents string) (*core.Simulation, *BalanceDruid) {
	return newMoonkinSimFor(t, talents, 60)
}

func newMoonkinSimFor(t *testing.T, talents string, duration float64) (*core.Simulation, *BalanceDruid) {
	player := &proto.Player{
		Race:          proto.Race_RaceTauren,
		Class:         proto.Class_ClassDruid,
		Level:         60,
		Equipment:     &proto.EquipmentSpec{},
		TalentsString: talents,
		Rotation:      &proto.APLRotation{},
		Spec:          &proto.Player_BalanceDruid{BalanceDruid: &proto.BalanceDruid{Options: &proto.BalanceDruid_Options{}}},
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: duration, Targets: []*proto.Target{core.NewDefaultTarget()}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	return sim, sim.Raid.Parties[0].Players[0].(*BalanceDruid)
}

func topRank(spells []*druid.DruidSpell) *druid.DruidSpell {
	for i := len(spells) - 1; i >= 0; i-- {
		if spells[i] != nil {
			return spells[i]
		}
	}
	return nil
}

// TestBalanceRankValues checks the top ranks against the Forever client (1.60.1.70338):
// Wrath rank 8 costs 120 and casts in 2 sec, Starfire rank 6 costs 315 in 3.5 sec (rank 7 is an
// Ahn'Qiraj book rank, left out under Forever), Moonfire rank 10 costs 375 and ticks 4 times,
// Insect Swarm rank 5 costs 160.
func TestBalanceRankValues(t *testing.T) {
	_, moonkin := newMoonkinSim(t, "000000001")
	checks := []struct {
		name     string
		spell    *druid.DruidSpell
		cost     float64
		castTime time.Duration
	}{
		{"Wrath", topRank(moonkin.Wrath), 120, 2 * time.Second},
		{"Starfire", topRank(moonkin.Starfire), 315, 3500 * time.Millisecond},
		{"Moonfire", topRank(moonkin.Moonfire), 375, 0},
		{"Insect Swarm", topRank(moonkin.InsectSwarm), 160, 0},
	}
	for _, c := range checks {
		if c.spell == nil {
			t.Fatalf("no %s", c.name)
		}
		if got := c.spell.Cost.GetCurrentCost(); math.Abs(got-c.cost) > 1e-9 {
			t.Errorf("%s costs %.2f, want %.2f", c.name, got, c.cost)
		}
		if got := c.spell.DefaultCast.CastTime; got != c.castTime {
			t.Errorf("%s casts in %s, want %s", c.name, got, c.castTime)
		}
	}
	if ticks := topRank(moonkin.Moonfire).Dot(moonkin.CurrentTarget).NumberOfTicks; ticks != 4 {
		t.Errorf("Moonfire ticks %d times, want 4", ticks)
	}
	if moonkin.Starfire[druid.StarfireRanks] != nil {
		t.Errorf("Starfire rank %d (an Ahn'Qiraj book) is registered under Forever", druid.StarfireRanks)
	}
}

// TestBalanceWrathRankTuning checks that Wrath rank 8 deals the client's 91.57 to 102.43 at 60 (user
// ruling 2026-12-23, Forever's Warcraft Logs; x1.085 from 2026-10-15), as rank 7 deals its own.
func TestBalanceWrathRankTuning(t *testing.T) {
	for _, c := range []struct {
		rank      int
		low, high float64
	}{
		{8, 91.57, 102.43},
		{7, 69.34, 77.46},
	} {
		low, high := druid.WrathBaseDamageAt(c.rank, 60)
		if math.Abs(low-c.low) > 1e-9 || math.Abs(high-c.high) > 1e-9 {
			t.Errorf("Wrath rank %d at 60: %.2f to %.2f, want %.2f to %.2f", c.rank, low, high, c.low, c.high)
		}
	}
}

// TestBalanceCostAndCastTalents checks Starlight Wrath (0.1 sec off Wrath and Starfire and 10% off
// Wrath a point), Moonglow (8, 17, 25%, multiplying with Starlight Wrath like every client cost
// modifier) and Nature's Splendor (one more tick on both dots).
func TestBalanceCostAndCastTalents(t *testing.T) {
	// Starlight Wrath 5, Moonglow 3, Nature's Majesty 2, Nature's Splendor, Insect Swarm,
	// Improved Starfire 2.
	_, moonkin := newMoonkinSim(t, "50302001102")
	wrath := topRank(moonkin.Wrath)
	if got, want := wrath.Cost.GetCurrentCost(), 120*0.5*0.75; math.Abs(got-want) > 1e-9 {
		t.Errorf("Wrath costs %.2f, want %.2f", got, want)
	}
	if got := wrath.DefaultCast.CastTime; got != 1500*time.Millisecond {
		t.Errorf("Wrath casts in %s, want 1.5s", got)
	}
	starfire := topRank(moonkin.Starfire)
	if got, want := starfire.Cost.GetCurrentCost(), 315*0.75; math.Abs(got-want) > 1e-9 {
		t.Errorf("Starfire costs %.2f, want %.2f", got, want)
	}
	if got := starfire.DefaultCast.CastTime; got != 3*time.Second {
		t.Errorf("Starfire casts in %s, want 3s", got)
	}
	if ticks := topRank(moonkin.Moonfire).Dot(moonkin.CurrentTarget).NumberOfTicks; ticks != 5 {
		t.Errorf("Moonfire ticks %d times with Nature's Splendor, want 5", ticks)
	}
	if ticks := topRank(moonkin.InsectSwarm).Dot(moonkin.CurrentTarget).NumberOfTicks; ticks != 7 {
		t.Errorf("Insect Swarm ticks %d times with Nature's Splendor, want 7", ticks)
	}
}

// TestBalanceEclipse checks that a Wrath that lands gives 2 Eclipse charges, at most 4, and
// each one takes 0.5 sec (Eclipse 3/3) off the next Starfire.
func TestBalanceEclipse(t *testing.T) {
	// Eclipse sits in row 5, so the build needs 20 points above it.
	sim, moonkin := newMoonkinSim(t, "55302200102003")
	starfire := topRank(moonkin.Starfire)
	base := starfire.DefaultCast.CastTime
	moonkin.EclipseAura.Activate(sim)
	moonkin.EclipseAura.SetStacks(sim, 2)
	if got := starfire.DefaultCast.CastTime; got != base-500*time.Millisecond {
		t.Errorf("Starfire with Eclipse casts in %s, want %s", got, base-500*time.Millisecond)
	}
	moonkin.EclipseAura.RemoveStack(sim)
	moonkin.EclipseAura.RemoveStack(sim)
	if got := starfire.DefaultCast.CastTime; got != base {
		t.Errorf("Starfire after Eclipse casts in %s, want %s", got, base)
	}
}

// TestEclipseChargesAtCast checks that under Forever a Wrath gives its Eclipse charges when its
// cast ends, from its hit roll, before the bolt lands (user ruling 2026-12-23, Forever's Warcraft
// Logs), that the Starfire cast right behind it is the shorter one and spends a charge, and that
// a Wrath that misses gives none.
func TestEclipseChargesAtCast(t *testing.T) {
	sim, moonkin := newMoonkinSim(t, P1Talents)
	if moonkin.Talents.Eclipse != 3 {
		t.Fatalf("Eclipse %d/3 in the build, want 3", moonkin.Talents.Eclipse)
	}
	moonkin.DistanceFromTarget = 30
	target := sim.GetTargetUnit(0)
	eclipse := moonkin.EclipseAura
	advance := func(until time.Duration) {
		sim.AddPendingAction(&core.PendingAction{NextActionAt: until, OnAction: func(*core.Simulation) {}})
		for sim.CurrentTime < until && !sim.Step() {
		}
	}
	wrath := topRank(moonkin.Wrath)
	starfire := topRank(moonkin.Starfire)
	base := starfire.DefaultCast.CastTime

	wrath.BonusHitRating += 100 * core.SpellHitRatingPerHitChance
	start := sim.CurrentTime
	wrath.Cast(sim, target)
	castEnd := start + wrath.CurCast.CastTime
	if wrath.TravelTime() < time.Second {
		t.Fatalf("Wrath travels %s, want a travel time to test", wrath.TravelTime())
	}
	advance(castEnd + time.Millisecond)
	if !eclipse.IsActive() || eclipse.GetStacks() != 2 {
		t.Fatalf("at the Wrath's cast end Eclipse is up %v with %d charges, want 2 before the bolt lands", eclipse.IsActive(), eclipse.GetStacks())
	}
	if got := starfire.DefaultCast.CastTime; got != base-500*time.Millisecond {
		t.Errorf("Starfire behind the Wrath casts in %s, want %s", got, base-500*time.Millisecond)
	}
	advance(castEnd + wrath.TravelTime() + 10*time.Millisecond)
	if got := eclipse.GetStacks(); got != 2 {
		t.Errorf("the Wrath's impact left %d charges, want 2 (no more at the impact)", got)
	}

	moonkin.SetGCDTimer(sim, sim.CurrentTime)
	sfStart := sim.CurrentTime
	starfire.Cast(sim, target)
	advance(sfStart + starfire.CurCast.CastTime + time.Millisecond)
	if got := eclipse.GetStacks(); got != 1 {
		t.Errorf("after the Starfire Eclipse has %d charges, want 1", got)
	}

	eclipse.Deactivate(sim)
	wrath.BonusHitRating -= 300 * core.SpellHitRatingPerHitChance
	moonkin.SetGCDTimer(sim, sim.CurrentTime)
	start = sim.CurrentTime
	wrath.Cast(sim, target)
	advance(start + wrath.CurCast.CastTime + wrath.TravelTime() + 10*time.Millisecond)
	if eclipse.IsActive() {
		t.Errorf("a Wrath that missed gave Eclipse %d charges, want none", eclipse.GetStacks())
	}
}

// TestInnervateHastedGCD checks that under Forever haste shortens Innervate's GCD (Nature in the
// client; user ruling 2026-12-23, Forever's Warcraft Logs: 1.25 to 1.30s with Warchief's
// Blessing), while Moonkin Form's (physical) stays 1.5s.
func TestInnervateHastedGCD(t *testing.T) {
	sim, moonkin := newMoonkinSim(t, P1Talents)
	moonkin.MultiplyCastSpeed(1.15)
	for _, c := range []struct {
		name  string
		spell *druid.DruidSpell
		want  time.Duration
	}{{"Innervate", moonkin.Innervate, 1304 * time.Millisecond}, {"Moonkin Form", moonkin.MoonkinForm, core.GCDDefault}} {
		moonkin.SetGCDTimer(sim, sim.CurrentTime)
		if !c.spell.Cast(sim, &moonkin.Unit) {
			t.Fatalf("%s not cast", c.name)
		}
		if got := moonkin.GCD.ReadyAt() - sim.CurrentTime; got != c.want {
			t.Errorf("%s with 15%% haste: GCD %s, want %s", c.name, got, c.want)
		}
	}
}

// TestClearcastingMidCast checks that a Starfire that started before Clearcasting procs pays
// its full mana cost and leaves Clearcasting up for the next spell.
func TestClearcastingMidCast(t *testing.T) {
	sim, moonkin := newMoonkinSim(t, "55302200102003")
	starfire := topRank(moonkin.Starfire)
	fullCost := starfire.Cost.GetCurrentCost()
	manaBefore := moonkin.CurrentMana()
	target := sim.GetTargetUnit(0)
	start := sim.CurrentTime
	starfire.Cast(sim, target)
	core.StartDelayedAction(sim, core.DelayedActionOptions{
		DoAt: start + time.Second,
		OnAction: func(sim *core.Simulation) {
			moonkin.ClearcastingAura.Activate(sim)
		},
	})
	for sim.CurrentTime <= start+starfire.DefaultCast.CastTime+100*time.Millisecond {
		if sim.Step() {
			break
		}
	}
	if !moonkin.ClearcastingAura.IsActive() {
		t.Errorf("Clearcasting was used up by a Starfire that started before it")
	}
	if spent := manaBefore - moonkin.CurrentMana(); math.Abs(spent-fullCost) > 10 { // less the mana regenerated during the cast
		t.Errorf("the Starfire spent %.1f mana, want its full cost %.1f", spent, fullCost)
	}
}

// TestNaturesFocus checks Nature's Focus 5 (spell 17063): a 70% chance for Wrath, Starfire and
// Hurricane to keep their cast time on a hit taken, and none without the talent or for Moonfire.
// The build has no Moon and Stars, which adds to Starfire's (TestMoonAndStars).
func TestNaturesFocus(t *testing.T) {
	_, moonkin := newMoonkinSim(t, "5230220115201351--505003")
	for name, spell := range map[string]*druid.DruidSpell{
		"Wrath":     topRank(moonkin.Wrath),
		"Starfire":  topRank(moonkin.Starfire),
		"Hurricane": topRank(moonkin.Hurricane),
	} {
		if spell == nil {
			t.Fatalf("no %s", name)
		}
		if got := spell.PushbackReduction; math.Abs(got-0.7) > 1e-9 {
			t.Errorf("%s pushback reduction %.2f, want 0.70", name, got)
		}
	}
	if got := topRank(moonkin.Moonfire).PushbackReduction; got != 0 {
		t.Errorf("Moonfire pushback reduction %.2f, want 0", got)
	}
	_, none := newMoonkinSim(t, "")
	if got := topRank(none.Wrath).PushbackReduction; got != 0 {
		t.Errorf("Wrath pushback reduction without the talent %.2f, want 0", got)
	}
}

// TestNaturesGraceTiming checks that under Forever Nature's Grace comes a spell batch after the
// crit's damage: a Wrath's when the bolt lands, a Moonfire's 10 ms after the cast, so the cast
// queued at the crit's instant is not hasted (wowsims/forever e003c2dca9).
func TestNaturesGraceTiming(t *testing.T) {
	sim, moonkin := newMoonkinSim(t, P1Talents)
	moonkin.DistanceFromTarget = 20
	target := sim.GetTargetUnit(0)
	naturesGrace := moonkin.NaturesGraceProcAura
	advance := func(until time.Duration) {
		sim.AddPendingAction(&core.PendingAction{NextActionAt: until, OnAction: func(*core.Simulation) {}})
		for sim.CurrentTime < until && !sim.Step() {
		}
	}
	for _, spells := range [][]*druid.DruidSpell{moonkin.Wrath, moonkin.Moonfire} {
		spell := topRank(spells)
		spell.BonusHitRating += 100 * core.SpellHitRatingPerHitChance
		spell.BonusCritRating += 200 * core.SpellCritRatingPerCritChance
	}

	wrath := topRank(moonkin.Wrath)
	start := sim.CurrentTime
	wrath.Cast(sim, target)
	castEnd := start + wrath.CurCast.CastTime
	impact := castEnd + wrath.TravelTime()
	if wrath.TravelTime() < time.Second/2 {
		t.Fatalf("Wrath travels %s, want a travel time to test", wrath.TravelTime())
	}
	advance(castEnd + time.Millisecond)
	if naturesGrace.IsActive() {
		t.Errorf("Nature's Grace up when the Wrath cast finished, want it after the bolt lands")
	}
	advance(impact + core.SpellBatchWindow - time.Millisecond)
	if naturesGrace.IsActive() {
		t.Errorf("Nature's Grace up within a spell batch of the Wrath landing")
	}
	advance(impact + core.SpellBatchWindow)
	if !naturesGrace.IsActive() {
		t.Errorf("Nature's Grace not up a spell batch after the Wrath crit landed")
	}

	naturesGrace.Deactivate(sim)
	advance(sim.CurrentTime + 2*time.Second)
	moonfire := topRank(moonkin.Moonfire)
	moonkin.SetGCDTimer(sim, sim.CurrentTime)
	if !moonfire.Cast(sim, target) {
		t.Fatalf("Moonfire not cast at %s", sim.CurrentTime)
	}
	if naturesGrace.IsActive() {
		t.Errorf("Nature's Grace up at the Moonfire crit's instant")
	}
	advance(sim.CurrentTime + core.SpellBatchWindow)
	if !naturesGrace.IsActive() {
		t.Errorf("Nature's Grace not up a spell batch after the Moonfire crit")
	}
}

// TestOmenFromFaerieFire checks that under Forever caster Faerie Fire rolls Omen of Clarity as an
// instant, 2 * 1.5 / 60 a cast that lands, doubled in Moonkin Form to 10% (wowsims/forever
// 1a2f22fe3f).
func TestOmenFromFaerieFire(t *testing.T) {
	const casts = 2000
	sim, moonkin := newMoonkinSimFor(t, P1Talents, 11*casts)
	target := sim.GetTargetUnit(0)
	faerieFire := moonkin.FaerieFire
	faerieFire.BonusHitRating += 100 * core.SpellHitRatingPerHitChance
	faerieFire.Cost.Multiplier = 0
	if !moonkin.MoonkinFormAura.IsActive() {
		t.Fatalf("not in Moonkin Form")
	}
	procs := 0
	for i := 0; i < casts; i++ {
		moonkin.SetGCDTimer(sim, sim.CurrentTime)
		moonkin.ClearcastingAura.Deactivate(sim)
		if !faerieFire.Cast(sim, target) {
			t.Fatalf("Faerie Fire not cast at %s", sim.CurrentTime)
		}
		// No auto attacks, which roll Omen of Clarity too.
		moonkin.AutoAttacks.CancelAutoSwing(sim)
		if moonkin.ClearcastingAura.IsActive() {
			procs++
		}
		until := sim.CurrentTime + 11*time.Second
		sim.AddPendingAction(&core.PendingAction{NextActionAt: until, OnAction: func(*core.Simulation) {}})
		for sim.CurrentTime < until && !sim.Step() {
		}
	}
	if rate := float64(procs) / casts; rate < 0.08 || rate > 0.125 {
		t.Errorf("Faerie Fire gave Clearcasting on %.1f%% of casts, want 10%%", 100*rate)
	}
}

// TestForeverMoonkinSwingAndHurricane checks that under Forever caster Faerie Fire leaves the
// swing timer alone (770 and 9907 have no InterruptFlags 8) and that Hurricane's ten waves each
// roll hit and crit (user ruling 2026-12-31).
func TestForeverMoonkinSwingAndHurricane(t *testing.T) {
	sim, moonkin := newMoonkinSim(t, P1Talents)
	target := sim.GetTargetUnit(0)
	swingAt := moonkin.AutoAttacks.MainhandSwingAt()
	moonkin.SetGCDTimer(sim, sim.CurrentTime)
	if !moonkin.FaerieFire.Cast(sim, target) {
		t.Fatalf("Faerie Fire not cast")
	}
	if got := moonkin.AutoAttacks.MainhandSwingAt(); got != swingAt {
		t.Errorf("Faerie Fire in Moonkin Form moved the swing from %s to %s", swingAt, got)
	}

	hurricane := topRank(moonkin.Hurricane)
	if hurricane.Flags.Matches(core.SpellFlagNoPeriodicCrit) {
		t.Error("Hurricane's waves should crit under Forever")
	}
	hurricane.Cost.Multiplier = 0
	moonkin.SetGCDTimer(sim, sim.CurrentTime)
	if !hurricane.Cast(sim, target) {
		t.Fatalf("Hurricane not cast")
	}
	until := sim.CurrentTime + 11*time.Second
	sim.AddPendingAction(&core.PendingAction{NextActionAt: until, OnAction: func(*core.Simulation) {}})
	for sim.CurrentTime < until && !sim.Step() {
	}
	metrics := hurricane.SpellMetrics()[target.UnitIndex]
	if rolls := metrics.Ticks + metrics.CritTicks + metrics.Misses; rolls != 10 {
		t.Errorf("Hurricane rolled %d ticks, %d crits and %d misses, want 10 rolls", metrics.Ticks, metrics.CritTicks, metrics.Misses)
	}
}

// TestForeverHurricaneCrits checks that under Forever Hurricane's waves crit at the druid's spell
// crit for x1.5, x2.0 with Vengeance 5/5, and that their crits give no Nature's Grace (user ruling
// 2026-12-31: Forever's Warcraft Logs of Dec 18 to 29 have rank 3's waves crit 21.9% of 36,265,
// about the casters' Starfire crit, and 0 of 3,921 lone Hurricane crits give Nature's Grace).
func TestForeverHurricaneCrits(t *testing.T) {
	cases := []struct {
		name           string
		talents        string
		wantMultiplier float64
	}{
		{"Vengeance 5/5", P1Talents, 2.0},
		{"no Vengeance", "5532220110001301--555203", 1.5},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sim, moonkin := newMoonkinSimFor(t, c.talents, 4000)
			if moonkin.NaturesGraceProcAura == nil {
				t.Fatalf("talents %s have no Nature's Grace", c.talents)
			}
			target := sim.GetTargetUnit(0)
			hurricane := topRank(moonkin.Hurricane)
			hurricane.Cost.Multiplier = 0
			metrics := func() core.SpellMetrics { return hurricane.SpellMetrics()[target.UnitIndex] }
			// channel casts Hurricane n times with the given crit bonus, fails on any Nature's Grace,
			// and returns the metrics of those channels.
			channel := func(n int, critBonus float64) core.SpellMetrics {
				hurricane.BonusCritRating += critBonus
				defer func() { hurricane.BonusCritRating -= critBonus }()
				before := metrics()
				for i := 0; i < n; i++ {
					moonkin.SetGCDTimer(sim, sim.CurrentTime)
					if !hurricane.Cast(sim, target) {
						t.Fatalf("Hurricane not cast")
					}
					until := sim.CurrentTime + 11*time.Second
					sim.AddPendingAction(&core.PendingAction{NextActionAt: until, OnAction: func(*core.Simulation) {}})
					for sim.CurrentTime < until && !sim.Step() {
						if moonkin.NaturesGraceProcAura.IsActive() {
							t.Fatalf("a Hurricane crit gave Nature's Grace at %s", sim.CurrentTime)
						}
					}
				}
				after := metrics()
				return core.SpellMetrics{
					Ticks:       after.Ticks - before.Ticks,
					CritTicks:   after.CritTicks - before.CritTicks,
					TotalDamage: after.TotalDamage - before.TotalDamage,
				}
			}

			// The waves forced to hit, then forced to crit: a crit's average over a hit's.
			allPct := 100 * float64(core.SpellCritRatingPerCritChance)
			hits := channel(30, -allPct)
			crits := channel(30, allPct)
			if hits.CritTicks != 0 || hits.Ticks == 0 || crits.Ticks != 0 || crits.CritTicks == 0 {
				t.Fatalf("forced hits %d/%d crits, forced crits %d/%d hits", hits.CritTicks, hits.Ticks, crits.CritTicks, crits.Ticks)
			}
			hit := hits.TotalDamage / float64(hits.Ticks)
			crit := crits.TotalDamage / float64(crits.CritTicks)
			if got := crit / hit; math.Abs(got-c.wantMultiplier) > 0.01 {
				t.Errorf("a crit wave deals %.4f times a wave (%.3f / %.3f), want %.1f", got, crit, hit, c.wantMultiplier)
			}

			// At 20% more crit the waves crit about the spell's crit chance.
			bonus := 20 * float64(core.SpellCritRatingPerCritChance)
			hurricane.BonusCritRating += bonus
			want := hurricane.SpellCritChance(target)
			hurricane.BonusCritRating -= bonus
			rolled := channel(300, bonus)
			if got := float64(rolled.CritTicks) / float64(rolled.Ticks+rolled.CritTicks); math.Abs(got-want) > 0.03 {
				t.Errorf("Hurricane's waves crit %.1f%% of %d, want %.1f%%", 100*got, rolled.Ticks+rolled.CritTicks, 100*want)
			}
		})
	}
}

func newMoonkinSimWearing(t *testing.T, items map[proto.ItemSlot]int32) (*core.Simulation, *BalanceDruid) {
	specs := make([]*proto.ItemSpec, 17)
	for i := range specs {
		specs[i] = &proto.ItemSpec{Id: items[proto.ItemSlot(i)]}
	}
	player := &proto.Player{
		Race:      proto.Race_RaceTauren,
		Class:     proto.Class_ClassDruid,
		Level:     60,
		Equipment: &proto.EquipmentSpec{Items: specs},
		Rotation:  &proto.APLRotation{},
		Spec:      &proto.Player_BalanceDruid{BalanceDruid: &proto.BalanceDruid{Options: &proto.BalanceDruid_Options{}}},
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{core.NewDefaultTarget()}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	return sim, sim.Raid.Parties[0].Players[0].(*BalanceDruid)
}

// TestBalanceRelicsAndHaruspex checks Mystic Mushroom (249396, spell 1248751: 5% more Spirit),
// Haruspex's Garb at 5 pieces (24480: Starfire 3% more crit, 21618: 4 mana every 5 sec) and
// Talons of Wrath (249441, 1248996: a Wrath cast gives back 35 mana half the time).
func TestBalanceRelicsAndHaruspex(t *testing.T) {
	_, plain := newMoonkinSimWearing(t, nil)
	_, mushroom := newMoonkinSimWearing(t, map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotRanged: druid.MysticMushroom})
	if got, want := mushroom.GetStat(stats.Spirit), math.Floor(plain.GetStat(stats.Spirit)*1.05); math.Abs(got-want) > 1e-6 {
		t.Errorf("Mystic Mushroom gives %.2f Spirit, want %.2f", got, want)
	}

	_, haruspex := newMoonkinSimWearing(t, map[proto.ItemSlot]int32{
		proto.ItemSlot_ItemSlotNeck:     19613,
		proto.ItemSlot_ItemSlotChest:    19838,
		proto.ItemSlot_ItemSlotWaist:    19839,
		proto.ItemSlot_ItemSlotWrist:    19840,
		proto.ItemSlot_ItemSlotTrinket1: 19955,
	})
	starfire := topRank(haruspex.Starfire)
	if got, want := starfire.BonusCritRating-topRank(plain.Starfire).BonusCritRating, 3*float64(core.SpellCritRatingPerCritChance); math.Abs(got-want) > 1e-6 {
		t.Errorf("Haruspex's Garb gives Starfire %.2f crit rating, want %.2f", got, want)
	}

	sim, talons := newMoonkinSimWearing(t, map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotRanged: druid.TalonsOfWrath})
	wrath := topRank(talons.Wrath)
	metrics := talons.NewManaMetrics(core.ActionID{SpellID: 1})
	// An instant Wrath with no global cooldown, so the casts can follow one another.
	wrath.DefaultCast.CastTime = 0
	casts, procs := 400, 0
	for i := 0; i < casts; i++ {
		talons.AddMana(sim, talons.MaxMana(), metrics)
		talons.SpendMana(sim, 1000, metrics)
		talons.SetGCDTimer(sim, sim.CurrentTime)
		before, cost := talons.CurrentMana(), wrath.Cost.GetCurrentCost()
		if !wrath.Cast(sim, talons.CurrentTarget) {
			t.Fatalf("Wrath didn't cast at %v", sim.CurrentTime)
		}
		if talons.CurrentMana()-(before-cost) >= 30 {
			procs++
		}
	}
	if got := float64(procs) / float64(casts); math.Abs(got-0.5) > 0.08 {
		t.Errorf("Talons of Wrath gave back 35 mana on %.0f%% of Wraths, want 50%%", 100*got)
	}
}

// TestGenesisAndNaturalist checks the values of the launch realms' 2026-10-30 hotfix (wago.tools
// hotfixes, region 91, build 70707; their TraitDefinitionEffectPoints curves doubled): Genesis 5
// gives 10% more periodic damage on Moonfire and Insect Swarm, nothing on their hits or Wrath, and
// Naturalist 5 (Restoration row 2, after Nature's Focus 5) 10% more damage of every school.
func TestGenesisAndNaturalist(t *testing.T) {
	// Insect Swarm is a talent, so both builds take it.
	_, plain := newMoonkinSim(t, "000000001")
	_, genesis := newMoonkinSim(t, "050000001")
	for name, spells := range map[string][]*druid.DruidSpell{"Moonfire": plain.Moonfire, "Insect Swarm": plain.InsectSwarm} {
		other := map[string][]*druid.DruidSpell{"Moonfire": genesis.Moonfire, "Insect Swarm": genesis.InsectSwarm}[name]
		if got := topRank(other).PeriodicDamageMultiplierAdditive - topRank(spells).PeriodicDamageMultiplierAdditive; math.Abs(got-0.1) > 1e-9 {
			t.Errorf("Genesis 5 adds %.3f to %s's periodic damage, want 0.10", got, name)
		}
		if got := topRank(other).ImpactDamageMultiplierAdditive - topRank(spells).ImpactDamageMultiplierAdditive; got != 0 {
			t.Errorf("Genesis 5 adds %.3f to %s's hit, want 0", got, name)
		}
	}
	if got := topRank(genesis.Wrath).PeriodicDamageMultiplierAdditive - topRank(plain.Wrath).PeriodicDamageMultiplierAdditive; got != 0 {
		t.Errorf("Genesis 5 adds %.3f to Wrath, want 0", got)
	}

	_, focus := newMoonkinSim(t, "--5")
	_, naturalist := newMoonkinSim(t, "--505")
	if got := naturalist.PseudoStats.DamageDealtMultiplier / focus.PseudoStats.DamageDealtMultiplier; math.Abs(got-1.1) > 1e-9 {
		t.Errorf("Naturalist 5 multiplies damage by %.3f, want 1.10", got)
	}
}

// TestStarlightWrath checks Starlight Wrath 5 (16814 after hotfix push 114344): 0.5 sec off both
// Wrath and Starfire (row 695185's class mask 5) and 50% off Wrath's cost alone, and that
// Improved Starfire, a stun alone since the push, takes nothing more off Starfire.
func TestStarlightWrath(t *testing.T) {
	// Starlight Wrath 5, Genesis 5, Moonglow 0, Nature's Majesty 2, Nature's Reach 2,
	// Insect Swarm, Improved Starfire 2.
	_, moonkin := newMoonkinSim(t, "55002200102")
	wrath, starfire := topRank(moonkin.Wrath), topRank(moonkin.Starfire)
	if got := wrath.DefaultCast.CastTime; got != 1500*time.Millisecond {
		t.Errorf("Wrath casts in %s, want 1.5s", got)
	}
	if got := starfire.DefaultCast.CastTime; got != 3*time.Second {
		t.Errorf("Starfire casts in %s, want 3s", got)
	}
	if got, want := wrath.Cost.GetCurrentCost(), 120*0.5; math.Abs(got-want) > 1e-9 {
		t.Errorf("Wrath costs %.2f, want %.2f", got, want)
	}
	if got := starfire.Cost.GetCurrentCost(); math.Abs(got-315) > 1e-9 {
		t.Errorf("Starfire costs %.2f, want 315", got)
	}
}

// TestMoonAndStars checks Moon and Stars (16821 after hotfix push 114344): its Moonfire crit and
// damage, and 50% a point that a hit taken doesn't push back Starfire (row 1375503), added to
// Nature's Focus's 14% a point and capped at 100%.
func TestMoonAndStars(t *testing.T) {
	for _, c := range []struct {
		talents  string
		pushback float64
	}{
		{"0001", 0.5},
		{"0002", 1},
		{"0001--1", 0.5 + 0.14},
		{"0002--5", 1},
	} {
		_, moonkin := newMoonkinSim(t, c.talents)
		if got := topRank(moonkin.Starfire).PushbackReduction; math.Abs(got-c.pushback) > 1e-9 {
			t.Errorf("%s: Starfire pushback reduction %.2f, want %.2f", c.talents, got, c.pushback)
		}
		if got := topRank(moonkin.Wrath).PushbackReduction; got > 0.7+1e-9 {
			t.Errorf("%s: Wrath pushback reduction %.2f, Moon and Stars names Starfire alone", c.talents, got)
		}
	}
	_, moonkin := newMoonkinSim(t, "0002")
	moonfire := topRank(moonkin.Moonfire)
	if got, want := moonfire.BonusCritRating, float64(10*core.SpellCritRatingPerCritChance); math.Abs(got-want) > 1e-9 {
		t.Errorf("Moonfire bonus crit rating %.2f, want %.2f", got, want)
	}
	if got := moonfire.ImpactDamageMultiplierAdditive; math.Abs(got-1.1) > 1e-9 {
		t.Errorf("Moonfire hit multiplier %.2f, want 1.10", got)
	}

	// Under Forever its tick row and Genesis's multiply (user ruling 2026-12-27): Moon and Stars 2
	// with Genesis 5 is 1.1 x 1.1 on Moonfire's ticks, not 1.2.
	_, both := newMoonkinSim(t, "0502")
	if got := topRank(both.Moonfire).PeriodicDamageMultiplierAdditive; math.Abs(got-1.21) > 1e-9 {
		t.Errorf("Moonfire tick multiplier with Moon and Stars 2 and Genesis 5 %.4f, want 1.21", got)
	}
}

// TestEclipseWrathCrit checks that since hotfix push 114344 Eclipse gives Wrath 7, 13 or 20% crit
// at all times (row 1375522), and Starfire none.
func TestEclipseWrathCrit(t *testing.T) {
	_, none := newMoonkinSim(t, "55302200102000")
	base := topRank(none.Wrath).BonusCritRating
	for points, crit := range []float64{0, 7, 13, 20} {
		talents := "5530220010200" + string(rune('0'+points))
		_, moonkin := newMoonkinSim(t, talents)
		if got, want := topRank(moonkin.Wrath).BonusCritRating-base, crit*core.SpellCritRatingPerCritChance; math.Abs(got-want) > 1e-9 {
			t.Errorf("Eclipse %d: Wrath bonus crit rating +%.2f, want +%.2f", points, got, want)
		}
		if got, want := topRank(moonkin.Starfire).BonusCritRating, topRank(none.Starfire).BonusCritRating; math.Abs(got-want) > 1e-9 {
			t.Errorf("Eclipse %d: Starfire bonus crit rating %.2f, want %.2f", points, got, want)
		}
	}
}

// TestMoonkinFormSchoolDamage checks that since hotfix push 114344 Moonkin Form gives 10% more
// Arcane and Nature damage while it is up (24905's row 1375519) and nothing out of it, and that
// Dreamstate, on Moonfury's square, gives no damage.
func TestMoonkinFormSchoolDamage(t *testing.T) {
	sim, moonkin := newMoonkinSim(t, P1Talents)
	if !moonkin.MoonkinFormAura.IsActive() {
		t.Fatalf("not in Moonkin Form")
	}
	school := func() (float64, float64, float64) {
		m := moonkin.PseudoStats.SchoolDamageDealtMultiplier
		return m[stats.SchoolIndexArcane], m[stats.SchoolIndexNature], m[stats.SchoolIndexFire]
	}
	if arcane, nature, fire := school(); math.Abs(arcane-1.1) > 1e-9 || math.Abs(nature-1.1) > 1e-9 || math.Abs(fire-1) > 1e-9 {
		t.Errorf("in Moonkin Form: Arcane x%.3f, Nature x%.3f, Fire x%.3f, want 1.1, 1.1, 1", arcane, nature, fire)
	}
	moonkin.MoonkinFormAura.Deactivate(sim)
	if arcane, nature, _ := school(); math.Abs(arcane-1) > 1e-9 || math.Abs(nature-1) > 1e-9 {
		t.Errorf("out of Moonkin Form: Arcane x%.3f, Nature x%.3f, want 1", arcane, nature)
	}
}

// TestDreamstate checks Dreamstate (408258 since hotfix push 114344, 20% a point): an Innervate the
// druid casts on another player gives the druid that share of it, and one on itself gives nothing more.
func TestDreamstate(t *testing.T) {
	newPlayer := func(talents string, innervate *proto.UnitReference) *proto.Player {
		return &proto.Player{
			Race:          proto.Race_RaceTauren,
			Class:         proto.Class_ClassDruid,
			Level:         60,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: talents,
			Rotation:      &proto.APLRotation{},
			Spec: &proto.Player_BalanceDruid{BalanceDruid: &proto.BalanceDruid{Options: &proto.BalanceDruid_Options{
				InnervateTarget: innervate,
			}}},
		}
	}
	// Dreamstate 3 (60%), 30 points above Moonkin Form's row.
	const talents = "5532220115001331"
	for _, c := range []struct {
		name      string
		innervate *proto.UnitReference
		share     float64
	}{
		{"on another player", &proto.UnitReference{Type: proto.UnitReference_Player, Index: 1}, 0.6},
		{"on itself", &proto.UnitReference{Type: proto.UnitReference_Self}, 0},
	} {
		raid := core.SinglePlayerRaidProto(newPlayer(talents, c.innervate), &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
		raid.Parties[0].Players = append(raid.Parties[0].Players, newPlayer("", &proto.UnitReference{}))
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       raid,
			Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{core.NewDefaultTarget()}},
			SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()
		sim.PrePull()
		moonkin := sim.Raid.Parties[0].Players[0].(*BalanceDruid)
		before := moonkin.PseudoStats
		if !moonkin.Innervate.Cast(sim, moonkin.CurrentTarget) {
			t.Fatalf("%s: Innervate not cast", c.name)
		}
		after := moonkin.PseudoStats
		if c.share == 0 {
			if moonkin.DreamstateAura != nil && moonkin.DreamstateAura.IsActive() {
				t.Errorf("%s: Dreamstate is up", c.name)
			}
			continue
		}
		if moonkin.DreamstateAura == nil || !moonkin.DreamstateAura.IsActive() {
			t.Fatalf("%s: no Dreamstate", c.name)
		}
		for _, d := range []struct {
			what      string
			got, want float64
		}{
			{"Spirit regen multiplier", after.SpiritRegenMultiplier - before.SpiritRegenMultiplier, 4 * c.share},
			{"MP5 multiplier", after.MP5RegenMultiplier - before.MP5RegenMultiplier, 4 * c.share},
			{"regen while casting", after.SpiritRegenRateCasting - before.SpiritRegenRateCasting, c.share},
		} {
			if math.Abs(d.got-d.want) > 1e-9 {
				t.Errorf("%s: %s +%.2f, want +%.2f", c.name, d.what, d.got, d.want)
			}
		}
	}
}

// TestIdolOfTheWildCourt checks the idol (278460, user ruling 2026-12-27, wowsims/forever's
// EV-0306): a Wrath crit moves Insect Swarm's end 1 sec later, 3 sec on a Beast, up to the Swarm's
// full 12 sec left, and a Swarm that then ends between two ticks deals a whole tick at its end.
func TestIdolOfTheWildCourt(t *testing.T) {
	for _, c := range []struct {
		name    string
		idol    bool
		mobType proto.MobType
		critAt  time.Duration // after the cast
		crits   int
		end     time.Duration // after the cast
		ticks   int32
	}{
		{"no idol", false, proto.MobType_MobTypeHumanoid, 4 * time.Second, 1, 12 * time.Second, 6},
		{"1 sec", true, proto.MobType_MobTypeHumanoid, 4 * time.Second, 1, 13 * time.Second, 7},
		{"3 sec on a Beast", true, proto.MobType_MobTypeBeast, 4 * time.Second, 1, 15 * time.Second, 8},
		{"capped at 12 sec left", true, proto.MobType_MobTypeBeast, 1 * time.Second, 1, 13 * time.Second, 7},
		// Two crits end it on a tick, so no tick of its own at the end.
		{"two crits", true, proto.MobType_MobTypeHumanoid, 4 * time.Second, 2, 14 * time.Second, 7},
	} {
		specs := make([]*proto.ItemSpec, 17)
		for i := range specs {
			specs[i] = &proto.ItemSpec{}
		}
		if c.idol {
			specs[proto.ItemSlot_ItemSlotRanged].Id = druid.IdolOfTheWildCourt
		}
		target := core.NewDefaultTarget()
		target.MobType = c.mobType
		player := &proto.Player{
			Race:          proto.Race_RaceTauren,
			Class:         proto.Class_ClassDruid,
			Level:         60,
			Equipment:     &proto.EquipmentSpec{Items: specs},
			TalentsString: "000000001",
			Rotation:      &proto.APLRotation{},
			Spec:          &proto.Player_BalanceDruid{BalanceDruid: &proto.BalanceDruid{Options: &proto.BalanceDruid_Options{}}},
		}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{target}},
			SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()
		sim.PrePull()
		moonkin := sim.Raid.Parties[0].Players[0].(*BalanceDruid)
		advance := func(until time.Duration) {
			sim.AddPendingAction(&core.PendingAction{NextActionAt: until, OnAction: func(*core.Simulation) {}})
			for sim.CurrentTime < until && !sim.Step() {
			}
		}
		unit := moonkin.CurrentTarget
		swarm, wrath := topRank(moonkin.InsectSwarm), topRank(moonkin.Wrath)
		swarm.BonusHitRating += 100 * core.SpellHitRatingPerHitChance
		advance(time.Second)
		start := sim.CurrentTime
		moonkin.SetGCDTimer(sim, sim.CurrentTime)
		if !swarm.Cast(sim, unit) || !swarm.Dot(unit).IsActive() {
			t.Fatalf("%s: Insect Swarm not up", c.name)
		}
		advance(start + c.critAt)
		for range c.crits {
			crit := wrath.NewResult(unit)
			crit.Outcome = core.OutcomeCrit
			crit.Damage = 100
			wrath.DealDamage(sim, crit)
		}
		if got := swarm.Dot(unit).ExpiresAt() - start; got != c.end {
			t.Errorf("%s: Insect Swarm ends %s after the cast, want %s", c.name, got, c.end)
		}
		advance(start + c.end + time.Millisecond)
		if swarm.Dot(unit).IsActive() {
			t.Errorf("%s: Insect Swarm still up after its end", c.name)
		}
		if got := swarm.SpellMetrics()[unit.UnitIndex].Ticks; got != c.ticks {
			t.Errorf("%s: Insect Swarm ticked %d times, want %d", c.name, got, c.ticks)
		}
	}
}
