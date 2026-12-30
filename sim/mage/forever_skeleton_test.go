package mage

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/common/guardians"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
)

// newSkeletonSim is a level 60 mage holding the given off-hand, against an armorless level 63 boss.
func newSkeletonSim(t *testing.T, ruleset proto.Ruleset, offHand int32) (*core.Simulation, *Mage) {
	equipment := &proto.EquipmentSpec{Items: make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)}
	for i := range equipment.Items {
		equipment.Items[i] = &proto.ItemSpec{}
	}
	equipment.Items[proto.ItemSlot_ItemSlotOffHand] = &proto.ItemSpec{Id: offHand}
	target := core.NewDefaultTarget()
	target.Stats[proto.Stat_StatArmor] = 0
	player := &proto.Player{
		Race:      proto.Race_RaceGnome,
		Class:     proto.Class_ClassMage,
		Level:     60,
		Equipment: equipment,
		Spec:      &proto.Player_Mage{Mage: &proto.Mage{Options: &proto.Mage_Options{}}},
		Rotation:  &proto.APLRotation{},
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: 2000, Targets: []*proto.Target{target}},
		SimOptions: &proto.SimOptions{Ruleset: ruleset, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	return sim, sim.Raid.Parties[0].Players[0].(*Mage)
}

func summonedSkeleton(mage *Mage) *guardians.SummonedSkeleton {
	for _, pet := range mage.PetAgents {
		if skeleton, ok := pet.(*guardians.SummonedSkeleton); ok {
			return skeleton
		}
	}
	return nil
}

// Ancient Cornerstone Grimoire and Book of the Dead put up a skeleton for 60 sec on a 15 min
// cooldown, off the GCD, that swings every 2.0 sec for 125 to 165 with a level 60 creature's table
// on a level 63 boss (user ruling 2026-12-30, Forever's Warcraft Logs). Only under Forever.
func TestMageSummonedSkeleton(t *testing.T) {
	for _, item := range []int32{guardians.AncientCornerstoneGrimoire, guardians.BookOfTheDead} {
		sim, mage := newSkeletonSim(t, proto.Ruleset_RulesetForever, item)
		use := mage.GetSpell(core.ActionID{ItemID: item})
		skeleton := summonedSkeleton(mage)
		if use == nil || skeleton == nil {
			t.Fatalf("%d: no use or no skeleton", item)
		}
		if use.CD.Duration != 15*time.Minute || use.DefaultCast.GCD != 0 {
			t.Errorf("%d: cooldown %v, GCD %v, want 15m and none", item, use.CD.Duration, use.DefaultCast.GCD)
		}
		for range 10 {
			start := sim.CurrentTime
			use.CD.Reset()
			use.Cast(sim, mage.CurrentTarget)
			for sim.CurrentTime < start+30*time.Second && !sim.Step() {
			}
			if !skeleton.IsEnabled() {
				t.Fatalf("%d: no skeleton 30 sec after the use", item)
			}
			for sim.CurrentTime < start+61*time.Second && !sim.Step() {
			}
			if skeleton.IsEnabled() {
				t.Fatalf("%d: skeleton still up 61 sec after the use", item)
			}
		}
		m := skeleton.AutoAttacks.MHAuto().SpellMetrics()[mage.CurrentTarget.UnitIndex]
		// A 2.0 sec swing for 60 sec is 30 or 31 swings a summon.
		if m.Casts < 300 || m.Casts > 310 {
			t.Errorf("%d: %d swings in 10 summons, want 300 to 310", item, m.Casts)
		}
		// Hits excludes glances here.
		if got := (m.TotalDamage - m.TotalCritDamage - m.TotalGlanceDamage) / float64(m.Hits); math.Abs(got-145) > 145*0.03 {
			t.Errorf("%d: normal hit %.1f, want about 145", item, got)
		}
		// The level 63 boss glances 40% of a level 60 creature's swings (logs 64 of 162).
		if share := float64(m.Glances) / float64(m.Casts); share < 0.33 || share > 0.47 {
			t.Errorf("%d: %.1f%% glances, want about 40%%", item, share*100)
		}
	}

	// Classic keeps the use unmodelled.
	_, mage := newSkeletonSim(t, proto.Ruleset_RulesetClassic, guardians.AncientCornerstoneGrimoire)
	if mage.GetSpell(core.ActionID{ItemID: guardians.AncientCornerstoneGrimoire}) != nil {
		t.Error("Classic: the Grimoire has a use")
	}
}

// The skeleton crits 5% base, which a level 63 boss cuts to 2%: its crit is all base crit, so only
// the 3% of the defense gap comes off, not the 1.8% aura crit suppression. It walks from the caster
// to the target, swinging first 1.5 sec after the summon, each summon (user ruling 2026-12-30,
// Forever's Warcraft Logs: crit 1.74% and 2.16% at level 63, first swing a median 1.35 sec in).
func TestMageSummonedSkeletonCritAndFirstSwing(t *testing.T) {
	sim, mage := newSkeletonSim(t, proto.Ruleset_RulesetForever, guardians.AncientCornerstoneGrimoire)
	use := mage.GetSpell(core.ActionID{ItemID: guardians.AncientCornerstoneGrimoire})
	skeleton := summonedSkeleton(mage)
	target := mage.CurrentTarget
	if target.Level != 63 {
		t.Fatalf("target level %d, want 63", target.Level)
	}
	table := skeleton.AttackTables[target.UnitIndex][proto.CastType_CastTypeMainHand]
	if got := skeleton.AutoAttacks.MHAuto().PhysicalCritChance(table); math.Abs(got-0.02) > 1e-9 {
		t.Errorf("crit chance on the level 63 boss %.4f, want 0.02", got)
	}

	for i := range 3 {
		start := sim.CurrentTime
		use.CD.Reset()
		use.Cast(sim, target)
		if got, want := skeleton.AutoAttacks.NextAttackAt(), start+guardians.SummonedSkeletonFirstSwing; got != want {
			t.Errorf("summon %d: first swing at %v, want %v", i, got, want)
		}
		swings := func() int32 { return skeleton.AutoAttacks.MHAuto().SpellMetrics()[target.UnitIndex].Casts }
		before := swings()
		for sim.CurrentTime < start+1400*time.Millisecond && !sim.Step() {
		}
		if swings() != before {
			t.Errorf("summon %d: swung before its walk was done", i)
		}
		for sim.CurrentTime < start+1600*time.Millisecond && !sim.Step() {
		}
		if swings() != before+1 {
			t.Errorf("summon %d: %d swings by 1.6 sec, want 1", i, swings()-before)
		}
		for sim.CurrentTime < start+61*time.Second && !sim.Step() {
		}
	}
}
