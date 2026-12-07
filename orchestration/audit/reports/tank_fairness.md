# tank_fairness pass 52

Master 86100bc47 (last: aae89c250, pass 51). Due: 1 watched file, `sim/shaman/talents.go`: Flurry no longer
procs off an item's proc-strike crit under Forever (ec95bcc0e, user's Brain Hacker logs) and Maelstrom Weapon's
Lightning Bolt bonus multiplies Concussion instead of adding (86e2e0f32). Both are equal shaman rules; Maelstrom
Weapon is an Enhancement talent. Sims: tankbench, the three Warden presets x 6 bosses, 3,000 iterations, seed 1
(`tools/audit/tank_fairness/bench.sh`, `summary.py --tsv`). Paladin, bear and warrior requests and sim code
unchanged, so their rows are pass 51's. Baseline `ref/tank_fairness/summary.tsv`: Warden rows refreshed (seed 1).

No new finding. Open: -20261206-2 (paladin Balanced seal), -20261124-1 (Stoneform only on warrior APLs),
-20261105-1 (paladin potion action), -20261104-2 (paladin damage taken; user calls). Not re-checked this pass:
no paladin, warrior or Warden request changed.

## Same terms (step 1)

| change | reaches a tank preset? | fair? |
|---|---|---|
| Flurry: no proc off a SpellFlagSuppressEquipProcs strike's crit (Forever) | Warden only, through any proc-strike item | equal rule, logged in game |
| Maelstrom Weapon damage as its own multiplier | no (Enhancement talent, Lightning Bolt) | n/a |

## The numbers (step 2), Warden, seed 1, six-boss mean, own weight

| preset | pass 51 | pass 52 | delta | ± (each) |
|---|---|---|---|---|
| Max threat (w 1/3) | 3393.5 | 3405.8 | +12.3 | 3.7 |
| Balanced (w 1) | 2314.5 | 2316.8 | +2.3 | 6.5 |
| Max survival (w 3) | -185.0 | -182.7 | +2.3 | 17 |

TPS +0.4% at Max threat, DTPS and healing needed flat. All within about 2.4 sigma; the shifted random stream
can explain it. Ranking at every weight unchanged: paladin, bear, warrior, Warden (pass 51 table in
`orchestration/fairness_tanks.md`).

## What a preset rewards (step 3)

Unchanged from pass 51: each Warden preset leads at its own weight; the paladin's Balanced seal question
stays with -20261206-2.
