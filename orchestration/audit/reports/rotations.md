# Rotations and resources: pass 105

- Master: bdc5bc098 (last audited 55c54a4ed). Client 1.60.1.71309. Result: quiet (no new finding).
- Gate: 6 watched sim files: `5d35304c4` "Sim: six rules settled by the user's Forever logs".

## What I checked

| Check | Result |
|---|---|
| `apl_logic_diff.py 55c54a4ed bdc5bc098` | 0 APL files touched |
| req rotations | None changed (no `tools/dps_report/req` diff in the range) |
| sim `.go` | Unbridled Wrath procs only on white swings / HS / Cleave again (no other ability); warrior Flurry spends a charge on every white swing (no 0.5 s window); Reckless Swings spends no charge on an HS/Cleave that misses every target; damage-taken Rage counts every modifier of ours; mana-using attackers give 0.57 Rage (DPS report boss has none); demon melee crit = warlock spell crit |
| open findings 20261206-1, 20261205-1, 20261204-1 | Not landed: reqs and APLs unchanged in the range, `forever_armor_uses.go` unchanged |

## Warrior rotations under the new proc rules

Abilities other than HS/Cleave no longer proc Unbridled Wrath, so the "For the procs." Hamstring filler and the
Heroic Strike threshold were the lines most likely to move. Paired 20k, 8 blocks, B-A at 120 / 180 / 300 s:

| Preset, variant | S0 1e6 | S0 2e8 | pooled 180 s |
|---|---|---|---|
| warrior__fury, drop Hamstring (A at 180: 1045.2) | -33.4 / -36.5 / -38.9 | -32.9 / -37.8 / -38.7 | -37.1 |
| warrior__arms, drop Hamstring (A at 180: 1017.2) | -79.2 / -86.1 / -87.7 | -79.9 / -85.6 / -87.9 | -85.9 |
| warrior__fury, HS at 45 Rage (now 60) | -3.2 / -3.2 / -2.6 | -3.7 / -4.2 / -2.0 | -3.7 |
| warrior__fury, HS at 75 Rage | -3.8 / -2.5 / -4.6 | -4.5 / -3.0 / -3.7 | -2.7 |

Hamstring still pays by a wide margin (its own damage, Windfury Totem rolls, weapon procs, Flurry from its crits), and
Fury's 60 Rage HS threshold stays the optimum. The pending "re-search warrior HS/Cleave thresholds" item in
`passes/rotations.md` stays open for the next warrior rotation search (Fury two-hand and Arms thresholds not re-searched here).

## Baseline

New `ref/rotations/baseline_bdc5bc0_3000it_seed424242.tsv` (68 rows). Against a557c7f (same reqs, new sim):

| Group | Move |
|---|---|
| warrior__fury and duties | -14.2 to -16.9 (-1.4 to -1.6%) |
| warrior__fury_2h and duties | -4.0 to -6.3 |
| warrior__arms and duties | -4.7 to -6.0; arms_dragonkin -1.8 |
| warlocks with a Succubus (Demonology, Destruction, Affliction SB, duties) | +6.1 to +7.0 |
| all other rows | within 0.5 DPS |

All moves trace to 5d35304c4 and match the DPS Report re-sim (9380ad279: Fury -15.5, Demonology +6.9).

## Optional

- None new. Older optional items stand in `passes/rotations.md`.
