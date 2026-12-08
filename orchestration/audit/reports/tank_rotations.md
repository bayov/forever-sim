# tank_rotations pass 51

Master a557c7f2e (since 27934e88d), 2026-12-08. Client not checked by this pass.

## What changed (gate: 21 watched files)

| Change | Tank effect |
|---|---|
| 6b12ca689 Forever: no 1% spell miss floor | none measurable on the Warden (bisect) |
| 65cedfe2c item proc hits: no Judgement of Wisdom mana, no Dragonbreath Chili | Warden loses mana: Max threat Chromaggus -324 (see finding) |
| 808b16247 Holy Strength 10 ms after the hit; 91bf59051 Juju Flurry; e77f3b718 Rage potions | none on the Warden (bisect bit-identical) |
| shaman_warden_balanced request: 21532 -> 20154 (re-rank) | gear only |
| bear Alliance / Horde gear copies, bis lists | no tankbench request wears them |
| sim/druid/thistle_tea.go: bears can't drink it | no bear request drinks it |

No tank APL, rotopt tank template, encounter, tankbench or tankscore change.

## Baseline (all 91 rows re-run, 1,000 iterations, default seed) vs the last summary

Scoring means at the preset's weight; full table in `ref/tank_bench/summary.tsv`.

| Request | old | new | SafeDPS |
|---|---|---|---|
| druid_bear_balanced | 4048.8 | 4055.8 | 2676 -> 2680 |
| druid_bear_max_survival | 2628.0 | 2624.8 | 1949 -> 1955 |
| druid_bear_max_threat | 5290.2 | 5275.3 | 3024 -> 3023 |
| paladin_protection_balanced | 4415.7 | 4408.7 | 2630 -> 2628 |
| paladin_protection_max_survival | 3044.7 | 3075.5 | 2219 -> 2231 |
| paladin_protection_max_threat | 5307.7 | 5321.3 | 2900 -> 2903 |
| shaman_warden_balanced | 2312.2 | 2226.3 | 1828 -> 1776 |
| shaman_warden_max_survival | -112.3 | -173.8 | 1605 -> 1594 |
| shaman_warden_max_threat | 3409.0 | 3308.8 | 2036 -> 1992 |
| warrior_protection_balanced | 3822.5 | 3834.5 | 2406 -> 2409 |
| warrior_protection_max_survival | 2475.3 | 2492.7 | 1853 -> 1868 |
| warrior_protection_max_threat | 4873.5 | 4871.7 | 2764 -> 2765 |

Non-Warden rows move by single-boss amounts around two errors (random-stream shifts from the proc and miss-floor
changes; means within +-31). The Warden rows move for real: Max threat Chromaggus 2624 -> 2291 (± 10), Golemagg -77,
Broodlord -94, Ragnaros -117; Balanced Chromaggus -320, Golemagg -115, Magmadar -99. Bisected (6 builds, Max threat,
3,000 iterations): all of it lands at 65cedfe2c, and turning Judgement of Wisdom off in the request removes the
difference (chili off doesn't), so it is the settled JoW rule cutting the Warden's mana. Not a finding in itself
(a ruling from the user's logs); its rotation consequence is.

## Rotation lines tried (Warden, paired, B minus preset, scoring mean)

| Change | Preset | 1k | 3k seed 1 | 3k seed 2 |
|---|---|---|---|---|
| Lightning Shield only at mana >= 50% | Balanced | | +30.4 ± 5.4 | +31.3 ± 5.6 |
| same | Max threat | | +27.2 ± 2.2 | +25.7 ± 2.2 |
| same | Max survival | | +5.1 ± 9.1 | -0.2 ± 8.7 |
| Lightning Shield at >= 30% / 70% | Balanced | | +22.8 / +27.6 | +22.2 / +27.6 |
| drop Lightning Shield | Balanced | +48.6 ± 15.8 | +29.7 ± 9.0 | +18.0 ± 8.2 |
| drop Lightning Shield | Max threat | +0.1 ± 7.2 | | |
| Fire Nova floor 0.4 -> 0.6 | Max threat | +9.1 ± 4.3 | +5.6 ± 2.5 | +5.4 ± 2.6 |
| Fire Nova floor 0.4 -> 0.6 / 0.2 | Balanced | -6.3 / -18.5 | | |
| fire totem window -20 s / +20 s | both | within 1.3 to 4 | | |

## Findings

New: tank_rotations-20261208-1 (high): the Warden's Lightning Shield line wants a 50% mana floor, Balanced +1.4%,
Max threat +0.8%. Open findings not re-tested (no warrior, paladin or bear request or APL changed). The Windfury
timing open item (pass doc) is still not done.
