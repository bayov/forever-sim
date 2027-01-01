package core

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
)

// Under Forever a spell has 2.1 points less crit against a level 63 target, 0.3 less at 62 and no
// less at 61 or 60, and never less than none (user ruling 2027-01-01, Forever's Warcraft Logs). A
// heal loses nothing, nor does any spell in Classic.
func TestSpellCritAgainstHigherLevelTarget(t *testing.T) {
	for _, c := range []struct {
		ruleset proto.Ruleset
		level   int32
		cut     float64
	}{
		{proto.Ruleset_RulesetForever, 60, 0},
		{proto.Ruleset_RulesetForever, 61, 0},
		{proto.Ruleset_RulesetForever, 62, 0.003},
		{proto.Ruleset_RulesetForever, 63, 0.021},
		{proto.Ruleset_RulesetClassic, 63, 0},
	} {
		sim := NewSim(&proto.RaidSimRequest{
			SimOptions: &proto.SimOptions{RandomSeed: 100, Ruleset: c.ruleset},
			Raid: &proto.Raid{Parties: []*proto.Party{{
				Players: []*proto.Player{{
					Class:     proto.Class_ClassShaman,
					Level:     60,
					Consumes:  &proto.Consumes{},
					Buffs:     &proto.IndividualBuffs{},
					Spec:      &proto.Player_ElementalShaman{},
					Equipment: &proto.EquipmentSpec{},
				}},
				Buffs: &proto.PartyBuffs{},
			}}},
			Encounter: &proto.Encounter{Duration: 60, Targets: []*proto.Target{{Name: "target", Level: c.level}}},
		}, simsignals.CreateSignals())
		sim.Reset()
		caster := sim.Raid.Parties[0].Players[0].GetCharacter()
		target := sim.GetTargetUnit(0)
		for _, castType := range []proto.CastType{proto.CastType_CastTypeMainHand, proto.CastType_CastTypeOffHand, proto.CastType_CastTypeRanged} {
			spell := &Spell{Unit: &caster.Unit, CastType: castType, SpellSchool: SpellSchoolFire, SchoolIndex: stats.SchoolIndexFire, DefenseType: DefenseTypeMagic}
			spell.BonusCritRating = 20*SpellCritRatingPerCritChance - caster.GetStat(stats.SpellCrit)
			if got, want := spell.SpellCritChance(target), 0.2-c.cut; math.Abs(got-want) > 1e-9 {
				t.Errorf("%s, level %d target, %s: %.4f spell crit, want %.4f", c.ruleset, c.level, castType, got, want)
			}
			if got := spell.HealingCritChance(); math.Abs(got-0.2) > 1e-9 {
				t.Errorf("%s, level %d target: heals crit %.4f, want 0.2", c.ruleset, c.level, got)
			}
			if got := spell.SpellCritChance(&caster.Unit); math.Abs(got-0.2) > 1e-9 {
				t.Errorf("%s: %.4f spell crit on a friendly target, want 0.2", c.ruleset, got)
			}
			spell.BonusCritRating = 0.1*SpellCritRatingPerCritChance - caster.GetStat(stats.SpellCrit)
			if got, want := spell.SpellCritChance(target), max(0, 0.001-c.cut); math.Abs(got-want) > 1e-9 {
				t.Errorf("%s, level %d target: %.4f spell crit at 0.1%%, want %.4f", c.ruleset, c.level, got, want)
			}
		}
	}
}
