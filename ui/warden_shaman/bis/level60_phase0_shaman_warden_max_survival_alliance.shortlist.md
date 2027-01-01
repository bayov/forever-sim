# Shortlist: shaman_warden_max_survival

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `5bffc1ca968e94ac64c2`, in 5m7s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 313.0 (below 440 Defense), miss+dodge+parry+block 60.4% (below uncrushable).

Final set: hit 8.0% (at 8% hit), Defense 313.0 (below 440 Defense), miss+dodge+parry+block 58.5% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 16.9508, Parry 7.7441, Dodge 7.0424, Crit 5.4779, Defense 1.8566, Stamina 1.6625
- below 8% hit: Expertise 27.9026, Hit 24.0896, Dodge 11.2969, Parry 10.8125, Crit 3.9226, Defense 2.1850
- above 8% hit: Expertise 16.9508, Parry 7.7441, Dodge 7.0424, Crit 5.4779, Defense 1.8566, Stamina 1.6625
- below 440 Defense: Expertise 21.6632, Parry 15.0796, Dodge 12.8094, Crit 5.8724, Block -4.6638, Defense 2.4404
- above 440 Defense: Parry 14.0658, Dodge 13.2164, Expertise 8.7553, Crit 6.4170, Block -6.3011, Stamina 1.5354
- below uncrushable: Parry 24.9041, Dodge 24.8880, Block 12.8253, Expertise 12.0626, Crit 4.4200, Defense 4.2968
- above uncrushable: Parry 45.3979, Dodge 45.2332, Block 26.2404, Expertise 16.6153, Defense 6.5815, Crit 6.1005

## head (52 of 1898 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Helm of Narv (2245) | 110.0 |  |  |  | 110.0 | 106.7 | 110.0 | 110.6 | 99.0 | 123.2 | 120.7 | top, current |  |
| 2 | Shapeshifter's Helm (270117) | 66.8 |  |  |  | 66.8 | 69.7 | 66.8 | 73.5 | 61.4 | 98.2 | 122.7 | top |  |
| 3 | Beaststalker's Cap (16677) | 91.2 |  |  | 3.5 | 94.7 | 94.5 | 94.7 | 95.7 | 85.8 | 110.2 | 114.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Dinofrill Casque (280019) | 98.0 |  |  |  | 98.0 | 94.0 | 98.0 | 98.0 | 88.9 | 109.1 | 110.8 | top, guide |  |
| 5 | Backwood Helm (18421) | 84.0 |  |  |  | 84.0 | 82.7 | 84.0 | 84.8 | 76.5 | 97.8 | 104.8 | top, guide |  |
| 6 | Black Dragonscale Helm (252605) | 73.8 |  |  |  | 73.8 | 77.2 | 73.8 | 73.8 | 68.7 | 88.8 | 103.1 | top |  |
| 7 | Mask of the Unforgiven (13404) | 55.5 |  |  |  | 55.5 | 102.5 | 55.5 | 57.9 | 47.5 | 68.3 | 76.5 | top |  |
| 8 | Warbear Helm (252485) | 90.2 |  |  |  | 90.2 | 86.7 | 90.2 | 93.0 | 83.7 | 101.8 | 98.3 | top |  |
| 9 | Savage Gladiator Helm (11729) | 90.5 |  |  | 2.0 | 92.5 | 89.7 | 92.5 | 92.0 | 82.2 | 101.2 | 96.6 | top, guide |  |
| 10 | Triumphant Skullcap of Shadow Protection (15684, suffix 990562) | 78.3 |  |  |  | 78.3 | 85.3 | 78.3 | 73.8 | 68.2 | 81.7 | 65.5 | top |  |
| 10 | Triumphant Skullcap of Stamina (15684, suffix 346) | 84.5 |  |  |  | 84.5 | 81.0 | 84.5 | 81.5 | 71.3 | 83.1 | 67.0 | top |  |
| 10 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 82.8 |  |  |  | 82.8 | 80.9 | 82.8 | 82.9 | 74.5 | 96.6 | 100.7 | top |  |
| 11 | Masterwork Circlet of Agility (10272, suffix 370) | 57.7 |  |  |  | 57.7 | 58.2 | 57.7 | 58.3 | 53.8 | 78.5 | 97.8 | top |  |
| 11 | Masterwork Circlet of Shadow Protection (10272, suffix 990562) | 77.8 |  |  |  | 77.8 | 84.8 | 77.8 | 73.4 | 67.9 | 81.2 | 65.2 | top |  |
| 11 | Masterwork Circlet of Stamina (10272, suffix 345) | 82.3 |  |  |  | 82.3 | 78.9 | 82.3 | 79.3 | 69.5 | 81.0 | 65.3 | top |  |
| 11 | Masterwork Circlet of the Monkey (10272, suffix 635) | 79.8 |  |  |  | 79.8 | 78.0 | 79.8 | 79.8 | 71.7 | 92.8 | 96.5 | top |  |
| 12 | Bone Ring Helm (14539) | 82.8 |  |  |  | 82.8 | 81.5 | 82.8 | 86.0 | 73.4 | 96.6 | 95.8 | top |  |
| 13 | Mercurial Circlet of Shadow Protection (10160, suffix 990572) | 75.1 |  |  |  | 75.1 | 81.7 | 75.1 | 70.7 | 65.3 | 78.2 | 62.9 | top |  |
| 13 | Mercurial Circlet of Stamina (10160, suffix 345) | 81.8 |  |  |  | 81.8 | 78.4 | 81.8 | 78.9 | 69.0 | 80.5 | 64.9 | top |  |
| 13 | Mercurial Circlet of the Monkey (10160, suffix 635) | 79.2 |  |  |  | 79.2 | 77.5 | 79.2 | 79.3 | 71.2 | 92.3 | 96.1 | top |  |
| 14 | Magnificent Helmet of Shadow Protection (15670, suffix 990572) | 74.6 |  |  |  | 74.6 | 81.2 | 74.6 | 70.2 | 65.0 | 77.7 | 62.4 | top |  |
| 14 | Magnificent Helmet of Stamina (15670, suffix 345) | 81.2 |  |  |  | 81.2 | 77.9 | 81.2 | 78.5 | 68.7 | 80.0 | 64.5 | top |  |
| 14 | Magnificent Helmet of the Monkey (15670, suffix 635) | 78.8 |  |  |  | 78.8 | 77.0 | 78.8 | 78.8 | 70.8 | 91.8 | 95.7 | top |  |
| 15 | Shadowcraft Cap (16707) | 69.0 |  |  | 3.5 | 72.4 | 70.8 | 72.4 | 76.6 | 68.3 | 89.5 | 95.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Fervent Helm of Arcane Resistance (18319, suffix 1320) | 69.5 |  |  |  | 69.5 | 68.9 | 69.5 | 71.6 | 63.1 | 83.7 | 94.5 | top |  |
| 17 | Impenetrable Helmet of Agility (15664, suffix 368) | 54.5 |  |  |  | 54.5 | 55.0 | 54.5 | 55.0 | 50.6 | 73.8 | 91.7 | top |  |
| 17 | Impenetrable Helmet of Stamina (15664, suffix 343) | 77.4 |  |  |  | 77.4 | 74.2 | 77.4 | 74.5 | 65.2 | 76.1 | 61.5 | top |  |
| 17 | Impenetrable Helmet of the Monkey (15664, suffix 632) | 75.8 |  |  |  | 75.8 | 74.1 | 75.8 | 75.7 | 68.0 | 88.1 | 91.5 | top |  |
| 18 | Face of The Five Thunders (227021) | 87.8 |  |  | 3.5 | 91.3 | 89.9 | 91.3 | 88.3 | 79.7 | 90.0 | 79.3 | top |  |
| 19 | Engraved Helm of Agility (10235, suffix 368) | 54.0 |  |  |  | 54.0 | 54.5 | 54.0 | 54.5 | 50.2 | 73.3 | 91.2 | top |  |
| 19 | Engraved Helm of Stamina (10235, suffix 343) | 76.8 |  |  |  | 76.8 | 73.8 | 76.8 | 74.0 | 64.8 | 75.6 | 61.0 | top |  |
| 19 | Engraved Helm of the Monkey (10235, suffix 632) | 75.2 |  |  |  | 75.2 | 73.6 | 75.2 | 75.2 | 67.6 | 87.6 | 91.0 | top |  |
| 20 | Helm of Fire (8348) | 45.4 | 23.6 |  |  | 68.9 | 68.3 | 68.9 | 71.2 | 66.9 | 82.1 | 90.7 | top |  |
| 21 | Crown of Tyranny (13359) | 90.6 |  |  |  | 90.6 | 85.8 | 90.6 | 86.8 | 78.8 | 87.0 | 74.5 | top |  |
| 22 | Felhide Cap (18325) | 63.4 |  |  |  | 63.4 | 66.0 | 63.4 | 65.8 | 61.1 | 81.4 | 89.8 | top |  |
| 23 | Ghostshroud (11925) | 67.3 |  |  |  | 67.3 | 68.2 | 67.3 | 70.1 | 64.8 | 83.8 | 89.8 | top |  |
| 24 | Warstrike Helmet (14814) | 82.6 |  |  |  | 82.6 | 80.5 | 82.6 | 81.4 | 72.4 | 89.4 | 84.3 | top |  |
| 25 | Coif of The Five Thunders (227002) | 82.3 |  |  | 3.5 | 85.8 | 89.0 | 85.8 | 81.8 | 74.2 | 84.8 | 74.5 | top |  |
| 27 | Tattered Leather Hood (18698) | 66.3 |  |  |  | 66.3 | 87.9 | 66.3 | 67.9 | 60.7 | 74.1 | 70.5 | top |  |
| 28 | Heavy Scorpid Helm (15080) | 77.1 |  |  |  | 77.1 | 75.0 | 77.1 | 76.5 | 68.3 | 86.2 | 85.2 | top |  |
| 30 | Carrion Scorpid Helm (18479) | 63.4 |  |  |  | 63.4 | 86.0 | 63.4 | 59.4 | 52.5 | 61.8 | 52.0 | top |  |
| 32 | Crown of The Five Thunders (227013) | 82.0 |  |  | 3.5 | 85.5 | 84.4 | 85.5 | 83.0 | 73.2 | 84.6 | 73.7 | top |  |
| 39 | Blue Dragonscale Helm (252604) | 54.7 |  |  |  | 54.7 | 81.2 | 54.7 | 49.1 | 44.0 | 53.0 | 47.8 | top |  |
| 42 | Defias Enforcer's Mask (287019) | 69.7 |  |  |  | 69.7 | 78.2 | 69.7 | 73.8 | 54.8 | 64.3 | 58.9 | unvalued: set not in the sim |  |
| 43 | Coif of Elements (16667) | 72.4 |  |  | 4.3 | 76.7 | 78.2 | 76.7 | 73.9 | 64.8 | 77.0 | 66.2 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Wildheart Cowl (16720) | 44.1 |  |  | 5.4 | 49.5 | 51.0 | 49.5 | 50.0 | 42.8 | 51.4 | 43.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Mask (16698) | 45.1 |  |  | 4.3 | 49.5 | 51.1 | 49.5 | 50.9 | 44.9 | 51.1 | 43.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Devout Crown (16693) | 40.2 |  |  | 4.3 | 44.5 | 46.4 | 44.5 | 46.1 | 40.1 | 46.5 | 39.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Magister's Crown (16686) | 37.6 |  |  | 4.3 | 41.9 | 44.8 | 41.9 | 42.2 | 38.8 | 42.6 | 37.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | The Postmaster's Band (13390) | 37.5 |  |  | 2.6 | 40.1 | 42.6 | 40.1 | 41.0 | 36.4 | 41.6 | 35.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 156 | Twilight Cultist Cowl (20408) | 8.2 |  |  |  | 8.2 | 8.2 | 8.2 | 7.0 | 6.1 | 7.8 | 6.8 | unvalued: set not in the sim |  |
| 157 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (48 of 604 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talisman of Evasion (13177) | 24.4 |  |  |  | 24.4 | 30.9 | 24.4 | 35.4 | 29.4 | 63.5 | 104.3 | top, guide |  |
| 2 | Evil Eye Pendant (18381) | 24.8 |  |  |  | 24.8 | 27.5 | 24.8 | 31.9 | 24.4 | 54.0 | 82.8 | top, guide |  |
| 3 | Verek's Collar (11755) | 25.8 |  |  |  | 25.8 | 30.2 | 25.8 | 33.9 | 29.7 | 51.3 | 75.8 | top, guide |  |
| 4 | Medallion of Grand Marshal Morris (13091) | 30.2 |  |  |  | 30.2 | 32.8 | 30.2 | 36.5 | 24.7 | 54.8 | 74.8 | top |  |
| 5 | Prismatic Pendant of Eluding (12048, suffix 1772) | 14.1 |  |  |  | 14.1 | 18.6 | 14.1 | 21.7 | 22.0 | 39.2 | 67.2 | top |  |
| 5 | Prismatic Pendant of the Defender (12048, suffix 990423) | 29.4 |  |  |  | 29.4 | 29.5 | 29.4 | 32.5 | 25.9 | 39.4 | 43.8 | top |  |
| 5 | Prismatic Pendant of the Monkey (12048, suffix 613) | 26.1 |  |  |  | 26.1 | 25.2 | 26.1 | 29.0 | 26.6 | 34.5 | 38.6 | top |  |
| 6 | Jungle Necklace of Eluding (12046, suffix 1769) | 13.3 |  |  |  | 13.3 | 17.8 | 13.3 | 20.7 | 21.1 | 37.6 | 64.8 | top |  |
| 6 | Jungle Necklace of the Defender (12046, suffix 990424) | 27.7 |  |  |  | 27.7 | 27.9 | 27.7 | 30.8 | 24.4 | 37.7 | 42.5 | top |  |
| 7 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 12.6 |  |  |  | 12.6 | 17.0 | 12.6 | 19.8 | 20.1 | 36.0 | 62.4 | top |  |
| 8 | Swamp Pendant of Eluding (12045, suffix 1766) | 12.6 |  |  |  | 12.6 | 17.0 | 12.6 | 19.8 | 20.1 | 36.0 | 62.4 | top |  |
| 8 | Swamp Pendant of the Defender (12045, suffix 990244) | 25.7 |  |  |  | 25.7 | 26.1 | 25.7 | 28.8 | 22.6 | 35.7 | 40.9 | top |  |
| 9 | Amulet of the Darkmoon (19491) | 34.0 |  |  |  | 34.0 | 33.5 | 34.0 | 38.9 | 36.5 | 50.0 | 62.3 | top, current |  |
| 10 | Arctic Pendant of Eluding (12044, suffix 1763) | 11.8 |  |  |  | 11.8 | 16.2 | 11.8 | 18.8 | 19.1 | 34.5 | 59.9 | top |  |
| 11 | Horn of Ve'han (275736) | 25.9 |  |  |  | 25.9 | 57.8 | 25.9 | 29.6 | 22.4 | 38.4 | 45.8 | top |  |
| 12 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 10.9 |  |  |  | 10.9 | 15.3 | 10.9 | 17.8 | 18.1 | 32.9 | 57.5 | top |  |
| 12 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 25.7 |  |  |  | 25.7 | 26.1 | 25.7 | 28.8 | 22.6 | 35.7 | 40.9 | top |  |
| 13 | Vermilion Necklace of Eluding (12027, suffix 1760) | 10.9 |  |  |  | 10.9 | 15.3 | 10.9 | 17.8 | 18.1 | 32.9 | 57.5 | top |  |
| 13 | Vermilion Necklace of the Defender (12027, suffix 990424) | 27.7 |  |  |  | 27.7 | 27.9 | 27.7 | 30.8 | 24.4 | 37.7 | 42.5 | top |  |
| 13 | Vermilion Necklace of the Monkey (12027, suffix 611) | 24.4 |  |  |  | 24.4 | 23.7 | 24.4 | 27.2 | 25.1 | 32.8 | 37.4 | top |  |
| 14 | Obsidian Pendant of Eluding (12035, suffix 1760) | 10.9 |  |  |  | 10.9 | 15.3 | 10.9 | 17.8 | 18.1 | 32.9 | 57.5 | top |  |
| 14 | Obsidian Pendant of the Defender (12035, suffix 990244) | 25.7 |  |  |  | 25.7 | 26.1 | 25.7 | 28.8 | 22.6 | 35.7 | 40.9 | top |  |
| 15 | Granite Necklace of Eluding (12036, suffix 1760) | 10.9 |  |  |  | 10.9 | 15.3 | 10.9 | 17.8 | 18.1 | 32.9 | 57.5 | top |  |
| 15 | Granite Necklace of the Defender (12036, suffix 990424) | 27.7 |  |  |  | 27.7 | 27.9 | 27.7 | 30.8 | 24.4 | 37.7 | 42.5 | top |  |
| 15 | Granite Necklace of the Monkey (12036, suffix 611) | 24.4 |  |  |  | 24.4 | 23.7 | 24.4 | 27.2 | 25.1 | 32.8 | 37.4 | top |  |
| 16 | Vanadium Talisman of Eluding (12024, suffix 1757) | 10.2 |  |  |  | 10.2 | 14.6 | 10.2 | 16.8 | 17.1 | 31.3 | 55.0 | top |  |
| 17 | Selenium Chain of Eluding (12025, suffix 1757) | 10.2 |  |  |  | 10.2 | 14.6 | 10.2 | 16.8 | 17.1 | 31.3 | 55.0 | top |  |
| 17 | Selenium Chain of the Defender (12025, suffix 990245) | 24.1 |  |  |  | 24.1 | 24.5 | 24.1 | 27.0 | 21.0 | 34.0 | 39.5 | top |  |
| 18 | Marble Necklace of Eluding (12034, suffix 1757) | 10.2 |  |  |  | 10.2 | 14.6 | 10.2 | 16.8 | 17.1 | 31.3 | 55.0 | top |  |
| 18 | Marble Necklace of the Defender (12034, suffix 990245) | 24.1 |  |  |  | 24.1 | 24.5 | 24.1 | 27.0 | 21.0 | 34.0 | 39.5 | top |  |
| 19 | Sentinel's Medallion (19538) | 28.4 |  |  |  | 28.4 | 27.8 | 28.4 | 32.2 | 30.0 | 40.8 | 49.6 | top |  |
| 20 | Mark of Captivity (287024) | 29.2 |  |  |  | 29.2 | 29.6 | 29.2 | 33.1 | 25.6 | 41.6 | 48.7 | top |  |
| 21 | Star of Mystaria (12103) | 13.6 |  |  |  | 13.6 | 45.1 | 13.6 | 14.9 | 12.5 | 14.7 | 11.3 | top |  |
| 22 | Everstaring Abomination Eye (284097) | 21.7 |  |  |  | 21.7 | 44.5 | 21.7 | 23.1 | 19.7 | 22.6 | 16.9 | top |  |
| 23 | Nacreous Shell Necklace (22403) | 16.8 |  |  |  | 16.8 | 41.3 | 16.8 | 17.4 | 15.9 | 17.2 | 14.4 | top |  |
| 24 | Artifact Seeker's Pendant (277202) | 31.8 |  |  |  | 31.8 | 30.4 | 31.8 | 34.7 | 31.6 | 39.0 | 40.2 | top |  |
| 25 | Sentinel's Medallion (19539) | 22.7 |  |  |  | 22.7 | 22.2 | 22.7 | 25.8 | 24.0 | 32.6 | 39.6 | top |  |
| 27 | Beads of Ogre Might (22150) | 14.3 |  |  |  | 14.3 | 37.5 | 14.3 | 15.0 | 13.4 | 14.4 | 11.7 | top |  |
| 28 | Sentimental Locket (276740) | 6.8 |  |  |  | 6.8 | 35.2 | 6.8 | 6.5 | 7.6 | 9.3 | 7.5 | top |  |
| 29 | Pendant of Celerity (22340) | 7.8 |  |  |  | 7.8 | 32.2 | 7.8 | 9.9 | 9.8 | 16.0 | 24.4 | top |  |
| 30 | Seal of the Expedition (271917) | 27.6 |  |  |  | 27.6 | 27.3 | 27.6 | 29.1 | 25.9 | 28.3 | 22.4 | top |  |
| 31 | Abyssal War Beads (20695) | 27.1 |  |  |  | 27.1 | 25.4 | 27.1 | 28.4 | 25.3 | 27.4 | 21.5 | top |  |
| 32 | Stormpike Soldier's Pendant (19097) | 26.9 |  |  |  | 26.9 | 25.2 | 26.9 | 28.2 | 25.1 | 27.2 | 21.3 | top |  |
| 33 | Anastari Heirloom (18728) | 26.5 |  |  |  | 26.5 | 26.8 | 26.5 | 27.6 | 24.1 | 27.6 | 20.2 | top |  |
| 34 | Lady Maye's Pendant (14558) | 25.4 |  |  |  | 25.4 | 26.9 | 25.4 | 26.6 | 24.4 | 26.2 | 22.2 | top |  |
| 35 | Orb of the Darkmoon (19426) | 25.6 |  |  |  | 25.6 | 25.1 | 25.6 | 26.9 | 23.6 | 26.6 | 21.6 | top |  |
| 36 | Necklace of the Dawn (13811) | 24.9 |  |  |  | 24.9 | 23.3 | 24.9 | 26.1 | 23.1 | 25.2 | 19.3 | top |  |
| 55 | Lei of Lilies (1315) | 16.8 |  |  |  | 16.8 | 15.8 | 16.8 | 18.8 | 14.8 | 18.4 | 13.3 | unvalued: unmodelled use |  |

## shoulder (48 of 1610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Theramore Epaulets (271956) | 87.3 |  |  |  | 87.3 | 84.8 | 87.3 | 88.3 | 81.3 | 106.2 | 121.0 | top |  |
| 2 | Highlander's Chain Pauldrons (20055) | 90.9 |  |  | 5.5 | 96.3 | 96.8 | 96.3 | 96.5 | 87.7 | 111.3 | 116.1 | top, current |  |
| 3 | Theramore Pauldrons (271955) | 65.9 |  |  |  | 65.9 | 63.7 | 65.9 | 70.0 | 65.5 | 86.0 | 103.5 | top |  |
| 4 | Highlander's Leather Shoulders (20059) | 79.3 |  |  | 4.7 | 84.0 | 82.2 | 84.0 | 84.4 | 76.5 | 97.1 | 101.5 | top |  |
| 5 | Highlander's Mail Pauldrons (20056) | 85.8 |  |  | 4.5 | 90.2 | 90.2 | 90.2 | 89.4 | 79.3 | 98.3 | 93.5 | top |  |
| 6 | Stratholme Militia Shoulderguard (18742) | 68.5 |  |  |  | 68.5 | 68.7 | 68.5 | 69.0 | 62.7 | 84.9 | 95.7 | top |  |
| 7 | Spaulders of The Five Thunders (227019) | 80.7 |  |  | 3.5 | 84.1 | 95.0 | 84.1 | 84.8 | 65.0 | 78.1 | 73.7 | top |  |
| 8 | Pauldrons of The Five Thunders (227003) | 65.1 |  |  | 3.5 | 68.5 | 93.0 | 68.5 | 64.2 | 57.5 | 67.1 | 58.1 | top |  |
| 9 | Bone Golem Shoulders (18686) | 68.8 |  |  |  | 68.8 | 69.6 | 68.8 | 68.7 | 62.3 | 82.9 | 91.0 | top, guide |  |
| 10 | Highlander's Lizardhide Shoulders (20060) | 77.8 |  |  | 4.5 | 82.3 | 81.9 | 82.3 | 81.8 | 74.0 | 91.0 | 90.2 | top |  |
| 11 | Savage Gladiator Shoulders (277117) | 62.5 |  |  | 2.0 | 64.5 | 86.5 | 64.5 | 61.2 | 53.9 | 63.4 | 53.0 | top |  |
| 12 | Beaststalker's Mantle (16679) | 73.5 |  |  | 3.5 | 77.0 | 76.1 | 77.0 | 76.4 | 67.7 | 85.3 | 83.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Spaulders of Containment (287022) | 74.8 |  |  |  | 74.8 | 83.8 | 74.8 | 76.5 | 56.9 | 68.9 | 63.8 | top |  |
| 14 | Wyrmtongue Shoulders (13358) | 51.9 |  |  |  | 51.9 | 51.4 | 51.9 | 54.9 | 50.5 | 69.8 | 83.2 | top |  |
| 15 | Demondash Spaulders (18320) | 70.2 |  |  |  | 70.2 | 68.7 | 70.2 | 69.5 | 62.4 | 80.3 | 82.5 | top |  |
| 16 | Shadowcraft Spaulders (16708) | 48.8 |  |  | 3.5 | 52.2 | 56.6 | 52.2 | 55.0 | 51.0 | 69.4 | 82.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Golem Fitted Pauldrons (22212) | 72.7 |  |  |  | 72.7 | 71.7 | 72.7 | 72.2 | 64.7 | 82.0 | 82.2 | top |  |
| 18 | Stormshroud Shoulders (15058) | 48.9 |  |  | 0.1 | 49.0 | 50.3 | 49.0 | 53.8 | 50.4 | 65.2 | 80.4 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 19 | Masterwork Pauldrons of Agility (10274, suffix 363) | 49.5 |  |  |  | 49.5 | 49.8 | 49.5 | 49.0 | 44.9 | 64.7 | 78.5 | top |  |
| 19 | Masterwork Pauldrons of Shadow Protection (10274, suffix 990365) | 64.0 |  |  |  | 64.0 | 69.0 | 64.0 | 59.8 | 55.0 | 66.1 | 53.5 | top |  |
| 19 | Masterwork Pauldrons of Stamina (10274, suffix 338) | 67.9 |  |  |  | 67.9 | 65.3 | 67.9 | 64.8 | 56.6 | 66.5 | 54.1 | top |  |
| 19 | Masterwork Pauldrons of the Monkey (10274, suffix 622) | 66.5 |  |  |  | 66.5 | 65.0 | 66.5 | 65.5 | 58.6 | 75.5 | 76.9 | top |  |
| 20 | Triumphant Shoulder Pads of Agility (15686, suffix 363) | 49.5 |  |  |  | 49.5 | 49.8 | 49.5 | 49.0 | 44.9 | 64.7 | 78.5 | top |  |
| 20 | Triumphant Shoulder Pads of Shadow Protection (15686, suffix 990365) | 64.0 |  |  |  | 64.0 | 69.0 | 64.0 | 59.8 | 55.0 | 66.1 | 53.5 | top |  |
| 20 | Triumphant Shoulder Pads of Stamina (15686, suffix 338) | 67.9 |  |  |  | 67.9 | 65.3 | 67.9 | 64.8 | 56.6 | 66.5 | 54.1 | top |  |
| 20 | Triumphant Shoulder Pads of the Monkey (15686, suffix 622) | 66.5 |  |  |  | 66.5 | 65.0 | 66.5 | 65.5 | 58.6 | 75.5 | 76.9 | top |  |
| 21 | Mercurial Pauldrons of Agility (10163, suffix 363) | 49.0 |  |  |  | 49.0 | 49.2 | 49.0 | 48.6 | 44.5 | 64.2 | 78.0 | top |  |
| 21 | Mercurial Pauldrons of Stamina (10163, suffix 338) | 67.4 |  |  |  | 67.4 | 64.8 | 67.4 | 64.3 | 56.2 | 66.0 | 53.6 | top |  |
| 21 | Mercurial Pauldrons of the Monkey (10163, suffix 622) | 66.0 |  |  |  | 66.0 | 64.5 | 66.0 | 65.0 | 58.2 | 75.0 | 76.5 | top |  |
| 22 | Spaulders of the Unseen (13116) | 46.8 |  |  |  | 46.8 | 47.0 | 46.8 | 49.5 | 45.9 | 64.0 | 77.8 | top |  |
| 23 | Magnificent Shoulders of Agility (15677, suffix 363) | 48.4 |  |  |  | 48.4 | 48.8 | 48.4 | 48.1 | 44.1 | 63.8 | 77.6 | top |  |
| 23 | Magnificent Shoulders of the Monkey (15677, suffix 622) | 65.4 |  |  |  | 65.4 | 64.0 | 65.4 | 64.6 | 57.8 | 74.5 | 76.0 | top |  |
| 24 | Heavy Scorpid Shoulders (15081) | 65.4 |  |  |  | 65.4 | 64.0 | 65.4 | 64.6 | 57.8 | 74.5 | 76.0 | top |  |
| 25 | Theramore Shoulderguards (272957) | 73.2 |  |  |  | 73.2 | 75.3 | 73.2 | 69.0 | 61.5 | 72.1 | 62.2 | top |  |
| 26 | Diemetradon Scale Spaulders (279903) | 75.0 |  |  |  | 75.0 | 72.2 | 75.0 | 71.4 | 63.6 | 72.9 | 61.8 | top |  |
| 27 | Impenetrable Pauldrons of the Monkey (15666, suffix 620) | 62.9 |  |  |  | 62.9 | 61.5 | 62.9 | 62.0 | 55.6 | 72.0 | 74.0 | top |  |
| 29 | Pauldrons of Elements (16669) | 64.8 |  |  | 4.3 | 69.2 | 71.2 | 69.2 | 66.3 | 58.0 | 69.6 | 58.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Truestrike Shoulders (12927) | 36.1 |  |  |  | 36.1 | 70.9 | 36.1 | 34.6 | 30.5 | 35.4 | 29.3 | top |  |
| 32 | Naga Scale Spaulders (279829) | 52.4 |  |  |  | 52.4 | 69.9 | 52.4 | 49.5 | 42.9 | 51.4 | 42.0 | top |  |
| 34 | Hermit's Pauldron (275737) | 38.2 |  |  |  | 38.2 | 69.2 | 38.2 | 34.5 | 28.4 | 37.5 | 32.1 | top |  |
| 36 | Highlander's Epaulets (20061) | 62.5 |  |  | 4.5 | 67.0 | 67.2 | 67.0 | 66.2 | 58.4 | 67.5 | 56.2 | top |  |
| 37 | Mantle of The Five Thunders (227011) | 63.6 |  |  | 3.5 | 67.1 | 67.3 | 67.1 | 64.0 | 55.5 | 66.8 | 56.5 | top |  |
| 77 | Wildheart Spaulders (16718) | 39.1 |  |  | 5.4 | 44.5 | 46.0 | 44.5 | 44.0 | 39.0 | 45.1 | 39.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Dreadmist Mantle (16701) | 39.3 |  |  | 4.3 | 43.6 | 44.1 | 43.6 | 43.9 | 39.9 | 44.0 | 37.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Defias Enforcer's Shoulderpads (276741) | 42.5 |  |  |  | 42.5 | 40.0 | 42.5 | 41.7 | 37.4 | 41.4 | 35.1 | unvalued: set not in the sim |  |
| 113 | Magister's Mantle (16689) | 26.9 |  |  | 4.3 | 31.2 | 33.5 | 31.2 | 31.1 | 28.6 | 31.6 | 28.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Devout Mantle (16695) | 22.3 |  |  | 4.3 | 26.6 | 28.9 | 26.6 | 27.1 | 23.9 | 27.8 | 24.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Twilight Cultist Mantle (20406) | 7.5 |  |  |  | 7.5 | 7.5 | 7.5 | 6.5 | 5.6 | 7.2 | 6.2 | unvalued: set not in the sim |  |

## back (38 of 1445 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 40.0 |  |  |  | 40.0 | 43.8 | 40.0 | 48.9 | 46.8 | 71.5 | 102.2 | top, current |  |
| 2 | Redoubt Cloak (18495) | 43.8 |  |  |  | 43.8 | 44.4 | 43.8 | 48.2 | 37.1 | 60.9 | 70.2 | top, guide |  |
| 3 | Stalwart Cloak (272415) | 39.7 |  |  |  | 39.7 | 62.1 | 39.7 | 38.5 | 33.6 | 39.1 | 31.5 | top |  |
| 4 | Cloak of Warding (18413) | 37.2 |  |  |  | 37.2 | 38.5 | 37.2 | 36.1 | 27.6 | 47.9 | 55.8 | top |  |
| 5 | Shadow Prowler's Cloak (22269) | 33.4 |  |  |  | 33.4 | 32.9 | 33.4 | 36.5 | 33.8 | 46.2 | 55.5 | top |  |
| 6 | Stoneskin Gargoyle Cape (13397) | 43.5 |  |  |  | 43.5 | 42.1 | 43.5 | 44.6 | 40.2 | 50.0 | 49.7 | top, guide |  |
| 7 | Blisterbane Wrap (12552) | 25.1 |  |  |  | 25.1 | 28.2 | 25.1 | 27.4 | 26.9 | 38.7 | 48.4 | top |  |
| 8 | Bloodmoon Cloak (12967) | 40.5 |  |  |  | 40.5 | 38.9 | 40.5 | 42.2 | 34.9 | 47.4 | 46.9 | top |  |
| 9 | Hide of Mongress (284197) | 27.0 |  |  |  | 27.0 | 27.8 | 27.0 | 29.9 | 22.6 | 39.1 | 46.9 | top |  |
| 10 | Master's Cloak of the Defender (10249, suffix 990424) | 32.8 |  |  |  | 32.8 | 33.0 | 32.8 | 35.1 | 28.1 | 42.5 | 46.6 | top |  |
| 10 | Master's Cloak of the Monkey (10249, suffix 611) | 29.6 |  |  |  | 29.6 | 28.8 | 29.6 | 31.6 | 28.9 | 37.6 | 41.5 | top |  |
| 11 | Adventurer's Cape of the Defender (10258, suffix 990424) | 32.8 |  |  |  | 32.8 | 33.0 | 32.8 | 35.1 | 28.1 | 42.5 | 46.6 | top |  |
| 12 | Masterwork Cape of the Defender (10267, suffix 990424) | 32.8 |  |  |  | 32.8 | 33.0 | 32.8 | 35.1 | 28.1 | 42.5 | 46.6 | top |  |
| 12 | Masterwork Cape of the Monkey (10267, suffix 611) | 29.6 |  |  |  | 29.6 | 28.8 | 29.6 | 31.6 | 28.9 | 37.6 | 41.5 | top |  |
| 13 | Supreme Cape of the Defender (15437, suffix 990424) | 32.8 |  |  |  | 32.8 | 33.0 | 32.8 | 35.1 | 28.1 | 42.5 | 46.6 | top |  |
| 13 | Supreme Cape of the Monkey (15437, suffix 611) | 29.6 |  |  |  | 29.6 | 28.8 | 29.6 | 31.6 | 28.9 | 37.6 | 41.5 | top |  |
| 14 | Predator's Shroud (287044) | 37.1 |  |  |  | 37.1 | 35.9 | 37.1 | 39.4 | 35.6 | 44.5 | 45.9 | top |  |
| 15 | Howler's Furs (272414) | 22.4 |  |  |  | 22.4 | 45.5 | 22.4 | 22.4 | 19.9 | 22.2 | 18.3 | top |  |
| 16 | The Emperor's New Cape (11930) | 38.5 |  |  |  | 38.5 | 37.0 | 38.5 | 40.5 | 36.5 | 45.0 | 44.8 | top, guide |  |
| 17 | High Councillor's Cloak of the Defender (10138, suffix 990244) | 30.6 |  |  |  | 30.6 | 30.9 | 30.6 | 33.0 | 26.2 | 40.4 | 44.9 | top |  |
| 18 | Mighty Cloak of the Defender (10148, suffix 990244) | 30.6 |  |  |  | 30.6 | 30.9 | 30.6 | 33.0 | 26.2 | 40.4 | 44.9 | top |  |
| 19 | Mercurial Cloak of the Defender (10159, suffix 990244) | 30.6 |  |  |  | 30.6 | 30.9 | 30.6 | 33.0 | 26.2 | 40.4 | 44.9 | top |  |
| 20 | Eternal Cloak of the Defender (14331, suffix 990244) | 30.6 |  |  |  | 30.6 | 30.9 | 30.6 | 33.0 | 26.2 | 40.4 | 44.9 | top |  |
| 21 | Triumphant Cloak of the Defender (15681, suffix 990244) | 30.6 |  |  |  | 30.6 | 30.9 | 30.6 | 33.0 | 26.2 | 40.4 | 44.9 | top |  |
| 22 | Elegant Cloak of the Defender (10212, suffix 990244) | 30.5 |  |  |  | 30.5 | 30.9 | 30.5 | 32.9 | 26.1 | 40.2 | 44.8 | top |  |
| 23 | Nightshade Cloak of the Defender (10224, suffix 990244) | 30.5 |  |  |  | 30.5 | 30.9 | 30.5 | 32.9 | 26.1 | 40.2 | 44.8 | top |  |
| 24 | Cloak of the Tidemistress (276737) | 34.2 |  |  |  | 34.2 | 44.8 | 34.2 | 33.5 | 29.3 | 33.9 | 27.1 | top |  |
| 25 | Magnificent Cloak of the Defender (15671, suffix 990244) | 30.4 |  |  |  | 30.4 | 30.7 | 30.4 | 32.8 | 26.1 | 40.1 | 44.7 | top |  |
| 26 | Pale Moon Cloak (18734) | 33.5 |  |  |  | 33.5 | 44.2 | 33.5 | 33.4 | 31.4 | 36.3 | 28.8 | top |  |
| 40 | Arcanoweave Cloak (272411) | 13.4 |  |  |  | 13.4 | 38.9 | 13.4 | 12.7 | 11.9 | 13.3 | 12.6 | top |  |
| 42 | Chromatic Cloak (18509) | 35.0 |  |  |  | 35.0 | 38.5 | 35.0 | 35.5 | 34.1 | 36.9 | 31.3 | top |  |
| 45 | Cloak of the Honor Guard (20073) | 32.5 |  |  |  | 32.5 | 31.3 | 32.5 | 33.7 | 30.4 | 36.4 | 35.5 | top |  |
| 51 | Phantasmal Cloak (18689) | 36.1 |  |  |  | 36.1 | 34.8 | 36.1 | 35.1 | 31.0 | 36.0 | 29.9 | top |  |
| 52 | Graverot Cape (11677) | 35.3 |  |  |  | 35.3 | 33.6 | 35.3 | 35.4 | 30.4 | 35.5 | 27.9 | top |  |
| 53 | Juno's Shadow (17061) | 28.3 |  |  |  | 28.3 | 35.4 | 28.3 | 27.7 | 27.4 | 32.2 | 25.2 | top |  |
| 54 | Stoneshield Cloak (12551) | 34.8 |  |  |  | 34.8 | 33.9 | 34.8 | 31.7 | 27.6 | 33.5 | 28.1 | top |  |
| 58 | Armswake Cloak (13203) | 32.3 |  |  |  | 32.3 | 30.6 | 32.3 | 32.8 | 29.0 | 32.4 | 25.6 | top |  |
| 61 | Nightfall Drape (12465) | 31.2 |  |  |  | 31.2 | 29.9 | 31.2 | 31.4 | 28.1 | 31.2 | 25.1 | top |  |

## chest (55 of 2498 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Scale Breastplate (15141) | 121.3 |  |  |  | 121.3 | 120.0 | 121.3 | 118.1 | 104.3 | 131.1 | 129.8 | top, current |  |
| 2 | Breastplate of Bloodthirst (12757) | 85.0 |  |  |  | 85.0 | 107.5 | 85.0 | 89.2 | 81.8 | 108.2 | 122.0 | top |  |
| 3 | Beaststalker's Tunic (16674) | 96.9 |  |  | 3.5 | 100.3 | 100.5 | 100.3 | 100.0 | 89.8 | 116.3 | 121.5 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Songbird Blouse (13378) | 82.5 |  |  |  | 82.5 | 82.3 | 82.5 | 87.5 | 72.8 | 107.5 | 120.7 | top |  |
| 5 | Furbolg Rib Protector (280084) | 84.7 |  |  |  | 84.7 | 119.4 | 84.7 | 83.7 | 75.2 | 98.8 | 104.4 | top, guide |  |
| 6 | Dawn Armor (252483) | 58.9 |  |  |  | 58.9 | 82.3 | 58.9 | 63.4 | 60.6 | 86.5 | 116.7 | top |  |
| 7 | Hyena Hide Jerkin (18478) | 66.5 |  |  |  | 66.5 | 67.6 | 66.5 | 71.8 | 59.2 | 94.9 | 116.0 | top |  |
| 8 | Ogre Forged Hauberk (18530) | 94.5 |  |  |  | 94.5 | 92.7 | 94.5 | 93.7 | 85.5 | 108.0 | 115.6 | top, guide |  |
| 9 | Savage Gladiator Chain (11726) | 101.2 |  |  | 2.0 | 103.2 | 98.8 | 103.2 | 101.5 | 92.7 | 111.3 | 112.8 | top, guide |  |
| 10 | Bloodmail Hauberk (14611) | 85.7 |  |  | 2.1 | 87.8 | 91.8 | 87.8 | 89.5 | 80.0 | 105.2 | 112.7 | top |  |
| 11 | Masterwork Breastplate of Agility (10266, suffix 371) | 68.0 |  |  |  | 68.0 | 68.5 | 68.0 | 67.5 | 61.8 | 89.1 | 108.1 | top |  |
| 11 | Masterwork Breastplate of Shadow Protection (10266, suffix 990562) | 87.3 |  |  |  | 87.3 | 94.2 | 87.3 | 81.5 | 75.0 | 90.2 | 73.0 | top |  |
| 11 | Masterwork Breastplate of Stamina (10266, suffix 346) | 93.5 |  |  |  | 93.5 | 89.9 | 93.5 | 89.2 | 78.0 | 91.6 | 74.5 | top |  |
| 11 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 91.8 |  |  |  | 91.8 | 89.8 | 91.8 | 90.6 | 81.2 | 105.1 | 108.0 | top |  |
| 12 | Triumphant Chestpiece of Agility (15680, suffix 371) | 68.0 |  |  |  | 68.0 | 68.5 | 68.0 | 67.5 | 61.8 | 89.1 | 108.1 | top |  |
| 12 | Triumphant Chestpiece of Shadow Protection (15680, suffix 990562) | 87.3 |  |  |  | 87.3 | 94.2 | 87.3 | 81.5 | 75.0 | 90.2 | 73.0 | top |  |
| 12 | Triumphant Chestpiece of Stamina (15680, suffix 346) | 93.5 |  |  |  | 93.5 | 89.9 | 93.5 | 89.2 | 78.0 | 91.6 | 74.5 | top |  |
| 12 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 91.8 |  |  |  | 91.8 | 89.8 | 91.8 | 90.6 | 81.2 | 105.1 | 108.0 | top |  |
| 13 | Royal Decorated Armor (11820) | 99.8 |  |  |  | 99.8 | 96.8 | 99.8 | 98.0 | 87.2 | 107.9 | 102.2 | top |  |
| 14 | Mercurial Breastplate of Agility (10157, suffix 371) | 67.3 |  |  |  | 67.3 | 67.8 | 67.3 | 66.9 | 61.3 | 88.5 | 107.5 | top |  |
| 14 | Mercurial Breastplate of Shadow Protection (10157, suffix 990562) | 86.7 |  |  |  | 86.7 | 93.5 | 86.7 | 81.0 | 74.5 | 89.5 | 72.4 | top |  |
| 14 | Mercurial Breastplate of Stamina (10157, suffix 346) | 92.8 |  |  |  | 92.8 | 89.2 | 92.8 | 88.7 | 77.5 | 91.0 | 73.9 | top |  |
| 14 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 91.1 |  |  |  | 91.1 | 89.2 | 91.1 | 90.0 | 80.7 | 104.5 | 107.5 | top |  |
| 15 | Scales of the Devourer (282027) | 97.5 |  |  |  | 97.5 | 95.8 | 97.5 | 95.1 | 85.5 | 107.2 | 106.2 | top |  |
| 16 | Magnificent Breastplate of Agility (15669, suffix 370) | 65.2 |  |  |  | 65.2 | 65.7 | 65.2 | 64.8 | 59.4 | 85.7 | 104.0 | top |  |
| 16 | Magnificent Breastplate of Shadow Protection (15669, suffix 990572) | 83.2 |  |  |  | 83.2 | 89.7 | 83.2 | 77.7 | 71.3 | 85.8 | 69.5 | top |  |
| 16 | Magnificent Breastplate of Stamina (15669, suffix 345) | 89.8 |  |  |  | 89.8 | 86.4 | 89.8 | 85.8 | 75.0 | 88.1 | 71.5 | top |  |
| 16 | Magnificent Breastplate of the Monkey (15669, suffix 635) | 87.3 |  |  |  | 87.3 | 85.5 | 87.3 | 86.2 | 77.2 | 100.0 | 102.7 | top |  |
| 17 | Impenetrable Breastplate of Agility (15660, suffix 370) | 64.6 |  |  |  | 64.6 | 65.0 | 64.6 | 64.2 | 58.9 | 85.0 | 103.5 | top |  |
| 17 | Impenetrable Breastplate of Shadow Protection (15660, suffix 990572) | 82.5 |  |  |  | 82.5 | 89.0 | 82.5 | 77.1 | 70.8 | 85.2 | 69.0 | top |  |
| 17 | Impenetrable Breastplate of Stamina (15660, suffix 345) | 89.2 |  |  |  | 89.2 | 85.8 | 89.2 | 85.2 | 74.5 | 87.5 | 71.0 | top |  |
| 17 | Impenetrable Breastplate of the Monkey (15660, suffix 635) | 86.7 |  |  |  | 86.7 | 84.9 | 86.7 | 85.7 | 76.8 | 99.3 | 102.2 | top |  |
| 18 | Shadowcraft Tunic (16721) | 65.1 |  |  | 3.5 | 68.5 | 87.1 | 68.5 | 72.5 | 65.3 | 89.8 | 103.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Chain of The Five Thunders (227024) | 98.7 |  |  | 3.5 | 102.2 | 100.8 | 102.2 | 97.3 | 88.2 | 99.8 | 88.6 | top |  |
| 20 | Breastplate of the Chosen (13090) | 90.0 |  |  |  | 90.0 | 90.2 | 90.0 | 88.8 | 78.0 | 101.2 | 100.7 | top |  |
| 21 | Cutthroat Chestguard (276739) | 78.8 |  |  |  | 78.8 | 100.2 | 78.8 | 74.5 | 65.3 | 76.9 | 63.7 | top |  |
| 22 | Vest of The Five Thunders (227004) | 89.8 |  |  | 3.5 | 93.2 | 99.6 | 93.2 | 88.5 | 77.0 | 94.5 | 78.4 | top |  |
| 23 | Atal'ai Breastplate of Agility (10784, suffix 368) | 63.4 |  |  |  | 63.4 | 63.7 | 63.4 | 63.1 | 57.9 | 82.2 | 99.3 | top |  |
| 23 | Atal'ai Breastplate of Stamina (10784, suffix 343) | 86.2 |  |  |  | 86.2 | 83.0 | 86.2 | 82.6 | 72.4 | 84.5 | 69.2 | top |  |
| 23 | Atal'ai Breastplate of the Monkey (10784, suffix 632) | 84.6 |  |  |  | 84.6 | 82.8 | 84.6 | 83.8 | 75.2 | 96.5 | 99.2 | top |  |
| 25 | Engraved Breastplate of Stamina (10230, suffix 343) | 85.2 |  |  |  | 85.2 | 82.0 | 85.2 | 81.2 | 71.0 | 83.5 | 67.9 | top |  |
| 25 | Engraved Breastplate of the Monkey (10230, suffix 632) | 83.6 |  |  |  | 83.6 | 81.8 | 83.6 | 82.3 | 73.8 | 95.5 | 97.9 | top |  |
| 29 | Tunic of The Five Thunders (227016) | 91.8 |  |  | 3.5 | 95.2 | 93.9 | 95.2 | 91.2 | 80.5 | 93.6 | 81.5 | top |  |
| 34 | Vest of Elements (16666) | 84.4 |  |  | 4.3 | 88.7 | 91.8 | 88.7 | 83.2 | 74.3 | 87.8 | 75.2 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Defias Enforcer's Chest (287020) | 59.4 |  |  |  | 59.4 | 58.5 | 59.4 | 62.1 | 57.0 | 76.9 | 88.8 | unvalued: set not in the sim |  |
| 46 | Invulnerable Mail (12641) | 86.0 |  |  |  | 86.0 | 83.2 | 86.0 | 80.0 | 69.7 | 83.5 | 69.0 | top |  |
| 69 | Stormshroud Armor (15056) | 39.2 |  |  | 0.1 | 39.4 | 40.4 | 39.4 | 43.0 | 42.0 | 54.0 | 75.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 74 | Dragonscale Breastplate (8367) | 68.8 |  |  |  | 68.8 | 72.3 | 68.8 | 62.1 | 56.5 | 68.8 | 56.9 | unvalued: unmodelled use |  |
| 91 | Cadaverous Armor (14637) | 49.2 |  |  | 0.4 | 49.6 | 50.2 | 49.6 | 50.5 | 45.7 | 57.5 | 60.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 93 | Dreadmist Robe (16700) | 53.0 |  |  | 4.3 | 57.3 | 60.6 | 57.3 | 58.5 | 51.0 | 59.9 | 47.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Wildheart Vest (16706) | 51.7 |  |  | 5.4 | 57.1 | 58.3 | 57.1 | 57.0 | 48.9 | 58.6 | 49.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Devout Robe (16690) | 42.5 |  |  | 4.3 | 46.9 | 48.7 | 46.9 | 48.1 | 41.9 | 48.7 | 41.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | The Postmaster's Tunic (13388) | 44.4 |  |  | 2.6 | 47.0 | 48.5 | 47.0 | 47.6 | 42.1 | 48.2 | 40.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 154 | Magister's Robes (16688) | 38.1 |  |  | 4.3 | 42.5 | 45.3 | 42.5 | 43.0 | 38.4 | 43.7 | 38.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 211 | Twilight Cultist Robe (20407) | 10.1 |  |  |  | 10.1 | 9.9 | 10.1 | 8.6 | 7.5 | 9.5 | 8.2 | unvalued: set not in the sim |  |

## wrist (51 of 1471 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Magistrate's Cuffs (18726) | 47.5 |  |  |  | 47.5 | 48.0 | 47.5 | 51.4 | 39.9 | 64.3 | 73.2 | top |  |
| 2 | Forest Stalker's Bracers (19587) | 42.1 |  |  |  | 42.1 | 41.7 | 42.1 | 45.2 | 42.0 | 57.5 | 69.2 | top |  |
| 3 | Beaststalker's Bindings (16681) | 44.4 |  |  | 3.5 | 47.8 | 47.2 | 47.8 | 48.8 | 44.6 | 59.1 | 66.3 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Time-Forgotten Bindings (287041) | 41.9 |  |  |  | 41.9 | 64.4 | 41.9 | 40.4 | 34.7 | 41.5 | 33.5 | top |  |
| 5 | Blackmist Armguards (12966) | 36.8 |  |  |  | 36.8 | 62.8 | 36.8 | 36.1 | 33.2 | 38.5 | 30.6 | top |  |
| 6 | Forest Stalker's Bracers (19589) | 37.0 |  |  |  | 37.0 | 36.6 | 37.0 | 39.8 | 36.9 | 50.8 | 61.3 | top |  |
| 7 | Slashclaw Bracers (13211) | 37.5 |  |  |  | 37.5 | 60.9 | 37.5 | 37.2 | 32.2 | 43.0 | 43.0 | top, guide |  |
| 8 | Shadowcraft Bracers (16710) | 32.6 |  |  | 3.5 | 36.1 | 35.7 | 36.1 | 38.4 | 35.7 | 48.0 | 56.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Malefic Bracers (18700) | 44.4 |  |  |  | 44.4 | 43.5 | 44.4 | 46.7 | 40.1 | 54.0 | 56.1 | top |  |
| 10 | Marksman Bands (18296) | 41.8 |  |  |  | 41.8 | 41.0 | 41.8 | 42.1 | 38.1 | 50.6 | 55.3 | top |  |
| 11 | Rubicund Armguards (11679) | 49.0 |  |  |  | 49.0 | 48.0 | 49.0 | 49.1 | 44.0 | 54.9 | 53.8 | top, guide |  |
| 12 | Blackmaw Bindings (287030) | 34.3 |  |  |  | 34.3 | 34.8 | 34.3 | 34.7 | 31.4 | 45.1 | 54.1 | top |  |
| 13 | Pyremail Wristguards of Stamina (11765, suffix 287) | 44.2 |  |  |  | 44.2 | 42.7 | 44.2 | 43.2 | 37.3 | 43.5 | 35.1 | top |  |
| 13 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 43.8 |  |  |  | 43.8 | 43.1 | 43.8 | 44.4 | 39.4 | 51.0 | 53.1 | top, current |  |
| 14 | Masterwork Bracers of Shadow Protection (10265, suffix 990414) | 41.0 |  |  |  | 41.0 | 44.7 | 41.0 | 38.7 | 35.8 | 42.8 | 34.4 | top |  |
| 14 | Masterwork Bracers of Stamina (10265, suffix 287) | 43.9 |  |  |  | 43.9 | 42.0 | 43.9 | 42.3 | 37.0 | 43.1 | 34.8 | top |  |
| 14 | Masterwork Bracers of the Monkey (10265, suffix 611) | 43.4 |  |  |  | 43.4 | 42.4 | 43.4 | 43.5 | 39.1 | 50.7 | 52.9 | top |  |
| 15 | Satyrhide Armbands (270125) | 32.7 |  |  |  | 32.7 | 34.1 | 32.7 | 33.1 | 30.6 | 43.3 | 52.8 | top |  |
| 16 | Triumphant Bracers of Shadow Protection (15679, suffix 990414) | 40.8 |  |  |  | 40.8 | 44.5 | 40.8 | 38.5 | 35.6 | 42.6 | 34.1 | top |  |
| 16 | Triumphant Bracers of Stamina (15679, suffix 287) | 43.6 |  |  |  | 43.6 | 41.8 | 43.6 | 42.0 | 36.9 | 42.9 | 34.6 | top |  |
| 16 | Triumphant Bracers of the Monkey (15679, suffix 611) | 43.1 |  |  |  | 43.1 | 42.1 | 43.1 | 43.2 | 38.9 | 50.5 | 52.6 | top |  |
| 17 | Mercurial Bracers of Agility (10156, suffix 267) | 30.1 |  |  |  | 30.1 | 30.4 | 30.1 | 30.6 | 28.2 | 41.4 | 51.8 | top |  |
| 17 | Mercurial Bracers of Shadow Protection (10156, suffix 990414) | 40.5 |  |  |  | 40.5 | 44.2 | 40.5 | 38.3 | 35.4 | 42.4 | 34.0 | top |  |
| 17 | Mercurial Bracers of Stamina (10156, suffix 287) | 43.4 |  |  |  | 43.4 | 41.5 | 43.4 | 41.9 | 36.6 | 42.6 | 34.4 | top |  |
| 17 | Mercurial Bracers of the Beast (10156, suffix 990420) | 42.6 |  |  |  | 42.6 | 41.4 | 42.6 | 42.1 | 37.6 | 46.9 | 45.4 | top |  |
| 17 | Mercurial Bracers of the Monkey (10156, suffix 610) | 42.0 |  |  |  | 42.0 | 41.1 | 42.0 | 42.0 | 37.8 | 48.6 | 50.0 | top |  |
| 18 | Magnificent Bracers of Agility (15668, suffix 267) | 29.6 |  |  |  | 29.6 | 29.9 | 29.6 | 30.1 | 27.9 | 40.9 | 51.4 | top |  |
| 18 | Magnificent Bracers of Stamina (15668, suffix 287) | 42.8 |  |  |  | 42.8 | 41.0 | 42.8 | 41.4 | 36.2 | 42.1 | 34.0 | top |  |
| 18 | Magnificent Bracers of the Monkey (15668, suffix 610) | 41.5 |  |  |  | 41.5 | 40.5 | 41.5 | 41.6 | 37.4 | 48.1 | 49.5 | top |  |
| 19 | Deepfury Bracers (13120) | 28.4 |  |  |  | 28.4 | 28.3 | 28.4 | 30.6 | 28.4 | 40.4 | 50.4 | top |  |
| 20 | Demon Howl Wristguards (18394) | 50.2 |  |  |  | 50.2 | 48.1 | 50.2 | 48.6 | 42.6 | 49.5 | 40.1 | top |  |
| 21 | Bindings of The Five Thunders (227001) | 43.0 |  |  | 3.5 | 46.5 | 49.8 | 46.5 | 44.1 | 39.2 | 47.0 | 39.0 | top |  |
| 22 | Bands of The Five Thunders (227017) | 46.0 |  |  | 3.5 | 49.5 | 49.5 | 49.5 | 47.5 | 42.8 | 49.1 | 42.5 | top |  |
| 23 | Lordly Armguards (13135) | 42.5 |  |  |  | 42.5 | 42.5 | 42.5 | 42.7 | 37.4 | 48.5 | 48.2 | top |  |
| 24 | Engraved Bracers of Agility (10229, suffix 212) | 28.2 |  |  |  | 28.2 | 28.4 | 28.2 | 28.6 | 26.4 | 38.6 | 48.4 | top |  |
| 24 | Engraved Bracers of the Monkey (10229, suffix 608) | 39.2 |  |  |  | 39.2 | 38.4 | 39.2 | 39.3 | 35.4 | 45.8 | 47.7 | top |  |
| 25 | Impenetrable Bindings of Agility (15659, suffix 212) | 27.9 |  |  |  | 27.9 | 28.2 | 27.9 | 28.4 | 26.2 | 38.4 | 48.1 | top |  |
| 25 | Impenetrable Bindings of the Monkey (15659, suffix 608) | 39.0 |  |  |  | 39.0 | 38.1 | 39.0 | 39.1 | 35.1 | 45.5 | 47.5 | top |  |
| 26 | Darkwater Bracers of Agility (10800, suffix 267) | 24.2 |  |  |  | 24.2 | 28.1 | 24.2 | 25.8 | 25.6 | 37.8 | 48.0 | top |  |
| 28 | Yeti Hide Bracers (19113) | 41.4 |  |  |  | 41.4 | 40.0 | 41.4 | 42.8 | 38.5 | 47.9 | 47.9 | top |  |
| 30 | Bindings of Elements (16671) | 34.9 |  |  | 4.3 | 39.2 | 46.7 | 39.2 | 38.0 | 32.9 | 39.5 | 33.5 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Shamanic Wristguards (280069) | 44.8 |  |  |  | 44.8 | 44.4 | 44.8 | 43.8 | 37.8 | 45.0 | 36.4 | top |  |
| 39 | Bracers of The Five Thunders (227009) | 40.0 |  |  | 3.5 | 43.4 | 43.8 | 43.4 | 42.0 | 36.3 | 43.7 | 37.0 | top |  |
| 40 | Windtalker's Wristguards (19582) | 43.5 |  |  |  | 43.5 | 43.4 | 43.5 | 41.8 | 36.1 | 43.2 | 36.6 | top |  |
| 46 | Twilight Void Bracers (13528) | 34.4 |  |  |  | 34.4 | 42.6 | 34.4 | 30.9 | 30.4 | 37.2 | 31.5 | top |  |
| 48 | Elven Chain Wristguards (269501) | 42.2 |  |  |  | 42.2 | 41.0 | 42.2 | 39.5 | 34.7 | 41.1 | 34.2 | top |  |
| 49 | Brazecore Armguards (13179) | 41.6 |  |  |  | 41.6 | 41.5 | 41.6 | 40.5 | 34.9 | 41.9 | 34.2 | top |  |
| 80 | Dreadmist Bracers (16703) | 25.9 |  |  | 4.3 | 30.2 | 30.6 | 30.2 | 31.0 | 27.6 | 31.0 | 26.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Magister's Bindings (16683) | 19.6 |  |  | 4.3 | 24.0 | 26.9 | 24.0 | 24.6 | 21.6 | 25.6 | 20.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Devout Bracers (16697) | 20.0 |  |  | 4.3 | 24.3 | 24.8 | 24.3 | 25.2 | 21.9 | 25.4 | 21.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Wildheart Bracers (16714) | 15.7 |  |  | 5.4 | 21.1 | 22.9 | 21.1 | 20.4 | 19.1 | 21.2 | 20.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (49 of 1736 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Quickdraw Gloves (18377) | 57.8 |  |  |  | 57.8 | 62.4 | 57.8 | 65.5 | 54.5 | 90.3 | 117.6 | top |  |
| 2 | Theramore Gloves (271948) | 64.9 |  |  |  | 64.9 | 63.9 | 64.9 | 69.5 | 64.1 | 86.7 | 101.8 | top |  |
| 3 | Voone's Vice Grips (13963) | 60.8 |  |  |  | 60.8 | 95.3 | 60.8 | 59.7 | 53.1 | 66.9 | 65.0 | top, guide |  |
| 4 | Gauntlets of Deftness (22410) | 71.9 |  |  |  | 71.9 | 71.8 | 71.9 | 71.5 | 64.7 | 86.5 | 94.8 | top, guide |  |
| 5 | Plaguebat Fur Gloves (18744) | 59.9 |  |  |  | 59.9 | 64.8 | 59.9 | 63.6 | 56.2 | 82.3 | 93.2 | top |  |
| 6 | Theramore Gloves (271949) | 54.5 |  |  |  | 54.5 | 53.8 | 54.5 | 58.4 | 53.9 | 73.1 | 86.2 | top |  |
| 7 | Desertstalkers's Gauntlets (20713) | 70.3 |  |  |  | 70.3 | 70.2 | 70.3 | 70.8 | 63.9 | 82.3 | 86.2 | top |  |
| 8 | Gauntlets of The Five Thunders (227006) | 56.9 |  |  | 3.5 | 60.3 | 85.0 | 60.3 | 58.1 | 51.0 | 60.2 | 51.2 | top |  |
| 9 | Theramore Handguards (271950) | 82.8 |  |  |  | 82.8 | 83.8 | 82.8 | 77.8 | 69.0 | 81.2 | 69.5 | top | yes |
| 10 | Skyfury Gauntlets (20133) | 62.5 |  |  |  | 62.5 | 83.8 | 62.5 | 59.0 | 53.4 | 60.0 | 52.8 | top |  |
| 11 | Darkspinner Claws (13532) | 56.3 |  |  |  | 56.3 | 82.9 | 56.3 | 51.4 | 48.0 | 58.1 | 47.0 | top |  |
| 12 | Albinofur Grips (280026) | 69.5 |  | 0.7 |  | 70.2 | 68.3 | 70.2 | 69.7 | 62.4 | 78.7 | 78.0 | top |  |
| 13 | Beaststalker's Gloves (16676) | 58.9 |  |  | 3.5 | 62.3 | 62.7 | 62.3 | 63.0 | 56.0 | 73.6 | 77.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Scalegut Clenchers (275616) | 69.5 |  |  |  | 69.5 | 67.5 | 69.5 | 68.8 | 61.6 | 77.2 | 75.2 | top, guide |  |
| 15 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 62.9 |  |  |  | 62.9 | 61.5 | 62.9 | 63.0 | 56.6 | 73.2 | 75.7 | top |  |
| 15 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 62.0 |  |  |  | 62.0 | 60.7 | 62.0 | 62.3 | 56.1 | 73.0 | 76.8 | top |  |
| 16 | Masterwork Gauntlets of Agility (10268, suffix 363) | 43.9 |  |  |  | 43.9 | 44.2 | 43.9 | 44.2 | 40.8 | 59.4 | 73.8 | top |  |
| 16 | Masterwork Gauntlets of Shadow Protection (10268, suffix 990365) | 58.4 |  |  |  | 58.4 | 63.5 | 58.4 | 55.0 | 50.8 | 60.8 | 48.9 | top |  |
| 16 | Masterwork Gauntlets of Stamina (10268, suffix 338) | 62.3 |  |  |  | 62.3 | 59.8 | 62.3 | 60.0 | 52.5 | 61.2 | 49.5 | top |  |
| 16 | Masterwork Gauntlets of the Monkey (10268, suffix 622) | 60.9 |  |  |  | 60.9 | 59.5 | 60.9 | 60.7 | 54.5 | 70.2 | 72.3 | top |  |
| 17 | Triumphant Gauntlets of Agility (15682, suffix 363) | 43.9 |  |  |  | 43.9 | 44.2 | 43.9 | 44.2 | 40.8 | 59.4 | 73.8 | top |  |
| 17 | Triumphant Gauntlets of Shadow Protection (15682, suffix 990365) | 58.4 |  |  |  | 58.4 | 63.5 | 58.4 | 55.0 | 50.8 | 60.8 | 48.9 | top |  |
| 17 | Triumphant Gauntlets of Stamina (15682, suffix 338) | 62.3 |  |  |  | 62.3 | 59.8 | 62.3 | 60.0 | 52.5 | 61.2 | 49.5 | top |  |
| 17 | Triumphant Gauntlets of the Monkey (15682, suffix 622) | 60.9 |  |  |  | 60.9 | 59.5 | 60.9 | 60.7 | 54.5 | 70.2 | 72.3 | top |  |
| 18 | Mercurial Gauntlets of the Monkey (10161, suffix 622) | 60.1 |  |  |  | 60.1 | 58.7 | 60.1 | 60.0 | 53.9 | 69.5 | 71.7 | top |  |
| 18 | Mercurial Gauntlets of the Monkey (10161, suffix 621) | 59.2 |  |  |  | 59.2 | 58.0 | 59.2 | 59.2 | 53.3 | 69.4 | 72.8 | top |  |
| 19 | Storm Gauntlets (12632) | 46.0 | 2.7 |  |  | 48.7 | 72.2 | 48.7 | 45.0 | 40.3 | 47.3 | 41.0 | top |  |
| 20 | Savage Gladiator Grips (11730) | 62.4 |  |  | 2.0 | 64.3 | 64.3 | 64.3 | 63.8 | 57.4 | 71.0 | 69.7 | top |  |
| 21 | Magnificent Gauntlets of Agility (15672, suffix 362) | 41.9 |  |  |  | 41.9 | 42.2 | 41.9 | 42.2 | 38.9 | 56.7 | 70.5 | top |  |
| 21 | Magnificent Gauntlets of Stamina (15672, suffix 337) | 59.5 |  |  |  | 59.5 | 57.0 | 59.5 | 57.2 | 50.1 | 58.5 | 47.2 | top |  |
| 21 | Magnificent Gauntlets of the Monkey (15672, suffix 620) | 58.0 |  |  |  | 58.0 | 56.8 | 58.0 | 58.0 | 52.0 | 67.5 | 70.0 | top |  |
| 22 | Engraved Gauntlets of the Monkey (10232, suffix 620) | 57.2 |  |  |  | 57.2 | 56.0 | 57.2 | 57.2 | 51.5 | 66.7 | 69.4 | top |  |
| 23 | Theramore Handguards (271951) | 68.3 |  |  |  | 68.3 | 69.1 | 68.3 | 64.0 | 56.8 | 67.0 | 57.3 | top |  |
| 24 | Gauntlets of Elements (16672) | 40.0 |  |  | 4.3 | 44.2 | 66.8 | 44.2 | 42.0 | 35.7 | 44.6 | 38.3 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Gauntlets of Accuracy (18349) | 41.2 |  |  |  | 41.2 | 65.7 | 41.2 | 41.2 | 35.9 | 53.0 | 61.1 | top |  |
| 26 | Impenetrable Gauntlets of the Monkey (15662, suffix 617) | 54.4 |  |  |  | 54.4 | 53.2 | 54.4 | 54.2 | 48.6 | 63.0 | 65.3 | top |  |
| 27 | Ornate Gauntlets of the Monkey (10121, suffix 617) | 54.0 |  |  |  | 54.0 | 52.9 | 54.0 | 53.9 | 48.4 | 62.6 | 65.0 | top |  |
| 28 | Molten Fists (11814) | 57.1 |  |  |  | 57.1 | 57.6 | 57.1 | 56.9 | 50.6 | 64.3 | 65.0 | top |  |
| 29 | Shadowcraft Gloves (16712) | 43.6 |  |  | 3.5 | 47.1 | 46.4 | 47.1 | 49.9 | 44.5 | 59.3 | 64.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Edgemaster's Handguards (14551) | 43.1 |  | 9.5 |  | 52.6 | 63.4 | 52.6 | 53.6 | 37.6 | 46.3 | 47.6 | top |  |
| 35 | Fists of The Five Thunders (227022) | 59.1 |  |  | 3.5 | 62.5 | 61.0 | 62.5 | 60.0 | 54.9 | 60.8 | 54.9 | top |  |
| 45 | Dreadmist Wraps (16705) | 31.0 |  |  | 4.3 | 35.3 | 59.2 | 35.3 | 36.8 | 31.4 | 36.8 | 29.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Bloodmail Gauntlets (14615) | 56.9 |  |  | 2.1 | 59.0 | 57.2 | 59.0 | 56.5 | 51.3 | 57.2 | 51.4 | top |  |
| 61 | Grasp of The Five Thunders (227014) | 52.0 |  |  | 3.5 | 55.5 | 55.9 | 55.5 | 53.8 | 45.9 | 56.1 | 47.1 | set partner |  |
| 99 | Stormshroud Gloves (21278) | 19.7 |  |  | 0.1 | 19.9 | 42.2 | 19.9 | 18.2 | 17.1 | 18.0 | 17.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 105 | Cadaverous Gloves (14640) | 37.6 |  |  | 0.4 | 38.1 | 36.8 | 38.1 | 36.6 | 32.4 | 37.3 | 31.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 120 | Magister's Gloves (16684) | 26.3 |  |  | 4.3 | 30.6 | 31.8 | 30.6 | 31.8 | 27.4 | 32.2 | 27.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Devout Gloves (16692) | 24.9 |  |  | 4.3 | 29.2 | 29.9 | 29.2 | 30.6 | 25.8 | 30.9 | 25.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Wildheart Gloves (16717) | 17.9 |  |  | 5.4 | 23.3 | 24.6 | 23.3 | 23.3 | 18.8 | 24.8 | 21.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (51 of 1588 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmaw Chain Belt (280067) | 66.7 |  |  |  | 66.7 | 69.9 | 66.7 | 73.0 | 67.8 | 97.2 | 123.9 | top, current |  |
| 2 | Vosh'gajin's Strand (13962) | 46.0 |  |  |  | 46.0 | 49.9 | 46.0 | 54.4 | 46.4 | 76.9 | 108.7 | top |  |
| 3 | Veilpiercer Girdle (280070) | 57.4 |  |  |  | 57.4 | 59.1 | 57.4 | 64.0 | 49.4 | 86.2 | 106.2 | top |  |
| 4 | Nagmara's Whipping Belt (11866) | 53.6 |  |  |  | 53.6 | 54.9 | 53.6 | 58.4 | 44.7 | 75.5 | 89.2 | top |  |
| 5 | Girdle of The Five Thunders (227018) | 54.3 |  |  | 3.5 | 57.8 | 81.9 | 57.8 | 55.0 | 49.4 | 57.1 | 49.4 | top |  |
| 6 | Scalegut Belt (275617) | 65.8 |  |  |  | 65.8 | 64.2 | 65.8 | 66.0 | 59.6 | 76.2 | 77.8 | top, guide |  |
| 7 | Sash of the Grand Hunt (22207) | 62.6 |  |  |  | 62.6 | 62.0 | 62.6 | 63.2 | 57.1 | 73.9 | 77.8 | top |  |
| 8 | Belt of the Trickster (22325) | 44.9 |  |  |  | 44.9 | 44.5 | 44.9 | 48.2 | 44.6 | 62.2 | 75.8 | top |  |
| 9 | Dinosaur Hide Belt (287040) | 65.0 |  |  |  | 65.0 | 63.2 | 65.0 | 65.2 | 58.4 | 73.8 | 73.6 | top |  |
| 10 | Bloodmail Belt (14614) | 59.5 |  |  | 2.1 | 61.5 | 61.5 | 61.5 | 61.6 | 55.9 | 70.8 | 73.5 | top |  |
| 11 | Warpwood Binding (18393) | 58.6 |  |  |  | 58.6 | 57.0 | 58.6 | 58.8 | 54.1 | 67.0 | 72.9 | top, guide |  |
| 12 | Marksman's Girdle (22232) | 42.8 |  |  |  | 42.8 | 67.2 | 42.8 | 43.8 | 39.9 | 58.9 | 72.8 | top |  |
| 13 | Foresight Girdle of Shadow Protection (13387, suffix 990386) | 55.1 |  |  |  | 55.1 | 59.9 | 55.1 | 51.9 | 47.9 | 57.4 | 46.1 | top |  |
| 13 | Foresight Girdle of the Monkey (13387, suffix 621) | 59.0 |  |  |  | 59.0 | 57.7 | 59.0 | 59.0 | 53.1 | 69.2 | 72.6 | top |  |
| 13 | Foresight Girdle of the Monkey (13387, suffix 622) | 59.8 |  |  |  | 59.8 | 58.5 | 59.8 | 59.8 | 53.7 | 69.2 | 71.5 | top |  |
| 14 | Masterwork Girdle of Shadow Protection (10269, suffix 990386) | 53.2 |  |  |  | 53.2 | 58.0 | 53.2 | 50.1 | 46.4 | 55.5 | 44.5 | top |  |
| 14 | Masterwork Girdle of the Monkey (10269, suffix 621) | 57.0 |  |  |  | 57.0 | 55.8 | 57.0 | 57.4 | 51.6 | 67.3 | 71.0 | top |  |
| 14 | Masterwork Girdle of the Monkey (10269, suffix 622) | 57.9 |  |  |  | 57.9 | 56.5 | 57.9 | 58.1 | 52.2 | 67.4 | 69.8 | top |  |
| 15 | Mercurial Girdle of Shadow Protection (10154, suffix 990386) | 52.8 |  |  |  | 52.8 | 57.5 | 52.8 | 49.9 | 46.1 | 55.1 | 44.2 | top |  |
| 15 | Mercurial Girdle of the Monkey (10154, suffix 621) | 56.6 |  |  |  | 56.6 | 55.4 | 56.6 | 57.0 | 51.4 | 67.0 | 70.7 | top |  |
| 15 | Mercurial Girdle of the Monkey (10154, suffix 622) | 57.5 |  |  |  | 57.5 | 56.1 | 57.5 | 57.8 | 52.0 | 67.0 | 69.5 | top |  |
| 16 | Stormpike Mail Girdle (19092) | 58.5 |  |  |  | 58.5 | 58.9 | 58.5 | 58.6 | 52.8 | 67.5 | 69.7 | top, guide |  |
| 17 | Triumphant Girdle of Agility (15683, suffix 362) | 39.3 |  |  |  | 39.3 | 39.6 | 39.3 | 40.0 | 37.0 | 54.2 | 68.3 | top |  |
| 17 | Triumphant Girdle of Shadow Protection (15683, suffix 990386) | 52.4 |  |  |  | 52.4 | 57.1 | 52.4 | 49.5 | 45.8 | 54.8 | 43.9 | top |  |
| 17 | Triumphant Girdle of Stamina (15683, suffix 337) | 56.9 |  |  |  | 56.9 | 54.5 | 56.9 | 55.0 | 48.1 | 56.0 | 45.1 | top |  |
| 17 | Triumphant Girdle of the Beast (15683, suffix 990373) | 56.3 |  |  |  | 56.3 | 54.6 | 56.3 | 55.9 | 49.9 | 62.0 | 60.0 | top |  |
| 17 | Triumphant Girdle of the Monkey (15683, suffix 620) | 55.4 |  |  |  | 55.4 | 54.2 | 55.4 | 55.7 | 50.1 | 65.0 | 67.9 | top |  |
| 18 | Girdle of Beastial Fury (11686) | 44.6 |  |  |  | 44.6 | 45.3 | 44.6 | 47.7 | 37.8 | 59.1 | 67.5 | top |  |
| 19 | Frostbite Girdle (14502) | 50.2 |  |  |  | 50.2 | 49.0 | 50.2 | 52.6 | 47.9 | 62.1 | 67.4 | top |  |
| 20 | Magnificent Belt of the Monkey (15673, suffix 620) | 54.8 |  |  |  | 54.8 | 53.5 | 54.8 | 55.1 | 49.6 | 64.3 | 67.3 | top |  |
| 21 | Serpentine Sash (13118) | 48.5 |  |  |  | 48.5 | 47.2 | 48.5 | 50.9 | 46.4 | 59.9 | 64.8 | top |  |
| 22 | Shadowcraft Belt (16713) | 42.1 |  |  | 3.5 | 45.5 | 44.9 | 45.5 | 48.5 | 43.3 | 57.8 | 63.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Engraved Girdle of the Monkey (10233, suffix 617) | 51.9 |  |  |  | 51.9 | 50.8 | 51.9 | 52.0 | 46.9 | 60.7 | 63.3 | top |  |
| 24 | Broodwatcher's Belt (275620) | 63.0 |  |  |  | 63.0 | 60.6 | 63.0 | 60.8 | 53.6 | 62.0 | 50.4 | top |  |
| 25 | Heavy Scorpid Belt (15082) | 51.5 |  |  |  | 51.5 | 50.4 | 51.5 | 51.8 | 46.5 | 60.4 | 63.0 | top |  |
| 29 | Beaststalker's Belt (16680) | 47.5 |  |  | 3.5 | 51.0 | 51.6 | 51.0 | 51.2 | 45.3 | 59.5 | 61.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Cord of The Five Thunders (227008) | 57.4 |  |  | 3.5 | 60.9 | 60.0 | 60.9 | 58.4 | 53.5 | 59.0 | 53.1 | top |  |
| 37 | Stormseeker's Girdle (272399) | 58.4 |  |  |  | 58.4 | 60.2 | 58.4 | 55.8 | 50.0 | 57.8 | 49.9 | top |  |
| 38 | Sash of The Five Thunders (227010) | 56.5 |  |  | 3.5 | 60.0 | 59.6 | 60.0 | 58.5 | 51.3 | 59.8 | 51.5 | top |  |
| 41 | Highlander's Chain Girdle (20043) | 53.0 |  |  | 5.5 | 58.5 | 55.5 | 58.5 | 56.0 | 51.1 | 56.1 | 50.5 | top |  |
| 42 | Highlander's Mail Girdle (20044) | 53.8 |  |  | 4.5 | 58.2 | 57.5 | 58.2 | 56.0 | 51.2 | 56.5 | 50.8 | top |  |
| 43 | Windseeker's Belt (272410) | 57.9 |  |  |  | 57.9 | 56.6 | 57.9 | 55.0 | 49.1 | 57.4 | 49.7 | top |  |
| 61 | Cadaverous Belt (14636) | 40.5 |  |  | 0.4 | 41.0 | 41.5 | 41.0 | 43.2 | 39.3 | 49.4 | 53.2 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 68 | Cord of Elements (16673) | 43.6 |  |  | 4.3 | 48.0 | 51.1 | 48.0 | 46.0 | 40.2 | 49.0 | 41.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Highlander's Cloth Girdle (20047) | 42.9 |  |  | 4.5 | 47.4 | 45.9 | 47.4 | 45.5 | 42.3 | 45.5 | 42.0 | set partner |  |
| 80 | Highlander's Lizardhide Girdle (20046) | 42.5 |  |  | 4.5 | 46.9 | 46.5 | 46.9 | 45.4 | 41.9 | 45.4 | 41.7 | set partner |  |
| 81 | Highlander's Leather Girdle (20045) | 41.6 |  |  | 4.7 | 46.2 | 43.6 | 46.2 | 44.5 | 41.0 | 44.1 | 40.5 | set partner |  |
| 101 | Wildheart Belt (16716) | 33.3 |  |  | 5.4 | 38.7 | 40.0 | 38.7 | 39.0 | 34.2 | 39.7 | 33.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Dreadmist Belt (16702) | 30.2 |  |  | 4.3 | 34.5 | 36.5 | 34.5 | 35.5 | 31.2 | 36.1 | 30.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Magister's Belt (16685) | 24.7 |  |  | 4.3 | 29.1 | 32.1 | 29.1 | 29.2 | 26.9 | 29.9 | 26.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Devout Belt (16696) | 19.6 |  |  | 4.3 | 24.0 | 26.2 | 24.0 | 24.8 | 21.9 | 25.2 | 22.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (52 of 1975 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warstrife Leggings (11821) | 82.9 |  |  |  | 82.9 | 87.0 | 82.9 | 93.3 | 79.5 | 123.2 | 154.5 | top |  |
| 2 | Sentinel's Chain Leggings (22748) | 105.3 |  |  |  | 105.3 | 126.8 | 105.3 | 107.2 | 98.8 | 130.4 | 150.0 | top, current |  |
| 3 | Legguards of the Chromatic Defier (12903) | 103.6 |  |  |  | 103.6 | 105.2 | 103.6 | 104.3 | 95.8 | 128.0 | 141.6 | top, guide |  |
| 4 | Sentinel's Leather Pants (22749) | 102.7 |  |  |  | 102.7 | 98.8 | 102.7 | 106.5 | 97.7 | 123.3 | 134.3 | top |  |
| 5 | Tristam Legguards (12964) | 86.9 |  |  |  | 86.9 | 90.8 | 86.9 | 91.2 | 83.0 | 111.8 | 129.8 | top, guide |  |
| 6 | Leggings of Freedom and Sorrow (270115) | 75.3 |  |  |  | 75.3 | 76.3 | 75.3 | 82.0 | 67.8 | 107.2 | 129.8 | top |  |
| 7 | Cured Staghide Leggings (276339) | 66.2 |  |  |  | 66.2 | 68.0 | 66.2 | 72.8 | 58.6 | 98.8 | 124.0 | top |  |
| 8 | Spearfisher's Waders (287031) | 63.6 |  |  |  | 63.6 | 69.7 | 63.6 | 66.8 | 62.1 | 90.7 | 117.2 | top |  |
| 9 | Blademaster Leggings (12963) | 42.3 |  |  |  | 42.3 | 73.0 | 42.3 | 51.5 | 50.4 | 75.8 | 115.7 | top |  |
| 10 | Beaststalker's Pants (16678) | 75.8 |  |  | 3.5 | 79.2 | 80.3 | 79.2 | 80.5 | 72.4 | 99.8 | 113.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Leggings of Destruction (18524) | 97.2 |  |  |  | 97.2 | 95.0 | 97.2 | 96.3 | 87.3 | 106.0 | 106.0 | top, guide |  |
| 12 | Savage Gladiator Leggings (11728) | 87.3 |  |  | 2.0 | 89.3 | 87.3 | 89.3 | 89.2 | 80.4 | 102.7 | 105.7 | top |  |
| 13 | Kilt of The Five Thunders (227005) | 76.5 |  |  | 3.5 | 80.0 | 104.8 | 80.0 | 75.8 | 66.5 | 79.3 | 67.9 | top |  |
| 14 | Masterwork Legplates of Agility (10273, suffix 371) | 61.8 |  |  |  | 61.8 | 62.2 | 61.8 | 62.1 | 57.1 | 83.2 | 103.0 | top |  |
| 14 | Masterwork Legplates of Shadow Protection (10273, suffix 990562) | 81.1 |  |  |  | 81.1 | 88.0 | 81.1 | 76.2 | 70.3 | 84.2 | 67.8 | top |  |
| 14 | Masterwork Legplates of Stamina (10273, suffix 345) | 85.5 |  |  |  | 85.5 | 82.2 | 85.5 | 82.1 | 71.8 | 84.0 | 68.0 | top |  |
| 14 | Masterwork Legplates of the Monkey (10273, suffix 638) | 85.5 |  |  |  | 85.5 | 83.7 | 85.5 | 85.2 | 76.5 | 99.2 | 103.0 | top |  |
| 15 | Sentinel's Lizardhide Pants (22750) | 93.8 |  |  |  | 93.8 | 94.5 | 93.8 | 94.5 | 84.2 | 102.9 | 98.0 | top |  |
| 16 | Plaguehound Leggings (18736) | 58.3 |  |  |  | 58.3 | 82.2 | 58.3 | 62.3 | 57.8 | 81.8 | 101.2 | top |  |
| 17 | Unbridled Leggings (18298) | 67.7 |  |  |  | 67.7 | 68.4 | 67.7 | 71.9 | 56.5 | 89.4 | 100.6 | top |  |
| 18 | Mercurial Legguards of Agility (10162, suffix 370) | 60.5 |  |  |  | 60.5 | 60.9 | 60.5 | 60.6 | 55.8 | 81.1 | 100.0 | top |  |
| 18 | Mercurial Legguards of Shadow Protection (10162, suffix 990562) | 80.6 |  |  |  | 80.6 | 87.5 | 80.6 | 75.8 | 69.9 | 83.8 | 67.4 | top |  |
| 18 | Mercurial Legguards of Stamina (10162, suffix 345) | 85.0 |  |  |  | 85.0 | 81.6 | 85.0 | 81.7 | 71.5 | 83.5 | 67.6 | top |  |
| 18 | Mercurial Legguards of the Monkey (10162, suffix 635) | 82.5 |  |  |  | 82.5 | 80.8 | 82.5 | 82.1 | 73.7 | 95.5 | 98.8 | top |  |
| 19 | Triumphant Legplates of Agility (15685, suffix 370) | 60.5 |  |  |  | 60.5 | 60.9 | 60.5 | 60.6 | 55.8 | 81.1 | 100.0 | top |  |
| 19 | Triumphant Legplates of Shadow Protection (15685, suffix 990562) | 80.6 |  |  |  | 80.6 | 87.5 | 80.6 | 75.8 | 69.9 | 83.8 | 67.4 | top |  |
| 19 | Triumphant Legplates of Stamina (15685, suffix 345) | 85.0 |  |  |  | 85.0 | 81.6 | 85.0 | 81.7 | 71.5 | 83.5 | 67.6 | top |  |
| 19 | Triumphant Legplates of the Monkey (15685, suffix 635) | 82.5 |  |  |  | 82.5 | 80.8 | 82.5 | 82.1 | 73.7 | 95.5 | 98.8 | top |  |
| 20 | Shadowcraft Pants (16709) | 62.6 |  |  | 3.5 | 66.0 | 65.2 | 66.0 | 70.5 | 63.2 | 86.9 | 99.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Magnificent Leggings of Agility (15676, suffix 370) | 59.2 |  |  |  | 59.2 | 59.8 | 59.2 | 59.6 | 55.0 | 80.0 | 99.1 | top |  |
| 21 | Magnificent Leggings of Shadow Protection (15676, suffix 990572) | 77.2 |  |  |  | 77.2 | 83.7 | 77.2 | 72.5 | 66.8 | 80.2 | 64.5 | top |  |
| 21 | Magnificent Leggings of Stamina (15676, suffix 344) | 82.2 |  |  |  | 82.2 | 78.9 | 82.2 | 79.0 | 69.0 | 80.8 | 65.3 | top |  |
| 21 | Magnificent Leggings of the Monkey (15676, suffix 635) | 81.3 |  |  |  | 81.3 | 79.6 | 81.3 | 81.0 | 72.8 | 94.3 | 97.8 | top |  |
| 23 | Bloodmail Legguards (14612) | 84.9 |  |  | 2.1 | 87.0 | 87.0 | 87.0 | 85.6 | 77.0 | 95.8 | 94.7 | top |  |
| 24 | Impenetrable Legguards of Stamina (15665, suffix 343) | 80.0 |  |  |  | 80.0 | 76.8 | 80.0 | 76.8 | 67.2 | 78.5 | 63.6 | top |  |
| 24 | Impenetrable Legguards of the Monkey (15665, suffix 632) | 78.3 |  |  |  | 78.3 | 76.7 | 78.3 | 77.9 | 69.9 | 90.5 | 93.7 | top |  |
| 25 | Engraved Leggings of the Monkey (10236, suffix 632) | 77.8 |  |  |  | 77.8 | 76.2 | 77.8 | 77.5 | 69.5 | 90.0 | 93.2 | top |  |
| 27 | Silvermoon Leggings (18378) | 85.0 |  |  |  | 85.0 | 87.5 | 85.0 | 82.5 | 72.5 | 90.1 | 81.5 | top |  |
| 30 | Legplates of The Five Thunders (227020) | 85.5 |  |  | 3.5 | 88.9 | 89.2 | 88.9 | 84.8 | 75.7 | 88.0 | 76.0 | top |  |
| 32 | Cenarion Reservist's Legguards (20702) | 80.0 |  |  |  | 80.0 | 78.5 | 80.0 | 76.0 | 68.8 | 88.3 | 87.5 | top |  |
| 34 | Legplates of the Chromatic Defier (12945) | 83.8 |  |  |  | 83.8 | 86.4 | 83.8 | 79.7 | 69.2 | 84.7 | 71.0 | top |  |
| 36 | Maelstrom Leggings (14522) | 83.5 |  |  |  | 83.5 | 83.8 | 83.5 | 80.5 | 70.0 | 83.2 | 69.4 | top |  |
| 45 | Leggings of The Five Thunders (227012) | 77.6 |  |  | 3.5 | 81.0 | 81.5 | 81.0 | 77.8 | 67.0 | 81.1 | 68.3 | top |  |
| 62 | Stormshroud Pants (15057) | 36.0 |  |  | 0.1 | 36.1 | 37.1 | 36.1 | 40.1 | 39.5 | 50.9 | 72.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 66 | Kilt of Elements (16668) | 63.1 |  |  | 4.3 | 67.5 | 70.7 | 67.5 | 64.0 | 54.6 | 68.5 | 57.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Cadaverous Leggings (14638) | 58.8 |  |  | 0.4 | 59.1 | 59.0 | 59.1 | 61.0 | 55.0 | 67.4 | 68.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 88 | Defias Enforcer's Legguards (276746) | 33.7 |  |  |  | 33.7 | 58.6 | 33.7 | 36.1 | 32.9 | 49.0 | 63.7 | unvalued: set not in the sim |  |
| 90 | Magister's Leggings (16687) | 36.5 |  |  | 4.3 | 40.8 | 63.3 | 40.8 | 42.4 | 35.9 | 43.0 | 35.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Wildheart Kilt (16719) | 52.9 |  |  | 5.4 | 58.3 | 58.6 | 58.3 | 58.3 | 51.0 | 59.7 | 50.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Dreadmist Leggings (16699) | 42.8 |  |  | 4.3 | 47.1 | 47.6 | 47.1 | 48.9 | 41.8 | 49.4 | 40.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | The Postmaster's Trousers (13389) | 39.7 |  |  | 2.6 | 42.3 | 43.9 | 42.3 | 43.5 | 37.8 | 44.0 | 37.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 132 | Devout Skirt (16694) | 37.3 |  |  | 4.3 | 41.6 | 42.5 | 41.6 | 43.4 | 36.6 | 44.0 | 36.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (48 of 1645 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ash Covered Boots (18716) | 59.8 |  |  |  | 59.8 | 63.9 | 59.8 | 68.8 | 61.5 | 95.0 | 126.2 | top |  |
| 2 | Wind Dancer Boots (13260) | 48.9 |  |  |  | 48.9 | 53.3 | 48.9 | 53.8 | 48.1 | 76.2 | 101.5 | top |  |
| 3 | Boots of Ferocity (22472) | 58.2 |  |  |  | 58.2 | 58.8 | 58.2 | 62.5 | 51.6 | 80.0 | 94.4 | top |  |
| 4 | Beaststalker's Boots (16675) | 63.5 |  |  | 3.5 | 67.0 | 66.8 | 67.0 | 67.6 | 61.8 | 82.7 | 93.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Highlander's Chain Greaves (20050) | 73.8 |  |  | 5.5 | 79.2 | 78.7 | 79.2 | 79.0 | 71.6 | 90.2 | 92.5 | top, current |  |
| 6 | Highlander's Mail Greaves (20051) | 73.8 |  |  | 4.5 | 78.2 | 77.6 | 78.2 | 78.0 | 70.5 | 89.2 | 91.4 | top |  |
| 7 | Drudge Boots (21532) | 75.0 |  |  |  | 75.0 | 73.0 | 75.0 | 76.0 | 69.7 | 88.3 | 91.3 | top |  |
| 8 | Timmy's Galoshes (13402) | 66.9 |  |  |  | 66.9 | 67.2 | 66.9 | 67.2 | 60.9 | 80.3 | 87.3 | top, guide |  |
| 9 | Bloodmail Boots (14616) | 60.0 |  |  | 2.1 | 62.1 | 86.3 | 62.1 | 60.5 | 54.3 | 67.8 | 66.7 | top |  |
| 10 | Flame Walkers (18047) | 56.4 |  |  |  | 56.4 | 59.8 | 56.4 | 59.2 | 52.8 | 72.7 | 85.0 | top |  |
| 11 | Swiftdart Battleboots (13284) | 65.1 |  |  |  | 65.1 | 65.4 | 65.1 | 65.3 | 59.1 | 77.8 | 84.0 | top, guide |  |
| 12 | Savage Gladiator Greaves (11731) | 66.0 |  |  | 2.0 | 68.0 | 66.7 | 68.0 | 67.9 | 61.4 | 79.2 | 83.0 | top, guide |  |
| 13 | Ravasaur Hide Footpads (279905) | 57.1 |  |  |  | 57.1 | 59.1 | 57.1 | 60.6 | 48.4 | 74.3 | 82.9 | top |  |
| 14 | Mongoose Boots (18506) | 48.6 |  |  |  | 48.6 | 48.2 | 48.6 | 51.8 | 47.9 | 66.7 | 80.7 | top |  |
| 15 | Octoclaw Chain Boots (280017) | 72.2 |  |  |  | 72.2 | 72.3 | 72.2 | 71.5 | 64.0 | 80.2 | 79.0 | top |  |
| 16 | Fleetfoot Greaves (11627) | 55.0 |  |  |  | 55.0 | 55.4 | 55.0 | 55.4 | 50.5 | 69.2 | 79.3 | top |  |
| 17 | Shadowcraft Boots (16711) | 46.5 |  |  | 3.5 | 49.9 | 56.6 | 49.9 | 52.7 | 48.9 | 66.3 | 78.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Windreaver Greaves (13967) | 49.0 |  |  |  | 49.0 | 73.8 | 49.0 | 48.6 | 44.5 | 63.6 | 76.5 | top |  |
| 19 | Masterwork Boots of Agility (10270, suffix 363) | 46.6 |  |  |  | 46.6 | 47.0 | 46.6 | 46.6 | 42.8 | 62.0 | 76.1 | top |  |
| 19 | Masterwork Boots of Shadow Protection (10270, suffix 990365) | 61.1 |  |  |  | 61.1 | 66.2 | 61.1 | 57.4 | 52.9 | 63.4 | 51.1 | top |  |
| 19 | Masterwork Boots of Stamina (10270, suffix 338) | 65.0 |  |  |  | 65.0 | 62.5 | 65.0 | 62.4 | 54.5 | 63.9 | 51.8 | top |  |
| 19 | Masterwork Boots of the Monkey (10270, suffix 622) | 63.6 |  |  |  | 63.6 | 62.2 | 63.6 | 63.0 | 56.5 | 72.8 | 74.5 | top |  |
| 20 | Triumphant Sabatons of Agility (15678, suffix 363) | 46.6 |  |  |  | 46.6 | 47.0 | 46.6 | 46.6 | 42.8 | 62.0 | 76.1 | top |  |
| 20 | Triumphant Sabatons of Shadow Protection (15678, suffix 990365) | 61.1 |  |  |  | 61.1 | 66.2 | 61.1 | 57.4 | 52.9 | 63.4 | 51.1 | top |  |
| 20 | Triumphant Sabatons of Stamina (15678, suffix 338) | 65.0 |  |  |  | 65.0 | 62.5 | 65.0 | 62.4 | 54.5 | 63.9 | 51.8 | top |  |
| 20 | Triumphant Sabatons of the Monkey (15678, suffix 622) | 63.6 |  |  |  | 63.6 | 62.2 | 63.6 | 63.0 | 56.5 | 72.8 | 74.5 | top |  |
| 21 | Highlander's Leather Boots (20052) | 61.4 |  |  | 4.7 | 66.0 | 64.3 | 66.0 | 66.5 | 60.1 | 74.8 | 75.7 | top |  |
| 22 | Greaves of Withering Despair (22240) | 51.4 |  |  |  | 51.4 | 75.6 | 51.4 | 48.3 | 42.9 | 50.4 | 42.9 | top |  |
| 24 | Mercurial Greaves of Stamina (10155, suffix 338) | 64.2 |  |  |  | 64.2 | 61.7 | 64.2 | 61.7 | 54.0 | 63.1 | 51.1 | top |  |
| 24 | Mercurial Greaves of the Monkey (10155, suffix 622) | 62.8 |  |  |  | 62.8 | 61.4 | 62.8 | 62.4 | 55.9 | 72.1 | 73.9 | top |  |
| 25 | Shadowy Mail Greaves (18694) | 73.0 |  |  |  | 73.0 | 75.5 | 73.0 | 69.6 | 63.0 | 74.2 | 60.1 | top |  |
| 29 | Dawn Treaders (19052) | 58.0 |  |  |  | 58.0 | 56.3 | 58.0 | 60.3 | 54.6 | 69.3 | 72.2 | top |  |
| 35 | Highlander's Lizardhide Boots (20053) | 60.4 |  |  | 4.5 | 64.8 | 64.0 | 64.8 | 64.7 | 58.4 | 70.7 | 68.2 | top |  |
| 36 | Slippers of The Five Thunders (227007) | 66.0 |  |  | 3.5 | 69.5 | 70.4 | 69.5 | 66.6 | 58.5 | 69.3 | 59.5 | top |  |
| 37 | Treads of The Five Thunders (227023) | 66.8 |  |  | 3.5 | 70.2 | 70.2 | 70.2 | 67.7 | 59.5 | 70.3 | 59.8 | top |  |
| 40 | Heavy Timbermaw Boots (19048) | 69.3 |  |  |  | 69.3 | 66.7 | 69.3 | 66.5 | 58.3 | 68.0 | 55.6 | top |  |
| 42 | Odious Greaves (18379) | 67.5 |  |  |  | 67.5 | 66.3 | 67.5 | 64.7 | 57.0 | 66.4 | 55.1 | top |  |
| 51 | Greaves of The Five Thunders (227015) | 59.4 |  |  | 3.5 | 62.9 | 63.3 | 62.9 | 61.1 | 51.5 | 63.9 | 53.1 | top |  |
| 70 | Highlander's Cloth Boots (20054) | 53.7 |  |  | 4.5 | 58.1 | 57.5 | 58.1 | 56.5 | 50.7 | 57.6 | 48.6 | set partner |  |
| 75 | Boots of Elements (16670) | 43.1 |  |  | 4.3 | 47.5 | 48.0 | 47.5 | 46.1 | 40.1 | 54.6 | 57.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Cadaverous Walkers (14641) | 56.5 |  |  | 0.4 | 56.9 | 54.5 | 56.9 | 55.7 | 49.0 | 56.2 | 45.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 95 | Dreadmist Sandals (16704) | 40.8 |  |  | 4.3 | 45.1 | 44.4 | 45.1 | 46.3 | 40.5 | 46.2 | 37.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Defias Enforcer's Prowlers (287021) | 43.4 |  |  |  | 43.4 | 41.5 | 43.4 | 42.9 | 37.9 | 43.0 | 34.9 | unvalued: set not in the sim |  |
| 110 | Wildheart Boots (16715) | 35.8 |  |  | 5.4 | 41.1 | 41.4 | 41.1 | 41.5 | 35.3 | 42.4 | 35.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | The Postmaster's Treads (13391) | 38.2 |  |  | 2.6 | 40.8 | 41.4 | 40.8 | 41.6 | 36.9 | 41.7 | 34.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 130 | Devout Sandals (16691) | 26.9 |  |  | 4.3 | 31.2 | 31.8 | 31.2 | 32.5 | 27.4 | 33.0 | 27.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Magister's Boots (16682) | 26.1 |  |  | 4.3 | 30.4 | 31.7 | 30.4 | 31.4 | 27.1 | 31.9 | 27.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Stormcloth Boots (10039) | 30.4 |  |  |  | 30.4 | 29.8 | 30.4 | 30.1 | 27.4 | 30.2 | 25.6 | unvalued: set not in the sim |  |

## finger (55 of 961 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drakeclaw Band of Eluding (10795, suffix 1769) | 20.8 |  |  |  | 20.8 | 26.6 | 20.8 | 30.5 | 26.6 | 54.9 | 91.2 | top, current |  |
| 1 | Drakeclaw Band of Stamina (10795, suffix 287) | 32.4 |  |  |  | 32.4 | 32.0 | 32.4 | 35.9 | 28.6 | 42.5 | 45.6 | top |  |
| 1 | Drakeclaw Band of the Monkey (10795, suffix 610) | 31.1 |  |  |  | 31.1 | 31.6 | 31.1 | 36.0 | 29.8 | 48.4 | 61.2 | top |  |
| 2 | Ring of Awareness (272409) | 35.4 |  |  |  | 35.4 | 37.1 | 35.4 | 41.5 | 30.0 | 57.8 | 74.5 | top |  |
| 3 | Prismatic Band of Eluding (12017, suffix 1773) | 14.1 |  |  |  | 14.1 | 18.6 | 14.1 | 21.7 | 22.0 | 39.2 | 67.2 | top |  |
| 3 | Prismatic Band of the Defender (12017, suffix 990423) | 29.4 |  |  |  | 29.4 | 29.5 | 29.4 | 32.5 | 25.9 | 39.4 | 43.8 | top |  |
| 3 | Prismatic Band of the Monkey (12017, suffix 613) | 26.1 |  |  |  | 26.1 | 25.2 | 26.1 | 29.0 | 26.6 | 34.5 | 38.6 | top |  |
| 4 | Jungle Ring of Eluding (12016, suffix 1770) | 13.3 |  |  |  | 13.3 | 17.8 | 13.3 | 20.7 | 21.1 | 37.6 | 64.8 | top |  |
| 4 | Jungle Ring of the Defender (12016, suffix 990424) | 27.7 |  |  |  | 27.7 | 27.9 | 27.7 | 30.8 | 24.4 | 37.7 | 42.5 | top |  |
| 4 | Jungle Ring of the Monkey (12016, suffix 611) | 24.4 |  |  |  | 24.4 | 23.7 | 24.4 | 27.2 | 25.1 | 32.8 | 37.4 | top |  |
| 5 | Band of the Steadfast Hero (22331) | 34.7 |  |  |  | 34.7 | 35.6 | 34.7 | 39.9 | 30.0 | 52.3 | 63.6 | top |  |
| 6 | Dark Iron Ring of Eluding (11945, suffix 1766) | 12.6 |  |  |  | 12.6 | 17.0 | 12.6 | 19.8 | 20.1 | 36.0 | 62.4 | top |  |
| 7 | Arctic Ring of Eluding (12014, suffix 1766) | 12.6 |  |  |  | 12.6 | 17.0 | 12.6 | 19.8 | 20.1 | 36.0 | 62.4 | top |  |
| 8 | Swamp Ring of Eluding (12015, suffix 1767) | 12.6 |  |  |  | 12.6 | 17.0 | 12.6 | 19.8 | 20.1 | 36.0 | 62.4 | top |  |
| 9 | Ezra's Seal of Authenticity (276396) | 31.3 |  |  |  | 31.3 | 33.0 | 31.3 | 37.0 | 31.6 | 48.1 | 60.5 | top |  |
| 10 | Ring of Demonic Potency (18315) | 29.6 |  |  |  | 29.6 | 30.9 | 29.6 | 34.5 | 25.1 | 47.0 | 59.0 | top |  |
| 11 | Jasper Link of Eluding (11978, suffix 1760) | 10.9 |  |  |  | 10.9 | 15.3 | 10.9 | 17.8 | 18.1 | 32.9 | 57.5 | top |  |
| 11 | Jasper Link of the Defender (11978, suffix 990244) | 25.7 |  |  |  | 25.7 | 26.1 | 25.7 | 28.8 | 22.6 | 35.7 | 40.9 | top |  |
| 12 | Peridot Circle of Eluding (11979, suffix 1760) | 10.9 |  |  |  | 10.9 | 15.3 | 10.9 | 17.8 | 18.1 | 32.9 | 57.5 | top |  |
| 12 | Peridot Circle of the Defender (11979, suffix 990424) | 27.7 |  |  |  | 27.7 | 27.9 | 27.7 | 30.8 | 24.4 | 37.7 | 42.5 | top |  |
| 12 | Peridot Circle of the Monkey (11979, suffix 611) | 24.4 |  |  |  | 24.4 | 23.7 | 24.4 | 27.2 | 25.1 | 32.8 | 37.4 | top |  |
| 13 | Opal Ring of Eluding (11980, suffix 1760) | 10.9 |  |  |  | 10.9 | 15.3 | 10.9 | 17.8 | 18.1 | 32.9 | 57.5 | top |  |
| 13 | Opal Ring of the Defender (11980, suffix 990423) | 29.4 |  |  |  | 29.4 | 29.5 | 29.4 | 32.5 | 25.9 | 39.4 | 43.8 | top |  |
| 13 | Opal Ring of the Monkey (11980, suffix 614) | 26.9 |  |  |  | 26.9 | 26.1 | 26.9 | 30.0 | 27.6 | 36.1 | 41.1 | top |  |
| 14 | Quicksilver Ring of Eluding (11991, suffix 1760) | 10.9 |  |  |  | 10.9 | 15.3 | 10.9 | 17.8 | 18.1 | 32.9 | 57.5 | top |  |
| 15 | Vermilion Band of Eluding (11992, suffix 1760) | 10.9 |  |  |  | 10.9 | 15.3 | 10.9 | 17.8 | 18.1 | 32.9 | 57.5 | top |  |
| 15 | Vermilion Band of the Defender (11992, suffix 990424) | 27.7 |  |  |  | 27.7 | 27.9 | 27.7 | 30.8 | 24.4 | 37.7 | 42.5 | top |  |
| 16 | Obsidian Band of Eluding (12004, suffix 1760) | 10.9 |  |  |  | 10.9 | 15.3 | 10.9 | 17.8 | 18.1 | 32.9 | 57.5 | top |  |
| 16 | Obsidian Band of the Defender (12004, suffix 990244) | 25.7 |  |  |  | 25.7 | 26.1 | 25.7 | 28.8 | 22.6 | 35.7 | 40.9 | top |  |
| 17 | Granite Ring of Eluding (12005, suffix 1760) | 10.9 |  |  |  | 10.9 | 15.3 | 10.9 | 17.8 | 18.1 | 32.9 | 57.5 | top |  |
| 17 | Granite Ring of the Defender (12005, suffix 990424) | 27.7 |  |  |  | 27.7 | 27.9 | 27.7 | 30.8 | 24.4 | 37.7 | 42.5 | top |  |
| 17 | Granite Ring of the Monkey (12005, suffix 611) | 24.4 |  |  |  | 24.4 | 23.7 | 24.4 | 27.2 | 25.1 | 32.8 | 37.4 | top |  |
| 18 | Sardonyx Knuckle of Eluding (11976, suffix 1757) | 10.2 |  |  |  | 10.2 | 14.6 | 10.2 | 16.8 | 17.1 | 31.3 | 55.0 | top |  |
| 22 | Onyx Ring of Eluding (12001, suffix 1757) | 10.2 |  |  |  | 10.2 | 14.6 | 10.2 | 16.8 | 17.1 | 31.3 | 55.0 | top |  |
| 23 | Marble Circle of Eluding (12002, suffix 1757) | 10.2 |  |  |  | 10.2 | 14.6 | 10.2 | 16.8 | 17.1 | 31.3 | 55.0 | top |  |
| 24 | Naglering (11669) | 33.8 | 0.2 |  |  | 34.0 | 34.5 | 34.0 | 36.5 | 28.4 | 46.0 | 52.5 | top |  |
| 25 | Innervating Band (18701) | 26.8 |  |  |  | 26.8 | 26.2 | 26.8 | 30.4 | 28.4 | 39.1 | 48.3 | top |  |
| 26 | Cutthroat's Signet (272408) | 24.3 |  |  |  | 24.3 | 48.0 | 24.3 | 27.8 | 25.9 | 35.9 | 44.5 | top, current |  |
| 27 | Don Julio's Band (19325) | 23.6 |  |  |  | 23.6 | 45.0 | 23.6 | 24.9 | 23.4 | 22.8 | 20.5 | top |  |
| 28 | Venomvessel Ring (280015) | 18.4 |  |  |  | 18.4 | 43.8 | 18.4 | 19.9 | 16.6 | 19.4 | 14.4 | top |  |
| 29 | Myrmidon's Signet (2246) | 36.5 |  |  |  | 36.5 | 34.8 | 36.5 | 39.5 | 35.8 | 43.0 | 42.2 | top, guide |  |
| 30 | Protector's Band (19514) | 24.9 |  |  |  | 24.9 | 24.3 | 24.9 | 28.0 | 26.1 | 34.5 | 40.8 | top |  |
| 32 | Rune Band of Wizardry (22339) | 16.9 |  |  |  | 16.9 | 39.7 | 16.9 | 16.8 | 15.2 | 16.4 | 13.9 | top |  |
| 35 | Band of Flesh (13373) | 35.6 |  |  |  | 35.6 | 34.0 | 35.6 | 36.9 | 32.9 | 38.4 | 34.0 | top |  |
| 37 | Ouroboros Ring (260216) | 36.4 |  |  |  | 36.4 | 34.8 | 36.4 | 35.7 | 31.4 | 36.2 | 29.5 | top |  |
| 38 | Blackstone Ring (17713) | 12.2 |  |  |  | 12.2 | 35.5 | 12.2 | 12.8 | 11.4 | 12.3 | 9.9 | top |  |
| 39 | Ring of Protection (15855) | 34.5 |  |  |  | 34.5 | 33.4 | 34.5 | 32.4 | 28.3 | 33.6 | 27.6 | top |  |
| 41 | Channeler's Ring (272406) | 6.8 |  |  |  | 6.8 | 32.8 | 6.8 | 7.1 | 7.0 | 7.2 | 7.2 | top |  |
| 43 | Tarnished Elven Ring (18500) | 9.3 |  |  |  | 9.3 | 32.5 | 9.3 | 10.6 | 10.2 | 16.5 | 25.4 | top |  |
| 46 | Theramore Signet (271908) | 28.4 |  |  |  | 28.4 | 26.7 | 28.4 | 29.9 | 26.5 | 28.9 | 22.4 | top |  |
| 47 | Magus Ring (13283) | 16.6 |  |  |  | 16.6 | 29.4 | 16.6 | 18.1 | 15.5 | 17.9 | 14.2 | top |  |
| 49 | Militant's Band (271913) | 26.6 |  |  |  | 26.6 | 24.9 | 26.6 | 28.6 | 24.2 | 27.9 | 20.3 | top |  |
| 51 | Don Mauricio's Band of Domination (22433) | 25.8 |  |  |  | 25.8 | 23.4 | 25.8 | 26.8 | 25.3 | 24.9 | 22.6 | top |  |
| 80 | The Postmaster's Seal (13392) | 15.2 |  |  | 2.6 | 17.8 | 17.9 | 17.8 | 19.2 | 16.4 | 19.1 | 15.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 127 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (59 of 110 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stormpike Insignia Rank 6 (17904) | 14.1 |  |  |  | 14.1 | 22.6 | 14.1 | 25.6 | 26.4 | 49.8 | 90.5 | top, current: unmodelled use |  |
| 2 | Defender's Grip Stabilizer (272440) | 24.1 |  |  |  | 24.1 | 28.4 | 24.1 | 31.7 | 18.1 | 55.9 | 85.5 | top, guide |  |
| 3 | The Lion Horn of Stormwind (14557) | 14.8 |  |  |  | 14.8 | 17.5 | 14.8 | 19.5 | 11.2 | 34.4 | 52.6 | top |  |
| 4 | Smotts' Compass (4130) | 7.0 |  |  |  | 7.0 | 11.3 | 7.0 | 12.8 | 13.2 | 24.9 | 45.2 | top |  |
| 5 | Mark of Tyranny (13966) | 7.0 |  |  |  | 7.0 | 11.3 | 7.0 | 12.8 | 13.2 | 24.9 | 45.2 | top, guide |  |
| 6 | Stormpike Insignia Rank 3 (17901) | 7.0 |  |  |  | 7.0 | 11.3 | 7.0 | 12.8 | 13.2 | 24.9 | 45.2 | top, unvalued: unmodelled use |  |
| 7 | Stormpike Insignia Rank 4 (17902) | 7.0 |  |  |  | 7.0 | 11.3 | 7.0 | 12.8 | 13.2 | 24.9 | 45.2 | top, unvalued: unmodelled use |  |
| 8 | Stormpike Insignia Rank 5 (17903) | 7.0 |  |  |  | 7.0 | 11.3 | 7.0 | 12.8 | 13.2 | 24.9 | 45.2 | top, unvalued: unmodelled use |  |
| 9 | Arena Grand Master (19024) | 7.0 |  |  |  | 7.0 | 11.3 | 7.0 | 12.8 | 13.2 | 24.9 | 45.2 | top, unvalued: unmodelled use |  |
| 10 | Fingerbreaker Stamp (276743) | 11.2 |  |  |  | 11.2 | 13.1 | 11.2 | 14.7 | 8.4 | 25.8 | 39.5 | top |  |
| 11 | Adaptive Combat Assistant (272437) | 18.6 | 6.2 |  |  | 24.9 | 37.0 | 24.9 | 30.1 | 15.9 | 19.6 | 24.6 | top |  |
| 12 | Demon's Blood (10779) | 15.8 |  |  |  | 15.8 | 24.4 | 15.8 | 17.4 | 15.3 | 29.4 | 35.3 | top |  |
| 13 | Force of Will (11810) | 7.5 | 2.3 |  |  | 9.8 | 11.1 | 9.8 | 12.1 | 7.9 | 19.5 | 28.6 | top |  |
| 14 | Smolderweb's Eye (13213) | 1.2 |  |  |  | 1.2 | 25.2 | 1.2 | 0.8 | 1.0 | 1.1 | 0.8 | top |  |
| 15 | Cannonball Runner (13382) | 0.0 | 9.9 |  |  | 9.9 | 21.9 | 9.9 | 9.9 | 9.9 | 9.9 | 9.9 | top |  |
| 16 | Volunteer's Lucky Seal (271906) | 20.4 |  |  |  | 20.4 | 20.9 | 20.4 | 20.6 | 18.9 | 21.2 | 16.4 | top |  |
| 17 | Ultra-Flash Shadow Reflector (18639) | 11.1 |  |  |  | 11.1 | 20.9 | 11.1 | 10.2 | 12.9 | 16.2 | 12.0 | top, unvalued: unmodelled use |  |
| 18 | Parachute-Priest Pager (274761) | 11.1 |  |  |  | 11.1 | 20.9 | 11.1 | 10.2 | 12.9 | 16.2 | 12.0 | top |  |
| 19 | Sayaad Charm (284231) | 11.1 |  |  |  | 11.1 | 20.9 | 11.1 | 10.2 | 12.9 | 16.2 | 12.0 | top |  |
| 20 | Talisman of Arathor (20071) | 19.9 |  |  |  | 19.9 | 18.6 | 19.9 | 20.9 | 18.4 | 20.2 | 15.4 | top, unvalued: unmodelled use |  |
| 21 | Darkmoon Card: Heroism (19287) | 0.0 | 20.9 |  |  | 20.9 | 20.9 | 20.9 | 20.9 | 20.9 | 20.9 | 20.9 | top |  |
| 22 | Enriched Seal (271903) | 16.6 |  |  |  | 16.6 | 15.5 | 16.6 | 18.4 | 14.9 | 17.9 | 12.5 | top |  |
| 23 | Cleansed Vilebranch Medallion (270275) | 1.6 |  |  |  | 1.6 | 18.4 | 1.6 | 1.6 | 1.6 | 1.6 | 1.6 | top |  |
| 24 | Scalding Flamehoof (280074) | 11.9 |  |  |  | 11.9 | 12.1 | 11.9 | 13.6 | 12.1 | 15.9 | 17.4 | top |  |
| 25 | Talisman of Arathor (21117) | 16.6 |  |  |  | 16.6 | 15.6 | 16.6 | 17.4 | 15.3 | 16.9 | 12.8 | top, unvalued: unmodelled use |  |
| 26 | Mushgog's Crown of Thorns (277558) | 8.3 |  |  |  | 8.3 | 15.7 | 8.3 | 7.7 | 9.7 | 12.2 | 9.0 | top |  |
| 27 | Guardian Talisman (1490) | 14.9 |  |  |  | 14.9 | 14.0 | 14.9 | 15.7 | 13.8 | 15.2 | 11.6 | top |  |
| 28 | Chained Essence of Eranikus (10455) | 0.0 | 15.1 |  |  | 15.1 | 15.1 | 15.1 | 15.1 | 15.1 | 15.1 | 15.1 | top, guide |  |
| 29 | Hand of Justice (11815) | 1.3 | 11.9 |  |  | 13.3 | 13.2 | 13.3 | 13.4 | 13.3 | 13.3 | 13.3 | top |  |
| 30 | Infernal Lasso (219345) | 2.6 | 7.5 |  |  | 10.1 | 10.3 | 10.1 | 10.1 | 10.1 | 10.1 | 10.1 | top |  |
| 51 | Vigilance Charm (18370) | 2.5 |  |  |  | 2.5 | 2.5 | 2.5 | 2.7 | 2.6 | 2.9 | 3.0 | guide |  |
| 52 | Heart of Noxxion (17744) | 2.9 |  |  |  | 2.9 | 2.9 | 2.9 | 2.0 | 2.4 | 2.8 | 2.1 | unvalued: unmodelled use |  |
| 54 | Flamebreak Talisman (280071) | 0.0 | 1.6 |  |  | 1.6 | 2.0 | 1.6 | 2.5 | 1.6 | 1.6 | 1.6 | current |  |
| 59 | Ankh of Life (1713) | 0.1 |  |  |  | 0.1 | 0.2 | 0.1 | 1.1 | -0.5 | 1.2 | 0.3 | unvalued: unmodelled use |  |
| 60 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.5 | 0.0 | 1.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Thunderbrew's Boot Flask (744) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | 0.8 | -0.3 | 0.8 | 0.2 | unvalued: unmodelled use |  |
| 66 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (41 of 577 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 185.3 |  |  | 185.3 | 185.3 | 185.3 | 185.3 | 185.3 | 185.3 | 185.3 | top, current |  |
| 2 | Well Balanced Axe (18347) | 23.6 |  | 49.3 |  | 72.9 | 72.2 | 72.9 | 75.8 | 73.8 | 82.0 | 87.8 | top |  |
| 3 | Lefty's Brass Knuckle (22317) | 11.4 |  | 50.3 |  | 61.7 | 62.0 | 61.7 | 64.3 | 64.0 | 71.7 | 82.0 | top |  |
| 4 | Bone Slicing Hatchet (18737) | 18.5 |  | 43.5 |  | 62.0 | 61.9 | 62.0 | 65.0 | 63.9 | 72.7 | 81.8 | top |  |
| 5 | Bagh Nakh (250618) | 18.5 |  | 32.9 |  | 51.4 | 51.2 | 51.4 | 54.4 | 53.2 | 62.0 | 71.1 | top |  |
| 6 | Scarlet Kris (5267) | 24.4 |  | 31.6 |  | 56.1 | 55.4 | 56.1 | 59.0 | 56.8 | 64.5 | 69.0 | top |  |
| 7 | Sentinel's Blade (19546) | 18.5 |  | 30.1 |  | 48.5 | 48.4 | 48.5 | 51.6 | 50.4 | 59.2 | 68.3 | top |  |
| 8 | Mastersmith's Hammer (18048) | 39.0 |  | 4.4 |  | 43.5 | 68.0 | 43.5 | 43.5 | 41.7 | 43.6 | 39.7 | top |  |
| 9 | Axe of Rin'ji (13014) | 22.2 |  | 39.4 |  | 61.6 | 60.6 | 61.6 | 63.5 | 61.2 | 66.0 | 65.8 | top |  |
| 10 | Hedgecutter (18498) | 19.6 | 0.8 | 44.3 |  | 64.7 | 63.5 | 64.7 | 65.7 | 63.4 | 65.2 | 60.8 | top |  |
| 11 | Hand of Edward the Odd (2243) | 33.2 | 0.1 | 28.5 |  | 61.8 | 65.7 | 61.8 | 62.1 | 60.9 | 63.1 | 62.5 | top, guide |  |
| 12 | Sageclaw (20070) | 51.7 |  | 12.9 |  | 64.7 | 64.2 | 64.7 | 64.2 | 62.9 | 63.5 | 61.6 | top |  |
| 13 | Demon's Claw of the Champion (15240, suffix 990241) | 21.8 |  | 29.9 |  | 51.6 | 51.6 | 51.6 | 54.1 | 49.1 | 59.3 | 62.6 | top |  |
| 13 | Demon's Claw of the Channeler (15240, suffix 990630) | 33.8 |  | 29.9 |  | 63.6 | 64.0 | 63.6 | 64.2 | 61.8 | 64.4 | 60.4 | top |  |
| 14 | Felstone Reaver of the Channeler (15239, suffix 990622) | 30.5 |  | 31.6 |  | 62.0 | 62.5 | 62.0 | 62.6 | 60.4 | 62.8 | 59.2 | top |  |
| 14 | Felstone Reaver of the Defender (15239, suffix 990169) | 20.2 |  | 31.6 |  | 51.8 | 52.0 | 51.8 | 54.0 | 49.3 | 59.2 | 62.9 | top |  |
| 15 | Blesswind Hammer of the Channeler (15229, suffix 990614) | 29.1 |  | 32.6 |  | 61.9 | 62.1 | 61.9 | 62.4 | 60.2 | 62.5 | 59.0 | top |  |
| 15 | Blesswind Hammer of the Defender (15229, suffix 990177) | 18.6 |  | 32.6 |  | 51.2 | 51.5 | 51.2 | 53.5 | 48.9 | 58.7 | 62.8 | top |  |
| 16 | Ironfoe (11684) | 0.0 | 25.9 | 34.7 |  | 60.5 | 60.5 | 60.5 | 60.5 | 60.5 | 60.5 | 60.5 | top, guide |  |
| 17 | Bloodfist (11744) | 11.3 | 6.0 | 41.2 |  | 58.5 | 57.8 | 58.5 | 59.0 | 57.8 | 58.6 | 56.2 | top |  |
| 18 | Electrified Dagger (19100) | 7.8 | 3.0 | 31.2 |  | 42.0 | 42.4 | 42.0 | 44.1 | 44.0 | 50.2 | 58.7 | top |  |
| 19 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 21.8 |  | 24.1 |  | 45.9 | 45.9 | 45.9 | 48.4 | 43.4 | 53.5 | 56.9 | top |  |
| 19 | Bloodstrike Dagger of the Channeler (15247, suffix 990630) | 33.8 |  | 24.1 |  | 57.9 | 58.3 | 57.9 | 58.5 | 56.0 | 58.6 | 54.6 | top |  |
| 20 | King Mosh's Tooth (286613) | 10.1 |  | 29.4 |  | 39.5 | 39.8 | 39.5 | 41.9 | 41.6 | 48.5 | 57.8 | top |  |
| 21 | Tooth of the Matriarch (280021) | 12.2 |  | 29.0 |  | 41.2 | 40.8 | 41.2 | 43.0 | 43.4 | 48.8 | 57.8 | top |  |
| 22 | Serathil (13015) | 15.3 |  | 42.1 |  | 57.4 | 57.2 | 57.4 | 55.7 | 54.0 | 57.0 | 55.5 | top |  |
| 23 | Dire Nail of Agility (10828, suffix 173) | 12.2 |  | 24.9 |  | 37.1 | 39.9 | 37.1 | 39.3 | 39.9 | 48.1 | 57.2 | top |  |
| 24 | Hurley's Tankard (18044) | 23.9 |  | 28.8 |  | 52.6 | 51.5 | 52.6 | 54.8 | 51.9 | 57.2 | 56.5 | top |  |
| 25 | Shadowblade (2163) | 3.9 | 5.3 | 23.5 |  | 32.8 | 57.0 | 32.8 | 33.8 | 33.8 | 36.9 | 41.1 | top |  |
| 27 | Fist of Stone (17733) | 18.4 |  | 37.1 |  | 55.5 | 54.3 | 55.5 | 56.7 | 53.8 | 56.1 | 51.4 | top, unvalued: unmodelled chance on hit |  |
| 28 | Timeworn Mace (18376) | 26.6 |  | 29.9 |  | 56.4 | 55.1 | 56.4 | 56.5 | 53.4 | 56.5 | 51.4 | top |  |
| 31 | Demon Blade of the Channeler (15246, suffix 990622) | 30.5 |  | 21.5 |  | 52.0 | 52.4 | 52.0 | 52.5 | 50.3 | 52.7 | 49.1 | top |  |
| 47 | Fist of the Damned (10804) | 3.7 |  | 35.4 |  | 39.1 | 39.8 | 39.1 | 40.2 | 38.2 | 44.0 | 48.5 | unvalued: unmodelled chance on hit |  |
| 62 | Masterwork Stormhammer (12794) | 0.0 | -0.4 | 43.2 |  | 42.8 | 42.8 | 42.8 | 42.8 | 42.8 | 42.8 | 42.8 | guide |  |
| 75 | Hurd Smasher (13198) | 0.0 |  | 39.1 |  | 39.1 | 39.1 | 39.1 | 39.1 | 39.1 | 39.1 | 39.1 | unvalued: unmodelled chance on hit |  |
| 79 | Fist of Stone (17943) | 5.2 |  | 32.7 |  | 38.0 | 37.9 | 38.0 | 37.2 | 36.6 | 37.6 | 37.0 | unvalued: unmodelled chance on hit |  |
| 114 | Keris of Zul'Serak (12582) | 0.0 | 6.8 | 20.7 |  | 27.5 | 27.5 | 27.5 | 27.5 | 27.5 | 27.5 | 27.5 | guide |  |
| 125 | Enchanted Azsharite Felbane Dagger (10697) | 2.0 |  | 21.6 |  | 23.6 | 23.6 | 23.6 | 23.8 | 23.6 | 23.6 | 23.6 | unvalued: unmodelled use |  |
| 131 | Serenity (12781) | 0.0 |  | 21.8 |  | 21.8 | 21.8 | 21.8 | 21.8 | 21.8 | 21.8 | 21.8 | unvalued: unmodelled chance on hit |  |
| 138 | Julie's Dagger (6660) | 0.0 |  | 18.9 |  | 18.9 | 18.9 | 18.9 | 18.9 | 18.9 | 18.9 | 18.9 | unvalued: unmodelled chance on hit |  |
| 140 | Demonfork (12621) | 0.0 |  | 18.5 |  | 18.5 | 18.5 | 18.5 | 18.5 | 18.5 | 18.5 | 18.5 | unvalued: unmodelled chance on hit |  |

## offhand (70 of 2047 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Immovable Object (19321) | 328.4 |  |  |  | 328.4 | 321.6 | 328.4 | 291.8 | 253.3 | 350.0 | 313.7 | top, top shield, current |  |
| 2 | Masterwork Shield of Blocking (10271, suffix 1678) | 263.3 |  |  |  | 263.3 | 267.0 | 263.3 | 211.9 | 174.7 | 323.4 | 348.9 | top, top shield |  |
| 2 | Masterwork Shield of the Defender (10271, suffix 990423) | 290.6 |  |  |  | 290.6 | 286.9 | 290.6 | 259.9 | 222.7 | 308.1 | 284.1 | top |  |
| 2 | Masterwork Shield of the Monkey (10271, suffix 613) | 287.4 |  |  |  | 287.4 | 282.6 | 287.4 | 256.4 | 223.4 | 303.2 | 279.0 | top |  |
| 3 | Hyperion Shield of Blocking (10367, suffix 1677) | 263.3 |  |  |  | 263.3 | 267.0 | 263.3 | 211.9 | 174.7 | 323.4 | 348.9 | top, top shield |  |
| 3 | Hyperion Shield of the Defender (10367, suffix 990423) | 290.6 |  |  |  | 290.6 | 286.9 | 290.6 | 259.9 | 222.7 | 308.1 | 284.1 | top |  |
| 3 | Hyperion Shield of the Monkey (10367, suffix 613) | 287.4 |  |  |  | 287.4 | 282.6 | 287.4 | 256.4 | 223.4 | 303.2 | 279.0 | top |  |
| 4 | Exalted Shield of Blocking (14982, suffix 1678) | 263.3 |  |  |  | 263.3 | 267.0 | 263.3 | 211.9 | 174.7 | 323.4 | 348.9 | top, top shield |  |
| 4 | Exalted Shield of the Defender (14982, suffix 990423) | 290.6 |  |  |  | 290.6 | 286.9 | 290.6 | 259.9 | 222.7 | 308.1 | 284.1 | top |  |
| 4 | Exalted Shield of the Monkey (14982, suffix 613) | 287.4 |  |  |  | 287.4 | 282.6 | 287.4 | 256.4 | 223.4 | 303.2 | 279.0 | top |  |
| 5 | Draconian Deflector (12602) | 314.9 |  |  |  | 314.9 | 313.4 | 314.9 | 284.6 | 239.0 | 346.8 | 335.8 | top, top shield |  |
| 6 | Mercurial Guard of Blocking (10158, suffix 1678) | 259.4 |  |  |  | 259.4 | 263.2 | 259.4 | 208.5 | 171.7 | 319.2 | 345.0 | top, top shield |  |
| 7 | Bloodfur Bulwark (280063) | 289.6 |  |  |  | 289.6 | 287.8 | 289.6 | 247.1 | 209.9 | 331.4 | 326.0 | top, top shield |  |
| 8 | Darrowshire Strongguard (14002) | 309.6 |  |  |  | 309.6 | 306.2 | 309.6 | 275.4 | 235.5 | 329.2 | 305.9 | top, top shield |  |
| 9 | Barrier Shield (18499) | 282.1 |  |  |  | 282.1 | 281.1 | 282.1 | 238.4 | 202.2 | 328.4 | 326.9 | top, top shield |  |
| 10 | Antique Bulwark (281637) | 300.0 |  |  |  | 300.0 | 297.4 | 300.0 | 271.2 | 229.4 | 326.0 | 310.2 | top, top shield |  |
| 11 | Skullflame Shield (1168) | 303.6 | 11.3 |  |  | 314.9 | 315.8 | 314.9 | 276.1 | 241.9 | 324.1 | 289.2 | top, top shield, guide |  |
| 12 | Intricately Runed Shield (18696) | 297.9 |  |  |  | 297.9 | 292.2 | 297.9 | 263.6 | 229.0 | 318.2 | 286.7 | top |  |
| 13 | Sacred Protector (16998) | 308.1 |  |  |  | 308.1 | 303.6 | 308.1 | 272.9 | 236.9 | 315.7 | 279.1 | top, top shield |  |
| 14 | Demon Guard of Blocking (10366, suffix 1676) | 255.9 |  |  |  | 255.9 | 257.9 | 255.9 | 209.8 | 175.2 | 302.2 | 315.0 | top, top shield |  |
| 15 | Avalanchion's Stony Hide (18673) | 299.7 |  |  |  | 299.7 | 293.6 | 299.7 | 266.4 | 231.2 | 313.8 | 278.9 | top, top shield |  |
| 16 | Raptorscale Bulwark (280014) | 294.7 |  |  |  | 294.7 | 292.2 | 294.7 | 261.6 | 227.8 | 312.6 | 293.5 | top |  |
| 17 | Observer's Shield (18485) | 291.6 |  |  |  | 291.6 | 312.6 | 291.6 | 256.4 | 222.6 | 298.8 | 265.8 | top, top shield |  |
| 18 | Heroic Guard of Blocking (15887, suffix 1676) | 252.2 |  |  |  | 252.2 | 254.2 | 252.2 | 206.8 | 172.4 | 298.8 | 312.0 | top, top shield |  |
| 19 | Husk of Nerub'enkan (13529) | 300.1 |  |  |  | 300.1 | 295.6 | 300.1 | 264.9 | 228.9 | 311.6 | 281.2 | top, top shield |  |
| 20 | Rattlecage Buckler (14528) | 301.1 |  |  |  | 301.1 | 301.3 | 301.1 | 265.1 | 231.7 | 310.4 | 275.6 | top, top shield |  |
| 21 | Draconian Aegis of the Legion (22336) | 302.2 |  |  |  | 302.2 | 297.7 | 302.2 | 265.5 | 230.8 | 309.8 | 275.9 | top, top shield |  |
| 22 | Triumphant Shield of the Defender (15687, suffix 990423) | 290.6 |  |  |  | 290.6 | 286.9 | 290.6 | 259.9 | 222.7 | 308.1 | 284.1 | top |  |
| 22 | Triumphant Shield of the Monkey (15687, suffix 614) | 288.1 |  |  |  | 288.1 | 283.4 | 288.1 | 257.4 | 224.4 | 304.9 | 281.4 | top |  |
| 23 | Crest of Supremacy (10835) | 284.1 |  |  |  | 284.1 | 282.3 | 284.1 | 255.8 | 219.1 | 307.9 | 293.8 | top |  |
| 24 | Argent Defender (13243) | 298.7 |  |  |  | 298.7 | 293.4 | 298.7 | 262.9 | 227.9 | 305.9 | 270.9 | top |  |
| 25 | Burrow Barricade (274418) | 299.1 |  |  |  | 299.1 | 293.6 | 299.1 | 264.4 | 229.2 | 305.1 | 268.9 | top, top shield |  |
| 26 | Engraved Wall of Blocking (10363, suffix 1674) | 244.7 |  |  |  | 244.7 | 246.8 | 244.7 | 200.0 | 166.6 | 290.4 | 304.4 | top |  |
| 27 | Glorious Shield of Blocking (14973, suffix 1674) | 244.7 |  |  |  | 244.7 | 246.8 | 244.7 | 200.0 | 166.6 | 290.4 | 304.4 | top |  |
| 30 | Dreadguard's Protector (18756) | 293.2 |  |  |  | 293.2 | 288.4 | 293.2 | 257.4 | 223.3 | 300.9 | 268.5 | top |  |
| 31 | Emerald Shield of Blocking (10365, suffix 1674) | 240.9 |  |  |  | 240.9 | 243.1 | 240.9 | 196.7 | 163.8 | 286.4 | 300.6 | top |  |
| 32 | Milli's Shield (18535) | 293.1 |  |  |  | 293.1 | 288.4 | 293.1 | 257.0 | 222.8 | 299.2 | 265.6 | top |  |
| 33 | Plague Defiled Buckler (276456) | 291.9 |  |  |  | 291.9 | 287.3 | 291.9 | 256.2 | 223.2 | 298.9 | 265.5 | top |  |
| 36 | Ornate Shield of Blocking (10362, suffix 1674) | 237.0 |  |  |  | 237.0 | 239.2 | 237.0 | 193.3 | 160.8 | 282.1 | 296.8 | top |  |
| 37 | Templar Shield of Blocking (10364, suffix 1674) | 237.0 |  |  |  | 237.0 | 239.2 | 237.0 | 193.3 | 160.8 | 282.1 | 296.8 | top |  |
| 39 | Lofty Shield of Blocking (14930, suffix 1672) | 233.0 |  |  |  | 233.0 | 235.3 | 233.0 | 189.8 | 157.7 | 277.7 | 292.7 | top |  |
| 86 | High Councillor's Scepter of Shadow Protection (15941, suffix 990319) | 24.4 |  |  |  | 24.4 | 28.6 | 24.4 | 24.8 | 24.0 | 27.4 | 20.8 | top held |  |
| 86 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 26.9 |  |  |  | 26.9 | 26.1 | 26.9 | 30.0 | 27.6 | 36.1 | 41.1 | top held |  |
| 87 | Master's Rod of Shadow Protection (15942, suffix 990319) | 24.4 |  |  |  | 24.4 | 28.6 | 24.4 | 24.8 | 24.0 | 27.4 | 20.8 | top held |  |
| 87 | Master's Rod of the Monkey (15942, suffix 614) | 26.9 |  |  |  | 26.9 | 26.1 | 26.9 | 30.0 | 27.6 | 36.1 | 41.1 | top held |  |
| 88 | Eternal Rod of Shadow Protection (15989, suffix 990319) | 24.4 |  |  |  | 24.4 | 28.6 | 24.4 | 24.8 | 24.0 | 27.4 | 20.8 | top held |  |
| 88 | Eternal Rod of the Monkey (15989, suffix 614) | 26.9 |  |  |  | 26.9 | 26.1 | 26.9 | 30.0 | 27.6 | 36.1 | 41.1 | top held |  |
| 89 | Elegant Scepter of Shadow Protection (15940, suffix 990414) | 22.1 |  |  |  | 22.1 | 26.0 | 22.1 | 22.5 | 21.8 | 24.9 | 18.9 | top held |  |
| 89 | Elegant Scepter of Stamina (15940, suffix 287) | 24.9 |  |  |  | 24.9 | 23.3 | 24.9 | 26.1 | 23.1 | 25.2 | 19.3 | top held |  |
| 89 | Elegant Scepter of the Monkey (15940, suffix 611) | 24.4 |  |  |  | 24.4 | 23.7 | 24.4 | 27.2 | 25.1 | 32.8 | 37.4 | top held |  |
| 90 | Bonecaster's Star of Shadow Protection (15986, suffix 990414) | 22.1 |  |  |  | 22.1 | 26.0 | 22.1 | 22.5 | 21.8 | 24.9 | 18.9 | top held |  |
| 90 | Bonecaster's Star of Stamina (15986, suffix 287) | 24.9 |  |  |  | 24.9 | 23.3 | 24.9 | 26.1 | 23.1 | 25.2 | 19.3 | top held |  |
| 90 | Bonecaster's Star of the Monkey (15986, suffix 611) | 24.4 |  |  |  | 24.4 | 23.7 | 24.4 | 27.2 | 25.1 | 32.8 | 37.4 | top held |  |
| 91 | Astral Orb of Shadow Protection (15987, suffix 990414) | 22.1 |  |  |  | 22.1 | 26.0 | 22.1 | 22.5 | 21.8 | 24.9 | 18.9 | top held |  |
| 91 | Astral Orb of Stamina (15987, suffix 287) | 24.9 |  |  |  | 24.9 | 23.3 | 24.9 | 26.1 | 23.1 | 25.2 | 19.3 | top held |  |
| 91 | Astral Orb of the Monkey (15987, suffix 611) | 24.4 |  |  |  | 24.4 | 23.7 | 24.4 | 27.2 | 25.1 | 32.8 | 37.4 | top held |  |
| 92 | Resplendent Orb of Shadow Protection (15988, suffix 990414) | 22.1 |  |  |  | 22.1 | 26.0 | 22.1 | 22.5 | 21.8 | 24.9 | 18.9 | top held |  |
| 92 | Resplendent Orb of the Monkey (15988, suffix 611) | 24.4 |  |  |  | 24.4 | 23.7 | 24.4 | 27.2 | 25.1 | 32.8 | 37.4 | top held |  |
| 93 | Skull of Burning Shadows (13524) | 5.5 |  |  |  | 5.5 | 34.8 | 5.5 | 5.7 | 6.5 | 8.1 | 6.0 | top held |  |
| 94 | Tome of Knowledge (13385) | 23.8 |  |  |  | 23.8 | 24.1 | 23.8 | 26.4 | 24.5 | 30.9 | 34.6 | top held |  |
| 96 | Councillor's Scepter of Agility (15939, suffix 212) | 11.0 |  |  |  | 11.0 | 11.4 | 11.0 | 13.8 | 13.7 | 22.4 | 34.2 | top held |  |
| 98 | Arachnidian Branch of Agility (15985, suffix 212) | 11.0 |  |  |  | 11.0 | 11.4 | 11.0 | 13.8 | 13.7 | 22.4 | 34.2 | top held |  |
| 99 | Insurgent's Manifesto (271932) | 32.8 |  |  |  | 32.8 | 32.0 | 32.8 | 34.2 | 30.7 | 33.4 | 26.6 | top held |  |
| 100 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 22.0 |  |  |  | 22.0 | 21.3 | 22.0 | 24.6 | 22.6 | 29.6 | 33.6 | top held |  |
| 105 | Brightly Glowing Stone (18523) | 27.1 |  |  |  | 27.1 | 25.9 | 27.1 | 28.1 | 25.3 | 27.4 | 21.9 | top held |  |
| 106 | Insurgent's Manifesto (271933) | 26.6 |  |  |  | 26.6 | 25.9 | 26.6 | 27.8 | 24.9 | 27.1 | 21.5 | top held |  |
| 108 | Faintly Glowing Orb (279912) | 25.4 |  |  |  | 25.4 | 24.2 | 25.4 | 26.9 | 23.2 | 26.4 | 20.6 | top held |  |
| 119 | Furbolg Medicine Pouch (16768) | 16.6 |  |  |  | 16.6 | 15.6 | 16.6 | 17.4 | 15.3 | 16.9 | 12.8 | unvalued: unmodelled use |  |
| 146 | Testament of Hope (13315) | 2.4 |  |  |  | 2.4 | 2.5 | 2.4 | 2.8 | 2.0 | 2.9 | 2.5 | unvalued: unmodelled use |  |
| 156 | Lapidis Tankard of Tidesippe (4696) | -10.2 |  |  |  | -10.2 | -9.9 | -10.2 | -11.8 | -13.8 | -20.8 | -34.7 | unvalued: unmodelled use |  |

## ranged (6 of 6 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 6.3 |  |  | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | top, current |  |
| 2 | Totem of the Maelstrom (272432) | 0.0 | 1.1 |  |  | 1.1 | 1.1 | 1.1 | 1.1 | 1.1 | 1.1 | 1.1 | top |  |
| 3 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

