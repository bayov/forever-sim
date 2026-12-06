# tank_rotations pass 45

Master d7ac19d25 (since 001cdfc3c), 2026-12-06. Client 1.60.1.71309 (gate's reading; not checked by this pass).

## What changed (gate: 8 watched files)

| Files | Commit | Change |
|---|---|---|
| ui/protection_paladin/apls/level60_balanced.apl.json, presets.ts, tools/tankbench/req/paladin_protection_balanced.json | f370c4102 | Balanced seals Fury (20423) in the prepull, seal line and both Judgement guards; options `Level60TankOptions` (user ruling on 20261205-2). Max threat keeps Righteousness, Max survival Fury. |
| tools/rotopt/druid_tank.go, ui/feral_tank_druid/apls/max_threat.apl.json, tools/tankbench/req/druid_bear_max_threat.json | 9ae8506d7 | Lacerate keep-up line left out at lacerate=2 when no GCD line sits between it and the filler (closes 20261205-3). `keepUpLive` logic checked: Max threat's Primal Bite sits above the keep-up, so nothing is between; Balanced keeps it (Barkskin=2). |
| sim/druid/prowl.go, sim/druid/ravage.go | d3a6d1874 | Shadowmeld no longer counts as stealth for Ravage. No tank request casts Ravage or Shadowmeld. |

## Baseline (91 runs, 1,000 iterations, default seed)

Written to `ref/tank_bench/summary.tsv`. Every row is bit-identical to pass 44's except paladin Balanced:

| paladin Balanced | pass 44 (SoR) | pass 45 (SoF) | SafeDPS | Healing needed |
|---|---|---|---|---|
| Broodlord | 3808 | 3850 ± 38 | 2739 -> 2629 | 557 -> 470 |
| Chromaggus | 3103 | 3112 ± 15 | 2569 -> 2468 | 685 -> 614 |
| Golemagg | 4491 | 4525 ± 15 | 2652 -> 2545 | 233 -> 162 |
| Magmadar | 4792 | 4779 ± 15 | 2685 -> 2579 | 166 -> 109 |
| Onyxia | 4934 | 5010 ± 30 | 2893 -> 2780 | 165 -> 106 |
| Vaelastrasz | 5815 | 5574 ± 31 | 3234 -> 3077 | 518 -> 461 |
| Ragnaros | -88 | 152 ± 84 | 2390 -> 2284 | 1541 -> 1398 |
| scoring mean | 4490.5 | 4475.0 | 2795 -> 2680 | 387 -> 320 |

As pass 44 measured (-21.5 ± 3.6 paired at 3k); the ruling takes the four-of-six seal. Bear Max threat is
bit-identical without the dead line, as the finding predicted. No row moved without a rotation change.

## Windfury main-hand timing (pass doc open item): warrior and Warden

`mk_variant.py` gained `gate_<id>[+<id>]` (bear Max threat's Windfury gate: at least 0.1 s since the last main-hand
swing and 0.1 s before the next). Paired, 1,000 iterations, default seed, B minus preset, scoring mean:

| Request | Gate on | Max threat | Balanced | Max survival |
|---|---|---|---|---|
| Prot warrior | Shield Slam, Revenge, Sunder (both lines) | -0.5 ± 9.7 | -53.8 ± 14.4 | -105.1 ± 25.8 |
| Prot warrior | Shield Slam only | -12.4 ± 9.1 | -23.7 ± 13.4 | -50.6 ± 23.8 |
| Warden | Stormstrike | -17.2 ± 8.0 | -18.5 ± 14.6 | +17.3 ± 37.2 |

Nothing wins: the gate delays the GCD and costs SafeDPS on every boss (warrior Max threat's Ragnaros +132 ± 55 is the
only positive past 2 se, on the non-scoring boss). Heroic Strike replaces a swing, so it has no gap to time. With pass
44's bear and paladin results, the item is done for every tank: the gate ships only at bear Max threat.
**Orchestrator: remove the Windfury open item from passes/tank_rotations.md** (not this auditor's doc to edit).

## Findings

- No new findings.
- Resolved (moved): 20261205-3 (9ae8506d7), 20261205-2 (f370c4102, user ruling).
- Open, user calls, not re-tested: 20261104-11 (warrior armor trinket hold), 20261104-3 (paladin Bulwark 13 s).

## Notes for the next pass

- A fresh session needs `make sim/core/proto/api.pb.go` before `go build -tags=with_db ./tools/tankbench`
  (setup.sh installs protoc but doesn't generate the Go protos).
- Baseline runner: 13 requests x 7 encounters, `xargs -P 4`, about 40 s; then `bench_summary.py`.
