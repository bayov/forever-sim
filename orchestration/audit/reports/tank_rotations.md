# tank_rotations pass 52

Master 636fe9e6d (since a557c7f2e), 2026-12-08. Client not checked by this pass.

## What changed (gate: 11 watched files)

| Change | Tank effect |
|---|---|
| fed0a3a8c bear Max survival: Night Elf on the Alliance Phase 0 set (was Tauren; Tauren set kept as the Horde copy) | request race and three items (20059, 226799 + enchant 1505); rotation unchanged |
| 299a5e389, 636fe9e6d report re-sim and docs | none |
| ui/feral_tank_druid presets.ts, gear_sets, bis lists | race and gear only, matching the request |

No tank APL, rotopt tank template, sim, encounter, tankbench or tankscore change.

## Baseline (all 91 rows re-run, 1,000 iterations, default seed)

Every row other than druid_bear_max_survival is bit-identical to the last summary. Bear Max survival (w = 3):

| Boss | old (Tauren) | new (Night Elf) | SafeDPS | healing needed |
|---|---|---|---|---|
| broodlord | 2570 ± 103 | 2466 ± 129 | 1960 -> 2017 | 150 -> 174 |
| chromaggus | -1061 ± 36 | -1050 ± 50 | 1896 -> 1936 | 545 -> 552 |
| golemagg | 3326 ± 66 | 3223 ± 62 | 1907 -> 1957 | 47 -> 66 |
| magmadar | 3826 ± 15 | 3934 ± 24 | 1913 -> 1967 | 0 -> 0 |
| onyxia | 3948 ± 19 | 4065 ± 19 | 1974 -> 2033 | 0 -> 0 |
| vaelastrasz | 3140 ± 61 | 3389 ± 74 | 2082 -> 2194 | 271 -> 265 |
| ragnaros | -10378 ± 169 | -9999 ± 168 | 1894 -> 1947 | 1495 -> 1467 |
| scoring mean | 2624.8 | 2671.2 | 1955 -> 2017 | 169 -> 176 |

The +46.4 matches the report re-sim in 299a5e389 (2624.8 -> 2671.2); it comes from the ruled race and gear switch,
not a rotation, so it is no finding. New `ref/tank_bench/summary.tsv` written.

## Rotation lines tried (bear Max survival, paired, B minus preset, scoring mean)

| Change | 1k seed 1 | 3k seed 1 | 3k seed 2 |
|---|---|---|---|
| Maul floor 40 -> 10 | +107.6 ± 31.2 | | |
| Maul floor 40 -> 15 | | +129.4 ± 18.5 | +93.5 ± 18.4 |
| Maul floor 40 -> 20 | | +127.7 ± 17.6 | +97.1 ± 17.7 |
| Maul floor 40 -> 30 | +33.7 ± 29.0 | | |

All scoring bosses gain except Magmadar (-23 to +14); Ragnaros +44 to +164. The open finding tank_rotations-20261207-1
holds on the Night Elf set (smaller than its Tauren +136 / +161); evidence added under it.

## Findings

No new findings. tank_rotations-20261207-1 re-confirmed. Other open findings not re-tested (no warrior, paladin or
Warden request or APL changed). The Windfury timing open item (pass doc) is still not done.
