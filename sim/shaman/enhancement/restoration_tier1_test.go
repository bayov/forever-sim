package enhancement

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
	"github.com/wowsims/classic/sim/shaman"
)

// TestSpiritcallerRestorationSet: the Restoration Tier 1 pieces (item set 2109) count toward their set,
// and two of them give the 2 piece's +10 Spirit (1300960).
func TestSpiritcallerRestorationSet(t *testing.T) {
	const helmet, breastplate = 280951, 280950
	for _, id := range []int32{280944, 280945, 280947, 280949, breastplate, helmet} {
		item, ok := core.ItemsByID[id]
		if !ok {
			t.Fatalf("no item %d in the database", id)
		}
		if item.SetID != shaman.ItemSetSpiritcallerRestoration.ID {
			t.Errorf("item %d is in set %d, want %d", id, item.SetID, shaman.ItemSetSpiritcallerRestoration.ID)
		}
	}
	spirit := func(ids ...int32) float64 {
		items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotLegs+1)
		for i := range items {
			items[i] = &proto.ItemSpec{}
		}
		slots := map[int32]proto.ItemSlot{helmet: proto.ItemSlot_ItemSlotHead, breastplate: proto.ItemSlot_ItemSlotChest}
		for _, id := range ids {
			items[slots[id]] = &proto.ItemSpec{Id: id}
		}
		player := newOrcShaman(60, restoRiptidePurif, &proto.EnhancementShaman_Options{})
		player.Equipment = &proto.EquipmentSpec{Items: items}
		_, sham := newShamanSim(player, &proto.Debuffs{}, 30)
		return sham.GetStat(stats.Spirit) - sham.EquipStats()[stats.Spirit]
	}
	if got := spirit(helmet, breastplate) - spirit(helmet); math.Abs(got-10) > 0.6 {
		t.Errorf("the 2 piece gives %.1f Spirit, want 10", got)
	}
}
