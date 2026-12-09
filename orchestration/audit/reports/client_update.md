# client_update pass 20 (2026-12-09, master cf33db4164)

Build: **1.60.1.71346** (wago.tools `latest --probe 300`), baseline 71309. Note for `.agents/skills/dps-report/state.json` `foreverClientBuild`: 1.60.1.71346.

## What was checked

- `table_summary.py 71309 71346`: Spell +18/~7, SpellEffect +30/-14/~158, SpellCooldowns ~5, SpellCategories +7/~7, SpellMisc +18/~17, TraitDefinitionEffectPoints +4, TraitNode -3, ItemSparse ~12 (no stat). SpellPower, SpellCastTimes, ItemEffect, SpellItemEnchantment, ChrRaces identical.
- `db2diff.py 71309 71346` (736 lines, 192 spells), `items_diff.py` (Bonding / Flags only), `enchant_diff.py` (nothing).
- Sources: Blizzard forum JSON was rate-limited for the thread; post 21 (Dec 8 hotfixes) read through `/posts/31244767.json`. foreverchanges.pro lists the Dec 7 and Dec 8 posts, not 71346 yet. wago hotfix-row walk for 71309 stopped (too slow); not needed, since the 2026-12-06 ledger section already holds pushes 114597/114623/114696.

## What 71346 is

The client copy of the Dec 7 class tuning (hotfix pushes 114597, 114623, 114696): Hunter (Arcane Shot, Hunter's Mark, Lone Wolf, Strider Kick, Summon Hawk, Trueshot Aura, Volley), Rogue (poisons, Eviscerate, Garrote, Rupture, Mutilate, Hemorrhage, Boot Knife), Shaman (Call of Thunder, Lightning Mastery, Maelstrom Weapon), Paladin (Holy Shield, Seal / Judgement of Fury, Righteous Fury, Holy Shock, Oath of Light), Lacerate, Shadow Weaving. Every value equals the push rows, all landed and checked on 2026-12-06 (ledger rows HUN-HF-13..17, SHR-HF-23/24, ROG-HF-10..19, SHA-HF-13..15, DRU-HF-09, PRI-HF-03, PAL-DEC7-*). The rest is NPC spells, slaying potions (+180 AP vs. type, not simulated), SoD expertise spells on no Forever item, and the Dec 7 talent removal: hunter Lightning Reflexes / Improved Serpent Sting parked nodes and a duplicate priest Holy Specialization, none in the sim's trees (answers the TASKS.md 2026-12-08 item on which talents went).

## Blizzard's Dec 8 hotfix (server, not in 71346): ledger rows SHR-HF-25..29, HUN-HF-18..20, WL-HF-10

| Row | Change | Status |
|---|---|---|
| SHR-HF-25 | Pet auto attack damage -20% (hunter, warlock) | missing, client_update-20261209-1 (high) |
| HUN-HF-18 | Pet hit from the hunter's ranged hit chance | wrong (probably), -20261209-2 |
| HUN-HF-19 | Summon Hawk Dec 7 cut was too large (no number) | wrong, -20261209-3 |
| SHR-HF-26 | Touch of the Grave 5% -> 4% max health | wrong, -20261209-4 |
| SHR-HF-27 | Iceblade / Warblade / Dreadfrost / Defias Enforcer proc fixes | minor, no request wears them |
| others | pet health, Mend Pet, Health Funnel, consumables +25%, Revelation | n/a |

Pet -20% sizing (scratch CLI: every pet's main-hand auto x0.8; 180 s, 20k iterations):

| Request | Seed | Before | After | Delta |
|---|---|---|---|---|
| hunter__beast-mastery | 1 | 1059.80 | 1003.50 | -56.30 (-5.31%) |
| hunter__beast-mastery | 1000003 | 1060.23 | 1003.89 | -56.34 (-5.31%) |
| hunter__marksmanship | 1 | 1047.06 | 1026.66 | -20.40 (-1.95%) |
| hunter__marksmanship | 1000003 | 1047.38 | 1026.98 | -20.40 (-1.95%) |
| hunter__survival | 1 | 1021.54 | 995.27 | -26.27 (-2.57%) |
| hunter__survival | 1000003 | 1022.34 | 996.05 | -26.29 (-2.57%) |
| hunter__lone-wolf | 1 / 1000003 | 1028.31 / 1028.78 | same | 0 |
| warlock__demonology | 1 | 923.56 | 913.27 | -10.29 (-1.11%) |
| warlock__demonology | 1000003 | 923.51 | 913.22 | -10.29 (-1.11%) |
| warlock__destruction | 1 | 898.56 | 889.60 | -8.96 (-1.00%) |
| warlock__destruction | 1000003 | 899.45 | 890.48 | -8.97 (-1.00%) |

## Findings

- New: 20261209-1 (high), -2 (medium), -3 (medium), -4 (low).
- Still open, no new evidence: 20261126-2, 20261120-1, 20261117-1/2/4, 20261110-2 and older.
