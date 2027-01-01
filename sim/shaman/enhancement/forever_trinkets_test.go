package enhancement

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/common"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	googleProto "google.golang.org/protobuf/proto"
)

// newTrinketSim starts a Forever sim of a level 60 Orc shaman with the given trinkets and no
// weapon, against the given number of level 63 targets with no armor.
func newTrinketSim(t *testing.T, targets int, seconds float64, trinkets ...int32) (*core.Simulation, *EnhancementShaman) {
	return newTrinketSimWith(t, nil, targets, seconds, trinkets...)
}

// newTrinketSimWith is newTrinketSim with a setup that changes the request before the sim is
// built, like a target's mob_family, the encounter's outdoor_terrain or the ruleset.
func newTrinketSimWith(t *testing.T, setup func(*proto.RaidSimRequest), targets int, seconds float64, trinkets ...int32) (*core.Simulation, *EnhancementShaman) {
	player := newOrcShaman(60, stormstrike, &proto.EnhancementShaman_Options{})
	for range proto.ItemSlot_ItemSlotRanged + 1 {
		player.Equipment.Items = append(player.Equipment.Items, &proto.ItemSpec{})
	}
	for i, id := range trinkets {
		player.Equipment.Items[proto.ItemSlot_ItemSlotTrinket1+proto.ItemSlot(i)].Id = id
	}
	encounterTargets := make([]*proto.Target, targets)
	for i := range encounterTargets {
		target := googleProto.Clone(core.NewDefaultTarget()).(*proto.Target)
		target.Stats[proto.Stat_StatArmor] = 0
		encounterTargets[i] = target
	}
	request := &proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: seconds, Targets: encounterTargets},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1, ExactDamage: true},
	}
	if setup != nil {
		setup(request)
	}
	sim := core.NewSim(request, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	return sim, sim.Raid.Parties[0].Players[0].(*EnhancementShaman)
}

// landHit deals a landed hit of spell on the target, or a landed tick when periodic is set.
func landHit(sim *core.Simulation, spell *core.Spell, target *core.Unit, periodic bool) {
	result := spell.NewResult(target)
	result.Outcome = core.OutcomeHit
	result.Damage = 100
	if periodic {
		spell.DealPeriodicDamage(sim, result)
	} else {
		spell.DealDamage(sim, result)
	}
}

// Bolt's Charged Eyeball procs on 7.5% of our damaging hits and ticks, at most once every 3 sec,
// and 70% of the procs shock the target for 60 Nature (the other 30% hit us).
//
// We land hits 3 sec apart, so the cooldown is always over and each hit procs on its own roll.
// Then 5.25% of them shock the target. With 4000 hits we expect 210 shocks, and the bounds are
// about 3 standard deviations wide.
func TestForeverBoltsChargedEyeball(t *testing.T) {
	sim, enh := newTrinketSim(t, 1, 100000, common.BoltsChargedEyeball)
	shock := enh.GetSpell(core.ActionID{SpellID: 1315996})
	if shock == nil {
		t.Fatal("no Grounded Electroshock with Bolt's Charged Eyeball")
	}
	target := enh.CurrentTarget
	casts := func() int32 { return shock.SpellMetrics()[target.UnitIndex].Casts }
	flameShock := topRank(t, "Flame Shock", enh.FlameShock)

	for _, tc := range []struct {
		name     string
		spell    *core.Spell
		periodic bool
	}{
		{"Stormstrike", enh.Stormstrike, false},
		{"Flame Shock tick", flameShock, true},
	} {
		before := casts()
		for range 4000 {
			sim.CurrentTime += 3 * time.Second
			landHit(sim, tc.spell, target, tc.periodic)
		}
		if got := casts() - before; got < 168 || got > 252 {
			t.Errorf("%d shocks on the target from 4000 %s hits 3 sec apart, want about 210", got, tc.name)
		}
	}

	// Hits 0.5 sec apart proc at most once every 3 sec.
	before := casts()
	for range 6000 {
		sim.CurrentTime += 500 * time.Millisecond
		landHit(sim, enh.Stormstrike, target, false)
	}
	if got := casts() - before; got > 1000 {
		t.Errorf("%d shocks in 3000 sec, want at most 1000", got)
	}

	// Each shock that lands deals 60 Nature, or 90 on a crit, before the target's resistance.
	metrics := shock.SpellMetrics()[target.UnitIndex]
	landed := metrics.Hits + metrics.ResistedHits + metrics.Crits + metrics.ResistedCrits
	if landed == 0 || metrics.TotalDamage <= 0 || metrics.TotalDamage > 90*float64(landed) {
		t.Errorf("%d landed shocks dealt %.1f, want more than 0 and up to 90 each", landed, metrics.TotalDamage)
	}

	// The shock itself and other spells that don't proc equip effects never shock.
	before = casts()
	for range 1000 {
		sim.CurrentTime += 3 * time.Second
		landHit(sim, shock, target, false)
	}
	if got := casts() - before; got != 0 {
		t.Errorf("%d shocks from 1000 shocks, want none", got)
	}

}

// Everlook Pathcarver's use deals 607 Physical damage split between up to 4 targets. It rolls
// spell hit and crit (150%), has a 5 min cooldown and puts the other burst trinkets on a 15 sec
// cooldown.
func TestForeverEverlookPathcarver(t *testing.T) {
	for _, tc := range []struct {
		targets int
		each    float64
		hit     int
	}{
		{1, 607, 1},
		{3, 607.0 / 3, 3},
		{6, 607.0 / 4, 4},
	} {
		sim, enh := newTrinketSim(t, tc.targets, 1000000, common.EverlookPathcarver, 274760)
		use := enh.GetSpell(core.ActionID{ItemID: common.EverlookPathcarver})
		if use == nil {
			t.Fatal("no Everlook Pathcarver use")
		}
		if enh.GetMajorCooldown(use.ActionID) == nil {
			t.Fatal("Everlook Pathcarver is not a major cooldown, so the rotation won't use it")
		}
		deliveryBot := enh.GetSpell(core.ActionID{ItemID: 274760})

		if !use.Cast(sim, enh.CurrentTarget) {
			t.Fatal("Everlook Pathcarver didn't cast")
		}
		if got := use.CD.TimeToReady(sim); got != 5*time.Minute {
			t.Errorf("cooldown %s after the use, want 5m", got)
		}
		if deliveryBot.CanCast(sim, enh.CurrentTarget) {
			t.Error("Everlook Delivery Bot is ready right after Everlook Pathcarver")
		}
		sim.CurrentTime += 15 * time.Second
		if !deliveryBot.CanCast(sim, enh.CurrentTarget) {
			t.Error("Everlook Delivery Bot still not ready 15 sec after Everlook Pathcarver")
		}

		for range 999 {
			sim.CurrentTime += 5 * time.Minute
			use.Cast(sim, enh.CurrentTarget)
		}

		hitTargets := 0
		for _, target := range sim.Encounter.TargetUnits {
			m := use.SpellMetrics()[target.UnitIndex]
			if m.Casts+m.Hits+m.Crits+m.Misses == 0 {
				continue
			}
			hitTargets++
			if m.Hits+m.Crits+m.Misses != 1000 {
				t.Errorf("%d targets: %d outcomes on a target from 1000 uses", tc.targets, m.Hits+m.Crits+m.Misses)
			}
			if m.Misses == 0 || m.Crits == 0 {
				t.Errorf("%d targets: %d misses and %d crits in 1000 uses, want some of each", tc.targets, m.Misses, m.Crits)
			}
			wantHit := tc.each * float64(m.Hits)
			wantCrit := tc.each * 1.5 * float64(m.Crits)
			if math.Abs(m.TotalCritDamage-wantCrit) > 1e-6 || math.Abs(m.TotalDamage-wantHit-wantCrit) > 1e-6 {
				t.Errorf("%d targets: %d hits and %d crits dealt %.2f (%.2f on crits), want %.2f a hit",
					tc.targets, m.Hits, m.Crits, m.TotalDamage, m.TotalCritDamage, tc.each)
			}
		}
		if hitTargets != tc.hit {
			t.Errorf("%d targets: %d took damage, want %d", tc.targets, hitTargets, tc.hit)
		}
	}
}

// The cloud of Chained Essence of Eranikus stays where we drop it and reaches 6 yd (user ruling
// 2027-01-01): up to there every enemy takes its 9 ticks, and from further away nobody is hit and
// the rotation never presses it.
func TestForeverChainedEssenceOfEranikusRange(t *testing.T) {
	for _, tc := range []struct {
		distance float64
		reaches  bool
	}{
		{5, true}, {6, true}, {6.5, false}, {20, false},
	} {
		sim, enh := newTrinketSimWith(t, func(request *proto.RaidSimRequest) {
			request.Raid.Parties[0].Players[0].DistanceFromTarget = tc.distance
		}, 2, 30, common.ChainedEssenceOfEranikus)
		use := enh.GetMajorCooldown(core.ActionID{ItemID: common.ChainedEssenceOfEranikus})
		cloud := enh.GetSpell(core.ActionID{SpellID: 1300240})
		if got := use.ShouldActivate(sim, enh.GetCharacter()); got != tc.reaches {
			t.Errorf("%g yd: the rotation wants the use: %t, want %t", tc.distance, got, tc.reaches)
		}
		at(sim, 1, func(sim *core.Simulation) {
			if !use.Spell.Cast(sim, enh.CurrentTarget) {
				t.Errorf("%g yd: the use didn't cast", tc.distance)
			}
		})
		runSim(sim)
		for _, target := range sim.Encounter.TargetUnits {
			m := cloud.SpellMetrics()[target.UnitIndex]
			if ticks := m.Ticks + m.CritTicks; ticks != core.TernaryInt32(tc.reaches, 9, 0) {
				t.Errorf("%g yd: %s took %d ticks, want 9 in reach and 0 out of it", tc.distance, target.Label, ticks)
			}
		}
	}
}

// Chained Essence of Eranikus' cloud ticks 140 Nature on every enemy every 2 sec, 9 times
// before it ends at 20 sec. The ticks can crit (210). It has a 10 min cooldown and puts the
// other burst trinkets on a 20 sec cooldown.
func TestForeverChainedEssenceOfEranikus(t *testing.T) {
	sim, enh := newTrinketSim(t, 3, 30, common.ChainedEssenceOfEranikus, 274760)
	use := enh.GetSpell(core.ActionID{ItemID: common.ChainedEssenceOfEranikus})
	cloud := enh.GetSpell(core.ActionID{SpellID: 1300240})
	if use == nil || cloud == nil {
		t.Fatal("no Chained Essence of Eranikus use or cloud")
	}
	if enh.GetMajorCooldown(use.ActionID) == nil {
		t.Fatal("Chained Essence of Eranikus is not a major cooldown, so the rotation won't use it")
	}
	deliveryBot := enh.GetSpell(core.ActionID{ItemID: 274760})

	at(sim, 1, func(sim *core.Simulation) {
		if !use.Cast(sim, enh.CurrentTarget) {
			t.Fatal("Chained Essence of Eranikus didn't cast")
		}
		if got := use.CD.TimeToReady(sim); got != 10*time.Minute {
			t.Errorf("cooldown %s after the use, want 10m", got)
		}
	})
	at(sim, 20.9, func(sim *core.Simulation) {
		if deliveryBot.CanCast(sim, enh.CurrentTarget) {
			t.Error("Everlook Delivery Bot is ready 19.9 sec after Chained Essence of Eranikus")
		}
	})
	at(sim, 21, func(sim *core.Simulation) {
		if !deliveryBot.CanCast(sim, enh.CurrentTarget) {
			t.Error("Everlook Delivery Bot still not ready 20 sec after Chained Essence of Eranikus")
		}
	})
	runSim(sim)

	clouded := 0
	for _, target := range sim.Encounter.TargetUnits {
		m := cloud.SpellMetrics()[target.UnitIndex]
		if m.Misses > 0 {
			continue
		}
		clouded++
		if ticks := m.Ticks + m.ResistedTicks + m.CritTicks + m.ResistedCritTicks; ticks != 9 {
			t.Errorf("%s took %d ticks, want 9", target.Label, ticks)
		}
		if m.TotalTickDamage <= 0 || m.TotalTickDamage > 9*210 {
			t.Errorf("%s took %.1f from the cloud, want more than 0 and up to 9 * 210", target.Label, m.TotalTickDamage)
		}
	}
	if clouded == 0 {
		t.Error("the cloud missed every target")
	}
}

// Linken's Boomerang's use deals 113 to 187 Physical damage. It can't miss or crit, has a 3 min
// cooldown and puts the other burst trinkets on a 10 sec cooldown.
func TestForeverLinkensBoomerang(t *testing.T) {
	sim, enh := newTrinketSim(t, 1, 1000000, common.LinkensBoomerang, common.EverlookPathcarver)
	use := enh.GetSpell(core.ActionID{ItemID: common.LinkensBoomerang})
	if use == nil {
		t.Fatal("no Linken's Boomerang use")
	}
	if enh.GetMajorCooldown(use.ActionID) == nil {
		t.Fatal("Linken's Boomerang is not a major cooldown, so the rotation won't use it")
	}
	pathcarver := enh.GetSpell(core.ActionID{ItemID: common.EverlookPathcarver})

	if !use.Cast(sim, enh.CurrentTarget) {
		t.Fatal("Linken's Boomerang didn't cast")
	}
	if got := use.CD.TimeToReady(sim); got != 3*time.Minute {
		t.Errorf("cooldown %s after the use, want 3m", got)
	}
	if pathcarver.CanCast(sim, enh.CurrentTarget) {
		t.Error("Everlook Pathcarver is ready right after Linken's Boomerang")
	}
	sim.CurrentTime += 10 * time.Second
	if !pathcarver.CanCast(sim, enh.CurrentTarget) {
		t.Error("Everlook Pathcarver still not ready 10 sec after Linken's Boomerang")
	}

	for range 999 {
		sim.CurrentTime += 3 * time.Minute
		use.Cast(sim, enh.CurrentTarget)
	}
	m := use.SpellMetrics()[enh.CurrentTarget.UnitIndex]
	if m.Hits != 1000 || m.Crits != 0 || m.Misses != 0 {
		t.Errorf("%d hits, %d crits and %d misses from 1000 uses, want 1000 hits", m.Hits, m.Crits, m.Misses)
	}
	if avg := m.TotalDamage / 1000; math.Abs(avg-150) > 3 {
		t.Errorf("%.2f damage a use, want about 150", avg)
	}
}

// Cloak of Fire's use burns every enemy for 25 Fire every 5 sec, 3 times. The ticks can't miss
// or crit. It has a 2 min cooldown and shares none with the trinkets.
func TestForeverCloakOfFire(t *testing.T) {
	sim, enh := newTrinketSimWith(t, func(request *proto.RaidSimRequest) {
		player := request.Raid.Parties[0].Players[0]
		player.Equipment.Items[proto.ItemSlot_ItemSlotBack].Id = common.CloakOfFire
	}, 3, 60, common.EverlookPathcarver)
	use := enh.GetSpell(core.ActionID{ItemID: common.CloakOfFire})
	if use == nil {
		t.Fatal("no Cloak of Fire use")
	}
	if enh.GetMajorCooldown(use.ActionID) == nil {
		t.Fatal("Cloak of Fire is not a major cooldown, so the rotation won't use it")
	}
	burn := enh.GetSpell(core.ActionID{SpellID: 18374})
	pathcarver := enh.GetSpell(core.ActionID{ItemID: common.EverlookPathcarver})

	at(sim, 1, func(sim *core.Simulation) {
		if !use.Cast(sim, enh.CurrentTarget) {
			t.Fatal("Cloak of Fire didn't cast")
		}
		if got := use.CD.TimeToReady(sim); got != 2*time.Minute {
			t.Errorf("cooldown %s after the use, want 2m", got)
		}
		if !pathcarver.CanCast(sim, enh.CurrentTarget) {
			t.Error("Everlook Pathcarver isn't ready after Cloak of Fire")
		}
	})
	runSim(sim)

	for _, target := range sim.Encounter.TargetUnits {
		m := burn.SpellMetrics()[target.UnitIndex]
		if m.Misses != 0 || m.Ticks+m.ResistedTicks != 3 || m.CritTicks+m.ResistedCritTicks != 0 {
			t.Errorf("%s: %d misses, %d ticks and %d crit ticks, want 3 ticks", target.Label, m.Misses, m.Ticks+m.ResistedTicks, m.CritTicks+m.ResistedCritTicks)
		}
		if m.TotalTickDamage <= 0 || m.TotalTickDamage > 75 {
			t.Errorf("%s took %.1f, want more than 0 and up to 3 * 25", target.Label, m.TotalTickDamage)
		}
	}
}

// Cannonball Runner's cannon fires 6 shots of 85 to 139 Holy, the first 1.3 sec after the use and
// then one every 1.625 sec, at every enemy. Undead take twice as much. 0.5% of the shots crit
// for double damage.
func TestForeverCannonballRunner(t *testing.T) {
	sim, enh := newTrinketSim(t, 3, 300, common.CannonballRunner)
	use := enh.GetSpell(core.ActionID{ItemID: common.CannonballRunner})
	fire := enh.GetSpell(core.ActionID{SpellID: 17501})
	if use == nil || fire == nil {
		t.Fatal("no Cannonball Runner use or Cannon Fire")
	}
	if use.CD.Duration != 5*time.Minute {
		t.Errorf("Cannonball Runner cooldown %v, want 5m", use.CD.Duration)
	}
	use.Cast(sim, enh.CurrentTarget)
	shots := func() int32 {
		var n int32
		for _, m := range fire.SpellMetrics() {
			n += m.Hits + m.Crits
		}
		return n
	}
	for end := 1250 * time.Millisecond; sim.CurrentTime < end && !sim.Step(); {
	}
	if got := shots(); got != 0 {
		t.Errorf("%d shots in the first 1.25 sec, want 0", got)
	}
	for end := 10 * time.Second; sim.CurrentTime < end && !sim.Step(); {
	}
	if got := shots(); got != 6*3 {
		t.Errorf("%d shots on 3 targets in 10 sec, want 18", got)
	}

	for _, tc := range []struct {
		mobType proto.MobType
		mean    float64
	}{
		{proto.MobType_MobTypeUnknown, 112},
		{proto.MobType_MobTypeUndead, 224},
	} {
		sim, enh := newTrinketSimWith(t, withMobType(tc.mobType), 1, 100, common.CannonballRunner)
		fire := enh.GetSpell(core.ActionID{SpellID: 17501})
		target := enh.CurrentTarget
		for range 4000 {
			fire.Cast(sim, target)
		}
		m := fire.SpellMetrics()[target.UnitIndex]
		if got := m.TotalDamage / float64(m.Hits+2*m.Crits); math.Abs(got-tc.mean) > tc.mean*0.02 {
			t.Errorf("vs %s: %.1f a shot before crits, want about %.0f", tc.mobType, got, tc.mean)
		}
		// 4000 shots at 0.5% is 20 crits, with a standard deviation of about 4.5.
		if m.Crits < 6 || m.Crits > 34 {
			t.Errorf("vs %s: %d crits in 4000 shots, want about 20", tc.mobType, m.Crits)
		}
	}
}
