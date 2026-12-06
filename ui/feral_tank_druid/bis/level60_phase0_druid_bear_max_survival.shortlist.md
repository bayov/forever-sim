# Shortlist: druid_bear_max_survival

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `41e2798c56227cafee3e`, in 1m38s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 1.0% (below 8% hit), Defense 370.0 (below 440 Defense).

Final set: hit 1.0% (below 8% hit), Defense 337.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 110.6041, Hit 63.7332, Dodge 51.4979, Crit 21.0544, Defense 8.6266, Agility 5.5998
- below 8% hit: Dodge 55.1064, Expertise 44.0290, Crit 37.7682, Hit 23.6928, Defense 8.7516, Agility 6.3867
- above 8% hit: Expertise 94.0373, Dodge 70.5741, Crit 36.6119, Defense 8.2618, Agility 5.3150, Stamina 4.3572
- below 440 Defense: Expertise 90.3564, Hit 48.8720, Crit 41.0955, Dodge 26.5614, Stamina 4.3776, Agility 2.7845
- above 440 Defense: Expertise 86.6701, Hit 44.6770, Crit 27.7477, Dodge 18.6515, Stamina 3.5710, Strength 2.2859

## head (38 of 1233 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outlaw's Collar (279253) | 399.0 |  |  |  | 399.0 | 455.4 | 423.1 | 350.5 | 261.9 | top, guide | yes |
| 2 | Feralheart Faceguard (226801) | 387.4 |  |  | 11.0 | 398.4 | 425.7 | 407.2 | 323.4 | 264.5 | top, current |  |
| 3 | Warbear Helm (252485) | 371.2 |  |  |  | 371.2 | 401.7 | 380.5 | 314.6 | 254.8 | top, guide |  |
| 4 | Feralheart Cap (226792) | 336.8 |  |  | 11.0 | 347.8 | 396.8 | 368.6 | 301.7 | 237.8 | top, current |  |
| 5 | Shadowcraft Cap (16707) | 316.4 |  |  | 15.7 | 332.1 | 358.3 | 331.7 | 256.0 | 199.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Mask of the Unforgiven (13404) | 356.0 |  |  |  | 356.0 | 299.1 | 246.7 | 289.2 | 238.3 | top, guide |  |
| 7 | Shapeshifter's Helm (270117) | 309.3 |  |  |  | 309.3 | 337.0 | 304.6 | 197.7 | 142.5 | top |  |
| 8 | Bone Ring Helm (14539) | 307.7 |  |  |  | 307.7 | 331.5 | 314.6 | 253.9 | 205.1 | top, guide |  |
| 9 | Ghostshroud (11925) | 305.1 |  |  |  | 305.1 | 330.3 | 305.7 | 232.7 | 179.8 | top |  |
| 10 | Tattered Leather Hood (18698) | 322.0 |  |  |  | 322.0 | 301.7 | 262.6 | 263.1 | 213.2 | top, guide |  |
| 11 | Felhide Cap (18325) | 300.2 |  |  |  | 300.2 | 320.3 | 295.2 | 215.8 | 164.0 | top |  |
| 12 | Defias Enforcer's Mask (287019) | 319.9 |  |  |  | 319.9 | 265.5 | 311.5 | 283.1 | 252.2 | top, guide: set not in the sim |  |
| 13 | Supreme Crown of the Bear (15439, suffix 1233) | 223.3 |  |  |  | 223.3 | 235.9 | 232.5 | 204.8 | 177.7 | top |  |
| 13 | Supreme Crown of the Beast (15439, suffix 990574) | 266.0 |  |  |  | 266.0 | 285.8 | 269.3 | 216.9 | 173.6 | top |  |
| 13 | Supreme Crown of the Monkey (15439, suffix 638) | 286.1 |  |  |  | 286.1 | 309.9 | 284.0 | 214.2 | 160.6 | top |  |
| 14 | Helm of Fire (8348) | 238.5 | 46.7 |  |  | 285.3 | 301.6 | 280.6 | 216.0 | 174.1 | top |  |
| 15 | Adventurer's Bandana of the Bandit (10261, suffix 990576) | 257.0 |  |  |  | 257.0 | 275.5 | 261.4 | 213.9 | 173.6 | top |  |
| 15 | Adventurer's Bandana of the Beast (10261, suffix 990574) | 264.4 |  |  |  | 264.4 | 284.2 | 267.8 | 215.7 | 172.6 | top |  |
| 15 | Adventurer's Bandana of the Monkey (10261, suffix 635) | 275.0 |  |  |  | 275.0 | 297.4 | 272.8 | 205.8 | 154.6 | top |  |
| 16 | Mighty Helmet of the Beast (10150, suffix 990574) | 263.6 |  |  |  | 263.6 | 283.4 | 267.0 | 215.1 | 172.1 | top |  |
| 16 | Mighty Helmet of the Monkey (10150, suffix 635) | 274.2 |  |  |  | 274.2 | 296.7 | 272.0 | 205.2 | 154.1 | top |  |
| 17 | Grand Crown of the Beast (15193, suffix 990574) | 263.6 |  |  |  | 263.6 | 283.4 | 267.0 | 215.1 | 172.1 | top |  |
| 17 | Grand Crown of the Monkey (15193, suffix 635) | 274.2 |  |  |  | 274.2 | 296.7 | 272.0 | 205.2 | 154.1 | top |  |
| 18 | Nightshade Helmet of the Monkey (10226, suffix 635) | 272.6 |  |  |  | 272.6 | 295.1 | 270.5 | 204.1 | 153.1 | top |  |
| 19 | Eye of Rend (12587) | 278.2 |  |  |  | 278.2 | 293.9 | 277.6 | 279.4 | 230.9 | top |  |
| 20 | Peerless Headband of the Monkey (15430, suffix 632) | 261.4 |  |  |  | 261.4 | 282.6 | 259.3 | 195.7 | 147.1 | top |  |
| 21 | Blue Suede Hat (252482) | 256.3 |  |  |  | 256.3 | 274.9 | 256.3 | 189.2 | 149.9 | top |  |
| 28 | Scarlet Executioner's Guise (284086) | 261.1 |  |  |  | 261.1 | 204.7 | 172.2 | 211.5 | 192.6 | top |  |
| 30 | Feralheart Headdress (226786) | 206.3 |  |  | 11.0 | 217.3 | 251.8 | 237.7 | 216.3 | 175.3 | top |  |
| 31 | Feralheart Cowl (226773) | 205.1 |  |  | 11.0 | 216.1 | 250.9 | 236.7 | 214.8 | 174.6 | top |  |
| 33 | Horns of Varrox (280076) | 233.8 |  |  |  | 233.8 | 246.4 | 243.4 | 213.1 | 186.0 | top |  |
| 34 | Ragefury Eyepatch (11735) | 199.5 |  |  |  | 199.5 | 238.3 | 232.6 | 217.8 | 171.3 | top |  |
| 43 | Wildheart Cowl (16720) | 167.1 |  |  | 16.8 | 183.9 | 201.6 | 189.0 | 162.6 | 140.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Dreadmist Mask (16698) | 120.4 |  |  | 7.6 | 128.0 | 149.6 | 135.6 | 122.5 | 102.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Devout Crown (16693) | 111.2 |  |  | 7.6 | 118.8 | 140.0 | 125.7 | 112.7 | 94.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Magister's Crown (16686) | 100.6 |  |  | 7.6 | 108.2 | 131.6 | 115.1 | 101.7 | 84.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Twilight Cultist Cowl (20408) | 49.4 |  |  |  | 49.4 | 49.0 | 47.8 | 37.3 | 31.7 | unvalued: set not in the sim |  |
| 115 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (43 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Amulet of the Darkmoon (19491) | 169.4 |  |  |  | 169.4 | 191.5 | 170.6 | 119.6 | 84.9 | top, current | yes |
| 2 | Horn of Ve'han (275736) | 166.1 |  |  |  | 166.1 | 119.8 | 87.3 | 120.1 | 100.8 | top, guide |  |
| 3 | Talisman of Evasion (13177) | 148.1 |  |  |  | 148.1 | 158.7 | 162.7 | 64.2 | 38.1 | top, guide |  |
| 4 | Evil Eye Pendant (18381) | 144.4 |  |  |  | 144.4 | 157.1 | 137.6 | 59.7 | 30.6 | top, guide |  |
| 5 | Verek's Collar (11755) | 119.2 |  |  |  | 119.2 | 128.0 | 141.5 | 78.6 | 61.6 | top |  |
| 6 | Scout's Medallion (19534) | 124.1 |  |  |  | 124.1 | 141.1 | 123.3 | 85.5 | 56.5 | top |  |
| 7 | Artifact Seeker's Pendant (277202) | 121.6 |  |  |  | 121.6 | 136.9 | 127.0 | 104.2 | 81.6 | top |  |
| 8 | Pendant of Celerity (22340) | 119.7 |  |  |  | 119.7 | 87.6 | 55.0 | 76.7 | 58.5 | top |  |
| 9 | Medallion of Grand Marshal Morris (13091) | 114.3 |  |  |  | 114.3 | 119.2 | 113.1 | 56.3 | 39.0 | top, guide |  |
| 10 | Prismatic Pendant of Eluding (12048, suffix 1772) | 101.9 |  |  |  | 101.9 | 112.6 | 118.4 | 51.6 | 31.1 | top |  |
| 10 | Prismatic Pendant of the Beast (12048, suffix 990309) | 98.8 |  |  |  | 98.8 | 111.5 | 102.5 | 83.5 | 64.0 | top |  |
| 10 | Prismatic Pendant of the Monkey (12048, suffix 612) | 101.7 |  |  |  | 101.7 | 115.5 | 102.0 | 74.4 | 50.9 | top |  |
| 11 | Woven Ivy Necklace (19159) | 104.2 |  |  |  | 104.2 | 117.7 | 107.1 | 82.6 | 61.9 | top |  |
| 12 | Beads of Ogre Might (22150) | 117.3 |  |  |  | 117.3 | 83.0 | 61.3 | 105.0 | 95.1 | top, guide |  |
| 13 | Everstaring Abomination Eye (284097) | 115.8 |  |  |  | 115.8 | 82.5 | 58.4 | 105.7 | 91.0 | top |  |
| 14 | Jungle Necklace of Eluding (12046, suffix 1769) | 96.3 |  |  |  | 96.3 | 106.2 | 113.1 | 48.8 | 29.7 | top |  |
| 14 | Jungle Necklace of the Beast (12046, suffix 990420) | 89.2 |  |  |  | 89.2 | 100.6 | 92.9 | 76.3 | 59.0 | top |  |
| 15 | Scout's Medallion (19535) | 99.3 |  |  |  | 99.3 | 112.8 | 98.6 | 68.4 | 45.2 | top |  |
| 16 | Star of Mystaria (12103) | 111.5 |  |  |  | 111.5 | 67.4 | 34.6 | 95.6 | 83.9 | top |  |
| 17 | Mark of Captivity (287024) | 103.2 |  |  |  | 103.2 | 110.8 | 107.3 | 76.9 | 62.1 | top |  |
| 18 | Vermilion Necklace of Eluding (12027, suffix 1760) | 79.5 |  |  |  | 79.5 | 87.0 | 97.1 | 40.5 | 25.6 | top |  |
| 18 | Vermilion Necklace of the Beast (12027, suffix 990420) | 89.2 |  |  |  | 89.2 | 100.6 | 92.9 | 76.3 | 59.0 | top |  |
| 18 | Vermilion Necklace of the Monkey (12027, suffix 611) | 96.1 |  |  |  | 96.1 | 109.1 | 96.7 | 71.6 | 49.6 | top |  |
| 19 | Granite Necklace of Eluding (12036, suffix 1760) | 79.5 |  |  |  | 79.5 | 87.0 | 97.1 | 40.5 | 25.6 | top |  |
| 19 | Granite Necklace of the Beast (12036, suffix 990420) | 89.2 |  |  |  | 89.2 | 100.6 | 92.9 | 76.3 | 59.0 | top |  |
| 19 | Granite Necklace of the Monkey (12036, suffix 611) | 96.1 |  |  |  | 96.1 | 109.1 | 96.7 | 71.6 | 49.6 | top |  |
| 20 | Sunprism Pendant (20649) | 95.3 |  |  |  | 95.3 | 108.3 | 94.3 | 64.1 | 41.6 | top |  |
| 21 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 90.7 |  |  |  | 90.7 | 99.8 | 107.8 | 46.1 | 28.3 | top |  |
| 22 | Swamp Pendant of Eluding (12045, suffix 1767) | 90.7 |  |  |  | 90.7 | 99.8 | 107.8 | 46.1 | 28.3 | top |  |
| 23 | Conqueror's Medallion (12059) | 95.0 |  |  |  | 95.0 | 106.6 | 100.5 | 84.9 | 69.0 | top |  |
| 24 | Arctic Pendant of Eluding (12044, suffix 1763) | 85.1 |  |  |  | 85.1 | 93.4 | 102.5 | 43.3 | 27.0 | top |  |
| 26 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 79.5 |  |  |  | 79.5 | 87.0 | 97.1 | 40.5 | 25.6 | top |  |
| 27 | Marble Necklace of the Monkey (12034, suffix 608) | 86.5 |  |  |  | 86.5 | 98.2 | 87.1 | 64.5 | 44.6 | top |  |
| 28 | Obsidian Pendant of Eluding (12035, suffix 1760) | 79.5 |  |  |  | 79.5 | 87.0 | 97.1 | 40.5 | 25.6 | top |  |
| 29 | Nacreous Shell Necklace (22403) | 94.2 |  |  |  | 94.2 | 62.8 | 36.3 | 82.8 | 72.3 | top |  |
| 31 | Abyssal War Beads (20695) | 81.4 |  |  |  | 81.4 | 90.9 | 89.5 | 86.9 | 74.7 | top |  |
| 32 | Emberfury Talisman (12929) | 69.1 |  |  |  | 69.1 | 88.2 | 87.3 | 88.9 | 69.7 | top |  |
| 33 | Frostwolf Legionnaire's Pendant (19095) | 79.2 |  |  |  | 79.2 | 88.6 | 87.1 | 84.7 | 72.6 | top |  |
| 34 | Will of the Martyr (17044) | 71.9 |  |  |  | 71.9 | 79.9 | 79.8 | 75.6 | 67.5 | top |  |
| 35 | Sentimental Locket (276740) | 79.8 |  |  |  | 79.8 | 41.1 | 20.1 | 64.9 | 60.7 | top |  |
| 37 | Drakefire Amulet (16309) | 72.0 |  |  |  | 72.0 | 73.4 | 74.8 | 68.9 | 62.0 | top |  |
| 38 | Imperial Jewel (11933) | 66.1 |  |  |  | 66.1 | 73.1 | 73.5 | 68.9 | 62.4 | top |  |
| 64 | Lei of Lilies (1315) | 39.9 |  |  |  | 39.9 | 45.1 | 43.4 | 43.6 | 35.6 | unvalued: unmodelled use |  |

## shoulder (38 of 1094 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkspear Pauldrons (272105) | 336.5 |  |  |  | 336.5 | 379.5 | 344.8 | 256.4 | 182.4 | top, guide | yes |
| 2 | Defiler's Leather Shoulders (20194) | 335.8 |  |  | 13.1 | 348.9 | 373.8 | 352.0 | 273.1 | 219.0 | top, guide |  |
| 3 | Defiler's Lizardhide Shoulders (20175) | 303.4 |  |  | 10.9 | 314.3 | 341.9 | 321.1 | 256.7 | 210.0 | top |  |
| 4 | Feralheart Pauldrons (226798) | 302.9 |  |  | 11.0 | 313.9 | 331.7 | 317.2 | 240.2 | 195.6 | top, current |  |
| 5 | Shadowcraft Spaulders (16708) | 271.7 |  |  | 15.7 | 287.4 | 300.4 | 268.6 | 201.3 | 151.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Wyrmtongue Shoulders (13358) | 272.5 |  |  |  | 272.5 | 294.7 | 266.0 | 185.9 | 134.0 | top |  |
| 7 | Golden Mantle of the Dawn (19058) | 272.8 |  |  |  | 272.8 | 293.4 | 277.4 | 224.3 | 181.3 | top |  |
| 8 | Feralheart Epaulets (226790) | 241.3 |  |  | 11.0 | 252.3 | 282.0 | 262.6 | 213.2 | 170.7 | top |  |
| 9 | Spaulders of the Unseen (13116) | 252.9 |  |  |  | 252.9 | 275.3 | 246.4 | 169.1 | 120.9 | top |  |
| 10 | Stormshroud Shoulders (15058) | 219.5 |  |  | 15.7 | 235.2 | 260.8 | 270.8 | 210.4 | 168.3 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 11 | Flamescarred Shoulders (18374) | 256.6 |  |  |  | 256.6 | 269.8 | 256.3 | 196.6 | 160.9 | top |  |
| 12 | Dark Warder's Pauldrons (22241) | 244.2 |  |  |  | 244.2 | 262.5 | 242.2 | 175.3 | 135.0 | top |  |
| 13 | Truestrike Shoulders (12927) | 262.4 |  |  |  | 262.4 | 208.7 | 173.2 | 218.8 | 193.0 | top, guide |  |
| 14 | Death's Clutch (14503) | 261.0 |  |  |  | 261.0 | 257.2 | 225.9 | 203.4 | 166.4 | top |  |
| 15 | Atal'ai Spaulders of the Bear (10783, suffix 1215) | 184.4 |  |  |  | 184.4 | 193.0 | 191.3 | 165.3 | 143.2 | top |  |
| 15 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 227.3 |  |  |  | 227.3 | 243.7 | 226.5 | 171.7 | 131.5 | top, guide |  |
| 16 | Adventurer's Shoulders of the Beast (10263, suffix 990353) | 220.7 |  |  |  | 220.7 | 236.0 | 222.5 | 177.7 | 142.4 | top |  |
| 16 | Adventurer's Shoulders of the Monkey (10263, suffix 621) | 224.7 |  |  |  | 224.7 | 241.5 | 222.2 | 166.9 | 126.2 | top |  |
| 17 | Supreme Shoulders of the Beast (15441, suffix 990353) | 220.7 |  |  |  | 220.7 | 236.0 | 222.5 | 177.7 | 142.4 | top |  |
| 17 | Supreme Shoulders of the Monkey (15441, suffix 621) | 224.7 |  |  |  | 224.7 | 241.5 | 222.2 | 166.9 | 126.2 | top |  |
| 18 | Mighty Spaulders of the Bear (10153, suffix 1216) | 179.3 |  |  |  | 179.3 | 188.2 | 185.2 | 161.4 | 139.6 | top |  |
| 18 | Mighty Spaulders of the Beast (10153, suffix 990373) | 212.1 |  |  |  | 212.1 | 226.4 | 213.9 | 172.1 | 138.2 | top |  |
| 18 | Mighty Spaulders of the Monkey (10153, suffix 621) | 223.9 |  |  |  | 223.9 | 240.7 | 221.4 | 166.3 | 125.7 | top |  |
| 19 | Nightshade Spaulders of the Bandit (10228, suffix 990459) | 201.0 |  |  |  | 201.0 | 214.0 | 203.9 | 167.4 | 136.6 | top |  |
| 19 | Nightshade Spaulders of the Beast (10228, suffix 990373) | 208.9 |  |  |  | 208.9 | 223.3 | 210.8 | 169.7 | 136.2 | top |  |
| 19 | Nightshade Spaulders of the Monkey (10228, suffix 620) | 215.1 |  |  |  | 215.1 | 231.2 | 213.0 | 161.1 | 122.3 | top |  |
| 20 | Grand Shoulders of the Monkey (15693, suffix 620) | 214.4 |  |  |  | 214.4 | 230.4 | 212.3 | 160.5 | 121.8 | top |  |
| 21 | Feralheart Spaulders (226778) | 219.1 |  |  | 11.0 | 230.1 | 202.3 | 171.0 | 194.4 | 168.3 | top |  |
| 22 | Peerless Shoulders of the Monkey (15432, suffix 620) | 213.6 |  |  |  | 213.6 | 229.7 | 211.5 | 160.0 | 121.3 | top |  |
| 32 | Defias Enforcer's Shoulderpads (276741) | 182.6 |  |  |  | 182.6 | 199.4 | 196.1 | 175.2 | 147.8 | top, unvalued: set not in the sim |  |
| 36 | Wyrmhide Spaulders (12082) | 197.0 |  |  |  | 197.0 | 137.2 | 103.0 | 152.9 | 136.5 | top |  |
| 40 | Demonic Runed Spaulders (13257) | 175.8 |  |  |  | 175.8 | 192.1 | 182.9 | 157.5 | 135.5 | top |  |
| 43 | Feralheart Mantle (226785) | 157.2 |  |  | 11.0 | 168.2 | 181.5 | 171.2 | 147.9 | 125.1 | set partner |  |
| 46 | Wildheart Spaulders (16718) | 138.6 |  |  | 16.8 | 155.4 | 170.3 | 158.4 | 136.3 | 116.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Dreadmist Mantle (16701) | 109.7 |  |  | 7.6 | 117.4 | 133.5 | 123.4 | 111.9 | 93.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Magister's Mantle (16689) | 77.8 |  |  | 7.6 | 85.4 | 101.8 | 89.7 | 77.8 | 65.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Devout Mantle (16695) | 68.9 |  |  | 7.6 | 76.5 | 91.1 | 79.8 | 68.0 | 57.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Twilight Cultist Mantle (20406) | 45.5 |  |  |  | 45.5 | 45.1 | 44.0 | 34.3 | 29.2 | unvalued: set not in the sim |  |

## back (33 of 1459 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 216.4 |  |  |  | 216.4 | 237.2 | 232.2 | 137.3 | 94.9 | top, current | yes |
| 2 | Shadow Prowler's Cloak (22269) | 161.0 |  |  |  | 161.0 | 177.9 | 158.4 | 110.6 | 76.9 | top |  |
| 3 | Stoneskin Gargoyle Cape (13397) | 160.1 |  |  |  | 160.1 | 174.8 | 164.6 | 133.0 | 105.6 | top, guide |  |
| 4 | Stalwart Cloak (272415) | 169.7 |  |  |  | 169.7 | 136.8 | 112.8 | 149.1 | 128.0 | top, guide |  |
| 5 | Predator's Shroud (287044) | 151.9 |  |  |  | 151.9 | 166.9 | 154.8 | 123.4 | 95.7 | top |  |
| 6 | Redoubt Cloak (18495) | 155.8 |  |  |  | 155.8 | 164.1 | 157.4 | 110.2 | 86.0 | top, guide |  |
| 7 | Howler's Furs (272414) | 161.6 |  |  |  | 161.6 | 127.9 | 105.4 | 140.8 | 126.0 | top, guide |  |
| 8 | Deathguard's Cloak (20068) | 147.4 |  |  |  | 147.4 | 159.8 | 153.5 | 127.7 | 107.3 | top |  |
| 9 | The Emperor's New Cape (11930) | 142.7 |  |  |  | 142.7 | 156.9 | 144.9 | 117.8 | 89.8 | top |  |
| 10 | Cape of the Black Baron (13340) | 140.6 |  |  |  | 140.6 | 153.8 | 138.0 | 89.6 | 64.6 | top, current |  |
| 11 | Fel Cape (279269) | 124.4 |  |  |  | 124.4 | 149.0 | 144.3 | 140.7 | 110.0 | top |  |
| 12 | Chromatic Cloak (18509) | 124.4 |  |  |  | 124.4 | 142.8 | 141.6 | 133.3 | 108.6 | top |  |
| 13 | Blisterbane Wrap (12552) | 126.6 |  |  |  | 126.6 | 139.7 | 122.4 | 78.0 | 51.1 | top |  |
| 14 | Master's Cloak of the Monkey (10249, suffix 611) | 126.7 |  |  |  | 126.7 | 139.4 | 126.3 | 94.7 | 69.2 | top |  |
| 15 | Masterwork Cape of the Monkey (10267, suffix 611) | 126.7 |  |  |  | 126.7 | 139.4 | 126.3 | 94.7 | 69.2 | top |  |
| 16 | Supreme Cape of the Monkey (15437, suffix 611) | 126.7 |  |  |  | 126.7 | 139.4 | 126.3 | 94.7 | 69.2 | top |  |
| 17 | Bloodmoon Cloak (12967) | 129.3 |  |  |  | 129.3 | 138.2 | 133.0 | 108.7 | 87.5 | top |  |
| 18 | Adventurer's Cape of the Beast (10258, suffix 990420) | 119.8 |  |  |  | 119.8 | 130.9 | 122.5 | 99.4 | 78.6 | top |  |
| 18 | Adventurer's Cape of the Monkey (10258, suffix 609) | 122.7 |  |  |  | 122.7 | 134.9 | 122.0 | 90.3 | 65.6 | top |  |
| 19 | Mighty Cloak of the Monkey (10148, suffix 609) | 121.9 |  |  |  | 121.9 | 134.1 | 121.2 | 89.7 | 65.1 | top |  |
| 20 | Mercurial Cloak of the Monkey (10159, suffix 609) | 121.9 |  |  |  | 121.9 | 134.1 | 121.2 | 89.7 | 65.1 | top |  |
| 21 | Triumphant Cloak of the Monkey (15681, suffix 609) | 121.9 |  |  |  | 121.9 | 134.1 | 121.2 | 89.7 | 65.1 | top |  |
| 23 | Cape of the Fire Salamander (11812) | 119.5 |  |  |  | 119.5 | 122.6 | 130.6 | 96.9 | 83.1 | top |  |
| 33 | Phantasmal Cloak (18689) | 118.2 |  |  |  | 118.2 | 126.1 | 125.8 | 111.9 | 97.8 | top |  |
| 37 | Horseman's Unyielding Shroud (284100) | 115.3 |  |  |  | 115.3 | 124.2 | 122.6 | 111.6 | 97.1 | top, unvalued: set not in the sim |  |
| 38 | Cloak of the Tidemistress (276737) | 123.3 |  |  |  | 123.3 | 109.9 | 96.9 | 112.0 | 95.0 | top |  |
| 39 | Pale Moon Cloak (18734) | 122.4 |  |  |  | 122.4 | 118.0 | 109.7 | 113.8 | 99.0 | top |  |
| 44 | Armswake Cloak (13203) | 110.9 |  |  |  | 110.9 | 119.7 | 117.3 | 108.1 | 92.1 | top |  |
| 49 | Cloak of Earth and Sky (279270) | 105.9 |  |  |  | 105.9 | 114.0 | 110.6 | 102.2 | 84.8 | top |  |
| 53 | Shroud of Domination (22337) | 106.4 |  |  |  | 106.4 | 113.5 | 113.3 | 100.6 | 90.1 | top |  |
| 59 | Frostwolf Legionnaire's Cloak (19083) | 103.3 |  |  |  | 103.3 | 110.9 | 109.5 | 99.0 | 86.3 | top |  |
| 61 | Regal Direhorn Drape (280045) | 100.7 |  |  |  | 100.7 | 107.8 | 106.3 | 96.0 | 83.1 | top |  |
| 62 | Cloak of Warding (18413) | 106.9 |  |  |  | 106.9 | 107.7 | 106.6 | 63.8 | 50.8 | guide |  |

## chest (42 of 1819 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Armor (226804) | 433.7 |  |  | 11.0 | 444.7 | 472.3 | 452.4 | 352.5 | 287.7 | top, guide | yes |
| 2 | Dawn Armor (252483) | 438.7 |  |  |  | 438.7 | 443.1 | 377.1 | 303.6 | 217.7 | top, current |  |
| 3 | Feralheart Tunic (226795) | 356.1 |  |  | 11.0 | 367.1 | 413.6 | 386.6 | 316.8 | 251.3 | top |  |
| 4 | Breastplate of Bloodthirst (12757) | 352.7 |  |  |  | 352.7 | 401.2 | 409.1 | 338.5 | 270.8 | top |  |
| 5 | Shadowcraft Tunic (16721) | 386.7 |  |  | 15.7 | 402.4 | 396.2 | 345.5 | 288.1 | 222.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Songbird Blouse (13378) | 366.2 |  |  |  | 366.2 | 387.8 | 368.6 | 271.8 | 217.2 | top, guide |  |
| 7 | Timbermaw Tunic (252484) | 344.3 |  |  |  | 344.3 | 380.2 | 360.3 | 277.4 | 222.2 | top, current |  |
| 8 | Spiderchitin Wrap (280016) | 275.6 |  | 77.0 |  | 352.6 | 367.2 | 362.1 | 327.4 | 292.3 | top |  |
| 9 | Ghansurok Hide Tunic (275708) | 325.5 |  |  |  | 325.5 | 349.5 | 317.3 | 222.3 | 161.8 | top |  |
| 10 | Defias Enforcer's Chest (287020) | 321.8 |  |  |  | 321.8 | 346.4 | 319.8 | 233.8 | 180.2 | top, unvalued: set not in the sim |  |
| 11 | Hyena Hide Jerkin (18478) | 317.3 |  |  |  | 317.3 | 335.6 | 311.1 | 207.7 | 154.4 | top |  |
| 12 | Adventurer's Tunic of the Bandit (10264, suffix 990593) | 289.5 |  |  |  | 289.5 | 308.4 | 293.6 | 240.0 | 195.8 | top |  |
| 12 | Adventurer's Tunic of the Beast (10264, suffix 990594) | 301.5 |  |  |  | 301.5 | 322.3 | 304.0 | 243.6 | 195.2 | top |  |
| 12 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 312.0 |  |  |  | 312.0 | 335.5 | 309.0 | 233.7 | 177.2 | top |  |
| 13 | Supreme Breastplate of the Bandit (15442, suffix 990593) | 289.5 |  |  |  | 289.5 | 308.4 | 293.6 | 240.0 | 195.8 | top |  |
| 13 | Supreme Breastplate of the Beast (15442, suffix 990594) | 301.5 |  |  |  | 301.5 | 322.3 | 304.0 | 243.6 | 195.2 | top |  |
| 13 | Supreme Breastplate of the Monkey (15442, suffix 638) | 312.0 |  |  |  | 312.0 | 335.5 | 309.0 | 233.7 | 177.2 | top |  |
| 14 | Mighty Tunic of the Bear (10151, suffix 1233) | 247.7 |  |  |  | 247.7 | 260.0 | 256.1 | 223.1 | 193.3 | top |  |
| 14 | Mighty Tunic of the Beast (10151, suffix 990574) | 290.3 |  |  |  | 290.3 | 309.8 | 292.8 | 235.2 | 189.2 | top |  |
| 14 | Mighty Tunic of the Monkey (10151, suffix 638) | 310.5 |  |  |  | 310.5 | 334.0 | 307.5 | 232.5 | 176.1 | top |  |
| 15 | Nightshade Tunic of the Bandit (10220, suffix 990576) | 280.6 |  |  |  | 280.6 | 298.8 | 284.2 | 231.6 | 188.7 | top |  |
| 15 | Nightshade Tunic of the Beast (10220, suffix 990574) | 288.0 |  |  |  | 288.0 | 307.5 | 290.5 | 233.4 | 187.7 | top |  |
| 15 | Nightshade Tunic of the Monkey (10220, suffix 635) | 298.5 |  |  |  | 298.5 | 320.8 | 295.6 | 223.6 | 169.7 | top |  |
| 16 | Fungus Shroud Armor (17742) | 296.2 |  |  |  | 296.2 | 319.9 | 288.8 | 200.9 | 144.8 | top |  |
| 17 | Grand Breastplate of the Beast (15195, suffix 990574) | 286.4 |  |  |  | 286.4 | 306.0 | 289.0 | 232.3 | 186.7 | top |  |
| 17 | Grand Breastplate of the Monkey (15195, suffix 635) | 296.9 |  |  |  | 296.9 | 319.2 | 294.0 | 222.4 | 168.7 | top |  |
| 18 | Peerless Armor of the Beast (15433, suffix 990574) | 284.8 |  |  |  | 284.8 | 304.4 | 287.5 | 231.1 | 185.7 | top |  |
| 18 | Peerless Armor of the Monkey (15433, suffix 635) | 295.4 |  |  |  | 295.4 | 317.6 | 292.5 | 221.2 | 167.7 | top |  |
| 19 | Cadaverous Armor (14637) | 264.5 |  |  | 33.5 | 298.0 | 309.2 | 315.4 | 255.9 | 228.5 | top |  |
| 20 | Mixologist's Tunic (12793) | 293.4 |  |  |  | 293.4 | 312.9 | 298.5 | 241.3 | 198.7 | top |  |
| 21 | Wicked Leather Armor (15085) | 290.5 |  |  |  | 290.5 | 312.6 | 281.8 | 192.5 | 138.1 | top |  |
| 22 | Wanderer's Armor of the Beast (10105, suffix 990542) | 277.0 |  |  |  | 277.0 | 295.8 | 279.0 | 223.2 | 178.8 | top |  |
| 24 | Tombstone Breastplate (13944) | 254.3 |  |  |  | 254.3 | 294.9 | 288.9 | 265.1 | 213.3 | top |  |
| 26 | Nightbrace Tunic (12603) | 283.1 |  |  |  | 283.1 | 293.6 | 287.2 | 232.0 | 201.0 | top |  |
| 31 | Stormshroud Armor (15056) | 221.5 |  |  | 15.7 | 237.2 | 273.0 | 283.2 | 220.9 | 171.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 35 | Feralheart Embrace (226783) | 236.9 |  |  | 11.0 | 247.9 | 265.3 | 253.9 | 216.4 | 183.1 | top |  |
| 39 | Feralheart Vest (226776) | 221.7 |  |  | 11.0 | 232.7 | 254.2 | 236.2 | 209.0 | 172.1 | set partner |  |
| 47 | Wildheart Vest (16706) | 192.6 |  |  | 16.8 | 209.4 | 227.2 | 212.8 | 182.5 | 154.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Dreadmist Robe (16700) | 152.9 |  |  | 7.6 | 160.5 | 184.6 | 168.0 | 155.0 | 126.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Devout Robe (16690) | 125.3 |  |  | 7.6 | 132.9 | 153.9 | 139.3 | 123.3 | 103.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Magister's Robes (16688) | 110.6 |  |  | 7.6 | 118.3 | 139.7 | 124.1 | 107.6 | 90.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Twilight Cultist Robe (20407) | 60.4 |  |  |  | 60.4 | 59.8 | 58.5 | 45.6 | 38.7 | unvalued: set not in the sim |  |

## wrist (37 of 943 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Forest Stalker's Bracers (19587) | 231.2 |  |  |  | 231.2 | 251.8 | 229.8 | 164.0 | 123.3 | top |  |
| 2 | Feralheart Wristguards (226796) | 198.4 |  |  | 11.0 | 209.4 | 222.9 | 212.9 | 167.7 | 137.3 | top, current |  |
| 3 | Forest Stalker's Bracers (19589) | 202.8 |  |  |  | 202.8 | 221.0 | 201.3 | 143.0 | 106.8 | top |  |
| 4 | Shadowcraft Bracers (16710) | 167.8 |  |  | 15.7 | 183.5 | 198.4 | 179.8 | 130.1 | 97.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Feralheart Bands (226788) | 166.7 |  |  | 11.0 | 177.7 | 195.6 | 181.1 | 144.2 | 118.0 | top |  |
| 6 | Yeti Hide Bracers (19113) | 177.4 |  |  |  | 177.4 | 191.7 | 180.2 | 145.1 | 115.8 | top |  |
| 7 | Bracers of the Eclipse (18375) | 177.2 |  |  |  | 177.2 | 191.3 | 179.0 | 137.6 | 109.6 | top |  |
| 8 | Wristguards of Renown (22204) | 174.8 |  |  |  | 174.8 | 189.0 | 176.4 | 136.0 | 107.4 | top |  |
| 9 | Blackmist Armguards (12966) | 187.7 |  |  |  | 187.7 | 154.8 | 130.0 | 162.8 | 141.3 | top, current | yes |
| 10 | Magistrate's Cuffs (18726) | 177.8 |  |  |  | 177.8 | 185.9 | 178.6 | 126.8 | 100.1 | top |  |
| 11 | Malefic Bracers (18700) | 171.5 |  |  |  | 171.5 | 184.2 | 172.8 | 134.5 | 104.5 | top, guide |  |
| 12 | Cinderhide Armsplints of Fire Protection (11764, suffix 990603) | 153.6 |  |  |  | 153.6 | 150.3 | 153.5 | 129.9 | 118.7 | top |  |
| 12 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 173.1 |  |  |  | 173.1 | 183.0 | 171.5 | 130.3 | 102.8 | top |  |
| 13 | Deepfury Bracers (13120) | 163.4 |  |  |  | 163.4 | 177.5 | 160.0 | 109.3 | 78.9 | top |  |
| 14 | Adventurer's Bracers of the Beast (10256, suffix 990420) | 142.5 |  |  |  | 142.5 | 153.4 | 144.5 | 116.5 | 93.2 | top |  |
| 14 | Adventurer's Bracers of the Monkey (10256, suffix 611) | 149.4 |  |  |  | 149.4 | 162.0 | 148.3 | 111.8 | 83.8 | top |  |
| 15 | Mighty Armsplints of the Beast (10147, suffix 990420) | 141.7 |  |  |  | 141.7 | 152.6 | 143.7 | 115.9 | 92.7 | top |  |
| 15 | Mighty Armsplints of the Monkey (10147, suffix 609) | 144.6 |  |  |  | 144.6 | 156.7 | 143.2 | 106.9 | 79.7 | top |  |
| 16 | Supreme Bracers of the Beast (15436, suffix 990420) | 141.7 |  |  |  | 141.7 | 152.6 | 143.7 | 115.9 | 92.7 | top |  |
| 16 | Supreme Bracers of the Monkey (15436, suffix 609) | 144.6 |  |  |  | 144.6 | 156.7 | 143.2 | 106.9 | 79.7 | top |  |
| 17 | Nightshade Armguards of the Bear (10223, suffix 1204) | 112.5 |  |  |  | 112.5 | 119.0 | 117.1 | 103.4 | 89.5 | top |  |
| 17 | Nightshade Armguards of the Beast (10223, suffix 990088) | 134.7 |  |  |  | 134.7 | 144.8 | 136.0 | 108.7 | 86.4 | top |  |
| 17 | Nightshade Armguards of the Monkey (10223, suffix 609) | 143.9 |  |  |  | 143.9 | 155.9 | 142.5 | 106.3 | 79.2 | top |  |
| 18 | Darkwater Bracers of the Bear (10800, suffix 1204) | 112.5 |  |  |  | 112.5 | 119.0 | 117.1 | 103.4 | 89.5 | top |  |
| 18 | Darkwater Bracers of the Monkey (10800, suffix 609) | 143.9 |  |  |  | 143.9 | 155.9 | 142.5 | 106.3 | 79.2 | top |  |
| 19 | Arena Bracers (18710) | 139.9 |  |  |  | 139.9 | 151.4 | 141.5 | 115.9 | 90.5 | top |  |
| 20 | Ragged Dark Iron Cuffs (282048) | 141.7 |  |  |  | 141.7 | 150.6 | 139.6 | 103.7 | 79.9 | top |  |
| 21 | Grand Armguards of the Beast (15188, suffix 990088) | 133.9 |  |  |  | 133.9 | 144.0 | 135.2 | 108.1 | 85.9 | top |  |
| 24 | War Painted Cuffs (277222) | 139.6 |  |  |  | 139.6 | 144.5 | 138.9 | 93.8 | 73.7 | top |  |
| 30 | Tattered Explorer's Cuffs (287039) | 129.4 |  |  |  | 129.4 | 137.2 | 134.7 | 119.9 | 102.8 | top |  |
| 34 | Wild Wristguards (275739) | 119.0 |  |  |  | 119.0 | 124.8 | 123.9 | 107.0 | 94.6 | top |  |
| 37 | Feralheart Wraps (226775) | 96.4 |  |  | 11.0 | 107.4 | 117.9 | 110.2 | 96.4 | 82.1 | set partner |  |
| 38 | Feralheart Bindings (226782) | 95.9 |  |  | 11.0 | 106.9 | 116.1 | 109.3 | 95.6 | 81.4 | set partner |  |
| 46 | Wildheart Bracers (16714) | 69.1 |  |  | 16.8 | 85.9 | 95.7 | 88.2 | 73.9 | 66.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Dreadmist Bracers (16703) | 69.4 |  |  | 7.6 | 77.1 | 88.8 | 81.6 | 75.3 | 63.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Devout Bracers (16697) | 56.9 |  |  | 7.6 | 64.5 | 72.9 | 67.5 | 61.3 | 51.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Magister's Bindings (16683) | 53.3 |  |  | 7.6 | 61.0 | 72.8 | 63.9 | 59.2 | 48.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (37 of 1150 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Raider Gloves (272099) | 333.1 |  |  |  | 333.1 | 363.3 | 330.9 | 238.8 | 178.0 | top |  |
| 2 | Feralheart Grips (226802) | 321.2 |  |  | 11.0 | 332.2 | 351.3 | 352.7 | 229.8 | 182.2 | top, current | yes |
| 3 | Raider Gloves (272100) | 284.6 |  |  |  | 284.6 | 310.0 | 282.6 | 203.4 | 151.9 | top, guide |  |
| 4 | Quickdraw Gloves (18377) | 273.5 |  |  |  | 273.5 | 293.7 | 282.6 | 179.7 | 137.9 | top |  |
| 5 | Timbermaw Brawlers (19049) | 246.6 |  |  |  | 246.6 | 265.6 | 249.6 | 189.8 | 153.3 | top, current |  |
| 6 | Plaguebat Fur Gloves (18744) | 244.2 |  |  |  | 244.2 | 261.4 | 241.3 | 168.7 | 125.4 | top |  |
| 7 | Slaghide Gauntlets of the Bear (13258, suffix 1219) | 193.4 |  |  |  | 193.4 | 203.4 | 201.9 | 175.7 | 152.1 | top |  |
| 7 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 239.7 |  |  |  | 239.7 | 258.0 | 239.8 | 182.6 | 139.5 | top |  |
| 7 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 241.3 |  |  |  | 241.3 | 259.8 | 240.7 | 181.0 | 137.4 | top, guide |  |
| 8 | Devilsaur Gauntlets (15063) | 167.7 |  |  | 63.7 | 231.4 | 254.6 | 251.6 | 234.8 | 205.1 | top |  |
| 9 | Shadowcraft Gloves (16712) | 221.4 |  |  | 15.7 | 237.1 | 254.3 | 236.7 | 181.1 | 144.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Feralheart Fists (226793) | 220.4 |  |  | 11.0 | 231.4 | 253.8 | 234.2 | 181.6 | 146.3 | top |  |
| 11 | Panic Hands (260211) | 233.2 |  |  |  | 233.2 | 251.9 | 235.6 | 182.0 | 144.4 | top |  |
| 12 | Gordok's Gloves (18368) | 195.7 |  |  |  | 195.7 | 230.0 | 211.1 | 174.7 | 130.5 | top |  |
| 13 | Adventurer's Gloves of the Beast (10260, suffix 990353) | 205.1 |  |  |  | 205.1 | 220.5 | 207.4 | 165.9 | 132.3 | top |  |
| 13 | Adventurer's Gloves of the Monkey (10260, suffix 621) | 209.0 |  |  |  | 209.0 | 226.0 | 207.0 | 155.1 | 116.1 | top |  |
| 14 | Supreme Gloves of the Beast (15438, suffix 990353) | 205.1 |  |  |  | 205.1 | 220.5 | 207.4 | 165.9 | 132.3 | top |  |
| 14 | Supreme Gloves of the Monkey (15438, suffix 621) | 209.0 |  |  |  | 209.0 | 226.0 | 207.0 | 155.1 | 116.1 | top |  |
| 15 | Mighty Gauntlets of the Bear (10149, suffix 1216) | 162.1 |  |  |  | 162.1 | 171.1 | 168.5 | 148.4 | 128.5 | top |  |
| 15 | Mighty Gauntlets of the Beast (10149, suffix 990373) | 194.8 |  |  |  | 194.8 | 209.3 | 197.2 | 159.1 | 127.1 | top |  |
| 15 | Mighty Gauntlets of the Monkey (10149, suffix 621) | 206.6 |  |  |  | 206.6 | 223.6 | 204.7 | 153.3 | 114.6 | top |  |
| 16 | Grand Gauntlets of the Monkey (15192, suffix 620) | 200.2 |  |  |  | 200.2 | 216.5 | 198.6 | 149.9 | 112.7 | top |  |
| 17 | Stonebark Gauntlets (18344) | 201.7 |  |  |  | 201.7 | 216.3 | 198.3 | 144.9 | 107.9 | top |  |
| 18 | Nightshade Gloves of the Monkey (10225, suffix 620) | 199.5 |  |  |  | 199.5 | 215.7 | 197.9 | 149.3 | 112.2 | top |  |
| 19 | Hivethrasher's Claws (275613) | 200.6 |  |  |  | 200.6 | 215.3 | 202.8 | 168.0 | 132.9 | top |  |
| 20 | Peerless Gloves of the Monkey (15429, suffix 620) | 198.7 |  |  |  | 198.7 | 214.9 | 197.1 | 148.7 | 111.7 | top |  |
| 21 | Cadaverous Gloves (14640) | 171.9 |  |  | 33.5 | 205.4 | 213.4 | 212.7 | 187.2 | 169.8 | top |  |
| 25 | Gargoyle Slashers (13957) | 176.1 |  |  |  | 176.1 | 200.1 | 196.2 | 179.8 | 147.3 | top |  |
| 33 | Stormshroud Gloves (21278) | 170.3 |  |  | 15.7 | 186.0 | 161.8 | 136.9 | 170.1 | 142.9 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 34 | Grimm's Packing Gloves (276395) | 184.7 |  |  |  | 184.7 | 154.6 | 128.5 | 167.2 | 142.2 | top |  |
| 38 | Skul's Fingerbone Claws (13395) | 168.4 |  |  |  | 168.4 | 179.6 | 176.0 | 152.1 | 134.1 | top |  |
| 46 | Dreadmist Wraps (16705) | 157.4 |  |  | 7.6 | 165.0 | 136.8 | 107.8 | 145.9 | 125.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Feralheart Hands (226777) | 133.3 |  |  | 11.0 | 144.4 | 157.5 | 148.1 | 129.1 | 109.6 | set partner |  |
| 54 | Feralheart Gauntlets (226784) | 127.1 |  |  | 11.0 | 138.1 | 149.4 | 140.9 | 122.2 | 103.7 | set partner |  |
| 79 | Wildheart Gloves (16717) | 83.7 |  |  | 16.8 | 100.5 | 105.4 | 99.4 | 81.3 | 71.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Magister's Gloves (16684) | 75.3 |  |  | 7.6 | 82.9 | 95.4 | 86.9 | 77.5 | 65.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Devout Gloves (16692) | 74.5 |  |  | 7.6 | 82.2 | 92.2 | 85.4 | 76.2 | 64.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (32 of 956 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifter's Belt (272396) | 292.2 |  |  |  | 292.2 | 318.7 | 290.9 | 208.6 | 156.8 | top, current | yes |
| 2 | Feralheart Waistguard (226797) | 288.2 |  |  | 11.0 | 299.2 | 317.9 | 301.2 | 218.3 | 174.0 | top, current |  |
| 3 | Veilpiercer Girdle (280070) | 250.6 |  |  |  | 250.6 | 264.0 | 247.1 | 159.6 | 118.8 | top |  |
| 4 | Feralheart Girdle (226789) | 248.7 |  |  | 11.0 | 259.7 | 253.3 | 219.7 | 206.8 | 171.0 | top, guide |  |
| 5 | Belt of the Trickster (22325) | 235.4 |  |  |  | 235.4 | 256.6 | 229.8 | 158.0 | 111.4 | top |  |
| 6 | Vosh'gajin's Strand (13962) | 222.9 |  |  |  | 222.9 | 246.4 | 255.0 | 165.5 | 124.0 | top |  |
| 7 | Might of the Timbermaw (19044) | 235.6 |  |  |  | 235.6 | 254.7 | 239.0 | 181.5 | 146.3 | top |  |
| 8 | Dinosaur Hide Belt (287040) | 232.6 |  |  |  | 232.6 | 251.0 | 234.6 | 184.3 | 142.5 | top, guide |  |
| 9 | Frostbite Girdle (14502) | 227.9 |  |  |  | 227.9 | 247.3 | 227.3 | 172.3 | 130.5 | top |  |
| 10 | Serpentine Sash (13118) | 227.4 |  |  |  | 227.4 | 246.7 | 228.7 | 175.3 | 136.2 | top |  |
| 11 | Shadowcraft Belt (16713) | 212.0 |  |  | 15.7 | 227.7 | 244.9 | 227.6 | 174.0 | 138.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Cadaverous Belt (14636) | 192.5 |  |  | 33.5 | 225.9 | 236.9 | 243.0 | 199.1 | 176.8 | top |  |
| 13 | Frostwolf Leather Belt (19089) | 215.9 |  |  |  | 215.9 | 233.0 | 219.3 | 174.9 | 140.3 | top |  |
| 14 | Nagmara's Whipping Belt (11866) | 221.9 |  |  |  | 221.9 | 231.2 | 223.8 | 155.3 | 125.6 | top |  |
| 15 | Girdle of Beastial Fury (11686) | 211.9 |  |  |  | 211.9 | 221.4 | 217.8 | 161.9 | 138.9 | top |  |
| 16 | Adventurer's Belt of the Bear (10259, suffix 1216) | 155.8 |  |  |  | 155.8 | 164.9 | 162.5 | 143.7 | 124.5 | top |  |
| 16 | Adventurer's Belt of the Monkey (10259, suffix 621) | 200.3 |  |  |  | 200.3 | 217.4 | 198.6 | 148.5 | 110.6 | top |  |
| 17 | Cloudrunner Girdle (13252) | 203.4 |  |  |  | 203.4 | 216.6 | 202.9 | 142.6 | 112.2 | top, guide |  |
| 18 | Supreme Sash of the Bear (15434, suffix 1216) | 155.0 |  |  |  | 155.0 | 164.1 | 161.7 | 143.1 | 124.0 | top |  |
| 18 | Supreme Sash of the Monkey (15434, suffix 621) | 199.6 |  |  |  | 199.6 | 216.6 | 197.9 | 148.0 | 110.1 | top |  |
| 19 | Wicked Leather Belt (15088) | 198.8 |  |  |  | 198.8 | 215.9 | 197.1 | 147.4 | 109.6 | top |  |
| 20 | Hivethrasher's Girdle (275614) | 196.6 |  |  |  | 196.6 | 212.0 | 199.5 | 166.4 | 131.5 | top, guide |  |
| 21 | Flamescarred Girdle (13526) | 210.8 |  |  |  | 210.8 | 211.7 | 209.7 | 156.8 | 134.2 | top |  |
| 22 | Defiler's Leather Girdle (20190) | 173.2 |  |  | 13.1 | 186.3 | 209.2 | 207.7 | 188.2 | 159.3 | top |  |
| 32 | Feralheart Sash (226772) | 144.5 |  |  | 11.0 | 155.5 | 185.4 | 174.5 | 161.1 | 129.6 | top |  |
| 34 | Elderwild Waistcord (279252) | 172.9 |  |  |  | 172.9 | 183.0 | 177.6 | 159.2 | 132.4 | top |  |
| 37 | Defiler's Lizardhide Girdle (20171) | 138.7 |  |  | 10.9 | 149.6 | 179.9 | 168.8 | 153.6 | 123.3 | set partner |  |
| 50 | Feralheart Cord (226780) | 130.4 |  |  | 11.0 | 141.5 | 155.0 | 145.4 | 127.7 | 107.9 | set partner |  |
| 60 | Wildheart Belt (16716) | 111.3 |  |  | 16.8 | 128.1 | 142.6 | 131.7 | 115.4 | 98.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Dreadmist Belt (16702) | 79.4 |  |  | 7.6 | 87.0 | 101.0 | 91.6 | 84.0 | 69.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Magister's Belt (16685) | 63.7 |  |  | 7.6 | 71.3 | 87.7 | 75.7 | 67.7 | 56.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Devout Belt (16696) | 54.6 |  |  | 7.6 | 62.3 | 76.4 | 65.9 | 57.2 | 48.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (38 of 1292 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Leather Pants (22740) | 432.1 |  |  |  | 432.1 | 483.7 | 445.7 | 348.4 | 257.6 | top | yes |
| 2 | Feralheart Legguards (226799) | 414.6 |  |  | 11.0 | 425.6 | 451.7 | 431.5 | 326.1 | 263.8 | top, current |  |
| 3 | Warstrife Leggings (11821) | 370.6 |  |  |  | 370.6 | 392.5 | 391.6 | 263.8 | 207.4 | top, guide |  |
| 4 | Plaguehound Leggings (18736) | 387.1 |  |  |  | 387.1 | 374.1 | 315.9 | 261.7 | 194.8 | top |  |
| 5 | Outrider's Lizardhide Pants (22741) | 349.8 |  |  |  | 349.8 | 386.1 | 362.5 | 296.6 | 245.9 | top, guide |  |
| 6 | Leggings of Freedom and Sorrow (270115) | 339.1 |  |  |  | 339.1 | 360.9 | 334.3 | 225.5 | 167.0 | top |  |
| 7 | Shadowcraft Pants (16709) | 313.7 |  |  | 15.7 | 329.4 | 355.1 | 323.3 | 235.2 | 175.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Warbear Woolies (15065) | 324.6 |  |  |  | 324.6 | 349.4 | 328.8 | 250.8 | 203.2 | top, current |  |
| 9 | Blademaster Leggings (12963) | 334.1 |  |  |  | 334.1 | 319.0 | 325.5 | 259.6 | 212.6 | top |  |
| 10 | Cured Staghide Leggings (276339) | 309.4 |  |  |  | 309.4 | 327.3 | 303.3 | 195.3 | 143.3 | top |  |
| 11 | Feralheart Trousers (226791) | 287.4 |  |  | 11.0 | 298.5 | 324.5 | 304.4 | 247.0 | 204.1 | top |  |
| 12 | Devilsaur Leggings (15062) | 234.2 |  |  | 63.7 | 297.9 | 323.9 | 320.5 | 293.7 | 257.4 | top |  |
| 13 | Cadaverous Leggings (14638) | 270.8 |  |  | 33.5 | 304.3 | 319.0 | 323.9 | 269.4 | 237.6 | top |  |
| 14 | Defias Enforcer's Legguards (276746) | 318.1 |  |  |  | 318.1 | 288.7 | 246.2 | 213.0 | 169.8 | top, unvalued: set not in the sim |  |
| 15 | Adventurer's Legguards of the Bear (10262, suffix 1233) | 231.2 |  |  |  | 231.2 | 243.7 | 240.1 | 210.7 | 182.7 | top |  |
| 15 | Adventurer's Legguards of the Beast (10262, suffix 990574) | 273.8 |  |  |  | 273.8 | 293.5 | 276.9 | 222.8 | 178.6 | top |  |
| 15 | Adventurer's Legguards of the Monkey (10262, suffix 638) | 294.0 |  |  |  | 294.0 | 317.7 | 291.6 | 220.1 | 165.6 | top |  |
| 16 | Mighty Leggings of the Bandit (10152, suffix 990576) | 264.9 |  |  |  | 264.9 | 283.3 | 269.0 | 219.8 | 178.6 | top |  |
| 16 | Mighty Leggings of the Beast (10152, suffix 990574) | 272.3 |  |  |  | 272.3 | 292.0 | 275.4 | 221.6 | 177.6 | top |  |
| 16 | Mighty Leggings of the Monkey (10152, suffix 635) | 282.8 |  |  |  | 282.8 | 305.2 | 280.4 | 211.7 | 159.6 | top |  |
| 17 | Supreme Leggings of the Bandit (15440, suffix 990576) | 264.9 |  |  |  | 264.9 | 283.3 | 269.0 | 219.8 | 178.6 | top |  |
| 17 | Supreme Leggings of the Beast (15440, suffix 990574) | 272.3 |  |  |  | 272.3 | 292.0 | 275.4 | 221.6 | 177.6 | top |  |
| 17 | Supreme Leggings of the Monkey (15440, suffix 635) | 282.8 |  |  |  | 282.8 | 305.2 | 280.4 | 211.7 | 159.6 | top |  |
| 18 | Nightshade Leggings of the Beast (10227, suffix 990574) | 270.7 |  |  |  | 270.7 | 290.4 | 273.8 | 220.4 | 176.6 | top |  |
| 18 | Nightshade Leggings of the Monkey (10227, suffix 635) | 281.2 |  |  |  | 281.2 | 303.7 | 278.9 | 210.6 | 158.6 | top |  |
| 19 | Grand Legguards of the Beast (15194, suffix 990574) | 269.1 |  |  |  | 269.1 | 288.9 | 272.3 | 219.2 | 175.6 | top |  |
| 19 | Grand Legguards of the Monkey (15194, suffix 635) | 279.7 |  |  |  | 279.7 | 302.1 | 277.3 | 209.4 | 157.6 | top |  |
| 20 | Unbridled Leggings (18298) | 284.9 |  |  |  | 284.9 | 296.4 | 287.7 | 209.9 | 172.4 | top |  |
| 21 | Peerless Leggings of the Beast (15431, suffix 990542) | 260.5 |  |  |  | 260.5 | 279.5 | 263.1 | 210.8 | 168.3 | top |  |
| 21 | Peerless Leggings of the Monkey (15431, suffix 632) | 267.7 |  |  |  | 267.7 | 288.9 | 265.4 | 200.4 | 151.1 | top |  |
| 27 | Stormshroud Pants (15057) | 201.9 |  |  | 15.7 | 217.6 | 253.5 | 264.2 | 206.1 | 159.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 31 | Elderwild Pants (279254) | 246.1 |  |  |  | 246.1 | 258.8 | 251.4 | 222.6 | 185.5 | top |  |
| 46 | Wildheart Kilt (16719) | 204.0 |  |  | 16.8 | 220.8 | 238.0 | 228.1 | 198.5 | 172.8 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Feralheart Pants (226787) | 188.8 |  |  | 11.0 | 199.8 | 216.4 | 203.8 | 176.3 | 148.7 | set partner |  |
| 60 | Feralheart Kilt (226779) | 183.5 |  |  | 11.0 | 194.6 | 210.2 | 198.3 | 170.3 | 144.3 | set partner |  |
| 78 | Magister's Leggings (16687) | 167.6 |  |  | 7.6 | 175.2 | 154.1 | 124.4 | 153.3 | 131.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Leggings (16699) | 123.0 |  |  | 7.6 | 130.6 | 146.6 | 136.5 | 123.1 | 103.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Devout Skirt (16694) | 110.3 |  |  | 7.6 | 118.0 | 133.0 | 122.9 | 109.5 | 91.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (33 of 1089 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drudge Boots (21532) | 328.7 |  |  |  | 328.7 | 352.7 | 330.6 | 256.9 | 203.1 | top, current | yes |
| 2 | Feralheart Treads (226803) | 296.5 |  |  | 11.0 | 307.5 | 328.2 | 314.0 | 254.6 | 209.1 | top, guide |  |
| 3 | Ash Covered Boots (18716) | 294.9 |  |  |  | 294.9 | 314.9 | 310.7 | 197.2 | 146.6 | top, guide |  |
| 4 | Boots of Ferocity (22472) | 274.4 |  |  |  | 274.4 | 290.4 | 274.9 | 194.6 | 154.0 | top, guide |  |
| 5 | Shadowcraft Boots (16711) | 263.0 |  |  | 15.7 | 278.7 | 287.0 | 254.4 | 196.3 | 148.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Defiler's Leather Boots (20186) | 253.6 |  |  | 13.1 | 266.7 | 285.1 | 269.0 | 213.9 | 172.3 | top |  |
| 7 | Dunestalker's Boots (20715) | 262.1 |  |  |  | 262.1 | 283.0 | 259.9 | 188.9 | 143.5 | top |  |
| 8 | Dawn Treaders (19052) | 260.7 |  |  |  | 260.7 | 281.9 | 262.9 | 205.8 | 161.6 | top |  |
| 9 | Mongoose Boots (18506) | 259.0 |  |  |  | 259.0 | 280.9 | 252.6 | 174.4 | 124.4 | top |  |
| 10 | Feralheart Walkers (226794) | 241.9 |  |  | 11.0 | 252.9 | 277.1 | 256.8 | 203.6 | 165.4 | top |  |
| 11 | Swiftwalker Boots (12553) | 251.4 |  |  |  | 251.4 | 272.1 | 246.8 | 173.0 | 126.9 | top |  |
| 12 | Defiler's Lizardhide Boots (20167) | 231.9 |  |  | 10.9 | 242.8 | 263.1 | 247.6 | 202.2 | 165.6 | top |  |
| 13 | Hivethrasher's Boots (275615) | 236.2 |  |  |  | 236.2 | 255.2 | 231.3 | 164.1 | 119.4 | top |  |
| 14 | Cadaverous Walkers (14641) | 205.1 |  |  | 33.5 | 238.6 | 250.4 | 246.7 | 222.2 | 194.8 | top, guide |  |
| 15 | Apprentice's Protective Treads (280078) | 218.6 |  |  |  | 218.6 | 249.4 | 232.4 | 190.5 | 142.2 | top |  |
| 16 | Potent Treads (279906) | 232.4 |  |  |  | 232.4 | 248.1 | 236.3 | 173.1 | 142.1 | top |  |
| 17 | Coal Miner Boots (18043) | 232.6 |  |  |  | 232.6 | 241.4 | 236.4 | 184.1 | 155.1 | top |  |
| 18 | Shadefiend Boots (11675) | 222.2 |  |  |  | 222.2 | 238.7 | 223.9 | 174.9 | 139.3 | top |  |
| 19 | Swiftfoot Treads (15861) | 218.9 |  |  |  | 218.9 | 236.1 | 217.6 | 163.4 | 124.7 | top |  |
| 20 | Supreme Shoes of the Beast (15435, suffix 990353) | 212.9 |  |  |  | 212.9 | 228.3 | 215.0 | 171.8 | 137.4 | top |  |
| 20 | Supreme Shoes of the Monkey (15435, suffix 621) | 216.8 |  |  |  | 216.8 | 233.7 | 214.6 | 161.0 | 121.1 | top |  |
| 21 | Adventurer's Boots of the Bear (10257, suffix 1216) | 171.5 |  |  |  | 171.5 | 180.4 | 177.6 | 155.5 | 134.5 | top |  |
| 23 | Defiler's Leather Boots (20189) | 215.7 |  |  |  | 215.7 | 231.5 | 216.8 | 168.2 | 132.3 | top |  |
| 24 | Mighty Boots of the Bear (10146, suffix 1216) | 169.9 |  |  |  | 169.9 | 178.9 | 176.1 | 154.4 | 133.5 | top |  |
| 38 | Pads of the Dread Wolf (13210) | 189.6 |  |  |  | 189.6 | 199.6 | 197.4 | 172.3 | 150.7 | top |  |
| 42 | Defias Enforcer's Prowlers (287021) | 176.3 |  |  |  | 176.3 | 186.3 | 183.2 | 161.8 | 139.6 | top, unvalued: set not in the sim |  |
| 49 | Feralheart Galoshes (226774) | 149.1 |  |  | 11.0 | 160.1 | 175.0 | 163.9 | 141.5 | 120.1 | set partner |  |
| 51 | Feralheart Sandals (226781) | 146.0 |  |  | 11.0 | 157.0 | 169.8 | 159.9 | 138.0 | 116.8 | set partner |  |
| 54 | Wildheart Boots (16715) | 131.7 |  |  | 16.8 | 148.5 | 158.4 | 150.6 | 131.0 | 112.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Dreadmist Sandals (16704) | 115.8 |  |  | 7.6 | 123.5 | 136.2 | 129.3 | 119.3 | 99.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Devout Sandals (16691) | 83.1 |  |  | 7.6 | 90.7 | 101.2 | 94.1 | 84.0 | 70.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Magister's Boots (16682) | 76.4 |  |  | 7.6 | 84.0 | 95.9 | 87.5 | 77.0 | 65.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Stormcloth Boots (10039) | 76.8 |  |  |  | 76.8 | 81.7 | 79.4 | 71.8 | 59.8 | unvalued: set not in the sim |  |

## finger (41 of 976 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Vigilance (275984) | 251.8 |  |  |  | 251.8 | 195.5 | 238.6 | 189.7 | 162.1 | top, guide | yes |
| 2 | Watcher's Signet of Vigilance (275980) | 243.7 |  |  |  | 243.7 | 186.5 | 229.8 | 180.9 | 155.0 | top, current | yes |
| 3 | Tracker's Signet of Vigilance (275975) | 227.1 |  |  |  | 227.1 | 168.6 | 212.9 | 169.6 | 146.4 | top, current |  |
| 4 | Initiate's Signet of Vigilance (275971) | 202.4 |  |  |  | 202.4 | 141.8 | 187.2 | 149.5 | 130.8 | top |  |
| 5 | Cutthroat's Signet (272408) | 174.2 |  |  |  | 174.2 | 149.3 | 111.1 | 122.9 | 92.6 | top, current |  |
| 6 | Warden's Signet of Ferocity (275981) | 156.0 |  |  |  | 156.0 | 126.3 | 103.9 | 146.2 | 130.7 | top |  |
| 7 | Myrmidon's Signet (2246) | 132.6 |  |  |  | 132.6 | 149.0 | 140.0 | 119.1 | 95.5 | top |  |
| 8 | Don Julio's Band (19325) | 139.7 |  |  |  | 139.7 | 122.9 | 98.9 | 148.6 | 123.0 | top, guide |  |
| 9 | Watcher's Signet of Ferocity (275976) | 147.7 |  |  |  | 147.7 | 117.1 | 94.7 | 137.6 | 122.9 | top |  |
| 10 | Drakeclaw Band of Eluding (10795, suffix 1769) | 130.8 |  |  |  | 130.8 | 141.2 | 146.1 | 59.1 | 35.3 | top |  |
| 11 | Ring of Awareness (272409) | 136.1 |  |  |  | 136.1 | 143.9 | 138.8 | 85.2 | 66.6 | top, guide |  |
| 12 | Innervating Band (18701) | 120.1 |  |  |  | 120.1 | 136.5 | 118.9 | 81.2 | 52.9 | top |  |
| 13 | Legionnaire's Band (19510) | 121.2 |  |  |  | 121.2 | 136.3 | 124.6 | 93.1 | 71.2 | top |  |
| 14 | Ezra's Seal of Authenticity (276396) | 120.4 |  |  |  | 120.4 | 130.5 | 135.8 | 94.1 | 76.9 | top |  |
| 15 | Tracker's Signet of Ferocity (275972) | 133.3 |  |  |  | 133.3 | 101.2 | 78.7 | 122.5 | 109.4 | top |  |
| 16 | Band of the Steadfast Hero (22331) | 124.5 |  |  |  | 124.5 | 133.0 | 128.4 | 86.5 | 68.6 | top, guide |  |
| 17 | Magma Forged Band (22255) | 111.3 |  |  |  | 111.3 | 125.8 | 112.5 | 80.1 | 57.6 | top |  |
| 18 | Initiate's Signet of Ferocity (275968) | 125.1 |  |  |  | 125.1 | 92.0 | 69.6 | 113.8 | 101.6 | top |  |
| 19 | Opal Ring of the Monkey (11980, suffix 614) | 105.7 |  |  |  | 105.7 | 120.0 | 106.4 | 78.8 | 54.5 | top |  |
| 20 | Tarnished Elven Ring (18500) | 119.7 |  |  |  | 119.7 | 87.6 | 55.0 | 76.7 | 58.5 | top |  |
| 21 | Prismatic Band of Eluding (12017, suffix 1773) | 101.9 |  |  |  | 101.9 | 112.6 | 118.4 | 51.6 | 31.1 | top |  |
| 21 | Prismatic Band of the Monkey (12017, suffix 612) | 101.7 |  |  |  | 101.7 | 115.5 | 102.0 | 74.4 | 50.9 | top |  |
| 22 | Venomvessel Ring (280015) | 114.1 |  |  |  | 114.1 | 75.7 | 49.9 | 101.8 | 88.3 | top |  |
| 23 | Band of Flesh (13373) | 101.6 |  |  |  | 101.6 | 113.5 | 108.8 | 98.0 | 80.1 | top, guide |  |
| 24 | Jungle Ring of Eluding (12016, suffix 1770) | 96.3 |  |  |  | 96.3 | 106.2 | 113.1 | 48.8 | 29.7 | top |  |
| 25 | Wrex's Pinky Ring (276734) | 97.7 |  |  |  | 97.7 | 111.0 | 97.7 | 70.0 | 47.4 | top |  |
| 27 | Naglering (11669) | 93.5 | 9.7 |  |  | 103.2 | 109.2 | 105.8 | 75.1 | 60.0 | guide |  |
| 31 | Blackstone Ring (17713) | 109.0 |  |  |  | 109.0 | 73.9 | 52.1 | 96.3 | 87.3 | top |  |
| 32 | Dark Iron Ring of Eluding (11945, suffix 1766) | 90.7 |  |  |  | 90.7 | 99.8 | 107.8 | 46.1 | 28.3 | top |  |
| 33 | Arctic Ring of Eluding (12014, suffix 1766) | 90.7 |  |  |  | 90.7 | 99.8 | 107.8 | 46.1 | 28.3 | top |  |
| 34 | Swamp Ring of Eluding (12015, suffix 1767) | 90.7 |  |  |  | 90.7 | 99.8 | 107.8 | 46.1 | 28.3 | top |  |
| 35 | Ring of Demonic Potency (18315) | 100.5 |  |  |  | 100.5 | 106.5 | 101.4 | 61.7 | 45.5 | guide |  |
| 43 | Warden's Signet of Brilliance (275982) | 72.2 |  |  |  | 72.2 | 95.3 | 92.4 | 96.7 | 73.6 | top |  |
| 47 | Ouroboros Ring (260216) | 85.3 |  |  |  | 85.3 | 93.8 | 93.7 | 87.6 | 75.2 | top, guide |  |
| 48 | Band of the Ogre King (18522) | 84.2 |  |  |  | 84.2 | 93.7 | 93.2 | 89.0 | 78.4 | top |  |
| 49 | Painweaver Band (13098) | 69.9 |  |  |  | 69.9 | 92.3 | 90.3 | 93.2 | 72.6 | top |  |
| 50 | Insurgent's Band (272064) | 82.2 |  |  |  | 82.2 | 92.0 | 90.2 | 88.1 | 75.1 | top |  |
| 61 | Thrall's Resolve (12544) | 67.6 |  |  |  | 67.6 | 72.9 | 74.3 | 66.4 | 57.9 | guide |  |
| 67 | Ring of Protection (15855) | 61.8 |  |  |  | 61.8 | 67.0 | 67.4 | 61.4 | 51.3 | guide |  |
| 73 | Signet of the Soulless Rider (284102) | 63.9 |  |  |  | 63.9 | 46.6 | 37.3 | 56.4 | 54.2 | unvalued: set not in the sim |  |
| 140 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (64 of 106 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 325.2 |  |  | 325.2 | 325.2 | 325.2 | 325.2 | 325.2 | top, current | yes |
| 2 | Adaptive Combat Assistant (272437) | 121.7 | 99.9 |  |  | 221.5 | 148.3 | 203.3 | 199.3 | 195.2 | top, guide | yes |
| 3 | Everlook Delivery Bot (274760) | 0.0 | 186.5 |  |  | 186.5 | 186.5 | 186.5 | 186.5 | 186.5 | top |  |
| 4 | Flamebreak Talisman (280071) | 36.2 | 113.2 |  |  | 149.5 | 145.1 | 148.7 | 141.7 | 143.1 | top |  |
| 5 | Everlook Pathcarver (274759) | 1.1 | 144.2 |  |  | 145.3 | 144.2 | 145.0 | 144.2 | 144.2 | top |  |
| 6 | Frostwolf Insignia Rank 6 (17909) | 103.0 |  |  |  | 103.0 | 110.2 | 141.1 | 53.1 | 37.3 | top, guide: unmodelled use |  |
| 7 | Blackhand's Breadth (13965) | 21.1 | 81.9 |  |  | 102.9 | 119.6 | 118.5 | 123.0 | 109.6 | top |  |
| 8 | Defender's Grip Stabilizer (272440) | 112.1 |  |  |  | 112.1 | 113.8 | 107.4 | 33.3 | 18.2 | top, guide |  |
| 9 | Heart of Wyrmthalak (22321) | 27.7 | 76.4 |  |  | 104.1 | 100.8 | 103.5 | 98.2 | 99.2 | top, guide |  |
| 10 | Darkmoon Card: Heroism (19287) | 0.0 | 101.5 |  |  | 101.5 | 101.5 | 101.5 | 101.5 | 101.5 | top, current |  |
| 11 | Smokey's Lighter (13171) | 0.0 | 94.0 |  |  | 94.0 | 94.0 | 94.0 | 94.0 | 94.0 | top |  |
| 12 | Linken's Boomerang (11905) | 0.0 | 76.9 |  |  | 76.9 | 76.9 | 76.9 | 76.9 | 76.9 | top |  |
| 13 | Darkmoon Card: Maelstrom (19289) | 0.0 | 76.4 |  |  | 76.4 | 76.4 | 76.4 | 76.4 | 76.4 | top, current |  |
| 14 | Smotts' Compass (4130) | 51.5 |  |  |  | 51.5 | 55.1 | 70.6 | 26.6 | 18.7 | top |  |
| 15 | Mark of Tyranny (13966) | 51.5 |  |  |  | 51.5 | 55.1 | 70.6 | 26.6 | 18.7 | top, guide |  |
| 16 | Frostwolf Insignia Rank 3 (17906) | 51.5 |  |  |  | 51.5 | 55.1 | 70.6 | 26.6 | 18.7 | top, unvalued: unmodelled use |  |
| 17 | Frostwolf Insignia Rank 4 (17907) | 51.5 |  |  |  | 51.5 | 55.1 | 70.6 | 26.6 | 18.7 | top, unvalued: unmodelled use |  |
| 18 | Frostwolf Insignia Rank 5 (17908) | 51.5 |  |  |  | 51.5 | 55.1 | 70.6 | 26.6 | 18.7 | top, unvalued: unmodelled use |  |
| 19 | Arena Grand Master (19024) | 51.5 |  |  |  | 51.5 | 55.1 | 70.6 | 26.6 | 18.7 | top, unvalued: unmodelled use |  |
| 20 | The Lion Horn of Stormwind (14557) | 69.0 |  |  |  | 69.0 | 70.0 | 66.1 | 20.5 | 11.2 | top, guide |  |
| 21 | Golden Banana (270226) | 0.0 | 64.7 |  |  | 64.7 | 64.7 | 64.7 | 64.7 | 64.7 | top |  |
| 22 | Smolderweb's Eye (13213) | 64.0 |  |  |  | 64.0 | 23.7 | 2.0 | 48.9 | 44.7 | top |  |
| 23 | Rune of the Guard Captain (19120) | 59.5 |  |  |  | 59.5 | 32.7 | 18.2 | 49.0 | 46.1 | top |  |
| 24 | Scalding Flamehoof (280074) | 47.9 |  |  |  | 47.9 | 56.4 | 50.1 | 38.6 | 29.4 | top |  |
| 25 | Eye of the Beast (13968) | 21.1 | 13.9 |  |  | 35.0 | 51.7 | 50.6 | 55.0 | 41.7 | top |  |
| 26 | Defiler's Talisman (20072) | 48.1 |  |  |  | 48.1 | 54.3 | 52.3 | 52.5 | 42.9 | top, guide: unmodelled use |  |
| 27 | Shen'dralar Relic (277559) | 51.4 |  |  |  | 51.4 | 53.9 | 54.1 | 51.1 | 44.4 | top |  |
| 28 | Relentless Raider's Seal (272060) | 48.8 |  |  |  | 48.8 | 52.8 | 52.1 | 50.5 | 42.7 | top |  |
| 29 | Fingerbreaker Stamp (276743) | 51.8 |  |  |  | 51.8 | 52.5 | 49.6 | 15.4 | 8.4 | top |  |
| 30 | Bolt's Charged Eyeball (280032) | 0.0 | 48.2 |  |  | 48.2 | 48.2 | 48.2 | 48.2 | 48.2 | top, guide |  |
| 31 | Force of Will (11810) | 34.5 | 12.1 |  |  | 46.6 | 47.1 | 45.1 | 22.3 | 17.7 | guide |  |
| 32 | Defiler's Talisman (21115) | 40.1 |  |  |  | 40.1 | 45.3 | 43.6 | 43.8 | 35.7 | unvalued: unmodelled use |  |
| 36 | Hyper-Radiant Flame Reflector (18638) | 38.4 |  |  |  | 38.4 | 33.7 | 37.5 | 30.1 | 31.6 | unvalued: unmodelled use |  |
| 42 | Cannonball Runner (13382) | 31.9 |  |  |  | 31.9 | 11.8 | 0.9 | 24.4 | 22.3 | guide: unmodelled use |  |
| 46 | Mark of the Chosen (17774) | 0.0 | 26.7 |  |  | 26.7 | 26.7 | 26.7 | 26.7 | 26.7 | guide |  |
| 47 | Vigilance Charm (18370) | 22.9 |  |  |  | 22.9 | 24.9 | 26.1 | 22.9 | 22.9 | guide |  |
| 51 | Hand of Justice (11815) | 12.7 | 2.0 |  |  | 14.8 | 15.8 | 16.5 | 14.7 | 14.7 | guide |  |
| 58 | Heart of Noxxion (17744) | 0.7 |  |  |  | 0.7 | 0.0 | 0.5 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 67 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 68 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 103 | Ankh of Life (1713) | -0.1 |  |  |  | -0.1 | -0.1 | -0.1 | -0.1 | -0.1 | unvalued: unmodelled use |  |

## mainhand (46 of 871 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Unstoppable Force (19323) | 151.5 |  | 89.0 |  | 240.6 | 286.3 | 283.3 | 286.9 | 246.4 | top, top two-hand, guide: unmodelled chance on hit | yes |
| 2 | Hammer of Thundering Hooves (280018) | 144.3 |  | 49.5 |  | 193.8 | 224.0 | 222.8 | 220.0 | 192.9 | top, top two-hand |  |
| 3 | Unyielding Maul (18531) | 196.3 |  |  |  | 196.3 | 206.2 | 201.3 | 129.1 | 99.6 | top, top two-hand, current |  |
| 4 | Crystal Spiked Maul (20696) | 78.8 |  | 39.3 |  | 118.1 | 154.7 | 154.3 | 158.1 | 131.4 | top, top two-hand, current |  |
| 5 | Slavedriver's Cane (13372) | 114.6 |  | 18.2 |  | 132.8 | 144.7 | 146.1 | 137.1 | 127.3 | top, top two-hand |  |
| 6 | Scarlet Bonebreaker (276403) | 115.4 |  | 16.0 |  | 131.4 | 145.3 | 142.6 | 139.8 | 121.2 | top, top two-hand |  |
| 7 | Advisor's Gnarled Staff (19566) | 85.2 |  | 29.1 |  | 114.3 | 133.3 | 123.8 | 123.6 | 105.6 | top, top two-hand |  |
| 8 | Twig of the World Tree (13047) | 116.2 |  | -8.7 |  | 107.4 | 121.0 | 119.1 | 115.1 | 98.1 | top, top two-hand |  |
| 9 | Fist of Omokk (13167) | 114.6 |  | -8.4 |  | 106.2 | 118.1 | 119.5 | 110.5 | 100.7 | top, top two-hand |  |
| 10 | Impervious Giant (11921) | 172.6 |  | -82.2 |  | 90.4 | 84.8 | 58.6 | 111.5 | 72.2 | top, top two-hand, guide |  |
| 11 | Pylon Poker (287046) | 120.9 |  | -16.5 |  | 104.5 | 69.3 | 50.4 | 89.5 | 85.2 | top, top two-hand |  |
| 12 | Bonecrusher (18420) | 80.7 |  | -8.0 |  | 72.7 | 94.6 | 96.4 | 92.6 | 79.2 | top, top two-hand |  |
| 13 | Taran Icebreaker (2915) | 56.1 | 22.7 | 9.2 |  | 88.0 | 95.3 | 92.9 | 93.2 | 81.9 | top, top two-hand |  |
| 14 | Brutehammer of the Monkey (15267, suffix 635) | 172.9 |  | -106.8 |  | 66.1 | 89.6 | 67.3 | 22.1 | -17.6 | top |  |
| 15 | Lavastone Hammer (22208) | 90.7 |  | -19.5 |  | 71.2 | 88.6 | 82.6 | 77.7 | 65.4 | top |  |
| 16 | Fierce Mauler of the Monkey (15266, suffix 635) | 172.9 |  | -116.4 |  | 56.6 | 80.1 | 57.7 | 12.6 | -27.1 | top |  |
| 17 | Ironbark Staff (20220) | 152.0 |  | -129.9 |  | 22.2 | 75.5 | 66.2 | 67.6 | 22.9 | top |  |
| 18 | Manual Crowd Pummeler (9449) | 64.7 | 463.1 | -463.4 |  | 64.4 | 71.5 | 68.0 | 50.2 | 43.2 | top, guide |  |
| 19 | Hammer of the Titans (12796) | 34.4 |  | 32.1 |  | 66.5 | 69.4 | 71.2 | 66.4 | 66.4 | top, unvalued: unmodelled chance on hit |  |
| 20 | Wild Malleus (260215) | 139.4 |  | -92.3 |  | 47.1 | 64.6 | 52.3 | 20.5 | -4.6 | top |  |
| 21 | Enchanted Battlehammer (12776) | 127.5 |  | -64.4 |  | 63.1 | -17.0 | -60.7 | 33.3 | 24.9 | top |  |
| 22 | Gruklash's Basher (282070) | 93.3 |  | -50.1 |  | 43.2 | 53.5 | 53.4 | 47.9 | 37.4 | top |  |
| 23 | Seeping Willow (12969) | 0.0 | 19.6 | 19.5 |  | 39.1 | 39.1 | 39.1 | 39.1 | 39.1 | top |  |
| 26 | Greenhammer (279261) | 156.6 |  | -127.6 |  | 29.0 | 1.5 | -30.9 | -3.9 | -29.0 | top one-hand, guide |  |
| 30 | Malown's Slam (13393) | 0.0 |  | 7.2 |  | 7.2 | 7.2 | 7.2 | 7.2 | 7.2 | unvalued: unmodelled chance on hit |  |
| 46 | Dark Iron Pulverizer (11608) | 0.0 |  | -65.1 |  | -65.1 | -65.1 | -65.1 | -65.1 | -65.1 | unvalued: unmodelled chance on hit |  |
| 48 | Enchanted Azsharite Felbane Staff (10698) | 42.5 |  | -126.5 |  | -84.0 | -80.4 | -78.2 | -84.1 | -84.2 | unvalued: unmodelled use |  |
| 53 | Bagh Nakh (250618) | 92.8 |  | -204.6 |  | -111.8 | -99.0 | -113.8 | -146.6 | -168.8 | top one-hand |  |
| 54 | Ironfoe (11684) | 0.0 | 92.9 | -194.1 |  | -101.2 | -101.2 | -101.2 | -101.2 | -101.2 | top one-hand |  |
| 56 | Darkspear Skirmisher's Bludgeon (272091) | 63.8 |  | -174.0 |  | -110.2 | -102.5 | -104.1 | -105.4 | -115.9 | top one-hand |  |
| 58 | Spire of the Stoneshaper (12532) | 93.2 |  | -222.1 |  | -128.9 | -107.3 | -117.4 | -119.5 | -137.0 | unvalued: unmodelled use |  |
| 60 | Princess Theradras' Scepter (17766) | 0.0 |  | -111.3 |  | -111.3 | -111.3 | -111.3 | -111.3 | -111.3 | unvalued: unmodelled chance on hit |  |
| 62 | Mass of McGowan (13006) | 63.0 |  | -187.8 |  | -124.8 | -117.7 | -118.2 | -121.2 | -129.3 | top one-hand |  |
| 67 | Timeworn Mace (18376) | 68.7 |  | -207.6 |  | -138.8 | -131.6 | -132.0 | -136.1 | -145.9 | top one-hand |  |
| 69 | The Judge's Gavel (12528) | 0.0 |  | -133.1 |  | -133.1 | -133.1 | -133.1 | -133.1 | -133.1 | unvalued: unmodelled chance on hit |  |
| 70 | Willey's Back Scratcher (22404) | 65.1 |  | -206.9 |  | -141.8 | -134.2 | -135.3 | -137.4 | -147.1 | top one-hand |  |
| 71 | Hammer of the Vesper (18683) | 66.5 |  | -211.2 |  | -144.8 | -137.0 | -138.1 | -140.4 | -150.1 | top one-hand |  |
| 84 | Scarlet Malice (276398) | 57.1 |  | -233.0 |  | -175.9 | -169.2 | -170.1 | -172.2 | -180.3 | top one-hand |  |
| 85 | Cold Forged Hammer (20648) | 20.8 |  | -201.7 |  | -180.9 | -172.7 | -177.7 | -178.0 | -182.8 | top one-hand |  |
| 117 | Fist of Stone (17733) | 44.0 |  | -303.9 |  | -259.9 | -254.2 | -256.1 | -255.8 | -264.7 | unvalued: unmodelled chance on hit |  |
| 132 | Hurd Smasher (13198) | 0.0 |  | -274.7 |  | -274.7 | -274.7 | -274.7 | -274.7 | -274.7 | unvalued: unmodelled chance on hit |  |
| 136 | Serenity (12781) | 0.0 |  | -281.7 |  | -281.7 | -281.7 | -281.7 | -281.7 | -281.7 | unvalued: unmodelled chance on hit |  |
| 159 | Fist of the Damned (10804) | 17.3 |  | -339.4 |  | -322.2 | -321.9 | -322.9 | -334.3 | -336.6 | unvalued: unmodelled chance on hit |  |
| 162 | Fist of Stone (17943) | 6.9 |  | -333.1 |  | -326.3 | -326.1 | -325.6 | -327.3 | -328.0 | unvalued: unmodelled chance on hit |  |
| 175 | Enchanted Azsharite Felbane Dagger (10697) | 19.1 |  | -394.7 |  | -375.5 | -373.9 | -372.9 | -375.6 | -375.6 | unvalued: unmodelled use |  |
| 178 | Julie's Dagger (6660) | 0.0 |  | -380.7 |  | -380.7 | -380.7 | -380.7 | -380.7 | -380.7 | unvalued: unmodelled chance on hit |  |

## offhand (41 of 719 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of the Bear (15941, suffix 1209) | 69.3 |  |  |  | 69.3 | 77.2 | 76.6 | 73.3 | 64.4 | top |  |
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 105.7 |  |  |  | 105.7 | 120.0 | 106.4 | 78.8 | 54.5 | top |  |
| 2 | Master's Rod of the Bear (15942, suffix 1209) | 69.3 |  |  |  | 69.3 | 77.2 | 76.6 | 73.3 | 64.4 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 105.7 |  |  |  | 105.7 | 120.0 | 106.4 | 78.8 | 54.5 | top |  |
| 3 | Eternal Rod of the Bear (15989, suffix 1209) | 69.3 |  |  |  | 69.3 | 77.2 | 76.6 | 73.3 | 64.4 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 105.7 |  |  |  | 105.7 | 120.0 | 106.4 | 78.8 | 54.5 | top |  |
| 4 | Tome of Knowledge (13385) | 96.0 |  |  |  | 96.0 | 112.9 | 100.3 | 77.3 | 59.0 | top |  |
| 5 | Elegant Scepter of the Bear (15940, suffix 1206) | 63.0 |  |  |  | 63.0 | 70.2 | 69.6 | 66.7 | 58.6 | top |  |
| 5 | Elegant Scepter of the Monkey (15940, suffix 611) | 96.1 |  |  |  | 96.1 | 109.1 | 96.7 | 71.6 | 49.6 | top |  |
| 6 | Bonecaster's Star of the Bear (15986, suffix 1206) | 63.0 |  |  |  | 63.0 | 70.2 | 69.6 | 66.7 | 58.6 | top |  |
| 6 | Bonecaster's Star of the Monkey (15986, suffix 611) | 96.1 |  |  |  | 96.1 | 109.1 | 96.7 | 71.6 | 49.6 | top |  |
| 7 | Astral Orb of the Bear (15987, suffix 1206) | 63.0 |  |  |  | 63.0 | 70.2 | 69.6 | 66.7 | 58.6 | top |  |
| 7 | Astral Orb of the Monkey (15987, suffix 611) | 96.1 |  |  |  | 96.1 | 109.1 | 96.7 | 71.6 | 49.6 | top |  |
| 8 | Resplendent Orb of the Bear (15988, suffix 1206) | 63.0 |  |  |  | 63.0 | 70.2 | 69.6 | 66.7 | 58.6 | top |  |
| 8 | Resplendent Orb of the Monkey (15988, suffix 611) | 96.1 |  |  |  | 96.1 | 109.1 | 96.7 | 71.6 | 49.6 | top |  |
| 9 | Abjurer's Crystal of the Bear (9944, suffix 1203) | 56.7 |  |  |  | 56.7 | 63.1 | 62.7 | 60.0 | 52.7 | top |  |
| 9 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 86.5 |  |  |  | 86.5 | 98.2 | 87.1 | 64.5 | 44.6 | top |  |
| 10 | Duskwoven Branch of the Bear (15936, suffix 1203) | 56.7 |  |  |  | 56.7 | 63.1 | 62.7 | 60.0 | 52.7 | top |  |
| 10 | Duskwoven Branch of the Monkey (15936, suffix 608) | 86.5 |  |  |  | 86.5 | 98.2 | 87.1 | 64.5 | 44.6 | top |  |
| 11 | Mystical Orb of the Bear (15938, suffix 1203) | 56.7 |  |  |  | 56.7 | 63.1 | 62.7 | 60.0 | 52.7 | top |  |
| 11 | Mystical Orb of the Monkey (15938, suffix 608) | 86.5 |  |  |  | 86.5 | 98.2 | 87.1 | 64.5 | 44.6 | top |  |
| 12 | Councillor's Scepter of the Bear (15939, suffix 1203) | 56.7 |  |  |  | 56.7 | 63.1 | 62.7 | 60.0 | 52.7 | top |  |
| 12 | Councillor's Scepter of the Monkey (15939, suffix 608) | 86.5 |  |  |  | 86.5 | 98.2 | 87.1 | 64.5 | 44.6 | top |  |
| 13 | Opulent Scepter of the Bear (15984, suffix 1203) | 56.7 |  |  |  | 56.7 | 63.1 | 62.7 | 60.0 | 52.7 | top |  |
| 13 | Opulent Scepter of the Monkey (15984, suffix 608) | 86.5 |  |  |  | 86.5 | 98.2 | 87.1 | 64.5 | 44.6 | top |  |
| 14 | Arachnidian Branch of the Bear (15985, suffix 1203) | 56.7 |  |  |  | 56.7 | 63.1 | 62.7 | 60.0 | 52.7 | top |  |
| 14 | Arachnidian Branch of the Monkey (15985, suffix 608) | 86.5 |  |  |  | 86.5 | 98.2 | 87.1 | 64.5 | 44.6 | top |  |
| 15 | Gossamer Rod of the Monkey (7557, suffix 605) | 76.9 |  |  |  | 76.9 | 87.3 | 77.4 | 57.3 | 39.7 | top |  |
| 16 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 76.9 |  |  |  | 76.9 | 87.3 | 77.4 | 57.3 | 39.7 | top |  |
| 17 | Gaea's Scepter of the Monkey (15983, suffix 605) | 76.9 |  |  |  | 76.9 | 87.3 | 77.4 | 57.3 | 39.7 | top |  |
| 18 | Skull of Burning Shadows (13524) | 85.0 |  |  |  | 85.0 | 42.4 | 22.7 | 65.6 | 62.2 | top |  |
| 19 | Tome of the Darkspear Prophecy (272087) | 70.2 |  |  |  | 70.2 | 83.5 | 77.5 | 77.3 | 63.0 | top |  |
| 20 | Drakestone of the Falcon (10796, suffix 441) | 56.9 |  |  |  | 56.9 | 70.3 | 55.5 | 29.7 | 15.0 | top |  |
| 21 | Tome of the Darkspear Prophecy (272088) | 57.6 |  |  |  | 57.6 | 68.6 | 63.6 | 63.4 | 51.7 | top |  |
| 22 | Scepter of Interminable Focus (22329) | 53.6 |  |  |  | 53.6 | 55.2 | 39.5 | 67.1 | 51.0 | top |  |
| 23 | Brightly Glowing Stone (18523) | 57.9 |  |  |  | 57.9 | 65.3 | 63.0 | 63.1 | 51.8 | top |  |
| 24 | Magmus Stone (11935) | 60.6 |  |  |  | 60.6 | 60.4 | 62.4 | 56.3 | 51.8 | top |  |
| 25 | Faintly Glowing Orb (279912) | 54.0 |  |  |  | 54.0 | 60.8 | 58.8 | 58.8 | 48.3 | top |  |
| 30 | Book of the Dead (13353) | 33.4 |  |  |  | 33.4 | 46.8 | 38.6 | 38.1 | 30.4 | unvalued: unmodelled use |  |
| 32 | Furbolg Medicine Pouch (16768) | 40.1 |  |  |  | 40.1 | 45.3 | 43.6 | 43.8 | 35.7 | unvalued: unmodelled use |  |
| 66 | Lapidis Tankard of Tidesippe (4696) | -83.7 |  |  |  | -83.7 | -92.4 | -78.6 | -40.9 | -20.3 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, current |  |
| 2 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide | yes |
| 5 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Idol of the Ursine Twins (279251) | 0.0 | -1.1 |  |  | -1.1 | -1.1 | -1.1 | -1.1 | -1.1 | top, current |  |
| 10 | Enraged Idol (272428) | 0.0 | -11.1 |  |  | -11.1 | -11.1 | -11.1 | -11.1 | -11.1 | top, guide |  |

