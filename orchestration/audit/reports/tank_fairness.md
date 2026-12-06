# tank_fairness pass 48

Master 6069ef8be (last: fec6eefac, pass 47). Due: 5 watched files changed (standards.md and the four Warden
`.bis.json` lists). No sims: no tank request, gear set, tankscore or sim code changed in the range, so every
preset-boss row is pass 47's (baseline `ref/tank_fairness/summary.tsv` kept).

One new finding (-20261206-1, high); one retired (-20261126-2).

## What changed (step 1, same terms)

| change | reaches a tank preset? | fair? |
|---|---|---|
| Warden lists x4: Five Thunders pieces lose `avail: doubtful` and "step gold unknown" (dc90a47d2, user ruling) | no: notes only, no pick, enchant or gear set moved | equal |
| standards 43: one item pool by phase, no acquisition budget (no gold line, no "infeasible", no owned exception) | not yet: no tank list re-searched | unequal until re-searched (below) |
| standards 42: raid loot tagged by phase instead of "out" | no at PHASE 0 | equal |

## Unpicked items the new rule opens (lists' own ranked deltas, best per slot, summed; estimate)

| class | Balanced | Max threat | Max survival | biggest |
|---|---|---|---|---|
| warrior | 40 | 35 | 58 | Outrider's Plate Legguards +34 (Bal), The Immovable Object +27 (MS) |
| paladin | 42 | 13 | 173 (Alliance 140) | Horn of Ve'han +67, Brigam Girdle +48 (MS) |
| bear | 38 (Horde 55) | 7 | 231 | The Unstoppable Force +87, Idol of Brutality +54, Adaptive Combat Assistant +51 (MS) |
| Warden | 24 | 22 | 197 (Alliance 328) | Frostwolf Insignia R6 +64, Windreaver Greaves +92 (Alliance) |

Warden's Signet of Vigilance (infeasible) ranks above the pick on all 15 lists. Balanced and Max threat gains are about
1% or less and fairly even; Max survival gains are 5 to 15% of each class's Balanced score and uneven, so the Max
survival order (paladin 2786.5, bear 2074.7, warrior 1893.2) may move. Not measured jointly: the deltas are one slot at
a time from each list.

## The numbers (step 2) and presets (step 3)

Unchanged from pass 47: Max threat bear 5300.5, paladin 5223.8, warrior 4822.7, Warden 3409.2; Balanced paladin
4475.0, bear 3834.7, warrior 3657.7, Warden 2156.0; Max survival paladin 2786.5, bear 2074.7, warrior 1893.2. Step 3
as pass 47.

## Conclusions

- New: tank_fairness-20261206-1 (high, worker fix): re-search every tank list under the new standards 43.
- Retired: -20261126-2 (gold price coverage), moot without a gold line.
- Open findings otherwise unchanged: -20261124-1, -20261105-1, -20261104-2, -20261104-5.
