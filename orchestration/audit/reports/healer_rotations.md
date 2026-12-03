# healer_rotations: pass 35, master 39c0f8df0 (2026-12-03)

Since 3154d8c4e: Blizzard's Dec 1 hotfixes (08ddfa19d: 15 health a Stamina point above 20, +25% healing
potions, food and drink), Genesis on Hurricane and Tranquility (23e7db886), Chastise in Shadowform (c071d1819),
Chain Lightning spends Clearcasting (3ad9ef6b0), Fengus' Ferocity spell power, Innervate/Energized scale MP5
(ed1df1d51), Troll Regeneration/Stoneform, outdoor mob damage (leveling only). No healer APL, healbench request,
encounter file or healbench main.go changed. No request casts Tranquility, so Genesis doesn't reach the druids.

## Baseline
`tools/audit/healer_rotations/baseline.sh`, 1,000 it, default seed, all 63 rows: 63 moved, all up, mean +0.247.

| group | rows | carry change vs ref | deaths |
|---|---|---|---|
| raid-role, 4 requests | 28/28 | +0.215 to +0.724 (priest_holy_raid Golemagg 2.516 -> 3.240) | other deaths 6-14% -> 0-2.5% |
| tank-role, 5 requests | 35/35 | +0.027 to +0.297 (paladin_holy Magmadar 1.710 -> 2.007) | Broodlord/Vael tank deaths 12-57% -> 1-13% |

Still failing at the fight's own length: Disc tank Chromaggus OOM 103 s (0.902), Holy priest tank Chromaggus
OOM 109 s (0.939, other deaths 7.0%), paladin_holy Chromaggus tank deaths 28.5%, every tank healer on Ragnaros
(tank deaths 88-95%).

Cause confirmed by healbench built at 08ddfa19d^ vs 08ddfa19d: shaman_restoration Onyxia 1.292 -> 1.476,
priest_holy Chromaggus 0.908 -> 0.939, priest_holy_raid Golemagg 2.516 -> 3.240, druid_restoration_raid
Onyxia 0.945 -> 1.244 (master 1.483 / 0.939 / 3.240 / 1.244). New finding 20261203-1 (low, accept).
New ref/healer_bench/summary.tsv written from this run.

## Rotation lines
No rotation line changed. Re-measured the open Wild Growth gate (20261115-1) on the new scale, paired, 1,000 it:

| boss | now | gate x0.75 |
|---|---|---|
| onyxia | 1.244 | 1.252 |
| broodlord | 1.132 | 1.132 |
| chromaggus | 1.440 | 1.460 |
| golemagg | 3.060 | 3.051 |
| magmadar | 2.226 | 2.258 |
| ragnaros | 1.608 | 1.629 |
| vaelastrasz | 1.372 | 1.398 |

Mean +0.014, wins 5 of 7; still worth taking. Open findings 20261202-1 (overtaken), 20261125-1, 20261124-1,
20261118-1, 20261115-1, 20261104-2 are not fixed; updates noted under each.
