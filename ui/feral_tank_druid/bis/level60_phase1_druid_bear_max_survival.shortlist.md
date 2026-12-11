# Shortlist: druid_bear_max_survival

Made 2026-12-11 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `53694028e7d501251562`, in 3m30s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 3.3% (below 8% hit), Defense 407.0 (below 440 Defense).

Final set: hit 3.3% (below 8% hit), Defense 407.0 (below 440 Defense).

Weights per point (the six largest):

- current: Crit 45.6810, Hit 45.6455, Dodge 36.5312, Expertise 25.1690, Defense 4.7734, Agility 4.1411
- below 8% hit: Hit 50.9165, Expertise 46.4122, Dodge 39.1662, Crit 35.1372, Stamina 3.6190, Agility 2.9864
- above 8% hit: Expertise -30.4341, Crit 28.5691, Dodge 22.0653, Stamina 4.0277, Strength 3.0501, Defense 2.5542
- below 440 Defense: Hit 54.5777, Crit 42.0404, Dodge 39.6404, Expertise 30.5693, Defense 6.5657, Agility 4.8591
- above 440 Defense: Crit 43.7668, Hit 43.1476, Dodge 33.9397, Expertise 18.4267, Defense 5.9932, Agility 5.1800

## head (38 of 1248 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Dreadmother (278936) | 347.3 |  |  |  | 347.3 | 307.2 | 301.6 | 374.9 | 352.0 | top |  |
| 2 | Grovekeeper Headdress (280986) | 316.9 |  |  | 27.8 | 344.6 | 321.6 | 305.4 | 367.3 | 333.6 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 3 | Outlaw's Collar (279253) | 357.7 |  |  |  | 357.7 | 313.9 | 293.9 | 366.6 | 354.3 | top, guide |  |
| 4 | Mask of Festering Madness (278237) | 335.9 |  |  |  | 335.9 | 307.6 | 231.0 | 366.0 | 339.3 | top |  |
| 5 | Roostkeeper's Visage (278273) | 332.3 |  |  |  | 332.3 | 327.9 | 262.9 | 354.4 | 316.0 | top |  |
| 6 | Feralheart Faceguard (226801) | 319.1 |  |  | 13.5 | 332.6 | 309.0 | 308.3 | 347.1 | 326.0 | top, guide |  |
| 7 | Feralheart Cap (226792) | 311.7 |  |  | 13.5 | 325.2 | 289.0 | 272.3 | 329.6 | 316.3 | top |  |
| 8 | Warbear Helm (252485) | 314.3 |  |  |  | 314.3 | 295.6 | 293.4 | 323.3 | 307.2 | top, guide |  |
| 9 | Mask of the Unforgiven (13404) | 286.5 |  |  |  | 286.5 | 270.8 | 161.9 | 311.9 | 269.5 | top, guide |  |
| 10 | Grovekeeper Antlers (280992) | 287.8 |  |  | 14.3 | 302.1 | 277.3 | 269.0 | 307.1 | 290.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Shadowcraft Cap (16707) | 251.2 |  |  | 18.8 | 270.0 | 244.2 | 232.2 | 284.3 | 271.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Eye of Rend (12587) | 275.6 |  |  |  | 275.6 | 260.5 | 225.6 | 274.8 | 252.3 | top |  |
| 13 | Tattered Leather Hood (18698) | 250.7 |  |  |  | 250.7 | 241.3 | 187.8 | 266.2 | 240.4 | top, guide |  |
| 14 | Grovekeeper Cowl (280998) | 230.6 |  |  | 31.8 | 262.4 | 257.3 | 206.4 | 265.8 | 233.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 15 | Ghostshroud (11925) | 246.3 |  |  |  | 246.3 | 222.2 | 211.1 | 259.9 | 248.1 | top |  |
| 16 | Bone Ring Helm (14539) | 247.4 |  |  |  | 247.4 | 227.7 | 228.4 | 255.7 | 236.0 | top, guide |  |
| 17 | Shapeshifter's Helm (270117) | 226.9 |  |  |  | 226.9 | 184.0 | 169.5 | 249.6 | 234.5 | top |  |
| 18 | Felhide Cap (18325) | 227.4 |  |  |  | 227.4 | 202.4 | 187.1 | 241.3 | 228.6 | top |  |
| 19 | Helm of Fire (8348) | 179.9 | 45.1 |  |  | 225.0 | 204.1 | 190.5 | 237.0 | 225.8 | top |  |
| 20 | Supreme Crown of the Bandit (15439, suffix 990576) | 214.0 |  |  |  | 214.0 | 201.4 | 197.2 | 220.3 | 205.3 | top |  |
| 20 | Supreme Crown of the Monkey (15439, suffix 638) | 221.5 |  |  |  | 221.5 | 196.7 | 184.6 | 235.0 | 223.3 | top |  |
| 21 | Scarlet Executioner's Guise (284086) | 214.9 |  |  |  | 214.9 | 222.1 | 142.1 | 229.8 | 193.6 | top |  |
| 22 | Cowl of Winter's Grace (278313) | 229.2 |  |  |  | 229.2 | 207.4 | 199.6 | 219.8 | 200.2 | top |  |
| 23 | Defias Enforcer's Mask (287019) | 206.7 |  |  |  | 206.7 | 226.1 | 151.2 | 211.8 | 182.9 | top, guide: set not in the sim |  |
| 24 | Adventurer's Bandana of the Bandit (10261, suffix 990576) | 212.9 |  |  |  | 212.9 | 200.4 | 196.2 | 219.2 | 204.5 | top |  |
| 25 | Mighty Helmet of the Beast (10150, suffix 990574) | 215.9 |  |  |  | 215.9 | 201.0 | 195.5 | 223.6 | 209.7 | top |  |
| 26 | Grand Crown of the Beast (15193, suffix 990574) | 215.9 |  |  |  | 215.9 | 201.0 | 195.5 | 223.6 | 209.7 | top |  |
| 32 | Feralheart Headdress (226786) | 196.8 |  |  | 13.5 | 210.3 | 190.4 | 180.5 | 202.4 | 184.1 | set partner |  |
| 33 | Feralheart Cowl (226773) | 196.7 |  |  | 13.5 | 210.2 | 190.2 | 180.0 | 202.1 | 183.8 | set partner |  |
| 35 | Horns of Varrox (280076) | 207.4 |  |  |  | 207.4 | 205.9 | 207.1 | 207.5 | 188.3 | top |  |
| 46 | Stormrage Cover (16900) | 187.6 |  |  |  | 187.6 | 172.3 | 168.1 | 179.6 | 155.4 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Grovekeeper Cover (280977) | 171.1 |  |  | 0.4 | 171.5 | 162.3 | 159.6 | 167.1 | 145.7 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 55 | Wildheart Cowl (16720) | 141.2 |  |  | 20.0 | 161.2 | 151.6 | 147.1 | 156.6 | 137.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Dreadmist Mask (16698) | 106.7 |  |  | 8.4 | 115.2 | 105.0 | 106.4 | 108.5 | 99.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Devout Crown (16693) | 98.4 |  |  | 8.4 | 106.8 | 96.3 | 96.7 | 100.0 | 90.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Magister's Crown (16686) | 91.0 |  |  | 8.4 | 99.4 | 86.8 | 86.0 | 91.3 | 82.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Twilight Cultist Cowl (20408) | 35.0 |  |  |  | 35.0 | 34.0 | 29.9 | 35.7 | 27.2 | unvalued: set not in the sim |  |
| 130 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (31 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 164.4 |  |  |  | 164.4 | 152.7 | 96.0 | 172.4 | 163.7 | top |  |
| 2 | Amulet of the Darkmoon (19491) | 143.7 |  |  |  | 143.7 | 122.1 | 116.3 | 156.5 | 162.5 | top, current | yes |
| 3 | Oath of Elune (278538) | 148.9 |  |  |  | 148.9 | 140.7 | 131.7 | 159.5 | 150.9 | top |  |
| 4 | Skywarden Pendant (278298) | 136.0 |  |  |  | 136.0 | 125.9 | 73.0 | 153.5 | 146.2 | top |  |
| 5 | Great Bear's Mark (278323) | 138.0 |  |  |  | 138.0 | 148.7 | 79.4 | 151.1 | 136.1 | top |  |
| 6 | Eskhandar's Collar (18205) | 133.4 |  |  | 15.9 | 149.3 | 140.9 | 122.9 | 147.6 | 143.6 | top |  |
| 7 | Gorget of Remorse (278475) | 128.4 |  |  |  | 128.4 | 142.2 | 86.7 | 134.5 | 122.6 | top |  |
| 8 | Horn of Ve'han (275736) | 119.8 |  |  |  | 119.8 | 115.4 | 55.1 | 139.5 | 121.8 | top, guide |  |
| 9 | Evil Eye Pendant (18381) | 95.5 |  |  |  | 95.5 | 63.1 | 53.8 | 118.8 | 119.7 | top, guide |  |
| 10 | Riptide Pendant (278933) | 119.2 |  |  |  | 119.2 | 109.2 | 108.5 | 114.8 | 116.4 | top |  |
| 11 | Talisman of Evasion (13177) | 98.3 |  |  |  | 98.3 | 78.7 | 56.6 | 117.9 | 111.3 | top, guide |  |
| 12 | Artifact Seeker's Pendant (277202) | 109.9 |  |  |  | 109.9 | 100.8 | 103.0 | 114.5 | 117.0 | top |  |
| 13 | Sentinel's Medallion (19538) | 98.7 |  |  |  | 98.7 | 81.0 | 76.2 | 108.6 | 113.4 | top |  |
| 14 | Beads of Ogre Might (22150) | 102.8 |  |  |  | 102.8 | 108.6 | 63.6 | 111.2 | 99.7 | top, guide |  |
| 15 | Pendant of Celerity (22340) | 87.1 |  |  |  | 87.1 | 80.8 | 25.5 | 103.2 | 94.9 | top |  |
| 16 | Verek's Collar (11755) | 93.5 |  |  |  | 93.5 | 89.8 | 76.2 | 101.4 | 94.0 | top |  |
| 17 | Everstaring Abomination Eye (284097) | 93.1 |  |  |  | 93.1 | 97.9 | 53.8 | 101.0 | 89.5 | top |  |
| 18 | Star of Mystaria (12103) | 87.8 |  |  |  | 87.8 | 91.8 | 30.4 | 96.9 | 82.2 | top |  |
| 19 | Shockseed Amulet (278546) | 95.9 |  |  |  | 95.9 | 85.4 | 81.2 | 94.5 | 91.1 | top |  |
| 20 | Prismatic Pendant of the Beast (12048, suffix 990309) | 87.1 |  |  |  | 87.1 | 78.9 | 80.4 | 91.1 | 93.3 | top |  |
| 21 | Seed of Unreason (278271) | 93.0 |  |  |  | 93.0 | 83.6 | 79.3 | 89.3 | 91.0 | top |  |
| 22 | Mark of Captivity (287024) | 83.8 |  |  |  | 83.8 | 73.1 | 78.3 | 91.9 | 89.0 | top |  |
| 23 | Sentinel's Medallion (19539) | 78.9 |  |  |  | 78.9 | 64.8 | 61.0 | 86.9 | 90.7 | top |  |
| 24 | Medallion of Grand Marshal Morris (13091) | 73.3 |  |  |  | 73.3 | 51.4 | 53.7 | 90.7 | 84.9 | guide |  |
| 25 | Abyssal War Beads (20695) | 81.2 |  |  |  | 81.2 | 81.3 | 88.7 | 79.9 | 79.9 | top |  |
| 27 | Granite Necklace of the Beast (12036, suffix 990420) | 79.3 |  |  |  | 79.3 | 72.3 | 73.9 | 82.7 | 84.6 | top |  |
| 29 | Emberfury Talisman (12929) | 86.5 |  |  |  | 86.5 | 77.1 | 74.0 | 81.1 | 81.9 | top |  |
| 30 | Stormpike Soldier's Pendant (19097) | 78.5 |  |  |  | 78.5 | 78.6 | 85.8 | 77.3 | 77.3 | top |  |
| 34 | Will of the Martyr (17044) | 76.1 |  |  |  | 76.1 | 76.6 | 82.6 | 75.2 | 75.2 | top |  |
| 41 | Imperial Jewel (11933) | 71.4 |  |  |  | 71.4 | 72.1 | 77.4 | 70.7 | 70.7 | top |  |
| 68 | Lei of Lilies (1315) | 36.4 |  |  |  | 36.4 | 36.0 | 40.1 | 35.5 | 35.5 | unvalued: unmodelled use |  |

## shoulder (36 of 1108 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 285.2 |  |  | 27.8 | 313.0 | 283.2 | 279.3 | 333.5 | 311.7 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Spaulders of Lost Paths (278421) | 297.4 |  |  |  | 297.4 | 281.8 | 201.4 | 322.8 | 291.4 | top |  |
| 3 | Highlander's Leather Shoulders (20059) | 274.6 |  |  | 18.7 | 293.3 | 270.4 | 260.7 | 306.8 | 289.3 | top |  |
| 4 | Grovekeeper Spaulders (273898) | 260.6 |  |  | 27.8 | 288.4 | 262.1 | 258.5 | 306.4 | 286.3 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Theramore Pauldrons (271955) | 283.6 |  |  |  | 283.6 | 239.0 | 211.7 | 300.0 | 290.4 | top |  |
| 6 | Twin Fang Mantle (278660) | 279.0 |  |  |  | 279.0 | 259.4 | 226.2 | 290.7 | 269.6 | top |  |
| 7 | Highlander's Lizardhide Shoulders (20060) | 254.8 |  |  | 10.7 | 265.5 | 245.1 | 238.8 | 271.4 | 252.3 | top |  |
| 8 | Mantle of the Greatstag (278212) | 248.7 |  |  |  | 248.7 | 217.6 | 210.8 | 268.9 | 248.4 | top |  |
| 9 | Feralheart Pauldrons (226798) | 239.8 |  |  | 13.5 | 253.3 | 231.2 | 227.2 | 268.2 | 248.1 | top, guide |  |
| 10 | Grovekeeper Mantle (280993) | 243.6 |  |  | 14.3 | 257.9 | 240.9 | 235.9 | 260.9 | 244.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Shadowcraft Spaulders (16708) | 203.7 |  |  | 18.8 | 222.5 | 195.7 | 168.3 | 240.8 | 228.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Grovekeeper Mantle (273890) | 223.3 |  |  | 14.3 | 237.7 | 222.3 | 217.6 | 240.2 | 224.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Golden Mantle of the Dawn (19058) | 227.3 |  |  |  | 227.3 | 212.6 | 207.7 | 235.0 | 221.1 | top |  |
| 14 | Feralheart Epaulets (226790) | 213.1 |  |  | 13.5 | 226.6 | 203.7 | 191.4 | 229.6 | 215.5 | top |  |
| 15 | Truestrike Shoulders (12927) | 208.3 |  |  |  | 208.3 | 214.5 | 137.6 | 222.3 | 187.7 | top, guide |  |
| 16 | Wyrmtongue Shoulders (13358) | 205.1 |  |  |  | 205.1 | 176.0 | 157.9 | 222.3 | 211.9 | top |  |
| 17 | Death's Clutch (14503) | 210.8 |  |  |  | 210.8 | 196.9 | 158.1 | 221.3 | 200.1 | top |  |
| 18 | Flamescarred Shoulders (18374) | 205.1 |  |  |  | 205.1 | 191.4 | 181.6 | 212.8 | 197.6 | top |  |
| 19 | Dark Warder's Pauldrons (22241) | 195.1 |  |  |  | 195.1 | 173.9 | 160.3 | 208.1 | 197.0 | top |  |
| 20 | Spaulders of the Unseen (13116) | 190.1 |  |  |  | 190.1 | 160.8 | 142.2 | 205.7 | 195.4 | top |  |
| 21 | Stormshroud Shoulders (15058) | 196.1 |  |  | 6.3 | 202.4 | 192.0 | 165.0 | 202.3 | 181.3 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 22 | Feralheart Spaulders (226778) | 170.4 |  |  | 13.5 | 183.9 | 182.2 | 128.5 | 190.2 | 160.5 | top |  |
| 23 | Spritewing Mantle (278263) | 186.3 |  |  |  | 186.3 | 168.5 | 167.1 | 177.7 | 169.5 | top |  |
| 24 | Grovekeeper Shoulderpads (280999) | 148.3 |  |  | 31.8 | 180.0 | 178.1 | 170.0 | 185.7 | 157.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 25 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 175.9 |  |  |  | 175.9 | 158.6 | 150.1 | 185.7 | 172.2 | guide |  |
| 28 | Sunken Spaulders (278442) | 184.1 |  |  |  | 184.1 | 170.7 | 160.7 | 180.9 | 162.6 | top |  |
| 33 | Grovekeeper Shoulderpads (273886) | 134.8 |  |  | 31.8 | 166.5 | 165.2 | 157.0 | 172.5 | 145.4 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 34 | Defias Enforcer's Shoulderpads (276741) | 171.1 |  |  |  | 171.1 | 164.4 | 160.7 | 169.5 | 154.8 | top, unvalued: set not in the sim |  |
| 51 | Grovekeeper Pauldrons (280976) | 147.8 |  |  | 0.4 | 148.2 | 140.7 | 137.3 | 145.0 | 125.3 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 56 | Feralheart Mantle (226785) | 126.2 |  |  | 13.5 | 139.7 | 132.3 | 128.2 | 136.7 | 118.6 | set partner |  |
| 58 | Grovekeeper Pauldrons (273894) | 134.3 |  |  | 0.4 | 134.7 | 127.8 | 124.2 | 131.9 | 113.4 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 60 | Wildheart Spaulders (16718) | 112.4 |  |  | 20.0 | 132.5 | 123.4 | 118.6 | 128.3 | 111.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Dreadmist Mantle (16701) | 95.3 |  |  | 8.4 | 103.8 | 96.7 | 98.2 | 99.3 | 90.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Magister's Mantle (16689) | 68.4 |  |  | 8.4 | 76.9 | 67.5 | 65.6 | 71.2 | 62.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Devout Mantle (16695) | 59.8 |  |  | 8.4 | 68.2 | 59.2 | 56.5 | 62.9 | 54.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Twilight Cultist Mantle (20406) | 32.2 |  |  |  | 32.2 | 31.3 | 27.5 | 32.9 | 25.0 | unvalued: set not in the sim |  |

## back (29 of 1471 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Unerring (278412) | 188.9 |  |  |  | 188.9 | 185.9 | 136.1 | 202.5 | 186.5 | top, current | yes |
| 2 | Omenfur Pelt (278962) | 183.6 |  |  |  | 183.6 | 164.1 | 132.0 | 200.3 | 193.6 | top |  |
| 3 | Eskhandar's Pelt (18204) | 173.9 |  |  | 15.9 | 189.8 | 183.2 | 130.1 | 194.5 | 178.0 | top |  |
| 4 | Cloak of the Verdant Conclave (278446) | 169.6 |  |  |  | 169.6 | 175.0 | 102.1 | 186.9 | 164.0 | top |  |
| 5 | Shifting Cloak (18511) | 162.8 |  |  |  | 162.8 | 144.8 | 117.8 | 178.0 | 171.3 | top |  |
| 6 | Drape of the Black Thorn (278215) | 157.7 |  |  |  | 157.7 | 146.1 | 144.5 | 153.1 | 148.1 | top |  |
| 7 | Shroud of Bygone Thrones (278514) | 153.1 |  |  |  | 153.1 | 135.8 | 132.3 | 157.6 | 154.6 | top |  |
| 8 | Phantom Commander Cloak (278259) | 132.1 |  |  |  | 132.1 | 106.1 | 90.5 | 148.4 | 148.7 | top |  |
| 9 | Howler's Furs (272414) | 137.3 |  |  |  | 137.3 | 142.4 | 95.1 | 146.1 | 128.4 | top, guide |  |
| 10 | Regent's Veil (278550) | 139.9 |  |  |  | 139.9 | 130.2 | 135.8 | 146.0 | 136.9 | top |  |
| 11 | Stalwart Cloak (272415) | 134.1 |  |  |  | 134.1 | 138.2 | 92.8 | 142.7 | 122.7 | top, guide |  |
| 12 | Stoneskin Gargoyle Cape (13397) | 136.0 |  |  |  | 136.0 | 126.0 | 125.9 | 141.2 | 136.4 | top, guide |  |
| 13 | Cloak of the Honor Guard (20073) | 133.5 |  |  |  | 133.5 | 127.5 | 128.0 | 136.7 | 131.5 | top |  |
| 14 | Shadow Prowler's Cloak (22269) | 124.2 |  |  |  | 124.2 | 104.6 | 95.9 | 135.4 | 134.5 | top |  |
| 15 | Predator's Shroud (287044) | 126.8 |  |  |  | 126.8 | 115.6 | 113.9 | 132.6 | 129.7 | top |  |
| 16 | Fel Cape (279269) | 131.9 |  |  |  | 131.9 | 120.0 | 116.7 | 127.6 | 122.5 | top |  |
| 17 | Astral Veil (278539) | 122.5 |  |  |  | 122.5 | 123.5 | 70.1 | 129.3 | 110.1 | top |  |
| 18 | Chromatic Cloak (18509) | 126.7 |  |  |  | 126.7 | 117.3 | 111.9 | 120.9 | 114.5 | top |  |
| 19 | Redoubt Cloak (18495) | 113.2 |  |  |  | 113.2 | 96.8 | 99.6 | 125.1 | 115.0 | top, guide |  |
| 20 | Cape of the Black Baron (13340) | 113.5 |  |  |  | 113.5 | 96.0 | 85.5 | 124.7 | 123.4 | top |  |
| 21 | Decayer's Drape (278270) | 99.1 |  |  |  | 99.1 | 113.1 | 57.3 | 121.9 | 91.5 | top |  |
| 22 | The Emperor's New Cape (11930) | 115.5 |  |  |  | 115.5 | 105.0 | 104.0 | 120.4 | 117.2 | top |  |
| 23 | Phantasmal Cloak (18689) | 109.1 |  |  |  | 109.1 | 108.8 | 113.2 | 108.9 | 100.8 | top |  |
| 24 | Horseman's Unyielding Shroud (284100) | 107.5 |  |  |  | 107.5 | 107.2 | 111.3 | 107.0 | 100.9 | top, unvalued: set not in the sim |  |
| 25 | Pale Moon Cloak (18734) | 107.6 |  |  |  | 107.6 | 108.6 | 97.1 | 109.8 | 100.4 | top |  |
| 32 | Shroud of Domination (22337) | 102.6 |  |  |  | 102.6 | 102.7 | 105.4 | 102.5 | 96.3 | top |  |
| 35 | Armswake Cloak (13203) | 99.8 |  |  |  | 99.8 | 99.0 | 103.4 | 99.0 | 93.2 | top |  |
| 40 | Stormpike Soldier's Cloak (19084) | 95.7 |  |  |  | 95.7 | 95.4 | 98.6 | 95.3 | 89.4 | top |  |
| 77 | Cloak of Warding (18413) | 73.3 |  |  |  | 73.3 | 61.9 | 61.4 | 83.2 | 69.5 | guide |  |

## chest (36 of 1835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Bloodthirst (12757) | 392.8 |  |  |  | 392.8 | 361.8 | 293.5 | 423.0 | 395.1 | top |  |
| 2 | Tunic of the Restless (278449) | 359.8 |  |  |  | 359.8 | 326.3 | 255.4 | 390.6 | 362.2 | top |  |
| 3 | Grovekeeper Armor (280988) | 340.2 |  |  | 27.8 | 368.0 | 335.3 | 328.6 | 390.3 | 362.5 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 4 | Scarletfang Vest (278935) | 334.4 |  |  |  | 334.4 | 312.0 | 175.4 | 390.1 | 340.7 | top |  |
| 5 | Vest of the Lightless Sky (278509) | 379.2 |  |  |  | 379.2 | 345.3 | 327.8 | 388.8 | 369.6 | top |  |
| 6 | Dawn Armor (252483) | 348.5 |  |  |  | 348.5 | 297.4 | 207.4 | 382.4 | 359.3 | top |  |
| 7 | Feralheart Armor (226804) | 351.2 |  |  | 13.5 | 364.7 | 337.2 | 334.0 | 382.3 | 354.7 | top, guide |  |
| 8 | Dreambound Husk (278429) | 341.5 |  |  |  | 341.5 | 315.7 | 316.7 | 361.4 | 328.4 | top |  |
| 9 | Grovekeeper Leathers (280994) | 329.0 |  |  | 14.3 | 343.3 | 312.7 | 298.7 | 354.4 | 334.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Feralheart Tunic (226795) | 323.2 |  |  | 13.5 | 336.7 | 301.8 | 283.3 | 341.3 | 322.9 | top |  |
| 11 | Shadowcraft Tunic (16721) | 289.3 |  |  | 18.8 | 308.1 | 279.0 | 218.0 | 334.9 | 310.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Timbermaw Tunic (252484) | 318.0 |  |  |  | 318.0 | 285.8 | 261.0 | 329.4 | 311.5 | top, guide |  |
| 13 | Songbird Blouse (13378) | 286.7 |  |  |  | 286.7 | 257.5 | 251.3 | 306.5 | 283.4 | top, guide |  |
| 14 | Grovekeeper Vest (281000) | 248.0 |  |  | 31.8 | 279.8 | 276.4 | 212.0 | 286.5 | 246.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 15 | Defias Enforcer's Chest (287020) | 257.8 |  |  |  | 257.8 | 230.4 | 213.7 | 274.5 | 260.4 | top, unvalued: set not in the sim |  |
| 16 | Tombstone Breastplate (13944) | 266.0 |  |  |  | 266.0 | 242.5 | 224.5 | 259.7 | 239.6 | top |  |
| 17 | Ghansurok Hide Tunic (275708) | 243.5 |  |  |  | 243.5 | 210.8 | 188.2 | 263.1 | 248.3 | top |  |
| 18 | Cadaverous Armor (14637) | 229.4 |  |  | 28.9 | 258.3 | 258.3 | 246.4 | 261.0 | 234.7 | top |  |
| 19 | Adventurer's Tunic of the Beast (10264, suffix 990594) | 243.7 |  |  |  | 243.7 | 227.0 | 219.0 | 252.5 | 234.0 | top |  |
| 19 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 239.8 |  |  |  | 239.8 | 214.5 | 200.2 | 253.8 | 237.5 | top |  |
| 20 | Supreme Breastplate of the Beast (15442, suffix 990594) | 243.7 |  |  |  | 243.7 | 227.0 | 219.0 | 252.5 | 234.0 | top |  |
| 20 | Supreme Breastplate of the Monkey (15442, suffix 638) | 239.8 |  |  |  | 239.8 | 214.5 | 200.2 | 253.8 | 237.5 | top |  |
| 21 | Mixologist's Tunic (12793) | 246.2 |  |  |  | 246.2 | 232.6 | 226.2 | 253.7 | 235.5 | top |  |
| 22 | Mighty Tunic of the Bandit (10151, suffix 990576) | 231.2 |  |  |  | 231.2 | 218.1 | 211.8 | 237.9 | 218.7 | top |  |
| 22 | Mighty Tunic of the Monkey (10151, suffix 638) | 238.7 |  |  |  | 238.7 | 213.4 | 199.3 | 252.6 | 236.7 | top |  |
| 24 | Starshaper Vestments (278307) | 248.7 |  |  |  | 248.7 | 222.8 | 211.7 | 237.2 | 212.8 | top |  |
| 26 | Nightbrace Tunic (12603) | 237.6 |  |  |  | 237.6 | 231.0 | 223.7 | 241.5 | 218.8 | top |  |
| 33 | Stormshroud Armor (15056) | 218.5 |  |  | 6.3 | 224.8 | 203.6 | 162.8 | 222.4 | 198.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 42 | Feralheart Embrace (226783) | 190.9 |  |  | 13.5 | 204.4 | 195.0 | 191.6 | 201.2 | 172.4 | set partner |  |
| 49 | Grovekeeper Chestguard (280974) | 196.9 |  |  | 0.4 | 197.4 | 186.4 | 181.6 | 192.4 | 166.1 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 52 | Feralheart Vest (226776) | 174.9 |  |  | 13.5 | 188.3 | 186.7 | 176.0 | 196.1 | 160.8 | set partner |  |
| 58 | Wildheart Vest (16706) | 154.3 |  |  | 20.0 | 174.4 | 163.6 | 157.2 | 169.9 | 146.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Robe (16700) | 129.8 |  |  | 8.4 | 138.2 | 132.4 | 131.8 | 137.9 | 121.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Devout Robe (16690) | 108.4 |  |  | 8.4 | 116.8 | 106.0 | 105.3 | 110.3 | 98.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Magister's Robes (16688) | 96.6 |  |  | 8.4 | 105.0 | 92.9 | 90.5 | 97.7 | 86.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Twilight Cultist Robe (20407) | 42.8 |  |  |  | 42.8 | 41.5 | 36.5 | 43.7 | 33.3 | unvalued: set not in the sim |  |

## wrist (33 of 953 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Bindings (278300) | 191.2 |  |  |  | 191.2 | 195.9 | 129.4 | 206.3 | 180.3 | top, current | yes |
| 2 | Forest Stalker's Bracers (19587) | 187.0 |  |  |  | 187.0 | 164.1 | 152.1 | 201.0 | 195.4 | top |  |
| 3 | Bands of the Abyss (278435) | 182.6 |  |  |  | 182.6 | 162.8 | 154.0 | 194.0 | 187.5 | top |  |
| 4 | Feralheart Wristguards (226796) | 160.2 |  |  | 13.5 | 173.7 | 160.0 | 159.4 | 182.2 | 171.4 | top, guide |  |
| 5 | Forest Stalker's Bracers (19589) | 163.3 |  |  |  | 163.3 | 142.7 | 131.9 | 175.7 | 171.0 | top |  |
| 6 | Feralheart Bands (226788) | 142.2 |  |  | 13.5 | 155.7 | 142.1 | 137.2 | 159.1 | 151.1 | top |  |
| 7 | Blackmist Armguards (12966) | 150.2 |  |  |  | 150.2 | 154.0 | 105.6 | 158.9 | 137.0 | top, guide |  |
| 8 | Shadowcraft Bracers (16710) | 127.2 |  |  | 18.8 | 146.0 | 127.2 | 116.6 | 157.0 | 152.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Bracers of the Eclipse (18375) | 148.1 |  |  |  | 148.1 | 135.8 | 130.1 | 155.4 | 148.3 | top |  |
| 10 | Yeti Hide Bracers (19113) | 147.0 |  |  |  | 147.0 | 136.5 | 133.4 | 152.5 | 144.6 | top |  |
| 11 | Wristguards of Renown (22204) | 144.7 |  |  |  | 144.7 | 132.2 | 126.8 | 151.9 | 145.0 | top |  |
| 12 | Magistrate's Cuffs (18726) | 128.8 |  |  |  | 128.8 | 111.9 | 112.9 | 140.9 | 127.1 | top |  |
| 13 | Malefic Bracers (18700) | 132.9 |  |  |  | 132.9 | 119.9 | 118.0 | 140.3 | 131.3 | top, guide |  |
| 14 | Cinderhide Armsplints of the Bear (11764, suffix 1206) | 119.3 |  |  |  | 119.3 | 120.3 | 121.3 | 117.7 | 106.7 | top |  |
| 14 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 132.2 |  |  |  | 132.2 | 121.1 | 114.8 | 137.8 | 130.1 | top |  |
| 15 | Deepfury Bracers (13120) | 126.5 |  |  |  | 126.5 | 108.1 | 97.0 | 137.7 | 133.1 | top |  |
| 16 | Dreamsap Wristguards (278542) | 125.6 |  |  |  | 125.6 | 125.6 | 73.4 | 132.2 | 109.3 | top |  |
| 17 | Black Court Bindings (279047) | 116.8 |  |  |  | 116.8 | 121.2 | 73.0 | 125.4 | 107.1 | top |  |
| 18 | Adventurer's Bracers of the Beast (10256, suffix 990420) | 117.1 |  |  |  | 117.1 | 109.0 | 106.2 | 121.2 | 113.9 | top |  |
| 18 | Adventurer's Bracers of the Monkey (10256, suffix 611) | 115.7 |  |  |  | 115.7 | 102.7 | 96.5 | 122.9 | 116.9 | top |  |
| 19 | Mighty Armsplints of the Beast (10147, suffix 990420) | 116.5 |  |  |  | 116.5 | 108.4 | 105.7 | 120.7 | 113.5 | top |  |
| 20 | Supreme Bracers of the Beast (15436, suffix 990420) | 116.5 |  |  |  | 116.5 | 108.4 | 105.7 | 120.7 | 113.5 | top |  |
| 21 | Nightshade Armguards of the Monkey (10223, suffix 609) | 111.0 |  |  |  | 111.0 | 98.0 | 91.5 | 118.2 | 112.5 | top |  |
| 22 | Darkwater Bracers of the Monkey (10800, suffix 609) | 111.0 |  |  |  | 111.0 | 98.0 | 91.5 | 118.2 | 112.5 | top |  |
| 24 | Arena Bracers (18710) | 111.6 |  |  |  | 111.6 | 103.1 | 101.1 | 115.5 | 108.7 | top |  |
| 27 | Tattered Explorer's Cuffs (287039) | 112.4 |  |  |  | 112.4 | 111.3 | 113.0 | 112.2 | 102.1 | top |  |
| 33 | Wild Wristguards (275739) | 107.0 |  |  |  | 107.0 | 106.5 | 106.3 | 107.3 | 97.1 | top |  |
| 43 | Feralheart Wraps (226775) | 79.3 |  |  | 13.5 | 92.8 | 87.2 | 85.2 | 90.1 | 79.6 | set partner |  |
| 44 | Feralheart Bindings (226782) | 78.0 |  |  | 13.5 | 91.5 | 86.6 | 84.7 | 89.3 | 78.8 | set partner |  |
| 51 | Wildheart Bracers (16714) | 60.6 |  |  | 20.0 | 80.7 | 74.3 | 70.2 | 77.4 | 68.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Dreadmist Bracers (16703) | 61.6 |  |  | 8.4 | 70.1 | 65.1 | 66.8 | 66.7 | 62.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Devout Bracers (16697) | 49.1 |  |  | 8.4 | 57.6 | 53.8 | 54.3 | 55.2 | 50.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Magister's Bindings (16683) | 45.8 |  |  | 8.4 | 54.2 | 51.4 | 49.6 | 54.6 | 46.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (35 of 1167 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 250.3 |  |  | 27.8 | 278.1 | 280.6 | 205.4 | 297.6 | 264.1 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Theramore Gloves (271948) | 266.3 |  |  |  | 266.3 | 233.3 | 217.0 | 285.8 | 277.8 | top |  |
| 3 | Gloves of Bitter Service (278464) | 259.2 |  |  |  | 259.2 | 243.7 | 194.0 | 284.5 | 251.2 | top |  |
| 4 | Gloves of Stolen Divinity (280209) | 272.5 |  |  |  | 272.5 | 236.0 | 215.0 | 284.4 | 276.2 | top |  |
| 5 | Feralheart Grips (226802) | 245.1 |  |  | 13.5 | 258.6 | 236.4 | 215.4 | 279.2 | 257.1 | top, guide |  |
| 6 | Grovekeeper Gauntlets (273897) | 228.4 |  |  | 27.8 | 256.2 | 258.9 | 191.0 | 273.4 | 242.9 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 7 | Grovekeeper Mitts (280997) | 235.1 |  |  | 14.3 | 249.4 | 225.0 | 215.5 | 257.8 | 246.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Godhunter Grips (278390) | 243.9 |  |  |  | 243.9 | 223.2 | 216.5 | 251.7 | 239.6 | top |  |
| 9 | Theramore Gloves (271949) | 227.6 |  |  |  | 227.6 | 199.5 | 185.1 | 244.3 | 237.0 | top |  |
| 10 | Grovekeeper Mitts (273889) | 215.5 |  |  | 14.3 | 229.8 | 208.2 | 199.8 | 236.9 | 226.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Quickdraw Gloves (18377) | 205.6 |  |  |  | 205.6 | 177.5 | 161.7 | 223.5 | 204.6 | top |  |
| 12 | Vaelorian's Clutches (278264) | 212.0 |  |  |  | 212.0 | 191.7 | 180.4 | 222.7 | 210.3 | top |  |
| 13 | Timbermaw Brawlers (19049) | 210.1 |  |  |  | 210.1 | 193.2 | 184.6 | 220.6 | 210.5 | top |  |
| 14 | Devilsaur Gauntlets (15063) | 172.7 |  |  | 45.6 | 218.3 | 206.6 | 198.8 | 215.1 | 202.9 | top |  |
| 15 | Shadowcraft Gloves (16712) | 178.3 |  |  | 18.8 | 197.1 | 179.5 | 169.7 | 207.5 | 197.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Feralheart Fists (226793) | 184.5 |  |  | 13.5 | 198.0 | 179.1 | 170.6 | 204.3 | 193.7 | top |  |
| 17 | Panic Hands (260211) | 193.9 |  |  |  | 193.9 | 177.6 | 170.6 | 203.3 | 193.9 | top |  |
| 18 | Slaghide Gauntlets of the Bear (13258, suffix 1219) | 168.8 |  |  |  | 168.8 | 167.5 | 170.2 | 169.1 | 151.6 | top |  |
| 18 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 187.5 |  |  |  | 187.5 | 167.9 | 159.4 | 198.6 | 186.0 | top, guide |  |
| 18 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 187.0 |  |  |  | 187.0 | 168.5 | 161.0 | 197.3 | 184.4 | top |  |
| 19 | Plaguebat Fur Gloves (18744) | 181.3 |  |  |  | 181.3 | 155.5 | 146.6 | 197.8 | 185.8 | top |  |
| 20 | Cadaverous Gloves (14640) | 154.7 |  |  | 28.9 | 183.6 | 182.9 | 182.9 | 184.1 | 168.7 | top |  |
| 21 | Gordok's Gloves (18368) | 182.6 |  |  |  | 182.6 | 155.9 | 141.0 | 183.1 | 173.6 | top |  |
| 22 | Grovekeeper Handguards (280965) | 180.2 |  |  | 0.4 | 180.6 | 161.8 | 153.4 | 172.7 | 158.1 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 23 | Gargoyle Slashers (13957) | 177.4 |  |  |  | 177.4 | 165.4 | 158.1 | 174.0 | 161.2 | top |  |
| 27 | Grovekeeper Handguards (273893) | 170.8 |  |  | 0.4 | 171.3 | 153.8 | 145.5 | 164.2 | 150.6 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 28 | Grovekeeper Grips (281003) | 138.1 |  |  | 31.8 | 169.9 | 161.8 | 160.1 | 165.6 | 149.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 31 | Stormshroud Gloves (21278) | 151.9 |  |  | 6.3 | 158.2 | 151.1 | 88.1 | 164.7 | 140.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 37 | Grovekeeper Grips (273885) | 128.8 |  |  | 31.8 | 160.5 | 153.3 | 151.7 | 156.8 | 141.4 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 53 | Dreadmist Wraps (16705) | 125.7 |  |  | 8.4 | 134.1 | 134.7 | 87.1 | 140.2 | 121.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Feralheart Hands (226777) | 109.5 |  |  | 13.5 | 123.0 | 116.1 | 113.6 | 119.7 | 105.3 | set partner |  |
| 69 | Feralheart Gauntlets (226784) | 102.6 |  |  | 13.5 | 116.1 | 110.0 | 106.9 | 113.5 | 99.1 | set partner |  |
| 91 | Wildheart Gloves (16717) | 62.7 |  |  | 20.0 | 82.7 | 77.7 | 70.8 | 81.5 | 67.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Magister's Gloves (16684) | 65.3 |  |  | 8.4 | 73.8 | 67.5 | 67.2 | 69.9 | 63.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Devout Gloves (16692) | 63.2 |  |  | 8.4 | 71.6 | 66.8 | 66.6 | 68.8 | 62.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (32 of 965 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 303.8 |  |  |  | 303.8 | 258.0 | 251.9 | 335.4 | 316.4 | top, current | yes |
| 2 | Feralheart Waistguard (226797) | 224.4 |  |  | 13.5 | 237.9 | 210.8 | 207.3 | 256.6 | 241.7 | top, guide |  |
| 3 | Shifter's Belt (272396) | 237.2 |  |  |  | 237.2 | 208.3 | 193.8 | 254.7 | 248.3 | top, guide |  |
| 4 | Winterhide Cinch (278616) | 234.7 |  |  |  | 234.7 | 232.5 | 155.9 | 245.4 | 223.9 | top |  |
| 5 | Moonsplitter Cord (278308) | 203.7 |  |  |  | 203.7 | 172.0 | 138.5 | 230.5 | 214.4 | top |  |
| 6 | Feralheart Girdle (226789) | 203.3 |  |  | 13.5 | 216.8 | 203.5 | 162.1 | 227.5 | 209.1 | top, guide |  |
| 7 | Might of the Timbermaw (19044) | 202.3 |  |  |  | 202.3 | 185.7 | 177.9 | 212.6 | 204.5 | top |  |
| 8 | Wildkeeper's Cord (278204) | 201.7 |  |  |  | 201.7 | 201.9 | 127.8 | 211.1 | 179.2 | top |  |
| 9 | Shadowcraft Belt (16713) | 171.7 |  |  | 18.8 | 190.5 | 173.0 | 164.0 | 200.7 | 192.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Veilpiercer Girdle (280070) | 177.4 |  |  |  | 177.4 | 146.6 | 140.4 | 199.3 | 183.6 | top |  |
| 11 | Cadaverous Belt (14636) | 168.7 |  |  | 28.9 | 197.6 | 198.1 | 190.7 | 199.2 | 183.2 | top |  |
| 12 | Highlander's Leather Girdle (20045) | 179.9 |  |  | 18.7 | 198.5 | 187.2 | 180.2 | 195.6 | 182.2 | top |  |
| 13 | Vosh'gajin's Strand (13962) | 185.6 |  |  |  | 185.6 | 162.9 | 135.1 | 196.4 | 176.1 | top |  |
| 14 | Serpentine Sash (13118) | 185.9 |  |  |  | 185.9 | 168.3 | 161.0 | 195.8 | 187.8 | top |  |
| 15 | Belt of the Trickster (22325) | 177.9 |  |  |  | 177.9 | 150.6 | 134.9 | 194.0 | 188.0 | top |  |
| 16 | Dinosaur Hide Belt (287040) | 184.1 |  |  |  | 184.1 | 168.0 | 163.5 | 192.6 | 180.4 | top, guide |  |
| 17 | Frostbite Girdle (14502) | 179.9 |  |  |  | 179.9 | 160.7 | 152.0 | 190.6 | 182.1 | top |  |
| 18 | Girdle of Beastial Fury (11686) | 176.9 |  |  |  | 176.9 | 163.6 | 164.5 | 187.8 | 172.3 | top |  |
| 19 | Stormpike Leather Girdle (19093) | 180.3 |  |  |  | 180.3 | 167.4 | 162.9 | 187.3 | 177.7 | top |  |
| 20 | Nagmara's Whipping Belt (11866) | 166.3 |  |  |  | 166.3 | 145.4 | 146.0 | 182.3 | 165.1 | top |  |
| 21 | Cloudrunner Girdle (13252) | 165.4 |  |  |  | 165.4 | 148.6 | 137.8 | 176.8 | 165.0 | top, guide |  |
| 22 | Adventurer's Belt of the Beast (10259, suffix 990373) | 154.5 |  |  |  | 154.5 | 143.6 | 140.1 | 160.0 | 150.5 | top |  |
| 23 | Supreme Sash of the Beast (15434, suffix 990373) | 153.9 |  |  |  | 153.9 | 143.1 | 139.6 | 159.4 | 150.1 | top |  |
| 25 | Hivethrasher's Girdle (275614) | 157.4 |  |  |  | 157.4 | 147.2 | 145.4 | 161.8 | 151.4 | top, guide |  |
| 26 | Feralheart Sash (226772) | 147.1 |  |  | 13.5 | 160.6 | 142.9 | 133.7 | 153.5 | 141.6 | set partner |  |
| 28 | Flamescarred Girdle (13526) | 151.8 |  |  |  | 151.8 | 142.8 | 141.4 | 157.7 | 139.0 | top |  |
| 30 | Highlander's Lizardhide Girdle (20046) | 142.3 |  |  | 10.7 | 153.0 | 134.2 | 124.8 | 145.4 | 132.4 | set partner |  |
| 55 | Feralheart Cord (226780) | 107.3 |  |  | 13.5 | 120.8 | 113.9 | 112.0 | 117.4 | 103.8 | set partner |  |
| 61 | Wildheart Belt (16716) | 92.5 |  |  | 20.0 | 112.5 | 104.3 | 101.8 | 108.2 | 95.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Dreadmist Belt (16702) | 69.3 |  |  | 8.4 | 77.7 | 72.9 | 72.9 | 75.6 | 67.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Magister's Belt (16685) | 57.3 |  |  | 8.4 | 65.8 | 58.4 | 56.7 | 62.1 | 54.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Devout Belt (16696) | 49.3 |  |  | 8.4 | 57.8 | 49.5 | 47.9 | 52.6 | 46.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (34 of 1316 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greatbear Legguards (278958) | 379.7 |  |  |  | 379.7 | 360.6 | 277.3 | 412.9 | 376.0 | top, current | yes |
| 2 | Grovekeeper Leggings (280989) | 345.2 |  |  | 27.8 | 373.0 | 335.2 | 326.2 | 398.8 | 375.8 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Nightsaber Leggings (279488) | 355.9 |  |  |  | 355.9 | 326.2 | 261.0 | 383.9 | 357.7 | top |  |
| 4 | Sentinel's Leather Pants (22749) | 365.3 |  |  |  | 365.3 | 318.6 | 296.2 | 381.6 | 367.2 | top |  |
| 5 | Grovekeeper Leggings (273896) | 320.0 |  |  | 27.8 | 347.8 | 313.5 | 305.0 | 371.1 | 349.9 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Feralheart Legguards (226799) | 328.0 |  |  | 13.5 | 341.4 | 308.9 | 307.5 | 363.3 | 339.3 | top, guide |  |
| 7 | Dusksong Dungarees (278294) | 322.6 |  |  |  | 322.6 | 278.4 | 253.4 | 337.9 | 324.6 | top |  |
| 8 | Leggings of Forgotten Duty (278248) | 310.8 |  |  |  | 310.8 | 286.9 | 251.6 | 337.5 | 300.0 | top |  |
| 9 | Grovekeeper Kilt (280995) | 302.7 |  |  | 14.3 | 317.0 | 291.5 | 282.5 | 323.4 | 305.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Plaguehound Leggings (18736) | 287.2 |  |  |  | 287.2 | 255.0 | 181.7 | 318.7 | 296.3 | top |  |
| 11 | Sentinel's Lizardhide Pants (22750) | 305.2 |  |  |  | 305.2 | 283.5 | 279.5 | 306.8 | 284.3 | top |  |
| 12 | Leggings of the White Summit (278319) | 303.1 |  |  |  | 303.1 | 290.2 | 286.4 | 299.2 | 277.4 | top |  |
| 13 | Grovekeeper Kilt (273888) | 282.7 |  |  | 14.3 | 297.0 | 273.1 | 264.7 | 302.9 | 285.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Warstrife Leggings (11821) | 282.1 |  |  |  | 282.1 | 258.9 | 238.0 | 302.6 | 275.7 | top, guide |  |
| 15 | Blademaster Leggings (12963) | 281.6 |  |  |  | 281.6 | 279.8 | 181.1 | 294.8 | 252.9 | top |  |
| 16 | Warbear Woolies (15065) | 277.0 |  |  |  | 277.0 | 255.3 | 244.2 | 290.5 | 277.0 | top, guide |  |
| 17 | Devilsaur Leggings (15062) | 232.4 |  |  | 45.6 | 278.0 | 266.0 | 257.6 | 275.0 | 256.7 | top |  |
| 18 | Shadowcraft Pants (16709) | 237.9 |  |  | 18.8 | 256.7 | 224.8 | 206.0 | 275.2 | 262.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Leggings of Freedom and Sorrow (270115) | 246.9 |  |  |  | 246.9 | 208.2 | 196.7 | 272.8 | 254.7 | top |  |
| 20 | Cadaverous Leggings (14638) | 235.9 |  |  | 28.9 | 264.8 | 264.6 | 256.9 | 266.5 | 243.3 | top |  |
| 21 | Feralheart Trousers (226791) | 242.9 |  |  | 13.5 | 256.4 | 238.2 | 230.9 | 260.8 | 242.5 | top |  |
| 22 | Defias Enforcer's Legguards (276746) | 228.9 |  |  |  | 228.9 | 211.8 | 141.9 | 251.1 | 225.4 | unvalued: set not in the sim |  |
| 25 | Cabochon-Stitched Leggings (278663) | 239.1 |  |  |  | 239.1 | 216.1 | 207.5 | 229.0 | 207.8 | top |  |
| 33 | Grovekeeper Trousers (281001) | 185.7 |  |  | 31.8 | 217.4 | 207.0 | 203.9 | 212.2 | 189.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 35 | Stormshroud Pants (15057) | 204.6 |  |  | 6.3 | 210.9 | 190.2 | 150.9 | 208.3 | 187.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 38 | Grovekeeper Trousers (273884) | 175.3 |  |  | 31.8 | 207.1 | 197.1 | 194.4 | 202.1 | 180.5 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 47 | Wildheart Kilt (16719) | 176.0 |  |  | 20.0 | 196.1 | 188.8 | 186.3 | 192.8 | 172.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Grovekeeper Legguards (280971) | 183.6 |  |  | 0.4 | 184.0 | 173.5 | 170.3 | 178.8 | 155.8 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 68 | Grovekeeper Legguards (273892) | 173.2 |  |  | 0.4 | 173.6 | 163.6 | 160.8 | 168.7 | 147.1 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 75 | Feralheart Pants (226787) | 152.3 |  |  | 13.5 | 165.8 | 156.8 | 152.4 | 162.1 | 140.7 | set partner |  |
| 77 | Feralheart Kilt (226779) | 148.2 |  |  | 13.5 | 161.7 | 152.9 | 147.8 | 158.0 | 136.6 | set partner |  |
| 87 | Magister's Leggings (16687) | 134.7 |  |  | 8.4 | 143.1 | 140.7 | 96.1 | 147.0 | 126.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Dreadmist Leggings (16699) | 105.2 |  |  | 8.4 | 113.6 | 106.7 | 107.8 | 109.4 | 99.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Devout Skirt (16694) | 93.8 |  |  | 8.4 | 102.2 | 95.0 | 94.9 | 98.0 | 88.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (36 of 1109 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 268.9 |  |  | 27.8 | 296.7 | 281.9 | 243.3 | 318.0 | 285.9 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Ashleaf Treads (278409) | 293.2 |  |  |  | 293.2 | 281.8 | 230.5 | 315.1 | 280.1 | top |  |
| 3 | Stillwater Striders (278930) | 279.1 |  |  |  | 279.1 | 238.0 | 215.0 | 292.9 | 284.0 | top |  |
| 4 | Grovekeeper Treads (273899) | 244.4 |  |  | 27.8 | 272.2 | 259.2 | 225.2 | 290.9 | 261.7 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Grovekeeper Sandals (280996) | 254.4 |  |  | 14.3 | 268.7 | 240.9 | 228.1 | 281.1 | 269.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 6 | Drudge Boots (21532) | 267.2 |  |  |  | 267.2 | 245.9 | 234.9 | 279.5 | 263.8 | top |  |
| 7 | Foreststalker Treads (278480) | 268.9 |  |  |  | 268.9 | 234.6 | 216.7 | 278.1 | 267.2 | top |  |
| 8 | Boots of Hidden Tracks (278503) | 262.9 |  |  |  | 262.9 | 236.3 | 225.2 | 276.8 | 262.6 | top |  |
| 9 | Feralheart Treads (226803) | 243.0 |  |  | 13.5 | 256.5 | 239.7 | 239.4 | 266.2 | 249.5 | top, guide |  |
| 10 | Grovekeeper Sandals (273891) | 230.5 |  |  | 14.3 | 244.8 | 219.9 | 207.9 | 256.2 | 244.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Summitrider Footpads (278274) | 243.9 |  |  |  | 243.9 | 245.2 | 156.2 | 256.0 | 217.3 | top |  |
| 12 | Ash Covered Boots (18716) | 217.8 |  |  |  | 217.8 | 196.5 | 169.2 | 235.9 | 216.7 | top, guide |  |
| 13 | Shadowcraft Boots (16711) | 197.5 |  |  | 18.8 | 216.3 | 191.4 | 160.3 | 234.6 | 222.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Highlander's Leather Boots (20052) | 205.3 |  |  | 18.7 | 224.0 | 208.1 | 201.6 | 232.8 | 218.5 | top |  |
| 15 | Boots of Ferocity (22472) | 213.1 |  |  |  | 213.1 | 188.1 | 181.8 | 230.6 | 214.1 | top, guide |  |
| 16 | Grovekeeper Stompers (281002) | 187.9 |  |  | 31.8 | 219.7 | 217.7 | 165.7 | 225.3 | 195.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 17 | Dawn Treaders (19052) | 212.7 |  |  |  | 212.7 | 194.6 | 187.5 | 222.6 | 211.6 | top |  |
| 18 | Dunestalker's Boots (20715) | 208.1 |  |  |  | 208.1 | 184.4 | 170.6 | 222.2 | 212.0 | top |  |
| 19 | Feralheart Walkers (226794) | 202.7 |  |  | 13.5 | 216.2 | 197.3 | 189.3 | 221.2 | 207.8 | top |  |
| 20 | Grovewalker Treads (278211) | 201.1 |  |  |  | 201.1 | 176.7 | 158.1 | 216.9 | 204.9 | top |  |
| 21 | Mongoose Boots (18506) | 194.8 |  |  |  | 194.8 | 166.0 | 148.2 | 211.9 | 203.1 | top |  |
| 23 | Grovekeeper Stompers (273887) | 170.4 |  |  | 31.8 | 202.2 | 200.3 | 153.0 | 207.2 | 180.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 24 | Highlander's Lizardhide Boots (20053) | 192.1 |  |  | 10.7 | 202.8 | 188.5 | 184.3 | 206.6 | 191.2 | top |  |
| 25 | Cadaverous Walkers (14641) | 176.2 |  |  | 28.9 | 205.0 | 203.1 | 205.8 | 204.8 | 187.7 | top, guide |  |
| 29 | Coal Miner Boots (18043) | 182.7 |  |  |  | 182.7 | 171.2 | 171.9 | 190.6 | 171.8 | top |  |
| 39 | Pads of the Dread Wolf (13210) | 168.3 |  |  |  | 168.3 | 167.1 | 167.8 | 168.5 | 152.7 | top |  |
| 50 | Defias Enforcer's Prowlers (287021) | 153.7 |  |  |  | 153.7 | 152.3 | 153.7 | 153.6 | 139.3 | unvalued: set not in the sim |  |
| 55 | Grovekeeper Boots (280967) | 145.6 |  |  | 0.4 | 146.1 | 135.0 | 132.2 | 140.1 | 122.1 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 63 | Feralheart Galoshes (226774) | 121.9 |  |  | 13.5 | 135.4 | 127.2 | 123.4 | 131.6 | 114.7 | set partner |  |
| 64 | Grovekeeper Boots (273895) | 132.3 |  |  | 0.4 | 132.7 | 122.6 | 119.6 | 127.3 | 110.5 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 67 | Feralheart Sandals (226781) | 117.4 |  |  | 13.5 | 130.9 | 123.6 | 119.7 | 127.9 | 110.9 | set partner |  |
| 70 | Wildheart Boots (16715) | 104.9 |  |  | 20.0 | 124.9 | 119.3 | 115.8 | 122.9 | 107.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Dreadmist Sandals (16704) | 99.0 |  |  | 8.4 | 107.5 | 103.4 | 106.6 | 104.8 | 97.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Devout Sandals (16691) | 70.0 |  |  | 8.4 | 78.4 | 73.4 | 73.2 | 75.6 | 67.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Magister's Boots (16682) | 65.4 |  |  | 8.4 | 73.8 | 67.5 | 66.5 | 70.1 | 62.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Stormcloth Boots (10039) | 63.2 |  |  |  | 63.2 | 62.2 | 63.4 | 62.9 | 56.8 | unvalued: set not in the sim |  |

## finger (37 of 994 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 169.8 |  |  |  | 169.8 | 162.2 | 85.8 | 191.5 | 178.5 | top, current | yes |
| 2 | Nordrassil's Ward (279518) | 138.5 |  |  |  | 138.5 | 121.1 | 130.4 | 151.6 | 144.6 | top |  |
| 3 | Cutthroat's Signet (272408) | 132.9 |  |  |  | 132.9 | 121.7 | 67.3 | 151.2 | 144.2 | top, guide |  |
| 4 | Don Julio's Band (19325) | 146.3 |  |  |  | 146.3 | 141.1 | 90.2 | 150.8 | 141.0 | top, guide |  |
| 5 | Warden's Signet of Ferocity (275981) | 141.6 |  |  |  | 141.6 | 147.4 | 105.9 | 149.4 | 137.9 | top |  |
| 6 | Warden's Signet of Vigilance (275984) | 129.1 |  |  |  | 129.1 | 132.4 | 62.5 | 147.4 | 130.7 | top, current | yes |
| 7 | Ring of Root and Star (278506) | 134.2 |  |  |  | 134.2 | 117.7 | 121.0 | 145.2 | 145.1 | top |  |
| 8 | Band of the Better Half (284716) | 117.9 |  |  |  | 117.9 | 144.3 | 58.7 | 123.6 | 109.0 | top, unvalued: set not in the sim |  |
| 9 | Watcher's Signet of Ferocity (275976) | 132.7 |  |  |  | 132.7 | 138.4 | 96.3 | 140.5 | 129.0 | top |  |
| 10 | Watcher's Signet of Vigilance (275980) | 121.8 |  |  |  | 121.8 | 125.2 | 54.4 | 140.3 | 123.5 | top |  |
| 11 | Myrmidon's Signet (2246) | 122.4 |  |  |  | 122.4 | 114.5 | 118.8 | 126.1 | 128.2 | top |  |
| 12 | Tracker's Signet of Vigilance (275975) | 109.7 |  |  |  | 109.7 | 115.3 | 43.8 | 126.6 | 110.4 | top |  |
| 13 | Tracker's Signet of Ferocity (275972) | 117.5 |  |  |  | 117.5 | 123.1 | 79.7 | 125.5 | 114.0 | top |  |
| 14 | Ring of Last Light (278311) | 124.9 |  |  |  | 124.9 | 115.0 | 114.6 | 120.4 | 122.1 | top |  |
| 15 | Band of the Bound Wyrm (278395) | 112.5 |  |  |  | 112.5 | 118.4 | 65.4 | 121.9 | 108.2 | top |  |
| 16 | Protector's Band (19514) | 108.9 |  |  |  | 108.9 | 96.8 | 95.2 | 116.2 | 119.6 | top |  |
| 17 | Ring of Awareness (272409) | 102.3 |  |  |  | 102.3 | 83.0 | 87.7 | 117.6 | 112.4 | top, guide |  |
| 18 | Initiate's Signet of Ferocity (275968) | 108.5 |  |  |  | 108.5 | 114.1 | 70.1 | 116.7 | 105.2 | top |  |
| 19 | Nighthunt Signet (278547) | 104.7 |  |  |  | 104.7 | 93.0 | 91.0 | 111.1 | 110.6 | top |  |
| 20 | Innervating Band (18701) | 95.0 |  |  |  | 95.0 | 77.4 | 72.2 | 105.0 | 109.9 | top |  |
| 21 | Band of the Steadfast Hero (22331) | 97.2 |  |  |  | 97.2 | 82.1 | 87.6 | 108.8 | 104.7 | top, guide |  |
| 22 | Ezra's Seal of Authenticity (276396) | 102.0 |  |  |  | 102.0 | 97.0 | 94.5 | 108.0 | 103.4 | top |  |
| 23 | Drakeclaw Band of the Monkey (10795, suffix 609) | 93.4 |  |  |  | 93.4 | 72.9 | 70.4 | 107.0 | 107.9 | top |  |
| 25 | Naglering (11669) | 69.2 | 29.0 |  |  | 98.3 | 87.1 | 91.9 | 106.6 | 102.0 | top, guide |  |
| 26 | Initiate's Signet of Vigilance (275971) | 90.4 |  |  |  | 90.4 | 98.3 | 25.2 | 105.7 | 90.1 | top |  |
| 27 | Basaltus' Seal (278269) | 94.4 |  |  |  | 94.4 | 80.8 | 87.8 | 103.7 | 100.3 | top |  |
| 29 | Blackstone Ring (17713) | 93.9 |  |  |  | 93.9 | 99.6 | 54.0 | 102.4 | 90.9 | top |  |
| 32 | Ring of Violet Diamonds (278921) | 74.6 |  |  |  | 74.6 | 97.1 | 22.7 | 79.9 | 67.7 | top |  |
| 34 | Band of Flesh (13373) | 93.9 |  |  |  | 93.9 | 90.2 | 96.5 | 94.8 | 94.6 | top, guide |  |
| 37 | Band of the Ogre King (18522) | 87.3 |  |  |  | 87.3 | 87.8 | 95.1 | 86.3 | 86.2 | top |  |
| 43 | Ring of Feral Hunger (279512) | 87.7 |  |  |  | 87.7 | 84.6 | 91.3 | 84.0 | 84.1 | top |  |
| 44 | Ouroboros Ring (260216) | 82.1 |  |  |  | 82.1 | 82.2 | 90.0 | 81.3 | 78.4 | top, guide |  |
| 46 | Theramore Signet (271908) | 80.9 |  |  |  | 80.9 | 80.8 | 88.4 | 79.6 | 79.5 | top |  |
| 56 | Ring of Demonic Potency (18315) | 70.0 |  |  |  | 70.0 | 54.5 | 58.2 | 81.7 | 77.7 | guide |  |
| 76 | Signet of the Soulless Rider (284102) | 62.5 |  |  |  | 62.5 | 66.1 | 43.4 | 67.0 | 61.2 | unvalued: set not in the sim |  |
| 83 | Ring of Protection (15855) | 55.0 |  |  |  | 55.0 | 54.7 | 60.7 | 54.6 | 50.3 | guide |  |
| 157 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (68 of 119 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 285.8 |  |  | 285.8 | 285.8 | 285.8 | 285.8 | 285.8 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 45.7 | 124.2 |  |  | 169.9 | 159.4 | 152.8 | 166.3 | 168.0 | top |  |
| 3 | Everlook Pathcarver (274759) | 0.0 | 150.0 |  |  | 150.0 | 150.7 | 150.0 | 150.0 | 150.0 | top |  |
| 4 | Everlook Delivery Bot (274760) | 0.0 | 139.7 |  |  | 139.7 | 139.7 | 139.7 | 139.7 | 139.7 | top |  |
| 5 | Flamebreak Talisman (280071) | 25.2 | 97.5 |  |  | 122.7 | 126.0 | 126.2 | 120.0 | 117.8 | top |  |
| 6 | Darkmoon Card: Heroism (19287) | 0.0 | 114.7 |  |  | 114.7 | 114.7 | 114.7 | 114.7 | 114.7 | top |  |
| 7 | Adaptive Combat Assistant (272437) | 27.7 | 61.5 |  |  | 89.2 | 112.6 | 28.1 | 95.2 | 81.8 | top, current | yes |
| 8 | Seed of Eternity (278208) | 84.3 |  |  |  | 84.3 | 62.3 | 65.8 | 101.4 | 95.7 | top |  |
| 9 | Smokey's Lighter (13171) | 0.0 | 97.7 |  |  | 97.7 | 97.7 | 97.7 | 97.7 | 97.7 | top |  |
| 10 | Heart of Wyrmthalak (22321) | 19.3 | 67.8 |  |  | 87.0 | 89.5 | 89.7 | 84.9 | 83.3 | top, guide |  |
| 11 | Onyxia Blood Talisman (18406) | 75.2 |  |  |  | 75.2 | 62.7 | 62.7 | 85.6 | 77.8 | top |  |
| 12 | Defender's Grip Stabilizer (272440) | 62.1 |  |  |  | 62.1 | 33.9 | 33.2 | 85.4 | 77.9 | top, guide |  |
| 13 | Darkmoon Card: Maelstrom (19289) | 0.0 | 80.4 |  |  | 80.4 | 80.4 | 80.4 | 80.4 | 80.4 | top, guide |  |
| 14 | Stormpike Insignia Rank 6 (17904) | 73.1 |  |  |  | 73.1 | 78.3 | 44.1 | 79.3 | 67.9 | top, unvalued: unmodelled use |  |
| 15 | Eye of the Beast (13968) | 45.7 | 33.4 |  |  | 79.1 | 68.5 | 61.9 | 75.4 | 77.1 | top |  |
| 16 | Golden Banana (270226) | 0.0 | 68.8 |  |  | 68.8 | 68.8 | 68.8 | 68.8 | 68.8 | top |  |
| 17 | Prism of Duality (278304) | 54.8 |  |  |  | 54.8 | 61.1 | 1.9 | 65.5 | 51.8 | top |  |
| 18 | Mark of the Chosen (17774) | 0.0 | 60.6 |  |  | 60.6 | 60.6 | 60.6 | 60.6 | 60.6 | top, guide |  |
| 19 | Cleansed Vilebranch Medallion (270275) | 50.4 |  |  |  | 50.4 | 54.5 | 20.9 | 56.6 | 48.6 | top, guide |  |
| 20 | Smolderweb's Eye (13213) | 45.6 |  |  |  | 45.6 | 51.1 | 1.6 | 54.6 | 43.1 | top |  |
| 21 | Hand of Justice (11815) | 15.8 | 36.8 |  |  | 52.6 | 53.0 | 53.7 | 52.6 | 52.6 | top, guide |  |
| 22 | The Lion Horn of Stormwind (14557) | 38.2 |  |  |  | 38.2 | 20.9 | 20.4 | 52.5 | 47.9 | guide |  |
| 23 | Talisman of Arathor (20071) | 43.9 |  |  |  | 43.9 | 43.4 | 48.3 | 42.9 | 42.9 | top, unvalued: unmodelled use |  |
| 24 | Behemoth Bones (280065) | 44.8 |  |  |  | 44.8 | 45.8 | 48.0 | 44.8 | 44.7 | top |  |
| 25 | Volunteer's Lucky Seal (271906) | 42.5 |  |  |  | 42.5 | 43.0 | 47.1 | 41.0 | 40.5 | top |  |
| 27 | Counterattack Lodestone (18537) | 39.5 |  |  |  | 39.5 | 40.5 | 42.4 | 39.5 | 39.4 | top |  |
| 29 | Talisman of Arathor (21117) | 36.5 |  |  |  | 36.5 | 36.2 | 40.3 | 35.7 | 35.7 | unvalued: unmodelled use |  |
| 32 | Mark of Tyranny (13966) | 36.5 |  |  |  | 36.5 | 39.2 | 22.1 | 39.6 | 33.9 | guide |  |
| 33 | Stormpike Insignia Rank 3 (17901) | 36.5 |  |  |  | 36.5 | 39.2 | 22.1 | 39.6 | 33.9 | unvalued: unmodelled use |  |
| 34 | Stormpike Insignia Rank 4 (17902) | 36.5 |  |  |  | 36.5 | 39.2 | 22.1 | 39.6 | 33.9 | unvalued: unmodelled use |  |
| 35 | Stormpike Insignia Rank 5 (17903) | 36.5 |  |  |  | 36.5 | 39.2 | 22.1 | 39.6 | 33.9 | unvalued: unmodelled use |  |
| 36 | Arena Grand Master (19024) | 36.5 |  |  |  | 36.5 | 39.2 | 22.1 | 39.6 | 33.9 | unvalued: unmodelled use |  |
| 40 | Force of Will (11810) | 19.1 | 8.6 |  |  | 27.7 | 19.0 | 18.8 | 34.9 | 32.6 | guide |  |
| 42 | Vigilance Charm (18370) | 28.4 |  |  |  | 28.4 | 29.1 | 30.5 | 28.4 | 28.4 | guide |  |
| 43 | Hyper-Radiant Flame Reflector (18638) | 26.7 |  |  |  | 26.7 | 30.1 | 30.4 | 23.8 | 21.5 | unvalued: unmodelled use |  |
| 44 | Cannonball Runner (13382) | 22.8 |  |  |  | 22.8 | 25.5 | 0.8 | 27.3 | 21.6 | guide: unmodelled use |  |
| 45 | Bolt's Charged Eyeball (280032) | 0.0 | 26.5 |  |  | 26.5 | 26.5 | 26.5 | 26.5 | 26.5 | guide |  |
| 55 | Smoking Heart of the Mountain (11811) | 10.4 |  |  |  | 10.4 | 12.0 | 11.9 | 9.3 | 8.4 | guide |  |
| 61 | Infernal Lasso (219345) | 1.6 |  |  |  | 1.6 | 1.7 | 1.8 | 1.6 | 1.6 | unvalued: unmodelled use |  |
| 69 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.5 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 77 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 78 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 106 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 114 | Thunderbrew's Boot Flask (744) | -0.1 |  |  |  | -0.1 | -0.1 | -0.1 | -0.1 | -0.1 | unvalued: unmodelled use |  |
| 115 | Ankh of Life (1713) | -0.2 |  |  |  | -0.2 | -0.2 | -0.2 | -0.2 | -0.2 | unvalued: unmodelled use |  |

## mainhand (63 of 883 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 66.2 | 484.6 |  |  | 550.8 | 546.1 | 545.4 | 554.4 | 555.9 | top, top two-hand, guide |  |
| 2 | Sorlandris, Branch of a Thousand Shapes (278477) | 214.2 |  |  |  | 214.2 | 181.3 | 176.3 | 225.9 | 233.8 | top, top two-hand |  |
| 3 | Worldspine Maul (278427) | 222.2 |  |  |  | 222.2 | 212.2 | 221.3 | 216.0 | 217.6 | top, top two-hand, current | yes |
| 4 | Ancient Verdict (278991) | 199.9 |  |  |  | 199.9 | 185.7 | 199.8 | 210.1 | 205.9 | top, top two-hand |  |
| 5 | The Unstoppable Force (19323) | 204.7 |  |  |  | 204.7 | 184.2 | 180.5 | 196.0 | 199.4 | top, top two-hand, guide: unmodelled chance on hit |  |
| 6 | Ironbark Staff (20069) | 199.2 |  |  |  | 199.2 | 172.9 | 169.6 | 186.6 | 186.6 | top, top two-hand |  |
| 7 | Impervious Giant (11921) | 184.4 |  |  |  | 184.4 | 173.2 | 121.8 | 186.5 | 176.7 | top, top two-hand, guide |  |
| 8 | Hammer of Thundering Hooves (280018) | 176.1 |  |  |  | 176.1 | 166.6 | 170.2 | 171.1 | 172.7 | top, top two-hand |  |
| 9 | Abysswalker Greathammer (280206) | 161.7 |  |  |  | 161.7 | 162.6 | 176.0 | 159.7 | 159.6 | top, top two-hand |  |
| 10 | Unyielding Maul (18531) | 142.6 |  |  |  | 142.6 | 118.4 | 127.7 | 161.8 | 148.5 | top, top two-hand, guide |  |
| 11 | Fierce Mauler of the Beast (15266, suffix 990574) | 144.2 |  |  |  | 144.2 | 131.4 | 134.4 | 150.5 | 154.0 | top |  |
| 11 | Fierce Mauler of the Monkey (15266, suffix 635) | 140.3 |  |  |  | 140.3 | 118.9 | 115.6 | 151.8 | 157.5 | top |  |
| 12 | Brutehammer of the Beast (15267, suffix 990574) | 144.2 |  |  |  | 144.2 | 131.4 | 134.4 | 150.5 | 154.0 | top |  |
| 12 | Brutehammer of the Monkey (15267, suffix 635) | 140.3 |  |  |  | 140.3 | 118.9 | 115.6 | 151.8 | 157.5 | top, top two-hand |  |
| 13 | Ironfoe (11684) | 0.0 | 151.0 |  |  | 151.0 | 151.0 | 151.0 | 151.0 | 151.0 | top, top one-hand |  |
| 14 | Painbringer of the Monkey (15265, suffix 632) | 132.5 |  |  |  | 132.5 | 112.3 | 109.2 | 143.4 | 148.8 | top |  |
| 15 | Magus Long Staff of the Monkey (15276, suffix 632) | 132.5 |  |  |  | 132.5 | 112.3 | 109.2 | 143.4 | 148.8 | top |  |
| 16 | Solstice Staff of the Beast (15278, suffix 990542) | 137.7 |  |  |  | 137.7 | 124.9 | 127.3 | 144.1 | 147.6 | top |  |
| 16 | Solstice Staff of the Monkey (15278, suffix 632) | 132.5 |  |  |  | 132.5 | 112.3 | 109.2 | 143.4 | 148.8 | top |  |
| 17 | Lord Valthalak's Staff of Command (22335) | 146.1 |  |  |  | 146.1 | 143.5 | 103.2 | 147.5 | 136.2 | top, top two-hand |  |
| 18 | Hand of the Zealous (276397) | 146.8 |  |  |  | 146.8 | 130.2 | 133.1 | 136.9 | 138.8 | top, top two-hand |  |
| 19 | Headmaster's Charge (13937) | 127.9 | 4.2 |  |  | 132.0 | 131.9 | 145.1 | 129.5 | 129.2 | top, top two-hand |  |
| 20 | Backbreaker of the Monkey (15264, suffix 629) | 124.7 |  |  |  | 124.7 | 105.7 | 102.8 | 134.9 | 140.0 | top |  |
| 21 | Alcaz Willcrusher (276732) | 139.1 |  |  |  | 139.1 | 132.6 | 111.6 | 138.6 | 134.5 | top |  |
| 22 | Fist of Omokk (13167) | 126.3 |  |  |  | 126.3 | 127.9 | 136.8 | 125.4 | 125.2 | top, top two-hand |  |
| 23 | Slavedriver's Cane (13372) | 126.3 |  |  |  | 126.3 | 127.9 | 136.8 | 125.4 | 125.2 | top |  |
| 24 | Wild Malleus (260215) | 126.3 |  |  |  | 126.3 | 114.0 | 114.2 | 133.2 | 136.7 | top |  |
| 25 | Greenhammer (279261) | 122.6 |  |  |  | 122.6 | 118.2 | 69.0 | 136.3 | 127.5 | top one-hand, top, guide |  |
| 28 | Blanchard's Stout (13046) | 119.1 |  |  |  | 119.1 | 120.9 | 129.9 | 117.1 | 116.4 | top |  |
| 29 | Twig of the World Tree (13047) | 116.4 |  |  |  | 116.4 | 116.6 | 127.1 | 114.7 | 114.6 | top |  |
| 30 | Pylon Poker (287046) | 116.5 |  |  |  | 116.5 | 123.5 | 77.6 | 125.5 | 113.9 | top |  |
| 31 | Scarlet Bonebreaker (276403) | 112.8 |  |  |  | 112.8 | 112.7 | 123.5 | 111.0 | 110.9 | top |  |
| 37 | Dream's Divide (279513) | 107.5 |  |  |  | 107.5 | 110.7 | 66.6 | 113.5 | 101.9 | top one-hand |  |
| 40 | Stormwraith's Talon (278220) | 102.5 |  |  |  | 102.5 | 89.8 | 89.1 | 103.8 | 106.5 | top one-hand |  |
| 44 | Mastersmith's Hammer (18048) | 96.2 |  |  |  | 96.2 | 101.8 | 57.2 | 104.2 | 92.5 | top one-hand |  |
| 48 | Sageclaw (20070) | 97.4 |  |  |  | 97.4 | 87.5 | 85.5 | 93.0 | 93.7 | top one-hand |  |
| 51 | Spire of the Stoneshaper (12532) | 93.4 |  |  |  | 93.4 | 87.0 | 95.6 | 87.1 | 87.2 | unvalued: unmodelled use |  |
| 52 | Deepscar Knucklebreaker (278555) | 94.1 |  |  |  | 94.1 | 88.9 | 92.1 | 91.2 | 92.0 | top one-hand |  |
| 54 | Shadowblade (2163) | 66.4 | 11.7 |  |  | 78.0 | 77.5 | 25.2 | 90.6 | 80.7 | top one-hand |  |
| 55 | Scarlet Kris (5267) | 78.0 |  |  |  | 78.0 | 66.1 | 64.2 | 84.3 | 87.5 | top one-hand |  |
| 57 | Sentinel's Blade (19546) | 72.1 |  |  |  | 72.1 | 56.9 | 51.3 | 81.0 | 85.2 | top one-hand |  |
| 58 | Bagh Nakh (250618) | 72.1 |  |  |  | 72.1 | 56.9 | 51.3 | 81.0 | 85.2 | top one-hand |  |
| 64 | Secare'alas, Edge of Shattering Skies (278461) | 74.9 |  |  |  | 74.9 | 79.9 | 33.8 | 83.2 | 71.7 | top one-hand |  |
| 65 | Grove Subjugator's Blade (287034) | 81.7 |  |  |  | 81.7 | 71.6 | 68.2 | 77.4 | 79.0 | top one-hand |  |
| 66 | Bloodfist (11744) | 37.7 | 37.5 |  |  | 75.2 | 75.4 | 78.6 | 74.7 | 74.7 | top one-hand |  |
| 73 | Timeworn Mace (18376) | 67.5 |  |  |  | 67.5 | 67.6 | 73.8 | 66.7 | 65.2 | top one-hand |  |
| 75 | Hammer of the Vesper (18683) | 66.6 |  |  |  | 66.6 | 66.7 | 72.7 | 65.6 | 65.6 | top one-hand |  |
| 77 | Willey's Back Scratcher (22404) | 64.9 |  |  |  | 64.9 | 65.0 | 70.9 | 64.0 | 63.9 | top one-hand |  |
| 79 | Mass of McGowan (13006) | 65.0 |  |  |  | 65.0 | 65.3 | 70.8 | 64.2 | 64.1 | top one-hand |  |
| 112 | Enchanted Azsharite Felbane Staff (10698) | 52.7 |  |  |  | 52.7 | 53.9 | 56.5 | 52.7 | 52.6 | unvalued: unmodelled use |  |
| 137 | Hammer of the Titans (12796) | 42.7 |  |  |  | 42.7 | 43.7 | 45.8 | 42.7 | 42.6 | unvalued: unmodelled chance on hit |  |
| 142 | Fist of Stone (17733) | 40.1 |  |  |  | 40.1 | 39.7 | 44.2 | 39.2 | 39.2 | unvalued: unmodelled chance on hit |  |
| 158 | Eskhandar's Right Claw (18203) | 0.0 | 16.9 |  | 15.9 | 32.8 | 32.8 | 32.8 | 32.8 | 32.8 | set partner |  |
| 175 | Enchanted Azsharite Felbane Dagger (10697) | 23.7 |  |  |  | 23.7 | 24.3 | 25.4 | 23.7 | 23.7 | unvalued: unmodelled use |  |
| 197 | Fist of the Damned (10804) | 9.5 |  |  |  | 9.5 | 5.2 | 5.1 | 13.1 | 12.0 | unvalued: unmodelled chance on hit |  |
| 209 | Fist of Stone (17943) | 5.9 |  |  |  | 5.9 | 5.9 | 6.5 | 6.0 | 4.8 | unvalued: unmodelled chance on hit |  |
| 211 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 213 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 214 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 215 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 216 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 218 | Malown's Slam (13393) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 220 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (42 of 725 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of the Bear (15941, suffix 1209) | 71.5 |  |  |  | 71.5 | 71.8 | 77.9 | 70.6 | 70.5 | top |  |
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 85.8 |  |  |  | 85.8 | 72.7 | 70.7 | 92.8 | 96.3 | top |  |
| 2 | Master's Rod of the Bear (15942, suffix 1209) | 71.5 |  |  |  | 71.5 | 71.8 | 77.9 | 70.6 | 70.5 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 85.8 |  |  |  | 85.8 | 72.7 | 70.7 | 92.8 | 96.3 | top |  |
| 3 | Eternal Rod of the Bear (15989, suffix 1209) | 71.5 |  |  |  | 71.5 | 71.8 | 77.9 | 70.6 | 70.5 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 85.8 |  |  |  | 85.8 | 72.7 | 70.7 | 92.8 | 96.3 | top |  |
| 4 | Tome of Knowledge (13385) | 88.5 |  |  |  | 88.5 | 76.5 | 76.1 | 91.4 | 94.1 | top |  |
| 5 | Elegant Scepter of the Bear (15940, suffix 1206) | 65.0 |  |  |  | 65.0 | 65.3 | 70.8 | 64.2 | 64.1 | top |  |
| 5 | Elegant Scepter of the Monkey (15940, suffix 611) | 78.0 |  |  |  | 78.0 | 66.1 | 64.2 | 84.3 | 87.5 | top |  |
| 6 | Bonecaster's Star of the Bear (15986, suffix 1206) | 65.0 |  |  |  | 65.0 | 65.3 | 70.8 | 64.2 | 64.1 | top |  |
| 6 | Bonecaster's Star of the Monkey (15986, suffix 611) | 78.0 |  |  |  | 78.0 | 66.1 | 64.2 | 84.3 | 87.5 | top |  |
| 7 | Astral Orb of the Bear (15987, suffix 1206) | 65.0 |  |  |  | 65.0 | 65.3 | 70.8 | 64.2 | 64.1 | top |  |
| 7 | Astral Orb of the Monkey (15987, suffix 611) | 78.0 |  |  |  | 78.0 | 66.1 | 64.2 | 84.3 | 87.5 | top |  |
| 8 | Resplendent Orb of the Bear (15988, suffix 1206) | 65.0 |  |  |  | 65.0 | 65.3 | 70.8 | 64.2 | 64.1 | top |  |
| 8 | Resplendent Orb of the Monkey (15988, suffix 611) | 78.0 |  |  |  | 78.0 | 66.1 | 64.2 | 84.3 | 87.5 | top |  |
| 9 | Abjurer's Crystal of the Bear (9944, suffix 1203) | 58.5 |  |  |  | 58.5 | 58.8 | 63.7 | 57.8 | 57.7 | top |  |
| 9 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 70.2 |  |  |  | 70.2 | 59.4 | 57.8 | 75.9 | 78.8 | top |  |
| 10 | Duskwoven Branch of the Bear (15936, suffix 1203) | 58.5 |  |  |  | 58.5 | 58.8 | 63.7 | 57.8 | 57.7 | top |  |
| 10 | Duskwoven Branch of the Monkey (15936, suffix 608) | 70.2 |  |  |  | 70.2 | 59.4 | 57.8 | 75.9 | 78.8 | top |  |
| 11 | Mystical Orb of the Bear (15938, suffix 1203) | 58.5 |  |  |  | 58.5 | 58.8 | 63.7 | 57.8 | 57.7 | top |  |
| 11 | Mystical Orb of the Monkey (15938, suffix 608) | 70.2 |  |  |  | 70.2 | 59.4 | 57.8 | 75.9 | 78.8 | top |  |
| 12 | Councillor's Scepter of the Bear (15939, suffix 1203) | 58.5 |  |  |  | 58.5 | 58.8 | 63.7 | 57.8 | 57.7 | top |  |
| 12 | Councillor's Scepter of the Monkey (15939, suffix 608) | 70.2 |  |  |  | 70.2 | 59.4 | 57.8 | 75.9 | 78.8 | top |  |
| 13 | Opulent Scepter of the Bear (15984, suffix 1203) | 58.5 |  |  |  | 58.5 | 58.8 | 63.7 | 57.8 | 57.7 | top |  |
| 13 | Opulent Scepter of the Monkey (15984, suffix 608) | 70.2 |  |  |  | 70.2 | 59.4 | 57.8 | 75.9 | 78.8 | top |  |
| 14 | Arachnidian Branch of the Bear (15985, suffix 1203) | 58.5 |  |  |  | 58.5 | 58.8 | 63.7 | 57.8 | 57.7 | top |  |
| 14 | Arachnidian Branch of the Monkey (15985, suffix 608) | 70.2 |  |  |  | 70.2 | 59.4 | 57.8 | 75.9 | 78.8 | top |  |
| 15 | Scepter of Interminable Focus (22329) | 71.8 |  |  |  | 71.8 | 60.9 | 29.5 | 70.4 | 66.6 | top |  |
| 16 | Insurgent's Manifesto (271932) | 66.7 |  |  |  | 66.7 | 63.6 | 70.5 | 63.4 | 63.5 | top |  |
| 17 | Gossamer Rod of the Monkey (7557, suffix 605) | 62.4 |  |  |  | 62.4 | 52.8 | 51.4 | 67.5 | 70.0 | top |  |
| 18 | Bloodwoven Rod of the Bear (15982, suffix 1200) | 52.0 |  |  |  | 52.0 | 52.3 | 56.6 | 51.3 | 51.3 | top |  |
| 18 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 62.4 |  |  |  | 62.4 | 52.8 | 51.4 | 67.5 | 70.0 | top |  |
| 19 | Gaea's Scepter of the Bear (15983, suffix 1200) | 52.0 |  |  |  | 52.0 | 52.3 | 56.6 | 51.3 | 51.3 | top |  |
| 19 | Gaea's Scepter of the Monkey (15983, suffix 605) | 62.4 |  |  |  | 62.4 | 52.8 | 51.4 | 67.5 | 70.0 | top |  |
| 20 | Skull of Burning Shadows (13524) | 60.5 |  |  |  | 60.5 | 67.7 | 18.4 | 67.8 | 55.1 | top |  |
| 21 | Despair's End (278405) | 58.9 |  |  |  | 58.9 | 53.7 | 59.4 | 54.3 | 54.4 | top |  |
| 22 | Brightly Glowing Stone (18523) | 53.2 |  |  |  | 53.2 | 52.8 | 58.6 | 52.1 | 52.0 | top |  |
| 23 | Insurgent's Manifesto (271933) | 54.7 |  |  |  | 54.7 | 52.0 | 57.7 | 52.0 | 52.0 | top |  |
| 31 | Furbolg Medicine Pouch (16768) | 36.5 |  |  |  | 36.5 | 36.2 | 40.3 | 35.7 | 35.7 | unvalued: unmodelled use |  |
| 33 | Ancient Cornerstone Grimoire (17067) | 39.2 |  |  |  | 39.2 | 33.9 | 37.2 | 34.7 | 34.9 | unvalued: unmodelled use |  |
| 36 | Book of the Dead (13353) | 35.5 |  |  |  | 35.5 | 29.6 | 32.7 | 30.8 | 31.0 | unvalued: unmodelled use |  |
| 72 | Lapidis Tankard of Tidesippe (4696) | -60.2 |  |  |  | -60.2 | -44.7 | -36.0 | -72.3 | -77.1 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 37.7 |  |  | 37.7 | 37.7 | 37.7 | 37.7 | 37.7 | top, guide |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 18.5 |  |  | 18.5 | 18.5 | 18.5 | 18.5 | 18.5 | top, guide |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, current | yes |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of the Wild Court (278460) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 11 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

