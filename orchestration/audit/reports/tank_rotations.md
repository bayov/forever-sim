# tank_rotations pass 46

Master 6069ef8be (since fec6eefac), 2026-12-06. Client not checked by this pass.

## What changed (gate: 4 watched files)

| Files | Commit | Change |
|---|---|---|
| ui/warden_shaman/bis/level60_phase0_shaman_warden_{balanced,max_survival,max_survival_alliance,max_threat}.bis.json | dc90a47d2 | Five Thunders pieces lose `avail: doubtful` and the "step gold unknown" note (user ruling of 2026-11-20). BiS lists only; tankbench reads `tools/tankbench/req/*.json`, which did not change. |
| sim/common/item_sets/item_sets_pve.go | 8bc8a137d | Bloodmail Regalia's Forever set rows (AP at 2, bleed at 3, resists at 4, crit at 5). No tank request wears a Bloodmail piece (14611, 14612, 14614, 14615, 14616). |

No tank APL, request, rotopt tank template, encounter file, tankbench or tankscore change.

## Baseline (91 runs, 1,000 iterations, default seed)

Written to `ref/tank_bench/summary.tsv`: every row bit-identical to pass 45's (d7ac19d25). Nothing moved, so no
rotation lines were re-tried; the two open findings (20261104-11, 20261104-3) still wait on user rulings.

## Open items

The pass doc's Windfury main-hand timing item was done in pass 45 for every tank (no gate wins); the item can be
removed from `passes/tank_rotations.md` by whoever owns it.

## Conclusion

Quiet. No new findings.
