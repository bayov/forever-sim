# Elite, trash and dungeon-boss white swings on players, Forever (Warcraft Logs)

60 records (14 raid reports, 46 dungeon runs). Skipped swings: {'no level': 2977, 'player under 60': 68995, 'no player level': 7800}.

## Glancing by NPC level (players' white swings in raid reports: checks the level field)

| NPC level | swings | glance | 95% |
|---|---|---|---|
| 58 | 44 | 15.9% | 7.9-29.4 |
| 59 | 30 | 6.7% | 1.8-21.3 |
| 60 | 1444 | 11.1% | 9.6-12.9 |
| 61 | 22907 | 23.1% | 22.6-23.6 |
| 62 | 19308 | 33.9% | 33.2-34.5 |
| 63 | 67569 | 47.6% | 47.3-48.0 |

## Crit by attacker, level gap and defender

Expected crits are the sums of each swing's chance under each rule (table not full); "z" is (observed - expected) / sqrt(sum p(1-p)).

| attacker | gap | defender | class | swings | mean Defense | crit | crit % (95%) | Classic exp | z | Forever exp | z | miss | dodge | parry | block | crush |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| dungeon boss | -1 | tank (sheet) | all | 142 | 351 | 0 | 0.00 (0.0-2.6) | 3.9 | -2.0 | 0.0 | +0.0 | 9.2 | 8.5 | 7.7 | 48.6 | 0.0 |
| dungeon boss | -1 | tank (sheet) | Paladin | 50 | 353 | 0 | 0.00 (0.0-7.1) | 1.3 | -1.2 | 0.0 | +0.0 | 4.0 | 10.0 | 12.0 | 54.0 | 0.0 |
| dungeon boss | -1 | tank (sheet) | Warrior | 92 | 350 | 0 | 0.00 (-0.0-4.0) | 2.6 | -1.6 | 0.0 | +0.0 | 12.0 | 7.6 | 5.4 | 45.7 | 0.0 |
| dungeon boss | -1 | tank class, no sheet | all | 90 | ? | 5 | 5.56 (2.4-12.4) | - | - | - | - | 13.3 | 14.4 | 0.0 | 0.0 | 0.0 |
| dungeon boss | -1 | tank class, no sheet | Druid | 90 | ? | 5 | 5.56 (2.4-12.4) | - | - | - | - | 13.3 | 14.4 | 0.0 | 0.0 | 0.0 |
| dungeon boss | -2 | tank (sheet) | all | 107 | 350 | 2 | 1.87 (0.5-6.6) | 2.8 | -0.5 | 0.0 | +inf | 13.1 | 12.1 | 12.1 | 39.3 | 0.0 |
| dungeon boss | -2 | tank (sheet) | Warrior | 78 | 344 | 2 | 2.56 (0.7-8.9) | 2.2 | -0.1 | 0.0 | +inf | 11.5 | 14.1 | 11.5 | 35.9 | 0.0 |
| dungeon boss | -2 | tank class, no sheet | all | 72 | ? | 5 | 6.94 (3.0-15.2) | - | - | - | - | 23.6 | 15.3 | 0.0 | 0.0 | 0.0 |
| dungeon boss | -2 | tank class, no sheet | Druid | 72 | ? | 5 | 6.94 (3.0-15.2) | - | - | - | - | 23.6 | 15.3 | 0.0 | 0.0 | 0.0 |
| dungeon boss | 0 | tank (sheet) | all | 731 | 337 | 21 | 2.87 (1.9-4.4) | 25.6 | -0.9 | 0.0 | +inf | 13.1 | 15.5 | 4.5 | 22.0 | 0.0 |
| dungeon boss | 0 | tank (sheet) | Druid | 300 | 317 | 8 | 2.67 (1.4-5.2) | 12.9 | -1.4 | 0.0 | +inf | 15.7 | 22.7 | 0.0 | 0.0 | 0.0 |
| dungeon boss | 0 | tank (sheet) | Paladin | 84 | 352 | 5 | 5.95 (2.6-13.2) | 2.4 | +1.7 | 0.0 | +inf | 9.5 | 10.7 | 9.5 | 26.2 | 0.0 |
| dungeon boss | 0 | tank (sheet) | Warrior | 337 | 353 | 8 | 2.37 (1.2-4.6) | 9.7 | -0.6 | 0.0 | +inf | 11.0 | 10.7 | 7.4 | 41.2 | 0.0 |
| dungeon boss | 1 | tank (sheet) | all | 521 | 335 | 20 | 3.84 (2.5-5.9) | 19.9 | +0.0 | 0.1 | +87.6 | 10.6 | 9.4 | 6.7 | 32.1 | 0.0 |
| dungeon boss | 1 | tank (sheet) | Druid | 78 | 320 | 5 | 6.41 (2.8-14.1) | 3.4 | +0.9 | 0.0 | +22.6 | 6.4 | 16.7 | 0.0 | 0.0 | 0.0 |
| dungeon boss | 1 | tank (sheet) | Paladin | 368 | 336 | 15 | 4.08 (2.5-6.6) | 13.9 | +0.3 | 0.0 | +inf | 12.0 | 7.1 | 7.9 | 37.2 | 0.0 |
| dungeon boss | 1 | tank (sheet) | Warrior | 74 | 344 | 0 | 0.00 (0.0-4.9) | 2.5 | -1.6 | 0.0 | -0.0 | 8.1 | 13.5 | 8.1 | 40.5 | 0.0 |
| dungeon boss | 2 | tank (sheet) | all | 525 | 359 | 11 | 2.10 (1.2-3.7) | 16.9 | -1.5 | 0.1 | +29.5 | 5.7 | 7.8 | 9.9 | 41.0 | 0.0 |
| dungeon boss | 2 | tank (sheet) | Paladin | 299 | 369 | 7 | 2.34 (1.1-4.8) | 9.0 | -0.7 | 0.0 | +45.1 | 5.4 | 6.7 | 11.4 | 44.5 | 0.0 |
| dungeon boss | 2 | tank (sheet) | Warrior | 179 | 355 | 3 | 1.68 (0.6-4.8) | 5.7 | -1.2 | 0.0 | +19.2 | 6.7 | 8.9 | 9.5 | 45.8 | 0.0 |
| dungeon boss | 2 | tank class, no sheet | all | 59 | ? | 1 | 1.69 (0.3-9.0) | - | - | - | - | 10.2 | 11.9 | 11.9 | 49.2 | 0.0 |
| dungeon boss | 3 | tank (sheet) | all | 274 | 407 | 4 | 1.46 (0.6-3.7) | 4.8 | -0.4 | 0.0 | +25.7 | 8.4 | 14.6 | 10.9 | 37.6 | 8.4 |
| dungeon boss | 3 | tank (sheet) | Paladin | 115 | 459 | 0 | 0.00 (0.0-3.2) | 0.2 | -0.5 | 0.0 | -0.2 | 12.2 | 17.4 | 18.3 | 30.4 | 8.7 |
| dungeon boss | 3 | tank (sheet) | Warrior | 159 | 368 | 4 | 2.52 (1.0-6.3) | 4.5 | -0.3 | 0.0 | +inf | 5.7 | 12.6 | 5.7 | 42.8 | 8.2 |
| dungeon boss | all | tank (sheet) | all | 2317 | 351 | 58 | 2.50 (1.9-3.2) | 74.4 | -1.9 | 0.2 | +125.7 | 10.0 | 11.9 | 7.6 | 33.0 | 1.0 |
| dungeon boss | all | tank class, no sheet | all | 244 | ? | 11 | 4.51 (2.5-7.9) | - | - | - | - | 15.2 | 15.2 | 2.9 | 11.9 | 0.0 |
| dungeon elite | -1 | non-tank | all | 257 | 300 | 8 | 3.11 (1.6-6.0) | 12.3 | -1.3 | 0.0 | +inf | 5.8 | 25.3 | 5.8 | 0.0 | 0.0 |
| dungeon elite | -1 | non-tank | non-tank | 257 | 300 | 8 | 3.11 (1.6-6.0) | 12.3 | -1.3 | 0.0 | +inf | 5.8 | 25.3 | 5.8 | 0.0 | 0.0 |
| dungeon elite | -1 | tank (sheet) | all | 4681 | 369 | 83 | 1.77 (1.4-2.2) | 106.1 | -2.3 | 0.0 | +inf | 8.9 | 9.8 | 10.6 | 29.0 | 0.0 |
| dungeon elite | -1 | tank (sheet) | Druid | 122 | 309 | 6 | 4.92 (2.3-10.3) | 5.4 | +0.3 | 0.0 | +inf | 14.8 | 14.8 | 0.0 | 0.0 | 0.0 |
| dungeon elite | -1 | tank (sheet) | Paladin | 1561 | 386 | 23 | 1.47 (1.0-2.2) | 32.6 | -1.7 | 0.0 | +inf | 9.9 | 7.6 | 14.0 | 36.3 | 0.0 |
| dungeon elite | -1 | tank (sheet) | Shaman | 72 | 300 | 3 | 4.17 (1.4-11.5) | 3.5 | -0.3 | 0.0 | +inf | 5.6 | 5.6 | 8.3 | 0.0 | 0.0 |
| dungeon elite | -1 | tank (sheet) | Warrior | 2926 | 365 | 51 | 1.74 (1.3-2.3) | 64.7 | -1.7 | 0.0 | +inf | 8.2 | 10.8 | 9.3 | 27.1 | 0.0 |
| dungeon elite | -1 | tank class, no sheet | all | 565 | ? | 16 | 2.83 (1.8-4.6) | - | - | - | - | 6.0 | 9.0 | 10.8 | 27.6 | 0.0 |
| dungeon elite | -1 | tank class, no sheet | Paladin | 355 | ? | 6 | 1.69 (0.8-3.6) | - | - | - | - | 6.8 | 9.3 | 13.5 | 33.2 | 0.0 |
| dungeon elite | -1 | tank class, no sheet | Shaman | 79 | ? | 5 | 6.33 (2.7-14.0) | - | - | - | - | 2.5 | 6.3 | 8.9 | 0.0 | 0.0 |
| dungeon elite | -1 | tank class, no sheet | Warrior | 131 | ? | 5 | 3.82 (1.6-8.6) | - | - | - | - | 6.1 | 9.9 | 4.6 | 29.0 | 0.0 |
| dungeon elite | -2 | non-tank | all | 85 | 300 | 4 | 4.71 (1.8-11.5) | 3.9 | +0.0 | 0.0 | +inf | 4.7 | 25.9 | 3.5 | 0.0 | 0.0 |
| dungeon elite | -2 | non-tank | non-tank | 85 | 300 | 4 | 4.71 (1.8-11.5) | 3.9 | +0.0 | 0.0 | +inf | 4.7 | 25.9 | 3.5 | 0.0 | 0.0 |
| dungeon elite | -2 | tank (sheet) | all | 2748 | 366 | 45 | 1.64 (1.2-2.2) | 56.6 | -1.6 | 0.0 | +inf | 10.5 | 11.2 | 10.0 | 30.7 | 0.0 |
| dungeon elite | -2 | tank (sheet) | Druid | 108 | 304 | 3 | 2.78 (0.9-7.9) | 4.8 | -0.8 | 0.0 | +inf | 15.7 | 16.7 | 0.0 | 0.0 | 0.0 |
| dungeon elite | -2 | tank (sheet) | Paladin | 755 | 370 | 13 | 1.72 (1.0-2.9) | 16.8 | -0.9 | 0.0 | +inf | 10.9 | 8.9 | 12.7 | 37.6 | 0.0 |
| dungeon elite | -2 | tank (sheet) | Warrior | 1868 | 369 | 27 | 1.45 (1.0-2.1) | 34.2 | -1.3 | 0.0 | +inf | 10.0 | 11.9 | 9.4 | 30.0 | 0.0 |
| dungeon elite | -2 | tank class, no sheet | all | 270 | ? | 2 | 0.74 (0.2-2.7) | - | - | - | - | 5.6 | 8.9 | 9.3 | 33.0 | 0.0 |
| dungeon elite | -2 | tank class, no sheet | Paladin | 184 | ? | 1 | 0.54 (0.1-3.0) | - | - | - | - | 5.4 | 10.3 | 10.9 | 34.8 | 0.0 |
| dungeon elite | -2 | tank class, no sheet | Warrior | 64 | ? | 1 | 1.56 (0.3-8.3) | - | - | - | - | 6.2 | 4.7 | 7.8 | 39.1 | 0.0 |
| dungeon elite | -3 | tank (sheet) | all | 618 | 351 | 15 | 2.43 (1.5-4.0) | 14.5 | +0.1 | 0.0 | +inf | 16.3 | 8.4 | 12.5 | 31.6 | 0.0 |
| dungeon elite | -3 | tank (sheet) | Paladin | 448 | 349 | 11 | 2.46 (1.4-4.3) | 10.9 | +0.0 | 0.0 | +inf | 14.3 | 7.8 | 12.7 | 35.0 | 0.0 |
| dungeon elite | -3 | tank (sheet) | Warrior | 170 | 357 | 4 | 2.35 (0.9-5.9) | 3.6 | +0.2 | 0.0 | +inf | 21.8 | 10.0 | 11.8 | 22.4 | 0.0 |
| dungeon elite | -3 | tank class, no sheet | all | 90 | ? | 5 | 5.56 (2.4-12.4) | - | - | - | - | 25.6 | 16.7 | 0.0 | 0.0 | 0.0 |
| dungeon elite | -3 | tank class, no sheet | Druid | 90 | ? | 5 | 5.56 (2.4-12.4) | - | - | - | - | 25.6 | 16.7 | 0.0 | 0.0 | 0.0 |
| dungeon elite | -5 | tank (sheet) | all | 105 | 345 | 1 | 0.95 (0.2-5.2) | 2.3 | -0.9 | 0.0 | +inf | 9.5 | 10.5 | 13.3 | 35.2 | 0.0 |
| dungeon elite | -5 | tank (sheet) | Warrior | 104 | 345 | 1 | 0.96 (0.2-5.2) | 2.3 | -0.9 | 0.0 | +inf | 9.6 | 10.6 | 13.5 | 35.6 | 0.0 |
| dungeon elite | -5 | tank class, no sheet | all | 89 | ? | 1 | 1.12 (0.2-6.1) | - | - | - | - | 6.7 | 12.4 | 0.0 | 0.0 | 0.0 |
| dungeon elite | -5 | tank class, no sheet | Druid | 89 | ? | 1 | 1.12 (0.2-6.1) | - | - | - | - | 6.7 | 12.4 | 0.0 | 0.0 | 0.0 |
| dungeon elite | -6 | tank (sheet) | all | 59 | 343 | 2 | 3.39 (0.9-11.5) | 1.2 | +0.7 | 0.0 | +inf | 6.8 | 11.9 | 13.6 | 39.0 | 0.0 |
| dungeon elite | -6 | tank (sheet) | Warrior | 57 | 345 | 2 | 3.51 (1.0-11.9) | 1.1 | +0.8 | 0.0 | +inf | 7.0 | 12.3 | 14.0 | 40.4 | 0.0 |
| dungeon elite | 0 | non-tank | all | 207 | 300 | 9 | 4.35 (2.3-8.1) | 10.4 | -0.4 | 0.0 | +inf | 1.4 | 26.6 | 9.2 | 0.0 | 0.0 |
| dungeon elite | 0 | non-tank | non-tank | 207 | 300 | 9 | 4.35 (2.3-8.1) | 10.4 | -0.4 | 0.0 | +inf | 1.4 | 26.6 | 9.2 | 0.0 | 0.0 |
| dungeon elite | 0 | tank (sheet) | all | 4107 | 363 | 79 | 1.92 (1.5-2.4) | 109.6 | -3.0 | 0.0 | +inf | 9.6 | 9.6 | 9.0 | 30.3 | 0.0 |
| dungeon elite | 0 | tank (sheet) | Druid | 155 | 304 | 13 | 8.39 (5.0-13.8) | 7.5 | +2.1 | 0.0 | +inf | 11.6 | 16.8 | 0.0 | 0.0 | 0.0 |
| dungeon elite | 0 | tank (sheet) | Paladin | 1435 | 382 | 32 | 2.23 (1.6-3.1) | 33.0 | -0.2 | 0.0 | +inf | 9.1 | 7.7 | 10.7 | 36.7 | 0.0 |
| dungeon elite | 0 | tank (sheet) | Shaman | 71 | 300 | 2 | 2.82 (0.8-9.7) | 3.5 | -0.8 | 0.0 | +inf | 9.9 | 2.8 | 2.8 | 0.0 | 0.0 |
| dungeon elite | 0 | tank (sheet) | Warrior | 2446 | 358 | 32 | 1.31 (0.9-1.8) | 65.6 | -4.2 | 0.0 | +inf | 9.9 | 10.5 | 8.8 | 29.4 | 0.0 |
| dungeon elite | 0 | tank class, no sheet | all | 518 | ? | 8 | 1.54 (0.8-3.0) | - | - | - | - | 12.2 | 10.4 | 8.7 | 30.5 | 0.0 |
| dungeon elite | 0 | tank class, no sheet | Paladin | 308 | ? | 5 | 1.62 (0.7-3.7) | - | - | - | - | 10.1 | 13.6 | 11.0 | 29.5 | 0.0 |
| dungeon elite | 0 | tank class, no sheet | Warrior | 185 | ? | 2 | 1.08 (0.3-3.9) | - | - | - | - | 17.3 | 5.9 | 4.9 | 36.2 | 0.0 |
| dungeon elite | 1 | tank (sheet) | all | 1304 | 357 | 31 | 2.38 (1.7-3.4) | 41.1 | -1.6 | 0.5 | +42.2 | 12.2 | 10.7 | 8.9 | 24.3 | 0.0 |
| dungeon elite | 1 | tank (sheet) | Druid | 228 | 301 | 16 | 7.02 (4.4-11.1) | 11.7 | +1.3 | 0.4 | +24.0 | 20.6 | 18.0 | 0.0 | 0.0 | 0.0 |
| dungeon elite | 1 | tank (sheet) | Paladin | 327 | 419 | 4 | 1.22 (0.5-3.1) | 4.2 | -0.1 | 0.0 | +18.5 | 8.6 | 7.3 | 15.3 | 33.3 | 0.0 |
| dungeon elite | 1 | tank (sheet) | Warrior | 726 | 348 | 8 | 1.10 (0.6-2.2) | 23.9 | -3.3 | 0.0 | +89.4 | 11.2 | 10.1 | 9.0 | 28.7 | 0.0 |
| dungeon elite | 1 | tank class, no sheet | all | 143 | ? | 1 | 0.70 (0.1-3.9) | - | - | - | - | 15.4 | 11.9 | 14.0 | 37.1 | 0.0 |
| dungeon elite | 1 | tank class, no sheet | Paladin | 77 | ? | 0 | 0.00 (0.0-4.8) | - | - | - | - | 9.1 | 15.6 | 16.9 | 27.3 | 0.0 |
| dungeon elite | 1 | tank class, no sheet | Warrior | 64 | ? | 0 | 0.00 (0.0-5.7) | - | - | - | - | 23.4 | 7.8 | 10.9 | 50.0 | 0.0 |
| dungeon elite | 2 | tank (sheet) | all | 245 | 350 | 5 | 2.04 (0.9-4.7) | 8.6 | -1.3 | 0.0 | +27.5 | 7.8 | 11.8 | 9.4 | 34.3 | 0.0 |
| dungeon elite | 2 | tank (sheet) | Paladin | 64 | 375 | 1 | 1.56 (0.3-8.3) | 1.8 | -0.6 | 0.0 | +inf | 12.5 | 10.9 | 12.5 | 37.5 | 0.0 |
| dungeon elite | 2 | tank (sheet) | Warrior | 171 | 343 | 2 | 1.17 (0.3-4.2) | 6.3 | -1.7 | 0.0 | +inf | 6.4 | 12.3 | 8.8 | 35.1 | 0.0 |
| dungeon elite | 2 | tank class, no sheet | all | 54 | ? | 0 | 0.00 (0.0-6.6) | - | - | - | - | 0.0 | 18.5 | 13.0 | 55.6 | 0.0 |
| dungeon elite | all | non-tank | all | 568 | 300 | 22 | 3.87 (2.6-5.8) | 27.5 | -1.1 | 0.0 | +131.5 | 4.8 | 25.4 | 6.9 | 0.0 | 0.0 |
| dungeon elite | all | tank (sheet) | all | 13890 | 364 | 261 | 1.88 (1.7-2.1) | 340.7 | -4.4 | 0.6 | +350.0 | 10.1 | 10.1 | 9.9 | 29.6 | 0.0 |
| dungeon elite | all | tank class, no sheet | all | 1778 | ? | 35 | 1.97 (1.4-2.7) | - | - | - | - | 9.5 | 10.8 | 8.9 | 27.3 | 0.0 |
| dungeon normal | -1 | tank (sheet) | all | 4588 | 338 | 142 | 3.10 (2.6-3.6) | 150.5 | -0.7 | 0.0 | +inf | 9.9 | 10.7 | 7.0 | 18.7 | 0.0 |
| dungeon normal | -1 | tank (sheet) | Druid | 1180 | 319 | 46 | 3.90 (2.9-5.2) | 47.7 | -0.3 | 0.0 | +inf | 8.8 | 18.9 | 0.0 | 0.0 | 0.0 |
| dungeon normal | -1 | tank (sheet) | Paladin | 1338 | 346 | 43 | 3.21 (2.4-4.3) | 39.8 | +0.5 | 0.0 | +inf | 7.8 | 6.6 | 9.3 | 31.8 | 0.0 |
| dungeon normal | -1 | tank (sheet) | Shaman | 68 | 300 | 1 | 1.47 (0.3-7.9) | 3.3 | -1.3 | 0.0 | +inf | 11.8 | 4.4 | 0.0 | 0.0 | 0.0 |
| dungeon normal | -1 | tank (sheet) | Warrior | 2002 | 346 | 52 | 2.60 (2.0-3.4) | 59.7 | -1.0 | 0.0 | +inf | 12.0 | 8.9 | 9.7 | 21.7 | 0.0 |
| dungeon normal | -1 | tank class, no sheet | all | 151 | ? | 6 | 3.97 (1.8-8.4) | - | - | - | - | 11.3 | 15.9 | 1.3 | 4.0 | 0.0 |
| dungeon normal | -1 | tank class, no sheet | Druid | 113 | ? | 3 | 2.65 (0.9-7.5) | - | - | - | - | 14.2 | 19.5 | 0.0 | 0.0 | 0.0 |
| dungeon normal | -2 | non-tank | all | 109 | 300 | 9 | 8.26 (4.4-15.0) | 5.0 | +1.8 | 0.0 | +inf | 3.7 | 22.0 | 6.4 | 0.0 | 0.0 |
| dungeon normal | -2 | non-tank | non-tank | 109 | 300 | 9 | 8.26 (4.4-15.0) | 5.0 | +1.8 | 0.0 | +inf | 3.7 | 22.0 | 6.4 | 0.0 | 0.0 |
| dungeon normal | -2 | tank (sheet) | all | 5503 | 343 | 149 | 2.71 (2.3-3.2) | 159.8 | -0.9 | 0.0 | +inf | 8.4 | 11.8 | 6.6 | 18.6 | 0.0 |
| dungeon normal | -2 | tank (sheet) | Druid | 1338 | 314 | 55 | 4.11 (3.2-5.3) | 54.2 | +0.1 | 0.0 | +inf | 5.9 | 22.1 | 0.0 | 0.0 | 0.0 |
| dungeon normal | -2 | tank (sheet) | Paladin | 1369 | 361 | 36 | 2.63 (1.9-3.6) | 30.9 | +0.9 | 0.0 | +inf | 9.1 | 8.2 | 9.1 | 30.3 | 0.0 |
| dungeon normal | -2 | tank (sheet) | Shaman | 86 | 300 | 5 | 5.81 (2.5-12.9) | 4.0 | +0.5 | 0.0 | +inf | 2.3 | 1.2 | 0.0 | 0.0 | 0.0 |
| dungeon normal | -2 | tank (sheet) | Warrior | 2710 | 350 | 53 | 1.96 (1.5-2.5) | 70.8 | -2.2 | 0.0 | +inf | 9.4 | 8.9 | 8.7 | 22.5 | 0.0 |
| dungeon normal | -2 | tank class, no sheet | all | 451 | ? | 12 | 2.66 (1.5-4.6) | - | - | - | - | 10.4 | 14.6 | 1.6 | 5.5 | 0.0 |
| dungeon normal | -2 | tank class, no sheet | Druid | 368 | ? | 12 | 3.26 (1.9-5.6) | - | - | - | - | 10.9 | 17.1 | 0.0 | 0.0 | 0.0 |
| dungeon normal | -2 | tank class, no sheet | Paladin | 65 | ? | 0 | 0.00 (0.0-5.6) | - | - | - | - | 9.2 | 4.6 | 10.8 | 35.4 | 0.0 |
| dungeon normal | -3 | non-tank | all | 95 | 300 | 4 | 4.21 (1.6-10.3) | 4.2 | -0.1 | 0.0 | +inf | 8.4 | 8.4 | 9.5 | 0.0 | 0.0 |
| dungeon normal | -3 | non-tank | non-tank | 95 | 300 | 4 | 4.21 (1.6-10.3) | 4.2 | -0.1 | 0.0 | +inf | 8.4 | 8.4 | 9.5 | 0.0 | 0.0 |
| dungeon normal | -3 | tank (sheet) | all | 2552 | 343 | 60 | 2.35 (1.8-3.0) | 68.8 | -1.1 | 0.0 | +inf | 9.1 | 10.1 | 8.0 | 19.8 | 0.0 |
| dungeon normal | -3 | tank (sheet) | Druid | 420 | 316 | 13 | 3.10 (1.8-5.2) | 15.9 | -0.7 | 0.0 | +inf | 5.2 | 19.8 | 0.0 | 0.0 | 0.0 |
| dungeon normal | -3 | tank (sheet) | Paladin | 656 | 358 | 7 | 1.07 (0.5-2.2) | 14.0 | -1.9 | 0.0 | +inf | 10.2 | 6.7 | 12.2 | 28.8 | 0.0 |
| dungeon normal | -3 | tank (sheet) | Shaman | 104 | 300 | 5 | 4.81 (2.1-10.8) | 4.6 | +0.2 | 0.0 | +inf | 19.2 | 6.7 | 0.0 | 0.0 | 0.0 |
| dungeon normal | -3 | tank (sheet) | Warrior | 1372 | 347 | 35 | 2.55 (1.8-3.5) | 34.3 | +0.1 | 0.0 | +inf | 8.9 | 9.1 | 9.0 | 23.1 | 0.0 |
| dungeon normal | -3 | tank class, no sheet | all | 459 | ? | 18 | 3.92 (2.5-6.1) | - | - | - | - | 7.8 | 12.9 | 1.7 | 0.9 | 0.0 |
| dungeon normal | -3 | tank class, no sheet | Druid | 392 | ? | 17 | 4.34 (2.7-6.8) | - | - | - | - | 7.7 | 13.8 | 0.0 | 0.0 | 0.0 |
| dungeon normal | -4 | non-tank | all | 101 | 300 | 6 | 5.94 (2.8-12.4) | 4.2 | +0.9 | 0.0 | +inf | 10.9 | 15.8 | 4.0 | 0.0 | 0.0 |
| dungeon normal | -4 | non-tank | non-tank | 101 | 300 | 6 | 5.94 (2.8-12.4) | 4.2 | +0.9 | 0.0 | +inf | 10.9 | 15.8 | 4.0 | 0.0 | 0.0 |
| dungeon normal | -4 | tank (sheet) | all | 1164 | 345 | 11 | 0.95 (0.5-1.7) | 28.2 | -3.3 | 0.0 | +inf | 12.9 | 7.6 | 7.6 | 23.5 | 0.0 |
| dungeon normal | -4 | tank (sheet) | Paladin | 360 | 347 | 5 | 1.39 (0.6-3.2) | 8.4 | -1.2 | 0.0 | +inf | 13.3 | 7.2 | 8.1 | 23.1 | 0.0 |
| dungeon normal | -4 | tank (sheet) | Warrior | 747 | 347 | 6 | 0.80 (0.4-1.7) | 17.4 | -2.8 | 0.0 | +inf | 12.3 | 7.9 | 8.0 | 25.4 | 0.0 |
| dungeon normal | -4 | tank class, no sheet | all | 369 | ? | 14 | 3.79 (2.3-6.3) | - | - | - | - | 12.5 | 12.7 | 0.5 | 0.5 | 0.0 |
| dungeon normal | -4 | tank class, no sheet | Druid | 332 | ? | 14 | 4.22 (2.5-7.0) | - | - | - | - | 12.3 | 13.3 | 0.0 | 0.0 | 0.0 |
| dungeon normal | -5 | non-tank | all | 57 | 300 | 3 | 5.26 (1.8-14.4) | 2.3 | +0.5 | 0.0 | +inf | 3.5 | 31.6 | 7.0 | 0.0 | 0.0 |
| dungeon normal | -5 | non-tank | non-tank | 57 | 300 | 3 | 5.26 (1.8-14.4) | 2.3 | +0.5 | 0.0 | +inf | 3.5 | 31.6 | 7.0 | 0.0 | 0.0 |
| dungeon normal | -5 | tank (sheet) | all | 744 | 337 | 17 | 2.28 (1.4-3.6) | 18.8 | -0.4 | 0.0 | +inf | 9.5 | 8.7 | 9.1 | 20.3 | 0.0 |
| dungeon normal | -5 | tank (sheet) | Paladin | 175 | 330 | 5 | 2.86 (1.2-6.5) | 5.0 | +0.0 | 0.0 | +inf | 9.7 | 8.6 | 9.1 | 13.1 | 0.0 |
| dungeon normal | -5 | tank (sheet) | Warrior | 545 | 341 | 12 | 2.20 (1.3-3.8) | 12.9 | -0.3 | 0.0 | +inf | 9.5 | 9.0 | 9.5 | 23.5 | 0.0 |
| dungeon normal | -5 | tank class, no sheet | all | 252 | ? | 6 | 2.38 (1.1-5.1) | - | - | - | - | 10.7 | 14.7 | 1.6 | 4.4 | 0.0 |
| dungeon normal | -5 | tank class, no sheet | Druid | 211 | ? | 5 | 2.37 (1.0-5.4) | - | - | - | - | 10.0 | 15.2 | 0.0 | 0.0 | 0.0 |
| dungeon normal | -6 | tank (sheet) | all | 142 | 358 | 1 | 0.70 (0.1-3.9) | 2.2 | -0.8 | 0.0 | +inf | 5.6 | 19.7 | 8.5 | 24.6 | 0.0 |
| dungeon normal | -6 | tank (sheet) | Warrior | 130 | 363 | 1 | 0.77 (0.1-4.2) | 1.7 | -0.6 | 0.0 | +inf | 6.2 | 20.8 | 9.2 | 26.9 | 0.0 |
| dungeon normal | -6 | tank class, no sheet | all | 129 | ? | 2 | 1.55 (0.4-5.5) | - | - | - | - | 7.0 | 6.2 | 2.3 | 6.2 | 0.0 |
| dungeon normal | -6 | tank class, no sheet | Druid | 105 | ? | 2 | 1.90 (0.5-6.7) | - | - | - | - | 6.7 | 6.7 | 0.0 | 0.0 | 0.0 |
| dungeon normal | -7 | tank (sheet) | all | 133 | 345 | 0 | 0.00 (-0.0-2.8) | 2.4 | -1.6 | 0.0 | +0.0 | 9.0 | 10.5 | 13.5 | 26.3 | 0.0 |
| dungeon normal | -7 | tank (sheet) | Warrior | 133 | 345 | 0 | 0.00 (-0.0-2.8) | 2.4 | -1.6 | 0.0 | +0.0 | 9.0 | 10.5 | 13.5 | 26.3 | 0.0 |
| dungeon normal | 0 | tank (sheet) | all | 2267 | 329 | 99 | 4.37 (3.6-5.3) | 87.0 | +1.3 | 0.0 | +inf | 8.5 | 11.2 | 4.9 | 16.5 | 0.0 |
| dungeon normal | 0 | tank (sheet) | Druid | 679 | 307 | 33 | 4.86 (3.5-6.7) | 32.1 | +0.2 | 0.0 | +inf | 8.5 | 20.3 | 0.0 | 0.0 | 0.0 |
| dungeon normal | 0 | tank (sheet) | Paladin | 921 | 342 | 42 | 4.56 (3.4-6.1) | 30.9 | +2.0 | 0.0 | +inf | 7.3 | 6.3 | 7.5 | 28.1 | 0.0 |
| dungeon normal | 0 | tank (sheet) | Shaman | 104 | 300 | 4 | 3.85 (1.5-9.5) | 5.2 | -0.5 | 0.0 | +inf | 6.7 | 2.9 | 0.0 | 0.0 | 0.0 |
| dungeon normal | 0 | tank (sheet) | Warrior | 563 | 342 | 20 | 3.55 (2.3-5.4) | 18.7 | +0.3 | 0.0 | +inf | 10.8 | 9.6 | 7.3 | 20.6 | 0.0 |
| dungeon normal | 1 | tank (sheet) | all | 290 | 339 | 8 | 2.76 (1.4-5.3) | 10.5 | -0.8 | 0.0 | +inf | 5.2 | 4.1 | 11.0 | 28.6 | 0.0 |
| dungeon normal | 1 | tank (sheet) | Paladin | 265 | 338 | 6 | 2.26 (1.0-4.9) | 9.7 | -1.2 | 0.0 | +inf | 5.7 | 3.0 | 12.1 | 28.7 | 0.0 |
| dungeon normal | all | non-tank | all | 477 | 300 | 34 | 7.13 (5.1-9.8) | 21.3 | +2.8 | 0.0 | +190.1 | 6.3 | 18.9 | 6.5 | 0.0 | 0.0 |
| dungeon normal | all | tank (sheet) | all | 17383 | 340 | 487 | 2.80 (2.6-3.1) | 528.2 | -1.8 | 0.0 | +inf | 9.2 | 10.7 | 7.0 | 19.2 | 0.0 |
| dungeon normal | all | tank class, no sheet | all | 1881 | ? | 60 | 3.19 (2.5-4.1) | - | - | - | - | 10.1 | 13.5 | 1.4 | 3.1 | 0.0 |
| raid boss | 3 | non-tank | all | 214 | 300 | 7 | 3.27 (1.6-6.6) | 12.0 | -1.5 | 1.3 | +5.1 | 8.9 | 11.7 | 1.9 | 0.0 | 17.3 |
| raid boss | 3 | non-tank | non-tank | 214 | 300 | 7 | 3.27 (1.6-6.6) | 12.0 | -1.5 | 1.3 | +5.1 | 8.9 | 11.7 | 1.9 | 0.0 | 17.3 |
| raid boss | 3 | tank (sheet) | all | 14197 | 368 | 236 | 1.66 (1.5-1.9) | 406.3 | -8.6 | 4.5 | +109.0 | 11.7 | 14.1 | 8.9 | 33.3 | 9.0 |
| raid boss | 3 | tank (sheet) | Druid | 2451 | 365 | 83 | 3.39 (2.7-4.2) | 73.1 | +1.2 | 1.0 | +80.7 | 10.1 | 19.3 | 0.0 | 0.0 | 15.0 |
| raid boss | 3 | tank (sheet) | Paladin | 4566 | 391 | 70 | 1.53 (1.2-1.9) | 88.8 | -2.0 | 0.2 | +156.0 | 13.4 | 11.7 | 12.5 | 33.1 | 11.1 |
| raid boss | 3 | tank (sheet) | Shaman | 58 | 300 | 1 | 1.72 (0.3-9.1) | 3.2 | -1.3 | 0.3 | +1.1 | 8.6 | 12.1 | 5.2 | 0.0 | 6.9 |
| raid boss | 3 | tank (sheet) | Warrior | 7122 | 355 | 82 | 1.15 (0.9-1.4) | 241.2 | -10.4 | 2.9 | +46.2 | 11.2 | 13.9 | 9.6 | 45.1 | 5.6 |
| raid boss | 3 | tank class, no sheet | all | 58 | ? | 1 | 1.72 (0.3-9.1) | - | - | - | - | 20.7 | 5.2 | 1.7 | 0.0 | 22.4 |
| raid boss | all | non-tank | all | 214 | 300 | 7 | 3.27 (1.6-6.6) | 12.0 | -1.5 | 1.3 | +5.1 | 8.9 | 11.7 | 1.9 | 0.0 | 17.3 |
| raid boss | all | tank (sheet) | all | 14197 | 368 | 236 | 1.66 (1.5-1.9) | 406.3 | -8.6 | 4.5 | +109.0 | 11.7 | 14.1 | 8.9 | 33.3 | 9.0 |
| raid boss | all | tank class, no sheet | all | 58 | ? | 1 | 1.72 (0.3-9.1) | - | - | - | - | 20.7 | 5.2 | 1.7 | 0.0 | 22.4 |
| raid boss-fight add | 0 | non-tank | all | 69 | 300 | 2 | 2.90 (0.8-10.0) | 3.4 | -0.8 | 0.0 | +inf | 8.7 | 4.3 | 0.0 | 0.0 | 0.0 |
| raid boss-fight add | 0 | non-tank | non-tank | 69 | 300 | 2 | 2.90 (0.8-10.0) | 3.4 | -0.8 | 0.0 | +inf | 8.7 | 4.3 | 0.0 | 0.0 | 0.0 |
| raid boss-fight add | 0 | tank (sheet) | all | 1803 | 380 | 29 | 1.61 (1.1-2.3) | 34.8 | -1.0 | 0.0 | +inf | 8.0 | 12.8 | 7.8 | 16.7 | 0.0 |
| raid boss-fight add | 0 | tank (sheet) | Druid | 623 | 344 | 15 | 2.41 (1.5-3.9) | 20.1 | -1.2 | 0.0 | +inf | 5.8 | 16.7 | 0.0 | 0.0 | 0.0 |
| raid boss-fight add | 0 | tank (sheet) | Paladin | 1083 | 407 | 6 | 0.55 (0.3-1.2) | 10.3 | -1.4 | 0.0 | +inf | 9.9 | 10.2 | 12.3 | 27.1 | 0.0 |
| raid boss-fight add | 0 | tank (sheet) | Warrior | 82 | 313 | 5 | 6.10 (2.6-13.5) | 3.7 | +0.7 | 0.0 | +inf | 2.4 | 18.3 | 6.1 | 9.8 | 0.0 |
| raid boss-fight add | 1 | non-tank | all | 95 | 300 | 3 | 3.16 (1.1-8.9) | 4.9 | -0.9 | 0.2 | +6.5 | 5.3 | 8.4 | 1.1 | 0.0 | 5.3 |
| raid boss-fight add | 1 | non-tank | non-tank | 95 | 300 | 3 | 3.16 (1.1-8.9) | 4.9 | -0.9 | 0.2 | +6.5 | 5.3 | 8.4 | 1.1 | 0.0 | 5.3 |
| raid boss-fight add | 1 | tank (sheet) | all | 2046 | 359 | 44 | 2.15 (1.6-2.9) | 59.5 | -2.0 | 0.8 | +47.8 | 8.6 | 12.3 | 5.7 | 16.4 | 0.0 |
| raid boss-fight add | 1 | tank (sheet) | Druid | 480 | 340 | 17 | 3.54 (2.2-5.6) | 17.4 | -0.1 | 0.4 | +27.4 | 6.5 | 20.0 | 0.0 | 0.0 | 0.0 |
| raid boss-fight add | 1 | tank (sheet) | Paladin | 899 | 392 | 7 | 0.78 (0.4-1.6) | 14.7 | -2.0 | 0.1 | +31.1 | 10.1 | 10.0 | 8.9 | 26.0 | 0.0 |
| raid boss-fight add | 1 | tank (sheet) | Warrior | 619 | 330 | 18 | 2.91 (1.8-4.5) | 24.9 | -1.4 | 0.3 | +32.3 | 7.9 | 10.3 | 5.7 | 16.3 | 0.0 |
| raid boss-fight add | 2 | non-tank | all | 782 | 300 | 34 | 4.35 (3.1-6.0) | 42.2 | -1.3 | 3.1 | +17.5 | 6.8 | 14.6 | 2.2 | 0.0 | 1.4 |
| raid boss-fight add | 2 | non-tank | non-tank | 782 | 300 | 34 | 4.35 (3.1-6.0) | 42.2 | -1.3 | 3.1 | +17.5 | 6.8 | 14.6 | 2.2 | 0.0 | 1.4 |
| raid boss-fight add | 2 | tank (sheet) | all | 10383 | 348 | 257 | 2.48 (2.2-2.8) | 361.6 | -5.6 | 12.9 | +68.0 | 9.8 | 13.5 | 5.9 | 15.7 | 0.0 |
| raid boss-fight add | 2 | tank (sheet) | Druid | 3347 | 324 | 116 | 3.47 (2.9-4.1) | 149.1 | -2.8 | 8.6 | +36.7 | 7.9 | 20.0 | 0.0 | 0.0 | 0.0 |
| raid boss-fight add | 2 | tank (sheet) | Paladin | 3720 | 391 | 45 | 1.21 (0.9-1.6) | 66.7 | -2.7 | 0.8 | +48.2 | 12.6 | 9.8 | 10.4 | 25.7 | 0.0 |
| raid boss-fight add | 2 | tank (sheet) | Shaman | 173 | 300 | 15 | 8.67 (5.3-13.8) | 9.3 | +1.9 | 0.7 | +17.2 | 7.5 | 3.5 | 0.0 | 1.2 | 0.0 |
| raid boss-fight add | 2 | tank (sheet) | Warrior | 3143 | 326 | 81 | 2.58 (2.1-3.2) | 136.5 | -4.9 | 2.8 | +46.8 | 8.6 | 11.6 | 7.2 | 21.5 | 0.0 |
| raid boss-fight add | 2 | tank class, no sheet | all | 100 | ? | 6 | 6.00 (2.8-12.5) | - | - | - | - | 7.0 | 3.0 | 4.0 | 0.0 | 2.0 |
| raid boss-fight add | 2 | tank class, no sheet | Shaman | 62 | ? | 4 | 6.45 (2.5-15.4) | - | - | - | - | 6.5 | 1.6 | 6.5 | 0.0 | 0.0 |
| raid boss-fight add | 3 | tank (sheet) | all | 1971 | 359 | 56 | 2.84 (2.2-3.7) | 63.6 | -1.0 | 1.7 | +41.3 | 7.0 | 12.2 | 9.0 | 28.1 | 13.0 |
| raid boss-fight add | 3 | tank (sheet) | Druid | 194 | 365 | 8 | 4.12 (2.1-7.9) | 5.8 | +0.9 | 0.1 | +29.6 | 8.2 | 16.0 | 0.0 | 0.0 | 12.9 |
| raid boss-fight add | 3 | tank (sheet) | Paladin | 986 | 382 | 21 | 2.13 (1.4-3.2) | 23.0 | -0.4 | 0.1 | +69.9 | 7.6 | 10.9 | 10.8 | 32.4 | 15.5 |
| raid boss-fight add | 3 | tank (sheet) | Warrior | 784 | 330 | 27 | 3.44 (2.4-5.0) | 34.4 | -1.3 | 1.5 | +20.6 | 5.9 | 13.0 | 8.9 | 29.8 | 10.1 |
| raid boss-fight add | all | non-tank | all | 975 | 300 | 40 | 4.10 (3.0-5.5) | 52.2 | -1.7 | 3.5 | +19.6 | 6.6 | 13.0 | 2.4 | 0.0 | 2.7 |
| raid boss-fight add | all | tank (sheet) | all | 16214 | 355 | 386 | 2.38 (2.2-2.6) | 519.6 | -6.0 | 15.5 | +94.4 | 9.1 | 13.1 | 6.5 | 17.4 | 1.6 |
| raid boss-fight add | all | tank class, no sheet | all | 183 | ? | 12 | 6.56 (3.8-11.1) | - | - | - | - | 4.9 | 2.2 | 2.2 | 0.0 | 2.2 |
| raid elite | 1 | non-tank | all | 552 | 300 | 23 | 4.17 (2.8-6.2) | 28.7 | -1.1 | 1.1 | +20.9 | 7.1 | 16.7 | 2.2 | 0.0 | 0.5 |
| raid elite | 1 | non-tank | non-tank | 552 | 300 | 23 | 4.17 (2.8-6.2) | 28.7 | -1.1 | 1.1 | +20.9 | 7.1 | 16.7 | 2.2 | 0.0 | 0.5 |
| raid elite | 1 | tank (sheet) | all | 19858 | 369 | 341 | 1.72 (1.5-1.9) | 491.1 | -6.9 | 2.3 | +222.5 | 8.1 | 13.5 | 8.9 | 26.5 | 0.0 |
| raid elite | 1 | tank (sheet) | Druid | 3670 | 363 | 96 | 2.62 (2.1-3.2) | 98.5 | -0.3 | 0.7 | +114.4 | 7.8 | 20.2 | 0.0 | 0.0 | 0.0 |
| raid elite | 1 | tank (sheet) | Paladin | 8008 | 391 | 93 | 1.16 (0.9-1.4) | 131.7 | -3.4 | 0.3 | +182.5 | 9.1 | 11.6 | 13.0 | 34.9 | 0.0 |
| raid elite | 1 | tank (sheet) | Shaman | 151 | 300 | 6 | 3.97 (1.8-8.4) | 7.9 | -0.7 | 0.3 | +10.4 | 7.3 | 11.3 | 7.3 | 0.0 | 0.0 |
| raid elite | 1 | tank (sheet) | Warrior | 8029 | 351 | 146 | 1.82 (1.5-2.1) | 253.0 | -6.9 | 1.1 | +140.6 | 7.3 | 12.4 | 8.8 | 30.7 | 0.0 |
| raid elite | 1 | tank class, no sheet | all | 151 | ? | 6 | 3.97 (1.8-8.4) | - | - | - | - | 7.9 | 5.3 | 2.6 | 0.0 | 0.0 |
| raid elite | 1 | tank class, no sheet | Shaman | 69 | ? | 2 | 2.90 (0.8-10.0) | - | - | - | - | 8.7 | 8.7 | 4.3 | 0.0 | 0.0 |
| raid elite | 2 | non-tank | all | 57 | 300 | 1 | 1.75 (0.3-9.3) | 3.1 | -1.2 | 0.2 | +1.6 | 5.3 | 22.8 | 0.0 | 0.0 | 0.0 |
| raid elite | 2 | non-tank | non-tank | 57 | 300 | 1 | 1.75 (0.3-9.3) | 3.1 | -1.2 | 0.2 | +1.6 | 5.3 | 22.8 | 0.0 | 0.0 | 0.0 |
| raid elite | 2 | tank (sheet) | all | 4850 | 370 | 85 | 1.75 (1.4-2.2) | 126.1 | -3.7 | 0.7 | +100.4 | 7.6 | 14.4 | 8.5 | 31.3 | 0.0 |
| raid elite | 2 | tank (sheet) | Druid | 850 | 367 | 28 | 3.29 (2.3-4.7) | 23.1 | +1.0 | 0.2 | +55.8 | 7.9 | 20.7 | 0.0 | 0.0 | 0.0 |
| raid elite | 2 | tank (sheet) | Paladin | 1828 | 390 | 31 | 1.70 (1.2-2.4) | 33.8 | -0.5 | 0.1 | +127.4 | 8.0 | 11.8 | 13.1 | 36.1 | 0.0 |
| raid elite | 2 | tank (sheet) | Warrior | 2155 | 356 | 26 | 1.21 (0.8-1.8) | 68.3 | -5.2 | 0.3 | +44.6 | 7.1 | 14.2 | 8.0 | 39.8 | 0.0 |
| raid elite | 3 | tank (sheet) | all | 56 | 389 | 0 | 0.00 (0.0-6.4) | 1.1 | -1.1 | 0.0 | +0.0 | 8.9 | 3.6 | 14.3 | 32.1 | 7.1 |
| raid elite | all | non-tank | all | 610 | 300 | 24 | 3.93 (2.7-5.8) | 31.8 | -1.4 | 1.3 | +19.6 | 6.9 | 17.2 | 2.0 | 0.0 | 0.7 |
| raid elite | all | tank (sheet) | all | 24764 | 369 | 426 | 1.72 (1.6-1.9) | 618.3 | -7.9 | 3.0 | +243.3 | 8.0 | 13.7 | 8.8 | 27.4 | 0.0 |
| raid elite | all | tank class, no sheet | all | 179 | ? | 9 | 5.03 (2.7-9.3) | - | - | - | - | 7.3 | 6.1 | 2.2 | 0.0 | 0.0 |
| raid normal | 2 | tank (sheet) | all | 141 | 381 | 3 | 2.13 (0.7-6.1) | 3.1 | -0.0 | 0.0 | +14.8 | 7.8 | 5.0 | 7.1 | 23.4 | 0.0 |
| raid normal | 2 | tank (sheet) | Paladin | 81 | 405 | 1 | 1.23 (0.2-6.7) | 1.0 | +0.0 | 0.0 | +inf | 8.6 | 4.9 | 8.6 | 34.6 | 0.0 |
| raid normal | all | tank (sheet) | all | 154 | 376 | 4 | 2.60 (1.0-6.5) | 3.5 | +0.3 | 0.0 | +19.8 | 7.8 | 6.5 | 7.1 | 22.7 | 0.0 |
| raid normal | all | tank class, no sheet | all | 60 | ? | 2 | 3.33 (0.9-11.4) | - | - | - | - | 0.0 | 0.0 | 1.7 | 3.3 | 0.0 |

## Attackers (swings on players, crits)

| NPC | id | where | kind | level | max health | swings | crit |
|---|---|---|---|---|---|---|---|
| Druid of the Claw | 256478 | raid | raid elite | 61 | 125887 | 6207 | 95 |
| Blackthorne Sentinel | 270731 | raid | raid boss-fight add | 62/61 | 8795 | 5531 | 184 |
| Rage Talon Dragonspawn | 9096 | dungeon | dungeon elite | 59/58 | 31755 | 3353 | 45 |
| Kathris | 250077 | raid | raid boss | 63 | 4488750 | 2177 | 41 |
| Blackhand Veteran | 9819 | dungeon | dungeon elite | 60/59 | 19641 | 2087 | 33 |
| Treant | 249823 | raid | raid boss-fight add | 60 | 28634 | 1921 | 35 |
| Vaelorian | 250081 | raid | raid boss | 63 | 809710 | 1898 | 33 |
| Frostsaber | 256502 | raid | raid elite | 61 | 40463 | 1863 | 34 |
| Druid of the Talon | 270764 | raid | raid boss-fight add | 62 | 18516 | 1812 | 59 |
| Blackthorne Sentinel | 265271 | raid | raid elite | 61 | 116895 | 1694 | 43 |
| Rotting Keeper | 263338 | raid | raid elite | 62 | 106467 | 1680 | 30 |
| Druid of the Claw | 264135 | raid | raid boss-fight add | 62 | 23145 | 1674 | 24 |
| Treant Sapling | 264138 | raid | raid normal | 61 | 8991 | 1642 | 37 |
| Blackthorne Ranger | 265272 | raid | raid elite | 61 | 107903 | 1638 | 24 |
| Blackthorne Sentinel | 256481 | raid | raid elite | 61 | 98911 | 1600 | 26 |
| Mistborn Ravager | 263450 | raid | raid elite | 61 | 107903 | 1529 | 37 |
| Old Gloomlurker | 250070 | raid | raid boss | 63 | 1428900 | 1476 | 27 |
| Astraea | 261790 | raid | raid boss | 63 | 714450 | 1471 | 28 |
| Stormwraith | 250071 | raid | raid boss | 63 | 2829222 | 1417 | 14 |
| Foglurker | 265113 | raid | raid boss-fight add | 62 | 1203540 | 1398 | 16 |
| Anara Chillwind | 249787 | raid | raid boss | 63 | 1287725 | 1216 | 19 |
| Ghoul | 264192 | raid | raid elite | 61 | 44959 | 1203 | 27 |
| Blackthorne Huntress | 256490 | raid | raid elite | 61 | 76431 | 1155 | 21 |
| Elder Frostsaber | 260787 | raid | raid elite | 62 | 120354 | 1123 | 28 |
| Ancient of Decay | 250076 | raid | raid boss | 63 | 1581270 | 1088 | 17 |
| Basaltus | 250080 | raid | raid boss | 63 | 881155 | 1074 | 19 |
| Chromatic Dragonspawn | 10447 | dungeon | dungeon elite | 60/59 | 32735 | 909 | 10 |
| Steelbark Ancient | 253745 | raid | raid elite | 62 | 115725 | 888 | 11 |
| Huntress Aelandra | 254160 | raid | raid boss-fight add | 63 | 314358 | 885 | 26 |
| Gharalis the Abyssal | 250075 | raid | raid boss | 63 | 600138 | 866 | 17 |
| Stone Giant | 260786 | raid | raid elite | 62 | 175902 | 865 | 11 |
| Gordok Brute | 11441 | dungeon | dungeon elite | 58/57 | 20524 | 845 | 13 |
| Elder Minderel | 253861 | raid | raid boss | 63 | 1428900 | 789 | 20 |
| Gordok Hound | 13036 | dungeon | dungeon normal | 58/57/59 | 5716 | 769 | 18 |
| Risen Aberration | 10485 | dungeon | dungeon normal | 58/57 | 3079 | 715 | 27 |
| Huntress Sylandris | 254161 | raid | raid boss-fight add | 63 | 314358 | 686 | 24 |
| Dryad | 264134 | raid | raid elite | 62 | 18516 | 662 | 9 |
| Rookery Whelp | 10161 | dungeon | dungeon normal | 57/56 | 5863 | 661 | 15 |
| Diseased Ghoul | 10495 | dungeon | dungeon normal | 58/59 | 12701 | 637 | 21 |
| Huntress | 264133 | raid | raid boss-fight add | 62 | 18516 | 583 | 13 |
