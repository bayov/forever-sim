# tank_rotations pass 37

master c4c24b0243, 2026-12-01. Previous pass on b014dfa861. Result: quiet (no new findings).

## What changed

Two commits touch watched files (`git log b014dfa861..c4c24b0243`):

- `009e4425a` weapon swaps keep each weapon's imbue, effects, PPM and use rules: `sim/core/attack.go` (PPMManager
  rebuilds its chances after a weapon swap; `NewItemPPMManager`), `sim/core/item_swaps.go`, the shaman imbues
  (`imbueTargets` also imbues the swap set's weapons), `sim/common` weapon procs moved to `NewItemPPMManager`.
  Without item swaps the PPM chances and proc masks are built the same way at the same time and no RNG is drawn,
  and no tank request uses an item swap (`grep itemSwap tools/tankbench/req` finds nothing).
- `8e4abf324`: only the Manual Crowd Pummeler note in three bear `bis.json` files.

No tank APL, tankbench request, rotopt tank template, encounter file, `tools/tankbench` or `tools/tankscore` changed.

## Baseline

Checked the engine change directly: tankbench built at b014dfa861 and at c4c24b0243 gives identical rows (same
seed) for Warden Balanced and Paladin Balanced on Onyxia; Warrior Balanced and Bear Max threat on Onyxia match the
old summary exactly.

Full rerun, 13 requests x 7 bosses, 1,000 iterations, default seed; new `ref/tank_bench/summary.tsv`. Against the
old summary (master 34994816e7): 64 of 104 rows identical (all warrior and bear rows, Warden Max survival). The
paladin and Warden Balanced/Max threat rows moved, almost all inside their error:

| request | scoring mean change |
|---|---|
| paladin_protection_max_threat | -12.1 |
| paladin_protection_balanced | -23.4 |
| paladin_protection_max_survival | -32.5 |
| shaman_warden_max_threat | -18.8 (Vaelastrasz -70, 2.2x its error; the only row past 2x) |
| shaman_warden_balanced | -18.3 |

Cause: `9c69e1c64` (Revelation, Blizzard's 2026-11-25 hotfix: an area spell rolls once per wave, a channel's first
tick spends the charge), which landed before b014dfa861 and wasn't rerun by pass 36. It's a patch-note rule, not a
regression, so no finding.

`tools/audit/tank_rotations/bench_summary.py` now reads `$AUDIT_WORK` and takes the header's master/date from
`BENCH_MASTER` / `BENCH_DATE`.

## Rotation lines

No scoring rotation changed, so no new one-line A/B was due.

## Open

- Findings 20261104-11 and 20261104-3 still wait on user rulings; the rest of `## Open` is unchanged.
- The Windfury main-hand ability timing item (pass doc, Open items) is still not done.
