# tank_fairness pass 49

Master ba4bd132d (last: 6069ef8be, pass 48). Due: 43 watched files (warrior and Warden Phase 0 re-ranks: lists, gear
sets, six tankbench requests; the paladin's Dec 7 exact values, 158e24386; shaman talent and core debuff touches).
Sims: tankbench, 12 presets x 6 bosses, 3,000 iterations, seeds 1 and 2 (`tools/audit/tank_fairness/bench.sh`,
`summary.py`). Baseline `ref/tank_fairness/summary.tsv` refreshed (seed 1; the legacy warrior_protection.json dropped).

One new finding (-20261206-2, high); -20261206-1 partly fixed (warrior and Warden re-searched, paladin and bear not).

## Same terms (step 1)

| change | reaches a tank preset? | fair? |
|---|---|---|
| warrior three requests wear the re-ranked Phase 0 sets (equipment and enchants only) | yes | equal rule, applied to 2 of 4 tanks so far |
| Warden three requests wear re-ranked sets (equipment only) | yes | as above |
| paladin Dec 7 exact values (Seal / Judgement of Fury, Holy Shield, from hotfix rows) | yes, -59 Balanced / -71 Max survival | the game's numbers, equal |
| shaman item procs give no Maelstrom stack (d1c2861b9), core debuffs | Warden only through procs, noise | equal |

Consumables, raid buffs, debuffs, race, talents, reaction time: no request field outside equipment changed.

## The numbers (step 2), seed 1 / seed 2, six-boss mean, own weight

| spec | Max threat | Balanced | Max survival | TPS (Bal) | heal needed (Bal) |
|---|---|---|---|---|---|
| bear | 5303.8 / 5280.0 | 3836.2 / 3844.8 | 2074.7 / 2058.5 | 2601 | 589 |
| paladin | 5217.3 / 5203.2 | 4415.7 / 4396.5 | 2715.3 / 2710.3 | 2355 | 322 |
| warrior | 4876.8 / 4877.2 | 3822.8 / 3821.2 | 2475.3 / 2464.2 | 2188 | 338 |
| Warden | 3393.5 / 3383.5 | 2314.5 / 2304.5 | -185.0 / -214.0 | 1597 | 497 |

Against pass 48 (seed 1): warrior +54 / +165 / +582, Warden -16 / +159 / +98 (re-ranks); paladin -7 / -59 / -71
(Dec 7 exact values); bear identical within noise. Order: Max threat bear, paladin, warrior, Warden (unchanged);
Balanced paladin, bear, warrior, Warden, but bear and warrior now tie (3840 against 3822, about 2 sigma); Max survival
paladin, warrior, bear, Warden (the warrior passes the bear by 400, 19%). The bear and paladin have not had the
standards 43 re-search, so those two places are not on equal terms yet (-20261206-1). Warden last everywhere: class gap
by ruling (standards 40). Anniversary logs: warriors main-tank every boss, druids on four, no paladin; the sim's paladin
lead is the Dec 7 tuning plus -20261104-2 (awaiting user calls).

## What a preset rewards (step 3), seed 1, mean at each weight

| spec / preset | at w 1/3 | at w 1 | at w 3 |
|---|---|---|---|
| bear MT / Bal / MS | **5304** / 4952 / 3365 | 3740 / **3836** / 3042 | -954 / 489 / **2075** |
| paladin MT / Bal / MS | **5217** / 5011 / 4043 | 4485 / 4416 / 3711 | 2289 / 2630 / **2715** |
| warrior MT / Bal / MS | **4877** / 4480 / 3572 | 3568 / **3823** / 3298 | -356 / 1850 / **2475** |
| Warden MT / Bal / MS | **3394** / 3203 / 2823 | 2066 / **2315** / 2071 | -1916 / -352 / **-185** |

Every preset wins its own weight except paladin Balanced: its Max threat build (Seal of Righteousness) beats it at w 1
by +70 and now wins 5 of 6 bosses on both seeds (Onyxia a tie), so the most-bosses seal ruling (f370c4102) now picks
Righteousness: finding -20261206-2. The three builds differ for every spec.

## Conclusions

- New: tank_fairness-20261206-2 (high, worker fix): paladin Balanced back to Seal of Righteousness under the existing
  ruling, +70 (1.6%).
- -20261206-1: warrior and Warden re-searched; paladin and bear lists still hold back 13 / 43 / 174 and 7 / 38 / 231.
- Unchanged open: -20261124-1 (Stoneform only on the warrior), -20261105-1 (paladin potion), -20261104-2, -20261104-5.
