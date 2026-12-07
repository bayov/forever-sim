# Healer fairness pass 49 (2026-12-07, master 86100bc47)

Result: quiet (no new finding). Both priests now wear Phase 0 lists re-ranked on the shortlist process, so all five healer specs
share one gear method and healer_fairness-20261207-1 is resolved. The re-rank kept the priests' picks and changed only enchants and
the Holy wand, so they move within noise and both rankings keep their order. Still open: -20261207-2 (now only the druid, shaman and
paladin lists, which hold the skipped items out), -20261206-1 (the page is stale), -20261124-1, -20261115-1 and -20261104-4.

## What changed (aae89c250..86100bc47, 12 watched files)

| File | Change | Reaches a healer? |
|---|---|---|
| `ui/healing_priest/bis`, `gear_sets` (Disc, Holy) | shortlist re-rank (e6ce6f1f0, 11148d47d, 1235c99bb): same picks, Greater Stats on the Disc chest, Greater Defense on the Holy back, the Holy wand | via the requests |
| `tools/healbench/req/priest_{discipline,holy,holy_raid}.json` | the re-ranked lists; each equals its gear set (17 items, checked) | yes, the three priests |
| `sim/shaman/talents.go` | no Flurry from an item's on-hit strike crit; Maelstrom Weapon multiplies Concussion | no (Enhancement only; the shaman cells re-ran identical) |

## Same terms

Level, professions, consumable tier, buffs, race rule, heal assignments, reaction time and cancelling are unchanged and equal for
all nine requests (as pass 48). Gear method: all five specs now wear shortlist re-ranks. The priests' round merged the 12-07
"skipped items count" ruling first (f68f1d4f9, 11:27 UTC), so they rank on the full pool and keep Belt of the Archmage (18405)
legitimately. The druid, shaman and paladin lists predate that ruling and held the skipped items out. That gap is the rest of
-20261207-2.

## Comparison (seed 101, 1,000 it, all 63 cells, `ref/healer_fairness/bench_86100bc.tsv`)

| Role | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| Tank | Disc 1.341 | Druid 1.326 | Shaman 1.322 | Paladin 1.318 | Holy priest 1.316 |
| Raid | Holy priest 1.701 | Druid 1.591 | Shaman 1.587 | Paladin 1.583 | |

| Request | pass 48 | pass 49 | cells |
|---|---|---|---|
| Disc tank | 1.341 | 1.341 | 6 of 7 moved, -0.011 (Magmadar) .. +0.011 (Chromaggus) |
| Holy tank | 1.314 | 1.316 | 6 of 7 moved, -0.002 .. +0.007 |
| Holy raid | 1.703 | 1.701 | 7 of 7 moved, -0.008 .. +0.005 |
| the other six requests | | identical | 42 cells |

Spread: tank 1.9% (1.316-1.341), places 2-5 within 0.010. Raid 7.5% (1.583-1.701), places 2-4 within 0.008. No healer is 15% ahead
or behind. The raid Holy priest's 0.11 lead is the one wide gap, and it matches the logs' priest share.

## Against the logs

No change. The boss files have no healing by class (-20261104-4). The composition (priest 5.1, shaman 3.0, paladin 1.7, druid 1.2
of 11) puts priests first, as the sim does in the raid role.

## Roles

No change. Tank presets run in the tank role and raid presets in the raid role, each file at its own length.

## Findings

- Resolved: -20261207-1 (the priests are re-ranked; all five share the method).
- -20261207-2: half done; open for the druid, shaman and paladin lists.
- -20261206-1: still open; `heal_builds.json` unchanged.

## Notes for the next pass

healbench is `./tools/healbench`, built with `go build --tags=with_db` inside the `tools/audit/build_cli.sh` tree. The full
63-cell bench takes about 16 minutes.
