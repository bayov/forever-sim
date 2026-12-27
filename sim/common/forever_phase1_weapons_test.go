//go:build with_db

package common_test

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/common"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
)

// A level 60 talentless Forever hunter holding ranged, against targets level 63 bosses.
func newForeverHunterWith(t *testing.T, ranged int32, targets int) (*core.Simulation, *core.Character) {
	t.Helper()
	specs := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range specs {
		specs[i] = &proto.ItemSpec{}
	}
	specs[proto.ItemSlot_ItemSlotMainHand].Id = 19352 // Chromatically Tempered Sword, no effect
	specs[proto.ItemSlot_ItemSlotRanged].Id = ranged
	player := &proto.Player{
		Class:     proto.Class_ClassHunter,
		Race:      proto.Race_RaceHuman,
		Level:     60,
		Equipment: &proto.EquipmentSpec{Items: specs},
		Spec: &proto.Player_Hunter{Hunter: &proto.Hunter{Options: &proto.Hunter_Options{
			PetType: proto.Hunter_Options_PetNone,
		}}},
		Rotation: &proto.APLRotation{},
	}
	encounterTargets := make([]*proto.Target, targets)
	for i := range encounterTargets {
		encounterTargets[i] = core.NewDefaultTarget()
	}
	s := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: 600, Targets: encounterTargets},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	s.Reset()
	s.PrePull()
	return s, s.Raid.Parties[0].Players[0].GetCharacter()
}

// The ranged weapons' procs roll on shots, at the procs per minute of the 2026-12-27 ruling priced on
// the bow's speed, and never on melee swings: Buriza-Do Kyanon 3 (wowsims/forever's EV-0314) and
// Featherstorm Longbow 1.95.
func TestForeverPhase1RangedProcRates(t *testing.T) {
	const n = 40000
	for _, c := range []struct {
		name  string
		item  int32
		spell int32
		ppm   float64
	}{
		{"Buriza-Do Kyanon", common.BurizaDoKyanon, 1309005, 3},
		{"Featherstorm Longbow", common.FeatherstormLongbow, 1306765, 1.95},
	} {
		s, ch := newForeverHunterWith(t, c.item, 1)
		proc := ch.GetSpell(core.ActionID{SpellID: c.spell})
		if proc == nil {
			t.Fatalf("%s: no proc spell %d", c.name, c.spell)
		}
		target := s.GetTargetUnit(0)
		casts := func() int32 { return proc.SpellMetrics()[target.UnitIndex].Casts }
		for range n {
			ch.OnSpellHitDealt(s, ch.AutoAttacks.MHAuto(), &core.SpellResult{Target: target, Outcome: core.OutcomeHit})
		}
		if got := casts(); got != 0 {
			t.Errorf("%s: %d procs from melee swings, want none", c.name, got)
		}
		for range n {
			ch.OnSpellHitDealt(s, ch.AutoAttacks.RangedAuto(), &core.SpellResult{Target: target, Outcome: core.OutcomeHit})
		}
		want := c.ppm * ch.AutoAttacks.Ranged().SwingSpeed / 60 * n
		if got := float64(casts()); math.Abs(got-want) > 4*math.Sqrt(want) {
			t.Errorf("%s: %.0f procs from %d shots, want about %.0f (%.2f PPM)", c.name, got, n, want, c.ppm)
		}
	}
}

// Buriza-Do Spike strikes up to 3 times, each time an enemy other than the one it struck last: one
// enemy takes one strike, two take A, B, A, and three take A, B, C (wowsims/forever's EV-0314).
func TestForeverBurizaDoKyanonChain(t *testing.T) {
	for _, c := range []struct {
		targets int
		strikes []int32
	}{
		{1, []int32{1}},
		{2, []int32{2, 1}},
		{3, []int32{1, 1, 1}},
	} {
		s, ch := newForeverHunterWith(t, common.BurizaDoKyanon, c.targets)
		spike := ch.GetSpell(core.ActionID{SpellID: 1309005})
		spike.Cast(s, s.GetTargetUnit(0))
		for i, want := range c.strikes {
			m := spike.SpellMetrics()[s.GetTargetUnit(int32(i)).UnitIndex]
			if got := m.Hits + m.Crits + m.Misses; got != want {
				t.Errorf("%d targets: target %d took %d strikes, want %d", c.targets, i, got, want)
			}
		}
	}
}

// Buriza-Do Spike misses a level 63 boss at the spell table's miss less the wearer's ranged hit, so
// hit lowers it and spell hit doesn't, and crits at the wearer's ranged crit for 1.5 times a hit
// (wowsims/forever's EV-0314).
func TestForeverBurizaDoKyanonHitTable(t *testing.T) {
	const n = 20000
	for _, c := range []struct {
		name  string
		stat  stats.Stat
		value float64
		hit   float64 // the hit chance it gives the spike
	}{
		{"ranged hit", stats.MeleeHit, 9 * core.MeleeHitRatingPerHitChance, 0.09},
		{"spell hit", stats.SpellHit, 9 * core.SpellHitRatingPerHitChance, 0},
	} {
		s, ch := newForeverHunterWith(t, common.BurizaDoKyanon, 1)
		ch.AddStatDynamic(s, c.stat, c.value)
		ch.AddStatDynamic(s, stats.MeleeCrit, 30*core.CritRatingPerCritChance)
		spike := ch.GetSpell(core.ActionID{SpellID: 1309005})
		target := s.GetTargetUnit(0)
		attackTable := ch.AttackTables[target.UnitIndex][proto.CastType_CastTypeRanged]
		for range n {
			spike.Cast(s, target)
		}
		m := spike.SpellMetrics()[target.UnitIndex]
		wantMiss := attackTable.BaseSpellMissChance - c.hit
		if got := float64(m.Misses) / n; math.Abs(got-wantMiss) > 4*math.Sqrt(wantMiss*(1-wantMiss)/n) {
			t.Errorf("%s: %.4f of strikes miss, want %.4f", c.name, got, wantMiss)
		}
		landed := float64(m.Hits + m.Crits)
		wantCrit := spike.PhysicalCritChance(attackTable)
		if got := float64(m.Crits) / landed; math.Abs(got-wantCrit) > 4*math.Sqrt(wantCrit*(1-wantCrit)/landed) {
			t.Errorf("%s: %.4f of landed strikes crit, want %.4f", c.name, got, wantCrit)
		}
		if got := spike.CritMultiplier(attackTable); got != 1.5 {
			t.Errorf("%s: crits for %v times a hit, want 1.5", c.name, got)
		}
	}
}

// Amalgamation Splitter's Split ticks 5 times, every sec, for 14, or 42 from in front of the target,
// and its ticks crit (user ruling 2026-12-27; wowsims/forever's EV-0299 for the front bonus).
func TestForeverAmalgamationSplitter(t *testing.T) {
	for _, c := range []struct {
		inFront bool
		tick    float64
	}{{false, 14}, {true, 42}} {
		s, ch := newWarriorWith(t, proto.Ruleset_RulesetForever, common.AmalgamationSplitter, proto.MobFamily_MobFamilyUnknown)
		ch.PseudoStats.InFrontOfTarget = c.inFront
		split := ch.GetSpell(core.ActionID{SpellID: 1308463})
		if split == nil {
			t.Fatal("no Split")
		}
		target := s.GetTargetUnit(0)
		dot := split.Dot(target)
		if dot.NumberOfTicks != 5 || dot.TickLength != time.Second {
			t.Errorf("%d ticks every %v, want 5 every 1s", dot.NumberOfTicks, dot.TickLength)
		}
		dot.Apply(s)
		if dot.SnapshotBaseDamage != c.tick {
			t.Errorf("in front %v: ticks for %v, want %v", c.inFront, dot.SnapshotBaseDamage, c.tick)
		}

		ch.AddStatDynamic(s, stats.SpellCrit, 50*core.SpellCritRatingPerCritChance)
		const n = 4000
		for range n {
			dot.TickOnce(s)
		}
		if crits := float64(split.SpellMetrics()[target.UnitIndex].CritTicks) / n; math.Abs(crits-0.5) > 0.05 {
			t.Errorf("in front %v: %.3f of ticks crit, want about 0.5", c.inFront, crits)
		}
	}
}

// Yjn'raathma's proc deals its Frost everywhere, and its Fire with it only in Snowy areas.
func TestForeverYjnraathmaSnow(t *testing.T) {
	for _, terrain := range []proto.OutdoorTerrain{proto.OutdoorTerrain_OutdoorTerrainNone, proto.OutdoorTerrain_OutdoorTerrainSnow} {
		specs := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
		for i := range specs {
			specs[i] = &proto.ItemSpec{}
		}
		specs[proto.ItemSlot_ItemSlotMainHand].Id = common.Yjnraathma
		player := &proto.Player{
			Race:      proto.Race_RaceHuman,
			Class:     proto.Class_ClassWarrior,
			Level:     60,
			Equipment: &proto.EquipmentSpec{Items: specs},
			Spec:      &proto.Player_Warrior{Warrior: &proto.Warrior{Options: &proto.Warrior_Options{}}},
			Rotation:  &proto.APLRotation{},
		}
		s := core.NewSim(&proto.RaidSimRequest{
			Raid: core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter: &proto.Encounter{Duration: 600, Targets: []*proto.Target{core.NewDefaultTarget()},
				OutdoorTerrain: terrain},
			SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
		}, simsignals.CreateSignals())
		s.Reset()
		s.PrePull()
		ch := s.Raid.Parties[0].Players[0].GetCharacter()
		target := s.GetTargetUnit(0)
		frost := ch.GetSpell(core.ActionID{SpellID: 1306933})
		fire := ch.GetSpell(core.ActionID{SpellID: 1306934})
		if frost == nil {
			t.Fatalf("%v: no Frost", terrain)
		}
		if (fire != nil) != (terrain == proto.OutdoorTerrain_OutdoorTerrainSnow) {
			t.Fatalf("%v: Fire registered %v", terrain, fire != nil)
		}
		frost.Cast(s, target)
		if fire != nil && fire.SpellMetrics()[target.UnitIndex].Casts != 1 {
			t.Errorf("%v: a Frost proc cast %d Fire, want 1", terrain, fire.SpellMetrics()[target.UnitIndex].Casts)
		}
	}
}
