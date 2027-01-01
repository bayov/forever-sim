# Shortlist: shaman_warden_max_survival

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `5bffc1ca968e94ac64c2`, in 5m7s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 313.0 (below 440 Defense), miss+dodge+parry+block 60.4% (below uncrushable).

Final set: hit 8.0% (at 8% hit), Defense 313.0 (below 440 Defense), miss+dodge+parry+block 58.5% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 33.9016, Parry 15.4882, Dodge 14.0849, Crit 10.9558, Defense 3.7133, Stamina 3.3251
- below 8% hit: Expertise 55.8052, Hit 48.1793, Dodge 22.5938, Parry 21.6249, Crit 7.8453, Defense 4.3700
- above 8% hit: Expertise 33.9016, Parry 15.4882, Dodge 14.0849, Crit 10.9558, Defense 3.7133, Stamina 3.3251
- below 440 Defense: Expertise 43.3264, Parry 30.1592, Dodge 25.6187, Crit 11.7448, Block -9.3275, Defense 4.8807
- above 440 Defense: Parry 28.1317, Dodge 26.4327, Expertise 17.5105, Crit 12.8340, Block -12.6022, Stamina 3.0709
- below uncrushable: Parry 49.8081, Dodge 49.7759, Block 25.6505, Expertise 24.1252, Crit 8.8400, Defense 8.5936
- above uncrushable: Parry 90.7958, Dodge 90.4664, Block 52.4808, Expertise 33.2306, Defense 13.1629, Crit 12.2009

## head (52 of 1898 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Helm of Narv (2245) | 220.1 |  |  |  | 220.1 | 213.4 | 220.1 | 221.2 | 198.0 | 246.3 | 241.4 | top, current |  |
| 2 | Shapeshifter's Helm (270117) | 133.5 |  |  |  | 133.5 | 139.3 | 133.5 | 146.9 | 122.8 | 196.4 | 245.3 | top |  |
| 3 | Beaststalker's Cap (16677) | 182.5 |  |  | 6.9 | 189.4 | 188.9 | 189.4 | 191.3 | 171.7 | 220.5 | 228.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Dinofrill Casque (280019) | 195.9 |  |  |  | 195.9 | 187.9 | 195.9 | 196.1 | 177.8 | 218.2 | 221.6 | top, guide |  |
| 5 | Backwood Helm (18421) | 168.1 |  |  |  | 168.1 | 165.3 | 168.1 | 169.7 | 152.9 | 195.6 | 209.7 | top, guide |  |
| 6 | Black Dragonscale Helm (252605) | 147.6 |  |  |  | 147.6 | 154.5 | 147.6 | 147.5 | 137.4 | 177.5 | 206.2 | top |  |
| 7 | Mask of the Unforgiven (13404) | 110.9 |  |  |  | 110.9 | 204.9 | 110.9 | 115.8 | 95.0 | 136.7 | 152.9 | top |  |
| 8 | Warbear Helm (252485) | 180.3 |  |  |  | 180.3 | 173.4 | 180.3 | 186.1 | 167.3 | 203.6 | 196.6 | top |  |
| 9 | Savage Gladiator Helm (11729) | 181.0 |  |  | 4.0 | 185.0 | 179.3 | 185.0 | 184.0 | 164.5 | 202.3 | 193.2 | top, guide |  |
| 10 | Triumphant Skullcap of Shadow Protection (15684, suffix 990562) | 156.7 |  |  |  | 156.7 | 170.6 | 156.7 | 147.7 | 136.5 | 163.3 | 131.1 | top |  |
| 10 | Triumphant Skullcap of Stamina (15684, suffix 346) | 168.9 |  |  |  | 168.9 | 162.0 | 168.9 | 163.0 | 142.7 | 166.2 | 134.1 | top |  |
| 10 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 165.5 |  |  |  | 165.5 | 161.8 | 165.5 | 165.8 | 149.1 | 193.2 | 201.4 | top |  |
| 11 | Masterwork Circlet of Agility (10272, suffix 370) | 115.4 |  |  |  | 115.4 | 116.4 | 115.4 | 116.6 | 107.5 | 157.0 | 195.7 | top |  |
| 11 | Masterwork Circlet of Shadow Protection (10272, suffix 990562) | 155.7 |  |  |  | 155.7 | 169.5 | 155.7 | 146.8 | 135.8 | 162.4 | 130.3 | top |  |
| 11 | Masterwork Circlet of Stamina (10272, suffix 345) | 164.6 |  |  |  | 164.6 | 157.8 | 164.6 | 158.7 | 138.9 | 161.9 | 130.7 | top |  |
| 11 | Masterwork Circlet of the Monkey (10272, suffix 635) | 159.6 |  |  |  | 159.6 | 156.1 | 159.6 | 159.5 | 143.3 | 185.7 | 193.0 | top |  |
| 12 | Bone Ring Helm (14539) | 165.5 |  |  |  | 165.5 | 163.0 | 165.5 | 172.1 | 146.8 | 193.2 | 191.7 | top |  |
| 13 | Mercurial Circlet of Shadow Protection (10160, suffix 990572) | 150.2 |  |  |  | 150.2 | 163.3 | 150.2 | 141.4 | 130.6 | 156.4 | 125.7 | top |  |
| 13 | Mercurial Circlet of Stamina (10160, suffix 345) | 163.5 |  |  |  | 163.5 | 156.8 | 163.5 | 157.8 | 138.1 | 160.9 | 129.8 | top |  |
| 13 | Mercurial Circlet of the Monkey (10160, suffix 635) | 158.5 |  |  |  | 158.5 | 155.0 | 158.5 | 158.6 | 142.5 | 184.7 | 192.2 | top |  |
| 14 | Magnificent Helmet of Shadow Protection (15670, suffix 990572) | 149.2 |  |  |  | 149.2 | 162.3 | 149.2 | 140.5 | 129.9 | 155.4 | 124.8 | top |  |
| 14 | Magnificent Helmet of Stamina (15670, suffix 345) | 162.5 |  |  |  | 162.5 | 155.8 | 162.5 | 156.9 | 137.3 | 159.9 | 129.0 | top |  |
| 14 | Magnificent Helmet of the Monkey (15670, suffix 635) | 157.5 |  |  |  | 157.5 | 154.0 | 157.5 | 157.7 | 141.7 | 183.7 | 191.3 | top |  |
| 15 | Shadowcraft Cap (16707) | 137.9 |  |  | 6.9 | 144.8 | 141.6 | 144.8 | 153.2 | 136.6 | 179.0 | 190.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Fervent Helm of Arcane Resistance (18319, suffix 1320) | 139.0 |  |  |  | 139.0 | 137.8 | 139.0 | 143.2 | 126.3 | 167.3 | 189.1 | top |  |
| 17 | Impenetrable Helmet of Agility (15664, suffix 368) | 109.1 |  |  |  | 109.1 | 110.0 | 109.1 | 110.0 | 101.3 | 147.6 | 183.3 | top |  |
| 17 | Impenetrable Helmet of Stamina (15664, suffix 343) | 154.8 |  |  |  | 154.8 | 148.5 | 154.8 | 149.0 | 130.4 | 152.2 | 123.0 | top |  |
| 17 | Impenetrable Helmet of the Monkey (15664, suffix 632) | 151.5 |  |  |  | 151.5 | 148.2 | 151.5 | 151.3 | 136.0 | 176.2 | 183.0 | top |  |
| 18 | Face of The Five Thunders (227021) | 175.7 |  |  | 6.9 | 182.6 | 179.8 | 182.6 | 176.6 | 159.3 | 179.9 | 158.7 | top |  |
| 19 | Engraved Helm of Agility (10235, suffix 368) | 108.1 |  |  |  | 108.1 | 109.0 | 108.1 | 109.1 | 100.5 | 146.6 | 182.4 | top |  |
| 19 | Engraved Helm of Stamina (10235, suffix 343) | 153.7 |  |  |  | 153.7 | 147.5 | 153.7 | 148.1 | 129.6 | 151.2 | 122.1 | top |  |
| 19 | Engraved Helm of the Monkey (10235, suffix 632) | 150.5 |  |  |  | 150.5 | 147.2 | 150.5 | 150.4 | 135.2 | 175.2 | 182.1 | top |  |
| 20 | Helm of Fire (8348) | 90.7 | 47.1 |  |  | 137.8 | 136.7 | 137.8 | 142.5 | 133.8 | 164.2 | 181.3 | top |  |
| 21 | Crown of Tyranny (13359) | 181.2 |  |  |  | 181.2 | 171.5 | 181.2 | 173.6 | 157.5 | 174.0 | 149.1 | top |  |
| 22 | Felhide Cap (18325) | 126.8 |  |  |  | 126.8 | 132.1 | 126.8 | 131.6 | 122.3 | 162.8 | 179.7 | top |  |
| 23 | Ghostshroud (11925) | 134.6 |  |  |  | 134.6 | 136.3 | 134.6 | 140.2 | 129.5 | 167.7 | 179.5 | top |  |
| 24 | Warstrike Helmet (14814) | 165.2 |  |  |  | 165.2 | 160.9 | 165.2 | 162.8 | 144.8 | 178.8 | 168.6 | top |  |
| 25 | Coif of The Five Thunders (227002) | 164.7 |  |  | 6.9 | 171.6 | 178.1 | 171.6 | 163.6 | 148.5 | 169.5 | 149.0 | top |  |
| 27 | Tattered Leather Hood (18698) | 132.7 |  |  |  | 132.7 | 175.8 | 132.7 | 135.8 | 121.4 | 148.2 | 141.1 | top |  |
| 28 | Heavy Scorpid Helm (15080) | 154.2 |  |  |  | 154.2 | 150.0 | 154.2 | 153.0 | 136.6 | 172.5 | 170.3 | top |  |
| 30 | Carrion Scorpid Helm (18479) | 126.7 |  |  |  | 126.7 | 172.1 | 126.7 | 118.8 | 105.1 | 123.6 | 104.0 | top |  |
| 32 | Crown of The Five Thunders (227013) | 164.1 |  |  | 6.9 | 171.0 | 168.8 | 171.0 | 166.1 | 146.5 | 169.2 | 147.3 | top |  |
| 39 | Blue Dragonscale Helm (252604) | 109.4 |  |  |  | 109.4 | 162.5 | 109.4 | 98.2 | 88.1 | 106.0 | 95.6 | top |  |
| 42 | Defias Enforcer's Mask (287019) | 139.3 |  |  |  | 139.3 | 156.4 | 139.3 | 147.7 | 109.6 | 128.7 | 117.8 | unvalued: set not in the sim |  |
| 43 | Coif of Elements (16667) | 144.8 |  |  | 8.7 | 153.4 | 156.4 | 153.4 | 147.8 | 129.6 | 153.9 | 132.3 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Wildheart Cowl (16720) | 88.2 |  |  | 10.8 | 98.9 | 102.0 | 98.9 | 99.9 | 85.6 | 102.8 | 87.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Mask (16698) | 90.3 |  |  | 8.7 | 98.9 | 102.2 | 98.9 | 101.7 | 89.8 | 102.3 | 86.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Devout Crown (16693) | 80.4 |  |  | 8.7 | 89.1 | 92.8 | 89.1 | 92.3 | 80.3 | 93.0 | 78.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Magister's Crown (16686) | 75.2 |  |  | 8.7 | 83.8 | 89.6 | 83.8 | 84.4 | 77.5 | 85.2 | 75.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | The Postmaster's Band (13390) | 75.1 |  |  | 5.2 | 80.3 | 85.2 | 80.3 | 82.1 | 72.8 | 83.2 | 71.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 156 | Twilight Cultist Cowl (20408) | 16.4 |  |  |  | 16.4 | 16.3 | 16.4 | 14.1 | 12.2 | 15.5 | 13.5 | unvalued: set not in the sim |  |
| 157 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (48 of 604 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talisman of Evasion (13177) | 48.9 |  |  |  | 48.9 | 61.9 | 48.9 | 70.7 | 58.8 | 126.9 | 208.6 | top, guide |  |
| 2 | Evil Eye Pendant (18381) | 49.5 |  |  |  | 49.5 | 55.0 | 49.5 | 63.8 | 48.8 | 108.1 | 165.6 | top, guide |  |
| 3 | Verek's Collar (11755) | 51.5 |  |  |  | 51.5 | 60.4 | 51.5 | 67.8 | 59.4 | 102.6 | 151.5 | top, guide |  |
| 4 | Medallion of Grand Marshal Morris (13091) | 60.4 |  |  |  | 60.4 | 65.5 | 60.4 | 73.1 | 49.4 | 109.5 | 149.6 | top |  |
| 5 | Prismatic Pendant of Eluding (12048, suffix 1772) | 28.2 |  |  |  | 28.2 | 37.3 | 28.2 | 43.4 | 44.0 | 78.5 | 134.5 | top |  |
| 5 | Prismatic Pendant of the Defender (12048, suffix 990423) | 58.7 |  |  |  | 58.7 | 59.0 | 58.7 | 65.1 | 51.9 | 78.8 | 87.5 | top |  |
| 5 | Prismatic Pendant of the Monkey (12048, suffix 613) | 52.3 |  |  |  | 52.3 | 50.5 | 52.3 | 58.0 | 53.3 | 69.0 | 77.3 | top |  |
| 6 | Jungle Necklace of Eluding (12046, suffix 1769) | 26.6 |  |  |  | 26.6 | 35.6 | 26.6 | 41.4 | 42.1 | 75.3 | 129.6 | top |  |
| 6 | Jungle Necklace of the Defender (12046, suffix 990424) | 55.4 |  |  |  | 55.4 | 55.9 | 55.4 | 61.6 | 48.8 | 75.4 | 84.9 | top |  |
| 7 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 25.1 |  |  |  | 25.1 | 34.0 | 25.1 | 39.5 | 40.1 | 72.1 | 124.7 | top |  |
| 8 | Swamp Pendant of Eluding (12045, suffix 1766) | 25.1 |  |  |  | 25.1 | 34.0 | 25.1 | 39.5 | 40.1 | 72.1 | 124.7 | top |  |
| 8 | Swamp Pendant of the Defender (12045, suffix 990244) | 51.4 |  |  |  | 51.4 | 52.1 | 51.4 | 57.5 | 45.1 | 71.4 | 81.7 | top |  |
| 9 | Amulet of the Darkmoon (19491) | 68.1 |  |  |  | 68.1 | 66.9 | 68.1 | 77.7 | 73.0 | 100.1 | 124.6 | top, current |  |
| 10 | Arctic Pendant of Eluding (12044, suffix 1763) | 23.5 |  |  |  | 23.5 | 32.4 | 23.5 | 37.5 | 38.1 | 68.9 | 119.8 | top |  |
| 11 | Horn of Ve'han (275736) | 51.8 |  |  |  | 51.8 | 115.6 | 51.8 | 59.2 | 44.7 | 76.7 | 91.6 | top |  |
| 12 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 21.9 |  |  |  | 21.9 | 30.7 | 21.9 | 35.5 | 36.2 | 65.8 | 114.9 | top |  |
| 12 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 51.4 |  |  |  | 51.4 | 52.1 | 51.4 | 57.5 | 45.1 | 71.4 | 81.7 | top |  |
| 13 | Vermilion Necklace of Eluding (12027, suffix 1760) | 21.9 |  |  |  | 21.9 | 30.7 | 21.9 | 35.5 | 36.2 | 65.8 | 114.9 | top |  |
| 13 | Vermilion Necklace of the Defender (12027, suffix 990424) | 55.4 |  |  |  | 55.4 | 55.9 | 55.4 | 61.6 | 48.8 | 75.4 | 84.9 | top |  |
| 13 | Vermilion Necklace of the Monkey (12027, suffix 611) | 48.9 |  |  |  | 48.9 | 47.4 | 48.9 | 54.5 | 50.2 | 65.6 | 74.7 | top |  |
| 14 | Obsidian Pendant of Eluding (12035, suffix 1760) | 21.9 |  |  |  | 21.9 | 30.7 | 21.9 | 35.5 | 36.2 | 65.8 | 114.9 | top |  |
| 14 | Obsidian Pendant of the Defender (12035, suffix 990244) | 51.4 |  |  |  | 51.4 | 52.1 | 51.4 | 57.5 | 45.1 | 71.4 | 81.7 | top |  |
| 15 | Granite Necklace of Eluding (12036, suffix 1760) | 21.9 |  |  |  | 21.9 | 30.7 | 21.9 | 35.5 | 36.2 | 65.8 | 114.9 | top |  |
| 15 | Granite Necklace of the Defender (12036, suffix 990424) | 55.4 |  |  |  | 55.4 | 55.9 | 55.4 | 61.6 | 48.8 | 75.4 | 84.9 | top |  |
| 15 | Granite Necklace of the Monkey (12036, suffix 611) | 48.9 |  |  |  | 48.9 | 47.4 | 48.9 | 54.5 | 50.2 | 65.6 | 74.7 | top |  |
| 16 | Vanadium Talisman of Eluding (12024, suffix 1757) | 20.4 |  |  |  | 20.4 | 29.1 | 20.4 | 33.5 | 34.2 | 62.6 | 110.0 | top |  |
| 17 | Selenium Chain of Eluding (12025, suffix 1757) | 20.4 |  |  |  | 20.4 | 29.1 | 20.4 | 33.5 | 34.2 | 62.6 | 110.0 | top |  |
| 17 | Selenium Chain of the Defender (12025, suffix 990245) | 48.1 |  |  |  | 48.1 | 49.0 | 48.1 | 54.0 | 42.0 | 68.0 | 79.1 | top |  |
| 18 | Marble Necklace of Eluding (12034, suffix 1757) | 20.4 |  |  |  | 20.4 | 29.1 | 20.4 | 33.5 | 34.2 | 62.6 | 110.0 | top |  |
| 18 | Marble Necklace of the Defender (12034, suffix 990245) | 48.1 |  |  |  | 48.1 | 49.0 | 48.1 | 54.0 | 42.0 | 68.0 | 79.1 | top |  |
| 19 | Sentinel's Medallion (19538) | 56.8 |  |  |  | 56.8 | 55.5 | 56.8 | 64.4 | 60.0 | 81.6 | 99.2 | top |  |
| 20 | Mark of Captivity (287024) | 58.4 |  |  |  | 58.4 | 59.3 | 58.4 | 66.2 | 51.1 | 83.3 | 97.4 | top |  |
| 21 | Star of Mystaria (12103) | 27.2 |  |  |  | 27.2 | 90.2 | 27.2 | 29.9 | 25.0 | 29.3 | 22.7 | top |  |
| 22 | Everstaring Abomination Eye (284097) | 43.4 |  |  |  | 43.4 | 88.9 | 43.4 | 46.3 | 39.4 | 45.1 | 33.8 | top |  |
| 23 | Nacreous Shell Necklace (22403) | 33.5 |  |  |  | 33.5 | 82.6 | 33.5 | 34.9 | 31.9 | 34.4 | 28.8 | top |  |
| 24 | Artifact Seeker's Pendant (277202) | 63.6 |  |  |  | 63.6 | 60.9 | 63.6 | 69.4 | 63.3 | 77.9 | 80.5 | top |  |
| 25 | Sentinel's Medallion (19539) | 45.4 |  |  |  | 45.4 | 44.4 | 45.4 | 51.5 | 48.0 | 65.3 | 79.3 | top |  |
| 27 | Beads of Ogre Might (22150) | 28.6 |  |  |  | 28.6 | 75.1 | 28.6 | 30.0 | 26.9 | 28.9 | 23.3 | top |  |
| 28 | Sentimental Locket (276740) | 13.5 |  |  |  | 13.5 | 70.4 | 13.5 | 13.0 | 15.2 | 18.6 | 14.9 | top |  |
| 29 | Pendant of Celerity (22340) | 15.7 |  |  |  | 15.7 | 64.5 | 15.7 | 19.8 | 19.5 | 32.0 | 48.9 | top |  |
| 30 | Seal of the Expedition (271917) | 55.3 |  |  |  | 55.3 | 54.6 | 55.3 | 58.2 | 51.9 | 56.6 | 44.7 | top |  |
| 31 | Abyssal War Beads (20695) | 54.3 |  |  |  | 54.3 | 50.9 | 54.3 | 56.9 | 50.6 | 54.9 | 43.0 | top |  |
| 32 | Stormpike Soldier's Pendant (19097) | 53.8 |  |  |  | 53.8 | 50.5 | 53.8 | 56.4 | 50.1 | 54.5 | 42.6 | top |  |
| 33 | Anastari Heirloom (18728) | 53.0 |  |  |  | 53.0 | 53.6 | 53.0 | 55.2 | 48.3 | 55.2 | 40.5 | top |  |
| 34 | Lady Maye's Pendant (14558) | 50.7 |  |  |  | 50.7 | 53.9 | 50.7 | 53.3 | 48.8 | 52.4 | 44.5 | top |  |
| 35 | Orb of the Darkmoon (19426) | 51.3 |  |  |  | 51.3 | 50.1 | 51.3 | 53.8 | 47.3 | 53.2 | 43.3 | top |  |
| 36 | Necklace of the Dawn (13811) | 49.9 |  |  |  | 49.9 | 46.6 | 49.9 | 52.2 | 46.1 | 50.5 | 38.6 | top |  |
| 55 | Lei of Lilies (1315) | 33.6 |  |  |  | 33.6 | 31.7 | 33.6 | 37.5 | 29.5 | 36.8 | 26.7 | unvalued: unmodelled use |  |

## shoulder (48 of 1610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Theramore Epaulets (271956) | 174.6 |  |  |  | 174.6 | 169.7 | 174.6 | 176.6 | 162.6 | 212.4 | 242.0 | top |  |
| 2 | Highlander's Chain Pauldrons (20055) | 181.8 |  |  | 11.0 | 192.7 | 193.6 | 192.7 | 193.1 | 175.3 | 222.7 | 232.2 | top, current |  |
| 3 | Theramore Pauldrons (271955) | 131.8 |  |  |  | 131.8 | 127.4 | 131.8 | 139.9 | 131.0 | 172.0 | 206.9 | top |  |
| 4 | Highlander's Leather Shoulders (20059) | 158.7 |  |  | 9.3 | 167.9 | 164.5 | 167.9 | 168.8 | 153.1 | 194.2 | 202.9 | top |  |
| 5 | Highlander's Mail Pauldrons (20056) | 171.5 |  |  | 8.9 | 180.4 | 180.4 | 180.4 | 178.8 | 158.7 | 196.6 | 187.1 | top |  |
| 6 | Stratholme Militia Shoulderguard (18742) | 137.1 |  |  |  | 137.1 | 137.3 | 137.1 | 137.9 | 125.4 | 169.8 | 191.4 | top |  |
| 7 | Spaulders of The Five Thunders (227019) | 161.3 |  |  | 6.9 | 168.2 | 190.0 | 168.2 | 169.6 | 130.1 | 156.2 | 147.4 | top |  |
| 8 | Pauldrons of The Five Thunders (227003) | 130.2 |  |  | 6.9 | 137.0 | 186.0 | 137.0 | 128.5 | 115.1 | 134.2 | 116.2 | top |  |
| 9 | Bone Golem Shoulders (18686) | 137.7 |  |  |  | 137.7 | 139.2 | 137.7 | 137.4 | 124.6 | 165.8 | 182.0 | top, guide |  |
| 10 | Highlander's Lizardhide Shoulders (20060) | 155.7 |  |  | 8.9 | 164.6 | 163.8 | 164.6 | 163.7 | 148.0 | 181.9 | 180.4 | top |  |
| 11 | Savage Gladiator Shoulders (277117) | 124.9 |  |  | 4.0 | 129.0 | 172.9 | 129.0 | 122.4 | 107.8 | 126.8 | 106.0 | top |  |
| 12 | Beaststalker's Mantle (16679) | 147.1 |  |  | 6.9 | 154.0 | 152.2 | 154.0 | 152.8 | 135.4 | 170.6 | 166.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Spaulders of Containment (287022) | 149.5 |  |  |  | 149.5 | 167.5 | 149.5 | 153.0 | 113.7 | 137.8 | 127.6 | top |  |
| 14 | Wyrmtongue Shoulders (13358) | 103.8 |  |  |  | 103.8 | 102.7 | 103.8 | 109.8 | 101.1 | 139.7 | 166.5 | top |  |
| 15 | Demondash Spaulders (18320) | 140.3 |  |  |  | 140.3 | 137.4 | 140.3 | 138.9 | 124.7 | 160.6 | 165.1 | top |  |
| 16 | Shadowcraft Spaulders (16708) | 97.6 |  |  | 6.9 | 104.5 | 113.2 | 104.5 | 110.1 | 102.0 | 138.8 | 164.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Golem Fitted Pauldrons (22212) | 145.4 |  |  |  | 145.4 | 143.4 | 145.4 | 144.3 | 129.3 | 164.0 | 164.5 | top |  |
| 18 | Stormshroud Shoulders (15058) | 97.8 |  |  | 0.3 | 98.1 | 100.6 | 98.1 | 107.6 | 100.8 | 130.4 | 160.8 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 19 | Masterwork Pauldrons of Agility (10274, suffix 363) | 98.9 |  |  |  | 98.9 | 99.6 | 98.9 | 98.1 | 89.8 | 129.4 | 156.9 | top |  |
| 19 | Masterwork Pauldrons of Shadow Protection (10274, suffix 990365) | 128.0 |  |  |  | 128.0 | 138.1 | 128.0 | 119.6 | 109.9 | 132.2 | 106.9 | top |  |
| 19 | Masterwork Pauldrons of Stamina (10274, suffix 338) | 135.8 |  |  |  | 135.8 | 130.6 | 135.8 | 129.6 | 113.3 | 133.1 | 108.2 | top |  |
| 19 | Masterwork Pauldrons of the Monkey (10274, suffix 622) | 132.9 |  |  |  | 132.9 | 130.1 | 132.9 | 131.0 | 117.2 | 151.1 | 153.8 | top |  |
| 20 | Triumphant Shoulder Pads of Agility (15686, suffix 363) | 98.9 |  |  |  | 98.9 | 99.6 | 98.9 | 98.1 | 89.8 | 129.4 | 156.9 | top |  |
| 20 | Triumphant Shoulder Pads of Shadow Protection (15686, suffix 990365) | 128.0 |  |  |  | 128.0 | 138.1 | 128.0 | 119.6 | 109.9 | 132.2 | 106.9 | top |  |
| 20 | Triumphant Shoulder Pads of Stamina (15686, suffix 338) | 135.8 |  |  |  | 135.8 | 130.6 | 135.8 | 129.6 | 113.3 | 133.1 | 108.2 | top |  |
| 20 | Triumphant Shoulder Pads of the Monkey (15686, suffix 622) | 132.9 |  |  |  | 132.9 | 130.1 | 132.9 | 131.0 | 117.2 | 151.1 | 153.8 | top |  |
| 21 | Mercurial Pauldrons of Agility (10163, suffix 363) | 97.9 |  |  |  | 97.9 | 98.5 | 97.9 | 97.2 | 89.0 | 128.5 | 156.0 | top |  |
| 21 | Mercurial Pauldrons of Stamina (10163, suffix 338) | 134.8 |  |  |  | 134.8 | 129.6 | 134.8 | 128.7 | 112.5 | 132.1 | 107.3 | top |  |
| 21 | Mercurial Pauldrons of the Monkey (10163, suffix 622) | 131.9 |  |  |  | 131.9 | 129.0 | 131.9 | 130.1 | 116.4 | 150.1 | 152.9 | top |  |
| 22 | Spaulders of the Unseen (13116) | 93.6 |  |  |  | 93.6 | 94.1 | 93.6 | 99.1 | 91.7 | 128.1 | 155.7 | top |  |
| 23 | Magnificent Shoulders of Agility (15677, suffix 363) | 96.8 |  |  |  | 96.8 | 97.5 | 96.8 | 96.3 | 88.3 | 127.5 | 155.2 | top |  |
| 23 | Magnificent Shoulders of the Monkey (15677, suffix 622) | 130.8 |  |  |  | 130.8 | 128.0 | 130.8 | 129.2 | 115.6 | 149.1 | 152.1 | top |  |
| 24 | Heavy Scorpid Shoulders (15081) | 130.8 |  |  |  | 130.8 | 128.0 | 130.8 | 129.2 | 115.6 | 149.1 | 152.1 | top |  |
| 25 | Theramore Shoulderguards (272957) | 146.4 |  |  |  | 146.4 | 150.6 | 146.4 | 138.0 | 123.0 | 144.2 | 124.5 | top |  |
| 26 | Diemetradon Scale Spaulders (279903) | 150.0 |  |  |  | 150.0 | 144.3 | 150.0 | 142.8 | 127.3 | 145.8 | 123.5 | top |  |
| 27 | Impenetrable Pauldrons of the Monkey (15666, suffix 620) | 125.7 |  |  |  | 125.7 | 123.1 | 125.7 | 124.1 | 111.2 | 144.0 | 148.0 | top |  |
| 29 | Pauldrons of Elements (16669) | 129.7 |  |  | 8.7 | 138.4 | 142.4 | 138.4 | 132.7 | 116.0 | 139.2 | 115.9 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Truestrike Shoulders (12927) | 72.2 |  |  |  | 72.2 | 141.8 | 72.2 | 69.3 | 61.0 | 70.8 | 58.6 | top |  |
| 32 | Naga Scale Spaulders (279829) | 104.8 |  |  |  | 104.8 | 139.8 | 104.8 | 99.1 | 85.8 | 102.7 | 83.9 | top |  |
| 34 | Hermit's Pauldron (275737) | 76.4 |  |  |  | 76.4 | 138.5 | 76.4 | 68.9 | 56.9 | 74.9 | 64.3 | top |  |
| 36 | Highlander's Epaulets (20061) | 125.1 |  |  | 8.9 | 133.9 | 134.5 | 133.9 | 132.4 | 116.8 | 135.0 | 112.4 | top |  |
| 37 | Mantle of The Five Thunders (227011) | 127.3 |  |  | 6.9 | 134.2 | 134.7 | 134.2 | 128.1 | 110.9 | 133.7 | 113.1 | top |  |
| 77 | Wildheart Spaulders (16718) | 78.3 |  |  | 10.8 | 89.1 | 91.9 | 89.1 | 88.1 | 78.0 | 90.3 | 77.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Dreadmist Mantle (16701) | 78.6 |  |  | 8.7 | 87.2 | 88.3 | 87.2 | 87.7 | 79.8 | 87.9 | 74.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Defias Enforcer's Shoulderpads (276741) | 84.9 |  |  |  | 84.9 | 80.0 | 84.9 | 83.4 | 74.8 | 82.7 | 70.3 | unvalued: set not in the sim |  |
| 113 | Magister's Mantle (16689) | 53.8 |  |  | 8.7 | 62.4 | 66.9 | 62.4 | 62.2 | 57.3 | 63.2 | 56.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Devout Mantle (16695) | 44.6 |  |  | 8.7 | 53.2 | 57.9 | 53.2 | 54.2 | 47.8 | 55.5 | 49.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Twilight Cultist Mantle (20406) | 15.1 |  |  |  | 15.1 | 15.0 | 15.1 | 13.0 | 11.2 | 14.3 | 12.4 | unvalued: set not in the sim |  |

## back (38 of 1445 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 79.9 |  |  |  | 79.9 | 87.6 | 79.9 | 97.8 | 93.5 | 142.9 | 204.5 | top, current |  |
| 2 | Redoubt Cloak (18495) | 87.6 |  |  |  | 87.6 | 88.8 | 87.6 | 96.4 | 74.3 | 121.8 | 140.4 | top, guide |  |
| 3 | Stalwart Cloak (272415) | 79.4 |  |  |  | 79.4 | 124.2 | 79.4 | 76.9 | 67.3 | 78.2 | 63.0 | top |  |
| 4 | Cloak of Warding (18413) | 74.4 |  |  |  | 74.4 | 77.1 | 74.4 | 72.3 | 55.3 | 95.7 | 111.6 | top |  |
| 5 | Shadow Prowler's Cloak (22269) | 66.8 |  |  |  | 66.8 | 65.7 | 66.8 | 73.0 | 67.6 | 92.5 | 111.1 | top |  |
| 6 | Stoneskin Gargoyle Cape (13397) | 87.1 |  |  |  | 87.1 | 84.2 | 87.1 | 89.3 | 80.4 | 99.9 | 99.4 | top, guide |  |
| 7 | Blisterbane Wrap (12552) | 50.3 |  |  |  | 50.3 | 56.4 | 50.3 | 54.9 | 53.8 | 77.4 | 96.7 | top |  |
| 8 | Bloodmoon Cloak (12967) | 80.9 |  |  |  | 80.9 | 77.8 | 80.9 | 84.5 | 69.7 | 94.7 | 93.8 | top |  |
| 9 | Hide of Mongress (284197) | 54.0 |  |  |  | 54.0 | 55.5 | 54.0 | 59.8 | 45.1 | 78.3 | 93.7 | top |  |
| 10 | Master's Cloak of the Defender (10249, suffix 990424) | 65.6 |  |  |  | 65.6 | 66.0 | 65.6 | 70.3 | 56.3 | 85.0 | 93.3 | top |  |
| 10 | Master's Cloak of the Monkey (10249, suffix 611) | 59.1 |  |  |  | 59.1 | 57.5 | 59.1 | 63.3 | 57.8 | 75.3 | 83.0 | top |  |
| 11 | Adventurer's Cape of the Defender (10258, suffix 990424) | 65.6 |  |  |  | 65.6 | 66.0 | 65.6 | 70.3 | 56.3 | 85.0 | 93.3 | top |  |
| 12 | Masterwork Cape of the Defender (10267, suffix 990424) | 65.6 |  |  |  | 65.6 | 66.0 | 65.6 | 70.3 | 56.3 | 85.0 | 93.3 | top |  |
| 12 | Masterwork Cape of the Monkey (10267, suffix 611) | 59.1 |  |  |  | 59.1 | 57.5 | 59.1 | 63.3 | 57.8 | 75.3 | 83.0 | top |  |
| 13 | Supreme Cape of the Defender (15437, suffix 990424) | 65.6 |  |  |  | 65.6 | 66.0 | 65.6 | 70.3 | 56.3 | 85.0 | 93.3 | top |  |
| 13 | Supreme Cape of the Monkey (15437, suffix 611) | 59.1 |  |  |  | 59.1 | 57.5 | 59.1 | 63.3 | 57.8 | 75.3 | 83.0 | top |  |
| 14 | Predator's Shroud (287044) | 74.3 |  |  |  | 74.3 | 71.7 | 74.3 | 78.7 | 71.3 | 88.9 | 91.7 | top |  |
| 15 | Howler's Furs (272414) | 44.8 |  |  |  | 44.8 | 90.9 | 44.8 | 44.7 | 39.7 | 44.5 | 36.6 | top |  |
| 16 | The Emperor's New Cape (11930) | 77.0 |  |  |  | 77.0 | 73.9 | 77.0 | 81.1 | 73.1 | 90.1 | 89.5 | top, guide |  |
| 17 | High Councillor's Cloak of the Defender (10138, suffix 990244) | 61.3 |  |  |  | 61.3 | 61.9 | 61.3 | 66.0 | 52.4 | 80.7 | 89.8 | top |  |
| 18 | Mighty Cloak of the Defender (10148, suffix 990244) | 61.3 |  |  |  | 61.3 | 61.9 | 61.3 | 66.0 | 52.4 | 80.7 | 89.8 | top |  |
| 19 | Mercurial Cloak of the Defender (10159, suffix 990244) | 61.3 |  |  |  | 61.3 | 61.9 | 61.3 | 66.0 | 52.4 | 80.7 | 89.8 | top |  |
| 20 | Eternal Cloak of the Defender (14331, suffix 990244) | 61.3 |  |  |  | 61.3 | 61.9 | 61.3 | 66.0 | 52.4 | 80.7 | 89.8 | top |  |
| 21 | Triumphant Cloak of the Defender (15681, suffix 990244) | 61.3 |  |  |  | 61.3 | 61.9 | 61.3 | 66.0 | 52.4 | 80.7 | 89.8 | top |  |
| 22 | Elegant Cloak of the Defender (10212, suffix 990244) | 61.0 |  |  |  | 61.0 | 61.7 | 61.0 | 65.8 | 52.2 | 80.5 | 89.6 | top |  |
| 23 | Nightshade Cloak of the Defender (10224, suffix 990244) | 61.0 |  |  |  | 61.0 | 61.7 | 61.0 | 65.8 | 52.2 | 80.5 | 89.6 | top |  |
| 24 | Cloak of the Tidemistress (276737) | 68.5 |  |  |  | 68.5 | 89.6 | 68.5 | 66.9 | 58.6 | 67.7 | 54.2 | top |  |
| 25 | Magnificent Cloak of the Defender (15671, suffix 990244) | 60.8 |  |  |  | 60.8 | 61.4 | 60.8 | 65.5 | 52.1 | 80.2 | 89.4 | top |  |
| 26 | Pale Moon Cloak (18734) | 66.9 |  |  |  | 66.9 | 88.4 | 66.9 | 66.7 | 62.9 | 72.6 | 57.6 | top |  |
| 40 | Arcanoweave Cloak (272411) | 26.9 |  |  |  | 26.9 | 77.7 | 26.9 | 25.3 | 23.8 | 26.7 | 25.2 | top |  |
| 42 | Chromatic Cloak (18509) | 70.0 |  |  |  | 70.0 | 77.0 | 70.0 | 70.9 | 68.3 | 73.8 | 62.6 | top |  |
| 45 | Cloak of the Honor Guard (20073) | 64.9 |  |  |  | 64.9 | 62.6 | 64.9 | 67.4 | 60.8 | 72.8 | 71.0 | top |  |
| 51 | Phantasmal Cloak (18689) | 72.3 |  |  |  | 72.3 | 69.5 | 72.3 | 70.2 | 62.0 | 72.0 | 59.8 | top |  |
| 52 | Graverot Cape (11677) | 70.6 |  |  |  | 70.6 | 67.3 | 70.6 | 70.8 | 60.9 | 71.0 | 55.8 | top |  |
| 53 | Juno's Shadow (17061) | 56.6 |  |  |  | 56.6 | 70.8 | 56.6 | 55.4 | 54.8 | 64.4 | 50.4 | top |  |
| 54 | Stoneshield Cloak (12551) | 69.5 |  |  |  | 69.5 | 67.7 | 69.5 | 63.4 | 55.1 | 67.0 | 56.1 | top |  |
| 58 | Armswake Cloak (13203) | 64.6 |  |  |  | 64.6 | 61.2 | 64.6 | 65.6 | 58.0 | 64.7 | 51.3 | top |  |
| 61 | Nightfall Drape (12465) | 62.4 |  |  |  | 62.4 | 59.7 | 62.4 | 62.9 | 56.1 | 62.5 | 50.1 | top |  |

## chest (55 of 2498 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Scale Breastplate (15141) | 242.7 |  |  |  | 242.7 | 239.9 | 242.7 | 236.2 | 208.7 | 262.2 | 259.6 | top, current |  |
| 2 | Breastplate of Bloodthirst (12757) | 170.0 |  |  |  | 170.0 | 215.0 | 170.0 | 178.5 | 163.5 | 216.5 | 244.1 | top |  |
| 3 | Beaststalker's Tunic (16674) | 193.8 |  |  | 6.9 | 200.7 | 200.9 | 200.7 | 200.1 | 179.6 | 232.7 | 243.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Songbird Blouse (13378) | 164.9 |  |  |  | 164.9 | 164.7 | 164.9 | 174.9 | 145.7 | 214.9 | 241.3 | top |  |
| 5 | Furbolg Rib Protector (280084) | 169.4 |  |  |  | 169.4 | 238.8 | 169.4 | 167.3 | 150.3 | 197.7 | 208.8 | top, guide |  |
| 6 | Dawn Armor (252483) | 117.8 |  |  |  | 117.8 | 164.6 | 117.8 | 126.7 | 121.2 | 173.1 | 233.3 | top |  |
| 7 | Hyena Hide Jerkin (18478) | 132.9 |  |  |  | 132.9 | 135.2 | 132.9 | 143.5 | 118.5 | 189.8 | 232.0 | top |  |
| 8 | Ogre Forged Hauberk (18530) | 189.1 |  |  |  | 189.1 | 185.3 | 189.1 | 187.3 | 171.0 | 215.9 | 231.2 | top, guide |  |
| 9 | Savage Gladiator Chain (11726) | 202.5 |  |  | 4.0 | 206.5 | 197.6 | 206.5 | 203.1 | 185.3 | 222.7 | 225.5 | top, guide |  |
| 10 | Bloodmail Hauberk (14611) | 171.4 |  |  | 4.2 | 175.6 | 183.6 | 175.6 | 179.1 | 159.9 | 210.3 | 225.3 | top |  |
| 11 | Masterwork Breastplate of Agility (10266, suffix 371) | 136.0 |  |  |  | 136.0 | 136.9 | 136.0 | 134.9 | 123.6 | 178.2 | 216.2 | top |  |
| 11 | Masterwork Breastplate of Shadow Protection (10266, suffix 990562) | 174.7 |  |  |  | 174.7 | 188.4 | 174.7 | 163.1 | 149.9 | 180.3 | 145.9 | top |  |
| 11 | Masterwork Breastplate of Stamina (10266, suffix 346) | 186.9 |  |  |  | 186.9 | 179.8 | 186.9 | 178.5 | 156.0 | 183.2 | 148.9 | top |  |
| 11 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 183.5 |  |  |  | 183.5 | 179.7 | 183.5 | 181.2 | 162.4 | 210.2 | 216.1 | top |  |
| 12 | Triumphant Chestpiece of Agility (15680, suffix 371) | 136.0 |  |  |  | 136.0 | 136.9 | 136.0 | 134.9 | 123.6 | 178.2 | 216.2 | top |  |
| 12 | Triumphant Chestpiece of Shadow Protection (15680, suffix 990562) | 174.7 |  |  |  | 174.7 | 188.4 | 174.7 | 163.1 | 149.9 | 180.3 | 145.9 | top |  |
| 12 | Triumphant Chestpiece of Stamina (15680, suffix 346) | 186.9 |  |  |  | 186.9 | 179.8 | 186.9 | 178.5 | 156.0 | 183.2 | 148.9 | top |  |
| 12 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 183.5 |  |  |  | 183.5 | 179.7 | 183.5 | 181.2 | 162.4 | 210.2 | 216.1 | top |  |
| 13 | Royal Decorated Armor (11820) | 199.5 |  |  |  | 199.5 | 193.6 | 199.5 | 195.9 | 174.3 | 215.8 | 204.5 | top |  |
| 14 | Mercurial Breastplate of Agility (10157, suffix 371) | 134.7 |  |  |  | 134.7 | 135.6 | 134.7 | 133.8 | 122.6 | 176.9 | 215.1 | top |  |
| 14 | Mercurial Breastplate of Shadow Protection (10157, suffix 990562) | 173.4 |  |  |  | 173.4 | 187.1 | 173.4 | 162.0 | 148.9 | 179.1 | 144.8 | top |  |
| 14 | Mercurial Breastplate of Stamina (10157, suffix 346) | 185.6 |  |  |  | 185.6 | 178.5 | 185.6 | 177.3 | 155.0 | 182.0 | 147.8 | top |  |
| 14 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 182.2 |  |  |  | 182.2 | 178.4 | 182.2 | 180.1 | 161.4 | 209.0 | 215.1 | top |  |
| 15 | Scales of the Devourer (282027) | 195.0 |  |  |  | 195.0 | 191.6 | 195.0 | 190.2 | 171.1 | 214.4 | 212.3 | top |  |
| 16 | Magnificent Breastplate of Agility (15669, suffix 370) | 130.5 |  |  |  | 130.5 | 131.4 | 130.5 | 129.6 | 118.7 | 171.3 | 208.1 | top |  |
| 16 | Magnificent Breastplate of Shadow Protection (15669, suffix 990572) | 166.4 |  |  |  | 166.4 | 179.3 | 166.4 | 155.3 | 142.6 | 171.7 | 138.9 | top |  |
| 16 | Magnificent Breastplate of Stamina (15669, suffix 345) | 179.7 |  |  |  | 179.7 | 172.8 | 179.7 | 171.6 | 150.0 | 176.2 | 143.1 | top |  |
| 16 | Magnificent Breastplate of the Monkey (15669, suffix 635) | 174.7 |  |  |  | 174.7 | 171.0 | 174.7 | 172.4 | 154.5 | 200.0 | 205.4 | top |  |
| 17 | Impenetrable Breastplate of Agility (15660, suffix 370) | 129.2 |  |  |  | 129.2 | 130.1 | 129.2 | 128.5 | 117.8 | 170.0 | 207.0 | top |  |
| 17 | Impenetrable Breastplate of Shadow Protection (15660, suffix 990572) | 165.1 |  |  |  | 165.1 | 178.0 | 165.1 | 154.2 | 141.6 | 170.4 | 137.9 | top |  |
| 17 | Impenetrable Breastplate of Stamina (15660, suffix 345) | 178.4 |  |  |  | 178.4 | 171.5 | 178.4 | 170.5 | 149.1 | 174.9 | 142.0 | top |  |
| 17 | Impenetrable Breastplate of the Monkey (15660, suffix 635) | 173.4 |  |  |  | 173.4 | 169.8 | 173.4 | 171.3 | 153.5 | 198.7 | 204.4 | top |  |
| 18 | Shadowcraft Tunic (16721) | 130.2 |  |  | 6.9 | 137.1 | 174.2 | 137.1 | 145.1 | 130.6 | 179.6 | 206.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Chain of The Five Thunders (227024) | 197.4 |  |  | 6.9 | 204.3 | 201.5 | 204.3 | 194.7 | 176.3 | 199.6 | 177.2 | top |  |
| 20 | Breastplate of the Chosen (13090) | 179.9 |  |  |  | 179.9 | 180.4 | 179.9 | 177.7 | 155.9 | 202.4 | 201.3 | top |  |
| 21 | Cutthroat Chestguard (276739) | 157.5 |  |  |  | 157.5 | 200.4 | 157.5 | 149.1 | 130.7 | 153.8 | 127.4 | top |  |
| 22 | Vest of The Five Thunders (227004) | 179.5 |  |  | 6.9 | 186.4 | 199.2 | 186.4 | 176.9 | 154.0 | 189.1 | 156.8 | top |  |
| 23 | Atal'ai Breastplate of Agility (10784, suffix 368) | 126.7 |  |  |  | 126.7 | 127.4 | 126.7 | 126.2 | 115.7 | 164.5 | 198.6 | top |  |
| 23 | Atal'ai Breastplate of Stamina (10784, suffix 343) | 172.4 |  |  |  | 172.4 | 165.9 | 172.4 | 165.2 | 144.8 | 169.1 | 138.3 | top |  |
| 23 | Atal'ai Breastplate of the Monkey (10784, suffix 632) | 169.2 |  |  |  | 169.2 | 165.6 | 169.2 | 167.5 | 150.3 | 193.1 | 198.3 | top |  |
| 25 | Engraved Breastplate of Stamina (10230, suffix 343) | 170.4 |  |  |  | 170.4 | 164.0 | 170.4 | 162.4 | 142.0 | 167.0 | 135.8 | top |  |
| 25 | Engraved Breastplate of the Monkey (10230, suffix 632) | 167.2 |  |  |  | 167.2 | 163.7 | 167.2 | 164.7 | 147.5 | 190.9 | 195.8 | top |  |
| 29 | Tunic of The Five Thunders (227016) | 183.5 |  |  | 6.9 | 190.4 | 187.8 | 190.4 | 182.5 | 160.9 | 187.2 | 163.1 | top |  |
| 34 | Vest of Elements (16666) | 168.8 |  |  | 8.7 | 177.4 | 183.6 | 177.4 | 166.4 | 148.6 | 175.6 | 150.4 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Defias Enforcer's Chest (287020) | 118.8 |  |  |  | 118.8 | 117.1 | 118.8 | 124.2 | 114.1 | 153.8 | 177.6 | unvalued: set not in the sim |  |
| 46 | Invulnerable Mail (12641) | 171.9 |  |  |  | 171.9 | 166.5 | 171.9 | 159.9 | 139.4 | 166.9 | 137.9 | top |  |
| 69 | Stormshroud Armor (15056) | 78.5 |  |  | 0.3 | 78.8 | 80.7 | 78.8 | 85.9 | 83.9 | 108.0 | 150.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 74 | Dragonscale Breastplate (8367) | 137.6 |  |  |  | 137.6 | 144.7 | 137.6 | 124.2 | 113.0 | 137.6 | 113.7 | unvalued: unmodelled use |  |
| 91 | Cadaverous Armor (14637) | 98.4 |  |  | 0.8 | 99.2 | 100.5 | 99.2 | 101.1 | 91.4 | 115.0 | 121.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 93 | Dreadmist Robe (16700) | 105.9 |  |  | 8.7 | 114.6 | 121.3 | 114.6 | 117.1 | 101.9 | 119.8 | 95.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Wildheart Vest (16706) | 103.4 |  |  | 10.8 | 114.2 | 116.6 | 114.2 | 114.1 | 97.7 | 117.3 | 98.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Devout Robe (16690) | 85.1 |  |  | 8.7 | 93.8 | 97.4 | 93.8 | 96.3 | 83.8 | 97.4 | 82.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | The Postmaster's Tunic (13388) | 88.8 |  |  | 5.2 | 94.0 | 97.0 | 94.0 | 95.3 | 84.3 | 96.5 | 81.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 154 | Magister's Robes (16688) | 76.3 |  |  | 8.7 | 85.0 | 90.6 | 85.0 | 85.9 | 76.8 | 87.4 | 76.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 211 | Twilight Cultist Robe (20407) | 20.1 |  |  |  | 20.1 | 19.9 | 20.1 | 17.2 | 14.9 | 19.0 | 16.5 | unvalued: set not in the sim |  |

## wrist (51 of 1471 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Magistrate's Cuffs (18726) | 94.9 |  |  |  | 94.9 | 96.1 | 94.9 | 102.7 | 79.7 | 128.7 | 146.4 | top |  |
| 2 | Forest Stalker's Bracers (19587) | 84.3 |  |  |  | 84.3 | 83.4 | 84.3 | 90.5 | 83.9 | 115.1 | 138.5 | top |  |
| 3 | Beaststalker's Bindings (16681) | 88.7 |  |  | 6.9 | 95.6 | 94.4 | 95.6 | 97.5 | 89.3 | 118.2 | 132.6 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Time-Forgotten Bindings (287041) | 83.8 |  |  |  | 83.8 | 128.8 | 83.8 | 80.8 | 69.4 | 83.0 | 66.9 | top |  |
| 5 | Blackmist Armguards (12966) | 73.6 |  |  |  | 73.6 | 125.5 | 73.6 | 72.3 | 66.4 | 77.0 | 61.3 | top |  |
| 6 | Forest Stalker's Bracers (19589) | 74.0 |  |  |  | 74.0 | 73.2 | 74.0 | 79.6 | 73.8 | 101.5 | 122.6 | top |  |
| 7 | Slashclaw Bracers (13211) | 74.9 |  |  |  | 74.9 | 121.8 | 74.9 | 74.5 | 64.4 | 86.0 | 86.0 | top, guide |  |
| 8 | Shadowcraft Bracers (16710) | 65.3 |  |  | 6.9 | 72.2 | 71.4 | 72.2 | 76.8 | 71.4 | 95.9 | 113.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Malefic Bracers (18700) | 88.8 |  |  |  | 88.8 | 86.9 | 88.8 | 93.4 | 80.3 | 108.0 | 112.3 | top |  |
| 10 | Marksman Bands (18296) | 83.5 |  |  |  | 83.5 | 82.1 | 83.5 | 84.2 | 76.2 | 101.3 | 110.6 | top |  |
| 11 | Rubicund Armguards (11679) | 98.0 |  |  |  | 98.0 | 95.9 | 98.0 | 98.3 | 87.9 | 109.8 | 107.6 | top, guide |  |
| 12 | Blackmaw Bindings (287030) | 68.6 |  |  |  | 68.6 | 69.6 | 68.6 | 69.4 | 62.8 | 90.3 | 108.2 | top |  |
| 13 | Pyremail Wristguards of Stamina (11765, suffix 287) | 88.5 |  |  |  | 88.5 | 85.4 | 88.5 | 86.4 | 74.6 | 87.0 | 70.3 | top |  |
| 13 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 87.5 |  |  |  | 87.5 | 86.2 | 87.5 | 88.7 | 78.8 | 102.1 | 106.3 | top, current |  |
| 14 | Masterwork Bracers of Shadow Protection (10265, suffix 990414) | 82.1 |  |  |  | 82.1 | 89.4 | 82.1 | 77.4 | 71.6 | 85.6 | 68.7 | top |  |
| 14 | Masterwork Bracers of Stamina (10265, suffix 287) | 87.7 |  |  |  | 87.7 | 84.1 | 87.7 | 84.6 | 74.0 | 86.3 | 69.6 | top |  |
| 14 | Masterwork Bracers of the Monkey (10265, suffix 611) | 86.8 |  |  |  | 86.8 | 84.8 | 86.8 | 87.0 | 78.2 | 101.4 | 105.7 | top |  |
| 15 | Satyrhide Armbands (270125) | 65.4 |  |  |  | 65.4 | 68.2 | 65.4 | 66.2 | 61.1 | 86.6 | 105.6 | top |  |
| 16 | Triumphant Bracers of Shadow Protection (15679, suffix 990414) | 81.6 |  |  |  | 81.6 | 88.9 | 81.6 | 77.0 | 71.2 | 85.2 | 68.3 | top |  |
| 16 | Triumphant Bracers of Stamina (15679, suffix 287) | 87.2 |  |  |  | 87.2 | 83.6 | 87.2 | 84.1 | 73.7 | 85.8 | 69.2 | top |  |
| 16 | Triumphant Bracers of the Monkey (15679, suffix 611) | 86.2 |  |  |  | 86.2 | 84.3 | 86.2 | 86.5 | 77.8 | 100.9 | 105.3 | top |  |
| 17 | Mercurial Bracers of Agility (10156, suffix 267) | 60.3 |  |  |  | 60.3 | 60.9 | 60.3 | 61.2 | 56.5 | 82.7 | 103.6 | top |  |
| 17 | Mercurial Bracers of Shadow Protection (10156, suffix 990414) | 81.1 |  |  |  | 81.1 | 88.4 | 81.1 | 76.6 | 70.8 | 84.7 | 67.9 | top |  |
| 17 | Mercurial Bracers of Stamina (10156, suffix 287) | 86.7 |  |  |  | 86.7 | 83.1 | 86.7 | 83.7 | 73.3 | 85.3 | 68.8 | top |  |
| 17 | Mercurial Bracers of the Beast (10156, suffix 990420) | 85.3 |  |  |  | 85.3 | 82.8 | 85.3 | 84.3 | 75.3 | 93.8 | 90.8 | top |  |
| 17 | Mercurial Bracers of the Monkey (10156, suffix 610) | 84.1 |  |  |  | 84.1 | 82.2 | 84.1 | 84.1 | 75.5 | 97.2 | 99.9 | top |  |
| 18 | Magnificent Bracers of Agility (15668, suffix 267) | 59.3 |  |  |  | 59.3 | 59.8 | 59.3 | 60.3 | 55.7 | 81.7 | 102.7 | top |  |
| 18 | Magnificent Bracers of Stamina (15668, suffix 287) | 85.6 |  |  |  | 85.6 | 82.0 | 85.6 | 82.8 | 72.5 | 84.3 | 67.9 | top |  |
| 18 | Magnificent Bracers of the Monkey (15668, suffix 610) | 83.1 |  |  |  | 83.1 | 81.1 | 83.1 | 83.2 | 74.7 | 96.2 | 99.1 | top |  |
| 19 | Deepfury Bracers (13120) | 56.8 |  |  |  | 56.8 | 56.6 | 56.8 | 61.1 | 56.9 | 80.7 | 100.8 | top |  |
| 20 | Demon Howl Wristguards (18394) | 100.5 |  |  |  | 100.5 | 96.3 | 100.5 | 97.3 | 85.3 | 98.9 | 80.2 | top |  |
| 21 | Bindings of The Five Thunders (227001) | 86.0 |  |  | 6.9 | 92.9 | 99.6 | 92.9 | 88.3 | 78.5 | 94.0 | 78.0 | top |  |
| 22 | Bands of The Five Thunders (227017) | 92.1 |  |  | 6.9 | 99.0 | 99.0 | 99.0 | 95.1 | 85.5 | 98.2 | 85.0 | top |  |
| 23 | Lordly Armguards (13135) | 84.9 |  |  |  | 84.9 | 85.1 | 84.9 | 85.4 | 74.8 | 96.9 | 96.4 | top |  |
| 24 | Engraved Bracers of Agility (10229, suffix 212) | 56.4 |  |  |  | 56.4 | 56.9 | 56.4 | 57.2 | 52.8 | 77.3 | 96.8 | top |  |
| 24 | Engraved Bracers of the Monkey (10229, suffix 608) | 78.5 |  |  |  | 78.5 | 76.7 | 78.5 | 78.6 | 70.7 | 91.6 | 95.4 | top |  |
| 25 | Impenetrable Bindings of Agility (15659, suffix 212) | 55.9 |  |  |  | 55.9 | 56.4 | 55.9 | 56.7 | 52.4 | 76.8 | 96.3 | top |  |
| 25 | Impenetrable Bindings of the Monkey (15659, suffix 608) | 78.0 |  |  |  | 78.0 | 76.2 | 78.0 | 78.2 | 70.3 | 91.1 | 95.0 | top |  |
| 26 | Darkwater Bracers of Agility (10800, suffix 267) | 48.5 |  |  |  | 48.5 | 56.1 | 48.5 | 51.6 | 51.1 | 75.5 | 95.9 | top |  |
| 28 | Yeti Hide Bracers (19113) | 82.7 |  |  |  | 82.7 | 79.9 | 82.7 | 85.5 | 77.1 | 95.7 | 95.8 | top |  |
| 30 | Bindings of Elements (16671) | 69.7 |  |  | 8.7 | 78.4 | 93.4 | 78.4 | 76.0 | 65.8 | 78.9 | 67.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Shamanic Wristguards (280069) | 89.5 |  |  |  | 89.5 | 88.8 | 89.5 | 87.6 | 75.5 | 89.9 | 72.7 | top |  |
| 39 | Bracers of The Five Thunders (227009) | 79.9 |  |  | 6.9 | 86.8 | 87.5 | 86.8 | 84.1 | 72.6 | 87.4 | 74.0 | top |  |
| 40 | Windtalker's Wristguards (19582) | 86.9 |  |  |  | 86.9 | 86.7 | 86.9 | 83.6 | 72.3 | 86.5 | 73.2 | top |  |
| 46 | Twilight Void Bracers (13528) | 68.7 |  |  |  | 68.7 | 85.3 | 68.7 | 61.7 | 60.7 | 74.5 | 63.0 | top |  |
| 48 | Elven Chain Wristguards (269501) | 84.5 |  |  |  | 84.5 | 82.1 | 84.5 | 79.1 | 69.4 | 82.3 | 68.4 | top |  |
| 49 | Brazecore Armguards (13179) | 83.2 |  |  |  | 83.2 | 83.0 | 83.2 | 81.0 | 69.8 | 83.8 | 68.5 | top |  |
| 80 | Dreadmist Bracers (16703) | 51.7 |  |  | 8.7 | 60.4 | 61.2 | 60.4 | 62.0 | 55.3 | 62.0 | 52.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Magister's Bindings (16683) | 39.3 |  |  | 8.7 | 48.0 | 53.8 | 48.0 | 49.3 | 43.1 | 51.3 | 41.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Devout Bracers (16697) | 40.0 |  |  | 8.7 | 48.6 | 49.5 | 48.6 | 50.5 | 43.8 | 50.8 | 42.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Wildheart Bracers (16714) | 31.4 |  |  | 10.8 | 42.2 | 45.9 | 42.2 | 40.7 | 38.1 | 42.5 | 40.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (49 of 1736 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Quickdraw Gloves (18377) | 115.6 |  |  |  | 115.6 | 124.7 | 115.6 | 131.1 | 109.0 | 180.6 | 235.2 | top |  |
| 2 | Theramore Gloves (271948) | 129.8 |  |  |  | 129.8 | 127.8 | 129.8 | 139.0 | 128.2 | 173.4 | 203.6 | top |  |
| 3 | Voone's Vice Grips (13963) | 121.6 |  |  |  | 121.6 | 190.7 | 121.6 | 119.4 | 106.3 | 133.8 | 129.9 | top, guide |  |
| 4 | Gauntlets of Deftness (22410) | 143.8 |  |  |  | 143.8 | 143.6 | 143.8 | 143.0 | 129.4 | 172.9 | 189.5 | top, guide |  |
| 5 | Plaguebat Fur Gloves (18744) | 119.7 |  |  |  | 119.7 | 129.7 | 119.7 | 127.2 | 112.4 | 164.7 | 186.3 | top |  |
| 6 | Theramore Gloves (271949) | 109.1 |  |  |  | 109.1 | 107.5 | 109.1 | 116.7 | 107.8 | 146.2 | 172.5 | top |  |
| 7 | Desertstalkers's Gauntlets (20713) | 140.6 |  |  |  | 140.6 | 140.3 | 140.6 | 141.5 | 127.7 | 164.6 | 172.4 | top |  |
| 8 | Gauntlets of The Five Thunders (227006) | 113.7 |  |  | 6.9 | 120.6 | 169.9 | 120.6 | 116.3 | 101.9 | 120.5 | 102.4 | top |  |
| 9 | Theramore Handguards (271950) | 165.6 |  |  |  | 165.6 | 167.5 | 165.6 | 155.6 | 138.0 | 162.5 | 138.9 | top | yes |
| 10 | Skyfury Gauntlets (20133) | 125.0 |  |  |  | 125.0 | 167.5 | 125.0 | 118.1 | 106.8 | 119.9 | 105.6 | top |  |
| 11 | Darkspinner Claws (13532) | 112.6 |  |  |  | 112.6 | 165.8 | 112.6 | 102.8 | 96.1 | 116.2 | 94.0 | top |  |
| 12 | Albinofur Grips (280026) | 138.9 |  | 1.4 |  | 140.3 | 136.6 | 140.3 | 139.4 | 124.7 | 157.3 | 155.9 | top |  |
| 13 | Beaststalker's Gloves (16676) | 117.7 |  |  | 6.9 | 124.6 | 125.4 | 124.6 | 126.0 | 112.0 | 147.2 | 154.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Scalegut Clenchers (275616) | 138.9 |  |  |  | 138.9 | 134.9 | 138.9 | 137.6 | 123.3 | 154.4 | 150.5 | top, guide |  |
| 15 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 125.8 |  |  |  | 125.8 | 122.9 | 125.8 | 126.1 | 113.3 | 146.3 | 151.4 | top |  |
| 15 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 124.1 |  |  |  | 124.1 | 121.4 | 124.1 | 124.6 | 112.2 | 146.1 | 153.7 | top |  |
| 16 | Masterwork Gauntlets of Agility (10268, suffix 363) | 87.7 |  |  |  | 87.7 | 88.5 | 87.7 | 88.5 | 81.5 | 118.8 | 147.7 | top |  |
| 16 | Masterwork Gauntlets of Shadow Protection (10268, suffix 990365) | 116.8 |  |  |  | 116.8 | 127.0 | 116.8 | 110.0 | 101.6 | 121.6 | 97.7 | top |  |
| 16 | Masterwork Gauntlets of Stamina (10268, suffix 338) | 124.6 |  |  |  | 124.6 | 119.5 | 124.6 | 120.0 | 105.0 | 122.5 | 99.0 | top |  |
| 16 | Masterwork Gauntlets of the Monkey (10268, suffix 622) | 121.7 |  |  |  | 121.7 | 119.0 | 121.7 | 121.4 | 108.9 | 140.5 | 144.6 | top |  |
| 17 | Triumphant Gauntlets of Agility (15682, suffix 363) | 87.7 |  |  |  | 87.7 | 88.5 | 87.7 | 88.5 | 81.5 | 118.8 | 147.7 | top |  |
| 17 | Triumphant Gauntlets of Shadow Protection (15682, suffix 990365) | 116.8 |  |  |  | 116.8 | 127.0 | 116.8 | 110.0 | 101.6 | 121.6 | 97.7 | top |  |
| 17 | Triumphant Gauntlets of Stamina (15682, suffix 338) | 124.6 |  |  |  | 124.6 | 119.5 | 124.6 | 120.0 | 105.0 | 122.5 | 99.0 | top |  |
| 17 | Triumphant Gauntlets of the Monkey (15682, suffix 622) | 121.7 |  |  |  | 121.7 | 119.0 | 121.7 | 121.4 | 108.9 | 140.5 | 144.6 | top |  |
| 18 | Mercurial Gauntlets of the Monkey (10161, suffix 622) | 120.2 |  |  |  | 120.2 | 117.4 | 120.2 | 120.0 | 107.7 | 139.0 | 143.3 | top |  |
| 18 | Mercurial Gauntlets of the Monkey (10161, suffix 621) | 118.4 |  |  |  | 118.4 | 115.9 | 118.4 | 118.5 | 106.6 | 138.8 | 145.6 | top |  |
| 19 | Storm Gauntlets (12632) | 92.0 | 5.4 |  |  | 97.4 | 144.3 | 97.4 | 90.0 | 80.6 | 94.6 | 81.9 | top |  |
| 20 | Savage Gladiator Grips (11730) | 124.7 |  |  | 4.0 | 128.7 | 128.6 | 128.7 | 127.6 | 114.8 | 142.0 | 139.4 | top |  |
| 21 | Magnificent Gauntlets of Agility (15672, suffix 362) | 83.8 |  |  |  | 83.8 | 84.5 | 83.8 | 84.5 | 77.8 | 113.4 | 140.9 | top |  |
| 21 | Magnificent Gauntlets of Stamina (15672, suffix 337) | 118.9 |  |  |  | 118.9 | 114.1 | 118.9 | 114.5 | 100.2 | 116.9 | 94.5 | top |  |
| 21 | Magnificent Gauntlets of the Monkey (15672, suffix 620) | 116.0 |  |  |  | 116.0 | 113.5 | 116.0 | 115.9 | 104.1 | 134.9 | 140.1 | top |  |
| 22 | Engraved Gauntlets of the Monkey (10232, suffix 620) | 114.5 |  |  |  | 114.5 | 112.0 | 114.5 | 114.5 | 102.9 | 133.4 | 138.8 | top |  |
| 23 | Theramore Handguards (271951) | 136.7 |  |  |  | 136.7 | 138.2 | 136.7 | 128.1 | 113.5 | 133.9 | 114.6 | top |  |
| 24 | Gauntlets of Elements (16672) | 79.9 |  |  | 8.7 | 88.5 | 133.6 | 88.5 | 84.1 | 71.4 | 89.2 | 76.6 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Gauntlets of Accuracy (18349) | 82.5 |  |  |  | 82.5 | 131.3 | 82.5 | 82.4 | 71.7 | 106.1 | 122.3 | top |  |
| 26 | Impenetrable Gauntlets of the Monkey (15662, suffix 617) | 108.8 |  |  |  | 108.8 | 106.5 | 108.8 | 108.4 | 97.3 | 126.1 | 130.7 | top |  |
| 27 | Ornate Gauntlets of the Monkey (10121, suffix 617) | 108.0 |  |  |  | 108.0 | 105.7 | 108.0 | 107.7 | 96.7 | 125.3 | 130.0 | top |  |
| 28 | Molten Fists (11814) | 114.3 |  |  |  | 114.3 | 115.3 | 114.3 | 113.8 | 101.2 | 128.6 | 129.9 | top |  |
| 29 | Shadowcraft Gloves (16712) | 87.3 |  |  | 6.9 | 94.2 | 92.8 | 94.2 | 99.7 | 89.0 | 118.6 | 129.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Edgemaster's Handguards (14551) | 86.3 |  | 19.0 |  | 105.3 | 126.7 | 105.3 | 107.3 | 75.3 | 92.6 | 95.2 | top |  |
| 35 | Fists of The Five Thunders (227022) | 118.2 |  |  | 6.9 | 125.1 | 122.1 | 125.1 | 119.9 | 109.7 | 121.5 | 109.8 | top |  |
| 45 | Dreadmist Wraps (16705) | 62.0 |  |  | 8.7 | 70.6 | 118.4 | 70.6 | 73.5 | 62.7 | 73.6 | 59.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Bloodmail Gauntlets (14615) | 113.8 |  |  | 4.2 | 118.0 | 114.5 | 118.0 | 113.0 | 102.6 | 114.5 | 102.8 | top |  |
| 61 | Grasp of The Five Thunders (227014) | 104.0 |  |  | 6.9 | 110.9 | 111.7 | 110.9 | 107.6 | 91.7 | 112.2 | 94.3 | set partner |  |
| 99 | Stormshroud Gloves (21278) | 39.4 |  |  | 0.3 | 39.7 | 84.5 | 39.7 | 36.5 | 34.2 | 36.0 | 35.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 105 | Cadaverous Gloves (14640) | 75.3 |  |  | 0.8 | 76.2 | 73.6 | 76.2 | 73.2 | 64.8 | 74.6 | 63.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 120 | Magister's Gloves (16684) | 52.6 |  |  | 8.7 | 61.3 | 63.6 | 61.3 | 63.6 | 54.8 | 64.4 | 54.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Devout Gloves (16692) | 49.8 |  |  | 8.7 | 58.5 | 59.7 | 58.5 | 61.1 | 51.5 | 61.9 | 51.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Wildheart Gloves (16717) | 35.8 |  |  | 10.8 | 46.6 | 49.2 | 46.6 | 46.6 | 37.6 | 49.5 | 43.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (51 of 1588 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmaw Chain Belt (280067) | 133.3 |  |  |  | 133.3 | 139.8 | 133.3 | 146.1 | 135.5 | 194.3 | 247.8 | top, current |  |
| 2 | Vosh'gajin's Strand (13962) | 92.0 |  |  |  | 92.0 | 99.8 | 92.0 | 108.8 | 92.8 | 153.8 | 217.4 | top |  |
| 3 | Veilpiercer Girdle (280070) | 114.7 |  |  |  | 114.7 | 118.2 | 114.7 | 128.1 | 98.8 | 172.3 | 212.3 | top |  |
| 4 | Nagmara's Whipping Belt (11866) | 107.2 |  |  |  | 107.2 | 109.7 | 107.2 | 116.8 | 89.4 | 151.0 | 178.3 | top |  |
| 5 | Girdle of The Five Thunders (227018) | 108.6 |  |  | 6.9 | 115.5 | 163.8 | 115.5 | 110.1 | 98.7 | 114.3 | 98.8 | top |  |
| 6 | Scalegut Belt (275617) | 131.7 |  |  |  | 131.7 | 128.3 | 131.7 | 132.0 | 119.2 | 152.3 | 155.7 | top, guide |  |
| 7 | Sash of the Grand Hunt (22207) | 125.2 |  |  |  | 125.2 | 124.1 | 125.2 | 126.5 | 114.2 | 147.8 | 155.6 | top |  |
| 8 | Belt of the Trickster (22325) | 89.7 |  |  |  | 89.7 | 88.9 | 89.7 | 96.5 | 89.3 | 124.5 | 151.6 | top |  |
| 9 | Dinosaur Hide Belt (287040) | 130.1 |  |  |  | 130.1 | 126.4 | 130.1 | 130.4 | 116.7 | 147.5 | 147.2 | top |  |
| 10 | Bloodmail Belt (14614) | 118.9 |  |  | 4.2 | 123.1 | 123.1 | 123.1 | 123.3 | 111.8 | 141.7 | 147.0 | top |  |
| 11 | Warpwood Binding (18393) | 117.2 |  |  |  | 117.2 | 113.9 | 117.2 | 117.5 | 108.3 | 134.1 | 145.8 | top, guide |  |
| 12 | Marksman's Girdle (22232) | 85.6 |  |  |  | 85.6 | 134.5 | 85.6 | 87.5 | 79.7 | 117.8 | 145.7 | top |  |
| 13 | Foresight Girdle of Shadow Protection (13387, suffix 990386) | 110.3 |  |  |  | 110.3 | 119.7 | 110.3 | 103.7 | 95.7 | 114.7 | 92.3 | top |  |
| 13 | Foresight Girdle of the Monkey (13387, suffix 621) | 117.9 |  |  |  | 117.9 | 115.4 | 117.9 | 118.1 | 106.2 | 138.3 | 145.2 | top |  |
| 13 | Foresight Girdle of the Monkey (13387, suffix 622) | 119.6 |  |  |  | 119.6 | 116.9 | 119.6 | 119.6 | 107.4 | 138.5 | 142.9 | top |  |
| 14 | Masterwork Girdle of Shadow Protection (10269, suffix 990386) | 106.4 |  |  |  | 106.4 | 115.9 | 106.4 | 100.3 | 92.8 | 111.0 | 89.0 | top |  |
| 14 | Masterwork Girdle of the Monkey (10269, suffix 621) | 114.0 |  |  |  | 114.0 | 111.5 | 114.0 | 114.7 | 103.3 | 134.6 | 142.0 | top |  |
| 14 | Masterwork Girdle of the Monkey (10269, suffix 622) | 115.7 |  |  |  | 115.7 | 113.0 | 115.7 | 116.2 | 104.5 | 134.8 | 139.7 | top |  |
| 15 | Mercurial Girdle of Shadow Protection (10154, suffix 990386) | 105.6 |  |  |  | 105.6 | 115.1 | 105.6 | 99.7 | 92.2 | 110.2 | 88.4 | top |  |
| 15 | Mercurial Girdle of the Monkey (10154, suffix 621) | 113.2 |  |  |  | 113.2 | 110.8 | 113.2 | 114.0 | 102.8 | 133.9 | 141.3 | top |  |
| 15 | Mercurial Girdle of the Monkey (10154, suffix 622) | 114.9 |  |  |  | 114.9 | 112.2 | 114.9 | 115.5 | 103.9 | 134.0 | 139.0 | top |  |
| 16 | Stormpike Mail Girdle (19092) | 117.1 |  |  |  | 117.1 | 117.8 | 117.1 | 117.2 | 105.6 | 135.1 | 139.4 | top, guide |  |
| 17 | Triumphant Girdle of Agility (15683, suffix 362) | 78.6 |  |  |  | 78.6 | 79.3 | 78.6 | 80.0 | 74.0 | 108.5 | 136.6 | top |  |
| 17 | Triumphant Girdle of Shadow Protection (15683, suffix 990386) | 104.8 |  |  |  | 104.8 | 114.3 | 104.8 | 99.0 | 91.6 | 109.5 | 87.8 | top |  |
| 17 | Triumphant Girdle of Stamina (15683, suffix 337) | 113.7 |  |  |  | 113.7 | 108.9 | 113.7 | 110.0 | 96.3 | 112.0 | 90.2 | top |  |
| 17 | Triumphant Girdle of the Beast (15683, suffix 990373) | 112.6 |  |  |  | 112.6 | 109.3 | 112.6 | 111.7 | 99.7 | 124.1 | 120.0 | top |  |
| 17 | Triumphant Girdle of the Monkey (15683, suffix 620) | 110.8 |  |  |  | 110.8 | 108.4 | 110.8 | 111.4 | 100.2 | 129.9 | 135.8 | top |  |
| 18 | Girdle of Beastial Fury (11686) | 89.3 |  |  |  | 89.3 | 90.6 | 89.3 | 95.4 | 75.5 | 118.3 | 135.1 | top |  |
| 19 | Frostbite Girdle (14502) | 100.5 |  |  |  | 100.5 | 97.9 | 100.5 | 105.3 | 95.8 | 124.3 | 134.8 | top |  |
| 20 | Magnificent Belt of the Monkey (15673, suffix 620) | 109.5 |  |  |  | 109.5 | 107.1 | 109.5 | 110.3 | 99.3 | 128.7 | 134.7 | top |  |
| 21 | Serpentine Sash (13118) | 97.0 |  |  |  | 97.0 | 94.5 | 97.0 | 101.8 | 92.7 | 119.7 | 129.5 | top |  |
| 22 | Shadowcraft Belt (16713) | 84.2 |  |  | 6.9 | 91.1 | 89.7 | 91.1 | 97.0 | 86.6 | 115.6 | 127.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Engraved Girdle of the Monkey (10233, suffix 617) | 103.8 |  |  |  | 103.8 | 101.5 | 103.8 | 104.1 | 93.7 | 121.4 | 126.6 | top |  |
| 24 | Broodwatcher's Belt (275620) | 126.0 |  |  |  | 126.0 | 121.2 | 126.0 | 121.5 | 107.2 | 124.1 | 100.7 | top |  |
| 25 | Heavy Scorpid Belt (15082) | 103.1 |  |  |  | 103.1 | 100.8 | 103.1 | 103.5 | 93.1 | 120.7 | 126.0 | top |  |
| 29 | Beaststalker's Belt (16680) | 95.1 |  |  | 6.9 | 102.0 | 103.2 | 102.0 | 102.5 | 90.6 | 118.9 | 123.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Cord of The Five Thunders (227008) | 114.8 |  |  | 6.9 | 121.7 | 119.9 | 121.7 | 116.7 | 106.9 | 117.9 | 106.3 | top |  |
| 37 | Stormseeker's Girdle (272399) | 116.7 |  |  |  | 116.7 | 120.5 | 116.7 | 111.5 | 99.9 | 115.6 | 99.8 | top |  |
| 38 | Sash of The Five Thunders (227010) | 113.1 |  |  | 6.9 | 120.0 | 119.2 | 120.0 | 117.0 | 102.6 | 119.5 | 102.9 | top |  |
| 41 | Highlander's Chain Girdle (20043) | 105.9 |  |  | 11.0 | 116.9 | 110.9 | 116.9 | 112.0 | 102.3 | 112.2 | 100.9 | top |  |
| 42 | Highlander's Mail Girdle (20044) | 107.6 |  |  | 8.9 | 116.5 | 115.0 | 116.5 | 112.1 | 102.4 | 112.9 | 101.6 | top |  |
| 43 | Windseeker's Belt (272410) | 115.7 |  |  |  | 115.7 | 113.2 | 115.7 | 110.0 | 98.3 | 114.7 | 99.4 | top |  |
| 61 | Cadaverous Belt (14636) | 81.0 |  |  | 0.8 | 81.9 | 83.1 | 81.9 | 86.5 | 78.6 | 98.8 | 106.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 68 | Cord of Elements (16673) | 87.2 |  |  | 8.7 | 95.9 | 102.2 | 95.9 | 92.1 | 80.4 | 98.0 | 83.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Highlander's Cloth Girdle (20047) | 85.8 |  |  | 8.9 | 94.7 | 91.8 | 94.7 | 91.1 | 84.6 | 91.1 | 84.0 | set partner |  |
| 80 | Highlander's Lizardhide Girdle (20046) | 84.9 |  |  | 8.9 | 93.7 | 93.0 | 93.7 | 90.7 | 83.7 | 90.7 | 83.4 | set partner |  |
| 81 | Highlander's Leather Girdle (20045) | 83.2 |  |  | 9.3 | 92.4 | 87.2 | 92.4 | 88.9 | 81.9 | 88.3 | 81.0 | set partner |  |
| 101 | Wildheart Belt (16716) | 66.6 |  |  | 10.8 | 77.4 | 79.9 | 77.4 | 78.0 | 68.4 | 79.4 | 67.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Dreadmist Belt (16702) | 60.5 |  |  | 8.7 | 69.1 | 72.9 | 69.1 | 71.1 | 62.5 | 72.3 | 60.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Magister's Belt (16685) | 49.4 |  |  | 8.7 | 58.1 | 64.2 | 58.1 | 58.4 | 53.7 | 59.9 | 52.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Devout Belt (16696) | 39.3 |  |  | 8.7 | 48.0 | 52.4 | 48.0 | 49.6 | 43.7 | 50.5 | 44.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (52 of 1975 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warstrife Leggings (11821) | 165.8 |  |  |  | 165.8 | 174.1 | 165.8 | 186.6 | 159.1 | 246.5 | 309.0 | top |  |
| 2 | Sentinel's Chain Leggings (22748) | 210.7 |  |  |  | 210.7 | 253.7 | 210.7 | 214.5 | 197.5 | 260.9 | 300.0 | top, current |  |
| 3 | Legguards of the Chromatic Defier (12903) | 207.2 |  |  |  | 207.2 | 210.5 | 207.2 | 208.7 | 191.6 | 255.9 | 283.2 | top, guide |  |
| 4 | Sentinel's Leather Pants (22749) | 205.4 |  |  |  | 205.4 | 197.6 | 205.4 | 213.1 | 195.4 | 246.7 | 268.6 | top |  |
| 5 | Tristam Legguards (12964) | 173.8 |  |  |  | 173.8 | 181.7 | 173.8 | 182.5 | 166.0 | 223.5 | 259.7 | top, guide |  |
| 6 | Leggings of Freedom and Sorrow (270115) | 150.7 |  |  |  | 150.7 | 152.6 | 150.7 | 164.1 | 135.5 | 214.5 | 259.5 | top |  |
| 7 | Cured Staghide Leggings (276339) | 132.3 |  |  |  | 132.3 | 135.9 | 132.3 | 145.7 | 117.3 | 197.7 | 248.0 | top |  |
| 8 | Spearfisher's Waders (287031) | 127.2 |  |  |  | 127.2 | 139.3 | 127.2 | 133.7 | 124.3 | 181.4 | 234.5 | top |  |
| 9 | Blademaster Leggings (12963) | 84.6 |  |  |  | 84.6 | 146.1 | 84.6 | 103.1 | 100.8 | 151.6 | 231.4 | top |  |
| 10 | Beaststalker's Pants (16678) | 151.6 |  |  | 6.9 | 158.5 | 160.6 | 158.5 | 161.1 | 144.8 | 199.7 | 227.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Leggings of Destruction (18524) | 194.3 |  |  |  | 194.3 | 189.9 | 194.3 | 192.7 | 174.7 | 212.0 | 211.9 | top, guide |  |
| 12 | Savage Gladiator Leggings (11728) | 174.6 |  |  | 4.0 | 178.6 | 174.7 | 178.6 | 178.3 | 160.8 | 205.3 | 211.4 | top |  |
| 13 | Kilt of The Five Thunders (227005) | 153.0 |  |  | 6.9 | 159.9 | 209.6 | 159.9 | 151.7 | 132.9 | 158.7 | 135.8 | top |  |
| 14 | Masterwork Legplates of Agility (10273, suffix 371) | 123.5 |  |  |  | 123.5 | 124.5 | 123.5 | 124.2 | 114.3 | 166.3 | 205.9 | top |  |
| 14 | Masterwork Legplates of Shadow Protection (10273, suffix 990562) | 162.2 |  |  |  | 162.2 | 176.0 | 162.2 | 152.4 | 140.6 | 168.5 | 135.6 | top |  |
| 14 | Masterwork Legplates of Stamina (10273, suffix 345) | 171.1 |  |  |  | 171.1 | 164.3 | 171.1 | 164.2 | 143.7 | 168.0 | 136.0 | top |  |
| 14 | Masterwork Legplates of the Monkey (10273, suffix 638) | 171.0 |  |  |  | 171.0 | 167.3 | 171.0 | 170.5 | 153.1 | 198.4 | 205.9 | top |  |
| 15 | Sentinel's Lizardhide Pants (22750) | 187.7 |  |  |  | 187.7 | 188.9 | 187.7 | 188.9 | 168.3 | 205.8 | 195.9 | top |  |
| 16 | Plaguehound Leggings (18736) | 116.6 |  |  |  | 116.6 | 164.3 | 116.6 | 124.6 | 115.5 | 163.6 | 202.5 | top |  |
| 17 | Unbridled Leggings (18298) | 135.3 |  |  |  | 135.3 | 136.8 | 135.3 | 143.8 | 113.1 | 178.8 | 201.2 | top |  |
| 18 | Mercurial Legguards of Agility (10162, suffix 370) | 120.9 |  |  |  | 120.9 | 121.8 | 120.9 | 121.3 | 111.6 | 162.2 | 200.1 | top |  |
| 18 | Mercurial Legguards of Shadow Protection (10162, suffix 990562) | 161.2 |  |  |  | 161.2 | 175.0 | 161.2 | 151.5 | 139.8 | 167.5 | 134.8 | top |  |
| 18 | Mercurial Legguards of Stamina (10162, suffix 345) | 170.0 |  |  |  | 170.0 | 163.2 | 170.0 | 163.4 | 142.9 | 167.0 | 135.2 | top |  |
| 18 | Mercurial Legguards of the Monkey (10162, suffix 635) | 165.0 |  |  |  | 165.0 | 161.5 | 165.0 | 164.2 | 147.3 | 190.9 | 197.5 | top |  |
| 19 | Triumphant Legplates of Agility (15685, suffix 370) | 120.9 |  |  |  | 120.9 | 121.8 | 120.9 | 121.3 | 111.6 | 162.2 | 200.1 | top |  |
| 19 | Triumphant Legplates of Shadow Protection (15685, suffix 990562) | 161.2 |  |  |  | 161.2 | 175.0 | 161.2 | 151.5 | 139.8 | 167.5 | 134.8 | top |  |
| 19 | Triumphant Legplates of Stamina (15685, suffix 345) | 170.0 |  |  |  | 170.0 | 163.2 | 170.0 | 163.4 | 142.9 | 167.0 | 135.2 | top |  |
| 19 | Triumphant Legplates of the Monkey (15685, suffix 635) | 165.0 |  |  |  | 165.0 | 161.5 | 165.0 | 164.2 | 147.3 | 190.9 | 197.5 | top |  |
| 20 | Shadowcraft Pants (16709) | 125.2 |  |  | 6.9 | 132.1 | 130.5 | 132.1 | 141.1 | 126.5 | 173.8 | 198.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Magnificent Leggings of Agility (15676, suffix 370) | 118.5 |  |  |  | 118.5 | 119.5 | 118.5 | 119.3 | 109.9 | 159.9 | 198.2 | top |  |
| 21 | Magnificent Leggings of Shadow Protection (15676, suffix 990572) | 154.4 |  |  |  | 154.4 | 167.4 | 154.4 | 145.0 | 133.7 | 160.3 | 129.1 | top |  |
| 21 | Magnificent Leggings of Stamina (15676, suffix 344) | 164.4 |  |  |  | 164.4 | 157.8 | 164.4 | 157.9 | 138.1 | 161.5 | 130.7 | top |  |
| 21 | Magnificent Leggings of the Monkey (15676, suffix 635) | 162.7 |  |  |  | 162.7 | 159.2 | 162.7 | 162.1 | 145.6 | 188.6 | 195.6 | top |  |
| 23 | Bloodmail Legguards (14612) | 169.8 |  |  | 4.2 | 174.0 | 174.0 | 174.0 | 171.2 | 154.0 | 191.7 | 189.4 | top |  |
| 24 | Impenetrable Legguards of Stamina (15665, suffix 343) | 160.0 |  |  |  | 160.0 | 153.7 | 160.0 | 153.5 | 134.3 | 157.1 | 127.2 | top |  |
| 24 | Impenetrable Legguards of the Monkey (15665, suffix 632) | 156.7 |  |  |  | 156.7 | 153.4 | 156.7 | 155.8 | 139.8 | 181.1 | 187.3 | top |  |
| 25 | Engraved Leggings of the Monkey (10236, suffix 632) | 155.7 |  |  |  | 155.7 | 152.4 | 155.7 | 154.9 | 139.0 | 180.1 | 186.4 | top |  |
| 27 | Silvermoon Leggings (18378) | 169.9 |  |  |  | 169.9 | 174.9 | 169.9 | 165.1 | 144.9 | 180.2 | 163.1 | top |  |
| 30 | Legplates of The Five Thunders (227020) | 170.9 |  |  | 6.9 | 177.8 | 178.4 | 177.8 | 169.5 | 151.4 | 176.1 | 151.9 | top |  |
| 32 | Cenarion Reservist's Legguards (20702) | 160.1 |  |  |  | 160.1 | 157.1 | 160.1 | 151.9 | 137.7 | 176.6 | 175.1 | top |  |
| 34 | Legplates of the Chromatic Defier (12945) | 167.7 |  |  |  | 167.7 | 172.8 | 167.7 | 159.4 | 138.5 | 169.4 | 141.9 | top |  |
| 36 | Maelstrom Leggings (14522) | 167.1 |  |  |  | 167.1 | 167.6 | 167.1 | 161.0 | 140.0 | 166.5 | 138.8 | top |  |
| 45 | Leggings of The Five Thunders (227012) | 155.2 |  |  | 6.9 | 162.1 | 162.9 | 162.1 | 155.6 | 133.9 | 162.2 | 136.7 | top |  |
| 62 | Stormshroud Pants (15057) | 72.0 |  |  | 0.3 | 72.3 | 74.3 | 72.3 | 80.3 | 79.1 | 101.8 | 144.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 66 | Kilt of Elements (16668) | 126.3 |  |  | 8.7 | 134.9 | 141.3 | 134.9 | 128.1 | 109.2 | 137.0 | 115.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Cadaverous Leggings (14638) | 117.5 |  |  | 0.8 | 118.3 | 118.0 | 118.3 | 122.1 | 109.9 | 134.8 | 135.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 88 | Defias Enforcer's Legguards (276746) | 67.4 |  |  |  | 67.4 | 117.3 | 67.4 | 72.2 | 65.7 | 97.9 | 127.4 | unvalued: set not in the sim |  |
| 90 | Magister's Leggings (16687) | 72.9 |  |  | 8.7 | 81.5 | 126.6 | 81.5 | 84.8 | 71.7 | 85.9 | 70.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Wildheart Kilt (16719) | 105.8 |  |  | 10.8 | 116.6 | 117.2 | 116.6 | 116.6 | 102.1 | 119.4 | 101.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Dreadmist Leggings (16699) | 85.6 |  |  | 8.7 | 94.3 | 95.3 | 94.3 | 97.8 | 83.6 | 98.7 | 81.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | The Postmaster's Trousers (13389) | 79.4 |  |  | 5.2 | 84.6 | 87.8 | 84.6 | 87.0 | 75.5 | 88.1 | 73.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 132 | Devout Skirt (16694) | 74.6 |  |  | 8.7 | 83.2 | 85.1 | 83.2 | 86.8 | 73.2 | 87.9 | 72.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (48 of 1645 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ash Covered Boots (18716) | 119.6 |  |  |  | 119.6 | 127.8 | 119.6 | 137.6 | 122.9 | 190.0 | 252.3 | top |  |
| 2 | Wind Dancer Boots (13260) | 97.7 |  |  |  | 97.7 | 106.6 | 97.7 | 107.5 | 96.2 | 152.3 | 203.0 | top |  |
| 3 | Boots of Ferocity (22472) | 116.4 |  |  |  | 116.4 | 117.6 | 116.4 | 125.1 | 103.2 | 160.0 | 188.8 | top |  |
| 4 | Beaststalker's Boots (16675) | 127.1 |  |  | 6.9 | 134.0 | 133.5 | 134.0 | 135.2 | 123.6 | 165.3 | 186.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Highlander's Chain Greaves (20050) | 147.6 |  |  | 11.0 | 158.5 | 157.3 | 158.5 | 158.1 | 143.2 | 180.5 | 184.9 | top, current |  |
| 6 | Highlander's Mail Greaves (20051) | 147.6 |  |  | 8.9 | 156.4 | 155.2 | 156.4 | 156.0 | 141.1 | 178.4 | 182.8 | top |  |
| 7 | Drudge Boots (21532) | 149.9 |  |  |  | 149.9 | 145.9 | 149.9 | 151.9 | 139.4 | 176.7 | 182.7 | top |  |
| 8 | Timmy's Galoshes (13402) | 133.8 |  |  |  | 133.8 | 134.5 | 133.8 | 134.4 | 121.8 | 160.7 | 174.7 | top, guide |  |
| 9 | Bloodmail Boots (14616) | 120.1 |  |  | 4.2 | 124.3 | 172.6 | 124.3 | 120.9 | 108.6 | 135.5 | 133.3 | top |  |
| 10 | Flame Walkers (18047) | 112.8 |  |  |  | 112.8 | 119.5 | 112.8 | 118.5 | 105.6 | 145.3 | 169.9 | top |  |
| 11 | Swiftdart Battleboots (13284) | 130.2 |  |  |  | 130.2 | 130.8 | 130.2 | 130.7 | 118.3 | 155.6 | 168.0 | top, guide |  |
| 12 | Savage Gladiator Greaves (11731) | 132.0 |  |  | 4.0 | 136.0 | 133.4 | 136.0 | 135.8 | 122.8 | 158.3 | 166.0 | top, guide |  |
| 13 | Ravasaur Hide Footpads (279905) | 114.3 |  |  |  | 114.3 | 118.2 | 114.3 | 121.2 | 96.7 | 148.7 | 165.8 | top |  |
| 14 | Mongoose Boots (18506) | 97.3 |  |  |  | 97.3 | 96.5 | 97.3 | 103.6 | 95.7 | 133.4 | 161.4 | top |  |
| 15 | Octoclaw Chain Boots (280017) | 144.5 |  |  |  | 144.5 | 144.6 | 144.5 | 142.9 | 127.9 | 160.4 | 158.0 | top |  |
| 16 | Fleetfoot Greaves (11627) | 109.9 |  |  |  | 109.9 | 110.7 | 109.9 | 110.8 | 101.1 | 138.3 | 158.7 | top |  |
| 17 | Shadowcraft Boots (16711) | 92.9 |  |  | 6.9 | 99.8 | 113.3 | 99.8 | 105.4 | 97.7 | 132.7 | 157.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Windreaver Greaves (13967) | 98.0 |  |  |  | 98.0 | 147.7 | 98.0 | 97.2 | 89.0 | 127.2 | 153.1 | top |  |
| 19 | Masterwork Boots of Agility (10270, suffix 363) | 93.2 |  |  |  | 93.2 | 93.9 | 93.2 | 93.2 | 85.6 | 124.0 | 152.2 | top |  |
| 19 | Masterwork Boots of Shadow Protection (10270, suffix 990365) | 122.3 |  |  |  | 122.3 | 132.4 | 122.3 | 114.7 | 105.7 | 126.8 | 102.2 | top |  |
| 19 | Masterwork Boots of Stamina (10270, suffix 338) | 130.1 |  |  |  | 130.1 | 125.0 | 130.1 | 124.7 | 109.1 | 127.7 | 103.5 | top |  |
| 19 | Masterwork Boots of the Monkey (10270, suffix 622) | 127.2 |  |  |  | 127.2 | 124.4 | 127.2 | 126.0 | 112.9 | 145.6 | 149.1 | top |  |
| 20 | Triumphant Sabatons of Agility (15678, suffix 363) | 93.2 |  |  |  | 93.2 | 93.9 | 93.2 | 93.2 | 85.6 | 124.0 | 152.2 | top |  |
| 20 | Triumphant Sabatons of Shadow Protection (15678, suffix 990365) | 122.3 |  |  |  | 122.3 | 132.4 | 122.3 | 114.7 | 105.7 | 126.8 | 102.2 | top |  |
| 20 | Triumphant Sabatons of Stamina (15678, suffix 338) | 130.1 |  |  |  | 130.1 | 125.0 | 130.1 | 124.7 | 109.1 | 127.7 | 103.5 | top |  |
| 20 | Triumphant Sabatons of the Monkey (15678, suffix 622) | 127.2 |  |  |  | 127.2 | 124.4 | 127.2 | 126.0 | 112.9 | 145.6 | 149.1 | top |  |
| 21 | Highlander's Leather Boots (20052) | 122.8 |  |  | 9.3 | 132.0 | 128.7 | 132.0 | 132.9 | 120.3 | 149.6 | 151.4 | top |  |
| 22 | Greaves of Withering Despair (22240) | 102.7 |  |  |  | 102.7 | 151.2 | 102.7 | 96.6 | 85.7 | 100.7 | 85.7 | top |  |
| 24 | Mercurial Greaves of Stamina (10155, suffix 338) | 128.5 |  |  |  | 128.5 | 123.4 | 128.5 | 123.4 | 107.9 | 126.2 | 102.2 | top |  |
| 24 | Mercurial Greaves of the Monkey (10155, suffix 622) | 125.6 |  |  |  | 125.6 | 122.8 | 125.6 | 124.7 | 111.8 | 144.2 | 147.8 | top |  |
| 25 | Shadowy Mail Greaves (18694) | 146.1 |  |  |  | 146.1 | 150.9 | 146.1 | 139.2 | 125.9 | 148.5 | 120.2 | top |  |
| 29 | Dawn Treaders (19052) | 116.0 |  |  |  | 116.0 | 112.6 | 116.0 | 120.6 | 109.2 | 138.6 | 144.5 | top |  |
| 35 | Highlander's Lizardhide Boots (20053) | 120.8 |  |  | 8.9 | 129.6 | 128.1 | 129.6 | 129.4 | 116.8 | 141.3 | 136.3 | top |  |
| 36 | Slippers of The Five Thunders (227007) | 132.0 |  |  | 6.9 | 138.9 | 140.8 | 138.9 | 133.2 | 117.0 | 138.7 | 118.9 | top |  |
| 37 | Treads of The Five Thunders (227023) | 133.6 |  |  | 6.9 | 140.4 | 140.4 | 140.4 | 135.3 | 119.0 | 140.7 | 119.6 | top |  |
| 40 | Heavy Timbermaw Boots (19048) | 138.6 |  |  |  | 138.6 | 133.4 | 138.6 | 133.0 | 116.6 | 136.0 | 111.3 | top |  |
| 42 | Odious Greaves (18379) | 135.0 |  |  |  | 135.0 | 132.6 | 135.0 | 129.4 | 113.9 | 132.8 | 110.3 | top |  |
| 51 | Greaves of The Five Thunders (227015) | 118.8 |  |  | 6.9 | 125.7 | 126.6 | 125.7 | 122.3 | 102.9 | 127.8 | 106.3 | top |  |
| 70 | Highlander's Cloth Boots (20054) | 107.4 |  |  | 8.9 | 116.3 | 115.0 | 116.3 | 113.0 | 101.4 | 115.2 | 97.2 | set partner |  |
| 75 | Boots of Elements (16670) | 86.3 |  |  | 8.7 | 95.0 | 95.9 | 95.0 | 92.2 | 80.2 | 109.3 | 114.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Cadaverous Walkers (14641) | 113.0 |  |  | 0.8 | 113.8 | 109.0 | 113.8 | 111.4 | 98.1 | 112.4 | 91.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 95 | Dreadmist Sandals (16704) | 81.6 |  |  | 8.7 | 90.2 | 88.8 | 90.2 | 92.6 | 81.1 | 92.5 | 75.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Defias Enforcer's Prowlers (287021) | 86.7 |  |  |  | 86.7 | 82.9 | 86.7 | 85.7 | 75.7 | 85.9 | 69.8 | unvalued: set not in the sim |  |
| 110 | Wildheart Boots (16715) | 71.5 |  |  | 10.8 | 82.3 | 82.7 | 82.3 | 82.9 | 70.6 | 84.8 | 70.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | The Postmaster's Treads (13391) | 76.4 |  |  | 5.2 | 81.5 | 82.7 | 81.5 | 83.2 | 73.8 | 83.4 | 69.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 130 | Devout Sandals (16691) | 53.9 |  |  | 8.7 | 62.5 | 63.5 | 62.5 | 65.1 | 54.9 | 65.9 | 54.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Magister's Boots (16682) | 52.2 |  |  | 8.7 | 60.8 | 63.4 | 60.8 | 62.7 | 54.1 | 63.8 | 54.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Stormcloth Boots (10039) | 60.7 |  |  |  | 60.7 | 59.6 | 60.7 | 60.2 | 54.8 | 60.5 | 51.1 | unvalued: set not in the sim |  |

## finger (55 of 961 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drakeclaw Band of Eluding (10795, suffix 1769) | 41.5 |  |  |  | 41.5 | 53.1 | 41.5 | 61.0 | 53.2 | 109.7 | 182.3 | top, current |  |
| 1 | Drakeclaw Band of Stamina (10795, suffix 287) | 64.7 |  |  |  | 64.7 | 64.1 | 64.7 | 71.7 | 57.2 | 84.9 | 91.3 | top |  |
| 1 | Drakeclaw Band of the Monkey (10795, suffix 610) | 62.2 |  |  |  | 62.2 | 63.2 | 62.2 | 72.1 | 59.5 | 96.8 | 122.4 | top |  |
| 2 | Ring of Awareness (272409) | 70.7 |  |  |  | 70.7 | 74.3 | 70.7 | 83.0 | 60.0 | 115.6 | 148.9 | top |  |
| 3 | Prismatic Band of Eluding (12017, suffix 1773) | 28.2 |  |  |  | 28.2 | 37.3 | 28.2 | 43.4 | 44.0 | 78.5 | 134.5 | top |  |
| 3 | Prismatic Band of the Defender (12017, suffix 990423) | 58.7 |  |  |  | 58.7 | 59.0 | 58.7 | 65.1 | 51.9 | 78.8 | 87.5 | top |  |
| 3 | Prismatic Band of the Monkey (12017, suffix 613) | 52.3 |  |  |  | 52.3 | 50.5 | 52.3 | 58.0 | 53.3 | 69.0 | 77.3 | top |  |
| 4 | Jungle Ring of Eluding (12016, suffix 1770) | 26.6 |  |  |  | 26.6 | 35.6 | 26.6 | 41.4 | 42.1 | 75.3 | 129.6 | top |  |
| 4 | Jungle Ring of the Defender (12016, suffix 990424) | 55.4 |  |  |  | 55.4 | 55.9 | 55.4 | 61.6 | 48.8 | 75.4 | 84.9 | top |  |
| 4 | Jungle Ring of the Monkey (12016, suffix 611) | 48.9 |  |  |  | 48.9 | 47.4 | 48.9 | 54.5 | 50.2 | 65.6 | 74.7 | top |  |
| 5 | Band of the Steadfast Hero (22331) | 69.4 |  |  |  | 69.4 | 71.3 | 69.4 | 79.7 | 60.0 | 104.6 | 127.2 | top |  |
| 6 | Dark Iron Ring of Eluding (11945, suffix 1766) | 25.1 |  |  |  | 25.1 | 34.0 | 25.1 | 39.5 | 40.1 | 72.1 | 124.7 | top |  |
| 7 | Arctic Ring of Eluding (12014, suffix 1766) | 25.1 |  |  |  | 25.1 | 34.0 | 25.1 | 39.5 | 40.1 | 72.1 | 124.7 | top |  |
| 8 | Swamp Ring of Eluding (12015, suffix 1767) | 25.1 |  |  |  | 25.1 | 34.0 | 25.1 | 39.5 | 40.1 | 72.1 | 124.7 | top |  |
| 9 | Ezra's Seal of Authenticity (276396) | 62.6 |  |  |  | 62.6 | 66.1 | 62.6 | 74.0 | 63.1 | 96.2 | 120.9 | top |  |
| 10 | Ring of Demonic Potency (18315) | 59.2 |  |  |  | 59.2 | 61.7 | 59.2 | 68.9 | 50.3 | 93.9 | 117.9 | top |  |
| 11 | Jasper Link of Eluding (11978, suffix 1760) | 21.9 |  |  |  | 21.9 | 30.7 | 21.9 | 35.5 | 36.2 | 65.8 | 114.9 | top |  |
| 11 | Jasper Link of the Defender (11978, suffix 990244) | 51.4 |  |  |  | 51.4 | 52.1 | 51.4 | 57.5 | 45.1 | 71.4 | 81.7 | top |  |
| 12 | Peridot Circle of Eluding (11979, suffix 1760) | 21.9 |  |  |  | 21.9 | 30.7 | 21.9 | 35.5 | 36.2 | 65.8 | 114.9 | top |  |
| 12 | Peridot Circle of the Defender (11979, suffix 990424) | 55.4 |  |  |  | 55.4 | 55.9 | 55.4 | 61.6 | 48.8 | 75.4 | 84.9 | top |  |
| 12 | Peridot Circle of the Monkey (11979, suffix 611) | 48.9 |  |  |  | 48.9 | 47.4 | 48.9 | 54.5 | 50.2 | 65.6 | 74.7 | top |  |
| 13 | Opal Ring of Eluding (11980, suffix 1760) | 21.9 |  |  |  | 21.9 | 30.7 | 21.9 | 35.5 | 36.2 | 65.8 | 114.9 | top |  |
| 13 | Opal Ring of the Defender (11980, suffix 990423) | 58.7 |  |  |  | 58.7 | 59.0 | 58.7 | 65.1 | 51.9 | 78.8 | 87.5 | top |  |
| 13 | Opal Ring of the Monkey (11980, suffix 614) | 53.8 |  |  |  | 53.8 | 52.1 | 53.8 | 60.0 | 55.3 | 72.2 | 82.2 | top |  |
| 14 | Quicksilver Ring of Eluding (11991, suffix 1760) | 21.9 |  |  |  | 21.9 | 30.7 | 21.9 | 35.5 | 36.2 | 65.8 | 114.9 | top |  |
| 15 | Vermilion Band of Eluding (11992, suffix 1760) | 21.9 |  |  |  | 21.9 | 30.7 | 21.9 | 35.5 | 36.2 | 65.8 | 114.9 | top |  |
| 15 | Vermilion Band of the Defender (11992, suffix 990424) | 55.4 |  |  |  | 55.4 | 55.9 | 55.4 | 61.6 | 48.8 | 75.4 | 84.9 | top |  |
| 16 | Obsidian Band of Eluding (12004, suffix 1760) | 21.9 |  |  |  | 21.9 | 30.7 | 21.9 | 35.5 | 36.2 | 65.8 | 114.9 | top |  |
| 16 | Obsidian Band of the Defender (12004, suffix 990244) | 51.4 |  |  |  | 51.4 | 52.1 | 51.4 | 57.5 | 45.1 | 71.4 | 81.7 | top |  |
| 17 | Granite Ring of Eluding (12005, suffix 1760) | 21.9 |  |  |  | 21.9 | 30.7 | 21.9 | 35.5 | 36.2 | 65.8 | 114.9 | top |  |
| 17 | Granite Ring of the Defender (12005, suffix 990424) | 55.4 |  |  |  | 55.4 | 55.9 | 55.4 | 61.6 | 48.8 | 75.4 | 84.9 | top |  |
| 17 | Granite Ring of the Monkey (12005, suffix 611) | 48.9 |  |  |  | 48.9 | 47.4 | 48.9 | 54.5 | 50.2 | 65.6 | 74.7 | top |  |
| 18 | Sardonyx Knuckle of Eluding (11976, suffix 1757) | 20.4 |  |  |  | 20.4 | 29.1 | 20.4 | 33.5 | 34.2 | 62.6 | 110.0 | top |  |
| 22 | Onyx Ring of Eluding (12001, suffix 1757) | 20.4 |  |  |  | 20.4 | 29.1 | 20.4 | 33.5 | 34.2 | 62.6 | 110.0 | top |  |
| 23 | Marble Circle of Eluding (12002, suffix 1757) | 20.4 |  |  |  | 20.4 | 29.1 | 20.4 | 33.5 | 34.2 | 62.6 | 110.0 | top |  |
| 24 | Naglering (11669) | 67.5 | 0.5 |  |  | 67.9 | 68.9 | 67.9 | 73.1 | 56.7 | 91.9 | 104.9 | top |  |
| 25 | Innervating Band (18701) | 53.5 |  |  |  | 53.5 | 52.4 | 53.5 | 60.9 | 56.9 | 78.3 | 96.6 | top |  |
| 26 | Cutthroat's Signet (272408) | 48.6 |  |  |  | 48.6 | 95.9 | 48.6 | 55.5 | 51.9 | 71.7 | 89.1 | top, current |  |
| 27 | Don Julio's Band (19325) | 47.3 |  |  |  | 47.3 | 90.1 | 47.3 | 49.8 | 46.7 | 45.6 | 41.0 | top |  |
| 28 | Venomvessel Ring (280015) | 36.8 |  |  |  | 36.8 | 87.6 | 36.8 | 39.9 | 33.1 | 38.9 | 28.9 | top |  |
| 29 | Myrmidon's Signet (2246) | 73.0 |  |  |  | 73.0 | 69.6 | 73.0 | 78.9 | 71.5 | 85.9 | 84.5 | top, guide |  |
| 30 | Protector's Band (19514) | 49.9 |  |  |  | 49.9 | 48.6 | 49.9 | 56.0 | 52.2 | 68.9 | 81.5 | top |  |
| 32 | Rune Band of Wizardry (22339) | 33.9 |  |  |  | 33.9 | 79.4 | 33.9 | 33.6 | 30.5 | 32.9 | 27.9 | top |  |
| 35 | Band of Flesh (13373) | 71.3 |  |  |  | 71.3 | 67.9 | 71.3 | 73.8 | 65.8 | 76.8 | 68.0 | top |  |
| 37 | Ouroboros Ring (260216) | 72.8 |  |  |  | 72.8 | 69.6 | 72.8 | 71.4 | 62.8 | 72.4 | 59.0 | top |  |
| 38 | Blackstone Ring (17713) | 24.4 |  |  |  | 24.4 | 71.1 | 24.4 | 25.6 | 22.9 | 24.6 | 19.8 | top |  |
| 39 | Ring of Protection (15855) | 69.0 |  |  |  | 69.0 | 66.7 | 69.0 | 64.8 | 56.6 | 67.3 | 55.2 | top |  |
| 41 | Channeler's Ring (272406) | 13.5 |  |  |  | 13.5 | 65.6 | 13.5 | 14.2 | 13.9 | 14.4 | 14.4 | top |  |
| 43 | Tarnished Elven Ring (18500) | 18.7 |  |  |  | 18.7 | 64.9 | 18.7 | 21.2 | 20.5 | 33.0 | 50.8 | top |  |
| 46 | Theramore Signet (271908) | 56.9 |  |  |  | 56.9 | 53.4 | 56.9 | 59.7 | 53.0 | 57.7 | 44.9 | top |  |
| 47 | Magus Ring (13283) | 33.2 |  |  |  | 33.2 | 58.8 | 33.2 | 36.3 | 31.0 | 35.7 | 28.3 | top |  |
| 49 | Militant's Band (271913) | 53.1 |  |  |  | 53.1 | 49.7 | 53.1 | 57.3 | 48.5 | 55.7 | 40.6 | top |  |
| 51 | Don Mauricio's Band of Domination (22433) | 51.5 |  |  |  | 51.5 | 46.7 | 51.5 | 53.5 | 50.6 | 49.8 | 45.2 | top |  |
| 80 | The Postmaster's Seal (13392) | 30.4 |  |  | 5.2 | 35.6 | 35.9 | 35.6 | 38.4 | 32.8 | 38.3 | 31.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 127 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (59 of 110 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stormpike Insignia Rank 6 (17904) | 28.2 |  |  |  | 28.2 | 45.2 | 28.2 | 51.2 | 52.9 | 99.6 | 180.9 | top, current: unmodelled use |  |
| 2 | Defender's Grip Stabilizer (272440) | 48.3 |  |  |  | 48.3 | 56.8 | 48.3 | 63.4 | 36.3 | 111.7 | 171.1 | top, guide |  |
| 3 | The Lion Horn of Stormwind (14557) | 29.7 |  |  |  | 29.7 | 35.0 | 29.7 | 39.0 | 22.4 | 68.7 | 105.3 | top |  |
| 4 | Smotts' Compass (4130) | 14.1 |  |  |  | 14.1 | 22.6 | 14.1 | 25.6 | 26.4 | 49.8 | 90.5 | top |  |
| 5 | Mark of Tyranny (13966) | 14.1 |  |  |  | 14.1 | 22.6 | 14.1 | 25.6 | 26.4 | 49.8 | 90.5 | top, guide |  |
| 6 | Stormpike Insignia Rank 3 (17901) | 14.1 |  |  |  | 14.1 | 22.6 | 14.1 | 25.6 | 26.4 | 49.8 | 90.5 | top, unvalued: unmodelled use |  |
| 7 | Stormpike Insignia Rank 4 (17902) | 14.1 |  |  |  | 14.1 | 22.6 | 14.1 | 25.6 | 26.4 | 49.8 | 90.5 | top, unvalued: unmodelled use |  |
| 8 | Stormpike Insignia Rank 5 (17903) | 14.1 |  |  |  | 14.1 | 22.6 | 14.1 | 25.6 | 26.4 | 49.8 | 90.5 | top, unvalued: unmodelled use |  |
| 9 | Arena Grand Master (19024) | 14.1 |  |  |  | 14.1 | 22.6 | 14.1 | 25.6 | 26.4 | 49.8 | 90.5 | top, unvalued: unmodelled use |  |
| 10 | Fingerbreaker Stamp (276743) | 22.3 |  |  |  | 22.3 | 26.2 | 22.3 | 29.3 | 16.8 | 51.6 | 79.0 | top |  |
| 11 | Adaptive Combat Assistant (272437) | 37.3 | 12.5 |  |  | 49.8 | 73.9 | 49.8 | 60.2 | 31.8 | 39.1 | 49.1 | top |  |
| 12 | Demon's Blood (10779) | 31.5 |  |  |  | 31.5 | 48.8 | 31.5 | 34.9 | 30.6 | 58.7 | 70.6 | top |  |
| 13 | Force of Will (11810) | 14.9 | 4.6 |  |  | 19.5 | 22.1 | 19.5 | 24.1 | 15.8 | 39.0 | 57.3 | top |  |
| 14 | Smolderweb's Eye (13213) | 2.4 |  |  |  | 2.4 | 50.5 | 2.4 | 1.7 | 2.0 | 2.3 | 1.7 | top |  |
| 15 | Cannonball Runner (13382) | 0.0 | 19.8 |  |  | 19.8 | 43.9 | 19.8 | 19.8 | 19.8 | 19.8 | 19.8 | top |  |
| 16 | Volunteer's Lucky Seal (271906) | 40.8 |  |  |  | 40.8 | 41.7 | 40.8 | 41.2 | 37.9 | 42.5 | 32.7 | top |  |
| 17 | Ultra-Flash Shadow Reflector (18639) | 22.2 |  |  |  | 22.2 | 41.8 | 22.2 | 20.5 | 25.9 | 32.4 | 24.0 | top, unvalued: unmodelled use |  |
| 18 | Parachute-Priest Pager (274761) | 22.2 |  |  |  | 22.2 | 41.8 | 22.2 | 20.5 | 25.9 | 32.4 | 24.0 | top |  |
| 19 | Sayaad Charm (284231) | 22.2 |  |  |  | 22.2 | 41.8 | 22.2 | 20.5 | 25.9 | 32.4 | 24.0 | top |  |
| 20 | Talisman of Arathor (20071) | 39.9 |  |  |  | 39.9 | 37.3 | 39.9 | 41.7 | 36.9 | 40.4 | 30.9 | top, unvalued: unmodelled use |  |
| 21 | Darkmoon Card: Heroism (19287) | 0.0 | 41.7 |  |  | 41.7 | 41.7 | 41.7 | 41.7 | 41.7 | 41.7 | 41.7 | top |  |
| 22 | Enriched Seal (271903) | 33.2 |  |  |  | 33.2 | 31.0 | 33.2 | 36.8 | 29.9 | 35.9 | 25.0 | top |  |
| 23 | Cleansed Vilebranch Medallion (270275) | 3.1 |  |  |  | 3.1 | 36.7 | 3.1 | 3.3 | 3.1 | 3.1 | 3.1 | top |  |
| 24 | Scalding Flamehoof (280074) | 23.8 |  |  |  | 23.8 | 24.2 | 23.8 | 27.1 | 24.2 | 31.8 | 34.9 | top |  |
| 25 | Talisman of Arathor (21117) | 33.3 |  |  |  | 33.3 | 31.1 | 33.3 | 34.8 | 30.7 | 33.7 | 25.7 | top, unvalued: unmodelled use |  |
| 26 | Mushgog's Crown of Thorns (277558) | 16.6 |  |  |  | 16.6 | 31.3 | 16.6 | 15.4 | 19.4 | 24.3 | 18.0 | top |  |
| 27 | Guardian Talisman (1490) | 29.9 |  |  |  | 29.9 | 28.0 | 29.9 | 31.3 | 27.6 | 30.3 | 23.2 | top |  |
| 28 | Chained Essence of Eranikus (10455) | 0.0 | 30.1 |  |  | 30.1 | 30.1 | 30.1 | 30.1 | 30.1 | 30.1 | 30.1 | top, guide |  |
| 29 | Hand of Justice (11815) | 2.6 | 23.9 |  |  | 26.6 | 26.5 | 26.6 | 26.8 | 26.6 | 26.6 | 26.6 | top |  |
| 30 | Infernal Lasso (219345) | 5.3 | 14.9 |  |  | 20.2 | 20.6 | 20.2 | 20.1 | 20.1 | 20.2 | 20.2 | top |  |
| 51 | Vigilance Charm (18370) | 5.0 |  |  |  | 5.0 | 4.9 | 5.0 | 5.4 | 5.2 | 5.7 | 5.9 | guide |  |
| 52 | Heart of Noxxion (17744) | 5.8 |  |  |  | 5.8 | 5.7 | 5.8 | 4.1 | 4.8 | 5.5 | 4.2 | unvalued: unmodelled use |  |
| 54 | Flamebreak Talisman (280071) | 0.0 | 3.1 |  |  | 3.1 | 4.0 | 3.1 | 5.0 | 3.1 | 3.1 | 3.1 | current |  |
| 59 | Ankh of Life (1713) | 0.3 |  |  |  | 0.3 | 0.5 | 0.3 | 2.2 | -1.0 | 2.5 | 0.7 | unvalued: unmodelled use |  |
| 60 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 1.0 | 0.0 | 2.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Thunderbrew's Boot Flask (744) | 0.2 |  |  |  | 0.2 | 0.3 | 0.2 | 1.5 | -0.6 | 1.7 | 0.5 | unvalued: unmodelled use |  |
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
| 1 | Iceblade Hacker (13952) | 0.0 | 370.7 |  |  | 370.7 | 370.7 | 370.7 | 370.7 | 370.7 | 370.7 | 370.7 | top, current |  |
| 2 | Well Balanced Axe (18347) | 47.2 |  | 98.6 |  | 145.8 | 144.5 | 145.8 | 151.6 | 147.7 | 164.0 | 175.6 | top |  |
| 3 | Lefty's Brass Knuckle (22317) | 22.8 |  | 100.6 |  | 123.4 | 124.0 | 123.4 | 128.6 | 128.1 | 143.4 | 164.0 | top |  |
| 4 | Bone Slicing Hatchet (18737) | 37.0 |  | 87.0 |  | 124.1 | 123.8 | 124.1 | 130.1 | 127.8 | 145.4 | 163.5 | top |  |
| 5 | Bagh Nakh (250618) | 37.0 |  | 65.7 |  | 102.7 | 102.4 | 102.7 | 108.8 | 106.4 | 124.1 | 142.2 | top |  |
| 6 | Scarlet Kris (5267) | 48.9 |  | 63.3 |  | 112.3 | 110.7 | 112.3 | 117.9 | 113.5 | 129.0 | 138.0 | top |  |
| 7 | Sentinel's Blade (19546) | 37.0 |  | 60.1 |  | 97.1 | 96.8 | 97.1 | 103.2 | 100.8 | 118.5 | 136.6 | top |  |
| 8 | Mastersmith's Hammer (18048) | 78.0 |  | 8.8 |  | 86.9 | 136.0 | 86.9 | 87.0 | 83.4 | 87.3 | 79.4 | top |  |
| 9 | Axe of Rin'ji (13014) | 44.4 |  | 78.8 |  | 123.2 | 121.2 | 123.2 | 127.0 | 122.4 | 131.9 | 131.6 | top |  |
| 10 | Hedgecutter (18498) | 39.1 | 1.7 | 88.6 |  | 129.4 | 127.0 | 129.4 | 131.3 | 126.7 | 130.3 | 121.6 | top |  |
| 11 | Hand of Edward the Odd (2243) | 66.5 | 0.1 | 57.0 |  | 123.6 | 131.3 | 123.6 | 124.3 | 121.8 | 126.3 | 124.9 | top, guide |  |
| 12 | Sageclaw (20070) | 103.4 |  | 25.9 |  | 129.3 | 128.5 | 129.3 | 128.4 | 125.8 | 127.1 | 123.2 | top |  |
| 13 | Demon's Claw of the Champion (15240, suffix 990241) | 43.6 |  | 59.7 |  | 103.3 | 103.2 | 103.3 | 108.3 | 98.3 | 118.6 | 125.3 | top |  |
| 13 | Demon's Claw of the Channeler (15240, suffix 990630) | 67.6 |  | 59.7 |  | 127.3 | 128.1 | 127.3 | 128.5 | 123.6 | 128.8 | 120.8 | top |  |
| 14 | Felstone Reaver of the Channeler (15239, suffix 990622) | 61.0 |  | 63.1 |  | 124.1 | 124.9 | 124.1 | 125.2 | 120.7 | 125.6 | 118.4 | top |  |
| 14 | Felstone Reaver of the Defender (15239, suffix 990169) | 40.4 |  | 63.1 |  | 103.5 | 103.9 | 103.5 | 108.1 | 98.6 | 118.5 | 125.8 | top |  |
| 15 | Blesswind Hammer of the Channeler (15229, suffix 990614) | 58.3 |  | 65.3 |  | 123.7 | 124.3 | 123.7 | 124.8 | 120.5 | 125.0 | 117.9 | top |  |
| 15 | Blesswind Hammer of the Defender (15229, suffix 990177) | 37.1 |  | 65.3 |  | 102.4 | 103.0 | 102.4 | 106.9 | 97.8 | 117.4 | 125.5 | top |  |
| 16 | Ironfoe (11684) | 0.0 | 51.7 | 69.4 |  | 121.1 | 121.1 | 121.1 | 121.1 | 121.1 | 121.1 | 121.1 | top, guide |  |
| 17 | Bloodfist (11744) | 22.6 | 12.0 | 82.5 |  | 117.0 | 115.6 | 117.0 | 118.1 | 115.5 | 117.3 | 112.5 | top |  |
| 18 | Electrified Dagger (19100) | 15.7 | 6.0 | 62.4 |  | 84.1 | 84.8 | 84.1 | 88.2 | 88.0 | 100.4 | 117.4 | top |  |
| 19 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 43.6 |  | 48.2 |  | 91.8 | 91.7 | 91.8 | 96.8 | 86.8 | 107.1 | 113.8 | top |  |
| 19 | Bloodstrike Dagger of the Channeler (15247, suffix 990630) | 67.6 |  | 48.2 |  | 115.8 | 116.6 | 115.8 | 117.0 | 112.1 | 117.3 | 109.3 | top |  |
| 20 | King Mosh's Tooth (286613) | 20.1 |  | 58.8 |  | 79.0 | 79.6 | 79.0 | 83.7 | 83.2 | 96.9 | 115.5 | top |  |
| 21 | Tooth of the Matriarch (280021) | 24.5 |  | 58.0 |  | 82.5 | 81.5 | 82.5 | 86.0 | 86.7 | 97.6 | 115.5 | top |  |
| 22 | Serathil (13015) | 30.6 |  | 84.2 |  | 114.8 | 114.4 | 114.8 | 111.4 | 108.1 | 113.9 | 110.9 | top |  |
| 23 | Dire Nail of Agility (10828, suffix 173) | 24.4 |  | 49.8 |  | 74.2 | 79.8 | 74.2 | 78.6 | 79.7 | 96.2 | 114.5 | top |  |
| 24 | Hurley's Tankard (18044) | 47.8 |  | 57.5 |  | 105.3 | 103.0 | 105.3 | 109.6 | 103.8 | 114.5 | 113.0 | top |  |
| 25 | Shadowblade (2163) | 7.8 | 10.7 | 47.0 |  | 65.6 | 114.0 | 65.6 | 67.6 | 67.5 | 73.7 | 82.2 | top |  |
| 27 | Fist of Stone (17733) | 36.7 |  | 74.2 |  | 110.9 | 108.6 | 110.9 | 113.4 | 107.6 | 112.3 | 102.8 | top, unvalued: unmodelled chance on hit |  |
| 28 | Timeworn Mace (18376) | 53.1 |  | 59.7 |  | 112.8 | 110.2 | 112.8 | 112.9 | 106.7 | 113.0 | 102.8 | top |  |
| 31 | Demon Blade of the Channeler (15246, suffix 990622) | 61.0 |  | 43.0 |  | 104.0 | 104.8 | 104.0 | 105.1 | 100.6 | 105.4 | 98.2 | top |  |
| 47 | Fist of the Damned (10804) | 7.4 |  | 70.8 |  | 78.2 | 79.5 | 78.2 | 80.5 | 76.4 | 88.0 | 97.1 | unvalued: unmodelled chance on hit |  |
| 62 | Masterwork Stormhammer (12794) | 0.0 | -0.8 | 86.4 |  | 85.6 | 85.6 | 85.6 | 85.6 | 85.6 | 85.6 | 85.6 | guide |  |
| 75 | Hurd Smasher (13198) | 0.0 |  | 78.3 |  | 78.3 | 78.3 | 78.3 | 78.3 | 78.3 | 78.3 | 78.3 | unvalued: unmodelled chance on hit |  |
| 79 | Fist of Stone (17943) | 10.4 |  | 65.4 |  | 75.9 | 75.8 | 75.9 | 74.4 | 73.2 | 75.3 | 74.0 | unvalued: unmodelled chance on hit |  |
| 114 | Keris of Zul'Serak (12582) | 0.0 | 13.6 | 41.4 |  | 55.0 | 55.0 | 55.0 | 55.0 | 55.0 | 55.0 | 55.0 | guide |  |
| 125 | Enchanted Azsharite Felbane Dagger (10697) | 4.0 |  | 43.3 |  | 47.3 | 47.2 | 47.3 | 47.6 | 47.3 | 47.3 | 47.3 | unvalued: unmodelled use |  |
| 131 | Serenity (12781) | 0.0 |  | 43.6 |  | 43.6 | 43.6 | 43.6 | 43.6 | 43.6 | 43.6 | 43.6 | unvalued: unmodelled chance on hit |  |
| 138 | Julie's Dagger (6660) | 0.0 |  | 37.8 |  | 37.8 | 37.8 | 37.8 | 37.8 | 37.8 | 37.8 | 37.8 | unvalued: unmodelled chance on hit |  |
| 140 | Demonfork (12621) | 0.0 |  | 37.0 |  | 37.0 | 37.0 | 37.0 | 37.0 | 37.0 | 37.0 | 37.0 | unvalued: unmodelled chance on hit |  |

## offhand (70 of 2047 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Immovable Object (19321) | 656.9 |  |  |  | 656.9 | 643.3 | 656.9 | 583.5 | 506.7 | 700.0 | 627.4 | top, top shield, current |  |
| 2 | Masterwork Shield of Blocking (10271, suffix 1678) | 526.6 |  |  |  | 526.6 | 534.0 | 526.6 | 423.8 | 349.3 | 646.9 | 697.8 | top, top shield |  |
| 2 | Masterwork Shield of the Defender (10271, suffix 990423) | 581.2 |  |  |  | 581.2 | 573.7 | 581.2 | 519.7 | 445.4 | 616.2 | 568.3 | top |  |
| 2 | Masterwork Shield of the Monkey (10271, suffix 613) | 574.8 |  |  |  | 574.8 | 565.2 | 574.8 | 512.7 | 446.8 | 606.5 | 558.0 | top |  |
| 3 | Hyperion Shield of Blocking (10367, suffix 1677) | 526.6 |  |  |  | 526.6 | 534.0 | 526.6 | 423.8 | 349.3 | 646.9 | 697.8 | top, top shield |  |
| 3 | Hyperion Shield of the Defender (10367, suffix 990423) | 581.2 |  |  |  | 581.2 | 573.7 | 581.2 | 519.7 | 445.4 | 616.2 | 568.3 | top |  |
| 3 | Hyperion Shield of the Monkey (10367, suffix 613) | 574.8 |  |  |  | 574.8 | 565.2 | 574.8 | 512.7 | 446.8 | 606.5 | 558.0 | top |  |
| 4 | Exalted Shield of Blocking (14982, suffix 1678) | 526.6 |  |  |  | 526.6 | 534.0 | 526.6 | 423.8 | 349.3 | 646.9 | 697.8 | top, top shield |  |
| 4 | Exalted Shield of the Defender (14982, suffix 990423) | 581.2 |  |  |  | 581.2 | 573.7 | 581.2 | 519.7 | 445.4 | 616.2 | 568.3 | top |  |
| 4 | Exalted Shield of the Monkey (14982, suffix 613) | 574.8 |  |  |  | 574.8 | 565.2 | 574.8 | 512.7 | 446.8 | 606.5 | 558.0 | top |  |
| 5 | Draconian Deflector (12602) | 629.7 |  |  |  | 629.7 | 626.8 | 629.7 | 569.2 | 478.0 | 693.5 | 671.6 | top, top shield |  |
| 6 | Mercurial Guard of Blocking (10158, suffix 1678) | 518.9 |  |  |  | 518.9 | 526.4 | 518.9 | 417.0 | 343.4 | 638.4 | 690.0 | top, top shield |  |
| 7 | Bloodfur Bulwark (280063) | 579.1 |  |  |  | 579.1 | 575.6 | 579.1 | 494.2 | 419.8 | 662.7 | 652.0 | top, top shield |  |
| 8 | Darrowshire Strongguard (14002) | 619.3 |  |  |  | 619.3 | 612.4 | 619.3 | 550.8 | 471.0 | 658.5 | 611.8 | top, top shield |  |
| 9 | Barrier Shield (18499) | 564.3 |  |  |  | 564.3 | 562.1 | 564.3 | 476.8 | 404.4 | 656.9 | 653.8 | top, top shield |  |
| 10 | Antique Bulwark (281637) | 600.0 |  |  |  | 600.0 | 594.8 | 600.0 | 542.5 | 458.8 | 652.0 | 620.5 | top, top shield |  |
| 11 | Skullflame Shield (1168) | 607.3 | 22.6 |  |  | 629.8 | 631.5 | 629.8 | 552.1 | 483.9 | 648.2 | 578.5 | top, top shield, guide |  |
| 12 | Intricately Runed Shield (18696) | 595.8 |  |  |  | 595.8 | 584.5 | 595.8 | 527.1 | 458.0 | 636.5 | 573.4 | top |  |
| 13 | Sacred Protector (16998) | 616.1 |  |  |  | 616.1 | 607.1 | 616.1 | 545.8 | 473.9 | 631.4 | 558.2 | top, top shield |  |
| 14 | Demon Guard of Blocking (10366, suffix 1676) | 511.8 |  |  |  | 511.8 | 515.7 | 511.8 | 419.7 | 350.3 | 604.5 | 630.0 | top, top shield |  |
| 15 | Avalanchion's Stony Hide (18673) | 599.4 |  |  |  | 599.4 | 587.1 | 599.4 | 532.7 | 462.4 | 627.6 | 557.9 | top, top shield |  |
| 16 | Raptorscale Bulwark (280014) | 589.4 |  |  |  | 589.4 | 584.5 | 589.4 | 523.1 | 455.6 | 625.3 | 587.0 | top |  |
| 17 | Observer's Shield (18485) | 583.1 |  |  |  | 583.1 | 625.2 | 583.1 | 512.9 | 445.1 | 597.6 | 531.6 | top, top shield |  |
| 18 | Heroic Guard of Blocking (15887, suffix 1676) | 504.5 |  |  |  | 504.5 | 508.5 | 504.5 | 413.5 | 344.9 | 597.6 | 624.0 | top, top shield |  |
| 19 | Husk of Nerub'enkan (13529) | 600.1 |  |  |  | 600.1 | 591.1 | 600.1 | 529.8 | 457.8 | 623.3 | 562.5 | top, top shield |  |
| 20 | Rattlecage Buckler (14528) | 602.2 |  |  |  | 602.2 | 602.6 | 602.2 | 530.2 | 463.4 | 620.9 | 551.1 | top, top shield |  |
| 21 | Draconian Aegis of the Legion (22336) | 604.5 |  |  |  | 604.5 | 595.4 | 604.5 | 531.0 | 461.6 | 619.5 | 551.8 | top, top shield |  |
| 22 | Triumphant Shield of the Defender (15687, suffix 990423) | 581.2 |  |  |  | 581.2 | 573.7 | 581.2 | 519.7 | 445.4 | 616.2 | 568.3 | top |  |
| 22 | Triumphant Shield of the Monkey (15687, suffix 614) | 576.3 |  |  |  | 576.3 | 566.8 | 576.3 | 514.7 | 448.8 | 609.7 | 562.9 | top |  |
| 23 | Crest of Supremacy (10835) | 568.2 |  |  |  | 568.2 | 564.6 | 568.2 | 511.6 | 438.2 | 615.7 | 587.5 | top |  |
| 24 | Argent Defender (13243) | 597.4 |  |  |  | 597.4 | 586.7 | 597.4 | 525.9 | 455.8 | 611.9 | 541.8 | top |  |
| 25 | Burrow Barricade (274418) | 598.3 |  |  |  | 598.3 | 587.2 | 598.3 | 528.7 | 458.4 | 610.2 | 537.9 | top, top shield |  |
| 26 | Engraved Wall of Blocking (10363, suffix 1674) | 489.3 |  |  |  | 489.3 | 493.5 | 489.3 | 400.0 | 333.2 | 580.9 | 608.8 | top |  |
| 27 | Glorious Shield of Blocking (14973, suffix 1674) | 489.3 |  |  |  | 489.3 | 493.5 | 489.3 | 400.0 | 333.2 | 580.9 | 608.8 | top |  |
| 30 | Dreadguard's Protector (18756) | 586.4 |  |  |  | 586.4 | 576.8 | 586.4 | 514.8 | 446.7 | 601.9 | 537.0 | top |  |
| 31 | Emerald Shield of Blocking (10365, suffix 1674) | 481.8 |  |  |  | 481.8 | 486.1 | 481.8 | 393.4 | 327.5 | 572.7 | 601.3 | top |  |
| 32 | Milli's Shield (18535) | 586.3 |  |  |  | 586.3 | 576.9 | 586.3 | 514.0 | 445.7 | 598.4 | 531.3 | top |  |
| 33 | Plague Defiled Buckler (276456) | 583.9 |  |  |  | 583.9 | 574.6 | 583.9 | 512.5 | 446.3 | 597.8 | 531.0 | top |  |
| 36 | Ornate Shield of Blocking (10362, suffix 1674) | 474.0 |  |  |  | 474.0 | 478.5 | 474.0 | 386.6 | 321.6 | 564.2 | 593.5 | top |  |
| 37 | Templar Shield of Blocking (10364, suffix 1674) | 474.0 |  |  |  | 474.0 | 478.5 | 474.0 | 386.6 | 321.6 | 564.2 | 593.5 | top |  |
| 39 | Lofty Shield of Blocking (14930, suffix 1672) | 466.0 |  |  |  | 466.0 | 470.7 | 466.0 | 379.5 | 315.3 | 555.4 | 585.4 | top |  |
| 86 | High Councillor's Scepter of Shadow Protection (15941, suffix 990319) | 48.8 |  |  |  | 48.8 | 57.2 | 48.8 | 49.5 | 48.0 | 54.9 | 41.5 | top held |  |
| 86 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 53.8 |  |  |  | 53.8 | 52.1 | 53.8 | 60.0 | 55.3 | 72.2 | 82.2 | top held |  |
| 87 | Master's Rod of Shadow Protection (15942, suffix 990319) | 48.8 |  |  |  | 48.8 | 57.2 | 48.8 | 49.5 | 48.0 | 54.9 | 41.5 | top held |  |
| 87 | Master's Rod of the Monkey (15942, suffix 614) | 53.8 |  |  |  | 53.8 | 52.1 | 53.8 | 60.0 | 55.3 | 72.2 | 82.2 | top held |  |
| 88 | Eternal Rod of Shadow Protection (15989, suffix 990319) | 48.8 |  |  |  | 48.8 | 57.2 | 48.8 | 49.5 | 48.0 | 54.9 | 41.5 | top held |  |
| 88 | Eternal Rod of the Monkey (15989, suffix 614) | 53.8 |  |  |  | 53.8 | 52.1 | 53.8 | 60.0 | 55.3 | 72.2 | 82.2 | top held |  |
| 89 | Elegant Scepter of Shadow Protection (15940, suffix 990414) | 44.3 |  |  |  | 44.3 | 52.0 | 44.3 | 45.0 | 43.6 | 49.9 | 37.7 | top held |  |
| 89 | Elegant Scepter of Stamina (15940, suffix 287) | 49.9 |  |  |  | 49.9 | 46.6 | 49.9 | 52.2 | 46.1 | 50.5 | 38.6 | top held |  |
| 89 | Elegant Scepter of the Monkey (15940, suffix 611) | 48.9 |  |  |  | 48.9 | 47.4 | 48.9 | 54.5 | 50.2 | 65.6 | 74.7 | top held |  |
| 90 | Bonecaster's Star of Shadow Protection (15986, suffix 990414) | 44.3 |  |  |  | 44.3 | 52.0 | 44.3 | 45.0 | 43.6 | 49.9 | 37.7 | top held |  |
| 90 | Bonecaster's Star of Stamina (15986, suffix 287) | 49.9 |  |  |  | 49.9 | 46.6 | 49.9 | 52.2 | 46.1 | 50.5 | 38.6 | top held |  |
| 90 | Bonecaster's Star of the Monkey (15986, suffix 611) | 48.9 |  |  |  | 48.9 | 47.4 | 48.9 | 54.5 | 50.2 | 65.6 | 74.7 | top held |  |
| 91 | Astral Orb of Shadow Protection (15987, suffix 990414) | 44.3 |  |  |  | 44.3 | 52.0 | 44.3 | 45.0 | 43.6 | 49.9 | 37.7 | top held |  |
| 91 | Astral Orb of Stamina (15987, suffix 287) | 49.9 |  |  |  | 49.9 | 46.6 | 49.9 | 52.2 | 46.1 | 50.5 | 38.6 | top held |  |
| 91 | Astral Orb of the Monkey (15987, suffix 611) | 48.9 |  |  |  | 48.9 | 47.4 | 48.9 | 54.5 | 50.2 | 65.6 | 74.7 | top held |  |
| 92 | Resplendent Orb of Shadow Protection (15988, suffix 990414) | 44.3 |  |  |  | 44.3 | 52.0 | 44.3 | 45.0 | 43.6 | 49.9 | 37.7 | top held |  |
| 92 | Resplendent Orb of the Monkey (15988, suffix 611) | 48.9 |  |  |  | 48.9 | 47.4 | 48.9 | 54.5 | 50.2 | 65.6 | 74.7 | top held |  |
| 93 | Skull of Burning Shadows (13524) | 11.1 |  |  |  | 11.1 | 69.6 | 11.1 | 11.3 | 12.9 | 16.2 | 12.0 | top held |  |
| 94 | Tome of Knowledge (13385) | 47.5 |  |  |  | 47.5 | 48.1 | 47.5 | 52.8 | 49.0 | 61.9 | 69.3 | top held |  |
| 96 | Councillor's Scepter of Agility (15939, suffix 212) | 22.0 |  |  |  | 22.0 | 22.8 | 22.0 | 27.7 | 27.3 | 44.7 | 68.5 | top held |  |
| 98 | Arachnidian Branch of Agility (15985, suffix 212) | 22.0 |  |  |  | 22.0 | 22.8 | 22.0 | 27.7 | 27.3 | 44.7 | 68.5 | top held |  |
| 99 | Insurgent's Manifesto (271932) | 65.6 |  |  |  | 65.6 | 64.0 | 65.6 | 68.4 | 61.4 | 66.8 | 53.3 | top held |  |
| 100 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 44.0 |  |  |  | 44.0 | 42.6 | 44.0 | 49.1 | 45.2 | 59.1 | 67.2 | top held |  |
| 105 | Brightly Glowing Stone (18523) | 54.3 |  |  |  | 54.3 | 51.8 | 54.3 | 56.3 | 50.6 | 54.9 | 43.8 | top held |  |
| 106 | Insurgent's Manifesto (271933) | 53.1 |  |  |  | 53.1 | 51.8 | 53.1 | 55.5 | 49.7 | 54.1 | 43.0 | top held |  |
| 108 | Faintly Glowing Orb (279912) | 50.7 |  |  |  | 50.7 | 48.5 | 50.7 | 53.7 | 46.4 | 52.7 | 41.2 | top held |  |
| 119 | Furbolg Medicine Pouch (16768) | 33.3 |  |  |  | 33.3 | 31.1 | 33.3 | 34.8 | 30.7 | 33.7 | 25.7 | unvalued: unmodelled use |  |
| 146 | Testament of Hope (13315) | 4.7 |  |  |  | 4.7 | 5.1 | 4.7 | 5.5 | 4.1 | 5.7 | 4.9 | unvalued: unmodelled use |  |
| 156 | Lapidis Tankard of Tidesippe (4696) | -20.5 |  |  |  | -20.5 | -19.8 | -20.5 | -23.7 | -27.7 | -41.6 | -69.4 | unvalued: unmodelled use |  |

## ranged (6 of 6 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 12.6 |  |  | 12.6 | 12.6 | 12.6 | 12.6 | 12.6 | 12.6 | 12.6 | top, current |  |
| 2 | Totem of the Maelstrom (272432) | 0.0 | 2.3 |  |  | 2.3 | 2.3 | 2.3 | 2.3 | 2.3 | 2.3 | 2.3 | top |  |
| 3 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

