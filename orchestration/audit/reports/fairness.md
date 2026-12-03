# Fairness pass 72 (2026-12-03, master 39c0f8df0)

Previous: pass 71 at a80418a23 (baseline). Client 1.60.1.71139.

## What changed on master
- 08ddfa19d Dec 1 hotfixes: 15 health a Stamina point (players), +25% healing potions, Fingers of Frost once a Blizzard wave, Don Rodrigo's Band all classes, Magician's Cord for mages, priests, warlocks.
- 5f088bfe2 Dec 1 rulings (standards 45): +20% outdoor mob damage (leveling only), Fingers of Frost once a cast on Cone of Cold.
- PRs #137-#141: Chastise in Shadowform, Intensity on Incinerate, Fengus' Ferocity +115 spell power, Feralheart 4P Energy, Blackhand's Breadth mark always lands, Chain Lightning spends Clearcasting, Genesis on Hurricane / Tranquility; unique-equip bands; Enhancement presets.

## What I checked
- Full 5k race sweep of the 43 base requests (tools/audit/fairness/sweep.py, CLI 39c0f8df0), table below; replaces the baseline.
- phase0_check.py: no DPS-list '!' line new to this range (Destruction Spellblade +1.75, Enh Blackrock Slicer +1.77, BM trinket / ranged +1.0 / +1.2 are within the step 4 noise).
- New pool items: Magician's Cord on Affliction / Shadow / Destruction (paired 10k: -7.4 / -8.2 / -12.2, no finding); Don Rodrigo's Band infeasible (Exalted); Fengus' Ferocity in no request.
- Blackhand's Breadth on the ten melee / hunter requests that don't wear it (new tool tools/audit/fairness/swap.py, paired 10k): fairness-20261203-2.
- Undead after the Stamina change, paired 20k on the eight specs on another race: fairness-20261203-3.
- Open findings re-checked on the requests: Warblade still on 8 requests, no fillerExplosive on Fury / rogues / Ret, no StunImmune on Might of Shahram, Demonology / MM still Orc.

## Movement against the a80418a23 baseline
- Every Undead build +3 to +6: 08ddfa19d through Touch of the Grave (5% of max health, sim/core/racials_forever.go:557); the commit says DPS moves only in Undead presets.
- Fury, Fury 2H, Enhancement +0.7 to +1.0 at Orc: Blackhand's Breadth wearers, 3ad9ef6b0 (likely; not isolated).
- No other report-race row moved more than 0.3. No leak found.

## Published against current
The published numbers (4f9d0c887) lag up to +6.4 (rogues, Ret) on the same causes; the brief orders the re-sim after the Dec 1 fixes, and results-20261202-1 / the shared vs_published run (46 of 68 moved > 0.5) already cover it. Independent confirmation, not a new finding.

## Table (5k, seed 1)

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (a80418a23) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | High Order | 1090.0 | Windshaper 1087.4 / High Order | Night Elf (1088.7) | 1088.3 | +0.4 | 1090.1 (-0.0%) |
| 2 | Marksmanship | Night Elf | 1055.2 | Orc 1053.6 / Night Elf | Orc (1053.6) | 1052.4 | +1.2 | 1055.0 (+0.0%) |
| 3 | Feral | Night Elf | 1040.2 | Windshaper 1024.3 / Night Elf | Night Elf (1040.2) | 1040.4 | -0.2 | 1040.2 (+0.0%) |
| 4 | Beast Mastery | Orc | 1018.2 | Orc / Night Elf 1016.3 | Orc (1018.2) | 1018.5 | -0.3 | 1018.4 (-0.0%) |
| 5 | Fury (two-hand) | Orc | 991.8 | Orc / Night Elf 986.2 | Orc (991.8) | 990.5 | +1.3 | 991.1 (+0.1%) |
| 6 | Fury (dual wield) | Undead | 982.0 | Undead / High Order 977.2 | Orc (977.2) | 976.4 | +0.8 | 976.7 (+0.5%) |
| 7 | Retribution | Undead | 959.3 | Undead / Human 951.2 | Undead (959.3) | 953.0 | +6.3 | 955.1 (+0.4%) |
| 8 | Enhancement | Orc | 947.0 | Orc / Dwarf 940.8 | Orc (947.0) | 947.0 | +0.0 | 946.0 (+0.1%) |
| 9 | Survival | Orc | 942.0 | Orc / High Order 939.9 | Orc (942.0) | 941.1 | +0.9 | 942.0 (+0.0%) |
| 10 | Arms | Undead | 940.2 | Undead / Night Elf 932.6 | Orc (936.5) | 934.7 | +1.8 | 936.2 (+0.4%) |
| 11 | Affliction | Undead | 933.9 | Undead / Human 928.5 | Undead (933.9) | 930.1 | +3.8 | 930.7 (+0.3%) |
| 12 | Fire | Undead | 919.7 | Undead / Gnome 918.4 | Human (917.2) | 917.0 | +0.2 | 918.4 (+0.1%) |
| 13 | Demonology | Undead | 898.6 | Undead / Human 890.0 | Orc (891.3) | 891.5 | -0.2 | 895.7 (+0.3%) |
| 14 | Rogue Seal Fate Swords | Undead | 881.0 | Undead / Night Elf 873.7 | Undead (881.0) | 875.3 | +5.7 | 875.7 (+0.6%) |
| 15 | Destruction | Undead | 872.9 | Undead / Human 865.7 | Orc (868.4) | 867.5 | +0.9 | 870.0 (+0.3%) |
| 16 | Rogue Combat Swords | Undead | 863.5 | Undead / High Order 854.2 | Undead (863.5) | 858.0 | +5.5 | 858.0 (+0.6%) |
| 17 | Frostfire | Human | 862.6 | Undead 861.2 / Human | Human (862.6) | 861.2 | +1.4 | 862.6 (+0.0%) |
| 18 | Rogue Seal Fate Daggers | Undead | 852.5 | Undead / Night Elf 842.8 | Undead (852.5) | 846.7 | +5.8 | 847.0 (+0.6%) |
| 19 | Rogue Combat Daggers | Undead | 851.6 | Undead / Gnome 843.4 | Undead (851.6) | 845.2 | +6.4 | 845.8 (+0.7%) |
| 20 | Elemental | Windshaper | 850.3 | Windshaper / Dwarf 841.8 | Windshaper (850.3) | 849.1 | +1.2 | 850.3 (+0.0%) |
| 21 | Shadow | Undead | 848.3 | Undead / Human 841.1 | Undead (848.3) | 845.2 | +3.1 | 845.2 (+0.4%) |
| 22 | Balance | Night Elf | 837.5 | Windshaper 832.1 / Night Elf | Night Elf (837.5) | 836.8 | +0.7 | 837.5 (+0.0%) |
| 23 | Arcane | Undead | 835.9 | Undead / Gnome 831.6 | Gnome (831.6) | 831.0 | +0.6 | 832.2 (+0.4%) |
| 24 | Destruction Fire | Undead | 827.5 | Undead / Human 817.3 | Undead (827.5) | 823.6 | +3.9 | 823.9 (+0.4%) |
| 25 | Rogue Mutilate | Undead | 822.4 | Undead / Gnome 813.6 | Undead (822.4) | 817.2 | +5.2 | 817.0 (+0.7%) |
| 26 | Rogue Subtlety | Undead | 797.9 | Undead / Night Elf 795.2 | Night Elf (795.2) | 794.9 | +0.3 | 795.2 (+0.3%) |
| 27 | Frost | Undead | 727.3 | Undead / High Order 724.9 | High Order (724.9) | 724.2 | +0.7 | 724.9 (+0.3%) |
| 28 | Smite | Undead | 682.3 | Undead / Human 663.4 | Undead (682.3) | 678.6 | +3.7 | 678.9 (+0.5%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 786.9 | 780.0 (at Night Elf 779.8) | 786.9 |
| hunter__beast-mastery-tallstrider | Night Elf | 959.8 | 959.1 (at Orc 959.8) | 959.5 |
| hunter__beast-mastery-wolf | Orc | 972.6 | 972.4 (at Orc 972.6) | 971.9 |
| hunter__marksmanship-tallstrider | Night Elf | 1023.5 | 1018.7 (at Orc 1019.7) | 1022.0 |
| hunter__marksmanship-wolf | Night Elf | 1029.1 | 1025.7 (at Orc 1025.9) | 1028.6 |
| hunter__survival-tallstrider | Orc | 909.3 | 908.5 (at Orc 909.3) | 909.3 |
| hunter__survival-wolf | Orc | 917.7 | 917.8 (at Orc 917.7) | 917.7 |
| paladin__level_60_shock_ret | Undead | 891.7 | 887.6 (at Undead 891.7) | 887.9 |
| paladin__level_60_sub_holy | Dwarf | 926.9 | 922.3 (at Undead 925.8) | 924.2 |
| priest__shadow-holy | Undead | 807.0 | 803.5 (at Undead 807.0) | 803.9 |
| shaman__elemental-level60-mana-tide | Windshaper | 837.0 | 836.9 (at Windshaper 837.0) | 837.0 |
| shaman__enhancement-imp-gw | Orc | 939.8 | 940.8 (at Orc 939.8) | 939.7 |
| shaman__enhancement-mana-tide | Orc | 856.5 | 856.8 (at Orc 856.5) | 856.7 |
| shaman__enhancement-water-shield | Orc | 898.1 | 899.5 (at Orc 898.1) | 899.2 |
| warlock__affliction_shadow_bolt | Undead | 820.1 | 814.8 (at Orc 812.7) | 817.2 |

Top over bottom: 1.60x

## Findings
- New: fairness-20261203-3 (medium) Undead best race for eight specs; fairness-20261203-2 (medium) Blackhand's Breadth re-pick on Survival, Feral, rogues.
- Still open: 20261203-1, 20261202-1, 20261201-2, 20261126-3, 20261125-1, 20261125-2, 20261125-3 (folded into 20261203-3).
