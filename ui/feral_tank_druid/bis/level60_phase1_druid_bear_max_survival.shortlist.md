# Shortlist: druid_bear_max_survival

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `2a143b17acf3de4bb6a7`, in 1m20s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 2.0% (below 8% hit), Defense 330.0 (below 440 Defense).

Final set: hit 2.8% (below 8% hit), Defense 414.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 56.6090, Dodge 55.9824, Hit 45.9576, Crit 26.8529, Defense 6.9172, Agility 5.0373
- below 8% hit: Expertise 121.9203, Hit 76.3808, Dodge 44.0295, Crit 37.1339, Defense 8.6440, Agility 5.0498
- above 8% hit: Expertise 60.0971, Dodge 40.2086, Crit 35.5823, Defense 7.3589, Stamina 4.4763, Agility 3.8391
- below 440 Defense: Expertise 87.5747, Hit 60.2796, Crit 34.4845, Dodge 33.4886, Defense 5.0580, Agility 3.7514
- above 440 Defense: Expertise 94.5027, Hit 54.8433, Dodge 32.8743, Crit 26.8926, Stamina 3.2067, Strength 2.5542

## head (38 of 1247 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Roostkeeper's Visage (278273) | 437.3 |  |  |  | 437.3 | 516.2 | 443.3 | 366.8 | 316.5 | top |  |
| 2 | Grovekeeper Headdress (280986) | 408.4 |  |  | 35.9 | 444.3 | 455.1 | 432.8 | 329.8 | 272.4 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 3 | Mask of the Dreadmother (278936) | 432.8 |  |  |  | 432.8 | 453.4 | 418.7 | 321.1 | 248.0 | top |  |
| 4 | Mask of Festering Madness (278237) | 412.0 |  |  |  | 412.0 | 450.0 | 320.9 | 325.2 | 259.2 | top |  |
| 5 | Outlaw's Collar (279253) | 409.6 |  |  |  | 409.6 | 424.6 | 388.8 | 314.3 | 247.9 | top, current |  |
| 6 | Feralheart Faceguard (226801) | 393.9 |  |  | 13.9 | 407.8 | 418.6 | 394.2 | 305.4 | 252.9 | top, guide |  |
| 7 | Mask of the Unforgiven (13404) | 318.1 |  |  |  | 318.1 | 401.5 | 238.3 | 292.0 | 238.0 | top, guide |  |
| 8 | Warbear Helm (252485) | 383.7 |  |  |  | 383.7 | 385.4 | 363.3 | 285.8 | 239.9 | top, guide |  |
| 9 | Feralheart Cap (226792) | 341.5 |  |  | 13.9 | 355.4 | 370.4 | 346.1 | 281.9 | 231.9 | top |  |
| 10 | Grovekeeper Antlers (280992) | 336.6 |  |  | 17.2 | 353.9 | 359.1 | 339.6 | 269.1 | 227.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Defias Enforcer's Mask (287019) | 276.0 |  |  |  | 276.0 | 343.7 | 277.9 | 249.8 | 236.7 | top, guide: set not in the sim |  |
| 12 | Tattered Leather Hood (18698) | 309.6 |  |  |  | 309.6 | 339.6 | 246.9 | 246.4 | 205.5 | top, guide |  |
| 13 | Shadowcraft Cap (16707) | 313.5 |  |  | 13.7 | 327.2 | 329.2 | 299.3 | 239.7 | 192.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Grovekeeper Cowl (280998) | 275.9 |  |  | 16.6 | 292.5 | 324.5 | 244.7 | 236.5 | 206.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 15 | Eye of Rend (12587) | 286.4 |  |  |  | 286.4 | 320.9 | 277.3 | 246.1 | 211.1 | top |  |
| 16 | Bone Ring Helm (14539) | 313.5 |  |  |  | 313.5 | 320.3 | 303.1 | 226.3 | 182.8 | top, guide |  |
| 17 | Ghostshroud (11925) | 302.8 |  |  |  | 302.8 | 305.5 | 277.9 | 221.3 | 176.6 | top |  |
| 18 | Shapeshifter's Helm (270117) | 288.4 |  |  |  | 288.4 | 302.8 | 267.1 | 204.0 | 143.4 | top |  |
| 19 | Felhide Cap (18325) | 287.5 |  |  |  | 287.5 | 289.6 | 254.4 | 208.3 | 158.4 | top |  |
| 20 | Scarlet Executioner's Guise (284086) | 232.8 |  |  |  | 232.8 | 287.0 | 174.3 | 215.8 | 193.2 | top |  |
| 21 | Supreme Crown of the Champion (15439, suffix 990575) | 260.6 |  |  |  | 260.6 | 273.2 | 260.9 | 190.1 | 152.0 | top |  |
| 21 | Supreme Crown of the Monkey (15439, suffix 638) | 282.0 |  |  |  | 282.0 | 283.0 | 253.7 | 199.4 | 154.3 | top |  |
| 22 | Helm of Fire (8348) | 227.9 | 45.4 |  |  | 273.3 | 275.6 | 248.0 | 207.8 | 168.2 | top |  |
| 23 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 259.2 |  |  |  | 259.2 | 271.7 | 259.5 | 189.2 | 151.3 | top |  |
| 24 | Mighty Helmet of the Champion (10150, suffix 990575) | 258.4 |  |  |  | 258.4 | 271.0 | 258.8 | 188.8 | 151.0 | top |  |
| 25 | Grand Crown of the Champion (15193, suffix 990575) | 258.4 |  |  |  | 258.4 | 271.0 | 258.8 | 188.8 | 151.0 | top |  |
| 27 | Cowl of Winter's Grace (278313) | 255.1 |  |  |  | 255.1 | 266.6 | 258.8 | 192.5 | 160.0 | top |  |
| 29 | Shawl of the Seventh Vision (279484) | 228.1 |  |  |  | 228.1 | 256.1 | 177.3 | 190.0 | 166.7 | top |  |
| 38 | Feralheart Headdress (226786) | 214.8 |  |  | 13.9 | 228.7 | 241.2 | 234.1 | 176.9 | 148.0 | set partner |  |
| 39 | Feralheart Cowl (226773) | 212.9 |  |  | 13.9 | 226.8 | 239.8 | 233.0 | 176.1 | 147.6 | set partner |  |
| 42 | Stormrage Cover (16900) | 229.6 |  |  |  | 229.6 | 232.1 | 225.6 | 156.7 | 130.5 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Grovekeeper Cover (280977) | 214.1 |  |  | 0.4 | 214.5 | 216.5 | 210.7 | 147.6 | 123.8 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 56 | Wildheart Cowl (16720) | 167.3 |  |  | 14.8 | 182.1 | 186.1 | 182.2 | 132.1 | 114.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Mask (16698) | 126.6 |  |  | 3.4 | 130.0 | 129.8 | 127.7 | 93.4 | 80.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Devout Crown (16693) | 115.8 |  |  | 3.4 | 119.2 | 119.4 | 117.3 | 85.0 | 72.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Magister's Crown (16686) | 102.8 |  |  | 3.4 | 106.2 | 107.1 | 105.6 | 75.5 | 64.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Twilight Cultist Cowl (20408) | 45.9 |  |  |  | 45.9 | 48.1 | 45.7 | 28.7 | 22.3 | unvalued: set not in the sim |  |
| 129 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (30 of 617 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Great Bear's Mark (278323) | 193.0 |  |  |  | 193.0 | 265.8 | 198.4 | 197.2 | 184.2 | top |  |
| 2 | Onyxia Tooth Pendant (18404) | 163.7 |  |  |  | 163.7 | 203.0 | 114.6 | 168.0 | 139.2 | top |  |
| 3 | Gorget of Remorse (278475) | 153.8 |  |  |  | 153.8 | 201.5 | 135.2 | 161.3 | 157.2 | top |  |
| 4 | Oath of Elune (278538) | 196.4 |  |  |  | 196.4 | 190.7 | 180.5 | 143.6 | 122.0 | top |  |
| 5 | Horn of Ve'han (275736) | 141.8 |  |  |  | 141.8 | 187.9 | 84.6 | 139.4 | 114.3 | top, guide |  |
| 6 | Skywarden Pendant (278298) | 158.9 |  |  |  | 158.9 | 187.5 | 97.0 | 144.8 | 118.9 | top |  |
| 7 | Amulet of the Darkmoon (19491) | 168.7 |  |  |  | 168.7 | 168.5 | 146.4 | 132.6 | 104.3 | top, current | yes |
| 8 | Eskhandar's Collar (18205) | 149.2 |  |  | 11.9 | 161.1 | 156.6 | 150.3 | 129.9 | 116.5 | top |  |
| 9 | Talisman of Evasion (13177) | 137.8 |  |  |  | 137.8 | 136.3 | 115.1 | 93.8 | 65.7 | top, guide |  |
| 10 | Beads of Ogre Might (22150) | 106.5 |  |  |  | 106.5 | 137.2 | 64.4 | 112.7 | 104.7 | top, guide |  |
| 11 | Evil Eye Pendant (18381) | 124.0 |  |  |  | 124.0 | 136.3 | 109.1 | 91.7 | 52.2 | top, guide |  |
| 12 | Everstaring Abomination Eye (284097) | 107.6 |  |  |  | 107.6 | 135.4 | 60.4 | 106.7 | 96.5 | top |  |
| 13 | Star of Mystaria (12103) | 93.3 |  |  |  | 93.3 | 131.4 | 35.1 | 103.8 | 94.1 | top |  |
| 14 | Artifact Seeker's Pendant (277202) | 129.7 |  |  |  | 129.7 | 128.4 | 119.2 | 103.1 | 87.5 | top |  |
| 15 | Pendant of Celerity (22340) | 96.3 |  |  |  | 96.3 | 126.9 | 40.7 | 97.8 | 79.4 | top |  |
| 16 | Verek's Collar (11755) | 125.3 |  |  |  | 125.3 | 118.0 | 110.8 | 89.0 | 77.2 | top |  |
| 17 | Sentinel's Medallion (19538) | 123.0 |  |  |  | 123.0 | 121.2 | 102.3 | 92.1 | 68.9 | top |  |
| 18 | Medallion of Grand Marshal Morris (13091) | 102.4 |  |  |  | 102.4 | 118.2 | 104.9 | 75.6 | 44.4 | top, guide |  |
| 19 | Riptide Pendant (278933) | 107.5 |  |  |  | 107.5 | 117.8 | 117.6 | 103.5 | 92.2 | top |  |
| 20 | Mark of Captivity (287024) | 103.9 |  |  |  | 103.9 | 111.3 | 105.2 | 81.8 | 63.3 | top |  |
| 21 | Nacreous Shell Necklace (22403) | 81.3 |  |  |  | 81.3 | 110.5 | 36.5 | 87.5 | 79.4 | top |  |
| 22 | Prismatic Pendant of the Beast (12048, suffix 990309) | 104.9 |  |  |  | 104.9 | 103.4 | 94.9 | 82.0 | 68.5 | top |  |
| 22 | Prismatic Pendant of the Champion (12048, suffix 990417) | 95.6 |  |  |  | 95.6 | 99.4 | 95.9 | 76.0 | 62.9 | top |  |
| 23 | Sentinel's Medallion (19539) | 98.4 |  |  |  | 98.4 | 96.9 | 81.9 | 73.6 | 55.2 | top |  |
| 25 | Granite Necklace of the Champion (12036, suffix 990421) | 88.3 |  |  |  | 88.3 | 92.2 | 88.5 | 69.9 | 57.2 | top |  |
| 26 | Shockseed Amulet (278546) | 89.1 |  |  |  | 89.1 | 96.6 | 95.5 | 84.6 | 70.2 | top |  |
| 28 | Sentimental Locket (276740) | 63.8 |  |  |  | 63.8 | 95.4 | 22.4 | 78.2 | 72.7 | top |  |
| 29 | Abyssal War Beads (20695) | 94.0 |  |  |  | 94.0 | 92.4 | 92.7 | 76.5 | 70.9 | top |  |
| 31 | Stormpike Soldier's Pendant (19097) | 91.7 |  |  |  | 91.7 | 89.9 | 90.2 | 74.2 | 68.6 | top |  |
| 67 | Lei of Lilies (1315) | 47.3 |  |  |  | 47.3 | 45.3 | 44.6 | 35.6 | 31.9 | unvalued: unmodelled use |  |

## shoulder (34 of 1108 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 358.1 |  |  | 35.9 | 394.0 | 410.5 | 384.7 | 299.2 | 240.6 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Spaulders of Lost Paths (278421) | 376.3 |  |  |  | 376.3 | 397.0 | 291.1 | 285.9 | 235.6 | top |  |
| 3 | Highlander's Leather Shoulders (20059) | 334.2 |  |  | 18.1 | 352.3 | 359.2 | 331.0 | 261.2 | 216.0 | top, current |  |
| 4 | Twin Fang Mantle (278660) | 328.2 |  |  |  | 328.2 | 347.6 | 290.0 | 256.1 | 213.4 | top |  |
| 5 | Grovekeeper Spaulders (273898) | 326.8 |  |  |  | 326.8 | 341.5 | 318.5 | 240.2 | 187.5 | top, guide |  |
| 6 | Theramore Pauldrons (271955) | 327.6 |  |  |  | 327.6 | 340.9 | 300.3 | 246.1 | 184.0 | top |  |
| 7 | Mantle of the Greatstag (278212) | 325.3 |  |  |  | 325.3 | 337.8 | 308.3 | 229.8 | 171.5 | top |  |
| 8 | Feralheart Pauldrons (226798) | 299.5 |  |  | 13.9 | 313.3 | 326.3 | 305.0 | 232.2 | 186.7 | top, guide |  |
| 9 | Highlander's Lizardhide Shoulders (20060) | 304.7 |  |  | 12.6 | 317.3 | 324.2 | 303.9 | 234.0 | 196.6 | top |  |
| 10 | Grovekeeper Mantle (280993) | 289.6 |  |  | 17.2 | 306.8 | 310.8 | 296.5 | 231.7 | 197.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Truestrike Shoulders (12927) | 237.7 |  |  |  | 237.7 | 287.5 | 172.5 | 212.3 | 187.3 | top, guide |  |
| 12 | Golden Mantle of the Dawn (19058) | 277.4 |  |  |  | 277.4 | 280.1 | 262.6 | 204.8 | 169.9 | top |  |
| 13 | Shadowcraft Spaulders (16708) | 255.2 |  |  | 13.7 | 268.9 | 277.8 | 231.0 | 198.3 | 152.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Death's Clutch (14503) | 246.9 |  |  |  | 246.9 | 269.4 | 209.4 | 195.3 | 162.0 | top |  |
| 15 | Grovekeeper Mantle (273890) | 265.2 |  |  |  | 265.2 | 269.0 | 256.2 | 196.4 | 165.2 | top |  |
| 16 | Feralheart Epaulets (226790) | 241.2 |  |  | 13.9 | 255.1 | 264.4 | 247.9 | 196.2 | 161.5 | top |  |
| 17 | Wyrmtongue Shoulders (13358) | 259.4 |  |  |  | 259.4 | 262.3 | 228.8 | 182.2 | 135.2 | top |  |
| 18 | Flamescarred Shoulders (18374) | 249.1 |  |  |  | 249.1 | 253.6 | 231.3 | 186.9 | 150.5 | top |  |
| 19 | Feralheart Spaulders (226778) | 201.3 |  |  | 13.9 | 215.2 | 248.6 | 169.6 | 179.7 | 156.2 | top |  |
| 20 | Spaulders of the Unseen (13116) | 238.2 |  |  |  | 238.2 | 241.6 | 209.8 | 166.6 | 122.4 | top |  |
| 21 | Dark Warder's Pauldrons (22241) | 235.8 |  |  |  | 235.8 | 240.5 | 216.6 | 172.5 | 135.4 | top |  |
| 22 | Stormshroud Shoulders (15058) | 231.5 |  |  | 4.8 | 236.3 | 236.6 | 225.7 | 173.1 | 147.6 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 23 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 224.7 |  |  |  | 224.7 | 228.2 | 206.1 | 156.3 | 122.8 | guide |  |
| 27 | Sunken Spaulders (278442) | 207.1 |  |  |  | 207.1 | 219.6 | 211.5 | 156.8 | 128.5 | top |  |
| 32 | Spritewing Mantle (278263) | 202.3 |  |  |  | 202.3 | 210.4 | 205.3 | 160.5 | 135.9 | top |  |
| 34 | Grovekeeper Shoulderpads (280999) | 187.2 |  |  | 16.6 | 203.9 | 205.9 | 201.9 | 149.9 | 125.4 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 37 | Defias Enforcer's Shoulderpads (276741) | 190.8 |  |  |  | 190.8 | 199.3 | 195.2 | 148.1 | 127.7 | unvalued: set not in the sim |  |
| 45 | Grovekeeper Pauldrons (280976) | 185.8 |  |  | 0.4 | 186.2 | 188.5 | 183.0 | 127.3 | 106.2 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 54 | Feralheart Mantle (226785) | 157.9 |  |  | 13.9 | 171.7 | 174.2 | 169.1 | 120.7 | 102.4 | set partner |  |
| 61 | Wildheart Spaulders (16718) | 137.4 |  |  | 14.8 | 152.2 | 155.0 | 150.7 | 107.2 | 90.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Dreadmist Mantle (16701) | 115.9 |  |  | 3.4 | 119.3 | 119.0 | 116.6 | 85.6 | 73.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Magister's Mantle (16689) | 77.8 |  |  | 3.4 | 81.2 | 82.5 | 81.0 | 56.9 | 48.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Devout Mantle (16695) | 67.4 |  |  | 3.4 | 70.8 | 72.4 | 71.0 | 48.9 | 40.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Twilight Cultist Mantle (20406) | 42.2 |  |  |  | 42.2 | 44.2 | 42.1 | 26.4 | 20.5 | unvalued: set not in the sim |  |

## back (28 of 1470 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Unerring (278412) | 212.9 |  |  |  | 212.9 | 245.1 | 162.2 | 190.6 | 166.5 | top |  |
| 2 | Omenfur Pelt (278962) | 226.0 |  |  |  | 226.0 | 239.9 | 178.1 | 177.7 | 140.6 | top | yes |
| 3 | Eskhandar's Pelt (18204) | 180.4 |  |  | 11.9 | 192.2 | 231.7 | 153.1 | 183.1 | 159.4 | top |  |
| 4 | Shifting Cloak (18511) | 214.5 |  |  |  | 214.5 | 202.8 | 176.1 | 147.7 | 117.3 | top, current |  |
| 5 | Stalwart Cloak (272415) | 161.1 |  |  |  | 161.1 | 192.3 | 114.4 | 140.9 | 125.2 | top, guide |  |
| 6 | Regent's Veil (278550) | 176.8 |  |  |  | 176.8 | 182.6 | 175.3 | 132.4 | 108.4 | top |  |
| 7 | Howler's Furs (272414) | 149.3 |  |  |  | 149.3 | 181.7 | 107.3 | 141.8 | 128.7 | top, guide |  |
| 8 | Shroud of Bygone Thrones (278514) | 177.5 |  |  |  | 177.5 | 178.7 | 165.0 | 135.8 | 112.0 | top |  |
| 9 | Drape of the Black Thorn (278215) | 164.6 |  |  |  | 164.6 | 174.0 | 170.3 | 137.6 | 118.2 | top |  |
| 10 | Astral Veil (278539) | 138.3 |  |  |  | 138.3 | 171.8 | 88.7 | 128.8 | 114.0 | top |  |
| 11 | Stoneskin Gargoyle Cape (13397) | 166.1 |  |  |  | 166.1 | 167.3 | 155.4 | 124.0 | 103.8 | top, guide |  |
| 12 | Redoubt Cloak (18495) | 152.3 |  |  |  | 152.3 | 163.0 | 151.3 | 109.6 | 79.3 | top, guide |  |
| 13 | Phantom Commander Cloak (278259) | 158.6 |  |  |  | 158.6 | 161.3 | 133.5 | 116.7 | 83.1 | top |  |
| 14 | Shadow Prowler's Cloak (22269) | 156.1 |  |  |  | 156.1 | 156.0 | 134.3 | 112.7 | 84.1 | top |  |
| 15 | Predator's Shroud (287044) | 155.6 |  |  |  | 155.6 | 155.2 | 142.5 | 116.0 | 94.8 | top |  |
| 16 | Cloak of the Honor Guard (20073) | 152.6 |  |  |  | 152.6 | 154.5 | 148.2 | 119.7 | 104.0 | top |  |
| 17 | Decayer's Drape (278270) | 120.4 |  |  |  | 120.4 | 150.4 | 75.5 | 118.6 | 100.4 | top |  |
| 18 | Fel Cape (279269) | 139.2 |  |  |  | 139.2 | 148.0 | 143.5 | 114.5 | 95.9 | top |  |
| 19 | The Emperor's New Cape (11930) | 147.5 |  |  |  | 147.5 | 145.9 | 133.5 | 106.8 | 86.2 | top |  |
| 20 | Chromatic Cloak (18509) | 130.5 |  |  |  | 130.5 | 140.5 | 131.9 | 114.2 | 93.4 | top |  |
| 21 | Cloak of the Tidemistress (276737) | 123.0 |  |  |  | 123.0 | 138.4 | 98.2 | 100.7 | 89.1 | top |  |
| 22 | Bloodmoon Cloak (12967) | 134.2 |  |  |  | 134.2 | 137.5 | 130.8 | 96.5 | 77.0 | top |  |
| 23 | Pale Moon Cloak (18734) | 125.7 |  |  |  | 125.7 | 135.4 | 112.1 | 104.1 | 93.5 | top |  |
| 24 | Cape of the Black Baron (13340) | 131.2 |  |  |  | 131.2 | 134.3 | 115.8 | 99.6 | 75.6 | top |  |
| 25 | Phantasmal Cloak (18689) | 128.2 |  |  |  | 128.2 | 131.2 | 129.6 | 98.4 | 89.6 | top |  |
| 30 | Horseman's Unyielding Shroud (284100) | 124.5 |  |  |  | 124.5 | 125.3 | 124.7 | 97.4 | 88.0 | top, unvalued: set not in the sim |  |
| 36 | Armswake Cloak (13203) | 120.7 |  |  |  | 120.7 | 120.3 | 118.8 | 91.5 | 81.5 | top |  |
| 53 | Cloak of Warding (18413) | 98.9 |  |  |  | 98.9 | 113.5 | 102.8 | 65.7 | 46.2 | guide |  |

## chest (39 of 1835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Bloodthirst (12757) | 468.7 |  |  |  | 468.7 | 504.7 | 389.7 | 370.6 | 300.8 | top |  |
| 2 | Grovekeeper Armor (280988) | 425.7 |  |  | 35.9 | 461.6 | 479.8 | 450.1 | 347.4 | 280.1 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 3 | Tunic of the Restless (278449) | 444.9 |  |  |  | 444.9 | 478.1 | 358.8 | 341.2 | 268.7 | top |  |
| 4 | Scarletfang Vest (278935) | 401.7 |  |  |  | 401.7 | 469.3 | 275.1 | 340.0 | 262.3 | top |  |
| 5 | Feralheart Armor (226804) | 436.1 |  |  | 13.9 | 450.0 | 465.3 | 436.3 | 332.5 | 272.5 | top, current |  |
| 6 | Vest of the Lightless Sky (278509) | 428.9 |  |  |  | 428.9 | 445.2 | 416.4 | 332.8 | 273.2 | top |  |
| 7 | Dawn Armor (252483) | 395.4 |  |  |  | 395.4 | 443.0 | 315.5 | 318.7 | 238.7 | top |  |
| 8 | Dreambound Husk (278429) | 417.4 |  |  |  | 417.4 | 443.0 | 424.6 | 314.0 | 253.0 | top |  |
| 9 | Grovekeeper Leathers (280994) | 393.2 |  |  | 17.2 | 410.4 | 416.5 | 387.7 | 306.6 | 252.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Shadowcraft Tunic (16721) | 357.5 |  |  | 13.7 | 371.1 | 399.3 | 301.0 | 286.0 | 225.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Feralheart Tunic (226795) | 359.2 |  |  | 13.9 | 373.1 | 389.1 | 364.4 | 291.2 | 239.0 | top |  |
| 12 | Songbird Blouse (13378) | 359.1 |  |  |  | 359.1 | 374.8 | 348.2 | 262.5 | 204.5 | top, guide |  |
| 13 | Timbermaw Tunic (252484) | 338.0 |  |  |  | 338.0 | 360.2 | 334.9 | 271.5 | 221.5 | top, guide |  |
| 14 | Grovekeeper Vest (281000) | 297.6 |  |  | 16.6 | 314.2 | 354.1 | 258.2 | 254.5 | 220.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 15 | Defias Enforcer's Chest (287020) | 312.4 |  |  |  | 312.4 | 318.0 | 287.0 | 228.7 | 180.2 | top, unvalued: set not in the sim |  |
| 16 | Hyena Hide Jerkin (18478) | 297.8 |  |  |  | 297.8 | 312.8 | 279.0 | 208.3 | 148.3 | top |  |
| 17 | Ghansurok Hide Tunic (275708) | 308.4 |  |  |  | 308.4 | 312.8 | 274.8 | 215.2 | 159.9 | top |  |
| 18 | Adventurer's Tunic of the Beast (10264, suffix 990594) | 303.2 |  |  |  | 303.2 | 306.3 | 285.5 | 218.3 | 178.1 | top |  |
| 18 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 291.9 |  |  |  | 291.9 | 305.7 | 292.2 | 211.3 | 169.4 | top |  |
| 18 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 306.0 |  |  |  | 306.0 | 308.1 | 277.6 | 214.4 | 165.9 | top |  |
| 19 | Supreme Breastplate of the Beast (15442, suffix 990594) | 303.2 |  |  |  | 303.2 | 306.3 | 285.5 | 218.3 | 178.1 | top |  |
| 19 | Supreme Breastplate of the Champion (15442, suffix 990595) | 291.9 |  |  |  | 291.9 | 305.7 | 292.2 | 211.3 | 169.4 | top |  |
| 19 | Supreme Breastplate of the Monkey (15442, suffix 638) | 306.0 |  |  |  | 306.0 | 308.1 | 277.6 | 214.4 | 165.9 | top |  |
| 20 | Mighty Tunic of the Champion (10151, suffix 990575) | 283.2 |  |  |  | 283.2 | 296.9 | 283.4 | 204.2 | 163.0 | top |  |
| 20 | Mighty Tunic of the Monkey (10151, suffix 638) | 304.5 |  |  |  | 304.5 | 306.6 | 276.2 | 213.5 | 165.2 | top |  |
| 21 | Mixologist's Tunic (12793) | 296.8 |  |  |  | 296.8 | 301.6 | 285.1 | 219.9 | 184.1 | top |  |
| 22 | Cadaverous Armor (14637) | 269.2 |  |  | 27.6 | 296.8 | 298.9 | 294.0 | 226.9 | 205.3 | top |  |
| 23 | Nightshade Tunic of the Champion (10220, suffix 990575) | 281.0 |  |  |  | 281.0 | 294.6 | 281.2 | 202.9 | 161.9 | top |  |
| 24 | Tombstone Breastplate (13944) | 268.0 |  |  |  | 268.0 | 294.1 | 285.5 | 221.8 | 184.4 | top |  |
| 29 | Nightbrace Tunic (12603) | 277.7 |  |  |  | 277.7 | 285.2 | 270.5 | 212.0 | 179.2 | top |  |
| 39 | Feralheart Embrace (226783) | 240.2 |  |  | 13.9 | 254.0 | 261.2 | 252.0 | 175.2 | 149.8 | set partner |  |
| 45 | Grovekeeper Chestguard (280974) | 246.2 |  |  | 0.4 | 246.6 | 249.7 | 242.7 | 168.6 | 140.6 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 47 | Stormshroud Armor (15056) | 228.4 |  |  | 4.8 | 233.2 | 247.5 | 234.4 | 181.5 | 149.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 50 | Feralheart Vest (226776) | 221.2 |  |  | 13.9 | 235.1 | 238.2 | 232.9 | 170.8 | 141.5 | set partner |  |
| 58 | Wildheart Vest (16706) | 191.5 |  |  | 14.8 | 206.3 | 209.9 | 203.6 | 143.3 | 120.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Dreadmist Robe (16700) | 160.8 |  |  | 3.4 | 164.2 | 163.1 | 160.3 | 119.8 | 101.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Devout Robe (16690) | 128.9 |  |  | 3.4 | 132.3 | 133.1 | 130.3 | 93.2 | 79.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Magister's Robes (16688) | 111.2 |  |  | 3.4 | 114.6 | 116.3 | 114.1 | 80.1 | 67.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Twilight Cultist Robe (20407) | 56.1 |  |  |  | 56.1 | 58.7 | 55.8 | 35.1 | 27.2 | unvalued: set not in the sim |  |

## wrist (34 of 952 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Bindings (278300) | 263.3 |  |  |  | 263.3 | 333.2 | 266.8 | 235.5 | 209.1 | top | yes |
| 2 | Forest Stalker's Bracers (19587) | 224.4 |  |  |  | 224.4 | 227.7 | 202.7 | 167.2 | 130.8 | top |  |
| 3 | Bands of the Abyss (278435) | 223.1 |  |  |  | 223.1 | 224.8 | 202.5 | 163.9 | 129.6 | top |  |
| 4 | Feralheart Wristguards (226796) | 199.8 |  |  | 13.9 | 213.7 | 219.7 | 207.0 | 161.5 | 132.4 | top, guide |  |
| 5 | Blackmist Armguards (12966) | 176.5 |  |  |  | 176.5 | 207.7 | 130.7 | 154.6 | 136.5 | top, current |  |
| 6 | Forest Stalker's Bracers (19589) | 196.5 |  |  |  | 196.5 | 199.3 | 176.8 | 146.0 | 113.7 | top |  |
| 7 | Magistrate's Cuffs (18726) | 172.7 |  |  |  | 172.7 | 184.3 | 171.6 | 122.3 | 89.2 | top |  |
| 8 | Feralheart Bands (226788) | 166.6 |  |  | 13.9 | 180.4 | 183.1 | 171.9 | 138.2 | 116.4 | top |  |
| 9 | Yeti Hide Bracers (19113) | 180.7 |  |  |  | 180.7 | 181.7 | 169.3 | 133.0 | 109.6 | top |  |
| 10 | Bracers of the Eclipse (18375) | 175.8 |  |  |  | 175.8 | 178.4 | 164.5 | 131.7 | 107.7 | top |  |
| 11 | Wristguards of Renown (22204) | 174.7 |  |  |  | 174.7 | 176.8 | 162.6 | 130.0 | 105.8 | top |  |
| 12 | Dreamsap Wristguards (278542) | 144.4 |  |  |  | 144.4 | 176.7 | 99.7 | 127.2 | 110.4 | top |  |
| 13 | Shadowcraft Bracers (16710) | 160.5 |  |  | 13.7 | 174.2 | 175.4 | 154.1 | 127.3 | 98.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Malefic Bracers (18700) | 172.4 |  |  |  | 172.4 | 175.2 | 161.6 | 122.7 | 95.9 | top, guide |  |
| 15 | Cinderhide Armsplints of the Bear (11764, suffix 1206) | 142.4 |  |  |  | 142.4 | 144.5 | 138.9 | 112.0 | 97.3 | top |  |
| 15 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 167.2 |  |  |  | 167.2 | 167.9 | 148.6 | 124.0 | 96.3 | top |  |
| 16 | Black Court Bindings (279047) | 135.9 |  |  |  | 135.9 | 166.6 | 90.5 | 124.8 | 110.5 | top |  |
| 17 | Deepfury Bracers (13120) | 155.0 |  |  |  | 155.0 | 157.4 | 137.0 | 112.2 | 84.3 | top |  |
| 18 | Adventurer's Bracers of the Beast (10256, suffix 990420) | 144.7 |  |  |  | 144.7 | 145.7 | 135.9 | 105.6 | 86.8 | top |  |
| 18 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 137.8 |  |  |  | 137.8 | 144.0 | 137.8 | 100.8 | 81.2 | top |  |
| 18 | Adventurer's Bracers of the Monkey (10256, suffix 611) | 147.3 |  |  |  | 147.3 | 147.8 | 132.5 | 104.3 | 80.7 | top |  |
| 19 | Mighty Armsplints of the Beast (10147, suffix 990420) | 144.0 |  |  |  | 144.0 | 144.9 | 135.2 | 105.1 | 86.5 | top |  |
| 19 | Mighty Armsplints of the Champion (10147, suffix 990421) | 137.1 |  |  |  | 137.1 | 143.3 | 137.1 | 100.4 | 80.8 | top |  |
| 20 | Supreme Bracers of the Beast (15436, suffix 990420) | 144.0 |  |  |  | 144.0 | 144.9 | 135.2 | 105.1 | 86.5 | top |  |
| 20 | Supreme Bracers of the Champion (15436, suffix 990421) | 137.1 |  |  |  | 137.1 | 143.3 | 137.1 | 100.4 | 80.8 | top |  |
| 21 | Arena Bracers (18710) | 143.2 |  |  |  | 143.2 | 142.7 | 132.1 | 101.7 | 82.3 | top |  |
| 22 | Nightshade Armguards of the Champion (10223, suffix 990240) | 131.6 |  |  |  | 131.6 | 138.0 | 131.9 | 96.3 | 77.3 | top |  |
| 24 | Tattered Explorer's Cuffs (287039) | 136.9 |  |  |  | 136.9 | 138.2 | 135.9 | 101.6 | 89.2 | top |  |
| 42 | Feralheart Wraps (226775) | 97.5 |  |  | 13.9 | 111.3 | 112.7 | 109.9 | 80.5 | 69.5 | set partner |  |
| 43 | Feralheart Bindings (226782) | 97.0 |  |  | 13.9 | 110.8 | 112.1 | 109.2 | 80.0 | 69.0 | set partner |  |
| 61 | Wildheart Bracers (16714) | 65.9 |  |  | 14.8 | 80.7 | 84.0 | 83.0 | 61.4 | 54.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Dreadmist Bracers (16703) | 74.4 |  |  | 3.4 | 77.8 | 77.2 | 75.9 | 56.7 | 49.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Devout Bracers (16697) | 59.8 |  |  | 3.4 | 63.2 | 63.1 | 61.8 | 45.5 | 39.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Magister's Bindings (16683) | 54.6 |  |  | 3.4 | 58.0 | 58.0 | 57.4 | 43.6 | 36.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (35 of 1164 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 337.3 |  |  | 35.9 | 373.2 | 455.2 | 379.9 | 332.4 | 296.4 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Grovekeeper Gauntlets (273897) | 306.8 |  |  |  | 306.8 | 380.5 | 313.0 | 269.3 | 237.1 | top, guide |  |
| 3 | Gloves of Bitter Service (278464) | 310.1 |  |  |  | 310.1 | 360.3 | 271.9 | 257.8 | 208.8 | top |  |
| 4 | Feralheart Grips (226802) | 317.6 |  |  | 13.9 | 331.4 | 334.1 | 309.5 | 240.0 | 193.6 | top, current |  |
| 5 | Theramore Gloves (271948) | 324.8 |  |  |  | 324.8 | 328.1 | 291.5 | 239.1 | 186.0 | top |  |
| 6 | Godhunter Grips (278390) | 289.4 |  |  |  | 289.4 | 292.9 | 273.2 | 216.9 | 179.5 | top |  |
| 7 | Theramore Gloves (271949) | 277.0 |  |  |  | 277.0 | 280.2 | 249.0 | 203.9 | 158.7 | top |  |
| 8 | Quickdraw Gloves (18377) | 261.9 |  |  |  | 261.9 | 271.0 | 247.3 | 186.1 | 140.5 | top |  |
| 9 | Vaelorian's Clutches (278264) | 268.8 |  |  |  | 268.8 | 270.1 | 240.0 | 195.4 | 151.1 | top |  |
| 10 | Grovekeeper Mitts (273889) | 256.7 |  |  |  | 256.7 | 259.9 | 240.4 | 189.9 | 154.5 | top |  |
| 11 | Timbermaw Brawlers (19049) | 244.8 |  |  |  | 244.8 | 250.2 | 231.8 | 187.1 | 154.7 | top |  |
| 12 | Slaghide Gauntlets of the Bear (13258, suffix 1219) | 203.9 |  |  |  | 203.9 | 209.3 | 204.9 | 150.1 | 133.2 | top |  |
| 12 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 238.9 |  |  |  | 238.9 | 242.6 | 217.9 | 167.1 | 131.1 | top, guide |  |
| 12 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 238.6 |  |  |  | 238.6 | 242.1 | 218.5 | 166.9 | 131.9 | top |  |
| 13 | Plaguebat Fur Gloves (18744) | 234.6 |  |  |  | 234.6 | 242.4 | 216.7 | 166.0 | 122.0 | top |  |
| 14 | Devilsaur Gauntlets (15063) | 176.5 |  |  | 46.0 | 222.5 | 236.5 | 232.4 | 191.5 | 170.0 | top |  |
| 15 | Panic Hands (260211) | 233.2 |  |  |  | 233.2 | 236.2 | 217.9 | 174.0 | 142.2 | top |  |
| 16 | Feralheart Fists (226793) | 217.7 |  |  | 13.9 | 231.5 | 235.4 | 218.5 | 175.1 | 144.8 | top |  |
| 17 | Shadowcraft Gloves (16712) | 217.3 |  |  | 13.7 | 231.0 | 234.2 | 214.0 | 172.7 | 140.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Cadaverous Gloves (14640) | 176.5 |  |  | 27.6 | 204.2 | 209.9 | 207.8 | 162.3 | 147.9 | top |  |
| 19 | Gordok's Gloves (18368) | 197.4 |  |  |  | 197.4 | 209.5 | 192.9 | 153.0 | 119.2 | top |  |
| 20 | Adventurer's Gloves of the Beast (10260, suffix 990353) | 207.2 |  |  |  | 207.2 | 208.9 | 194.3 | 150.9 | 123.4 | top |  |
| 21 | Supreme Gloves of the Beast (15438, suffix 990353) | 207.2 |  |  |  | 207.2 | 208.9 | 194.3 | 150.9 | 123.4 | top |  |
| 22 | Grimm's Packing Gloves (276395) | 178.7 |  |  |  | 178.7 | 206.9 | 129.5 | 155.5 | 137.3 | top |  |
| 23 | Grovekeeper Handguards (280965) | 194.0 |  |  | 0.4 | 194.4 | 206.1 | 200.1 | 150.0 | 123.9 | top, unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 24 | Hivethrasher's Claws (275613) | 205.1 |  |  |  | 205.1 | 204.9 | 191.5 | 144.7 | 117.7 | top |  |
| 26 | Stormshroud Gloves (21278) | 152.2 |  |  | 4.8 | 157.0 | 201.5 | 121.7 | 149.2 | 125.1 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 27 | Gargoyle Slashers (13957) | 187.3 |  |  |  | 187.3 | 200.4 | 195.6 | 151.7 | 128.7 | top |  |
| 34 | Grovekeeper Grips (281003) | 170.4 |  |  | 16.6 | 187.0 | 188.7 | 184.6 | 135.0 | 116.4 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 39 | Dreadmist Wraps (16705) | 145.8 |  |  | 3.4 | 149.2 | 178.9 | 102.5 | 134.3 | 118.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Feralheart Hands (226777) | 134.9 |  |  | 13.9 | 148.8 | 150.7 | 147.0 | 106.6 | 91.4 | set partner |  |
| 65 | Feralheart Gauntlets (226784) | 128.0 |  |  | 13.9 | 141.9 | 143.8 | 139.8 | 100.8 | 86.1 | set partner |  |
| 94 | Wildheart Gloves (16717) | 77.5 |  |  | 14.8 | 92.3 | 96.0 | 92.6 | 63.7 | 53.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Magister's Gloves (16684) | 77.7 |  |  | 3.4 | 81.1 | 81.5 | 79.9 | 57.8 | 49.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Devout Gloves (16692) | 77.1 |  |  | 3.4 | 80.5 | 80.9 | 79.0 | 57.1 | 48.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (31 of 965 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 390.8 |  |  |  | 390.8 | 411.9 | 373.0 | 284.8 | 208.6 | top | yes |
| 2 | Winterhide Cinch (278616) | 300.2 |  |  |  | 300.2 | 362.4 | 288.8 | 264.8 | 237.7 | top |  |
| 3 | Feralheart Waistguard (226797) | 281.5 |  |  | 13.9 | 295.4 | 309.2 | 286.0 | 222.0 | 173.2 | top, guide |  |
| 4 | Shifter's Belt (272396) | 284.6 |  |  |  | 284.6 | 288.5 | 256.9 | 212.5 | 166.8 | top, current |  |
| 5 | Wildkeeper's Cord (278204) | 235.8 |  |  |  | 235.8 | 281.7 | 166.0 | 206.2 | 180.0 | top |  |
| 6 | Feralheart Girdle (226789) | 235.2 |  |  | 13.9 | 249.0 | 273.4 | 207.0 | 205.7 | 174.4 | top, guide |  |
| 7 | Veilpiercer Girdle (280070) | 234.8 |  |  |  | 234.8 | 251.2 | 225.4 | 166.1 | 115.3 | top |  |
| 8 | Moonsplitter Cord (278308) | 228.6 |  |  |  | 228.6 | 242.6 | 209.2 | 181.0 | 127.0 | top |  |
| 9 | Might of the Timbermaw (19044) | 234.6 |  |  |  | 234.6 | 239.5 | 221.7 | 180.7 | 149.8 | top |  |
| 10 | Dinosaur Hide Belt (287040) | 235.5 |  |  |  | 235.5 | 238.0 | 217.0 | 165.6 | 133.0 | top, guide |  |
| 11 | Vosh'gajin's Strand (13962) | 222.0 |  |  |  | 222.0 | 232.8 | 215.7 | 163.0 | 125.7 | top |  |
| 12 | Nagmara's Whipping Belt (11866) | 213.9 |  |  |  | 213.9 | 231.0 | 216.4 | 156.6 | 116.5 | top |  |
| 13 | Serpentine Sash (13118) | 226.9 |  |  |  | 226.9 | 228.9 | 208.9 | 167.5 | 134.8 | top |  |
| 14 | Cadaverous Belt (14636) | 201.2 |  |  | 27.6 | 228.8 | 226.6 | 223.0 | 177.1 | 162.4 | top |  |
| 15 | Frostbite Girdle (14502) | 225.7 |  |  |  | 225.7 | 226.8 | 204.4 | 162.2 | 127.3 | top |  |
| 16 | Belt of the Trickster (22325) | 224.2 |  |  |  | 224.2 | 226.0 | 195.1 | 158.9 | 117.2 | top |  |
| 17 | Shadowcraft Belt (16713) | 208.6 |  |  | 13.7 | 222.3 | 225.0 | 205.3 | 167.2 | 135.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Girdle of Beastial Fury (11686) | 208.4 |  |  |  | 208.4 | 223.2 | 214.8 | 161.3 | 131.3 | top |  |
| 19 | Stormpike Leather Girdle (19093) | 218.8 |  |  |  | 218.8 | 220.9 | 206.0 | 162.5 | 134.3 | top |  |
| 20 | Highlander's Leather Girdle (20045) | 182.4 |  |  | 18.1 | 200.4 | 216.6 | 212.3 | 168.6 | 148.1 | top |  |
| 21 | Flamescarred Girdle (13526) | 198.3 |  |  |  | 198.3 | 208.0 | 189.5 | 149.6 | 113.2 | top |  |
| 22 | Cloudrunner Girdle (13252) | 195.7 |  |  |  | 195.7 | 204.3 | 183.9 | 143.4 | 115.1 | guide |  |
| 23 | Hivethrasher's Girdle (275614) | 202.6 |  |  |  | 202.6 | 201.8 | 188.6 | 143.7 | 117.4 | top, guide |  |
| 27 | Webwoven Sash (278659) | 164.8 |  |  |  | 164.8 | 194.2 | 117.1 | 145.2 | 128.0 | top |  |
| 33 | Feralheart Sash (226772) | 151.4 |  |  | 13.9 | 165.2 | 177.3 | 172.2 | 133.5 | 111.8 | set partner |  |
| 36 | Highlander's Lizardhide Girdle (20046) | 144.5 |  |  | 12.6 | 157.1 | 171.1 | 165.3 | 125.5 | 105.0 | set partner |  |
| 53 | Feralheart Cord (226780) | 133.0 |  |  | 13.9 | 146.9 | 148.2 | 144.4 | 105.2 | 90.3 | set partner |  |
| 70 | Wildheart Belt (16716) | 112.0 |  |  | 14.8 | 126.8 | 128.4 | 125.3 | 91.1 | 78.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Belt (16702) | 83.3 |  |  | 3.4 | 86.7 | 86.4 | 85.2 | 63.6 | 54.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Magister's Belt (16685) | 64.4 |  |  | 3.4 | 67.8 | 68.4 | 67.8 | 49.5 | 41.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Devout Belt (16696) | 54.2 |  |  | 3.4 | 57.6 | 58.6 | 57.8 | 40.6 | 34.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (32 of 1315 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greatbear Legguards (278958) | 498.9 |  |  |  | 498.9 | 585.2 | 488.2 | 414.6 | 347.1 | top | yes |
| 2 | Leggings of Forgotten Duty (278248) | 426.6 |  |  |  | 426.6 | 482.0 | 424.1 | 325.8 | 257.7 | top |  |
| 3 | Grovekeeper Leggings (280989) | 426.9 |  |  | 35.9 | 462.8 | 481.3 | 447.1 | 352.2 | 281.9 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Sentinel's Leather Pants (22749) | 433.4 |  |  |  | 433.4 | 446.1 | 401.4 | 322.1 | 250.4 | top |  |
| 5 | Feralheart Legguards (226799) | 412.0 |  |  | 13.9 | 425.9 | 443.4 | 415.3 | 317.8 | 252.5 | top, current |  |
| 6 | Grovekeeper Leggings (273896) | 394.9 |  |  |  | 394.9 | 411.5 | 380.1 | 292.7 | 228.5 | top, guide |  |
| 7 | Dusksong Dungarees (278294) | 378.7 |  |  |  | 378.7 | 391.3 | 350.4 | 282.4 | 216.1 | top |  |
| 8 | Plaguehound Leggings (18736) | 350.5 |  |  |  | 350.5 | 384.7 | 268.0 | 274.2 | 211.1 | top |  |
| 9 | Grovekeeper Kilt (280995) | 357.9 |  |  | 17.2 | 375.2 | 380.4 | 358.8 | 283.2 | 237.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Warstrife Leggings (11821) | 369.3 |  |  |  | 369.3 | 371.4 | 344.4 | 259.9 | 207.3 | top, guide |  |
| 11 | Sentinel's Lizardhide Pants (22750) | 357.2 |  |  |  | 357.2 | 365.0 | 348.3 | 265.4 | 226.2 | top |  |
| 12 | Leggings of the White Summit (278319) | 337.1 |  |  |  | 337.1 | 351.4 | 345.0 | 266.1 | 230.8 | top |  |
| 13 | Blademaster Leggings (12963) | 324.3 |  |  |  | 324.3 | 348.1 | 260.7 | 259.2 | 229.3 | top |  |
| 14 | Grovekeeper Kilt (273888) | 335.0 |  |  |  | 335.0 | 339.7 | 319.4 | 248.5 | 206.0 | top |  |
| 15 | Leggings of Freedom and Sorrow (270115) | 321.8 |  |  |  | 321.8 | 337.0 | 300.9 | 227.7 | 163.3 | top |  |
| 16 | Warbear Woolies (15065) | 322.6 |  |  |  | 322.6 | 329.7 | 306.1 | 246.7 | 204.4 | top, guide |  |
| 17 | Shadowcraft Pants (16709) | 301.4 |  |  | 13.7 | 315.1 | 317.8 | 280.9 | 225.7 | 172.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Defias Enforcer's Legguards (276746) | 275.6 |  |  |  | 275.6 | 311.1 | 201.5 | 227.5 | 176.1 | top, unvalued: set not in the sim |  |
| 19 | Cadaverous Leggings (14638) | 281.9 |  |  | 27.6 | 309.6 | 308.8 | 303.6 | 236.4 | 214.1 | top |  |
| 20 | Feralheart Trousers (226791) | 289.0 |  |  | 13.9 | 302.9 | 307.7 | 291.6 | 226.6 | 191.0 | top |  |
| 21 | Devilsaur Leggings (15062) | 244.0 |  |  | 46.0 | 290.0 | 306.2 | 301.5 | 243.2 | 216.1 | top |  |
| 22 | Cured Staghide Leggings (276339) | 288.4 |  |  |  | 288.4 | 306.0 | 271.7 | 203.3 | 141.4 | top |  |
| 23 | Unbridled Leggings (18298) | 277.7 |  |  |  | 277.7 | 296.2 | 279.9 | 201.8 | 155.0 | top |  |
| 35 | Grovekeeper Trousers (281001) | 230.6 |  |  | 16.6 | 247.2 | 249.7 | 243.7 | 175.7 | 150.2 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 48 | Grovekeeper Legguards (280971) | 228.7 |  |  | 0.4 | 229.1 | 231.4 | 225.3 | 157.6 | 132.1 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 51 | Stormshroud Pants (15057) | 210.2 |  |  | 4.8 | 215.0 | 228.4 | 216.3 | 170.1 | 140.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 54 | Wildheart Kilt (16719) | 208.4 |  |  | 14.8 | 223.2 | 227.7 | 223.9 | 166.1 | 145.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Feralheart Pants (226787) | 190.2 |  |  | 13.9 | 204.1 | 206.9 | 200.9 | 143.1 | 121.1 | set partner |  |
| 75 | Feralheart Kilt (226779) | 183.6 |  |  | 13.9 | 197.4 | 200.9 | 195.3 | 138.7 | 117.5 | set partner |  |
| 81 | Magister's Leggings (16687) | 155.5 |  |  | 3.4 | 158.9 | 186.8 | 117.4 | 137.3 | 120.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Dreadmist Leggings (16699) | 129.3 |  |  | 3.4 | 132.7 | 132.6 | 129.7 | 94.6 | 81.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Devout Skirt (16694) | 114.3 |  |  | 3.4 | 117.7 | 118.2 | 115.5 | 83.2 | 70.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (32 of 1105 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 326.9 |  |  | 35.9 | 362.8 | 404.3 | 331.1 | 299.0 | 250.4 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Summitrider Footpads (278274) | 286.8 |  |  |  | 286.8 | 341.9 | 202.8 | 250.0 | 218.1 | top |  |
| 3 | Boots of Hidden Tracks (278503) | 335.5 |  |  |  | 335.5 | 335.8 | 304.1 | 237.7 | 186.6 | top |  |
| 4 | Stillwater Striders (278930) | 322.7 |  |  |  | 322.7 | 334.8 | 298.0 | 243.7 | 185.2 | top |  |
| 5 | Grovekeeper Treads (273899) | 296.8 |  |  |  | 296.8 | 333.4 | 269.3 | 238.2 | 194.6 | top, guide |  |
| 6 | Drudge Boots (21532) | 327.3 |  |  |  | 327.3 | 331.3 | 306.5 | 239.6 | 194.2 | top, current |  |
| 7 | Grovekeeper Sandals (280996) | 306.8 |  |  | 17.2 | 324.0 | 327.8 | 300.1 | 242.6 | 196.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Feralheart Treads (226803) | 302.5 |  |  | 13.9 | 316.4 | 322.7 | 305.7 | 236.8 | 196.5 | top, guide |  |
| 9 | Foreststalker Treads (278480) | 311.4 |  |  |  | 311.4 | 322.6 | 292.8 | 235.5 | 183.3 | top |  |
| 10 | Ash Covered Boots (18716) | 289.8 |  |  |  | 289.8 | 284.7 | 255.9 | 197.7 | 154.8 | top, guide |  |
| 11 | Grovekeeper Sandals (273891) | 278.1 |  |  |  | 278.1 | 281.8 | 256.7 | 204.0 | 162.5 | top |  |
| 12 | Boots of Ferocity (22472) | 265.1 |  |  |  | 265.1 | 278.9 | 256.9 | 195.0 | 149.3 | top, guide |  |
| 13 | Highlander's Leather Boots (20052) | 254.1 |  |  | 18.1 | 272.2 | 276.0 | 256.0 | 200.9 | 166.8 | top |  |
| 14 | Grovekeeper Stompers (281002) | 224.1 |  |  | 16.6 | 240.7 | 273.1 | 194.1 | 199.4 | 174.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 15 | Shadowcraft Boots (16711) | 246.0 |  |  | 13.7 | 259.7 | 271.3 | 218.7 | 195.1 | 151.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Dawn Treaders (19052) | 261.9 |  |  |  | 261.9 | 263.8 | 242.8 | 191.8 | 155.4 | top |  |
| 17 | Feralheart Walkers (226794) | 240.8 |  |  | 13.9 | 254.7 | 258.5 | 242.1 | 190.8 | 158.8 | top |  |
| 18 | Dunestalker's Boots (20715) | 254.3 |  |  |  | 254.3 | 258.1 | 231.2 | 185.1 | 144.5 | top |  |
| 19 | Highlander's Lizardhide Boots (20053) | 234.4 |  |  | 12.6 | 247.0 | 250.8 | 236.1 | 180.9 | 152.0 | top |  |
| 20 | Mongoose Boots (18506) | 245.9 |  |  |  | 245.9 | 248.6 | 215.6 | 173.1 | 127.8 | top |  |
| 21 | Cadaverous Walkers (14641) | 215.8 |  |  | 27.6 | 243.4 | 246.2 | 241.5 | 185.1 | 165.4 | top, guide |  |
| 24 | Coal Miner Boots (18043) | 230.4 |  |  |  | 230.4 | 241.0 | 228.3 | 171.1 | 136.8 | top |  |
| 25 | Ravasaur Hide Footpads (279905) | 225.8 |  |  |  | 225.8 | 240.7 | 228.3 | 163.9 | 126.3 | top |  |
| 48 | Defias Enforcer's Prowlers (287021) | 184.3 |  |  |  | 184.3 | 186.7 | 183.6 | 137.0 | 120.3 | unvalued: set not in the sim |  |
| 52 | Grovekeeper Boots (280967) | 177.9 |  |  | 0.4 | 178.3 | 180.2 | 175.8 | 122.7 | 102.8 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 60 | Feralheart Galoshes (226774) | 149.5 |  |  | 13.9 | 163.4 | 166.1 | 161.8 | 116.0 | 98.9 | set partner |  |
| 64 | Feralheart Sandals (226781) | 146.4 |  |  | 13.9 | 160.3 | 162.7 | 158.0 | 112.9 | 95.9 | set partner |  |
| 71 | Wildheart Boots (16715) | 132.2 |  |  | 14.8 | 147.0 | 149.1 | 144.7 | 104.1 | 88.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Sandals (16704) | 124.8 |  |  | 3.4 | 128.2 | 127.0 | 124.2 | 92.6 | 80.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Devout Sandals (16691) | 86.0 |  |  | 3.4 | 89.5 | 89.8 | 87.6 | 63.2 | 54.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Magister's Boots (16682) | 77.7 |  |  | 3.4 | 81.1 | 82.0 | 80.3 | 57.3 | 48.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Stormcloth Boots (10039) | 81.7 |  |  |  | 81.7 | 81.4 | 79.1 | 57.7 | 49.4 | unvalued: set not in the sim |  |

## finger (35 of 992 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Vigilance (275984) | 197.3 |  |  |  | 197.3 | 272.8 | 199.5 | 192.4 | 169.8 | top, guide | yes |
| 2 | Watcher's Signet of Vigilance (275980) | 187.8 |  |  |  | 187.8 | 263.8 | 190.6 | 185.3 | 163.3 | top |  |
| 3 | Tracker's Signet of Vigilance (275975) | 171.4 |  |  |  | 171.4 | 246.0 | 174.3 | 173.1 | 154.7 | top |  |
| 4 | Band of the Better Half (284716) | 161.4 |  |  |  | 161.4 | 240.5 | 168.5 | 186.9 | 191.4 | top, unvalued: set not in the sim |  |
| 5 | Gloomrunner's Ring (278426) | 196.1 |  |  |  | 196.1 | 239.3 | 111.6 | 185.7 | 155.9 | top | yes |
| 6 | Initiate's Signet of Vigilance (275971) | 145.5 |  |  |  | 145.5 | 219.2 | 149.0 | 153.7 | 139.7 | top |  |
| 7 | Nordrassil's Ward (279518) | 176.4 |  |  |  | 176.4 | 189.9 | 178.4 | 134.9 | 104.9 | top |  |
| 8 | Cutthroat's Signet (272408) | 154.4 |  |  |  | 154.4 | 183.4 | 91.9 | 141.4 | 114.9 | top, current |  |
| 9 | Warden's Signet of Ferocity (275981) | 151.1 |  |  |  | 151.1 | 181.1 | 108.5 | 149.2 | 138.5 | top |  |
| 10 | Don Julio's Band (19325) | 136.2 |  |  |  | 136.2 | 175.9 | 100.6 | 146.5 | 129.8 | top, guide |  |
| 11 | Watcher's Signet of Ferocity (275976) | 141.8 |  |  |  | 141.8 | 171.8 | 98.9 | 141.0 | 130.7 | top |  |
| 12 | Ring of Violet Diamonds (278921) | 101.0 |  |  |  | 101.0 | 169.2 | 110.1 | 131.9 | 138.8 | top |  |
| 13 | Ring of Root and Star (278506) | 162.2 |  |  |  | 162.2 | 167.9 | 155.0 | 128.3 | 102.2 | top |  |
| 14 | Band of the Bound Wyrm (278395) | 128.9 |  |  |  | 128.9 | 162.6 | 73.0 | 128.6 | 116.4 | top |  |
| 15 | Tracker's Signet of Ferocity (275972) | 125.5 |  |  |  | 125.5 | 155.4 | 82.3 | 127.0 | 117.5 | top |  |
| 16 | Initiate's Signet of Ferocity (275968) | 116.2 |  |  |  | 116.2 | 146.0 | 72.7 | 118.9 | 109.7 | top |  |
| 17 | Ring of Awareness (272409) | 130.1 |  |  |  | 130.1 | 144.9 | 133.9 | 101.7 | 72.2 | top, guide |  |
| 18 | Myrmidon's Signet (2246) | 144.0 |  |  |  | 144.0 | 142.4 | 134.5 | 115.2 | 99.8 | top, current |  |
| 19 | Band of the Steadfast Hero (22331) | 123.2 |  |  |  | 123.2 | 134.0 | 125.3 | 96.2 | 71.7 | top, guide |  |
| 20 | Venomvessel Ring (280015) | 102.6 |  |  |  | 102.6 | 133.9 | 51.7 | 105.6 | 95.5 | top |  |
| 21 | Basaltus' Seal (278269) | 126.9 |  |  |  | 126.9 | 133.6 | 124.7 | 94.8 | 70.9 | top |  |
| 22 | Ezra's Seal of Authenticity (276396) | 128.7 |  |  |  | 128.7 | 126.9 | 121.7 | 97.9 | 84.5 | top |  |
| 23 | Blackstone Ring (17713) | 97.2 |  |  |  | 97.2 | 127.8 | 54.8 | 104.6 | 96.9 | top |  |
| 25 | Drakeclaw Band of Eluding (10795, suffix 1769) | 123.9 |  |  |  | 123.9 | 119.0 | 100.4 | 83.7 | 61.3 | top |  |
| 25 | Drakeclaw Band of the Monkey (10795, suffix 610) | 120.4 |  |  |  | 120.4 | 125.4 | 108.8 | 89.8 | 63.0 | top |  |
| 26 | Protector's Band (19514) | 124.0 |  |  |  | 124.0 | 124.4 | 112.4 | 100.6 | 83.3 | top |  |
| 27 | Ring of Last Light (278311) | 112.6 |  |  |  | 112.6 | 123.2 | 123.4 | 108.6 | 97.3 | top |  |
| 29 | Nighthunt Signet (278547) | 117.5 |  |  |  | 117.5 | 117.1 | 108.2 | 96.4 | 79.7 | top |  |
| 30 | Band of Flesh (13373) | 113.9 |  |  |  | 113.9 | 112.7 | 108.4 | 88.6 | 78.6 | top, guide |  |
| 31 | Naglering (11669) | 93.4 | 10.4 |  |  | 103.9 | 112.0 | 104.0 | 78.7 | 60.4 | guide |  |
| 36 | Ring of Demonic Potency (18315) | 95.8 |  |  |  | 95.8 | 105.9 | 96.3 | 71.2 | 47.4 | guide |  |
| 40 | Ouroboros Ring (260216) | 98.6 |  |  |  | 98.6 | 99.6 | 98.3 | 76.4 | 71.1 | guide |  |
| 75 | Signet of the Soulless Rider (284102) | 58.7 |  |  |  | 58.7 | 76.1 | 41.2 | 65.8 | 63.1 | unvalued: set not in the sim |  |
| 79 | Ring of Protection (15855) | 71.2 |  |  |  | 71.2 | 73.3 | 70.3 | 50.2 | 46.2 | guide |  |
| 155 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (69 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 325.6 |  |  | 325.6 | 325.6 | 325.6 | 325.6 | 325.6 | top, current | yes |
| 2 | Adaptive Combat Assistant (272437) | 62.3 | 92.5 |  |  | 154.8 | 226.6 | 158.6 | 188.9 | 196.5 | top, current | yes |
| 3 | Everlook Pathcarver (274759) | 0.0 | 197.8 |  |  | 197.8 | 198.2 | 199.1 | 197.8 | 197.8 | top |  |
| 4 | Everlook Delivery Bot (274760) | 0.0 | 182.2 |  |  | 182.2 | 182.2 | 182.2 | 182.2 | 182.2 | top |  |
| 5 | Flamebreak Talisman (280071) | 30.1 | 126.9 |  |  | 157.0 | 157.1 | 150.6 | 158.1 | 151.6 | top |  |
| 6 | Blackhand's Breadth (13965) | 26.9 | 109.7 |  |  | 136.5 | 146.8 | 145.2 | 144.1 | 136.6 | top |  |
| 7 | Smokey's Lighter (13171) | 0.0 | 136.0 |  |  | 136.0 | 136.0 | 136.0 | 136.0 | 136.0 | top |  |
| 8 | Seed of Eternity (278208) | 116.6 |  |  |  | 116.6 | 131.9 | 118.4 | 86.4 | 54.0 | top |  |
| 9 | Darkmoon Card: Heroism (19287) | 0.0 | 122.0 |  |  | 122.0 | 122.0 | 122.0 | 122.0 | 122.0 | top |  |
| 10 | Onyxia Blood Talisman (18406) | 99.7 |  |  |  | 99.7 | 113.6 | 93.8 | 86.4 | 54.0 | top |  |
| 11 | Defender's Grip Stabilizer (272440) | 89.9 |  |  |  | 89.9 | 112.4 | 95.7 | 65.8 | 28.5 | top, guide |  |
| 12 | Stormpike Insignia Rank 6 (17904) | 112.0 |  |  |  | 112.0 | 88.1 | 80.4 | 67.0 | 65.7 | top, unvalued: unmodelled use |  |
| 13 | Prism of Duality (278304) | 55.1 |  |  |  | 55.1 | 91.7 | 2.8 | 72.3 | 65.8 | top |  |
| 14 | Heart of Wyrmthalak (22321) | 23.0 | 62.1 |  |  | 85.1 | 85.2 | 80.2 | 86.0 | 81.0 | top, guide |  |
| 15 | Eye of the Beast (13968) | 26.9 | 42.9 |  |  | 69.8 | 80.1 | 78.5 | 77.4 | 69.8 | top |  |
| 16 | Darkmoon Card: Maelstrom (19289) | 0.0 | 79.7 |  |  | 79.7 | 79.7 | 79.7 | 79.7 | 79.7 | top, guide |  |
| 17 | Smolderweb's Eye (13213) | 46.0 |  |  |  | 46.0 | 76.5 | 2.6 | 60.3 | 54.8 | top |  |
| 18 | Cleansed Vilebranch Medallion (270275) | 48.1 |  |  |  | 48.1 | 70.4 | 19.5 | 58.2 | 54.4 | top, guide |  |
| 19 | The Lion Horn of Stormwind (14557) | 55.3 |  |  |  | 55.3 | 69.2 | 58.9 | 40.5 | 17.5 | top, guide |  |
| 20 | Golden Banana (270226) | 0.0 | 57.7 |  |  | 57.7 | 57.7 | 57.7 | 57.7 | 57.7 | top |  |
| 21 | Talisman of Arathor (20071) | 56.9 |  |  |  | 56.9 | 54.5 | 53.7 | 42.9 | 38.5 | top, unvalued: unmodelled use |  |
| 22 | Smotts' Compass (4130) | 56.0 |  |  |  | 56.0 | 44.0 | 40.2 | 33.5 | 32.9 | top |  |
| 23 | Mark of Tyranny (13966) | 56.0 |  |  |  | 56.0 | 44.0 | 40.2 | 33.5 | 32.9 | top, guide |  |
| 24 | Stormpike Insignia Rank 3 (17901) | 56.0 |  |  |  | 56.0 | 44.0 | 40.2 | 33.5 | 32.9 | unvalued: unmodelled use |  |
| 25 | Stormpike Insignia Rank 4 (17902) | 56.0 |  |  |  | 56.0 | 44.0 | 40.2 | 33.5 | 32.9 | unvalued: unmodelled use |  |
| 26 | Stormpike Insignia Rank 5 (17903) | 56.0 |  |  |  | 56.0 | 44.0 | 40.2 | 33.5 | 32.9 | unvalued: unmodelled use |  |
| 27 | Arena Grand Master (19024) | 56.0 |  |  |  | 56.0 | 44.0 | 40.2 | 33.5 | 32.9 | top, unvalued: unmodelled use |  |
| 28 | Shen'dralar Relic (277559) | 55.1 |  |  |  | 55.1 | 53.5 | 50.5 | 45.1 | 39.1 | top |  |
| 29 | Volunteer's Lucky Seal (271906) | 54.5 |  |  |  | 54.5 | 52.6 | 50.6 | 43.1 | 37.9 | top |  |
| 32 | Force of Will (11810) | 27.7 | 13.9 |  |  | 41.6 | 48.5 | 43.4 | 34.2 | 22.7 | guide |  |
| 33 | Talisman of Arathor (21117) | 47.4 |  |  |  | 47.4 | 45.4 | 44.8 | 35.8 | 32.1 | unvalued: unmodelled use |  |
| 35 | Bolt's Charged Eyeball (280032) | 0.0 | 45.9 |  |  | 45.9 | 45.9 | 45.9 | 45.9 | 45.9 | top, guide |  |
| 38 | Linken's Boomerang (11905) | 0.0 | 41.0 |  |  | 41.0 | 41.0 | 41.0 | 41.0 | 41.0 | top |  |
| 41 | Cannonball Runner (13382) | 23.0 |  |  |  | 23.0 | 38.2 | 1.2 | 30.1 | 27.4 | guide: unmodelled use |  |
| 43 | Hyper-Radiant Flame Reflector (18638) | 31.9 |  |  |  | 31.9 | 32.0 | 25.2 | 33.1 | 26.3 | unvalued: unmodelled use |  |
| 46 | Vigilance Charm (18370) | 25.6 |  |  |  | 25.6 | 27.1 | 28.7 | 25.6 | 25.5 | guide |  |
| 49 | Mark of the Chosen (17774) | 0.0 | 25.8 |  |  | 25.8 | 25.8 | 25.8 | 25.8 | 25.8 | guide |  |
| 50 | Hand of Justice (11815) | 13.7 | 10.4 |  |  | 24.0 | 24.9 | 25.7 | 24.0 | 24.0 | guide |  |
| 55 | Smoking Heart of the Mountain (11811) | 12.4 |  |  |  | 12.4 | 12.6 | 10.2 | 12.9 | 10.2 | guide |  |
| 61 | Infernal Lasso (219345) | 1.5 |  |  |  | 1.5 | 1.6 | 1.7 | 1.5 | 1.4 | unvalued: unmodelled use |  |
| 67 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.2 | 0.8 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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
| 113 | Ankh of Life (1713) | -0.1 |  |  |  | -0.1 | -0.1 | -0.1 | -0.1 | -0.1 | unvalued: unmodelled use |  |

## mainhand (65 of 879 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 66.1 | 558.7 |  |  | 624.8 | 627.3 | 623.8 | 618.3 | 611.8 | top, top two-hand, guide |  |
| 2 | Ancient Verdict (278991) | 241.8 |  |  |  | 241.8 | 251.3 | 244.1 | 193.8 | 162.6 | top, top two-hand | yes |
| 3 | Impervious Giant (11921) | 177.3 |  |  |  | 177.3 | 220.3 | 142.3 | 180.0 | 156.4 | top, top two-hand, guide |  |
| 4 | Unyielding Maul (18531) | 192.9 |  |  |  | 192.9 | 215.0 | 196.2 | 138.1 | 100.0 | top, top two-hand, guide |  |
| 5 | Ironbark Staff (20069) | 178.9 |  |  |  | 178.9 | 200.7 | 196.7 | 164.8 | 142.3 | top, top two-hand |  |
| 6 | The Unstoppable Force (19323) | 180.3 |  |  |  | 180.3 | 200.3 | 198.9 | 175.8 | 154.3 | top, top two-hand, current: unmodelled chance on hit |  |
| 7 | Lord Valthalak's Staff of Command (22335) | 160.0 |  |  |  | 160.0 | 187.6 | 114.5 | 149.9 | 136.6 | top, top two-hand |  |
| 8 | Abysswalker Greathammer (280206) | 180.3 |  |  |  | 180.3 | 179.5 | 182.0 | 152.3 | 143.4 | top, top two-hand |  |
| 9 | Hammer of Thundering Hooves (280018) | 168.8 |  |  |  | 168.8 | 179.4 | 180.5 | 156.6 | 142.7 | top, top two-hand |  |
| 10 | Fierce Mauler of the Beast (15266, suffix 990574) | 173.3 |  |  |  | 173.3 | 170.8 | 157.6 | 135.8 | 114.2 | top |  |
| 10 | Fierce Mauler of the Champion (15266, suffix 990575) | 164.5 |  |  |  | 164.5 | 172.5 | 165.2 | 130.0 | 105.4 | top, top two-hand |  |
| 10 | Fierce Mauler of the Monkey (15266, suffix 635) | 176.0 |  |  |  | 176.0 | 172.7 | 149.7 | 131.9 | 102.0 | top, top two-hand |  |
| 11 | Brutehammer of the Beast (15267, suffix 990574) | 173.3 |  |  |  | 173.3 | 170.8 | 157.6 | 135.8 | 114.2 | top, top two-hand |  |
| 11 | Brutehammer of the Champion (15267, suffix 990575) | 164.5 |  |  |  | 164.5 | 172.5 | 165.2 | 130.0 | 105.4 | top, top two-hand |  |
| 11 | Brutehammer of the Monkey (15267, suffix 635) | 176.0 |  |  |  | 176.0 | 172.7 | 149.7 | 131.9 | 102.0 | top, top two-hand |  |
| 12 | Greenhammer (279261) | 143.2 |  |  |  | 143.2 | 171.3 | 86.7 | 133.2 | 113.0 | top one-hand, top, guide |  |
| 13 | Painbringer of the Champion (15265, suffix 990546) | 145.5 |  |  |  | 145.5 | 152.1 | 146.0 | 115.2 | 94.2 | top |  |
| 13 | Painbringer of the Monkey (15265, suffix 632) | 166.3 |  |  |  | 166.3 | 163.1 | 141.4 | 124.6 | 96.3 | top |  |
| 14 | Magus Long Staff of the Beast (15276, suffix 990545) | 156.2 |  |  |  | 156.2 | 154.0 | 141.9 | 122.4 | 102.7 | top |  |
| 14 | Magus Long Staff of the Monkey (15276, suffix 632) | 166.3 |  |  |  | 166.3 | 163.1 | 141.4 | 124.6 | 96.3 | top |  |
| 15 | Solstice Staff of the Beast (15278, suffix 990542) | 166.0 |  |  |  | 166.0 | 163.6 | 150.2 | 129.7 | 108.4 | top |  |
| 15 | Solstice Staff of the Monkey (15278, suffix 632) | 166.3 |  |  |  | 166.3 | 163.1 | 141.4 | 124.6 | 96.3 | top |  |
| 16 | Headmaster's Charge (13937) | 158.6 | 4.5 |  |  | 163.2 | 158.8 | 158.2 | 128.1 | 116.8 | top, top two-hand |  |
| 17 | Backbreaker of the Champion (15264, suffix 990516) | 140.8 |  |  |  | 140.8 | 147.6 | 141.6 | 111.7 | 91.0 | top |  |
| 17 | Backbreaker of the Monkey (15264, suffix 629) | 156.5 |  |  |  | 156.5 | 153.5 | 133.0 | 117.3 | 90.6 | top |  |
| 18 | Enchanted Battlehammer (12776) | 91.9 |  |  |  | 91.9 | 152.8 | 4.6 | 120.6 | 109.7 | top |  |
| 19 | Hand of the Zealous (276397) | 144.6 |  |  |  | 144.6 | 151.8 | 150.8 | 126.6 | 110.8 | top |  |
| 20 | Diviner Long Staff of the Monkey (15274, suffix 626) | 146.7 |  |  |  | 146.7 | 143.9 | 124.7 | 109.9 | 85.0 | top |  |
| 21 | Thaumaturgist Staff of the Monkey (15275, suffix 626) | 146.7 |  |  |  | 146.7 | 143.9 | 124.7 | 109.9 | 85.0 | top |  |
| 22 | Wild Malleus (260215) | 145.5 |  |  |  | 145.5 | 145.2 | 133.1 | 117.3 | 98.6 | top |  |
| 23 | Dream's Divide (279513) | 115.3 |  |  |  | 115.3 | 145.2 | 72.2 | 116.7 | 107.0 | top one-hand, top |  |
| 24 | Pylon Poker (287046) | 109.7 |  |  |  | 109.7 | 144.0 | 73.8 | 124.0 | 118.5 | top, top two-hand |  |
| 26 | Fist of Omokk (13167) | 131.0 |  |  |  | 131.0 | 133.2 | 136.9 | 117.0 | 112.6 | top |  |
| 27 | Slavedriver's Cane (13372) | 131.0 |  |  |  | 131.0 | 133.2 | 136.9 | 117.0 | 112.6 | top |  |
| 28 | Mastersmith's Hammer (18048) | 105.9 |  |  |  | 105.9 | 135.6 | 61.9 | 108.5 | 99.2 | top one-hand |  |
| 29 | Alcaz Willcrusher (276732) | 133.9 |  |  |  | 133.9 | 135.4 | 133.1 | 119.1 | 110.9 | top |  |
| 30 | Twig of the World Tree (13047) | 135.2 |  |  |  | 135.2 | 133.2 | 134.0 | 110.8 | 103.0 | top |  |
| 36 | Stormwraith's Talon (278220) | 114.8 |  |  |  | 114.8 | 117.0 | 108.0 | 93.4 | 76.3 | top one-hand |  |
| 40 | Secare'alas, Edge of Shattering Skies (278461) | 83.9 |  |  |  | 83.9 | 112.7 | 38.1 | 88.9 | 80.5 | top one-hand |  |
| 41 | Shadowblade (2163) | 71.1 | 10.6 |  |  | 81.8 | 112.3 | 32.1 | 89.7 | 77.8 | top one-hand |  |
| 43 | Bloodfist (11744) | 42.1 | 68.8 |  |  | 111.0 | 110.6 | 111.1 | 104.0 | 101.8 | top one-hand |  |
| 47 | Spire of the Stoneshaper (12532) | 107.6 |  |  |  | 107.6 | 104.8 | 105.5 | 84.3 | 76.8 | unvalued: unmodelled use |  |
| 53 | Deepscar Knucklebreaker (278555) | 95.6 |  |  |  | 95.6 | 99.4 | 99.0 | 84.3 | 75.7 | top one-hand |  |
| 54 | Scarlet Kris (5267) | 97.8 |  |  |  | 97.8 | 95.9 | 83.2 | 73.3 | 56.6 | top one-hand |  |
| 55 | Sageclaw (20070) | 86.7 |  |  |  | 86.7 | 97.8 | 96.6 | 82.7 | 71.9 | top one-hand |  |
| 57 | Ironfoe (11684) | 0.0 | 90.2 |  |  | 90.2 | 90.2 | 90.2 | 90.2 | 90.2 | top one-hand |  |
| 58 | Sentinel's Blade (19546) | 89.2 |  |  |  | 89.2 | 88.4 | 72.3 | 66.7 | 48.0 | top one-hand |  |
| 59 | Bagh Nakh (250618) | 89.2 |  |  |  | 89.2 | 88.4 | 72.3 | 66.7 | 48.0 | top one-hand |  |
| 61 | Tunnelweb Pincer (280085) | 84.7 |  |  |  | 84.7 | 87.6 | 77.9 | 69.7 | 54.4 | top one-hand |  |
| 74 | Timeworn Mace (18376) | 79.6 |  |  |  | 79.6 | 79.7 | 79.3 | 63.2 | 58.9 | top one-hand |  |
| 76 | Grove Subjugator's Blade (287034) | 67.9 |  |  |  | 67.9 | 78.3 | 77.4 | 68.4 | 58.5 | top one-hand |  |
| 123 | Fist of Stone (17733) | 52.1 |  |  |  | 52.1 | 49.9 | 49.2 | 39.3 | 35.2 | unvalued: unmodelled chance on hit |  |
| 124 | Enchanted Azsharite Felbane Staff (10698) | 45.6 |  |  |  | 45.6 | 48.4 | 51.2 | 45.6 | 45.6 | unvalued: unmodelled use |  |
| 132 | Eskhandar's Right Claw (18203) | 0.0 | 33.9 |  | 11.9 | 45.7 | 45.7 | 45.7 | 45.7 | 45.7 | set partner |  |
| 138 | Hammer of the Titans (12796) | 38.3 |  |  |  | 38.3 | 40.7 | 43.0 | 38.3 | 38.3 | unvalued: unmodelled chance on hit |  |
| 175 | Enchanted Azsharite Felbane Dagger (10697) | 20.5 |  |  |  | 20.5 | 21.8 | 23.0 | 20.5 | 20.5 | unvalued: unmodelled use |  |
| 183 | Fist of the Damned (10804) | 13.8 |  |  |  | 13.8 | 17.3 | 14.7 | 10.1 | 4.4 | unvalued: unmodelled chance on hit |  |
| 198 | Fist of Stone (17943) | 7.6 |  |  |  | 7.6 | 8.6 | 8.0 | 4.8 | 4.6 | unvalued: unmodelled chance on hit |  |
| 206 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 208 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 209 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 210 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 211 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 213 | Malown's Slam (13393) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 215 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (40 of 725 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of the Bear (15941, suffix 1209) | 80.3 |  |  |  | 80.3 | 79.8 | 80.8 | 67.5 | 63.4 | top |  |
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 107.6 |  |  |  | 107.6 | 105.5 | 91.5 | 80.6 | 62.3 | top |  |
| 2 | Master's Rod of the Bear (15942, suffix 1209) | 80.3 |  |  |  | 80.3 | 79.8 | 80.8 | 67.5 | 63.4 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 107.6 |  |  |  | 107.6 | 105.5 | 91.5 | 80.6 | 62.3 | top |  |
| 3 | Eternal Rod of the Bear (15989, suffix 1209) | 80.3 |  |  |  | 80.3 | 79.8 | 80.8 | 67.5 | 63.4 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 107.6 |  |  |  | 107.6 | 105.5 | 91.5 | 80.6 | 62.3 | top |  |
| 4 | Tome of Knowledge (13385) | 99.1 |  |  |  | 99.1 | 98.9 | 90.4 | 79.6 | 66.3 | top |  |
| 5 | Elegant Scepter of the Bear (15940, suffix 1206) | 73.0 |  |  |  | 73.0 | 72.5 | 73.4 | 61.3 | 57.6 | top |  |
| 5 | Elegant Scepter of the Monkey (15940, suffix 611) | 97.8 |  |  |  | 97.8 | 95.9 | 83.2 | 73.3 | 56.6 | top |  |
| 6 | Bonecaster's Star of the Bear (15986, suffix 1206) | 73.0 |  |  |  | 73.0 | 72.5 | 73.4 | 61.3 | 57.6 | top |  |
| 6 | Bonecaster's Star of the Monkey (15986, suffix 611) | 97.8 |  |  |  | 97.8 | 95.9 | 83.2 | 73.3 | 56.6 | top |  |
| 7 | Astral Orb of the Bear (15987, suffix 1206) | 73.0 |  |  |  | 73.0 | 72.5 | 73.4 | 61.3 | 57.6 | top |  |
| 7 | Astral Orb of the Monkey (15987, suffix 611) | 97.8 |  |  |  | 97.8 | 95.9 | 83.2 | 73.3 | 56.6 | top |  |
| 8 | Resplendent Orb of the Bear (15988, suffix 1206) | 73.0 |  |  |  | 73.0 | 72.5 | 73.4 | 61.3 | 57.6 | top |  |
| 8 | Resplendent Orb of the Monkey (15988, suffix 611) | 97.8 |  |  |  | 97.8 | 95.9 | 83.2 | 73.3 | 56.6 | top |  |
| 9 | Skull of Burning Shadows (13524) | 63.7 |  |  |  | 63.7 | 94.1 | 16.3 | 78.6 | 69.4 | top |  |
| 10 | Abjurer's Crystal of the Bear (9944, suffix 1203) | 65.7 |  |  |  | 65.7 | 65.3 | 66.1 | 55.2 | 51.8 | top |  |
| 10 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 88.0 |  |  |  | 88.0 | 86.3 | 74.8 | 66.0 | 51.0 | top |  |
| 11 | Duskwoven Branch of the Bear (15936, suffix 1203) | 65.7 |  |  |  | 65.7 | 65.3 | 66.1 | 55.2 | 51.8 | top |  |
| 11 | Duskwoven Branch of the Monkey (15936, suffix 608) | 88.0 |  |  |  | 88.0 | 86.3 | 74.8 | 66.0 | 51.0 | top |  |
| 12 | Mystical Orb of the Bear (15938, suffix 1203) | 65.7 |  |  |  | 65.7 | 65.3 | 66.1 | 55.2 | 51.8 | top |  |
| 12 | Mystical Orb of the Monkey (15938, suffix 608) | 88.0 |  |  |  | 88.0 | 86.3 | 74.8 | 66.0 | 51.0 | top |  |
| 13 | Councillor's Scepter of the Bear (15939, suffix 1203) | 65.7 |  |  |  | 65.7 | 65.3 | 66.1 | 55.2 | 51.8 | top |  |
| 13 | Councillor's Scepter of the Monkey (15939, suffix 608) | 88.0 |  |  |  | 88.0 | 86.3 | 74.8 | 66.0 | 51.0 | top |  |
| 14 | Opulent Scepter of the Bear (15984, suffix 1203) | 65.7 |  |  |  | 65.7 | 65.3 | 66.1 | 55.2 | 51.8 | top |  |
| 14 | Opulent Scepter of the Monkey (15984, suffix 608) | 88.0 |  |  |  | 88.0 | 86.3 | 74.8 | 66.0 | 51.0 | top |  |
| 15 | Arachnidian Branch of the Bear (15985, suffix 1203) | 65.7 |  |  |  | 65.7 | 65.3 | 66.1 | 55.2 | 51.8 | top |  |
| 15 | Arachnidian Branch of the Monkey (15985, suffix 608) | 88.0 |  |  |  | 88.0 | 86.3 | 74.8 | 66.0 | 51.0 | top |  |
| 16 | Insurgent's Manifesto (271932) | 82.5 |  |  |  | 82.5 | 79.3 | 78.7 | 62.7 | 56.4 | top |  |
| 17 | Gossamer Rod of the Monkey (7557, suffix 605) | 78.2 |  |  |  | 78.2 | 76.7 | 66.5 | 58.6 | 45.3 | top |  |
| 18 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 78.2 |  |  |  | 78.2 | 76.7 | 66.5 | 58.6 | 45.3 | top |  |
| 19 | Gaea's Scepter of the Monkey (15983, suffix 605) | 78.2 |  |  |  | 78.2 | 76.7 | 66.5 | 58.6 | 45.3 | top |  |
| 20 | Scepter of Interminable Focus (22329) | 50.2 |  |  |  | 50.2 | 75.7 | 37.6 | 65.1 | 54.7 | top |  |
| 21 | Despair's End (278405) | 69.1 |  |  |  | 69.1 | 66.6 | 66.6 | 53.0 | 47.7 | top |  |
| 22 | Brightly Glowing Stone (18523) | 68.2 |  |  |  | 68.2 | 65.6 | 64.8 | 51.9 | 46.7 | top |  |
| 23 | Insurgent's Manifesto (271933) | 67.6 |  |  |  | 67.6 | 65.0 | 64.5 | 51.4 | 46.2 | top |  |
| 31 | Furbolg Medicine Pouch (16768) | 47.4 |  |  |  | 47.4 | 45.4 | 44.8 | 35.8 | 32.1 | unvalued: unmodelled use |  |
| 34 | Ancient Cornerstone Grimoire (17067) | 42.3 |  |  |  | 42.3 | 41.2 | 41.7 | 33.1 | 30.1 | unvalued: unmodelled use |  |
| 37 | Book of the Dead (13353) | 38.7 |  |  |  | 38.7 | 37.2 | 37.5 | 29.5 | 26.5 | unvalued: unmodelled use |  |
| 72 | Lapidis Tankard of Tidesippe (4696) | -75.4 |  |  |  | -75.4 | -75.6 | -57.2 | -56.1 | -36.7 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 15.9 |  |  | 15.9 | 15.9 | 15.9 | 15.9 | 15.9 | top, guide |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 2.4 |  |  | 2.4 | 2.4 | 2.4 | 2.4 | 2.4 | top, guide |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, current | yes |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

