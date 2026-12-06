package enhancement

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// bloodmailSim wears all five Bloodmail Regalia pieces (client set 123), with the bonus at off
// pieces forced off (0 keeps every bonus).
func bloodmailSim(t *testing.T, off int32) *EnhancementShaman {
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range items {
		items[i] = &proto.ItemSpec{}
	}
	for slot, id := range map[proto.ItemSlot]int32{
		proto.ItemSlot_ItemSlotChest: 14611,
		proto.ItemSlot_ItemSlotLegs:  14612,
		proto.ItemSlot_ItemSlotWaist: 14614,
		proto.ItemSlot_ItemSlotHands: 14615,
		proto.ItemSlot_ItemSlotFeet:  14616,
	} {
		if _, ok := core.ItemsByID[id]; !ok {
			t.Fatalf("no item %d in the database", id)
		}
		items[slot] = &proto.ItemSpec{Id: id}
	}
	player := newOrcShaman(60, restoRiptidePurif, &proto.EnhancementShaman_Options{})
	player.Equipment = &proto.EquipmentSpec{Items: items}
	if off > 0 {
		player.SetBonusesOff = []*proto.SetBonusTier{{SetId: 123, Pieces: off}}
	}
	_, sh := newShamanSim(player, &proto.Debuffs{}, 30)
	return sh
}

// TestForeverBloodmailRegalia: Forever's rows for Bloodmail Regalia are +10 attack power at 2
// pieces, the bleed at 3, +5 all resistances at 4 and 1.5% crit at 5 (client 1.60.1.71309), not
// Classic's Defense, attack power, 15 resistances and parry.
func TestForeverBloodmailRegalia(t *testing.T) {
	all := bloodmailSim(t, 0)
	for _, c := range []struct {
		pieces int32
		stat   stats.Stat
		want   float64
	}{
		{2, stats.AttackPower, 10},
		{2, stats.Defense, 0},
		{4, stats.NatureResistance, 5},
		{5, stats.MeleeCrit, 1.5},
		{5, stats.SpellCrit, 1.5},
		{5, stats.Parry, 0},
	} {
		if got := all.GetStat(c.stat) - bloodmailSim(t, c.pieces).GetStat(c.stat); math.Abs(got-c.want) > 0.01 {
			t.Errorf("the %d piece gives %.2f of stat %d, want %v", c.pieces, got, c.stat, c.want)
		}
	}
	bleed := core.ActionID{SpellID: 1299739}
	if all.GetSpell(bleed) == nil {
		t.Errorf("5 pieces lack the Bloodmail bleed")
	}
	if bloodmailSim(t, 3).GetSpell(bleed) != nil {
		t.Errorf("the bleed is there with the 3 piece off")
	}
}
