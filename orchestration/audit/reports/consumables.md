# Consumables pass 120 (master c4c24b0243)

No new findings. Client still 1.60.1.71139 (wago latest probe).

Moved watched files since b014dfa86: sim/common/item_effects.go, sim/common/itemhelpers/weaponprocs.go, sim/core/consumes.go.
- item_effects.go, weaponprocs.go: weapon proc PPM managers now come from character.NewItemPPMManager (item swap support); Manual Crowd Pummeler haste ends on swap-off. No value changed.
- consumes.go: imbue stats moved to imbueStats() with item-swap imbues (applySwapSetImbues, weaponCarries). Checked values unchanged: wizard oils 8/16/24/36 (+1% crit Brilliant) plus equal healing, mana oils 5/10/15 MP5 with 10/20/30 healing (Era 4/8/12), stones 6/8. Oil procs unchanged.
- No presets.ts, mksettings, buffs.go, debuffs.go or enchant file moved. No class branch ahead.

scan.sh: nothing above counts except expected NONSYN real Phase 0 trinkets; counts same as before (minor-armor effects 3, already in consumables-20261125-2).

Open items: consumables-20261125-1, -2 and 20261110-1 still open.
