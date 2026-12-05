# Fairness pass 75 (2026-12-05, master dcd34ff)

Previous: pass 74 at fb177b9 (last audited b15ab70); baseline sweep fb177b9. Client 1.60.1.71309. Full pass (sim/core buffs and debuffs, eight class directories, mage and warrior presets).

## What changed on master (b15ab70..dcd34ff, 23 commits)
Blizzard's Dec 4 / Dec 7 class tuning (t/2438971), step 1 of the class tuning round, plus client 71309's Tier 1 redesigns:
- 88182851e hunter: Hunter's Mark 143 -> 90 RAP, Trueshot Aura 100 -> 90 RAP (ranged AP only under Forever, so only hunters move), Arcane Shot x0.7, Lone Wolf 20% -> 15%, Volley 30 s, Strider Kick shared timer, Hawk x0.75, T1 3P traps.
- aab9b8573 rogue: Eviscerate +11%, Deadly +35%, Instant +20%, Garrote / Rupture +18%, Mutilate 100% and x1.5 poisoned, Aggression doubled, Hemorrhage 145/210%, Boot Knife, Death Mark cap.
- 6fa538cb2 shaman: Call of Thunder halves LB / CL cost, Lightning Mastery 2 min, Maelstrom Weapon spell hit and 3% a stack per rank on the Lightning Bolt; Elemental T1 5P.
- 22419e204 priest: Shadow Weaving 3% a stack (applying priest only), Improved Mind Flay 18/25%.
- 0b5449ddb warrior and mage T1 5P redesign; 6fe526031 bear; 5f986aae7 Protection paladin; 00e0ab66f Holy paladin (none moves a DPS build).
- 26c22a1c0 goldens; dcd34ff step 2 brief (re-tune, gear re-ranks for hunter RAP and rogue poison weapons, re-sim and race rows; not yet done).

## What I checked
- 5k race sweep (tools/audit/fairness/sweep.py) on the dcd34ff CLI; table in orchestration/fairness_report.md §1 and ref/fairness/table_baseline.md. New baseline dcd34ff.
- Movement against the fb177b9 baseline, each to its commit; every row of an untouched class (warlock, mage, warrior, druid cat / balance, Ret, Smite) is bit-identical, so no shared change leaked:

| Spec | Before | Now | Move | Cause |
|---|---|---|---|---|
| Subtlety | 799.6 | 990.7 | +23.9% | rogue tuning (Hemorrhage, Garrote / Rupture, poisons) |
| Mutilate | 825.5 | 954.9 | +15.7% | rogue tuning (Mutilate, poisons) |
| Seal Fate Swords | 881.0 | 980.9 | +11.3% | rogue tuning (Eviscerate, Aggression, poisons) |
| Combat Swords / SF Daggers | 867.4 / 855.9 | 945.0 / 930.1 | +8.9% / +8.7% | rogue tuning |
| Combat Daggers | 855.2 | 897.5 | +4.9% | rogue tuning |
| Enhancement (4 requests) | 952.3 | 1036.8 | +8.9% (variants +7.6 to +8.2%) | Maelstrom Weapon |
| Elemental | 850.3 | 866.4 | +1.9% | Call of Thunder, Lightning Mastery |
| Shadow / Shadow-Holy | 848.3 / 807.0 | 900.5 / 856.4 | +6.2% / +6.1% | Shadow Weaving, Improved Mind Flay |
| Lone Wolf | 1090.0 | 995.9 | -8.6% | Lone Wolf 15%, RAP, Arcane Shot |
| Marksmanship (3) | 1055.2 | 1013.9 | -3.9% | Hunter's Mark / Trueshot RAP, Arcane Shot |
| Beast Mastery (3) | 1018.2 | 981.8 | -3.6% | same |
| Survival (3) | 947.4 | 947.2 | 0 | melee rotation; the mark and aura are ranged AP only |

- Published against current: every tuned spec is 17 to 191 off its published number; the untouched ones within the existing results-20261205-1 drift. Expected mid-round: the step 2 brief re-sims every build. Not filed again; independent confirmation of results-20261205-1 and of the pending re-sim. The ranking as published is wrong until then: rogues go from the bottom half to 6th to 20th, Lone Wolf drops 1st to 4th, MM 2nd to 3rd, BM 4th to 8th, Enhancement goes 9th to 2nd. Top over bottom 1.60x -> 1.53x.
- Races: no tuned spec's best race changed against its report race except as noted on open findings (Subtlety Undead +5.2, MM Night Elf +1.1, LW High Order +1.3 as before).
- phase0_check.py: every DPS list is on a sim before the class tuning. The tuned specs' lists (rogue, hunter, shaman, Shadow) are now behind the rest; step 2 is to re-rank where a stat clearly moved (hunter RAP, rogue poison weapons). Not a finding yet: check after step 2 that Enhancement (spell hit from Maelstrom Weapon now caps differently) and Shadow were re-checked too, not only rogues and hunters.
- Survival casts Hunter's Mark but loses nothing: the mark adds ranged AP only (sim/core/debuffs.go:1312), consistent with its melee rotation.
- Explosives: the same nine requests still carry none (fairness-20261125-2).

## Findings
- New: none.
- Re-checked, still open: 20261205-1 (Frostfire Gnome +2.6), 20261204-1, 20261203-3 (Subtlety widened to +5.2), 20261125-1 (MM +1.1), 20261125-2, 20261125-3, 20261124-2, 20261118-1.

## Open items for the next pass
- After class tuning step 2 lands: check that every tuned spec was re-simmed together (one partial re-sim is the classic unfair state), that the tuned specs' Phase 0 lists were re-ranked or the reason recorded, and re-measure the explosive gain on the rogues.
