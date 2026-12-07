# Rotations and resources: pass 100

- Master: 3d9be5f2b (last audited ba4bd132d). Client 1.60.1.71309. Result: quiet (no new finding).
- Gate: tools/rotopt/phase0_content.json (one line: Highlander's Lizardhide Shoulders, Alliance, doubtful).

## What changed (ba4bd132d..3d9be5f2b, 19 commits)

| Change | Commits | Rotation effect |
|---|---|---|
| Rogue Phase 0 re-ranks (all six builds), Alliance race copies | cec2e2d47..d3f25134a | Equipment only: rotations byte-identical in every base req; new race reqs carry their base build's rotation. |
| phase0_content.json: one new item row | 989fa352a | None. |
| Speedy Racer Goggles | 3d9be5f2b | Gear data only. |

- `apl_logic_diff.py ba4bd132d origin/master`: 0 APL files. No non-test sim `.go` changed. Standards and ledger unchanged.

## Trinket check (Phase 0 trinkets open item, rogue)

New trinkets: Heart of Wyrmthalak (22321, proc) in all six; Chained Essence of Eranikus (10455, on-use, 10 min) in Mutilate and Subtlety.

| Build | Worn | APL trinket lines | Shared run (20k) |
|---|---|---|---|
| mutilate, subtlety | 22321, 10455 | 21180, 13965 (neither worn) | 10455 fires once per fight by autocast (20000 casts / 20000 it) |
| combat-daggers | 13965, 22321 | 21180, 10455 | 13965 fires once per fight |
| combat-swords | 22321, 19289 | 21180, 10455 | no on-use worn; lines inert |
| seal-fate-daggers/swords | 22321, 13965 | 21180, 13965 | 13965 fires |

The on-use trinket fires at the pull in every build, explicit or autocast, so no DPS is lost. The lines naming
unworn items are inert (each carries the "without the trinket ignore the warning" note). Rogue APLs hold no cooldown
for the trinket, so nothing needs re-timing.

## Optional

- Cosmetic: Mutilate and Subtlety could name 10455 in their on-use line instead of 13965. Same timing (pull), so 0 DPS; not measured.

## Open items

Unchanged from pass 99 (see passes/rotations.md). The Phase 0 trinket item is done for rogue on these gear sets.
