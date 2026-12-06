# healer_rotations: pass 40, master d7ac19d25 (2026-12-06)

Result: quiet. Due on 2 watched files that are feral-only.

## What changed since 001cdfc3c (watched paths)

- `sim/druid/prowl.go`, `sim/druid/ravage.go` (d3a6d1874): Shadowmeld no longer counts as stealth for
  Ambush, Garrote and Ravage. Cat-form openers only; no restoration druid APL, heal, talent, mana or engine
  path reads it.
- No healer APL, healbench request, `tools/healbench/main.go`, boss file or heal/mana engine change.

## Baseline (63 rows, 1,000 iterations, seed 101, `-carry`, each boss at its own length)

All 63 rows are byte-identical to `ref/healer_bench/summary.tsv` in carry, EHPS, overheal and mana left;
the reference stays as it is.

| Request | role | mean carry |
|---|---|---|
| druid_restoration | tank | 1.311 |
| druid_restoration_raid | raid | 1.739 |
| paladin_holy | tank | 1.298 |
| paladin_holy_raid | raid | 1.681 |
| priest_discipline | tank | 1.341 |
| priest_holy | tank | 1.314 |
| priest_holy_raid | raid | 1.824 |
| shaman_restoration | tank | 1.300 |
| shaman_restoration_raid | raid | 1.708 |

## Rotation lines

No rotation changed, so no line-by-line A/B was re-run this pass; the line reviews and tried changes of
passes 38-39 stand. Open findings unchanged.

## Notes

- A fresh checkout needs `protoc -I=./proto --go_out=./sim/core ./proto/*.proto` (protoc-gen-go in
  `$(go env GOPATH)/bin`) before `go build -tags=with_db ./tools/healbench`.
