# tank_rotations pass 53

Master bdc5bc098 (since 55c54a4ed), 2026-12-09. Client not checked by this pass.

## What changed (gate: 4 watched files)

| Change | Tank effect |
|---|---|
| 5d35304c4 six rules from the user's logs: Rage from hits taken counts every damage taken modifier of ours (was the stance only); Unbridled Wrath only on white swings, totem swings, Heroic Strike and Cleave; Flurry one charge a swing; Reckless Swings misses spend none; mana-using attackers give 0.57 of the Rage (no bench boss sets uses_mana) | warrior SafeDPS -1 to -4%; bear slightly lower |
| 5a3775314, bdc5bc098 TASKS.md | none |

No tank APL, request, rotopt template, encounter, tankbench or tankscore change.

## Baseline (91 rows, 1,000 iterations, default seed)

67 of 104 summary rows are bit-identical (paladin, Warden, legacy warrior_protection, bear Max threat). Moved, scoring mean:

| Request | old | new | SafeDPS | healing needed |
|---|---|---|---|---|
| warrior_protection_max_threat | 4871.7 | 4813.5 | 2764.8 -> 2735.7 | 651.7 -> 651.7 |
| warrior_protection_balanced | 3834.5 | 3749.7 | 2409.2 -> 2369.2 | 336.7 -> 338.0 |
| warrior_protection_max_survival | 2492.7 | 2454.7 | 1867.8 -> 1848.5 | 150.7 -> 151.2 |
| druid_bear_balanced | 4055.8 | 4033.3 | 2680.0 -> 2678.3 | 470.2 -> 475.7 |
| druid_bear_max_survival | 2671.2 | 2645.5 | 2017.3 -> 2013.0 | 176.2 -> 177.8 |

Largest per-boss moves: warrior Balanced Vaelastrasz 4920 -> 4725 (± 28), Onyxia 3915 -> 3819; Max survival
Vaelastrasz 3392 -> 3231. These come from the settled log rules in 5d35304c4 (most likely the Rage rule: every damage taken
modifier of ours, Shield Wall and the like, now cuts Rage from hits; not split by rule this pass), not a rotation, so
they are no finding by themselves. New `ref/tank_bench/summary.tsv` written.

## Rotation lines tried (warrior, paired, B minus preset, scoring mean)

| Preset | Change | 1k seed 1 | 3k seed 1 | 3k seed 2 |
|---|---|---|---|---|
| Max threat | no Shield Wall (line 9) | +23.4 ± 6.5 | **+30.3 ± 3.9** | **+15.7 ± 3.4** |
| Max threat | Shield Wall at 8 s / 5 s | | -5.0 ± 3.6 / 0.0 ± 3.7 | |
| Max threat | Heroic Strike 30 -> 20 / 40 | -4.0 ± 6.5 / -21.1 ± 5.7 | | |
| Max threat | Bloodrage below 40 | -0.1 ± 0.9 | | |
| Balanced | Heroic Strike 40 -> 30 | +21.8 ± 12.0 | +9.6 ± 6.3 | +8.7 ± 6.4 |
| Balanced | Heroic Strike 40 -> 50 | -9.0 ± 10.9 | | |
| Balanced | no Shield Wall | -200.8 ± 12.0 | | |
| Balanced | Bloodrage below 40; Sunder filler 25 -> 15 | +0.7 ± 2.2; -0.5 ± 6.9 | | |
| Max survival | Heroic Strike 40 -> 30 / 50 | +10.8 ± 28.5 / -55.2 ± 26.3 | | |
| Max survival | no Shield Wall | -825.5 ± 21.8 | | |

Balanced Heroic Strike 30 is under twice its error on both seeds: not filed; worth a rotopt re-search with the next
warrior pass. Bear Max survival Maul 20 (open 20261207-1): +71.8 ± 27.2 at 1k seed 1, still holds.

## Findings

- New: tank_rotations-20261209-1 (medium) Max threat's Shield Wall now loses to none.
- Open, unchanged: 20261208-1 (Warden Lightning Shield mana floor), 20261207-1 (bear Maul floor, re-confirmed).
- Open item (Windfury main-hand timing) not done this pass.
