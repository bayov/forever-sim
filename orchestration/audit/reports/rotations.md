# Rotations and resources: pass 103

- Master: 86100bc47 (last audited aae89c250). Client 1.60.1.71309. Result: quiet (no new finding).
- Gate: 9 watched files: `sim/core/spell_outcome.go`, `sim/shaman/talents.go`, hunter and priest reqs (gear re-ranks).

## What I checked

| Check | Result |
|---|---|
| `apl_logic_diff.py aae89c250 86100bc47` | 0 APL files touched |
| req rotations (`.raid.parties[0].players[0].rotation`) | None changed; `races/hunter__lone-wolf.Dwarf.json` removed |
| req trinkets (items 12, 13) | Priest Shadow and Shadow-holy only swapped slot order (13968, 10455); no line to change |
| sim `.go` | 105545876: Windfury Totem's strike is a special (no glance, no DW miss); 86e2e0f32: Maelstrom Weapon damage multiplies Concussion; ec95bcc0e: no Flurry from item proc crits |

## Sim moves (same 86100bc47 reqs, old aae89c250 CLI vs new, 3000 it, seed 424242)

| Builds | DPS move |
|---|---|
| warrior fury (DW, 3) | +47.7 to +50.4 (+4.8 to +5.2%) |
| warrior fury_2h, arms (7) | +20.2 to +30.2 |
| rogue (6) | +14.6 to +27.0 |
| hunter survival (3) | +28.9 to +29.5 |
| paladin ret (10) | +6.7 to +9.2 |
| shaman enhancement (4) | +5.8 to +8.9 |
| druid feral-cat, -duty-ff | +3.9, +6.9 |
| everything else | within 0.3 |

All from the Windfury Totem change (plus the two shaman fixes for Enhancement), not from rotations.
New baseline: `ref/rotations/baseline_86100bc_3000it_seed424242.tsv` (replaces ba4bd13).

## Rotation re-check after the Windfury Totem change

Fury (DW) moved most and lives on rage, so I re-tested its Heroic Strike rage threshold (60) at 50 and 70
(paired 20k, 8 blocks, `ab.py`, B-A at 120/180/300 s):

| Variant | s0=1e6 | s0=2e8 | Pooled 180 s |
|---|---|---|---|
| HS at 50 | -2.74 / -2.41 / -1.39 | -1.76 / -1.83 / -1.43 | -2.1 |
| HS at 70 | -1.14 / -0.73 / -0.95 | -0.41 / -0.64 / +0.03 | -0.7 |

60 holds (baseline 180 s: 1048.2). The open item on main-hand ability timing for Windfury stays open; the strike
being a special doesn't change which hits roll it.

## Open findings (unchanged)

- rotations-20261206-1, rotations-20261205-1, rotations-20261204-1: still open; nothing in this range touched
  their APLs or reqs.

## Optional

None this pass.
