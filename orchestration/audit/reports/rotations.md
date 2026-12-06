# Rotations and resources: pass 96

- Master: d7ac19d25 (last audited 001cdfc3c). Client 1.60.1.71309. Result: quiet (no new findings; 1 withdrawn).
- Gate: 24 watched files; shared run vs published moved 16 of 68 builds >0.5 DPS.

## What changed (001cdfc3c..d7ac19d25)

| Change | Commit | Rotation effect |
|---|---|---|
| Shadowmeld no longer counts as stealth (client 71309 Stealth form; Blizzard hotfix 2026-11-10 for Ravage/Pounce) | d3a6d1874 | Shadowmeld->Ambush/Garrote/Ravage lines removed from feral (level60, level60_ff), rogue combat_daggers, mutilate, seal_fate_daggers, subtlety. Removal is correct: the lines are dead under the new rule. |
| Set bonuses forced on/off, SetBonusKindOf (sim/core/item_sets.go, character.go) | b02ddefd1 | Plumbing for rotopt / effects files; no preset rotation reaches it. |
| Seal Fate Swords/Daggers weapons back to Distracting Dagger / Glacial Blade | defc9b47b | Gear only; reqs regenerated, rotation unchanged. |
| Protection paladin Balanced: Seal of Fury | f370c4102 | Tank (tank_rotations' scope). |
| Bear max_threat dead Lacerate line | 9ae8506d7 | Tank. |

## Moves (shared run vs published, 20k seed 1)

| Build | Published | Master | Delta | Cause |
|---|---|---|---|---|
| rogue__subtlety (Night Elf) | 1026.3 | 1013.3 | -13.0 | Shadowmeld Ambush/Garrote gone |
| druid__feral-cat-duty-ff (Night Elf) | 1040.0 | 1029.0 | -11.0 | Shadowmeld Ravage gone |
| druid__feral-cat (Night Elf) | 1045.0 | 1035.1 | -9.9 | Shadowmeld Ravage gone |
| others | | | within ±1.1 | noise / set-bonus effects files |

New baseline: `ref/rotations/baseline_d7ac19d_3000it_seed424242.tsv` (68 rows); vs the dcd34ff baseline the feral builds read -10, the rest of the moves are last round's re-tunes.

## Re-checks

- rotations-20261205-2 (Subtlety Thistle Tea 20): re-measured on d7ac19d after the Shadowmeld lines left.
  `ab.py` 20k, 8 blocks, B-A 120/180/300: S0 1e6 -0.06/+0.23/+1.07; S0 2e8 -0.16/-0.10/+0.98;
  pooled -0.11/+0.07/+1.03 (A at 180: 1013.0). Under the bar: withdrawn, moved to Resolved.
- rotations-20261205-1 (stale 10455 lines): unchanged on master, still open.
- rotations-20261204-1 (Robe of the Archmage press rule): sim/common/forever_armor_uses.go unchanged, still open.

## Notes for others

- Feral Cat and Subtlety are Night Elf presets whose race reason (Shadowmeld openers) is gone; whether
  Night Elf is still their best race is a race-table / fairness question, not filed here.

## Optional (under the bar)

- Subtlety Thistle Tea at 20: +1.0 at 300 s only (pooled), flat at 120/180.
- Earlier optional items in passes/rotations.md unchanged.

## Not done this pass

- Open items in passes/rotations.md (Phase 0 trinkets, Windfury main-hand timing, warrior HS/Cleave re-search,
  paladin hasted-GCD re-time, Enhancement imbue swap) were not triggered by this diff and remain open.
