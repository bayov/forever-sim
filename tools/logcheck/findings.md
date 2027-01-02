# Log audit findings

What the log audit found that we haven't settled yet. The `log-audit` skill fills it in every
hour while its session is open, and we go through it together on `/log-audit` (the skill's
sections 2 and 6 have the format).

## Fix in the sim

## Collect more data

### Dec 2 to 8 backlog: spells under and physical over the sim in a few windows

- **Flag**: `Magma Totem (10581): raw`, `Fire Nova (408428): raw`, `Melee: raw`, `Stormstrike (17364): raw`, `Windfury Weapon (439440): raw`. Player-6940-0038ED1A, levels 52 to 62.
- **Windows**: the 19 logs from `120226_110348` to `120826_191951`, audited late on 2026-12-31 because they were only in `~/wow-combat-logs` (830 windows: 332 run, 490 skipped under 60 attacks, 8 warrior errors). Only 73 run windows have no `change` flag. Summed log over sim in those, flagged rows only: Magma Totem 0.97 to 0.98 at 56 to 59 (1431 hits), driven by `120526_201001` `22:30:16` (86.9 vs 92.6, 237 hits at 56) and Fire Nova 291.8 vs 323.0 (0.90, 79 hits) in the same window, while `22:24:56` reads 1.00. Melee 1.10 to 1.14 at 52 to 58 (220 hits), Windfury Weapon 1.10 to 1.13, Stormstrike 1.07 to 1.14, mostly `120826_191951` `20:03:48` (Melee 458.8 vs 407.2, 26 hits at 57), whose report has 26 logged stat changes in 5 minutes (AP 1823 on the log at `20:03:53`, 858 on the sheet).
- **What we think**: one-off windows, not new mechanics. The physical rows read high because of buffs gained after the export (the sim keeps the export's buffs). The spell rows in `22:30:16` read low from something on those mobs. The level drift of "Fixed-damage hits move with the mob's level" does not show here.
- **Next step**: list the auras on the mobs in `120526_201001` `22:30:16` to `22:31:51` and on us in `120826_191951` `20:03:48` to `20:08:48`. Close it when they explain the gap.
- **Also**: the first audit of these logs added to "Trinket swaps and skill ups flag as a character change" (259 of 332 run windows say the character changed, and most of the 490 skipped windows end at an on-use trinket swap: Heart of Wyrmthalak 99, Adaptive Combat Assistant 85, Blackhand's Breadth 83, Smokey's Lighter 76) and to "Warrior windows can't run" (8 windows).
- **Dec 31 rerun, gear swaps followed**: logcheck now sims each set of gear the history recorded (see Done, "Trinket swaps and skill ups flag as a character change"), so the 19 logs make 80 windows instead of 830: 52 run (54,408 attacks, was 332 with 39,322), 16 skipped under 60 attacks (was 490), 12 skipped as warrior windows (were 8 errors). 50 run windows have no `change` flag (48,546 attacks, was 73 with 9,743). The two left say "weapon skill went up" (Axes 3 to 21 of 300 on Dec 4 and 5). Summed log over sim on the flagged raw rows of clean windows: Magma Totem 1.000 (11,196 hits, was 0.977 on 1,696), Melee 1.002 (1,008 hits, was 1.106 on 231), Fire Nova 0.990 (1,431, was 0.947), Windfury Weapon 1.036 (364, was 1.107), Stormstrike 1.034 (280, was 1.101), Flame Shock ticks 1.025 (1,986). So the physical rows that read 10 percent high were short windows with buffs, and they read right over whole sessions. Still off: `120526_201001` `22:10:34` to `00:47:32` has Magma Totem 89.6 and 91.0 vs 93.3 at levels 56 and 57 (458 and 406 hits, the log's low end is 72, so some mobs there take less) and Fire Nova 301.6 vs 323.6 at 56 (139 hits), while 58 to 63 read 1.00 to 1.02. `120826_191951` `23:40:35` to `00:15:24` (three windows) read high on physical: Melee 1.08 to 1.12, Stormstrike 1.07 to 1.11, Windfury Weapon 1.10 to 1.13 at levels 54 to 56. New in the longer windows: `Lightning Bolt (15208): raw` reads 0.74 on Dec 2 and 4 (522 vs 704, 151 hits, and 550 vs 751, 166 hits: the log's 503 to 611 against the sim's 486 to 1019) and 1.15 to 1.28 on Dec 5 to 8 (the 5 stack case under "Lightning Bolt raw reads 11 to 29 percent high"). The jump from about 530 to 900 between Dec 4 and Dec 5 looks like the day Maelstrom Weapon's bolt damage per stack came to the game, which the sim has for every date.
- **Next step, updated**: list the auras on the level 56 and 57 mobs in `120526_201001` `22:30` to `22:32` and on us in `120826_191951` `23:40` to `00:15`. Check the Dec 4 to 5 build change for Maelstrom Weapon's bolt damage.
- **Status**: open, first seen 2026-12-31, rerun 2026-12-31.

### Stormstrike raw reads about 6 percent under the sim on Dec 20

- **Flag**: `Stormstrike (17364): raw` (not new as a flag, 130 windows in the ledger), levels 60 to 63.
- **Windows**: `122026_181310`, every window with 5 or more hits: log over sim 0.95 (452.2 vs 475.3, 13 hits, `20:05:43` level 61), 0.92 (460.2 vs 502.2, 21 hits, `20:16:24`), 0.96 (459.7 vs 479.3, 19 hits, `20:30:03` level 62), 0.95 (469.2 vs 495.0, 38 hits, `20:41:18`), 0.94 (489.9 vs 517.1, 43 hits, level 63 same window), 0.96 (488.5 vs 509.9, 72 hits, `21:47:31`), 0.93 (492.7 vs 527.1, 103 hits, `22:11:57`). About 400 hits. The log's range is narrower than the sim's (like 426-598 against 421-690), and the log's top stays under the sim's top in every window. On Dec 11 to 12 (`121126_221953`) the same row read the other way, 574 to 593 vs 505 to 509 (1.14 to 1.17) in 5 to 6 hits a window, so it moved with something.
- **What we think**: a weapon or attack power difference between the sim's character and the one in game that day (the sheet check shows Attack power 16 to 20 under the sim and Strength and Agility +1, which is only about 1%). The narrow range points at the weapon's damage roll, not the attack power. The level step in "Fixed-damage hits move with the mob's level" would push the other way, so it isn't that.
- **Next step**: read the main hand and off hand rows in the Dec 20 export (`Player-6940-0038ED1A.jsonl:75023`) and the sim's weapon rows for them (`sim/shaman` Stormstrike and the weapon damage code), and check that each hit's weapon damage and speed match. Then compare white Melee raw on the same windows (it reads 0.97 to 1.05, so the weapon damage looks right there).
- **Dec 23 update**: `122226_121949` (Dec 22, same character, Player-6940-0038ED1A, build 71542) reads under the sim again, with a clean sheet in `16:28:13 to 17:32:37` (Nature power +1.2): log over sim 0.918 (420.3 vs 457.9, 59 hits, level 61), 0.929 (434.0 vs 467.4, 28, level 62), 0.927 (451.8 vs 487.4, 55, level 63), and `17:49:53` 0.919 (429.7 vs 467.7, 30, level 63). Same 0.92 to 0.94 as Dec 20, about 170 more hits. The log's lowest is 338 to 358 where the sim's is 349, and the top is 501 to 577 where the sim's is 590 to 676, so again a narrower range. Dec 22 windows with a sheet gap (Rallying Cry of the Dragonslayer) read the other way (`17:46:15`, white Melee 478.6 vs 395.0, 13 hits), so those don't count.
- **Dec 30 update**: `122926_130621` and `122926_181619` (Dec 29, Player-6940-0038ED1A, build 1.60.1) read under the sim again, less than on Dec 20 to 22: Stormstrike 472.5 vs 488.6 (190 hits, 0.967, level 63, `14:13:02`) and 415.2 vs 429.2 (23 hits, 0.967, level 61, `17:55:27`, clean sheet), Windfury Weapon 519.1 vs 538.8 (32 hits, 0.963, same window). White Melee 468.7 vs 480.8 at 61 (424 hits, 0.975), 469.3 vs 483.3 at 62 (169, 0.971), 496.9 vs 504.3 at 63 (590, 0.985), though the `14:13` sheet has Rallying Cry of the Dragonslayer (+140 attack power the sim lacks), so the log should read higher there. Third log of the shaman in a row under the sim on Stormstrike (0.92 to 0.97), so the weapon check under Next step is still the thing to do.
- **Status**: open, first seen 2026-12-21, last updated 2026-12-30 (Dec 29 reads 0.967).

### Fixed-damage hits move with the mob's level around 60

- **Flag**: `Fiery Weapon (13897): raw` (NEW, 25 flags), and the same drift in `Cloud of Chained Essence (1300240) ticks: raw` (NEW), `Magma Totem (10581): raw`, `Flame Shock (10448) ticks: raw`, `Windfury Weapon (439440): raw`, `Earth Shock (10414): raw`, `Frost Shock (10473): raw` (NEW). Mob levels 58 to 62, our level 60.
- **Windows**: `111526_162618` 19:20 to 22:32 and `111626_123605` 14:35 to 16:21. Fiery Weapon (flat 40 in the sim) is 38 on every hit at level 58 (8 windows, 74 hits, ratio 0.96), 39 to 40 at 59 to 61 (ratio 1.00), and 42 on every hit at level 62 (5 windows, 59 hits, ratio 1.05), all at the same sheet. Cloud of Chained Essence (140 in the sim) is 138 at 58, 143 at 61 (14 hits) and 148 at 62 (9 hits). Magma Totem runs 0.98 to 1.01 at 56 to 60, 1.02 at 61 (81 hits) and 1.045 at 62 (98 hits, 95.0 vs 90.0 in `16:19:47`). Flame Shock ticks 1.02 at 56 to 61, 1.07 at 62 (59 hits). Frost Shock 600.5 vs 566.3 and Earth Shock 683.6 vs 593.2 at 62 (6 and 5 hits). Melee at level 62 does not move (0.97, 80 hits).
- **What we think**: the damage a hit does depends on the target's level, about 1 point or 2.5% a level on a flat 40, and the sim's hit doesn't. It would also explain the 1 to 3 less on dungeon mobs in "Dungeon mobs take about 2 less" (level 58 and below take less). Weak signal: level 62 mobs are few, and the sheet's Nature power is 16 over the sim's in 68 of these 84 windows (see the sheet finding), which adds about 1 to 2% on its own.
- **Next step**: collect level 58 to 63 hits of Fiery Weapon (flat 40) and the Chained Essence cloud (flat 140) against the same fight, then fit a per level factor and ask the user before changing `sim/core` damage. Check whether the ledger's older windows at levels above 60 show it too.
- **Nov 17 update**: `111626_123605` Nov 16 18:32 to 23:04 (49 windows) has the drift on the low side too, at levels 53 to 60. Level 54 in `22:46:40`: Magma Totem 88.1 vs 89.2 (51 hits, 0.99), Fiery Weapon 38 vs 40 (8 hits, 0.95), Cloud of Chained Essence 138 vs 140 (9 hits), Flame Shock ticks 86.3 vs 88.3 at 54 in `22:21:59`. At 55 to 60 the log is 1 to 2 above (Magma Totem 90 vs 89 in about 30 windows, Flame Shock ticks 93 vs 91 in about 25, Fire Nova 311 to 318 vs 308 to 310 in 11), the same size as the sheet's 16 Nature power gap would give on spells. It supports a per level factor, but doesn't settle it, and no level 62 mobs in these windows.
- **Nov 18 update**: `111726_171435` Nov 17 17:42 to 23:40 (61 windows run, mob levels 50 to 62) settles the shape, summed hits log vs sim by mob level. Magma Totem: 1.00 at 51 to 55, 1.01 at 59 and 60 (691 hits at 60), 1.022 at 61 (110 hits), 1.066 at 62 (36 hits, 96.7 vs 90.7). Flame Shock ticks: 1.02 at 52 to 60 (170 hits at 60), 1.03 at 61 (70), 1.06 at 62 (72 hits, 98.3 vs 92.6). Fire Nova: 1.01 at 55 and 60, 1.04 at 61, 1.06 at 62 (11 hits). Earth Shock: 1.014 at 59 and 60, 1.04 at 61, 1.06 at 62 (20 hits, 630.8 vs 594.4). Fiery Weapon 42.0 vs 40 on all 65 hits at 62, 38.0 at 56 (5 hits). Shadow Bolt 1.04 to 1.06 at 53 to 62 (no clear step, the oil's known gap). Windfury Weapon and Melee/Stormstrike climb the same way (1.01 at 60, 1.09 at 61 and 62), see the sheet finding. So fixed-damage hits step up about 2% a level from 60 to 62 on top of a flat 1 to 2% the spell power gap gives, and fall below the sim at 56 and under. Cloud of Chained Essence is 138 at 56, 139 at 57 and 143 at 61 (13 hits). `18:40:08` has 183.1 vs 140 at level 55 (13 hits, 140 to 280), two clouds at once like the 280 of Nov 16.
- **Nov 20 update**: `111926_175614` and `112026_111427` (36 windows run, 17 skipped under 50 attacks, levels 57 to 62), summed hits log vs sim by mob level. Magma Totem: 1.011 at 58 to 60 (1522 hits), 1.033 at 61 (232), 1.055 at 62 (192, 94.9 vs 90.0). Flame Shock ticks: 1.02 at 58 to 60, 1.041 at 61 (69), 1.061 at 62 (67, 99.3 vs 93.6). Fire Nova 1.015 at 60, 1.031 at 61, 1.075 at 62 (22 hits). Earth Shock 1.013 at 59 and 60, 1.077 at 62 (19 hits, 642.4 vs 596.6). Fiery Weapon 41 vs 40 at 61 and 62 (113 hits, 1.025). Windfury Weapon 1.024 at 59, 1.047 at 60, 1.094 at 61. Same shape as Nov 18: flat to 60, rising about 2% a level above it. `Grounded Electroshock (1315996)` (NEW, our proc) is 62 vs 60 at level 62 (5 hits), the same drift.
- **Nov 22 update**: `112126_201216` and `112226_113558` (45 windows run, 9 skipped under 50 attacks, levels 50 to 62), summed hits log vs sim by mob level. Magma Totem: 0.989 at 54 (118 hits), 1.007 to 1.010 at 58 to 60 (856 hits), 1.023 at 61 (27), 1.058 at 62 (24 hits, 95.2 vs 90.0 in `13:42:21`). Flame Shock ticks: 1.024 to 1.026 at 58 to 60 (240 hits), 1.032 at 61 (14), 1.074 at 62 (14 hits, 101 vs 94). Fire Nova 1.012 at 58, 1.039 at 61, 1.071 at 62 (6 hits). Earth Shock 1.011 to 1.015 at 58 and 59, 1.047 at 61, 1.068 at 62 (7 hits). Fiery Weapon 38.0 vs 40 at 54 (33 hits, 0.95), 42.0 vs 40 at 62 (22 hits, 1.05). Windfury Weapon 1.011 at 60, 1.10 at 61, 1.174 at 62 (15 hits). Cloud of Chained Essence 138 at 53 and 56, 143 at 61 (5 hits). Same shape as Nov 20, with the 62 step a little larger on Windfury Weapon and Melee.
- **Nov 25 update**: `112326_183423`, `112426_110702` and `112426_172127` (34 windows run, levels 55 to 63), flagged hits only, so few at 61 and above. Magma Totem 1.010 at 56 to 58 (53 hits), 0.989 at 60 (10 hits), 0.996 at 61 (20 hits, 90.3 vs 90.7). Flame Shock ticks 1.00 at 56, 1.02 at 55 and 58, 0.989 at 61 (11 hits). Windfury Weapon 1.033 at 58 (18 hits) and 1.056 at 63 (10 hits, 436.1 vs 412.8). No level 62 spell window, so the 62 step is not rechecked.
- **Nov 26 update**: `112526_195841` `22:00:52` (Alterac Valley NPCs): Flame Shock ticks 96.7 vs 93.5 at level 58 (6 hits, 1.034) and 98.3 vs 93.1 at 61 (6 hits, 1.056), Magma Totem 91 vs 90.5 at 58 and 60 (22 hits, 1.010). Same curve as before. No level 62 spell hits.
- **Nov 26 update, level 63**: `112626_185144` `19:27:04` (Vanndar Stormpike, level 63, 49s). Vanndar had Curse of the Elements, Curse of Recklessness, Faerie Fire, Sunder and Expose Armor from other players, but they change the hit's amount, not the raw field logcheck compares (spell amount/raw is 1.10 on him and 1.00 to 1.03 on the level 59 lieutenants, and raw is the same with or without each debuff). Raw vs the sim: Fiery Weapon 43 on all 8 hits (1.075, after 41 at 61 and 42 at 62), Magma Totem 98 vs 90 (6 hits, 1.09), Flame Shock ticks 100.1 vs 91.0 (14 hits, 1.10), Earth Shock 653 vs 590 (4 hits, 1.11), Fire Nova 341.5 vs about 308 (4 hits, 1.11). Physical runs higher: Melee 410 vs 337 (12 hits, 1.22), Stormstrike 438 vs 371 (1.18), Windfury Weapon 488 vs 417 (1.17), against 345 and 372 on the level 59 to 60 lieutenants in the same battleground. Level 61 Commanders Mortimer and Duffy: Magma Totem 91 to 92 (3 hits). So spells step about 2.5 to 3.5% a level from 60 to 63, and physical more. **Found by**: the audit and search (mob side).
- **Decision (2026-11-26)**: the user wants more data on mobs above level 60 before the sim gets a damage factor by mob level. Collect hits on level 61 to 63 mobs (melee and fixed-damage spells), then fit the factor and ask again.
- **Nov 28 update**: `112726_110830` Nov 27 18:50 to 22:11 (79 windows run, levels 56 to 62), summed hits log vs sim by mob level, flagged hits only. Magma Totem 1.010 at 58 to 59 (1446 hits), 1.005 at 60 (762), 1.023 at 61 (469), 1.046 at 62 (165). Flame Shock ticks 1.025 at 59 (197), 1.021 at 60 (225), 1.046 at 61 (243), 1.076 at 62 (84). Earth Shock 1.014 at 60 (12), 1.048 at 61 (24), 1.076 at 62 (14). Fire Nova 1.042 at 61 (79), 1.049 at 62 (43). Cloud of Chained Essence 1.024 at 61 (26), 1.05 at 62 (9). Same curve as Nov 18 to 26, so more data above 60, still no factor. The level 56 and 57 Magma Totem and Fire Nova rows at 0.6 (`20:34:38`, Mindless Undead) are the known Fire trait.
- **Nov 30 update, levels 61 to 63**: `112926_184708` (Nov 29, 7 windows run) and `113026_185928` (Nov 30, 2 windows run), flagged hits only. Level 61: Magma Totem 1.02 (33 hits), Flame Shock ticks 1.02 (46 hits), Melee 467.2 vs 432.9 (21 hits, 1.08). Level 62: Magma Totem 1.054 and 1.064 (42 hits, 95.5 vs 90.6 in `20:46:35`), Flame Shock ticks 1.05 to 1.09 (37 hits). Level 63 (BG, like Vanndar): Magma Totem 99.4 vs 91.0 (51 hits, 1.09), Flame Shock ticks 106.4 vs 96.2 (43 hits, 1.11), Earth Shock 658.7 vs 601.0 (7 hits, 1.10), Stormstrike 452.7 vs 414.3 (7 hits, 1.09), Melee 462 to 465 vs 407 to 411 (31 hits, 1.13), Windfury Weapon 571 to 624 vs 503 to 547 (23 hits, 1.14). It matches the Nov 26 curve (spells 1.09 to 1.11 at 63, physical higher). The sheet gap in these windows is only +0.2 to +0.5 Nature power, so the sheet doesn't explain it.
- **Dec 1 update**: `113026_185928` (Nov 30, 14 windows) and `120126_102450` (Dec 1), flagged hits only, summed log vs sim by mob level. Magma Totem 1.010 at 58 (321 hits), 1.003 at 59 (374), 1.007 at 60 (261), 1.020 at 61 (348), 1.058 at 62 (129), 1.095 at 63 (27). Flame Shock ticks 1.031 at 58, 1.023 at 60, 1.034 at 61 (245), 1.058 at 62 (215), 1.094 at 63 (46). Earth Shock 1.009 at 60 (29), 1.035 at 61 (60), 1.058 at 62 (11), 1.093 at 63 (6). Fire Nova 1.019 at 60 (70), 1.032 at 61 (38), 1.068 at 62 (12). Cloud of Chained Essence 1.025 at 61 (18). Same curve as before, and the biggest sample yet at 61 and 62.
- **Dec 9 update, melee by mob level** (an audit of the user's white swings, Nov 5 to Dec 1, with the log's attack power field corrected, notes.md All classes; 20,597 clean two-hander swings, raw over the predicted raw): 0.999 at 60 (1099 hits), 1.025 ± 0.003 at 61 (466), 1.051 ± 0.004 at 62 (185), 1.085 ± 0.007 at 63 (66), with the player at 60. While leveling, mobs 1 to 3 levels above the player show nothing (1.000, 1108 hits), so it follows the mob's level above 60, not the gap. The same curve as the spells above. By the player's level (from the threat files' level, Nov 12 to 13): player 59 against a level 60 mob 1.001 ± 0.004 (95 hits) and against 61 1.026 ± 0.009 (42), the same as player 60 against 61 (1.026 ± 0.003, 386); players 50 to 58 against mobs up to 60 stay at 0.99 to 1.01. So it is the mob's own level above 60, whatever the player's. wowsims/forever has no such factor either (its attack table's damage multiplier is 1 at every level). Scripts: the session's scratchpad sbf_audit/audit/a_*.py (not kept).
- **Decision (2026-12-09)**: the user waits for raid logs before the sim gets the factor: check whether it holds inside raids (level 63 bosses, raid trash at 61 to 62), melee and fixed-damage spells, then ask again.
- **Dec 12 update, raid logs and the level 63 step shrinks**: `121126_131423` and `121126_221953` (Dec 11 to 12, 100+ windows run, spells and melee), flagged hits only. Inside the raid: Onyxia (level 63, 12 fights, `121126_131423` `20:31:27`) has Flame Shock ticks 0.999 (200 hits), Magma Totem 1.009 (172), Earth Shock 0.999 (50) log over sim, so no step at all on a raid boss. Dungeon level 63 mobs (Amethrax `23:10:52`, Broodweaver Arrax and Khalith `00:35:10`, Well of Sorrow `01:07:12`) give Magma Totem 1.013 to 1.032 (about 620 hits), Flame Shock ticks 1.035 to 1.089 (about 500), Earth Shock 1.035 to 1.051 (84). At 61 (Magma Totem 0.97 to 0.99, about 3400 hits) and 62 (1.01 to 1.05, 270) the same windows sit lower than the Nov curve (1.02 at 61, 1.06 at 62, 1.09 at 63). Melee on level 61 to 63 mobs is 0.94 to 0.95 log over sim (about 500 hits), not the 1.025 to 1.085 of Dec 9. The sim's own hit moved (Magma Totem 95.9 at 61, was 90.7 on Nov 26) with the user's new gear, so the baseline differs, and the build changed to 71346 on Dec 9. The step from 61 to 63 is now about 3 to 5 percent on spells instead of 7 to 8, and zero on Onyxia. So the factor may be a dungeon and battleground thing, or smaller since build 71346. The `15:2x` to `15:46` windows of Dec 11 (Blackrock Spire, level 60 to 62) read 1.12 to 1.22 on everything, the sheet gap (Nature power -97, Rallying Cry of the Dragonslayer and other buffs the sim lacks) explains that, not the level.
- **Dec 21 update**: `122026_181310` (Dec 20, build 71542), flagged hits only. The step is not there: Magma Totem 100.9 vs 102.7 at 61 (505 hits, 0.98) and 102.4 vs 102.8 at 63 (158 hits, 1.00, `20:41:18`), Flame Shock ticks 133.0 vs 135.0 at 61 (105 hits, 0.985), Fire Nova 441.5 vs 440.8 at 63 (38 hits) and 436.1 vs 437.3 at 63 (149 hits, `21:47:31`), Earth Shock 797.3 vs 797.0 at 63 (22 hits). Only Flame Shock ticks read high at 63 (137.0 vs 130.1, 284 hits, `22:11:57`, 1.053). The sim's Magma Totem is now about 102 where it was 90 in November, so these rows are no longer on the same base as the Nov 18 to Dec 12 numbers.
- **Dec 23 update**: `122226_121949` (Dec 22, build 71542), the `16:28:13 to 17:32:37` window (2,949 attacks, sheet gap only +1.2 Nature power), summed log over sim by mob level. Magma Totem 1.069 at 60 (47 hits, 101.1 vs 94.6), 1.024 at 61 (451), 1.053 at 62 (115), 1.060 at 63 (301). Flame Shock ticks 1.110 at 61 (126), 1.109 at 62 (62), 1.086 at 63 (215). Fire Nova 1.081 at 60 (19), 1.049 at 61 (103), 1.039 at 62 (14), 1.042 at 63 (62). Earth Shock 1.09 at 60 (5), 1.053 at 61 (34), 1.072 at 62 (14), 1.056 at 63 (35). The rows sit 2 to 11 percent over the sim at every level from 60 to 63 with no step between levels, so this window doesn't show the level curve. The sim's own Magma Totem is 94.6 here (it was 102 on Dec 20), because the sheet's spell power is lower in these exports. The log's Magma Totem floor also climbs inside the window (92 to 94 at `16:10` to `16:30`, 98 to 99 at `16:40`, 100 to 101 from `17:00`), the same kind of base shift as the one under "Build 71542" in Watching, so the level 60 versus 63 comparison here is mixed up with it.
- **Dec 28 update**: `122726_190513` (Dec 27, build 1.60.1, a Shaman at level 63, 29 windows), summed log over sim by mob level, flagged hits only. The step is back after the flat Dec 20 and 22 windows: Flame Shock ticks 1.004 at 61 (190 hits), 1.093 at 62 (53), 1.114 at 63 (417, 134.5 vs 120.7). Magma Totem 0.986 at 61 (661), 1.017 at 62 (162), 1.073 at 63 (734, 104.7 vs 97.6). Fire Nova 1.018 at 61 (60), 1.062 at 63 (128). Earth Shock 1.085 at 63 (43). Flame Lash and Lightning Shield at 63 are flat (0.996 and 0.995). Melee at 63 is 0.988 (238 hits). Windfury Weapon 1.093 at 61 (17) and 1.047 at 63 (39). So the level 63 rise (Nov curve 1.09 to 1.11) shows again on spells but not on melee.
- **Dec 30 update**: `122926_130621` (Dec 29, build 1.60.1), log over sim by mob level. `14:13:02 to 17:47:35` (sheet has Rallying Cry, Nature power 80 over the sim's): Magma Totem 1.022 at 61 (1097 hits), 1.047 at 62 (343), 1.045 at 63 (695), Flame Shock ticks 1.088 (282), 1.113 (116), 1.103 (558), Fire Nova 1.050 (237), 1.058 (67), 1.048 (144), Earth Shock 1.062 (99), 1.053 (47), 1.056 (144). A step from 61 to 62 on Magma Totem only, none from 62 to 63. `17:55:27 to 18:12:50` (clean sheet, Nature power +0.5) reads under the sim: Magma Totem 0.977 at 61 (104 hits) and 0.994 at 62 (56), Flame Shock ticks 0.972 at 61 (54), Fire Nova 0.984 (22), Lightning Shield 0.978 (11). So the 2 to 10 percent over in the `14:13` window follows the sheet gap, and the clean window shows no level curve (only 0.977 to 0.994 from 61 to 62, 160 hits). Same as Dec 20 to 23: the level step is not seen once the sheet is clean.
- **Jan 2 update**: `010227_112855` (`12:01:25 to 12:27:20`, Rallying Cry up) reads Flame Shock ticks 1.078 and Magma Totem 1.03 over the sim at mob levels 37 to 44, the same size as the 61 to 63 windows with Rallying Cry on Dec 27 and 29 (Flame Shock 1.09 to 1.11, Magma Totem 1.02 to 1.05). The gap is there with no mob above level 44, so at least part of the "step" in those windows is the buff's missing spell power (see the sheet finding), not the mob's level. The clean Dec 29 `17:55:27` window (no Rallying Cry) stays the better test of a level curve.
- **Status**: open, first seen 2026-11-16, last updated 2027-01-02 (Dec 29: no level curve in the clean window).

### Fiery Weapon rounding

- **Flag**: `Fiery Weapon (13897): amount` (11 windows plus 7 all-levels), `absorb` 1 of 5, `other` 3 of 7.
- **Windows**: `amount` rounds up on 1 to 4 of 4 to 13 hits, mostly at level 61 (the log's hit is 40.0 to 40.7 vs the sim's flat 40.0). Magma Totem rounds up the same way (the log's hit 90.6 to 90.99 vs the sim's 90.19, 46 of 59 and 34 of 41 hits).
- **What we think**: the 16 spell power the sim lacks (see the sheet finding) or the level effect above, not a separate mechanic.
- **Next step**: recheck `amount` after the sheet gap is found.
- **Status**: open, first seen 2026-11-16, last updated 2026-11-26. The partial and immune flags are in `known.json` (see Done).

### Shadow Oil's Shadow Bolt hits about 11 harder than the sim

- **Flag**: `Shadow Bolt (350026): raw`, levels 57 to 60.
- **Windows**: `111326_101810` (after the 2026-11-13 fix): 129.7 vs the sim's 118.6 (6 hits), 129.8 vs 118.6 (8), 128.9 vs 118.2 (10).
- **What we think**: the sim gives 63 to 71 plus 0.56 of spell power (`shadowOilDamageRange` in `sim/core/consumes.go`), from client 70338 with scaling capped at level 17. The log's 122 to 140 needs about 11 more: a higher base, a bigger coefficient, or scaling past 17.
- **Next step**: more hits, and read 350026's SpellEffect and SpellLevels in the latest client tables.
- **Dec 23 update**: `122226_121949` `16:28:13 to 17:32:37` (Dec 22): Shadow Bolt (350026) raw 298.0 vs the sim's 229.3 at level 61 (20 hits, 1.30) and 306.8 vs 224.1 at 62 (6 hits, 1.37). The gap is far bigger than the 1.09 of Nov 13, so it isn't only the base. The sim's value is 229 to 224 against 118 in November, so spell power or the oil's coefficient changed in between. The log's range (277 to 348) is wide for a hit that had a flat 63 to 71 base.
- **Dec 27 update**: that Dec 22 log came before the Dec 22 hotfix reached the realm (US go-live between 06:32 and 18:48 UTC Dec 22, at the weekly reset; client 71542), which took the bolt's 0.56 spell power coefficient away. Forever's Warcraft Logs from Dec 23 on: 384 hits, a slope of 0.004 [-0.001, 0.024] on spell power, intercept 65.7, all in 63 to 71. The sim gives it none under Forever since 2026-12-27 (user ruling; `registerShadowOil` in `sim/core/consumes.go`), so the next log should read flat 63 to 71 on both sides.
- **Status**: open, first seen 2026-11-13, last updated 2026-12-27.

### Dungeon mobs take about 2 less spell damage per hit

- **Flag**: `Flame Shock (8050/8053/10447)` ticks and direct `raw`, `Lightning Shield (26365..26369): raw`, `Earth Shock (8045): raw`, only in dungeon windows.
- **Windows**: Nov 5-8 dungeon runs (Wailing Caverns, Shadowfang Keep, Razorfen Kraul, Gnomeregan): Flame Shock rank 2 ticks 12 to 10, rank 4 ticks 26 to 24, direct 54 to 52 and 101 to 99, orbs 24 to 22-23. Open world mobs of the same level, same hour: full damage.
- **What we think**: a per-mob trait, not per dungeon or time. 54 of 135 even-level dungeon mobs, 0 of 144 odd-level dungeon mobs and 5 of 739 world mobs. Same sheet spell power and auras. Guess: a hidden per-mob resistance (but see Maraudon below: a flat 2 off Physical too). See the Need to Verify item under "All classes".
- **Window** `WoWCombatLog-110926_151906.txt 23:11:05-23:26:03` (Uldaman): every level 43 mob (Stonevault Brawler and Geomancer, Earthen Rocksmasher and Sculptor, Deadly Cleft Scorpid, Shadowforge Archaeologist and Darkcaster) takes 2 less: Magma Totem 51 to 52 (157 hits) vs 53 to 54, Flametongue Attack 72 vs 74, Fire Nova 189.8 vs 191 to 192. Level 42 and 44 mobs hit by the same Magma tick take full damage. So odd-level dungeon mobs have it too.
- **Window** `WoWCombatLog-110926_151906.txt 23:51:48-23:55:38`: level 47 mobs take about 1 less than level 44 and 45 in the same window: Magma Totem 52 (15 hits) vs the sim's 53, Flame Shock ticks 46.3 vs 47, Flametongue Attack 73.2 vs 74.0. Smaller than 2, so maybe only some of them have it.
- **Window** `WoWCombatLog-111026_075640.txt 20:06:50` and `21:02:11` (Maraudon, 2908 and 2748 attacks): odd-level mobs take 2 less again. Magma Totem 51 vs the sim's 53 (323 hits), Flametongue Attack 78 to 79 vs 80 at levels 45 and 47, Flame Shock ticks 44.7 to 45 vs 46, Farraki Enforcement 292 vs 294 (13 hits). On those mobs Lightning Shield equals the sim, because the +2 of "Spell hits run about 6 spell power above the sim" cancels it. Farraki Enforcement is Physical, and 2 off 294 is the same 2 as off Magma Totem's 53, so it looks like a flat 2 less damage taken on every school, not a resistance (a resistance would take a share, and none off Physical).
- **Window** `WoWCombatLog-111126_095013.txt` Nov 11 10:37 to Nov 12 07:17 (Nov 12 audit): the same 2 to 3 less turns up at levels 47 to 55 on spells, mostly in what looks like open world fights (10:37 to 11:48 has Overlord Mok'Morokk, a Dustwallow Marsh mob, zones not checked). Magma Totem 52.0 vs the sim's 54.0 in 13 windows (30 to 37 hits each), Lightning Shield (26370) 172 to 173 vs 174 to 176 in 24 windows, Flame Shock (10448) ticks 68 to 69 vs 70 to 71 in 6, Searing Totem (10435) 37.1 vs 40.0 and 38.2 vs 39.9 in 13, Flametongue Attack 84.8 to 85.1 vs 87.6 to 88.0, Lightning Bolt (15207) 342 to 345 vs 346 to 350 in 12, Earth Shock (10413) 411 to 415 vs 415 to 417 in 6. The sheet's Nature power was 0.6 to 1.5 over the sim's in those windows, which is too small for all of it. If a flat 2 off every hit holds at these levels, it isn't a dungeon trait.
- **Window** `WoWCombatLog-111226_132121.txt` Nov 12 13:52 to 18:10 (about 20 windows, levels 55 to 59): Lightning Shield (26363) 218.2 vs the sim's 220.1 (33 hits), 224 vs 225.1, 227.4 vs 228.2, Magma Totem (10581) 72.0 vs 74.0 (29 hits), 74.0 vs 74.5, 75.0 vs 76.0 (36 hits), Lightning Bolt (15208) 388.2 vs 391.4 (26 hits), 409.5 vs 413.3, 420.1 vs 429.9. Still 1 to 3 less on every school.
- **Window** `WoWCombatLog-111326_101810.txt` Nov 13 11:29 to 12:39 (tables 70938): Magma Totem 75 vs 76.0 in 8 windows, so still 1 less (it rounds up on 9 to 23 of 13 to 30 hits, the log's hit 76.4 to 76.9 vs the sim's 76.05, so it may be spell power). The other schools run above the sim there (Lightning Shield 238 vs 233, Lightning Bolt 440 vs 426, Earth Shock 435 vs 426), which fits the sheet's Nature power being 16.5 over the sim's (see the AP finding below), so the -2 is hidden by the spell power gap.
- **Next step**: check the unfiltered logs for those mob GUIDs. Then Flame Shock a dungeon trash mob and an open world mob of the same level, 30 ticks each.
- **Status**: open, first seen 2026-11-08, last updated 2026-11-13.

### Maelstrom Weapon cut at 4 stacks may not be linear

- **Flag**: none (from the cast times, not logcheck).
- **Windows**: Nov 9 21:49 to 23:30 at 5/5: Lightning Bolt at 4 stacks took 0.52 sec avg in 13 casts (0.43 to 0.71, most 0.50 to 0.51). The sim gives 0.30 (80% off). At 4/5 with 4 stacks 0.48 (4 casts) vs the sim's 0.54, at 3/5 0.82 (2) vs 0.78.
- **Per cast** (2026-11-10): there's no 0.5 sec floor. At 4/5, 26 bolts at 5 stacks took 0.21 to 0.47 sec (avg 0.31). At 5/5, 4 stacks took 0.50 to 0.51 on 10 of 13 casts, one bolt at 3 stacks took 1.01 and one at 2 stacks 1.50. Those fit 0.5 sec per stack short of 5 at 5/5. Ranks 2 to 4 fit the sim's straight line.
- **What we think**: 5 stacks fit the sim exactly, but 4 stacks at 5/5 cut 67%, not 80%. Maybe the stack count at cast start is off by one in our reading, or the cut isn't linear in stacks. It matters little since we cast at 5 stacks.
- **Next step**: count more 2 to 4 stack casts in new logs before changing anything (`mw/cast.py` in the scratch dir did it, worth moving into `tools/combat_log/`).
- **Nov 26 update**: found by search (timing). `112526_195841` `22:00:05.8`: one Lightning Bolt at 4 stacks took 0.429s with Warchief's Blessing (15% haste), so 0.49s unhasted. That fits the 0.5s per missing stack reading. The sim's 80% cut gives about 0.26s.
- **Status**: open, first seen 2026-11-09, last updated 2026-11-26.

### Earth Shock is never partly resisted once it lands

- **Flag**: `Earth Shock (8045/8046/10412)`: `resisted` on landed hits.
- **Windows**: Nov 5-8 on Nature-resistant mobs. Earth Shock had 77 whole hits, 0 partial and 31 RESIST, while Lightning Shield orbs on the same mobs were partly resisted 60 of 63. Druid of the Fang alone: 57 whole, 0 partial, 27 RESIST, orbs 31 of 31 partial.
- **What we think**: the sim gives a landed binary spell a partial roll (`sim/core/spell_resistances.go`, `sim/shaman/earth_shock.go`). The October beta serpents (6 landed, all partial) disagree, so live may have changed.
- **Next step**: the user's ruling (2026-11-08) is to keep monitoring. Count Earth Shock partials on resistant mobs in each new log.
- **Nov 20 update**: Blackwing Lair Chromatic mobs show it again, now with a high Nature resist. `111926_175614 23:23:28-23:25:09`: Earth Shock `miss` (RESIST) 5 of 7 on Chromatic Elite Guards at level 59 (the sim gives 0.7%), and `Grounded Electroshock (1315996)` partial 7 of 7 landed on the same mobs. `112026_111427 15:53:34-16:01:48`: Earth Shock RESIST 3 of 7 at level 62 (sim 1.5%): Chromatic Whelp, Dragonspawn and Gyth. These are Nature-resistant mobs, logcheck's mob has no resist, so the rates don't tell us whether landed hits can be partial. Nothing to change.
- **Status**: open, first seen 2026-11-08, last updated 2026-11-20.

### Thorns on us hits for 30, the sim's rank 6 is 18

- **Found by**: search (spells and auras), level 60 mobs in Alterac Valley.
- **Windows**: `112526_195841` 20:16 to 20:47: a druid's Thorns (9910, rank 6) on us dealt 30 raw on all 19 hits (27 to 31 after resists).
- **What we think**: the sim's Forever Thorns rank 6 is a flat 18 with no Improved Thorns (`ThornsAura` and `foreverThornsDamage` in `sim/core/buffs.go`, from the 2026-10-08 beta build). 30 is 1.67x. The caster's talents or spell power may scale it, or Forever raised it again. It only matters where the sim gives us Thorns as a raid buff.
- **Next step**: read Thorns 9910 in the newest client tables (SpellEffect base points and bonus coefficient), and look for Thorns hits from other druids in the logs.
- **Status**: open, first seen 2026-11-26.

### Build 71139 changed two world buffs

- **Found by**: search (build changes), 71091 to 71139 (the Nov 26 log and history).
- **What changed**: Fengus' Ferocity's spell damage and healing effects went from 230 to 115 (`1304759` effects 2 and 3, aura 13 and 135, and the dummy twins in `22817`). Its 200 AP stays. Sayge's Dark Fortune of Damage (`23768`) lost its aura 79 (+10% damage done) and is now a dummy aura. Every world buff also got a new flag (SpellMisc Attributes_6 2048), likely the "no effect in a raid instance" mark.
- **What the sim does**: `sim/core/buffs.go` Fengus' Ferocity gives 200 AP and 200 ranged AP and no spell damage. Sayge's Damage multiplies all damage by 1.10. The `ForeverRaidInstance` comment says no spell attribute marks the raid rule, which the new flag may now do.
- **Next step**: when a log has us with Fengus or Sayge's Damage, read which spell ID lands and whether spell hits rise (Fengus) or damage rises 10% (Sayge), then update the sim. Not in the Nov 26 log.
- **Status**: open, first seen 2026-11-26.

### Stormstrike is cast again before its 8 sec cooldown in 7.5% of casts

- **Found by**: search (timing).
- **Windows**: `112626_185144` and `112726_110830` together (Nov 26 19:24 to Nov 27 19:35): 1369 Stormstrike casts by us, 103 came before 7.9 sec after the previous one (gaps 1.5 to 7.6, most 3 to 6). Examples: `11/26 19:25:13.568` then `19:25:15.071` (1.5 sec), `20:43:00.409` then `20:43:04.113` (3.7), `19:26:02.072` then `19:26:05.623` (3.55). The other 1266 gaps are 8.0 or more (524 of them 8 to 9). Every cast has the 8 sec cooldown as its floor otherwise, and the sim has it as a hard 8 sec (`sim/shaman/stormstrike.go`).
- **What we think**: something resets or shortens the cooldown on the server. It is not the previous hit's result (hit 8.8% early, dodge 8.6%, parry 5.6%), not a Lightning Bolt, Earth Shock or Maelstrom Weapon proc in the gap (they show as often in long gaps), and not Improved Stormstrike. A target kill or a mob switch in the gap may be it (the 1.5 sec case ends in a kill), unchecked. Other timings match the sim: Earth Shock 5.96 sec, Fire Nova 9.98, Blood Fury 119.99, Rage of the Farseer 179.99, Totemic Call 30.0, Blood Fury 15.0 sec and Rage of the Farseer 25.0 sec aura.
- **Next step**: for each early cast, list what the previous Stormstrike's target did and whether we switched target. If it is a reset, count how often it saves a Stormstrike and propose it as a sim mechanic (needs the user's go).
- **Nov 28 update**: `112726_110830` after 19:35 (the new windows, 444 casts): 50 came before 7.9 sec after the previous one (11%, gaps 1.6 to 5.6 at the low end), so it is not rarer than the 7.5% before. Same cause open.
- **Status**: open, first seen 2026-11-27, last updated 2026-11-28.

### Flame Lash hits 3 times harder on Blackhand, Bloodaxe and Firebrand mobs

- **Flag**: `Flame Lash (27655): raw` (NEW), levels 54 to 63. Found by the audit (windows `121126_131423` `14:48` to `15:46`, `120926_212011` `23:34:25`).
- **Windows**: our Flame Lash (Heart of Wyrmthalak) has 534 hits in `121126_131423` and `121126_221953`. 40 of them have a raw of 300 to 554 (non-crit 376 to 554, crits amount 1.5 times the raw), all on Blackhand, Bloodaxe and Firebrand mobs (Blackhand Elite 7 of 7 hits, Assassin 5 of 5, Bloodaxe Evoker 4 of 4, Iron Guard 4 of 4, Firebrand Grunt 3 of 3...). Every other target, about 490 hits, is 109 to 184 and averages 138 to 147 against the sim's 112 to 168 (140). Another player's Flame Lash on a Scarshield Legionnaire also showed raw 472 (`14:48:14.958`). The Dec 9 `23:34` window (level 61, 6 hits, 419 avg) is the same kind.
- **What we think**: not the level scaling and not the sim's roll. Some Blackrock Spire mobs take about 3.3 times the fixed Fire damage (a vulnerability the server gives these mobs, or a debuff on them we didn't find in the aura list). It only moves the sim when it fights those mobs, and the sim's mob has no such trait.
- **Next step**: read the SPELL_AURA_APPLIED list on a Blackhand Elite at the time of a big hit (`14:48` to `15:44` Dec 11) for a Fire vulnerability, and check whether Magma Totem or Fiery Weapon also hit 3 times harder on the same mobs (the Magma Totem raw reads 108 vs 95 in `15:37:55`, only 1.14).
- **Dec 28 update**: `122726_190513` `20:29:27` (Dec 27, level 62) has it again: 6 hits averaging 317.8 (range 120 to 492) against the sim's 139.9. At level 63 in `21:22:44` it is normal (49 hits, 139.9 vs 140.4).
- **Status**: open, first seen 2026-12-12, last updated 2026-12-28.

## logcheck issues

### Sheet Attack power far from the sim's on some exports

- **Flag**: `sheet` (Attack power), and `Melee: raw` in the same windows.
- **Windows**: `111126_095013`, sheet vs sim: `10:37-10:54` 1300 vs 610, `23:15-23:47` 1465 to 1508 vs 709 to 714, `00:26-01:04` 1476 vs 733, `03:08-03:43` 1412 to 1505 vs 647 to 720 (Shadow Oil and Flametongue, Ghost Wolf in the export's buffs on most). The other way: `19:21-19:31` sheet 732 vs sim 1337, `07:33-07:41` 869 to 988 vs 1479 to 1570 (Rockbiter, the sim adds its AP and the export doesn't have it). Logged AP in the fights is 1318 to 2311, over the sheet in most. `Melee: raw` 501 vs 317 in `23:15-23:19`, and 506 vs 318 in `03:08-03:16`, but 347 vs 334 in `10:37-10:54`.
- **What we think**: an AP source in the sheet that `buffAuras` in `tools/logcheck/buffs.go` doesn't read (about 700 to 800 AP, up in some exports only), or the export reading the sheet before an AP aura applies. Not found. It skews the Melee rows in the windows listed, not the spells.
- **Nov 13 update**: `111226_132121` Nov 12 13:52 to 18:10 (19 windows) sheet AP is 80 to 109 over the sim's, `111226_230324` `04:36-04:57` (5 windows) 1532 vs 786 (-746, Health -300 too, buffs up: Authority, Well Fed, Strength of Earth), and `111326_101810` `11:44`, `11:45`, `11:47` (+78), `12:22` to `12:35` (+60 to +76) the other way. `11:29-11:43` fits (815 vs 815), but its Nature power is 109 vs 92.5 (-16.5), which fits Lightning Shield 238 vs 233, Lightning Bolt 440 vs 426 and Earth Shock 435 vs 426. Melee raw in `111326_101810` runs +4% to +15% over the sim in 20 windows (like 372 vs 324 at `11:45`, 374 vs 337 at `12:03`, 391 vs 359 at `12:07`, 424 vs 401 at `12:32`), though Stormstrike fits there.
- **Next step**: for the 23:15, 03:08 and Nov 13 04:36 exports, list the auras up on us from the log and the sheet's AP rows (`Export.lua`), then find the one that adds the 700 to 800. For `11:29`, find the +16.5 Nature power (an elixir or buff `buffAuras` doesn't read).
- **Nov 16 update**: `111526_162618` and `111626_123605` (84 windows run, 63 skipped under 50 attacks): the sheet's Nature power is 16 over the sim's (+15.7 to +16.5) in 68 windows and fits in 16 (like `111626 15:15` and `15:52`, +1.5). AP is within 60 in all but 5 windows (+124 at `19:02:49`, +126 at `19:30:26`, +699 at `19:58:20`, -92 at `22:13:51`, +254 at `16:19:28`). `Melee: raw` is 1.04x the sim at level 60 and below on Nov 15 (42 windows, 491 hits) and 1.06x on Nov 16 (21 windows, 218 hits), so the Nov 13 gap stays. The +16 Nature power is the same one as in `111326_101810 11:29` and probably an item or buff `buffAuras` doesn't read.
- **Nov 17 update**: `111626_123605` Nov 16 18:32 to 23:04 (49 windows run, 28 skipped under 50 attacks): the sheet's Nature power is 16 to 17 over the sim's in 39 windows (-16.70 in 24, -15.70 in 15) and fits in 6 (+1.2 to +2.3). AP is within 15 in all but `18:57:04` (-110) and `22:25:09` (-80). `Melee: raw` is 1.04x to 1.12x the sim in 30 windows (like 414.9 vs 374.8 at `19:11:07`, 467.3 vs 396.9 at `18:58:57`), so the Nov 13 gap stays.
- **Nov 18 update**: `111726_171435` Nov 17 (61 windows run): sheet AP is within 4 of the sim's in every window the digest lists (-1 to -4) and Nature power is 17 over in the windows with a Mageblood export, yet `Melee: raw` is still high: 1.03 to 1.05x at levels 55 to 60 (8 to 78 hits a level), 1.06 at 54 (54 hits), 1.07 to 1.11 at 50 to 53 (few hits), 1.09 at 61 (73 hits) and 1.13 at 62 (66 hits, 383.4 vs 340.4). So the gap is not AP. It looks level shaped like the fixed-damage drift above, plus a flat 3 to 5%. Windfury Weapon raw 1.01 at 60, 1.09 at 61 and 62 (52 hits at 62). Next step stays: pin the melee gap with `tools/combat_log/` once the level shape is known.
- **Nov 22 update**: `112226_113558` (37 windows run, 9 skipped) and `112126_201216` (8 windows): every window has the sheet flag, the Nature power gap is -16.5 as before (`11:53:19`), and sheet AP is within 7 of the sim's in the morning, -53 to -59 in the afternoon (`13:08` to `13:42`, -165 at `13:28`), +113 at `112126 20:42`. `Melee: raw` is 1.05x at levels 60 and below on Nov 21 (40 hits), 1.25x in the Nov 22 morning (164 hits, 355.3 vs 283.8) and 1.11x in the afternoon (180 hits, 398.0 vs 360.0), 1.17x at 61 and 62 (53 hits). The morning sim average is low because its Melee range starts at 41 (`11:53:19`, `12:04:35`, `12:08`: sim avg 125 to 217 vs the log's 336 to 371), a weak weapon the sim swings far more than the log did, in windows the trinket and weapon swap `change` flags cover. Stormstrike fits there (0.99x, 30 hits), so it isn't the AP. Not pinned, only the weapon mix is a guess.
- **Nov 25 update**: all 34 windows run have the sheet flag. Nature power is within +1.2 to +2.3 of the sim's in 26 windows and -13.6 to -16.6 in 5, Attack power is within 3 in most (-80 in 2, -16 in 1). `Melee: raw` is 1.04 to 1.06x at 57 and 58 (124 hits), 0.98x at 59 (20 hits), 1.08x at 61 (30 hits), 1.07x at 63 (12 hits). The Nov 22 morning 1.25x does not come back.
- **Nov 26 update**: `112626_185144` `19:27:04` (Vanndar, sheet read with the fishing pole and other trinkets, which the check now uses): every stat matches except Nature power, 143 on the sheet vs 143.6 in the sim. That's the same small sim-over gap as the +1.2 to +2.3 of Nov 25, likely a fractional spell power source the game floors.
- **Nov 28 update**: `112726_110830` Nov 27 18:50 to 22:11 (79 windows run, 34 skipped under 50 attacks): every window has the sheet flag with Nature power 22 to 23 over the sim's. `Melee: raw` is 1.09 to 1.23 over at levels 58 to 61 (86 to 93 hits per level) and 1.30 at 62, Stormstrike 1.13 to 1.19 and Windfury Weapon 1.10 to 1.12. The same sheet and Attack power gap as before, no new cause.
- **Nov 30 update**: `112926_184708` and `113026_185928` (9 windows run): every window has the sheet flag, Nature power +0.20 to +0.50 over the sim's, nothing else.
- **Dec 23 update**: `122226_121949` `17:46:15 to 17:47:03` (Dec 22): the sheet check says Attack power -156 and Nature power -84.7 with Rallying Cry of the Dragonslayer (22888) up, a buff logcheck gives no stats. White Melee raw 478.6 vs 395.0 (13 hits, 1.21) and Windfury Weapon 562.8 vs 493.3 (9 hits, 1.14) in that window are that buff, not the sim. The `16:06:37` window (same buff, Attack power -136, Nature -79.3) also reads Flame Shock ticks 1.08 and Magma Totem 1.04 at level 62.
- **Dec 29 update**: `122726_190513` (Dec 27, build 1.60.1, level 60 Orc Shaman Player-6940-0038ED1A, 29 windows run on Dec 28, 22 with the sheet flag). With Rallying Cry of the Dragonslayer (22888) up (`20:19`, `22:14`, `23:09` to `23:27`) the sheet says Attack power -136 to -159 and melee crit -10 (one `23:12` window -19), the same buff logcheck gives no stats. Without it (`20:21` to `22:01`) it is Attack power -20 to -23 and melee crit -1.95, except `20:48` and `20:53` at -10.95 crit with no Rallying Cry in the report. Magical Awareness (1297774) is in the no-stats list of every window, so it is not what separates them. The crit gap in those two windows is unexplained, probably another buff logcheck gives no stats. Nature power was +0 to -79 (the -79 only with Rallying Cry). `Melee: raw` and `Windfury Weapon: raw` read 0.95 to 1.11 and 1.04 to 1.09 of the sim (`20:29`, `23:12`, `23:16`), which fits the Attack power gap.
- **Jan 2 update**: `010227_112855` (Player-6940-0038ED1A, client tables 1.60.1.71619, `12:01:25 to 12:27:20`, mobs level 37 to 44, 26 minutes, 28 gear swaps). Rallying Cry of the Dragonslayer (22888) is up again and the sheet says Attack power -140, melee crit -10, spell crit -10, Nature power -79.4, the same gap as Dec 22 and Dec 27. Flagged rows read over the sim by about the spell power and attack power the buff adds: Flame Shock ticks 114 vs 105.7 (69 hits, every tick 114, ratio 1.078, about 0.10 a spell power), Flame Shock direct 382 to 385 vs 363 to 366 (14 hits), Magma Totem 96 vs 93.2 (22 hits, 1.03, about 0.035 a spell power), Windfury Weapon 537.5 vs 501.0 (17 hits at level 39, 1.07). The log's own stat lines show SP 254 (AP 1728 or 1928), so the extra is not in the logged SP field. The sim's Rallying Cry (`ApplyRallyingCryOfTheDragonslayer` in `sim/core/buffs.go`) gives 10 spell crit, 5 melee crit and 140 AP, so the sheet suggests Forever's version also gives 10 melee crit and about 79 spell power.
- **Status**: open, first seen 2026-11-12, updated 2027-01-02.

### BayovCore cuts the gear list short

- **Flag**: none now (logcheck works around it).
- **Windows**: history records 194, 198 and 234 (Nov 5) lost the gloves, cloak and main hand; fourteen Nov 7 logins lost the relic (slot 18).
- **What we think**: `isArray` in BayovCore's `Modules/Export.lua` writes the gear table as a list cut at the first gap. `historyGear` in `tools/logcheck/history.go` now keeps the slots a login's list dropped.
- **Next step**: fix `isArray` in the addon so it always writes an object.
- **Status**: open, first seen 2026-11-08, last updated 2026-11-08.

### Mob debuffs on us and other players' items read as sim gaps

- **Flag**: `Melee: miss` and `Stormstrike (17364): miss` (level 59, the sim gives 0.0%), `Stratholme Holy Water (17291): never`.
- **Windows**: `112726_110830` `20:54:10` (Melee miss 6 of 16, Stormstrike 2 of 6) and `21:51:17` (Melee 7 of 23), both Baroness Anastari. Banshee Curse (16867) is on us in both. Over both kills, our swings at her miss 16 of 39 (41%) with the curse on us and 0 of 35 without. `20:25:17`: Holy Water (5 hits) is thrown by a party member (Grim-Pathofblood), not by us.
- **What we think**: logcheck built the fight wrong. The replay leaves out debuffs mobs put on us (Banshee Curse lowers our hit chance) and other players' consumables on our targets (Holy Water, one is not our cast). Not a sim error.
- **Next step**: have logcheck skip Holy Water when we aren't the caster, and say in the report when a mob debuff on us changes hit chance. One-off flags in `known.json` only if they keep coming (Stratholme runs).
- **Dec 1 update**: `120126_102450` `16:00:06` and `16:03:46` (level 60 and 62, Ironhide Ravasaur in Un'Goro): Venomhide Poison (14795) flags `never` (5 events, 55.6 and 36.8 per 100 white swings). It is the mob's poison on us, not ours. Also `113026_185928` `22:58:09`: `other` 2 of 22 on Searing Totem (10436), 1 of 7 on Earth Shock, 1 of 5 on Lightning Bolt, all REFLECT from Mor Grayhoof at `23:02:30` to `23:02:33` (he reflected the whole group's spells, our pet's and other players' too). Both are mob abilities the replay doesn't have.
- **Next step, added**: have logcheck leave debuffs a mob puts on us out of the `never` check, and leave `REFLECT` misses out of the outcome rows. Add to `known.json` only if they keep coming.
- **Dec 29 update**: `122726_190513` `23:21:04` (Dec 27, 76 attacks) flags `Venomhide Poison (14795) ticks: never` and `procs` once more, the Ravasaur poison on us. `Brain Hacker (17148): raw` (1 window, 243.9 vs 249.3, 8 hits) is rounding noise.
- **Status**: open, first seen 2026-11-28, last updated 2026-12-29.

### Lightning Bolt raw reads 11 to 29 percent high since Dec 9 because we only cast it at 5 stacks

- **Flag**: `Lightning Bolt (15208): raw` (17 windows flagged Dec 9 to 12, levels 54 to 63). Found by the audit.
- **Windows**: per day the log over sim raw is 1.14 to 1.29 (Dec 9, 26 hits), 1.11 to 1.15 (Dec 10, 54 hits), 1.05 to 1.20 (Dec 11 to 12, 178 hits). Before Dec 9 it was 0.98 to 1.05 on every day back to Nov 12. `121126_221953` `00:35:10`: log 1241 to 1446 (avg 1334, 32 bolts), sim 603 to 1492 (avg 1115).
- **What we think**: Maelstrom Weapon's new 15% Lightning Bolt damage at 5 stacks (live Dec 7, build 71309 and 71346). The user casts the bolt almost only at 5 stacks (668 of 724 bolts Dec 9 to 12, raw avg 1146 at 5 stacks against 702 at 0), while the sim's replay casts at 0 to 5 stacks. The log's range fits the sim's top end (1241 to 1446 against 1492), so the damage per stack looks right. It is the rotation, not the hit. The comparison should only use the sim's casts at the same stack count.
- **Next step**: have logcheck compare Lightning Bolt raw by stack count (or only the sim's 5 stack bolts) so the row stops flagging.
- **Dec 21 update**: `122026_181310` (Dec 20, build 71542) shows it in every window with 6 or more bolts, levels 60 to 63: log over sim 1.07 (1283.6 vs 1196.6, 19 hits, `20:16:24`), 1.13 (1374.2 vs 1220.9, 19, and 1371.4 vs 1209.6, 22, in `20:41:18`), 1.26 (1414.6 vs 1120.4, 11, `21:22:52`), 1.19 (1349.9 vs 1129.6, 20, `21:33:15`), 1.35 (1354.9 vs 1005.1, 42, `21:47:31`), 1.16 (1394.0 vs 1203.5, 68, `22:11:57`). The log's range is 1272 to 1570 every time, the 5 stack band again. Same cause, no new rule.
- **Dec 23 update**: `122226_121949` `16:28:13 to 17:32:37` (Dec 22, build 71542): log over sim 1.49 at level 60 (1150.8 vs 774.3, 8 hits), 1.30 at 61 (1124.5 vs 864.7, 31), 1.28 at 62 (1162.9 vs 910.6, 16), 1.15 at 63 (1258.5 vs 1093.8, 26), and `17:49:53` 1.15 at 63 (1231.2 vs 1070.9, 18). Same cause, no new rule.
- **Dec 28 update**: `122726_190513` (Dec 27, build 1.60.1): log over sim 1.26 at level 61 (1237.7 vs 980.8, 19 hits) and 1.21 at level 63 (1310.6 vs 1086.6, 115 hits), nine windows flagged. Same cause, no new rule.
- **Dec 30 update**: `122926_130621` and `122926_181619` (Dec 29): log over sim 1.41 at level 60 (1316.7 vs 934.2, 6 hits), 1.28 at 61 (1297.0 vs 1014.7, 69), 1.26 at 62 (1253.7 vs 996.8, 32), 1.22 at 63 (1333.9 vs 1094.9, 109), and `18:17:50` 1.23 at 63 (1321.8 vs 1076.3, 20). Same cause, no new rule.
- **Status**: open, first seen 2026-12-12, last updated 2026-12-30.

### Our own engineering and trinket uses read as "the sim never did it"

- **Flag**: `Solid Dynamite (12419): never` (3 windows), `Goblin Sapper Charge (13241): never` (2), `Sigmoid Revenge (1291099): never` and `procs` (Dec 10 `17:20:54`, 15.1 per 100 swings), `Dragonbreath Chili (15851): never` and `procs` (4 windows, 4.5 to 30.6 per 100 swings). Levels 56 to 63.
- **What we think**: the user throws dynamite and sapper charges in Blackrock Spire and Maraudon, and Adaptive Combat Assistant's Sigmoid Revenge (the shield's nova, `sim/common/item_effects.go:3400`) fires when the shield is hit. The replay uses none of these, so they flag. Dragonbreath Chili is the open check in notes.md (the sim gives none from an item's strike since 2026-12-07). The two logs have 42 chili procs by us and 264 Brain Hacker hits, and only 1 of the 42 procs sits next to a Brain Hacker hit (clusters mix strikes, so it is a weak sign that item strikes don't proc it). The logs don't show our chili buff, so there is no uptime to compare.
- **Next step**: add `known.json` entries for Solid Dynamite, Goblin Sapper Charge and Sigmoid Revenge (explosives and shield reaction logcheck doesn't replay). For the chili check, find the 15906 eat cast by us (it isn't in these two logs) and count Brain Hacker hits and white swings while it is up.
- **Dec 21 update**: `122026_181310` (Dec 20) adds more of the same, none in `known.json`. `Fire Shield (11351): never` and `procs` (NEW, 144 ticks in 4 windows, 15.4 to 28.8 per 100 white swings): it is Oil of Immolation, our own cast (11350, 15 sec, hits every 3 sec). The sim has had the oil since 2026-12-13 (notes.md, "Oil of Immolation"), but logcheck's replay doesn't use it, so it flags in every window. Also `Dense Dynamite (23063)`, `Thorium Grenade (19769)`, `Goblin Sapper Charge (13241): never` (several windows each), `Dragonbreath Chili (15851): never` and `procs` (many windows, 2.7 to 28.8 per 100 swings), and `Lightning Shield (26363): never` and `procs` at levels 60 and 62 (21.7 and 18.5 per 100 swings, the shield fires when a mob hits us and the replay has 0.2 mob hits a minute).
- **Next step, added**: add `known.json` entries for Fire Shield (11351), Dense Dynamite, Thorium Grenade and Lightning Shield (26363) `never` and `procs`, or better, let logcheck's replay cast the oil like the sim's rotation does.
- **Dec 23 update**: `122226_121949` `16:28:13 to 17:32:37` (Dec 22) again flags `Goblin Sapper Charge (13241)` and `Dense Dynamite (23063)` as `never` at level 63, and `Windfury Totem (10610)` (known) in every window (17.2 to 32.0 per 100 landed white swings). `Lightning Shield (26363): raw` reads 1.12 to 1.19 over the sim at 61 to 63 (16, 9 and 14 hits), the same row as the `known.json` entry for it. Nothing new.
- **Dec 28 update**: `122726_190513` (Dec 27, 29 windows) repeats the same rows: `Fire Shield (11351)` `never` in 7 windows, `Dense Dynamite (23063)` `never` in 8, `Dragonbreath Chili (15851)` `never` in 7 (`procs` 8.7 to 55.0 per 100 swings), `Goblin Sapper Charge (13241)` and `Thorium Grenade (19769)` `never` in 2 each, and `Dense Dynamite` `procs` once (`20:46:15`, 500 per 100 over a 203 swing window, so one throw). Also `Venomhide Poison (14795) ticks`: `never` and `procs` once (`23:21:04`, the Dec 1 mob poison on us). Still none in `known.json`.
- **Status**: open, first seen 2026-12-12, last updated 2026-12-28.

### Flame Lash partial resists on fire-resistant mobs

- **Flag**: `Flame Lash (27655): partial` (NEW, 9 windows, 100% of landed hits at levels 56 to 59 in `20:31:27`, 5 of 7 at level 61 `15:37:55`).
- **What we think**: the same cause as Magma Totem's partials (Fire-resistant dragonkin and Blackhand mobs in Blackrock Spire, Upper and Lower, Rage Talon Dragonspawn among them), and the sim's mob has no resistances (Done: "Partial resists on resistant mobs").
- **Next step**: add `Flame Lash (27655): partial` to `known.json` with that reason.
- **Dec 28 update**: `122726_190513` `22:14:43` (Dec 27) flags it again: 10 of 10 landed at level 56 and 12 of 12 at level 57 resisted (the fire-resistant mobs of the Dec 12 note), plus 8 of 50 at level 63. Same cause, still waiting for the `known.json` entry.
- **Status**: open, first seen 2026-12-12, last updated 2026-12-28.

## Watching

### Build 71542 (Dec 16) checked, one-off flags of Dec 20

- **Build**: the client went from 71346 to 71542 (build date Dec 16, first in the Dec 20 history, `BUILD_VERSION` still 1.60.1). The Shaman rows that changed are all Restoration or new: Mana Tide +25% (`16191`, `17355`, `17360`, `1325257`), Riptide cooldown 12 to 8 sec and double coefficient (`408521`, `1239242`, `1239243`), Purification's Healing Wave and Chain Heal cast time, new Ancestral Spirit rows, a new Healing Wave row (`1299958`). Also new rows for a Fire Nova Totem (`1299900`, `1299910`, `1299929`, 640 mana, 5 sec) that the sim doesn't have and the logs don't show cast. Nothing for Enhancement to change. ItemSparse changed 472 rows, none looked at for the gear we wear (the diff ran without a worn-items file).
- **Magma Totem base damage is 16% up from 21:33 to about 22:05**: `122026_181310` `21:33:15` and `21:47:31` (and part of `22:11:57`). The base amount is 101 until `21:32`, then 117 on 100% of 1,700 hits (`21:33:22` first, 117.2 average per 4 minute block), back to 108 by `22:04` and 102 by `22:20`. Fire Nova, Flame Shock and Earth Shock didn't move in the same minutes. It isn't a spell power change (the log's SP goes 404 to 469 at `21:48`, in the middle of the plateau), and no aura on us starts at `21:33` or ends at `22:04`. Probably a buff or debuff on the totem or our group that logcheck can't see. It flags as `Magma Totem (10581): raw` at 117.5 and 117.7 vs 102 (253 and 516 hits).
- **Windfury Weapon and Shadow Bolt procs at half the sim's rate** in `21:47:31` (52.6 vs 93.2 and 17.5 vs 34.6 per 100 landed white swings). The log has 234 landed white swings, the replay 52 a run, because this window is a pack farm with 516 Magma Totem hits and the replay mostly stands still. The per-swing denominator doesn't match. The windows on either side (`20:41:18`, `22:11:57`) read 1.0 to 1.25 of the sim.
- **Other one-offs**: `Windfury Weapon (439440): crit` 54 of 194 (27.8%, sim 17.6%) at level 63 in `22:11:57`, `Windfury Weapon: absorb` 2 of 57 and `Flame Shock: absorb` 1 of 25 at 63 in `20:41:18`.
- **Dec 23 update**: build lens, hour 11. `BUILD_VERSION` is still 1.60.1 and the history's last record for the shaman (Dec 22 `15:39`) says build 71542, so nothing changed since this check. The Magma Totem base moves again on Dec 22: the log's floor is 92 to 94 at `16:10` to `16:30`, 98 to 99 at `16:40` and 100 to 101 from `17:00` in `122226_121949` (about 8 percent over 40 minutes), with a clean sheet. Still no aura found for it.
- **Status**: watching, first seen 2026-12-21, last updated 2026-12-23.

### Fiery Weapon and Windfury Weapon procs about 1.2x the sim per white swing

- **Found by**: search (trends across logs).
- **Windows**: level 60, Nov 14 to 24 summed: Fiery Weapon 762 procs vs 632 expected (1.21), Windfury Weapon 590 vs 502 (1.18), over about 2000 landed white swings. Noisy by date (0.97 to 1.4), no step, and no window flags it.
- **What we think**: probably our rotation mix. Both can proc from Stormstrike and other main hand hits too, and we press those more per white swing than the sim's player, the same reason Searing Totem's per swing rate is off (known). Not a proc rate error until a per hit count says so.
- **Dec 28 update**: `122726_190513` `22:14:43` (Dec 27, level 63, 2517 attacks): Windfury Weapon procs 72.0 per 100 landed white swings against the sim's 44.2 (1.63x), one window, the only one flagged in 29. It fits the rotation reason above (the same window has Stormstrike and Windfury Totem hits between the white swings), so it stays here.
- **Dec 30 update**: `122926_130621` `14:13:02` level 63: Windfury Weapon 61.2 vs the sim's 49.2 per 100 landed white swings (1.24, the same 1.2x). The short `181619` windows read 127 to 167 vs 45 to 52 at level 59 (about 12 to 18 procs each).
- **Status**: watching, first seen 2026-11-26, last updated 2026-12-30.


### Whirlwind hits on us didn't give a Water Shield globe

- **Found by**: search (resources).
- **Windows**: `112526_195841` 20:16:07 (Dun Baldar North Marshal) and 20:47:00 (Icewing Marshal): Whirlwind (15589) landed on us at 3 globes with the 3.5s cooldown ready, and no globe came. The other 18 such hits (swings, Cleave, Shoot, Frost Nova) all gave one.
- **What we think**: maybe Whirlwind doesn't trigger Water Shield, or it's chance. The sim gives a globe on any landed hit (`OnSpellHitTaken` in `sim/shaman/water_shield.go`). Only 2 hits.
- **Nov 26 update**: `112626_185144` (Alterac Valley): 3 more landed AoE hits with a charge and the cooldown ready gave no globe, all in 2 sec: Blizzard at `19:25:56.442` and `19:25:58.397` (a player mage) and Thunder Clap (11580) at `19:25:57.091`. A Frost Nova at `19:26:02.130` gave one. The other way round, 3 globes came from enemy spells that did no damage (Judgement `19:20:09.573`, Concussion Blow `19:21:49.316`, Faerie Fire `19:23:50.574`), which the sim's mobs never cast. **Found by**: search (resources).
- **Next step**: count more AoE hits on us (Whirlwind, Blizzard, Thunder Clap) outside the cooldown in later logs.
- **Status**: open, first seen 2026-11-26, updated 2026-11-26.

### Judgement of Wisdom procs less than half the time on our hits

- **Found by**: search (resources).
- **Windows**: `112626_185144` `19:27:40` to `19:27:52`, a paladin's Judgement of Wisdom on Vanndar: 2 mana procs (59 each) from 12 of our direct hits and swings. At the sim's 50% that's p about 0.02.
- **What we think**: chance in a small sample, or the proc has a cooldown or counts fewer of our hits than `judgementOfWisdomAura` in `sim/core/debuffs.go`. The 59 mana per proc matches.
- **Next step**: count our hits and procs over more windows with a paladin's Judgement of Wisdom up.
- **Status**: watching, first seen 2026-11-26.

### Flametongue Attack rounds up at level 29

- **Flag**: `Flametongue Attack (10444): amount` (NEW), mob level 29.
- **Windows**: `WoWCombatLog-110626_104707.txt 01:30:50-01:36:08` (Nov 7): rounded up on 3 of 4, the sim's hit of 34.040 expects 0.2. The log puts the hit at 34.77 to 35.00.
- **What we think**: 4 hits only, from a window the imbue cuts split again. It fits a bit of spell power the sim lacks (a buff), like "Spell hits a point or so off the sim".
- **Next step**: none unless it shows again.
- **Status**: open, first seen 2026-11-10, last updated 2026-11-10.

### Sheet Attack power and Dodge a bit high at level 6

- **Flag**: `sheet` (Attack power +0.50, Dodge % +0.12).
- **Windows**:
  - `WoWCombatLog-101626_165126.txt 23:45:55-23:59:16` (`Player-4620-01872808`, level 6). The sheet has AP 97 and Dodge 4.43%, but the sim has 97.5 and 4.55%. Every other sheet row matches, Armor 170 included.
  - `WoWCombatLog-110826_085019.txt 22:42:40-23:22:34` (`Player-6940-0038ED1A`, level 43, the first window on the new Orc shaman base stats). The sim is again a bit high: Attack power +1.50, Dodge % +0.36, Nature power +0.30. The export was taken in Ghost Wolf with Well-Rested, which shouldn't move these. Only 29 swings and no damage row flagged.
  - The three Nov 8-9 windows after it (`23:58:01`, `00:06:11`, `00:14:26`, level 43 to 44) show the same Dodge % +0.28 to +0.32 and Nature power +0.30 in the sim, so the dodge gap is steady, not noise.
- **What we think**: the sim's own base stats at low level, not logcheck. The half point of AP may be the game rounding AP down. The dodge may be the Agility to dodge ratio at level 6 (`sim/core/base_stats.go`). The AP moves Melee raw damage by about 0.1, and our dodge doesn't touch our damage rows.
- **Next step**: see if it comes back at other levels. If it does, check the AP rounding and the dodge per Agility by level.
- **Status**: open, first seen 2026-10-18, last updated 2026-11-09 (steady at level 43 to 44, so the dodge per Agility by level is worth a check).

### Frost Shock raw and one Melee miss at level 58 and 59

- **Flag**: `Frost Shock (10473): raw` (level 58), `Melee: miss` (level 59).
- **Windows**: `112326_183423 22:26:06` Frost Shock 589.0 vs the sim's 582.6 (7 hits, inside the sim's 568 to 597 range). `23:15:37` Melee miss 1 of 9 (11.1%) vs the sim's 0.0%.
- **What we think**: noise. Both are small samples (7 and 9). The miss may be a below-skill swing, and Frost Shock fits the fixed-damage drift above.
- **Next step**: none unless it shows again.
- **Status**: open, first seen 2026-11-25, last updated 2026-11-25.

### Magma Totem crit 0 of 38 at level 57

- **Flag**: `Magma Totem (10581): crit` (NEW), mob level 57.
- **Windows**: `112726_110830` 15:56:09 to 15:57:52: crit 0 of 38 vs the sim's 20.6%, but all 38 were immune (known: Nature or Fire immune mobs), so there was nothing to crit.
- **What we think**: noise from logcheck counting immune ticks as attempts. If it flags again in a window with immunes, logcheck should take immune ticks out of the crit count.
- **Next step**: none unless it shows again.
- **Status**: watching, first seen 2026-11-27.

### Melee block 4 of 6 at level 58, and Windfury Totem procs

- **Flag**: `Melee: block` (level 58), `Windfury Totem (10610): procs` (level 63).
- **Windows**: `112926_184708 20:40:58` Melee block 4 of 6 (66.7%) vs the sim's 4.8%. `22:46:01` Windfury Totem 38.9 per 100 white swings (7 procs) and `113026_185928 19:30:46` 35.7, against the sim's 0.0.
- **What we think**: the block is noise (6 attempts, the only block flag in the ledger). The totem procs have the same cause as the `never` flag in `known.json` (another shaman's totem in our party, which the sim doesn't run), so the sim's 0.0 is expected. `procs` was left out of `known.json` to watch our own totem's rate, but the sim gives no rate while the party's totem isn't in it.
- **Next step**: none for the block. For the totem procs, add `procs` to `known.json` with the user.
- **Status**: open, first seen 2026-11-30, last updated 2026-11-30.

### Melee block 0 of 439 at level 61 (Dec 29)

- **Flag**: `Melee: block` (level 61), NEW this run (the ledger has one earlier window, the 4 of 6 block below, the other way round).
- **Windows**: `122926_130621` `14:13:02 to 17:47:35`: block 0 of 439 (0.0%, 0.0 to 0.9%), the sim gives 2.4% (p under 0.001). The same window has 0 of 192 at level 62 (p 0.008, sim 2.4%) and 0 of 144 at 63 (p 0.034, sim 2.6%). `17:55:27` has 2 of 175 (1.1%, sim 1.5%), which is fine. Dodge doesn't flag, parry is 1 of 439 (sim 1.6%, p 0.013).
- **What we think**: not enough to say. The level 61 fights are Blackmaw mobs (Defenders, Shamans, Augurs, Totemics), and the report puts us behind the mob on 51% of the 960 attempts, so half the sim's runs already skip block and parry. Maybe these mobs carry no shield, or a block table the sim's mob doesn't have. One window, and no other window shows it.
- **Next step**: count blocks by mob name in the `14:13` window, and check whether any window against Blackmaw or similar mobs has one. Left out of `known.json` so it shows again if it recurs.
- **Status**: watching, first seen 2026-12-29, last updated 2026-12-30.

### Flame Shock ticks crit 8 of 11 in one window

- **Flag**: `Flame Shock (10448) ticks: crit` (NEW), level 60.
- **Windows**: `113026_185928` `23:49:06 to 23:58:11` (Stormpike NPCs): 8 of 11 ticks crit, the sim gives 20.9%.
- **What we think**: chance in a small window. Over the whole logs the tick crit rate is 143 of 823 (17.4%) on Nov 30 and 118 of 657 (18.0%) on Dec 1, in line with the sim's 17 to 21%.
- **Next step**: none unless it shows again.
- **Status**: watching, first seen 2026-12-01.

### Build 71346 (Dec 9) checked, one-off flags of Dec 9 to 12

- **Build**: the client went from 71309 to 71346 on Dec 9 (`BUILD_VERSION` stayed 1.60.1). The Shaman rows that changed (Call of Thunder mana cost, Lightning Mastery cooldown 180 to 120, Maelstrom Weapon spell hit and Lightning Bolt damage, the Naxxramas Shaman Tank 2P) are already in `sim/shaman/talents.go` (notes.md "From Blizzard's 2026-12-04 class tuning"). The 6 item rows that changed (Huge Quartz Gem, Gold Nugget and 4 others) are not ours. Nothing to add.
- **One-off flags**, none seen in any other window: `Cloud of Chained Essence (1300240) ticks: immune` 5 of 18 at level 59 (`121126_131423` `14:36:59`), `Fire Nova (408428): crit` 5 of 5 at level 58 (`14:54:27`), `Windfury Weapon (439440): block` 1 of 6 at level 60 (`15:25:40`), `Brain Hacker (17148)` 71.4 per 100 swings in 7 swings at level 62 (`121126_221953` `23:40:46`).
- **Status**: watching, first seen 2026-12-12.

### Dec 27 one-off flags and spells lens

- **Flag**: `Lightning Shield (26363): absorb` (1 of 6 at level 61, `20:48:14`), `Windfury Weapon (439440): absorb` (4 of 30 at level 63, same window), `Dense Dynamite (23063): procs` (one throw). Found by the audit.
- **Windows**: `122726_190513` (Dec 27, Shaman level 60 to 63, build 1.60.1, 29 windows, 24 of 50 or more attacks). Each flag is in one window, with few attempts.
- **What we think**: noise, or mobs that shield themselves (known for Scholomance). Spells lens (hour 12, run by hand over this log): the sim has every spell the Shaman cast or got, except consumables it models under other IDs (Elixir of Nature Power, Greater Arcane Elixir, Elixir of Fire Power, Winterfall Firewater, Troll's Blood, Lesser Mageblood Elixir, Blessed Water, Greater Intellect), other players' buffs, mob abilities, and Totemic Recall's mana return (1323420, 19 casts, 61 to 62 mana each with one Magma Totem down). The sim does give that mana back (`sim/shaman/totem_reach.go`, a quarter of each totem's cost), but we haven't compared the amount.
- **Next step**: if it recurs, add to `known.json`. Compare Totemic Recall's 61 to 62 mana with the sim's quarter of Magma Totem's cost (`MagmaTotemManaCost` 650 times Totemic Focus's factor) before calling it a gap.
- **Status**: watching, first seen 2026-12-28.

## Done

### Warrior windows can't run

- **Flag**: error `logcheck doesn't know which spec to sim a WARRIOR as yet` (`tools/logcheck/export.go`, line 374), not a flag.
- **Windows**: `112926_190404` for `Bayov-EU PvP` (Player-6950-08125761, a warrior): `20:26:11 to 20:37:29` (202 attacks), `20:41:04 to 20:46:18` (107), `21:25:59 to 21:28:18` (64). The audit retries them every run, so they show as new each time.
- **What we think**: logcheck has no spec for warriors, so none of the warrior's play is checked.
- **Next step**: change `export.go` to pick the spec from the history's talents, or make the audit skip warrior windows with one line instead of an error. Not changed in an unattended run.
- **Dec 1 update**: the warrior played again in `120126_185614` (Dec 1, same character): `18:57:52 to 19:07:05` (183 attacks) and `19:08:58 to 19:18:03` (152, ends at level 7 to 8) fail the same way. `19:18:17` (32 attacks) is skipped as too small. 5 warrior windows now error on every run.
- **Dec 13 update**: the warrior played on Dec 9, 12 and 13 (same character), 11 more windows error the same way and no Shaman window is new: `120926_213530` (`21:35:53` 618 attacks, `22:30:56` 115), `121226_163214` (`16:36:38` 119, `17:21:55` 409, `17:41:42` 152, `17:44:20` 524, `17:51:44` 201, `17:56:07` 143, `19:26:25` 89, `19:35:46` 442) and `121326_010909` (`01:09:10` 673). About 2,900 warrior attacks went unchecked. Build is still 71346 (build lens: nothing changed since the Dec 9 check under Watching).
- **Dec 21 update**: no new warrior windows. The same 11 windows of Dec 9 to 13 still error on every run.
- **Dec 22 update**: a new character, a priest (`Bayov-EU PvP`, Player-6940-0BB90312, level 1 to 8), played in `122226_002151` (Dec 22 `01:45` to `03:40`). Its 14 windows error as `logcheck doesn't know which spec to sim a PRIEST as yet`: `01:45:17` (92 attacks), `01:55:10` (187), `02:01:48` (402), `02:14:40` (394), `02:20:59` (71), `02:22:20` (72), `02:25:09` (123), `02:44:03` (211), `02:49:01` (314), `02:59:11` (276), `03:20:37` (120), `03:29:15` (106), `03:32:13` (74), `03:36:19` (215). About 2,660 attacks unchecked. No Shaman window is new, and the warrior's 11 windows still error. The audit now retries 25 windows on every run. Build is still 1.60.1 in the log header (build lens: nothing changed).
- **Dec 23 update**: `122226_121949` has 5 more priest windows (Player-6940-0BB90312, level 9 to 12) that error the same way: `13:46:24` (888 attacks), `15:01:34` (650), `15:22:25` (162), `19:28:06` (912), `20:02:12` (88), about 2,700 attacks. The warrior's 8 windows in `122226_122357` (Dec 22, 1 to 11 attacks each) are skipped as too small. The audit now retries 30 windows on every run (11 warrior, 19 priest). The shaman played the same day (see the other findings), and build is still 71542 (`BUILD_VERSION` 1.60.1).
- **Dec 25 update**: two more logs of Dec 24, both build 1.60.1 (no build change). `122426_125837` has 6 more warrior windows (Player-6950-08125761): `13:09:22` (to `13:32:09`), `13:34:38`, `13:37:49`, `13:46:29`, `13:55:14`, `14:08:45`. `122426_104921` has 4 more priest windows (Player-6940-0BB90312): `13:27:48`, `13:46:30`, `13:55:17`, `14:13:35`. All 10 error the same way, and no Shaman window is new. The audit now retries 40 windows on every run (17 warrior, 23 priest). Spells lens (hour 12, run by hand over both logs): every spell the two characters cast or got is in the sim except small consumable auras on the warrior (Lesser Troll's Blood Elixir 3222, Armor 3220, Enhance Blunt Weapon II 3113, Rage 6612, a few events each), so no new gap.
- **Dec 26 update**: three more windows of Dec 25 error the same way and no Shaman window is new: priest (Player-6940-0BB90312) `122526_125103` `13:04:07` (72 attacks, level 15 to 16), warrior (Player-6950-08125761, level 18 to 19) `122526_125223` `13:05:18` (862) and `14:10:18` (404). About 1,340 attacks more unchecked. The audit now retries 43 windows on every run (19 warrior, 24 priest), which takes minutes. No window has a flag. The agent search was skipped: nothing new could be compared (the Dec 24 spells lens above found no gap). `122526_145030` (Dec 25 14:50) made no window.
- **Dec 27 update**: six more windows of Dec 26 error the same way and no Shaman window is new: priest (Player-6940-0BB90312) `122626_214034` `22:07:01` (61), `22:49:46` (133, ends at level 17 to 18), warrior (Player-6950-08125761) `122626_214415` `22:00:52` (485), `22:10:36` (1589, ends at level 19 to 20), `22:58:06` (251, ends at talents Vanguard 0 to 1), `23:02:15` (889, ends at a logout or /reload). About 3,400 attacks more unchecked. The audit now retries 49 windows on every run (23 warrior, 26 priest), which takes minutes. No window has a flag. `122626_171932` (24 MB, Dec 26 17:19) has no event from either character, so it made no window. Build is still 1.60.1. Spells lens (hour 12, run by hand over `122626_214034` and `122626_214415`): every spell our two characters cast is in the sim except priest Cure Disease 528 and Psychic Scream 8122, plus the warrior's small consumable auras of Dec 25 (Rage 6612, Lesser Troll's Blood Elixir 3222, Armor 3220, Enhance Blunt Weapon II 3113). The rest are mob abilities and other players' buffs. No gap for the Shaman sim.
- **Dec 28 update**: no new warrior or priest window. The same 49 windows (23 warrior, 26 priest) error on every run, which is now the bulk of the audit's run time. The Dec 27 Shaman log `122726_190513` (29 windows) ran fine, see the other findings.
- **Dec 29 update**: no new warrior or priest window. The Dec 26 windows and all earlier ones still error on every run. The Dec 27 log `122726_191409` (1.6 MB) has only 46 lines with our characters and made no window.
- **Dec 30 update**: no new warrior or priest windows, the same 49 still error on every run. The shaman (Player-6940-0038ED1A) played on Dec 29 (`122926_130621` and `122926_181619`, 12 windows run, 3 skipped under 50 attacks). Spells lens (hour 12, run by hand over both logs): every spell the shaman cast or got is in the sim or logcheck except consumables (Troll's Blood Elixir 3223, Greater Arcane Elixir 17539, Winterfall Firewater 17038, Elixirs of Greater Fortitude 1250931, Nature Power 1250972 and Lesser Mageblood 1250944, Juju Power 16323, Raptor Punch 6114, Fire Power 7844, Greater Armor 11348, Major Healthstone 11732), Shadow Oil's cast ID 3594, Totemic Recall 1323420, Ancestral Spirit resurrection, and other things: The Quick and the Dead 1262315 (a buff on us, 11 applies), Trap of Night 1305350 (another player's debuff on us, 24), Putrescent Aura 1295490, Electrocute 1302717 (3 casts, all immune, Sonya Darkhallow and Prince Tortheldrin), and Power Overwhelming 1293537 (a stacking debuff on us from a boss cast, 1311134 by Well of Sorrow at `15:16`, 37 stacks, 242 damage events every 3 sec, a dungeon mechanic). No gap for the sim.
- **Done**: 2026-12-31. The audit now notes a window of a class logcheck doesn't sim (priest, warrior) as skipped ("logcheck doesn't sim a WARRIOR yet") instead of running it, so those logs settle and later audits don't read them again. With `-player-out`'s specs turned on by hand, logcheck runs a warrior window, but Charge fails every cast (no range in the replay) and other casts fail for rage, since the replay refills mana and not rage. A priest window runs but the healing priest never swings, so every Melee row reads "the sim never did it". So adding either class needs replay work first (rage refill and Charge for warriors, melee and wand swings for priests).

### Trinket swaps and skill ups flag as a character change

- **Flag**: `change` (30 windows of `111226_132121` and `111326_101810`).
- **Windows**: 17 of them say "the character changed ... Vigilance Charm / Chained Essence of Eranikus / Jewel or Rune of the Guard Captain" (on-use trinkets swapped), 12 say "weapon skill went up during the window, Two-Handed Maces 281 to 295 of 295", and one is a swap of Alcaz Willcrusher for Fist of the Damned and nothing.
- **What we think**: the audit treats a trinket swap as a gear change, but the sim's trinkets don't change the rows we compare. With history present, `change` should mean a real change to the damage rows (weapon, stat gear). The skill-up flag is the known "skill goes up as we swing" caveat.
- **Next step**: have the audit leave trinket swaps out of `change` unless the trinket has an effect the sim runs (and say skill ups only once per window).
- **Nov 16 update**: 71 of the 84 windows of `111526_162618` and `111626_123605` say "the character changed" (trinkets Vigilance Charm, Chained Essence of Eranikus, Rune and Jewel of the Guard Captain, Smokey's Lighter; Argent Dawn Commission), 17 say "weapon skill went up" (Two-Handed Axes 274 to 299 of 300). Two real swaps: Malicious Axe to Bonechill Hammer with a shield at `19:54:33`, and Totem of Sustaining to Egan's Blaster at `20:28:02`. The ledger line now leaves out 369 windows because of this, so the flag counts there are thin.
- **Nov 17 update**: the Nov 16 evening windows of `111626_123605` say the same: 48 "the character changed" (trinket swaps) and 3 "weapon skill went up" in 49 windows.
- **Nov 18 update**: `111726_171435` Nov 17: 49 of the 61 windows run say "the character changed" (the same trinket swaps, Smokey's Lighter, Vigilance Charm, Chained Essence of Eranikus, Rune and Jewel of the Guard Captain).
- **Nov 20 update**: `111926_175614` and `112026_111427`: 32 of 36 windows run say "the character changed" (the same trinket swaps: Smokey's Lighter, Chained Essence of Eranikus, Rune and Jewel of the Guard Captain, Vigilance Charm, Bolt's Charged Eyeball, Blackhand's Breadth).
- **Nov 22 update**: `112126_201216` and `112226_113558`: 22 of 36 windows run say "the character changed" (Chained Essence of Eranikus, Jewel of the Guard Captain, Blackhand's Breadth, Barov Peasant Caller trinket swaps). The morning windows of `112226_113558` also swing a low damage weapon (the log's Melee min is 44 to 45) that the sim doesn't, which looks like a real swap and skews `Melee: raw` (see the sheet finding).
- **Nov 25 update**: `112326_183423`, `112426_110702` and `112426_172127`: 16 of 34 windows run say "the character changed" (Jewel of the Guard Captain, Blackhand's Breadth, Chained Essence of Eranikus, Seal of the Dawn, Barov Peasant Caller trinket swaps).
- **Dec 23 update**: `122226_121949` (Dec 22, Player-6940-0038ED1A): 8 of 9 shaman windows run say "the character changed" (Blackhand's Breadth, Jewel of the Guard Captain, Adaptive Combat Assistant, Seal of the Dawn, Heart of Wyrmthalak trinket swaps). In each, the swap is the one that ends the window (the window's "ends at X to Y" line and the "changed at" time, 5 seconds after the window's last attack, name the same swap), so the flag fires for a change outside the window. The audit should not flag the swap that closes a window.
- **Done**: 2026-12-31. Gear swaps the history recorded no longer cut audit windows, and the report follows them: it builds the character for each set of gear the window had, sims the whole window in each set, and counts each set's results only while the log wore that set (`tools/logcheck/gearsets.go`). The sim's own item swap covers only weapons and one spare set, so this is the exact way to get trinkets right. A swap goes 2 seconds before its record, and a trinket's use buff that stays up after we swap it out comes from the log. The swap that ends a window or sits at its start no longer flags `change`. On the Dec 2 to 8 logs the audit went from 830 windows (332 run, 73 without `change`) to 80 (52 run, 50 without `change`), see "Dec 2 to 8 backlog". Skill ups still flag, which is right (the sim holds skill still).

### Melee parries and blocks far below the sim, from standing behind the mob

- **Found by**: search (trends across logs).
- **Windows**: level 60 mobs, Nov 14 to 25, 2059 melee attempts summed over the reports: parry 26 vs 101 the sim expects (1.3% vs 4.9%), block 30 vs 98, hits 1260 vs 1126. Dodge (111 vs 103), crit and glance match. Every date is low, but no single window has enough swings to flag.
- **What we think**: logcheck sims us in front of the mob (`-behind` is off by default, `tools/logcheck/main.go`), which fits questing. In dungeons and battlegrounds a tank or another player holds the mob and we hit it from behind, where it can't parry or block. So the outcome rows count the wrong table for part of each window.
- **Done**: 2026-11-26. logcheck now finds, for each melee attempt, whether we stood behind the mob (`tools/logcheck/behind.go`), from the advanced log's positions and the direction to whoever the mob last swung at (its logged facing lags). It runs that share of the replays behind the mob, and the report prints the share under each level. Over five group windows: parries 12 in the log, the sim 32.8 before and 11.0 after. Blocks 10 in the log, 42.0 before and 16.7 after. Solo windows come out 0% behind. Old reports keep the in-front numbers until a `-redo`.


### Cloud of Chained Essence ticks crit far less than the sim

- **Found by**: search (trends across logs).
- **Windows**: every log from Nov 12 to Nov 24 for `Player-6940-0038ED1A`: 57 crits in 2151 ticks (2.7%, 52 of them for 210). The reports' sim expects 16.6 to 17.7%, about 360 crits. Per report it never flags (5 to 16 ticks a window).
- **What we think**: the sim rolls the ticks with our spell crit (`dot.OutcomeTick` in `sim/common/item_effects.go`, the Chained Essence of Eranikus use effect), but the game crits them at about 3%. The sim's comment there says 6 of about 300 ticks crit on Nov 12 and 13, which is the same low rate, and it read that as "crits like other Forever dots".
- **Done**: 2026-11-26. On the user's go, the ticks roll a fixed 2.7% crit for 1.5x in `sim/common/item_effects.go` in place of our spell crit.


### Water Shield gives 4 globes with Totem of Sustaining

- **Found by**: search (resources), `112626_185144`: each Water Shield gave 4 globes (the first leaves 3 charges, a recast shows 4), where the sim gave 3.
- **Done**: 2026-11-26. Forever's Totem of Sustaining (23200) is "Increases the maximum number of charges on your Water Shield by 1" (spell 28856), and we've worn it since Nov 14 14:08:22. The first 4-globe shield came at 14:09:07, and every log since has them (about 700 shields). `sim/shaman/water_shield.go` now gives a 4th globe with it on.


### Stormstrike hit about 1.6x the sim from Nov 11 10:37 to Nov 13 04:59

The server still had Stormstrike at 150% weapon damage then, while the sim already used the announced 100% (`StormstrikeWeaponDamagePercent` in `sim/shaman/stormstrike.go`). Every log since Nov 13 (client tables 70938) fits the sim's 100%, up to the Nov 25 logs. Closed 2026-11-26.

### Mob Demoralizing Shout read as -40 attack power

On Nov 25 (`112526_195841 20:30:35-20:32:59`) our melee hits on Vanndar Stormpike were 288.3 in the log vs the sim's 366.4 (11 hits). A Stonehearth Marshal's Demoralizing Shout (23511) was on us for most of them. logcheck already applied it only while it was up, but it read the client row's -40 attack power and left out its -8 per caster level, so it took 40 where the game took 520 (AP 1579 to 1059 in the log). logcheck now scales mob debuffs by the caster's level (`casterAmount` in `tools/logcheck/buffs.go`, SpellLevels in `wago.go`). The row is now 288.3 vs 300.8 (2026-11-26).

### Searing Totem crits high at level 37 once

26 of 133 crits (19.5%) at level 37 in `110826_085019` was noise: all of Nov 8 and 9 gave 11.1%. Closed 2026-11-26, later logs fit.

### Melee and Stormstrike a few percent high in the Nov 10 morning

Stormstrike ran +2% to +4% and Melee up to +4% in `111026_075640` 08:26 to 12:32 after the Lute fix, in few hits. Closed 2026-11-26, later logs fit.

### Fiery Weapon partial resists and immunes

`Fiery Weapon (13897): partial` and `immune` were fire-resistant and fire-immune mobs, the same as the Magma Totem and Fire Nova rows. Now in `known.json` (`partial` and `immune`, `Fiery Weapon (13897)`). Closed 2026-11-26. The rounding part stays open in "Fiery Weapon rounding".

### Mindless Undead take a third less Fire damage

Mindless Undead in Stratholme (levels 56 and 57) take about 0.67x Fire damage, a mob trait. Now in `known.json` (`raw`, `Magma Totem (10581)` and `Fire Nova (408428)`, levels 56 and 57). Closed 2026-11-26.

### Immunes, partial resists and odd mobs at levels 48 to 59

Nature-immune and resistant mobs, the same causes as the older entries. Now in `known.json`: `immune` for `Attack (10435)`, `Fire Nova (408427)`, `Lightning Shield (26370)`, `Lightning Bolt (15207)`, and `partial` for `Fire Nova (408428)`, `Magma Totem (10581)`, `Lightning Shield (26370)`, `Lightning Bolt (15207)` and `(15208)`, `Flame Shock (10448)` and its ticks, `Attack (10436)`, all limited to mob levels 48 to 59 so resists at 60 and above still flag. `Attack (10435): procs` was already known. Closed 2026-11-26.

### Nov 15 and 16 one-off flags

Noise, a party member's totem, our trinket and the totem rotation gap. Now in `known.json`: `procs` for `Attack (10436)`, `never` for `Smokey's Lighter (17283)` and `Windfury Totem (10610)`. We kept Windfury Totem procs and the Cloud of Chained Essence ticks out, since our own totem's proc rate and the cloud's level drift ("Fixed-damage hits move with the mob's level around 60") still need the flags. Closed 2026-11-26.

### Sheet read with a fishing pole equipped

On Nov 25 (`112526_195841` `20:14` and `22:00`) we fished between battleground fights, and the sheet read with the fishing pole stayed on the exports after Bonecrusher came back. That gave Strength +26 to +29, AP +60 and melee crit +5 to +7 over the sheet. History exports now carry the gear the sheet was read with (`sheetGear`, `tools/logcheck/history.go`), and the sheet check builds the character from it, with that weapon's skill gap (`useSheetGear` in `tools/logcheck/report.go`). With a main hand that has no weapon skill, like a fishing pole, the melee crit row isn't checked (2026-11-26).

### Warchief's Blessing left out of the sheet check

All three Nov 25 battleground sheets (`112526_195841`) were 300 health over the sim. Warchief's Blessing (16609) has dummy auras in the client (300, 15, 10), so logcheck read no stats from it. We added it to `buffOverrides` in `tools/logcheck/buffs.go` as 300 health and 10 mana per 5 sec (2026-11-26).

### Shadow Oil replaced Windfury Weapon in logcheck

- **Done**: 2026-11-13. `setImbue` (`tools/logcheck/main.go`) and the audit's window cuts took any imbue cast, so a Shadow Oil cast over Windfury Weapon left the sim with no Windfury Weapon ("the sim never did it", 37.8 to 60.9 procs per 100 swings in the log) and cut the window at the oil. Both now take only shaman imbues (`shamanImbueFromName`). After `-redo` the Nov 13 windows have no Windfury Weapon `procs` or `never` flag. Its raw damage reads 4 to 10% high, like Melee.

### Windfury Weapon and Windfury Totem keep separate cooldowns

- **Done**: 2026-11-13, sim right. Nov 13 log with both: 109 procs of the two within 100 ms of each other, one white swing proced both 53 times, and the imbue's 1.5 sec held (shortest gap 1.619 sec). Rates fit the sim's 20%. In `notes.md` and TASKS.md (`wf_weapon_totem_icd`).

### Maelstrom Weapon now 10 procs a minute at 5/5

- **Done**: 2026-11-13, sim right. After the Nov 10 class tuning a stack comes on 56% of landed hits with a 3.2 sec weapon (294/527) and 59% with a 3.4 sec one (643/1084), not every hit. The sim's 10 PPM since 2026-11-10 gives 53% and 57%. In `notes.md`.

### Searing Totem rank 5 and Scholomance mobs

- **Done**: 2026-11-13. `known.json` has `Attack (10435)` procs, partial and absorb like the other ranks, absorbs on Scholomance mobs (Bone Armor, Shadow Shield) and immunes on Risen Aberration.

### Weakening Disease ticks for 15 under Forever

- **Done**: 2026-11-13. Client values (15 every 2 sec for 14 sec) in the sim. Then the rate (the user's go): 3.9 PPM under Forever (`sim/common/item_effects.go`, Frightskull Shaft), from 21.8% of landed white swings (190/873) and 22.8% of Stormstrikes (61/268) with the 3.4 sec shaft. It was a guessed 0.5. Ticks per 100 swings still flag both ways, because they depend on how long mobs live (`known.json`).

### Windfury Weapon attacks proc Windfury Totem

- **Done**: 2026-11-13 (the user's go). In the Nov 13 log the imbue's attacks proced the totem on 54 of 174 imbue procs (31%) when no totem proc came in the 150 ms before, and on 0 of 55 when one did (the totem's 100 ms cooldown). The sim keyed its imbue attacks under 8232 to 16362, not the log's 439440, so they never rolled the totem. `windfuryWeaponAttackIds` in `sim/core/buffs.go` lets them. The 100 ms cooldown and the extra swing rule already give the 0 of 55.
- **Reversed**: 2026-12-02 (the user's go, after a recount of their own logs). The 47 of 162 (and 54 of 174) above is pre-hotfix history: the server stopped it between Nov 16 and Nov 17. Recount with EV-0008's lone-parent method (the imbue's 439440 hits after a white swing or a Stormstrike, a totem proc within 5 ms (old log format) or 20 ms of the imbue hit counted as the parent's): through Nov 16 (last `111626_123605`) white + 2 imbue hits proced the totem 27.4% and Stormstrike + 2 23.9%, against 14.7% for a lone white swing, so each imbue hit rolled it. From Nov 17 (`111726_171435` to `113026_185928`) 0 of 1,174 imbue procs with the totem up proced it, about 250 expected at those logs' lone white swing rate (16.0 to 17.2%). wowsims/forever's EV-0008 has 0 of 13,207 (logs of 2026-11-25 to 11-27). The imbue's attacks now carry `SpellFlagNoWindfuryTotem` (`sim/shaman/windfury_weapon.go`; `windfuryWeaponAttackIds` was already gone). Scripts and counts: the 2026-12-02 sweep scratchpad `wf-recount/` (not kept).

### Flametongue Attack rank 6 hits about 5.5 less

- **Done**: 2026-11-13 (the user's go). `FlametongueWeaponCut[6]` is 5.5 under Forever. With 7 the Nov 12 and 13 windows read 1.4 low on average, with 5.5 they sit within about 1 (dungeon mobs 2 to 3 lower, see "Dungeon mobs take about 2 less").

### Shadow Oil's Shadow Bolt in the sim and logcheck

- **Done**: 2026-11-13 (the user's go). The sim had the oil but keyed its proc under Classic's 1382, and logcheck never gave it to the sim because the export shows only the imbue as the main hand's temporary enchant. Now the sim keys it 350026 under Forever (Frost Oil 350025), and logcheck takes the last oil or stone cast when the export has none. Proc rate fits (13.8 vs 11.5 per 100 swings, p 0.68). The damage doesn't yet, see "Shadow Oil's Shadow Bolt hits about 11 harder".

### Windfury Totem procs from main hand abilities, not only white swings

- **Flag**: no logcheck flag (asked by the user, 2026-11-12). Every player with the totem's buff, all mob levels.
- **Windows**: the 14 live logs of Nov 6-11 (`110626_104707` to `111126_095013`), 4,737 procs on 93 players (16 warriors, 13 rogues, 17 druids, 19 paladins, 13 hunters, 18 shamans). The beta logs have none. Procs where the ability was the only hit in the 150 ms before it, out of landed casts with the totem up: Cleave 64/308, Heroic Strike 21/109, Maul 32/174, Raptor Strike 16/127, Sunder Armor 57/428, Revenge 33/257, Execute 20/186, Rend 4/39, Sinister Strike 178/1610, Eviscerate 18/206, Wing Clip 6/37, Ghostly Strike 4/15, Kidney Shot 2/19, Mongoose Bite 3/32. Never: Stormstrike 0/4467, Holy Strike 0/1175, Bloodthirst 0/258, Whirlwind 0/292, Shield Slam 0/125, Claw 0/165, Swipe 0/1634, Rake 0/91, Cheap Shot 0/45, Judgements, seal and poison and item procs, off-hand swings (2% of 2,361, each with a main hand swing 80 ms later), Auto Shot 0/697, extra swings 0/3381. White main hand swings 979/6592 (14.9%) on one-weapon players.
- **What we think**: the client decides it. The totem's aura (8515, 10609, 10612) has ProcChance 20 and ProcTypeMask 0x14 (white swings plus melee abilities) with no class mask. The abilities that proc it are exactly those whose spell has Attributes_3 0x400 (needs a main hand weapon) or Attributes_0 0x4 (on next swing). Execute's cast has the flag and its damage spell 20647 doesn't, so the cast counts. A landed hit with no damage counts (Sunder, Rend, Kidney Shot), as the sim already has it (`wf_totem_nodamage`). The sim's rule since 2026-11-08 (`WindfuryTotemBuffAura` in `sim/core/buffs.go`, `ProcMaskMeleeMHAuto` under Forever) leaves out every ability, so warriors, rogues, ferals and hunters get too few procs. The 14.9% white rate is under 20% because "totem up" is a guess (the buff isn't logged on others, so out-of-range time counts). The proc gap of 98 ms fits the 100 ms cooldown. Touches notes.md Shaman "Windfury Totem procs from white main hand swings only".
- **Next step**: needs the user's go. Under Forever, let the totem roll on white main hand swings, on-next-swing attacks and main hand abilities whose client spell has Attributes_3 0x400, and not on Stormstrike, Holy Strike, Bloodthirst, Whirlwind, Shield Slam, Claw, Swipe, Rake, seal procs or Judgements. Then rerun the warrior, rogue and feral report builds. Scripts: `parse.py`, `core.py`, `report.py` in the 2026-11-12 session scratchpad `wf/` (not kept).
- **Done**: 2026-11-12 (the user's go). `WindfuryTotemBuffAura` now rolls under Forever on white main hand swings and the abilities in `sim/core/windfury_totem_procs_forever.go` (313 client spells, made by `tools/sources/wf_totem_procs.py`). The sim's abilities match the logs one for one. 19 report builds moved (warriors, rogues, Survival).

### Camp items from other players and the Enchanted Lute

- **Done**: 2026-11-11. Every item at the campfire buffs everyone sitting there, other players' items too, and Camp Benefits (1229741) doesn't say which items. The Nov 10 morning sheets at level 47 had +9 to every stat and +229 armor, which is the Enchanted Lute's row for levels 40 to 49 (211 armor, 9 stats, 12 resistances; bindonforever.com/camping). `buffs.go` now adds the Lute (`luteBuff`, by level, not with Mark of the Wild) when the export's sheet shows it, the way it adds the Camp Chair's crit. 5 windows found it, and their sheet gaps went back to the usual few points. The other items (First Aid Kit, Fish Bowl, Sharpening Wheel, Incense Candle, Faction Banner, Lodestone, Mana Well) aren't read yet.

### Our own elixirs and scrolls were left out of the replay

- **Done**: 2026-11-11. `windowBuffs` in `tools/logcheck/buffs.go` skipped every buff we put on ourselves, on the idea that the replay casts it. It can't cast elixirs or scrolls, so whenever Greater Intellect (11396) was up the replay lacked 25 Intellect: about 8 spell power through Mental Quickness and 42 attack power through Mental Dexterity. That was the whole "spell hits run about 6 spell power above the sim" gap (Lightning Shield +5.8 spell power over 399 hits with the elixir, -0.1 over 614 without) and most of the Nov 10 Melee and Stormstrike gap (Maraudon +2.5% and +4.3% to -0.5% and +1.0%). A Scroll of Intellect (8098) gave the rest. Now a buff of ours is skipped only when the sim has its spell (`simSpellIDs` in `replay.go`). On the Nov 10 log, raw flags fell from 50 to 28 for Lightning Shield, 39 to 19 for Stormstrike and 27 to 15 for Melee. Blood Fury, level scaling and coefficients were ruled out, and the coefficients match the client.

### Farraki Enforcement hit for 588 until Nov 10 17:30

- **Done**: 2026-11-11. Trolls take double, as the tooltip says (and the comment in `sim/common/item_effects.go`). The 588s were Zul'Farrak and other troll mobs, the 294s after 17:43 were not. Into `known.json` as `raw`, since the sim's mob is never a troll.

### Stolen Power's spell power left out of the sim's character

- **Done**: 2026-11-11. Stolen Power (1318002, +16 spell damage to all schools) was up at export time in the Nov 10 22:28 to 00:50 windows, and the sheet's Nature power was 14 to 15 above the sim. `buffAuras` in `tools/logcheck/buffs.go` now reads aura 13 (spell damage by school mask). After `-redo`: Nature power +1 to +2 (the usual), Lightning Shield 134.0 vs 134.5 at 22:28.

### Maraudon Nature immunes and partial resists

- **Done**: 2026-11-11. Into `known.json`: `immune` for Lightning Shield (26369), Earth Shock (10412) and Lightning Bolt (10392) (earth elementals and oozes, 5% to 62% of hits), and `partial` for Lightning Bolt (10392) (Noxxion, Razorlash, Vile Larva) and Magma Totem (10580) (Sprite Darters).

### Glances far past the 40% cap with a new two-hander

- **Done**: 2026-11-11. Staves at 202, 214 and 225 of 245 glanced 80% to 87% (61 of 72 swings, levels 46 to 50) where the sim gives 40% to 41%. Added to the Need to Verify item on big skill gaps (`notes.md`, glancing keeps rising past the 40% cap). Leveling only.

### Fire Nova rank 1 keeps its full coefficient

- **Done**: 2026-11-10. The sim has given the downranking penalty to heals only since 2026-11-08 (`sim/core/downrank.go`), and the "Forever's downranking penalty" Need to Verify item tracks the heal side. The redo has the log at 40.2, 40.2 and 40.5 against the sim's 40.0 at levels 36, 37 and 39. Level 38 (dungeon, 37.6) and levels 33 to 35 (38.8 to 39.4 vs 40.0 to 40.1) still run a little under the sim.

### Two Forever enchants changed under the same ID

- **Done**: 2026-11-10 (04bdcdb9). `tools/database/forever_enchants.go` takes the client's stats for enchants 41 (+2 Stamina, was +5 Health) and 66 (+3 Stamina, was +1), and keeps their IDs.

### Buffs at export time make the sheet higher than the sim

- **Done**: 2026-11-10 (490e230b). `tools/logcheck/buffs.go` adds the buffs up at export time from the client's spell rows (Well Fed and the Loyal Companion by hand, the Camp Chair's 2% crit only when the sheet shows it). Others' buffs follow the log's applies and removes during the fight. A sheet read in a form isn't flagged. Ledger: `sheet` 227 of 399 windows to 176 of 422, `Melee: raw` 557 to 274, `Stormstrike: raw` 335 to 191. What's left is in "Melee and Stormstrike now run higher in the sim than in the log".

### Evades counted as outcomes the sim never rolls

- **Done**: 2026-11-10 (490e230b). `tallyLog` in `tools/logcheck/main.go` drops EVADE outcomes. `evade` flags went from 20 to 0.

### The first imbue cast in a log doesn't end the window

- **Done**: 2026-11-10 (490e230b). `imbueCuts` in `tools/logcheck/audit.go` reads the imbue before the first cast from its procs. Nov 10 is now 08:26-08:37:49 (Flametongue) and 08:37:49-08:48 (Rockbiter), and the Flametongue never/procs flags are gone.

### Maelstrom Weapon gives a stack on every landed melee hit

- **Done**: 2026-11-10 (the user's go). Our Nov 8-9 logs at every rank gave a stack on 2756 of 2760 landed white swings, 1553 of 1555 Stormstrikes and 428 of 430 Windfury swings, none on 421 misses. `applyMaelstromWeapon` in `sim/shaman/talents.go` now does that under Forever (it was 4 PPM a point), Totem of the Storm gives 50% a bolt, and the `sham_mw_ppm` report assumption is one value. The swing timer already matched: an instant bolt leaves it alone, a bolt with a cast time starts it over.

### Flametongue Weapon rank 5 hits about 7 less than the sim

- **Done**: 2026-11-10 (the user's go). `FlametongueWeaponCut[5]` is 7 (`sim/shaman/flametongue_weapon.go`). The Nov 9 23:46 window now has the sim at 73.8 against the log's 74.0 to 74.4, and the party buffs explain the rest. Still to check on another weapon speed (Stinging Viper 2.8) and at ranks 4 and 6.

### An imbue cut left the next imbue's cast inside the window

- **Done**: 2026-11-10. `imbueCuts` in `tools/logcheck/audit.go` ends the window a second before the cast. The Nov 9 23:46-23:50 window now runs with Flametongue.

### Audit stops on a login record read before the character loaded

- **Done**: 2026-11-09. BayovCore wrote a login at Nov 9 17:49 with no gear, an empty skill table as `{}` and a talents error. `replayHistory` in `tools/logcheck/history.go` now skips such a login and reads `{}` as no skills.

### Windows mixed two imbues

- **Flag**: `Flametongue Attack (10444): procs` (log 35 to 60 per 100 landed white swings, the sim 143 to 155).
- **Done**: 2026-11-09. Window 22:09-23:10 held 45 min of Rockbiter Weapon, then Flametongue Weapon, and the sim used Flametongue for all of it. `imbueCuts` in `tools/logcheck/audit.go` now ends a window when we cast another imbue or rank. On Flametongue alone the log gives 152 of 167 landed swings and 66 of 69 Stormstrikes, which fits the sim. The per 100 white swings row counts Stormstrike procs too, on both sides.

### Partial resists on resistant mobs

- **Done**: 2026-11-09. Searing Totem bolts (6352) and Flame Shock ticks on Fire-resistant whelps and dragonkin, Lightning Shield orbs on Nature-resistant Woodpaw gnolls, Grimtotem Naturalist and Wandering Forest Walker. Into `known.json` as `partial`, since the sim's mob has no resistances.

### Orc shaman base stats a point or two off

- **Flag**: `sheet` (Strength +1 to 2, Agility -1 to 2, Intellect -1 to 2 at most levels).
- **Windows**: Nov 5-8, most windows, small residue left after the buffs.
- **What we think**: Forever's Orc shaman base rows differ from the sim's 1.12 rows (`sim/core/base_stats.go`). It may also explain the level 6 "Watching" finding.
- **Next step**: read the base rows from a few unbuffed sheets at different levels and compare row by row.
- **Done**: 2026-11-08. The sheet rows for levels 2 to 43 are now in `FOREVER_ATTRIBUTES` (`tools/gen_level_base_stats.py`), and `sim/core/base_stats_levels_auto_gen.go` is regenerated from it. `TestForeverRaceBaseAttributes` pins levels 3, 15, 30 and 43. Levels 44 to 60 stay on 1.12 until we have sheets there. The gap grows with level, so level 60 may be about Str +3, Agi -2 to -3 and Int -2 off.

### Spell damage rolls round to nearest, the sim rolled evenly

- **Flag**: `Attack (3606/6350/6351): raw` (Searing Totem), about 0.5 low in the sim.
- **Done**: 2026-11-08 (in the working copy, goldens still to update). The engine never floored: the floor is logcheck's `toWhole`, which matches the log's raw field for steady hits (8.8 shows 8). The game rolls whole points: 3606 (9 to 11) hit 9 / 10 / 11 on 193 / 370 / 203 bolts, and amount equals raw on those, so nothing fractional rides on the roll. 6350 and 6352 show the same half weight ends. `sim.Roll` now rounds its roll to the nearest point, and the spell power bonus comes on top, so logcheck's floor gives the game's raw. Averages stay the same for whole ranges (goldens move by under 0.4%). After `-redo` the 3606 raw flags went from 36 to 5 and 6350 from 39 to 18. What's left is the dungeon mobs (Wailing Caverns, see "Dungeon mobs take about 2 less") and 6351 about 3 high (separate). Melee is unchanged (its own random source): our white swings at one attack power don't form a flat range, so their ends tell nothing.

### Flametongue Attack never fired in the sim

- **Flag**: `Flametongue Attack (10444/29469/29470): never` and `procs`.
- **Done**: 2026-11-08. The sim keys the imbue proc under Flametongue Weapon's rank, the log under Flametongue Attack. `nameAliases` in `tools/logcheck/report.go` now pairs them. After `-redo` the never and procs rows are gone, a raw row is left in 3 windows (the AP and spell power gap above).

### Earth Shock raw about 20% high in the sim

- **Flag**: `Earth Shock (8045/8046/10412): raw`.
- **Done**: 2026-11-08. The game leaves the Stormstrike mark out of the log's raw field (amount over raw is 1.004 with no Stormstrike before it, 1.202 right after one), but the sim put it in the spell's multiplier. `applyStormstrike` in `sim/shaman/stormstrike.go` now adds the mark after the damage calc for Earth Shock, Lightning Bolt and Chain Lightning, with the same damage and threat (shaman tests unchanged). After `-redo` Earth Shock 10412 went from 6 windows to 1 and 8046 cleared.

### Wrong character from history and items

- **Flag**: `sheet`, `Melee: raw` (31 vs 3.0 in `110526_011432 02:53:44`, the sim swung unarmed).
- **Done**: 2026-11-08. logcheck keeps gear slots a history list dropped (`historyGear`), uses the client's enchant stats when the sim's differ, adds Forever random suffixes from the item link's bonus IDs (`ItemBonus`, `RandPropPoints`), and falls back to the export's main-hand imbue when the log has no imbue proc (Rockbiter: AP gap -103.5 to -10.5 in 10:49 Nov 5).

### Rotation and fight differences

- **Done**: 2026-11-08. Into `known.json`: Searing Totem `procs` (the sim's player barely melees) and Earthbind `never` / `procs` (we drop it by hand), plus the Oct 21 Earth Shock 8042 and Lightning Bolt 403 `raw` rows (the log predates hotfix 113380, and the old rank 1 values fit it exactly). Single absorbs, partial resists, immunes (Nature-immune mobs) and evades are noise.

### Audit stops on a history record whose gear is a JSON array

- **Flag**: none. The whole `-audit` run exits before any window runs, so nothing new gets checked.
- **Windows**: all. Error: `~/forever-logs/history/Player-6940-0038ED1A.jsonl:194: json: cannot unmarshal array into Go struct field historyRecord.gear of type map[string]jsontext.Value`. The record is dated 2026-11-05 02:49:32. Its `gear` is `[null,null,null,{...Primitive Mantle...},...]`.
- **What we think**: the addon saves the gear as a Lua table. When the low slots are empty (a new character), the table has no string keys and serializes as an array with nulls, not an object. `historyRecord.Gear` in `tools/logcheck/history.go` is a `map[string]json.RawMessage`, so it rejects the array.
- **Next step**: let `Gear` take both shapes (decode an array into slot keys "1".."n", skipping nulls), or make the addon always write an object. Then rerun `-audit`.
- **Done**: 2026-11-08. `historyGear` in `tools/logcheck/history.go` now takes both shapes (an array becomes slots "1".."n", nulls skipped). The audit then ran, but 4 windows failed with `SpellItemEnchantment.csv: EOF`, because parallel windows downloaded the same wago table and one read it half written. `download` in `tools/logcheck/wago.go` now writes a temporary file and renames it, and `-audit` reruns a window whose last run failed (`tools/logcheck/audit.go`).

### Low level gear missing from the sim's database

- **Flag**: `sheet`, and `Melee: raw` at mob levels 6 and 7.
- **Windows**:
  - `WoWCombatLog-101626_165126.txt 23:45:55-23:59:16` (Bayov-Oom, `Player-4620-01872808`, level 6). The sheet has Armor 170 and AP 97, but the sim has 38 and 48. Melee raw damage is 28.9 avg in 32 hits at level 6 and 30.4 in 18 hits at level 7. The sim's is 3.0 at both levels.
- **What we think**: logcheck built the wrong character. All 9 worn items are left off as "not in the sim's database": Primitive Mantle (154), Ragged Leather Vest (1364), Belt (1369), Boots (1367) and Bracers (1370), Dust-covered Leggings (4921), Battleworn Leather Gloves (4914), Flimsy Chain Cloak (2652) and Primitive Walking Stick (5778). So the sim swings unarmed (3 damage), with too little armor and AP. The sim's item DB leaves out the grey and white starter gear a new character wears. `character.equip` in `tools/logcheck/export.go` skips any item missing from `core.ItemsByID`. Every new character's first windows will flag like this, so their Melee rows don't tell us anything about the sim. The outcome rows and Earth Shock fit.
- **Next step**: When an item is missing from the DB, have `equip` build it from the client's item tables (logcheck already loads them for the wago build). It needs the weapon damage, speed, armor and stats. Another option is to add the low level items to the sim's DB. Until then, the audit could skip a window whose weapon is missing instead of flagging it.
- **Done**: 2026-10-18. gen_db already builds these items, but it writes the grey and white gear and anything below item level 10 to `assets/database/leftover_db.bin`, which only the UI loads. logcheck now adds the leftover items to the sim's item table at startup (`addLeftoverItems` in `tools/logcheck/export.go`). They match the sheet: Kolkar Hammer 5-11 at 2.4 speed, and Armor 170 = 170 at 23:45. With `-redo` the window's `Melee: raw` flag is gone. Only Primitive Mantle (154) is still left off. It's a shirt with no stats.
