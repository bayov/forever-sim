# tank_fairness pass 51

Master aae89c250 (last: d20ea619b, pass 50). Due: 21 watched files: the paladin's Phase 0 re-rank (lists,
shortlists, gear sets, the three tankbench requests), a comment in `sim/shaman/talents.go` (Maelstrom Weapon, no
behaviour change) and wording in standards 7, 11, 42 and 43. Sims: tankbench, the three paladin presets x 6 bosses,
3,000 iterations, seeds 1 and 2 (`tools/audit/tank_fairness/bench.sh`, `summary.py`); one variant (Balanced gear
with Max threat's seal and rotation). Bear, warrior and Warden requests and sim code unchanged, so their rows are
pass 50's. Baseline `ref/tank_fairness/summary.tsv`: paladin rows refreshed (seed 1).

No new finding. -20261206-1 resolved (all four tanks now re-searched under standards 43). -20261206-2 still open.

## Same terms (step 1)

| change | reaches a tank preset? | fair? |
|---|---|---|
| paladin three requests wear the re-ranked Phase 0 sets (21f6386ae, round gear_rerank_paladin_1206) | yes | equipment and enchants only (jq diff of every other player field: identical); standards 43 now on all 4 tanks |
| `sim/shaman/talents.go` | no | comment only |
| standards 7, 11, 42, 43 | no | wording; no tank request field depends on it |

Still unequal, already open: paladin has no potion action (-20261105-1); Stoneform only on warrior APLs (-20261124-1).

## The numbers (step 2), seed 1 / seed 2, six-boss mean, own weight

| spec | Max threat | Balanced | Max survival | TPS (Bal) | heal needed (Bal) |
|---|---|---|---|---|---|
| paladin | 5315.3 / 5301.3 | 4400.7 / 4381.5 | 3031.7 / 2978.0 | 2337 | 312 |
| bear | 5274.7 / 5269.8 | 4039.5 / 4006.7 | 2583.2 / 2557.7 | 2544 | 477 |
| warrior | 4876.8 / 4877.2 | 3822.8 / 3821.2 | 2475.3 / 2464.2 | 2187 | 339 |
| Warden | 3393.5 / 3383.5 | 2314.5 / 2304.5 | -185.0 / -214.0 | 1597 | 498 |

Paladin against pass 50 (two-seed means): +98 / -15 / +292. The Balanced loss (about 2 sigma) is the Watchers
signet and skip rulings (round notes: "the small drop comes from the rulings"), not a search miss; the list's
residual ranked deltas are 0 / 4 / 17 (Alliance Max survival 81: Soulforge Pauldrons 53, race table only).

Order: Max threat paladin, bear, warrior, Warden (paladin passes the bear, +36, 0.7%, about 5 sigma); Balanced
paladin, bear, warrior, Warden (paladin 9% over the bear, 15% over the warrior); Max survival paladin, bear, warrior,
Warden (paladin 17% over the bear, was 5%). Past the step-2 bars: paladin Max survival 3005 against the others' mean
1625 and healing needed 312 against 438: the block-value and damage-reduction stack (-20261104-2, mechanics checked,
awaiting user calls (a) block value priced at 0.4 for a x1.6 class, (b) Bulwark on a timer). Warden last everywhere:
class gap by ruling (standards 40). Anniversary logs: warriors main-tank every boss, druids on four, no paladin; the
sim now ranks the paladin first at all three weights. The logs predate the Dec 7 tuning, so the disagreement is
expected and rests on -20261104-2.

## What a preset rewards (step 3), paladin, seed 1 (seed 2 the same order)

| request | w 1/3 | w 1 | w 3 |
|---|---|---|---|
| Max threat | **5315.3** | 4327.0 | 1362.8 |
| Balanced | 4975.8 | **4400.7** | 2675.2 |
| Max survival | 4288.8 | 3974.3 | **3031.7** |
| Balanced gear + Seal of Righteousness (variant) | 5183.8 | 4468.8 | 2324.5 |

Each preset wins its own weight among the three shipped builds, and the three are distinct sets. The variant beats
Balanced at w 1 by 68 / 73 and wins 5 of 6 bosses: -20261206-2 stands (worker fix, most-bosses ruling).

## Open items

- Max survival list (round notes, Open): Defense 321 and hit 7% below caps, a spell-power wrist enchant and Recovery
  on the weapon. With the paladin first by 17% it moves no place; the tank_gear pass owns the list check.
- Leftover scratch: an earlier build in this pass wrote `/tank_fairness/` (build.log, s1, s2: stub outputs) at the
  filesystem root because `$AUDIT_WORK` was unset in that shell; the removal was blocked, so delete it by hand.
