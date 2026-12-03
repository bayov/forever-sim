# Consumables pass 123, master a80418a23c

Result: quiet, 0 new findings. Open findings (20261202-1, 20261125-1/-2, 20261110-1) still stand; none fixed on master.

Moved since 3123c65ce (7 files):
- ui/enhancement_shaman/presets.ts: comments only (Windfury Weapon no longer rolls Windfury Totem). Note in the comment: the Imp GW hit-1 choice was not redone after the totem rule change; that is a gear/rotation matter, not a consumable one.
- Hunter Phase 0 gear sets (bm, mm, lw and faction copies): enchant swaps 2543 to 1508 (Lesser Arcanum of Voracity, +8 Agi, client ok), 34 to 2646 (2H Weapon Agility +25, client ok), 1887 to 911 (Minor Speed). None is tagged out in phase0_enchants.json. Item picks belong to the gear pass.

scan.sh: banned section lists only pre-existing Phase 0 caster sets (2544, Revelation on balance/ele; gear pass owns legality). Counts as before (minor-armor effects 3, known). Wago latest: 1.60.1.71139, no new build. No class branch ahead of master.
