# tank_fairness pass 50

Master d20ea619b (last: 3d9be5f2b, pass 49). Due: 19 watched files, all the bear's Phase 0 re-rank (lists,
shortlists, gear sets, the three tankbench requests). Sims: tankbench, 12 presets x 6 bosses, 3,000 iterations,
seeds 1 and 2 (`tools/audit/tank_fairness/bench.sh`, `summary.py`); bear Max threat old against new request, 10,000
iterations, seeds 1-3. Baseline `ref/tank_fairness/summary.tsv` refreshed (seed 1).

No new finding. -20261206-1 now covers the paladin only (bear re-searched).

## Same terms (step 1)

| change | reaches a tank preset? | fair? |
|---|---|---|
| bear three requests wear the re-ranked Phase 0 sets (b7c5bcd2d, 4ad2f939d, 190612a08, 020d384cf) | yes | equipment and enchants only; the standards 43 rule now applied to 3 of 4 tanks |

Consumables, raid buffs, debuffs, race, talents, professions, reaction time: no request field outside equipment
changed (checked with `git diff 3d9be5f2..d20ea619 -- tools/tankbench/req`). Paladin, warrior and Warden rows are
identical to pass 49 on both seeds.

## The numbers (step 2), seed 1 / seed 2, six-boss mean, own weight

| spec | Max threat | Balanced | Max survival | TPS (Bal) | heal needed (Bal) |
|---|---|---|---|---|---|
| bear | 5274.7 / 5269.8 | 4039.5 / 4006.7 | 2583.2 / 2557.7 | 2544 | 477 |
| paladin | 5217.3 / 5203.2 | 4415.7 / 4396.5 | 2715.3 / 2710.3 | 2353 | 323 |
| warrior | 4876.8 / 4877.2 | 3822.8 / 3821.2 | 2475.3 / 2464.2 | 2187 | 339 |
| Warden | 3393.5 / 3383.5 | 2314.5 / 2304.5 | -185.0 / -214.0 | 1597 | 498 |

Bear against pass 49 (two-seed means): -20 / +183 / +504. The Max threat loss is the Watchers signet ruling (the old
set's Watcher's and Tracker's Signets of Vigilance are out): old request against new on this master, 10,000
iterations paired seeds 1-3, 5292 against 5265 (-26, about 4 sigma); the druid round notes measure the old set with
its rings at 5292.5 and the new at 5263.5 (30,000), and the rest of the set level. Not a search miss.

Order: Max threat bear, paladin, warrior, Warden (bear lead 1.2%); Balanced paladin, bear, warrior, Warden (bear now
5% ahead of the warrior, no longer a tie); Max survival paladin, bear, warrior, Warden (the bear passes the warrior
again, +100, 4%). Spread past the step-2 bars: paladin over warrior at Balanced 15.5% (Dec 7 tuning plus
-20261104-2); bear TPS 16% over the warrior's (Lacerate / Primal Bite threat, tuned by the Dec 7 hotfix); bear healing
needed 48% over the paladin's (no block, more crushing blows; down from 83% with the new set). Warden last everywhere:
class gap by ruling (standards 40). Anniversary logs: warriors main-tank every boss, druids on four, no paladin; the
sim ranks the paladin first at two weights (Dec 7 tuning, -20261104-2 awaits user calls) and the bear above the
warrior at all three, which the logs don't show; the paladin is also the one tank not yet re-searched.

## What a preset rewards (step 3), seed 1, mean at each weight

| spec / preset | at w 1/3 | at w 1 | at w 3 |
|---|---|---|---|
| bear MT / Bal / MS | **5275** / 4912 / 3750 | 3746 / **4040** / 3459 | -841 / 1421 / **2583** |
| paladin MT / Bal / MS | **5217** / 5011 / 4043 | 4485 / 4416 / 3711 | 2289 / 2630 / **2715** |
| warrior MT / Bal / MS | **4877** / 4480 / 3572 | 3568 / **3823** / 3298 | -356 / 1850 / **2475** |
| Warden MT / Bal / MS | **3394** / 3203 / 2823 | 2066 / **2315** / 2071 | -1916 / -352 / **-185** |

Every preset wins its own weight except paladin Balanced (-20261206-2, unchanged). The three builds differ for every
spec; the bear's re-ranked sets keep them apart (Balanced beats Max threat at w 1 by 294, was 96).

## Conclusions

- No new finding.
- -20261206-1: bear done (residual ranked deltas 7 / 0 / 4, Horde Balanced 11); the paladin is left (summed ranked
  deltas 42 / 13 / 335, Alliance Max survival 296), so its places are the provisional ones.
- Unchanged open: -20261206-2, -20261124-1, -20261105-1, -20261104-2, -20261104-5.
