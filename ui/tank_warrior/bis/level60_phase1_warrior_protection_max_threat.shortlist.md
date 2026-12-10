# Shortlist: warrior_protection_max_threat

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `78ee618ee533d9dc8ea7`, in 4m21s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 312.0 (below 440 Defense), miss+dodge+parry+block 44.5% (below uncrushable).

Final set: hit 8.2% (above 8% hit), Defense 312.0 (below 440 Defense), miss+dodge+parry+block 43.5% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 74.9565, Crit 31.0771, Parry 8.4381, Dodge 4.3390, Hit 3.0788, Strength 2.6990
- below 8% hit: Expertise 61.8767, Hit 55.6696, Crit 28.7362, Parry 8.8431, Dodge 5.9363, Strength 2.5863
- above 8% hit: Expertise 74.9888, Crit 31.0775, Parry 8.7863, Dodge 4.5698, Hit 4.3621, Strength 2.6993
- below 440 Defense: Expertise 65.4018, Crit 31.2493, Dodge -3.2956, Strength 2.7053, Hit 2.5814, Block 2.1186
- above 440 Defense: Expertise 70.2843, Crit 32.2896, Parry 8.8870, Dodge 5.8953, Hit 2.8466, Block 2.8068
- below uncrushable: Expertise 71.7903, Crit 30.3604, Parry 3.3368, Hit 2.8882, Strength 2.7358, Block 2.4716
- above uncrushable: Expertise 73.0176, Crit 30.7758, Hit 3.1018, Strength 2.7451, BlockValue 2.4322, Dodge -2.2379

## head (41 of 2020 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 160.4 |  |  |  | 160.4 | 253.7 | 162.9 | 148.9 | 152.8 | 151.0 | 153.4 | top, current | yes |
| 2 | Helm of the Unbreakable (278315) | 252.1 |  |  |  | 252.1 | 220.0 | 252.4 | 215.7 | 233.5 | 230.3 | 228.6 | top |  |
| 3 | Greathelm of Glory (280910) | 230.7 |  |  | 2.1 | 232.8 | 204.2 | 233.2 | 195.9 | 215.5 | 209.3 | 205.5 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 4 | Helm of Glory (280904) | 184.3 |  |  | 15.5 | 199.8 | 184.4 | 199.8 | 185.8 | 188.8 | 188.0 | 189.6 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 5 | Greathelm of the Colossus (278258) | 153.3 |  |  |  | 153.3 | 194.7 | 154.5 | 136.9 | 138.9 | 142.2 | 144.0 | top |  |
| 6 | Stalwart Helm (250599) | 90.6 |  |  |  | 90.6 | 188.8 | 93.2 | 78.7 | 80.6 | 82.4 | 83.8 | top |  |
| 7 | Roostkeeper's Visage (278273) | 187.3 |  |  |  | 187.3 | 165.9 | 187.7 | 162.7 | 178.6 | 171.9 | 167.6 | top |  |
| 8 | Helm of the Executioner (22411) | 119.1 |  |  |  | 119.1 | 186.8 | 121.0 | 105.3 | 107.6 | 108.0 | 109.3 | top, guide |  |
| 9 | Crown of Heroism (226860) | 168.0 |  |  | 13.6 | 181.6 | 166.0 | 181.7 | 167.5 | 170.7 | 168.8 | 170.3 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Crown of the Blackmaw (278960) | 175.2 |  |  |  | 175.2 | 160.8 | 175.5 | 154.6 | 164.6 | 157.8 | 155.6 | top |  |
| 11 | Mask of the Unforgiven (13404) | 69.7 |  |  |  | 69.7 | 169.2 | 72.5 | 59.4 | 67.9 | 61.2 | 58.7 | top, guide |  |
| 12 | Moon Guard Warhelm (278524) | 168.0 |  |  |  | 168.0 | 154.4 | 168.0 | 159.3 | 162.3 | 159.5 | 160.7 | top |  |
| 13 | Helm of Wrath (16963) | 163.5 |  |  |  | 163.5 | 148.0 | 163.9 | 135.4 | 149.6 | 141.3 | 136.2 | top, unvalued: Battlegear of Wrath: 3 piece bonus not modelled |  |
| 14 | Helm of the Empty Vessel (278432) | 158.4 |  |  |  | 158.4 | 145.8 | 158.8 | 139.6 | 147.8 | 142.9 | 142.1 | top |  |
| 15 | Faceguard of Heroism (226869) | 144.1 |  |  | 13.6 | 157.8 | 144.7 | 158.1 | 135.0 | 146.5 | 139.9 | 135.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Mask of Festering Madness (278237) | 100.8 |  |  |  | 100.8 | 157.4 | 103.2 | 83.9 | 99.4 | 85.7 | 81.9 | top |  |
| 17 | Scarlet Executioner's Guise (284086) | 80.3 |  |  |  | 80.3 | 155.1 | 82.2 | 76.9 | 77.4 | 78.8 | 79.6 | top |  |
| 18 | Helm of Valor (16731) | 137.3 |  |  | 15.4 | 152.7 | 140.5 | 153.0 | 135.8 | 142.5 | 138.3 | 137.8 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Defias Enforcer's Mask (287019) | 147.6 |  |  |  | 147.6 | 127.9 | 147.7 | 133.3 | 139.1 | 139.8 | 141.3 | top, guide: set not in the sim |  |
| 20 | Outlaw's Collar (279253) | 144.7 |  |  |  | 144.7 | 133.0 | 145.4 | 129.9 | 143.8 | 129.4 | 126.9 | top, guide |  |
| 21 | Eye of Rend (12587) | 123.9 |  |  |  | 123.9 | 140.3 | 124.6 | 119.2 | 121.6 | 118.6 | 119.6 | top |  |
| 22 | Mask of the Dreadmother (278936) | 136.0 |  |  |  | 136.0 | 127.5 | 136.8 | 115.4 | 134.0 | 119.7 | 112.1 | top |  |
| 23 | Crown of Tyranny (13359) | 136.0 |  |  |  | 136.0 | 123.9 | 136.1 | 127.4 | 129.9 | 127.4 | 128.3 | top |  |
| 24 | Warbear Helm (252485) | 135.1 |  |  |  | 135.1 | 124.7 | 135.6 | 122.8 | 131.3 | 123.7 | 121.8 | top |  |
| 25 | Helm of Narv (2245) | 130.4 |  |  |  | 130.4 | 119.6 | 131.0 | 113.5 | 124.7 | 115.1 | 112.7 | top |  |
| 26 | Exalted Helmet of the Tiger (14979, suffix 723) | 126.7 |  |  |  | 126.7 | 119.6 | 127.3 | 109.8 | 120.8 | 113.8 | 111.8 | top |  |
| 27 | Ancient Giant's Gaze (284270) | 124.6 |  |  |  | 124.6 | 113.6 | 124.6 | 111.4 | 113.2 | 114.3 | 115.4 | top |  |
| 28 | Lightforge Helm (16727) | 120.7 |  |  | 3.0 | 123.7 | 113.1 | 123.9 | 108.4 | 113.9 | 111.1 | 110.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Imperial Plate Helm (12427) | 108.0 |  |  | 15.3 | 123.3 | 113.6 | 123.3 | 112.5 | 114.0 | 114.6 | 115.5 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 39 | Enchanted Thorium Helm (12620) | 114.2 |  |  |  | 114.2 | 103.7 | 114.5 | 93.0 | 104.3 | 97.8 | 93.6 | guide |  |
| 45 | Shadowcraft Cap (16707) | 95.1 |  |  | 13.2 | 108.3 | 101.9 | 109.0 | 95.4 | 106.7 | 96.6 | 93.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Beaststalker's Cap (16677) | 90.9 |  |  | 13.2 | 104.1 | 96.9 | 104.8 | 88.1 | 100.0 | 89.9 | 87.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Savage Gladiator Helm (11729) | 103.6 |  |  |  | 103.6 | 94.7 | 104.0 | 90.5 | 98.2 | 91.8 | 90.4 | unvalued: set not in the sim |  |
| 66 | Blessed Plate Helm (250593) | 80.5 |  |  | 17.7 | 98.2 | 91.0 | 98.2 | 88.4 | 89.7 | 90.7 | 91.6 | set partner |  |
| 121 | Coif of Elements (16667) | 63.0 |  |  | 3.0 | 66.0 | 59.8 | 66.1 | 58.8 | 59.8 | 59.9 | 60.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 132 | Wildheart Cowl (16720) | 42.5 |  |  | 14.5 | 57.0 | 52.9 | 57.0 | 53.1 | 53.7 | 53.6 | 53.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Dreadmist Mask (16698) | 30.0 |  |  | 3.0 | 33.0 | 29.2 | 33.1 | 29.9 | 30.5 | 29.6 | 29.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Devout Crown (16693) | 25.6 |  |  | 3.0 | 28.6 | 25.3 | 28.7 | 25.7 | 26.2 | 25.5 | 25.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 191 | Magister's Crown (16686) | 22.2 |  |  | 3.0 | 25.2 | 22.4 | 25.3 | 22.7 | 23.1 | 22.6 | 22.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 223 | Twilight Cultist Cowl (20408) | 4.9 |  |  |  | 4.9 | 4.3 | 4.8 | 3.6 | 3.8 | 3.9 | 4.0 | unvalued: set not in the sim |  |
| 226 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (31 of 529 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Great Bear's Mark (278323) | 131.9 |  |  |  | 131.9 | 114.8 | 132.1 | 116.1 | 126.5 | 123.9 | 122.3 | top |  |
| 2 | Gorget of Remorse (278475) | 100.8 |  |  |  | 100.8 | 116.1 | 101.5 | 94.3 | 97.1 | 97.7 | 98.5 | top | yes |
| 3 | Onyxia Tooth Pendant (18404) | 64.0 |  |  |  | 64.0 | 109.9 | 65.5 | 57.2 | 62.9 | 56.8 | 56.8 | top |  |
| 4 | Skywarden Pendant (278298) | 43.0 |  |  |  | 43.0 | 93.3 | 44.8 | 36.3 | 43.6 | 36.9 | 35.0 | top |  |
| 5 | Beads of Ogre Might (22150) | 40.7 |  |  |  | 40.7 | 90.7 | 42.0 | 39.4 | 39.9 | 39.7 | 39.9 | top, current |  |
| 6 | Horn of Ve'han (275736) | 21.4 |  |  |  | 21.4 | 88.2 | 23.2 | 15.1 | 20.9 | 16.7 | 14.1 | top, guide |  |
| 7 | Star of Mystaria (12103) | 14.0 |  |  |  | 14.0 | 81.0 | 15.7 | 12.5 | 13.1 | 12.7 | 12.9 | top |  |
| 8 | Riptide Pendant (278933) | 80.5 |  |  |  | 80.5 | 74.6 | 80.5 | 79.5 | 80.7 | 78.7 | 79.2 | top |  |
| 9 | Amulet of the Darkmoon (19491) | 78.8 |  |  |  | 78.8 | 75.2 | 79.4 | 70.2 | 80.4 | 71.2 | 68.3 | top, guide |  |
| 10 | Pendant of Celerity (22340) | 22.8 |  |  |  | 22.8 | 75.2 | 24.4 | 18.4 | 23.9 | 19.3 | 17.9 | top, guide |  |
| 11 | Sentimental Locket (276740) | 22.0 |  |  |  | 22.0 | 73.8 | 23.3 | 21.5 | 21.7 | 22.0 | 22.3 | top |  |
| 12 | Seed of Unreason (278271) | 72.5 |  |  |  | 72.5 | 68.4 | 72.5 | 72.7 | 73.7 | 72.2 | 72.7 | top |  |
| 13 | Everstaring Abomination Eye (284097) | 21.7 |  |  |  | 21.7 | 71.6 | 23.0 | 19.6 | 20.2 | 19.4 | 19.6 | top |  |
| 14 | Eskhandar's Collar (18205) | 55.4 |  |  | 10.6 | 66.0 | 62.5 | 66.3 | 56.9 | 67.5 | 59.4 | 56.9 | top |  |
| 15 | Nacreous Shell Necklace (22403) | 15.1 |  |  |  | 15.1 | 66.2 | 16.4 | 13.8 | 14.2 | 13.8 | 14.0 | top |  |
| 16 | Mark of Fordring (15411) | 61.0 |  |  |  | 61.0 | 57.4 | 61.0 | 61.2 | 62.2 | 60.6 | 61.0 | top, guide |  |
| 17 | Artifact Seeker's Pendant (277202) | 60.1 |  |  |  | 60.1 | 56.1 | 60.4 | 55.3 | 59.8 | 55.6 | 54.3 | top |  |
| 18 | Oath of Elune (278538) | 54.8 |  |  |  | 54.8 | 52.2 | 55.2 | 40.5 | 55.3 | 45.6 | 39.9 | top |  |
| 19 | Conqueror's Medallion (12059) | 52.6 |  |  |  | 52.6 | 49.1 | 52.8 | 49.4 | 52.2 | 49.6 | 48.8 | top |  |
| 20 | Shockseed Amulet (278546) | 51.7 |  |  |  | 51.7 | 46.2 | 51.7 | 49.3 | 51.0 | 47.9 | 48.8 | top |  |
| 21 | Prismatic Pendant of the Tiger (12048, suffix 698) | 49.4 |  |  |  | 49.4 | 48.0 | 49.8 | 45.6 | 50.7 | 46.5 | 45.0 | top |  |
| 22 | Will of the Martyr (17044) | 48.8 |  |  |  | 48.8 | 45.3 | 48.8 | 47.6 | 47.9 | 47.6 | 47.6 | top, guide |  |
| 23 | Woven Ivy Necklace (19159) | 48.3 |  |  |  | 48.3 | 45.4 | 48.6 | 43.6 | 48.5 | 43.9 | 42.5 | top |  |
| 24 | Imperial Jewel (11933) | 48.3 |  |  |  | 48.3 | 45.0 | 48.3 | 47.3 | 47.6 | 47.4 | 47.4 | top |  |
| 25 | Vermilion Necklace of the Tiger (12027, suffix 696) | 46.7 |  |  |  | 46.7 | 45.4 | 47.1 | 42.9 | 48.0 | 43.8 | 42.2 | top |  |
| 26 | Granite Necklace of the Tiger (12036, suffix 696) | 46.7 |  |  |  | 46.7 | 45.4 | 47.1 | 42.9 | 48.0 | 43.8 | 42.2 | top |  |
| 27 | Whisperchain Amulet (278453) | 46.9 |  |  |  | 46.9 | 42.5 | 47.0 | 45.9 | 47.3 | 44.7 | 45.0 | top |  |
| 28 | Emberfury Talisman (12929) | 47.1 |  |  |  | 47.1 | 41.2 | 47.1 | 44.3 | 45.9 | 43.2 | 43.9 | top |  |
| 31 | Abyssal War Beads (20695) | 44.5 |  |  |  | 44.5 | 40.4 | 44.5 | 42.7 | 43.1 | 42.3 | 42.3 | top |  |
| 65 | Medallion of Grand Marshal Morris (13091) | 16.2 |  |  |  | 16.2 | 15.6 | 16.5 | 6.4 | 17.0 | 9.3 | 3.5 | guide |  |
| 73 | Lei of Lilies (1315) | 14.3 |  |  |  | 14.3 | 12.3 | 14.3 | 13.1 | 13.4 | 12.7 | 12.7 | unvalued: unmodelled use |  |

## shoulder (44 of 1774 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shoulders of Glory (280903) | 215.7 |  |  | 15.5 | 231.2 | 206.9 | 231.6 | 204.0 | 217.0 | 213.6 | 213.9 | top, guide: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Shoulders of Glory (273946) | 199.1 |  |  |  | 199.1 | 176.8 | 199.4 | 174.1 | 185.9 | 182.8 | 183.1 | top |  |
| 3 | Thundercrest Pauldrons (278297) | 157.4 |  |  |  | 157.4 | 199.3 | 159.2 | 134.2 | 148.6 | 140.1 | 135.8 | top |  |
| 4 | Pauldrons of Glory (280909) | 193.4 |  |  | 2.1 | 195.5 | 171.6 | 195.8 | 165.1 | 180.3 | 176.3 | 173.9 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 5 | Pauldrons of Glory (273950) | 176.6 |  |  |  | 176.6 | 154.8 | 176.8 | 149.1 | 162.6 | 159.2 | 157.2 | top |  |
| 6 | Defiler's Plate Spaulders (20212) | 153.3 |  |  | 12.5 | 165.8 | 154.3 | 166.4 | 146.2 | 156.9 | 149.6 | 147.9 | top |  |
| 7 | Drake Root Pauldrons (278394) | 149.0 |  |  |  | 149.0 | 138.8 | 149.7 | 125.5 | 140.6 | 130.1 | 125.8 | top |  |
| 8 | Defiler's Lamellar Spaulders (20184) | 146.2 |  |  |  | 146.2 | 135.7 | 146.7 | 127.1 | 137.7 | 130.7 | 129.0 | top |  |
| 9 | Darkspear Spaulders (272108) | 144.6 |  |  |  | 144.6 | 130.4 | 144.7 | 130.9 | 134.0 | 132.1 | 133.4 | top |  |
| 10 | Spaulders of Containment (287022) | 141.3 |  |  |  | 141.3 | 122.0 | 141.4 | 125.5 | 131.3 | 132.8 | 134.4 | top, current |  |
| 11 | Lightforge Spaulders (16729) | 94.6 |  |  | 3.0 | 97.6 | 136.4 | 98.9 | 84.3 | 88.7 | 86.8 | 87.1 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Spaulders of Heroism (226858) | 122.3 |  |  | 13.6 | 135.9 | 125.8 | 136.3 | 119.1 | 127.2 | 121.9 | 120.9 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 13 | Pauldrons of Heroism (226867) | 120.0 |  |  | 13.6 | 133.6 | 124.2 | 134.1 | 113.3 | 125.4 | 117.6 | 114.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 14 | Truestrike Shoulders (12927) | 56.5 |  |  |  | 56.5 | 130.9 | 58.4 | 52.0 | 53.1 | 53.0 | 53.5 | top, guide |  |
| 15 | Twin Fang Mantle (278660) | 109.5 |  |  |  | 109.5 | 128.7 | 110.6 | 98.8 | 107.0 | 100.3 | 98.5 | top |  |
| 16 | Defiler's Leather Shoulders (20194) | 114.2 |  |  | 12.5 | 126.7 | 119.1 | 127.3 | 112.7 | 123.3 | 114.6 | 112.2 | top |  |
| 17 | Spaulders of Lost Paths (278421) | 77.4 |  |  |  | 77.4 | 126.4 | 79.6 | 57.3 | 77.1 | 62.6 | 57.3 | top |  |
| 18 | Darkspear Epaulets (272106) | 125.6 |  |  |  | 125.6 | 117.4 | 126.4 | 107.7 | 124.0 | 109.4 | 106.0 | top |  |
| 19 | Spaulders of the King's Hunt (278410) | 80.5 |  |  |  | 80.5 | 126.3 | 82.2 | 66.3 | 75.2 | 68.2 | 66.7 | top |  |
| 20 | Spaulders of Valor (16733) | 110.4 |  |  | 15.4 | 125.8 | 116.9 | 126.2 | 107.6 | 118.0 | 111.3 | 108.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Pauldrons of the Hollow God (278431) | 52.8 |  |  |  | 52.8 | 125.6 | 54.7 | 44.2 | 45.8 | 45.6 | 46.4 | top |  |
| 22 | Pauldrons of Zin-Azshari (278526) | 121.9 |  |  |  | 121.9 | 111.6 | 121.9 | 109.7 | 111.3 | 112.5 | 113.6 | top |  |
| 23 | Savage Gladiator Shoulders (277117) | 75.2 |  |  |  | 75.2 | 121.0 | 76.5 | 67.9 | 69.2 | 69.2 | 69.9 | top, guide: set not in the sim |  |
| 24 | Hermit's Pauldron (275737) | 54.7 |  |  |  | 54.7 | 119.3 | 56.4 | 48.8 | 49.9 | 50.8 | 51.6 | top |  |
| 25 | Darkspear Pauldrons (272105) | 112.9 |  |  |  | 112.9 | 106.2 | 113.8 | 98.2 | 114.2 | 99.1 | 95.5 | top |  |
| 26 | Defiler's Mail Pauldrons (20203) | 99.2 |  |  | 12.5 | 111.7 | 103.8 | 112.0 | 99.6 | 106.1 | 101.4 | 100.4 | top |  |
| 27 | Darkspear Mantle (272107) | 110.6 |  |  |  | 110.6 | 98.3 | 110.7 | 97.2 | 100.4 | 98.1 | 99.4 | top |  |
| 29 | Defiler's Lizardhide Shoulders (20175) | 102.4 |  |  | 3.7 | 106.1 | 98.6 | 106.5 | 94.4 | 101.8 | 96.0 | 94.5 | top |  |
| 30 | Ebonsteel Spaulders (12557) | 104.8 |  |  |  | 104.8 | 95.4 | 105.1 | 88.7 | 95.2 | 91.5 | 91.0 | guide |  |
| 32 | Defiler's Chain Pauldrons (20158) | 89.2 |  |  | 12.5 | 101.8 | 94.8 | 102.4 | 85.7 | 97.5 | 87.7 | 85.0 | set partner |  |
| 34 | Black Dragonscale Shoulders (15051) | 82.1 |  |  | 19.6 | 101.7 | 93.9 | 101.7 | 93.9 | 95.1 | 95.3 | 96.0 | top |  |
| 45 | Imperial Plate Shoulders (12428) | 77.4 |  |  | 15.3 | 92.7 | 85.6 | 92.7 | 84.0 | 85.2 | 85.8 | 86.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 49 | Shadowcraft Spaulders (16708) | 66.7 |  |  | 13.2 | 79.9 | 86.9 | 80.8 | 67.6 | 79.8 | 69.2 | 65.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Beaststalker's Mantle (16679) | 66.5 |  |  | 13.2 | 79.7 | 73.6 | 80.0 | 68.2 | 75.1 | 69.4 | 68.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Sentinel's Pauldrons (250577) | 75.3 |  |  |  | 75.3 | 69.1 | 75.6 | 57.5 | 69.1 | 62.2 | 57.1 | guide |  |
| 73 | Defias Enforcer's Shoulderpads (276741) | 75.2 |  |  |  | 75.2 | 68.9 | 75.2 | 71.5 | 72.7 | 71.4 | 71.8 | unvalued: set not in the sim |  |
| 81 | Blessed Plate Pauldrons (250586) | 55.6 |  |  | 17.7 | 73.2 | 67.7 | 73.3 | 65.2 | 66.3 | 66.9 | 67.5 | set partner |  |
| 95 | Stormshroud Shoulders (15058) | 62.3 |  |  | 6.2 | 68.4 | 64.1 | 68.7 | 57.1 | 68.0 | 60.3 | 58.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 117 | Pauldrons of Elements (16669) | 55.3 |  |  | 3.0 | 58.3 | 52.2 | 58.4 | 50.8 | 52.1 | 51.7 | 52.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Wildheart Spaulders (16718) | 24.2 |  |  | 14.5 | 38.7 | 35.7 | 38.8 | 35.2 | 35.8 | 35.5 | 35.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Dreadmist Mantle (16701) | 27.4 |  |  | 3.0 | 30.4 | 26.9 | 30.5 | 27.5 | 28.1 | 27.3 | 27.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 194 | Magister's Mantle (16689) | 15.3 |  |  | 3.0 | 18.3 | 16.4 | 18.3 | 16.3 | 16.7 | 16.4 | 16.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Devout Mantle (16695) | 11.5 |  |  | 3.0 | 14.5 | 13.1 | 14.6 | 12.8 | 13.1 | 13.0 | 13.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 222 | Twilight Cultist Mantle (20406) | 4.5 |  |  |  | 4.5 | 3.9 | 4.5 | 3.3 | 3.5 | 3.6 | 3.7 | unvalued: set not in the sim |  |

## back (32 of 1113 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 131.6 |  |  |  | 131.6 | 114.5 | 131.9 | 113.0 | 125.6 | 121.6 | 119.0 | top |  |
| 2 | Cloak of the Unerring (278412) | 78.4 |  |  |  | 78.4 | 126.3 | 79.9 | 72.8 | 77.1 | 73.8 | 73.1 | top | yes |
| 3 | Eskhandar's Pelt (18204) | 59.4 |  |  | 10.6 | 70.0 | 116.8 | 71.4 | 66.9 | 68.8 | 66.1 | 66.7 | top |  |
| 4 | Howler's Furs (272414) | 50.3 |  |  |  | 50.3 | 99.4 | 51.6 | 47.9 | 48.6 | 48.5 | 48.8 | top, current |  |
| 5 | Omenfur Pelt (278962) | 63.8 |  |  |  | 63.8 | 86.0 | 65.0 | 53.6 | 63.8 | 54.4 | 51.7 | top |  |
| 6 | Stalwart Cloak (272415) | 32.8 |  |  |  | 32.8 | 81.4 | 34.1 | 28.2 | 29.2 | 28.6 | 29.0 | top, guide |  |
| 7 | Astral Veil (278539) | 25.6 |  |  |  | 25.6 | 80.8 | 27.0 | 22.9 | 23.6 | 23.0 | 23.3 | top |  |
| 8 | Drape of the Black Thorn (278215) | 76.8 |  |  |  | 76.8 | 69.6 | 76.8 | 73.8 | 75.5 | 72.7 | 73.1 | top |  |
| 9 | Shroud of Bygone Thrones (278514) | 72.4 |  |  |  | 72.4 | 68.1 | 72.8 | 65.8 | 71.9 | 66.5 | 64.9 | top |  |
| 10 | Decayer's Drape (278270) | 23.1 |  |  |  | 23.1 | 72.4 | 24.4 | 18.3 | 19.6 | 18.4 | 20.1 | top |  |
| 11 | Deathguard's Cloak (20068) | 68.6 |  |  |  | 68.6 | 64.1 | 68.8 | 64.4 | 67.4 | 64.8 | 64.1 | top |  |
| 12 | Stoneskin Gargoyle Cape (13397) | 61.9 |  |  |  | 61.9 | 57.3 | 62.2 | 55.3 | 60.1 | 56.0 | 54.9 | top, guide |  |
| 13 | Arcanoweave Cloak (272411) | 10.2 |  |  |  | 10.2 | 62.2 | 11.5 | 8.8 | 9.2 | 9.3 | 9.6 | top |  |
| 14 | Phantom Commander Cloak (278259) | 58.8 |  |  |  | 58.8 | 57.4 | 59.5 | 49.2 | 60.9 | 50.8 | 47.4 | top |  |
| 15 | Shroud of Domination (22337) | 60.8 |  |  |  | 60.8 | 56.8 | 60.8 | 59.1 | 59.2 | 59.5 | 59.7 | top |  |
| 16 | Cloak of Flames (3475) | 10.1 |  |  |  | 10.1 | 60.4 | 11.4 | 6.7 | 7.4 | 7.3 | 8.0 | top |  |
| 17 | Fel Cape (279269) | 57.8 |  |  |  | 57.8 | 51.8 | 57.8 | 55.1 | 56.7 | 53.8 | 54.3 | top, guide |  |
| 18 | Pale Moon Cloak (18734) | 45.7 |  |  |  | 45.7 | 57.7 | 46.2 | 43.4 | 43.8 | 43.5 | 43.7 | top |  |
| 19 | Cape of the Black Baron (13340) | 56.1 |  |  |  | 56.1 | 54.4 | 56.6 | 49.4 | 57.4 | 50.6 | 48.3 | top |  |
| 20 | Phantasmal Cloak (18689) | 56.9 |  |  |  | 56.9 | 52.3 | 56.9 | 53.4 | 53.9 | 53.9 | 54.2 | top |  |
| 21 | Shifting Cloak (18511) | 53.0 |  |  |  | 53.0 | 52.2 | 53.8 | 36.9 | 55.3 | 41.7 | 36.2 | top, guide |  |
| 22 | Chromatic Cloak (18509) | 54.6 |  |  |  | 54.6 | 46.6 | 54.6 | 49.3 | 51.3 | 48.3 | 49.4 | top |  |
| 23 | Predator's Shroud (287044) | 53.7 |  |  |  | 53.7 | 49.8 | 54.1 | 47.7 | 53.0 | 48.0 | 46.7 | top |  |
| 24 | Regent's Veil (278550) | 53.8 |  |  |  | 53.8 | 48.9 | 54.0 | 46.9 | 51.7 | 47.9 | 45.7 | top |  |
| 25 | Horseman's Unyielding Shroud (284100) | 53.0 |  |  |  | 53.0 | 48.7 | 53.1 | 50.6 | 51.1 | 50.7 | 50.7 | top, unvalued: set not in the sim |  |
| 26 | Cloak of the Tidemistress (276737) | 27.6 |  |  |  | 27.6 | 50.4 | 28.2 | 23.9 | 24.7 | 24.0 | 24.3 | guide |  |
| 27 | Master's Cloak of the Tiger (10249, suffix 696) | 49.7 |  |  |  | 49.7 | 48.0 | 50.1 | 45.1 | 50.4 | 46.2 | 44.7 | top |  |
| 28 | Adventurer's Cape of the Tiger (10258, suffix 696) | 49.7 |  |  |  | 49.7 | 48.0 | 50.1 | 45.1 | 50.4 | 46.2 | 44.7 | top |  |
| 31 | Shadewood Cloak (18328) | 50.0 |  |  |  | 50.0 | 46.3 | 50.0 | 48.1 | 48.3 | 48.4 | 48.5 | top |  |
| 33 | Shadow Prowler's Cloak (22269) | 47.9 |  |  |  | 47.9 | 45.4 | 48.4 | 39.7 | 48.5 | 40.5 | 38.0 | guide |  |
| 35 | Tattered Hakkari Cape (20219) | 47.2 |  |  |  | 47.2 | 43.6 | 47.2 | 45.3 | 45.5 | 45.4 | 45.6 | top |  |
| 81 | Redoubt Cloak (18495) | 29.3 |  |  |  | 29.3 | 26.4 | 29.5 | 20.3 | 28.1 | 22.2 | 18.2 | guide |  |

## chest (45 of 2470 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Glory (280902) | 266.3 |  |  | 15.5 | 281.7 | 336.7 | 284.0 | 248.6 | 259.3 | 262.7 | 266.4 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Breastplate of Heroism (226862) | 175.2 |  |  | 13.6 | 188.8 | 227.3 | 190.6 | 167.0 | 176.4 | 171.0 | 170.4 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Chestguard of Glory (280908) | 172.3 |  |  | 2.1 | 174.4 | 212.6 | 176.2 | 145.1 | 161.1 | 151.8 | 147.0 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 4 | Warplate of Burden (278452) | 208.4 |  |  |  | 208.4 | 195.4 | 209.0 | 186.6 | 199.7 | 191.3 | 190.0 | top |  |
| 5 | Dynastic Breastplate (279486) | 206.8 |  |  |  | 206.8 | 188.4 | 206.8 | 189.6 | 193.6 | 191.6 | 193.6 | top |  |
| 6 | Breastplate of Bloodthirst (12757) | 149.4 |  |  |  | 149.4 | 193.7 | 151.7 | 131.6 | 148.0 | 134.3 | 130.3 | top |  |
| 7 | Convergence Plate (278500) | 191.9 |  |  |  | 191.9 | 176.3 | 192.3 | 168.1 | 177.0 | 172.9 | 172.5 | top |  |
| 8 | Scarletfang Vest (278935) | 90.5 |  |  |  | 90.5 | 192.2 | 94.2 | 70.8 | 89.7 | 74.1 | 70.8 | top |  |
| 9 | Chestguard of Heroism (226872) | 172.0 |  |  | 13.6 | 185.6 | 171.9 | 186.3 | 156.2 | 174.2 | 162.5 | 156.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Breastplate of the Chromatic Flight (12895) | 184.9 |  |  |  | 184.9 | 168.2 | 185.5 | 154.0 | 170.9 | 159.8 | 155.8 | top, guide |  |
| 11 | Vest of the Lightless Sky (278509) | 176.7 |  |  |  | 176.7 | 165.0 | 177.3 | 163.4 | 174.8 | 164.4 | 162.4 | top |  |
| 12 | Savage Gladiator Chain (11726) | 171.6 |  |  |  | 171.6 | 159.0 | 172.0 | 157.1 | 167.3 | 158.2 | 157.3 | top, guide: set not in the sim |  |
| 13 | Timbermaw Tunic (252484) | 170.1 |  |  |  | 170.1 | 161.9 | 170.7 | 159.8 | 170.4 | 161.8 | 160.0 | top |  |
| 14 | Onyxia Scale Breastplate (15141) | 168.9 |  |  |  | 168.9 | 154.2 | 169.4 | 148.4 | 159.4 | 151.0 | 150.4 | top |  |
| 15 | Dawn Armor (252483) | 121.6 |  |  |  | 121.6 | 169.4 | 124.1 | 103.2 | 124.4 | 105.6 | 100.6 | top, guide |  |
| 16 | Furbolg Rib Protector (280084) | 91.6 |  |  |  | 91.6 | 163.9 | 94.1 | 74.6 | 86.8 | 77.3 | 75.0 | top |  |
| 17 | Breastplate of Valor (16730) | 145.1 |  |  | 15.4 | 160.5 | 147.7 | 160.8 | 141.0 | 148.5 | 144.3 | 143.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Burnished Pridescales (280073) | 118.2 |  |  |  | 118.2 | 159.9 | 119.5 | 103.5 | 105.7 | 106.8 | 108.2 | top, guide |  |
| 19 | Ritualforged Breastplate (280210) | 157.0 |  |  |  | 157.0 | 146.3 | 157.7 | 139.3 | 150.7 | 142.2 | 140.0 | top |  |
| 20 | Tunic of the Restless (278449) | 108.9 |  |  |  | 108.9 | 154.6 | 111.2 | 90.2 | 107.4 | 92.4 | 88.1 | top |  |
| 21 | Wildfang Chainmail (278544) | 109.1 |  |  |  | 109.1 | 153.4 | 111.1 | 89.1 | 103.1 | 92.0 | 89.2 | top |  |
| 22 | Ironoak Breastplate (278207) | 151.8 |  |  |  | 151.8 | 136.5 | 152.1 | 119.9 | 134.6 | 127.1 | 122.3 | top |  |
| 23 | Cuirass of the Broken Oath (278275) | 148.7 |  |  |  | 148.7 | 137.2 | 149.6 | 127.8 | 144.2 | 129.5 | 126.4 | top |  |
| 24 | Chain of the Dark Elder (278314) | 146.7 |  |  |  | 146.7 | 139.2 | 147.3 | 131.4 | 142.1 | 135.2 | 133.1 | top |  |
| 25 | Dreambound Husk (278429) | 141.4 |  |  |  | 141.4 | 132.0 | 141.8 | 124.9 | 137.2 | 129.4 | 123.6 | top |  |
| 26 | Silithid Queen's Husk (286590) | 140.6 |  |  |  | 140.6 | 126.6 | 140.6 | 125.7 | 129.0 | 127.3 | 128.7 | top |  |
| 27 | Ogre Forged Hauberk (18530) | 138.8 |  |  |  | 138.8 | 129.2 | 139.5 | 122.6 | 135.4 | 124.4 | 122.2 | top |  |
| 31 | Shadowcraft Tunic (16721) | 85.9 |  |  | 13.2 | 99.1 | 136.4 | 101.0 | 83.6 | 98.2 | 85.6 | 81.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Lightforge Breastplate (16726) | 131.2 |  |  | 3.0 | 134.2 | 121.3 | 134.2 | 119.1 | 121.8 | 121.5 | 122.8 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Imperial Plate Chest (12422) | 116.8 |  |  | 15.3 | 132.1 | 121.4 | 132.1 | 119.0 | 120.8 | 121.7 | 122.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 37 | Blessed Plate Chest (250594) | 112.9 |  |  | 17.7 | 130.6 | 121.3 | 130.6 | 118.5 | 120.0 | 121.6 | 122.7 | set partner |  |
| 40 | Beaststalker's Tunic (16674) | 114.4 |  |  | 13.2 | 127.6 | 119.6 | 128.3 | 110.3 | 122.7 | 112.9 | 110.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Enchanted Thorium Breastplate (12618) | 125.7 |  |  |  | 125.7 | 113.8 | 126.0 | 101.8 | 113.5 | 107.3 | 103.2 | guide |  |
| 47 | Ornate Adamantium Breastplate (15413) | 124.1 |  |  |  | 124.1 | 112.1 | 124.4 | 96.8 | 109.8 | 103.4 | 99.0 | guide |  |
| 50 | Black Dragonscale Breastplate (15050) | 101.0 |  |  | 19.6 | 120.6 | 110.1 | 120.6 | 109.6 | 111.3 | 111.6 | 112.8 | set partner |  |
| 64 | Defias Enforcer's Chest (287020) | 109.0 |  |  |  | 109.0 | 103.3 | 109.7 | 96.1 | 108.2 | 98.1 | 95.0 | unvalued: set not in the sim |  |
| 88 | Bloodmail Hauberk (14611) | 83.2 |  |  | 17.2 | 100.4 | 94.4 | 100.6 | 84.0 | 94.5 | 89.5 | 87.3 | set partner |  |
| 119 | Stormshroud Armor (15056) | 79.0 |  |  | 6.2 | 85.2 | 80.6 | 85.4 | 74.7 | 86.4 | 77.7 | 75.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 161 | Vest of Elements (16666) | 53.6 |  |  | 3.0 | 56.6 | 50.0 | 56.7 | 47.2 | 48.7 | 48.4 | 49.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Wildheart Vest (16706) | 33.0 |  |  | 14.5 | 47.5 | 43.3 | 47.6 | 42.6 | 43.4 | 42.9 | 43.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 191 | Dragonscale Breastplate (8367) | 44.2 |  |  |  | 44.2 | 35.6 | 44.2 | 33.1 | 34.9 | 34.2 | 35.4 | unvalued: unmodelled use |  |
| 209 | Dreadmist Robe (16700) | 37.5 |  |  | 3.0 | 40.5 | 35.1 | 40.5 | 35.3 | 36.4 | 35.0 | 35.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 238 | Devout Robe (16690) | 27.0 |  |  | 3.0 | 30.0 | 26.5 | 30.0 | 26.7 | 27.3 | 26.7 | 26.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 249 | Magister's Robes (16688) | 22.4 |  |  | 3.0 | 25.4 | 22.6 | 25.5 | 22.6 | 23.1 | 22.7 | 22.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 289 | Twilight Cultist Robe (20407) | 5.9 |  |  |  | 5.9 | 5.2 | 5.9 | 4.4 | 4.6 | 4.8 | 4.9 | unvalued: set not in the sim |  |

## wrist (39 of 1543 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Bindings (278300) | 126.6 |  |  |  | 126.6 | 109.8 | 126.8 | 108.8 | 120.1 | 116.4 | 114.1 | top |  |
| 2 | Bearclaw Bracers (278322) | 111.0 |  |  |  | 111.0 | 101.5 | 111.1 | 103.3 | 105.5 | 103.9 | 104.9 | top | yes |
| 3 | Berserker Bracers (19578) | 107.7 |  |  |  | 107.7 | 100.2 | 107.9 | 97.1 | 102.2 | 99.3 | 98.7 | top, current |  |
| 4 | Battleborn Armbraces (12936) | 56.3 |  |  |  | 56.3 | 103.9 | 57.5 | 50.4 | 52.4 | 51.2 | 52.3 | top, guide |  |
| 5 | Dream Prison Shackles (278507) | 63.2 |  |  |  | 63.2 | 103.9 | 64.5 | 49.0 | 55.9 | 52.0 | 49.9 | top |  |
| 6 | Spike Crested Bracers (280061) | 61.2 |  |  |  | 61.2 | 103.0 | 62.3 | 54.2 | 55.5 | 55.7 | 56.3 | top, guide |  |
| 7 | Gargantuan Wristguards (280010) | 63.3 |  |  |  | 63.3 | 99.5 | 64.3 | 56.0 | 57.3 | 57.5 | 58.1 | top, guide |  |
| 8 | Bracers of Royal Authority (278549) | 98.5 |  |  |  | 98.5 | 91.1 | 98.5 | 91.2 | 92.1 | 93.1 | 93.8 | top |  |
| 9 | Bracers of Heroism (226863) | 82.4 |  |  | 13.6 | 96.0 | 89.1 | 96.1 | 86.6 | 90.3 | 88.2 | 87.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Berserker Bracers (19580) | 93.7 |  |  |  | 93.7 | 87.3 | 94.0 | 84.7 | 89.1 | 86.6 | 86.1 | top |  |
| 11 | Blackmist Armguards (12966) | 41.1 |  |  |  | 41.1 | 89.8 | 42.4 | 37.6 | 38.3 | 37.9 | 38.3 | top |  |
| 12 | Wristguards of Heroism (226865) | 75.0 |  |  | 13.6 | 88.6 | 82.0 | 88.8 | 77.2 | 83.0 | 79.4 | 77.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 13 | Slashclaw Bracers (13211) | 38.8 |  |  |  | 38.8 | 88.4 | 40.3 | 31.8 | 36.3 | 32.9 | 32.3 | top, guide |  |
| 14 | Bracers of Natural Order (278458) | 87.4 |  |  |  | 87.4 | 81.5 | 87.7 | 79.4 | 84.3 | 80.8 | 79.9 | top |  |
| 15 | Forest Stalker's Bracers (19587) | 85.3 |  |  |  | 85.3 | 81.2 | 85.9 | 75.3 | 85.6 | 76.8 | 74.0 | top |  |
| 16 | Vambraces of Bound Spirit (278445) | 84.1 |  |  |  | 84.1 | 77.2 | 84.5 | 66.9 | 77.9 | 70.5 | 65.8 | top |  |
| 17 | Vambraces of the Sadist (13400) | 82.5 |  |  |  | 82.5 | 75.2 | 82.5 | 76.4 | 78.3 | 76.8 | 77.7 | top, guide |  |
| 18 | Time-Forgotten Bindings (287041) | 33.6 |  |  |  | 33.6 | 82.1 | 34.9 | 28.5 | 29.6 | 29.1 | 29.5 | top |  |
| 19 | Bracers of Valor (16735) | 66.2 |  |  | 15.4 | 81.5 | 75.6 | 81.7 | 71.8 | 76.5 | 73.6 | 72.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Black Court Bindings (279047) | 28.6 |  |  |  | 28.6 | 78.4 | 30.0 | 26.0 | 26.7 | 26.1 | 26.4 | top |  |
| 21 | Gordok Bracers of Power (18533) | 78.0 |  |  |  | 78.0 | 72.0 | 78.0 | 71.7 | 72.4 | 73.3 | 73.9 | top |  |
| 22 | Tranquil Wristguards (279256) | 77.2 |  |  |  | 77.2 | 70.9 | 77.2 | 72.1 | 72.8 | 72.9 | 73.4 | top |  |
| 23 | Bands of the Abyss (278435) | 75.2 |  |  |  | 75.2 | 70.7 | 75.7 | 65.7 | 74.7 | 66.7 | 64.3 | top |  |
| 24 | Black Steel Bindings (22205) | 75.2 |  |  |  | 75.2 | 69.5 | 75.4 | 66.3 | 70.8 | 67.8 | 67.2 | top, guide |  |
| 25 | Blessed Plate Bracers (250590) | 57.4 |  |  | 17.7 | 75.1 | 70.4 | 75.1 | 69.8 | 70.5 | 71.1 | 71.6 | top |  |
| 26 | Forest Stalker's Bracers (19589) | 73.6 |  |  |  | 73.6 | 70.2 | 74.2 | 64.8 | 74.0 | 66.1 | 63.6 | top |  |
| 27 | Fel Hardened Bracers (18754) | 73.2 |  |  |  | 73.2 | 67.1 | 73.3 | 63.6 | 67.7 | 65.9 | 64.7 | top |  |
| 29 | Emberplate Armguards of the Tiger (11767, suffix 696) | 71.4 |  |  |  | 71.4 | 65.1 | 71.7 | 59.7 | 66.0 | 61.9 | 61.3 | top |  |
| 30 | Kindred Bands (278499) | 70.7 |  |  |  | 70.7 | 66.0 | 71.3 | 57.8 | 68.6 | 59.4 | 56.7 | top |  |
| 33 | Windtalker's Wristguards (19582) | 69.2 |  |  |  | 69.2 | 64.0 | 69.2 | 64.7 | 65.4 | 65.7 | 66.0 | top |  |
| 34 | Lightforge Bracers (16722) | 65.9 |  |  | 3.0 | 68.8 | 63.4 | 69.0 | 60.7 | 64.2 | 62.1 | 61.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Imperial Plate Bracers (12425) | 53.0 |  |  | 15.3 | 68.3 | 63.6 | 68.3 | 63.1 | 63.8 | 64.1 | 64.6 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 38 | Beaststalker's Bindings (16681) | 52.4 |  |  | 13.2 | 65.6 | 62.3 | 66.1 | 55.9 | 64.4 | 57.2 | 55.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Shadowcraft Bracers (16710) | 45.1 |  |  | 13.2 | 58.3 | 55.9 | 58.7 | 50.2 | 58.4 | 51.1 | 48.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Bindings of Elements (16671) | 23.4 |  |  | 3.0 | 26.4 | 39.4 | 26.8 | 22.6 | 23.3 | 23.1 | 23.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Wildheart Bracers (16714) | 19.6 |  |  | 14.5 | 34.2 | 32.9 | 34.2 | 32.8 | 32.9 | 33.3 | 33.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Dreadmist Bracers (16703) | 18.1 |  |  | 3.0 | 21.1 | 18.7 | 21.1 | 19.2 | 19.6 | 19.0 | 19.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Devout Bracers (16697) | 13.6 |  |  | 3.0 | 16.6 | 14.8 | 16.6 | 15.1 | 15.4 | 15.0 | 15.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Magister's Bindings (16683) | 12.6 |  |  | 3.0 | 15.6 | 13.8 | 15.6 | 13.5 | 14.0 | 13.4 | 13.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (41 of 1910 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gauntlets of Glory (280899) | 217.4 |  |  | 15.5 | 232.8 | 207.4 | 233.3 | 205.3 | 219.5 | 215.8 | 216.1 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Gauntlets of Glory (273945) | 199.7 |  |  |  | 199.7 | 176.4 | 200.1 | 174.4 | 187.5 | 184.1 | 184.4 | top |  |
| 3 | Great-Horn Gauntlets (278537) | 125.3 |  |  |  | 125.3 | 167.0 | 126.6 | 113.4 | 115.3 | 115.8 | 117.0 | top |  |
| 4 | Raider Gauntlets (272095) | 151.5 |  |  |  | 151.5 | 141.0 | 151.9 | 136.6 | 143.7 | 139.8 | 139.0 | top, current |  |
| 5 | Gauntlets of Heroism (226861) | 129.9 |  |  | 13.6 | 143.5 | 132.7 | 143.5 | 134.5 | 136.8 | 135.5 | 136.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Starbreaker Gauntlets (278496) | 143.2 |  |  |  | 143.2 | 131.8 | 143.3 | 135.5 | 137.6 | 136.1 | 137.1 | top |  |
| 7 | Huntmaster's Gauntlets (278277) | 138.7 |  |  |  | 138.7 | 128.7 | 139.1 | 124.2 | 130.9 | 127.1 | 126.5 | top |  |
| 8 | Voone's Vice Grips (13963) | 60.8 |  |  |  | 60.8 | 134.5 | 63.1 | 50.5 | 56.6 | 52.0 | 51.2 | top, guide |  |
| 9 | Gloves of Bitter Service (278464) | 86.7 |  |  |  | 86.7 | 134.1 | 88.3 | 74.2 | 84.3 | 78.0 | 73.4 | top |  |
| 10 | Handguards of Glory (280905) | 129.7 |  |  | 2.1 | 131.8 | 121.8 | 132.4 | 109.3 | 124.1 | 114.5 | 109.0 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 11 | Raider Gauntlets (272096) | 129.2 |  |  |  | 129.2 | 120.4 | 129.6 | 116.4 | 122.7 | 119.1 | 118.4 | top |  |
| 12 | Gloves of Stolen Divinity (280209) | 127.4 |  |  |  | 127.4 | 120.0 | 128.1 | 115.8 | 128.3 | 116.6 | 113.9 | top |  |
| 13 | Gemcutter's Grips (278918) | 127.8 |  |  |  | 127.8 | 117.9 | 127.8 | 121.4 | 123.2 | 121.9 | 122.9 | top |  |
| 14 | Chillhowl's Dominion (279493) | 126.4 |  |  |  | 126.4 | 116.9 | 126.6 | 109.4 | 117.1 | 114.2 | 111.8 | top |  |
| 15 | Grips of Fading Life (278239) | 123.7 |  |  |  | 123.7 | 117.1 | 123.6 | 117.6 | 119.4 | 120.0 | 121.7 | top |  |
| 16 | Suffocating Gauntlets (278418) | 121.6 |  |  |  | 121.6 | 108.5 | 122.4 | 103.5 | 113.9 | 108.3 | 100.2 | top |  |
| 17 | Heavy Thorium Gauntlets (279264) | 119.7 |  |  |  | 119.7 | 111.2 | 120.0 | 98.4 | 112.1 | 104.5 | 98.5 | top, guide |  |
| 18 | Handguards of Glory (273949) | 116.3 |  |  |  | 116.3 | 107.1 | 116.7 | 95.9 | 109.0 | 100.6 | 95.8 | top |  |
| 19 | Raider Gloves (272099) | 113.9 |  |  |  | 113.9 | 107.9 | 114.8 | 99.2 | 114.0 | 101.1 | 97.1 | top |  |
| 20 | Gauntlets of Valor (16737) | 98.3 |  |  | 15.4 | 113.7 | 106.4 | 113.9 | 100.3 | 107.1 | 103.8 | 101.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Reiver Claws (13162) | 112.8 |  |  |  | 112.8 | 102.6 | 112.9 | 103.6 | 105.9 | 104.4 | 105.5 | top, guide |  |
| 22 | Death Grips (18722) | 92.0 |  |  |  | 92.0 | 112.1 | 92.6 | 84.1 | 85.0 | 86.8 | 87.8 | top |  |
| 23 | Handguards of Heroism (226870) | 96.0 |  |  | 13.6 | 109.6 | 102.7 | 110.0 | 87.5 | 103.3 | 94.5 | 89.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 24 | Bloodmail Gauntlets (14615) | 92.4 |  |  | 17.2 | 109.6 | 101.9 | 109.6 | 104.3 | 106.1 | 104.4 | 105.3 | top |  |
| 25 | Godhunter Grips (278390) | 108.7 |  |  |  | 108.7 | 101.8 | 109.2 | 98.8 | 106.8 | 100.0 | 98.1 | top |  |
| 31 | Edgemaster's Handguards (14551) | 90.4 |  | 10.5 |  | 100.9 | 86.0 | 100.9 | 87.4 | 92.8 | 94.8 | 96.4 | guide |  |
| 37 | Stronghold Gauntlets (12639) | 99.2 |  |  |  | 99.2 | 89.6 | 99.6 | 82.1 | 91.8 | 84.1 | 81.5 | guide |  |
| 39 | Stormshroud Gloves (21278) | 42.5 |  |  | 6.2 | 48.7 | 98.0 | 50.0 | 46.3 | 47.9 | 46.2 | 47.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 41 | Octofinger Gauntlets (280086) | 58.4 |  |  |  | 58.4 | 95.4 | 59.7 | 41.2 | 52.0 | 46.6 | 44.5 | guide |  |
| 46 | Imperial Plate Gauntlets (250589) | 75.6 |  |  | 15.3 | 90.9 | 84.1 | 90.9 | 83.0 | 84.1 | 84.5 | 85.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 48 | Shadowcraft Gloves (16712) | 74.3 |  |  | 13.2 | 87.5 | 83.2 | 87.9 | 78.8 | 86.6 | 80.0 | 78.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Lightforge Gauntlets (16724) | 80.4 |  |  | 3.0 | 83.4 | 76.4 | 83.4 | 74.9 | 76.0 | 76.8 | 77.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Dreadmist Wraps (16705) | 25.7 |  |  | 3.0 | 28.7 | 78.2 | 30.0 | 25.6 | 26.4 | 25.7 | 25.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Blessed Plate Gauntlet (250588) | 58.7 |  |  | 17.7 | 76.3 | 70.1 | 76.4 | 68.5 | 69.7 | 69.8 | 70.3 | set partner |  |
| 91 | Gauntlets of Elements (16672) | 26.6 |  |  | 3.0 | 29.6 | 74.1 | 30.8 | 24.5 | 25.4 | 25.6 | 26.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Beaststalker's Gloves (16676) | 58.7 |  |  | 13.2 | 71.9 | 67.6 | 72.3 | 61.0 | 69.2 | 62.5 | 60.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Savage Gladiator Grips (11730) | 67.5 |  |  |  | 67.5 | 62.0 | 67.8 | 58.3 | 63.9 | 59.4 | 58.3 | unvalued: set not in the sim |  |
| 152 | Gloves of Holy Might (867) | 49.2 |  |  |  | 49.2 | 45.6 | 49.2 | 47.7 | 49.0 | 47.3 | 47.9 | guide |  |
| 200 | Wildheart Gloves (16717) | 9.0 |  |  | 14.5 | 23.5 | 22.5 | 23.5 | 21.5 | 21.7 | 22.0 | 22.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 210 | Magister's Gloves (16684) | 17.0 |  |  | 3.0 | 20.0 | 17.8 | 20.0 | 18.0 | 18.4 | 18.0 | 18.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 212 | Devout Gloves (16692) | 16.6 |  |  | 3.0 | 19.6 | 17.4 | 19.6 | 17.6 | 18.0 | 17.5 | 17.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (41 of 1782 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Winterhide Cinch (278616) | 159.5 |  |  |  | 159.5 | 142.0 | 159.9 | 142.0 | 153.8 | 149.0 | 148.3 | top |  |
| 2 | Shattering Star Girdle (278303) | 142.0 |  |  |  | 142.0 | 155.6 | 142.7 | 131.1 | 133.9 | 132.0 | 133.3 | top |  |
| 3 | Girdle of the Drowned (278424) | 101.4 |  |  |  | 101.4 | 145.4 | 102.7 | 91.2 | 92.8 | 93.5 | 94.5 | top |  |
| 4 | Warbelt of the Wildlord (279497) | 142.2 |  |  |  | 142.2 | 132.9 | 142.7 | 130.4 | 137.6 | 132.5 | 131.2 | top | yes |
| 5 | Brigam Girdle (13142) | 95.0 |  |  |  | 95.0 | 139.0 | 96.3 | 85.3 | 86.8 | 87.1 | 88.0 | top, guide |  |
| 6 | Defiler's Plate Girdle (20204) | 119.7 |  |  | 12.5 | 132.2 | 122.5 | 132.2 | 124.1 | 126.2 | 125.1 | 126.3 | top |  |
| 7 | Valiant's Waistguard (272403) | 130.5 |  |  |  | 130.5 | 122.7 | 131.3 | 112.5 | 126.2 | 115.7 | 112.6 | top, current |  |
| 8 | Belt of Heroism (226864) | 109.5 |  |  | 13.6 | 123.1 | 114.9 | 123.4 | 110.2 | 116.7 | 112.6 | 111.7 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Rootbound Girdle (278240) | 73.5 |  |  |  | 73.5 | 118.3 | 75.0 | 57.0 | 65.2 | 60.5 | 57.9 | top |  |
| 10 | Waistguard of Heroism (226866) | 104.3 |  |  | 13.6 | 117.9 | 109.8 | 118.3 | 100.2 | 111.4 | 104.3 | 100.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Belt of Valor (16736) | 98.7 |  |  | 15.4 | 114.1 | 107.3 | 114.5 | 98.0 | 108.9 | 101.9 | 98.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Wildkeeper's Cord (278204) | 38.9 |  |  |  | 38.9 | 113.1 | 40.8 | 33.8 | 35.0 | 34.2 | 34.6 | top |  |
| 13 | Belt of Fallen Kingdoms (278513) | 112.5 |  |  |  | 112.5 | 103.9 | 113.1 | 89.2 | 105.0 | 94.5 | 87.6 | top |  |
| 14 | Defiler's Chain Girdle (20150) | 100.5 |  |  | 12.5 | 113.0 | 105.1 | 113.0 | 108.0 | 109.9 | 108.1 | 108.9 | top |  |
| 15 | Belt of Faded Steps (278416) | 112.6 |  |  |  | 112.6 | 102.9 | 112.6 | 106.2 | 108.2 | 106.2 | 107.1 | top |  |
| 16 | Frost Giant Belt (279517) | 111.0 |  |  |  | 111.0 | 102.5 | 111.0 | 101.9 | 103.0 | 104.3 | 105.2 | top |  |
| 17 | Marksman's Girdle (22232) | 60.1 |  |  |  | 60.1 | 110.4 | 62.0 | 47.5 | 59.3 | 49.9 | 47.1 | top |  |
| 18 | Omokk's Girth Restrainer (13959) | 108.9 |  |  |  | 108.9 | 99.9 | 108.9 | 101.2 | 103.3 | 102.1 | 103.3 | top, guide |  |
| 19 | Defiler's Lamellar Girdle (20177) | 108.5 |  |  |  | 108.5 | 99.9 | 108.5 | 100.9 | 102.9 | 102.1 | 103.2 | top |  |
| 20 | Defiler's Leather Girdle (20190) | 92.5 |  |  | 12.5 | 105.0 | 98.1 | 105.0 | 101.2 | 102.9 | 101.2 | 101.9 | top |  |
| 21 | Bloodmail Belt (14614) | 87.4 |  |  | 17.2 | 104.6 | 98.9 | 105.0 | 94.7 | 101.7 | 96.3 | 94.8 | top |  |
| 22 | Might of the Timbermaw (19044) | 104.3 |  |  |  | 104.3 | 99.0 | 104.8 | 96.1 | 103.7 | 97.7 | 95.8 | top |  |
| 23 | Handcrafted Mastersmith Girdle (13502) | 103.7 |  |  |  | 103.7 | 95.5 | 104.0 | 88.6 | 95.3 | 91.6 | 90.9 | top, guide |  |
| 24 | Cord of Ancient Burden (278497) | 102.8 |  |  |  | 102.8 | 96.2 | 103.6 | 80.6 | 101.9 | 85.1 | 76.0 | top |  |
| 25 | Officer's Waistguard (250571) | 101.1 |  |  |  | 101.1 | 93.7 | 101.4 | 89.4 | 95.7 | 91.5 | 90.5 | top, guide |  |
| 26 | Frostwolf Plate Belt (19087) | 101.0 |  |  |  | 101.0 | 94.0 | 101.2 | 90.6 | 95.2 | 92.9 | 92.5 | top |  |
| 29 | Girdle of the Dawn (19051) | 95.8 |  |  |  | 95.8 | 88.5 | 95.8 | 88.2 | 89.1 | 90.2 | 90.9 | top |  |
| 31 | Lightforge Belt (16723) | 69.2 |  |  | 3.0 | 72.2 | 92.4 | 72.9 | 64.3 | 65.5 | 66.1 | 66.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Blessed Plate Belt (250592) | 73.9 |  |  | 17.7 | 91.6 | 85.9 | 91.6 | 84.9 | 85.7 | 86.7 | 87.4 | set partner |  |
| 39 | Shadowcraft Belt (16713) | 73.4 |  |  | 13.2 | 86.5 | 82.4 | 87.0 | 78.1 | 85.9 | 79.3 | 77.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Sentinel's Waistguard (250572) | 86.3 |  |  |  | 86.3 | 79.8 | 86.6 | 69.4 | 80.8 | 74.0 | 68.9 | guide |  |
| 45 | Imperial Plate Belt (12424) | 70.1 |  |  | 15.3 | 85.3 | 79.2 | 85.3 | 78.6 | 79.5 | 79.9 | 80.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 60 | Beaststalker's Belt (16680) | 64.8 |  |  | 13.2 | 77.9 | 73.8 | 78.3 | 69.6 | 75.4 | 71.1 | 69.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Girdle of Extracted Answers (276742) | 77.9 |  |  |  | 77.9 | 70.7 | 77.9 | 70.1 | 71.2 | 71.4 | 72.0 | guide |  |
| 74 | Defiler's Mail Girdle (20195) | 61.4 |  |  | 12.5 | 73.9 | 67.6 | 73.9 | 68.8 | 70.7 | 68.6 | 69.3 | set partner |  |
| 118 | Defiler's Lizardhide Girdle (20171) | 53.3 |  |  | 3.7 | 57.0 | 51.8 | 57.1 | 53.3 | 55.0 | 52.9 | 53.6 | set partner |  |
| 130 | Cord of Elements (16673) | 49.1 |  |  | 3.0 | 52.1 | 47.7 | 52.1 | 47.0 | 47.8 | 47.9 | 48.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Wildheart Belt (16716) | 20.9 |  |  | 14.5 | 35.4 | 32.7 | 35.5 | 32.6 | 33.1 | 32.7 | 32.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Dreadmist Belt (16702) | 20.5 |  |  | 3.0 | 23.5 | 20.8 | 23.6 | 21.1 | 21.6 | 20.9 | 21.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 202 | Magister's Belt (16685) | 14.4 |  |  | 3.0 | 17.4 | 15.5 | 17.4 | 15.4 | 15.8 | 15.4 | 15.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 212 | Devout Belt (16696) | 10.2 |  |  | 3.0 | 13.2 | 11.9 | 13.2 | 11.8 | 12.0 | 11.9 | 11.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (41 of 2133 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 164.3 |  |  |  | 164.3 | 258.2 | 166.8 | 152.0 | 154.8 | 155.5 | 157.6 | top, current | yes |
| 2 | Legplates of Glory (280901) | 185.2 |  |  | 15.5 | 200.7 | 239.0 | 202.5 | 178.2 | 189.1 | 182.4 | 181.3 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 3 | Outrider's Plate Legguards (22651) | 198.0 |  |  |  | 198.0 | 233.8 | 199.4 | 182.1 | 185.6 | 184.5 | 186.4 | top |  |
| 4 | Greatbear Legguards (278958) | 212.0 |  |  |  | 212.0 | 190.3 | 212.8 | 181.5 | 205.1 | 192.3 | 185.9 | top |  |
| 5 | Mortal King Legguards (278486) | 210.2 |  |  |  | 210.2 | 194.0 | 210.7 | 189.7 | 200.1 | 192.6 | 192.0 | top |  |
| 6 | Legplates of Glory (273944) | 170.9 |  |  |  | 170.9 | 205.1 | 172.6 | 150.1 | 160.3 | 154.0 | 152.9 | top |  |
| 7 | Handcrafted Mastersmith Leggings (13498) | 201.8 |  |  |  | 201.8 | 178.4 | 201.8 | 180.3 | 186.7 | 189.6 | 192.0 | top, guide |  |
| 8 | Legplates of Valor (16732) | 184.9 |  |  | 15.4 | 200.3 | 187.5 | 200.6 | 182.3 | 190.5 | 190.2 | 190.8 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Outrider's Chain Leggings (22673) | 152.7 |  |  |  | 152.7 | 195.9 | 155.1 | 129.9 | 150.9 | 132.4 | 128.0 | top |  |
| 10 | Azerothium Legplates (279265) | 188.6 |  |  |  | 188.6 | 174.2 | 189.2 | 166.0 | 177.6 | 169.8 | 168.2 | top, guide |  |
| 11 | Legguards of Heroism (226868) | 173.6 |  |  | 13.6 | 187.2 | 173.3 | 187.4 | 165.0 | 175.3 | 175.2 | 173.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 12 | Legplates of Heroism (226859) | 164.3 |  |  | 13.6 | 177.9 | 166.1 | 178.3 | 159.9 | 167.9 | 163.7 | 163.0 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 13 | Talusguard Legplates (278920) | 169.7 |  |  |  | 169.7 | 154.1 | 170.3 | 144.4 | 156.8 | 150.9 | 144.6 | top |  |
| 14 | Cloudkeeper Legplates (14554) | 169.6 |  |  |  | 169.6 | 157.2 | 170.2 | 147.5 | 159.9 | 151.5 | 149.4 | top |  |
| 15 | Undertow Legplates (278932) | 169.2 |  |  |  | 169.2 | 156.8 | 169.2 | 157.1 | 160.0 | 159.7 | 161.7 | top |  |
| 16 | Legplates of Reinforced Crystal (280024) | 155.4 |  |  |  | 155.4 | 141.3 | 155.4 | 141.8 | 144.8 | 143.5 | 145.0 | top, guide |  |
| 17 | Legguards of Bitter Cold (278611) | 155.0 |  |  |  | 155.0 | 142.8 | 155.0 | 146.1 | 148.3 | 147.1 | 148.3 | top |  |
| 18 | Nightsaber Leggings (279488) | 109.7 |  |  |  | 109.7 | 154.5 | 111.9 | 92.0 | 107.6 | 93.6 | 89.7 | top |  |
| 19 | Legguards of Glory (280907) | 149.9 |  |  | 2.1 | 152.0 | 140.7 | 152.7 | 119.5 | 141.1 | 127.7 | 118.3 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 20 | Kaldorei Resistance Leggings (278511) | 148.1 |  |  |  | 148.1 | 137.1 | 148.5 | 133.6 | 141.3 | 135.9 | 134.7 | top |  |
| 21 | Outrider's Leather Pants (22740) | 142.9 |  |  |  | 142.9 | 132.4 | 143.8 | 124.4 | 141.5 | 125.2 | 121.4 | top |  |
| 22 | Eldritch Reinforced Legplates (18380) | 143.7 |  |  |  | 143.7 | 130.5 | 143.7 | 130.6 | 133.5 | 132.2 | 133.6 | top |  |
| 23 | Leggings of the White Summit (278319) | 142.4 |  |  |  | 142.4 | 130.5 | 142.4 | 136.1 | 138.1 | 135.7 | 136.5 | top |  |
| 26 | Lightforge Legplates (16728) | 134.6 |  |  | 3.0 | 137.6 | 127.3 | 137.9 | 121.7 | 128.1 | 125.0 | 124.7 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Blademaster Leggings (12963) | 82.3 |  |  |  | 82.3 | 133.1 | 84.1 | 63.7 | 83.8 | 72.0 | 67.2 | guide |  |
| 33 | Legplates of Vigilance (22328) | 88.1 |  |  |  | 88.1 | 132.2 | 89.9 | 60.3 | 78.3 | 67.4 | 59.9 | guide |  |
| 36 | Bloodmail Legguards (14612) | 111.3 |  |  | 17.2 | 128.5 | 120.5 | 128.9 | 115.9 | 123.3 | 117.9 | 116.6 | set partner |  |
| 38 | Imperial Plate Leggings (12429) | 113.3 |  |  | 15.3 | 128.6 | 118.3 | 128.6 | 116.7 | 118.4 | 119.1 | 120.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 43 | Black Dragonscale Leggings (15052) | 104.2 |  |  | 19.6 | 123.8 | 113.1 | 123.8 | 113.1 | 114.7 | 114.9 | 116.2 | set partner |  |
| 46 | Savage Gladiator Leggings (11728) | 117.9 |  |  |  | 117.9 | 109.6 | 118.5 | 102.9 | 113.5 | 105.0 | 102.7 | unvalued: set not in the sim |  |
| 54 | Beaststalker's Pants (16678) | 100.4 |  |  | 13.2 | 113.5 | 108.2 | 114.3 | 96.6 | 111.1 | 99.5 | 95.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Defias Enforcer's Legguards (276746) | 60.5 |  |  |  | 60.5 | 107.2 | 62.4 | 45.1 | 56.9 | 47.3 | 45.3 | unvalued: set not in the sim |  |
| 70 | Blessed Plate Leggings (250591) | 88.2 |  |  | 17.7 | 105.9 | 96.4 | 105.9 | 94.0 | 95.8 | 95.8 | 96.6 | set partner |  |
| 90 | Shadowcraft Pants (16709) | 80.9 |  |  | 13.2 | 94.1 | 89.4 | 94.9 | 79.7 | 93.6 | 81.3 | 77.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Krol'dok Warplate Legplates (287013) | 86.8 |  |  |  | 86.8 | 78.7 | 87.0 | 69.0 | 78.9 | 73.2 | 69.3 | unvalued: set not in the sim |  |
| 107 | Stormshroud Pants (15057) | 77.1 |  |  | 6.2 | 83.3 | 78.9 | 83.5 | 73.3 | 84.9 | 76.1 | 74.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 114 | Wildheart Kilt (16719) | 65.7 |  |  | 14.5 | 80.3 | 74.6 | 80.3 | 75.7 | 76.4 | 76.3 | 76.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Magister's Leggings (16687) | 27.3 |  |  | 3.0 | 30.3 | 74.5 | 31.5 | 27.0 | 27.8 | 27.2 | 27.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Kilt of Elements (16668) | 38.8 |  |  | 3.0 | 41.8 | 37.0 | 41.8 | 34.1 | 35.4 | 35.3 | 36.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Dreadmist Leggings (16699) | 30.0 |  |  | 3.0 | 33.0 | 29.1 | 33.0 | 29.7 | 30.4 | 29.5 | 29.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Devout Skirt (16694) | 24.8 |  |  | 3.0 | 27.8 | 24.6 | 27.8 | 24.9 | 25.4 | 24.8 | 24.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (44 of 1785 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Earthshaker Sabatons (278961) | 193.6 |  |  |  | 193.6 | 167.7 | 193.7 | 169.6 | 176.6 | 178.3 | 180.9 | top |  |
| 2 | Battleboots of Heroism (226857) | 121.8 |  |  | 13.6 | 135.4 | 177.4 | 136.7 | 123.5 | 125.4 | 126.0 | 127.1 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Sabatons of Glory (280906) | 174.0 |  |  | 2.1 | 176.1 | 155.5 | 176.4 | 147.8 | 162.9 | 157.8 | 154.6 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 4 | Greaves of Glory (280900) | 153.8 |  |  | 15.5 | 169.3 | 156.5 | 169.3 | 157.7 | 160.4 | 159.5 | 160.9 | top, guide: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 5 | Sabatons of Glory (273951) | 157.5 |  |  |  | 157.5 | 139.0 | 157.8 | 132.0 | 145.4 | 140.9 | 138.0 | top |  |
| 6 | Furbolg Berserker's Boots (287033) | 155.6 |  |  |  | 155.6 | 136.7 | 155.7 | 138.1 | 143.9 | 147.1 | 149.1 | top, current |  |
| 7 | Sabatons of Heroism (226871) | 109.8 |  |  | 13.6 | 123.4 | 149.5 | 124.4 | 108.1 | 113.3 | 111.0 | 110.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Ashleaf Treads (278409) | 94.4 |  |  |  | 94.4 | 144.9 | 96.1 | 82.0 | 90.5 | 84.8 | 81.3 | top |  |
| 9 | Greaves of Glory (273947) | 142.7 |  |  |  | 142.7 | 130.9 | 142.7 | 132.1 | 134.6 | 133.7 | 135.0 | top |  |
| 10 | Bloodmail Boots (14616) | 76.5 |  |  | 17.2 | 93.7 | 140.8 | 95.2 | 84.1 | 89.4 | 86.0 | 85.4 | top |  |
| 11 | Summitrider Footpads (278274) | 47.4 |  |  |  | 47.4 | 136.4 | 49.8 | 41.3 | 42.8 | 41.7 | 42.2 | top |  |
| 12 | Boots of Emerald Lightning (278444) | 88.0 |  |  |  | 88.0 | 134.5 | 90.0 | 71.9 | 84.4 | 74.3 | 71.6 | top |  |
| 13 | Rootbreaker Boots (278214) | 133.6 |  |  |  | 133.6 | 123.5 | 134.0 | 116.8 | 125.3 | 120.0 | 118.9 | top |  |
| 14 | Defiler's Plate Greaves (20208) | 113.4 |  |  | 12.5 | 126.0 | 117.6 | 126.3 | 111.1 | 118.8 | 114.0 | 112.9 | top |  |
| 15 | Pulsewalker Boots (278919) | 123.3 |  |  |  | 123.3 | 114.7 | 124.1 | 106.7 | 121.5 | 107.9 | 104.9 | top |  |
| 16 | Monolith Sabatons (278439) | 123.4 |  |  |  | 123.4 | 114.1 | 123.7 | 102.9 | 114.7 | 108.6 | 103.8 | top |  |
| 17 | Stillwater Striders (278930) | 111.8 |  |  |  | 111.8 | 104.5 | 112.6 | 98.0 | 112.5 | 98.6 | 95.3 | top |  |
| 18 | Boots of Valor (16734) | 96.6 |  |  | 15.4 | 112.0 | 103.1 | 112.2 | 97.7 | 103.9 | 100.2 | 99.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Depleted Thorium Sabatons (279263) | 111.5 |  |  |  | 111.5 | 100.9 | 111.6 | 99.3 | 101.1 | 101.4 | 102.3 | top |  |
| 20 | Windreaver Greaves (13967) | 61.6 |  |  |  | 61.6 | 111.5 | 63.5 | 48.5 | 59.9 | 51.1 | 48.5 | top, guide |  |
| 21 | Drudge Boots (21532) | 109.8 |  |  |  | 109.8 | 102.0 | 110.4 | 97.3 | 107.2 | 98.6 | 96.2 | top |  |
| 22 | Defiler's Lamellar Greaves (20181) | 107.7 |  |  |  | 107.7 | 100.1 | 108.1 | 93.4 | 100.9 | 96.4 | 95.3 | top |  |
| 23 | Sapphiron's Scale Boots (13070) | 107.7 |  |  |  | 107.7 | 99.3 | 108.0 | 94.5 | 100.5 | 96.9 | 96.2 | top, guide |  |
| 24 | Ribsteel Footguards (13259) | 107.6 |  |  |  | 107.6 | 98.4 | 107.9 | 93.0 | 99.8 | 95.3 | 94.4 | top, guide |  |
| 25 | Foreststalker Treads (278480) | 105.7 |  |  |  | 105.7 | 97.7 | 106.3 | 93.8 | 105.2 | 93.8 | 91.5 | top |  |
| 26 | Battlechaser's Greaves (12555) | 105.5 |  |  |  | 105.5 | 98.3 | 105.9 | 91.8 | 99.7 | 94.6 | 93.3 | top |  |
| 27 | Grimy Metal Boots (18521) | 102.7 |  |  |  | 102.7 | 95.9 | 102.9 | 83.6 | 94.3 | 90.5 | 88.7 | guide |  |
| 30 | Imperial Plate Boots (12426) | 82.0 |  |  | 15.3 | 97.2 | 89.8 | 97.3 | 88.4 | 89.6 | 90.2 | 90.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 37 | Defiler's Leather Boots (20186) | 78.9 |  |  | 12.5 | 91.4 | 85.5 | 91.8 | 81.3 | 88.5 | 82.4 | 80.8 | set partner |  |
| 40 | Lightforge Boots (16725) | 88.1 |  |  | 3.0 | 91.1 | 82.3 | 91.1 | 80.7 | 82.2 | 82.5 | 83.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Savage Gladiator Greaves (11731) | 90.4 |  |  |  | 90.4 | 84.3 | 90.9 | 78.5 | 87.3 | 80.3 | 78.3 | unvalued: set not in the sim |  |
| 42 | Blessed Plate Boots (250587) | 72.8 |  |  | 17.7 | 90.4 | 84.4 | 90.4 | 83.0 | 84.0 | 84.8 | 85.5 | set partner |  |
| 44 | Shadowcraft Boots (16711) | 64.1 |  |  | 13.2 | 77.3 | 89.7 | 78.3 | 65.6 | 77.2 | 67.1 | 64.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Beaststalker's Boots (16675) | 72.8 |  |  | 13.2 | 86.0 | 81.5 | 86.6 | 72.0 | 83.9 | 74.0 | 71.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Defiler's Chain Greaves (20154) | 72.1 |  |  | 12.5 | 84.6 | 78.8 | 85.1 | 71.9 | 80.9 | 73.4 | 71.4 | set partner |  |
| 53 | Defiler's Mail Greaves (20199) | 72.1 |  |  | 12.5 | 84.6 | 78.8 | 85.1 | 71.9 | 80.9 | 73.4 | 71.4 | set partner |  |
| 79 | Defiler's Lizardhide Boots (20167) | 71.0 |  |  | 3.7 | 74.7 | 68.9 | 75.0 | 66.2 | 71.3 | 67.1 | 66.1 | set partner |  |
| 119 | Defias Enforcer's Prowlers (287021) | 63.2 |  |  |  | 63.2 | 57.6 | 63.2 | 59.2 | 60.0 | 59.4 | 59.6 | unvalued: set not in the sim |  |
| 164 | Boots of Elements (16670) | 39.4 |  |  | 3.0 | 42.4 | 39.9 | 42.7 | 34.2 | 39.6 | 35.9 | 34.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Wildheart Boots (16715) | 24.0 |  |  | 14.5 | 38.6 | 35.4 | 38.6 | 35.1 | 35.7 | 35.3 | 35.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Dreadmist Sandals (16704) | 30.8 |  |  | 3.0 | 33.8 | 29.7 | 33.8 | 30.6 | 31.3 | 30.3 | 30.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Devout Sandals (16691) | 18.2 |  |  | 3.0 | 21.2 | 18.8 | 21.2 | 19.0 | 19.4 | 19.0 | 19.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Stormcloth Boots (10039) | 19.5 |  |  |  | 19.5 | 17.0 | 19.6 | 17.5 | 17.9 | 17.3 | 17.4 | unvalued: set not in the sim |  |
| 226 | Magister's Boots (16682) | 16.5 |  |  | 3.0 | 19.5 | 17.5 | 19.5 | 17.5 | 17.9 | 17.5 | 17.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (35 of 831 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of the Better Half (284716) | 152.8 |  |  |  | 152.8 | 133.1 | 152.9 | 140.3 | 146.2 | 148.1 | 149.7 | top, unvalued: set not in the sim | yes |
| 2 | Gloomrunner's Ring (278426) | 48.9 |  |  |  | 48.9 | 124.9 | 51.2 | 41.5 | 49.1 | 42.2 | 40.4 | top |  |
| 3 | Ring of Violet Diamonds (278921) | 122.4 |  |  |  | 122.4 | 107.3 | 122.5 | 113.0 | 117.7 | 119.8 | 121.2 | top |  |
| 4 | Don Julio's Band (19325) | 64.6 |  |  |  | 64.6 | 112.1 | 65.9 | 63.0 | 64.6 | 62.2 | 62.9 | top, current | yes |
| 5 | Warden's Signet of Ferocity (275981) | 62.2 |  |  |  | 62.2 | 110.3 | 63.5 | 60.1 | 60.7 | 60.2 | 60.4 | top |  |
| 6 | Warden's Signet of Vigilance (275984) | 105.7 |  |  |  | 105.7 | 89.6 | 106.0 | 86.8 | 100.4 | 95.0 | 91.6 | top, guide |  |
| 7 | Watcher's Signet of Ferocity (275976) | 56.2 |  |  |  | 56.2 | 104.6 | 57.5 | 54.1 | 54.8 | 54.3 | 54.5 | top |  |
| 8 | Watcher's Signet of Vigilance (275980) | 102.8 |  |  |  | 102.8 | 87.1 | 103.1 | 84.1 | 97.8 | 92.5 | 89.1 | top |  |
| 9 | Tracker's Signet of Vigilance (275975) | 99.3 |  |  |  | 99.3 | 84.0 | 99.6 | 81.8 | 94.3 | 89.9 | 87.1 | top |  |
| 10 | Tracker's Signet of Ferocity (275972) | 46.4 |  |  |  | 46.4 | 95.6 | 47.7 | 44.6 | 45.2 | 44.8 | 45.0 | top |  |
| 11 | Initiate's Signet of Vigilance (275971) | 93.0 |  |  |  | 93.0 | 78.4 | 93.2 | 76.8 | 88.2 | 84.8 | 82.5 | top |  |
| 12 | Cutthroat's Signet (272408) | 42.2 |  |  |  | 42.2 | 92.8 | 43.9 | 35.2 | 43.1 | 36.0 | 34.0 | top, guide |  |
| 13 | Initiate's Signet of Ferocity (275968) | 40.4 |  |  |  | 40.4 | 90.0 | 41.7 | 38.7 | 39.3 | 38.9 | 39.1 | top |  |
| 14 | Band of the Bound Wyrm (278395) | 28.3 |  |  |  | 28.3 | 88.2 | 29.9 | 25.9 | 26.6 | 25.7 | 25.9 | top |  |
| 15 | Ring of Last Light (278311) | 85.9 |  |  |  | 85.9 | 79.8 | 85.9 | 84.9 | 86.1 | 84.1 | 84.7 | top |  |
| 16 | Blackstone Ring (17713) | 34.7 |  |  |  | 34.7 | 85.0 | 36.0 | 33.5 | 33.9 | 33.8 | 34.0 | top, guide |  |
| 17 | Tarnished Elven Ring (18500) | 22.8 |  |  |  | 22.8 | 75.2 | 24.4 | 18.4 | 23.9 | 19.3 | 17.9 | top |  |
| 18 | Venomvessel Ring (280015) | 19.1 |  |  |  | 19.1 | 74.7 | 20.5 | 17.2 | 17.9 | 17.2 | 17.4 | top, guide |  |
| 19 | Loop of Lingering Echoes (278433) | 72.5 |  |  |  | 72.5 | 68.4 | 72.5 | 72.7 | 73.7 | 72.2 | 72.7 | top |  |
| 20 | Myrmidon's Signet (2246) | 67.8 |  |  |  | 67.8 | 63.0 | 68.1 | 63.1 | 67.1 | 63.2 | 62.1 | top, current |  |
| 21 | Ring of Root and Star (278506) | 67.4 |  |  |  | 67.4 | 63.3 | 67.8 | 59.4 | 67.5 | 60.8 | 57.5 | top |  |
| 22 | Rune Band of Wizardry (22339) | 16.0 |  |  |  | 16.0 | 67.0 | 17.3 | 14.7 | 15.1 | 14.7 | 14.9 | top, guide |  |
| 23 | Legionnaire's Band (19510) | 65.5 |  |  |  | 65.5 | 62.3 | 65.9 | 60.4 | 66.2 | 61.0 | 59.4 | top |  |
| 24 | Signet of the Soulless Rider (284102) | 39.3 |  |  |  | 39.3 | 64.0 | 40.0 | 39.2 | 39.1 | 39.7 | 40.0 | unvalued: set not in the sim |  |
| 25 | Nighthunt Signet (278547) | 59.0 |  |  |  | 59.0 | 55.4 | 59.4 | 53.7 | 58.8 | 54.1 | 53.1 | top |  |
| 26 | Nordrassil's Ward (279518) | 58.5 |  |  |  | 58.5 | 53.8 | 58.7 | 47.6 | 56.5 | 50.1 | 45.7 | top |  |
| 27 | Painweaver Band (13098) | 57.7 |  |  |  | 57.7 | 53.0 | 57.8 | 56.9 | 58.2 | 55.8 | 56.2 | top, guide |  |
| 29 | Band of the Ogre King (18522) | 56.4 |  |  |  | 56.4 | 52.2 | 56.4 | 54.9 | 55.1 | 54.8 | 54.9 | top, guide |  |
| 31 | Ring of Feral Hunger (279512) | 55.2 |  |  |  | 55.2 | 51.1 | 55.2 | 53.8 | 54.0 | 53.7 | 53.8 | top |  |
| 32 | Queen Guard's Royal Seal (284282) | 54.1 |  |  |  | 54.1 | 51.4 | 54.3 | 50.3 | 54.5 | 50.8 | 49.7 | top |  |
| 34 | Engraved Band (260219) | 53.3 |  |  |  | 53.3 | 50.6 | 53.3 | 53.5 | 53.9 | 53.5 | 53.8 | top |  |
| 37 | Warden's Signet of Brilliance (275982) | 52.0 |  |  |  | 52.0 | 47.1 | 52.1 | 50.8 | 52.2 | 49.4 | 49.8 | top |  |
| 42 | Band of Flesh (13373) | 48.1 |  |  |  | 48.1 | 43.7 | 48.2 | 44.2 | 46.3 | 44.2 | 43.8 | guide |  |
| 48 | Ezra's Seal of Authenticity (276396) | 45.5 |  |  |  | 45.5 | 43.1 | 45.7 | 37.6 | 45.5 | 40.3 | 37.2 | guide |  |
| 157 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (66 of 116 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 202.3 |  |  | 202.3 | 202.3 | 202.3 | 202.3 | 202.3 | 202.3 | 202.3 | top, current | yes |
| 2 | Adaptive Combat Assistant (272437) | 82.5 | 26.4 |  |  | 108.8 | 94.4 | 108.9 | 98.3 | 103.7 | 105.3 | 106.7 | top, current | yes |
| 3 | Royal Seal of Eldre'Thalas (18466) | 65.4 |  |  |  | 65.4 | 61.7 | 65.4 | 62.9 | 64.4 | 70.7 | 73.0 | top, guide |  |
| 4 | Prism of Duality (278304) | 3.7 |  |  |  | 3.7 | 66.8 | 5.2 | 3.1 | 3.4 | 3.5 | 3.7 | top |  |
| 5 | Smolderweb's Eye (13213) | 3.2 |  |  |  | 3.2 | 55.7 | 4.5 | 2.6 | 2.9 | 2.9 | 3.1 | top, guide |  |
| 6 | Rune of the Guard Captain (19120) | 18.3 |  |  |  | 18.3 | 54.4 | 19.2 | 17.9 | 18.1 | 18.3 | 18.5 | top, guide |  |
| 7 | Heart of Wyrmthalak (22321) | 6.0 | 39.0 |  |  | 44.9 | 41.5 | 44.9 | 41.3 | 41.9 | 41.4 | 42.0 | top, guide |  |
| 8 | Behemoth Bones (280065) | 39.1 |  |  |  | 39.1 | 37.4 | 39.1 | 39.2 | 39.2 | 39.5 | 39.5 | top, guide |  |
| 9 | Darkmoon Card: Maelstrom (19289) | 0.0 | 37.1 |  |  | 37.1 | 37.1 | 37.1 | 37.1 | 37.1 | 37.1 | 37.1 | top, guide |  |
| 10 | Hand of Justice (11815) | 13.8 | 21.5 |  |  | 35.3 | 34.7 | 35.3 | 35.3 | 35.3 | 35.4 | 35.4 | top, guide |  |
| 11 | Counterattack Lodestone (18537) | 34.5 |  |  |  | 34.5 | 33.0 | 34.5 | 34.6 | 34.5 | 34.9 | 34.9 | top, guide |  |
| 12 | The Hanging Thread (278939) | 34.5 |  |  |  | 34.5 | 33.0 | 34.5 | 34.6 | 34.5 | 34.9 | 34.9 | top |  |
| 13 | Blackhand's Breadth (13965) | 31.1 |  |  |  | 31.1 | 28.7 | 31.1 | 31.2 | 32.3 | 30.4 | 30.8 | top, guide |  |
| 14 | Lucky Shovelnose Tuft (280060) | 29.7 |  |  |  | 29.7 | 28.4 | 29.7 | 29.8 | 29.6 | 30.1 | 30.2 | top |  |
| 15 | Cannonball Runner (13382) | 1.5 |  |  |  | 1.5 | 27.8 | 2.2 | 1.3 | 1.4 | 1.4 | 1.6 | top, guide: unmodelled use |  |
| 16 | Vigilance Charm (18370) | 27.0 |  |  |  | 27.0 | 25.9 | 27.0 | 27.1 | 26.9 | 27.4 | 27.5 | top |  |
| 17 | Onyxia Blood Talisman (18406) | 24.9 |  |  |  | 24.9 | 19.4 | 25.4 | 4.2 | 20.6 | 8.3 | 1.3 | top |  |
| 18 | Mark of the Chosen (17774) | 0.0 | 24.9 |  |  | 24.9 | 24.9 | 24.9 | 24.9 | 24.9 | 24.9 | 24.9 | top |  |
| 19 | Scalding Flamehoof (280074) | 24.4 |  |  |  | 24.4 | 23.1 | 24.5 | 22.4 | 24.6 | 22.6 | 22.0 | top, guide |  |
| 20 | Thaelemaches' Talisman (276337) | 23.5 |  |  |  | 23.5 | 21.0 | 23.5 | 21.8 | 22.1 | 22.0 | 22.4 | top |  |
| 21 | Seed of Eternity (278208) | 20.5 |  |  |  | 20.5 | 19.3 | 20.8 | 10.3 | 21.0 | 13.1 | 7.4 | top |  |
| 22 | Winds of Tanaris (286556) | 18.8 |  |  |  | 18.8 | 17.6 | 18.8 | 18.4 | 18.6 | 18.6 | 18.6 | top |  |
| 23 | Bolt's Charged Eyeball (280032) | 0.0 | 18.3 |  |  | 18.3 | 18.3 | 18.3 | 18.3 | 18.3 | 18.3 | 18.3 | top |  |
| 24 | Jewel of the Guard Captain (270225) | 17.3 |  |  |  | 17.3 | 16.1 | 17.4 | 17.4 | 17.9 | 17.0 | 17.2 | top |  |
| 25 | Defiler's Talisman (20072) | 17.1 |  |  |  | 17.1 | 14.7 | 17.2 | 15.7 | 16.1 | 15.3 | 15.2 | unvalued: unmodelled use |  |
| 26 | Darkmoon Card: Heroism (19287) | 0.0 | 16.6 |  |  | 16.6 | 16.6 | 16.6 | 16.6 | 16.6 | 16.6 | 16.6 | top |  |
| 29 | Defiler's Talisman (21115) | 14.3 |  |  |  | 14.3 | 12.3 | 14.3 | 13.1 | 13.4 | 12.7 | 12.7 | unvalued: unmodelled use |  |
| 32 | Frostwolf Insignia Rank 6 (17909) | 8.7 |  |  |  | 8.7 | 11.9 | 9.1 | -6.6 | 11.8 | 1.2 | -4.5 | unvalued: unmodelled use |  |
| 33 | Defender's Grip Stabilizer (272440) | 8.1 |  |  |  | 8.1 | 9.1 | 8.5 | -3.6 | 9.9 | 0.5 | -7.0 | guide |  |
| 34 | Hyper-Radiant Flame Reflector (18638) | 8.2 |  |  |  | 8.2 | 3.5 | 8.2 | 3.3 | 4.1 | 3.3 | 4.3 | unvalued: unmodelled use |  |
| 36 | Glimmering Mithril Insignia (10418) | 7.7 |  |  |  | 7.7 | 6.8 | 7.7 | 5.8 | 6.0 | 6.2 | 6.4 | unvalued: unmodelled use |  |
| 39 | The Lion Horn of Stormwind (14557) | 5.0 |  |  |  | 5.0 | 5.6 | 5.2 | -2.2 | 6.1 | 0.3 | -4.3 | guide |  |
| 40 | Smotts' Compass (4130) | 4.3 |  |  |  | 4.3 | 5.9 | 4.6 | -3.3 | 5.9 | 0.6 | -2.2 | guide |  |
| 41 | Mark of Tyranny (13966) | 4.3 |  |  |  | 4.3 | 5.9 | 4.6 | -3.3 | 5.9 | 0.6 | -2.2 | guide |  |
| 42 | Frostwolf Insignia Rank 3 (17906) | 4.3 |  |  |  | 4.3 | 5.9 | 4.6 | -3.3 | 5.9 | 0.6 | -2.2 | unvalued: unmodelled use |  |
| 43 | Frostwolf Insignia Rank 4 (17907) | 4.3 |  |  |  | 4.3 | 5.9 | 4.6 | -3.3 | 5.9 | 0.6 | -2.2 | unvalued: unmodelled use |  |
| 44 | Frostwolf Insignia Rank 5 (17908) | 4.3 |  |  |  | 4.3 | 5.9 | 4.6 | -3.3 | 5.9 | 0.6 | -2.2 | unvalued: unmodelled use |  |
| 45 | Arena Grand Master (19024) | 4.3 |  |  |  | 4.3 | 5.9 | 4.6 | -3.3 | 5.9 | 0.6 | -2.2 | guide: unmodelled use |  |
| 48 | Force of Will (11810) | 2.5 | 1.0 |  |  | 3.5 | 3.8 | 3.6 | -0.1 | 4.1 | 1.2 | -1.1 | guide |  |
| 54 | Infernal Lasso (219345) | 1.8 |  |  |  | 1.8 | 1.7 | 1.8 | 1.8 | 1.8 | 1.8 | 1.8 | unvalued: unmodelled use |  |
| 63 | Heart of Noxxion (17744) | 0.3 |  |  |  | 0.3 | 0.0 | 0.3 | 0.0 | 0.1 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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

## mainhand (43 of 756 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Alcor's Sunrazor (14555) | 4.6 | 28.6 |  |  | 33.2 | 30.6 | 33.2 | 30.4 | 30.9 | 30.5 | 31.0 | top, current | yes |
| 2 | Secare'alas, Edge of Shattering Skies (278461) | 14.5 |  | -57.5 |  | -43.0 | 8.0 | -41.7 | -44.5 | -44.0 | -44.5 | -44.3 | top |  |
| 3 | Pip's Skinner (12709) | 23.0 |  | -24.0 |  | -1.0 | -2.0 | -1.0 | -1.0 | -1.0 | -0.8 | -0.8 | top |  |
| 4 | Bonescraper (13368) | 34.5 |  | -45.0 |  | -10.5 | -12.0 | -10.5 | -10.5 | -10.5 | -10.2 | -10.1 | top |  |
| 5 | Felstriker (12590) | 0.0 | 63.0 | -84.6 |  | -21.6 | -21.6 | -21.6 | -21.6 | -21.6 | -21.6 | -21.6 | top, guide |  |
| 6 | Dark Whisper Blade (20720) | 12.8 |  | -38.4 |  | -25.6 | -27.0 | -25.5 | -26.3 | -26.1 | -26.5 | -26.5 | top |  |
| 7 | Frightalon (14024) | 23.0 |  | -49.5 |  | -26.5 | -27.5 | -26.5 | -26.5 | -26.5 | -26.3 | -26.3 | top |  |
| 8 | Eskhandar's Right Claw (18203) | 0.0 | 60.1 | -97.6 | 10.6 | -26.9 | -26.9 | -26.9 | -26.9 | -26.9 | -26.9 | -26.9 | top |  |
| 9 | Flurry Axe (871) | 0.0 | 108.9 | -136.9 |  | -28.0 | -28.0 | -28.0 | -28.0 | -28.0 | -28.0 | -28.0 | top |  |
| 10 | Iceblade Hacker (13952) | 0.0 | 274.0 | -324.8 |  | -50.8 | -50.8 | -50.8 | -50.8 | -50.8 | -50.8 | -50.8 | top, guide |  |
| 11 | Julie's Dagger (6660) | 0.0 |  | -52.6 |  | -52.6 | -52.6 | -52.6 | -52.6 | -52.6 | -52.6 | -52.6 | top, unvalued: unmodelled chance on hit |  |
| 12 | King Mosh's Tooth (286613) | 36.7 |  | -94.1 |  | -57.5 | -58.3 | -57.1 | -61.7 | -56.0 | -61.0 | -62.7 | top |  |
| 13 | Hookfang Shanker (11635) | 0.0 | 19.1 | -76.4 |  | -57.3 | -57.3 | -57.3 | -57.3 | -57.3 | -57.3 | -57.3 | top |  |
| 14 | Blood Talon (12795) | 0.0 | 14.2 | -74.0 |  | -59.8 | -59.8 | -59.8 | -59.8 | -59.8 | -59.8 | -59.8 | top |  |
| 15 | Scarlet Kris (5267) | 34.0 |  | -96.3 |  | -62.3 | -64.5 | -61.9 | -67.4 | -61.9 | -67.2 | -68.8 | top |  |
| 16 | Tooth of the Matriarch (280021) | 35.5 |  | -108.8 |  | -73.3 | -74.9 | -73.0 | -77.3 | -71.4 | -77.2 | -78.6 | top |  |
| 17 | Shadowblade (2163) | 13.0 | 22.0 | -160.4 |  | -125.5 | -73.0 | -124.0 | -127.9 | -125.0 | -127.3 | -127.9 | top |  |
| 18 | Scout's Blade (19542) | 32.8 |  | -107.3 |  | -74.5 | -75.8 | -74.1 | -80.2 | -73.2 | -79.6 | -81.7 | top |  |
| 19 | Darrowspike (13984) | 0.0 | 26.0 | -99.7 |  | -73.6 | -73.6 | -73.6 | -73.6 | -73.6 | -73.6 | -73.6 | top |  |
| 20 | Tunnelweb Pincer (280085) | 38.6 |  | -115.6 |  | -77.1 | -79.8 | -76.8 | -80.7 | -76.3 | -81.0 | -81.9 | top |  |
| 21 | Bone Slicing Hatchet (18737) | 32.8 |  | -113.0 |  | -80.1 | -81.4 | -79.7 | -85.8 | -78.9 | -85.3 | -87.4 | top |  |
| 29 | Silent Fang (13953) | 0.0 |  | -98.9 |  | -98.9 | -98.9 | -98.9 | -98.9 | -98.9 | -98.9 | -98.9 | unvalued: unmodelled chance on hit |  |
| 32 | Talon of Tor'Rel (280012) | 25.6 |  | -126.5 |  | -101.0 | -102.8 | -101.0 | -101.6 | -101.4 | -101.6 | -101.6 | guide |  |
| 34 | Ironfoe (11684) | 0.0 | 142.6 | -246.7 |  | -104.1 | -104.1 | -104.1 | -104.1 | -104.1 | -104.1 | -104.1 | guide |  |
| 36 | Mirah's Song (15806) | 42.1 |  | -149.4 |  | -107.3 | -108.5 | -107.0 | -110.8 | -106.2 | -110.0 | -111.4 | guide |  |
| 40 | Ironwood Blade (279259) | 41.8 |  | -201.2 |  | -159.4 | -110.1 | -158.0 | -161.2 | -160.7 | -161.1 | -160.9 | guide |  |
| 42 | Enchanted Azsharite Felbane Dagger (10697) | 20.7 |  | -134.9 |  | -114.1 | -115.1 | -114.1 | -114.1 | -114.1 | -113.9 | -113.9 | unvalued: unmodelled use |  |
| 47 | Quel'Serrar (18348) | 15.7 | 20.2 | -153.8 |  | -117.9 | -120.1 | -117.9 | -119.2 | -118.9 | -119.6 | -119.6 | guide |  |
| 51 | Greenhammer (279261) | 36.0 |  | -206.6 |  | -170.6 | -120.6 | -169.0 | -175.6 | -170.8 | -175.3 | -176.4 | guide |  |
| 82 | Scaleguard Scimitar (280022) | 53.5 |  | -219.0 |  | -165.5 | -169.1 | -165.5 | -167.3 | -166.5 | -164.3 | -163.4 | guide |  |
| 94 | Hurd Smasher (13198) | 0.0 |  | -182.0 |  | -182.0 | -182.0 | -182.0 | -182.0 | -182.0 | -182.0 | -182.0 | unvalued: unmodelled chance on hit |  |
| 104 | Fist of Stone (17733) | 15.7 |  | -208.7 |  | -193.0 | -195.2 | -193.0 | -194.3 | -194.0 | -194.7 | -194.8 | unvalued: unmodelled chance on hit |  |
| 105 | Cinderedge Crescent (280029) | 45.9 |  | -239.3 |  | -193.4 | -197.3 | -193.4 | -194.5 | -193.7 | -195.1 | -194.9 | guide |  |
| 110 | Thrash Blade (17705) | 0.0 | 123.5 | -320.9 |  | -197.4 | -197.4 | -197.4 | -197.4 | -197.4 | -197.4 | -197.4 | guide |  |
| 122 | Fist of Stone (17943) | 3.1 |  | -208.1 |  | -205.1 | -205.4 | -205.1 | -205.8 | -205.7 | -205.6 | -205.6 | unvalued: unmodelled chance on hit |  |
| 127 | Jang'thraze the Protector (9380) | 0.0 |  | -209.1 |  | -209.1 | -209.1 | -209.1 | -209.1 | -209.1 | -209.1 | -209.1 | unvalued: unmodelled use, chance on hit |  |
| 128 | Jang'thraze the Protector (11086) | 0.0 |  | -209.1 |  | -209.1 | -209.1 | -209.1 | -209.1 | -209.1 | -209.1 | -209.1 | unvalued: unmodelled use, chance on hit |  |
| 133 | Fist of the Damned (10804) | 1.2 |  | -223.0 |  | -221.7 | -221.6 | -221.7 | -223.5 | -221.5 | -222.9 | -224.1 | unvalued: unmodelled chance on hit |  |
| 145 | Krol Blade (2244) | 57.1 |  | -286.6 |  | -229.5 | -233.6 | -229.5 | -229.9 | -228.8 | -230.7 | -230.3 | guide |  |
| 158 | Blade of Senseless Slaughter (284101) | 44.7 |  | -281.5 |  | -236.7 | -239.1 | -236.6 | -238.8 | -236.7 | -238.4 | -239.0 | unvalued: set not in the sim |  |
| 160 | Dal'Rend's Sacred Charge (12940) | 41.9 |  | -282.4 |  | -240.6 | -243.4 | -240.6 | -240.4 | -239.4 | -241.1 | -240.7 | guide |  |
| 212 | Demonfork (12621) | 0.0 |  | -299.9 |  | -299.9 | -299.9 | -299.9 | -299.9 | -299.9 | -299.9 | -299.9 | unvalued: unmodelled chance on hit |  |
| 216 | Serenity (12781) | 0.0 |  | -311.1 |  | -311.1 | -311.1 | -311.1 | -311.1 | -311.1 | -311.1 | -311.1 | unvalued: unmodelled chance on hit |  |

## offhand (23 of 1097 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Evergreen Shield (279262) | 341.1 |  |  |  | 341.1 | 308.0 | 340.9 | 288.3 | 298.3 | 310.1 | 318.0 | top, guide | yes |
| 2 | The Immovable Object (19321) | 339.4 |  |  |  | 339.4 | 308.3 | 339.2 | 288.5 | 298.0 | 316.2 | 325.1 | top, guide |  |
| 3 | Barrow Bastion (278992) | 315.1 |  |  |  | 315.1 | 286.4 | 315.4 | 249.0 | 273.4 | 277.6 | 278.7 | top |  |
| 4 | Crystalline Rampart (278658) | 310.9 |  |  |  | 310.9 | 306.7 | 311.4 | 258.0 | 267.0 | 280.9 | 288.5 | top |  |
| 5 | Intricately Runed Shield (18696) | 310.4 |  |  |  | 310.4 | 282.5 | 310.2 | 263.9 | 272.5 | 289.9 | 298.2 | top, guide |  |
| 6 | Dreadguard's Protector (18756) | 303.5 |  |  |  | 303.5 | 276.7 | 303.4 | 259.1 | 266.3 | 279.8 | 286.5 | top, guide |  |
| 7 | Barrier Shield (18499) | 301.9 |  |  |  | 301.9 | 272.8 | 302.2 | 256.3 | 266.1 | 283.3 | 286.7 | top, guide |  |
| 8 | Petrified Bark Shield (18352) | 295.4 |  |  |  | 295.4 | 269.2 | 295.2 | 250.2 | 258.6 | 276.4 | 284.6 | top |  |
| 9 | Blackskull Shield (1169) | 293.0 |  |  |  | 293.0 | 258.2 | 292.9 | 243.9 | 255.3 | 267.1 | 273.7 | top, current |  |
| 10 | Bulwark of Lost Seasons (278216) | 292.8 |  |  |  | 292.8 | 266.3 | 293.0 | 231.0 | 251.9 | 258.1 | 258.7 | top |  |
| 11 | Bloodfur Bulwark (280063) | 291.7 |  |  |  | 291.7 | 262.2 | 292.1 | 246.8 | 256.3 | 270.9 | 273.4 | top, guide |  |
| 12 | Raptorscale Bulwark (280014) | 290.1 |  |  |  | 290.1 | 264.6 | 290.2 | 241.4 | 253.0 | 263.4 | 267.9 | top |  |
| 13 | Fatebound Buckler (279831) | 290.1 |  |  |  | 290.1 | 264.8 | 290.1 | 247.0 | 256.9 | 268.3 | 274.3 | top |  |
| 14 | Avalanchion's Stony Hide (18673) | 289.5 |  |  |  | 289.5 | 262.0 | 289.4 | 244.1 | 252.3 | 266.5 | 273.7 | top, guide |  |
| 15 | Triumphant Shield of the Tiger (15687, suffix 699) | 285.8 |  |  |  | 285.8 | 262.0 | 286.0 | 240.5 | 253.1 | 260.9 | 265.4 | top |  |
| 16 | Observer's Shield (18485) | 256.2 |  |  |  | 256.2 | 284.1 | 257.4 | 211.6 | 219.3 | 231.6 | 238.2 | top, guide |  |
| 17 | Masterwork Shield of the Tiger (10271, suffix 698) | 283.8 |  |  |  | 283.8 | 260.1 | 284.0 | 238.9 | 251.0 | 259.2 | 263.9 | top |  |
| 18 | Hyperion Shield of the Tiger (10367, suffix 698) | 283.8 |  |  |  | 283.8 | 260.1 | 284.0 | 238.9 | 251.0 | 259.2 | 263.9 | top |  |
| 19 | Exalted Shield of the Tiger (14982, suffix 698) | 283.8 |  |  |  | 283.8 | 260.1 | 284.0 | 238.9 | 251.0 | 259.2 | 263.9 | top |  |
| 20 | Crest of Retribution (13375) | 281.0 |  |  |  | 281.0 | 254.7 | 281.2 | 238.5 | 246.3 | 259.1 | 262.6 | top |  |
| 21 | Mercurial Guard of the Tiger (10158, suffix 698) | 279.4 |  |  |  | 279.4 | 256.1 | 279.6 | 235.2 | 247.1 | 255.1 | 259.6 | top |  |
| 22 | Wall of the Dead (1979) | 273.9 |  |  |  | 273.9 | 248.2 | 273.8 | 232.1 | 239.1 | 250.1 | 256.0 | top |  |
| 24 | Draconian Deflector (12602) | 272.3 |  |  |  | 272.3 | 245.5 | 272.4 | 215.6 | 234.0 | 239.4 | 240.6 | guide |  |

## ranged (32 of 332 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 27.8 |  |  |  | 27.8 | 78.4 | 29.1 | 26.6 | 27.0 | 26.8 | 27.0 | top |  |
| 2 | Wraithfang Knives (278260) | 24.6 |  |  |  | 24.6 | 75.3 | 25.9 | 23.3 | 23.7 | 23.4 | 23.6 | top |  |
| 3 | Satyr's Bow (18323) | 7.7 |  |  |  | 7.7 | 60.1 | 9.0 | 7.2 | 7.5 | 7.5 | 7.8 | top, guide |  |
| 4 | Blackcrow (12651) | 8.7 |  |  |  | 8.7 | 56.0 | 9.9 | 7.1 | 8.9 | 7.5 | 7.2 | top, guide |  |
| 5 | Deep Jungle Rifle (280020) | 24.8 |  |  |  | 24.8 | 49.4 | 25.5 | 24.0 | 24.2 | 24.1 | 24.2 | top, guide |  |
| 6 | Bloodseeker (19107) | 35.4 |  |  |  | 35.4 | 34.4 | 35.6 | 32.7 | 36.3 | 33.4 | 32.3 | top, current | yes |
| 7 | Precisely Calibrated Boomstick (2100) | 29.4 |  |  |  | 29.4 | 28.0 | 29.6 | 26.7 | 30.9 | 26.7 | 25.7 | top, guide |  |
| 8 | Truesight Rifle (280083) | 30.5 |  |  |  | 30.5 | 28.1 | 30.5 | 30.1 | 30.7 | 29.6 | 29.8 | top, guide |  |
| 9 | Archstrike Bow of the Tiger (15289, suffix 684) | 28.0 |  |  |  | 28.0 | 27.2 | 28.2 | 25.7 | 28.8 | 26.3 | 25.3 | top |  |
| 10 | Crystal Slugthrower (20722) | 28.7 |  |  |  | 28.7 | 26.9 | 28.7 | 28.3 | 28.4 | 28.3 | 28.3 | top |  |
| 11 | Starlight Throwing Knives (278540) | 26.8 |  |  |  | 26.8 | 26.1 | 26.9 | 23.2 | 27.3 | 24.8 | 22.6 | top |  |
| 12 | Hawkeye Bow of Strength (15296, suffix 190) | 24.3 |  |  |  | 24.3 | 23.3 | 24.3 | 24.3 | 24.2 | 24.6 | 24.7 | top |  |
| 12 | Hawkeye Bow of the Tiger (15296, suffix 683) | 26.1 |  |  |  | 26.1 | 25.3 | 26.2 | 24.2 | 26.7 | 24.6 | 23.9 | top |  |
| 13 | Ankle Slicers (284587) | 26.7 |  |  |  | 26.7 | 24.3 | 26.7 | 25.6 | 25.9 | 25.4 | 25.4 | top |  |
| 14 | Eaglehorn Long Bow (13023) | 25.5 |  |  |  | 25.5 | 24.4 | 25.8 | 21.1 | 26.4 | 21.5 | 19.9 | top |  |
| 15 | Riphook (12653) | 25.3 |  |  |  | 25.3 | 24.2 | 25.3 | 25.3 | 25.3 | 25.6 | 25.6 | top |  |
| 16 | Guttbuster (13139) | 23.9 |  |  |  | 23.9 | 23.4 | 24.1 | 20.8 | 24.9 | 21.3 | 20.1 | top |  |
| 17 | Flightblade Throwing Axe (13173) | 24.3 |  |  |  | 24.3 | 23.3 | 24.3 | 24.3 | 24.2 | 24.6 | 24.7 | top |  |
| 18 | Willey's Portable Howitzer (13380) | 24.4 |  |  |  | 24.4 | 22.1 | 24.4 | 23.3 | 23.6 | 23.1 | 23.1 | top |  |
| 19 | Heartseeking Crossbow (13040) | 23.5 |  |  |  | 23.5 | 22.5 | 23.8 | 19.5 | 24.3 | 19.8 | 18.4 | top |  |
| 20 | Gorewood Bow (16996) | 24.2 |  |  |  | 24.2 | 22.1 | 24.3 | 21.9 | 23.8 | 21.8 | 21.4 | top, guide |  |
| 21 | Blasthorn Bow of Strength (15288, suffix 189) | 21.6 |  |  |  | 21.6 | 20.7 | 21.6 | 21.6 | 21.5 | 21.9 | 22.0 | top |  |
| 21 | Blasthorn Bow of the Tiger (15288, suffix 681) | 23.4 |  |  |  | 23.4 | 22.7 | 23.5 | 21.4 | 24.0 | 21.9 | 21.1 | top |  |
| 22 | Quillfire Bow of the Tiger (15295, suffix 681) | 23.4 |  |  |  | 23.4 | 22.7 | 23.5 | 21.4 | 24.0 | 21.9 | 21.1 | top |  |
| 23 | Burnside Rifle of Strength (15324, suffix 189) | 21.6 |  |  |  | 21.6 | 20.7 | 21.6 | 21.6 | 21.5 | 21.9 | 22.0 | top |  |
| 23 | Burnside Rifle of the Tiger (15324, suffix 681) | 23.4 |  |  |  | 23.4 | 22.7 | 23.5 | 21.4 | 24.0 | 21.9 | 21.1 | top |  |
| 24 | Sharpshooter Harquebus of Strength (15325, suffix 189) | 21.6 |  |  |  | 21.6 | 20.7 | 21.6 | 21.6 | 21.5 | 21.9 | 22.0 | top |  |
| 24 | Sharpshooter Harquebus of the Tiger (15325, suffix 681) | 23.4 |  |  |  | 23.4 | 22.7 | 23.5 | 21.4 | 24.0 | 21.9 | 21.1 | top |  |
| 25 | Vicious Throwing Stars (270106) | 23.4 |  |  |  | 23.4 | 22.7 | 23.5 | 21.4 | 24.0 | 21.9 | 21.1 | top |  |
| 29 | Burstshot Harquebus (13248) | 22.9 |  |  |  | 22.9 | 20.8 | 23.0 | 22.0 | 22.2 | 21.8 | 21.8 | top |  |
| 33 | Houndmaster's Bow (11628) | 21.9 |  |  |  | 21.9 | 21.0 | 21.9 | 21.9 | 21.9 | 22.2 | 22.2 | top |  |
| 35 | Unsophisticated Hand Cannon (18460) | 21.6 |  |  |  | 21.6 | 20.7 | 21.6 | 21.6 | 21.5 | 21.9 | 22.0 | top |  |

