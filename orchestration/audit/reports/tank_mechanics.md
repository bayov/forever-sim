# Report: tank_mechanics, pass 54

- master cf33db416 (from bbf7b6741), 2026-12-09. Result: quiet.
- Why due: client 1.60.1.71309 -> 1.60.1.71346. No watched code changed (only the audit loop's own commit).
- Blizzard forum threads (2403040, 2438971, 2360696): rate-limited ("too many times"), not re-read this pass;
  last read 2026-12-09T00:44Z by the loop's client check.

## What 71346 changed for tanks

`wago.py diff --set mechanics 1.60.1.71309 1.60.1.71346` (and the SpellEffect / CurvePoint tables in full). The build
folds the Dec 7 class tuning (Blizzard 2026-12-04, t/2438971; hotfix push 114696 on 71309+hf) into the client's own
tables. Every tank row it touches already matched the sim, which took them from the notes and the hotfix:

| Spec | Row | 71309 | 71346 | Sim | Verdict | Tier |
|---|---|---|---|---|---|---|
| Prot paladin | Righteous Fury 25780 eff 4 (all schools threat) | 33 | 80 | 1.8 (righteous_fury.go:12), Holy eff 0 x1.9 kept | right | 1 |
| Prot paladin | Improved Righteous Fury 20468 curve | -3/-6/-9 | -4/-8/-12 | 0.04 a rank (righteous_fury.go:16) | right | 1 |
| Prot paladin | Holy Shield ranks, base / coef | 75..221, 0.08 | 62..181, 0.065 | 0.065 and the Dec 7 bases (holy_shield.go:17-38) | right | 1 |
| Prot paladin | Seal of Fury hit, coef | 6..35, 0.10 | 5..29, 0.082 | 0.082 and Dec 7 bases (seal_of_fury.go:46) | right | 1 |
| Prot paladin | Seal of Fury absorb (eff 1) | 50 | 100 | 100% (seal_of_fury.go:79) | right | 1 |
| Prot paladin | Judgement of Fury base / per level / coef | 23..153, 0.429 | 19..125, 0.352 | 0.352 and Dec 7 rows (seal_of_fury.go:47) | right | 1 |
| Bear | Lacerate weapon a stack (5 rows) | 10 | 20 | 0.2 (bear_attacks.go:289) | right | 1 |
| Bear | Natural Reaction 417051 curve | 1..5 | 2..10 | 2% a point (talents.go:82) | right | 1 |
| Bear | Thick Hide 16929 eff 0 curve | 67/133/200 | 100/200/300 | 1.0 a Defense point (bear.go:52) | right | 1 |

Before this build these rows were notes-only or hotfix-only (pass 45); they now rest on the client's own tables.
Threat multipliers other than Righteous Fury's (Maul x1.2, Lacerate x1.5 / x2.3, Primal Bite x2.1, Seal / Judgement of
Fury and Holy Shield x0.82 threat) are not in the client and stay tier 1 notes.

## Other changes checked, no tank effect

- Expertise auras (Increased Expertise 1-3, Timeworn Expertise, SoD tank 2P bonuses, RAQ Feral 3P): aura 593 with
  negative points -> aura 240 with positive points. The sim reads item Expertise from tooltips
  (tools/database/forever_wowhead.go), not these auras, so nothing moves.
- Onyxia's Wing Buffet / Fireball / Flame Breath (18500 / 18392 / 18435) and new boss spells: no sim encounter
  references them (sim/encounters has BWL and Naxxramas only).
- Lightning Mastery cooldown 180 -> 120 s, Maelstrom Weapon's new curves: no Warden preset takes either.
- Rogue, hunter, priest (Holy Specialization, Shadow Weaving, Improved Mind Flay), Holy Shock, Oath of Light (healer):
  not tanks.

## Open findings

Unchanged on this master: 20261207-1, 20261206-1, 20261205-2 (the client still carries Righteous Fury's two threat
rows, Holy 90 and all 80; no new evidence on how they stack), 20261202-1, 20261124-4, 20261124-3, 20261117-1,
20261108-1, 20261107-1.

## New findings

None.

## Tooling note

`wago.py diff --by-spell` fails with KeyError 'SpellID' on SpellName (keyed by ID); the plain diff works.
