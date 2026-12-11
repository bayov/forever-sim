# Shortlist: warrior_protection_max_survival

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `772b5d544a75c3615d35`, in 4m59s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 4.9% (below 8% hit), Defense 370.0 (below 440 Defense), miss+dodge+parry+block 56.8% (below uncrushable).

Final set: hit 6.6% (below 8% hit), Defense 411.0 (below 440 Defense), miss+dodge+parry+block 62.1% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 80.4245, Hit 55.5454, Dodge 38.1125, Parry 36.3714, Crit 22.3603, BlockValue 5.0349
- below 8% hit: Expertise 84.2365, Hit 58.3516, Dodge 37.6932, Parry 37.1775, Crit 21.9507, BlockValue 5.0192
- above 8% hit: Expertise 65.1417, Parry 41.3412, Dodge 40.0451, Crit 27.4913, Hit 16.6917, Block 10.9666
- below 440 Defense: Expertise 82.3778, Hit 56.1316, Parry 40.6917, Dodge 34.3178, Crit 22.7349, Block -6.4336
- above 440 Defense: Expertise 72.1912, Hit 54.8403, Dodge 29.6764, Parry 28.7799, Crit 24.8395, Defense 3.6278
- below uncrushable: Expertise 74.0524, Hit 58.7615, Parry 39.1596, Dodge 33.9155, Crit 21.5068, Block 14.1008
- above uncrushable: Expertise 75.3146, Hit 51.4063, Parry 22.9620, Dodge 17.0622, Crit 16.0881, BlockValue 3.9872

## head (38 of 2020 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greathelm of Glory (280910) | 467.9 |  |  | 21.6 | 489.5 | 496.5 | 478.3 | 402.7 | 359.7 | 426.4 | 372.4 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 2 | Helm of the Unbreakable (278315) | 469.0 |  |  |  | 469.0 | 476.9 | 453.3 | 388.1 | 343.8 | 406.3 | 361.3 | top |  |
| 3 | Helm of Wrath (16963) | 439.4 |  |  |  | 439.4 | 442.1 | 447.7 | 330.7 | 294.8 | 369.8 | 308.1 | top, unvalued: Battlegear of Wrath: 3 piece bonus not modelled | yes |
| 4 | Faceguard of Heroism (226869) | 366.3 |  |  | 17.1 | 383.4 | 385.6 | 391.5 | 294.9 | 265.5 | 327.2 | 276.6 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Crown of the Blackmaw (278960) | 356.0 |  |  |  | 356.0 | 357.6 | 372.3 | 286.6 | 250.9 | 306.3 | 260.3 | top |  |
| 6 | Crown of Heroism (226860) | 338.7 |  |  | 17.1 | 355.8 | 356.5 | 367.4 | 274.9 | 250.5 | 297.3 | 265.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Helm of the Executioner (22411) | 352.4 |  |  |  | 352.4 | 357.7 | 298.8 | 283.7 | 258.3 | 308.0 | 274.5 | top, guide |  |
| 8 | Roostkeeper's Visage (278273) | 345.7 |  |  |  | 345.7 | 350.7 | 342.3 | 288.3 | 260.9 | 305.1 | 262.6 | top |  |
| 9 | Helm of Glory (280904) | 322.5 |  |  | 14.2 | 336.6 | 337.4 | 349.9 | 267.2 | 243.2 | 288.0 | 259.2 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 10 | Helm of the Empty Vessel (278432) | 335.7 |  |  |  | 335.7 | 339.3 | 345.6 | 265.1 | 231.9 | 284.4 | 243.2 | top |  |
| 11 | Helm of Valor (16731) | 318.4 |  |  | 12.9 | 331.2 | 334.0 | 339.2 | 257.9 | 227.8 | 277.4 | 240.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Lionheart Helm (12640) | 328.3 |  |  |  | 328.3 | 334.3 | 264.1 | 291.9 | 275.5 | 308.5 | 269.3 | top, guide |  |
| 13 | Vanguard Greathelm (279490) | 330.6 |  |  |  | 330.6 | 332.5 | 332.9 | 241.4 | 213.1 | 270.6 | 225.9 | top |  |
| 14 | Greathelm of the Colossus (278258) | 320.5 |  |  |  | 320.5 | 325.1 | 288.1 | 264.8 | 236.5 | 288.3 | 260.4 | top |  |
| 15 | Helm of Narv (2245) | 309.8 |  |  |  | 309.8 | 313.8 | 318.6 | 245.4 | 215.9 | 258.7 | 212.4 | top |  |
| 16 | Mask of Festering Madness (278237) | 306.3 |  |  |  | 306.3 | 315.1 | 269.9 | 268.7 | 239.2 | 276.3 | 215.7 | top |  |
| 17 | Enchanted Thorium Helm (12620) | 308.1 |  |  |  | 308.1 | 310.2 | 313.7 | 233.3 | 207.6 | 261.7 | 215.5 | top, guide |  |
| 18 | Mask of the Dreadmother (278936) | 299.4 |  |  |  | 299.4 | 303.8 | 313.6 | 248.4 | 222.9 | 268.2 | 206.0 | top |  |
| 19 | Outlaw's Collar (279253) | 295.0 |  |  |  | 295.0 | 298.7 | 311.8 | 243.2 | 219.6 | 250.2 | 195.1 | top, guide |  |
| 20 | The Black Helm (276071) | 300.1 |  |  |  | 300.1 | 302.0 | 305.9 | 227.3 | 202.4 | 254.4 | 211.3 | top |  |
| 21 | Crown of the Crescent Hunt (278302) | 290.2 |  |  |  | 290.2 | 297.0 | 301.1 | 243.5 | 207.9 | 250.0 | 187.9 | top |  |
| 22 | Warbear Helm (252485) | 282.3 |  |  |  | 282.3 | 285.4 | 295.0 | 226.3 | 201.8 | 239.2 | 200.5 | top |  |
| 23 | Lightforge Helm (16727) | 275.6 |  |  | 3.6 | 279.2 | 281.6 | 285.5 | 215.6 | 189.0 | 233.2 | 202.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Stalwart Helm (250599) | 278.2 |  |  |  | 278.2 | 285.0 | 202.4 | 241.0 | 220.8 | 259.5 | 231.5 | top |  |
| 33 | Imperial Plate Helm (12427) | 228.1 |  |  | 37.1 | 265.2 | 266.1 | 270.5 | 209.5 | 189.8 | 226.7 | 208.2 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 39 | Mask of the Unforgiven (13404) | 252.3 |  |  |  | 252.3 | 258.5 | 181.5 | 224.2 | 214.7 | 240.4 | 196.5 | top, guide |  |
| 40 | Savage Gladiator Helm (11729) | 249.7 |  |  |  | 249.7 | 252.6 | 257.5 | 195.3 | 171.5 | 207.8 | 172.9 | unvalued: set not in the sim |  |
| 43 | Beaststalker's Cap (16677) | 237.7 |  |  | 11.0 | 248.7 | 253.1 | 255.9 | 202.9 | 175.9 | 211.2 | 167.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Defias Enforcer's Mask (287019) | 231.5 |  |  |  | 231.5 | 235.5 | 219.1 | 196.0 | 176.4 | 197.3 | 187.4 | guide: set not in the sim |  |
| 55 | Shadowcraft Cap (16707) | 213.3 |  |  | 11.0 | 224.3 | 228.4 | 234.0 | 189.0 | 165.9 | 194.6 | 153.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Blessed Plate Helm (250593) | 171.4 |  |  | 30.8 | 202.2 | 203.2 | 204.7 | 160.6 | 144.1 | 173.9 | 160.0 | set partner |  |
| 122 | Coif of Elements (16667) | 150.1 |  |  | 3.6 | 153.7 | 154.3 | 156.1 | 114.7 | 101.7 | 126.0 | 113.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Wildheart Cowl (16720) | 95.1 |  |  | 12.1 | 107.3 | 107.6 | 109.6 | 83.2 | 75.6 | 90.1 | 82.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Dreadmist Mask (16698) | 91.5 |  |  | 3.6 | 95.1 | 95.2 | 96.5 | 68.5 | 62.1 | 75.0 | 67.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Devout Crown (16693) | 80.6 |  |  | 3.6 | 84.2 | 84.3 | 85.3 | 60.5 | 54.7 | 66.3 | 59.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 193 | Magister's Crown (16686) | 66.9 |  |  | 3.6 | 70.6 | 70.7 | 71.4 | 51.2 | 46.3 | 56.0 | 50.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 223 | Twilight Cultist Cowl (20408) | 15.0 |  |  |  | 15.0 | 15.1 | 14.7 | 10.7 | 8.9 | 12.0 | 10.7 | unvalued: set not in the sim |  |
| 226 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (31 of 529 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Great Bear's Mark (278323) | 198.7 |  |  |  | 198.7 | 203.2 | 189.5 | 177.2 | 160.3 | 179.5 | 160.7 | top |  |
| 2 | Oath of Elune (278538) | 162.3 |  |  |  | 162.3 | 162.5 | 169.4 | 130.7 | 118.9 | 141.5 | 103.6 | top | yes |
| 3 | Gorget of Remorse (278475) | 164.2 |  |  |  | 164.2 | 167.6 | 143.3 | 146.5 | 135.4 | 149.7 | 140.0 | top |  |
| 4 | Onyxia Tooth Pendant (18404) | 159.0 |  |  |  | 159.0 | 162.6 | 130.7 | 143.5 | 133.0 | 149.2 | 120.9 | top |  |
| 5 | Skywarden Pendant (278298) | 149.8 |  |  |  | 149.8 | 155.1 | 116.1 | 138.0 | 125.6 | 141.0 | 110.6 | top |  |
| 6 | Amulet of the Darkmoon (19491) | 136.7 |  |  |  | 136.7 | 140.5 | 146.9 | 125.3 | 109.4 | 125.4 | 93.0 | top, guide |  |
| 7 | Horn of Ve'han (275736) | 141.1 |  |  |  | 141.1 | 145.3 | 92.5 | 125.8 | 120.0 | 136.8 | 110.1 | top, current |  |
| 8 | Eskhandar's Collar (18205) | 127.6 |  |  | 7.3 | 134.9 | 134.0 | 143.3 | 111.1 | 104.6 | 114.1 | 86.0 | top |  |
| 9 | Artifact Seeker's Pendant (277202) | 114.6 |  |  |  | 114.6 | 116.3 | 121.4 | 95.6 | 85.6 | 99.4 | 81.3 | top |  |
| 10 | Everstaring Abomination Eye (284097) | 117.9 |  |  |  | 117.9 | 120.7 | 80.3 | 99.6 | 94.6 | 106.5 | 93.7 | top |  |
| 11 | Beads of Ogre Might (22150) | 109.6 |  |  |  | 109.6 | 112.4 | 72.7 | 100.0 | 96.7 | 105.3 | 95.0 | top, guide |  |
| 12 | Star of Mystaria (12103) | 105.8 |  |  |  | 105.8 | 109.4 | 55.9 | 96.4 | 92.7 | 102.1 | 89.6 | top |  |
| 13 | Riptide Pendant (278933) | 97.8 |  |  |  | 97.8 | 97.5 | 108.0 | 83.6 | 81.6 | 87.1 | 76.5 | top |  |
| 14 | Scout's Medallion (19534) | 101.3 |  |  |  | 101.3 | 104.2 | 107.1 | 89.3 | 76.9 | 89.2 | 63.3 | top |  |
| 15 | Verek's Collar (11755) | 96.9 |  |  |  | 96.9 | 96.9 | 102.0 | 82.0 | 74.0 | 87.1 | 59.2 | top |  |
| 16 | Woven Ivy Necklace (19159) | 92.7 |  |  |  | 92.7 | 94.5 | 98.4 | 79.6 | 70.5 | 81.5 | 63.9 | top |  |
| 17 | Prismatic Pendant of the Beast (12048, suffix 990309) | 93.0 |  |  |  | 93.0 | 94.4 | 98.0 | 76.7 | 68.4 | 79.7 | 64.1 | top |  |
| 18 | Conqueror's Medallion (12059) | 91.7 |  |  |  | 91.7 | 92.7 | 97.5 | 76.5 | 69.2 | 80.1 | 67.5 | top |  |
| 19 | Talisman of Evasion (13177) | 91.7 |  |  |  | 91.7 | 93.6 | 97.3 | 87.3 | 76.2 | 90.3 | 46.4 | top |  |
| 20 | Pendant of Celerity (22340) | 91.1 |  |  |  | 91.1 | 95.9 | 55.5 | 93.4 | 85.8 | 93.7 | 71.9 | top, guide |  |
| 21 | Shockseed Amulet (278546) | 89.6 |  |  |  | 89.6 | 88.9 | 95.0 | 70.2 | 66.0 | 72.1 | 61.2 | top |  |
| 22 | Nacreous Shell Necklace (22403) | 90.8 |  |  |  | 90.8 | 93.6 | 52.8 | 81.2 | 77.9 | 86.2 | 75.9 | top |  |
| 23 | Abyssal War Beads (20695) | 89.0 |  |  |  | 89.0 | 89.0 | 91.5 | 67.2 | 62.9 | 72.5 | 66.2 | top |  |
| 24 | Frostwolf Legionnaire's Pendant (19095) | 87.3 |  |  |  | 87.3 | 87.3 | 89.7 | 65.5 | 61.2 | 70.7 | 64.4 | top |  |
| 26 | Granite Necklace of the Beast (12036, suffix 990420) | 84.7 |  |  |  | 84.7 | 85.9 | 89.2 | 69.7 | 62.2 | 72.5 | 58.8 | top |  |
| 29 | Evil Eye Pendant (18381) | 82.7 |  |  |  | 82.7 | 86.4 | 88.8 | 82.9 | 71.8 | 85.6 | 45.9 | top |  |
| 40 | Medallion of Grand Marshal Morris (13091) | 75.4 |  |  |  | 75.4 | 76.6 | 77.9 | 62.1 | 57.7 | 73.0 | 44.3 | guide |  |
| 42 | Will of the Martyr (17044) | 73.6 |  |  |  | 73.6 | 73.6 | 76.1 | 59.0 | 56.2 | 62.8 | 58.6 | guide |  |
| 45 | Sentimental Locket (276740) | 70.3 |  |  |  | 70.3 | 73.2 | 33.7 | 70.9 | 68.9 | 74.3 | 66.4 | top |  |
| 64 | Mark of Fordring (15411) | 44.6 |  |  |  | 44.6 | 44.2 | 51.0 | 44.9 | 47.0 | 44.1 | 38.7 | guide |  |
| 67 | Lei of Lilies (1315) | 47.9 |  |  |  | 47.9 | 47.9 | 48.9 | 33.4 | 30.6 | 36.7 | 32.5 | unvalued: unmodelled use |  |

## shoulder (40 of 1774 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pauldrons of Glory (280909) | 385.6 |  |  | 21.6 | 407.2 | 413.0 | 397.4 | 335.7 | 299.4 | 354.8 | 312.7 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled | yes |
| 2 | Shoulders of Glory (280903) | 379.3 |  |  | 14.2 | 393.5 | 400.7 | 386.9 | 333.7 | 292.9 | 342.0 | 305.0 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 3 | Thundercrest Pauldrons (278297) | 379.5 |  |  |  | 379.5 | 386.3 | 351.8 | 318.7 | 286.6 | 344.6 | 284.2 | top |  |
| 4 | Shoulders of Glory (273946) | 351.3 |  |  |  | 351.3 | 357.9 | 345.6 | 295.4 | 257.7 | 303.4 | 269.1 | top |  |
| 5 | Pauldrons of Glory (273950) | 352.2 |  |  |  | 352.2 | 357.4 | 343.4 | 286.4 | 253.3 | 303.9 | 266.0 | top |  |
| 6 | Defiler's Plate Spaulders (20212) | 326.0 |  |  | 14.6 | 340.6 | 345.0 | 351.3 | 276.8 | 242.7 | 293.2 | 246.7 | top, current |  |
| 7 | Drake Root Pauldrons (278394) | 324.1 |  |  |  | 324.1 | 328.7 | 337.6 | 270.7 | 229.7 | 284.6 | 230.2 | top |  |
| 8 | Darkspear Spaulders (272108) | 308.8 |  |  |  | 308.8 | 309.4 | 318.0 | 232.5 | 209.7 | 253.1 | 223.3 | top |  |
| 9 | Pauldrons of Heroism (226867) | 288.9 |  |  | 17.1 | 306.0 | 309.5 | 313.5 | 245.5 | 217.0 | 265.5 | 218.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Defiler's Lamellar Spaulders (20184) | 302.1 |  |  |  | 302.1 | 306.5 | 312.3 | 245.6 | 212.8 | 260.2 | 215.9 | top |  |
| 11 | Spaulders of Heroism (226858) | 279.8 |  |  | 17.1 | 296.9 | 300.3 | 304.3 | 237.0 | 208.1 | 252.5 | 215.1 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 12 | Spaulders of Valor (16733) | 265.4 |  |  | 12.9 | 278.3 | 281.4 | 285.0 | 221.9 | 195.8 | 240.0 | 198.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Lightforge Spaulders (16729) | 270.6 |  |  | 3.6 | 274.2 | 278.6 | 243.1 | 221.9 | 198.9 | 238.9 | 207.8 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Darkspear Mantle (272107) | 271.3 |  |  |  | 271.3 | 271.9 | 276.6 | 199.4 | 178.6 | 217.7 | 190.0 | top |  |
| 15 | Spaulders of Lost Paths (278421) | 269.9 |  |  |  | 269.9 | 276.0 | 239.5 | 236.4 | 210.0 | 242.7 | 182.7 | top |  |
| 16 | Spaulders of the King's Hunt (278410) | 265.9 |  |  |  | 265.9 | 272.0 | 232.0 | 221.6 | 197.3 | 233.5 | 191.5 | top |  |
| 17 | Darkspear Epaulets (272106) | 250.2 |  |  |  | 250.2 | 255.6 | 263.9 | 216.5 | 189.1 | 219.6 | 163.3 | top |  |
| 18 | Ebonsteel Spaulders (12557) | 257.3 |  |  |  | 257.3 | 260.0 | 261.9 | 198.0 | 171.0 | 213.7 | 181.3 | top, guide |  |
| 19 | Slamshot Shoulders (13166) | 257.4 |  |  |  | 257.4 | 259.6 | 239.0 | 195.4 | 175.1 | 213.8 | 190.9 | top |  |
| 20 | Defiler's Leather Shoulders (20194) | 232.6 |  |  | 14.6 | 247.1 | 251.1 | 255.1 | 207.9 | 184.3 | 215.3 | 176.5 | top |  |
| 21 | Stockade Pauldrons (14552) | 252.4 |  |  |  | 252.4 | 254.4 | 254.3 | 188.2 | 166.4 | 213.4 | 168.8 | top |  |
| 22 | Defiler's Chain Pauldrons (20158) | 231.7 |  |  | 14.6 | 246.3 | 250.7 | 253.2 | 202.3 | 175.5 | 210.3 | 166.9 | top |  |
| 23 | Pauldrons of Zin-Azshari (278526) | 241.8 |  |  |  | 241.8 | 243.0 | 247.5 | 185.3 | 163.5 | 203.6 | 184.4 | top |  |
| 25 | Twin Fang Mantle (278660) | 232.9 |  |  |  | 232.9 | 237.5 | 224.2 | 199.3 | 178.8 | 208.3 | 172.4 | top |  |
| 30 | Spaulders of Containment (287022) | 228.9 |  |  |  | 228.9 | 233.2 | 217.2 | 193.3 | 171.1 | 195.9 | 185.0 | top, guide |  |
| 39 | Savage Gladiator Shoulders (277117) | 216.0 |  |  |  | 216.0 | 219.3 | 181.0 | 176.1 | 161.8 | 190.5 | 170.1 | guide: set not in the sim |  |
| 41 | Sentinel's Pauldrons (250577) | 210.4 |  |  |  | 210.4 | 212.3 | 214.3 | 162.9 | 145.1 | 184.5 | 144.5 | guide |  |
| 45 | Imperial Plate Shoulders (12428) | 168.5 |  |  | 37.1 | 205.6 | 206.4 | 208.8 | 163.9 | 148.6 | 176.8 | 163.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 51 | Beaststalker's Mantle (16679) | 184.0 |  |  | 11.0 | 194.9 | 197.5 | 199.0 | 154.0 | 134.5 | 162.7 | 133.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Truestrike Shoulders (12927) | 182.5 |  |  |  | 182.5 | 186.9 | 125.8 | 160.1 | 151.5 | 170.4 | 152.3 | guide |  |
| 72 | Shadowcraft Spaulders (16708) | 162.8 |  |  | 11.0 | 173.7 | 178.8 | 173.4 | 155.8 | 135.4 | 157.0 | 117.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Blessed Plate Pauldrons (250586) | 135.8 |  |  | 30.8 | 166.6 | 167.3 | 167.5 | 131.1 | 117.8 | 141.8 | 130.3 | set partner |  |
| 96 | Stormshroud Shoulders (15058) | 148.0 |  |  | 0.6 | 148.6 | 147.9 | 156.3 | 119.2 | 109.6 | 124.2 | 94.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 105 | Pauldrons of Elements (16669) | 144.3 |  |  | 3.6 | 147.9 | 148.2 | 149.0 | 108.9 | 95.1 | 118.9 | 106.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Defias Enforcer's Shoulderpads (276741) | 124.8 |  |  |  | 124.8 | 124.8 | 129.6 | 98.3 | 92.3 | 104.8 | 94.1 | unvalued: set not in the sim |  |
| 169 | Dreadmist Mantle (16701) | 84.5 |  |  | 3.6 | 88.1 | 88.2 | 89.3 | 63.4 | 57.5 | 69.4 | 62.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Wildheart Spaulders (16718) | 74.7 |  |  | 12.1 | 86.8 | 87.1 | 87.3 | 65.2 | 58.9 | 70.8 | 64.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 193 | Magister's Mantle (16689) | 45.5 |  |  | 3.6 | 49.2 | 49.3 | 49.6 | 36.1 | 32.5 | 39.4 | 35.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 202 | Devout Mantle (16695) | 35.2 |  |  | 3.6 | 38.8 | 38.9 | 39.0 | 28.6 | 25.6 | 31.3 | 28.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 222 | Twilight Cultist Mantle (20406) | 13.8 |  |  |  | 13.8 | 13.9 | 13.6 | 9.9 | 8.2 | 11.1 | 9.8 | unvalued: set not in the sim |  |

## back (26 of 1113 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 214.7 |  |  |  | 214.7 | 219.5 | 205.1 | 189.2 | 170.6 | 194.0 | 169.1 | top |  |
| 2 | Cloak of the Unerring (278412) | 181.6 |  |  |  | 181.6 | 186.0 | 150.6 | 162.5 | 150.4 | 170.2 | 145.5 | top |  |
| 3 | Omenfur Pelt (278962) | 180.4 |  |  |  | 180.4 | 185.4 | 168.2 | 157.1 | 139.0 | 160.7 | 123.1 | top | yes |
| 4 | Eskhandar's Pelt (18204) | 161.7 |  |  | 7.3 | 169.0 | 171.5 | 136.5 | 144.8 | 139.9 | 152.2 | 132.0 | top |  |
| 5 | Shifting Cloak (18511) | 148.4 |  |  |  | 148.4 | 151.3 | 156.4 | 132.5 | 113.5 | 131.9 | 86.1 | top, current |  |
| 6 | Stalwart Cloak (272415) | 152.7 |  |  |  | 152.7 | 155.7 | 114.6 | 124.4 | 115.4 | 134.3 | 118.3 | top, guide |  |
| 7 | Regent's Veil (278550) | 139.3 |  |  |  | 139.3 | 140.0 | 144.0 | 105.6 | 96.8 | 117.5 | 97.2 | top |  |
| 8 | Drape of the Black Thorn (278215) | 132.5 |  |  |  | 132.5 | 132.2 | 139.9 | 103.4 | 98.9 | 109.3 | 95.3 | top |  |
| 9 | Shroud of Bygone Thrones (278514) | 131.8 |  |  |  | 131.8 | 134.2 | 139.8 | 112.8 | 99.9 | 116.5 | 93.7 | top |  |
| 10 | Stoneskin Gargoyle Cape (13397) | 132.8 |  |  |  | 132.8 | 134.5 | 138.5 | 107.4 | 94.9 | 112.9 | 92.9 | top, guide |  |
| 11 | Howler's Furs (272414) | 128.8 |  |  |  | 128.8 | 131.7 | 91.9 | 114.6 | 109.7 | 121.2 | 109.5 | top, guide |  |
| 12 | Astral Veil (278539) | 124.4 |  |  |  | 124.4 | 127.6 | 82.7 | 107.1 | 101.3 | 114.4 | 101.0 | top |  |
| 13 | Predator's Shroud (287044) | 118.8 |  |  |  | 118.8 | 120.6 | 123.4 | 97.0 | 86.1 | 100.7 | 80.8 | top |  |
| 14 | Decayer's Drape (278270) | 117.2 |  |  |  | 117.2 | 119.5 | 76.7 | 100.6 | 89.7 | 104.2 | 92.5 | top |  |
| 15 | The Emperor's New Cape (11930) | 115.4 |  |  |  | 115.4 | 117.0 | 119.4 | 90.6 | 79.7 | 95.0 | 75.7 | top |  |
| 16 | Fel Cape (279269) | 111.0 |  |  |  | 111.0 | 110.6 | 117.5 | 84.7 | 80.8 | 89.9 | 76.6 | top, guide |  |
| 17 | Shadow Prowler's Cloak (22269) | 110.8 |  |  |  | 110.8 | 114.0 | 116.7 | 97.3 | 83.3 | 97.6 | 69.7 | top, guide |  |
| 18 | Deathguard's Cloak (20068) | 111.5 |  |  |  | 111.5 | 112.6 | 115.7 | 92.9 | 85.2 | 96.9 | 84.0 | top |  |
| 19 | Cloak of the Tidemistress (276737) | 113.2 |  |  |  | 113.2 | 114.7 | 94.6 | 88.0 | 80.9 | 95.7 | 84.4 | top, guide |  |
| 20 | Redoubt Cloak (18495) | 111.9 |  |  |  | 111.9 | 112.9 | 114.5 | 84.9 | 77.6 | 96.8 | 71.5 | top, guide |  |
| 21 | Chromatic Cloak (18509) | 103.1 |  |  |  | 103.1 | 102.6 | 111.8 | 78.5 | 70.9 | 85.5 | 72.4 | top |  |
| 22 | Phantasmal Cloak (18689) | 105.2 |  |  |  | 105.2 | 105.6 | 109.6 | 81.5 | 73.9 | 88.8 | 80.9 | top |  |
| 23 | Bloodmoon Cloak (12967) | 104.8 |  |  |  | 104.8 | 105.2 | 106.8 | 76.1 | 69.2 | 85.3 | 69.4 | top |  |
| 24 | Phantom Commander Cloak (278259) | 98.7 |  |  |  | 98.7 | 103.1 | 106.1 | 98.9 | 83.6 | 95.1 | 62.3 | top |  |
| 25 | Pale Moon Cloak (18734) | 103.7 |  |  |  | 103.7 | 104.7 | 95.8 | 83.4 | 77.5 | 90.1 | 81.2 | top |  |
| 30 | Horseman's Unyielding Shroud (284100) | 95.9 |  |  |  | 95.9 | 96.0 | 98.3 | 74.0 | 69.0 | 79.6 | 73.2 | unvalued: set not in the sim |  |

## chest (43 of 2470 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Glory (280902) | 542.0 |  |  | 14.2 | 556.2 | 568.5 | 470.5 | 479.8 | 431.7 | 495.2 | 458.4 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Chestguard of Glory (280908) | 473.3 |  |  | 21.6 | 494.9 | 501.5 | 465.2 | 401.6 | 361.9 | 437.2 | 367.0 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 3 | Breastplate of Heroism (226862) | 433.6 |  |  | 17.1 | 450.8 | 457.5 | 422.3 | 369.3 | 330.6 | 394.3 | 340.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Breastplate of the Chromatic Flight (12895) | 436.1 |  |  |  | 436.1 | 441.0 | 450.2 | 343.5 | 298.0 | 374.5 | 307.0 | top, guide |  |
| 5 | Chestguard of Heroism (226872) | 420.3 |  |  | 17.1 | 437.4 | 442.1 | 448.4 | 348.0 | 308.5 | 379.0 | 309.9 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Ironoak Breastplate (278207) | 443.9 |  |  |  | 443.9 | 446.9 | 448.1 | 330.4 | 290.5 | 371.2 | 308.0 | top |  |
| 7 | Convergence Plate (278500) | 409.3 |  |  |  | 409.3 | 413.3 | 419.9 | 320.5 | 279.4 | 345.9 | 298.5 | top |  |
| 8 | Dynastic Breastplate (279486) | 389.4 |  |  |  | 389.4 | 390.3 | 404.1 | 300.7 | 272.4 | 325.8 | 288.4 | top |  |
| 9 | Ornate Adamantium Breastplate (15413) | 358.4 |  |  |  | 358.4 | 361.1 | 361.8 | 268.6 | 235.8 | 302.4 | 249.0 | top, guide |  |
| 10 | Breastplate of Valor (16730) | 338.7 |  |  | 12.9 | 351.6 | 354.8 | 359.1 | 273.8 | 240.2 | 294.9 | 254.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Warplate of Burden (278452) | 332.6 |  |  |  | 332.6 | 337.7 | 350.4 | 286.1 | 251.4 | 299.1 | 246.5 | top |  |
| 12 | Enchanted Thorium Breastplate (12618) | 344.1 |  |  |  | 344.1 | 346.4 | 349.2 | 258.9 | 229.2 | 290.4 | 240.9 | top, guide |  |
| 13 | Breastplate of Bloodthirst (12757) | 335.8 |  |  |  | 335.8 | 344.7 | 312.8 | 299.2 | 266.7 | 307.7 | 244.6 | top |  |
| 14 | Cuirass of the Broken Oath (278275) | 328.9 |  |  |  | 328.9 | 334.3 | 343.1 | 270.6 | 237.4 | 280.1 | 217.9 | top |  |
| 15 | Kromcrush's Chestplate (18503) | 337.3 |  |  |  | 337.3 | 340.0 | 342.4 | 258.2 | 227.3 | 290.2 | 239.5 | top |  |
| 16 | Onyxia Scale Breastplate (15141) | 325.8 |  |  |  | 325.8 | 329.3 | 341.7 | 264.3 | 231.3 | 280.7 | 232.4 | top |  |
| 17 | Wildfang Chainmail (278544) | 332.3 |  |  |  | 332.3 | 340.2 | 301.1 | 279.5 | 245.9 | 292.2 | 234.1 | top |  |
| 18 | General's Ceremonial Plate (12970) | 333.5 |  |  |  | 333.5 | 334.9 | 333.1 | 236.0 | 204.4 | 262.6 | 232.5 | top |  |
| 19 | Deathbone Chestplate (14624) | 299.5 |  |  | 25.0 | 324.5 | 327.6 | 326.4 | 252.7 | 225.6 | 286.0 | 221.4 | top |  |
| 20 | Tunic of the Restless (278449) | 314.7 |  |  |  | 314.7 | 323.6 | 286.8 | 274.9 | 242.7 | 282.1 | 217.9 | top |  |
| 21 | Ritualforged Breastplate (280210) | 309.0 |  |  |  | 309.0 | 313.6 | 321.9 | 254.8 | 223.0 | 268.1 | 221.6 | top |  |
| 22 | Burnished Pridescales (280073) | 317.7 |  |  |  | 317.7 | 321.7 | 282.7 | 251.8 | 226.0 | 274.9 | 245.6 | top, guide |  |
| 23 | Warrior's Embrace (10845) | 314.1 |  |  |  | 314.1 | 316.5 | 319.3 | 248.1 | 215.1 | 269.6 | 196.6 | top |  |
| 24 | Skul's Cold Embrace (13394) | 310.4 |  |  |  | 310.4 | 312.4 | 316.7 | 236.9 | 209.8 | 263.9 | 224.9 | top |  |
| 26 | Furbolg Rib Protector (280084) | 306.8 |  |  |  | 306.8 | 315.5 | 255.1 | 266.4 | 237.7 | 277.8 | 224.1 | top |  |
| 33 | Savage Gladiator Chain (11726) | 291.3 |  |  |  | 291.3 | 294.2 | 308.7 | 243.0 | 219.9 | 253.4 | 208.2 | guide: set not in the sim |  |
| 34 | Lightforge Breastplate (16726) | 295.7 |  |  | 3.6 | 299.3 | 300.4 | 305.2 | 224.5 | 199.3 | 246.0 | 219.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Imperial Plate Chest (12422) | 255.2 |  |  | 37.1 | 292.3 | 293.5 | 297.2 | 229.0 | 205.9 | 248.5 | 227.5 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 39 | Scarletfang Vest (278935) | 285.2 |  |  |  | 285.2 | 297.0 | 215.4 | 276.6 | 242.5 | 276.1 | 209.5 | top |  |
| 47 | Beaststalker's Tunic (16674) | 256.4 |  |  | 11.0 | 267.4 | 272.1 | 276.6 | 222.5 | 193.2 | 231.7 | 185.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Dawn Armor (252483) | 254.1 |  |  |  | 254.1 | 263.9 | 231.5 | 248.4 | 220.5 | 245.4 | 175.1 | guide |  |
| 56 | Shadowcraft Tunic (16721) | 241.2 |  |  | 11.0 | 252.1 | 259.7 | 230.0 | 226.1 | 199.8 | 230.3 | 177.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Blessed Plate Chest (250594) | 220.9 |  |  | 30.8 | 251.7 | 253.0 | 256.5 | 200.8 | 179.8 | 217.8 | 200.3 | set partner |  |
| 80 | Bloodmail Hauberk (14611) | 219.0 |  |  | 11.0 | 230.0 | 230.3 | 235.3 | 180.0 | 159.6 | 193.3 | 161.4 | set partner |  |
| 96 | Defias Enforcer's Chest (287020) | 197.8 |  |  |  | 197.8 | 202.4 | 209.6 | 174.8 | 151.9 | 178.2 | 137.4 | unvalued: set not in the sim |  |
| 147 | Vest of Elements (16666) | 158.0 |  |  | 3.6 | 161.7 | 162.2 | 161.1 | 117.1 | 100.9 | 128.4 | 114.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Dragonscale Breastplate (8367) | 144.4 |  |  |  | 144.4 | 144.6 | 146.7 | 101.3 | 83.3 | 114.8 | 101.5 | unvalued: unmodelled use |  |
| 196 | Stormshroud Armor (15056) | 121.6 |  |  | 0.6 | 122.2 | 121.2 | 133.7 | 108.1 | 103.0 | 108.7 | 77.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 213 | Dreadmist Robe (16700) | 122.0 |  |  | 3.6 | 125.6 | 125.5 | 126.2 | 89.6 | 78.8 | 96.9 | 86.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 220 | Wildheart Vest (16706) | 105.0 |  |  | 12.1 | 117.1 | 117.4 | 117.7 | 86.3 | 77.5 | 94.3 | 85.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 237 | Devout Robe (16690) | 84.9 |  |  | 3.6 | 88.5 | 88.6 | 89.5 | 63.6 | 57.2 | 69.7 | 62.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 250 | Magister's Robes (16688) | 66.6 |  |  | 3.6 | 70.3 | 70.4 | 70.9 | 51.1 | 45.9 | 56.0 | 50.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 288 | Twilight Cultist Robe (20407) | 18.3 |  |  |  | 18.3 | 18.5 | 18.0 | 13.1 | 10.9 | 14.7 | 13.0 | unvalued: set not in the sim |  |

## wrist (37 of 1543 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 244.3 |  |  |  | 244.3 | 248.1 | 210.6 | 193.5 | 175.5 | 213.6 | 178.8 | top | yes |
| 2 | Vambraces of Bound Spirit (278445) | 228.0 |  |  |  | 228.0 | 229.8 | 235.9 | 182.2 | 156.3 | 198.1 | 159.5 | top |  |
| 3 | Astral Bindings (278300) | 221.4 |  |  |  | 221.4 | 225.7 | 211.1 | 189.2 | 171.0 | 195.0 | 171.2 | top |  |
| 4 | Wristguards of Heroism (226865) | 187.3 |  |  | 17.1 | 204.4 | 206.0 | 208.7 | 160.7 | 144.1 | 174.9 | 149.1 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Berserker Bracers (19578) | 198.3 |  |  |  | 198.3 | 200.6 | 206.5 | 161.6 | 142.3 | 172.3 | 147.7 | top |  |
| 6 | Bearclaw Bracers (278322) | 193.8 |  |  |  | 193.8 | 194.1 | 203.0 | 152.0 | 139.5 | 163.6 | 144.2 | top |  |
| 7 | Bracers of Heroism (226863) | 178.6 |  |  | 17.1 | 195.7 | 197.3 | 200.9 | 156.1 | 139.4 | 167.1 | 146.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Vigorsteel Vambraces (13951) | 190.4 |  |  |  | 190.4 | 193.1 | 181.5 | 147.9 | 130.1 | 158.7 | 133.0 | top |  |
| 9 | Gargantuan Wristguards (280010) | 182.6 |  |  |  | 182.6 | 185.3 | 152.4 | 147.6 | 135.1 | 159.6 | 142.8 | top, guide |  |
| 10 | Spike Crested Bracers (280061) | 180.2 |  |  |  | 180.2 | 183.2 | 146.1 | 147.7 | 135.7 | 159.4 | 142.5 | top, guide |  |
| 11 | Kindred Bands (278499) | 174.6 |  |  |  | 174.6 | 178.7 | 181.1 | 146.3 | 124.8 | 150.3 | 113.2 | top |  |
| 12 | Bracers of Valor (16735) | 163.1 |  |  | 12.9 | 176.0 | 177.3 | 179.7 | 137.8 | 123.2 | 149.7 | 128.1 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Bracers of Royal Authority (278549) | 171.3 |  |  |  | 171.3 | 172.1 | 177.8 | 134.8 | 120.5 | 147.3 | 134.4 | top |  |
| 14 | Berserker Bracers (19580) | 169.5 |  |  |  | 169.5 | 171.5 | 176.7 | 138.8 | 122.2 | 147.9 | 126.7 | top |  |
| 15 | Emberplate Armguards of the Monkey (11767, suffix 611) | 163.5 |  |  |  | 163.5 | 165.7 | 168.9 | 126.9 | 105.7 | 136.6 | 110.3 | top |  |
| 16 | Bracers of Natural Order (278458) | 161.0 |  |  |  | 161.0 | 163.0 | 168.7 | 132.5 | 117.3 | 140.2 | 118.5 | top |  |
| 17 | Fel Hardened Bracers (18754) | 162.8 |  |  |  | 162.8 | 163.8 | 167.1 | 125.2 | 111.7 | 139.0 | 119.2 | top |  |
| 18 | Scarlet Forgemaster's Bindings (284091) | 161.4 |  |  |  | 161.4 | 164.0 | 164.8 | 127.4 | 108.9 | 134.7 | 107.8 | top |  |
| 19 | Black Steel Bindings (22205) | 156.1 |  |  |  | 156.1 | 158.0 | 161.4 | 125.0 | 109.2 | 133.3 | 112.5 | top, guide |  |
| 20 | Sky-Shorn Bracers (278473) | 155.5 |  |  |  | 155.5 | 158.5 | 160.5 | 126.6 | 108.8 | 131.5 | 101.8 | top |  |
| 21 | Bands of the Abyss (278435) | 153.4 |  |  |  | 153.4 | 156.7 | 160.3 | 131.3 | 115.0 | 134.0 | 103.6 | top |  |
| 22 | Forest Stalker's Bracers (19587) | 149.7 |  |  |  | 149.7 | 153.6 | 159.7 | 135.3 | 117.5 | 136.7 | 103.2 | top |  |
| 23 | Time-Forgotten Bindings (287041) | 154.8 |  |  |  | 154.8 | 157.8 | 116.5 | 126.0 | 116.5 | 136.2 | 119.9 | top |  |
| 25 | Slashclaw Bracers (13211) | 150.9 |  |  |  | 150.9 | 155.3 | 114.3 | 132.0 | 119.8 | 138.6 | 114.8 | top, guide |  |
| 26 | Lightforge Bracers (16722) | 144.8 |  |  | 3.6 | 148.4 | 149.9 | 152.4 | 117.0 | 102.7 | 125.5 | 107.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Imperial Plate Bracers (12425) | 110.9 |  |  | 37.1 | 148.0 | 148.5 | 150.7 | 121.1 | 111.5 | 129.5 | 120.5 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 29 | Blackmist Armguards (12966) | 146.8 |  |  |  | 146.8 | 149.8 | 110.4 | 123.3 | 115.5 | 132.3 | 117.5 | top |  |
| 30 | Battleborn Armbraces (12936) | 146.2 |  |  |  | 146.2 | 149.1 | 111.3 | 127.7 | 120.3 | 135.1 | 116.1 | top, guide |  |
| 31 | Vambraces of the Sadist (13400) | 140.7 |  |  |  | 140.7 | 140.9 | 147.7 | 110.9 | 102.1 | 118.8 | 103.5 | guide |  |
| 36 | Blessed Plate Bracers (250590) | 109.2 |  |  | 30.8 | 140.0 | 140.5 | 143.1 | 115.2 | 105.6 | 123.4 | 114.8 | top |  |
| 37 | Beaststalker's Bindings (16681) | 127.0 |  |  | 11.0 | 137.9 | 141.1 | 142.9 | 118.7 | 102.7 | 121.1 | 92.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Shadowcraft Bracers (16710) | 103.8 |  |  | 11.0 | 114.8 | 117.8 | 120.0 | 102.3 | 88.8 | 102.7 | 76.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Bindings of Elements (16671) | 86.4 |  |  | 3.6 | 90.0 | 91.1 | 78.5 | 70.0 | 63.3 | 76.2 | 67.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Dreadmist Bracers (16703) | 57.2 |  |  | 3.6 | 60.9 | 60.9 | 61.8 | 44.0 | 40.1 | 48.0 | 43.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Devout Bracers (16697) | 42.7 |  |  | 3.6 | 46.3 | 46.3 | 46.9 | 33.7 | 30.7 | 36.8 | 33.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Magister's Bindings (16683) | 40.4 |  |  | 3.6 | 44.0 | 43.9 | 43.8 | 32.3 | 27.9 | 34.2 | 31.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Wildheart Bracers (16714) | 28.0 |  |  | 12.1 | 40.2 | 40.3 | 41.5 | 35.3 | 32.8 | 37.4 | 35.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (41 of 1910 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gauntlets of Glory (280899) | 363.3 |  |  | 14.2 | 377.4 | 385.4 | 367.6 | 327.4 | 287.3 | 330.9 | 295.8 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Handguards of Glory (280905) | 311.9 |  |  | 21.6 | 333.4 | 336.8 | 342.3 | 268.5 | 240.5 | 293.1 | 239.4 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 3 | Gauntlets of Glory (273945) | 331.9 |  |  |  | 331.9 | 339.2 | 322.9 | 286.7 | 249.9 | 289.8 | 257.6 | top |  |
| 4 | Suffocating Gauntlets (278418) | 288.0 |  |  |  | 288.0 | 287.3 | 316.5 | 206.7 | 195.2 | 273.2 | 205.5 | top |  |
| 5 | Great-Horn Gauntlets (278537) | 310.3 |  |  |  | 310.3 | 314.2 | 278.1 | 249.1 | 226.5 | 270.7 | 242.8 | top |  |
| 6 | Handguards of Heroism (226870) | 271.7 |  |  | 17.1 | 288.8 | 289.8 | 295.4 | 227.8 | 203.8 | 247.7 | 200.1 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Handguards of Glory (273949) | 282.2 |  |  |  | 282.2 | 285.1 | 289.9 | 222.6 | 197.3 | 245.0 | 197.1 | top |  |
| 8 | Raider Gauntlets (272095) | 277.9 |  |  |  | 277.9 | 281.1 | 289.3 | 226.6 | 199.4 | 241.6 | 207.4 | top |  |
| 9 | Heavy Thorium Gauntlets (279264) | 271.5 |  |  |  | 271.5 | 274.0 | 279.6 | 216.0 | 193.8 | 243.0 | 194.5 | top, guide |  |
| 10 | Huntmaster's Gauntlets (278277) | 266.0 |  |  |  | 266.0 | 269.0 | 275.8 | 214.6 | 188.4 | 229.4 | 196.9 | top |  |
| 11 | Chillhowl's Dominion (279493) | 259.3 |  |  |  | 259.3 | 261.2 | 266.8 | 204.0 | 181.5 | 226.9 | 193.0 | top |  |
| 12 | Stronghold Gauntlets (12639) | 250.0 |  |  |  | 250.0 | 251.1 | 260.0 | 198.7 | 171.0 | 211.1 | 172.2 | top, guide |  |
| 13 | Octofinger Gauntlets (280086) | 248.0 |  |  |  | 248.0 | 250.5 | 218.9 | 196.2 | 175.2 | 211.0 | 173.4 | top, guide |  |
| 14 | Gauntlets of Heroism (226861) | 221.1 |  |  | 17.1 | 238.2 | 238.6 | 248.6 | 191.6 | 176.5 | 205.2 | 183.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Voone's Vice Grips (13963) | 239.9 |  |  |  | 239.9 | 246.2 | 185.0 | 205.5 | 187.2 | 217.0 | 181.8 | top, guide |  |
| 16 | Starbreaker Gauntlets (278496) | 233.0 |  |  |  | 233.0 | 233.3 | 245.9 | 185.5 | 171.3 | 199.3 | 177.7 | top |  |
| 17 | Raider Gauntlets (272096) | 235.3 |  |  |  | 235.3 | 238.1 | 245.2 | 192.8 | 169.5 | 205.2 | 175.5 | top |  |
| 18 | Boneclenched Gauntlets (14525) | 231.2 |  |  |  | 231.2 | 232.9 | 237.2 | 179.8 | 160.6 | 201.0 | 166.6 | top |  |
| 19 | Raider Gloves (272099) | 220.5 |  |  |  | 220.5 | 226.1 | 233.6 | 194.8 | 168.9 | 197.4 | 148.6 | top |  |
| 20 | Sentinel's Gloves (250552) | 227.7 |  |  |  | 227.7 | 229.8 | 232.5 | 176.5 | 158.0 | 199.8 | 156.2 | top |  |
| 21 | Gloves of Bitter Service (278464) | 227.7 |  |  |  | 227.7 | 232.0 | 196.9 | 196.7 | 183.9 | 216.3 | 175.8 | top |  |
| 22 | Deathbone Gauntlets (14622) | 203.7 |  |  | 25.0 | 228.7 | 230.6 | 230.2 | 178.2 | 160.3 | 199.8 | 159.4 | top |  |
| 23 | Mourning Handguards (279257) | 222.9 |  |  |  | 222.9 | 227.4 | 230.3 | 182.6 | 156.7 | 189.3 | 145.6 | top |  |
| 27 | Gauntlets of Valor (16737) | 203.2 |  |  | 12.9 | 216.0 | 217.9 | 222.4 | 174.5 | 156.0 | 190.6 | 162.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Reiver Claws (13162) | 212.3 |  |  |  | 212.3 | 212.6 | 220.6 | 163.9 | 149.1 | 177.1 | 155.9 | guide |  |
| 29 | Gloves of Stolen Divinity (280209) | 202.4 |  |  |  | 202.4 | 206.3 | 218.3 | 181.8 | 162.9 | 183.3 | 139.4 | top |  |
| 38 | Imperial Plate Gauntlets (250589) | 163.6 |  |  | 37.1 | 200.7 | 201.4 | 204.1 | 160.2 | 145.9 | 172.6 | 159.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 57 | Blessed Plate Gauntlet (250588) | 151.1 |  |  | 30.8 | 181.9 | 182.5 | 183.5 | 141.2 | 127.6 | 152.8 | 139.9 | set partner |  |
| 74 | Lightforge Gauntlets (16724) | 164.6 |  |  | 3.6 | 168.2 | 169.0 | 171.8 | 129.0 | 113.9 | 141.6 | 128.3 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Bloodmail Gauntlets (14615) | 147.1 |  |  | 11.0 | 158.1 | 158.2 | 166.7 | 128.7 | 120.4 | 136.7 | 121.3 | set partner |  |
| 86 | Beaststalker's Gloves (16676) | 149.6 |  |  | 11.0 | 160.6 | 163.7 | 165.2 | 133.6 | 115.6 | 138.3 | 109.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Savage Gladiator Grips (11730) | 159.9 |  |  |  | 159.9 | 162.1 | 164.9 | 126.8 | 110.5 | 134.3 | 110.5 | unvalued: set not in the sim |  |
| 91 | Shadowcraft Gloves (16712) | 141.8 |  |  | 11.0 | 152.7 | 155.7 | 160.6 | 133.4 | 117.8 | 136.7 | 109.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Dreadmist Wraps (16705) | 130.3 |  |  | 3.6 | 133.9 | 136.8 | 96.1 | 112.1 | 105.5 | 120.1 | 106.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Gauntlets of Elements (16672) | 122.2 |  |  | 3.6 | 125.8 | 128.7 | 90.4 | 105.8 | 97.1 | 114.0 | 100.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Stormshroud Gloves (21278) | 103.8 |  |  | 0.6 | 104.4 | 107.0 | 70.2 | 98.0 | 95.7 | 101.7 | 86.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 193 | Edgemaster's Handguards (14551) | 128.3 |  | -53.7 |  | 74.5 | 78.7 | 58.4 | 62.9 | 46.9 | 58.8 | 55.6 | guide |  |
| 210 | Gloves of Holy Might (867) | 51.4 |  |  |  | 51.4 | 51.1 | 56.6 | 45.9 | 45.5 | 46.6 | 39.3 | guide |  |
| 212 | Magister's Gloves (16684) | 52.1 |  |  | 3.6 | 55.7 | 55.8 | 56.4 | 40.5 | 36.7 | 44.3 | 39.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 214 | Devout Gloves (16692) | 51.7 |  |  | 3.6 | 55.3 | 55.4 | 55.9 | 40.2 | 36.3 | 43.9 | 39.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 227 | Wildheart Gloves (16717) | 25.8 |  |  | 12.1 | 37.9 | 38.1 | 37.5 | 30.7 | 27.7 | 33.0 | 30.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (39 of 1782 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Belt of Fallen Kingdoms (278513) | 294.7 |  |  |  | 294.7 | 297.2 | 305.6 | 238.2 | 205.2 | 259.9 | 206.7 | top | yes |
| 2 | Shattering Star Girdle (278303) | 297.8 |  |  |  | 297.8 | 299.7 | 289.1 | 235.5 | 216.5 | 253.9 | 224.5 | top |  |
| 3 | Rootbound Girdle (278240) | 284.1 |  |  |  | 284.1 | 288.4 | 247.0 | 224.2 | 203.4 | 247.7 | 206.9 | top |  |
| 4 | Cord of Ancient Burden (278497) | 272.8 |  |  |  | 272.8 | 277.5 | 284.0 | 225.3 | 201.1 | 244.2 | 177.4 | top |  |
| 5 | Waistguard of Heroism (226866) | 251.3 |  |  | 17.1 | 268.4 | 271.0 | 275.5 | 215.1 | 192.9 | 235.4 | 193.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Valiant's Waistguard (272403) | 259.4 |  |  |  | 259.4 | 264.8 | 270.9 | 221.2 | 190.5 | 229.0 | 180.3 | top, current |  |
| 7 | Brigam Girdle (13142) | 259.3 |  |  |  | 259.3 | 262.8 | 225.0 | 208.7 | 190.2 | 226.5 | 202.5 | top, guide |  |
| 8 | Warbelt of the Wildlord (279497) | 249.5 |  |  |  | 249.5 | 252.5 | 262.2 | 207.0 | 184.0 | 218.8 | 186.1 | top |  |
| 9 | Girdle of the Drowned (278424) | 257.9 |  |  |  | 257.9 | 261.6 | 223.9 | 210.0 | 191.1 | 227.7 | 204.2 | top |  |
| 10 | Belt of Heroism (226864) | 224.9 |  |  | 17.1 | 242.0 | 244.7 | 249.6 | 197.5 | 174.8 | 209.5 | 179.7 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Winterhide Cinch (278616) | 241.8 |  |  |  | 241.8 | 248.1 | 237.5 | 217.8 | 191.8 | 215.8 | 188.9 | top |  |
| 12 | Belt of Valor (16736) | 218.3 |  |  | 12.9 | 231.2 | 234.0 | 238.6 | 189.9 | 169.3 | 206.1 | 167.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Handcrafted Mastersmith Girdle (13502) | 230.3 |  |  |  | 230.3 | 233.2 | 235.7 | 182.2 | 157.0 | 195.4 | 164.5 | top, guide |  |
| 14 | Belt of Endless Marches (278256) | 220.1 |  |  |  | 220.1 | 225.5 | 229.0 | 186.8 | 159.3 | 190.8 | 141.7 | top |  |
| 15 | Deathbone Girdle (14620) | 194.8 |  |  | 25.0 | 219.8 | 221.5 | 221.4 | 170.9 | 154.1 | 191.1 | 153.7 | top |  |
| 16 | Sentinel's Waistguard (250572) | 213.6 |  |  |  | 213.6 | 215.5 | 219.4 | 168.1 | 151.0 | 189.6 | 149.8 | top, guide |  |
| 17 | Defiler's Plate Girdle (20204) | 194.1 |  |  | 14.6 | 208.6 | 209.0 | 218.5 | 169.4 | 156.4 | 181.1 | 162.1 | top |  |
| 18 | Officer's Waistguard (250571) | 204.6 |  |  |  | 204.6 | 207.3 | 212.1 | 165.4 | 144.6 | 175.8 | 147.7 | top, guide |  |
| 19 | Blackmaw Chain Belt (280067) | 204.2 |  |  |  | 204.2 | 207.4 | 212.0 | 172.1 | 147.5 | 176.1 | 125.2 | top |  |
| 20 | Primeval Beast Girdle (278393) | 209.6 |  |  |  | 209.6 | 211.1 | 210.8 | 154.6 | 136.0 | 174.9 | 140.6 | top |  |
| 21 | Waistband of Ala'ro (278320) | 201.4 |  |  |  | 201.4 | 204.6 | 163.6 | 159.9 | 146.6 | 173.5 | 153.4 | top |  |
| 23 | Frost Giant Belt (279517) | 197.5 |  |  |  | 197.5 | 198.4 | 204.1 | 154.7 | 137.5 | 169.4 | 154.3 | top |  |
| 25 | Wildkeeper's Cord (278204) | 196.0 |  |  |  | 196.0 | 200.4 | 139.0 | 163.3 | 153.0 | 175.5 | 154.4 | top |  |
| 33 | Omokk's Girth Restrainer (13959) | 179.1 |  |  |  | 179.1 | 179.5 | 188.0 | 142.5 | 130.4 | 153.1 | 135.2 | guide |  |
| 34 | Bloodmail Belt (14614) | 168.9 |  |  | 11.0 | 179.9 | 182.7 | 187.7 | 152.2 | 134.5 | 158.6 | 131.4 | set partner |  |
| 36 | Imperial Plate Belt (12424) | 145.9 |  |  | 37.1 | 183.0 | 183.6 | 186.6 | 147.7 | 135.2 | 158.6 | 146.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 38 | Marksman's Girdle (22232) | 178.3 |  |  |  | 178.3 | 185.6 | 145.4 | 168.7 | 148.3 | 170.8 | 128.7 | top |  |
| 42 | Lightforge Belt (16723) | 174.6 |  |  | 3.6 | 178.2 | 180.3 | 161.4 | 142.3 | 128.2 | 154.8 | 139.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Girdle of Extracted Answers (276742) | 171.8 |  |  |  | 171.8 | 172.4 | 175.7 | 128.8 | 114.3 | 141.6 | 127.5 | guide |  |
| 53 | Defiler's Chain Girdle (20150) | 148.8 |  |  | 14.6 | 163.4 | 163.4 | 170.4 | 135.2 | 128.4 | 142.1 | 127.9 | set partner |  |
| 56 | Blessed Plate Belt (250592) | 132.4 |  |  | 30.8 | 163.2 | 163.9 | 167.2 | 134.5 | 122.5 | 144.4 | 134.3 | set partner |  |
| 72 | Shadowcraft Belt (16713) | 138.9 |  |  | 11.0 | 149.9 | 152.8 | 157.8 | 131.3 | 116.1 | 134.4 | 107.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Defiler's Leather Girdle (20190) | 122.8 |  |  | 14.6 | 137.4 | 137.3 | 144.2 | 116.8 | 112.3 | 121.7 | 109.8 | set partner |  |
| 94 | Beaststalker's Belt (16680) | 127.2 |  |  | 11.0 | 138.2 | 140.5 | 143.7 | 118.0 | 103.6 | 122.6 | 100.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Cord of Elements (16673) | 97.0 |  |  | 3.6 | 100.6 | 100.9 | 102.5 | 78.2 | 68.3 | 84.4 | 77.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Wildheart Belt (16716) | 66.0 |  |  | 12.1 | 78.2 | 78.3 | 78.7 | 58.8 | 53.5 | 63.7 | 57.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Dreadmist Belt (16702) | 62.2 |  |  | 3.6 | 65.9 | 65.9 | 66.5 | 47.9 | 42.8 | 51.8 | 46.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Magister's Belt (16685) | 42.7 |  |  | 3.6 | 46.3 | 46.3 | 46.5 | 34.2 | 30.2 | 36.7 | 33.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 211 | Devout Belt (16696) | 30.9 |  |  | 3.6 | 34.5 | 34.6 | 34.8 | 25.6 | 23.1 | 27.9 | 25.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (41 of 2133 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Legplates of Glory (280901) | 437.2 |  |  | 14.2 | 451.3 | 458.5 | 424.5 | 374.4 | 334.5 | 397.5 | 340.8 | top, guide: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Legguards of Heroism (226868) | 427.0 |  |  | 17.1 | 444.1 | 445.8 | 448.6 | 335.6 | 297.5 | 376.4 | 330.1 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Outrider's Plate Legguards (22651) | 420.3 |  |  |  | 420.3 | 424.1 | 395.2 | 338.2 | 309.9 | 365.1 | 324.8 | top |  |
| 4 | Legguards of Glory (280907) | 383.7 |  |  | 21.6 | 405.2 | 408.7 | 417.6 | 331.4 | 289.7 | 362.6 | 291.2 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 5 | Talusguard Legplates (278920) | 392.8 |  |  |  | 392.8 | 394.2 | 412.7 | 295.0 | 267.7 | 350.2 | 283.8 | top |  |
| 6 | Azerothium Legplates (279265) | 398.0 |  |  |  | 398.0 | 402.8 | 411.2 | 317.9 | 277.8 | 338.9 | 285.6 | top, guide |  |
| 7 | Mortal King Legguards (278486) | 393.8 |  |  |  | 393.8 | 397.5 | 410.9 | 317.8 | 283.1 | 337.6 | 285.9 | top |  |
| 8 | Legplates of Glory (273944) | 402.8 |  |  |  | 402.8 | 409.4 | 378.9 | 331.8 | 294.9 | 353.0 | 300.5 | top |  |
| 9 | Legplates of Valor (16732) | 377.8 |  |  | 12.9 | 390.7 | 393.8 | 399.3 | 308.1 | 269.9 | 334.9 | 295.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Greatbear Legguards (278958) | 382.9 |  |  |  | 382.9 | 391.1 | 381.8 | 333.0 | 297.0 | 344.8 | 283.5 | top |  |
| 11 | Outrider's Chain Leggings (22673) | 361.0 |  |  |  | 361.0 | 370.8 | 338.5 | 321.3 | 285.2 | 327.3 | 249.7 | top |  |
| 12 | Legguards of Glory (273948) | 356.9 |  |  |  | 356.9 | 360.1 | 368.7 | 288.4 | 249.0 | 316.5 | 251.8 | top |  |
| 13 | Cloudkeeper Legplates (14554) | 356.2 |  |  |  | 356.2 | 361.3 | 368.2 | 288.6 | 250.5 | 305.8 | 253.5 | top |  |
| 14 | Legplates of Vigilance (22328) | 360.7 |  |  |  | 360.7 | 366.3 | 324.3 | 285.6 | 257.8 | 320.5 | 252.6 | top, guide |  |
| 15 | Legguards of the Last Stand (278267) | 346.9 |  |  |  | 346.9 | 348.1 | 360.2 | 248.5 | 224.5 | 301.5 | 234.4 | top |  |
| 16 | Titanic Leggings (22385) | 339.2 |  |  |  | 339.2 | 345.8 | 273.4 | 300.1 | 279.5 | 320.0 | 284.5 | top, guide |  |
| 17 | Legplates of Heroism (226859) | 314.7 |  |  | 17.1 | 331.9 | 335.5 | 343.1 | 271.2 | 239.4 | 289.0 | 250.2 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 18 | Warmaster Legguards (12935) | 331.8 |  |  |  | 331.8 | 332.4 | 340.8 | 263.7 | 227.2 | 281.1 | 220.6 | top |  |
| 19 | Nightsaber Leggings (279488) | 327.0 |  |  |  | 327.0 | 335.3 | 298.9 | 279.7 | 248.4 | 289.1 | 227.2 | top |  |
| 20 | Handcrafted Mastersmith Leggings (13498) | 321.2 |  |  |  | 321.2 | 326.3 | 312.6 | 268.6 | 236.7 | 278.4 | 260.8 | top, guide |  |
| 21 | Outrider's Leather Pants (22740) | 306.9 |  |  |  | 306.9 | 312.3 | 322.7 | 256.9 | 226.9 | 263.2 | 200.8 | top |  |
| 22 | Wraithplate Leggings (18690) | 317.1 |  |  |  | 317.1 | 319.3 | 321.8 | 242.7 | 201.2 | 263.1 | 218.9 | top |  |
| 24 | Enchanted Thorium Leggings (12619) | 313.3 |  |  |  | 313.3 | 315.5 | 320.6 | 241.3 | 214.8 | 269.4 | 225.8 | top |  |
| 26 | Legplates of Reinforced Crystal (280024) | 302.7 |  |  |  | 302.7 | 303.5 | 313.2 | 232.2 | 209.6 | 252.2 | 223.6 | guide |  |
| 27 | Deathbone Legguards (14623) | 282.9 |  |  | 25.0 | 307.8 | 310.4 | 309.8 | 237.0 | 212.0 | 266.5 | 212.3 | set partner |  |
| 36 | Imperial Plate Leggings (12429) | 245.0 |  |  | 37.1 | 282.1 | 283.2 | 287.3 | 221.6 | 200.0 | 240.1 | 220.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 37 | Lightforge Legplates (16728) | 274.0 |  |  | 3.6 | 277.6 | 280.5 | 285.8 | 221.0 | 193.3 | 237.4 | 204.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Blessed Plate Leggings (250591) | 230.0 |  |  | 30.8 | 260.9 | 261.8 | 263.1 | 198.5 | 177.9 | 216.2 | 196.5 | set partner |  |
| 48 | Savage Gladiator Leggings (11728) | 251.0 |  |  |  | 251.0 | 255.1 | 261.1 | 206.3 | 179.7 | 216.0 | 174.6 | unvalued: set not in the sim |  |
| 61 | Krol'dok Warplate Legplates (287013) | 243.6 |  |  |  | 243.6 | 245.4 | 247.6 | 184.4 | 163.9 | 207.5 | 168.8 | unvalued: set not in the sim |  |
| 63 | Bloodmail Legguards (14612) | 226.1 |  |  | 11.0 | 237.1 | 240.1 | 245.9 | 194.5 | 171.8 | 205.3 | 173.2 | set partner |  |
| 77 | Beaststalker's Pants (16678) | 208.9 |  |  | 11.0 | 219.9 | 225.5 | 229.4 | 194.1 | 166.3 | 197.5 | 150.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Blademaster Leggings (12963) | 211.3 |  |  |  | 211.3 | 213.1 | 182.0 | 194.2 | 181.3 | 198.4 | 148.5 | guide |  |
| 90 | Shadowcraft Pants (16709) | 191.8 |  |  | 11.0 | 202.7 | 207.8 | 211.6 | 176.4 | 152.3 | 178.5 | 133.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Defias Enforcer's Legguards (276746) | 188.1 |  |  |  | 188.1 | 194.7 | 158.8 | 172.9 | 147.8 | 179.1 | 136.7 | unvalued: set not in the sim |  |
| 157 | Wildheart Kilt (16719) | 129.7 |  |  | 12.1 | 141.8 | 142.2 | 146.4 | 111.3 | 101.7 | 120.4 | 110.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Magister's Leggings (16687) | 127.0 |  |  | 3.6 | 130.6 | 133.2 | 96.6 | 108.5 | 101.7 | 116.5 | 103.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Stormshroud Pants (15057) | 115.7 |  |  | 0.6 | 116.2 | 115.3 | 127.9 | 103.9 | 99.5 | 103.9 | 73.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 185 | Kilt of Elements (16668) | 114.5 |  |  | 3.6 | 118.1 | 118.5 | 117.0 | 85.9 | 73.1 | 94.1 | 84.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 201 | Dreadmist Leggings (16699) | 92.3 |  |  | 3.6 | 95.9 | 96.1 | 97.2 | 69.0 | 62.4 | 75.6 | 67.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 216 | Devout Skirt (16694) | 77.2 |  |  | 3.6 | 80.8 | 80.9 | 81.7 | 58.2 | 52.5 | 63.8 | 57.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (42 of 1785 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sabatons of Glory (280906) | 358.0 |  |  | 21.6 | 379.6 | 384.7 | 373.1 | 311.9 | 279.1 | 332.2 | 288.8 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled | yes |
| 2 | Earthshaker Sabatons (278961) | 344.8 |  |  |  | 344.8 | 349.5 | 336.4 | 279.9 | 244.0 | 292.8 | 272.2 | top |  |
| 3 | Sabatons of Heroism (226871) | 313.3 |  |  | 17.1 | 330.4 | 333.7 | 308.1 | 260.3 | 236.5 | 284.5 | 249.5 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Sabatons of Glory (273951) | 325.3 |  |  |  | 325.3 | 329.8 | 319.8 | 263.2 | 233.3 | 281.9 | 242.6 | top |  |
| 5 | Battleboots of Heroism (226857) | 305.6 |  |  | 17.1 | 322.7 | 326.5 | 290.0 | 262.3 | 239.8 | 283.6 | 256.1 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Greaves of Glory (280900) | 263.8 |  |  | 14.2 | 278.0 | 278.6 | 289.3 | 222.1 | 202.8 | 238.8 | 214.4 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 7 | Monolith Sabatons (278439) | 278.9 |  |  |  | 278.9 | 281.2 | 286.5 | 219.5 | 196.1 | 246.0 | 201.3 | top |  |
| 8 | Rootbreaker Boots (278214) | 272.5 |  |  |  | 272.5 | 275.9 | 281.1 | 219.8 | 190.9 | 233.8 | 196.9 | top |  |
| 9 | Ashleaf Treads (278409) | 274.4 |  |  |  | 274.4 | 278.7 | 239.4 | 227.2 | 211.5 | 248.9 | 208.2 | top |  |
| 10 | Boots of Emerald Lightning (278444) | 270.2 |  |  |  | 270.2 | 277.6 | 238.4 | 233.2 | 206.1 | 242.0 | 191.7 | top |  |
| 11 | Pulsewalker Boots (278919) | 252.5 |  |  |  | 252.5 | 257.2 | 265.8 | 214.3 | 188.4 | 218.9 | 165.8 | top |  |
| 12 | Boots of Valor (16734) | 242.0 |  |  | 12.9 | 254.9 | 256.9 | 259.8 | 197.3 | 174.8 | 214.3 | 183.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Depleted Thorium Sabatons (279263) | 255.0 |  |  |  | 255.0 | 256.0 | 259.5 | 190.0 | 167.9 | 209.2 | 188.2 | top |  |
| 14 | Defiler's Plate Greaves (20208) | 237.4 |  |  | 14.6 | 252.0 | 255.2 | 259.5 | 205.8 | 180.4 | 218.1 | 184.8 | top |  |
| 15 | Ribsteel Footguards (13259) | 252.1 |  |  |  | 252.1 | 254.8 | 258.4 | 196.4 | 171.1 | 210.7 | 177.9 | top, guide |  |
| 16 | Greaves of Glory (273947) | 241.2 |  |  |  | 241.2 | 241.7 | 251.9 | 190.7 | 173.3 | 205.8 | 183.2 | top |  |
| 17 | Grimy Metal Boots (18521) | 239.0 |  |  |  | 239.0 | 239.7 | 244.6 | 187.6 | 163.4 | 202.9 | 169.8 | top, guide |  |
| 18 | Summitrider Footpads (278274) | 237.8 |  |  |  | 237.8 | 243.1 | 169.5 | 197.8 | 185.2 | 212.6 | 187.1 | top |  |
| 19 | Boots of Hidden Tracks (278503) | 232.2 |  |  |  | 232.2 | 236.3 | 240.6 | 187.4 | 162.9 | 194.7 | 151.5 | top |  |
| 20 | Master Cannoneer Boots (13381) | 226.1 |  |  |  | 226.1 | 225.7 | 240.3 | 159.5 | 145.8 | 197.2 | 163.9 | top |  |
| 21 | Sapphiron's Scale Boots (13070) | 228.0 |  |  |  | 228.0 | 230.6 | 234.9 | 180.9 | 157.8 | 193.7 | 164.6 | top, guide |  |
| 23 | Stillwater Striders (278930) | 216.8 |  |  |  | 216.8 | 221.3 | 230.7 | 188.7 | 167.2 | 190.2 | 140.4 | top |  |
| 24 | Shalehusk Boots (11787) | 228.1 |  |  |  | 228.1 | 228.4 | 229.8 | 172.9 | 148.2 | 186.5 | 145.6 | top |  |
| 26 | Deathbone Sabatons (14621) | 198.8 |  |  | 25.0 | 223.8 | 225.8 | 224.8 | 175.0 | 156.8 | 196.5 | 156.4 | set partner |  |
| 27 | Bloodmail Boots (14616) | 209.8 |  |  | 11.0 | 220.8 | 225.7 | 187.3 | 191.4 | 174.2 | 201.7 | 172.5 | top |  |
| 31 | Furbolg Berserker's Boots (287033) | 217.7 |  |  |  | 217.7 | 222.5 | 206.3 | 191.4 | 167.4 | 193.7 | 184.6 | top, guide |  |
| 34 | Imperial Plate Boots (12426) | 176.9 |  |  | 37.1 | 214.0 | 214.8 | 217.6 | 170.4 | 154.5 | 183.8 | 169.4 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 35 | Lightforge Boots (16725) | 210.5 |  |  | 3.6 | 214.1 | 214.9 | 217.5 | 159.2 | 140.7 | 175.2 | 157.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Defiler's Chain Greaves (20154) | 190.8 |  |  | 14.6 | 205.3 | 208.7 | 210.7 | 167.3 | 145.9 | 174.5 | 140.5 | set partner |  |
| 47 | Savage Gladiator Greaves (11731) | 190.2 |  |  |  | 190.2 | 193.6 | 198.1 | 158.0 | 137.2 | 164.7 | 131.8 | unvalued: set not in the sim |  |
| 49 | Defiler's Leather Boots (20186) | 176.2 |  |  | 14.6 | 190.7 | 193.4 | 196.2 | 157.2 | 139.8 | 163.8 | 135.7 | set partner |  |
| 52 | Beaststalker's Boots (16675) | 175.0 |  |  | 11.0 | 185.9 | 190.4 | 192.6 | 160.1 | 137.3 | 163.3 | 123.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Windreaver Greaves (13967) | 185.5 |  |  |  | 185.5 | 192.6 | 152.1 | 172.6 | 151.6 | 175.9 | 134.2 | guide |  |
| 75 | Shadowcraft Boots (16711) | 161.9 |  |  | 11.0 | 172.9 | 178.0 | 168.4 | 155.6 | 136.1 | 157.1 | 118.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Blessed Plate Boots (250587) | 143.6 |  |  | 30.8 | 174.4 | 175.1 | 177.8 | 141.0 | 127.9 | 151.9 | 140.5 | set partner |  |
| 146 | Defias Enforcer's Prowlers (287021) | 125.6 |  |  |  | 125.6 | 125.8 | 128.2 | 95.3 | 87.6 | 103.2 | 94.1 | unvalued: set not in the sim |  |
| 183 | Dreadmist Sandals (16704) | 97.0 |  |  | 3.6 | 100.7 | 100.8 | 102.2 | 72.0 | 65.4 | 78.9 | 70.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Boots of Elements (16670) | 91.8 |  |  | 3.6 | 95.4 | 97.6 | 97.5 | 80.6 | 68.0 | 83.7 | 65.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Wildheart Boots (16715) | 76.1 |  |  | 12.1 | 88.2 | 88.4 | 88.7 | 65.9 | 59.7 | 71.6 | 64.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 222 | Devout Sandals (16691) | 57.7 |  |  | 3.6 | 61.3 | 61.4 | 62.0 | 44.3 | 40.1 | 48.5 | 43.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 223 | Stormcloth Boots (10039) | 60.2 |  |  |  | 60.2 | 60.3 | 61.1 | 42.6 | 38.4 | 46.9 | 41.7 | unvalued: set not in the sim |  |
| 229 | Magister's Boots (16682) | 49.1 |  |  | 3.6 | 52.7 | 52.8 | 53.3 | 38.6 | 34.9 | 42.2 | 37.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (33 of 831 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Vigilance (275984) | 200.2 |  |  |  | 200.2 | 205.0 | 188.2 | 173.5 | 156.2 | 178.0 | 151.1 | top, guide | yes |
| 2 | Gloomrunner's Ring (278426) | 191.9 |  |  |  | 191.9 | 198.6 | 139.1 | 176.1 | 162.2 | 181.4 | 146.1 | top | yes |
| 3 | Watcher's Signet of Vigilance (275980) | 190.6 |  |  |  | 190.6 | 195.4 | 178.4 | 166.8 | 150.1 | 170.7 | 144.6 | top |  |
| 4 | Band of the Better Half (284716) | 182.5 |  |  |  | 182.5 | 187.3 | 170.8 | 170.3 | 153.4 | 165.6 | 161.6 | top, unvalued: set not in the sim |  |
| 5 | Tracker's Signet of Vigilance (275975) | 176.9 |  |  |  | 176.9 | 181.5 | 164.2 | 156.3 | 140.4 | 158.6 | 135.9 | top |  |
| 6 | Nordrassil's Ward (279518) | 155.8 |  |  |  | 155.8 | 156.9 | 161.1 | 121.6 | 111.4 | 137.0 | 106.5 | top |  |
| 7 | Initiate's Signet of Vigilance (275971) | 153.5 |  |  |  | 153.5 | 158.0 | 140.3 | 139.0 | 124.5 | 139.2 | 120.8 | top |  |
| 8 | Warden's Signet of Ferocity (275981) | 151.7 |  |  |  | 151.7 | 154.6 | 116.0 | 132.0 | 126.6 | 139.7 | 126.5 | top |  |
| 9 | Cutthroat's Signet (272408) | 143.7 |  |  |  | 143.7 | 149.2 | 110.2 | 135.0 | 122.6 | 137.1 | 106.2 | top, current |  |
| 10 | Watcher's Signet of Ferocity (275976) | 143.5 |  |  |  | 143.5 | 146.3 | 107.4 | 125.2 | 120.2 | 132.5 | 119.7 | top |  |
| 11 | Ring of Root and Star (278506) | 136.8 |  |  |  | 136.8 | 138.8 | 144.7 | 114.9 | 104.1 | 122.9 | 95.4 | top |  |
| 12 | Band of the Bound Wyrm (278395) | 141.3 |  |  |  | 141.3 | 144.6 | 96.3 | 120.2 | 114.2 | 128.3 | 113.2 | top |  |
| 13 | Don Julio's Band (19325) | 137.8 |  |  |  | 137.8 | 140.2 | 105.8 | 124.2 | 122.2 | 129.2 | 112.2 | top, current |  |
| 14 | Myrmidon's Signet (2246) | 129.7 |  |  |  | 129.7 | 131.1 | 137.0 | 106.1 | 95.7 | 111.3 | 93.3 | top, guide |  |
| 15 | Tracker's Signet of Ferocity (275972) | 128.8 |  |  |  | 128.8 | 131.6 | 92.2 | 113.4 | 108.9 | 120.0 | 108.0 | top |  |
| 16 | Initiate's Signet of Ferocity (275968) | 120.6 |  |  |  | 120.6 | 123.4 | 83.7 | 106.6 | 102.5 | 112.9 | 101.3 | top |  |
| 17 | Ring of Violet Diamonds (278921) | 117.9 |  |  |  | 117.9 | 121.9 | 107.9 | 119.7 | 107.9 | 113.2 | 113.3 | top |  |
| 18 | Naglering (11669) | 83.2 | 33.6 |  |  | 116.8 | 117.5 | 118.4 | 96.6 | 90.8 | 105.5 | 87.1 | top |  |
| 19 | Venomvessel Ring (280015) | 113.8 |  |  |  | 113.8 | 116.9 | 72.2 | 98.5 | 93.9 | 105.1 | 92.3 | top, guide |  |
| 20 | Basaltus' Seal (278269) | 111.4 |  |  |  | 111.4 | 112.1 | 114.3 | 83.4 | 76.8 | 94.5 | 71.5 | top |  |
| 21 | Band of Flesh (13373) | 109.6 |  |  |  | 109.6 | 110.3 | 113.8 | 84.1 | 75.9 | 90.2 | 77.9 | top, guide |  |
| 22 | Ezra's Seal of Authenticity (276396) | 108.2 |  |  |  | 108.2 | 108.4 | 113.7 | 87.9 | 80.5 | 95.2 | 73.4 | top, guide |  |
| 23 | Sawyer Family Seal (276333) | 113.6 |  |  |  | 113.6 | 113.4 | 113.5 | 80.1 | 70.4 | 91.4 | 85.1 | top |  |
| 24 | Ring of Last Light (278311) | 102.0 |  |  |  | 102.0 | 101.8 | 112.8 | 87.8 | 85.6 | 91.5 | 80.8 | top |  |
| 25 | Legionnaire's Band (19510) | 102.9 |  |  |  | 102.9 | 105.1 | 111.0 | 93.0 | 82.6 | 94.5 | 74.4 | top |  |
| 26 | Nighthunt Signet (278547) | 103.4 |  |  |  | 103.4 | 105.1 | 109.5 | 89.7 | 78.6 | 91.2 | 73.4 | top |  |
| 29 | Blackstone Ring (17713) | 101.4 |  |  |  | 101.4 | 104.2 | 64.1 | 93.3 | 90.2 | 98.2 | 88.3 | top, guide |  |
| 36 | Band of the Ogre King (18522) | 91.9 |  |  |  | 91.9 | 92.1 | 97.6 | 73.0 | 67.9 | 78.8 | 72.4 | guide |  |
| 37 | Tarnished Elven Ring (18500) | 91.1 |  |  |  | 91.1 | 95.9 | 55.5 | 93.4 | 85.8 | 93.7 | 71.9 | top |  |
| 39 | Rune Band of Wizardry (22339) | 91.6 |  |  |  | 91.6 | 94.4 | 53.6 | 82.0 | 78.6 | 87.0 | 76.7 | guide |  |
| 52 | Painweaver Band (13098) | 75.8 |  |  |  | 75.8 | 75.4 | 82.4 | 63.1 | 62.6 | 65.0 | 55.8 | guide |  |
| 89 | Signet of the Soulless Rider (284102) | 57.4 |  |  |  | 57.4 | 58.9 | 42.3 | 57.6 | 55.6 | 60.5 | 55.8 | unvalued: set not in the sim |  |
| 157 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (61 of 116 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Adaptive Combat Assistant (272437) | 88.5 | 120.3 |  |  | 208.8 | 213.0 | 192.0 | 210.9 | 199.7 | 201.8 | 203.2 | top, current | yes |
| 2 | Royal Seal of Eldre'Thalas (18466) | 151.6 |  |  |  | 151.6 | 151.0 | 148.9 | 107.7 | 92.0 | 125.1 | 119.9 | top, current | yes |
| 3 | Onyxia Blood Talisman (18406) | 114.5 |  |  |  | 114.5 | 115.8 | 126.7 | 101.1 | 75.9 | 114.6 | 72.8 | top |  |
| 4 | Darkmoon Card: Heroism (19287) | 0.0 | 96.9 |  |  | 96.9 | 96.9 | 96.9 | 96.9 | 96.9 | 96.9 | 96.9 | top |  |
| 5 | Seed of Eternity (278208) | 89.8 |  |  |  | 89.8 | 91.0 | 92.6 | 72.1 | 66.8 | 84.1 | 54.1 | top |  |
| 6 | Frostwolf Insignia Rank 6 (17909) | 76.2 |  |  |  | 76.2 | 75.4 | 80.1 | 68.6 | 59.4 | 67.8 | 34.1 | top, unvalued: unmodelled use |  |
| 7 | Prism of Duality (278304) | 66.7 |  |  |  | 66.7 | 70.0 | 20.0 | 67.4 | 65.8 | 70.5 | 61.7 | top |  |
| 8 | Heart of Wyrmthalak (22321) | 23.2 | 37.8 |  |  | 61.0 | 60.8 | 64.0 | 53.1 | 47.3 | 57.4 | 54.8 | top, guide |  |
| 9 | Defender's Grip Stabilizer (272440) | 54.4 |  |  |  | 54.4 | 56.0 | 56.8 | 50.3 | 47.2 | 61.5 | 28.0 | top, guide |  |
| 10 | Smolderweb's Eye (13213) | 55.7 |  |  |  | 55.7 | 58.5 | 16.7 | 56.3 | 54.8 | 58.8 | 51.5 | top, guide |  |
| 11 | Defiler's Talisman (20072) | 57.5 |  |  |  | 57.5 | 57.5 | 58.7 | 40.1 | 36.7 | 44.1 | 39.0 | top, unvalued: unmodelled use |  |
| 12 | Shen'dralar Relic (277559) | 55.9 |  |  |  | 55.9 | 55.7 | 58.1 | 38.6 | 32.6 | 43.6 | 38.6 | top |  |
| 13 | Relentless Raider's Seal (272060) | 55.2 |  |  |  | 55.2 | 55.1 | 57.0 | 38.3 | 33.5 | 42.8 | 37.8 | top |  |
| 14 | Rune of the Guard Captain (19120) | 50.8 |  |  |  | 50.8 | 52.8 | 24.4 | 51.2 | 50.3 | 53.3 | 48.1 | top, guide |  |
| 15 | Defiler's Talisman (21115) | 47.9 |  |  |  | 47.9 | 47.9 | 48.9 | 33.4 | 30.6 | 36.7 | 32.5 | top, unvalued: unmodelled use |  |
| 16 | Darkspear Voodoo Seal (272061) | 47.9 |  |  |  | 47.9 | 47.9 | 48.9 | 33.4 | 30.6 | 36.7 | 32.5 | top |  |
| 17 | Scalding Flamehoof (280074) | 41.9 |  |  |  | 41.9 | 42.7 | 44.8 | 36.7 | 32.6 | 37.6 | 29.8 | top, guide |  |
| 18 | Guardian Talisman (1490) | 43.2 |  |  |  | 43.2 | 43.1 | 44.0 | 30.1 | 27.5 | 33.1 | 29.3 | top |  |
| 19 | Smotts' Compass (4130) | 38.1 |  |  |  | 38.1 | 37.7 | 40.0 | 34.3 | 29.7 | 33.9 | 17.1 | guide |  |
| 20 | Mark of Tyranny (13966) | 38.1 |  |  |  | 38.1 | 37.7 | 40.0 | 34.3 | 29.7 | 33.9 | 17.1 | top, guide |  |
| 21 | Frostwolf Insignia Rank 3 (17906) | 38.1 |  |  |  | 38.1 | 37.7 | 40.0 | 34.3 | 29.7 | 33.9 | 17.1 | top, unvalued: unmodelled use |  |
| 22 | Frostwolf Insignia Rank 4 (17907) | 38.1 |  |  |  | 38.1 | 37.7 | 40.0 | 34.3 | 29.7 | 33.9 | 17.1 | top, unvalued: unmodelled use |  |
| 23 | Frostwolf Insignia Rank 5 (17908) | 38.1 |  |  |  | 38.1 | 37.7 | 40.0 | 34.3 | 29.7 | 33.9 | 17.1 | top, unvalued: unmodelled use |  |
| 24 | Arena Grand Master (19024) | 38.1 |  |  |  | 38.1 | 37.7 | 40.0 | 34.3 | 29.7 | 33.9 | 17.1 | top, guide: unmodelled use |  |
| 25 | The Lion Horn of Stormwind (14557) | 33.5 |  |  |  | 33.5 | 34.5 | 34.9 | 31.0 | 29.0 | 37.9 | 17.2 | top, guide |  |
| 26 | Hyper-Radiant Flame Reflector (18638) | 32.1 |  |  |  | 32.1 | 31.8 | 36.3 | 21.2 | 13.1 | 27.1 | 23.5 | unvalued: unmodelled use |  |
| 28 | Behemoth Bones (280065) | 29.0 |  |  |  | 29.0 | 29.1 | 30.8 | 29.0 | 29.0 | 29.5 | 29.5 | top, guide |  |
| 31 | Cannonball Runner (13382) | 27.8 |  |  |  | 27.8 | 29.2 | 8.3 | 28.1 | 27.4 | 29.4 | 25.7 | guide: unmodelled use |  |
| 34 | Force of Will (11810) | 16.7 | 9.1 |  |  | 25.8 | 26.3 | 26.5 | 24.5 | 23.6 | 28.0 | 17.7 | guide |  |
| 35 | Blackhand's Breadth (13965) | 22.4 |  |  |  | 22.4 | 22.0 | 27.5 | 22.7 | 24.8 | 21.5 | 16.1 | guide |  |
| 36 | Counterattack Lodestone (18537) | 25.6 |  |  |  | 25.6 | 25.7 | 27.2 | 25.6 | 25.6 | 26.0 | 26.1 | top, guide |  |
| 39 | Hand of Justice (11815) | 10.2 | 14.0 |  |  | 24.3 | 24.3 | 24.9 | 24.3 | 24.3 | 24.4 | 24.4 | guide |  |
| 40 | Darkmoon Card: Maelstrom (19289) | 0.0 | 24.7 |  |  | 24.7 | 24.7 | 24.7 | 24.7 | 24.7 | 24.7 | 24.7 | guide |  |
| 42 | Glimmering Mithril Insignia (10418) | 23.8 |  |  |  | 23.8 | 24.0 | 23.4 | 17.0 | 14.1 | 19.1 | 16.9 | unvalued: unmodelled use |  |
| 52 | Infernal Lasso (219345) | 1.5 |  |  |  | 1.5 | 1.5 | 1.6 | 1.5 | 1.5 | 1.5 | 1.5 | unvalued: unmodelled use |  |
| 61 | Heart of Noxxion (17744) | 0.4 |  |  |  | 0.4 | 0.3 | 0.0 | 0.4 | 0.0 | 0.0 | 0.2 | unvalued: unmodelled use |  |
| 63 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (51 of 756 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Alcor's Sunrazor (14555) | 17.8 | 26.2 |  |  | 44.1 | 43.9 | 46.4 | 38.0 | 33.5 | 41.2 | 39.3 | top, current | yes |
| 2 | Secare'alas, Edge of Shattering Skies (278461) | 93.9 |  | -56.5 |  | 37.4 | 40.2 | -0.7 | 26.4 | 22.8 | 31.6 | 20.9 | top |  |
| 3 | Scarlet Kris (5267) | 83.5 |  | -64.7 |  | 18.9 | 20.8 | 23.1 | 6.0 | -3.2 | 7.0 | -11.6 | top |  |
| 4 | Greenhammer (279261) | 141.5 |  | -153.0 |  | -11.4 | -7.1 | -46.5 | -27.0 | -36.7 | -22.2 | -46.1 | top, guide |  |
| 5 | Dark Whisper Blade (20720) | 32.4 |  | -43.8 |  | -11.4 | -11.4 | -10.6 | -20.2 | -22.0 | -18.2 | -20.7 | top |  |
| 6 | Pip's Skinner (12709) | 17.1 |  | -30.0 |  | -12.9 | -12.9 | -11.9 | -12.9 | -12.9 | -12.6 | -12.6 | top |  |
| 7 | Scout's Blade (19542) | 70.2 |  | -87.6 |  | -17.3 | -14.8 | -12.6 | -22.5 | -32.1 | -23.8 | -44.6 | top |  |
| 8 | Bone Slicing Hatchet (18737) | 70.2 |  | -91.7 |  | -21.4 | -18.9 | -16.7 | -26.5 | -36.2 | -27.8 | -48.7 | top |  |
| 9 | Bonescraper (13368) | 25.6 |  | -45.5 |  | -19.8 | -19.8 | -18.3 | -19.9 | -19.9 | -19.5 | -19.4 | top |  |
| 10 | Dire Nail of the Bear (10828, suffix 1198) | 53.2 |  | -86.2 |  | -33.0 | -32.9 | -30.0 | -44.6 | -47.6 | -41.2 | -45.1 | top |  |
| 10 | Dire Nail of the Monkey (10828, suffix 604) | 63.3 |  | -86.2 |  | -22.9 | -21.6 | -19.9 | -33.4 | -40.1 | -32.3 | -45.8 | top |  |
| 10 | Dire Nail of the Monkey (10828, suffix 603) | 62.0 |  | -86.2 |  | -24.1 | -22.6 | -20.9 | -33.0 | -40.0 | -32.5 | -47.0 | top |  |
| 11 | Stormwraith's Talon (278220) | 104.5 |  | -134.9 |  | -30.5 | -29.5 | -24.5 | -51.1 | -58.1 | -48.1 | -65.8 | top |  |
| 12 | Quel'Serrar (18348) | 52.7 | 35.6 | -115.8 |  | -27.4 | -27.4 | -26.4 | -43.4 | -46.6 | -39.8 | -44.4 | top, guide |  |
| 13 | Lefty's Brass Knuckle (22317) | 59.6 |  | -96.4 |  | -36.7 | -34.3 | -30.4 | -34.8 | -43.2 | -36.7 | -54.6 | top |  |
| 14 | Frightalon (14024) | 17.1 |  | -48.7 |  | -31.7 | -31.6 | -30.6 | -31.7 | -31.7 | -31.4 | -31.4 | top |  |
| 15 | Blade of the New Moon (18372) | 71.9 |  | -108.3 |  | -36.4 | -36.4 | -34.9 | -58.2 | -62.5 | -53.2 | -59.5 | top |  |
| 16 | Well Balanced Axe (18347) | 82.3 |  | -122.1 |  | -39.8 | -37.7 | -35.4 | -51.1 | -60.6 | -50.6 | -70.3 | top |  |
| 17 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 66.3 |  | -106.3 |  | -40.0 | -39.6 | -37.0 | -54.0 | -57.8 | -47.9 | -59.8 | top |  |
| 17 | Bloodstrike Dagger of the Monkey (15247, suffix 605) | 66.8 |  | -106.3 |  | -39.5 | -37.9 | -36.1 | -49.7 | -57.1 | -48.9 | -63.8 | top |  |
| 18 | Tunnelweb Pincer (280085) | 72.8 |  | -115.3 |  | -42.4 | -41.3 | -37.2 | -52.7 | -58.5 | -52.2 | -68.0 | top |  |
| 19 | Tooth of the Matriarch (280021) | 47.0 |  | -89.9 |  | -42.9 | -41.2 | -37.3 | -41.1 | -46.6 | -44.2 | -61.2 | top |  |
| 20 | Dustwallow Dirk (279474) | 69.3 |  | -109.8 |  | -40.5 | -39.4 | -37.6 | -54.0 | -60.7 | -52.1 | -65.0 | top |  |
| 21 | Iceblade Hacker (13952) | 0.0 | 202.1 | -242.2 |  | -40.1 | -40.1 | -40.1 | -40.1 | -40.1 | -40.1 | -40.1 | top, guide |  |
| 22 | Blood Talon (12795) | 0.0 | 24.4 | -66.6 |  | -42.2 | -42.2 | -42.2 | -42.2 | -42.2 | -42.2 | -42.2 | top |  |
| 23 | Flurry Axe (871) | 0.0 | 70.6 | -113.4 |  | -42.9 | -42.9 | -42.9 | -42.9 | -42.9 | -42.9 | -42.9 | top |  |
| 24 | King Mosh's Tooth (286613) | 50.2 |  | -98.7 |  | -48.5 | -46.3 | -44.3 | -46.7 | -53.6 | -49.0 | -64.9 | top |  |
| 25 | Felstriker (12590) | 0.0 | 32.3 | -79.3 |  | -47.1 | -47.1 | -47.1 | -47.1 | -47.1 | -47.1 | -47.1 | top, guide |  |
| 28 | Julie's Dagger (6660) | 0.0 |  | -50.9 |  | -50.9 | -50.9 | -50.9 | -50.9 | -50.9 | -50.9 | -50.9 | top, unvalued: unmodelled chance on hit |  |
| 31 | Darrowspike (13984) | 0.0 | 32.1 | -86.1 |  | -54.0 | -54.0 | -54.0 | -54.0 | -54.0 | -54.0 | -54.0 | top |  |
| 32 | Eskhandar's Right Claw (18203) | 0.0 | 23.0 | -84.5 | 7.3 | -54.3 | -54.3 | -54.3 | -54.3 | -54.3 | -54.3 | -54.3 | top |  |
| 34 | Ironwood Blade (279259) | 130.0 |  | -188.1 |  | -58.1 | -55.2 | -93.2 | -74.9 | -80.4 | -67.4 | -80.4 | guide |  |
| 45 | Mirah's Song (15806) | 51.1 |  | -127.9 |  | -76.9 | -75.0 | -71.2 | -75.4 | -82.0 | -76.5 | -90.1 | guide |  |
| 48 | Scaleguard Scimitar (280022) | 110.7 |  | -188.1 |  | -77.4 | -77.6 | -76.8 | -106.5 | -114.9 | -96.6 | -102.1 | guide |  |
| 58 | Talon of Tor'Rel (280012) | 37.6 |  | -129.0 |  | -91.4 | -91.3 | -90.1 | -98.6 | -100.1 | -96.8 | -98.8 | guide |  |
| 60 | Enchanted Azsharite Felbane Dagger (10697) | 15.4 |  | -111.9 |  | -96.5 | -96.5 | -95.6 | -96.5 | -96.5 | -96.3 | -96.2 | unvalued: unmodelled use |  |
| 81 | Silent Fang (13953) | 0.0 |  | -113.7 |  | -113.7 | -113.7 | -113.7 | -113.7 | -113.7 | -113.7 | -113.7 | unvalued: unmodelled chance on hit |  |
| 96 | Ironfoe (11684) | 0.0 | 87.5 | -221.0 |  | -133.5 | -133.5 | -133.5 | -133.5 | -133.5 | -133.5 | -133.5 | guide |  |
| 98 | Fist of Stone (17733) | 52.7 |  | -187.4 |  | -134.6 | -134.7 | -133.6 | -150.6 | -153.8 | -147.0 | -151.6 | unvalued: unmodelled chance on hit |  |
| 109 | Cinderedge Crescent (280029) | 71.1 |  | -217.7 |  | -146.6 | -146.8 | -142.4 | -161.0 | -162.8 | -158.1 | -165.0 | guide |  |
| 119 | Fist of the Damned (10804) | 8.4 |  | -160.8 |  | -152.5 | -152.2 | -152.1 | -153.1 | -153.6 | -151.4 | -156.5 | unvalued: unmodelled chance on hit |  |
| 125 | Jang'thraze the Protector (9380) | 0.0 |  | -159.7 |  | -159.7 | -159.7 | -159.7 | -159.7 | -159.7 | -159.7 | -159.7 | unvalued: unmodelled use, chance on hit |  |
| 126 | Jang'thraze the Protector (11086) | 0.0 |  | -159.7 |  | -159.7 | -159.7 | -159.7 | -159.7 | -159.7 | -159.7 | -159.7 | unvalued: unmodelled use, chance on hit |  |
| 140 | Hurd Smasher (13198) | 0.0 |  | -167.4 |  | -167.4 | -167.4 | -167.4 | -167.4 | -167.4 | -167.4 | -167.4 | unvalued: unmodelled chance on hit |  |
| 142 | Blade of Senseless Slaughter (284101) | 61.5 |  | -234.7 |  | -173.2 | -172.3 | -168.0 | -179.9 | -184.9 | -177.9 | -186.6 | unvalued: set not in the sim |  |
| 149 | Fist of Stone (17943) | 9.5 |  | -186.1 |  | -176.6 | -176.5 | -176.8 | -179.3 | -180.5 | -178.5 | -179.3 | unvalued: unmodelled chance on hit |  |
| 171 | Krol Blade (2244) | 61.1 |  | -263.2 |  | -202.0 | -202.4 | -194.2 | -208.9 | -208.9 | -207.7 | -215.8 | guide |  |
| 177 | Thrash Blade (17705) | 0.0 | 62.2 | -260.3 |  | -198.1 | -198.1 | -198.1 | -198.1 | -198.1 | -198.1 | -198.1 | guide |  |
| 202 | Dal'Rend's Sacred Charge (12940) | 30.8 |  | -260.7 |  | -229.8 | -230.2 | -223.5 | -229.5 | -227.8 | -230.3 | -236.0 | guide |  |
| 214 | Serenity (12781) | 0.0 |  | -239.7 |  | -239.7 | -239.7 | -239.7 | -239.7 | -239.7 | -239.7 | -239.7 | unvalued: unmodelled chance on hit |  |
| 230 | Demonfork (12621) | 0.0 |  | -270.3 |  | -270.3 | -270.3 | -270.3 | -270.3 | -270.3 | -270.3 | -270.3 | unvalued: unmodelled chance on hit |  |

## offhand (27 of 1097 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Barrow Bastion (278992) | 944.3 |  |  |  | 944.3 | 948.1 | 934.8 | 685.4 | 581.3 | 772.8 | 672.1 | top | yes |
| 2 | The Immovable Object (19321) | 944.6 |  |  |  | 944.6 | 947.5 | 931.5 | 672.7 | 569.3 | 764.7 | 696.4 | top, current |  |
| 3 | Evergreen Shield (279262) | 909.4 |  |  |  | 909.4 | 912.6 | 902.6 | 655.2 | 559.3 | 737.2 | 662.8 | top, guide |  |
| 4 | Crystalline Rampart (278658) | 907.2 |  |  |  | 907.2 | 912.2 | 875.7 | 655.7 | 557.6 | 739.6 | 667.8 | top |  |
| 5 | Bulwark of Lost Seasons (278216) | 859.1 |  |  |  | 859.1 | 864.1 | 847.6 | 623.9 | 527.6 | 712.1 | 619.0 | top |  |
| 6 | Intricately Runed Shield (18696) | 856.4 |  |  |  | 856.4 | 859.1 | 843.8 | 610.5 | 515.7 | 694.6 | 633.3 | top, guide |  |
| 7 | Barrier Shield (18499) | 816.9 |  |  |  | 816.9 | 817.2 | 825.3 | 569.8 | 489.3 | 692.2 | 606.1 | top, guide |  |
| 8 | Avalanchion's Stony Hide (18673) | 818.0 |  |  |  | 818.0 | 820.7 | 807.2 | 582.4 | 493.2 | 660.6 | 599.5 | top, guide |  |
| 9 | Bloodfur Bulwark (280063) | 804.3 |  |  |  | 804.3 | 804.7 | 814.6 | 560.2 | 483.2 | 679.2 | 592.0 | top, guide |  |
| 10 | Petrified Bark Shield (18352) | 809.6 |  |  |  | 809.6 | 812.2 | 795.9 | 577.5 | 485.7 | 657.9 | 600.9 | top |  |
| 11 | Draconian Deflector (12602) | 803.5 |  |  |  | 803.5 | 807.6 | 795.8 | 581.0 | 490.7 | 663.5 | 578.6 | top, guide |  |
| 12 | Observer's Shield (18485) | 777.6 |  |  |  | 777.6 | 783.4 | 727.8 | 571.0 | 488.3 | 642.3 | 579.2 | top, guide |  |
| 13 | Darrowshire Strongguard (14002) | 773.4 |  |  |  | 773.4 | 777.0 | 762.7 | 555.9 | 469.8 | 631.5 | 560.8 | top |  |
| 14 | Sacred Protector (16998) | 773.0 |  |  |  | 773.0 | 776.1 | 762.7 | 550.6 | 465.5 | 623.3 | 563.2 | top |  |
| 15 | Skullflame Shield (1168) | 756.1 | 7.4 |  |  | 763.5 | 766.6 | 753.3 | 546.2 | 456.5 | 620.6 | 561.7 | top |  |
| 16 | Dreadguard's Protector (18756) | 763.1 |  |  |  | 763.1 | 766.4 | 757.4 | 555.2 | 471.1 | 626.5 | 569.4 | top, guide |  |
| 17 | Raptorscale Bulwark (280014) | 761.3 |  |  |  | 761.3 | 764.9 | 755.6 | 559.5 | 468.6 | 628.6 | 563.6 | top |  |
| 18 | Fatebound Buckler (279831) | 761.1 |  |  |  | 761.1 | 764.8 | 754.7 | 553.1 | 468.6 | 623.0 | 561.3 | top |  |
| 19 | Triumphant Shield of the Monkey (15687, suffix 614) | 753.2 |  |  |  | 753.2 | 758.2 | 746.7 | 549.8 | 463.5 | 614.9 | 544.1 | top |  |
| 20 | Argent Defender (13243) | 753.8 |  |  |  | 753.8 | 756.9 | 743.1 | 537.3 | 453.3 | 608.6 | 550.2 | top |  |
| 21 | Antique Bulwark (281637) | 751.6 |  |  |  | 751.6 | 755.5 | 743.2 | 542.6 | 461.2 | 617.0 | 540.5 | top |  |
| 23 | Hyperion Shield of Blocking (10367, suffix 1678) | 686.8 |  |  |  | 686.8 | 684.9 | 723.2 | 471.6 | 418.3 | 619.1 | 511.5 | top |  |
| 23 | Hyperion Shield of the Monkey (10367, suffix 612) | 748.4 |  |  |  | 748.4 | 753.4 | 741.8 | 546.4 | 460.5 | 611.3 | 540.8 | top |  |
| 24 | Exalted Shield of Blocking (14982, suffix 1678) | 686.8 |  |  |  | 686.8 | 684.9 | 723.2 | 471.6 | 418.3 | 619.1 | 511.5 | top |  |
| 24 | Exalted Shield of the Monkey (14982, suffix 612) | 748.4 |  |  |  | 748.4 | 753.4 | 741.8 | 546.4 | 460.5 | 611.3 | 540.8 | top |  |
| 25 | Draconian Aegis of the Legion (22336) | 750.8 |  |  |  | 750.8 | 753.9 | 739.7 | 536.3 | 451.9 | 607.6 | 550.1 | top |  |
| 41 | Blackskull Shield (1169) | 706.4 |  |  |  | 706.4 | 713.0 | 681.4 | 528.9 | 447.5 | 579.8 | 531.9 | guide |  |

## ranged (27 of 332 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wraithfang Knives (278260) | 97.7 |  |  |  | 97.7 | 100.5 | 60.0 | 88.1 | 84.8 | 93.2 | 82.9 | top |  |
| 2 | Crystalstring Hornbow (278666) | 96.3 |  |  |  | 96.3 | 99.1 | 58.7 | 88.1 | 85.1 | 92.9 | 83.1 | top | yes |
| 3 | Deep Jungle Rifle (280020) | 63.7 |  |  |  | 63.7 | 65.1 | 45.5 | 56.7 | 54.6 | 59.9 | 54.1 | top, guide |  |
| 4 | Outrider's Bow (19558) | 62.2 |  |  |  | 62.2 | 62.9 | 64.5 | 48.3 | 42.9 | 50.7 | 40.7 | top |  |
| 5 | Blackcrow (12651) | 60.7 |  |  |  | 60.7 | 63.8 | 26.7 | 61.7 | 58.6 | 63.4 | 52.4 | top, current |  |
| 6 | Carapace Spine Crossbow (18738) | 60.9 |  |  |  | 60.9 | 61.9 | 63.4 | 48.7 | 43.0 | 50.5 | 39.5 | top |  |
| 7 | Satyr's Bow (18323) | 59.0 |  |  |  | 59.0 | 61.8 | 20.3 | 59.5 | 58.3 | 62.2 | 54.9 | top, guide |  |
| 8 | Gorewood Bow (16996) | 58.1 |  |  |  | 58.1 | 58.6 | 60.5 | 45.5 | 40.8 | 48.0 | 39.7 | top, guide |  |
| 9 | Eaglehorn Long Bow (13023) | 54.8 |  |  |  | 54.8 | 56.7 | 58.4 | 50.6 | 43.1 | 49.7 | 33.5 | top |  |
| 10 | Archstrike Bow of the Beast (15289, suffix 990031) | 54.1 |  |  |  | 54.1 | 54.9 | 57.1 | 44.6 | 39.8 | 46.4 | 37.4 | top |  |
| 11 | Hawkeye Bow of the Beast (15296, suffix 990031) | 54.1 |  |  |  | 54.1 | 54.9 | 57.1 | 44.6 | 39.8 | 46.4 | 37.4 | top |  |
| 12 | Ankle Slicers (284587) | 53.4 |  |  |  | 53.4 | 53.4 | 54.9 | 40.3 | 37.7 | 43.5 | 39.7 | top |  |
| 13 | Heartseeking Crossbow (13040) | 51.2 |  |  |  | 51.2 | 52.9 | 54.5 | 46.9 | 40.1 | 46.2 | 31.5 | top |  |
| 14 | Willey's Portable Howitzer (13380) | 51.7 |  |  |  | 51.7 | 51.7 | 53.1 | 38.6 | 36.0 | 41.7 | 38.0 | top |  |
| 15 | Outrider's Bow (19559) | 49.0 |  |  |  | 49.0 | 49.6 | 50.8 | 37.9 | 33.7 | 39.9 | 32.2 | top |  |
| 16 | Gryphonwing Long Bow (13022) | 47.6 |  |  |  | 47.6 | 49.2 | 50.6 | 43.2 | 37.0 | 42.7 | 29.4 | top |  |
| 17 | Blasthorn Bow of the Beast (15288, suffix 990159) | 45.8 |  |  |  | 45.8 | 46.4 | 48.3 | 37.6 | 33.6 | 39.2 | 32.1 | top |  |
| 18 | Burnside Rifle of the Beast (15324, suffix 990159) | 45.8 |  |  |  | 45.8 | 46.4 | 48.3 | 37.6 | 33.6 | 39.2 | 32.1 | top |  |
| 19 | Sharpshooter Harquebus of the Beast (15325, suffix 990159) | 45.8 |  |  |  | 45.8 | 46.4 | 48.3 | 37.6 | 33.6 | 39.2 | 32.1 | top |  |
| 20 | Burstshot Harquebus (13248) | 46.9 |  |  |  | 46.9 | 46.9 | 48.2 | 35.3 | 33.0 | 38.1 | 34.7 | top |  |
| 21 | Ogre Toothpick Shooter (18482) | 45.3 |  |  |  | 45.3 | 46.5 | 47.8 | 39.1 | 33.8 | 39.3 | 28.6 | top |  |
| 22 | Bloodseeker (19107) | 41.8 |  |  |  | 41.8 | 43.3 | 46.6 | 42.9 | 37.7 | 42.2 | 31.5 | top, guide |  |
| 25 | Ancient Bone Bow (18680) | 39.1 |  |  |  | 39.1 | 41.3 | 42.7 | 40.9 | 34.0 | 38.5 | 22.6 | top |  |
| 26 | Assassin's Throwing Axe (21135) | 39.1 |  |  |  | 39.1 | 41.3 | 42.7 | 40.9 | 34.0 | 38.5 | 22.6 | top |  |
| 27 | Escape Plan (287026) | 39.1 |  |  |  | 39.1 | 41.3 | 42.7 | 40.9 | 34.0 | 38.5 | 22.6 | top |  |
| 32 | Precisely Calibrated Boomstick (2100) | 36.1 |  |  |  | 36.1 | 37.2 | 40.9 | 37.4 | 34.1 | 35.2 | 22.4 | top, guide |  |
| 33 | Truesight Rifle (280083) | 37.2 |  |  |  | 37.2 | 37.0 | 40.6 | 31.6 | 31.5 | 32.4 | 28.0 | guide |  |

