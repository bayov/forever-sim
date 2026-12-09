# Healer fairness pass 51 (2026-12-09, master 53e763eba)

Result: quiet (no new finding, no re-sim). The one watched change, `orchestration/standards.md`, only records that the
user's logs settled five assumptions (Rage k and off-hand factor, the spell GCD under haste, live DoT/channel ticks, the
Ferocious Bite miss refund); none is a healer rule change and none moves sim code. Still open: -20261207-2, -20261124-1,
-20261115-1 and -20261104-4.

## What changed (cf33db416..53e763eba, 49 files)

| File | Change | Reaches a healer? |
|---|---|---|
| `orchestration/standards.md` 23, 27, 28 | wording: assumptions settled by logs 2026-12-09, leave the report | no: the rules the sim runs are the same |
| `sim/hunter`, `sim/warrior` tests; `ui/hunter`, `ui/warrior` presets | test expectations, DPS presets | no |
| `tools/dps_report`, `ui/dps_report/data`, spec_assumptions.md, notes, wiki | the report's assumption rows | no healer page data |

No change under `tools/healbench/`, the healer presets or gear sets, `heal_builds.json`, or non-test sim code, so every
healbench cell equals pass 50's (`ref/healer_fairness/bench_a557c7f.tsv`).

## Same terms

Unchanged and equal for all nine requests (as pass 50): level, professions, consumable tier, buffs, race rule, heal
assignments, reaction time and cancelling. Gear method as pass 50 (-20261207-2).

## Comparison (pass 50's bench, seed 101, 1,000 it, carried)

| Role | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| Tank | Disc 1.341 | Shaman 1.328 | Druid 1.326 | Paladin 1.318 | Holy priest 1.316 |
| Raid | Holy priest 1.701 | Shaman 1.592 | Druid 1.591 | Paladin 1.583 | |

Spread: tank 1.9%, raid 7.5%; no healer 15% ahead or behind. The raid Holy priest's lead fits the logs' priest share.

## Roles

Unchanged: tank presets benched only in the tank role, raid presets only in the raid role, each file at its own length.
