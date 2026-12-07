# Rotations and resources: pass 101

- Master: d20ea619b (last audited 3d9be5f2b). Client 1.60.1.71309. Result: quiet (no new finding).
- Gate: tools/rotopt/* (bis.go, bis_phase0.sh, gear.go, item_pool.json, phase0_content.json, phase0_specs.json): BiS search tooling and data, not rotations.

## What changed (3d9be5f2b..d20ea619b)

| Change | Rotation effect |
|---|---|
| Druid (Balance, Feral, Resto) and Hunter Phase 0 re-ranks, faction/race copies, requests | Equipment only: embedded rotation unchanged in all 18 changed base reqs (jq compare of `.raid.parties[0].players[0].rotation`). Race reqs are deltas without a rotation. |
| tools/rotopt search code and pools | None (tooling). |

- `apl_logic_diff.py 3d9be5f2b d20ea619b`: 0 APL files. No non-test sim `.go` changed. No open finding landed.

## Trinket check (Phase 0 trinkets open item, druid and hunter)

| Build | Worn (old -> new) | APL item lines | Verdict |
|---|---|---|---|
| balance (4 reqs) | 13968, 10455 (unchanged) | 250937 | unchanged since last check |
| feral-cat, -duty-ff | 13965, 19289 -> 10455, 22321 | 4395, 10455 | new on-use 10455 has its line |
| BM, LW, MM (7 reqs) | 10455, 13965 (slot order only) | 10455 | ok |
| survival (3 reqs) | 19289, 13965 -> 22321, 19289 | none | no on-use worn; ok |
| elemental (2 reqs) | 13968, 10455 (unchanged) | none | autocast, unchanged |

Nothing needs re-timing: no rotation in these builds holds a cooldown on a trinket that changed.
