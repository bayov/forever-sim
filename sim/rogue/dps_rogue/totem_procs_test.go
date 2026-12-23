package dpsrogue

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
)

// newTotemRogueSim starts a Forever sim of a naked Orc rogue with Brutality Blade (2.5 speed)
// in the main hand and Perdition's Blade (1.8 speed) in the off hand, under another shaman's
// totem. The rotation is empty, so the rogue only swings.
func newTotemRogueSim(level int32, totem proto.TotemWeaponBuff, seconds float64) (*core.Simulation, *DpsRogue) {
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotOffHand+1)
	for i := range items {
		items[i] = &proto.ItemSpec{}
	}
	items[proto.ItemSlot_ItemSlotMainHand] = &proto.ItemSpec{Id: 18832} // Brutality Blade
	items[proto.ItemSlot_ItemSlotOffHand] = &proto.ItemSpec{Id: 18816}  // Perdition's Blade

	player := &proto.Player{
		Race:      proto.Race_RaceOrc,
		Class:     proto.Class_ClassRogue,
		Level:     level,
		Equipment: &proto.EquipmentSpec{Items: items},
		Rotation:  &proto.APLRotation{},
		Spec:      DefaultRogue,
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{TotemWeaponBuff: totem}, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: seconds, Targets: []*proto.Target{{Level: level, MobType: proto.MobType_MobTypeBeast}}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1, ExactDamage: true},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	return sim, sim.Raid.Parties[0].Players[0].(*DpsRogue)
}

// TestOrcRogueFlametongueTotemOffHand checks that under Forever only our main-hand white swings
// proc Flametongue Totem, by the main hand's speed, and off-hand swings never do (user ruling
// 2026-12-23, Forever's Warcraft Logs: main hand 34 of 37 white swings, off hand 7 of 138).
//
// Rank 1 adds 548 / 100 per second of weapon speed, so 13.70 for the 2.5 speed main hand. The
// target is level 30, so a normal hit isn't partly resisted.
func TestOrcRogueFlametongueTotemOffHand(t *testing.T) {
	sim, rogue := newTotemRogueSim(30, proto.TotemWeaponBuff_TotemWeaponBuffFlametongue, 120)

	buff := rogue.GetAura("Flametongue Totem Raid (Rank 1)")
	if buff == nil {
		t.Fatalf("no Flametongue Totem rank 1")
	}
	hits := map[core.ProcMask]int{}
	var hand core.ProcMask
	onHit := buff.OnSpellHitDealt
	buff.OnSpellHitDealt = func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
		if spell.ActionID.SpellID != core.FlametongueTotemProcSpellId[1] {
			hand = spell.ProcMask
			onHit(aura, sim, spell, result)
			return
		}
		if result.Outcome != core.OutcomeHit {
			return
		}
		if want := 548.0 / 100 * 2.5; math.Abs(result.Damage-want) > 1e-9 {
			t.Errorf("at %s: Flametongue Totem from %v hit for %.2f, want %.2f", sim.CurrentTime, hand, result.Damage, want)
		}
		hits[hand]++
	}
	for !sim.Step() {
	}

	if n := hits[core.ProcMaskMeleeMHAuto]; n < 20 {
		t.Errorf("only %d normal Flametongue Totem hits from the main hand", n)
	}
	if n := hits[core.ProcMaskMeleeOHAuto]; n != 0 {
		t.Errorf("%d Flametongue Totem hits from the off hand, want none", n)
	}
}

// TestOrcRogueWindfuryTotemOffHand checks that only our main-hand hits proc Windfury Totem under
// Forever: client 70425's description reads "Each main hand hit", and the user ruled for main hand
// only (2026-10-16).
//
// We see a proc when the totem's cooldown starts during a hit. The main hand swings about 160
// times in 5 minutes, so we expect around 20 procs from it and none from the off hand.
func TestOrcRogueWindfuryTotemOffHand(t *testing.T) {
	sim, rogue := newTotemRogueSim(60, proto.TotemWeaponBuff_TotemWeaponBuffWindfury, 300)

	totem := rogue.GetAura("Windfury Totem Raid")
	buff := rogue.GetAura("Windfury Attack")
	if totem == nil || buff == nil || buff.Icd == nil {
		t.Fatalf("no Windfury Totem")
	}
	procs := map[core.ProcMask]int{}
	onHit := totem.OnSpellHitDealt
	totem.OnSpellHitDealt = func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
		ready := buff.Icd.IsReady(sim)
		onHit(aura, sim, spell, result)
		if ready && !buff.Icd.IsReady(sim) {
			procs[spell.ProcMask]++
		}
	}
	for !sim.Step() {
	}

	if procs[core.ProcMaskMeleeMHAuto] < 8 {
		t.Errorf("only %d Windfury Totem procs from the main hand", procs[core.ProcMaskMeleeMHAuto])
	}
	if procs[core.ProcMaskMeleeOHAuto] != 0 {
		t.Errorf("%d Windfury Totem procs from the off hand, want none", procs[core.ProcMaskMeleeOHAuto])
	}
}

// TestRogueShankRollsWindfuryTotem checks that a Forever Shank rolls Windfury Totem once, though it
// strikes with the off hand (wowsims/forever's EV-0155: 5,486 totem hits after 53,871 lone Shanks,
// 10.18%), where the off hand's white swings never do.
func TestRogueShankRollsWindfuryTotem(t *testing.T) {
	sim, rogue := newTotemRogueSim(60, proto.TotemWeaponBuff_TotemWeaponBuffWindfury, 300)
	totem := rogue.GetAura("Windfury Totem Raid")
	buff := rogue.GetAura("Windfury Attack")
	if totem == nil || buff == nil || buff.Icd == nil || rogue.Shank == nil {
		t.Fatalf("no Windfury Totem or no Shank")
	}
	procs := 0
	onHit := totem.OnSpellHitDealt
	totem.OnSpellHitDealt = func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
		ready := buff.Icd.IsReady(sim)
		onHit(aura, sim, spell, result)
		if spell == rogue.Shank && ready && !buff.Icd.IsReady(sim) {
			procs++
		}
	}
	const casts = 1000
	for i := 0; i < casts; i++ {
		buff.Icd.Reset()
		rogue.Shank.CD.Reset()
		rogue.SetGCDTimer(sim, sim.CurrentTime)
		rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
		rogue.Shank.Cast(sim, rogue.CurrentTarget)
	}
	// One roll at the totem's 20% gives 200; 3 standard deviations is about 38.
	if procs < 150 || procs > 250 {
		t.Errorf("%d of %d Shanks proced Windfury Totem, want about 200", procs, casts)
	}
}
