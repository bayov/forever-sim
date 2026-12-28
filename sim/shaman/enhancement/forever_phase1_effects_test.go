package enhancement

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/common"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
	"github.com/wowsims/classic/sim/shaman"
	googleProto "google.golang.org/protobuf/proto"
)

func withMobType(mobType proto.MobType) func(*proto.RaidSimRequest) {
	return func(request *proto.RaidSimRequest) {
		for _, target := range request.Encounter.Targets {
			target.MobType = mobType
			target.Level = 60
		}
	}
}

func withSetups(setups ...func(*proto.RaidSimRequest)) func(*proto.RaidSimRequest) {
	return func(request *proto.RaidSimRequest) {
		for _, setup := range setups {
			setup(request)
		}
	}
}

// The Phase 1 chances on hit and the fixed Deathbringer deal their Forever tooltip's range, three
// times as much against the creatures they name.
func TestForeverPhase1ProcHits(t *testing.T) {
	for _, tc := range []struct {
		name     string
		weapon   int32
		procID   int32
		mobType  proto.MobType
		min, max float64
	}{
		{"Abysswalker Greathammer", common.AbysswalkerGreathammer, 1307940, proto.MobType_MobTypeUnknown, 151.2, 184.8},
		{"Abysswalker Greathammer", common.AbysswalkerGreathammer, 1307940, proto.MobType_MobTypeUndead, 3 * 151.2, 3 * 184.8},
		{"Abysswalker Greathammer", common.AbysswalkerGreathammer, 1307940, proto.MobType_MobTypeDemon, 3 * 151.2, 3 * 184.8},
		{"Secare'alas", common.SecarealasEdgeOfShattering, 1307696, proto.MobType_MobTypeDragonkin, 3 * 50.9, 3 * 71.1},
		{"Deathbringer", common.Deathbringer, 1305398, proto.MobType_MobTypeUnknown, 105, 175},
	} {
		sim, enh := newTrinketSimWith(t, withItems(map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotMainHand: tc.weapon},
			withMobType(tc.mobType)), 1, 100)
		proc := enh.GetSpell(core.ActionID{SpellID: tc.procID})
		if proc == nil {
			t.Fatalf("%s has no proc %d", tc.name, tc.procID)
		}
		target := enh.CurrentTarget
		for range 2000 {
			proc.Cast(sim, target)
		}
		m := proc.SpellMetrics()[target.UnitIndex]
		hits := float64(m.Hits) + 1.5*float64(m.Crits)
		mean := m.TotalDamage / hits
		if want := (tc.min + tc.max) / 2; math.Abs(mean-want) > want*0.03 {
			t.Errorf("%s vs %s: %.1f a hit on average, want about %.1f", tc.name, tc.mobType, mean, want)
		}
	}

	// Classic's Deathbringer keeps its own spell.
	_, classic := newTrinketSimWith(t, withItems(map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotMainHand: common.Deathbringer}, classicRuleset), 1, 100)
	if classic.GetSpell(core.ActionID{SpellID: 18138}) == nil || classic.GetSpell(core.ActionID{SpellID: 1305398}) != nil {
		t.Error("Classic Deathbringer should cast 18138 only")
	}
}

// Eskhandar's Right Claw: 10% attack speed for 6 sec under Forever, 30% for 5 sec in Classic.
func TestForeverEskhandarsRightClaw(t *testing.T) {
	for _, tc := range []struct {
		setup    func(*proto.RaidSimRequest)
		duration time.Duration
		speed    float64
	}{
		{nil, 6 * time.Second, 1.1},
		{classicRuleset, 5 * time.Second, 1.3},
	} {
		sim, enh := newTrinketSimWith(t, withItems(map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotMainHand: common.EskhandarsRightClaw},
			withSetups(func(*proto.RaidSimRequest) {}, func(r *proto.RaidSimRequest) {
				if tc.setup != nil {
					tc.setup(r)
				}
			})), 1, 100)
		aura := enh.GetAura("Eskhandar's Rage")
		if aura == nil {
			t.Fatal("no Eskhandar's Rage")
		}
		before := enh.PseudoStats.MeleeSpeedMultiplier
		aura.Activate(sim)
		if aura.Duration != tc.duration || math.Abs(enh.PseudoStats.MeleeSpeedMultiplier/before-tc.speed) > 1e-9 {
			t.Errorf("Eskhandar's Rage: %v and x%.2f, want %v and x%.2f", aura.Duration, enh.PseudoStats.MeleeSpeedMultiplier/before, tc.duration, tc.speed)
		}
	}
}

// The creature type bonuses: attack power and spell damage against one creature type, Forever's
// 2026-12-18 tooltip values.
func TestForeverPhase1MobTypePower(t *testing.T) {
	for _, tc := range []struct {
		name             string
		slot             proto.ItemSlot
		item             int32
		mobType          proto.MobType
		spell            bool
		forever, classic float64
	}{
		{"Abysswalker Greathammer", proto.ItemSlot_ItemSlotMainHand, common.AbysswalkerGreathammer, proto.MobType_MobTypeUndead, false, 36, 0},
		{"Sky-Shorn Bracers", proto.ItemSlot_ItemSlotWrist, common.SkyShornBracers, proto.MobType_MobTypeDragonkin, false, 39, 39},
		{"Counterattack Lodestone", proto.ItemSlot_ItemSlotTrinket1, common.CounterattackLodestone, proto.MobType_MobTypeMechanical, false, 30, 0},
		{"Bonecrusher", proto.ItemSlot_ItemSlotMainHand, common.Bonecrusher, proto.MobType_MobTypeUndead, false, 30, 0},
		{"Royal Seal of Eldre'Thalas", proto.ItemSlot_ItemSlotTrinket1, common.RoyalSealOfEldreThalas, proto.MobType_MobTypeDemon, true, 18, 0},
		{"Demon Worshipper's Necklace", proto.ItemSlot_ItemSlotNeck, common.DemonWorshippersNecklace, proto.MobType_MobTypeDemon, true, 11, 11},
		{"Eskhandar's Pelt", proto.ItemSlot_ItemSlotBack, common.EskhandarsPelt, proto.MobType_MobTypeHumanoid, false, 15, 0},
		{"Flickerstep Treads", proto.ItemSlot_ItemSlotFeet, common.FlickerstepTreads, proto.MobType_MobTypeElemental, false, 33, 33},
		{"Webwoven Sash", proto.ItemSlot_ItemSlotWaist, common.WebwovenSash, proto.MobType_MobTypeBeast, true, 28, 28},
		{"Eventide Blade", proto.ItemSlot_ItemSlotMainHand, common.EventideBlade, proto.MobType_MobTypeUndead, true, 26, 26},
	} {
		for _, ruleset := range []proto.Ruleset{proto.Ruleset_RulesetForever, proto.Ruleset_RulesetClassic} {
			_, enh := newTrinketSimWith(t, withItems(map[proto.ItemSlot]int32{tc.slot: tc.item}, withMobType(tc.mobType),
				func(r *proto.RaidSimRequest) { r.SimOptions.Ruleset = ruleset }), 1, 10)
			at := enh.AttackTables[enh.CurrentTarget.UnitIndex][proto.CastType_CastTypeMainHand]
			got := core.Ternary(tc.spell, at.BonusSpellDamageTaken, at.BonusAttackPowerTaken)
			want := core.Ternary(ruleset == proto.Ruleset_RulesetForever, tc.forever, tc.classic)
			if got != want {
				t.Errorf("%s %s: %.0f, want %.0f", ruleset, tc.name, got, want)
			}
		}
	}
}

// The Phase 1 equips that grow in snow, water or haunted areas.
func TestForeverPhase1TerrainEquips(t *testing.T) {
	for _, tc := range []struct {
		slot    proto.ItemSlot
		item    int32
		stat    stats.Stat
		terrain proto.OutdoorTerrain
		extra   float64
	}{
		{proto.ItemSlot_ItemSlotLegs, common.LegguardsOfBitterCold, stats.MeleeCrit, proto.OutdoorTerrain_OutdoorTerrainSnow, 1 * core.CritRatingPerCritChance},
		{proto.ItemSlot_ItemSlotFeet, common.Snowrunners, stats.SpellPower, proto.OutdoorTerrain_OutdoorTerrainSnow, 21},
		{proto.ItemSlot_ItemSlotFeet, common.StillwaterStriders, stats.SpellCrit, proto.OutdoorTerrain_OutdoorTerrainWater, 1 * core.SpellCritRatingPerCritChance},
		{proto.ItemSlot_ItemSlotFinger1, common.LoopOfLingeringEchoes, stats.AttackPower, proto.OutdoorTerrain_OutdoorTerrainHaunted, 12},
		{proto.ItemSlot_ItemSlotHead, common.PhantomspeakerMask, stats.SpellPower, proto.OutdoorTerrain_OutdoorTerrainHaunted, 6},
		{proto.ItemSlot_ItemSlotHead, common.PhantomspeakerMask, stats.HealingPower, proto.OutdoorTerrain_OutdoorTerrainHaunted, 12},
	} {
		items := map[proto.ItemSlot]int32{tc.slot: tc.item}
		_, base := newTrinketSimWith(t, withItems(items), 1, 10)
		for _, terrain := range []proto.OutdoorTerrain{proto.OutdoorTerrain_OutdoorTerrainSnow, proto.OutdoorTerrain_OutdoorTerrainWater,
			proto.OutdoorTerrain_OutdoorTerrainHaunted} {
			_, enh := newTrinketSimWith(t, withItems(items, inTerrain(terrain)), 1, 10)
			want := core.TernaryFloat64(terrain == tc.terrain, tc.extra, 0)
			if got := enh.GetStat(tc.stat) - base.GetStat(tc.stat); math.Abs(got-want) > 1e-6 {
				t.Errorf("item %d in %s: %.2f more %s, want %.2f", tc.item, terrain, got, tc.stat.StatName(), want)
			}
		}
	}
}

// Totem of Elders (user ruling 2026-12-28, Forever's Warcraft Logs): each Fire Nova hit that deals
// damage on a target with our Flame Shock moves the shock's end 1 sec later, 3 sec on a Beast, to at
// most 12 sec left after the hit, which shortens a Call of Flame shock hit early. A shock that then
// ends between two ticks deals a whole tick at its end.
func TestForeverTotemOfElders(t *testing.T) {
	for _, c := range []struct {
		name    string
		talents string
		mobType proto.MobType
		hitAt   time.Duration // after the shock
		damage  float64
		end     time.Duration // after the shock
		ticks   int32
	}{
		{"1 sec", stormstrike, proto.MobType_MobTypeUnknown, 4 * time.Second, 100, 13 * time.Second, 5},
		{"3 sec on a Beast", stormstrike, proto.MobType_MobTypeBeast, 4 * time.Second, 100, 15 * time.Second, 5},
		{"capped at 12 sec left", stormstrike, proto.MobType_MobTypeBeast, 1 * time.Second, 100, 13 * time.Second, 5},
		{"no damage", stormstrike, proto.MobType_MobTypeUnknown, 4 * time.Second, 0, 12 * time.Second, 4},
		{"shortens a Call of Flame shock", "000003-000000000001", proto.MobType_MobTypeUnknown, 2 * time.Second, 100, 14 * time.Second, 5},
	} {
		player := newOrcShaman(60, c.talents, &proto.EnhancementShaman_Options{})
		for range proto.ItemSlot_ItemSlotRanged + 1 {
			player.Equipment.Items = append(player.Equipment.Items, &proto.ItemSpec{})
		}
		player.Equipment.Items[proto.ItemSlot_ItemSlotRanged].Id = shaman.TotemOfElders
		target := googleProto.Clone(core.NewDefaultTarget()).(*proto.Target)
		target.MobType = c.mobType
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  &proto.Encounter{Duration: 100, Targets: []*proto.Target{target}},
			SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1, ExactDamage: true},
		}, simsignals.CreateSignals())
		sim.Reset()
		sim.PrePull()
		enh := sim.Raid.Parties[0].Players[0].(*EnhancementShaman)
		advance := func(until time.Duration) {
			sim.AddPendingAction(&core.PendingAction{NextActionAt: until, OnAction: func(*core.Simulation) {}})
			for sim.CurrentTime < until && !sim.Step() {
			}
		}
		unit := enh.CurrentTarget
		flameShock := topRank(t, "Flame Shock", enh.FlameShock)
		dot := flameShock.Dot(unit)
		advance(time.Second)
		start := sim.CurrentTime
		dot.Apply(sim)
		if c.talents != stormstrike && dot.Duration != 21*time.Second {
			t.Fatalf("%s: Flame Shock lasts %v, want 21s with Call of Flame", c.name, dot.Duration)
		}
		advance(start + c.hitAt)
		hit := topRank(t, "Fire Nova hit", enh.FireNovaHits)
		result := hit.NewResult(unit)
		result.Outcome = core.OutcomeHit
		result.Damage = c.damage
		hit.DealDamage(sim, result)
		if got := dot.ExpiresAt() - start; got != c.end {
			t.Errorf("%s: Flame Shock ends %v after it went up, want %v", c.name, got, c.end)
		}
		advance(start + c.end + time.Millisecond)
		if dot.IsActive() {
			t.Errorf("%s: Flame Shock still up after its end", c.name)
		}
		if got := flameShock.SpellMetrics()[unit.UnitIndex].Ticks; got != c.ticks {
			t.Errorf("%s: Flame Shock ticked %d times, want %d", c.name, got, c.ticks)
		}
	}
}

// Totem of The Undergrove: a shock cast against an Undead takes 0.5 sec off Stormstrike's
// cooldown, and does nothing against other targets.
func TestForeverTotemOfTheUndergrove(t *testing.T) {
	for _, tc := range []struct {
		mobType proto.MobType
		cut     time.Duration
	}{
		{proto.MobType_MobTypeUndead, 500 * time.Millisecond},
		{proto.MobType_MobTypeUnknown, 0},
	} {
		sim, enh := newTrinketSimWith(t, withItems(map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotRanged: shaman.TotemOfTheUndergrove},
			withMobType(tc.mobType)), 1, 100)
		enh.Stormstrike.CD.Use(sim)
		before := enh.Stormstrike.CD.ReadyAt()
		enh.OnCastComplete(sim, topRank(t, "Earth Shock", enh.EarthShock))
		if got := before - enh.Stormstrike.CD.ReadyAt(); got != tc.cut {
			t.Errorf("vs %s: Stormstrike ready %v sooner, want %v", tc.mobType, got, tc.cut)
		}
	}
}

// Mindtap Talisman restores 125 mana a second for 10 sec and takes 60 Intellect for 2 min. Infernal
// Lasso burns for 84 Fire every 2 sec for 12 sec on a 5 min cooldown.
func TestForeverPhase1Uses(t *testing.T) {
	sim, enh := newTrinketSim(t, 1, 300, common.MindtapTalisman)
	mindtap := enh.GetSpell(core.ActionID{SpellID: 1302205})
	if mindtap == nil {
		t.Fatal("no Mindtap")
	}
	enh.SpendMana(sim, enh.CurrentMana(), enh.NewManaMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionWait}))
	intellect, mana := enh.GetStat(stats.Intellect), enh.CurrentMana()
	mindtap.Cast(sim, enh.CurrentTarget)
	if got := intellect - enh.GetStat(stats.Intellect); got < 60 || got > 66 {
		t.Errorf("Mindtap takes %.0f Intellect, want 60 before multipliers", got)
	}
	for end := sim.CurrentTime + 10*time.Second + time.Millisecond; sim.CurrentTime < end && !sim.Step(); {
	}
	if got := enh.CurrentMana() - mana; got < 1250 {
		t.Errorf("Mindtap gives %.0f mana in 10 sec, want at least 1250", got)
	}

	_, enh = newTrinketSim(t, 1, 300, common.InfernalLasso)
	lasso := enh.GetSpell(core.ActionID{SpellID: 443265})
	if lasso == nil {
		t.Fatal("no Infernal Lasso")
	}
	dot := lasso.Dot(enh.CurrentTarget)
	if lasso.CD.Duration != 5*time.Minute || dot.NumberOfTicks != 6 || dot.TickLength != 2*time.Second {
		t.Errorf("Infernal Lasso: %v cooldown, %d ticks every %v", lasso.CD.Duration, dot.NumberOfTicks, dot.TickLength)
	}
}

// Infernal Lasso is a burst trinket (category 1141): its use puts Blackhand's Breadth on a 12 sec
// cooldown, and Blackhand's Breadth's use puts the Lasso on a 20 sec one.
func TestForeverInfernalLassoSharesBurstCooldown(t *testing.T) {
	for _, tc := range []struct {
		first, second string
		wait          time.Duration
	}{
		{"Infernal Lasso", "Blackhand's Breadth", 12 * time.Second},
		{"Blackhand's Breadth", "Infernal Lasso", 20 * time.Second},
	} {
		sim, enh := newTrinketSim(t, 1, 300, common.InfernalLasso, common.BlackhandsBreadth)
		uses := map[string]*core.Spell{
			"Infernal Lasso":      enh.GetSpell(core.ActionID{SpellID: 443265}),
			"Blackhand's Breadth": enh.GetSpell(core.ActionID{ItemID: common.BlackhandsBreadth}),
		}
		first, second := uses[tc.first], uses[tc.second]
		if first == nil || second == nil {
			t.Fatal("missing a trinket use")
		}
		first.Cast(sim, enh.CurrentTarget)
		if got := second.ReadyAt() - sim.CurrentTime; got != tc.wait {
			t.Errorf("after %s, %s is ready in %v, want %v", tc.first, tc.second, got, tc.wait)
		}
	}
}

// Prism of Duality procs 2.6 times a minute on the cast time of the harmful spell that lands, at
// least 1.5 sec (wowsims/forever EV-0297, user ruling 2026-12-23). So an instant Earth Shock procs
// it 6.5% of the time. With 4000 shocks 1 sec apart (past the 100 ms cooldown) we expect 260
// procs, and the bounds are about 3 standard deviations wide.
func TestForeverPrismOfDualityRate(t *testing.T) {
	sim, enh := newTrinketSim(t, 1, 100000, common.PrismOfDuality)
	target := enh.CurrentTarget
	procs := func() (n int32) {
		for tag := int32(0); tag < 2; tag++ {
			if spell := enh.GetSpell(core.ActionID{SpellID: 1308128, Tag: tag}); spell != nil {
				n += spell.SpellMetrics()[target.UnitIndex].Casts
			}
		}
		return n
	}
	earthShock := topRank(t, "Earth Shock", enh.EarthShock)
	for range 4000 {
		sim.CurrentTime += time.Second
		landHit(sim, earthShock, target, false)
	}
	if got := procs(); got < 213 || got > 307 {
		t.Errorf("%d Prism of Duality procs from 4000 Earth Shocks, want about 260", got)
	}
}

// Partners in Crime: both rings give 22 Strength and the Angry proc.
func TestForeverPartnersInCrime(t *testing.T) {
	_, one := newTrinketSimWith(t, withItems(map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotFinger1: 284716}), 1, 10)
	_, both := newTrinketSimWith(t, withItems(map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotFinger1: 284716, proto.ItemSlot_ItemSlotFinger2: 284715}), 1, 10)
	firstMate := 4.0 // First Mate Band's own Strength
	if got := both.GetStat(stats.Strength) - one.GetStat(stats.Strength); got < (22+firstMate) || got > (22+firstMate)*1.2 {
		t.Errorf("Partners in Crime gives %.1f Strength with the second ring, want %.0f before multipliers", got, 22+firstMate)
	}
	if both.GetAura("Angry") == nil {
		t.Error("no Angry proc")
	}
}
