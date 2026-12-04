# tank_fairness pass 42

Master 30f899428 (last: 371d54dfb; pass 41 simmed 39c0f8df0). Due: 2 watched files, `ui/tank_warrior/apls/leveling_plan_prot.json`
and `ui/tank_warrior/presets.ts` (241f2fde0: the warrior Protection leveling plan takes the Dec 1 hotfix search's
"Hotfix 16" and "Hotfix 26" rotations at levels 16-17 and 26-27; presets.ts changes only a comment).

Quiet. The leveling plan is not a level 60 tank preset and no tankbench request reads it.

## What I checked

| check | result |
|---|---|
| `git diff --stat 39c0f8df0 30f899428 -- '*.go' proto tools/tankbench tools/encounters` | empty: no sim code, request or boss file changed |
| level 60 tank presets in `ui/tank_warrior/presets.ts` | unchanged (comment on the leveling plan only) |
| paladin, bear, Warden presets and requests | unchanged |

Tankbench is deterministic for a given seed, code and request, so pass 41's rows still stand
(ref/tank_fairness/summary.tsv, seed 1, 3,000 iterations). No re-sim.

## Ranking (from pass 41, unchanged)

See `orchestration/fairness_tanks.md`. Bear first at Max threat, Balanced and Max survival (2086 against the warrior's
1893 at w 3); the paladin's healing-needed gap (finding -20261104-2) still waits on the user's calls.

## Open findings, still open (none fixed in the range)

- -20261126-3 paladin Max threat build beats Balanced at w 1 (+54, pass 41).
- -20261126-2 price coverage of tank and healer picks.
- -20261125-1 bear Max threat build beats Balanced at w 1 (+53, pass 41).
- -20261124-1 Stoneform only cast by the warrior APLs.
- -20261105-1 paladin never drinks its potion.
- -20261104-2 paladin takes about half the warrior's damage (user calls a, b, c).
- -20261104-5 legacy warrior_protection.json still read.

No new findings.
