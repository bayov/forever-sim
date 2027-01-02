package hunter

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
	googleProto "google.golang.org/protobuf/proto"
)

// The report assumption the user ruled on 2026-10-15 (hunter_shot_ap_shares):
// Arcane Shot took 10% of ranged attack power and Serpent Sting 3% a tick (the forever-hunter
// wiki); Blizzard's 11-02 notes raise them to 15% and 5%, and the level 60 logs show Arcane Shot's
// cut 30% with its damage since Dec 4, to 10.5% (Warcraft Logs, 2026-12-21). Raptor Strike adds the
// client's 35 / 40 / 55 / 70 from rank 5 up (rank 8: user ruling 2026-12-23, Forever's Warcraft Logs
// read 75 [72, 78]; it was 96, hunter_raptor_31plus, since 2026-10-15).
func TestHunterShotSharesAndRaptorStrike(t *testing.T) {
	if arcaneShotRAPCoefficient != 0.105 {
		t.Errorf("Arcane Shot takes %v of ranged attack power, want 0.105", arcaneShotRAPCoefficient)
	}
	if serpentStingRAPPerTick != 0.05 {
		t.Errorf("Serpent Sting takes %v of ranged attack power a tick, want 0.05", serpentStingRAPPerTick)
	}
	for rank, want := range map[int]float64{5: 35, 6: 40, 7: 55, 8: 70} {
		if got := RaptorStrikeBaseDamage[rank]; got != want {
			t.Errorf("Raptor Strike rank %d adds %v, want %v", rank, got, want)
		}
	}
}

// newHunterPetSim builds a level 60 hunter with a cat at the given attack speed, under the ruleset.
func newHunterPetSim(t *testing.T, speed proto.Hunter_Options_PetAttackSpeed, ruleset proto.Ruleset) (*core.Simulation, *Hunter) {
	return newHunterPetSimWith(t, speed, ruleset, nil)
}

func newHunterPetSimWith(t *testing.T, speed proto.Hunter_Options_PetAttackSpeed, ruleset proto.Ruleset, consumes *proto.Consumes) (*core.Simulation, *Hunter) {
	return newHunterPetSimOpts(t, &proto.Hunter_Options{
		PetType:        proto.Hunter_Options_Cat,
		PetUptime:      1,
		PetAttackSpeed: speed,
	}, ruleset, consumes, 0, 1)
}

// newHunterPetSimOpts builds a level 60 hunter with the given options, standing at the distance from
// the first of the targets.
func newHunterPetSimOpts(t *testing.T, options *proto.Hunter_Options, ruleset proto.Ruleset, consumes *proto.Consumes, distance float64, targets int) (*core.Simulation, *Hunter) {
	player := &proto.Player{
		Consumes:           consumes,
		Class:              proto.Class_ClassHunter,
		Race:               proto.Race_RaceHuman,
		Level:              60,
		Equipment:          &proto.EquipmentSpec{},
		DistanceFromTarget: distance,
		Spec:               &proto.Player_Hunter{Hunter: &proto.Hunter{Options: options}},
	}
	encounter := &proto.Encounter{Duration: 60}
	for i := 0; i < targets; i++ {
		encounter.Targets = append(encounter.Targets, core.NewDefaultTarget())
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Ruleset: ruleset, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(HunterAgent).GetHunter()
}

// Under Forever a pet takes no consumables: the pet scrolls' spells carry
// SPELL_ATTR3_ONLY_TARGET_PLAYERS (wowsims/forever a1d94ad2f0, abbf9e3a6f). Classic's pet takes them.
func TestForeverPetTakesNoConsumables(t *testing.T) {
	scrolls := &proto.Consumes{PetAttackPowerConsumable: 1, PetAgilityConsumable: 1, PetStrengthConsumable: 1}
	for _, c := range []struct {
		ruleset  proto.Ruleset
		strength float64
	}{{proto.Ruleset_RulesetForever, 0}, {proto.Ruleset_RulesetClassic, 30}} {
		_, without := newHunterPetSimWith(t, proto.Hunter_Options_Two, c.ruleset, nil)
		_, with := newHunterPetSimWith(t, proto.Hunter_Options_Two, c.ruleset, scrolls)
		if got := with.pet.GetStat(stats.Strength) - without.pet.GetStat(stats.Strength); math.Abs(got-c.strength) > 1e-6 {
			t.Errorf("%s: the pet scrolls gave the pet %.1f Strength, want %.0f", c.ruleset, got, c.strength)
		}
	}
}

// A pet's hit and its speed (user ruling 2026-10-15, settled by logs 2026-12-09): under Forever a pet's white hit
// scales with its attack speed as in Classic, so a 1.0 sec pet hits half as hard as a 2.0 sec pet.
// A 2.0 sec pet's hit is the creature dps for level 60 (72.5435 since hotfix push 114504, which
// Forever's Warcraft Logs read as the swing's x1.20, user ruling 2026-12-21) less the pet's own attack
// power's share (0.7 of it) over 2 sec (wowsims/forever 71d4f46012), 20% either side. The swing is 2.0 sec sped up by the beast's passive's row: Faster Attack VII 100%,
// III 33%, Slower Attack III -26%. Classic keeps its 18.17 to 27.66 a second and round speeds.
func TestForeverPetHitScalesWithSpeed(t *testing.T) {
	for _, c := range []struct {
		speed            proto.Hunter_Options_PetAttackSpeed
		forever, classic float64
	}{
		{proto.Hunter_Options_One, 1.0, 1.0},
		{proto.Hunter_Options_OneFive, 2 / 1.33, 1.5},
		{proto.Hunter_Options_Two, 2.0, 2.0},
		{proto.Hunter_Options_TwoSeven, 2 / 0.74, 2.7},
	} {
		for _, r := range []struct {
			ruleset  proto.Ruleset
			min, max float64
			seconds  float64
		}{
			{proto.Ruleset_RulesetForever, 0.7 * 72.5435 * 0.8, 0.7 * 72.5435 * 1.2, c.forever},
			{proto.Ruleset_RulesetClassic, 18.17, 27.66, c.classic},
		} {
			_, hunter := newHunterPetSim(t, c.speed, r.ruleset)
			mh := hunter.pet.AutoAttacks.MH()
			if math.Abs(mh.BaseDamageMin-r.min*r.seconds) > 1e-9 || math.Abs(mh.BaseDamageMax-r.max*r.seconds) > 1e-9 {
				t.Errorf("ruleset %v: a %.3f sec pet hits for %.2f to %.2f, want %.2f to %.2f", r.ruleset, r.seconds, mh.BaseDamageMin, mh.BaseDamageMax, r.min*r.seconds, r.max*r.seconds)
			}
			if math.Abs(mh.SwingSpeed-r.seconds) > 1e-9 {
				t.Errorf("ruleset %v: the pet swings every %.3f sec, want %.3f", r.ruleset, mh.SwingSpeed, r.seconds)
			}
		}
	}
}

// Cobra Reflexes (25076) speeds the pet up 30%, and its hits shrink with the speed (report assumption
// hunter_pet_speed's reading, user ruling 2026-10-23, back since 2026-12-22). Neither ruleset gives the pet Pet Aggression: no
// trainer teaches it under Forever (user ruling 2026-11-01).
func TestForeverCobraReflexesNoPetAggression(t *testing.T) {
	for _, c := range []struct {
		ruleset proto.Ruleset
		swing   float64
		bonus   float64
	}{
		{proto.Ruleset_RulesetForever, 1 / 1.3, 0},
		{proto.Ruleset_RulesetClassic, 1, 0},
	} {
		_, hunter := newHunterPetSimOpts(t, &proto.Hunter_Options{
			PetType: proto.Hunter_Options_Cat, PetUptime: 1, PetAttackSpeed: proto.Hunter_Options_One, CobraReflexes: true,
		}, c.ruleset, nil, 0, 1)
		mh := hunter.pet.AutoAttacks.MH()
		if math.Abs(mh.SwingSpeed-c.swing) > 1e-9 {
			t.Errorf("ruleset %v: a 1.0 sec pet with Cobra Reflexes swings every %.4f sec, want %.4f", c.ruleset, mh.SwingSpeed, c.swing)
		}
		if c.ruleset == proto.Ruleset_RulesetForever {
			// The hit, its base and its attack power share (attack power / 14 x SwingSpeed), shrinks
			// with the faster swing: the damage multiplier is the same pet's without Cobra Reflexes.
			_, plain := newHunterPetSimOpts(t, &proto.Hunter_Options{
				PetType: proto.Hunter_Options_Cat, PetUptime: 1, PetAttackSpeed: proto.Hunter_Options_One,
			}, c.ruleset, nil, 0, 1)
			pmh := plain.pet.AutoAttacks.MH()
			mult := hunter.pet.AutoAttacks.MHConfig().DamageMultiplier
			pmult := plain.pet.AutoAttacks.MHConfig().DamageMultiplier
			if math.Abs(mult-pmult) > 1e-9 {
				t.Errorf("ruleset %v: the damage multiplier is %.4f with Cobra Reflexes, want the plain pet's %.4f", c.ruleset, mult, pmult)
			}
			if got, want := mh.BaseDamageMin, pmh.BaseDamageMin/1.3; math.Abs(got-want) > 1e-9 {
				t.Errorf("ruleset %v: the pet's least hit before attack power is %.2f with Cobra Reflexes, want %.2f", c.ruleset, got, want)
			}
		}
		if got := hunter.pet.PseudoStats.BonusPhysicalDamage; got != c.bonus {
			t.Errorf("ruleset %v: Pet Aggression adds %.0f a hit, want %.0f", c.ruleset, got, c.bonus)
		}
	}
}

// Under Forever a pet casts its family's abilities from client 70532's skill lines, longest cooldown
// first, and closes in with Charge, Dash or Dive. The Bat learns Bite and Dive and the Carrion Bird
// Bite, Claw, Demoralizing Screech and Dive (skill lines 653 and 213). Classic's Bat keeps its Screech.
func TestForeverPetFamilyAbilities(t *testing.T) {
	ids := func(spells []*core.Spell) []int32 {
		var got []int32
		for _, spell := range spells {
			got = append(got, spell.ActionID.SpellID)
		}
		return got
	}
	for _, c := range []struct {
		pet              proto.Hunter_Options_PetType
		actions, closers []int32
	}{
		{proto.Hunter_Options_Bat, []int32{17261}, []int32{23148}},
		{proto.Hunter_Options_CarrionBird, []int32{17261, 24579, 3009}, []int32{23148}},
		{proto.Hunter_Options_Owl, []int32{1265058, 3009}, []int32{23148}},
		{proto.Hunter_Options_Raptor, []int32{1265069, 17261, 3009}, []int32{23110}},
		{proto.Hunter_Options_Boar, []int32{17261}, []int32{27685, 23110}},
		{proto.Hunter_Options_Wolf, []int32{24597, 17261}, []int32{23110}},
		{proto.Hunter_Options_Fox, []int32{1310612, 17261}, []int32{23110}},
		{proto.Hunter_Options_Gorilla, []int32{1264455, 17261}, []int32{23110}},
		{proto.Hunter_Options_Tallstrider, []int32{17261, 1265904}, []int32{23110}},
	} {
		_, hunter := newHunterPetSimOpts(t, &proto.Hunter_Options{PetType: c.pet, PetUptime: 1}, proto.Ruleset_RulesetForever, nil, 0, 1)
		var actions []*core.Spell
		for _, action := range hunter.pet.foreverActions {
			actions = append(actions, action.spell)
		}
		if got := ids(actions); !slices.Equal(got, c.actions) {
			t.Errorf("%v: abilities %v, want %v", c.pet, got, c.actions)
		}
		if got := ids(hunter.pet.closers); !slices.Equal(got, c.closers) {
			t.Errorf("%v: closers %v, want %v", c.pet, got, c.closers)
		}
	}

	_, hunter := newHunterPetSimOpts(t, &proto.Hunter_Options{PetType: proto.Hunter_Options_Bat, PetUptime: 1}, proto.Ruleset_RulesetClassic, nil, 0, 1)
	if pet := hunter.pet; pet.specialAbility.SpellCode != SpellCode_HunterPetBite || pet.focusDump.SpellCode != SpellCode_HunterPetScreech {
		t.Errorf("Classic's Bat: abilities %d and %d, want Bite and Screech", pet.specialAbility.SpellCode, pet.focusDump.SpellCode)
	}
}

func foreverPetSpell(hunter *Hunter, spellID int32) *core.Spell {
	for _, action := range hunter.pet.foreverActions {
		if action.spell.ActionID.SpellID == spellID {
			return action.spell
		}
	}
	return nil
}

// Demoralizing Screech's attack power reduction reaches every enemy within 5 yd of the pet (24579
// effect 2, radius 5), which is every enemy the sim has.
func TestForeverScreechHitsEveryEnemy(t *testing.T) {
	sim, hunter := newHunterPetSimOpts(t, &proto.Hunter_Options{PetType: proto.Hunter_Options_CarrionBird, PetUptime: 1}, proto.Ruleset_RulesetForever, nil, 0, 2)
	screech := foreverPetSpell(hunter, 24579)
	targets := sim.Encounter.TargetUnits
	aura := func(target *core.Unit) *core.Aura { return target.GetAura("Demoralizing Screech") }
	for i := 0; i < 100 && !aura(targets[0]).IsActive(); i++ {
		screech.ApplyEffects(sim, targets[0], screech)
	}
	for i, target := range targets {
		if !aura(target).IsActive() {
			t.Errorf("enemy %d has no Demoralizing Screech once it lands", i+1)
		}
	}
}

// Furious Howl rank 4 (24597: 82 and 0.4 a level from 56) gives the wolf and the hunter 83 melee
// attack power, and under Forever it doesn't stack with Battle Shout (wowsims/forever b1c943e9ac):
// the stronger counts.
func TestForeverFuriousHowl(t *testing.T) {
	sim, hunter := newHunterPetSimOpts(t, &proto.Hunter_Options{PetType: proto.Hunter_Options_Wolf, PetUptime: 1}, proto.Ruleset_RulesetForever, nil, 0, 1)
	howl := foreverPetSpell(hunter, 24597)
	hunterAP, petAP := hunter.GetStat(stats.AttackPower), hunter.pet.GetStat(stats.AttackPower)
	howl.ApplyEffects(sim, sim.Encounter.TargetUnits[0], howl)
	if got := hunter.GetStat(stats.AttackPower) - hunterAP; got != 83 {
		t.Errorf("Furious Howl gives the hunter %.1f attack power, want 83", got)
	}
	if got := hunter.pet.GetStat(stats.AttackPower) - petAP; got != 83 {
		t.Errorf("Furious Howl gives the wolf %.1f attack power, want 83", got)
	}

	player := &proto.Player{
		Class:     proto.Class_ClassHunter,
		Race:      proto.Race_RaceHuman,
		Level:     60,
		Equipment: &proto.EquipmentSpec{},
		Spec: &proto.Player_Hunter{Hunter: &proto.Hunter{Options: &proto.Hunter_Options{
			PetType: proto.Hunter_Options_Wolf, PetUptime: 1,
		}}},
	}
	sim = core.NewSim(&proto.RaidSimRequest{
		Raid: core.SinglePlayerRaidProto(player, &proto.PartyBuffs{},
			&proto.RaidBuffs{BattleShout: proto.TristateEffect_TristateEffectRegular}, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{core.NewDefaultTarget()}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	hunter = sim.Raid.Parties[0].Players[0].(HunterAgent).GetHunter()
	howl = foreverPetSpell(hunter, 24597)
	shoutAP := hunter.GetStat(stats.AttackPower)
	howl.ApplyEffects(sim, sim.Encounter.TargetUnits[0], howl)
	if got := hunter.GetStat(stats.AttackPower) - shoutAP; got != 0 {
		t.Errorf("Furious Howl adds %.1f attack power over Battle Shout, want none", got)
	}
	hunter.GetAura("Battle Shout").Deactivate(sim)
	if got := shoutAP - hunter.GetStat(stats.AttackPower); got != 115-83 {
		t.Errorf("Battle Shout's end takes %.1f attack power, want its 115 (rank 6 at 60) less the howl's 83", got)
	}
}

// Savage Rend rank 5 (1265069) is a bleed of 26 a tick every 3 sec for 18 sec, and Dust Cloud rank 5
// (1265904) takes 505 armor in the minor armor slot.
func TestForeverSavageRendAndDustCloud(t *testing.T) {
	sim, hunter := newHunterPetSimOpts(t, &proto.Hunter_Options{PetType: proto.Hunter_Options_Raptor, PetUptime: 1}, proto.Ruleset_RulesetForever, nil, 0, 1)
	target := sim.Encounter.TargetUnits[0]
	rend := foreverPetSpell(hunter, 1265069)
	for i := 0; i < 100 && !rend.Dot(target).IsActive(); i++ {
		rend.ApplyEffects(sim, target, rend)
	}
	dot := rend.Dot(target)
	if dot.NumberOfTicks != 6 || dot.TickLength != 3*time.Second {
		t.Errorf("Savage Rend ticks %d times every %v, want 6 every 3s", dot.NumberOfTicks, dot.TickLength)
	}
	if dot.SnapshotBaseDamage != 26 {
		t.Errorf("Savage Rend ticks for %.1f before modifiers, want 26", dot.SnapshotBaseDamage)
	}

	sim, hunter = newHunterPetSimOpts(t, &proto.Hunter_Options{PetType: proto.Hunter_Options_Tallstrider, PetUptime: 1}, proto.Ruleset_RulesetForever, nil, 0, 1)
	target = sim.Encounter.TargetUnits[0]
	cloud := foreverPetSpell(hunter, 1265904)
	armor := target.GetStat(stats.Armor)
	for i := 0; i < 100 && target.GetAura("Dust Cloud") == nil || !target.GetAura("Dust Cloud").IsActive(); i++ {
		cloud.ApplyEffects(sim, target, cloud)
	}
	if got := armor - target.GetStat(stats.Armor); got != 505 {
		t.Errorf("Dust Cloud takes %.0f armor, want 505", got)
	}
}

// Thunderstomp reaches 4 enemies around the pet (1264455: MaxTargets 4) and Swipe chains to 3
// (1264502: ChainTargets 3).
func TestForeverPetAreaStrikes(t *testing.T) {
	for _, c := range []struct {
		pet     proto.Hunter_Options_PetType
		spellID int32
		targets int
	}{
		{proto.Hunter_Options_Gorilla, 1264455, 4},
		{proto.Hunter_Options_Bear, 1264502, 3},
	} {
		sim, hunter := newHunterPetSimOpts(t, &proto.Hunter_Options{PetType: c.pet, PetUptime: 1}, proto.Ruleset_RulesetForever, nil, 0, 5)
		spell := foreverPetSpell(hunter, c.spellID)
		spell.ApplyEffects(sim, sim.Encounter.TargetUnits[0], spell)
		reached := 0
		for _, target := range sim.Encounter.TargetUnits {
			m := spell.SpellMetrics()[target.UnitIndex]
			if m.Hits+m.Crits+m.Misses+m.Dodges+m.Parries+m.Blocks > 0 {
				reached++
			}
		}
		if reached != c.targets {
			t.Errorf("%v: %d reaches %d of 5 enemies, want %d", c.pet, c.spellID, reached, c.targets)
		}
	}
}

// The boar charges from 25 yd (27685: 8 to 25 yd) and is in melee range at once, and the other
// families Dash in (23110: 80% movement speed), 20 yd in about 1.6 sec rather than 2.8.
func TestForeverPetClosers(t *testing.T) {
	for _, c := range []struct {
		pet    proto.Hunter_Options_PetType
		at     time.Duration
		closer int32
	}{
		{proto.Hunter_Options_Boar, time.Millisecond * 600, 27685},
		{proto.Hunter_Options_Cat, time.Millisecond * 1700, 23110},
	} {
		sim, hunter := newHunterPetSimOpts(t, &proto.Hunter_Options{PetType: c.pet, PetUptime: 1}, proto.Ruleset_RulesetForever, nil, 25, 1)
		for sim.CurrentTime < c.at && !sim.Step() {
		}
		if pet := hunter.pet; pet.DistanceFromTarget > core.MaxMeleeAttackDistance || pet.IsMoving() {
			t.Errorf("%v: the pet is %.0f yd away at %v, want in melee range", c.pet, pet.DistanceFromTarget, c.at)
		}
		if casts := hunter.pet.closers[0].SpellMetrics()[0].Casts; casts != 1 || hunter.pet.closers[0].ActionID.SpellID != c.closer {
			t.Errorf("%v: closer %d cast %d times, want %d once", c.pet, hunter.pet.closers[0].ActionID.SpellID, casts, c.closer)
		}
	}
}

// Under Forever the pet starts at the hunter's distance and runs in at 7 yd a sec before it swings
// (wowsims/forever's StartsAtOwnerDistance): 20 yd from 25 yd. Classic's pet starts in melee range.
func TestForeverPetRunsIn(t *testing.T) {
	for _, c := range []struct {
		ruleset proto.Ruleset
		start   float64
	}{
		{proto.Ruleset_RulesetForever, 25},
		{proto.Ruleset_RulesetClassic, 0},
	} {
		sim, hunter := newHunterPetSimOpts(t, &proto.Hunter_Options{
			PetType: proto.Hunter_Options_Cat, PetUptime: 1, PetAttackSpeed: proto.Hunter_Options_Two,
		}, c.ruleset, nil, 25, 1)
		pet := hunter.pet
		if pet.DistanceFromTarget != c.start {
			t.Errorf("ruleset %v: the pet starts %.0f yd away, want %.0f", c.ruleset, pet.DistanceFromTarget, c.start)
		}
		for sim.CurrentTime < 5*time.Second && !sim.Step() {
		}
		if pet.DistanceFromTarget > core.MaxMeleeAttackDistance || pet.IsMoving() {
			t.Errorf("ruleset %v: the pet is %.0f yd away at 5 sec, want in melee range", c.ruleset, pet.DistanceFromTarget)
		}
		melee := pet.AutoAttacks.MHAuto()
		if c.ruleset == proto.Ruleset_RulesetForever && melee.SpellMetrics()[0].Casts != 2 {
			t.Errorf("ruleset %v: the pet swung %d times in 5 sec, want 2 after running in for 2.8 sec", c.ruleset, melee.SpellMetrics()[0].Casts)
		}
	}
}

// Under Forever a pet's attack power is its own 30% of the creature dps as attack power (304.7 at 60,
// on hotfix push 114504's 72.5435, user ruling 2026-12-23) and 10% of the hunter's ranged attack
// power, with none from Strength (wowsims/forever 643d636345). Its crit is the hunter's with none from Agility (e56aaeb1a9, 684209eb0a), and it takes the
// hunter's hit as melee hit and 17/8 of it as spell hit (9ce48b6aba). Classic's pet keeps 2 attack
// power a point of Strength and its Agility crit.
func TestForeverPetStats(t *testing.T) {
	sim, hunter := newHunterPetSim(t, proto.Hunter_Options_Two, proto.Ruleset_RulesetForever)
	pet := hunter.pet
	if got, want := pet.GetStat(stats.AttackPower), 0.3*14*72.5435+0.1*hunter.GetStat(stats.RangedAttackPower); math.Abs(got-want) > 1e-6 {
		t.Errorf("pet attack power %.2f, want %.2f", got, want)
	}
	if got, want := pet.GetStat(stats.MeleeCrit), hunter.GetStat(stats.MeleeCrit); math.Abs(got-want) > 1e-9 {
		t.Errorf("pet crit %.4f%%, want the hunter's %.4f%%", got, want)
	}

	ap, crit := pet.GetStat(stats.AttackPower), pet.GetStat(stats.MeleeCrit)
	pet.AddStatDynamic(sim, stats.Strength, 100)
	pet.AddStatDynamic(sim, stats.Agility, 100)
	if got := pet.GetStat(stats.AttackPower); got != ap {
		t.Errorf("100 pet Strength moves its attack power from %.2f to %.2f, want no change", ap, got)
	}
	if got := pet.GetStat(stats.MeleeCrit); got != crit {
		t.Errorf("100 pet Agility moves its crit from %.4f to %.4f, want no change", crit, got)
	}

	melee, spell := pet.GetStat(stats.MeleeHit), pet.GetStat(stats.SpellHit)
	hunter.AddStatDynamic(sim, stats.MeleeHit, 4*core.MeleeHitRatingPerHitChance)
	if got := pet.GetStat(stats.MeleeHit) - melee; math.Abs(got-4*core.MeleeHitRatingPerHitChance) > 1e-9 {
		t.Errorf("4%% hunter hit gives the pet %.4f melee hit, want 4%%", got)
	}
	if got := pet.GetStat(stats.SpellHit) - spell; math.Abs(got-8.5*core.SpellHitRatingPerHitChance) > 1e-9 {
		t.Errorf("4%% hunter hit gives the pet %.4f spell hit, want 8.5%%", got)
	}

	sim, hunter = newHunterPetSim(t, proto.Hunter_Options_Two, proto.Ruleset_RulesetClassic)
	ap = hunter.pet.GetStat(stats.AttackPower)
	hunter.pet.AddStatDynamic(sim, stats.Strength, 100)
	if got := hunter.pet.GetStat(stats.AttackPower) - ap; math.Abs(got-200) > 1e-9 {
		t.Errorf("Classic: 100 pet Strength gives %.2f attack power, want 200", got)
	}
}

// Under Forever the pet keeps the attack power it took at the summon: the hunter's attack power
// changing while it is out, from Aspect of the Hawk, a gear swap or a proc, doesn't move it, while its
// crit and hit still follow (wowsims/forever 8223020463, EV-0072). Summoned again, it takes the
// hunter's attack power of then.
func TestForeverPetKeepsItsSummonAttackPower(t *testing.T) {
	sim, hunter := newHunterPetSim(t, proto.Hunter_Options_Two, proto.Ruleset_RulesetForever)
	pet := hunter.pet
	ap, crit := pet.GetStat(stats.AttackPower), pet.GetStat(stats.MeleeCrit)

	hunter.AddStatDynamic(sim, stats.RangedAttackPower, 500)
	hunter.AddStatDynamic(sim, stats.MeleeCrit, 5*core.CritRatingPerCritChance)
	if got := pet.GetStat(stats.AttackPower); got != ap {
		t.Errorf("500 hunter ranged attack power moves the summoned pet's from %.2f to %.2f, want no change", ap, got)
	}
	if got := pet.GetStat(stats.MeleeCrit) - crit; math.Abs(got-5*core.CritRatingPerCritChance) > 1e-9 {
		t.Errorf("5%% hunter crit gives the pet %.4f crit, want 5%%", got)
	}

	pet.Disable(sim)
	pet.Enable(sim, pet)
	if got := pet.GetStat(stats.AttackPower) - ap; math.Abs(got-50) > 1e-6 {
		t.Errorf("summoned again, the pet's attack power is up %.2f, want the 50 of the hunter's 500", got)
	}
	hunter.AddStatDynamic(sim, stats.RangedAttackPower, -500)
	if got := pet.GetStat(stats.AttackPower) - ap; math.Abs(got-50) > 1e-6 {
		t.Errorf("the hunter losing 500 ranged attack power moves the pet's by %.2f, want it kept", got-50)
	}
}

// The hunter summons the pet with Aspect of the Hawk up (the user's ruling of 2026-11-23, a sensible
// default): the aspect going up before the pull, as the APL's prepull cast does, raises the summon's
// attack power by 10% of the aspect's, and toggling it in the fight moves nothing.
func TestForeverPetSummonedWithHawk(t *testing.T) {
	sim, hunter := newHunterPetSim(t, proto.Hunter_Options_Two, proto.Ruleset_RulesetForever)
	pet := hunter.pet
	if hunter.AspectOfTheHawkAura == nil {
		t.Fatal("no Aspect of the Hawk at 60")
	}
	sim.CurrentTime = -time.Second
	ap, rap := pet.GetStat(stats.AttackPower), hunter.GetStat(stats.RangedAttackPower)
	hunter.AspectOfTheHawkAura.Activate(sim)
	hawk := hunter.GetStat(stats.RangedAttackPower) - rap
	if hawk <= 0 {
		t.Fatalf("Aspect of the Hawk gives %.2f ranged attack power", hawk)
	}
	if got := pet.GetStat(stats.AttackPower) - ap; math.Abs(got-0.1*hawk) > 1e-6 {
		t.Errorf("Aspect of the Hawk before the pull raises the pet's attack power by %.2f, want %.2f", got, 0.1*hawk)
	}

	sim.CurrentTime = 5 * time.Second
	hunter.AspectOfTheHawkAura.Deactivate(sim)
	hunter.AspectOfTheHawkAura.Activate(sim)
	hunter.AspectOfTheHawkAura.Deactivate(sim)
	if got := pet.GetStat(stats.AttackPower) - ap; math.Abs(got-0.1*hawk) > 1e-6 {
		t.Errorf("Aspect of the Hawk toggled in the fight leaves the pet %.2f up, want the summon's %.2f", got, 0.1*hawk)
	}
}

// Lone Wolf with a pet out gives the hunter nothing and divides the pet's damage by its multiplier,
// 1.15 since Blizzard's 2026-12-04 class tuning (1.2 before; wowsims/forever 56e9bc08e0).
func TestLoneWolfWithAPet(t *testing.T) {
	_, hunter := newHunterSim(t, LoneWolfTalents, &proto.Debuffs{})
	if !hunter.Talents.LoneWolf {
		t.Fatal("LoneWolfTalents has no Lone Wolf")
	}
	if got := hunter.PseudoStats.DamageDealtMultiplier; got != 1 {
		t.Errorf("hunter damage multiplier %.4f with a pet out, want 1", got)
	}
	if got, want := hunter.pet.PseudoStats.DamageDealtMultiplier, 1.25/1.15; math.Abs(got-want) > 1e-9 {
		t.Errorf("pet damage multiplier %.4f, want happiness's 1.25 / 1.15 = %.4f", got, want)
	}
}

// Report row hunter_crit_per_agi (user ruling 2026-10-25): Forever's game files (PlayerExpectedStat)
// give the hunter Classic's crit per Agility at 60, and more at low levels: 0.2174% a point at level
// 1, what the beta's level 1 character sheets showed.
func TestForeverHunterCritPerAgility(t *testing.T) {
	if got := ForeverCritPerAgiScale(1) * core.CritPerAgi(proto.Class_ClassHunter, 1); math.Abs(got-0.2174) > 1e-9 {
		t.Errorf("level 1 crit per Agility %.4f%%, want 0.2174%%", got)
	}
	for _, level := range []int32{20, 30, 40} {
		if got := ForeverCritPerAgiScale(level); got < 1 || got > 1.06 {
			t.Errorf("level %d scale %.4f, want 1 to 1.06", level, got)
		}
	}
	for _, c := range []struct {
		ruleset proto.Ruleset
		scale   float64
	}{
		{proto.Ruleset_RulesetForever, 1},
		{proto.Ruleset_RulesetClassic, 1},
	} {
		sim, hunter := newHunterPetSim(t, proto.Hunter_Options_Two, c.ruleset)
		before := hunter.GetStat(stats.MeleeCrit)
		hunter.AddStatDynamic(sim, stats.Agility, 100)
		got := (hunter.GetStat(stats.MeleeCrit) - before) / core.CritRatingPerCritChance
		want := 100 * core.CritPerAgi(proto.Class_ClassHunter, 60) * c.scale
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("ruleset %v: 100 Agility gives %.4f%% crit, want %.4f%%", c.ruleset, got, want)
		}
	}
}

// Summon Hawk's hawk, the Warcraft Logs fit of 2026-12-21 after the 2026-12-04 class tuning: a 2.5 sec
// swing of 0.121 of the creature dps over the swing before Unleashed Fury 5/5 and Focused Fire 2/2, 20%
// either side, at 98.4 × 1.15 × 1.02 attack power a point of dps, on 80% of the hunter's ranged attack
// power plus 14 a point of the main hand's dps; the hunter's crit plus Ferocity whole (the tamed
// pet's), its hit taking misses, dodges and parries off alike, none of its expertise (EV-0074);
// Unleashed Fury and the hunter's damage done at the summon. The dive lands and the hawk appears
// 1 sec after the cast and swings at once, also when it replaces another (EV-0127). It follows the
// hunter's ranged speed but not its attack speed, and a third hawk replaces the one with the least
// time left.
func TestSummonHawkHawks(t *testing.T) {
	sim, hunter := newHunterSim(t, BeastMasteryHawkTalents, &proto.Debuffs{})
	if !hunter.Talents.SummonHawk || len(hunter.hawks) != 2 {
		t.Fatalf("Summon Hawk %v with %d hawks, want 2", hunter.Talents.SummonHawk, len(hunter.hawks))
	}
	target := hunter.CurrentTarget
	stepTo := func(at time.Duration) {
		for sim.CurrentTime < at && !sim.Step() {
		}
	}
	lifetime := func(i int) *core.Dot {
		return hunter.GetSpell(core.ActionID{SpellID: 1293527, Tag: int32(i + 1)}).AOEDot()
	}
	// Casts Summon Hawk and steps until the hawk lands in its slot, before anything else at that time.
	summon := func(slot int) {
		cast := sim.CurrentTime
		hunter.SummonHawk.ApplyEffects(sim, target, hunter.SummonHawk)
		if hunter.hawks[slot].IsEnabled() && lifetime(slot).RemainingDuration(sim) == hawkDuration {
			t.Fatalf("hawk %d is out at the cast, want it 1 sec later", slot+1)
		}
		for !(lifetime(slot).IsActive() && lifetime(slot).RemainingDuration(sim) == hawkDuration) && !sim.Step() {
		}
		if got := sim.CurrentTime - cast; got != time.Second {
			t.Errorf("hawk %d lands %v after the cast, want 1s", slot+1, got)
		}
	}
	hawk1, hawk2 := hunter.hawks[0], hunter.hawks[1]

	mh := hawk1.AutoAttacks.MH()
	if avg := 0.121 * 60.4529 * 2.5 / (1.15 * 1.02); math.Abs(mh.BaseDamageMin-avg*0.8) > 1e-9 || math.Abs(mh.BaseDamageMax-avg*1.2) > 1e-9 {
		t.Errorf("hawk swing %.2f to %.2f, want %.2f to %.2f", mh.BaseDamageMin, mh.BaseDamageMax, avg*0.8, avg*1.2)
	}
	if mh.SwingSpeed != 2.5 || math.Abs(mh.AttackPowerPerDPS-98.4*1.15*1.02) > 1e-9 {
		t.Errorf("hawk swings every %v sec at %v attack power a point of dps, want 2.5 and 115.43", mh.SwingSpeed, mh.AttackPowerPerDPS)
	}

	summon(0)
	if !hawk1.IsEnabled() || hawk2.IsEnabled() {
		t.Fatalf("after one Summon Hawk the hawks are out %v %v, want the first only", hawk1.IsEnabled(), hawk2.IsEnabled())
	}
	mainHand := hunter.WeaponFromMainHand()
	weaponAP := 14 * mainHand.DPS()
	if hunter.GetMHWeapon() == nil || weaponAP < 100 {
		t.Fatalf("the test hunter's main hand adds %.2f, want a level 60 weapon", weaponAP)
	}
	if got, want := hawk1.GetStat(stats.AttackPower), 0.8*(hunter.GetStat(stats.RangedAttackPower)+weaponAP); math.Abs(got-want) > 1e-6 {
		t.Errorf("hawk attack power %.2f, want 80%% of ranged attack power and 14 x the main hand's dps, %.2f", got, want)
	}
	if got, want := hawk1.GetStat(stats.MeleeCrit), hunter.GetStat(stats.MeleeCrit)+10*core.CritRatingPerCritChance; math.Abs(got-want) > 1e-6 {
		t.Errorf("hawk crit %.4f, want the hunter's plus Ferocity's 10%% (EV-0074), %.4f", got, want)
	}
	if hunter.pet != nil {
		if got, want := hawk1.GetStat(stats.MeleeCrit), hunter.pet.GetStat(stats.MeleeCrit); math.Abs(got-want) > 1e-6 {
			t.Errorf("hawk crit %.4f, want the tamed pet's %.4f (EV-0074)", got, want)
		}
	}
	if got, want := hawk1.GetStat(stats.Expertise), hunter.GetStat(stats.Expertise); got != want {
		t.Errorf("hawk expertise %.2f, want the hunter's %.2f (EV-0074 recount, user ruling 2026-12-27)", got, want)
	}
	if got, want := hawk1.GetStat(stats.MeleeHit), hunter.GetStat(stats.MeleeHit); got != want {
		t.Errorf("hawk hit %.4f, want the hunter's %.4f", got, want)
	}
	if got, want := hawk1.PseudoStats.DamageDealtMultiplier, 1.15*hunter.PseudoStats.DamageDealtMultiplier; math.Abs(got-want) > 1e-9 {
		t.Errorf("hawk damage multiplier %.4f, want Unleashed Fury times the hunter's, %.4f", got, want)
	}
	if hawk1.AutoAttacks.MainhandSwingAt() > sim.CurrentTime {
		t.Errorf("the hawk first swings at %v, want on arrival at %v", hawk1.AutoAttacks.MainhandSwingAt(), sim.CurrentTime)
	}
	rap := hunter.GetStat(stats.RangedAttackPower)
	hunter.AddStatDynamic(sim, stats.RangedAttackPower, 100)
	if got := hawk1.GetStat(stats.AttackPower) - 0.8*(rap+weaponAP); math.Abs(got-80) > 1e-6 {
		t.Errorf("100 hunter ranged attack power gives the hawk %.2f attack power, want 80", got)
	}
	hunter.AddStatDynamic(sim, stats.RangedAttackPower, -100)

	quiver := hunter.PseudoStats.RangedSpeedMultiplier
	if quiver < 1.15 {
		t.Fatalf("hunter ranged speed %v, want the 15%% quiver at least", quiver)
	}
	if got := hawk1.SwingSpeed(); math.Abs(got-quiver) > 1e-9 {
		t.Errorf("hawk speed %.4f, want the hunter's ranged %.4f", got, quiver)
	}
	hunter.MultiplyRangedSpeed(sim, 1.3)
	hunter.MultiplyAttackSpeed(sim, 1.1)
	if got := hawk1.SwingSpeed(); math.Abs(got-quiver*1.3) > 1e-9 {
		t.Errorf("hawk speed %.4f with Quick Shots and Berserking, want the ranged %.4f", got, quiver*1.3)
	}

	stepTo(2 * time.Second)
	summon(1)
	if got := hawk2.SwingSpeed(); !hawk2.IsEnabled() || math.Abs(got-quiver*1.3) > 1e-9 {
		t.Errorf("second hawk out %v at speed %.4f, want out at %.4f", hawk2.IsEnabled(), got, quiver*1.3)
	}
	hunter.MultiplyAttackSpeed(sim, 1/1.1)
	hunter.MultiplyRangedSpeed(sim, 1/1.3)
	for i, hawk := range hunter.hawks {
		if got := hawk.SwingSpeed(); math.Abs(got-quiver) > 1e-9 {
			t.Errorf("hawk %d speed %.4f after the hastes fade, want %.4f", i+1, got, quiver)
		}
	}

	stepTo(4 * time.Second)
	left2 := lifetime(1).RemainingDuration(sim) - time.Second
	summon(0)
	if got := lifetime(0).RemainingDuration(sim); got != hawkDuration || lifetime(1).RemainingDuration(sim) != left2 {
		t.Errorf("a third hawk left %v and %v, want the first replaced (18s) and the second at %v", got, lifetime(1).RemainingDuration(sim), left2)
	}
	if !hawk1.IsEnabled() || hawk1.AutoAttacks.MainhandSwingAt() > sim.CurrentTime {
		t.Errorf("the replaced hawk is out %v and swings at %v, want out and swinging at %v", hawk1.IsEnabled(), hawk1.AutoAttacks.MainhandSwingAt(), sim.CurrentTime)
	}

	stepTo(25 * time.Second)
	for i, hawk := range hunter.hawks {
		if hawk.IsEnabled() {
			t.Errorf("hawk %d still out after 18 sec", i+1)
		}
		if got := hawk.SwingSpeed(); math.Abs(got-1) > 1e-9 {
			t.Errorf("hawk %d keeps speed %.4f once gone, want 1", i+1, got)
		}
		if got := hawk.PseudoStats.DamageDealtMultiplier; math.Abs(got-1.15) > 1e-9 {
			t.Errorf("hawk %d keeps damage multiplier %.4f once gone, want Unleashed Fury's 1.15", i+1, got)
		}
	}
}

// Under Forever Explosive Trap's ten ticks take no ranged attack power, rank 3's 33 alone (EV-0068),
// while its hit takes 10% of it.
func TestForeverExplosiveTrapTicksTakeNoAttackPower(t *testing.T) {
	sim, hunter := newHunterSim(t, "502-005005-500230230250122151", &proto.Debuffs{})
	hunter.DistanceFromTarget = 0
	trap := hunter.ExplosiveTrap
	trap.ApplyEffects(sim, hunter.CurrentTarget, trap)
	for sim.CurrentTime < time.Second && !trap.AOEDot().IsActive() && !sim.Step() {
	}
	dot := trap.AOEDot()
	if !dot.IsActive() {
		t.Fatal("Explosive Trap's ticks never started")
	}
	if got, want := dot.SnapshotBaseDamage, 33.0; math.Abs(got-want) > 1e-6 {
		t.Errorf("Explosive Trap ticks for %.2f before modifiers, want %.2f", got, want)
	}
}

// The given Furious Howl (core.ForeverFuriousHowlAt) has the wolf's own ranks at every level.
func TestForeverGivenFuriousHowlMatchesPet(t *testing.T) {
	for level := int32(1); level <= 60; level++ {
		rank, ok := foreverPetRankAt(level, foreverPetRanks[FuriousHowl])
		spellID, ap, gok := core.ForeverFuriousHowlAt(level)
		if ok != gok || (ok && (rank.spellID != spellID || math.Floor(rank.amount(level)) != ap)) {
			t.Errorf("level %d: the pet's %v %d %.0f, the given %v %d %.0f", level, ok, rank.spellID, math.Floor(rank.amount(level)), gok, spellID, ap)
		}
	}
}

// Under Forever the pet swings at its owner's melee speed on top of its own (wowsims/forever
// d729b13992, user ruling 2026-11-12): the owner's Rapid Fire speeds it up 40% while it lasts, its
// own Frenzy multiplies with that, and the owner's ranged speed (Quick Shots) leaves it alone. Under
// Classic the owner's speed doesn't reach it.
func TestForeverPetSwingsAtItsOwnersMeleeSpeed(t *testing.T) {
	sim, hunter := newHunterPetSim(t, proto.Hunter_Options_Two, proto.Ruleset_RulesetForever)
	for sim.CurrentTime < time.Second && !sim.Step() {
	}
	pet := hunter.pet
	swing := pet.AutoAttacks.MainhandSwingSpeed
	near := func(got, want time.Duration) bool { return (got - want).Abs() <= time.Millisecond }

	base := swing()
	if !near(base, 2*time.Second) {
		t.Fatalf("the pet swings every %v, want 2s", base)
	}

	// Quick Shots: 30% ranged attack speed.
	hunter.MultiplyRangedSpeed(sim, 1.3)
	if got := swing(); got != base {
		t.Errorf("the owner's ranged speed moved the pet's swing from %v to %v", base, got)
	}
	hunter.MultiplyRangedSpeed(sim, 1/1.3)

	hunter.RapidFireAura.Activate(sim)
	if got, want := swing(), time.Duration(float64(base)/1.4); !near(got, want) {
		t.Errorf("with the owner's Rapid Fire up the pet swings every %v, want %v", got, want)
	}
	pet.MultiplyAttackSpeed(sim, 1.3) // Frenzy
	if got, want := swing(), time.Duration(float64(base)/1.4/1.3); !near(got, want) {
		t.Errorf("with Rapid Fire and Frenzy the pet swings every %v, want %v", got, want)
	}
	pet.MultiplyAttackSpeed(sim, 1/1.3)

	// Dismissed under Rapid Fire, the pet sheds the owner's speed, and comes back without it.
	pet.Disable(sim)
	if got := pet.PseudoStats.MeleeSpeedMultiplier; math.Abs(got-1) > 1e-9 {
		t.Errorf("the dismissed pet keeps a melee speed of %v, want 1", got)
	}
	hunter.RapidFireAura.Deactivate(sim)
	pet.Enable(sim, pet)
	if got := pet.PseudoStats.MeleeSpeedMultiplier; math.Abs(got-1) > 1e-9 {
		t.Errorf("after Rapid Fire the pet's melee speed is %v, want 1", got)
	}
	hunter.RapidFireAura.Activate(sim)
	if got := pet.PseudoStats.MeleeSpeedMultiplier; math.Abs(got-1.4) > 1e-9 {
		t.Errorf("the summoned pet's melee speed under Rapid Fire is %v, want 1.4", got)
	}

	sim, hunter = newHunterPetSim(t, proto.Hunter_Options_Two, proto.Ruleset_RulesetClassic)
	for sim.CurrentTime < time.Second && !sim.Step() {
	}
	base = hunter.pet.AutoAttacks.MainhandSwingSpeed()
	hunter.MultiplyMeleeSpeed(sim, 1.4)
	if got := hunter.pet.AutoAttacks.MainhandSwingSpeed(); got != base {
		t.Errorf("under Classic the owner's melee speed moved the pet's swing from %v to %v", base, got)
	}
}

// Under Forever autocast never waits on an ability short of focus: it passes to the next one on the
// bar (wowsims/forever 8223020463, user ruling 2026-11-12). The wolf at 40 focus can't pay Furious
// Howl's 60 and bites for 35.
func TestForeverPetAutocastPassesAnAbilityShortOfFocus(t *testing.T) {
	sim, hunter := newHunterPetSimOpts(t, &proto.Hunter_Options{PetType: proto.Hunter_Options_Wolf, PetUptime: 1}, proto.Ruleset_RulesetForever, nil, 0, 1)
	pet := hunter.pet
	howl, bite := foreverPetSpell(hunter, 24597), foreverPetSpell(hunter, 17261)
	if howl == nil || bite == nil || pet.foreverActions[0].spell != howl {
		t.Fatalf("the wolf's bar is not Furious Howl then Bite")
	}
	if pet.CurrentFocus() < 40 {
		t.Fatalf("the wolf has %.0f focus, want 40 or more", pet.CurrentFocus())
	}
	pet.SpendFocus(sim, pet.CurrentFocus()-40, pet.NewFocusMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionNone}))
	if !howl.IsReady(sim) || howl.CanCast(sim, pet.CurrentTarget) || !bite.CanCast(sim, pet.CurrentTarget) {
		t.Fatalf("want Furious Howl ready but short of focus and Bite castable at 40 focus")
	}
	pet.foreverRotation(sim)
	if bite.SpellMetrics()[0].Casts != 1 || howl.SpellMetrics()[0].Casts != 0 {
		t.Errorf("at 40 focus the wolf cast Bite %d and Furious Howl %d times, want Bite once", bite.SpellMetrics()[0].Casts, howl.SpellMetrics()[0].Casts)
	}
}

// Under Forever autocast decides in 0.8 sec steps, two after a cast (EV-0187): a decision that casts
// puts the next 1.6 sec on, one with nothing to cast 0.8 sec. It picks evenly among what it can cast
// (Bite or Claw about half each) and casts Savage Rend 11.3% of the times it could.
func TestForeverPetAutocastStepsAndPicks(t *testing.T) {
	sim, hunter := newHunterPetSimOpts(t, &proto.Hunter_Options{PetType: proto.Hunter_Options_Raptor, PetUptime: 1}, proto.Ruleset_RulesetForever, nil, 0, 1)
	pet := hunter.pet
	rend, bite, claw := foreverPetSpell(hunter, 1265069), foreverPetSpell(hunter, 17261), foreverPetSpell(hunter, 3009)
	if rend == nil || bite == nil || claw == nil {
		t.Fatal("the Raptor lacks Savage Rend, Bite or Claw")
	}
	metrics := pet.NewFocusMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionNone})

	pet.nextAutocast = sim.CurrentTime
	pet.foreverRotation(sim)
	if got := pet.nextAutocast - sim.CurrentTime; got != 1600*time.Millisecond {
		t.Errorf("after a cast the next autocast decision is %v on, want 1.6s", got)
	}
	pet.SpendFocus(sim, pet.CurrentFocus(), metrics)
	pet.GCD.Reset()
	pet.nextAutocast = sim.CurrentTime
	pet.foreverRotation(sim)
	if got := pet.nextAutocast - sim.CurrentTime; got != 800*time.Millisecond {
		t.Errorf("with nothing to cast the next autocast decision is %v on, want 0.8s", got)
	}

	casts := func(spell *core.Spell) int { return int(spell.SpellMetrics()[0].Casts) }
	rend0, bite0, claw0 := casts(rend), casts(bite), casts(claw)
	const n = 20000
	for i := 0; i < n; i++ {
		pet.AddFocus(sim, 100, metrics)
		for _, spell := range []*core.Spell{rend, bite, claw} {
			if spell.CD.Timer != nil {
				spell.CD.Reset()
			}
		}
		pet.GCD.Reset()
		pet.foreverCastRandomReady(sim, pet.CurrentTarget)
	}
	rends, bites, claws := casts(rend)-rend0, casts(bite)-bite0, casts(claw)-claw0
	if got := float64(rends) / n; math.Abs(got-0.113) > 0.012 {
		t.Errorf("Savage Rend cast %.3f of the times it could, want 0.113", got)
	}
	if got := float64(bites) / float64(bites+claws); math.Abs(got-0.5) > 0.02 {
		t.Errorf("Bite %.3f of Bite and Claw picks, want 0.5", got)
	}
}

// Under Forever the pet's white swing and its abilities both take the crit the pet inherits from the
// hunter, since the 2026-11-24 hotfix (EV-0134), through changes to the hunter's crit in the fight. The
// swing has 5% of its own on top and loses the whole 4.8 to a level 63 target; the abilities have
// neither (user ruling 2027-01-02, Forever's Warcraft Logs, 53 hunters).
func TestForeverPetWhiteSwingTakesInheritedCrit(t *testing.T) {
	sim, hunter := newHunterPetSimOpts(t, &proto.Hunter_Options{PetType: proto.Hunter_Options_Wolf, PetUptime: 1}, proto.Ruleset_RulesetForever, nil, 0, 1)
	pet := hunter.pet
	target := sim.GetTargetUnit(0)
	attackTable := pet.AttackTables[target.UnitIndex][proto.CastType_CastTypeMainHand]
	white := pet.AutoAttacks.MHAuto()
	bite := foreverPetSpell(hunter, 17261)
	if bite == nil {
		t.Fatal("the Wolf has no Bite")
	}
	for _, bonus := range []float64{0, 20, 5} {
		hunter.AddStatDynamic(sim, stats.MeleeCrit, bonus*core.CritRatingPerCritChance)
		white.ApplyEffects(sim, target, white)
		inherited := hunter.GetStat(stats.MeleeCrit) / (core.CritRatingPerCritChance * 100)
		own := (pet.GetStat(stats.MeleeCrit) - hunter.GetStat(stats.MeleeCrit)) / (core.CritRatingPerCritChance * 100)
		if got, want := white.PhysicalCritChance(attackTable), own+inherited+0.05-0.048; math.Abs(got-want) > 1e-9 {
			t.Errorf("hunter crit %.2f: white swing crit %.4f, want %.4f with the hunter's", inherited, got, want)
		}
		if got, want := bite.PhysicalCritChance(attackTable), own+inherited; math.Abs(got-want) > 1e-9 {
			t.Errorf("hunter crit %.2f: Bite crit %.4f, want %.4f with the hunter's", inherited, got, want)
		}
	}
}

// A hawk's hit takes off only its misses and the hunter's expertise only its dodges, since the
// 2026-12-08 hotfix (user ruling 2026-12-27; wowsims/forever's EV-0074 recount, our logs' 0.22% miss
// and 4.80% dodge of 13,104 swings): against the level 63 boss from behind (8% miss, Forever's 4.6%
// boss dodge), 12% hit leaves no misses and the whole 4.6% dodged, 4% hit 4% missed, and 1% expertise
// takes the dodges to 3.6%.
func TestHawkHitTable(t *testing.T) {
	sim, hunter := newHunterSim(t, BeastMasteryHawkTalents, &proto.Debuffs{})
	hawk := hunter.hawks[0]
	target := hunter.CurrentTarget
	swing := hawk.AutoAttacks.MHAuto()
	table := hawk.AttackTables[target.UnitIndex][swing.CastType]
	if math.Abs(table.BaseMissChance-0.08) > 1e-9 || math.Abs(table.BaseDodgeChance-0.046) > 1e-9 || hawk.PseudoStats.InFrontOfTarget {
		t.Fatalf("the hawk's table is %.4f miss, %.4f dodge, in front %v; want 0.08, 0.046 from behind", table.BaseMissChance, table.BaseDodgeChance, hawk.PseudoStats.InFrontOfTarget)
	}
	if got := hunter.hawkStatInheritance(stats.Stats{stats.Expertise: 100})[stats.Expertise]; got != 100 {
		t.Errorf("the hunter's 1%% expertise gives the hawk %.2f expertise, want all of it", got)
	}
	for _, c := range []struct {
		hit, expertise, miss, dodge float64
	}{{0.12, 0, 0, 0.046}, {0.04, 0, 0.04, 0.046}, {0.12, 0.01, 0, 0.036}} {
		hawk.AddStatDynamic(sim, stats.MeleeHit, c.hit*100*core.MeleeHitRatingPerHitChance-hawk.GetStat(stats.MeleeHit))
		hawk.AddStatDynamic(sim, stats.Expertise, c.expertise*100-hawk.GetStat(stats.Expertise))
		const n = 200000
		misses, dodges := 0, 0
		for i := 0; i < n; i++ {
			result := swing.CalcOutcome(sim, target, swing.OutcomeMeleeWhiteNoHitCounter)
			switch {
			case result.Outcome.Matches(core.OutcomeMiss):
				misses++
			case result.Outcome.Matches(core.OutcomeDodge):
				dodges++
			}
		}
		for _, o := range []struct {
			name      string
			got, want float64
		}{{"missed", float64(misses) / n, c.miss}, {"dodged", float64(dodges) / n, c.dodge}} {
			if math.Abs(o.got-o.want) > 4*math.Sqrt(o.want*(1-o.want)/n)+1e-9 {
				t.Errorf("at %.0f%% hit and %.0f%% expertise the hawk %s %.4f of its swings, want %.4f", c.hit*100, c.expertise*100, o.name, o.got, o.want)
			}
		}
	}
}

// Lacerating Strikes bleeds 0.367 of the landed bite against a level 63 target and the full 0.4 at level
// 60: 0.4 x core.LevelPayoutShare (user ruling 2027-01-02; 3,343 non-crit ticks of 18 hunters in the
// Dec 11 to 21 raids read 0.3670 at 63).
func TestLaceratingStrikesShareByTargetLevel(t *testing.T) {
	for _, c := range []struct {
		level int32
		want  float64
	}{{63, 0.4 * 4365 / 4763}, {62, 0.4 * 4365 / 4629}, {61, 0.4 * 4365 / 4496}, {60, 0.4}} {
		target := googleProto.Clone(core.NewDefaultTarget()).(*proto.Target)
		target.Level = c.level
		sim, hunter := newHunterSimAgainst(t, SurvivalTalents, &proto.Debuffs{}, target)
		if hunter.LaceratingStrikes == nil {
			t.Fatal("the Survival talents have no Lacerating Strikes")
		}
		bite := &core.SpellResult{Target: hunter.CurrentTarget, Damage: 700}
		hunter.procLaceratingStrikes(sim, bite)
		dot := hunter.LaceratingStrikes.Dot(hunter.CurrentTarget)
		if got := dot.SnapshotBaseDamage * float64(dot.NumberOfTicks) / bite.Damage; math.Abs(got-c.want) > 1e-9 {
			t.Errorf("against a level %d target the bleed is %.4f of the bite, want %.4f", c.level, got, c.want)
		}
	}
}

// A tamed pet's swing crits by the owner's sheet crit, Ferocity and 5% of its own less the level cut
// (0, 1, 2 and 4.8 points at 60 to 63), its abilities and spells by the owner's crit and Ferocity whole,
// and a hawk's swing as the pet's (user ruling 2027-01-02). The hawk's dive is the hunter's own attack
// and keeps the cut.
func TestForeverPetCritByTargetLevel(t *testing.T) {
	for level, cut := range map[int32]float64{60: 0, 61: 0.01, 62: 0.02, 63: 0.048} {
		target := googleProto.Clone(core.NewDefaultTarget()).(*proto.Target)
		target.Level = level
		_, hunter := newHunterSimAgainst(t, BeastMasteryHawkTalents, &proto.Debuffs{}, target)
		owner := hunter.GetStat(stats.MeleeCrit)/(100*core.CritRatingPerCritChance) + 0.02*float64(hunter.Talents.Ferocity)
		check := func(name string, got, want float64) {
			if math.Abs(got-want) > 1e-9 {
				t.Errorf("level %d: %s crits %.4f, want %.4f", level, name, got, want)
			}
		}
		pet, boss := hunter.pet, hunter.CurrentTarget
		table := pet.AttackTables[boss.UnitIndex][proto.CastType_CastTypeMainHand]
		check("the pet's swing", pet.AutoAttacks.MHAuto().PhysicalCritChance(table), owner+0.05-cut)
		check("the pet's Claw", foreverPetSpell(hunter, 3009).PhysicalCritChance(table), owner)
		spell := *foreverPetSpell(hunter, 3009)
		spell.DefenseType = core.DefenseTypeMagic
		check("a pet's spell", spell.SpellCritChance(boss), pet.GetStat(stats.SpellCrit)/(100*core.SpellCritRatingPerCritChance))
		// The hawk isn't out yet, so it hasn't taken the hunter's crit (hawkStatInheritance).
		hawk := hunter.hawks[0]
		check("the hawk's swing", hawk.AutoAttacks.MHAuto().PhysicalCritChance(hawk.AttackTables[boss.UnitIndex][proto.CastType_CastTypeMainHand]), hawk.GetStat(stats.MeleeCrit)/(100*core.CritRatingPerCritChance)+0.05-cut)
		dive := hunter.SummonHawk
		check("the hawk's dive", dive.PhysicalCritChance(hunter.AttackTables[boss.UnitIndex][dive.CastType]),
			(hunter.GetStat(stats.MeleeCrit)+dive.BonusCritRating)/(100*core.CritRatingPerCritChance)-cut)
	}
}
