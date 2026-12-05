# Rotations and resources: pass 93

- Master: fb177b9cb (last audited bebbff3ab). Client 1.60.1.71139. Result: findings (1 new, low).

## What changed

| File | Change | Reaches presets |
|---|---|---|
| Level 60 APLs, req rotations | `apl_logic_diff.py bebbff3ab fb177b9`: 0 APL files; no req's embedded rotation changed | - |
| req gear | Destiny (647) for Warblade of Caer Darrow (13982) on Arms and Ret; Blackhand's Breadth (13965) for Chained Essence (10455) on feral, SV hunter, rogues, Sub Holy Undead; Enhancement and Fury rings | yes |
| sim/core/character.go, consumes.go, mage/mana_gem.go, common/forever_armor_uses.go | spell category 30 (60 s) shared by mana gems, Robe of the Archmage, Demonic Rune, Healthstones | mages, warlocks |
| sim/paladin/soc.go, items.go | Libram of Law raises Judgement of Command (Nov 25 hotfix) | Ret |
| sim/paladin/holy_talents.go | Oath of Light 60 min | paladins (buff uptime) |
| sim/rogue/preparation.go | Preparation resets Shank | rogues with Preparation (Shank 10 s cd: negligible) |
| sim/common/item_effects.go | Might of Shahram skips stun-immune boss | Arms/Ret on Destiny-era gear |
| sim/core/buffs.go, camp_buffs.go, item_swaps.go, shaman/healing.go | comments, ranged swap haste, Riptide cost, camp buff | no / healers |

## Checks

1. Stale 10455 references (Phase 0 trinkets item). After 458994177, 14 builds name Chained Essence of
   Eranikus in their rotation without wearing it. Paired 20k it, CLI fb177b9, B = condition removed:

| Preset | Line | Seed set | 120 s | 180 s | 300 s |
|---|---|---|---|---|---|
| druid__feral-cat | Elune's Light gate | 1e6 / 2e8 | +0.00 / +0.00 | +0.00 / +0.00 | +0.00 / +0.00 |
| shaman__enhancement-level60 | Rage of the Farseer gate | 1e6 / 2e8 | +0.00 / +0.00 | +0.00 / +0.00 | +0.00 / +0.00 |

   The sim drops unknown-item terms, so the lines are inert: filed as rotations-20261205-1 (low, cleanup).

2. Arms on Destiny (3.6 s, was 3.3 s): Heroic Strike rage gate 90 re-tested, B-A pooled (1e6, 2e8):

| Variant | 120 s | 180 s | 300 s |
|---|---|---|---|
| HS >= 75 | +0.08 | +0.26 | +0.82 |
| HS >= 100 | -2.02 | -2.68 | -3.40 |

   SE 0.3-0.8 a set. 90 holds (75 is under the bar). Swing-relative lines (Mortal Strike, Whirlwind,
   Overpower, Hamstring windows) are speed-invariant by construction.

3. Robe of the Archmage (rotations-20261204-1): the category fix is on master, press rule unchanged;
   frostfire -9.5 and fire -3.5 in the baseline. Finding stays open.

## Baseline

New `ref/rotations/baseline_fb177b9_3000it_seed424242.tsv` (68 rows) replaces 39c0f8d. Moves over 1 DPS: Arms
+36 to +47 and Ret +24 to +27 (Destiny, Libram of Law on JoC), Sub Holy Undead +28, Enhancement +4 to +8,
SV hunter +5 to +7, rogues +3 to +4, feral +4 to +5, paladins +3, warlocks Affliction +2, Fury +2 to +3,
frostfire -9.5, fire -3.5.

## Open findings

- rotations-20261205-1 (new, low): stale 10455 lines, inert.
- rotations-20261204-1 (medium): Robe of the Archmage press rule vs category 30.
- rotations-20261112-1 (medium): Seal Fate and Subtlety poison swap.

## Optional

- Arms Heroic Strike 75 (+0.26 at 180 s pooled; ties in with the open warrior threshold re-search item).
