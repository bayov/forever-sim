# Mechanics pass 124 (2026-12-05, master dcd34ff4c, client 1.60.1.71309)

Why due: 38 watched files changed (the class tuning round of 2026-12-05, eight sim commits). Client build unchanged
(71309). No new findings; two resolved.

## Blizzard

| Source | Newest | New? |
|---|---|---|
| Dev notes t/2360696 | post 10, 2026-11-04 19:35Z | no |
| Hotfixes t/2403040 | post 19, 2026-12-05 02:13Z ("December 4, 2026", hunter wave) | no |
| Blue post t/2438971 | post 1 edited 2026-12-04 21:11Z | no (text re-read, unchanged) |
| Blue tracker (Kaivax, Aggrend, Linxy, Brenoch, Gnedi) | Kaivax 2026-12-05 02:13Z (hotfix post); 02:01Z shop purchase issue (t/2439601, no mechanic) | no |

Daily update: ledger commits 1b91c58fe / c96f50184 add rows for every Dec 4/7 class tuning line; all 35 rows
citing "Blizzard 12-04" read `landed`.

## Commits b15ab7057..dcd34ff4c (sim)

| Commit | Area | Check |
|---|---|---|
| 88182851e | shared + hunter | Hunter's Mark 16/37/62/90 (x90/143 rounded), Trueshot Aura 18/32/45/68/90 (x0.9) match the post; Arcane Shot x0.7 (280 -> 196), Lone Wolf 1.15, Volley 30 s (Forever), Strider Kick on the Aimed/Multi-Shot timer, Summon Hawk x0.75, Tier 1 3P all four traps -3 s |
| 22419e204 | priest | Shadow Weaving 0.03 a stack, Improved Mind Flay 0.18 / 0.25 a tick (compounding as before) |
| aab9b8573 | rogue | Dec 7 wave (not re-derived line by line; class auditor) |
| 6fa538cb2 | shaman | Call of Thunder cost x0.5 (Forever), Lightning Mastery 2 min (Forever), Maelstrom Weapon 1/3/5/7/9% spell hit and 3% x rank a stack, Elemental 5P Lightning Mastery 16166 -30 s |
| 0b5449ddb | warrior, mage | Arms/Fury 5P Bloodrage 2687 -30 s; Prot 5P Last Stand 12975 -60 s; Mage 5P Arcane Power 12042 -60 s, Combustion +1, Fingers of Frost +5% (client 71309 rows) |
| 5f986aae7, 00e0ab66f, 6fe526031 | paladin, druid | tank and healer lines, Forever only |

Knock-on: `git grep` finds no other user of the old 143 / 100 values in sim/ or mksettings; the Forever paths both
go through `bestLearnedRank`, and forever_ranks_test.go covers the new tables.

## Findings

- Resolved mechanics-20261205-1 (Dec 4/7 class tuning, shared Hunter's Mark and Trueshot Aura) and
  mechanics-20261205-3 (Tier 1 3P/5P redesign).
- Note, not a finding: the Dec 7 wave (paladin, priest, rogue, shaman, druid) is simmed ahead of its live date; the
  hotfix post that confirms it should be checked next pass.
- Still open: -20261205-2 (Healthstone category), -20261204-1 (Sanctified Judgement), -20261127-1 (Talisman),
  -20261124-1 (Sayge), -20261118-2 (GCD by school), -20261104-1 (druid rows). None of their files moved.
