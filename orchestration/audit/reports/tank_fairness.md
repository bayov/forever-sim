# tank_fairness pass 47

Master d7ac19d25 (last: 001cdfc3c, pass 46). Due: 8 watched files changed (gate.py). Re-benched the two changed
tank requests plus paladin Max threat as a control, six scoring bosses, 1,000 iterations, seed 1 (tankbench built
with `-tags with_db`). Every other preset's rows are pass 46's; no tank sim code changed in the range.

Quiet: no new finding; one resolved (-20261205-2).

## What changed (step 1, same terms)

| change | reaches a tank preset? | fair? |
|---|---|---|
| f370c4102 paladin Balanced: Seal of Fury (was Righteousness), request, APL, presets.ts | yes, -15.5 at w 1 | user ruling 2026-12-05 (seal that wins most bosses), equal |
| 9ae8506d7 bear Max threat: template drops the dead Lacerate keep-up line (druid_tank.go, APL, request) | no: all 6 boss rows identical to pass 46 | equal |
| d3a6d1874 Shadowmeld no longer stealth (sim/druid/prowl.go, ravage.go) | no (cat only; no tank casts Ravage or Pounce) | n/a |

Paladin Balanced against Max threat after the change: a JSON diff shows only the seal (primarySeal and the 20293 ->
20423 spell ids in the APL); consumables, gear, race, buffs unchanged, so it stays on the same terms as the others.

## The numbers (step 2), six-boss mean at each preset's own weight

| preset | pass 46 | pass 47 | ± |
|---|---|---|---|
| paladin Balanced | 4490.5 | 4475.0 | 10.5 |
| paladin Max threat | 5223.8 | 5223.8 | 7.5 |
| bear Max threat | 5300.5 | 5300.5 | 10.1 |

Per boss, paladin Balanced (score / TPS / healing needed): Broodlord 3850 / 2360 / 470, Chromaggus 3112 / 2262 / 614,
Golemagg 4525 / 2314 / 162, Magmadar 4779 / 2337 / 109, Onyxia 5010 / 2469 / 106, Vaelastrasz 5574 / 2533 / 461.

Ranking unchanged: Max threat bear 5300.5, paladin 5223.8, warrior 4822.7, Warden 3409.2; Balanced paladin 4475.0
(17% over the bear's 3834.7), warrior 3657.7, Warden 2156.0; Max survival paladin 2786.5, bear 2074.7, warrior
1893.2. The spreads and their explanations are pass 46's (see orchestration/fairness_tanks.md); the logs comparison
is unchanged as no damage-taken or class rule moved.

## What a preset rewards (step 3), paladin, six-boss mean per weight column

| build | w 1/3 | w 1 | w 3 |
|---|---|---|---|
| Max threat (SoR) | **5223.8** | 4490.5 | 2291.0 |
| Balanced (SoF) | 5064.5 | 4475.0 | 2705.7 |
| Max survival (pass 46) | | | **2786.5** |

Max threat and Max survival win their own weights. At w 1 the Max threat build is +15.5 (about 1.5 sigma) over
Balanced, all of it Vaelastrasz; the 2026-12-05 ruling picks the seal by boss count (Fury 4 of 6), not the mean, so
this is settled, not a finding. The three presets are now distinct builds (Balanced differs from Max threat by the
seal; its gear is still Max threat's, the Phase 0 re-search at w 1 remains the worker's open item).

## Conclusions

- Resolved: tank_fairness-20261205-2 by f370c4102 (user ruling).
- Open findings unchanged: -20261126-2, -20261124-1, -20261105-1, -20261104-2 and the older user-ruling items.
- Housekeeping: an earlier command in this pass built into `/tank_fairness/` (unset `$AUDIT_WORK`); the binary was
  moved, but the stray directory `/tank_fairness` (outside the repo, scratch only) was left for a person to delete.
