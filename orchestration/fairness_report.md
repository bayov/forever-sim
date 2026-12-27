# Fairness report: Level 60 DPS presets (2026-10-12)

From the fairness auditor. The question this answers: is every DPS spec simmed under equally strong and equally representative conditions, so their numbers compare? Six passes over all nine class branches, 09:50 to 15:10 UTC. Final heads (rogue re-swept at edd0ff7 after its Murder fix): warrior 82610f8, paladin e855d22, hunter d4554f1, rogue 6df047e, priest 3da596a, shaman 6bc4225, mage c2a9f7a, warlock 820c83b, druid 672e891.

Method: each class's shipped Level 60 build (gear, talents, APL), built with mksettings and run with wowsimcli. I read code and logs and did not use rotopt. Measurements change one input at a time against the same seed. Two switches existed only in my local worktrees and were never pushed: one turns weapon racials off, one skips set-bonus tiers.

## 1. Cross-spec table (master 092384d94: Phase 1 sets (standards 43, 2026-12-10), 170 ± 20 s fights (standards 46), client 1.60.1.71619 and the Dec 16-24 hotfixes, Warcraft Logs batches 4-11, aura-65 casting-speed no-stack (43f2904bd, 870d6bafb), Enhancement Stormstrike hold (1e3c0144a), Shadow 115 ms channel delay (a52c7907a); full report re-sim at bcb7af55a, published 092384d94; pass 89, 2026-12-27)

No race sweep this pass: the table is the publish itself, ui/dps_report/data/builds.json (main runs at 20,000 iterations, race tables at 10,000, each race on its faction's set). "Before" is the previous publish, fa9a1d54a (also 170 s and Phase 1). Duty and encounter builds are left out. The earlier tables below are 180 s on Phase 0 sets and don't compare with this one (standards 46).

| # | Build | Report race | DPS (published) | Best race (+gap) | Best Horde / Alliance | Before (fa9a1d54a) | Move |
|---|---|---|---|---|---|---|---|
| 1 | Rogue Subtlety | Undead | 1239.9 | Undead | Undead 1239.9 / Night Elf 1232.2 | 1276.5 | -2.9% |
| 2 | Rogue Seal Fate Swords | Undead | 1192.0 | Gnome | Undead 1192.0 / Gnome 1192.0 | 1191.0 | +0.1% |
| 3 | Warrior Fury | Orc | 1181.5 | Orc | Orc 1181.5 / High Order 1178.7 | 1208.9 | -2.3% |
| 4 | Warrior Fury 2H | Orc | 1177.9 | Orc | Orc 1177.9 / High Order 1168.5 | 1187.3 | -0.8% |
| 5 | Rogue Combat Swords | Undead | 1171.7 | Orc (+0.8) | Orc 1172.5 / Gnome 1168.3 | 1165.2 | +0.6% |
| 6 | Warrior Arms | Orc | 1165.1 | Orc | Orc 1165.1 / High Order 1162.4 | 1171.1 | -0.5% |
| 7 | Shaman Enhancement | Orc | 1162.9 | Orc | Orc 1162.9 / Dwarf 1153.3 | 1210.9 | -4.0% |
| 8 | Druid Feral | Night Elf | 1158.6 | Windshaper (+2.0) | Windshaper 1160.6 / Night Elf 1158.6 | 1175.7 | -1.5% |
| 9 | Shaman Enh Imp GW | Orc | 1152.6 | Orc | Orc 1152.6 / Dwarf 1143.8 | 1200.2 | -4.0% |
| 10 | Hunter Survival | Orc | 1131.2 | Orc | Orc 1131.2 / High Order 1129.0 | 1124.8 | +0.6% |
| 11 | Rogue Seal Fate Daggers | Undead | 1129.9 | Gnome (+0.7) | Undead 1129.9 / Gnome 1130.6 | 1140.6 | -0.9% |
| 12 | Hunter Beast Mastery | Orc | 1125.9 | Orc | Orc 1125.9 / High Order 1124.7 | 1113.3 | +1.1% |
| 13 | Hunter Marksmanship | Orc | 1124.1 | High Order (+0.6) | Orc 1124.1 / High Order 1124.7 | 1121.2 | +0.3% |
| 14 | Hunter Lone Wolf | Night Elf | 1112.7 | High Order (+4.4) | Windshaper 1114.5 / High Order 1117.1 | 1115.1 | -0.2% |
| 15 | Hunter Survival Wolf | Orc | 1104.8 | Orc | Orc 1104.8 / High Order 1102.9 | 1098.9 | +0.5% |
| 16 | Rogue Combat Daggers | Undead | 1097.4 | Undead | Undead 1097.4 / Gnome 1096.0 | 1098.0 | -0.1% |
| 17 | Shaman Enh Water Shield | Orc | 1096.4 | Orc | Orc 1096.4 / Dwarf 1087.1 | 1142.6 | -4.0% |
| 18 | Hunter Survival Tallstrider | Orc | 1096.3 | Orc | Orc 1096.3 / High Order 1095.2 | 1090.3 | +0.6% |
| 19 | Hunter Marksmanship Wolf | Orc | 1094.1 | High Order (+1.6) | Orc 1094.1 / High Order 1095.7 | 1091.6 | +0.2% |
| 20 | Hunter Marksmanship Tallstrider | Orc | 1087.6 | High Order (+2.0) | Orc 1087.6 / High Order 1089.6 | 1085.1 | +0.2% |
| 21 | Paladin Ret twist | Undead | 1080.6 | Undead | Undead 1080.6 / Human 1077.3 | 1131.7 | -4.5% |
| 22 | Rogue Mutilate | Undead | 1076.6 | Gnome (+0.6) | Undead 1076.6 / Gnome 1077.2 | 1081.4 | -0.4% |
| 23 | Hunter Beast Mastery Wolf | Orc | 1074.5 | High Order (+0.5) | Orc 1074.5 / High Order 1075.0 | 1062.8 | +1.1% |
| 24 | Hunter Beast Mastery Tallstrider | Orc | 1063.0 | High Order (+0.5) | Orc 1063.0 / High Order 1063.5 | 1051.3 | +1.1% |
| 25 | Warlock Demonology | Orc | 1054.4 | Orc | Orc 1054.4 / Human 1050.0 | 1041.6 | +1.2% |
| 26 | Mage Fire | Human | 1052.0 | Gnome (+4.9) | Undead 1055.2 / Gnome 1056.9 | 1004.2 | +4.8% |
| 27 | Shaman Enh Mana Tide | Orc | 1048.9 | Orc | Orc 1048.9 / Dwarf 1039.8 | 1094.9 | -4.2% |
| 28 | Paladin Ret sub-Holy | Undead | 1042.4 | Dwarf (+2.0) | Undead 1042.4 / Dwarf 1044.4 | 1090.3 | -4.4% |
| 29 | Priest Shadow | Undead | 1025.9 | Troll (+0.7) | Troll 1026.6 / Human 1021.9 | 1040.5 | -1.4% |
| 30 | Warlock Destruction | Orc | 1023.2 | Orc | Orc 1023.2 / Human 1019.2 | 1014.1 | +0.9% |
| 31 | Shaman Elemental | Windshaper | 1015.5 | Windshaper | Windshaper 1015.5 / Dwarf 1001.3 | 1018.6 | -0.3% |
| 32 | Paladin Ret Shock | Undead | 1006.6 | Dwarf (+1.2) | Undead 1006.6 / Dwarf 1007.8 | 1042.5 | -3.4% |
| 33 | Warlock Affliction | Undead | 999.3 | Orc (+1.9) | Orc 1001.2 / Human 995.5 | 1013.4 | -1.4% |
| 34 | Shaman Elemental Mana Tide | Windshaper | 998.3 | Windshaper | Windshaper 998.3 / Dwarf 984.3 | 1001.5 | -0.3% |
| 35 | Mage Frostfire | Human | 982.4 | Undead (+0.9) | Undead 983.3 / Gnome 983.1 | 963.5 | +2.0% |
| 36 | Warlock Affliction Shadow Bolt | Orc | 982.4 | Orc | Orc 982.4 / Human 978.6 | 972.2 | +1.0% |
| 37 | Priest Shadow + Holy | Undead | 980.7 | Troll (+0.2) | Troll 980.9 / Human 976.3 | 994.7 | -1.4% |
| 38 | Druid Balance | Night Elf | 977.6 | High Order (+0.5) | Windshaper 977.3 / High Order 978.1 | 985.8 | -0.8% |
| 39 | Mage Arcane | Gnome | 955.5 | Gnome | Undead 953.5 / Gnome 955.5 | 907.8 | +5.3% |
| 40 | Warlock Destruction Fire | Undead | 942.4 | Undead | Undead 942.4 / Human 933.4 | 949.3 | -0.7% |
| 41 | Druid Balance Wrath | Night Elf | 905.7 | High Order (+0.7) | Windshaper 905.7 / High Order 906.4 | 919.4 | -1.5% |
| 42 | Mage Frost | High Order | 828.9 | Undead (+1.1) | Undead 830.0 / High Order 828.9 | 829.2 | -0.0% |
| 43 | Priest Smite | Undead | 711.5 | Undead | Undead 711.5 / Gnome 697.8 | 721.4 | -1.4% |

Top over bottom (base builds): 1.74x

- What moved: 40 of 68 builds by 1% or more, each from its own class's commits (pass 89 report): mages up (Dec 22 nuke damage 492e8298f; Arcane +5.3%, Fire +4.8%), paladins down 3.4% to 4.5% and Enhancement 4% (log fixes, Shadow Oil and chili without spell power aa73820ae, casting-speed no-stack), Subtlety -2.9%, Fury DW -2.3%, Feral, Balance, Shadow, Affliction and Smite about -1.4%, pets up about 1% for hunters and demon warlocks alike (b84b46873). No class without a change moved.
- Ranking (the 37 builds without a duty, encounter or pet variant): Subtlety stays 1st; Enhancement falls 2nd -> 7th, Ret twist 12th -> 17th, Ret Shock 21st -> 26th; Fire rises 27th -> 20th, Arcane 35th -> 33rd (past Destruction Fire and Balance Wrath).
- Shared checks: every request has the same encounter, target, raid hits and reaction time; the only class-specific setting is the priests' 115 ms channel delay (fairness-20261227-1, needs a user ruling: Arcane -5.4, Frost -3.4, Fire -1.4 with it). The casting-speed no-stack rule reaches every aura-65 source the sim has; the builds that stack Arcanum still gain from the second one (Ret +3.5, Enhancement +2.9).
- Races (1 or more over the report race): Fire Gnome +4.9, Lone Wolf High Order +4.5, Ret sub-Holy Dwarf +2.0 to +2.2, Feral Windshaper +2.0, Balance FF duties High Order +1.3 / +2.0, Affliction Orc +1.9, MM variants High Order +1.6 / +1.9, Ret Shock Dwarf +1.2, Frost Undead +1.1 (fairness-20261227-2 and the older race findings). Demonology, Destruction and Shadow Bolt are Orc-best again; Frostfire's Gnome gap closed with 156044b6e.

<details><summary>Previous §1 (bdc5bc098, 2026-12-09)</summary>
### 1 (superseded 2026-12-27, 092384d94) Cross-spec table (master bdc5bc098: six rules settled by the user's Forever logs (5d35304c4): Unbridled Wrath only on white swings, Heroic Strike and Cleave; warrior Flurry one charge a white swing; Reckless Swings keeps its charge on a full miss; Rage from hits taken after every damage taken modifier, 0.57 from mana users (the generic boss has none); a demon's melee crit is the warlock's spell crit; warrior and warlock builds re-simmed and published (9380ad279); client 1.60.1.71309; pass 88, 2026-12-09)

Full pass: 5k race sweep (seed 1, every race, report requests with only the race changed) of all 43 base requests on the bdc5bc098 CLI. "Report's published" is ui/dps_report/data/builds.json (table.py with BUILDS=; the metas' published.dps lag, results-20261206-1).

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (a557c7f2e) |
|---|---|---|---|---|---|---|---|---|
| 1 | Enhancement | Orc | 1077.8 | Orc / Dwarf 1065.5 | Orc (1077.8) | 1078.0 | -0.2 | 1077.8 (+0.0%) |
| 2 | Rogue Seal Fate Swords | Undead | 1073.3 | Undead / Night Elf 1067.3 | Undead (1073.3) | 1072.8 | +0.5 | 1073.3 (+0.0%) |
| 3 | Feral | Night Elf | 1066.9 | Windshaper 1062.5 / Night Elf | Night Elf (1066.9) | 1067.1 | -0.2 | 1066.9 (+0.0%) |
| 4 | Beast Mastery | Orc | 1060.2 | Orc / High Order 1055.8 | Orc (1060.2) | 1059.8 | +0.4 | 1060.2 (+0.0%) |
| 5 | Rogue Combat Swords | Undead | 1049.8 | Undead / High Order 1040.8 | Undead (1049.8) | 1048.4 | +1.4 | 1049.8 (+0.0%) |
| 6 | Fury (dual wield) | Undead | 1048.7 | Undead / High Order 1045.1 | Orc (1044.9) | 1045.2 | -0.3 | 1065.6 (-1.6%) |
| 7 | Rogue Subtlety | Undead | 1048.1 | Undead / Night Elf 1038.6 | Undead (1048.1) | 1047.3 | +0.8 | 1048.1 (+0.0%) |
| 8 | Marksmanship | High Order | 1047.6 | Orc 1047.3 / High Order | Orc (1047.3) | 1047.1 | +0.2 | 1047.6 (+0.0%) |
| 9 | Fury (two-hand) | Orc | 1045.5 | Orc / Night Elf 1039.1 | Orc (1045.5) | 1044.4 | +1.1 | 1049.9 (-0.4%) |
| 10 | Lone Wolf (hunter) | High Order | 1031.8 | Windshaper 1028.7 / High Order | Night Elf (1028.6) | 1028.3 | +0.3 | 1031.8 (+0.0%) |
| 11 | Survival | Orc | 1023.0 | Orc / High Order 1019.9 | Orc (1023.0) | 1021.5 | +1.5 | 1023.0 (+0.0%) |
| 12 | Arms | Undead | 1019.8 | Undead / High Order 1013.8 | Orc (1018.0) | 1017.5 | +0.5 | 1025.6 (-0.6%) |
| 13 | Rogue Seal Fate Daggers | Undead | 1016.8 | Undead / Gnome 1013.5 | Undead (1016.8) | 1016.2 | +0.6 | 1016.8 (+0.0%) |
| 14 | Retribution | Undead | 992.1 | Undead / Human 987.5 | Undead (992.1) | 992.9 | -0.8 | 992.1 (+0.0%) |
| 15 | Rogue Mutilate | Undead | 980.1 | Undead / Gnome 973.1 | Undead (980.1) | 979.4 | +0.7 | 980.1 (+0.0%) |
| 16 | Rogue Combat Daggers | Undead | 977.1 | Undead / Gnome 971.2 | Undead (977.1) | 976.9 | +0.2 | 977.1 (+0.0%) |
| 17 | Shadow | Undead | 950.3 | Undead / Human 942.4 | Undead (950.3) | 949.9 | +0.4 | 950.3 (+0.0%) |
| 18 | Affliction | Undead | 949.5 | Undead / Human 945.2 | Undead (949.5) | 949.0 | +0.5 | 949.5 (+0.0%) |
| 19 | Fire | Undead | 937.2 | Undead / Gnome 927.0 | Human (924.7) | 925.9 | -1.2 | 937.2 (+0.0%) |
| 20 | Demonology | Undead | 935.5 | Undead / Human 928.5 | Orc (931.2) | 930.5 | +0.7 | 928.9 (+0.7%) |
| 21 | Destruction | Undead | 910.6 | Undead / Human 904.7 | Orc (906.8) | 904.7 | +2.1 | 904.7 (+0.7%) |
| 22 | Elemental | Windshaper | 893.1 | Windshaper / Dwarf 882.7 | Windshaper (893.1) | 892.3 | +0.8 | 893.1 (+0.0%) |
| 23 | Balance | Night Elf | 870.1 | Windshaper 866.0 / Night Elf | Night Elf (870.1) | 869.0 | +1.1 | 870.1 (+0.0%) |
| 24 | Frostfire | Gnome | 868.9 | Undead 863.4 / Gnome | Human (866.1) | 866.6 | -0.5 | 868.9 (+0.0%) |
| 25 | Destruction Fire | Undead | 858.7 | Undead / Human 845.8 | Undead (858.7) | 858.2 | +0.5 | 858.7 (+0.0%) |
| 26 | Arcane | Undead | 853.7 | Undead / Gnome 852.0 | Gnome (852.0) | 851.7 | +0.3 | 853.7 (+0.0%) |
| 27 | Frost | Undead | 734.4 | Undead / High Order 730.8 | High Order (730.8) | 730.5 | +0.3 | 734.4 (+0.0%) |
| 28 | Smite | Undead | 704.9 | Undead / Human 686.7 | Undead (704.9) | 704.5 | +0.4 | 704.9 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 819.6 | 811.6 (at Night Elf 811.0) | 819.6 |
| hunter__beast-mastery-tallstrider | Orc | 1001.4 | 1000.9 (at Orc 1001.4) | 1001.4 |
| hunter__beast-mastery-wolf | Orc | 1014.8 | 1014.1 (at Orc 1014.8) | 1014.8 |
| hunter__marksmanship-tallstrider | High Order | 1014.2 | 1011.6 (at Orc 1012.6) | 1014.2 |
| hunter__marksmanship-wolf | High Order | 1020.5 | 1018.9 (at Orc 1018.6) | 1020.5 |
| hunter__survival-tallstrider | Orc | 988.6 | 988.3 (at Orc 988.6) | 988.6 |
| hunter__survival-wolf | Orc | 1000.0 | 997.8 (at Orc 1000.0) | 1000.0 |
| paladin__level_60_shock_ret | Undead | 948.1 | 948.4 (at Undead 948.1) | 948.1 |
| paladin__level_60_sub_holy | Dwarf | 960.6 | 960.5 (at Undead 960.5) | 960.6 |
| priest__shadow-holy | Undead | 905.9 | 905.5 (at Undead 905.9) | 905.9 |
| shaman__elemental-level60-mana-tide | Windshaper | 877.2 | 877.1 (at Windshaper 877.2) | 877.2 |
| shaman__enhancement-imp-gw | Orc | 1066.0 | 1065.7 (at Orc 1066.0) | 1066.0 |
| shaman__enhancement-mana-tide | Orc | 963.7 | 963.3 (at Orc 963.7) | 963.7 |
| shaman__enhancement-water-shield | Orc | 1012.8 | 1012.5 (at Orc 1012.8) | 1012.8 |
| warlock__affliction_shadow_bolt | Undead | 846.7 | 841.7 (at Orc 841.2) | 840.8 |

Top over bottom: 1.53x

- What moved since a557c7f2e: only Rage users and demon warlocks, all from 5d35304c4: Fury DW -16.9 at its best race (Orc -14.8), Arms -5.8 (Orc -5.1), Fury 2H -4.4; Demonology +6.6, Destruction +5.9, Affliction Shadow Bolt +5.9 (Succubus crit). Every other build 0.0 on the same seed. No leak.
- Ranking: Fury DW 4th -> 6th, Fury 2H 6th -> 9th, Arms 11th -> 12th; BM, Combat Swords, Subtlety, MM and Survival each up one. Demonology and Destruction keep their places.
- Published against current: every build within 1.3 at 20k (shared run) and within 2.1 at 5k (Destruction, as before).
- Races: Fire Undead +12.5, Demonology +4.3, Fury DW +3.8 (was +5.9), Destruction +3.8, Frost +3.6, Arms +1.8, Arcane +1.7, Shadow Bolt +5.5 (fairness-20261203-3); Lone Wolf High Order +3.2 (-20261207-1); Frostfire Gnome +2.8 (-20261205-1); MM variants High Order +1.6 / +1.9 (-20261125-1).
- Asymmetry checked: warrior Flurry now spends a charge a swing while Enhancement keeps one a 0.5 sec window; each rests on its own class's logs (the user's 345 of 353 pairs; EV-0010), so not a finding. The mana attacker Rage factor does not touch the generic boss.

</details>

<details><summary>Previous §1 (a557c7f2e, 2026-12-08)</summary>

### 1 (superseded 2026-12-09, bdc5bc098) Cross-spec table (master a557c7f2e: no 1% spell miss floor, 17% spell hit cap at level 63 (6b12ca689); item chance-on-hit strikes roll no chili / JoW (65cedfe2c); Holy Strength timing (808b16247); Juju Power and Goblin Land Mine for every melee build (a1df9b77a, c7101eb03); melee lists re-ranked (370ebf49f); Enhancement report list enh_report (15b2f29ff, b047ebe95); report re-simmed (848702739, d4e003ab1, de5ff48e7); client 1.60.1.71309; pass 85, 2026-12-08)

Full pass: 5k race sweep (seed 1, every race, report requests with only the race changed) of all 43 base requests on the a557c7f2e CLI. "Report's published" is now ui/dps_report/data/builds.json (the metas' published.dps lag, results-20261206-1).

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (86100bc47) |
|---|---|---|---|---|---|---|---|---|
| 1 | Enhancement | Orc | 1077.8 | Orc / Dwarf 1065.5 | Orc (1077.8) | 1078.0 | -0.2 | 1050.2 (+2.6%) |
| 2 | Rogue Seal Fate Swords | Undead | 1073.3 | Undead / Night Elf 1067.3 | Undead (1073.3) | 1072.8 | +0.5 | 1062.0 (+1.1%) |
| 3 | Feral | Night Elf | 1066.9 | Windshaper 1062.5 / Night Elf | Night Elf (1066.9) | 1067.1 | -0.2 | 1058.8 (+0.8%) |
| 4 | Fury (dual wield) | Undead | 1065.6 | Undead / High Order 1060.0 | Orc (1059.7) | 1060.7 | -1.0 | 1051.7 (+1.3%) |
| 5 | Beast Mastery | Orc | 1060.2 | Orc / High Order 1055.8 | Orc (1060.2) | 1059.8 | +0.4 | 1057.4 (+0.3%) |
| 6 | Fury (two-hand) | Orc | 1049.9 | Orc / Night Elf 1042.3 | Orc (1049.9) | 1049.3 | +0.6 | 1037.9 (+1.2%) |
| 7 | Rogue Combat Swords | Undead | 1049.8 | Undead / High Order 1040.8 | Undead (1049.8) | 1048.4 | +1.4 | 1037.6 (+1.2%) |
| 8 | Rogue Subtlety | Undead | 1048.1 | Undead / Night Elf 1038.6 | Undead (1048.1) | 1047.3 | +0.8 | 1042.8 (+0.5%) |
| 9 | Marksmanship | High Order | 1047.6 | Orc 1047.3 / High Order | Orc (1047.3) | 1047.1 | +0.2 | 1047.6 (+0.0%) |
| 10 | Lone Wolf (hunter) | High Order | 1031.8 | Windshaper 1028.7 / High Order | Night Elf (1028.6) | 1028.3 | +0.3 | 1031.4 (+0.0%) |
| 11 | Arms | Undead | 1025.6 | Undead / High Order 1020.7 | Orc (1023.1) | 1022.1 | +1.0 | 1015.8 (+1.0%) |
| 12 | Survival | Orc | 1023.0 | Orc / High Order 1019.9 | Orc (1023.0) | 1021.5 | +1.5 | 1018.2 (+0.5%) |
| 13 | Rogue Seal Fate Daggers | Undead | 1016.8 | Undead / Gnome 1013.5 | Undead (1016.8) | 1016.2 | +0.6 | 1012.4 (+0.4%) |
| 14 | Retribution | Undead | 992.1 | Undead / Human 987.5 | Undead (992.1) | 992.9 | -0.8 | 979.5 (+1.3%) |
| 15 | Rogue Mutilate | Undead | 980.1 | Undead / Gnome 973.1 | Undead (980.1) | 979.4 | +0.7 | 969.2 (+1.1%) |
| 16 | Rogue Combat Daggers | Undead | 977.1 | Undead / Gnome 971.2 | Undead (977.1) | 976.9 | +0.2 | 966.4 (+1.1%) |
| 17 | Shadow | Undead | 950.3 | Undead / Human 942.4 | Undead (950.3) | 949.9 | +0.4 | 949.6 (+0.1%) |
| 18 | Affliction | Undead | 949.5 | Undead / Human 945.2 | Undead (949.5) | 949.0 | +0.5 | 949.5 (+0.0%) |
| 19 | Fire | Undead | 937.2 | Undead / Gnome 927.0 | Human (924.7) | 925.9 | -1.2 | 933.6 (+0.4%) |
| 20 | Demonology | Undead | 928.9 | Undead / Human 921.2 | Orc (924.3) | 923.6 | +0.7 | 928.8 (+0.0%) |
| 21 | Destruction | Undead | 904.7 | Undead / Human 898.3 | Orc (900.7) | 898.6 | +2.1 | 903.3 (+0.2%) |
| 22 | Elemental | Windshaper | 893.1 | Windshaper / Dwarf 882.7 | Windshaper (893.1) | 892.3 | +0.8 | 890.6 (+0.3%) |
| 23 | Balance | Night Elf | 870.1 | Windshaper 866.0 / Night Elf | Night Elf (870.1) | 869.0 | +1.1 | 870.1 (+0.0%) |
| 24 | Frostfire | Gnome | 868.9 | Undead 863.4 / Gnome | Human (866.1) | 866.6 | -0.5 | 867.6 (+0.1%) |
| 25 | Destruction Fire | Undead | 858.7 | Undead / Human 845.8 | Undead (858.7) | 858.2 | +0.5 | 857.4 (+0.2%) |
| 26 | Arcane | Undead | 853.7 | Undead / Gnome 852.0 | Gnome (852.0) | 851.7 | +0.3 | 853.3 (+0.0%) |
| 27 | Frost | Undead | 734.4 | Undead / High Order 730.8 | High Order (730.8) | 730.5 | +0.3 | 734.4 (+0.0%) |
| 28 | Smite | Undead | 704.9 | Undead / Human 686.7 | Undead (704.9) | 704.5 | +0.4 | 699.5 (+0.8%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 819.6 | 811.6 (at Night Elf 811.0) | 819.6 |
| hunter__beast-mastery-tallstrider | Orc | 1001.4 | 1000.9 (at Orc 1001.4) | 998.9 |
| hunter__beast-mastery-wolf | Orc | 1014.8 | 1014.1 (at Orc 1014.8) | 1012.9 |
| hunter__marksmanship-tallstrider | High Order | 1014.2 | 1011.6 (at Orc 1012.6) | 1013.5 |
| hunter__marksmanship-wolf | High Order | 1020.5 | 1018.9 (at Orc 1018.6) | 1020.1 |
| hunter__survival-tallstrider | Orc | 988.6 | 988.3 (at Orc 988.6) | 984.4 |
| hunter__survival-wolf | Orc | 1000.0 | 997.8 (at Orc 1000.0) | 994.8 |
| paladin__level_60_shock_ret | Undead | 948.1 | 948.4 (at Undead 948.1) | 936.2 |
| paladin__level_60_sub_holy | Dwarf | 960.6 | 960.5 (at Undead 960.5) | 949.0 |
| priest__shadow-holy | Undead | 905.9 | 905.5 (at Undead 905.9) | 904.5 |
| shaman__elemental-level60-mana-tide | Windshaper | 877.2 | 877.1 (at Windshaper 877.2) | 877.1 |
| shaman__enhancement-imp-gw | Orc | 1066.0 | 1065.7 (at Orc 1066.0) | 1035.2 |
| shaman__enhancement-mana-tide | Orc | 963.7 | 963.3 (at Orc 963.7) | 937.4 |
| shaman__enhancement-water-shield | Orc | 1012.8 | 1012.5 (at Orc 1012.8) | 985.6 |
| warlock__affliction_shadow_bolt | Undead | 840.8 | 835.5 (at Orc 835.0) | 840.8 |

Top over bottom: 1.53x

- What moved since 86100bc47: Enhancement +27.6 (enh_report list, Juju Power); melee +4 to +14 from Juju Power, the land mine and the melee re-rank (Fury DW +13.9, Ret +12.6, Combat Swords +12.2, Fury 2H +12.0, SF Swords +11.3, Mutilate +10.9, Combat Daggers +10.7, Arms +9.8, Feral +8.1, Subtlety +5.3, Survival +4.8, SF Daggers +4.4, BM +2.8); casters at the hit cap gain from the miss-floor removal (Smite +5.4, Fire +3.6, Elemental +2.5, Destruction +1.4). All attributed.
- Ranking: Enhancement 5th -> 1st, SF Swords 1st -> 2nd, Feral 2nd -> 3rd, BM 3rd -> 5th, Fury 2H 8th -> 6th, Combat Swords 9th -> 7th, MM 6th -> 9th.
- Published against current: every build within 1.2 at 20k (fairness-20261207-3 resolved).
- Resolved this pass: fairness-20261207-4 (Juju Power), -20261207-3, -20261207-2 (enh_report), -20261205-2, -20261125-2 (land mines).
- Races: Fire Undead +12.5, Fury DW Undead +5.9, Demonology +4.6, Destruction +4.0, Frost +3.6, Arms +2.5, Arcane +1.7 (fairness-20261203-3); Lone Wolf High Order +3.2 (-20261207-1); Frostfire Gnome +2.8 (-20261205-1); MM variants High Order +1.6 / +1.9 (-20261125-1).
- Caster lists ranked before the 17% cap: results-20261207-3 (confirmed; only Priest re-checked).

</details>

<details><summary>Previous §1 (86100bc47, 2026-12-07)</summary>

### 1 (superseded 2026-12-08, a557c7f2e) Cross-spec table (master 86100bc47: Windfury Totem's strike is a special and never glances (105545876, log-settled); Enhancement Maelstrom Weapon x Concussion and item-proc Flurry (86e2e0f32, ec95bcc0e); hunter head / legs with the skips lifted and MM / BM / LW every-slot re-rank (3ef1476a7, dc5da2403, ee7eb8e54); priest Shadow / Smite re-rank (083899f76, 2ea7e092a); report regenerated before the Windfury fix (14bf7f2b3, 441fdec61); client 1.60.1.71309; pass 84, 2026-12-07)

Full pass: 5k race sweep (seed 1, every race, report requests with only the race changed) of all 43 base requests on the 86100bc47 CLI.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (aae89c250) |
|---|---|---|---|---|---|---|---|---|
| 1 | Rogue Seal Fate Swords | Undead | 1062.0 | Undead / Night Elf 1056.0 | Undead (1062.0) | 983.4 | +78.6 | 1035.5 (+2.6%) |
| 2 | Feral | Night Elf | 1058.8 | Windshaper 1054.0 / Night Elf | Night Elf (1058.8) | 1045.0 | +13.8 | 1053.9 (+0.5%) |
| 3 | Beast Mastery | Orc | 1057.4 | Orc / High Order 1053.7 | Orc (1057.4) | 1058.1 | -0.7 | 1028.0 (+2.9%) |
| 4 | Fury (dual wield) | Undead | 1051.7 | Undead / High Order 1047.3 | Orc (1048.5) | 977.7 | +70.8 | 1005.4 (+4.6%) |
| 5 | Enhancement | Orc | 1050.2 | Orc / Dwarf 1038.7 | Orc (1050.2) | 1040.5 | +9.7 | 1043.4 (+0.7%) |
| 6 | Marksmanship | Orc | 1047.6 | Orc / High Order 1047.1 | Orc (1047.6) | 1047.0 | +0.6 | 1017.9 (+2.9%) |
| 7 | Rogue Subtlety | Undead | 1042.8 | Undead / Night Elf 1034.9 | Undead (1042.8) | 1026.3 | +16.5 | 1020.0 (+2.2%) |
| 8 | Fury (two-hand) | Undead | 1037.9 | Undead / Night Elf 1030.4 | Orc (1036.8) | 993.0 | +43.8 | 1012.3 (+2.5%) |
| 9 | Rogue Combat Swords | Undead | 1037.6 | Undead / High Order 1030.1 | Undead (1037.6) | 945.1 | +92.5 | 1011.8 (+2.5%) |
| 10 | Lone Wolf (hunter) | High Order | 1031.4 | Windshaper 1028.4 / High Order | Night Elf (1028.2) | 1028.2 | +0.0 | 1020.7 (+1.0%) |
| 11 | Survival | Orc | 1018.2 | Orc / High Order 1016.3 | Orc (1018.2) | 988.4 | +29.8 | 971.2 (+4.8%) |
| 12 | Arms | Undead | 1015.8 | Undead / High Order 1012.7 | Orc (1014.1) | 973.2 | +40.9 | 994.0 (+2.2%) |
| 13 | Rogue Seal Fate Daggers | Undead | 1012.4 | Undead / Gnome 1010.0 | Undead (1012.4) | 945.3 | +67.1 | 994.9 (+1.8%) |
| 14 | Retribution | Undead | 979.5 | Undead / Human 975.4 | Undead (979.5) | 959.8 | +19.7 | 971.4 (+0.8%) |
| 15 | Rogue Mutilate | Undead | 969.2 | Undead / Gnome 962.2 | Undead (969.2) | 957.0 | +12.2 | 954.3 (+1.6%) |
| 16 | Rogue Combat Daggers | Undead | 966.4 | Undead / Gnome 960.2 | Undead (966.4) | 899.6 | +66.8 | 950.5 (+1.7%) |
| 17 | Shadow | Undead | 949.6 | Undead / Human 941.9 | Undead (949.6) | 900.5 | +49.1 | 932.2 (+1.9%) |
| 18 | Affliction | Undead | 949.5 | Undead / Human 945.2 | Undead (949.5) | 935.4 | +14.1 | 949.5 (+0.0%) |
| 19 | Fire | Undead | 933.6 | Undead / Gnome 926.6 | Human (924.1) | 913.1 | +11.0 | 933.6 (+0.0%) |
| 20 | Demonology | Undead | 928.8 | Undead / Human 920.9 | Orc (923.4) | 891.5 | +31.9 | 928.8 (+0.0%) |
| 21 | Destruction | Undead | 903.3 | Undead / Human 897.7 | Orc (898.7) | 867.5 | +31.2 | 903.3 (+0.0%) |
| 22 | Elemental | Windshaper | 890.6 | Windshaper / Dwarf 881.1 | Windshaper (890.6) | 867.0 | +23.6 | 890.6 (+0.0%) |
| 23 | Balance | Night Elf | 870.1 | Windshaper 866.0 / Night Elf | Night Elf (870.1) | 836.8 | +33.3 | 870.1 (+0.0%) |
| 24 | Frostfire | Gnome | 867.6 | Undead 861.5 / Gnome | Human (864.8) | 852.4 | +12.4 | 867.6 (+0.0%) |
| 25 | Destruction Fire | Undead | 857.4 | Undead / Human 844.9 | Undead (857.4) | 827.2 | +30.2 | 857.4 (+0.0%) |
| 26 | Arcane | Undead | 853.3 | Undead / Gnome 851.6 | Gnome (851.6) | 831.0 | +20.6 | 853.3 (+0.0%) |
| 27 | Frost | Undead | 734.4 | Undead / High Order 730.8 | High Order (730.8) | 724.2 | +6.6 | 734.4 (+0.0%) |
| 28 | Smite | Undead | 699.5 | Undead / Human 681.0 | Undead (699.5) | 682.0 | +17.5 | 682.3 (+2.5%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 819.6 | 780.0 (at Night Elf 811.0) | 819.6 |
| hunter__beast-mastery-tallstrider | Orc | 998.9 | 999.3 (at Orc 998.9) | 968.7 |
| hunter__beast-mastery-wolf | Orc | 1012.9 | 1012.4 (at Orc 1012.9) | 982.4 |
| hunter__marksmanship-tallstrider | High Order | 1013.5 | 1011.5 (at Orc 1011.1) | 984.8 |
| hunter__marksmanship-wolf | High Order | 1020.1 | 1018.8 (at Orc 1018.7) | 991.5 |
| hunter__survival-tallstrider | Orc | 984.4 | 955.6 (at Orc 984.4) | 939.2 |
| hunter__survival-wolf | Orc | 994.8 | 965.0 (at Orc 994.8) | 949.5 |
| paladin__level_60_shock_ret | Undead | 936.2 | 918.6 (at Undead 936.2) | 928.7 |
| paladin__level_60_sub_holy | Dwarf | 949.0 | 928.9 (at Undead 948.9) | 940.9 |
| priest__shadow-holy | Undead | 904.5 | 856.1 (at Undead 904.5) | 886.2 |
| shaman__elemental-level60-mana-tide | Windshaper | 877.1 | 851.4 (at Windshaper 877.1) | 877.1 |
| shaman__enhancement-imp-gw | Orc | 1035.2 | 1028.5 (at Orc 1035.2) | 1029.1 |
| shaman__enhancement-mana-tide | Orc | 937.4 | 933.5 (at Orc 937.4) | 931.5 |
| shaman__enhancement-water-shield | Orc | 985.6 | 977.3 (at Orc 985.6) | 978.1 |
| warlock__affliction_shadow_bolt | Undead | 840.8 | 814.8 (at Orc 835.0) | 840.8 |

Top over bottom: 1.52x

- What moved since aae89c250: the Windfury Totem fix lifts every raid-WF melee build (Fury DW +46.3, Fury 2H +25.6, Arms +21.8, rogues +14.9 to +26.5, Ret +8.1, Shock Ret +7.5, Sub Holy +8.1, Feral +4.9) and Survival +47.0 with its head / legs re-pick; hunters BM +29.4, MM +29.7, LW +10.7 (re-rank); Shadow +17.4, Smite +17.2 (re-rank); Enhancement +6.8 (Imp GW +6.1, Maelstrom x Concussion). Casters unmoved. Every move attributed.
- Ranking: SF Swords 3rd -> 1st, BM 4th -> 3rd, Fury DW 10th -> 4th, MM 7th -> 6th, Lone Wolf 5th -> 10th, Survival 14th -> 11th, Ret 13th -> 14th.
- Published against current (fairness-20261207-3, high): builds.json predates the Windfury fix, so WF melee are 8 to 49 under master while casters are current; SF Swords 5th -> 1st and Fury DW 10th -> 5th once re-simmed.
- fairness-20261207-2: the hunter part is done; Enhancement's report list (enh_report) is still missing.
- Races: Lone Wolf High Order +3.2 (fairness-20261207-1); Fury DW Undead +3.2, Arms +1.7, Fury 2H +1.1 and the casters as before (fairness-20261203-3); Frostfire Gnome +2.8 (fairness-20261205-1).

</details>

<details><summary>Previous §1 (aae89c250, 2026-12-07)</summary>

### 1 (superseded 2026-12-07, 86100bc47) Cross-spec table (master aae89c250: user ruling 2026-12-07 that skipped items bind only the user's character list (8158e1880, fe05dc5b9, standards 7 / 11 / 42 / 43); Balance gets Ironfeather Leggings back (0990776bb), Affliction Don Mauricio's Band (54a5eb410), Ret / Shock / Sub Holy waist, legs and rings re-ranked (1f8c78af5 .. ab65fd29f); sim change is a comment only (sim/shaman/talents.go); report not re-simmed; client 1.60.1.71309; pass 83, 2026-12-07)

Full pass on the changed builds: 5k race sweep (seed 1, every race, report requests with only the race changed) of the 7 changed Balance, paladin and Affliction base requests on the aae89c250 CLI; the other 36 lines carried from d20ea619b (no code or request change for them).

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (d20ea619b) |
|---|---|---|---|---|---|---|---|---|
| 1 | Feral | Night Elf | 1053.9 | Windshaper 1048.4 / Night Elf | Night Elf (1053.9) | 1045.0 | +8.9 | 1053.9 (+0.0%) |
| 2 | Enhancement | Orc | 1043.4 | Orc / Dwarf 1032.5 | Orc (1043.4) | 1040.5 | +2.9 | 1043.4 (+0.0%) |
| 3 | Rogue Seal Fate Swords | Undead | 1035.5 | Undead / Night Elf 1030.7 | Undead (1035.5) | 983.4 | +52.1 | 1035.5 (+0.0%) |
| 4 | Beast Mastery | Orc | 1028.0 | Orc / Night Elf 1021.7 | Orc (1028.0) | 1027.8 | +0.2 | 1028.0 (+0.0%) |
| 5 | Lone Wolf (hunter) | High Order | 1020.7 | Windshaper 1018.1 / High Order | Night Elf (1017.3) | 1017.5 | -0.2 | 1020.7 (+0.0%) |
| 6 | Rogue Subtlety | Undead | 1020.0 | Undead / Night Elf 1011.2 | Undead (1020.0) | 1026.3 | -6.3 | 1020.0 (+0.0%) |
| 7 | Marksmanship | Orc | 1017.9 | Orc / High Order 1017.7 | Orc (1017.9) | 1018.1 | -0.2 | 1017.9 (+0.0%) |
| 8 | Fury (two-hand) | Orc | 1012.3 | Orc / Night Elf 1006.0 | Orc (1012.3) | 993.0 | +19.3 | 1012.3 (+0.0%) |
| 9 | Rogue Combat Swords | Undead | 1011.8 | Undead / Night Elf 1003.1 | Undead (1011.8) | 945.1 | +66.7 | 1011.8 (+0.0%) |
| 10 | Fury (dual wield) | Undead | 1005.4 | Undead / High Order 999.1 | Orc (998.7) | 977.7 | +21.0 | 1005.4 (+0.0%) |
| 11 | Rogue Seal Fate Daggers | Undead | 994.9 | Undead / Gnome 990.4 | Undead (994.9) | 945.3 | +49.6 | 994.9 (+0.0%) |
| 12 | Arms | Undead | 994.0 | Undead / High Order 990.7 | Orc (992.5) | 973.2 | +19.3 | 994.0 (+0.0%) |
| 13 | Retribution | Undead | 971.4 | Undead / Human 965.7 | Undead (971.4) | 959.8 | +11.6 | 960.6 (+1.1%) |
| 14 | Survival | Orc | 971.2 | Orc / High Order 970.7 | Orc (971.2) | 971.5 | -0.3 | 971.2 (+0.0%) |
| 15 | Rogue Mutilate | Undead | 954.3 | Undead / Gnome 946.9 | Undead (954.3) | 957.0 | -2.7 | 954.3 (+0.0%) |
| 16 | Rogue Combat Daggers | Undead | 950.5 | Undead / Gnome 943.6 | Undead (950.5) | 899.6 | +50.9 | 950.5 (+0.0%) |
| 17 | Affliction | Undead | 949.5 | Undead / Human 945.2 | Undead (949.5) | 935.4 | +14.1 | 947.9 (+0.2%) |
| 18 | Fire | Undead | 933.6 | Undead / Gnome 926.6 | Human (924.1) | 913.1 | +11.0 | 933.6 (+0.0%) |
| 19 | Shadow | Undead | 932.2 | Undead / Human 925.8 | Undead (932.2) | 900.5 | +31.7 | 932.2 (+0.0%) |
| 20 | Demonology | Undead | 928.8 | Undead / Human 920.9 | Orc (923.4) | 891.5 | +31.9 | 928.8 (+0.0%) |
| 21 | Destruction | Undead | 903.3 | Undead / Human 897.7 | Orc (898.7) | 867.5 | +31.2 | 903.3 (+0.0%) |
| 22 | Elemental | Windshaper | 890.6 | Windshaper / Dwarf 881.1 | Windshaper (890.6) | 867.0 | +23.6 | 890.6 (+0.0%) |
| 23 | Balance | Night Elf | 870.1 | Windshaper 866.0 / Night Elf | Night Elf (870.1) | 836.8 | +33.3 | 856.6 (+1.6%) |
| 24 | Frostfire | Gnome | 867.6 | Undead 861.5 / Gnome | Human (864.8) | 852.4 | +12.4 | 867.6 (+0.0%) |
| 25 | Destruction Fire | Undead | 857.4 | Undead / Human 844.9 | Undead (857.4) | 827.2 | +30.2 | 857.4 (+0.0%) |
| 26 | Arcane | Undead | 853.3 | Undead / Gnome 851.6 | Gnome (851.6) | 831.0 | +20.6 | 853.3 (+0.0%) |
| 27 | Frost | Undead | 734.4 | Undead / High Order 730.8 | High Order (730.8) | 724.2 | +6.6 | 734.4 (+0.0%) |
| 28 | Smite | Undead | 682.3 | Undead / Human 663.4 | Undead (682.3) | 682.0 | +0.3 | 682.3 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 819.6 | 780.0 (at Night Elf 811.0) | 807.3 |
| hunter__beast-mastery-tallstrider | Orc | 968.7 | 969.0 (at Orc 968.7) | 968.7 |
| hunter__beast-mastery-wolf | Orc | 982.4 | 982.1 (at Orc 982.4) | 982.4 |
| hunter__marksmanship-tallstrider | High Order | 984.8 | 983.2 (at Orc 982.4) | 984.8 |
| hunter__marksmanship-wolf | High Order | 991.5 | 990.2 (at Orc 990.1) | 991.5 |
| hunter__survival-tallstrider | Orc | 939.2 | 938.3 (at Orc 939.2) | 939.2 |
| hunter__survival-wolf | Orc | 949.5 | 947.8 (at Orc 949.5) | 949.5 |
| paladin__level_60_shock_ret | Undead | 928.7 | 918.6 (at Undead 928.7) | 919.2 |
| paladin__level_60_sub_holy | Dwarf | 940.9 | 928.9 (at Undead 939.5) | 930.0 |
| priest__shadow-holy | Undead | 886.2 | 856.1 (at Undead 886.2) | 886.2 |
| shaman__elemental-level60-mana-tide | Windshaper | 877.1 | 851.4 (at Windshaper 877.1) | 877.1 |
| shaman__enhancement-imp-gw | Orc | 1029.1 | 1028.5 (at Orc 1029.1) | 1029.1 |
| shaman__enhancement-mana-tide | Orc | 931.5 | 933.5 (at Orc 931.5) | 931.5 |
| shaman__enhancement-water-shield | Orc | 978.1 | 977.3 (at Orc 978.1) | 978.1 |
| warlock__affliction_shadow_bolt | Undead | 840.8 | 814.8 (at Orc 835.0) | 840.2 |

Top over bottom: 1.54x

- What moved since d20ea619b, all from the skip ruling's re-ranks: Balance +13.5 (Wrath +12.3), Ret +10.8, Shock Ret +9.5, Sub Holy +10.9, Affliction +1.6, Affliction Shadow Bolt +0.6. Nothing else moved.
- Ranking: Ret 14th -> 13th (over Survival by 0.2); Balance 25th -> 23rd (over Frostfire and Destruction Fire). Top over bottom unchanged.
- Uneven: the ruling's re-pick reached Balance, Affliction and the paladins only. The four hunter lists still leave out Black Dragonscale Helm and Outrider's Chain Leggings (one swap, 5k seed 1: BM +21.2, MM +19.6, SV +17.8, LW +8.0 helm only) and enh_report has no list, so Enhancement wears its character set (Black Dragonscale Helm +4.4; The Blackrock Slicer now loses 3.8). With them BM (1049.2) would rank 2nd past Enhancement and Seal Fate Swords, and MM (1037.6) 4th past Subtlety, Lone Wolf and SF Swords: new fairness-20261207-2.
- Published against current: Balance +33.3, Ret +11.6, Affliction +14.1 now join the stale metas of results-20261206-1 (rogues +50 to +67, warlocks +30); confirmed, not duplicated.
- Races: Sub Holy Dwarf 940.9 over Undead 939.5 (+1.4, 5k, near noise); Balance base Night Elf best, Wrath High Order +8.6 (fairness-20261118-1); Affliction Shadow Bolt Undead +5.8 over Orc (fairness-20261203-3).

</details>

<details><summary>Previous §1 (d20ea619b, 2026-12-07)</summary>

### 1 (superseded 2026-12-07, aae89c250) Cross-spec table (master d20ea619b: hunter, Balance / Feral and Elemental gear re-rank round 1206 on the user's skips (hunter faction copies and race rows a988fe6f7 .. aa8a7993f, Balance legs without Ironfeather 59c8c23bd, Elemental ranged Totem of Thunder 77b601fa1); no sim code change; report not re-simmed; client 1.60.1.71309; pass 82, 2026-12-07)

Full pass on the changed builds: 5k race sweep (seed 1, every race, report requests with only the race changed) of the 15 hunter, druid and Elemental base requests on the d20ea619b CLI; the other 28 lines carried from the 3d9be5f2b sweep (no sim, proto, database or other request change in range). "Report's published" is the metas' `published.dps`; "Before" is the 3d9be5f2b sweep at best race.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (3d9be5f2b) |
|---|---|---|---|---|---|---|---|---|
| 1 | Feral | Night Elf | 1053.9 | Windshaper 1048.4 / Night Elf | Night Elf (1053.9) | 1045.0 | +8.9 | 1034.7 (+1.9%) |
| 2 | Enhancement | Orc | 1043.4 | Orc / Dwarf 1032.5 | Orc (1043.4) | 1040.5 | +2.9 | 1043.4 (+0.0%) |
| 3 | Rogue Seal Fate Swords | Undead | 1035.5 | Undead / Night Elf 1030.7 | Undead (1035.5) | 983.4 | +52.1 | 1035.5 (+0.0%) |
| 4 | Beast Mastery | Orc | 1028.0 | Orc / Night Elf 1021.7 | Orc (1028.0) | 1027.8 | +0.2 | 1023.3 (+0.5%) |
| 5 | Lone Wolf (hunter) | High Order | 1020.7 | Windshaper 1018.1 / High Order | Night Elf (1017.3) | 1017.5 | -0.2 | 995.9 (+2.5%) |
| 6 | Rogue Subtlety | Undead | 1020.0 | Undead / Night Elf 1011.2 | Undead (1020.0) | 1026.3 | -6.3 | 1020.0 (+0.0%) |
| 7 | Marksmanship | Orc | 1017.9 | Orc / High Order 1017.7 | Orc (1017.9) | 1018.1 | -0.2 | 1045.6 (-2.6%) |
| 8 | Fury (two-hand) | Orc | 1012.3 | Orc / Night Elf 1006.0 | Orc (1012.3) | 993.0 | +19.3 | 1012.3 (+0.0%) |
| 9 | Rogue Combat Swords | Undead | 1011.8 | Undead / Night Elf 1003.1 | Undead (1011.8) | 945.1 | +66.7 | 1011.8 (+0.0%) |
| 10 | Fury (dual wield) | Undead | 1005.4 | Undead / High Order 999.1 | Orc (998.7) | 977.7 | +21.0 | 1005.4 (+0.0%) |
| 11 | Rogue Seal Fate Daggers | Undead | 994.9 | Undead / Gnome 990.4 | Undead (994.9) | 945.3 | +49.6 | 994.9 (+0.0%) |
| 12 | Arms | Undead | 994.0 | Undead / High Order 990.7 | Orc (992.5) | 973.2 | +19.3 | 994.0 (+0.0%) |
| 13 | Survival | Orc | 971.2 | Orc / High Order 970.7 | Orc (971.2) | 971.5 | -0.3 | 947.2 (+2.5%) |
| 14 | Retribution | Undead | 960.6 | Undead / Human 954.4 | Undead (960.6) | 959.8 | +0.8 | 960.6 (+0.0%) |
| 15 | Rogue Mutilate | Undead | 954.3 | Undead / Gnome 946.9 | Undead (954.3) | 957.0 | -2.7 | 954.3 (+0.0%) |
| 16 | Rogue Combat Daggers | Undead | 950.5 | Undead / Gnome 943.6 | Undead (950.5) | 899.6 | +50.9 | 950.5 (+0.0%) |
| 17 | Affliction | Undead | 947.9 | Undead / Human 943.9 | Undead (947.9) | 935.4 | +12.5 | 947.9 (+0.0%) |
| 18 | Fire | Undead | 933.6 | Undead / Gnome 926.6 | Human (924.1) | 913.1 | +11.0 | 933.6 (+0.0%) |
| 19 | Shadow | Undead | 932.2 | Undead / Human 925.8 | Undead (932.2) | 900.5 | +31.7 | 932.2 (+0.0%) |
| 20 | Demonology | Undead | 928.8 | Undead / Human 920.9 | Orc (923.4) | 891.5 | +31.9 | 928.8 (+0.0%) |
| 21 | Destruction | Undead | 903.3 | Undead / Human 897.7 | Orc (898.7) | 867.5 | +31.2 | 903.3 (+0.0%) |
| 22 | Elemental | Windshaper | 890.6 | Windshaper / Dwarf 881.1 | Windshaper (890.6) | 867.0 | +23.6 | 888.4 (+0.2%) |
| 23 | Frostfire | Gnome | 867.6 | Undead 861.5 / Gnome | Human (864.8) | 852.4 | +12.4 | 867.6 (+0.0%) |
| 24 | Destruction Fire | Undead | 857.4 | Undead / Human 844.9 | Undead (857.4) | 827.2 | +30.2 | 857.4 (+0.0%) |
| 25 | Balance | Night Elf | 856.6 | Windshaper 853.2 / Night Elf | Night Elf (856.6) | 836.8 | +19.8 | 837.5 (+2.3%) |
| 26 | Arcane | Undead | 853.3 | Undead / Gnome 851.6 | Gnome (851.6) | 831.0 | +20.6 | 853.3 (+0.0%) |
| 27 | Frost | Undead | 734.4 | Undead / High Order 730.8 | High Order (730.8) | 724.2 | +6.6 | 734.4 (+0.0%) |
| 28 | Smite | Undead | 682.3 | Undead / Human 663.4 | Undead (682.3) | 682.0 | +0.3 | 682.3 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 807.3 | 780.0 (at Night Elf 798.3) | 786.9 |
| hunter__beast-mastery-tallstrider | Orc | 968.7 | 969.0 (at Orc 968.7) | 964.0 |
| hunter__beast-mastery-wolf | Orc | 982.4 | 982.1 (at Orc 982.4) | 976.9 |
| hunter__marksmanship-tallstrider | High Order | 984.8 | 983.2 (at Orc 982.4) | 1012.0 |
| hunter__marksmanship-wolf | High Order | 991.5 | 990.2 (at Orc 990.1) | 1019.1 |
| hunter__survival-tallstrider | Orc | 939.2 | 938.3 (at Orc 939.2) | 914.4 |
| hunter__survival-wolf | Orc | 949.5 | 947.8 (at Orc 949.5) | 922.9 |
| paladin__level_60_shock_ret | Undead | 919.2 | 918.6 (at Undead 919.2) | 919.2 |
| paladin__level_60_sub_holy | Dwarf | 930.0 | 928.9 (at Undead 928.9) | 930.0 |
| priest__shadow-holy | Undead | 886.2 | 856.1 (at Undead 886.2) | 886.2 |
| shaman__elemental-level60-mana-tide | Windshaper | 877.1 | 851.4 (at Windshaper 877.1) | 873.4 |
| shaman__enhancement-imp-gw | Orc | 1029.1 | 1028.5 (at Orc 1029.1) | 1029.1 |
| shaman__enhancement-mana-tide | Orc | 931.5 | 933.5 (at Orc 931.5) | 931.5 |
| shaman__enhancement-water-shield | Orc | 978.1 | 977.3 (at Orc 978.1) | 978.1 |
| warlock__affliction_shadow_bolt | Undead | 840.2 | 814.8 (at Orc 834.9) | 840.2 |

Top over bottom: 1.54x

- What moved since 3d9be5f2b, all from the re-rank round: Lone Wolf +24.8, Survival +24.0 (variants +24.8 / +26.6), Feral +19.2, Balance +19.1 (Wrath +20.4), BM +4.7, Elemental +2.2 (Mana Tide +3.7), Marksmanship -27.7 (variants -27.2 / -27.6: the skipped Black Dragonscale Helm and Outrider's Chain Leggings came off). Every other line unchanged: no leak.
- Ranking: Feral 4th -> 1st (10.5 over Enhancement); Lone Wolf 10th -> 5th; Marksmanship 1st -> 7th; Survival 17th -> 13th; Balance 26th -> 25th. Top over bottom 1.54x.
- Published against current: the re-ranked hunter metas carry their new numbers (within 0.3); Balance +19.8, Feral +8.9 and Elemental +23.6 still hold old published numbers; the rest as before (results-20261206-1).
- Gear: hunter, Balance and Feral lists on the current sim, no skipped or excluded pick; list dps sits 11 to 19 above the requests (the standing 90 s use counting), Survival 0. Elemental, Ret and Destruction still wear skipped items (fairness-20261206-2).
- Races: new fairness-20261207-1 (Lone Wolf High Order +2.9 at paired 20k); MM base is Orc-best again (fairness-20261125-1 down to its variants); Balance Wrath High Order +9.0 (fairness-20261118-1).

</details>

<details><summary>Previous §1 (3d9be5f2b, 2026-12-07)</summary>

### 1 (superseded 2026-12-07, d20ea619b) Cross-spec table (master 3d9be5f2b: rogue Phase 0 re-rank on the new pick process and the Dec 7 hotfixes, all six rogue requests and race rows on the new sets (cec2e2d47 .. d3f25134a); no sim code change; report not re-simmed; client 1.60.1.71309; pass 81, 2026-12-07)

Full pass: 5k race sweep (seed 1, every race, report requests with only the race changed) of all base requests on the 3d9be5f2b CLI. "Report's published" is the metas' `published.dps`; "Before" is the ba4bd132d sweep at best race.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (ba4bd132d) |
|---|---|---|---|---|---|---|---|---|
| 1 | Marksmanship | Orc | 1045.6 | Orc / High Order 1045.5 | Orc (1045.6) | 1045.6 | +0.0 | 1045.6 (+0.0%) |
| 2 | Enhancement | Orc | 1043.4 | Orc / Dwarf 1032.5 | Orc (1043.4) | 1040.5 | +2.9 | 1043.4 (+0.0%) |
| 3 | Rogue Seal Fate Swords | Undead | 1035.5 | Undead / Night Elf 1030.7 | Undead (1035.5) | 983.4 | +52.1 | 1013.3 (+2.2%) |
| 4 | Feral | Night Elf | 1034.7 | Windshaper 1031.3 / Night Elf | Night Elf (1034.7) | 1045.0 | -10.3 | 1034.7 (+0.0%) |
| 5 | Beast Mastery | Orc | 1023.3 | Orc / Night Elf 1020.3 | Orc (1023.3) | 1025.2 | -1.9 | 1023.3 (+0.0%) |
| 6 | Rogue Subtlety | Undead | 1020.0 | Undead / Night Elf 1011.2 | Undead (1020.0) | 1026.3 | -6.3 | 1002.8 (+1.7%) |
| 7 | Fury (two-hand) | Orc | 1012.3 | Orc / Night Elf 1006.0 | Orc (1012.3) | 993.0 | +19.3 | 1012.3 (+0.0%) |
| 8 | Rogue Combat Swords | Undead | 1011.8 | Undead / Night Elf 1003.1 | Undead (1011.8) | 945.1 | +66.7 | 986.3 (+2.6%) |
| 9 | Fury (dual wield) | Undead | 1005.4 | Undead / High Order 999.1 | Orc (998.7) | 977.7 | +21.0 | 1005.4 (+0.0%) |
| 10 | Lone Wolf (hunter) | High Order | 995.9 | Windshaper 993.4 / High Order | Night Elf (994.6) | 994.7 | -0.1 | 995.9 (+0.0%) |
| 11 | Rogue Seal Fate Daggers | Undead | 994.9 | Undead / Gnome 990.4 | Undead (994.9) | 945.3 | +49.6 | 972.2 (+2.3%) |
| 12 | Arms | Undead | 994.0 | Undead / High Order 990.7 | Orc (992.5) | 973.2 | +19.3 | 994.0 (+0.0%) |
| 13 | Retribution | Undead | 960.6 | Undead / Human 954.4 | Undead (960.6) | 959.8 | +0.8 | 960.6 (+0.0%) |
| 14 | Rogue Mutilate | Undead | 954.3 | Undead / Gnome 946.9 | Undead (954.3) | 957.0 | -2.7 | 939.6 (+1.6%) |
| 15 | Rogue Combat Daggers | Undead | 950.5 | Undead / Gnome 943.6 | Undead (950.5) | 899.6 | +50.9 | 938.8 (+1.2%) |
| 16 | Affliction | Undead | 947.9 | Undead / Human 943.9 | Undead (947.9) | 935.4 | +12.5 | 947.9 (+0.0%) |
| 17 | Survival | Orc | 947.2 | Orc / High Order 944.7 | Orc (947.2) | 946.2 | +1.0 | 947.2 (+0.0%) |
| 18 | Fire | Undead | 933.6 | Undead / Gnome 926.6 | Human (924.1) | 913.1 | +11.0 | 933.6 (+0.0%) |
| 19 | Shadow | Undead | 932.2 | Undead / Human 925.8 | Undead (932.2) | 900.5 | +31.7 | 932.2 (+0.0%) |
| 20 | Demonology | Undead | 928.8 | Undead / Human 920.9 | Orc (923.4) | 891.5 | +31.9 | 928.8 (+0.0%) |
| 21 | Destruction | Undead | 903.3 | Undead / Human 897.7 | Orc (898.7) | 867.5 | +31.2 | 903.3 (+0.0%) |
| 22 | Elemental | Windshaper | 888.4 | Windshaper / Dwarf 878.5 | Windshaper (888.4) | 867.0 | +21.4 | 888.4 (+0.0%) |
| 23 | Frostfire | Gnome | 867.6 | Undead 861.5 / Gnome | Human (864.8) | 852.4 | +12.4 | 867.6 (+0.0%) |
| 24 | Destruction Fire | Undead | 857.4 | Undead / Human 844.9 | Undead (857.4) | 827.2 | +30.2 | 857.4 (+0.0%) |
| 25 | Arcane | Undead | 853.3 | Undead / Gnome 851.6 | Gnome (851.6) | 831.0 | +20.6 | 853.3 (+0.0%) |
| 26 | Balance | Night Elf | 837.5 | Windshaper 832.1 / Night Elf | Night Elf (837.5) | 836.8 | +0.7 | 837.5 (+0.0%) |
| 27 | Frost | Undead | 734.4 | Undead / High Order 730.8 | High Order (730.8) | 724.2 | +6.6 | 734.4 (+0.0%) |
| 28 | Smite | Undead | 682.3 | Undead / Human 663.4 | Undead (682.3) | 682.0 | +0.3 | 682.3 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 786.9 | 780.0 (at Night Elf 779.8) | 786.9 |
| hunter__beast-mastery-tallstrider | High Order | 964.0 | 965.9 (at Orc 963.9) | 964.0 |
| hunter__beast-mastery-wolf | Orc | 976.9 | 979.1 (at Orc 976.9) | 976.9 |
| hunter__marksmanship-tallstrider | High Order | 1012.0 | 1011.5 (at Orc 1011.0) | 1012.0 |
| hunter__marksmanship-wolf | Night Elf | 1019.1 | 1018.6 (at Orc 1019.0) | 1019.1 |
| hunter__survival-tallstrider | Orc | 914.4 | 913.3 (at Orc 914.4) | 914.4 |
| hunter__survival-wolf | Orc | 922.9 | 922.7 (at Orc 922.9) | 922.9 |
| paladin__level_60_shock_ret | Undead | 919.2 | 918.6 (at Undead 919.2) | 919.2 |
| paladin__level_60_sub_holy | Dwarf | 930.0 | 928.9 (at Undead 928.9) | 930.0 |
| priest__shadow-holy | Undead | 886.2 | 856.1 (at Undead 886.2) | 886.2 |
| shaman__elemental-level60-mana-tide | Windshaper | 873.4 | 851.4 (at Windshaper 873.4) | 873.4 |
| shaman__enhancement-imp-gw | Orc | 1029.1 | 1028.5 (at Orc 1029.1) | 1029.1 |
| shaman__enhancement-mana-tide | Orc | 931.5 | 933.5 (at Orc 931.5) | 931.5 |
| shaman__enhancement-water-shield | Orc | 978.1 | 977.3 (at Orc 978.1) | 978.1 |
| warlock__affliction_shadow_bolt | Undead | 840.2 | 814.8 (at Orc 834.9) | 840.2 |

Top over bottom: 1.53x

- What moved since ba4bd132d: only the six rogue builds, each from its re-ranked set: Combat Swords +25.5, SF Daggers +22.7, SF Swords +22.2, Subtlety +17.2, Mutilate +14.7, Combat Daggers +11.7. Each matches its verify.py number in the round file within 1. Every other line of the sweep is identical: no leak.
- Ranking: SF Swords 5th -> 3rd (passes Feral, BM); Subtlety 8th -> 6th; Combat Swords 11th -> 8th; SF Daggers 12th -> 11th; Mutilate 16th -> 14th and Combat Daggers 17th -> 15th (pass Affliction, Survival). Top over bottom still 1.53x.
- Published against current: rogues now +50 to +67 over published for Combat and SF builds, Subtlety -6.3, Mutilate -2.7; the report is not re-simmed (results-20261206-1).
- Rogue gear: all six lists on the current sim, Undead (the report race, best everywhere), no skipped or excluded pick, Alliance copies for the four builds with a Horde-only pick. List dps sits 0.3 to 8 above the requests (the search's 90 s use counting, as for the other re-ranked lists).
- Open: four rogue builds still carry no Goblin Land Mine (fairness-20261125-2); race gaps (fairness-20261203-3, -20261205-1) and the skipped-items scope (fairness-20261206-2) unchanged.

</details>

<details><summary>Previous §1 (ba4bd132d, 2026-12-06)</summary>

### 1 (superseded 2026-12-07, 3d9be5f2b) Cross-spec table (master ba4bd132d: gear re-rank round 1206 for warlock, warrior, Marksmanship, Elemental, Enhancement (with the user's skipped items), Frostfire ring; Dec 7 exact values for rogue (incl. Dual Wield Specialization), priest (Improved Mind Flay), paladin, hunter, shaman; report not re-simmed; client 1.60.1.71309; pass 80, 2026-12-06)

Full pass: 5k race sweep (seed 1, every race, report requests with only the race changed) of all base requests on the ba4bd132d CLI. "Report's published" is the metas' `published.dps`; "Before" is the 6069ef8be sweep at best race.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (6069ef8be) |
|---|---|---|---|---|---|---|---|---|
| 1 | Marksmanship | Orc | 1045.6 | Orc / High Order 1045.5 | Orc (1045.6) | 1045.6 | +0.0 | 1013.9 (+3.1%) |
| 2 | Enhancement | Orc | 1043.4 | Orc / Dwarf 1032.5 | Orc (1043.4) | 1040.5 | +2.9 | 1059.0 (-1.5%) |
| 3 | Feral | Night Elf | 1034.7 | Windshaper 1031.3 / Night Elf | Night Elf (1034.7) | 1045.0 | -10.3 | 1034.7 (+0.0%) |
| 4 | Beast Mastery | Orc | 1023.3 | Orc / Night Elf 1020.3 | Orc (1023.3) | 1025.2 | -1.9 | 1025.6 (-0.2%) |
| 5 | Rogue Seal Fate Swords | Undead | 1013.3 | Undead / Night Elf 1008.0 | Undead (1013.3) | 983.4 | +29.9 | 983.5 (+3.0%) |
| 6 | Fury (two-hand) | Orc | 1012.3 | Orc / Night Elf 1006.0 | Orc (1012.3) | 993.0 | +19.3 | 993.3 (+1.9%) |
| 7 | Fury (dual wield) | Undead | 1005.4 | Undead / High Order 999.1 | Orc (998.7) | 977.7 | +21.0 | 984.1 (+2.2%) |
| 8 | Rogue Subtlety | Undead | 1002.8 | Undead / Night Elf 993.4 | Undead (1002.8) | 1026.3 | -23.5 | 1022.7 (-1.9%) |
| 9 | Lone Wolf (hunter) | High Order | 995.9 | Windshaper 993.4 / High Order | Night Elf (994.6) | 994.7 | -0.1 | 995.9 (+0.0%) |
| 10 | Arms | Undead | 994.0 | Undead / High Order 990.7 | Orc (992.5) | 973.2 | +19.3 | 976.3 (+1.8%) |
| 11 | Rogue Combat Swords | Undead | 986.3 | Undead / Gnome 978.6 | Undead (986.3) | 945.1 | +41.2 | 945.0 (+4.4%) |
| 12 | Rogue Seal Fate Daggers | Undead | 972.2 | Undead / Gnome 968.7 | Undead (972.2) | 945.3 | +26.9 | 946.4 (+2.7%) |
| 13 | Retribution | Undead | 960.6 | Undead / Human 954.4 | Undead (960.6) | 959.8 | +0.8 | 960.6 (+0.0%) |
| 14 | Affliction | Undead | 947.9 | Undead / Human 943.9 | Undead (947.9) | 935.4 | +12.5 | 935.8 (+1.3%) |
| 15 | Survival | Orc | 947.2 | Orc / High Order 944.7 | Orc (947.2) | 946.2 | +1.0 | 947.2 (+0.0%) |
| 16 | Rogue Mutilate | Undead | 939.6 | Undead / Gnome 933.5 | Undead (939.6) | 957.0 | -17.4 | 958.2 (-1.9%) |
| 17 | Rogue Combat Daggers | Undead | 938.8 | Undead / Gnome 933.2 | Undead (938.8) | 899.6 | +39.2 | 900.5 (+4.3%) |
| 18 | Fire | Undead | 933.6 | Undead / Gnome 926.6 | Human (924.1) | 913.1 | +11.0 | 933.6 (+0.0%) |
| 19 | Shadow | Undead | 932.2 | Undead / Human 925.8 | Undead (932.2) | 900.5 | +31.7 | 900.5 (+3.5%) |
| 20 | Demonology | Undead | 928.8 | Undead / Human 920.9 | Orc (923.4) | 891.5 | +31.9 | 898.6 (+3.4%) |
| 21 | Destruction | Undead | 903.3 | Undead / Human 897.7 | Orc (898.7) | 867.5 | +31.2 | 872.9 (+3.5%) |
| 22 | Elemental | Windshaper | 888.4 | Windshaper / Dwarf 878.5 | Windshaper (888.4) | 867.0 | +21.4 | 867.7 (+2.4%) |
| 23 | Frostfire | Gnome | 867.6 | Undead 861.5 / Gnome | Human (864.8) | 852.4 | +12.4 | 868.7 (-0.1%) |
| 24 | Destruction Fire | Undead | 857.4 | Undead / Human 844.9 | Undead (857.4) | 827.2 | +30.2 | 827.5 (+3.6%) |
| 25 | Arcane | Undead | 853.3 | Undead / Gnome 851.6 | Gnome (851.6) | 831.0 | +20.6 | 853.3 (+0.0%) |
| 26 | Balance | Night Elf | 837.5 | Windshaper 832.1 / Night Elf | Night Elf (837.5) | 836.8 | +0.7 | 837.5 (+0.0%) |
| 27 | Frost | Undead | 734.4 | Undead / High Order 730.8 | High Order (730.8) | 724.2 | +6.6 | 734.4 (+0.0%) |
| 28 | Smite | Undead | 682.3 | Undead / Human 663.4 | Undead (682.3) | 682.0 | +0.3 | 682.3 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 786.9 | 780.0 (at Night Elf 779.8) | 786.9 |
| hunter__beast-mastery-tallstrider | High Order | 964.0 | 965.9 (at Orc 963.9) | 966.3 |
| hunter__beast-mastery-wolf | Orc | 976.9 | 979.1 (at Orc 976.9) | 979.2 |
| hunter__marksmanship-tallstrider | High Order | 1012.0 | 1011.5 (at Orc 1011.0) | 982.2 |
| hunter__marksmanship-wolf | Night Elf | 1019.1 | 1018.6 (at Orc 1019.0) | 987.9 |
| hunter__survival-tallstrider | Orc | 914.4 | 913.3 (at Orc 914.4) | 914.4 |
| hunter__survival-wolf | Orc | 922.9 | 922.7 (at Orc 922.9) | 922.9 |
| paladin__level_60_shock_ret | Undead | 919.2 | 918.6 (at Undead 919.2) | 919.2 |
| paladin__level_60_sub_holy | Dwarf | 930.0 | 928.9 (at Undead 928.9) | 930.0 |
| priest__shadow-holy | Undead | 886.2 | 856.1 (at Undead 886.2) | 856.4 |
| shaman__elemental-level60-mana-tide | Windshaper | 873.4 | 851.4 (at Windshaper 873.4) | 851.4 |
| shaman__enhancement-imp-gw | Orc | 1029.1 | 1028.5 (at Orc 1029.1) | 1043.5 |
| shaman__enhancement-mana-tide | Orc | 931.5 | 933.5 (at Orc 931.5) | 949.1 |
| shaman__enhancement-water-shield | Orc | 978.1 | 977.3 (at Orc 978.1) | 995.6 |
| warlock__affliction_shadow_bolt | Undead | 840.2 | 814.8 (at Orc 834.9) | 820.1 |

Top over bottom: 1.53x

- What moved since 6069ef8be: Marksmanship +31.7 (re-rank, published), rogues +25.8 to +41.3 and Mutilate -18.6 / Subtlety -19.9 (rogue Dec 7, DWS), Shadow +31.7 (Improved Mind Flay), warlocks +12.1 to +30.4 and warriors +17.7 to +21.3 (re-ranks), Elemental +20.7 (re-rank), Enhancement -15.6 (Maelstrom item-proc rule and skipped items), BM -2.3 (hunter exact values), Frostfire -1.1 (ring). Each move has a class or request commit; no leak.
- Ranking: Marksmanship 5th -> 1st; SF Swords, Fury 2H and Fury DW pass Subtlety; Shadow passes Fire; Demonology and Destruction pass Elemental. Several of these rest on a partial re-rank (gear-20261206-3) and on fairness-20261206-2.
- Published against current: 51 of 68 builds off by more than 0.5; the report has not been re-simmed (results-20261206-1).
- Races: Fury DW Undead +6.7 over Orc, Demonology +5.4, Destruction +4.6, Fire +9.5, Frost +3.6, Arcane +1.7, Arms +1.5, Affliction Shadow Bolt +5.3 (still Orc); Frostfire Gnome +2.8 (fairness-20261203-3, -20261205-1).
- New finding: fairness-20261206-2 (high, user ruling): the user's "skipped for now" items were honoured only by Enhancement; Marksmanship (about -29), Balance (-12), Elemental (-12), Ret (-5) and Destruction (-0.3) still wear them.

</details>

<details><summary>Previous §1 (6069ef8be, 2026-12-06)</summary>

### 1 (superseded 2026-12-06, ba4bd132d) Cross-spec table (master 6069ef8be: Phase 0 pool ruling (one phased item pool, no acquisition budget, e7e43abb2; Watchers signets out, 7b1165f5b), mage re-rank on the new pool (3289048df, 6df98de01), Enhancement set-combo and ring re-rank (68e86a240, 7b1165f5b), Bloodmail Regalia Forever set rows (8bc8a137d, no report build wears 2+ pieces); client 1.60.1.71309; pass 79, 2026-12-06)

Full pass: 5k race sweep (seed 1, every race, report requests with only the race changed) of all base requests on the 6069ef8be CLI. "Report's published" is the metas' `published.dps`; "Before" is the fec6eefac baseline.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (fec6eefac) |
|---|---|---|---|---|---|---|---|---|
| 1 | Enhancement | Orc | 1059.0 | Orc / Dwarf 1047.2 | Orc (1059.0) | 1040.5 | +18.5 | 1054.4 (+0.4%) |
| 2 | Feral | Night Elf | 1034.7 | Windshaper 1031.3 / Night Elf | Night Elf (1034.7) | 1045.0 | -10.3 | 1034.7 (+0.0%) |
| 3 | Beast Mastery | Orc | 1025.6 | Orc / Night Elf 1022.7 | Orc (1025.6) | 1025.2 | +0.4 | 1025.6 (+0.0%) |
| 4 | Rogue Subtlety | Undead | 1022.7 | Undead / Night Elf 1013.5 | Undead (1022.7) | 1026.3 | -3.6 | 1022.7 (+0.0%) |
| 5 | Marksmanship | Night Elf | 1013.9 | Orc 1012.8 / Night Elf | Orc (1012.8) | 1012.1 | +0.7 | 1013.9 (+0.0%) |
| 6 | Lone Wolf (hunter) | High Order | 995.9 | Windshaper 993.4 / High Order | Night Elf (994.6) | 994.7 | -0.1 | 995.9 (+0.0%) |
| 7 | Fury (two-hand) | Orc | 993.3 | Orc / Night Elf 989.1 | Orc (993.3) | 993.0 | +0.3 | 993.3 (+0.0%) |
| 8 | Fury (dual wield) | Undead | 984.1 | Undead / High Order 978.5 | Orc (979.4) | 977.7 | +1.7 | 984.1 (+0.0%) |
| 9 | Rogue Seal Fate Swords | Undead | 983.5 | Undead / Night Elf 978.0 | Undead (983.5) | 983.4 | +0.1 | 983.5 (+0.0%) |
| 10 | Arms | Undead | 976.3 | Undead / High Order 970.5 | Orc (974.0) | 973.2 | +0.8 | 976.3 (+0.0%) |
| 11 | Retribution | Undead | 960.6 | Undead / Human 954.4 | Undead (960.6) | 959.8 | +0.8 | 960.6 (+0.0%) |
| 12 | Rogue Mutilate | Undead | 958.2 | Undead / Gnome 952.2 | Undead (958.2) | 957.0 | +1.2 | 958.2 (+0.0%) |
| 13 | Survival | Orc | 947.2 | Orc / High Order 944.7 | Orc (947.2) | 946.2 | +1.0 | 947.2 (+0.0%) |
| 14 | Rogue Seal Fate Daggers | Undead | 946.4 | Undead / Gnome 943.0 | Undead (946.4) | 945.3 | +1.1 | 946.4 (+0.0%) |
| 15 | Rogue Combat Swords | Undead | 945.0 | Undead / Gnome 937.4 | Undead (945.0) | 945.1 | -0.1 | 945.0 (+0.0%) |
| 16 | Affliction | Undead | 935.8 | Undead / Human 931.7 | Undead (935.8) | 935.4 | +0.4 | 935.8 (+0.0%) |
| 17 | Fire | Undead | 933.6 | Undead / Gnome 926.6 | Human (924.1) | 913.1 | +11.0 | 915.5 (+2.0%) |
| 18 | Shadow | Undead | 900.5 | Undead / Human 893.7 | Undead (900.5) | 900.5 | +0.0 | 900.5 (+0.0%) |
| 19 | Rogue Combat Daggers | Undead | 900.5 | Undead / Gnome 894.8 | Undead (900.5) | 899.6 | +0.9 | 900.5 (+0.0%) |
| 20 | Demonology | Undead | 898.6 | Undead / Human 890.0 | Orc (891.3) | 891.5 | -0.2 | 898.6 (+0.0%) |
| 21 | Destruction | Undead | 872.9 | Undead / Human 865.7 | Orc (868.4) | 867.5 | +0.9 | 872.9 (+0.0%) |
| 22 | Frostfire | Gnome | 868.7 | Undead 863.2 / Gnome | Human (865.5) | 852.4 | +13.1 | 855.7 (+1.5%) |
| 23 | Elemental | Windshaper | 867.7 | Windshaper / Dwarf 857.5 | Windshaper (867.7) | 867.0 | +0.7 | 867.7 (+0.0%) |
| 24 | Arcane | Undead | 853.3 | Undead / Gnome 851.6 | Gnome (851.6) | 831.0 | +20.6 | 835.9 (+2.1%) |
| 25 | Balance | Night Elf | 837.5 | Windshaper 832.1 / Night Elf | Night Elf (837.5) | 836.8 | +0.7 | 837.5 (+0.0%) |
| 26 | Destruction Fire | Undead | 827.5 | Undead / Human 817.3 | Undead (827.5) | 827.2 | +0.3 | 827.5 (+0.0%) |
| 27 | Frost | Undead | 734.4 | Undead / High Order 730.8 | High Order (730.8) | 724.2 | +6.6 | 726.5 (+1.1%) |
| 28 | Smite | Undead | 682.3 | Undead / Human 663.4 | Undead (682.3) | 682.0 | +0.3 | 682.3 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 786.9 | 780.0 (at Night Elf 779.8) | 786.9 |
| hunter__beast-mastery-tallstrider | High Order | 966.3 | 965.9 (at Orc 966.2) | 966.3 |
| hunter__beast-mastery-wolf | Orc | 979.2 | 979.1 (at Orc 979.2) | 979.2 |
| hunter__marksmanship-tallstrider | Night Elf | 982.2 | 978.4 (at Orc 979.0) | 982.2 |
| hunter__marksmanship-wolf | Night Elf | 987.9 | 985.4 (at Orc 985.2) | 987.9 |
| hunter__survival-tallstrider | Orc | 914.4 | 913.3 (at Orc 914.4) | 914.4 |
| hunter__survival-wolf | Orc | 922.9 | 922.7 (at Orc 922.9) | 922.9 |
| paladin__level_60_shock_ret | Undead | 919.2 | 918.6 (at Undead 919.2) | 919.2 |
| paladin__level_60_sub_holy | Dwarf | 930.0 | 928.9 (at Undead 928.9) | 930.0 |
| priest__shadow-holy | Undead | 856.4 | 856.1 (at Undead 856.4) | 856.4 |
| shaman__elemental-level60-mana-tide | Windshaper | 851.4 | 851.4 (at Windshaper 851.4) | 851.4 |
| shaman__enhancement-imp-gw | Orc | 1043.5 | 1028.5 (at Orc 1043.5) | 1043.5 |
| shaman__enhancement-mana-tide | Orc | 949.1 | 933.5 (at Orc 949.1) | 947.2 |
| shaman__enhancement-water-shield | Orc | 995.6 | 977.3 (at Orc 995.6) | 993.1 |
| warlock__affliction_shadow_bolt | Undead | 820.1 | 814.8 (at Orc 812.7) | 820.1 |

Top over bottom: 1.55x (1059.0 / 682.3)

- What moved since fec6eefac: Enhancement (Level 60 +4.6, Mana Tide +1.9, Water Shield +2.5; 68e86a240, 7b1165f5b) and the four mages (Arcane +17.4, Fire +18.1, Frostfire +13.0, Frost +7.9 at best race; 3289048df). Nothing else moved; no leak.
- Ranking: Frostfire 23rd -> 22nd (passes Elemental by 1.0, noise), Arcane 25th -> 24th (passes Balance by 15.8). These gains come from re-ranking on the no-budget pool, which only Enhancement and the mages have had so far (gear-20261206-3).
- Published against current: the mage and Enhancement gaps (+6.6 to +20.6) and Feral / Subtlety (-10.3 / -3.6) are the stale metas / builds.json of results-20261206-1, confirmed.
- Races: Fire's Undead lead grew to +10.4 over Human (paired 20k, 1.1%); Frost Undead +3.5 and Arcane Undead +1.9 on their Horde sets; Frostfire Gnome +2.4 (fairness-20261203-3, -20261205-1).
- New findings: none.

</details>

<details><summary>Previous §1 (fec6eefac, 2026-12-06)</summary>


### 1 (superseded 2026-12-06, 6069ef8be) Cross-spec table (master fec6eefac: Enhancement Phase 0 re-rank and talents (5f8c0ce3e, 414bc139c, f019dff6e), Subtlety to Undead (e34528f99), all re-simmed and published (caf43ea5b); client 1.60.1.71309; pass 78, 2026-12-06)

Full pass: 5k race sweep (seed 1, every race, report requests with only the race changed) of the five changed requests on the fec6eefac CLI; every other row carried from the d7ac19d25 sweep (no sim code or other request changed). "Report's published" is ui/dps_report/data/builds.json (seven metas lag it, results-20261206-1); "Before" is the report race in the d7ac19d25 sweep.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (d7ac19d25) |
|---|---|---|---|---|---|---|---|---|
| 1 | Enhancement | Orc | 1054.4 | Orc / Dwarf 1044.0 | Orc (1054.4) | 1055.2 | -0.8 | 1036.8 (+1.7%) |
| 2 | Feral | Night Elf | 1034.7 | Windshaper 1031.3 / Night Elf | Night Elf (1034.7) | 1034.8 | -0.1 | 1034.7 (+0.0%) |
| 3 | Beast Mastery | Orc | 1025.6 | Orc / Night Elf 1022.7 | Orc (1025.6) | 1025.2 | +0.4 | 1025.6 (+0.0%) |
| 4 | Rogue Subtlety | Undead | 1022.7 | Undead / Night Elf 1013.5 | Undead (1022.7) | 1022.9 | -0.2 | 1022.7 (+0.0%) |
| 5 | Marksmanship | Night Elf | 1013.9 | Orc 1012.8 / Night Elf | Orc (1012.8) | 1012.1 | +0.7 | 1013.9 (+0.0%) |
| 6 | Lone Wolf (hunter) | High Order | 995.9 | Windshaper 993.4 / High Order | Night Elf (994.6) | 994.7 | -0.1 | 995.9 (+0.0%) |
| 7 | Fury (two-hand) | Orc | 993.3 | Orc / Night Elf 989.1 | Orc (993.3) | 993.0 | +0.3 | 993.3 (+0.0%) |
| 8 | Fury (dual wield) | Undead | 984.1 | Undead / High Order 978.5 | Orc (979.4) | 977.7 | +1.7 | 984.1 (+0.0%) |
| 9 | Rogue Seal Fate Swords | Undead | 983.5 | Undead / Night Elf 978.0 | Undead (983.5) | 983.4 | +0.1 | 983.5 (+0.0%) |
| 10 | Arms | Undead | 976.3 | Undead / High Order 970.5 | Orc (974.0) | 973.2 | +0.8 | 976.3 (+0.0%) |
| 11 | Retribution | Undead | 960.6 | Undead / Human 954.4 | Undead (960.6) | 959.8 | +0.8 | 960.6 (+0.0%) |
| 12 | Rogue Mutilate | Undead | 958.2 | Undead / Gnome 952.2 | Undead (958.2) | 957.0 | +1.2 | 958.2 (+0.0%) |
| 13 | Survival | Orc | 947.2 | Orc / High Order 944.7 | Orc (947.2) | 946.2 | +1.0 | 947.2 (+0.0%) |
| 14 | Rogue Seal Fate Daggers | Undead | 946.4 | Undead / Gnome 943.0 | Undead (946.4) | 945.3 | +1.1 | 946.4 (+0.0%) |
| 15 | Rogue Combat Swords | Undead | 945.0 | Undead / Gnome 937.4 | Undead (945.0) | 945.1 | -0.1 | 945.0 (+0.0%) |
| 16 | Affliction | Undead | 935.8 | Undead / Human 931.7 | Undead (935.8) | 935.4 | +0.4 | 935.8 (+0.0%) |
| 17 | Fire | Undead | 915.5 | Undead / Gnome 914.7 | Human (913.3) | 913.1 | +0.2 | 915.5 (+0.0%) |
| 18 | Shadow | Undead | 900.5 | Undead / Human 893.7 | Undead (900.5) | 900.5 | +0.0 | 900.5 (+0.0%) |
| 19 | Rogue Combat Daggers | Undead | 900.5 | Undead / Gnome 894.8 | Undead (900.5) | 899.6 | +0.9 | 900.5 (+0.0%) |
| 20 | Demonology | Undead | 898.6 | Undead / Human 890.0 | Orc (891.3) | 891.5 | -0.2 | 898.6 (+0.0%) |
| 21 | Destruction | Undead | 872.9 | Undead / Human 865.7 | Orc (868.4) | 867.5 | +0.9 | 872.9 (+0.0%) |
| 22 | Elemental | Windshaper | 867.7 | Windshaper / Dwarf 857.5 | Windshaper (867.7) | 867.0 | +0.7 | 867.7 (+0.0%) |
| 23 | Frostfire | Gnome | 855.7 | Undead 850.2 / Gnome | Human (853.1) | 852.4 | +0.7 | 855.7 (+0.0%) |
| 24 | Balance | Night Elf | 837.5 | Windshaper 832.1 / Night Elf | Night Elf (837.5) | 836.8 | +0.7 | 837.5 (+0.0%) |
| 25 | Arcane | Undead | 835.9 | Undead / Gnome 831.6 | Gnome (831.6) | 831.0 | +0.6 | 835.9 (+0.0%) |
| 26 | Destruction Fire | Undead | 827.5 | Undead / Human 817.3 | Undead (827.5) | 827.2 | +0.3 | 827.5 (+0.0%) |
| 27 | Frost | Undead | 726.5 | Undead / High Order 724.2 | High Order (724.2) | 724.2 | +0.0 | 726.5 (+0.0%) |
| 28 | Smite | Undead | 682.3 | Undead / Human 663.4 | Undead (682.3) | 682.0 | +0.3 | 682.3 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 786.9 | 780.0 (at Night Elf 779.8) | 786.9 |
| hunter__beast-mastery-tallstrider | High Order | 966.3 | 965.9 (at Orc 966.2) | 966.3 |
| hunter__beast-mastery-wolf | Orc | 979.2 | 979.1 (at Orc 979.2) | 979.2 |
| hunter__marksmanship-tallstrider | Night Elf | 982.2 | 978.4 (at Orc 979.0) | 982.2 |
| hunter__marksmanship-wolf | Night Elf | 987.9 | 985.4 (at Orc 985.2) | 987.9 |
| hunter__survival-tallstrider | Orc | 914.4 | 913.3 (at Orc 914.4) | 914.4 |
| hunter__survival-wolf | Orc | 922.9 | 922.7 (at Orc 922.9) | 922.9 |
| paladin__level_60_shock_ret | Undead | 919.2 | 918.6 (at Undead 919.2) | 919.2 |
| paladin__level_60_sub_holy | Dwarf | 930.0 | 928.9 (at Undead 928.9) | 930.0 |
| priest__shadow-holy | Undead | 856.4 | 856.1 (at Undead 856.4) | 856.4 |
| shaman__elemental-level60-mana-tide | Windshaper | 851.4 | 851.4 (at Windshaper 851.4) | 851.4 |
| shaman__enhancement-imp-gw | Orc | 1043.5 | 1043.9 (at Orc 1043.5) | 1036.8 |
| shaman__enhancement-mana-tide | Orc | 947.2 | 946.2 (at Orc 947.2) | 932.9 |
| shaman__enhancement-water-shield | Orc | 993.1 | 992.1 (at Orc 993.1) | 976.9 |
| warlock__affliction_shadow_bolt | Undead | 820.1 | 814.8 (at Orc 812.7) | 820.1 |

Top over bottom: 1.55x

- What moved since the d7ac19d25 sweep: only Enhancement (Level 60 +17.6, Imp GW +6.7, Mana Tide +14.3, Water Shield +16.2), from its re-rank and talent commits. Subtlety's numbers are unchanged; only its report race moved (Undead, now its best). No leak.
- Published against current: all 68 builds within 1.1 of builds.json (shared 20k run). fairness-20261206-1 is resolved (caf43ea5b).
- Ranking: Enhancement leads Feral by 19.7; Subtlety 4th at Undead. Top over bottom 1.55x.
- Races: unchanged elsewhere (fairness-20261203-3 now seven specs, -20261205-1, -20261125-1).
- Gear: Enhancement list 1060.9 vs report 1055.2, set equals list. Subtlety wears its Night Elf Alliance list (gear-20261206-2); stale rogue / hunter / Shadow lists (gear-20261206-1); Elemental list still pre-tuning (fairness-20261205-2).
- New findings: none.



</details>

<details><summary>Previous §1 (d7ac19d25, 2026-12-06)</summary>


### 1 (superseded 2026-12-06, fec6eefac) Cross-spec table (master d7ac19d25: Shadowmeld no longer counts as stealth (d3a6d1874), set-bonus forcing for rotopt (b02ddefd1, opt-in), SF Swords / Daggers weapons back by the gold line (defc9b47b, published); feral and Subtlety not re-simmed; client 1.60.1.71309; pass 77, 2026-12-06)

Full pass: 5k race sweep (seed 1, every race, report requests with only the race changed) on the d7ac19d25 CLI. "Report's published" is the metas' `published.dps`; "Before" is the report race in the dcd34ff sweep.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (dcd34ff) |
|---|---|---|---|---|---|---|---|---|
| 1 | Enhancement | Orc | 1036.8 | Orc / Dwarf 1025.8 | Orc (1036.8) | 1038.0 | -1.2 | 1036.8 (+0.0%) |
| 2 | Feral | Night Elf | 1034.7 | Windshaper 1031.3 / Night Elf | Night Elf (1034.7) | 1045.0 | -10.3 | 1045.7 (-1.1%) |
| 3 | Beast Mastery | Orc | 1025.6 | Orc / Night Elf 1022.7 | Orc (1025.6) | 1025.2 | +0.4 | 981.8 (+4.5%) |
| 4 | Rogue Subtlety | Undead | 1022.7 | Undead / Night Elf 1013.5 | Night Elf (1013.5) | 1026.3 | -12.8 | 990.7 (+3.2%) |
| 5 | Marksmanship | Night Elf | 1013.9 | Orc 1012.8 / Night Elf | Orc (1012.8) | 1012.1 | +0.7 | 1013.9 (+0.0%) |
| 6 | Lone Wolf (hunter) | High Order | 995.9 | Windshaper 993.4 / High Order | Night Elf (994.6) | 994.7 | -0.1 | 995.9 (+0.0%) |
| 7 | Fury (two-hand) | Orc | 993.3 | Orc / Night Elf 989.1 | Orc (993.3) | 993.0 | +0.3 | 993.3 (+0.0%) |
| 8 | Fury (dual wield) | Undead | 984.1 | Undead / High Order 978.5 | Orc (979.4) | 977.7 | +1.7 | 984.1 (+0.0%) |
| 9 | Rogue Seal Fate Swords | Undead | 983.5 | Undead / Night Elf 978.0 | Undead (983.5) | 983.4 | +0.1 | 980.9 (+0.3%) |
| 10 | Arms | Undead | 976.3 | Undead / High Order 970.5 | Orc (974.0) | 973.2 | +0.8 | 976.3 (+0.0%) |
| 11 | Retribution | Undead | 960.6 | Undead / Human 954.4 | Undead (960.6) | 959.8 | +0.8 | 960.6 (+0.0%) |
| 12 | Rogue Mutilate | Undead | 958.2 | Undead / Gnome 952.2 | Undead (958.2) | 957.0 | +1.2 | 954.9 (+0.3%) |
| 13 | Survival | Orc | 947.2 | Orc / High Order 944.7 | Orc (947.2) | 946.2 | +1.0 | 947.2 (+0.0%) |
| 14 | Rogue Seal Fate Daggers | Undead | 946.4 | Undead / Gnome 943.0 | Undead (946.4) | 945.3 | +1.1 | 930.1 (+1.8%) |
| 15 | Rogue Combat Swords | Undead | 945.0 | Undead / Gnome 937.4 | Undead (945.0) | 945.1 | -0.1 | 945.0 (+0.0%) |
| 16 | Affliction | Undead | 935.8 | Undead / Human 931.7 | Undead (935.8) | 935.4 | +0.4 | 935.8 (+0.0%) |
| 17 | Fire | Undead | 915.5 | Undead / Gnome 914.7 | Human (913.3) | 913.1 | +0.2 | 915.5 (+0.0%) |
| 18 | Shadow | Undead | 900.5 | Undead / Human 893.7 | Undead (900.5) | 900.5 | +0.0 | 900.5 (+0.0%) |
| 19 | Rogue Combat Daggers | Undead | 900.5 | Undead / Gnome 894.8 | Undead (900.5) | 899.6 | +0.9 | 897.5 (+0.3%) |
| 20 | Demonology | Undead | 898.6 | Undead / Human 890.0 | Orc (891.3) | 891.5 | -0.2 | 898.6 (+0.0%) |
| 21 | Destruction | Undead | 872.9 | Undead / Human 865.7 | Orc (868.4) | 867.5 | +0.9 | 872.9 (+0.0%) |
| 22 | Elemental | Windshaper | 867.7 | Windshaper / Dwarf 857.5 | Windshaper (867.7) | 867.0 | +0.7 | 866.4 (+0.2%) |
| 23 | Frostfire | Gnome | 855.7 | Undead 850.2 / Gnome | Human (853.1) | 852.4 | +0.7 | 855.7 (+0.0%) |
| 24 | Balance | Night Elf | 837.5 | Windshaper 832.1 / Night Elf | Night Elf (837.5) | 836.8 | +0.7 | 837.5 (+0.0%) |
| 25 | Arcane | Undead | 835.9 | Undead / Gnome 831.6 | Gnome (831.6) | 831.0 | +0.6 | 835.9 (+0.0%) |
| 26 | Destruction Fire | Undead | 827.5 | Undead / Human 817.3 | Undead (827.5) | 827.2 | +0.3 | 827.5 (+0.0%) |
| 27 | Frost | Undead | 726.5 | Undead / High Order 724.2 | High Order (724.2) | 724.2 | +0.0 | 726.5 (+0.0%) |
| 28 | Smite | Undead | 682.3 | Undead / Human 663.4 | Undead (682.3) | 682.0 | +0.3 | 682.3 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 786.9 | 780.0 (at Night Elf 779.8) | 786.9 |
| hunter__beast-mastery-tallstrider | High Order | 966.3 | 965.9 (at Orc 966.2) | 923.4 |
| hunter__beast-mastery-wolf | Orc | 979.2 | 979.1 (at Orc 979.2) | 936.3 |
| hunter__marksmanship-tallstrider | Night Elf | 982.2 | 978.4 (at Orc 979.0) | 982.2 |
| hunter__marksmanship-wolf | Night Elf | 987.9 | 985.4 (at Orc 985.2) | 987.9 |
| hunter__survival-tallstrider | Orc | 914.4 | 913.3 (at Orc 914.4) | 914.4 |
| hunter__survival-wolf | Orc | 922.9 | 922.7 (at Orc 922.9) | 922.9 |
| paladin__level_60_shock_ret | Undead | 919.2 | 918.6 (at Undead 919.2) | 919.2 |
| paladin__level_60_sub_holy | Dwarf | 930.0 | 928.9 (at Undead 928.9) | 930.0 |
| priest__shadow-holy | Undead | 856.4 | 856.1 (at Undead 856.4) | 856.4 |
| shaman__elemental-level60-mana-tide | Windshaper | 851.4 | 851.4 (at Windshaper 851.4) | 851.4 |
| shaman__enhancement-imp-gw | Orc | 1036.8 | 1038.0 (at Orc 1036.8) | 1016.8 |
| shaman__enhancement-mana-tide | Orc | 932.9 | 933.5 (at Orc 932.9) | 932.9 |
| shaman__enhancement-water-shield | Orc | 976.9 | 977.3 (at Orc 976.9) | 976.9 |
| warlock__affliction_shadow_bolt | Undead | 820.1 | 814.8 (at Orc 812.7) | 820.1 |

Top over bottom: 1.52x

- What moved since the dcd34ff sweep: the class tuning step 2 work published at 001cdfc3c (BM +4.5%, Subtlety +4.1% before Shadowmeld, SF Daggers, Mutilate, Combat Daggers, Imp GW) and Shadowmeld (d3a6d1874): Feral -11.0, Subtlety -12.8. No leak: the set-bonus core change moves no request.
- Published against current: all within 1.2 except Feral -10.3 (Feral FF -11.0) and Subtlety -12.8: the Shadowmeld fix wasn't re-simmed. Enhancement now leads Feral; Subtlety falls behind BM (fairness-20261206-1).
- Races: Feral stays Night Elf (+1.9 over High Order at 5k, +3.3 on Feral FF at 20k). Subtlety's best is Undead again, +9.2 (+9.9 at 20k). The other Undead / Gnome / High Order gaps as before (fairness-20261203-3, -20261205-1, -20261125-1).
- Gear and consumables: unchanged apart from the SF weapon swaps; phase0_check.py has only the old sub-2 DPS flags.
- New finding: fairness-20261206-1 (high).

</details>

<details><summary>Previous §1 (001cdfc3c, 2026-12-05)</summary>


### 1 (superseded 2026-12-06, d7ac19d25) Cross-spec table (master 001cdfc3c: class tuning step 2: rogue re-tune and SF regear (6ee82343b, 6e93a0b49), shaman re-tune (12c6d44ac), BM Summon Hawk (001f66d79), Shadow check (da969770e), race rows for rogue / shaman / hunter / priest, report re-simmed and published; no sim code change; client 1.60.1.71309; pass 76, 2026-12-05)


No full sweep this pass (no sim code moved; healer auditors on the CPUs). Best race and the report race's DPS come from the published race tables (ui/dps_report/data/races.json); "Shared run" is the loop's 20k run of the report requests on the 001cdfc3c CLI; "Before" is the report race in the dcd34ff 5k sweep.

| # | Spec | Best race (report table) | Report race (table) | Published | Shared run | Gap | Before (dcd34ff sweep, 5k) |
|---|---|---|---|---|---|---|---|
| 1 | Feral | Night Elf | Night Elf (1045.0) | 1045.0 | 1044.9 | -0.1 | 1045.7 (-0.1%) |
| 2 | Enhancement | Orc | Orc (1038.0) | 1038.0 | 1037.8 | -0.2 | 1036.8 (+0.1%) |
| 3 | Rogue Subtlety | Night Elf | Night Elf (1026.3) | 1026.3 | 1026.5 | +0.2 | 985.5 (+4.1%) |
| 4 | Beast Mastery | Orc | Orc (1025.2) | 1025.2 | 1025.4 | +0.2 | 981.8 (+4.4%) |
| 5 | Marksmanship | Night Elf 1013.8 | Orc (1012.1) | 1012.1 | 1012.2 | +0.1 | 1012.8 (-0.1%) |
| 6 | Lone Wolf (hunter) | High Order 995.5 | Night Elf (994.7) | 994.7 | 994.8 | +0.1 | 994.6 (+0.0%) |
| 7 | Fury (two-hand) | Orc | Orc (993.0) | 993.0 | 993.6 | +0.6 | 993.3 (-0.0%) |
| 8 | Rogue Seal Fate Swords | Undead | Undead (989.2) | 989.2 | 989.3 | +0.1 | 980.9 (+0.8%) |
| 9 | Fury (dual wield) | Undead 982.9 | Orc (977.7) | 977.7 | 978.6 | +0.9 | 979.4 (-0.2%) |
| 10 | Arms | Undead 975.9 | Orc (973.2) | 973.2 | 973.2 | +0.0 | 974.0 (-0.1%) |
| 11 | Retribution | Undead | Undead (959.8) | 959.8 | 960.4 | +0.6 | 960.6 (-0.1%) |
| 12 | Rogue Mutilate | Undead | Undead (957.0) | 957.0 | 957.4 | +0.4 | 954.9 (+0.2%) |
| 13 | Rogue Seal Fate Daggers | Undead | Undead (950.3) | 950.3 | 951.3 | +1.0 | 930.1 (+2.2%) |
| 14 | Survival | Orc | Orc (946.2) | 946.2 | 946.7 | +0.5 | 947.2 (-0.1%) |
| 15 | Rogue Combat Swords | Undead | Undead (945.1) | 945.1 | 945.5 | +0.4 | 945.0 (+0.0%) |
| 16 | Affliction | Undead | Undead (935.4) | 935.4 | 935.7 | +0.3 | 935.8 (-0.0%) |
| 17 | Fire | Undead 916.4 | Human (913.1) | 913.1 | 912.9 | -0.2 | 913.3 (-0.0%) |
| 18 | Shadow | Undead | Undead (900.5) | 900.5 | 900.4 | -0.1 | 900.5 (+0.0%) |
| 19 | Rogue Combat Daggers | Undead | Undead (899.6) | 899.6 | 900.6 | +1.0 | 897.5 (+0.2%) |
| 20 | Demonology | Undead 897.8 | Orc (891.5) | 891.5 | 891.4 | -0.1 | 891.3 (+0.0%) |
| 21 | Destruction | Undead 872.2 | Orc (867.5) | 867.5 | 867.6 | +0.1 | 868.4 (-0.1%) |
| 22 | Elemental | Windshaper | Windshaper (867.0) | 867.0 | 867.5 | +0.5 | 866.4 (+0.1%) |
| 23 | Frostfire | Gnome 854.8 | Human (852.4) | 852.4 | 852.5 | +0.1 | 853.1 (-0.1%) |
| 24 | Balance | High Order 840.8 | Night Elf (836.8) | 836.8 | 837.4 | +0.6 | 837.5 (-0.1%) |
| 25 | Arcane | Undead 835.6 | Gnome (831.0) | 831.0 | 831.4 | +0.4 | 831.6 (-0.1%) |
| 26 | Destruction Fire | Undead | Undead (827.2) | 827.2 | 827.7 | +0.5 | 827.5 (-0.0%) |
| 27 | Frost | Undead 725.1 | High Order (724.2) | 724.2 | 724.5 | +0.3 | 724.2 (+0.0%) |
| 28 | Smite | Undead | Undead (682.0) | 682.0 | 682.0 | +0.0 | 682.3 (-0.0%) |

Top over bottom: 1.53x

- What moved (all step 2 work, no leak; no sim code changed): Subtlety +4.1% (new APL and talents), Beast Mastery +4.4% (Summon Hawk), Seal Fate Daggers +2.2% (Alcor's Sunrazor, APL), Seal Fate Swords +0.8% (Felstriker off hand), the rest within 0.2%. Against the stale pre-step-2 report: rogues now 3rd (Subtlety) to 19th, Enhancement 2nd, Lone Wolf 6th, BM 4th.
- Published against current: all 68 within 1.1 DPS. The re-sim reached every build at once.
- Buffs, debuffs, encounter and consumables: identical to dcd34ff on every request.
- Races: Subtlety's Undead gap is gone (Night Elf best by 3.5). No re-tuned spec gained a gap.
- New findings: fairness-20261205-2 (Enhancement list not re-ranked, about +20 estimated, would take first; its list row pins the pre-tuning Imp GW talents; Elemental and Shadow lists not re-checked), fairness-20261205-3 (SFS's Felstriker skipped the gold line, -4.5 to -5.6 measured). Explosives re-measured: SF Swords +6.7 with the mine would pass Lone Wolf and Fury 2H (fairness-20261125-2).

</details>

<details><summary>Previous §1 (dcd34ff, 2026-12-05)</summary>


### 1 (superseded 2026-12-05, 001cdfc3c) Cross-spec table (master dcd34ff: Blizzard's Dec 4 / Dec 7 class tuning step 1 (hunter 88182851e, rogue aab9b8573, shaman 6fa538cb2, priest 22419e204; warrior / mage T1 5P 0b5449ddb, bear, Protection and Holy paladin moving no DPS build); report not re-simmed (step 2 pending); client 1.60.1.71309; pass 75, 2026-12-05)

Full pass: 5k race sweep (seed 1, every race, report requests with only the race changed) on the dcd34ff CLI. "Report's published" is the metas' `published.dps` (stale, results-20261205-1); the report itself predates the class tuning.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (fb177b9) |
|---|---|---|---|---|---|---|---|---|
| 1 | Feral | Night Elf | 1045.7 | Windshaper 1031.3 / Night Elf | Night Elf (1045.7) | 1040.4 | +5.3 | 1045.7 (+0.0%) |
| 2 | Enhancement | Orc | 1036.8 | Orc / Dwarf 1025.8 | Orc (1036.8) | 947.0 | +89.8 | 952.3 (+8.9%) |
| 3 | Marksmanship | Night Elf | 1013.9 | Orc 1012.8 / Night Elf | Orc (1012.8) | 1052.4 | -39.6 | 1055.2 (-3.9%) |
| 4 | Lone Wolf (hunter) | High Order | 995.9 | Windshaper 993.4 / High Order | Night Elf (994.6) | 1088.3 | -93.7 | 1090.0 (-8.6%) |
| 5 | Fury (two-hand) | Orc | 993.3 | Orc / Night Elf 989.1 | Orc (993.3) | 990.5 | +2.8 | 993.3 (+0.0%) |
| 6 | Rogue Subtlety | Undead | 990.7 | Undead / Night Elf 985.5 | Night Elf (985.5) | 794.9 | +190.6 | 799.6 (+23.9%) |
| 7 | Fury (dual wield) | Undead | 984.1 | Undead / High Order 978.5 | Orc (979.4) | 976.4 | +3.0 | 984.1 (+0.0%) |
| 8 | Beast Mastery | Orc | 981.8 | Orc / Night Elf 979.5 | Orc (981.8) | 1018.5 | -36.7 | 1018.2 (-3.6%) |
| 9 | Rogue Seal Fate Swords | Undead | 980.9 | Undead / Night Elf 975.5 | Undead (980.9) | 875.3 | +105.6 | 881.0 (+11.3%) |
| 10 | Arms | Undead | 976.3 | Undead / High Order 970.5 | Orc (974.0) | 934.7 | +39.3 | 976.3 (+0.0%) |
| 11 | Retribution | Undead | 960.6 | Undead / Human 954.4 | Undead (960.6) | 953.0 | +7.6 | 960.6 (+0.0%) |
| 12 | Rogue Mutilate | Undead | 954.9 | Undead / Gnome 948.8 | Undead (954.9) | 817.2 | +137.7 | 825.5 (+15.7%) |
| 13 | Survival | Orc | 947.2 | Orc / High Order 944.7 | Orc (947.2) | 941.1 | +6.1 | 947.4 (-0.0%) |
| 14 | Rogue Combat Swords | Undead | 945.0 | Undead / Gnome 937.4 | Undead (945.0) | 858.0 | +87.0 | 867.4 (+8.9%) |
| 15 | Affliction | Undead | 935.8 | Undead / Human 931.7 | Undead (935.8) | 930.1 | +5.7 | 935.8 (+0.0%) |
| 16 | Rogue Seal Fate Daggers | Undead | 930.1 | Undead / Gnome 920.7 | Undead (930.1) | 846.7 | +83.4 | 855.9 (+8.7%) |
| 17 | Fire | Undead | 915.5 | Undead / Gnome 914.7 | Human (913.3) | 917.0 | -3.7 | 915.5 (+0.0%) |
| 18 | Shadow | Undead | 900.5 | Undead / Human 893.7 | Undead (900.5) | 845.2 | +55.3 | 848.3 (+6.2%) |
| 19 | Demonology | Undead | 898.6 | Undead / Human 890.0 | Orc (891.3) | 891.5 | -0.2 | 898.6 (+0.0%) |
| 20 | Rogue Combat Daggers | Undead | 897.5 | Undead / Gnome 891.3 | Undead (897.5) | 845.2 | +52.3 | 855.2 (+4.9%) |
| 21 | Destruction | Undead | 872.9 | Undead / Human 865.7 | Orc (868.4) | 867.5 | +0.9 | 872.9 (+0.0%) |
| 22 | Elemental | Windshaper | 866.4 | Windshaper / Dwarf 856.7 | Windshaper (866.4) | 849.1 | +17.3 | 850.3 (+1.9%) |
| 23 | Frostfire | Gnome | 855.7 | Undead 850.2 / Gnome | Human (853.1) | 861.2 | -8.1 | 855.7 (+0.0%) |
| 24 | Balance | Night Elf | 837.5 | Windshaper 832.1 / Night Elf | Night Elf (837.5) | 836.8 | +0.7 | 837.5 (+0.0%) |
| 25 | Arcane | Undead | 835.9 | Undead / Gnome 831.6 | Gnome (831.6) | 831.0 | +0.6 | 835.9 (+0.0%) |
| 26 | Destruction Fire | Undead | 827.5 | Undead / Human 817.3 | Undead (827.5) | 823.6 | +3.9 | 827.5 (+0.0%) |
| 27 | Frost | Undead | 726.5 | Undead / High Order 724.2 | High Order (724.2) | 724.2 | +0.0 | 726.5 (+0.0%) |
| 28 | Smite | Undead | 682.3 | Undead / Human 663.4 | Undead (682.3) | 678.6 | +3.7 | 682.3 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 786.9 | 780.0 (at Night Elf 779.8) | 786.9 |
| hunter__beast-mastery-tallstrider | Orc | 923.4 | 959.1 (at Orc 923.4) | 959.8 |
| hunter__beast-mastery-wolf | Orc | 936.3 | 972.4 (at Orc 936.3) | 972.6 |
| hunter__marksmanship-tallstrider | Night Elf | 982.2 | 1018.7 (at Orc 979.0) | 1023.5 |
| hunter__marksmanship-wolf | Night Elf | 987.9 | 1025.7 (at Orc 985.2) | 1029.1 |
| hunter__survival-tallstrider | Orc | 914.4 | 908.5 (at Orc 914.4) | 914.6 |
| hunter__survival-wolf | Orc | 922.9 | 917.8 (at Orc 922.9) | 923.1 |
| paladin__level_60_shock_ret | Undead | 919.2 | 887.6 (at Undead 919.2) | 919.2 |
| paladin__level_60_sub_holy | Dwarf | 930.0 | 922.3 (at Undead 928.9) | 930.0 |
| priest__shadow-holy | Undead | 856.4 | 803.5 (at Undead 856.4) | 807.0 |
| shaman__elemental-level60-mana-tide | Windshaper | 851.4 | 836.9 (at Windshaper 851.4) | 837.0 |
| shaman__enhancement-imp-gw | Orc | 1016.8 | 940.8 (at Orc 1016.8) | 945.4 |
| shaman__enhancement-mana-tide | Orc | 932.9 | 856.8 (at Orc 932.9) | 861.8 |
| shaman__enhancement-water-shield | Orc | 976.9 | 899.5 (at Orc 976.9) | 904.9 |
| warlock__affliction_shadow_bolt | Undead | 820.1 | 814.8 (at Orc 812.7) | 820.1 |

Top over bottom: 1.53x

- What moved (each to its commit, no leak; untouched classes bit-identical): rogues +4.9% to +23.9% (Subtlety +191, Mutilate +129, Seal Fate Swords +100, Combat Swords +78, Seal Fate Daggers +74, Combat Daggers +42; aab9b8573); Enhancement +8.9% and its variants +7.6 to +8.2%, Elemental +1.9% (6fa538cb2); Shadow +6.2%, Shadow-Holy +6.1% (22419e204); Lone Wolf -8.6%, MM -3.9%, BM -3.6% and their variants alike (88182851e); Survival unchanged (melee; the mark and aura are ranged AP only).
- Published against current: stale for every tuned spec (17 to 191 DPS) until class tuning step 2 re-sims all builds; the published order is wrong meanwhile (rogues climb to 6th-20th, Enhancement 2nd, Lone Wolf 4th, BM 8th). Confirms results-20261205-1; not filed again.
- Phase 0 lists of the tuned specs are now on an older sim than the rest; step 2 re-ranks where a stat moved (hunter RAP, rogue poison weapons). Check after step 2.
- New findings: none. Still open: 20261205-1 (Frostfire Gnome +2.6), 20261204-1, 20261203-3 (Subtlety now Undead +5.2), 20261125-1 (MM Night Elf +1.1), 20261125-2 (explosives), 20261125-3, 20261124-2, 20261118-1.


</details>

<details><summary>Previous §1 (fb177b9, 2026-12-05)</summary>


### 1 (superseded 2026-12-05, dcd34ff) Cross-spec table (master fb177b9: DPS Report regenerated for the hotfix follow-up (all 68 builds); Destiny on Arms and Ret, Mighty Intellect on Affliction (e3c3c5e45); Blackhand's Breadth re-picks (458994177); ring re-rank for Fury (f430903bd); Enhancement on its Phase 0 set (bd534ba0b); mechanics fixes incl. mana gem / Robe of the Archmage shared cooldown and Libram of Law (9855e5fac); client 1.60.1.71139; pass 74, 2026-12-05)

Full pass: 5k race sweep (seed 1, every race, report requests with only the race changed) on the fb177b9 CLI. "Published" is ui/dps_report/data/builds.json at fb177b9 (the metas' `published.dps` were not refreshed: results-20261205-1). The variant table's published column still reads the metas. "Before" is the 39c0f8df0 baseline.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Published (builds.json) | Gap | Before (39c0f8df0) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | High Order | 1090.0 | Windshaper 1087.4 / High Order | Night Elf (1088.7) | 1088.8 | -0.1 | 1090.0 (+0.0%) |
| 2 | Marksmanship | Night Elf | 1055.2 | Orc 1053.6 / Night Elf | Orc (1053.6) | 1052.9 | +0.7 | 1055.2 (+0.0%) |
| 3 | Feral | Night Elf | 1045.7 | Windshaper 1031.3 / Night Elf | Night Elf (1045.7) | 1045.0 | +0.7 | 1040.2 (+0.5%) |
| 4 | Beast Mastery | Orc | 1018.2 | Orc / Night Elf 1016.3 | Orc (1018.2) | 1018.8 | -0.6 | 1018.2 (+0.0%) |
| 5 | Fury (two-hand) | Orc | 993.3 | Orc / Night Elf 989.1 | Orc (993.3) | 993.0 | +0.3 | 991.8 (+0.2%) |
| 6 | Fury (dual wield) | Undead | 984.1 | Undead / High Order 978.5 | Orc (979.4) | 977.7 | +1.7 | 982.0 (+0.2%) |
| 7 | Arms | Undead | 976.3 | Undead / High Order 970.5 | Orc (974.0) | 973.2 | +0.8 | 940.2 (+3.8%) |
| 8 | Retribution | Undead | 960.6 | Undead / Human 954.4 | Undead (960.6) | 959.8 | +0.8 | 959.3 (+0.1%) |
| 9 | Enhancement | Orc | 952.3 | Orc / Dwarf 946.6 | Orc (952.3) | 953.4 | -1.1 | 947.0 (+0.6%) |
| 10 | Survival | Orc | 947.4 | Orc / High Order 944.9 | Orc (947.4) | 946.4 | +1.0 | 942.0 (+0.6%) |
| 11 | Affliction | Undead | 935.8 | Undead / Human 931.7 | Undead (935.8) | 935.4 | +0.4 | 933.9 (+0.2%) |
| 12 | Fire | Undead | 915.5 | Undead / Gnome 914.7 | Human (913.3) | 913.1 | +0.2 | 919.7 (-0.5%) |
| 13 | Demonology | Undead | 898.6 | Undead / Human 890.0 | Orc (891.3) | 891.5 | -0.2 | 898.6 (+0.0%) |
| 14 | Rogue Seal Fate Swords | Undead | 881.0 | Undead / Night Elf 873.7 | Undead (881.0) | 881.4 | -0.4 | 881.0 (+0.0%) |
| 15 | Destruction | Undead | 872.9 | Undead / Human 865.7 | Orc (868.4) | 867.5 | +0.9 | 872.9 (+0.0%) |
| 16 | Rogue Combat Swords | Undead | 867.4 | Undead / Gnome 858.0 | Undead (867.4) | 867.4 | +0.0 | 863.5 (+0.5%) |
| 17 | Rogue Seal Fate Daggers | Undead | 855.9 | Undead / Gnome 845.3 | Undead (855.9) | 855.2 | +0.7 | 852.5 (+0.4%) |
| 18 | Frostfire | Gnome | 855.7 | Undead 850.2 / Gnome | Human (853.1) | 852.4 | +0.7 | 862.6 (-0.8%) |
| 19 | Rogue Combat Daggers | Undead | 855.2 | Undead / Gnome 848.0 | Undead (855.2) | 854.2 | +1.0 | 851.6 (+0.4%) |
| 20 | Elemental | Windshaper | 850.3 | Windshaper / Dwarf 841.8 | Windshaper (850.3) | 849.1 | +1.2 | 850.3 (+0.0%) |
| 21 | Shadow | Undead | 848.3 | Undead / Human 841.1 | Undead (848.3) | 848.3 | +0.0 | 848.3 (+0.0%) |
| 22 | Balance | Night Elf | 837.5 | Windshaper 832.1 / Night Elf | Night Elf (837.5) | 836.8 | +0.7 | 837.5 (+0.0%) |
| 23 | Arcane | Undead | 835.9 | Undead / Gnome 831.6 | Gnome (831.6) | 831.0 | +0.6 | 835.9 (+0.0%) |
| 24 | Destruction Fire | Undead | 827.5 | Undead / Human 817.3 | Undead (827.5) | 827.2 | +0.3 | 827.5 (+0.0%) |
| 25 | Rogue Mutilate | Undead | 825.5 | Undead / Gnome 816.9 | Undead (825.5) | 824.8 | +0.7 | 822.4 (+0.4%) |
| 26 | Rogue Subtlety | Undead | 799.6 | Undead / Night Elf 795.6 | Night Elf (795.6) | 795.1 | +0.5 | 797.9 (+0.2%) |
| 27 | Frost | Undead | 726.5 | Undead / High Order 724.2 | High Order (724.2) | 724.2 | +0.0 | 727.3 (-0.1%) |
| 28 | Smite | Undead | 682.3 | Undead / Human 663.4 | Undead (682.3) | 682.0 | +0.3 | 682.3 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 786.9 | 780.0 (at Night Elf 779.8) | 786.9 |
| hunter__beast-mastery-tallstrider | Night Elf | 959.8 | 959.1 (at Orc 959.8) | 959.8 |
| hunter__beast-mastery-wolf | Orc | 972.6 | 972.4 (at Orc 972.6) | 972.6 |
| hunter__marksmanship-tallstrider | Night Elf | 1023.5 | 1018.7 (at Orc 1019.7) | 1023.5 |
| hunter__marksmanship-wolf | Night Elf | 1029.1 | 1025.7 (at Orc 1025.9) | 1029.1 |
| hunter__survival-tallstrider | Orc | 914.6 | 908.5 (at Orc 914.6) | 909.3 |
| hunter__survival-wolf | Orc | 923.1 | 917.8 (at Orc 923.1) | 917.7 |
| paladin__level_60_shock_ret | Undead | 919.2 | 887.6 (at Undead 919.2) | 891.7 |
| paladin__level_60_sub_holy | Dwarf | 930.0 | 922.3 (at Undead 928.9) | 926.9 |
| priest__shadow-holy | Undead | 807.0 | 803.5 (at Undead 807.0) | 807.0 |
| shaman__elemental-level60-mana-tide | Windshaper | 837.0 | 836.9 (at Windshaper 837.0) | 837.0 |
| shaman__enhancement-imp-gw | Orc | 945.4 | 940.8 (at Orc 945.4) | 939.8 |
| shaman__enhancement-mana-tide | Orc | 861.8 | 856.8 (at Orc 861.8) | 856.5 |
| shaman__enhancement-water-shield | Orc | 904.9 | 899.5 (at Orc 904.9) | 898.1 |
| warlock__affliction_shadow_bolt | Undead | 820.1 | 814.8 (at Orc 812.7) | 820.1 |

Top over bottom: 1.60x

- What moved (each to its commit, no leak): Arms +3.8% (Destiny, e3c3c5e45); Shock Ret +27.5 (Destiny plus Libram of Law), Ret +1.3 (Libram of Law x1.04, 9855e5fac); Feral +5.5, Survival +5.4, Combat Swords +3.9, Combat Daggers +3.6, Seal Fate Daggers +3.4, Mutilate +3.1, Subtlety +1.7 (Blackhand's Breadth, 458994177; Seal Fate Swords kept its trinket, 0.0); Enhancement +5.3 (Phase 0 set, bd534ba0b); Fury DW +2.1, Fury 2H +1.5 (ring re-rank, f430903bd); Affliction +1.9 (Mighty Intellect); Frostfire -9.5, Fire -4.2, Frost -0.8 (mana gems share category 30 with Robe of the Archmage, 9855e5fac; Arcane wears no Robe and stays). Every other row is bit-identical to the baseline.
- Published against current: the regenerated report is within 1.1 of the shared 20k run on all 68 builds and within 1.7 of this 5k sweep on every base build; the order matches.
- New (fairness-20261205-1, low): Frostfire's best race is now Gnome, paired 20k +2.6 over Human. The Robe still holds Fire's and Frostfire's chest (paired 20k, next best -4.9 to -8.0).
- Resolved: fairness-20261203-1 (every DPS list now on a sim at or after the Dec 1 rulings).
- Still open: 20261205-1, 20261204-1 (shadow bolt Revelation), 20261203-3 (Undead +2.2 to +7.3 for eight specs), 20261125-1 (MM Night Elf +1.6), 20261125-2 (explosives), 20261125-3, 20261124-2 (Fire), 20261118-1 (Balance Wrath High Order +7.1).

</details>

<details><summary>Previous §1 (39c0f8df0, 2026-12-03)</summary>


### 1 (superseded 2026-12-05, fb177b9) Cross-spec table (master 39c0f8df0: Dec 1 hotfixes (08ddfa19d: 15 health a Stamina point, +25% potions), Nov 22-28 Forever updates (Blackhand's Breadth mark always lands, Chain Lightning Clearcasting, Fengus' Ferocity spell power, Chastise in Shadowform, Intensity on Incinerate), Dec 1 rulings (5f088bfe2, standards 45); report not re-simmed; client 1.60.1.71139; pass 72, 2026-12-03)

Full pass: 5k race sweep (seed 1, every race, report requests with only the race changed) on the 39c0f8df0 CLI. "Report's published" is meta `published.dps` from the 4f9d0c887 re-sim. "Before" is the a80418a23 baseline.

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

- What moved: every Undead build +3 to +6 (rogues +5.3 to +5.8, Ret +4.2, Affliction +3.2, Destruction Fire +3.6, Shadow +3.1, Smite +3.4), from 08ddfa19d's 15 health a Stamina point through Touch of the Grave (5% of max health). Blackhand's Breadth wearers (Fury, Fury 2H, Enhancement) +0.7 to +1.0 from 3ad9ef6b0. No other report-race row moved more than 0.3. The published gaps (up to +6.4) are the pending re-sim the brief orders after the Dec 1 fixes (results-20261202-1), not a partial re-sim.
- New (fairness-20261203-3, medium): Undead is now the best race for eight specs on another race: paired 20k Demonology +6.6, Fury DW +5.3, Arcane +4.9, Destruction +4.7, Arms +3.9, Fire +3.8, Subtlety +2.9, Frost +1.5.
- New (fairness-20261203-2, medium): Blackhand's Breadth now beats Chained Essence of Eranikus on Survival (+5.7), Feral (+4.4) and four rogue builds (+3.0 to +3.9).
- Checked, no finding: Magician's Cord (272393, now for priests and warlocks) loses to the worn waist by 7.4 (Affliction), 8.2 (Shadow), 12.2 (Destruction); Don Rodrigo's Band stays infeasible (Exalted); Fengus' Ferocity is in no report request.
- Still open: 20261203-1 (lists not re-ranked), 20261202-1 (Warblade), 20261201-2, 20261126-3, 20261125-1 (MM Night Elf +1.6), 20261125-2 (explosives), 20261125-3 (folded into 20261203-3).

</details>

<details><summary>Previous §1 (a80418a23, 2026-12-03)</summary>


### 1 (superseded 2026-12-03, 39c0f8df0) Cross-spec table (master a80418a23: report re-simmed after the Dec 1-2 batch (4f9d0c887), hunter BM / MM / LW Phase 0 re-rank (37a2cb0e3, bd004f0d5); no sim code change; client 1.60.1.71139; pass 71, 2026-12-03)

Partial sweep: sim/ is unchanged since the 1a6cd9c6e baseline, so only the eight hunter requests whose gear changed were re-swept (5k, seed 1, every race, a80418a23 CLI); every other row is the 1a6cd9c6e sweep. "Report's published" is meta `published.dps` from the 4f9d0c887 re-sim. "Before" is the 1a6cd9c6e sweep at the best race. This is the new baseline.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (1a6cd9c6e) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | High Order | 1090.1 | Windshaper 1087.4 / High Order | Night Elf (1089.9) | 1088.3 | +1.6 | 1064.3 (+2.4%) |
| 2 | Marksmanship | Night Elf | 1055.0 | Orc 1052.7 / Night Elf | Orc (1052.7) | 1052.4 | +0.3 | 1033.4 (+2.1%) |
| 3 | Feral | Night Elf | 1040.2 | Windshaper 1024.3 / Night Elf | Night Elf (1040.2) | 1040.4 | -0.2 | 1040.2 (+0.0%) |
| 4 | Beast Mastery | Orc | 1018.4 | Orc / Night Elf 1016.3 | Orc (1018.4) | 1018.5 | -0.1 | 998.6 (+2.0%) |
| 5 | Fury (two-hand) | Orc | 991.1 | Orc / Night Elf 984.9 | Orc (991.1) | 990.5 | +0.6 | 991.1 (+0.0%) |
| 6 | Fury (dual wield) | Undead | 976.7 | Undead / High Order 976.5 | Orc (976.5) | 976.4 | +0.1 | 976.7 (+0.0%) |
| 7 | Retribution | Undead | 955.1 | Undead / Human 949.9 | Undead (955.1) | 953.0 | +2.1 | 955.1 (+0.0%) |
| 8 | Enhancement | Orc | 946.0 | Orc / Dwarf 940.0 | Orc (946.0) | 947.0 | -1.0 | 946.0 (+0.0%) |
| 9 | Survival | Orc | 942.0 | Orc / High Order 939.9 | Orc (942.0) | 941.1 | +0.9 | 942.0 (+0.0%) |
| 10 | Arms | Orc | 936.2 | Orc / Night Elf 933.1 | Orc (936.2) | 934.7 | +1.5 | 936.2 (+0.0%) |
| 11 | Affliction | Undead | 930.7 | Undead / Human 928.5 | Undead (930.7) | 930.1 | +0.6 | 930.7 (+0.0%) |
| 12 | Fire | Gnome | 918.4 | Undead 915.9 / Gnome | Human (917.2) | 917.0 | +0.2 | 918.4 (+0.0%) |
| 13 | Demonology | Undead | 895.7 | Undead / Human 890.0 | Orc (891.3) | 891.5 | -0.2 | 895.7 (+0.0%) |
| 14 | Rogue Seal Fate Swords | Undead | 875.7 | Undead / Night Elf 873.0 | Undead (875.7) | 875.3 | +0.4 | 875.7 (+0.0%) |
| 15 | Destruction | Undead | 870.0 | Undead / Human 865.7 | Orc (868.4) | 867.5 | +0.9 | 870.0 (+0.0%) |
| 16 | Frostfire | Human | 862.6 | Undead 857.7 / Human | Human (862.6) | 861.2 | +1.4 | 862.6 (+0.0%) |
| 17 | Rogue Combat Swords | Undead | 858.0 | Undead / High Order 854.2 | Undead (858.0) | 858.0 | +0.0 | 858.0 (+0.0%) |
| 18 | Elemental | Windshaper | 850.3 | Windshaper / Dwarf 841.8 | Windshaper (850.3) | 849.1 | +1.2 | 850.3 (+0.0%) |
| 19 | Rogue Seal Fate Daggers | Undead | 847.0 | Undead / Night Elf 842.8 | Undead (847.0) | 846.7 | +0.3 | 847.0 (+0.0%) |
| 20 | Rogue Combat Daggers | Undead | 845.8 | Undead / Gnome 843.4 | Undead (845.8) | 845.2 | +0.6 | 845.8 (+0.0%) |
| 21 | Shadow | Undead | 845.2 | Undead / Human 841.1 | Undead (845.2) | 845.2 | +0.0 | 845.2 (+0.0%) |
| 22 | Balance | Night Elf | 837.5 | Windshaper 832.1 / Night Elf | Night Elf (837.5) | 836.8 | +0.7 | 837.5 (+0.0%) |
| 23 | Arcane | Undead | 832.2 | Undead / Gnome 831.6 | Gnome (831.6) | 831.0 | +0.6 | 832.2 (+0.0%) |
| 24 | Destruction Fire | Undead | 823.9 | Undead / Human 817.3 | Undead (823.9) | 823.6 | +0.3 | 823.9 (+0.0%) |
| 25 | Rogue Mutilate | Undead | 817.0 | Undead / Gnome 813.6 | Undead (817.0) | 817.2 | -0.2 | 817.0 (+0.0%) |
| 26 | Rogue Subtlety | Night Elf | 795.2 | Undead 792.3 / Night Elf | Night Elf (795.2) | 794.9 | +0.3 | 795.2 (+0.0%) |
| 27 | Frost | High Order | 724.9 | Undead 723.6 / High Order | High Order (724.9) | 724.2 | +0.7 | 724.9 (+0.0%) |
| 28 | Smite | Undead | 678.9 | Undead / Human 663.4 | Undead (678.9) | 678.6 | +0.3 | 678.9 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 786.9 | 780.0 (at Night Elf 779.8) | 786.9 |
| hunter__beast-mastery-tallstrider | Orc | 959.5 | 959.1 (at Orc 959.5) | 940.1 |
| hunter__beast-mastery-wolf | Orc | 971.9 | 972.4 (at Orc 971.9) | 952.0 |
| hunter__marksmanship-tallstrider | Night Elf | 1022.0 | 1018.7 (at Orc 1018.8) | 1001.4 |
| hunter__marksmanship-wolf | Night Elf | 1028.6 | 1025.7 (at Orc 1025.7) | 1008.2 |
| hunter__survival-tallstrider | Orc | 909.3 | 908.5 (at Orc 909.3) | 909.3 |
| hunter__survival-wolf | Orc | 917.7 | 917.8 (at Orc 917.7) | 917.7 |
| paladin__level_60_shock_ret | Undead | 887.9 | 887.6 (at Undead 887.9) | 887.9 |
| paladin__level_60_sub_holy | Dwarf | 924.2 | 922.3 (at Undead 921.5) | 924.2 |
| priest__shadow-holy | Undead | 803.9 | 803.5 (at Undead 803.9) | 803.9 |
| shaman__elemental-level60-mana-tide | Windshaper | 837.0 | 836.9 (at Windshaper 837.0) | 837.0 |
| shaman__enhancement-imp-gw | Orc | 939.7 | 940.8 (at Orc 939.7) | 939.7 |
| shaman__enhancement-mana-tide | Orc | 856.7 | 856.8 (at Orc 856.7) | 856.7 |
| shaman__enhancement-water-shield | Orc | 899.2 | 899.5 (at Orc 899.2) | 899.2 |
| warlock__affliction_shadow_bolt | Undead | 817.2 | 814.8 (at Orc 812.7) | 817.2 |

Top over bottom: 1.61x

- What moved: only Beast Mastery (+19.8), Marksmanship (+21.6, +23.9 at Orc) and Lone Wolf (+25.8), and the four BM / MM pet variants (+19 to +21), all from the hunter re-rank alone (no sim code change since the baseline). Survival's list wasn't re-ranked and didn't move. The 4f9d0c887 re-sim brings every published number within 1.1 of the shared 20k run (68 of 68, 22 moved 0.5 to 1.1), so the published ranking now matches master.
- New (fairness-20261203-1, high): the post-batch Phase 0 re-rank reached only Enhancement and three hunter lists, worth +20 to +26 to the hunters; Survival and the other 22 DPS lists are on pre-batch sims, and the specs the batch moved most (Arms, rogues, Balance, Ret, Demonology, Feral, Affliction, Shadow) are among them.
- Resolved: fairness-20261201-1 (Revelation re-sim: Shadow, Arcane, Affliction now within 0.5 of published). Still open: Warblade on Arms / Ret (20261202-1, still worn by 8 requests), Mighty Intellect on Affliction (20261201-2), filler explosives (20261125-2), race picks for MM (Night Elf +2.3, variants +2.9 / +3.2), Demonology (Undead +4.4), Fire, Balance Wrath.

</details>

<details><summary>Previous §1 (1a6cd9c6e, 2026-12-02)</summary>


### 1 (superseded 2026-12-03, a80418a23) Cross-spec table (master 1a6cd9c6e: the Dec 1-2 fix batch, report not re-simmed; client 1.60.1.71139; pass 70, 2026-12-02)

Full pass: 5k race sweep (seed 1, every race, report requests with only the race changed) on the 1a6cd9c6e CLI. "Report's published" is meta `published.dps`. "Before" is the 2af970d74 sweep at the best race. This sweep is the new baseline.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (2af970d74) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | High Order | 1064.3 | Windshaper 1061.7 / High Order | Night Elf (1063.9) | 1135.5 | -71.6 | 1136.2 (-6.3%) |
| 2 | Feral | Night Elf | 1040.2 | Windshaper 1024.3 / Night Elf | Night Elf (1040.2) | 1054.0 | -13.8 | 1058.6 (-1.7%) |
| 3 | Marksmanship | High Order | 1033.4 | Windshaper 1030.3 / High Order | Orc (1028.8) | 1082.8 | -54.0 | 1087.5 (-5.0%) |
| 4 | Beast Mastery | Orc | 998.6 | Orc / Night Elf 996.7 | Orc (998.6) | 1038.2 | -39.6 | 1038.3 (-3.8%) |
| 5 | Fury (two-hand) | Orc | 991.1 | Orc / Night Elf 984.9 | Orc (991.1) | 991.3 | -0.2 | 994.8 (-0.4%) |
| 6 | Fury (dual wield) | Undead | 976.7 | Undead / High Order 976.5 | Orc (976.5) | 986.5 | -10.0 | 987.5 (-1.1%) |
| 7 | Retribution | Undead | 955.1 | Undead / Human 949.9 | Undead (955.1) | 932.4 | +22.7 | 932.7 (+2.4%) |
| 8 | Enhancement | Orc | 946.0 | Orc / Dwarf 940.0 | Orc (946.0) | 972.3 | -26.3 | 966.3 (-2.1%) |
| 9 | Survival | Orc | 942.0 | Orc / High Order 939.9 | Orc (942.0) | 950.0 | -8.0 | 950.5 (-0.9%) |
| 10 | Arms | Orc | 936.2 | Orc / Night Elf 933.1 | Orc (936.2) | 1010.5 | -74.3 | 1010.6 (-7.4%) |
| 11 | Affliction | Undead | 930.7 | Undead / Human 928.5 | Undead (930.7) | 945.1 | -14.4 | 962.9 (-3.3%) |
| 12 | Fire | Gnome | 918.4 | Undead 915.9 / Gnome | Human (917.2) | 917.0 | +0.2 | 918.9 (-0.1%) |
| 13 | Demonology | Undead | 895.7 | Undead / Human 890.0 | Orc (891.3) | 867.1 | +24.2 | 882.1 (+1.5%) |
| 14 | Rogue Seal Fate Swords | Undead | 875.7 | Undead / Night Elf 873.0 | Undead (875.7) | 848.4 | +27.4 | 849.3 (+3.1%) |
| 15 | Destruction | Undead | 870.0 | Undead / Human 865.7 | Orc (868.4) | 866.1 | +2.3 | 870.9 (-0.1%) |
| 16 | Frostfire | Human | 862.6 | Undead 857.7 / Human | Human (862.6) | 862.1 | +0.5 | 862.8 (-0.0%) |
| 17 | Rogue Combat Swords | Undead | 858.0 | Undead / High Order 854.2 | Undead (858.0) | 840.4 | +17.6 | 841.3 (+2.0%) |
| 18 | Elemental | Windshaper | 850.3 | Windshaper / Dwarf 841.8 | Windshaper (850.3) | 857.6 | -7.3 | 857.0 (-0.8%) |
| 19 | Rogue Seal Fate Daggers | Undead | 847.0 | Undead / Night Elf 842.8 | Undead (847.0) | 820.0 | +27.0 | 820.3 (+3.3%) |
| 20 | Rogue Combat Daggers | Undead | 845.8 | Undead / Gnome 843.4 | Undead (845.8) | 829.2 | +16.6 | 829.8 (+1.9%) |
| 21 | Shadow | Undead | 845.2 | Undead / Human 841.1 | Undead (845.2) | 861.7 | -16.5 | 861.8 (-1.9%) |
| 22 | Balance | Night Elf | 837.5 | Windshaper 832.1 / Night Elf | Night Elf (837.5) | 795.5 | +42.0 | 801.9 (+4.4%) |
| 23 | Arcane | Undead | 832.2 | Undead / Gnome 831.6 | Gnome (831.6) | 834.0 | -2.4 | 836.2 (-0.5%) |
| 24 | Destruction Fire | Undead | 823.9 | Undead / Human 817.3 | Undead (823.9) | 824.4 | -0.5 | 826.0 (-0.3%) |
| 25 | Rogue Mutilate | Undead | 817.0 | Undead / Gnome 813.6 | Undead (817.0) | 787.1 | +29.9 | 787.1 (+3.8%) |
| 26 | Rogue Subtlety | Night Elf | 795.2 | Undead 792.3 / Night Elf | Night Elf (795.2) | 787.3 | +7.9 | 787.5 (+1.0%) |
| 27 | Frost | High Order | 724.9 | Undead 723.6 / High Order | High Order (724.9) | 724.8 | +0.1 | 725.4 (-0.1%) |
| 28 | Smite | Undead | 678.9 | Undead / Human 663.4 | Undead (678.9) | 678.6 | +0.3 | 679.5 (-0.1%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 786.9 | 711.8 (at Night Elf 779.8) | 718.9 |
| hunter__beast-mastery-tallstrider | High Order | 940.1 | 986.6 (at Orc 938.8) | 987.0 |
| hunter__beast-mastery-wolf | High Order | 952.0 | 1000.0 (at Orc 951.7) | 1000.5 |
| hunter__marksmanship-tallstrider | High Order | 1001.4 | 1053.9 (at Orc 994.9) | 1059.5 |
| hunter__marksmanship-wolf | High Order | 1008.2 | 1061.4 (at Orc 1001.5) | 1067.5 |
| hunter__survival-tallstrider | Orc | 909.3 | 918.4 (at Orc 909.3) | 919.0 |
| hunter__survival-wolf | Orc | 917.7 | 927.6 (at Orc 917.7) | 928.1 |
| paladin__level_60_shock_ret | Undead | 887.9 | 900.9 (at Undead 887.9) | 902.0 |
| paladin__level_60_sub_holy | Dwarf | 924.2 | 904.8 (at Undead 921.5) | 908.1 |
| priest__shadow-holy | Undead | 803.9 | 819.3 (at Undead 803.9) | 819.9 |
| shaman__elemental-level60-mana-tide | Windshaper | 837.0 | 845.8 (at Windshaper 837.0) | 845.7 |
| shaman__enhancement-imp-gw | Orc | 939.7 | 965.9 (at Orc 939.7) | 960.2 |
| shaman__enhancement-mana-tide | Orc | 856.7 | 881.0 (at Orc 856.7) | 876.7 |
| shaman__enhancement-water-shield | Orc | 899.2 | 924.0 (at Orc 899.2) | 918.4 |
| warlock__affliction_shadow_bolt | Undead | 817.2 | 811.2 (at Orc 812.7) | 823.6 |

Top over bottom: 1.57x

- What moved: 61 of 68 builds, all traced per commit by results-20261202-1 (Warblade proc fix 4ded70d27 Arms -74; hunter ranged haste and one elixir per stat, hunters -4 to -6%; Balance rework +42; Shank / Deadly Poison rogues +17 to +30; Seal of Command WF roll Ret +23; Decimation Demonology +24; Windfury Weapon off the totem Enhancement -26; Revelation hotfix Shadow -16.6). Specs whose code didn't change moved 0.5 or less, so no leak. The published ranking is stale until the re-sim (Arms 5th -> 10th, Ret 11th -> 7th, Shadow 16th -> 21st).
- New (fairness-20261202-1, high): Destiny now beats Warblade of Caer Darrow by 38 on Arms (would be 7th), 47 on Arms dragonkin, 23 on Shock Ret, 25 on Sub Holy vs Undead; every Phase 0 list but Enhancement predates the Dec 1-2 proc fixes.
- Resolved: fairness-20261126-2 (Arcane and Fury DW race gaps now noise). Still open: Revelation re-sim and Affliction enchant (20261201-1/-2), filler explosives (20261125-2), race picks for Demonology, MM, Fire, Balance Wrath.
</details>


<details><summary>Previous §1 (2af970d74, 2026-11-26)</summary>

Cross-spec table (master 2af970d74: Phase 0 prices round 2, every class's over-the-gold-line picks out and trinkets, weapons and ranged re-ranked; rogue lists re-ranked on the current sim; report re-sim and published DPS refresh (aeaae077c, db7482a0f, 31d2f59e8); client 1.60.1.71139; pass 63, 2026-11-26)

Re-checked at 9c69e1c64 (pass 69, findings): the Revelation hotfix of 2026-11-25 (9c69e1c64: a channel's first tick spends the charge, area spells roll once per wave) cuts the channel casters that wear it, not yet republished (fairness-20261201-1): Shadow 861.7 -> 845.1 (16th -> 18th), Shadow/Holy 819.3 -> 803.8, Arcane 834.0 -> 826.0 (20th -> 21st), Affliction 945.1 -> 940.4. Every other build within 1.6 of published. On the new sim Mighty Intellect beats Revelation on Affliction by 2.2 (fairness-20261201-2). Table below not re-swept; baseline stays 2af970d74.

Re-checked at 313069ce, branch phase0-regear (pass 67, quiet): the 29 requests now wear their current Phase 0 gear sets and are re-published; Affliction 962.5 -> 945.1, Demonology 873.9 -> 867.1, Balance 801.7 -> 795.5, Feral 1057.5 -> 1054.0, Fury 2H 994.2 -> 991.3, Elemental 855.7 -> 857.6, Enhancement 966.0 -> 972.3, Destruction and Smite within 0.2 (fairness-20261127-1 resolved). Affliction drops from 9th to 11th. Ret keeps Chained Essence and Blackhand's Breadth: under standards 43's two-part score Maelstrom loses 1.1, though it gains 2.5 to 4.1 in the 180 s report fight, because a use counts double on 90 s (fairness-20261126-4 resolved). The table below predates the re-gear for those 29 builds.

Re-checked at 5ab589d85 (pass 66, findings): Talisman of Ascendance now loses a charge to every APL spell (413f06cb0); the warlock wearers drop 1.2 to 5.6 (builds.json re-simmed in bc5f5d61c, metas not: results-20261127-1), Balance and Elemental move 0.1 or less, nothing else moves. On the current gear sets the gap of fairness-20261127-1 narrows: Affliction -17.2 (unchanged), duty-curse -12.4, Shadow Bolt -8.0, Demonology -6.6, Destruction +0.2. No new sweep; this table stands.

Re-checked at 34994816e (pass 65, findings): the Armaments of Battle rewards are out and nine DPS gear sets changed (plus Enhancement to Maelstrom after the Chained Essence crit fix), but no report request followed. On the current gear sets Affliction loses 17.2 (below Survival), Demonology 9.6 (below Destruction), Balance 5.7, Feral 3.3, Fury 2H 2.8, Enhancement gains 6.1 (fairness-20261127-1). The table below still matches the requests as committed.

Re-checked at f9fa79917 (pass 64, quiet): the range is tank and healer Phase 0 work, the Bear Lacerate fix and Water Shield's Totem of Sustaining globe; no DPS build moves (the loop's 20k run is within 1.4 of published), so this table stands.

Full pass: 5k race sweep (seed 1, every race, report requests with only the race changed) on the 2af970d74 CLI. "Report's published" is meta `published.dps`. "Before" is the ab3fff700 sweep at the best race. This sweep is the new baseline.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (ab3fff700) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1136.2 | Windshaper 1132.1 / Night Elf | Night Elf (1136.2) | 1135.5 | +0.7 | 1140.5 (-0.4%) |
| 2 | Marksmanship | High Order | 1087.5 | Windshaper 1084.5 / High Order | Orc (1082.4) | 1082.8 | -0.3 | 1087.5 (+0.0%) |
| 3 | Feral | Night Elf | 1058.6 | Windshaper 1043.1 / Night Elf | Night Elf (1058.6) | 1058.9 | -0.3 | 1060.5 (-0.2%) |
| 4 | Beast Mastery | Orc | 1038.3 | Orc / Night Elf 1037.0 | Orc (1038.3) | 1038.2 | +0.0 | 1038.3 (+0.0%) |
| 5 | Arms | Orc | 1010.6 | Orc / Night Elf 1007.5 | Orc (1010.6) | 1010.5 | +0.1 | 1012.9 (-0.2%) |
| 6 | Fury (two-hand) | Orc | 994.8 | Orc / Night Elf 987.2 | Orc (994.8) | 994.2 | +0.6 | 994.8 (+0.0%) |
| 7 | Fury (dual wield) | Undead | 987.5 | Undead / Night Elf 986.3 | Orc (986.3) | 986.5 | -0.2 | 994.6 (-0.7%) |
| 8 | Enhancement | Orc | 966.3 | Orc / Dwarf 961.3 | Orc (966.3) | 967.0 | -0.7 | 971.4 (-0.5%) |
| 9 | Affliction | Undead | 962.9 | Undead / Human 955.9 | Undead (962.9) | 962.5 | +0.4 | 962.9 (+0.0%) |
| 10 | Survival | Orc | 950.5 | Orc / High Order 948.5 | Orc (950.5) | 950.0 | +0.5 | 963.5 (-1.3%) |
| 11 | Retribution | Undead | 932.7 | Undead / Human 930.6 | Undead (932.7) | 932.4 | +0.3 | 931.1 (+0.2%) |
| 12 | Fire | Gnome | 918.9 | Undead 916.5 / Gnome | Human (917.8) | 917.0 | +0.8 | 918.9 (+0.0%) |
| 13 | Demonology | Undead | 882.1 | Undead / Human 877.5 | Orc (877.9) | 877.0 | +0.9 | 882.1 (+0.0%) |
| 14 | Destruction | Undead | 870.9 | Undead / Human 867.3 | Orc (869.2) | 868.0 | +1.2 | 870.9 (+0.0%) |
| 15 | Frostfire | Human | 862.8 | Undead 858.1 / Human | Human (862.8) | 862.1 | +0.6 | 862.8 (+0.0%) |
| 16 | Shadow | Undead | 861.8 | Undead / Human 854.8 | Undead (861.8) | 861.7 | +0.1 | 861.8 (+0.0%) |
| 17 | Elemental | Windshaper | 857.0 | Windshaper / Dwarf 853.9 | Windshaper (857.0) | 856.7 | +0.3 | 857.0 (+0.0%) |
| 18 | Rogue Seal Fate Swords | Undead | 849.3 | Undead / Night Elf 845.0 | Undead (849.3) | 848.4 | +0.9 | 849.0 (+0.0%) |
| 19 | Rogue Combat Swords | Undead | 841.3 | Undead / High Order 836.0 | Undead (841.3) | 840.4 | +0.9 | 841.3 (+0.0%) |
| 20 | Arcane | Undead | 836.2 | Undead / Gnome 834.3 | Gnome (834.3) | 834.0 | +0.2 | 836.2 (+0.0%) |
| 21 | Rogue Combat Daggers | Undead | 829.8 | Undead / Gnome 828.4 | Undead (829.8) | 829.2 | +0.6 | 829.1 (+0.1%) |
| 22 | Destruction Fire | Undead | 826.0 | Undead / Human 818.2 | Undead (826.0) | 825.5 | +0.5 | 826.0 (+0.0%) |
| 23 | Rogue Seal Fate Daggers | Undead | 820.3 | Undead / High Order 815.5 | Undead (820.3) | 820.0 | +0.3 | 818.3 (+0.2%) |
| 24 | Balance | Night Elf | 801.9 | Windshaper 797.8 / Night Elf | Night Elf (801.9) | 801.7 | +0.2 | 802.4 (-0.1%) |
| 25 | Rogue Subtlety | Night Elf | 787.5 | Undead 785.4 / Night Elf | Night Elf (787.5) | 787.3 | +0.2 | 786.8 (+0.1%) |
| 26 | Rogue Mutilate | Undead | 787.1 | Undead / Gnome 783.8 | Undead (787.1) | 787.1 | -0.0 | 784.5 (+0.3%) |
| 27 | Frost | High Order | 725.4 | Undead 724.2 / High Order | High Order (725.4) | 724.8 | +0.6 | 725.4 (+0.0%) |
| 28 | Smite | Undead | 679.5 | Undead / Human 663.9 | Undead (679.5) | 679.0 | +0.5 | 679.5 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 718.9 | 714.3 (at Night Elf 714.9) | 718.3 |
| hunter__beast-mastery-tallstrider | Night Elf | 987.0 | 986.6 (at Orc 986.7) | 987.0 |
| hunter__beast-mastery-wolf | Night Elf | 1000.5 | 1000.0 (at Orc 1000.2) | 1000.5 |
| hunter__marksmanship-tallstrider | High Order | 1059.5 | 1053.9 (at Orc 1052.9) | 1059.5 |
| hunter__marksmanship-wolf | High Order | 1067.5 | 1061.4 (at Orc 1060.9) | 1067.5 |
| hunter__survival-tallstrider | Orc | 919.0 | 918.4 (at Orc 919.0) | 931.3 |
| hunter__survival-wolf | Orc | 928.1 | 927.6 (at Orc 928.1) | 940.8 |
| paladin__level_60_shock_ret | Dwarf | 902.0 | 900.9 (at Undead 900.9) | 904.8 |
| paladin__level_60_sub_holy | Dwarf | 908.1 | 904.8 (at Undead 905.2) | 905.2 |
| priest__shadow-holy | Undead | 819.9 | 819.3 (at Undead 819.9) | 819.9 |
| shaman__elemental-level60-mana-tide | Windshaper | 845.7 | 844.8 (at Windshaper 845.7) | 845.7 |
| shaman__enhancement-imp-gw | Orc | 960.2 | 960.4 (at Orc 960.2) | 965.4 |
| shaman__enhancement-mana-tide | Orc | 876.7 | 876.0 (at Orc 876.7) | 880.6 |
| shaman__enhancement-water-shield | Orc | 918.4 | 918.6 (at Orc 918.4) | 922.8 |
| warlock__affliction_shadow_bolt | Undead | 823.6 | 820.5 (at Orc 819.9) | 823.6 |

Top over bottom: 1.67x

- Pass 63 (2af970d74). Every move is a build's own request: Survival -13.0 (-1.3%, 13592ab69), Fury DW -7.1 (ef9dbff7a), Enhancement -5.1 (518f23165), Lone Wolf -4.3 (13592ab69), Arms -2.3 (dac79e5f6), Feral -1.9 (f4e2b6e46), Ret +1.6 (Destiny, 518f23165), rogues +0.7 to +2.6 (rogue re-rank). No leak. Survival falls to 10th behind Affliction.
- Published against current: every build within 1.2 (31d2f59e8); the earlier lags are gone.
- New (fairness-20261126-4, medium): Ret leaves out Darkmoon Card: Maelstrom as doubtful, against standards 42 and unlike Arms, Feral, Fury DW and Seal Fate Swords; +3.8 on Ret, +2.5 on Sub Holy (paired 20k).
- Resolved: fairness-20261126-1 (rogue lists now on 6a5cacef8). The Shahram leak (fairness-20261126-3) no longer reaches any report request. Still open: explosives (fairness-20261125-2) and the race picks (Demonology, MM, Arcane, Fire, Balance).

</details>

<details><summary>Previous §1 (ab3fff700, 2026-11-26)</summary>

### 1 (superseded 2026-11-26, ab3fff700) Cross-spec table (master ab3fff700: Phase 0 re-rank of the warrior (Arms, Fury DW) and hunter (MM, LW, BM, Survival) weapons and trinkets, warrior leveling-mode work in sim/core and sim/warrior; client 1.60.1.71139; pass 62, 2026-11-26)

Full pass: 5k race sweep (seed 1, every race, report requests with only the race changed) on the ab3fff700 CLI. "Report's published" is meta `published.dps`. "Before" is the bfbee78fc sweep at the best race. This sweep is the new baseline.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (bfbee78fc) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | High Order | 1140.5 | Windshaper 1137.8 / High Order | Night Elf (1140.2) | 1140.1 | +0.1 | 1140.5 (+0.0%) |
| 2 | Marksmanship | High Order | 1087.5 | Windshaper 1084.5 / High Order | Orc (1082.4) | 1082.6 | -0.2 | 1087.5 (+0.0%) |
| 3 | Feral | Night Elf | 1060.5 | Windshaper 1044.8 / Night Elf | Night Elf (1060.5) | 1060.3 | +0.2 | 1060.5 (+0.0%) |
| 4 | Beast Mastery | Orc | 1038.3 | Orc / Night Elf 1037.0 | Orc (1038.3) | 1038.5 | -0.2 | 1038.3 (+0.0%) |
| 5 | Arms | Orc | 1012.9 | Orc / Night Elf 1010.2 | Orc (1012.9) | 1012.1 | +0.8 | 1010.6 (+0.2%) |
| 6 | Fury (two-hand) | Orc | 994.8 | Orc / Night Elf 987.2 | Orc (994.8) | 994.4 | +0.4 | 994.8 (+0.0%) |
| 7 | Fury (dual wield) | Undead | 994.6 | Undead / Night Elf 993.2 | Orc (993.9) | 992.3 | +1.6 | 986.2 (+0.9%) |
| 8 | Enhancement | Orc | 971.4 | Orc / Dwarf 965.6 | Orc (971.4) | 969.1 | +2.3 | 971.4 (+0.0%) |
| 9 | Survival | Orc | 963.5 | Orc / High Order 961.7 | Orc (963.5) | 963.2 | +0.3 | 950.5 (+1.4%) |
| 10 | Affliction | Undead | 962.9 | Undead / Human 955.9 | Undead (962.9) | 959.5 | +3.4 | 962.9 (+0.0%) |
| 11 | Retribution | Undead | 931.1 | Undead / Human 928.2 | Undead (931.1) | 923.6 | +7.5 | 930.0 (+0.1%) |
| 12 | Fire | Gnome | 918.9 | Undead 916.5 / Gnome | Human (917.8) | 917.9 | -0.1 | 918.9 (+0.0%) |
| 13 | Demonology | Undead | 882.1 | Undead / Human 877.5 | Orc (877.9) | 877.6 | +0.3 | 882.1 (+0.0%) |
| 14 | Destruction | Undead | 870.9 | Undead / Human 867.3 | Orc (869.2) | 868.4 | +0.8 | 870.9 (+0.0%) |
| 15 | Frostfire | Human | 862.8 | Undead 858.1 / Human | Human (862.8) | 862.6 | +0.2 | 862.8 (+0.0%) |
| 16 | Shadow | Undead | 861.8 | Undead / Human 854.8 | Undead (861.8) | 861.8 | -0.0 | 861.8 (+0.0%) |
| 17 | Elemental | Windshaper | 857.0 | Windshaper / Dwarf 853.9 | Windshaper (857.0) | 853.1 | +3.9 | 857.0 (+0.0%) |
| 18 | Rogue Seal Fate Swords | Undead | 849.0 | Undead / Night Elf 845.8 | Undead (849.0) | 848.8 | +0.2 | 849.0 (+0.0%) |
| 19 | Rogue Combat Swords | Undead | 841.3 | Undead / High Order 836.0 | Undead (841.3) | 841.0 | +0.3 | 841.3 (+0.0%) |
| 20 | Arcane | Undead | 836.2 | Undead / Gnome 834.3 | Gnome (834.3) | 834.0 | +0.2 | 836.2 (+0.0%) |
| 21 | Rogue Combat Daggers | Undead | 829.1 | Undead / Gnome 826.3 | Undead (829.1) | 828.8 | +0.3 | 829.1 (+0.0%) |
| 22 | Destruction Fire | Undead | 826.0 | Undead / Human 818.2 | Undead (826.0) | 829.2 | -3.2 | 826.0 (+0.0%) |
| 23 | Rogue Seal Fate Daggers | Undead | 818.3 | Undead / Gnome 813.7 | Undead (818.3) | 818.5 | -0.2 | 818.3 (+0.0%) |
| 24 | Balance | Night Elf | 802.4 | Windshaper 797.5 / Night Elf | Night Elf (802.4) | 802.1 | +0.3 | 802.4 (+0.0%) |
| 25 | Rogue Subtlety | Night Elf | 786.8 | Undead 785.2 / Night Elf | Night Elf (786.8) | 786.5 | +0.3 | 786.8 (+0.0%) |
| 26 | Rogue Mutilate | Undead | 784.5 | Undead / Gnome 781.9 | Undead (784.5) | 785.1 | -0.6 | 784.5 (+0.0%) |
| 27 | Frost | High Order | 725.4 | Undead 724.2 / High Order | High Order (725.4) | 725.4 | -0.0 | 725.4 (+0.0%) |
| 28 | Smite | Undead | 679.5 | Undead / Human 663.9 | Undead (679.5) | 679.1 | +0.4 | 679.5 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 718.3 | 713.6 (at Night Elf 714.2) | 718.3 |
| hunter__beast-mastery-tallstrider | Night Elf | 987.0 | 986.5 (at Orc 986.7) | 987.0 |
| hunter__beast-mastery-wolf | Night Elf | 1000.5 | 1000.2 (at Orc 1000.2) | 1000.5 |
| hunter__marksmanship-tallstrider | High Order | 1059.5 | 1053.7 (at Orc 1052.9) | 1059.5 |
| hunter__marksmanship-wolf | High Order | 1067.5 | 1061.4 (at Orc 1060.9) | 1067.5 |
| hunter__survival-tallstrider | High Order | 931.3 | 931.6 (at Orc 930.8) | 919.0 |
| hunter__survival-wolf | Orc | 940.8 | 941.2 (at Orc 940.8) | 928.1 |
| paladin__level_60_shock_ret | Dwarf | 904.8 | 901.0 (at Undead 904.5) | 904.8 |
| paladin__level_60_sub_holy | Dwarf | 905.2 | 896.0 (at Undead 903.9) | 903.9 |
| priest__shadow-holy | Undead | 819.9 | 819.6 (at Undead 819.9) | 819.9 |
| shaman__elemental-level60-mana-tide | Windshaper | 845.7 | 841.7 (at Windshaper 845.7) | 845.7 |
| shaman__enhancement-imp-gw | Orc | 965.4 | 960.2 (at Orc 965.4) | 965.4 |
| shaman__enhancement-mana-tide | Orc | 880.6 | 877.1 (at Orc 880.6) | 880.6 |
| shaman__enhancement-water-shield | Orc | 922.8 | 919.1 (at Orc 922.8) | 922.8 |
| warlock__affliction_shadow_bolt | Undead | 823.6 | 793.6 (at Orc 819.9) | 823.6 |

Top over bottom: 1.68x

- Pass 62 (ab3fff700). Moved with their own requests: Survival +13.0 (+1.4%; variants +12.3 / +12.7, 02c06a709 / 7fb108796 / 9c1cf0b4d new trinkets), Fury DW +8.4 (+0.9%, f79e810e1 Thrash Blade and Heart of Wyrmthalak), Arms +2.3 (7a3b753cb / bb218ef46). The warrior and core leveling code moves no Level 60 warrior build (paired 20k, 26ecec3f1 vs ab3fff700 binaries: 0.00 on Fury, Arms, Fury 2H, Arms sunder duty).
- Leak (fairness-20261126-3, new, low): Ret and Sub Holy +1.2 with no paladin change. 8f5b59325 made a stunned target unable to dodge, parry or block, and Blackblade of Shahram's Might of Shahram stuns the stun-immune boss (no StunImmune check). Seven Blackblade paladin builds gain about 1.2; Shock Ret (other weapon) 0.
- Gear lists (fairness-20261126-1): the warrior and Survival lists are now on 34fe148a5; the six rogue lists are still on pre-batch sims.
- Explosives (fairness-20261125-2): Fury, four rogues and Ret still take no filler explosive. Race: unchanged (Demonology Undead +4.2 at 5k, MM High Order +5.1, Arcane Undead +1.9, Destruction +1.7, Fire Gnome +1.1, Fury DW Undead now +0.7, Balance Wrath High Order +4.1).
- Published against current (results-20261104-2): Ret +7.5, Affliction +3.4, Elemental +3.9, Enhancement +2.3, Destruction Fire -3.2, Affliction Shadow Bolt +26 still lag; the re-ranked warriors and hunters match (<=1.6).

</details>

<details><summary>Previous §1 (bfbee78fc, 2026-11-26)</summary>

### 1 (superseded 2026-11-26, ab3fff700) Cross-spec table (master bfbee78fc: Phase 0 gold-line re-rank of every DPS list and request (price round 76aa3f5e4..8e536aa0d), Survival and Enhancement on Goblin Land Mine, report re-sim 94d6cd2e4 before the last re-ranks; no sim/ code change; client 1.60.1.71139; pass 61, 2026-11-26)

Full pass: 5k race sweep (seed 1, every race, report requests with only the race changed) on the bfbee78fc CLI. "Report's published" is meta `published.dps` (re-sim 94d6cd2e4). "Before" is the 85691655a sweep at the best race. This sweep is the new baseline.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (85691655a) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | High Order | 1140.5 | Windshaper 1137.8 / High Order | Night Elf (1140.2) | 1140.1 | +0.1 | 1152.3 (-1.0%) |
| 2 | Marksmanship | High Order | 1087.5 | Windshaper 1084.5 / High Order | Orc (1082.4) | 1082.6 | -0.2 | 1100.9 (-1.2%) |
| 3 | Feral | Night Elf | 1060.5 | Windshaper 1044.8 / Night Elf | Night Elf (1060.5) | 1060.3 | +0.2 | 1053.8 (+0.6%) |
| 4 | Beast Mastery | Orc | 1038.3 | Orc / Night Elf 1037.0 | Orc (1038.3) | 1038.5 | -0.2 | 1044.4 (-0.6%) |
| 5 | Arms | Orc | 1010.6 | Orc / Night Elf 1007.5 | Orc (1010.6) | 1011.1 | -0.5 | 1013.6 (-0.3%) |
| 6 | Fury (two-hand) | Orc | 994.8 | Orc / Night Elf 987.2 | Orc (994.8) | 994.4 | +0.4 | 1001.4 (-0.7%) |
| 7 | Fury (dual wield) | Undead | 986.2 | Undead / High Order 984.4 | Orc (984.2) | 983.6 | +0.6 | 1002.2 (-1.6%) |
| 8 | Enhancement | Orc | 971.4 | Orc / Dwarf 965.6 | Orc (971.4) | 969.1 | +2.3 | 962.9 (+0.9%) |
| 9 | Affliction | Undead | 962.9 | Undead / Human 955.9 | Undead (962.9) | 959.5 | +3.4 | 960.4 (+0.3%) |
| 10 | Survival | Orc | 950.5 | Orc / High Order 948.5 | Orc (950.5) | 950.4 | +0.1 | 949.3 (+0.1%) |
| 11 | Retribution | Undead | 930.0 | Undead / Human 927.1 | Undead (930.0) | 923.6 | +6.4 | 937.8 (-0.8%) |
| 12 | Fire | Gnome | 918.9 | Undead 916.5 / Gnome | Human (917.8) | 917.9 | -0.1 | 919.8 (-0.1%) |
| 13 | Demonology | Undead | 882.1 | Undead / Human 877.5 | Orc (877.9) | 877.6 | +0.3 | 891.1 (-1.0%) |
| 14 | Destruction | Undead | 870.9 | Undead / Human 867.3 | Orc (869.2) | 868.4 | +0.8 | 871.7 (-0.1%) |
| 15 | Frostfire | Human | 862.8 | Undead 858.1 / Human | Human (862.8) | 862.6 | +0.2 | 862.0 (+0.1%) |
| 16 | Shadow | Undead | 861.8 | Undead / Human 854.8 | Undead (861.8) | 861.8 | -0.0 | 869.3 (-0.9%) |
| 17 | Elemental | Windshaper | 857.0 | Windshaper / Dwarf 853.9 | Windshaper (857.0) | 853.1 | +3.9 | 867.4 (-1.2%) |
| 18 | Rogue Seal Fate Swords | Undead | 849.0 | Undead / Night Elf 845.8 | Undead (849.0) | 848.8 | +0.2 | 847.2 (+0.2%) |
| 19 | Rogue Combat Swords | Undead | 841.3 | Undead / High Order 836.0 | Undead (841.3) | 841.0 | +0.3 | 833.4 (+0.9%) |
| 20 | Arcane | Undead | 836.2 | Undead / Gnome 834.3 | Gnome (834.3) | 834.0 | +0.2 | 832.4 (+0.5%) |
| 21 | Rogue Combat Daggers | Undead | 829.1 | Undead / Gnome 826.3 | Undead (829.1) | 828.8 | +0.3 | 840.1 (-1.3%) |
| 22 | Destruction Fire | Undead | 826.0 | Undead / Human 818.2 | Undead (826.0) | 829.2 | -3.2 | 831.6 (-0.7%) |
| 23 | Rogue Seal Fate Daggers | Undead | 818.3 | Undead / Gnome 813.7 | Undead (818.3) | 818.5 | -0.2 | 831.3 (-1.6%) |
| 24 | Balance | Night Elf | 802.4 | Windshaper 797.5 / Night Elf | Night Elf (802.4) | 802.1 | +0.3 | 816.1 (-1.7%) |
| 25 | Rogue Subtlety | Night Elf | 786.8 | Undead 785.2 / Night Elf | Night Elf (786.8) | 786.5 | +0.3 | 798.4 (-1.5%) |
| 26 | Rogue Mutilate | Undead | 784.5 | Undead / Gnome 781.9 | Undead (784.5) | 785.1 | -0.6 | 795.0 (-1.3%) |
| 27 | Frost | High Order | 725.4 | Undead 724.2 / High Order | High Order (725.4) | 725.4 | -0.0 | 727.6 (-0.3%) |
| 28 | Smite | Undead | 679.5 | Undead / Human 663.9 | Undead (679.5) | 679.1 | +0.4 | 692.8 (-1.9%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 718.3 | 713.6 (at Night Elf 714.2) | 735.3 |
| hunter__beast-mastery-tallstrider | Night Elf | 987.0 | 986.5 (at Orc 986.7) | 993.1 |
| hunter__beast-mastery-wolf | Night Elf | 1000.5 | 1000.2 (at Orc 1000.2) | 1006.1 |
| hunter__marksmanship-tallstrider | High Order | 1059.5 | 1053.7 (at Orc 1052.9) | 1073.9 |
| hunter__marksmanship-wolf | High Order | 1067.5 | 1061.4 (at Orc 1060.9) | 1081.8 |
| hunter__survival-tallstrider | Orc | 919.0 | 918.7 (at Orc 919.0) | 916.7 |
| hunter__survival-wolf | Orc | 928.1 | 927.8 (at Orc 928.1) | 927.2 |
| paladin__level_60_shock_ret | Dwarf | 904.8 | 901.0 (at Undead 904.5) | 912.3 |
| paladin__level_60_sub_holy | Dwarf | 903.9 | 896.0 (at Undead 902.6) | 913.5 |
| priest__shadow-holy | Undead | 819.9 | 819.6 (at Undead 819.9) | 827.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 845.7 | 841.7 (at Windshaper 845.7) | 854.7 |
| shaman__enhancement-imp-gw | Orc | 965.4 | 960.2 (at Orc 965.4) | 955.1 |
| shaman__enhancement-mana-tide | Orc | 880.6 | 877.1 (at Orc 880.6) | 873.0 |
| shaman__enhancement-water-shield | Orc | 922.8 | 919.1 (at Orc 922.8) | 914.7 |
| warlock__affliction_shadow_bolt | Undead | 823.6 | 793.6 (at Orc 819.9) | 797.0 |

Top over bottom: 1.68x

- Pass 61 (bfbee78fc). Every move is the Phase 0 re-rank: all 68 requests changed and no sim/, proto or database file did, so nothing leaked. Most specs dropped 0.3% to 1.9% (gold line), Enhancement +0.9%, Feral +0.6%, Combat Swords +0.9%.
- Published lags current on the builds re-ranked after the 94d6cd2e4 re-sim (results-20261104-2): Ret +6.4 (Sub Holy +6.6, Shock Ret +3.5), Elemental +3.9, Affliction +3.4, Enhancement +2.3 to +5.2, Destruction Fire -3.2, Affliction Shadow Bolt +26 (at Orc). No place in the ranking changes.
- Gear lists (fairness-20261126-1, new): the six rogue lists, the three warrior lists and Survival were searched on sims without 295206ddf / b663145ad / efeb06b95 / 22d2cf952; every other list on a sim equal to master.
- Explosives (fairness-20261125-2): Survival and Enhancement now carry Goblin Land Mine; still missing on Fury (+4.1 DW, +2.1 2H), Mutilate +6.8, Combat +6.1 / +6.5, Seal Fate Swords +6.5, Ret +6.5, Shock Ret +7.7 (paired 10k).
- Race: Demonology Undead +5.9 (fairness-20261125-3), Marksmanship High Order +5.1 (fairness-20261125-1), Arcane Undead +2.2 and Fury DW Undead +1.6 (fairness-20261126-2, new), Destruction Undead +1.9, Fire Gnome +1.1 (5k), Balance Wrath High Order +4.1 (fairness-20261118-1).

</details>

<details><summary>Previous §1 (85691655a, 2026-11-25)</summary>

### 1 (superseded 2026-11-26, bfbee78fc) Cross-spec table (master 85691655a: wowsims/forever evidence batches: pet white crit (60fde111f), Forever weapon PPMs and set procs (295206ddf), proc rules (b663145ad), resist constant and caster rules (efeb06b95), tank rules (2f42f4a44), six rulings incl. stun bombs missing bosses and explosives keeping the swing (22d2cf952); no re-sim yet; client 1.60.1.71091; pass 60, 2026-11-25)

Full pass: 5k race sweep (seed 1, every race, report requests with only the race changed) on the 85691655a CLI. "Report's published" is meta `published.dps` (last re-sim 226ada86b). "Before" is the 0404484fb sweep at the best race. This sweep is the new baseline.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (0404484fb) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1152.3 | Windshaper 1148.9 / Night Elf | Night Elf (1152.3) | 1174.0 | -21.7 | 1164.8 (-1.1%) |
| 2 | Marksmanship | High Order | 1100.9 | Windshaper 1098.4 / High Order | Orc (1095.9) | 1090.5 | +5.4 | 1088.8 (+1.1%) |
| 3 | Feral | Night Elf | 1053.8 | Windshaper 1037.6 / Night Elf | Night Elf (1053.8) | 1057.2 | -3.4 | 1057.9 (-0.4%) |
| 4 | Beast Mastery | Orc | 1044.4 | Orc / Night Elf 1042.9 | Orc (1044.4) | 1009.5 | +34.9 | 1002.7 (+4.2%) |
| 5 | Arms | Orc | 1013.6 | Orc / Night Elf 1010.9 | Orc (1013.6) | 1016.0 | -2.4 | 1019.3 (-0.6%) |
| 6 | Fury (dual wield) | Undead | 1002.2 | Undead / High Order 1002.1 | Orc (1000.8) | 1009.0 | -8.2 | 1015.2 (-1.3%) |
| 7 | Fury (two-hand) | Orc | 1001.4 | Orc / Night Elf 995.5 | Orc (1001.4) | 991.1 | +10.3 | 997.1 (+0.4%) |
| 8 | Enhancement | Orc | 962.9 | Orc / Dwarf 958.0 | Orc (962.9) | 990.7 | -27.8 | 964.0 (-0.1%) |
| 9 | Affliction | Undead | 960.4 | Undead / Human 960.0 | Undead (960.4) | 965.7 | -5.3 | 962.2 (-0.2%) |
| 10 | Survival | Orc | 949.3 | Orc / Night Elf 947.0 | Orc (949.3) | 927.2 | +22.1 | 919.6 (+3.2%) |
| 11 | Retribution | Undead | 937.8 | Undead / Human 936.0 | Undead (937.8) | 956.9 | -19.1 | 941.0 (-0.3%) |
| 12 | Fire | Gnome | 919.8 | Undead 918.0 / Gnome | Human (918.6) | 920.7 | -2.1 | 913.9 (+0.6%) |
| 13 | Demonology | Undead | 891.1 | Undead / Human 884.7 | Orc (885.4) | 894.2 | -8.8 | 885.8 (+0.6%) |
| 14 | Destruction | Undead | 871.7 | Undead / Human 868.1 | Orc (870.2) | 881.2 | -11.0 | 872.1 (-0.0%) |
| 15 | Shadow | Undead | 869.3 | Undead / Human 863.1 | Undead (869.3) | 857.5 | +11.8 | 856.0 (+1.6%) |
| 16 | Elemental | Windshaper | 867.4 | Windshaper / Dwarf 862.8 | Windshaper (867.4) | 858.7 | +8.7 | 853.2 (+1.7%) |
| 17 | Frostfire | Gnome | 862.0 | Undead 857.5 / Gnome | Human (860.4) | 873.1 | -12.7 | 861.3 (+0.1%) |
| 18 | Rogue Seal Fate Swords | Undead | 847.2 | Undead / Night Elf 845.1 | Undead (847.2) | 863.9 | -16.7 | 863.7 (-1.9%) |
| 19 | Rogue Combat Daggers | Undead | 840.1 | Undead / Gnome 837.2 | Undead (840.1) | 854.1 | -14.0 | 854.6 (-1.7%) |
| 20 | Rogue Combat Swords | Undead | 833.4 | Undead / High Order 828.7 | Undead (833.4) | 844.5 | -11.1 | 845.1 (-1.4%) |
| 21 | Arcane | Gnome | 832.4 | Undead 831.9 / Gnome | Gnome (832.4) | 844.0 | -11.6 | 830.0 (+0.3%) |
| 22 | Destruction Fire | Undead | 831.6 | Undead / Human 823.6 | Undead (831.6) | 835.3 | -3.7 | 829.3 (+0.3%) |
| 23 | Rogue Seal Fate Daggers | Undead | 831.3 | Undead / Gnome 827.8 | Undead (831.3) | 842.8 | -11.5 | 842.9 (-1.4%) |
| 24 | Balance | Night Elf | 816.1 | Windshaper 811.3 / Night Elf | Night Elf (816.1) | 822.1 | -6.0 | 818.8 (-0.3%) |
| 25 | Rogue Subtlety | Night Elf | 798.4 | Undead 797.5 / Night Elf | Night Elf (798.4) | 816.2 | -17.8 | 816.8 (-2.3%) |
| 26 | Rogue Mutilate | Undead | 795.0 | Undead / Gnome 791.6 | Undead (795.0) | 821.0 | -26.0 | 821.4 (-3.2%) |
| 27 | Frost | High Order | 727.6 | Undead 726.9 / High Order | High Order (727.6) | 726.9 | +0.7 | 725.1 (+0.3%) |
| 28 | Smite | Undead | 692.8 | Undead / Human 677.2 | Undead (692.8) | 696.5 | -3.7 | 690.6 (+0.3%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 735.3 | 730.3 (at Night Elf 731.5) | 732.4 |
| hunter__beast-mastery-tallstrider | High Order | 993.1 | 955.1 (at Orc 992.3) | 951.3 |
| hunter__beast-mastery-wolf | High Order | 1006.1 | 964.1 (at Orc 1005.6) | 959.6 |
| hunter__marksmanship-tallstrider | High Order | 1073.9 | 1064.6 (at Orc 1067.5) | 1063.9 |
| hunter__marksmanship-wolf | High Order | 1081.8 | 1070.3 (at Orc 1075.1) | 1069.6 |
| hunter__survival-tallstrider | Orc | 916.7 | 898.2 (at Orc 916.7) | 891.1 |
| hunter__survival-wolf | Orc | 927.2 | 905.2 (at Orc 927.2) | 898.4 |
| paladin__level_60_shock_ret | Dwarf | 912.3 | 923.0 (at Undead 909.5) | 914.1 |
| paladin__level_60_sub_holy | Dwarf | 913.5 | 929.0 (at Undead 910.5) | 915.4 |
| priest__shadow-holy | Undead | 827.8 | 818.5 (at Undead 827.8) | 814.1 |
| shaman__elemental-level60-mana-tide | Windshaper | 854.7 | 844.0 (at Windshaper 854.7) | 841.4 |
| shaman__enhancement-imp-gw | Orc | 955.1 | 981.6 (at Orc 955.1) | 955.5 |
| shaman__enhancement-mana-tide | Orc | 873.0 | 894.5 (at Orc 873.0) | 873.7 |
| shaman__enhancement-water-shield | Orc | 914.7 | 936.8 (at Orc 914.7) | 914.9 |
| warlock__affliction_shadow_bolt | Human | 797.0 | 810.1 (at Orc 794.0) | 803.2 |

Top over bottom: 1.66x

- Pass 60 (85691655a). **The report is stale** (results-20261104-2, results-20261125-1, confirmed here): pet white crit lifts Beast Mastery +34.9 over published and Survival +22.1; Forever set procs and weapon PPMs drop the rogues 11 to 26; resist rules lift Shadow and Elemental. Every move traces to its commit: no shared change leaked.
- Explosives (fairness-20261125-2, high): only hunters and Feral were re-picked after 22d2cf952; Goblin Land Mine gains 2.7 to 7.3 on Fury, the rogues without it, Ret, Enhancement and Survival (paired 10k). With it Mutilate passes Subtlety.
- Race: Demonology Undead +5.7 over Orc (fairness-20261125-3, new), Marksmanship High Order +5.0 (fairness-20261125-1), Fire Undead +1.05 (fairness-20261124-2, Shadow now fine), Balance Wrath High Order +3.8 (fairness-20261118-1).
- Gear: every DPS request wears its Phase 0 set; the lists' `dps` predate this range.

</details>

<details><summary>Previous §1 (0404484fb, 2026-11-25)</summary>

### 1 (superseded 2026-11-25, 85691655a) Cross-spec table (master 0404484fb: Arcane Intellect and Divine Spirit overwrite the Intellect and Spirit elixirs (f1942793d); warrior Rage from hits taken by stance, spell hits twice (b4cab8498); world buffs off in raids (3275a60b1, 9701cff08) and the shared minor armor slot (75dee7458), neither moving a report build; no re-sim yet; client 1.60.1.71091; pass 59, 2026-11-25)

Full pass: 5k race sweep (seed 1, every race, report requests with only the race changed) on the 0404484fb CLI. "Report's published" is meta `published.dps` (last re-sim 226ada86b). "Before" is the 63129ce35 sweep at the best race. This sweep is the new baseline.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (63129ce35) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | High Order | 1164.8 | Windshaper 1162.0 / High Order | Night Elf (1164.8) | 1174.0 | -9.2 | 1174.0 (-0.8%) |
| 2 | Marksmanship | High Order | 1088.8 | Windshaper 1086.4 / High Order | Orc (1082.2) | 1090.5 | -8.3 | 1096.3 (-0.7%) |
| 3 | Feral | Night Elf | 1057.9 | Windshaper 1041.1 / Night Elf | Night Elf (1057.9) | 1057.2 | +0.7 | 1055.4 (+0.2%) |
| 4 | Arms | Orc | 1019.3 | Orc / Night Elf 1015.7 | Orc (1019.3) | 1016.0 | +3.3 | 1016.5 (+0.3%) |
| 5 | Fury (dual wield) | Undead | 1015.2 | Undead / High Order 1014.8 | Orc (1014.1) | 1009.0 | +5.1 | 1009.7 (+0.5%) |
| 6 | Beast Mastery | Orc | 1002.7 | Orc / High Order 1002.5 | Orc (1002.7) | 1009.5 | -6.8 | 1009.3 (-0.7%) |
| 7 | Fury (two-hand) | Orc | 997.1 | Orc / Night Elf 991.5 | Orc (997.1) | 991.1 | +6.0 | 992.8 (+0.4%) |
| 8 | Enhancement | Orc | 964.0 | Orc / Dwarf 958.5 | Orc (964.0) | 990.7 | -26.7 | 989.9 (-2.6%) |
| 9 | Affliction | Undead | 962.2 | Undead / Human 961.6 | Undead (962.2) | 965.7 | -3.5 | 965.7 (-0.4%) |
| 10 | Retribution | Undead | 941.0 | Undead / Human 938.8 | Undead (941.0) | 956.9 | -15.9 | 957.0 (-1.7%) |
| 11 | Survival | Orc | 919.6 | Orc / Night Elf 916.5 | Orc (919.6) | 927.2 | -7.6 | 926.8 (-0.8%) |
| 12 | Fire | Undead | 913.9 | Undead / Human 913.1 | Human (913.1) | 920.7 | -7.6 | 923.3 (-1.0%) |
| 13 | Demonology | Human | 885.8 | Orc 884.9 / Human | Orc (884.9) | 894.2 | -9.3 | 894.8 (-1.0%) |
| 14 | Destruction | Orc | 872.1 | Orc / Human 871.0 | Orc (872.1) | 881.2 | -9.1 | 881.5 (-1.1%) |
| 15 | Rogue Seal Fate Swords | Undead | 863.7 | Undead / Night Elf 861.9 | Undead (863.7) | 863.9 | -0.2 | 864.4 (-0.1%) |
| 16 | Frostfire | Gnome | 861.3 | Undead 856.0 / Gnome | Human (860.7) | 873.1 | -12.4 | 874.9 (-1.6%) |
| 17 | Shadow | Troll | 856.0 | Troll / Human 852.4 | Undead (854.3) | 857.5 | -3.2 | 860.0 (-0.5%) |
| 18 | Rogue Combat Daggers | Undead | 854.6 | Undead / Gnome 852.5 | Undead (854.6) | 854.1 | +0.5 | 854.7 (-0.0%) |
| 19 | Elemental | Windshaper | 853.2 | Windshaper / Dwarf 844.6 | Windshaper (853.2) | 858.7 | -5.5 | 859.8 (-0.8%) |
| 20 | Rogue Combat Swords | Undead | 845.1 | Undead / High Order 841.6 | Undead (845.1) | 844.5 | +0.6 | 844.3 (+0.1%) |
| 21 | Rogue Seal Fate Daggers | Undead | 842.9 | Undead / Gnome 838.9 | Undead (842.9) | 842.8 | +0.1 | 842.7 (+0.0%) |
| 22 | Arcane | Gnome | 830.0 | Undead 827.8 / Gnome | Gnome (830.0) | 844.0 | -14.0 | 843.4 (-1.6%) |
| 23 | Destruction Fire | Undead | 829.3 | Undead / Human 824.5 | Undead (829.3) | 835.3 | -6.0 | 835.4 (-0.7%) |
| 24 | Rogue Mutilate | Undead | 821.4 | Undead / Gnome 817.7 | Undead (821.4) | 821.0 | +0.4 | 820.7 (+0.1%) |
| 25 | Balance | Night Elf | 818.8 | Windshaper 813.7 / Night Elf | Night Elf (818.8) | 822.1 | -3.4 | 822.9 (-0.5%) |
| 26 | Rogue Subtlety | Night Elf | 816.8 | Undead 816.2 / Night Elf | Night Elf (816.8) | 816.2 | +0.6 | 816.5 (+0.0%) |
| 27 | Frost | High Order | 725.1 | Undead 722.7 / High Order | High Order (725.1) | 726.9 | -1.8 | 727.3 (-0.3%) |
| 28 | Smite | Undead | 690.6 | Undead / Human 677.7 | Undead (690.6) | 696.5 | -5.9 | 695.7 (-0.7%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 732.4 | 730.3 (at Night Elf 727.7) | 734.5 |
| hunter__beast-mastery-tallstrider | High Order | 951.3 | 955.1 (at Orc 948.8) | 957.8 |
| hunter__beast-mastery-wolf | High Order | 959.6 | 964.1 (at Orc 957.5) | 966.2 |
| hunter__marksmanship-tallstrider | High Order | 1063.9 | 1064.6 (at Orc 1056.8) | 1071.3 |
| hunter__marksmanship-wolf | High Order | 1069.6 | 1070.3 (at Orc 1061.9) | 1077.2 |
| hunter__survival-tallstrider | Orc | 891.1 | 898.2 (at Orc 891.1) | 898.3 |
| hunter__survival-wolf | Orc | 898.4 | 905.2 (at Orc 898.4) | 905.6 |
| paladin__level_60_shock_ret | Undead | 914.1 | 923.0 (at Undead 914.1) | 923.9 |
| paladin__level_60_sub_holy | Dwarf | 915.4 | 929.0 (at Undead 913.7) | 931.1 |
| priest__shadow-holy | Undead | 814.1 | 818.5 (at Undead 814.1) | 819.3 |
| shaman__elemental-level60-mana-tide | Windshaper | 841.4 | 844.0 (at Windshaper 841.4) | 844.3 |
| shaman__enhancement-imp-gw | Orc | 955.5 | 981.6 (at Orc 955.5) | 981.0 |
| shaman__enhancement-mana-tide | Orc | 873.7 | 894.5 (at Orc 873.7) | 894.5 |
| shaman__enhancement-water-shield | Orc | 914.9 | 936.8 (at Orc 914.9) | 935.9 |
| warlock__affliction_shadow_bolt | Human | 803.2 | 810.1 (at Orc 800.8) | 811.4 |

Top over bottom: 1.69x

- Pass 59 (0404484fb). **The report is stale** (results-20261104-2, confirmed here): the elixir overwrite drops every Intellect user (Enhancement -26.7 against published, Ret -15.9, Arcane -14.0, Frostfire -12.4, warlocks and hunters -3 to -9) and the Rage rule lifts warriors (+3.3 to +6.0). At current numbers Frostfire falls below Seal Fate Swords, Arcane below Seal Fate Daggers and Balance below Mutilate. Rogues and Feral match: no shared change leaked.
- Race: Marksmanship High Order +6.6 (fairness-20261125-1), Shadow Troll +1.7, Fire Undead +0.8 (fairness-20261124-2), Balance Wrath High Order +4.7 (fairness-20261118-1). Fury DW Undead +1.1 is within the 5k spread.
- Gear: every DPS request wears its Phase 0 set; the lists' `dps` predate the elixir rule.

</details>

<details><summary>Previous §1 (63129ce35, 2026-11-25)</summary>

### 1 (superseded 2026-11-25, 0404484fb) Cross-spec table (master 63129ce35: Phase 0 step 4 regear of the hunter (3fdc2dca4) and rogue (6fdbcc951) requests with faction race sets; Shadow priest talents re-searched (a2d195d46); every class now on Phase 0 gear; client 1.60.1.71091; pass 56, 2026-11-25)

Full pass: 5k race sweep (seed 1, every race, report requests with only the race changed) on the 63129ce35 CLI, plus paired 20k checks (seeds 1 / 1000003) for the new race flags. "Report's published" is meta `published.dps`. "Before" is the eceb09019 sweep at the report race. This sweep is the new baseline.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (eceb09019) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1174.0 | Windshaper 1171.1 / Night Elf | Night Elf (1174.0) | 1174.0 | +0.0 | 1292.0 (-9.1%) |
| 2 | Marksmanship | High Order | 1096.3 | Windshaper 1094.2 / High Order | Orc (1090.0) | 1090.5 | -0.5 | 1201.6 (-8.8%) |
| 3 | Feral | Night Elf | 1055.4 | Windshaper 1038.9 / Night Elf | Night Elf (1055.4) | 1054.8 | +0.7 | 1055.4 (+0.0%) |
| 4 | Arms | Orc | 1016.5 | Orc / Night Elf 1013.3 | Orc (1016.5) | 1014.8 | +1.7 | 1016.5 (+0.0%) |
| 5 | Fury (dual wield) | High Order | 1009.7 | Windshaper 1007.7 / High Order | Orc (1007.5) | 1007.1 | +0.4 | 1009.7 (+0.0%) |
| 6 | Beast Mastery | Orc | 1009.3 | Orc / High Order 1009.1 | Orc (1009.3) | 1009.5 | -0.2 | 1112.7 (-9.3%) |
| 7 | Fury (two-hand) | Orc | 992.8 | Orc / Night Elf 984.6 | Orc (992.8) | 990.3 | +2.5 | 992.8 (+0.0%) |
| 8 | Enhancement | Orc | 989.9 | Orc / Dwarf 983.0 | Orc (989.9) | 990.7 | -0.8 | 989.9 (+0.0%) |
| 9 | Affliction | Undead | 965.7 | Undead / Human 965.2 | Undead (965.7) | 965.7 | +0.0 | 965.7 (+0.0%) |
| 10 | Retribution | Undead | 957.0 | Undead / Human 955.8 | Undead (957.0) | 956.9 | +0.1 | 957.0 (+0.0%) |
| 11 | Survival | Orc | 926.8 | Orc / Night Elf 924.0 | Orc (926.8) | 926.7 | +0.1 | 1007.3 (-8.0%) |
| 12 | Fire | Undead | 923.3 | Undead / Human 920.4 | Human (920.4) | 920.1 | +0.3 | 923.3 (+0.0%) |
| 13 | Demonology | Human | 894.8 | Orc 894.4 / Human | Orc (894.4) | 893.6 | +0.8 | 894.8 (+0.0%) |
| 14 | Destruction | Orc | 881.5 | Orc / Human 879.3 | Orc (881.5) | 880.5 | +1.0 | 881.5 (+0.0%) |
| 15 | Frostfire | Gnome | 874.9 | Undead 870.1 / Gnome | Human (874.2) | 873.5 | +0.7 | 874.9 (+0.0%) |
| 16 | Rogue Seal Fate Swords | Undead | 864.4 | Undead / Night Elf 861.9 | Undead (864.4) | 864.2 | +0.2 | 942.6 (-8.3%) |
| 17 | Shadow | Troll | 860.0 | Troll / Human 855.5 | Undead (857.8) | 857.5 | +0.3 | 857.3 (+0.3%) |
| 18 | Elemental | Windshaper | 859.8 | Windshaper / Dwarf 850.1 | Windshaper (859.8) | 859.2 | +0.6 | 859.8 (+0.0%) |
| 19 | Rogue Combat Daggers | Undead | 854.7 | Undead / Gnome 852.8 | Undead (854.7) | 853.7 | +1.0 | 941.2 (-9.2%) |
| 20 | Rogue Combat Swords | Undead | 844.3 | Undead / High Order 840.9 | Undead (844.3) | 844.1 | +0.2 | 948.5 (-11.0%) |
| 21 | Arcane | Gnome | 843.4 | Undead 842.8 / Gnome | Gnome (843.4) | 843.1 | +0.3 | 843.4 (+0.0%) |
| 22 | Rogue Seal Fate Daggers | Undead | 842.7 | Undead / Gnome 838.8 | Undead (842.7) | 842.4 | +0.4 | 907.9 (-7.2%) |
| 23 | Destruction Fire | Undead | 835.4 | Undead / Human 832.3 | Undead (835.4) | 835.0 | +0.4 | 835.4 (+0.0%) |
| 24 | Balance | Night Elf | 822.9 | Windshaper 818.5 / Night Elf | Night Elf (822.9) | 822.1 | +0.8 | 822.9 (+0.0%) |
| 25 | Rogue Mutilate | Undead | 820.7 | Undead / Gnome 818.2 | Undead (820.7) | 821.0 | -0.3 | 870.0 (-5.7%) |
| 26 | Rogue Subtlety | Night Elf | 816.5 | Undead 815.5 / Night Elf | Night Elf (816.5) | 816.1 | +0.4 | 875.6 (-6.7%) |
| 27 | Frost | High Order | 727.3 | Undead 724.9 / High Order | High Order (727.3) | 726.4 | +0.9 | 727.3 (+0.0%) |
| 28 | Smite | Undead | 695.7 | Undead / Human 682.6 | Undead (695.7) | 695.3 | +0.4 | 695.7 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 734.5 | 729.9 (at Night Elf 730.5) | 734.5 |
| hunter__beast-mastery-tallstrider | High Order | 957.8 | 955.1 (at Orc 955.4) | 1055.8 |
| hunter__beast-mastery-wolf | High Order | 966.2 | 964.4 (at Orc 964.0) | 1064.1 |
| hunter__marksmanship-tallstrider | High Order | 1071.3 | 1064.6 (at Orc 1064.5) | 1174.7 |
| hunter__marksmanship-wolf | High Order | 1077.2 | 1070.3 (at Orc 1069.7) | 1179.4 |
| hunter__survival-tallstrider | Orc | 898.3 | 897.7 (at Orc 898.3) | 979.6 |
| hunter__survival-wolf | Orc | 905.6 | 904.8 (at Orc 905.6) | 984.9 |
| paladin__level_60_shock_ret | Undead | 923.9 | 922.4 (at Undead 923.9) | 923.9 |
| paladin__level_60_sub_holy | Dwarf | 931.1 | 928.1 (at Undead 930.5) | 931.1 |
| priest__shadow-holy | Troll | 819.3 | 818.5 (at Undead 818.8) | 819.3 |
| shaman__elemental-level60-mana-tide | Windshaper | 844.3 | 844.4 (at Windshaper 844.3) | 844.3 |
| shaman__enhancement-imp-gw | Orc | 981.0 | 982.4 (at Orc 981.0) | 981.0 |
| shaman__enhancement-mana-tide | Orc | 894.5 | 894.2 (at Orc 894.5) | 894.5 |
| shaman__enhancement-water-shield | Orc | 935.9 | 937.5 (at Orc 935.9) | 935.9 |
| warlock__affliction_shadow_bolt | Human | 811.4 | 810.4 (at Orc 809.3) | 811.4 |

Top over bottom: 1.69x

- Pass 56 (63129ce35). **Every class is on Phase 0 gear now** (fairness-20261124-1 resolved). Hunters dropped 8.0 to 9.3%, rogues 5.7 to 11.0%; Lone Wolf and MM stay 1 and 2, BM falls to 6, Survival to 11, the rogues to 16 to 26. Top over bottom 1.69x (Lone Wolf 1174.0 / Smite 695.7). Shadow +2.7 from its new talents. Every other build is identical to the eceb09019 sweep: no shared change leaked.
- Race: **Marksmanship High Order +6.1 over Orc** (paired 20k, on its committed Alliance race set; wolf variant +7.0; fairness-20261125-1). BM is a paired tie (the 5k variant rows' +2.2 / +2.4 are noise). Balance High Order still +4.1 to +5.8 with its race rotation (fairness-20261118-1). Fire Undead +2.9 (5k), Shadow Troll +1.8 (paired) (fairness-20261124-2). Fury High Order +2.2 on the Orc set (0.4 below Orc on its own race set, known). Demonology Human +0.4, Frostfire Gnome +0.7: noise.
- Published against current: every build within 1.0 of its meta except Arms +1.7 and Fury 2H +2.5 (unchanged, warrior metas). The new hunter and rogue metas match.
- Gear: audit1b 19/19 "5a PASS | 1b PASS" (synthetic sets only; no report request wears one any more).

</details>

<details><summary>Previous §1 (eceb09019, 2026-11-24)</summary>

### 1 (superseded 2026-11-25, 63129ce35) Cross-spec table (master eceb09019: Phase 0 step 4 regear of druid, mage, paladin, priest, shaman, warlock and warrior; Skyborne base offsets (e19d2df85), Blood Fury spell damage (9c08e16a2), Troll Regeneration, Innervate MP5; client 1.60.1.71091; pass 55, 2026-11-24)

Full pass: 5k race sweep (seed 1, every race, report requests with only the race changed) on the eceb09019 CLI, plus paired 20k checks (seeds 1 / 1000003) for every race flag. "Report's published" is meta `published.dps`; builds.json is still the Phase 1 publication for every class. "Before" is the 8b5137c6d sweep at the report race. This sweep is the new baseline.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (8b5137c6d) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | High Order | 1292.0 | Windshaper 1287.3 / High Order | Night Elf (1291.8) | 1313.7 | -21.9 | 1291.8 (+0.0%) |
| 2 | Marksmanship | Night Elf | 1201.6 | Orc 1200.6 / Night Elf | Orc (1200.6) | 1201.3 | -0.7 | 1202.3 (-0.1%) |
| 3 | Beast Mastery | Orc | 1112.7 | Orc / High Order 1110.8 | Orc (1112.7) | 1115.4 | -2.7 | 1115.5 (-0.3%) |
| 4 | Feral | Night Elf | 1055.4 | Windshaper 1038.9 / Night Elf | Night Elf (1055.4) | 1054.8 | +0.7 | 1186.0 (-11.0%) |
| 5 | Arms | Orc | 1016.5 | Orc / Night Elf 1013.3 | Orc (1016.5) | 1014.8 | +1.7 | 1079.0 (-5.8%) |
| 6 | Fury (dual wield) | High Order | 1009.7 | Windshaper 1007.7 / High Order | Orc (1007.5) | 1007.1 | +0.4 | 1104.6 (-8.6%) |
| 7 | Survival | Orc | 1007.3 | Orc / High Order 1005.4 | Orc (1007.3) | 1012.1 | -4.8 | 1012.9 (-0.6%) |
| 8 | Fury (two-hand) | Orc | 992.8 | Orc / Night Elf 984.6 | Orc (992.8) | 990.3 | +2.5 | 1113.4 (-10.8%) |
| 9 | Enhancement | Orc | 989.9 | Orc / Dwarf 983.0 | Orc (989.9) | 990.7 | -0.8 | 1080.0 (-8.3%) |
| 10 | Affliction | Undead | 965.7 | Undead / Human 965.2 | Undead (965.7) | 965.7 | +0.0 | 1076.8 (-10.3%) |
| 11 | Retribution | Undead | 957.0 | Undead / Human 955.8 | Undead (957.0) | 956.9 | +0.1 | 1027.0 (-6.8%) |
| 12 | Rogue Combat Swords | Undead | 948.5 | Undead / Gnome 945.3 | Undead (948.5) | 963.5 | -15.0 | 948.5 (+0.0%) |
| 13 | Rogue Seal Fate Swords | Undead | 942.6 | Undead / Night Elf 941.9 | Undead (942.6) | 957.0 | -14.4 | 942.6 (+0.0%) |
| 14 | Rogue Combat Daggers | Undead | 941.2 | Undead / Gnome 940.8 | Undead (941.2) | 946.6 | -5.4 | 941.2 (+0.0%) |
| 15 | Fire | Undead | 923.3 | Undead / Human 920.4 | Human (920.4) | 920.1 | +0.3 | 1054.2 (-12.4%) |
| 16 | Rogue Seal Fate Daggers | Undead | 907.9 | Undead / Gnome 904.9 | Undead (907.9) | 920.7 | -12.8 | 907.9 (+0.0%) |
| 17 | Demonology | Human | 894.8 | Orc 894.4 / Human | Orc (894.4) | 893.6 | +0.8 | 1056.6 (-15.3%) |
| 18 | Destruction | Orc | 881.5 | Orc / Human 879.3 | Orc (881.5) | 880.5 | +1.0 | 1069.1 (-17.5%) |
| 19 | Rogue Subtlety | Night Elf | 875.6 | Undead 873.8 / Night Elf | Night Elf (875.6) | 872.2 | +3.4 | 875.6 (+0.0%) |
| 20 | Frostfire | Gnome | 874.9 | Undead 870.1 / Gnome | Human (874.2) | 873.5 | +0.7 | 1066.1 (-17.9%) |
| 21 | Rogue Mutilate | Undead | 870.0 | Undead / Gnome 866.2 | Undead (870.0) | 866.1 | +3.9 | 870.0 (+0.0%) |
| 22 | Elemental | Windshaper | 859.8 | Windshaper / Dwarf 850.1 | Windshaper (859.8) | 859.2 | +0.6 | 981.2 (-12.4%) |
| 23 | Shadow | Troll | 857.3 | Troll / Human 853.6 | Undead (855.5) | 855.2 | +0.3 | 949.3 (-9.7%) |
| 24 | Arcane | Gnome | 843.4 | Undead 842.8 / Gnome | Gnome (843.4) | 843.1 | +0.3 | 963.6 (-12.5%) |
| 25 | Destruction Fire | Undead | 835.4 | Undead / Human 832.3 | Undead (835.4) | 835.0 | +0.4 | 997.9 (-16.3%) |
| 26 | Balance | Night Elf | 822.9 | Windshaper 818.5 / Night Elf | Night Elf (822.9) | 822.1 | +0.8 | 956.3 (-13.9%) |
| 27 | Frost | High Order | 727.3 | Undead 724.9 / High Order | High Order (727.3) | 726.4 | +0.9 | 945.0 (-23.0%) |
| 28 | Smite | Undead | 695.7 | Undead / Human 682.6 | Undead (695.7) | 695.3 | +0.4 | 781.0 (-10.9%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 734.5 | 729.9 (at Night Elf 730.5) | 872.5 |
| hunter__beast-mastery-tallstrider | Orc | 1055.8 | 1057.1 (at Orc 1055.8) | 1058.1 |
| hunter__beast-mastery-wolf | Orc | 1064.1 | 1065.6 (at Orc 1064.1) | 1066.3 |
| hunter__marksmanship-tallstrider | Night Elf | 1174.7 | 1173.8 (at Orc 1172.6) | 1175.4 |
| hunter__marksmanship-wolf | High Order | 1179.4 | 1179.4 (at Orc 1177.0) | 1179.2 |
| hunter__survival-tallstrider | Orc | 979.6 | 982.5 (at Orc 979.6) | 983.2 |
| hunter__survival-wolf | Orc | 984.9 | 989.1 (at Orc 984.9) | 990.3 |
| paladin__level_60_shock_ret | Undead | 923.9 | 922.4 (at Undead 923.9) | 1017.9 |
| paladin__level_60_sub_holy | Dwarf | 931.1 | 928.1 (at Undead 930.5) | 1013.8 |
| priest__shadow-holy | Troll | 819.3 | 818.5 (at Undead 818.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 844.3 | 844.4 (at Windshaper 844.3) | 964.2 |
| shaman__enhancement-imp-gw | Orc | 981.0 | 982.4 (at Orc 981.0) | 1068.4 |
| shaman__enhancement-mana-tide | Orc | 894.5 | 894.2 (at Orc 894.5) | 975.0 |
| shaman__enhancement-water-shield | Orc | 935.9 | 937.5 (at Orc 935.9) | 1027.0 |
| warlock__affliction_shadow_bolt | Human | 811.4 | 810.4 (at Orc 809.3) | 1019.6 |

Top over bottom: 1.86x

Top over bottom: 1.86x (Lone Wolf 1292.0 / Smite 695.7). This mixes gear phases (below); among the Phase 0 classes it is 1.52x (Feral 1055.4 / Smite 695.7).

- Pass 55 (eceb09019). **Gear phases are mixed** (fairness-20261124-1, high): hunters and rogues still wear the Phase 1 synthetic sets, every other class now wears real Phase 0 gear. The other classes dropped 5.8% (Arms) to 23% (Frost); hunters and rogues moved 0.0 to -0.6%. The hunter step 4 branch puts Lone Wolf at 1174.0, MM 1090.5, Survival 926.7 (-8 to -9%). Every move is explained by its class's Phase 0 request regear; no class whose requests did not change moved beyond noise.
- Race: Balance High Order still beats Night Elf by 4.1 to 5.8 with its race rotation on all four builds (fairness-20261118-1). Fire Undead +2.2 over Human, Shadow Troll +1.9 over Undead (fairness-20261124-2). Fury High Order +1.5 on the Orc set but 0.4 below Orc on its own race set; MM Night Elf +1.0 (known, kept). Demonology Human +0.4, Frostfire Gnome +0.7, Lone Wolf High Order +0.2: noise.
- Gaps against the metas (Lone Wolf -21.9, rogues -5 to -15, hunters -3 to -5) are the meta lag the results auditor tracks (results-20261104-2).
- Gear: audit1b 19/19 "5a PASS | 1b PASS" (it checks the synthetic sets, which only hunters and rogues still wear in the report).

</details>

<details><summary>Previous §1 (566067a39, 2026-11-24)</summary>

### 1 (superseded 2026-11-24, eceb09019) Cross-spec table (master 566067a39: Rip and Rake tick attack power shares from Forever logs (be773f5eb); warrior Flurry, Reckless Swings and Unbridled Wrath from Forever logs (cd71e78c2); hunter pet summoned with Aspect of the Hawk (b82ad9a1e); no re-sim yet; pass 53, 2026-11-24)

Economy pass: the loop's shared run (20,000 iterations, report requests at the report race, 566067a39 CLI) paired against the same requests on the c78d983ac CLI (seed 1), plus a 5k race re-sweep of Feral, BM, MM, Arms, Fury and Fury 2H. "Published" is builds.json at 566067a39. "Baseline" is the 8b5137c6d sweep at the report race (5k, seed 1). Rank in brackets is pass 52's.

| # (pass 52) | Spec | Report race | DPS now | Published (builds.json) | Gap | Baseline 8b5137c6d |
|---|---|---|---|---|---|---|
| 1 (1) | Lone Wolf (hunter) | Night Elf | 1291.3 | 1291.2 | +0.1 | 1291.8 (-0.0%) |
| 2 (2) | Marksmanship | Orc | 1200.0 | 1199.5 | +0.5 | 1201.7 (-0.1%) |
| 3 (3) | Feral | Night Elf | 1171.2 | 1185.9 | -14.8 | 1186.0 (-1.2%) |
| 4 (4) | Fury (two-hand) | Orc | 1130.6 | 1131.7 | -1.1 | 1113.4 (+1.5%) |
| 5 (6) | Beast Mastery | Orc | 1112.8 | 1111.5 | +1.3 | 1115.5 (-0.2%) |
| 6 (5) | Fury (dual wield) | Orc | 1109.5 | 1115.0 | -5.5 | 1104.6 (+0.4%) |
| 7 (7) | Affliction | Undead | 1089.2 | 1089.0 | +0.2 | 1076.8 (+1.2%) |
| 8 (8) | Arms | Orc | 1080.3 | 1080.5 | -0.2 | 1079.0 (+0.1%) |
| 9 (9) | Enhancement | Orc | 1070.9 | 1070.1 | +0.8 | 1080.0 (-0.8%) |
| 10 (10) | Destruction | Orc | 1069.2 | 1069.0 | +0.2 | 1069.1 (+0.0%) |
| 11 (11) | Demonology | Orc | 1056.1 | 1056.2 | -0.1 | 1056.6 (-0.0%) |
| 12 (12) | Fire | Human | 1053.0 | 1052.8 | +0.2 | 1053.8 (-0.1%) |
| 13 (13) | Retribution | Undead | 1026.5 | 1026.4 | +0.1 | 1027.0 (-0.0%) |
| 14 (14) | Survival | Orc | 1007.5 | 1007.7 | -0.2 | 1012.9 (-0.5%) |
| 15 (15) | Frostfire | Human | 1007.3 | 1008.1 | -0.8 | 1065.7 (-5.5%) |
| 16 (16) | Destruction Fire | Undead | 997.8 | 997.3 | +0.5 | 997.9 (-0.0%) |
| 17 (17) | Elemental | Windshaper | 981.9 | 981.8 | +0.1 | 981.2 (+0.1%) |
| 18 (18) | Arcane | Gnome | 962.7 | 962.1 | +0.6 | 963.6 (-0.1%) |
| 19 (19) | Balance | Night Elf | 956.1 | 955.6 | +0.5 | 956.3 (-0.0%) |
| 20 (20) | Shadow | Undead | 948.7 | 948.5 | +0.2 | 948.6 (+0.0%) |
| 21 (21) | Rogue Combat Swords | Undead | 948.4 | 948.5 | -0.1 | 948.5 (-0.0%) |
| 22 (22) | Rogue Seal Fate Swords | Undead | 943.0 | 942.9 | +0.1 | 942.6 (+0.0%) |
| 23 (23) | Rogue Combat Daggers | Undead | 940.7 | 940.9 | -0.2 | 941.2 (-0.1%) |
| 24 (24) | Rogue Seal Fate Daggers | Undead | 908.0 | 907.6 | +0.4 | 907.9 (+0.0%) |
| 25 (25) | Rogue Subtlety | Night Elf | 875.4 | 875.5 | -0.1 | 875.6 (-0.0%) |
| 26 (26) | Rogue Mutilate | Undead | 870.3 | 870.1 | +0.2 | 870.0 (+0.0%) |
| 27 (27) | Frost | High Order | 838.6 | 838.4 | +0.2 | 945.0 (-11.3%) |
| 28 (28) | Smite | Undead | 781.0 | 780.9 | +0.1 | 781.0 (+0.0%) |

Top over bottom: 1.65x

- Pass 53 (566067a39, 2026-11-24). Every move is in a class whose code changed; the other 53 builds are identical (0.0) on the paired run. be773f5eb: Feral -15.0 (-1.3%), FF duty -14.9. cd71e78c2: Fury -6.2, Fury duties -4.5 / -5.1, Fury 2H -1.0 to -1.5, Arms 0, Arms dragonkin +0.2. b82ad9a1e: BM +1.2 to +1.4, MM +0.7 to +0.8, Survival and Lone Wolf 0. Not re-simmed: builds.json lags Feral (-14.8, -14.6) and Fury (-5.5, -4.6, -4.6), so the published order shows Fury (dual wield) above Beast Mastery where the sim now has BM 3.3 ahead (places 5 and 6 swap). Already raised as results-20261104-2 (update 2026-11-24); confirmed independently, not refiled. Feral keeps 3rd (40.6 over Fury 2H).
- Race (5k re-sweep of the touched classes): report races still best. Feral Night Elf +18.8 over High Order; BM Orc +3.6; Arms / Fury / Fury 2H Orc +3.3 / +5.5 / +5.9; MM Night Elf +1.0 over Orc at 5k (baseline +0.6, the report keeps Orc), noise-level. Balance High Order (fairness-20261118-1) still open.
- Gear: no synthetic set or request changed; audit1b last 19/19 PASS at 5518f4873.

</details>

<details><summary>Previous §1 (5518f4873, 2026-11-23)</summary>

### 1 (superseded 2026-11-24, 566067a39) Cross-spec table (master 5518f4873: DPS Report re-sim after the JoW, Ice Lance, Maelstrom, Wrack, warrior totem and hunter pet fixes (6ce43d3c8); Frost and Frostfire re-tuned for Ice Lance 0.11 (b8b89d6a8) and re-simmed (98dc8871e); Phase 0 armor uses and item effects, empty weapon slot no swing (no report request affected); pass 50, 2026-11-23)

Economy pass: the loop's shared run (20,000 iterations, report requests at the report race, 5518f4873 CLI), no full race re-sweep. "Published" is builds.json at 5518f4873. "Baseline" is the 8b5137c6d sweep at the report race (5k, seed 1). Rank in brackets is pass 49's.

| # (pass 49) | Spec | Report race | DPS now | Published (builds.json) | Gap | Baseline 8b5137c6d |
|---|---|---|---|---|---|---|
| 1 (1) | Lone Wolf (hunter) | Night Elf | 1291.3 | 1291.2 | +0.1 | 1291.8 (-0.0%) |
| 2 (2) | Marksmanship | Orc | 1199.2 | 1199.5 | -0.3 | 1201.7 (-0.2%) |
| 3 (3) | Feral | Night Elf | 1186.2 | 1185.9 | +0.3 | 1186.0 (+0.0%) |
| 4 (4) | Fury (two-hand) | Orc | 1131.6 | 1131.7 | -0.1 | 1113.4 (+1.6%) |
| 5 (5) | Fury (dual wield) | Orc | 1115.7 | 1115.0 | +0.7 | 1104.6 (+1.0%) |
| 6 (6) | Beast Mastery | Orc | 1111.4 | 1111.5 | -0.1 | 1115.5 (-0.4%) |
| 7 (7) | Affliction | Undead | 1089.2 | 1089.0 | +0.2 | 1076.8 (+1.2%) |
| 8 (8) | Arms | Orc | 1080.3 | 1080.5 | -0.2 | 1079.0 (+0.1%) |
| 9 (9) | Enhancement | Orc | 1070.9 | 1070.1 | +0.8 | 1080.0 (-0.8%) |
| 10 (10) | Destruction | Orc | 1069.2 | 1069.0 | +0.2 | 1069.1 (+0.0%) |
| 11 (11) | Demonology | Orc | 1056.1 | 1056.2 | -0.1 | 1056.6 (-0.0%) |
| 12 (12) | Fire | Human | 1053.0 | 1052.8 | +0.2 | 1053.8 (-0.1%) |
| 13 (13) | Retribution | Undead | 1026.5 | 1026.4 | +0.1 | 1027.0 (-0.0%) |
| 14 (14) | Survival | Orc | 1007.5 | 1007.7 | -0.2 | 1012.9 (-0.5%) |
| 15 (15) | Frostfire | Human | 1007.3 | 1008.1 | -0.8 | 1065.7 (-5.5%) |
| 16 (16) | Destruction Fire | Undead | 997.8 | 997.3 | +0.5 | 997.9 (-0.0%) |
| 17 (17) | Elemental | Windshaper | 981.9 | 981.8 | +0.1 | 981.2 (+0.1%) |
| 18 (18) | Arcane | Gnome | 962.7 | 962.1 | +0.6 | 963.6 (-0.1%) |
| 19 (19) | Balance | Night Elf | 956.1 | 955.6 | +0.5 | 956.3 (-0.0%) |
| 20 (20) | Shadow | Undead | 948.7 | 948.5 | +0.2 | 948.6 (+0.0%) |
| 21 (21) | Rogue Combat Swords | Undead | 948.4 | 948.5 | -0.1 | 948.5 (-0.0%) |
| 22 (22) | Rogue Seal Fate Swords | Undead | 943.0 | 942.9 | +0.1 | 942.6 (+0.0%) |
| 23 (23) | Rogue Combat Daggers | Undead | 940.7 | 940.9 | -0.2 | 941.2 (-0.1%) |
| 24 (24) | Rogue Seal Fate Daggers | Undead | 908.0 | 907.6 | +0.4 | 907.9 (+0.0%) |
| 25 (25) | Rogue Subtlety | Night Elf | 875.4 | 875.5 | -0.1 | 875.6 (-0.0%) |
| 26 (26) | Rogue Mutilate | Undead | 870.3 | 870.1 | +0.2 | 870.0 (+0.0%) |
| 27 (27) | Frost | High Order | 838.6 | 838.4 | +0.2 | 945.0 (-11.3%) |
| 28 (28) | Smite | Undead | 781.0 | 780.9 | +0.1 | 781.0 (+0.0%) |

Top over bottom: 1.65x

- Pass 51 (2de7021bf, 2026-11-23). Table unchanged: the only watched change is the Enhancement Phase 0 real-gear preset (ui/enhancement_shaman/gear_sets/level60_phase0.gear.json, fffaeccb5), which no report request wears. builds.json still matches the shared 2de7021bf run on 68 of 68 builds within 1.5; race picks as in pass 50.
- Pass 50 (5518f4873, 2026-11-23). builds.json matches the shared run on 68 of 68 builds within 1.5 (largest gap 0.8): fairness-20261122-1 resolved by 6ce43d3c8 and 98dc8871e. No place changes against pass 49. The mage re-tune (talents and APL only, same race, consumables and buffs) lifts Frost 834.6 -> 838.6 and Frostfire 1006.0 -> 1007.3. The other sim changes (Phase 0 armor uses, item effects, empty weapon slot, APL wait guard) move no request: no shared leak.
- Race (builds.json race table, 10k): Balance still High Order +3.7 to +6.1 (fairness-20261118-1 open). Below a finding: MM wolf / tallstrider pet variants Night Elf +1.6 / +1.8 over Orc (base MM keeps Orc), Fire Gnome +1.2 over Human, both near race-table noise.
- Gear: audit1b 19/19 PASS.

</details>

<details><summary>Previous §1 (7a6d1beb9, 2026-11-22)</summary>

### 1 (superseded 2026-11-23, 5518f4873) Cross-spec table (master 7a6d1beb9: Ice Lance 0.11 of spell power (4192d6e49, user ruling 2026-11-22); Windfury Totem: Execute rolls twice, no Flurry charge or Bloodthrill off its swing (b7edf19bb); Wrack half-point ticks (3960dd1f6); no Maelstrom stack from the totem (840029bd8); Judgement of Wisdom on landed swings (bd7029410); hunter pet keeps its summon AP (051a21cd3); DPS Report re-sim of shaman and warrior (30314ad60, before the later fixes); pass 49, 2026-11-22)

Economy pass: the loop's shared run (20,000 iterations, report requests at the report race, 7a6d1beb9 CLI), no full race re-sweep; Frost and Frostfire re-swept at every race (5k, seed 1). "Published" is builds.json (last re-sim 30314ad60). "Baseline" is the 8b5137c6d sweep at the report race (5k, seed 1). Rank in brackets is the 8b5137c6d table's.

| # (before) | Spec | Report race | DPS now | Published (builds.json) | Gap | Baseline 8b5137c6d |
|---|---|---|---|---|---|---|
| 1 (1) | Lone Wolf (hunter) | Night Elf | 1291.3 | 1291.2 | +0.1 | 1291.8 (-0.0%) |
| 2 (2) | Marksmanship | Orc | 1199.2 | 1201.3 | -2.1 | 1201.7 (-0.2%) |
| 3 (3) | Feral | Night Elf | 1186.2 | 1185.9 | +0.3 | 1186.0 (+0.0%) |
| 4 (5) | Fury (two-hand) | Orc | 1131.6 | 1104.2 | +27.4 | 1113.4 (+1.6%) |
| 5 (6) | Fury (dual wield) | Orc | 1115.7 | 1099.2 | +16.5 | 1104.6 (+1.0%) |
| 6 (4) | Beast Mastery | Orc | 1111.4 | 1115.4 | -4.0 | 1115.5 (-0.4%) |
| 7 (9) | Affliction | Undead | 1089.2 | 1076.4 | +12.8 | 1076.8 (+1.2%) |
| 8 (8) | Arms | Orc | 1080.3 | 1072.2 | +8.1 | 1079.0 (+0.1%) |
| 9 (7) | Enhancement | Orc | 1070.9 | 1080.0 | -9.1 | 1080.0 (-0.8%) |
| 10 (10) | Destruction | Orc | 1069.2 | 1068.7 | +0.5 | 1069.1 (+0.0%) |
| 11 (12) | Demonology | Orc | 1056.1 | 1056.1 | +0.0 | 1056.6 (-0.0%) |
| 12 (13) | Fire | Human | 1053.0 | 1052.8 | +0.2 | 1053.8 (-0.1%) |
| 13 (14) | Retribution | Undead | 1026.5 | 1026.4 | +0.1 | 1027.0 (-0.0%) |
| 14 (15) | Survival | Orc | 1007.5 | 1012.1 | -4.6 | 1012.9 (-0.5%) |
| 15 (11) | Frostfire | Human | 1006.0 | 1064.3 | -58.3 | 1065.7 (-5.6%) |
| 16 (16) | Destruction Fire | Undead | 997.8 | 997.3 | +0.5 | 997.9 (-0.0%) |
| 17 (17) | Elemental | Windshaper | 981.9 | 981.8 | +0.1 | 981.2 (+0.1%) |
| 18 (18) | Arcane | Gnome | 962.7 | 962.1 | +0.6 | 963.6 (-0.1%) |
| 19 (19) | Balance | Night Elf | 956.1 | 955.6 | +0.5 | 956.3 (-0.0%) |
| 20 (20) | Shadow | Undead | 948.7 | 948.5 | +0.2 | 948.6 (+0.0%) |
| 21 (21) | Rogue Combat Swords | Undead | 948.4 | 948.5 | -0.1 | 948.5 (-0.0%) |
| 22 (23) | Rogue Seal Fate Swords | Undead | 943.0 | 942.9 | +0.1 | 942.6 (+0.0%) |
| 23 (24) | Rogue Combat Daggers | Undead | 940.7 | 940.9 | -0.2 | 941.2 (-0.1%) |
| 24 (25) | Rogue Seal Fate Daggers | Undead | 908.0 | 907.6 | +0.4 | 907.9 (+0.0%) |
| 25 (26) | Rogue Subtlety | Night Elf | 875.4 | 875.5 | -0.1 | 875.6 (-0.0%) |
| 26 (27) | Rogue Mutilate | Undead | 870.3 | 870.1 | +0.2 | 870.0 (+0.0%) |
| 27 (22) | Frost | High Order | 834.6 | 945.4 | -110.8 | 945.0 (-11.7%) |
| 28 (28) | Smite | Undead | 781.0 | 780.9 | +0.1 | 781.0 (+0.0%) |

Top over bottom: 1.65x

- Pass 49 (7a6d1beb9, 2026-11-22). Moved, each in a class whose code changed: Frost -11.7% and Frostfire -5.6% (Ice Lance 0.11); Fury 2H +1.6%, Fury +1.0%, Arms +0.1% (Windfury Totem rules for warrior); Affliction +1.2% (Wrack); Enhancement -0.8 to -1.2% (Maelstrom, JoW); hunter pet builds -0.1 to -0.5% (summon AP). Every other row within 0.9 of the baseline: no shared leak.
- Findings: fairness-20261122-1 (high): builds.json lags these five classes on 28 of 68 builds; six specs change place (Fury 2H and Fury pass BM, Affliction passes Arms and Enhancement, Frostfire 11 -> 15, Frost 22 -> 27).
- Race: Frost High Order 834.0 still best; Frostfire Human 1007.1 now best (High Order 1005.5). Balance: fairness-20261118-1 open, unchanged.
- Gear: audit1b 19/19 PASS.

</details>

<details><summary>Previous §1 (8b5137c6d, 2026-11-22)</summary>

### 1 (superseded 2026-11-22, 7a6d1beb9) Cross-spec table (master 8b5137c6d: Flurry no longer spent by Heroic Strike or Cleave (Nov 16 hotfix, #133); Shank procs poisons, enchants and on-hit effects (6de6861c5); Stormshroud Armor 3P 18 energy at 3% (c7bab3c7d); Two-Handed Weapon Specialization raises all Holy damage (1c80dafff, standards 41); Barov Peasant Caller (abefd2f86); DPS Report re-sim of 22 builds (facfbbf3f); pass 48, 2026-11-22)

5000 iterations, seed 1, preset rotation and gear at every race (race-tuned rotations not applied), full re-sweep on the loop's 8b5137c6d CLI. "Before" is the a6677362f table. "Report's published" is the req meta's published.dps; builds.json (the published report) is within 1.3 of the loop's 20k run on 68 of 68 builds, so the meta gaps below are meta-only lags (results-20261104-1/-2).

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (a6677362f) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1291.8 | Windshaper 1286.7 / Night Elf | Night Elf (1291.8) | 1313.7 | -21.9 | 1291.8 (+0.0%) |
| 2 | Marksmanship | Night Elf | 1202.3 | Orc 1201.7 / Night Elf | Orc (1201.7) | 1201.3 | +0.4 | 1202.3 (+0.0%) |
| 3 | Feral | Night Elf | 1186.0 | Windshaper 1168.5 / Night Elf | Night Elf (1186.0) | 1185.9 | +0.1 | 1186.0 (+0.0%) |
| 4 | Beast Mastery | Orc | 1115.5 | Orc / Night Elf 1110.8 | Orc (1115.5) | 1115.4 | +0.1 | 1115.5 (+0.0%) |
| 5 | Fury (two-hand) | Orc | 1113.4 | Orc / Night Elf 1106.2 | Orc (1113.4) | 1112.4 | +1.0 | 1111.4 (+0.2%) |
| 6 | Fury (dual wield) | Orc | 1104.6 | Orc / Night Elf 1099.5 | Orc (1104.6) | 1102.1 | +2.5 | 1102.6 (+0.2%) |
| 7 | Enhancement | Orc | 1080.0 | Orc / Dwarf 1073.0 | Orc (1080.0) | 1080.0 | +0.0 | 1080.0 (+0.0%) |
| 8 | Arms | Orc | 1079.0 | Orc / Night Elf 1073.9 | Orc (1079.0) | 1078.7 | +0.3 | 1079.0 (+0.0%) |
| 9 | Affliction | Undead | 1076.8 | Undead / Human 1073.0 | Undead (1076.8) | 1034.1 | +42.7 | 1076.8 (+0.0%) |
| 10 | Destruction | Orc | 1069.1 | Orc / Human 1067.7 | Orc (1069.1) | 1063.4 | +5.7 | 1069.1 (+0.0%) |
| 11 | Frostfire | High Order | 1066.1 | Troll 1059.2 / High Order | Human (1065.7) | 1064.3 | +1.4 | 1066.1 (+0.0%) |
| 12 | Demonology | Orc | 1056.6 | Orc / Human 1054.6 | Orc (1056.6) | 1053.9 | +2.7 | 1056.6 (+0.0%) |
| 13 | Fire | Gnome | 1054.2 | Undead 1051.1 / Gnome | Human (1053.8) | 1057.9 | -4.1 | 1054.2 (+0.0%) |
| 14 | Retribution | Undead | 1027.0 | Undead / Human 1022.1 | Undead (1027.0) | 1023.0 | +4.0 | 1022.2 (+0.5%) |
| 15 | Survival | Orc | 1012.9 | Orc / High Order 1005.4 | Orc (1012.9) | 1012.1 | +0.8 | 1012.9 (+0.0%) |
| 16 | Destruction Fire | Undead | 997.9 | Undead / Human 993.3 | Undead (997.9) | 996.7 | +1.2 | 997.9 (+0.0%) |
| 17 | Elemental | Windshaper | 981.2 | Windshaper / Dwarf 963.1 | Windshaper (981.2) | 976.9 | +4.3 | 981.2 (+0.0%) |
| 18 | Arcane | Gnome | 963.6 | Undead 959.5 / Gnome | Gnome (963.6) | 962.3 | +1.3 | 963.6 (+0.0%) |
| 19 | Balance | Night Elf | 956.3 | Windshaper 949.0 / Night Elf | Night Elf (956.3) | 952.2 | +4.1 | 956.3 (+0.0%) |
| 20 | Shadow | Troll | 949.3 | Troll / Human 945.4 | Undead (948.6) | 948.7 | -0.1 | 949.3 (+0.0%) |
| 21 | Rogue Combat Swords | Undead | 948.5 | Undead / Gnome 945.3 | Undead (948.5) | 963.5 | -15.0 | 943.9 (+0.5%) |
| 22 | Frost | High Order | 945.0 | Undead 939.1 / High Order | High Order (945.0) | 944.7 | +0.3 | 945.0 (+0.0%) |
| 23 | Rogue Seal Fate Swords | Undead | 942.6 | Undead / Night Elf 941.9 | Undead (942.6) | 957.0 | -14.4 | 938.7 (+0.4%) |
| 24 | Rogue Combat Daggers | Undead | 941.2 | Undead / Gnome 940.8 | Undead (941.2) | 946.6 | -5.4 | 936.6 (+0.5%) |
| 25 | Rogue Seal Fate Daggers | Undead | 907.9 | Undead / Gnome 904.9 | Undead (907.9) | 920.7 | -12.8 | 904.4 (+0.4%) |
| 26 | Rogue Subtlety | Night Elf | 875.6 | Undead 873.8 / Night Elf | Night Elf (875.6) | 872.2 | +3.4 | 872.0 (+0.4%) |
| 27 | Rogue Mutilate | Undead | 870.0 | Undead / Gnome 866.2 | Undead (870.0) | 866.1 | +3.9 | 865.7 (+0.5%) |
| 28 | Smite | Undead | 781.0 | Undead / Gnome 756.6 | Undead (781.0) | 781.0 | +0.0 | 781.0 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 872.5 | 861.5 (at Night Elf 866.7) | 872.5 |
| hunter__beast-mastery-tallstrider | Orc | 1058.1 | 1057.1 (at Orc 1058.1) | 1058.1 |
| hunter__beast-mastery-wolf | Orc | 1066.3 | 1065.6 (at Orc 1066.3) | 1066.3 |
| hunter__marksmanship-tallstrider | Night Elf | 1175.4 | 1173.8 (at Orc 1173.6) | 1175.4 |
| hunter__marksmanship-wolf | Night Elf | 1179.2 | 1179.4 (at Orc 1178.0) | 1179.2 |
| hunter__survival-tallstrider | Orc | 983.2 | 982.5 (at Orc 983.2) | 983.2 |
| hunter__survival-wolf | Orc | 990.3 | 989.1 (at Orc 990.3) | 990.3 |
| paladin__level_60_shock_ret | Undead | 1017.9 | 1009.9 (at Undead 1017.9) | 1008.6 |
| paladin__level_60_sub_holy | Undead | 1013.8 | 1011.6 (at Undead 1013.8) | 1008.8 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 964.2 | 959.6 (at Windshaper 964.2) | 964.2 |
| shaman__enhancement-imp-gw | Orc | 1068.4 | 1066.3 (at Orc 1068.4) | 1068.4 |
| shaman__enhancement-mana-tide | Orc | 975.0 | 977.2 (at Orc 975.0) | 975.0 |
| shaman__enhancement-water-shield | Orc | 1027.0 | 1025.7 (at Orc 1027.0) | 1027.0 |
| warlock__affliction_shadow_bolt | Orc | 1019.6 | 1015.6 (at Orc 1019.6) | 1019.6 |

Top over bottom: 1.65x

- Pass 48 (8b5137c6d, 2026-11-22). 11 of 43 sweep rows moved, each in a class whose code changed: Ret +4.8 (+0.5%; Shock Ret +9.3, sub-Holy +5.0) from Two-Handed Weapon Specialization on all Holy damage; the six rogues +3.5 to +4.6 (+0.4 to +0.5%) from Shank procs and the Stormshroud 3P hotfix; Fury and Fury 2H +2.0 (+0.2%) from Flurry no longer spent by Heroic Strike / Cleave (Arms takes no Flurry, unchanged). Every caster, hunter, druid, shaman and Arms row is identical to a6677362f: no shared leak (the sim/core/buffs.go change is a comment).
- Ranking: unchanged order; top over bottom 1.65x.
- Race: Balance still favours High Order with its race-tuned rotation in the report's race table (+3.8 to +6.1): fairness-20261118-1, open. Elsewhere the report race is best within 0.7 in the sweep (Shadow Troll +0.7, Frostfire High Order +0.4, Fire Gnome +0.4); MM wolf / tallstrider Night Elf +1.2 / +1.8 over Orc, unchanged since pass 45, a tie on base MM.
- Gear: audit1b 19/19 PASS.

</details>

<details><summary>Previous §1 (a6677362f, 2026-11-18)</summary>

**Table at master a6677362f: haste shortens a spell's GCD to 1s (ee35da473, c2efe4ae3, standards 27); report switches folded into the code (c8b5275b1); DPS Report full regeneration at 87ce834 (392503f55); pass 47, 2026-11-18**

5000 iterations, seed 1, preset rotation and gear at every race (race-tuned rotations not applied), full re-sweep on the loop's a6677362f CLI. "Before" is the 5f20dfdf4 table. "Report's published" is the req meta's published.dps; builds.json (the published report) is within 1.3 of the loop's 20k run on 68 of 68 builds, so the meta gaps below are meta-only lags (results-20261104-1/-2).

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (5f20dfdf4) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1291.8 | Windshaper 1286.7 / Night Elf | Night Elf (1291.8) | 1313.7 | -21.9 | 1291.8 (+0.0%) |
| 2 | Marksmanship | Night Elf | 1202.3 | Orc 1201.7 / Night Elf | Orc (1201.7) | 1201.3 | +0.4 | 1202.3 (+0.0%) |
| 3 | Feral | Night Elf | 1186.0 | Windshaper 1168.5 / Night Elf | Night Elf (1186.0) | 1185.9 | +0.1 | 1186.0 (+0.0%) |
| 4 | Beast Mastery | Orc | 1115.5 | Orc / Night Elf 1110.8 | Orc (1115.5) | 1115.4 | +0.1 | 1115.5 (+0.0%) |
| 5 | Fury (two-hand) | Orc | 1111.4 | Orc / Night Elf 1106.3 | Orc (1111.4) | 1112.4 | -1.0 | 1111.4 (+0.0%) |
| 6 | Fury (dual wield) | Orc | 1102.6 | Orc / Night Elf 1097.3 | Orc (1102.6) | 1102.1 | +0.5 | 1102.6 (+0.0%) |
| 7 | Enhancement | Orc | 1080.0 | Orc / Dwarf 1073.0 | Orc (1080.0) | 1080.0 | +0.0 | 1081.1 (-0.1%) |
| 8 | Arms | Orc | 1079.0 | Orc / Night Elf 1073.9 | Orc (1079.0) | 1078.7 | +0.3 | 1079.0 (+0.0%) |
| 9 | Affliction | Undead | 1076.8 | Undead / Human 1073.0 | Undead (1076.8) | 1034.1 | +42.7 | 1071.1 (+0.5%) |
| 10 | Destruction | Orc | 1069.1 | Orc / Human 1067.7 | Orc (1069.1) | 1063.4 | +5.7 | 1063.2 (+0.6%) |
| 11 | Frostfire | High Order | 1066.1 | Troll 1059.2 / High Order | Human (1065.7) | 1064.3 | +1.4 | 1065.7 (+0.0%) |
| 12 | Demonology | Orc | 1056.6 | Orc / Human 1054.6 | Orc (1056.6) | 1053.9 | +2.7 | 1055.3 (+0.1%) |
| 13 | Fire | Gnome | 1054.2 | Undead 1051.1 / Gnome | Human (1053.8) | 1057.9 | -4.1 | 1054.2 (+0.0%) |
| 14 | Retribution | Undead | 1022.2 | Undead / Human 1017.2 | Undead (1022.2) | 1023.0 | -0.8 | 1024.2 (-0.2%) |
| 15 | Survival | Orc | 1012.9 | Orc / High Order 1005.4 | Orc (1012.9) | 1012.1 | +0.8 | 1012.9 (+0.0%) |
| 16 | Destruction Fire | Undead | 997.9 | Undead / Human 993.3 | Undead (997.9) | 996.7 | +1.2 | 997.9 (+0.0%) |
| 17 | Elemental | Windshaper | 981.2 | Windshaper / Dwarf 963.1 | Windshaper (981.2) | 976.9 | +4.3 | 977.4 (+0.4%) |
| 18 | Arcane | Gnome | 963.6 | Undead 959.5 / Gnome | Gnome (963.6) | 962.3 | +1.3 | 963.6 (+0.0%) |
| 19 | Balance | Night Elf | 956.3 | Windshaper 949.0 / Night Elf | Night Elf (956.3) | 952.2 | +4.1 | 952.1 (+0.4%) |
| 20 | Shadow | Troll | 949.3 | Troll / Human 945.4 | Undead (948.6) | 948.7 | -0.1 | 948.6 (+0.1%) |
| 21 | Frost | High Order | 945.0 | Undead 939.1 / High Order | High Order (945.0) | 944.7 | +0.3 | 943.6 (+0.1%) |
| 22 | Rogue Combat Swords | Undead | 943.9 | Undead / Gnome 941.0 | Undead (943.9) | 963.5 | -19.6 | 943.9 (+0.0%) |
| 23 | Rogue Seal Fate Swords | Undead | 938.7 | Undead / Night Elf 937.6 | Undead (938.7) | 957.0 | -18.3 | 938.7 (+0.0%) |
| 24 | Rogue Combat Daggers | Gnome | 936.6 | Undead 936.0 / Gnome | Undead (936.0) | 946.6 | -10.6 | 936.6 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 904.4 | Undead / Gnome 901.0 | Undead (904.4) | 920.7 | -16.3 | 904.4 (+0.0%) |
| 26 | Rogue Subtlety | Night Elf | 872.0 | Undead 871.5 / Night Elf | Night Elf (872.0) | 872.2 | -0.2 | 872.0 (+0.0%) |
| 27 | Rogue Mutilate | Undead | 865.7 | Undead / Gnome 862.4 | Undead (865.7) | 866.1 | -0.4 | 865.7 (+0.0%) |
| 28 | Smite | Undead | 781.0 | Undead / Gnome 756.6 | Undead (781.0) | 781.0 | +0.0 | 781.0 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 872.5 | 861.5 (at Night Elf 866.7) | 862.2 |
| hunter__beast-mastery-tallstrider | Orc | 1058.1 | 1057.1 (at Orc 1058.1) | 1056.9 |
| hunter__beast-mastery-wolf | Orc | 1066.3 | 1065.6 (at Orc 1066.3) | 1065.7 |
| hunter__marksmanship-tallstrider | Night Elf | 1175.4 | 1173.8 (at Orc 1173.6) | 1175.4 |
| hunter__marksmanship-wolf | Night Elf | 1179.2 | 1179.4 (at Orc 1178.0) | 1179.2 |
| hunter__survival-tallstrider | Orc | 983.2 | 982.5 (at Orc 983.2) | 983.2 |
| hunter__survival-wolf | Orc | 990.3 | 989.1 (at Orc 990.3) | 990.3 |
| paladin__level_60_shock_ret | Undead | 1008.6 | 1009.9 (at Undead 1008.6) | 1010.7 |
| paladin__level_60_sub_holy | Undead | 1008.8 | 1011.6 (at Undead 1008.8) | 1011.9 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 964.2 | 959.6 (at Windshaper 964.2) | 960.0 |
| shaman__enhancement-imp-gw | Orc | 1068.4 | 1066.3 (at Orc 1068.4) | 1067.0 |
| shaman__enhancement-mana-tide | Orc | 975.0 | 977.2 (at Orc 975.0) | 978.1 |
| shaman__enhancement-water-shield | Orc | 1027.0 | 1025.7 (at Orc 1027.0) | 1027.8 |
| warlock__affliction_shadow_bolt | Orc | 1019.6 | 1015.6 (at Orc 1019.6) | 1015.8 |

Top over bottom: 1.65x

- Pass 47 (a6677362f, 2026-11-18). Only casters moved, all from the hasted spell GCD: Destruction +5.9 (+0.6%), Affliction +5.7, Balance +4.2, Elemental +3.8 (mana-tide +4.2), Frost +1.4, Demonology +1.3, Shadow +0.7; Ret -2.0 (Shock / sub-Holy -2.1 / -3.1; paladin rotations still timed for 1.5s, re-time deferred by user ruling 2026-11-18). Every melee, hunter and rogue row is identical to 5f20dfdf4, so nothing leaked to physical abilities.
- Ranking: unchanged order; top over bottom 1.65x.
- Race: Balance's race table now favours High Order with its race-tuned rotation (+3.7 paired 20k; Wrath +5.9 even on the preset rotation): fairness-20261118-1. Elsewhere the report race is best within 0.7 (Shadow Troll +0.7, Combat Daggers Gnome +0.6, Frostfire High Order +0.4, Fire Gnome +0.4).
- Gear: audit1b 19/19 PASS.

</details>

<details><summary>Previous §1 (5f20dfdf4, 2026-11-17)</summary>

**Table at master (master 5f20dfdf4: hunter pet white swings lose the hunter's crit (b075ae64d), Raptor Strike and trap hit fixes (eada6763e, 4a8541e46, 29481dd0e), warrior hotfix push 114097 and Execute Rage (ad1d7f469, 2ebdc14d6), Death Mark (cf95c3e32); pass 45, 2026-11-17)**

Pass 46 (2026-11-18, master 2f7e255af): no build moved. The shared 20k run of 2f7e255af is within 1.4 of these rows everywhere (Enhancement Water Shield -2.1 against its 5k row, identical paired at 20k against 5f20dfdf4), so the table stands. The hunter, warrior and Subtlety published values were refreshed from the re-sim (f42ee71bd); builds.json is within 1.5 on 68 of 68. Remaining meta-only lags: Affliction +37, Lone Wolf -22, four rogues -10.5 to -20, Fire -4.9 (results-20261104-1/2).

5000 iterations, seed 1, preset rotation and gear at every race. The 14 builds whose class code changed (all hunters, Arms, Fury, Fury 2H, Subtlety) were re-swept on the loop's 5f20dfdf4 CLI; every other row is the 25ce81d sweep, which the shared 20k run of 5f20dfdf4 confirms within 2.1. "Before" is the 25ce81d table. "Report's published" is the req meta's published.dps; builds.json lags the same 20 builds (results-20261104-2, update 2026-11-17).

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (25ce81d) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1291.8 | Windshaper 1286.7 / Night Elf | Night Elf (1291.8) | 1313.7 | -21.9 | 1291.8 (+0.0%) |
| 2 | Marksmanship | Night Elf | 1202.3 | Orc 1201.7 / Night Elf | Orc (1201.7) | 1201.3 | +0.4 | 1235.0 (-2.6%) |
| 3 | Feral | Night Elf | 1186.0 | Windshaper 1168.5 / Night Elf | Night Elf (1186.0) | 1185.9 | +0.1 | 1186.0 (+0.0%) |
| 4 | Beast Mastery | Orc | 1115.5 | Orc / Night Elf 1110.1 | Orc (1115.5) | 1115.4 | +0.1 | 1182.0 (-5.6%) |
| 5 | Fury (two-hand) | Orc | 1111.4 | Orc / Night Elf 1106.3 | Orc (1111.4) | 1112.4 | -1.0 | 1103.6 (+0.7%) |
| 6 | Fury (dual wield) | Orc | 1102.6 | Orc / Night Elf 1097.3 | Orc (1102.6) | 1102.1 | +0.5 | 1092.8 (+0.9%) |
| 7 | Enhancement | Orc | 1081.1 | Orc / Dwarf 1071.6 | Orc (1081.1) | 1080.0 | +1.1 | 1081.1 (+0.0%) |
| 8 | Arms | Orc | 1079.0 | Orc / Night Elf 1073.9 | Orc (1079.0) | 1078.7 | +0.3 | 1069.5 (+0.9%) |
| 9 | Affliction | Undead | 1071.1 | Undead / Human 1067.5 | Undead (1071.1) | 1034.1 | +37.0 | 1071.1 (+0.0%) |
| 10 | Frostfire | Human | 1065.7 | Undead 1058.3 / Human | Human (1065.7) | 1064.3 | +1.4 | 1065.7 (+0.0%) |
| 11 | Destruction | Orc | 1063.2 | Orc / Human 1060.8 | Orc (1063.2) | 1063.4 | -0.2 | 1063.2 (+0.0%) |
| 12 | Demonology | Orc | 1055.3 | Orc / Human 1051.7 | Orc (1055.3) | 1053.9 | +1.4 | 1055.3 (+0.0%) |
| 13 | Fire | Gnome | 1054.2 | Undead 1051.1 / Gnome | Human (1053.8) | 1057.9 | -4.1 | 1054.2 (+0.0%) |
| 14 | Retribution | Undead | 1024.2 | Undead / Human 1018.8 | Undead (1024.2) | 1023.0 | +1.2 | 1024.2 (+0.0%) |
| 15 | Survival | Orc | 1012.9 | Orc / High Order 1005.4 | Orc (1012.9) | 1012.1 | +0.8 | 1035.2 (-2.2%) |
| 16 | Destruction Fire | Undead | 997.9 | Undead / Human 993.3 | Undead (997.9) | 996.7 | +1.2 | 997.9 (+0.0%) |
| 17 | Elemental | Windshaper | 977.4 | Windshaper / Dwarf 963.1 | Windshaper (977.4) | 976.9 | +0.5 | 977.4 (+0.0%) |
| 18 | Arcane | Gnome | 963.6 | Undead 959.5 / Gnome | Gnome (963.6) | 962.3 | +1.3 | 963.6 (+0.0%) |
| 19 | Balance | Night Elf | 952.1 | Tauren 940.9 / Night Elf | Night Elf (952.1) | 952.2 | -0.1 | 952.1 (+0.0%) |
| 20 | Shadow | Undead | 948.6 | Undead / Human 945.4 | Undead (948.6) | 948.7 | -0.1 | 948.6 (+0.0%) |
| 21 | Rogue Combat Swords | Undead | 943.9 | Undead / Gnome 941.0 | Undead (943.9) | 963.5 | -19.6 | 943.9 (+0.0%) |
| 22 | Frost | High Order | 943.6 | Undead 939.1 / High Order | High Order (943.6) | 944.7 | -1.1 | 943.6 (+0.0%) |
| 23 | Rogue Seal Fate Swords | Undead | 938.7 | Undead / Night Elf 937.6 | Undead (938.7) | 957.0 | -18.3 | 938.7 (+0.0%) |
| 24 | Rogue Combat Daggers | Gnome | 936.6 | Undead 936.0 / Gnome | Undead (936.0) | 946.6 | -10.6 | 936.6 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 904.4 | Undead / Gnome 901.0 | Undead (904.4) | 920.7 | -16.3 | 904.4 (+0.0%) |
| 26 | Rogue Subtlety | Night Elf | 872.0 | Undead 871.5 / Night Elf | Night Elf (872.0) | 872.2 | -0.2 | 866.6 (+0.6%) |
| 27 | Rogue Mutilate | Undead | 865.7 | Undead / Gnome 862.4 | Undead (865.7) | 866.1 | -0.4 | 865.7 (+0.0%) |
| 28 | Smite | Undead | 781.0 | Undead / Gnome 756.6 | Undead (781.0) | 781.0 | +0.0 | 781.0 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Night Elf | 862.2 | 861.5 (at Night Elf 862.2) | 862.2 |
| hunter__beast-mastery-tallstrider | Orc | 1056.9 | 1057.1 (at Orc 1056.9) | 1126.8 |
| hunter__beast-mastery-wolf | Orc | 1065.7 | 1065.6 (at Orc 1065.7) | 1141.8 |
| hunter__marksmanship-tallstrider | Night Elf | 1175.4 | 1173.8 (at Orc 1173.6) | 1205.1 |
| hunter__marksmanship-wolf | Night Elf | 1179.2 | 1179.4 (at Orc 1178.0) | 1211.3 |
| hunter__survival-tallstrider | Orc | 983.2 | 982.5 (at Orc 983.2) | 1002.0 |
| hunter__survival-wolf | Orc | 990.3 | 989.1 (at Orc 990.3) | 1011.8 |
| paladin__level_60_shock_ret | Undead | 1010.7 | 1009.9 (at Undead 1010.7) | 1010.7 |
| paladin__level_60_sub_holy | Undead | 1011.9 | 1011.6 (at Undead 1011.9) | 1011.9 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 960.0 | 959.6 (at Windshaper 960.0) | 960.0 |
| shaman__enhancement-imp-gw | Orc | 1067.0 | 1066.3 (at Orc 1067.0) | 1067.0 |
| shaman__enhancement-mana-tide | Orc | 978.1 | 977.2 (at Orc 978.1) | 978.1 |
| shaman__enhancement-water-shield | Orc | 1027.8 | 1025.7 (at Orc 1027.8) | 1027.8 |
| warlock__affliction_shadow_bolt | Orc | 1015.8 | 1015.6 (at Orc 1015.8) | 1015.8 |

Top over bottom: 1.65x

- Pass 45 (5f20dfdf4, 2026-11-17). Beast Mastery -5.6% (pet white swings), Marksmanship -2.6%, Survival -2.2%, Lone Wolf (no pet) unchanged; Fury 2H +0.7%, Fury +0.9%, Arms +0.9%; Subtlety +0.6%. No other class moved, so nothing leaked from the sim/core changes (an accessor and ItemSetOf).
- Ranking: Arms 9th -> 8th (over Affliction), Survival 14th -> 15th (under Ret). Top over bottom 1.65x.
- Gear: audit1b 19/19 PASS. Best race = report race within noise (MM Night Elf over Orc +0.6, Subtlety Night Elf over Undead +0.5).
- Published: builds.json and the metas lag the 20 moved builds (BM -80, MM -53, Survival -22, warriors +8 to +10): results-20261104-2, needs the re-sim. The older meta lags (Affliction +37, rogues, Fire) are unchanged (results-20261104-1/-2).

</details>

<details><summary>Previous §1 (25ce81d, 2026-11-15)</summary>

**Table at master 25ce81d:** Windfury Totem rolls on every landed main hand melee hit, white or special (9ec69044f, f1ab9ccd1, standards 17, Blizzard's Nov 13 hotfixes); Judgement of Command melee again (6ce77e5ef, user ruling); Two-Handed Weapon Specialization's Holy part follows the defense type (baa363615); re-tunes for Arms, Enhancement, Feral and Ret; Imp Firebolt ranks and Dawn items (78c395984); DPS Report re-sim of 30 builds (2694dc2ed); client 1.60.1.70938; full re-sweep 2026-11-15, pass 43)

5000 iterations, seed 1, preset rotation and gear at every race, on the 25ce81d requests and the loop's 25ce81d CLI. "Before" is the 70ea588 table. "Report's published" is the req meta's published.dps; builds.json matches the loop's 5k run of master within 1.5 on all 68 builds.

Still current at f30078d (pass 44, 2026-11-16): the item database pulls and Nov 13 hotfixes change no item or enchant any DPS request uses, the `sim_concurrent.go` change only loads a player's own database once, and the warrior default moved to two-hand Fury (metas and presets only, user ruling 2026-11-15). The loop's 20k run of f30078d matches this table at the report race on all 43 base builds within 2.1 (5k-vs-20k noise). No re-sweep; no new finding.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (70ea588) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1291.8 | Windshaper 1286.7 / Night Elf | Night Elf (1291.8) | 1313.7 | -21.9 | 1291.8 (+0.0%) |
| 2 | Marksmanship | Night Elf | 1235.0 | Orc 1234.7 / Night Elf | Orc (1234.7) | 1254.3 | -19.6 | 1235.0 (+0.0%) |
| 3 | Feral | Night Elf | 1186.0 | Windshaper 1168.5 / Night Elf | Night Elf (1186.0) | 1185.9 | +0.1 | 1156.5 (+2.6%) |
| 4 | Beast Mastery | Orc | 1182.0 | Orc / Night Elf 1176.2 | Orc (1182.0) | 1195.6 | -13.6 | 1182.0 (+0.0%) |
| 5 | Fury (two-hand) | Orc | 1103.6 | Orc / Night Elf 1097.8 | Orc (1103.6) | 1103.0 | +0.6 | 1032.0 (+6.9%) |
| 6 | Fury (dual wield) | Orc | 1092.8 | Orc / Night Elf 1086.8 | Orc (1092.8) | 1092.8 | +0.0 | 1050.2 (+4.1%) |
| 7 | Enhancement | Orc | 1081.1 | Orc / Dwarf 1071.6 | Orc (1081.1) | 1080.0 | +1.1 | 1054.1 (+2.6%) |
| 8 | Affliction | Undead | 1071.1 | Undead / Human 1067.5 | Undead (1071.1) | 1034.1 | +37.0 | 1071.1 (+0.0%) |
| 9 | Arms | Orc | 1069.5 | Orc / Night Elf 1065.2 | Orc (1069.5) | 1069.3 | +0.2 | 1041.7 (+2.7%) |
| 10 | Frostfire | Human | 1065.7 | Undead 1058.3 / Human | Human (1065.7) | 1064.3 | +1.4 | 1065.7 (+0.0%) |
| 11 | Destruction | Orc | 1063.2 | Orc / Human 1060.8 | Orc (1063.2) | 1063.4 | -0.2 | 1063.2 (+0.0%) |
| 12 | Demonology | Orc | 1055.3 | Orc / Human 1051.7 | Orc (1055.3) | 1053.9 | +1.4 | 1055.3 (+0.0%) |
| 13 | Fire | Gnome | 1054.2 | Undead 1051.1 / Gnome | Human (1053.8) | 1057.9 | -4.1 | 1054.2 (+0.0%) |
| 14 | Survival | Orc | 1035.2 | Orc / High Order 1027.5 | Orc (1035.2) | 1034.6 | +0.6 | 1014.8 (+2.0%) |
| 15 | Retribution | Undead | 1024.2 | Undead / Human 1018.8 | Undead (1024.2) | 1023.0 | +1.2 | 983.8 (+4.1%) |
| 16 | Destruction Fire | Undead | 997.9 | Undead / Human 993.3 | Undead (997.9) | 996.7 | +1.2 | 997.9 (+0.0%) |
| 17 | Elemental | Windshaper | 977.4 | Windshaper / Dwarf 963.1 | Windshaper (977.4) | 976.9 | +0.5 | 977.4 (+0.0%) |
| 18 | Arcane | Gnome | 963.6 | Undead 959.5 / Gnome | Gnome (963.6) | 962.3 | +1.3 | 963.6 (+0.0%) |
| 19 | Balance | Night Elf | 952.1 | Tauren 940.9 / Night Elf | Night Elf (952.1) | 952.2 | -0.1 | 952.1 (+0.0%) |
| 20 | Shadow | Undead | 948.6 | Undead / Human 945.4 | Undead (948.6) | 948.7 | -0.1 | 948.6 (+0.0%) |
| 21 | Rogue Combat Swords | Undead | 943.9 | Undead / Gnome 941.0 | Undead (943.9) | 963.5 | -19.6 | 943.9 (+0.0%) |
| 22 | Frost | High Order | 943.6 | Undead 939.1 / High Order | High Order (943.6) | 944.7 | -1.1 | 943.6 (+0.0%) |
| 23 | Rogue Seal Fate Swords | Undead | 938.7 | Undead / Night Elf 937.6 | Undead (938.7) | 957.0 | -18.3 | 938.7 (+0.0%) |
| 24 | Rogue Combat Daggers | Gnome | 936.6 | Undead 936.0 / Gnome | Undead (936.0) | 946.6 | -10.6 | 936.6 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 904.4 | Undead / Gnome 901.0 | Undead (904.4) | 920.7 | -16.3 | 904.4 (+0.0%) |
| 26 | Rogue Subtlety | Night Elf | 866.6 | Undead 864.0 / Night Elf | Night Elf (866.6) | 866.8 | -0.2 | 863.4 (+0.4%) |
| 27 | Rogue Mutilate | Undead | 865.7 | Undead / Gnome 862.4 | Undead (865.7) | 866.1 | -0.4 | 865.7 (+0.0%) |
| 28 | Smite | Undead | 781.0 | Undead / Gnome 756.6 | Undead (781.0) | 781.0 | +0.0 | 781.0 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Night Elf | 862.2 | 861.5 (at Night Elf 862.2) | 862.2 |
| hunter__beast-mastery-tallstrider | Orc | 1126.8 | 1136.9 (at Orc 1126.8) | 1126.8 |
| hunter__beast-mastery-wolf | Orc | 1141.8 | 1150.5 (at Orc 1141.8) | 1141.8 |
| hunter__marksmanship-tallstrider | Night Elf | 1205.1 | 1220.9 (at Orc 1203.6) | 1205.1 |
| hunter__marksmanship-wolf | Night Elf | 1211.3 | 1228.3 (at Orc 1210.3) | 1211.3 |
| hunter__survival-tallstrider | Orc | 1002.0 | 1001.8 (at Orc 1002.0) | 981.9 |
| hunter__survival-wolf | Orc | 1011.8 | 1011.1 (at Orc 1011.8) | 991.3 |
| paladin__level_60_shock_ret | Undead | 1010.7 | 1009.9 (at Undead 1010.7) | 970.4 |
| paladin__level_60_sub_holy | Undead | 1011.9 | 1011.6 (at Undead 1011.9) | 974.3 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 960.0 | 959.6 (at Windshaper 960.0) | 960.0 |
| shaman__enhancement-imp-gw | Orc | 1067.0 | 1066.3 (at Orc 1067.0) | 1040.9 |
| shaman__enhancement-mana-tide | Orc | 978.1 | 977.2 (at Orc 978.1) | 951.5 |
| shaman__enhancement-water-shield | Orc | 1027.8 | 1025.7 (at Orc 1027.8) | 1000.1 |
| warlock__affliction_shadow_bolt | Orc | 1015.8 | 1015.6 (at Orc 1015.8) | 1015.8 |

Top over bottom: 1.65x

- Pass 43 (25ce81d, 2026-11-15). Every move is a melee build under the new Windfury Totem rule plus its own re-tune: Fury 2H +71.6 (+6.9%), Fury +42.6, Ret +40.4 (Shock Ret +40.3, sub-Holy +37.6), Feral +29.5, Arms +27.8, Enhancement +27.0 (variants +26-28), Survival +20.4 (variants +20), Subtlety +3.2 (Hemorrhage now rolls; the other rogue strikes already did). Every caster, hunter ranged build and the five other rogue builds are identical to 70ea588, so no shared leak. report_hashes.txt moves exactly these 30 requests.
- Ranking: Feral 4th -> 3rd, Fury 2H 9th -> 5th, Ret 17th -> 15th, Survival 15th -> 14th. Top over bottom 1.65x (unchanged).
- Symmetry: the rule is in sim/core (any MH melee hit except seal procs and extra attacks); each melee spec's totem-gate was searched (Arms and Feral took it, Enhancement holds Stormstrike for Windfury Weapon instead, Fury lost with it).
- Gear: audit1b 19/19 PASS. Best race = report race everywhere within noise (MM Orc vs Night Elf +0.3, Fire Human vs Gnome +0.4, Combat Daggers Undead vs Gnome +0.6).
- Published: builds.json is current; metas still lag for Affliction (+37.0), the hunter ranged builds (-13.6 to -21.9), four rogues (-10.6 to -19.6) and Fire (-4.1): results-20261104-1/-2 pattern, not refiled.

</details>

<details><summary>Previous §1 (70ea588, 2026-11-15)</summary>

### 1 (superseded 2026-11-15, 25ce81d) Cross-spec table (master 70ea588: Ferocious Bite refunds 80% of its 35 Energy when avoided and Sharpened Claws adds spell crit (0cc2c3c8b); Feral re-sim (8c75031e2); client 1.60.1.70938; pass 42: druid rows re-swept, every other build's code and report hash unchanged since the 1bf5feb full sweep)

5000 iterations, seed 1, preset rotation and gear at every race, on the 70ea588 requests and the loop's 70ea588 CLI for the druid rows; the other rows are the 1bf5feb sweep (no code they run changed). "Before" is the 1bf5feb table. "Report's published" is the req meta's published.dps; builds.json matches the loop's 20k run within 1.5 on all 68 builds (results).

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (1bf5feb) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1291.8 | Windshaper 1286.7 / Night Elf | Night Elf (1291.8) | 1313.7 | -21.9 | 1291.8 (+0.0%) |
| 2 | Marksmanship | Night Elf | 1235.0 | Orc 1234.7 / Night Elf | Orc (1234.7) | 1254.3 | -19.6 | 1235.0 (+0.0%) |
| 3 | Beast Mastery | Orc | 1182.0 | Orc / Night Elf 1176.2 | Orc (1182.0) | 1195.6 | -13.6 | 1182.0 (+0.0%) |
| 4 | Feral | Night Elf | 1156.5 | Windshaper 1138.9 / Night Elf | Night Elf (1156.5) | 1139.0 | +17.5 | 1153.8 (+0.2%) |
| 5 | Affliction | Undead | 1071.1 | Undead / Human 1067.5 | Undead (1071.1) | 1034.1 | +37.0 | 1071.1 (+0.0%) |
| 6 | Frostfire | Human | 1065.7 | Undead 1058.3 / Human | Human (1065.7) | 1064.3 | +1.4 | 1065.7 (+0.0%) |
| 7 | Destruction | Orc | 1063.2 | Orc / Human 1060.8 | Orc (1063.2) | 1063.4 | -0.2 | 1063.2 (+0.0%) |
| 8 | Demonology | Orc | 1055.3 | Orc / Human 1051.7 | Orc (1055.3) | 1053.9 | +1.4 | 1055.3 (+0.0%) |
| 9 | Fire | Gnome | 1054.2 | Undead 1051.1 / Gnome | Human (1053.8) | 1057.9 | -4.1 | 1054.2 (+0.0%) |
| 10 | Enhancement | Orc | 1054.1 | Orc / Dwarf 1046.6 | Orc (1054.1) | 1053.8 | +0.3 | 1054.1 (+0.0%) |
| 11 | Fury (dual wield) | Orc | 1050.2 | Orc / High Order 1044.7 | Orc (1050.2) | 1136.0 | -85.8 | 1050.2 (+0.0%) |
| 12 | Arms | Orc | 1041.7 | Orc / Night Elf 1039.4 | Orc (1041.7) | 1088.0 | -46.3 | 1041.7 (+0.0%) |
| 13 | Fury (two-hand) | Orc | 1032.0 | Orc / Night Elf 1025.1 | Orc (1032.0) | 1151.0 | -119.0 | 1032.0 (+0.0%) |
| 14 | Survival | Orc | 1014.8 | Orc / High Order 1007.0 | Orc (1014.8) | 1041.2 | -26.4 | 1014.8 (+0.0%) |
| 15 | Destruction Fire | Undead | 997.9 | Undead / Human 993.3 | Undead (997.9) | 996.7 | +1.2 | 997.9 (+0.0%) |
| 16 | Retribution | Undead | 983.8 | Undead / Human 979.3 | Undead (983.8) | 983.6 | +0.2 | 983.8 (+0.0%) |
| 17 | Elemental | Windshaper | 977.4 | Windshaper / Dwarf 963.1 | Windshaper (977.4) | 976.9 | +0.5 | 977.4 (+0.0%) |
| 18 | Arcane | Gnome | 963.6 | Undead 959.5 / Gnome | Gnome (963.6) | 962.3 | +1.3 | 963.6 (+0.0%) |
| 19 | Balance | Night Elf | 952.1 | Tauren 940.9 / Night Elf | Night Elf (952.1) | 952.2 | -0.1 | 952.1 (+0.0%) |
| 20 | Shadow | Undead | 948.6 | Undead / Human 945.4 | Undead (948.6) | 948.7 | -0.1 | 948.6 (+0.0%) |
| 21 | Rogue Combat Swords | Undead | 943.9 | Undead / Gnome 941.0 | Undead (943.9) | 963.5 | -19.6 | 943.9 (+0.0%) |
| 22 | Frost | High Order | 943.6 | Undead 939.1 / High Order | High Order (943.6) | 944.7 | -1.1 | 943.6 (+0.0%) |
| 23 | Rogue Seal Fate Swords | Undead | 938.7 | Undead / Night Elf 937.6 | Undead (938.7) | 957.0 | -18.3 | 938.7 (+0.0%) |
| 24 | Rogue Combat Daggers | Gnome | 936.6 | Undead 936.0 / Gnome | Undead (936.0) | 946.6 | -10.6 | 936.6 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 904.4 | Undead / Gnome 901.0 | Undead (904.4) | 920.7 | -16.3 | 904.4 (+0.0%) |
| 26 | Rogue Mutilate | Undead | 865.7 | Undead / Gnome 862.4 | Undead (865.7) | 866.1 | -0.4 | 865.7 (+0.0%) |
| 27 | Rogue Subtlety | Night Elf | 863.4 | Undead 860.8 / Night Elf | Night Elf (863.4) | 881.7 | -18.3 | 863.4 (+0.0%) |
| 28 | Smite | Undead | 781.0 | Undead / Gnome 756.6 | Undead (781.0) | 781.0 | +0.0 | 781.0 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Night Elf | 862.2 | 861.5 (at Night Elf 862.2) | 862.2 |
| hunter__beast-mastery-tallstrider | Orc | 1126.8 | 1136.9 (at Orc 1126.8) | 1126.8 |
| hunter__beast-mastery-wolf | Orc | 1141.8 | 1150.5 (at Orc 1141.8) | 1141.8 |
| hunter__marksmanship-tallstrider | Night Elf | 1205.1 | 1220.9 (at Orc 1203.6) | 1205.1 |
| hunter__marksmanship-wolf | Night Elf | 1211.3 | 1228.3 (at Orc 1210.3) | 1211.3 |
| hunter__survival-tallstrider | Orc | 981.9 | 1007.4 (at Orc 981.9) | 981.9 |
| hunter__survival-wolf | Orc | 991.3 | 1014.5 (at Orc 991.3) | 991.3 |
| paladin__level_60_shock_ret | Undead | 970.4 | 969.3 (at Undead 970.4) | 970.4 |
| paladin__level_60_sub_holy | Undead | 974.3 | 973.9 (at Undead 974.3) | 974.3 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 960.0 | 959.6 (at Windshaper 960.0) | 960.0 |
| shaman__enhancement-imp-gw | Orc | 1040.9 | 1040.4 (at Orc 1040.9) | 1040.9 |
| shaman__enhancement-mana-tide | Windshaper | 951.5 | 951.9 (at Orc 951.4) | 951.5 |
| shaman__enhancement-water-shield | Windshaper | 1000.1 | 1000.0 (at Orc 999.7) | 1000.1 |
| warlock__affliction_shadow_bolt | Orc | 1015.8 | 1015.6 (at Orc 1015.8) | 1015.8 |

Top over bottom: 1.65x

- Pass 42 (70ea588, 2026-11-15). Only druid code changed (0cc2c3c8b). Feral +2.7 (1153.8 -> 1156.5, +0.2%; the commit's 20k re-sim says +2.5), still 4th; its races keep their order. Balance and Balance Wrath identical (Sharpened Claws is feral-form only). report_hashes.txt moves only the two feral builds: no shared leak. The 80% refund now matches Rip, Claw, Shred and the rogue finishers (Eviscerate, Rupture). audit1b.py 19/19 PASS.
- Published: Feral meta still 1139.0 (+17.5); builds.json carries the re-sim. Other metas' gaps unchanged (results-20261104-1/-2, -20261112-1).

</details>

<details><summary>Previous §1 (1bf5feb, 2026-11-14)</summary>

### 1 (superseded 2026-11-15, 70ea588) Cross-spec table (master 1bf5feb: Enhancement re-sim after the Nov 13 log audit (760d4c1e5): Imp GW on the hit-1 gear set, Water Shield's Stormstrike after Flame Shock; stat weights step attributes by 10 (2745da6ce, weights only); item database for in-game reveals (668c7bc40); client 1.60.1.70938; full re-sweep 2026-11-14, pass 41)

5000 iterations, seed 1, preset rotation and gear at every race, on the 1bf5feb requests and the loop's 1bf5feb CLI. "Before" is the 3a86d4a table. "Report's published" is the req meta's published.dps; builds.json matches the loop's 20k run within 1.5 on all 68 builds (results).

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (3a86d4a) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1291.8 | Windshaper 1286.7 / Night Elf | Night Elf (1291.8) | 1313.7 | -21.9 | 1291.8 (+0.0%) |
| 2 | Marksmanship | Night Elf | 1235.0 | Orc 1234.7 / Night Elf | Orc (1234.7) | 1254.3 | -19.6 | 1235.0 (+0.0%) |
| 3 | Beast Mastery | Orc | 1182.0 | Orc / Night Elf 1176.2 | Orc (1182.0) | 1195.6 | -13.6 | 1182.0 (+0.0%) |
| 4 | Feral | Night Elf | 1153.8 | Windshaper 1136.2 / Night Elf | Night Elf (1153.8) | 1139.0 | +14.8 | 1153.8 (+0.0%) |
| 5 | Affliction | Undead | 1071.1 | Undead / Human 1067.5 | Undead (1071.1) | 1034.1 | +37.0 | 1071.1 (+0.0%) |
| 6 | Frostfire | Human | 1065.7 | Undead 1058.3 / Human | Human (1065.7) | 1064.3 | +1.4 | 1065.7 (+0.0%) |
| 7 | Destruction | Orc | 1063.2 | Orc / Human 1060.8 | Orc (1063.2) | 1063.4 | -0.2 | 1063.2 (+0.0%) |
| 8 | Demonology | Orc | 1055.3 | Orc / Human 1051.7 | Orc (1055.3) | 1053.9 | +1.4 | 1055.3 (+0.0%) |
| 9 | Fire | Gnome | 1054.2 | Undead 1051.1 / Gnome | Human (1053.8) | 1057.9 | -4.1 | 1054.2 (+0.0%) |
| 10 | Enhancement | Orc | 1054.1 | Orc / Dwarf 1046.6 | Orc (1054.1) | 1053.8 | +0.3 | 1054.1 (+0.0%) |
| 11 | Fury (dual wield) | Orc | 1050.2 | Orc / High Order 1044.7 | Orc (1050.2) | 1136.0 | -85.8 | 1050.2 (+0.0%) |
| 12 | Arms | Orc | 1041.7 | Orc / Night Elf 1039.4 | Orc (1041.7) | 1088.0 | -46.3 | 1041.7 (+0.0%) |
| 13 | Fury (two-hand) | Orc | 1032.0 | Orc / Night Elf 1025.1 | Orc (1032.0) | 1151.0 | -119.0 | 1032.0 (+0.0%) |
| 14 | Survival | Orc | 1014.8 | Orc / High Order 1007.0 | Orc (1014.8) | 1041.2 | -26.4 | 1014.8 (+0.0%) |
| 15 | Destruction Fire | Undead | 997.9 | Undead / Human 993.3 | Undead (997.9) | 996.7 | +1.2 | 997.9 (+0.0%) |
| 16 | Retribution | Undead | 983.8 | Undead / Human 979.3 | Undead (983.8) | 983.6 | +0.2 | 983.8 (+0.0%) |
| 17 | Elemental | Windshaper | 977.4 | Windshaper / Dwarf 963.1 | Windshaper (977.4) | 976.9 | +0.5 | 977.4 (+0.0%) |
| 18 | Arcane | Gnome | 963.6 | Undead 959.5 / Gnome | Gnome (963.6) | 962.3 | +1.3 | 963.6 (+0.0%) |
| 19 | Balance | Night Elf | 952.1 | Tauren 940.9 / Night Elf | Night Elf (952.1) | 952.2 | -0.1 | 952.1 (+0.0%) |
| 20 | Shadow | Undead | 948.6 | Undead / Human 945.4 | Undead (948.6) | 948.7 | -0.1 | 948.6 (+0.0%) |
| 21 | Rogue Combat Swords | Undead | 943.9 | Undead / Gnome 941.0 | Undead (943.9) | 963.5 | -19.6 | 943.9 (+0.0%) |
| 22 | Frost | High Order | 943.6 | Undead 939.1 / High Order | High Order (943.6) | 944.7 | -1.1 | 943.6 (+0.0%) |
| 23 | Rogue Seal Fate Swords | Undead | 938.7 | Undead / Night Elf 937.6 | Undead (938.7) | 957.0 | -18.3 | 938.7 (+0.0%) |
| 24 | Rogue Combat Daggers | Gnome | 936.6 | Undead 936.0 / Gnome | Undead (936.0) | 946.6 | -10.6 | 936.6 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 904.4 | Undead / Gnome 901.0 | Undead (904.4) | 920.7 | -16.3 | 904.4 (+0.0%) |
| 26 | Rogue Mutilate | Undead | 865.7 | Undead / Gnome 862.4 | Undead (865.7) | 866.1 | -0.4 | 865.7 (+0.0%) |
| 27 | Rogue Subtlety | Night Elf | 863.4 | Undead 860.8 / Night Elf | Night Elf (863.4) | 881.7 | -18.3 | 863.4 (+0.0%) |
| 28 | Smite | Undead | 781.0 | Undead / Gnome 756.6 | Undead (781.0) | 781.0 | +0.0 | 781.0 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Night Elf | 862.2 | 861.5 (at Night Elf 862.2) | 862.2 |
| hunter__beast-mastery-tallstrider | Orc | 1126.8 | 1136.9 (at Orc 1126.8) | 1126.8 |
| hunter__beast-mastery-wolf | Orc | 1141.8 | 1150.5 (at Orc 1141.8) | 1141.8 |
| hunter__marksmanship-tallstrider | Night Elf | 1205.1 | 1220.9 (at Orc 1203.6) | 1205.1 |
| hunter__marksmanship-wolf | Night Elf | 1211.3 | 1228.3 (at Orc 1210.3) | 1211.3 |
| hunter__survival-tallstrider | Orc | 981.9 | 1007.4 (at Orc 981.9) | 981.9 |
| hunter__survival-wolf | Orc | 991.3 | 1014.5 (at Orc 991.3) | 991.3 |
| paladin__level_60_shock_ret | Undead | 970.4 | 969.3 (at Undead 970.4) | 970.4 |
| paladin__level_60_sub_holy | Undead | 974.3 | 973.9 (at Undead 974.3) | 974.3 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 960.0 | 959.6 (at Windshaper 960.0) | 960.0 |
| shaman__enhancement-imp-gw | Orc | 1040.9 | 1040.4 (at Orc 1040.9) | 1038.3 |
| shaman__enhancement-mana-tide | Windshaper | 951.5 | 951.9 (at Orc 951.4) | 951.5 |
| shaman__enhancement-water-shield | Windshaper | 1000.1 | 1000.0 (at Orc 999.7) | 1000.1 |
| warlock__affliction_shadow_bolt | Orc | 1015.8 | 1015.6 (at Orc 1015.8) | 1015.8 |

Top over bottom: 1.65x

- Pass 41 (1bf5feb, 2026-11-14, full re-sweep). Only two sweep lines moved: Enhancement imp-gw +2.6 (1038.3 -> 1040.9, the hit-1 regear, matching the presets.ts note's +1.2 to +2.6) and water-shield within noise (Windshaper 1000.1, Orc 999.7: a 0.4 tie). No shared leak from statweight.go or the database. audit1b.py 19/19 PASS.
- Published: the four Enhancement metas now match the sweep (within 0.4). Other metas' gaps unchanged (warriors -46 to -119, Affliction +37, hunters, rogues, feral; results-20261104-1/-2, -20261112-1).

</details>


<details><summary>Previous §1 (3a86d4a, 2026-11-13)</summary>

### 1 (superseded 2026-11-14, 1bf5feb) Cross-spec table (master 3a86d4a: Windfury Weapon attacks roll Windfury Totem under Forever (c7a99fa49, Nov 13 log), Flametongue Weapon rank 6 cut 5.5 (4c4790e3e), Frightskull Shaft 3.9 PPM and 15 x 7 disease, oil proc IDs; client 1.60.1.70938; full re-sweep 2026-11-13, pass 40)

5000 iterations, seed 1, preset rotation and gear at every race, on the 3a86d4a requests and the loop's 3a86d4a CLI. "Before" is the 97da1cc table. "Report's published" is the req meta's published.dps.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (97da1cc) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1291.8 | Windshaper 1286.7 / Night Elf | Night Elf (1291.8) | 1313.7 | -21.9 | 1291.8 (+0.0%) |
| 2 | Marksmanship | Night Elf | 1235.0 | Orc 1234.7 / Night Elf | Orc (1234.7) | 1254.3 | -19.6 | 1235.0 (+0.0%) |
| 3 | Beast Mastery | Orc | 1182.0 | Orc / Night Elf 1176.2 | Orc (1182.0) | 1195.6 | -13.6 | 1182.0 (+0.0%) |
| 4 | Feral | Night Elf | 1153.8 | Windshaper 1136.2 / Night Elf | Night Elf (1153.8) | 1139.0 | +14.8 | 1153.8 (+0.0%) |
| 5 | Affliction | Undead | 1071.1 | Undead / Human 1067.5 | Undead (1071.1) | 1034.1 | +37.0 | 1071.1 (+0.0%) |
| 6 | Frostfire | Human | 1065.7 | Undead 1058.3 / Human | Human (1065.7) | 1064.3 | +1.4 | 1065.7 (+0.0%) |
| 7 | Destruction | Orc | 1063.2 | Orc / Human 1060.8 | Orc (1063.2) | 1063.4 | -0.2 | 1063.2 (+0.0%) |
| 8 | Demonology | Orc | 1055.3 | Orc / Human 1051.7 | Orc (1055.3) | 1053.9 | +1.4 | 1055.3 (+0.0%) |
| 9 | Fire | Gnome | 1054.2 | Undead 1051.1 / Gnome | Human (1053.8) | 1057.9 | -4.1 | 1054.2 (+0.0%) |
| 10 | Enhancement | Orc | 1054.1 | Orc / Dwarf 1046.6 | Orc (1054.1) | 1030.6 | +23.5 | 1030.7 (+2.3%) |
| 11 | Fury (dual wield) | Orc | 1050.2 | Orc / High Order 1044.7 | Orc (1050.2) | 1136.0 | -85.8 | 1050.2 (+0.0%) |
| 12 | Arms | Orc | 1041.7 | Orc / Night Elf 1039.4 | Orc (1041.7) | 1088.0 | -46.3 | 1041.7 (+0.0%) |
| 13 | Fury (two-hand) | Orc | 1032.0 | Orc / Night Elf 1025.1 | Orc (1032.0) | 1151.0 | -119.0 | 1032.0 (+0.0%) |
| 14 | Survival | Orc | 1014.8 | Orc / High Order 1007.0 | Orc (1014.8) | 1041.2 | -26.4 | 1014.8 (+0.0%) |
| 15 | Destruction Fire | Undead | 997.9 | Undead / Human 993.3 | Undead (997.9) | 996.7 | +1.2 | 997.9 (+0.0%) |
| 16 | Retribution | Undead | 983.8 | Undead / Human 979.3 | Undead (983.8) | 983.6 | +0.2 | 983.8 (+0.0%) |
| 17 | Elemental | Windshaper | 977.4 | Windshaper / Dwarf 963.1 | Windshaper (977.4) | 976.9 | +0.5 | 977.4 (+0.0%) |
| 18 | Arcane | Gnome | 963.6 | Undead 959.5 / Gnome | Gnome (963.6) | 962.3 | +1.3 | 963.6 (+0.0%) |
| 19 | Balance | Night Elf | 952.1 | Tauren 940.9 / Night Elf | Night Elf (952.1) | 952.2 | -0.1 | 952.1 (+0.0%) |
| 20 | Shadow | Undead | 948.6 | Undead / Human 945.4 | Undead (948.6) | 948.7 | -0.1 | 948.6 (+0.0%) |
| 21 | Rogue Combat Swords | Undead | 943.9 | Undead / Gnome 941.0 | Undead (943.9) | 963.5 | -19.6 | 943.9 (+0.0%) |
| 22 | Frost | High Order | 943.6 | Undead 939.1 / High Order | High Order (943.6) | 944.7 | -1.1 | 943.6 (+0.0%) |
| 23 | Rogue Seal Fate Swords | Undead | 938.7 | Undead / Night Elf 937.6 | Undead (938.7) | 957.0 | -18.3 | 938.7 (+0.0%) |
| 24 | Rogue Combat Daggers | Gnome | 936.6 | Undead 936.0 / Gnome | Undead (936.0) | 946.6 | -10.6 | 936.6 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 904.4 | Undead / Gnome 901.0 | Undead (904.4) | 920.7 | -16.3 | 904.4 (+0.0%) |
| 26 | Rogue Mutilate | Undead | 865.7 | Undead / Gnome 862.4 | Undead (865.7) | 866.1 | -0.4 | 865.7 (+0.0%) |
| 27 | Rogue Subtlety | Night Elf | 863.4 | Undead 860.8 / Night Elf | Night Elf (863.4) | 881.7 | -18.3 | 863.4 (+0.0%) |
| 28 | Smite | Undead | 781.0 | Undead / Gnome 756.6 | Undead (781.0) | 781.0 | +0.0 | 781.0 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Night Elf | 862.2 | 861.5 (at Night Elf 862.2) | 862.2 |
| hunter__beast-mastery-tallstrider | Orc | 1126.8 | 1136.9 (at Orc 1126.8) | 1126.8 |
| hunter__beast-mastery-wolf | Orc | 1141.8 | 1150.5 (at Orc 1141.8) | 1141.8 |
| hunter__marksmanship-tallstrider | Night Elf | 1205.1 | 1220.9 (at Orc 1203.6) | 1205.1 |
| hunter__marksmanship-wolf | Night Elf | 1211.3 | 1228.3 (at Orc 1210.3) | 1211.3 |
| hunter__survival-tallstrider | Orc | 981.9 | 1007.4 (at Orc 981.9) | 981.9 |
| hunter__survival-wolf | Orc | 991.3 | 1014.5 (at Orc 991.3) | 991.3 |
| paladin__level_60_shock_ret | Undead | 970.4 | 969.3 (at Undead 970.4) | 970.4 |
| paladin__level_60_sub_holy | Undead | 974.3 | 973.9 (at Undead 974.3) | 974.3 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 960.0 | 959.6 (at Windshaper 960.0) | 960.0 |
| shaman__enhancement-imp-gw | Orc | 1038.3 | 1016.2 (at Orc 1038.3) | 1017.3 |
| shaman__enhancement-mana-tide | Windshaper | 951.5 | 930.0 (at Orc 951.4) | 931.1 |
| shaman__enhancement-water-shield | Orc | 1000.1 | 976.3 (at Orc 1000.1) | 977.0 |
| warlock__affliction_shadow_bolt | Orc | 1015.8 | 1015.6 (at Orc 1015.8) | 1015.8 |

Top over bottom: 1.65x

- Pass 40 (3a86d4a, 2026-11-13, full re-sweep). Only the four Enhancement builds moved (+20.3 to +23.4, +2.2% to +2.3%): Windfury Weapon's attacks now roll the totem (c7a99fa49) net of the rank 6 Flametongue cut (4c4790e3e). Enhancement 13th -> 10th, ahead of Fury DW, Arms and Fury 2H. Every other sweep line identical: no shared leak. audit1b.py 19/19 PASS.
- Published: Enhancement metas lag +22 to +23.5 (results-20261104-2 update; re-sim briefed in enh_1113). Other metas' gaps unchanged (results-20261104-1/-2).

</details>

<details><summary>Previous §1 (97da1cc, 2026-11-13)</summary>

### 1 (superseded 2026-11-13, 3a86d4a) Cross-spec table (master 97da1cc: Ret re-tunes after the Nov 11 Judgement hotfix (ec8ab9b3d), Unsealed Wrath and Volley hotfixes, extra attacks no longer roll Windfury Totem (a1a1a81bb, standards 17), item database for the Nov 11-12 reveals (97da1cca5), client 1.60.1.70938; full re-sweep 2026-11-13, pass 39)

5000 iterations, seed 1, preset rotation and gear at every race, on the 97da1cc requests and the loop's 97da1cc CLI. "Before" is the 71562a8 table. "Report's published" is the req meta's published.dps; ui/dps_report/data/builds.json matches the loop's 20k run within 1.5 on all 68 builds.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (71562a8) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1291.8 | Windshaper 1286.7 / Night Elf | Night Elf (1291.8) | 1313.7 | -21.9 | 1291.8 (+0.0%) |
| 2 | Marksmanship | Night Elf | 1235.0 | Orc 1234.7 / Night Elf | Orc (1234.7) | 1254.3 | -19.6 | 1235.0 (+0.0%) |
| 3 | Beast Mastery | Orc | 1182.0 | Orc / Night Elf 1176.2 | Orc (1182.0) | 1195.6 | -13.6 | 1182.0 (+0.0%) |
| 4 | Feral | Night Elf | 1153.8 | Windshaper 1136.2 / Night Elf | Night Elf (1153.8) | 1139.0 | +14.8 | 1153.8 (+0.0%) |
| 5 | Affliction | Undead | 1071.1 | Undead / Human 1067.5 | Undead (1071.1) | 1034.1 | +37.0 | 1071.1 (+0.0%) |
| 6 | Frostfire | Human | 1065.7 | Undead 1058.3 / Human | Human (1065.7) | 1064.3 | +1.4 | 1065.7 (+0.0%) |
| 7 | Destruction | Orc | 1063.2 | Orc / Human 1060.8 | Orc (1063.2) | 1063.4 | -0.2 | 1063.2 (+0.0%) |
| 8 | Demonology | Orc | 1055.3 | Orc / Human 1051.7 | Orc (1055.3) | 1053.9 | +1.4 | 1055.3 (+0.0%) |
| 9 | Fire | Gnome | 1054.2 | Undead 1051.1 / Gnome | Human (1053.8) | 1057.9 | -4.1 | 1054.2 (+0.0%) |
| 10 | Fury (dual wield) | Orc | 1050.2 | Orc / High Order 1044.7 | Orc (1050.2) | 1136.0 | -85.8 | 1050.2 (+0.0%) |
| 11 | Arms | Orc | 1041.7 | Orc / Night Elf 1039.4 | Orc (1041.7) | 1088.0 | -46.3 | 1041.7 (+0.0%) |
| 12 | Fury (two-hand) | Orc | 1032.0 | Orc / Night Elf 1025.1 | Orc (1032.0) | 1151.0 | -119.0 | 1032.0 (+0.0%) |
| 13 | Enhancement | Orc | 1030.7 | Orc / Dwarf 1024.2 | Orc (1030.7) | 1030.6 | +0.1 | 1030.7 (+0.0%) |
| 14 | Survival | Orc | 1014.8 | Orc / High Order 1007.0 | Orc (1014.8) | 1041.2 | -26.4 | 1013.9 (+0.1%) |
| 15 | Destruction Fire | Undead | 997.9 | Undead / Human 993.3 | Undead (997.9) | 996.7 | +1.2 | 997.9 (+0.0%) |
| 16 | Retribution | Undead | 983.8 | Undead / Human 979.3 | Undead (983.8) | 983.6 | +0.2 | 1004.6 (-2.1%) |
| 17 | Elemental | Windshaper | 977.4 | Windshaper / Dwarf 963.1 | Windshaper (977.4) | 976.9 | +0.5 | 977.4 (+0.0%) |
| 18 | Arcane | Gnome | 963.6 | Undead 959.5 / Gnome | Gnome (963.6) | 962.3 | +1.3 | 963.6 (+0.0%) |
| 19 | Balance | Night Elf | 952.1 | Tauren 940.9 / Night Elf | Night Elf (952.1) | 952.2 | -0.1 | 952.1 (+0.0%) |
| 20 | Shadow | Undead | 948.6 | Undead / Human 945.4 | Undead (948.6) | 948.7 | -0.1 | 948.6 (+0.0%) |
| 21 | Rogue Combat Swords | Undead | 943.9 | Undead / Gnome 941.0 | Undead (943.9) | 963.5 | -19.6 | 946.1 (-0.2%) |
| 22 | Frost | High Order | 943.6 | Undead 939.1 / High Order | High Order (943.6) | 944.7 | -1.1 | 943.6 (+0.0%) |
| 23 | Rogue Seal Fate Swords | Undead | 938.7 | Undead / Night Elf 937.6 | Undead (938.7) | 957.0 | -18.3 | 938.7 (+0.0%) |
| 24 | Rogue Combat Daggers | Gnome | 936.6 | Undead 936.0 / Gnome | Undead (936.0) | 946.6 | -10.6 | 936.6 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 904.4 | Undead / Gnome 901.0 | Undead (904.4) | 920.7 | -16.3 | 904.4 (+0.0%) |
| 26 | Rogue Mutilate | Undead | 865.7 | Undead / Gnome 862.4 | Undead (865.7) | 866.1 | -0.4 | 865.7 (+0.0%) |
| 27 | Rogue Subtlety | Night Elf | 863.4 | Undead 860.8 / Night Elf | Night Elf (863.4) | 881.7 | -18.3 | 863.6 (-0.0%) |
| 28 | Smite | Undead | 781.0 | Undead / Gnome 756.6 | Undead (781.0) | 781.0 | +0.0 | 781.0 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Night Elf | 862.2 | 861.5 (at Night Elf 862.2) | 862.2 |
| hunter__beast-mastery-tallstrider | Orc | 1126.8 | 1136.9 (at Orc 1126.8) | 1126.8 |
| hunter__beast-mastery-wolf | Orc | 1141.8 | 1150.5 (at Orc 1141.8) | 1141.8 |
| hunter__marksmanship-tallstrider | Night Elf | 1205.1 | 1220.9 (at Orc 1203.6) | 1205.1 |
| hunter__marksmanship-wolf | Night Elf | 1211.3 | 1228.3 (at Orc 1210.3) | 1211.3 |
| hunter__survival-tallstrider | Orc | 981.9 | 1007.4 (at Orc 981.9) | 981.1 |
| hunter__survival-wolf | Orc | 991.3 | 1014.5 (at Orc 991.3) | 990.4 |
| paladin__level_60_shock_ret | Undead | 970.4 | 969.3 (at Undead 970.4) | 963.9 |
| paladin__level_60_sub_holy | Undead | 974.3 | 973.9 (at Undead 974.3) | 993.5 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 960.0 | 959.6 (at Windshaper 960.0) | 960.0 |
| shaman__enhancement-imp-gw | Orc | 1017.3 | 1016.2 (at Orc 1017.3) | 1017.3 |
| shaman__enhancement-mana-tide | Orc | 931.1 | 930.0 (at Orc 931.1) | 931.1 |
| shaman__enhancement-water-shield | Orc | 977.0 | 976.3 (at Orc 977.0) | 977.0 |
| warlock__affliction_shadow_bolt | Orc | 1015.8 | 1015.6 (at Orc 1015.8) | 1015.8 |

Top over bottom: 1.65x

- Pass 39 (97da1cc, 2026-11-13, full re-sweep). Moved more than 1.5, all attributed:
  - Ret -20.8 (1004.6 -> 983.8, 15th -> 16th behind Destruction Fire), Sub-Holy -19.2, Shock Ret +6.5: the Ret re-tune (ec8ab9b3d), Unsealed Wrath (Nov 11 hotfix) and the extra-attack Windfury rule. Undead still best (Human -4.5). Paladin metas now match (f6b04b9e7).
  - Combat Swords -2.2: Sword Specialization swings no longer roll Windfury Totem (a1a1a81bb, sim/core `IsExtraAttack()`, applies to every class). Still the best rogue build.
  - Warriors, Enhancement, hunters (Volley hotfix) and casters unchanged. No shared leak. audit1b.py 19/19 PASS. Top over bottom 1.65x.
- Published: other metas still lag (Fury 2H -119, Fury -86, Arms -46, Affliction +37, Survival -26 ...); results-20261104-1/-2 cover it, not refiled.

</details>

<details><summary>Previous §1 (8306f1d / 71562a8, 2026-11-13)</summary>

### 1 (superseded 2026-11-13, 97da1cc) Cross-spec table (master 8306f1d: hunter pet swings at its owner's melee speed and autocast passes an ability short of focus (368b2e181, wowsims/forever logs, user go 2026-11-12); Rake's direct hit adds 6.5% of attack power (c380bbaef, user ruling 2026-11-12); full re-sweep 2026-11-12; pass 38 at 71562a8: Ret rows re-swept after ranged Judgement (f1c07e13a), every other build within 1.5 of this table in the loop's 20k run)

5000 iterations, seed 1, preset rotation and gear at every race, on the 8306f1d requests and the loop's 8306f1d CLI. "Before" is the a0b4d3b table. "Report's published" is the req meta's published.dps; ui/dps_report/data/builds.json matches current within 1.5 on all 68 builds.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (a0b4d3b) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1291.8 | Windshaper 1286.7 / Night Elf | Night Elf (1291.8) | 1313.7 | -21.9 | 1291.8 (+0.0%) |
| 2 | Marksmanship | Night Elf | 1235.0 | Orc 1234.7 / Night Elf | Orc (1234.7) | 1254.3 | -19.6 | 1233.0 (+0.2%) |
| 3 | Beast Mastery | Orc | 1182.0 | Orc / Night Elf 1176.2 | Orc (1182.0) | 1195.6 | -13.6 | 1174.7 (+0.6%) |
| 4 | Feral | Night Elf | 1153.8 | Windshaper 1136.2 / Night Elf | Night Elf (1153.8) | 1139.0 | +14.8 | 1124.4 (+2.6%) |
| 5 | Affliction | Undead | 1071.1 | Undead / Human 1067.5 | Undead (1071.1) | 1034.1 | +37.0 | 1071.1 (+0.0%) |
| 6 | Frostfire | Human | 1065.7 | Undead 1058.3 / Human | Human (1065.7) | 1064.3 | +1.4 | 1065.7 (+0.0%) |
| 7 | Destruction | Orc | 1063.2 | Orc / Human 1060.8 | Orc (1063.2) | 1063.4 | -0.2 | 1063.2 (+0.0%) |
| 8 | Demonology | Orc | 1055.3 | Orc / Human 1051.7 | Orc (1055.3) | 1053.9 | +1.4 | 1055.3 (+0.0%) |
| 9 | Fire | Gnome | 1054.2 | Undead 1051.1 / Gnome | Human (1053.8) | 1057.9 | -4.1 | 1054.2 (+0.0%) |
| 10 | Fury (dual wield) | Orc | 1050.2 | Orc / High Order 1044.7 | Orc (1050.2) | 1136.0 | -85.8 | 1050.2 (+0.0%) |
| 11 | Arms | Orc | 1041.7 | Orc / Night Elf 1039.4 | Orc (1041.7) | 1088.0 | -46.3 | 1041.7 (+0.0%) |
| 12 | Fury (two-hand) | Orc | 1032.0 | Orc / Night Elf 1025.1 | Orc (1032.0) | 1151.0 | -119.0 | 1032.0 (+0.0%) |
| 13 | Enhancement | Orc | 1030.7 | Orc / Dwarf 1024.2 | Orc (1030.7) | 1030.6 | +0.1 | 1030.7 (+0.0%) |
| 14 | Survival | Orc | 1013.9 | Orc / High Order 1006.5 | Orc (1013.9) | 1041.2 | -27.3 | 987.8 (+2.6%) |
| 15 | Retribution | Undead | 1004.6 | Undead / Human 1000.4 | Undead (1004.6) | 1092.1 | -87.5 | 1008.9 (-0.4%) |
| 16 | Destruction Fire | Undead | 997.9 | Undead / Human 993.3 | Undead (997.9) | 996.7 | +1.2 | 997.9 (+0.0%) |
| 17 | Elemental | Windshaper | 977.4 | Windshaper / Dwarf 963.1 | Windshaper (977.4) | 976.9 | +0.5 | 977.4 (+0.0%) |
| 18 | Arcane | Gnome | 963.6 | Undead 959.5 / Gnome | Gnome (963.6) | 962.3 | +1.3 | 963.6 (+0.0%) |
| 19 | Balance | Night Elf | 952.1 | Tauren 940.9 / Night Elf | Night Elf (952.1) | 952.2 | -0.1 | 952.1 (+0.0%) |
| 20 | Shadow | Undead | 948.6 | Undead / Human 945.4 | Undead (948.6) | 948.7 | -0.1 | 948.6 (+0.0%) |
| 21 | Rogue Combat Swords | Undead | 946.1 | Undead / Gnome 943.3 | Undead (946.1) | 963.5 | -17.4 | 946.1 (+0.0%) |
| 22 | Frost | High Order | 943.6 | Undead 939.1 / High Order | High Order (943.6) | 944.7 | -1.1 | 943.6 (+0.0%) |
| 23 | Rogue Seal Fate Swords | Undead | 938.7 | Undead / Night Elf 937.6 | Undead (938.7) | 957.0 | -18.3 | 938.7 (+0.0%) |
| 24 | Rogue Combat Daggers | Gnome | 936.6 | Undead 936.0 / Gnome | Undead (936.0) | 946.6 | -10.6 | 936.6 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 904.4 | Undead / Gnome 901.0 | Undead (904.4) | 920.7 | -16.3 | 904.4 (+0.0%) |
| 26 | Rogue Mutilate | Undead | 865.7 | Undead / Gnome 862.4 | Undead (865.7) | 866.1 | -0.4 | 865.7 (+0.0%) |
| 27 | Rogue Subtlety | Night Elf | 863.6 | Undead 860.6 / Night Elf | Night Elf (863.6) | 881.7 | -18.1 | 863.6 (+0.0%) |
| 28 | Smite | Undead | 781.0 | Undead / Gnome 756.6 | Undead (781.0) | 781.0 | +0.0 | 781.0 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Night Elf | 862.2 | 861.5 (at Night Elf 862.2) | 862.2 |
| hunter__beast-mastery-tallstrider | Orc | 1126.8 | 1136.9 (at Orc 1126.8) | 1117.0 |
| hunter__beast-mastery-wolf | Orc | 1141.8 | 1150.5 (at Orc 1141.8) | 1130.4 |
| hunter__marksmanship-tallstrider | Night Elf | 1205.1 | 1220.9 (at Orc 1203.6) | 1201.2 |
| hunter__marksmanship-wolf | Night Elf | 1211.3 | 1228.3 (at Orc 1210.3) | 1207.3 |
| hunter__survival-tallstrider | Orc | 981.1 | 1007.4 (at Orc 981.1) | 954.6 |
| hunter__survival-wolf | Orc | 990.4 | 1014.5 (at Orc 990.4) | 961.4 |
| paladin__level_60_shock_ret | Undead | 971.4 | 1030.2 (at Undead 971.4) | 971.4 |
| paladin__level_60_sub_holy | Undead | 999.1 | 1091.2 (at Undead 999.1) | 999.1 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 960.0 | 959.6 (at Windshaper 960.0) | 960.0 |
| shaman__enhancement-imp-gw | Orc | 1017.3 | 1016.2 (at Orc 1017.3) | 1017.3 |
| shaman__enhancement-mana-tide | Orc | 931.1 | 930.0 (at Orc 931.1) | 931.1 |
| shaman__enhancement-water-shield | Orc | 977.0 | 976.3 (at Orc 977.0) | 977.0 |
| warlock__affliction_shadow_bolt | Orc | 1015.8 | 1015.6 (at Orc 1015.8) | 1015.8 |


Top over bottom: 1.65x

- Pass 38 (71562a8, 2026-11-13, partial: only the Ret rows re-swept; the machine was shared with healer passes). Against this table, the loop's 20k master run moved only the three Ret builds:
  - Judgement is a ranged attack (f1c07e13a, Nov 11 hotfix): Ret -4.3, Shock Ret -7.5, Sub-Holy Ret -5.6 at 5k. Ret stays 15th, Undead stays best (Human -4.2).
  - Windfury re-tunes (8f5de1c87): Survival no Wing Clip mana floor (+1.2, noise), Fury Battle Shout duty +5; Combat Swords is the rogue default again, which resolves fairness-20261112-1.
  - builds.json (e9a8857e7) matches the 20k run within 1.5 on all 68 builds. audit1b.py 19/19 PASS. Tank and healer changes moved no DPS build.
- Pass 37 (8306f1d, 2026-11-12, full re-sweep). Only hunters with a pet and Feral moved, all attributed:
  - Hunter pet on the owner's melee speed plus autocast (368b2e181): Survival +26.1 (16th -> 14th, past Ret and Destruction Fire), BM +7.3, MM +2.0; variants +3.9 to +29.0. Lone Wolf identical. The core change is a hunter-only flag; warlock demons unchanged.
  - Rake's hit at 0.065 AP (c380bbaef): Feral +29.4 (+2.6%), still 4th.
- Published: builds.json is current (re-sims bff0169e4, 2b62e304a). 45 metas' published.dps still lag (Fury 2H -119, Ret -82, Affliction +37 ...); results-20261104-2 covers it, not refiled.
- Best race: report race best within noise (MM Night Elf +0.3, Combat Daggers Gnome +0.6, Fire Gnome +0.4; MM pet variants Night Elf +1.0 / +1.5 over their Orc). fairness-20261112-1 confirmed at 20k: Combat Swords 946.4 over default Daggers 936.2. Gear: audit1b.py 19/19 PASS. Top over bottom 1.65x.

</details>

<details><summary>Previous §1 (a0b4d3b, 2026-11-12)</summary>

### 1 (superseded 2026-11-12, 8306f1d) Cross-spec table (master a0b4d3b: Windfury Totem rolls on main hand abilities whose client spell needs a main hand weapon or comes on the next swing (a0b4d3be9, logs of Nov 6-11, standards 17 amended); Venom's +20% reaches Instant Poison (e2322baa1); defaults switched to each class's best 180 s build (7462c17c8); full re-sweep 2026-11-12)

5000 iterations, seed 1, preset rotation and gear at every race, on the a0b4d3b requests and the loop's a0b4d3b CLI. "Before" is the 707ae92 table.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (707ae92) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1291.8 | Windshaper 1286.7 / Night Elf | Night Elf (1291.8) | 1313.7 | -21.9 | 1291.8 (+0.0%) |
| 2 | Marksmanship | Night Elf | 1233.0 | Orc 1232.7 / Night Elf | Orc (1232.7) | 1254.3 | -21.6 | 1233.0 (+0.0%) |
| 3 | Beast Mastery | Orc | 1174.7 | Orc / Night Elf 1168.8 | Orc (1174.7) | 1195.6 | -20.9 | 1174.7 (+0.0%) |
| 4 | Feral | Night Elf | 1124.4 | Windshaper 1106.9 / Night Elf | Night Elf (1124.4) | 1139.0 | -14.6 | 1124.4 (+0.0%) |
| 5 | Affliction | Undead | 1071.1 | Undead / Human 1067.5 | Undead (1071.1) | 1034.1 | +37.0 | 1071.1 (+0.0%) |
| 6 | Frostfire | Human | 1065.7 | Undead 1058.3 / Human | Human (1065.7) | 1064.3 | +1.4 | 1065.7 (+0.0%) |
| 7 | Destruction | Orc | 1063.2 | Orc / Human 1060.8 | Orc (1063.2) | 1063.4 | -0.2 | 1063.2 (+0.0%) |
| 8 | Demonology | Orc | 1055.3 | Orc / Human 1051.7 | Orc (1055.3) | 1053.9 | +1.4 | 1055.3 (+0.0%) |
| 9 | Fire | Gnome | 1054.2 | Undead 1051.1 / Gnome | Human (1053.8) | 1057.9 | -4.1 | 1054.2 (+0.0%) |
| 10 | Fury (dual wield) | Orc | 1050.2 | Orc / High Order 1044.7 | Orc (1050.2) | 1136.0 | -85.8 | 999.7 (+5.1%) |
| 11 | Arms | Orc | 1041.7 | Orc / Night Elf 1039.4 | Orc (1041.7) | 1088.0 | -46.3 | 870.7 (+19.6%) |
| 12 | Fury (two-hand) | Orc | 1032.0 | Orc / Night Elf 1025.1 | Orc (1032.0) | 1151.0 | -119.0 | 926.2 (+11.4%) |
| 13 | Enhancement | Orc | 1030.7 | Orc / Dwarf 1024.2 | Orc (1030.7) | 1030.6 | +0.1 | 1030.7 (+0.0%) |
| 14 | Retribution | Undead | 1008.9 | Undead / Human 1005.5 | Undead (1008.9) | 1092.1 | -83.2 | 1008.9 (+0.0%) |
| 15 | Destruction Fire | Undead | 997.9 | Undead / Human 993.3 | Undead (997.9) | 996.7 | +1.2 | 997.9 (+0.0%) |
| 16 | Survival | Orc | 987.8 | Orc / Night Elf 980.1 | Orc (987.8) | 1041.2 | -53.4 | 917.0 (+7.7%) |
| 17 | Elemental | Windshaper | 977.4 | Windshaper / Dwarf 963.1 | Windshaper (977.4) | 976.9 | +0.5 | 977.4 (+0.0%) |
| 18 | Arcane | Gnome | 963.6 | Undead 959.5 / Gnome | Gnome (963.6) | 962.3 | +1.3 | 963.6 (+0.0%) |
| 19 | Balance | Night Elf | 952.1 | Tauren 940.9 / Night Elf | Night Elf (952.1) | 952.2 | -0.1 | 952.1 (+0.0%) |
| 20 | Shadow | Undead | 948.6 | Undead / Human 945.4 | Undead (948.6) | 948.7 | -0.1 | 948.6 (+0.0%) |
| 21 | Rogue Combat Swords | Undead | 946.1 | Undead / Gnome 943.3 | Undead (946.1) | 963.5 | -17.4 | 899.6 (+5.2%) |
| 22 | Frost | High Order | 943.6 | Undead 939.1 / High Order | High Order (943.6) | 944.7 | -1.1 | 943.6 (+0.0%) |
| 23 | Rogue Seal Fate Swords | Undead | 938.7 | Undead / Night Elf 937.6 | Undead (938.7) | 957.0 | -18.3 | 881.1 (+6.5%) |
| 24 | Rogue Combat Daggers | Gnome | 936.6 | Undead 936.0 / Gnome | Undead (936.0) | 946.6 | -10.6 | 915.4 (+2.3%) |
| 25 | Rogue Seal Fate Daggers | Undead | 904.4 | Undead / Gnome 901.0 | Undead (904.4) | 920.7 | -16.3 | 869.6 (+4.0%) |
| 26 | Rogue Mutilate | Undead | 865.7 | Undead / Gnome 862.4 | Undead (865.7) | 866.1 | -0.4 | 827.6 (+4.6%) |
| 27 | Rogue Subtlety | Night Elf | 863.6 | Undead 860.6 / Night Elf | Night Elf (863.6) | 881.7 | -18.1 | 839.3 (+2.9%) |
| 28 | Smite | Undead | 781.0 | Undead / Gnome 756.6 | Undead (781.0) | 781.0 | +0.0 | 781.0 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Night Elf | 862.2 | 861.5 (at Night Elf 862.2) | 862.2 |
| hunter__beast-mastery-tallstrider | Orc | 1117.0 | 1136.9 (at Orc 1117.0) | 1117.0 |
| hunter__beast-mastery-wolf | Orc | 1130.4 | 1150.5 (at Orc 1130.4) | 1130.4 |
| hunter__marksmanship-tallstrider | Night Elf | 1201.2 | 1220.9 (at Orc 1199.8) | 1201.2 |
| hunter__marksmanship-wolf | Night Elf | 1207.3 | 1228.3 (at Orc 1206.7) | 1207.3 |
| hunter__survival-tallstrider | Orc | 954.6 | 1007.4 (at Orc 954.6) | 885.3 |
| hunter__survival-wolf | Orc | 961.4 | 1014.5 (at Orc 961.4) | 891.9 |
| paladin__level_60_shock_ret | Undead | 971.4 | 1030.2 (at Undead 971.4) | 971.4 |
| paladin__level_60_sub_holy | Undead | 999.1 | 1091.2 (at Undead 999.1) | 999.1 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 960.0 | 959.6 (at Windshaper 960.0) | 960.0 |
| shaman__enhancement-imp-gw | Orc | 1017.3 | 1016.2 (at Orc 1017.3) | 1017.3 |
| shaman__enhancement-mana-tide | Orc | 931.1 | 930.0 (at Orc 931.1) | 931.1 |
| shaman__enhancement-water-shield | Orc | 977.0 | 976.3 (at Orc 977.0) | 977.0 |
| warlock__affliction_shadow_bolt | Orc | 1015.8 | 1015.6 (at Orc 1015.8) | 1015.8 |

Top over bottom: 1.65x

- Pass 36 (a0b4d3b, 2026-11-12, full re-sweep). Only warriors, Survival and rogues moved, all attributed:
  - Windfury Totem on main hand abilities (a0b4d3be9): Arms +171.0 (24th -> 11th), Fury 2H +105.8, Fury +50.5, Survival +70.8 (variants +69.3 / +69.5). Raptor Strike now rolls the totem like Heroic Strike and Cleave, which resolves fairness-20261109-1. Enhancement (Stormstrike), Feral (Claw, Rake) and Ret (Holy Strike, seals) unchanged, as the logs say.
  - Rogues +21.2 to +57.6: the totem on Sinister Strike / Backstab and friends (a0b4d3be9) plus Venom on Instant Poison (e2322baa1). Combat Swords (946.1) now beats Combat Daggers (936.1) by 10.0, so the new Combat default is the weaker build (fairness-20261112-1).
  - Priest tree size, shaman Trial by Fire rename, druid comment: no move (Shadow, Smite, Elemental, Enhancement, Feral identical).
- Published against current: the 19 builds of results-20261112-1 (warriors, rogues, Survival) plus the older stale metas (hunters -21, Feral -14.6, Affliction +37.0, Ret -83.2, Fire -4.1). Independent confirmation, not refiled.
- Best race: the report race is best everywhere within noise (Combat Daggers Gnome +0.6, Fire Gnome +0.4, MM Night Elf +0.3). Gear: audit1b.py 19/19 PASS. Top over bottom 1.65x.

</details>

<details><summary>Previous §1 (707ae92, 2026-11-11)</summary>

### 1 (superseded 2026-11-12, a0b4d3b) Cross-spec table (master 707ae92: natural flasks halved, 30 Stamina and a 2% zone bonus (032692409, client 1.60.1.70862); Blizzard's Nov 10 shaman tuning and weapon imbue + weapon totem together (cb651085c, 54a15ba24, standards 25 amended); warlock hotfix 113766 (546d0dcaa, 99c8ce2b1) and no dot tick after expiry (f20d5938a); Arcane Concentration split (5bfae1163); hunter mana costs, hawk, Idol of Ferocity, Sweeping Strikes; item database for 70888; full re-sweep 2026-11-11)

5000 iterations, seed 1, preset rotation and gear at every race, on the 707ae92 requests and the loop's 707ae92 CLI. "Before" is the ca5e35c table.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (ca5e35c) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1291.8 | Windshaper 1286.7 / Night Elf | Night Elf (1291.8) | 1313.7 | -21.9 | 1314.4 (-1.7%) |
| 2 | Marksmanship | Night Elf | 1233.0 | Orc 1232.7 / Night Elf | Orc (1232.7) | 1254.3 | -21.6 | 1254.6 (-1.7%) |
| 3 | Beast Mastery | Orc | 1174.7 | Orc / Night Elf 1168.8 | Orc (1174.7) | 1195.6 | -20.9 | 1195.7 (-1.8%) |
| 4 | Feral | Night Elf | 1124.4 | Windshaper 1106.9 / Night Elf | Night Elf (1124.4) | 1139.0 | -14.6 | 1142.6 (-1.6%) |
| 5 | Affliction | Undead | 1071.1 | Undead / Human 1067.5 | Undead (1071.1) | 1034.1 | +37.0 | 1034.2 (+3.6%) |
| 6 | Frostfire | Human | 1065.7 | Undead 1058.3 / Human | Human (1065.7) | 1064.3 | +1.4 | 1065.7 (+0.0%) |
| 7 | Destruction | Orc | 1063.2 | Orc / Human 1060.8 | Orc (1063.2) | 1063.4 | -0.2 | 1063.2 (+0.0%) |
| 8 | Demonology | Orc | 1055.3 | Orc / Human 1051.7 | Orc (1055.3) | 1053.9 | +1.4 | 1055.3 (+0.0%) |
| 9 | Fire | Gnome | 1054.2 | Undead 1051.1 / Gnome | Human (1053.8) | 1057.9 | -4.1 | 1058.2 (-0.4%) |
| 10 | Enhancement | Orc | 1030.7 | Orc / Dwarf 1024.2 | Orc (1030.7) | 1030.6 | +0.1 | 1147.5 (-10.2%) |
| 11 | Retribution | Undead | 1008.9 | Undead / Human 1005.5 | Undead (1008.9) | 1092.1 | -83.2 | 1008.9 (+0.0%) |
| 12 | Fury (dual wield) | Orc | 999.7 | Orc / Night Elf 994.6 | Orc (999.7) | 1136.0 | -136.3 | 1038.1 (-3.7%) |
| 13 | Destruction Fire | Undead | 997.9 | Undead / Human 993.3 | Undead (997.9) | 996.7 | +1.2 | 997.9 (+0.0%) |
| 14 | Elemental | Windshaper | 977.4 | Windshaper / Dwarf 963.1 | Windshaper (977.4) | 976.9 | +0.5 | 977.4 (+0.0%) |
| 15 | Arcane | Gnome | 963.6 | Undead 959.5 / Gnome | Gnome (963.6) | 962.3 | +1.3 | 970.2 (-0.7%) |
| 16 | Balance | Night Elf | 952.1 | Tauren 940.9 / Night Elf | Night Elf (952.1) | 952.2 | -0.1 | 952.1 (+0.0%) |
| 17 | Shadow | Undead | 948.6 | Undead / Human 945.4 | Undead (948.6) | 948.7 | -0.1 | 948.6 (+0.0%) |
| 18 | Frost | High Order | 943.6 | Undead 939.1 / High Order | High Order (943.6) | 944.7 | -1.1 | 943.6 (+0.0%) |
| 19 | Fury (two-hand) | Orc | 926.2 | Orc / Night Elf 920.0 | Orc (926.2) | 1151.0 | -224.8 | 961.8 (-3.7%) |
| 20 | Survival | Orc | 917.0 | Orc / High Order 911.1 | Orc (917.0) | 1041.2 | -124.2 | 945.7 (-3.0%) |
| 21 | Rogue Combat Daggers | Undead | 915.4 | Undead / Gnome 914.7 | Undead (915.4) | 946.6 | -31.2 | 933.3 (-1.9%) |
| 22 | Rogue Combat Swords | Undead | 899.6 | Undead / High Order 895.8 | Undead (899.6) | 963.5 | -63.9 | 918.0 (-2.0%) |
| 23 | Rogue Seal Fate Swords | Undead | 881.1 | Undead / Night Elf 880.7 | Undead (881.1) | 957.0 | -75.9 | 899.7 (-2.1%) |
| 24 | Arms | Undead | 870.7 | Undead / High Order 870.3 | Orc (870.7) | 1088.0 | -217.3 | 888.2 (-2.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 869.6 | Undead / Gnome 866.4 | Undead (869.6) | 920.7 | -51.1 | 887.6 (-2.0%) |
| 26 | Rogue Subtlety | Night Elf | 839.3 | Undead 837.2 / Night Elf | Night Elf (839.3) | 881.7 | -42.4 | 858.1 (-2.2%) |
| 27 | Rogue Mutilate | Undead | 827.6 | Undead / Gnome 823.4 | Undead (827.6) | 866.1 | -38.5 | 843.8 (-1.9%) |
| 28 | Smite | Undead | 781.0 | Undead / Gnome 756.6 | Undead (781.0) | 781.0 | +0.0 | 781.0 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Night Elf | 862.2 | 861.5 (at Night Elf 862.2) | 862.2 |
| hunter__beast-mastery-tallstrider | Orc | 1117.0 | 1136.9 (at Orc 1117.0) | 1136.9 |
| hunter__beast-mastery-wolf | Orc | 1130.4 | 1150.5 (at Orc 1130.4) | 1150.3 |
| hunter__marksmanship-tallstrider | Night Elf | 1201.2 | 1220.9 (at Orc 1199.8) | 1222.2 |
| hunter__marksmanship-wolf | Night Elf | 1207.3 | 1228.3 (at Orc 1206.7) | 1228.8 |
| hunter__survival-tallstrider | Orc | 885.3 | 1007.4 (at Orc 885.3) | 911.3 |
| hunter__survival-wolf | Orc | 891.9 | 1014.5 (at Orc 891.9) | 919.3 |
| paladin__level_60_shock_ret | Undead | 971.4 | 1030.2 (at Undead 971.4) | 971.4 |
| paladin__level_60_sub_holy | Undead | 999.1 | 1091.2 (at Undead 999.1) | 999.1 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 960.0 | 959.6 (at Windshaper 960.0) | 960.0 |
| shaman__enhancement-imp-gw | Orc | 1017.3 | 1016.2 (at Orc 1017.3) | 1130.7 |
| shaman__enhancement-mana-tide | Orc | 931.1 | 930.0 (at Orc 931.1) | 1043.0 |
| shaman__enhancement-water-shield | Orc | 977.0 | 976.3 (at Orc 977.0) | 1096.3 |
| warlock__affliction_shadow_bolt | Orc | 1015.8 | 1015.6 (at Orc 1015.8) | 1015.8 |

Top over bottom: 1.65x

- Pass 35 (707ae92, 2026-11-11, full re-sweep). Every move is attributed, and none leaked into a class whose code and consumes did not change:
  - Natural flasks halved (032692409, a game change applied to every preset that carries one): the 28 physical presets drop. Hunters -21 (Aggression), Feral -18.2, Survival -28.7 (Precision), the six rogues -16 to -19, Fury -38.4, Fury 2H -35.6, Arms -17.5. Ret and every caster carry Flask of Supreme Power and are unchanged.
  - Enhancement -116.8 (Nov 10 shaman tuning, re-optimized, re-simmed: meta matches, +0.1). It places its own Windfury Totem (10614) next to Windfury Weapon, so it has the same weapon totem as the other melee now that imbue and totem both work.
  - Affliction +36.9 (hotfix 113766, then f20d5938a), up from 11th to 5th. Arcane -6.6 and Fire -4.0 come from 5bfae1163 (binaries fc065aae3 970.2 -> a34d22451 963.6 for Arcane).
- Published against current: Affliction +37.0, the flask-hit physical presets -15 to -22 on top of the Windfury Totem gaps, Fire -4.1. All are stale metas under results-20261109-1 (re-sim pending), not a sim fault.
- Best race: the report race is best everywhere within noise (MM Night Elf +0.3, Fire Gnome +0.4, Arms Undead tie). Gear: audit1b.py 19/19 PASS. Top over bottom 1.65x.
- Open: fairness-20261109-1 (Heroic Strike / Cleave proc the totem, Raptor Strike does not) still awaits a ruling. Nothing in this round touched Raptor Strike or the totem's proc mask.

</details>

<details><summary>Previous §1 (ca5e35c, 2026-11-10)</summary>

### 1 (superseded 2026-11-11, 707ae92) Cross-spec table (master ca5e35c: Maelstrom Weapon stacks on every landed melee hit under Forever and Flametongue Weapon rank 5 cut by 7 (bcc5d6cd4); enchants 41 and 66 give Stamina (04bdcdb9e); item database fold-in (a778e524b); full re-sweep 2026-11-10)

5000 iterations, seed 1, preset rotation and gear at every race, on the ca5e35c requests and the loop's ca5e35c CLI. "Before" is the 66a243c table.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (66a243c) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1314.4 | Windshaper 1309.8 / Night Elf | Night Elf (1314.4) | 1313.7 | +0.7 | 1314.4 (+0.0%) |
| 2 | Marksmanship | Orc | 1254.6 | Orc / Night Elf 1254.0 | Orc (1254.6) | 1254.3 | +0.3 | 1254.6 (+0.0%) |
| 3 | Beast Mastery | Orc | 1195.7 | Orc / Night Elf 1190.2 | Orc (1195.7) | 1195.6 | +0.1 | 1195.7 (+0.0%) |
| 4 | Enhancement | Orc | 1147.5 | Orc / Dwarf 1137.0 | Orc (1147.5) | 1159.4 | -11.9 | 1147.8 (-0.0%) |
| 5 | Feral | Night Elf | 1142.6 | Windshaper 1124.8 / Night Elf | Night Elf (1142.6) | 1139.0 | +3.6 | 1142.6 (+0.0%) |
| 6 | Frostfire | Human | 1065.7 | Undead 1058.3 / Human | Human (1065.7) | 1064.3 | +1.4 | 1065.7 (+0.0%) |
| 7 | Destruction | Orc | 1063.2 | Orc / Human 1060.8 | Orc (1063.2) | 1063.4 | -0.2 | 1063.2 (+0.0%) |
| 8 | Fire | Human | 1058.2 | Undead 1057.2 / Human | Human (1058.2) | 1057.9 | +0.3 | 1058.2 (+0.0%) |
| 9 | Demonology | Orc | 1055.3 | Orc / Human 1051.7 | Orc (1055.3) | 1053.9 | +1.4 | 1055.3 (+0.0%) |
| 10 | Fury (dual wield) | Orc | 1038.1 | Orc / Night Elf 1032.8 | Orc (1038.1) | 1136.0 | -97.9 | 1038.1 (+0.0%) |
| 11 | Affliction | Undead | 1034.2 | Undead / Human 1030.4 | Undead (1034.2) | 1034.1 | +0.1 | 1034.2 (+0.0%) |
| 12 | Retribution | Undead | 1008.9 | Undead / Human 1005.5 | Undead (1008.9) | 1092.1 | -83.2 | 1008.9 (+0.0%) |
| 13 | Destruction Fire | Undead | 997.9 | Undead / Human 993.3 | Undead (997.9) | 996.7 | +1.2 | 997.9 (+0.0%) |
| 14 | Elemental | Windshaper | 977.4 | Windshaper / Dwarf 963.1 | Windshaper (977.4) | 970.1 | +7.3 | 977.4 (+0.0%) |
| 15 | Arcane | Gnome | 970.2 | Undead 968.2 / Gnome | Gnome (970.2) | 962.3 | +7.9 | 970.2 (+0.0%) |
| 16 | Fury (two-hand) | Orc | 961.8 | Orc / Night Elf 955.4 | Orc (961.8) | 1151.0 | -189.2 | 961.8 (+0.0%) |
| 17 | Balance | Night Elf | 952.1 | Tauren 940.9 / Night Elf | Night Elf (952.1) | 952.2 | -0.1 | 952.1 (+0.0%) |
| 18 | Shadow | Undead | 948.6 | Undead / Human 945.4 | Undead (948.6) | 948.7 | -0.1 | 948.6 (+0.0%) |
| 19 | Survival | Orc | 945.7 | Orc / Night Elf 939.2 | Orc (945.7) | 1041.2 | -95.5 | 945.7 (+0.0%) |
| 20 | Frost | High Order | 943.6 | Undead 939.1 / High Order | High Order (943.6) | 944.7 | -1.1 | 943.6 (+0.0%) |
| 21 | Rogue Combat Daggers | Undead | 933.3 | Undead / Gnome 931.3 | Undead (933.3) | 946.6 | -13.3 | 933.3 (+0.0%) |
| 22 | Rogue Combat Swords | Undead | 918.0 | Undead / High Order 912.2 | Undead (918.0) | 963.5 | -45.5 | 918.0 (+0.0%) |
| 23 | Rogue Seal Fate Swords | Undead | 899.7 | Undead / Night Elf 899.6 | Undead (899.7) | 957.0 | -57.3 | 899.7 (+0.0%) |
| 24 | Arms | Undead | 888.2 | Undead / High Order 886.7 | Orc (887.6) | 1088.0 | -200.4 | 888.2 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 887.6 | Undead / Gnome 886.1 | Undead (887.6) | 920.7 | -33.1 | 887.6 (+0.0%) |
| 26 | Rogue Subtlety | Night Elf | 858.1 | Undead 855.6 / Night Elf | Night Elf (858.1) | 881.7 | -23.6 | 858.1 (+0.0%) |
| 27 | Rogue Mutilate | Undead | 843.8 | Undead / Gnome 839.3 | Undead (843.8) | 866.1 | -22.3 | 843.8 (+0.0%) |
| 28 | Smite | Undead | 781.0 | Undead / Gnome 756.6 | Undead (781.0) | 781.0 | +0.0 | 781.0 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Night Elf | 862.2 | 861.5 (at Night Elf 862.2) | 862.2 |
| hunter__beast-mastery-tallstrider | Orc | 1136.9 | 1136.9 (at Orc 1136.9) | 1136.9 |
| hunter__beast-mastery-wolf | Orc | 1150.3 | 1150.5 (at Orc 1150.3) | 1150.3 |
| hunter__marksmanship-tallstrider | Night Elf | 1222.2 | 1220.9 (at Orc 1221.4) | 1222.2 |
| hunter__marksmanship-wolf | Night Elf | 1228.8 | 1228.3 (at Orc 1228.3) | 1228.8 |
| hunter__survival-tallstrider | Orc | 911.3 | 1007.4 (at Orc 911.3) | 911.3 |
| hunter__survival-wolf | Orc | 919.3 | 1014.5 (at Orc 919.3) | 919.3 |
| paladin__level_60_shock_ret | Undead | 971.4 | 1030.2 (at Undead 971.4) | 971.4 |
| paladin__level_60_sub_holy | Undead | 999.1 | 1091.2 (at Undead 999.1) | 999.1 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 960.0 | 952.7 (at Windshaper 960.0) | 960.0 |
| shaman__enhancement-imp-gw | Orc | 1130.7 | 1149.8 (at Orc 1130.7) | 1133.1 |
| shaman__enhancement-mana-tide | Orc | 1043.0 | 1055.1 (at Orc 1043.0) | 1042.7 |
| shaman__enhancement-water-shield | Orc | 1096.3 | 1111.3 (at Orc 1096.3) | 1100.6 |
| warlock__affliction_shadow_bolt | Orc | 1015.8 | 1015.6 (at Orc 1015.8) | 1015.8 |

Top over bottom: 1.68x

- Pass 34 (ca5e35c, 2026-11-10, full re-sweep): only Enhancement moved, all from bcc5d6cd4 (its class code): level60 -0.3, imp-gw -2.4, water-shield -4.3, mana-tide +0.3. At 5/5 with a 3.4 sec weapon the old 20 PPM was already a 100% chance a swing, so every-hit stacking changes little; the rest is the random stream. Rank 5 Flametongue is not used at 60. The Stamina enchants change no DPS. Every other build identical to 0.1.
- Published against current: unchanged gaps, all open under results-20261109-1 (Windfury Totem), results-20261104-1/-2 (Enhancement -11.9, Feral +3.6, Elemental +7.3, Arcane +7.9). Top over bottom 1.68x.
- Open: fairness-20261109-1 (Heroic Strike / Cleave proc the totem, Raptor Strike does not) awaits a ruling.
- Best race: the report race is best everywhere except Arms (Undead +0.6, noise). Gear: audit1b.py 19/19 PASS.


</details>

<details><summary>Previous §1 (66a243c, 2026-11-09)</summary>

### 1 (superseded 2026-11-10, ca5e35c) Cross-spec table (master 66a243c: Windfury Totem procs from white main hand swings only under Forever (0ce9dbf40, user ruling 2026-11-08); Orc shaman base attributes 2-43 (3b0983bc6, leveling only); item database fold-in (8051c4322); full re-sweep 2026-11-09)

5000 iterations, seed 1, preset rotation and gear at every race, on the 66a243c requests and the loop's 66a243c CLI. "Before" is the 9ba00c2 table.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (9ba00c2) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1314.4 | Windshaper 1309.8 / Night Elf | Night Elf (1314.4) | 1313.7 | +0.7 | 1314.4 (+0.0%) |
| 2 | Marksmanship | Orc | 1254.6 | Orc / Night Elf 1254.0 | Orc (1254.6) | 1254.3 | +0.3 | 1254.6 (+0.0%) |
| 3 | Beast Mastery | Orc | 1195.7 | Orc / Night Elf 1190.2 | Orc (1195.7) | 1195.6 | +0.1 | 1195.7 (+0.0%) |
| 4 | Enhancement | Orc | 1147.8 | Orc / Dwarf 1138.3 | Orc (1147.8) | 1159.4 | -11.6 | 1147.8 (+0.0%) |
| 5 | Feral | Night Elf | 1142.6 | Windshaper 1124.8 / Night Elf | Night Elf (1142.6) | 1139.0 | +3.6 | 1169.6 (-2.3%) |
| 6 | Frostfire | Human | 1065.7 | Undead 1058.3 / Human | Human (1065.7) | 1064.3 | +1.4 | 1065.7 (+0.0%) |
| 7 | Destruction | Orc | 1063.2 | Orc / Human 1060.8 | Orc (1063.2) | 1063.4 | -0.2 | 1063.2 (+0.0%) |
| 8 | Fire | Human | 1058.2 | Undead 1057.2 / Human | Human (1058.2) | 1057.9 | +0.3 | 1058.2 (+0.0%) |
| 9 | Demonology | Orc | 1055.3 | Orc / Human 1051.7 | Orc (1055.3) | 1053.9 | +1.4 | 1055.3 (+0.0%) |
| 10 | Fury (dual wield) | Orc | 1038.1 | Orc / Night Elf 1032.8 | Orc (1038.1) | 1136.0 | -97.9 | 1135.7 (-8.6%) |
| 11 | Affliction | Undead | 1034.2 | Undead / Human 1030.4 | Undead (1034.2) | 1034.1 | +0.1 | 1034.2 (+0.0%) |
| 12 | Retribution | Undead | 1008.9 | Undead / Human 1005.5 | Undead (1008.9) | 1092.1 | -83.2 | 1103.1 (-8.5%) |
| 13 | Destruction Fire | Undead | 997.9 | Undead / Human 993.3 | Undead (997.9) | 996.7 | +1.2 | 997.9 (+0.0%) |
| 14 | Elemental | Windshaper | 977.4 | Windshaper / Dwarf 963.1 | Windshaper (977.4) | 970.1 | +7.3 | 977.4 (+0.0%) |
| 15 | Arcane | Gnome | 970.2 | Undead 968.2 / Gnome | Gnome (970.2) | 962.3 | +7.9 | 970.2 (+0.0%) |
| 16 | Fury (two-hand) | Orc | 961.8 | Orc / Night Elf 955.4 | Orc (961.8) | 1151.0 | -189.2 | 1150.8 (-16.4%) |
| 17 | Balance | Night Elf | 952.1 | Tauren 940.9 / Night Elf | Night Elf (952.1) | 952.2 | -0.1 | 952.1 (+0.0%) |
| 18 | Shadow | Undead | 948.6 | Undead / Human 945.4 | Undead (948.6) | 948.7 | -0.1 | 948.6 (+0.0%) |
| 19 | Survival | Orc | 945.7 | Orc / Night Elf 939.2 | Orc (945.7) | 1041.2 | -95.5 | 1040.3 (-9.1%) |
| 20 | Frost | High Order | 943.6 | Undead 939.1 / High Order | High Order (943.6) | 944.7 | -1.1 | 943.6 (+0.0%) |
| 21 | Rogue Combat Daggers | Undead | 933.3 | Undead / Gnome 931.3 | Undead (933.3) | 946.6 | -13.3 | 954.5 (-2.2%) |
| 22 | Rogue Combat Swords | Undead | 918.0 | Undead / High Order 912.2 | Undead (918.0) | 963.5 | -45.5 | 964.5 (-4.8%) |
| 23 | Rogue Seal Fate Swords | Undead | 899.7 | Undead / Night Elf 899.6 | Undead (899.7) | 957.0 | -57.3 | 945.3 (-4.8%) |
| 24 | Arms | Undead | 888.2 | Undead / High Order 886.7 | Orc (887.6) | 1088.0 | -200.4 | 1088.5 (-18.4%) |
| 25 | Rogue Seal Fate Daggers | Undead | 887.6 | Undead / Gnome 886.1 | Undead (887.6) | 920.7 | -33.1 | 909.1 (-2.4%) |
| 26 | Rogue Subtlety | Night Elf | 858.1 | Undead 855.6 / Night Elf | Night Elf (858.1) | 881.7 | -23.6 | 885.7 (-3.1%) |
| 27 | Rogue Mutilate | Undead | 843.8 | Undead / Gnome 839.3 | Undead (843.8) | 866.1 | -22.3 | 863.4 (-2.3%) |
| 28 | Smite | Undead | 781.0 | Undead / Gnome 756.6 | Undead (781.0) | 781.0 | +0.0 | 781.0 (+0.0%) |
| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Night Elf | 862.2 | 861.5 (at Night Elf 862.2) | 862.2 |
| hunter__beast-mastery-tallstrider | Orc | 1136.9 | 1136.9 (at Orc 1136.9) | 1136.9 |
| hunter__beast-mastery-wolf | Orc | 1150.3 | 1150.5 (at Orc 1150.3) | 1150.3 |
| hunter__marksmanship-tallstrider | Night Elf | 1222.2 | 1220.9 (at Orc 1221.4) | 1222.2 |
| hunter__marksmanship-wolf | Night Elf | 1228.8 | 1228.3 (at Orc 1228.3) | 1228.8 |
| hunter__survival-tallstrider | Orc | 911.3 | 1007.4 (at Orc 911.3) | 1007.6 |
| hunter__survival-wolf | Orc | 919.3 | 1014.5 (at Orc 919.3) | 1014.2 |
| paladin__level_60_shock_ret | Undead | 971.4 | 1030.2 (at Undead 971.4) | 1030.5 |
| paladin__level_60_sub_holy | Undead | 999.1 | 1091.2 (at Undead 999.1) | 1090.1 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 960.0 | 952.7 (at Windshaper 960.0) | 960.0 |
| shaman__enhancement-imp-gw | Orc | 1133.1 | 1149.8 (at Orc 1133.1) | 1133.1 |
| shaman__enhancement-mana-tide | Orc | 1042.7 | 1055.1 (at Orc 1042.7) | 1042.7 |
| shaman__enhancement-water-shield | Orc | 1100.6 | 1111.3 (at Orc 1100.6) | 1100.6 |
| warlock__affliction_shadow_bolt | Orc | 1015.8 | 1015.6 (at Orc 1015.8) | 1015.8 |

- Pass 33 (66a243c, 2026-11-09, full re-sweep): every melee build that takes the raid's Windfury Totem moved, all from 0ce9dbf40 (bisected for Feral: c1b90a5 1169.6, 0ce9dbf 1142.6). Arms -200.3 (-18.4%), Fury 2H -189.0, Fury DW -97.6, Survival -94.6, Ret -94.2, rogues -19.6 to -46.5, Feral -27.0. Enhancement (own Windfury Weapon) and every caster and ranged build unchanged.
- The published report is stale for 15 specs (results-20261109-1): it still ranks Fury 2H 5th and Arms 9th; they sim 16th and 24th now. Top over bottom 1.68x (Lone Wolf / Smite).
- New finding fairness-20261109-1: Heroic Strike and Cleave still proc the totem (their masks carry MHAuto) while Raptor Strike does not. Same treatment for both would be Survival +24.9, or Fury -16.6 / Fury 2H -3.5 / Arms -4.8.
- Best race: the report race is best everywhere except Arms, where Undead is 0.6 over Orc (noise). Gear: audit1b.py 19/19 PASS.

</details>

<details><summary>Previous §1 (9ba00c2, 2026-11-08)</summary>

### 1 (superseded 2026-11-09, 66a243c) Cross-spec table (master 9ba00c2: Windfury and Flametongue Totem replace each other, so Enhancement loses the raid's Flametongue Totem (9ba00c2dc, standards 25); whole-point damage rolls (2a60326a1), downranking on heals only (0193721bc, user ruling), the Stormstrike mark (5a870eccc); full re-sweep 2026-11-08)

5000 iterations, seed 1, preset rotation and gear at every race, on the 9ba00c2 requests and the loop's 9ba00c2 CLI. "Before" is the a079415 table.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (a079415) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1314.4 | Windshaper 1309.8 / Night Elf | Night Elf (1314.4) | 1313.7 | +0.7 | 1314.4 (+0.0%) |
| 2 | Marksmanship | Orc | 1254.6 | Orc / Night Elf 1254.0 | Orc (1254.6) | 1254.3 | +0.3 | 1254.6 (+0.0%) |
| 3 | Beast Mastery | Orc | 1195.7 | Orc / Night Elf 1190.2 | Orc (1195.7) | 1195.6 | +0.1 | 1195.7 (+0.0%) |
| 4 | Feral | Night Elf | 1169.6 | Windshaper 1153.3 / Night Elf | Night Elf (1169.6) | 1139.0 | +30.6 | 1169.6 (+0.0%) |
| 5 | Fury (two-hand) | Orc | 1150.8 | Orc / Night Elf 1145.5 | Orc (1150.8) | 1151.0 | -0.2 | 1150.8 (+0.0%) |
| 6 | Enhancement | Orc | 1147.8 | Orc / Dwarf 1138.3 | Orc (1147.8) | 1159.4 | -11.6 | 1168.5 (-1.8%) |
| 7 | Fury (dual wield) | Orc | 1135.7 | Orc / Night Elf 1130.6 | Orc (1135.7) | 1136.0 | -0.3 | 1135.7 (+0.0%) |
| 8 | Retribution | Undead | 1103.1 | Undead / Human 1100.1 | Undead (1103.1) | 1092.1 | +11.0 | 1103.1 (+0.0%) |
| 9 | Arms | Orc | 1088.5 | Orc / Night Elf 1083.7 | Orc (1088.5) | 1088.0 | +0.5 | 1088.5 (+0.0%) |
| 10 | Frostfire | Human | 1065.7 | Undead 1058.3 / Human | Human (1065.7) | 1064.3 | +1.4 | 1065.7 (+0.0%) |
| 11 | Destruction | Orc | 1063.2 | Orc / Human 1060.8 | Orc (1063.2) | 1063.4 | -0.2 | 1063.2 (+0.0%) |
| 12 | Fire | Human | 1058.2 | Undead 1057.2 / Human | Human (1058.2) | 1057.9 | +0.3 | 1058.2 (+0.0%) |
| 13 | Demonology | Orc | 1055.3 | Orc / Human 1051.7 | Orc (1055.3) | 1053.9 | +1.4 | 1055.3 (+0.0%) |
| 14 | Survival | Orc | 1040.3 | Orc / Night Elf 1033.6 | Orc (1040.3) | 1041.2 | -0.9 | 1040.3 (+0.0%) |
| 15 | Affliction | Undead | 1034.2 | Undead / Human 1030.4 | Undead (1034.2) | 1034.1 | +0.1 | 1034.2 (+0.0%) |
| 16 | Destruction Fire | Undead | 997.9 | Undead / Human 993.3 | Undead (997.9) | 996.7 | +1.2 | 997.9 (+0.0%) |
| 17 | Elemental | Windshaper | 977.4 | Windshaper / Dwarf 963.1 | Windshaper (977.4) | 970.1 | +7.3 | 977.4 (+0.0%) |
| 18 | Arcane | Gnome | 970.2 | Undead 968.2 / Gnome | Gnome (970.2) | 962.3 | +7.9 | 970.2 (+0.0%) |
| 19 | Rogue Combat Swords | Undead | 964.5 | Undead / Gnome 960.2 | Undead (964.5) | 963.5 | +1.0 | 964.5 (+0.0%) |
| 20 | Rogue Combat Daggers | Undead | 954.5 | Undead / Gnome 954.2 | Undead (954.5) | 946.6 | +7.9 | 954.5 (+0.0%) |
| 21 | Balance | Night Elf | 952.1 | Tauren 940.9 / Night Elf | Night Elf (952.1) | 952.2 | -0.1 | 952.1 (+0.0%) |
| 22 | Shadow | Undead | 948.6 | Undead / Human 945.4 | Undead (948.6) | 948.7 | -0.1 | 948.6 (+0.0%) |
| 23 | Rogue Seal Fate Swords | Night Elf | 945.3 | Undead 945.1 / Night Elf | Undead (945.1) | 957.0 | -11.9 | 945.3 (+0.0%) |
| 24 | Frost | High Order | 943.6 | Undead 939.1 / High Order | High Order (943.6) | 944.7 | -1.1 | 943.6 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 909.1 | Undead / Gnome 906.3 | Undead (909.1) | 920.7 | -11.6 | 909.1 (+0.0%) |
| 26 | Rogue Subtlety | Night Elf | 885.7 | Undead 884.1 / Night Elf | Night Elf (885.7) | 881.7 | +4.0 | 885.7 (+0.0%) |
| 27 | Rogue Mutilate | Undead | 863.4 | Undead / Gnome 859.0 | Undead (863.4) | 866.1 | -2.7 | 863.4 (+0.0%) |
| 28 | Smite | Undead | 781.0 | Undead / Gnome 756.6 | Undead (781.0) | 781.0 | +0.0 | 781.0 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Night Elf | 862.2 | 861.5 (at Night Elf 862.2) | 862.2 |
| hunter__beast-mastery-tallstrider | Orc | 1136.9 | 1136.9 (at Orc 1136.9) | 1136.9 |
| hunter__beast-mastery-wolf | Orc | 1150.3 | 1150.5 (at Orc 1150.3) | 1150.3 |
| hunter__marksmanship-tallstrider | Night Elf | 1222.2 | 1220.9 (at Orc 1221.4) | 1222.2 |
| hunter__marksmanship-wolf | Night Elf | 1228.8 | 1228.3 (at Orc 1228.3) | 1228.8 |
| hunter__survival-tallstrider | Orc | 1007.6 | 1007.4 (at Orc 1007.6) | 1007.6 |
| hunter__survival-wolf | Orc | 1014.2 | 1014.5 (at Orc 1014.2) | 1014.2 |
| paladin__level_60_shock_ret | Undead | 1030.5 | 1030.2 (at Undead 1030.5) | 1030.5 |
| paladin__level_60_sub_holy | Undead | 1090.1 | 1091.2 (at Undead 1090.1) | 1090.1 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 960.0 | 952.7 (at Windshaper 960.0) | 960.0 |
| shaman__enhancement-imp-gw | Orc | 1133.1 | 1149.8 (at Orc 1133.1) | 1152.5 |
| shaman__enhancement-mana-tide | Orc | 1042.7 | 1055.1 (at Orc 1042.7) | 1062.5 |
| shaman__enhancement-water-shield | Orc | 1100.6 | 1111.3 (at Orc 1100.6) | 1118.6 |
| warlock__affliction_shadow_bolt | Orc | 1015.8 | 1015.6 (at Orc 1015.8) | 1015.8 |

Top over bottom: 1.68x

What moved / findings:

- Pass 32 (9ba00c2, 2026-11-08, full re-sweep): only the four Enhancement builds moved, -18.0 to -20.7, all from 9ba00c2dc (20k bisect on the old request: 1166.7 at 73d5bfa, 5a870ec and 0193721; 1146.7 at 9ba00c2). The roll and downranking commits move no DPS build. The other melee keep Windfury Totem and never had Flametongue Totem, so the raid stays symmetric.
- Enhancement's published numbers still carry Flametongue Totem (1159.4 vs 1147.8 here), so the report ranks it above Fury (two-hand); it is 6th now, 3.0 below (results-20261104-2, update 2026-11-08; confirmed here, not filed again). Re-sim after the rotation audit picks the imbue pairing: Flametongue Weapon with the group's Windfury Totem ties on the current gear on Level 60 and Imp GW (-0.6 / -0.5 at 20k, unregeared, standards 40) and leads on Mana Tide and Water Shield (rotations-20261108-1).
- Published against current: the other ten rows off by more than 1.5 are unchanged from pass 31 (Feral +30.6, Ret +11.0, the rogues, Arcane, Elemental): still open as results-20261104-1/-2 and results-20261105-1, not filed again.
- Best race: the report race is best everywhere (Seal Fate Swords' Undead 0.2 under Night Elf, noise). Gear: audit1b.py 19 of 19 "5a PASS | 1b PASS".
- Top over bottom 1.68x.


</details>

<details><summary>Previous §1 (a079415, 2026-11-05)</summary>

### 1 (superseded 2026-11-08, 9ba00c2) Cross-spec table (master a079415: Goblin Sapper in forms (22a7d7913) and Ferocious Bite hotfix 113403 (ff56f8ddc) for Feral, Survival takes Rapid Killing for Resourcefulness and Ret twist is the paladin default (b682e47a8, user rulings); full re-sweep 2026-11-05)

5000 iterations, seed 1, preset rotation and gear at every race, on the a079415 requests and the loop's a079415 CLI. "Before" is the 0facd94 table.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (0facd94) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1314.4 | Windshaper 1309.8 / Night Elf | Night Elf (1314.4) | 1313.7 | +0.7 | 1314.4 (+0.0%) |
| 2 | Marksmanship | Orc | 1254.6 | Orc / Night Elf 1254.0 | Orc (1254.6) | 1254.3 | +0.3 | 1254.6 (+0.0%) |
| 3 | Beast Mastery | Orc | 1195.7 | Orc / Night Elf 1190.2 | Orc (1195.7) | 1195.6 | +0.1 | 1195.7 (+0.0%) |
| 4 | Feral | Night Elf | 1169.6 | Windshaper 1153.3 / Night Elf | Night Elf (1169.6) | 1139.0 | +30.6 | 1165.5 (+0.4%) |
| 5 | Enhancement | Orc | 1168.5 | Orc / Dwarf 1159.2 | Orc (1168.5) | 1159.4 | +9.1 | 1168.5 (+0.0%) |
| 6 | Fury (two-hand) | Orc | 1150.8 | Orc / Night Elf 1145.5 | Orc (1150.8) | 1151.0 | -0.2 | 1150.8 (+0.0%) |
| 7 | Fury (dual wield) | Orc | 1135.7 | Orc / Night Elf 1130.6 | Orc (1135.7) | 1136.0 | -0.3 | 1135.7 (+0.0%) |
| 8 | Retribution | Undead | 1103.1 | Undead / Human 1100.1 | Undead (1103.1) | 1092.1 | +11.0 | 1103.1 (+0.0%) |
| 9 | Arms | Orc | 1088.5 | Orc / Night Elf 1083.7 | Orc (1088.5) | 1088.0 | +0.5 | 1088.5 (+0.0%) |
| 10 | Frostfire | Human | 1065.7 | Undead 1058.3 / Human | Human (1065.7) | 1064.3 | +1.4 | 1065.7 (+0.0%) |
| 11 | Destruction | Orc | 1063.2 | Orc / Human 1060.8 | Orc (1063.2) | 1063.4 | -0.2 | 1063.2 (+0.0%) |
| 12 | Fire | Human | 1058.2 | Undead 1057.2 / Human | Human (1058.2) | 1057.9 | +0.3 | 1058.2 (+0.0%) |
| 13 | Demonology | Orc | 1055.3 | Orc / Human 1051.7 | Orc (1055.3) | 1053.9 | +1.4 | 1055.3 (+0.0%) |
| 14 | Survival | Orc | 1040.3 | Orc / Night Elf 1033.6 | Orc (1040.3) | 1041.2 | -0.9 | 1041.1 (-0.1%) |
| 15 | Affliction | Undead | 1034.2 | Undead / Human 1030.4 | Undead (1034.2) | 1034.1 | +0.1 | 1034.2 (+0.0%) |
| 16 | Destruction Fire | Undead | 997.9 | Undead / Human 993.3 | Undead (997.9) | 996.7 | +1.2 | 997.9 (+0.0%) |
| 17 | Elemental | Windshaper | 977.4 | Windshaper / Dwarf 963.1 | Windshaper (977.4) | 970.1 | +7.3 | 977.4 (+0.0%) |
| 18 | Arcane | Gnome | 970.2 | Undead 968.2 / Gnome | Gnome (970.2) | 962.3 | +7.9 | 970.2 (+0.0%) |
| 19 | Rogue Combat Swords | Undead | 964.5 | Undead / Gnome 960.2 | Undead (964.5) | 963.5 | +1.0 | 964.5 (+0.0%) |
| 20 | Rogue Combat Daggers | Undead | 954.5 | Undead / Gnome 954.2 | Undead (954.5) | 946.6 | +7.9 | 954.5 (+0.0%) |
| 21 | Balance | Night Elf | 952.1 | Tauren 940.9 / Night Elf | Night Elf (952.1) | 952.2 | -0.1 | 952.1 (+0.0%) |
| 22 | Shadow | Undead | 948.6 | Undead / Human 945.4 | Undead (948.6) | 948.7 | -0.1 | 948.6 (+0.0%) |
| 23 | Rogue Seal Fate Swords | Night Elf | 945.3 | Undead 945.1 / Night Elf | Undead (945.1) | 957.0 | -11.9 | 945.3 (+0.0%) |
| 24 | Frost | High Order | 943.6 | Undead 939.1 / High Order | High Order (943.6) | 944.7 | -1.1 | 943.6 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 909.1 | Undead / Gnome 906.3 | Undead (909.1) | 920.7 | -11.6 | 909.1 (+0.0%) |
| 26 | Rogue Subtlety | Night Elf | 885.7 | Undead 884.1 / Night Elf | Night Elf (885.7) | 881.7 | +4.0 | 885.7 (+0.0%) |
| 27 | Rogue Mutilate | Undead | 863.4 | Undead / Gnome 859.0 | Undead (863.4) | 866.1 | -2.7 | 863.4 (+0.0%) |
| 28 | Smite | Undead | 781.0 | Undead / Gnome 756.6 | Undead (781.0) | 781.0 | +0.0 | 781.0 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Night Elf | 862.2 | 861.5 (at Night Elf 862.2) | 862.2 |
| hunter__beast-mastery-tallstrider | Orc | 1136.9 | 1136.9 (at Orc 1136.9) | 1136.9 |
| hunter__beast-mastery-wolf | Orc | 1150.3 | 1150.5 (at Orc 1150.3) | 1150.3 |
| hunter__marksmanship-tallstrider | Night Elf | 1222.2 | 1220.9 (at Orc 1221.4) | 1222.2 |
| hunter__marksmanship-wolf | Night Elf | 1228.8 | 1228.3 (at Orc 1228.3) | 1228.8 |
| hunter__survival-tallstrider | Orc | 1007.6 | 1007.4 (at Orc 1007.6) | 1006.5 |
| hunter__survival-wolf | Orc | 1014.2 | 1014.5 (at Orc 1014.2) | 1015.1 |
| paladin__level_60_shock_ret | Undead | 1030.5 | 1030.2 (at Undead 1030.5) | 1030.5 |
| paladin__level_60_sub_holy | Undead | 1090.1 | 1091.2 (at Undead 1090.1) | 1090.1 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 960.0 | 952.7 (at Windshaper 960.0) | 960.0 |
| shaman__enhancement-imp-gw | Orc | 1152.5 | 1149.8 (at Orc 1152.5) | 1152.5 |
| shaman__enhancement-mana-tide | Orc | 1062.5 | 1055.1 (at Orc 1062.5) | 1062.5 |
| shaman__enhancement-water-shield | Orc | 1118.6 | 1111.3 (at Orc 1118.6) | 1118.6 |
| warlock__affliction_shadow_bolt | Orc | 1015.8 | 1015.6 (at Orc 1015.8) | 1015.8 |

Top over bottom: 1.68x

What moved / findings:

- Pass 31 (a079415, 2026-11-05, full re-sweep): no new finding. Only two builds moved: Feral +4.1 (22a7d7913 lets the sapper be used in Cat Form, the requests take it; ff56f8ddc Ferocious Bite hotfix 113403) and Survival -0.8 with its variants -0.9 / +1.1 (b682e47a8 talent ruling; within the 5k noise). Every other build identical to 0.1: the sim/core changes (heal threat in replays, hit-step items left out of the AllItems goldens) move no DPS build.
- Explosives after 22a7d7913: Balance (Moonkin), Fire and MM gain nothing from adding the sapper (+0.0, +0.0, +0.3) and lose with the Dark Bomb where they skip it (-4.9 Balance, -6.7 Fire), so "skip when it loses" still holds for them.
- Published against current: the same 11 rows off by more than 1.5 as last pass, Feral now +30.6 (results-20261104-2, results-20261105-1; independent confirmation, not filed again). Stale metas still show Feral behind both Furies and Enhancement; it is 4th now, ahead of Enhancement by 1.1.
- Best race: the report race is best everywhere (Seal Fate Swords' Undead 0.2 under Night Elf, noise). Gear: audit1b.py 19 of 19 "5a PASS | 1b PASS".
- Top over bottom 1.68x.

</details>

<details><summary>Previous §1 (0facd94, 2026-11-04)</summary>

### 1 (superseded 2026-11-05, 0facd94) Cross-spec table (master 0facd94: the phase 5 hit-trade regears (Feral and Arcane 74cc2b8e3, Ret 3f4d44d4a, Enhancement 3e4796fe7, Destruction Fire c8a7b4ac3, the six rogues 31c10b61c), shaman hotfix push 113380 (87922bb77), Unbridled Wrath on auto attacks only (9173d087a), standards 29 race gear for every race (18f431e15); full re-sweep 2026-11-04)

5000 iterations, seed 1, preset rotation and gear at every race, on the 0facd94 requests and the loop's 0facd94 CLI. "Before" is the 6b480b0 table. The best-race check was repeated with the req/races overrides (rotation and hit-trade gear); it changes no report race.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (6b480b0) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1314.4 | Windshaper 1309.8 / Night Elf | Night Elf (1314.4) | 1313.7 | +0.7 | 1314.4 (+0.0%) |
| 2 | Marksmanship | Orc | 1254.6 | Orc / Night Elf 1254.0 | Orc (1254.6) | 1254.3 | +0.3 | 1254.6 (+0.0%) |
| 3 | Beast Mastery | Orc | 1195.7 | Orc / Night Elf 1190.2 | Orc (1195.7) | 1195.6 | +0.1 | 1195.7 (+0.0%) |
| 4 | Enhancement | Orc | 1168.5 | Orc / Dwarf 1159.2 | Orc (1168.5) | 1159.4 | +9.1 | 1159.9 (+0.7%) |
| 5 | Feral | Night Elf | 1165.5 | Windshaper 1149.0 / Night Elf | Night Elf (1165.5) | 1139.0 | +26.5 | 1139.7 (+2.3%) |
| 6 | Fury (two-hand) | Orc | 1150.8 | Orc / Night Elf 1145.5 | Orc (1150.8) | 1151.0 | -0.2 | 1150.7 (+0.0%) |
| 7 | Fury (dual wield) | Orc | 1135.7 | Orc / Night Elf 1130.6 | Orc (1135.7) | 1136.0 | -0.3 | 1135.8 (-0.0%) |
| 8 | Retribution | Undead | 1103.1 | Undead / Human 1100.1 | Undead (1103.1) | 1092.1 | +11.0 | 1091.3 (+1.1%) |
| 9 | Arms | Orc | 1088.5 | Orc / Night Elf 1083.7 | Orc (1088.5) | 1088.0 | +0.5 | 1088.0 (+0.0%) |
| 10 | Frostfire | Human | 1065.7 | Undead 1058.3 / Human | Human (1065.7) | 1064.3 | +1.4 | 1065.7 (+0.0%) |
| 11 | Destruction | Orc | 1063.2 | Orc / Human 1060.8 | Orc (1063.2) | 1063.4 | -0.2 | 1063.2 (+0.0%) |
| 12 | Fire | Human | 1058.2 | Undead 1057.2 / Human | Human (1058.2) | 1057.9 | +0.3 | 1058.2 (+0.0%) |
| 13 | Demonology | Orc | 1055.3 | Orc / Human 1051.7 | Orc (1055.3) | 1053.9 | +1.4 | 1055.3 (+0.0%) |
| 14 | Survival | Orc | 1041.1 | Orc / Night Elf 1034.1 | Orc (1041.1) | 1041.2 | -0.1 | 1041.1 (+0.0%) |
| 15 | Affliction | Undead | 1034.2 | Undead / Human 1030.4 | Undead (1034.2) | 1034.1 | +0.1 | 1034.2 (+0.0%) |
| 16 | Destruction Fire | Undead | 997.9 | Undead / Human 993.3 | Undead (997.9) | 996.7 | +1.2 | 997.1 (+0.1%) |
| 17 | Elemental | Windshaper | 977.4 | Windshaper / Dwarf 963.1 | Windshaper (977.4) | 970.1 | +7.3 | 970.4 (+0.7%) |
| 18 | Arcane | Gnome | 970.2 | Undead 968.2 / Gnome | Gnome (970.2) | 962.3 | +7.9 | 962.3 (+0.8%) |
| 19 | Rogue Combat Swords | Undead | 964.5 | Undead / Gnome 960.2 | Undead (964.5) | 963.5 | +1.0 | 959.0 (+0.6%) |
| 20 | Rogue Combat Daggers | Undead | 954.5 | Undead / Gnome 954.2 | Undead (954.5) | 946.6 | +7.9 | 950.0 (+0.5%) |
| 21 | Balance | Night Elf | 952.1 | Tauren 940.9 / Night Elf | Night Elf (952.1) | 952.2 | -0.1 | 952.1 (+0.0%) |
| 22 | Shadow | Undead | 948.6 | Undead / Human 945.4 | Undead (948.6) | 948.7 | -0.1 | 948.6 (+0.0%) |
| 23 | Rogue Seal Fate Swords | Night Elf | 945.3 | Undead 945.1 / Night Elf | Undead (945.1) | 957.0 | -11.9 | 941.1 (+0.4%) |
| 24 | Frost | High Order | 943.6 | Undead 939.1 / High Order | High Order (943.6) | 944.7 | -1.1 | 943.6 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 909.1 | Undead / Gnome 906.3 | Undead (909.1) | 920.7 | -11.6 | 903.1 (+0.7%) |
| 26 | Rogue Subtlety | Night Elf | 885.7 | Undead 884.1 / Night Elf | Night Elf (885.7) | 881.7 | +4.0 | 880.8 (+0.6%) |
| 27 | Rogue Mutilate | Undead | 863.4 | Undead / Gnome 859.0 | Undead (863.4) | 866.1 | -2.7 | 857.9 (+0.6%) |
| 28 | Smite | Undead | 781.0 | Undead / Gnome 756.6 | Undead (781.0) | 781.0 | +0.0 | 781.0 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Night Elf | 862.2 | 861.5 (at Night Elf 862.2) | 862.2 |
| hunter__beast-mastery-tallstrider | Orc | 1136.9 | 1136.9 (at Orc 1136.9) | 1136.9 |
| hunter__beast-mastery-wolf | Orc | 1150.3 | 1150.5 (at Orc 1150.3) | 1150.3 |
| hunter__marksmanship-tallstrider | Night Elf | 1222.2 | 1220.9 (at Orc 1221.4) | 1222.2 |
| hunter__marksmanship-wolf | Night Elf | 1228.8 | 1228.3 (at Orc 1228.3) | 1228.8 |
| hunter__survival-tallstrider | Orc | 1006.5 | 1007.4 (at Orc 1006.5) | 1006.5 |
| hunter__survival-wolf | Orc | 1015.1 | 1014.5 (at Orc 1015.1) | 1015.1 |
| paladin__level_60_shock_ret | Undead | 1030.5 | 1030.2 (at Undead 1030.5) | 1030.6 |
| paladin__level_60_sub_holy | Undead | 1090.1 | 1091.2 (at Undead 1090.1) | 1090.1 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 960.0 | 952.7 (at Windshaper 960.0) | 953.1 |
| shaman__enhancement-imp-gw | Orc | 1152.5 | 1149.8 (at Orc 1152.5) | 1151.1 |
| shaman__enhancement-mana-tide | Orc | 1062.5 | 1055.1 (at Orc 1062.5) | 1056.0 |
| shaman__enhancement-water-shield | Orc | 1118.6 | 1111.3 (at Orc 1118.6) | 1113.4 |
| warlock__affliction_shadow_bolt | Orc | 1015.8 | 1015.6 (at Orc 1015.8) | 1015.8 |

Top over bottom: 1.68x

What moved / findings:

- Pass 30 (0facd94, 2026-11-04, full re-sweep): no new finding. Every move traces to its own class: Feral +25.8 and Arcane +7.9 (74cc2b8e3), Ret +11.8 (3f4d44d4a), Enhancement +8.6 and its variants +1.4 to +6.5 (3e4796fe7 regear, 87922bb77 hotfix), Elemental +7.0 and Mana Tide +6.9 (87922bb77: Lightning Bolt, Chain Lightning, shocks), the six rogues +4.2 to +6.0 (31c10b61c), Destruction Fire +0.8 (c8a7b4ac3), Arms +0.5 (9173d087a; request unchanged). Hunters, the other mages and warlocks, priests, Balance and Fury identical to 0.1: nothing shared leaked (tank, healer, mana-threat and raid-damage changes in sim/core move no DPS build).
- Published against current: 13 builds off by more than 1.5 (Feral +26.5, SF Swords -11.9, SF Daggers -11.6, Ret +11.0, Enhancement +9.1, Arcane +7.9, Combat Daggers +7.9, Elemental +7.3, ...). Already open as results-20261104-1 / -2 (metas lag the regears; phase 5 re-sim brief c40ede3b5); independent confirmation here. The stale numbers misorder the published ranking: Feral is 2 places low (behind both Furies, ahead of them now) and Combat Daggers sits under Balance (now 2.4 above).
- Best race: the report race is best everywhere, also with the standards 29 race gear applied (sweep.py OVERRIDES=1 over the 27 builds with req/races files). Seal Fate Swords' Undead ties Night Elf and Gnome (0.2 under).
- Gear: audit1b.py 19 of 19 "5a PASS | 1b PASS".
- Ranking: Feral 5th (was 6th), Enhancement 4th; Smite still last. Top over bottom 1.68x.


</details>

<details><summary>Previous §1 (6b480b0, 2026-11-04)</summary>

### 1 (superseded 2026-11-04, 0facd94) Cross-spec table (master 6b480b0: warrior hotfix push 113539 (7cd399e88, e07adf11b), rogue hotfix push 113483 (316a600ac), Forever downranking in sim/core (8f304b240, b57f5cc0a), shaman Chain Lightning 0.714 (a4fc1d715), item database for 70755 and random suffixes (993314e0e, bd00cd090), labeled random streams (ca0ca1285); full re-sweep 2026-11-04)

5000 iterations, seed 1, race overrides, on the 6b480b0 requests and binary. "Before" is the f331f0c table. The loop's 20k master run matches 63 of 68 metas within 0.5; the other five are rogue metas not set after the hotfix re-sim (results-20261104-1; builds.json matches). The shaman metas are now current. `audit1b.py`: 19 of 19 "5a PASS | 1b PASS".

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (f331f0c) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1314.4 | Windshaper 1309.8 / Night Elf | Night Elf (1314.4) | 1313.7 | +0.7 | 1314.4 (+0.0%) |
| 2 | Marksmanship | Orc | 1254.6 | Orc / Night Elf 1254.0 | Orc (1254.6) | 1254.3 | +0.3 | 1254.6 (+0.0%) |
| 3 | Beast Mastery | Orc | 1195.7 | Orc / Night Elf 1190.2 | Orc (1195.7) | 1195.6 | +0.1 | 1195.7 (+0.0%) |
| 4 | Enhancement | Orc | 1159.9 | Orc / Dwarf 1152.1 | Orc (1159.9) | 1159.4 | +0.5 | 1159.9 (+0.0%) |
| 5 | Fury (two-hand) | Orc | 1150.7 | Orc / Night Elf 1144.2 | Orc (1150.7) | 1151.0 | -0.3 | 1170.7 (-1.7%) |
| 6 | Feral | Night Elf | 1139.7 | Windshaper 1122.9 / Night Elf | Night Elf (1139.7) | 1139.0 | +0.7 | 1139.7 (+0.0%) |
| 7 | Fury (dual wield) | Orc | 1135.8 | Orc / Night Elf 1131.0 | Orc (1135.8) | 1136.0 | -0.2 | 1153.6 (-1.5%) |
| 8 | Retribution | Undead | 1091.3 | Undead / Human 1087.6 | Undead (1091.3) | 1092.1 | -0.8 | 1091.3 (+0.0%) |
| 9 | Arms | Orc | 1088.0 | Orc / Night Elf 1083.3 | Orc (1088.0) | 1088.0 | +0.0 | 1097.9 (-0.9%) |
| 10 | Frostfire | Human | 1065.7 | Undead 1058.3 / Human | Human (1065.7) | 1064.3 | +1.4 | 1065.7 (+0.0%) |
| 11 | Destruction | Orc | 1063.2 | Orc / Human 1060.8 | Orc (1063.2) | 1063.4 | -0.2 | 1063.2 (+0.0%) |
| 12 | Fire | Human | 1058.2 | Undead 1057.2 / Human | Human (1058.2) | 1057.9 | +0.3 | 1058.2 (+0.0%) |
| 13 | Demonology | Orc | 1055.3 | Orc / Human 1051.7 | Orc (1055.3) | 1053.9 | +1.4 | 1055.3 (+0.0%) |
| 14 | Survival | Orc | 1041.1 | Orc / Night Elf 1034.1 | Orc (1041.1) | 1041.2 | -0.1 | 1041.1 (+0.0%) |
| 15 | Affliction | Undead | 1034.2 | Undead / Human 1030.4 | Undead (1034.2) | 1034.1 | +0.1 | 1034.2 (+0.0%) |
| 16 | Destruction Fire | Undead | 997.1 | Undead / Human 992.1 | Undead (997.1) | 996.7 | +0.4 | 997.1 (+0.0%) |
| 17 | Elemental | Windshaper | 970.4 | Windshaper / Dwarf 956.2 | Windshaper (970.4) | 970.1 | +0.3 | 970.4 (+0.0%) |
| 18 | Arcane | Gnome | 962.3 | Undead 961.1 / Gnome | Gnome (962.3) | 962.3 | +0.0 | 962.3 (+0.0%) |
| 19 | Rogue Combat Swords | Orc | 959.0 | Orc / Gnome 954.9 | Undead (958.3) | 963.5 | -5.2 | 963.8 (-0.5%) |
| 20 | Balance | Night Elf | 952.1 | Tauren 940.9 / Night Elf | Night Elf (952.1) | 952.2 | -0.1 | 952.1 (+0.0%) |
| 21 | Rogue Combat Daggers | Gnome | 950.0 | Undead 949.8 / Gnome | Undead (949.8) | 946.6 | +3.2 | 947.3 (+0.3%) |
| 22 | Shadow | Undead | 948.6 | Undead / Human 945.4 | Undead (948.6) | 948.7 | -0.1 | 948.6 (+0.0%) |
| 23 | Frost | High Order | 943.6 | Undead 939.1 / High Order | High Order (943.6) | 944.7 | -1.1 | 943.6 (+0.0%) |
| 24 | Rogue Seal Fate Swords | Undead | 941.1 | Undead / Night Elf 939.3 | Undead (941.1) | 957.0 | -15.9 | 957.7 (-1.7%) |
| 25 | Rogue Seal Fate Daggers | Undead | 903.1 | Undead / Gnome 901.7 | Undead (903.1) | 920.7 | -17.6 | 921.3 (-2.0%) |
| 26 | Rogue Subtlety | Night Elf | 880.8 | Undead 879.1 / Night Elf | Night Elf (880.8) | 881.7 | -0.9 | 881.2 (-0.0%) |
| 27 | Rogue Mutilate | Undead | 857.9 | Undead / Gnome 854.8 | Undead (857.9) | 866.1 | -8.2 | 866.4 (-1.0%) |
| 28 | Smite | Undead | 781.0 | Undead / Gnome 756.6 | Undead (781.0) | 781.0 | +0.0 | 781.0 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Night Elf | 862.2 | 861.5 (at Night Elf 862.2) | 862.2 |
| hunter__beast-mastery-tallstrider | Orc | 1136.9 | 1136.9 (at Orc 1136.9) | 1136.9 |
| hunter__beast-mastery-wolf | Orc | 1150.3 | 1150.5 (at Orc 1150.3) | 1150.3 |
| hunter__marksmanship-tallstrider | Night Elf | 1222.2 | 1220.9 (at Orc 1221.4) | 1222.2 |
| hunter__marksmanship-wolf | Night Elf | 1228.8 | 1228.3 (at Orc 1228.3) | 1228.8 |
| hunter__survival-tallstrider | Orc | 1006.5 | 1007.4 (at Orc 1006.5) | 1006.5 |
| hunter__survival-wolf | Orc | 1015.1 | 1014.5 (at Orc 1015.1) | 1015.1 |
| paladin__level_60_shock_ret | Undead | 1030.6 | 1030.2 (at Undead 1030.6) | 1030.5 |
| paladin__level_60_sub_holy | Undead | 1090.1 | 1091.2 (at Undead 1090.1) | 1090.1 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 953.1 | 952.7 (at Windshaper 953.1) | 953.1 |
| shaman__enhancement-imp-gw | Orc | 1151.1 | 1149.8 (at Orc 1151.1) | 1151.1 |
| shaman__enhancement-mana-tide | Orc | 1056.0 | 1055.1 (at Orc 1056.0) | 1056.0 |
| shaman__enhancement-water-shield | Orc | 1113.4 | 1111.3 (at Orc 1113.4) | 1113.4 |
| warlock__affliction_shadow_bolt | Orc | 1015.8 | 1015.6 (at Orc 1015.8) | 1015.8 |

Top over bottom: 1.68x

What moved / findings:

- Pass 29 (6b480b0, 2026-11-04, full re-sweep): no new finding. Every move traces to its own class. Warriors: Fury 2H -20.0 (1150.7), Fury DW -17.8 (1135.8), Arms -9.9 (1088.0), from hotfix push 113539 (Raging Blows out, Reckless Swings on the GCD, Spearing Strike, tree); published within 0.3. Rogues: Seal Fate Daggers -18.2, Seal Fate Swords -16.6, Mutilate -8.5, Combat Swords -4.8, Combat Daggers +2.7, Subtlety -0.4, from hotfix push 113483 (316a600ac). Every other class is identical to f331f0c to 0.1, so the shared changes (downranking in sim/core, Power Infusion healing, the absorb pipeline, the 70755 / random-suffix database, labeled random streams) moved no DPS number.
- Published against current: within 1.4 everywhere except five rogue metas (-17.6 to +3.2), already filed as results-20261104-1 (independent confirmation at 5k). The shaman gaps (+199 to +276 before) are gone.
- Best race: the report race is the best race within noise. Combat Swords' Undead is 0.7 under Orc; Combat Daggers' Undead 0.2 under Gnome.
- Ranking: Enhancement passes both Furies (4th); Fury DW drops below Feral, Arms below Ret. Smite still last. Top over bottom 1.68x.

### 1 (superseded 2026-11-04, 6b480b0) Cross-spec table (master f331f0c: Salvation dropped from the raid buffs (90e0bb01a), the druid rotation finds (d560d30b8), Holy Strike ahead of Judgement for Ret and sub-Holy (e799dccfa), Smite's Spiritual Guidance build (da726bbe1), the standards 37 gating of notes-only values outside Forever (13c34f20f); full re-sweep 2026-11-04; the two Fury rows re-swept on fb584ea, the warrior follow-up 7b4dc5d97)

5000 iterations, seed 1, race overrides, on the f331f0c requests and binary (the loop's shared CLI). "Before" is the f5c99ad table. The loop's 20k master run matches 62 of 68 metas within 0.5. The other six are the shaman metas, still at their 2026-11-02 values (results-20261102-1); the deployed builds.json matches all 68. `audit1b.py`: 19 of 19 "5a PASS | 1b PASS".

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (f5c99ad) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1314.4 | Windshaper 1309.8 / Night Elf | Night Elf (1314.4) | 1313.7 | +0.7 | 1314.4 (+0.0%) |
| 2 | Marksmanship | Orc | 1254.6 | Orc / Night Elf 1254.0 | Orc (1254.6) | 1254.3 | +0.3 | 1254.6 (+0.0%) |
| 3 | Beast Mastery | Orc | 1195.7 | Orc / Night Elf 1190.2 | Orc (1195.7) | 1195.6 | +0.1 | 1195.7 (+0.0%) |
| 4 | Fury (two-hand) | Orc | 1172.3 | Orc / Night Elf 1166.1 | Orc (1172.3) | 1173.3 | -1.0 | 1170.7 (+0.1%) (fb584ea) |
| 5 | Enhancement | Orc | 1159.9 | Orc / Dwarf 1152.1 | Orc (1159.9) | 883.5 | +276.4 | 1159.5 (+0.0%) |
| 6 | Fury (dual wield) | Orc | 1152.5 | Orc / Night Elf 1146.8 | Orc (1152.5) | 1153.0 | -0.5 | 1153.6 (-0.1%) (fb584ea) |
| 7 | Feral | Night Elf | 1139.7 | Windshaper 1122.9 / Night Elf | Night Elf (1139.7) | 1139.0 | +0.7 | 1131.0 (+0.8%) |
| 8 | Arms | Orc | 1097.9 | Orc / Night Elf 1092.5 | Orc (1097.9) | 1097.7 | +0.2 | 1097.9 (+0.0%) |
| 9 | Retribution | Undead | 1091.3 | Undead / Human 1087.6 | Undead (1091.3) | 1092.1 | -0.8 | 1090.7 (+0.1%) |
| 10 | Frostfire | Human | 1065.7 | Undead 1058.3 / Human | Human (1065.7) | 1064.3 | +1.4 | 1065.7 (+0.0%) |
| 11 | Destruction | Orc | 1063.2 | Orc / Human 1060.8 | Orc (1063.2) | 1063.4 | -0.2 | 1063.2 (+0.0%) |
| 12 | Fire | Human | 1058.2 | Undead 1057.2 / Human | Human (1058.2) | 1057.9 | +0.3 | 1058.2 (+0.0%) |
| 13 | Demonology | Orc | 1055.3 | Orc / Human 1051.7 | Orc (1055.3) | 1053.9 | +1.4 | 1055.3 (+0.0%) |
| 14 | Survival | Orc | 1041.1 | Orc / Night Elf 1034.1 | Orc (1041.1) | 1041.2 | -0.1 | 1041.1 (+0.0%) |
| 15 | Affliction | Undead | 1034.2 | Undead / Human 1030.4 | Undead (1034.2) | 1034.1 | +0.1 | 1015.8 (+1.8%) |
| 16 | Destruction Fire | Undead | 997.1 | Undead / Human 992.1 | Undead (997.1) | 996.7 | +0.4 | 997.1 (+0.0%) |
| 17 | Elemental | Windshaper | 970.4 | Windshaper / Dwarf 956.2 | Windshaper (970.4) | 768.5 | +201.9 | 970.4 (+0.0%) |
| 18 | Rogue Combat Swords | Orc | 963.8 | Orc / Gnome 959.8 | Undead (963.3) | 963.5 | -0.2 | 963.8 (+0.0%) |
| 19 | Arcane | Gnome | 962.3 | Undead 961.1 / Gnome | Gnome (962.3) | 962.3 | +0.0 | 962.3 (+0.0%) |
| 20 | Rogue Seal Fate Swords | Undead | 957.7 | Undead / Night Elf 955.9 | Undead (957.7) | 957.0 | +0.7 | 957.7 (+0.0%) |
| 21 | Balance | Night Elf | 952.1 | Tauren 940.9 / Night Elf | Night Elf (952.1) | 952.2 | -0.1 | 950.9 (+0.1%) |
| 22 | Shadow | Undead | 948.6 | Undead / Human 945.4 | Undead (948.6) | 948.7 | -0.1 | 948.6 (+0.0%) |
| 23 | Rogue Combat Daggers | Undead | 947.3 | Undead / Gnome 946.3 | Undead (947.3) | 946.6 | +0.7 | 947.3 (+0.0%) |
| 24 | Frost | High Order | 943.6 | Undead 939.1 / High Order | High Order (943.6) | 944.7 | -1.1 | 943.6 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 921.3 | Undead / Gnome 919.5 | Undead (921.3) | 920.7 | +0.6 | 921.3 (+0.0%) |
| 26 | Rogue Subtlety | Night Elf | 881.2 | Undead 879.9 / Night Elf | Night Elf (881.2) | 881.7 | -0.5 | 881.2 (+0.0%) |
| 27 | Rogue Mutilate | Undead | 866.4 | Undead / Gnome 862.0 | Undead (866.4) | 866.1 | +0.3 | 866.4 (+0.0%) |
| 28 | Smite | Undead | 781.0 | Undead / Gnome 756.6 | Undead (781.0) | 781.0 | +0.0 | 761.9 (+2.5%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Night Elf | 862.2 | 861.5 (at Night Elf 862.2) | 862.2 |
| hunter__beast-mastery-tallstrider | Orc | 1136.9 | 1136.9 (at Orc 1136.9) | 1136.9 |
| hunter__beast-mastery-wolf | Orc | 1150.3 | 1150.5 (at Orc 1150.3) | 1150.3 |
| hunter__marksmanship-tallstrider | Night Elf | 1222.2 | 1220.9 (at Orc 1221.4) | 1222.2 |
| hunter__marksmanship-wolf | Night Elf | 1228.8 | 1228.3 (at Orc 1228.3) | 1228.8 |
| hunter__survival-tallstrider | Orc | 1006.5 | 1007.4 (at Orc 1006.5) | 1006.5 |
| hunter__survival-wolf | Orc | 1015.1 | 1014.5 (at Orc 1015.1) | 1015.1 |
| paladin__level_60_shock_ret | Undead | 1030.5 | 1030.2 (at Undead 1030.5) | 1030.5 |
| paladin__level_60_sub_holy | Undead | 1090.1 | 1091.2 (at Undead 1090.1) | 1090.0 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 953.1 | 753.2 (at Windshaper 953.1) | 953.1 |
| shaman__enhancement-imp-gw | Orc | 1151.1 | 879.3 (at Orc 1151.1) | 1151.9 |
| shaman__enhancement-mana-tide | Orc | 1056.0 | 795.8 (at Orc 1056.0) | 1056.0 |
| shaman__enhancement-water-shield | Orc | 1113.4 | 834.8 (at Orc 1113.4) | 1113.4 |
| warlock__affliction_shadow_bolt | Orc | 1015.8 | 1015.6 (at Orc 1015.8) | 1015.6 (f23ea25, 20k; new variant) |

Top over bottom: 1.68x

What moved / findings:

- Pass 28 (fb584ea, 2026-11-04, warrior-only re-sweep): no new finding. The only sim inputs that changed are the four Fury requests (7b4dc5d97: dual wield rotation, two-hand Unbridled Wrath 5/5). Fury 2H +1.6 (1172.3, published 1173.3) and Fury DW -1.1 (1152.5, published 1153.0), both within 5k noise of the worker's 20k numbers; Orc stays best by 5.7 / 6.2. Standards 38 / 39 are rulings with no sim change yet; the UI Salvation removal doesn't reach the requests (none carry it). No sim/ or database change, so no other build can move. Ranking unchanged.
- Pass 27 (f331f0c, 2026-11-04, full re-sweep): no new finding. Every move traces to its own class: Feral +8.7 and Balance +1.2 (the druid rotation finds, d560d30b8); Smite +19.1, 761.9 -> 781.0 (Spiritual Guidance, da726bbe1; published 781.0); Ret +0.6 and sub-Holy +0.1 (Holy Strike first, e799dccfa); Affliction +18.4 (the Wrack preset, already in pass 26). Enhancement +0.4 and imp-gw -0.8 are 5k noise. Nothing moved in a class whose code didn't change, so nothing shared leaked.
- Shared changes: Salvation is gone from all requests, race files and mksettings. It only lowered threat, so no DPS moved. The standards 37 gates (shaman, hunter, warlock, warrior, rogue) change only non-Forever runs, and every Forever number is unchanged.
- Published against current: every build is within 1.4 at 5k except the six shamans (+199 to +276, stale metas, results-20261102-1).
- Best race: the report race is the best race everywhere within noise. Combat Swords' Undead is 0.5 under Orc, and the MM tallstrider / wolf builds' Orc is 0.8 / 0.5 under Night Elf.
- Ranking: unchanged except Smite (781.0, still last). Top over bottom 1.68x (was 1.73x).

</details>

<details><summary>Previous §1 (f5c99ad, 2026-11-03)</summary>

### 1 (superseded 2026-11-04, f331f0c) Cross-spec table (master f5c99ad: round 70753, client 1.60.1.70753, the November 2 development notes and the 2026-11-03 hunter hotfix in all nine classes, Classic's race base attributes (7598b8015); full re-sweep 2026-11-03)

5000 iterations, seed 1, race overrides, on the f5c99ad requests and binary (the loop's shared CLI). "Before" is the a0b3069 table. The loop's 20k master run matches every meta within 0.5 but the six shaman builds, whose metas are intentionally stale until the phase 3 regeneration (Enhancement +276, Elemental +202). `audit1b.py`: 19 of 19 "5a PASS | 1b PASS".

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (a0b3069) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1314.4 | Windshaper 1309.8 / Night Elf | Night Elf (1314.4) | 1313.7 | +0.7 | 1090.4 (+20.5%) |
| 2 | Marksmanship | Orc | 1254.6 | Orc / Night Elf 1254.0 | Orc (1254.6) | 1254.3 | +0.3 | 1065.8 (+17.7%) |
| 3 | Beast Mastery | Orc | 1195.7 | Orc / Night Elf 1190.2 | Orc (1195.7) | 1195.6 | +0.1 | 1045.9 (+14.3%) |
| 4 | Fury (two-hand) | Orc | 1170.7 | Orc / Night Elf 1163.0 | Orc (1170.7) | 1169.9 | +0.8 | 1045.7 (+12.0%) |
| 5 | Enhancement | Orc | 1159.5 | Orc / Dwarf 1151.5 | Orc (1159.5) | 883.5 | +276.0 | 883.0 (+31.3%) |
| 6 | Fury (dual wield) | Orc | 1153.6 | Orc / Night Elf 1146.9 | Orc (1153.6) | 1152.6 | +1.0 | 1041.6 (+10.8%) |
| 7 | Feral | Night Elf | 1131.0 | Windshaper 1113.9 / Night Elf | Night Elf (1131.0) | 1131.1 | -0.1 | 942.4 (+20.0%) |
| 8 | Arms | Orc | 1097.9 | Orc / Night Elf 1092.5 | Orc (1097.9) | 1097.7 | +0.2 | 1008.7 (+8.8%) |
| 9 | Retribution | Undead | 1090.7 | Undead / Human 1086.7 | Undead (1090.7) | 1090.9 | -0.2 | 1039.2 (+5.0%) |
| 10 | Frostfire | Human | 1065.7 | Undead 1058.3 / Human | Human (1065.7) | 1064.3 | +1.4 | 1065.7 (+0.0%) |
| 11 | Destruction | Orc | 1063.2 | Orc / Human 1060.8 | Orc (1063.2) | 1063.4 | -0.2 | 997.3 (+6.6%) |
| 12 | Fire | Human | 1058.2 | Undead 1057.2 / Human | Human (1058.2) | 1057.9 | +0.3 | 1057.9 (+0.0%) |
| 13 | Demonology | Orc | 1055.3 | Orc / Human 1051.7 | Orc (1055.3) | 1053.9 | +1.4 | 1055.6 (-0.0%) |
| 14 | Survival | Orc | 1041.1 | Orc / Night Elf 1034.1 | Orc (1041.1) | 1041.2 | -0.1 | 1024.8 (+1.6%) |
| 15 | Affliction (Wrack, Imp sacrificed; f23ea25, 20k) | Undead | 1034.1 | Undead / Human 1030.7 | Undead (1034.1) | 1034.1 | +0.0 | 1015.8 (+1.8%, new preset) |
| 16 | Destruction Fire | Undead | 997.1 | Undead / Human 992.1 | Undead (997.1) | 996.7 | +0.4 | 977.4 (+2.0%) |
| 17 | Elemental | Windshaper | 970.4 | Windshaper / Dwarf 956.2 | Windshaper (970.4) | 768.5 | +201.9 | 769.0 (+26.2%) |
| 18 | Rogue Combat Swords | Orc | 963.8 | Orc / Gnome 959.8 | Undead (963.3) | 963.5 | -0.2 | 782.1 (+23.2%) |
| 19 | Arcane | Gnome | 962.3 | Undead 961.1 / Gnome | Gnome (962.3) | 962.3 | +0.0 | 939.2 (+2.5%) |
| 20 | Rogue Seal Fate Swords | Undead | 957.7 | Undead / Night Elf 955.9 | Undead (957.7) | 957.0 | +0.7 | 747.3 (+28.2%) |
| 21 | Balance | Night Elf | 950.9 | Tauren 940.2 / Night Elf | Night Elf (950.9) | 951.5 | -0.6 | 891.9 (+6.6%) |
| 22 | Shadow | Undead | 948.6 | Undead / Human 945.4 | Undead (948.6) | 948.7 | -0.1 | 948.7 (-0.0%) |
| 23 | Rogue Combat Daggers | Undead | 947.3 | Undead / Gnome 946.3 | Undead (947.3) | 946.6 | +0.7 | 791.6 (+19.7%) |
| 24 | Frost | High Order | 943.6 | Undead 939.1 / High Order | High Order (943.6) | 944.7 | -1.1 | 943.6 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 921.3 | Undead / Gnome 919.5 | Undead (921.3) | 920.7 | +0.6 | 752.9 (+22.4%) |
| 26 | Rogue Subtlety (f23ea25, 20k) | Night Elf | 881.7 | Undead 880.2 / Night Elf | Night Elf (881.7) | 881.7 | +0.0 | 733.3 (+20.2%) |
| 27 | Rogue Mutilate | Undead | 866.4 | Undead / Gnome 862.0 | Undead (866.4) | 866.1 | +0.3 | 743.6 (+16.5%) |
| 28 | Smite | Undead | 761.9 | Undead / Gnome 735.5 | Undead (761.9) | 762.0 | -0.1 | 761.2 (+0.1%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Night Elf | 862.2 | 861.5 (at Night Elf 862.2) | 853.7 |
| hunter__beast-mastery-tallstrider | Orc | 1136.9 | 1136.9 (at Orc 1136.9) | 988.1 |
| hunter__beast-mastery-wolf | Orc | 1150.3 | 1150.5 (at Orc 1150.3) | 1002.0 |
| hunter__marksmanship-tallstrider | Night Elf | 1222.2 | 1220.9 (at Orc 1221.4) | 1033.7 |
| hunter__marksmanship-wolf | Night Elf | 1228.8 | 1228.3 (at Orc 1228.3) | 1041.5 |
| hunter__survival-tallstrider | Orc | 1006.5 | 1007.4 (at Orc 1006.5) | 990.1 |
| hunter__survival-wolf | Orc | 1015.1 | 1014.5 (at Orc 1015.1) | 998.9 |
| paladin__level_60_shock_ret | Undead | 1030.5 | 1030.2 (at Undead 1030.5) | 974.9 |
| paladin__level_60_sub_holy | Undead | 1090.0 | 1089.8 (at Undead 1090.0) | 1037.3 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 953.1 | 753.2 (at Windshaper 953.1) | 752.7 |
| shaman__enhancement-imp-gw | Orc | 1151.9 | 879.3 (at Orc 1151.9) | 878.9 |
| shaman__enhancement-mana-tide | Orc | 1056.0 | 795.8 (at Orc 1056.0) | 795.2 |
| shaman__enhancement-water-shield | Orc | 1113.4 | 834.8 (at Orc 1113.4) | 834.0 |
| warlock__affliction_shadow_bolt (was the base Affliction; f23ea25, 20k) | Orc | 1015.6 | 1015.6 (at Orc 1015.6) | 1015.8 |

Top over bottom: 1.73x

What moved / findings:

- Pass 26 (f23ea25, 2026-11-03, targeted 20k sweep of the changed builds, not a full re-sweep): Affliction's preset is now the Wrack build with the Imp sacrificed (dc0a0fcfa, 734fe0e93), Undead 1034.1, best race (Orc 1032.8, Human 1030.7); the old Shadow Bolt build is the variant warlock__affliction_shadow_bolt, Orc 1015.6, best race. Affliction stays 15th. Subtlety meta race fixed to NightElf (5b766ca2b), still best. Enhancement Earth Shock hold (203b686f6): +0.2, Orc still best on level60 and imp-gw. audit1b 19 of 19 pass. No new finding.
- Every move traces to its own class's round 70753 port (`orchestration/round_70753/<class>.md`, whose final numbers match this sweep): the hunter hotfix and notes shares (Lone Wolf +224, MM +189, BM +150, Survival +16), the druid notes (Feral +189, Balance +59), the rogue rework (+123 to +210), the warrior rework (Fury 2H +125, Fury +112, Arms +89), Ret's Vengeance and Holy Two-Handed Specialization (+52), the warlocks' Shadow and Flame and Wrack (Destruction +66, Destruction Fire +20, the new Affliction Wrack variant), the shaman notes (Enhancement +277, Elemental +201), Arcane +23 (its talent re-search on 70753). Mage (but Arcane), Shadow, Smite, Affliction and Demonology are within 0.7: no leak from the shared changes.
- Shared changes: Classic's race base attributes (7598b8015) moved only non-Human, non-Skyborne melee and hunters measurably; the casters' Int / Spi offsets barely changed. The report race is still the best race everywhere within noise (Combat Swords Undead 0.5 under Orc; MM tallstrider / wolf Orc 0.8 / 0.5 under Night Elf).
- Shared raid assumptions: the 45 base requests' raid buffs, debuffs and blessings differ only by role (casters without the melee totems, each class's own buffs left out). Feral alone lacks Mana Spring among mana users: 0.0 DPS at 20k (1131.1 both ways), not a finding. Salvation still in every request (phase 3 to-do).
- Published against current: base builds within 1.4 at 5k (Frostfire +1.4, Demonology +1.4, Frost -1.1); shamans excepted as above.
- Notes-only values (standards 37): spot-checked against the notes' text for druid, hunter, paladin, rogue, shaman, warlock and warrior; all match and are listed in their round files. Hunter gating is results-20261103-2.
- Ranking: hunters take 1 to 3, Enhancement 5th, Feral 7th; rogues 18 to 27, Smite last. Top over bottom 1.73x (was 1.49x).

</details>

<details><summary>Previous §1 (a0b3069, 2026-11-03)</summary>

### 1 (superseded 2026-11-03, f5c99ad) Cross-spec table (master a0b3069: Ice Lance shares Fire Blast's cooldown (d7541708d), the warlocks' Bane of Doom hold (58a1c3593), the ranged hunters without the Sapper and Affliction as an Orc (b33ad307d); full re-sweep 2026-11-03)

5000 iterations, seed 1, race overrides, on the a0b3069 requests and binary. "Before" is the 796495d table. The loop's 20k master run matches every meta within 0.5 (0 of 73 moved). `audit1b.py`: 20 of 20 pass.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (796495d) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1090.4 | Windshaper 1090.0 / Night Elf | Night Elf (1090.4) | 1089.9 | +0.5 | 1090.5 (-0.0%) |
| 2 | Marksmanship | Orc | 1065.8 | Orc / Night Elf 1060.6 | Orc (1065.8) | 1066.3 | -0.5 | 1065.9 (-0.0%) |
| 3 | Frostfire | Human | 1065.7 | Orc 1058.8 / Human | Human (1065.7) | 1064.3 | +1.4 | 1076.2 (-1.0%) |
| 4 | Fire | Gnome | 1057.9 | Undead 1054.0 / Gnome | Human (1056.4) | 1057.1 | -0.7 | 1057.9 (+0.0%) |
| 5 | Demonology | Orc | 1055.6 | Orc / Human 1051.7 | Orc (1055.6) | 1054.5 | +1.1 | 1053.9 (+0.2%) |
| 6 | Beast Mastery | Orc | 1045.9 | Orc / Night Elf 1037.1 | Orc (1045.9) | 1046.5 | -0.6 | 1046.2 (-0.0%) |
| 7 | Fury (two-hand) | Orc | 1045.7 | Orc / High Order 1039.8 | Orc (1045.7) | 1044.4 | +1.3 | 1045.7 (+0.0%) |
| 8 | Fury (dual wield) | Orc | 1041.6 | Orc / High Order 1037.3 | Orc (1041.6) | 1041.5 | +0.1 | 1041.6 (+0.0%) |
| 9 | Retribution | Undead | 1039.2 | Undead / Human 1032.7 | Undead (1039.2) | 1039.3 | -0.1 | 1039.2 (+0.0%) |
| 10 | Survival | Orc | 1024.8 | Orc / Night Elf 1015.6 | Orc (1024.8) | 1024.6 | +0.2 | 1024.8 (+0.0%) |
| 11 | Affliction | Orc | 1015.8 | Orc / Human 1013.9 | Orc (1015.8) | 1015.8 | +0.0 | 1013.7 (+0.2%) |
| 12 | Arms | Undead | 1008.7 | Undead / High Order 1002.9 | Undead (1008.7) | 1008.7 | +0.0 | 1008.7 (+0.0%) |
| 13 | Destruction | Orc | 997.3 | Orc / Human 994.5 | Orc (997.3) | 997.5 | -0.2 | 994.9 (+0.2%) |
| 14 | Destruction Fire | Undead | 977.4 | Undead / Human 972.8 | Undead (977.4) | 977.1 | +0.3 | 976.7 (+0.1%) |
| 15 | Shadow | Undead | 948.7 | Undead / Human 945.4 | Undead (948.7) | 948.7 | +0.0 | 948.7 (+0.0%) |
| 16 | Frost | High Order | 943.6 | Undead 939.3 / High Order | High Order (943.6) | 944.7 | -1.1 | 943.6 (+0.0%) |
| 17 | Feral | Night Elf | 942.4 | Windshaper 931.3 / Night Elf | Night Elf (942.4) | 942.5 | -0.1 | 942.4 (+0.0%) |
| 18 | Arcane | Gnome | 939.2 | Undead 938.0 / Gnome | Gnome (939.2) | 937.5 | +1.7 | 939.2 (+0.0%) |
| 19 | Balance | Night Elf | 891.9 | Tauren 882.5 / Night Elf | Night Elf (891.9) | 892.3 | -0.4 | 891.9 (+0.0%) |
| 20 | Enhancement | Orc | 883.0 | Orc / Dwarf 876.7 | Orc (883.0) | 883.5 | -0.5 | 883.0 (+0.0%) |
| 21 | Rogue Combat Daggers | Undead | 791.6 | Undead / Gnome 787.5 | Undead (791.6) | 790.8 | +0.8 | 791.6 (+0.0%) |
| 22 | Rogue Combat Swords | Undead | 782.1 | Undead / High Order 775.6 | Undead (782.1) | 782.1 | +0.0 | 782.1 (+0.0%) |
| 23 | Elemental | Windshaper | 769.0 | Windshaper / Dwarf 758.9 | Windshaper (769.0) | 768.5 | +0.5 | 769.0 (+0.0%) |
| 24 | Smite | Undead | 761.2 | Undead / Gnome 735.5 | Undead (761.2) | 761.4 | -0.2 | 761.2 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 752.9 | Undead / Gnome 748.8 | Undead (752.9) | 752.9 | +0.0 | 752.9 (+0.0%) |
| 26 | Rogue Seal Fate Swords | Undead | 747.3 | Undead / High Order 739.8 | Undead (747.3) | 747.1 | +0.2 | 747.3 (+0.0%) |
| 27 | Rogue Mutilate | Undead | 743.6 | Undead / High Order 736.1 | Undead (743.6) | 743.8 | -0.2 | 743.6 (+0.0%) |
| 28 | Rogue Subtlety | Undead | 733.3 | Undead / Night Elf 730.1 | Undead (733.3) | 732.9 | +0.4 | 733.3 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Night Elf | 853.7 | 853.0 (at Night Elf 853.7) | 853.7 |
| hunter__beast-mastery-tallstrider | Orc | 988.1 | 988.5 (at Orc 988.1) | 988.9 |
| hunter__beast-mastery-wolf | Orc | 1002.0 | 1001.8 (at Orc 1002.0) | 1002.3 |
| hunter__marksmanship-tallstrider | Orc | 1033.7 | 1033.2 (at Orc 1033.7) | 1033.8 |
| hunter__marksmanship-wolf | Orc | 1041.5 | 1040.9 (at Orc 1041.5) | 1041.6 |
| hunter__survival-tallstrider | Orc | 990.1 | 990.7 (at Orc 990.1) | 990.1 |
| hunter__survival-wolf | Orc | 998.9 | 998.6 (at Orc 998.9) | 998.9 |
| paladin__level_60_shock_ret | Undead | 974.9 | 974.9 (at Undead 974.9) | 974.9 |
| paladin__level_60_sub_holy | Undead | 1037.3 | 1038.1 (at Undead 1037.3) | 1037.3 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 752.7 | 753.2 (at Windshaper 752.7) | 752.7 |
| shaman__enhancement-imp-gw | Orc | 878.9 | 879.3 (at Orc 878.9) | 878.9 |
| shaman__enhancement-mana-tide | Orc | 795.2 | 795.8 (at Orc 795.2) | 795.2 |
| shaman__enhancement-water-shield | Orc | 834.0 | 834.8 (at Orc 834.0) | 834.0 |

Top over bottom: 1.49x

What moved / findings:

- Every move over 0.5 traces to a commit that changed that build's request or class: Frostfire -10.5 (Ice Lance on Fire Blast's category 19 cooldown, d7541708d, user ruling 2026-11-02); Destruction +2.4, Affliction +2.1 (Orc, b33ad307d, and the Doom hold), Demonology +1.7, Destruction Fire +0.7 (Bane of Doom held into the 2 min cooldowns, 58a1c3593); the ranged hunters -0.1 to -0.8 (no Sapper, b33ad307d). Fire, Frost and Arcane did not move. No other class moved; the shared `sim/core` changes (heal-rank cap, Expected Healing value, raid damage shares, tank score) and Blood Craze touch no DPS build.
- Published against current: every base build and variant within 1.7 at 5k (Arcane +1.7, Frostfire +1.4, Fury 2H +1.3); the 20k run has all 73 within 0.5, so these are 5k noise.
- Best race: the report race is the best race everywhere but Fire (Gnome +1.5 at 5k, +0.7 at 20k last pass: noise). Affliction is now an Orc (fairness-20261101-2 resolved). Frostfire's best Horde race is now Orc (1058.8; Undead before). Top over bottom 1.49x.

</details>

<details><summary>Previous §1 (796495d, 2026-11-02)</summary>

### 1 (superseded 2026-11-03, a0b3069) Cross-spec table (master 796495d: standards 33 caster distances (fa2d49997) and BM at 12 yd (6c357819c), Demonology's own set (be5126ccd, standards 34), the warrior, rogue and MM / Lone Wolf re-searches; full re-sweep 2026-11-02)

5000 iterations, seed 1, race overrides, on the 796495d requests and binary. "Before" is the fa865a3 table (the 5a6e9c6 sweep). The loop's 20k master run matches every meta within 0.5 (0 of 73 moved). `audit1b.py`: 20 of 20 pass (Demonology's 5a now passes on its own set).

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (fa865a3) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1090.5 | Windshaper 1090.0 / Night Elf | Night Elf (1090.5) | 1090.0 | +0.5 | 1087.8 (+0.2%) |
| 2 | Frostfire | Human | 1076.2 | Undead 1069.2 / Human | Human (1076.2) | 1076.0 | +0.2 | 1075.6 (+0.1%) |
| 3 | Marksmanship | Orc | 1065.9 | Orc / Night Elf 1060.7 | Orc (1065.9) | 1066.4 | -0.5 | 1063.7 (+0.2%) |
| 4 | Fire | Gnome | 1057.9 | Undead 1054.0 / Gnome | Human (1056.4) | 1057.1 | -0.7 | 1057.1 (+0.1%) |
| 5 | Demonology | Orc | 1053.9 | Orc / Human 1051.2 | Orc (1053.9) | 1053.3 | +0.6 | 1046.5 (+0.7%) |
| 6 | Beast Mastery | Orc | 1046.2 | Orc / Night Elf 1037.6 | Orc (1046.2) | 1046.9 | -0.7 | 1045.2 (+0.1%) |
| 7 | Fury (two-hand) | Orc | 1045.7 | Orc / High Order 1039.8 | Orc (1045.7) | 1044.4 | +1.3 | 1039.6 (+0.6%) |
| 8 | Fury (dual wield) | Orc | 1041.6 | Orc / High Order 1037.3 | Orc (1041.6) | 1041.5 | +0.1 | 1041.6 (+0.0%) |
| 9 | Retribution | Undead | 1039.2 | Undead / Human 1032.7 | Undead (1039.2) | 1039.3 | -0.1 | 1039.2 (+0.0%) |
| 10 | Survival | Orc | 1024.8 | Orc / Night Elf 1015.6 | Orc (1024.8) | 1024.6 | +0.2 | 1024.8 (+0.0%) |
| 11 | Affliction | Orc | 1013.7 | Orc / Human 1013.1 | Human (1013.1) | 1012.6 | +0.5 | 1014.2 (-0.0%) |
| 12 | Arms | Undead | 1008.7 | Undead / High Order 1002.9 | Undead (1008.7) | 1008.7 | +0.0 | 1008.7 (+0.0%) |
| 13 | Destruction | Orc | 994.9 | Orc / Human 993.5 | Orc (994.9) | 995.9 | -1.0 | 995.0 (-0.0%) |
| 14 | Destruction Fire | Undead | 976.7 | Undead / Human 971.8 | Undead (976.7) | 976.5 | +0.2 | 977.8 (-0.1%) |
| 15 | Shadow | Undead | 948.7 | Undead / Human 945.4 | Undead (948.7) | 948.7 | +0.0 | 948.7 (+0.0%) |
| 16 | Frost | High Order | 943.6 | Undead 939.3 / High Order | High Order (943.6) | 944.7 | -1.1 | 944.0 (-0.0%) |
| 17 | Feral | Night Elf | 942.4 | Windshaper 931.3 / Night Elf | Night Elf (942.4) | 942.5 | -0.1 | 942.4 (+0.0%) |
| 18 | Arcane | Gnome | 939.2 | Undead 938.0 / Gnome | Gnome (939.2) | 937.5 | +1.7 | 939.5 (-0.0%) |
| 19 | Balance | Night Elf | 891.9 | Tauren 882.5 / Night Elf | Night Elf (891.9) | 892.3 | -0.4 | 890.6 (+0.1%) |
| 20 | Enhancement | Orc | 883.0 | Orc / Dwarf 876.7 | Orc (883.0) | 883.5 | -0.5 | 883.0 (+0.0%) |
| 21 | Rogue Combat Daggers | Undead | 791.6 | Undead / Gnome 787.5 | Undead (791.6) | 790.8 | +0.8 | 788.4 (+0.4%) |
| 22 | Rogue Combat Swords | Undead | 782.1 | Undead / High Order 775.6 | Undead (782.1) | 782.1 | +0.0 | 776.5 (+0.7%) |
| 23 | Elemental | Windshaper | 769.0 | Windshaper / Dwarf 758.9 | Windshaper (769.0) | 768.5 | +0.5 | 769.0 (+0.0%) |
| 24 | Smite | Undead | 761.2 | Undead / Gnome 735.5 | Undead (761.2) | 761.4 | -0.2 | 761.2 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 752.9 | Undead / Gnome 748.8 | Undead (752.9) | 752.9 | +0.0 | 751.9 (+0.1%) |
| 26 | Rogue Seal Fate Swords | Undead | 747.3 | Undead / High Order 739.8 | Undead (747.3) | 747.1 | +0.2 | 742.4 (+0.7%) |
| 27 | Rogue Mutilate | Undead | 743.6 | Undead / High Order 736.1 | Undead (743.6) | 743.8 | -0.2 | 742.9 (+0.1%) |
| 28 | Rogue Subtlety | Undead | 733.3 | Undead / Night Elf 730.1 | Undead (733.3) | 732.9 | +0.4 | 732.4 (+0.1%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Night Elf | 853.7 | 853.0 (at Night Elf 853.7) | 855.5 |
| hunter__beast-mastery-tallstrider | Orc | 988.9 | 988.9 (at Orc 988.9) | 987.6 |
| hunter__beast-mastery-wolf | Orc | 1002.3 | 1002.1 (at Orc 1002.3) | 1000.8 |
| hunter__marksmanship-tallstrider | Orc | 1033.8 | 1033.3 (at Orc 1033.8) | 1031.5 |
| hunter__marksmanship-wolf | Orc | 1041.6 | 1041.1 (at Orc 1041.6) | 1039.5 |
| hunter__survival-tallstrider | Orc | 990.1 | 990.7 (at Orc 990.1) | 990.1 |
| hunter__survival-wolf | Orc | 998.9 | 998.6 (at Orc 998.9) | 998.9 |
| paladin__level_60_shock_ret | Undead | 974.9 | 974.9 (at Undead 974.9) | 974.9 |
| paladin__level_60_sub_holy | Undead | 1037.3 | 1038.1 (at Undead 1037.3) | 1037.3 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 752.7 | 753.2 (at Windshaper 752.7) | 753.2 |
| shaman__enhancement-imp-gw | Orc | 878.9 | 879.3 (at Orc 878.9) | 878.9 |
| shaman__enhancement-mana-tide | Orc | 795.2 | 795.8 (at Orc 795.2) | 795.2 |
| shaman__enhancement-water-shield | Orc | 834.0 | 834.8 (at Orc 834.0) | 834.0 |

Top over bottom: 1.49x

What moved / findings:

- Every move over 0.5 traces to a commit that changed that build's request: Demonology +7.4 (own set, 30 yd), Fury 2H +6.1 (f62b4a582 knob re-search), Combat Swords +5.6, Seal Fate Swords +4.9, Combat Daggers +3.2, the other rogues +0.7 to +1.0 (da5be5321 re-search), Lone Wolf +2.7, MM +2.2 and its pet variants (bb8edc2fe Aimed Shot above 40% mana), Balance +1.3 / Wrath -1.8 (36 yd, Night Elf), BM +1.0 (12 yd), Fire +0.8, Destruction Fire -1.1 (30 yd). No shared change leaked into an untouched class.
- Published against current: every base build and variant within 1.7 at 5k (Arcane +1.7, Fury 2H +1.3); the 20k master run has all 73 within 0.5, so these are 5k noise.
- Best race: Fire's 5k shows Gnome +1.5 over Human, but 20k gives Gnome 1057.8 / Human 1057.1 (+0.7, no note). Affliction Orc over Human shrinks to +0.9 at 20k (fairness-20261101-2, still open). Top over bottom 1.49x.
- fairness-20261101-1 (caster range) and fairness-20261031-1 (Demonology set) were resolved on master by standards 33 and 34; the new distances apply the rule evenly (Frostfire / Arcane / Elemental 20, Shadow 22, Fire / Frost / Smite / warlocks 30, Balance 36, MM / Lone Wolf 25, BM 12).

</details>

<details><summary>Previous §1 (fa865a3, 2026-11-02)</summary>

### 1 (superseded 2026-11-02, 796495d) Cross-spec table (master fa865a3: deep Holy Shock Ret dropped, Frostfire the mage default, every meta's published number refreshed from the 2026-11-02 report; sweep reused, 2026-11-02)

No sim, database or gear change since 5a6e9c6 (only `sim/compsearch`, a raid test and removed requests), so the 5a6e9c6 sweep (5000 iterations, seed 1, race overrides) stands as the current run, minus the dropped Shock builds; the loop's 20k master run matches every meta within 0.5 (0 of 73 moved). "Report's published" is now the deployed report's number (3fd9b46d2). `audit1b.py` not rerun (no gear change): 19 of 20, Demonology 5a fails (fairness-20261031-1).

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (5a6e9c6) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1087.8 | Orc 1086.4 / Night Elf | Night Elf (1087.8) | 1087.4 | +0.4 | 1087.8 (+0.0%) |
| 2 | Frostfire | Human | 1075.6 | Undead 1071.3 / Human | Human (1075.6) | 1076.6 | -1.0 | 1075.6 (+0.0%) |
| 3 | Marksmanship | Orc | 1063.7 | Orc / Night Elf 1058.7 | Orc (1063.7) | 1063.7 | +0.0 | 1063.7 (+0.0%) |
| 4 | Fire | Gnome | 1057.1 | Orc 1054.0 / Gnome | Human (1056.7) | 1056.4 | +0.3 | 1057.1 (+0.0%) |
| 5 | Demonology | Orc | 1046.5 | Orc / Human 1044.4 | Orc (1046.5) | 1045.5 | +1.0 | 1046.5 (+0.0%) |
| 6 | Beast Mastery | Orc | 1045.2 | Orc / Night Elf 1035.6 | Orc (1045.2) | 1045.4 | -0.2 | 1045.2 (+0.0%) |
| 7 | Fury (dual wield) | Orc | 1041.6 | Orc / High Order 1037.3 | Orc (1041.6) | 1041.5 | +0.1 | 1041.6 (+0.0%) |
| 8 | Fury (two-hand) | Orc | 1039.6 | Orc / High Order 1035.0 | Orc (1039.6) | 1038.9 | +0.7 | 1039.6 (+0.0%) |
| 9 | Retribution | Undead | 1039.2 | Undead / Human 1032.7 | Undead (1039.2) | 1039.3 | -0.1 | 1039.2 (+0.0%) |
| 10 | Survival | Orc | 1024.8 | Orc / Night Elf 1015.6 | Orc (1024.8) | 1024.6 | +0.2 | 1024.8 (+0.0%) |
| 11 | Affliction | Orc | 1014.2 | Orc / Human 1012.9 | Human (1012.9) | 1012.1 | +0.8 | 1014.2 (+0.0%) |
| 12 | Arms | Undead | 1008.7 | Undead / High Order 1002.9 | Undead (1008.7) | 1008.7 | +0.0 | 1008.7 (+0.0%) |
| 13 | Destruction | Orc | 995.0 | Orc / Human 993.1 | Orc (995.0) | 995.3 | -0.3 | 995.0 (+0.0%) |
| 14 | Destruction Fire | Undead | 977.8 | Undead / Human 972.8 | Undead (977.8) | 977.7 | +0.1 | 977.8 (+0.0%) |
| 15 | Shadow | Undead | 948.7 | Undead / Human 945.4 | Undead (948.7) | 948.7 | +0.0 | 948.7 (+0.0%) |
| 16 | Frost | High Order | 944.0 | Undead 941.1 / High Order | High Order (944.0) | 944.9 | -0.9 | 944.0 (+0.0%) |
| 17 | Feral | Night Elf | 942.4 | Windshaper 931.3 / Night Elf | Night Elf (942.4) | 942.5 | -0.1 | 942.4 (+0.0%) |
| 18 | Arcane | Undead | 939.5 | Undead / Gnome 939.4 | Gnome (939.4) | 939.0 | +0.4 | 939.5 (+0.0%) |
| 19 | Balance | Night Elf | 890.6 | Tauren 881.3 / Night Elf | Night Elf (890.6) | 891.1 | -0.5 | 890.6 (+0.0%) |
| 20 | Enhancement | Orc | 883.0 | Orc / Dwarf 876.7 | Orc (883.0) | 883.5 | -0.5 | 883.0 (+0.0%) |
| 21 | Rogue Combat Daggers | Undead | 788.4 | Undead / Gnome 786.0 | Undead (788.4) | 788.9 | -0.5 | 788.4 (+0.0%) |
| 22 | Rogue Combat Swords | Undead | 776.5 | Undead / High Order 769.7 | Undead (776.5) | 777.0 | -0.5 | 776.5 (+0.0%) |
| 23 | Elemental | Windshaper | 769.0 | Windshaper / Dwarf 759.0 | Windshaper (769.0) | 768.5 | +0.5 | 769.0 (+0.0%) |
| 24 | Smite | Undead | 761.2 | Undead / Gnome 735.5 | Undead (761.2) | 761.4 | -0.2 | 761.2 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 751.9 | Undead / Gnome 747.6 | Undead (751.9) | 751.4 | +0.5 | 751.9 (+0.0%) |
| 26 | Rogue Mutilate | Undead | 742.9 | Undead / High Order 734.7 | Undead (742.9) | 742.7 | +0.2 | 742.9 (+0.0%) |
| 27 | Rogue Seal Fate Swords | Undead | 742.4 | Undead / High Order 735.7 | Undead (742.4) | 743.2 | -0.8 | 742.4 (+0.0%) |
| 28 | Rogue Subtlety | Undead | 732.4 | Undead / Night Elf 729.4 | Undead (732.4) | 732.1 | +0.3 | 732.4 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 855.5 | 855.7 (at Windshaper 855.5) | 855.5 |
| hunter__beast-mastery-tallstrider | Orc | 987.6 | 987.6 (at Orc 987.6) | 987.6 |
| hunter__beast-mastery-wolf | Orc | 1000.8 | 1001.0 (at Orc 1000.8) | 1000.8 |
| hunter__marksmanship-tallstrider | Orc | 1031.5 | 1031.1 (at Orc 1031.5) | 1031.5 |
| hunter__marksmanship-wolf | Orc | 1039.5 | 1038.8 (at Orc 1039.5) | 1039.5 |
| hunter__survival-tallstrider | Orc | 990.1 | 990.7 (at Orc 990.1) | 990.1 |
| hunter__survival-wolf | Orc | 998.9 | 998.6 (at Orc 998.9) | 998.9 |
| paladin__level_60_shock_ret | Undead | 974.9 | 974.9 (at Undead 974.9) | 974.9 |
| paladin__level_60_sub_holy | Undead | 1037.3 | 1038.1 (at Undead 1037.3) | 1037.3 |
| priest__shadow-holy | Undead | 906.8 | 906.6 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 753.2 | 753.2 (at Windshaper 753.2) | 753.2 |
| shaman__enhancement-imp-gw | Orc | 878.9 | 879.3 (at Orc 878.9) | 878.9 |
| shaman__enhancement-mana-tide | Orc | 795.2 | 795.8 (at Orc 795.2) | 795.2 |
| shaman__enhancement-water-shield | Orc | 834.0 | 834.8 (at Orc 834.0) | 834.0 |

Top over bottom: 1.49x

What moved / findings:

- No build moved; paladin__level_60_shock, its two duty runs and its Undead variant are gone (231d5492a, user ruling).
- Published against current: every base build and variant is within 1.0 of the sweep (was 62 stale of 77): results-20261101-1's staleness is fixed on master.
- Report race is the best race except Affliction (Orc +1.3, fairness-20261101-2, open). Top over bottom 1.49x.

</details>

<details><summary>Previous §1 (5a6e9c6, 2026-11-02)</summary>

### 1 (superseded 2026-11-02, fa865a3) Cross-spec table (master 5a6e9c6: the launch realms' 2026-10-30 hotfix trees over client 1.60.1.70707, the druid, Ret and mage re-searches on them; full re-sweep 2026-11-02)

Same method: the report's base requests, every race, 5000 iterations, seed 1, race overrides. `audit1b.py` re-fixed for the warlock target names a third time: 19 of 20 pass, Demonology fails 5a (fairness-20261031-1). "Report's published" is `meta.published.dps` (stale, results-20261101-1; the paladin metas were set from the re-search). builds.json still has the pre-hotfix paladin, druid, mage and two-hand warrior numbers: each hotfix commit left the report data for the hotfix's report pass.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (c23ef04) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1087.8 | Orc 1086.4 / Night Elf | Night Elf (1087.8) | 1094.3 | -6.5 | 1087.8 (+0.0%) |
| 2 | Frostfire | Human | 1075.6 | Undead 1071.3 / Human | Human (1075.6) | 1051.0 | +24.6 | 1075.6 (+0.0%) |
| 3 | Marksmanship | Orc | 1063.7 | Orc / Night Elf 1058.7 | Orc (1063.7) | 1115.7 | -52.0 | 1063.7 (+0.0%) |
| 4 | Fire | Gnome | 1057.1 | Orc 1054.0 / Gnome | Human (1056.7) | 1061.0 | -4.3 | 1057.1 (+0.0%) |
| 5 | Demonology | Orc | 1046.5 | Orc / Human 1044.4 | Orc (1046.5) | 1051.8 | -5.3 | 1046.5 (+0.0%) |
| 6 | Beast Mastery | Orc | 1045.2 | Orc / Night Elf 1035.6 | Orc (1045.2) | 1131.8 | -86.6 | 1045.2 (+0.0%) |
| 7 | Fury (dual wield) | Orc | 1041.6 | Orc / High Order 1037.3 | Orc (1041.6) | 1044.3 | -2.7 | 1041.6 (+0.0%) |
| 8 | Fury (two-hand) | Orc | 1039.6 | Orc / High Order 1035.0 | Orc (1039.6) | 1030.2 | +9.4 | 1039.6 (+0.0%) |
| 9 | Retribution | Undead | 1039.2 | Undead / Human 1032.7 | Undead (1039.2) | 1039.3 | -0.1 | 975.0 (+6.6%) |
| 10 | Survival | Orc | 1024.8 | Orc / Night Elf 1015.6 | Orc (1024.8) | 1072.6 | -47.8 | 1024.8 (+0.0%) |
| 11 | Affliction | Orc | 1014.2 | Orc / Human 1012.9 | Human (1012.9) | 1018.1 | -5.2 | 1014.2 (+0.0%) |
| 12 | Arms | Undead | 1008.7 | Undead / High Order 1002.9 | Undead (1008.7) | 999.2 | +9.5 | 1008.7 (+0.0%) |
| 13 | Destruction | Orc | 995.0 | Orc / Human 993.1 | Orc (995.0) | 1001.6 | -6.6 | 995.0 (+0.0%) |
| 14 | Destruction Fire | Undead | 977.8 | Undead / Human 972.8 | Undead (977.8) | 986.4 | -8.6 | 977.8 (+0.0%) |
| 15 | Shadow | Undead | 948.7 | Undead / Human 945.4 | Undead (948.7) | 952.8 | -4.1 | 948.7 (+0.0%) |
| 16 | Frost | High Order | 944.0 | Undead 941.1 / High Order | High Order (944.0) | 911.6 | +32.4 | 928.8 (+1.6%) |
| 17 | Feral | Night Elf | 942.4 | Windshaper 931.3 / Night Elf | Night Elf (942.4) | 889.7 | +52.7 | 886.1 (+6.4%) |
| 18 | Arcane | Undead | 939.5 | Undead / Gnome 939.4 | Gnome (939.4) | 915.5 | +23.9 | 895.9 (+4.9%) |
| 19 | Balance | Night Elf | 890.6 | Tauren 881.3 / Night Elf | Night Elf (890.6) | 851.2 | +39.4 | 846.1 (+5.3%) |
| 20 | Enhancement | Orc | 883.0 | Orc / Dwarf 876.7 | Orc (883.0) | 884.2 | -1.2 | 883.0 (+0.0%) |
| 21 | Rogue Combat Daggers | Undead | 788.4 | Undead / Gnome 786.0 | Undead (788.4) | 790.8 | -2.4 | 788.4 (+0.0%) |
| 22 | Rogue Combat Swords | Undead | 776.5 | Undead / High Order 769.7 | Undead (776.5) | 779.0 | -2.5 | 776.5 (+0.0%) |
| 23 | Elemental | Windshaper | 769.0 | Windshaper / Dwarf 759.0 | Windshaper (769.0) | 772.7 | -3.7 | 769.0 (+0.0%) |
| 24 | Smite | Undead | 761.2 | Undead / Gnome 735.5 | Undead (761.2) | 766.8 | -5.6 | 761.2 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 751.9 | Undead / Gnome 747.6 | Undead (751.9) | 753.4 | -1.5 | 751.9 (+0.0%) |
| 26 | Rogue Mutilate | Undead | 742.9 | Undead / High Order 734.7 | Undead (742.9) | 744.9 | -2.0 | 742.9 (+0.0%) |
| 27 | Rogue Seal Fate Swords | Undead | 742.4 | Undead / High Order 735.7 | Undead (742.4) | 745.3 | -2.9 | 742.4 (+0.0%) |
| 28 | Rogue Subtlety | Undead | 732.4 | Undead / Night Elf 729.4 | Undead (732.4) | 735.8 | -3.4 | 732.4 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 855.5 | 811.1 (at Windshaper 855.5) | 806.3 |
| hunter__beast-mastery-tallstrider | Orc | 987.6 | 1060.7 (at Orc 987.6) | 987.6 |
| hunter__beast-mastery-wolf | Orc | 1000.8 | 1074.3 (at Orc 1000.8) | 1000.8 |
| hunter__marksmanship-tallstrider | Orc | 1031.5 | 1075.4 (at Orc 1031.5) | 1031.5 |
| hunter__marksmanship-wolf | Orc | 1039.5 | 1083.1 (at Orc 1039.5) | 1039.5 |
| hunter__survival-tallstrider | Orc | 990.1 | 1031.2 (at Orc 990.1) | 990.1 |
| hunter__survival-wolf | Orc | 998.9 | 1039.2 (at Orc 998.9) | 998.9 |
| paladin__level_60_shock | Undead | 855.9 | 855.6 (at Undead 855.9) | 908.2 |
| paladin__level_60_shock_ret | Undead | 974.9 | 974.9 (at Undead 974.9) | 961.2 |
| paladin__level_60_sub_holy | Undead | 1037.3 | 1038.1 (at Undead 1037.3) | 977.4 |
| priest__shadow-holy | Undead | 906.8 | 910.4 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 753.2 | 757.1 (at Windshaper 753.2) | 753.2 |
| shaman__enhancement-imp-gw | Orc | 878.9 | 880.1 (at Orc 878.9) | 878.9 |
| shaman__enhancement-mana-tide | Orc | 795.2 | 796.6 (at Orc 795.2) | 795.2 |
| shaman__enhancement-water-shield | Orc | 834.0 | 836.3 (at Orc 834.0) | 834.0 |

Top over bottom: 1.49x

What moved / findings:

- Ret +64.2 (twist) / +59.9 (sub-Holy) / +13.7 (Shock) / -52.3 (deep-Holy Shock) (306f78678); Feral +56.3, Balance +44.5, Wrath +49.2 (4176687d3: Genesis / Naturalist 2% a point, Predatory Discipline, Berserk gone); Arcane +43.6, Frost +15.2 (5a6e9c6a6). Every other build is bit-equal to c23ef04: the hunter tree swap and the priest / warlock text changes leak nothing.
- Ranking: Ret 14th -> 9th, Arcane passes Balance and nears Feral; top over bottom 1.49x.
- Report race is the best race except Affliction (Orc +1.3, fairness-20261101-2). Arcane is now a tie (Undead +0.1): fairness-20261101-3 resolved.

</details>

<details><summary>Previous §1 (c23ef04, 2026-11-01)</summary>

### 1 (superseded 2026-11-02, 5a6e9c6) Cross-spec table (master c23ef04: hunter pets lose Pet Aggression and swing for creature dps less own AP, Moonkin / LotP all crit, two-hand crit Rage, Arcane Blast and the October 30 Frost hotfix; full re-sweep 2026-11-01)

Same method: the report's base requests, every race, 5000 iterations, seed 1, race overrides. `audit1b.py` re-fixed for the warlock target names (the previous fix never reached master): 19 of 20 pass, Demonology fails 5a (fairness-20261031-1). "Report's published" is `meta.published.dps` (stale, results-20261101-1). builds.json matches the run except the mages and two-hand warriors, whose re-sim c23ef0440 held for the October 30 hotfix's report pass.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (dd053d2) |
|---|---|---|---|---|---|---|---|---|
| 1 | Lone Wolf (hunter) | Night Elf | 1087.8 | Orc 1086.4 / Night Elf | Night Elf (1087.8) | 1094.3 | -6.5 | 1087.8 (+0.0%) |
| 2 | Frostfire | Human | 1075.6 | Undead 1071.3 / Human | Human (1075.6) | 1051.0 | +24.6 | 1045.3 (+2.9%) |
| 3 | Marksmanship | Orc | 1063.7 | Orc / Night Elf 1058.7 | Orc (1063.7) | 1115.7 | -52.0 | 1109.1 (-4.1%) |
| 4 | Fire | Gnome | 1057.1 | Orc 1054.0 / Gnome | Human (1056.7) | 1061.0 | -4.3 | 1057.1 (+0.0%) |
| 5 | Demonology | Orc | 1046.5 | Orc / Human 1044.4 | Orc (1046.5) | 1051.8 | -5.3 | 1046.5 (+0.0%) |
| 6 | Beast Mastery | Orc | 1045.2 | Orc / Night Elf 1035.6 | Orc (1045.2) | 1131.8 | -86.6 | 1125.4 (-7.1%) |
| 7 | Fury (dual wield) | Orc | 1041.6 | Orc / High Order 1037.3 | Orc (1041.6) | 1044.3 | -2.7 | 1041.6 (+0.0%) |
| 8 | Fury (two-hand) | Orc | 1039.6 | Orc / High Order 1035.0 | Orc (1039.6) | 1030.2 | +9.4 | 1027.2 (+1.2%) |
| 9 | Survival | Orc | 1024.8 | Orc / Night Elf 1015.6 | Orc (1024.8) | 1072.6 | -47.8 | 1070.3 (-4.3%) |
| 10 | Affliction | Orc | 1014.2 | Orc / Human 1012.9 | Human (1012.9) | 1018.1 | -5.2 | 1014.2 (+0.0%) |
| 11 | Arms | Undead | 1008.7 | Undead / High Order 1002.9 | Undead (1008.7) | 999.2 | +9.5 | 997.3 (+1.1%) |
| 12 | Destruction | Orc | 995.0 | Orc / Human 993.1 | Orc (995.0) | 1001.6 | -6.6 | 995.0 (+0.0%) |
| 13 | Destruction Fire | Undead | 977.8 | Undead / Human 972.8 | Undead (977.8) | 986.4 | -8.6 | 977.8 (+0.0%) |
| 14 | Retribution | Undead | 975.0 | Undead / Human 968.1 | Undead (975.0) | 974.8 | +0.2 | 975.0 (+0.0%) |
| 15 | Shadow | Undead | 948.7 | Undead / Human 945.4 | Undead (948.7) | 952.8 | -4.1 | 948.7 (+0.0%) |
| 16 | Frost | Undead | 928.8 | Undead / High Order 928.7 | Undead (928.8) | 911.6 | +17.2 | 907.8 (+2.3%) |
| 17 | Arcane | Undead | 895.9 | Undead / Gnome 894.1 | Gnome (894.1) | 915.5 | -21.4 | 911.4 (-1.7%) |
| 18 | Feral | Night Elf | 886.1 | Windshaper 876.0 / Night Elf | Night Elf (886.1) | 889.7 | -3.6 | 885.9 (+0.0%) |
| 19 | Enhancement | Orc | 883.0 | Orc / Dwarf 876.7 | Orc (883.0) | 884.2 | -1.2 | 883.0 (+0.0%) |
| 20 | Balance | Night Elf | 846.1 | Tauren 837.3 / Night Elf | Night Elf (846.1) | 851.2 | -5.1 | 846.1 (+0.0%) |
| 21 | Rogue Combat Daggers | Undead | 788.4 | Undead / Gnome 786.0 | Undead (788.4) | 790.8 | -2.4 | 788.4 (+0.0%) |
| 22 | Rogue Combat Swords | Undead | 776.5 | Undead / High Order 769.7 | Undead (776.5) | 779.0 | -2.5 | 776.5 (+0.0%) |
| 23 | Elemental | Windshaper | 769.0 | Windshaper / Dwarf 759.0 | Windshaper (769.0) | 772.7 | -3.7 | 769.0 (+0.0%) |
| 24 | Smite | Undead | 761.2 | Undead / Gnome 735.5 | Undead (761.2) | 766.8 | -5.6 | 761.2 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 751.9 | Undead / Gnome 747.6 | Undead (751.9) | 753.4 | -1.5 | 751.9 (+0.0%) |
| 26 | Rogue Mutilate | Undead | 742.9 | Undead / High Order 734.7 | Undead (742.9) | 744.9 | -2.0 | 742.9 (+0.0%) |
| 27 | Rogue Seal Fate Swords | Undead | 742.4 | Undead / High Order 735.7 | Undead (742.4) | 745.3 | -2.9 | 742.4 (+0.0%) |
| 28 | Rogue Subtlety | Undead | 732.4 | Undead / Night Elf 729.4 | Undead (732.4) | 735.8 | -3.4 | 732.4 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 806.3 | 811.1 (at Windshaper 806.3) | 806.3 |
| hunter__beast-mastery-tallstrider | Orc | 987.6 | 1060.7 (at Orc 987.6) | 1054.8 |
| hunter__beast-mastery-wolf | Orc | 1000.8 | 1074.3 (at Orc 1000.8) | 1068.0 |
| hunter__marksmanship-tallstrider | Orc | 1031.5 | 1075.4 (at Orc 1031.5) | 1069.5 |
| hunter__marksmanship-wolf | Orc | 1039.5 | 1083.1 (at Orc 1039.5) | 1077.6 |
| hunter__survival-tallstrider | Orc | 990.1 | 1031.2 (at Orc 990.1) | 1028.3 |
| hunter__survival-wolf | Orc | 998.9 | 1039.2 (at Orc 998.9) | 1037.0 |
| paladin__level_60_shock | Undead | 908.2 | 908.6 (at Undead 908.2) | 908.2 |
| paladin__level_60_shock_ret | Undead | 961.2 | 960.9 (at Undead 961.2) | 961.2 |
| paladin__level_60_sub_holy | Undead | 977.4 | 978.2 (at Undead 977.4) | 977.4 |
| priest__shadow-holy | Undead | 906.8 | 910.4 (at Undead 906.8) | 906.8 |
| shaman__elemental-level60-mana-tide | Windshaper | 753.2 | 757.1 (at Windshaper 753.2) | 753.2 |
| shaman__enhancement-imp-gw | Orc | 878.9 | 880.1 (at Orc 878.9) | 878.9 |
| shaman__enhancement-mana-tide | Orc | 795.2 | 796.6 (at Orc 795.2) | 795.2 |
| shaman__enhancement-water-shield | Orc | 834.0 | 836.3 (at Orc 834.0) | 834.0 |

Top over bottom: 1.49x

What moved / findings:

- Hunters with a pet -38 to -80 (560579d78, e9344df43): BM falls from 1st to 6th, Lone Wolf (no pet, +0.0) is 1st. Frostfire +30.3 and Frost +21.0 (98e819d39), Arcane -15.5 (f619fb648), Arms +11.4 and Fury 2H +12.4 (5b2eec6de), Feral +0.2 (f962f6c8f). Every other build is bit-equal to dd053d2: no leak.
- Moonkin / LotP now all crit, not stacking: 59 requests carry both, warlocks Moonkin only (no change for them), druids their own aura. Even.
- Ranking: Frostfire 2nd, Fury 2H passes Survival, Arms passes Destruction, Frost passes Arcane. Top over bottom 1.49x.
- Report race is the best race except Affliction (Orc +1.3, fairness-20261101-2) and Arcane (Undead +2.8 at 20k): new fairness-20261101-3, low.

</details>

<details><summary>Previous §1 (dd053d2, 2026-11-01)</summary>

### Cross-spec table (master dd053d2: Goblin Sapper Charge and Land Mine reach only 10 yd (bb21e3b32), warlocks and priests at 25 yd (905787afd); full re-sweep 2026-11-01)

Same method: the report's base requests, every race, 5000 iterations, seed 1, race overrides through the tree's `race_override.apply`. `audit1b.py` crashed on the "Warlock (every spec)" target name again (159443615 put it back) and is re-fixed, with a separate Demonology line: 19 of 20 lines pass, Demonology fails 5a (crit 10.4 vs 14.1, fairness-20261031-1). "Report's published" is `meta.published.dps`, which is stale for 74 metas (results-20261101-1); `ui/dps_report/data/builds.json` matches the shared 20k run (results auditor), so the gaps below are the metas, not the report.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (d96adcc) |
|---|---|---|---|---|---|---|---|---|
| 1 | Beast Mastery | Orc | 1125.4 | Orc / Night Elf 1112.7 | Orc (1125.4) | 1131.8 | -6.4 | 1128.7 (-0.3%) |
| 2 | Marksmanship | Orc | 1109.1 | Orc / Night Elf 1102.3 | Orc (1109.1) | 1115.7 | -6.6 | 1113.3 (-0.4%) |
| 3 | Lone Wolf (hunter) | Night Elf | 1087.8 | Orc 1086.4 / Night Elf | Night Elf (1087.8) | 1094.3 | -6.5 | 1091.0 (-0.3%) |
| 4 | Survival | Orc | 1070.3 | Orc / Night Elf 1059.4 | Orc (1070.3) | 1072.6 | -2.3 | 1070.3 (+0.0%) |
| 5 | Fire | Gnome | 1057.1 | Orc 1054.0 / Gnome | Human (1056.7) | 1061.0 | -4.3 | 1062.4 (-0.5%) |
| 6 | Demonology | Orc | 1046.5 | Orc / Human 1044.4 | Orc (1046.5) | 1051.8 | -5.3 | 1051.8 (-0.5%) |
| 7 | Frostfire | Human | 1045.3 | Undead 1040.6 / Human | Human (1045.3) | 1051.0 | -5.7 | 1050.5 (-0.5%) |
| 8 | Fury (dual wield) | Orc | 1041.6 | Orc / High Order 1037.3 | Orc (1041.6) | 1044.3 | -2.7 | 1041.6 (+0.0%) |
| 9 | Fury (two-hand) | Orc | 1027.2 | Orc / High Order 1023.7 | Orc (1027.2) | 1030.2 | -3.0 | 1027.2 (+0.0%) |
| 10 | Affliction | Orc | 1014.2 | Orc / Human 1012.9 | Human (1012.9) | 1018.1 | -5.2 | 1019.7 (-0.5%) |
| 11 | Arms | Undead | 997.3 | Undead / High Order 991.6 | Undead (997.3) | 999.2 | -1.9 | 997.3 (+0.0%) |
| 12 | Destruction | Orc | 995.0 | Orc / Human 993.1 | Orc (995.0) | 1001.6 | -6.6 | 1001.9 (-0.7%) |
| 13 | Destruction Fire | Undead | 977.8 | Undead / Human 972.8 | Undead (977.8) | 986.4 | -8.6 | 987.4 (-1.0%) |
| 14 | Retribution | Undead | 975.0 | Undead / Human 968.1 | Undead (975.0) | 974.8 | +0.2 | 975.0 (+0.0%) |
| 15 | Shadow | Undead | 948.7 | Undead / Human 945.4 | Undead (948.7) | 952.8 | -4.1 | 952.7 (-0.4%) |
| 16 | Arcane | Undead | 911.4 | Undead / Gnome 911.3 | Gnome (911.3) | 915.5 | -4.2 | 915.8 (-0.5%) |
| 17 | Frost | Undead | 907.8 | Undead / Gnome 905.9 | Undead (907.8) | 911.6 | -3.8 | 912.4 (-0.5%) |
| 18 | Feral | Night Elf | 885.9 | Windshaper 875.8 / Night Elf | Night Elf (885.9) | 889.7 | -3.8 | 885.9 (+0.0%) |
| 19 | Enhancement | Orc | 883.0 | Orc / Dwarf 876.7 | Orc (883.0) | 884.2 | -1.2 | 883.0 (+0.0%) |
| 20 | Balance | Night Elf | 846.1 | Tauren 837.3 / Night Elf | Night Elf (846.1) | 851.2 | -5.1 | 851.0 (-0.6%) |
| 21 | Rogue Combat Daggers | Undead | 788.4 | Undead / Gnome 786.0 | Undead (788.4) | 790.8 | -2.4 | 788.4 (+0.0%) |
| 22 | Rogue Combat Swords | Undead | 776.5 | Undead / High Order 769.7 | Undead (776.5) | 779.0 | -2.5 | 776.5 (+0.0%) |
| 23 | Elemental | Windshaper | 769.0 | Windshaper / Dwarf 759.0 | Windshaper (769.0) | 772.7 | -3.7 | 772.5 (-0.5%) |
| 24 | Smite | Undead | 761.2 | Undead / Gnome 735.5 | Undead (761.2) | 766.8 | -5.6 | 766.7 (-0.7%) |
| 25 | Rogue Seal Fate Daggers | Undead | 751.9 | Undead / Gnome 747.6 | Undead (751.9) | 753.4 | -1.5 | 751.9 (+0.0%) |
| 26 | Rogue Mutilate | Undead | 742.9 | Undead / High Order 734.7 | Undead (742.9) | 744.9 | -2.0 | 742.9 (+0.0%) |
| 27 | Rogue Seal Fate Swords | Undead | 742.4 | Undead / High Order 735.7 | Undead (742.4) | 745.3 | -2.9 | 742.4 (+0.0%) |
| 28 | Rogue Subtlety | Undead | 732.4 | Undead / Night Elf 729.4 | Undead (732.4) | 735.8 | -3.4 | 732.4 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 806.3 | 811.1 (at Windshaper 806.3) | 811.2 |
| hunter__beast-mastery-tallstrider | Orc | 1054.8 | 1060.7 (at Orc 1054.8) | 1057.8 |
| hunter__beast-mastery-wolf | Orc | 1068.0 | 1074.3 (at Orc 1068.0) | 1071.3 |
| hunter__marksmanship-tallstrider | Orc | 1069.5 | 1075.4 (at Orc 1069.5) | 1072.8 |
| hunter__marksmanship-wolf | Orc | 1077.6 | 1083.1 (at Orc 1077.6) | 1080.4 |
| hunter__survival-tallstrider | Orc | 1028.3 | 1031.2 (at Orc 1028.3) | 1028.3 |
| hunter__survival-wolf | Orc | 1037.0 | 1039.2 (at Orc 1037.0) | 1037.0 |
| paladin__level_60_shock | Undead | 908.2 | 908.6 (at Undead 908.2) | 908.2 |
| paladin__level_60_shock_ret | Undead | 961.2 | 960.9 (at Undead 961.2) | 961.2 |
| paladin__level_60_sub_holy | Undead | 977.4 | 978.2 (at Undead 977.4) | 977.4 |
| priest__shadow-holy | Undead | 906.8 | 910.4 (at Undead 906.8) | 910.7 |
| shaman__elemental-level60-mana-tide | Windshaper | 753.2 | 757.1 (at Windshaper 753.2) | 757.0 |
| shaman__enhancement-imp-gw | Orc | 878.9 | 880.1 (at Orc 878.9) | 878.9 |
| shaman__enhancement-mana-tide | Orc | 795.2 | 796.6 (at Orc 795.2) | 795.2 |
| shaman__enhancement-water-shield | Orc | 834.0 | 836.3 (at Orc 834.0) | 834.0 |

Top over bottom: 1.54x

What moved / findings:

- Only the 32 requests the two commits touched move, and only them: ranged hunters -3.2 to -4.2 (Land Mine traded for the EZ-Thro Dark Bomb), mages -4.4 to -5.3, warlocks -5.3 to -9.6 (no explosive and bolt flight from 25 yd), Shadow -4.0, Smite -5.5, Balance -4.9, Elemental -3.5. Survival, every melee spec and Enhancement are bit-equal to d96adcc (+0.0): no leak.
- Ranking: Arms (997.3) passes Destruction (995.0) for 11th; otherwise unchanged. Top over bottom 1.54x.
- Report race is the best race except Affliction (Orc 1.4 over Human at 20k): fairness-20261101-2, low. Ties within 0.5: Fire Gnome +0.4, Arcane Undead +0.1.
- New: fairness-20261101-1 (medium, user ruling): caster distances are 20 (Elemental), 25 (mages, warlocks, priests, ranged hunters) and 30 (Balance) with no standard. Paired 20k: Elemental at 25 yd -6.5, Balance Wrath +2.3, Starfire Balance 0.0.
- Casters losing the Sapper at range is not filed: a caster walking 15 yd in and out for one 10 yd Sapper every 5 min loses more casting than the Sapper deals, and the hunters keep it through their weaves.

</details>

<details><summary>Previous §1 (d96adcc, 2026-10-31)</summary>

### 1 (superseded 2026-11-01, dd053d2) Cross-spec table (master d96adcc: standard 32, the raid's Sunder Armor ramps from the pull (3c46da089); full re-sweep 2026-10-31)

Same method: the report's base requests, every race, 5000 iterations, seed 1, with each race's req/races/ override applied through the tree's `race_override.apply`. The race-override step in `tools/audit/fairness/sweep.py` was missing again (sixth time; the earlier fixes never reached master) and is re-applied. `audit1b.py` crashed on the "Warlock (every spec)" target name again and is re-fixed; it now also checks the shared warlock set against the Demonology target, which fails 5a (crit 10.4 vs 14.1, fairness-20261031-1). The other 18 lines pass 1b and 5a. "Report's published" is `meta.published.dps`, which 3c46da089 did not update (36 metas pre-ramp); against `ui/dps_report/data/builds.json` every report race is within 0.8 of this sweep except Affliction +1.6 (the known 5k seed-1 offset).

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (e05fd73) |
|---|---|---|---|---|---|---|---|---|
| 1 | Beast Mastery | Orc | 1128.7 | Orc / Night Elf 1116.4 | Orc (1128.7) | 1131.8 | -3.1 | 1131.8 (-0.3%) |
| 2 | Marksmanship | Orc | 1113.3 | Orc / Night Elf 1106.8 | Orc (1113.3) | 1115.7 | -2.4 | 1116.1 (-0.3%) |
| 3 | Lone Wolf (hunter) | Night Elf | 1091.0 | Windshaper 1090.9 / Night Elf | Night Elf (1091.0) | 1094.3 | -3.3 | 1093.8 (-0.3%) |
| 4 | Survival | Orc | 1070.3 | Orc / Night Elf 1059.4 | Orc (1070.3) | 1072.6 | -2.3 | 1072.7 (-0.2%) |
| 5 | Fire | Gnome | 1062.4 | Orc 1058.2 / Gnome | Human (1061.8) | 1061.0 | +0.8 | 1062.4 (+0.0%) |
| 6 | Demonology | Orc | 1051.8 | Orc / Gnome 1050.6 | Orc (1051.8) | 1051.8 | +0.0 | 1052.0 (-0.0%) |
| 7 | Frostfire | Human | 1050.5 | Undead 1045.1 / Human | Human (1050.5) | 1051.0 | -0.5 | 1050.5 (+0.0%) |
| 8 | Fury (dual wield) | Orc | 1041.6 | Orc / High Order 1037.3 | Orc (1041.6) | 1044.3 | -2.7 | 1044.4 (-0.3%) |
| 9 | Fury (two-hand) | Orc | 1027.2 | Orc / High Order 1023.7 | Orc (1027.2) | 1030.2 | -3.0 | 1029.7 (-0.2%) |
| 10 | Affliction | Orc | 1019.7 | Orc / Human 1019.6 | Human (1019.6) | 1018.1 | +1.5 | 1019.8 (-0.0%) |
| 11 | Destruction | Orc | 1001.9 | Orc / Human 1000.0 | Orc (1001.9) | 1001.6 | +0.3 | 1002.1 (-0.0%) |
| 12 | Arms | Undead | 997.3 | Undead / High Order 991.6 | Undead (997.3) | 999.2 | -1.9 | 999.7 (-0.2%) |
| 13 | Destruction Fire | Undead | 987.4 | Undead / Human 982.0 | Undead (987.4) | 986.4 | +1.0 | 987.4 (+0.0%) |
| 14 | Retribution | Undead | 975.0 | Undead / Human 968.1 | Undead (975.0) | 974.8 | +0.2 | 975.3 (-0.0%) |
| 15 | Shadow | Undead | 952.7 | Undead / Human 949.2 | Undead (952.7) | 952.8 | -0.1 | 952.7 (+0.0%) |
| 16 | Arcane | Undead | 915.8 | Undead / Gnome 915.6 | Gnome (915.6) | 915.5 | +0.1 | 915.8 (+0.0%) |
| 17 | Frost | Undead | 912.4 | Undead / Gnome 910.8 | Undead (912.4) | 911.6 | +0.8 | 912.4 (+0.0%) |
| 18 | Feral | Night Elf | 885.9 | Windshaper 875.8 / Night Elf | Night Elf (885.9) | 889.7 | -3.8 | 889.9 (-0.4%) |
| 19 | Enhancement | Orc | 883.0 | Orc / Dwarf 876.7 | Orc (883.0) | 884.2 | -1.2 | 883.8 (-0.1%) |
| 20 | Balance | Night Elf | 851.0 | Windshaper 849.4 / Night Elf | Night Elf (851.0) | 851.2 | -0.2 | 851.0 (+0.0%) |
| 21 | Rogue Combat Daggers | Undead | 788.4 | Undead / Gnome 786.0 | Undead (788.4) | 790.8 | -2.4 | 790.3 (-0.2%) |
| 22 | Rogue Combat Swords | Undead | 776.5 | Undead / Gnome 771.3 | Undead (776.5) | 779.0 | -2.5 | 778.5 (-0.3%) |
| 23 | Elemental | Windshaper | 772.5 | Windshaper / Dwarf 768.3 | Windshaper (772.5) | 772.7 | -0.2 | 772.5 (+0.0%) |
| 24 | Smite | Undead | 766.7 | Undead / Gnome 747.2 | Undead (766.7) | 766.8 | -0.1 | 766.7 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 751.9 | Undead / Gnome 747.6 | Undead (751.9) | 753.4 | -1.5 | 753.9 (-0.3%) |
| 26 | Rogue Mutilate | Undead | 742.9 | Undead / Gnome 736.9 | Undead (742.9) | 744.9 | -2.0 | 745.0 (-0.3%) |
| 27 | Rogue Seal Fate Swords | Undead | 742.4 | Undead / Gnome 736.6 | Undead (742.4) | 745.3 | -2.9 | 744.5 (-0.3%) |
| 28 | Rogue Subtlety | Undead | 732.4 | Undead / Gnome 729.6 | Undead (732.4) | 735.8 | -3.4 | 735.8 (-0.5%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 811.2 | 811.1 (at Windshaper 811.2) | 811.2 |
| hunter__beast-mastery-tallstrider | Orc | 1057.8 | 1060.7 (at Orc 1057.8) | 1060.7 |
| hunter__beast-mastery-wolf | Orc | 1071.3 | 1074.3 (at Orc 1071.3) | 1074.2 |
| hunter__marksmanship-tallstrider | Orc | 1072.8 | 1075.4 (at Orc 1072.8) | 1075.5 |
| hunter__marksmanship-wolf | Orc | 1080.4 | 1083.1 (at Orc 1080.4) | 1083.1 |
| hunter__survival-tallstrider | Orc | 1028.3 | 1031.2 (at Orc 1028.3) | 1030.6 |
| hunter__survival-wolf | Orc | 1037.0 | 1039.2 (at Orc 1037.0) | 1039.4 |
| paladin__level_60_shock | Undead | 908.2 | 908.6 (at Undead 908.2) | 908.4 |
| paladin__level_60_shock_ret | Undead | 961.2 | 960.9 (at Undead 961.2) | 961.5 |
| paladin__level_60_sub_holy | Undead | 977.4 | 978.2 (at Undead 977.4) | 977.7 |
| priest__shadow-holy | Undead | 910.7 | 910.4 (at Undead 910.7) | 910.7 |
| shaman__elemental-level60-mana-tide | Windshaper | 757.0 | 757.1 (at Windshaper 757.0) | 757.0 |
| shaman__enhancement-imp-gw | Orc | 878.9 | 880.1 (at Orc 878.9) | 879.6 |
| shaman__enhancement-mana-tide | Orc | 795.2 | 796.6 (at Orc 795.2) | 795.9 |
| shaman__enhancement-water-shield | Orc | 834.0 | 836.3 (at Orc 834.0) | 835.5 |

Top over bottom: 1.54x

What moved / findings:

- Every physical build loses 0.2 to 4.4 at every race, the measured cost of the Sunder ramp (standard 32): Feral -4.0, Subtlety -3.4, hunters -2.2 to -3.1, warriors -2.3 to -2.9, other rogues -1.9 to -2.6, Enhancement -0.7 to -1.6, Ret -0.2 to -0.3; warlocks -0.1 to -0.2 (pet melee). Casters 0.0. Nothing else moved: no shared change leaked.
- The ramp is even: all 67 non-warrior requests carry `sunderRamp {tank: true, pullSunders: 1}`; the 7 warrior builds carry `{tank: true}` and cast their own Sunder at the pull; the 3 Sunder duty builds keep only their own.
- Ranking order unchanged; top over bottom 1.54x. Report race is the best race everywhere (ties: Fire Gnome +0.6, Arcane Undead +0.2, Affliction Orc +0.1, Balance Wrath High Order +0.0).
- New: fairness-20261031-1, Demonology on a set built for Destruction / Affliction: its own target mix sims +9.2 (paired 20k), medium, needs a user ruling.

</details>

<details><summary>Previous §1 (e05fd73, 2026-10-31)</summary>

### 1 (superseded 2026-10-31, d96adcc) Cross-spec table (master e05fd73: the 2026-10-30 audit fixes (e1fcd57b7: Ret twisting without the 1.5 sec window, Hamstring from 10 Rage, Efficiency on Strider Kick); full re-sweep 2026-10-31)

Same method: the report's base requests, every race, 5000 iterations, seed 1, with each race's own req/races/ override applied (standards 29) through the tree's `race_override.apply`. The race-override step in `tools/audit/fairness/sweep.py` was missing again (fifth time) and is re-applied with a KEEP comment. All 18 Level 60 gear sets pass 1b and 5a (the Demonology set is gone; every warlock request already wore the shared warlock set, checked against the Destruction / Affliction / Fire target).

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (fb14858) |
|---|---|---|---|---|---|---|---|---|
| 1 | Beast Mastery | Orc | 1131.8 | Orc / Night Elf 1119.5 | Orc (1131.8) | 1131.8 | +0.0 | 1131.8 (+0.0%) |
| 2 | Marksmanship | Orc | 1116.1 | Orc / Night Elf 1109.6 | Orc (1116.1) | 1115.7 | +0.4 | 1116.1 (+0.0%) |
| 3 | Lone Wolf (hunter) | Night Elf | 1093.8 | Windshaper 1093.5 / Night Elf | Night Elf (1093.8) | 1094.3 | -0.5 | 1093.8 (+0.0%) |
| 4 | Survival | Orc | 1072.7 | Orc / Night Elf 1061.9 | Orc (1072.7) | 1072.6 | +0.1 | 1072.7 (+0.0%) |
| 5 | Fire | Gnome | 1062.4 | Orc 1058.2 / Gnome | Human (1061.8) | 1061.0 | +0.8 | 1062.4 (+0.0%) |
| 6 | Demonology | Orc | 1052.0 | Orc / Gnome 1050.7 | Orc (1052.0) | 1051.8 | +0.2 | 1052.0 (+0.0%) |
| 7 | Frostfire | Human | 1050.5 | Undead 1045.1 / Human | Human (1050.5) | 1051.0 | -0.5 | 1050.5 (+0.0%) |
| 8 | Fury (dual wield) | Orc | 1044.4 | Orc / High Order 1039.9 | Orc (1044.4) | 1044.3 | +0.1 | 1044.4 (+0.0%) |
| 9 | Fury (two-hand) | Orc | 1029.7 | Orc / High Order 1026.0 | Orc (1029.7) | 1030.2 | -0.5 | 1026.8 (+0.3%) |
| 10 | Affliction | Orc | 1019.8 | Orc / Human 1019.7 | Human (1019.7) | 1018.1 | +1.6 | 1019.8 (+0.0%) |
| 11 | Destruction | Orc | 1002.1 | Orc / Human 1000.1 | Orc (1002.1) | 1001.6 | +0.5 | 1002.1 (+0.0%) |
| 12 | Arms | Undead | 999.7 | Undead / High Order 993.9 | Undead (999.7) | 999.2 | +0.5 | 995.7 (+0.4%) |
| 13 | Destruction Fire | Undead | 987.4 | Undead / Human 982.0 | Undead (987.4) | 986.4 | +1.0 | 987.4 (+0.0%) |
| 14 | Retribution | Undead | 975.3 | Undead / Human 968.4 | Undead (975.3) | 974.8 | +0.5 | 960.9 (+1.5%) |
| 15 | Shadow | Undead | 952.7 | Undead / Human 949.2 | Undead (952.7) | 952.8 | -0.1 | 952.7 (+0.0%) |
| 16 | Arcane | Undead | 915.8 | Undead / Gnome 915.6 | Gnome (915.6) | 915.5 | +0.1 | 915.8 (+0.0%) |
| 17 | Frost | Undead | 912.4 | Undead / Gnome 910.8 | Undead (912.4) | 911.6 | +0.8 | 912.4 (+0.0%) |
| 18 | Feral | Night Elf | 889.9 | Windshaper 877.7 / Night Elf | Night Elf (889.9) | 889.7 | +0.2 | 889.9 (+0.0%) |
| 19 | Enhancement | Orc | 883.8 | Orc / Dwarf 877.4 | Orc (883.8) | 884.2 | -0.4 | 883.8 (+0.0%) |
| 20 | Balance | Night Elf | 851.0 | Windshaper 849.4 / Night Elf | Night Elf (851.0) | 851.2 | -0.2 | 851.0 (+0.0%) |
| 21 | Rogue Combat Daggers | Undead | 790.3 | Undead / Gnome 788.6 | Undead (790.3) | 790.8 | -0.5 | 790.3 (+0.0%) |
| 22 | Rogue Combat Swords | Undead | 778.5 | Undead / Gnome 773.3 | Undead (778.5) | 779.0 | -0.5 | 778.5 (+0.0%) |
| 23 | Elemental | Windshaper | 772.5 | Windshaper / Dwarf 768.3 | Windshaper (772.5) | 772.7 | -0.2 | 772.5 (+0.0%) |
| 24 | Smite | Undead | 766.7 | Undead / Gnome 747.2 | Undead (766.7) | 766.8 | -0.1 | 766.7 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 753.9 | Undead / Gnome 749.6 | Undead (753.9) | 753.4 | +0.5 | 753.9 (+0.0%) |
| 26 | Rogue Mutilate | Undead | 745.0 | Undead / Gnome 738.9 | Undead (745.0) | 744.9 | +0.1 | 745.0 (+0.0%) |
| 27 | Rogue Seal Fate Swords | Undead | 744.5 | Undead / Gnome 739.0 | Undead (744.5) | 745.3 | -0.8 | 744.5 (+0.0%) |
| 28 | Rogue Subtlety | Undead | 735.8 | Undead / Night Elf 733.8 | Undead (735.8) | 735.8 | +0.0 | 735.8 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 811.2 | 811.1 (at Windshaper 811.2) | 811.2 |
| hunter__beast-mastery-tallstrider | Orc | 1060.7 | 1060.7 (at Orc 1060.7) | 1060.7 |
| hunter__beast-mastery-wolf | Orc | 1074.2 | 1074.3 (at Orc 1074.2) | 1074.2 |
| hunter__marksmanship-tallstrider | Orc | 1075.5 | 1075.4 (at Orc 1075.5) | 1075.5 |
| hunter__marksmanship-wolf | Orc | 1083.1 | 1083.1 (at Orc 1083.1) | 1083.1 |
| hunter__survival-tallstrider | Orc | 1030.6 | 1031.2 (at Orc 1030.6) | 1030.6 |
| hunter__survival-wolf | Orc | 1039.4 | 1039.2 (at Orc 1039.4) | 1039.4 |
| paladin__level_60_shock | Undead | 908.4 | 908.6 (at Undead 908.4) | 908.4 |
| paladin__level_60_shock_ret | Undead | 961.5 | 960.9 (at Undead 961.5) | 961.5 |
| paladin__level_60_sub_holy | Undead | 977.7 | 978.2 (at Undead 977.7) | 965.1 |
| priest__shadow-holy | Undead | 910.7 | 910.4 (at Undead 910.7) | 910.7 |
| shaman__elemental-level60-mana-tide | Windshaper | 757.0 | 757.1 (at Windshaper 757.0) | 757.0 |
| shaman__enhancement-imp-gw | Orc | 879.6 | 880.1 (at Orc 879.6) | 879.6 |
| shaman__enhancement-mana-tide | Orc | 795.9 | 796.6 (at Orc 795.9) | 795.9 |
| shaman__enhancement-water-shield | Orc | 835.5 | 836.3 (at Orc 835.5) | 835.5 |

Top over bottom: 1.54x

What moved / findings:

- Retribution +14.4 (960.9 to 975.3) and Sub Holy Ret +12.6: e1fcd57b7, Twist of Light twists with no 1.5 sec swing window. Shock variants unchanged.
- Arms +4.0 and Fury two-hand +2.9: e1fcd57b7, Hamstring from 10 Rage. Arms now sims best as Undead, its report race.
- Survival does not move from Efficiency on Strider Kick: its build takes no Efficiency (MM 005005). Correct.
- Every other build at every race is identical to fb14858 to 0.0: the threat-check sim/core change and the preset cleanup leaked nothing.
- Published against current: every report race within 1.0 of meta.published except Affliction +1.6 (the known 5k seed-1 offset). Report race is the best race everywhere (ties: Fire Gnome +0.6, Affliction Orc +0.1, Arcane Undead +0.2). No findings.

</details>

<details><summary>Previous §1 (fb14858, 2026-10-30)</summary>

### 1 (superseded 2026-10-31, e05fd73) Cross-spec table (master fb14858: Forever extra attacks keep the swing timer, Windfury Totem's 100 ms cooldown, Eviscerate 4% AP, stones only on weapons they fit (f3017897f); mage talents of client 1.60.1.70707 and Arcane's four stacks (cacd15f83, 56695e4e5); full re-sweep 2026-10-30)

Same method: the report's base requests, every race, 5000 iterations, seed 1, with each race's own req/races/ override applied (standards 29) through the tree's `race_override.apply`. The race-override fix to `tools/audit/fairness/sweep.py` was again missing (fourth time) and is re-applied. All 19 Level 60 gear sets pass 1b and 5a, and every stone or oil in the report requests fits its weapon. "Report's published" is each request's `meta.published.dps`, which the 2026-10-30 re-sims did not update (results-20261030-1); against `ui/dps_report/data/builds.json` every build at its report race is within 0.6 of this sweep, except Affliction +1.6 (the known 5k seed-1 offset, also in the baseline).

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (d50909a) |
|---|---|---|---|---|---|---|---|---|
| 1 | Beast Mastery | Orc | 1131.8 | Orc / Night Elf 1119.5 | Orc (1131.8) | 1131.8 | +0.0 | 1131.8 (+0.0%) |
| 2 | Marksmanship | Orc | 1116.1 | Orc / Night Elf 1109.6 | Orc (1116.1) | 1115.7 | +0.4 | 1116.1 (+0.0%) |
| 3 | Lone Wolf (hunter) | Night Elf | 1093.8 | Windshaper 1093.5 / Night Elf | Night Elf (1093.8) | 1094.3 | -0.5 | 1093.8 (+0.0%) |
| 4 | Survival | Orc | 1072.7 | Orc / Night Elf 1061.9 | Orc (1072.7) | 1028.9 | +43.8 | 1028.8 (+4.3%) |
| 5 | Fire | Gnome | 1062.4 | Orc 1058.2 / Gnome | Human (1061.8) | 1089.0 | -27.2 | 1090.6 (-2.6%) |
| 6 | Demonology | Orc | 1052.0 | Orc / Gnome 1050.7 | Orc (1052.0) | 1051.8 | +0.2 | 1052.0 (+0.0%) |
| 7 | Frostfire | Human | 1050.5 | Undead 1045.1 / Human | Human (1050.5) | 1087.5 | -37.0 | 1089.9 (-3.6%) |
| 8 | Fury (dual wield) | Orc | 1044.4 | Orc / High Order 1039.9 | Orc (1044.4) | 982.2 | +62.2 | 983.1 (+6.2%) |
| 9 | Fury (two-hand) | Orc | 1026.8 | Orc / High Order 1024.2 | Orc (1026.8) | 964.0 | +62.8 | 963.3 (+6.6%) |
| 10 | Affliction | Orc | 1019.8 | Orc / Human 1019.7 | Human (1019.7) | 1018.1 | +1.6 | 1019.8 (+0.0%) |
| 11 | Destruction | Orc | 1002.1 | Orc / Human 1000.1 | Orc (1002.1) | 1001.6 | +0.5 | 1002.1 (+0.0%) |
| 12 | Arms | Orc | 995.7 | Orc / Night Elf 990.0 | Undead (995.4) | 905.6 | +89.8 | 905.0 (+10.0%) |
| 13 | Destruction Fire | Undead | 987.4 | Undead / Human 982.0 | Undead (987.4) | 986.4 | +1.0 | 987.4 (+0.0%) |
| 14 | Retribution | Undead | 960.9 | Undead / Human 955.0 | Undead (960.9) | 944.0 | +16.9 | 944.1 (+1.8%) |
| 15 | Shadow | Undead | 952.7 | Undead / Human 949.2 | Undead (952.7) | 952.8 | -0.1 | 952.7 (+0.0%) |
| 16 | Arcane | Undead | 915.8 | Undead / Gnome 915.6 | Gnome (915.6) | 901.6 | +14.0 | 902.0 (+1.5%) |
| 17 | Frost | Undead | 912.4 | Undead / Gnome 910.8 | High Order (908.9) | 911.1 | -2.2 | 912.1 (+0.0%) |
| 18 | Feral | Night Elf | 889.9 | Windshaper 877.7 / Night Elf | Night Elf (889.9) | 866.8 | +23.1 | 867.2 (+2.6%) |
| 19 | Enhancement | Orc | 883.8 | Orc / Dwarf 877.4 | Orc (883.8) | 884.2 | -0.4 | 883.8 (+0.0%) |
| 20 | Balance | Night Elf | 851.0 | Windshaper 849.4 / Night Elf | Night Elf (851.0) | 851.2 | -0.2 | 851.0 (+0.0%) |
| 21 | Rogue Combat Daggers | Undead | 790.3 | Undead / Gnome 788.6 | Undead (790.3) | 773.3 | +17.0 | 773.3 (+2.2%) |
| 22 | Rogue Combat Swords | Undead | 778.5 | Undead / Gnome 773.3 | Undead (778.5) | 765.4 | +13.1 | 765.2 (+1.7%) |
| 23 | Elemental | Windshaper | 772.5 | Windshaper / Dwarf 768.3 | Windshaper (772.5) | 772.2 | +0.3 | 772.5 (+0.0%) |
| 24 | Smite | Undead | 766.7 | Undead / Gnome 747.2 | Undead (766.7) | 766.8 | -0.1 | 766.7 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 753.9 | Undead / Gnome 749.6 | Undead (753.9) | 734.9 | +19.0 | 734.8 (+2.6%) |
| 26 | Rogue Mutilate | Undead | 745.0 | Undead / Gnome 738.9 | Undead (745.0) | 723.3 | +21.7 | 723.8 (+2.9%) |
| 27 | Rogue Seal Fate Swords | Undead | 744.5 | Undead / Gnome 739.0 | Undead (744.5) | 731.8 | +12.7 | 732.2 (+1.7%) |
| 28 | Rogue Subtlety | Undead | 735.8 | Undead / Night Elf 733.8 | Undead (735.8) | 717.2 | +18.6 | 717.1 (+2.6%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 811.2 | 811.1 (at Windshaper 811.2) | 811.2 |
| hunter__beast-mastery-tallstrider | Orc | 1060.7 | 1060.7 (at Orc 1060.7) | 1060.7 |
| hunter__beast-mastery-wolf | Orc | 1074.2 | 1074.3 (at Orc 1074.2) | 1074.2 |
| hunter__marksmanship-tallstrider | Orc | 1075.5 | 1075.4 (at Orc 1075.5) | 1075.5 |
| hunter__marksmanship-wolf | Orc | 1083.1 | 1083.1 (at Orc 1083.1) | 1083.1 |
| hunter__survival-tallstrider | Orc | 1030.6 | 987.8 (at Orc 1030.6) | 987.6 |
| hunter__survival-wolf | Orc | 1039.4 | 995.7 (at Orc 1039.4) | 995.4 |
| paladin__level_60_shock | Undead | 908.4 | 887.8 (at Undead 908.4) | 887.7 |
| paladin__level_60_shock_ret | Undead | 961.5 | 931.6 (at Undead 961.5) | 931.2 |
| paladin__level_60_sub_holy | Undead | 965.1 | 948.8 (at Undead 965.1) | 949.6 |
| priest__shadow-holy | Undead | 910.7 | 910.4 (at Undead 910.7) | 910.7 |
| shaman__elemental-level60-mana-tide | Windshaper | 757.0 | 757.0 (at Windshaper 757.0) | 757.0 |
| shaman__enhancement-imp-gw | Orc | 879.6 | 880.1 (at Orc 879.6) | 879.6 |
| shaman__enhancement-mana-tide | Orc | 795.9 | 796.6 (at Orc 795.9) | 795.9 |
| shaman__enhancement-water-shield | Orc | 835.5 | 836.3 (at Orc 835.5) | 835.5 |

Top over bottom: 1.54x

What moved / findings:

- Windfury Totem builds (f3017897f, the user's 2026-10-30 rulings): Arms +90.7 (+10.0%, 16th to 12th), Fury dual wield +61.3, Fury two-hand +63.5, Survival +43.9 (and its pet variants +43), Feral +22.7, rogues +12.3 to +21.2, Retribution +16.8, Shock / Sub Holy Ret variants +15 to +30. Mostly extra attacks no longer restarting the swing. Enhancement (own Windfury Weapon, yellow attacks) and the ranged hunters do not move, as expected; every melee spec gets the change, so it is applied evenly. It is an assumption ("until a log settles it") worth up to 10% for warriors; it belongs among the report's §3 assumption ranges.
- Mages (cacd15f83, 56695e4e5, client 70707 talents): Fire -28.2, Frostfire -39.4, Arcane +13.8, Frost +0.3.
- Every other build at every race is identical to d50909a (BM, MM, Lone Wolf, warlocks, Shadow, Smite, Enhancement, Balance, Elemental): no shared change leaked.
- Best race against report race: Frost now sims best as Undead, +3.3 over its High Order at 20k (fairness-20261030-1, low). Fire Gnome +0.6, Arms Orc +0.3, Arcane Undead +0.2 (20k: Gnome +0.3), Affliction Orc +0.1: ties.
- Independent confirmation of results-20261030-1: 46 metas carry pre-re-sim published numbers; the sweep matches builds.json, not the metas.

</details>

<details><summary>Previous §1 (d50909a, 2026-10-30)</summary>

### 1 (superseded 2026-10-30, fb14858) Cross-spec table (master d50909a: the raid sim (camp buffs, per-player raid buffs, cast weapon totems, Seal of Wisdom, caster Faerie Fire in forms, shared Judgements), its 19 new duty and pet variants; full re-sweep 2026-10-30)

Same method: the report's base requests, every race, 5000 iterations, seed 1, with each race's own req/races/ override applied (standards 29) through the tree's `race_override.apply`. The race-override fix to `tools/audit/fairness/sweep.py` had again not reached master (third time); re-applied. All 19 Level 60 gear sets pass 1b and 5a. "Report's published" is each request's `meta.published.dps`.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (dd663e6) |
|---|---|---|---|---|---|---|---|---|
| 1 | Beast Mastery | Orc | 1131.8 | Orc / Night Elf 1119.5 | Orc (1131.8) | 1131.8 | +0.0 | 1131.8 (+0.0%) |
| 2 | Marksmanship | Orc | 1116.1 | Orc / Night Elf 1109.6 | Orc (1116.1) | 1115.7 | +0.4 | 1116.1 (+0.0%) |
| 3 | Lone Wolf (hunter) | Night Elf | 1093.8 | Windshaper 1093.5 / Night Elf | Night Elf (1093.8) | 1094.3 | -0.5 | 1093.8 (+0.0%) |
| 4 | Fire | Gnome | 1090.6 | Undead 1086.9 / Gnome | Human (1089.5) | 1089.0 | +0.5 | 1090.6 (+0.0%) |
| 5 | Frostfire | Human | 1089.9 | Orc 1080.5 / Human | Human (1089.9) | 1087.5 | +2.4 | 1089.9 (+0.0%) |
| 6 | Demonology | Orc | 1052.0 | Orc / Gnome 1050.7 | Orc (1052.0) | 1051.8 | +0.2 | 1052.0 (+0.0%) |
| 7 | Survival | Orc | 1028.8 | Orc / Night Elf 1019.1 | Orc (1028.8) | 1028.9 | -0.1 | 1028.8 (+0.0%) |
| 8 | Affliction | Orc | 1019.8 | Orc / Human 1019.7 | Human (1019.7) | 1018.1 | +1.6 | 1019.8 (+0.0%) |
| 9 | Destruction | Orc | 1002.1 | Orc / Human 1000.1 | Orc (1002.1) | 1001.6 | +0.5 | 1002.1 (+0.0%) |
| 10 | Destruction Fire | Undead | 987.4 | Undead / Human 982.0 | Undead (987.4) | 986.4 | +1.0 | 987.4 (+0.0%) |
| 11 | Fury (dual wield) | Orc | 983.1 | Orc / Night Elf 977.7 | Orc (983.1) | 982.2 | +0.9 | 983.1 (+0.0%) |
| 12 | Fury (two-hand) | Orc | 963.3 | Orc / Night Elf 957.8 | Orc (963.3) | 964.0 | -0.7 | 963.3 (+0.0%) |
| 13 | Shadow | Undead | 952.7 | Undead / Human 949.2 | Undead (952.7) | 952.8 | -0.1 | 952.7 (+0.0%) |
| 14 | Retribution | Undead | 944.1 | Undead / Human 939.7 | Undead (944.1) | 944.0 | +0.1 | 944.1 (+0.0%) |
| 15 | Frost | High Order | 912.1 | Undead 911.8 / High Order | High Order (912.1) | 911.1 | +1.0 | 912.1 (+0.0%) |
| 16 | Arms | Undead | 905.0 | Undead / Night Elf 899.8 | Undead (905.0) | 905.6 | -0.6 | 905.0 (+0.0%) |
| 17 | Arcane | Gnome | 902.0 | Undead 900.8 / Gnome | Gnome (902.0) | 901.6 | +0.4 | 902.0 (+0.0%) |
| 18 | Enhancement | Orc | 883.8 | Orc / Dwarf 877.4 | Orc (883.8) | 884.2 | -0.4 | 883.8 (+0.0%) |
| 19 | Feral | Night Elf | 867.2 | Windshaper 854.2 / Night Elf | Night Elf (867.2) | 866.8 | +0.4 | 867.2 (+0.0%) |
| 20 | Balance | Night Elf | 851.0 | Windshaper 849.4 / Night Elf | Night Elf (851.0) | 851.2 | -0.2 | 851.0 (+0.0%) |
| 21 | Rogue Combat Daggers | Undead | 773.3 | Undead / Gnome 770.1 | Undead (773.3) | 773.3 | +0.0 | 773.3 (+0.0%) |
| 22 | Elemental | Windshaper | 772.5 | Windshaper / Dwarf 768.3 | Windshaper (772.5) | 772.2 | +0.3 | 772.5 (+0.0%) |
| 23 | Smite | Undead | 766.7 | Undead / Gnome 747.2 | Undead (766.7) | 766.8 | -0.1 | 766.7 (+0.0%) |
| 24 | Rogue Combat Swords | Undead | 765.2 | Undead / High Order 758.8 | Undead (765.2) | 765.4 | -0.2 | 765.2 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 734.8 | Undead / Gnome 731.1 | Undead (734.8) | 734.9 | -0.1 | 734.8 (+0.0%) |
| 26 | Rogue Seal Fate Swords | Undead | 732.2 | Undead / Gnome 724.6 | Undead (732.2) | 731.8 | +0.4 | 732.2 (+0.0%) |
| 27 | Rogue Mutilate | Undead | 723.8 | Undead / Gnome 716.7 | Undead (723.8) | 723.3 | +0.5 | 723.8 (+0.0%) |
| 28 | Rogue Subtlety | Undead | 717.1 | Undead / Night Elf 714.6 | Undead (717.1) | 717.2 | -0.1 | 717.1 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 811.2 | 811.1 (at Windshaper 811.2) | 811.2 |
| hunter__beast-mastery-tallstrider | Orc | 1060.7 | 1060.7 (at Orc 1060.7) | (new) |
| hunter__beast-mastery-wolf | Orc | 1074.2 | 1074.3 (at Orc 1074.2) | (new) |
| hunter__marksmanship-tallstrider | Orc | 1075.5 | 1075.4 (at Orc 1075.5) | (new) |
| hunter__marksmanship-wolf | Orc | 1083.1 | 1083.1 (at Orc 1083.1) | (new) |
| hunter__survival-tallstrider | Orc | 987.6 | 987.8 (at Orc 987.6) | (new) |
| hunter__survival-wolf | Orc | 995.4 | 995.7 (at Orc 995.4) | (new) |
| paladin__level_60_shock | Undead | 887.7 | 887.8 (at Undead 887.7) | 887.7 |
| paladin__level_60_shock_ret | Undead | 931.2 | 931.6 (at Undead 931.2) | 931.2 |
| paladin__level_60_sub_holy | Undead | 949.6 | 948.8 (at Undead 949.6) | 949.6 |
| priest__shadow-holy | Undead | 910.7 | 910.4 (at Undead 910.7) | 910.7 |
| shaman__elemental-level60-mana-tide | Windshaper | 757.0 | 757.0 (at Windshaper 757.0) | 757.0 |
| shaman__enhancement-imp-gw | Orc | 879.6 | 880.1 (at Orc 879.6) | 879.6 |
| shaman__enhancement-mana-tide | Orc | 795.9 | 796.6 (at Orc 795.9) | 795.9 |
| shaman__enhancement-water-shield | Orc | 835.5 | 836.3 (at Orc 835.5) | 835.5 |

Top over bottom: 1.58x

Top over bottom: 1.58x

What moved / findings:

- Nothing moved: every build at every race is identical to dd663e6 (5k, seed 1), so the raid sim's shared changes to sim/core (buffs, debuffs, Mana Tide per member, Battle Shout and Furious Howl labels, attack tables by unit index) leak nothing into the single-player presets. The shared 20k run has 76 of 77 within 0.5 of published; Frostfire +0.9 as before.
- New: six hunter pet variants (BM / MM / Survival with a Tallstrider or a wolf). Orc is best for each, and each is within 0.3 of its published number.
- The new duty variants (Judgement of Wisdom / Crusader, Curse of Recklessness, Sunder, Faerie Fire) are raid-sim role builds, outside the race sweep.
- Best race against report race: Fire Gnome +1.1 and Affliction Orc +0.1, the 20k-measured ties. No new finding.

</details>

<details><summary>Previous §1 (dd663e6, 2026-10-28)</summary>

### 1 (superseded 2026-10-30, d50909a) Cross-spec table (master dd663e6: standards 31 rotation-intent pass for warrior, mage, warlock, Elemental and Holy Shock, Smite without Chastise, the Dwarf gear-trade split of Artisan's Precision; full re-sweep 2026-10-28)

Same method: the report's base requests, every race, 5000 iterations, seed 1, with each race's own req/races/ override applied (standards 29) through the tree's `race_override.apply`. The pass-13 fix to `tools/audit/fairness/sweep.py` had not reached master; it is re-applied this pass (without it, Dwarf, Gnome rogue, Smite and High Order rows read 2 to 15 DPS low). All 19 Level 60 gear sets pass 1b and 5a. "Report's published" is the deployed `ui/dps_report/data/builds.json`.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (1274e15) |
|---|---|---|---|---|---|---|---|---|
| 1 | Beast Mastery | Orc | 1131.8 | Orc / Night Elf 1119.5 | Orc (1131.8) | 1131.8 | +0.0 | 1131.8 (+0.0%) |
| 2 | Marksmanship | Orc | 1116.1 | Orc / Night Elf 1109.6 | Orc (1116.1) | 1115.7 | +0.4 | 1116.1 (+0.0%) |
| 3 | Lone Wolf (hunter) | Night Elf | 1093.8 | Windshaper 1093.5 / Night Elf | Night Elf (1093.8) | 1094.3 | -0.5 | 1093.8 (+0.0%) |
| 4 | Fire | Gnome | 1090.6 | Undead 1086.9 / Gnome | Human (1089.5) | 1089.0 | +0.5 | 1090.6 (+0.0%) |
| 5 | Frostfire | Human | 1089.9 | Orc 1080.5 / Human | Human (1089.9) | 1087.5 | +2.4 | 1089.9 (+0.0%) |
| 6 | Demonology | Orc | 1052.0 | Orc / Gnome 1050.7 | Orc (1052.0) | 1051.8 | +0.2 | 1052.0 (+0.0%) |
| 7 | Survival | Orc | 1028.8 | Orc / Night Elf 1019.1 | Orc (1028.8) | 1028.9 | -0.1 | 1028.8 (+0.0%) |
| 8 | Affliction | Orc | 1019.8 | Orc / Human 1019.7 | Human (1019.7) | 1018.1 | +1.6 | 1019.8 (+0.0%) |
| 9 | Destruction | Orc | 1002.1 | Orc / Human 1000.1 | Orc (1002.1) | 1001.6 | +0.5 | 1002.1 (+0.0%) |
| 10 | Destruction Fire | Undead | 987.4 | Undead / Human 982.0 | Undead (987.4) | 986.4 | +1.0 | 987.4 (+0.0%) |
| 11 | Fury (dual wield) | Orc | 983.1 | Orc / Night Elf 977.7 | Orc (983.1) | 982.2 | +0.9 | 983.1 (+0.0%) |
| 12 | Fury (two-hand) | Orc | 963.3 | Orc / Night Elf 957.8 | Orc (963.3) | 964.0 | -0.7 | 963.3 (+0.0%) |
| 13 | Shadow | Undead | 952.7 | Undead / Human 949.2 | Undead (952.7) | 952.8 | -0.1 | 952.7 (+0.0%) |
| 14 | Retribution | Undead | 944.1 | Undead / Human 939.7 | Undead (944.1) | 944.0 | +0.1 | 944.1 (+0.0%) |
| 15 | Frost | High Order | 912.1 | Undead 911.8 / High Order | High Order (912.1) | 911.1 | +1.0 | 912.1 (+0.0%) |
| 16 | Arms | Undead | 905.0 | Undead / Night Elf 899.8 | Undead (905.0) | 905.6 | -0.6 | 905.0 (+0.0%) |
| 17 | Arcane | Gnome | 902.0 | Undead 900.8 / Gnome | Gnome (902.0) | 901.6 | +0.4 | 902.0 (+0.0%) |
| 18 | Enhancement | Orc | 883.8 | Orc / Dwarf 877.4 | Orc (883.8) | 884.2 | -0.4 | 883.8 (+0.0%) |
| 19 | Feral | Night Elf | 867.2 | Windshaper 854.2 / Night Elf | Night Elf (867.2) | 866.8 | +0.4 | 867.2 (+0.0%) |
| 20 | Balance | Night Elf | 851.0 | Windshaper 849.4 / Night Elf | Night Elf (851.0) | 851.2 | -0.2 | 851.0 (+0.0%) |
| 21 | Rogue Combat Daggers | Undead | 773.3 | Undead / Gnome 770.1 | Undead (773.3) | 773.3 | +0.0 | 773.3 (+0.0%) |
| 22 | Elemental | Windshaper | 772.5 | Windshaper / Dwarf 768.3 | Windshaper (772.5) | 772.2 | +0.3 | 772.1 (+0.1%) |
| 23 | Smite | Undead | 766.7 | Undead / Gnome 747.2 | Undead (766.7) | 766.8 | -0.1 | 766.7 (+0.0%) |
| 24 | Rogue Combat Swords | Undead | 765.2 | Undead / High Order 758.8 | Undead (765.2) | 765.4 | -0.2 | 765.2 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 734.8 | Undead / Gnome 731.1 | Undead (734.8) | 734.9 | -0.1 | 734.8 (+0.0%) |
| 26 | Rogue Seal Fate Swords | Undead | 732.2 | Undead / Gnome 724.6 | Undead (732.2) | 731.8 | +0.4 | 732.2 (+0.0%) |
| 27 | Rogue Mutilate | Undead | 723.8 | Undead / Gnome 716.7 | Undead (723.8) | 723.3 | +0.5 | 723.8 (+0.0%) |
| 28 | Rogue Subtlety | Undead | 717.1 | Undead / Night Elf 714.6 | Undead (717.1) | 717.2 | -0.1 | 717.1 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 811.2 | 811.1 (at Windshaper 811.2) | 811.2 |
| paladin__level_60_shock | Undead | 887.7 | 887.8 (at Undead 887.7) | 887.7 |
| paladin__level_60_shock_ret | Undead | 931.2 | 931.6 (at Undead 931.2) | 931.2 |
| paladin__level_60_sub_holy | Undead | 949.6 | 948.8 (at Undead 949.6) | 949.6 |
| priest__shadow-holy | Undead | 910.7 | 910.4 (at Undead 910.7) | 910.7 |
| shaman__elemental-level60-mana-tide | Windshaper | 757.0 | 757.0 (at Windshaper 757.0) | 756.9 |
| shaman__enhancement-imp-gw | Orc | 879.6 | 880.1 (at Orc 879.6) | 879.6 |
| shaman__enhancement-mana-tide | Orc | 795.9 | 796.6 (at Orc 795.9) | 795.9 |
| shaman__enhancement-water-shield | Orc | 835.5 | 836.3 (at Orc 835.5) | 835.5 |

Top over bottom: 1.58x

What moved / findings:

- No report race moved (every preset race +0.0 at 5k, seed 1), so the cross-spec ranking is unchanged from 1274e15. The shared 20k run has 57 of 58 requests within 0.5 of published; Frostfire is +0.9 (1087.5 -> 1088.4), the size 8624ba126 measured for its Evocation cutoff (+0.25 at 180 s, +0.8 at 180 +- 20 s), inside the 1.5 tolerance.
- Non-report races, each attributed: Fire Orc +2.3 / Troll +0.4 (8624ba126, racials after Scorch); Frostfire Orc +1.4, Undead -1.6, Gnome -1.1, High Order +0.6, Troll +0.2 (8624ba126, one Evocation cutoff; Orc and Undead race files removed); Elemental all races +0.1 to +0.5 (3ad93a86b, lower-rank Lightning Bolt); warlock Troll -2.0 to +1.4 (d387da420, Berserking before a filler); Fury 2H Night Elf +7.1, Fury / Arms Night Elf +0.1 / +0.2 (dd4ff5d91, Elune's Light never with Recklessness). None overtakes its preset race.
- Smite (e419e7f50, no Chastise) and the Dwarf gear-trade split (5f96ef4c0) move no race total; the priest Shadowguard commits are report-only.
- Best race against report race: Fire Gnome +1.1 and Affliction Orc +0.1, the ties measured at 20k in passes 11 and 12. No new finding.
- Top over bottom: 1.58x (unchanged).

</details>

<details><summary>Previous §1 (1274e15, 2026-10-28)</summary>

### 1 (superseded 2026-10-28, dd663e6) Cross-spec table (master 1274e15: the launch realms' 2026-10-28 hotfix for Trueshot Aura and Aspect of the Hawk, the 9 race-tuned rotations of 2026-10-28; full re-sweep 2026-10-28)

Same method: the report's base requests, every race, 5000 iterations, seed 1, with each race's own req/races/ override applied (standards 29). `tools/audit/fairness/sweep.py` now applies the overrides itself through the tree's `race_override.apply`; the committed copy didn't, which on a first run made every overridden race (Dwarf, Gnome rogues, Smite races ...) look 2 to 13 DPS down. All 19 Level 60 gear sets pass 1b and 5a. "Report's published" is the deployed `ui/dps_report/data/builds.json` after the full re-sim 5b019f33c.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (5d27b00) |
|---|---|---|---|---|---|---|---|---|
| 1 | Beast Mastery | Orc | 1131.8 | Orc / Night Elf 1119.5 | Orc (1131.8) | 1131.8 | +0.0 | 1150.6 (-1.6%) |
| 2 | Marksmanship | Orc | 1116.1 | Orc / Night Elf 1109.6 | Orc (1116.1) | 1115.7 | +0.4 | 1137.7 (-1.9%) |
| 3 | Lone Wolf (hunter) | Night Elf | 1093.8 | Windshaper 1093.5 / Night Elf | Night Elf (1093.8) | 1094.3 | -0.5 | 1118.4 (-2.2%) |
| 4 | Fire | Gnome | 1090.6 | Undead 1086.9 / Gnome | Human (1089.5) | 1089.0 | +0.5 | 1090.6 (+0.0%) |
| 5 | Frostfire | Human | 1089.9 | Undead 1081.2 / Human | Human (1089.9) | 1087.5 | +2.4 | 1089.9 (+0.0%) |
| 6 | Demonology | Orc | 1052.0 | Orc / Gnome 1050.7 | Orc (1052.0) | 1051.8 | +0.2 | 1052.0 (+0.0%) |
| 7 | Survival | Orc | 1028.8 | Orc / Night Elf 1019.1 | Orc (1028.8) | 1028.9 | -0.1 | 1029.7 (-0.1%) |
| 8 | Affliction | Orc | 1019.8 | Orc / Human 1019.7 | Human (1019.7) | 1018.1 | +1.6 | 1019.8 (+0.0%) |
| 9 | Destruction | Orc | 1002.1 | Orc / Human 1000.1 | Orc (1002.1) | 1001.6 | +0.5 | 1002.1 (+0.0%) |
| 10 | Destruction Fire | Undead | 987.4 | Undead / Human 982.0 | Undead (987.4) | 986.4 | +1.0 | 987.4 (+0.0%) |
| 11 | Fury (dual wield) | Orc | 983.1 | Orc / Night Elf 977.6 | Orc (983.1) | 982.2 | +0.9 | 983.1 (+0.0%) |
| 12 | Fury (two-hand) | Orc | 963.3 | Orc / Human 953.6 | Orc (963.3) | 964.0 | -0.7 | 963.3 (+0.0%) |
| 13 | Shadow | Undead | 952.7 | Undead / Human 949.2 | Undead (952.7) | 952.8 | -0.1 | 952.7 (+0.0%) |
| 14 | Retribution | Undead | 944.1 | Undead / Human 939.7 | Undead (944.1) | 944.0 | +0.1 | 944.1 (+0.0%) |
| 15 | Frost | High Order | 912.1 | Undead 911.8 / High Order | High Order (912.1) | 911.1 | +1.0 | 912.1 (+0.0%) |
| 16 | Arms | Undead | 905.0 | Undead / High Order 899.7 | Undead (905.0) | 905.6 | -0.6 | 905.0 (+0.0%) |
| 17 | Arcane | Gnome | 902.0 | Undead 900.8 / Gnome | Gnome (902.0) | 901.6 | +0.4 | 902.0 (+0.0%) |
| 18 | Enhancement | Orc | 883.8 | Orc / Dwarf 877.4 | Orc (883.8) | 884.2 | -0.4 | 883.8 (+0.0%) |
| 19 | Feral | Night Elf | 867.2 | Windshaper 854.2 / Night Elf | Night Elf (867.2) | 866.8 | +0.4 | 867.2 (+0.0%) |
| 20 | Balance | Night Elf | 851.0 | Windshaper 849.4 / Night Elf | Night Elf (851.0) | 851.2 | -0.2 | 851.0 (+0.0%) |
| 21 | Rogue Combat Daggers | Undead | 773.3 | Undead / Gnome 770.1 | Undead (773.3) | 773.3 | +0.0 | 773.3 (+0.0%) |
| 22 | Elemental | Windshaper | 772.1 | Windshaper / Dwarf 767.8 | Windshaper (772.1) | 772.2 | -0.1 | 772.1 (+0.0%) |
| 23 | Smite | Undead | 766.7 | Undead / Gnome 747.2 | Undead (766.7) | 766.8 | -0.1 | 766.7 (+0.0%) |
| 24 | Rogue Combat Swords | Undead | 765.2 | Undead / High Order 758.8 | Undead (765.2) | 765.4 | -0.2 | 765.2 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Undead | 734.8 | Undead / Gnome 731.1 | Undead (734.8) | 734.9 | -0.1 | 734.8 (+0.0%) |
| 26 | Rogue Seal Fate Swords | Undead | 732.2 | Undead / Gnome 724.6 | Undead (732.2) | 731.8 | +0.4 | 732.2 (+0.0%) |
| 27 | Rogue Mutilate | Undead | 723.8 | Undead / Gnome 716.7 | Undead (723.8) | 723.3 | +0.5 | 723.8 (+0.0%) |
| 28 | Rogue Subtlety | Undead | 717.1 | Undead / Night Elf 714.6 | Undead (717.1) | 717.2 | -0.1 | 717.1 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 811.2 | 811.1 (at Windshaper 811.2) | 811.2 |
| paladin__level_60_shock | Undead | 887.7 | 887.8 (at Undead 887.7) | 887.7 |
| paladin__level_60_shock_ret | Undead | 931.2 | 931.6 (at Undead 931.2) | 931.2 |
| paladin__level_60_sub_holy | Undead | 949.6 | 948.8 (at Undead 949.6) | 949.6 |
| priest__shadow-holy | Undead | 910.7 | 910.4 (at Undead 910.7) | 910.7 |
| shaman__elemental-level60-mana-tide | Windshaper | 756.9 | 757.0 (at Windshaper 756.9) | 756.9 |
| shaman__enhancement-imp-gw | Orc | 879.6 | 880.1 (at Orc 879.6) | 879.6 |
| shaman__enhancement-mana-tide | Orc | 795.9 | 796.6 (at Orc 795.9) | 795.9 |
| shaman__enhancement-water-shield | Orc | 835.5 | 836.3 (at Orc 835.5) | 835.5 |

Top over bottom: 1.58x

What moved / findings:

- Hunters only, from 73cedc9a9 (Trueshot Aura rank 5 at 50 instead of 100, ranks 1-4 hotfixed; Hawk rank 6 at 55 cast instead of rank 5's 90): Lone Wolf -24.1 to -24.7 (-2.2%), Marksmanship -21.0 to -22.0 (-1.9%), Beast Mastery -17.8 to -18.8 (-1.6%), Survival -0.9 to -1.0 (-0.1%). The drop is uniform across all 8 races of each build, so no race-dependent leak. Trueshot Aura gives ranged attack power only: no other spec moved (every other report race is +0.0).
- Ranking: hunters stay 1 to 3 and Survival 7th, but the margin over Fire / Frostfire shrinks (Lone Wolf 1093.8 against Fire 1089.5 and Frostfire 1089.9).
- Non-report races that moved are the 9 race-tuned rotations added after 5d27b00 (pass 12): Frostfire High Order +14.7, Fury Night Elf +8.4, Arcane High Order +4.7, Elemental Troll +4.4 / +4.6, Gnome warlocks +1.2 to +4.8. None overtakes its preset race.
- Published against current: within 0.5 everywhere except Frostfire +2.4 and Affliction +1.6, both unchanged since pass 11 (5k noise; the shared 20k run matches published within 0.5 on all 58 requests).
- Best race against report race: Fire Gnome +1.1 and Affliction Orc +0.1 over the preset, ties already measured at 20k (passes 11 and 12). No new finding.
- Top over bottom: 1.58x (was 1.60x).

</details>

<details><summary>Previous §1 (5d27b00, 2026-10-28)</summary>

### 1 (superseded 2026-10-28, 1274e15) Cross-spec table (master 5d27b00: development notes post 8 racials (Blood Fury 2 min, Berserking 15 sec, Touch of the Grave 15 sec ICD), standards 29 race-tuned rotations and gear, the presets' race re-picks; full re-sweep 2026-10-28)

Same method: the report's base requests, every race, 5000 iterations, seed 1, now with each race's own req/races/ override applied (standards 29, as run_build.py's race sweep does). All 19 Level 60 gear sets pass 1b and 5a. "Report's published" is the deployed `ui/dps_report/data/builds.json` (table.py reads it from this pass; the metas' published.dps still lag, results-20261027-1).

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (06a8987) |
|---|---|---|---|---|---|---|---|---|
| 1 | Beast Mastery | Orc | 1150.6 | Orc / Night Elf 1138.0 | Orc (1150.6) | 1150.4 | +0.2 | 1146.3 (+0.4%) |
| 2 | Marksmanship | Orc | 1137.7 | Orc / Night Elf 1130.7 | Orc (1137.7) | 1137.3 | +0.4 | 1132.7 (+0.4%) |
| 3 | Lone Wolf (hunter) | Night Elf | 1118.4 | Windshaper 1118.2 / Night Elf | Night Elf (1118.4) | 1118.9 | -0.5 | 1118.4 (+0.0%) |
| 4 | Fire | Gnome | 1090.6 | Undead 1086.9 / Gnome | Human (1089.5) | 1089.0 | +0.5 | 1090.6 (+0.0%) |
| 5 | Frostfire | Human | 1089.9 | Undead 1081.2 / Human | Human (1089.9) | 1087.5 | +2.4 | 1089.9 (+0.0%) |
| 6 | Demonology | Orc | 1052.0 | Orc / Human 1049.5 | Orc (1052.0) | 1051.8 | +0.2 | 1049.5 (+0.2%) |
| 7 | Survival | Orc | 1029.7 | Orc / Night Elf 1020.0 | Orc (1029.7) | 1029.8 | -0.1 | 1024.8 (+0.5%) |
| 8 | Affliction | Orc | 1019.8 | Orc / Human 1019.7 | Human (1019.7) | 1018.1 | +1.6 | 1019.7 (+0.0%) |
| 9 | Destruction | Orc | 1002.1 | Orc / Human 1000.1 | Orc (1002.1) | 1001.6 | +0.5 | 1000.1 (+0.2%) |
| 10 | Destruction Fire | Undead | 987.4 | Undead / Human 982.0 | Undead (987.4) | 986.4 | +1.0 | 982.0 (+0.5%) |
| 11 | Fury (dual wield) | Orc | 983.1 | Orc / Human 977.1 | Orc (983.1) | 982.2 | +0.9 | 977.1 (+0.6%) |
| 12 | Fury (two-hand) | Orc | 963.3 | Orc / Human 953.6 | Orc (963.3) | 964.0 | -0.7 | 956.0 (+0.8%) |
| 13 | Shadow | Undead | 952.7 | Undead / Human 949.2 | Undead (952.7) | 952.8 | -0.1 | 949.6 (+0.3%) |
| 14 | Retribution | Undead | 944.1 | Undead / Human 939.7 | Undead (944.1) | 944.0 | +0.1 | 940.1 (+0.4%) |
| 15 | Frost | High Order | 912.1 | Undead 911.8 / High Order | High Order (912.1) | 911.1 | +1.0 | 912.1 (+0.0%) |
| 16 | Arms | Undead | 905.0 | Undead / High Order 899.7 | Undead (905.0) | 905.6 | -0.6 | 900.7 (+0.5%) |
| 17 | Arcane | Gnome | 902.0 | Undead 900.8 / Gnome | Gnome (902.0) | 901.6 | +0.4 | 902.0 (+0.0%) |
| 18 | Enhancement | Orc | 883.8 | Orc / Dwarf 877.4 | Orc (883.8) | 884.2 | -0.4 | 882.5 (+0.1%) |
| 19 | Feral | Night Elf | 867.2 | Windshaper 854.2 / Night Elf | Night Elf (867.2) | 866.8 | +0.4 | 867.2 (+0.0%) |
| 20 | Balance | Night Elf | 851.0 | Windshaper 849.4 / Night Elf | Night Elf (851.0) | 851.2 | -0.2 | 850.0 (+0.1%) |
| 21 | Rogue Combat Daggers | Undead | 773.3 | Undead / Gnome 770.1 | Undead (773.3) | 773.3 | +0.0 | 768.0 (+0.7%) |
| 22 | Elemental | Windshaper | 772.1 | Windshaper / Dwarf 767.8 | Windshaper (772.1) | 772.2 | -0.1 | 772.1 (+0.0%) |
| 23 | Smite | Undead | 766.7 | Undead / Gnome 747.2 | Undead (766.7) | 766.8 | -0.1 | 762.9 (+0.5%) |
| 24 | Rogue Combat Swords | Undead | 765.2 | Undead / High Order 758.8 | Undead (765.2) | 765.4 | -0.2 | 760.0 (+0.7%) |
| 25 | Rogue Seal Fate Daggers | Undead | 734.8 | Undead / Gnome 731.1 | Undead (734.8) | 734.9 | -0.1 | 729.5 (+0.7%) |
| 26 | Rogue Seal Fate Swords | Undead | 732.2 | Undead / Gnome 724.6 | Undead (732.2) | 731.8 | +0.4 | 726.2 (+0.8%) |
| 27 | Rogue Mutilate | Undead | 723.8 | Undead / Gnome 716.7 | Undead (723.8) | 723.3 | +0.5 | 717.4 (+0.9%) |
| 28 | Rogue Subtlety | Undead | 717.1 | Undead / Night Elf 714.6 | Undead (717.1) | 717.2 | -0.1 | 714.6 (+0.3%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 811.2 | 811.1 (at Windshaper 811.2) | 811.2 |
| paladin__level_60_shock | Undead | 887.7 | 887.8 (at Undead 887.7) | 866.5 |
| paladin__level_60_shock_ret | Undead | 931.2 | 931.6 (at Undead 931.2) | 928.5 |
| paladin__level_60_sub_holy | Undead | 949.6 | 948.8 (at Undead 949.6) | 944.0 |
| priest__shadow-holy | Undead | 910.7 | 910.4 (at Undead 910.7) | 907.6 |
| shaman__elemental-level60-mana-tide | Windshaper | 756.9 | 757.0 (at Windshaper 756.9) | 756.9 |
| shaman__enhancement-imp-gw | Orc | 879.6 | 880.1 (at Orc 879.6) | 878.5 |
| shaman__enhancement-mana-tide | Orc | 795.9 | 796.6 (at Orc 795.9) | 793.7 |
| shaman__enhancement-water-shield | Orc | 835.5 | 836.3 (at Orc 835.5) | 834.6 |

Top over bottom: 1.60x

What moved / findings:

- Orc, Undead and Troll builds rose 0.2% to 0.9% from post 8's racials (ae8522c14, race-gated in sim/core, no leak): Fury +0.6 / +0.8% (Blood Fury), hunters +0.4 to +0.5%, rogues +0.3 to +0.9% and Arms / Ret / Shadow / Smite / Destruction Fire +0.3 to +0.5% (Touch of the Grave). Builds of other races did not move (Fire, Frostfire, Frost, Arcane, Elemental, Feral, Lone Wolf: 0.0).
- Paladin variants: Shock +21.2 from the Undead Light's Vigil rotation (35928cc48); Shock Ret +2.7 and Sub Holy +5.6 (Touch of the Grave plus the same retune).
- fairness-20261027-1 is resolved: every preset now uses its best race. Remaining best-vs-report gaps are ties (20k paired seeds 1 / 1000003): Fire Gnome +0.7 over Human, Affliction Orc +0.6 over Human, Balance Wrath High Order = Windshaper.
- Published against current: the 5k sweep is within 2.4 of builds.json everywhere (noise); the shared 20k run matches it within 0.1.
- Top over bottom: 1.60x.

</details>

<details><summary>Previous §1 (06a8987, 2026-10-27)</summary>

### 1 (superseded 2026-10-28) Cross-spec table (master 06a8987: the 2026-10-26 racial pass, Missile Barrage off Arcane Missiles' missiles, Ignite off Arcane Instability and Arcane Power, Shadow-only Spellstone; full re-sweep 2026-10-27)

Same method: the report's base requests, every race, 5000 iterations, seed 1. All 19 Level 60 gear sets pass 1b and 5a. "Report's published" is the deployed `ui/dps_report/data/builds.json` (table.py now reads it; the metas' published.dps are stale, results-20261027-1).

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (99bd53a) |
|---|---|---|---|---|---|---|---|---|
| 1 | Beast Mastery | Orc | 1146.3 | Orc / Night Elf 1138.0 | Human (1133.9) | 1133.7 | +0.2 | 1143.6 (+0.2%) |
| 2 | Marksmanship | Orc | 1132.7 | Orc / Night Elf 1130.7 | Human (1126.5) | 1126.3 | +0.2 | 1136.3 (-0.3%) |
| 3 | Lone Wolf (hunter) | Night Elf | 1118.4 | Windshaper 1118.2 / Night Elf | Windshaper (1118.2) | 1116.9 | +1.3 | 1123.9 (-0.5%) |
| 4 | Fire | Gnome | 1090.6 | Undead 1082.2 / Gnome | Human (1089.5) | 1089.0 | +0.5 | 1100.4 (-0.9%) |
| 5 | Frostfire | Human | 1089.9 | Undead 1073.4 / Human | Human (1089.9) | 1087.5 | +2.4 | 1097.6 (-0.7%) |
| 6 | Demonology | Human | 1049.5 | Orc 1047.3 / Human | Human (1049.5) | 1050.2 | -0.7 | 1060.1 (-1.0%) |
| 7 | Survival | Orc | 1024.8 | Orc / Night Elf 1020.0 | Human (1016.4) | 1016.3 | +0.1 | 1025.7 (-0.1%) |
| 8 | Affliction | Human | 1019.7 | Orc 1015.4 / Human | Human (1019.7) | 1018.1 | +1.6 | 1030.4 (-1.0%) |
| 9 | Destruction | Human | 1000.1 | Orc 997.4 / Human | Human (1000.1) | 1000.1 | +0.0 | 1012.3 (-1.2%) |
| 10 | Destruction Fire | Human | 982.0 | Undead 982.0 / Human | Human (982.0) | 981.9 | +0.1 | 988.1 (-0.6%) |
| 11 | Fury (dual wield) | Human | 977.1 | Windshaper 976.3 / Human | Orc (976.1) | 975.2 | +0.9 | 987.3 (-1.0%) |
| 12 | Fury (two-hand) | Orc | 956.0 | Orc / Human 953.6 | Orc (956.0) | 956.7 | -0.7 | 965.1 (-0.9%) |
| 13 | Shadow | Troll | 949.6 | Troll / Human 949.2 | Human (949.2) | 949.2 | +0.0 | 956.8 (-0.8%) |
| 14 | Retribution | Undead | 940.1 | Undead / Human 939.7 | Human (939.7) | 937.8 | +1.9 | 947.0 (-0.7%) |
| 15 | Frost | High Order | 912.1 | Undead 907.4 / High Order | High Order (912.1) | 911.1 | +1.0 | 947.1 (-3.7%) |
| 16 | Arcane | Gnome | 902.0 | Undead 896.6 / Gnome | Human (899.4) | 899.1 | +0.3 | 983.2 (-8.3%) |
| 17 | Arms | Undead | 900.7 | Undead / High Order 899.7 | Orc (899.0) | 898.7 | +0.3 | 906.7 (-0.7%) |
| 18 | Enhancement | Windshaper | 882.5 | Windshaper / Dwarf 877.4 | Orc (880.0) | 880.5 | -0.5 | 887.6 (-0.6%) |
| 19 | Feral | Night Elf | 867.2 | Windshaper 854.2 / Night Elf | Night Elf (867.2) | 866.8 | +0.4 | 867.2 (+0.0%) |
| 20 | Balance | Night Elf | 850.0 | Tauren 841.9 / Night Elf | Tauren (841.9) | 841.5 | +0.4 | 852.5 (-0.3%) |
| 21 | Elemental | Windshaper | 772.1 | Windshaper / Dwarf 762.8 | Windshaper (772.1) | 772.2 | -0.1 | 776.6 (-0.6%) |
| 22 | Rogue Combat Daggers | Undead | 768.0 | Undead / High Order 765.8 | Windshaper (765.8) | 765.6 | +0.2 | 770.5 (-0.3%) |
| 23 | Smite | Undead | 762.9 | Undead / Gnome 742.8 | Undead (762.9) | 763.5 | -0.6 | 762.9 (+0.0%) |
| 24 | Rogue Combat Swords | Undead | 760.0 | Undead / High Order 758.8 | Windshaper (758.8) | 759.1 | -0.3 | 764.4 (-0.6%) |
| 25 | Rogue Seal Fate Daggers | Undead | 729.5 | Undead / High Order 726.9 | Orc (726.0) | 725.3 | +0.7 | 732.1 (-0.4%) |
| 26 | Rogue Seal Fate Swords | Undead | 726.2 | Undead / Night Elf 723.7 | Orc (722.1) | 721.9 | +0.2 | 729.4 (-0.4%) |
| 27 | Rogue Mutilate | Undead | 717.4 | Undead / High Order 714.8 | Windshaper (714.8) | 714.9 | -0.1 | 719.4 (-0.3%) |
| 28 | Rogue Subtlety | Night Elf | 714.6 | Undead 712.0 / Night Elf | Night Elf (714.6) | 714.9 | -0.3 | 715.8 (-0.2%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 811.2 | 800.7 (at Tauren 801.1) | 811.9 |
| paladin__level_60_shock | Undead | 866.5 | 863.6 (at Human 864.2) | 869.2 |
| paladin__level_60_shock_ret | Undead | 928.5 | 925.5 (at Human 925.2) | 932.3 |
| paladin__level_60_sub_holy | Undead | 944.0 | 941.8 (at Human 942.7) | 949.8 |
| priest__shadow-holy | Troll | 907.6 | 906.7 (at Human 906.7) | 914.2 |
| shaman__elemental-level60-mana-tide | Windshaper | 756.9 | 757.0 (at Windshaper 756.9) | 761.8 |
| shaman__enhancement-imp-gw | Windshaper | 878.5 | 876.4 (at Orc 875.9) | 883.7 |
| shaman__enhancement-mana-tide | Windshaper | 793.7 | 793.1 (at Orc 792.5) | 798.8 |
| shaman__enhancement-water-shield | Windshaper | 834.6 | 832.7 (at Orc 831.9) | 839.7 |

Top over bottom: 1.60x

What moved / findings:

- Every build moved, from the racial pass (500e3a147): mostly -0.5% to -1.2%, as Human crit fell 2% to 1%, Orc lost its 1% crit, Tauren and Dwarf lost 2% crit damage and Skyborne haste fell 3% to 2%. The change is in sim/core and gated by race only, so no class-specific leak.
- Arcane -8.3% and Frost -3.7% (Frost's APL casts Arcane Missiles): Missile Barrage no longer procs from the missiles (a52cdcf53, user ruling). Fire and Frostfire also lose Arcane Instability on Ignite (db6e43f98). Warlocks lose the Spellstone's Fire half (d6fcdd3ef): Destruction Fire -0.6%.
- Published against current: the shared 20k run matches builds.json within 0.05 on all 58 builds; the 5k sweep is within 2.4 (noise).
- **fairness-20261027-1 (high):** the report races were not re-picked after the racial pass. The best race now differs for 13 builds by 1 to 12 DPS (20k paired seeds): BM, MM and Survival want Orc (+12.2, +6.1, +8.4), Balance Night Elf (+8.5), rogues Undead (+2 to +4), Arcane Gnome, Arms Undead, Enhancement Windshaper. With Orc, Survival (1024.6) passes Affliction (1018.3).
- Top over bottom: 1.60x at the best races, 1.59x at the report races (was 1.60x).

</details>

<details><summary>Previous §1 (f62cb79, 2026-10-26)</summary>


Same method: the report's base requests, every race, 5000 iterations, seed 1. All 19 Level 60 gear sets pass 1b and 5a. "Report's published" is now the deployed `ui/dps_report/data/builds.json`, not the req metas' `published.dps`, which the regeneration doesn't refresh.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (74b3a5f) |
|---|---|---|---|---|---|---|---|---|
| 1 | Beast Mastery | Human | 1143.6 | Orc 1139.7 / Human | Human (1143.6) | 1143.7 | -0.1 | 1141.4 (+0.2%) |
| 2 | Marksmanship | Human | 1136.3 | Orc 1133.4 / Human | Human (1136.3) | 1136.1 | +0.2 | 1139.6 (-0.3%) |
| 3 | Lone Wolf (hunter) | High Order | 1123.9 | Windshaper 1123.9 / High Order | Windshaper (1123.9) | 1122.9 | +1.0 | 1127.9 (-0.4%) |
| 4 | Fire | Human | 1100.4 | Orc 1095.6 / Human | Human (1100.4) | 1100.6 | -0.2 | 1100.8 (-0.0%) |
| 5 | Frostfire | Human | 1097.6 | Orc 1085.3 / Human | Human (1097.6) | 1096.1 | +1.5 | 1098.0 (-0.0%) |
| 6 | Demonology | Human | 1060.1 | Orc 1054.4 / Human | Human (1060.1) | 1060.4 | -0.3 | 1064.9 (-0.5%) |
| 7 | Affliction | Human | 1030.4 | Orc 1024.5 / Human | Human (1030.4) | 1029.4 | +1.0 | 1036.4 (-0.6%) |
| 8 | Survival | Human | 1025.7 | Orc 1025.0 / Human | Human (1025.7) | 1025.4 | +0.3 | 1025.5 (+0.0%) |
| 9 | Destruction | Human | 1012.3 | Orc 1006.7 / Human | Human (1012.3) | 1011.9 | +0.4 | 1012.2 (+0.0%) |
| 10 | Destruction Fire | Human | 988.1 | Orc 986.6 / Human | Human (988.1) | 988.1 | +0.0 | 987.5 (+0.1%) |
| 11 | Fury (dual wield) | Orc | 987.3 | Orc / Human 987.1 | Orc (987.3) | 986.5 | +0.8 | 987.3 (+0.0%) |
| 12 | Arcane | Human | 983.2 | Orc 983.0 / Human | Human (983.2) | 982.5 | +0.7 | 983.2 (+0.0%) |
| 13 | Fury (two-hand) | Orc | 965.1 | Orc / Human 962.6 | Orc (965.1) | 965.6 | -0.5 | 965.1 (+0.0%) |
| 14 | Shadow | Human | 956.8 | Troll 949.6 / Human | Human (956.8) | 956.8 | +0.0 | 961.7 (-0.5%) |
| 15 | Frost | High Order | 947.1 | Orc 944.8 / High Order | High Order (947.1) | 946.9 | +0.2 | 947.1 (+0.0%) |
| 16 | Retribution | Human | 947.0 | Undead 940.1 / Human | Human (947.0) | 945.1 | +1.9 | 947.0 (+0.0%) |
| 17 | Arms | Orc | 906.7 | Orc / Human 904.4 | Orc (906.7) | 906.6 | +0.1 | 906.7 (+0.0%) |
| 18 | Enhancement | Orc | 887.6 | Orc / Dwarf 879.4 | Orc (887.6) | 888.0 | -0.4 | 887.7 (-0.0%) |
| 19 | Feral | Night Elf | 867.2 | Tauren 862.8 / Night Elf | Night Elf (867.2) | 866.8 | +0.4 | 867.1 (+0.0%) |
| 20 | Balance | Tauren | 852.5 | Tauren / Night Elf 850.0 | Tauren (852.5) | 852.1 | +0.4 | 856.7 (-0.5%) |
| 21 | Elemental | Windshaper | 776.6 | Windshaper / Dwarf 772.6 | Windshaper (776.6) | 776.9 | -0.3 | 777.1 (-0.1%) |
| 22 | Rogue Combat Daggers | High Order | 770.5 | Windshaper 770.5 / High Order | Windshaper (770.5) | 770.3 | +0.2 | 770.5 (+0.0%) |
| 23 | Rogue Combat Swords | Orc | 764.4 | Orc / High Order 763.9 | Windshaper (763.9) | 764.0 | -0.1 | 764.4 (+0.0%) |
| 24 | Smite | Undead | 762.9 | Undead / Gnome 742.8 | Undead (762.9) | 763.5 | -0.6 | 765.5 (-0.3%) |
| 25 | Rogue Seal Fate Daggers | Orc | 732.1 | Orc / Human 731.7 | Orc (732.1) | 731.5 | +0.6 | 732.1 (+0.0%) |
| 26 | Rogue Seal Fate Swords | Human | 729.4 | Orc 729.4 / Human | Orc (729.4) | 728.9 | +0.5 | 729.4 (+0.0%) |
| 27 | Rogue Mutilate | Orc | 719.4 | Orc / High Order 719.1 | Windshaper (719.1) | 718.9 | +0.2 | 719.4 (+0.0%) |
| 28 | Rogue Subtlety | Orc | 715.8 | Orc / Night Elf 714.6 | Night Elf (714.6) | 714.9 | -0.3 | 715.8 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 811.9 | 810.9 (at Tauren 811.3) | 814.0 |
| paladin__level_60_shock | Human | 869.2 | 868.8 (at Human 869.2) | 869.4 |
| paladin__level_60_shock_ret | Human | 932.3 | 932.4 (at Human 932.3) | new |
| paladin__level_60_sub_holy | Human | 949.8 | 949.1 (at Human 949.8) | 949.8 |
| priest__shadow-holy | Human | 914.2 | 914.2 (at Human 914.2) | 918.9 |
| shaman__elemental-level60-mana-tide | Windshaper | 761.8 | 761.6 (at Windshaper 761.8) | 762.2 |
| shaman__enhancement-imp-gw | Orc | 883.7 | 884.2 (at Orc 883.7) | 883.8 |
| shaman__enhancement-mana-tide | Orc | 798.8 | 800.0 (at Orc 798.8) | 798.9 |
| shaman__enhancement-water-shield | Windshaper | 839.7 | 839.8 (at Orc 839.6) | 839.7 |

Top over bottom: 1.60x

What moved / findings:

- DoT and channel specs, from live ticks (32a6848f9, `dot_live_ticks`): Affliction -6.0, Demonology -4.8, Shadow -4.9, Shadow + Holy -4.7, Balance -4.2, Balance Wrath -2.1, Smite -2.6 (#23 to #24, below Combat Swords), Elemental -0.5, Fire / Frostfire -0.4. Ranks otherwise unchanged.
- Hunters, from the Multi-Shot cast and base RAP 110: BM +2.2, Marksmanship -3.3, Lone Wolf -4.0, Survival +0.2. They stay #1 to #3 and #8.
- Feral +0.1 with the Bite change. Warriors, rogues, Arcane, Frost, Ret and Enhancement unchanged to the decimal, so no shared change leaked. The new core mechanics are gated only by spell school and Forever mode, never by class.
- Published against current: all within 1.9 of builds.json (0 of 57 over 0.5 in the shared 20k run). The req metas are 3 to 6 stale for the moved builds; the dashboard is current.
- Best race: report race everywhere, Lone Wolf High Order ties Windshaper (1123.9).
- No new findings. Top over bottom: 1.60x (was 1.59x).
- Addendum, pass 9 (master 99bd53a, 2026-10-27): new variant Level 60 Shock (Ret side) (51442388b, 878000154), Human 932.3, published 932.4; Human is its best race (Undead 928.5, Dwarf 925.3). Its request matches Level 60 Ret in gear, buffs, debuffs, consumes and raid hits except talents and rotation. No sim code changed; the other paladin builds re-swept unchanged to the decimal.

</details>

<details><summary>Previous §1 (74b3a5f, 2026-10-26)</summary>

Same method: the report's base requests, every race, 5000 iterations, seed 1. All 19 Level 60 gear sets pass 1b and 5a.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (016daa6) |
|---|---|---|---|---|---|---|---|---|
| 1 | Beast Mastery | Human | 1141.4 | Orc 1137.6 / Human | Human (1141.4) | 1141.6 | -0.2 | 1171.9 (-2.6%) |
| 2 | Marksmanship | Human | 1139.6 | Orc 1136.4 / Human | Human (1139.6) | 1139.4 | +0.2 | 1168.4 (-2.5%) |
| 3 | Lone Wolf (hunter) | Human | 1127.9 | Windshaper 1127.4 / Human | Windshaper (1127.4) | 1127.0 | +0.4 | 1156.6 (-2.5%) |
| 4 | Fire | Human | 1100.8 | Orc 1096.2 / Human | Human (1100.8) | 1101.0 | -0.2 | 1100.8 (+0.0%) |
| 5 | Frostfire | Human | 1098.0 | Orc 1085.8 / Human | Human (1098.0) | 1096.4 | +1.6 | 1098.0 (+0.0%) |
| 6 | Demonology | Human | 1064.9 | Orc 1062.1 / Human | Human (1064.9) | 1065.1 | -0.2 | 1064.9 (+0.0%) |
| 7 | Affliction | Human | 1036.4 | Orc 1033.4 / Human | Human (1036.4) | 1035.3 | +1.1 | 1036.4 (+0.0%) |
| 8 | Survival | Human | 1025.5 | Orc 1024.8 / Human | Human (1025.5) | 1025.2 | +0.3 | 1055.7 (-2.9%) |
| 9 | Destruction | Human | 1012.2 | Orc 1008.9 / Human | Human (1012.2) | 1011.8 | +0.4 | 1012.2 (+0.0%) |
| 10 | Destruction Fire | Human | 987.5 | Orc 987.1 / Human | Human (987.5) | 987.4 | +0.1 | 987.5 (+0.0%) |
| 11 | Fury (dual wield) | Orc | 987.3 | Orc / Human 987.1 | Orc (987.3) | 986.6 | +0.7 | 1069.1 (-7.7%) |
| 12 | Arcane | Human | 983.2 | Orc 983.0 / Human | Human (983.2) | 982.5 | +0.7 | 983.2 (+0.0%) |
| 13 | Fury (two-hand) | Orc | 965.1 | Orc / Human 962.6 | Orc (965.1) | 965.6 | -0.5 | 1034.5 (-6.7%) |
| 14 | Shadow | Human | 961.7 | Troll 954.5 / Human | Human (961.7) | 961.8 | -0.1 | 961.7 (+0.0%) |
| 15 | Frost | High Order | 947.1 | Orc 944.8 / High Order | High Order (947.1) | 946.6 | +0.5 | 946.8 (+0.0%) |
| 16 | Retribution | Human | 947.0 | Undead 940.1 / Human | Human (947.0) | 945.1 | +1.9 | 947.0 (+0.0%) |
| 17 | Arms | Orc | 906.7 | Orc / Human 904.4 | Orc (906.7) | 906.6 | +0.1 | 956.5 (-5.2%) |
| 18 | Enhancement | Orc | 887.7 | Orc / Dwarf 879.4 | Orc (887.7) | 888.1 | -0.4 | 887.7 (+0.0%) |
| 19 | Feral | Night Elf | 867.1 | Tauren 862.7 / Night Elf | Night Elf (867.1) | 868.1 | -1.0 | 868.5 (-0.2%) |
| 20 | Balance | Tauren | 856.7 | Tauren / Night Elf 854.1 | Tauren (856.7) | 856.3 | +0.4 | 856.7 (+0.0%) |
| 21 | Elemental | Windshaper | 777.1 | Windshaper / Dwarf 773.0 | Windshaper (777.1) | 777.4 | -0.3 | 777.1 (+0.0%) |
| 22 | Rogue Combat Daggers | High Order | 770.5 | Windshaper 770.5 / High Order | Windshaper (770.5) | 770.3 | +0.2 | 770.5 (+0.0%) |
| 23 | Smite | Undead | 765.5 | Undead / Gnome 745.6 | Undead (765.5) | 766.1 | -0.6 | 765.5 (+0.0%) |
| 24 | Rogue Combat Swords | Orc | 764.4 | Orc / High Order 763.9 | Windshaper (763.9) | 764.0 | -0.1 | 764.4 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Orc | 732.1 | Orc / Human 731.7 | Orc (732.1) | 731.5 | +0.6 | 732.1 (+0.0%) |
| 26 | Rogue Seal Fate Swords | Human | 729.4 | Orc 729.4 / Human | Orc (729.4) | 728.9 | +0.5 | 729.4 (+0.0%) |
| 27 | Rogue Mutilate | Orc | 719.4 | Orc / High Order 719.1 | Windshaper (719.1) | 718.9 | +0.2 | 719.4 (+0.0%) |
| 28 | Rogue Subtlety | Orc | 715.8 | Orc / Night Elf 714.6 | Night Elf (714.6) | 715.9 | -1.3 | 715.8 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | High Order | 814.0 | 813.3 (at Tauren 813.7) | 814.0 |
| paladin__level_60_shock | Human | 869.4 | 869.0 (at Human 869.4) | 869.4 |
| paladin__level_60_sub_holy | Human | 949.8 | 949.1 (at Human 949.8) | 949.8 |
| priest__shadow-holy | Human | 918.9 | 918.9 (at Human 918.9) | 918.9 |
| shaman__elemental-level60-mana-tide | Windshaper | 762.2 | 762.1 (at Windshaper 762.2) | 762.2 |
| shaman__enhancement-imp-gw | Orc | 883.8 | 884.3 (at Orc 883.8) | 883.8 |
| shaman__enhancement-mana-tide | Orc | 798.9 | 800.0 (at Orc 798.9) | 798.9 |
| shaman__enhancement-water-shield | Windshaper | 839.7 | 839.9 (at Orc 839.7) | 839.7 |

Top over bottom: 1.59x

What moved / findings:

- Warriors: Fury -82 (-7.7%), Fury 2H -69 (-6.7%), Arms -50 (-5.2%). That is the flat Rage ruling (107874b7, rage.go s = 0) and the re-searched warrior rotations (44fdd859, 41665489). Fury drops from #6 to #11, Arms from #15 to #17.
- Hunters: BM -30.5, Marksmanship -28.8, Lone Wolf -28.7, Survival -30.2 (-2.5 to -2.9%). That is Classic's crit per Agility at 60 (01afcb1d, 0f47f49e) plus the Multi-Shot rotations and the Human Marksmanship (cdceb56c). BM, Marksmanship and Lone Wolf stay #1 to #3 and Survival stays #8.
- Race base stats (92484f3c): Feral (Night Elf) -1.4, Subtlety (Night Elf) -1.2, Frost (High Order) +0.3. No report build plays a Dwarf or Gnome. Every other class is unchanged to the decimal, so no shared change leaked.
- Published against current: every build within 1.9 at 5000 iterations (Ret +1.9 and Frostfire +1.6 are the usual seed noise). The req metas of Feral and Subtlety are 1.0 to 1.5 stale (868.1 / 715.9 against 866.7 / 714.9), but the dashboard's builds.json carries the re-simmed numbers (117d18af), so the published ranking is current.
- Best race: fairness-20261025-1 resolved (Marksmanship now Human, the best race). Subtlety: Orc and Night Elf tie at 20k (715.2 / 714.7 vs 714.9 / 714.7, seeds 1 / 1000003), keep. Lone Wolf: Human and Windshaper tie at 20k (1127.1 / 1127.0 vs 1127.0 / 1127.6), keep.
- No new findings. Top over bottom: 1.59x (was 1.64x).

</details>

<details><summary>Previous §1 (016daa6, 2026-10-25 19:03)</summary>

Same method: the report's base requests, every race, 5000 iterations, seed 1. All 19 Level 60 gear sets pass 1b and 5a.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (54878fa) |
|---|---|---|---|---|---|---|---|---|
| 1 | Beast Mastery | Human | 1171.9 | Orc 1167.8 / Human | Human (1171.9) | 1171.5 | +0.4 | 1172.1 (-0.0%) |
| 2 | Marksmanship | Human | 1168.4 | Windshaper 1166.7 / Human | Windshaper (1166.7) | 1166.1 | +0.6 | 1169.4 (-0.1%) |
| 3 | Lone Wolf (hunter) | Windshaper | 1156.6 | Windshaper / Human 1156.1 | Windshaper (1156.6) | 1156.8 | -0.2 | 1159.7 (-0.3%) |
| 4 | Fire | Human | 1100.8 | Orc 1096.2 / Human | Human (1100.8) | 1101.0 | -0.2 | 1100.8 (+0.0%) |
| 5 | Frostfire | Human | 1098.0 | Orc 1085.8 / Human | Human (1098.0) | 1096.4 | +1.6 | 1098.0 (+0.0%) |
| 6 | Fury (dual wield) | Orc | 1069.1 | Orc / Human 1064.9 | Orc (1069.1) | 1068.7 | +0.4 | 1069.1 (+0.0%) |
| 7 | Demonology | Human | 1064.9 | Orc 1062.1 / Human | Human (1064.9) | 1065.1 | -0.2 | 1064.9 (+0.0%) |
| 8 | Survival | Human | 1055.7 | Orc 1054.7 / Human | Human (1055.7) | 1055.0 | +0.7 | 1057.1 (-0.1%) |
| 9 | Affliction | Human | 1036.4 | Orc 1033.4 / Human | Human (1036.4) | 1035.3 | +1.1 | 1036.4 (+0.0%) |
| 10 | Fury (two-hand) | Orc | 1034.5 | Orc / Human 1030.9 | Orc (1034.5) | 1033.7 | +0.8 | 1034.5 (+0.0%) |
| 11 | Destruction | Human | 1012.2 | Orc 1008.9 / Human | Human (1012.2) | 1011.8 | +0.4 | 1012.2 (+0.0%) |
| 12 | Destruction Fire | Human | 987.5 | Orc 987.1 / Human | Human (987.5) | 987.4 | +0.1 | 987.5 (+0.0%) |
| 13 | Arcane | Human | 983.2 | Orc 983.0 / Human | Human (983.2) | 982.5 | +0.7 | 983.2 (+0.0%) |
| 14 | Shadow | Human | 961.7 | Troll 954.5 / Human | Human (961.7) | 961.8 | -0.1 | 961.7 (+0.0%) |
| 15 | Arms | Orc | 956.5 | Orc / Human 955.4 | Orc (956.5) | 957.4 | -0.9 | 956.5 (+0.0%) |
| 16 | Retribution | Human | 947.0 | Undead 940.1 / Human | Human (947.0) | 945.1 | +1.9 | 947.0 (+0.0%) |
| 17 | Frost | High Order | 946.8 | Orc 944.8 / High Order | High Order (946.8) | 946.6 | +0.2 | 946.8 (+0.0%) |
| 18 | Enhancement | Orc | 887.7 | Orc / Dwarf 878.9 | Orc (887.7) | 888.1 | -0.4 | 887.7 (+0.0%) |
| 19 | Feral | Night Elf | 868.5 | Tauren 862.7 / Night Elf | Night Elf (868.5) | 868.1 | +0.4 | 868.5 (+0.0%) |
| 20 | Balance | Tauren | 856.7 | Tauren / Night Elf 854.1 | Tauren (856.7) | 856.3 | +0.4 | 856.7 (+0.0%) |
| 21 | Elemental | Windshaper | 777.1 | Windshaper / Dwarf 773.0 | Windshaper (777.1) | 777.4 | -0.3 | 777.1 (+0.0%) |
| 22 | Rogue Combat Daggers | Windshaper | 770.5 | Windshaper / High Order 769.9 | Windshaper (770.5) | 770.3 | +0.2 | 770.5 (+0.0%) |
| 23 | Smite | Undead | 765.5 | Undead / Gnome 745.6 | Undead (765.5) | 766.1 | -0.6 | 765.5 (+0.0%) |
| 24 | Rogue Combat Swords | Orc | 764.4 | Orc / High Order 763.7 | Windshaper (763.9) | 764.0 | -0.1 | 764.4 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Orc | 732.1 | Orc / Human 731.7 | Orc (732.1) | 731.5 | +0.6 | 732.1 (+0.0%) |
| 26 | Rogue Seal Fate Swords | Human | 729.4 | Orc 729.4 / Human | Orc (729.4) | 728.9 | +0.5 | 729.4 (+0.0%) |
| 27 | Rogue Mutilate | Orc | 719.4 | Orc / Human 718.7 | Windshaper (719.1) | 718.9 | +0.2 | 719.4 (+0.0%) |
| 28 | Rogue Subtlety | Orc | 715.8 | Orc / Night Elf 715.7 | Night Elf (715.7) | 715.9 | -0.2 | 715.8 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Windshaper | 814.0 | 813.3 (at Tauren 813.7) | 814.0 |
| paladin__level_60_shock | Human | 869.4 | 869.0 (at Human 869.4) | 869.4 |
| paladin__level_60_sub_holy | Human | 949.8 | 949.1 (at Human 949.8) | 949.8 |
| priest__shadow-holy | Human | 918.9 | 918.9 (at Human 918.9) | 918.9 |
| shaman__elemental-level60-mana-tide | Windshaper | 762.2 | 762.1 (at Windshaper 762.2) | 762.2 |
| shaman__enhancement-imp-gw | Orc | 883.8 | 884.3 (at Orc 883.8) | 883.8 |
| shaman__enhancement-mana-tide | Orc | 798.9 | 800.0 (at Orc 798.9) | 798.9 |
| shaman__enhancement-water-shield | Windshaper | 839.7 | 839.9 (at Orc 839.7) | 839.7 |

Top over bottom: 1.64x

What moved / findings:

- Only the hunters moved: Beast Mastery -0.2, Marksmanship -1.0, Survival -1.4, Lone Wolf -3.1 (best race against 54878fa). That is e71b90f5: the base presets are now the old Mark duty presets (own Hunter's Mark, one GCD and 60 mana each cast, the raid's mark off), which the ruling put at 0.5 to 2.5 DPS. Every other build and variant is identical to the 54878fa sweep, so the database changes (Wall of the Dead, Changuk Smasher, Axe of Inevitable Ruin) did not reach any preset.
- Hunter's Mark is ranged attack power only (core huntersMarkAura), and no request carries the raid's mark, so dropping it from the raid changes no non-hunter. The raid's Sunder stays on for all 57 requests; the hunter/warrior asymmetry is the user's ruling (standards 23), not re-flagged.
- Published against current: every build within 1.9 at 5000 iterations; the shared 20k run (vs_published) has 0 of 57 off by more than 0.5. Ret +1.9 and Frostfire +1.6 are seed noise, as last pass.
- Best race: fairness-20261025-1 still open. On the new Marksmanship request Human beats its Windshaper by 2.6 / 2.3 (20k, seeds 1 / 1000003: 1168.8 / 1168.0 vs 1166.1 / 1165.6). Lone Wolf stays Windshaper (+0.5 here). Other near-ties are noise.
- Top over bottom: 1.64x (unchanged).

</details>

<details><summary>Previous §1 (54878fa, 2026-10-25 13:18)</summary>

Same method: the report's base requests, every race, 5000 iterations, seed 1. All 19 Level 60 gear sets pass 1b and 5a.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (1e2f7ec) |
|---|---|---|---|---|---|---|---|---|
| 1 | Beast Mastery | Human | 1172.1 | Orc 1168.2 / Human | Human (1172.1) | 1172.0 | +0.1 | 971.0 (+20.7%) |
| 2 | Marksmanship | Human | 1169.4 | Windshaper 1168.0 / Human | Windshaper (1168.0) | 1167.6 | +0.4 | 1044.8 (+11.9%) |
| 3 | Lone Wolf (hunter) | Windshaper | 1159.7 | Windshaper / Human 1158.3 | Windshaper (1159.7) | 1159.3 | +0.4 | 1094.6 (+5.9%) |
| 4 | Fire | Human | 1100.8 | Orc 1096.2 / Human | Human (1100.8) | 1101.0 | -0.2 | 1067.5 (+3.1%) |
| 5 | Frostfire | Human | 1098.0 | Orc 1085.8 / Human | Human (1098.0) | 1096.4 | +1.6 | 1083.7 (+1.3%) |
| 6 | Fury (dual wield) | Orc | 1069.1 | Orc / Human 1064.9 | Orc (1069.1) | 1068.7 | +0.4 | 989.7 (+8.0%) |
| 7 | Demonology | Human | 1064.9 | Orc 1062.1 / Human | Human (1064.9) | 1065.1 | -0.2 | 1177.8 (-9.6%) |
| 8 | Survival | Human | 1057.1 | Orc 1056.1 / Human | Human (1057.1) | 1056.6 | +0.5 | 934.9 (+13.1%) |
| 9 | Affliction | Human | 1036.4 | Orc 1033.4 / Human | Human (1036.4) | 1035.3 | +1.1 | 1066.4 (-2.8%) |
| 10 | Fury (two-hand) | Orc | 1034.5 | Orc / Human 1030.9 | Orc (1034.5) | 1033.7 | +0.8 | 971.0 (+6.5%) |
| 11 | Destruction | Human | 1012.2 | Orc 1008.9 / Human | Human (1012.2) | 1011.8 | +0.4 | 1048.1 (-3.4%) |
| 12 | Destruction Fire | Human | 987.5 | Orc 987.1 / Human | Human (987.5) | 987.4 | +0.1 | 1019.7 (-3.2%) |
| 13 | Arcane | Human | 983.2 | Orc 983.0 / Human | Human (983.2) | 982.5 | +0.7 | 964.8 (+1.9%) |
| 14 | Shadow | Human | 961.7 | Troll 954.5 / Human | Human (961.7) | 961.8 | -0.1 | 960.6 (+0.1%) |
| 15 | Arms | Orc | 956.5 | Orc / Human 955.4 | Orc (956.5) | 957.4 | -0.9 | 976.8 (-2.1%) |
| 16 | Retribution | Human | 947.0 | Undead 940.1 / Human | Human (947.0) | 945.1 | +1.9 | 889.1 (+6.5%) |
| 17 | Frost | High Order | 946.8 | Orc 944.8 / High Order | High Order (946.8) | 946.6 | +0.2 | 844.4 (+12.1%) |
| 18 | Enhancement | Orc | 887.7 | Orc / Dwarf 878.9 | Orc (887.7) | 888.1 | -0.4 | 892.0 (-0.5%) |
| 19 | Feral | Night Elf | 868.5 | Tauren 862.7 / Night Elf | Night Elf (868.5) | 868.1 | +0.4 | 752.9 (+15.4%) |
| 20 | Balance | Tauren | 856.7 | Tauren / Night Elf 854.1 | Tauren (856.7) | 856.3 | +0.4 | 873.1 (-1.9%) |
| 21 | Elemental | Windshaper | 777.1 | Windshaper / Dwarf 773.0 | Windshaper (777.1) | 777.4 | -0.3 | 772.0 (+0.7%) |
| 22 | Rogue Combat Daggers | Windshaper | 770.5 | Windshaper / High Order 769.9 | Windshaper (770.5) | 770.3 | +0.2 | 725.5 (+6.2%) |
| 23 | Smite | Undead | 765.5 | Undead / Gnome 745.6 | Undead (765.5) | 766.1 | -0.6 | 765.8 (-0.0%) |
| 24 | Rogue Combat Swords | Orc | 764.4 | Orc / High Order 763.7 | Windshaper (763.9) | 764.0 | -0.1 | 726.5 (+5.2%) |
| 25 | Rogue Seal Fate Daggers | Orc | 732.1 | Orc / Human 731.7 | Orc (732.1) | 731.5 | +0.6 | 687.2 (+6.5%) |
| 26 | Rogue Seal Fate Swords | Human | 729.4 | Orc 729.4 / Human | Orc (729.4) | 728.9 | +0.5 | 677.8 (+7.6%) |
| 27 | Rogue Mutilate | Orc | 719.4 | Orc / Human 718.7 | Windshaper (719.1) | 718.9 | +0.2 | 683.9 (+5.2%) |
| 28 | Rogue Subtlety | Orc | 715.8 | Orc / Night Elf 715.7 | Night Elf (715.7) | 715.9 | -0.2 | 656.7 (+9.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Windshaper | 814.0 | 813.3 (at Tauren 813.7) | 826.2 |
| paladin__level_60_shock | Human | 869.4 | 869.0 (at Human 869.4) | 901.0 |
| paladin__level_60_sub_holy | Human | 949.8 | 949.1 (at Human 949.8) | 883.6 |
| priest__shadow-holy | Human | 918.9 | 918.9 (at Human 918.9) | 917.1 |
| shaman__elemental-level60-mana-tide | Windshaper | 762.2 | 762.1 (at Windshaper 762.2) | 761.3 |
| shaman__enhancement-imp-gw | Orc | 883.8 | 884.3 (at Orc 883.8) | 887.9 |
| shaman__enhancement-mana-tide | Orc | 798.9 | 800.0 (at Orc 798.9) | 802.5 |
| shaman__enhancement-water-shield | Windshaper | 839.7 | 839.9 (at Orc 839.7) | 842.2 |

Top over bottom: 1.64x

What moved / findings:

- Every class moved against the 1e2f7ec sweep, all attributed: the alignment round (sim/core Rage on misses and crits, natural flasks, open explosives, crit elixir, wands, item effects; standards 4, 10, 11, 21 updates), each class's regear and rotation round (8% yellow cap, merged via claude/keen-brown-o2g32n), and standards 26 must-take talents. The largest: Demonology -112.9 (Suppression 5/5, measured 68.1 by its commit 0b566e87e), Beast Mastery +201.1, Survival +122.2, Marksmanship +124.6, Feral +115.6, Frost +102.4 (regear and rotation rounds). Hunters now hold the top three.
- Published against current: every build within 1.9 at 5000 iterations; the shared 20k run (vs_published) has 0 of 64 off by more than 0.5. Ret +1.9 and Frostfire +1.6 here are seed noise.
- Best race: Marksmanship loses 2.5 on its Windshaper to the Human (20k, seeds 1 and 1000003; the duty mark build 2.6). Finding fairness-20261025-1. Lone Wolf stays Windshaper (+1.0 at 20k). Rogue Combat Swords and Mutilate (Orc +0.5 / +0.3), Seal Fate Swords (Human = Orc), Subtlety (+0.1), Balance Wrath (+0.3) and Enhancement Water Shield (tie) are within noise.
- Feral has Engineering but no Goblin Sapper: correct, the sapper's spell row is not usable shapeshifted (consumes.go, measured 0.0 with it added).
- Top over bottom: 1.64x (was 1.79x).

</details>

<details><summary>Previous §1 (1e2f7ec, 2026-10-17 18:55)</summary>


Same method: the report's base requests, every race, 5000 iterations, seed 1. All 19 Level 60 gear sets pass 1b and 5a.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (0a204d4) |
|---|---|---|---|---|---|---|---|---|
| 1 | Demonology | Human | 1177.8 | Orc 1173.6 / Human | Human (1177.8) | 1177.7 | +0.1 | 1177.8 (+0.0%) |
| 2 | Lone Wolf (hunter) | Windshaper | 1094.6 | Windshaper / High Order 1093.2 | Windshaper (1094.6) | 1094.1 | +0.5 | 1094.6 (+0.0%) |
| 3 | Frostfire | Human | 1083.7 | Orc 1078.2 / Human | Human (1083.7) | 1082.5 | +1.2 | 1083.7 (+0.0%) |
| 4 | Fire | Human | 1067.5 | Orc 1062.2 / Human | Human (1067.5) | 1067.0 | +0.5 | 1067.5 (+0.0%) |
| 5 | Affliction | Human | 1066.4 | Orc 1063.2 / Human | Human (1066.4) | 1066.6 | -0.2 | 1066.4 (+0.0%) |
| 6 | Destruction | Human | 1048.1 | Orc 1045.7 / Human | Human (1048.1) | 1047.4 | +0.7 | 1048.1 (+0.0%) |
| 7 | Marksmanship | Windshaper | 1044.8 | Windshaper / High Order 1043.6 | Windshaper (1044.8) | 1045.3 | -0.5 | 1044.8 (+0.0%) |
| 8 | Destruction Fire | Human | 1019.7 | Orc 1018.5 / Human | Human (1019.7) | 1019.2 | +0.5 | 1019.7 (+0.0%) |
| 9 | Fury (dual wield) | Orc | 989.7 | Orc / High Order 985.2 | Orc (989.7) | 989.8 | -0.1 | 989.7 (+0.0%) |
| 10 | Arms | Orc | 976.8 | Orc / Human 975.1 | Orc (976.8) | 977.2 | -0.4 | 976.8 (+0.0%) |
| 11 | Beast Mastery | Windshaper | 971.0 | Windshaper / High Order 969.9 | Windshaper (971.0) | 970.7 | +0.3 | 971.0 (+0.0%) |
| 12 | Fury (two-hand) | Orc | 971.0 | Orc / Human 969.4 | Orc (971.0) | 970.1 | +0.9 | 971.0 (+0.0%) |
| 13 | Arcane | Orc | 964.8 | Orc / Human 964.8 | Human (964.8) | 964.8 | +0.0 | 964.8 (+0.0%) |
| 14 | Shadow | Human | 960.6 | Undead 952.5 / Human | Human (960.6) | 960.7 | -0.1 | 960.6 (+0.0%) |
| 15 | Survival | Orc | 934.9 | Orc / Human 934.9 | Human (934.9) | 935.4 | -0.5 | 934.9 (+0.0%) |
| 16 | Enhancement | Orc | 892.0 | Orc / Dwarf 882.7 | Orc (892.0) | 892.2 | -0.2 | 892.0 (+0.0%) |
| 17 | Retribution | Human | 889.1 | Undead 885.6 / Human | Human (889.1) | 889.2 | -0.1 | 889.1 (+0.0%) |
| 18 | Balance | Tauren | 873.1 | Tauren / Night Elf 871.1 | Tauren (873.1) | 872.8 | +0.3 | 873.1 (+0.0%) |
| 19 | Frost | High Order | 844.4 | Orc 837.6 / High Order | High Order (844.4) | 843.3 | +1.1 | 844.4 (+0.0%) |
| 20 | Elemental | Windshaper | 772.0 | Windshaper / Dwarf 766.5 | Windshaper (772.0) | 771.8 | +0.2 | 772.0 (+0.0%) |
| 21 | Smite | Undead | 765.8 | Undead / Gnome 744.1 | Undead (765.8) | 765.4 | +0.4 | 765.8 (+0.0%) |
| 22 | Feral | Tauren | 752.9 | Tauren / High Order 749.6 | Tauren (752.9) | 752.9 | +0.0 | 752.9 (+0.0%) |
| 23 | Rogue Combat Swords | Windshaper | 726.5 | Windshaper / High Order 726.4 | Windshaper (726.5) | 726.4 | +0.1 | 726.5 (+0.0%) |
| 24 | Rogue Combat Daggers | Windshaper | 725.5 | Windshaper / High Order 725.2 | Windshaper (725.5) | 725.9 | -0.4 | 725.5 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Windshaper | 687.2 | Windshaper / High Order 686.8 | Windshaper (687.2) | 687.1 | +0.1 | 687.2 (+0.0%) |
| 26 | Rogue Mutilate | Windshaper | 683.9 | Windshaper / High Order 683.5 | Windshaper (683.9) | 684.2 | -0.3 | 683.9 (+0.0%) |
| 27 | Rogue Seal Fate Swords | Windshaper | 677.8 | Windshaper / High Order 677.7 | Windshaper (677.8) | 678.1 | -0.3 | 677.8 (+0.0%) |
| 28 | Rogue Subtlety | Orc | 656.7 | Orc / High Order 655.6 | Orc (656.7) | 656.3 | +0.4 | 656.7 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Tauren | 826.2 | 825.9 (at Tauren 826.2) | 826.2 |
| paladin__level_60_shock | Human | 901.0 | 901.7 (at Human 901.0) | 901.0 |
| paladin__level_60_sub_holy | Human | 883.6 | 883.1 (at Human 883.6) | 883.6 |
| priest__shadow-holy | Human | 917.1 | 917.1 (at Human 917.1) | 917.1 |
| shaman__elemental-level60-mana-tide | Windshaper | 761.3 | 761.4 (at Windshaper 761.3) | 761.3 |
| shaman__enhancement-imp-gw | Orc | 887.9 | 887.8 (at Orc 887.9) | 887.9 |
| shaman__enhancement-mana-tide | Orc | 802.5 | 802.8 (at Orc 802.5) | 802.5 |
| shaman__enhancement-water-shield | Orc | 842.2 | 842.2 (at Orc 842.2) | 842.2 |

Top over bottom: 1.79x

What moved / findings:

- Nothing. The sweep log is byte-identical to the 0a204d4 sweep (every base build and variant, every race). The item database regeneration (cb3f64fa enchant values and item sets) changed no item in the report requests; the db.json diff touches set names and random-suffix entries only. Racials (1e2f7ec5) regenerate only the UI text; the sim's racial code is unchanged. The `highest_rank_id` / top-rank changes (bdf075cc, spell_ranks.go, unit.go, shaman healing.go, Enhancement `rotationsNameTopRanks`) affect leveling and the rotation editor only.
- Every build is within 1.2 DPS of its published number; the report race is the best race everywhere. No new findings.
- Top over bottom is still 1.79×.

</details>

<details><summary>Previous §1 (0a204d4, 15:04)</summary>

### 1 (superseded 18:55) Cross-spec table (master 0a204d4: Wowhead item database refresh, shaman heal rank families; full re-sweep 2026-10-17 15:04 UTC)

Same method: the report's base requests, every race, 5000 iterations, seed 1. All 19 Level 60 gear sets pass 1b and 5a.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (1735382) |
|---|---|---|---|---|---|---|---|---|
| 1 | Demonology | Human | 1177.8 | Orc 1173.6 / Human | Human (1177.8) | 1177.7 | +0.1 | 1177.8 (+0.0%) |
| 2 | Lone Wolf (hunter) | Windshaper | 1094.6 | Windshaper / High Order 1093.2 | Windshaper (1094.6) | 1094.1 | +0.5 | 1094.6 (+0.0%) |
| 3 | Frostfire | Human | 1083.7 | Orc 1078.2 / Human | Human (1083.7) | 1082.5 | +1.2 | 1083.7 (+0.0%) |
| 4 | Fire | Human | 1067.5 | Orc 1062.2 / Human | Human (1067.5) | 1067.0 | +0.5 | 1067.5 (+0.0%) |
| 5 | Affliction | Human | 1066.4 | Orc 1063.2 / Human | Human (1066.4) | 1066.6 | -0.2 | 1066.4 (+0.0%) |
| 6 | Destruction | Human | 1048.1 | Orc 1045.7 / Human | Human (1048.1) | 1047.4 | +0.7 | 1048.1 (+0.0%) |
| 7 | Marksmanship | Windshaper | 1044.8 | Windshaper / High Order 1043.6 | Windshaper (1044.8) | 1045.3 | -0.5 | 1044.8 (+0.0%) |
| 8 | Destruction Fire | Human | 1019.7 | Orc 1018.5 / Human | Human (1019.7) | 1019.2 | +0.5 | 1019.7 (+0.0%) |
| 9 | Fury (dual wield) | Orc | 989.7 | Orc / High Order 985.2 | Orc (989.7) | 989.8 | -0.1 | 989.7 (+0.0%) |
| 10 | Arms | Orc | 976.8 | Orc / Human 975.1 | Orc (976.8) | 977.2 | -0.4 | 976.8 (+0.0%) |
| 11 | Beast Mastery | Windshaper | 971.0 | Windshaper / High Order 969.9 | Windshaper (971.0) | 970.7 | +0.3 | 971.0 (+0.0%) |
| 12 | Fury (two-hand) | Orc | 971.0 | Orc / Human 969.4 | Orc (971.0) | 970.1 | +0.9 | 971.0 (+0.0%) |
| 13 | Arcane | Orc | 964.8 | Orc / Human 964.8 | Human (964.8) | 964.8 | +0.0 | 964.8 (+0.0%) |
| 14 | Shadow | Human | 960.6 | Undead 952.5 / Human | Human (960.6) | 960.7 | -0.1 | 960.6 (+0.0%) |
| 15 | Survival | Orc | 934.9 | Orc / Human 934.9 | Human (934.9) | 935.4 | -0.5 | 934.9 (+0.0%) |
| 16 | Enhancement | Orc | 892.0 | Orc / Dwarf 882.7 | Orc (892.0) | 892.2 | -0.2 | 892.0 (+0.0%) |
| 17 | Retribution | Human | 889.1 | Undead 885.6 / Human | Human (889.1) | 889.2 | -0.1 | 889.1 (+0.0%) |
| 18 | Balance | Tauren | 873.1 | Tauren / Night Elf 871.1 | Tauren (873.1) | 872.8 | +0.3 | 873.1 (+0.0%) |
| 19 | Frost | High Order | 844.4 | Orc 837.6 / High Order | High Order (844.4) | 843.3 | +1.1 | 844.4 (+0.0%) |
| 20 | Elemental | Windshaper | 772.0 | Windshaper / Dwarf 766.5 | Windshaper (772.0) | 771.8 | +0.2 | 772.0 (+0.0%) |
| 21 | Smite | Undead | 765.8 | Undead / Gnome 744.1 | Undead (765.8) | 765.4 | +0.4 | 765.8 (+0.0%) |
| 22 | Feral | Tauren | 752.9 | Tauren / High Order 749.6 | Tauren (752.9) | 752.9 | +0.0 | 752.9 (+0.0%) |
| 23 | Rogue Combat Swords | Windshaper | 726.5 | Windshaper / High Order 726.4 | Windshaper (726.5) | 726.4 | +0.1 | 726.5 (+0.0%) |
| 24 | Rogue Combat Daggers | Windshaper | 725.5 | Windshaper / High Order 725.2 | Windshaper (725.5) | 725.9 | -0.4 | 725.5 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Windshaper | 687.2 | Windshaper / High Order 686.8 | Windshaper (687.2) | 687.1 | +0.1 | 687.2 (+0.0%) |
| 26 | Rogue Mutilate | Windshaper | 683.9 | Windshaper / High Order 683.5 | Windshaper (683.9) | 684.2 | -0.3 | 683.9 (+0.0%) |
| 27 | Rogue Seal Fate Swords | Windshaper | 677.8 | Windshaper / High Order 677.7 | Windshaper (677.8) | 678.1 | -0.3 | 677.8 (+0.0%) |
| 28 | Rogue Subtlety | Orc | 656.7 | Orc / High Order 655.6 | Orc (656.7) | 656.3 | +0.4 | 656.7 (+0.0%) |

| Variant | Best race | DPS | Report's published (at its race) | Before |
|---|---|---|---|---|
| druid__balance-wrath | Tauren | 826.2 | 825.9 (at Tauren 826.2) | 826.2 |
| paladin__level_60_shock | Human | 901.0 | 901.7 (at Human 901.0) | 901.0 |
| paladin__level_60_sub_holy | Human | 883.6 | 883.1 (at Human 883.6) | 883.6 |
| priest__shadow-holy | Human | 917.1 | 917.1 (at Human 917.1) | 917.1 |
| shaman__elemental-level60-mana-tide | Windshaper | 761.3 | 761.4 (at Windshaper 761.3) | 761.3 |
| shaman__enhancement-imp-gw | Orc | 887.9 | 887.8 (at Orc 887.9) | 887.9 |
| shaman__enhancement-mana-tide | Orc | 802.5 | 802.8 (at Orc 802.5) | 802.5 |
| shaman__enhancement-water-shield | Orc | 842.2 | 842.2 (at Orc 842.2) | 842.2 |

Top over bottom: 1.79x

What moved / findings:

- Nothing. Every base build and variant, at every race, is identical to the 1735382 sweep. The db regeneration (b1b07631) changed no synthetic item (ids 99xxxx) and no item in the report requests; the shaman heal rank families (b803e856) touch heals only.
- Every build is within 1.2 DPS of its published number (report version 35); the report race is the best race everywhere. No new findings.
- Top over bottom is still 1.79×.

</details>

<details><summary>Previous §1 (1735382, 00:50)</summary>

### 1 (superseded 15:04) Cross-spec table (master 1735382: raid Flametongue Totem for Enhancement, rotation pass 24; full re-sweep 2026-10-17 00:50 UTC)

Same method: the report's base requests, every race, 5000 iterations, seed 1. All 19 Level 60 gear sets pass 1b and 5a.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (850988f) |
|---|---|---|---|---|---|---|---|---|
| 1 | Demonology | Human | 1177.8 | Orc 1173.6 / Human | Human (1177.8) | 1177.7 | +0.1 | 1177.8 (+0.0%) |
| 2 | Lone Wolf (hunter) | Windshaper | 1094.6 | Windshaper / High Order 1093.2 | Windshaper (1094.6) | 1094.1 | +0.5 | 1094.6 (+0.0%) |
| 3 | Frostfire | Human | 1083.7 | Orc 1078.2 / Human | Human (1083.7) | 1082.5 | +1.2 | 1083.7 (+0.0%) |
| 4 | Fire | Human | 1067.5 | Orc 1062.2 / Human | Human (1067.5) | 1067.0 | +0.5 | 1067.5 (+0.0%) |
| 5 | Affliction | Human | 1066.4 | Orc 1063.2 / Human | Human (1066.4) | 1066.6 | -0.2 | 1066.4 (+0.0%) |
| 6 | Destruction | Human | 1048.1 | Orc 1045.7 / Human | Human (1048.1) | 1047.4 | +0.7 | 1048.1 (+0.0%) |
| 7 | Marksmanship | Windshaper | 1044.8 | Windshaper / High Order 1043.6 | Windshaper (1044.8) | 1045.3 | -0.5 | 1044.8 (+0.0%) |
| 8 | Destruction Fire | Human | 1019.7 | Orc 1018.5 / Human | Human (1019.7) | 1019.2 | +0.5 | 1019.7 (+0.0%) |
| 9 | Fury (dual wield) | Orc | 989.7 | Orc / High Order 985.2 | Orc (989.7) | 989.8 | -0.1 | 989.7 (+0.0%) |
| 10 | Arms | Orc | 976.8 | Orc / Human 975.1 | Orc (976.8) | 977.2 | -0.4 | 976.8 (+0.0%) |
| 11 | Beast Mastery | Windshaper | 971.0 | Windshaper / High Order 969.9 | Windshaper (971.0) | 970.7 | +0.3 | 969.4 (+0.2%) |
| 12 | Fury (two-hand) | Orc | 971.0 | Orc / Human 969.4 | Orc (971.0) | 970.1 | +0.9 | 971.0 (+0.0%) |
| 13 | Arcane | Orc | 964.8 | Orc / Human 964.8 | Human (964.8) | 964.8 | +0.0 | 964.8 (+0.0%) |
| 14 | Shadow | Human | 960.6 | Undead 952.5 / Human | Human (960.6) | 960.7 | -0.1 | 960.6 (+0.0%) |
| 15 | Survival | Orc | 934.9 | Orc / Human 934.9 | Human (934.9) | 935.4 | -0.5 | 934.9 (+0.0%) |
| 16 | Enhancement | Orc | 892.0 | Orc / Dwarf 882.7 | Orc (892.0) | 892.2 | -0.2 | 847.6 (+5.2%) |
| 17 | Retribution | Human | 889.1 | Undead 885.6 / Human | Human (889.1) | 889.2 | -0.1 | 889.1 (+0.0%) |
| 18 | Balance | Tauren | 873.1 | Tauren / Night Elf 871.1 | Tauren (873.1) | 872.8 | +0.3 | 873.1 (+0.0%) |
| 19 | Frost | High Order | 844.4 | Orc 837.6 / High Order | High Order (844.4) | 843.3 | +1.1 | 844.4 (+0.0%) |
| 20 | Elemental | Windshaper | 772.0 | Windshaper / Dwarf 766.5 | Windshaper (772.0) | 771.8 | +0.2 | 772.0 (+0.0%) |
| 21 | Smite | Undead | 765.8 | Undead / Gnome 744.1 | Undead (765.8) | 765.4 | +0.4 | 765.8 (+0.0%) |
| 22 | Feral | Tauren | 752.9 | Tauren / High Order 749.6 | Tauren (752.9) | 752.9 | +0.0 | 752.9 (+0.0%) |
| 23 | Rogue Combat Swords | Windshaper | 726.5 | Windshaper / High Order 726.4 | Windshaper (726.5) | 726.4 | +0.1 | 726.5 (+0.0%) |
| 24 | Rogue Combat Daggers | Windshaper | 725.5 | Windshaper / High Order 725.2 | Windshaper (725.5) | 725.9 | -0.4 | 725.5 (+0.0%) |
| 25 | Rogue Seal Fate Daggers | Windshaper | 687.2 | Windshaper / High Order 686.8 | Windshaper (687.2) | 687.1 | +0.1 | 687.2 (+0.0%) |
| 26 | Rogue Mutilate | Windshaper | 683.9 | Windshaper / High Order 683.5 | Windshaper (683.9) | 684.2 | -0.3 | 683.9 (+0.0%) |
| 27 | Rogue Seal Fate Swords | Windshaper | 677.8 | Windshaper / High Order 677.7 | Windshaper (677.8) | 678.1 | -0.3 | 677.8 (+0.0%) |
| 28 | Rogue Subtlety | Orc | 656.7 | Orc / High Order 655.6 | Orc (656.7) | 656.3 | +0.4 | 656.7 (+0.0%) |

**Findings:**
- **The published report is current.** Every base build and variant is within 1.2 DPS of its published number. The report's race is the best race everywhere; Arcane and Survival are exact Human/Orc ties.
- **What moved:**
  - Enhancement 847.6 to 892.0 (+5.2%): the raid's Flametongue Totem (standards 25, user ruling) plus rotation pass 24, with Elemental Focus in place of a Tidal Focus point. It passes Ret, Balance and Frost for 16th. Its variants gained +21 to +45.
  - BM +1.6 (Serpent Sting last).
  - Everything else is identical to the decimal.
- **Flametongue on top of the Windfury imbue** is now report assumption `sham_ftt_stack` with one value, per the user's ruling. It's still To Verify in game.
- Top over bottom is 1.79×.

</details>

<details><summary>Previous §1 (850988f, 18:40)</summary>

### 1 (superseded 00:50) Cross-spec table (master 850988f: no level partial resist, Salvation, rotation pass 23, the melee and rogue republishes; full re-sweep 2026-10-16 18:40 UTC)

Same method as 12:20: the report's own base requests, every race, 5000 iterations, seed 1. All 19 Level 60 gear sets pass 1b and 5a.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Gap | Before (8f0db21) |
|---|---|---|---|---|---|---|---|---|
| 1 | Demonology | Human | 1177.8 | Orc 1173.6 / Human | Human (1177.8) | 1177.7 | +0.1 | 1118.6 (+5.3%) |
| 2 | Lone Wolf (hunter) | Windshaper | 1094.6 | Windshaper / High Order 1093.2 | Windshaper (1094.6) | 1094.1 | +0.5 | 1076.1 (+1.7%) |
| 3 | Frostfire | Human | 1083.7 | Orc 1078.2 / Human | Human (1083.7) | 1082.5 | +1.2 | 1011.4 (+7.1%) |
| 4 | Fire | Human | 1067.5 | Orc 1062.2 / Human | Human (1067.5) | 1067.0 | +0.5 | 993.8 (+7.4%) |
| 5 | Affliction | Human | 1066.4 | Orc 1063.2 / Human | Human (1066.4) | 1066.6 | -0.2 | 1012.9 (+5.3%) |
| 6 | Destruction | Human | 1048.1 | Orc 1045.7 / Human | Human (1048.1) | 1047.4 | +0.7 | 997.1 (+5.1%) |
| 7 | Marksmanship | Windshaper | 1044.8 | Windshaper / High Order 1043.6 | Windshaper (1044.8) | 1045.3 | -0.5 | 1029.2 (+1.5%) |
| 8 | Destruction Fire | Human | 1019.7 | Orc 1018.5 / Human | Human (1019.7) | 1019.2 | +0.5 | 970.9 (+5.0%) |
| 9 | Fury (dual wield) | Orc | 989.7 | Orc / High Order 985.2 | Orc (989.7) | 989.8 | -0.1 | 986.0 (+0.4%) |
| 10 | Arms | Orc | 976.8 | Orc / Human 975.1 | Orc (976.8) | 977.2 | -0.4 | 976.1 (+0.1%) |
| 11 | Fury (two-hand) | Orc | 971.0 | Orc / Human 969.4 | Orc (971.0) | 970.1 | +0.9 | 970.2 (+0.1%) |
| 12 | Beast Mastery | Windshaper | 969.4 | Windshaper / Human 968.7 | Windshaper (969.4) | 969.3 | +0.1 | 955.2 (+1.5%) |
| 13 | Arcane | Orc | 964.8 | Orc / Human 964.8 | Human (964.8) | 964.8 | +0.0 | 882.8 (+9.3%) |
| 14 | Shadow | Human | 960.6 | Undead 952.5 / Human | Human (960.6) | 960.7 | -0.1 | 926.0 (+3.7%) |
| 15 | Survival | Orc | 934.9 | Orc / Human 934.9 | Human (934.9) | 935.4 | -0.5 | 926.1 (+1.0%) |
| 16 | Retribution | Human | 889.1 | Undead 885.6 / Human | Human (889.1) | 889.2 | -0.1 | 852.6 (+4.3%) |
| 17 | Balance | Tauren | 873.1 | Tauren / Night Elf 871.1 | Tauren (873.1) | 872.8 | +0.3 | 828.6 (+5.4%) |
| 18 | Enhancement | Orc | 847.6 | Orc / Dwarf 839.6 | Orc (847.6) | 848.1 | -0.5 | 826.0 (+2.6%) |
| 19 | Frost | High Order | 844.4 | Orc 837.6 / High Order | High Order (844.4) | 843.3 | +1.1 | 827.1 (+2.1%) |
| 20 | Elemental | Windshaper | 772.0 | Windshaper / Dwarf 766.5 | Windshaper (772.0) | 771.8 | +0.2 | 725.0 (+6.5%) |
| 21 | Smite | Undead | 765.8 | Undead / Gnome 744.1 | Undead (765.8) | 765.4 | +0.4 | 724.1 (+5.8%) |
| 22 | Feral | Tauren | 752.9 | Tauren / High Order 749.6 | Tauren (752.9) | 752.9 | +0.0 | 752.7 (+0.0%) |
| 23 | Rogue Combat Swords | Windshaper | 726.5 | Windshaper / High Order 726.4 | Windshaper (726.5) | 726.4 | +0.1 | 719.4 (+1.0%) |
| 24 | Rogue Combat Daggers | Windshaper | 725.5 | Windshaper / High Order 725.2 | Windshaper (725.5) | 725.9 | -0.4 | 714.8 (+1.5%) |
| 25 | Rogue Seal Fate Daggers | Windshaper | 687.2 | Windshaper / High Order 686.8 | Windshaper (687.2) | 687.1 | +0.1 | 683.1 (+0.6%) |
| 26 | Rogue Mutilate | Windshaper | 683.9 | Windshaper / High Order 683.5 | Windshaper (683.9) | 684.2 | -0.3 | 679.5 (+0.6%) |
| 27 | Rogue Seal Fate Swords | Windshaper | 677.8 | Windshaper / High Order 677.7 | Windshaper (677.8) | 678.1 | -0.3 | 672.8 (+0.7%) |
| 28 | Rogue Subtlety | Orc | 656.7 | Orc / High Order 655.6 | Orc (656.7) | 656.3 | +0.4 | 652.4 (+0.7%) |

**Update 22:30 (master 23d0b8f, results auditor pass 39):** the second shaman's fire slot now holds Flametongue Totem (user ruling, standards 25), so Enhancement goes from 848.1 to 886.4 and passes Balance and Frost, from 18th to 17th. The raid stays symmetric: every melee spec gets its best weapon totem, Windfury for the others and Flametongue for Enhancement, whose own Windfury Weapon turns off the totem's buff for it. FTT doesn't reach ranged attacks or casters, so no one else is affected. The +38 depends on Flametongue stacking with the Windfury imbue, which is still To Verify; the results auditor proposed it as a dashboard assumption row, which I support.

**Findings:**
- **The published report is current.** Every base build and variant is within 1.2 DPS of its published number at the report's race. The 12:20 melee gap and the 16:05 partial-resist gap are both closed.
- **The report's race is the best race for every build,** or within noise of it (Arcane and Survival: Human and Orc tie).
- **The partial-resist ruling moved the casters up 3.7 to 9.3%:** Arcane +9.3%, Fire +7.4%, Frostfire +7.1%, Elemental +6.5%, Smite +5.8%, Balance +5.4%, warlocks +5.0 to +5.3%, Ret +4.3%, Shadow +3.7%. Melee moved 0 to 1.5%.
  - Top over bottom is now 1.79× (was 1.71×).
  - Every caster is now above every rogue and Feral; the eight spell-casting specs above 1000 DPS are all mage or warlock.
  - This applies the user's ruling evenly, so it is a balance finding, not a fairness defect.
- Salvation (threat only) and Ret's own Concentration Aura change no other build.

</details>

<details><summary>Previous §1 (8f0db21, 12:20)</summary>

### 1 (superseded 18:40) Cross-spec table (master 8f0db21: the class ports of client 70425, weapon-free racials, raid hits on every DPS, Grace of Air, main-hand Windfury; full re-sweep 2026-10-16 12:20 UTC)

**Method change.** The sweep now runs the DPS report's own base requests (tools/dps_report/req/*.json) and changes only the race, at 5000 iterations, seed 1. My hand-kept talent strings had gone stale after the class ports. Checks at 20k: Fury 986.5 (published 987.9), Balance 828.2 (published 828.2). The weapon-racials-off column is retired with standards 16 (no racial depends on the weapon any more). All 19 Level 60 gear sets pass 1b and 5a.

| # | Spec | Best race | DPS | Best Horde / Alliance | Report race (DPS here) | Report's published | Report understated by |
|---|---|---|---|---|---|---|---|
| 1 | Demonology | Human | 1118.6 | Orc 1114.4 / Human | Human (1118.6) | 1118.3 | +0.3 |
| 2 | Lone Wolf (hunter) | Windshaper | 1076.1 | Windshaper / High Order 1074.7 | Windshaper (1076.1) | 1075.7 | +0.4 |
| 3 | Marksmanship | Windshaper | 1029.2 | Windshaper / High Order 1028.0 | Windshaper (1029.2) | 1029.6 | -0.4 |
| 4 | Affliction | Human | 1012.9 | Orc 1009.7 / Human | Human (1012.9) | 1013.3 | -0.4 |
| 5 | Frostfire | Human | 1011.4 | Orc 1006.5 / Human | Human (1011.4) | 1010.8 | +0.6 |
| 6 | Destruction | Human | 997.1 | Orc 994.6 / Human | Human (997.1) | 995.9 | +1.2 |
| 7 | Fire | Human | 993.8 | Orc 989.5 / Human | Human (993.8) | 993.2 | +0.6 |
| 8 | Fury (dual wield) | Orc | 986.0 | Orc / High Order 980.9 | Orc (986.0) | 987.9 | -1.9 |
| 9 | Arms | Orc | 976.1 | Orc / Human 974.3 | Orc (976.1) | 944.2 | +31.9 |
| 10 | Destruction Fire | Human | 970.9 | Orc 969.7 / Human | Human (970.9) | 970.2 | +0.7 |
| 11 | Fury (two-hand) | Orc | 970.2 | Orc / Human 968.6 | Orc (970.2) | 932.3 | +37.9 |
| 12 | Beast Mastery | Windshaper | 955.2 | Windshaper / Human 954.4 | Windshaper (955.2) | 955.1 | +0.1 |
| 13 | Survival | Orc | 926.1 | Orc / Human 925.8 | Human (925.8) | 904.6 | +21.2 |
| 14 | Shadow | Human | 926.0 | Undead 918.2 / Human | Human (926.0) | 928.6 | -2.6 |
| 15 | Arcane | Human | 882.8 | Orc 881.9 / Human | Human (882.8) | 884.9 | -2.1 |
| 16 | Retribution | Human | 852.6 | Undead 849.4 / Human | Human (852.6) | 828.9 | +23.7 |
| 17 | Balance | Tauren | 828.6 | Tauren / Night Elf 826.4 | Tauren (828.6) | 828.2 | +0.4 |
| 18 | Frost | High Order | 827.1 | Orc 820.1 / High Order | High Order (827.1) | 827.3 | -0.2 |
| 19 | Enhancement | Orc | 826.0 | Orc / Dwarf 817.7 | Orc (826.0) | 825.3 | +0.7 |
| 20 | Feral | Tauren | 752.7 | Tauren / High Order 749.4 | Tauren (752.7) | 713.7 | +39.0 |
| 21 | Elemental | Windshaper | 725.0 | Windshaper / Dwarf 719.9 | Windshaper (725.0) | 724.9 | +0.1 |
| 22 | Smite | Undead | 724.1 | Undead / Gnome 703.2 | Undead (724.1) | 724.6 | -0.5 |
| 23 | Rogue Combat Swords | Windshaper | 719.4 | Windshaper / High Order 719.4 | Orc (716.3) | 704.7 | +11.6 |
| 24 | Rogue Combat Daggers | Windshaper | 714.8 | Windshaper / High Order 714.5 | Undead (712.3) | 698.7 | +13.6 |
| 25 | Rogue Seal Fate Daggers | Windshaper | 683.1 | Windshaper / High Order 682.7 | Undead (681.7) | 665.5 | +16.2 |
| 26 | Rogue Mutilate | Windshaper | 679.5 | Windshaper / High Order 679.1 | Undead (679.0) | 669.9 | +9.1 |
| 27 | Rogue Seal Fate Swords | Windshaper | 672.8 | Windshaper / High Order 672.6 | Windshaper (672.8) | 666.5 | +6.3 |
| 28 | Rogue Subtlety | Orc | 652.4 | Orc / High Order 651.3 | Undead (651.5) | 634.3 | +17.2 |

| Variant | Best race | DPS | Report's published |
|---|---|---|---|
| druid__balance-wrath | Tauren | 784.8 | 784.4 (at Tauren 784.8) |
| paladin__level_60_shock | Human | 864.8 | 851.0 (at Human 864.8) |
| paladin__level_60_sub_holy | Human | 847.3 | 822.9 (at Human 847.3) |
| priest__shadow-holy | Human | 883.9 | 886.4 (at Human 883.9) |
| shaman__elemental-level60-mana-tide | Windshaper | 714.3 | 714.6 (at Windshaper 714.3) |
| shaman__enhancement-imp-gw | Orc | 820.1 | 818.4 (at Orc 820.1) |
| shaman__enhancement-mana-tide | Orc | 761.0 | 760.5 (at Orc 761.0) |
| shaman__enhancement-water-shield | Orc | 795.1 | 795.2 (at Orc 795.1) |

**Findings:**
- **The published numbers understate nine melee builds** against their current requests:
  - Feral +39.0, Fury 2H +37.9, Arms +31.9, Ret +23.7, Survival +21.2
  - rogues +6 to +17
  - Ret Shock +13.8 and Ret Sub Holy +24.4 (variants)
  
  This matches the results auditor's pass 34, which I reproduced independently: they predate Grace of Air in the melee raid and main-hand-only Windfury. The table above ranks the current numbers. The report's published ranking puts every one of these builds too low, for example Fury 2H 11th here against 13th in the report. A full report re-run is needed and has been requested.
- **Resolved 13:57 (rogue republish #97, master 9cc6436):** the rogue presets now use Windshaper (Subtlety Orc), the best race in this sweep, and their published numbers are current: Combat Daggers 722.8, Combat Swords 723.4, Mutilate 679.7, Seal Fate Daggers 683.0, Seal Fate Swords 673.8, Subtlety 652.0. The results auditor verified them at 20k. The original finding was: **The report's race is not the best race for five rogue builds:** Windshaper's 3% haste now leads, by 0.5 to 3.1 DPS. Combat Swords Orc 716.3 against Windshaper 719.4; Combat Daggers Undead +2.5; Seal Fate Daggers +1.4; Subtlety Undead against Orc +0.9; Mutilate +0.5. Survival's Human is 0.3 under Orc, which is noise. All are small, but the rogue worker should take the best race when it re-runs.
- **Human is now the best race for every warlock, mage (except Frost), Shadow and Ret,** from Ruthless's 2% crit on spells and attacks (client 70425 text, sourced). Orc is within 1 to 4 everywhere, so the Horde/Alliance gap stays small. Smite is the exception: Undead leads Gnome by 20.9.
- **Pushback talents resolved:** Nature's Focus (Balance) and Improved Channeling (Arcane) are modelled now. The shaman raid hits are real spells, as the warriors' are, so the Lightning Bolt pushback asymmetry is gone too.
- **Big moves from the class ports**, which are class-specific and owned by the workers:
  - Frost 949.1 to 827.1 (mage 70425 port)
  - Ret 977.2 to 852.6 (70425 paladin values)
  - Fury 1058.5 to 986.0 (off-hand Rage ×0.5 ruling)
- Top over bottom is 1.71×.

</details>

<details><summary>Previous §1 (8f718b3, 08:00)</summary>

### 1 (superseded 12:20) Cross-spec table (master 8f718b3: client 70425 racials, Moonkin Aura and Leader of the Pack; full re-sweep 2026-10-16 08:00 UTC)

Every class was rebuilt from master 8f718b3 and fully re-swept with the usual settings. All 19 Level 60 gear sets pass 1b and 5a. "Racials off" turns off only the weapon racials and shows the best race; "same" means that race doesn't change. "Before" is the e1d2db0 table (01:40).

| # | Spec | Best race | DPS | Best Horde / Alliance | Racials off | Before (e1d2db0) | Change |
|---|---|---|---|---|---|---|---|
| 1 | Demonology | Gnome | 1117.9 | Undead 1107.0 / Gnome | same | 1116.0 | +0.2% |
| 2 | Fury (dual wield) | Orc | 1058.5 | Orc / Human 1054.5 | Undead 1047.5 | 1065.7 | -0.7% |
| 3 | Marksmanship | Night Elf | 1020.7 | Windshaper 1012.5 / Night Elf | same | 1020.7 | +0.0% |
| 4 | Frostfire | Gnome | 1012.7 | Undead 1008.7 / Gnome | same | 1011.9 | +0.1% |
| 5 | Destruction | Gnome | 990.4 | Undead 984.0 / Gnome | same | 988.7 | +0.2% |
| 6 | Affliction | Gnome | 984.7 | Undead 975.1 / Gnome | same | 983.4 | +0.1% |
| 7 | Retribution | Undead | 977.2 | Undead / Human 967.2 | same | 981.5 | -0.4% |
| 8 | Destruction Fire | Gnome | 974.2 | Undead 969.2 / Gnome | same | 973.2 | +0.1% |
| 9 | Beast Mastery | Night Elf | 952.0 | Windshaper 945.5 / Night Elf | same | 952.0 | +0.0% |
| 10 | Frost | High Order | 949.0 | Undead 946.8 / High Order | same | 949.1 | -0.0% |
| 11 | Arms | Orc | 948.9 | Orc / Night Elf 942.1 | Undead 947.1 | 954.2 | -0.6% |
| 12 | Fury (two-hand) | Orc | 936.2 | Orc / Night Elf 923.6 | Undead 930.6 | 943.0 | -0.7% |
| 13 | Survival | Orc | 888.1 | Orc / Night Elf 881.8 | Night Elf 881.8 | 892.6 | -0.5% |
| 14 | Fire | Gnome | 886.3 | Undead 883.8 / Gnome | same | 889.6 | -0.4% |
| 15 | Shadow | Gnome | 852.7 | Undead 851.3 / Gnome | same | 855.0 | -0.3% |
| 16 | Arcane | Undead | 834.1 | Undead / Gnome 831.5 | same | 843.9 | -1.2% |
| 17 | Balance | Night Elf | 832.0 | Tauren 822.4 / Night Elf | same | 832.0 | +0.0% |
| 18 | Enhancement | Orc | 831.0 | Orc / Dwarf 816.0 | same | 834.6 | -0.4% |
| 19 | Feral | Night Elf | 717.2 | Windshaper 713.7 / Night Elf | same | 717.3 | -0.0% |
| 20 | Smite | Undead | 713.9 | Undead / Gnome 707.9 | same | 716.4 | -0.3% |
| 21 | Rogue Combat Swords | Orc | 704.7 | Orc / Gnome 698.0 | Undead 702.3 | 710.5 | -0.8% |
| 22 | Rogue Combat Daggers | Undead | 698.2 | Undead / Night Elf 693.1 | same | 708.9 | -1.5% |
| 23 | Elemental | Windshaper | 693.1 | Windshaper / Dwarf 687.7 | same | 694.8 | -0.2% |
| 24 | Rogue Mutilate | Undead | 670.0 | Undead / Gnome 667.0 | same | 680.8 | -1.6% |
| 25 | Rogue Seal Fate Daggers | Undead | 666.4 | Undead / Gnome 662.6 | same | 674.9 | -1.3% |
| 26 | Rogue Seal Fate Swords | Undead | 666.0 | Undead / Gnome 662.7 | same | 673.3 | -1.1% |
| 27 | Rogue Subtlety | Undead | 634.0 | Undead / Gnome 632.3 | same | 644.4 | -1.6% |

**What moved (client 70425's racial changes only, so every change is race-specific):**
- **Undead: Touch of the Grave** fires 20% / 30% a hit, but at most once every 25 sec (it was 5% / 10% with a 1 sec lockout). That's a large loss for fast hitters:
  - Fury Undead -18.2
  - rogues Undead -7 to -11
  - Arcane Undead -9.8
  - Ret -4.3
  - casters -1 to -6
- **Orc: Blood Fury** has a 3 min cooldown instead of 2, so it's used once in a 180 sec fight instead of twice: -3 to -7 for every Orc.
- **Gnome: Eureka!** lasts 8 sec with no charge limit, instead of 3 charges in 15 sec: +1 to +2.5 for most specs, slightly negative for the daggers rogues.
- **Moonkin Aura / Leader of the Pack** split back to spell crit / melee and ranged crit. No preset moved: every non-warlock preset has both, and the warlock demons don't take player raid buffs, so Demonology Human is unchanged to the decimal.
- **Best-race changes:**
  - Fury: Undead to Orc
  - Rogue Combat Swords: Undead to Orc
  - Frostfire, Fire, Shadow, Destruction Fire: Undead or Orc to Gnome
  - Frost: Undead to High Order (0.1 over Undead, which is noise)
  - Elemental: Orc to Windshaper
- **Rank changes:** Frost passes Arms for 10th, and Balance passes Enhancement for 17th.
- **Top over bottom is 1.76×** (was 1.73×). The rogues lost the most, because Undead was their best race and they hit fastest.
- Touch of the Grave is now a flat once-per-25-sec drain whatever the spec's hit rate, so Undead no longer favours fast hitters. That's a game change, not a fairness issue.

</details>

<details><summary>Previous §1 (e1d2db0, 01:40)</summary>

### 1 (superseded 08:00) Cross-spec table (master e1d2db0: pushback fix, Fury 2H Rage thresholds, shaman rotation pass 21; full re-sweep 2026-10-16 01:40 UTC)

Every class was rebuilt from master e1d2db0 and fully re-swept with the usual settings. All 19 Level 60 gear sets pass 1b and 5a. Most of the 40 commits are the Level 30 leveling mode, which doesn't touch the Level 60 presets. "Before" is the 0798c11 table (22:10).

| # | Spec | Best race | DPS | Best Horde / Alliance | Racials off | Before (0798c11) | Change |
|---|---|---|---|---|---|---|---|
| 1 | Demonology | Gnome | 1116.0 | Undead 1110.0 / Gnome | same | 1116.0 | +0.0% |
| 2 | Fury (dual wield) | Undead | 1065.7 | Undead / Human 1054.5 | same | 1065.5 | +0.0% |
| 3 | Marksmanship | Night Elf | 1020.7 | Orc 1015.5 / Night Elf | same | 1020.7 | +0.0% |
| 4 | Frostfire | Orc | 1011.9 | Orc / Gnome 1011.0 | same | 1011.9 | +0.0% |
| 5 | Destruction | Gnome | 988.7 | Orc 988.4 / Gnome | same | 988.7 | +0.0% |
| 6 | Affliction | Gnome | 983.4 | Orc 979.6 / Gnome | same | 983.4 | +0.0% |
| 7 | Retribution | Undead | 981.5 | Undead / Human 967.2 | same | 981.5 | +0.0% |
| 8 | Destruction Fire | Undead | 973.2 | Undead / Gnome 972.7 | same | 973.2 | +0.0% |
| 9 | Arms | Orc | 954.2 | Orc / Night Elf 942.1 | Undead 950.2 | 953.4 | +0.1% |
| 10 | Beast Mastery | Night Elf | 952.0 | Orc 948.6 / Night Elf | same | 952.0 | +0.0% |
| 11 | Frost | Undead | 949.1 | Undead / High Order 949.0 | same | 949.1 | +0.0% |
| 12 | Fury (two-hand) | Orc | 943.0 | Orc / Night Elf 923.6 | Undead 936.2 | 940.9 | +0.2% |
| 13 | Survival | Orc | 892.6 | Orc / Night Elf 881.8 | same | 892.6 | +0.0% |
| 14 | Fire | Undead | 889.6 | Undead / Gnome 885.2 | same | 889.6 | +0.0% |
| 15 | Shadow | Undead | 855.0 | Undead / Gnome 849.5 | same | 855.0 | +0.0% |
| 16 | Arcane | Undead | 843.9 | Undead / Gnome 833.0 | same | 843.9 | +0.0% |
| 17 | Enhancement | Orc | 834.6 | Orc / Dwarf 816.0 | same | 833.8 | +0.1% |
| 18 | Balance | Night Elf | 832.0 | Tauren 822.4 / Night Elf | same | 832.0 | +0.0% |
| 19 | Feral | Night Elf | 717.3 | Windshaper 713.7 / Night Elf | same | 717.3 | +0.0% |
| 20 | Smite | Undead | 716.4 | Undead / Gnome 707.4 | same | 716.4 | +0.0% |
| 21 | Rogue Combat Swords | Undead | 710.5 | Undead / Gnome 698.1 | same | 710.5 | +0.0% |
| 22 | Rogue Combat Daggers | Undead | 708.9 | Undead / Gnome 693.2 | same | 708.9 | +0.0% |
| 23 | Elemental | Orc | 694.8 | Orc / Dwarf 687.7 | same | 693.5 | +0.2% |
| 24 | Rogue Mutilate | Undead | 680.8 | Undead / Gnome 667.4 | same | 680.8 | +0.0% |
| 25 | Rogue Seal Fate Daggers | Undead | 674.9 | Undead / Gnome 662.8 | same | 674.9 | +0.0% |
| 26 | Rogue Seal Fate Swords | Undead | 673.3 | Undead / Gnome 662.0 | same | 673.3 | +0.0% |
| 27 | Rogue Subtlety | Undead | 644.4 | Undead / Night Elf 629.9 | same | 644.4 | +0.0% |

**What moved:**
- **Fury 2H +0.2%:** Bloodrage under 20 Rage and Heroic Strike from 85 (PR #48).
- **Ele +0.2% and Enh +0.1%:** shaman rotation pass 21, which pre-pulls Searing Totem, gates the shield and drops late totems.
- **Arms +0.1%:** pushback can no longer take Slam back past its start (9f8d7ec).
- Fury +0.0%.
- Every other spec is identical to the decimal, which confirms the core changes didn't leak into them.
- Ranks are unchanged.

Top over bottom is 1.73×.

**Raid damage hits (standards 24):** see the 0798c11 notes below. Slam pushback from the hits is correct per the client (SpellInterrupts 70338, InterruptFlags 15 on every Slam rank). The shaman hits deal no damage, so Lightning Bolt isn't pushed back. That's a small open asymmetry, under 0.5%, proposed to the orchestrator.

</details>

<details><summary>Previous §1 (0798c11, 22:10)</summary>

### 1 (superseded 01:40) Cross-spec table (master 0798c11: standards 24 raid damage hits; re-swept 2026-10-15 22:10 UTC)

Same settings as before: 180 sec, 5000 iterations, seed 1, every race, a racials-off column, the generic boss, Sunder Armor, standards 21 at the midpoint. Only the shamans and warriors were re-swept; every other build's code and request are unchanged since 5738729. "Before" is the 5738729 sweep (19:40).

| # | Spec | Best race | DPS | Best Horde / Alliance | Racials off | Before (5738729) | Change |
|---|---|---|---|---|---|---|---|
| 1 | Demonology | Gnome | 1116.0 | Undead 1110.0 / Gnome | same | 1116.0 | +0.0% |
| 2 | Fury (dual wield) | Undead | 1065.5 | Undead / Human 1054.6 | same | 1058.5 | +0.7% |
| 3 | Marksmanship | Night Elf | 1020.7 | Orc 1015.5 / Night Elf | same | 1020.7 | +0.0% |
| 4 | Frostfire | Orc | 1011.9 | Orc / Gnome 1011.0 | same | 1011.9 | +0.0% |
| 5 | Destruction | Gnome | 988.7 | Orc 988.4 / Gnome | same | 988.7 | +0.0% |
| 6 | Affliction | Gnome | 983.4 | Orc 979.6 / Gnome | same | 983.4 | +0.0% |
| 7 | Retribution | Undead | 981.5 | Undead / Human 967.2 | same | 981.5 | +0.0% |
| 8 | Destruction Fire | Undead | 973.2 | Undead / Gnome 972.7 | same | 973.2 | +0.0% |
| 9 | Arms | Orc | 953.4 | Orc / Night Elf 941.1 | Undead 949.4 | 950.8 | +0.3% |
| 10 | Beast Mastery | Night Elf | 952.0 | Orc 948.6 / Night Elf | same | 952.0 | +0.0% |
| 11 | Frost | Undead | 949.1 | Undead / High Order 949.0 | same | 949.1 | +0.0% |
| 12 | Fury (two-hand) | Orc | 940.9 | Orc / Night Elf 921.9 | Undead 934.6 | 925.7 | +1.6% |
| 13 | Survival | Orc | 892.6 | Orc / Night Elf 881.8 | same | 892.6 | +0.0% |
| 14 | Fire | Undead | 889.6 | Undead / Gnome 885.2 | same | 889.6 | +0.0% |
| 15 | Shadow | Undead | 855.0 | Undead / Gnome 849.5 | same | 855.0 | +0.0% |
| 16 | Arcane | Undead | 843.9 | Undead / Gnome 833.0 | same | 843.9 | +0.0% |
| 17 | Enhancement | Orc | 833.8 | Orc / Dwarf 815.4 | same | 825.9 | +1.0% |
| 18 | Balance | Night Elf | 832.0 | Tauren 822.4 / Night Elf | same | 832.0 | +0.0% |
| 19 | Feral | Night Elf | 717.3 | Windshaper 713.7 / Night Elf | same | 717.3 | +0.0% |
| 20 | Smite | Undead | 716.4 | Undead / Gnome 707.4 | same | 716.4 | +0.0% |
| 21 | Rogue Combat Swords | Undead | 710.5 | Undead / Gnome 698.1 | same | 710.5 | +0.0% |
| 22 | Rogue Combat Daggers | Undead | 708.9 | Undead / Gnome 693.2 | same | 708.9 | +0.0% |
| 23 | Elemental | Orc | 693.5 | Orc / Dwarf 686.4 | same | 691.2 | +0.3% |
| 24 | Rogue Mutilate | Undead | 680.8 | Undead / Gnome 667.4 | same | 680.8 | +0.0% |
| 25 | Rogue Seal Fate Daggers | Undead | 674.9 | Undead / Gnome 662.8 | same | 674.9 | +0.0% |
| 26 | Rogue Seal Fate Swords | Undead | 673.3 | Undead / Gnome 662.0 | same | 673.3 | +0.0% |
| 27 | Rogue Subtlety | Undead | 644.4 | Undead / Night Elf 629.9 | same | 644.4 | +0.0% |

**Standards 24 (raid damage hits).** Enhancement takes 2 raid hits a minute and Elemental 1, which keep Lightning Shield firing. Every DPS warrior takes 2 a minute at 1500 Fire damage each, through the normal damage-taken path: Rage, plus Forever's Enrage, which procs on any damage taken.
- Fury 2H gains the most (+1.6%), because Enrage uptime rises from about 3.5 to 23 sec.
- Fury +0.7%, Enhancement +1.0%, Arms +0.3%, Elemental +0.3%. These match the orchestrator's and the results auditor's numbers.
- **Rank changes:** Arms passes BM for 9th (a 1.4 DPS gap, at the edge of the noise) and Enhancement passes Balance for 17th.
- No other base preset has an effect that triggers on damage taken.
- **Arms gap explained (orchestrator, 22:00):** for Arms, real hits gain less than the same Rage added directly (+2.1 against +4.8 at 20k iterations). The cause is spell pushback on Slam. In the client (SpellInterrupts, build 70338), Slam ranks 1464, 8820, 11604 and 11605 have InterruptFlags 15, which includes the pushback bit, as Frostbolt, Shadow Bolt and Lightning Bolt do. So the pushback is correct. Since 6d7de7c, pushback can't take a cast back past its start, and Arms is at +3.1.
- **Open, small:** the shaman raid hits deal no damage (shields.go only fires the shield), so Elemental's Lightning Bolt is never pushed back, though the client allows it. This is under 0.5% at 1 hit a minute. I proposed that the shamans use the warriors' real spell hit.

Top over bottom is 1.73×.

</details>

<details><summary>Previous §1 (5738729, 19:40)</summary>

### 1 (superseded 22:10) Cross-spec table (master 5738729: standards 23 raid duties on top of 96c210d's rotation pass 19 and hunter ranged pass; re-swept 2026-10-15 19:40 UTC)

Built from master 96c210d for every class. Settings as before: 180 sec, 5000 iterations, seed 1, every race, a racials-off column, the generic boss, Sunder Armor, standards 21 at the midpoint. All 19 Level 60 gear sets pass 1b and 5a. "Before" is the b5b1f44 sweep (09:40). The numbers match the results auditor's pass 28.

| # | Spec | Best race | DPS | Best Horde / Alliance | Racials off | Before (96c210d) | Change |
|---|---|---|---|---|---|---|---|
| 1 | Demonology | Gnome | 1116.0 | Undead 1110.0 / Gnome | same | 1116.0 | +0.0% |
| 2 | Fury (dual wield) | Undead | 1058.5 | Undead / Human 1047.7 | same | 1061.7 | -0.3% |
| 3 | Marksmanship | Night Elf | 1020.7 | Orc 1015.5 / Night Elf | same | 1020.7 | +0.0% |
| 4 | Frostfire | Orc | 1011.9 | Orc / Gnome 1011.0 | same | 1011.9 | +0.0% |
| 5 | Destruction | Gnome | 988.7 | Orc 988.4 / Gnome | same | 988.7 | +0.0% |
| 6 | Affliction | Gnome | 983.4 | Orc 979.6 / Gnome | same | 983.4 | +0.0% |
| 7 | Retribution | Undead | 981.5 | Undead / Human 967.2 | same | 981.5 | +0.0% |
| 8 | Destruction Fire | Undead | 973.2 | Undead / Gnome 972.7 | same | 973.2 | +0.0% |
| 9 | Beast Mastery | Night Elf | 952.0 | Orc 948.6 / Night Elf | same | 952.0 | +0.0% |
| 10 | Arms | Orc | 950.8 | Orc / Night Elf 938.0 | Undead 947.0 | 952.0 | -0.1% |
| 11 | Frost | Undead | 949.1 | Undead / High Order 949.0 | same | 949.1 | +0.0% |
| 12 | Fury (two-hand) | Orc | 925.7 | Orc / Night Elf 906.4 | Undead 919.0 | 926.2 | -0.1% |
| 13 | Survival | Orc | 892.6 | Orc / Night Elf 881.8 | same | 892.6 | +0.0% |
| 14 | Fire | Undead | 889.6 | Undead / Gnome 885.2 | same | 889.6 | +0.0% |
| 15 | Shadow | Undead | 855.0 | Undead / Gnome 849.5 | same | 855.0 | +0.0% |
| 16 | Arcane | Undead | 843.9 | Undead / Gnome 833.0 | same | 843.9 | +0.0% |
| 17 | Balance | Night Elf | 832.0 | Tauren 822.4 / Night Elf | same | 832.0 | +0.0% |
| 18 | Enhancement | Orc | 825.9 | Orc / Dwarf 807.4 | same | 825.9 | +0.0% |
| 19 | Feral | Night Elf | 717.3 | Windshaper 713.7 / Night Elf | same | 717.3 | +0.0% |
| 20 | Smite | Undead | 716.4 | Undead / Gnome 707.4 | same | 716.4 | +0.0% |
| 21 | Rogue Combat Swords | Undead | 710.5 | Undead / Gnome 698.1 | same | 710.5 | +0.0% |
| 22 | Rogue Combat Daggers | Undead | 708.9 | Undead / Gnome 693.2 | same | 708.9 | +0.0% |
| 23 | Elemental | Orc | 691.2 | Orc / Dwarf 684.0 | same | 691.2 | +0.0% |
| 24 | Rogue Mutilate | Undead | 680.8 | Undead / Gnome 667.4 | same | 680.8 | +0.0% |
| 25 | Rogue Seal Fate Daggers | Undead | 674.9 | Undead / Gnome 662.8 | same | 674.9 | +0.0% |
| 26 | Rogue Seal Fate Swords | Undead | 673.3 | Undead / Gnome 662.0 | same | 673.3 | +0.0% |
| 27 | Rogue Subtlety | Undead | 644.4 | Undead / Night Elf 629.9 | same | 644.4 | +0.0% |

**Standards 23 (raid actions that cost a GCD, 19:40 re-sweep).** Base presets cast no raid duty; the raid's buffs and debuffs cover them, and separate duty presets carry the cost.
- Every warrior spends one Sunder Armor GCD at the pull: Fury -0.3%, Arms -0.1%, Fury 2H -0.1%.
- Every other base preset is unchanged.
- Melee raid buffs are consistent: Windfury and Strength of Earth for every melee build except Enhancement, which drops its own totems. Every build gets the full debuff set. Hunter's Mark is in the hunters' requests only, because it raises ranged AP.

**What moved at 13:20 (96c210d against b5b1f44):**
- **Frostfire +2.4%** (pass 19: Ice Lance ahead of Scorch, end-of-fight instants). Its best race is now Orc, 0.9 over Gnome, which is noise.
- **Arms +2.1%** (Rend scales with attack power, warrior assumption default).
- **BM -2.9%** (hunter assumption default: pet hit scales with speed). MM +0.1% and SV -0.4% after the ranged weapon pass, which is the standards 22 method on bows, guns and crossbows.
- **The other casters +0.3 to +0.8%** from the end-of-fight instants.

Top over bottom is 1.73×.

**Coverage of rotation pass 19 (the end-of-fight instants):** it changed Balance, Elemental, Enhancement, all four mages, all four warlocks, Smite and Fury 2H. It left Shadow, Ret, Feral, the rogues, Fury, Arms and the hunters untouched.
- For melee and energy users there is little to gain: no cast is lost at the pull's end.
- **Shadow** was tested in the rotation auditor's pass 19b. No end-of-fight instant gains 1 DPS or more (best +0.5, a Mind Blast time-left gate), so Shadow's +0.0% is real, not an omission.
- **The hunters** (Aimed / Sniper Shot past the end) are being tested now, at the orchestrator's request.

**Creature-type talents on the generic boss (user ruling 14:48, standards 19).** Hunter Improved Tracking stays on, because a hunter can track every boss type except Mechanical. That is worth +4.1% to MM and +4.0% to SV. Rogue Murder (Humanoid and Giant) and Ret's Demon and Undead bonuses stay off; those builds get them through their "vs <type>" presets. Measured by switching the boss type: rogues +4.00% vs Humanoid, MM/SV -4.08/-3.99% vs Mechanical, Ret +5.98% vs Demon. This is an inherent asymmetry by ruling (see §4), not an open item.

</details>

<details><summary>Previous §1 (b5b1f44, 09:40)</summary>

### 1 (superseded 13:20) Cross-spec table (master b5b1f44: Phase 1 weapon speeds, caster defaults; re-swept 2026-10-15 09:40 UTC)

Built from master b5b1f44 for every class. Settings as before: 180 sec, 5000 iterations, seed 1, every race, a racials-off column, the generic boss, Sunder Armor, standards 21 at the midpoint.
- **Weapons (standards 22, revised).** Each preset takes the best weapon type among Era Phase 1 BiS speeds. Fury 2H shares the Arms set again (3.7 s axe). Mutilate and Seal Fate Swords keep their own sets.
- **Caster defaults (2026-10-15).** The caster assumptions' expected values are now the sim defaults:
  - Ice Lance at 0.429 on every Fingers of Frost charge.
  - The mage staff imbue scrolls.
  - Lightning Bolt ×1.12.
- **Audit.** All 19 Level 60 gear sets pass 1b and 5a.
- **"Before"** is the 4dfaa63 sweep (07:40).

| # | Spec | Best race | DPS | Best Horde / Alliance | Racials off | Before (4dfaa63) | Change |
|---|---|---|---|---|---|---|---|
| 1 | Demonology | Gnome | 1111.7 | Undead 1105.7 / Gnome | same | 1111.7 | +0.0% |
| 2 | Fury (dual wield) | Undead | 1061.7 | Undead / Human 1051.6 | same | 1067.0 | -0.5% |
| 3 | Marksmanship | Night Elf | 1019.7 | Orc 1014.6 / Night Elf | same | 1019.7 | +0.0% |
| 4 | Frostfire | Undead | 988.2 | Undead / Gnome 987.7 | same | 904.2 | +9.3% |
| 5 | Destruction | Gnome | 985.2 | Orc 984.9 / Gnome | same | 985.2 | +0.0% |
| 6 | Retribution | Undead | 981.5 | Undead / Human 967.2 | same | 981.5 | +0.0% |
| 7 | Beast Mastery | Night Elf | 980.8 | Orc 975.8 / Night Elf | same | 980.8 | +0.0% |
| 8 | Affliction | Gnome | 979.5 | Orc 975.7 / Gnome | same | 979.5 | +0.0% |
| 9 | Destruction Fire | Undead | 970.2 | Undead / Gnome 969.7 | same | 970.2 | +0.0% |
| 10 | Frost | High Order | 942.2 | Undead 942.2 / High Order | same | 745.7 | +26.4% |
| 11 | Arms | Orc | 932.5 | Orc / Night Elf 920.9 | Undead 930.4 | 951.6 | -2.0% |
| 12 | Fury (two-hand) | Orc | 924.2 | Orc / Night Elf 905.5 | Undead 917.7 | 924.2 | +0.0% |
| 13 | Survival | Orc | 896.0 | Orc / Night Elf 886.0 | same | 900.0 | -0.4% |
| 14 | Fire | Undead | 884.9 | Undead / Gnome 880.9 | same | 874.0 | +1.2% |
| 15 | Shadow | Undead | 855.0 | Undead / Gnome 849.5 | same | 855.0 | +0.0% |
| 16 | Arcane | Undead | 836.9 | Undead / Gnome 826.0 | same | 830.6 | +0.8% |
| 17 | Balance | Night Elf | 829.1 | Tauren 819.6 / Night Elf | same | 827.4 | +0.2% |
| 18 | Enhancement | Orc | 823.8 | Orc / Dwarf 805.4 | same | 825.1 | -0.2% |
| 19 | Feral | Night Elf | 717.3 | Windshaper 713.7 / Night Elf | same | 717.3 | +0.0% |
| 20 | Smite | Undead | 713.4 | Undead / Gnome 704.9 | same | 706.7 | +0.9% |
| 21 | Rogue Combat Swords | Undead | 710.5 | Undead / Gnome 698.1 | same | 724.4 | -1.9% |
| 22 | Rogue Combat Daggers | Undead | 708.9 | Undead / Gnome 693.2 | same | 728.7 | -2.7% |
| 23 | Elemental | Orc | 687.7 | Orc / Dwarf 680.6 | same | 674.6 | +1.9% |
| 24 | Rogue Mutilate | Undead | 680.8 | Undead / Gnome 667.4 | same | 696.3 | -2.2% |
| 25 | Rogue Seal Fate Daggers | Undead | 674.9 | Undead / Gnome 662.8 | same | 695.7 | -3.0% |
| 26 | Rogue Seal Fate Swords | Undead | 673.3 | Undead / Gnome 662.0 | same | 678.6 | -0.8% |
| 27 | Rogue Subtlety | Undead | 644.4 | Undead / Night Elf 629.9 | same | 668.1 | -3.5% |

**What moved:**
- **Frost +26.4% and Frostfire +9.3%.** Ice Lance is now cast on every Fingers of Frost charge at a 0.429 coefficient, plus the staff scrolls. Frost goes from 18th to 10th, and Frostfire to 4th.
- **Smaller caster gains.** Fire +1.2% and Arcane +0.8% (scrolls), Elemental +1.9% (Lightning Bolt ×1.12), Smite +0.9%.
- **Melee lose some of the 4dfaa63 gain to the Phase 1 speed cap.**
  - Rogues -0.8 to -3.5%; the dagger rogues are back on Perdition's Blade and Core Hound Tooth.
  - Arms -2.0%, Fury -0.5%.
  - Rogues are now the lowest melee class and hold 6 of the bottom 8 places.

Top over bottom is 1.73× (Demonology 1112 over Subtlety 644).

**Weapon racials:** the Orc axe still decides Arms (worth 2.1 now; Undead 930.4 with racials off) and Fury 2H (worth 6.5; Undead 917.7). Survival is Orc either way.

**Standing gap from 07:40:** the ranged hunters' bows and guns were not searched under standards 22. Raised with the orchestrator.


</details>

<details><summary>Previous §1 (4dfaa63, 07:40)</summary>

### 1 (superseded 09:40) Cross-spec table (master 4dfaa63: standards 22 weapons by best type and speed, raid-buff ranks by level; re-swept 2026-10-15 07:40 UTC)

The presets now live on master, and the harness builds every class from master 4dfaa63. Settings as before: 180 sec, 5000 iterations, seed 1, every race, a racials-off column, the generic boss and Sunder Armor, and standards 21 at the midpoint.
- Three builds now carry their own gear sets with their own weapons: Fury 2H, Mutilate and Seal Fate Swords.
- All 20 Level 60 gear sets pass 1b and 5a. Standards 22 keeps every weapon's stats and DPS; only type, speed and spread change.
- "Before" is the Oct 14 table, with the warrior at 55979ee.

| # | Spec | Best race | DPS | Best Horde / Alliance | Racials off | Before (Oct 14) | Change |
|---|---|---|---|---|---|---|---|
| 1 | Demonology | Gnome | 1111.7 | Undead 1105.7 / Gnome | same | 1111.7 | +0.0% |
| 2 | Fury (dual wield) | Undead | 1067.0 | Undead / Human 1054.2 | same | 1038.3 | +2.8% |
| 3 | Marksmanship | Night Elf | 1019.7 | Orc 1014.6 / Night Elf | same | 1019.7 | +0.0% |
| 4 | Destruction | Gnome | 985.2 | Orc 984.9 / Gnome | same | 985.2 | +0.0% |
| 5 | Retribution | Undead | 981.5 | Undead / Human 967.2 | same | 981.1 | +0.0% |
| 6 | Beast Mastery | Night Elf | 980.8 | Orc 975.8 / Night Elf | same | 980.8 | +0.0% |
| 7 | Affliction | Gnome | 979.5 | Orc 975.7 / Gnome | same | 979.5 | +0.0% |
| 8 | Destruction Fire | Undead | 970.2 | Undead / Gnome 969.7 | same | 969.8 | +0.0% |
| 9 | Arms | Orc | 951.6 | Orc / Night Elf 939.6 | Undead 946.5 | 915.2 | +4.0% |
| 10 | Fury (two-hand) | Orc | 924.2 | Orc / Night Elf 905.5 | Undead 917.7 | 900.8 | +2.6% |
| 11 | Frostfire | Undead | 904.2 | Undead / High Order 902.4 | same | 903.9 | +0.0% |
| 12 | Survival | Orc | 900.0 | Orc / Night Elf 891.0 | same | 859.0 | +4.8% |
| 13 | Fire | Undead | 874.0 | Undead / Gnome 870.0 | same | 873.6 | +0.0% |
| 14 | Shadow | Undead | 855.0 | Undead / Gnome 849.5 | same | 854.6 | +0.0% |
| 15 | Arcane | Undead | 830.6 | Undead / Gnome 819.8 | same | 830.1 | +0.1% |
| 16 | Balance | Night Elf | 827.4 | Tauren 817.9 / Night Elf | same | 827.4 | +0.0% |
| 17 | Enhancement | Orc | 825.1 | Orc / Dwarf 805.8 | same | 813.2 | +1.5% |
| 18 | Frost | High Order | 745.7 | Undead 744.4 / High Order | same | 745.7 | +0.0% |
| 19 | Rogue Combat Daggers | Undead | 728.7 | Undead / Gnome 713.5 | same | 708.4 | +2.9% |
| 20 | Rogue Combat Swords | Undead | 724.4 | Undead / Human 716.0 | same | 679.5 | +6.6% |
| 21 | Feral | Night Elf | 717.3 | Windshaper 713.7 / Night Elf | same | 717.3 | +0.0% |
| 22 | Smite | Undead | 706.7 | Undead / Gnome 699.3 | same | 706.4 | +0.0% |
| 23 | Rogue Mutilate | Undead | 696.3 | Undead / Gnome 682.2 | same | 669.8 | +4.0% |
| 24 | Rogue Seal Fate Daggers | Undead | 695.7 | Undead / Gnome 683.5 | same | 674.5 | +3.1% |
| 25 | Rogue Seal Fate Swords | Undead | 678.6 | Undead / Gnome 666.2 | same | 644.3 | +5.3% |
| 26 | Elemental | Orc | 674.6 | Orc / Dwarf 667.4 | same | 674.6 | +0.0% |
| 27 | Rogue Subtlety | Undead | 668.1 | Undead / Gnome 653.3 | same | 643.9 | +3.8% |

**What moved (standards 22, every melee build on the weapon type and speed it sims best with):**

| Build | Change |
|---|---|
| Rogue Combat Swords (2.9 s axe + 1.5 s sword) | +6.6% |
| Rogue Seal Fate Swords | +5.3% |
| Survival (Orc axe) | +4.8% |
| Arms (4.0 s axe) | +4.0% |
| Rogue Mutilate | +4.0% |
| Rogue Subtlety | +3.8% |
| Rogue Seal Fate Daggers | +3.1% |
| Rogue Combat Daggers | +2.9% |
| Fury (2.9 s axe + 1.5 s sword) | +2.8% |
| Fury 2H (3.7 s axe) | +2.6% |
| Enhancement | +1.5% |

Casters, ranged hunters, Feral and Ret move under 0.1%; the raid-buff ranks by level change almost nothing. Top over bottom narrowed to 1.66× (Demonology 1112 over Subtlety 668), from 1.73×.

**Weapon racials (fairness P6, the racials-off column):**
- The Orc axe now decides Arms (Orc 951.6, or Undead 946.5 with racials off, worth 5.1) and Fury 2H (Orc 924.2, or Undead 917.7, worth 6.5).
- Survival is Orc either way.
- Everything else is unchanged.

**Open fairness gap (sent to the orchestrator):** standards 22 searched melee weapons only ("ranged weapon types and speeds were not part of this pass"). Every melee build gained 2.6 to 6.6% from its best weapon type and speed. The ranged hunters (BM, MM) still carry their Era Phase 1 bow or gun speed, and their ranged attacks scale with weapon speed the same way (Aimed Shot and Multi-Shot are per hit; auto-shots scale with swing damage). Until the ranged pass runs, BM and MM are the only weapon-scaling builds not on their best weapon.


</details>

<details><summary>Previous §1 (Oct 13-14, class branches)</summary>

### 1 (superseded 2026-10-15) Cross-spec table (standards 21 normalised Rage at the midpoint s = 0.5, master merges; re-swept 2026-10-13 20:05 UTC, warrior 55979ee at 06:40 on 2026-10-14, rotation audit 14)

Settings as before: 180 sec, 5000 iterations, seed 1, every race, a racials-off column, the generic boss and Sunder Armor. The heads are warrior cb78cf9, paladin e62dc38, hunter 5a9a22f, rogue 353fb47, priest 3b0c87f, shaman 8f15071, mage 00272b3, warlock bbbad89, druid cbfb9ae, every one rebuilt. Every set passes 1b and 5a. "Before" is the 18:45 sweep.

| # | Spec | Best race | DPS | Best Horde / Alliance | Racials off | Before (18:45, Classic Rage) | Change |
|---|---|---|---|---|---|---|---|
| 1 | Demonology | Gnome | 1111.7 | Undead 1105.2 / Gnome | same | 1111.7 | +0.0% |
| 2 | Fury (dual wield) | Undead | 1038.3 | Undead / Human 1031.0 | same | 1052.9 | -1.4% |
| 3 | Marksmanship | Night Elf | 1019.7 | Orc 1014.6 / Night Elf | same | 1019.7 | +0.0% |
| 4 | Destruction | Gnome | 985.2 | Orc 984.9 / Gnome | same | 985.2 | +0.0% |
| 5 | Retribution | Undead | 981.1 | Undead / Human 967.2 | same | 981.1 | +0.0% |
| 6 | Beast Mastery | Night Elf | 980.8 | Orc 975.8 / Night Elf | same | 980.8 | +0.0% |
| 7 | Affliction | Gnome | 979.5 | Orc 975.7 / Gnome | same | 979.5 | +0.0% |
| 8 | Destruction Fire | Undead | 969.8 | Undead / Gnome 969.7 | same | 969.8 | +0.0% |
| 9 | Arms | Undead | 915.2 | Undead / Human 912.3 | same | 922.4 | -0.8% |
| 10 | Frostfire | Undead | 903.9 | Undead / High Order 902.4 | same | 903.9 | +0.0% |
| 11 | Fury (two-hand) | Undead | 900.8 | Undead / Human 898.7 | same | 919.3 | -2.0% |
| 12 | Fire | Undead | 873.6 | Undead / Gnome 870.0 | same | 873.6 | +0.0% |
| 13 | Survival | Human | 859.0 | Orc 853.0 / Human | Orc 853.0 | 859.0 | +0.0% |
| 14 | Shadow | Undead | 854.6 | Undead / Gnome 849.5 | same | 854.6 | +0.0% |
| 15 | Arcane | Undead | 830.1 | Undead / Gnome 819.8 | same | 830.1 | +0.0% |
| 16 | Balance | Night Elf | 827.4 | Tauren 817.9 / Night Elf | same | 827.4 | +0.0% |
| 17 | Enhancement | Orc | 813.2 | Orc / Dwarf 794.3 | same | 813.2 | +0.0% |
| 18 | Frost | High Order | 745.7 | Undead 744.1 / High Order | same | 745.7 | +0.0% |
| 19 | Feral | Night Elf | 717.3 | Windshaper 713.7 / Night Elf | same | 717.3 | +0.0% |
| 20 | Rogue Combat Daggers | Undead | 708.4 | Undead / Gnome 693.2 | same | 708.4 | +0.0% |
| 21 | Smite | Undead | 706.4 | Undead / Gnome 699.3 | same | 706.4 | +0.0% |
| 22 | Rogue Combat Swords | Undead | 679.5 | Undead / Human 674.4 | same | 679.5 | +0.0% |
| 23 | Elemental | Orc | 674.6 | Orc / Dwarf 667.4 | same | 674.6 | +0.0% |
| 24 | Rogue Seal Fate Daggers | Undead | 674.5 | Undead / Gnome 662.8 | same | 674.5 | +0.0% |
| 25 | Rogue Mutilate | Undead | 669.8 | Undead / Gnome 655.3 | same | 669.8 | +0.0% |
| 26 | Rogue Seal Fate Swords | Undead | 644.3 | Undead / Night Elf 635.9 | same | 644.3 | +0.0% |
| 27 | Rogue Subtlety | Undead | 643.9 | Undead / Night Elf 629.9 | same | 643.9 | +0.0% |

**What moved:**
- **Only the warriors.** At standards 21's midpoint (s = 0.5, k × 1.5 at level 60, the presets' default since 38b94b4): Fury -1.4% (1053 → 1038, still #2), Arms -0.8% (922 → 915), Fury 2H -2.0% (919 → 901, 14 below Arms). That includes the rotation re-search under the new Rage model (55979ee, +1 / +6 / +11).
- **Every other build is unchanged.** The master merges (item DB update, UI) don't touch the presets.

Top over bottom is still 1.73× (Demonology 1112 over Subtlety 644).

**The warrior rows are the least settled in the table.** k comes from beta testers' level 30 measurements, and no level 60 figure exists (see §3). The results auditor's sensitivity, at 20k with the current rotations, so lower bounds:

| Build | k as ruled | k × 1.5 | k × 2.07 (Classic's level 60 income) |
|---|---|---|---|
| Fury | 950.6 | 1030.4 | 1070.5 |
| Fury 2H | 835.0 | 891.2 | 927.8 |
| Arms | 861.4 | 908.8 | 937.8 |

The worker's settings: s = 0 (Low) is k as measured, s = 0.5 (Expected, shipped) is ×1.5, and s = 1 (High, about ×2) gives 1076.1 / 924.2 / 935.0. Fury's rank runs from 8th (Low) to 2nd (Expected and High).


</details>

<details><summary>Previous §1 (18:45, shared consumes merge)</summary>

### 1 (superseded 20:05) Cross-spec table (shared consumes merge; re-swept 2026-10-13 18:45 UTC)

Settings as before: 180 sec, 5000 iterations, seed 1, every race, a racials-off column, the generic boss and Sunder Armor. The heads are warrior aa11a4f, paladin d24d523, hunter 4283a29, rogue 1e012bb, priest 81d751f, shaman 8529c90, mage fd1ba1f, warlock bfb8961, druid 43cf0dd, every one rebuilt. Every set passes 1b and 5a. "Before" is the 17:15 sweep.

| # | Spec | Best race | DPS | Best Horde / Alliance | Racials off | Before (17:15) | Change |
|---|---|---|---|---|---|---|---|
| 1 | Demonology | Gnome | 1111.7 | Undead 1105.2 / Gnome | same | 1111.7 | +0.0% |
| 2 | Fury (dual wield) | Undead | 1052.9 | Undead / Human 1050.4 | same | 1055.3 | -0.2% |
| 3 | Marksmanship | Night Elf | 1019.7 | Orc 1014.6 / Night Elf | same | 1007.3 | +1.2% |
| 4 | Destruction | Gnome | 985.2 | Orc 984.9 / Gnome | same | 985.2 | +0.0% |
| 5 | Retribution | Undead | 981.1 | Undead / Human 967.2 | same | 980.9 | +0.0% |
| 6 | Beast Mastery | Night Elf | 980.8 | Orc 975.8 / Night Elf | same | 970.2 | +1.1% |
| 7 | Affliction | Gnome | 979.5 | Orc 975.7 / Gnome | same | 979.5 | +0.0% |
| 8 | Destruction Fire | Undead | 969.8 | Undead / Gnome 969.7 | same | 969.8 | +0.0% |
| 9 | Arms | Undead | 922.4 | Undead / Human 921.8 | same | 922.9 | -0.1% |
| 10 | Fury (two-hand) | Undead | 919.3 | Undead / Human 917.0 | same | 918.0 | +0.1% |
| 11 | Frostfire | Undead | 903.9 | Undead / High Order 902.4 | same | 903.9 | +0.0% |
| 12 | Fire | Undead | 873.6 | Undead / Gnome 870.0 | same | 873.6 | +0.0% |
| 13 | Survival | Human | 859.0 | Orc 853.0 / Human | Orc 853.0 | 858.4 | +0.1% |
| 14 | Shadow | Undead | 854.6 | Undead / Gnome 849.5 | same | 854.6 | +0.0% |
| 15 | Arcane | Undead | 830.1 | Undead / Gnome 819.8 | same | 830.1 | +0.0% |
| 16 | Balance | Night Elf | 827.4 | Tauren 817.9 / Night Elf | same | 827.4 | +0.0% |
| 17 | Enhancement | Orc | 813.2 | Orc / Dwarf 794.3 | same | 814.1 | -0.1% |
| 18 | Frost | High Order | 745.7 | Undead 744.1 / High Order | same | 745.7 | +0.0% |
| 19 | Feral | Night Elf | 717.3 | Windshaper 713.7 / Night Elf | same | 709.7 | +1.1% |
| 20 | Rogue Combat Daggers | Undead | 708.4 | Undead / Gnome 693.2 | same | 708.2 | +0.0% |
| 21 | Smite | Undead | 706.4 | Undead / Gnome 699.3 | same | 706.4 | +0.0% |
| 22 | Rogue Combat Swords | Undead | 679.5 | Undead / Human 674.4 | same | 679.2 | +0.0% |
| 23 | Elemental | Orc | 674.6 | Orc / Dwarf 667.4 | same | 674.6 | +0.0% |
| 24 | Rogue Seal Fate Daggers | Undead | 674.5 | Undead / Gnome 662.8 | same | 674.1 | +0.1% |
| 25 | Rogue Mutilate | Undead | 669.8 | Undead / Gnome 655.3 | same | 669.5 | +0.0% |
| 26 | Rogue Seal Fate Swords | Undead | 644.3 | Undead / Night Elf 635.9 | same | 644.2 | +0.0% |
| 27 | Rogue Subtlety | Undead | 643.9 | Undead / Night Elf 629.9 | same | 643.6 | +0.0% |

**What moved:**
- **Hunters +1.1 to +1.2%:** Trueshot Aura and Hunter's Mark now use the strongest learned rank (8a).
- **Feral +1.1%:** Windfury Totem in place of Grace of Air, and a Dense Weightstone.
- **Everything else is within ±0.2%.** Forever's oil and Dragonbreath Chili proc damage moved almost nothing.

Top over bottom is still 1.73×.

**Cross-class checks this round, all consistent:**
- **Windfury Totem** (totemWeaponBuff) goes to every melee build in a shaman group: warriors, Ret, rogues, Feral and Survival. Ranged hunters get Grace of Air, and Enh drops its own.
- **Consumables:**
  - Every melee build runs Dragonbreath Chili.
  - Casters run Wizard Oil.
  - Ret and Enh run Forever's Shadow Oil.
  - Physical builds run sharpening stones or a weightstone.
- **New enchants:** Forever's Bracer Superior Agility (+9 Agi) and 2H Strength (+25 Str) are in the DB but in no preset, because their launch availability is unconfirmed (c613ab1). That holds the same for every class. If they're confirmed, rogues and hunters should move to Superior Agility. They are on Superior Strength (+9) and Bracer Agility (+5) today.


</details>

<details><summary>Previous §1 (17:15, class-changes round)</summary>

### 1 (superseded 18:45) Cross-spec table (Forever class-changes round; re-swept 2026-10-13 17:15 UTC)

Settings as before: 180 sec, 5000 iterations, seed 1, every race, plus a racials-off column. The boss is the generic level 63 boss (standards 19), with Sunder Armor (standards 18). The heads are warrior 41e1492, paladin 57c04a8, hunter 302fe1f, rogue eb66a70, priest 333cbeb, shaman 651dcb6, mage aa4e5c4, warlock 55f3d3f, druid 72f3927, every one rebuilt. Every set still passes 1b and 5a. "Before" is the 14:50 sweep.

| # | Spec | Best race | DPS | Best Horde / Alliance | Racials off | Before (14:50) | Change |
|---|---|---|---|---|---|---|---|
| 1 | Demonology | Gnome | 1111.7 | Undead 1105.2 / Gnome | same | 1111.7 | +0.0% |
| 2 | Fury (dual wield) | Undead | 1055.3 | Undead / Human 1049.0 | same | 1023.6 | +3.1% |
| 3 | Marksmanship | Night Elf | 1007.3 | Orc 1002.3 / Night Elf | same | 1006.9 | +0.0% |
| 4 | Destruction | Gnome | 985.2 | Orc 984.9 / Gnome | same | 985.2 | +0.0% |
| 5 | Retribution | Undead | 980.9 | Undead / Human 966.0 | same | 970.8 | +1.0% |
| 6 | Affliction | Gnome | 979.5 | Orc 975.7 / Gnome | same | 979.5 | +0.0% |
| 7 | Beast Mastery | Night Elf | 970.2 | Orc 965.2 / Night Elf | same | 969.5 | +0.1% |
| 8 | Destruction Fire | Undead | 969.8 | Undead / Gnome 969.7 | same | 969.8 | +0.0% |
| 9 | Arms | Undead | 922.9 | Undead / Human 920.7 | same | 890.1 | +3.7% |
| 10 | Fury (two-hand) | Human | 918.0 | Undead 918.0 / Human | Undead 918.0 | 886.8 | +3.5% |
| 11 | Frostfire | Undead | 903.9 | Undead / High Order 902.4 | same | 903.9 | +0.0% |
| 12 | Fire | Undead | 873.6 | Undead / Gnome 870.0 | same | 873.6 | +0.0% |
| 13 | Survival | Human | 858.4 | Orc 851.7 / Human | Night Elf 851.7 | 857.9 | +0.1% |
| 14 | Shadow | Undead | 854.6 | Undead / Gnome 849.5 | same | 853.9 | +0.1% |
| 15 | Arcane | Undead | 830.1 | Undead / Gnome 819.8 | same | 830.1 | +0.0% |
| 16 | Balance | Night Elf | 827.4 | Tauren 817.9 / Night Elf | same | 826.0 | +0.2% |
| 17 | Enhancement | Orc | 814.1 | Orc / Dwarf 795.5 | same | 802.3 | +1.5% |
| 18 | Frost | High Order | 745.7 | Undead 744.1 / High Order | same | 737.5 | +1.1% |
| 19 | Feral | Night Elf | 709.7 | Windshaper 707.1 / Night Elf | same | 688.5 | +3.1% |
| 20 | Rogue Combat Daggers | Undead | 708.2 | Undead / Night Elf 693.0 | same | 686.8 | +3.1% |
| 21 | Smite | Undead | 706.4 | Undead / Gnome 699.3 | same | 676.9 | +4.4% |
| 22 | Rogue Combat Swords | Undead | 679.2 | Undead / Human 674.7 | same | 664.9 | +2.2% |
| 23 | Elemental | Orc | 674.6 | Orc / Dwarf 667.4 | same | 674.6 | +0.0% |
| 24 | Rogue Seal Fate Daggers | Undead | 674.1 | Undead / Gnome 662.0 | same | 657.0 | +2.6% |
| 25 | Rogue Mutilate | Undead | 669.5 | Undead / Gnome 655.9 | same | 654.4 | +2.3% |
| 26 | Rogue Seal Fate Swords | Undead | 644.2 | Undead / Gnome 636.0 | same | 631.6 | +2.0% |
| 27 | Rogue Subtlety | Undead | 643.6 | Undead / Gnome 629.4 | same | 627.7 | +2.5% |

**What moved, all modelling or preset changes in the class branches:**
- **Warriors +3.1 to +3.7%:** Deep Wounds now rolls and no longer scales with AP.
- **Feral +3.1%:** Tiger's Fury removed, under Forever's shapeshift rules.
- **Rogues +2.0 to +3.1%:** generic-boss talents (Lethality in place of Murder).
- **Enh +1.5%:** Elixir of Cunning + Elixir of Ferocity, and Rage of the Farseer held for the trinket.
- **Ret +1.0%:** Elixir of Cunning.
- **Frost +1.1%.**
- **Smite +4.4%:** see the harness note below.

**Spread:** top over bottom is 1.73× (Demonology 1112 over Subtlety 644). It was 1.77×.

**Consumables audit for this round:**
- **Elixir of Cunning** (+25 Agi +25 Int, agility slot) and **Elixir of Ferocity** (+18 Str +18 Agi, strength slot) are Forever elixirs, on every class branch.
  - Every physical and hybrid build runs Ferocity.
  - Ret and Enh run Cunning in place of Mongoose. That keeps them at zero or one crit elixir, which item 10 allows.
  - The warriors, rogues, hunters and Feral keep Mongoose. That is their single crit elixir, and it sims ahead for them.
- **Elixir of Greater Firepower** is Forever's Elixir of Holy Power (+40 Holy). Ret and Smite use it, and the fire casters correctly use the plain Elixir of Firepower.

**Harness note:** until this sweep my harness gave Smite the Shadow consumes (mksettings has no Smite consumes). The Smite preset ships ConsumesSmite: Major Mana Potion, the Holy Power elixir, Greater Mageblood and Greater Spirit. Earlier Smite rows were about 2 to 4% low. With the fix, Smite matches the priest's published 706.5.

**Races:** Fury 2H is a tie between Human and Undead (918.0 each). Frost is High Order by 1.6.


</details>

<details><summary>Previous §1 (14:50, generic boss)</summary>

### 1 (superseded 17:15) Cross-spec table (standards 18 Sunder Armor + 19 generic boss; re-swept 2026-10-13 14:50 UTC)

Settings as before: 180 sec, 5000 iterations, seed 1, every race, plus a racials-off column. The boss is a level 63 creature of type Unknown, with Sunder Armor in place of Expose Armor. The heads are warrior 9d3bc19, paladin bdcd086, hunter 0547d52, rogue 06b242f, priest 5000439, shaman 30c25c7, mage fcd1d79, warlock 02fbb87, druid 7600a33, every one rebuilt. The audit is unchanged: every set still passes 1b and 5a. "Before" is the 10:30 bundled-round sweep (Humanoid boss, Expose Armor), with Enh from its 12:25 re-sweep.

| # | Spec | Best race | DPS | Best Horde / Alliance | Racials off | Before (Humanoid, Expose) | Change |
|---|---|---|---|---|---|---|---|
| 1 | Demonology | Gnome | 1111.7 | Undead 1105.2 / Gnome | same | 1110.3 | +0.1% |
| 2 | Fury (dual wield) | Undead | 1023.6 | Undead / Human 1016.0 | same | 1020.2 | +0.3% |
| 3 | Marksmanship | Night Elf | 1006.9 | Orc 1001.9 / Night Elf | same | 1006.9 | +0.0% |
| 4 | Destruction | Gnome | 985.2 | Orc 984.9 / Gnome | same | 984.1 | +0.1% |
| 5 | Affliction | Gnome | 979.5 | Orc 975.7 / Gnome | same | 978.4 | +0.1% |
| 6 | Retribution | Undead | 970.8 | Undead / Human 956.2 | same | 967.3 | +0.4% |
| 7 | Destruction Fire | Undead | 969.8 | Undead / Gnome 969.7 | same | 968.6 | +0.1% |
| 8 | Beast Mastery | Night Elf | 969.5 | Orc 964.5 / Night Elf | same | 969.5 | +0.0% |
| 9 | Frostfire | Undead | 903.9 | Undead / High Order 902.4 | same | 900.3 | +0.4% |
| 10 | Arms | Undead | 890.1 | Undead / Human 885.3 | same | 890.1 | +0.0% |
| 11 | Fury (two-hand) | Undead | 886.8 | Undead / Human 882.7 | same | 886.8 | +0.0% |
| 12 | Fire | Undead | 873.6 | Undead / Gnome 870.0 | same | 872.1 | +0.2% |
| 13 | Survival | Human | 857.9 | Orc 851.3 / Human | Night Elf 851.3 | 857.9 | +0.0% |
| 14 | Shadow | Undead | 853.9 | Undead / Gnome 848.8 | same | 853.9 | +0.0% |
| 15 | Arcane | Undead | 830.1 | Undead / Gnome 819.8 | same | 830.1 | +0.0% |
| 16 | Balance | Night Elf | 826.0 | Tauren 817.6 / Night Elf | same | 824.8 | +0.1% |
| 17 | Enhancement | Orc | 802.3 | Orc / Dwarf 783.9 | same | 802.3 | +0.0% |
| 18 | Frost | High Order | 737.5 | Undead 736.4 / High Order | same | 737.5 | +0.0% |
| 19 | Feral | Night Elf | 688.5 | Windshaper 686.7 / Night Elf | same | 688.5 | +0.0% |
| 20 | Rogue Combat Daggers | Undead | 686.8 | Undead / Night Elf 671.8 | same | 714.3 | -3.8% |
| 21 | Smite | Undead | 676.9 | Undead / Gnome 671.1 | same | 676.9 | +0.0% |
| 22 | Elemental | Orc | 674.6 | Orc / Dwarf 667.4 | same | 674.6 | +0.0% |
| 23 | Rogue Combat Swords | Undead | 664.9 | Undead / Human 660.4 | same | 691.5 | -3.8% |
| 24 | Rogue Seal Fate Daggers | Undead | 657.0 | Undead / Gnome 645.0 | same | 683.3 | -3.8% |
| 25 | Rogue Mutilate | Undead | 654.4 | Undead / Gnome 639.3 | same | 680.6 | -3.8% |
| 26 | Rogue Seal Fate Swords | Undead | 631.6 | Undead / Gnome 623.3 | same | 656.8 | -3.8% |
| 27 | Rogue Subtlety | Undead | 627.7 | Undead / Gnome 614.2 | same | 652.8 | -3.8% |

**Readings:**
- **Rogues are the only real movers, -3.8% each.** Murder (+4% against Humanoid, Giant, Beast and Dragonkin) is dead on the generic boss. Every rogue build now sits in the bottom 9 of 27, with Combat Daggers (686.8) just under Feral (688.5).
- **Everything else moves -0.0 to +0.4%.** Sunder and Expose remove the same 2250 armor.
- **Spread:** top over bottom is 1.77× (Demonology 1112 over Subtlety 628). It was 1.70×.


</details>

<details><summary>Previous §1 (bundled round, Humanoid boss)</summary>

### 1 (superseded) Cross-spec table (bundled round, standards 1b + 5a + 5b; re-swept 2026-10-13 10:30 UTC)

Settings: 180 sec, 5000 iterations, seed 1, standard error about 0.5 to 1. Each spec was swept over every race its class can play in Forever (Skyborne included; Windshaper is not a mage). The racials-off column is the best race and DPS with the weapon-type racials (Human sword, Orc axe, Dwarf mace) switched off. The heads are warrior 7348a81, paladin 6bf522f, hunter 23a266f, rogue d880922, priest 10bae4e, shaman 148542d, mage 4230073, warlock 1750d98, druid 2444b9f, every one rebuilt. The "Before" column is the 09:00 sweep on the previous standards (5a + 1a; Ret, Enh and the hunters on their original sets).

**What fairness means now** (user ruling for 1b: predict Forever Phase 1 BiS as accurately as possible). Set totals differ by archetype on purpose, as real epics do:
- Casters and hunters sit above physical sets, and hybrids at physical × 1.15.
- Per-spec Stamina comes from each spec's SoD BiS.
- Every spec gets two synthetic trinkets.
A set is fair when it follows 1b and 5a for its archetype.

**Audit:**
- Every set passes 5a and 1b: per-piece linear totals, the 1.7-norm shape check, weapons, the trinket stat totals of 45.5 to 46.3 (against 45.9 ±1%), and the on-use trinket sizes (140 SP, 335 AP, 415 RAP, 165 Str, 20 s per 2 min).
- Survival dual-wields one-handers at 0.42 × L(71) = 34.4, the hunter one-hand rate added to 1b in a04b43a.

| # | Spec | Best race | DPS | Best Horde / Alliance | Racials off | Before (09:00) | Change |
|---|---|---|---|---|---|---|---|
| 1 | Demonology | Gnome | 1110.3 | Undead 1103.8 / Gnome | same | 1053.7 (Gnome) | +5.4% |
| 2 | Fury (dual wield) | Undead | 1020.2 | Undead / Human 1012.2 | same | 1006.3 (Undead) | +1.4% |
| 3 | Marksmanship | Night Elf | 1006.9 | Orc 1001.9 / Night Elf | same | 911.9 (Night Elf) | +10.4% |
| 4 | Destruction | Gnome | 984.1 | Orc 983.9 / Gnome | same | 949.0 (Undead) | +3.7% |
| 5 | Affliction | Gnome | 978.4 | Orc 974.6 / Gnome | same | 941.2 (Gnome) | +4.0% |
| 6 | Beast Mastery | Night Elf | 969.5 | Orc 964.5 / Night Elf | same | 881.1 (Night Elf) | +10.0% |
| 7 | Destruction Fire | Undead | 968.6 | Undead / Gnome 968.5 | same | 935.7 (Undead) | +3.5% |
| 8 | Retribution | Undead | 967.3 | Undead / Human 951.5 | same | 961.9 (Undead) | +0.6% |
| 9 | Frostfire | Undead | 900.3 | Undead / High Order 899.6 | same | 859.3 (Undead) | +4.8% |
| 10 | Arms | Undead | 890.1 | Undead / Human 885.3 | same | 883.5 (Undead) | +0.7% |
| 11 | Fury (two-hand) | Undead | 886.8 | Undead / Human 882.7 | same | 878.8 (Undead) | +0.9% |
| 12 | Fire | Undead | 872.1 | Undead / Gnome 868.9 | same | 836.6 (Undead) | +4.2% |
| 13 | Survival | Human | 857.9 | Orc 851.3 / Human | Night Elf 851.3 | 778.3 (Human) | +10.2% |
| 14 | Shadow | Undead | 853.9 | Undead / Gnome 848.8 | same | 845.0 (Undead) | +1.1% |
| 15 | Arcane | Undead | 830.1 | Undead / Gnome 819.8 | same | 807.6 (Undead) | +2.8% |
| 16 | Balance | Night Elf | 824.8 | Tauren 816.4 / Night Elf | same | 789.6 (Night Elf) | +4.5% |
| 17 | Enhancement | Orc | 802.3 | Orc / Dwarf 783.9 | same (Orc 794.9) | 791.9 (Orc) | +1.3% (Searing Totem, shaman 0024236) |
| 18 | Frost | High Order | 737.5 | Undead 736.4 / High Order | same | 704.3 (Undead) | +4.7% |
| 19 | Rogue Combat Daggers | Undead | 714.3 | Undead / Night Elf 698.7 | same | 700.8 (Undead) | +1.9% |
| 20 | Rogue Combat Swords | Undead | 691.5 | Undead / Human 686.8 | same | 675.9 (Undead) | +2.3% |
| 21 | Feral | Night Elf | 688.5 | Windshaper 686.7 / Night Elf | same | 673.6 (Night Elf) | +2.2% |
| 22 | Rogue Seal Fate Daggers | Undead | 683.3 | Undead / Gnome 670.8 | same | 673.2 (Undead) | +1.5% |
| 23 | Rogue Mutilate | Undead | 680.6 | Undead / Gnome 664.8 | same | 670.4 (Undead) | +1.5% |
| 24 | Smite | Undead | 676.9 | Undead / Gnome 671.1 | same | 681.0 (Undead) | -0.6% |
| 25 | Elemental | Orc | 674.6 | Orc / Dwarf 667.4 | same | 646.7 (Orc) | +4.3% |
| 26 | Rogue Seal Fate Swords | Undead | 656.8 | Undead / Gnome 648.2 | same | 643.5 (Undead) | +2.1% |
| 27 | Rogue Subtlety | Undead | 652.8 | Undead / Gnome 638.7 | same | 640.2 (Undead) | +2.0% |

**Readings:**
- **Spread.** Top over bottom is 1.70× (Demonology 1110 over Subtlety 653). It was 1.65× before.
- **Hunters gain the most** (+10.0 to +10.4%). They get both their first 5a rebudget (ranged AP and Int moved into Agility and crit) and the hunter archetype factor.
- **Casters +2.8 to +5.4%** (Shadow +1.1, Smite -0.6). Two things drive it:
  - Forever's caster weapon rate (a staff at 2.21 × L) and the caster archetype factor outweigh spell power's move to 0.86.
  - Priests gain less because their per-spec Stamina is higher: Shadow and Smite 16.6% against Mage 13.9% and Warlock 14.2%, about 2.5 points of the set that the others spend on damage. Their linear totals match the other cloth casters to within 0.3%.
  - Elemental and Balance carry a totem or idol instead of a stat wand. The relic's effect is its value under 1b, so their weapon-slot totals are 193 against 215.
- **Physical +0.6 to +2.3%.** The physical archetype factor (0.91 to 0.96) offsets the trinkets and the higher per-spec Stamina (19.6 to 20.6%).
- **Ret +0.6%, Enh +1.3%** (Enh +0.7 of that from moving to Searing Totem at shaman 0024236, 12:25 re-sweep). The hybrid factor (physical × 1.15) and the trinkets roughly offset spell power's move to 0.86 on their held SP share.
- **Races.**
  - Frost's best race is now High Order, 1.1 ahead of Undead, which is within noise.
  - Destruction's is now Gnome, 0.2 ahead of Orc, also within noise.
  - Enhancement stays Orc with racials off (794.9 against Windshaper 788.2); the axe racial is worth 7.4.
  - Survival is the only build a weapon racial still moves: Human's sword is worth 6.6, and Night Elf is best with racials off.


</details>

## 2. What is on equal footing (the standards in orchestration/standards.md)

| Area | Standard | Status |
|---|---|---|
| Armor budget | One item-level table: tier slots 66; neck, back, wrist, waist and rings 71 (402.5) | Every set between 397.2 (Feral) and 403.6 (rogue daggers); gear auditor pass 4 |
| Weapon budget | Two-handers 54.8 (item level 76). Physical one-handers about 20.5. Caster main hand plus off hand, or staff, about 73 | All sets |
| Ranged slot | A stat wand or bow (about 15.6), or a coded Forever relic | Libram of Law, Burning Totem, Swarming and Howling Idols |
| Hit | Each set optimised at budget prices, in practice at its spec's cap | Casters 10% gear plus 2-piece (Demo 14%, Balance 11%, Smite 0% via Holy talents); melee 9%; SV 6% + Surefooted |
| Set bonuses | 2-piece only. 4- and 5-piece values reported separately | All |
| Trinkets | None (Forever removed the dungeon ones; Talisman of Ephemeral Power is Molten Core) | All |
| Enchants | Best Forever Phase 1 enchant per slot, Enchanting 300 included | All. Head is Lesser Arcanum of Voracity for everyone, and nobody uses the full Dire Maul Arcanums |
| Crit elixirs | At most one of Mongoose, Grizzly, Owl, Sages, Whale | All |
| Consumables | Forever Phase 1 sources only, best per slot | All. The hunter merged the consumes branch in pass 6 |
| Raid | Shared main.go raid. Melee groups get Windfury, Strength of Earth and Battle Shout. Casters lose Might and gain Mana Spring | Consistent. Under Forever, Moonkin and Leader of the Pack are a shared 3% crit; Trueshot is ranged only; improved totems are neutralised |
| Pre-pull | Any class may pre-buff or pre-cast; damage counts from 0 | Every pre-cast lands at 0 or later (Frostfire Bolt +0.5, Fireball +1.0, Shadow Bolt +0.2, Lightning Bolt +0.5, Starfire 0, Arcane Blast 0, Mind Blast and Smite at 0 or later) |
| Stealth openers | No start in Stealth (user ruling) and no Prowl opener | Rogue opens without Stealth; Feral's Prowl opener was reverted (8bc55c6) |
| Pets | No player buffs and no pet consumables, for hunter pets and demons alike. Both inherit their owner's hit | Hunter 0d2cf5e; warlock 4742e1a |
| Encounter | Level 63, 3731 armor, Humanoid; 120/180/300 sec; same execute phases; reaction time 200 ms | Shared main.go, unchanged on every branch |
| Professions | Engineering for explosives; the second profession has no DPS effect except Tailoring for crafted sets | Feral has no explosives (cat form) |

## 3. Sensitivities: placeholders that move the ranking

| Item | Effect | Why it stays |
|---|---|---|
| Warlock demon scaling | Demonology 1022 to 1098 across the documented range (no owner scaling up to the Season of Discovery placeholder). The placeholder adds about 50 to 60 on demon-out builds | Forever's figures are server side and unmeasured. Sourced Season of Discovery figures: 0.5 x spell power as attack power, 25% as spell damage, hit 100% spell / 80% melee, no crit. **The warlock lead (Demo about 13% over Ret) rests partly on this.** |
| Hunter pet scaling | On Season of Discovery's 22% of ranged attack power instead of Forever's measured 10%: BM +58, MM +32, SV +28 | The 10% is a Forever beta measurement and ranks above Season of Discovery in the source order |
| Pet consumables | +17 BM if Forever lets owners use Juju or scrolls on pets | Ruled off (item 14): consumables on a pet count as a player buff |
| 4- and 5-piece set bonuses | Off in presets. If on: Frostfire 5-piece +6.0%, Shadow 5-piece +5.0%, BM +2.0%, MM +1.7%, Feral +1.7%, others 0 to 1.3%. Warrior and rogue 4-piece (+36 AP vs Humanoids) would be live on the default boss (about +1.1%) | Forever Tier 1 pieces have no stats and no known source yet |
| Demon in melee (warlock) | Reported by the warlock with halved melee as its own range | Placeholder |

- **Ice Lance coefficient (mage_ice_lance_coef, 2026-10-15).** The sim uses 0.429, SoD's server value. The client's value is 0. The dashboard's Low is 0.2145 (Frost -10.7%, Frostfire -6.0%). The client's literal 0 would cost Frost about 18.5% (results auditor), taking it from 10th to 18th. The Low end should include 0, because it is the only value with a Forever source.

- **Warrior Rage normalisation constant k (standards 21; the largest open sensitivity, 2026-10-13 20:05).** k = 3.46 / 4.5 Rage per weapon-second (one-hander / two-hander) is a level 30 beta measurement, scaled to level 60 by s (dashboard assumption warr_rage_k). The presets ship s = 0.5 (Expected: Fury 1037, Arms 909, Fury 2H 890). The Low end (s = 0) costs Fury -8.4%, Arms -5.3% and Fury 2H -6.2%, taking Fury from 2nd to 8th. The High end (s = 1) adds +3.8%, +2.8% and +3.7%. The fix is a level 60 Forever measurement. Until then the warrior rows should carry this range wherever the ranking is shown (dashboard assumption warr_rage_norm).

- **Raid damage hits (ruled (a) and merged as standards 24, PR #46/#47; the §1 table at 0798c11 has the shipped numbers, which include Enrage).** Original measurement (master f3dc866, 2026-10-15 21:50; raised by the results auditor): The shaman presets now assume raid damage hits Enhancement 2 times a minute and Elemental once a minute, which keeps Lightning Shield firing (Enh +7.9, Ele +2.3). Warriors gain Rage from damage taken, but their sims take no hits. I measured this with a local-only hook that adds damage-taken Rage at the classic formula (damage x 2.5 / the level 63 conversion, times the stance multiplier), with exponential gaps like the shaman option, at 10k iterations:

  | Build (race) | Base | 1/min x 1500 | 2/min x 1000 | 2/min x 1500 | 2/min x 2500 |
  |---|---|---|---|---|---|
  | Fury (Orc) | 1056.2 | +3.0 | +3.8 | +6.4 | +8.6 |
  | Fury (Undead) | 1058.4 | +3.1 | +2.8 | +4.7 | +6.8 |
  | Arms (Orc) | 951.3 | +1.9 | +2.5 | +5.0 | +7.4 |
  | Arms (Undead) | 947.2 | +2.4 | +3.0 | +4.9 | +7.3 |
  | Fury 2H (Orc) | 924.8 | +2.0 | +3.9 | +5.6 | +8.4 |
  | Fury 2H (Undead) | 918.6 | +3.3 | +4.0 | +6.2 | +8.4 |

  At the shamans' melee rate (2 a minute) and a 1500 hit, warriors gain about 0.5 to 0.6%, about the same in DPS as Enhancement's +7.9 (+1.0%). Arms (Orc, 956.3) would pass BM (952.0) for 9th. Fury stays 2nd and Fury 2H stays 12th. The hit size is my assumption, because the shaman option has no damage figure. No other base preset gains from being hit. Whether normalised Rage (standards 21) should scale damage-taken Rage as well is open.

- **Generic raid hits and pushback (#55, 2026-10-16 08:15; not yet swept).** Every DPS now takes 2 real spell hits a minute, which push back casts: casters lose 1.5 to 2.5% (orchestrator figure). Pushback talents in the base presets:
  - Balance has Nature's Focus 5/5 (70% avoid), which is **unmodeled**, so Balance is over-penalised.
  - Arcane has Improved Channeling 1/5, also unmodeled but small.
  - No other caster preset takes one: no Burning Soul, Twilight Focus, Intensity, Fel Concentration or Eye of the Storm.
  - I reported both to the orchestrator for the druid and mage workers.

- **No level-based partial resist (#102, user ruling 2026-10-16).** Forever's client resist formula has no level term, and 520 beta hits on mobs 3 to 5 levels up showed no partial resists. The rule applies to every non-binary spell from every class, so it is consistent. Casters gain 2 to 7%, rogues about 1% (poisons) and warriors about 0.2%, which widens the caster/melee gap. At 16:05 only the warlock metas carried it, so the live ranking had the warlocks about 5% ahead of the other casters (results auditor pass 36; re-run requested). My 18:17 pass re-sweeps it. A boss log is still on the to-verify list.

## 4. Inherent Forever asymmetries (not fixed, by design)

- **Gloves school power:** Forever Phase 1 has +20 gloves only for Holy, Arcane and Nature. Shadow, Fire and Frost casters (Shadow, every warlock, Frostfire, Fire, Frost) get only the +6 spell power kit, worth about 0.3 to 0.5%.
- **Feral in cat form** can't use weapon oils, stones, explosives or Windfury. This is structural.
- **Rogue deficit** (results auditor, client-confirmed): Forever's rogue nerfs (-59), the warrior's off-hand rage (+44 on the comparison side) and no Execute or Heroic Strike equivalent.
- **Elemental and Smite are low** from client coefficients: Lightning Bolt 196 base at 0.714, Smite 126 at 0.714, against Fireball 483 at 1.0.
- Creature-type talents on the generic boss (standards 19): hunter Improved Tracking applies (+4% MM/SV); rogue Murder and Ret's Demon/Undead bonuses do not, and live in the type-specific presets.
- Mage staff imbue scrolls (Forever's mage-only Comprehension items, 277500-277502; user ruling 2026-10-15, assumption mage_imbue_scrolls). They stack with Wizard Oil and add 10.8 to 11.4 DPS (Greater Flame / Greater Frost) or 6.2 (Precision) at 180 sec. No other caster has a class imbue of its own. foreverchanges.pro lists the scrolls as hidden.

## 5. What is not on equal footing

Nothing that the standards cover. Every class applies every standard on its final head. The only remaining differences are the sensitivities in section 3 and the inherent asymmetries in section 4.

## 6. History (what the passes changed, largest first)

- Crit elixirs: casters and hybrids drank Owl and Sages (+4% crit) while pure melee did not. Settled by the one-crit-elixir rule.
- Caster hit: casters were 4 to 6% under the spell hit cap. Trading spell power for hit was worth +0.4 to +5.2%. All now at cap.
- Caster weapon slots: a staff was 25 points behind main hand plus off hand, about 2.8% for Ele and Balance. Equalised at about 73.
- Armor item levels: the spread was 382 to 413 from each class's Era best-in-slot item levels. One table now.
- Set bonuses: 0 to 7.3% spread, with the warrior 4-piece live on the Humanoid boss. Now 2-piece only.
- Weapon racials: the Human sword gave 1.4 to 2.3% on casters with Azuresong. Casters on staves now; a racials-off column was added.
- Missing items:
  - Ret's Libram of Fervor did nothing; Libram of Law is now coded.
  - Druids had empty relic slots; Swarming and Howling Idols are now coded.
  - Neck enchants were missing on five classes.
  - Arcanum of Focus (Dire Maul, phase 2 in the database) was on Ele and Warlock.
  - Several pre-casts were missing: Arcane, Balance, Ele, Shadow, Smite.
- Hunter: hadn't merged the shared consumables until pass 6. Pet hit inheritance is now added.
- Race columns: corrected from preset defaults to real sweeps. Warlock moved to Gnome; mage moved to Undead.

## 7. Stat mix (standards item 5a, audited 2026-10-13 06:50 UTC)

Method: each set's synthetic items, without enchants or stat-less relics. Weapons and the ranged slot are included. Each stat's budget share comes from the item 1 formula: an item's cost is (sum p^1.5)^(2/3) with p = weight x amount. Each stat gets p^1.5 / sum p^1.5 of its item's cost, and the set share is the cost-weighted sum. AP and RAP in equal amounts count once, as AP. Hit and crit are rating at weight 1. DPS effects are 180 sec, 8-10k iterations, on the set's shipped build, applied as bonus stats. They are a linear approximation and upper bounds, because the 1.5 norm pays back some budget when a set diversifies.

### 7.1 Budget share per set

| Set | Sta | Str | Agi | Int | Spi | AP | RAP | SP | School SP | Hit | Crit | Largest non-Sta stat (share of non-Sta) |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Warrior Fury | 17.3 | 24.4 | 16.0 | - | - | 7.8 | - | - | - | 12.4 | 22.0 | Str 29.6% |
| Warrior Arms / Fury 2H | 17.9 | 25.9 | 16.0 | - | - | 7.5 | - | - | - | 12.0 | 20.7 | Str 31.6% |
| Paladin Ret | 15.0 | 20.3 | 3.9 | 10.1 | 8.9 | - | - | 21.7 | - | 10.4 | 9.8 | SP 25.5% |
| Hunter ranged | 18.4 | - | 32.6 | 5.9 | 8.5 | - | 14.3 | - | - | 10.8 | 9.5 | Agi 40.0% |
| Hunter Survival | 18.4 | 5.3 | 35.3 | 4.2 | 8.7 | 10.6 | - | - | - | 7.8 | 9.7 | Agi 43.3% |
| Rogue daggers | 21.7 | 2.3 | 38.7 | - | - | 13.1 | - | - | - | 6.2 | 18.0 | Agi 49.5% |
| Rogue swords | 21.7 | 10.7 | 30.4 | - | - | 17.1 | - | - | - | 6.2 | 14.0 | Agi 38.8% |
| Priest Shadow | 11.4 | - | - | 14.9 | 8.0 | - | - | 49.0 | - | 10.4 | 6.3 | SP 55.3% |
| Priest Smite | 12.9 | - | - | 16.6 | 8.9 | - | - | 55.3 | - | 0.0 | 6.3 | SP 63.4% |
| Shaman Enh | 17.1 | 14.1 | 6.3 | 10.9 | 9.3 | 2.1 | - | 24.1 | - | 10.4 | 5.7 | SP 29.1% |
| Shaman Ele | 12.9 | - | - | 14.3 | 7.9 | - | - | 45.1 | - | 11.2 | 8.6 | SP 51.8% |
| Mage (and Arcane) | 8.8 | - | - | 15.3 | 8.4 | - | - | 46.2 | - | 11.4 | 9.9 | SP 50.7% |
| Warlock | 13.5 | - | - | 13.5 | 7.1 | - | - | 46.5 | - | 10.8 | 8.6 | SP 53.7% |
| Warlock Demo | 13.5 | - | - | 13.5 | 7.1 | - | - | 41.4 | - | 15.9 | 8.6 | SP 47.9% |
| Druid Balance (and Wrath) | 15.0 | - | - | 17.2 | 8.1 | - | - | 40.4 | - | 12.8 | 6.5 | SP 47.5% |
| Druid Feral | 19.2 | 25.0 | 29.4 | 1.7 | - | 5.0 | - | - | - | 11.8 | 7.7 | Agi 36.5% |

No set carries school-only spell power. The Arcane mage and Balance Wrath sets match their main sets item for item and differ only in enchants.

### 7.2 Stamina

The current sets span 8.8% (Mage) to 21.7% (Rogue) of the item budget, and raw Stamina runs 94 (Mage) to 164 (Rogue). Casters sit low and melee high. **Proposed common share: 15% of each set's item budget, ±1.5 points.** That is the median of the current sets, and Ret and Balance already sit on it.

Effect of moving each set to 15%: its non-Stamina stats scale by 0.85 / (1 - current Stamina share), with hit left at cap.

| Set | Sta now | DPS change at 15% |
|---|---|---|
| Mage Frostfire / Fire / Arcane | 8.8% | -3.75% / -3.70% / -3.16% |
| Priest Shadow | 11.4% | -1.55% |
| Priest Smite | 12.9% | -1.22% |
| Shaman Ele | 12.9% | -1.21% |
| Warlock (Destro, Demo) | 13.5% | -0.92% |
| Paladin Ret | 15.0% | 0 |
| Druid Balance | 15.0% | 0 |
| Shaman Enh | 17.1% | +0.78% |
| Warrior Fury | 17.3% | +0.99% |
| Warrior Arms | 17.9% | +1.28% |
| Hunter BM / MM / SV | 18.4% | +1.35% / +1.41% / +1.26% |
| Druid Feral | 19.2% | +1.74% |
| Rogue daggers / swords | 21.7% | +1.97% / +3.22% |

At present the casters gain up to about 4% over the rogue from Stamina alone, so this matters more than any other remaining asymmetry.

Spirit, for reference: the mana users carry about 7 to 9% Spirit (the original "about 10% Spirit" note), and the pure physical sets carry none. Spirit is worth close to nothing for most of these specs (stat_weights.md), so it is a handicap the mana users carry, not an advantage.

### 7.3 Item 5a check per set

| Set | Verdict | Reason | Fair mix in Phase 1 terms | Cost of the fix |
|---|---|---|---|---|
| Priest Smite | Fail | SP 63.4% of non-Sta. No hit at all: Holy talents cover it, so the budget went into SP | SP about 45%, the rest Int, crit and Spirit, like real Phase 1 Holy/Disc caster gear | -4.95% at a 50% cap, -6.87% at 45% |
| Priest Shadow | Fail | SP 55.3% | SP about 45 to 50%, more Int and crit | -0.80% at 50%, -1.64% at 45% |
| Warlock (Destro, Affli, DestroFire) | Fail | SP 53.7% | Same | -0.82% at 50%, -2.10% at 45% |
| Shaman Ele | Borderline fail | SP 51.8% | Same | -0.58% at 50%, -2.29% at 45% |
| Mage, Mage Arcane | Borderline | SP 50.7% | Same | -0.12% at 50%, -1.3% at 45% |
| Warlock Demo | Pass | SP 47.9% | - | (-0.71% at 45%) |
| Druid Balance | Pass | SP 47.5% | - | (-0.82% at 45%) |
| Rogue daggers | Borderline pass | Agi 49.5%, Str only 2.3% | Move about 5 points of Agi into Str and AP, like real Phase 1 rogue leather | Small; Str and AP are worth about 1.1 against Agi 1.44 on Combat Daggers |
| All others (Warrior, Ret, Hunter, Rogue swords, Enh, Feral) | Pass | Largest stat 25 to 43%, with at least two useful secondary stats | - | - |

Costs move a set's excess spell-power budget into Int and crit half and half, at linear prices. They are upper bounds.

### 7.4 Linear shares (the gear auditor's metric)

These are shares of weight × amount, which the gear auditor reproduces exactly.

| Set | Stamina | Largest non-Sta stat |
|---|---|---|
| Warrior Fury | 19.8% | Str 28.4% |
| Warrior Arms | 20.2% | Str 29.9% |
| Paladin Ret | 15.9% | SP 24.0% |
| Hunter ranged | 19.6% | Agi 36.0% |
| Hunter Survival | 20.0% | Agi 38.5% |
| Rogue daggers | 23.9% | Agi 45.4% |
| Rogue swords | 23.0% | Agi 37.0% |
| Priest Shadow | 14.4% | SP 45.0% |
| Priest Smite | 16.7% | SP 53.4% |
| Shaman Enh | 17.6% | SP 26.8% |
| Shaman Ele | 15.6% | SP 42.4% |
| Mage | 12.0% | SP 41.9% |
| Warlock | 16.2% | SP 44.2% |
| Warlock Demo | 15.9% | SP 39.7% |
| Druid Balance | 17.1% | SP 40.0% |
| Druid Feral | 21.0% | Agi 33.8% |

My recommendation to the orchestrator is to rule in these terms: a common Stamina share of 18% ±1.5, with the 5a cap at 50% or 45% of the non-Sta budget. The ruling decides which.

Ruled (bfccd2e68): metric (L), Stamina 18% ±1.5, guardrail 45% of non-Sta, Spirit under item 5. §7.2's 15% table is superseded by the 18% column in §7b.3.

## 7b. Target stat mix per set, from Season of Discovery level 60 BiS (audited 2026-10-13 07:15 UTC; replaces the 07:00 version)

### 7b.1 Source, and checking the orchestrator's method

The SoD input is orchestration/sod_stat_mix.md (orchestrator, coordination branch): wowsims/sod master, every level 60 BiS set from phase 4 on, averaged per spec. I reproduced it from the same files.

- **Hit and crit (the orchestrator is right).** A SoD item that gives "+1% hit" or "+1% crit" sets the melee and the spell stat both to 1. They must be counted once (10 points per 1% hit, 14 per 1% crit). My 07:00 version counted both, which doubled SoD hit and crit. Those targets and DPS numbers are withdrawn.
- **Where the orchestrator's table departs from the ruled 5a metric.** With these departures switched on, I reproduce 49 of its 70 SoD rows to 0.1 points and the rest to within 4.
  1. Trinkets are counted. Our sets carry none (item 8a), so trinket AP, crit and haste inflate SoD's AP and crit shares (e.g. Speedstone, AP trinkets).
  2. AP and RAP are both counted when an item carries the same amount of each. The ruling counts them once. This also inflates the table's "Ours" rows for Rogue daggers (AP 21.3, ruled metric 13.0), Rogue swords (25.0 vs 15.6) and Hunter Survival (16.4 vs 9.8).
  3. Feral: SoD's weapon-derived feral AP is counted as AP (Rae'lar's 338 feral AP gives the SoD feral 24% AP). It's a SoD-only mechanic derived from weapon DPS, and our feral weapon carries none. Counted, feral AP comes out at 2%.
  4. School-only SP seems to be weighted at about 0.55. Item 1 says school-only SP is lower, and I use 0.45. This only shifts Shadow priest shares by a few points.
  5. Haste is in the denominator (small: it only shows on p6 trinkets and the p7/p8 sets).
- **Dropped.** These are not priced by item 1 and are left out: haste, expertise / weapon skill, Defense, block value, weapon feral AP, resistances, set bonuses, runes, procs, use effects and enchants.
- **Target.** Each set's target is built in four steps:
  1. Take the SoD average proportions.
  2. Set Stamina to 18%.
  3. Set Spirit to 10% for mana users (item 5); rage and energy users get none.
  4. Hold hit at the current set's share (item 4). The rest is shared out in SoD proportions.
  
  Guardrail clip: any stat over 45% of non-Sta is clipped and the excess shared pro rata. Only Rogue swords needed it: Agi 47.7% clipped to 45.0%.
- **Smite.** Proposal A (recommended): Shadow priest SoD proportions, school SP as generic SP (Smite is Holy), no hit. Proposal B: Balance proportions, no hit.
- **Mage.** "Mage" averages the SoD fire and frost sets. "Mage Arcane" averages the arcane sets.

### 7b.2 Target table (% of the set's weighted stats, (L))

| Set | Sta | Str | Agi | Int | Spi | AP | SP | School SP | Hit | Crit | Largest non-Sta | Distance now (½ L1, points) | SoD sets averaged |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Warrior Fury | 18.0 | 34.0 | 16.1 | - | - | 6.4 | - | - | 13.0 | 12.5 | Str 41.5% | 11.2 | 4 |
| Warrior Arms / Fury 2H | 18.0 | 35.0 | 17.2 | - | - | 7.3 | - | - | 12.5 | 9.9 | Str 42.7% | 11.8 | 4 |
| Paladin Ret | 18.0 | 25.9 | 5.0 | 7.4 | 10.0 | 3.0 | 1.8 | 2.8 (Holy) | 11.2 | 14.8 | Str 31.6% | 22.0 | 7 |
| Hunter ranged | 18.0 | 1.1 | 33.8 | 3.4 | 10.0 | 4.5 | - | - | 11.7 | 17.4 | Agi 41.2% | 19.3 | 6 |
| Hunter Survival | 18.0 | 10.7 | 29.5 | 0.2 | 10.0 | 9.2 | - | - | 8.2 | 14.2 | Agi 36.0% | 9.0 | 4 |
| Rogue daggers | 18.0 | 18.0 | 35.9 | - | - | 7.4 | - | - | 7.3 | 13.3 | Agi 43.8% | 16.5 | 5 |
| Rogue swords | 18.0 | 18.9 | 36.9 | - | - | 5.6 | - | - | 7.2 | 13.5 | Agi 45.0% (clipped) | 15.7 | 3 |
| Priest Shadow | 18.0 | - | - | 18.2 | 10.0 | - | 12.5 | 16.1 (Shadow) | 12.8 | 12.4 | Int 22.3% | 26.0 | 4 |
| Priest Smite (A, recommended) | 18.0 | - | - | 22.2 | 10.0 | - | 34.8 | - | - | 15.0 | SP 42.4% | 11.2 | 4 (Shadow) |
| Priest Smite (B) | 18.0 | - | - | 23.5 | 10.0 | - | 33.0 | - | - | 15.5 | SP 40.2% | 13.0 | 3 (Balance) |
| Shaman Enh | 18.0 | 24.9 | 5.5 | 10.6 | 10.0 | 7.6 | 0.6 | - | 11.3 | 11.6 | Str 30.3% | 23.6 | 6 |
| Shaman Ele | 18.0 | - | - | 20.7 | 10.0 | - | 25.8 | - | 12.9 | 12.6 | SP 31.4% | 10.3 | 3 |
| Mage (Frostfire, Frost, Fire) | 18.0 | - | - | 18.6 | 10.0 | - | 24.4 | 2.9 | 12.8 | 13.4 | SP 29.8% | 12.6 | 4 |
| Mage Arcane | 18.0 | - | - | 18.7 | 10.0 | - | 24.1 | 6.6 (Arcane) | 12.8 | 9.4 | SP 29.4% | 14.3 | 2 (plus 0.5 MP5) |
| Warlock (Destro, Affli, DestroFire) | 18.0 | - | - | 18.8 | 10.0 | - | 26.2 | 1.5 | 12.6 | 12.9 | SP 31.9% | 10.8 | 6 |
| Warlock Demo | 18.0 | - | - | 15.4 | 10.0 | - | 24.6 | - | 17.3 | 14.7 | SP 30.0% | 8.8 | 2 |
| Druid Balance (and Wrath) | 18.0 | - | - | 18.8 | 10.0 | - | 26.4 | - | 14.3 | 12.5 | SP 32.2% | 6.7 | 3 |
| Druid Feral | 18.0 | 24.9 | 26.4 | 6.2 | - | 2.2 | - | - | 12.7 | 9.6 | Agi 32.1% | 6.4 | 2 |

### 7b.3 DPS effect (180 s, 10k iterations, the shipped build, bonus stats at the set's current (L) total)

| Build | Stamina to 18% only | Full SoD target | Of which mix |
|---|---|---|---|
| Warrior Fury | +0.91% | -3.55% | -4.46 |
| Warrior Arms / Fury 2H | +1.10% / +1.12% | -2.52% / -3.93% | -3.62 / -5.05 |
| Paladin Ret | -0.98% | -3.86% (SP share held: +0.98%) | -2.88 (+1.96) |
| Hunter BM / MM | +0.89% / +0.94% | +5.42% / +5.48% | +4.53 / +4.54 |
| Hunter Survival | +0.96% | +3.84% | +2.88 |
| Rogue Combat / Seal Fate daggers | +1.71% / +2.41% | -2.38% / -2.92% | -4.09 / -5.33 |
| Rogue Mutilate / Subtlety | +2.26% / +2.01% | -2.93% / -1.90% | -5.19 / -3.91 |
| Rogue Combat / Seal Fate swords | +2.50% / +2.68% | +0.46% / +0.70% | -2.04 / -1.98 |
| Priest Shadow | -2.06% | -0.26% | +1.80 |
| Priest Smite | -0.87% | A -5.67% / B -7.01% | -4.80 / -6.14 |
| Shaman Enh | -0.10% | +1.06% (SP share held: +1.26%) | +1.16 (+1.36) |
| Shaman Ele | -1.93% | -7.90% | -5.97 |
| Mage Frostfire / Frost / Fire | -5.17% / -4.44% / -4.95% | -7.36% / -7.16% / -6.06% | -2.19 / -2.72 / -1.11 |
| Mage Arcane | -4.03% | -5.11% | -1.08 |
| Warlock Destro / Affli / DestroFire | -1.48% / -1.54% / -1.43% | -5.39% / -5.23% / -6.48% | -3.91 / -3.69 / -5.05 |
| Warlock Demo | -1.90% | -3.64% | -1.74 |
| Druid Balance | -0.74% | -3.09% | -2.35 |
| Druid Feral | +1.51% | +0.65% | -0.86 |

Notes:
- **Method.** "Stamina to 18% only" scales every other stat to fill the gap, holding hit and Spirit. The effect is linear at a fixed (L) total. The item 1 cost norm pays back a little budget on the more spread-out targets, so real rebudgets come out slightly better.
- **Why most builds lose.** Today's sets were tuned to each build's stat weights, so a realistic mix costs most builds DPS: 2 to 6% on the mix for melee, 1 to 6% for casters. The exceptions:
  - Hunters gain about 4.5% on the mix: today's 13.7% ranged-only AP moves into Agility and crit.
  - Shadow and Enh gain about 1 to 2%.
- **Cross-spec effect.** The changes are uneven. Relative to the median build, hunters move up about 8 to 9 points, and Ele, Mage and DestroFire move down about 3 to 5. The §1 ranking would reshuffle, so it needs a re-sweep after the rebudgets.
- **Ret and Enh.** Forever's Ret and Enh scale with SP (stat_weights.md), and SoD melee hybrid sets wear little SP (Ret's shockadin sets aside). The "SP share held" variant keeps today's SP share and fills the rest in SoD proportions. I recommend it for these two.

### 7b.4 Open points for the ruling

1. **Ret and Enh:** the SoD target as written, or "SP share held" (recommended).
2. **Tolerance:** each non-Sta stat within ±3 points (L) of target, or ½ L1 ≤ 5 overall.
3. **Smite:** A (recommended) or B.
4. **Mage:** one shared set for Frostfire, Frost and Fire, or a Fire / Frost split.
5. **The SoD input file.** sod_stat_mix.md should be corrected on items 1 to 3 of 7b.1 (trinkets, AP/RAP double count, feral weapon AP) so workers who read it see the ruled metric.

### 7b.5 Under standards 1a (linear spend, 1.73 × budget per piece)

- **Set budgets.** V(ilvl) × slot mod, summed over the pieces that carry stats.
  - Caster weapon slots are taken at item 3's ~73 (46.2 main hand + 26.8 off-hand, or 73 for a staff). 1a's "V × slot mod" would give a caster main hand only 0.42 × V(76) (about 23), but today's caster main hands carry 2.2 to 2.45× that. The two rules conflict, and 1a should say which one wins for caster weapons.
  - Sets whose ranged / relic slot carries no stats (Ret's libram, Enh and Ele totems, Balance and Feral idols) get no linear budget there; the relic's effect is the value (item 3). That is why Ret and Enh land at about today's total, while sets with a stat wand, bow or thrown gain the extra 1.73 × 15.6 = 27 points.
- **1a total / today's total.**
  - Warrior Fury 1.16, Arms 1.14
  - Rogue 1.16 to 1.17
  - Hunter ranged 1.07, SV 1.10
  - Feral 1.12
  - Smite 1.16, Shadow 1.09
  - Mage 1.08, Warlock 1.07, Demo 1.05
  - Ele 1.06, Balance 1.07
  - Ret 0.98, Enh 1.00
- **Per-piece check.** Every current piece is off 1a by more than 1%, as expected before the rebudgets. Physical pieces mostly sit at 1.4 to 1.6×, caster pieces at 1.5 to 1.8×, and physical off-hands and ranged at about 1.0 to 1.2×.

DPS effect at the 1a total (180 s, 10k iterations, hit held at today's capped amount, the rest in the stated proportions):

| Build | 1a total, today's mix | 1a total, SoD target |
|---|---|---|
| Warrior Fury / Arms / Fury 2H | +7.21% / +5.68% / +6.12% | +4.22% / +2.64% / +1.72% |
| Paladin Ret | -0.62% | -4.44% (SP share held: +0.36%) |
| Hunter BM / MM / SV | +2.40% / +2.54% / +3.10% | +8.17% / +8.49% / +7.49% |
| Rogue CDag / SFDag / Mut / Sub | +4.39% / +5.33% / +5.11% / +5.31% | +4.09% / +3.85% / +3.78% / +4.56% |
| Rogue CSwd / SFSwd | +6.63% / +6.93% | +7.22% / +7.12% |
| Priest Shadow / Smite | +3.83% / +8.13% | +3.63% / +1.70% |
| Shaman Enh / Ele | -0.08% / +3.57% | +0.96% (SP held +1.10%) / -4.90% |
| Mage Frostfire / Frost / Fire / Arcane | +5.43% / +4.57% / +5.04% / +4.57% | -2.59% / -3.28% / -1.64% / -1.10% |
| Warlock Destro / Affli / DestroFire / Demo | +4.52% / +4.71% / +4.26% / +3.12% | -1.38% / -1.09% / -2.74% / -0.67% |
| Druid Balance / Feral | +3.86% / +4.34% | +0.61% / +4.94% |

Readings:
- **Under 1a with the SoD targets,** physical builds gain 2 to 8%, while casters land between -5% (Ele) and +4% (Shadow).
- **Ret and Enh are the only builds that don't gain from 1a.** They have no stat ranged slot, and they keep their SP only if the user rules "SP held". This widens the gap between them and the other melee by about 4 to 7 points. The relic slot's linear value under 1a (27 points) should be compared with what the libram or totem gives, which is a separate question for the ruling.

### 7b.6 Standards 5b targets (Ret, Enh, hunters) and the pending spell power price

- **Ret and Enh** (orchestrator ruling on 5b): SP and Int are held at today's shares, Sta 18, Spi 10, hit held, and the rest in SoD physical proportions.
  - Ret: Sta 18 / Str 15.7 / Agi 3.1 / Int 11.1 / Spi 10 / AP 1.8 / SP 20.2 / Hit 11.2 / Crit 9.0.
  - Enh: Sta 18 / Str 13.5 / Agi 3.0 / Int 11.7 / Spi 10 / AP 4.1 / SP 22.1 / Hit 11.3 / Crit 6.3.
  - Today's sets miss only Ret's Stamina (15.9) and Enh's Agility (6.3 against 3.0). Both still need the 1a per-piece spend.
- **Hunters** keep 10% Spirit, so their §7b.2 rows stand.

**Pending next-round change: spell power priced at 0.86 instead of 0.55** (orchestration/forever_item_budget.md). At the same linear share, every SP user's gear SP drops to 0.55 / 0.86 = 64%. Measured at 180 s, 10k iterations, on the shipped builds; Ret and Enh are on their pre-rebudget sets:

| Build | Gear SP now | DPS change |
|---|---|---|
| Ret / Enh | 295 / 319 | -5.1% / -3.9% |
| Shadow / Smite | 445 / 537 | -9.2% / -14.1% |
| Elemental | 389 | -12.2% |
| Mage Frostfire / Frost / Fire / Arcane | 425 / 425 / 425 / 485 | -12.8% / -11.9% / -11.3% / -11.9% |
| Warlock Demo / Destro / Affli / DestroFire | 403 / 434 / 434 / 434 | -11.5% / -12.5% / -12.7% / -12.5% |
| Balance | 400 | -13.1% |

Physical builds are unaffected by the SP price. So under this change casters fall 9 to 14% relative to the physical builds, and the hybrids 4 to 5%. The proposal's other half, the 1.28 × ilvl - 10.9 linear total, cuts every set by about 1% (ilvl 66 slots), 6% (ilvl 71) and 10% (two-handers), so it falls a little harder on two-hand builds.

Harness note: until 08:35 my run cache keyed on the request only. Item stats live in the simulator's compiled DB, so a rebudget that kept item IDs could reuse an old result. A full re-sweep with the cache keyed on the binary build reproduced every §1 number exactly. The only stale values were the bases of the first SP 0.86 run, which are corrected above.

### 7c. Synthetic trinket worth per build (2026-10-13 12:35 UTC; raised by the results auditor)

The shipped builds, 180 s, 10k iterations, the harness's default race. Each trinket slot was emptied in turn, then both together. Shown as DPS (% of the build without that trinket):

| Build | Stat trinket | On-use | Both |
|---|---|---|---|
| Fury / Arms / Fury 2H | +32.3 (3.3%) / +23.2 (2.7%) / +23.7 (2.7%) | +22.4 (2.2%) / +17.0 (1.9%) / +17.8 (2.1%) | 5.7% / 4.8% / 5.0% |
| Rogue CDag / SFDag / Mut / Sub | 2.6 / 3.0 / 3.0 / 2.0% | 2.7 / 2.4 / 2.4 / 2.8% | 5.4 / 5.4 / 5.4 / 4.9% |
| Rogue CSwd / SFSwd | 3.1 / 3.2% | 3.0 / 2.7% | 6.2 / 6.1% |
| Feral | 3.1% | 2.7% | 5.9% |
| Hunter BM / MM / SV | 3.0 / 3.2 / 2.8% | 2.3 / 2.5 / 2.1% | 5.5 / 5.8 / 5.0% |
| Ret / Enh | 2.6 / 2.3% | 1.4 / 1.6% | 4.1 / 4.0% |
| Shadow / Smite | 2.9 / 3.2% | 2.0 / 2.4% | 5.1 / 5.7% |
| Ele / Balance | 4.0 / 4.2% | 2.8 / 3.1% | 7.0 / 7.5% |
| Mage FF / Frost / Fire / Arcane | 4.3 / 3.7 / 3.8 / 3.4% | 2.1 / 2.0 / 2.2 / 2.2% | 6.6 / 5.9 / 6.1 / 5.7% |
| Warlock Demo / Destro / Affli / DestroFire | 3.8 / 3.9 / 4.0 / 3.7% | 2.8 / 3.0 / 2.9 / 2.8% | 6.8 / 7.0 / 7.1 / 6.6% |

**Reading:**
- **Same budget, different returns.** Both trinkets are priced the same for everyone by 1b: the stat trinket at 45.9 linear, and the on-use at the Talisman of Ephemeral Power / Earthstrike averages.
- **Spread.** In percent they range from 4.0% (Enh, Ret 4.1) to 7.5% (Balance), and in absolute DPS from 30 to 70.
- **Why the stat trinket varies.** It is the same 45.9 points for every set, but a caster set's total weighted stats are larger. So its spread is about how many DPS a budget point buys per spec, which is the same thing that sets the armor's value. It is not a pricing defect.
- **Hybrids get the least from both:**
  - Their stat trinket spreads over many lower-yield stats.
  - Ret's on-use is spell power, which Ret converts at a low rate. 1b allows either kind, and Ret chose the one that sims best.
- **Casters gain about 1.5 points more than physical builds overall.** That is because the 1.7-norm and the SP price leave casters' marginal spell power more valuable at their stat levels than physical builds' marginal AP and Agility.

**Options for a ruling:**
- **(A) Keep it.** Trinkets are budget-equal, like the armor. This is the current rule.
- **(B) Apply the 1b ring-tier archetype factor to the stat trinket** (caster 0.995, physical 0.911, hunter 0.977, hybrid 1.048), for consistency with the armor. Estimated effect from the measured worth:
  - physical builds -0.25 to -0.30 points
  - hunters -0.07
  - hybrids +0.12
  - casters about 0
  
  That slightly widens the caster lead.
- **(C) Size the trinkets by DPS worth instead of budget, so every build gains the same percentage.** This would make trinkets the only slot not priced by budget, which runs against 1b's "predict real BiS" premise.

I recommend (A). Option (B) is defensible for consistency, but it moves almost nothing and widens the gap. (C) conflicts with the user's 1b ruling.
