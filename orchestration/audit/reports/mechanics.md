# Mechanics pass 132 (2026-12-09, master cf33db416, client 1.60.1.71346)

Result: quiet. No new findings; 12 open findings unchanged (none fixed on master). New tier 1
evidence added to mechanics-20261205-4 (Maelstrom Weapon) and mechanics-20261206-2 (Improved Mind Flay).

## Get current

| Source | Read | New |
|---|---|---|
| Client build | gate: 71309 -> 71346 | 71346 fetched (`wago.py fetch --set mechanics`), diffed by spell: ~185 rows |
| Sim Go / mksettings commits since bbf7b6741 | `git log` by sha | none (only the audit loop's own commit) |
| Daily update | TASKS.md / update_ledger.md, forever-update merges since bbf7b6741 | none |
| Forum (t/2403040, t/2360696, blue tracker) | not read: Discourse answered "performed this action too many times" (rate limit) | the Dec 7 hotfix post t/2403040/20 is known from TASKS.md (daily update); state's `*_seen` fields left as they were |
| Hotfix pushes on 71346 | `hotfixes.py fetch 1.60.1.71346` started; wago's paging is slow | not finished in this pass |

## 71346 vs 71309: shared rows

| Spell / table | Change | Sim |
|---|---|---|
| Hunter's Mark 1130 / 14323-14325 eff 1 | 26/59/98/143 -> 15/35/60/90 | matches (pass 128 values, debuffs.go) |
| Trueshot Aura 1299346/1299348/19506/20905/20906 | 20/35/50/75/100 -> 15/30/45/65/90 | matches (buffs.go) |
| Shadow Weaving 15258 | aura 270 bp 2 -> 3 | matches (priest/talents.go `foreverShadowWeavingPerStack = 0.03`) |
| Potion of Demon / Beast Slaying 11406 / 1252559 | + aura 131 RAP 180 vs type | not simulated (UI notSimulated); no request uses them |
| Increased / Timeworn Expertise, tank 2P rows | aura 593 bp -N -> aura 240 bp +N | no effect (item expertise from tooltips) |
| SpellItemEnchantment | no change | - |
| Onyxia NPC rows (Flame Breath, Wing Buffet, Fireball, Enrage) | Dec 7 retune | no Onyxia target in the sim |

## 71346: class bakes (all already in the sim)

| Class | Rows | Sim |
|---|---|---|
| Rogue | Eviscerate, Garrote, Rupture, Instant / Deadly Poison, Hemorrhage 40/145/210, Mutilate 100/50, Boot Knife, Aggression curve 83028 10/20/30, DWS curve 128136 50/100 | class_tuning_1207.go tables equal the rows (Garrote 109 at rank 6) |
| Paladin | Seal / Judgement of Fury, Holy Shield (-18%), Holy Shock heal, Oath of Light 10/2.91667/5.75, Righteous Fury 80, Improved RF curve 82954 | match (hotfix push 114623/114696 values) |
| Hunter | Arcane Shot x0.7, Summon Hawk 24/35/64/81 + 4%, Volley cat 2521 30 s, Strider Kick cat 2, Lone Wolf 15 | match |
| Shaman | Maelstrom Weapon 408498 eff 3/4, 408505 eff 2 bp 15; Call of Thunder -50% cost; Lightning Mastery 120 s | match; Maelstrom evidence added to mechanics-20261205-4 |
| Druid | Lacerate 20, Thick Hide 85346 100/200/300, Natural Reaction 85359 2..10 | match |
| Priest | Improved Mind Flay curve 83151 18/35 | sim 35 compounding; evidence added to mechanics-20261206-2 |

## Removed talents (Dec 7 "early development" talents)

TraitNode 104982 (hunter Lightning Reflexes duplicate, trait 134447), 105003 (Improved Serpent Sting,
134468) and 105865 (priest Holy Specialization duplicate, 135395) are gone in 71346, their curves set to 0.
The repo's trees use the kept nodes 110859 (Lightning Reflexes, 3..15%) and 110855 (Holy Specialization)
in tools/forever_talents/client, and no sim code models Improved Serpent Sting: no preset or search moves.
This answers the TASKS.md item of 2026-12-08 (TASKS.md belongs to other sessions).

## Left open

- Forum posts newer than the state's `*_seen` fields: re-read next pass (rate limited today).
- Hotfix rows logged against 71346 (push > 114804): the fetch was still paging at the end of the pass.
