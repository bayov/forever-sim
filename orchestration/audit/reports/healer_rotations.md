# healer_rotations pass 44 (master aae89c250, 2026-12-07)

Result: **quiet**. Last audited d20ea619b.

## What changed

Watched files: the Holy paladin Phase 0 gear re-rank (072a86888, 2e9158975: `ui/holy_paladin` bis, shortlist and
gear_sets) and `sim/shaman/talents.go` (ceca6a3de, a comment about wowsims/forever on Maelstrom Weapon only, no code).
The two paladin healbench requests (`paladin_holy{,_raid}`) changed only their `equipment` items and enchants
(checked with `jq 'del(..|.items?)'`: identical otherwise). No APL line, other `sim/**` code, encounter file,
`tools/healbench/main.go` or the raid filler (`tools/dps_report/req/mage__frost.json`) changed.

## Baseline

`tools/audit/healer_rotations/baseline.sh`, 1,000 it, default seed, `-carry`. 49 of 63 rows byte-identical
(every druid, priest and shaman row); the 14 Holy paladin rows moved, as the gear change explains. The old paladin
requests (from d20ea619b) re-simmed on this master reproduce the old ref rows exactly, so the gear is the whole move.

| request | mean carry delta | largest | mana left at the end |
|---|---|---|---|
| paladin_holy (tank) | +0.019 | chromaggus +0.030, magmadar +0.030 | about -150 (chromaggus +147) |
| paladin_holy_raid | +0.013 | ragnaros +0.036, broodlord +0.029, onyxia -0.011 | about -140 |

No row moved by 0.02 carry in the wrong direction; the new list is a small gain for both paladin presets. Gear picks
are `healer_gear`'s to judge.

No healer runs out of mana before its fight ends at the boss files' lengths (paladin tank Chromaggus OOM 149 s
against 115 s, unchanged in kind). Paladin tank Ragnaros deaths (81% tank) are the encounter's known
unhealable state, as before.

## Rotation lines

No APL changed since pass 43, so I tried no new one-line changes. The open findings stand as filed.

`ref/healer_bench/summary.tsv` was re-based on this run.
