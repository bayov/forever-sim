# Healer fairness pass 52 (2026-12-09, master bdc5bc098)

Result: quiet (no new finding, no re-sim). The one watched change, `orchestration/standards.md` 23, reworks warrior and
bear Rage from damage taken (D after all our damage taken multipliers; 0.57 from attackers that use mana). Its code
(`sim/core/rage.go`, `UsesMana` on targets in `target.go`/`unit.go`/`common.proto`) only feeds Rage. Still open:
-20261207-2, -20261124-1, -20261115-1 and -20261104-4.

## What changed (55c54a4ed..bdc5bc098)

| File | Change | Reaches a healer? |
|---|---|---|
| `orchestration/standards.md` 23 | Rage from damage taken: all our modifiers, mana-user factor 0.57 | no: Rage only |
| `sim/core/rage.go`, `target.go`, `unit.go`, `proto/common.proto` | that rule, `uses_mana` target flag | no: no healer uses Rage |
| `sim/warrior`, `sim/warlock/pet.go`, tests | DPS class code | no: the raid filler is the Frost mage |
| `tools/dps_report`, `ui/dps_report/data` | report re-sims | no healer page data |

No change under `tools/healbench/`, the healer presets or gear sets, `heal_builds.json`, or the raid filler
(`tools/dps_report/req/mage__frost.json`), so every healbench cell equals pass 50's (`ref/healer_fairness/bench_a557c7f.tsv`).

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
