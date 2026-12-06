# Healer fairness pass 45 (2026-12-06, master 6069ef8be)

Result: findings. The raid role's filler (the DPS report's Frost mage) took the re-ranked Phase 0 list, which lowers
every raid healer's carry by 0.11-0.13 with the order unchanged; the page still shows the old raid row
(healer_fairness-20261206-1). Still open: -20261124-1 (new evidence), -20261115-1, -20261104-4.

## What changed (fec6eefac..6069ef8be)

| File | Change | Reaches a healer? |
|---|---|---|
| `orchestration/standards.md` 42, 43 | one item pool, no acquisition budget (no gold line, no infeasible) | not yet: no healer request changed |
| `ui/restoration_shaman/bis/level60_phase0_shaman_restoration{,_alliance}.bis.json` | Five Thunders pieces lose `avail: doubtful` and the step-gold note (ruling of 2026-11-20) | no: notes only, no pick or gear set changed |
| `tools/dps_report/req/mage__frost.json` | 3289048df: 9 slots re-geared on the mage Phase 0 re-rank | yes: it is healbench's raid `-filler` (7 copies) |
| `sim/common/item_sets/item_sets_pve.go` | Bloodmail Regalia's Forever bonuses | no healer request wears it (tank row identical) |

## Same terms

Unchanged since pass 43: level, gear sets (every request on its spec's Phase 0 set), consumables, buffs, race rule,
heal assignments, reaction time and cancelling. The filler is shared by all four raid healers, so it stays equal terms;
the ruling on -20261124-1 keeps it tracking the DPS report's gear.

## Comparison (seed 101, 1,000 it, all 63 cells, `ref/healer_fairness/bench_6069ef8.tsv`)

Mean carry of 7 boss files (mean EHPS).

| Role | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| Tank | Disc 1.341 (572) | Holy priest 1.314 (538) | Druid 1.311 (598) | Shaman 1.300 (520) | Paladin 1.298 (607) |
| Raid | Holy priest 1.703 (297) | Druid 1.605 (296) | Shaman 1.586 (276) | Paladin 1.570 (247) | |

Raid shift against pass 43 (`bench_001cdfc.tsv`): Holy -0.121, druid -0.134, shaman -0.122, paladin -0.111; every raid cell
down, -0.058 (paladin Magmadar) to -0.225 (druid Golemagg). Tank row: all 35 cells identical.

Attribution: same binary with `-filler` = fec6eefac's `mage__frost.json` gives the raid shaman Onyxia 1.226 and Golemagg
3.023, pass 43's cells exactly. So the filler swap is the whole shift (presumably its health or armor against raid damage;
not broken down by slot).

Spread: tank 3.3% (1.298-1.341), raid 8.5% (1.570-1.703). Nobody near the 15% flag. Both rankings unchanged.

## Against the logs

Unchanged: the boss files have no healing by class (-20261104-4). Composition per kill (priest 5.1, shaman 3.0, paladin 1.7,
druid 1.2 of 11) puts priests first, as the sim does.

## Roles

Unchanged: tank presets benched in the tank role, raid presets in the raid role, each file at its own length.

## Findings

- New: healer_fairness-20261206-1 (medium, orchestrator fix): `ui/dps_report/data/heal_builds.json` shows the raid row
  1.8244 / 1.739 / 1.708 / 1.6811; the bench now gives 1.703 / 1.605 / 1.586 / 1.570. Regenerate the healer rows.
- -20261124-1: evidence added (second filler re-gear, same mechanism, per the ruling).
