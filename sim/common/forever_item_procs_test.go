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
	"github.com/wowsims/classic/sim/mage"
)

// A level 60 mage on ruleset wearing item in slot and nothing else, against a target of mobType.
func newMageVs(t *testing.T, ruleset proto.Ruleset, mobType proto.MobType, slot proto.ItemSlot, item int32, moreTargets ...*proto.Target) (*core.Simulation, *mage.Mage) {
	t.Helper()
	specs := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range specs {
		specs[i] = &proto.ItemSpec{}
	}
	specs[slot].Id = item
	player := &proto.Player{
		Race:      proto.Race_RaceGnome,
		Class:     proto.Class_ClassMage,
		Level:     60,
		Equipment: &proto.EquipmentSpec{Items: specs},
		Spec:      &proto.Player_Mage{Mage: &proto.Mage{Options: &proto.Mage_Options{}}},
		Rotation:  &proto.APLRotation{},
	}
	target := core.NewDefaultTarget()
	target.MobType = mobType
	s := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: 600, Targets: append([]*proto.Target{target}, moreTargets...)},
		SimOptions: &proto.SimOptions{Ruleset: ruleset, RandomSeed: 1},
	}, simsignals.CreateSignals())
	s.Reset()
	s.PrePull()
	return s, s.Raid.Parties[0].Players[0].(*mage.Mage)
}

// The power against a creature type of the items whose Forever value is its own stat in the
// client's ItemSparse (client 1.60.1.71037), against Classic's.
func TestForeverMobTypePower(t *testing.T) {
	for _, c := range []struct {
		name             string
		slot             proto.ItemSlot
		item             int32
		mobType          proto.MobType
		spell            bool
		forever, classic float64
	}{
		{"Gauntlets of Undead Slaying", proto.ItemSlot_ItemSlotHands, common.GauntletsOfUndeadSlaying, proto.MobType_MobTypeUndead, false, 30, 60},
		{"Handwraps of Undead Slaying", proto.ItemSlot_ItemSlotHands, common.HandwrapsOfUndeadSlaying, proto.MobType_MobTypeUndead, false, 30, 60},
		{"Handguards of Undead Slaying", proto.ItemSlot_ItemSlotHands, common.HandguardsOfUndeadSlaying, proto.MobType_MobTypeUndead, false, 30, 60},
		{"Gloves of Undead Cleansing", proto.ItemSlot_ItemSlotHands, common.GlovesOfUndeadCleansing, proto.MobType_MobTypeUndead, true, 18, 35},
		{"Enchanted Azsharite Felbane Sword", proto.ItemSlot_ItemSlotMainHand, common.EnchantedAzshariteSword, proto.MobType_MobTypeDemon, false, 15, 33},
		{"Pip's Skinner", proto.ItemSlot_ItemSlotMainHand, common.PipsSkinner, proto.MobType_MobTypeBeast, false, 30, 45},
		{"Fiendish Machete", proto.ItemSlot_ItemSlotMainHand, common.FiendishMachete, proto.MobType_MobTypeElemental, false, 18, 36},
		{"Argent Avenger", proto.ItemSlot_ItemSlotMainHand, common.ArgentAvenger, proto.MobType_MobTypeUndead, false, 12, 0},
	} {
		for _, r := range []struct {
			ruleset proto.Ruleset
			want    float64
		}{
			{proto.Ruleset_RulesetForever, c.forever},
			{proto.Ruleset_RulesetClassic, c.classic},
		} {
			_, m := newMageVs(t, r.ruleset, c.mobType, c.slot, c.item)
			at := m.AttackTables[m.CurrentTarget.UnitIndex][proto.CastType_CastTypeMainHand]
			got := core.Ternary(c.spell, at.BonusSpellDamageTaken, at.BonusAttackPowerTaken)
			if got != r.want {
				t.Errorf("%s %s: %.0f, want %.0f", r.ruleset, c.name, got, r.want)
			}
		}
	}
}

// Serenity Field and Flamebreak Talisman are Forever uses. Flamebreak's Agility doubles with an
// elemental in the fight.
func TestForeverItemUses(t *testing.T) {
	for _, c := range []struct {
		name               string
		item               int32
		mobType            proto.MobType
		stat               stats.Stat
		bonus              float64
		cooldown, category time.Duration
	}{
		{"Serenity Field", common.SerenityField, proto.MobType_MobTypeUnknown, stats.Spirit, 72, 6 * time.Minute, 15 * time.Second},
		{"Flamebreak Talisman", common.FlamebreakTalisman, proto.MobType_MobTypeUnknown, stats.Agility, 33, 5 * time.Minute, 30 * time.Second},
		{"Flamebreak Talisman vs Elementals", common.FlamebreakTalisman, proto.MobType_MobTypeElemental, stats.Agility, 66, 5 * time.Minute, 30 * time.Second},
	} {
		_, era := newMageVs(t, proto.Ruleset_RulesetClassic, c.mobType, proto.ItemSlot_ItemSlotTrinket1, c.item)
		if era.GetSpell(core.ActionID{ItemID: c.item}) != nil {
			t.Errorf("Classic %s: has a use", c.name)
		}
		s, m := newMageVs(t, proto.Ruleset_RulesetForever, c.mobType, proto.ItemSlot_ItemSlotTrinket1, c.item)
		spell := m.GetSpell(core.ActionID{ItemID: c.item})
		if spell == nil {
			t.Errorf("Forever %s: no use", c.name)
			continue
		}
		if spell.CD.Duration != c.cooldown || spell.SharedCD.Duration != c.category {
			t.Errorf("%s cooldowns %v and %v, want %v and %v", c.name, spell.CD.Duration, spell.SharedCD.Duration, c.cooldown, c.category)
		}
		before := m.GetStat(c.stat)
		spell.Cast(s, m.CurrentTarget)
		if got := m.GetStat(c.stat) - before; got < c.bonus || got > c.bonus*1.2 {
			t.Errorf("%s gives %.1f, want %.0f before multipliers", c.name, got, c.bonus)
		}
	}
}

// A level 60 Forever mage that the target attacks, wearing trinket and nothing else.
func newForeverMageTank(t *testing.T, trinket int32) (*core.Simulation, *mage.Mage) {
	t.Helper()
	specs := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range specs {
		specs[i] = &proto.ItemSpec{}
	}
	specs[proto.ItemSlot_ItemSlotTrinket1].Id = trinket
	player := &proto.Player{
		Race:      proto.Race_RaceGnome,
		Class:     proto.Class_ClassMage,
		Level:     60,
		Equipment: &proto.EquipmentSpec{Items: specs},
		Spec:      &proto.Player_Mage{Mage: &proto.Mage{Options: &proto.Mage_Options{}}},
		Rotation:  &proto.APLRotation{},
	}
	raid := core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  &proto.Encounter{Duration: 600, Targets: []*proto.Target{core.NewDefaultTarget()}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1, ExactDamage: true},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	return sim, sim.Raid.Parties[0].Players[0].(*mage.Mage)
}

// Force of Will (EV-0154): its buff 15595 takes 51 off a Physical hit before armor, at most half of
// the hit; a 6.2% roll on a landed melee hit taken that deals damage, on a 30 sec cooldown.
func TestForeverForceOfWill(t *testing.T) {
	sim, m := newForeverMageTank(t, common.ForceOfWill)
	buff := m.GetAura("Force of Will")
	if buff == nil {
		t.Fatal("no Force of Will buff")
	}
	boss := m.CurrentTarget
	swing := boss.AutoAttacks.MHAuto()
	hit := func(raw float64) float64 {
		return swing.CalcDamage(sim, &m.Unit, raw, func(_ *core.Simulation, result *core.SpellResult, _ *core.AttackTable) {
			result.Outcome = core.OutcomeHit
		}).Damage
	}
	through := hit(1000) / 1000
	buff.Activate(sim)
	for _, raw := range []float64{1000, 102, 60} {
		want := (raw - min(51, raw/2)) * through
		if got := hit(raw); got < want-1e-6 || got > want+1e-6 {
			t.Errorf("under Force of Will a %.0f hit dealt %.3f, want %.3f", raw, got, want)
		}
	}
	buff.Deactivate(sim)

	procs, hits := 0, 0
	for i := 0; i < 20000; i++ {
		sim.CurrentTime += 31 * time.Second // past the cooldown every time
		buff.Deactivate(sim)
		result := swing.CalcAndDealDamage(sim, &m.Unit, 100, func(_ *core.Simulation, result *core.SpellResult, _ *core.AttackTable) {
			result.Outcome = core.OutcomeHit
		})
		m.GainHealth(sim, result.Damage, m.NewHealthMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionHealingModel}))
		hits++
		if buff.IsActive() {
			procs++
		}
	}
	if rate := float64(procs) / float64(hits); rate < 0.055 || rate > 0.069 {
		t.Errorf("Force of Will procced on %.2f%% of landed hits, want 6.2%%", 100*rate)
	}
}

// The on-hit equips off the melee table can miss under Forever (user ruling 2027-01-01, Forever's
// Warcraft Logs: 349 of 4,297 gauntlet hits missed against level 63): the gauntlets and Blazefury
// Medallion by spell miss, 17% on a level 63 target with no hit, with crits for 1.5 times, Hurricane
// by the ranged table's with crits for 2 times. Iceblade Hacker's and Warblade of Caer Darrow's
// always land, and so does Blazefury Medallion's in Classic.
func TestForeverOnHitEquipsMiss(t *testing.T) {
	const spellMiss, rangedMiss = 0.17, 0.08
	for _, c := range []struct {
		name        string
		ruleset     proto.Ruleset
		slot        proto.ItemSlot
		item, spell int32
		miss, crit  float64
	}{
		{"Fiery Plate Gauntlets", proto.Ruleset_RulesetForever, proto.ItemSlot_ItemSlotHands, common.FieryPlateGauntlets, 7714, spellMiss, 1.5},
		{"Force Imbued Gauntlets", proto.Ruleset_RulesetForever, proto.ItemSlot_ItemSlotHands, common.ForceImbuedGauntlets, 1302247, spellMiss, 1.5},
		{"Storm Gauntlets", proto.Ruleset_RulesetForever, proto.ItemSlot_ItemSlotHands, common.StormGauntlets, 16614, spellMiss, 1.5},
		{"Blazefury Medallion", proto.Ruleset_RulesetForever, proto.ItemSlot_ItemSlotNeck, common.BlazefuryMedallion, 7712, spellMiss, 1.5},
		{"Blazefury Medallion", proto.Ruleset_RulesetClassic, proto.ItemSlot_ItemSlotNeck, common.BlazefuryMedallion, 7712, 0, 1.5},
		{"Hurricane", proto.Ruleset_RulesetForever, proto.ItemSlot_ItemSlotRanged, common.Hurricane, 29502, rangedMiss, 2},
		{"Iceblade Hacker", proto.Ruleset_RulesetForever, proto.ItemSlot_ItemSlotMainHand, common.IcebladeHacker, 1298414, 0, 2},
		{"Warblade of Caer Darrow", proto.Ruleset_RulesetForever, proto.ItemSlot_ItemSlotMainHand, common.WarbladeOfCaerDarrow, 1298499, 0, 2},
	} {
		sim, m := newMageVs(t, c.ruleset, proto.MobType_MobTypeHumanoid, c.slot, c.item)
		target := m.CurrentTarget
		proc := m.GetSpell(core.ActionID{SpellID: c.spell})
		if proc == nil {
			t.Fatalf("%s: no spell %d", c.name, c.spell)
		}
		// Storm Gauntlets have 1% hit of their own.
		m.AddStatDynamic(sim, stats.SpellHit, -m.GetStat(stats.SpellHit))
		const hits = 20000
		for range hits {
			proc.ApplyEffects(sim, target, proc)
		}
		if got := float64(proc.SpellMetrics()[target.UnitIndex].Misses) / hits; math.Abs(got-c.miss) > 0.01 {
			t.Errorf("%s %s: missed %.3f of its hits, want %.3f", c.ruleset, c.name, got, c.miss)
		}
		if got := proc.CritMultiplier(m.AttackTables[target.UnitIndex][proc.CastType]); got != c.crit {
			t.Errorf("%s %s: crits for %.2f times, want %.2f", c.ruleset, c.name, got, c.crit)
		}
	}
}

// What Smokey's Lighter and Flames of Shahram roll under Forever (user ruling 2027-01-02, Forever's
// Warcraft Logs): the lighter the wearer's spell hit and crit, the Flames Shahram's own, 17% miss at
// level 63, 2% at 62 and none at 59, and 5% crit for 1.5 times 90 to 160, whatever the wearer has.
func TestForeverLighterAndShahramRolls(t *testing.T) {
	const casts = 20000
	for _, c := range []struct {
		name      string
		slot      proto.ItemSlot
		item      int32
		action    core.ActionID
		level     int32
		hit, crit float64
		miss      float64
		critShare float64 // of the hits that land
		min, max  float64
	}{
		{"Smokey's Lighter", proto.ItemSlot_ItemSlotTrinket1, common.SmokeysLighter, core.ActionID{ItemID: common.SmokeysLighter}, 63, 0, 20, 0.17, 0.179, 210, 315},
		{"Smokey's Lighter with hit", proto.ItemSlot_ItemSlotTrinket1, common.SmokeysLighter, core.ActionID{ItemID: common.SmokeysLighter}, 63, 10, 20, 0.07, 0.179, 210, 315},
		{"Flames of Shahram", proto.ItemSlot_ItemSlotMainHand, common.BlackbladeOfShahram, core.ActionID{SpellID: 16596}, 63, 0, 0, 0.17, 0.05, 90, 240},
		{"Flames of Shahram with hit and crit", proto.ItemSlot_ItemSlotMainHand, common.BlackbladeOfShahram, core.ActionID{SpellID: 16596}, 63, 20, 50, 0.17, 0.05, 90, 240},
		{"Flames of Shahram", proto.ItemSlot_ItemSlotMainHand, common.BlackbladeOfShahram, core.ActionID{SpellID: 16596}, 62, 0, 0, 0.02, 0.05, 90, 240},
		{"Flames of Shahram", proto.ItemSlot_ItemSlotMainHand, common.BlackbladeOfShahram, core.ActionID{SpellID: 16596}, 59, 0, 0, 0, 0.05, 90, 240},
	} {
		sim, m := newMageVs(t, proto.Ruleset_RulesetForever, proto.MobType_MobTypeHumanoid, c.slot, c.item)
		target := m.CurrentTarget
		target.Level = c.level
		m.AddStatDynamic(sim, stats.SpellHit, c.hit*core.SpellHitRatingPerHitChance-m.GetStat(stats.SpellHit))
		m.AddStatDynamic(sim, stats.SpellCrit, c.crit*core.SpellCritRatingPerCritChance-m.GetStat(stats.SpellCrit))
		spell := m.GetSpell(c.action)
		if spell == nil {
			t.Fatalf("%s: no spell %s", c.name, c.action)
		}
		low, high := math.Inf(1), 0.0
		metrics := &spell.SpellMetrics()[target.UnitIndex]
		for range casts {
			before := metrics.TotalDamage
			spell.ApplyEffects(sim, target, spell)
			if dealt := metrics.TotalDamage - before; dealt > 0 {
				low, high = min(low, dealt), max(high, dealt)
			}
		}
		if got := float64(metrics.Misses) / casts; math.Abs(got-c.miss) > 0.01 {
			t.Errorf("%s at level %d missed %.3f, want %.3f", c.name, c.level, got, c.miss)
		}
		if got := float64(metrics.Crits) / float64(metrics.Crits+metrics.Hits); math.Abs(got-c.critShare) > 0.01 {
			t.Errorf("%s at level %d crit %.3f of its hits, want %.3f", c.name, c.level, got, c.critShare)
		}
		if math.Abs(low-c.min) > 1 || math.Abs(high-c.max) > 2 {
			t.Errorf("%s at level %d deals %.0f to %.0f, want %.0f to %.0f", c.name, c.level, low, high, c.min, c.max)
		}
	}
}

// Under Forever Curse of Shahram goes to every enemy, each with Shahram's own miss, 17% at level 63, 2%
// at 60 to 62 and none below, whatever the wearer's hit (user ruling 2027-01-02, Forever's Warcraft
// Logs). In Classic it lands on the proc's target alone.
func TestCurseOfShahramHitsEveryEnemy(t *testing.T) {
	const casts = 20000
	for _, c := range []struct {
		ruleset      proto.Ruleset
		level        int32
		landed       float64 // of the casts, on the proc's target
		landedSecond float64
	}{
		{proto.Ruleset_RulesetForever, 63, 0.83, 0.83},
		{proto.Ruleset_RulesetForever, 61, 0.98, 0.98},
		{proto.Ruleset_RulesetForever, 59, 1, 1},
		{proto.Ruleset_RulesetClassic, 63, 1, 0},
	} {
		sim, m := newMageVs(t, c.ruleset, proto.MobType_MobTypeHumanoid, proto.ItemSlot_ItemSlotMainHand, common.BlackbladeOfShahram, core.NewDefaultTarget())
		m.AddStatDynamic(sim, stats.SpellHit, 20*core.SpellHitRatingPerHitChance)
		curse := m.GetSpell(core.ActionID{SpellID: 16597})
		targets := sim.Encounter.TargetUnits
		if len(targets) != 2 {
			t.Fatalf("%d targets, want 2", len(targets))
		}
		var auras [2]*core.Aura
		for i, target := range targets {
			target.Level = c.level
			auras[i] = target.GetAura("Curse of Shahram")
		}
		var landed [2]float64
		both, neither := 0, 0
		for range casts {
			curse.ApplyEffects(sim, targets[0], curse)
			for i, aura := range auras {
				if aura.IsActive() {
					landed[i]++
				}
			}
			switch {
			case auras[0].IsActive() && auras[1].IsActive():
				both++
			case !auras[0].IsActive() && !auras[1].IsActive():
				neither++
			}
			for _, aura := range auras {
				aura.Deactivate(sim)
			}
		}
		for i, want := range []float64{c.landed, c.landedSecond} {
			if got := landed[i] / casts; math.Abs(got-want) > 0.01 {
				t.Errorf("%s level %d: the Curse lands on target %d on %.3f of its casts, want %.3f", c.ruleset, c.level, i, got, want)
			}
		}
		// Each enemy has its own roll.
		if want := (1 - c.landed) * (1 - c.landedSecond); math.Abs(float64(neither)/casts-want) > 0.01 {
			t.Errorf("%s level %d: the Curse misses both on %.3f of its casts, want %.3f", c.ruleset, c.level, float64(neither)/casts, want)
		}
		if want := c.landed * c.landedSecond; math.Abs(float64(both)/casts-want) > 0.015 {
			t.Errorf("%s level %d: the Curse lands on both on %.3f of its casts, want %.3f", c.ruleset, c.level, float64(both)/casts, want)
		}
	}
}

// Under Forever a weapon proc whose spell has the ranged DefenseType takes the ranged attack table, with
// the wearer's ranged hit and crit, by the spell's row and not the weapon's slot: Whipfang's Skinsearer
// and Jom-jom's Gabbar are daggers, and a mage with no wand still rolls it (user ruling 2027-01-02).
func TestForeverRangedWeaponProcsRollRanged(t *testing.T) {
	for _, c := range []struct {
		name        string
		ruleset     proto.Ruleset
		slot        proto.ItemSlot
		item, spell int32
		want        proto.CastType
	}{
		{"Bow of Searing Arrows", proto.Ruleset_RulesetForever, proto.ItemSlot_ItemSlotRanged, common.BowOfSearingArrows, 29638, proto.CastType_CastTypeRanged},
		{"Bow of Searing Arrows", proto.Ruleset_RulesetClassic, proto.ItemSlot_ItemSlotRanged, common.BowOfSearingArrows, 29638, proto.CastType_CastTypeMainHand},
		{"Heartseeking Crossbow", proto.Ruleset_RulesetForever, proto.ItemSlot_ItemSlotRanged, common.HeartseekingCrossbow, 29640, proto.CastType_CastTypeRanged},
		{"Dwarven Hand Cannon", proto.Ruleset_RulesetForever, proto.ItemSlot_ItemSlotRanged, common.DwarvenHandCannon, 29639, proto.CastType_CastTypeRanged},
		{"Whipfang's Skinsearer", proto.Ruleset_RulesetForever, proto.ItemSlot_ItemSlotMainHand, 284386, 1316039, proto.CastType_CastTypeRanged},
		{"Jom-jom's Gabbar", proto.Ruleset_RulesetForever, proto.ItemSlot_ItemSlotMainHand, 274952, 1295736, proto.CastType_CastTypeRanged},
		{"Brain Hacker", proto.Ruleset_RulesetForever, proto.ItemSlot_ItemSlotMainHand, common.BrainHacker, 17148, proto.CastType_CastTypeMainHand},
	} {
		sim, m := newMageVs(t, c.ruleset, proto.MobType_MobTypeHumanoid, c.slot, c.item)
		proc := m.GetSpell(core.ActionID{SpellID: c.spell})
		if proc == nil {
			t.Fatalf("%s: no spell %d", c.name, c.spell)
		}
		if proc.CastType != c.want {
			t.Errorf("%s %s rolls %s, want %s", c.ruleset, c.name, proc.CastType, c.want)
		}
		proc.ApplyEffects(sim, m.CurrentTarget, proc)
	}
}
