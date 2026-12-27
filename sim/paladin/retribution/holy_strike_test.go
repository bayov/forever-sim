package retribution

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
	googleProto "google.golang.org/protobuf/proto"
)

const arcaniteReaper = 12784 // 153 - 256, 3.8 speed, two-hand axe
const thunderfury = 19019    // 44 - 115, 1.9 speed, one-hand sword

// retSim starts a Forever sim of a level 60 Human paladin with talents, holding weapon,
// against a level 60 target with no armor, and returns it before the first action.
func retSim(t *testing.T, talents string, weapon int32) (*core.Simulation, *RetributionPaladin) {
	t.Helper()
	return retSimTargets(t, talents, weapon, 1)
}

// retSimTargets is retSim against n such targets.
func retSimTargets(t *testing.T, talents string, weapon int32, n int) (*core.Simulation, *RetributionPaladin) {
	t.Helper()
	return retSimGear(t, talents, map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotMainHand: weapon}, n, proto.MobType_MobTypeUnknown)
}

// retSimGear is retSim with items in their slots, against n targets of mobType.
func retSimGear(t *testing.T, talents string, items map[proto.ItemSlot]int32, n int, mobType proto.MobType) (*core.Simulation, *RetributionPaladin) {
	t.Helper()
	return retSimOptions(t, talents, items, n, mobType, &proto.PaladinOptions{PrimarySeal: proto.PaladinSeal_Righteousness})
}

// retSimOptions is retSimGear with the paladin's options (Righteous Fury, say).
func retSimOptions(t *testing.T, talents string, items map[proto.ItemSlot]int32, n int, mobType proto.MobType, options *proto.PaladinOptions) (*core.Simulation, *RetributionPaladin) {
	t.Helper()
	return retSimRaidBuffs(t, talents, items, n, mobType, options, &proto.RaidBuffs{})
}

// retSimRaidBuffs is retSimOptions with the raid's buffs.
func retSimRaidBuffs(t *testing.T, talents string, items map[proto.ItemSlot]int32, n int, mobType proto.MobType, options *proto.PaladinOptions, raidBuffs *proto.RaidBuffs) (*core.Simulation, *RetributionPaladin) {
	t.Helper()
	return retSimConsumes(t, talents, items, n, mobType, options, raidBuffs, &proto.Consumes{})
}

// retSimConsumes is retSimRaidBuffs with the paladin's consumables.
func retSimConsumes(t *testing.T, talents string, items map[proto.ItemSlot]int32, n int, mobType proto.MobType, options *proto.PaladinOptions, raidBuffs *proto.RaidBuffs, consumes *proto.Consumes) (*core.Simulation, *RetributionPaladin) {
	t.Helper()
	player := &proto.Player{
		Consumes:      consumes,
		Race:          proto.Race_RaceHuman,
		Class:         proto.Class_ClassPaladin,
		Level:         60,
		Equipment:     &proto.EquipmentSpec{},
		TalentsString: talents,
		Rotation:      &proto.APLRotation{},
		Spec: &proto.Player_RetributionPaladin{RetributionPaladin: &proto.RetributionPaladin{
			Options: options,
		}},
	}
	for slot := range proto.ItemSlot_ItemSlotRanged + 1 {
		player.Equipment.Items = append(player.Equipment.Items, &proto.ItemSpec{Id: items[slot]})
	}
	var targets []*proto.Target
	for range n {
		target := googleProto.Clone(core.NewDefaultTarget()).(*proto.Target)
		target.Level = 60
		target.Stats[proto.Stat_StatArmor] = 0
		target.MobType = mobType
		targets = append(targets, target)
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, raidBuffs, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: 60, Targets: targets},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	return sim, sim.Raid.Parties[0].Players[0].(*RetributionPaladin)
}

// landedHit returns the damage of one cast of spell when it was a normal hit, and false
// for anything else.
func landedHit(sim *core.Simulation, ret *RetributionPaladin, spell *core.Spell) (float64, bool) {
	metrics := &spell.SpellMetrics()[ret.CurrentTarget.UnitIndex]
	before := *metrics
	spell.ApplyEffects(sim, ret.CurrentTarget, spell)
	if metrics.Hits == before.Hits+1 && metrics.Crits == before.Crits {
		return metrics.TotalDamage - before.TotalDamage, true
	}
	return 0, false
}

// TestHolyStrikeDamage checks Holy Strike rank 8 against the client's spell (10333): 50% of
// (normalized weapon damage at the standard speeds, 3.3 for a two-hander and 2.4 for a
// one-hander, plus 93 Holy with a 25% spread). The weapon's damage range and the paladin's
// attack power give the range a normal hit must fall in. The old model (50% of the weapon at its
// own 3.8 speed, plus the whole 93) lands at least 38 higher, and Stormstrike's 0.3 higher speeds
// (3.6 / 2.7, the sim's until 2026-12-23) about 9 higher at this attack power.
func TestHolyStrikeDamage(t *testing.T) {
	cases := []struct {
		name            string
		weapon          int32
		minDmg, maxDmg  float64
		normalizedSpeed float64
	}{
		{"two-hander", arcaniteReaper, 153, 256, 3.3},
		{"one-hander", thunderfury, 44, 115, 2.4},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			holyStrikeDamage(t, c.weapon, c.minDmg, c.maxDmg, c.normalizedSpeed)
		})
	}
}

func holyStrikeDamage(t *testing.T, weapon int32, minDmg, maxDmg, speed float64) {
	sim, ret := retSim(t, "", weapon)
	holyStrike := ret.GetSpell(core.ActionID{SpellID: 10333})
	if holyStrike == nil {
		t.Fatalf("no Holy Strike rank 8")
	}
	ap := holyStrike.MeleeAttackPower(ret.CurrentTarget)
	lo := 0.5 * (minDmg + speed*ap/14 + 93*0.875)
	hi := 0.5 * (maxDmg + speed*ap/14 + 93*1.125)
	minHit, maxHit, hits := hi+1000, 0.0, 0
	for range 2000 {
		if hit, ok := landedHit(sim, ret, holyStrike); ok {
			minHit, maxHit, hits = min(minHit, hit), max(maxHit, hit), hits+1
		}
	}
	if hits < 1000 {
		t.Fatalf("only %d hits", hits)
	}
	// Each hit is rounded to whole points, up or down at random.
	if minHit < math.Floor(lo)-1e-6 || maxHit > math.Ceil(hi)+1e-6 {
		t.Errorf("hits %.1f to %.1f, want within %.1f to %.1f", minHit, maxHit, lo, hi)
	}
	if minHit > lo+5 || maxHit < hi-5 {
		t.Errorf("hits %.1f to %.1f do not span %.1f to %.1f", minHit, maxHit, lo, hi)
	}
}

// TestHolyStrikeCrusaderWhole checks that Holy Strike takes the target's Holy damage taken
// (Judgement of the Crusader's 161) at the whole 42.9%, about 69, after the done multipliers,
// though its own spell power goes through the weapon percent (user ruling 2026-12-23, Forever's
// Warcraft Logs: 328 of 391 normal hits and 46 of 56 crits within 1.6 of 69; it was 0.429 x 50%).
func TestHolyStrikeCrusaderWhole(t *testing.T) {
	sim, ret := retSim(t, "", arcaniteReaper)
	holyStrike := ret.GetSpell(core.ActionID{SpellID: 10333})
	if holyStrike == nil {
		t.Fatalf("no Holy Strike rank 8")
	}
	if got, want := holyStrike.BonusCoefficient, 0.429*0.5; math.Abs(got-want) > 1e-9 {
		t.Errorf("Holy Strike spell power coefficient = %.4f, want %.4f (through the weapon percent)", got, want)
	}
	holyStrike.DamageMultiplier *= 1.2 // a done multiplier (Sacred Arbiter's), which must leave the judgement's share alone
	target := ret.CurrentTarget
	damage := func() float64 {
		return holyStrike.CalcDamage(sim, target, 100, holyStrike.OutcomeAlwaysHit).Damage
	}
	without := damage()
	target.PseudoStats.SchoolBonusDamageTaken[stats.SchoolIndexHoly] += 161
	if got, want := damage()-without, 161*0.429; math.Abs(got-want) > 1e-6 {
		t.Errorf("Judgement of the Crusader's 161 adds %.2f to a Holy Strike, want %.2f", got, want)
	}
}

// TestHolyStrikeSealOfTheCrusader checks that Seal of the Crusader leaves Holy Strike 1/1.4 of its
// weapon damage and that damage's attack power share, its flat 93 whole (user ruling 2026-12-25,
// Forever's Warcraft Logs: 53 Holy Strikes under the seal read 1.02 [1.00, 1.04] of that, 0.80 of
// an uncut weapon part). Before, only the white swing was cut.
func TestHolyStrikeSealOfTheCrusader(t *testing.T) {
	sim, ret := retSim(t, "", arcaniteReaper)
	holyStrike := ret.GetSpell(core.ActionID{SpellID: 10333})
	if holyStrike == nil {
		t.Fatalf("no Holy Strike rank 8")
	}
	holyStrike.BonusHitRating = 1e6
	holyStrike.BonusCritRating = -1e6
	target := ret.CurrentTarget
	// Everything after the base damage: a base of 100 with no spell power or damage taken.
	factor := holyStrike.CalcDamage(sim, target, 100, holyStrike.OutcomeAlwaysHit).Damage / 100
	weapon := ret.AutoAttacks.MH()
	// average deals n Holy Strikes and returns their mean hit, and the mean that the weapon part
	// cut by cut predicts at the attack power of the moment.
	average := func(cut float64) (got, want float64) {
		const n = 20000
		m := &holyStrike.SpellMetrics()[target.UnitIndex]
		before, hits := m.TotalDamage, m.Hits
		for range n {
			holyStrike.ApplyEffects(sim, target, holyStrike)
		}
		ap := holyStrike.MeleeAttackPower(target)
		weaponPart := weapon.AverageDamage() + weapon.NormalizedSwingSpeed*ap/weapon.AttackPowerPerDPS
		// The mean of the hits that weren't dodged or parried.
		return (m.TotalDamage - before) / float64(m.Hits-hits), 0.5 * (weaponPart*cut + 93) * factor
	}
	if got, want := average(1); math.Abs(got/want-1) > 0.005 {
		t.Errorf("Holy Strike without a seal averages %.1f, want %.1f", got, want)
	}
	castByID(sim, ret, 20308) // Seal of the Crusader rank 6
	if got, want := average(1 / 1.4); math.Abs(got/want-1) > 0.005 {
		t.Errorf("Holy Strike under Seal of the Crusader averages %.1f, want %.1f (weapon part / 1.4)", got, want)
	}
}

// TestDragonbreathChiliSkipsSealOfRighteousness checks that under Forever a Seal of Righteousness
// or Seal of Fury proc rolls no Dragonbreath Chili, where a Seal of Command proc does (user rulings
// 2026-12-23, Forever's Warcraft Logs: 0 of 319 eligible Seal of Righteousness hits against 10 of
// 337 Seal of Command hits; Seal of Fury 0 of 2,931 hits from 48 paladins, 45 to 90 due).
func TestDragonbreathChiliSkipsSealOfRighteousness(t *testing.T) {
	sim, ret := retSimConsumes(t, "", map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotMainHand: arcaniteReaper}, 1,
		proto.MobType_MobTypeUnknown, &proto.PaladinOptions{PrimarySeal: proto.PaladinSeal_Righteousness}, &proto.RaidBuffs{},
		&proto.Consumes{DragonBreathChili: true})
	chili := ret.GetAura("Dragonbreath Chili")
	chiliHit := ret.GetSpell(core.ActionID{SpellID: 15851})
	if chili == nil || chiliHit == nil {
		t.Fatal("no Dragonbreath Chili")
	}
	casts := func() int32 { return chiliHit.SpellMetrics()[ret.CurrentTarget.UnitIndex].Casts }
	roll := func(spell *core.Spell) {
		for range 1000 { // 5% a hit: the first chili comes within 1000 hits but for 1 in 10^22
			result := spell.NewResult(ret.CurrentTarget)
			result.Outcome = core.OutcomeHit
			result.Damage = 100 // under Forever only a hit that deals damage rolls the chili
			chili.OnSpellHitDealt(chili, sim, spell, result)
		}
	}
	sor := ret.GetSpell(core.ActionID{SpellID: 25713})
	if sor == nil {
		t.Fatal("no Seal of Righteousness rank 9 proc")
	}
	roll(sor)
	if got := casts(); got != 0 {
		t.Errorf("1000 Seal of Righteousness hits rolled %d chili, want 0", got)
	}
	sof := ret.GetSpell(core.ActionID{SpellID: 20418})
	if sof == nil {
		t.Fatal("no Seal of Fury rank 7 proc")
	}
	roll(sof)
	if got := casts(); got != 0 {
		t.Errorf("1000 Seal of Fury hits rolled %d chili, want 0", got)
	}
	soc := ret.RegisterSpell(core.SpellConfig{ // stands in for the Seal of Command proc (20424): a main hand special
		ActionID:    core.ActionID{SpellID: 20424},
		SpellSchool: core.SpellSchoolHoly,
		DefenseType: core.DefenseTypeMelee,
		ProcMask:    core.ProcMaskMeleeMHSpecial,
	})
	roll(soc)
	if got := casts(); got != 1 {
		t.Errorf("1000 Seal of Command hits rolled %d chili, want 1 (one, for its 10 sec cooldown)", got)
	}
}

func castByID(sim *core.Simulation, ret *RetributionPaladin, spellID int32) {
	spell := ret.GetSpell(core.ActionID{SpellID: spellID})
	spell.ApplyEffects(sim, ret.CurrentTarget, spell)
}

// TestLightsVigilHealsOnly checks Light's Vigil since the October 30 hotfix (spell 1310911 in
// 1.60.1.70707+hf: a friendly target only, heals only): with the talent there is no Vigil or
// detonation on an enemy (the Vigil itself is a heal now, sim/paladin/holy's tests), and Holy Shock
// at an enemy goes on its 10 sec cooldown.
func TestLightsVigilHealsOnly(t *testing.T) {
	sim, ret := retSim(t, "05025211220021051-5-05233", arcaniteReaper)
	if !ret.Talents.LightsVigil || !ret.Talents.HolyShock {
		t.Fatalf("no Light's Vigil or Holy Shock in the talents")
	}
	for _, id := range []int32{1311598, 1311599} {
		if spell := ret.GetSpell(core.ActionID{SpellID: id}); spell != nil {
			t.Errorf("spell %d registered, want no Light's Vigil on an enemy", id)
		}
	}
	holyShock := ret.GetSpell(core.ActionID{SpellID: 20930})
	holyShock.ApplyEffects(sim, ret.CurrentTarget, holyShock)
	holyShock.CD.Use(sim)
	if holyShock.CD.IsReady(sim) {
		t.Errorf("Holy Shock off cooldown")
	}
}
