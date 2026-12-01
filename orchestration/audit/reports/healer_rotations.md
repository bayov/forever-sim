# healer_rotations: pass 33, master c4c24b024 (2026-12-01)

Since b014dfa86: 009e4425a (weapon swaps keep each weapon's imbue, effects, PPM and use rules; touches
sim/shaman/*_weapon.go and weapon_imbues.go), 8fbc28c5b (notes), a4b5e0d38 and 8e4abf324 (rotopt/bis only),
b5fc2cc05 and c4c24b024 (log audit notes). No healer APL, healbench request, heal, talent, encounter file,
healbench main.go or Frost mage filler changed. Both Restoration shaman requests use `mainHandImbue: WizardOil`
and never swap weapons, so the shaman imbue refactor does not reach them.

## Baseline
`tools/audit/healer_rotations/baseline.sh`, 1,000 it, default seed, every request on all 7 boss files in its
role with `-carry`: all 63 rows are byte-identical to ref/healer_bench/summary.tsv. The ref stays as it is.

(Setup note: sim/core/proto/*.pb.go was missing in this checkout; `make sim/core/proto/api.pb.go` with
~/go/bin on PATH generates it before the healbench build.)

## Rotation lines
No rotation line changed, so the step-3 checks from passes 28-32 still hold. The open findings (20261125-1,
20261124-1, 20261118-1, 20261115-1, 20261104-2) are not fixed on master and stay open.

## Findings
None new. Result: quiet.
