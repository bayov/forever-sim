# Healer mechanics, pass 44

- Master: 001cdfc3c (from dcd34ff4c7). Run: 2026-12-05. Result: quiet (no new findings). Forced after the class
  tuning round for Blizzard's "Class Tuning Incoming - December 4, 7" (t/2438971).
- Client: 1.60.1.71309 (wago latest, unchanged since pass 42). Blizzard: no post after t/2438971 to read.
- update_ledger.md: no new healer rows since pass 43 (PAL-HF-17/18 landed then).

## What changed (watched files, dcd34ff4c..001cdfc3c)

| File | Change | Healer effect |
|---|---|---|
| `ui/holy_paladin/apls/tank_healer.apl.json`, `tools/healbench/req/paladin_holy.json` | Holy Shock gate 50% -> 35%, main-heal gates 0.7x -> 0.8x | rotation only (healer_rotations) |
| `sim/paladin/protection/tank_test.go` | Protection test expectations | none |
| hunter, elemental results and tests | DPS | none |

No file under `sim/core`, `sim/paladin` (but the Protection test), `sim/priest`, `sim/shaman` or `sim/druid` code changed.

## Holy paladin (re-checked on this master)

| Spell / talent | Source | Sim | Verdict | Tier |
|---|---|---|---|---|
| Holy Shock heal 1-4 base | Blizzard 12-04: base healing +20% | `HolyShockHealBaseMultiplier = 1.2` (holy_shock.go:102) on the rank's low/high only | match (pass 43 verdict stands) | 1 (notes) |
| Oath of Light bonus | Blizzard 12-04: about +50% | `OathOfLightForeverMultiplier = 1.5` (holy_talents.go:179): 600 / 172.5 / 345 at 60 | match within "approximately" | 1 (notes) |

`go test -tags=with_db ./sim/paladin/holy/`: ok (`TestHolyShockHealDec7`, `TestOathOfLight` pin both).

## Priest: Shadow-only lines can't reach healing

| Line | Sim | Reaches a heal? |
|---|---|---|
| Shadow Weaving 3% a stack (talents.go:298-340) | an enemy aura; the multiplier is added to the priest's attack tables against enemy targets through `DamageDoneByCasterMultiplier`, and only for `SpellSchoolShadow` | no: that hook is applied in `TargetDamageMultiplier` (spell_result.go:837/876), the damage path; `calcHealingInternal` (spell_result.go:688) uses only `CasterHealingMultiplier`. Stacks are added only by Mind Blast, SW:P, SW:D and Devouring Plague |
| Improved Mind Flay 18/25% compounding (talents.go:210-218) | called only from `mind_flay.go:80`, per Mind Flay tick | no |
| Talents in the healer requests | `priest_holy`/`priest_holy_raid` 00500503113-x (no Shadow tree), `priest_discipline` 005005031330011531-0350510303 (no Shadow tree) | no points in either talent |

Verdict: no leak (code read, tier n/a). No priest healer preset can take Holy Shock; the check covers the Disc and Holy
lines the healbench runs.

## Engine

No engine file changed in range.

## Open

- Finding -10 (untested mechanics) stays open; nothing in this range adds or removes a heal test.
