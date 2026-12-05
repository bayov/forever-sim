# Rotations and resources: pass 94

- Master: dcd34ff4c (last audited b15ab7057). Client 1.60.1.71309. Result: findings (0 new; 1 open finding re-measured).

## What changed

| File | Change | Reaches presets |
|---|---|---|
| Level 60 APLs, req rotations | `apl_logic_diff.py b15ab7057 dcd34ff4c`: 0 APL files; no req changed | - |
| sim/rogue/* (class_tuning_1207.go, poisons, eviscerate, garrote, rupture, death_mark, shank, hemorrhage, mutilate, talents) | Dec 7 tuning: Eviscerate x1.11, Deadly Poison x1.35, Instant Poison x1.20, Garrote/Rupture x1.18, Death Mark cap x1.5, Boot Knife finisher -10 energy | every rogue |
| sim/hunter/* | Dec 4 hotfix: Arcane Shot x0.7, Summon Hawk 108 -> 81, Tier 1 3P traps | BM, MM, Lone Wolf |
| sim/shaman/* | Dec 7: Maelstrom Weapon, Call of Thunder, Lightning Mastery, Elemental T1 5P | Enhancement, Elemental |
| sim/priest/talents.go | Shadow Weaving 3% a stack, Improved Mind Flay 18/25% | Shadow |
| sim/mage, sim/warrior item_sets_pve.go | Tier 1 5P redesign (Arcane Power -60 s etc.; Bloodrage -30 s) | none: no DPS preset wears the 5P (presets.ts: "not measured yet") |
| sim/druid bear, sim/paladin prot/holy, core buffs/debuffs | tank and healer tuning | no DPS preset moved > 1 |

## Regression (baseline.py, 3000 it, seed 424242, vs baseline_fb177b9)

21 of 68 presets moved more than 1 DPS, all in the tuned classes:

| preset | fb177b9 | dcd34ff | diff |
|---|---|---|---|
| rogue subtlety | 795.0 | 984.8 | +189.8 (+23.9%) |
| rogue mutilate | 824.9 | 954.3 | +129.4 (+15.7%) |
| rogue seal-fate-swords | 880.5 | 980.5 | +100.0 (+11.4%) |
| rogue combat-swords | 866.3 | 943.9 | +77.6 (+9.0%) |
| rogue seal-fate-daggers | 855.3 | 929.5 | +74.1 (+8.7%) |
| rogue combat-daggers | 854.7 | 897.0 | +42.3 (+4.9%) |
| hunter lone-wolf | 1089.1 | 995.0 | -94.2 (-8.7%) |
| hunter MM (3 pets) | 1018.8-1053.4 | 978.1-1012.6 | -40.7 to -40.8 (-3.9 to -4.0%) |
| hunter BM (3 pets) | 959.9-1018.8 | 923.5-982.4 | -36.4 (-3.6 to -3.8%) |
| Enhancement (4 builds) | 862.3-953.9 | 933.2-1037.2 | +69.3 to +83.3 (+7.3 to +8.7%) |
| Shadow, Shadow-Holy | 848.7, 806.9 | 901.0, 856.4 | +52.3, +49.4 (+6.2%) |
| Elemental, Elemental Mana Tide | 849.2, 837.5 | 866.6, 852.0 | +17.4, +14.6 |

All match the tuned lines; no unexplained move. New baseline: `ref/rotations/baseline_dcd34ff_3000it_seed424242.tsv`.

## Dead-line screen (dead_lines.py on the shared run)

No new dead line outside the settled kinds (race-specific Berserking/Blood Fury/Arcane Torrent ids, talent-less
Adrenaline Rush/Cold Blood, Multi-Shot in BM/MM/LW). Chained Essence 10455 lines still dead on five rogue builds
(open finding rotations-20261205-1). No OOM beyond 2.2 s on any build; rogue energy waste 0.0-0.5%, Arms rage waste 4.7-6.1%.

## Open findings checked

- rotations-20261112-1 (rogue poisons swap): re-measured on dcd34ff (DP x1.35, IP x1.20). Still holds, larger on
  Seal Fate Daggers: pooled +9.06 / +8.62 / +8.25 at 120/180/300 s; Seal Fate Swords +1.94, Subtlety +1.24 (at the
  bar), Mutilate still loses (-4.36). Medium (0.93%). Evidence added under the finding.
- rotations-20261205-1 (stale 10455 lines), rotations-20261204-1 (Robe of the Archmage press rule): no APL change, still open.

## Not done this pass (left for the next)

- The class tuning round's step 2 (orchestration/round_notes_2026-11-11/class_tuning_1205.md) has class workers
  re-tuning rotations, thresholds and talents for rogue, hunter, shaman, Shadow priest on worktree branches right now.
  This pass did not re-search those rotations to avoid duplicating that work. The next pass after step 2 merges should
  audit the new APLs (logic diff from dcd34ff4c) and spot-check: rogue finisher thresholds with the Boot Knife
  discount and the Eviscerate/Rupture balance; hunter Arcane Shot priority after x0.7; Enhancement Maelstrom Weapon
  thresholds; Shadow Mind Flay vs Mind Blast weighting.
- Tier 1 5P (Arcane Power -60 s, Bloodrage -30 s): no preset wears it; nothing to audit until one does.

## Tooling

- `tools/audit/rotations/ab.py` gained `--req-b REQ_B` (B runs a different req; pass `- -` for the APLs) for option
  and gear A/Bs such as the poison swap.
