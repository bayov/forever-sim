# Shortlist: druid_bear_balanced

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `ac8e90ae3be2d0a60c5b`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.0% (below 8% hit), Defense 306.0 (below 440 Defense).

Final set: hit 7.3% (below 8% hit), Defense 369.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 121.3945, Hit 42.6129, Crit 36.5732, Dodge 24.6076, Defense 4.9211, Strength 3.3870
- below 8% hit: Expertise 134.0416, Hit 78.6013, Crit 34.8691, Dodge 23.6781, Defense 5.2483, Strength 3.2400
- above 8% hit: Expertise 106.9847, Crit 37.0369, Dodge 23.8886, Defense 4.0573, Strength 3.4562, Agility 2.9315
- below 440 Defense: Expertise 119.3136, Hit 39.8066, Crit 34.8899, Dodge 17.2884, Strength 3.4302, Agility 2.7845
- above 440 Defense: Expertise 107.2206, Hit 35.8393, Crit 34.4713, Dodge 14.0250, Strength 3.4327, Agility 2.8339

## head (35 of 1247 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Roostkeeper's Visage (278273) | 410.3 |  |  |  | 410.3 | 420.1 | 385.2 | 336.5 | 315.2 | top | yes |
| 2 | Grovekeeper Headdress (280986) | 300.1 |  |  | 42.5 | 342.6 | 340.8 | 329.2 | 263.3 | 252.1 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Mask of the Unforgiven (13404) | 263.7 |  |  |  | 263.7 | 334.7 | 173.6 | 207.1 | 192.6 | top, current |  |
| 4 | Mask of Festering Madness (278237) | 286.4 |  |  |  | 286.4 | 331.3 | 231.1 | 234.1 | 218.1 | top |  |
| 5 | Mask of the Dreadmother (278936) | 324.4 |  |  |  | 324.4 | 325.0 | 311.7 | 251.1 | 242.6 | top |  |
| 6 | Feralheart Faceguard (226801) | 294.9 |  |  | 14.8 | 309.6 | 308.4 | 302.1 | 250.1 | 237.4 | top, guide |  |
| 7 | Defias Enforcer's Mask (287019) | 296.6 |  |  |  | 296.6 | 306.0 | 279.8 | 260.5 | 237.9 | top, guide: set not in the sim |  |
| 8 | Outlaw's Collar (279253) | 298.3 |  |  |  | 298.3 | 296.7 | 292.8 | 244.7 | 230.0 | top, guide |  |
| 9 | Feralheart Cap (226792) | 277.0 |  |  | 14.8 | 291.7 | 288.2 | 288.9 | 249.3 | 237.8 | top |  |
| 10 | Warbear Helm (252485) | 284.7 |  |  |  | 284.7 | 282.3 | 280.2 | 236.9 | 222.2 | top, guide |  |
| 11 | Grovekeeper Antlers (280992) | 262.8 |  |  | 19.5 | 282.2 | 279.3 | 278.7 | 239.0 | 226.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Grovekeeper Cowl (280998) | 205.1 |  |  | 41.9 | 247.0 | 281.2 | 201.6 | 202.0 | 183.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 13 | Scarlet Executioner's Guise (284086) | 224.7 |  |  |  | 224.7 | 273.8 | 162.6 | 190.7 | 179.2 | top |  |
| 14 | Eye of Rend (12587) | 257.2 |  |  |  | 257.2 | 269.0 | 235.0 | 216.3 | 203.2 | top |  |
| 15 | Tattered Leather Hood (18698) | 218.7 |  |  |  | 218.7 | 254.6 | 172.9 | 175.9 | 160.2 | top, guide |  |
| 16 | Shadowcraft Cap (16707) | 217.9 |  |  | 21.4 | 239.3 | 239.5 | 234.8 | 197.0 | 186.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Bone Ring Helm (14539) | 222.2 |  |  |  | 222.2 | 221.8 | 214.3 | 169.3 | 156.8 | top, guide |  |
| 18 | Ghostshroud (11925) | 217.7 |  |  |  | 217.7 | 217.3 | 213.9 | 178.5 | 169.1 | top |  |
| 19 | Horns of Varrox (280076) | 207.3 |  |  |  | 207.3 | 202.6 | 205.4 | 170.7 | 160.0 | top |  |
| 20 | Supreme Crown of the Champion (15439, suffix 990575) | 199.5 |  |  |  | 199.5 | 198.6 | 191.6 | 148.0 | 140.0 | top |  |
| 20 | Supreme Crown of the Tiger (15439, suffix 723) | 195.9 |  |  |  | 195.9 | 194.2 | 194.3 | 163.9 | 159.6 | top |  |
| 21 | Shawl of the Seventh Vision (279484) | 163.7 |  |  |  | 163.7 | 198.9 | 119.1 | 133.4 | 118.9 | top |  |
| 26 | Blue Suede Hat (252482) | 197.7 |  |  |  | 197.7 | 195.9 | 195.5 | 164.6 | 158.4 | top |  |
| 27 | Ragefury Eyepatch (11735) | 197.1 |  |  |  | 197.1 | 191.6 | 195.9 | 161.4 | 152.5 | top |  |
| 28 | Cowl of Winter's Grace (278313) | 196.7 |  |  |  | 196.7 | 193.6 | 193.2 | 153.2 | 138.1 | top |  |
| 32 | Feralheart Cowl (226773) | 171.7 |  |  | 14.8 | 186.5 | 183.2 | 183.9 | 147.9 | 135.7 | set partner |  |
| 33 | Feralheart Headdress (226786) | 171.0 |  |  | 14.8 | 185.8 | 182.7 | 183.0 | 146.7 | 134.3 | set partner |  |
| 42 | Stormrage Cover (16900) | 162.7 |  |  |  | 162.7 | 161.3 | 158.6 | 117.7 | 102.1 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Wildheart Cowl (16720) | 131.0 |  |  | 22.8 | 153.8 | 151.7 | 151.6 | 121.1 | 111.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Grovekeeper Cover (280977) | 151.8 |  |  | 0.5 | 152.3 | 150.5 | 148.3 | 111.0 | 97.5 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 85 | Dreadmist Mask (16698) | 87.9 |  |  | 8.6 | 96.5 | 95.9 | 94.4 | 77.3 | 68.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Devout Crown (16693) | 80.5 |  |  | 8.6 | 89.1 | 88.6 | 87.1 | 70.7 | 62.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Magister's Crown (16686) | 73.2 |  |  | 8.6 | 81.8 | 81.3 | 80.1 | 65.0 | 56.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Twilight Cultist Cowl (20408) | 35.6 |  |  |  | 35.6 | 35.0 | 34.8 | 21.9 | 19.4 | unvalued: set not in the sim |  |
| 129 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (31 of 617 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Great Bear's Mark (278323) | 230.2 |  |  |  | 230.2 | 242.7 | 211.0 | 210.0 | 196.0 | top |  |
| 2 | Gorget of Remorse (278475) | 173.9 |  |  |  | 173.9 | 195.8 | 146.0 | 167.2 | 155.6 | top |  |
| 3 | Onyxia Tooth Pendant (18404) | 138.2 |  |  |  | 138.2 | 168.7 | 95.2 | 124.8 | 118.2 | top | yes |
| 4 | Horn of Ve'han (275736) | 109.1 |  |  |  | 109.1 | 157.5 | 50.2 | 88.6 | 83.0 | top, guide |  |
| 5 | Skywarden Pendant (278298) | 110.6 |  |  |  | 110.6 | 148.2 | 67.6 | 101.3 | 95.1 | top |  |
| 6 | Beads of Ogre Might (22150) | 100.6 |  |  |  | 100.6 | 134.9 | 59.5 | 95.6 | 89.7 | top, guide |  |
| 7 | Oath of Elune (278538) | 128.6 |  |  |  | 128.6 | 128.1 | 122.5 | 101.8 | 95.8 | top |  |
| 8 | Star of Mystaria (12103) | 76.0 |  |  |  | 76.0 | 122.8 | 21.7 | 70.3 | 62.5 | top |  |
| 9 | Amulet of the Darkmoon (19491) | 119.9 |  |  |  | 119.9 | 120.7 | 118.4 | 112.5 | 110.6 | top, current |  |
| 10 | Everstaring Abomination Eye (284097) | 80.3 |  |  |  | 80.3 | 116.3 | 37.9 | 72.6 | 64.9 | top |  |
| 11 | Eskhandar's Collar (18205) | 101.8 |  |  | 10.3 | 112.2 | 109.5 | 110.7 | 97.9 | 90.2 | top |  |
| 12 | Riptide Pendant (278933) | 109.7 |  |  |  | 109.7 | 106.0 | 110.1 | 104.8 | 101.5 | top |  |
| 13 | Pendant of Celerity (22340) | 72.6 |  |  |  | 72.6 | 109.8 | 30.7 | 67.7 | 64.2 | top |  |
| 14 | Nacreous Shell Necklace (22403) | 65.4 |  |  |  | 65.4 | 101.4 | 23.6 | 60.7 | 54.0 | top |  |
| 15 | Sentimental Locket (276740) | 66.3 |  |  |  | 66.3 | 101.3 | 25.5 | 63.8 | 59.9 | top |  |
| 16 | Artifact Seeker's Pendant (277202) | 95.1 |  |  |  | 95.1 | 94.8 | 94.0 | 88.5 | 85.0 | top |  |
| 17 | Seed of Unreason (278271) | 92.9 |  |  |  | 92.9 | 88.8 | 94.5 | 91.9 | 91.6 | top |  |
| 18 | Evil Eye Pendant (18381) | 79.4 |  |  |  | 79.4 | 83.5 | 72.4 | 58.0 | 62.0 | top, guide |  |
| 19 | Mark of Captivity (287024) | 80.1 |  |  |  | 80.1 | 80.7 | 75.3 | 63.2 | 62.5 | top |  |
| 20 | Talisman of Evasion (13177) | 78.1 |  |  |  | 78.1 | 80.1 | 71.7 | 53.5 | 53.4 | top, guide |  |
| 21 | Verek's Collar (11755) | 80.0 |  |  |  | 80.0 | 79.2 | 76.5 | 62.5 | 58.7 | top |  |
| 22 | Mark of Fordring (15411) | 77.3 |  |  |  | 77.3 | 73.9 | 78.6 | 76.2 | 75.8 | top |  |
| 23 | Will of the Martyr (17044) | 76.1 |  |  |  | 76.1 | 74.0 | 76.2 | 72.9 | 70.1 | top |  |
| 24 | Sentinel's Medallion (19538) | 74.0 |  |  |  | 74.0 | 75.8 | 72.1 | 67.0 | 65.0 | top |  |
| 25 | Abyssal War Beads (20695) | 74.9 |  |  |  | 74.9 | 73.6 | 74.3 | 69.7 | 65.5 | top |  |
| 26 | Shockseed Amulet (278546) | 74.6 |  |  |  | 74.6 | 73.8 | 73.9 | 71.9 | 67.4 | top |  |
| 27 | Imperial Jewel (11933) | 73.4 |  |  |  | 73.4 | 71.2 | 73.7 | 71.0 | 68.8 | top |  |
| 28 | Prismatic Pendant of the Beast (12048, suffix 990309) | 72.8 |  |  |  | 72.8 | 72.9 | 71.6 | 67.0 | 63.9 | top |  |
| 28 | Prismatic Pendant of the Tiger (12048, suffix 698) | 67.2 |  |  |  | 67.2 | 66.8 | 67.3 | 65.6 | 66.1 | top |  |
| 29 | Medallion of Grand Marshal Morris (13091) | 69.5 |  |  |  | 69.5 | 72.8 | 60.3 | 40.9 | 43.6 | guide |  |
| 69 | Lei of Lilies (1315) | 28.8 |  |  |  | 28.8 | 28.8 | 28.0 | 25.1 | 22.2 | unvalued: unmodelled use |  |

## shoulder (32 of 1108 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 267.3 |  |  | 42.5 | 309.8 | 309.9 | 299.1 | 246.2 | 237.8 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Spaulders of Lost Paths (278421) | 251.5 |  |  |  | 251.5 | 287.1 | 204.8 | 199.0 | 182.3 | top | yes |
| 3 | Twin Fang Mantle (278660) | 254.0 |  |  |  | 254.0 | 270.0 | 230.0 | 212.0 | 198.9 | top |  |
| 4 | Highlander's Leather Shoulders (20059) | 248.7 |  |  | 14.0 | 262.7 | 261.8 | 259.1 | 215.1 | 204.3 | top, current |  |
| 5 | Truestrike Shoulders (12927) | 203.5 |  |  |  | 203.5 | 254.6 | 139.8 | 167.9 | 154.0 | top, guide |  |
| 6 | Grovekeeper Spaulders (273898) | 244.5 |  |  |  | 244.5 | 244.4 | 235.0 | 186.6 | 178.6 | top, guide |  |
| 7 | Grovekeeper Mantle (280993) | 223.7 |  |  | 19.5 | 243.2 | 240.5 | 239.9 | 203.0 | 190.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Feralheart Pauldrons (226798) | 225.1 |  |  | 14.8 | 239.8 | 239.5 | 232.5 | 186.6 | 178.4 | top, guide |  |
| 9 | Highlander's Lizardhide Shoulders (20060) | 231.3 |  |  | 7.5 | 238.8 | 237.3 | 235.6 | 193.5 | 181.4 | top |  |
| 10 | Theramore Pauldrons (271955) | 236.0 |  |  |  | 236.0 | 236.2 | 231.7 | 191.8 | 183.4 | top |  |
| 11 | Mantle of the Greatstag (278212) | 220.6 |  |  |  | 220.6 | 222.8 | 209.8 | 158.7 | 149.8 | top |  |
| 12 | Death's Clutch (14503) | 193.0 |  |  |  | 193.0 | 213.2 | 165.7 | 158.1 | 147.3 | top |  |
| 13 | Golden Mantle of the Dawn (19058) | 208.0 |  |  |  | 208.0 | 206.2 | 204.8 | 170.5 | 160.3 | top |  |
| 14 | Feralheart Epaulets (226790) | 191.5 |  |  | 14.8 | 206.3 | 204.0 | 203.8 | 170.8 | 161.6 | top |  |
| 15 | Grovekeeper Mantle (273890) | 205.8 |  |  |  | 205.8 | 203.2 | 202.8 | 168.7 | 157.5 | top |  |
| 16 | Feralheart Spaulders (226778) | 156.5 |  |  | 14.8 | 171.2 | 205.7 | 127.4 | 135.6 | 122.1 | top |  |
| 17 | Shadowcraft Spaulders (16708) | 172.4 |  |  | 21.4 | 193.8 | 202.5 | 181.7 | 157.5 | 150.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Wyrmhide Spaulders (12082) | 146.6 |  |  |  | 146.6 | 198.7 | 83.6 | 118.0 | 107.6 | top |  |
| 19 | Flamescarred Shoulders (18374) | 191.2 |  |  |  | 191.2 | 185.1 | 187.5 | 152.3 | 144.5 | top |  |
| 20 | Dark Warder's Pauldrons (22241) | 177.5 |  |  |  | 177.5 | 176.8 | 175.0 | 145.1 | 139.1 | top |  |
| 21 | Grovekeeper Shoulderpads (280999) | 133.9 |  |  | 41.9 | 175.8 | 175.7 | 172.6 | 144.0 | 132.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 22 | Stormshroud Shoulders (15058) | 167.3 |  |  | 7.2 | 174.5 | 170.6 | 171.5 | 133.4 | 121.3 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 23 | Wyrmtongue Shoulders (13358) | 172.6 |  |  |  | 172.6 | 174.1 | 168.5 | 135.1 | 128.2 | top |  |
| 26 | Defias Enforcer's Shoulderpads (276741) | 165.0 |  |  |  | 165.0 | 161.1 | 163.5 | 134.7 | 126.3 | unvalued: set not in the sim |  |
| 32 | Atal'ai Spaulders of the Bear (10783, suffix 1215) | 156.3 |  |  |  | 156.3 | 153.6 | 154.6 | 123.3 | 114.4 | guide |  |
| 48 | Grovekeeper Pauldrons (280976) | 132.7 |  |  | 0.5 | 133.2 | 131.7 | 129.8 | 95.8 | 84.3 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 54 | Feralheart Mantle (226785) | 113.9 |  |  | 14.8 | 128.6 | 127.3 | 125.8 | 95.5 | 85.5 | set partner |  |
| 55 | Wildheart Spaulders (16718) | 100.4 |  |  | 22.8 | 123.2 | 122.1 | 120.8 | 93.5 | 84.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Dreadmist Mantle (16701) | 80.1 |  |  | 8.6 | 88.8 | 88.1 | 86.8 | 70.7 | 62.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Magister's Mantle (16689) | 56.6 |  |  | 8.6 | 65.2 | 64.7 | 63.9 | 50.7 | 44.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Devout Mantle (16695) | 49.7 |  |  | 8.6 | 58.3 | 57.8 | 57.1 | 44.5 | 39.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Twilight Cultist Mantle (20406) | 32.8 |  |  |  | 32.8 | 32.2 | 32.0 | 20.1 | 17.8 | unvalued: set not in the sim |  |

## back (28 of 1470 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Unerring (278412) | 177.5 |  |  |  | 177.5 | 211.7 | 135.1 | 158.4 | 149.5 | top | yes |
| 2 | Eskhandar's Pelt (18204) | 151.0 |  |  | 10.3 | 161.4 | 195.1 | 118.6 | 140.3 | 129.7 | top |  |
| 3 | Omenfur Pelt (278962) | 150.0 |  |  |  | 150.0 | 169.7 | 126.1 | 127.8 | 120.2 | top |  |
| 4 | Howler's Furs (272414) | 135.8 |  |  |  | 135.8 | 169.4 | 94.1 | 120.5 | 112.4 | top, current |  |
| 5 | Stalwart Cloak (272415) | 119.9 |  |  |  | 119.9 | 155.8 | 76.9 | 97.7 | 87.2 | top, guide |  |
| 6 | Astral Veil (278539) | 108.9 |  |  |  | 108.9 | 147.8 | 62.1 | 92.0 | 81.9 | top |  |
| 7 | Drape of the Black Thorn (278215) | 139.1 |  |  |  | 139.1 | 135.9 | 137.8 | 120.0 | 112.5 | top |  |
| 8 | Shroud of Bygone Thrones (278514) | 133.9 |  |  |  | 133.9 | 133.2 | 132.2 | 117.5 | 111.7 | top |  |
| 9 | Decayer's Drape (278270) | 93.5 |  |  |  | 93.5 | 131.0 | 50.9 | 84.1 | 76.9 | top |  |
| 10 | Regent's Veil (278550) | 129.8 |  |  |  | 129.8 | 129.5 | 124.4 | 101.2 | 95.4 | top |  |
| 11 | Cloak of the Honor Guard (20073) | 128.5 |  |  |  | 128.5 | 126.3 | 127.7 | 113.1 | 108.3 | top |  |
| 12 | Shifting Cloak (18511) | 125.9 |  |  |  | 125.9 | 126.6 | 122.8 | 101.5 | 94.9 | top |  |
| 13 | Stoneskin Gargoyle Cape (13397) | 119.9 |  |  |  | 119.9 | 119.6 | 118.1 | 101.1 | 95.3 | top, guide |  |
| 14 | Cloak of Flames (3475) | 81.3 |  |  |  | 81.3 | 113.5 | 38.6 | 64.5 | 58.3 | top |  |
| 15 | Pale Moon Cloak (18734) | 103.0 |  |  |  | 103.0 | 112.0 | 89.6 | 88.4 | 82.1 | top |  |
| 16 | Phantom Commander Cloak (278259) | 109.9 |  |  |  | 109.9 | 111.4 | 108.1 | 94.5 | 93.6 | top |  |
| 17 | Fel Cape (279269) | 111.3 |  |  |  | 111.3 | 109.1 | 109.7 | 92.7 | 85.7 | top |  |
| 18 | Chromatic Cloak (18509) | 110.6 |  |  |  | 110.6 | 102.8 | 108.2 | 89.3 | 83.8 | top |  |
| 19 | Predator's Shroud (287044) | 109.2 |  |  |  | 109.2 | 109.1 | 107.2 | 92.8 | 87.6 | top |  |
| 20 | Arcanoweave Cloak (272411) | 72.7 |  |  |  | 72.7 | 108.1 | 31.0 | 60.6 | 54.1 | top |  |
| 21 | Phantasmal Cloak (18689) | 106.8 |  |  |  | 106.8 | 104.8 | 106.1 | 90.0 | 84.5 | top |  |
| 22 | Shroud of Domination (22337) | 106.3 |  |  |  | 106.3 | 103.3 | 106.2 | 94.1 | 90.1 | top |  |
| 23 | Cloak of the Tidemistress (276737) | 88.0 |  |  |  | 88.0 | 105.8 | 65.7 | 70.5 | 62.8 | top |  |
| 24 | Redoubt Cloak (18495) | 103.5 |  |  |  | 103.5 | 105.3 | 95.5 | 69.8 | 67.0 | top, guide |  |
| 25 | Horseman's Unyielding Shroud (284100) | 105.0 |  |  |  | 105.0 | 102.7 | 104.1 | 91.0 | 85.6 | top, unvalued: set not in the sim |  |
| 26 | Cape of the Black Baron (13340) | 101.8 |  |  |  | 101.8 | 101.8 | 100.8 | 89.1 | 88.1 | top |  |
| 27 | Shadow Prowler's Cloak (22269) | 99.5 |  |  |  | 99.5 | 101.0 | 97.1 | 82.9 | 79.4 | top |  |
| 72 | Cloak of Warding (18413) | 72.1 |  |  |  | 72.1 | 74.0 | 67.3 | 40.9 | 39.9 | guide |  |

## chest (34 of 1835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Bloodthirst (12757) | 352.6 |  |  |  | 352.6 | 387.8 | 306.4 | 295.4 | 279.6 | top | yes |
| 2 | Scarletfang Vest (278935) | 294.9 |  |  |  | 294.9 | 370.8 | 207.7 | 245.6 | 232.4 | top |  |
| 3 | Grovekeeper Armor (280988) | 319.9 |  |  | 42.5 | 362.4 | 361.8 | 350.9 | 286.7 | 275.5 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Vest of the Lightless Sky (278509) | 346.6 |  |  |  | 346.6 | 341.8 | 342.9 | 290.4 | 276.6 | top |  |
| 5 | Tunic of the Restless (278449) | 307.8 |  |  |  | 307.8 | 345.5 | 260.1 | 247.3 | 230.8 | top |  |
| 6 | Dreambound Husk (278429) | 343.1 |  |  |  | 343.1 | 340.2 | 331.0 | 263.4 | 253.8 | top |  |
| 7 | Feralheart Armor (226804) | 326.4 |  |  | 14.8 | 341.1 | 340.2 | 332.3 | 268.9 | 255.2 | top, guide |  |
| 8 | Dawn Armor (252483) | 295.8 |  |  |  | 295.8 | 332.8 | 250.1 | 242.6 | 232.6 | top, current |  |
| 9 | Grovekeeper Leathers (280994) | 297.6 |  |  | 19.5 | 317.0 | 314.7 | 312.4 | 263.6 | 249.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Grovekeeper Vest (281000) | 225.6 |  |  | 41.9 | 267.5 | 308.6 | 213.7 | 214.8 | 195.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 11 | Timbermaw Tunic (252484) | 308.0 |  |  |  | 308.0 | 301.9 | 307.1 | 263.1 | 256.2 | top, guide |  |
| 12 | Feralheart Tunic (226795) | 290.1 |  |  | 14.8 | 304.9 | 301.0 | 301.6 | 254.9 | 242.0 | top |  |
| 13 | Shadowcraft Tunic (16721) | 249.1 |  |  | 21.4 | 270.5 | 300.8 | 232.4 | 219.4 | 206.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Songbird Blouse (13378) | 269.0 |  |  |  | 269.0 | 268.9 | 259.2 | 205.0 | 196.0 | top, guide |  |
| 15 | Cadaverous Armor (14637) | 232.7 |  |  | 25.0 | 257.7 | 251.5 | 256.1 | 213.9 | 202.7 | top |  |
| 16 | Tombstone Breastplate (13944) | 247.0 |  |  |  | 247.0 | 240.2 | 245.5 | 201.7 | 190.5 | top |  |
| 17 | Nightbrace Tunic (12603) | 237.5 |  |  |  | 237.5 | 228.5 | 234.5 | 191.5 | 181.8 | top |  |
| 18 | Defias Enforcer's Chest (287020) | 233.5 |  |  |  | 233.5 | 232.6 | 230.0 | 191.2 | 183.0 | top, unvalued: set not in the sim |  |
| 19 | Robes of Dark Summons (280057) | 169.7 |  |  |  | 169.7 | 233.4 | 93.3 | 141.1 | 126.7 | top |  |
| 20 | Mixologist's Tunic (12793) | 232.6 |  |  |  | 232.6 | 229.6 | 229.5 | 189.9 | 179.1 | top |  |
| 21 | Adventurer's Tunic of the Beast (10264, suffix 990594) | 220.7 |  |  |  | 220.7 | 219.3 | 216.6 | 174.6 | 162.7 | top |  |
| 21 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 224.5 |  |  |  | 224.5 | 223.0 | 216.1 | 165.4 | 155.8 | top |  |
| 21 | Adventurer's Tunic of the Tiger (10264, suffix 723) | 214.6 |  |  |  | 214.6 | 212.5 | 212.5 | 175.3 | 169.8 | top |  |
| 22 | Supreme Breastplate of the Beast (15442, suffix 990594) | 220.7 |  |  |  | 220.7 | 219.3 | 216.6 | 174.6 | 162.7 | top |  |
| 23 | Spiderchitin Wrap (280016) | 230.2 |  | -12.4 |  | 217.8 | 213.4 | 214.7 | 171.1 | 157.4 | top |  |
| 33 | Stormshroud Armor (15056) | 189.9 |  |  | 7.2 | 197.1 | 191.2 | 195.2 | 150.8 | 140.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 40 | Feralheart Embrace (226783) | 173.1 |  |  | 14.8 | 187.8 | 186.6 | 184.2 | 135.6 | 121.1 | set partner |  |
| 48 | Grovekeeper Chestguard (280974) | 176.1 |  |  | 0.5 | 176.6 | 174.6 | 172.1 | 127.1 | 111.6 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 49 | Feralheart Vest (226776) | 160.3 |  |  | 14.8 | 175.1 | 174.9 | 171.5 | 136.1 | 123.3 | set partner |  |
| 55 | Wildheart Vest (16706) | 138.9 |  |  | 22.8 | 161.8 | 160.2 | 158.4 | 120.0 | 107.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Dreadmist Robe (16700) | 109.0 |  |  | 8.6 | 117.7 | 117.9 | 114.8 | 95.5 | 85.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Devout Robe (16690) | 90.7 |  |  | 8.6 | 99.3 | 98.6 | 97.1 | 76.9 | 67.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Magister's Robes (16688) | 80.5 |  |  | 8.6 | 89.1 | 88.4 | 87.3 | 68.6 | 60.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Twilight Cultist Robe (20407) | 43.5 |  |  |  | 43.5 | 42.8 | 42.5 | 26.7 | 23.7 | unvalued: set not in the sim |  |

## wrist (33 of 952 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Bindings (278300) | 271.1 |  |  |  | 271.1 | 282.2 | 250.9 | 228.4 | 211.9 | top | yes |
| 2 | Blackmist Armguards (12966) | 140.8 |  |  |  | 140.8 | 175.3 | 97.8 | 116.5 | 105.8 | top, current |  |
| 3 | Forest Stalker's Bracers (19587) | 166.1 |  |  |  | 166.1 | 165.9 | 163.8 | 140.7 | 136.0 | top |  |
| 4 | Feralheart Wristguards (226796) | 148.0 |  |  | 14.8 | 162.7 | 162.4 | 157.9 | 130.9 | 124.9 | top, guide |  |
| 5 | Bands of the Abyss (278435) | 159.4 |  |  |  | 159.4 | 159.4 | 156.6 | 132.7 | 126.4 | top |  |
| 6 | Dreamsap Wristguards (278542) | 114.7 |  |  |  | 114.7 | 149.8 | 71.8 | 91.3 | 81.1 | top |  |
| 7 | Forest Stalker's Bracers (19589) | 144.2 |  |  |  | 144.2 | 144.2 | 142.1 | 121.9 | 117.8 | top |  |
| 8 | Feralheart Bands (226788) | 129.1 |  |  | 14.8 | 143.9 | 142.7 | 142.2 | 122.7 | 116.6 | top |  |
| 9 | Black Court Bindings (279047) | 107.6 |  |  |  | 107.6 | 142.6 | 65.1 | 90.2 | 81.4 | top |  |
| 10 | Bracers of the Eclipse (18375) | 136.7 |  |  |  | 136.7 | 135.6 | 135.1 | 115.1 | 110.0 | top |  |
| 11 | Yeti Hide Bracers (19113) | 131.9 |  |  |  | 131.9 | 131.1 | 129.6 | 108.4 | 101.8 | top |  |
| 12 | Wristguards of Renown (22204) | 131.3 |  |  |  | 131.3 | 130.5 | 129.5 | 109.7 | 104.4 | top |  |
| 13 | Shadowcraft Bracers (16710) | 105.4 |  |  | 21.4 | 126.9 | 128.0 | 124.3 | 105.5 | 101.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Magistrate's Cuffs (18726) | 119.3 |  |  |  | 119.3 | 120.9 | 111.0 | 79.5 | 75.6 | top |  |
| 15 | Cinderhide Armsplints of the Bear (11764, suffix 1206) | 117.9 |  |  |  | 117.9 | 111.0 | 115.7 | 94.6 | 88.7 | top |  |
| 16 | Malefic Bracers (18700) | 115.0 |  |  |  | 115.0 | 115.7 | 110.6 | 86.8 | 80.6 | top, guide |  |
| 17 | Wild Wristguards (275739) | 110.1 |  |  |  | 110.1 | 107.3 | 109.4 | 91.6 | 86.7 | top |  |
| 18 | Deepfury Bracers (13120) | 109.1 |  |  |  | 109.1 | 109.7 | 107.2 | 89.5 | 86.4 | top |  |
| 19 | Tattered Explorer's Cuffs (287039) | 107.9 |  |  |  | 107.9 | 105.9 | 106.4 | 87.2 | 80.6 | top |  |
| 20 | Adventurer's Bracers of the Beast (10256, suffix 990420) | 105.3 |  |  |  | 105.3 | 104.6 | 103.4 | 85.3 | 79.7 | top |  |
| 20 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 105.5 |  |  |  | 105.5 | 104.9 | 101.5 | 78.9 | 74.6 | top |  |
| 20 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 102.3 |  |  |  | 102.3 | 101.4 | 101.4 | 85.7 | 83.6 | top |  |
| 21 | Blue Suede Bracers (252559) | 104.9 |  |  |  | 104.9 | 102.9 | 104.2 | 87.9 | 83.7 | top |  |
| 22 | Mighty Armsplints of the Beast (10147, suffix 990420) | 104.7 |  |  |  | 104.7 | 104.1 | 102.9 | 84.9 | 79.4 | top |  |
| 22 | Mighty Armsplints of the Tiger (10147, suffix 696) | 101.7 |  |  |  | 101.7 | 100.8 | 100.9 | 85.4 | 83.3 | top |  |
| 23 | Supreme Bracers of the Tiger (15436, suffix 696) | 101.7 |  |  |  | 101.7 | 100.8 | 100.9 | 85.4 | 83.3 | top |  |
| 24 | Warpwood Bracers (270124) | 104.0 |  |  |  | 104.0 | 103.1 | 103.1 | 86.8 | 84.5 | top |  |
| 38 | Feralheart Wraps (226775) | 70.2 |  |  | 14.8 | 84.9 | 84.2 | 83.3 | 65.6 | 59.2 | set partner |  |
| 39 | Feralheart Bindings (226782) | 69.6 |  |  | 14.8 | 84.3 | 83.6 | 82.7 | 64.8 | 58.6 | set partner |  |
| 43 | Wildheart Bracers (16714) | 58.5 |  |  | 22.8 | 81.4 | 80.1 | 80.8 | 67.3 | 63.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Dreadmist Bracers (16703) | 50.5 |  |  | 8.6 | 59.1 | 58.8 | 57.8 | 48.6 | 43.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Devout Bracers (16697) | 41.3 |  |  | 8.6 | 49.9 | 49.6 | 48.9 | 40.3 | 36.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Magister's Bindings (16683) | 37.6 |  |  | 8.6 | 46.2 | 46.6 | 45.2 | 39.4 | 35.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (30 of 1164 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 342.7 |  |  | 42.5 | 385.3 | 396.8 | 361.6 | 328.5 | 309.7 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Grovekeeper Gauntlets (273897) | 312.0 |  |  |  | 312.0 | 322.1 | 290.8 | 260.5 | 243.3 | top, guide |  |
| 3 | Gloves of Bitter Service (278464) | 258.0 |  |  |  | 258.0 | 293.1 | 207.3 | 200.4 | 191.8 | top |  |
| 4 | Feralheart Grips (226802) | 221.9 |  |  | 14.8 | 236.7 | 236.2 | 227.5 | 180.9 | 172.8 | top, guide |  |
| 5 | Theramore Gloves (271948) | 231.3 |  |  |  | 231.3 | 231.8 | 227.4 | 193.5 | 185.7 | top, current |  |
| 6 | Godhunter Grips (278390) | 221.8 |  |  |  | 221.8 | 219.8 | 218.8 | 186.5 | 176.6 | top |  |
| 7 | Devilsaur Gauntlets (15063) | 164.9 |  |  | 42.6 | 207.5 | 202.9 | 206.7 | 180.5 | 173.4 | top |  |
| 8 | Timbermaw Brawlers (19049) | 199.7 |  |  |  | 199.7 | 197.3 | 198.1 | 170.9 | 164.8 | top |  |
| 9 | Theramore Gloves (271949) | 198.7 |  |  |  | 198.7 | 199.0 | 195.4 | 166.2 | 159.6 | top |  |
| 10 | Grovekeeper Mitts (273889) | 191.9 |  |  |  | 191.9 | 190.7 | 188.8 | 159.4 | 150.3 | top |  |
| 11 | Quickdraw Gloves (18377) | 185.6 |  |  |  | 185.6 | 186.4 | 176.8 | 135.5 | 129.6 | top |  |
| 12 | Cadaverous Gloves (14640) | 159.6 |  |  | 25.0 | 184.6 | 180.7 | 183.9 | 157.2 | 150.2 | top |  |
| 13 | Shadowcraft Gloves (16712) | 160.7 |  |  | 21.4 | 182.1 | 181.5 | 179.6 | 152.9 | 146.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Feralheart Fists (226793) | 167.1 |  |  | 14.8 | 181.9 | 180.6 | 179.6 | 153.3 | 145.9 | top |  |
| 15 | Vaelorian's Clutches (278264) | 181.8 |  |  |  | 181.8 | 178.0 | 176.6 | 140.9 | 132.0 | top |  |
| 16 | Stormshroud Gloves (21278) | 140.8 |  |  | 7.2 | 148.0 | 181.2 | 105.8 | 119.7 | 111.0 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 17 | Panic Hands (260211) | 177.3 |  |  |  | 177.3 | 176.0 | 174.9 | 148.3 | 141.4 | top |  |
| 18 | Slaghide Gauntlets of the Tiger (13258, suffix 710) | 166.6 |  |  |  | 166.6 | 165.4 | 165.3 | 135.8 | 131.3 | top, guide |  |
| 19 | Gargoyle Slashers (13957) | 165.8 |  |  |  | 165.8 | 161.6 | 164.5 | 136.7 | 128.6 | top |  |
| 20 | Grimm's Packing Gloves (276395) | 130.1 |  |  |  | 130.1 | 165.6 | 86.4 | 108.4 | 96.7 | top |  |
| 21 | Grovekeeper Grips (281003) | 122.0 |  |  | 41.9 | 164.0 | 162.5 | 161.0 | 132.3 | 121.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 22 | Plaguebat Fur Gloves (18744) | 157.5 |  |  |  | 157.5 | 159.4 | 150.7 | 116.6 | 111.1 | top |  |
| 23 | Skul's Fingerbone Claws (13395) | 155.1 |  |  |  | 155.1 | 151.2 | 154.2 | 129.4 | 122.0 | top |  |
| 24 | Grovekeeper Handguards (280965) | 154.6 |  |  | 0.5 | 155.1 | 152.1 | 152.4 | 121.7 | 110.4 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 25 | Dreadmist Wraps (16705) | 110.0 |  |  | 8.6 | 118.6 | 154.2 | 75.6 | 100.3 | 89.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Feralheart Hands (226777) | 97.9 |  |  | 14.8 | 112.6 | 111.5 | 110.5 | 86.0 | 77.5 | set partner |  |
| 58 | Feralheart Gauntlets (226784) | 92.3 |  |  | 14.8 | 107.0 | 106.0 | 104.8 | 80.6 | 72.5 | set partner |  |
| 83 | Wildheart Gloves (16717) | 60.5 |  |  | 22.8 | 83.3 | 82.3 | 82.0 | 61.1 | 56.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Magister's Gloves (16684) | 54.8 |  |  | 8.6 | 63.4 | 62.9 | 62.1 | 50.2 | 44.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Devout Gloves (16692) | 54.1 |  |  | 8.6 | 62.7 | 62.2 | 61.3 | 49.1 | 43.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (33 of 965 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Winterhide Cinch (278616) | 299.7 |  |  |  | 299.7 | 309.7 | 284.2 | 267.2 | 247.5 | top |  |
| 2 | Cord of Ancient Burden (278497) | 273.9 |  |  |  | 273.9 | 277.4 | 259.1 | 202.7 | 196.8 | top | yes |
| 3 | Wildkeeper's Cord (278204) | 179.5 |  |  |  | 179.5 | 232.5 | 114.6 | 145.4 | 128.7 | top |  |
| 4 | Feralheart Waistguard (226797) | 208.6 |  |  | 14.8 | 223.4 | 224.1 | 214.6 | 174.7 | 169.3 | top, guide |  |
| 5 | Feralheart Girdle (226789) | 183.8 |  |  | 14.8 | 198.6 | 222.6 | 167.4 | 169.4 | 159.0 | top, guide |  |
| 6 | Shifter's Belt (272396) | 210.1 |  |  |  | 210.1 | 210.0 | 207.2 | 178.7 | 172.7 | top, current |  |
| 7 | Might of the Timbermaw (19044) | 191.8 |  |  |  | 191.8 | 189.5 | 190.3 | 166.0 | 160.5 | top |  |
| 8 | Cadaverous Belt (14636) | 164.7 |  |  | 25.0 | 189.7 | 185.6 | 188.4 | 161.2 | 152.3 | top |  |
| 9 | Highlander's Leather Girdle (20045) | 174.2 |  |  | 14.0 | 188.2 | 183.4 | 187.8 | 159.9 | 153.0 | top |  |
| 10 | Girdle of Beastial Fury (11686) | 183.0 |  |  |  | 183.0 | 180.9 | 177.3 | 145.2 | 141.7 | top |  |
| 11 | Shadowcraft Belt (16713) | 153.9 |  |  | 21.4 | 175.3 | 174.8 | 173.0 | 148.7 | 142.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Moonsplitter Cord (278308) | 170.7 |  |  |  | 170.7 | 172.6 | 168.2 | 146.0 | 143.3 | top |  |
| 13 | Serpentine Sash (13118) | 165.1 |  |  |  | 165.1 | 164.6 | 162.4 | 137.2 | 130.3 | top |  |
| 14 | Stormpike Leather Girdle (19093) | 164.5 |  |  |  | 164.5 | 163.2 | 162.1 | 136.5 | 129.0 | top |  |
| 15 | Veilpiercer Girdle (280070) | 160.8 |  |  |  | 160.8 | 163.7 | 150.1 | 109.6 | 106.7 | top |  |
| 16 | Nagmara's Whipping Belt (11866) | 162.4 |  |  |  | 162.4 | 163.3 | 152.8 | 114.6 | 111.3 | top |  |
| 17 | Vosh'gajin's Strand (13962) | 161.8 |  |  |  | 161.8 | 160.3 | 154.6 | 114.3 | 107.9 | top |  |
| 18 | Webwoven Sash (278659) | 123.4 |  |  |  | 123.4 | 158.7 | 80.2 | 102.4 | 91.7 | top |  |
| 19 | Dinosaur Hide Belt (287040) | 156.4 |  |  |  | 156.4 | 157.3 | 152.8 | 120.8 | 111.5 | top, guide |  |
| 20 | Cloudrunner Girdle (13252) | 155.7 |  |  |  | 155.7 | 155.0 | 154.4 | 126.4 | 122.3 | top, guide |  |
| 21 | Frostbite Girdle (14502) | 154.1 |  |  |  | 154.1 | 154.5 | 150.7 | 124.0 | 116.6 | top |  |
| 22 | Belt of the Trickster (22325) | 146.9 |  |  |  | 146.9 | 148.7 | 143.4 | 117.7 | 112.3 | top |  |
| 24 | Feralheart Sash (226772) | 126.5 |  |  | 14.8 | 141.3 | 138.6 | 139.7 | 114.7 | 106.2 | set partner |  |
| 25 | Adventurer's Belt of the Tiger (10259, suffix 707) | 136.7 |  |  |  | 136.7 | 135.4 | 135.7 | 115.1 | 112.2 | top |  |
| 26 | Highlander's Leather Girdle (20115) | 140.6 |  |  |  | 140.6 | 136.9 | 140.1 | 115.8 | 109.8 | top |  |
| 27 | Supreme Sash of the Tiger (15434, suffix 707) | 136.1 |  |  |  | 136.1 | 134.8 | 135.1 | 114.8 | 111.9 | top |  |
| 32 | Hivethrasher's Girdle (275614) | 134.6 |  |  |  | 134.6 | 134.5 | 131.1 | 104.8 | 95.5 | guide |  |
| 36 | Highlander's Lizardhide Girdle (20046) | 121.7 |  |  | 7.5 | 129.2 | 126.9 | 127.8 | 101.6 | 93.2 | set partner |  |
| 49 | Feralheart Cord (226780) | 94.6 |  |  | 14.8 | 109.3 | 108.4 | 107.0 | 83.6 | 75.0 | set partner |  |
| 53 | Wildheart Belt (16716) | 80.4 |  |  | 22.8 | 103.2 | 102.4 | 101.2 | 80.9 | 73.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Dreadmist Belt (16702) | 57.6 |  |  | 8.6 | 66.2 | 66.1 | 64.9 | 54.6 | 48.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Magister's Belt (16685) | 46.0 |  |  | 8.6 | 54.6 | 54.6 | 53.6 | 45.1 | 39.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Devout Belt (16696) | 39.4 |  |  | 8.6 | 48.0 | 47.8 | 47.1 | 38.1 | 33.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (31 of 1315 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greatbear Legguards (278958) | 453.2 |  |  |  | 453.2 | 466.3 | 425.9 | 375.0 | 353.8 | top | yes |
| 2 | Grovekeeper Leggings (280989) | 322.8 |  |  | 42.5 | 365.3 | 365.0 | 354.2 | 295.0 | 285.9 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Leggings of Forgotten Duty (278248) | 334.9 |  |  |  | 334.9 | 344.1 | 310.1 | 245.7 | 228.9 | top |  |
| 4 | Feralheart Legguards (226799) | 306.0 |  |  | 14.8 | 320.7 | 320.8 | 308.7 | 249.5 | 239.0 | top, guide |  |
| 5 | Sentinel's Leather Pants (22749) | 304.7 |  |  |  | 304.7 | 304.9 | 298.7 | 246.1 | 232.0 | top, current |  |
| 6 | Grovekeeper Leggings (273896) | 299.4 |  |  |  | 299.4 | 299.0 | 289.5 | 235.0 | 226.4 | top, guide |  |
| 7 | Grovekeeper Kilt (280995) | 275.4 |  |  | 19.5 | 294.9 | 292.1 | 290.9 | 247.7 | 233.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Leggings of the White Summit (278319) | 287.3 |  |  |  | 287.3 | 280.7 | 284.7 | 238.6 | 223.7 | top |  |
| 9 | Plaguehound Leggings (18736) | 244.6 |  |  |  | 244.6 | 282.8 | 198.6 | 198.8 | 187.8 | top |  |
| 10 | Blademaster Leggings (12963) | 253.1 |  |  |  | 253.1 | 282.4 | 209.6 | 200.8 | 183.8 | top |  |
| 11 | Sentinel's Lizardhide Pants (22750) | 281.7 |  |  |  | 281.7 | 278.4 | 278.5 | 231.7 | 216.4 | top |  |
| 12 | Dusksong Dungarees (278294) | 270.4 |  |  |  | 270.4 | 270.2 | 265.2 | 217.9 | 206.2 | top |  |
| 13 | Devilsaur Leggings (15062) | 227.2 |  |  | 42.6 | 269.9 | 263.6 | 268.8 | 232.3 | 222.6 | top |  |
| 14 | Warbear Woolies (15065) | 263.9 |  |  |  | 263.9 | 260.6 | 261.8 | 225.8 | 217.7 | top, guide |  |
| 15 | Grovekeeper Kilt (273888) | 256.5 |  |  |  | 256.5 | 253.9 | 252.7 | 212.1 | 199.1 | top |  |
| 16 | Cadaverous Leggings (14638) | 230.9 |  |  | 25.0 | 256.0 | 250.5 | 253.7 | 213.8 | 201.2 | top |  |
| 17 | Warstrife Leggings (11821) | 252.5 |  |  |  | 252.5 | 252.1 | 242.0 | 186.1 | 174.5 | top, guide |  |
| 18 | Feralheart Trousers (226791) | 224.5 |  |  | 14.8 | 239.2 | 236.7 | 236.1 | 197.4 | 185.7 | top |  |
| 19 | Defias Enforcer's Legguards (276746) | 204.3 |  |  |  | 204.3 | 233.9 | 158.2 | 160.1 | 151.1 | top, unvalued: set not in the sim |  |
| 20 | Shadowcraft Pants (16709) | 200.2 |  |  | 21.4 | 221.6 | 223.2 | 216.8 | 178.3 | 169.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Leggings of Freedom and Sorrow (270115) | 217.6 |  |  |  | 217.6 | 220.8 | 206.3 | 156.5 | 150.5 | top |  |
| 23 | Grovekeeper Trousers (281001) | 164.9 |  |  | 41.9 | 206.8 | 204.9 | 202.8 | 162.6 | 148.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 25 | Adventurer's Legguards of the Tiger (10262, suffix 723) | 201.6 |  |  |  | 201.6 | 199.7 | 199.8 | 167.4 | 162.7 | top |  |
| 33 | Wildheart Kilt (16719) | 168.5 |  |  | 22.8 | 191.3 | 188.1 | 189.0 | 155.0 | 143.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Stormshroud Pants (15057) | 175.8 |  |  | 7.2 | 183.0 | 177.3 | 181.4 | 142.2 | 132.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 51 | Grovekeeper Legguards (280971) | 162.5 |  |  | 0.5 | 163.0 | 161.2 | 158.9 | 118.8 | 104.2 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 55 | Magister's Leggings (16687) | 118.3 |  |  | 8.6 | 126.9 | 158.6 | 87.8 | 104.5 | 93.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Feralheart Pants (226787) | 136.9 |  |  | 14.8 | 151.7 | 150.1 | 148.3 | 112.4 | 100.4 | set partner |  |
| 65 | Feralheart Kilt (226779) | 134.7 |  |  | 14.8 | 149.4 | 147.7 | 146.4 | 111.0 | 99.5 | set partner |  |
| 111 | Dreadmist Leggings (16699) | 89.7 |  |  | 8.6 | 98.3 | 97.6 | 96.2 | 77.3 | 68.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Devout Skirt (16694) | 80.1 |  |  | 8.6 | 88.7 | 88.0 | 86.8 | 68.8 | 61.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (32 of 1105 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 262.8 |  |  | 42.5 | 305.3 | 332.9 | 262.8 | 245.6 | 235.1 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Summitrider Footpads (278274) | 218.1 |  |  |  | 218.1 | 281.6 | 140.1 | 176.1 | 156.1 | top |  |
| 3 | Grovekeeper Treads (273899) | 239.3 |  |  |  | 239.3 | 263.2 | 202.0 | 185.1 | 175.5 | top, guide |  |
| 4 | Grovekeeper Stompers (281002) | 169.8 |  |  | 41.9 | 211.8 | 246.3 | 167.3 | 174.2 | 159.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 5 | Grovekeeper Sandals (280996) | 224.5 |  |  | 19.5 | 243.9 | 243.2 | 240.2 | 205.0 | 195.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 6 | Drudge Boots (21532) | 241.7 |  |  |  | 241.7 | 239.9 | 237.3 | 196.6 | 185.6 | top, current |  |
| 7 | Feralheart Treads (226803) | 223.7 |  |  | 14.8 | 238.5 | 237.3 | 232.3 | 192.2 | 181.5 | top, guide |  |
| 8 | Stillwater Striders (278930) | 231.9 |  |  |  | 231.9 | 231.8 | 227.6 | 189.4 | 180.2 | top |  |
| 9 | Foreststalker Treads (278480) | 225.5 |  |  |  | 225.5 | 224.7 | 221.3 | 182.8 | 172.2 | top |  |
| 10 | Boots of Hidden Tracks (278503) | 222.0 |  |  |  | 222.0 | 222.9 | 216.4 | 174.5 | 162.0 | top |  |
| 11 | Grovekeeper Sandals (273891) | 204.2 |  |  |  | 204.2 | 203.4 | 200.7 | 168.2 | 159.5 | top |  |
| 12 | Boots of Ferocity (22472) | 201.6 |  |  |  | 201.6 | 201.8 | 194.0 | 154.0 | 148.9 | top, guide |  |
| 13 | Shadowcraft Boots (16711) | 166.9 |  |  | 21.4 | 188.3 | 200.6 | 172.3 | 154.5 | 147.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Feralheart Walkers (226794) | 183.6 |  |  | 14.8 | 198.4 | 196.9 | 195.7 | 164.9 | 155.7 | top |  |
| 15 | Highlander's Leather Boots (20052) | 183.9 |  |  | 14.0 | 197.9 | 197.3 | 194.7 | 160.2 | 150.9 | top |  |
| 16 | Cadaverous Walkers (14641) | 167.8 |  |  | 25.0 | 192.8 | 190.1 | 190.3 | 157.9 | 147.2 | top, guide |  |
| 17 | Dawn Treaders (19052) | 189.2 |  |  |  | 189.2 | 188.4 | 185.8 | 154.9 | 146.0 | top |  |
| 18 | Grovewalker Treads (278211) | 187.6 |  |  |  | 187.6 | 186.6 | 185.6 | 154.3 | 150.0 | top |  |
| 19 | Grovekeeper Stompers (273887) | 154.4 |  |  |  | 154.4 | 185.4 | 114.4 | 119.8 | 106.1 | top |  |
| 20 | Dunestalker's Boots (20715) | 184.9 |  |  |  | 184.9 | 184.7 | 181.8 | 151.0 | 144.4 | top |  |
| 21 | Ash Covered Boots (18716) | 182.8 |  |  |  | 182.8 | 183.3 | 176.0 | 134.3 | 124.7 | top, guide |  |
| 22 | Highlander's Lizardhide Boots (20053) | 172.3 |  |  | 7.5 | 179.8 | 178.8 | 176.9 | 143.6 | 133.4 | top |  |
| 23 | Coal Miner Boots (18043) | 176.7 |  |  |  | 176.7 | 173.1 | 169.4 | 130.6 | 123.5 | top |  |
| 37 | Defias Enforcer's Prowlers (287021) | 149.8 |  |  |  | 149.8 | 146.8 | 147.9 | 121.3 | 112.7 | unvalued: set not in the sim |  |
| 56 | Grovekeeper Boots (280967) | 126.7 |  |  | 0.5 | 127.2 | 125.9 | 124.0 | 93.2 | 81.3 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 59 | Feralheart Galoshes (226774) | 109.5 |  |  | 14.8 | 124.3 | 122.9 | 121.9 | 93.8 | 84.2 | set partner |  |
| 61 | Feralheart Sandals (226781) | 105.7 |  |  | 14.8 | 120.4 | 119.3 | 117.9 | 89.6 | 80.3 | set partner |  |
| 62 | Wildheart Boots (16715) | 95.2 |  |  | 22.8 | 118.0 | 117.0 | 115.7 | 89.9 | 81.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Dreadmist Sandals (16704) | 84.5 |  |  | 8.6 | 93.1 | 92.5 | 90.9 | 74.6 | 66.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Devout Sandals (16691) | 60.1 |  |  | 8.6 | 68.7 | 68.2 | 67.2 | 53.5 | 47.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Magister's Boots (16682) | 55.7 |  |  | 8.6 | 64.3 | 63.8 | 63.0 | 50.2 | 44.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Stormcloth Boots (10039) | 56.3 |  |  |  | 56.3 | 55.8 | 55.0 | 42.8 | 38.2 | unvalued: set not in the sim |  |

## finger (35 of 992 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of the Better Half (284716) | 235.7 |  |  |  | 235.7 | 248.2 | 218.8 | 230.2 | 212.9 | top, unvalued: set not in the sim |  |
| 2 | Warden's Signet of Vigilance (275984) | 213.1 |  |  |  | 213.1 | 228.3 | 190.2 | 183.4 | 169.9 | top, guide |  |
| 3 | Watcher's Signet of Vigilance (275980) | 207.2 |  |  |  | 207.2 | 222.5 | 184.5 | 178.3 | 165.5 | top |  |
| 4 | Tracker's Signet of Vigilance (275975) | 196.5 |  |  |  | 196.5 | 211.4 | 174.8 | 171.0 | 158.2 | top |  |
| 5 | Gloomrunner's Ring (278426) | 140.6 |  |  |  | 140.6 | 196.2 | 76.8 | 128.8 | 119.8 | top | yes |
| 6 | Initiate's Signet of Vigilance (275971) | 180.0 |  |  |  | 180.0 | 194.6 | 159.5 | 158.5 | 146.4 | top |  |
| 7 | Ring of Violet Diamonds (278921) | 180.0 |  |  |  | 180.0 | 190.0 | 166.9 | 178.7 | 166.6 | top |  |
| 8 | Warden's Signet of Ferocity (275981) | 136.6 |  |  |  | 136.6 | 170.3 | 95.2 | 129.2 | 121.3 | top |  |
| 9 | Don Julio's Band (19325) | 130.2 |  |  |  | 130.2 | 163.5 | 89.0 | 122.2 | 115.0 | top, current | yes |
| 10 | Watcher's Signet of Ferocity (275976) | 127.4 |  |  |  | 127.4 | 161.3 | 86.0 | 120.3 | 112.7 | top |  |
| 11 | Tracker's Signet of Ferocity (275972) | 112.2 |  |  |  | 112.2 | 146.5 | 70.7 | 105.7 | 98.7 | top |  |
| 12 | Cutthroat's Signet (272408) | 107.8 |  |  |  | 107.8 | 145.5 | 64.9 | 99.0 | 93.5 | top, current |  |
| 13 | Band of the Bound Wyrm (278395) | 97.9 |  |  |  | 97.9 | 140.9 | 47.3 | 89.0 | 80.0 | top |  |
| 14 | Initiate's Signet of Ferocity (275968) | 103.0 |  |  |  | 103.0 | 137.6 | 61.5 | 96.8 | 90.1 | top |  |
| 15 | Nordrassil's Ward (279518) | 129.4 |  |  |  | 129.4 | 131.1 | 121.5 | 98.1 | 96.0 | top |  |
| 16 | Blackstone Ring (17713) | 91.4 |  |  |  | 91.4 | 126.0 | 50.3 | 86.7 | 81.1 | top |  |
| 17 | Ring of Root and Star (278506) | 121.5 |  |  |  | 121.5 | 122.0 | 117.0 | 104.4 | 102.4 | top |  |
| 18 | Venomvessel Ring (280015) | 78.7 |  |  |  | 78.7 | 118.3 | 32.3 | 71.5 | 64.0 | top |  |
| 19 | Ring of Last Light (278311) | 116.4 |  |  |  | 116.4 | 112.5 | 117.1 | 111.6 | 108.4 | top |  |
| 20 | Tarnished Elven Ring (18500) | 72.6 |  |  |  | 72.6 | 109.8 | 30.7 | 67.7 | 64.2 | top |  |
| 21 | Myrmidon's Signet (2246) | 107.6 |  |  |  | 107.6 | 106.8 | 106.4 | 100.2 | 95.8 | top |  |
| 22 | Ring of Awareness (272409) | 100.4 |  |  |  | 100.4 | 102.2 | 92.3 | 73.6 | 75.0 | top, guide |  |
| 24 | Protector's Band (19514) | 96.8 |  |  |  | 96.8 | 96.4 | 96.3 | 92.0 | 90.3 | top |  |
| 25 | Loop of Lingering Echoes (278433) | 93.4 |  |  |  | 93.4 | 89.4 | 95.0 | 93.1 | 92.0 | top |  |
| 26 | Band of the Steadfast Hero (22331) | 93.0 |  |  |  | 93.0 | 94.3 | 86.4 | 70.6 | 70.5 | top, guide |  |
| 27 | Ezra's Seal of Authenticity (276396) | 92.4 |  |  |  | 92.4 | 91.6 | 89.0 | 76.8 | 73.2 | top |  |
| 28 | Nighthunt Signet (278547) | 88.3 |  |  |  | 88.3 | 88.7 | 87.5 | 86.1 | 83.0 | top |  |
| 29 | Band of the Ogre King (18522) | 85.2 |  |  |  | 85.2 | 83.1 | 85.0 | 80.9 | 77.2 | top |  |
| 30 | Signet of the Soulless Rider (284102) | 68.6 |  |  |  | 68.6 | 84.5 | 48.9 | 67.8 | 65.9 | unvalued: set not in the sim |  |
| 37 | Band of Flesh (13373) | 81.1 |  |  |  | 81.1 | 80.7 | 79.9 | 72.7 | 67.9 | guide |  |
| 44 | Ouroboros Ring (260216) | 74.8 |  |  |  | 74.8 | 74.1 | 74.2 | 65.1 | 60.5 | guide |  |
| 50 | Naglering (11669) | 61.6 | 7.4 |  |  | 69.1 | 70.9 | 63.9 | 49.3 | 48.2 | guide |  |
| 60 | Ring of Demonic Potency (18315) | 63.5 |  |  |  | 63.5 | 65.8 | 56.6 | 41.5 | 42.0 | guide |  |
| 83 | Ring of Protection (15855) | 46.1 |  |  |  | 46.1 | 46.7 | 45.4 | 35.1 | 31.2 | guide |  |
| 155 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (68 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 308.7 |  |  | 308.7 | 308.7 | 308.7 | 308.7 | 308.7 | top, current | yes |
| 2 | Adaptive Combat Assistant (272437) | 133.5 | 44.6 |  |  | 178.1 | 192.1 | 162.3 | 175.9 | 162.5 | top, current | yes |
| 3 | Everlook Pathcarver (274759) | 0.4 | 157.7 |  |  | 158.1 | 157.7 | 157.7 | 157.7 | 157.7 | top |  |
| 4 | Everlook Delivery Bot (274760) | 0.0 | 153.8 |  |  | 153.8 | 153.8 | 153.8 | 153.8 | 153.8 | top |  |
| 5 | Blackhand's Breadth (13965) | 36.6 | 113.1 |  |  | 149.7 | 148.0 | 150.1 | 148.0 | 147.6 | top |  |
| 6 | Heart of Wyrmthalak (22321) | 19.3 | 86.1 |  |  | 105.4 | 99.3 | 103.9 | 99.6 | 99.2 | top, guide |  |
| 7 | Smokey's Lighter (13171) | 0.0 | 104.5 |  |  | 104.5 | 104.5 | 104.5 | 104.5 | 104.5 | top |  |
| 8 | Prism of Duality (278304) | 51.1 |  |  |  | 51.1 | 94.3 | 1.6 | 47.8 | 43.0 | top |  |
| 9 | Seed of Eternity (278208) | 78.3 |  |  |  | 78.3 | 81.5 | 68.7 | 48.5 | 50.3 | top |  |
| 10 | Flamebreak Talisman (280071) | 25.2 | 55.5 |  |  | 80.7 | 72.8 | 78.8 | 73.2 | 72.6 | top |  |
| 11 | Darkmoon Card: Heroism (19287) | 0.0 | 80.0 |  |  | 80.0 | 80.0 | 80.0 | 80.0 | 80.0 | top |  |
| 12 | Darkmoon Card: Maelstrom (19289) | 0.0 | 78.6 |  |  | 78.6 | 78.6 | 78.6 | 78.6 | 78.6 | top, guide |  |
| 13 | Smolderweb's Eye (13213) | 42.7 |  |  |  | 42.7 | 78.6 | 1.3 | 39.8 | 35.8 | top |  |
| 14 | Golden Banana (270226) | 0.0 | 77.4 |  |  | 77.4 | 77.4 | 77.4 | 77.4 | 77.4 | top |  |
| 15 | Onyxia Blood Talisman (18406) | 76.5 |  |  |  | 76.5 | 67.4 | 66.8 | 44.6 | 47.5 | top |  |
| 16 | Cleansed Vilebranch Medallion (270275) | 51.8 |  |  |  | 51.8 | 76.0 | 23.3 | 50.1 | 47.3 | top, guide |  |
| 17 | Defender's Grip Stabilizer (272440) | 64.0 |  |  |  | 64.0 | 68.2 | 52.7 | 30.2 | 36.3 | top, guide |  |
| 18 | Hand of Justice (11815) | 18.8 | 41.5 |  |  | 60.4 | 59.5 | 60.7 | 60.6 | 60.6 | top, guide |  |
| 19 | Behemoth Bones (280065) | 53.3 |  |  |  | 53.3 | 51.0 | 54.4 | 54.0 | 54.0 | top |  |
| 20 | Stormpike Insignia Rank 6 (17904) | 49.2 |  |  |  | 49.2 | 47.4 | 47.8 | 34.6 | 28.1 | top, unvalued: unmodelled use |  |
| 21 | Counterattack Lodestone (18537) | 47.0 |  |  |  | 47.0 | 45.0 | 48.0 | 47.6 | 47.7 | top |  |
| 22 | The Hanging Thread (278939) | 47.0 |  |  |  | 47.0 | 45.0 | 48.0 | 47.6 | 47.7 | top |  |
| 23 | The Lion Horn of Stormwind (14557) | 39.4 |  |  |  | 39.4 | 42.0 | 32.5 | 18.6 | 22.3 | guide |  |
| 24 | Cannonball Runner (13382) | 21.3 |  |  |  | 21.3 | 39.3 | 0.7 | 19.9 | 17.9 | guide: unmodelled use |  |
| 25 | Lucky Shovelnose Tuft (280060) | 37.1 |  |  |  | 37.1 | 35.5 | 37.9 | 37.6 | 37.6 | top |  |
| 30 | Talisman of Arathor (20071) | 34.9 |  |  |  | 34.9 | 34.8 | 33.8 | 30.3 | 26.9 | unvalued: unmodelled use |  |
| 31 | Vigilance Charm (18370) | 33.9 |  |  |  | 33.9 | 32.4 | 34.6 | 34.3 | 34.3 | guide |  |
| 33 | Force of Will (11810) | 19.7 | 8.1 |  |  | 27.7 | 29.1 | 24.3 | 17.4 | 19.2 | guide |  |
| 34 | Talisman of Arathor (21117) | 29.0 |  |  |  | 29.0 | 29.0 | 28.2 | 25.3 | 22.4 | unvalued: unmodelled use |  |
| 38 | Hyper-Radiant Flame Reflector (18638) | 26.7 |  |  |  | 26.7 | 18.3 | 24.7 | 18.8 | 18.1 | unvalued: unmodelled use |  |
| 43 | Mark of Tyranny (13966) | 24.6 |  |  |  | 24.6 | 23.7 | 23.9 | 17.3 | 14.0 | guide |  |
| 44 | Stormpike Insignia Rank 3 (17901) | 24.6 |  |  |  | 24.6 | 23.7 | 23.9 | 17.3 | 14.0 | unvalued: unmodelled use |  |
| 45 | Stormpike Insignia Rank 4 (17902) | 24.6 |  |  |  | 24.6 | 23.7 | 23.9 | 17.3 | 14.0 | unvalued: unmodelled use |  |
| 46 | Stormpike Insignia Rank 5 (17903) | 24.6 |  |  |  | 24.6 | 23.7 | 23.9 | 17.3 | 14.0 | unvalued: unmodelled use |  |
| 47 | Arena Grand Master (19024) | 24.6 |  |  |  | 24.6 | 23.7 | 23.9 | 17.3 | 14.0 | unvalued: unmodelled use |  |
| 51 | Bolt's Charged Eyeball (280032) | 0.0 | 20.7 |  |  | 20.7 | 20.7 | 20.7 | 20.7 | 20.7 | guide |  |
| 53 | Mark of the Chosen (17774) | 0.0 | 20.3 |  |  | 20.3 | 20.3 | 20.3 | 20.3 | 20.3 | guide |  |
| 55 | Smoking Heart of the Mountain (11811) | 10.5 |  |  |  | 10.5 | 7.1 | 9.6 | 7.3 | 7.1 | guide |  |
| 60 | Infernal Lasso (219345) | 1.9 |  |  |  | 1.9 | 1.8 | 1.9 | 1.9 | 1.9 | unvalued: unmodelled use |  |
| 67 | Heart of Noxxion (17744) | 0.2 |  |  |  | 0.2 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 75 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 76 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 104 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 112 | Thunderbrew's Boot Flask (744) | -0.1 |  |  |  | -0.1 | -0.1 | -0.1 | -0.1 | -0.1 | unvalued: unmodelled use |  |
| 113 | Ankh of Life (1713) | -0.2 |  |  |  | -0.2 | -0.2 | -0.2 | -0.2 | -0.2 | unvalued: unmodelled use |  |

## mainhand (62 of 879 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 69.2 | 675.3 |  |  | 744.5 | 742.8 | 745.3 | 744.1 | 744.4 | top, top two-hand, guide |  |
| 2 | Ancient Verdict (278991) | 189.6 |  |  |  | 189.6 | 188.6 | 182.1 | 160.7 | 155.5 | top, top two-hand |  |
| 3 | Impervious Giant (11921) | 153.8 |  |  |  | 153.8 | 187.3 | 111.6 | 140.1 | 130.1 | top, top two-hand, guide |  |
| 4 | The Unstoppable Force (19323) | 183.5 |  |  |  | 183.5 | 177.4 | 184.2 | 174.5 | 168.9 | top, top two-hand, current: unmodelled chance on hit |  |
| 5 | Hammer of Thundering Hooves (280018) | 167.2 |  |  |  | 167.2 | 162.0 | 167.9 | 160.2 | 155.0 | top, top two-hand |  |
| 6 | Ironbark Staff (20069) | 162.5 |  |  |  | 162.5 | 158.6 | 162.8 | 147.8 | 139.5 | top, top two-hand |  |
| 7 | Pylon Poker (287046) | 127.1 |  |  |  | 127.1 | 159.4 | 87.5 | 125.3 | 121.4 | top, top two-hand |  |
| 8 | Abysswalker Greathammer (280206) | 157.8 |  |  |  | 157.8 | 153.9 | 157.5 | 149.8 | 143.1 | top, top two-hand | yes |
| 9 | Enchanted Battlehammer (12776) | 85.2 |  |  |  | 85.2 | 157.2 | 2.7 | 79.6 | 71.7 | top, top two-hand |  |
| 10 | Lord Valthalak's Staff of Command (22335) | 121.3 |  |  |  | 121.3 | 156.6 | 78.9 | 112.6 | 100.9 | top, top two-hand |  |
| 11 | Greenhammer (279261) | 101.4 |  |  |  | 101.4 | 138.4 | 58.6 | 92.4 | 85.4 | top one-hand, top, guide |  |
| 12 | Ironfoe (11684) | 0.0 | 135.1 |  |  | 135.1 | 135.1 | 135.1 | 135.1 | 135.1 | top, top one-hand |  |
| 13 | Unyielding Maul (18531) | 129.7 |  |  |  | 129.7 | 134.1 | 118.9 | 83.2 | 81.9 | top, top two-hand, guide |  |
| 14 | Fist of Omokk (13167) | 133.1 |  |  |  | 133.1 | 128.8 | 134.0 | 129.8 | 126.5 | top, top two-hand |  |
| 15 | Slavedriver's Cane (13372) | 133.1 |  |  |  | 133.1 | 128.8 | 134.0 | 129.8 | 126.5 | top, top two-hand |  |
| 16 | Staff of Sorrow (280082) | 79.7 |  |  |  | 79.7 | 133.0 | 18.4 | 76.9 | 69.7 | top |  |
| 17 | Dream's Divide (279513) | 96.0 |  |  |  | 96.0 | 130.9 | 54.6 | 90.0 | 82.3 | top one-hand, top |  |
| 18 | Alcaz Willcrusher (276732) | 128.9 |  |  |  | 128.9 | 123.3 | 130.1 | 120.8 | 117.2 | top, top two-hand |  |
| 19 | Bonecrusher (18420) | 124.6 |  |  |  | 124.6 | 119.1 | 126.9 | 124.1 | 123.7 | top, top two-hand |  |
| 20 | Fierce Mauler of the Beast (15266, suffix 990574) | 121.5 |  |  |  | 121.5 | 121.5 | 119.7 | 112.0 | 107.0 | top |  |
| 20 | Fierce Mauler of the Champion (15266, suffix 990575) | 124.9 |  |  |  | 124.9 | 125.2 | 118.7 | 102.2 | 99.4 | top |  |
| 20 | Fierce Mauler of the Tiger (15266, suffix 720) | 114.9 |  |  |  | 114.9 | 114.5 | 115.0 | 111.9 | 112.8 | top |  |
| 21 | Brutehammer of the Beast (15267, suffix 990574) | 121.5 |  |  |  | 121.5 | 121.5 | 119.7 | 112.0 | 107.0 | top |  |
| 21 | Brutehammer of the Champion (15267, suffix 990575) | 124.9 |  |  |  | 124.9 | 125.2 | 118.7 | 102.2 | 99.4 | top |  |
| 21 | Brutehammer of the Tiger (15267, suffix 720) | 114.9 |  |  |  | 114.9 | 114.5 | 115.0 | 111.9 | 112.8 | top |  |
| 22 | Mastersmith's Hammer (18048) | 87.4 |  |  |  | 87.4 | 122.5 | 45.9 | 81.1 | 74.3 | top one-hand |  |
| 23 | Blanchard's Stout (13046) | 118.7 |  |  |  | 118.7 | 113.4 | 118.3 | 111.7 | 107.4 | top |  |
| 24 | Hand of the Zealous (276397) | 117.0 |  |  |  | 117.0 | 114.6 | 116.2 | 108.6 | 100.6 | top |  |
| 25 | Solstice Staff of the Beast (15278, suffix 990542) | 115.3 |  |  |  | 115.3 | 115.4 | 113.4 | 106.1 | 101.3 | top |  |
| 25 | Solstice Staff of the Tiger (15278, suffix 717) | 108.5 |  |  |  | 108.5 | 108.1 | 108.6 | 105.6 | 106.5 | top |  |
| 26 | Headmaster's Charge (13937) | 107.7 | 4.7 |  |  | 112.4 | 111.3 | 110.7 | 101.5 | 93.0 | top |  |
| 27 | Wild Malleus (260215) | 111.7 |  |  |  | 111.7 | 111.2 | 110.9 | 105.4 | 102.6 | top |  |
| 28 | Painbringer of the Tiger (15265, suffix 717) | 108.5 |  |  |  | 108.5 | 108.1 | 108.6 | 105.6 | 106.5 | top |  |
| 29 | Magus Long Staff of the Tiger (15276, suffix 717) | 108.5 |  |  |  | 108.5 | 108.1 | 108.6 | 105.6 | 106.5 | top |  |
| 32 | Shadowblade (2163) | 57.6 | 12.5 |  |  | 70.1 | 106.7 | 28.5 | 66.3 | 62.5 | top one-hand |  |
| 33 | Secare'alas, Edge of Shattering Skies (278461) | 65.9 |  |  |  | 65.9 | 101.8 | 23.9 | 60.0 | 53.8 | top one-hand |  |
| 44 | Sageclaw (20070) | 84.2 |  |  |  | 84.2 | 81.5 | 84.8 | 78.3 | 75.4 | top one-hand |  |
| 45 | Deepscar Knucklebreaker (278555) | 84.3 |  |  |  | 84.3 | 82.2 | 84.0 | 78.9 | 75.0 | top one-hand |  |
| 48 | Stormwraith's Talon (278220) | 79.8 |  |  |  | 79.8 | 79.7 | 78.4 | 72.1 | 67.9 | top one-hand |  |
| 51 | Swiftstrike Cudgel (11964) | 49.1 |  |  |  | 49.1 | 78.5 | 15.7 | 45.8 | 42.8 | top one-hand |  |
| 54 | Spire of the Stoneshaper (12532) | 73.8 |  |  |  | 73.8 | 73.1 | 72.6 | 67.8 | 60.7 | unvalued: unmodelled use |  |
| 59 | Grove Subjugator's Blade (287034) | 69.9 |  |  |  | 69.9 | 67.3 | 70.5 | 66.2 | 64.1 | top one-hand |  |
| 61 | Enchanted Azsharite Felbane Staff (10698) | 62.7 |  |  |  | 62.7 | 60.0 | 64.0 | 63.5 | 63.6 | unvalued: unmodelled use |  |
| 62 | Lefty's Brass Knuckle (22317) | 63.1 |  |  |  | 63.1 | 63.4 | 62.8 | 60.9 | 61.5 | top one-hand |  |
| 64 | Bloodfist (11744) | 36.2 | 26.9 |  |  | 63.1 | 62.3 | 63.0 | 61.1 | 59.4 | top one-hand |  |
| 65 | Mass of McGowan (13006) | 62.9 |  |  |  | 62.9 | 61.4 | 62.7 | 59.6 | 56.8 | top one-hand |  |
| 66 | Timeworn Mace (18376) | 62.3 |  |  |  | 62.3 | 61.5 | 61.9 | 55.9 | 52.4 | top one-hand |  |
| 67 | Hammer of the Vesper (18683) | 62.0 |  |  |  | 62.0 | 60.8 | 61.5 | 57.8 | 54.4 | top one-hand |  |
| 69 | Felstriker (12590) | 0.0 | 61.1 |  |  | 61.1 | 61.1 | 61.1 | 61.1 | 61.1 | top one-hand |  |
| 90 | Hammer of the Titans (12796) | 50.8 |  |  |  | 50.8 | 48.6 | 51.8 | 51.5 | 51.5 | unvalued: unmodelled chance on hit |  |
| 123 | Eskhandar's Right Claw (18203) | 0.0 | 32.9 |  | 10.3 | 43.2 | 43.2 | 43.2 | 43.2 | 43.2 | set partner |  |
| 148 | Fist of Stone (17733) | 31.9 |  |  |  | 31.9 | 31.9 | 30.9 | 27.7 | 24.6 | unvalued: unmodelled chance on hit |  |
| 151 | Enchanted Azsharite Felbane Dagger (10697) | 28.2 |  |  |  | 28.2 | 27.0 | 28.8 | 28.6 | 28.6 | unvalued: unmodelled use |  |
| 193 | Fist of the Damned (10804) | 9.8 |  |  |  | 9.8 | 10.5 | 8.1 | 4.6 | 5.6 | unvalued: unmodelled chance on hit |  |
| 201 | Fist of Stone (17943) | 5.3 |  |  |  | 5.3 | 5.5 | 5.3 | 3.3 | 2.9 | unvalued: unmodelled chance on hit |  |
| 207 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 209 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 210 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 211 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 212 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 214 | Malown's Slam (13393) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 216 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (27 of 725 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skull of Burning Shadows (13524) | 57.4 |  |  |  | 57.4 | 88.8 | 15.1 | 50.2 | 45.9 | top |  |
| 2 | Tome of Knowledge (13385) | 74.7 |  |  |  | 74.7 | 74.6 | 74.0 | 71.0 | 68.4 | top |  |
| 3 | Scepter of Interminable Focus (22329) | 58.2 |  |  |  | 58.2 | 74.5 | 38.0 | 55.7 | 52.6 | top |  |
| 4 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 70.2 |  |  |  | 70.2 | 70.0 | 70.3 | 68.4 | 68.9 | top |  |
| 5 | Master's Rod of the Tiger (15942, suffix 699) | 70.2 |  |  |  | 70.2 | 70.0 | 70.3 | 68.4 | 68.9 | top |  |
| 6 | Eternal Rod of the Tiger (15989, suffix 699) | 70.2 |  |  |  | 70.2 | 70.0 | 70.3 | 68.4 | 68.9 | top |  |
| 7 | Elegant Scepter of the Tiger (15940, suffix 696) | 63.8 |  |  |  | 63.8 | 63.6 | 63.9 | 62.1 | 62.7 | top |  |
| 8 | Bonecaster's Star of the Tiger (15986, suffix 696) | 63.8 |  |  |  | 63.8 | 63.6 | 63.9 | 62.1 | 62.7 | top |  |
| 9 | Astral Orb of the Tiger (15987, suffix 696) | 63.8 |  |  |  | 63.8 | 63.6 | 63.9 | 62.1 | 62.7 | top |  |
| 10 | Resplendent Orb of the Tiger (15988, suffix 696) | 63.8 |  |  |  | 63.8 | 63.6 | 63.9 | 62.1 | 62.7 | top |  |
| 11 | Cloud Stone (17737) | 34.5 |  |  |  | 34.5 | 63.4 | 1.5 | 32.9 | 29.0 | top |  |
| 12 | Abjurer's Crystal of the Tiger (9944, suffix 693) | 57.5 |  |  |  | 57.5 | 57.2 | 57.5 | 55.9 | 56.4 | top |  |
| 13 | Duskwoven Branch of the Tiger (15936, suffix 693) | 57.5 |  |  |  | 57.5 | 57.2 | 57.5 | 55.9 | 56.4 | top |  |
| 14 | Mystical Orb of the Tiger (15938, suffix 693) | 57.5 |  |  |  | 57.5 | 57.2 | 57.5 | 55.9 | 56.4 | top |  |
| 15 | Councillor's Scepter of the Tiger (15939, suffix 693) | 57.5 |  |  |  | 57.5 | 57.2 | 57.5 | 55.9 | 56.4 | top |  |
| 16 | Opulent Scepter of the Tiger (15984, suffix 693) | 57.5 |  |  |  | 57.5 | 57.2 | 57.5 | 55.9 | 56.4 | top |  |
| 17 | Arachnidian Branch of the Tiger (15985, suffix 693) | 57.5 |  |  |  | 57.5 | 57.2 | 57.5 | 55.9 | 56.4 | top |  |
| 18 | Insurgent's Manifesto (271932) | 51.6 |  |  |  | 51.6 | 51.5 | 50.2 | 45.8 | 40.3 | top |  |
| 19 | Gossamer Rod of the Tiger (7557, suffix 690) | 51.1 |  |  |  | 51.1 | 50.9 | 51.1 | 49.7 | 50.1 | top |  |
| 20 | Bloodwoven Rod of the Tiger (15982, suffix 690) | 51.1 |  |  |  | 51.1 | 50.9 | 51.1 | 49.7 | 50.1 | top |  |
| 21 | Gaea's Scepter of the Tiger (15983, suffix 690) | 51.1 |  |  |  | 51.1 | 50.9 | 51.1 | 49.7 | 50.1 | top |  |
| 22 | Despair's End (278405) | 43.9 |  |  |  | 43.9 | 43.8 | 42.7 | 39.7 | 34.6 | top |  |
| 24 | Brightly Glowing Stone (18523) | 43.0 |  |  |  | 43.0 | 42.8 | 41.9 | 37.7 | 33.8 | top |  |
| 31 | Furbolg Medicine Pouch (16768) | 29.0 |  |  |  | 29.0 | 29.0 | 28.2 | 25.3 | 22.4 | unvalued: unmodelled use |  |
| 32 | Ancient Cornerstone Grimoire (17067) | 28.5 |  |  |  | 28.5 | 28.4 | 28.0 | 26.7 | 23.2 | unvalued: unmodelled use |  |
| 37 | Book of the Dead (13353) | 23.8 |  |  |  | 23.8 | 24.0 | 23.1 | 22.0 | 18.5 | unvalued: unmodelled use |  |
| 72 | Lapidis Tankard of Tidesippe (4696) | -44.9 |  |  |  | -44.9 | -46.7 | -43.9 | -41.3 | -42.5 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 21.1 |  |  | 21.1 | 21.1 | 21.1 | 21.1 | 21.1 | top, current |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 16.8 |  |  | 16.8 | 16.8 | 16.8 | 16.8 | 16.8 | top, guide |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide | yes |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

