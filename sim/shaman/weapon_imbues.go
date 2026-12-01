package shaman

import (
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// imbueTargets are the weapons an imbue for the hands in procMask goes on: the ones we wear, and
// the swap set's weapons in those hands. Each weapon keeps its imbue through an item swap, so a
// weapon we swap to has its own, cast before the pull.
func (shaman *Shaman) imbueTargets(procMask core.ProcMask) []*core.Item {
	var items []*core.Item
	add := func(worn *core.Item, hasWorn bool, slot proto.ItemSlot) {
		if hasWorn {
			items = append(items, worn)
		}
		if !shaman.ItemSwap.IsEnabled() {
			return
		}
		if swap := shaman.ItemSwap.GetItem(slot); swap.ID != 0 && swap.ID != worn.ID && isMeleeWeapon(swap) {
			items = append(items, swap)
		}
	}
	if procMask.Matches(core.ProcMaskMeleeMH) {
		add(shaman.MainHand(), shaman.HasMHWeapon(), proto.ItemSlot_ItemSlotMainHand)
	}
	if procMask.Matches(core.ProcMaskMeleeOH) {
		add(shaman.OffHand(), shaman.HasOHWeapon(), proto.ItemSlot_ItemSlotOffHand)
	}
	return items
}

func isMeleeWeapon(item *core.Item) bool {
	return item.Type == proto.ItemType_ItemTypeWeapon && item.WeaponType != proto.WeaponType_WeaponTypeShield &&
		item.WeaponType != proto.WeaponType_WeaponTypeOffHand
}

func (shaman *Shaman) RegisterOnItemSwapWithImbue(effectID int32, procMask *core.ProcMask, aura *core.Aura) {
	shaman.RegisterOnItemSwap(func(sim *core.Simulation) {
		mask := core.ProcMaskUnknown
		if shaman.MainHand().TempEnchant == effectID {
			mask |= core.ProcMaskMeleeMH
		}
		if shaman.OffHand().TempEnchant == effectID {
			mask |= core.ProcMaskMeleeOH
		}
		*procMask = mask

		if mask == core.ProcMaskUnknown {
			aura.Deactivate(sim)
		} else {
			aura.Activate(sim)
		}
	})
}
