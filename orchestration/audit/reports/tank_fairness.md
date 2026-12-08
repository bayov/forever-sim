# tank_fairness pass 54

Master 636fe9e6d (last: a557c7f2e, pass 53). Due: 11 watched files, all the bear's Max survival switch to
Night Elf on its legal Alliance Phase 0 set (user ruling 2026-12-08): request and UI preset (fed0a3a8c), the
DPS Report re-sim (299a5e389), the bear docs (636fe9e6d). No sim, encounter or other tank request changed
(`git diff --name-only a557c7f2e..636fe9e6d`). Sims: tankbench, the three bear presets x 6 bosses, 3,000
iterations, seed 1 (`tools/audit/tank_fairness/bench.sh`, `summary.py --tsv`). Baseline
`ref/tank_fairness/summary.tsv`: bear Max survival rows replaced; bear Balanced and Max threat re-ran
identical to the baseline (4052.0, 5268.5), so the other rows stand.

No new finding. Resolved: -20261207-1 (bear Max survival race; the docs leftover is done in 636fe9e6d).
Open: -20261206-2 (paladin Balanced seal), -20261124-1 (Stoneform only on warrior APLs), -20261105-1
(paladin potion action), -20261104-2 (paladin damage taken; user calls), -20261104-5 (legacy warrior request).
None of those inputs changed.

## Same terms (step 1)

| change | reaches | fair? |
|---|---|---|
| bear Max survival race Tauren -> Night Elf | bear Max survival | user ruling 2026-12-08; legal for its faction set |
| shoulders 272105 (Horde only) -> 20059, wrist 22740/1508 -> 226799/1505 | bear Max survival | the Alliance Phase 0 set (tank_gear's search); Tauren set kept as `_horde` |

Talents, APL, consumables, buffs, Salvation, level and reaction time unchanged (request diff is race,
shoulders and wrist only). All three bear presets are now Night Elf; every preset race is the spec's best
by the objective or a ruling.

## The numbers (step 2), seed 1, six-boss mean, own weight

| boss | Tauren (pass 53) | Night Elf (pass 54) | delta | DTPS |
|---|---|---|---|---|
| Broodlord | 2499 | 2352 | -147 | 493 -> 488 |
| Chromaggus | -1118 | -1088 | +30 | 612 -> 608 |
| Golemagg | 3308 | 3200 | -108 | 384 -> 380 |
| Magmadar | 3834 | 3930 | +96 | 355 -> 351 |
| Onyxia | 3977 | 4102 | +125 | 478 -> 471 |
| Vaelastrasz | 3181 | 3347 | +166 | 1215 -> 1188 |
| mean | 2613.5 ± 16.4 | 2640.5 ± 17.3 | +27 | 589.5 -> 581.0 |

+27 at 3,000 (same seed) agrees with the worker's +39.3 ± 2.5 paired at 40,000. The per-boss swing
(Broodlord and Golemagg favour Endurance's health; Onyxia, Vaelastrasz and Magmadar Elune's Light) is
larger than the mean; noted, not a finding.

Ranking unchanged, seed 1: Max threat paladin 5327 / bear 5269 / warrior 4881 / Warden 3309; Balanced
4406 / 4052 / 3834 / 2227; Max survival paladin 3031 / bear 2641 / warrior 2489 / Warden -183. The bear's
Max survival lead over the warrior grows 125 -> 152 (6%), still under the 15% that needs an explanation.

## What a preset rewards (step 3)

Bear six-boss means at w 1/3 / w 1 / w 3: Max threat 5269 / 3729 / -889; Balanced 4927 / 4052 / 1428;
Max survival 3883 / 3572 / 2641. Each leads at its own weight; three different builds. Other specs as
pass 53 (inputs unchanged).

## Owned doc

orchestration/fairness_tanks.md: last-pass line and a race line under Unequal terms updated.
