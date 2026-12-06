# Healer mechanics, pass 46

- Master: ba4bd132d (from fec6eefac). Run: 2026-12-06. Result: quiet (no new findings).
- Client: 1.60.1.71309 (`wago.py latest`, unchanged since pass 42), with the Dec 7 hotfix pushes 114597, 114623 and
  114696 (realm rows on 71309, region 91; `orchestration/update_ledger.md` "Build 1.60.1.71309 plus hotfix pushes").
- Blizzard: nothing newer than the Dec 4 class tuning post (t/2438971) that reaches a heal; the ledger's Dec 7 section
  (586f25227, 427c661b3, af582dd92) is the only ledger change since pass 45.

## What changed (watched files, fec6eefac..ba4bd132d)

| File | Change | Healer effect |
|---|---|---|
| `sim/paladin/holy_shock.go` | Holy Shock heal under Forever takes push 114623's base points (137 / 187 / 276 / 384) instead of x1.2 on 114 / 156 / 230 / 320 | ranks 1 and 2 move by +0.2% / -0.1%; rank 3 and 4 (x1.2 exactly) unchanged |
| `sim/paladin/holy_talents.go` | Oath of Light per level from push 114623: 10 / 2.91667 / 5.75 (was x1.5: 10 / 2.875 / 5.75) | Flash of Light bonus 172.5 -> 175 at 60; Holy Light 600 and Holy Shock 345 unchanged |
| `sim/paladin/holy_shield.go`, `seal_of_fury.go` | Prot: push 114696 rows replace the x0.82 cut | none (no Holy preset casts them) |
| `sim/priest/talents.go` | Improved Mind Flay 18/35% (curve 83151) | none (Shadow only; no heal reads it) |
| `sim/shaman/talents.go` | Maelstrom Weapon: item proc hits give no stack; comments cite push 114623 | none (Restoration has no Maelstrom Weapon) |

## Spec table (Holy paladin, changed rows)

| Spell or talent | Client (71309+hf, push 114623) | Sim | Verdict | Tier |
|---|---|---|---|---|
| Holy Shock heal 1-4 (1311605, 25914, 25913, 25903) effect 0 | base 137 / 187 / 276 / 384, variance and 0.429 unchanged | `HolyShockHealForeverBase` scales the rank's span by base_new / base_old | match | 1 |
| Oath of Light (1328548) effects 0-2 per level | 10 / 2.91667 / 5.75 (600 / 175 / 345 at 60) | `OathOfLightForeverPerLevel` | match | 1 |

Client values are the ledger's PAL-DEC7-07/08 rows (push 114623, read 2026-12-06 by the update pass); the build's own
rows (71309 SpellEffect 1342007, 703629, 703628, 703683: 114 / 156 / 230 / 320; 1367618-20: 6.667 / 1.917 / 3.833)
are the old values they replace. An independent `hotfixes.py fetch --search "enus 11462"` re-walk was stopped after
40 min (too slow for a pass); the sim's values are the rows' exact numbers, so the match rests on the ledger reading.

## Engine

No file under `sim/core` or `tools/healbench` changed; every engine verdict in `ref/healer_mechanics/verdicts.md` stands.

## Tests

`go test -tags=with_db ./sim/paladin/... ./sim/priest/...`: ok. `TestOathOfLight` pins 600 / 175 / 345,
`TestHolyShockHealDec7` pins rank 4 (368.8 to 399.2; the same under both readings). Ranks 1-3 of the Dec 7 heal have
no test (adds to healer_mechanics-20261104-10, not a new finding).

## Findings

None new. Open: healer_mechanics-20261104-10 (untested heal paths).
