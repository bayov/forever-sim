# Healer fairness pass 46 (2026-12-06, master ba4bd132d)

Result: quiet. The Dec 7 hotfix rows' exact values for Holy Shock's heal and Oath of Light move only the tank paladin,
1.298 -> 1.299 (now tied with the shaman's 1.300); the other 57 cells are identical to pass 45. Still open: -20261206-1
(the page's raid row is stale), -20261124-1, -20261115-1, -20261104-4.

## What changed (6069ef8be..ba4bd132d)

| File | Change | Reaches a healer? |
|---|---|---|
| `sim/paladin/holy_shock.go` | heal base points from hotfix push 114623 (137 / 187 / 276 / 384) instead of x1.2 | yes, both paladins (rounding only: 114 -> 137 is x1.2018, 156 -> 187 x1.1987) |
| `sim/paladin/holy_talents.go` | Oath of Light per-level from the rows (10 / 2.9167 / 5.75) instead of x1.5 | the tank paladin only (no Oath line in the raid preset); effect 1 is 2.875 -> 2.917 |
| `sim/paladin/holy_shield.go`, `seal_of_fury.go` | Protection / Retribution tuning | no healer request |
| `sim/priest/talents.go` | Improved Mind Flay rank 2 25% -> 35% | no: Shadow talent, no healer request takes it |
| `sim/shaman/talents.go` | item proc hits give no Maelstrom Weapon stack | no: Enhancement talent |
| `sim/core/buffs.go`, `debuffs.go` | Trueshot Aura / Hunter's Mark lower ranks; set proc aura dedup | no healer request or filler wears these |

No healbench request, `tools/healbench/main.go`, boss file or the raid filler (`mage__frost.json`) changed.

## Same terms

Unchanged since pass 45: level, gear sets, consumables, buffs, race rule, heal assignments, reaction time, cancelling,
the shared raid filler.

## Comparison (seed 101, 1,000 it, all 63 cells, `ref/healer_fairness/bench_ba4bd13.tsv`)

Mean carry of 7 boss files.

| Role | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| Tank | Disc 1.341 | Holy priest 1.314 | Druid 1.311 | Shaman 1.300 | Paladin 1.299 |
| Raid | Holy priest 1.703 | Druid 1.605 | Shaman 1.586 | Paladin 1.570 | |

Changed cells (tank paladin, carry pass 45 -> 46): Onyxia 1.461 -> 1.462, Brood 1.042 -> 1.043, Chromaggus 0.944 -> 0.941,
Magmadar 2.097 -> 2.102, Ragnaros 0.633 -> 0.634, Vaelastrasz 0.922 -> 0.924; Golemagg identical. The raid paladin's 7 cells
are identical (the Holy Shock rounding doesn't move them at 1,000 it). Spread: tank 3.2%, raid 8.5%; both orders unchanged
(tank shaman and paladin a tie inside noise).

## Against the logs

Unchanged: no healing by class in the boss files (-20261104-4); composition (priest 5.1, shaman 3.0, paladin 1.7, druid 1.2
of 11) puts priests first, as the sim does.

## Roles

Unchanged: tank presets in the tank role, raid presets in the raid role, each file at its own length.

## Findings

- No new finding.
- -20261206-1: still open; `heal_builds.json` still shows the raid row 1.8244 / 1.739 / 1.708 / 1.6811 (bench 1.703 / 1.605 /
  1.586 / 1.570). The tank paladin's +0.001 is inside the page's rounding, not worth a finding of its own.
