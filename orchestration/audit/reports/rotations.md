# Rotations and resources: pass 97

- Master: fec6eefac (last audited d7ac19d25). Client 1.60.1.71309. Result: findings (1 new, low).
- Gate: tools/rotopt/bis_phase0.sh and phase0_specs.json changed (tooling; not read by the presets).

## What changed (d7ac19d25..fec6eefac)

| Change | Commit | Rotation effect |
|---|---|---|
| Enhancement Phase 0 re-rank: Blackrock Slicer, Totem of the Maelstrom, Heart of Wyrmthalak (22321 for 19289); talents (Spirit Weapons in Imp GW, Level 60 drops Tidal Focus point) | 5f8c0ce3e, 414bc139c, f019dff6e | Gear and talents only; APLs untouched. Shared run vs published: Enhancement +12.9 to +15.4 (+1.4 to +1.5%). Trinkets: 22321 is a proc, 13965 (on-use crit mark) stays on autocast; no trinket line needed. |
| Subtlety race Night Elf -> Undead | e34528f99 | Race only; -3.1 vs published (expected, Shadowmeld gone). |
| DPS Report / raid sim data, audit findings | caf43ea5b, feb5d6149, fec6eefac | None. |

- `apl_logic_diff.py d7ac19d25 fec6eefac`: 0 APL files touched. No sim `.go` changed. Baseline kept (baseline_d7ac19d_3000it_seed424242.tsv).

## New check: req rotation vs APL file

New helper `tools/audit/rotations/req_apl_drift.py <sha>` compares each req's embedded rotation with the APL its
meta names. Six reqs differ, all by the Shadowmeld opener lines d3a6d1874 removed from the APLs:
feral-cat, feral-cat-duty-ff (Night Elf: live, costs a little), and four rogue reqs (Undead: inert).
Filed as rotations-20261206-1 (feral-cat pooled +0.06 / +0.50 / +0.73 at 120/180/300 s when re-synced).

## Open findings

- rotations-20261205-1 (stale 10455 lines): unchanged, updated.
- rotations-20261204-1 (Robe of the Archmage press rule): no change to sim/common/forever_armor_uses.go; open.

## Optional

None this pass.
