# healer_rotations: pass 39, master 001cdfc3c (2026-12-05)

Result: quiet. Forced pass after the Holy paladin re-tune for Blizzard's December 4/7 class tuning (t/2438971).

## What changed since dcd34ff4c (watched paths)

- `ui/holy_paladin/apls/tank_healer.apl.json` and `tools/healbench/req/paladin_holy.json` (86a5026eb): Holy Shock at
  whoever is under 35% health (was 50%); the four main-heal gates (Holy Light / Flash of Light against expected
  healing) at 0.8x (was 0.7x). The request's rotation is byte-identical to the UI APL. The Flash of Light line's own
  35% gate is unchanged (it already was 35%).
- No heal, talent or engine code under `sim/` changed (only `sim/paladin/protection/tank_test.go`, hunter and
  elemental results). No boss file or `tools/healbench/main.go` change. Raid paladin request unchanged.

## Baseline (63 rows, 1,000 iterations, seed 101, `-carry`, each boss at its own length)

Only the 7 tank paladin rows moved; the other 56 are byte-identical to the previous `ref/healer_bench/summary.tsv`.
New baseline written there.

| Boss | carry old -> new | EHPS | overheal | mana left | tank died |
|---|---|---|---|---|---|
| Onyxia | 1.448 -> 1.461 | 525 -> 522 | 27.2 -> 25.6% | 5006 -> 5033 | 0.0% |
| Broodlord | 1.017 -> 1.042 | 578 -> 579 | 22.3 -> 21.4% | 4673 -> 4714 | 1.1 -> 0.4% |
| Chromaggus | 0.931 -> 0.944 | 701 -> 700 | 18.3 -> 17.5% | 913 -> 1055 | 9.4 -> 10.5% |
| Golemagg | 1.953 -> 1.984 | 445 -> 449 | 25.0 -> 21.0% | 4954 -> 5009 | 0.0% |
| Magmadar | 2.073 -> 2.097 | 411 -> 410 | 27.1 -> 24.5% | 5022 -> 5042 | 0.0% |
| Ragnaros | 0.642 -> 0.633 | 612 -> 633 | 16.1 -> 15.3% | 2919 -> 2871 | 85.8 -> 83.0% |
| Vaelastrasz | 0.912 -> 0.922 | 929 -> 958 | 21.0 -> 19.0% | 4832 -> 4793 | 9.5 -> 7.5% |
| Mean | 1.282 -> 1.298 | 600 -> 607 | | | |

Raid paladin mean 1.681, EHPS 243.7, unchanged. The page's `heal_builds.json` (a1409d3ca) carries 1.2976 / 607.29 and
1.6811 / 243.71, matching this bench.

## Changes tried (tank paladin, tank role, 7 boss files, seed 101)

1,000 iterations, mean carry: shipped 1.298; Holy Shock gate 30% 1.304, 40% 1.289, 50% (old) 1.283; main gates 0.75x
1.290, 0.85x 1.302. Settled at 4,000 iterations (delta vs shipped 1.299, per boss Ony/Brood/Chrom/Golem/Mag/Rag/Vael):

| Variant | mean | per boss |
|---|---|---|
| Holy Shock < 25% | 1.297 | +.002 .000 .000 +.004 -.014 -.008 -.002 |
| Holy Shock < 30% | 1.299 | .000 -.001 -.001 +.013 -.006 -.007 +.001 |
| gates 0.85x | 1.301 | +.007 +.006 +.006 -.006 -.006 -.003 +.009 |
| gates 0.9x | 1.299 | -.005 +.003 +.009 -.009 +.003 -.008 +.008 |
| Holy Shock < 30% + gates 0.85x | 1.302 | +.009 +.005 +.007 +.007 -.007 -.004 +.005 |

All within 0.003 of the shipped line: noise. The re-tuned 35% / 0.8x stand.

Mana side (1,000 it): at 300 s the new tank line ends with more mana and later OOM than the old one (Onyxia OOM 244 ->
262 s, carry 0.881 -> 0.899; Chromaggus OOM 144 -> 156 s, carry 0.690 -> 0.709). At 180 s Onyxia 1,763 mana left,
Ragnaros 2,789: no OOM. The lower Holy Shock gate saves mana, as intended.

## Open

Still open, unchanged by this master: -20261202-1, -20261125-1, -20261124-1, -20261118-1, -20261115-1, -20261104-2.
