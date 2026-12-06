# tank_mechanics pass 48

- master ba4bd132d (last pass fec6eefac), client 1.60.1.71309 (no newer build), result: findings (1 low).
- Watched files changed: sim/core/debuffs.go (Hunter's Mark ranks only, no tank reach), sim/paladin/{holy_shield,holy_shock,holy_talents,seal_of_fury}.go (158e24386, Dec 7 exact rows), sim/shaman/talents.go (d1c2861b9 Maelstrom Weapon item procs; c32b85984 comments), six tankbench requests (Warden and warrior Phase 0 gear re-ranks, equipment only).

## Protection paladin (Dec 7 rows, hotfix push 114696, tier 1)

| Spell | Client row (push 114696) | Sim | Verdict |
|---|---|---|---|
| Seal of Fury hit 20418 (r7) | 29, coef 0.082 | 29, SealOfFuryCoefficient 0.082 | right |
| Seal of Fury hit r4 | 16, 0.082 | 16, 0.082 | right |
| Judgement of Fury 20414 (r7) | 125 + 3.03/lvl, 0.352, spread 0.0876 | same | right |
| Judgement of Fury r4 / r3 | 61 + 2.29 (0.0976) / 44 + 2.07 (0.1) | same | right |
| Holy Shield r3 20928 | 125 a block, coef 0.065 | foreverDamage 125, 0.065 | right |
| Holy Shield r1/r2/r4 | not in the paged cache (search truncates at 25 rows) | 62 / 90 / 181 | commit's citation, not re-read |
| Seal of Fury absorb | 100% (pass 45/46) | shieldShare 1.0 | right |

The old x0.82 ForeverFuryDamageCut is removed everywhere, so no double cut. docs/tank_paladin.md:92/97/98 carry the new values.

## Warden shaman

- Maelstrom Weapon now skips SpellFlagSuppressEquipProcs hits (item procs), settled on the user's logs; no spell in sim/shaman carries the flag, so the Warden's own attacks still stack it. Spell hit 1/3/5/7/9 and 3%/stack/rank match push 114623's trait curves 129214/129216 (seen in the cached rows).
- Re-ranked gear (fddbd4ac0, cd6e2ab2e) changes no mechanic, but TestForeverWardenTank now fails (finding 20261206-1).

## Protection warrior
- Requests: equipment only (7bf01f007). `go test ./sim/warrior/tank_warrior/...` passes.

## Engine
- No change to the attack table, threat, Rage, tank sheet or tank score files this pass.

## Tests
- ok: sim/paladin/{holy,protection,retribution}, sim/shaman/elemental, sim/warrior/tank_warrior.
- FAIL: sim/shaman/warden TestForeverWardenTank (block/parry 4.8% < 5% floor); sim/shaman/enhancement TestEnhancement baseline drift (DPS 336.276 -> 336.559, TPS 295.2 -> 293.2), outside tank scope.

## Not done
- Blizzard forum posts not re-read this pass (state's hotfixes thread post 19 of Dec 5 stands).
- Holy Shield ranks 1/2/4 rows: a full "71309 spelleffect" hotfix search ran over 10 minutes and was stopped.
