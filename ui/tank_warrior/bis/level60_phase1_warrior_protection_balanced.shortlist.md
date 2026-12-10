# Shortlist: warrior_protection_balanced

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `ff7150bdb295ad54b062`, in 4m55s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 328.0 (below 440 Defense), miss+dodge+parry+block 48.0% (below uncrushable).

Final set: hit 8.2% (above 8% hit), Defense 332.0 (below 440 Defense), miss+dodge+parry+block 48.1% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 87.8785, Crit 27.5758, Parry 7.8906, Dodge 6.3569, Hit 5.2584, Block 4.4756
- below 8% hit: Expertise 86.6862, Hit 53.7674, Crit 29.2636, Parry 13.0210, Dodge 12.1459, Block 8.9736
- above 8% hit: Expertise 89.0018, Crit 28.6872, Parry 7.1142, Dodge 5.6744, Hit 4.1825, Block 3.6262
- below 440 Defense: Expertise 89.7852, Crit 28.6124, Parry 9.9466, Dodge 6.8212, Hit 5.6762, BlockValue 2.6599
- above 440 Defense: Expertise 85.1058, Crit 29.0379, Parry 17.2073, Dodge 14.4697, Hit 5.3470, Block 4.2964
- below uncrushable: Expertise 97.1688, Crit 32.4561, Parry 17.1531, Dodge 14.7771, Hit 7.6491, Block 6.1899
- above uncrushable: Expertise 98.2883, Crit 32.0116, Parry 11.2988, Dodge 8.7546, Hit 6.9184, BlockValue 3.3241

## head (38 of 2020 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Helm of the Unbreakable (278315) | 306.0 |  |  |  | 306.0 | 315.5 | 310.9 | 300.9 | 301.7 | 329.2 | 325.7 | top | yes |
| 2 | Greathelm of Glory (280910) | 283.3 |  |  | 2.1 | 285.4 | 298.3 | 290.1 | 280.2 | 285.0 | 309.7 | 303.0 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 3 | Lionheart Helm (12640) | 172.3 |  |  |  | 172.3 | 275.9 | 174.6 | 167.9 | 167.6 | 186.8 | 186.8 | top, current |  |
| 4 | Roostkeeper's Visage (278273) | 218.0 |  |  |  | 218.0 | 225.7 | 220.7 | 217.8 | 223.4 | 238.7 | 230.9 | top |  |
| 5 | Helm of the Executioner (22411) | 151.7 |  |  |  | 151.7 | 227.7 | 153.2 | 144.0 | 145.1 | 154.2 | 155.0 | top, guide |  |
| 6 | Greathelm of the Colossus (278258) | 174.9 |  |  |  | 174.9 | 227.5 | 177.0 | 164.6 | 163.4 | 177.4 | 180.1 | top |  |
| 7 | Helm of Wrath (16963) | 209.9 |  |  |  | 209.9 | 225.0 | 213.9 | 200.5 | 211.5 | 222.5 | 214.8 | top, unvalued: Battlegear of Wrath: 3 piece bonus not modelled |  |
| 8 | Helm of Glory (280904) | 205.4 |  |  | 7.7 | 213.1 | 217.2 | 217.7 | 205.4 | 207.1 | 217.5 | 219.3 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 9 | Crown of Heroism (226860) | 197.8 |  |  | 13.2 | 210.9 | 215.7 | 215.6 | 203.1 | 205.6 | 214.6 | 216.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Crown of the Blackmaw (278960) | 200.7 |  |  |  | 200.7 | 210.8 | 204.5 | 194.8 | 203.9 | 213.9 | 209.9 | top |  |
| 11 | Stalwart Helm (250599) | 111.0 |  |  |  | 111.0 | 211.3 | 111.1 | 104.5 | 103.4 | 115.6 | 116.4 | top |  |
| 12 | Faceguard of Heroism (226869) | 180.4 |  |  | 13.2 | 193.5 | 205.4 | 196.8 | 186.1 | 195.0 | 204.0 | 197.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 13 | Mask of Festering Madness (278237) | 124.4 |  |  |  | 124.4 | 197.4 | 123.9 | 122.3 | 147.0 | 139.6 | 139.1 | top |  |
| 14 | Helm of the Empty Vessel (278432) | 187.8 |  |  |  | 187.8 | 196.9 | 190.9 | 179.2 | 190.9 | 192.9 | 195.1 | top |  |
| 15 | Mask of the Unforgiven (13404) | 84.3 |  |  |  | 84.3 | 190.0 | 84.0 | 84.7 | 90.0 | 101.2 | 94.1 | top, guide |  |
| 16 | Helm of Valor (16731) | 169.2 |  |  | 12.8 | 182.0 | 189.7 | 185.1 | 173.9 | 183.6 | 185.3 | 187.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Moon Guard Warhelm (278524) | 180.2 |  |  |  | 180.2 | 183.0 | 184.2 | 176.3 | 178.6 | 186.9 | 187.4 | top |  |
| 18 | Outlaw's Collar (279253) | 166.0 |  |  |  | 166.0 | 180.5 | 169.1 | 164.3 | 185.7 | 182.4 | 182.0 | top, guide |  |
| 19 | Defias Enforcer's Mask (287019) | 173.9 |  |  |  | 173.9 | 172.4 | 176.5 | 173.1 | 170.2 | 182.6 | 184.0 | top, guide: set not in the sim |  |
| 20 | Mask of the Dreadmother (278936) | 154.0 |  |  |  | 154.0 | 169.9 | 154.9 | 152.6 | 173.9 | 173.4 | 164.7 | top |  |
| 21 | Helm of Narv (2245) | 160.0 |  |  |  | 160.0 | 170.7 | 162.2 | 154.7 | 172.9 | 167.6 | 168.4 | top |  |
| 22 | Crown of the Crescent Hunt (278302) | 144.2 |  |  |  | 144.2 | 163.2 | 145.4 | 139.5 | 168.7 | 159.0 | 160.1 | top |  |
| 23 | Warbear Helm (252485) | 156.2 |  |  |  | 156.2 | 162.6 | 157.9 | 152.8 | 167.4 | 162.1 | 162.5 | top |  |
| 24 | Dinofrill Casque (280019) | 145.7 |  |  |  | 145.7 | 158.7 | 148.6 | 141.9 | 159.0 | 157.8 | 158.3 | top |  |
| 25 | Crown of Tyranny (13359) | 154.3 |  |  |  | 154.3 | 156.8 | 157.8 | 150.0 | 152.6 | 158.2 | 158.8 | top |  |
| 26 | Enchanted Thorium Helm (12620) | 146.2 |  |  |  | 146.2 | 158.5 | 149.0 | 139.6 | 147.9 | 156.9 | 150.5 | guide |  |
| 27 | Lightforge Helm (16727) | 148.3 |  |  | 2.4 | 150.8 | 157.6 | 153.5 | 143.0 | 150.3 | 153.3 | 155.2 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Imperial Plate Helm (12427) | 129.5 |  |  | 14.2 | 143.7 | 146.0 | 146.3 | 136.9 | 137.9 | 143.1 | 144.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 43 | Beaststalker's Cap (16677) | 115.4 |  |  | 11.3 | 126.8 | 139.4 | 128.2 | 122.3 | 141.2 | 135.6 | 136.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Shadowcraft Cap (16707) | 111.8 |  |  | 11.3 | 123.1 | 133.7 | 124.0 | 120.7 | 139.5 | 132.3 | 132.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Savage Gladiator Helm (11729) | 128.1 |  |  |  | 128.1 | 135.8 | 130.0 | 123.4 | 135.8 | 133.0 | 133.8 | unvalued: set not in the sim |  |
| 124 | Coif of Elements (16667) | 79.7 |  |  | 2.4 | 82.2 | 84.0 | 84.0 | 77.6 | 78.5 | 81.5 | 82.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Wildheart Cowl (16720) | 51.9 |  |  | 12.6 | 64.5 | 65.1 | 65.6 | 62.2 | 62.9 | 64.2 | 64.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Dreadmist Mask (16698) | 42.1 |  |  | 2.4 | 44.5 | 45.0 | 45.6 | 42.8 | 44.1 | 43.9 | 44.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Devout Crown (16693) | 36.5 |  |  | 2.4 | 38.9 | 39.5 | 39.8 | 37.3 | 38.4 | 38.3 | 38.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 193 | Magister's Crown (16686) | 31.1 |  |  | 2.4 | 33.5 | 34.1 | 34.3 | 32.1 | 32.9 | 33.1 | 33.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 223 | Twilight Cultist Cowl (20408) | 7.2 |  |  |  | 7.2 | 7.7 | 7.4 | 6.3 | 6.3 | 7.1 | 7.4 | unvalued: set not in the sim |  |
| 226 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (33 of 529 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Great Bear's Mark (278323) | 150.7 |  |  |  | 150.7 | 153.0 | 152.3 | 152.7 | 152.8 | 166.3 | 162.7 | top |  |
| 2 | Gorget of Remorse (278475) | 111.1 |  |  |  | 111.1 | 133.1 | 111.8 | 111.6 | 110.0 | 116.9 | 117.1 | top | yes |
| 3 | Onyxia Tooth Pendant (18404) | 70.6 |  |  |  | 70.6 | 124.3 | 71.0 | 69.6 | 75.7 | 81.4 | 80.7 | top |  |
| 4 | Skywarden Pendant (278298) | 52.1 |  |  |  | 52.1 | 107.1 | 51.1 | 52.3 | 64.0 | 60.5 | 59.7 | top |  |
| 5 | Amulet of the Darkmoon (19491) | 82.4 |  |  |  | 82.4 | 90.7 | 82.3 | 82.4 | 99.4 | 91.7 | 91.7 | top, guide |  |
| 6 | Horn of Ve'han (275736) | 31.1 |  |  |  | 31.1 | 99.0 | 29.9 | 31.9 | 36.0 | 40.3 | 34.7 | top, current |  |
| 7 | Beads of Ogre Might (22150) | 44.2 |  |  |  | 44.2 | 91.5 | 43.4 | 44.2 | 44.5 | 46.5 | 45.7 | top, guide |  |
| 8 | Star of Mystaria (12103) | 21.3 |  |  |  | 21.3 | 84.4 | 20.3 | 21.5 | 21.7 | 24.2 | 23.2 | top |  |
| 9 | Eskhandar's Collar (18205) | 63.0 |  |  | 8.7 | 71.6 | 79.1 | 72.7 | 72.3 | 81.7 | 84.3 | 77.7 | top |  |
| 10 | Riptide Pendant (278933) | 78.9 |  |  |  | 78.9 | 79.2 | 80.5 | 79.4 | 80.5 | 83.7 | 83.3 | top |  |
| 11 | Everstaring Abomination Eye (284097) | 32.2 |  |  |  | 32.2 | 80.8 | 31.8 | 31.9 | 32.7 | 34.1 | 33.2 | top |  |
| 12 | Oath of Elune (278538) | 66.0 |  |  |  | 66.0 | 75.8 | 65.9 | 66.4 | 79.1 | 80.5 | 69.7 | top |  |
| 13 | Pendant of Celerity (22340) | 25.3 |  |  |  | 25.3 | 78.8 | 23.9 | 26.0 | 34.3 | 32.7 | 32.0 | top, guide |  |
| 14 | Artifact Seeker's Pendant (277202) | 66.2 |  |  |  | 66.2 | 69.3 | 66.7 | 65.7 | 73.7 | 69.9 | 69.8 | top |  |
| 15 | Nacreous Shell Necklace (22403) | 21.6 |  |  |  | 21.6 | 70.1 | 20.9 | 21.7 | 22.0 | 23.8 | 23.0 | top |  |
| 16 | Sentimental Locket (276740) | 21.7 |  |  |  | 21.7 | 69.5 | 20.6 | 22.2 | 21.7 | 24.3 | 23.6 | top |  |
| 17 | Seed of Unreason (278271) | 64.1 |  |  |  | 64.1 | 64.0 | 65.3 | 65.2 | 65.6 | 69.3 | 68.9 | top |  |
| 18 | Scout's Medallion (19534) | 50.9 |  |  |  | 50.9 | 58.3 | 50.8 | 50.7 | 64.5 | 57.9 | 57.8 | top |  |
| 19 | Shockseed Amulet (278546) | 57.4 |  |  |  | 57.4 | 59.2 | 59.4 | 56.2 | 57.5 | 61.6 | 61.3 | top |  |
| 20 | Woven Ivy Necklace (19159) | 52.9 |  |  |  | 52.9 | 56.7 | 53.1 | 52.6 | 61.1 | 57.2 | 57.1 | top |  |
| 21 | Conqueror's Medallion (12059) | 56.4 |  |  |  | 56.4 | 57.8 | 56.7 | 55.9 | 61.0 | 58.7 | 58.6 | top |  |
| 22 | Mark of Fordring (15411) | 54.0 |  |  |  | 54.0 | 54.4 | 55.1 | 55.1 | 55.5 | 59.1 | 58.7 | top, guide |  |
| 23 | Prismatic Pendant of the Beast (12048, suffix 990309) | 50.7 |  |  |  | 50.7 | 53.6 | 51.0 | 50.2 | 57.2 | 53.8 | 53.7 | top |  |
| 24 | Emberfury Talisman (12929) | 50.4 |  |  |  | 50.4 | 52.0 | 52.1 | 49.4 | 50.1 | 55.2 | 55.1 | top |  |
| 25 | Evil Eye Pendant (18381) | 35.0 |  |  |  | 35.0 | 49.1 | 34.2 | 36.7 | 54.6 | 51.7 | 45.2 | top |  |
| 26 | Whisperchain Amulet (278453) | 49.8 |  |  |  | 49.8 | 51.4 | 51.4 | 50.2 | 51.6 | 54.2 | 53.7 | top |  |
| 27 | Vermilion Necklace of the Tiger (12027, suffix 696) | 43.6 |  |  |  | 43.6 | 47.4 | 43.3 | 43.9 | 52.3 | 48.8 | 48.9 | top |  |
| 28 | Granite Necklace of the Tiger (12036, suffix 696) | 43.6 |  |  |  | 43.6 | 47.4 | 43.3 | 43.9 | 52.3 | 48.8 | 48.9 | top |  |
| 29 | Jungle Necklace of the Beast (12046, suffix 990420) | 46.6 |  |  |  | 46.6 | 49.1 | 46.9 | 46.2 | 52.2 | 49.3 | 49.2 | top |  |
| 30 | Abyssal War Beads (20695) | 51.4 |  |  |  | 51.4 | 50.5 | 52.2 | 50.6 | 51.9 | 51.0 | 50.9 | top |  |
| 31 | Will of the Martyr (17044) | 51.2 |  |  |  | 51.2 | 49.7 | 51.7 | 50.7 | 51.6 | 51.1 | 51.0 | top, guide |  |
| 51 | Medallion of Grand Marshal Morris (13091) | 21.5 |  |  |  | 21.5 | 31.1 | 21.3 | 22.9 | 30.8 | 34.4 | 25.1 | guide |  |
| 72 | Lei of Lilies (1315) | 20.7 |  |  |  | 20.7 | 20.8 | 21.2 | 20.2 | 21.1 | 20.3 | 20.2 | unvalued: unmodelled use |  |

## shoulder (41 of 1774 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shoulders of Glory (280903) | 254.6 |  |  | 7.7 | 262.3 | 270.1 | 266.1 | 256.4 | 263.3 | 276.8 | 280.0 | top, guide: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Pauldrons of Glory (280909) | 237.1 |  |  | 2.1 | 239.2 | 249.3 | 243.2 | 234.1 | 237.0 | 258.0 | 253.7 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 3 | Shoulders of Glory (273946) | 234.8 |  |  |  | 234.8 | 242.0 | 238.4 | 229.3 | 235.7 | 248.0 | 250.9 | top |  |
| 4 | Thundercrest Pauldrons (278297) | 182.8 |  |  |  | 182.8 | 245.4 | 183.9 | 176.7 | 190.8 | 198.9 | 193.8 | top |  |
| 5 | Pauldrons of Glory (273950) | 216.5 |  |  |  | 216.5 | 225.5 | 220.2 | 211.7 | 214.1 | 233.1 | 229.5 | top |  |
| 6 | Defiler's Plate Spaulders (20212) | 180.9 |  |  | 11.0 | 191.9 | 203.4 | 194.4 | 184.1 | 199.9 | 199.5 | 201.5 | top, current |  |
| 7 | Drake Root Pauldrons (278394) | 172.8 |  |  |  | 172.8 | 187.5 | 174.6 | 166.9 | 186.4 | 187.1 | 184.5 | top |  |
| 8 | Defiler's Lamellar Spaulders (20184) | 170.5 |  |  |  | 170.5 | 182.0 | 172.8 | 163.0 | 178.4 | 178.3 | 180.4 | top |  |
| 9 | Darkspear Spaulders (272108) | 174.7 |  |  |  | 174.7 | 180.3 | 179.3 | 167.1 | 169.5 | 178.3 | 179.8 | top |  |
| 10 | Spaulders of Containment (287022) | 169.0 |  |  |  | 169.0 | 168.9 | 171.8 | 167.1 | 163.5 | 177.8 | 179.7 | top, guide |  |
| 11 | Pauldrons of Heroism (226867) | 146.8 |  |  | 13.2 | 160.0 | 173.1 | 162.2 | 153.6 | 167.0 | 170.7 | 167.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 12 | Lightforge Spaulders (16729) | 120.6 |  |  | 2.4 | 123.0 | 172.5 | 124.4 | 116.5 | 121.5 | 126.8 | 127.9 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Spaulders of Heroism (226858) | 149.4 |  |  | 13.2 | 162.6 | 171.9 | 165.1 | 155.3 | 166.9 | 167.7 | 169.5 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 14 | Spaulders of the King's Hunt (278410) | 106.2 |  |  |  | 106.2 | 164.6 | 106.7 | 101.9 | 115.1 | 114.5 | 114.8 | top |  |
| 15 | Darkspear Epaulets (272106) | 142.2 |  |  |  | 142.2 | 160.1 | 144.2 | 139.2 | 163.8 | 159.7 | 160.3 | top |  |
| 16 | Spaulders of Lost Paths (278421) | 97.8 |  |  |  | 97.8 | 162.4 | 96.9 | 96.4 | 120.7 | 116.8 | 110.4 | top |  |
| 17 | Spaulders of Valor (16733) | 135.5 |  |  | 12.8 | 148.3 | 159.7 | 150.4 | 142.2 | 154.0 | 157.2 | 155.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Defiler's Leather Shoulders (20194) | 131.2 |  |  | 11.0 | 142.2 | 152.0 | 143.5 | 138.4 | 155.3 | 150.5 | 151.3 | top |  |
| 19 | Twin Fang Mantle (278660) | 122.5 |  |  |  | 122.5 | 153.4 | 123.0 | 120.3 | 133.4 | 130.3 | 130.4 | top |  |
| 20 | Pauldrons of the Hollow God (278431) | 77.0 |  |  |  | 77.0 | 152.5 | 77.3 | 72.7 | 73.4 | 79.7 | 79.7 | top |  |
| 21 | Darkspear Mantle (272107) | 142.8 |  |  |  | 142.8 | 149.5 | 147.2 | 135.2 | 137.6 | 146.2 | 147.6 | top |  |
| 23 | Darkspear Pauldrons (272105) | 123.5 |  |  |  | 123.5 | 139.9 | 124.9 | 122.7 | 147.3 | 141.2 | 141.2 | top |  |
| 24 | Pauldrons of Zin-Azshari (278526) | 143.0 |  |  |  | 143.0 | 145.6 | 145.8 | 135.2 | 135.7 | 142.6 | 144.7 | top |  |
| 25 | Savage Gladiator Shoulders (277117) | 93.2 |  |  |  | 93.2 | 142.9 | 93.9 | 89.5 | 90.3 | 95.0 | 95.2 | guide: set not in the sim |  |
| 26 | Ebonsteel Spaulders (12557) | 133.0 |  |  |  | 133.0 | 141.7 | 135.6 | 125.2 | 134.0 | 136.5 | 138.6 | top, guide |  |
| 27 | Truestrike Shoulders (12927) | 67.7 |  |  |  | 67.7 | 140.5 | 67.1 | 66.1 | 66.4 | 71.0 | 70.3 | guide |  |
| 28 | Defiler's Chain Pauldrons (20158) | 113.0 |  |  | 11.0 | 124.0 | 136.8 | 125.4 | 119.5 | 138.1 | 132.9 | 133.9 | top |  |
| 29 | Defiler's Mail Pauldrons (20203) | 118.8 |  |  | 11.0 | 129.8 | 136.4 | 131.5 | 125.0 | 134.9 | 134.0 | 135.1 | top |  |
| 30 | Defiler's Lizardhide Shoulders (20175) | 119.2 |  |  | 5.9 | 125.1 | 131.9 | 126.5 | 121.1 | 132.8 | 130.4 | 131.2 | top |  |
| 48 | Shadowcraft Spaulders (16708) | 78.3 |  |  | 11.3 | 89.7 | 111.4 | 89.7 | 88.2 | 107.8 | 100.6 | 100.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Imperial Plate Shoulders (12428) | 94.3 |  |  | 14.2 | 108.5 | 110.7 | 110.5 | 103.0 | 103.6 | 108.0 | 109.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 54 | Sentinel's Pauldrons (250577) | 95.5 |  |  |  | 95.5 | 107.6 | 97.0 | 91.6 | 99.7 | 108.0 | 100.1 | guide |  |
| 56 | Beaststalker's Mantle (16679) | 87.6 |  |  | 11.3 | 99.0 | 106.9 | 100.4 | 94.8 | 105.7 | 103.5 | 104.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Stormshroud Shoulders (15058) | 73.2 |  |  | 4.1 | 77.3 | 86.0 | 78.8 | 76.5 | 85.6 | 90.0 | 83.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 99 | Defias Enforcer's Shoulderpads (276741) | 82.3 |  |  |  | 82.3 | 82.8 | 83.9 | 80.6 | 81.9 | 84.3 | 84.4 | unvalued: set not in the sim |  |
| 114 | Pauldrons of Elements (16669) | 73.0 |  |  | 2.4 | 75.4 | 77.4 | 77.3 | 70.2 | 71.0 | 74.6 | 75.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Wildheart Spaulders (16718) | 34.6 |  |  | 12.6 | 47.2 | 48.3 | 48.1 | 45.0 | 45.8 | 46.7 | 47.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Dreadmist Mantle (16701) | 38.6 |  |  | 2.4 | 41.0 | 41.5 | 42.0 | 39.4 | 40.6 | 40.4 | 40.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Magister's Mantle (16689) | 21.4 |  |  | 2.4 | 23.8 | 24.3 | 24.4 | 22.7 | 23.2 | 23.5 | 23.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 202 | Devout Mantle (16695) | 16.4 |  |  | 2.4 | 18.8 | 19.4 | 19.3 | 17.8 | 18.1 | 18.6 | 18.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 222 | Twilight Cultist Mantle (20406) | 6.6 |  |  |  | 6.6 | 7.1 | 6.8 | 5.8 | 5.8 | 6.5 | 6.8 | unvalued: set not in the sim |  |

## back (28 of 1113 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 153.1 |  |  |  | 153.1 | 158.0 | 154.7 | 154.8 | 156.3 | 171.2 | 166.0 | top |  |
| 2 | Cloak of the Unerring (278412) | 85.1 |  |  |  | 85.1 | 136.0 | 84.6 | 84.5 | 91.0 | 90.9 | 90.3 | top | yes |
| 3 | Eskhandar's Pelt (18204) | 69.6 |  |  | 8.7 | 78.3 | 129.0 | 79.2 | 78.2 | 79.7 | 84.9 | 83.8 | top |  |
| 4 | Omenfur Pelt (278962) | 77.6 |  |  |  | 77.6 | 111.3 | 77.5 | 76.8 | 93.5 | 87.1 | 86.7 | top |  |
| 5 | Howler's Furs (272414) | 55.5 |  |  |  | 55.5 | 103.1 | 55.0 | 54.9 | 55.3 | 57.8 | 57.2 | top, current |  |
| 6 | Stalwart Cloak (272415) | 48.6 |  |  |  | 48.6 | 98.3 | 48.7 | 46.6 | 47.5 | 50.3 | 50.0 | top, guide |  |
| 7 | Astral Veil (278539) | 36.0 |  |  |  | 36.0 | 89.6 | 35.5 | 35.2 | 35.7 | 38.2 | 37.4 | top |  |
| 8 | Drape of the Black Thorn (278215) | 84.8 |  |  |  | 84.8 | 86.3 | 87.0 | 84.2 | 86.2 | 89.0 | 88.6 | top |  |
| 9 | Shroud of Bygone Thrones (278514) | 78.5 |  |  |  | 78.5 | 83.2 | 78.9 | 77.5 | 87.9 | 83.8 | 83.9 | top |  |
| 10 | Shifting Cloak (18511) | 62.5 |  |  |  | 62.5 | 77.2 | 61.9 | 62.4 | 85.3 | 79.1 | 73.1 | top, guide |  |
| 11 | Decayer's Drape (278270) | 34.2 |  |  |  | 34.2 | 83.4 | 34.4 | 30.2 | 29.7 | 35.9 | 36.0 | top |  |
| 12 | Phantom Commander Cloak (278259) | 60.0 |  |  |  | 60.0 | 70.8 | 59.5 | 60.0 | 78.9 | 71.0 | 71.2 | top |  |
| 13 | Stoneskin Gargoyle Cape (13397) | 72.2 |  |  |  | 72.2 | 76.3 | 73.0 | 70.5 | 78.5 | 75.8 | 76.0 | top, guide |  |
| 14 | Deathguard's Cloak (20068) | 73.1 |  |  |  | 73.1 | 74.3 | 73.7 | 72.0 | 77.2 | 75.4 | 75.5 | top |  |
| 15 | Predator's Shroud (287044) | 63.2 |  |  |  | 63.2 | 67.5 | 63.7 | 62.1 | 71.0 | 67.1 | 67.2 | top |  |
| 16 | Regent's Veil (278550) | 66.4 |  |  |  | 66.4 | 70.0 | 67.4 | 65.4 | 69.9 | 71.0 | 67.4 | top |  |
| 17 | Fel Cape (279269) | 66.4 |  |  |  | 66.4 | 68.6 | 68.5 | 65.9 | 67.8 | 70.6 | 70.2 | top, guide |  |
| 18 | Shadow Prowler's Cloak (22269) | 55.9 |  |  |  | 55.9 | 64.2 | 56.0 | 55.3 | 69.8 | 63.5 | 63.5 | top, guide |  |
| 19 | Cape of the Black Baron (13340) | 55.6 |  |  |  | 55.6 | 62.4 | 55.3 | 55.4 | 68.3 | 63.2 | 63.3 | top |  |
| 20 | Chromatic Cloak (18509) | 62.3 |  |  |  | 62.3 | 64.5 | 64.4 | 59.5 | 60.0 | 67.2 | 67.6 | top |  |
| 21 | Pale Moon Cloak (18734) | 52.6 |  |  |  | 52.6 | 66.6 | 53.1 | 51.5 | 52.3 | 53.1 | 53.0 | top |  |
| 22 | Cloak of the Tidemistress (276737) | 40.6 |  |  |  | 40.6 | 65.8 | 41.1 | 38.8 | 39.8 | 41.2 | 41.1 | top, guide |  |
| 23 | Phantasmal Cloak (18689) | 64.0 |  |  |  | 64.0 | 63.8 | 65.0 | 61.9 | 62.7 | 63.8 | 64.2 | top |  |
| 24 | Cloak of Flames (3475) | 16.0 |  |  |  | 16.0 | 64.9 | 15.2 | 14.1 | 13.3 | 18.6 | 18.4 | top |  |
| 26 | Shroud of Domination (22337) | 61.7 |  |  |  | 61.7 | 60.3 | 62.2 | 60.7 | 61.1 | 61.8 | 62.0 | top |  |
| 27 | The Emperor's New Cape (11930) | 54.1 |  |  |  | 54.1 | 58.5 | 54.8 | 52.9 | 61.2 | 57.4 | 57.4 | top |  |
| 28 | Horseman's Unyielding Shroud (284100) | 59.4 |  |  |  | 59.4 | 58.5 | 60.2 | 58.1 | 59.3 | 59.1 | 59.1 | top, unvalued: set not in the sim |  |
| 59 | Redoubt Cloak (18495) | 41.1 |  |  |  | 41.1 | 48.3 | 41.6 | 40.9 | 47.3 | 49.7 | 43.3 | guide |  |

## chest (42 of 2470 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Glory (280902) | 324.1 |  |  | 7.7 | 331.8 | 417.0 | 335.8 | 324.9 | 318.3 | 349.8 | 353.1 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Breastplate of Heroism (226862) | 212.5 |  |  | 13.2 | 225.7 | 284.7 | 228.1 | 216.2 | 228.7 | 233.4 | 235.2 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Chestguard of Glory (280908) | 214.5 |  |  | 2.1 | 216.6 | 281.9 | 219.2 | 207.7 | 222.1 | 233.0 | 226.6 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 4 | Dynastic Breastplate (279486) | 237.8 |  |  |  | 237.8 | 244.5 | 243.6 | 228.3 | 230.6 | 244.0 | 246.1 | top |  |
| 5 | Chestguard of Heroism (226872) | 210.7 |  |  | 13.2 | 223.9 | 242.8 | 227.1 | 215.3 | 234.2 | 240.4 | 234.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Breastplate of the Chromatic Flight (12895) | 224.9 |  |  |  | 224.9 | 242.4 | 228.3 | 213.4 | 231.8 | 239.4 | 237.0 | top, guide |  |
| 7 | Convergence Plate (278500) | 229.2 |  |  |  | 229.2 | 240.1 | 233.2 | 217.3 | 228.9 | 234.2 | 237.4 | top |  |
| 8 | Warplate of Burden (278452) | 222.3 |  |  |  | 222.3 | 237.3 | 225.6 | 214.4 | 231.1 | 237.3 | 239.8 | top |  |
| 9 | Breastplate of Bloodthirst (12757) | 166.6 |  |  |  | 166.6 | 229.3 | 166.2 | 164.2 | 190.2 | 182.9 | 182.7 | top |  |
| 10 | Ironoak Breastplate (278207) | 204.4 |  |  |  | 204.4 | 222.5 | 208.9 | 192.3 | 202.6 | 216.9 | 210.2 | top |  |
| 11 | Scarletfang Vest (278935) | 104.9 |  |  |  | 104.9 | 220.2 | 103.0 | 101.2 | 128.1 | 125.6 | 125.5 | top |  |
| 12 | Onyxia Scale Breastplate (15141) | 192.9 |  |  |  | 192.9 | 205.4 | 196.5 | 184.4 | 197.9 | 204.9 | 207.0 | top |  |
| 13 | Wildfang Chainmail (278544) | 140.3 |  |  |  | 140.3 | 204.0 | 141.0 | 134.7 | 155.8 | 152.9 | 153.5 | top |  |
| 14 | Furbolg Rib Protector (280084) | 117.6 |  |  |  | 117.6 | 203.4 | 117.4 | 113.5 | 131.4 | 130.2 | 130.3 | top |  |
| 15 | Vest of the Lightless Sky (278509) | 187.9 |  |  |  | 187.9 | 197.8 | 190.3 | 185.7 | 203.1 | 201.3 | 201.5 | top |  |
| 16 | Breastplate of Valor (16730) | 179.9 |  |  | 12.8 | 192.7 | 202.1 | 196.1 | 183.1 | 193.3 | 196.5 | 198.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Burnished Pridescales (280073) | 148.6 |  |  |  | 148.6 | 201.2 | 150.7 | 139.8 | 140.4 | 150.2 | 151.8 | top, guide |  |
| 18 | Savage Gladiator Chain (11726) | 186.4 |  |  |  | 186.4 | 197.6 | 189.9 | 182.6 | 196.4 | 200.1 | 200.7 | top, guide: set not in the sim |  |
| 19 | Tunic of the Restless (278449) | 133.5 |  |  |  | 133.5 | 198.7 | 133.3 | 131.0 | 158.3 | 149.8 | 149.5 | top |  |
| 20 | Dawn Armor (252483) | 128.4 |  |  |  | 128.4 | 198.6 | 128.0 | 128.5 | 160.2 | 153.9 | 153.4 | top, guide |  |
| 21 | Cuirass of the Broken Oath (278275) | 176.9 |  |  |  | 176.9 | 195.3 | 179.9 | 171.9 | 196.6 | 193.3 | 194.2 | top |  |
| 22 | Ritualforged Breastplate (280210) | 178.6 |  |  |  | 178.6 | 189.3 | 180.6 | 172.7 | 190.2 | 187.4 | 188.9 | top |  |
| 23 | Ornate Adamantium Breastplate (15413) | 165.7 |  |  |  | 165.7 | 181.7 | 169.3 | 155.7 | 164.4 | 177.4 | 171.2 | top, guide |  |
| 24 | Kromcrush's Chestplate (18503) | 166.3 |  |  |  | 166.3 | 181.3 | 169.5 | 157.1 | 165.1 | 178.5 | 172.2 | top |  |
| 25 | Silithid Queen's Husk (286590) | 172.2 |  |  |  | 172.2 | 178.6 | 176.9 | 163.6 | 165.8 | 175.7 | 177.5 | top |  |
| 26 | Timbermaw Tunic (252484) | 162.6 |  |  |  | 162.6 | 171.2 | 163.9 | 161.9 | 177.1 | 177.2 | 177.6 | top |  |
| 27 | Enchanted Thorium Breastplate (12618) | 163.2 |  |  |  | 163.2 | 176.6 | 166.5 | 154.8 | 163.2 | 173.7 | 167.8 | top, guide |  |
| 29 | Lightforge Breastplate (16726) | 162.7 |  |  | 2.4 | 165.1 | 170.6 | 169.2 | 155.9 | 157.5 | 166.4 | 168.7 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Ogre Forged Hauberk (18530) | 155.1 |  |  |  | 155.1 | 169.1 | 157.6 | 151.2 | 169.6 | 169.2 | 170.1 | top |  |
| 35 | Shadowcraft Tunic (16721) | 103.4 |  |  | 11.3 | 114.8 | 168.0 | 114.3 | 112.8 | 135.9 | 128.9 | 128.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Beaststalker's Tunic (16674) | 136.3 |  |  | 11.3 | 147.6 | 160.5 | 149.1 | 142.5 | 161.7 | 157.3 | 158.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Imperial Plate Chest (12422) | 142.5 |  |  | 14.2 | 156.7 | 160.0 | 159.7 | 148.4 | 149.3 | 155.9 | 158.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 70 | Defias Enforcer's Chest (287020) | 117.7 |  |  |  | 117.7 | 128.4 | 118.1 | 115.7 | 135.2 | 128.4 | 129.0 | unvalued: set not in the sim |  |
| 85 | Bloodmail Hauberk (14611) | 104.3 |  |  | 14.5 | 118.8 | 126.7 | 120.2 | 113.7 | 122.4 | 126.5 | 121.8 | set partner |  |
| 128 | Stormshroud Armor (15056) | 80.1 |  |  | 4.1 | 84.2 | 94.9 | 86.4 | 84.6 | 93.0 | 102.2 | 95.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 160 | Vest of Elements (16666) | 75.8 |  |  | 2.4 | 78.2 | 81.4 | 80.5 | 71.7 | 72.4 | 77.2 | 78.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Dragonscale Breastplate (8367) | 64.9 |  |  |  | 64.9 | 67.7 | 67.0 | 57.4 | 57.7 | 64.8 | 66.5 | unvalued: unmodelled use |  |
| 200 | Wildheart Vest (16706) | 47.8 |  |  | 12.6 | 60.4 | 62.0 | 61.7 | 57.4 | 58.5 | 59.7 | 60.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 210 | Dreadmist Robe (16700) | 54.5 |  |  | 2.4 | 56.9 | 57.9 | 58.5 | 53.1 | 54.5 | 55.8 | 56.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 240 | Devout Robe (16690) | 38.5 |  |  | 2.4 | 41.0 | 41.7 | 42.0 | 39.1 | 40.2 | 40.4 | 40.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 249 | Magister's Robes (16688) | 31.3 |  |  | 2.4 | 33.7 | 34.4 | 34.5 | 32.1 | 32.8 | 33.3 | 33.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 289 | Twilight Cultist Robe (20407) | 8.8 |  |  |  | 8.8 | 9.5 | 9.1 | 7.8 | 7.7 | 8.7 | 9.0 | unvalued: set not in the sim |  |

## wrist (38 of 1543 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Bindings (278300) | 150.7 |  |  |  | 150.7 | 155.2 | 152.6 | 151.4 | 153.1 | 166.3 | 162.0 | top |  |
| 2 | Dream Prison Shackles (278507) | 89.8 |  |  |  | 89.8 | 141.4 | 90.8 | 85.3 | 89.9 | 97.5 | 93.5 | top |  |
| 3 | Bearclaw Bracers (278322) | 123.9 |  |  |  | 123.9 | 127.2 | 127.0 | 120.0 | 121.3 | 128.3 | 129.1 | top |  |
| 4 | Berserker Bracers (19578) | 120.3 |  |  |  | 120.3 | 125.2 | 121.8 | 115.8 | 123.2 | 124.1 | 125.3 | top, current | yes |
| 5 | Spike Crested Bracers (280061) | 77.0 |  |  |  | 77.0 | 122.2 | 77.6 | 73.2 | 73.7 | 78.6 | 79.0 | top, guide |  |
| 6 | Gargantuan Wristguards (280010) | 80.0 |  |  |  | 80.0 | 120.5 | 80.8 | 76.0 | 76.6 | 81.4 | 81.8 | top, guide |  |
| 7 | Battleborn Armbraces (12936) | 65.5 |  |  |  | 65.5 | 118.3 | 66.7 | 63.2 | 63.2 | 72.5 | 72.4 | top, guide |  |
| 8 | Vambraces of Bound Spirit (278445) | 104.4 |  |  |  | 104.4 | 114.3 | 105.6 | 101.5 | 111.6 | 116.3 | 109.0 | top |  |
| 9 | Bracers of Heroism (226863) | 98.6 |  |  | 13.2 | 111.8 | 115.8 | 113.5 | 107.3 | 112.6 | 113.7 | 114.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Wristguards of Heroism (226865) | 93.8 |  |  | 13.2 | 107.0 | 113.2 | 108.6 | 102.9 | 108.8 | 111.7 | 110.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Bracers of Royal Authority (278549) | 109.2 |  |  |  | 109.2 | 109.8 | 111.0 | 104.6 | 104.9 | 109.1 | 110.4 | top |  |
| 12 | Berserker Bracers (19580) | 104.0 |  |  |  | 104.0 | 108.1 | 105.3 | 100.2 | 106.6 | 107.3 | 108.4 | top |  |
| 13 | Forest Stalker's Bracers (19587) | 90.4 |  |  |  | 90.4 | 99.4 | 90.5 | 89.4 | 106.2 | 99.7 | 100.0 | top |  |
| 14 | Slashclaw Bracers (13211) | 51.5 |  |  |  | 51.5 | 104.9 | 51.1 | 49.7 | 55.9 | 56.9 | 56.7 | top, guide |  |
| 15 | Vigorsteel Vambraces (13951) | 83.1 |  |  |  | 83.1 | 103.8 | 84.5 | 78.7 | 86.1 | 86.3 | 87.0 | top |  |
| 16 | Bracers of Natural Order (278458) | 96.9 |  |  |  | 96.9 | 100.9 | 98.0 | 94.2 | 101.8 | 100.7 | 101.3 | top |  |
| 17 | Blackmist Armguards (12966) | 52.7 |  |  |  | 52.7 | 101.4 | 52.6 | 51.4 | 52.2 | 54.7 | 54.1 | top |  |
| 18 | Kindred Bands (278499) | 86.7 |  |  |  | 86.7 | 98.0 | 87.5 | 83.8 | 101.1 | 95.5 | 96.1 | top |  |
| 19 | Bracers of Valor (16735) | 82.6 |  |  | 12.8 | 95.4 | 100.5 | 96.9 | 91.7 | 96.7 | 98.9 | 98.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Time-Forgotten Bindings (287041) | 49.9 |  |  |  | 49.9 | 99.8 | 50.0 | 47.5 | 48.3 | 51.6 | 51.3 | top |  |
| 21 | Bands of the Abyss (278435) | 85.1 |  |  |  | 85.1 | 93.0 | 85.6 | 83.7 | 98.6 | 92.6 | 92.8 | top |  |
| 22 | Vambraces of the Sadist (13400) | 91.8 |  |  |  | 91.8 | 95.3 | 94.4 | 88.9 | 89.8 | 96.3 | 96.9 | top, guide |  |
| 23 | Black Steel Bindings (22205) | 88.0 |  |  |  | 88.0 | 92.8 | 89.3 | 84.3 | 90.9 | 91.1 | 92.1 | top, guide |  |
| 24 | Forest Stalker's Bracers (19589) | 78.3 |  |  |  | 78.3 | 86.5 | 78.4 | 77.5 | 92.5 | 86.7 | 87.0 | top |  |
| 25 | Fel Hardened Bracers (18754) | 87.4 |  |  |  | 87.4 | 91.6 | 88.9 | 83.6 | 86.5 | 90.9 | 89.2 | top |  |
| 26 | Tranquil Wristguards (279256) | 87.4 |  |  |  | 87.4 | 87.3 | 88.8 | 84.3 | 85.2 | 87.1 | 87.7 | top |  |
| 27 | Gordok Bracers of Power (18533) | 87.2 |  |  |  | 87.2 | 87.9 | 88.6 | 83.1 | 83.3 | 87.1 | 88.2 | top |  |
| 28 | Emberplate Armguards of the Tiger (11767, suffix 696) | 80.4 |  |  |  | 80.4 | 86.7 | 81.3 | 75.1 | 82.8 | 85.8 | 87.5 | top |  |
| 30 | Beaststalker's Bindings (16681) | 63.6 |  |  | 11.3 | 74.9 | 83.7 | 75.4 | 72.9 | 86.5 | 81.9 | 82.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Sky-Shorn Bracers (278473) | 75.8 |  |  |  | 75.8 | 84.4 | 76.7 | 73.1 | 86.2 | 82.0 | 82.6 | top |  |
| 33 | Lightforge Bracers (16722) | 79.3 |  |  | 2.4 | 81.7 | 85.7 | 83.1 | 77.9 | 82.9 | 83.8 | 84.7 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Imperial Plate Bracers (12425) | 63.4 |  |  | 14.2 | 77.6 | 78.7 | 78.8 | 74.2 | 74.7 | 77.3 | 78.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 45 | Shadowcraft Bracers (16710) | 52.7 |  |  | 11.3 | 64.1 | 72.1 | 64.2 | 63.2 | 76.6 | 71.2 | 71.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Bindings of Elements (16671) | 34.0 |  |  | 2.4 | 36.4 | 52.3 | 37.0 | 34.2 | 34.7 | 36.7 | 37.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Wildheart Bracers (16714) | 20.5 |  |  | 12.6 | 33.1 | 33.1 | 33.3 | 32.2 | 32.0 | 33.1 | 33.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Dreadmist Bracers (16703) | 25.8 |  |  | 2.4 | 28.2 | 28.5 | 28.8 | 27.2 | 28.1 | 27.8 | 27.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Devout Bracers (16697) | 19.3 |  |  | 2.4 | 21.8 | 22.1 | 22.2 | 20.9 | 21.5 | 21.4 | 21.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Magister's Bindings (16683) | 18.3 |  |  | 2.4 | 20.8 | 21.2 | 21.4 | 19.0 | 19.3 | 20.4 | 20.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (39 of 1910 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gauntlets of Glory (280899) | 254.8 |  |  | 7.7 | 262.5 | 270.0 | 266.1 | 258.4 | 265.0 | 279.6 | 282.6 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Gauntlets of Glory (273945) | 233.7 |  |  |  | 233.7 | 240.6 | 237.0 | 229.8 | 236.0 | 249.4 | 252.1 | top |  |
| 3 | Great-Horn Gauntlets (278537) | 150.7 |  |  |  | 150.7 | 201.2 | 152.4 | 144.0 | 145.0 | 152.3 | 153.3 | top |  |
| 4 | Raider Gauntlets (272095) | 169.2 |  |  |  | 169.2 | 175.9 | 171.3 | 162.7 | 172.8 | 174.3 | 176.1 | top, current |  |
| 5 | Handguards of Glory (280905) | 156.1 |  |  | 2.1 | 158.2 | 172.8 | 160.5 | 152.9 | 167.1 | 172.7 | 166.0 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 6 | Suffocating Gauntlets (278418) | 153.7 |  |  |  | 153.7 | 172.0 | 154.6 | 138.4 | 154.0 | 165.4 | 148.2 | top |  |
| 7 | Huntmaster's Gauntlets (278277) | 157.9 |  |  |  | 157.9 | 164.5 | 160.1 | 151.4 | 160.7 | 162.4 | 164.2 | top |  |
| 8 | Gauntlets of Heroism (226861) | 143.7 |  |  | 13.2 | 156.8 | 160.2 | 160.2 | 152.0 | 153.2 | 161.3 | 162.3 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Voone's Vice Grips (13963) | 82.2 |  |  |  | 82.2 | 161.5 | 81.9 | 79.3 | 87.9 | 89.5 | 89.1 | top, guide |  |
| 10 | Starbreaker Gauntlets (278496) | 155.0 |  |  |  | 155.0 | 156.9 | 158.2 | 151.2 | 152.8 | 159.4 | 160.1 | top |  |
| 11 | Heavy Thorium Gauntlets (279264) | 139.3 |  |  |  | 139.3 | 152.8 | 141.1 | 134.7 | 144.1 | 154.7 | 145.4 | top, guide |  |
| 12 | Chillhowl's Dominion (279493) | 145.7 |  |  |  | 145.7 | 153.7 | 148.0 | 139.3 | 144.1 | 153.3 | 149.9 | top |  |
| 13 | Handguards of Glory (273949) | 140.7 |  |  |  | 140.7 | 153.7 | 142.7 | 135.6 | 148.1 | 153.4 | 147.5 | top |  |
| 14 | Gloves of Bitter Service (278464) | 96.9 |  |  |  | 96.9 | 153.2 | 96.5 | 96.6 | 103.7 | 111.0 | 102.4 | top |  |
| 15 | Gloves of Stolen Divinity (280209) | 132.4 |  |  |  | 132.4 | 144.4 | 133.9 | 131.9 | 151.1 | 147.5 | 147.5 | top |  |
| 16 | Raider Gauntlets (272096) | 143.8 |  |  |  | 143.8 | 149.8 | 145.6 | 138.4 | 147.4 | 148.5 | 150.1 | top |  |
| 17 | Handguards of Heroism (226870) | 121.9 |  |  | 13.2 | 135.1 | 148.2 | 136.6 | 130.2 | 143.0 | 149.2 | 140.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 18 | Raider Gloves (272099) | 125.2 |  |  |  | 125.2 | 138.5 | 125.5 | 123.5 | 147.8 | 138.2 | 138.6 | top |  |
| 19 | Gemcutter's Grips (278918) | 135.6 |  |  |  | 135.6 | 137.4 | 138.4 | 132.5 | 133.7 | 140.2 | 140.8 | top |  |
| 20 | Stronghold Gauntlets (12639) | 123.0 |  |  |  | 123.0 | 133.9 | 125.9 | 119.3 | 128.4 | 136.0 | 131.2 | top, guide |  |
| 21 | Reiver Claws (13162) | 129.9 |  |  |  | 129.9 | 134.0 | 133.2 | 124.9 | 126.3 | 134.0 | 135.1 | top, guide |  |
| 22 | Octofinger Gauntlets (280086) | 86.2 |  |  |  | 86.2 | 134.3 | 86.9 | 81.2 | 89.9 | 95.5 | 90.2 | top, guide |  |
| 23 | Gauntlets of Valor (16737) | 113.5 |  |  | 12.8 | 126.3 | 133.3 | 127.9 | 121.6 | 127.4 | 132.7 | 130.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Longwatch Handguards (278205) | 111.4 |  |  |  | 111.4 | 128.8 | 112.6 | 109.8 | 133.3 | 129.5 | 130.0 | top |  |
| 25 | Godhunter Grips (278390) | 119.4 |  |  |  | 119.4 | 125.6 | 120.3 | 117.2 | 130.5 | 126.0 | 126.4 | top |  |
| 34 | Edgemaster's Handguards (14551) | 110.8 |  | 0.5 |  | 111.3 | 111.9 | 113.1 | 110.5 | 105.8 | 120.3 | 122.2 | guide |  |
| 39 | Bloodmail Gauntlets (14615) | 99.8 |  |  | 14.5 | 114.3 | 116.8 | 116.7 | 111.8 | 112.9 | 118.8 | 119.2 | set partner |  |
| 54 | Imperial Plate Gauntlets (250589) | 91.7 |  |  | 14.2 | 105.9 | 107.7 | 107.8 | 100.8 | 101.6 | 105.4 | 106.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 57 | Shadowcraft Gloves (16712) | 82.0 |  |  | 11.3 | 93.3 | 100.2 | 93.7 | 91.8 | 104.5 | 100.0 | 100.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Stormshroud Gloves (21278) | 45.2 |  |  | 4.1 | 49.4 | 100.6 | 49.8 | 49.4 | 49.5 | 56.5 | 55.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 63 | Lightforge Gauntlets (16724) | 95.5 |  |  | 2.4 | 98.0 | 100.0 | 99.9 | 92.5 | 92.9 | 97.6 | 99.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Beaststalker's Gloves (16676) | 73.7 |  |  | 11.3 | 85.0 | 93.9 | 85.9 | 82.0 | 94.8 | 91.4 | 92.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Dreadmist Wraps (16705) | 38.1 |  |  | 2.4 | 40.6 | 89.6 | 40.3 | 39.6 | 40.4 | 42.4 | 41.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Savage Gladiator Grips (11730) | 82.9 |  |  |  | 82.9 | 88.8 | 84.1 | 79.6 | 88.4 | 86.7 | 87.4 | unvalued: set not in the sim |  |
| 107 | Gauntlets of Elements (16672) | 39.1 |  |  | 2.4 | 41.5 | 87.1 | 41.6 | 38.8 | 38.8 | 43.3 | 43.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Gloves of Holy Might (867) | 47.5 |  |  |  | 47.5 | 49.5 | 49.0 | 47.5 | 47.8 | 52.4 | 52.3 | guide |  |
| 212 | Magister's Gloves (16684) | 24.0 |  |  | 2.4 | 26.4 | 26.8 | 27.0 | 25.3 | 26.0 | 26.0 | 26.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 214 | Devout Gloves (16692) | 23.5 |  |  | 2.4 | 26.0 | 26.4 | 26.6 | 24.8 | 25.5 | 25.6 | 25.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 215 | Wildheart Gloves (16717) | 12.8 |  |  | 12.6 | 25.4 | 26.3 | 25.8 | 24.0 | 24.0 | 25.3 | 25.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (41 of 1782 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Winterhide Cinch (278616) | 179.8 |  |  |  | 179.8 | 184.6 | 181.5 | 179.7 | 187.6 | 194.3 | 195.7 | top |  |
| 2 | Shattering Star Girdle (278303) | 164.8 |  |  |  | 164.8 | 192.9 | 168.2 | 159.4 | 161.3 | 170.0 | 170.7 | top | yes |
| 3 | Girdle of the Drowned (278424) | 122.1 |  |  |  | 122.1 | 172.5 | 123.3 | 116.4 | 116.8 | 124.0 | 124.8 | top |  |
| 4 | Brigam Girdle (13142) | 117.5 |  |  |  | 117.5 | 167.9 | 118.7 | 112.1 | 113.0 | 119.2 | 119.8 | top, current |  |
| 5 | Valiant's Waistguard (272403) | 147.7 |  |  |  | 147.7 | 161.6 | 149.0 | 142.8 | 164.0 | 159.3 | 160.7 | top, guide |  |
| 6 | Rootbound Girdle (278240) | 104.6 |  |  |  | 104.6 | 162.5 | 105.9 | 99.5 | 105.2 | 113.7 | 108.8 | top |  |
| 7 | Warbelt of the Wildlord (279497) | 154.9 |  |  |  | 154.9 | 160.4 | 156.5 | 150.9 | 162.2 | 160.7 | 161.7 | top |  |
| 8 | Belt of Fallen Kingdoms (278513) | 136.5 |  |  |  | 136.5 | 150.7 | 138.0 | 133.3 | 147.0 | 154.1 | 143.3 | top |  |
| 9 | Waistguard of Heroism (226866) | 126.1 |  |  | 13.2 | 139.3 | 150.6 | 141.1 | 134.7 | 145.3 | 150.2 | 145.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Belt of Heroism (226864) | 127.6 |  |  | 13.2 | 140.8 | 147.6 | 142.6 | 135.4 | 144.8 | 145.3 | 146.7 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Defiler's Plate Girdle (20204) | 130.3 |  |  | 11.0 | 141.3 | 144.5 | 144.3 | 137.0 | 137.9 | 145.9 | 146.9 | top |  |
| 12 | Cord of Ancient Burden (278497) | 123.1 |  |  |  | 123.1 | 142.5 | 123.7 | 122.6 | 146.3 | 145.4 | 134.6 | top |  |
| 13 | Belt of Valor (16736) | 114.9 |  |  | 12.8 | 127.7 | 138.5 | 129.0 | 123.9 | 134.9 | 138.6 | 134.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Handcrafted Mastersmith Girdle (13502) | 125.8 |  |  |  | 125.8 | 134.3 | 127.9 | 118.8 | 127.8 | 130.1 | 132.1 | top, guide |  |
| 15 | Wildkeeper's Cord (278204) | 57.9 |  |  |  | 57.9 | 131.7 | 57.5 | 56.0 | 57.1 | 60.6 | 59.8 | top |  |
| 16 | Marksman's Girdle (22232) | 70.4 |  |  |  | 70.4 | 131.1 | 69.4 | 68.8 | 86.4 | 83.1 | 83.1 | top |  |
| 17 | Belt of Endless Marches (278256) | 110.0 |  |  |  | 110.0 | 125.0 | 110.7 | 106.8 | 130.3 | 122.1 | 122.8 | top |  |
| 18 | Belt of Faded Steps (278416) | 124.5 |  |  |  | 124.5 | 126.8 | 127.3 | 121.5 | 123.2 | 128.8 | 129.2 | top |  |
| 19 | Frost Giant Belt (279517) | 124.4 |  |  |  | 124.4 | 125.6 | 126.5 | 118.5 | 118.8 | 124.3 | 125.9 | top |  |
| 20 | Omokk's Girth Restrainer (13959) | 119.3 |  |  |  | 119.3 | 122.8 | 122.3 | 115.3 | 116.2 | 123.9 | 124.8 | top, guide |  |
| 21 | Waistband of Ala'ro (278320) | 73.4 |  |  |  | 73.4 | 123.8 | 74.1 | 69.7 | 70.9 | 74.8 | 74.8 | top |  |
| 22 | Officer's Waistguard (250571) | 116.8 |  |  |  | 116.8 | 123.2 | 118.4 | 112.2 | 121.6 | 121.4 | 122.6 | top, guide |  |
| 23 | Defiler's Lamellar Girdle (20177) | 117.3 |  |  |  | 117.3 | 120.7 | 120.1 | 113.2 | 113.8 | 122.0 | 123.0 | top |  |
| 24 | Defiler's Chain Girdle (20150) | 106.5 |  |  | 11.0 | 117.5 | 119.4 | 120.0 | 115.3 | 116.5 | 122.1 | 122.4 | top |  |
| 25 | Bloodmail Belt (14614) | 98.1 |  |  | 14.5 | 112.6 | 119.1 | 113.5 | 109.7 | 120.7 | 118.2 | 119.0 | top |  |
| 26 | Might of the Timbermaw (19044) | 106.7 |  |  |  | 106.7 | 112.2 | 107.1 | 105.5 | 117.9 | 113.8 | 114.2 | top |  |
| 27 | Frostwolf Plate Belt (19087) | 113.2 |  |  |  | 113.2 | 117.9 | 114.7 | 108.4 | 114.6 | 116.5 | 117.9 | top |  |
| 29 | Sentinel's Waistguard (250572) | 103.5 |  |  |  | 103.5 | 114.7 | 104.9 | 100.3 | 108.4 | 116.1 | 108.1 | guide |  |
| 30 | Lightforge Belt (16723) | 85.1 |  |  | 2.4 | 87.5 | 113.7 | 88.7 | 82.8 | 83.1 | 88.3 | 89.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Defiler's Leather Girdle (20190) | 94.7 |  |  | 11.0 | 105.7 | 107.2 | 107.8 | 104.3 | 105.3 | 110.5 | 110.6 | set partner |  |
| 44 | Shadowcraft Belt (16713) | 80.6 |  |  | 11.3 | 91.9 | 98.7 | 92.3 | 90.6 | 103.3 | 98.7 | 99.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Imperial Plate Belt (12424) | 83.5 |  |  | 14.2 | 97.7 | 99.0 | 99.3 | 93.4 | 94.0 | 97.3 | 98.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 52 | Girdle of Extracted Answers (276742) | 95.0 |  |  |  | 95.0 | 96.6 | 96.9 | 90.1 | 91.1 | 94.4 | 95.5 | guide |  |
| 71 | Beaststalker's Belt (16680) | 73.3 |  |  | 11.3 | 84.6 | 90.5 | 85.4 | 82.1 | 91.0 | 89.4 | 90.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Defiler's Mail Girdle (20195) | 72.0 |  |  | 11.0 | 83.0 | 86.6 | 85.4 | 80.7 | 82.0 | 87.3 | 87.5 | set partner |  |
| 124 | Defiler's Lizardhide Girdle (20171) | 60.2 |  |  | 5.9 | 66.1 | 69.2 | 68.1 | 64.6 | 65.6 | 70.5 | 70.6 | set partner |  |
| 147 | Cord of Elements (16673) | 57.5 |  |  | 2.4 | 59.9 | 60.8 | 61.1 | 56.1 | 56.2 | 59.6 | 60.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Wildheart Belt (16716) | 30.1 |  |  | 12.6 | 42.7 | 43.5 | 43.5 | 40.9 | 41.7 | 42.2 | 42.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Dreadmist Belt (16702) | 28.8 |  |  | 2.4 | 31.2 | 31.6 | 32.0 | 29.6 | 30.3 | 30.7 | 30.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Magister's Belt (16685) | 20.1 |  |  | 2.4 | 22.5 | 22.9 | 23.1 | 21.1 | 21.5 | 22.2 | 22.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 213 | Devout Belt (16696) | 14.4 |  |  | 2.4 | 16.8 | 17.2 | 17.2 | 16.0 | 16.3 | 16.6 | 16.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (39 of 2133 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Legplates of Glory (280901) | 219.2 |  |  | 7.7 | 226.9 | 286.7 | 229.2 | 218.1 | 233.3 | 236.4 | 237.9 | top, guide: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Outrider's Plate Legguards (22651) | 228.2 |  |  |  | 228.2 | 281.3 | 232.0 | 219.8 | 221.6 | 234.5 | 235.8 | top, current |  |
| 3 | Titanic Leggings (22385) | 176.7 |  |  |  | 176.7 | 277.6 | 178.0 | 170.9 | 169.9 | 186.6 | 187.2 | top, guide |  |
| 4 | Greatbear Legguards (278958) | 243.3 |  |  |  | 243.3 | 258.2 | 245.4 | 243.7 | 260.3 | 272.0 | 264.5 | top |  |
| 5 | Legplates of Glory (273944) | 202.4 |  |  |  | 202.4 | 256.5 | 204.5 | 194.2 | 208.4 | 211.1 | 212.6 | top |  |
| 6 | Mortal King Legguards (278486) | 237.8 |  |  |  | 237.8 | 249.6 | 242.1 | 229.5 | 243.4 | 248.7 | 250.7 | top |  |
| 7 | Legguards of Heroism (226868) | 217.2 |  |  | 13.2 | 230.4 | 240.2 | 234.7 | 221.8 | 228.8 | 249.6 | 247.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Legplates of Valor (16732) | 216.5 |  |  | 12.8 | 229.3 | 236.7 | 232.7 | 221.0 | 231.3 | 243.2 | 247.1 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Outrider's Chain Leggings (22673) | 175.7 |  |  |  | 175.7 | 246.5 | 176.7 | 172.5 | 203.8 | 199.4 | 199.4 | top |  |
| 10 | Handcrafted Mastersmith Leggings (13498) | 233.9 |  |  |  | 233.9 | 235.1 | 237.8 | 228.1 | 223.8 | 242.9 | 246.2 | top, guide |  |
| 11 | Azerothium Legplates (279265) | 222.1 |  |  |  | 222.1 | 234.4 | 225.3 | 212.7 | 229.9 | 230.0 | 232.4 | top, guide |  |
| 12 | Talusguard Legplates (278920) | 208.2 |  |  |  | 208.2 | 225.3 | 211.0 | 194.3 | 206.9 | 220.7 | 208.9 | top |  |
| 13 | Cloudkeeper Legplates (14554) | 198.9 |  |  |  | 198.9 | 212.3 | 201.6 | 190.4 | 208.7 | 208.0 | 210.3 | top |  |
| 14 | Legplates of Heroism (226859) | 187.1 |  |  | 13.2 | 200.3 | 208.8 | 202.9 | 192.1 | 202.9 | 205.8 | 208.2 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Legguards of Glory (280907) | 180.4 |  |  | 2.1 | 182.6 | 203.0 | 184.8 | 177.3 | 194.7 | 206.8 | 192.2 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 16 | Nightsaber Leggings (279488) | 137.2 |  |  |  | 137.2 | 200.7 | 137.3 | 134.5 | 159.8 | 151.7 | 151.4 | top |  |
| 17 | Legplates of Vigilance (22328) | 126.9 |  |  |  | 126.9 | 195.1 | 128.2 | 121.2 | 133.4 | 147.5 | 135.0 | top, guide |  |
| 18 | Legguards of Glory (273948) | 169.1 |  |  |  | 169.1 | 187.3 | 171.2 | 164.2 | 180.1 | 190.8 | 177.9 | top |  |
| 19 | Outrider's Leather Pants (22740) | 166.3 |  |  |  | 166.3 | 184.0 | 168.7 | 163.5 | 190.3 | 183.8 | 183.9 | top |  |
| 20 | Undertow Legplates (278932) | 178.4 |  |  |  | 178.4 | 183.9 | 182.6 | 171.7 | 171.5 | 185.9 | 187.9 | top |  |
| 21 | Legplates of Reinforced Crystal (280024) | 181.0 |  |  |  | 181.0 | 186.0 | 185.4 | 173.3 | 175.2 | 184.9 | 186.6 | top, guide |  |
| 22 | Legguards of the Chromatic Defier (12903) | 157.8 |  |  |  | 157.8 | 175.4 | 159.1 | 152.2 | 179.7 | 172.8 | 174.2 | top |  |
| 23 | Kaldorei Resistance Leggings (278511) | 169.4 |  |  |  | 169.4 | 176.2 | 171.6 | 163.7 | 175.6 | 174.7 | 176.0 | top |  |
| 25 | Eldritch Reinforced Legplates (18380) | 168.8 |  |  |  | 168.8 | 174.0 | 173.0 | 161.3 | 163.0 | 172.7 | 174.4 | top |  |
| 31 | Lightforge Legplates (16728) | 157.5 |  |  | 2.4 | 160.0 | 167.4 | 162.5 | 152.2 | 160.6 | 163.9 | 166.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Imperial Plate Leggings (12429) | 137.4 |  |  | 14.2 | 151.6 | 154.3 | 154.4 | 144.0 | 145.1 | 150.9 | 152.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 48 | Bloodmail Legguards (14612) | 128.4 |  |  | 14.5 | 142.9 | 150.1 | 144.5 | 138.2 | 149.6 | 148.3 | 149.4 | set partner |  |
| 49 | Savage Gladiator Leggings (11728) | 137.5 |  |  |  | 137.5 | 147.8 | 138.9 | 133.1 | 149.9 | 145.7 | 146.7 | unvalued: set not in the sim |  |
| 50 | Blademaster Leggings (12963) | 87.5 |  |  |  | 87.5 | 149.4 | 86.8 | 87.9 | 103.2 | 111.6 | 99.0 | guide |  |
| 54 | Beaststalker's Pants (16678) | 114.6 |  |  | 11.3 | 126.0 | 141.0 | 126.6 | 122.3 | 144.9 | 138.5 | 139.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Defias Enforcer's Legguards (276746) | 72.6 |  |  |  | 72.6 | 132.2 | 71.7 | 68.1 | 83.9 | 85.4 | 86.1 | unvalued: set not in the sim |  |
| 74 | Shadowcraft Pants (16709) | 96.3 |  |  | 11.3 | 107.6 | 121.4 | 108.1 | 105.6 | 128.2 | 119.4 | 119.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Krol'dok Warplate Legplates (287013) | 112.7 |  |  |  | 112.7 | 123.4 | 114.8 | 107.4 | 114.6 | 122.2 | 116.4 | unvalued: set not in the sim |  |
| 119 | Stormshroud Pants (15057) | 77.2 |  |  | 4.1 | 81.4 | 91.8 | 83.4 | 82.1 | 90.5 | 99.4 | 93.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 144 | Wildheart Kilt (16719) | 76.0 |  |  | 12.6 | 88.6 | 88.6 | 89.9 | 85.9 | 86.9 | 88.2 | 88.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Magister's Leggings (16687) | 39.7 |  |  | 2.4 | 42.2 | 86.5 | 42.1 | 40.9 | 41.6 | 43.7 | 43.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Kilt of Elements (16668) | 55.2 |  |  | 2.4 | 57.6 | 60.4 | 59.4 | 52.2 | 52.4 | 57.0 | 58.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 206 | Dreadmist Leggings (16699) | 42.2 |  |  | 2.4 | 44.7 | 45.3 | 45.7 | 42.8 | 44.2 | 44.0 | 44.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 221 | Devout Skirt (16694) | 35.2 |  |  | 2.4 | 37.6 | 38.3 | 38.5 | 36.0 | 37.0 | 37.1 | 37.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (42 of 1785 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Earthshaker Sabatons (278961) | 233.0 |  |  |  | 233.0 | 234.6 | 237.3 | 225.6 | 221.8 | 241.9 | 245.4 | top |  |
| 2 | Sabatons of Glory (280906) | 212.9 |  |  | 2.1 | 215.0 | 225.8 | 218.5 | 210.4 | 214.8 | 233.3 | 227.7 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 3 | Battleboots of Heroism (226857) | 147.3 |  |  | 13.2 | 160.4 | 211.1 | 162.1 | 153.7 | 154.6 | 162.1 | 163.2 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Sabatons of Glory (273951) | 192.7 |  |  |  | 192.7 | 202.4 | 195.9 | 188.2 | 192.3 | 208.8 | 203.9 | top |  |
| 5 | Sabatons of Heroism (226871) | 141.4 |  |  | 13.2 | 154.6 | 194.5 | 156.7 | 147.9 | 151.7 | 159.0 | 157.4 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Furbolg Berserker's Boots (287033) | 177.7 |  |  |  | 177.7 | 178.3 | 180.4 | 174.2 | 169.0 | 187.1 | 189.9 | top, guide |  |
| 7 | Greaves of Glory (280900) | 170.5 |  |  | 7.7 | 178.2 | 182.0 | 182.1 | 171.9 | 173.2 | 182.6 | 184.1 | top, guide: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 8 | Ashleaf Treads (278409) | 113.3 |  |  |  | 113.3 | 173.0 | 113.4 | 111.9 | 118.5 | 124.4 | 117.5 | top |  |
| 9 | Boots of Emerald Lightning (278444) | 111.1 |  |  |  | 111.1 | 172.6 | 111.2 | 107.5 | 126.4 | 123.0 | 123.2 | top |  |
| 10 | Rootbreaker Boots (278214) | 155.2 |  |  |  | 155.2 | 164.3 | 157.6 | 148.3 | 160.4 | 161.2 | 163.0 | top |  |
| 11 | Greaves of Glory (273947) | 157.4 |  |  |  | 157.4 | 161.1 | 161.1 | 151.7 | 152.9 | 162.0 | 163.3 | top |  |
| 12 | Pulsewalker Boots (278919) | 141.5 |  |  |  | 141.5 | 157.7 | 143.7 | 138.6 | 160.9 | 157.4 | 157.9 | top |  |
| 13 | Bloodmail Boots (14616) | 91.3 |  |  | 14.5 | 105.8 | 159.6 | 105.9 | 102.7 | 109.9 | 111.8 | 112.0 | top |  |
| 14 | Summitrider Footpads (278274) | 70.6 |  |  |  | 70.6 | 159.2 | 70.2 | 68.3 | 69.6 | 73.8 | 72.8 | top |  |
| 15 | Monolith Sabatons (278439) | 145.2 |  |  |  | 145.2 | 157.2 | 147.3 | 139.6 | 147.6 | 157.9 | 150.6 | top |  |
| 16 | Defiler's Plate Greaves (20208) | 133.4 |  |  | 11.0 | 144.4 | 152.9 | 146.3 | 138.2 | 149.1 | 149.8 | 151.5 | top |  |
| 17 | Stillwater Striders (278930) | 124.4 |  |  |  | 124.4 | 139.3 | 126.0 | 123.4 | 145.9 | 140.5 | 140.4 | top |  |
| 18 | Boots of Valor (16734) | 122.3 |  |  | 12.8 | 135.2 | 142.5 | 137.5 | 129.0 | 136.2 | 139.3 | 139.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Depleted Thorium Sabatons (279263) | 138.6 |  |  |  | 138.6 | 141.4 | 141.6 | 130.8 | 132.2 | 137.6 | 139.5 | top |  |
| 20 | Ribsteel Footguards (13259) | 132.9 |  |  |  | 132.9 | 140.8 | 135.1 | 126.4 | 136.3 | 136.9 | 138.5 | top, guide |  |
| 21 | Drudge Boots (21532) | 123.9 |  |  |  | 123.9 | 132.4 | 125.3 | 121.4 | 138.0 | 132.0 | 132.3 | top |  |
| 22 | Foreststalker Treads (278480) | 120.7 |  |  |  | 120.7 | 132.6 | 122.7 | 119.3 | 136.9 | 133.6 | 133.4 | top |  |
| 23 | Sapphiron's Scale Boots (13070) | 127.5 |  |  |  | 127.5 | 134.3 | 129.5 | 121.6 | 130.1 | 131.4 | 132.9 | top, guide |  |
| 24 | Windreaver Greaves (13967) | 73.5 |  |  |  | 73.5 | 134.2 | 72.8 | 71.3 | 88.0 | 85.6 | 85.8 | guide |  |
| 25 | Defiler's Lamellar Greaves (20181) | 125.1 |  |  |  | 125.1 | 133.6 | 126.8 | 119.1 | 129.7 | 130.7 | 132.4 | top |  |
| 26 | Grimy Metal Boots (18521) | 123.7 |  |  |  | 123.7 | 132.7 | 125.5 | 116.6 | 124.4 | 131.8 | 127.9 | top, guide |  |
| 35 | Lightforge Boots (16725) | 111.5 |  |  | 2.4 | 113.9 | 116.6 | 116.4 | 107.4 | 108.6 | 113.1 | 114.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Imperial Plate Boots (12426) | 99.4 |  |  | 14.2 | 113.6 | 115.8 | 115.7 | 107.9 | 108.6 | 113.1 | 114.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 38 | Savage Gladiator Greaves (11731) | 104.8 |  |  |  | 104.8 | 113.4 | 105.8 | 101.4 | 115.2 | 111.7 | 112.5 | unvalued: set not in the sim |  |
| 39 | Beaststalker's Boots (16675) | 88.2 |  |  | 11.3 | 99.5 | 112.1 | 100.2 | 96.4 | 115.2 | 109.4 | 110.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Defiler's Leather Boots (20186) | 94.1 |  |  | 11.0 | 105.1 | 112.0 | 106.2 | 102.2 | 113.9 | 110.4 | 111.0 | set partner |  |
| 43 | Defiler's Chain Greaves (20154) | 92.3 |  |  | 11.0 | 103.3 | 113.1 | 104.6 | 99.5 | 113.7 | 109.9 | 110.7 | set partner |  |
| 44 | Defiler's Mail Greaves (20199) | 92.3 |  |  | 11.0 | 103.3 | 113.1 | 104.6 | 99.5 | 113.7 | 109.9 | 110.7 | set partner |  |
| 45 | Shadowcraft Boots (16711) | 75.5 |  |  | 11.3 | 86.8 | 112.8 | 86.7 | 85.5 | 104.2 | 97.5 | 97.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Defiler's Lizardhide Boots (20167) | 86.1 |  |  | 5.9 | 92.0 | 96.8 | 93.2 | 88.9 | 97.2 | 95.3 | 95.8 | set partner |  |
| 138 | Defias Enforcer's Prowlers (287021) | 73.6 |  |  |  | 73.6 | 73.2 | 74.8 | 71.3 | 72.7 | 73.1 | 73.3 | unvalued: set not in the sim |  |
| 169 | Boots of Elements (16670) | 48.3 |  |  | 2.4 | 50.7 | 57.2 | 51.4 | 47.9 | 55.5 | 55.0 | 55.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 191 | Wildheart Boots (16715) | 34.7 |  |  | 12.6 | 47.3 | 48.3 | 48.2 | 45.2 | 46.0 | 46.7 | 47.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 194 | Dreadmist Sandals (16704) | 43.7 |  |  | 2.4 | 46.2 | 46.6 | 47.2 | 44.4 | 45.9 | 45.4 | 45.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 222 | Devout Sandals (16691) | 26.1 |  |  | 2.4 | 28.5 | 29.0 | 29.2 | 27.3 | 28.0 | 28.1 | 28.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 223 | Stormcloth Boots (10039) | 27.5 |  |  |  | 27.5 | 27.9 | 28.2 | 26.4 | 27.3 | 27.1 | 27.2 | unvalued: set not in the sim |  |
| 227 | Magister's Boots (16682) | 23.0 |  |  | 2.4 | 25.4 | 25.8 | 26.0 | 24.3 | 24.9 | 25.1 | 25.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (35 of 831 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of the Better Half (284716) | 168.5 |  |  |  | 168.5 | 165.1 | 170.3 | 170.3 | 165.3 | 179.8 | 181.1 | top, unvalued: set not in the sim |  |
| 2 | Warden's Signet of Vigilance (275984) | 130.8 |  |  |  | 130.8 | 137.3 | 132.4 | 133.1 | 135.8 | 149.9 | 143.5 | top, guide |  |
| 3 | Watcher's Signet of Vigilance (275980) | 126.7 |  |  |  | 126.7 | 133.2 | 128.1 | 129.1 | 131.6 | 145.8 | 139.4 | top |  |
| 4 | Ring of Violet Diamonds (278921) | 129.4 |  |  |  | 129.4 | 126.2 | 130.6 | 131.5 | 126.5 | 139.2 | 140.4 | top |  |
| 5 | Gloomrunner's Ring (278426) | 60.9 |  |  |  | 60.9 | 140.2 | 59.5 | 61.2 | 73.0 | 70.5 | 69.2 | top | yes |
| 6 | Tracker's Signet of Vigilance (275975) | 121.8 |  |  |  | 121.8 | 127.4 | 123.2 | 124.2 | 125.8 | 139.7 | 134.3 | top |  |
| 7 | Initiate's Signet of Vigilance (275971) | 112.8 |  |  |  | 112.8 | 117.4 | 114.1 | 115.2 | 115.8 | 129.6 | 125.1 | top |  |
| 8 | Don Julio's Band (19325) | 67.8 |  |  |  | 67.8 | 117.3 | 68.3 | 68.7 | 69.7 | 74.8 | 73.5 | top, guide |  |
| 9 | Warden's Signet of Ferocity (275981) | 68.8 |  |  |  | 68.8 | 115.7 | 68.5 | 68.5 | 69.4 | 70.9 | 70.1 | top | yes |
| 10 | Watcher's Signet of Ferocity (275976) | 62.7 |  |  |  | 62.7 | 109.7 | 62.3 | 62.4 | 63.2 | 64.8 | 64.0 | top |  |
| 11 | Cutthroat's Signet (272408) | 50.0 |  |  |  | 50.0 | 105.4 | 48.8 | 50.3 | 62.7 | 59.0 | 58.2 | top, guide |  |
| 12 | Tracker's Signet of Ferocity (275972) | 52.4 |  |  |  | 52.4 | 99.8 | 51.9 | 52.3 | 52.9 | 54.6 | 53.8 | top |  |
| 13 | Band of the Bound Wyrm (278395) | 40.3 |  |  |  | 40.3 | 98.4 | 39.8 | 40.0 | 40.9 | 42.6 | 41.6 | top |  |
| 14 | Initiate's Signet of Ferocity (275968) | 46.3 |  |  |  | 46.3 | 93.8 | 45.7 | 46.2 | 46.8 | 48.5 | 47.7 | top |  |
| 15 | Ring of Last Light (278311) | 83.6 |  |  |  | 83.6 | 83.7 | 85.2 | 84.1 | 85.2 | 88.5 | 88.0 | top |  |
| 16 | Blackstone Ring (17713) | 38.0 |  |  |  | 38.0 | 85.5 | 37.3 | 38.1 | 38.3 | 40.3 | 39.6 | top, guide |  |
| 17 | Ring of Root and Star (278506) | 73.8 |  |  |  | 73.8 | 80.0 | 74.1 | 73.9 | 84.0 | 82.3 | 78.5 | top |  |
| 18 | Venomvessel Ring (280015) | 28.6 |  |  |  | 28.6 | 82.0 | 27.9 | 28.4 | 29.1 | 30.8 | 29.9 | top, guide |  |
| 19 | Myrmidon's Signet (2246) | 75.2 |  |  |  | 75.2 | 77.5 | 75.8 | 74.4 | 81.8 | 78.3 | 78.2 | top, current |  |
| 20 | Nordrassil's Ward (279518) | 70.8 |  |  |  | 70.8 | 78.4 | 71.6 | 70.2 | 77.5 | 80.8 | 73.6 | top |  |
| 21 | Tarnished Elven Ring (18500) | 25.3 |  |  |  | 25.3 | 78.8 | 23.9 | 26.0 | 34.3 | 32.7 | 32.0 | top |  |
| 22 | Legionnaire's Band (19510) | 66.9 |  |  |  | 66.9 | 71.0 | 66.9 | 66.8 | 76.7 | 72.4 | 72.4 | top, current |  |
| 23 | Rune Band of Wizardry (22339) | 22.5 |  |  |  | 22.5 | 70.8 | 21.8 | 22.5 | 22.8 | 24.6 | 23.8 | guide |  |
| 24 | Nighthunt Signet (278547) | 63.1 |  |  |  | 63.1 | 66.6 | 63.5 | 61.9 | 70.1 | 67.4 | 67.5 | top |  |
| 25 | Loop of Lingering Echoes (278433) | 64.1 |  |  |  | 64.1 | 64.0 | 65.3 | 65.2 | 65.6 | 69.3 | 68.9 | top |  |
| 26 | Magma Forged Band (22255) | 55.1 |  |  |  | 55.1 | 60.2 | 55.0 | 55.0 | 65.8 | 61.0 | 60.9 | top |  |
| 27 | Sawyer Family Seal (276333) | 56.3 |  |  |  | 56.3 | 55.8 | 57.6 | 55.4 | 56.4 | 63.4 | 64.7 | top |  |
| 28 | Painweaver Band (13098) | 58.4 |  |  |  | 58.4 | 59.5 | 60.0 | 59.0 | 60.2 | 63.0 | 62.5 | top, guide |  |
| 29 | Innervating Band (18701) | 48.8 |  |  |  | 48.8 | 56.2 | 48.7 | 48.7 | 62.4 | 55.9 | 55.8 | top |  |
| 33 | Band of the Ogre King (18522) | 59.9 |  |  |  | 59.9 | 58.4 | 60.5 | 59.2 | 60.1 | 59.7 | 59.7 | top, guide |  |
| 34 | Band of Flesh (13373) | 57.9 |  |  |  | 57.9 | 59.1 | 58.7 | 56.5 | 60.4 | 58.8 | 58.9 | guide |  |
| 36 | Ezra's Seal of Authenticity (276396) | 51.3 |  |  |  | 51.3 | 56.1 | 51.4 | 51.4 | 58.4 | 59.2 | 53.4 | guide |  |
| 37 | Ring of Feral Hunger (279512) | 58.1 |  |  |  | 58.1 | 56.6 | 58.8 | 57.6 | 58.4 | 58.0 | 58.0 | top |  |
| 38 | Signet of the Soulless Rider (284102) | 35.5 |  |  |  | 35.5 | 58.3 | 35.0 | 35.8 | 35.4 | 37.1 | 36.9 | unvalued: set not in the sim |  |
| 157 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (64 of 116 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 214.7 |  |  | 214.7 | 214.7 | 214.7 | 214.7 | 214.7 | 214.7 | 214.7 | top, current | yes |
| 2 | Adaptive Combat Assistant (272437) | 96.7 | 45.3 |  |  | 142.0 | 140.7 | 143.2 | 144.1 | 139.0 | 152.2 | 153.5 | top, current | yes |
| 3 | Royal Seal of Eldre'Thalas (18466) | 80.8 |  |  |  | 80.8 | 79.6 | 82.7 | 79.9 | 80.6 | 96.7 | 99.7 | top, guide |  |
| 4 | Prism of Duality (278304) | 6.3 |  |  |  | 6.3 | 64.5 | 5.0 | 6.8 | 6.4 | 9.2 | 8.3 | top |  |
| 5 | Smolderweb's Eye (13213) | 5.3 |  |  |  | 5.3 | 53.8 | 4.3 | 5.7 | 5.5 | 7.7 | 6.9 | top, guide |  |
| 6 | Onyxia Blood Talisman (18406) | 31.3 |  |  |  | 31.3 | 44.2 | 30.6 | 29.2 | 40.6 | 52.1 | 40.3 | top |  |
| 7 | Rune of the Guard Captain (19120) | 17.9 |  |  |  | 17.9 | 51.1 | 17.2 | 18.2 | 18.0 | 19.7 | 19.2 | top, guide |  |
| 8 | Heart of Wyrmthalak (22321) | 9.3 | 37.8 |  |  | 47.0 | 47.1 | 47.3 | 44.1 | 43.3 | 47.5 | 48.3 | top, guide |  |
| 9 | Darkmoon Card: Heroism (19287) | 0.0 | 43.1 |  |  | 43.1 | 43.1 | 43.1 | 43.1 | 43.1 | 43.1 | 43.1 | top |  |
| 10 | Seed of Eternity (278208) | 27.7 |  |  |  | 27.7 | 37.4 | 27.7 | 28.9 | 37.1 | 40.5 | 31.2 | top |  |
| 11 | Behemoth Bones (280065) | 34.5 |  |  |  | 34.5 | 32.8 | 34.6 | 34.6 | 34.6 | 34.8 | 34.9 | top, guide |  |
| 12 | Hand of Justice (11815) | 12.2 | 21.1 |  |  | 33.3 | 32.7 | 33.3 | 33.3 | 33.3 | 33.4 | 33.4 | top, guide |  |
| 13 | Blackhand's Breadth (13965) | 27.6 |  |  |  | 27.6 | 29.3 | 28.7 | 28.6 | 29.0 | 32.5 | 32.0 | top, guide |  |
| 14 | Mark of the Chosen (17774) | 0.0 | 31.4 |  |  | 31.4 | 31.4 | 31.4 | 31.4 | 31.4 | 31.4 | 31.4 | top |  |
| 15 | Darkmoon Card: Maelstrom (19289) | 0.0 | 30.9 |  |  | 30.9 | 30.9 | 30.9 | 30.9 | 30.9 | 30.9 | 30.9 | top, guide |  |
| 16 | Counterattack Lodestone (18537) | 30.5 |  |  |  | 30.5 | 28.9 | 30.5 | 30.5 | 30.5 | 30.7 | 30.8 | top, guide |  |
| 17 | The Hanging Thread (278939) | 30.5 |  |  |  | 30.5 | 28.9 | 30.5 | 30.5 | 30.5 | 30.7 | 30.8 | top |  |
| 18 | Frostwolf Insignia Rank 6 (17909) | 12.7 |  |  |  | 12.7 | 24.3 | 11.3 | 13.6 | 28.9 | 29.6 | 17.5 | top, unvalued: unmodelled use |  |
| 19 | Scalding Flamehoof (280074) | 25.7 |  |  |  | 25.7 | 27.3 | 25.8 | 25.6 | 29.4 | 27.7 | 27.7 | top, guide |  |
| 20 | Cannonball Runner (13382) | 2.6 |  |  |  | 2.6 | 26.9 | 2.1 | 2.8 | 2.7 | 3.8 | 3.5 | top, guide: unmodelled use |  |
| 21 | Lucky Shovelnose Tuft (280060) | 25.9 |  |  |  | 25.9 | 24.7 | 25.9 | 25.9 | 25.7 | 26.2 | 26.2 | top |  |
| 22 | Defender's Grip Stabilizer (272440) | 9.1 |  |  |  | 9.1 | 21.6 | 8.4 | 11.4 | 20.8 | 26.2 | 14.3 | top, guide |  |
| 23 | Defiler's Talisman (20072) | 24.9 |  |  |  | 24.9 | 24.9 | 25.5 | 24.2 | 25.3 | 24.4 | 24.3 | top, unvalued: unmodelled use |  |
| 24 | Shen'dralar Relic (277559) | 23.7 |  |  |  | 23.7 | 23.7 | 24.3 | 21.6 | 22.2 | 23.6 | 23.9 | top |  |
| 25 | Relentless Raider's Seal (272060) | 23.6 |  |  |  | 23.6 | 23.6 | 24.2 | 22.1 | 22.9 | 23.4 | 23.5 | top |  |
| 26 | Vigilance Charm (18370) | 23.5 |  |  |  | 23.5 | 22.4 | 23.5 | 23.6 | 23.4 | 23.8 | 23.9 | top |  |
| 28 | Defiler's Talisman (21115) | 20.7 |  |  |  | 20.7 | 20.8 | 21.2 | 20.2 | 21.1 | 20.3 | 20.2 | unvalued: unmodelled use |  |
| 33 | The Lion Horn of Stormwind (14557) | 5.6 |  |  |  | 5.6 | 13.3 | 5.2 | 7.0 | 12.8 | 16.1 | 8.8 | guide |  |
| 34 | Smotts' Compass (4130) | 6.4 |  |  |  | 6.4 | 12.1 | 5.7 | 6.8 | 14.5 | 14.8 | 8.8 | guide |  |
| 35 | Mark of Tyranny (13966) | 6.4 |  |  |  | 6.4 | 12.1 | 5.7 | 6.8 | 14.5 | 14.8 | 8.8 | guide |  |
| 36 | Frostwolf Insignia Rank 3 (17906) | 6.4 |  |  |  | 6.4 | 12.1 | 5.7 | 6.8 | 14.5 | 14.8 | 8.8 | unvalued: unmodelled use |  |
| 37 | Frostwolf Insignia Rank 4 (17907) | 6.4 |  |  |  | 6.4 | 12.1 | 5.7 | 6.8 | 14.5 | 14.8 | 8.8 | unvalued: unmodelled use |  |
| 38 | Frostwolf Insignia Rank 5 (17908) | 6.4 |  |  |  | 6.4 | 12.1 | 5.7 | 6.8 | 14.5 | 14.8 | 8.8 | unvalued: unmodelled use |  |
| 39 | Arena Grand Master (19024) | 6.4 |  |  |  | 6.4 | 12.1 | 5.7 | 6.8 | 14.5 | 14.8 | 8.8 | guide: unmodelled use |  |
| 40 | Hyper-Radiant Flame Reflector (18638) | 12.9 |  |  |  | 12.9 | 12.9 | 13.2 | 8.8 | 7.6 | 13.5 | 14.6 | unvalued: unmodelled use |  |
| 41 | Force of Will (11810) | 2.8 | 6.5 |  |  | 9.3 | 13.1 | 9.1 | 10.0 | 12.9 | 14.6 | 10.9 | guide |  |
| 44 | Glimmering Mithril Insignia (10418) | 11.4 |  |  |  | 11.4 | 12.3 | 11.8 | 10.1 | 10.0 | 11.3 | 11.7 | unvalued: unmodelled use |  |
| 54 | Infernal Lasso (219345) | 1.7 |  |  |  | 1.7 | 1.6 | 1.7 | 1.7 | 1.7 | 1.7 | 1.7 | unvalued: unmodelled use |  |
| 63 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.2 | 0.1 | 0.4 | 0.1 | 0.0 | unvalued: unmodelled use |  |
| 65 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (46 of 756 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Alcor's Sunrazor (14555) | 7.1 | 29.8 |  |  | 37.0 | 37.0 | 37.2 | 34.7 | 34.1 | 37.3 | 37.9 | top, current | yes |
| 2 | Secare'alas, Edge of Shattering Skies (278461) | 21.8 |  | -45.3 |  | -23.4 | 25.1 | -24.1 | -23.5 | -23.1 | -21.4 | -22.2 | top |  |
| 3 | Scarlet Kris (5267) | 40.8 |  | -50.0 |  | -9.1 | -4.2 | -9.0 | -9.4 | 0.1 | -4.6 | -4.7 | top |  |
| 4 | Pip's Skinner (12709) | 20.3 |  | -25.2 |  | -4.9 | -5.9 | -4.8 | -4.8 | -4.8 | -4.7 | -4.7 | top |  |
| 5 | Flurry Axe (871) | 0.0 | 86.6 | -96.1 |  | -9.5 | -9.5 | -9.5 | -9.5 | -9.5 | -9.5 | -9.5 | top |  |
| 6 | Eskhandar's Right Claw (18203) | 0.0 | 41.8 | -61.8 | 8.7 | -11.4 | -11.4 | -11.4 | -11.4 | -11.4 | -11.4 | -11.4 | top |  |
| 7 | Bonescraper (13368) | 30.5 |  | -43.3 |  | -12.8 | -14.3 | -12.8 | -12.8 | -12.8 | -12.6 | -12.5 | top |  |
| 8 | Dark Whisper Blade (20720) | 16.4 |  | -35.9 |  | -19.5 | -19.7 | -19.2 | -19.8 | -19.3 | -19.7 | -19.8 | top |  |
| 9 | King Mosh's Tooth (286613) | 35.3 |  | -68.2 |  | -32.9 | -28.2 | -33.3 | -32.6 | -23.2 | -27.3 | -27.4 | top |  |
| 10 | Frightalon (14024) | 20.3 |  | -47.2 |  | -26.9 | -27.9 | -26.8 | -26.8 | -26.8 | -26.7 | -26.7 | top |  |
| 11 | Felstriker (12590) | 0.0 | 46.6 | -79.3 |  | -32.7 | -32.7 | -32.7 | -32.7 | -32.7 | -32.7 | -32.7 | top, guide |  |
| 12 | Lefty's Brass Knuckle (22317) | 42.9 |  | -86.4 |  | -43.5 | -38.4 | -43.9 | -43.1 | -33.0 | -37.3 | -37.3 | top |  |
| 13 | Iceblade Hacker (13952) | 0.0 | 235.7 | -269.4 |  | -33.7 | -33.7 | -33.7 | -33.7 | -33.7 | -33.7 | -33.7 | top, guide |  |
| 14 | Dire Nail of the Bear (10828, suffix 1199) | 33.3 |  | -74.2 |  | -40.9 | -41.7 | -40.5 | -41.2 | -40.8 | -40.9 | -41.0 | top |  |
| 14 | Dire Nail of the Tiger (10828, suffix 689) | 32.9 |  | -74.2 |  | -41.4 | -38.8 | -41.6 | -41.1 | -35.2 | -37.6 | -37.6 | top |  |
| 14 | Dire Nail of the Tiger (10828, suffix 688) | 32.5 |  | -74.2 |  | -41.7 | -38.5 | -41.9 | -41.4 | -34.7 | -37.5 | -37.5 | top |  |
| 15 | Darrowspike (13984) | 0.0 | 25.3 | -63.6 |  | -38.3 | -38.3 | -38.3 | -38.3 | -38.3 | -38.3 | -38.3 | top |  |
| 16 | Scout's Blade (19542) | 36.5 |  | -87.4 |  | -50.9 | -44.5 | -51.1 | -50.9 | -39.2 | -44.7 | -44.7 | top |  |
| 17 | Shadowblade (2163) | 15.3 | 26.2 | -134.5 |  | -93.0 | -42.0 | -94.2 | -92.4 | -88.4 | -88.1 | -88.8 | top |  |
| 18 | Bone Slicing Hatchet (18737) | 36.5 |  | -92.3 |  | -55.8 | -49.4 | -56.0 | -55.7 | -44.1 | -49.6 | -49.6 | top |  |
| 19 | Tunnelweb Pincer (280085) | 42.5 |  | -95.2 |  | -52.7 | -48.5 | -52.1 | -52.5 | -45.6 | -47.5 | -47.8 | top |  |
| 20 | Tooth of the Matriarch (280021) | 33.9 |  | -89.3 |  | -55.5 | -49.7 | -55.1 | -54.6 | -45.7 | -48.0 | -48.3 | top |  |
| 21 | Julie's Dagger (6660) | 0.0 |  | -49.9 |  | -49.9 | -49.9 | -49.9 | -49.9 | -49.9 | -49.9 | -49.9 | top, unvalued: unmodelled chance on hit |  |
| 22 | Greenhammer (279261) | 46.2 |  | -150.3 |  | -104.1 | -51.6 | -104.8 | -104.1 | -96.5 | -98.2 | -99.0 | guide |  |
| 23 | Hookfang Shanker (11635) | 0.0 | 14.9 | -70.4 |  | -55.5 | -55.5 | -55.5 | -55.5 | -55.5 | -55.5 | -55.5 | top |  |
| 26 | Ironwood Blade (279259) | 48.9 |  | -159.6 |  | -110.7 | -63.0 | -111.1 | -110.9 | -110.3 | -108.5 | -109.3 | guide |  |
| 29 | Quel'Serrar (18348) | 22.8 | 26.3 | -120.4 |  | -71.3 | -71.3 | -70.8 | -71.9 | -70.9 | -71.7 | -71.8 | guide |  |
| 31 | Mirah's Song (15806) | 39.2 |  | -119.1 |  | -79.9 | -76.4 | -80.2 | -79.6 | -72.0 | -75.1 | -75.1 | guide |  |
| 32 | Talon of Tor'Rel (280012) | 26.6 |  | -101.5 |  | -74.9 | -75.7 | -74.6 | -75.1 | -74.7 | -74.9 | -75.0 | guide |  |
| 34 | Enchanted Azsharite Felbane Dagger (10697) | 18.3 |  | -94.1 |  | -75.8 | -76.7 | -75.8 | -75.8 | -75.8 | -75.7 | -75.6 | unvalued: unmodelled use |  |
| 41 | Scaleguard Scimitar (280022) | 63.1 |  | -152.4 |  | -89.3 | -90.4 | -88.2 | -90.1 | -89.2 | -83.2 | -82.0 | guide |  |
| 49 | Silent Fang (13953) | 0.0 |  | -88.6 |  | -88.6 | -88.6 | -88.6 | -88.6 | -88.6 | -88.6 | -88.6 | unvalued: unmodelled chance on hit |  |
| 52 | Ironfoe (11684) | 0.0 | 114.7 | -205.8 |  | -91.0 | -91.0 | -91.0 | -91.0 | -91.0 | -91.0 | -91.0 | guide |  |
| 104 | Cinderedge Crescent (280029) | 48.7 |  | -196.7 |  | -147.9 | -147.7 | -146.9 | -147.9 | -146.8 | -145.8 | -146.1 | guide |  |
| 108 | Fist of Stone (17733) | 22.8 |  | -171.4 |  | -148.6 | -148.6 | -148.1 | -149.2 | -148.2 | -149.1 | -149.2 | unvalued: unmodelled chance on hit |  |
| 112 | Hurd Smasher (13198) | 0.0 |  | -150.2 |  | -150.2 | -150.2 | -150.2 | -150.2 | -150.2 | -150.2 | -150.2 | unvalued: unmodelled chance on hit |  |
| 128 | Fist of Stone (17943) | 4.6 |  | -172.5 |  | -168.0 | -167.6 | -167.8 | -168.5 | -168.5 | -168.0 | -167.8 | unvalued: unmodelled chance on hit |  |
| 133 | Thrash Blade (17705) | 0.0 | 87.2 | -256.2 |  | -169.0 | -169.0 | -169.0 | -169.0 | -169.0 | -169.0 | -169.0 | guide |  |
| 134 | Blade of Senseless Slaughter (284101) | 44.3 |  | -217.6 |  | -173.4 | -172.6 | -173.2 | -173.5 | -169.8 | -171.2 | -171.2 | unvalued: set not in the sim |  |
| 139 | Krol Blade (2244) | 54.4 |  | -231.7 |  | -177.3 | -176.3 | -175.9 | -176.5 | -175.7 | -172.4 | -172.9 | guide |  |
| 164 | Dal'Rend's Sacred Charge (12940) | 37.0 |  | -229.0 |  | -192.0 | -190.8 | -190.9 | -191.0 | -190.6 | -187.0 | -187.5 | guide |  |
| 165 | Jang'thraze the Protector (9380) | 0.0 |  | -189.0 |  | -189.0 | -189.0 | -189.0 | -189.0 | -189.0 | -189.0 | -189.0 | unvalued: unmodelled use, chance on hit |  |
| 166 | Jang'thraze the Protector (11086) | 0.0 |  | -189.0 |  | -189.0 | -189.0 | -189.0 | -189.0 | -189.0 | -189.0 | -189.0 | unvalued: unmodelled use, chance on hit |  |
| 174 | Fist of the Damned (10804) | 1.4 |  | -199.4 |  | -198.0 | -196.1 | -198.1 | -197.7 | -196.2 | -195.4 | -197.2 | unvalued: unmodelled chance on hit |  |
| 214 | Serenity (12781) | 0.0 |  | -242.5 |  | -242.5 | -242.5 | -242.5 | -242.5 | -242.5 | -242.5 | -242.5 | unvalued: unmodelled chance on hit |  |
| 216 | Demonfork (12621) | 0.0 |  | -244.6 |  | -244.6 | -244.6 | -244.6 | -244.6 | -244.6 | -244.6 | -244.6 | unvalued: unmodelled chance on hit |  |

## offhand (33 of 1097 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Immovable Object (19321) | 467.6 |  |  |  | 467.6 | 486.1 | 480.8 | 434.7 | 435.7 | 499.6 | 515.2 | top, current | yes |
| 2 | Evergreen Shield (279262) | 461.9 |  |  |  | 461.9 | 484.4 | 475.8 | 428.3 | 429.6 | 486.9 | 500.5 | top, guide |  |
| 3 | Barrow Bastion (278992) | 441.2 |  |  |  | 441.2 | 473.6 | 453.0 | 408.2 | 421.2 | 477.7 | 480.1 | top |  |
| 4 | Crystalline Rampart (278658) | 434.9 |  |  |  | 434.9 | 479.8 | 447.0 | 400.6 | 401.1 | 456.3 | 470.0 | top |  |
| 5 | Intricately Runed Shield (18696) | 426.3 |  |  |  | 426.3 | 443.2 | 438.3 | 396.1 | 396.6 | 456.6 | 471.2 | top, guide |  |
| 6 | Barrier Shield (18499) | 417.4 |  |  |  | 417.4 | 443.4 | 427.3 | 378.4 | 387.1 | 451.5 | 453.8 | top, guide |  |
| 7 | Petrified Bark Shield (18352) | 404.8 |  |  |  | 404.8 | 421.5 | 416.5 | 375.5 | 375.6 | 435.6 | 450.0 | top |  |
| 8 | Bulwark of Lost Seasons (278216) | 407.9 |  |  |  | 407.9 | 440.3 | 419.2 | 376.3 | 384.4 | 444.5 | 447.6 | top |  |
| 9 | Avalanchion's Stony Hide (18673) | 402.0 |  |  |  | 402.0 | 419.0 | 413.5 | 372.6 | 373.7 | 425.7 | 438.8 | top, guide |  |
| 10 | Bloodfur Bulwark (280063) | 406.6 |  |  |  | 406.6 | 432.4 | 416.3 | 368.1 | 377.7 | 435.6 | 436.6 | top, guide |  |
| 11 | Dreadguard's Protector (18756) | 399.2 |  |  |  | 399.2 | 415.1 | 409.8 | 370.0 | 369.7 | 418.0 | 430.4 | top, guide |  |
| 12 | Blackskull Shield (1169) | 394.8 |  |  |  | 394.8 | 409.8 | 405.1 | 370.7 | 366.0 | 417.9 | 429.4 | top, guide |  |
| 13 | Observer's Shield (18485) | 360.0 |  |  |  | 360.0 | 426.1 | 369.4 | 331.4 | 331.2 | 380.1 | 391.3 | top, guide |  |
| 14 | Fatebound Buckler (279831) | 387.5 |  |  |  | 387.5 | 404.7 | 397.6 | 360.8 | 365.5 | 412.2 | 424.3 | top |  |
| 15 | Raptorscale Bulwark (280014) | 385.8 |  |  |  | 385.8 | 405.7 | 396.0 | 357.7 | 361.6 | 410.8 | 419.8 | top |  |
| 16 | Draconian Deflector (12602) | 380.1 |  |  |  | 380.1 | 407.8 | 390.6 | 350.2 | 357.1 | 412.3 | 416.0 | top, guide |  |
| 17 | Skullflame Shield (1168) | 371.7 | 7.8 |  |  | 379.5 | 398.6 | 390.6 | 346.4 | 345.3 | 398.8 | 412.3 | top |  |
| 18 | Triumphant Shield of the Bear (15687, suffix 1209) | 375.9 |  |  |  | 375.9 | 391.3 | 386.1 | 348.2 | 348.6 | 393.9 | 405.4 | top |  |
| 18 | Triumphant Shield of the Tiger (15687, suffix 699) | 375.2 |  |  |  | 375.2 | 396.0 | 384.5 | 348.5 | 357.3 | 399.1 | 410.7 | top |  |
| 19 | Masterwork Shield of Blocking (10271, suffix 1677) | 373.3 |  |  |  | 373.3 | 406.6 | 379.7 | 327.8 | 345.0 | 398.6 | 385.6 | top |  |
| 19 | Masterwork Shield of the Tiger (10271, suffix 697) | 372.8 |  |  |  | 372.8 | 393.7 | 382.2 | 346.1 | 354.9 | 396.7 | 408.3 | top |  |
| 20 | Hyperion Shield of Blocking (10367, suffix 1678) | 373.3 |  |  |  | 373.3 | 406.6 | 379.7 | 327.8 | 345.0 | 398.6 | 385.6 | top |  |
| 20 | Hyperion Shield of the Bear (10367, suffix 1208) | 373.8 |  |  |  | 373.8 | 389.2 | 384.0 | 346.2 | 346.5 | 391.8 | 403.4 | top |  |
| 20 | Hyperion Shield of the Tiger (10367, suffix 697) | 372.8 |  |  |  | 372.8 | 393.7 | 382.2 | 346.1 | 354.9 | 396.7 | 408.3 | top |  |
| 20 | Hyperion Shield of the Tiger (10367, suffix 698) | 373.2 |  |  |  | 373.2 | 393.5 | 382.5 | 346.4 | 354.4 | 396.6 | 408.2 | top |  |
| 21 | Exalted Shield of Blocking (14982, suffix 1678) | 373.3 |  |  |  | 373.3 | 406.6 | 379.7 | 327.8 | 345.0 | 398.6 | 385.6 | top |  |
| 21 | Exalted Shield of the Bear (14982, suffix 1208) | 373.8 |  |  |  | 373.8 | 389.2 | 384.0 | 346.2 | 346.5 | 391.8 | 403.4 | top |  |
| 21 | Exalted Shield of the Tiger (14982, suffix 698) | 373.2 |  |  |  | 373.2 | 393.5 | 382.5 | 346.4 | 354.4 | 396.6 | 408.2 | top |  |
| 21 | Exalted Shield of the Tiger (14982, suffix 697) | 372.8 |  |  |  | 372.8 | 393.7 | 382.2 | 346.1 | 354.9 | 396.7 | 408.3 | top |  |
| 22 | Sacred Protector (16998) | 377.6 |  |  |  | 377.6 | 395.6 | 388.7 | 347.7 | 348.6 | 395.5 | 407.7 | top |  |
| 25 | Mercurial Guard of Blocking (10158, suffix 1677) | 367.3 |  |  |  | 367.3 | 400.4 | 373.5 | 322.2 | 339.4 | 392.1 | 378.9 | top |  |
| 25 | Mercurial Guard of the Tiger (10158, suffix 697) | 366.8 |  |  |  | 366.8 | 387.5 | 376.0 | 340.5 | 349.3 | 390.2 | 401.6 | top |  |
| 26 | Crest of Retribution (13375) | 374.8 |  |  |  | 374.8 | 396.0 | 383.9 | 341.2 | 345.8 | 395.3 | 399.9 | top |  |

## ranged (28 of 332 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 31.9 |  |  |  | 31.9 | 79.7 | 31.1 | 32.0 | 32.2 | 34.2 | 33.4 | top | yes |
| 2 | Wraithfang Knives (278260) | 29.9 |  |  |  | 29.9 | 78.0 | 29.2 | 30.0 | 30.3 | 32.1 | 31.3 | top |  |
| 3 | Satyr's Bow (18323) | 9.3 |  |  |  | 9.3 | 57.6 | 8.3 | 9.7 | 9.4 | 11.7 | 11.0 | top, guide |  |
| 4 | Blackcrow (12651) | 10.8 |  |  |  | 10.8 | 55.9 | 9.7 | 11.2 | 13.5 | 14.4 | 13.7 | top, guide |  |
| 5 | Deep Jungle Rifle (280020) | 27.2 |  |  |  | 27.2 | 50.8 | 26.9 | 27.2 | 27.4 | 28.3 | 27.9 | top, guide |  |
| 6 | Bloodseeker (19107) | 32.9 |  |  |  | 32.9 | 35.4 | 32.6 | 33.1 | 39.0 | 36.6 | 36.6 | top, guide |  |
| 7 | Eaglehorn Long Bow (13023) | 28.4 |  |  |  | 28.4 | 33.3 | 28.2 | 28.4 | 37.4 | 33.2 | 33.1 | top |  |
| 8 | Precisely Calibrated Boomstick (2100) | 27.8 |  |  |  | 27.8 | 32.1 | 28.2 | 28.6 | 34.8 | 33.8 | 33.5 | top, guide |  |
| 9 | Heartseeking Crossbow (13040) | 26.4 |  |  |  | 26.4 | 30.8 | 26.3 | 26.4 | 34.5 | 30.7 | 30.6 | top |  |
| 10 | Carapace Spine Crossbow (18738) | 28.7 |  |  |  | 28.7 | 31.2 | 29.0 | 28.3 | 33.4 | 30.8 | 30.7 | top, current |  |
| 11 | Archstrike Bow of the Beast (15289, suffix 990031) | 29.6 |  |  |  | 29.6 | 31.3 | 29.8 | 29.3 | 33.3 | 31.4 | 31.3 | top |  |
| 12 | Hawkeye Bow of the Beast (15296, suffix 990031) | 29.6 |  |  |  | 29.6 | 31.3 | 29.8 | 29.3 | 33.3 | 31.4 | 31.3 | top |  |
| 13 | Outrider's Bow (19558) | 28.8 |  |  |  | 28.8 | 30.8 | 29.1 | 28.3 | 32.6 | 30.3 | 30.2 | top |  |
| 14 | Truesight Rifle (280083) | 30.2 |  |  |  | 30.2 | 30.7 | 31.0 | 30.5 | 31.1 | 32.6 | 32.3 | top, guide |  |
| 15 | Gorewood Bow (16996) | 29.4 |  |  |  | 29.4 | 30.7 | 29.7 | 29.0 | 32.3 | 30.6 | 30.5 | top, guide |  |
| 16 | Ancient Bone Bow (18680) | 22.1 |  |  |  | 22.1 | 27.5 | 21.7 | 22.4 | 31.8 | 27.6 | 27.5 | top |  |
| 17 | Assassin's Throwing Axe (21135) | 22.1 |  |  |  | 22.1 | 27.5 | 21.7 | 22.4 | 31.8 | 27.6 | 27.5 | top |  |
| 18 | Escape Plan (287026) | 22.1 |  |  |  | 22.1 | 27.5 | 21.7 | 22.4 | 31.8 | 27.6 | 27.5 | top |  |
| 19 | Gryphonwing Long Bow (13022) | 24.4 |  |  |  | 24.4 | 28.3 | 24.3 | 24.4 | 31.6 | 28.2 | 28.1 | top |  |
| 20 | Ankle Slicers (284587) | 30.9 |  |  |  | 30.9 | 30.3 | 31.3 | 30.4 | 31.2 | 30.6 | 30.5 | top |  |
| 21 | Guttbuster (13139) | 23.1 |  |  |  | 23.1 | 26.7 | 22.9 | 23.4 | 30.2 | 27.2 | 27.2 | top |  |
| 22 | Starlight Throwing Knives (278540) | 24.0 |  |  |  | 24.0 | 26.8 | 23.7 | 24.7 | 27.4 | 29.5 | 25.9 | top |  |
| 23 | Willey's Portable Howitzer (13380) | 28.8 |  |  |  | 28.8 | 28.3 | 29.3 | 28.3 | 29.1 | 28.5 | 28.5 | top |  |
| 24 | Crystal Slugthrower (20722) | 28.6 |  |  |  | 28.6 | 27.6 | 28.8 | 28.4 | 28.8 | 28.6 | 28.6 | top |  |
| 25 | Blasthorn Bow of the Bandit (15288, suffix 990192) | 25.6 |  |  |  | 25.6 | 26.7 | 25.8 | 25.3 | 28.4 | 26.9 | 26.8 | top |  |
| 26 | Burnside Rifle of the Bandit (15324, suffix 990192) | 25.6 |  |  |  | 25.6 | 26.7 | 25.8 | 25.3 | 28.4 | 26.9 | 26.8 | top |  |
| 27 | Sharpshooter Harquebus of the Bandit (15325, suffix 990192) | 25.6 |  |  |  | 25.6 | 26.7 | 25.8 | 25.3 | 28.4 | 26.9 | 26.8 | top |  |
| 29 | Burstshot Harquebus (13248) | 26.7 |  |  |  | 26.7 | 26.3 | 27.1 | 26.3 | 27.0 | 26.5 | 26.4 | top |  |

