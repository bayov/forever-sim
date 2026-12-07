# Healer fairness pass 47 (2026-12-07, master d20ea619b)

Result: findings. The Restoration druid and shaman healbench requests took the 1206 Phase 0 re-rank (item pool and
shortlist); the Holy paladin and both priests did not, and that gear gap alone reorders tank healers 2-4
(healer_fairness-20261207-1, high). Still open: -20261206-1 (page stale, now for the tank druid and shaman too),
-20261124-1, -20261115-1, -20261104-4.

## What changed (3d9be5f2b..d20ea619b)

| File | Change | Reaches a healer? |
|---|---|---|
| `tools/healbench/req/druid_restoration{,_raid}.json` | 10 items / enchants from the re-ranked list (1478d1f80, 9b910ab67) | yes, both druids |
| `tools/healbench/req/shaman_restoration{,_raid}.json` | 6 items / enchants from the re-ranked list (b27b63e31, 8b99af933) | yes, both shamans |
| `ui/restoration_{druid,shaman}/bis`, `gear_sets` | the re-ranked lists, shortlists, Alliance shaman copy | via the requests above |
| `tools/tankbench/req/druid_bear_*.json` | bear gear | no (the bench tank is the warrior) |

No sim code, `tools/healbench/main.go`, healscore, boss file, the raid filler (`mage__frost.json`) or the bench tank changed.
Each of the nine requests equals its spec's `level60_phase0_*.gear.json` (checked with jq); tank and raid requests of a
spec wear the same gear.

## Same terms

Unchanged but gear: level, consumables, buffs, race rule, heal assignments, reaction time, cancelling, the shared filler.
Gear is now uneven in method: druid and shaman on the 1206 re-rank, paladin and priests on their 12-05 lists
(`ui/holy_paladin/bis`, `ui/healing_priest/bis` last at 0c9658322). Standards 43 asks for the same pool and rules for
all; this is a re-rank round in progress (the tank pass notes the same state for paladin and bear), but until it ends
the ranking compares two gear methods.

## Comparison (seed 101, 1,000 it, all 63 cells, `ref/healer_fairness/bench_d20ea61.tsv`)

Mean carry of 7 boss files. Built with `go build --tags=with_db` (without the tag every request panics on the tank's
Helm of Valor, a hidden item). The 35 cells of unchanged requests re-ran identical to pass 46 (priest_holy's 14 cells
were copied from `bench_ba4bd13.tsv` after 3 of them re-ran identical).

| Role | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| Tank | Disc 1.341 | Druid 1.326 | Shaman 1.322 | Holy priest 1.314 | Paladin 1.299 |
| Raid | Holy priest 1.703 | Druid 1.591 | Shaman 1.587 | Paladin 1.570 | |

| Request | pass 46 | pass 47 | largest cell move |
|---|---|---|---|
| druid tank | 1.311 | 1.326 | Magmadar +0.034, Chromaggus +0.021, Ragnaros EHPS 537 -> 577 |
| druid raid | 1.605 | 1.591 | Magmadar -0.075, Ragnaros -0.051, Onyxia +0.036 |
| shaman tank | 1.300 | 1.322 | Chromaggus +0.088 |
| shaman raid | 1.586 | 1.587 | Vaelastrasz +0.039, Brood -0.028 |

Spread: tank 3.2% (1.299-1.341), raid 8.5% (1.570-1.703). Tank places 2-4 lie within 0.012; the raid druid and shaman tie
(0.004). The re-rank lifts both tank presets and leaves the raid ones flat or lower, as one list serves both roles.

## Against the logs

Unchanged: no healing by class in the boss files (-20261104-4); composition (priest 5.1, shaman 3.0, paladin 1.7, druid 1.2
of 11) puts priests first, as the sim does in the raid role.

## Roles

Unchanged: tank presets in the tank role, raid presets in the raid role, each file at its own length.

## Findings

- New: healer_fairness-20261207-1 (high): re-rank asymmetry, druid and shaman vs paladin and priests.
- -20261206-1: still open; `heal_builds.json` unchanged since a1409d3ca, now stale for the tank druid (1.3111 vs 1.326)
  and shaman (1.2997 vs 1.322) as well as the raid row.
