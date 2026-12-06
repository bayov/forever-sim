# tank_mechanics pass 47 (2026-12-06, master d7ac19d25)

Why due: master, 4 watched files changed since pass 46 (001cdfc3c). Result: quiet.

## Get current

| Source | Result |
|---|---|
| Client build | 1.60.1.71309 (unchanged) |
| Hotfixes thread t/2403040 | 17 posts, last 2026-12-05T02:13Z: nothing new since pass 46 |
| Class tuning t/2438971 | post 1 still edited 2026-12-04T21:11Z; blue posts still only 1 and 537 (1437 posts) |
| update_ledger.md | unchanged since pass 46 |

## What changed for tanks (001cdfc3c..d7ac19d25)

No tank engine or tank ability code changed.

| Commit | Change | Mechanic it leans on | Verdict |
|---|---|---|---|
| f370c4102 | Paladin Balanced: Seal of Righteousness (20293) for Seal of Fury (20423), primarySeal Fury, request and APL agree | Seal of Fury hit 20418, Judgement of Fury 20414, RF and Improved Seals (verified pass 4, re-checked pass 45 against the Dec 7 notes) | right (tier 1); tankbench run below shows both scoring |
| 9ae8506d7 | Bear Max threat: the Lacerate keep-up line goes (same spell and gate as the filler) | none, rotation only (tank_rotations-20261205-3) | no mechanic |
| d3a6d1874 | Shadowmeld no longer counts as stealth for Ravage (prowl.go Stealthed, ravage.go) | Blizzard hotfix 2026-11-10 "Fixed a bug granting Shadowmelded Druids access to Ravage and Pounce" (tier 1 notes) | right; cat only, no bear or tank reach (Ravage needs the back and stealth; no tank preset casts it) |

## Checks run

- `go test -tags=with_db ./sim/paladin/... ./sim/druid/...`: all pass.
- `tankbench -actions tools/tankbench/req/paladin_protection_balanced.json` (3,000 iterations): runs clean.
  Seal of Fury hit 20418 338.7 TPS (130 procs), Judgement of Fury 20414 293.9 TPS (25.8 casts), seal 20423 recast
  6.5 a fight; TPS 1968, Balanced score 3402 ± 5, 0.0% deaths.
- `tools/tankbench/req/druid_bear_max_threat.json` still parses; the line removed is the Lacerate keep-up only.

## Engine

Untouched this window (attack.go, target, tank_sheet, tank_score, rage, threat, armor, raid_damage, health: no diff).
Pass 46's engine verdicts stand.

## Open findings

Unchanged; 20261205-2 (Righteous Fury multiply vs add) remains open. It now also reaches Balanced's Seal of Fury
threat, as it did Max survival's.
