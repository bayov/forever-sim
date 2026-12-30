package hunter

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
)

// Forever's Warcraft Logs, user ruling 2026-12-30: Aimed Shot and Multi-Shot add 9 to their base
// damage inside the multipliers, the hawk's dive takes 2 damage a point of Ferocity and none of its
// crit, and Forever's Multi-Shot PvP gloves give Multi-Shot 4% more damage.

// landedOnce applies the spell once, steps until it lands, and gives its damage, which a test
// makes certain to hit and not crit. The sim rounds damage up or down at random, so a test allows 1.
func landedOnce(t *testing.T, sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
	t.Helper()
	for sim.CurrentTime < 0 { // the metrics count from the pull
		sim.Step()
	}
	metrics := &spell.SpellMetrics()[target.UnitIndex]
	before := *metrics
	spell.ApplyEffects(sim, target, spell)
	// The outcome counts when the spell rolls, the damage when it lands.
	for i := 0; metrics.TotalDamage == before.TotalDamage && i < 10000; i++ {
		sim.Step()
	}
	if metrics.Hits != before.Hits+1 || metrics.Crits != before.Crits || metrics.Blocks != before.Blocks {
		t.Fatalf("%v: %d hits, %d crits, %d blocks, want one plain hit", spell.ActionID, metrics.Hits-before.Hits, metrics.Crits-before.Crits, metrics.Blocks-before.Blocks)
	}
	return metrics.TotalDamage - before.TotalDamage
}

// readyForPlainHits takes the target's armor off and makes the spell always hit and never crit.
func readyForPlainHits(sim *core.Simulation, hunter *Hunter, spell *core.Spell) {
	hunter.AutoAttacks.CancelAutoSwing(sim)
	target := hunter.CurrentTarget
	target.AddStatDynamic(sim, stats.Armor, -target.GetStat(stats.Armor))
	spell.BonusHitRating += 100 * core.MeleeHitRatingPerHitChance
	spell.BonusCritRating -= 200 * core.CritRatingPerCritChance
}

func TestForeverShotBonus(t *testing.T) {
	sim, hunter := newHunterSim(t, MarksmanshipTalents, &proto.Debuffs{})
	target := hunter.CurrentTarget
	w := hunter.AutoAttacks.Ranged()
	w.BaseDamageMin = w.BaseDamageMax
	for _, c := range []struct {
		name  string
		spell *core.Spell
		bonus float64 // the rank's own bonus
	}{{"Aimed Shot", hunter.AimedShot, AimedShotBonus[6]}, {"Multi-Shot", hunter.MultiShot, 0}} {
		readyForPlainHits(sim, hunter, c.spell)
		at := hunter.AttackTables[target.UnitIndex][c.spell.CastType]
		norm := w.NormalizedSwingSpeed * c.spell.RangedAttackPower(target, false) / w.AttackPowerPerDPS
		base := w.BaseDamageMax + norm + hunter.NormalizedAmmoDamageBonus + c.bonus
		m := c.spell.AttackerDamageMultiplier(at, false) * c.spell.BaseDamageMultiplierAdditive
		got := landedOnce(t, sim, c.spell, target)
		if want := (base + 9) * m; math.Abs(got-want) > 1 {
			t.Errorf("%s hits for %.3f, want %.3f, 9 more than %.3f before the multipliers", c.name, got, want, base*m)
		}
	}
	if classic := (&Hunter{Character: core.Character{Unit: core.Unit{Env: &core.Environment{Ruleset: proto.Ruleset_RulesetClassic}}}}).shotBonus(); classic != 0 {
		t.Errorf("outside Forever the shots add %v, want 0", classic)
	}
}

func TestForeverHawkDiveFerocity(t *testing.T) {
	sim, hunter := newHunterSim(t, BeastMasteryHawkTalents, &proto.Debuffs{})
	if hunter.Talents.Ferocity != 5 {
		t.Fatalf("Ferocity %d, want the preset's 5", hunter.Talents.Ferocity)
	}
	dive := hunter.SummonHawk
	if dive.BonusCritRating != 0 {
		t.Errorf("the dive takes %.2f crit rating of its own, want none from Ferocity", dive.BonusCritRating)
	}
	target := hunter.CurrentTarget
	readyForPlainHits(sim, hunter, dive)
	at := hunter.AttackTables[target.UnitIndex][dive.CastType]
	got := landedOnce(t, sim, dive, target)
	want := (SummonHawkBaseDamage[4] + 10 + summonHawkRAPCoefficient*dive.RangedAttackPower(target, false)) *
		dive.AttackerDamageMultiplier(at, false) * dive.BaseDamageMultiplierAdditive
	if math.Abs(got-want) > 1 {
		t.Errorf("the dive hits for %.3f, want %.3f with Ferocity's 10 on its base", got, want)
	}
}

func TestForeverMultiShotPvPGloves(t *testing.T) {
	for _, id := range []int32{272495, 272536, 272715, 272772} {
		gear := core.GetGearSet("../../ui/hunter/gear_sets", "level60_phase1_synthetic_survival").GearSet
		gear.Items[proto.ItemSlot_ItemSlotHands] = &proto.ItemSpec{Id: id}
		player := &proto.Player{
			Class:         proto.Class_ClassHunter,
			Race:          proto.Race_RaceHuman,
			Level:         60,
			Equipment:     gear,
			TalentsString: MarksmanshipTalents,
			Spec:          PlayerOptionsCat,
		}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{core.NewDefaultTarget()}},
			SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()
		hunter := sim.Raid.Parties[0].Players[0].(HunterAgent).GetHunter()
		if got := hunter.MultiShot.BaseDamageMultiplierAdditive; math.Abs(got-1.04) > 1e-9 {
			t.Errorf("item %d: Multi-Shot's damage x%v, want x1.04", id, got)
		}
		if got := hunter.AimedShot.BaseDamageMultiplierAdditive; got != 1 {
			t.Errorf("item %d: Aimed Shot's damage x%v, want x1", id, got)
		}
	}
}
