# tank_mechanics pass 46 (2026-12-05, master 001cdfc3c)

Why due: forced, after the class tuning round for Blizzard's "Class Tuning Incoming - December 4, 7" (t/2438971).
Pass 45 (dcd34ff4c) already checked every tank line of that post against the sim; this pass covers what landed since:
the bear and Protection paladin re-tunes (92cb8bcfe, 1756f280c) and the re-sims.

## Get current

| Source | Result |
|---|---|
| Client build | 1.60.1.71309 (unchanged) |
| Hotfixes thread t/2403040 | 17 posts, last 2026-12-05T02:13Z: nothing new since pass 45 |
| Class tuning t/2438971 | post 1 still edited 2026-12-04T21:11Z; the only other blue post (537) is a Garrote typo fix, no tank reach |
| Dev notes t/2360696 | unchanged |

## What changed for tanks (dcd34ff4c..001cdfc3c)

No tank code changed. Requests, APLs, presets and docs only:

| Change | Mechanic it leans on | Verdict |
|---|---|---|
| Paladin Max threat and Balanced: Seal of Righteousness (20293) for Seal of Fury, Balanced = Max threat's request byte for byte | SoR / JoR rows, Righteous Fury's Holy factor | rows right (below); RF stacking is finding 20261205-2 |
| Paladin Max survival: `05005-25300102413001531-5023` (Improved Seals 5, Divine Strength 5) | Improved Seals on Seal of Fury (TestImprovedSealsOnSealOfFury) | right, tested |
| Paladin APLs and tankbench requests | primarySeal and seal ids agree in all three (Righteousness / Righteousness / Fury) | consistent |
| TestForeverProtTankScore now reads Max survival's request | still scores Seal of Fury, Holy Shield, Judgement of Fury, Bulwark | fine; SoR scored runs covered only by the TestProtection goldens |
| Bear Max threat: Primal Bite and Lacerate 0.1 s clear of main hand swings (wfGate=3), Lacerate under 14 s, no Barkskin | Windfury Totem's 100 ms cooldown (the same gate the cat and warrior presets use) | rests on the open Windfury ruling (TASKS.md); not new |
| docs/tank_warrior.md Battleplate 5P note | Last Stand -60 s, not scored | right |

## Seal of Righteousness against client 71309 (tier 1)

| Row | Client | Sim (sor.go) | Verdict |
|---|---|---|---|
| 20293 seal | 1786 + 47 a level, 200 mana, 30 s | 1786 / 47, 200, 30 s | right |
| 25713 proc | Holy, DefenseType 2 (melee) | Holy, DefenseTypeMelee, crit-only roll, no Windfury Totem | right (no Windfury: pass 17 reading) |
| 20286 Judgement | 170, variance 0.094 (162-178), coefficient 0.429, DefenseType 3 | 162-178, 0.429, rangedJudgement | right |
| Threat | none stated | x1 x RF Holy 1.9 x all 1.8 | Holy 1.9 reaches it through the school (righteous_fury.go OnSpellRegistered) |

## Righteous Fury stacking (finding 20261205-2)

25780: #0 A_MOD_THREAT Holy 90, #4 A_MOD_THREAT all 33 (80 from Dec 7, notes). The sim multiplies (Holy 3.42); adding
gives 2.7. Long open in verdicts.md, but the Dec 7 raise widened the gap from 12% to 27% and the presets now seal
Righteousness, so most of their threat is Holy. tankbench -labeled, 3000 iterations, each request's own encounter:

| Request | TPS mult -> add | SafeDPS | Score at its weight |
|---|---|---|---|
| paladin Max threat (= Balanced) | 2054 -> 1704 | 2242 -> 1861 | Balanced-weight 3490 -> 2730 |
| paladin Max survival | 1573 -> 1314 | 1702 -> 1425 | 1267 -> 714 |
| warrior Balanced (reference) | 2018 | 2142 | 3247 |
| bear Balanced (reference) | 2502 | 2550 | 3716 |

## Engine

No engine file changed. Tests: `go test -tags=with_db ./sim/druid/tank ./sim/paladin/protection ./sim/warrior/tank_warrior
./sim/shaman/warden` all ok.

## Findings

- New: 20261205-2 (high, user ruling): Righteous Fury's two threat rows multiply with no source; adding them costs the
  paladin 17% TPS and its place above the warrior.
- The six other open findings are unchanged (no fix landed).
