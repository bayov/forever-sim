# Shortlist: shaman_warden_max_survival

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `b0e18fae4b9c1255d3bd`, in 5m5s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.0% (below 8% hit), Defense 313.0 (below 440 Defense), miss+dodge+parry+block 60.5% (below uncrushable).

Final set: hit 7.0% (below 8% hit), Defense 313.0 (below 440 Defense), miss+dodge+parry+block 58.6% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 13.3823, Hit 9.6271, Parry 9.4148, Dodge 9.0012, Crit 5.7947, Block 3.3817
- below 8% hit: Expertise 28.8483, Hit 22.9703, Parry 11.8732, Dodge 11.7419, Crit 3.8268, Defense 2.2898
- above 8% hit: Expertise 15.0428, Crit 5.3666, Parry 4.5869, Dodge 4.1287, Stamina 1.6728, Defense 1.4212
- below 440 Defense: Parry 19.8380, Dodge 18.7950, Expertise 15.1270, Hit 9.1344, Crit 5.8910, Block -4.0385
- above 440 Defense: Parry 13.9851, Dodge 13.7379, Block -4.3590, Crit 3.4369, Hit 3.2468, Expertise 2.5137
- below uncrushable: Parry 27.5065, Dodge 26.9183, Expertise 13.6755, Block 9.7175, Hit 6.8004, Crit 5.6094
- above uncrushable: Parry 43.6358, Dodge 41.3193, Block 23.1275, Expertise 14.6858, Hit 8.3740, Defense 6.1835

## head (51 of 1901 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Helm of Narv (2245) | 113.8 |  |  |  | 113.8 | 114.9 | 109.0 | 106.6 | 98.7 | 116.5 | 110.1 | top, current |  |
| 2 | Shapeshifter's Helm (270117) | 68.7 |  |  |  | 68.7 | 75.1 | 62.5 | 80.8 | 65.5 | 95.7 | 115.3 | top |  |
| 3 | Beaststalker's Cap (16677) | 95.1 |  |  | 4.8 | 99.8 | 100.7 | 94.5 | 97.5 | 89.6 | 106.8 | 107.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Dinofrill Casque (280019) | 101.3 |  |  |  | 101.3 | 100.7 | 97.0 | 96.3 | 85.7 | 104.5 | 101.0 | top, guide |  |
| 5 | Mask of the Unforgiven (13404) | 75.5 |  |  |  | 75.5 | 102.7 | 52.6 | 74.2 | 55.5 | 80.4 | 86.4 | top |  |
| 6 | Black Dragonscale Helm (252605) | 79.2 |  |  |  | 79.2 | 80.2 | 71.0 | 80.7 | 66.8 | 89.0 | 99.4 | top |  |
| 7 | Face of The Five Thunders (227021) | 92.3 |  |  | 4.8 | 97.1 | 92.3 | 91.3 | 81.0 | 82.2 | 89.5 | 75.2 | top |  |
| 8 | Savage Gladiator Helm (11729) | 93.5 |  |  | 3.0 | 96.5 | 96.8 | 92.8 | 88.2 | 83.2 | 96.5 | 88.9 | top, guide |  |
| 9 | Backwood Helm (18421) | 87.2 |  |  |  | 87.2 | 85.5 | 82.5 | 87.0 | 77.5 | 94.8 | 96.8 | top, guide |  |
| 10 | Warbear Helm (252485) | 93.5 |  |  |  | 93.5 | 94.1 | 89.4 | 87.8 | 82.8 | 96.0 | 89.3 | top |  |
| 11 | Crown of Tyranny (13359) | 94.0 |  |  |  | 94.0 | 92.1 | 90.2 | 76.8 | 73.0 | 83.4 | 67.3 | top |  |
| 12 | Triumphant Skullcap of Agility (15684, suffix 370) | 59.8 |  |  |  | 59.8 | 64.3 | 56.6 | 69.9 | 52.8 | 76.0 | 92.5 | top |  |
| 12 | Triumphant Skullcap of Stamina (15684, suffix 346) | 87.2 |  |  |  | 87.2 | 85.2 | 84.3 | 70.3 | 72.5 | 77.5 | 59.0 | top |  |
| 12 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 85.4 |  |  |  | 85.4 | 87.4 | 81.7 | 83.8 | 74.0 | 91.5 | 92.5 | top |  |
| 13 | Coif of The Five Thunders (227002) | 87.5 |  |  | 4.8 | 92.3 | 91.8 | 85.5 | 77.5 | 75.3 | 86.5 | 71.2 | top |  |
| 14 | Tattered Leather Hood (18698) | 78.4 |  |  |  | 78.4 | 92.2 | 66.0 | 73.0 | 63.6 | 76.5 | 72.0 | top |  |
| 15 | Masterwork Circlet of Agility (10272, suffix 370) | 59.2 |  |  |  | 59.2 | 63.8 | 56.1 | 69.5 | 52.4 | 75.5 | 92.2 | top |  |
| 15 | Masterwork Circlet of Shadow Protection (10272, suffix 990562) | 85.0 |  |  |  | 85.0 | 85.5 | 79.7 | 65.0 | 70.1 | 74.2 | 57.1 | top |  |
| 15 | Masterwork Circlet of Stamina (10272, suffix 345) | 85.0 |  |  |  | 85.0 | 83.0 | 82.2 | 68.5 | 70.7 | 75.5 | 57.6 | top |  |
| 15 | Masterwork Circlet of the Monkey (10272, suffix 635) | 82.3 |  |  |  | 82.3 | 84.2 | 78.8 | 80.5 | 71.2 | 88.0 | 88.7 | top |  |
| 16 | Bone Ring Helm (14539) | 85.5 |  |  |  | 85.5 | 86.9 | 80.6 | 79.8 | 76.5 | 91.9 | 87.2 | top |  |
| 17 | Skyfury Helm (20134) | 91.7 |  |  |  | 91.7 | 84.5 | 87.1 | 76.7 | 78.1 | 84.2 | 68.7 | top |  |
| 18 | Crown of The Five Thunders (227013) | 85.5 |  |  | 4.8 | 90.2 | 83.6 | 85.8 | 75.9 | 80.2 | 83.4 | 68.3 | top |  |
| 19 | Mercurial Circlet of Agility (10160, suffix 369) | 57.9 |  |  |  | 57.9 | 62.3 | 54.9 | 67.6 | 51.0 | 73.5 | 89.4 | top |  |
| 19 | Mercurial Circlet of Stamina (10160, suffix 345) | 84.5 |  |  |  | 84.5 | 82.5 | 81.7 | 68.0 | 70.2 | 75.0 | 57.2 | top |  |
| 19 | Mercurial Circlet of the Monkey (10160, suffix 635) | 81.8 |  |  |  | 81.8 | 83.7 | 78.3 | 80.1 | 70.8 | 87.5 | 88.2 | top |  |
| 20 | Magnificent Helmet of Agility (15670, suffix 369) | 57.4 |  |  |  | 57.4 | 61.8 | 54.4 | 67.2 | 50.6 | 73.0 | 89.0 | top |  |
| 20 | Magnificent Helmet of Stamina (15670, suffix 345) | 83.9 |  |  |  | 83.9 | 82.0 | 81.2 | 67.6 | 69.8 | 74.5 | 56.8 | top |  |
| 20 | Magnificent Helmet of the Monkey (15670, suffix 635) | 81.2 |  |  |  | 81.2 | 83.2 | 77.8 | 79.7 | 70.4 | 87.0 | 87.8 | top |  |
| 21 | Shadowcraft Cap (16707) | 71.0 |  |  | 4.8 | 75.8 | 75.5 | 72.8 | 79.4 | 73.5 | 86.2 | 88.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Fervent Helm of Arcane Resistance (18319, suffix 1320) | 71.4 |  |  |  | 71.4 | 72.5 | 65.0 | 70.8 | 64.0 | 82.7 | 87.3 | top |  |
| 23 | Carrion Scorpid Helm (18479) | 74.8 |  |  |  | 74.8 | 87.1 | 63.1 | 61.9 | 57.2 | 65.0 | 55.4 | top |  |
| 24 | Impenetrable Helmet of Agility (15664, suffix 368) | 56.0 |  |  |  | 56.0 | 60.2 | 53.0 | 65.3 | 49.4 | 71.0 | 86.3 | top |  |
| 24 | Impenetrable Helmet of Stamina (15664, suffix 343) | 79.9 |  |  |  | 79.9 | 78.1 | 77.2 | 64.3 | 66.3 | 70.9 | 54.2 | top |  |
| 24 | Impenetrable Helmet of the Monkey (15664, suffix 632) | 78.2 |  |  |  | 78.2 | 80.0 | 74.8 | 76.4 | 67.5 | 83.5 | 84.0 | top |  |
| 25 | Engraved Helm of Agility (10235, suffix 368) | 55.5 |  |  |  | 55.5 | 59.7 | 52.5 | 64.9 | 49.0 | 70.5 | 85.9 | top |  |
| 25 | Engraved Helm of Stamina (10235, suffix 343) | 79.4 |  |  |  | 79.4 | 77.6 | 76.8 | 63.9 | 66.0 | 70.5 | 53.8 | top |  |
| 26 | Warstrike Helmet (14814) | 85.5 |  |  |  | 85.5 | 85.7 | 82.0 | 76.8 | 72.8 | 84.3 | 76.5 | top |  |
| 27 | Felhide Cap (18325) | 67.0 |  |  |  | 67.0 | 70.9 | 62.9 | 70.2 | 60.2 | 76.8 | 82.9 | top |  |
| 28 | Ornate Circlet of Agility (10123, suffix 367) | 53.6 |  |  |  | 53.6 | 57.7 | 50.8 | 62.6 | 47.2 | 68.0 | 82.8 | top |  |
| 30 | Defias Enforcer's Mask (287019) | 68.0 |  |  |  | 68.0 | 82.2 | 67.7 | 59.9 | 49.0 | 62.8 | 52.4 | unvalued: set not in the sim |  |
| 31 | Heavy Scorpid Helm (15080) | 79.6 |  |  |  | 79.6 | 80.5 | 76.3 | 74.4 | 68.2 | 81.4 | 77.6 | top |  |
| 32 | Coif of Elements (16667) | 76.0 |  |  | 5.2 | 81.2 | 77.5 | 76.5 | 67.3 | 72.8 | 75.1 | 62.5 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Black Guard Skullcap (276434) | 74.8 |  |  |  | 74.8 | 69.7 | 73.0 | 61.7 | 68.7 | 68.3 | 52.3 | top |  |
| 86 | Dreadmist Mask (16698) | 48.2 |  |  | 5.2 | 53.5 | 50.3 | 49.7 | 45.5 | 52.2 | 50.8 | 41.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Wildheart Cowl (16720) | 46.4 |  |  | 6.4 | 52.9 | 47.9 | 49.6 | 45.4 | 53.3 | 50.7 | 41.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Devout Crown (16693) | 43.1 |  |  | 5.2 | 48.4 | 44.5 | 44.7 | 41.4 | 48.6 | 46.3 | 37.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Magister's Crown (16686) | 41.4 |  |  | 5.2 | 46.6 | 46.1 | 41.9 | 38.9 | 41.5 | 43.6 | 37.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | The Postmaster's Band (13390) | 40.5 |  |  | 5.5 | 46.0 | 43.5 | 42.1 | 39.3 | 44.9 | 44.0 | 37.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 159 | Twilight Cultist Cowl (20408) | 8.4 |  |  |  | 8.4 | 8.2 | 8.1 | 6.5 | 6.3 | 7.3 | 6.1 | unvalued: set not in the sim |  |
| 160 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (46 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talisman of Evasion (13177) | 25.9 |  |  |  | 25.9 | 33.5 | 18.6 | 48.3 | 33.1 | 65.0 | 97.2 | top, guide |  |
| 2 | Evil Eye Pendant (18381) | 24.3 |  |  |  | 24.3 | 31.1 | 21.1 | 42.8 | 27.6 | 53.3 | 78.4 | top, guide |  |
| 3 | Medallion of Grand Marshal Morris (13091) | 29.4 |  |  |  | 29.4 | 34.7 | 25.9 | 39.6 | 31.3 | 53.6 | 69.5 | top |  |
| 4 | Verek's Collar (11755) | 27.9 |  |  |  | 27.9 | 31.9 | 21.5 | 39.1 | 32.1 | 52.3 | 69.4 | top, guide |  |
| 5 | Prismatic Pendant of Eluding (12048, suffix 1772) | 16.4 |  |  |  | 16.4 | 20.8 | 10.8 | 32.0 | 21.7 | 41.0 | 62.4 | top |  |
| 5 | Prismatic Pendant of the Defender (12048, suffix 990423) | 29.7 |  |  |  | 29.7 | 31.5 | 27.8 | 30.9 | 28.7 | 37.8 | 40.0 | top |  |
| 6 | Jungle Necklace of Eluding (12046, suffix 1769) | 15.6 |  |  |  | 15.6 | 19.8 | 10.1 | 30.5 | 20.9 | 39.4 | 60.0 | top |  |
| 6 | Jungle Necklace of the Defender (12046, suffix 990424) | 27.9 |  |  |  | 27.9 | 29.8 | 26.1 | 29.4 | 27.1 | 36.2 | 38.9 | top |  |
| 7 | Amulet of the Darkmoon (19491) | 35.4 |  |  |  | 35.4 | 38.4 | 33.1 | 44.5 | 34.6 | 48.1 | 58.5 | top, current |  |
| 8 | Horn of Ve'han (275736) | 38.5 |  |  |  | 38.5 | 58.2 | 23.9 | 41.0 | 29.9 | 45.8 | 52.9 | top |  |
| 9 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 14.7 |  |  |  | 14.7 | 18.8 | 9.3 | 29.1 | 19.9 | 37.9 | 57.7 | top |  |
| 10 | Swamp Pendant of Eluding (12045, suffix 1767) | 14.7 |  |  |  | 14.7 | 18.8 | 9.3 | 29.1 | 19.9 | 37.9 | 57.7 | top |  |
| 11 | Arctic Pendant of Eluding (12044, suffix 1764) | 13.9 |  |  |  | 13.9 | 17.8 | 8.6 | 27.6 | 19.1 | 36.3 | 55.4 | top |  |
| 12 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 13.1 |  |  |  | 13.1 | 16.8 | 7.8 | 26.1 | 18.1 | 34.8 | 53.0 | top |  |
| 12 | Quicksilver Pendant of Stamina (12026, suffix 287) | 26.0 |  |  |  | 26.0 | 25.4 | 25.1 | 21.4 | 23.1 | 23.4 | 16.6 | top |  |
| 12 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 25.9 |  |  |  | 25.9 | 27.8 | 24.1 | 27.7 | 25.3 | 34.4 | 37.5 | top |  |
| 13 | Vermilion Necklace of Eluding (12027, suffix 1760) | 13.1 |  |  |  | 13.1 | 16.8 | 7.8 | 26.1 | 18.1 | 34.8 | 53.0 | top |  |
| 13 | Vermilion Necklace of the Defender (12027, suffix 990424) | 27.9 |  |  |  | 27.9 | 29.8 | 26.1 | 29.4 | 27.1 | 36.2 | 38.9 | top |  |
| 14 | Obsidian Pendant of Eluding (12035, suffix 1760) | 13.1 |  |  |  | 13.1 | 16.8 | 7.8 | 26.1 | 18.1 | 34.8 | 53.0 | top |  |
| 14 | Obsidian Pendant of the Defender (12035, suffix 990244) | 25.9 |  |  |  | 25.9 | 27.8 | 24.1 | 27.7 | 25.3 | 34.4 | 37.5 | top |  |
| 15 | Granite Necklace of Eluding (12036, suffix 1760) | 13.1 |  |  |  | 13.1 | 16.8 | 7.8 | 26.1 | 18.1 | 34.8 | 53.0 | top |  |
| 15 | Granite Necklace of the Defender (12036, suffix 990424) | 27.9 |  |  |  | 27.9 | 29.8 | 26.1 | 29.4 | 27.1 | 36.2 | 38.9 | top |  |
| 16 | Vanadium Talisman of Eluding (12024, suffix 1757) | 12.2 |  |  |  | 12.2 | 15.8 | 7.1 | 24.6 | 17.3 | 33.1 | 50.7 | top |  |
| 17 | Selenium Chain of Eluding (12025, suffix 1757) | 12.2 |  |  |  | 12.2 | 15.8 | 7.1 | 24.6 | 17.3 | 33.1 | 50.7 | top |  |
| 18 | Marble Necklace of Eluding (12034, suffix 1757) | 12.2 |  |  |  | 12.2 | 15.8 | 7.1 | 24.6 | 17.3 | 33.1 | 50.7 | top |  |
| 19 | Scout's Medallion (19534) | 29.6 |  |  |  | 29.6 | 31.9 | 27.9 | 36.2 | 28.7 | 39.0 | 46.1 | top |  |
| 20 | Mark of Captivity (287024) | 29.4 |  |  |  | 29.4 | 31.7 | 27.1 | 32.2 | 28.9 | 40.2 | 44.9 | top |  |
| 21 | Everstaring Abomination Eye (284097) | 32.0 |  |  |  | 32.0 | 43.5 | 21.8 | 28.0 | 25.4 | 27.6 | 22.5 | top |  |
| 22 | Star of Mystaria (12103) | 27.1 |  |  |  | 27.1 | 42.6 | 13.4 | 24.2 | 19.9 | 22.8 | 20.9 | top |  |
| 23 | Nacreous Shell Necklace (22403) | 27.7 |  |  |  | 27.7 | 40.8 | 16.6 | 24.2 | 19.8 | 23.6 | 22.1 | top |  |
| 24 | Beads of Ogre Might (22150) | 24.6 |  |  |  | 24.6 | 37.5 | 14.2 | 21.8 | 16.6 | 20.6 | 18.9 | top |  |
| 25 | Scout's Medallion (19535) | 23.6 |  |  |  | 23.6 | 25.6 | 22.3 | 29.0 | 22.9 | 31.2 | 36.9 | top |  |
| 26 | Artifact Seeker's Pendant (277202) | 33.1 |  |  |  | 33.1 | 33.9 | 31.4 | 33.9 | 30.9 | 36.9 | 36.9 | top |  |
| 28 | Woven Ivy Necklace (19159) | 26.2 |  |  |  | 26.2 | 27.4 | 24.8 | 28.9 | 24.9 | 31.4 | 33.9 | top |  |
| 29 | Sentimental Locket (276740) | 18.8 |  |  |  | 18.8 | 33.1 | 7.6 | 15.3 | 11.2 | 14.8 | 14.9 | top |  |
| 30 | Pendant of Celerity (22340) | 17.8 |  |  |  | 17.8 | 33.0 | 7.4 | 23.8 | 12.1 | 22.4 | 31.8 | top |  |
| 31 | Darkspear Warding Pendant (272072) | 29.6 |  |  |  | 29.6 | 28.9 | 27.4 | 24.2 | 26.4 | 27.1 | 20.2 | top |  |
| 32 | Anastari Heirloom (18728) | 28.1 |  |  |  | 28.1 | 29.1 | 26.4 | 23.6 | 24.1 | 26.8 | 17.3 | top |  |
| 33 | Abyssal War Beads (20695) | 28.4 |  |  |  | 28.4 | 27.6 | 27.2 | 23.6 | 25.3 | 25.8 | 18.9 | top |  |
| 34 | Conqueror's Medallion (12059) | 25.6 |  |  |  | 25.6 | 24.7 | 24.5 | 25.8 | 25.9 | 28.2 | 26.6 | top |  |
| 35 | Frostwolf Legionnaire's Pendant (19095) | 28.1 |  |  |  | 28.1 | 27.4 | 27.0 | 23.4 | 25.1 | 25.6 | 18.7 | top |  |
| 36 | Lady Maye's Pendant (14558) | 27.9 |  |  |  | 27.9 | 27.6 | 24.9 | 23.1 | 25.5 | 26.1 | 21.7 | top |  |
| 37 | Orb of the Darkmoon (19426) | 26.2 |  |  |  | 26.2 | 24.4 | 25.8 | 22.9 | 27.2 | 25.1 | 19.2 | top |  |
| 38 | Necklace of the Dawn (13811) | 26.0 |  |  |  | 26.0 | 25.4 | 25.1 | 21.4 | 23.1 | 23.4 | 16.6 | top |  |
| 39 | Hunter's Insignia Medal (15704) | 26.0 |  |  |  | 26.0 | 25.4 | 25.1 | 21.4 | 23.1 | 23.4 | 16.6 | top |  |
| 56 | Lei of Lilies (1315) | 17.0 |  |  |  | 17.0 | 13.4 | 16.9 | 15.1 | 20.8 | 16.8 | 10.5 | unvalued: unmodelled use |  |

## shoulder (46 of 1613 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkspear Epaulets (272106) | 90.1 |  |  |  | 90.1 | 91.8 | 85.7 | 95.0 | 77.2 | 102.7 | 112.2 | top, guide |  |
| 2 | Defiler's Chain Pauldrons (20158) | 95.2 |  |  | 5.3 | 100.5 | 102.7 | 94.5 | 97.7 | 87.8 | 107.0 | 108.6 | top, current |  |
| 3 | Spaulders of The Five Thunders (227019) | 79.7 |  |  | 4.8 | 84.5 | 98.8 | 82.7 | 73.4 | 61.8 | 78.2 | 69.0 | top |  |
| 4 | Darkspear Pauldrons (272105) | 68.3 |  |  |  | 68.3 | 70.5 | 64.5 | 78.0 | 60.7 | 83.7 | 96.2 | top |  |
| 5 | Defiler's Mail Pauldrons (20203) | 90.5 |  |  | 4.4 | 95.0 | 92.4 | 88.5 | 85.4 | 84.5 | 95.5 | 87.8 | top |  |
| 6 | Pauldrons of The Five Thunders (227003) | 77.5 |  |  | 4.8 | 82.2 | 94.6 | 69.2 | 68.7 | 64.1 | 72.5 | 63.9 | top |  |
| 7 | Defiler's Leather Shoulders (20194) | 82.0 |  |  | 4.4 | 86.3 | 88.2 | 82.7 | 85.2 | 75.8 | 92.5 | 93.9 | top |  |
| 8 | Stratholme Militia Shoulderguard (18742) | 71.1 |  |  |  | 71.1 | 74.2 | 67.1 | 74.5 | 62.1 | 81.4 | 89.5 | top |  |
| 9 | Savage Gladiator Shoulders (277117) | 74.0 |  |  | 3.0 | 77.0 | 88.9 | 65.1 | 64.1 | 59.1 | 67.2 | 57.0 | top |  |
| 10 | Defiler's Lizardhide Shoulders (20175) | 81.5 |  |  | 4.4 | 85.8 | 86.5 | 81.0 | 79.8 | 74.5 | 87.4 | 84.2 | top |  |
| 11 | Spaulders of Containment (287022) | 72.9 |  |  |  | 72.9 | 87.1 | 72.5 | 63.2 | 51.5 | 66.8 | 56.9 | top |  |
| 12 | Bone Golem Shoulders (18686) | 71.9 |  |  |  | 71.9 | 74.3 | 67.3 | 72.6 | 62.2 | 79.8 | 85.4 | top, guide |  |
| 13 | Beaststalker's Mantle (16679) | 76.2 |  |  | 4.8 | 81.0 | 80.2 | 77.4 | 75.2 | 72.2 | 82.3 | 77.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Shadowcraft Spaulders (16708) | 52.4 |  |  | 4.8 | 57.1 | 63.1 | 52.5 | 64.8 | 51.5 | 69.2 | 80.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Golem Fitted Pauldrons (22212) | 75.5 |  |  |  | 75.5 | 76.5 | 71.8 | 71.0 | 64.8 | 78.0 | 75.7 | top |  |
| 16 | Wyrmtongue Shoulders (13358) | 53.6 |  |  |  | 53.6 | 57.1 | 50.8 | 61.7 | 49.0 | 66.8 | 77.7 | top |  |
| 17 | Darkspear Shoulderguards (272958) | 77.5 |  |  |  | 77.5 | 76.3 | 72.0 | 62.2 | 64.2 | 70.0 | 58.8 | top |  |
| 18 | Crystalline Pauldrons (279904) | 77.3 |  |  |  | 77.3 | 75.0 | 74.8 | 63.2 | 63.5 | 69.2 | 55.4 | top |  |
| 19 | Demondash Spaulders (18320) | 72.3 |  |  |  | 72.3 | 73.6 | 69.2 | 69.5 | 62.0 | 76.1 | 76.0 | top |  |
| 20 | Masterwork Pauldrons of Agility (10274, suffix 363) | 50.8 |  |  |  | 50.8 | 54.0 | 48.2 | 57.0 | 44.0 | 62.1 | 73.7 | top |  |
| 20 | Masterwork Pauldrons of Stamina (10274, suffix 338) | 70.0 |  |  |  | 70.0 | 68.5 | 67.8 | 56.2 | 57.8 | 62.0 | 47.8 | top |  |
| 20 | Masterwork Pauldrons of the Monkey (10274, suffix 621) | 67.6 |  |  |  | 67.6 | 69.0 | 64.8 | 65.3 | 57.9 | 71.5 | 71.7 | top |  |
| 21 | Triumphant Shoulder Pads of Agility (15686, suffix 363) | 50.8 |  |  |  | 50.8 | 54.0 | 48.2 | 57.0 | 44.0 | 62.1 | 73.7 | top |  |
| 21 | Triumphant Shoulder Pads of Stamina (15686, suffix 338) | 70.0 |  |  |  | 70.0 | 68.5 | 67.8 | 56.2 | 57.8 | 62.0 | 47.8 | top |  |
| 21 | Triumphant Shoulder Pads of the Monkey (15686, suffix 621) | 67.6 |  |  |  | 67.6 | 69.0 | 64.8 | 65.3 | 57.9 | 71.5 | 71.7 | top |  |
| 22 | Pauldrons of Elements (16669) | 68.3 |  |  | 5.2 | 73.5 | 72.7 | 69.0 | 61.0 | 63.0 | 68.5 | 54.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Mercurial Pauldrons of Agility (10163, suffix 363) | 50.2 |  |  |  | 50.2 | 53.5 | 47.7 | 56.6 | 43.6 | 61.6 | 73.3 | top |  |
| 23 | Mercurial Pauldrons of Stamina (10163, suffix 338) | 69.5 |  |  |  | 69.5 | 68.0 | 67.2 | 55.9 | 57.4 | 61.6 | 47.4 | top |  |
| 23 | Mercurial Pauldrons of the Monkey (10163, suffix 621) | 67.0 |  |  |  | 67.0 | 68.5 | 64.2 | 65.0 | 57.5 | 71.0 | 71.3 | top |  |
| 24 | Spaulders of the Unseen (13116) | 48.7 |  |  |  | 48.7 | 52.1 | 45.6 | 56.8 | 44.5 | 61.7 | 73.2 | top |  |
| 25 | Stormshroud Shoulders (15058) | 52.4 |  |  | 0.9 | 53.3 | 53.2 | 46.8 | 55.9 | 49.3 | 66.8 | 73.2 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 26 | Magnificent Shoulders of Agility (15677, suffix 363) | 49.7 |  |  |  | 49.7 | 53.0 | 47.1 | 56.2 | 43.2 | 61.1 | 73.0 | top |  |
| 26 | Magnificent Shoulders of the Monkey (15677, suffix 621) | 66.5 |  |  |  | 66.5 | 68.0 | 63.7 | 64.5 | 57.0 | 70.5 | 71.0 | top |  |
| 27 | Defiler's Epaulets (20176) | 66.8 |  |  | 4.4 | 71.2 | 67.2 | 66.0 | 58.5 | 64.2 | 66.2 | 52.9 | top |  |
| 28 | Truestrike Shoulders (12927) | 51.8 |  |  |  | 51.8 | 70.9 | 35.9 | 44.0 | 35.9 | 43.5 | 39.0 | top |  |
| 29 | Mantle of The Five Thunders (227011) | 66.1 |  |  | 4.8 | 70.8 | 67.2 | 67.7 | 58.6 | 63.5 | 65.0 | 52.9 | top |  |
| 30 | Heavy Scorpid Shoulders (15081) | 67.5 |  |  |  | 67.5 | 68.7 | 64.7 | 64.5 | 57.7 | 70.5 | 69.7 | top |  |
| 31 | Naga Scale Spaulders (279829) | 61.5 |  |  |  | 61.5 | 70.5 | 52.2 | 50.6 | 47.6 | 53.4 | 43.8 | top |  |
| 32 | Impenetrable Pauldrons of Agility (15666, suffix 362) | 48.0 |  |  |  | 48.0 | 51.1 | 45.5 | 54.0 | 41.6 | 58.8 | 69.9 | top |  |
| 36 | Royal Cap Spaulders (14548) | 65.7 |  |  |  | 65.7 | 61.8 | 64.0 | 53.9 | 58.9 | 59.6 | 46.2 | top |  |
| 76 | Wildheart Spaulders (16718) | 41.6 |  |  | 6.4 | 48.0 | 45.7 | 44.9 | 40.6 | 44.7 | 45.0 | 37.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Dreadmist Mantle (16701) | 42.0 |  |  | 5.2 | 47.2 | 46.5 | 44.1 | 39.6 | 42.0 | 43.6 | 36.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Defias Enforcer's Shoulderpads (276741) | 44.0 |  |  |  | 44.0 | 42.0 | 42.2 | 36.5 | 36.4 | 39.7 | 31.5 | unvalued: set not in the sim |  |
| 113 | Magister's Mantle (16689) | 29.6 |  |  | 5.2 | 34.9 | 34.5 | 31.4 | 29.2 | 31.0 | 32.6 | 28.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Devout Mantle (16695) | 24.4 |  |  | 5.2 | 29.7 | 27.5 | 26.8 | 25.6 | 29.6 | 28.7 | 24.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Twilight Cultist Mantle (20406) | 7.7 |  |  |  | 7.7 | 7.5 | 7.5 | 6.0 | 5.8 | 6.7 | 5.7 | unvalued: set not in the sim |  |

## back (36 of 1446 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 43.1 |  |  |  | 43.1 | 48.5 | 36.3 | 60.1 | 46.0 | 71.5 | 94.6 | top, current |  |
| 2 | Redoubt Cloak (18495) | 44.0 |  |  |  | 44.0 | 47.2 | 40.9 | 46.9 | 42.0 | 58.5 | 64.2 | top, guide |  |
| 3 | Stalwart Cloak (272415) | 50.6 |  |  |  | 50.6 | 63.0 | 39.6 | 42.2 | 37.5 | 43.2 | 36.1 | top |  |
| 4 | Shadow Prowler's Cloak (22269) | 34.6 |  |  |  | 34.6 | 37.1 | 32.8 | 41.0 | 32.5 | 44.3 | 51.8 | top |  |
| 5 | Cloak of Warding (18413) | 37.0 |  |  |  | 37.0 | 39.4 | 34.7 | 37.1 | 31.8 | 46.1 | 51.7 | top |  |
| 6 | Stoneskin Gargoyle Cape (13397) | 45.1 |  |  |  | 45.1 | 45.7 | 43.1 | 43.2 | 39.8 | 47.2 | 45.4 | top, guide |  |
| 7 | Cloak of the Tidemistress (276737) | 40.2 |  |  |  | 40.2 | 46.1 | 34.2 | 33.2 | 31.4 | 35.0 | 28.0 | top |  |
| 8 | Howler's Furs (272414) | 32.9 |  |  |  | 32.9 | 45.6 | 22.3 | 28.4 | 23.2 | 27.9 | 24.9 | top |  |
| 9 | Blisterbane Wrap (12552) | 27.6 |  |  |  | 27.6 | 30.8 | 25.1 | 33.3 | 26.1 | 36.7 | 45.2 | top |  |
| 10 | Bloodmoon Cloak (12967) | 40.9 |  |  |  | 40.9 | 41.6 | 38.9 | 38.5 | 37.0 | 44.9 | 42.1 | top |  |
| 11 | Pale Moon Cloak (18734) | 40.0 |  |  |  | 40.0 | 44.5 | 34.5 | 31.6 | 33.1 | 35.1 | 27.7 | top |  |
| 12 | Hide of Mongress (284197) | 27.0 |  |  |  | 27.0 | 29.4 | 24.9 | 29.8 | 26.0 | 37.8 | 43.0 | top |  |
| 13 | Master's Cloak of the Defender (10249, suffix 990424) | 33.1 |  |  |  | 33.1 | 34.9 | 31.1 | 33.5 | 31.1 | 40.8 | 42.7 | top |  |
| 14 | Adventurer's Cape of the Defender (10258, suffix 990424) | 33.1 |  |  |  | 33.1 | 34.9 | 31.1 | 33.5 | 31.1 | 40.8 | 42.7 | top |  |
| 15 | Masterwork Cape of the Defender (10267, suffix 990424) | 33.1 |  |  |  | 33.1 | 34.9 | 31.1 | 33.5 | 31.1 | 40.8 | 42.7 | top |  |
| 16 | Supreme Cape of the Defender (15437, suffix 990424) | 33.1 |  |  |  | 33.1 | 34.9 | 31.1 | 33.5 | 31.1 | 40.8 | 42.7 | top |  |
| 17 | The Emperor's New Cape (11930) | 40.0 |  |  |  | 40.0 | 40.6 | 38.2 | 39.0 | 36.0 | 42.5 | 40.6 | top, guide |  |
| 18 | Predator's Shroud (287044) | 38.6 |  |  |  | 38.6 | 39.5 | 36.8 | 38.9 | 35.0 | 42.2 | 42.0 | top |  |
| 19 | Cape of the Black Baron (13340) | 20.6 |  |  |  | 20.6 | 23.1 | 19.1 | 28.9 | 20.0 | 31.0 | 41.8 | top |  |
| 20 | High Councillor's Cloak of the Defender (10138, suffix 990244) | 30.9 |  |  |  | 30.9 | 32.8 | 28.9 | 31.6 | 29.1 | 38.8 | 41.1 | top |  |
| 21 | Mighty Cloak of the Defender (10148, suffix 990244) | 30.9 |  |  |  | 30.9 | 32.8 | 28.9 | 31.6 | 29.1 | 38.8 | 41.1 | top |  |
| 22 | Mercurial Cloak of the Defender (10159, suffix 990244) | 30.9 |  |  |  | 30.9 | 32.8 | 28.9 | 31.6 | 29.1 | 38.8 | 41.1 | top |  |
| 23 | Eternal Cloak of the Defender (14331, suffix 990244) | 30.9 |  |  |  | 30.9 | 32.8 | 28.9 | 31.6 | 29.1 | 38.8 | 41.1 | top |  |
| 24 | Triumphant Cloak of the Defender (15681, suffix 990244) | 30.9 |  |  |  | 30.9 | 32.8 | 28.9 | 31.6 | 29.1 | 38.8 | 41.1 | top |  |
| 25 | Elegant Cloak of the Defender (10212, suffix 990244) | 30.8 |  |  |  | 30.8 | 32.6 | 28.9 | 31.6 | 29.0 | 38.6 | 41.0 | top |  |
| 26 | Nightshade Cloak of the Defender (10224, suffix 990244) | 30.8 |  |  |  | 30.8 | 32.6 | 28.9 | 31.6 | 29.0 | 38.6 | 41.0 | top |  |
| 37 | Chromatic Cloak (18509) | 39.4 |  |  |  | 39.4 | 38.1 | 36.2 | 31.1 | 32.0 | 34.9 | 27.2 | top |  |
| 40 | Arcanoweave Cloak (272411) | 24.0 |  |  |  | 24.0 | 37.5 | 13.1 | 21.1 | 15.9 | 20.4 | 21.1 | top |  |
| 41 | Phantasmal Cloak (18689) | 37.3 |  |  |  | 37.3 | 36.5 | 35.9 | 30.5 | 31.3 | 33.7 | 26.8 | top |  |
| 43 | Graverot Cape (11677) | 36.4 |  |  |  | 36.4 | 34.5 | 35.4 | 29.9 | 32.8 | 33.0 | 24.1 | top |  |
| 44 | Stoneshield Cloak (12551) | 35.6 |  |  |  | 35.6 | 35.0 | 34.5 | 28.3 | 28.3 | 31.4 | 25.1 | top |  |
| 45 | Deathguard's Cloak (20068) | 33.8 |  |  |  | 33.8 | 34.0 | 32.1 | 32.0 | 30.1 | 34.8 | 32.7 | top |  |
| 46 | Juno's Shadow (17061) | 33.5 |  |  |  | 33.5 | 34.6 | 29.8 | 24.6 | 28.6 | 29.1 | 22.2 | top |  |
| 49 | Armswake Cloak (13203) | 33.6 |  |  |  | 33.6 | 32.8 | 32.4 | 27.6 | 29.1 | 30.2 | 22.6 | top |  |
| 57 | Archivist Cape of Stamina (13386, suffix 287) | 32.5 |  |  |  | 32.5 | 28.9 | 30.4 | 26.6 | 31.2 | 30.4 | 21.1 | top |  |
| 58 | Nightfall Drape (12465) | 32.4 |  |  |  | 32.4 | 31.8 | 31.3 | 26.7 | 28.4 | 29.3 | 22.2 | top |  |

## chest (50 of 2500 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Scale Breastplate (15141) | 125.5 |  |  |  | 125.5 | 121.3 | 119.2 | 114.7 | 108.2 | 126.2 | 119.5 | top, current |  |
| 2 | Furbolg Rib Protector (280084) | 101.7 |  |  |  | 101.7 | 124.0 | 83.5 | 99.5 | 79.7 | 104.0 | 108.8 | top, guide |  |
| 3 | Breastplate of Bloodthirst (12757) | 97.5 |  |  |  | 97.5 | 114.8 | 83.5 | 104.1 | 83.0 | 110.1 | 121.8 | top |  |
| 4 | Dawn Armor (252483) | 70.5 |  |  |  | 70.5 | 88.2 | 57.0 | 88.7 | 58.2 | 91.9 | 118.5 | top |  |
| 5 | Beaststalker's Tunic (16674) | 100.7 |  |  | 4.8 | 105.5 | 106.5 | 99.8 | 102.8 | 93.6 | 112.8 | 114.5 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Songbird Blouse (13378) | 83.8 |  |  |  | 83.8 | 88.2 | 78.7 | 87.4 | 77.1 | 102.8 | 111.2 | top |  |
| 7 | Savage Gladiator Chain (11726) | 104.5 |  |  | 3.0 | 107.5 | 105.3 | 102.9 | 100.3 | 89.2 | 108.6 | 104.3 | top, guide |  |
| 8 | Chain of The Five Thunders (227024) | 103.0 |  |  | 4.8 | 107.8 | 104.2 | 102.2 | 89.5 | 88.9 | 98.3 | 83.5 | top |  |
| 9 | Hyena Hide Jerkin (18478) | 67.3 |  |  |  | 67.3 | 73.1 | 62.7 | 77.3 | 63.1 | 91.5 | 107.7 | top |  |
| 10 | Ogre Forged Hauberk (18530) | 98.2 |  |  |  | 98.2 | 98.3 | 92.8 | 96.0 | 82.5 | 104.5 | 107.3 | top, guide |  |
| 11 | Bloodmail Hauberk (14611) | 91.8 |  |  | 3.6 | 95.5 | 93.9 | 85.2 | 89.0 | 88.2 | 106.2 | 105.6 | top |  |
| 12 | Shadowcraft Tunic (16721) | 74.5 |  |  | 4.8 | 79.3 | 91.4 | 68.6 | 87.6 | 72.4 | 92.4 | 103.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Royal Decorated Armor (11820) | 102.9 |  |  |  | 102.9 | 103.1 | 98.8 | 92.7 | 87.4 | 101.7 | 92.9 | top |  |
| 14 | Cutthroat Chestguard (276739) | 90.8 |  |  |  | 90.8 | 102.4 | 78.3 | 74.7 | 69.9 | 79.0 | 65.5 | top |  |
| 15 | Scales of the Devourer (282027) | 100.3 |  |  |  | 100.3 | 101.4 | 96.3 | 92.8 | 85.8 | 101.8 | 97.9 | top |  |
| 16 | Masterwork Breastplate of Agility (10266, suffix 371) | 69.8 |  |  |  | 69.8 | 74.3 | 66.2 | 78.5 | 60.5 | 85.5 | 101.5 | top |  |
| 16 | Masterwork Breastplate of Stamina (10266, suffix 346) | 96.4 |  |  |  | 96.4 | 94.2 | 93.2 | 77.5 | 79.5 | 85.5 | 65.8 | top |  |
| 16 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 94.5 |  |  |  | 94.5 | 96.4 | 90.6 | 91.0 | 81.0 | 99.5 | 99.2 | top |  |
| 17 | Triumphant Chestpiece of Agility (15680, suffix 371) | 69.8 |  |  |  | 69.8 | 74.3 | 66.2 | 78.5 | 60.5 | 85.5 | 101.5 | top |  |
| 17 | Triumphant Chestpiece of Stamina (15680, suffix 346) | 96.4 |  |  |  | 96.4 | 94.2 | 93.2 | 77.5 | 79.5 | 85.5 | 65.8 | top |  |
| 17 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 94.5 |  |  |  | 94.5 | 96.4 | 90.6 | 91.0 | 81.0 | 99.5 | 99.2 | top |  |
| 18 | Mercurial Breastplate of Agility (10157, suffix 371) | 69.1 |  |  |  | 69.1 | 73.7 | 65.6 | 78.0 | 60.0 | 84.9 | 101.1 | top |  |
| 18 | Mercurial Breastplate of Stamina (10157, suffix 346) | 95.8 |  |  |  | 95.8 | 93.6 | 92.6 | 77.0 | 79.0 | 84.8 | 65.3 | top |  |
| 18 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 93.9 |  |  |  | 93.9 | 95.8 | 90.0 | 90.5 | 80.5 | 99.0 | 98.7 | top |  |
| 19 | Vest of The Five Thunders (227004) | 95.0 |  |  | 4.8 | 99.8 | 100.5 | 92.7 | 83.2 | 85.5 | 94.9 | 73.7 | top |  |
| 20 | Tunic of The Five Thunders (227016) | 95.2 |  |  | 4.8 | 100.0 | 93.5 | 95.5 | 83.5 | 87.2 | 91.8 | 75.5 | top |  |
| 21 | Magnificent Breastplate of Agility (15669, suffix 370) | 67.0 |  |  |  | 67.0 | 71.4 | 63.6 | 75.5 | 58.1 | 82.2 | 97.8 | top |  |
| 21 | Magnificent Breastplate of Stamina (15669, suffix 345) | 92.7 |  |  |  | 92.7 | 90.6 | 89.7 | 74.5 | 76.5 | 82.2 | 63.2 | top |  |
| 21 | Magnificent Breastplate of the Monkey (15669, suffix 635) | 90.0 |  |  |  | 90.0 | 91.8 | 86.2 | 86.5 | 77.0 | 94.7 | 94.3 | top |  |
| 22 | Impenetrable Breastplate of Agility (15660, suffix 370) | 66.3 |  |  |  | 66.3 | 70.8 | 63.0 | 75.0 | 57.6 | 81.6 | 97.3 | top |  |
| 22 | Impenetrable Breastplate of Stamina (15660, suffix 345) | 92.0 |  |  |  | 92.0 | 90.0 | 89.0 | 74.0 | 76.0 | 81.5 | 62.7 | top |  |
| 22 | Impenetrable Breastplate of the Monkey (15660, suffix 635) | 89.3 |  |  |  | 89.3 | 91.1 | 85.6 | 86.0 | 76.5 | 94.1 | 93.8 | top |  |
| 23 | Breastplate of the Chosen (13090) | 93.2 |  |  |  | 93.2 | 91.3 | 88.2 | 87.1 | 84.2 | 96.5 | 92.9 | top |  |
| 24 | Vest of Elements (16666) | 88.8 |  |  | 5.2 | 94.0 | 94.5 | 88.3 | 77.3 | 78.0 | 86.6 | 71.3 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Atal'ai Breastplate of Agility (10784, suffix 368) | 65.1 |  |  |  | 65.1 | 69.1 | 61.7 | 72.8 | 56.7 | 79.2 | 93.6 | top |  |
| 25 | Atal'ai Breastplate of Stamina (10784, suffix 343) | 89.0 |  |  |  | 89.0 | 87.0 | 85.9 | 71.9 | 73.7 | 79.2 | 61.5 | top |  |
| 25 | Atal'ai Breastplate of the Monkey (10784, suffix 632) | 87.2 |  |  |  | 87.2 | 88.8 | 83.5 | 84.0 | 74.9 | 91.7 | 91.3 | top |  |
| 26 | Engraved Breastplate of Stamina (10230, suffix 343) | 87.9 |  |  |  | 87.9 | 86.0 | 85.0 | 70.5 | 72.3 | 77.8 | 60.0 | top |  |
| 31 | Invulnerable Mail (12641) | 88.4 |  |  |  | 88.4 | 86.5 | 85.5 | 70.5 | 71.3 | 78.0 | 61.4 | top |  |
| 37 | Dreamwalker Armor (13123) | 84.8 |  |  |  | 84.8 | 79.0 | 80.4 | 69.0 | 76.7 | 77.5 | 60.8 | top |  |
| 46 | Defias Enforcer's Chest (287020) | 61.3 |  |  |  | 61.3 | 64.5 | 58.1 | 67.5 | 55.5 | 73.5 | 83.0 | unvalued: set not in the sim |  |
| 72 | Dragonscale Breastplate (8367) | 71.2 |  |  |  | 71.2 | 72.2 | 68.0 | 55.8 | 57.6 | 64.0 | 50.5 | unvalued: unmodelled use |  |
| 78 | Stormshroud Armor (15056) | 42.2 |  |  | 0.9 | 43.2 | 41.6 | 36.9 | 48.5 | 38.0 | 58.0 | 68.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 92 | Dreadmist Robe (16700) | 57.0 |  |  | 5.2 | 62.2 | 61.6 | 57.2 | 52.9 | 57.2 | 60.1 | 44.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Wildheart Vest (16706) | 54.3 |  |  | 6.4 | 60.8 | 55.6 | 57.3 | 51.5 | 59.5 | 57.4 | 46.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Cadaverous Armor (14637) | 51.7 |  |  | 4.3 | 56.0 | 56.3 | 51.6 | 52.5 | 50.5 | 60.3 | 59.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 135 | The Postmaster's Tunic (13388) | 47.2 |  |  | 5.5 | 52.6 | 50.0 | 49.2 | 44.9 | 50.5 | 49.8 | 41.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 140 | Devout Robe (16690) | 45.5 |  |  | 5.2 | 50.8 | 46.9 | 47.0 | 43.2 | 50.4 | 48.4 | 39.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Magister's Robes (16688) | 41.5 |  |  | 5.2 | 46.8 | 44.5 | 42.5 | 39.5 | 44.4 | 44.3 | 37.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 215 | Twilight Cultist Robe (20407) | 10.2 |  |  |  | 10.2 | 10.1 | 9.9 | 8.0 | 7.8 | 8.9 | 7.5 | unvalued: set not in the sim |  |

## wrist (49 of 1472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Magistrate's Cuffs (18726) | 47.8 |  |  |  | 47.8 | 50.9 | 44.5 | 49.8 | 44.8 | 61.8 | 67.0 | top |  |
| 2 | Forest Stalker's Bracers (19587) | 43.6 |  |  |  | 43.6 | 46.5 | 41.1 | 50.9 | 40.5 | 55.2 | 64.9 | top, current |  |
| 3 | Time-Forgotten Bindings (287041) | 52.6 |  |  |  | 52.6 | 64.0 | 41.8 | 44.0 | 40.6 | 45.4 | 37.6 | top |  |
| 4 | Beaststalker's Bindings (16681) | 45.8 |  |  | 4.8 | 50.5 | 52.6 | 48.4 | 53.5 | 45.2 | 57.9 | 63.1 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Blackmist Armguards (12966) | 49.4 |  |  |  | 49.4 | 62.8 | 37.5 | 40.4 | 37.1 | 42.1 | 35.2 | top |  |
| 6 | Slashclaw Bracers (13211) | 47.9 |  |  |  | 47.9 | 60.0 | 37.0 | 46.0 | 39.0 | 47.3 | 47.2 | top, guide |  |
| 7 | Forest Stalker's Bracers (19589) | 38.2 |  |  |  | 38.2 | 40.9 | 36.1 | 44.9 | 35.5 | 48.7 | 57.5 | top |  |
| 8 | Shadowcraft Bracers (16710) | 33.8 |  |  | 4.8 | 38.6 | 40.9 | 36.8 | 44.1 | 36.0 | 47.4 | 54.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | War Painted Cuffs (277222) | 34.7 |  |  |  | 34.7 | 37.5 | 32.1 | 37.5 | 32.8 | 47.3 | 53.5 | top |  |
| 10 | Bands of The Five Thunders (227017) | 48.1 |  |  | 4.8 | 52.9 | 52.1 | 50.2 | 44.0 | 45.2 | 48.5 | 41.0 | top |  |
| 11 | Bindings of The Five Thunders (227001) | 45.8 |  |  | 4.8 | 50.6 | 52.5 | 46.9 | 42.5 | 41.9 | 48.2 | 37.6 | top |  |
| 12 | Rubicund Armguards (11679) | 50.9 |  |  |  | 50.9 | 51.4 | 48.5 | 47.4 | 44.0 | 52.0 | 49.2 | top, guide |  |
| 13 | Demon Howl Wristguards (18394) | 51.9 |  |  |  | 51.9 | 50.7 | 50.1 | 42.0 | 43.4 | 46.2 | 35.5 | top |  |
| 14 | Malefic Bracers (18700) | 45.6 |  |  |  | 45.6 | 47.0 | 43.4 | 45.0 | 41.3 | 51.2 | 51.1 | top |  |
| 15 | Marksman Bands (18296) | 43.0 |  |  |  | 43.0 | 44.6 | 41.1 | 44.1 | 37.6 | 48.1 | 51.1 | top |  |
| 16 | Blackmaw Bindings (287030) | 35.0 |  |  |  | 35.0 | 36.1 | 33.5 | 39.8 | 33.3 | 43.4 | 50.8 | top |  |
| 17 | Satyrhide Armbands (270125) | 34.4 |  |  |  | 34.4 | 36.6 | 31.6 | 38.5 | 30.3 | 42.2 | 50.5 | top |  |
| 18 | Pyremail Wristguards of Agility (11765, suffix 267) | 31.9 |  |  |  | 31.9 | 34.4 | 30.2 | 37.4 | 28.1 | 40.5 | 49.6 | top |  |
| 18 | Pyremail Wristguards of Stamina (11765, suffix 287) | 45.7 |  |  |  | 45.7 | 44.6 | 44.1 | 36.8 | 38.0 | 40.5 | 31.1 | top |  |
| 18 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 45.1 |  |  |  | 45.1 | 46.2 | 43.2 | 44.3 | 39.1 | 48.4 | 49.0 | top |  |
| 19 | Masterwork Bracers of Agility (10265, suffix 267) | 31.5 |  |  |  | 31.5 | 34.0 | 29.8 | 37.0 | 27.9 | 40.2 | 49.2 | top |  |
| 19 | Masterwork Bracers of Stamina (10265, suffix 287) | 45.3 |  |  |  | 45.3 | 44.2 | 43.8 | 36.5 | 37.6 | 40.2 | 30.6 | top |  |
| 19 | Masterwork Bracers of the Monkey (10265, suffix 611) | 44.8 |  |  |  | 44.8 | 45.9 | 42.9 | 44.0 | 38.8 | 48.0 | 48.5 | top |  |
| 20 | Triumphant Bracers of Agility (15679, suffix 267) | 31.2 |  |  |  | 31.2 | 33.7 | 29.6 | 36.9 | 27.6 | 40.0 | 49.0 | top |  |
| 20 | Triumphant Bracers of Stamina (15679, suffix 287) | 45.0 |  |  |  | 45.0 | 44.0 | 43.5 | 36.2 | 37.5 | 40.0 | 30.5 | top |  |
| 20 | Triumphant Bracers of the Monkey (15679, suffix 611) | 44.5 |  |  |  | 44.5 | 45.5 | 42.6 | 43.8 | 38.6 | 47.8 | 48.4 | top |  |
| 21 | Mercurial Bracers of Agility (10156, suffix 267) | 31.0 |  |  |  | 31.0 | 33.5 | 29.3 | 36.6 | 27.4 | 39.8 | 48.8 | top |  |
| 21 | Mercurial Bracers of Shadow Protection (10156, suffix 990414) | 44.3 |  |  |  | 44.3 | 44.6 | 41.5 | 33.9 | 36.5 | 38.7 | 29.8 | top |  |
| 21 | Mercurial Bracers of Stamina (10156, suffix 287) | 44.8 |  |  |  | 44.8 | 43.8 | 43.2 | 36.0 | 37.2 | 39.8 | 30.3 | top |  |
| 21 | Mercurial Bracers of the Monkey (10156, suffix 609) | 42.5 |  |  |  | 42.5 | 43.6 | 40.6 | 42.1 | 36.9 | 46.0 | 47.0 | top |  |
| 22 | Magnificent Bracers of Agility (15668, suffix 267) | 30.4 |  |  |  | 30.4 | 32.9 | 28.8 | 36.2 | 27.1 | 39.3 | 48.4 | top |  |
| 22 | Magnificent Bracers of Stamina (15668, suffix 287) | 44.2 |  |  |  | 44.2 | 43.2 | 42.8 | 35.6 | 36.9 | 39.3 | 29.9 | top |  |
| 22 | Magnificent Bracers of the Monkey (15668, suffix 609) | 42.0 |  |  |  | 42.0 | 43.1 | 40.1 | 41.8 | 36.5 | 45.5 | 46.6 | top |  |
| 22 | Magnificent Bracers of the Monkey (15668, suffix 610) | 42.9 |  |  |  | 42.9 | 43.8 | 41.0 | 41.7 | 37.1 | 45.5 | 45.5 | top |  |
| 23 | Shamanic Wristguards (280069) | 47.6 |  |  |  | 47.6 | 44.5 | 44.1 | 38.2 | 42.0 | 43.6 | 33.5 | top |  |
| 24 | Deepfury Bracers (13120) | 29.4 |  |  |  | 29.4 | 31.8 | 27.6 | 35.9 | 27.4 | 38.8 | 47.4 | top |  |
| 25 | Bracers of The Five Thunders (227009) | 41.5 |  |  | 4.8 | 46.2 | 43.3 | 44.2 | 38.9 | 43.2 | 43.0 | 35.1 | top |  |
| 26 | Lordly Armguards (13135) | 44.0 |  |  |  | 44.0 | 43.0 | 41.7 | 41.7 | 40.8 | 46.2 | 44.4 | top |  |
| 27 | Bindings of Elements (16671) | 39.0 |  |  | 5.2 | 44.3 | 45.6 | 39.7 | 37.7 | 39.8 | 40.6 | 34.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Engraved Bracers of Agility (10229, suffix 212) | 28.9 |  |  |  | 28.9 | 31.2 | 27.4 | 34.2 | 25.6 | 37.1 | 45.6 | top |  |
| 29 | Impenetrable Bindings of Agility (15659, suffix 212) | 28.7 |  |  |  | 28.7 | 31.0 | 27.1 | 34.0 | 25.4 | 36.9 | 45.4 | top |  |
| 30 | Windtalker's Wristguards (19582) | 45.2 |  |  |  | 45.2 | 42.9 | 42.9 | 37.2 | 40.0 | 41.4 | 33.6 | top |  |
| 31 | Yeti Hide Bracers (19113) | 42.8 |  |  |  | 42.8 | 43.5 | 40.9 | 41.4 | 38.1 | 45.2 | 43.8 | top |  |
| 34 | Brazecore Armguards (13179) | 44.2 |  |  |  | 44.2 | 40.8 | 41.0 | 35.8 | 40.1 | 41.2 | 32.0 | top |  |
| 36 | Elven Chain Wristguards (269501) | 43.5 |  |  |  | 43.5 | 42.6 | 42.1 | 35.0 | 35.5 | 38.6 | 30.6 | top |  |
| 79 | Dreadmist Bracers (16703) | 27.6 |  |  | 5.2 | 32.8 | 31.3 | 30.8 | 28.1 | 31.4 | 30.9 | 25.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Devout Bracers (16697) | 21.1 |  |  | 5.2 | 26.3 | 23.9 | 25.0 | 23.1 | 27.4 | 25.4 | 20.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Magister's Bindings (16683) | 21.7 |  |  | 5.2 | 26.9 | 27.1 | 24.2 | 23.7 | 25.6 | 27.1 | 20.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Wildheart Bracers (16714) | 17.4 |  |  | 6.4 | 23.8 | 23.6 | 21.4 | 20.4 | 21.0 | 22.6 | 21.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (48 of 1738 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Quickdraw Gloves (18377) | 60.0 |  |  |  | 60.0 | 66.0 | 52.5 | 71.8 | 59.4 | 89.2 | 109.7 | top |  |
| 2 | Voone's Vice Grips (13963) | 77.2 |  |  |  | 77.2 | 97.7 | 60.2 | 71.2 | 58.1 | 73.2 | 71.7 | top, guide |  |
| 3 | Raider Gloves (272099) | 67.2 |  |  |  | 67.2 | 71.2 | 63.5 | 76.5 | 62.0 | 83.0 | 95.0 | top, current |  |
| 4 | Gauntlets of Deftness (22410) | 74.5 |  |  |  | 74.5 | 77.0 | 70.5 | 75.5 | 64.3 | 82.7 | 88.3 | top, guide |  |
| 5 | Raider Handguards (272101) | 86.9 |  |  |  | 86.9 | 85.5 | 81.8 | 69.8 | 71.7 | 78.0 | 64.6 | top | yes |
| 6 | Plaguebat Fur Gloves (18744) | 63.6 |  |  |  | 63.6 | 68.6 | 58.6 | 66.5 | 58.6 | 77.9 | 85.7 | top |  |
| 7 | Skyfury Gauntlets (20133) | 74.0 |  |  |  | 74.0 | 84.5 | 62.1 | 62.4 | 54.9 | 64.7 | 55.9 | top |  |
| 8 | Gauntlets of The Five Thunders (227006) | 69.0 |  |  | 4.8 | 73.8 | 84.3 | 61.0 | 62.4 | 60.9 | 65.8 | 56.9 | top |  |
| 9 | Darkspinner Claws (13532) | 68.5 |  |  |  | 68.5 | 81.8 | 56.6 | 53.8 | 52.0 | 59.8 | 49.0 | top |  |
| 10 | Raider Gloves (272100) | 56.5 |  |  |  | 56.5 | 59.9 | 53.4 | 64.5 | 52.1 | 70.0 | 80.5 | top |  |
| 11 | Desertstalkers's Gauntlets (20713) | 73.4 |  |  |  | 73.4 | 75.1 | 69.1 | 71.7 | 63.9 | 78.8 | 80.2 | top |  |
| 12 | Albinofur Grips (280026) | 71.7 |  | 2.0 |  | 73.7 | 74.5 | 70.8 | 69.2 | 63.5 | 75.6 | 72.4 | top |  |
| 13 | Beaststalker's Gloves (16676) | 61.1 |  |  | 4.8 | 66.0 | 65.5 | 62.5 | 65.6 | 61.4 | 71.8 | 73.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Scalegut Clenchers (275616) | 71.2 |  |  |  | 71.2 | 72.2 | 68.5 | 66.1 | 61.4 | 73.0 | 68.4 | top, guide |  |
| 15 | Storm Gauntlets (12632) | 56.8 | 2.9 |  |  | 59.6 | 72.4 | 48.6 | 50.2 | 44.9 | 51.9 | 46.2 | top |  |
| 16 | Raider Handguards (272102) | 71.7 |  |  |  | 71.7 | 70.5 | 67.5 | 57.5 | 59.0 | 64.3 | 53.3 | top |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 65.0 |  |  |  | 65.0 | 66.3 | 62.1 | 63.5 | 56.3 | 69.2 | 69.5 | top |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 64.0 |  |  |  | 64.0 | 65.7 | 61.2 | 63.5 | 55.6 | 69.2 | 70.7 | top |  |
| 18 | Masterwork Gauntlets of Agility (10268, suffix 363) | 45.0 |  |  |  | 45.0 | 48.5 | 42.6 | 52.6 | 39.7 | 57.1 | 69.5 | top |  |
| 18 | Masterwork Gauntlets of Shadow Protection (10268, suffix 990365) | 63.7 |  |  |  | 63.7 | 64.1 | 59.8 | 48.8 | 52.5 | 55.6 | 42.9 | top |  |
| 18 | Masterwork Gauntlets of Stamina (10268, suffix 338) | 64.3 |  |  |  | 64.3 | 62.9 | 62.2 | 51.8 | 53.4 | 57.1 | 43.6 | top |  |
| 18 | Masterwork Gauntlets of the Monkey (10268, suffix 621) | 61.9 |  |  |  | 61.9 | 63.4 | 59.2 | 60.9 | 53.5 | 66.5 | 67.5 | top |  |
| 18 | Masterwork Gauntlets of the Monkey (10268, suffix 622) | 62.8 |  |  |  | 62.8 | 64.1 | 60.1 | 60.9 | 54.1 | 66.5 | 66.3 | top |  |
| 19 | Triumphant Gauntlets of Agility (15682, suffix 363) | 45.0 |  |  |  | 45.0 | 48.5 | 42.6 | 52.6 | 39.7 | 57.1 | 69.5 | top |  |
| 19 | Triumphant Gauntlets of Stamina (15682, suffix 338) | 64.3 |  |  |  | 64.3 | 62.9 | 62.2 | 51.8 | 53.4 | 57.1 | 43.6 | top |  |
| 19 | Triumphant Gauntlets of the Monkey (15682, suffix 621) | 61.9 |  |  |  | 61.9 | 63.4 | 59.2 | 60.9 | 53.5 | 66.5 | 67.5 | top |  |
| 19 | Triumphant Gauntlets of the Monkey (15682, suffix 622) | 62.8 |  |  |  | 62.8 | 64.1 | 60.1 | 60.9 | 54.1 | 66.5 | 66.3 | top |  |
| 20 | Savage Gladiator Grips (11730) | 65.3 |  |  | 3.0 | 68.3 | 68.8 | 64.3 | 62.8 | 59.0 | 69.1 | 65.9 | top |  |
| 21 | Edgemaster's Handguards (14551) | 40.1 |  | 12.8 |  | 53.0 | 68.0 | 53.8 | 48.9 | 35.5 | 49.8 | 47.1 | top |  |
| 22 | Mercurial Gauntlets of Stamina (10161, suffix 337) | 61.8 |  |  |  | 61.8 | 60.4 | 59.8 | 49.8 | 51.3 | 54.9 | 42.0 | top |  |
| 22 | Mercurial Gauntlets of the Monkey (10161, suffix 621) | 61.1 |  |  |  | 61.1 | 62.6 | 58.5 | 60.2 | 52.9 | 65.8 | 67.0 | top |  |
| 23 | Fists of The Five Thunders (227022) | 61.8 |  |  | 4.8 | 66.5 | 63.6 | 63.0 | 56.0 | 54.6 | 61.0 | 52.2 | top |  |
| 24 | Magnificent Gauntlets of Agility (15672, suffix 362) | 43.0 |  |  |  | 43.0 | 46.2 | 40.8 | 50.2 | 37.9 | 54.5 | 66.3 | top |  |
| 24 | Magnificent Gauntlets of Stamina (15672, suffix 337) | 61.4 |  |  |  | 61.4 | 60.0 | 59.4 | 49.5 | 51.0 | 54.5 | 41.6 | top |  |
| 24 | Magnificent Gauntlets of the Monkey (15672, suffix 620) | 59.9 |  |  |  | 59.9 | 61.2 | 57.3 | 58.5 | 51.7 | 63.9 | 64.3 | top |  |
| 25 | Wastewalker's Gauntlets (20712) | 62.1 |  |  |  | 62.1 | 60.9 | 58.8 | 58.8 | 56.8 | 65.1 | 63.1 | top |  |
| 26 | Gauntlets of Accuracy (18349) | 51.5 |  |  |  | 51.5 | 64.4 | 40.2 | 55.1 | 43.8 | 57.2 | 64.8 | top |  |
| 27 | Engraved Gauntlets of the Monkey (10232, suffix 620) | 59.0 |  |  |  | 59.0 | 60.5 | 56.5 | 57.9 | 51.1 | 63.2 | 63.8 | top |  |
| 29 | Gauntlets of Elements (16672) | 49.9 |  |  | 5.2 | 55.1 | 63.2 | 44.5 | 47.4 | 47.3 | 49.6 | 43.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Bloodmail Gauntlets (14615) | 59.5 |  |  | 3.6 | 63.1 | 60.1 | 59.7 | 52.8 | 51.1 | 57.6 | 48.9 | top |  |
| 33 | Shadowcraft Gloves (16712) | 44.8 |  |  | 4.8 | 49.5 | 49.1 | 47.6 | 53.2 | 49.2 | 57.8 | 61.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Grasp of The Five Thunders (227014) | 53.8 |  |  | 4.8 | 58.5 | 53.9 | 56.1 | 49.2 | 55.9 | 54.6 | 44.0 | top |  |
| 51 | Dreadmist Wraps (16705) | 42.0 |  |  | 5.2 | 47.3 | 57.0 | 36.0 | 41.6 | 41.8 | 42.6 | 35.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Cadaverous Gloves (14640) | 39.0 |  |  | 4.3 | 43.2 | 42.4 | 41.7 | 36.3 | 36.8 | 39.4 | 32.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 98 | Stormshroud Gloves (21278) | 29.9 |  |  | 0.9 | 30.9 | 42.0 | 20.4 | 27.4 | 18.6 | 26.0 | 25.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 117 | Magister's Gloves (16684) | 27.9 |  |  | 5.2 | 33.1 | 29.9 | 31.1 | 28.9 | 34.9 | 32.2 | 26.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Devout Gloves (16692) | 26.0 |  |  | 5.2 | 31.2 | 27.4 | 29.9 | 27.6 | 34.2 | 30.6 | 24.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Wildheart Gloves (16717) | 18.3 |  |  | 6.4 | 24.7 | 20.2 | 23.8 | 22.4 | 29.1 | 24.9 | 20.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (47 of 1591 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmaw Chain Belt (280067) | 70.5 |  |  |  | 70.5 | 75.4 | 62.9 | 81.8 | 67.5 | 95.6 | 114.0 | top, current |  |
| 2 | Vosh'gajin's Strand (13962) | 48.1 |  |  |  | 48.1 | 51.9 | 40.3 | 60.9 | 48.2 | 78.5 | 99.7 | top |  |
| 3 | Veilpiercer Girdle (280070) | 57.3 |  |  |  | 57.3 | 61.4 | 53.0 | 67.5 | 58.2 | 83.0 | 97.8 | top |  |
| 4 | Girdle of The Five Thunders (227018) | 66.4 |  |  | 4.8 | 71.2 | 83.5 | 58.4 | 59.9 | 55.2 | 63.0 | 55.8 | top |  |
| 5 | Nagmara's Whipping Belt (11866) | 53.6 |  |  |  | 53.6 | 57.9 | 49.5 | 57.9 | 50.9 | 72.8 | 82.2 | top |  |
| 6 | Marksman's Girdle (22232) | 54.0 |  |  |  | 54.0 | 69.3 | 41.5 | 61.2 | 44.0 | 64.0 | 77.3 | top |  |
| 7 | Scalegut Belt (275617) | 67.5 |  |  |  | 67.5 | 69.2 | 64.8 | 65.5 | 58.9 | 72.3 | 71.2 | top, guide |  |
| 8 | Sash of the Grand Hunt (22207) | 65.2 |  |  |  | 65.2 | 66.8 | 61.6 | 64.3 | 56.9 | 70.5 | 72.1 | top |  |
| 9 | Belt of the Trickster (22325) | 46.5 |  |  |  | 46.5 | 49.9 | 43.9 | 55.1 | 43.1 | 59.6 | 70.8 | top |  |
| 10 | Bloodmail Belt (14614) | 62.0 |  |  | 3.6 | 65.7 | 66.9 | 62.0 | 63.5 | 57.5 | 69.5 | 70.3 | top |  |
| 11 | Dinosaur Hide Belt (287040) | 67.2 |  |  |  | 67.2 | 68.2 | 64.4 | 63.8 | 58.1 | 69.7 | 67.1 | top |  |
| 12 | Warpwood Binding (18393) | 61.0 |  |  |  | 61.0 | 60.6 | 57.5 | 60.5 | 51.1 | 65.5 | 67.5 | top, guide |  |
| 13 | Foresight Girdle of Stamina (13387, suffix 337) | 61.5 |  |  |  | 61.5 | 60.1 | 59.5 | 49.5 | 51.1 | 54.6 | 41.8 | top |  |
| 13 | Foresight Girdle of the Monkey (13387, suffix 622) | 61.8 |  |  |  | 61.8 | 63.0 | 59.1 | 60.0 | 53.4 | 65.5 | 65.5 | top |  |
| 13 | Foresight Girdle of the Monkey (13387, suffix 621) | 60.8 |  |  |  | 60.8 | 62.4 | 58.2 | 60.0 | 52.7 | 65.5 | 66.8 | top |  |
| 14 | Masterwork Girdle of Stamina (10269, suffix 337) | 59.5 |  |  |  | 59.5 | 58.2 | 57.5 | 48.0 | 49.6 | 52.9 | 40.3 | top |  |
| 14 | Masterwork Girdle of the Monkey (10269, suffix 622) | 59.8 |  |  |  | 59.8 | 61.0 | 57.1 | 58.5 | 51.9 | 63.8 | 64.0 | top |  |
| 14 | Masterwork Girdle of the Monkey (10269, suffix 621) | 58.8 |  |  |  | 58.8 | 60.4 | 56.2 | 58.5 | 51.2 | 63.8 | 65.3 | top |  |
| 15 | Cord of The Five Thunders (227008) | 60.4 |  |  | 4.8 | 65.2 | 62.3 | 61.4 | 54.6 | 53.5 | 59.5 | 50.8 | top |  |
| 16 | Frostwolf Mail Belt (19088) | 61.5 |  |  |  | 61.5 | 62.6 | 57.5 | 58.9 | 53.1 | 64.8 | 65.0 | top, guide |  |
| 17 | Mercurial Girdle of Stamina (10154, suffix 337) | 59.1 |  |  |  | 59.1 | 57.8 | 57.2 | 47.6 | 49.2 | 52.5 | 40.0 | top |  |
| 17 | Mercurial Girdle of the Monkey (10154, suffix 622) | 59.4 |  |  |  | 59.4 | 60.7 | 56.8 | 58.1 | 51.5 | 63.5 | 63.8 | top |  |
| 17 | Mercurial Girdle of the Monkey (10154, suffix 621) | 58.4 |  |  |  | 58.4 | 60.0 | 55.9 | 58.2 | 50.9 | 63.5 | 65.0 | top |  |
| 18 | Broodwatcher's Belt (275620) | 64.7 |  |  |  | 64.7 | 63.5 | 62.7 | 52.4 | 54.4 | 58.1 | 44.6 | top |  |
| 19 | Triumphant Girdle of Agility (15683, suffix 362) | 40.4 |  |  |  | 40.4 | 43.6 | 38.2 | 48.1 | 35.9 | 52.2 | 64.4 | top |  |
| 19 | Triumphant Girdle of Stamina (15683, suffix 337) | 58.8 |  |  |  | 58.8 | 57.4 | 56.8 | 47.4 | 49.0 | 52.2 | 39.7 | top |  |
| 19 | Triumphant Girdle of the Monkey (15683, suffix 620) | 57.2 |  |  |  | 57.2 | 58.6 | 54.8 | 56.4 | 49.7 | 61.5 | 62.4 | top |  |
| 20 | Sash of The Five Thunders (227010) | 59.0 |  |  | 4.8 | 63.8 | 59.3 | 60.6 | 53.6 | 57.5 | 59.0 | 48.2 | top |  |
| 21 | Girdle of Beastial Fury (11686) | 45.0 |  |  |  | 45.0 | 47.6 | 41.8 | 46.6 | 41.9 | 57.2 | 62.6 | top |  |
| 22 | Frostbite Girdle (14502) | 52.0 |  |  |  | 52.0 | 53.9 | 49.5 | 54.3 | 47.0 | 59.0 | 62.1 | top |  |
| 23 | Stormseeker's Girdle (272399) | 62.0 |  |  |  | 62.0 | 61.1 | 57.4 | 50.1 | 52.1 | 56.3 | 47.4 | top |  |
| 24 | Magnificent Belt of the Monkey (15673, suffix 620) | 56.5 |  |  |  | 56.5 | 58.0 | 54.1 | 55.9 | 49.2 | 61.0 | 61.9 | top |  |
| 25 | Defiler's Mail Girdle (20195) | 57.0 |  |  | 4.4 | 61.4 | 58.4 | 57.4 | 51.0 | 49.8 | 55.8 | 47.2 | top |  |
| 26 | Defiler's Chain Girdle (20150) | 54.8 |  |  | 5.3 | 60.1 | 57.0 | 57.9 | 51.0 | 48.8 | 54.6 | 46.0 | top |  |
| 27 | Shadowcraft Belt (16713) | 43.1 |  |  | 4.8 | 48.0 | 47.5 | 46.1 | 52.0 | 48.0 | 56.4 | 59.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Windseeker's Belt (272410) | 59.4 |  |  |  | 59.4 | 58.5 | 57.3 | 49.1 | 50.0 | 54.4 | 45.7 | top |  |
| 31 | Beaststalker's Belt (16680) | 49.3 |  |  | 4.8 | 54.0 | 52.9 | 51.2 | 53.1 | 51.1 | 58.4 | 58.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Prophet's Waistcord (272402) | 55.7 |  |  |  | 55.7 | 49.8 | 54.8 | 46.7 | 55.1 | 51.9 | 38.8 | top |  |
| 55 | Cadaverous Belt (14636) | 42.9 |  |  | 4.3 | 47.2 | 47.6 | 43.2 | 45.4 | 43.8 | 52.4 | 52.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 56 | Cord of Elements (16673) | 46.5 |  |  | 5.2 | 51.7 | 51.1 | 47.7 | 43.5 | 45.4 | 49.5 | 40.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Defiler's Lizardhide Girdle (20171) | 45.2 |  |  | 4.4 | 49.6 | 47.0 | 46.0 | 41.7 | 40.3 | 45.5 | 39.2 | set partner |  |
| 67 | Defiler's Cloth Girdle (20163) | 44.8 |  |  | 4.4 | 49.1 | 46.6 | 46.9 | 41.9 | 40.4 | 45.1 | 39.0 | set partner |  |
| 77 | Defiler's Leather Girdle (20190) | 43.0 |  |  | 4.4 | 47.5 | 44.6 | 45.5 | 40.6 | 38.3 | 43.3 | 36.9 | set partner |  |
| 98 | Wildheart Belt (16716) | 35.5 |  |  | 6.4 | 41.9 | 39.2 | 39.1 | 35.8 | 40.5 | 39.6 | 32.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Dreadmist Belt (16702) | 32.4 |  |  | 5.2 | 37.6 | 36.2 | 35.0 | 32.6 | 36.8 | 36.6 | 28.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Magister's Belt (16685) | 27.6 |  |  | 5.2 | 32.8 | 33.3 | 29.1 | 27.9 | 29.1 | 31.5 | 26.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Devout Belt (16696) | 21.7 |  |  | 5.2 | 26.9 | 24.8 | 24.2 | 23.4 | 27.5 | 26.2 | 22.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (50 of 1975 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 118.3 |  |  |  | 118.3 | 134.7 | 103.3 | 125.5 | 97.3 | 132.7 | 147.6 | top, current |  |
| 2 | Warstrife Leggings (11821) | 86.1 |  |  |  | 86.1 | 92.8 | 76.5 | 98.2 | 84.6 | 121.0 | 141.7 | top |  |
| 3 | Legguards of the Chromatic Defier (12903) | 107.6 |  |  |  | 107.6 | 112.7 | 101.4 | 111.0 | 94.6 | 122.3 | 132.0 | top, guide |  |
| 4 | Outrider's Leather Pants (22740) | 106.4 |  |  |  | 106.4 | 107.9 | 101.3 | 109.7 | 93.2 | 118.5 | 123.4 | top |  |
| 5 | Leggings of Freedom and Sorrow (270115) | 76.4 |  |  |  | 76.4 | 82.8 | 71.2 | 87.2 | 72.2 | 103.2 | 120.2 | top |  |
| 6 | Tristam Legguards (12964) | 92.2 |  |  |  | 92.2 | 94.6 | 82.1 | 91.8 | 85.0 | 110.4 | 117.8 | top, guide |  |
| 7 | Cured Staghide Leggings (276339) | 66.6 |  |  |  | 66.6 | 73.4 | 61.5 | 79.2 | 63.9 | 95.5 | 115.3 | top |  |
| 8 | Blademaster Leggings (12963) | 56.7 |  |  |  | 56.7 | 73.1 | 36.0 | 71.3 | 52.2 | 86.8 | 114.2 | top |  |
| 9 | Spearfisher's Waders (287031) | 68.3 |  |  |  | 68.3 | 73.0 | 59.4 | 77.3 | 63.1 | 90.7 | 110.4 | top |  |
| 10 | Beaststalker's Pants (16678) | 78.4 |  |  | 4.8 | 83.2 | 84.5 | 78.6 | 89.1 | 77.8 | 97.4 | 107.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Outrider's Mail Leggings (22676) | 105.0 |  |  |  | 105.0 | 96.9 | 97.2 | 85.8 | 90.3 | 97.0 | 77.8 | top |  |
| 12 | Kilt of The Five Thunders (227005) | 89.2 |  |  | 4.8 | 94.0 | 103.8 | 80.4 | 78.7 | 77.8 | 84.0 | 72.2 | top |  |
| 13 | Plaguehound Leggings (18736) | 69.9 |  |  |  | 69.9 | 88.0 | 56.9 | 81.8 | 59.0 | 85.3 | 103.3 | top |  |
| 14 | Leggings of Destruction (18524) | 101.5 |  |  |  | 101.5 | 100.3 | 95.8 | 93.8 | 85.1 | 102.5 | 97.6 | top, guide |  |
| 15 | Outrider's Lizardhide Pants (22741) | 98.3 |  |  |  | 98.3 | 96.8 | 92.2 | 89.0 | 88.8 | 98.8 | 91.2 | top |  |
| 16 | Savage Gladiator Leggings (11728) | 90.0 |  |  | 3.0 | 93.0 | 94.8 | 89.2 | 90.2 | 80.9 | 98.5 | 98.5 | top |  |
| 17 | Masterwork Legplates of Agility (10273, suffix 371) | 63.4 |  |  |  | 63.4 | 68.1 | 60.0 | 73.5 | 55.7 | 79.9 | 96.9 | top |  |
| 17 | Masterwork Legplates of Stamina (10273, suffix 345) | 88.3 |  |  |  | 88.3 | 86.3 | 85.4 | 71.0 | 73.2 | 78.3 | 60.0 | top |  |
| 17 | Masterwork Legplates of the Monkey (10273, suffix 638) | 88.2 |  |  |  | 88.2 | 90.2 | 84.5 | 86.0 | 76.1 | 94.0 | 94.5 | top |  |
| 18 | Legplates of The Five Thunders (227020) | 89.5 |  |  | 4.8 | 94.2 | 92.7 | 89.0 | 77.3 | 79.2 | 85.8 | 72.2 | top |  |
| 19 | Mercurial Legguards of Agility (10162, suffix 370) | 62.0 |  |  |  | 62.0 | 66.5 | 58.8 | 71.7 | 54.5 | 77.9 | 94.2 | top |  |
| 19 | Mercurial Legguards of Shadow Protection (10162, suffix 990562) | 87.8 |  |  |  | 87.8 | 88.3 | 82.4 | 67.2 | 72.2 | 76.6 | 59.2 | top |  |
| 19 | Mercurial Legguards of Stamina (10162, suffix 345) | 87.8 |  |  |  | 87.8 | 85.8 | 84.8 | 70.6 | 72.8 | 77.8 | 59.6 | top |  |
| 19 | Mercurial Legguards of the Monkey (10162, suffix 635) | 85.1 |  |  |  | 85.1 | 87.0 | 81.5 | 82.7 | 73.3 | 90.4 | 90.7 | top |  |
| 20 | Triumphant Legplates of Agility (15685, suffix 370) | 62.0 |  |  |  | 62.0 | 66.5 | 58.8 | 71.7 | 54.5 | 77.9 | 94.2 | top |  |
| 20 | Triumphant Legplates of Shadow Protection (15685, suffix 990562) | 87.8 |  |  |  | 87.8 | 88.3 | 82.4 | 67.2 | 72.2 | 76.6 | 59.2 | top |  |
| 20 | Triumphant Legplates of Stamina (15685, suffix 345) | 87.8 |  |  |  | 87.8 | 85.8 | 84.8 | 70.6 | 72.8 | 77.8 | 59.6 | top |  |
| 20 | Triumphant Legplates of the Monkey (15685, suffix 635) | 85.1 |  |  |  | 85.1 | 87.0 | 81.5 | 82.7 | 73.3 | 90.4 | 90.7 | top |  |
| 21 | Bloodmail Legguards (14612) | 88.7 |  |  | 3.6 | 92.3 | 93.0 | 87.0 | 84.8 | 79.2 | 93.5 | 90.0 | top |  |
| 22 | Magnificent Leggings of Agility (15676, suffix 370) | 60.9 |  |  |  | 60.9 | 65.4 | 57.6 | 70.8 | 53.5 | 76.8 | 93.3 | top |  |
| 22 | Magnificent Leggings of Stamina (15676, suffix 344) | 84.8 |  |  |  | 84.8 | 82.9 | 82.0 | 68.2 | 70.3 | 75.2 | 57.6 | top |  |
| 22 | Magnificent Leggings of the Monkey (15676, suffix 635) | 83.9 |  |  |  | 83.9 | 85.8 | 80.3 | 81.8 | 72.4 | 89.3 | 89.8 | top |  |
| 23 | Shadowcraft Pants (16709) | 64.3 |  |  | 4.8 | 69.0 | 69.8 | 66.2 | 77.7 | 68.5 | 84.1 | 92.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Unbridled Leggings (18298) | 68.2 |  |  |  | 68.2 | 72.0 | 63.5 | 69.7 | 63.0 | 85.8 | 92.4 | top |  |
| 26 | Silvermoon Leggings (18378) | 88.8 |  |  |  | 88.8 | 88.3 | 83.7 | 77.8 | 78.2 | 87.2 | 75.0 | top |  |
| 27 | Impenetrable Legguards of Stamina (15665, suffix 343) | 82.5 |  |  |  | 82.5 | 80.7 | 79.8 | 66.4 | 68.3 | 73.2 | 56.1 | top |  |
| 27 | Impenetrable Legguards of the Monkey (15665, suffix 632) | 80.8 |  |  |  | 80.8 | 82.5 | 77.4 | 78.5 | 69.5 | 85.8 | 86.0 | top |  |
| 29 | Maelstrom Leggings (14522) | 87.4 |  |  |  | 87.4 | 83.7 | 82.6 | 71.0 | 76.3 | 79.3 | 63.2 | top |  |
| 30 | Legplates of the Chromatic Defier (12945) | 87.0 |  |  |  | 87.0 | 82.7 | 82.8 | 71.0 | 79.2 | 80.3 | 64.2 | top |  |
| 32 | Leggings of The Five Thunders (227012) | 80.5 |  |  | 4.8 | 85.2 | 80.2 | 81.5 | 70.7 | 77.8 | 78.5 | 63.5 | top |  |
| 39 | Outrider's Silk Leggings (22747) | 81.0 |  |  |  | 81.0 | 77.7 | 76.5 | 67.0 | 73.7 | 74.7 | 59.6 | top |  |
| 59 | Kilt of Elements (16668) | 65.8 |  |  | 5.2 | 71.0 | 67.7 | 67.3 | 59.9 | 65.7 | 67.5 | 53.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Cadaverous Leggings (14638) | 61.7 |  |  | 4.3 | 66.0 | 66.0 | 61.4 | 60.8 | 59.6 | 69.3 | 65.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 67 | Defias Enforcer's Legguards (276746) | 44.3 |  |  |  | 44.3 | 61.0 | 32.6 | 52.8 | 34.9 | 54.0 | 68.8 | unvalued: set not in the sim |  |
| 74 | Stormshroud Pants (15057) | 39.0 |  |  | 0.9 | 39.9 | 38.4 | 33.6 | 45.9 | 35.5 | 55.0 | 66.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 92 | Wildheart Kilt (16719) | 55.2 |  |  | 6.4 | 61.6 | 57.8 | 58.5 | 52.6 | 58.9 | 58.2 | 47.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Magister's Leggings (16687) | 46.9 |  |  | 5.2 | 52.1 | 59.2 | 41.2 | 46.0 | 49.2 | 48.2 | 40.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Dreadmist Leggings (16699) | 44.8 |  |  | 5.2 | 50.0 | 45.0 | 47.6 | 43.4 | 52.2 | 48.1 | 37.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | The Postmaster's Trousers (13389) | 42.2 |  |  | 5.5 | 47.6 | 44.0 | 44.5 | 41.0 | 48.0 | 45.6 | 37.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 126 | Devout Skirt (16694) | 39.0 |  |  | 5.2 | 44.2 | 38.9 | 42.0 | 38.7 | 47.8 | 43.1 | 33.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (48 of 1648 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ash Covered Boots (18716) | 63.0 |  |  |  | 63.0 | 69.0 | 55.0 | 77.5 | 63.3 | 94.0 | 116.2 | top |  |
| 2 | Wind Dancer Boots (13260) | 51.2 |  |  |  | 51.2 | 52.4 | 45.0 | 62.9 | 54.9 | 75.5 | 92.8 | top |  |
| 3 | Bloodmail Boots (14616) | 72.2 |  |  | 3.6 | 76.0 | 89.7 | 62.6 | 69.5 | 59.8 | 73.2 | 72.1 | top |  |
| 4 | Beaststalker's Boots (16675) | 65.8 |  |  | 4.8 | 70.5 | 73.4 | 67.0 | 74.2 | 62.4 | 80.5 | 88.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Boots of Ferocity (22472) | 59.0 |  |  |  | 59.0 | 63.1 | 55.0 | 64.8 | 55.1 | 77.0 | 87.5 | top |  |
| 6 | Defiler's Chain Greaves (20154) | 76.8 |  |  | 5.3 | 82.2 | 83.6 | 78.0 | 79.0 | 71.5 | 86.2 | 85.8 | top, current |  |
| 7 | Defiler's Mail Greaves (20199) | 76.8 |  |  | 4.4 | 81.2 | 82.6 | 77.0 | 78.0 | 70.6 | 85.2 | 84.9 | top |  |
| 8 | Drudge Boots (21532) | 75.5 |  |  |  | 75.5 | 78.6 | 72.7 | 75.0 | 67.8 | 84.5 | 84.0 | top |  |
| 9 | Timmy's Galoshes (13402) | 69.8 |  |  |  | 69.8 | 72.0 | 65.6 | 70.3 | 60.8 | 77.2 | 81.7 | top, guide |  |
| 10 | Windreaver Greaves (13967) | 60.2 |  |  |  | 60.2 | 76.7 | 47.6 | 65.2 | 47.1 | 68.1 | 80.7 | top |  |
| 11 | Swiftdart Battleboots (13284) | 68.0 |  |  |  | 68.0 | 70.0 | 63.8 | 68.0 | 59.0 | 74.7 | 78.5 | top, guide |  |
| 12 | Shadowy Mail Greaves (18694) | 77.9 |  |  |  | 77.9 | 77.4 | 74.0 | 61.1 | 64.5 | 68.7 | 53.1 | top |  |
| 13 | Savage Gladiator Greaves (11731) | 68.0 |  |  | 3.0 | 71.0 | 72.7 | 68.0 | 70.0 | 61.9 | 76.2 | 77.8 | top, guide |  |
| 14 | Shadowcraft Boots (16711) | 50.9 |  |  | 4.8 | 55.6 | 62.9 | 50.2 | 63.0 | 49.8 | 67.0 | 77.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Potent Treads (279906) | 58.6 |  |  |  | 58.6 | 61.5 | 53.5 | 58.6 | 53.9 | 72.1 | 77.1 | top |  |
| 16 | Flame Walkers (18047) | 59.7 |  |  |  | 59.7 | 61.4 | 53.2 | 59.1 | 54.4 | 71.5 | 77.0 | top |  |
| 17 | Octoclaw Chain Boots (280017) | 75.7 |  |  |  | 75.7 | 76.4 | 71.1 | 69.5 | 64.7 | 76.8 | 73.3 | top |  |
| 18 | Greaves of Withering Despair (22240) | 63.2 |  |  |  | 63.2 | 75.8 | 50.9 | 52.4 | 47.6 | 55.0 | 48.0 | top |  |
| 19 | Mongoose Boots (18506) | 50.3 |  |  |  | 50.3 | 53.9 | 47.6 | 59.0 | 46.3 | 63.9 | 75.5 | top |  |
| 20 | Treads of The Five Thunders (227023) | 70.4 |  |  | 4.8 | 75.2 | 71.3 | 70.5 | 62.0 | 66.6 | 70.0 | 57.6 | top |  |
| 21 | Fleetfoot Greaves (11627) | 57.0 |  |  |  | 57.0 | 59.8 | 53.6 | 60.8 | 50.0 | 66.5 | 74.5 | top |  |
| 22 | Slippers of The Five Thunders (227007) | 68.8 |  |  | 4.8 | 73.5 | 70.3 | 70.0 | 61.2 | 66.3 | 67.9 | 56.4 | top |  |
| 23 | Masterwork Boots of Agility (10270, suffix 363) | 47.9 |  |  |  | 47.9 | 51.2 | 45.4 | 54.8 | 41.8 | 59.5 | 71.6 | top |  |
| 23 | Masterwork Boots of Shadow Protection (10270, suffix 990365) | 66.5 |  |  |  | 66.5 | 66.8 | 62.5 | 50.9 | 54.5 | 58.0 | 45.0 | top |  |
| 23 | Masterwork Boots of Stamina (10270, suffix 338) | 67.1 |  |  |  | 67.1 | 65.6 | 64.9 | 54.0 | 55.5 | 59.5 | 45.6 | top |  |
| 23 | Masterwork Boots of the Monkey (10270, suffix 621) | 64.7 |  |  |  | 64.7 | 66.2 | 61.9 | 63.0 | 55.6 | 68.9 | 69.6 | top |  |
| 23 | Masterwork Boots of the Monkey (10270, suffix 622) | 65.6 |  |  |  | 65.6 | 66.8 | 62.9 | 63.0 | 56.2 | 68.9 | 68.3 | top |  |
| 24 | Triumphant Sabatons of Agility (15678, suffix 363) | 47.9 |  |  |  | 47.9 | 51.2 | 45.4 | 54.8 | 41.8 | 59.5 | 71.6 | top |  |
| 24 | Triumphant Sabatons of Stamina (15678, suffix 338) | 67.1 |  |  |  | 67.1 | 65.6 | 64.9 | 54.0 | 55.5 | 59.5 | 45.6 | top |  |
| 24 | Triumphant Sabatons of the Monkey (15678, suffix 622) | 65.6 |  |  |  | 65.6 | 66.8 | 62.9 | 63.0 | 56.2 | 68.9 | 68.3 | top |  |
| 24 | Triumphant Sabatons of the Monkey (15678, suffix 621) | 64.7 |  |  |  | 64.7 | 66.2 | 61.9 | 63.0 | 55.6 | 68.9 | 69.6 | top |  |
| 25 | Heavy Timbermaw Boots (19048) | 71.6 |  |  |  | 71.6 | 70.0 | 69.1 | 57.9 | 59.4 | 63.7 | 49.5 | top |  |
| 26 | Mercurial Greaves of Stamina (10155, suffix 338) | 66.3 |  |  |  | 66.3 | 64.8 | 64.2 | 53.4 | 55.0 | 58.9 | 45.1 | top |  |
| 26 | Mercurial Greaves of the Monkey (10155, suffix 621) | 63.9 |  |  |  | 63.9 | 65.3 | 61.1 | 62.5 | 55.0 | 68.2 | 69.0 | top |  |
| 27 | Defiler's Leather Boots (20186) | 63.5 |  |  | 4.4 | 67.8 | 68.8 | 65.1 | 65.4 | 59.6 | 71.0 | 69.6 | top |  |
| 29 | Odious Greaves (18379) | 70.5 |  |  |  | 70.5 | 68.9 | 67.0 | 56.8 | 58.4 | 63.0 | 50.1 | top |  |
| 34 | Defiler's Lizardhide Boots (20167) | 63.1 |  |  | 4.4 | 67.5 | 67.8 | 64.0 | 61.9 | 58.8 | 67.6 | 63.2 | top |  |
| 37 | Greaves of The Five Thunders (227015) | 61.8 |  |  | 4.8 | 66.5 | 60.0 | 63.3 | 55.8 | 64.6 | 62.7 | 49.6 | top |  |
| 47 | Cadaverous Walkers (14641) | 58.5 |  |  | 4.3 | 62.8 | 61.4 | 60.6 | 52.0 | 53.6 | 56.6 | 44.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 50 | Defiler's Cloth Boots (20159) | 56.1 |  |  | 4.4 | 60.5 | 59.5 | 57.8 | 50.0 | 52.0 | 55.0 | 44.7 | set partner |  |
| 78 | Boots of Elements (16670) | 43.5 |  |  | 5.2 | 48.8 | 46.6 | 47.6 | 48.6 | 48.1 | 53.0 | 53.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Sandals (16704) | 42.5 |  |  | 5.2 | 47.8 | 44.9 | 45.9 | 40.9 | 46.2 | 44.8 | 34.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | The Postmaster's Treads (13391) | 40.6 |  |  | 5.5 | 46.0 | 44.1 | 43.2 | 39.0 | 43.2 | 43.1 | 35.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 101 | Defias Enforcer's Prowlers (287021) | 45.0 |  |  |  | 45.0 | 43.9 | 43.2 | 36.9 | 38.2 | 40.4 | 31.1 | unvalued: set not in the sim |  |
| 106 | Wildheart Boots (16715) | 37.0 |  |  | 6.4 | 43.5 | 39.3 | 41.8 | 37.5 | 44.0 | 41.4 | 32.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Devout Sandals (16691) | 28.1 |  |  | 5.2 | 33.4 | 29.4 | 31.9 | 29.3 | 36.0 | 32.5 | 25.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Magister's Boots (16682) | 27.6 |  |  | 5.2 | 32.9 | 29.6 | 30.9 | 28.8 | 34.6 | 32.0 | 26.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Stormcloth Boots (10039) | 31.4 |  |  |  | 31.4 | 31.1 | 30.4 | 26.4 | 28.0 | 28.9 | 23.4 | unvalued: set not in the sim |  |

## finger (48 of 963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drakeclaw Band of Eluding (10795, suffix 1769) | 22.4 |  |  |  | 22.4 | 28.9 | 15.8 | 42.4 | 29.1 | 56.5 | 84.8 | top, current |  |
| 1 | Drakeclaw Band of Stamina (10795, suffix 287) | 32.9 |  |  |  | 32.9 | 34.5 | 30.8 | 33.2 | 31.3 | 40.5 | 41.3 | top |  |
| 1 | Drakeclaw Band of the Monkey (10795, suffix 610) | 31.6 |  |  |  | 31.6 | 35.0 | 29.1 | 39.3 | 31.6 | 46.8 | 56.9 | top |  |
| 2 | Ring of Awareness (272409) | 34.9 |  |  |  | 34.9 | 39.5 | 31.4 | 43.0 | 35.8 | 56.2 | 69.0 | top |  |
| 3 | Prismatic Band of Eluding (12017, suffix 1773) | 16.4 |  |  |  | 16.4 | 20.8 | 10.8 | 32.0 | 21.7 | 41.0 | 62.4 | top |  |
| 3 | Prismatic Band of the Defender (12017, suffix 990423) | 29.7 |  |  |  | 29.7 | 31.5 | 27.8 | 30.9 | 28.7 | 37.8 | 40.0 | top |  |
| 4 | Jungle Ring of Eluding (12016, suffix 1770) | 15.6 |  |  |  | 15.6 | 19.8 | 10.1 | 30.5 | 20.9 | 39.4 | 60.0 | top |  |
| 4 | Jungle Ring of the Defender (12016, suffix 990424) | 27.9 |  |  |  | 27.9 | 29.8 | 26.1 | 29.4 | 27.1 | 36.2 | 38.9 | top |  |
| 5 | Band of the Steadfast Hero (22331) | 34.6 |  |  |  | 34.6 | 38.0 | 31.6 | 39.6 | 34.5 | 50.5 | 58.6 | top |  |
| 6 | Dark Iron Ring of Eluding (11945, suffix 1766) | 14.7 |  |  |  | 14.7 | 18.8 | 9.3 | 29.1 | 19.9 | 37.9 | 57.7 | top |  |
| 7 | Arctic Ring of Eluding (12014, suffix 1766) | 14.7 |  |  |  | 14.7 | 18.8 | 9.3 | 29.1 | 19.9 | 37.9 | 57.7 | top |  |
| 8 | Swamp Ring of Eluding (12015, suffix 1768) | 14.7 |  |  |  | 14.7 | 18.8 | 9.3 | 29.1 | 19.9 | 37.9 | 57.7 | top |  |
| 9 | Ezra's Seal of Authenticity (276396) | 32.8 |  |  |  | 32.8 | 35.2 | 28.5 | 37.6 | 33.7 | 47.5 | 55.1 | top |  |
| 10 | Ring of Demonic Potency (18315) | 29.4 |  |  |  | 29.4 | 32.9 | 26.7 | 35.0 | 29.8 | 45.5 | 54.4 | top |  |
| 11 | Jasper Link of Eluding (11978, suffix 1760) | 13.1 |  |  |  | 13.1 | 16.8 | 7.8 | 26.1 | 18.1 | 34.8 | 53.0 | top |  |
| 12 | Peridot Circle of Eluding (11979, suffix 1760) | 13.1 |  |  |  | 13.1 | 16.8 | 7.8 | 26.1 | 18.1 | 34.8 | 53.0 | top |  |
| 12 | Peridot Circle of the Defender (11979, suffix 990424) | 27.9 |  |  |  | 27.9 | 29.8 | 26.1 | 29.4 | 27.1 | 36.2 | 38.9 | top |  |
| 13 | Opal Ring of Eluding (11980, suffix 1760) | 13.1 |  |  |  | 13.1 | 16.8 | 7.8 | 26.1 | 18.1 | 34.8 | 53.0 | top |  |
| 13 | Opal Ring of the Defender (11980, suffix 990423) | 29.7 |  |  |  | 29.7 | 31.5 | 27.8 | 30.9 | 28.7 | 37.8 | 40.0 | top |  |
| 13 | Opal Ring of the Monkey (11980, suffix 614) | 28.1 |  |  |  | 28.1 | 29.6 | 26.6 | 31.8 | 26.7 | 34.4 | 37.9 | top |  |
| 14 | Quicksilver Ring of Eluding (11991, suffix 1760) | 13.1 |  |  |  | 13.1 | 16.8 | 7.8 | 26.1 | 18.1 | 34.8 | 53.0 | top |  |
| 15 | Vermilion Band of Eluding (11992, suffix 1760) | 13.1 |  |  |  | 13.1 | 16.8 | 7.8 | 26.1 | 18.1 | 34.8 | 53.0 | top |  |
| 15 | Vermilion Band of the Defender (11992, suffix 990424) | 27.9 |  |  |  | 27.9 | 29.8 | 26.1 | 29.4 | 27.1 | 36.2 | 38.9 | top |  |
| 16 | Obsidian Band of Eluding (12004, suffix 1760) | 13.1 |  |  |  | 13.1 | 16.8 | 7.8 | 26.1 | 18.1 | 34.8 | 53.0 | top |  |
| 17 | Granite Ring of Eluding (12005, suffix 1760) | 13.1 |  |  |  | 13.1 | 16.8 | 7.8 | 26.1 | 18.1 | 34.8 | 53.0 | top |  |
| 17 | Granite Ring of the Defender (12005, suffix 990424) | 27.9 |  |  |  | 27.9 | 29.8 | 26.1 | 29.4 | 27.1 | 36.2 | 38.9 | top |  |
| 18 | Naglering (11669) | 34.0 | 4.7 |  |  | 38.6 | 40.8 | 36.2 | 40.0 | 36.4 | 48.5 | 52.5 | top |  |
| 23 | Onyx Ring of Eluding (12001, suffix 1757) | 12.2 |  |  |  | 12.2 | 15.8 | 7.1 | 24.6 | 17.3 | 33.1 | 50.7 | top |  |
| 24 | Marble Circle of Eluding (12002, suffix 1757) | 12.2 |  |  |  | 12.2 | 15.8 | 7.1 | 24.6 | 17.3 | 33.1 | 50.7 | top |  |
| 25 | Cutthroat's Signet (272408) | 34.9 |  |  |  | 34.9 | 50.5 | 23.8 | 41.0 | 27.9 | 41.2 | 50.0 | top, current |  |
| 26 | Don Julio's Band (19325) | 34.4 |  |  |  | 34.4 | 45.2 | 23.6 | 30.9 | 23.6 | 29.6 | 26.4 | top |  |
| 27 | Innervating Band (18701) | 27.9 |  |  |  | 27.9 | 30.2 | 26.2 | 34.8 | 27.1 | 37.5 | 45.0 | top |  |
| 28 | Venomvessel Ring (280015) | 29.4 |  |  |  | 29.4 | 41.8 | 18.5 | 26.2 | 23.7 | 25.4 | 21.1 | top |  |
| 29 | Myrmidon's Signet (2246) | 38.0 |  |  |  | 38.0 | 38.5 | 36.2 | 37.2 | 35.0 | 40.5 | 38.4 | top, guide |  |
| 30 | Rune Band of Wizardry (22339) | 26.4 |  |  |  | 26.4 | 39.6 | 16.6 | 24.1 | 18.6 | 22.6 | 21.0 | top |  |
| 31 | Legionnaire's Band (19510) | 25.9 |  |  |  | 25.9 | 27.6 | 24.4 | 30.4 | 25.0 | 33.0 | 38.1 | top |  |
| 32 | Magma Forged Band (22255) | 23.7 |  |  |  | 23.7 | 25.6 | 22.2 | 29.3 | 23.1 | 31.6 | 37.9 | top |  |
| 33 | Ouroboros Ring (260216) | 37.6 |  |  |  | 37.6 | 36.8 | 36.3 | 30.6 | 31.8 | 33.9 | 26.1 | top |  |
| 34 | Band of Flesh (13373) | 37.0 |  |  |  | 37.0 | 36.8 | 35.5 | 32.9 | 32.8 | 36.0 | 30.4 | top |  |
| 37 | Ring of Protection (15855) | 35.5 |  |  |  | 35.5 | 34.8 | 34.4 | 28.4 | 28.9 | 31.4 | 24.5 | top |  |
| 39 | Blackstone Ring (17713) | 22.4 |  |  |  | 22.4 | 35.4 | 12.2 | 19.9 | 14.7 | 18.5 | 17.4 | top |  |
| 40 | Thrall's Resolve (12544) | 33.6 |  |  |  | 33.6 | 32.9 | 32.5 | 27.1 | 27.3 | 29.9 | 24.1 | top |  |
| 41 | Tarnished Elven Ring (18500) | 18.2 |  |  |  | 18.2 | 33.4 | 8.2 | 25.1 | 12.4 | 23.1 | 32.5 | top |  |
| 42 | Channeler's Ring (272406) | 17.8 |  |  |  | 17.8 | 31.1 | 6.3 | 15.9 | 10.9 | 14.8 | 16.5 | top |  |
| 46 | Insurgent's Band (272064) | 29.8 |  |  |  | 29.8 | 28.9 | 28.6 | 24.8 | 26.5 | 26.9 | 19.6 | top |  |
| 48 | Darkspear Signet (272068) | 28.4 |  |  |  | 28.4 | 25.0 | 26.5 | 23.5 | 28.4 | 27.1 | 18.0 | top |  |
| 59 | The Postmaster's Seal (13392) | 15.6 |  |  | 5.5 | 21.0 | 18.4 | 20.6 | 19.5 | 24.4 | 21.1 | 17.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 129 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (60 of 109 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Frostwolf Insignia Rank 6 (17909) | 18.0 |  |  |  | 18.0 | 23.5 | 8.2 | 37.6 | 27.5 | 53.9 | 82.7 | top, current: unmodelled use |  |
| 2 | Defender's Grip Stabilizer (272440) | 22.4 |  |  |  | 22.4 | 29.8 | 18.5 | 38.5 | 26.7 | 55.5 | 80.4 | top, guide |  |
| 3 | The Lion Horn of Stormwind (14557) | 13.8 |  |  |  | 13.8 | 18.3 | 11.3 | 23.8 | 16.4 | 34.1 | 49.5 | top |  |
| 4 | Smotts' Compass (4130) | 9.0 |  |  |  | 9.0 | 11.8 | 4.2 | 18.8 | 13.8 | 26.9 | 41.3 | top |  |
| 5 | Mark of Tyranny (13966) | 9.0 |  |  |  | 9.0 | 11.8 | 4.2 | 18.8 | 13.8 | 26.9 | 41.3 | top, guide |  |
| 6 | Frostwolf Insignia Rank 3 (17906) | 9.0 |  |  |  | 9.0 | 11.8 | 4.2 | 18.8 | 13.8 | 26.9 | 41.3 | top, unvalued: unmodelled use |  |
| 7 | Frostwolf Insignia Rank 4 (17907) | 9.0 |  |  |  | 9.0 | 11.8 | 4.2 | 18.8 | 13.8 | 26.9 | 41.3 | top, unvalued: unmodelled use |  |
| 8 | Frostwolf Insignia Rank 5 (17908) | 9.0 |  |  |  | 9.0 | 11.8 | 4.2 | 18.8 | 13.8 | 26.9 | 41.3 | top, unvalued: unmodelled use |  |
| 9 | Arena Grand Master (19024) | 9.0 |  |  |  | 9.0 | 11.8 | 4.2 | 18.8 | 13.8 | 26.9 | 41.3 | top, unvalued: unmodelled use |  |
| 10 | Adaptive Combat Assistant (272437) | 14.7 | 9.1 |  |  | 23.8 | 40.8 | 25.6 | 25.7 | 11.8 | 24.1 | 25.2 | top |  |
| 11 | Fingerbreaker Stamp (276743) | 10.3 |  |  |  | 10.3 | 13.8 | 8.6 | 17.8 | 12.3 | 25.6 | 37.1 | top |  |
| 12 | Demon's Blood (10779) | 19.2 |  |  |  | 19.2 | 23.1 | 15.7 | 19.3 | 18.8 | 27.2 | 32.2 | top |  |
| 13 | Force of Will (11810) | 6.9 | 1.9 |  |  | 8.7 | 11.0 | 7.5 | 13.7 | 10.1 | 18.9 | 26.6 | top |  |
| 14 | Smolderweb's Eye (13213) | 10.3 |  |  |  | 10.3 | 24.0 | 0.8 | 9.7 | 4.0 | 8.1 | 9.2 | top |  |
| 15 | Shen'dralar Relic (277559) | 22.7 |  |  |  | 22.7 | 23.5 | 21.4 | 18.1 | 20.1 | 21.1 | 15.2 | top |  |
| 16 | Relentless Raider's Seal (272060) | 21.4 |  |  |  | 21.4 | 21.6 | 20.4 | 17.2 | 18.9 | 19.6 | 14.1 | top |  |
| 17 | Defiler's Talisman (20072) | 20.8 |  |  |  | 20.8 | 20.2 | 20.1 | 17.1 | 18.5 | 18.8 | 13.2 | top, unvalued: unmodelled use |  |
| 18 | Darkspear Voodoo Seal (272061) | 18.2 |  |  |  | 18.2 | 14.3 | 16.4 | 15.1 | 20.1 | 18.2 | 11.4 | top |  |
| 19 | Darkmoon Card: Heroism (19287) | 0.0 | 19.9 |  |  | 19.9 | 19.9 | 19.9 | 19.9 | 19.9 | 19.9 | 19.9 | top |  |
| 20 | Ultra-Flash Shadow Reflector (18639) | 16.4 |  |  |  | 16.4 | 18.6 | 13.2 | 9.9 | 14.1 | 13.5 | 10.1 | top, unvalued: unmodelled use |  |
| 21 | Parachute-Priest Pager (274761) | 16.4 |  |  |  | 16.4 | 18.6 | 13.2 | 9.9 | 14.1 | 13.5 | 10.1 | top |  |
| 22 | Sayaad Charm (284231) | 16.4 |  |  |  | 16.4 | 18.6 | 13.2 | 9.9 | 14.1 | 13.5 | 10.1 | top |  |
| 23 | Rune of the Guard Captain (19120) | 8.3 |  |  |  | 8.3 | 17.6 | 1.5 | 8.0 | 3.8 | 6.4 | 7.5 | top |  |
| 24 | Defiler's Talisman (21115) | 17.4 |  |  |  | 17.4 | 16.9 | 16.8 | 14.2 | 15.4 | 15.6 | 11.1 | top, unvalued: unmodelled use |  |
| 25 | Scalding Flamehoof (280074) | 12.6 |  |  |  | 12.6 | 12.3 | 11.6 | 13.9 | 13.4 | 15.3 | 16.3 | top |  |
| 26 | Guardian Talisman (1490) | 15.6 |  |  |  | 15.6 | 15.2 | 15.1 | 12.8 | 13.8 | 14.1 | 9.9 | top |  |
| 27 | Mark of the Chosen (17774) | 0.0 | 14.2 |  |  | 14.2 | 14.2 | 14.2 | 14.2 | 14.2 | 14.2 | 14.2 | top |  |
| 28 | Mushgog's Crown of Thorns (277558) | 12.3 |  |  |  | 12.3 | 13.9 | 9.9 | 7.5 | 10.5 | 10.1 | 7.5 | top |  |
| 29 | Barov Peasant Caller (14022) | 0.0 | 13.9 |  |  | 13.9 | 13.9 | 13.9 | 13.9 | 13.9 | 13.9 | 13.9 | top |  |
| 30 | Hand of Justice (11815) | 1.4 | 10.4 |  |  | 11.8 | 11.8 | 11.8 | 11.8 | 11.8 | 11.8 | 11.8 | top |  |
| 33 | Heart of Wyrmthalak (22321) | 0.0 | 9.4 |  |  | 9.4 | 9.4 | 9.4 | 9.4 | 9.4 | 9.4 | 9.6 | top |  |
| 34 | Flamebreak Talisman (280071) | 0.0 | 8.8 |  |  | 8.8 | 8.8 | 8.8 | 8.8 | 8.8 | 8.8 | 9.0 | current |  |
| 35 | Chained Essence of Eranikus (10455) | 0.0 | 8.8 |  |  | 8.8 | 8.8 | 8.8 | 8.8 | 8.8 | 8.8 | 8.8 | guide |  |
| 49 | Ankh of Life (1713) | -0.2 |  |  |  | -0.2 | -2.8 | 0.1 | 0.6 | 4.3 | 0.9 | -0.5 | unvalued: unmodelled use |  |
| 54 | Heart of Noxxion (17744) | 1.8 |  |  |  | 1.8 | 2.5 | 2.0 | 1.3 | 1.9 | 3.0 | 1.9 | unvalued: unmodelled use |  |
| 55 | Vigilance Charm (18370) | 2.5 |  |  |  | 2.5 | 2.5 | 2.4 | 2.5 | 2.5 | 2.8 | 3.0 | guide |  |
| 60 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.2 | unvalued: unmodelled use |  |
| 64 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (43 of 582 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 181.7 |  |  | 181.7 | 181.7 | 181.7 | 181.7 | 181.7 | 181.7 | 181.7 | top, current |  |
| 2 | Bone Slicing Hatchet (18737) | 19.2 |  | 45.6 |  | 64.9 | 67.1 | 63.6 | 71.8 | 64.8 | 73.8 | 81.5 | top |  |
| 3 | Lefty's Brass Knuckle (22317) | 11.8 |  | 44.1 |  | 56.0 | 58.1 | 54.9 | 63.6 | 56.7 | 65.1 | 74.5 | top |  |
| 4 | Well Balanced Axe (18347) | 24.6 |  | 38.5 |  | 63.0 | 64.7 | 61.6 | 67.4 | 62.0 | 69.7 | 74.2 | top |  |
| 5 | Mastersmith's Hammer (18048) | 49.7 |  | 9.2 |  | 59.0 | 72.8 | 48.5 | 53.6 | 50.8 | 54.5 | 51.4 | top |  |
| 6 | Bagh Nakh (250618) | 19.2 |  | 33.2 |  | 52.5 | 54.7 | 51.2 | 59.4 | 52.5 | 61.4 | 69.2 | top |  |
| 7 | Scout's Blade (19542) | 19.2 |  | 30.6 |  | 49.9 | 52.0 | 48.6 | 56.8 | 49.8 | 58.7 | 66.5 | top |  |
| 8 | Shadowblade (2163) | 13.7 | 4.3 | 32.6 |  | 50.8 | 65.0 | 40.8 | 53.5 | 44.7 | 51.6 | 57.1 | top |  |
| 9 | Scarlet Kris (5267) | 25.5 |  | 30.0 |  | 55.5 | 56.9 | 54.1 | 58.9 | 54.2 | 61.2 | 64.5 | top |  |
| 10 | Blesswind Hammer of the Channeler (15229, suffix 990614) | 29.8 |  | 33.3 |  | 63.1 | 62.4 | 62.6 | 59.8 | 63.5 | 62.2 | 58.0 | top |  |
| 10 | Blesswind Hammer of the Defender (15229, suffix 990177) | 18.6 |  | 33.3 |  | 52.0 | 53.4 | 50.6 | 53.4 | 51.5 | 58.4 | 60.9 | top |  |
| 11 | Felstone Reaver of the Channeler (15239, suffix 990622) | 31.1 |  | 30.8 |  | 61.9 | 61.0 | 61.4 | 58.6 | 62.8 | 61.1 | 56.8 | top |  |
| 11 | Felstone Reaver of the Defender (15239, suffix 990169) | 20.4 |  | 30.8 |  | 51.1 | 52.5 | 49.8 | 52.3 | 50.6 | 57.4 | 59.5 | top |  |
| 11 | Felstone Reaver of the Sorcerer (15239, suffix 990629) | 30.7 |  | 30.8 |  | 61.5 | 61.9 | 59.9 | 57.7 | 60.2 | 60.5 | 57.8 | top |  |
| 12 | Mindfang (20214) | 53.1 |  | 9.2 |  | 62.2 | 61.1 | 60.9 | 56.9 | 57.6 | 60.3 | 55.8 | top |  |
| 13 | Hand of Edward the Odd (2243) | 34.6 | 0.2 | 22.8 |  | 57.6 | 56.8 | 56.0 | 55.1 | 61.2 | 58.6 | 57.5 | top, guide |  |
| 14 | Swiftstrike Cudgel (11964) | 11.8 |  | 37.7 |  | 49.5 | 61.1 | 41.4 | 52.4 | 44.8 | 51.0 | 56.1 | top |  |
| 15 | Timeworn Mace (18376) | 27.5 |  | 32.9 |  | 60.4 | 59.8 | 59.4 | 55.5 | 56.6 | 57.9 | 52.0 | top |  |
| 16 | Hedgecutter (18498) | 20.4 | 4.2 | 35.1 |  | 59.8 | 59.2 | 59.0 | 56.4 | 57.6 | 58.0 | 53.0 | top |  |
| 17 | King Mosh's Tooth (286613) | 10.5 |  | 31.4 |  | 42.0 | 44.0 | 41.0 | 49.0 | 42.6 | 50.1 | 58.7 | top |  |
| 18 | Demon's Claw of the Champion (15240, suffix 990241) | 22.1 |  | 23.0 |  | 45.0 | 46.4 | 43.5 | 46.0 | 44.2 | 51.2 | 53.0 | top |  |
| 18 | Demon's Claw of the Channeler (15240, suffix 990630) | 34.5 |  | 23.0 |  | 57.5 | 56.7 | 57.0 | 53.8 | 58.2 | 56.6 | 51.8 | top |  |
| 19 | Warlord's Axe of the Channeler (15238, suffix 990622) | 31.1 |  | 23.1 |  | 54.2 | 53.4 | 53.7 | 50.9 | 55.0 | 53.5 | 49.1 | top |  |
| 19 | Warlord's Axe of the Sorcerer (15238, suffix 990629) | 30.7 |  | 23.1 |  | 53.8 | 54.2 | 52.2 | 50.0 | 52.5 | 52.8 | 50.0 | top |  |
| 20 | Glacial Blade (19099) | 8.2 | 2.6 | 28.4 |  | 39.1 | 41.0 | 38.4 | 45.6 | 39.8 | 46.5 | 54.4 | top |  |
| 21 | Axe of Rin'ji (13014) | 23.1 |  | 29.2 |  | 52.4 | 52.8 | 51.4 | 52.2 | 50.6 | 54.2 | 53.1 | top |  |
| 22 | Tooth of the Matriarch (280021) | 12.1 |  | 26.6 |  | 38.8 | 40.0 | 38.0 | 45.0 | 38.3 | 46.9 | 53.9 | top |  |
| 23 | Serathil (13015) | 15.6 |  | 38.0 |  | 53.5 | 53.2 | 53.0 | 50.5 | 50.2 | 52.0 | 50.4 | top |  |
| 24 | Demon Blade of the Channeler (15246, suffix 990622) | 31.1 |  | 21.4 |  | 52.5 | 51.6 | 52.0 | 49.1 | 53.3 | 51.8 | 47.4 | top |  |
| 24 | Demon Blade of the Sorcerer (15246, suffix 990629) | 30.7 |  | 21.4 |  | 52.0 | 52.5 | 50.5 | 48.3 | 50.8 | 51.0 | 48.3 | top |  |
| 25 | Bloodstrike Dagger of the Channeler (15247, suffix 990630) | 34.5 |  | 18.0 |  | 52.5 | 51.7 | 52.0 | 48.8 | 53.2 | 51.6 | 46.9 | top |  |
| 26 | Dire Nail of Agility (10828, suffix 173) | 13.9 |  | 22.3 |  | 36.2 | 39.0 | 34.5 | 42.4 | 36.5 | 44.5 | 52.9 | top |  |
| 27 | Ironfoe (11684) | 0.0 | 26.9 | 25.4 |  | 52.3 | 52.3 | 52.3 | 52.3 | 52.3 | 52.3 | 52.3 | top, guide |  |
| 29 | Fist of Stone (17733) | 18.9 |  | 32.6 |  | 51.5 | 50.0 | 51.0 | 48.5 | 51.3 | 50.1 | 44.5 | top, unvalued: unmodelled chance on hit |  |
| 51 | Fist of the Damned (10804) | 3.5 |  | 32.4 |  | 35.9 | 37.0 | 35.2 | 38.4 | 36.5 | 41.0 | 44.8 | unvalued: unmodelled chance on hit |  |
| 63 | Masterwork Stormhammer (12794) | 0.0 | 3.9 | 37.2 |  | 41.1 | 41.1 | 41.1 | 41.1 | 41.1 | 41.1 | 41.1 | guide |  |
| 70 | Hurd Smasher (13198) | 0.0 |  | 38.6 |  | 38.6 | 38.6 | 38.6 | 38.6 | 38.6 | 38.6 | 38.6 | unvalued: unmodelled chance on hit |  |
| 74 | Fist of Stone (17943) | 5.3 |  | 32.3 |  | 37.6 | 37.5 | 37.5 | 36.5 | 36.3 | 36.9 | 36.1 | unvalued: unmodelled chance on hit |  |
| 128 | Keris of Zul'Serak (12582) | 0.0 | 1.8 | 20.9 |  | 22.6 | 22.6 | 22.6 | 22.6 | 22.6 | 22.6 | 22.6 | guide |  |
| 132 | Demonfork (12621) | 0.0 |  | 22.0 |  | 22.0 | 22.0 | 22.0 | 22.0 | 22.0 | 22.0 | 22.0 | unvalued: unmodelled chance on hit |  |
| 144 | Julie's Dagger (6660) | 0.0 |  | 17.4 |  | 17.4 | 17.4 | 17.4 | 17.4 | 17.4 | 17.4 | 17.4 | unvalued: unmodelled chance on hit |  |
| 146 | Serenity (12781) | 0.0 |  | 16.4 |  | 16.4 | 16.4 | 16.4 | 16.4 | 16.4 | 16.4 | 16.4 | unvalued: unmodelled chance on hit |  |
| 151 | Enchanted Azsharite Felbane Dagger (10697) | 2.1 |  | 13.2 |  | 15.2 | 15.2 | 15.1 | 15.2 | 15.2 | 15.2 | 15.2 | unvalued: unmodelled use |  |

## offhand (71 of 2045 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Immovable Object (19321) | 331.6 |  |  |  | 331.6 | 323.7 | 325.9 | 264.7 | 261.4 | 329.9 | 280.1 | top, top shield, current |  |
| 2 | Draconian Deflector (12602) | 317.3 |  |  |  | 317.3 | 316.4 | 307.8 | 267.4 | 253.5 | 328.7 | 304.4 | top, top shield |  |
| 3 | Skullflame Shield (1168) | 309.9 | 3.7 |  |  | 313.5 | 308.1 | 305.4 | 247.2 | 243.2 | 297.4 | 253.6 | top, top shield, guide |  |
| 4 | Sacred Protector (16998) | 313.3 |  |  |  | 313.3 | 306.4 | 305.1 | 248.7 | 245.2 | 297.8 | 251.2 | top, top shield |  |
| 5 | Observer's Shield (18485) | 306.2 |  |  |  | 306.2 | 313.1 | 288.4 | 244.1 | 234.2 | 289.1 | 248.4 | top, top shield |  |
| 6 | Masterwork Shield of Blocking (10271, suffix 1678) | 280.8 |  |  |  | 280.8 | 268.9 | 259.1 | 195.9 | 189.5 | 295.4 | 312.1 | top, top shield |  |
| 6 | Masterwork Shield of the Defender (10271, suffix 990423) | 293.9 |  |  |  | 293.9 | 289.9 | 286.4 | 239.9 | 232.7 | 291.0 | 256.1 | top |  |
| 7 | Hyperion Shield of Blocking (10367, suffix 1677) | 280.8 |  |  |  | 280.8 | 268.9 | 259.1 | 195.9 | 189.5 | 295.4 | 312.1 | top, top shield |  |
| 7 | Hyperion Shield of the Defender (10367, suffix 990423) | 293.9 |  |  |  | 293.9 | 289.9 | 286.4 | 239.9 | 232.7 | 291.0 | 256.1 | top |  |
| 8 | Exalted Shield of Blocking (14982, suffix 1678) | 280.8 |  |  |  | 280.8 | 268.9 | 259.1 | 195.9 | 189.5 | 295.4 | 312.1 | top, top shield |  |
| 8 | Exalted Shield of the Defender (14982, suffix 990423) | 293.9 |  |  |  | 293.9 | 289.9 | 286.4 | 239.9 | 232.7 | 291.0 | 256.1 | top |  |
| 9 | Darrowshire Strongguard (14002) | 311.9 |  |  |  | 311.9 | 308.7 | 304.1 | 255.2 | 246.3 | 311.4 | 276.0 | top, top shield |  |
| 10 | Mercurial Guard of Blocking (10158, suffix 1677) | 276.9 |  |  |  | 276.9 | 265.1 | 255.2 | 192.8 | 186.4 | 291.4 | 308.7 | top, top shield |  |
| 11 | Antique Bulwark (281637) | 302.9 |  |  |  | 302.9 | 301.1 | 294.1 | 253.2 | 242.1 | 308.6 | 280.5 | top, top shield |  |
| 12 | Rattlecage Buckler (14528) | 307.9 |  |  |  | 307.9 | 302.2 | 298.8 | 243.2 | 240.6 | 292.7 | 248.6 | top, top shield |  |
| 13 | Bloodfur Bulwark (280063) | 299.9 |  |  |  | 299.9 | 289.9 | 286.4 | 225.3 | 221.2 | 307.5 | 290.9 | top, top shield |  |
| 14 | Draconian Aegis of the Legion (22336) | 306.1 |  |  |  | 306.1 | 299.8 | 299.6 | 243.3 | 239.0 | 292.1 | 248.4 | top, top shield |  |
| 15 | Barrier Shield (18499) | 291.4 |  |  |  | 291.4 | 281.6 | 278.9 | 218.6 | 213.6 | 305.1 | 291.9 | top, top shield |  |
| 16 | Burrow Barricade (274418) | 303.6 |  |  |  | 303.6 | 296.9 | 296.6 | 240.8 | 236.9 | 287.0 | 241.2 | top, top shield |  |
| 17 | Avalanchion's Stony Hide (18673) | 303.4 |  |  |  | 303.4 | 296.3 | 297.4 | 241.7 | 238.7 | 295.5 | 249.4 | top, top shield |  |
| 18 | Argent Defender (13243) | 302.7 |  |  |  | 302.7 | 296.1 | 296.1 | 240.1 | 235.8 | 287.9 | 243.1 | top, top shield |  |
| 19 | Husk of Nerub'enkan (13529) | 302.4 |  |  |  | 302.4 | 297.9 | 295.6 | 242.8 | 237.2 | 294.3 | 252.9 | top, top shield |  |
| 20 | Intricately Runed Shield (18696) | 300.5 |  |  |  | 300.5 | 293.4 | 295.5 | 239.9 | 236.6 | 300.2 | 256.4 | top, top shield |  |
| 21 | Raptorscale Bulwark (280014) | 298.1 |  |  |  | 298.1 | 293.9 | 289.1 | 243.8 | 235.0 | 297.4 | 265.9 | top, top shield |  |
| 22 | Milli's Shield (18535) | 297.0 |  |  |  | 297.0 | 290.6 | 290.4 | 235.5 | 230.8 | 281.8 | 238.9 | top |  |
| 23 | Dreadguard's Protector (18756) | 296.9 |  |  |  | 296.9 | 290.4 | 290.2 | 235.9 | 230.9 | 283.6 | 241.8 | top |  |
| 24 | Plague Defiled Buckler (276456) | 294.8 |  |  |  | 294.8 | 289.2 | 288.7 | 234.2 | 230.4 | 282.1 | 238.8 | top |  |
| 25 | Triumphant Shield of the Defender (15687, suffix 990423) | 293.9 |  |  |  | 293.9 | 289.9 | 286.4 | 239.9 | 232.7 | 291.0 | 256.1 | top |  |
| 25 | Triumphant Shield of the Monkey (15687, suffix 614) | 292.2 |  |  |  | 292.2 | 288.0 | 285.2 | 240.9 | 230.7 | 287.6 | 254.0 | top |  |
| 26 | Crest of Supremacy (10835) | 287.8 |  |  |  | 287.8 | 285.8 | 278.9 | 241.2 | 229.2 | 291.9 | 266.9 | top |  |
| 34 | Demon Guard of Blocking (10366, suffix 1675) | 269.7 |  |  |  | 269.7 | 259.5 | 252.1 | 193.8 | 187.8 | 277.8 | 282.2 | top, top shield |  |
| 39 | Heroic Guard of Blocking (15887, suffix 1676) | 266.0 |  |  |  | 266.0 | 255.8 | 248.5 | 190.9 | 185.0 | 274.6 | 279.5 | top |  |
| 45 | Engraved Wall of Blocking (10363, suffix 1674) | 258.4 |  |  |  | 258.4 | 248.3 | 240.9 | 184.8 | 179.0 | 266.6 | 272.7 | top |  |
| 46 | Glorious Shield of Blocking (14973, suffix 1674) | 258.4 |  |  |  | 258.4 | 248.3 | 240.9 | 184.8 | 179.0 | 266.6 | 272.7 | top |  |
| 48 | Emerald Shield of Blocking (10365, suffix 1674) | 254.6 |  |  |  | 254.6 | 244.7 | 237.2 | 181.8 | 176.1 | 262.8 | 269.4 | top |  |
| 50 | Ornate Shield of Blocking (10362, suffix 1674) | 250.7 |  |  |  | 250.7 | 240.9 | 233.3 | 178.7 | 173.0 | 258.8 | 265.9 | top |  |
| 51 | Templar Shield of Blocking (10364, suffix 1674) | 250.7 |  |  |  | 250.7 | 240.9 | 233.3 | 178.7 | 173.0 | 258.8 | 265.9 | top |  |
| 54 | Lofty Shield of Blocking (14930, suffix 1672) | 246.7 |  |  |  | 246.7 | 237.0 | 229.4 | 175.4 | 169.8 | 254.6 | 262.2 | top |  |
| 88 | High Councillor's Scepter of Shadow Protection (15941, suffix 990319) | 28.1 |  |  |  | 28.1 | 28.8 | 25.7 | 21.1 | 24.6 | 24.6 | 17.7 | top held |  |
| 88 | High Councillor's Scepter of Stamina (15941, suffix 333) | 27.8 |  |  |  | 27.8 | 27.0 | 26.8 | 22.9 | 24.6 | 25.0 | 17.7 | top held |  |
| 88 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 28.1 |  |  |  | 28.1 | 29.6 | 26.6 | 31.8 | 26.7 | 34.4 | 37.9 | top held |  |
| 89 | Master's Rod of Shadow Protection (15942, suffix 990319) | 28.1 |  |  |  | 28.1 | 28.8 | 25.7 | 21.1 | 24.6 | 24.6 | 17.7 | top held |  |
| 89 | Master's Rod of Stamina (15942, suffix 333) | 27.8 |  |  |  | 27.8 | 27.0 | 26.8 | 22.9 | 24.6 | 25.0 | 17.7 | top held |  |
| 89 | Master's Rod of the Monkey (15942, suffix 614) | 28.1 |  |  |  | 28.1 | 29.6 | 26.6 | 31.8 | 26.7 | 34.4 | 37.9 | top held |  |
| 90 | Eternal Rod of Shadow Protection (15989, suffix 990319) | 28.1 |  |  |  | 28.1 | 28.8 | 25.7 | 21.1 | 24.6 | 24.6 | 17.7 | top held |  |
| 90 | Eternal Rod of Stamina (15989, suffix 333) | 27.8 |  |  |  | 27.8 | 27.0 | 26.8 | 22.9 | 24.6 | 25.0 | 17.7 | top held |  |
| 90 | Eternal Rod of the Monkey (15989, suffix 614) | 28.1 |  |  |  | 28.1 | 29.6 | 26.6 | 31.8 | 26.7 | 34.4 | 37.9 | top held |  |
| 91 | Elegant Scepter of Agility (15940, suffix 267) | 12.2 |  |  |  | 12.2 | 15.1 | 11.2 | 22.0 | 13.3 | 23.4 | 35.1 | top held |  |
| 91 | Elegant Scepter of Stamina (15940, suffix 287) | 26.0 |  |  |  | 26.0 | 25.4 | 25.1 | 21.4 | 23.1 | 23.4 | 16.6 | top held |  |
| 91 | Elegant Scepter of the Monkey (15940, suffix 611) | 25.5 |  |  |  | 25.5 | 26.9 | 24.1 | 28.9 | 24.2 | 31.2 | 34.5 | top held |  |
| 92 | Bonecaster's Star of Agility (15986, suffix 267) | 12.2 |  |  |  | 12.2 | 15.1 | 11.2 | 22.0 | 13.3 | 23.4 | 35.1 | top held |  |
| 92 | Bonecaster's Star of Stamina (15986, suffix 287) | 26.0 |  |  |  | 26.0 | 25.4 | 25.1 | 21.4 | 23.1 | 23.4 | 16.6 | top held |  |
| 92 | Bonecaster's Star of the Monkey (15986, suffix 611) | 25.5 |  |  |  | 25.5 | 26.9 | 24.1 | 28.9 | 24.2 | 31.2 | 34.5 | top held |  |
| 93 | Astral Orb of Agility (15987, suffix 267) | 12.2 |  |  |  | 12.2 | 15.1 | 11.2 | 22.0 | 13.3 | 23.4 | 35.1 | top held |  |
| 93 | Astral Orb of Stamina (15987, suffix 287) | 26.0 |  |  |  | 26.0 | 25.4 | 25.1 | 21.4 | 23.1 | 23.4 | 16.6 | top held |  |
| 93 | Astral Orb of the Monkey (15987, suffix 611) | 25.5 |  |  |  | 25.5 | 26.9 | 24.1 | 28.9 | 24.2 | 31.2 | 34.5 | top held |  |
| 94 | Resplendent Orb of Agility (15988, suffix 267) | 12.2 |  |  |  | 12.2 | 15.1 | 11.2 | 22.0 | 13.3 | 23.4 | 35.1 | top held |  |
| 94 | Resplendent Orb of the Monkey (15988, suffix 611) | 25.5 |  |  |  | 25.5 | 26.9 | 24.1 | 28.9 | 24.2 | 31.2 | 34.5 | top held |  |
| 95 | Tome of the Darkspear Prophecy (272087) | 34.7 |  |  |  | 34.7 | 34.0 | 32.8 | 28.8 | 31.2 | 31.8 | 24.1 | top held |  |
| 96 | Tome of Knowledge (13385) | 25.4 |  |  |  | 25.4 | 26.4 | 23.1 | 27.4 | 24.1 | 30.1 | 32.9 | top held |  |
| 98 | Councillor's Scepter of Agility (15939, suffix 212) | 11.4 |  |  |  | 11.4 | 14.0 | 10.4 | 20.5 | 12.4 | 21.9 | 32.8 | top held |  |
| 100 | Arachnidian Branch of Agility (15985, suffix 212) | 11.4 |  |  |  | 11.4 | 14.0 | 10.4 | 20.5 | 12.4 | 21.9 | 32.8 | top held |  |
| 101 | Skull of Burning Shadows (13524) | 17.9 |  |  |  | 17.9 | 32.3 | 6.7 | 14.1 | 10.2 | 13.6 | 13.6 | top held |  |
| 102 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 22.9 |  |  |  | 22.9 | 24.2 | 21.8 | 26.1 | 21.9 | 28.1 | 31.0 | top held |  |
| 104 | Brightly Glowing Stone (18523) | 28.2 |  |  |  | 28.2 | 27.7 | 27.3 | 23.6 | 25.6 | 25.8 | 19.4 | top held |  |
| 105 | Tome of the Darkspear Prophecy (272088) | 28.1 |  |  |  | 28.1 | 27.6 | 26.5 | 23.2 | 25.2 | 25.7 | 19.4 | top held |  |
| 110 | Faintly Glowing Orb (279912) | 26.1 |  |  |  | 26.1 | 23.9 | 25.4 | 22.4 | 26.6 | 24.6 | 17.8 | top held |  |
| 111 | Lei of the Lifegiver (19312) | 24.7 |  |  |  | 24.7 | 21.0 | 22.8 | 21.1 | 26.5 | 24.6 | 17.4 | top held |  |
| 120 | Furbolg Medicine Pouch (16768) | 17.4 |  |  |  | 17.4 | 16.9 | 16.8 | 14.2 | 15.4 | 15.6 | 11.1 | unvalued: unmodelled use |  |
| 147 | Testament of Hope (13315) | 2.2 |  |  |  | 2.2 | 1.3 | 2.4 | 2.5 | 4.2 | 2.8 | 2.1 | unvalued: unmodelled use |  |
| 154 | Lapidis Tankard of Tidesippe (4696) | -10.8 |  |  |  | -10.8 | -16.9 | -9.8 | -19.8 | -5.9 | -20.4 | -33.9 | unvalued: unmodelled use |  |

## ranged (6 of 6 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 6.2 |  |  | 6.2 | 6.2 | 6.2 | 6.2 | 6.2 | 6.2 | 6.2 | top, current |  |
| 2 | Totem of the Maelstrom (272432) | 0.0 | 3.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | top |  |
| 3 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

