# Mechanics pass 133 (2026-12-09, master bdc5bc098, client 1.60.1.71346)

Result: findings (1 new, low). 12 earlier open findings unchanged (none fixed on master).

## Get current

| Source | Read | New |
|---|---|---|
| Client build | state 71346; gate reports nothing newer | none |
| Sim Go / mksettings commits since cf33db416 | `git log` by sha | 5d35304c4 (six log rules), 25c99ba90 (comments only) |
| Daily update | TASKS.md / update_ledger.md since cf33db416 | build 71346 bake (already reviewed pass 132), Dec 8 pet hit / Summon Hawk, weapon-proc fix, pushes 114672-114860; failing tests on master |
| Forum t/2403040 | read posts 20 (Dec 7) and 21 (Dec 8, Kaivax 2026-12-09 01:09Z) | Dec 8: pet hit from ranged hit, Summon Hawk, pet auto attack -20%, pet health +25%, consumable / absorb items +25%, weapon-proc fix, Revelation fix |
| Forum t/2360696 | posts_count unchanged, newest post 10 (2026-11-04) | none |
| Blue tracker | not read this pass | - |

## 5d35304c4: six rules from the user's Forever logs

All are log-sourced (72 logs, Oct 21 to Dec 8, build 1.60.1) and recorded as settled in notes.md:187-213 and
spec_assumptions.md; a rule measured from a Forever log wins, so none is a finding.

| Rule | Code | Check |
|---|---|---|
| Rage from hits taken: all our damage taken multipliers, before armor and block | rage.go `ForeverDamageTakenRageMods = ModsAll`, `foreverRageModifier` | consistent; Physical specials keep EV-0118's landed damage; bears share it |
| Mana-using attacker gives 0.57 (not its Physical specials) | rage.go:182, `Target.uses_mana` (proto 18), target.go:206 | no preset or mksettings target sets it, so no DPS request moves |
| Unbridled Wrath: white-mask hits only | warrior/talents.go | Heroic Strike / Cleave carry ProcMaskMeleeMHAuto (heroic_strike_cleave.go:34, 96), so they still proc |
| Reckless Swings: HS / Cleave spend only if landing on a target | reckless_swings.go | a Cleave missing the first target and landing on the second still spends once |
| Warrior Flurry: one charge per white swing under Forever | talents.go makeFlurryConsumptionTrigger | 0.5 s window kept outside Forever and for shaman |
| Demon melee crit = warlock spell crit | warlock/pet.go:116, :301 | EV-0081's 0.7% gone; notes.md:313 still Need to Verify (mechanics-20261209-1) |

25c99ba90: Blood Fury weapon part, comment-only (switch default 1 unchanged).

## Dec 8 hotfix post: shared rows

| Change | Sim | Tracked |
|---|---|---|
| Pet auto attack damage -20% | pet swings fit to older logs | client_update-20261209-1 |
| Hunter pet hit from ranged hit | hunter/pet.go | client_update-20261209-2 |
| Touch of the Grave 4% (was 5%) | racials_forever.go:630 still 5% | client_update-20261209-4 |
| Healthstones, consumable heals, absorb trinkets +25% | heals / absorbs only | no DPS request |
| Weapon-proc fix (Iceblade Hacker etc.) | forever_item_procs.go | TASKS.md, no request wears them |

## New finding

- mechanics-20261209-1 (low): notes.md:313 Succubus crit Need to Verify item is stale after 5d35304c4.
