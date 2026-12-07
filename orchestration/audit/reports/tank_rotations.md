# tank_rotations pass 48

Master d20ea619b (since 3d9be5f2b), 2026-12-07. Client not checked by this pass.

## What changed (gate: 19 watched files)

| Files | Commits | Change |
|---|---|---|
| tools/tankbench/req/druid_bear_*.json | b7c5bcd2d, 4ad2f939d (merged in c16717cec) | Phase 0 gear re-rank: equipment only (jq diff without `equipment` is empty); rotations unchanged |
| ui/feral_tank_druid/bis, gear_sets | same | the re-ranked lists and gear sets |

No tank APL, rotopt tank template, `sim/**` tank code, encounter, tankbench or tankscore change. Warrior,
paladin and Warden requests untouched, so only the 21 bear rows were re-run.

## Baseline (21 bear runs, 1,000 iterations, default seed) vs pass 47

Scoring means (score at the preset's weight); every other row of `ref/tank_bench/summary.tsv` is kept from pass 47.

| Request | score old | new | SafeDPS | healing needed | Cause |
|---|---|---|---|---|---|
| druid_bear_balanced | 3834.7 | 4048.8 | 2747.8 -> 2676.0 | 584.7 -> 477.3 | gear |
| druid_bear_max_survival | 2082.2 | 2628.0 | 1752.8 -> 1949.3 | 184.7 -> 164.5 | gear |
| druid_bear_max_threat | 5300.5 | 5290.2 | 3038.7 -> 3024.0 | 825.8 -> 815.0 | gear (flat: every boss within about 2 errors) |

Ragnaros: Balanced -495 -> -547 (± 114), Max survival -11034 -> -10482, Max threat 3627 -> 3579. All moves come with
the equipment-only change; no finding for the baseline.

## Rotation lines tried (paired, default seed, B minus preset, scoring mean at the preset's weight)

1,000 iterations unless noted.

| Preset | Line | Change | Diff |
|---|---|---|---|
| Balanced | Maul >= 20 | 10 / 30 | -5.0 ± 4.7 / -7.8 ± 5.2 |
| Balanced | Enrage < 40 | 30 / 60 | -27.3 ± 8.8 / -61.6 ± 15.8 |
| Balanced | Frenzied Regeneration >= 100 | 80 | -156.8 ± 16.5 |
| Max threat | Maul >= 20 | 10 / 30 | -0.4 ± 1.3 / -2.5 ± 1.9 |
| Max threat | Enrage < 80 | 60 / 100 | -19.5 ± 3.4 / +0.8 ± 1.1 |
| Max survival | Swipe >= 80 | 70 / 90 | -4.7 ± 28.2 / -9.0 ± 26.2 |
| Max survival | Frenzied Regeneration >= 80 | 60 | -289.9 ± 44.5 |
| Max survival | Maul >= 40 | 50 | -112.4 ± 29.6 |
| Max survival | Maul >= 40 | 35 (3k, seed 1 / 2) | +56.0 ± 11.7 / +27.3 ± 11.3 |
| Max survival | Maul >= 40 | 30 (3k) | +77.7 ± 13.6 / +80.0 ± 15.0 |
| Max survival | Maul >= 40 | 25 (3k) | +112.5 ± 15.9 / +113.7 ± 17.1 |
| Max survival | Maul >= 40 | 20 (3k) | +125.4 ± 15.6 / +132.6 ± 19.2 |
| Max survival | Maul >= 40 | 15 (3k) | +131.1 ± 17.0 / +162.6 ± 17.4 |
| Max survival | Maul >= 40 | **10 (3k)** | **+136.1 ± 16.8 / +161.2 ± 16.8** |
| Max survival, old gear (3d9be5f2) | Maul >= 40 | 10 (3k, seed 1) | -218.5 ± 21.4 |

Maul 10, seed 1, per boss: Broodlord +351, Chromaggus +35, Golemagg +116, Magmadar +91, Onyxia +114, Vaelastrasz +109,
Ragnaros +42 ± 91. The gain is SafeDPS (+25 to +67 a boss) with healing needed flat or lower, so no boss pays for it.
The gear re-rank turned a -218 into a +136 to +161: the 40 was right on the old set.

Variants: `tools/audit/tank_rotations/mk_bear.py <preset> B.json "c=pl[<i>]['action']['condition']; c['cmp']['rhs']['const']['val']='<v>'"`
(Max survival: Maul is index 9, Swipe 8, Frenzied Regeneration 2), `abtest -iters 3000 -seed <s> A.json B.json`.

## Open items

- Windfury main-hand timing (pass doc open item): not done this pass (bear-only change); still open.

## New findings

- tank_rotations-20261207-1 (high): bear Max survival's Maul 40 -> 10 to 20, +136 to +161 (+5%) on the new gear.

Still open: 20261206-1 (warrior Balanced HS 40 -> 30), 20261104-11 and 20261104-3 (user calls); not re-tested.
