# Shortlist: druid_bear_balanced

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `a83a1efb5bd88b3be448`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.0% (below 8% hit), Defense 306.0 (below 440 Defense).

Final set: hit 7.0% (below 8% hit), Defense 306.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 113.3844, Crit 39.0106, Hit 38.4313, Dodge 22.6086, Defense 4.2973, Strength 3.3662
- below 8% hit: Expertise 144.4508, Hit 83.1753, Crit 34.1925, Dodge 25.8122, Defense 5.0133, Agility 3.2737
- above 8% hit: Expertise 112.9781, Crit 39.9169, Dodge 23.8984, Defense 4.0006, Strength 3.4300, Agility 3.0552
- below 440 Defense: Expertise 110.8752, Hit 37.5486, Crit 35.2664, Dodge 18.3933, Strength 3.4013, Agility 3.0198
- above 440 Defense: Expertise 118.3691, Crit 35.6307, Hit 34.4052, Dodge 22.4957, Strength 3.4042, Agility 3.2636

## head (38 of 1233 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 256.6 |  |  |  | 256.6 | 339.8 | 177.7 | 210.5 | 192.0 | top, current |  |
| 2 | Feralheart Faceguard (226801) | 299.7 |  |  | 16.3 | 316.0 | 305.9 | 308.5 | 262.3 | 244.8 | top, guide |  |
| 3 | Defias Enforcer's Mask (287019) | 291.9 |  |  |  | 291.9 | 313.3 | 287.9 | 255.3 | 250.5 | top, guide: set not in the sim |  |
| 4 | Outlaw's Collar (279253) | 311.1 |  |  |  | 311.1 | 294.6 | 303.6 | 255.1 | 243.0 | top, guide |  |
| 5 | Feralheart Cap (226792) | 285.0 |  |  | 16.3 | 301.3 | 288.7 | 297.2 | 257.2 | 249.5 | top |  |
| 6 | Warbear Helm (252485) | 292.5 |  |  |  | 292.5 | 279.4 | 285.5 | 244.6 | 229.8 | top, guide |  |
| 7 | Scarlet Executioner's Guise (284086) | 218.5 |  |  |  | 218.5 | 280.0 | 161.9 | 189.5 | 179.0 | top |  |
| 8 | Eye of Rend (12587) | 261.6 |  |  |  | 261.6 | 267.5 | 240.9 | 219.1 | 206.1 | top |  |
| 9 | Tattered Leather Hood (18698) | 220.6 |  |  |  | 220.6 | 257.2 | 177.2 | 180.1 | 164.9 | top, guide |  |
| 10 | Shadowcraft Cap (16707) | 225.0 |  |  | 23.5 | 248.4 | 241.6 | 241.6 | 207.5 | 199.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Bone Ring Helm (14539) | 225.5 |  |  |  | 225.5 | 217.3 | 218.4 | 177.1 | 160.1 | top, guide |  |
| 12 | Ghostshroud (11925) | 224.2 |  |  |  | 224.2 | 217.4 | 218.2 | 186.3 | 179.0 | top |  |
| 13 | Horns of Varrox (280076) | 210.1 |  |  |  | 210.1 | 199.5 | 207.0 | 173.8 | 161.6 | top |  |
| 14 | Ragefury Eyepatch (11735) | 203.9 |  |  |  | 203.9 | 188.6 | 202.7 | 165.2 | 156.9 | top |  |
| 15 | Blue Suede Hat (252482) | 201.8 |  |  |  | 201.8 | 196.9 | 197.9 | 170.8 | 167.0 | top |  |
| 16 | Supreme Crown of the Beast (15439, suffix 990574) | 201.5 |  |  |  | 201.5 | 193.5 | 196.2 | 164.0 | 154.0 | top |  |
| 16 | Supreme Crown of the Tiger (15439, suffix 723) | 199.5 |  |  |  | 199.5 | 196.6 | 196.0 | 170.4 | 169.7 | top |  |
| 17 | Adventurer's Bandana of the Beast (10261, suffix 990574) | 200.4 |  |  |  | 200.4 | 192.4 | 195.1 | 163.2 | 153.3 | top |  |
| 17 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 198.0 |  |  |  | 198.0 | 192.9 | 192.3 | 154.9 | 139.9 | top |  |
| 17 | Adventurer's Bandana of the Tiger (10261, suffix 720) | 191.8 |  |  |  | 191.8 | 189.0 | 188.4 | 163.3 | 162.4 | top |  |
| 18 | Felhide Cap (18325) | 200.2 |  |  |  | 200.2 | 193.4 | 193.8 | 159.2 | 153.8 | top |  |
| 19 | Mighty Helmet of the Beast (10150, suffix 990574) | 199.8 |  |  |  | 199.8 | 191.9 | 194.5 | 162.9 | 153.0 | top |  |
| 19 | Mighty Helmet of the Champion (10150, suffix 990575) | 197.4 |  |  |  | 197.4 | 192.4 | 191.8 | 154.6 | 139.6 | top |  |
| 19 | Mighty Helmet of the Tiger (10150, suffix 720) | 191.3 |  |  |  | 191.3 | 188.4 | 187.9 | 162.9 | 162.1 | top |  |
| 20 | Grand Crown of the Beast (15193, suffix 990574) | 199.8 |  |  |  | 199.8 | 191.9 | 194.5 | 162.9 | 153.0 | top |  |
| 20 | Grand Crown of the Champion (15193, suffix 990575) | 197.4 |  |  |  | 197.4 | 192.4 | 191.8 | 154.6 | 139.6 | top |  |
| 20 | Grand Crown of the Tiger (15193, suffix 720) | 191.3 |  |  |  | 191.3 | 188.4 | 187.9 | 162.9 | 162.1 | top |  |
| 21 | Nightshade Helmet of the Beast (10226, suffix 990574) | 198.7 |  |  |  | 198.7 | 190.8 | 193.4 | 162.1 | 152.3 | top |  |
| 21 | Nightshade Helmet of the Tiger (10226, suffix 720) | 190.1 |  |  |  | 190.1 | 187.3 | 186.8 | 162.2 | 161.4 | top |  |
| 22 | Shapeshifter's Helm (270117) | 196.2 |  |  |  | 196.2 | 197.8 | 188.6 | 153.2 | 145.5 | top |  |
| 23 | Feralheart Cowl (226773) | 176.9 |  |  | 16.3 | 193.2 | 181.9 | 190.5 | 152.1 | 141.3 | top |  |
| 24 | Feralheart Headdress (226786) | 176.3 |  |  | 16.3 | 192.7 | 181.2 | 189.7 | 151.0 | 139.8 | top |  |
| 38 | Wildheart Cowl (16720) | 132.7 |  |  | 24.9 | 157.6 | 152.1 | 155.0 | 124.5 | 115.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Dreadmist Mask (16698) | 90.2 |  |  | 11.8 | 102.0 | 97.0 | 99.9 | 80.7 | 72.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Devout Crown (16693) | 82.5 |  |  | 11.8 | 94.3 | 89.9 | 92.4 | 73.8 | 66.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Magister's Crown (16686) | 74.7 |  |  | 11.8 | 86.5 | 83.0 | 85.1 | 67.4 | 61.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Twilight Cultist Cowl (20408) | 35.9 |  |  |  | 35.9 | 35.0 | 34.7 | 23.1 | 20.5 | unvalued: set not in the sim |  |
| 115 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (33 of 606 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Horn of Ve'han (275736) | 102.0 |  |  |  | 102.0 | 160.9 | 51.2 | 89.8 | 80.0 | top, guide |  |
| 2 | Beads of Ogre Might (22150) | 97.2 |  |  |  | 97.2 | 138.3 | 60.1 | 93.4 | 87.8 | top, guide |  |
| 3 | Star of Mystaria (12103) | 71.5 |  |  |  | 71.5 | 127.8 | 22.8 | 67.1 | 60.6 | top |  |
| 4 | Amulet of the Darkmoon (19491) | 124.6 |  |  |  | 124.6 | 122.0 | 121.8 | 117.2 | 118.3 | top, current |  |
| 5 | Everstaring Abomination Eye (284097) | 78.1 |  |  |  | 78.1 | 119.1 | 39.6 | 71.1 | 63.2 | top |  |
| 6 | Pendant of Celerity (22340) | 70.2 |  |  |  | 70.2 | 115.9 | 31.9 | 67.7 | 67.0 | top |  |
| 7 | Sentimental Locket (276740) | 62.0 |  |  |  | 62.0 | 105.7 | 25.4 | 61.4 | 58.2 | top |  |
| 8 | Nacreous Shell Necklace (22403) | 62.2 |  |  |  | 62.2 | 105.0 | 24.7 | 58.1 | 52.6 | top |  |
| 9 | Artifact Seeker's Pendant (277202) | 98.5 |  |  |  | 98.5 | 93.9 | 96.5 | 91.0 | 87.8 | top |  |
| 10 | Evil Eye Pendant (18381) | 77.7 |  |  |  | 77.7 | 84.2 | 73.8 | 66.4 | 67.3 | top, guide |  |
| 11 | Talisman of Evasion (13177) | 73.8 |  |  |  | 73.8 | 82.1 | 72.3 | 60.7 | 64.3 | top, guide |  |
| 12 | Mark of Fordring (15411) | 79.5 |  |  |  | 79.5 | 72.9 | 81.2 | 76.2 | 76.6 | top |  |
| 13 | Verek's Collar (11755) | 77.1 |  |  |  | 77.1 | 79.5 | 77.1 | 66.0 | 66.3 | top |  |
| 14 | Mark of Captivity (287024) | 78.5 |  |  |  | 78.5 | 77.9 | 76.2 | 67.2 | 61.2 | top |  |
| 15 | Sentinel's Medallion (19538) | 78.2 |  |  |  | 78.2 | 76.8 | 75.3 | 71.1 | 71.2 | top |  |
| 16 | Will of the Martyr (17044) | 77.3 |  |  |  | 77.3 | 72.4 | 77.1 | 73.1 | 69.5 | top |  |
| 17 | Abyssal War Beads (20695) | 77.0 |  |  |  | 77.0 | 71.3 | 75.9 | 70.3 | 64.8 | top |  |
| 18 | Prismatic Pendant of the Beast (12048, suffix 990309) | 75.7 |  |  |  | 75.7 | 72.2 | 73.9 | 69.2 | 66.5 | top |  |
| 18 | Prismatic Pendant of the Tiger (12048, suffix 698) | 68.8 |  |  |  | 68.8 | 68.1 | 68.3 | 67.6 | 70.1 | top |  |
| 19 | Emberfury Talisman (12929) | 74.9 |  |  |  | 74.9 | 65.8 | 75.1 | 64.7 | 62.2 | top |  |
| 20 | Imperial Jewel (11933) | 74.3 |  |  |  | 74.3 | 69.8 | 74.4 | 71.1 | 68.2 | top |  |
| 21 | Stormpike Soldier's Pendant (19097) | 73.9 |  |  |  | 73.9 | 68.3 | 72.8 | 67.1 | 61.7 | top |  |
| 22 | Medallion of Grand Marshal Morris (13091) | 64.4 |  |  |  | 64.4 | 69.5 | 60.6 | 48.3 | 41.7 | top, guide |  |
| 23 | Vermilion Necklace of the Beast (12027, suffix 990420) | 69.5 |  |  |  | 69.5 | 66.2 | 67.9 | 63.6 | 61.0 | top |  |
| 23 | Vermilion Necklace of the Tiger (12027, suffix 696) | 65.4 |  |  |  | 65.4 | 64.9 | 64.9 | 64.2 | 66.7 | top |  |
| 24 | Granite Necklace of the Beast (12036, suffix 990420) | 69.5 |  |  |  | 69.5 | 66.2 | 67.9 | 63.6 | 61.0 | top |  |
| 24 | Granite Necklace of the Tiger (12036, suffix 696) | 65.4 |  |  |  | 65.4 | 64.9 | 64.9 | 64.2 | 66.7 | top |  |
| 25 | Jungle Necklace of the Beast (12046, suffix 990420) | 69.5 |  |  |  | 69.5 | 66.2 | 67.9 | 63.6 | 61.0 | top |  |
| 25 | Jungle Necklace of the Tiger (12046, suffix 695) | 62.3 |  |  |  | 62.3 | 61.6 | 61.8 | 61.2 | 63.4 | top |  |
| 26 | Quicksilver Pendant of the Champion (12026, suffix 990240) | 63.6 |  |  |  | 63.6 | 62.0 | 62.0 | 55.3 | 50.5 | top |  |
| 27 | Obsidian Pendant of the Champion (12035, suffix 990240) | 63.6 |  |  |  | 63.6 | 62.0 | 62.0 | 55.3 | 50.5 | top |  |
| 28 | Swamp Pendant of the Champion (12045, suffix 990240) | 63.6 |  |  |  | 63.6 | 62.0 | 62.0 | 55.3 | 50.5 | top |  |
| 59 | Lei of Lilies (1315) | 30.4 |  |  |  | 30.4 | 27.5 | 29.3 | 25.7 | 22.0 | unvalued: unmodelled use |  |

## shoulder (34 of 1092 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Highlander's Leather Shoulders (20059) | 255.7 |  |  | 16.9 | 272.7 | 264.5 | 266.6 | 227.6 | 217.4 | top, current |  |
| 2 | Truestrike Shoulders (12927) | 199.1 |  |  |  | 199.1 | 259.8 | 140.7 | 167.3 | 153.7 | top, guide |  |
| 3 | Highlander's Lizardhide Shoulders (20060) | 237.1 |  |  | 8.8 | 245.9 | 237.4 | 240.9 | 201.8 | 190.4 | top |  |
| 4 | Theramore Pauldrons (271955) | 245.8 |  |  |  | 245.8 | 237.9 | 239.4 | 202.1 | 198.6 | top |  |
| 5 | Feralheart Pauldrons (226798) | 226.8 |  |  | 16.3 | 243.1 | 238.2 | 236.9 | 197.7 | 184.5 | top, guide |  |
| 6 | Death's Clutch (14503) | 194.0 |  |  |  | 194.0 | 215.7 | 168.0 | 161.0 | 152.8 | top |  |
| 7 | Golden Mantle of the Dawn (19058) | 213.3 |  |  |  | 213.3 | 204.8 | 208.2 | 176.5 | 166.6 | top |  |
| 8 | Feralheart Epaulets (226790) | 196.4 |  |  | 16.3 | 212.8 | 204.9 | 209.3 | 176.9 | 170.2 | top |  |
| 9 | Feralheart Spaulders (226778) | 154.4 |  |  | 16.3 | 170.7 | 210.3 | 130.5 | 137.2 | 124.7 | top |  |
| 10 | Shadowcraft Spaulders (16708) | 177.4 |  |  | 23.5 | 200.9 | 207.5 | 187.5 | 167.3 | 163.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Wyrmhide Spaulders (12082) | 140.7 |  |  |  | 140.7 | 205.3 | 83.4 | 116.7 | 107.3 | top |  |
| 12 | Flamescarred Shoulders (18374) | 194.7 |  |  |  | 194.7 | 186.6 | 190.6 | 158.0 | 152.0 | top |  |
| 13 | Dark Warder's Pauldrons (22241) | 181.9 |  |  |  | 181.9 | 178.1 | 177.6 | 151.6 | 148.2 | top |  |
| 14 | Wyrmtongue Shoulders (13358) | 178.8 |  |  |  | 178.8 | 176.2 | 172.5 | 143.7 | 140.3 | top |  |
| 15 | Stormshroud Shoulders (15058) | 170.0 |  |  | 7.2 | 177.2 | 170.3 | 175.8 | 138.1 | 133.0 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 16 | Defias Enforcer's Shoulderpads (276741) | 168.4 |  |  |  | 168.4 | 158.6 | 166.1 | 137.5 | 128.3 | top, unvalued: set not in the sim |  |
| 17 | Adventurer's Shoulders of the Beast (10263, suffix 990353) | 166.3 |  |  |  | 166.3 | 160.1 | 161.9 | 133.8 | 125.6 | top |  |
| 17 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 160.0 |  |  |  | 160.0 | 157.4 | 157.0 | 133.9 | 132.5 | top |  |
| 18 | Supreme Shoulders of the Beast (15441, suffix 990353) | 166.3 |  |  |  | 166.3 | 160.1 | 161.9 | 133.8 | 125.6 | top |  |
| 18 | Supreme Shoulders of the Tiger (15441, suffix 708) | 160.0 |  |  |  | 160.0 | 157.4 | 157.0 | 133.9 | 132.5 | top |  |
| 19 | Spaulders of the Unseen (13116) | 164.9 |  |  |  | 164.9 | 163.2 | 159.2 | 132.0 | 129.6 | top |  |
| 20 | Mighty Spaulders of the Beast (10153, suffix 990373) | 159.2 |  |  |  | 159.2 | 153.0 | 154.8 | 127.0 | 118.6 | top |  |
| 20 | Mighty Spaulders of the Champion (10153, suffix 990374) | 157.7 |  |  |  | 157.7 | 153.3 | 153.2 | 121.7 | 109.8 | top |  |
| 20 | Mighty Spaulders of the Tiger (10153, suffix 705) | 152.8 |  |  |  | 152.8 | 150.4 | 149.9 | 127.1 | 125.5 | top |  |
| 21 | Atal'ai Spaulders of the Bear (10783, suffix 1215) | 159.1 |  |  |  | 159.1 | 151.2 | 156.3 | 127.2 | 116.1 | top, guide |  |
| 22 | Nightshade Spaulders of the Beast (10228, suffix 990373) | 156.9 |  |  |  | 156.9 | 150.8 | 152.6 | 125.5 | 117.3 | top |  |
| 22 | Nightshade Spaulders of the Tiger (10228, suffix 705) | 150.6 |  |  |  | 150.6 | 148.2 | 147.7 | 125.7 | 124.2 | top |  |
| 23 | Grand Shoulders of the Beast (15693, suffix 990437) | 153.3 |  |  |  | 153.3 | 147.5 | 149.1 | 122.6 | 114.8 | top |  |
| 40 | Feralheart Mantle (226785) | 116.1 |  |  | 16.3 | 132.4 | 127.1 | 129.1 | 99.2 | 89.6 | set partner |  |
| 42 | Wildheart Spaulders (16718) | 102.0 |  |  | 24.9 | 126.9 | 122.7 | 124.2 | 97.0 | 88.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Dreadmist Mantle (16701) | 82.4 |  |  | 11.8 | 94.2 | 89.3 | 92.0 | 74.7 | 67.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Magister's Mantle (16689) | 57.5 |  |  | 11.8 | 69.3 | 66.9 | 68.2 | 53.5 | 49.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Devout Mantle (16695) | 50.3 |  |  | 11.8 | 62.1 | 60.3 | 61.1 | 47.2 | 43.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Twilight Cultist Mantle (20406) | 33.0 |  |  |  | 33.0 | 32.2 | 32.0 | 21.3 | 18.9 | unvalued: set not in the sim |  |

## back (31 of 1458 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 132.7 |  |  |  | 132.7 | 172.5 | 94.8 | 119.2 | 111.3 | top, current |  |
| 2 | Stalwart Cloak (272415) | 118.7 |  |  |  | 118.7 | 158.2 | 79.1 | 98.5 | 86.6 | top, guide |  |
| 3 | Cloak of the Honor Guard (20073) | 131.0 |  |  |  | 131.0 | 125.2 | 129.2 | 115.4 | 110.6 | top |  |
| 4 | Shifting Cloak (18511) | 128.4 |  |  |  | 128.4 | 130.2 | 125.9 | 108.0 | 111.4 | top |  |
| 5 | Stoneskin Gargoyle Cape (13397) | 123.9 |  |  |  | 123.9 | 118.6 | 120.9 | 105.2 | 99.2 | top, guide |  |
| 6 | Cloak of Flames (3475) | 77.0 |  |  |  | 77.0 | 119.0 | 39.1 | 63.2 | 58.1 | top |  |
| 7 | Fel Cape (279269) | 116.4 |  |  |  | 116.4 | 106.2 | 114.6 | 95.0 | 87.5 | top |  |
| 8 | Chromatic Cloak (18509) | 114.2 |  |  |  | 114.2 | 102.4 | 113.2 | 91.3 | 86.1 | top |  |
| 9 | Predator's Shroud (287044) | 113.0 |  |  |  | 113.0 | 108.5 | 109.9 | 96.5 | 91.8 | top |  |
| 10 | Arcanoweave Cloak (272411) | 68.7 |  |  |  | 68.7 | 112.7 | 31.2 | 58.5 | 53.7 | top |  |
| 11 | Pale Moon Cloak (18734) | 103.5 |  |  |  | 103.5 | 111.5 | 90.9 | 89.0 | 81.9 | top |  |
| 12 | Phantasmal Cloak (18689) | 109.0 |  |  |  | 109.0 | 102.9 | 107.5 | 92.3 | 85.0 | top |  |
| 13 | Shroud of Domination (22337) | 107.3 |  |  |  | 107.3 | 101.8 | 106.7 | 95.0 | 90.3 | top |  |
| 14 | Horseman's Unyielding Shroud (284100) | 106.9 |  |  |  | 106.9 | 100.6 | 105.4 | 92.3 | 85.8 | top, unvalued: set not in the sim |  |
| 15 | Cloak of the Tidemistress (276737) | 88.5 |  |  |  | 88.5 | 106.2 | 67.7 | 71.9 | 62.7 | top |  |
| 16 | Cape of the Black Baron (13340) | 104.5 |  |  |  | 104.5 | 103.9 | 102.4 | 93.3 | 95.1 | top |  |
| 17 | Shadow Prowler's Cloak (22269) | 104.0 |  |  |  | 104.0 | 102.3 | 100.2 | 88.1 | 86.9 | top |  |
| 18 | Redoubt Cloak (18495) | 101.5 |  |  |  | 101.5 | 101.6 | 97.0 | 76.4 | 66.3 | top, guide |  |
| 19 | The Emperor's New Cape (11930) | 98.8 |  |  |  | 98.8 | 94.3 | 95.3 | 81.3 | 75.7 | top |  |
| 20 | Stormpike Soldier's Cloak (19084) | 95.5 |  |  |  | 95.5 | 90.0 | 94.2 | 82.0 | 76.3 | top |  |
| 21 | Armswake Cloak (13203) | 95.3 |  |  |  | 95.3 | 89.2 | 93.3 | 79.7 | 72.5 | top |  |
| 22 | Windserpent Scaled Cloak (284866) | 69.8 |  |  |  | 69.8 | 92.6 | 49.4 | 61.1 | 60.6 | top |  |
| 23 | Shadewood Cloak (18328) | 92.1 |  |  |  | 92.1 | 87.3 | 91.4 | 80.5 | 75.7 | top |  |
| 24 | Master's Cloak of the Tiger (10249, suffix 696) | 87.7 |  |  |  | 87.7 | 86.5 | 86.4 | 78.5 | 79.4 | top |  |
| 25 | Adventurer's Cape of the Beast (10258, suffix 990420) | 91.7 |  |  |  | 91.7 | 87.8 | 89.4 | 77.9 | 73.7 | top |  |
| 25 | Adventurer's Cape of the Tiger (10258, suffix 696) | 87.7 |  |  |  | 87.7 | 86.5 | 86.4 | 78.5 | 79.4 | top |  |
| 26 | Masterwork Cape of the Tiger (10267, suffix 696) | 87.7 |  |  |  | 87.7 | 86.5 | 86.4 | 78.5 | 79.4 | top |  |
| 27 | Supreme Cape of the Tiger (15437, suffix 696) | 87.7 |  |  |  | 87.7 | 86.5 | 86.4 | 78.5 | 79.4 | top |  |
| 28 | Tattered Hakkari Cape (20219) | 91.5 |  |  |  | 91.5 | 86.4 | 90.3 | 78.7 | 73.3 | top |  |
| 31 | Blackveil Cape (11626) | 86.3 |  |  |  | 86.3 | 86.2 | 84.3 | 76.6 | 78.4 | top |  |
| 65 | Cloak of Warding (18413) | 70.6 |  |  |  | 70.6 | 72.3 | 67.9 | 48.0 | 40.5 | guide |  |

## chest (39 of 1819 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Armor (226804) | 331.1 |  |  | 16.3 | 347.5 | 337.6 | 338.8 | 283.6 | 263.7 | top, guide |  |
| 2 | Dawn Armor (252483) | 301.5 |  |  |  | 301.5 | 342.2 | 257.5 | 253.1 | 251.7 | top, current |  |
| 3 | Feralheart Tunic (226795) | 298.2 |  |  | 16.3 | 314.5 | 301.3 | 309.7 | 263.4 | 254.0 | top |  |
| 4 | Timbermaw Tunic (252484) | 313.8 |  |  |  | 313.8 | 303.0 | 311.2 | 270.5 | 267.7 | top, guide |  |
| 5 | Breastplate of Bloodthirst (12757) | 313.7 |  |  |  | 313.7 | 296.8 | 312.0 | 254.5 | 244.3 | top |  |
| 6 | Shadowcraft Tunic (16721) | 253.2 |  |  | 23.5 | 276.6 | 308.6 | 239.2 | 230.0 | 221.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Songbird Blouse (13378) | 270.2 |  |  |  | 270.2 | 265.3 | 262.4 | 216.3 | 201.2 | top, guide |  |
| 8 | Cadaverous Armor (14637) | 233.3 |  |  | 26.9 | 260.3 | 252.3 | 258.5 | 219.6 | 211.0 | top |  |
| 9 | Tombstone Breastplate (13944) | 254.2 |  |  |  | 254.2 | 236.7 | 252.3 | 206.2 | 195.5 | top |  |
| 10 | Nightbrace Tunic (12603) | 239.9 |  |  |  | 239.9 | 228.8 | 236.5 | 196.3 | 187.2 | top |  |
| 11 | Robes of Dark Summons (280057) | 164.7 |  |  |  | 164.7 | 239.7 | 95.1 | 139.6 | 125.4 | top |  |
| 12 | Defias Enforcer's Chest (287020) | 239.5 |  |  |  | 239.5 | 234.1 | 233.7 | 199.7 | 194.7 | top, unvalued: set not in the sim |  |
| 13 | Mixologist's Tunic (12793) | 237.3 |  |  |  | 237.3 | 228.1 | 232.4 | 195.9 | 185.4 | top |  |
| 14 | Adventurer's Tunic of the Beast (10264, suffix 990594) | 226.6 |  |  |  | 226.6 | 217.9 | 220.4 | 181.7 | 170.2 | top |  |
| 14 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 224.3 |  |  |  | 224.3 | 218.3 | 218.0 | 173.7 | 157.0 | top |  |
| 14 | Adventurer's Tunic of the Tiger (10264, suffix 723) | 218.3 |  |  |  | 218.3 | 214.9 | 214.2 | 182.5 | 180.5 | top |  |
| 15 | Supreme Breastplate of the Beast (15442, suffix 990594) | 226.6 |  |  |  | 226.6 | 217.9 | 220.4 | 181.7 | 170.2 | top |  |
| 15 | Supreme Breastplate of the Champion (15442, suffix 990595) | 224.3 |  |  |  | 224.3 | 218.3 | 218.0 | 173.7 | 157.0 | top |  |
| 15 | Supreme Breastplate of the Tiger (15442, suffix 723) | 218.3 |  |  |  | 218.3 | 214.9 | 214.2 | 182.5 | 180.5 | top |  |
| 16 | Spiderchitin Wrap (280016) | 234.2 |  | -14.1 |  | 220.0 | 207.8 | 215.4 | 173.7 | 157.8 | top |  |
| 17 | Mighty Tunic of the Beast (10151, suffix 990574) | 219.2 |  |  |  | 219.2 | 210.7 | 213.3 | 175.3 | 164.1 | top |  |
| 17 | Mighty Tunic of the Tiger (10151, suffix 723) | 217.2 |  |  |  | 217.2 | 213.8 | 213.1 | 181.8 | 179.8 | top |  |
| 18 | Nightshade Tunic of the Beast (10220, suffix 990574) | 217.5 |  |  |  | 217.5 | 209.1 | 211.6 | 174.2 | 163.1 | top |  |
| 18 | Nightshade Tunic of the Tiger (10220, suffix 723) | 215.5 |  |  |  | 215.5 | 212.1 | 211.5 | 180.7 | 178.8 | top |  |
| 19 | Grand Breastplate of the Beast (15195, suffix 990574) | 216.3 |  |  |  | 216.3 | 208.0 | 210.5 | 173.5 | 162.4 | top |  |
| 19 | Grand Breastplate of the Champion (15195, suffix 990575) | 213.9 |  |  |  | 213.9 | 208.5 | 207.8 | 165.2 | 149.1 | top |  |
| 19 | Grand Breastplate of the Tiger (15195, suffix 720) | 207.8 |  |  |  | 207.8 | 204.5 | 203.9 | 173.5 | 171.5 | top |  |
| 20 | Peerless Armor of the Beast (15433, suffix 990574) | 215.2 |  |  |  | 215.2 | 206.9 | 209.4 | 172.8 | 161.8 | top |  |
| 20 | Peerless Armor of the Tiger (15433, suffix 720) | 206.6 |  |  |  | 206.6 | 203.4 | 202.8 | 172.8 | 170.9 | top |  |
| 21 | Ghansurok Hide Tunic (275708) | 214.2 |  |  |  | 214.2 | 211.0 | 206.9 | 170.4 | 165.3 | top |  |
| 22 | Wanderer's Armor of the Tiger (10105, suffix 717) | 199.0 |  |  |  | 199.0 | 195.8 | 195.2 | 165.7 | 163.5 | top |  |
| 25 | Stormshroud Armor (15056) | 193.5 |  |  | 7.2 | 200.7 | 191.8 | 200.8 | 155.9 | 154.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 30 | Feralheart Embrace (226783) | 177.2 |  |  | 16.3 | 193.6 | 185.4 | 188.7 | 142.6 | 126.5 | set partner |  |
| 36 | Feralheart Vest (226776) | 164.0 |  |  | 16.3 | 180.3 | 175.1 | 176.3 | 137.3 | 129.1 | set partner |  |
| 44 | Wildheart Vest (16706) | 141.4 |  |  | 24.9 | 166.3 | 160.3 | 162.3 | 124.5 | 113.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Dreadmist Robe (16700) | 112.4 |  |  | 11.8 | 124.2 | 118.7 | 121.2 | 98.0 | 90.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Devout Robe (16690) | 92.8 |  |  | 11.8 | 104.6 | 99.9 | 102.3 | 80.4 | 72.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Magister's Robes (16688) | 81.9 |  |  | 11.8 | 93.7 | 90.2 | 92.1 | 71.5 | 65.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Twilight Cultist Robe (20407) | 43.9 |  |  |  | 43.9 | 42.7 | 42.5 | 28.2 | 25.1 | unvalued: set not in the sim |  |

## wrist (32 of 943 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmist Armguards (12966) | 138.8 |  |  |  | 138.8 | 178.0 | 99.3 | 116.4 | 105.4 | top, current |  |
| 2 | Forest Stalker's Bracers (19587) | 170.8 |  |  |  | 170.8 | 167.4 | 166.8 | 147.0 | 145.2 | top |  |
| 3 | Feralheart Wristguards (226796) | 149.6 |  |  | 16.3 | 165.9 | 161.6 | 161.7 | 138.0 | 129.0 | top, guide |  |
| 4 | Forest Stalker's Bracers (19589) | 148.4 |  |  |  | 148.4 | 145.6 | 144.8 | 127.6 | 126.1 | top |  |
| 5 | Feralheart Bands (226788) | 131.9 |  |  | 16.3 | 148.2 | 143.9 | 145.8 | 127.1 | 122.8 | top |  |
| 6 | Bracers of the Eclipse (18375) | 140.0 |  |  |  | 140.0 | 135.6 | 137.1 | 119.1 | 115.2 | top |  |
| 7 | Yeti Hide Bracers (19113) | 135.6 |  |  |  | 135.6 | 130.2 | 132.1 | 112.4 | 106.1 | top |  |
| 8 | Wristguards of Renown (22204) | 134.8 |  |  |  | 134.8 | 130.4 | 131.7 | 113.8 | 109.6 | top |  |
| 9 | Shadowcraft Bracers (16710) | 109.5 |  |  | 23.5 | 132.9 | 131.3 | 129.1 | 112.9 | 111.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Cinderhide Armsplints of the Bear (11764, suffix 1206) | 119.0 |  |  |  | 119.0 | 110.8 | 117.4 | 96.4 | 89.9 | top |  |
| 10 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 117.2 |  |  |  | 117.2 | 111.4 | 113.6 | 92.6 | 88.5 | top |  |
| 10 | Cinderhide Armsplints of the Tiger (11764, suffix 693) | 113.7 |  |  |  | 113.7 | 109.4 | 112.0 | 94.3 | 93.7 | top |  |
| 11 | Malefic Bracers (18700) | 117.5 |  |  |  | 117.5 | 113.9 | 113.2 | 91.9 | 83.8 | top, guide |  |
| 12 | Magistrate's Cuffs (18726) | 117.5 |  |  |  | 117.5 | 117.1 | 112.4 | 86.7 | 75.4 | top |  |
| 13 | Deepfury Bracers (13120) | 112.6 |  |  |  | 112.6 | 111.3 | 109.4 | 94.6 | 93.9 | top |  |
| 14 | Wild Wristguards (275739) | 111.1 |  |  |  | 111.1 | 105.9 | 109.9 | 93.1 | 87.6 | top |  |
| 15 | Tattered Explorer's Cuffs (287039) | 110.0 |  |  |  | 110.0 | 103.9 | 107.8 | 89.2 | 81.4 | top |  |
| 16 | Adventurer's Bracers of the Beast (10256, suffix 990420) | 108.2 |  |  |  | 108.2 | 103.9 | 105.4 | 88.5 | 83.2 | top |  |
| 16 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 104.2 |  |  |  | 104.2 | 102.6 | 102.4 | 89.2 | 88.8 | top |  |
| 17 | Mighty Armsplints of the Beast (10147, suffix 990420) | 107.7 |  |  |  | 107.7 | 103.3 | 104.8 | 88.1 | 82.9 | top |  |
| 17 | Mighty Armsplints of the Tiger (10147, suffix 696) | 103.6 |  |  |  | 103.6 | 102.1 | 101.8 | 88.8 | 88.5 | top |  |
| 18 | Supreme Bracers of the Beast (15436, suffix 990420) | 107.7 |  |  |  | 107.7 | 103.3 | 104.8 | 88.1 | 82.9 | top |  |
| 18 | Supreme Bracers of the Tiger (15436, suffix 696) | 103.6 |  |  |  | 103.6 | 102.1 | 101.8 | 88.8 | 88.5 | top |  |
| 19 | Blue Suede Bracers (252559) | 106.4 |  |  |  | 106.4 | 102.2 | 104.9 | 90.0 | 85.8 | top |  |
| 20 | Warpwood Bracers (270124) | 105.9 |  |  |  | 105.9 | 104.3 | 104.0 | 90.3 | 89.8 | top |  |
| 21 | Nightshade Armguards of the Tiger (10223, suffix 693) | 96.5 |  |  |  | 96.5 | 95.0 | 94.8 | 82.0 | 81.5 | top |  |
| 33 | Feralheart Wraps (226775) | 71.6 |  |  | 16.3 | 87.9 | 84.6 | 86.0 | 68.2 | 62.3 | set partner |  |
| 34 | Feralheart Bindings (226782) | 71.0 |  |  | 16.3 | 87.4 | 84.0 | 85.4 | 67.6 | 61.7 | set partner |  |
| 37 | Wildheart Bracers (16714) | 58.5 |  |  | 24.9 | 83.4 | 81.9 | 82.9 | 69.2 | 66.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Dreadmist Bracers (16703) | 52.0 |  |  | 11.8 | 63.8 | 60.6 | 62.4 | 52.0 | 47.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Devout Bracers (16697) | 42.4 |  |  | 11.8 | 54.2 | 51.8 | 53.1 | 43.9 | 40.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Magister's Bindings (16683) | 38.7 |  |  | 11.8 | 50.5 | 49.2 | 49.7 | 41.3 | 39.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (35 of 1147 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Theramore Gloves (271948) | 238.7 |  |  |  | 238.7 | 233.5 | 232.2 | 202.8 | 199.0 | top, current |  |
| 2 | Feralheart Grips (226802) | 219.3 |  |  | 16.3 | 235.6 | 237.0 | 231.1 | 192.8 | 185.9 | top, guide |  |
| 3 | Devilsaur Gauntlets (15063) | 168.8 |  |  | 38.4 | 207.2 | 196.4 | 206.1 | 178.8 | 171.7 | top |  |
| 4 | Theramore Gloves (271949) | 204.9 |  |  |  | 204.9 | 200.6 | 199.5 | 174.1 | 171.0 | top |  |
| 5 | Timbermaw Brawlers (19049) | 203.6 |  |  |  | 203.6 | 197.7 | 200.3 | 176.2 | 172.0 | top |  |
| 6 | Shadowcraft Gloves (16712) | 165.0 |  |  | 23.5 | 188.4 | 184.0 | 184.3 | 160.6 | 156.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Cadaverous Gloves (14640) | 161.3 |  |  | 26.9 | 188.2 | 180.8 | 186.5 | 161.7 | 153.4 | top |  |
| 8 | Feralheart Fists (226793) | 170.9 |  |  | 16.3 | 187.2 | 182.3 | 183.7 | 159.1 | 154.2 | top |  |
| 9 | Quickdraw Gloves (18377) | 183.3 |  |  |  | 183.3 | 185.4 | 178.6 | 144.5 | 137.8 | top |  |
| 10 | Stormshroud Gloves (21278) | 139.5 |  |  | 7.2 | 146.7 | 185.0 | 108.6 | 120.0 | 112.7 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 11 | Panic Hands (260211) | 181.7 |  |  |  | 181.7 | 175.8 | 177.7 | 153.8 | 148.1 | top |  |
| 12 | Gargoyle Slashers (13957) | 170.3 |  |  |  | 170.3 | 158.9 | 168.6 | 139.6 | 131.2 | top |  |
| 13 | Slaghide Gauntlets of the Tiger (13258, suffix 709) | 169.9 |  |  |  | 169.9 | 166.9 | 166.8 | 142.0 | 139.1 | top |  |
| 13 | Slaghide Gauntlets of the Tiger (13258, suffix 710) | 170.1 |  |  |  | 170.1 | 166.9 | 167.1 | 142.4 | 139.3 | top, guide |  |
| 14 | Grimm's Packing Gloves (276395) | 129.1 |  |  |  | 129.1 | 167.4 | 88.9 | 108.3 | 95.8 | top |  |
| 15 | Dreadmist Wraps (16705) | 107.9 |  |  | 11.8 | 119.7 | 160.1 | 80.5 | 102.2 | 92.4 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Plaguebat Fur Gloves (18744) | 159.9 |  |  |  | 159.9 | 158.5 | 153.8 | 125.3 | 117.6 | top |  |
| 17 | Gordok's Gloves (18368) | 158.9 |  |  |  | 158.9 | 150.7 | 156.0 | 127.6 | 122.4 | top |  |
| 18 | Skul's Fingerbone Claws (13395) | 156.6 |  |  |  | 156.6 | 149.3 | 154.9 | 131.1 | 123.3 | top |  |
| 19 | Adventurer's Gloves of the Beast (10260, suffix 990353) | 154.9 |  |  |  | 154.9 | 149.0 | 150.8 | 126.4 | 119.1 | top |  |
| 19 | Adventurer's Gloves of the Tiger (10260, suffix 707) | 145.4 |  |  |  | 145.4 | 143.1 | 142.9 | 123.6 | 122.7 | top |  |
| 20 | Supreme Gloves of the Beast (15438, suffix 990353) | 154.9 |  |  |  | 154.9 | 149.0 | 150.8 | 126.4 | 119.1 | top |  |
| 20 | Supreme Gloves of the Tiger (15438, suffix 707) | 145.4 |  |  |  | 145.4 | 143.1 | 142.9 | 123.6 | 122.7 | top |  |
| 21 | Compound Gloves (287018) | 113.6 |  |  |  | 113.6 | 153.2 | 74.1 | 96.2 | 85.6 | top |  |
| 22 | Mighty Gauntlets of the Beast (10149, suffix 990373) | 146.7 |  |  |  | 146.7 | 140.8 | 142.7 | 118.9 | 111.5 | top |  |
| 22 | Mighty Gauntlets of the Tiger (10149, suffix 707) | 143.7 |  |  |  | 143.7 | 141.4 | 141.2 | 122.5 | 121.7 | top |  |
| 23 | Blight Leather Gloves (15708) | 146.2 |  |  |  | 146.2 | 142.6 | 142.6 | 121.6 | 118.1 | top |  |
| 24 | Grand Gauntlets of the Beast (15192, suffix 990373) | 146.1 |  |  |  | 146.1 | 140.3 | 142.1 | 118.6 | 111.1 | top |  |
| 24 | Grand Gauntlets of the Tiger (15192, suffix 705) | 139.7 |  |  |  | 139.7 | 137.6 | 137.3 | 118.7 | 118.0 | top |  |
| 25 | Nightshade Gloves of the Tiger (10225, suffix 705) | 139.2 |  |  |  | 139.2 | 137.1 | 136.7 | 118.3 | 117.6 | top |  |
| 40 | Feralheart Hands (226777) | 99.9 |  |  | 16.3 | 116.2 | 111.5 | 113.6 | 89.2 | 81.1 | set partner |  |
| 45 | Feralheart Gauntlets (226784) | 94.1 |  |  | 16.3 | 110.4 | 106.1 | 107.8 | 83.9 | 76.1 | set partner |  |
| 68 | Wildheart Gloves (16717) | 60.8 |  |  | 24.9 | 85.7 | 84.3 | 84.1 | 64.4 | 60.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Magister's Gloves (16684) | 56.0 |  |  | 11.8 | 67.8 | 65.0 | 66.5 | 53.6 | 48.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Devout Gloves (16692) | 55.4 |  |  | 11.8 | 67.2 | 64.2 | 65.7 | 52.9 | 48.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (33 of 955 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Girdle (226789) | 184.5 |  |  | 16.3 | 200.8 | 227.1 | 171.5 | 173.1 | 165.4 | top, guide |  |
| 2 | Feralheart Waistguard (226797) | 208.8 |  |  | 16.3 | 225.1 | 222.7 | 218.8 | 186.0 | 174.7 | top, guide |  |
| 3 | Shifter's Belt (272396) | 216.2 |  |  |  | 216.2 | 211.7 | 211.1 | 186.7 | 184.3 | top, current |  |
| 4 | Might of the Timbermaw (19044) | 195.6 |  |  |  | 195.6 | 189.9 | 192.6 | 171.1 | 167.5 | top |  |
| 5 | Highlander's Leather Girdle (20045) | 178.3 |  |  | 16.9 | 195.2 | 184.1 | 194.4 | 166.1 | 158.6 | top |  |
| 6 | Cadaverous Belt (14636) | 165.6 |  |  | 26.9 | 192.5 | 186.4 | 191.2 | 165.7 | 159.5 | top |  |
| 7 | Shadowcraft Belt (16713) | 158.2 |  |  | 23.5 | 181.6 | 177.4 | 177.7 | 156.2 | 152.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Girdle of Beastial Fury (11686) | 180.7 |  |  |  | 180.7 | 177.6 | 177.6 | 151.1 | 141.4 | top |  |
| 9 | Serpentine Sash (13118) | 170.0 |  |  |  | 170.0 | 164.6 | 165.6 | 142.8 | 137.4 | top |  |
| 10 | Stormpike Leather Girdle (19093) | 168.7 |  |  |  | 168.7 | 162.3 | 164.9 | 141.2 | 134.4 | top |  |
| 11 | Dinosaur Hide Belt (287040) | 162.5 |  |  |  | 162.5 | 156.3 | 157.1 | 128.2 | 118.4 | top, guide |  |
| 12 | Veilpiercer Girdle (280070) | 159.0 |  |  |  | 159.0 | 161.0 | 152.1 | 120.4 | 110.0 | top |  |
| 13 | Vosh'gajin's Strand (13962) | 159.8 |  |  |  | 159.8 | 159.4 | 157.9 | 122.1 | 118.1 | top |  |
| 14 | Frostbite Girdle (14502) | 159.4 |  |  |  | 159.4 | 154.6 | 154.3 | 130.2 | 124.4 | top |  |
| 15 | Cloudrunner Girdle (13252) | 159.3 |  |  |  | 159.3 | 156.5 | 156.4 | 133.2 | 130.1 | top, guide |  |
| 16 | Nagmara's Whipping Belt (11866) | 159.1 |  |  |  | 159.1 | 159.0 | 153.8 | 123.2 | 110.9 | top |  |
| 17 | Belt of the Trickster (22325) | 152.6 |  |  |  | 152.6 | 150.7 | 147.2 | 125.3 | 123.4 | top |  |
| 18 | Feralheart Sash (226772) | 130.8 |  |  | 16.3 | 147.1 | 138.0 | 145.6 | 118.0 | 110.9 | top |  |
| 19 | Highlander's Leather Girdle (20115) | 144.6 |  |  |  | 144.6 | 135.0 | 143.7 | 118.8 | 112.3 | top |  |
| 20 | Flamescarred Girdle (13526) | 142.8 |  |  |  | 142.8 | 135.8 | 138.3 | 103.0 | 92.7 | top |  |
| 21 | Adventurer's Belt of the Tiger (10259, suffix 707) | 139.1 |  |  |  | 139.1 | 137.0 | 136.8 | 119.5 | 119.1 | top |  |
| 22 | Supreme Sash of the Tiger (15434, suffix 707) | 138.6 |  |  |  | 138.6 | 136.4 | 136.3 | 119.2 | 118.8 | top |  |
| 24 | Hivethrasher's Girdle (275614) | 139.4 |  |  |  | 139.4 | 132.6 | 134.6 | 109.6 | 99.8 | guide |  |
| 25 | Clutch of Andros (13956) | 97.6 |  |  |  | 97.6 | 139.1 | 59.1 | 82.1 | 73.7 | top |  |
| 26 | Ban'thok Sash (11662) | 96.7 |  |  |  | 96.7 | 137.9 | 58.1 | 82.4 | 74.1 | top |  |
| 27 | Mighty Girdle of the Tiger (10145, suffix 705) | 134.1 |  |  |  | 134.1 | 132.1 | 131.7 | 115.0 | 114.7 | top |  |
| 28 | Nightshade Girdle of the Tiger (10221, suffix 705) | 132.9 |  |  |  | 132.9 | 131.0 | 130.6 | 114.3 | 114.1 | top |  |
| 30 | Highlander's Lizardhide Girdle (20046) | 125.9 |  |  | 8.8 | 134.7 | 126.3 | 133.4 | 105.0 | 97.9 | set partner |  |
| 43 | Feralheart Cord (226780) | 96.7 |  |  | 16.3 | 113.0 | 108.2 | 110.3 | 86.7 | 78.4 | set partner |  |
| 46 | Wildheart Belt (16716) | 81.9 |  |  | 24.9 | 106.8 | 103.1 | 104.7 | 83.7 | 77.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Dreadmist Belt (16702) | 59.2 |  |  | 11.8 | 71.0 | 68.1 | 69.7 | 57.5 | 53.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Magister's Belt (16685) | 47.0 |  |  | 11.8 | 58.8 | 57.0 | 58.0 | 47.0 | 44.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Devout Belt (16696) | 40.0 |  |  | 11.8 | 51.8 | 50.3 | 51.2 | 40.6 | 37.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (37 of 1294 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Legguards (226799) | 307.0 |  |  | 16.3 | 323.3 | 316.9 | 314.2 | 263.9 | 244.7 | top, guide |  |
| 2 | Sentinel's Leather Pants (22749) | 317.5 |  |  |  | 317.5 | 304.6 | 308.7 | 259.0 | 248.0 | top, current |  |
| 3 | Plaguehound Leggings (18736) | 247.8 |  |  |  | 247.8 | 290.6 | 203.4 | 207.2 | 201.8 | top |  |
| 4 | Blademaster Leggings (12963) | 247.8 |  |  |  | 247.8 | 290.2 | 212.1 | 203.9 | 203.0 | top |  |
| 5 | Sentinel's Lizardhide Pants (22750) | 287.6 |  |  |  | 287.6 | 276.0 | 282.8 | 237.6 | 223.5 | top |  |
| 6 | Devilsaur Leggings (15062) | 231.7 |  |  | 38.4 | 270.1 | 256.5 | 268.4 | 231.5 | 221.4 | top |  |
| 7 | Warbear Woolies (15065) | 269.0 |  |  |  | 269.0 | 261.0 | 264.7 | 232.7 | 227.0 | top, guide |  |
| 8 | Cadaverous Leggings (14638) | 232.8 |  |  | 26.9 | 259.7 | 250.3 | 257.2 | 219.6 | 209.0 | top |  |
| 9 | Warstrife Leggings (11821) | 251.1 |  |  |  | 251.1 | 250.3 | 244.9 | 197.6 | 186.7 | top, guide |  |
| 10 | Feralheart Trousers (226791) | 229.0 |  |  | 16.3 | 245.4 | 236.9 | 240.8 | 203.9 | 193.9 | top |  |
| 11 | Defias Enforcer's Legguards (276746) | 203.6 |  |  |  | 203.6 | 243.8 | 161.7 | 165.3 | 161.5 | top, unvalued: set not in the sim |  |
| 12 | Shadowcraft Pants (16709) | 207.5 |  |  | 23.5 | 230.9 | 227.1 | 223.6 | 190.0 | 184.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Leggings of Freedom and Sorrow (270115) | 218.8 |  |  |  | 218.8 | 218.9 | 210.0 | 169.6 | 158.1 | top |  |
| 14 | Unbridled Leggings (18298) | 210.4 |  |  |  | 210.4 | 208.0 | 204.0 | 162.5 | 146.6 | top |  |
| 15 | Adventurer's Legguards of the Beast (10262, suffix 990574) | 207.2 |  |  |  | 207.2 | 199.1 | 201.7 | 167.6 | 157.2 | top |  |
| 15 | Adventurer's Legguards of the Tiger (10262, suffix 723) | 205.2 |  |  |  | 205.2 | 202.1 | 201.5 | 174.1 | 173.0 | top |  |
| 16 | Mighty Leggings of the Beast (10152, suffix 990574) | 206.1 |  |  |  | 206.1 | 198.0 | 200.6 | 166.9 | 156.6 | top |  |
| 16 | Mighty Leggings of the Tiger (10152, suffix 723) | 204.1 |  |  |  | 204.1 | 201.0 | 200.4 | 173.4 | 172.3 | top |  |
| 17 | Supreme Leggings of the Beast (15440, suffix 990574) | 206.1 |  |  |  | 206.1 | 198.0 | 200.6 | 166.9 | 156.6 | top |  |
| 17 | Supreme Leggings of the Tiger (15440, suffix 723) | 204.1 |  |  |  | 204.1 | 201.0 | 200.4 | 173.4 | 172.3 | top |  |
| 18 | Nightshade Leggings of the Beast (10227, suffix 990574) | 204.9 |  |  |  | 204.9 | 196.9 | 199.5 | 166.2 | 155.9 | top |  |
| 18 | Nightshade Leggings of the Champion (10227, suffix 990575) | 202.5 |  |  |  | 202.5 | 197.4 | 196.7 | 157.9 | 142.5 | top |  |
| 18 | Nightshade Leggings of the Tiger (10227, suffix 720) | 196.4 |  |  |  | 196.4 | 193.4 | 192.8 | 166.2 | 165.0 | top |  |
| 19 | Grand Legguards of the Beast (15194, suffix 990574) | 203.8 |  |  |  | 203.8 | 195.8 | 198.4 | 165.4 | 155.3 | top |  |
| 19 | Grand Legguards of the Champion (15194, suffix 990575) | 201.4 |  |  |  | 201.4 | 196.3 | 195.6 | 157.1 | 141.9 | top |  |
| 19 | Grand Legguards of the Tiger (15194, suffix 720) | 195.2 |  |  |  | 195.2 | 192.3 | 191.7 | 165.5 | 164.3 | top |  |
| 20 | Cured Staghide Leggings (276339) | 196.3 |  |  |  | 196.3 | 198.5 | 188.2 | 150.4 | 140.2 | top |  |
| 21 | Peerless Leggings of the Champion (15431, suffix 990543) | 196.6 |  |  |  | 196.6 | 191.8 | 191.0 | 153.4 | 138.7 | top |  |
| 21 | Peerless Leggings of the Tiger (15431, suffix 717) | 187.0 |  |  |  | 187.0 | 184.1 | 183.6 | 157.9 | 156.7 | top |  |
| 22 | Wildheart Kilt (16719) | 170.8 |  |  | 24.9 | 195.7 | 187.8 | 192.7 | 159.2 | 148.3 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Traveler's Leggings (8300) | 188.1 |  |  |  | 188.1 | 185.2 | 184.7 | 158.7 | 157.3 | top |  |
| 27 | Stormshroud Pants (15057) | 179.2 |  |  | 7.2 | 186.4 | 177.9 | 187.0 | 146.7 | 145.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 41 | Magister's Leggings (16687) | 116.5 |  |  | 11.8 | 128.3 | 164.2 | 92.7 | 106.5 | 96.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Feralheart Pants (226787) | 139.7 |  |  | 16.3 | 156.0 | 149.5 | 152.0 | 116.5 | 104.9 | set partner |  |
| 51 | Feralheart Kilt (226779) | 137.1 |  |  | 16.3 | 153.5 | 147.4 | 149.9 | 115.0 | 104.1 | set partner |  |
| 87 | Dreadmist Leggings (16699) | 92.2 |  |  | 11.8 | 104.0 | 98.7 | 101.5 | 81.6 | 73.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Devout Skirt (16694) | 82.1 |  |  | 11.8 | 93.9 | 89.5 | 91.7 | 72.9 | 65.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (31 of 1087 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drudge Boots (21532) | 247.7 |  |  |  | 247.7 | 239.4 | 241.7 | 205.0 | 195.0 | top, current |  |
| 2 | Feralheart Treads (226803) | 227.3 |  |  | 16.3 | 243.6 | 235.3 | 237.5 | 201.1 | 187.0 | top, guide |  |
| 3 | Highlander's Leather Boots (20052) | 189.3 |  |  | 16.9 | 206.3 | 199.5 | 201.2 | 170.1 | 160.9 | top |  |
| 4 | Shadowcraft Boots (16711) | 171.3 |  |  | 23.5 | 194.7 | 205.9 | 178.0 | 163.6 | 159.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Feralheart Walkers (226794) | 187.7 |  |  | 16.3 | 204.1 | 197.9 | 200.1 | 170.9 | 163.9 | top |  |
| 6 | Boots of Ferocity (22472) | 201.7 |  |  |  | 201.7 | 199.6 | 196.0 | 163.0 | 153.3 | top, guide |  |
| 7 | Cadaverous Walkers (14641) | 171.4 |  |  | 26.9 | 198.3 | 188.9 | 194.6 | 163.7 | 150.7 | top, guide |  |
| 8 | Dawn Treaders (19052) | 194.7 |  |  |  | 194.7 | 187.8 | 189.5 | 161.2 | 153.5 | top |  |
| 9 | Dunestalker's Boots (20715) | 190.1 |  |  |  | 190.1 | 186.0 | 185.1 | 158.2 | 154.3 | top |  |
| 10 | Highlander's Lizardhide Boots (20053) | 176.9 |  |  | 8.8 | 185.7 | 178.7 | 181.4 | 150.1 | 140.2 | top |  |
| 11 | Ash Covered Boots (18716) | 183.7 |  |  |  | 183.7 | 184.9 | 179.0 | 143.6 | 140.1 | top, guide |  |
| 12 | Coal Miner Boots (18043) | 176.1 |  |  |  | 176.1 | 170.2 | 171.4 | 137.0 | 124.3 | top |  |
| 13 | Apprentice's Protective Treads (280078) | 174.4 |  |  |  | 174.4 | 165.6 | 170.6 | 140.6 | 134.7 | top |  |
| 14 | Swiftwalker Boots (12553) | 173.5 |  |  |  | 173.5 | 170.8 | 168.3 | 143.3 | 140.8 | top |  |
| 15 | Ravasaur Hide Footpads (279905) | 171.9 |  |  |  | 171.9 | 170.0 | 167.0 | 132.4 | 119.8 | top |  |
| 16 | Pads of the Dread Wolf (13210) | 171.2 |  |  |  | 171.2 | 162.7 | 168.7 | 141.7 | 131.9 | top |  |
| 17 | Shadefiend Boots (11675) | 170.4 |  |  |  | 170.4 | 164.6 | 166.3 | 140.8 | 134.3 | top |  |
| 18 | Mongoose Boots (18506) | 168.9 |  |  |  | 168.9 | 166.8 | 163.0 | 136.7 | 134.2 | top |  |
| 19 | Supreme Shoes of the Beast (15435, suffix 990353) | 160.6 |  |  |  | 160.6 | 154.5 | 156.4 | 130.1 | 122.4 | top |  |
| 19 | Supreme Shoes of the Tiger (15435, suffix 708) | 154.3 |  |  |  | 154.3 | 151.9 | 151.5 | 130.2 | 129.2 | top |  |
| 20 | Highlander's Leather Boots (20112) | 158.8 |  |  |  | 158.8 | 153.5 | 154.4 | 128.2 | 121.0 | top |  |
| 23 | Adventurer's Boots of the Tiger (10257, suffix 705) | 147.2 |  |  |  | 147.2 | 144.9 | 144.4 | 123.5 | 122.2 | top |  |
| 24 | Mighty Boots of the Tiger (10146, suffix 705) | 146.0 |  |  |  | 146.0 | 143.7 | 143.3 | 122.7 | 121.6 | top |  |
| 25 | Defias Enforcer's Prowlers (287021) | 152.3 |  |  |  | 152.3 | 144.2 | 149.5 | 124.0 | 113.9 | unvalued: set not in the sim |  |
| 44 | Feralheart Galoshes (226774) | 111.5 |  |  | 16.3 | 127.9 | 122.9 | 125.1 | 97.1 | 88.2 | set partner |  |
| 47 | Feralheart Sandals (226781) | 107.7 |  |  | 16.3 | 124.1 | 119.2 | 121.0 | 93.2 | 84.3 | set partner |  |
| 48 | Wildheart Boots (16715) | 97.1 |  |  | 24.9 | 122.0 | 117.5 | 119.1 | 94.0 | 85.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Dreadmist Sandals (16704) | 87.2 |  |  | 11.8 | 99.0 | 93.3 | 96.4 | 79.3 | 70.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Devout Sandals (16691) | 61.6 |  |  | 11.8 | 73.4 | 70.1 | 71.7 | 57.5 | 52.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Magister's Boots (16682) | 56.9 |  |  | 11.8 | 68.7 | 66.0 | 67.4 | 53.7 | 49.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Stormcloth Boots (10039) | 58.0 |  |  |  | 58.0 | 54.4 | 56.2 | 44.3 | 38.8 | unvalued: set not in the sim |  |

## finger (35 of 960 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 129.8 |  |  |  | 129.8 | 165.9 | 93.0 | 120.7 | 114.3 | top, current |  |
| 2 | Cutthroat's Signet (272408) | 107.4 |  |  |  | 107.4 | 151.1 | 67.7 | 100.5 | 97.9 | top, current |  |
| 3 | Blackstone Ring (17713) | 87.9 |  |  |  | 87.9 | 129.6 | 50.8 | 84.6 | 79.3 | top |  |
| 4 | Venomvessel Ring (280015) | 75.8 |  |  |  | 75.8 | 121.8 | 33.8 | 69.6 | 62.2 | top |  |
| 5 | Tarnished Elven Ring (18500) | 70.2 |  |  |  | 70.2 | 115.9 | 31.9 | 67.7 | 67.0 | top |  |
| 6 | Myrmidon's Signet (2246) | 111.2 |  |  |  | 111.2 | 105.4 | 109.2 | 102.5 | 98.0 | top |  |
| 7 | Rune Band of Wizardry (22339) | 62.8 |  |  |  | 62.8 | 105.4 | 25.1 | 58.7 | 53.0 | top |  |
| 8 | Protector's Band (19514) | 99.8 |  |  |  | 99.8 | 96.8 | 98.3 | 94.7 | 94.5 | top |  |
| 9 | Ring of Awareness (272409) | 96.2 |  |  |  | 96.2 | 98.5 | 92.9 | 80.2 | 73.0 | top, guide |  |
| 10 | Ezra's Seal of Authenticity (276396) | 91.2 |  |  |  | 91.2 | 90.1 | 90.2 | 79.9 | 76.4 | top |  |
| 11 | Band of the Steadfast Hero (22331) | 90.3 |  |  |  | 90.3 | 90.8 | 87.4 | 76.0 | 68.8 | top, guide |  |
| 12 | Magni's Will (12548) | 87.0 |  |  |  | 87.0 | 78.9 | 87.5 | 79.8 | 77.2 | top |  |
| 13 | Band of the Ogre King (18522) | 86.8 |  |  |  | 86.8 | 81.0 | 86.3 | 81.2 | 76.5 | top |  |
| 14 | Signet of the Soulless Rider (284102) | 66.2 |  |  |  | 66.2 | 86.5 | 48.6 | 66.3 | 64.7 | top, unvalued: set not in the sim |  |
| 15 | Channeler's Ring (272406) | 41.1 |  |  |  | 41.1 | 86.0 | 4.5 | 40.2 | 37.4 | top |  |
| 16 | Painweaver Band (13098) | 85.2 |  |  |  | 85.2 | 77.0 | 85.5 | 77.4 | 74.5 | top |  |
| 17 | Band of Flesh (13373) | 84.3 |  |  |  | 84.3 | 78.8 | 82.4 | 74.8 | 68.8 | top, guide |  |
| 18 | Ring of Demonic Guile (18314) | 38.7 |  |  |  | 38.7 | 83.6 | 1.9 | 37.8 | 34.9 | top |  |
| 19 | Magma Forged Band (22255) | 83.1 |  |  |  | 83.1 | 81.2 | 81.3 | 78.1 | 78.5 | top |  |
| 20 | Drakeclaw Band of the Tiger (10795, suffix 695) | 79.5 |  |  |  | 79.5 | 81.7 | 77.8 | 73.3 | 73.9 | top |  |
| 20 | Drakeclaw Band of the Tiger (10795, suffix 694) | 79.3 |  |  |  | 79.3 | 81.7 | 77.4 | 72.9 | 73.7 | top |  |
| 21 | Queen Guard's Royal Seal (284282) | 80.8 |  |  |  | 80.8 | 78.2 | 79.8 | 77.1 | 76.9 | top |  |
| 22 | Protector's Band (19516) | 80.6 |  |  |  | 80.6 | 78.2 | 79.5 | 76.7 | 76.7 | top |  |
| 23 | Ouroboros Ring (260216) | 77.4 |  |  |  | 77.4 | 71.9 | 76.2 | 67.3 | 60.4 | top, guide |  |
| 24 | Opal Ring of the Beast (11980, suffix 990309) | 75.7 |  |  |  | 75.7 | 72.2 | 73.9 | 69.2 | 66.5 | top |  |
| 24 | Opal Ring of the Tiger (11980, suffix 699) | 72.0 |  |  |  | 72.0 | 71.4 | 71.3 | 70.6 | 73.3 | top |  |
| 25 | Prismatic Band of the Beast (12017, suffix 990309) | 75.7 |  |  |  | 75.7 | 72.2 | 73.9 | 69.2 | 66.5 | top |  |
| 25 | Prismatic Band of the Tiger (12017, suffix 698) | 68.8 |  |  |  | 68.8 | 68.1 | 68.3 | 67.6 | 70.1 | top |  |
| 26 | Theramore Signet (271908) | 75.4 |  |  |  | 75.4 | 69.6 | 74.1 | 68.1 | 62.3 | top |  |
| 27 | Innervating Band (18701) | 75.2 |  |  |  | 75.2 | 74.0 | 72.3 | 68.6 | 68.9 | top |  |
| 28 | Don Mauricio's Band of Domination (22433) | 72.1 |  |  |  | 72.1 | 64.3 | 72.0 | 63.7 | 60.5 | top |  |
| 36 | Naglering (11669) | 60.5 | 7.0 |  |  | 67.5 | 67.8 | 64.8 | 53.8 | 46.9 | guide |  |
| 44 | Ring of Demonic Potency (18315) | 60.6 |  |  |  | 60.6 | 62.8 | 57.5 | 47.0 | 40.5 | guide |  |
| 58 | Ring of Protection (15855) | 48.7 |  |  |  | 48.7 | 45.1 | 47.3 | 38.1 | 31.5 | guide |  |
| 123 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (66 of 109 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 306.1 |  |  | 306.1 | 306.1 | 306.1 | 306.1 | 306.1 | top, current |  |
| 2 | Adaptive Combat Assistant (272437) | 124.7 | 32.6 |  |  | 157.3 | 191.4 | 156.8 | 154.5 | 162.8 | top, current |  |
| 3 | Everlook Pathcarver (274759) | 0.0 | 164.9 |  |  | 164.9 | 164.9 | 165.2 | 165.4 | 164.9 | top |  |
| 4 | Everlook Delivery Bot (274760) | 0.0 | 157.8 |  |  | 157.8 | 157.8 | 157.8 | 157.8 | 157.8 | top |  |
| 5 | Blackhand's Breadth (13965) | 39.0 | 109.5 |  |  | 148.5 | 143.7 | 149.4 | 144.8 | 145.1 | top |  |
| 6 | Smokey's Lighter (13171) | 0.0 | 105.4 |  |  | 105.4 | 105.4 | 105.4 | 105.4 | 105.4 | top |  |
| 7 | Heart of Wyrmthalak (22321) | 18.7 | 84.5 |  |  | 103.2 | 99.6 | 103.3 | 98.1 | 98.2 | top, guide |  |
| 8 | Smolderweb's Eye (13213) | 38.4 |  |  |  | 38.4 | 83.2 | 1.4 | 37.7 | 34.4 | top |  |
| 9 | Cleansed Vilebranch Medallion (270275) | 48.7 |  |  |  | 48.7 | 79.1 | 23.2 | 48.3 | 46.1 | top, guide |  |
| 10 | Darkmoon Card: Maelstrom (19289) | 0.0 | 78.4 |  |  | 78.4 | 78.4 | 78.4 | 78.4 | 78.4 | top, guide |  |
| 11 | Darkmoon Card: Heroism (19287) | 0.0 | 74.2 |  |  | 74.2 | 74.2 | 74.2 | 74.2 | 74.2 | top |  |
| 12 | Golden Banana (270226) | 0.0 | 73.6 |  |  | 73.6 | 73.6 | 73.6 | 73.6 | 73.6 | top |  |
| 13 | Flamebreak Talisman (280071) | 24.5 | 43.8 |  |  | 68.3 | 63.5 | 68.4 | 61.6 | 61.7 | top |  |
| 14 | Defender's Grip Stabilizer (272440) | 55.9 |  |  |  | 55.9 | 65.2 | 52.0 | 39.2 | 34.0 | top, guide |  |
| 15 | Behemoth Bones (280065) | 53.0 |  |  |  | 53.0 | 50.6 | 54.0 | 53.5 | 53.6 | top |  |
| 16 | Stormpike Insignia Rank 6 (17904) | 45.2 |  |  |  | 45.2 | 51.6 | 47.8 | 36.8 | 45.0 | top, unvalued: unmodelled use |  |
| 17 | Counterattack Lodestone (18537) | 46.8 |  |  |  | 46.8 | 44.7 | 47.6 | 47.2 | 47.3 | top |  |
| 18 | Hand of Justice (11815) | 18.7 | 28.4 |  |  | 47.1 | 46.3 | 47.5 | 47.3 | 47.3 | top, guide |  |
| 19 | Cannonball Runner (13382) | 19.2 |  |  |  | 19.2 | 41.6 | 0.7 | 18.8 | 17.2 | top, guide: unmodelled use |  |
| 20 | The Lion Horn of Stormwind (14557) | 34.4 |  |  |  | 34.4 | 40.1 | 32.0 | 24.1 | 20.9 | top, guide |  |
| 21 | Scalding Flamehoof (280074) | 38.5 |  |  |  | 38.5 | 37.2 | 37.9 | 36.1 | 35.7 | top |  |
| 22 | Lucky Shovelnose Tuft (280060) | 36.9 |  |  |  | 36.9 | 35.2 | 37.6 | 37.3 | 37.3 | top |  |
| 23 | Shen'dralar Relic (277559) | 37.6 |  |  |  | 37.6 | 33.0 | 36.7 | 30.8 | 27.4 | top |  |
| 24 | Thaelemaches' Talisman (276337) | 36.7 |  |  |  | 36.7 | 33.8 | 37.3 | 34.6 | 34.7 | top |  |
| 25 | Talisman of Arathor (20071) | 36.7 |  |  |  | 36.7 | 33.2 | 35.3 | 31.0 | 26.7 | unvalued: unmodelled use |  |
| 26 | Linken's Boomerang (11905) | 0.0 | 36.5 |  |  | 36.5 | 36.5 | 36.5 | 36.5 | 36.5 | top |  |
| 28 | Vigilance Charm (18370) | 33.7 |  |  |  | 33.7 | 32.2 | 34.3 | 34.0 | 34.0 | guide |  |
| 30 | Talisman of Arathor (21117) | 30.5 |  |  |  | 30.5 | 27.7 | 29.4 | 25.9 | 22.2 | unvalued: unmodelled use |  |
| 34 | Force of Will (11810) | 17.2 | 6.4 |  |  | 23.6 | 26.5 | 22.4 | 18.5 | 16.9 | guide |  |
| 36 | Hyper-Radiant Flame Reflector (18638) | 25.9 |  |  |  | 25.9 | 20.9 | 26.0 | 18.9 | 19.0 | unvalued: unmodelled use |  |
| 38 | Mark of Tyranny (13966) | 22.6 |  |  |  | 22.6 | 25.8 | 23.9 | 18.4 | 22.5 | guide |  |
| 39 | Stormpike Insignia Rank 3 (17901) | 22.6 |  |  |  | 22.6 | 25.8 | 23.9 | 18.4 | 22.5 | unvalued: unmodelled use |  |
| 40 | Stormpike Insignia Rank 4 (17902) | 22.6 |  |  |  | 22.6 | 25.8 | 23.9 | 18.4 | 22.5 | unvalued: unmodelled use |  |
| 41 | Stormpike Insignia Rank 5 (17903) | 22.6 |  |  |  | 22.6 | 25.8 | 23.9 | 18.4 | 22.5 | unvalued: unmodelled use |  |
| 42 | Arena Grand Master (19024) | 22.6 |  |  |  | 22.6 | 25.8 | 23.9 | 18.4 | 22.5 | unvalued: unmodelled use |  |
| 44 | Mark of the Chosen (17774) | 0.0 | 25.6 |  |  | 25.6 | 25.6 | 25.6 | 25.6 | 25.6 | guide |  |
| 48 | Bolt's Charged Eyeball (280032) | 0.0 | 21.1 |  |  | 21.1 | 21.1 | 21.1 | 21.1 | 21.1 | guide |  |
| 57 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.2 | 0.3 | 0.0 | unvalued: unmodelled use |  |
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
| 72 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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
| 89 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 94 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 102 | Thunderbrew's Boot Flask (744) | -0.1 |  |  |  | -0.1 | -0.1 | -0.1 | -0.1 | -0.1 | unvalued: unmodelled use |  |
| 103 | Ankh of Life (1713) | -0.2 |  |  |  | -0.2 | -0.2 | -0.2 | -0.2 | -0.2 | unvalued: unmodelled use |  |

## mainhand (62 of 865 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 69.7 | 684.6 |  |  | 754.4 | 752.5 | 754.8 | 754.2 | 755.4 | top, top two-hand, guide |  |
| 2 | The Unstoppable Force (19323) | 190.5 |  |  |  | 190.5 | 173.3 | 191.6 | 175.7 | 170.3 | top, top two-hand, current: unmodelled chance on hit | yes |
| 3 | Impervious Giant (11921) | 156.2 |  |  |  | 156.2 | 188.3 | 118.4 | 139.9 | 130.1 | top, top two-hand, guide |  |
| 4 | Hammer of Thundering Hooves (280018) | 171.7 |  |  |  | 171.7 | 158.5 | 172.3 | 160.8 | 155.1 | top, top two-hand |  |
| 5 | Ironbark Staff (20069) | 171.0 |  |  |  | 171.0 | 154.7 | 171.9 | 150.4 | 142.2 | top, top two-hand |  |
| 6 | Enchanted Battlehammer (12776) | 76.9 |  |  |  | 76.9 | 166.4 | 2.7 | 75.1 | 68.8 | top, top two-hand |  |
| 7 | Pylon Poker (287046) | 122.4 |  |  |  | 122.4 | 163.4 | 86.9 | 122.4 | 119.3 | top, top two-hand |  |
| 8 | Lord Valthalak's Staff of Command (22335) | 120.2 |  |  |  | 120.2 | 158.4 | 82.1 | 109.8 | 99.4 | top, top two-hand |  |
| 9 | Greenhammer (279261) | 100.5 |  |  |  | 100.5 | 142.6 | 61.1 | 92.7 | 87.2 | top one-hand, top, guide |  |
| 10 | Staff of Sorrow (280082) | 73.3 |  |  |  | 73.3 | 140.0 | 18.8 | 72.3 | 67.9 | top, top two-hand |  |
| 11 | Ironfoe (11684) | 0.0 | 138.9 |  |  | 138.9 | 138.9 | 138.9 | 138.9 | 138.9 | top, top one-hand |  |
| 12 | Fist of Omokk (13167) | 134.3 |  |  |  | 134.3 | 126.5 | 134.8 | 129.7 | 125.4 | top, top two-hand |  |
| 13 | Slavedriver's Cane (13372) | 134.3 |  |  |  | 134.3 | 126.5 | 134.8 | 129.7 | 125.4 | top, top two-hand |  |
| 14 | Alcaz Willcrusher (276732) | 128.9 |  |  |  | 128.9 | 124.3 | 132.4 | 121.7 | 126.2 | top, top two-hand |  |
| 15 | Bonecrusher (18420) | 126.5 |  |  |  | 126.5 | 117.8 | 129.1 | 123.7 | 124.1 | top, top two-hand |  |
| 16 | Unyielding Maul (18531) | 127.0 |  |  |  | 127.0 | 128.9 | 121.5 | 95.7 | 80.5 | top, top two-hand, guide |  |
| 17 | Fierce Mauler of the Beast (15266, suffix 990574) | 126.3 |  |  |  | 126.3 | 120.3 | 123.4 | 115.5 | 111.0 | top, top two-hand |  |
| 17 | Fierce Mauler of the Champion (15266, suffix 990575) | 123.9 |  |  |  | 123.9 | 120.8 | 120.6 | 107.2 | 97.6 | top |  |
| 17 | Fierce Mauler of the Tiger (15266, suffix 720) | 117.8 |  |  |  | 117.8 | 116.8 | 116.7 | 115.6 | 120.0 | top |  |
| 18 | Brutehammer of the Beast (15267, suffix 990574) | 126.3 |  |  |  | 126.3 | 120.3 | 123.4 | 115.5 | 111.0 | top, top two-hand |  |
| 18 | Brutehammer of the Champion (15267, suffix 990575) | 123.9 |  |  |  | 123.9 | 120.8 | 120.6 | 107.2 | 97.6 | top |  |
| 18 | Brutehammer of the Tiger (15267, suffix 720) | 117.8 |  |  |  | 117.8 | 116.8 | 116.7 | 115.6 | 120.0 | top, top two-hand |  |
| 19 | Mastersmith's Hammer (18048) | 84.8 |  |  |  | 84.8 | 125.9 | 47.4 | 79.6 | 72.8 | top one-hand, top |  |
| 20 | Hand of the Zealous (276397) | 122.7 |  |  |  | 122.7 | 111.0 | 122.3 | 108.9 | 101.6 | top |  |
| 21 | Blanchard's Stout (13046) | 120.3 |  |  |  | 120.3 | 111.7 | 120.0 | 112.0 | 106.7 | top |  |
| 22 | Solstice Staff of the Beast (15278, suffix 990542) | 119.9 |  |  |  | 119.9 | 114.3 | 117.0 | 109.5 | 105.3 | top |  |
| 22 | Solstice Staff of the Tiger (15278, suffix 717) | 111.2 |  |  |  | 111.2 | 110.3 | 110.2 | 109.2 | 113.4 | top |  |
| 23 | Headmaster's Charge (13937) | 112.3 | 5.1 |  |  | 117.4 | 107.8 | 115.1 | 103.8 | 92.8 | top |  |
| 24 | Wild Malleus (260215) | 115.3 |  |  |  | 115.3 | 110.9 | 113.4 | 108.4 | 106.7 | top |  |
| 25 | Painbringer of the Beast (15265, suffix 990545) | 113.7 |  |  |  | 113.7 | 108.3 | 111.0 | 103.9 | 99.8 | top |  |
| 25 | Painbringer of the Tiger (15265, suffix 717) | 111.2 |  |  |  | 111.2 | 110.3 | 110.2 | 109.2 | 113.4 | top |  |
| 26 | Magus Long Staff of the Beast (15276, suffix 990545) | 113.7 |  |  |  | 113.7 | 108.3 | 111.0 | 103.9 | 99.8 | top |  |
| 26 | Magus Long Staff of the Tiger (15276, suffix 717) | 111.2 |  |  |  | 111.2 | 110.3 | 110.2 | 109.2 | 113.4 | top |  |
| 27 | Shadowblade (2163) | 54.3 | 12.3 |  |  | 66.6 | 111.8 | 28.9 | 64.9 | 63.0 | top one-hand |  |
| 29 | Backbreaker of the Tiger (15264, suffix 714) | 104.7 |  |  |  | 104.7 | 103.9 | 103.8 | 102.7 | 106.7 | top |  |
| 40 | Sageclaw (20070) | 88.2 |  |  |  | 88.2 | 79.9 | 89.1 | 79.8 | 76.6 | top one-hand |  |
| 41 | Swiftstrike Cudgel (11964) | 46.6 |  |  |  | 46.6 | 82.9 | 16.4 | 45.1 | 43.8 | top one-hand |  |
| 46 | Spire of the Stoneshaper (12532) | 76.7 |  |  |  | 76.7 | 70.5 | 75.6 | 67.6 | 60.6 | unvalued: unmodelled use |  |
| 48 | Fist of Revelation (280077) | 50.8 |  |  |  | 50.8 | 75.5 | 28.3 | 47.7 | 43.6 | top one-hand |  |
| 50 | Grove Subjugator's Blade (287034) | 73.3 |  |  |  | 73.3 | 66.0 | 74.3 | 67.1 | 65.2 | top one-hand |  |
| 52 | Might of Hakkar (10838) | 52.8 |  |  |  | 52.8 | 72.0 | 33.0 | 47.2 | 41.6 | top one-hand |  |
| 53 | Bloodfist (11744) | 37.0 | 32.5 |  |  | 69.5 | 66.9 | 69.2 | 66.9 | 64.7 | top one-hand |  |
| 54 | Lefty's Brass Knuckle (22317) | 65.1 |  |  |  | 65.1 | 65.0 | 64.1 | 63.4 | 66.4 | top one-hand |  |
| 57 | Timeworn Mace (18376) | 64.2 |  |  |  | 64.2 | 59.7 | 63.4 | 57.2 | 52.1 | top one-hand |  |
| 58 | Mass of McGowan (13006) | 64.2 |  |  |  | 64.2 | 59.8 | 63.7 | 59.9 | 56.3 | top one-hand |  |
| 60 | Hammer of the Vesper (18683) | 63.6 |  |  |  | 63.6 | 58.9 | 62.8 | 58.2 | 53.9 | top one-hand |  |
| 61 | Enchanted Azsharite Felbane Staff (10698) | 62.3 |  |  |  | 62.3 | 59.6 | 63.5 | 63.0 | 63.0 | unvalued: unmodelled use |  |
| 62 | Tunnelweb Pincer (280085) | 63.4 |  |  |  | 63.4 | 59.7 | 62.1 | 56.9 | 55.9 | top one-hand |  |
| 68 | Felstriker (12590) | 0.0 | 59.3 |  |  | 59.3 | 59.3 | 59.3 | 59.3 | 59.3 | top one-hand |  |
| 74 | King Mosh's Tooth (286613) | 55.2 |  |  |  | 55.2 | 55.4 | 54.3 | 53.7 | 56.4 | top one-hand |  |
| 88 | Hammer of the Titans (12796) | 50.5 |  |  |  | 50.5 | 48.3 | 51.5 | 51.0 | 51.1 | unvalued: unmodelled chance on hit |  |
| 134 | Fist of Stone (17733) | 33.5 |  |  |  | 33.5 | 30.4 | 32.3 | 28.4 | 24.4 | unvalued: unmodelled chance on hit |  |
| 143 | Enchanted Azsharite Felbane Dagger (10697) | 28.1 |  |  |  | 28.1 | 26.8 | 28.6 | 28.3 | 28.4 | unvalued: unmodelled use |  |
| 179 | Fist of the Damned (10804) | 8.6 |  |  |  | 8.6 | 10.0 | 8.0 | 6.0 | 5.2 | unvalued: unmodelled chance on hit |  |
| 188 | Fist of Stone (17943) | 5.7 |  |  |  | 5.7 | 5.4 | 5.6 | 3.9 | 3.1 | unvalued: unmodelled chance on hit |  |
| 193 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 195 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 196 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 197 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 198 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 200 | Malown's Slam (13393) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 202 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (26 of 723 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skull of Burning Shadows (13524) | 52.8 |  |  |  | 52.8 | 94.8 | 15.8 | 48.0 | 44.9 | top |  |
| 2 | Tome of Knowledge (13385) | 77.1 |  |  |  | 77.1 | 74.5 | 76.0 | 72.4 | 71.6 | top |  |
| 3 | Scepter of Interminable Focus (22329) | 58.4 |  |  |  | 58.4 | 76.1 | 41.0 | 54.2 | 53.2 | top |  |
| 4 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 72.0 |  |  |  | 72.0 | 71.4 | 71.3 | 70.6 | 73.3 | top |  |
| 5 | Master's Rod of the Tiger (15942, suffix 699) | 72.0 |  |  |  | 72.0 | 71.4 | 71.3 | 70.6 | 73.3 | top |  |
| 6 | Eternal Rod of the Tiger (15989, suffix 699) | 72.0 |  |  |  | 72.0 | 71.4 | 71.3 | 70.6 | 73.3 | top |  |
| 7 | Cloud Stone (17737) | 31.1 |  |  |  | 31.1 | 67.0 | 1.6 | 30.3 | 28.0 | top |  |
| 8 | Elegant Scepter of the Tiger (15940, suffix 696) | 65.4 |  |  |  | 65.4 | 64.9 | 64.9 | 64.2 | 66.7 | top |  |
| 9 | Bonecaster's Star of the Tiger (15986, suffix 696) | 65.4 |  |  |  | 65.4 | 64.9 | 64.9 | 64.2 | 66.7 | top |  |
| 10 | Astral Orb of the Tiger (15987, suffix 696) | 65.4 |  |  |  | 65.4 | 64.9 | 64.9 | 64.2 | 66.7 | top |  |
| 11 | Resplendent Orb of the Tiger (15988, suffix 696) | 65.4 |  |  |  | 65.4 | 64.9 | 64.9 | 64.2 | 66.7 | top |  |
| 12 | Abjurer's Crystal of the Tiger (9944, suffix 693) | 58.9 |  |  |  | 58.9 | 58.4 | 58.4 | 57.8 | 60.0 | top |  |
| 13 | Duskwoven Branch of the Tiger (15936, suffix 693) | 58.9 |  |  |  | 58.9 | 58.4 | 58.4 | 57.8 | 60.0 | top |  |
| 14 | Mystical Orb of the Tiger (15938, suffix 693) | 58.9 |  |  |  | 58.9 | 58.4 | 58.4 | 57.8 | 60.0 | top |  |
| 15 | Councillor's Scepter of the Tiger (15939, suffix 693) | 58.9 |  |  |  | 58.9 | 58.4 | 58.4 | 57.8 | 60.0 | top |  |
| 16 | Opulent Scepter of the Tiger (15984, suffix 693) | 58.9 |  |  |  | 58.9 | 58.4 | 58.4 | 57.8 | 60.0 | top |  |
| 17 | Arachnidian Branch of the Tiger (15985, suffix 693) | 58.9 |  |  |  | 58.9 | 58.4 | 58.4 | 57.8 | 60.0 | top |  |
| 18 | Insurgent's Manifesto (271932) | 54.1 |  |  |  | 54.1 | 49.2 | 52.5 | 46.1 | 40.1 | top |  |
| 19 | Gossamer Rod of the Tiger (7557, suffix 690) | 52.4 |  |  |  | 52.4 | 51.9 | 51.9 | 51.4 | 53.3 | top |  |
| 20 | Bloodwoven Rod of the Tiger (15982, suffix 690) | 52.4 |  |  |  | 52.4 | 51.9 | 51.9 | 51.4 | 53.3 | top |  |
| 21 | Gaea's Scepter of the Tiger (15983, suffix 690) | 52.4 |  |  |  | 52.4 | 51.9 | 51.9 | 51.4 | 53.3 | top |  |
| 22 | Brightly Glowing Stone (18523) | 45.1 |  |  |  | 45.1 | 41.0 | 43.7 | 38.6 | 33.5 | top |  |
| 24 | Magmus Stone (11935) | 43.7 |  |  |  | 43.7 | 37.4 | 43.0 | 34.5 | 32.1 | top |  |
| 30 | Furbolg Medicine Pouch (16768) | 30.5 |  |  |  | 30.5 | 27.7 | 29.4 | 25.9 | 22.2 | unvalued: unmodelled use |  |
| 35 | Book of the Dead (13353) | 24.9 |  |  |  | 24.9 | 22.9 | 24.4 | 21.1 | 18.5 | unvalued: unmodelled use |  |
| 70 | Lapidis Tankard of Tidesippe (4696) | -47.7 |  |  |  | -47.7 | -49.0 | -45.7 | -45.3 | -48.9 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 15.3 |  |  | 15.3 | 15.3 | 15.3 | 15.3 | 15.3 | top, current |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 12.9 |  |  | 12.9 | 12.9 | 12.9 | 12.9 | 12.9 | top, guide |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

