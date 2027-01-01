# Shortlist: shaman_warden_max_survival

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `b0e18fae4b9c1255d3bd`, in 5m5s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.0% (below 8% hit), Defense 313.0 (below 440 Defense), miss+dodge+parry+block 60.5% (below uncrushable).

Final set: hit 7.0% (below 8% hit), Defense 313.0 (below 440 Defense), miss+dodge+parry+block 58.6% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 26.7646, Hit 19.2541, Parry 18.8297, Dodge 18.0024, Crit 11.5895, Block 6.7635
- below 8% hit: Expertise 57.6966, Hit 45.9406, Parry 23.7464, Dodge 23.4838, Crit 7.6536, Defense 4.5795
- above 8% hit: Expertise 30.0857, Crit 10.7331, Parry 9.1738, Dodge 8.2574, Stamina 3.3456, Defense 2.8424
- below 440 Defense: Parry 39.6761, Dodge 37.5900, Expertise 30.2540, Hit 18.2689, Crit 11.7819, Block -8.0770
- above 440 Defense: Parry 27.9702, Dodge 27.4759, Block -8.7179, Crit 6.8739, Hit 6.4935, Expertise 5.0275
- below uncrushable: Parry 55.0129, Dodge 53.8365, Expertise 27.3511, Block 19.4350, Hit 13.6009, Crit 11.2189
- above uncrushable: Parry 87.2717, Dodge 82.6386, Block 46.2551, Expertise 29.3716, Hit 16.7480, Defense 12.3670

## head (51 of 1901 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Helm of Narv (2245) | 227.6 |  |  |  | 227.6 | 229.8 | 218.1 | 213.2 | 197.3 | 232.9 | 220.2 | top, current |  |
| 2 | Shapeshifter's Helm (270117) | 137.3 |  |  |  | 137.3 | 150.2 | 124.9 | 161.6 | 130.9 | 191.3 | 230.6 | top |  |
| 3 | Beaststalker's Cap (16677) | 190.2 |  |  | 9.5 | 199.7 | 201.3 | 189.0 | 195.0 | 179.2 | 213.5 | 214.1 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Dinofrill Casque (280019) | 202.6 |  |  |  | 202.6 | 201.3 | 193.9 | 192.7 | 171.4 | 209.0 | 201.9 | top, guide |  |
| 5 | Mask of the Unforgiven (13404) | 150.9 |  |  |  | 150.9 | 205.4 | 105.3 | 148.5 | 111.0 | 160.8 | 172.8 | top |  |
| 6 | Black Dragonscale Helm (252605) | 158.4 |  |  |  | 158.4 | 160.5 | 142.1 | 161.4 | 133.6 | 178.1 | 198.8 | top |  |
| 7 | Face of The Five Thunders (227021) | 184.7 |  |  | 9.5 | 194.2 | 184.6 | 182.6 | 162.0 | 164.3 | 179.1 | 150.5 | top |  |
| 8 | Savage Gladiator Helm (11729) | 186.9 |  |  | 6.0 | 193.0 | 193.7 | 185.5 | 176.5 | 166.5 | 192.9 | 177.8 | top, guide |  |
| 9 | Backwood Helm (18421) | 174.5 |  |  |  | 174.5 | 170.9 | 165.0 | 173.9 | 154.9 | 189.6 | 193.5 | top, guide |  |
| 10 | Warbear Helm (252485) | 186.9 |  |  |  | 186.9 | 188.2 | 178.8 | 175.6 | 165.7 | 192.1 | 178.6 | top |  |
| 11 | Crown of Tyranny (13359) | 188.1 |  |  |  | 188.1 | 184.2 | 180.3 | 153.6 | 146.0 | 166.8 | 134.6 | top |  |
| 12 | Triumphant Skullcap of Agility (15684, suffix 370) | 119.6 |  |  |  | 119.6 | 128.7 | 113.2 | 139.8 | 105.5 | 151.9 | 185.1 | top |  |
| 12 | Triumphant Skullcap of Stamina (15684, suffix 346) | 174.5 |  |  |  | 174.5 | 170.5 | 168.7 | 140.6 | 145.1 | 154.9 | 118.1 | top |  |
| 12 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 170.8 |  |  |  | 170.8 | 174.8 | 163.4 | 167.7 | 148.0 | 183.1 | 185.0 | top |  |
| 13 | Coif of The Five Thunders (227002) | 175.1 |  |  | 9.5 | 184.6 | 183.7 | 171.1 | 154.9 | 150.6 | 173.0 | 142.3 | top |  |
| 14 | Tattered Leather Hood (18698) | 156.8 |  |  |  | 156.8 | 184.3 | 132.0 | 145.9 | 127.3 | 153.0 | 144.1 | top |  |
| 15 | Masterwork Circlet of Agility (10272, suffix 370) | 118.5 |  |  |  | 118.5 | 127.6 | 112.2 | 139.0 | 104.7 | 150.9 | 184.3 | top |  |
| 15 | Masterwork Circlet of Shadow Protection (10272, suffix 990562) | 169.9 |  |  |  | 169.9 | 171.1 | 159.4 | 130.0 | 140.2 | 148.4 | 114.3 | top |  |
| 15 | Masterwork Circlet of Stamina (10272, suffix 345) | 170.0 |  |  |  | 170.0 | 166.1 | 164.3 | 136.9 | 141.3 | 150.9 | 115.2 | top |  |
| 15 | Masterwork Circlet of the Monkey (10272, suffix 635) | 164.6 |  |  |  | 164.6 | 168.4 | 157.6 | 161.1 | 142.4 | 175.9 | 177.3 | top |  |
| 16 | Bone Ring Helm (14539) | 170.9 |  |  |  | 170.9 | 173.8 | 161.2 | 159.7 | 152.9 | 183.8 | 174.5 | top |  |
| 17 | Skyfury Helm (20134) | 183.3 |  |  |  | 183.3 | 169.1 | 174.2 | 153.3 | 156.2 | 168.5 | 137.4 | top |  |
| 18 | Crown of The Five Thunders (227013) | 170.9 |  |  | 9.5 | 180.4 | 167.2 | 171.7 | 151.8 | 160.4 | 166.8 | 136.6 | top |  |
| 19 | Mercurial Circlet of Agility (10160, suffix 369) | 115.8 |  |  |  | 115.8 | 124.6 | 109.7 | 135.2 | 102.1 | 146.9 | 178.8 | top |  |
| 19 | Mercurial Circlet of Stamina (10160, suffix 345) | 168.9 |  |  |  | 168.9 | 165.0 | 163.3 | 136.0 | 140.5 | 149.9 | 114.4 | top |  |
| 19 | Mercurial Circlet of the Monkey (10160, suffix 635) | 163.6 |  |  |  | 163.6 | 167.3 | 156.6 | 160.2 | 141.6 | 175.0 | 176.5 | top |  |
| 20 | Magnificent Helmet of Agility (15670, suffix 369) | 114.8 |  |  |  | 114.8 | 123.5 | 108.7 | 134.4 | 101.3 | 146.0 | 178.0 | top |  |
| 20 | Magnificent Helmet of Stamina (15670, suffix 345) | 167.8 |  |  |  | 167.8 | 164.0 | 162.3 | 135.2 | 139.7 | 149.0 | 113.6 | top |  |
| 20 | Magnificent Helmet of the Monkey (15670, suffix 635) | 162.5 |  |  |  | 162.5 | 166.3 | 155.5 | 159.4 | 140.8 | 174.1 | 175.7 | top |  |
| 21 | Shadowcraft Cap (16707) | 141.9 |  |  | 9.5 | 151.5 | 151.0 | 145.5 | 158.8 | 147.1 | 172.5 | 177.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Fervent Helm of Arcane Resistance (18319, suffix 1320) | 142.8 |  |  |  | 142.8 | 145.1 | 130.0 | 141.5 | 128.0 | 165.3 | 174.6 | top |  |
| 23 | Carrion Scorpid Helm (18479) | 149.5 |  |  |  | 149.5 | 174.2 | 126.3 | 123.8 | 114.4 | 130.0 | 110.7 | top |  |
| 24 | Impenetrable Helmet of Agility (15664, suffix 368) | 112.1 |  |  |  | 112.1 | 120.5 | 106.1 | 130.7 | 98.7 | 141.9 | 172.6 | top |  |
| 24 | Impenetrable Helmet of Stamina (15664, suffix 343) | 159.8 |  |  |  | 159.8 | 156.2 | 154.5 | 128.7 | 132.7 | 141.8 | 108.4 | top |  |
| 24 | Impenetrable Helmet of the Monkey (15664, suffix 632) | 156.3 |  |  |  | 156.3 | 159.9 | 149.7 | 152.8 | 135.1 | 166.9 | 168.1 | top |  |
| 25 | Engraved Helm of Agility (10235, suffix 368) | 111.0 |  |  |  | 111.0 | 119.4 | 105.1 | 129.8 | 97.9 | 141.0 | 171.8 | top |  |
| 25 | Engraved Helm of Stamina (10235, suffix 343) | 158.8 |  |  |  | 158.8 | 155.2 | 153.5 | 127.8 | 131.9 | 140.9 | 107.6 | top |  |
| 26 | Warstrike Helmet (14814) | 171.1 |  |  |  | 171.1 | 171.4 | 163.9 | 153.6 | 145.6 | 168.7 | 153.1 | top |  |
| 27 | Felhide Cap (18325) | 133.9 |  |  |  | 133.9 | 141.8 | 125.7 | 140.5 | 120.4 | 153.7 | 165.8 | top |  |
| 28 | Ornate Circlet of Agility (10123, suffix 367) | 107.3 |  |  |  | 107.3 | 115.4 | 101.6 | 125.2 | 94.5 | 136.0 | 165.6 | top |  |
| 30 | Defias Enforcer's Mask (287019) | 136.1 |  |  |  | 136.1 | 164.4 | 135.3 | 119.8 | 98.1 | 125.5 | 104.7 | unvalued: set not in the sim |  |
| 31 | Heavy Scorpid Helm (15080) | 159.2 |  |  |  | 159.2 | 160.9 | 152.7 | 148.8 | 136.4 | 162.8 | 155.2 | top |  |
| 32 | Coif of Elements (16667) | 151.9 |  |  | 10.5 | 162.4 | 155.0 | 152.9 | 134.6 | 145.7 | 150.2 | 125.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Black Guard Skullcap (276434) | 149.6 |  |  |  | 149.6 | 139.4 | 146.1 | 123.4 | 137.3 | 136.7 | 104.6 | top |  |
| 86 | Dreadmist Mask (16698) | 96.5 |  |  | 10.5 | 107.0 | 100.6 | 99.4 | 91.1 | 104.4 | 101.6 | 82.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Wildheart Cowl (16720) | 92.8 |  |  | 12.8 | 105.7 | 95.8 | 99.2 | 90.8 | 106.6 | 101.4 | 82.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Devout Crown (16693) | 86.2 |  |  | 10.5 | 96.7 | 89.1 | 89.4 | 82.8 | 97.2 | 92.6 | 74.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Magister's Crown (16686) | 82.8 |  |  | 10.5 | 93.3 | 92.2 | 83.8 | 77.8 | 83.1 | 87.2 | 75.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | The Postmaster's Band (13390) | 81.1 |  |  | 10.9 | 92.0 | 86.9 | 84.3 | 78.6 | 89.8 | 87.9 | 74.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 159 | Twilight Cultist Cowl (20408) | 16.8 |  |  |  | 16.8 | 16.4 | 16.2 | 13.1 | 12.7 | 14.6 | 12.2 | unvalued: set not in the sim |  |
| 160 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (46 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talisman of Evasion (13177) | 51.7 |  |  |  | 51.7 | 67.0 | 37.2 | 96.6 | 66.3 | 130.0 | 194.3 | top, guide |  |
| 2 | Evil Eye Pendant (18381) | 48.6 |  |  |  | 48.6 | 62.1 | 42.2 | 85.5 | 55.3 | 106.6 | 156.8 | top, guide |  |
| 3 | Medallion of Grand Marshal Morris (13091) | 58.7 |  |  |  | 58.7 | 69.4 | 51.8 | 79.3 | 62.6 | 107.2 | 139.1 | top |  |
| 4 | Verek's Collar (11755) | 55.7 |  |  |  | 55.7 | 63.9 | 43.0 | 78.3 | 64.3 | 104.6 | 138.8 | top, guide |  |
| 5 | Prismatic Pendant of Eluding (12048, suffix 1772) | 32.7 |  |  |  | 32.7 | 41.5 | 21.6 | 64.0 | 43.4 | 82.0 | 124.8 | top |  |
| 5 | Prismatic Pendant of the Defender (12048, suffix 990423) | 59.4 |  |  |  | 59.4 | 63.0 | 55.5 | 61.7 | 57.4 | 75.6 | 80.0 | top |  |
| 6 | Jungle Necklace of Eluding (12046, suffix 1769) | 31.1 |  |  |  | 31.1 | 39.5 | 20.1 | 61.0 | 41.7 | 78.8 | 120.1 | top |  |
| 6 | Jungle Necklace of the Defender (12046, suffix 990424) | 55.9 |  |  |  | 55.9 | 59.6 | 52.1 | 58.8 | 54.3 | 72.5 | 77.8 | top |  |
| 7 | Amulet of the Darkmoon (19491) | 70.8 |  |  |  | 70.8 | 76.8 | 66.3 | 89.1 | 69.3 | 96.2 | 116.9 | top, current |  |
| 8 | Horn of Ve'han (275736) | 76.9 |  |  |  | 76.9 | 116.4 | 47.7 | 82.0 | 59.8 | 91.6 | 105.7 | top |  |
| 9 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 29.4 |  |  |  | 29.4 | 37.5 | 18.6 | 58.1 | 39.9 | 75.7 | 115.4 | top |  |
| 10 | Swamp Pendant of Eluding (12045, suffix 1767) | 29.4 |  |  |  | 29.4 | 37.5 | 18.6 | 58.1 | 39.9 | 75.7 | 115.4 | top |  |
| 11 | Arctic Pendant of Eluding (12044, suffix 1764) | 27.8 |  |  |  | 27.8 | 35.5 | 17.2 | 55.2 | 38.1 | 72.6 | 110.7 | top |  |
| 12 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 26.2 |  |  |  | 26.2 | 33.5 | 15.7 | 52.2 | 36.3 | 69.5 | 106.0 | top |  |
| 12 | Quicksilver Pendant of Stamina (12026, suffix 287) | 52.0 |  |  |  | 52.0 | 50.7 | 50.2 | 42.8 | 46.2 | 46.9 | 33.2 | top |  |
| 12 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 51.8 |  |  |  | 51.8 | 55.6 | 48.1 | 55.4 | 50.6 | 68.7 | 74.9 | top |  |
| 13 | Vermilion Necklace of Eluding (12027, suffix 1760) | 26.2 |  |  |  | 26.2 | 33.5 | 15.7 | 52.2 | 36.3 | 69.5 | 106.0 | top |  |
| 13 | Vermilion Necklace of the Defender (12027, suffix 990424) | 55.9 |  |  |  | 55.9 | 59.6 | 52.1 | 58.8 | 54.3 | 72.5 | 77.8 | top |  |
| 14 | Obsidian Pendant of Eluding (12035, suffix 1760) | 26.2 |  |  |  | 26.2 | 33.5 | 15.7 | 52.2 | 36.3 | 69.5 | 106.0 | top |  |
| 14 | Obsidian Pendant of the Defender (12035, suffix 990244) | 51.8 |  |  |  | 51.8 | 55.6 | 48.1 | 55.4 | 50.6 | 68.7 | 74.9 | top |  |
| 15 | Granite Necklace of Eluding (12036, suffix 1760) | 26.2 |  |  |  | 26.2 | 33.5 | 15.7 | 52.2 | 36.3 | 69.5 | 106.0 | top |  |
| 15 | Granite Necklace of the Defender (12036, suffix 990424) | 55.9 |  |  |  | 55.9 | 59.6 | 52.1 | 58.8 | 54.3 | 72.5 | 77.8 | top |  |
| 16 | Vanadium Talisman of Eluding (12024, suffix 1757) | 24.5 |  |  |  | 24.5 | 31.5 | 14.2 | 49.3 | 34.6 | 66.3 | 101.4 | top |  |
| 17 | Selenium Chain of Eluding (12025, suffix 1757) | 24.5 |  |  |  | 24.5 | 31.5 | 14.2 | 49.3 | 34.6 | 66.3 | 101.4 | top |  |
| 18 | Marble Necklace of Eluding (12034, suffix 1757) | 24.5 |  |  |  | 24.5 | 31.5 | 14.2 | 49.3 | 34.6 | 66.3 | 101.4 | top |  |
| 19 | Scout's Medallion (19534) | 59.1 |  |  |  | 59.1 | 63.8 | 55.7 | 72.5 | 57.4 | 78.1 | 92.3 | top |  |
| 20 | Mark of Captivity (287024) | 58.9 |  |  |  | 58.9 | 63.4 | 54.2 | 64.4 | 57.7 | 80.5 | 89.7 | top |  |
| 21 | Everstaring Abomination Eye (284097) | 64.1 |  |  |  | 64.1 | 87.1 | 43.6 | 56.0 | 50.8 | 55.1 | 45.0 | top |  |
| 22 | Star of Mystaria (12103) | 54.1 |  |  |  | 54.1 | 85.2 | 26.9 | 48.4 | 39.7 | 45.6 | 41.8 | top |  |
| 23 | Nacreous Shell Necklace (22403) | 55.4 |  |  |  | 55.4 | 81.6 | 33.2 | 48.4 | 39.5 | 47.3 | 44.1 | top |  |
| 24 | Beads of Ogre Might (22150) | 49.1 |  |  |  | 49.1 | 75.0 | 28.5 | 43.6 | 33.3 | 41.1 | 37.8 | top |  |
| 25 | Scout's Medallion (19535) | 47.3 |  |  |  | 47.3 | 51.1 | 44.6 | 58.0 | 45.9 | 62.5 | 73.8 | top |  |
| 26 | Artifact Seeker's Pendant (277202) | 66.2 |  |  |  | 66.2 | 67.8 | 62.9 | 67.8 | 61.7 | 73.8 | 73.7 | top |  |
| 28 | Woven Ivy Necklace (19159) | 52.4 |  |  |  | 52.4 | 54.8 | 49.6 | 57.8 | 49.7 | 62.7 | 67.8 | top |  |
| 29 | Sentimental Locket (276740) | 37.6 |  |  |  | 37.6 | 66.2 | 15.2 | 30.6 | 22.5 | 29.7 | 29.9 | top |  |
| 30 | Pendant of Celerity (22340) | 35.6 |  |  |  | 35.6 | 66.0 | 14.8 | 47.6 | 24.2 | 44.9 | 63.5 | top |  |
| 31 | Darkspear Warding Pendant (272072) | 59.3 |  |  |  | 59.3 | 57.9 | 54.9 | 48.5 | 52.9 | 54.1 | 40.5 | top |  |
| 32 | Anastari Heirloom (18728) | 56.1 |  |  |  | 56.1 | 58.2 | 52.8 | 47.3 | 48.3 | 53.5 | 34.6 | top |  |
| 33 | Abyssal War Beads (20695) | 56.7 |  |  |  | 56.7 | 55.2 | 54.4 | 47.3 | 50.6 | 51.5 | 37.8 | top |  |
| 34 | Conqueror's Medallion (12059) | 51.1 |  |  |  | 51.1 | 49.4 | 49.0 | 51.6 | 51.9 | 56.5 | 53.2 | top |  |
| 35 | Frostwolf Legionnaire's Pendant (19095) | 56.2 |  |  |  | 56.2 | 54.7 | 54.0 | 46.8 | 50.1 | 51.1 | 37.4 | top |  |
| 36 | Lady Maye's Pendant (14558) | 55.9 |  |  |  | 55.9 | 55.2 | 49.7 | 46.2 | 51.0 | 52.3 | 43.4 | top |  |
| 37 | Orb of the Darkmoon (19426) | 52.5 |  |  |  | 52.5 | 48.8 | 51.5 | 45.8 | 54.4 | 50.3 | 38.4 | top |  |
| 38 | Necklace of the Dawn (13811) | 52.0 |  |  |  | 52.0 | 50.7 | 50.2 | 42.8 | 46.2 | 46.9 | 33.2 | top |  |
| 39 | Hunter's Insignia Medal (15704) | 52.0 |  |  |  | 52.0 | 50.7 | 50.2 | 42.8 | 46.2 | 46.9 | 33.2 | top |  |
| 56 | Lei of Lilies (1315) | 34.0 |  |  |  | 34.0 | 26.9 | 33.7 | 30.1 | 41.5 | 33.5 | 21.0 | unvalued: unmodelled use |  |

## shoulder (46 of 1613 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkspear Epaulets (272106) | 180.2 |  |  |  | 180.2 | 183.7 | 171.4 | 190.0 | 154.3 | 205.3 | 224.3 | top, guide |  |
| 2 | Defiler's Chain Pauldrons (20158) | 190.4 |  |  | 10.7 | 201.1 | 205.3 | 189.1 | 195.3 | 175.7 | 213.9 | 217.2 | top, current |  |
| 3 | Spaulders of The Five Thunders (227019) | 159.4 |  |  | 9.5 | 169.0 | 197.6 | 165.3 | 146.8 | 123.5 | 156.3 | 138.1 | top |  |
| 4 | Darkspear Pauldrons (272105) | 136.6 |  |  |  | 136.6 | 140.9 | 129.1 | 155.9 | 121.4 | 167.4 | 192.4 | top |  |
| 5 | Defiler's Mail Pauldrons (20203) | 181.1 |  |  | 8.8 | 189.9 | 184.8 | 176.9 | 170.8 | 169.0 | 191.0 | 175.6 | top |  |
| 6 | Pauldrons of The Five Thunders (227003) | 154.9 |  |  | 9.5 | 164.4 | 189.2 | 138.3 | 137.3 | 128.2 | 145.1 | 127.7 | top |  |
| 7 | Defiler's Leather Shoulders (20194) | 163.9 |  |  | 8.8 | 172.7 | 176.4 | 165.3 | 170.4 | 151.5 | 184.9 | 187.8 | top |  |
| 8 | Stratholme Militia Shoulderguard (18742) | 142.2 |  |  |  | 142.2 | 148.3 | 134.2 | 148.9 | 124.2 | 162.8 | 178.9 | top |  |
| 9 | Savage Gladiator Shoulders (277117) | 147.9 |  |  | 6.0 | 153.9 | 177.8 | 130.2 | 128.2 | 118.2 | 134.5 | 114.0 | top |  |
| 10 | Defiler's Lizardhide Shoulders (20175) | 162.9 |  |  | 8.8 | 171.7 | 173.0 | 162.0 | 159.7 | 148.9 | 174.8 | 168.5 | top |  |
| 11 | Spaulders of Containment (287022) | 145.8 |  |  |  | 145.8 | 174.2 | 145.0 | 126.4 | 102.9 | 133.7 | 113.7 | top |  |
| 12 | Bone Golem Shoulders (18686) | 143.8 |  |  |  | 143.8 | 148.7 | 134.6 | 145.2 | 124.5 | 159.6 | 170.8 | top, guide |  |
| 13 | Beaststalker's Mantle (16679) | 152.4 |  |  | 9.5 | 161.9 | 160.3 | 154.8 | 150.3 | 144.5 | 164.7 | 154.9 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Shadowcraft Spaulders (16708) | 104.7 |  |  | 9.5 | 114.2 | 126.3 | 105.0 | 129.7 | 103.0 | 138.5 | 160.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Golem Fitted Pauldrons (22212) | 151.0 |  |  |  | 151.0 | 153.1 | 143.5 | 142.0 | 129.6 | 155.9 | 151.4 | top |  |
| 16 | Wyrmtongue Shoulders (13358) | 107.3 |  |  |  | 107.3 | 114.3 | 101.6 | 123.4 | 98.1 | 133.7 | 155.4 | top |  |
| 17 | Darkspear Shoulderguards (272958) | 155.0 |  |  |  | 155.0 | 152.6 | 144.0 | 124.5 | 128.5 | 139.9 | 117.6 | top |  |
| 18 | Crystalline Pauldrons (279904) | 154.6 |  |  |  | 154.6 | 150.0 | 149.5 | 126.4 | 127.1 | 138.4 | 110.7 | top |  |
| 19 | Demondash Spaulders (18320) | 144.6 |  |  |  | 144.6 | 147.2 | 138.4 | 139.0 | 124.1 | 152.2 | 151.9 | top |  |
| 20 | Masterwork Pauldrons of Agility (10274, suffix 363) | 101.5 |  |  |  | 101.5 | 108.1 | 96.4 | 114.1 | 88.0 | 124.2 | 147.4 | top |  |
| 20 | Masterwork Pauldrons of Stamina (10274, suffix 338) | 140.1 |  |  |  | 140.1 | 137.0 | 135.5 | 112.5 | 115.5 | 124.1 | 95.6 | top |  |
| 20 | Masterwork Pauldrons of the Monkey (10274, suffix 621) | 135.2 |  |  |  | 135.2 | 138.0 | 129.5 | 130.7 | 115.7 | 142.9 | 143.4 | top |  |
| 21 | Triumphant Shoulder Pads of Agility (15686, suffix 363) | 101.5 |  |  |  | 101.5 | 108.1 | 96.4 | 114.1 | 88.0 | 124.2 | 147.4 | top |  |
| 21 | Triumphant Shoulder Pads of Stamina (15686, suffix 338) | 140.1 |  |  |  | 140.1 | 137.0 | 135.5 | 112.5 | 115.5 | 124.1 | 95.6 | top |  |
| 21 | Triumphant Shoulder Pads of the Monkey (15686, suffix 621) | 135.2 |  |  |  | 135.2 | 138.0 | 129.5 | 130.7 | 115.7 | 142.9 | 143.4 | top |  |
| 22 | Pauldrons of Elements (16669) | 136.6 |  |  | 10.5 | 147.1 | 145.4 | 138.1 | 121.9 | 126.0 | 136.9 | 108.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Mercurial Pauldrons of Agility (10163, suffix 363) | 100.5 |  |  |  | 100.5 | 107.1 | 95.4 | 113.3 | 87.2 | 123.3 | 146.7 | top |  |
| 23 | Mercurial Pauldrons of Stamina (10163, suffix 338) | 139.0 |  |  |  | 139.0 | 135.9 | 134.5 | 111.7 | 114.7 | 123.2 | 94.8 | top |  |
| 23 | Mercurial Pauldrons of the Monkey (10163, suffix 621) | 134.1 |  |  |  | 134.1 | 137.0 | 128.5 | 129.9 | 114.9 | 142.0 | 142.6 | top |  |
| 24 | Spaulders of the Unseen (13116) | 97.4 |  |  |  | 97.4 | 104.3 | 91.2 | 113.5 | 89.1 | 123.4 | 146.4 | top |  |
| 25 | Stormshroud Shoulders (15058) | 104.7 |  |  | 1.9 | 106.6 | 106.5 | 93.6 | 111.8 | 98.6 | 133.6 | 146.3 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 26 | Magnificent Shoulders of Agility (15677, suffix 363) | 99.4 |  |  |  | 99.4 | 106.0 | 94.3 | 112.5 | 86.4 | 122.3 | 145.9 | top |  |
| 26 | Magnificent Shoulders of the Monkey (15677, suffix 621) | 133.1 |  |  |  | 133.1 | 135.9 | 127.4 | 129.1 | 114.1 | 141.1 | 141.9 | top |  |
| 27 | Defiler's Epaulets (20176) | 133.5 |  |  | 8.8 | 142.3 | 134.5 | 132.1 | 117.1 | 128.4 | 132.3 | 105.7 | top |  |
| 28 | Truestrike Shoulders (12927) | 103.5 |  |  |  | 103.5 | 141.8 | 71.8 | 88.1 | 71.7 | 87.1 | 77.9 | top |  |
| 29 | Mantle of The Five Thunders (227011) | 132.2 |  |  | 9.5 | 141.7 | 134.4 | 135.4 | 117.2 | 126.9 | 130.0 | 105.8 | top |  |
| 30 | Heavy Scorpid Shoulders (15081) | 134.9 |  |  |  | 134.9 | 137.3 | 129.3 | 129.0 | 115.4 | 141.1 | 139.4 | top |  |
| 31 | Naga Scale Spaulders (279829) | 123.1 |  |  |  | 123.1 | 140.9 | 104.4 | 101.2 | 95.2 | 106.7 | 87.5 | top |  |
| 32 | Impenetrable Pauldrons of Agility (15666, suffix 362) | 95.9 |  |  |  | 95.9 | 102.2 | 91.0 | 108.1 | 83.2 | 117.6 | 139.8 | top |  |
| 36 | Royal Cap Spaulders (14548) | 131.3 |  |  |  | 131.3 | 123.6 | 128.1 | 107.7 | 117.7 | 119.3 | 92.5 | top |  |
| 76 | Wildheart Spaulders (16718) | 83.2 |  |  | 12.8 | 96.0 | 91.4 | 89.8 | 81.2 | 89.4 | 90.0 | 75.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Dreadmist Mantle (16701) | 83.9 |  |  | 10.5 | 94.4 | 93.0 | 88.2 | 79.2 | 84.0 | 87.2 | 72.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Defias Enforcer's Shoulderpads (276741) | 88.0 |  |  |  | 88.0 | 84.1 | 84.4 | 73.1 | 72.7 | 79.4 | 63.0 | unvalued: set not in the sim |  |
| 113 | Magister's Mantle (16689) | 59.2 |  |  | 10.5 | 69.7 | 69.0 | 62.8 | 58.5 | 62.0 | 65.3 | 57.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Devout Mantle (16695) | 48.9 |  |  | 10.5 | 59.4 | 55.0 | 53.6 | 51.1 | 59.3 | 57.4 | 49.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Twilight Cultist Mantle (20406) | 15.4 |  |  |  | 15.4 | 15.1 | 15.0 | 12.1 | 11.6 | 13.4 | 11.3 | unvalued: set not in the sim |  |

## back (36 of 1446 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 86.2 |  |  |  | 86.2 | 97.1 | 72.6 | 120.2 | 91.9 | 143.1 | 189.2 | top, current |  |
| 2 | Redoubt Cloak (18495) | 88.1 |  |  |  | 88.1 | 94.5 | 81.7 | 93.7 | 84.0 | 117.0 | 128.5 | top, guide |  |
| 3 | Stalwart Cloak (272415) | 101.3 |  |  |  | 101.3 | 126.1 | 79.3 | 84.4 | 74.9 | 86.5 | 72.2 | top |  |
| 4 | Shadow Prowler's Cloak (22269) | 69.3 |  |  |  | 69.3 | 74.2 | 65.5 | 81.9 | 65.1 | 88.6 | 103.5 | top |  |
| 5 | Cloak of Warding (18413) | 74.1 |  |  |  | 74.1 | 78.8 | 69.4 | 74.2 | 63.5 | 92.2 | 103.4 | top |  |
| 6 | Stoneskin Gargoyle Cape (13397) | 90.2 |  |  |  | 90.2 | 91.4 | 86.2 | 86.4 | 79.6 | 94.4 | 90.8 | top, guide |  |
| 7 | Cloak of the Tidemistress (276737) | 80.5 |  |  |  | 80.5 | 92.2 | 68.5 | 66.4 | 62.8 | 69.9 | 56.0 | top |  |
| 8 | Howler's Furs (272414) | 65.8 |  |  |  | 65.8 | 91.3 | 44.6 | 56.9 | 46.5 | 55.8 | 49.9 | top |  |
| 9 | Blisterbane Wrap (12552) | 55.1 |  |  |  | 55.1 | 61.5 | 50.3 | 66.6 | 52.1 | 73.4 | 90.4 | top |  |
| 10 | Bloodmoon Cloak (12967) | 81.7 |  |  |  | 81.7 | 83.3 | 77.8 | 77.1 | 74.0 | 89.8 | 84.2 | top |  |
| 11 | Pale Moon Cloak (18734) | 80.1 |  |  |  | 80.1 | 88.9 | 69.0 | 63.2 | 66.2 | 70.3 | 55.4 | top |  |
| 12 | Hide of Mongress (284197) | 54.0 |  |  |  | 54.0 | 58.8 | 49.7 | 59.6 | 52.0 | 75.5 | 86.1 | top |  |
| 13 | Master's Cloak of the Defender (10249, suffix 990424) | 66.3 |  |  |  | 66.3 | 69.8 | 62.2 | 66.9 | 62.2 | 81.5 | 85.4 | top |  |
| 14 | Adventurer's Cape of the Defender (10258, suffix 990424) | 66.3 |  |  |  | 66.3 | 69.8 | 62.2 | 66.9 | 62.2 | 81.5 | 85.4 | top |  |
| 15 | Masterwork Cape of the Defender (10267, suffix 990424) | 66.3 |  |  |  | 66.3 | 69.8 | 62.2 | 66.9 | 62.2 | 81.5 | 85.4 | top |  |
| 16 | Supreme Cape of the Defender (15437, suffix 990424) | 66.3 |  |  |  | 66.3 | 69.8 | 62.2 | 66.9 | 62.2 | 81.5 | 85.4 | top |  |
| 17 | The Emperor's New Cape (11930) | 80.0 |  |  |  | 80.0 | 81.3 | 76.5 | 78.0 | 72.1 | 84.9 | 81.2 | top, guide |  |
| 18 | Predator's Shroud (287044) | 77.2 |  |  |  | 77.2 | 79.0 | 73.6 | 77.7 | 70.1 | 84.4 | 84.0 | top |  |
| 19 | Cape of the Black Baron (13340) | 41.1 |  |  |  | 41.1 | 46.3 | 38.1 | 57.8 | 40.0 | 62.0 | 83.6 | top |  |
| 20 | High Councillor's Cloak of the Defender (10138, suffix 990244) | 61.9 |  |  |  | 61.9 | 65.5 | 57.9 | 63.3 | 58.2 | 77.5 | 82.3 | top |  |
| 21 | Mighty Cloak of the Defender (10148, suffix 990244) | 61.9 |  |  |  | 61.9 | 65.5 | 57.9 | 63.3 | 58.2 | 77.5 | 82.3 | top |  |
| 22 | Mercurial Cloak of the Defender (10159, suffix 990244) | 61.9 |  |  |  | 61.9 | 65.5 | 57.9 | 63.3 | 58.2 | 77.5 | 82.3 | top |  |
| 23 | Eternal Cloak of the Defender (14331, suffix 990244) | 61.9 |  |  |  | 61.9 | 65.5 | 57.9 | 63.3 | 58.2 | 77.5 | 82.3 | top |  |
| 24 | Triumphant Cloak of the Defender (15681, suffix 990244) | 61.9 |  |  |  | 61.9 | 65.5 | 57.9 | 63.3 | 58.2 | 77.5 | 82.3 | top |  |
| 25 | Elegant Cloak of the Defender (10212, suffix 990244) | 61.6 |  |  |  | 61.6 | 65.2 | 57.7 | 63.1 | 58.0 | 77.3 | 82.1 | top |  |
| 26 | Nightshade Cloak of the Defender (10224, suffix 990244) | 61.6 |  |  |  | 61.6 | 65.2 | 57.7 | 63.1 | 58.0 | 77.3 | 82.1 | top |  |
| 37 | Chromatic Cloak (18509) | 78.7 |  |  |  | 78.7 | 76.3 | 72.5 | 62.2 | 64.1 | 69.8 | 54.5 | top |  |
| 40 | Arcanoweave Cloak (272411) | 48.0 |  |  |  | 48.0 | 74.9 | 26.2 | 42.3 | 31.9 | 40.7 | 42.3 | top |  |
| 41 | Phantasmal Cloak (18689) | 74.6 |  |  |  | 74.6 | 72.9 | 71.8 | 61.0 | 62.6 | 67.4 | 53.6 | top |  |
| 43 | Graverot Cape (11677) | 72.8 |  |  |  | 72.8 | 69.0 | 70.7 | 59.7 | 65.6 | 65.9 | 48.1 | top |  |
| 44 | Stoneshield Cloak (12551) | 71.3 |  |  |  | 71.3 | 69.9 | 69.1 | 56.6 | 56.6 | 62.7 | 50.2 | top |  |
| 45 | Deathguard's Cloak (20068) | 67.5 |  |  |  | 67.5 | 67.9 | 64.3 | 64.0 | 60.2 | 69.5 | 65.4 | top |  |
| 46 | Juno's Shadow (17061) | 66.9 |  |  |  | 66.9 | 69.3 | 59.6 | 49.1 | 57.3 | 58.3 | 44.4 | top |  |
| 49 | Armswake Cloak (13203) | 67.2 |  |  |  | 67.2 | 65.5 | 64.7 | 55.3 | 58.3 | 60.5 | 45.3 | top |  |
| 57 | Archivist Cape of Stamina (13386, suffix 287) | 64.9 |  |  |  | 64.9 | 57.9 | 60.7 | 53.1 | 62.4 | 60.9 | 42.2 | top |  |
| 58 | Nightfall Drape (12465) | 64.7 |  |  |  | 64.7 | 63.5 | 62.6 | 53.4 | 56.8 | 58.6 | 44.4 | top |  |

## chest (50 of 2500 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Scale Breastplate (15141) | 251.0 |  |  |  | 251.0 | 242.7 | 238.4 | 229.3 | 216.4 | 252.3 | 238.9 | top, current |  |
| 2 | Furbolg Rib Protector (280084) | 203.4 |  |  |  | 203.4 | 247.9 | 167.0 | 199.1 | 159.3 | 208.0 | 217.6 | top, guide |  |
| 3 | Breastplate of Bloodthirst (12757) | 195.1 |  |  |  | 195.1 | 229.7 | 166.9 | 208.2 | 165.9 | 220.2 | 243.6 | top |  |
| 4 | Dawn Armor (252483) | 140.9 |  |  |  | 140.9 | 176.5 | 113.9 | 177.3 | 116.5 | 183.8 | 237.0 | top |  |
| 5 | Beaststalker's Tunic (16674) | 201.4 |  |  | 9.5 | 210.9 | 212.9 | 199.6 | 205.6 | 187.2 | 225.5 | 228.9 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Songbird Blouse (13378) | 167.7 |  |  |  | 167.7 | 176.5 | 157.4 | 174.8 | 154.2 | 205.7 | 222.3 | top |  |
| 7 | Savage Gladiator Chain (11726) | 208.9 |  |  | 6.0 | 214.9 | 210.7 | 205.8 | 200.7 | 178.5 | 217.2 | 208.6 | top, guide |  |
| 8 | Chain of The Five Thunders (227024) | 206.0 |  |  | 9.5 | 215.6 | 208.5 | 204.4 | 179.0 | 177.8 | 196.7 | 167.0 | top |  |
| 9 | Hyena Hide Jerkin (18478) | 134.6 |  |  |  | 134.6 | 146.2 | 125.4 | 154.6 | 126.3 | 182.9 | 215.4 | top |  |
| 10 | Ogre Forged Hauberk (18530) | 196.3 |  |  |  | 196.3 | 196.7 | 185.6 | 191.9 | 164.9 | 209.0 | 214.6 | top, guide |  |
| 11 | Bloodmail Hauberk (14611) | 183.7 |  |  | 7.3 | 191.0 | 187.8 | 170.3 | 177.9 | 176.3 | 212.4 | 211.2 | top |  |
| 12 | Shadowcraft Tunic (16721) | 149.1 |  |  | 9.5 | 158.7 | 182.8 | 137.2 | 175.2 | 144.8 | 184.8 | 206.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Royal Decorated Armor (11820) | 205.8 |  |  |  | 205.8 | 206.2 | 197.7 | 185.3 | 174.8 | 203.4 | 185.8 | top |  |
| 14 | Cutthroat Chestguard (276739) | 181.7 |  |  |  | 181.7 | 204.8 | 156.7 | 149.4 | 139.8 | 158.0 | 131.0 | top |  |
| 15 | Scales of the Devourer (282027) | 200.6 |  |  |  | 200.6 | 202.8 | 192.7 | 185.5 | 171.7 | 203.6 | 195.8 | top |  |
| 16 | Masterwork Breastplate of Agility (10266, suffix 371) | 139.6 |  |  |  | 139.6 | 148.7 | 132.5 | 157.1 | 121.1 | 171.0 | 203.1 | top |  |
| 16 | Masterwork Breastplate of Stamina (10266, suffix 346) | 192.8 |  |  |  | 192.8 | 188.5 | 186.5 | 154.9 | 159.0 | 170.9 | 131.5 | top |  |
| 16 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 189.1 |  |  |  | 189.1 | 192.8 | 181.2 | 182.0 | 161.9 | 199.0 | 198.4 | top |  |
| 17 | Triumphant Chestpiece of Agility (15680, suffix 371) | 139.6 |  |  |  | 139.6 | 148.7 | 132.5 | 157.1 | 121.1 | 171.0 | 203.1 | top |  |
| 17 | Triumphant Chestpiece of Stamina (15680, suffix 346) | 192.8 |  |  |  | 192.8 | 188.5 | 186.5 | 154.9 | 159.0 | 170.9 | 131.5 | top |  |
| 17 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 189.1 |  |  |  | 189.1 | 192.8 | 181.2 | 182.0 | 161.9 | 199.0 | 198.4 | top |  |
| 18 | Mercurial Breastplate of Agility (10157, suffix 371) | 138.2 |  |  |  | 138.2 | 147.4 | 131.2 | 156.1 | 120.1 | 169.8 | 202.2 | top |  |
| 18 | Mercurial Breastplate of Stamina (10157, suffix 346) | 191.5 |  |  |  | 191.5 | 187.2 | 185.2 | 153.9 | 158.0 | 169.7 | 130.6 | top |  |
| 18 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 187.8 |  |  |  | 187.8 | 191.5 | 179.9 | 181.0 | 160.9 | 197.9 | 197.4 | top |  |
| 19 | Vest of The Five Thunders (227004) | 190.0 |  |  | 9.5 | 199.6 | 200.9 | 185.4 | 166.5 | 171.1 | 189.8 | 147.4 | top |  |
| 20 | Tunic of The Five Thunders (227016) | 190.5 |  |  | 9.5 | 200.0 | 186.9 | 190.9 | 167.1 | 174.5 | 183.6 | 151.0 | top |  |
| 21 | Magnificent Breastplate of Agility (15669, suffix 370) | 133.9 |  |  |  | 133.9 | 142.8 | 127.2 | 151.1 | 116.3 | 164.4 | 195.6 | top |  |
| 21 | Magnificent Breastplate of Stamina (15669, suffix 345) | 185.4 |  |  |  | 185.4 | 181.2 | 179.3 | 148.9 | 152.9 | 164.3 | 126.4 | top |  |
| 21 | Magnificent Breastplate of the Monkey (15669, suffix 635) | 180.1 |  |  |  | 180.1 | 183.5 | 172.5 | 173.1 | 154.0 | 189.3 | 188.6 | top |  |
| 22 | Impenetrable Breastplate of Agility (15660, suffix 370) | 132.6 |  |  |  | 132.6 | 141.5 | 125.9 | 150.0 | 115.3 | 163.2 | 194.6 | top |  |
| 22 | Impenetrable Breastplate of Stamina (15660, suffix 345) | 184.0 |  |  |  | 184.0 | 179.9 | 178.0 | 147.9 | 151.9 | 163.1 | 125.4 | top |  |
| 22 | Impenetrable Breastplate of the Monkey (15660, suffix 635) | 178.7 |  |  |  | 178.7 | 182.2 | 171.2 | 172.1 | 153.0 | 188.2 | 187.6 | top |  |
| 23 | Breastplate of the Chosen (13090) | 186.5 |  |  |  | 186.5 | 182.7 | 176.5 | 174.2 | 168.5 | 193.1 | 185.8 | top |  |
| 24 | Vest of Elements (16666) | 177.5 |  |  | 10.5 | 188.0 | 189.0 | 176.7 | 154.7 | 155.9 | 173.2 | 142.6 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Atal'ai Breastplate of Agility (10784, suffix 368) | 130.2 |  |  |  | 130.2 | 138.2 | 123.4 | 145.7 | 113.4 | 158.4 | 187.2 | top |  |
| 25 | Atal'ai Breastplate of Stamina (10784, suffix 343) | 178.0 |  |  |  | 178.0 | 174.0 | 171.8 | 143.8 | 147.4 | 158.3 | 123.1 | top |  |
| 25 | Atal'ai Breastplate of the Monkey (10784, suffix 632) | 174.5 |  |  |  | 174.5 | 177.6 | 167.0 | 167.9 | 149.8 | 183.3 | 182.7 | top |  |
| 26 | Engraved Breastplate of Stamina (10230, suffix 343) | 175.8 |  |  |  | 175.8 | 171.9 | 170.0 | 141.1 | 144.7 | 155.7 | 120.1 | top |  |
| 31 | Invulnerable Mail (12641) | 176.8 |  |  |  | 176.8 | 173.0 | 171.1 | 141.1 | 142.7 | 156.0 | 122.7 | top |  |
| 37 | Dreamwalker Armor (13123) | 169.7 |  |  |  | 169.7 | 158.0 | 160.8 | 137.9 | 153.4 | 155.0 | 121.6 | top |  |
| 46 | Defias Enforcer's Chest (287020) | 122.6 |  |  |  | 122.6 | 129.0 | 116.2 | 135.1 | 111.0 | 147.1 | 165.9 | unvalued: set not in the sim |  |
| 72 | Dragonscale Breastplate (8367) | 142.3 |  |  |  | 142.3 | 144.4 | 136.0 | 111.5 | 115.3 | 128.0 | 101.0 | unvalued: unmodelled use |  |
| 78 | Stormshroud Armor (15056) | 84.5 |  |  | 1.9 | 86.5 | 83.3 | 73.7 | 97.0 | 75.9 | 115.9 | 137.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 92 | Dreadmist Robe (16700) | 114.0 |  |  | 10.5 | 124.5 | 123.2 | 114.5 | 105.8 | 114.4 | 120.2 | 88.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Wildheart Vest (16706) | 108.6 |  |  | 12.8 | 121.5 | 111.2 | 114.6 | 102.9 | 119.0 | 114.7 | 92.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Cadaverous Armor (14637) | 103.4 |  |  | 8.6 | 112.0 | 112.6 | 103.3 | 105.1 | 100.9 | 120.6 | 119.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 135 | The Postmaster's Tunic (13388) | 94.4 |  |  | 10.9 | 105.3 | 99.9 | 98.4 | 89.7 | 101.1 | 99.6 | 82.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 140 | Devout Robe (16690) | 91.0 |  |  | 10.5 | 101.5 | 93.8 | 94.0 | 86.5 | 100.8 | 96.8 | 78.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Magister's Robes (16688) | 83.0 |  |  | 10.5 | 93.5 | 89.1 | 84.9 | 79.0 | 88.7 | 88.6 | 75.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 215 | Twilight Cultist Robe (20407) | 20.5 |  |  |  | 20.5 | 20.1 | 19.9 | 16.0 | 15.5 | 17.8 | 15.0 | unvalued: set not in the sim |  |

## wrist (49 of 1472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Magistrate's Cuffs (18726) | 95.5 |  |  |  | 95.5 | 101.8 | 88.9 | 99.5 | 89.6 | 123.5 | 133.9 | top |  |
| 2 | Forest Stalker's Bracers (19587) | 87.2 |  |  |  | 87.2 | 93.0 | 82.3 | 101.8 | 80.9 | 110.4 | 129.8 | top, current |  |
| 3 | Time-Forgotten Bindings (287041) | 105.3 |  |  |  | 105.3 | 128.0 | 83.6 | 88.1 | 81.2 | 90.8 | 75.2 | top |  |
| 4 | Beaststalker's Bindings (16681) | 91.6 |  |  | 9.5 | 101.1 | 105.2 | 96.7 | 107.1 | 90.5 | 115.7 | 126.2 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Blackmist Armguards (12966) | 98.8 |  |  |  | 98.8 | 125.5 | 75.0 | 80.8 | 74.3 | 84.3 | 70.4 | top |  |
| 6 | Slashclaw Bracers (13211) | 95.7 |  |  |  | 95.7 | 120.0 | 73.9 | 91.9 | 78.0 | 94.6 | 94.4 | top, guide |  |
| 7 | Forest Stalker's Bracers (19589) | 76.5 |  |  |  | 76.5 | 81.8 | 72.2 | 89.8 | 71.1 | 97.4 | 114.9 | top |  |
| 8 | Shadowcraft Bracers (16710) | 67.6 |  |  | 9.5 | 77.2 | 81.8 | 73.5 | 88.2 | 71.9 | 94.7 | 109.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | War Painted Cuffs (277222) | 69.4 |  |  |  | 69.4 | 75.1 | 64.2 | 75.0 | 65.6 | 94.6 | 106.9 | top |  |
| 10 | Bands of The Five Thunders (227017) | 96.2 |  |  | 9.5 | 105.8 | 104.2 | 100.5 | 87.9 | 90.4 | 97.0 | 82.0 | top |  |
| 11 | Bindings of The Five Thunders (227001) | 91.6 |  |  | 9.5 | 101.2 | 105.0 | 93.8 | 85.0 | 83.7 | 96.4 | 75.2 | top |  |
| 12 | Rubicund Armguards (11679) | 101.8 |  |  |  | 101.8 | 102.8 | 97.0 | 94.8 | 88.0 | 104.0 | 98.4 | top, guide |  |
| 13 | Demon Howl Wristguards (18394) | 103.8 |  |  |  | 103.8 | 101.4 | 100.2 | 84.0 | 86.7 | 92.5 | 71.0 | top |  |
| 14 | Malefic Bracers (18700) | 91.3 |  |  |  | 91.3 | 94.0 | 86.7 | 90.1 | 82.6 | 102.5 | 102.2 | top |  |
| 15 | Marksman Bands (18296) | 86.1 |  |  |  | 86.1 | 89.2 | 82.2 | 88.3 | 75.2 | 96.3 | 102.2 | top |  |
| 16 | Blackmaw Bindings (287030) | 69.9 |  |  |  | 69.9 | 72.2 | 67.0 | 79.6 | 66.6 | 86.8 | 101.5 | top |  |
| 17 | Satyrhide Armbands (270125) | 68.8 |  |  |  | 68.8 | 73.2 | 63.2 | 76.9 | 60.6 | 84.5 | 100.9 | top |  |
| 18 | Pyremail Wristguards of Agility (11765, suffix 267) | 63.8 |  |  |  | 63.8 | 68.7 | 60.4 | 74.7 | 56.3 | 81.1 | 99.2 | top |  |
| 18 | Pyremail Wristguards of Stamina (11765, suffix 287) | 91.4 |  |  |  | 91.4 | 89.3 | 88.3 | 73.6 | 75.9 | 81.1 | 62.2 | top |  |
| 18 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 90.3 |  |  |  | 90.3 | 92.4 | 86.5 | 88.6 | 78.2 | 96.7 | 97.9 | top |  |
| 19 | Masterwork Bracers of Agility (10265, suffix 267) | 63.0 |  |  |  | 63.0 | 67.9 | 59.6 | 74.1 | 55.7 | 80.4 | 98.4 | top |  |
| 19 | Masterwork Bracers of Stamina (10265, suffix 287) | 90.6 |  |  |  | 90.6 | 88.5 | 87.6 | 73.0 | 75.3 | 80.4 | 61.3 | top |  |
| 19 | Masterwork Bracers of the Monkey (10265, suffix 611) | 89.5 |  |  |  | 89.5 | 91.7 | 85.7 | 88.0 | 77.6 | 96.1 | 97.1 | top |  |
| 20 | Triumphant Bracers of Agility (15679, suffix 267) | 62.5 |  |  |  | 62.5 | 67.4 | 59.1 | 73.7 | 55.3 | 80.0 | 98.0 | top |  |
| 20 | Triumphant Bracers of Stamina (15679, suffix 287) | 90.0 |  |  |  | 90.0 | 88.0 | 87.1 | 72.5 | 74.9 | 79.9 | 61.0 | top |  |
| 20 | Triumphant Bracers of the Monkey (15679, suffix 611) | 89.0 |  |  |  | 89.0 | 91.1 | 85.2 | 87.6 | 77.2 | 95.6 | 96.7 | top |  |
| 21 | Mercurial Bracers of Agility (10156, suffix 267) | 62.0 |  |  |  | 62.0 | 66.9 | 58.6 | 73.3 | 54.9 | 79.5 | 97.6 | top |  |
| 21 | Mercurial Bracers of Shadow Protection (10156, suffix 990414) | 88.6 |  |  |  | 88.6 | 89.2 | 83.1 | 67.8 | 73.1 | 77.4 | 59.5 | top |  |
| 21 | Mercurial Bracers of Stamina (10156, suffix 287) | 89.5 |  |  |  | 89.5 | 87.5 | 86.5 | 72.1 | 74.5 | 79.5 | 60.6 | top |  |
| 21 | Mercurial Bracers of the Monkey (10156, suffix 609) | 85.0 |  |  |  | 85.0 | 87.2 | 81.3 | 84.3 | 73.8 | 92.0 | 94.1 | top |  |
| 22 | Magnificent Bracers of Agility (15668, suffix 267) | 60.9 |  |  |  | 60.9 | 65.8 | 57.6 | 72.4 | 54.1 | 78.6 | 96.8 | top |  |
| 22 | Magnificent Bracers of Stamina (15668, suffix 287) | 88.4 |  |  |  | 88.4 | 86.4 | 85.5 | 71.3 | 73.7 | 78.6 | 59.8 | top |  |
| 22 | Magnificent Bracers of the Monkey (15668, suffix 609) | 83.9 |  |  |  | 83.9 | 86.2 | 80.3 | 83.5 | 73.0 | 91.1 | 93.3 | top |  |
| 22 | Magnificent Bracers of the Monkey (15668, suffix 610) | 85.8 |  |  |  | 85.8 | 87.6 | 82.1 | 83.4 | 74.3 | 91.1 | 90.9 | top |  |
| 23 | Shamanic Wristguards (280069) | 95.2 |  |  |  | 95.2 | 89.1 | 88.3 | 76.5 | 83.9 | 87.2 | 67.1 | top |  |
| 24 | Deepfury Bracers (13120) | 58.7 |  |  |  | 58.7 | 63.6 | 55.3 | 71.7 | 54.7 | 77.6 | 94.8 | top |  |
| 25 | Bracers of The Five Thunders (227009) | 82.9 |  |  | 9.5 | 92.5 | 86.6 | 88.5 | 77.8 | 86.4 | 86.1 | 70.2 | top |  |
| 26 | Lordly Armguards (13135) | 88.1 |  |  |  | 88.1 | 85.9 | 83.4 | 83.4 | 81.6 | 92.4 | 88.8 | top |  |
| 27 | Bindings of Elements (16671) | 78.1 |  |  | 10.5 | 88.6 | 91.3 | 79.4 | 75.4 | 79.6 | 81.3 | 68.2 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Engraved Bracers of Agility (10229, suffix 212) | 57.9 |  |  |  | 57.9 | 62.5 | 54.8 | 68.5 | 51.3 | 74.3 | 91.2 | top |  |
| 29 | Impenetrable Bindings of Agility (15659, suffix 212) | 57.4 |  |  |  | 57.4 | 62.0 | 54.3 | 68.0 | 50.9 | 73.8 | 90.8 | top |  |
| 30 | Windtalker's Wristguards (19582) | 90.5 |  |  |  | 90.5 | 85.7 | 85.7 | 74.4 | 79.9 | 82.8 | 67.2 | top |  |
| 31 | Yeti Hide Bracers (19113) | 85.6 |  |  |  | 85.6 | 86.9 | 81.8 | 82.8 | 76.2 | 90.5 | 87.5 | top |  |
| 34 | Brazecore Armguards (13179) | 88.5 |  |  |  | 88.5 | 81.6 | 81.9 | 71.6 | 80.3 | 82.4 | 64.1 | top |  |
| 36 | Elven Chain Wristguards (269501) | 86.9 |  |  |  | 86.9 | 85.3 | 84.2 | 69.9 | 71.1 | 77.2 | 61.2 | top |  |
| 79 | Dreadmist Bracers (16703) | 55.1 |  |  | 10.5 | 65.6 | 62.6 | 61.6 | 56.2 | 62.7 | 61.9 | 50.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Devout Bracers (16697) | 42.1 |  |  | 10.5 | 52.6 | 47.7 | 50.0 | 46.3 | 54.7 | 50.9 | 41.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Magister's Bindings (16683) | 43.4 |  |  | 10.5 | 53.9 | 54.1 | 48.5 | 47.4 | 51.2 | 54.3 | 41.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Wildheart Bracers (16714) | 34.7 |  |  | 12.8 | 47.6 | 47.2 | 42.9 | 40.9 | 42.0 | 45.2 | 42.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (48 of 1738 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Quickdraw Gloves (18377) | 120.0 |  |  |  | 120.0 | 132.1 | 105.0 | 143.6 | 118.8 | 178.5 | 219.3 | top |  |
| 2 | Voone's Vice Grips (13963) | 154.3 |  |  |  | 154.3 | 195.3 | 120.5 | 142.5 | 116.3 | 146.5 | 143.4 | top, guide |  |
| 3 | Raider Gloves (272099) | 134.4 |  |  |  | 134.4 | 142.4 | 127.1 | 152.9 | 124.1 | 165.9 | 189.9 | top, current |  |
| 4 | Gauntlets of Deftness (22410) | 149.1 |  |  |  | 149.1 | 154.1 | 141.0 | 151.1 | 128.7 | 165.4 | 176.6 | top, guide |  |
| 5 | Raider Handguards (272101) | 173.8 |  |  |  | 173.8 | 171.0 | 163.5 | 139.6 | 143.4 | 156.0 | 129.2 | top | yes |
| 6 | Plaguebat Fur Gloves (18744) | 127.3 |  |  |  | 127.3 | 137.2 | 117.3 | 133.1 | 117.3 | 155.8 | 171.3 | top |  |
| 7 | Skyfury Gauntlets (20133) | 148.0 |  |  |  | 148.0 | 168.9 | 124.3 | 124.7 | 109.8 | 129.3 | 111.8 | top |  |
| 8 | Gauntlets of The Five Thunders (227006) | 138.0 |  |  | 9.5 | 147.5 | 168.6 | 121.9 | 124.8 | 121.7 | 131.7 | 113.7 | top |  |
| 9 | Darkspinner Claws (13532) | 137.0 |  |  |  | 137.0 | 163.5 | 113.2 | 107.5 | 104.0 | 119.6 | 98.0 | top |  |
| 10 | Raider Gloves (272100) | 112.9 |  |  |  | 112.9 | 119.8 | 106.8 | 129.0 | 104.3 | 140.0 | 161.1 | top |  |
| 11 | Desertstalkers's Gauntlets (20713) | 146.8 |  |  |  | 146.8 | 150.2 | 138.2 | 143.4 | 127.7 | 157.5 | 160.3 | top |  |
| 12 | Albinofur Grips (280026) | 143.4 |  | 4.0 |  | 147.4 | 149.1 | 141.6 | 138.5 | 127.1 | 151.2 | 144.8 | top |  |
| 13 | Beaststalker's Gloves (16676) | 122.3 |  |  | 9.5 | 131.9 | 130.9 | 124.9 | 131.2 | 122.8 | 143.7 | 146.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Scalegut Clenchers (275616) | 142.5 |  |  |  | 142.5 | 144.4 | 137.0 | 132.2 | 122.7 | 146.0 | 136.8 | top, guide |  |
| 15 | Storm Gauntlets (12632) | 113.5 | 5.8 |  |  | 119.3 | 144.8 | 97.3 | 100.5 | 89.7 | 103.8 | 92.4 | top |  |
| 16 | Raider Handguards (272102) | 143.3 |  |  |  | 143.3 | 141.0 | 134.9 | 115.0 | 118.0 | 128.6 | 106.6 | top |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 129.9 |  |  |  | 129.9 | 132.7 | 124.3 | 126.9 | 112.6 | 138.5 | 138.9 | top |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 128.1 |  |  |  | 128.1 | 131.4 | 122.5 | 126.9 | 111.3 | 138.5 | 141.4 | top |  |
| 18 | Masterwork Gauntlets of Agility (10268, suffix 363) | 90.1 |  |  |  | 90.1 | 96.9 | 85.3 | 105.2 | 79.4 | 114.2 | 139.1 | top |  |
| 18 | Masterwork Gauntlets of Shadow Protection (10268, suffix 990365) | 127.4 |  |  |  | 127.4 | 128.2 | 119.6 | 97.5 | 104.9 | 111.2 | 85.8 | top |  |
| 18 | Masterwork Gauntlets of Stamina (10268, suffix 338) | 128.7 |  |  |  | 128.7 | 125.7 | 124.4 | 103.6 | 106.8 | 114.2 | 87.2 | top |  |
| 18 | Masterwork Gauntlets of the Monkey (10268, suffix 621) | 123.8 |  |  |  | 123.8 | 126.8 | 118.4 | 121.8 | 107.0 | 133.0 | 135.1 | top |  |
| 18 | Masterwork Gauntlets of the Monkey (10268, suffix 622) | 125.6 |  |  |  | 125.6 | 128.2 | 120.3 | 121.7 | 108.3 | 133.0 | 132.6 | top |  |
| 19 | Triumphant Gauntlets of Agility (15682, suffix 363) | 90.1 |  |  |  | 90.1 | 96.9 | 85.3 | 105.2 | 79.4 | 114.2 | 139.1 | top |  |
| 19 | Triumphant Gauntlets of Stamina (15682, suffix 338) | 128.7 |  |  |  | 128.7 | 125.7 | 124.4 | 103.6 | 106.8 | 114.2 | 87.2 | top |  |
| 19 | Triumphant Gauntlets of the Monkey (15682, suffix 621) | 123.8 |  |  |  | 123.8 | 126.8 | 118.4 | 121.8 | 107.0 | 133.0 | 135.1 | top |  |
| 19 | Triumphant Gauntlets of the Monkey (15682, suffix 622) | 125.6 |  |  |  | 125.6 | 128.2 | 120.3 | 121.7 | 108.3 | 133.0 | 132.6 | top |  |
| 20 | Savage Gladiator Grips (11730) | 130.6 |  |  | 6.0 | 136.7 | 137.6 | 128.7 | 125.6 | 118.0 | 138.2 | 131.8 | top |  |
| 21 | Edgemaster's Handguards (14551) | 80.2 |  | 25.7 |  | 105.9 | 135.9 | 107.6 | 97.8 | 71.1 | 99.6 | 94.2 | top |  |
| 22 | Mercurial Gauntlets of Stamina (10161, suffix 337) | 123.6 |  |  |  | 123.6 | 120.8 | 119.5 | 99.5 | 102.6 | 109.7 | 83.9 | top |  |
| 22 | Mercurial Gauntlets of the Monkey (10161, suffix 621) | 122.2 |  |  |  | 122.2 | 125.2 | 116.9 | 120.5 | 105.8 | 131.6 | 133.9 | top |  |
| 23 | Fists of The Five Thunders (227022) | 123.5 |  |  | 9.5 | 133.0 | 127.2 | 126.1 | 111.9 | 109.2 | 121.9 | 104.4 | top |  |
| 24 | Magnificent Gauntlets of Agility (15672, suffix 362) | 86.1 |  |  |  | 86.1 | 92.5 | 81.5 | 100.4 | 75.8 | 109.0 | 132.7 | top |  |
| 24 | Magnificent Gauntlets of Stamina (15672, suffix 337) | 122.8 |  |  |  | 122.8 | 120.0 | 118.7 | 98.9 | 102.0 | 109.0 | 83.3 | top |  |
| 24 | Magnificent Gauntlets of the Monkey (15672, suffix 620) | 119.7 |  |  |  | 119.7 | 122.4 | 114.6 | 117.0 | 103.4 | 127.8 | 128.6 | top |  |
| 25 | Wastewalker's Gauntlets (20712) | 124.3 |  |  |  | 124.3 | 121.8 | 117.5 | 117.5 | 113.6 | 130.2 | 126.3 | top |  |
| 26 | Gauntlets of Accuracy (18349) | 103.0 |  |  |  | 103.0 | 128.8 | 80.5 | 110.3 | 87.6 | 114.5 | 129.7 | top |  |
| 27 | Engraved Gauntlets of the Monkey (10232, suffix 620) | 118.1 |  |  |  | 118.1 | 120.9 | 113.1 | 115.7 | 102.2 | 126.4 | 127.5 | top |  |
| 29 | Gauntlets of Elements (16672) | 99.7 |  |  | 10.5 | 110.3 | 126.4 | 89.1 | 94.7 | 94.6 | 99.3 | 86.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Bloodmail Gauntlets (14615) | 119.0 |  |  | 7.3 | 126.3 | 120.2 | 119.4 | 105.5 | 102.3 | 115.2 | 97.7 | top |  |
| 33 | Shadowcraft Gloves (16712) | 89.5 |  |  | 9.5 | 99.0 | 98.3 | 95.3 | 106.4 | 98.5 | 115.5 | 122.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Grasp of The Five Thunders (227014) | 107.5 |  |  | 9.5 | 117.0 | 107.8 | 112.3 | 98.5 | 111.8 | 109.3 | 88.0 | top |  |
| 51 | Dreadmist Wraps (16705) | 84.1 |  |  | 10.5 | 94.6 | 114.1 | 71.9 | 83.3 | 83.5 | 85.3 | 71.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Cadaverous Gloves (14640) | 77.9 |  |  | 8.6 | 86.5 | 84.7 | 83.4 | 72.6 | 73.5 | 78.7 | 65.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 98 | Stormshroud Gloves (21278) | 59.8 |  |  | 1.9 | 61.8 | 84.0 | 40.8 | 54.7 | 37.2 | 52.0 | 50.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 117 | Magister's Gloves (16684) | 55.8 |  |  | 10.5 | 66.3 | 59.7 | 62.2 | 57.9 | 69.7 | 64.4 | 52.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Devout Gloves (16692) | 52.0 |  |  | 10.5 | 62.5 | 54.7 | 59.7 | 55.3 | 68.4 | 61.3 | 48.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Wildheart Gloves (16717) | 36.6 |  |  | 12.8 | 49.4 | 40.4 | 47.6 | 44.8 | 58.1 | 49.9 | 41.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (47 of 1591 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmaw Chain Belt (280067) | 141.1 |  |  |  | 141.1 | 150.8 | 125.7 | 163.6 | 135.1 | 191.2 | 228.0 | top, current |  |
| 2 | Vosh'gajin's Strand (13962) | 96.3 |  |  |  | 96.3 | 103.7 | 80.6 | 121.8 | 96.5 | 157.0 | 199.3 | top |  |
| 3 | Veilpiercer Girdle (280070) | 114.6 |  |  |  | 114.6 | 122.8 | 106.1 | 134.9 | 116.4 | 166.1 | 195.7 | top |  |
| 4 | Girdle of The Five Thunders (227018) | 132.8 |  |  | 9.5 | 142.3 | 167.0 | 116.7 | 119.8 | 110.5 | 125.9 | 111.5 | top |  |
| 5 | Nagmara's Whipping Belt (11866) | 107.3 |  |  |  | 107.3 | 115.7 | 99.1 | 115.8 | 101.8 | 145.6 | 164.3 | top |  |
| 6 | Marksman's Girdle (22232) | 107.9 |  |  |  | 107.9 | 138.7 | 83.0 | 122.5 | 88.1 | 128.1 | 154.6 | top |  |
| 7 | Scalegut Belt (275617) | 134.9 |  |  |  | 134.9 | 138.4 | 129.5 | 131.0 | 117.8 | 144.6 | 142.5 | top, guide |  |
| 8 | Sash of the Grand Hunt (22207) | 130.3 |  |  |  | 130.3 | 133.6 | 123.3 | 128.7 | 113.7 | 141.0 | 144.2 | top |  |
| 9 | Belt of the Trickster (22325) | 92.9 |  |  |  | 92.9 | 99.8 | 87.8 | 110.3 | 86.2 | 119.3 | 141.7 | top |  |
| 10 | Bloodmail Belt (14614) | 124.1 |  |  | 7.3 | 131.4 | 133.8 | 123.9 | 126.9 | 114.9 | 139.1 | 140.7 | top |  |
| 11 | Dinosaur Hide Belt (287040) | 134.4 |  |  |  | 134.4 | 136.3 | 128.8 | 127.5 | 116.3 | 139.3 | 134.2 | top |  |
| 12 | Warpwood Binding (18393) | 122.1 |  |  |  | 122.1 | 121.2 | 115.1 | 121.0 | 102.2 | 131.0 | 135.1 | top, guide |  |
| 13 | Foresight Girdle of Stamina (13387, suffix 337) | 123.1 |  |  |  | 123.1 | 120.3 | 119.0 | 99.1 | 102.2 | 109.2 | 83.5 | top |  |
| 13 | Foresight Girdle of the Monkey (13387, suffix 622) | 123.5 |  |  |  | 123.5 | 126.1 | 118.2 | 120.0 | 106.7 | 131.1 | 131.0 | top |  |
| 13 | Foresight Girdle of the Monkey (13387, suffix 621) | 121.6 |  |  |  | 121.6 | 124.7 | 116.4 | 120.1 | 105.4 | 131.1 | 133.5 | top |  |
| 14 | Masterwork Girdle of Stamina (10269, suffix 337) | 119.1 |  |  |  | 119.1 | 116.4 | 115.1 | 96.0 | 99.2 | 105.7 | 80.6 | top |  |
| 14 | Masterwork Girdle of the Monkey (10269, suffix 622) | 119.5 |  |  |  | 119.5 | 122.1 | 114.3 | 116.9 | 103.7 | 127.6 | 128.1 | top |  |
| 14 | Masterwork Girdle of the Monkey (10269, suffix 621) | 117.6 |  |  |  | 117.6 | 120.8 | 112.5 | 117.0 | 102.4 | 127.6 | 130.6 | top |  |
| 15 | Cord of The Five Thunders (227008) | 120.7 |  |  | 9.5 | 130.3 | 124.6 | 122.8 | 109.2 | 107.0 | 119.0 | 101.6 | top |  |
| 16 | Frostwolf Mail Belt (19088) | 122.9 |  |  |  | 122.9 | 125.2 | 114.9 | 117.7 | 106.2 | 129.7 | 130.1 | top, guide |  |
| 17 | Mercurial Girdle of Stamina (10154, suffix 337) | 118.3 |  |  |  | 118.3 | 115.6 | 114.4 | 95.3 | 98.5 | 105.1 | 80.0 | top |  |
| 17 | Mercurial Girdle of the Monkey (10154, suffix 622) | 118.7 |  |  |  | 118.7 | 121.4 | 113.6 | 116.3 | 103.1 | 127.0 | 127.5 | top |  |
| 17 | Mercurial Girdle of the Monkey (10154, suffix 621) | 116.8 |  |  |  | 116.8 | 120.0 | 111.7 | 116.4 | 101.8 | 127.0 | 130.0 | top |  |
| 18 | Broodwatcher's Belt (275620) | 129.3 |  |  |  | 129.3 | 127.1 | 125.4 | 104.7 | 108.7 | 116.3 | 89.2 | top |  |
| 19 | Triumphant Girdle of Agility (15683, suffix 362) | 80.7 |  |  |  | 80.7 | 87.3 | 76.4 | 96.2 | 71.8 | 104.4 | 128.8 | top |  |
| 19 | Triumphant Girdle of Stamina (15683, suffix 337) | 117.5 |  |  |  | 117.5 | 114.8 | 113.6 | 94.7 | 97.9 | 104.4 | 79.4 | top |  |
| 19 | Triumphant Girdle of the Monkey (15683, suffix 620) | 114.4 |  |  |  | 114.4 | 117.2 | 109.5 | 112.8 | 99.4 | 123.1 | 124.8 | top |  |
| 20 | Sash of The Five Thunders (227010) | 118.0 |  |  | 9.5 | 127.5 | 118.6 | 121.3 | 107.3 | 115.0 | 118.1 | 96.4 | top |  |
| 21 | Girdle of Beastial Fury (11686) | 90.1 |  |  |  | 90.1 | 95.2 | 83.6 | 93.3 | 83.8 | 114.5 | 125.3 | top |  |
| 22 | Frostbite Girdle (14502) | 104.1 |  |  |  | 104.1 | 107.8 | 99.1 | 108.6 | 93.9 | 118.1 | 124.2 | top |  |
| 23 | Stormseeker's Girdle (272399) | 124.1 |  |  |  | 124.1 | 122.3 | 114.7 | 100.2 | 104.3 | 112.6 | 94.8 | top |  |
| 24 | Magnificent Belt of the Monkey (15673, suffix 620) | 113.1 |  |  |  | 113.1 | 115.9 | 108.2 | 111.8 | 98.4 | 122.0 | 123.8 | top |  |
| 25 | Defiler's Mail Girdle (20195) | 114.0 |  |  | 8.8 | 122.8 | 116.8 | 114.7 | 102.1 | 99.6 | 111.6 | 94.5 | top |  |
| 26 | Defiler's Chain Girdle (20150) | 109.5 |  |  | 10.7 | 120.2 | 114.1 | 115.7 | 101.9 | 97.6 | 109.2 | 91.9 | top |  |
| 27 | Shadowcraft Belt (16713) | 86.3 |  |  | 9.5 | 95.9 | 95.1 | 92.2 | 103.9 | 96.1 | 112.7 | 119.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Windseeker's Belt (272410) | 118.8 |  |  |  | 118.8 | 117.0 | 114.6 | 98.2 | 100.0 | 108.7 | 91.4 | top |  |
| 31 | Beaststalker's Belt (16680) | 98.6 |  |  | 9.5 | 108.1 | 105.7 | 102.4 | 106.3 | 102.3 | 116.8 | 117.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Prophet's Waistcord (272402) | 111.4 |  |  |  | 111.4 | 99.5 | 109.5 | 93.4 | 110.2 | 103.8 | 77.6 | top |  |
| 55 | Cadaverous Belt (14636) | 85.7 |  |  | 8.6 | 94.4 | 95.2 | 86.4 | 90.7 | 87.6 | 104.8 | 104.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 56 | Cord of Elements (16673) | 92.9 |  |  | 10.5 | 103.4 | 102.3 | 95.4 | 87.1 | 90.7 | 98.9 | 79.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Defiler's Lizardhide Girdle (20171) | 90.5 |  |  | 8.8 | 99.3 | 93.9 | 92.0 | 83.4 | 80.6 | 90.9 | 78.4 | set partner |  |
| 67 | Defiler's Cloth Girdle (20163) | 89.5 |  |  | 8.8 | 98.3 | 93.3 | 93.7 | 83.8 | 80.8 | 90.3 | 77.9 | set partner |  |
| 77 | Defiler's Leather Girdle (20190) | 86.1 |  |  | 8.8 | 94.9 | 89.3 | 91.1 | 81.2 | 76.6 | 86.6 | 73.8 | set partner |  |
| 98 | Wildheart Belt (16716) | 71.0 |  |  | 12.8 | 83.8 | 78.4 | 78.2 | 71.5 | 80.9 | 79.3 | 65.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Dreadmist Belt (16702) | 64.8 |  |  | 10.5 | 75.3 | 72.4 | 69.9 | 65.3 | 73.5 | 73.2 | 57.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Magister's Belt (16685) | 55.1 |  |  | 10.5 | 65.6 | 66.6 | 58.3 | 55.8 | 58.1 | 63.0 | 53.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Devout Belt (16696) | 43.4 |  |  | 10.5 | 53.9 | 49.6 | 48.5 | 46.8 | 55.0 | 52.5 | 45.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (50 of 1975 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 236.7 |  |  |  | 236.7 | 269.4 | 206.7 | 251.1 | 194.7 | 265.3 | 295.2 | top, current |  |
| 2 | Warstrife Leggings (11821) | 172.2 |  |  |  | 172.2 | 185.5 | 153.0 | 196.3 | 169.2 | 242.0 | 283.3 | top |  |
| 3 | Legguards of the Chromatic Defier (12903) | 215.2 |  |  |  | 215.2 | 225.3 | 202.8 | 222.1 | 189.2 | 244.6 | 264.0 | top, guide |  |
| 4 | Outrider's Leather Pants (22740) | 212.8 |  |  |  | 212.8 | 215.8 | 202.7 | 219.3 | 186.4 | 237.0 | 246.8 | top |  |
| 5 | Leggings of Freedom and Sorrow (270115) | 152.8 |  |  |  | 152.8 | 165.5 | 142.3 | 174.4 | 144.3 | 206.4 | 240.4 | top |  |
| 6 | Tristam Legguards (12964) | 184.4 |  |  |  | 184.4 | 189.2 | 164.2 | 183.6 | 170.1 | 220.8 | 235.6 | top, guide |  |
| 7 | Cured Staghide Leggings (276339) | 133.2 |  |  |  | 133.2 | 146.8 | 123.1 | 158.3 | 127.7 | 191.0 | 230.6 | top |  |
| 8 | Blademaster Leggings (12963) | 113.4 |  |  |  | 113.4 | 146.2 | 72.0 | 142.6 | 104.5 | 173.7 | 228.3 | top |  |
| 9 | Spearfisher's Waders (287031) | 136.6 |  |  |  | 136.6 | 145.9 | 118.7 | 154.6 | 126.2 | 181.3 | 220.8 | top |  |
| 10 | Beaststalker's Pants (16678) | 156.8 |  |  | 9.5 | 166.3 | 168.9 | 157.2 | 178.2 | 155.6 | 194.8 | 215.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Outrider's Mail Leggings (22676) | 210.0 |  |  |  | 210.0 | 193.8 | 194.3 | 171.7 | 180.7 | 194.0 | 155.5 | top |  |
| 12 | Kilt of The Five Thunders (227005) | 178.4 |  |  | 9.5 | 187.9 | 207.7 | 160.8 | 157.4 | 155.5 | 168.1 | 144.5 | top |  |
| 13 | Plaguehound Leggings (18736) | 139.8 |  |  |  | 139.8 | 176.1 | 113.8 | 163.5 | 117.9 | 170.7 | 206.6 | top |  |
| 14 | Leggings of Destruction (18524) | 202.9 |  |  |  | 202.9 | 200.6 | 191.5 | 187.5 | 170.2 | 204.9 | 195.2 | top, guide |  |
| 15 | Outrider's Lizardhide Pants (22741) | 196.7 |  |  |  | 196.7 | 193.5 | 184.4 | 177.9 | 177.6 | 197.7 | 182.3 | top |  |
| 16 | Savage Gladiator Leggings (11728) | 180.1 |  |  | 6.0 | 186.1 | 189.5 | 178.3 | 180.4 | 161.8 | 196.9 | 196.9 | top |  |
| 17 | Masterwork Legplates of Agility (10273, suffix 371) | 126.8 |  |  |  | 126.8 | 136.2 | 120.1 | 147.1 | 111.4 | 159.8 | 193.8 | top |  |
| 17 | Masterwork Legplates of Stamina (10273, suffix 345) | 176.6 |  |  |  | 176.6 | 172.6 | 170.8 | 142.1 | 146.3 | 156.6 | 120.0 | top |  |
| 17 | Masterwork Legplates of the Monkey (10273, suffix 638) | 176.4 |  |  |  | 176.4 | 180.3 | 168.9 | 172.1 | 152.2 | 187.9 | 189.0 | top |  |
| 18 | Legplates of The Five Thunders (227020) | 179.0 |  |  | 9.5 | 188.5 | 185.3 | 178.1 | 154.6 | 158.4 | 171.6 | 144.3 | top |  |
| 19 | Mercurial Legguards of Agility (10162, suffix 370) | 124.1 |  |  |  | 124.1 | 133.1 | 117.6 | 143.4 | 108.9 | 155.8 | 188.4 | top |  |
| 19 | Mercurial Legguards of Shadow Protection (10162, suffix 990562) | 175.5 |  |  |  | 175.5 | 176.6 | 164.8 | 134.4 | 144.4 | 153.2 | 118.4 | top |  |
| 19 | Mercurial Legguards of Stamina (10162, suffix 345) | 175.5 |  |  |  | 175.5 | 171.6 | 169.7 | 141.2 | 145.5 | 155.7 | 119.2 | top |  |
| 19 | Mercurial Legguards of the Monkey (10162, suffix 635) | 170.2 |  |  |  | 170.2 | 173.9 | 163.0 | 165.4 | 146.6 | 180.8 | 181.4 | top |  |
| 20 | Triumphant Legplates of Agility (15685, suffix 370) | 124.1 |  |  |  | 124.1 | 133.1 | 117.6 | 143.4 | 108.9 | 155.8 | 188.4 | top |  |
| 20 | Triumphant Legplates of Shadow Protection (15685, suffix 990562) | 175.5 |  |  |  | 175.5 | 176.6 | 164.8 | 134.4 | 144.4 | 153.2 | 118.4 | top |  |
| 20 | Triumphant Legplates of Stamina (15685, suffix 345) | 175.5 |  |  |  | 175.5 | 171.6 | 169.7 | 141.2 | 145.5 | 155.7 | 119.2 | top |  |
| 20 | Triumphant Legplates of the Monkey (15685, suffix 635) | 170.2 |  |  |  | 170.2 | 173.9 | 163.0 | 165.4 | 146.6 | 180.8 | 181.4 | top |  |
| 21 | Bloodmail Legguards (14612) | 177.4 |  |  | 7.3 | 184.7 | 186.0 | 174.0 | 169.6 | 158.5 | 186.9 | 179.9 | top |  |
| 22 | Magnificent Leggings of Agility (15676, suffix 370) | 121.7 |  |  |  | 121.7 | 130.8 | 115.3 | 141.5 | 107.1 | 153.7 | 186.6 | top |  |
| 22 | Magnificent Leggings of Stamina (15676, suffix 344) | 169.7 |  |  |  | 169.7 | 165.8 | 164.1 | 136.5 | 140.6 | 150.5 | 115.3 | top |  |
| 22 | Magnificent Leggings of the Monkey (15676, suffix 635) | 167.8 |  |  |  | 167.8 | 171.5 | 160.7 | 163.6 | 144.8 | 178.7 | 179.6 | top |  |
| 23 | Shadowcraft Pants (16709) | 128.6 |  |  | 9.5 | 138.1 | 139.7 | 132.4 | 155.3 | 137.1 | 168.2 | 185.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Unbridled Leggings (18298) | 136.3 |  |  |  | 136.3 | 144.1 | 127.1 | 139.3 | 125.9 | 171.5 | 184.8 | top |  |
| 26 | Silvermoon Leggings (18378) | 177.7 |  |  |  | 177.7 | 176.7 | 167.3 | 155.6 | 156.3 | 174.5 | 150.0 | top |  |
| 27 | Impenetrable Legguards of Stamina (15665, suffix 343) | 165.1 |  |  |  | 165.1 | 161.4 | 159.7 | 132.8 | 136.7 | 146.5 | 112.3 | top |  |
| 27 | Impenetrable Legguards of the Monkey (15665, suffix 632) | 161.7 |  |  |  | 161.7 | 165.1 | 154.8 | 157.0 | 139.1 | 171.5 | 171.9 | top |  |
| 29 | Maelstrom Leggings (14522) | 174.8 |  |  |  | 174.8 | 167.4 | 165.2 | 141.9 | 152.7 | 158.7 | 126.5 | top |  |
| 30 | Legplates of the Chromatic Defier (12945) | 174.0 |  |  |  | 174.0 | 165.4 | 165.6 | 142.1 | 158.3 | 160.7 | 128.3 | top |  |
| 32 | Leggings of The Five Thunders (227012) | 160.9 |  |  | 9.5 | 170.5 | 160.3 | 163.0 | 141.3 | 155.5 | 157.1 | 126.9 | top |  |
| 39 | Outrider's Silk Leggings (22747) | 161.9 |  |  |  | 161.9 | 155.4 | 153.1 | 133.9 | 147.4 | 149.3 | 119.3 | top |  |
| 59 | Kilt of Elements (16668) | 131.5 |  |  | 10.5 | 142.0 | 135.4 | 134.6 | 119.7 | 131.3 | 135.1 | 107.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Cadaverous Leggings (14638) | 123.4 |  |  | 8.6 | 132.1 | 132.0 | 122.7 | 121.6 | 119.3 | 138.6 | 131.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 67 | Defias Enforcer's Legguards (276746) | 88.6 |  |  |  | 88.6 | 122.0 | 65.3 | 105.6 | 69.7 | 108.1 | 137.6 | unvalued: set not in the sim |  |
| 74 | Stormshroud Pants (15057) | 77.9 |  |  | 1.9 | 79.8 | 76.8 | 67.2 | 91.8 | 70.9 | 110.1 | 132.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 92 | Wildheart Kilt (16719) | 110.4 |  |  | 12.8 | 123.2 | 115.6 | 117.1 | 105.2 | 117.7 | 116.5 | 95.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Magister's Leggings (16687) | 93.8 |  |  | 10.5 | 104.3 | 118.4 | 82.4 | 92.0 | 98.4 | 96.5 | 81.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Dreadmist Leggings (16699) | 89.5 |  |  | 10.5 | 100.0 | 89.9 | 95.3 | 86.7 | 104.5 | 96.2 | 75.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | The Postmaster's Trousers (13389) | 84.4 |  |  | 10.9 | 95.3 | 87.9 | 89.0 | 81.9 | 96.0 | 91.3 | 74.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 126 | Devout Skirt (16694) | 78.0 |  |  | 10.5 | 88.5 | 77.8 | 84.1 | 77.4 | 95.6 | 86.2 | 67.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (48 of 1648 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ash Covered Boots (18716) | 126.0 |  |  |  | 126.0 | 138.0 | 110.0 | 155.1 | 126.6 | 188.0 | 232.3 | top |  |
| 2 | Wind Dancer Boots (13260) | 102.5 |  |  |  | 102.5 | 104.7 | 90.1 | 125.7 | 109.8 | 150.9 | 185.6 | top |  |
| 3 | Bloodmail Boots (14616) | 144.5 |  |  | 7.3 | 151.9 | 179.3 | 125.3 | 139.1 | 119.5 | 146.5 | 144.2 | top |  |
| 4 | Beaststalker's Boots (16675) | 131.5 |  |  | 9.5 | 141.0 | 146.8 | 134.1 | 148.4 | 124.7 | 161.0 | 176.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Boots of Ferocity (22472) | 117.9 |  |  |  | 117.9 | 126.2 | 110.0 | 129.5 | 110.2 | 153.9 | 175.1 | top |  |
| 6 | Defiler's Chain Greaves (20154) | 153.6 |  |  | 10.7 | 164.3 | 167.2 | 156.0 | 157.9 | 143.1 | 172.4 | 171.7 | top, current |  |
| 7 | Defiler's Mail Greaves (20199) | 153.6 |  |  | 8.8 | 162.4 | 165.2 | 154.1 | 156.0 | 141.2 | 170.4 | 169.8 | top |  |
| 8 | Drudge Boots (21532) | 151.1 |  |  |  | 151.1 | 157.2 | 145.3 | 150.1 | 135.5 | 169.0 | 168.0 | top |  |
| 9 | Timmy's Galoshes (13402) | 139.7 |  |  |  | 139.7 | 144.1 | 131.2 | 140.6 | 121.5 | 154.3 | 163.3 | top, guide |  |
| 10 | Windreaver Greaves (13967) | 120.5 |  |  |  | 120.5 | 153.4 | 95.3 | 130.5 | 94.2 | 136.2 | 161.3 | top |  |
| 11 | Swiftdart Battleboots (13284) | 135.9 |  |  |  | 135.9 | 140.0 | 127.6 | 136.0 | 118.1 | 149.3 | 157.1 | top, guide |  |
| 12 | Shadowy Mail Greaves (18694) | 155.8 |  |  |  | 155.8 | 154.8 | 147.9 | 122.3 | 129.1 | 137.3 | 106.3 | top |  |
| 13 | Savage Gladiator Greaves (11731) | 136.1 |  |  | 6.0 | 142.1 | 145.3 | 136.1 | 139.9 | 123.8 | 152.5 | 155.6 | top, guide |  |
| 14 | Shadowcraft Boots (16711) | 101.8 |  |  | 9.5 | 111.3 | 125.8 | 100.5 | 126.1 | 99.5 | 134.0 | 155.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Potent Treads (279906) | 117.2 |  |  |  | 117.2 | 123.1 | 107.1 | 117.2 | 107.7 | 144.2 | 154.2 | top |  |
| 16 | Flame Walkers (18047) | 119.4 |  |  |  | 119.4 | 122.8 | 106.4 | 118.3 | 108.7 | 143.1 | 154.0 | top |  |
| 17 | Octoclaw Chain Boots (280017) | 151.4 |  |  |  | 151.4 | 152.8 | 142.2 | 138.9 | 129.4 | 153.5 | 146.7 | top |  |
| 18 | Greaves of Withering Despair (22240) | 126.5 |  |  |  | 126.5 | 151.5 | 101.7 | 104.7 | 95.2 | 109.9 | 95.9 | top |  |
| 19 | Mongoose Boots (18506) | 100.6 |  |  |  | 100.6 | 107.8 | 95.2 | 118.0 | 92.6 | 127.8 | 150.9 | top |  |
| 20 | Treads of The Five Thunders (227023) | 140.8 |  |  | 9.5 | 150.3 | 142.6 | 140.9 | 124.1 | 133.2 | 139.9 | 115.2 | top |  |
| 21 | Fleetfoot Greaves (11627) | 114.1 |  |  |  | 114.1 | 119.6 | 107.3 | 121.6 | 100.0 | 132.9 | 148.9 | top |  |
| 22 | Slippers of The Five Thunders (227007) | 137.6 |  |  | 9.5 | 147.1 | 140.7 | 140.0 | 122.4 | 132.7 | 135.8 | 112.7 | top |  |
| 23 | Masterwork Boots of Agility (10270, suffix 363) | 95.7 |  |  |  | 95.7 | 102.4 | 90.7 | 109.6 | 83.6 | 119.1 | 143.2 | top |  |
| 23 | Masterwork Boots of Shadow Protection (10270, suffix 990365) | 133.0 |  |  |  | 133.0 | 133.7 | 125.0 | 101.8 | 109.1 | 116.1 | 89.9 | top |  |
| 23 | Masterwork Boots of Stamina (10270, suffix 338) | 134.2 |  |  |  | 134.2 | 131.2 | 129.8 | 108.0 | 111.1 | 119.0 | 91.3 | top |  |
| 23 | Masterwork Boots of the Monkey (10270, suffix 621) | 129.3 |  |  |  | 129.3 | 132.3 | 123.8 | 126.1 | 111.2 | 137.8 | 139.2 | top |  |
| 23 | Masterwork Boots of the Monkey (10270, suffix 622) | 131.2 |  |  |  | 131.2 | 133.6 | 125.7 | 126.1 | 112.5 | 137.8 | 136.7 | top |  |
| 24 | Triumphant Sabatons of Agility (15678, suffix 363) | 95.7 |  |  |  | 95.7 | 102.4 | 90.7 | 109.6 | 83.6 | 119.1 | 143.2 | top |  |
| 24 | Triumphant Sabatons of Stamina (15678, suffix 338) | 134.2 |  |  |  | 134.2 | 131.2 | 129.8 | 108.0 | 111.1 | 119.0 | 91.3 | top |  |
| 24 | Triumphant Sabatons of the Monkey (15678, suffix 622) | 131.2 |  |  |  | 131.2 | 133.6 | 125.7 | 126.1 | 112.5 | 137.8 | 136.7 | top |  |
| 24 | Triumphant Sabatons of the Monkey (15678, suffix 621) | 129.3 |  |  |  | 129.3 | 132.3 | 123.8 | 126.1 | 111.2 | 137.8 | 139.2 | top |  |
| 25 | Heavy Timbermaw Boots (19048) | 143.2 |  |  |  | 143.2 | 139.9 | 138.2 | 115.7 | 118.7 | 127.4 | 99.1 | top |  |
| 26 | Mercurial Greaves of Stamina (10155, suffix 338) | 132.6 |  |  |  | 132.6 | 129.7 | 128.3 | 106.7 | 109.9 | 117.7 | 90.2 | top |  |
| 26 | Mercurial Greaves of the Monkey (10155, suffix 621) | 127.7 |  |  |  | 127.7 | 130.7 | 122.3 | 124.9 | 110.0 | 136.4 | 138.0 | top |  |
| 27 | Defiler's Leather Boots (20186) | 126.9 |  |  | 8.8 | 135.7 | 137.7 | 130.2 | 130.8 | 119.2 | 141.9 | 139.2 | top |  |
| 29 | Odious Greaves (18379) | 140.9 |  |  |  | 140.9 | 137.8 | 133.9 | 113.6 | 116.7 | 125.9 | 100.3 | top |  |
| 34 | Defiler's Lizardhide Boots (20167) | 126.2 |  |  | 8.8 | 135.0 | 135.5 | 128.0 | 123.7 | 117.5 | 135.2 | 126.4 | top |  |
| 37 | Greaves of The Five Thunders (227015) | 123.6 |  |  | 9.5 | 133.1 | 120.1 | 126.6 | 111.5 | 129.2 | 125.4 | 99.3 | top |  |
| 47 | Cadaverous Walkers (14641) | 117.0 |  |  | 8.6 | 125.6 | 122.8 | 121.3 | 103.9 | 107.2 | 113.3 | 89.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 50 | Defiler's Cloth Boots (20159) | 112.2 |  |  | 8.8 | 121.0 | 119.0 | 115.6 | 99.9 | 103.9 | 109.9 | 89.4 | set partner |  |
| 78 | Boots of Elements (16670) | 87.1 |  |  | 10.5 | 97.6 | 93.2 | 95.3 | 97.2 | 96.2 | 106.1 | 107.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Sandals (16704) | 85.0 |  |  | 10.5 | 95.6 | 89.8 | 91.8 | 81.7 | 92.4 | 89.6 | 69.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | The Postmaster's Treads (13391) | 81.2 |  |  | 10.9 | 92.1 | 88.2 | 86.4 | 78.1 | 86.5 | 86.2 | 70.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 101 | Defias Enforcer's Prowlers (287021) | 89.9 |  |  |  | 89.9 | 87.8 | 86.5 | 73.7 | 76.5 | 80.8 | 62.3 | unvalued: set not in the sim |  |
| 106 | Wildheart Boots (16715) | 74.1 |  |  | 12.8 | 87.0 | 78.6 | 83.6 | 75.1 | 88.0 | 82.8 | 65.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Devout Sandals (16691) | 56.2 |  |  | 10.5 | 66.7 | 58.7 | 63.7 | 58.6 | 71.9 | 64.9 | 50.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Magister's Boots (16682) | 55.3 |  |  | 10.5 | 65.8 | 59.3 | 61.7 | 57.5 | 69.2 | 64.0 | 52.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Stormcloth Boots (10039) | 62.7 |  |  |  | 62.7 | 62.2 | 60.9 | 52.7 | 56.0 | 57.8 | 46.9 | unvalued: set not in the sim |  |

## finger (48 of 963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drakeclaw Band of Eluding (10795, suffix 1769) | 44.8 |  |  |  | 44.8 | 57.8 | 31.5 | 84.8 | 58.1 | 113.0 | 169.5 | top, current |  |
| 1 | Drakeclaw Band of Stamina (10795, suffix 287) | 65.8 |  |  |  | 65.8 | 69.0 | 61.6 | 66.5 | 62.6 | 81.0 | 82.6 | top |  |
| 1 | Drakeclaw Band of the Monkey (10795, suffix 610) | 63.1 |  |  |  | 63.1 | 70.1 | 58.2 | 78.6 | 63.2 | 93.5 | 113.7 | top |  |
| 2 | Ring of Awareness (272409) | 69.8 |  |  |  | 69.8 | 79.0 | 62.8 | 85.9 | 71.6 | 112.5 | 138.1 | top |  |
| 3 | Prismatic Band of Eluding (12017, suffix 1773) | 32.7 |  |  |  | 32.7 | 41.5 | 21.6 | 64.0 | 43.4 | 82.0 | 124.8 | top |  |
| 3 | Prismatic Band of the Defender (12017, suffix 990423) | 59.4 |  |  |  | 59.4 | 63.0 | 55.5 | 61.7 | 57.4 | 75.6 | 80.0 | top |  |
| 4 | Jungle Ring of Eluding (12016, suffix 1770) | 31.1 |  |  |  | 31.1 | 39.5 | 20.1 | 61.0 | 41.7 | 78.8 | 120.1 | top |  |
| 4 | Jungle Ring of the Defender (12016, suffix 990424) | 55.9 |  |  |  | 55.9 | 59.6 | 52.1 | 58.8 | 54.3 | 72.5 | 77.8 | top |  |
| 5 | Band of the Steadfast Hero (22331) | 69.3 |  |  |  | 69.3 | 76.1 | 63.3 | 79.2 | 69.1 | 101.1 | 117.2 | top |  |
| 6 | Dark Iron Ring of Eluding (11945, suffix 1766) | 29.4 |  |  |  | 29.4 | 37.5 | 18.6 | 58.1 | 39.9 | 75.7 | 115.4 | top |  |
| 7 | Arctic Ring of Eluding (12014, suffix 1766) | 29.4 |  |  |  | 29.4 | 37.5 | 18.6 | 58.1 | 39.9 | 75.7 | 115.4 | top |  |
| 8 | Swamp Ring of Eluding (12015, suffix 1768) | 29.4 |  |  |  | 29.4 | 37.5 | 18.6 | 58.1 | 39.9 | 75.7 | 115.4 | top |  |
| 9 | Ezra's Seal of Authenticity (276396) | 65.5 |  |  |  | 65.5 | 70.5 | 57.0 | 75.3 | 67.4 | 95.0 | 110.3 | top |  |
| 10 | Ring of Demonic Potency (18315) | 58.8 |  |  |  | 58.8 | 65.8 | 53.4 | 70.1 | 59.5 | 91.0 | 108.7 | top |  |
| 11 | Jasper Link of Eluding (11978, suffix 1760) | 26.2 |  |  |  | 26.2 | 33.5 | 15.7 | 52.2 | 36.3 | 69.5 | 106.0 | top |  |
| 12 | Peridot Circle of Eluding (11979, suffix 1760) | 26.2 |  |  |  | 26.2 | 33.5 | 15.7 | 52.2 | 36.3 | 69.5 | 106.0 | top |  |
| 12 | Peridot Circle of the Defender (11979, suffix 990424) | 55.9 |  |  |  | 55.9 | 59.6 | 52.1 | 58.8 | 54.3 | 72.5 | 77.8 | top |  |
| 13 | Opal Ring of Eluding (11980, suffix 1760) | 26.2 |  |  |  | 26.2 | 33.5 | 15.7 | 52.2 | 36.3 | 69.5 | 106.0 | top |  |
| 13 | Opal Ring of the Defender (11980, suffix 990423) | 59.4 |  |  |  | 59.4 | 63.0 | 55.5 | 61.7 | 57.4 | 75.6 | 80.0 | top |  |
| 13 | Opal Ring of the Monkey (11980, suffix 614) | 56.1 |  |  |  | 56.1 | 59.2 | 53.1 | 63.6 | 53.4 | 68.8 | 75.8 | top |  |
| 14 | Quicksilver Ring of Eluding (11991, suffix 1760) | 26.2 |  |  |  | 26.2 | 33.5 | 15.7 | 52.2 | 36.3 | 69.5 | 106.0 | top |  |
| 15 | Vermilion Band of Eluding (11992, suffix 1760) | 26.2 |  |  |  | 26.2 | 33.5 | 15.7 | 52.2 | 36.3 | 69.5 | 106.0 | top |  |
| 15 | Vermilion Band of the Defender (11992, suffix 990424) | 55.9 |  |  |  | 55.9 | 59.6 | 52.1 | 58.8 | 54.3 | 72.5 | 77.8 | top |  |
| 16 | Obsidian Band of Eluding (12004, suffix 1760) | 26.2 |  |  |  | 26.2 | 33.5 | 15.7 | 52.2 | 36.3 | 69.5 | 106.0 | top |  |
| 17 | Granite Ring of Eluding (12005, suffix 1760) | 26.2 |  |  |  | 26.2 | 33.5 | 15.7 | 52.2 | 36.3 | 69.5 | 106.0 | top |  |
| 17 | Granite Ring of the Defender (12005, suffix 990424) | 55.9 |  |  |  | 55.9 | 59.6 | 52.1 | 58.8 | 54.3 | 72.5 | 77.8 | top |  |
| 18 | Naglering (11669) | 67.9 | 9.3 |  |  | 77.2 | 81.6 | 72.4 | 80.0 | 72.7 | 97.1 | 104.9 | top |  |
| 23 | Onyx Ring of Eluding (12001, suffix 1757) | 24.5 |  |  |  | 24.5 | 31.5 | 14.2 | 49.3 | 34.6 | 66.3 | 101.4 | top |  |
| 24 | Marble Circle of Eluding (12002, suffix 1757) | 24.5 |  |  |  | 24.5 | 31.5 | 14.2 | 49.3 | 34.6 | 66.3 | 101.4 | top |  |
| 25 | Cutthroat's Signet (272408) | 69.8 |  |  |  | 69.8 | 101.0 | 47.5 | 82.1 | 55.9 | 82.4 | 100.0 | top, current |  |
| 26 | Don Julio's Band (19325) | 68.8 |  |  |  | 68.8 | 90.5 | 47.2 | 61.7 | 47.2 | 59.3 | 52.9 | top |  |
| 27 | Innervating Band (18701) | 55.7 |  |  |  | 55.7 | 60.4 | 52.4 | 69.6 | 54.3 | 75.0 | 90.1 | top |  |
| 28 | Venomvessel Ring (280015) | 58.9 |  |  |  | 58.9 | 83.6 | 37.0 | 52.4 | 47.4 | 50.7 | 42.1 | top |  |
| 29 | Myrmidon's Signet (2246) | 76.0 |  |  |  | 76.0 | 76.9 | 72.4 | 74.4 | 70.1 | 81.1 | 76.8 | top, guide |  |
| 30 | Rune Band of Wizardry (22339) | 52.8 |  |  |  | 52.8 | 79.2 | 33.1 | 48.2 | 37.3 | 45.2 | 42.0 | top |  |
| 31 | Legionnaire's Band (19510) | 51.8 |  |  |  | 51.8 | 55.1 | 48.7 | 60.9 | 50.0 | 66.1 | 76.3 | top |  |
| 32 | Magma Forged Band (22255) | 47.4 |  |  |  | 47.4 | 51.2 | 44.5 | 58.6 | 46.2 | 63.3 | 75.8 | top |  |
| 33 | Ouroboros Ring (260216) | 75.2 |  |  |  | 75.2 | 73.5 | 72.6 | 61.3 | 63.5 | 67.7 | 52.3 | top |  |
| 34 | Band of Flesh (13373) | 74.1 |  |  |  | 74.1 | 73.5 | 71.1 | 65.7 | 65.6 | 72.0 | 60.7 | top |  |
| 37 | Ring of Protection (15855) | 71.1 |  |  |  | 71.1 | 69.6 | 68.8 | 56.9 | 57.8 | 62.8 | 49.0 | top |  |
| 39 | Blackstone Ring (17713) | 44.7 |  |  |  | 44.7 | 70.7 | 24.3 | 39.9 | 29.4 | 37.0 | 34.7 | top |  |
| 40 | Thrall's Resolve (12544) | 67.2 |  |  |  | 67.2 | 65.8 | 64.9 | 54.1 | 54.6 | 59.9 | 48.2 | top |  |
| 41 | Tarnished Elven Ring (18500) | 36.4 |  |  |  | 36.4 | 66.8 | 16.3 | 50.3 | 24.8 | 46.3 | 65.1 | top |  |
| 42 | Channeler's Ring (272406) | 35.5 |  |  |  | 35.5 | 62.3 | 12.6 | 31.9 | 21.9 | 29.7 | 33.0 | top |  |
| 46 | Insurgent's Band (272064) | 59.5 |  |  |  | 59.5 | 57.9 | 57.1 | 49.5 | 53.0 | 53.9 | 39.3 | top |  |
| 48 | Darkspear Signet (272068) | 56.9 |  |  |  | 56.9 | 50.0 | 53.0 | 47.0 | 56.8 | 54.1 | 36.0 | top |  |
| 59 | The Postmaster's Seal (13392) | 31.1 |  |  | 10.9 | 42.0 | 36.9 | 41.2 | 39.0 | 48.7 | 42.3 | 34.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 129 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (60 of 109 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Frostwolf Insignia Rank 6 (17909) | 36.0 |  |  |  | 36.0 | 47.0 | 16.5 | 75.2 | 55.0 | 107.7 | 165.3 | top, current: unmodelled use |  |
| 2 | Defender's Grip Stabilizer (272440) | 44.8 |  |  |  | 44.8 | 59.5 | 37.0 | 77.1 | 53.4 | 110.9 | 160.8 | top, guide |  |
| 3 | The Lion Horn of Stormwind (14557) | 27.6 |  |  |  | 27.6 | 36.6 | 22.7 | 47.5 | 32.8 | 68.3 | 98.9 | top |  |
| 4 | Smotts' Compass (4130) | 18.0 |  |  |  | 18.0 | 23.5 | 8.3 | 37.6 | 27.5 | 53.8 | 82.6 | top |  |
| 5 | Mark of Tyranny (13966) | 18.0 |  |  |  | 18.0 | 23.5 | 8.3 | 37.6 | 27.5 | 53.8 | 82.6 | top, guide |  |
| 6 | Frostwolf Insignia Rank 3 (17906) | 18.0 |  |  |  | 18.0 | 23.5 | 8.3 | 37.6 | 27.5 | 53.8 | 82.6 | top, unvalued: unmodelled use |  |
| 7 | Frostwolf Insignia Rank 4 (17907) | 18.0 |  |  |  | 18.0 | 23.5 | 8.3 | 37.6 | 27.5 | 53.8 | 82.6 | top, unvalued: unmodelled use |  |
| 8 | Frostwolf Insignia Rank 5 (17908) | 18.0 |  |  |  | 18.0 | 23.5 | 8.3 | 37.6 | 27.5 | 53.8 | 82.6 | top, unvalued: unmodelled use |  |
| 9 | Arena Grand Master (19024) | 18.0 |  |  |  | 18.0 | 23.5 | 8.3 | 37.6 | 27.5 | 53.8 | 82.6 | top, unvalued: unmodelled use |  |
| 10 | Adaptive Combat Assistant (272437) | 29.4 | 18.2 |  |  | 47.6 | 81.6 | 51.3 | 51.4 | 23.7 | 48.3 | 50.5 | top |  |
| 11 | Fingerbreaker Stamp (276743) | 20.7 |  |  |  | 20.7 | 27.5 | 17.1 | 35.6 | 24.6 | 51.2 | 74.2 | top |  |
| 12 | Demon's Blood (10779) | 38.4 |  |  |  | 38.4 | 46.2 | 31.3 | 38.6 | 37.5 | 54.4 | 64.5 | top |  |
| 13 | Force of Will (11810) | 13.8 | 3.7 |  |  | 17.4 | 22.0 | 15.0 | 27.4 | 20.1 | 37.8 | 53.1 | top |  |
| 14 | Smolderweb's Eye (13213) | 20.7 |  |  |  | 20.7 | 48.0 | 1.7 | 19.4 | 8.0 | 16.1 | 18.3 | top |  |
| 15 | Shen'dralar Relic (277559) | 45.4 |  |  |  | 45.4 | 47.0 | 42.8 | 36.1 | 40.1 | 42.1 | 30.4 | top |  |
| 16 | Relentless Raider's Seal (272060) | 42.8 |  |  |  | 42.8 | 43.2 | 40.7 | 34.5 | 37.9 | 39.2 | 28.1 | top |  |
| 17 | Defiler's Talisman (20072) | 41.6 |  |  |  | 41.6 | 40.5 | 40.1 | 34.2 | 37.0 | 37.5 | 26.5 | top, unvalued: unmodelled use |  |
| 18 | Darkspear Voodoo Seal (272061) | 36.5 |  |  |  | 36.5 | 28.7 | 32.7 | 30.2 | 40.3 | 36.4 | 22.9 | top |  |
| 19 | Darkmoon Card: Heroism (19287) | 0.0 | 39.9 |  |  | 39.9 | 39.9 | 39.9 | 39.9 | 39.9 | 39.9 | 39.9 | top |  |
| 20 | Ultra-Flash Shadow Reflector (18639) | 32.8 |  |  |  | 32.8 | 37.2 | 26.5 | 19.8 | 28.1 | 27.0 | 20.1 | top, unvalued: unmodelled use |  |
| 21 | Parachute-Priest Pager (274761) | 32.8 |  |  |  | 32.8 | 37.2 | 26.5 | 19.8 | 28.1 | 27.0 | 20.1 | top |  |
| 22 | Sayaad Charm (284231) | 32.8 |  |  |  | 32.8 | 37.2 | 26.5 | 19.8 | 28.1 | 27.0 | 20.1 | top |  |
| 23 | Rune of the Guard Captain (19120) | 16.7 |  |  |  | 16.7 | 35.3 | 3.0 | 15.9 | 7.6 | 12.8 | 15.0 | top |  |
| 24 | Defiler's Talisman (21115) | 34.7 |  |  |  | 34.7 | 33.8 | 33.5 | 28.5 | 30.8 | 31.2 | 22.1 | top, unvalued: unmodelled use |  |
| 25 | Scalding Flamehoof (280074) | 25.2 |  |  |  | 25.2 | 24.6 | 23.2 | 27.8 | 26.9 | 30.7 | 32.6 | top |  |
| 26 | Guardian Talisman (1490) | 31.2 |  |  |  | 31.2 | 30.4 | 30.1 | 25.7 | 27.7 | 28.1 | 19.9 | top |  |
| 27 | Mark of the Chosen (17774) | 0.0 | 28.4 |  |  | 28.4 | 28.4 | 28.4 | 28.4 | 28.4 | 28.4 | 28.4 | top |  |
| 28 | Mushgog's Crown of Thorns (277558) | 24.6 |  |  |  | 24.6 | 27.9 | 19.9 | 14.9 | 21.0 | 20.2 | 15.0 | top |  |
| 29 | Barov Peasant Caller (14022) | 0.0 | 27.8 |  |  | 27.8 | 27.8 | 27.8 | 27.8 | 27.8 | 27.8 | 27.8 | top |  |
| 30 | Hand of Justice (11815) | 2.8 | 20.9 |  |  | 23.7 | 23.6 | 23.5 | 23.6 | 23.6 | 23.7 | 23.7 | top |  |
| 33 | Heart of Wyrmthalak (22321) | 0.0 | 18.8 |  |  | 18.8 | 18.8 | 18.8 | 18.8 | 18.8 | 18.8 | 19.2 | top |  |
| 34 | Flamebreak Talisman (280071) | 0.0 | 17.5 |  |  | 17.5 | 17.5 | 17.5 | 17.5 | 17.5 | 17.5 | 18.0 | current |  |
| 35 | Chained Essence of Eranikus (10455) | 0.0 | 17.5 |  |  | 17.5 | 17.5 | 17.5 | 17.5 | 17.5 | 17.5 | 17.5 | guide |  |
| 49 | Ankh of Life (1713) | -0.5 |  |  |  | -0.5 | -5.5 | 0.2 | 1.2 | 8.6 | 1.8 | -0.9 | unvalued: unmodelled use |  |
| 54 | Heart of Noxxion (17744) | 3.5 |  |  |  | 3.5 | 5.0 | 4.1 | 2.6 | 3.7 | 6.0 | 3.7 | unvalued: unmodelled use |  |
| 55 | Vigilance Charm (18370) | 5.1 |  |  |  | 5.1 | 5.0 | 4.7 | 4.9 | 4.9 | 5.6 | 5.9 | guide |  |
| 60 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.5 | unvalued: unmodelled use |  |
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
| 1 | Iceblade Hacker (13952) | 0.0 | 363.4 |  |  | 363.4 | 363.4 | 363.4 | 363.4 | 363.4 | 363.4 | 363.4 | top, current |  |
| 2 | Bone Slicing Hatchet (18737) | 38.5 |  | 91.2 |  | 129.8 | 134.2 | 127.3 | 143.6 | 129.7 | 147.5 | 163.1 | top |  |
| 3 | Lefty's Brass Knuckle (22317) | 23.6 |  | 88.3 |  | 111.9 | 116.3 | 109.8 | 127.3 | 113.4 | 130.2 | 149.1 | top |  |
| 4 | Well Balanced Axe (18347) | 49.2 |  | 76.9 |  | 126.0 | 129.3 | 123.3 | 134.8 | 124.1 | 139.4 | 148.3 | top |  |
| 5 | Mastersmith's Hammer (18048) | 99.4 |  | 18.5 |  | 117.9 | 145.6 | 96.9 | 107.3 | 101.6 | 108.9 | 102.8 | top |  |
| 6 | Bagh Nakh (250618) | 38.5 |  | 66.5 |  | 105.0 | 109.4 | 102.5 | 118.8 | 104.9 | 122.7 | 138.4 | top |  |
| 7 | Scout's Blade (19542) | 38.5 |  | 61.2 |  | 99.7 | 104.1 | 97.2 | 113.5 | 99.6 | 117.4 | 133.1 | top |  |
| 8 | Shadowblade (2163) | 27.4 | 8.7 | 65.3 |  | 101.5 | 130.0 | 81.5 | 107.0 | 89.4 | 103.3 | 114.2 | top |  |
| 9 | Scarlet Kris (5267) | 51.0 |  | 60.0 |  | 111.0 | 113.8 | 108.3 | 117.8 | 108.5 | 122.5 | 128.9 | top |  |
| 10 | Blesswind Hammer of the Channeler (15229, suffix 990614) | 59.6 |  | 66.6 |  | 126.2 | 124.8 | 125.2 | 119.6 | 127.1 | 124.5 | 116.0 | top |  |
| 10 | Blesswind Hammer of the Defender (15229, suffix 990177) | 37.3 |  | 66.6 |  | 103.9 | 106.7 | 101.2 | 106.8 | 103.1 | 116.7 | 121.8 | top |  |
| 11 | Felstone Reaver of the Channeler (15239, suffix 990622) | 62.2 |  | 61.5 |  | 123.8 | 122.1 | 122.8 | 117.2 | 125.5 | 122.3 | 113.6 | top |  |
| 11 | Felstone Reaver of the Defender (15239, suffix 990169) | 40.8 |  | 61.5 |  | 102.3 | 105.1 | 99.5 | 104.6 | 101.2 | 114.8 | 119.0 | top |  |
| 11 | Felstone Reaver of the Sorcerer (15239, suffix 990629) | 61.4 |  | 61.5 |  | 123.0 | 123.8 | 119.8 | 115.4 | 120.4 | 121.0 | 115.5 | top |  |
| 12 | Mindfang (20214) | 106.2 |  | 18.4 |  | 124.5 | 122.2 | 121.8 | 113.7 | 115.2 | 120.6 | 111.5 | top |  |
| 13 | Hand of Edward the Odd (2243) | 69.2 | 0.5 | 45.5 |  | 115.2 | 113.6 | 111.9 | 110.2 | 122.5 | 117.3 | 115.0 | top, guide |  |
| 14 | Swiftstrike Cudgel (11964) | 23.6 |  | 75.4 |  | 99.0 | 122.2 | 82.8 | 104.7 | 89.5 | 101.9 | 112.2 | top |  |
| 15 | Timeworn Mace (18376) | 55.0 |  | 65.8 |  | 120.8 | 119.5 | 118.8 | 111.0 | 113.2 | 115.7 | 104.0 | top |  |
| 16 | Hedgecutter (18498) | 40.7 | 8.5 | 70.3 |  | 119.5 | 118.5 | 118.0 | 112.7 | 115.2 | 116.0 | 106.1 | top |  |
| 17 | King Mosh's Tooth (286613) | 21.0 |  | 62.9 |  | 83.9 | 87.9 | 82.0 | 98.0 | 85.3 | 100.3 | 117.4 | top |  |
| 18 | Demon's Claw of the Champion (15240, suffix 990241) | 44.1 |  | 46.0 |  | 90.1 | 92.7 | 87.0 | 92.0 | 88.5 | 102.5 | 106.0 | top |  |
| 18 | Demon's Claw of the Channeler (15240, suffix 990630) | 69.1 |  | 46.0 |  | 115.1 | 113.4 | 114.0 | 107.6 | 116.5 | 113.3 | 103.6 | top |  |
| 19 | Warlord's Axe of the Channeler (15238, suffix 990622) | 62.2 |  | 46.1 |  | 108.4 | 106.7 | 107.4 | 101.8 | 110.1 | 106.9 | 98.2 | top |  |
| 19 | Warlord's Axe of the Sorcerer (15238, suffix 990629) | 61.4 |  | 46.1 |  | 107.6 | 108.4 | 104.4 | 100.0 | 105.0 | 105.6 | 100.1 | top |  |
| 20 | Glacial Blade (19099) | 16.3 | 5.2 | 56.7 |  | 78.2 | 81.9 | 76.7 | 91.2 | 79.6 | 93.1 | 108.7 | top |  |
| 21 | Axe of Rin'ji (13014) | 46.3 |  | 58.4 |  | 104.8 | 105.6 | 102.7 | 104.5 | 101.2 | 108.4 | 106.2 | top |  |
| 22 | Tooth of the Matriarch (280021) | 24.2 |  | 53.3 |  | 77.5 | 80.1 | 75.9 | 90.1 | 76.6 | 93.7 | 107.7 | top |  |
| 23 | Serathil (13015) | 31.2 |  | 75.9 |  | 107.1 | 106.5 | 105.9 | 101.1 | 100.4 | 104.1 | 100.7 | top |  |
| 24 | Demon Blade of the Channeler (15246, suffix 990622) | 62.2 |  | 42.7 |  | 104.9 | 103.2 | 104.0 | 98.3 | 106.6 | 103.5 | 94.7 | top |  |
| 24 | Demon Blade of the Sorcerer (15246, suffix 990629) | 61.4 |  | 42.7 |  | 104.1 | 105.0 | 101.0 | 96.6 | 101.6 | 102.1 | 96.6 | top |  |
| 25 | Bloodstrike Dagger of the Channeler (15247, suffix 990630) | 69.1 |  | 36.0 |  | 105.1 | 103.4 | 104.0 | 97.6 | 106.5 | 103.3 | 93.7 | top |  |
| 26 | Dire Nail of Agility (10828, suffix 173) | 27.8 |  | 44.6 |  | 72.4 | 78.0 | 69.1 | 84.7 | 72.9 | 88.9 | 105.8 | top |  |
| 27 | Ironfoe (11684) | 0.0 | 53.8 | 50.8 |  | 104.6 | 104.6 | 104.6 | 104.6 | 104.6 | 104.6 | 104.6 | top, guide |  |
| 29 | Fist of Stone (17733) | 37.9 |  | 65.2 |  | 103.1 | 100.0 | 102.1 | 97.1 | 102.6 | 100.3 | 89.1 | top, unvalued: unmodelled chance on hit |  |
| 51 | Fist of the Damned (10804) | 6.9 |  | 64.8 |  | 71.7 | 74.0 | 70.5 | 76.7 | 73.0 | 81.9 | 89.5 | unvalued: unmodelled chance on hit |  |
| 63 | Masterwork Stormhammer (12794) | 0.0 | 7.8 | 74.4 |  | 82.3 | 82.3 | 82.3 | 82.3 | 82.3 | 82.3 | 82.3 | guide |  |
| 70 | Hurd Smasher (13198) | 0.0 |  | 77.3 |  | 77.3 | 77.3 | 77.3 | 77.3 | 77.3 | 77.3 | 77.3 | unvalued: unmodelled chance on hit |  |
| 74 | Fist of Stone (17943) | 10.6 |  | 64.6 |  | 75.2 | 75.0 | 74.9 | 72.9 | 72.6 | 73.8 | 72.3 | unvalued: unmodelled chance on hit |  |
| 128 | Keris of Zul'Serak (12582) | 0.0 | 3.5 | 41.8 |  | 45.3 | 45.3 | 45.3 | 45.3 | 45.3 | 45.3 | 45.3 | guide |  |
| 132 | Demonfork (12621) | 0.0 |  | 44.0 |  | 44.0 | 44.0 | 44.0 | 44.0 | 44.0 | 44.0 | 44.0 | unvalued: unmodelled chance on hit |  |
| 144 | Julie's Dagger (6660) | 0.0 |  | 34.9 |  | 34.9 | 34.9 | 34.9 | 34.9 | 34.9 | 34.9 | 34.9 | unvalued: unmodelled chance on hit |  |
| 146 | Serenity (12781) | 0.0 |  | 32.7 |  | 32.7 | 32.7 | 32.7 | 32.7 | 32.7 | 32.7 | 32.7 | unvalued: unmodelled chance on hit |  |
| 151 | Enchanted Azsharite Felbane Dagger (10697) | 4.2 |  | 26.3 |  | 30.5 | 30.4 | 30.1 | 30.3 | 30.3 | 30.5 | 30.5 | unvalued: unmodelled use |  |

## offhand (71 of 2045 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Immovable Object (19321) | 663.3 |  |  |  | 663.3 | 647.4 | 651.8 | 529.4 | 522.9 | 659.7 | 560.3 | top, top shield, current |  |
| 2 | Draconian Deflector (12602) | 634.6 |  |  |  | 634.6 | 632.7 | 615.6 | 534.9 | 507.0 | 657.4 | 608.7 | top, top shield |  |
| 3 | Skullflame Shield (1168) | 619.7 | 7.4 |  |  | 627.0 | 616.2 | 610.9 | 494.3 | 486.4 | 594.9 | 507.1 | top, top shield, guide |  |
| 4 | Sacred Protector (16998) | 626.6 |  |  |  | 626.6 | 612.8 | 610.2 | 497.3 | 490.5 | 595.5 | 502.4 | top, top shield |  |
| 5 | Observer's Shield (18485) | 612.4 |  |  |  | 612.4 | 626.2 | 576.8 | 488.2 | 468.3 | 578.3 | 496.9 | top, top shield |  |
| 6 | Masterwork Shield of Blocking (10271, suffix 1678) | 561.5 |  |  |  | 561.5 | 537.7 | 518.1 | 391.8 | 379.0 | 590.8 | 624.3 | top, top shield |  |
| 6 | Masterwork Shield of the Defender (10271, suffix 990423) | 587.8 |  |  |  | 587.8 | 579.8 | 572.9 | 479.9 | 465.4 | 582.0 | 512.2 | top |  |
| 7 | Hyperion Shield of Blocking (10367, suffix 1677) | 561.5 |  |  |  | 561.5 | 537.7 | 518.1 | 391.8 | 379.0 | 590.8 | 624.3 | top, top shield |  |
| 7 | Hyperion Shield of the Defender (10367, suffix 990423) | 587.8 |  |  |  | 587.8 | 579.8 | 572.9 | 479.9 | 465.4 | 582.0 | 512.2 | top |  |
| 8 | Exalted Shield of Blocking (14982, suffix 1678) | 561.5 |  |  |  | 561.5 | 537.7 | 518.1 | 391.8 | 379.0 | 590.8 | 624.3 | top, top shield |  |
| 8 | Exalted Shield of the Defender (14982, suffix 990423) | 587.8 |  |  |  | 587.8 | 579.8 | 572.9 | 479.9 | 465.4 | 582.0 | 512.2 | top |  |
| 9 | Darrowshire Strongguard (14002) | 623.8 |  |  |  | 623.8 | 617.4 | 608.2 | 510.3 | 492.6 | 622.9 | 552.0 | top, top shield |  |
| 10 | Mercurial Guard of Blocking (10158, suffix 1677) | 553.7 |  |  |  | 553.7 | 530.1 | 510.4 | 385.5 | 372.9 | 582.8 | 617.4 | top, top shield |  |
| 11 | Antique Bulwark (281637) | 605.9 |  |  |  | 605.9 | 602.2 | 588.1 | 506.3 | 484.1 | 617.1 | 561.0 | top, top shield |  |
| 12 | Rattlecage Buckler (14528) | 615.7 |  |  |  | 615.7 | 604.4 | 597.6 | 486.3 | 481.1 | 585.4 | 497.1 | top, top shield |  |
| 13 | Bloodfur Bulwark (280063) | 599.7 |  |  |  | 599.7 | 579.9 | 572.8 | 450.6 | 442.3 | 615.0 | 581.9 | top, top shield |  |
| 14 | Draconian Aegis of the Legion (22336) | 612.2 |  |  |  | 612.2 | 599.5 | 599.1 | 486.7 | 478.0 | 584.1 | 496.9 | top, top shield |  |
| 15 | Barrier Shield (18499) | 582.8 |  |  |  | 582.8 | 563.1 | 557.8 | 437.2 | 427.1 | 610.3 | 583.7 | top, top shield |  |
| 16 | Burrow Barricade (274418) | 607.1 |  |  |  | 607.1 | 593.7 | 593.2 | 481.6 | 473.9 | 574.0 | 482.5 | top, top shield |  |
| 17 | Avalanchion's Stony Hide (18673) | 606.7 |  |  |  | 606.7 | 592.6 | 594.7 | 483.3 | 477.3 | 591.0 | 498.8 | top, top shield |  |
| 18 | Argent Defender (13243) | 605.4 |  |  |  | 605.4 | 592.1 | 592.1 | 480.1 | 471.5 | 575.8 | 486.2 | top, top shield |  |
| 19 | Husk of Nerub'enkan (13529) | 604.7 |  |  |  | 604.7 | 595.8 | 591.1 | 485.6 | 474.5 | 588.6 | 505.9 | top, top shield |  |
| 20 | Intricately Runed Shield (18696) | 601.0 |  |  |  | 601.0 | 586.8 | 591.0 | 479.9 | 473.2 | 600.4 | 512.9 | top, top shield |  |
| 21 | Raptorscale Bulwark (280014) | 596.2 |  |  |  | 596.2 | 587.7 | 578.3 | 487.5 | 470.0 | 594.9 | 531.9 | top, top shield |  |
| 22 | Milli's Shield (18535) | 594.0 |  |  |  | 594.0 | 581.3 | 580.9 | 471.0 | 461.6 | 563.6 | 477.8 | top |  |
| 23 | Dreadguard's Protector (18756) | 593.8 |  |  |  | 593.8 | 580.8 | 580.4 | 471.8 | 461.8 | 567.1 | 483.6 | top |  |
| 24 | Plague Defiled Buckler (276456) | 589.5 |  |  |  | 589.5 | 578.5 | 577.4 | 468.3 | 460.9 | 564.1 | 477.6 | top |  |
| 25 | Triumphant Shield of the Defender (15687, suffix 990423) | 587.8 |  |  |  | 587.8 | 579.8 | 572.9 | 479.9 | 465.4 | 582.0 | 512.2 | top |  |
| 25 | Triumphant Shield of the Monkey (15687, suffix 614) | 584.5 |  |  |  | 584.5 | 576.0 | 570.5 | 481.8 | 461.4 | 575.2 | 508.0 | top |  |
| 26 | Crest of Supremacy (10835) | 575.6 |  |  |  | 575.6 | 571.6 | 557.8 | 482.4 | 458.4 | 583.8 | 533.7 | top |  |
| 34 | Demon Guard of Blocking (10366, suffix 1675) | 539.4 |  |  |  | 539.4 | 519.0 | 504.2 | 387.6 | 375.7 | 555.6 | 564.4 | top, top shield |  |
| 39 | Heroic Guard of Blocking (15887, suffix 1676) | 532.0 |  |  |  | 532.0 | 511.7 | 497.0 | 381.8 | 370.0 | 549.1 | 559.0 | top |  |
| 45 | Engraved Wall of Blocking (10363, suffix 1674) | 516.7 |  |  |  | 516.7 | 496.7 | 481.9 | 369.5 | 358.0 | 533.3 | 545.4 | top |  |
| 46 | Glorious Shield of Blocking (14973, suffix 1674) | 516.7 |  |  |  | 516.7 | 496.7 | 481.9 | 369.5 | 358.0 | 533.3 | 545.4 | top |  |
| 48 | Emerald Shield of Blocking (10365, suffix 1674) | 509.1 |  |  |  | 509.1 | 489.4 | 474.4 | 363.5 | 352.1 | 525.6 | 538.7 | top |  |
| 50 | Ornate Shield of Blocking (10362, suffix 1674) | 501.4 |  |  |  | 501.4 | 481.8 | 466.7 | 357.3 | 346.0 | 517.5 | 531.8 | top |  |
| 51 | Templar Shield of Blocking (10364, suffix 1674) | 501.4 |  |  |  | 501.4 | 481.8 | 466.7 | 357.3 | 346.0 | 517.5 | 531.8 | top |  |
| 54 | Lofty Shield of Blocking (14930, suffix 1672) | 493.3 |  |  |  | 493.3 | 474.0 | 458.8 | 350.8 | 339.5 | 509.2 | 524.4 | top |  |
| 88 | High Councillor's Scepter of Shadow Protection (15941, suffix 990319) | 56.2 |  |  |  | 56.2 | 57.6 | 51.4 | 42.3 | 49.3 | 49.2 | 35.4 | top held |  |
| 88 | High Councillor's Scepter of Stamina (15941, suffix 333) | 55.5 |  |  |  | 55.5 | 54.0 | 53.5 | 45.7 | 49.3 | 50.0 | 35.4 | top held |  |
| 88 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 56.1 |  |  |  | 56.1 | 59.2 | 53.1 | 63.6 | 53.4 | 68.8 | 75.8 | top held |  |
| 89 | Master's Rod of Shadow Protection (15942, suffix 990319) | 56.2 |  |  |  | 56.2 | 57.6 | 51.4 | 42.3 | 49.3 | 49.2 | 35.4 | top held |  |
| 89 | Master's Rod of Stamina (15942, suffix 333) | 55.5 |  |  |  | 55.5 | 54.0 | 53.5 | 45.7 | 49.3 | 50.0 | 35.4 | top held |  |
| 89 | Master's Rod of the Monkey (15942, suffix 614) | 56.1 |  |  |  | 56.1 | 59.2 | 53.1 | 63.6 | 53.4 | 68.8 | 75.8 | top held |  |
| 90 | Eternal Rod of Shadow Protection (15989, suffix 990319) | 56.2 |  |  |  | 56.2 | 57.6 | 51.4 | 42.3 | 49.3 | 49.2 | 35.4 | top held |  |
| 90 | Eternal Rod of Stamina (15989, suffix 333) | 55.5 |  |  |  | 55.5 | 54.0 | 53.5 | 45.7 | 49.3 | 50.0 | 35.4 | top held |  |
| 90 | Eternal Rod of the Monkey (15989, suffix 614) | 56.1 |  |  |  | 56.1 | 59.2 | 53.1 | 63.6 | 53.4 | 68.8 | 75.8 | top held |  |
| 91 | Elegant Scepter of Agility (15940, suffix 267) | 24.5 |  |  |  | 24.5 | 30.1 | 22.3 | 44.0 | 26.6 | 46.9 | 70.2 | top held |  |
| 91 | Elegant Scepter of Stamina (15940, suffix 287) | 52.0 |  |  |  | 52.0 | 50.7 | 50.2 | 42.8 | 46.2 | 46.9 | 33.2 | top held |  |
| 91 | Elegant Scepter of the Monkey (15940, suffix 611) | 51.0 |  |  |  | 51.0 | 53.8 | 48.3 | 57.8 | 48.5 | 62.5 | 68.9 | top held |  |
| 92 | Bonecaster's Star of Agility (15986, suffix 267) | 24.5 |  |  |  | 24.5 | 30.1 | 22.3 | 44.0 | 26.6 | 46.9 | 70.2 | top held |  |
| 92 | Bonecaster's Star of Stamina (15986, suffix 287) | 52.0 |  |  |  | 52.0 | 50.7 | 50.2 | 42.8 | 46.2 | 46.9 | 33.2 | top held |  |
| 92 | Bonecaster's Star of the Monkey (15986, suffix 611) | 51.0 |  |  |  | 51.0 | 53.8 | 48.3 | 57.8 | 48.5 | 62.5 | 68.9 | top held |  |
| 93 | Astral Orb of Agility (15987, suffix 267) | 24.5 |  |  |  | 24.5 | 30.1 | 22.3 | 44.0 | 26.6 | 46.9 | 70.2 | top held |  |
| 93 | Astral Orb of Stamina (15987, suffix 287) | 52.0 |  |  |  | 52.0 | 50.7 | 50.2 | 42.8 | 46.2 | 46.9 | 33.2 | top held |  |
| 93 | Astral Orb of the Monkey (15987, suffix 611) | 51.0 |  |  |  | 51.0 | 53.8 | 48.3 | 57.8 | 48.5 | 62.5 | 68.9 | top held |  |
| 94 | Resplendent Orb of Agility (15988, suffix 267) | 24.5 |  |  |  | 24.5 | 30.1 | 22.3 | 44.0 | 26.6 | 46.9 | 70.2 | top held |  |
| 94 | Resplendent Orb of the Monkey (15988, suffix 611) | 51.0 |  |  |  | 51.0 | 53.8 | 48.3 | 57.8 | 48.5 | 62.5 | 68.9 | top held |  |
| 95 | Tome of the Darkspear Prophecy (272087) | 69.4 |  |  |  | 69.4 | 68.0 | 65.5 | 57.5 | 62.4 | 63.5 | 48.1 | top held |  |
| 96 | Tome of Knowledge (13385) | 50.7 |  |  |  | 50.7 | 52.8 | 46.2 | 54.8 | 48.1 | 60.2 | 65.7 | top held |  |
| 98 | Councillor's Scepter of Agility (15939, suffix 212) | 22.8 |  |  |  | 22.8 | 28.0 | 20.8 | 41.0 | 24.8 | 43.8 | 65.5 | top held |  |
| 100 | Arachnidian Branch of Agility (15985, suffix 212) | 22.8 |  |  |  | 22.8 | 28.0 | 20.8 | 41.0 | 24.8 | 43.8 | 65.5 | top held |  |
| 101 | Skull of Burning Shadows (13524) | 35.7 |  |  |  | 35.7 | 64.6 | 13.3 | 28.2 | 20.5 | 27.1 | 27.1 | top held |  |
| 102 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 45.9 |  |  |  | 45.9 | 48.4 | 43.5 | 52.1 | 43.7 | 56.3 | 62.0 | top held |  |
| 104 | Brightly Glowing Stone (18523) | 56.4 |  |  |  | 56.4 | 55.4 | 54.6 | 47.3 | 51.1 | 51.6 | 38.8 | top held |  |
| 105 | Tome of the Darkspear Prophecy (272088) | 56.3 |  |  |  | 56.3 | 55.1 | 53.0 | 46.5 | 50.5 | 51.4 | 38.7 | top held |  |
| 110 | Faintly Glowing Orb (279912) | 52.1 |  |  |  | 52.1 | 47.9 | 50.9 | 44.7 | 53.2 | 49.2 | 35.5 | top held |  |
| 111 | Lei of the Lifegiver (19312) | 49.4 |  |  |  | 49.4 | 42.0 | 45.6 | 42.1 | 53.0 | 49.1 | 34.7 | top held |  |
| 120 | Furbolg Medicine Pouch (16768) | 34.7 |  |  |  | 34.7 | 33.8 | 33.5 | 28.5 | 30.8 | 31.2 | 22.1 | unvalued: unmodelled use |  |
| 147 | Testament of Hope (13315) | 4.4 |  |  |  | 4.4 | 2.6 | 4.7 | 4.9 | 8.3 | 5.5 | 4.3 | unvalued: unmodelled use |  |
| 154 | Lapidis Tankard of Tidesippe (4696) | -21.5 |  |  |  | -21.5 | -33.7 | -19.6 | -39.5 | -11.8 | -40.9 | -67.7 | unvalued: unmodelled use |  |

## ranged (6 of 6 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 12.3 |  |  | 12.3 | 12.3 | 12.3 | 12.3 | 12.3 | 12.3 | 12.3 | top, current |  |
| 2 | Totem of the Maelstrom (272432) | 0.0 | 5.9 |  |  | 5.9 | 5.9 | 5.9 | 5.9 | 5.9 | 5.9 | 5.9 | top |  |
| 3 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

