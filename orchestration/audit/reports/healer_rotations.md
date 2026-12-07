# healer_rotations pass 43 (master d20ea619b, 2026-12-07)

Result: **quiet**. Last audited 3d9be5f2b.

## What changed

Watched files: the Restoration druid and shaman Phase 0 gear re-rank (1478d1f80, 9b910ab67 and the
`ui/restoration_{druid,shaman}` bis/shortlist/gear_sets files). The four resto healbench requests
(`druid_restoration{,_raid}`, `shaman_restoration{,_raid}`) changed only their `equipment` (items and
enchants: druid Arcanum of Focus head, Staff of Metanoia + Spellblasting, Thick Armor Kit for Mystic Rugged
on chest; shaman five slots plus Enchant Cloak - Resistance). No APL line, `sim/**`, encounter file,
`tools/healbench/main.go` or the raid filler changed.

## Baseline

`tools/audit/healer_rotations/baseline.sh`, 1,000 it, default seed, `-carry`. 35 of 63 rows byte-identical
(all paladin and priest rows); the 28 resto druid and shaman rows moved, as the gear change explains.

| request | mean carry delta | largest | mana left at the end |
|---|---|---|---|
| druid_restoration (tank) | +0.014 | magmadar +0.034, chromaggus +0.021 | about -750 (less Intellect) |
| druid_restoration_raid | -0.014 | magmadar -0.075, ragnaros -0.051, onyxia +0.036 | about -800 |
| shaman_restoration (tank) | +0.023 | chromaggus +0.088 (mana 723 -> 1479, tank deaths 5.4% -> 0.6%) | about +850 |
| shaman_restoration_raid | +0.001 | vaelastrasz +0.039, broodlord -0.028 | about +850 |

The druid raid drop looked large, so I A/B'd the old and new equipment (request at 3d9be5f2b vs master), 4,000 it,
raid role, same seed:

| boss | old | new | delta |
|---|---|---|---|
| onyxia | 1.125 | 1.145 | +0.020 |
| broodlord | 1.049 | 1.044 | -0.005 |
| chromaggus | 1.326 | 1.333 | +0.007 |
| golemagg | 2.854 | 2.885 | +0.031 |
| magmadar | 2.096 | 2.061 | -0.035 |
| ragnaros | 1.483 | 1.474 | -0.009 |
| vaelastrasz | 1.278 | 1.283 | +0.005 |

Mean +0.002: the new list is even for the raid druid, and the 1,000-it Magmadar/Ragnaros drops were mostly noise.
Gear picks (e.g. Thick Armor Kit over Mystic Rugged on a healer's chest) are `healer_gear`'s to judge.

No healer runs out of mana before its fight ends at the boss files' lengths. Druid tank Vaelastrasz OOM moved from
95 to 88 s, but the fight is 17 s.

## Rotation lines

No APL changed since pass 42, so I tried no new one-line changes. The open findings stand as filed.

`ref/healer_bench/summary.tsv` was re-based on this run.
