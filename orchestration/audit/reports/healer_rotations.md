# healer_rotations pass 45 (master 86100bc47, 2026-12-07)

Result: **quiet**. Last audited aae89c250.

## What changed

Watched files: the Priest Phase 0 gear re-ranks (e6ce6f1f0, 11148d47d, 1235c99bb: `ui/healing_priest` bis, shortlist
and gear_sets, and the healbench requests `priest_discipline` (one chest enchant, 1254966 -> 1891) and
`priest_holy{,_raid}` (back enchant 1888 -> 884, wand 15283 suffix 990228 -> 22408)). Engine: `sim/core/spell_outcome.go`
(Windfury Totem's strike is a special under Forever, 105545876) and `sim/shaman/talents.go` (Flurry from item procs,
Maelstrom Weapon multiplicative damage; ec95bcc0e, 86e2e0f32), all melee/Enhancement paths no healer, the bench tank
or the Frost mage filler reaches. No APL line, encounter file, `tools/healbench/main.go` or filler request changed.

## Baseline

`tools/audit/healer_rotations/baseline.sh`, 1,000 it, default seed, `-carry`. 42 of 63 rows byte-identical (every
druid, paladin and shaman row); the 21 priest rows moved, as the gear change explains, none by 0.02 carry.

| request | carry delta range | notes |
|---|---|---|
| priest_discipline (tank) | -0.011 to +0.011 | mana left +70 to +140 a row; Chromaggus 0.902 -> 0.913, OOM 103 -> 104 s |
| priest_holy (tank) | -0.002 to +0.007 | mana within 70; Chromaggus 0.938, OOM 109 s of 115 (unchanged) |
| priest_holy_raid | -0.008 to +0.005 | mana within 15 |

No floor verdict flipped. The known mana failures stand: Holy priest tank Chromaggus (-20261125-1) and Discipline
tank Chromaggus (-20261104-2) still run dry before 115 s; the new lists change neither. Ragnaros tank rows (84-91%
deaths) are the encounter's known unhealable state.

## Rotation lines

No APL changed since pass 44, so I tried no new one-line changes. The open findings stand as filed.

`ref/healer_bench/summary.tsv` was re-based on this run.
