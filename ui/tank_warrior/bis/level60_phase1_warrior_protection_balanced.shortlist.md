# Shortlist: warrior_protection_balanced

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `d89e2268fe1e1c5b6cb7`, in 5m25s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.2% (above 8% hit), Defense 332.0 (below 440 Defense), miss+dodge+parry+block 48.1% (below uncrushable).

Final set: hit 8.2% (above 8% hit), Defense 332.0 (below 440 Defense), miss+dodge+parry+block 48.1% (below uncrushable).

Weights per point (the six largest):

- current: Crit 32.6133, Expertise 26.7665, Parry 7.5160, Block 5.6584, Dodge 4.5121, BlockValue 2.9008
- below 8% hit: Hit 59.1138, Crit 29.9827, Expertise 25.8221, Parry 12.0764, Dodge 10.6614, Block 5.3393
- above 8% hit: Crit 31.5090, Expertise 24.0926, Parry 6.2845, Block 4.4526, Dodge 2.9404, BlockValue 2.8970
- below 440 Defense: Crit 33.0810, Expertise 23.5674, Parry 12.3929, Dodge 11.9394, Hit 7.7327, Block 3.3279
- above 440 Defense: Expertise 32.1659, Crit 31.5303, Parry 21.2334, Dodge 19.2198, Hit 5.3281, Agility 3.0454
- below uncrushable: Expertise 34.0380, Crit 31.6523, Parry 10.1068, Hit 8.5348, Dodge 8.5329, Block 7.4255
- above uncrushable: Expertise 35.4843, Crit 31.0832, Hit 5.3545, Parry 5.0753, BlockValue 3.4317, Dodge 3.1151

## head (42 of 2020 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 182.7 |  |  |  | 182.7 | 288.1 | 178.9 | 187.0 | 175.7 | 195.7 | 183.5 | top, guide |  |
| 2 | Greathelm of the Colossus (278258) | 182.9 |  |  |  | 182.9 | 235.1 | 180.2 | 177.7 | 170.2 | 193.6 | 183.4 | top |  |
| 3 | Helm of Glory (280904) | 217.7 |  |  | 13.3 | 231.0 | 221.4 | 225.9 | 221.6 | 214.8 | 231.3 | 223.7 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Helm of the Unbreakable (278315) | 215.7 |  |  |  | 215.7 | 212.0 | 206.3 | 204.3 | 220.0 | 231.1 | 217.7 | top, current | yes |
| 5 | Helm of the Executioner (22411) | 148.9 |  |  |  | 148.9 | 227.9 | 145.1 | 147.4 | 138.7 | 157.5 | 146.3 | top, guide |  |
| 6 | Greathelm of Glory (280910) | 210.0 |  |  | 2.5 | 212.5 | 210.7 | 203.3 | 203.3 | 219.4 | 227.1 | 210.0 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 7 | Crown of Heroism (226860) | 204.8 |  |  | 15.9 | 220.6 | 210.5 | 214.7 | 210.6 | 203.2 | 218.6 | 210.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Stalwart Helm (250599) | 109.6 |  |  |  | 109.6 | 220.5 | 108.0 | 113.0 | 104.7 | 124.0 | 113.0 | top |  |
| 9 | Helm of Wrath (16963) | 208.8 |  |  |  | 208.8 | 206.4 | 201.6 | 201.1 | 205.6 | 213.8 | 193.4 | top, unvalued: Battlegear of Wrath: 3 piece bonus not modelled |  |
| 10 | Crown of the Blackmaw (278960) | 209.1 |  |  |  | 209.1 | 204.3 | 202.4 | 204.2 | 205.9 | 210.8 | 198.2 | top |  |
| 11 | Faceguard of Heroism (226869) | 181.1 |  |  | 15.9 | 196.9 | 194.5 | 191.1 | 190.8 | 194.5 | 201.3 | 184.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 12 | Helm of the Empty Vessel (278432) | 193.4 |  |  |  | 193.4 | 188.7 | 188.3 | 188.4 | 188.4 | 195.8 | 184.3 | top |  |
| 13 | Mask of the Unforgiven (13404) | 81.3 |  |  |  | 81.3 | 193.4 | 78.4 | 92.3 | 90.6 | 95.0 | 79.8 | top, guide |  |
| 14 | Moon Guard Warhelm (278524) | 192.4 |  |  |  | 192.4 | 181.8 | 187.7 | 186.3 | 180.0 | 189.8 | 184.6 | top |  |
| 15 | Mask of Festering Madness (278237) | 121.7 |  |  |  | 121.7 | 190.3 | 117.2 | 135.1 | 141.6 | 131.6 | 114.3 | top |  |
| 16 | Helm of Valor (16731) | 171.5 |  |  | 16.1 | 187.6 | 182.4 | 182.4 | 181.7 | 180.3 | 188.2 | 178.1 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Outlaw's Collar (279253) | 172.0 |  |  |  | 172.0 | 166.3 | 165.2 | 176.2 | 179.8 | 170.9 | 158.1 | top, guide |  |
| 18 | Mask of the Dreadmother (278936) | 158.9 |  |  |  | 158.9 | 160.6 | 153.9 | 164.8 | 179.0 | 166.6 | 147.0 | top |  |
| 19 | Roostkeeper's Visage (278273) | 165.9 |  |  |  | 165.9 | 163.7 | 159.2 | 162.5 | 177.7 | 177.1 | 163.8 | top |  |
| 20 | Scarlet Executioner's Guise (284086) | 85.3 |  |  |  | 85.3 | 167.4 | 85.2 | 91.3 | 86.9 | 96.8 | 90.4 | top |  |
| 21 | Helm of Narv (2245) | 160.7 |  |  |  | 160.7 | 156.9 | 155.1 | 160.8 | 164.3 | 160.8 | 148.8 | top |  |
| 22 | Crown of the Crescent Hunt (278302) | 145.6 |  |  |  | 145.6 | 147.1 | 140.0 | 152.9 | 163.6 | 149.8 | 133.2 | top |  |
| 23 | Warbear Helm (252485) | 160.3 |  |  |  | 160.3 | 155.1 | 155.6 | 160.5 | 163.2 | 160.5 | 150.7 | top |  |
| 24 | Crown of Tyranny (13359) | 160.8 |  |  |  | 160.8 | 151.7 | 156.2 | 154.4 | 148.8 | 157.6 | 152.7 | top |  |
| 26 | Exalted Helmet of the Tiger (14979, suffix 723) | 148.2 |  |  |  | 148.2 | 148.5 | 145.0 | 150.1 | 155.8 | 154.6 | 143.1 | top |  |
| 27 | Lightforge Helm (16727) | 150.9 |  |  | 3.5 | 154.4 | 150.2 | 150.1 | 148.5 | 146.8 | 155.5 | 146.7 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Ancient Giant's Gaze (284270) | 153.9 |  |  |  | 153.9 | 148.3 | 150.3 | 144.6 | 139.8 | 154.9 | 148.6 | top |  |
| 29 | Dinofrill Casque (280019) | 149.3 |  |  |  | 149.3 | 145.2 | 143.5 | 150.6 | 152.9 | 149.1 | 137.7 | top |  |
| 30 | Enchanted Thorium Helm (12620) | 145.8 |  |  |  | 145.8 | 145.3 | 140.8 | 141.0 | 145.6 | 150.7 | 135.0 | guide |  |
| 31 | Imperial Plate Helm (12427) | 133.2 |  |  | 16.1 | 149.3 | 144.1 | 146.1 | 141.5 | 137.4 | 149.6 | 144.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 44 | Shadowcraft Cap (16707) | 114.1 |  |  | 13.7 | 127.8 | 126.9 | 123.8 | 132.3 | 138.8 | 129.8 | 119.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Beaststalker's Cap (16677) | 115.0 |  |  | 13.7 | 128.8 | 128.4 | 124.2 | 131.4 | 136.9 | 130.6 | 118.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Savage Gladiator Helm (11729) | 128.8 |  |  |  | 128.8 | 125.4 | 124.4 | 127.5 | 129.1 | 129.0 | 119.8 | unvalued: set not in the sim |  |
| 66 | Blessed Plate Helm (250593) | 100.6 |  |  | 18.0 | 118.6 | 115.5 | 116.3 | 112.0 | 108.6 | 119.7 | 115.3 | set partner |  |
| 69 | Defias Enforcer's Mask (287019) | 113.9 |  |  |  | 113.9 | 108.1 | 108.9 | 106.7 | 112.8 | 119.2 | 118.0 | guide: set not in the sim |  |
| 123 | Coif of Elements (16667) | 80.2 |  |  | 3.5 | 83.7 | 80.3 | 81.4 | 78.4 | 75.5 | 83.2 | 79.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Wildheart Cowl (16720) | 52.6 |  |  | 15.1 | 67.7 | 65.2 | 66.3 | 64.8 | 63.1 | 67.2 | 65.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Dreadmist Mask (16698) | 40.0 |  |  | 3.5 | 43.5 | 40.9 | 41.8 | 40.9 | 39.2 | 41.7 | 39.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Devout Crown (16693) | 34.6 |  |  | 3.5 | 38.1 | 35.8 | 36.6 | 35.7 | 34.2 | 36.5 | 34.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Magister's Crown (16686) | 29.7 |  |  | 3.5 | 33.2 | 31.4 | 32.0 | 31.2 | 29.9 | 32.0 | 30.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 223 | Twilight Cultist Cowl (20408) | 7.0 |  |  |  | 7.0 | 7.0 | 6.8 | 6.3 | 5.9 | 7.2 | 6.7 | unvalued: set not in the sim |  |
| 226 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (36 of 529 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 73.2 |  |  |  | 73.2 | 125.2 | 70.5 | 80.9 | 78.6 | 77.6 | 70.4 | top |  |
| 2 | Gorget of Remorse (278475) | 83.6 |  |  |  | 83.6 | 107.6 | 81.2 | 83.0 | 85.1 | 89.9 | 87.6 | top, current | yes |
| 3 | Skywarden Pendant (278298) | 49.9 |  |  |  | 49.9 | 107.0 | 48.1 | 59.6 | 62.2 | 57.1 | 48.1 | top |  |
| 4 | Amulet of the Darkmoon (19491) | 87.9 |  |  |  | 87.9 | 88.1 | 85.4 | 94.8 | 102.6 | 91.0 | 82.6 | top, guide |  |
| 5 | Great Bear's Mark (278323) | 91.9 |  |  |  | 91.9 | 90.2 | 87.4 | 89.4 | 102.3 | 101.5 | 96.3 | top |  |
| 6 | Horn of Ve'han (275736) | 25.8 |  |  |  | 25.8 | 100.8 | 24.6 | 34.0 | 35.6 | 35.6 | 25.5 | top, guide |  |
| 7 | Beads of Ogre Might (22150) | 43.8 |  |  |  | 43.8 | 98.0 | 43.3 | 48.1 | 45.0 | 49.2 | 45.4 | top, guide |  |
| 8 | Star of Mystaria (12103) | 16.7 |  |  |  | 16.7 | 89.2 | 16.3 | 22.7 | 19.0 | 23.7 | 18.9 | top |  |
| 9 | Riptide Pendant (278933) | 87.6 |  |  |  | 87.6 | 81.9 | 85.6 | 86.8 | 84.4 | 86.4 | 84.7 | top |  |
| 10 | Eskhandar's Collar (18205) | 64.1 |  |  | 10.3 | 74.5 | 75.8 | 70.5 | 80.8 | 85.3 | 75.7 | 68.5 | top |  |
| 11 | Oath of Elune (278538) | 64.5 |  |  |  | 64.5 | 69.9 | 60.8 | 72.3 | 83.6 | 70.1 | 57.8 | top |  |
| 12 | Pendant of Celerity (22340) | 24.1 |  |  |  | 24.1 | 82.3 | 23.5 | 33.7 | 35.8 | 32.1 | 25.1 | top, guide |  |
| 13 | Everstaring Abomination Eye (284097) | 27.6 |  |  |  | 27.6 | 82.1 | 26.5 | 31.3 | 27.8 | 31.9 | 27.6 | top |  |
| 14 | Sentimental Locket (276740) | 21.7 |  |  |  | 21.7 | 77.5 | 21.9 | 26.9 | 24.5 | 28.3 | 25.0 | top |  |
| 15 | Seed of Unreason (278271) | 74.3 |  |  |  | 74.3 | 69.7 | 73.2 | 74.5 | 72.9 | 73.7 | 73.2 | top |  |
| 16 | Nacreous Shell Necklace (22403) | 18.0 |  |  |  | 18.0 | 73.4 | 17.5 | 22.5 | 19.5 | 23.1 | 19.3 | top |  |
| 17 | Artifact Seeker's Pendant (277202) | 69.0 |  |  |  | 69.0 | 67.0 | 67.1 | 70.8 | 73.3 | 69.5 | 65.0 | top |  |
| 18 | Mark of Fordring (15411) | 62.7 |  |  |  | 62.7 | 58.7 | 61.6 | 63.0 | 61.4 | 62.0 | 61.5 | top, guide |  |
| 19 | Scout's Medallion (19534) | 51.7 |  |  |  | 51.7 | 52.5 | 49.6 | 57.0 | 63.0 | 53.3 | 46.7 | top |  |
| 20 | Conqueror's Medallion (12059) | 59.5 |  |  |  | 59.5 | 57.4 | 58.1 | 60.3 | 61.7 | 59.8 | 56.7 | top |  |
| 21 | Evil Eye Pendant (18381) | 37.0 |  |  |  | 37.0 | 43.6 | 35.3 | 47.1 | 61.5 | 44.5 | 31.6 | top |  |
| 22 | Shockseed Amulet (278546) | 61.2 |  |  |  | 61.2 | 56.3 | 58.6 | 58.2 | 56.2 | 57.0 | 56.1 | top |  |
| 23 | Woven Ivy Necklace (19159) | 55.2 |  |  |  | 55.2 | 54.4 | 53.6 | 57.9 | 61.2 | 56.1 | 51.7 | top |  |
| 24 | Prismatic Pendant of the Beast (12048, suffix 990309) | 52.0 |  |  |  | 52.0 | 50.7 | 50.3 | 53.6 | 55.8 | 52.2 | 48.4 | top |  |
| 24 | Prismatic Pendant of the Tiger (12048, suffix 698) | 51.8 |  |  |  | 51.8 | 52.2 | 51.1 | 56.0 | 60.6 | 54.7 | 50.6 | top |  |
| 24 | Prismatic Pendant of the Tiger (12048, suffix 697) | 51.2 |  |  |  | 51.2 | 51.9 | 50.4 | 55.9 | 60.9 | 54.2 | 49.7 | top |  |
| 25 | Vermilion Necklace of the Tiger (12027, suffix 696) | 49.1 |  |  |  | 49.1 | 49.5 | 48.3 | 53.3 | 57.8 | 51.8 | 47.8 | top |  |
| 26 | Granite Necklace of the Tiger (12036, suffix 696) | 49.1 |  |  |  | 49.1 | 49.5 | 48.3 | 53.3 | 57.8 | 51.8 | 47.8 | top |  |
| 27 | Talisman of Evasion (13177) | 25.7 |  |  |  | 25.7 | 36.8 | 23.0 | 39.7 | 57.2 | 35.2 | 20.6 | top |  |
| 29 | Emberfury Talisman (12929) | 54.7 |  |  |  | 54.7 | 49.4 | 52.5 | 54.1 | 51.3 | 52.0 | 50.6 | top |  |
| 31 | Will of the Martyr (17044) | 54.0 |  |  |  | 54.0 | 50.8 | 53.1 | 52.7 | 51.8 | 53.0 | 52.2 | top, guide |  |
| 32 | Whisperchain Amulet (278453) | 53.5 |  |  |  | 53.5 | 49.2 | 51.4 | 52.8 | 50.4 | 51.2 | 49.8 | top |  |
| 33 | Imperial Jewel (11933) | 52.5 |  |  |  | 52.5 | 49.5 | 51.7 | 51.4 | 50.6 | 51.8 | 51.1 | top |  |
| 34 | Abyssal War Beads (20695) | 52.1 |  |  |  | 52.1 | 48.6 | 50.7 | 50.2 | 48.9 | 50.3 | 49.0 | top |  |
| 51 | Medallion of Grand Marshal Morris (13091) | 20.0 |  |  |  | 20.0 | 25.0 | 18.5 | 24.4 | 34.8 | 25.7 | 14.8 | guide |  |
| 71 | Lei of Lilies (1315) | 19.3 |  |  |  | 19.3 | 17.7 | 18.3 | 18.1 | 17.3 | 18.0 | 17.1 | unvalued: unmodelled use |  |

## shoulder (42 of 1774 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 187.2 |  |  |  | 187.2 | 243.8 | 182.6 | 191.5 | 196.6 | 201.0 | 180.6 | top |  |
| 2 | Shoulders of Glory (280903) | 198.7 |  |  | 13.3 | 212.0 | 207.5 | 204.7 | 204.9 | 214.1 | 222.0 | 212.6 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Defiler's Plate Spaulders (20212) | 186.6 |  |  | 12.9 | 199.5 | 196.3 | 194.3 | 197.5 | 200.2 | 202.9 | 190.0 | top |  |
| 4 | Shoulders of Glory (273946) | 184.7 |  |  |  | 184.7 | 180.4 | 178.0 | 178.1 | 186.3 | 193.7 | 185.0 | top |  |
| 5 | Pauldrons of Glory (280909) | 176.6 |  |  | 2.5 | 179.1 | 177.2 | 171.6 | 170.5 | 182.6 | 191.1 | 177.8 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 6 | Drake Root Pauldrons (278394) | 178.6 |  |  |  | 178.6 | 179.6 | 173.1 | 180.2 | 189.5 | 184.4 | 168.6 | top |  |
| 7 | Defiler's Lamellar Spaulders (20184) | 176.9 |  |  |  | 176.9 | 174.6 | 172.2 | 175.5 | 178.6 | 181.0 | 168.5 | top |  |
| 8 | Darkspear Spaulders (272108) | 179.4 |  |  |  | 179.4 | 170.5 | 173.8 | 169.8 | 162.7 | 177.2 | 169.8 | top |  |
| 9 | Pauldrons of Glory (273950) | 162.2 |  |  |  | 162.2 | 160.2 | 155.4 | 154.1 | 164.6 | 172.8 | 160.9 | top |  |
| 10 | Lightforge Spaulders (16729) | 119.2 |  |  | 3.5 | 122.7 | 170.5 | 119.3 | 121.9 | 117.9 | 128.9 | 119.1 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Pauldrons of Heroism (226867) | 149.2 |  |  | 15.9 | 165.1 | 164.9 | 160.4 | 163.5 | 169.0 | 170.1 | 155.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 12 | Spaulders of Heroism (226858) | 152.2 |  |  | 15.9 | 168.1 | 165.0 | 163.5 | 164.7 | 165.4 | 170.0 | 159.7 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 13 | Darkspear Epaulets (272106) | 149.1 |  |  |  | 149.1 | 148.4 | 143.6 | 155.9 | 163.6 | 152.4 | 138.0 | top |  |
| 14 | Spaulders of the King's Hunt (278410) | 102.4 |  |  |  | 102.4 | 158.0 | 98.6 | 107.7 | 108.2 | 109.4 | 96.9 | top |  |
| 15 | Spaulders of Valor (16733) | 137.6 |  |  | 16.1 | 153.7 | 153.0 | 149.3 | 151.7 | 155.9 | 157.8 | 144.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Spaulders of Lost Paths (278421) | 93.3 |  |  |  | 93.3 | 156.3 | 88.5 | 110.1 | 120.9 | 105.1 | 87.1 | top |  |
| 17 | Defiler's Leather Shoulders (20194) | 135.3 |  |  | 12.9 | 148.2 | 146.4 | 144.3 | 150.6 | 155.7 | 150.3 | 140.0 | top |  |
| 18 | Twin Fang Mantle (278660) | 126.7 |  |  |  | 126.7 | 152.4 | 123.5 | 131.3 | 134.1 | 131.7 | 121.7 | top |  |
| 19 | Pauldrons of the Hollow God (278431) | 70.2 |  |  |  | 70.2 | 152.3 | 68.0 | 72.5 | 65.7 | 78.0 | 69.6 | top |  |
| 20 | Pauldrons of Zin-Azshari (278526) | 148.6 |  |  |  | 148.6 | 143.3 | 145.4 | 140.1 | 135.6 | 149.9 | 144.0 | top |  |
| 21 | Darkspear Pauldrons (272105) | 130.7 |  |  |  | 130.7 | 130.3 | 125.8 | 139.6 | 148.3 | 133.7 | 120.6 | top |  |
| 22 | Truestrike Shoulders (12927) | 65.2 |  |  |  | 65.2 | 147.1 | 64.1 | 70.2 | 64.9 | 73.5 | 66.9 | top, guide |  |
| 23 | Savage Gladiator Shoulders (277117) | 91.9 |  |  |  | 91.9 | 144.5 | 89.7 | 92.1 | 86.8 | 97.4 | 90.6 | guide: set not in the sim |  |
| 24 | Darkspear Mantle (272107) | 143.4 |  |  |  | 143.4 | 136.2 | 138.0 | 134.3 | 127.3 | 140.5 | 133.7 | top |  |
| 26 | Ebonsteel Spaulders (12557) | 134.1 |  |  |  | 134.1 | 131.5 | 129.9 | 129.2 | 128.6 | 135.6 | 126.4 | top, guide |  |
| 27 | Defiler's Mail Pauldrons (20203) | 121.4 |  |  | 12.9 | 134.3 | 131.5 | 130.7 | 132.6 | 133.7 | 135.5 | 127.5 | top |  |
| 29 | Defiler's Chain Pauldrons (20158) | 112.9 |  |  | 12.9 | 125.8 | 125.7 | 121.4 | 128.4 | 134.1 | 127.9 | 116.3 | top |  |
| 31 | Defiler's Lizardhide Shoulders (20175) | 122.3 |  |  | 4.4 | 126.8 | 124.0 | 123.3 | 126.6 | 128.9 | 127.7 | 119.7 | top |  |
| 40 | Spaulders of Containment (287022) | 109.2 |  |  |  | 109.2 | 104.5 | 104.3 | 101.3 | 107.2 | 115.9 | 114.0 | guide |  |
| 47 | Imperial Plate Shoulders (12428) | 96.6 |  |  | 16.1 | 112.7 | 109.2 | 110.3 | 106.7 | 103.5 | 113.2 | 109.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 49 | Shadowcraft Spaulders (16708) | 79.7 |  |  | 13.7 | 93.4 | 106.6 | 90.4 | 101.3 | 109.2 | 97.9 | 87.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Sentinel's Pauldrons (250577) | 95.5 |  |  |  | 95.5 | 98.1 | 92.1 | 94.4 | 102.0 | 101.9 | 87.5 | guide |  |
| 64 | Beaststalker's Mantle (16679) | 86.3 |  |  | 13.7 | 100.0 | 98.8 | 96.6 | 99.5 | 101.4 | 100.5 | 92.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Blessed Plate Pauldrons (250586) | 72.3 |  |  | 18.0 | 90.3 | 88.0 | 88.3 | 84.8 | 82.0 | 90.6 | 87.1 | set partner |  |
| 88 | Stormshroud Shoulders (15058) | 74.4 |  |  | 5.7 | 80.1 | 81.6 | 75.8 | 85.0 | 89.0 | 81.9 | 73.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 92 | Defias Enforcer's Shoulderpads (276741) | 86.7 |  |  |  | 86.7 | 81.6 | 84.5 | 83.8 | 81.2 | 85.0 | 82.8 | unvalued: set not in the sim |  |
| 117 | Pauldrons of Elements (16669) | 72.8 |  |  | 3.5 | 76.3 | 73.1 | 73.8 | 70.0 | 67.6 | 74.5 | 71.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Wildheart Spaulders (16718) | 33.1 |  |  | 15.1 | 48.2 | 46.5 | 46.9 | 45.6 | 44.1 | 47.3 | 45.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Dreadmist Mantle (16701) | 36.6 |  |  | 3.5 | 40.1 | 37.7 | 38.6 | 37.7 | 36.2 | 38.4 | 36.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Magister's Mantle (16689) | 20.5 |  |  | 3.5 | 24.0 | 22.9 | 23.2 | 22.5 | 21.6 | 23.3 | 22.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 202 | Devout Mantle (16695) | 15.8 |  |  | 3.5 | 19.2 | 18.5 | 18.6 | 18.0 | 17.3 | 18.9 | 18.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 222 | Twilight Cultist Mantle (20406) | 6.5 |  |  |  | 6.5 | 6.4 | 6.3 | 5.8 | 5.4 | 6.6 | 6.2 | unvalued: set not in the sim |  |

## back (32 of 1113 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Unerring (278412) | 87.5 |  |  |  | 87.5 | 141.6 | 85.9 | 93.6 | 93.2 | 94.7 | 87.1 | top, current | yes |
| 2 | Eskhandar's Pelt (18204) | 69.6 |  |  | 10.3 | 80.0 | 131.5 | 77.4 | 83.3 | 77.8 | 83.2 | 77.8 | top |  |
| 3 | Howler's Furs (272414) | 55.5 |  |  |  | 55.5 | 109.3 | 54.7 | 59.1 | 55.6 | 60.9 | 56.7 | top, guide |  |
| 4 | Cloak of the Verdant Conclave (278446) | 93.3 |  |  |  | 93.3 | 93.0 | 88.5 | 91.3 | 106.0 | 104.2 | 96.5 | top |  |
| 5 | Omenfur Pelt (278962) | 76.6 |  |  |  | 76.6 | 105.2 | 73.6 | 84.5 | 89.8 | 81.1 | 70.8 | top |  |
| 6 | Stalwart Cloak (272415) | 43.6 |  |  |  | 43.6 | 97.8 | 42.0 | 45.6 | 41.3 | 48.1 | 42.7 | top, guide |  |
| 7 | Astral Veil (278539) | 31.6 |  |  |  | 31.6 | 92.1 | 30.8 | 35.7 | 31.9 | 37.1 | 32.3 | top |  |
| 8 | Shifting Cloak (18511) | 62.1 |  |  |  | 62.1 | 69.6 | 58.3 | 75.3 | 89.3 | 68.4 | 55.4 | top, guide |  |
| 9 | Drape of the Black Thorn (278215) | 89.1 |  |  |  | 89.1 | 82.8 | 86.1 | 86.8 | 83.4 | 86.1 | 83.6 | top |  |
| 10 | Shroud of Bygone Thrones (278514) | 82.7 |  |  |  | 82.7 | 81.3 | 80.6 | 85.3 | 89.1 | 84.3 | 78.4 | top |  |
| 11 | Decayer's Drape (278270) | 31.8 |  |  |  | 31.8 | 86.5 | 30.4 | 30.7 | 28.8 | 33.3 | 30.7 | top |  |
| 12 | Phantom Commander Cloak (278259) | 64.8 |  |  |  | 64.8 | 67.6 | 62.9 | 73.5 | 83.1 | 69.2 | 60.3 | top |  |
| 13 | Deathguard's Cloak (20068) | 77.0 |  |  |  | 77.0 | 74.1 | 75.4 | 77.0 | 78.0 | 77.0 | 73.7 | top |  |
| 14 | Stoneskin Gargoyle Cape (13397) | 74.0 |  |  |  | 74.0 | 72.2 | 71.8 | 74.6 | 76.5 | 74.5 | 69.4 | top, guide |  |
| 15 | Cape of the Black Baron (13340) | 60.7 |  |  |  | 60.7 | 61.9 | 59.3 | 66.4 | 72.8 | 63.8 | 57.7 | top |  |
| 16 | Fel Cape (279269) | 69.1 |  |  |  | 69.1 | 63.8 | 66.3 | 67.1 | 63.9 | 66.1 | 63.8 | top, guide |  |
| 17 | Cloak of Flames (3475) | 13.4 |  |  |  | 13.4 | 68.7 | 13.0 | 17.9 | 14.6 | 18.8 | 15.2 | top |  |
| 18 | Shadow Prowler's Cloak (22269) | 57.0 |  |  |  | 57.0 | 58.0 | 54.7 | 62.3 | 68.5 | 59.0 | 51.7 | top, guide |  |
| 19 | Predator's Shroud (287044) | 64.0 |  |  |  | 64.0 | 62.6 | 61.8 | 65.7 | 68.3 | 64.1 | 59.1 | top |  |
| 20 | Arcanoweave Cloak (272411) | 11.2 |  |  |  | 11.2 | 67.6 | 11.3 | 15.9 | 13.2 | 17.4 | 13.8 | top |  |
| 21 | Shroud of Domination (22337) | 67.1 |  |  |  | 67.1 | 63.9 | 66.2 | 65.5 | 64.6 | 67.6 | 66.2 | top |  |
| 22 | Pale Moon Cloak (18734) | 53.5 |  |  |  | 53.5 | 67.5 | 52.3 | 53.1 | 51.1 | 54.6 | 52.1 | top |  |
| 23 | Regent's Veil (278550) | 66.0 |  |  |  | 66.0 | 64.4 | 63.6 | 65.1 | 67.5 | 66.7 | 60.3 | top |  |
| 24 | Phantasmal Cloak (18689) | 66.9 |  |  |  | 66.9 | 63.7 | 65.5 | 64.1 | 62.5 | 66.7 | 64.6 | top |  |
| 25 | Chromatic Cloak (18509) | 66.4 |  |  |  | 66.4 | 59.9 | 63.5 | 64.8 | 61.2 | 63.0 | 61.0 | top |  |
| 26 | Cloak of the Tidemistress (276737) | 37.2 |  |  |  | 37.2 | 63.3 | 35.7 | 37.1 | 34.2 | 38.7 | 35.2 | guide |  |
| 27 | Blackveil Cape (11626) | 51.0 |  |  |  | 51.0 | 52.5 | 49.8 | 56.5 | 62.6 | 54.3 | 48.5 | top |  |
| 28 | Master's Cloak of the Tiger (10249, suffix 696) | 53.4 |  |  |  | 53.4 | 53.8 | 52.5 | 57.2 | 61.5 | 56.3 | 51.9 | top |  |
| 29 | Adventurer's Cape of the Tiger (10258, suffix 696) | 53.4 |  |  |  | 53.4 | 53.8 | 52.5 | 57.2 | 61.5 | 56.3 | 51.9 | top |  |
| 32 | Horseman's Unyielding Shroud (284100) | 61.3 |  |  |  | 61.3 | 57.7 | 59.9 | 59.0 | 57.6 | 59.9 | 58.5 | top, unvalued: set not in the sim |  |
| 35 | Shadewood Cloak (18328) | 55.8 |  |  |  | 55.8 | 53.1 | 54.9 | 54.3 | 53.4 | 55.9 | 54.6 | top |  |
| 70 | Redoubt Cloak (18495) | 38.5 |  |  |  | 38.5 | 40.3 | 36.4 | 39.9 | 46.0 | 41.3 | 32.5 | guide |  |

## chest (45 of 2470 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Glory (280902) | 224.9 |  |  | 13.3 | 238.2 | 326.7 | 229.6 | 230.4 | 233.8 | 260.8 | 249.8 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Breastplate of Heroism (226862) | 214.8 |  |  | 15.9 | 230.7 | 282.1 | 225.0 | 229.9 | 227.1 | 239.2 | 223.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Chestguard of Glory (280908) | 214.1 |  |  | 2.5 | 216.6 | 272.3 | 210.1 | 216.9 | 220.7 | 229.4 | 205.7 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 4 | Dynastic Breastplate (279486) | 249.3 |  |  |  | 249.3 | 237.6 | 242.5 | 237.6 | 228.6 | 248.1 | 238.7 | top |  |
| 5 | Warplate of Burden (278452) | 240.7 |  |  |  | 240.7 | 237.0 | 235.4 | 240.4 | 243.4 | 247.8 | 233.2 | top |  |
| 6 | Convergence Plate (278500) | 236.2 |  |  |  | 236.2 | 230.6 | 230.1 | 228.0 | 226.4 | 239.6 | 226.0 | top |  |
| 7 | Chestguard of Heroism (226872) | 213.6 |  |  | 15.9 | 229.5 | 229.4 | 222.6 | 227.3 | 236.1 | 237.0 | 215.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Breastplate of the Chromatic Flight (12895) | 229.8 |  |  |  | 229.8 | 226.6 | 222.5 | 227.1 | 233.2 | 235.4 | 215.2 | top, guide |  |
| 9 | Breastplate of Bloodthirst (12757) | 171.7 |  |  |  | 171.7 | 227.6 | 167.1 | 184.6 | 192.5 | 182.5 | 164.6 | top |  |
| 10 | Scarletfang Vest (278935) | 105.5 |  |  |  | 105.5 | 223.2 | 102.0 | 123.6 | 133.8 | 121.3 | 102.1 | top |  |
| 11 | Vest of the Lightless Sky (278509) | 201.1 |  |  |  | 201.1 | 194.8 | 195.7 | 204.0 | 207.5 | 202.9 | 191.4 | top |  |
| 12 | Ironoak Breastplate (278207) | 201.2 |  |  |  | 201.2 | 200.6 | 193.8 | 191.5 | 195.2 | 207.2 | 185.8 | top |  |
| 13 | Onyxia Scale Breastplate (15141) | 203.2 |  |  |  | 203.2 | 196.6 | 197.1 | 201.3 | 201.2 | 204.8 | 192.5 | top |  |
| 14 | Savage Gladiator Chain (11726) | 199.1 |  |  |  | 199.1 | 192.3 | 193.3 | 199.0 | 199.3 | 200.1 | 189.2 | top, guide: set not in the sim |  |
| 15 | Breastplate of Valor (16730) | 182.5 |  |  | 16.1 | 198.6 | 193.9 | 193.2 | 191.9 | 190.4 | 200.1 | 188.8 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Burnished Pridescales (280073) | 148.4 |  |  |  | 148.4 | 200.0 | 144.8 | 143.8 | 136.2 | 155.2 | 145.4 | top, guide |  |
| 17 | Furbolg Rib Protector (280084) | 113.7 |  |  |  | 113.7 | 199.0 | 109.8 | 124.3 | 126.4 | 125.4 | 109.1 | top |  |
| 18 | Dawn Armor (252483) | 136.1 |  |  |  | 136.1 | 195.7 | 131.6 | 155.3 | 167.0 | 148.6 | 129.2 | top, guide |  |
| 19 | Timbermaw Tunic (252484) | 183.0 |  |  |  | 183.0 | 179.3 | 179.9 | 188.6 | 194.1 | 188.7 | 179.0 | top |  |
| 20 | Wildfang Chainmail (278544) | 137.3 |  |  |  | 137.3 | 193.9 | 132.3 | 145.0 | 148.8 | 146.1 | 129.2 | top |  |
| 21 | Cuirass of the Broken Oath (278275) | 181.7 |  |  |  | 181.7 | 178.8 | 174.7 | 185.4 | 191.1 | 183.4 | 167.6 | top |  |
| 22 | Ritualforged Breastplate (280210) | 186.0 |  |  |  | 186.0 | 182.9 | 181.2 | 186.6 | 191.0 | 189.6 | 177.0 | top |  |
| 23 | Tunic of the Restless (278449) | 131.8 |  |  |  | 131.8 | 189.5 | 126.9 | 145.0 | 153.2 | 141.2 | 123.1 | top |  |
| 24 | Silithid Queen's Husk (286590) | 176.0 |  |  |  | 176.0 | 167.7 | 170.4 | 165.8 | 158.3 | 173.7 | 166.3 | top |  |
| 25 | Kromcrush's Chestplate (18503) | 168.1 |  |  |  | 168.1 | 169.0 | 163.0 | 161.7 | 166.6 | 175.7 | 157.8 | top |  |
| 26 | Chain of the Dark Elder (278314) | 166.0 |  |  |  | 166.0 | 165.3 | 163.1 | 168.8 | 174.8 | 172.8 | 161.7 | top |  |
| 27 | Dreambound Husk (278429) | 162.5 |  |  |  | 162.5 | 161.5 | 158.6 | 162.6 | 171.5 | 169.5 | 153.9 | top |  |
| 28 | Ogre Forged Hauberk (18530) | 163.7 |  |  |  | 163.7 | 160.9 | 158.5 | 166.7 | 170.9 | 166.4 | 154.0 | top |  |
| 29 | Ornate Adamantium Breastplate (15413) | 163.9 |  |  |  | 163.9 | 164.5 | 158.0 | 156.4 | 160.6 | 170.1 | 151.6 | guide |  |
| 30 | Lightforge Breastplate (16726) | 165.9 |  |  | 3.5 | 169.4 | 162.5 | 164.5 | 159.0 | 152.5 | 168.7 | 161.3 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Enchanted Thorium Breastplate (12618) | 162.4 |  |  |  | 162.4 | 161.6 | 156.8 | 155.8 | 159.5 | 167.4 | 150.7 | guide |  |
| 36 | Shadowcraft Tunic (16721) | 103.0 |  |  | 13.7 | 116.7 | 163.8 | 112.9 | 128.4 | 136.1 | 125.2 | 110.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Imperial Plate Chest (12422) | 145.9 |  |  | 16.1 | 162.0 | 156.7 | 158.4 | 152.8 | 148.0 | 162.6 | 156.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 40 | Beaststalker's Tunic (16674) | 139.6 |  |  | 13.7 | 153.3 | 152.8 | 148.8 | 155.8 | 161.8 | 156.7 | 144.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Blessed Plate Chest (250594) | 137.9 |  |  | 18.0 | 155.9 | 151.6 | 153.2 | 147.7 | 143.5 | 157.9 | 152.3 | set partner |  |
| 62 | Defias Enforcer's Chest (287020) | 124.7 |  |  |  | 124.7 | 124.6 | 121.4 | 130.8 | 138.9 | 129.0 | 118.0 | unvalued: set not in the sim |  |
| 86 | Bloodmail Hauberk (14611) | 103.9 |  |  | 18.0 | 121.9 | 124.0 | 117.6 | 123.0 | 126.9 | 125.7 | 116.0 | set partner |  |
| 127 | Stormshroud Armor (15056) | 88.0 |  |  | 5.7 | 93.7 | 94.4 | 89.3 | 100.0 | 103.2 | 96.2 | 88.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 160 | Vest of Elements (16666) | 74.0 |  |  | 3.5 | 77.4 | 74.6 | 74.7 | 70.0 | 67.1 | 75.5 | 72.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Dragonscale Breastplate (8367) | 63.3 |  |  |  | 63.3 | 59.1 | 60.6 | 58.2 | 54.4 | 61.4 | 58.1 | unvalued: unmodelled use |  |
| 190 | Wildheart Vest (16706) | 45.6 |  |  | 15.1 | 60.7 | 58.4 | 58.8 | 57.0 | 54.9 | 59.4 | 56.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 209 | Dreadmist Robe (16700) | 52.1 |  |  | 3.5 | 55.6 | 52.0 | 53.0 | 50.1 | 48.5 | 51.6 | 49.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 240 | Devout Robe (16690) | 36.6 |  |  | 3.5 | 40.1 | 37.8 | 38.5 | 37.5 | 35.9 | 38.5 | 36.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 248 | Magister's Robes (16688) | 30.0 |  |  | 3.5 | 33.5 | 31.8 | 32.3 | 31.4 | 30.1 | 32.5 | 31.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 288 | Twilight Cultist Robe (20407) | 8.6 |  |  |  | 8.6 | 8.5 | 8.3 | 7.7 | 7.2 | 8.8 | 8.2 | unvalued: set not in the sim |  |

## wrist (39 of 1543 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 84.1 |  |  |  | 84.1 | 134.8 | 81.0 | 84.9 | 84.6 | 91.5 | 79.2 | top |  |
| 2 | Bearclaw Bracers (278322) | 131.4 |  |  |  | 131.4 | 124.7 | 127.8 | 126.1 | 121.5 | 130.4 | 125.9 | top |  |
| 3 | Berserker Bracers (19578) | 126.8 |  |  |  | 126.8 | 123.8 | 124.0 | 124.8 | 125.6 | 129.2 | 122.3 | top, current | yes |
| 4 | Spike Crested Bracers (280061) | 75.3 |  |  |  | 75.3 | 123.3 | 73.5 | 75.4 | 70.6 | 80.3 | 74.5 | top, guide |  |
| 5 | Battleborn Armbraces (12936) | 67.2 |  |  |  | 67.2 | 120.8 | 65.2 | 69.3 | 63.6 | 72.9 | 67.0 | top, guide |  |
| 6 | Gargantuan Wristguards (280010) | 78.4 |  |  |  | 78.4 | 120.6 | 76.5 | 77.7 | 73.0 | 82.7 | 77.0 | top, guide |  |
| 7 | Bracers of Heroism (226863) | 101.1 |  |  | 15.9 | 117.0 | 114.0 | 114.2 | 113.7 | 113.1 | 117.7 | 112.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Bracers of Royal Authority (278549) | 115.8 |  |  |  | 115.8 | 111.3 | 113.7 | 110.4 | 107.7 | 117.1 | 113.2 | top |  |
| 9 | Berserker Bracers (19580) | 109.9 |  |  |  | 109.9 | 107.3 | 107.5 | 108.3 | 109.1 | 112.1 | 106.2 | top |  |
| 10 | Wristguards of Heroism (226865) | 94.4 |  |  | 15.9 | 110.2 | 108.7 | 107.2 | 107.5 | 109.0 | 112.0 | 104.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Vambraces of Bound Spirit (278445) | 104.1 |  |  |  | 104.1 | 106.0 | 100.0 | 104.0 | 112.0 | 108.0 | 95.6 | top |  |
| 12 | Forest Stalker's Bracers (19587) | 96.3 |  |  |  | 96.3 | 96.7 | 93.8 | 102.4 | 109.9 | 100.0 | 91.1 | top |  |
| 13 | Slashclaw Bracers (13211) | 48.4 |  |  |  | 48.4 | 104.9 | 46.9 | 54.0 | 53.2 | 55.3 | 47.6 | top, guide |  |
| 14 | Astral Bindings (278300) | 95.5 |  |  |  | 95.5 | 94.2 | 90.6 | 92.5 | 104.7 | 104.0 | 97.0 | top |  |
| 15 | Blackmist Armguards (12966) | 49.9 |  |  |  | 49.9 | 103.8 | 48.6 | 52.6 | 48.7 | 54.8 | 49.8 | top |  |
| 16 | Bracers of Natural Order (278458) | 102.0 |  |  |  | 102.0 | 99.4 | 99.6 | 101.6 | 103.2 | 103.6 | 97.8 | top |  |
| 17 | Bracers of Valor (16735) | 83.2 |  |  | 16.1 | 99.3 | 97.6 | 96.6 | 96.7 | 97.5 | 100.5 | 93.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Time-Forgotten Bindings (287041) | 44.9 |  |  |  | 44.9 | 99.3 | 43.3 | 46.7 | 42.3 | 49.6 | 44.1 | top |  |
| 19 | Kindred Bands (278499) | 87.5 |  |  |  | 87.5 | 88.4 | 84.1 | 91.7 | 98.0 | 90.0 | 80.1 | top |  |
| 20 | Vambraces of the Sadist (13400) | 97.9 |  |  |  | 97.9 | 92.9 | 95.0 | 94.0 | 90.1 | 97.1 | 93.6 | top, guide |  |
| 21 | Bands of the Abyss (278435) | 87.8 |  |  |  | 87.8 | 87.3 | 85.1 | 92.0 | 97.6 | 89.5 | 81.6 | top |  |
| 22 | Forest Stalker's Bracers (19589) | 83.4 |  |  |  | 83.4 | 83.8 | 81.1 | 88.8 | 95.5 | 86.6 | 78.7 | top |  |
| 23 | Vigorsteel Vambraces (13951) | 80.3 |  |  |  | 80.3 | 95.4 | 77.2 | 79.4 | 78.7 | 81.9 | 74.6 | top |  |
| 24 | Gordok Bracers of Power (18533) | 92.2 |  |  |  | 92.2 | 88.9 | 90.6 | 87.7 | 85.4 | 93.4 | 90.2 | top |  |
| 25 | Black Steel Bindings (22205) | 91.1 |  |  |  | 91.1 | 89.1 | 88.6 | 89.6 | 90.4 | 92.5 | 86.7 | top, guide |  |
| 26 | Fel Hardened Bracers (18754) | 89.7 |  |  |  | 89.7 | 87.9 | 87.3 | 86.2 | 86.8 | 91.7 | 85.2 | top |  |
| 27 | Tranquil Wristguards (279256) | 91.3 |  |  |  | 91.3 | 87.0 | 89.3 | 87.2 | 85.0 | 91.2 | 88.2 | top |  |
| 29 | Emberplate Armguards of the Tiger (11767, suffix 696) | 85.8 |  |  |  | 85.8 | 84.1 | 83.6 | 86.6 | 88.7 | 88.2 | 82.0 | top |  |
| 30 | Blessed Plate Bracers (250590) | 69.1 |  |  | 18.0 | 87.1 | 84.7 | 85.8 | 83.4 | 81.5 | 87.8 | 85.2 | top |  |
| 31 | Beaststalker's Bindings (16681) | 64.4 |  |  | 13.7 | 78.1 | 79.1 | 75.7 | 81.8 | 87.0 | 80.3 | 72.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Officer's Wristguards (250581) | 84.4 |  |  |  | 84.4 | 82.6 | 82.4 | 83.1 | 83.8 | 86.0 | 81.0 | top |  |
| 33 | Lightforge Bracers (16722) | 81.2 |  |  | 3.5 | 84.7 | 82.7 | 82.4 | 82.4 | 82.3 | 85.6 | 80.7 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Imperial Plate Bracers (12425) | 65.3 |  |  | 16.1 | 81.4 | 78.9 | 79.8 | 77.6 | 75.6 | 81.6 | 79.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 43 | Shadowcraft Bracers (16710) | 53.9 |  |  | 13.7 | 67.6 | 68.8 | 65.5 | 72.4 | 78.1 | 69.7 | 62.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Bindings of Elements (16671) | 31.9 |  |  | 3.5 | 35.4 | 51.0 | 34.2 | 34.3 | 32.1 | 36.6 | 33.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Wildheart Bracers (16714) | 22.3 |  |  | 15.1 | 37.4 | 36.7 | 37.2 | 36.5 | 36.0 | 38.0 | 37.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Dreadmist Bracers (16703) | 24.3 |  |  | 3.5 | 27.8 | 26.1 | 26.7 | 26.2 | 25.2 | 26.5 | 25.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Devout Bracers (16697) | 18.3 |  |  | 3.5 | 21.8 | 20.6 | 21.0 | 20.6 | 19.8 | 20.9 | 20.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Magister's Bindings (16683) | 17.9 |  |  | 3.5 | 21.3 | 20.2 | 20.4 | 18.8 | 18.5 | 19.6 | 19.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (42 of 1910 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gauntlets of Glory (280899) | 186.5 |  |  | 13.3 | 199.9 | 196.0 | 192.5 | 193.9 | 206.0 | 211.4 | 202.8 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Great-Horn Gauntlets (278537) | 152.1 |  |  |  | 152.1 | 202.6 | 148.7 | 149.1 | 142.2 | 158.3 | 149.3 | top |  |
| 3 | Gauntlets of Glory (273945) | 171.3 |  |  |  | 171.3 | 167.8 | 164.6 | 165.9 | 177.1 | 182.0 | 174.2 | top |  |
| 4 | Raider Gauntlets (272095) | 178.4 |  |  |  | 178.4 | 174.2 | 174.5 | 175.4 | 176.4 | 181.8 | 172.2 | top |  |
| 5 | Handguards of Glory (280905) | 158.9 |  |  | 2.5 | 161.4 | 162.2 | 156.4 | 160.7 | 169.2 | 168.2 | 150.5 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 6 | Gauntlets of Heroism (226861) | 152.9 |  |  | 15.9 | 168.8 | 161.5 | 165.0 | 162.6 | 157.6 | 168.4 | 163.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Huntmaster's Gauntlets (278277) | 165.2 |  |  |  | 165.2 | 161.2 | 161.4 | 161.8 | 162.3 | 168.0 | 158.8 | top |  |
| 8 | Starbreaker Gauntlets (278496) | 165.7 |  |  |  | 165.7 | 157.1 | 161.7 | 160.1 | 155.2 | 164.8 | 159.8 | top |  |
| 9 | Suffocating Gauntlets (278418) | 157.6 |  |  |  | 157.6 | 155.1 | 150.7 | 148.0 | 145.8 | 165.0 | 137.0 | top |  |
| 10 | Voone's Vice Grips (13963) | 76.8 |  |  |  | 76.8 | 160.6 | 74.2 | 84.1 | 82.0 | 86.1 | 74.9 | top, guide |  |
| 11 | Chillhowl's Dominion (279493) | 152.1 |  |  |  | 152.1 | 150.5 | 148.5 | 147.0 | 149.4 | 157.7 | 145.9 | top |  |
| 12 | Gloves of Bitter Service (278464) | 98.5 |  |  |  | 98.5 | 156.2 | 96.2 | 105.1 | 110.7 | 110.5 | 95.5 | top |  |
| 13 | Gloves of Stolen Divinity (280209) | 143.2 |  |  |  | 143.2 | 140.8 | 139.0 | 149.8 | 156.1 | 146.0 | 135.2 | top |  |
| 14 | Raider Gauntlets (272096) | 151.8 |  |  |  | 151.8 | 148.5 | 148.5 | 149.7 | 150.9 | 155.0 | 146.6 | top |  |
| 15 | Heavy Thorium Gauntlets (279264) | 144.0 |  |  |  | 144.0 | 146.1 | 140.0 | 142.7 | 151.9 | 152.9 | 135.4 | top, guide |  |
| 16 | Raider Gloves (272099) | 131.3 |  |  |  | 131.3 | 131.8 | 127.3 | 139.5 | 149.8 | 135.7 | 122.8 | top |  |
| 17 | Handguards of Glory (273949) | 142.9 |  |  |  | 142.9 | 143.5 | 138.4 | 142.0 | 149.2 | 148.9 | 133.1 | top |  |
| 18 | Handguards of Heroism (226870) | 120.5 |  |  | 15.9 | 136.3 | 140.7 | 131.0 | 139.1 | 147.8 | 142.8 | 127.3 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 19 | Gemcutter's Grips (278918) | 146.3 |  |  |  | 146.3 | 138.8 | 143.0 | 141.8 | 137.5 | 145.9 | 141.6 | top |  |
| 20 | Gauntlets of Valor (16737) | 118.2 |  |  | 16.1 | 134.3 | 133.2 | 131.4 | 131.5 | 134.1 | 138.5 | 129.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Longwatch Handguards (278205) | 120.1 |  |  |  | 120.1 | 121.4 | 115.9 | 128.9 | 138.0 | 124.9 | 111.9 | top |  |
| 22 | Grips of Fading Life (278239) | 133.2 |  |  |  | 133.2 | 129.0 | 131.9 | 130.3 | 126.8 | 137.7 | 134.4 | top |  |
| 23 | Reiver Claws (13162) | 136.2 |  |  |  | 136.2 | 129.5 | 132.3 | 129.9 | 124.7 | 135.1 | 130.0 | top, guide |  |
| 24 | Death Grips (18722) | 106.8 |  |  |  | 106.8 | 132.2 | 105.4 | 104.2 | 100.6 | 112.6 | 107.4 | top |  |
| 25 | Godhunter Grips (278390) | 125.4 |  |  |  | 125.4 | 122.7 | 122.2 | 127.7 | 131.8 | 127.4 | 119.2 | top |  |
| 27 | Octofinger Gauntlets (280086) | 79.0 |  |  |  | 79.0 | 127.5 | 74.7 | 84.2 | 86.0 | 86.6 | 74.5 | guide |  |
| 31 | Bloodmail Gauntlets (14615) | 107.2 |  |  | 18.0 | 125.3 | 119.5 | 122.4 | 121.7 | 118.0 | 124.4 | 121.0 | set partner |  |
| 32 | Stronghold Gauntlets (12639) | 124.1 |  |  |  | 124.1 | 122.7 | 118.5 | 122.0 | 125.0 | 124.4 | 113.9 | guide |  |
| 46 | Imperial Plate Gauntlets (250589) | 94.0 |  |  | 16.1 | 110.1 | 106.5 | 107.8 | 104.4 | 101.4 | 110.3 | 106.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 51 | Shadowcraft Gloves (16712) | 86.0 |  |  | 13.7 | 99.7 | 99.2 | 97.3 | 103.2 | 108.1 | 102.1 | 94.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Stormshroud Gloves (21278) | 47.3 |  |  | 5.7 | 53.0 | 106.9 | 51.7 | 57.4 | 52.8 | 58.4 | 53.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 59 | Lightforge Gauntlets (16724) | 98.9 |  |  | 3.5 | 102.4 | 99.0 | 100.2 | 96.5 | 93.4 | 103.3 | 99.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Blessed Plate Gauntlet (250588) | 76.6 |  |  | 18.0 | 94.6 | 91.5 | 92.2 | 89.1 | 86.0 | 94.0 | 90.3 | set partner |  |
| 86 | Beaststalker's Gloves (16676) | 73.9 |  |  | 13.7 | 87.7 | 88.0 | 84.8 | 89.8 | 94.0 | 89.5 | 81.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Dreadmist Wraps (16705) | 33.4 |  |  | 3.5 | 36.8 | 91.4 | 35.6 | 40.0 | 36.2 | 41.3 | 36.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Gauntlets of Elements (16672) | 35.7 |  |  | 3.5 | 39.1 | 89.2 | 38.1 | 40.7 | 36.9 | 44.5 | 39.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Savage Gladiator Grips (11730) | 83.8 |  |  |  | 83.8 | 82.2 | 81.0 | 83.4 | 85.0 | 84.6 | 78.2 | unvalued: set not in the sim |  |
| 171 | Gloves of Holy Might (867) | 53.8 |  |  |  | 53.8 | 50.5 | 52.4 | 53.1 | 51.0 | 53.2 | 51.9 | guide |  |
| 193 | Edgemaster's Handguards (14551) | 49.2 |  | -20.6 |  | 28.6 | 27.4 | 25.2 | 22.9 | 30.3 | 36.3 | 36.2 | guide |  |
| 205 | Wildheart Gloves (16717) | 12.6 |  |  | 15.1 | 27.7 | 27.5 | 27.3 | 26.4 | 25.7 | 27.9 | 27.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 209 | Magister's Gloves (16684) | 22.8 |  |  | 3.5 | 26.3 | 24.9 | 25.4 | 24.7 | 23.7 | 25.3 | 24.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 212 | Devout Gloves (16692) | 22.4 |  |  | 3.5 | 25.8 | 24.5 | 24.9 | 24.3 | 23.3 | 24.9 | 23.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (43 of 1782 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shattering Star Girdle (278303) | 170.4 |  |  |  | 170.4 | 190.1 | 165.7 | 165.5 | 158.3 | 171.6 | 163.9 | top, current | yes |
| 2 | Girdle of the Drowned (278424) | 122.9 |  |  |  | 122.9 | 174.9 | 120.3 | 121.3 | 115.2 | 129.4 | 121.5 | top |  |
| 3 | Brigam Girdle (13142) | 116.9 |  |  |  | 116.9 | 168.7 | 114.0 | 115.3 | 109.2 | 122.6 | 114.7 | top, guide |  |
| 4 | Warbelt of the Wildlord (279497) | 164.0 |  |  |  | 164.0 | 159.7 | 160.5 | 163.5 | 165.9 | 166.7 | 157.9 | top |  |
| 5 | Valiant's Waistguard (272403) | 154.6 |  |  |  | 154.6 | 154.6 | 150.3 | 158.7 | 166.4 | 159.8 | 146.4 | top, guide |  |
| 6 | Rootbound Girdle (278240) | 98.0 |  |  |  | 98.0 | 154.2 | 94.2 | 98.8 | 98.7 | 106.2 | 91.9 | top |  |
| 7 | Defiler's Plate Girdle (20204) | 139.8 |  |  | 12.9 | 152.7 | 146.2 | 149.4 | 147.3 | 142.7 | 152.7 | 148.1 | top |  |
| 8 | Belt of Fallen Kingdoms (278513) | 137.4 |  |  |  | 137.4 | 140.8 | 132.1 | 138.2 | 150.5 | 144.0 | 126.5 | top |  |
| 9 | Belt of Heroism (226864) | 132.3 |  |  | 15.9 | 148.2 | 145.4 | 144.7 | 146.0 | 147.1 | 150.3 | 142.1 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Waistguard of Heroism (226866) | 128.3 |  |  | 15.9 | 144.1 | 144.4 | 140.1 | 143.0 | 149.2 | 149.3 | 135.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Cord of Ancient Burden (278497) | 123.6 |  |  |  | 123.6 | 128.2 | 118.6 | 131.7 | 148.7 | 131.8 | 110.4 | top |  |
| 12 | Belt of Valor (16736) | 118.7 |  |  | 16.1 | 134.8 | 135.7 | 131.4 | 135.2 | 141.9 | 140.5 | 127.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Winterhide Cinch (278616) | 130.1 |  |  |  | 130.1 | 127.3 | 124.9 | 129.6 | 141.5 | 138.7 | 132.6 | top |  |
| 14 | Frost Giant Belt (279517) | 131.5 |  |  |  | 131.5 | 126.8 | 129.1 | 125.0 | 121.7 | 133.2 | 128.6 | top |  |
| 15 | Wildkeeper's Cord (278204) | 50.8 |  |  |  | 50.8 | 132.8 | 49.0 | 55.3 | 49.5 | 57.8 | 50.6 | top |  |
| 16 | Belt of Faded Steps (278416) | 131.9 |  |  |  | 131.9 | 124.6 | 128.3 | 127.3 | 122.9 | 130.3 | 126.1 | top |  |
| 17 | Handcrafted Mastersmith Girdle (13502) | 129.1 |  |  |  | 129.1 | 127.3 | 125.5 | 125.7 | 126.3 | 131.8 | 122.9 | top, guide |  |
| 18 | Marksman's Girdle (22232) | 70.5 |  |  |  | 70.5 | 130.2 | 68.3 | 82.3 | 88.1 | 81.0 | 68.2 | top |  |
| 19 | Omokk's Girth Restrainer (13959) | 127.8 |  |  |  | 127.8 | 121.8 | 124.6 | 122.8 | 118.4 | 127.7 | 123.3 | top, guide |  |
| 20 | Defiler's Chain Girdle (20150) | 114.5 |  |  | 12.9 | 127.4 | 121.1 | 124.6 | 124.0 | 120.2 | 126.0 | 123.0 | top |  |
| 21 | Belt of Endless Marches (278256) | 111.3 |  |  |  | 111.3 | 112.8 | 107.0 | 117.9 | 127.0 | 114.9 | 101.8 | top |  |
| 22 | Defiler's Lamellar Girdle (20177) | 126.6 |  |  |  | 126.6 | 120.9 | 123.6 | 121.7 | 117.4 | 127.0 | 122.7 | top |  |
| 23 | Bloodmail Belt (14614) | 102.7 |  |  | 18.0 | 120.7 | 119.3 | 118.0 | 122.0 | 125.3 | 123.0 | 115.6 | top |  |
| 24 | Might of the Timbermaw (19044) | 115.7 |  |  |  | 115.7 | 114.0 | 113.4 | 119.3 | 124.4 | 119.2 | 111.8 | top |  |
| 25 | Officer's Waistguard (250571) | 121.3 |  |  |  | 121.3 | 118.9 | 118.2 | 120.0 | 121.5 | 123.5 | 115.7 | top, guide |  |
| 26 | Frostwolf Plate Belt (19087) | 119.4 |  |  |  | 119.4 | 116.8 | 116.9 | 117.0 | 117.4 | 122.0 | 115.6 | top |  |
| 27 | Waistband of Ala'ro (278320) | 67.8 |  |  |  | 67.8 | 121.2 | 65.5 | 68.2 | 62.8 | 72.0 | 65.5 | top |  |
| 29 | Moonsplitter Cord (278308) | 104.1 |  |  |  | 104.1 | 104.6 | 100.1 | 109.4 | 119.2 | 104.9 | 95.6 | top |  |
| 30 | Defiler's Leather Girdle (20190) | 103.3 |  |  | 12.9 | 116.2 | 110.4 | 113.8 | 113.7 | 110.4 | 115.0 | 112.6 | set partner |  |
| 31 | Lightforge Belt (16723) | 85.7 |  |  | 3.5 | 89.2 | 114.5 | 87.2 | 86.5 | 82.5 | 92.7 | 87.5 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Sentinel's Waistguard (250572) | 105.4 |  |  |  | 105.4 | 107.4 | 102.1 | 104.9 | 112.7 | 112.0 | 97.8 | guide |  |
| 38 | Blessed Plate Belt (250592) | 88.0 |  |  | 18.0 | 106.0 | 103.1 | 104.5 | 101.4 | 99.1 | 107.4 | 104.2 | set partner |  |
| 39 | Shadowcraft Belt (16713) | 84.7 |  |  | 13.7 | 98.4 | 97.9 | 96.0 | 102.0 | 107.0 | 100.7 | 93.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Imperial Plate Belt (12424) | 86.0 |  |  | 16.1 | 102.1 | 98.7 | 100.1 | 97.2 | 94.6 | 102.3 | 99.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 58 | Girdle of Extracted Answers (276742) | 96.8 |  |  |  | 96.8 | 92.8 | 94.3 | 91.1 | 88.0 | 96.6 | 92.6 | guide |  |
| 64 | Beaststalker's Belt (16680) | 76.7 |  |  | 13.7 | 90.4 | 90.0 | 88.4 | 91.6 | 94.5 | 92.7 | 86.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Defiler's Mail Girdle (20195) | 75.1 |  |  | 12.9 | 88.1 | 83.6 | 85.3 | 84.8 | 81.2 | 86.2 | 83.2 | set partner |  |
| 128 | Defiler's Lizardhide Girdle (20171) | 63.9 |  |  | 4.4 | 68.3 | 64.4 | 66.0 | 66.0 | 62.9 | 66.8 | 64.4 | set partner |  |
| 136 | Cord of Elements (16673) | 60.2 |  |  | 3.5 | 63.7 | 61.3 | 62.3 | 59.2 | 57.9 | 63.1 | 61.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Wildheart Belt (16716) | 28.7 |  |  | 15.1 | 43.7 | 42.1 | 42.5 | 41.5 | 40.2 | 42.7 | 41.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Dreadmist Belt (16702) | 27.6 |  |  | 3.5 | 31.1 | 29.3 | 29.9 | 28.7 | 27.8 | 29.4 | 28.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Magister's Belt (16685) | 19.5 |  |  | 3.5 | 22.9 | 21.8 | 22.1 | 21.0 | 20.4 | 21.7 | 21.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 211 | Devout Belt (16696) | 13.8 |  |  | 3.5 | 17.2 | 16.5 | 16.7 | 16.2 | 15.6 | 16.8 | 16.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (41 of 2133 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 186.7 |  |  |  | 186.7 | 293.3 | 183.9 | 190.0 | 180.1 | 201.8 | 189.6 | top, guide |  |
| 2 | Legplates of Glory (280901) | 223.4 |  |  | 13.3 | 236.7 | 288.6 | 231.0 | 237.8 | 236.6 | 246.0 | 229.1 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Outrider's Plate Legguards (22651) | 236.2 |  |  |  | 236.2 | 282.1 | 230.4 | 230.6 | 220.5 | 241.6 | 230.0 | top |  |
| 4 | Legplates of Valor (16732) | 227.4 |  |  | 16.1 | 243.5 | 238.9 | 239.2 | 239.5 | 239.3 | 256.6 | 245.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Legguards of Heroism (226868) | 222.9 |  |  | 15.9 | 238.7 | 235.8 | 233.6 | 232.2 | 233.5 | 254.9 | 239.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Legplates of Glory (273944) | 206.3 |  |  |  | 206.3 | 252.9 | 200.9 | 207.2 | 206.3 | 214.8 | 199.1 | top |  |
| 7 | Mortal King Legguards (278486) | 250.0 |  |  |  | 250.0 | 242.2 | 243.2 | 245.5 | 244.4 | 252.1 | 238.6 | top |  |
| 8 | Outrider's Chain Leggings (22673) | 180.4 |  |  |  | 180.4 | 237.2 | 174.0 | 195.0 | 203.4 | 191.1 | 169.8 | top |  |
| 9 | Azerothium Legplates (279265) | 229.1 |  |  |  | 229.1 | 224.2 | 222.8 | 225.5 | 227.5 | 232.5 | 217.8 | top, guide |  |
| 10 | Talusguard Legplates (278920) | 213.4 |  |  |  | 213.4 | 210.6 | 206.3 | 203.4 | 204.1 | 221.3 | 196.2 | top |  |
| 11 | Legplates of Heroism (226859) | 196.2 |  |  | 15.9 | 212.0 | 207.8 | 207.6 | 207.8 | 208.4 | 216.0 | 204.9 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 12 | Greatbear Legguards (278958) | 187.2 |  |  |  | 187.2 | 187.8 | 179.4 | 189.7 | 212.4 | 202.1 | 183.9 | top |  |
| 13 | Cloudkeeper Legplates (14554) | 205.7 |  |  |  | 205.7 | 202.7 | 200.0 | 204.2 | 207.8 | 210.0 | 195.4 | top |  |
| 14 | Legguards of Glory (280907) | 182.9 |  |  | 2.5 | 185.5 | 191.1 | 179.0 | 186.0 | 202.3 | 196.4 | 171.9 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 15 | Undertow Legplates (278932) | 195.2 |  |  |  | 195.2 | 187.5 | 191.3 | 187.7 | 181.5 | 197.6 | 191.1 | top |  |
| 16 | Nightsaber Leggings (279488) | 134.3 |  |  |  | 134.3 | 190.5 | 129.0 | 145.7 | 152.2 | 142.1 | 124.9 | top |  |
| 17 | Handcrafted Mastersmith Leggings (13498) | 179.8 |  |  |  | 179.8 | 173.5 | 174.0 | 168.2 | 172.5 | 188.8 | 184.5 | top, guide |  |
| 18 | Legplates of Reinforced Crystal (280024) | 188.7 |  |  |  | 188.7 | 179.9 | 183.5 | 179.4 | 172.5 | 187.7 | 180.4 | top, guide |  |
| 19 | Legguards of Glory (273948) | 171.6 |  |  |  | 171.6 | 176.3 | 165.5 | 171.8 | 186.3 | 181.1 | 159.1 | top |  |
| 20 | Outrider's Leather Pants (22740) | 171.3 |  |  |  | 171.3 | 168.5 | 164.6 | 177.8 | 185.3 | 172.7 | 157.2 | top |  |
| 21 | Legguards of the Chromatic Defier (12903) | 163.5 |  |  |  | 163.5 | 163.7 | 158.2 | 170.6 | 180.8 | 168.5 | 152.4 | top |  |
| 22 | Legplates of Vigilance (22328) | 119.0 |  |  |  | 119.0 | 180.5 | 113.7 | 122.3 | 131.0 | 133.3 | 108.5 | top, guide |  |
| 23 | Legguards of Bitter Cold (278611) | 179.4 |  |  |  | 179.4 | 170.6 | 175.3 | 173.0 | 167.8 | 179.1 | 173.6 | top |  |
| 24 | Kaldorei Resistance Leggings (278511) | 176.1 |  |  |  | 176.1 | 171.1 | 171.6 | 173.7 | 175.0 | 178.0 | 168.0 | top |  |
| 25 | Eldritch Reinforced Legplates (18380) | 175.6 |  |  |  | 175.6 | 167.5 | 170.6 | 166.6 | 160.0 | 174.6 | 167.6 | top |  |
| 28 | Lightforge Legplates (16728) | 163.6 |  |  | 3.5 | 167.1 | 163.4 | 163.1 | 162.3 | 161.8 | 169.9 | 160.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Imperial Plate Leggings (12429) | 140.8 |  |  | 16.1 | 156.9 | 151.5 | 153.4 | 148.4 | 143.9 | 157.2 | 151.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 42 | Blademaster Leggings (12963) | 89.1 |  |  |  | 89.1 | 153.9 | 84.5 | 107.6 | 117.2 | 102.9 | 87.1 | guide |  |
| 43 | Bloodmail Legguards (14612) | 133.2 |  |  | 18.0 | 151.2 | 148.5 | 147.7 | 150.5 | 152.7 | 153.4 | 144.6 | set partner |  |
| 48 | Beaststalker's Pants (16678) | 119.5 |  |  | 13.7 | 133.2 | 135.3 | 129.5 | 139.7 | 149.1 | 138.6 | 125.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Savage Gladiator Leggings (11728) | 141.6 |  |  |  | 141.6 | 139.7 | 137.4 | 143.4 | 148.2 | 144.2 | 133.1 | unvalued: set not in the sim |  |
| 64 | Blessed Plate Leggings (250591) | 115.6 |  |  | 18.0 | 133.6 | 128.9 | 129.9 | 125.2 | 120.5 | 132.6 | 127.0 | set partner |  |
| 70 | Defias Enforcer's Legguards (276746) | 73.3 |  |  |  | 73.3 | 130.0 | 70.6 | 85.1 | 89.6 | 81.9 | 69.8 | unvalued: set not in the sim |  |
| 74 | Shadowcraft Pants (16709) | 97.9 |  |  | 13.7 | 111.6 | 113.1 | 107.8 | 118.8 | 128.1 | 114.8 | 102.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Krol'dok Warplate Legplates (287013) | 111.8 |  |  |  | 111.8 | 112.2 | 107.8 | 108.3 | 112.9 | 116.2 | 102.9 | unvalued: set not in the sim |  |
| 117 | Stormshroud Pants (15057) | 85.2 |  |  | 5.7 | 90.9 | 91.6 | 86.6 | 97.6 | 100.9 | 93.3 | 85.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 134 | Wildheart Kilt (16719) | 78.5 |  |  | 15.1 | 93.6 | 89.7 | 91.7 | 90.0 | 87.9 | 93.1 | 90.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Magister's Leggings (16687) | 35.4 |  |  | 3.5 | 38.9 | 87.8 | 37.7 | 41.3 | 37.7 | 42.9 | 38.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Kilt of Elements (16668) | 54.2 |  |  | 3.5 | 57.7 | 55.9 | 55.7 | 51.6 | 49.5 | 56.5 | 53.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 205 | Dreadmist Leggings (16699) | 40.1 |  |  | 3.5 | 43.6 | 41.0 | 41.9 | 40.9 | 39.2 | 41.8 | 39.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 218 | Devout Skirt (16694) | 33.4 |  |  | 3.5 | 36.9 | 34.8 | 35.5 | 34.6 | 33.1 | 35.5 | 33.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (44 of 1785 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleboots of Heroism (226857) | 148.5 |  |  | 15.9 | 164.3 | 215.0 | 161.0 | 161.3 | 154.4 | 170.5 | 161.6 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Greaves of Glory (280900) | 181.3 |  |  | 13.3 | 194.7 | 186.6 | 190.3 | 186.9 | 181.1 | 194.8 | 188.6 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Sabatons of Heroism (226871) | 139.3 |  |  | 15.9 | 155.2 | 190.6 | 150.9 | 151.5 | 148.1 | 160.0 | 148.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Earthshaker Sabatons (278961) | 175.5 |  |  |  | 175.5 | 167.6 | 168.8 | 163.6 | 166.9 | 182.2 | 177.6 | top |  |
| 5 | Sabatons of Glory (280906) | 164.8 |  |  | 2.5 | 167.4 | 166.5 | 160.6 | 160.5 | 172.4 | 178.5 | 164.4 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 6 | Ashleaf Treads (278409) | 111.9 |  |  |  | 111.9 | 172.6 | 108.7 | 116.6 | 118.8 | 121.4 | 107.2 | top |  |
| 7 | Greaves of Glory (273947) | 167.9 |  |  |  | 167.9 | 160.3 | 163.9 | 160.8 | 155.4 | 168.0 | 162.3 | top |  |
| 8 | Boots of Emerald Lightning (278444) | 108.8 |  |  |  | 108.8 | 166.1 | 104.9 | 117.8 | 121.9 | 117.5 | 102.8 | top |  |
| 9 | Rootbreaker Boots (278214) | 161.2 |  |  |  | 161.2 | 158.5 | 157.1 | 158.8 | 160.4 | 164.5 | 154.0 | top |  |
| 10 | Bloodmail Boots (14616) | 91.4 |  |  | 18.0 | 109.4 | 164.4 | 107.1 | 113.8 | 112.7 | 117.0 | 107.8 | top |  |
| 11 | Sabatons of Glory (273951) | 150.7 |  |  |  | 150.7 | 149.8 | 144.6 | 144.4 | 154.7 | 160.6 | 147.8 | top |  |
| 12 | Summitrider Footpads (278274) | 62.1 |  |  |  | 62.1 | 160.4 | 59.8 | 67.3 | 60.4 | 70.4 | 61.8 | top |  |
| 13 | Pulsewalker Boots (278919) | 147.4 |  |  |  | 147.4 | 145.7 | 141.8 | 152.8 | 159.0 | 149.5 | 136.2 | top |  |
| 14 | Monolith Sabatons (278439) | 149.8 |  |  |  | 149.8 | 150.5 | 145.7 | 146.7 | 153.4 | 157.3 | 141.4 | top |  |
| 15 | Defiler's Plate Greaves (20208) | 138.1 |  |  | 12.9 | 151.0 | 148.9 | 147.3 | 149.0 | 150.7 | 153.9 | 144.5 | top |  |
| 16 | Stillwater Striders (278930) | 130.6 |  |  |  | 130.6 | 129.1 | 125.6 | 137.9 | 145.0 | 132.4 | 120.2 | top |  |
| 17 | Depleted Thorium Sabatons (279263) | 140.3 |  |  |  | 140.3 | 134.6 | 136.6 | 131.5 | 126.7 | 139.9 | 133.9 | top |  |
| 18 | Boots of Valor (16734) | 122.8 |  |  | 16.1 | 138.9 | 136.2 | 134.9 | 134.4 | 134.6 | 140.2 | 131.1 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Drudge Boots (21532) | 128.5 |  |  |  | 128.5 | 126.5 | 124.7 | 131.5 | 136.6 | 130.5 | 120.8 | top |  |
| 20 | Ribsteel Footguards (13259) | 134.7 |  |  |  | 134.7 | 131.6 | 130.5 | 131.3 | 131.6 | 135.9 | 126.9 | top, guide |  |
| 21 | Defiler's Lamellar Greaves (20181) | 130.3 |  |  |  | 130.3 | 128.9 | 127.0 | 128.8 | 130.9 | 133.8 | 124.7 | top |  |
| 22 | Foreststalker Treads (278480) | 125.3 |  |  |  | 125.3 | 122.2 | 120.4 | 129.5 | 133.7 | 125.5 | 115.2 | top |  |
| 23 | Sapphiron's Scale Boots (13070) | 131.5 |  |  |  | 131.5 | 128.7 | 128.0 | 128.5 | 128.9 | 133.5 | 125.3 | top, guide |  |
| 24 | Windreaver Greaves (13967) | 73.4 |  |  |  | 73.4 | 132.9 | 71.1 | 84.1 | 89.3 | 83.8 | 71.0 | top, guide |  |
| 25 | Furbolg Berserker's Boots (287033) | 122.8 |  |  |  | 122.8 | 119.3 | 118.6 | 114.2 | 120.3 | 132.5 | 130.4 | top, guide |  |
| 26 | Grimy Metal Boots (18521) | 126.4 |  |  |  | 126.4 | 128.9 | 122.2 | 126.0 | 129.4 | 132.2 | 121.5 | top, guide |  |
| 27 | Battlechaser's Greaves (12555) | 126.4 |  |  |  | 126.4 | 125.1 | 123.2 | 126.0 | 128.8 | 129.9 | 120.8 | top |  |
| 33 | Imperial Plate Boots (12426) | 102.0 |  |  | 16.1 | 118.1 | 114.3 | 115.6 | 111.8 | 108.5 | 118.5 | 114.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 37 | Lightforge Boots (16725) | 112.3 |  |  | 3.5 | 115.8 | 111.2 | 112.5 | 108.4 | 104.3 | 115.3 | 110.3 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Beaststalker's Boots (16675) | 89.6 |  |  | 13.7 | 103.3 | 104.9 | 100.0 | 108.3 | 115.6 | 106.7 | 96.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Savage Gladiator Greaves (11731) | 108.3 |  |  |  | 108.3 | 107.3 | 105.0 | 110.2 | 114.6 | 110.7 | 101.8 | unvalued: set not in the sim |  |
| 42 | Defiler's Leather Boots (20186) | 95.6 |  |  | 12.9 | 108.5 | 106.8 | 105.4 | 109.5 | 112.4 | 109.3 | 101.9 | set partner |  |
| 48 | Defiler's Chain Greaves (20154) | 91.8 |  |  | 12.9 | 104.7 | 104.3 | 101.1 | 106.2 | 110.1 | 106.1 | 97.0 | set partner |  |
| 49 | Defiler's Mail Greaves (20199) | 91.8 |  |  | 12.9 | 104.7 | 104.3 | 101.1 | 106.2 | 110.1 | 106.1 | 97.0 | set partner |  |
| 51 | Shadowcraft Boots (16711) | 76.4 |  |  | 13.7 | 90.1 | 108.8 | 87.3 | 98.2 | 105.6 | 95.0 | 84.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Blessed Plate Boots (250587) | 88.8 |  |  | 18.0 | 106.8 | 103.7 | 104.9 | 101.6 | 99.0 | 107.7 | 104.2 | set partner |  |
| 89 | Defiler's Lizardhide Boots (20167) | 86.9 |  |  | 4.4 | 91.4 | 89.0 | 88.6 | 90.6 | 91.7 | 91.3 | 85.5 | set partner |  |
| 136 | Defias Enforcer's Prowlers (287021) | 75.0 |  |  |  | 75.0 | 70.8 | 73.1 | 71.7 | 69.6 | 73.4 | 71.3 | unvalued: set not in the sim |  |
| 165 | Boots of Elements (16670) | 49.4 |  |  | 3.5 | 52.9 | 53.9 | 51.4 | 53.8 | 56.4 | 55.2 | 49.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Wildheart Boots (16715) | 33.0 |  |  | 15.1 | 48.1 | 46.3 | 46.7 | 45.5 | 44.0 | 47.0 | 45.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Dreadmist Sandals (16704) | 41.3 |  |  | 3.5 | 44.8 | 41.9 | 43.0 | 42.1 | 40.3 | 42.6 | 40.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 221 | Devout Sandals (16691) | 24.7 |  |  | 3.5 | 28.2 | 26.7 | 27.2 | 26.5 | 25.4 | 27.2 | 25.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Stormcloth Boots (10039) | 26.1 |  |  |  | 26.1 | 24.4 | 25.0 | 24.4 | 23.3 | 24.9 | 23.7 | unvalued: set not in the sim |  |
| 227 | Magister's Boots (16682) | 22.0 |  |  | 3.5 | 25.5 | 24.2 | 24.6 | 24.0 | 23.0 | 24.7 | 23.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (39 of 831 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 56.9 |  |  |  | 56.9 | 141.9 | 54.9 | 68.9 | 70.1 | 66.8 | 55.9 | top, current | yes |
| 2 | Don Julio's Band (19325) | 70.6 |  |  |  | 70.6 | 122.2 | 68.7 | 75.1 | 70.3 | 74.5 | 69.9 | top, guide |  |
| 3 | Warden's Signet of Ferocity (275981) | 68.9 |  |  |  | 68.9 | 121.4 | 67.7 | 72.3 | 68.6 | 73.4 | 69.1 | top, current | yes |
| 4 | Watcher's Signet of Ferocity (275976) | 62.3 |  |  |  | 62.3 | 115.2 | 61.3 | 65.9 | 62.3 | 67.0 | 62.7 | top |  |
| 5 | Band of the Better Half (284716) | 100.8 |  |  |  | 100.8 | 96.1 | 96.7 | 95.6 | 105.2 | 109.7 | 110.2 | top, unvalued: set not in the sim |  |
| 6 | Cutthroat's Signet (272408) | 48.2 |  |  |  | 48.2 | 105.8 | 46.5 | 58.5 | 61.8 | 55.9 | 46.6 | top, guide |  |
| 7 | Tracker's Signet of Ferocity (275972) | 51.5 |  |  |  | 51.5 | 105.1 | 50.6 | 55.3 | 51.9 | 56.3 | 52.2 | top |  |
| 8 | Band of the Bound Wyrm (278395) | 35.1 |  |  |  | 35.1 | 100.5 | 33.9 | 39.6 | 35.5 | 40.3 | 35.2 | top |  |
| 9 | Initiate's Signet of Ferocity (275968) | 44.9 |  |  |  | 44.9 | 98.9 | 44.2 | 48.9 | 45.6 | 49.9 | 45.8 | top |  |
| 10 | Ring of Last Light (278311) | 93.1 |  |  |  | 93.1 | 87.2 | 91.0 | 92.2 | 89.9 | 92.1 | 90.3 | top |  |
| 11 | Blackstone Ring (17713) | 37.2 |  |  |  | 37.2 | 91.8 | 36.8 | 41.6 | 38.7 | 42.7 | 39.0 | top, guide |  |
| 12 | Ring of Root and Star (278506) | 76.9 |  |  |  | 76.9 | 76.8 | 74.6 | 80.1 | 86.5 | 79.8 | 71.5 | top |  |
| 13 | Ring of Violet Diamonds (278921) | 75.0 |  |  |  | 75.0 | 72.0 | 72.4 | 71.6 | 80.2 | 83.6 | 84.6 | top |  |
| 14 | Venomvessel Ring (280015) | 23.9 |  |  |  | 23.9 | 84.5 | 23.1 | 28.5 | 24.9 | 29.1 | 24.7 | top, guide |  |
| 15 | Tarnished Elven Ring (18500) | 24.1 |  |  |  | 24.1 | 82.3 | 23.5 | 33.7 | 35.8 | 32.1 | 25.1 | top |  |
| 16 | Warden's Signet of Vigilance (275984) | 66.7 |  |  |  | 66.7 | 67.7 | 61.7 | 65.6 | 81.5 | 76.9 | 68.6 | top, guide |  |
| 17 | Myrmidon's Signet (2246) | 78.1 |  |  |  | 78.1 | 75.3 | 76.0 | 79.1 | 80.9 | 78.1 | 73.7 | top, guide |  |
| 18 | Legionnaire's Band (19510) | 72.2 |  |  |  | 72.2 | 71.3 | 70.6 | 75.9 | 80.2 | 74.2 | 69.0 | top |  |
| 19 | Nordrassil's Ward (279518) | 70.8 |  |  |  | 70.8 | 71.8 | 68.2 | 71.8 | 78.7 | 74.6 | 64.1 | top |  |
| 20 | Watcher's Signet of Vigilance (275980) | 62.9 |  |  |  | 62.9 | 64.2 | 58.0 | 61.9 | 78.0 | 73.3 | 65.2 | top |  |
| 21 | Loop of Lingering Echoes (278433) | 74.3 |  |  |  | 74.3 | 69.7 | 73.2 | 74.5 | 72.9 | 73.7 | 73.2 | top |  |
| 22 | Rune Band of Wizardry (22339) | 18.9 |  |  |  | 18.9 | 74.3 | 18.4 | 23.4 | 20.4 | 24.0 | 20.2 | top, guide |  |
| 23 | Tracker's Signet of Vigilance (275975) | 58.3 |  |  |  | 58.3 | 59.4 | 53.8 | 57.2 | 72.3 | 68.4 | 61.4 | top |  |
| 24 | Nighthunt Signet (278547) | 67.2 |  |  |  | 67.2 | 65.8 | 65.4 | 68.4 | 72.1 | 67.3 | 63.3 | top |  |
| 25 | Magma Forged Band (22255) | 58.7 |  |  |  | 58.7 | 58.7 | 57.1 | 63.0 | 67.8 | 60.6 | 55.3 | top |  |
| 26 | Signet of the Soulless Rider (284102) | 39.7 |  |  |  | 39.7 | 66.4 | 39.8 | 42.2 | 41.0 | 43.9 | 42.0 | unvalued: set not in the sim |  |
| 27 | Legionnaire's Band (19511) | 58.5 |  |  |  | 58.5 | 57.8 | 57.2 | 61.6 | 65.2 | 60.3 | 56.1 | top |  |
| 28 | Queen Guard's Royal Seal (284282) | 59.1 |  |  |  | 59.1 | 58.1 | 57.9 | 61.7 | 64.9 | 60.7 | 56.9 | top |  |
| 29 | Sawyer Family Seal (276333) | 58.0 |  |  |  | 58.0 | 55.9 | 57.1 | 57.0 | 55.8 | 64.8 | 63.4 | top |  |
| 30 | Drakeclaw Band of the Tiger (10795, suffix 694) | 49.0 |  |  |  | 49.0 | 51.9 | 47.9 | 55.2 | 64.2 | 54.3 | 46.1 | top |  |
| 31 | Painweaver Band (13098) | 63.9 |  |  |  | 63.9 | 59.2 | 61.9 | 63.2 | 60.9 | 61.8 | 60.5 | top, guide |  |
| 32 | Opal Ring of the Tiger (11980, suffix 699) | 54.0 |  |  |  | 54.0 | 54.5 | 53.2 | 58.6 | 63.6 | 57.0 | 52.5 | top |  |
| 33 | Band of the Ogre King (18522) | 63.5 |  |  |  | 63.5 | 59.9 | 62.3 | 61.9 | 60.8 | 63.0 | 61.5 | top, guide |  |
| 35 | Ezra's Seal of Authenticity (276396) | 52.1 |  |  |  | 52.1 | 54.0 | 49.9 | 55.9 | 61.8 | 55.2 | 48.2 | guide |  |
| 36 | Ring of Feral Hunger (279512) | 61.8 |  |  |  | 61.8 | 58.2 | 60.7 | 60.3 | 59.3 | 61.3 | 59.9 | top |  |
| 40 | Dragonslayer's Signet (18403) | 60.0 |  |  |  | 60.0 | 54.4 | 57.5 | 59.0 | 56.1 | 56.9 | 55.3 | top |  |
| 42 | Warden's Signet of Brilliance (275982) | 59.6 |  |  |  | 59.6 | 54.9 | 57.4 | 58.7 | 56.1 | 57.0 | 55.4 | top |  |
| 44 | Band of Flesh (13373) | 58.3 |  |  |  | 58.3 | 55.5 | 56.4 | 57.2 | 57.0 | 57.3 | 54.4 | guide |  |
| 157 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (64 of 116 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 219.5 |  |  | 219.5 | 219.5 | 219.5 | 219.5 | 219.5 | 219.5 | 219.5 | top, current | yes |
| 2 | Royal Seal of Eldre'Thalas (18466) | 87.0 |  |  |  | 87.0 | 85.9 | 86.9 | 87.3 | 86.3 | 104.2 | 103.0 | top, guide |  |
| 3 | Adaptive Combat Assistant (272437) | 29.4 | 44.1 |  |  | 73.6 | 72.5 | 70.6 | 70.1 | 79.5 | 81.6 | 83.2 | top, current | yes |
| 4 | Prism of Duality (278304) | 3.0 |  |  |  | 3.0 | 70.9 | 3.2 | 9.3 | 6.4 | 10.2 | 6.4 | top |  |
| 5 | Smolderweb's Eye (13213) | 2.5 |  |  |  | 2.5 | 59.2 | 2.7 | 7.7 | 5.3 | 8.5 | 5.4 | top, guide |  |
| 6 | Rune of the Guard Captain (19120) | 17.9 |  |  |  | 17.9 | 56.8 | 18.1 | 21.5 | 19.8 | 22.3 | 20.1 | top, guide |  |
| 7 | Onyxia Blood Talisman (18406) | 31.7 |  |  |  | 31.7 | 36.5 | 28.5 | 40.2 | 55.7 | 37.0 | 23.5 | top |  |
| 8 | Heart of Wyrmthalak (22321) | 9.8 | 44.8 |  |  | 54.7 | 52.3 | 54.0 | 54.4 | 53.3 | 53.4 | 53.2 | top, guide |  |
| 9 | Darkmoon Card: Heroism (19287) | 0.0 | 47.5 |  |  | 47.5 | 47.5 | 47.5 | 47.5 | 47.5 | 47.5 | 47.5 | top |  |
| 10 | Hand of Justice (11815) | 13.9 | 26.2 |  |  | 40.1 | 39.5 | 40.1 | 40.0 | 40.0 | 40.3 | 40.3 | top, guide |  |
| 11 | Seed of Eternity (278208) | 25.8 |  |  |  | 25.8 | 30.3 | 24.0 | 29.8 | 40.0 | 31.1 | 20.0 | top |  |
| 12 | Behemoth Bones (280065) | 39.4 |  |  |  | 39.4 | 37.5 | 39.4 | 39.2 | 39.0 | 39.7 | 39.7 | top, guide |  |
| 13 | Frostwolf Insignia Rank 6 (17909) | 9.0 |  |  |  | 9.0 | 21.3 | 5.9 | 23.9 | 38.4 | 17.1 | 6.2 | top, unvalued: unmodelled use |  |
| 14 | Darkmoon Card: Maelstrom (19289) | 0.0 | 36.1 |  |  | 36.1 | 36.1 | 36.1 | 36.1 | 36.1 | 36.1 | 36.1 | top, guide |  |
| 15 | Counterattack Lodestone (18537) | 34.7 |  |  |  | 34.7 | 33.1 | 34.8 | 34.5 | 34.5 | 35.1 | 35.1 | top, guide |  |
| 16 | The Hanging Thread (278939) | 34.7 |  |  |  | 34.7 | 33.1 | 34.8 | 34.5 | 34.5 | 35.1 | 35.1 | top |  |
| 17 | Blackhand's Breadth (13965) | 32.6 |  |  |  | 32.6 | 30.0 | 31.5 | 33.1 | 31.5 | 31.7 | 31.1 | top, guide |  |
| 18 | Lucky Shovelnose Tuft (280060) | 30.2 |  |  |  | 30.2 | 29.0 | 30.2 | 30.1 | 30.1 | 31.1 | 30.9 | top |  |
| 19 | Scalding Flamehoof (280074) | 27.4 |  |  |  | 27.4 | 26.9 | 26.7 | 28.6 | 30.1 | 27.9 | 25.9 | top, guide |  |
| 20 | Cannonball Runner (13382) | 1.2 |  |  |  | 1.2 | 29.6 | 1.3 | 3.9 | 2.7 | 4.3 | 2.7 | top, guide: unmodelled use |  |
| 21 | Defender's Grip Stabilizer (272440) | 8.5 |  |  |  | 8.5 | 16.3 | 7.4 | 15.2 | 29.5 | 17.1 | 3.7 | top, guide |  |
| 22 | Vigilance Charm (18370) | 27.4 |  |  |  | 27.4 | 26.3 | 27.5 | 27.4 | 27.4 | 28.3 | 28.1 | top |  |
| 23 | Thaelemaches' Talisman (276337) | 25.4 |  |  |  | 25.4 | 23.3 | 25.1 | 25.2 | 24.6 | 25.0 | 24.9 | top |  |
| 24 | Mark of the Chosen (17774) | 0.0 | 23.8 |  |  | 23.8 | 23.8 | 23.8 | 23.8 | 23.8 | 23.8 | 23.8 | top |  |
| 25 | Defiler's Talisman (20072) | 23.1 |  |  |  | 23.1 | 21.2 | 22.0 | 21.8 | 20.8 | 21.6 | 20.5 | top, unvalued: unmodelled use |  |
| 26 | Shen'dralar Relic (277559) | 22.7 |  |  |  | 22.7 | 20.0 | 21.4 | 21.5 | 20.2 | 20.8 | 19.9 | top |  |
| 28 | Defiler's Talisman (21115) | 19.3 |  |  |  | 19.3 | 17.7 | 18.3 | 18.1 | 17.3 | 18.0 | 17.1 | unvalued: unmodelled use |  |
| 30 | Smotts' Compass (4130) | 4.5 |  |  |  | 4.5 | 10.7 | 2.9 | 11.9 | 19.2 | 8.5 | 3.1 | guide |  |
| 31 | Mark of Tyranny (13966) | 4.5 |  |  |  | 4.5 | 10.7 | 2.9 | 11.9 | 19.2 | 8.5 | 3.1 | guide |  |
| 32 | Frostwolf Insignia Rank 3 (17906) | 4.5 |  |  |  | 4.5 | 10.7 | 2.9 | 11.9 | 19.2 | 8.5 | 3.1 | unvalued: unmodelled use |  |
| 33 | Frostwolf Insignia Rank 4 (17907) | 4.5 |  |  |  | 4.5 | 10.7 | 2.9 | 11.9 | 19.2 | 8.5 | 3.1 | unvalued: unmodelled use |  |
| 34 | Frostwolf Insignia Rank 5 (17908) | 4.5 |  |  |  | 4.5 | 10.7 | 2.9 | 11.9 | 19.2 | 8.5 | 3.1 | unvalued: unmodelled use |  |
| 35 | Arena Grand Master (19024) | 4.5 |  |  |  | 4.5 | 10.7 | 2.9 | 11.9 | 19.2 | 8.5 | 3.1 | guide: unmodelled use |  |
| 39 | The Lion Horn of Stormwind (14557) | 5.2 |  |  |  | 5.2 | 10.0 | 4.6 | 9.4 | 18.1 | 10.5 | 2.3 | guide |  |
| 41 | Force of Will (11810) | 2.6 | 6.1 |  |  | 8.7 | 11.1 | 8.4 | 10.8 | 15.2 | 11.3 | 7.2 | guide |  |
| 42 | Hyper-Radiant Flame Reflector (18638) | 13.6 |  |  |  | 13.6 | 10.3 | 12.7 | 13.3 | 11.8 | 11.8 | 11.6 | unvalued: unmodelled use |  |
| 46 | Glimmering Mithril Insignia (10418) | 11.2 |  |  |  | 11.2 | 11.1 | 10.8 | 9.9 | 9.3 | 11.4 | 10.6 | unvalued: unmodelled use |  |
| 54 | Infernal Lasso (219345) | 1.8 |  |  |  | 1.8 | 1.7 | 1.8 | 1.8 | 1.8 | 1.8 | 1.8 | unvalued: unmodelled use |  |
| 63 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.1 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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

## mainhand (44 of 756 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Alcor's Sunrazor (14555) | 7.6 | 29.3 |  |  | 36.9 | 35.0 | 36.3 | 36.7 | 35.8 | 35.9 | 35.7 | top, current | yes |
| 2 | Secare'alas, Edge of Shattering Skies (278461) | 17.9 |  | -61.7 |  | -43.8 | 11.6 | -44.4 | -39.5 | -42.5 | -38.8 | -42.7 | top |  |
| 3 | Pip's Skinner (12709) | 23.2 |  | -27.1 |  | -3.9 | -5.0 | -3.9 | -4.1 | -4.1 | -3.7 | -3.7 | top |  |
| 4 | Eskhandar's Right Claw (18203) | 0.0 | 56.0 | -80.9 | 10.3 | -14.5 | -14.5 | -14.5 | -14.5 | -14.5 | -14.5 | -14.5 | top |  |
| 5 | Flurry Axe (871) | 0.0 | 104.7 | -120.1 |  | -15.4 | -15.4 | -15.4 | -15.4 | -15.4 | -15.4 | -15.4 | top |  |
| 6 | Iceblade Hacker (13952) | 0.0 | 278.3 | -296.9 |  | -18.6 | -18.6 | -18.6 | -18.6 | -18.6 | -18.6 | -18.6 | top, guide |  |
| 7 | Felstriker (12590) | 0.0 | 62.7 | -83.6 |  | -20.8 | -20.8 | -20.8 | -20.8 | -20.8 | -20.8 | -20.8 | top, guide |  |
| 8 | Bonescraper (13368) | 34.7 |  | -58.4 |  | -23.6 | -25.3 | -23.6 | -23.8 | -23.9 | -23.3 | -23.3 | top |  |
| 9 | Scarlet Kris (5267) | 40.9 |  | -74.6 |  | -33.7 | -33.7 | -35.4 | -30.6 | -26.9 | -33.1 | -37.8 | top |  |
| 10 | Dark Whisper Blade (20720) | 15.8 |  | -53.7 |  | -37.9 | -39.1 | -38.4 | -38.6 | -39.1 | -38.7 | -39.2 | top |  |
| 11 | Frightalon (14024) | 23.2 |  | -62.8 |  | -39.6 | -40.7 | -39.6 | -39.7 | -39.8 | -39.4 | -39.4 | top |  |
| 12 | Lefty's Brass Knuckle (22317) | 47.9 |  | -108.5 |  | -60.6 | -59.6 | -61.5 | -55.5 | -50.1 | -57.6 | -62.5 | top |  |
| 13 | King Mosh's Tooth (286613) | 38.9 |  | -98.7 |  | -59.8 | -58.8 | -60.7 | -55.2 | -50.2 | -57.6 | -61.8 | top |  |
| 14 | Ironfoe (11684) | 0.0 | 150.0 | -200.7 |  | -50.7 | -50.7 | -50.7 | -50.7 | -50.7 | -50.7 | -50.7 | top, guide |  |
| 15 | Ironwood Blade (279259) | 47.6 |  | -154.5 |  | -106.9 | -53.1 | -107.9 | -103.1 | -106.5 | -101.8 | -106.2 | top, guide |  |
| 16 | Dire Nail of the Tiger (10828, suffix 689) | 37.1 |  | -96.7 |  | -59.5 | -59.3 | -60.1 | -56.6 | -53.4 | -57.5 | -60.4 | top |  |
| 16 | Dire Nail of the Tiger (10828, suffix 688) | 36.5 |  | -96.7 |  | -60.1 | -59.7 | -60.7 | -56.8 | -53.1 | -58.0 | -61.3 | top |  |
| 17 | Julie's Dagger (6660) | 0.0 |  | -55.3 |  | -55.3 | -55.3 | -55.3 | -55.3 | -55.3 | -55.3 | -55.3 | top, unvalued: unmodelled chance on hit |  |
| 18 | Darrowspike (13984) | 0.0 | 26.8 | -83.0 |  | -56.2 | -56.2 | -56.2 | -56.2 | -56.2 | -56.2 | -56.2 | top |  |
| 19 | Scout's Blade (19542) | 37.8 |  | -104.5 |  | -66.8 | -65.5 | -68.2 | -61.8 | -56.3 | -64.9 | -70.4 | top |  |
| 20 | Shadowblade (2163) | 13.3 | 23.7 | -150.8 |  | -113.8 | -56.4 | -114.0 | -106.4 | -106.6 | -106.8 | -111.9 | top |  |
| 21 | Tooth of the Matriarch (280021) | 37.9 |  | -107.7 |  | -69.7 | -69.4 | -71.1 | -65.2 | -61.4 | -68.3 | -72.4 | top |  |
| 22 | Bone Slicing Hatchet (18737) | 37.8 |  | -110.1 |  | -72.3 | -71.1 | -73.8 | -67.3 | -61.9 | -70.5 | -76.0 | top |  |
| 23 | Greenhammer (279261) | 42.9 |  | -164.0 |  | -121.1 | -65.1 | -122.6 | -113.8 | -113.5 | -115.1 | -122.4 | top, guide |  |
| 25 | Hookfang Shanker (11635) | 0.0 | 14.5 | -89.1 |  | -74.6 | -74.6 | -74.6 | -74.6 | -74.6 | -74.6 | -74.6 | top |  |
| 29 | Quel'Serrar (18348) | 21.2 | 24.7 | -127.5 |  | -81.5 | -83.3 | -82.6 | -82.8 | -83.7 | -83.0 | -83.9 | guide |  |
| 32 | Mirah's Song (15806) | 44.2 |  | -141.2 |  | -97.0 | -96.6 | -97.7 | -93.3 | -89.2 | -94.6 | -98.2 | guide |  |
| 33 | Talon of Tor'Rel (280012) | 28.2 |  | -121.1 |  | -92.9 | -94.6 | -93.4 | -93.6 | -94.0 | -93.4 | -93.8 | guide |  |
| 35 | Scaleguard Scimitar (280022) | 66.5 |  | -166.4 |  | -100.0 | -102.5 | -100.8 | -100.9 | -102.0 | -94.0 | -95.2 | guide |  |
| 38 | Enchanted Azsharite Felbane Dagger (10697) | 20.8 |  | -117.9 |  | -97.1 | -98.1 | -97.1 | -97.2 | -97.3 | -96.9 | -96.9 | unvalued: unmodelled use |  |
| 43 | Silent Fang (13953) | 0.0 |  | -102.4 |  | -102.4 | -102.4 | -102.4 | -102.4 | -102.4 | -102.4 | -102.4 | unvalued: unmodelled chance on hit |  |
| 83 | Cinderedge Crescent (280029) | 51.8 |  | -194.2 |  | -142.4 | -146.1 | -143.9 | -143.4 | -145.1 | -144.1 | -145.2 | guide |  |
| 84 | Thrash Blade (17705) | 0.0 | 112.5 | -255.9 |  | -143.4 | -143.4 | -143.4 | -143.4 | -143.4 | -143.4 | -143.4 | guide |  |
| 116 | Blade of Senseless Slaughter (284101) | 48.5 |  | -218.2 |  | -169.7 | -171.1 | -170.4 | -168.6 | -167.2 | -168.6 | -170.9 | unvalued: set not in the sim |  |
| 119 | Krol Blade (2244) | 61.5 |  | -229.7 |  | -168.2 | -172.4 | -169.8 | -168.4 | -170.3 | -169.3 | -170.4 | guide |  |
| 124 | Hurd Smasher (13198) | 0.0 |  | -174.2 |  | -174.2 | -174.2 | -174.2 | -174.2 | -174.2 | -174.2 | -174.2 | unvalued: unmodelled chance on hit |  |
| 141 | Fist of Stone (17733) | 21.2 |  | -201.6 |  | -180.4 | -182.1 | -181.4 | -181.6 | -182.6 | -181.8 | -182.8 | unvalued: unmodelled chance on hit |  |
| 146 | Dal'Rend's Sacred Charge (12940) | 43.6 |  | -226.4 |  | -182.9 | -185.9 | -183.9 | -182.4 | -184.0 | -183.5 | -184.1 | guide |  |
| 160 | Fist of Stone (17943) | 4.5 |  | -200.2 |  | -195.7 | -195.8 | -195.9 | -196.2 | -196.5 | -195.7 | -196.0 | unvalued: unmodelled chance on hit |  |
| 175 | Jang'thraze the Protector (9380) | 0.0 |  | -204.6 |  | -204.6 | -204.6 | -204.6 | -204.6 | -204.6 | -204.6 | -204.6 | unvalued: unmodelled use, chance on hit |  |
| 176 | Jang'thraze the Protector (11086) | 0.0 |  | -204.6 |  | -204.6 | -204.6 | -204.6 | -204.6 | -204.6 | -204.6 | -204.6 | unvalued: unmodelled use, chance on hit |  |
| 185 | Fist of the Damned (10804) | 1.3 |  | -216.4 |  | -215.1 | -213.8 | -215.2 | -214.0 | -211.8 | -213.7 | -215.8 | unvalued: unmodelled chance on hit |  |
| 210 | Demonfork (12621) | 0.0 |  | -241.1 |  | -241.1 | -241.1 | -241.1 | -241.1 | -241.1 | -241.1 | -241.1 | unvalued: unmodelled chance on hit |  |
| 218 | Serenity (12781) | 0.0 |  | -255.2 |  | -255.2 | -255.2 | -255.2 | -255.2 | -255.2 | -255.2 | -255.2 | unvalued: unmodelled chance on hit |  |

## offhand (32 of 1097 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Immovable Object (19321) | 474.5 |  |  |  | 474.5 | 466.8 | 464.6 | 445.0 | 427.6 | 515.7 | 494.3 | top, current | yes |
| 2 | Evergreen Shield (279262) | 468.7 |  |  |  | 468.7 | 458.8 | 457.0 | 437.2 | 417.7 | 496.5 | 473.9 | top, guide |  |
| 3 | Barrow Bastion (278992) | 440.8 |  |  |  | 440.8 | 443.6 | 428.2 | 419.5 | 415.4 | 477.7 | 444.1 | top |  |
| 4 | Intricately Runed Shield (18696) | 433.6 |  |  |  | 433.6 | 427.3 | 425.0 | 407.0 | 391.2 | 473.0 | 453.5 | top, guide |  |
| 5 | Barrier Shield (18499) | 428.2 |  |  |  | 428.2 | 422.5 | 417.9 | 397.8 | 377.6 | 472.1 | 438.5 | top, guide |  |
| 6 | Crystalline Rampart (278658) | 435.7 |  |  |  | 435.7 | 457.0 | 425.4 | 406.6 | 387.6 | 467.8 | 444.3 | top |  |
| 7 | Petrified Bark Shield (18352) | 413.3 |  |  |  | 413.3 | 408.4 | 405.5 | 388.0 | 373.1 | 453.6 | 435.1 | top |  |
| 8 | Bloodfur Bulwark (280063) | 414.2 |  |  |  | 414.2 | 407.4 | 403.2 | 383.4 | 363.1 | 451.5 | 417.9 | top, guide |  |
| 9 | Bulwark of Lost Seasons (278216) | 411.3 |  |  |  | 411.3 | 413.8 | 401.2 | 387.3 | 383.8 | 450.1 | 417.1 | top |  |
| 10 | Dreadguard's Protector (18756) | 409.2 |  |  |  | 409.2 | 402.3 | 400.9 | 382.5 | 367.8 | 437.3 | 418.6 | top, guide |  |
| 11 | Avalanchion's Stony Hide (18673) | 405.8 |  |  |  | 405.8 | 398.8 | 396.6 | 378.9 | 363.3 | 437.0 | 417.9 | top, guide |  |
| 12 | Fatebound Buckler (279831) | 395.7 |  |  |  | 395.7 | 390.0 | 387.4 | 373.6 | 362.0 | 426.8 | 407.5 | top |  |
| 13 | Raptorscale Bulwark (280014) | 394.1 |  |  |  | 394.1 | 391.4 | 385.4 | 370.6 | 361.4 | 424.5 | 403.1 | top |  |
| 14 | Masterwork Shield of Blocking (10271, suffix 1677) | 386.5 |  |  |  | 386.5 | 380.0 | 374.4 | 352.9 | 329.4 | 420.9 | 374.2 | top |  |
| 14 | Masterwork Shield of the Tiger (10271, suffix 698) | 382.8 |  |  |  | 382.8 | 379.2 | 374.7 | 362.8 | 354.0 | 411.9 | 391.1 | top |  |
| 14 | Masterwork Shield of the Tiger (10271, suffix 697) | 382.2 |  |  |  | 382.2 | 378.9 | 374.1 | 362.7 | 354.3 | 411.4 | 390.3 | top |  |
| 15 | Hyperion Shield of Blocking (10367, suffix 1678) | 386.5 |  |  |  | 386.5 | 380.0 | 374.4 | 352.9 | 329.4 | 420.9 | 374.2 | top |  |
| 15 | Hyperion Shield of the Tiger (10367, suffix 697) | 382.2 |  |  |  | 382.2 | 378.9 | 374.1 | 362.7 | 354.3 | 411.4 | 390.3 | top |  |
| 15 | Hyperion Shield of the Tiger (10367, suffix 698) | 382.8 |  |  |  | 382.8 | 379.2 | 374.7 | 362.8 | 354.0 | 411.9 | 391.1 | top |  |
| 16 | Exalted Shield of Blocking (14982, suffix 1678) | 386.5 |  |  |  | 386.5 | 380.0 | 374.4 | 352.9 | 329.4 | 420.9 | 374.2 | top |  |
| 16 | Exalted Shield of the Tiger (14982, suffix 698) | 382.8 |  |  |  | 382.8 | 379.2 | 374.7 | 362.8 | 354.0 | 411.9 | 391.1 | top |  |
| 16 | Exalted Shield of the Tiger (14982, suffix 697) | 382.2 |  |  |  | 382.2 | 378.9 | 374.1 | 362.7 | 354.3 | 411.4 | 390.3 | top |  |
| 17 | Draconian Deflector (12602) | 382.7 |  |  |  | 382.7 | 382.0 | 372.9 | 360.6 | 355.8 | 415.4 | 386.4 | top, guide |  |
| 18 | Crest of Retribution (13375) | 385.3 |  |  |  | 385.3 | 379.4 | 376.3 | 357.3 | 340.3 | 415.1 | 388.6 | top |  |
| 19 | Triumphant Shield of the Tiger (15687, suffix 699) | 384.9 |  |  |  | 384.9 | 381.6 | 376.8 | 365.4 | 357.0 | 414.3 | 393.1 | top |  |
| 20 | Mercurial Guard of Blocking (10158, suffix 1677) | 380.4 |  |  |  | 380.4 | 374.0 | 368.4 | 347.2 | 323.8 | 414.1 | 367.7 | top |  |
| 20 | Mercurial Guard of the Tiger (10158, suffix 697) | 376.0 |  |  |  | 376.0 | 372.9 | 368.0 | 356.9 | 348.7 | 404.7 | 383.8 | top |  |
| 20 | Mercurial Guard of the Tiger (10158, suffix 698) | 376.6 |  |  |  | 376.6 | 373.2 | 368.7 | 357.0 | 348.4 | 405.1 | 384.6 | top |  |
| 21 | Skullflame Shield (1168) | 375.7 | 8.7 |  |  | 384.4 | 378.4 | 375.6 | 356.7 | 340.6 | 411.6 | 392.5 | top |  |
| 22 | Observer's Shield (18485) | 359.6 |  |  |  | 359.6 | 411.2 | 351.5 | 338.6 | 321.5 | 391.4 | 370.0 | top, guide |  |
| 23 | Darrowshire Strongguard (14002) | 375.3 |  |  |  | 375.3 | 373.0 | 366.2 | 350.7 | 341.0 | 405.4 | 381.5 | top |  |
| 52 | Blackskull Shield (1169) | 335.2 |  |  |  | 335.2 | 330.1 | 325.1 | 308.2 | 303.8 | 363.4 | 348.7 | guide |  |

## ranged (30 of 332 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 30.3 |  |  |  | 30.3 | 85.2 | 29.9 | 34.7 | 31.8 | 35.7 | 32.0 | top, current | yes |
| 2 | Wraithfang Knives (278260) | 27.6 |  |  |  | 27.6 | 82.5 | 27.1 | 31.9 | 28.9 | 32.8 | 29.0 | top |  |
| 3 | Satyr's Bow (18323) | 7.1 |  |  |  | 7.1 | 63.5 | 7.3 | 12.3 | 9.9 | 13.2 | 10.0 | top, guide |  |
| 4 | Blackcrow (12651) | 8.7 |  |  |  | 8.7 | 60.2 | 8.7 | 14.7 | 13.9 | 14.7 | 10.7 | top, guide |  |
| 5 | Deep Jungle Rifle (280020) | 27.1 |  |  |  | 27.1 | 53.9 | 26.7 | 29.1 | 27.4 | 29.6 | 27.6 | top, guide |  |
| 6 | Bloodseeker (19107) | 37.1 |  |  |  | 37.1 | 37.3 | 36.6 | 40.0 | 43.2 | 39.1 | 36.2 | top, guide |  |
| 7 | Eaglehorn Long Bow (13023) | 29.4 |  |  |  | 29.4 | 30.3 | 28.2 | 33.2 | 37.4 | 30.7 | 26.5 | top |  |
| 8 | Precisely Calibrated Boomstick (2100) | 31.5 |  |  |  | 31.5 | 31.2 | 30.4 | 34.7 | 37.1 | 32.3 | 29.3 | top, guide |  |
| 9 | Archstrike Bow of the Beast (15289, suffix 990031) | 30.4 |  |  |  | 30.4 | 29.6 | 29.4 | 31.3 | 32.5 | 30.5 | 28.3 | top |  |
| 9 | Archstrike Bow of the Tiger (15289, suffix 684) | 29.5 |  |  |  | 29.5 | 29.7 | 29.0 | 32.0 | 34.7 | 31.1 | 28.7 | top |  |
| 10 | Heartseeking Crossbow (13040) | 27.2 |  |  |  | 27.2 | 28.0 | 26.1 | 30.6 | 34.3 | 28.4 | 24.6 | top |  |
| 11 | Starlight Throwing Knives (278540) | 27.3 |  |  |  | 27.3 | 28.7 | 27.0 | 29.3 | 33.7 | 30.7 | 26.4 | top |  |
| 12 | Ancient Bone Bow (18680) | 23.8 |  |  |  | 23.8 | 25.5 | 22.9 | 28.5 | 33.5 | 25.9 | 21.7 | top |  |
| 13 | Assassin's Throwing Axe (21135) | 23.8 |  |  |  | 23.8 | 25.5 | 22.9 | 28.5 | 33.5 | 25.9 | 21.7 | top |  |
| 14 | Escape Plan (287026) | 23.8 |  |  |  | 23.8 | 25.5 | 22.9 | 28.5 | 33.5 | 25.9 | 21.7 | top |  |
| 15 | Truesight Rifle (280083) | 33.3 |  |  |  | 33.3 | 30.9 | 32.4 | 33.0 | 31.9 | 32.4 | 31.7 | top, guide |  |
| 16 | Guttbuster (13139) | 25.5 |  |  |  | 25.5 | 26.5 | 24.9 | 29.0 | 32.6 | 27.3 | 24.2 | top |  |
| 17 | Hawkeye Bow of the Beast (15296, suffix 990031) | 30.4 |  |  |  | 30.4 | 29.6 | 29.4 | 31.3 | 32.5 | 30.5 | 28.3 | top |  |
| 18 | Gryphonwing Long Bow (13022) | 25.0 |  |  |  | 25.0 | 25.6 | 24.0 | 28.0 | 31.3 | 26.0 | 22.6 | top |  |
| 19 | Ankle Slicers (284587) | 31.3 |  |  |  | 31.3 | 29.2 | 30.4 | 30.1 | 29.4 | 30.2 | 29.4 | top |  |
| 20 | Crystal Slugthrower (20722) | 30.9 |  |  |  | 30.9 | 29.2 | 30.5 | 30.3 | 29.9 | 30.6 | 30.2 | top |  |
| 21 | Carapace Spine Crossbow (18738) | 28.2 |  |  |  | 28.2 | 27.5 | 26.9 | 29.3 | 30.8 | 27.9 | 25.3 | top |  |
| 22 | Gorewood Bow (16996) | 29.3 |  |  |  | 29.3 | 28.2 | 28.3 | 29.6 | 30.2 | 28.9 | 26.9 | top, guide |  |
| 23 | Outrider's Bow (19558) | 27.9 |  |  |  | 27.9 | 27.0 | 26.7 | 28.5 | 29.5 | 27.4 | 25.0 | top |  |
| 24 | Willey's Portable Howitzer (13380) | 28.9 |  |  |  | 28.9 | 27.0 | 28.1 | 27.8 | 27.1 | 27.9 | 27.1 | top |  |
| 25 | Blasthorn Bow of the Beast (15288, suffix 990159) | 26.3 |  |  |  | 26.3 | 25.5 | 25.5 | 26.9 | 27.7 | 26.3 | 24.6 | top |  |
| 27 | Burnside Rifle of the Beast (15324, suffix 990159) | 26.3 |  |  |  | 26.3 | 25.5 | 25.5 | 26.9 | 27.7 | 26.3 | 24.6 | top |  |
| 30 | Burstshot Harquebus (13248) | 27.0 |  |  |  | 27.0 | 25.2 | 26.3 | 26.0 | 25.3 | 26.1 | 25.4 | top |  |
| 36 | Riphook (12653) | 25.5 |  |  |  | 25.5 | 24.3 | 25.5 | 25.3 | 25.3 | 25.7 | 25.7 | top |  |
| 37 | Flightblade Throwing Axe (13173) | 24.7 |  |  |  | 24.7 | 23.7 | 24.7 | 24.6 | 24.6 | 25.5 | 25.3 | top |  |

