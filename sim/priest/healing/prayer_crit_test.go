//go:build with_db

package healing

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
	"github.com/wowsims/classic/sim/priest"
)

// prayerCritPriest is a naked level 60 Holy Priest (Prayer of Mending, Inner Focus) under ruleset.
func prayerCritPriest(t *testing.T, ruleset proto.Ruleset) (*core.Simulation, *priest.Priest) {
	t.Helper()
	player := &proto.Player{
		Race:          proto.Race_RaceHuman,
		Class:         proto.Class_ClassPriest,
		Level:         60,
		Equipment:     &proto.EquipmentSpec{},
		TalentsString: HolyTalents,
		Rotation:      &proto.APLRotation{},
		Spec:          &proto.Player_HealingPriest{HealingPriest: &proto.HealingPriest{Options: &proto.HealingPriest_Options{}}},
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{core.NewDefaultTarget()}},
		SimOptions: &proto.SimOptions{Ruleset: ruleset, RandomSeed: 7},
	}, simsignals.CreateSignals())
	sim.Reset()
	p := sim.Raid.Parties[0].Players[0].(*HealingPriest).Priest
	if p.InnerFocusAura == nil || p.PrayerOfMending[3] == nil {
		t.Fatal("the Holy preset has no Inner Focus or Prayer of Mending rank 3")
	}
	return sim, p
}

// topRank is the highest rank the priest knows.
func topRank(spells []*core.Spell) *core.Spell {
	for i := len(spells) - 1; i > 0; i-- {
		if spells[i] != nil {
			return spells[i]
		}
	}
	return nil
}

// critRate lands n heals of spell on the priest and gives the share that crit.
func critRate(sim *core.Simulation, p *priest.Priest, spell *core.Spell, n int) float64 {
	self := &p.Unit
	before := spell.SpellMetrics()[self.UnitIndex].Crits
	hits := 0
	for range n {
		spell.ApplyEffects(sim, self, spell)
		hits++
	}
	return float64(spell.SpellMetrics()[self.UnitIndex].Crits-before) / float64(hits)
}

// Forever's prayer crit (priest.ForeverPrayerCritMultiplier, HR9, measured and provisional):
// Prayer of Mending's and Prayer of Healing's heals crit at 1.6 times the chance without Inner
// Focus, then Inner Focus's 25% on top, at most 100%. Flash Heal and the non-Forever game keep
// the sheet's chance.
func TestForeverPrayerCrit(t *testing.T) {
	const n = 40000
	sim, p := prayerCritPriest(t, proto.Ruleset_RulesetForever)
	self := &p.Unit
	p.AddStatDynamic(sim, stats.SpellCrit, 10*core.SpellCritRatingPerCritChance)

	pom := p.GetSpell(core.ActionID{SpellID: priest.PrayerOfMendingHealID, Tag: 3})
	poh := topRank(p.PrayerOfHealing)
	flash := topRank(p.FlashHeal)
	if pom == nil || poh == nil || flash == nil {
		t.Fatal("missing Prayer of Mending's heal, Prayer of Healing or Flash Heal")
	}

	check := func(label string, spell *core.Spell, want float64) {
		t.Helper()
		if got := p.HealCritChance(spell, self); math.Abs(got-want) > 1e-9 {
			t.Errorf("%s: crit chance %.4f, want %.4f", label, got, want)
		}
		got := critRate(sim, p, spell, n)
		se := math.Sqrt(want * (1 - want) / n)
		if math.Abs(got-want) > 4*se+1e-9 {
			t.Errorf("%s: crit %.4f of %d heals, want %.4f (4 SE %.4f)", label, got, n, want, 4*se)
		}
	}

	for _, prayer := range []struct {
		label string
		spell *core.Spell
	}{{"Prayer of Mending", pom}, {"Prayer of Healing", poh}} {
		sheet := prayer.spell.HealingCritChance()
		if sheet < 0.1 || sheet > 0.5 {
			t.Fatalf("%s: the sheet's crit %.3f is off the test's range", prayer.label, sheet)
		}
		check(prayer.label, prayer.spell, priest.ForeverPrayerCritMultiplier*sheet)

		p.InnerFocusAura.Activate(sim)
		check(prayer.label+" with Inner Focus", prayer.spell, priest.ForeverPrayerCritMultiplier*sheet+0.25)
		p.InnerFocusAura.Deactivate(sim)
	}
	check("Flash Heal", flash, flash.HealingCritChance())

	// At most 100%.
	p.AddStatDynamic(sim, stats.SpellCrit, 50*core.SpellCritRatingPerCritChance)
	check("Prayer of Healing past the cap", poh, 1)

	// Outside Forever the prayers keep the sheet's chance.
	sim, p = prayerCritPriest(t, proto.Ruleset_RulesetClassic)
	poh = topRank(p.PrayerOfHealing)
	if got, want := p.HealCritChance(poh, &p.Unit), poh.HealingCritChance(); got != want {
		t.Errorf("Prayer of Healing outside Forever: crit chance %.4f, want the sheet's %.4f", got, want)
	}
}
