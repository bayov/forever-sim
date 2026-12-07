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
