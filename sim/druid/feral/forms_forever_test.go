package feral

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
	"github.com/wowsims/classic/sim/druid"
)

// Forever's druid form rules, from Blizzard's World of Warcraft: Forever class deep dive (Druid,
// "Shapeshift"), checked here against the 1.12 behaviour the Classic ruleset keeps.

const earthshaker = 17073 // two-hand mace, 175-263 damage, 3.5 speed

func newFormSim(t *testing.T, ruleset proto.Ruleset, consumes *proto.Consumes) (*core.Simulation, *FeralDruid) {
	return newFormSimBuffs(t, ruleset, consumes, &proto.RaidBuffs{})
}

func newFormSimBuffs(t *testing.T, ruleset proto.Ruleset, consumes *proto.Consumes, raidBuffs *proto.RaidBuffs) (*core.Simulation, *FeralDruid) {
	t.Helper()
	player := &proto.Player{
		Race:      proto.Race_RaceTauren,
		Class:     proto.Class_ClassDruid,
		Level:     60,
		Equipment: &proto.EquipmentSpec{Items: []*proto.ItemSpec{{}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {Id: earthshaker}, {}, {}}},
		Consumes:  consumes,
		Rotation:  &proto.APLRotation{},
		Spec: &proto.Player_FeralDruid{FeralDruid: &proto.FeralDruid{Options: &proto.FeralDruid_Options{
			InnervateTarget: &proto.UnitReference{},
		}}},
		Profession1: proto.Profession_Alchemy,
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, raidBuffs, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{core.NewDefaultTarget()}},
		SimOptions: &proto.SimOptions{Ruleset: ruleset, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	return sim, sim.Raid.Parties[0].Players[0].(*FeralDruid)
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

// "The Druid's melee auto attack DPS ... in Bear Form, Cat Form, or Dire Bear Form is now the
// same as the DPS of the Druid's equipped weapon. But the speed of attack is changed to 1.0 or
// 2.5 seconds ... Abilities that deal weapon damage likewise use these damage values." Cat
// Form swings Earthshaker's 62.57 DPS at 1.0 sec, 20% either side (50.06-75.09 a hit); Classic
// keeps the paw.
func TestForeverCatSwingsItsWeapon(t *testing.T) {
	_, cat := newFormSim(t, proto.Ruleset_RulesetForever, &proto.Consumes{})
	if !cat.InForm(druid.Cat) {
		t.Fatal("not in Cat Form")
	}
	mh := cat.AutoAttacks.MH()
	dps := (175 + 263) / 2 / 3.5
	if !near(mh.SwingSpeed, 1) || !near(mh.BaseDamageMin, dps*0.8) || !near(mh.BaseDamageMax, dps*1.2) {
		t.Errorf("Forever cat weapon %.2f-%.2f at %.1f, want %.2f-%.2f at 1.0", mh.BaseDamageMin, mh.BaseDamageMax, mh.SwingSpeed, dps*0.8, dps*1.2)
	}

	_, era := newFormSim(t, proto.Ruleset_RulesetClassic, &proto.Consumes{})
	if mh := era.AutoAttacks.MH(); !near(mh.BaseDamageMin, 43.84) || !near(mh.BaseDamageMax, 65.76) {
		t.Errorf("Classic cat weapon %.2f-%.2f, want the 43.84-65.76 paw", mh.BaseDamageMin, mh.BaseDamageMax)
	}
}

// "All potions and almost all similar consumables are now useable while shapeshifted and do not
// cancel the Druid's shapeshift." "Rage potions and Thistletea are also now usable by Druids."
// The Mighty Rage Potion's 60 Strength goes up without leaving Cat Form; Classic won't drink it.
func TestForeverCatDrinksInForm(t *testing.T) {
	consumes := &proto.Consumes{DefaultPotion: proto.Potions_MightyRagePotion}
	sim, cat := newFormSim(t, proto.Ruleset_RulesetForever, consumes)
	mcd := cat.GetMajorCooldown(core.ActionID{ItemID: 13442})
	if mcd == nil || !mcd.ShouldActivate(sim, cat.GetCharacter()) {
		t.Fatal("Mighty Rage Potion isn't usable in Cat Form")
	}
	strength := cat.GetStat(stats.Strength)
	if !mcd.Spell.Cast(sim, cat.CurrentTarget) {
		t.Fatal("Mighty Rage Potion didn't cast")
	}
	if !cat.InForm(druid.Cat) {
		t.Error("drinking left Cat Form")
	}
	// 60 Strength, times Heart of the Wild's 0 points here and no Kings: 60.
	if got := cat.GetStat(stats.Strength) - strength; !near(got, 60) {
		t.Errorf("Mighty Rage Potion gave %.1f Strength, want 60", got)
	}

	sim, era := newFormSim(t, proto.Ruleset_RulesetClassic, consumes)
	if mcd := era.GetMajorCooldown(core.ActionID{ItemID: 13442}); mcd != nil && mcd.ShouldActivate(sim, era.GetCharacter()) {
		t.Error("Classic drinks a potion in Cat Form")
	}
}

// Thistle Tea: 100 Energy for the cat under Forever, nothing under Classic.
func TestForeverCatThistleTea(t *testing.T) {
	consumes := &proto.Consumes{DefaultConjured: proto.Conjured_ConjuredRogueThistleTea}
	sim, cat := newFormSim(t, proto.Ruleset_RulesetForever, consumes)
	mcd := cat.GetMajorCooldown(core.ActionID{ItemID: 7676})
	if mcd == nil {
		t.Fatal("no Thistle Tea for the cat")
	}
	cat.SpendEnergy(sim, cat.CurrentEnergy(), cat.Shred.EnergyMetrics())
	if !mcd.Spell.Cast(sim, cat.CurrentTarget) {
		t.Fatal("Thistle Tea didn't cast")
	}
	if got := cat.CurrentEnergy(); !near(got, 100) {
		t.Errorf("Thistle Tea gave %.0f Energy, want 100", got)
	}
	if _, era := newFormSim(t, proto.Ruleset_RulesetClassic, consumes); era.GetMajorCooldown(core.ActionID{ItemID: 7676}) != nil {
		t.Error("Classic gives the cat Thistle Tea")
	}
}

// "Weapon enchantments and procs now all work while shapeshifted, including effects like
// weightstones, Crusader enchant, and Windfury Totem." An Elemental Sharpening Stone's 2% crit
// counts for the cat (the weightstone's damage is in TestForeverCatFlatWeaponDamage).
func TestForeverCatWeaponImbues(t *testing.T) {
	_, plain := newFormSim(t, proto.Ruleset_RulesetForever, &proto.Consumes{})
	_, stone := newFormSim(t, proto.Ruleset_RulesetForever, &proto.Consumes{MainHandImbue: proto.WeaponImbue_ElementalSharpeningStone})
	if got := stone.GetStat(stats.MeleeCrit) - plain.GetStat(stats.MeleeCrit); !near(got, 2*core.CritRatingPerCritChance) {
		t.Errorf("Elemental Sharpening Stone gave the cat %.2f crit, want 2", got)
	}
	_, era := newFormSim(t, proto.Ruleset_RulesetClassic, &proto.Consumes{MainHandImbue: proto.WeaponImbue_ElementalSharpeningStone})
	_, eraPlain := newFormSim(t, proto.Ruleset_RulesetClassic, &proto.Consumes{})
	if got := era.GetStat(stats.MeleeCrit) - eraPlain.GetStat(stats.MeleeCrit); got != 0 {
		t.Errorf("Classic Elemental Sharpening Stone gave the cat %.2f crit, want 0", got)
	}
}

// Windfury Totem from the raid now works on a cat too (same quote as above).
func TestForeverCatWindfuryTotem(t *testing.T) {
	buffs := &proto.RaidBuffs{TotemWeaponBuff: proto.TotemWeaponBuff_TotemWeaponBuffWindfury}
	if _, cat := newFormSimBuffs(t, proto.Ruleset_RulesetForever, &proto.Consumes{}, buffs); cat.RaidTotemWeaponBuff == nil {
		t.Error("no Windfury Totem on the Forever cat")
	}
	if _, era := newFormSimBuffs(t, proto.Ruleset_RulesetClassic, &proto.Consumes{}, buffs); era.RaidTotemWeaponBuff != nil {
		t.Error("Windfury Totem on the Classic cat")
	}
}

// "Tiger's Fury: (Removed.)" under Forever (sim/druid/tigers_fury.go); Classic keeps the beta's
// one rank, 15% more Physical damage.
func TestForeverTigersFuryRemoved(t *testing.T) {
	if _, cat := newFormSim(t, proto.Ruleset_RulesetForever, &proto.Consumes{}); cat.TigersFury != nil {
		t.Error("the Forever cat has Tiger's Fury")
	}
	sim, era := newFormSim(t, proto.Ruleset_RulesetClassic, &proto.Consumes{})
	if era.TigersFury == nil {
		t.Fatal("the Classic cat has no Tiger's Fury")
	}
	physical := era.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical]
	era.TigersFuryAura.Activate(sim)
	if got := era.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical]; !near(got, physical*1.15) {
		t.Errorf("Physical damage with Tiger's Fury %.4f, want %.4f", got, physical*1.15)
	}
}

// Faerie Fire (Feral) is gone from Forever (16857, 17390 to 17392 have no client rows): the cat casts
// the caster Faerie Fire (9907). Cat Form's passive (3025) makes it free, gives it a 6 sec cooldown and
// a 1 sec global cooldown. It takes 505 armor for 40 sec and is the same debuff as the settings' and
// any other druid's. In caster form it costs its 115 mana, on a 1.5 sec global cooldown and no cooldown.
func TestForeverCatFaerieFire(t *testing.T) {
	sim, cat := newFormSim(t, proto.Ruleset_RulesetForever, &proto.Consumes{})
	if cat.FaerieFire == nil || cat.FaerieFire.SpellID != 9907 {
		t.Fatal("the Forever cat has no caster Faerie Fire")
	}
	if cat.GetSpell(core.ActionID{SpellID: 17392}) != nil {
		t.Error("the Forever cat still has Faerie Fire (Feral)")
	}
	target := cat.CurrentTarget
	target.AddStatDynamic(sim, stats.Armor, -target.GetStat(stats.Armor))
	target.AddStatDynamic(sim, stats.Armor, 3731)
	aura := cat.FaerieFireAuras.Get(target)
	if aura != core.FaerieFireAura(target) {
		t.Error("the cat's Faerie Fire isn't the shared Faerie Fire debuff")
	}

	mana := cat.CurrentMana()
	casts := 0
	for i := 0; i < 20 && !aura.IsActive(); i++ {
		if !cat.FaerieFire.CanCast(sim, target) {
			t.Fatalf("Faerie Fire can't be cast in Cat Form (try %d)", i)
		}
		cat.FaerieFire.Cast(sim, target)
		casts++
		if got := cat.GCD.ReadyAt() - sim.CurrentTime; got != time.Second {
			t.Errorf("Faerie Fire's global cooldown in Cat Form %s, want 1s", got)
		}
		if got := cat.FaerieFire.CD.ReadyAt() - sim.CurrentTime; got != 6*time.Second {
			t.Errorf("Faerie Fire's cooldown in Cat Form %s, want 6s", got)
		}
		cat.SetGCDTimer(sim, sim.CurrentTime)
		if cat.FaerieFire.CanCast(sim, target) {
			t.Error("Faerie Fire can be cast again inside its 6 sec cooldown in Cat Form")
		}
		cat.FaerieFire.CD.Reset()
	}
	if !aura.IsActive() {
		t.Fatal("Faerie Fire never landed")
	}
	if !cat.InForm(druid.Cat) {
		t.Error("Faerie Fire took the druid out of Cat Form")
	}
	if got := target.GetStat(stats.Armor); !near(got, 3731-505) {
		t.Errorf("armor with Faerie Fire %.0f, want %d", got, 3731-505)
	}
	if aura.Duration.Seconds() != 40 {
		t.Errorf("Faerie Fire lasts %s, want 40s", aura.Duration)
	}
	if got := cat.CurrentMana(); !near(got, mana) {
		t.Errorf("%d Faerie Fires in Cat Form cost %.0f mana, want 0", casts, mana-got)
	}
	if !cat.FaerieFire.CanCast(sim, target) {
		t.Error("Faerie Fire can't be cast again once its cooldowns are up")
	}

	// Out of Cat Form it costs its mana again.
	cat.CancelShapeshift(sim)
	if cat.InForm(druid.Cat) {
		t.Fatal("still in Cat Form")
	}
	cat.SetGCDTimer(sim, sim.CurrentTime)
	mana = cat.CurrentMana()
	cat.FaerieFire.Cast(sim, target)
	if got := mana - cat.CurrentMana(); !near(got, 115) {
		t.Errorf("Faerie Fire in caster form cost %.1f mana, want 115", got)
	}
	if got := cat.GCD.ReadyAt() - sim.CurrentTime; got != 1500*time.Millisecond {
		t.Errorf("Faerie Fire's global cooldown in caster form %s, want 1.5s", got)
	}
	if got := cat.FaerieFire.CD.ReadyAt(); got > sim.CurrentTime {
		t.Errorf("Faerie Fire has a cooldown in caster form, ready in %s", got-sim.CurrentTime)
	}
}

// Forever: Moonkin Aura and Leader of the Pack are each 3% crit with spells and attacks (the launch
// realms' hotfix push 113283 on 1.60.1.70707), and the two don't stack (user ruling 2026-11-01).
func TestForeverCritAuras(t *testing.T) {
	_, none := newFormSimBuffs(t, proto.Ruleset_RulesetForever, &proto.Consumes{}, &proto.RaidBuffs{})
	_, moonkin := newFormSimBuffs(t, proto.Ruleset_RulesetForever, &proto.Consumes{}, &proto.RaidBuffs{MoonkinAura: true})
	_, lotp := newFormSimBuffs(t, proto.Ruleset_RulesetForever, &proto.Consumes{}, &proto.RaidBuffs{LeaderOfThePack: true})
	_, both := newFormSimBuffs(t, proto.Ruleset_RulesetForever, &proto.Consumes{}, &proto.RaidBuffs{MoonkinAura: true, LeaderOfThePack: true})
	melee := func(c *FeralDruid) float64 { return c.GetStat(stats.MeleeCrit) - none.GetStat(stats.MeleeCrit) }
	spell := func(c *FeralDruid) float64 { return c.GetStat(stats.SpellCrit) - none.GetStat(stats.SpellCrit) }
	for _, c := range []struct {
		name string
		cat  *FeralDruid
	}{{"Moonkin Aura", moonkin}, {"Leader of the Pack", lotp}, {"both auras", both}} {
		if !near(melee(c.cat), 3*core.CritRatingPerCritChance) || !near(spell(c.cat), 3*core.SpellCritRatingPerCritChance) {
			t.Errorf("%s gave %.2f melee and %.2f spell crit rating, want 3%% each", c.name, melee(c.cat), spell(c.cat))
		}
	}
}

// A permanent "+N weapon damage" enchant goes on the cat's swing whole, as does a stone's flat
// damage (wowsims/forever b5d2e0b992, a560405a65): 2H Impact's +6 and a Dense Weightstone's +8
// raise the 1.0 sec swing by 6 and 8. Out of Cat Form the weapon's own swing keeps them.
func TestForeverCatFlatWeaponDamage(t *testing.T) {
	newSim := func(enchant int32, consumes *proto.Consumes) (*core.Simulation, *FeralDruid) {
		t.Helper()
		player := &proto.Player{
			Race:      proto.Race_RaceTauren,
			Class:     proto.Class_ClassDruid,
			Level:     60,
			Equipment: &proto.EquipmentSpec{Items: []*proto.ItemSpec{{}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {Id: earthshaker, Enchant: enchant}, {}, {}}},
			Consumes:  consumes,
			Rotation:  &proto.APLRotation{},
			Spec: &proto.Player_FeralDruid{FeralDruid: &proto.FeralDruid{Options: &proto.FeralDruid_Options{
				InnervateTarget: &proto.UnitReference{},
			}}},
		}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{core.NewDefaultTarget()}},
			SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()
		sim.PrePull()
		cat := sim.Raid.Parties[0].Players[0].(*FeralDruid)
		if !cat.InForm(druid.Cat) {
			t.Fatal("not in Cat Form")
		}
		return sim, cat
	}
	humanoid := func(sim *core.Simulation, cat *FeralDruid) core.Weapon {
		cat.CancelShapeshift(sim)
		if cat.InForm(druid.Cat) {
			t.Fatal("still in Cat Form")
		}
		return *cat.AutoAttacks.MH()
	}
	plainSim, plainCat := newSim(0, &proto.Consumes{})
	plain := *plainCat.AutoAttacks.MH()
	plainHumanoid := humanoid(plainSim, plainCat)
	for _, c := range []struct {
		name     string
		enchant  int32
		consumes *proto.Consumes
		want     float64
	}{
		{"Impact", 13695, &proto.Consumes{}, 6},
		{"Dense Weightstone", 0, &proto.Consumes{MainHandImbue: proto.WeaponImbue_DenseWeightstone}, 8},
		{"both", 13695, &proto.Consumes{MainHandImbue: proto.WeaponImbue_DenseWeightstone}, 14},
	} {
		sim, cat := newSim(c.enchant, c.consumes)
		mh := cat.AutoAttacks.MH()
		if !near(mh.BaseDamageMin-plain.BaseDamageMin, c.want) || !near(mh.BaseDamageMax-plain.BaseDamageMax, c.want) {
			t.Errorf("%s added %.2f-%.2f to the cat's swing, want %.0f", c.name, mh.BaseDamageMin-plain.BaseDamageMin, mh.BaseDamageMax-plain.BaseDamageMax, c.want)
		}
		weapon := humanoid(sim, cat)
		if !near(weapon.BaseDamageMin-plainHumanoid.BaseDamageMin, c.want) || !near(weapon.BaseDamageMax-plainHumanoid.BaseDamageMax, c.want) {
			t.Errorf("%s added %.2f-%.2f to the swing out of Cat Form, want %.0f", c.name, weapon.BaseDamageMin-plainHumanoid.BaseDamageMin, weapon.BaseDamageMax-plainHumanoid.BaseDamageMax, c.want)
		}
	}
}

// Omen of Clarity rolls 2 procs a minute on a cat's special at the 1.0 sec swing speed under
// Forever, 3.3% a Shred (wowsims/forever ca7b3ab462: the equipped weapon's speed "is a game bug
// fixed in the next beta build"), and at Earthshaker's 3.5 sec, 11.7%, under Classic.
func TestForeverOmenOfClaritySwingSpeed(t *testing.T) {
	for _, c := range []struct {
		ruleset proto.Ruleset
		want    float64
	}{
		{proto.Ruleset_RulesetForever, 2 * 1.0 / 60},
		{proto.Ruleset_RulesetClassic, 2 * 3.5 / 60},
	} {
		sim, cat := newFormSim(t, c.ruleset, &proto.Consumes{})
		omen := cat.GetAura("Omen of Clarity")
		const trials = 6000
		procs := 0
		for range trials {
			// Past the 10 sec cooldown each time.
			sim.CurrentTime += 11 * time.Second
			cat.ClearcastingAura.Deactivate(sim)
			result := cat.Shred.NewResult(cat.CurrentTarget)
			result.Outcome = core.OutcomeHit
			omen.OnSpellHitDealt(omen, sim, cat.Shred.Spell, result)
			if cat.ClearcastingAura.IsActive() {
				procs++
			}
		}
		if got := float64(procs) / trials; math.Abs(got-c.want) > 0.01 {
			t.Errorf("%s: Omen of Clarity on %.1f%% of Shreds, want %.1f%%", c.ruleset, 100*got, 100*c.want)
		}
	}
}

// In Cat Form only the paw's white swings roll weapon procs and combat enchants: Crusader procs
// off them and never off Shred or Claw, and a Windfury Totem hit rolls none either. A game bug
// (forever-bugs #562) the sim models (user ruling 2026-12-27; wowsims/forever EV-0311: Crusader
// on 0 of 18,132 lone form specials where 392 were due). Holy Strength comes a batch window
// after the hit that procs it, so each gain is credited to that hit.
func TestForeverCatWeaponProcsOnWhiteSwingsOnly(t *testing.T) {
	items := make([]*proto.ItemSpec, 17)
	for i := range items {
		items[i] = &proto.ItemSpec{}
	}
	items[proto.ItemSlot_ItemSlotMainHand] = &proto.ItemSpec{Id: earthshaker, Enchant: 1900}
	player := &proto.Player{
		Race:      proto.Race_RaceTauren,
		Class:     proto.Class_ClassDruid,
		Level:     60,
		Equipment: &proto.EquipmentSpec{Items: items},
		Rotation:  &proto.APLRotation{},
		Spec: &proto.Player_FeralDruid{FeralDruid: &proto.FeralDruid{Options: &proto.FeralDruid_Options{
			InnervateTarget: &proto.UnitReference{},
		}}},
	}
	buffs := &proto.RaidBuffs{TotemWeaponBuff: proto.TotemWeaponBuff_TotemWeaponBuffWindfury}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, buffs, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: 3600, Targets: []*proto.Target{core.NewDefaultTarget()}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	cat := sim.Raid.Parties[0].Players[0].(*FeralDruid)
	for _, spell := range []*druid.DruidSpell{cat.Shred, cat.Claw, cat.Rake, cat.Rip, cat.FerociousBite} {
		if !spell.Flags.Matches(core.SpellFlagSuppressWeaponProcs) {
			t.Errorf("%v rolls weapon procs in Cat Form", spell.ActionID)
		}
	}

	trigger := cat.GetAura("Crusader Enchant")
	holy := cat.GetAura("Crusader Enchant MH")
	const (
		white = iota
		totem
		special
	)
	hits, procs := [3]int{}, [3]int{}
	hitAt := map[time.Duration][]int{}
	onHit := trigger.OnSpellHitDealt
	trigger.OnSpellHitDealt = func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
		if result.Landed() && spell.ProcMask.Matches(core.ProcMaskMelee) {
			kind := special
			if spell.ProcMask.Matches(core.ProcMaskMeleeMHAuto) {
				kind = core.Ternary(cat.AutoAttacks.IsWindfuryTotemAttack(), totem, white)
				if got := spell.Flags.Matches(core.SpellFlagSuppressWeaponProcs); got != (kind == totem) {
					t.Errorf("white swing (Windfury Totem %v) suppresses weapon procs %v", kind == totem, got)
				}
			}
			hits[kind]++
			hitAt[sim.CurrentTime] = append(hitAt[sim.CurrentTime], kind)
		}
		onHit(aura, sim, spell, result)
	}
	holy.ApplyOnGain(func(aura *core.Aura, sim *core.Simulation) {
		if kinds := hitAt[sim.CurrentTime-core.SpellBatchWindow]; len(kinds) == 1 {
			procs[kinds[0]]++
		}
	})

	// A special each second, apart from the swings: the cat swings every 1.0 sec, so a cast
	// 0.5 sec past the last swing lands alone.
	target := cat.CurrentTarget
	var next time.Duration
	for sim.CurrentTime < 3500*time.Second && !sim.Step() {
		if sim.CurrentTime < next || sim.CurrentTime-cat.AutoAttacks.MainhandSwingAt()+time.Second < 400*time.Millisecond {
			continue
		}
		next = sim.CurrentTime + time.Second
		holy.Deactivate(sim)
		cat.AddEnergy(sim, cat.MaxEnergy(), cat.Claw.EnergyMetrics())
		cat.SetGCDTimer(sim, sim.CurrentTime)
		spell := core.Ternary(cat.Shred.CanCast(sim, target), cat.Shred, cat.Claw)
		if !spell.Cast(sim, target) {
			t.Fatalf("%v didn't cast at %v", spell.ActionID, sim.CurrentTime)
		}
	}

	if hits[special] < 2000 || hits[white] < 2000 || hits[totem] < 100 {
		t.Fatalf("too few hits: %d white, %d Windfury Totem, %d specials", hits[white], hits[totem], hits[special])
	}
	if procs[white] < 10 {
		t.Errorf("Crusader procced %d times off %d white swings, want about 1 in 60", procs[white], hits[white])
	}
	if procs[special] != 0 || procs[totem] != 0 {
		t.Errorf("Crusader procced %d times off %d Shreds and Claws and %d off %d Windfury Totem hits, want none",
			procs[special], hits[special], procs[totem], hits[totem])
	}
}

// Under Forever an equip proc's PPM on a form special goes by the paw's 1.0 sec, as on the white
// swing, and follows a form swap: out of form both go by the weapon's 3.5 sec (Heart of
// Wyrmthalak 2.11 PPM on lone specials priced on the paw, Forever's Warcraft Logs; user ruling
// 2026-12-27). Classic keeps the weapon's speed on specials.
func TestForeverCatSpecialPPMOnPawSpeed(t *testing.T) {
	const ppm = 6.0
	check := func(sim *core.Simulation, cat *FeralDruid, ppmm *core.PPMManager, special, white float64, where string) {
		t.Helper()
		if got := ppmm.ChanceWithWeaponSpecials(sim, core.ProcMaskMeleeMHSpecial); !near(got, special*ppm/60) {
			t.Errorf("%s: a special's chance %.4f, want %.4f (%.1f sec)", where, got, special*ppm/60, special)
		}
		if got := ppmm.ChanceWithWeaponSpecials(sim, core.ProcMaskMeleeMHAuto); !near(got, white*ppm/60) {
			t.Errorf("%s: a white swing's chance %.4f, want %.4f (%.1f sec)", where, got, white*ppm/60, white)
		}
	}

	sim, cat := newFormSim(t, proto.Ruleset_RulesetForever, &proto.Consumes{})
	ppmm := cat.AutoAttacks.NewPPMManager(ppm, core.ProcMaskMelee)
	check(sim, cat, &ppmm, 1, 1, "Forever Cat Form")
	cat.CancelShapeshift(sim)
	if cat.InForm(druid.Cat) {
		t.Fatal("CancelShapeshift left the cat in its form")
	}
	check(sim, cat, &ppmm, 3.5, 3.5, "Forever out of form")
	cat.CatFormAura.Activate(sim)
	check(sim, cat, &ppmm, 1, 1, "Forever Cat Form again")

	sim, era := newFormSim(t, proto.Ruleset_RulesetClassic, &proto.Consumes{})
	ppmm = era.AutoAttacks.NewPPMManager(ppm, core.ProcMaskMelee)
	check(sim, era, &ppmm, 3.5, 1, "Classic Cat Form")
}
