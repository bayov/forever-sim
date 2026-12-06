# Shortlist: druid_bear_balanced

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `28f173653e08eee53c80`, in 3m20s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.0% (below 8% hit), Defense 306.0 (below 440 Defense).

Final set: hit 7.0% (below 8% hit), Defense 306.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 114.2906, Hit 36.8588, Crit 32.4607, Dodge 22.9468, Defense 4.4878, Strength 3.1529
- below 8% hit: Expertise 129.4861, Hit 75.1456, Crit 31.4302, Dodge 16.8583, Defense 4.1187, Strength 3.0273
- above 8% hit: Expertise 109.2928, Crit 30.0807, Dodge 22.9695, Defense 4.2923, Strength 3.2159, Agility 2.9564
- below 440 Defense: Expertise 103.0356, Crit 36.8009, Hit 34.1490, Dodge 22.5588, Strength 3.1913, Defense 3.1136
- above 440 Defense: Expertise 98.4139, Hit 36.5744, Crit 30.0383, Dodge 18.3649, Strength 3.2066, Agility 2.6579

## head (40 of 1235 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 247.1 |  |  |  | 247.1 | 314.2 | 162.5 | 201.9 | 189.3 | top, current |  |
| 2 | Feralheart Faceguard (226801) | 295.3 |  |  | 12.3 | 307.6 | 288.0 | 286.9 | 248.5 | 231.0 | top, guide |  |
| 3 | Outlaw's Collar (279253) | 296.5 |  |  |  | 296.5 | 277.5 | 272.6 | 250.2 | 222.1 | top, guide |  |
| 4 | Defias Enforcer's Mask (287019) | 289.1 |  |  |  | 289.1 | 294.2 | 271.7 | 240.1 | 227.5 | top, guide: set not in the sim |  |
| 5 | Warbear Helm (252485) | 285.3 |  |  |  | 285.3 | 266.8 | 265.5 | 233.8 | 218.4 | top, guide |  |
| 6 | Feralheart Cap (226792) | 271.0 |  |  | 12.3 | 283.3 | 268.4 | 269.0 | 245.8 | 222.1 | top |  |
| 7 | Scarlet Executioner's Guise (284086) | 209.7 |  |  |  | 209.7 | 261.9 | 154.1 | 176.4 | 174.7 | top |  |
| 8 | Eye of Rend (12587) | 246.9 |  |  |  | 246.9 | 254.9 | 214.1 | 212.0 | 194.8 | top |  |
| 9 | Tattered Leather Hood (18698) | 216.5 |  |  |  | 216.5 | 242.4 | 164.8 | 171.1 | 161.2 | top, guide |  |
| 10 | Shadowcraft Cap (16707) | 219.0 |  |  | 17.0 | 236.0 | 221.9 | 222.0 | 194.0 | 178.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Bone Ring Helm (14539) | 223.5 |  |  |  | 223.5 | 208.2 | 204.3 | 170.3 | 154.7 | top, guide |  |
| 12 | Ghostshroud (11925) | 217.6 |  |  |  | 217.6 | 204.0 | 205.1 | 178.9 | 164.9 | top |  |
| 13 | Horns of Varrox (280076) | 204.5 |  |  |  | 204.5 | 193.7 | 193.1 | 164.6 | 156.3 | top |  |
| 14 | Supreme Crown of the Champion (15439, suffix 990575) | 197.1 |  |  |  | 197.1 | 185.1 | 183.1 | 149.3 | 137.7 | top |  |
| 14 | Supreme Crown of the Tiger (15439, suffix 723) | 190.6 |  |  |  | 190.6 | 181.6 | 187.5 | 162.7 | 151.8 | top |  |
| 15 | Adventurer's Bandana of the Beast (10261, suffix 990574) | 195.6 |  |  |  | 195.6 | 183.4 | 182.4 | 156.2 | 144.5 | top |  |
| 15 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 196.0 |  |  |  | 196.0 | 184.0 | 182.1 | 148.6 | 137.1 | top |  |
| 15 | Adventurer's Bandana of the Tiger (10261, suffix 720) | 183.3 |  |  |  | 183.3 | 174.7 | 180.3 | 155.9 | 145.3 | top |  |
| 16 | Mighty Helmet of the Beast (10150, suffix 990574) | 195.1 |  |  |  | 195.1 | 182.9 | 181.9 | 155.9 | 144.2 | top |  |
| 16 | Mighty Helmet of the Champion (10150, suffix 990575) | 195.4 |  |  |  | 195.4 | 183.4 | 181.5 | 148.3 | 136.8 | top |  |
| 16 | Mighty Helmet of the Tiger (10150, suffix 720) | 182.8 |  |  |  | 182.8 | 174.2 | 179.8 | 155.5 | 145.0 | top |  |
| 17 | Grand Crown of the Beast (15193, suffix 990574) | 195.1 |  |  |  | 195.1 | 182.9 | 181.9 | 155.9 | 144.2 | top |  |
| 17 | Grand Crown of the Champion (15193, suffix 990575) | 195.4 |  |  |  | 195.4 | 183.4 | 181.5 | 148.3 | 136.8 | top |  |
| 17 | Grand Crown of the Tiger (15193, suffix 720) | 182.8 |  |  |  | 182.8 | 174.2 | 179.8 | 155.5 | 145.0 | top |  |
| 18 | Nightshade Helmet of the Beast (10226, suffix 990574) | 193.9 |  |  |  | 193.9 | 181.8 | 180.8 | 155.2 | 143.6 | top |  |
| 18 | Nightshade Helmet of the Champion (10226, suffix 990575) | 194.3 |  |  |  | 194.3 | 182.4 | 180.5 | 147.6 | 136.2 | top |  |
| 18 | Nightshade Helmet of the Tiger (10226, suffix 720) | 181.7 |  |  |  | 181.7 | 173.1 | 178.7 | 154.8 | 144.4 | top |  |
| 19 | Blue Suede Hat (252482) | 194.1 |  |  |  | 194.1 | 183.9 | 187.7 | 163.2 | 152.2 | top |  |
| 20 | Shapeshifter's Helm (270117) | 193.3 |  |  |  | 193.3 | 180.6 | 182.1 | 149.3 | 130.0 | top |  |
| 21 | Felhide Cap (18325) | 191.2 |  |  |  | 191.2 | 177.4 | 178.1 | 154.2 | 139.9 | top |  |
| 22 | Peerless Headband of the Champion (15430, suffix 990543) | 190.1 |  |  |  | 190.1 | 178.5 | 176.8 | 144.4 | 133.2 | top |  |
| 23 | Ragefury Eyepatch (11735) | 188.6 |  |  |  | 188.6 | 180.5 | 175.6 | 163.3 | 143.0 | top |  |
| 24 | Feralheart Cowl (226773) | 169.4 |  |  | 12.3 | 181.7 | 173.1 | 168.1 | 145.0 | 125.4 | set partner |  |
| 25 | Feralheart Headdress (226786) | 168.9 |  |  | 12.3 | 181.2 | 172.5 | 167.1 | 143.9 | 124.4 | set partner |  |
| 41 | Wildheart Cowl (16720) | 130.6 |  |  | 18.4 | 149.0 | 142.6 | 140.7 | 113.0 | 100.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Dreadmist Mask (16698) | 90.2 |  |  | 3.7 | 93.9 | 87.7 | 84.9 | 69.7 | 58.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Devout Crown (16693) | 82.5 |  |  | 3.7 | 86.2 | 80.7 | 78.1 | 63.2 | 52.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Magister's Crown (16686) | 74.7 |  |  | 3.7 | 78.4 | 73.8 | 71.8 | 57.1 | 45.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Twilight Cultist Cowl (20408) | 35.3 |  |  |  | 35.3 | 34.3 | 33.5 | 21.8 | 19.3 | unvalued: set not in the sim |  |
| 117 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (29 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Horn of Ve'han (275736) | 101.1 |  |  |  | 101.1 | 145.9 | 49.2 | 84.9 | 83.7 | top, guide |  |
| 2 | Beads of Ogre Might (22150) | 93.4 |  |  |  | 93.4 | 128.1 | 55.2 | 87.1 | 88.5 | top, guide |  |
| 3 | Amulet of the Darkmoon (19491) | 119.1 |  |  |  | 119.1 | 110.1 | 114.2 | 113.3 | 105.9 | top, current |  |
| 4 | Star of Mystaria (12103) | 69.7 |  |  |  | 69.7 | 117.3 | 20.3 | 62.0 | 62.4 | top |  |
| 5 | Everstaring Abomination Eye (284097) | 76.8 |  |  |  | 76.8 | 110.9 | 34.9 | 66.5 | 66.8 | top |  |
| 6 | Pendant of Celerity (22340) | 66.7 |  |  |  | 66.7 | 102.6 | 31.0 | 63.8 | 63.2 | top |  |
| 7 | Nacreous Shell Necklace (22403) | 60.9 |  |  |  | 60.9 | 96.8 | 22.1 | 54.0 | 53.4 | top |  |
| 8 | Sentimental Locket (276740) | 58.9 |  |  |  | 58.9 | 96.3 | 23.9 | 56.5 | 59.0 | top |  |
| 9 | Artifact Seeker's Pendant (277202) | 95.4 |  |  |  | 95.4 | 87.9 | 88.8 | 87.4 | 82.8 | top |  |
| 10 | Conqueror's Medallion (12059) | 80.2 |  |  |  | 80.2 | 74.3 | 75.3 | 74.1 | 70.9 | top |  |
| 11 | Mark of Captivity (287024) | 78.2 |  |  |  | 78.2 | 72.0 | 72.2 | 65.1 | 60.8 | top |  |
| 12 | Verek's Collar (11755) | 76.9 |  |  |  | 76.9 | 66.7 | 73.2 | 68.5 | 61.7 | top |  |
| 13 | Woven Ivy Necklace (19159) | 76.6 |  |  |  | 76.6 | 70.5 | 71.8 | 70.8 | 66.5 | top |  |
| 14 | Evil Eye Pendant (18381) | 76.2 |  |  |  | 76.2 | 70.0 | 74.4 | 66.3 | 57.9 | top, guide |  |
| 15 | Scout's Medallion (19534) | 75.6 |  |  |  | 75.6 | 68.8 | 70.2 | 69.5 | 63.2 | top |  |
| 16 | Abyssal War Beads (20695) | 75.4 |  |  |  | 75.4 | 69.4 | 68.6 | 66.9 | 64.7 | top |  |
| 17 | Mark of Fordring (15411) | 70.4 |  |  |  | 70.4 | 67.9 | 68.8 | 75.2 | 68.6 | top |  |
| 18 | Will of the Martyr (17044) | 74.6 |  |  |  | 74.6 | 69.7 | 70.5 | 69.2 | 67.9 | top |  |
| 19 | Talisman of Evasion (13177) | 73.8 |  |  |  | 73.8 | 63.6 | 72.4 | 65.0 | 55.1 | top, guide |  |
| 20 | Prismatic Pendant of the Beast (12048, suffix 990309) | 73.6 |  |  |  | 73.6 | 67.5 | 67.8 | 66.6 | 62.6 | top |  |
| 21 | Frostwolf Legionnaire's Pendant (19095) | 72.4 |  |  |  | 72.4 | 66.6 | 65.6 | 64.0 | 61.7 | top |  |
| 22 | Imperial Jewel (11933) | 71.3 |  |  |  | 71.3 | 66.9 | 68.3 | 67.2 | 66.2 | top |  |
| 23 | Vermilion Necklace of the Beast (12027, suffix 990420) | 67.5 |  |  |  | 67.5 | 62.0 | 62.3 | 61.2 | 57.6 | top |  |
| 24 | Granite Necklace of the Beast (12036, suffix 990420) | 67.5 |  |  |  | 67.5 | 62.0 | 62.3 | 61.2 | 57.6 | top |  |
| 24 | Granite Necklace of the Tiger (12036, suffix 696) | 61.4 |  |  |  | 61.4 | 57.8 | 61.7 | 61.6 | 58.6 | top |  |
| 25 | Jungle Necklace of the Beast (12046, suffix 990420) | 67.5 |  |  |  | 67.5 | 62.0 | 62.3 | 61.2 | 57.6 | top |  |
| 26 | Medallion of Grand Marshal Morris (13091) | 66.4 |  |  |  | 66.4 | 60.5 | 61.0 | 48.6 | 42.1 | top, guide |  |
| 27 | Emberfury Talisman (12929) | 65.6 |  |  |  | 65.6 | 60.5 | 58.1 | 65.5 | 57.5 | top |  |
| 62 | Lei of Lilies (1315) | 30.6 |  |  |  | 30.6 | 27.4 | 25.7 | 24.7 | 23.1 | unvalued: unmodelled use |  |

## shoulder (33 of 1094 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defiler's Leather Shoulders (20194) | 250.6 |  |  | 15.6 | 266.2 | 250.4 | 251.2 | 217.9 | 201.7 | top, guide | yes |
| 2 | Truestrike Shoulders (12927) | 193.4 |  |  |  | 193.4 | 244.2 | 132.4 | 156.2 | 153.2 | top, guide |  |
| 3 | Defiler's Lizardhide Shoulders (20175) | 233.3 |  |  | 8.4 | 241.7 | 227.3 | 227.0 | 193.4 | 176.2 | top |  |
| 4 | Feralheart Pauldrons (226798) | 223.9 |  |  | 12.3 | 236.2 | 222.1 | 221.8 | 186.8 | 172.5 | top, guide |  |
| 5 | Darkspear Pauldrons (272105) | 232.9 |  |  |  | 232.9 | 219.3 | 219.7 | 198.1 | 175.0 | top, guide |  |
| 6 | Golden Mantle of the Dawn (19058) | 207.7 |  |  |  | 207.7 | 195.0 | 194.7 | 168.6 | 157.0 | top |  |
| 7 | Death's Clutch (14503) | 188.2 |  |  |  | 188.2 | 202.2 | 158.8 | 152.8 | 141.9 | top |  |
| 8 | Feralheart Epaulets (226790) | 188.3 |  |  | 12.3 | 200.6 | 190.7 | 190.6 | 167.3 | 151.0 | top |  |
| 9 | Feralheart Spaulders (226778) | 151.9 |  |  | 12.3 | 164.2 | 196.5 | 119.8 | 125.8 | 118.1 | top |  |
| 10 | Wyrmhide Spaulders (12082) | 136.1 |  |  |  | 136.1 | 191.1 | 80.1 | 108.1 | 107.2 | top |  |
| 11 | Shadowcraft Spaulders (16708) | 171.9 |  |  | 17.0 | 188.9 | 186.4 | 173.2 | 155.5 | 142.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Flamescarred Shoulders (18374) | 185.0 |  |  |  | 185.0 | 173.3 | 174.9 | 151.6 | 141.0 | top |  |
| 13 | Dark Warder's Pauldrons (22241) | 175.3 |  |  |  | 175.3 | 165.7 | 168.7 | 145.2 | 134.1 | top |  |
| 14 | Wyrmtongue Shoulders (13358) | 173.4 |  |  |  | 173.4 | 162.7 | 164.1 | 138.9 | 124.8 | top |  |
| 15 | Stormshroud Shoulders (15058) | 162.9 |  |  | 6.8 | 169.7 | 156.8 | 157.9 | 139.6 | 121.7 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 16 | Adventurer's Shoulders of the Beast (10263, suffix 990353) | 162.3 |  |  |  | 162.3 | 152.7 | 151.8 | 128.0 | 118.0 | top |  |
| 16 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 153.2 |  |  |  | 153.2 | 146.2 | 150.3 | 127.8 | 118.8 | top |  |
| 17 | Supreme Shoulders of the Beast (15441, suffix 990353) | 162.3 |  |  |  | 162.3 | 152.7 | 151.8 | 128.0 | 118.0 | top |  |
| 17 | Supreme Shoulders of the Tiger (15441, suffix 708) | 153.2 |  |  |  | 153.2 | 146.2 | 150.3 | 127.8 | 118.8 | top |  |
| 18 | Defias Enforcer's Shoulderpads (276741) | 161.5 |  |  |  | 161.5 | 153.4 | 151.6 | 132.0 | 122.1 | top, unvalued: set not in the sim |  |
| 19 | Spaulders of the Unseen (13116) | 159.7 |  |  |  | 159.7 | 150.2 | 152.1 | 127.6 | 113.4 | top |  |
| 20 | Atal'ai Spaulders of the Bear (10783, suffix 1215) | 157.2 |  |  |  | 157.2 | 148.2 | 146.5 | 120.9 | 113.0 | top, guide |  |
| 21 | Mighty Spaulders of the Beast (10153, suffix 990373) | 155.6 |  |  |  | 155.6 | 146.3 | 145.1 | 121.5 | 111.9 | top |  |
| 21 | Mighty Spaulders of the Champion (10153, suffix 990374) | 156.0 |  |  |  | 156.0 | 146.9 | 145.0 | 116.5 | 107.3 | top |  |
| 21 | Mighty Spaulders of the Tiger (10153, suffix 705) | 146.5 |  |  |  | 146.5 | 139.9 | 143.6 | 121.3 | 112.6 | top |  |
| 22 | Nightshade Spaulders of the Beast (10228, suffix 990373) | 153.4 |  |  |  | 153.4 | 144.2 | 143.0 | 120.1 | 110.6 | top |  |
| 23 | Grand Shoulders of the Tiger (15693, suffix 705) | 143.7 |  |  |  | 143.7 | 137.1 | 140.9 | 119.5 | 111.1 | top |  |
| 41 | Feralheart Mantle (226785) | 115.2 |  |  | 12.3 | 127.6 | 121.4 | 118.0 | 91.3 | 80.7 | set partner |  |
| 45 | Wildheart Spaulders (16718) | 101.3 |  |  | 18.4 | 119.6 | 114.6 | 111.9 | 87.0 | 76.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Dreadmist Mantle (16701) | 82.2 |  |  | 3.7 | 86.0 | 80.3 | 77.6 | 64.0 | 55.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Magister's Mantle (16689) | 57.3 |  |  | 3.7 | 61.1 | 57.9 | 56.6 | 43.6 | 34.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Devout Mantle (16695) | 50.1 |  |  | 3.7 | 53.8 | 51.4 | 50.3 | 37.6 | 29.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Twilight Cultist Mantle (20406) | 32.5 |  |  |  | 32.5 | 31.6 | 30.9 | 20.1 | 17.7 | unvalued: set not in the sim |  |

## back (28 of 1459 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 128.1 |  |  |  | 128.1 | 161.5 | 88.3 | 111.4 | 110.9 | top, current |  |
| 2 | Stalwart Cloak (272415) | 118.7 |  |  |  | 118.7 | 150.3 | 73.0 | 92.9 | 89.7 | top, guide |  |
| 3 | Deathguard's Cloak (20068) | 126.4 |  |  |  | 126.4 | 119.0 | 120.5 | 109.8 | 104.7 | top |  |
| 4 | Shifting Cloak (18511) | 125.2 |  |  |  | 125.2 | 111.8 | 119.5 | 109.6 | 96.9 | top |  |
| 5 | Stoneskin Gargoyle Cape (13397) | 121.8 |  |  |  | 121.8 | 112.9 | 112.6 | 101.2 | 93.9 | top, guide |  |
| 6 | Predator's Shroud (287044) | 110.1 |  |  |  | 110.1 | 102.2 | 102.1 | 92.7 | 86.1 | top |  |
| 7 | Fel Cape (279269) | 109.7 |  |  |  | 109.7 | 102.8 | 98.1 | 94.0 | 82.6 | top |  |
| 8 | Cloak of Flames (3475) | 72.1 |  |  |  | 72.1 | 108.0 | 33.9 | 58.9 | 59.2 | top |  |
| 9 | Phantasmal Cloak (18689) | 107.7 |  |  |  | 107.7 | 100.7 | 100.0 | 87.9 | 83.2 | top |  |
| 10 | Pale Moon Cloak (18734) | 101.0 |  |  |  | 101.0 | 106.9 | 83.8 | 84.1 | 81.3 | top |  |
| 11 | Horseman's Unyielding Shroud (284100) | 104.1 |  |  |  | 104.1 | 97.7 | 97.2 | 87.5 | 83.9 | top, unvalued: set not in the sim |  |
| 12 | Arcanoweave Cloak (272411) | 66.7 |  |  |  | 66.7 | 104.0 | 30.2 | 54.1 | 52.7 | top |  |
| 13 | Shroud of Domination (22337) | 103.4 |  |  |  | 103.4 | 98.0 | 99.3 | 89.8 | 86.9 | top |  |
| 14 | Redoubt Cloak (18495) | 102.8 |  |  |  | 102.8 | 94.7 | 92.8 | 74.7 | 66.8 | top, guide |  |
| 15 | Chromatic Cloak (18509) | 102.5 |  |  |  | 102.5 | 94.9 | 91.7 | 91.1 | 80.6 | top |  |
| 16 | Cloak of the Tidemistress (276737) | 88.9 |  |  |  | 88.9 | 102.2 | 62.2 | 68.2 | 64.8 | top |  |
| 17 | Shadow Prowler's Cloak (22269) | 100.7 |  |  |  | 100.7 | 93.3 | 94.5 | 85.5 | 77.3 | top |  |
| 18 | Cape of the Black Baron (13340) | 99.2 |  |  |  | 99.2 | 93.7 | 98.1 | 89.7 | 83.3 | top |  |
| 19 | The Emperor's New Cape (11930) | 97.2 |  |  |  | 97.2 | 89.6 | 87.9 | 78.5 | 71.7 | top |  |
| 20 | Armswake Cloak (13203) | 93.6 |  |  |  | 93.6 | 87.2 | 85.5 | 75.9 | 71.9 | top |  |
| 21 | Frostwolf Legionnaire's Cloak (19083) | 93.0 |  |  |  | 93.0 | 87.4 | 87.1 | 77.8 | 74.4 | top |  |
| 22 | Bloodmoon Cloak (12967) | 91.0 |  |  |  | 91.0 | 83.8 | 80.8 | 67.3 | 61.1 | top |  |
| 23 | Master's Cloak of the Tiger (10249, suffix 696) | 83.2 |  |  |  | 83.2 | 79.0 | 82.5 | 75.1 | 70.6 | top |  |
| 24 | Adventurer's Cape of the Beast (10258, suffix 990420) | 89.4 |  |  |  | 89.4 | 83.2 | 83.0 | 74.7 | 69.6 | top |  |
| 24 | Adventurer's Cape of the Tiger (10258, suffix 696) | 83.2 |  |  |  | 83.2 | 79.0 | 82.5 | 75.1 | 70.6 | top |  |
| 27 | Shadewood Cloak (18328) | 89.1 |  |  |  | 89.1 | 84.3 | 84.9 | 76.1 | 73.2 | top |  |
| 28 | Tattered Hakkari Cape (20219) | 89.0 |  |  |  | 89.0 | 83.8 | 83.6 | 74.6 | 71.4 | top |  |
| 60 | Cloak of Warding (18413) | 74.6 |  |  |  | 74.6 | 68.9 | 68.0 | 47.7 | 40.0 | guide |  |

## chest (40 of 1819 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Armor (226804) | 327.3 |  |  | 12.3 | 339.7 | 318.3 | 317.0 | 269.2 | 248.7 | top, guide |  |
| 2 | Dawn Armor (252483) | 284.6 |  |  |  | 284.6 | 310.0 | 240.4 | 245.5 | 222.1 | top, current |  |
| 3 | Breastplate of Bloodthirst (12757) | 296.9 |  |  |  | 296.9 | 277.7 | 277.8 | 253.2 | 224.8 | top |  |
| 4 | Feralheart Tunic (226795) | 284.2 |  |  | 12.3 | 296.5 | 281.5 | 281.2 | 251.5 | 227.2 | top |  |
| 5 | Timbermaw Tunic (252484) | 295.0 |  |  |  | 295.0 | 282.6 | 289.0 | 260.3 | 240.8 | top, guide |  |
| 6 | Shadowcraft Tunic (16721) | 245.6 |  |  | 17.0 | 262.6 | 280.1 | 222.1 | 214.6 | 199.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Songbird Blouse (13378) | 265.6 |  |  |  | 265.6 | 249.2 | 249.4 | 208.1 | 191.2 | top, guide |  |
| 8 | Cadaverous Armor (14637) | 226.2 |  |  | 22.7 | 248.9 | 236.5 | 241.0 | 207.1 | 196.9 | top |  |
| 9 | Tombstone Breastplate (13944) | 237.2 |  |  |  | 237.2 | 227.0 | 222.4 | 202.0 | 179.7 | top |  |
| 10 | Defias Enforcer's Chest (287020) | 231.1 |  |  |  | 231.1 | 218.1 | 221.5 | 191.4 | 176.7 | top, unvalued: set not in the sim |  |
| 11 | Mixologist's Tunic (12793) | 230.5 |  |  |  | 230.5 | 217.7 | 218.1 | 186.7 | 174.6 | top |  |
| 12 | Nightbrace Tunic (12603) | 228.3 |  |  |  | 228.3 | 215.9 | 218.1 | 186.8 | 176.6 | top |  |
| 13 | Robes of Dark Summons (280057) | 161.3 |  |  |  | 161.3 | 224.1 | 88.4 | 130.2 | 129.1 | top |  |
| 14 | Adventurer's Tunic of the Beast (10264, suffix 990594) | 221.3 |  |  |  | 221.3 | 208.0 | 206.6 | 173.8 | 160.2 | top |  |
| 14 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 221.8 |  |  |  | 221.8 | 208.8 | 206.5 | 166.4 | 153.3 | top |  |
| 14 | Adventurer's Tunic of the Tiger (10264, suffix 723) | 209.1 |  |  |  | 209.1 | 199.6 | 205.1 | 174.1 | 161.8 | top |  |
| 15 | Supreme Breastplate of the Beast (15442, suffix 990594) | 221.3 |  |  |  | 221.3 | 208.0 | 206.6 | 173.8 | 160.2 | top |  |
| 15 | Supreme Breastplate of the Champion (15442, suffix 990595) | 221.8 |  |  |  | 221.8 | 208.8 | 206.5 | 166.4 | 153.3 | top |  |
| 15 | Supreme Breastplate of the Tiger (15442, suffix 723) | 209.1 |  |  |  | 209.1 | 199.6 | 205.1 | 174.1 | 161.8 | top |  |
| 16 | Mighty Tunic of the Champion (10151, suffix 990575) | 214.5 |  |  |  | 214.5 | 202.0 | 199.6 | 160.0 | 147.2 | top |  |
| 16 | Mighty Tunic of the Tiger (10151, suffix 723) | 208.0 |  |  |  | 208.0 | 198.5 | 204.0 | 173.5 | 161.2 | top |  |
| 17 | Nightshade Tunic of the Champion (10220, suffix 990575) | 212.8 |  |  |  | 212.8 | 200.3 | 198.0 | 159.0 | 146.3 | top |  |
| 17 | Nightshade Tunic of the Tiger (10220, suffix 723) | 206.3 |  |  |  | 206.3 | 196.8 | 202.4 | 172.4 | 160.3 | top |  |
| 18 | Grand Breastplate of the Beast (15195, suffix 990574) | 211.3 |  |  |  | 211.3 | 198.7 | 197.3 | 165.9 | 153.0 | top |  |
| 18 | Grand Breastplate of the Champion (15195, suffix 990575) | 211.7 |  |  |  | 211.7 | 199.2 | 197.0 | 158.3 | 145.7 | top |  |
| 18 | Grand Breastplate of the Tiger (15195, suffix 720) | 199.0 |  |  |  | 199.0 | 190.0 | 195.2 | 165.6 | 153.8 | top |  |
| 19 | Peerless Armor of the Beast (15433, suffix 990574) | 210.2 |  |  |  | 210.2 | 197.6 | 196.2 | 165.2 | 152.4 | top |  |
| 19 | Peerless Armor of the Champion (15433, suffix 990575) | 210.6 |  |  |  | 210.6 | 198.1 | 195.9 | 157.6 | 145.1 | top |  |
| 19 | Peerless Armor of the Tiger (15433, suffix 720) | 197.9 |  |  |  | 197.9 | 188.9 | 194.1 | 164.9 | 153.2 | top |  |
| 20 | Ghansurok Hide Tunic (275708) | 207.9 |  |  |  | 207.9 | 195.4 | 196.9 | 164.4 | 147.3 | top |  |
| 21 | Wanderer's Armor of the Champion (10105, suffix 990543) | 206.4 |  |  |  | 206.4 | 194.3 | 192.2 | 154.4 | 142.1 | top |  |
| 21 | Wanderer's Armor of the Tiger (10105, suffix 717) | 190.6 |  |  |  | 190.6 | 182.0 | 186.9 | 158.0 | 146.8 | top |  |
| 27 | Feralheart Embrace (226783) | 178.9 |  |  | 12.3 | 191.2 | 180.4 | 174.8 | 133.4 | 116.8 | set partner |  |
| 31 | Stormshroud Armor (15056) | 179.2 |  |  | 6.8 | 185.9 | 175.2 | 176.6 | 159.3 | 135.0 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 38 | Feralheart Vest (226776) | 163.2 |  |  | 12.3 | 175.5 | 168.6 | 162.5 | 130.4 | 116.6 | set partner |  |
| 45 | Wildheart Vest (16706) | 140.3 |  |  | 18.4 | 158.7 | 151.6 | 147.6 | 113.2 | 99.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Robe (16700) | 112.6 |  |  | 3.7 | 116.3 | 109.4 | 104.2 | 87.7 | 76.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Devout Robe (16690) | 92.5 |  |  | 3.7 | 96.3 | 90.5 | 87.7 | 69.4 | 57.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Magister's Robes (16688) | 81.7 |  |  | 3.7 | 85.4 | 80.8 | 78.8 | 60.8 | 49.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Twilight Cultist Robe (20407) | 43.1 |  |  |  | 43.1 | 41.9 | 41.0 | 26.6 | 23.5 | unvalued: set not in the sim |  |

## wrist (30 of 943 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmist Armguards (12966) | 135.8 |  |  |  | 135.8 | 168.1 | 92.1 | 109.1 | 106.5 | top, current |  |
| 2 | Forest Stalker's Bracers (19587) | 164.2 |  |  |  | 164.2 | 154.4 | 158.0 | 141.2 | 130.7 | top |  |
| 3 | Feralheart Wristguards (226796) | 147.1 |  |  | 12.3 | 159.4 | 149.8 | 149.1 | 129.2 | 120.4 | top, guide |  |
| 4 | Forest Stalker's Bracers (19589) | 142.7 |  |  |  | 142.7 | 134.1 | 137.2 | 122.6 | 113.3 | top |  |
| 5 | Feralheart Bands (226788) | 127.9 |  |  | 12.3 | 140.2 | 132.9 | 134.0 | 118.1 | 109.0 | top |  |
| 6 | Bracers of the Eclipse (18375) | 135.2 |  |  |  | 135.2 | 127.3 | 129.0 | 113.9 | 106.4 | top |  |
| 7 | Yeti Hide Bracers (19113) | 132.2 |  |  |  | 132.2 | 123.7 | 123.4 | 107.6 | 99.9 | top |  |
| 8 | Wristguards of Renown (22204) | 130.5 |  |  |  | 130.5 | 122.6 | 123.8 | 108.9 | 101.4 | top |  |
| 9 | Shadowcraft Bracers (16710) | 106.1 |  |  | 17.0 | 123.1 | 116.2 | 117.2 | 103.5 | 94.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Magistrate's Cuffs (18726) | 118.5 |  |  |  | 118.5 | 110.0 | 107.7 | 84.4 | 75.3 | top |  |
| 11 | Malefic Bracers (18700) | 116.5 |  |  |  | 116.5 | 108.1 | 106.0 | 88.8 | 80.4 | top, guide |  |
| 12 | Cinderhide Armsplints of the Bear (11764, suffix 1206) | 112.4 |  |  |  | 112.4 | 104.6 | 104.3 | 92.0 | 87.6 | top |  |
| 13 | Deepfury Bracers (13120) | 108.4 |  |  |  | 108.4 | 101.9 | 104.3 | 91.1 | 83.1 | top |  |
| 14 | Tattered Explorer's Cuffs (287039) | 107.8 |  |  |  | 107.8 | 101.5 | 99.9 | 84.7 | 79.8 | top |  |
| 15 | Wild Wristguards (275739) | 107.6 |  |  |  | 107.6 | 102.4 | 103.0 | 88.0 | 84.0 | top |  |
| 16 | Adventurer's Bracers of the Beast (10256, suffix 990420) | 105.6 |  |  |  | 105.6 | 99.0 | 98.5 | 84.7 | 78.4 | top |  |
| 16 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 99.5 |  |  |  | 99.5 | 94.8 | 97.9 | 85.1 | 79.4 | top |  |
| 17 | Mighty Armsplints of the Beast (10147, suffix 990420) | 105.1 |  |  |  | 105.1 | 98.5 | 97.9 | 84.4 | 78.1 | top |  |
| 17 | Mighty Armsplints of the Tiger (10147, suffix 696) | 98.9 |  |  |  | 98.9 | 94.2 | 97.4 | 84.8 | 79.1 | top |  |
| 18 | Supreme Bracers of the Beast (15436, suffix 990420) | 105.1 |  |  |  | 105.1 | 98.5 | 97.9 | 84.4 | 78.1 | top |  |
| 18 | Supreme Bracers of the Tiger (15436, suffix 696) | 98.9 |  |  |  | 98.9 | 94.2 | 97.4 | 84.8 | 79.1 | top |  |
| 19 | Blue Suede Bracers (252559) | 102.8 |  |  |  | 102.8 | 97.6 | 98.6 | 85.3 | 80.9 | top |  |
| 20 | Warpwood Bracers (270124) | 101.2 |  |  |  | 101.2 | 96.4 | 99.5 | 86.2 | 80.3 | top |  |
| 21 | Nightshade Armguards of the Champion (10223, suffix 990240) | 100.1 |  |  |  | 100.1 | 94.1 | 93.2 | 76.2 | 70.5 | top |  |
| 35 | Feralheart Wraps (226775) | 71.1 |  |  | 12.3 | 83.5 | 79.5 | 77.5 | 61.8 | 54.6 | set partner |  |
| 36 | Feralheart Bindings (226782) | 70.6 |  |  | 12.3 | 82.9 | 79.0 | 76.9 | 61.2 | 54.5 | set partner |  |
| 43 | Wildheart Bracers (16714) | 57.0 |  |  | 18.4 | 75.4 | 73.5 | 73.9 | 60.2 | 53.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Dreadmist Bracers (16703) | 52.0 |  |  | 3.7 | 55.8 | 51.9 | 50.0 | 42.3 | 36.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Devout Bracers (16697) | 42.3 |  |  | 3.7 | 46.1 | 43.2 | 41.8 | 34.4 | 30.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Magister's Bindings (16683) | 38.8 |  |  | 3.7 | 42.5 | 40.6 | 38.8 | 33.0 | 27.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (32 of 1150 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Raider Gloves (272099) | 230.4 |  |  |  | 230.4 | 215.9 | 219.5 | 195.2 | 179.6 | top | yes |
| 2 | Feralheart Grips (226802) | 216.6 |  |  | 12.3 | 228.9 | 210.7 | 217.7 | 187.3 | 170.6 | top, guide |  |
| 3 | Raider Gloves (272100) | 197.7 |  |  |  | 197.7 | 185.4 | 188.7 | 167.5 | 154.2 | top, guide |  |
| 4 | Timbermaw Brawlers (19049) | 195.7 |  |  |  | 195.7 | 185.1 | 189.2 | 168.0 | 158.2 | top |  |
| 5 | Devilsaur Gauntlets (15063) | 158.7 |  |  | 36.9 | 195.6 | 188.4 | 186.7 | 173.1 | 160.9 | top |  |
| 6 | Quickdraw Gloves (18377) | 181.2 |  |  |  | 181.2 | 167.8 | 172.1 | 142.2 | 125.7 | top |  |
| 7 | Cadaverous Gloves (14640) | 156.7 |  |  | 22.7 | 179.5 | 171.8 | 172.6 | 150.2 | 144.2 | top |  |
| 8 | Feralheart Fists (226793) | 165.4 |  |  | 12.3 | 177.7 | 168.4 | 170.2 | 148.9 | 136.9 | top |  |
| 9 | Shadowcraft Gloves (16712) | 159.6 |  |  | 17.0 | 176.6 | 167.3 | 168.9 | 148.4 | 138.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Panic Hands (260211) | 175.9 |  |  |  | 175.9 | 165.4 | 167.1 | 147.1 | 137.1 | top |  |
| 11 | Stormshroud Gloves (21278) | 130.4 |  |  | 6.8 | 137.1 | 172.7 | 96.3 | 115.4 | 106.7 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 12 | Slaghide Gauntlets of the Bear (13258, suffix 1220) | 166.5 |  |  |  | 166.5 | 156.7 | 155.0 | 129.7 | 121.5 | top, guide |  |
| 12 | Slaghide Gauntlets of the Tiger (13258, suffix 710) | 165.2 |  |  |  | 165.2 | 156.5 | 160.2 | 136.4 | 126.1 | top |  |
| 13 | Gargoyle Slashers (13957) | 160.9 |  |  |  | 160.9 | 153.1 | 150.2 | 135.6 | 122.8 | top |  |
| 14 | Grimm's Packing Gloves (276395) | 127.6 |  |  |  | 127.6 | 158.7 | 80.8 | 102.0 | 99.1 | top |  |
| 15 | Plaguebat Fur Gloves (18744) | 157.6 |  |  |  | 157.6 | 146.9 | 146.6 | 121.6 | 109.0 | top |  |
| 16 | Skul's Fingerbone Claws (13395) | 151.7 |  |  |  | 151.7 | 144.4 | 145.1 | 123.9 | 117.1 | top |  |
| 17 | Adventurer's Gloves of the Beast (10260, suffix 990353) | 151.1 |  |  |  | 151.1 | 141.8 | 141.1 | 121.0 | 111.9 | top |  |
| 18 | Supreme Gloves of the Beast (15438, suffix 990353) | 151.1 |  |  |  | 151.1 | 141.8 | 141.1 | 121.0 | 111.9 | top |  |
| 19 | Gordok's Gloves (18368) | 150.0 |  |  |  | 150.0 | 142.0 | 139.6 | 125.6 | 107.7 | top |  |
| 20 | Compound Gloves (287018) | 111.9 |  |  |  | 111.9 | 144.5 | 67.8 | 90.3 | 88.5 | top |  |
| 21 | Mighty Gauntlets of the Champion (10149, suffix 990374) | 143.7 |  |  |  | 143.7 | 134.9 | 133.3 | 108.9 | 100.6 | top |  |
| 21 | Mighty Gauntlets of the Tiger (10149, suffix 707) | 137.3 |  |  |  | 137.3 | 130.9 | 135.1 | 116.8 | 109.1 | top |  |
| 22 | Dreadmist Wraps (16705) | 106.3 |  |  | 3.7 | 110.0 | 143.3 | 66.8 | 88.5 | 84.5 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Grand Gauntlets of the Beast (15192, suffix 990373) | 142.8 |  |  |  | 142.8 | 133.8 | 132.8 | 113.5 | 104.8 | top |  |
| 23 | Grand Gauntlets of the Champion (15192, suffix 990374) | 143.1 |  |  |  | 143.1 | 134.4 | 132.8 | 108.6 | 100.3 | top |  |
| 24 | Blight Leather Gloves (15708) | 141.3 |  |  |  | 141.3 | 133.2 | 134.9 | 116.6 | 107.6 | top |  |
| 40 | Feralheart Hands (226777) | 99.2 |  |  | 12.3 | 111.5 | 106.0 | 103.4 | 81.9 | 72.6 | set partner |  |
| 46 | Feralheart Gauntlets (226784) | 93.4 |  |  | 12.3 | 105.8 | 100.7 | 98.0 | 76.7 | 68.0 | set partner |  |
| 71 | Wildheart Gloves (16717) | 59.9 |  |  | 18.4 | 78.3 | 76.5 | 75.5 | 55.7 | 49.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Magister's Gloves (16684) | 55.9 |  |  | 3.7 | 59.6 | 56.1 | 54.4 | 43.7 | 36.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Devout Gloves (16692) | 55.2 |  |  | 3.7 | 58.9 | 55.5 | 53.7 | 43.0 | 37.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (32 of 956 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Waistguard (226797) | 205.5 |  |  | 12.3 | 217.8 | 204.4 | 205.2 | 176.1 | 162.7 | top, guide |  |
| 2 | Feralheart Girdle (226789) | 178.8 |  |  | 12.3 | 191.1 | 209.1 | 158.4 | 161.0 | 151.2 | top, guide |  |
| 3 | Shifter's Belt (272396) | 207.9 |  |  |  | 207.9 | 195.3 | 199.8 | 179.3 | 166.1 | top, current |  |
| 4 | Might of the Timbermaw (19044) | 187.8 |  |  |  | 187.8 | 177.5 | 181.7 | 163.2 | 154.0 | top |  |
| 5 | Defiler's Leather Girdle (20190) | 168.8 |  |  | 15.6 | 184.4 | 176.5 | 175.3 | 160.3 | 147.5 | top |  |
| 6 | Cadaverous Belt (14636) | 161.1 |  |  | 22.7 | 183.9 | 173.1 | 176.4 | 156.6 | 148.9 | top |  |
| 7 | Girdle of Beastial Fury (11686) | 176.6 |  |  |  | 176.6 | 167.0 | 169.4 | 144.3 | 136.2 | top |  |
| 8 | Shadowcraft Belt (16713) | 152.9 |  |  | 17.0 | 169.9 | 160.8 | 162.5 | 144.2 | 134.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Serpentine Sash (13118) | 164.8 |  |  |  | 164.8 | 154.4 | 155.5 | 137.0 | 126.8 | top |  |
| 10 | Frostwolf Leather Belt (19089) | 163.9 |  |  |  | 163.9 | 153.9 | 154.3 | 135.1 | 125.9 | top |  |
| 11 | Dinosaur Hide Belt (287040) | 161.8 |  |  |  | 161.8 | 149.8 | 147.3 | 124.0 | 111.6 | top, guide |  |
| 12 | Nagmara's Whipping Belt (11866) | 158.6 |  |  |  | 158.6 | 148.4 | 147.9 | 119.2 | 108.7 | top |  |
| 13 | Veilpiercer Girdle (280070) | 158.5 |  |  |  | 158.5 | 147.6 | 147.4 | 117.6 | 104.3 | top |  |
| 14 | Cloudrunner Girdle (13252) | 155.4 |  |  |  | 155.4 | 146.8 | 150.1 | 127.9 | 117.6 | top, guide |  |
| 15 | Frostbite Girdle (14502) | 155.3 |  |  |  | 155.3 | 145.1 | 145.0 | 125.4 | 114.4 | top |  |
| 16 | Vosh'gajin's Strand (13962) | 154.0 |  |  |  | 154.0 | 141.3 | 144.9 | 125.9 | 106.9 | top |  |
| 17 | Belt of the Trickster (22325) | 147.7 |  |  |  | 147.7 | 138.1 | 139.9 | 121.3 | 109.1 | top |  |
| 18 | Adventurer's Belt of the Champion (10259, suffix 990374) | 139.2 |  |  |  | 139.2 | 130.5 | 129.1 | 106.2 | 98.1 | top |  |
| 18 | Adventurer's Belt of the Tiger (10259, suffix 707) | 132.8 |  |  |  | 132.8 | 126.6 | 130.8 | 114.1 | 106.6 | top |  |
| 19 | Supreme Sash of the Champion (15434, suffix 990374) | 138.6 |  |  |  | 138.6 | 130.0 | 128.5 | 105.8 | 97.8 | top |  |
| 19 | Supreme Sash of the Tiger (15434, suffix 707) | 132.3 |  |  |  | 132.3 | 126.0 | 130.3 | 113.7 | 106.3 | top |  |
| 20 | Mugger's Belt (18505) | 133.5 |  | 4.4 |  | 138.0 | 130.6 | 125.5 | 112.5 | 99.4 | top |  |
| 21 | Hivethrasher's Girdle (275614) | 137.6 |  |  |  | 137.6 | 127.8 | 124.5 | 105.4 | 96.0 | guide |  |
| 22 | Defiler's Leather Girdle (20193) | 136.4 |  |  |  | 136.4 | 130.0 | 128.0 | 116.0 | 104.0 | top |  |
| 23 | Feralheart Sash (226772) | 123.6 |  |  | 12.3 | 135.9 | 129.9 | 126.0 | 112.5 | 96.6 | set partner |  |
| 30 | Clutch of Andros (13956) | 96.1 |  |  |  | 96.1 | 130.3 | 54.5 | 76.9 | 71.1 | top |  |
| 33 | Defiler's Lizardhide Girdle (20171) | 120.1 |  |  | 8.4 | 128.5 | 122.5 | 118.5 | 103.6 | 86.4 | set partner |  |
| 43 | Feralheart Cord (226780) | 96.1 |  |  | 12.3 | 108.4 | 102.9 | 99.9 | 79.5 | 70.3 | set partner |  |
| 54 | Wildheart Belt (16716) | 81.5 |  |  | 18.4 | 99.8 | 95.4 | 93.0 | 74.5 | 65.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Dreadmist Belt (16702) | 59.3 |  |  | 3.7 | 63.0 | 59.2 | 57.0 | 48.0 | 41.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Magister's Belt (16685) | 47.0 |  |  | 3.7 | 50.8 | 48.2 | 46.8 | 38.0 | 30.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Devout Belt (16696) | 39.9 |  |  | 3.7 | 43.7 | 41.5 | 40.6 | 31.3 | 23.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (37 of 1292 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Legguards (226799) | 302.8 |  |  | 12.3 | 315.1 | 295.2 | 294.4 | 250.7 | 231.9 | top, guide |  |
| 2 | Outrider's Leather Pants (22740) | 305.8 |  |  |  | 305.8 | 285.7 | 282.9 | 253.1 | 225.2 | top | yes |
| 3 | Outrider's Lizardhide Pants (22741) | 282.0 |  |  |  | 282.0 | 265.2 | 265.4 | 226.9 | 206.6 | top, guide |  |
| 4 | Plaguehound Leggings (18736) | 239.3 |  |  |  | 239.3 | 265.2 | 194.3 | 198.3 | 183.8 | top |  |
| 5 | Warbear Woolies (15065) | 258.5 |  |  |  | 258.5 | 244.7 | 249.9 | 221.8 | 209.0 | top, guide |  |
| 6 | Blademaster Leggings (12963) | 236.5 |  |  |  | 236.5 | 257.8 | 195.1 | 204.8 | 186.0 | top |  |
| 7 | Devilsaur Leggings (15062) | 219.5 |  |  | 36.9 | 256.3 | 246.5 | 245.2 | 222.7 | 208.4 | top |  |
| 8 | Cadaverous Leggings (14638) | 226.8 |  |  | 22.7 | 249.6 | 235.4 | 238.0 | 207.6 | 196.9 | top |  |
| 9 | Warstrife Leggings (11821) | 248.9 |  |  |  | 248.9 | 228.3 | 233.0 | 195.3 | 176.0 | top, guide |  |
| 10 | Feralheart Trousers (226791) | 222.8 |  |  | 12.3 | 235.1 | 222.7 | 223.1 | 191.2 | 176.2 | top |  |
| 11 | Shadowcraft Pants (16709) | 201.6 |  |  | 17.0 | 218.6 | 205.8 | 206.8 | 177.8 | 161.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Defias Enforcer's Legguards (276746) | 190.3 |  |  |  | 190.3 | 218.2 | 147.5 | 158.3 | 148.7 | top, unvalued: set not in the sim |  |
| 13 | Leggings of Freedom and Sorrow (270115) | 216.4 |  |  |  | 216.4 | 201.7 | 201.7 | 165.0 | 147.3 | top |  |
| 14 | Unbridled Leggings (18298) | 208.9 |  |  |  | 208.9 | 196.3 | 195.1 | 156.4 | 143.2 | top |  |
| 15 | Adventurer's Legguards of the Champion (10262, suffix 990575) | 202.7 |  |  |  | 202.7 | 190.5 | 188.4 | 152.8 | 140.8 | top |  |
| 15 | Adventurer's Legguards of the Tiger (10262, suffix 723) | 196.2 |  |  |  | 196.2 | 187.0 | 192.9 | 166.2 | 154.8 | top |  |
| 16 | Mighty Leggings of the Champion (10152, suffix 990575) | 201.6 |  |  |  | 201.6 | 189.4 | 187.4 | 152.1 | 140.2 | top |  |
| 16 | Mighty Leggings of the Tiger (10152, suffix 723) | 195.1 |  |  |  | 195.1 | 185.9 | 191.8 | 165.5 | 154.2 | top |  |
| 17 | Supreme Leggings of the Champion (15440, suffix 990575) | 201.6 |  |  |  | 201.6 | 189.4 | 187.4 | 152.1 | 140.2 | top |  |
| 17 | Supreme Leggings of the Tiger (15440, suffix 723) | 195.1 |  |  |  | 195.1 | 185.9 | 191.8 | 165.5 | 154.2 | top |  |
| 18 | Nightshade Leggings of the Beast (10227, suffix 990574) | 200.1 |  |  |  | 200.1 | 187.8 | 186.6 | 159.0 | 146.9 | top |  |
| 18 | Nightshade Leggings of the Champion (10227, suffix 990575) | 200.5 |  |  |  | 200.5 | 188.3 | 186.3 | 151.4 | 139.6 | top |  |
| 18 | Nightshade Leggings of the Tiger (10227, suffix 720) | 187.8 |  |  |  | 187.8 | 179.1 | 184.6 | 158.6 | 147.7 | top |  |
| 19 | Grand Legguards of the Beast (15194, suffix 990574) | 199.0 |  |  |  | 199.0 | 186.7 | 185.6 | 158.3 | 146.3 | top |  |
| 19 | Grand Legguards of the Champion (15194, suffix 990575) | 199.4 |  |  |  | 199.4 | 187.3 | 185.2 | 150.7 | 138.9 | top |  |
| 19 | Grand Legguards of the Tiger (15194, suffix 720) | 186.7 |  |  |  | 186.7 | 178.0 | 183.5 | 157.9 | 147.1 | top |  |
| 20 | Peerless Leggings of the Beast (15431, suffix 990542) | 191.1 |  |  |  | 191.1 | 179.3 | 178.2 | 151.6 | 139.9 | top |  |
| 20 | Peerless Leggings of the Champion (15431, suffix 990543) | 194.6 |  |  |  | 194.6 | 182.9 | 181.1 | 147.2 | 135.7 | top |  |
| 21 | Cured Staghide Leggings (276339) | 194.5 |  |  |  | 194.5 | 181.6 | 182.3 | 146.6 | 130.1 | top |  |
| 22 | Wildheart Kilt (16719) | 167.3 |  |  | 18.4 | 185.7 | 177.2 | 175.6 | 145.7 | 134.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Traveler's Leggings (8300) | 180.0 |  |  |  | 180.0 | 171.7 | 176.8 | 151.4 | 141.0 | top |  |
| 32 | Stormshroud Pants (15057) | 165.2 |  |  | 6.8 | 171.9 | 161.6 | 163.3 | 150.7 | 127.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 48 | Feralheart Pants (226787) | 138.7 |  |  | 12.3 | 151.0 | 143.5 | 139.4 | 107.8 | 95.1 | set partner |  |
| 52 | Feralheart Kilt (226779) | 136.0 |  |  | 12.3 | 148.3 | 141.3 | 137.9 | 106.4 | 94.0 | set partner |  |
| 54 | Magister's Leggings (16687) | 114.8 |  |  | 3.7 | 118.5 | 147.8 | 78.8 | 92.7 | 86.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Leggings (16699) | 91.9 |  |  | 3.7 | 95.7 | 89.5 | 86.4 | 70.5 | 61.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Devout Skirt (16694) | 81.8 |  |  | 3.7 | 85.6 | 80.4 | 77.7 | 62.1 | 53.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (29 of 1090 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drudge Boots (21532) | 240.7 |  |  |  | 240.7 | 226.2 | 226.8 | 196.2 | 181.2 | top, current |  |
| 2 | Feralheart Treads (226803) | 223.4 |  |  | 12.3 | 235.7 | 221.1 | 219.3 | 189.5 | 176.6 | top, guide |  |
| 3 | Defiler's Leather Boots (20186) | 185.9 |  |  | 15.6 | 201.5 | 189.6 | 188.8 | 162.6 | 150.4 | top |  |
| 4 | Boots of Ferocity (22472) | 197.8 |  |  |  | 197.8 | 185.9 | 187.4 | 156.9 | 144.2 | top, guide |  |
| 5 | Feralheart Walkers (226794) | 182.4 |  |  | 12.3 | 194.7 | 184.3 | 185.2 | 160.0 | 146.6 | top |  |
| 6 | Cadaverous Walkers (14641) | 169.2 |  |  | 22.7 | 191.9 | 181.5 | 178.4 | 152.8 | 144.3 | top, guide |  |
| 7 | Dawn Treaders (19052) | 189.5 |  |  |  | 189.5 | 177.5 | 177.6 | 154.6 | 142.9 | top |  |
| 8 | Shadowcraft Boots (16711) | 165.9 |  |  | 17.0 | 182.9 | 184.7 | 164.0 | 151.8 | 139.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Dunestalker's Boots (20715) | 183.7 |  |  |  | 183.7 | 172.9 | 175.4 | 151.9 | 139.7 | top |  |
| 10 | Defiler's Lizardhide Boots (20167) | 174.4 |  |  | 8.4 | 182.8 | 171.8 | 170.3 | 143.9 | 131.0 | top |  |
| 11 | Ash Covered Boots (18716) | 181.4 |  |  |  | 181.4 | 165.1 | 170.7 | 143.7 | 127.0 | top, guide |  |
| 12 | Coal Miner Boots (18043) | 172.1 |  |  |  | 172.1 | 160.6 | 159.1 | 131.8 | 121.9 | top |  |
| 13 | Potent Treads (279906) | 170.7 |  |  |  | 170.7 | 160.6 | 159.7 | 127.4 | 114.0 | top |  |
| 14 | Swiftwalker Boots (12553) | 167.5 |  |  |  | 167.5 | 157.5 | 160.1 | 138.0 | 125.7 | top |  |
| 15 | Pads of the Dread Wolf (13210) | 166.5 |  |  |  | 166.5 | 157.9 | 157.5 | 134.1 | 127.5 | top |  |
| 16 | Shadefiend Boots (11675) | 165.5 |  |  |  | 165.5 | 155.7 | 156.3 | 134.7 | 124.9 | top |  |
| 17 | Apprentice's Protective Treads (280078) | 165.0 |  |  |  | 165.0 | 155.7 | 153.3 | 138.1 | 121.5 | top |  |
| 18 | Mongoose Boots (18506) | 163.6 |  |  |  | 163.6 | 153.4 | 155.1 | 132.2 | 118.8 | top |  |
| 19 | Supreme Shoes of the Beast (15435, suffix 990353) | 156.7 |  |  |  | 156.7 | 147.2 | 146.5 | 124.5 | 115.0 | top |  |
| 19 | Supreme Shoes of the Tiger (15435, suffix 708) | 147.6 |  |  |  | 147.6 | 140.7 | 145.0 | 124.3 | 115.7 | top |  |
| 20 | Defiler's Leather Boots (20189) | 155.7 |  |  |  | 155.7 | 145.8 | 145.3 | 123.1 | 112.7 | top |  |
| 25 | Defias Enforcer's Prowlers (287021) | 148.9 |  |  |  | 148.9 | 140.6 | 139.0 | 117.6 | 111.0 | unvalued: set not in the sim |  |
| 46 | Feralheart Galoshes (226774) | 110.7 |  |  | 12.3 | 123.0 | 117.1 | 114.4 | 89.3 | 78.5 | set partner |  |
| 47 | Feralheart Sandals (226781) | 106.9 |  |  | 12.3 | 119.3 | 113.6 | 110.5 | 85.5 | 75.4 | set partner |  |
| 51 | Wildheart Boots (16715) | 96.4 |  |  | 18.4 | 114.7 | 109.6 | 106.7 | 84.1 | 75.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Dreadmist Sandals (16704) | 87.1 |  |  | 3.7 | 90.8 | 84.4 | 81.0 | 68.4 | 61.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Devout Sandals (16691) | 61.4 |  |  | 3.7 | 65.1 | 61.3 | 59.2 | 47.4 | 41.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Magister's Boots (16682) | 56.6 |  |  | 3.7 | 60.4 | 57.0 | 55.5 | 43.7 | 36.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Stormcloth Boots (10039) | 57.8 |  |  |  | 57.8 | 53.8 | 51.7 | 42.3 | 38.9 | unvalued: set not in the sim |  |

## finger (35 of 962 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 120.5 |  |  |  | 120.5 | 153.8 | 78.2 | 116.6 | 110.7 | top, current |  |
| 2 | Cutthroat's Signet (272408) | 103.3 |  |  |  | 103.3 | 135.7 | 63.5 | 95.7 | 92.4 | top, current |  |
| 3 | Blackstone Ring (17713) | 84.5 |  |  |  | 84.5 | 119.7 | 46.7 | 78.7 | 80.3 | top |  |
| 4 | Venomvessel Ring (280015) | 74.3 |  |  |  | 74.3 | 112.9 | 29.9 | 64.9 | 65.8 | top |  |
| 5 | Myrmidon's Signet (2246) | 107.9 |  |  |  | 107.9 | 99.5 | 100.0 | 98.3 | 93.5 | top |  |
| 6 | Tarnished Elven Ring (18500) | 66.7 |  |  |  | 66.7 | 102.6 | 31.0 | 63.8 | 63.2 | top |  |
| 7 | Rune Band of Wizardry (22339) | 61.4 |  |  |  | 61.4 | 97.2 | 22.6 | 54.6 | 55.9 | top |  |
| 8 | Ring of Awareness (272409) | 96.4 |  |  |  | 96.4 | 88.9 | 90.2 | 78.5 | 72.2 | top, guide |  |
| 9 | Legionnaire's Band (19510) | 95.3 |  |  |  | 95.3 | 88.6 | 91.8 | 90.9 | 86.4 | top |  |
| 10 | Band of the Steadfast Hero (22331) | 90.4 |  |  |  | 90.4 | 83.1 | 83.6 | 74.0 | 68.5 | top, guide |  |
| 11 | Ezra's Seal of Authenticity (276396) | 90.2 |  |  |  | 90.2 | 81.2 | 84.3 | 79.2 | 73.8 | top |  |
| 12 | Band of the Ogre King (18522) | 84.2 |  |  |  | 84.2 | 78.3 | 78.6 | 77.1 | 75.2 | top |  |
| 13 | Band of Flesh (13373) | 83.6 |  |  |  | 83.6 | 76.3 | 75.0 | 71.9 | 67.8 | top, guide |  |
| 14 | Signet of the Soulless Rider (284102) | 62.4 |  |  |  | 62.4 | 79.8 | 45.6 | 61.6 | 63.1 | top, unvalued: set not in the sim |  |
| 15 | Magma Forged Band (22255) | 79.5 |  |  |  | 79.5 | 73.5 | 76.1 | 75.4 | 70.7 | top |  |
| 16 | Ouroboros Ring (260216) | 78.3 |  |  |  | 78.3 | 71.4 | 69.8 | 64.7 | 60.8 | top, guide |  |
| 17 | Channeler's Ring (272406) | 39.6 |  |  |  | 39.6 | 77.7 | 4.4 | 36.8 | 35.8 | top |  |
| 18 | Painweaver Band (13098) | 77.7 |  |  |  | 77.7 | 73.1 | 71.2 | 77.0 | 68.8 | top |  |
| 19 | Drakeclaw Band of the Bear (10795, suffix 1205) | 77.2 |  |  |  | 77.2 | 71.6 | 72.6 | 66.8 | 63.4 | top |  |
| 19 | Drakeclaw Band of the Tiger (10795, suffix 695) | 76.4 |  |  |  | 76.4 | 71.5 | 75.9 | 71.1 | 66.3 | top |  |
| 20 | Queen Guard's Royal Seal (284282) | 77.0 |  |  |  | 77.0 | 71.8 | 74.5 | 73.8 | 70.5 | top |  |
| 21 | Legionnaire's Band (19511) | 76.9 |  |  |  | 76.9 | 71.6 | 74.3 | 73.6 | 70.0 | top |  |
| 22 | Ring of Demonic Guile (18314) | 37.3 |  |  |  | 37.3 | 75.5 | 1.9 | 34.4 | 34.4 | top |  |
| 23 | Insurgent's Band (272064) | 74.1 |  |  |  | 74.1 | 68.0 | 66.7 | 65.0 | 62.6 | top |  |
| 24 | Opal Ring of the Beast (11980, suffix 990309) | 73.6 |  |  |  | 73.6 | 67.5 | 67.8 | 66.6 | 62.6 | top |  |
| 24 | Opal Ring of the Tiger (11980, suffix 699) | 67.5 |  |  |  | 67.5 | 63.5 | 67.9 | 67.8 | 64.5 | top |  |
| 25 | Prismatic Band of the Beast (12017, suffix 990309) | 73.6 |  |  |  | 73.6 | 67.5 | 67.8 | 66.6 | 62.6 | top |  |
| 26 | Innervating Band (18701) | 72.5 |  |  |  | 72.5 | 66.1 | 67.6 | 67.0 | 60.9 | top |  |
| 27 | Naglering (11669) | 62.9 | 7.7 |  |  | 70.6 | 64.5 | 63.1 | 54.1 | 48.7 | guide |  |
| 28 | Hardened Stone Band (18674) | 69.5 |  |  |  | 69.5 | 64.4 | 65.1 | 60.5 | 57.6 | top |  |
| 33 | Band of Vigor (18302) | 67.5 |  |  |  | 67.5 | 62.6 | 64.4 | 63.6 | 60.4 | top |  |
| 36 | Thrall's Resolve (12544) | 64.7 |  |  |  | 64.7 | 59.0 | 57.8 | 51.5 | 47.7 | guide |  |
| 42 | Ring of Demonic Potency (18315) | 62.2 |  |  |  | 62.2 | 56.4 | 55.9 | 46.7 | 41.4 | guide |  |
| 57 | Ring of Protection (15855) | 52.0 |  |  |  | 52.0 | 46.4 | 43.7 | 37.4 | 33.1 | guide |  |
| 126 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (62 of 106 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 329.4 |  |  | 329.4 | 329.4 | 329.4 | 329.4 | 329.4 | top, current |  |
| 2 | Adaptive Combat Assistant (272437) | 125.7 | 44.0 |  |  | 169.7 | 186.4 | 164.2 | 157.3 | 152.2 | top, current |  |
| 3 | Everlook Delivery Bot (274760) | 0.0 | 171.4 |  |  | 171.4 | 171.4 | 171.4 | 171.4 | 171.4 | top |  |
| 4 | Everlook Pathcarver (274759) | 0.0 | 158.5 |  |  | 158.5 | 158.5 | 158.5 | 158.9 | 158.5 | top |  |
| 5 | Blackhand's Breadth (13965) | 32.5 | 121.3 |  |  | 153.7 | 152.7 | 151.3 | 158.1 | 151.3 | top |  |
| 6 | Heart of Wyrmthalak (22321) | 13.4 | 82.4 |  |  | 95.8 | 93.0 | 93.5 | 96.3 | 96.1 | top, guide |  |
| 7 | Smokey's Lighter (13171) | 0.0 | 93.4 |  |  | 93.4 | 93.4 | 93.4 | 93.4 | 93.4 | top |  |
| 8 | Darkmoon Card: Heroism (19287) | 0.0 | 86.4 |  |  | 86.4 | 86.4 | 86.4 | 86.4 | 86.4 | top |  |
| 9 | Smolderweb's Eye (13213) | 36.9 |  |  |  | 36.9 | 75.1 | 1.4 | 34.2 | 36.6 | top |  |
| 10 | Golden Banana (270226) | 0.0 | 74.1 |  |  | 74.1 | 74.1 | 74.1 | 74.1 | 74.1 | top |  |
| 11 | Darkmoon Card: Maelstrom (19289) | 0.0 | 74.1 |  |  | 74.1 | 74.1 | 74.1 | 74.1 | 74.1 | top, guide |  |
| 12 | Rune of the Guard Captain (19120) | 46.2 |  |  |  | 46.2 | 72.2 | 21.8 | 44.6 | 46.4 | top |  |
| 13 | Defender's Grip Stabilizer (272440) | 58.3 |  |  |  | 58.3 | 53.5 | 55.8 | 40.5 | 33.5 | top, guide |  |
| 14 | Flamebreak Talisman (280071) | 17.5 | 35.3 |  |  | 52.7 | 49.1 | 49.7 | 53.3 | 53.1 | top |  |
| 15 | Behemoth Bones (280065) | 49.6 |  |  |  | 49.6 | 47.7 | 50.6 | 50.2 | 50.5 | top |  |
| 16 | Frostwolf Insignia Rank 6 (17909) | 45.9 |  |  |  | 45.9 | 33.7 | 45.9 | 45.1 | 36.7 | top, guide: unmodelled use |  |
| 17 | Counterattack Lodestone (18537) | 43.8 |  |  |  | 43.8 | 42.0 | 44.7 | 44.3 | 44.5 | top |  |
| 18 | Hand of Justice (11815) | 17.5 | 23.9 |  |  | 41.4 | 40.7 | 41.8 | 41.6 | 41.7 | top, guide |  |
| 19 | Linken's Boomerang (11905) | 0.0 | 38.6 |  |  | 38.6 | 38.6 | 38.6 | 38.6 | 38.6 | top |  |
| 20 | Cannonball Runner (13382) | 18.4 |  |  |  | 18.4 | 37.6 | 0.7 | 17.1 | 18.3 | top, guide: unmodelled use |  |
| 21 | Scalding Flamehoof (280074) | 37.0 |  |  |  | 37.0 | 34.3 | 35.2 | 34.7 | 31.9 | top |  |
| 22 | Defiler's Talisman (20072) | 36.9 |  |  |  | 36.9 | 33.1 | 31.0 | 29.9 | 28.0 | top, guide: unmodelled use |  |
| 23 | The Lion Horn of Stormwind (14557) | 35.9 |  |  |  | 35.9 | 32.9 | 34.3 | 24.9 | 20.6 | top, guide |  |
| 24 | Lucky Shovelnose Tuft (280060) | 34.5 |  |  |  | 34.5 | 33.1 | 35.2 | 35.0 | 35.1 | top |  |
| 28 | Vigilance Charm (18370) | 31.5 |  |  |  | 31.5 | 30.3 | 32.2 | 31.9 | 32.1 | guide |  |
| 29 | Defiler's Talisman (21115) | 30.8 |  |  |  | 30.8 | 27.6 | 25.9 | 24.9 | 23.3 | unvalued: unmodelled use |  |
| 35 | Mark of the Chosen (17774) | 0.0 | 24.7 |  |  | 24.7 | 24.7 | 24.7 | 24.7 | 24.7 | guide |  |
| 38 | Mark of Tyranny (13966) | 22.9 |  |  |  | 22.9 | 16.9 | 23.0 | 22.6 | 18.4 | guide |  |
| 39 | Frostwolf Insignia Rank 3 (17906) | 22.9 |  |  |  | 22.9 | 16.9 | 23.0 | 22.6 | 18.4 | unvalued: unmodelled use |  |
| 40 | Frostwolf Insignia Rank 4 (17907) | 22.9 |  |  |  | 22.9 | 16.9 | 23.0 | 22.6 | 18.4 | unvalued: unmodelled use |  |
| 41 | Frostwolf Insignia Rank 5 (17908) | 22.9 |  |  |  | 22.9 | 16.9 | 23.0 | 22.6 | 18.4 | unvalued: unmodelled use |  |
| 42 | Arena Grand Master (19024) | 22.9 |  |  |  | 22.9 | 16.9 | 23.0 | 22.6 | 18.4 | unvalued: unmodelled use |  |
| 43 | Force of Will (11810) | 18.0 | 4.5 |  |  | 22.4 | 20.9 | 21.6 | 16.9 | 14.8 | guide |  |
| 45 | Bolt's Charged Eyeball (280032) | 0.0 | 19.9 |  |  | 19.9 | 19.9 | 19.9 | 19.9 | 19.9 | guide |  |
| 46 | Hyper-Radiant Flame Reflector (18638) | 18.5 |  |  |  | 18.5 | 14.6 | 15.3 | 19.1 | 18.9 | unvalued: unmodelled use |  |
| 57 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.2 | 0.0 | unvalued: unmodelled use |  |
| 59 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 65 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 66 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 101 | Ankh of Life (1713) | -0.2 |  |  |  | -0.2 | -0.2 | -0.2 | -0.2 | -0.2 | unvalued: unmodelled use |  |

## mainhand (50 of 871 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Unstoppable Force (19323) | 174.0 |  |  |  | 174.0 | 164.3 | 162.0 | 173.4 | 157.5 | top, top two-hand, current: unmodelled chance on hit |  |
| 2 | Manual Crowd Pummeler (9449) | 65.4 | 641.5 | -561.3 |  | 145.6 | 142.4 | 146.4 | 146.1 | 144.8 | top, top two-hand, guide |  |
| 3 | Hammer of Thundering Hooves (280018) | 160.5 |  | -57.4 |  | 103.1 | 93.6 | 93.9 | 98.4 | 89.3 | top, top two-hand |  |
| 4 | Pylon Poker (287046) | 115.5 |  | -54.3 |  | 61.2 | 96.3 | 27.3 | 59.4 | 62.2 | top, top two-hand |  |
| 5 | Crystal Spiked Maul (20696) | 115.4 |  | -53.9 |  | 61.5 | 57.4 | 57.8 | 70.8 | 57.5 | top, top two-hand |  |
| 6 | Bonecrusher (18420) | 114.4 |  | -57.8 |  | 56.6 | 52.3 | 55.9 | 62.0 | 55.6 | top, top two-hand |  |
| 7 | Unyielding Maul (18531) | 134.4 |  | -75.4 |  | 59.0 | 45.8 | 43.3 | 20.1 | 7.3 | top, top two-hand, guide |  |
| 8 | Impervious Giant (11921) | 145.8 |  | -130.7 |  | 15.1 | 45.6 | -33.5 | 6.5 | -4.6 | top, top two-hand, guide |  |
| 9 | Slavedriver's Cane (13372) | 128.4 |  | -105.3 |  | 23.1 | 15.6 | 19.0 | 17.2 | 15.7 | top, top two-hand |  |
| 10 | Fist of Omokk (13167) | 128.4 |  | -106.2 |  | 22.1 | 14.7 | 18.1 | 16.2 | 14.8 | top, top two-hand |  |
| 11 | Advisor's Gnarled Staff (19566) | 65.1 |  | -54.0 |  | 11.1 | 4.3 | 0.9 | -1.4 | -7.9 | top, top two-hand |  |
| 12 | Shimmering Platinum Warhammer (15418) | 0.0 | 50.0 | -50.8 |  | -0.8 | -0.8 | -0.8 | -0.8 | -0.8 | top, top two-hand |  |
| 13 | Scarlet Bonebreaker (276403) | 102.7 |  | -105.8 |  | -3.1 | -11.7 | -13.8 | -16.2 | -19.7 | top |  |
| 14 | Hammer of the Titans (12796) | 47.3 |  | -52.9 |  | -5.6 | -7.5 | -4.7 | -5.1 | -4.8 | top, unvalued: unmodelled chance on hit |  |
| 15 | Seeping Willow (12969) | 0.0 | 32.0 | -50.5 |  | -18.5 | -18.5 | -18.5 | -18.5 | -18.5 | top |  |
| 16 | Brutehammer of the Beast (15267, suffix 990574) | 122.8 |  | -144.2 |  | -21.5 | -31.6 | -31.0 | -33.0 | -39.5 | top |  |
| 16 | Brutehammer of the Champion (15267, suffix 990575) | 123.2 |  | -144.2 |  | -21.1 | -31.0 | -31.4 | -40.6 | -46.9 | top |  |
| 16 | Brutehammer of the Tiger (15267, suffix 720) | 110.5 |  | -144.2 |  | -33.7 | -40.3 | -33.1 | -33.4 | -38.7 | top |  |
| 17 | Enchanted Battlehammer (12776) | 73.7 |  | -171.8 |  | -98.1 | -21.5 | -169.0 | -103.5 | -98.6 | top |  |
| 18 | Greenhammer (279261) | 97.7 |  | -161.7 |  | -64.0 | -31.4 | -105.6 | -73.8 | -75.8 | top one-hand, top, guide |  |
| 19 | Twig of the World Tree (13047) | 108.6 |  | -140.6 |  | -31.9 | -40.4 | -41.4 | -43.7 | -46.8 | top |  |
| 20 | Taran Icebreaker (2915) | 43.1 | 32.8 | -120.4 |  | -44.5 | -48.9 | -51.4 | -52.7 | -54.9 | top |  |
| 21 | Fierce Mauler of the Beast (15266, suffix 990574) | 122.8 |  | -173.1 |  | -50.3 | -60.4 | -59.9 | -61.8 | -68.3 | top |  |
| 21 | Fierce Mauler of the Champion (15266, suffix 990575) | 123.2 |  | -173.1 |  | -49.9 | -59.8 | -60.2 | -69.4 | -75.7 | top |  |
| 21 | Fierce Mauler of the Tiger (15266, suffix 720) | 110.5 |  | -173.1 |  | -62.6 | -69.1 | -62.0 | -62.2 | -67.5 | top |  |
| 22 | Lavastone Hammer (22208) | 89.3 |  | -142.0 |  | -52.8 | -59.2 | -58.5 | -60.5 | -65.4 | top |  |
| 26 | Malown's Slam (13393) | 0.0 |  | -86.6 |  | -86.6 | -86.6 | -86.6 | -86.6 | -86.6 | unvalued: unmodelled chance on hit |  |
| 35 | Enchanted Azsharite Felbane Staff (10698) | 58.4 |  | -198.4 |  | -140.0 | -142.4 | -138.9 | -139.3 | -139.0 | unvalued: unmodelled use |  |
| 37 | Ironfoe (11684) | 0.0 | 105.1 | -260.7 |  | -155.6 | -155.6 | -155.6 | -155.6 | -155.6 | top one-hand |  |
| 44 | Dark Iron Pulverizer (11608) | 0.0 |  | -181.4 |  | -181.4 | -181.4 | -181.4 | -181.4 | -181.4 | unvalued: unmodelled chance on hit |  |
| 47 | Princess Theradras' Scepter (17766) | 0.0 |  | -201.0 |  | -201.0 | -201.0 | -201.0 | -201.0 | -201.0 | unvalued: unmodelled chance on hit |  |
| 50 | Felstriker (12590) | 0.0 | 62.0 | -284.4 |  | -222.4 | -222.4 | -222.4 | -222.4 | -222.4 | top one-hand |  |
| 51 | The Judge's Gavel (12528) | 0.0 |  | -231.0 |  | -231.0 | -231.0 | -231.0 | -231.0 | -231.0 | unvalued: unmodelled chance on hit |  |
| 57 | Bagh Nakh (250618) | 54.2 |  | -307.2 |  | -252.9 | -257.6 | -255.8 | -256.1 | -260.9 | top one-hand |  |
| 58 | Darkspear Skirmisher's Bludgeon (272091) | 56.1 |  | -310.3 |  | -254.2 | -259.0 | -260.3 | -261.6 | -263.6 | top one-hand |  |
| 59 | Mass of McGowan (13006) | 62.3 |  | -319.8 |  | -257.5 | -261.9 | -261.7 | -262.9 | -264.4 | top one-hand |  |
| 60 | Alcor's Sunrazor (14555) | 10.3 | 20.3 | -291.1 |  | -260.5 | -262.6 | -262.3 | -260.1 | -260.2 | top one-hand |  |
| 62 | Timeworn Mace (18376) | 64.0 |  | -327.8 |  | -263.7 | -269.0 | -270.0 | -273.0 | -275.6 | top one-hand |  |
| 64 | Hammer of the Vesper (18683) | 62.2 |  | -333.9 |  | -271.7 | -276.5 | -277.1 | -278.4 | -280.2 | top one-hand |  |
| 65 | Willey's Back Scratcher (22404) | 60.3 |  | -335.1 |  | -274.8 | -279.5 | -280.2 | -281.5 | -283.3 | top one-hand |  |
| 66 | Lefty's Brass Knuckle (22317) | 61.1 |  | -337.1 |  | -276.0 | -279.9 | -275.9 | -275.9 | -279.5 | top one-hand |  |
| 69 | Bloody Claws of Attack (280068) | 27.9 |  | -308.0 |  | -280.1 | -281.1 | -281.1 | -277.8 | -281.1 | top one-hand |  |
| 104 | Hurd Smasher (13198) | 0.0 |  | -344.4 |  | -344.4 | -344.4 | -344.4 | -344.4 | -344.4 | unvalued: unmodelled chance on hit |  |
| 111 | Spire of the Stoneshaper (12532) | 77.0 |  | -425.7 |  | -348.7 | -356.0 | -357.7 | -360.4 | -367.5 | unvalued: unmodelled use |  |
| 127 | Serenity (12781) | 0.0 |  | -382.2 |  | -382.2 | -382.2 | -382.2 | -382.2 | -382.2 | unvalued: unmodelled chance on hit |  |
| 136 | Fist of Stone (17733) | 33.8 |  | -436.5 |  | -402.8 | -406.2 | -408.2 | -409.2 | -410.9 | unvalued: unmodelled chance on hit |  |
| 142 | Fist of the Damned (10804) | 9.0 |  | -422.9 |  | -413.9 | -414.7 | -414.3 | -416.7 | -417.7 | unvalued: unmodelled chance on hit |  |
| 147 | Fist of Stone (17943) | 6.5 |  | -430.1 |  | -423.7 | -424.4 | -424.7 | -426.2 | -426.9 | unvalued: unmodelled chance on hit |  |
| 161 | Enchanted Azsharite Felbane Dagger (10697) | 26.3 |  | -487.5 |  | -461.3 | -462.3 | -460.7 | -460.9 | -460.8 | unvalued: unmodelled use |  |
| 168 | Julie's Dagger (6660) | 0.0 |  | -469.8 |  | -469.8 | -469.8 | -469.8 | -469.8 | -469.8 | unvalued: unmodelled chance on hit |  |

## offhand (42 of 719 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skull of Burning Shadows (13524) | 47.1 |  |  |  | 47.1 | 83.2 | 9.9 | 44.8 | 47.1 | top |  |
| 2 | Tome of Knowledge (13385) | 74.2 |  |  |  | 74.2 | 68.7 | 70.6 | 69.6 | 64.0 | top |  |
| 3 | Scepter of Interminable Focus (22329) | 51.2 |  |  |  | 51.2 | 69.3 | 31.2 | 54.1 | 46.6 | top |  |
| 4 | High Councillor's Scepter of the Bear (15941, suffix 1209) | 68.5 |  |  |  | 68.5 | 63.7 | 63.8 | 62.5 | 60.9 | top |  |
| 4 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 67.5 |  |  |  | 67.5 | 63.5 | 67.9 | 67.8 | 64.5 | top |  |
| 5 | Master's Rod of the Bear (15942, suffix 1209) | 68.5 |  |  |  | 68.5 | 63.7 | 63.8 | 62.5 | 60.9 | top |  |
| 5 | Master's Rod of the Tiger (15942, suffix 699) | 67.5 |  |  |  | 67.5 | 63.5 | 67.9 | 67.8 | 64.5 | top |  |
| 6 | Eternal Rod of the Bear (15989, suffix 1209) | 68.5 |  |  |  | 68.5 | 63.7 | 63.8 | 62.5 | 60.9 | top |  |
| 6 | Eternal Rod of the Tiger (15989, suffix 699) | 67.5 |  |  |  | 67.5 | 63.5 | 67.9 | 67.8 | 64.5 | top |  |
| 7 | Elegant Scepter of the Bear (15940, suffix 1206) | 62.3 |  |  |  | 62.3 | 57.9 | 58.0 | 56.8 | 55.4 | top |  |
| 7 | Elegant Scepter of the Tiger (15940, suffix 696) | 61.4 |  |  |  | 61.4 | 57.8 | 61.7 | 61.6 | 58.6 | top |  |
| 8 | Bonecaster's Star of the Bear (15986, suffix 1206) | 62.3 |  |  |  | 62.3 | 57.9 | 58.0 | 56.8 | 55.4 | top |  |
| 8 | Bonecaster's Star of the Tiger (15986, suffix 696) | 61.4 |  |  |  | 61.4 | 57.8 | 61.7 | 61.6 | 58.6 | top |  |
| 9 | Astral Orb of the Bear (15987, suffix 1206) | 62.3 |  |  |  | 62.3 | 57.9 | 58.0 | 56.8 | 55.4 | top |  |
| 9 | Astral Orb of the Tiger (15987, suffix 696) | 61.4 |  |  |  | 61.4 | 57.8 | 61.7 | 61.6 | 58.6 | top |  |
| 10 | Resplendent Orb of the Bear (15988, suffix 1206) | 62.3 |  |  |  | 62.3 | 57.9 | 58.0 | 56.8 | 55.4 | top |  |
| 10 | Resplendent Orb of the Tiger (15988, suffix 696) | 61.4 |  |  |  | 61.4 | 57.8 | 61.7 | 61.6 | 58.6 | top |  |
| 11 | Cloud Stone (17737) | 29.9 |  |  |  | 29.9 | 60.5 | 1.6 | 27.7 | 27.6 | top |  |
| 12 | Abjurer's Crystal of the Bear (9944, suffix 1203) | 56.1 |  |  |  | 56.1 | 52.1 | 52.2 | 51.2 | 49.9 | top |  |
| 12 | Abjurer's Crystal of the Tiger (9944, suffix 693) | 55.3 |  |  |  | 55.3 | 52.0 | 55.6 | 55.4 | 52.8 | top |  |
| 13 | Duskwoven Branch of the Bear (15936, suffix 1203) | 56.1 |  |  |  | 56.1 | 52.1 | 52.2 | 51.2 | 49.9 | top |  |
| 13 | Duskwoven Branch of the Tiger (15936, suffix 693) | 55.3 |  |  |  | 55.3 | 52.0 | 55.6 | 55.4 | 52.8 | top |  |
| 14 | Mystical Orb of the Bear (15938, suffix 1203) | 56.1 |  |  |  | 56.1 | 52.1 | 52.2 | 51.2 | 49.9 | top |  |
| 14 | Mystical Orb of the Tiger (15938, suffix 693) | 55.3 |  |  |  | 55.3 | 52.0 | 55.6 | 55.4 | 52.8 | top |  |
| 15 | Councillor's Scepter of the Bear (15939, suffix 1203) | 56.1 |  |  |  | 56.1 | 52.1 | 52.2 | 51.2 | 49.9 | top |  |
| 15 | Councillor's Scepter of the Tiger (15939, suffix 693) | 55.3 |  |  |  | 55.3 | 52.0 | 55.6 | 55.4 | 52.8 | top |  |
| 16 | Opulent Scepter of the Bear (15984, suffix 1203) | 56.1 |  |  |  | 56.1 | 52.1 | 52.2 | 51.2 | 49.9 | top |  |
| 16 | Opulent Scepter of the Tiger (15984, suffix 693) | 55.3 |  |  |  | 55.3 | 52.0 | 55.6 | 55.4 | 52.8 | top |  |
| 17 | Arachnidian Branch of the Bear (15985, suffix 1203) | 56.1 |  |  |  | 56.1 | 52.1 | 52.2 | 51.2 | 49.9 | top |  |
| 17 | Arachnidian Branch of the Tiger (15985, suffix 693) | 55.3 |  |  |  | 55.3 | 52.0 | 55.6 | 55.4 | 52.8 | top |  |
| 18 | Tome of the Darkspear Prophecy (272087) | 54.5 |  |  |  | 54.5 | 49.0 | 46.3 | 44.5 | 40.1 | top |  |
| 19 | Gossamer Rod of the Bear (7557, suffix 1200) | 49.8 |  |  |  | 49.8 | 46.3 | 46.4 | 45.5 | 44.3 | top |  |
| 19 | Gossamer Rod of the Tiger (7557, suffix 690) | 49.1 |  |  |  | 49.1 | 46.2 | 49.4 | 49.3 | 46.9 | top |  |
| 20 | Bloodwoven Rod of the Bear (15982, suffix 1200) | 49.8 |  |  |  | 49.8 | 46.3 | 46.4 | 45.5 | 44.3 | top |  |
| 20 | Bloodwoven Rod of the Tiger (15982, suffix 690) | 49.1 |  |  |  | 49.1 | 46.2 | 49.4 | 49.3 | 46.9 | top |  |
| 21 | Gaea's Scepter of the Bear (15983, suffix 1200) | 49.8 |  |  |  | 49.8 | 46.3 | 46.4 | 45.5 | 44.3 | top |  |
| 21 | Gaea's Scepter of the Tiger (15983, suffix 690) | 49.1 |  |  |  | 49.1 | 46.2 | 49.4 | 49.3 | 46.9 | top |  |
| 22 | Brightly Glowing Stone (18523) | 45.4 |  |  |  | 45.4 | 40.8 | 38.6 | 37.2 | 35.0 | top |  |
| 23 | Tome of the Darkspear Prophecy (272088) | 44.5 |  |  |  | 44.5 | 40.0 | 37.8 | 36.3 | 32.6 | top |  |
| 30 | Furbolg Medicine Pouch (16768) | 30.8 |  |  |  | 30.8 | 27.6 | 25.9 | 24.9 | 23.3 | unvalued: unmodelled use |  |
| 35 | Book of the Dead (13353) | 25.3 |  |  |  | 25.3 | 22.7 | 21.5 | 20.5 | 15.5 | unvalued: unmodelled use |  |
| 66 | Lapidis Tankard of Tidesippe (4696) | -44.8 |  |  |  | -44.8 | -41.2 | -44.3 | -44.5 | -41.1 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 19.2 |  |  | 19.2 | 19.2 | 19.2 | 19.2 | 19.2 | top, current |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 16.9 |  |  | 16.9 | 16.9 | 16.9 | 16.9 | 16.9 | top, guide |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

