# Consumables pass 121 (master 3523065f4)

Moved: sim/common/forever_item_procs.go, sim/common/item_effects.go. Diff is three item-condition renames only (Angerforge's Battle Axe -> VsTrollsOrOrcs, Blackhand's Breadth -> VsOrcsOrOgres, Heart of Wyrmthalak -> VsOrcs). The new condition names exist in sim/core/item_conditions.go. No consumable, buff, debuff or enchant value changed.

scan.sh: only the known counts (minor-armor effects 3, tracked in consumables-20261125-2). Wago latest is still 1.60.1.71139.

Open items: see findings file (unchanged).
