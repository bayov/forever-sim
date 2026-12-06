# healer_rotations: pass 41, master 6069ef8be (2026-12-06)

Result: findings (new evidence on healer_rotations-20261124-1, no new finding). Due on the two
Restoration shaman Phase 0 bis.json files.

## What changed since fec6eefac (watched and healer-reaching paths)

- `ui/restoration_shaman/bis/level60_phase0_shaman_restoration{,_alliance}.bis.json` (dc90a47d2): the Five
  Thunders head and chest lose `avail: doubtful` and a note clause (user ruling of 2026-11-20). Gear list text
  only; no healbench request, APL or sim path reads it.
- `tools/dps_report/req/mage__frost.json` (3289048df, Mage Phase 0 re-rank): 10 item slots swapped. This is
  healbench's raid filler, so every raid-role row moved (healer_rotations-20261124-1, fifth time).
- `sim/common/item_sets/item_sets_pve.go` (8bc8a137d): Bloodmail Regalia set rows; no healer wears it.
- No healer APL, healbench request, `tools/healbench/main.go`, boss file or heal/mana engine change.

## Baseline (63 rows, 1,000 iterations, default seed, `-carry`, each boss at its own length)

35 tank-role rows byte-identical to the old ref. All 28 raid rows fell, mean -0.124 carry (range -0.058
paladin Magmadar to -0.225 druid Golemagg). Confirmed by `-filler` = the fec6eefac mage__frost.json, which
reproduces the old ref exactly on three sampled rows. `ref/healer_bench/summary.tsv` re-based on 6069ef8be.

| Request | role | mean carry (was) |
|---|---|---|
| druid_restoration | tank | 1.311 (1.311) |
| druid_restoration_raid | raid | 1.605 (1.739) |
| paladin_holy | tank | 1.298 (1.298) |
| paladin_holy_raid | raid | 1.570 (1.681) |
| priest_discipline | tank | 1.341 (1.341) |
| priest_holy | tank | 1.314 (1.314) |
| priest_holy_raid | raid | 1.703 (1.824) |
| shaman_restoration | tank | 1.300 (1.300) |
| shaman_restoration_raid | raid | 1.586 (1.708) |

Largest raid moves: druid Golemagg 3.053 -> 2.828, priest Golemagg 3.188 -> 2.982, druid Magmadar
2.292 -> 2.104, shaman Magmadar 2.216 -> 2.035, paladin Golemagg 3.097 -> 2.918. Raid other deaths rose on
Broodlord (shaman 2.4% -> 4.3%, paladin 2.6% -> 4.0%, druid 0.9% -> 3.6%) but stay under the 5% floor.
Mana left barely moved (within 60 on every row).

## Rotation lines

No rotation changed, so no line-by-line A/B was re-run; the line reviews and tried changes of passes 38-39
stand. Open findings otherwise unchanged.

## Notes

- A fresh checkout needs `protoc -I=./proto --go_out=./sim/core ./proto/*.proto` (protoc-gen-go in
  `$(go env GOPATH)/bin`; setup.sh's install may not have landed, run `go install` by hand) before
  `go build -tags=with_db ./tools/healbench`. The full baseline takes about 10.5 minutes.
