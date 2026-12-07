package enhancement

import (
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// TestOrcShamanFlurryFromItemProcCrits checks that a crit by an item's chance on hit strike
// (Brain Hacker's hit, The Blackrock Slicer's Wound) gives no Flurry under Forever, while a
// melee special's crit does. The user's Brain Hacker logs (Nov 26 to 30): 0 of 65 clean Brain
// Hacker crits gave Flurry, against 1,429 of 1,431 white swing and Stormstrike crits.
func TestOrcShamanFlurryFromItemProcCrits(t *testing.T) {
	// Flurry 5/5.
	sim, enh := newShamanSim(newOrcShaman(60, "-00000000005", &proto.EnhancementShaman_Options{}), &proto.Debuffs{}, 5)
	flurry := enh.GetAuraByID(core.ActionID{SpellID: 16257})
	if flurry == nil {
		t.Fatalf("missing Flurry")
	}
	itemHit := &core.Spell{ActionID: core.ActionID{SpellID: 17148}, ProcMask: core.ProcMaskMeleeMHSpecial, Flags: core.SpellFlagSuppressEquipProcs, Unit: &enh.Unit}
	special := &core.Spell{ActionID: core.ActionID{SpellID: 17364}, ProcMask: core.ProcMaskMeleeMHSpecial, Unit: &enh.Unit}

	at(sim, 1, func(sim *core.Simulation) {
		enh.AutoAttacks.CancelAutoSwing(sim)
		flurry.Deactivate(sim)
		enh.OnSpellHitDealt(sim, itemHit, &core.SpellResult{Target: enh.CurrentTarget, Outcome: core.OutcomeCrit, Damage: 250})
		if flurry.IsActive() {
			t.Errorf("Brain Hacker's crit gave Flurry, want none")
		}
		enh.OnSpellHitDealt(sim, special, &core.SpellResult{Target: enh.CurrentTarget, Outcome: core.OutcomeCrit, Damage: 500})
		if !flurry.IsActive() || flurry.GetStacks() != 3 {
			t.Errorf("a melee special's crit left Flurry up %v at %d charges, want 3", flurry.IsActive(), flurry.GetStacks())
		}
	})
	runSim(sim)
}

// TestOrcShamanJudgementOfWisdomFromItemProcHits checks that an item's chance on hit strike
// returns no Judgement of Wisdom mana under Forever, while a melee special does at its 50%. The
// user's logs (Nov 26 to 30): with the debuff up, 185 Brain Hacker hits added about 0.07 mana
// returns each, against 0.5 for a roll.
func TestOrcShamanJudgementOfWisdomFromItemProcHits(t *testing.T) {
	sim, enh := newShamanSim(newOrcShaman(60, "", &proto.EnhancementShaman_Options{}), &proto.Debuffs{JudgementOfWisdom: true}, 5)
	itemHit := &core.Spell{ActionID: core.ActionID{SpellID: 17148}, ProcMask: core.ProcMaskMeleeMHSpecial, Flags: core.SpellFlagSuppressEquipProcs | core.SpellFlagItemProcHit, Unit: &enh.Unit}
	special := &core.Spell{ActionID: core.ActionID{SpellID: 17364}, ProcMask: core.ProcMaskMeleeMHSpecial, Unit: &enh.Unit}

	at(sim, 1, func(sim *core.Simulation) {
		enh.AutoAttacks.CancelAutoSwing(sim)
		enh.SpendMana(sim, enh.MaxMana(), enh.GetManaNotCastingMetrics())
		hits := func(spell *core.Spell) int32 {
			before := int32(0)
			if enh.JowManaMetrics != nil {
				before = enh.JowManaMetrics.Events
			}
			for i := 0; i < 400; i++ {
				enh.CurrentTarget.OnSpellHitTaken(sim, spell, &core.SpellResult{Target: enh.CurrentTarget, Outcome: core.OutcomeHit, Damage: 250})
			}
			if enh.JowManaMetrics == nil {
				return 0
			}
			return enh.JowManaMetrics.Events - before
		}
		if got := hits(itemHit); got != 0 {
			t.Errorf("400 Brain Hacker hits returned Judgement of Wisdom mana %d times, want none", got)
		}
		if got := hits(special); got < 160 || got > 240 {
			t.Errorf("400 melee special hits returned Judgement of Wisdom mana %d times, want about 200", got)
		}
	})
	runSim(sim)
}
