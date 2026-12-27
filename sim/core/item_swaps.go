package core

import (
	"time"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

type OnSwapItem func(*Simulation)

const offset = proto.ItemSlot_ItemSlotMainHand

type ItemSwap struct {
	character       *Character
	onSwapCallbacks []OnSwapItem

	// Which slots to actually swap.
	slots []proto.ItemSlot

	// Holds items that are currently not equipped
	unEquippedItems [3]Item
	swapped         bool

	// How long the use of a weapon swapped in before the pull still has to wait at the pull
	// (ItemSwap.use_cooldown_at_pull_ms).
	useCooldownAtPull time.Duration
}

// TODO All the extra parameters here and the code in multiple places for handling the Weapon struct is really messy,
//  we'll need to figure out something cleaner as this will be quite error-prone

func (character *Character) enableItemSwap(itemSwap *proto.ItemSwap) {
	var slots []proto.ItemSlot
	hasMhSwap := itemSwap.MhItem != nil && itemSwap.MhItem.Id != 0
	hasOhSwap := itemSwap.OhItem != nil && itemSwap.OhItem.Id != 0
	hasRangedSwap := itemSwap.RangedItem != nil && itemSwap.RangedItem.Id != 0

	mainItems := [3]Item{
		character.Equipment[proto.ItemSlot_ItemSlotMainHand],
		character.Equipment[proto.ItemSlot_ItemSlotOffHand],
		character.Equipment[proto.ItemSlot_ItemSlotRanged],
	}
	swapItems := [3]Item{
		toItem(itemSwap.MhItem),
		toItem(itemSwap.OhItem),
		toItem(itemSwap.RangedItem),
	}

	// Handle MH and OH together, because present MH + empty OH --> swap MH and unequip OH
	if hasMhSwap || hasOhSwap {
		if swapItems[0].ID != mainItems[0].ID {
			slots = append(slots, proto.ItemSlot_ItemSlotMainHand)
		}
		if swapItems[1].ID != mainItems[1].ID {
			slots = append(slots, proto.ItemSlot_ItemSlotOffHand)
		}
	}
	if hasRangedSwap {
		if swapItems[2].ID != mainItems[2].ID {
			slots = append(slots, proto.ItemSlot_ItemSlotRanged)
		}
	}

	if len(slots) == 0 {
		return
	}

	character.ItemSwap = ItemSwap{
		character:         character,
		slots:             slots,
		unEquippedItems:   swapItems,
		swapped:           false,
		useCooldownAtPull: time.Duration(itemSwap.UseCooldownAtPullMs) * time.Millisecond,
	}
}

// equipCooldown is the cooldown that putting a weapon on in combat starts on its use (the
// Classic rule, which Forever keeps).
const equipCooldown = 30 * time.Second

// finalize makes each weapon use usable only while we wear the weapon, for the weapons of both
// sets. A weapon in the swap set registers its effects too (applyItemEffects), so its use is a
// spell even while it's in the bags.
func (swap *ItemSwap) finalize() {
	if !swap.IsEnabled() {
		return
	}
	character := swap.character
	for _, spell := range swap.weaponUses() {
		itemID := spell.itemUse
		condition := spell.ExtraCastCondition
		spell.ExtraCastCondition = func(sim *Simulation, target *Unit) bool {
			return character.wearsWeapon(itemID) && (condition == nil || condition(sim, target))
		}
	}
}

// weaponUses are the uses of the weapons in both sets.
func (swap *ItemSwap) weaponUses() []*Spell {
	var uses []*Spell
	for _, spell := range swap.character.itemUses {
		if swap.character.wearsWeapon(spell.itemUse) || swap.holds(spell.itemUse) {
			uses = append(uses, spell)
		}
	}
	return uses
}

func (swap *ItemSwap) holds(itemID int32) bool {
	for _, item := range swap.unEquippedItems {
		if item.ID == itemID {
			return true
		}
	}
	return false
}

func (character *Character) wearsWeapon(itemID int32) bool {
	for slot := proto.ItemSlot_ItemSlotMainHand; slot <= proto.ItemSlot_ItemSlotRanged; slot++ {
		if character.Equipment[slot].ID == itemID {
			return true
		}
	}
	return false
}

func (swap *ItemSwap) initialize(character *Character) {
	swap.character = character
}

func (character *Character) RegisterOnItemSwap(callback OnSwapItem) {
	if character == nil || !character.ItemSwap.IsEnabled() {
		return
	}

	character.ItemSwap.onSwapCallbacks = append(character.ItemSwap.onSwapCallbacks, callback)
}

// Helper for handling Effects that use PPMManager to toggle the aura on/off
func (swap *ItemSwap) RegisterOnSwapItemForEffectWithPPMManager(effectID int32, ppm float64, ppmm *PPMManager, aura *Aura) {
	character := swap.character
	character.RegisterOnItemSwap(func(sim *Simulation) {
		procMask := character.GetProcMaskForEnchant(effectID)
		*ppmm = character.AutoAttacks.NewPPMManager(ppm, procMask)

		if ppmm.Chance(procMask) == 0 {
			aura.Deactivate(sim)
		} else {
			aura.Activate(sim)
		}
	})

}

// Helper for handling Effects that use the effectID to toggle the aura on and off
func (swap *ItemSwap) RegisterOnSwapItemForEffect(effectID int32, aura *Aura) {
	character := swap.character
	character.RegisterOnItemSwap(func(sim *Simulation) {
		procMask := character.GetProcMaskForEnchant(effectID)

		if procMask == ProcMaskUnknown {
			aura.Deactivate(sim)
		} else {
			aura.Activate(sim)
		}
	})
}

func (swap *ItemSwap) IsEnabled() bool {
	return swap.character != nil && len(swap.slots) > 0
}

func (swap *ItemSwap) IsSwapped() bool {
	return swap.swapped
}

func (swap *ItemSwap) GetItem(slot proto.ItemSlot) *Item {
	if slot-offset < 0 {
		panic("Not able to swap Item " + slot.String() + " not supported")
	}
	return &swap.unEquippedItems[slot-offset]
}

func (swap *ItemSwap) CalcStatChanges(slots []proto.ItemSlot) stats.Stats {
	newStats := stats.Stats{}
	for _, slot := range slots {
		oldItemStats := swap.getItemStats(swap.character.Equipment[slot])
		newItemStats := swap.getItemStats(*swap.GetItem(slot))
		newStats = newStats.Add(newItemStats.Subtract(oldItemStats))
	}

	return newStats
}

func (swap *ItemSwap) SwapItems(sim *Simulation, slots []proto.ItemSlot) {
	swap.swapItems(sim, slots, false)
}

// swapItems swaps the slots' items. A reset puts the main set back on for the next iteration,
// which starts no equip cooldown.
func (swap *ItemSwap) swapItems(sim *Simulation, slots []proto.ItemSlot, reset bool) {
	if !swap.IsEnabled() {
		return
	}

	character := swap.character

	before := character.Equipment
	meleeWeaponSwapped := false
	newStats := stats.Stats{}
	has2H := swap.GetItem(proto.ItemSlot_ItemSlotMainHand).HandType == proto.HandType_HandTypeTwoHand
	for _, slot := range slots {
		//will swap both on the MainHand Slot for 2H.
		if slot == proto.ItemSlot_ItemSlotOffHand && has2H {
			continue
		}

		if ok, swapStats := swap.swapItem(slot, has2H); ok {
			newStats = newStats.Add(swapStats)
			meleeWeaponSwapped = slot == proto.ItemSlot_ItemSlotMainHand || slot == proto.ItemSlot_ItemSlotOffHand || meleeWeaponSwapped
		}
	}
	character.AutoAttacks.weaponSwaps++

	// An item's or enchant's attack speed (Iron Counterweight) is a speed multiplier, as
	// applyEquipment puts it on, not a stat, and a melee-only enchant's leaves ranged alone.
	hasteBefore, hasteAfter := 1.0, 1.0
	rangedBefore, rangedAfter := 1.0, 1.0
	for slot := proto.ItemSlot_ItemSlotMainHand; slot <= proto.ItemSlot_ItemSlotRanged; slot++ {
		hasteBefore *= itemAttackSpeed(before[slot])
		hasteAfter *= itemAttackSpeed(character.Equipment[slot])
		rangedBefore *= itemRangedAttackSpeed(before[slot])
		rangedAfter *= itemRangedAttackSpeed(character.Equipment[slot])
	}
	if hasteAfter != hasteBefore {
		character.MultiplyMeleeSpeed(sim, hasteAfter/hasteBefore)
	}
	if rangedAfter != rangedBefore {
		character.MultiplyRangedSpeed(sim, rangedAfter/rangedBefore)
	}
	newStats[stats.MeleeHaste] = 0
	// Spell haste likewise is the cast speed multiplier's, which updateCastSpeed reads alone.
	castBefore, castAfter := 1.0, 1.0
	for slot := proto.ItemSlot_ItemSlotMainHand; slot <= proto.ItemSlot_ItemSlotRanged; slot++ {
		castBefore *= itemCastSpeed(before[slot])
		castAfter *= itemCastSpeed(character.Equipment[slot])
	}
	if castAfter != castBefore {
		character.MultiplyCastSpeed(castAfter / castBefore)
	}
	// An enchant's casting speed is aura 65, which doesn't stack (applyEquipment).
	for slot := proto.ItemSlot_ItemSlotMainHand; slot <= proto.ItemSlot_ItemSlotRanged; slot++ {
		if old, cur := before[slot].Enchant.Stats[stats.SpellHaste], character.Equipment[slot].Enchant.Stats[stats.SpellHaste]; old != cur {
			if old != 0 {
				character.RemoveCastSpeedNotStack(1 + old/100)
			}
			if cur != 0 {
				character.AddCastSpeedNotStack(1 + cur/100)
			}
		}
	}
	newStats[stats.SpellHaste] = 0

	character.AddStatsDynamic(sim, newStats)

	if sim.Log != nil {
		sim.Log("Item Swap Stats: %v", newStats)
	}

	for _, onSwap := range swap.onSwapCallbacks {
		onSwap(sim)
	}

	if character.AutoAttacks.AutoSwingMelee && meleeWeaponSwapped && sim.CurrentTime > 0 {
		character.AutoAttacks.StopMeleeUntil(sim, sim.CurrentTime, false)
	}

	// Putting a weapon with a use on starts its use's cooldown. Before the pull we take what's
	// left of it at the pull from the settings.
	if !reset {
		for _, spell := range swap.weaponUses() {
			if !character.wearsWeapon(spell.itemUse) || before[proto.ItemSlot_ItemSlotMainHand].ID == spell.itemUse ||
				before[proto.ItemSlot_ItemSlotOffHand].ID == spell.itemUse || before[proto.ItemSlot_ItemSlotRanged].ID == spell.itemUse {
				continue
			}
			readyAt := sim.CurrentTime + equipCooldown
			if sim.CurrentTime <= 0 {
				readyAt = swap.useCooldownAtPull
			}
			spell.CD.Set(max(spell.CD.ReadyAt(), readyAt))
		}
	}

	// A swap in combat is a global cooldown of its own: the APL action waits for a free one
	// (the user, 2026-12-01). Before the pull it takes the GCD when it's free, and otherwise we
	// assume it goes along with a spell.
	if !reset && (sim.CurrentTime > 0 || character.GCD.IsReady(sim)) {
		newGCD := sim.CurrentTime + 1500*time.Millisecond
		character.SetGCDTimer(sim, newGCD)
	}
	swap.swapped = !swap.swapped
}

func itemAttackSpeed(item Item) float64 {
	return (1 + item.Stats[stats.MeleeHaste]/100) * (1 + item.Enchant.Stats[stats.MeleeHaste]/100)
}

// itemRangedAttackSpeed is itemAttackSpeed without a melee-only enchant's haste, as applyEquipment.
func itemRangedAttackSpeed(item Item) float64 {
	speed := 1 + item.Stats[stats.MeleeHaste]/100
	if !meleeOnlyHasteEnchants[item.Enchant.EffectID] {
		speed *= 1 + item.Enchant.Stats[stats.MeleeHaste]/100
	}
	return speed
}

// itemCastSpeed is an item's own spell haste. An enchant's is aura 65, put on apart (swapItems).
func itemCastSpeed(item Item) float64 {
	return 1 + item.Stats[stats.SpellHaste]/100
}

func (swap *ItemSwap) swapItem(slot proto.ItemSlot, has2H bool) (bool, stats.Stats) {
	oldItem := swap.character.Equipment[slot]
	newItem := swap.GetItem(slot)

	if newItem.ID == 0 && !(has2H && slot == proto.ItemSlot_ItemSlotOffHand) {
		return false, stats.Stats{}
	}

	swap.character.Equipment[slot] = *newItem
	oldItemStats := swap.getItemStats(oldItem)
	newItemStats := swap.getItemStats(*newItem)
	newStats := newItemStats.Subtract(oldItemStats)

	//2H will swap out the offhand also.
	if has2H && slot == proto.ItemSlot_ItemSlotMainHand {
		_, ohStats := swap.swapItem(proto.ItemSlot_ItemSlotOffHand, has2H)
		newStats = newStats.Add(ohStats)
	}

	swap.unEquippedItems[slot-offset] = oldItem
	swap.swapWeapon(slot)

	return true, newStats
}

func (swap *ItemSwap) getItemStats(item Item) stats.Stats {
	itemStats := item.Stats
	itemStats = itemStats.Add(item.Enchant.Stats)
	itemStats = itemStats.Add(imbueStats(swap.character.Env, item.Imbue))

	return itemStats
}

func (swap *ItemSwap) swapWeapon(slot proto.ItemSlot) {
	character := swap.character

	// The fresh weapon lacks our enchant's and stone's damage, which we add back.
	withBonus := func(weapon Weapon) Weapon {
		bonus := character.Equipment[slot].weaponBonusDamage
		weapon.BaseDamageMin += bonus
		weapon.BaseDamageMax += bonus
		return weapon
	}

	switch slot {
	case proto.ItemSlot_ItemSlotMainHand:
		if character.AutoAttacks.AutoSwingMelee {
			character.AutoAttacks.SetMH(withBonus(character.WeaponFromMainHand()))
		}
	case proto.ItemSlot_ItemSlotOffHand:
		if character.AutoAttacks.AutoSwingMelee {
			weapon := withBonus(character.WeaponFromOffHand())
			character.AutoAttacks.SetOH(weapon)

			character.AutoAttacks.IsDualWielding = weapon.SwingSpeed != 0
			character.PseudoStats.CanBlock = character.OffHand().WeaponType == proto.WeaponType_WeaponTypeShield
		}
	case proto.ItemSlot_ItemSlotRanged:
		if character.AutoAttacks.AutoSwingRanged {
			character.AutoAttacks.SetRanged(withBonus(character.WeaponFromRanged()))
		}
	}
}

// SwapBack puts the main set back on, as the APL's swap to the main set does. It's a swap like
// any other: in combat it takes the GCD.
func (swap *ItemSwap) SwapBack(sim *Simulation) {
	if !swap.IsEnabled() || !swap.IsSwapped() {
		return
	}

	swap.swapItems(sim, swap.slots, false)
}

// reset puts the main set back on for the next iteration.
func (swap *ItemSwap) reset(sim *Simulation) {
	if !swap.IsEnabled() || !swap.IsSwapped() {
		return
	}

	swap.swapItems(sim, swap.slots, true)
}

func getInitialEquippedItems(character *Character) [3]Item {
	var items [3]Item

	for i := range items {
		items[i] = character.Equipment[i+int(offset)]
	}

	return items
}

func toItem(itemSpec *proto.ItemSpec) Item {
	if itemSpec == nil {
		return Item{}
	}

	return NewItem(ItemSpec{
		ID: itemSpec.Id,

		Enchant: itemSpec.Enchant,
	})
}
