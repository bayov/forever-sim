# tank_mechanics pass 45 (2026-12-05, master dcd34ff4c)

Why due: 12 watched files changed (b15ab7057c..dcd34ff4c): the class tuning round of 2026-12-05 (Blizzard's
Dec 4 class tuning, t/2438971, live Dec 7) and the Tier 1 5-piece redesigns of client 71309.

## Get current

| Source | Result |
|---|---|
| Client build | 1.60.1.71309 (unchanged since pass 44) |
| Hotfixes thread t/2403040 | no post since pass 44 (last 2026-12-05T02:13Z) |
| Class tuning t/2438971 | post 1 (edited 2026-12-04T21:11Z) read in full; tank lines below |
| Dev notes t/2360696 | unchanged |
| `orchestration/update_ledger.md` | DRU-HF-07..13, PAL-HF-13..16 tank rows, all "landed" |

## Feral tank (bear), Dec 4 tuning (tier 1 notes, server side, not in 71309)

| Line | Post | Sim | Verdict |
|---|---|---|---|
| Natural Reaction | 2/4/6/8/10% dodge | 2% a point, Forever (talents.go) | right, tested (TestBearTalentStats) |
| Thick Hide | armor per level 1/2/3 (was 0.66/1.33/2) | Defense part 1 a point a talent point (base part was 1/2/3 already) | right under the sim's reading (a call, notes.md), tested |
| Lacerate hit | 20% weapon a stack | 0.2 | right, tested |
| Maul threat | x1.2 (was 1.75) | x1.2 (sim had x1: rises) | right, tested |
| Lacerate threat | hit x1.5, DoT x2.3 (was 3.33) | hit 1.5, OnTick swaps in 2.3 and restores | right, tested (bear_rules_test 448/473) |
| Primal Bite threat | x2.1 (was 3) | 2.1 | right, tested |

## Protection paladin (tier 1 notes)

| Line | Post | Sim | Verdict |
|---|---|---|---|
| Righteous Fury | 80% all threat (was 33%) | 1.8, Holy 1.9 on top | right, TestTuning1205RighteousFuryAllThreat |
| Seal of Fury, Judgement of Fury, Holy Shield | about -18% | x0.82 (exact value open, notes.md) | right as read, TestTuning1205FuryAndHolyShieldDamage |
| Seal of Fury absorb | 100% of damage (was 50%) | shieldShare 1.0 | right, TestTuning1205SealOfFuryAbsorb |
| Improved Righteous Fury | 4/8/12% | 0.04 a rank | right, TestTuning1205ImprovedRighteousFury |

## Protection warrior and Warden

- No warrior line in the post. Battleplate of Glory 5P is now Last Stand 12975 -60 s and 3P's comment Challenging
  Shout -5 min (0b5449ddb, client 71309 tier 1; TestForeverBattleplateOfGloryFive): finding 20261205-1 resolved.
- Maelstrom Weapon's new spell hit and Lightning Bolt damage (SHA-HF-15) don't reach the Warden: all three presets
  have 0 points in it (talent index 16 of the Enhancement string). Call of Thunder and the Elemental 5P: no Warden reach.

## Engine

`sim/core/debuffs.go` changed Hunter's Mark only (90 RAP; ranged only under Forever, no tank reach).

## Tests

`go test -tags=with_db ./sim/druid/tank ./sim/paladin/protection ./sim/warrior/tank_warrior ./sim/shaman/warden`: all ok.
(Without `with_db` they panic on missing items; that's the build tag, not a defect.)

## Findings

- Resolved: 20261205-1 (0b5449ddb).
- New: none. The other six open findings are unchanged (no watched fix landed for them).
