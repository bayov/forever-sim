# tank_rotations pass 44

master 001cdfc3c (audit-1205), 2026-12-05. Forced after the "Class Tuning Incoming – December 4, 7" tuning round.
Previous pass on dcd34ff4c (pass 43).

## What changed

| path | commit | effect on tank scoring |
|---|---|---|
| ui/feral_tank_druid/apls/max_threat.apl.json, tools/tankbench/req/druid_bear_max_threat.json, tools/rotopt/druid_tank.go | 92cb8bcfe | Max threat: Primal Bite and Lacerate behind the Windfury gate (wfGate 3), keep-up Lacerate under 14 s, Barkskin dropped. Lacerate note now 100% at 5 stacks (closes 20261205-1) |
| ui/protection_paladin/apls/level60_{max_threat,balanced}.apl.json, presets.ts, the three paladin requests | round commits | Max threat Seal of Righteousness; Balanced = Max threat (APL, talents, gear, SoR, Consecration at any mana); Max survival Seal of Fury with Improved Seals and Divine Strength 5 |

No tank sim code, encounter, tankbench or tankscore change (sim/ diff is hunter and Elemental test data only).
Requests match their UI APLs (priority list and prepull) for all five changed presets.

## Baseline (91 runs, 1,000 iterations, default seed)

Rewritten `ref/tank_bench/summary.tsv`. Warrior, Warden, bear Balanced and bear Max survival bit-identical. The rows
that moved are the rotation and build changes above (not findings):

| request (weight) | scoring mean before | after | SafeDPS | TPS | healing needed |
|---|---|---|---|---|---|
| druid_bear_max_threat (1/3) | 5259.5 | 5300.5 | 2991 -> 3039 | 2771 -> 2812 | 776 -> 826 |
| paladin_protection_max_threat (1/3) | 5064.5 | 5223.8 | 2680 -> 2795 | 2379 -> 2479 | 320 -> 387 |
| paladin_protection_balanced (1) | 4373.2 | 4490.5 | 2558 -> 2795 | 2265 -> 2479 | 272 -> 387 |
| paladin_protection_max_survival (3) | 2761.8 | 2786.5 | 2066 -> 2133 | 1832 -> 1892 | 171 -> 182 |

## Lines tried (paired, default seed, scoring mean B minus preset, at the preset's weight)

| preset | change | iters | diff ± se |
|---|---|---|---|
| bear Max threat | no Windfury gate (Bite and Lacerate) | 3k | -33.5 ± 8.0 (Brood -50, Golemagg -36, Vael -98) |
| bear Max threat | gate on Primal Bite only | 1k | -35.4 ± 14.1 |
| bear Max threat | Lacerate keep-up under 4 s / 8 s (was 14 s) | 1k | 0.0 ± 0.0 / 0.0 ± 0.0 (finding 3) |
| bear Max threat | Barkskin back from 20 s | 1k | -16.4 ± 3.8 |
| bear Balanced | Windfury gate on Bite and Lacerate | 1k | -68.8 ± 21.3 |
| bear Max survival | Windfury gate on Bite and Lacerate | 1k | -193.1 ± 37.4 |
| paladin Balanced | Seal of Fury for Righteousness | 3k | -21.5 ± 3.6, but Vael -243.5, the rest +8 to +52, Ragnaros +134 (finding 2) |
| paladin Balanced | Consecration gate 60% mana back | 1k | -17.4 ± 6.5 |
| paladin Balanced / Max threat | Holy Strike behind the Windfury gate | 1k | -105.9 ± 15.6 / -97.7 ± 8.7 |
| paladin Max survival | Seal of Righteousness for Fury | 1k | -265.5 ± 13.6 |
| paladin Max survival | Consecration at any mana | 1k | +2.8 ± 3.1 |
| paladin Max survival | Holy Strike behind the Windfury gate | 1k | -52.9 ± 35.8 |

The round's choices hold: the bear gate and dropping Barkskin win at Max threat and lose at the other two weights;
Righteousness is right for Max threat and loses badly at Max survival. Variants: `tools/audit/tank_rotations/mk_variant.py`
(new), run with `abtest`; outputs in `$AUDIT_WORK/tank_rotations/ab/` (scratch).

## Findings

- New: tank_rotations-20261205-2 (medium, user ruling): Balanced's Seal of Righteousness wins only through Vaelastrasz.
- New: tank_rotations-20261205-3 (low, worker fix): bear Max threat's Lacerate keep-up line is dead under the Lacerate filler.
- Resolved: 20261205-1 (Lacerate note) in 92cb8bcfe.
- Open, user calls, not re-tested: 20261104-11, 20261104-3.

## Open items

- Windfury main-hand timing (pass doc): partly done. Bear: the gate wins at Max threat (shipped), loses at Balanced
  and Max survival. Paladin: Holy Strike gated loses at all three. Warrior and Warden not tried yet.
- Helpers now read `$AUDIT_REPO` instead of the main checkout's path (they used to read and write
  /home/user/forever-sim, wrong from a worktree).
