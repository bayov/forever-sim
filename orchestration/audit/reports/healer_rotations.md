# healer_rotations pass 42 (master ba4bd132d, 2026-12-06)

Result: **quiet**. Last audited 6069ef8be.

## What changed

Watched files: `sim/paladin/{holy_shield,holy_shock,holy_talents,seal_of_fury}.go`, `sim/priest/talents.go`,
`sim/shaman/talents.go` (Dec 7 hotfix push 114623 tuning: c32b85984, 158e24386, 8db33fb83, d1c2861b9).

| change | reaches healbench? |
|---|---|
| Holy Shock heal base points now the hotfix rows' rounded values (137/187/276/384) instead of base x1.2 | yes, Holy paladin; a rounding-size change |
| Oath of Light per level from the rows' table (10 / 2.917 / 5.75) instead of x1.5 | yes, Holy paladin; second effect +1.4% over x1.5, others equal |
| Holy Shield, Seal of Fury | no (Protection / Retribution) |
| Improved Mind Flay 25% -> 35% at rank 2 | no (Shadow) |
| Shaman: equip-proc-suppressed hits skip a talent proc (Maelstrom Weapon) | no healer row moved |

No healer APL, healbench request, encounter file, `tools/healbench/main.go` or the raid filler
(`tools/dps_report/req/mage__frost.json`) changed.

## Baseline

`tools/audit/healer_rotations/baseline.sh`, 1,000 it, default seed, `-carry`, each request in its role on
all 7 boss files. 56 of 63 rows byte-identical to the ref; the 7 that moved are all `paladin_holy` (tank):

| boss | carry ref -> now | mana left | other deaths | tank deaths |
|---|---|---|---|---|
| onyxia | 1.461 -> 1.462 | 5033 -> 5036 | 0.0% | 0.0% |
| broodlord | 1.042 -> 1.043 | 4714 -> 4704 | 0.4% | 0.4% |
| chromaggus | 0.944 -> 0.941 | 1055 -> 1058 | 7.8% -> 7.1% | 10.5% -> 9.9% |
| golemagg | 1.984 -> 1.984 | 5009 -> 5021 | 0.0% | 0.0% |
| magmadar | 2.097 -> 2.102 | 5042 -> 5038 | 0.0% | 0.0% |
| ragnaros | 0.633 -> 0.634 | 2871 -> 2873 | 76.4% -> 76.5% | 83.0% -> 83.1% |
| vaelastrasz | 0.922 -> 0.924 | 4793 -> 4793 | 0.8% | 7.5% -> 7.3% |

Largest move 0.005 carry, well under the 0.02 bar; mixed sign, consistent with a slightly different
Holy Shock heal reshuffling the stream. `paladin_holy_raid` is byte-identical. Ref re-based
(`ref/healer_bench/summary.tsv`).

## Rotation lines

No healer rotation changed and no row moved past noise, so the open findings' one-line tests
were not re-run this pass. Open findings stand as filed (Holy/Disc priest mana on Chromaggus,
Wild Growth gate, raid filler pin, etc.).

## New findings

None.

## Notes for the next pass

- A fresh checkout needs `make sim/core/proto/api.pb.go` before `go build ./tools/healbench`
  (the setup script installs protoc but doesn't generate the Go protos).
