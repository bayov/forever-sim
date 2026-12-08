# Mechanics pass 131 (2026-12-08, master a557c7f2e, client 1.60.1.71309)

Result: quiet. No new findings; 12 open findings unchanged (none fixed on master).

## Get current

| Source | Read | New |
|---|---|---|
| Client build | `wago.py latest --probe 300` | none past 71309 |
| Hotfix pushes (wago.tools, wowf) | newest 114804 (was 114696) | 114780: cosmetic portal aura 1335423 and a teleport effect; 114802 / 114804: creature and game object rows. No shared-mechanic row |
| t/2403040 (hotfixes) | 17 posts, last 2026-12-05T02:13Z | none |
| t/2360696 (dev notes) | 8 posts, last 2026-11-04 | none |
| Blue tracker | to 2026-12-07T19:16Z | Forever short story video only |
| Daily update | TASKS.md / update_ledger.md, forever-update merges | none since 27934e88d |

## Commits since 27934e88d (sim Go, mksettings)

| Commit | Change | Check |
|---|---|---|
| 6b12ca689 | No 1% spell miss floor under Forever | User ruling from logs (2 misses in 17,559); settled, not re-litigated. Knock-on: binary and non-binary paths both clamp at 0 |
| 65cedfe2c | SpellFlagItemProcHit: no JoW mana, no chili roll from item strikes | JoW from logs; chili by user ruling (notes.md To Verify). Settled |
| 808b16247 | Holy Strength lands 10 ms after the hit | User's go, logs. Settled |
| a1df9b77a / c7101eb03 | Juju Power, Goblin Land Mine, Sapper on report requests | Juju Power 16323 +30 Str (aura 29) matches; Detonation 4043 450 Var 0.2489 = 394-506 matches; Sapper 13241 600/500 Var 0.5 = 450-750 / 375-625 matches; item category 24 60 s, Sapper 5 min match |
| 91bf59051 | Juju Flurry registered for every melee swinger | 16322 aura 9 +3%, 20 s, item cd 60 s, category recovery 10 s; the sim's speed-up with the auto damage cut matches aura 9 |
| e77f3b718 | Rage potions / Thistle Tea need the matching bar | No mechanic change |
| 33e12d2e1 | Comments on chili and Shadow Oil coefficients | Chili 15851 EffectBonusCoefficient 1 in 71309 (65, Var 0.123 = 61-69): the sim's 1.0 is the client value (tier 1), though the comment calls it unmeasured |

verdicts.md: pass 131 baseline line added with these values.
