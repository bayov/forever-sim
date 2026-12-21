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

// A level 60 Forever caster with Insight on a Hanzo Sword, for seconds of fight.
func newInsightCaster(t *testing.T, seconds float64, seed int64) (*core.Simulation, *mage.Mage) {
	t.Helper()
	specs := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range specs {
		specs[i] = &proto.ItemSpec{}
	}
	specs[proto.ItemSlot_ItemSlotMainHand] = &proto.ItemSpec{Id: common.HanzoSword, Enchant: common.InsightEffectID}
	player := &proto.Player{
		Race:      proto.Race_RaceGnome,
		Class:     proto.Class_ClassMage,
		Level:     60,
		Equipment: &proto.EquipmentSpec{Items: specs},
		Spec:      &proto.Player_Mage{Mage: &proto.Mage{Options: &proto.Mage_Options{}}},
		Rotation:  &proto.APLRotation{},
	}
	s := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: seconds, Targets: []*proto.Target{core.NewDefaultTarget()}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: seed},
	}, simsignals.CreateSignals())
	s.Reset()
	s.PrePull()
	return s, s.Raid.Parties[0].Players[0].(*mage.Mage)
}

func alwaysMiss(_ *core.Simulation, result *core.SpellResult, _ *core.AttackTable) {
	result.Outcome = core.OutcomeMiss
}

// insightSpells are a direct heal on the caster, a HoT-like helpful spell that heals nothing as it
// lands, and a passive (proc-cast) heal.
type insightSpells struct {
	heal, hot, passiveHeal *core.Spell
}

func newInsightSpells(m *mage.Mage) insightSpells {
	healSpell := func(id int32, flags core.SpellFlag, heals bool) *core.Spell {
		return m.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 9200 + id},
			SpellSchool: core.SpellSchoolHoly,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskSpellHealing,
			Flags:       core.SpellFlagHelpful | flags,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
				if heals {
					spell.CalcAndDealHealing(sim, &m.Unit, 100, spell.OutcomeHealing)
				}
			},
		})
	}
	return insightSpells{
		heal:        healSpell(1, core.SpellFlagAPL, true),
		hot:         healSpell(2, core.SpellFlagAPL, false),
		passiveHeal: healSpell(3, core.SpellFlagPassiveSpell|core.SpellFlagNoOnCastComplete, true),
	}
}

// TestForeverInsightRule pins Insight's client numbers and that the database has it.
func TestForeverInsightRule(t *testing.T) {
	if common.InsightProcChance != 0.35 || common.InsightICD != 45*time.Second || common.InsightDuration != 10*time.Second {
		t.Errorf("Insight %.2f a roll, %v cooldown, %v buff; want 0.35, 45s, 10s (client 1248758, 1299796)",
			common.InsightProcChance, common.InsightICD, common.InsightDuration)
	}
	enchant, ok := core.EnchantsByEffectID[common.InsightEffectID]
	if !ok {
		t.Fatal("Insight is not in the database")
	}
	if enchant.Stats != (stats.Stats{}) {
		t.Errorf("Insight gives stats %v while worn, want none (its Spirit is the proc's)", enchant.Stats)
	}
}

// TestForeverInsightRolls checks which spells roll Insight, that it doubles Spirit for 10 sec, and
// its 45 sec cooldown.
func TestForeverInsightRolls(t *testing.T) {
	defer func(old float64) { common.InsightProcChance = old }(common.InsightProcChance)
	common.InsightProcChance = 1

	sim, m := newInsightCaster(t, 600, 1)
	buff := m.GetAura("Insight")
	if buff == nil {
		t.Fatal("no Insight aura")
	}
	spells := newInsightSpells(m)
	damage := func(id int32, procMask core.ProcMask, outcome core.OutcomeApplier) *core.Spell {
		return m.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 9300 + id},
			SpellSchool: core.SpellSchoolArcane,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    procMask,
			Flags:       core.SpellFlagAPL,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.CalcAndDealDamage(sim, target, 100, outcome)
			},
		})
	}

	spirit := m.GetStat(stats.Spirit)
	spells.heal.Cast(sim, &m.Unit)
	if !buff.IsActive() {
		t.Fatal("a direct heal gave no Insight")
	}
	if got := m.GetStat(stats.Spirit); math.Abs(got-2*spirit) > 1e-6 {
		t.Errorf("Spirit %.1f with Insight, want twice %.1f", got, spirit)
	}
	if buff.Duration != 10*time.Second {
		t.Errorf("Insight lasts %v, want 10s", buff.Duration)
	}
	buff.Deactivate(sim)
	if got := m.GetStat(stats.Spirit); math.Abs(got-spirit) > 1e-6 {
		t.Errorf("Spirit %.1f after Insight, want %.1f", got, spirit)
	}

	// The cooldown: nothing until 45 sec after the proc.
	sim.CurrentTime += 44 * time.Second
	spells.heal.Cast(sim, &m.Unit)
	if buff.IsActive() {
		t.Error("Insight again 44 sec after it, within its 45 sec cooldown")
	}
	sim.CurrentTime += time.Second
	spells.heal.Cast(sim, &m.Unit)
	if !buff.IsActive() {
		t.Error("no Insight 45 sec after the last one")
	}

	for _, c := range []struct {
		name string
		cast func()
		want bool
	}{
		{"a helpful spell that lands with no direct heal (a HoT, a shield)", func() { spells.hot.Cast(sim, &m.Unit) }, true},
		{"a landed damage spell", func() { damage(1, core.ProcMaskSpellDamage, alwaysHit).Cast(sim, m.CurrentTarget) }, true},
		{"a damage spell that misses", func() { damage(2, core.ProcMaskSpellDamage, alwaysMiss).Cast(sim, m.CurrentTarget) }, false},
		{"a melee special", func() { damage(3, core.ProcMaskMeleeMHSpecial, alwaysHit).Cast(sim, m.CurrentTarget) }, false},
		{"a heal a proc casts", func() { spells.passiveHeal.Cast(sim, &m.Unit) }, false},
	} {
		buff.Deactivate(sim)
		sim.CurrentTime += InsightReady
		c.cast()
		if buff.IsActive() != c.want {
			t.Errorf("%s gives Insight: %v, want %v", c.name, buff.IsActive(), c.want)
		}
	}
}

// InsightReady is long enough for Insight's cooldown to be up again.
const InsightReady = 46 * time.Second

// TestForeverInsightUptime checks the uptime of a caster landing a heal every 3 sec, as a healer
// casting steadily does: one proc in 45 sec plus the casts until the 35% roll succeeds, 10 sec of
// it, so 10 / (45 + 3 * 0.65/0.35) = 19.8%. Warcraft Logs' Forever raid healers who wear it have
// 14-19% (they don't cast all fight).
func TestForeverInsightUptime(t *testing.T) {
	const fight, cadence = 3600.0, 3 * time.Second
	var gained, total time.Duration
	for seed := int64(1); seed <= 3; seed++ {
		sim, m := newInsightCaster(t, fight, seed)
		buff := m.GetAura("Insight")
		spells := newInsightSpells(m)
		var gainedAt time.Duration
		buff.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { gainedAt = sim.CurrentTime })
		buff.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) {
			if d := sim.CurrentTime - gainedAt; d != common.InsightDuration {
				t.Errorf("Insight lasted %v, want %v", d, common.InsightDuration)
			}
			gained += sim.CurrentTime - gainedAt
		})
		var cast func(sim *core.Simulation)
		cast = func(sim *core.Simulation) {
			spells.heal.Cast(sim, &m.Unit)
			core.StartDelayedAction(sim, core.DelayedActionOptions{DoAt: sim.CurrentTime + cadence, OnAction: cast})
		}
		core.StartDelayedAction(sim, core.DelayedActionOptions{DoAt: sim.CurrentTime, OnAction: cast})
		for !sim.Step() {
		}
		total += sim.CurrentTime
	}
	uptime := gained.Seconds() / total.Seconds()
	t.Logf("Insight uptime %.3f over %.0f sec", uptime, total.Seconds())
	want := 10 / (45 + cadence.Seconds()*0.65/0.35)
	if math.Abs(uptime-want) > 0.01 || uptime < 0.17 || uptime > 0.205 {
		t.Errorf("Insight uptime %.3f for a heal every %v, want %.3f (17-20%%)", uptime, cadence, want)
	}
}
