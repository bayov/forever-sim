# Shortlist: shaman_warden_max_survival

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `8fe0203670825e809238`, in 4m49s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.0% (below 8% hit), Defense 313.0 (below 440 Defense), miss+dodge+parry+block 55.1% (below uncrushable).

Final set: hit 8.5% (above 8% hit), Defense 360.0 (below 440 Defense), miss+dodge+parry+block 59.6% (below uncrushable).

Weights per point (the six largest):

- current: Parry 78.5867, Dodge 75.0995, Expertise 53.9714, Hit 27.1138, Crit 11.1449, Defense 9.3922
- below 8% hit: Parry 92.5057, Dodge 85.7435, Expertise 83.4150, Hit 68.1349, Crit 12.8037, Defense 11.9919
- above 8% hit: Parry 72.9823, Dodge 65.3546, Expertise 50.0552, Hit 15.5745, Crit 15.0013, Defense 8.8351
- below 440 Defense: Parry 100.7115, Dodge 99.0047, Expertise 41.3809, Hit 33.7270, Block 18.6005, Crit 14.2385
- above 440 Defense: Parry 82.4739, Dodge 77.2345, Expertise 46.5973, Hit 30.2749, Block 13.9667, Crit 11.2647
- below uncrushable: Parry 121.0385, Dodge 117.5046, Expertise 54.4396, Block 28.4729, Hit 28.0762, Defense 14.1158
- above uncrushable: Parry 86.0332, Dodge 82.4203, Expertise 42.1154, Hit 27.9721, Crit 12.2914, Defense 8.8482

## head (38 of 1924 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Roostkeeper's Visage (278273) | 388.5 |  |  |  | 388.5 | 481.7 | 381.2 | 393.7 | 379.3 | 434.2 | 379.5 | top |  |
| 2 | Crown of the Crescent Hunt (278302) | 365.4 |  |  |  | 365.4 | 439.8 | 372.8 | 432.5 | 373.2 | 471.5 | 402.1 | top |  |
| 3 | Mask of the Dreadmother (278936) | 370.3 |  |  |  | 370.3 | 448.5 | 368.4 | 415.2 | 373.8 | 467.4 | 389.0 | top |  |
| 4 | Howling Peak Helm (279515) | 347.3 |  |  |  | 347.3 | 414.7 | 353.8 | 403.2 | 351.8 | 434.7 | 377.1 | top |  |
| 5 | Helm of Narv (2245) | 361.7 |  |  |  | 361.7 | 432.3 | 367.1 | 405.1 | 367.7 | 416.7 | 383.4 | top, current | yes |
| 6 | Mask of Festering Madness (278237) | 313.5 |  |  |  | 313.5 | 425.2 | 305.0 | 384.3 | 331.8 | 409.0 | 350.1 | top |  |
| 7 | Spiritcaller Headdress (280963) | 306.0 |  |  | 20.7 | 326.8 | 410.1 | 317.3 | 335.1 | 315.8 | 314.2 | 326.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 8 | Outlaw's Collar (279253) | 324.0 |  |  |  | 324.0 | 391.9 | 334.5 | 382.6 | 338.3 | 395.8 | 355.3 | top |  |
| 9 | Helm of the Murkwatch (278417) | 310.5 |  |  |  | 310.5 | 392.6 | 302.4 | 315.8 | 303.9 | 298.2 | 306.6 | top |  |
| 10 | Beaststalker's Cap (16677) | 303.5 |  |  | 11.4 | 314.9 | 373.8 | 320.2 | 357.3 | 317.9 | 377.8 | 336.9 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Dinofrill Casque (280019) | 312.7 |  |  |  | 312.7 | 375.3 | 321.4 | 353.2 | 315.4 | 364.2 | 332.8 | top, guide |  |
| 12 | Spiritcaller Crown (280957) | 314.1 |  |  | 6.1 | 320.2 | 367.5 | 324.7 | 336.4 | 316.4 | 341.1 | 330.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 13 | Warbear Helm (252485) | 305.7 |  |  |  | 305.7 | 364.0 | 309.5 | 346.7 | 318.4 | 355.6 | 331.1 | top |  |
| 14 | Mask of the Unforgiven (13404) | 238.7 |  |  |  | 238.7 | 359.0 | 217.2 | 260.6 | 238.8 | 263.7 | 237.3 | top |  |
| 15 | Shapeshifter's Helm (270117) | 257.4 |  |  |  | 257.4 | 314.6 | 257.3 | 302.6 | 260.3 | 352.6 | 276.2 | top |  |
| 16 | Savage Gladiator Helm (11729) | 292.0 |  |  |  | 292.0 | 347.6 | 296.0 | 320.8 | 294.4 | 327.6 | 307.4 | top, guide: set not in the sim |  |
| 17 | Dreamcaller's Visage (278206) | 295.2 |  |  |  | 295.2 | 341.0 | 298.4 | 296.1 | 286.1 | 282.0 | 291.5 | top |  |
| 18 | Bone Ring Helm (14539) | 282.7 |  |  |  | 282.7 | 337.8 | 282.8 | 305.4 | 286.1 | 315.8 | 290.8 | top |  |
| 19 | Helmet of Ten Storms (16947) | 292.3 |  |  |  | 292.3 | 334.6 | 299.6 | 291.4 | 279.4 | 276.9 | 286.6 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Tattered Leather Hood (18698) | 248.3 |  |  |  | 248.3 | 334.4 | 239.6 | 283.4 | 258.9 | 281.4 | 263.9 | top |  |
| 21 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 273.9 |  |  |  | 273.9 | 330.4 | 278.8 | 314.1 | 277.1 | 333.9 | 295.0 | top |  |
| 22 | Backwood Helm (18421) | 270.6 |  |  |  | 270.6 | 322.9 | 279.5 | 310.7 | 270.8 | 329.6 | 290.9 | top, guide |  |
| 23 | Shadowcraft Cap (16707) | 242.5 |  |  | 11.4 | 253.9 | 304.9 | 258.2 | 301.7 | 265.3 | 324.2 | 281.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Masterwork Circlet of the Monkey (10272, suffix 635) | 263.1 |  |  |  | 263.1 | 317.3 | 267.8 | 300.9 | 265.6 | 319.5 | 282.8 | top |  |
| 25 | Mercurial Circlet of the Monkey (10160, suffix 635) | 261.8 |  |  |  | 261.8 | 315.7 | 266.4 | 299.7 | 264.5 | 318.3 | 281.6 | top |  |
| 26 | Spiritcaller Helmet (280951) | 277.3 |  |  | 2.8 | 280.1 | 317.5 | 283.7 | 277.4 | 268.9 | 267.0 | 274.8 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 27 | Magnificent Helmet of the Monkey (15670, suffix 635) | 260.4 |  |  |  | 260.4 | 314.1 | 265.0 | 298.4 | 263.3 | 317.1 | 280.3 | top |  |
| 32 | Face of The Five Thunders (227021) | 259.6 |  |  | 10.6 | 270.2 | 304.6 | 277.0 | 271.2 | 261.0 | 261.2 | 269.9 | set partner |  |
| 45 | Crown of The Five Thunders (227013) | 238.8 |  |  | 10.6 | 249.5 | 283.7 | 256.2 | 249.3 | 239.2 | 237.1 | 245.2 | set partner |  |
| 48 | Coif of The Five Thunders (227002) | 238.8 |  |  | 10.6 | 249.5 | 280.5 | 255.6 | 249.8 | 234.9 | 236.8 | 246.3 | set partner |  |
| 50 | Defias Enforcer's Mask (287019) | 219.6 |  |  |  | 219.6 | 276.6 | 217.2 | 212.4 | 213.5 | 215.1 | 208.5 | unvalued: set not in the sim |  |
| 60 | Coif of Elements (16667) | 216.4 |  |  | 13.0 | 229.3 | 257.0 | 232.1 | 225.7 | 219.1 | 219.1 | 225.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Dreadmist Mask (16698) | 145.0 |  |  | 13.0 | 158.0 | 176.0 | 159.4 | 162.4 | 159.0 | 155.0 | 159.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Wildheart Cowl (16720) | 136.9 |  |  | 17.3 | 154.1 | 170.6 | 155.8 | 154.5 | 150.8 | 149.8 | 153.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Devout Crown (16693) | 129.9 |  |  | 13.0 | 142.9 | 158.9 | 144.1 | 146.6 | 143.4 | 140.0 | 143.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Magister's Crown (16686) | 121.3 |  |  | 13.0 | 134.3 | 146.7 | 135.5 | 136.7 | 133.5 | 131.3 | 134.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Twilight Cultist Cowl (20408) | 21.6 |  |  |  | 21.6 | 25.0 | 22.0 | 19.5 | 18.5 | 19.2 | 19.9 | unvalued: set not in the sim |  |
| 183 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (32 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 229.0 |  |  |  | 229.0 | 271.5 | 216.9 | 264.9 | 234.2 | 296.5 | 239.3 | top | yes |
| 2 | Talisman of Evasion (13177) | 162.5 |  |  |  | 162.5 | 197.7 | 150.6 | 207.9 | 165.0 | 263.1 | 177.1 | top, guide |  |
| 3 | Great Bear's Mark (278323) | 195.2 |  |  |  | 195.2 | 253.1 | 188.9 | 193.4 | 190.3 | 221.7 | 186.6 | top |  |
| 4 | Horn of Ve'han (275736) | 137.3 |  |  |  | 137.3 | 214.4 | 119.8 | 153.9 | 141.3 | 162.1 | 137.8 | top |  |
| 5 | Evil Eye Pendant (18381) | 124.0 |  |  |  | 124.0 | 159.0 | 122.2 | 161.3 | 127.5 | 213.0 | 139.9 | top, guide |  |
| 6 | Amulet of the Darkmoon (19491) | 138.5 |  |  |  | 138.5 | 170.0 | 141.5 | 184.6 | 153.3 | 211.4 | 168.0 | top, current |  |
| 7 | Eskhandar's Collar (18205) | 163.4 |  |  | 3.7 | 167.0 | 194.4 | 161.5 | 200.3 | 173.9 | 209.3 | 178.5 | top |  |
| 8 | Verek's Collar (11755) | 147.6 |  |  |  | 147.6 | 173.3 | 136.4 | 177.1 | 150.5 | 205.4 | 156.2 | top, guide |  |
| 9 | Skywarden Pendant (278298) | 132.7 |  |  |  | 132.7 | 199.0 | 123.2 | 171.9 | 146.4 | 182.1 | 152.7 | top |  |
| 10 | Onyxia Tooth Pendant (18404) | 131.0 |  |  |  | 131.0 | 198.9 | 128.0 | 161.8 | 137.2 | 159.8 | 147.2 | top |  |
| 11 | Prismatic Pendant of Eluding (12048, suffix 1773) | 110.0 |  |  |  | 110.0 | 130.8 | 101.6 | 153.4 | 117.2 | 186.0 | 129.2 | top |  |
| 11 | Prismatic Pendant of the Defender (12048, suffix 990423) | 109.6 |  |  |  | 109.6 | 132.7 | 107.8 | 117.6 | 110.6 | 128.4 | 109.9 | top |  |
| 12 | Medallion of Grand Marshal Morris (13091) | 132.5 |  |  |  | 132.5 | 166.0 | 127.1 | 142.6 | 127.9 | 179.7 | 128.5 | top |  |
| 13 | Jungle Necklace of Eluding (12046, suffix 1769) | 106.2 |  |  |  | 106.2 | 125.8 | 97.6 | 147.4 | 112.8 | 178.4 | 124.0 | top |  |
| 13 | Jungle Necklace of the Defender (12046, suffix 990424) | 104.1 |  |  |  | 104.1 | 126.2 | 102.2 | 111.7 | 104.8 | 122.9 | 104.2 | top |  |
| 14 | Gorget of Remorse (278475) | 127.8 |  |  |  | 127.8 | 176.1 | 120.5 | 131.5 | 131.3 | 131.8 | 128.9 | top |  |
| 15 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 102.3 |  |  |  | 102.3 | 120.8 | 93.5 | 141.3 | 108.3 | 170.8 | 118.8 | top |  |
| 16 | Swamp Pendant of Eluding (12045, suffix 1768) | 102.3 |  |  |  | 102.3 | 120.8 | 93.5 | 141.3 | 108.3 | 170.8 | 118.8 | top |  |
| 17 | Scout's Medallion (19534) | 113.3 |  |  |  | 113.3 | 140.9 | 115.7 | 150.3 | 125.0 | 169.2 | 135.1 | top |  |
| 18 | Arctic Pendant of Eluding (12044, suffix 1763) | 98.4 |  |  |  | 98.4 | 115.8 | 89.5 | 135.3 | 103.9 | 163.2 | 113.6 | top |  |
| 19 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 94.5 |  |  |  | 94.5 | 110.8 | 85.5 | 129.2 | 99.4 | 155.6 | 108.4 | top |  |
| 20 | Vermilion Necklace of the Defender (12027, suffix 990424) | 104.1 |  |  |  | 104.1 | 126.2 | 102.2 | 111.7 | 104.8 | 122.9 | 104.2 | top |  |
| 21 | Obsidian Pendant of Eluding (12035, suffix 1760) | 94.5 |  |  |  | 94.5 | 110.8 | 85.5 | 129.2 | 99.4 | 155.6 | 108.4 | top |  |
| 22 | Granite Necklace of Eluding (12036, suffix 1760) | 94.5 |  |  |  | 94.5 | 110.8 | 85.5 | 129.2 | 99.4 | 155.6 | 108.4 | top |  |
| 22 | Granite Necklace of the Defender (12036, suffix 990424) | 104.1 |  |  |  | 104.1 | 126.2 | 102.2 | 111.7 | 104.8 | 122.9 | 104.2 | top |  |
| 23 | Everstaring Abomination Eye (284097) | 99.0 |  |  |  | 99.0 | 153.9 | 87.8 | 111.4 | 106.5 | 99.9 | 102.6 | top |  |
| 24 | Artifact Seeker's Pendant (277202) | 116.9 |  |  |  | 116.9 | 140.4 | 118.4 | 140.9 | 126.7 | 148.5 | 132.5 | top |  |
| 28 | Star of Mystaria (12103) | 81.3 |  |  |  | 81.3 | 141.7 | 66.6 | 93.2 | 87.7 | 82.5 | 83.9 | top |  |
| 29 | Mark of Captivity (287024) | 114.0 |  |  |  | 114.0 | 138.5 | 111.6 | 122.7 | 114.6 | 137.5 | 113.6 | top |  |
| 31 | Nacreous Shell Necklace (22403) | 82.8 |  |  |  | 82.8 | 130.6 | 71.7 | 92.5 | 88.0 | 83.7 | 85.1 | top |  |
| 36 | Shockseed Amulet (278546) | 100.5 |  |  |  | 100.5 | 117.3 | 104.0 | 112.0 | 102.3 | 100.0 | 106.4 | top |  |
| 70 | Lei of Lilies (1315) | 55.7 |  |  |  | 55.7 | 66.3 | 56.0 | 60.2 | 59.1 | 55.6 | 57.8 | unvalued: unmodelled use |  |

## shoulder (41 of 1634 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spaulders of Lost Paths (278421) | 311.1 |  |  |  | 311.1 | 408.0 | 293.6 | 382.7 | 324.7 | 415.8 | 342.1 | top |  |
| 2 | Spaulders of the King's Hunt (278410) | 302.6 |  |  |  | 302.6 | 394.3 | 295.6 | 337.3 | 304.1 | 343.5 | 316.8 | top |  |
| 3 | Defiler's Chain Pauldrons (20158) | 301.5 |  |  | 15.5 | 317.0 | 374.3 | 322.3 | 358.1 | 318.6 | 379.3 | 338.2 | top, current | yes |
| 4 | Darkspear Epaulets (272106) | 289.2 |  |  |  | 289.2 | 350.6 | 299.1 | 345.5 | 293.0 | 377.6 | 319.5 | top, guide |  |
| 5 | Mantle of the Greatstag (278212) | 292.1 |  |  |  | 292.1 | 356.2 | 291.4 | 326.6 | 294.1 | 360.3 | 303.6 | top |  |
| 6 | Pauldrons of the Hollow God (278431) | 263.9 |  |  |  | 263.9 | 356.6 | 249.4 | 270.2 | 257.8 | 253.1 | 259.5 | top |  |
| 7 | Defiler's Leather Shoulders (20194) | 265.0 |  |  | 14.4 | 279.4 | 331.0 | 284.2 | 317.9 | 283.2 | 336.4 | 299.4 | top |  |
| 8 | Defiler's Mail Pauldrons (20203) | 273.7 |  |  | 14.4 | 288.2 | 333.6 | 292.1 | 308.3 | 284.5 | 315.5 | 298.9 | top |  |
| 9 | Darkspear Pauldrons (272105) | 232.9 |  |  |  | 232.9 | 285.6 | 241.8 | 294.8 | 244.8 | 327.7 | 267.9 | top |  |
| 10 | Defiler's Lizardhide Shoulders (20175) | 254.1 |  |  | 14.4 | 268.5 | 312.7 | 272.6 | 294.3 | 268.8 | 303.1 | 280.5 | top |  |
| 11 | Spaulders of The Five Thunders (227019) | 241.6 |  |  | 10.6 | 252.3 | 307.4 | 250.7 | 235.5 | 235.0 | 243.7 | 237.1 | top |  |
| 12 | Twin Fang Mantle (278660) | 244.7 |  |  |  | 244.7 | 306.6 | 242.5 | 282.4 | 254.0 | 294.9 | 266.9 | top |  |
| 13 | Spiritcaller Spaulders (280956) | 261.4 |  |  | 6.1 | 267.5 | 305.0 | 270.5 | 267.1 | 260.1 | 258.5 | 266.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Stratholme Militia Shoulderguard (18742) | 232.5 |  |  |  | 232.5 | 280.6 | 237.6 | 275.3 | 234.6 | 304.2 | 255.8 | top |  |
| 15 | Pauldrons of The Five Thunders (227003) | 216.9 |  |  | 10.6 | 227.6 | 294.5 | 218.7 | 229.3 | 219.7 | 217.4 | 222.7 | top |  |
| 16 | Beaststalker's Mantle (16679) | 235.2 |  |  | 11.4 | 246.6 | 290.9 | 250.3 | 269.2 | 245.2 | 277.2 | 257.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Spiritcaller Mantle (280962) | 235.7 |  |  | 20.7 | 256.4 | 290.6 | 263.1 | 256.2 | 246.2 | 244.2 | 252.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 18 | Bone Golem Shoulders (18686) | 229.8 |  |  |  | 229.8 | 274.7 | 234.5 | 265.9 | 229.8 | 290.0 | 248.9 | top, guide |  |
| 19 | Savage Gladiator Shoulders (277117) | 213.1 |  |  |  | 213.1 | 284.3 | 203.5 | 218.9 | 209.9 | 206.4 | 212.8 | top, unvalued: set not in the sim |  |
| 20 | Spaulders of Containment (287022) | 226.3 |  |  |  | 226.3 | 283.7 | 224.2 | 213.1 | 213.2 | 219.7 | 213.4 | top |  |
| 21 | Gravesilk Mantle (278942) | 246.8 |  |  |  | 246.8 | 283.7 | 249.6 | 245.4 | 237.2 | 234.6 | 242.2 | top |  |
| 22 | Golem Fitted Pauldrons (22212) | 236.2 |  |  |  | 236.2 | 282.0 | 240.0 | 263.6 | 236.7 | 274.8 | 249.8 | top |  |
| 23 | Eternity Pauldrons (279255) | 235.8 |  |  |  | 235.8 | 274.7 | 238.6 | 234.5 | 227.3 | 223.7 | 231.5 | top |  |
| 24 | Spiritcaller Spaulders (273934) | 238.9 |  |  |  | 238.9 | 273.2 | 241.6 | 238.3 | 231.9 | 230.5 | 238.1 | top |  |
| 25 | Demondash Spaulders (18320) | 228.7 |  |  |  | 228.7 | 272.8 | 232.7 | 257.1 | 229.2 | 272.8 | 245.0 | top |  |
| 26 | Shadowcraft Spaulders (16708) | 184.0 |  |  | 11.4 | 195.4 | 244.7 | 197.2 | 244.1 | 205.0 | 272.7 | 222.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Spiritcaller Mantle (276540) | 218.6 |  |  | 20.7 | 239.3 | 271.5 | 245.7 | 239.3 | 229.9 | 227.9 | 235.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 28 | Final Bloom Spaulders (278481) | 234.3 |  |  |  | 234.3 | 270.8 | 237.1 | 232.0 | 224.3 | 222.2 | 229.6 | top |  |
| 29 | Wyrmtongue Shoulders (13358) | 189.7 |  |  |  | 189.7 | 233.3 | 194.0 | 239.5 | 199.4 | 270.3 | 218.3 | top |  |
| 30 | Spiritcaller Epaulets (280944) | 223.3 |  |  | 2.8 | 226.1 | 258.7 | 228.9 | 222.9 | 216.0 | 214.0 | 220.7 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 31 | Masterwork Pauldrons of the Monkey (10274, suffix 621) | 212.8 |  |  |  | 212.8 | 256.0 | 216.7 | 240.4 | 212.5 | 255.2 | 226.8 | top |  |
| 32 | Triumphant Shoulder Pads of the Monkey (15686, suffix 621) | 212.8 |  |  |  | 212.8 | 256.0 | 216.7 | 240.4 | 212.5 | 255.2 | 226.8 | top |  |
| 43 | Pauldrons of Elements (16669) | 193.9 |  |  | 13.0 | 206.9 | 236.1 | 208.6 | 206.4 | 197.1 | 197.3 | 204.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Stormshroud Shoulders (15058) | 195.6 |  |  | 2.2 | 197.9 | 229.8 | 193.0 | 226.0 | 197.9 | 235.2 | 205.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 52 | Mantle of The Five Thunders (227011) | 187.0 |  |  | 10.6 | 197.6 | 224.7 | 200.0 | 193.4 | 187.3 | 186.4 | 192.1 | set partner |  |
| 102 | Dreadmist Mantle (16701) | 125.4 |  |  | 13.0 | 138.4 | 155.7 | 139.5 | 142.6 | 139.5 | 135.8 | 139.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Wildheart Spaulders (16718) | 120.6 |  |  | 17.3 | 137.9 | 153.0 | 139.3 | 137.8 | 134.3 | 132.9 | 136.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Defias Enforcer's Shoulderpads (276741) | 128.7 |  |  |  | 128.7 | 149.1 | 131.8 | 132.8 | 128.1 | 124.1 | 128.8 | unvalued: set not in the sim |  |
| 136 | Magister's Mantle (16689) | 85.6 |  |  | 13.0 | 98.6 | 106.9 | 99.6 | 99.4 | 97.0 | 96.0 | 98.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Devout Mantle (16695) | 70.9 |  |  | 13.0 | 83.8 | 90.1 | 84.7 | 83.8 | 81.8 | 81.3 | 82.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Twilight Cultist Mantle (20406) | 19.9 |  |  |  | 19.9 | 23.0 | 20.3 | 18.0 | 17.0 | 17.7 | 18.3 | unvalued: set not in the sim |  |

## back (29 of 1460 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 201.7 |  |  |  | 201.7 | 242.5 | 194.8 | 264.3 | 213.6 | 305.5 | 231.6 | top, current | yes |
| 2 | Cloak of the Verdant Conclave (278446) | 229.2 |  |  |  | 229.2 | 295.1 | 222.1 | 227.0 | 220.3 | 262.8 | 217.7 | top |  |
| 3 | Omenfur Pelt (278962) | 188.8 |  |  |  | 188.8 | 249.3 | 186.2 | 236.5 | 203.2 | 254.3 | 214.8 | top |  |
| 4 | Cloak of the Unerring (278412) | 152.0 |  |  |  | 152.0 | 215.7 | 142.2 | 178.3 | 161.8 | 180.2 | 166.8 | top |  |
| 5 | Stalwart Cloak (272415) | 147.5 |  |  |  | 147.5 | 210.3 | 137.1 | 156.2 | 149.1 | 143.5 | 147.8 | top |  |
| 6 | Regent's Veil (278550) | 171.7 |  |  |  | 171.7 | 205.9 | 170.3 | 182.1 | 173.6 | 190.0 | 174.0 | top |  |
| 7 | Eskhandar's Pelt (18204) | 138.1 |  |  | 3.7 | 141.7 | 203.2 | 134.7 | 156.5 | 147.5 | 140.6 | 145.5 | top |  |
| 8 | Redoubt Cloak (18495) | 163.9 |  |  |  | 163.9 | 200.6 | 160.6 | 173.9 | 161.7 | 195.1 | 161.9 | top, guide |  |
| 9 | Shroud of Bygone Thrones (278514) | 148.0 |  |  |  | 148.0 | 174.6 | 150.3 | 176.2 | 156.4 | 189.2 | 166.1 | top |  |
| 10 | Astral Veil (278539) | 130.1 |  |  |  | 130.1 | 187.6 | 118.5 | 139.9 | 133.9 | 129.1 | 131.7 | top |  |
| 11 | Phantom Commander Cloak (278259) | 106.8 |  |  |  | 106.8 | 134.0 | 110.4 | 152.9 | 117.0 | 187.0 | 134.3 | top |  |
| 12 | Shadow Prowler's Cloak (22269) | 127.2 |  |  |  | 127.2 | 157.1 | 129.9 | 164.3 | 136.9 | 185.0 | 148.8 | top |  |
| 13 | Stoneskin Gargoyle Cape (13397) | 147.2 |  |  |  | 147.2 | 175.9 | 149.3 | 168.0 | 152.3 | 174.8 | 159.7 | top, guide |  |
| 14 | Bloodmoon Cloak (12967) | 137.3 |  |  |  | 137.3 | 165.8 | 136.3 | 145.5 | 138.6 | 149.6 | 138.0 | top |  |
| 15 | Predator's Shroud (287044) | 131.6 |  |  |  | 131.6 | 158.8 | 133.5 | 156.1 | 139.4 | 163.4 | 145.1 | top |  |
| 16 | The Emperor's New Cape (11930) | 134.0 |  |  |  | 134.0 | 162.4 | 135.8 | 157.0 | 141.6 | 162.1 | 146.6 | top, guide |  |
| 17 | Decayer's Drape (278270) | 105.5 |  |  |  | 105.5 | 162.0 | 92.7 | 119.7 | 103.1 | 103.9 | 111.4 | top |  |
| 18 | Cloak of the Tidemistress (276737) | 118.5 |  |  |  | 118.5 | 158.2 | 113.6 | 124.4 | 119.6 | 115.1 | 118.9 | top |  |
| 19 | Drape of the Black Thorn (278215) | 133.5 |  |  |  | 133.5 | 156.9 | 138.2 | 143.3 | 137.5 | 131.3 | 137.0 | top |  |
| 20 | Cape of the Fire Salamander (11812) | 127.3 |  |  |  | 127.3 | 154.9 | 127.1 | 144.7 | 124.9 | 149.0 | 135.6 | top |  |
| 21 | Howler's Furs (272414) | 99.0 |  |  |  | 99.0 | 150.5 | 88.1 | 108.2 | 103.3 | 98.1 | 100.2 | top |  |
| 22 | Cloak of Warding (18413) | 120.4 |  |  |  | 120.4 | 144.8 | 119.0 | 116.7 | 106.4 | 135.8 | 111.7 | top |  |
| 23 | Master's Cloak of the Monkey (10249, suffix 611) | 107.3 |  |  |  | 107.3 | 131.3 | 109.2 | 132.1 | 114.3 | 143.0 | 121.5 | top |  |
| 24 | Masterwork Cape of the Monkey (10267, suffix 611) | 107.3 |  |  |  | 107.3 | 131.3 | 109.2 | 132.1 | 114.3 | 143.0 | 121.5 | top |  |
| 25 | Supreme Cape of the Monkey (15437, suffix 611) | 107.3 |  |  |  | 107.3 | 131.3 | 109.2 | 132.1 | 114.3 | 143.0 | 121.5 | top |  |
| 26 | Blisterbane Wrap (12552) | 88.1 |  |  |  | 88.1 | 110.2 | 90.6 | 120.6 | 95.6 | 142.6 | 107.4 | top |  |
| 28 | Cloak of Earth and Sky (279270) | 118.7 |  |  |  | 118.7 | 138.1 | 119.8 | 123.9 | 121.2 | 116.6 | 120.6 | top |  |
| 29 | Fel Cape (279269) | 116.5 |  |  |  | 116.5 | 138.0 | 121.0 | 125.1 | 119.4 | 114.3 | 119.6 | top |  |
| 69 | Horseman's Unyielding Shroud (284100) | 98.3 |  |  |  | 98.3 | 114.1 | 99.1 | 103.2 | 101.2 | 96.5 | 99.8 | unvalued: set not in the sim |  |

## chest (39 of 2522 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildfang Chainmail (278544) | 392.2 |  |  |  | 392.2 | 501.3 | 387.1 | 443.9 | 394.1 | 462.6 | 415.6 | top |  |
| 2 | Cuirass of the Broken Oath (278275) | 403.7 |  |  |  | 403.7 | 481.5 | 414.5 | 460.1 | 405.6 | 484.2 | 432.2 | top |  |
| 3 | Onyxia Scale Breastplate (15141) | 389.0 |  |  |  | 389.0 | 458.9 | 402.2 | 415.9 | 373.3 | 428.3 | 404.1 | top, current | yes |
| 4 | Tunic of the Restless (278449) | 332.4 |  |  |  | 332.4 | 441.2 | 326.9 | 407.2 | 349.9 | 437.5 | 371.8 | top |  |
| 5 | Breastplate of Bloodthirst (12757) | 331.5 |  |  |  | 331.5 | 435.7 | 325.8 | 404.3 | 349.5 | 436.7 | 373.4 | top |  |
| 6 | Furbolg Rib Protector (280084) | 317.0 |  |  |  | 317.0 | 435.1 | 305.0 | 365.5 | 321.2 | 379.9 | 338.2 | top, guide |  |
| 7 | Ritualforged Breastplate (280210) | 367.6 |  |  |  | 367.6 | 431.0 | 374.0 | 404.2 | 365.5 | 426.5 | 389.9 | top |  |
| 8 | Dreambound Husk (278429) | 338.6 |  |  |  | 338.6 | 402.9 | 334.4 | 352.4 | 332.0 | 389.3 | 339.8 | top |  |
| 9 | Scarletfang Vest (278935) | 264.6 |  |  |  | 264.6 | 397.7 | 246.0 | 347.4 | 274.8 | 381.5 | 308.3 | top |  |
| 10 | Beaststalker's Tunic (16674) | 318.1 |  |  | 11.4 | 329.5 | 388.6 | 335.3 | 370.3 | 328.8 | 395.0 | 351.9 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Spiritcaller Armor (280955) | 331.3 |  |  | 6.1 | 337.4 | 384.0 | 341.1 | 335.7 | 326.7 | 325.3 | 335.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 12 | Dawn Armor (252483) | 246.1 |  |  |  | 246.1 | 340.2 | 244.8 | 329.5 | 260.8 | 377.7 | 291.4 | top |  |
| 13 | Royal Decorated Armor (11820) | 316.6 |  |  |  | 316.6 | 375.9 | 321.1 | 343.1 | 315.7 | 349.8 | 330.3 | top |  |
| 14 | Breastplate of the Drowned Moon (278931) | 325.4 |  |  |  | 325.4 | 371.1 | 331.3 | 323.0 | 311.7 | 309.0 | 319.0 | top |  |
| 15 | Savage Gladiator Chain (11726) | 312.4 |  |  |  | 312.4 | 368.7 | 322.9 | 343.7 | 309.4 | 353.4 | 329.7 | top, guide: set not in the sim |  |
| 16 | Ogre Forged Hauberk (18530) | 301.7 |  |  |  | 301.7 | 358.3 | 311.1 | 342.1 | 299.9 | 363.6 | 323.5 | top, guide |  |
| 17 | Spiritcaller Embrace (280961) | 298.7 |  |  | 20.7 | 319.4 | 363.1 | 326.9 | 317.2 | 305.2 | 303.1 | 312.9 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 18 | Songbird Blouse (13378) | 295.9 |  |  |  | 295.9 | 357.0 | 295.1 | 327.5 | 297.0 | 362.7 | 308.6 | top |  |
| 19 | Scales of the Devourer (282027) | 309.0 |  |  |  | 309.0 | 362.3 | 314.1 | 335.4 | 305.6 | 350.1 | 324.5 | top |  |
| 20 | Vest of the Lightless Sky (278509) | 297.6 |  |  |  | 297.6 | 353.4 | 305.9 | 344.5 | 307.5 | 361.6 | 327.2 | top |  |
| 21 | Bloodmail Hauberk (14611) | 307.9 |  |  | 8.7 | 316.6 | 360.9 | 309.6 | 336.0 | 306.2 | 347.2 | 319.5 | top |  |
| 22 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 297.6 |  |  |  | 297.6 | 357.8 | 302.9 | 335.5 | 297.4 | 354.9 | 316.8 | top |  |
| 23 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 297.6 |  |  |  | 297.6 | 357.8 | 302.9 | 335.5 | 297.4 | 354.9 | 316.8 | top |  |
| 24 | Shadowcraft Tunic (16721) | 255.1 |  |  | 11.4 | 266.5 | 351.7 | 262.5 | 327.9 | 279.3 | 357.3 | 299.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 295.9 |  |  |  | 295.9 | 355.8 | 301.1 | 334.0 | 295.9 | 353.4 | 315.2 | top |  |
| 26 | Blightbark Hauberk (278251) | 302.3 |  |  |  | 302.3 | 349.5 | 306.3 | 298.5 | 289.2 | 286.1 | 295.7 | top |  |
| 28 | Spiritcaller Breastplate (280950) | 294.5 |  |  | 2.8 | 297.3 | 340.5 | 301.1 | 292.9 | 283.8 | 281.2 | 290.0 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 32 | Chain of The Five Thunders (227024) | 288.3 |  |  | 10.6 | 299.0 | 337.2 | 306.3 | 297.4 | 286.4 | 287.1 | 296.6 | top |  |
| 39 | Tunic of The Five Thunders (227016) | 264.2 |  |  | 10.6 | 274.8 | 313.0 | 282.1 | 272.1 | 260.9 | 259.7 | 268.5 | set partner |  |
| 40 | Vest of The Five Thunders (227004) | 264.2 |  |  | 10.6 | 274.8 | 311.5 | 277.0 | 272.2 | 255.7 | 259.3 | 270.2 | set partner |  |
| 52 | Vest of Elements (16666) | 246.8 |  |  | 13.0 | 259.7 | 292.9 | 262.6 | 254.6 | 243.4 | 245.1 | 253.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Defias Enforcer's Chest (287020) | 213.1 |  |  |  | 213.1 | 257.1 | 217.5 | 261.1 | 222.5 | 291.9 | 243.3 | unvalued: set not in the sim |  |
| 98 | Dragonscale Breastplate (8367) | 188.1 |  |  |  | 188.1 | 226.6 | 194.8 | 185.3 | 172.0 | 178.7 | 185.9 | unvalued: unmodelled use |  |
| 124 | Dreadmist Robe (16700) | 170.2 |  |  | 13.0 | 183.2 | 209.8 | 183.7 | 192.0 | 182.8 | 179.3 | 186.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Wildheart Vest (16706) | 158.3 |  |  | 17.3 | 175.6 | 197.4 | 177.4 | 175.8 | 171.0 | 168.6 | 173.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Stormshroud Armor (15056) | 153.4 |  |  | 2.2 | 155.6 | 178.2 | 154.5 | 180.2 | 149.9 | 191.5 | 160.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 168 | Devout Robe (16690) | 136.1 |  |  | 13.0 | 149.0 | 166.0 | 150.4 | 152.2 | 148.7 | 145.5 | 149.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Magister's Robes (16688) | 121.2 |  |  | 13.0 | 134.1 | 146.5 | 135.5 | 135.4 | 132.2 | 130.5 | 133.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 235 | Twilight Cultist Robe (20407) | 26.4 |  |  |  | 26.4 | 30.5 | 26.9 | 23.8 | 22.6 | 23.5 | 24.3 | unvalued: set not in the sim |  |

## wrist (37 of 1490 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Bindings (278300) | 242.2 |  |  |  | 242.2 | 307.9 | 236.4 | 240.6 | 233.7 | 267.5 | 229.6 | top |  |
| 2 | Kindred Bands (278499) | 227.8 |  |  |  | 227.8 | 272.1 | 232.3 | 267.6 | 232.0 | 290.5 | 249.4 | top | yes |
| 3 | Sky-Shorn Bracers (278473) | 200.9 |  |  |  | 200.9 | 239.5 | 204.4 | 231.1 | 203.9 | 245.9 | 216.8 | top |  |
| 4 | Forest Stalker's Bracers (19587) | 158.0 |  |  |  | 158.0 | 191.8 | 161.5 | 200.3 | 167.9 | 227.7 | 184.8 | top, current |  |
| 5 | Bands of the Abyss (278435) | 170.1 |  |  |  | 170.1 | 206.3 | 173.4 | 208.0 | 179.6 | 226.4 | 191.4 | top |  |
| 6 | Snowdrift Bindings (278321) | 187.0 |  |  |  | 187.0 | 216.1 | 190.8 | 190.6 | 183.9 | 179.8 | 186.3 | top |  |
| 7 | Bracers of Natural Order (278458) | 185.5 |  |  |  | 185.5 | 215.6 | 188.2 | 203.0 | 186.1 | 211.3 | 197.0 | top |  |
| 8 | Time-Forgotten Bindings (287041) | 152.2 |  |  |  | 152.2 | 215.4 | 141.9 | 159.4 | 152.0 | 147.0 | 151.4 | top |  |
| 9 | Beaststalker's Bindings (16681) | 153.1 |  |  | 11.4 | 164.5 | 197.8 | 167.7 | 195.5 | 168.2 | 214.7 | 181.7 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Magistrate's Cuffs (18726) | 173.5 |  |  |  | 173.5 | 211.7 | 170.4 | 182.6 | 170.0 | 203.6 | 170.8 | top |  |
| 11 | Slashclaw Bracers (13211) | 146.4 |  |  |  | 146.4 | 211.0 | 137.0 | 166.1 | 148.2 | 167.4 | 153.6 | top, guide |  |
| 12 | Pyremail Wristguards of Fire Protection (11765, suffix 990603) | 162.8 |  |  |  | 162.8 | 205.8 | 174.1 | 168.6 | 147.8 | 162.3 | 170.0 | top |  |
| 12 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 166.3 |  |  |  | 166.3 | 204.9 | 172.3 | 189.7 | 164.2 | 199.6 | 180.6 | top |  |
| 13 | Forest Stalker's Bracers (19589) | 139.0 |  |  |  | 139.0 | 169.1 | 142.1 | 176.8 | 147.8 | 201.3 | 162.8 | top |  |
| 14 | Vambraces of Echoing Stone (279494) | 171.3 |  |  |  | 171.3 | 194.7 | 177.2 | 172.1 | 164.3 | 163.0 | 168.8 | top |  |
| 15 | Rubicund Armguards (11679) | 160.4 |  |  |  | 160.4 | 191.9 | 162.8 | 179.2 | 162.4 | 184.6 | 169.8 | top, guide |  |
| 16 | Blackmist Armguards (12966) | 130.0 |  |  |  | 130.0 | 188.9 | 119.3 | 140.1 | 134.1 | 129.0 | 132.6 | top |  |
| 17 | Tranquil Wristguards (279256) | 165.4 |  |  |  | 165.4 | 188.7 | 167.0 | 166.6 | 162.3 | 161.6 | 167.0 | top, guide |  |
| 18 | Malefic Bracers (18700) | 155.0 |  |  |  | 155.0 | 187.9 | 155.5 | 174.1 | 158.7 | 183.9 | 163.1 | top |  |
| 19 | Shadowcraft Bracers (16710) | 121.2 |  |  | 11.4 | 132.6 | 160.7 | 135.3 | 165.7 | 139.8 | 185.7 | 151.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Marksman Bands (18296) | 140.8 |  |  |  | 140.8 | 170.6 | 143.6 | 165.4 | 142.9 | 179.8 | 154.1 | top |  |
| 21 | Demon Howl Wristguards (18394) | 152.9 |  |  |  | 152.9 | 179.5 | 154.3 | 155.3 | 150.9 | 146.6 | 152.0 | top |  |
| 22 | Cinderhide Armsplints of Fire Protection (11764, suffix 990603) | 136.4 |  |  |  | 136.4 | 175.3 | 147.2 | 144.8 | 125.1 | 138.8 | 145.7 | top |  |
| 22 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 139.8 |  |  |  | 139.8 | 174.3 | 145.4 | 165.9 | 141.5 | 176.1 | 156.3 | top |  |
| 23 | Masterwork Bracers of the Monkey (10265, suffix 611) | 143.7 |  |  |  | 143.7 | 173.4 | 146.3 | 164.9 | 145.5 | 175.3 | 154.9 | top |  |
| 24 | Triumphant Bracers of the Monkey (15679, suffix 611) | 143.0 |  |  |  | 143.0 | 172.6 | 145.6 | 164.3 | 144.9 | 174.7 | 154.2 | top |  |
| 26 | Yeti Hide Bracers (19113) | 141.4 |  |  |  | 141.4 | 169.1 | 143.4 | 162.7 | 147.3 | 169.6 | 154.4 | top |  |
| 27 | Mercurial Bracers of the Monkey (10156, suffix 609) | 136.8 |  |  |  | 136.8 | 165.2 | 139.3 | 157.7 | 138.4 | 168.6 | 147.9 | top |  |
| 28 | Bands of The Five Thunders (227017) | 139.2 |  |  | 10.6 | 149.9 | 168.3 | 151.5 | 149.2 | 145.4 | 145.2 | 149.4 | top |  |
| 30 | Rootsilk Cuffs (279511) | 145.7 |  |  |  | 145.7 | 167.0 | 147.2 | 146.4 | 142.2 | 139.6 | 144.1 | top |  |
| 43 | Bindings of The Five Thunders (227001) | 128.0 |  |  | 10.6 | 138.6 | 157.0 | 139.4 | 139.0 | 130.3 | 131.8 | 137.6 | set partner |  |
| 46 | Bindings of Elements (16671) | 111.1 |  |  | 13.0 | 124.0 | 151.1 | 121.9 | 124.2 | 119.9 | 118.5 | 121.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Bracers of The Five Thunders (227009) | 118.5 |  |  | 10.6 | 129.2 | 145.9 | 130.7 | 127.2 | 123.5 | 122.7 | 126.2 | set partner |  |
| 100 | Dreadmist Bracers (16703) | 83.6 |  |  | 13.0 | 96.6 | 108.3 | 97.3 | 100.0 | 98.0 | 95.1 | 97.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Devout Bracers (16697) | 64.0 |  |  | 13.0 | 77.0 | 85.7 | 77.7 | 79.1 | 77.5 | 75.6 | 77.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Magister's Bindings (16683) | 63.6 |  |  | 13.0 | 76.6 | 85.3 | 76.6 | 80.0 | 75.1 | 75.0 | 78.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 132 | Wildheart Bracers (16714) | 48.4 |  |  | 17.3 | 65.7 | 68.2 | 66.4 | 63.7 | 62.4 | 63.9 | 64.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (40 of 1761 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mourning Handguards (279257) | 284.5 |  |  |  | 284.5 | 340.3 | 289.6 | 329.4 | 289.2 | 352.5 | 308.4 | top, current | yes |
| 2 | Raider Gloves (272099) | 240.3 |  |  |  | 240.3 | 292.6 | 245.3 | 301.9 | 255.2 | 338.4 | 278.1 | top |  |
| 3 | Gloves of Bitter Service (278464) | 248.7 |  |  |  | 248.7 | 333.7 | 233.4 | 264.6 | 245.7 | 291.1 | 248.5 | top |  |
| 4 | Voone's Vice Grips (13963) | 234.1 |  |  |  | 234.1 | 333.7 | 219.8 | 262.8 | 238.0 | 260.5 | 244.2 | top, guide |  |
| 5 | Quickdraw Gloves (18377) | 242.9 |  |  |  | 242.9 | 291.0 | 236.3 | 278.4 | 242.0 | 324.2 | 254.0 | top |  |
| 6 | Spiritcaller Gloves (280958) | 232.2 |  |  | 20.7 | 252.9 | 323.7 | 243.9 | 257.8 | 248.4 | 243.7 | 249.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 7 | Thunderwake Handguards (278510) | 249.6 |  |  |  | 249.6 | 322.6 | 240.8 | 255.4 | 245.3 | 240.4 | 246.9 | top |  |
| 8 | Longwatch Handguards (278205) | 218.7 |  |  |  | 218.7 | 263.6 | 228.1 | 271.6 | 220.9 | 309.1 | 247.9 | top |  |
| 9 | Gauntlets of Deftness (22410) | 238.9 |  |  |  | 238.9 | 287.1 | 243.8 | 276.9 | 238.9 | 302.1 | 259.0 | top, guide |  |
| 10 | Spiritcaller Gloves (276539) | 210.2 |  |  | 20.7 | 230.9 | 294.7 | 222.9 | 234.9 | 226.3 | 222.3 | 227.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 11 | Starbreaker Gauntlets (278496) | 253.9 |  |  |  | 253.9 | 290.3 | 260.5 | 256.3 | 247.0 | 247.0 | 256.2 | top |  |
| 12 | Raider Gloves (272100) | 202.1 |  |  |  | 202.1 | 246.0 | 206.4 | 254.1 | 214.4 | 285.7 | 234.2 | top |  |
| 13 | Desertstalkers's Gauntlets (20713) | 234.4 |  |  |  | 234.4 | 280.2 | 238.6 | 268.1 | 236.8 | 285.0 | 252.0 | top |  |
| 14 | Gloves of Stolen Divinity (280209) | 206.1 |  |  |  | 206.1 | 249.1 | 214.0 | 256.0 | 216.4 | 281.8 | 236.3 | top |  |
| 15 | Vaelorian's Clutches (278264) | 217.9 |  |  |  | 217.9 | 269.5 | 225.0 | 260.1 | 222.9 | 278.2 | 243.4 | top |  |
| 16 | Raider Handguards (272101) | 243.7 |  |  |  | 243.7 | 277.3 | 246.8 | 238.3 | 230.3 | 229.6 | 236.6 | top |  |
| 17 | Skyfury Gauntlets (20133) | 203.6 |  |  |  | 203.6 | 272.1 | 198.1 | 210.0 | 198.2 | 194.8 | 201.1 | top |  |
| 18 | Gauntlets of The Five Thunders (227006) | 196.4 |  |  | 10.6 | 207.0 | 271.6 | 197.6 | 211.5 | 202.8 | 199.2 | 204.1 | top |  |
| 19 | Godhunter Grips (278390) | 220.4 |  |  |  | 220.4 | 260.6 | 223.8 | 255.7 | 229.5 | 271.3 | 243.2 | top |  |
| 20 | Scalegut Clenchers (275616) | 221.2 |  |  |  | 221.2 | 265.4 | 224.5 | 246.3 | 223.2 | 253.8 | 233.6 | top, guide |  |
| 21 | Plaguebat Fur Gloves (18744) | 200.5 |  |  |  | 200.5 | 246.0 | 201.1 | 234.2 | 204.6 | 263.8 | 215.5 | top |  |
| 22 | Spiritcaller Grips (280952) | 220.1 |  |  | 6.1 | 226.2 | 255.3 | 228.7 | 225.4 | 219.8 | 219.4 | 226.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 23 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 206.4 |  |  |  | 206.4 | 249.3 | 210.2 | 238.2 | 209.3 | 254.3 | 223.3 | top |  |
| 23 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 208.1 |  |  |  | 208.1 | 250.9 | 211.7 | 238.1 | 210.7 | 252.2 | 223.8 | top |  |
| 24 | Beaststalker's Gloves (16676) | 195.0 |  |  | 11.4 | 206.4 | 243.7 | 210.1 | 234.0 | 206.7 | 250.1 | 220.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Soulwake Gauntlets (278438) | 210.1 |  |  |  | 210.1 | 244.7 | 216.4 | 212.4 | 203.3 | 199.9 | 207.8 | top |  |
| 27 | Spiritcaller Gauntlets (280949) | 212.2 |  |  | 2.8 | 215.0 | 244.5 | 217.5 | 213.7 | 207.4 | 204.8 | 211.0 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 28 | Masterwork Gauntlets of the Monkey (10268, suffix 621) | 198.1 |  |  |  | 198.1 | 238.9 | 201.7 | 227.1 | 199.9 | 242.1 | 213.3 | top |  |
| 29 | Triumphant Gauntlets of the Monkey (15682, suffix 621) | 198.1 |  |  |  | 198.1 | 238.9 | 201.7 | 227.1 | 199.9 | 242.1 | 213.3 | top |  |
| 31 | Savage Gladiator Grips (11730) | 201.8 |  |  |  | 201.8 | 237.1 | 204.8 | 220.9 | 201.3 | 228.1 | 211.7 | unvalued: set not in the sim |  |
| 45 | Shadowcraft Gloves (16712) | 154.6 |  |  | 11.4 | 166.0 | 197.4 | 169.0 | 197.7 | 172.7 | 215.9 | 185.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Fists of The Five Thunders (227022) | 170.6 |  |  | 10.6 | 181.3 | 204.3 | 187.1 | 181.8 | 174.1 | 174.4 | 180.4 | set partner |  |
| 59 | Gauntlets of Elements (16672) | 138.1 |  |  | 13.0 | 151.1 | 203.0 | 142.5 | 151.5 | 144.3 | 143.5 | 146.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Dreadmist Wraps (16705) | 126.4 |  |  | 13.0 | 139.4 | 196.5 | 128.7 | 150.3 | 144.3 | 138.2 | 141.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Bloodmail Gauntlets (14615) | 164.5 |  |  | 8.7 | 173.2 | 196.4 | 178.8 | 173.9 | 166.3 | 166.6 | 172.7 | set partner |  |
| 80 | Grasp of The Five Thunders (227014) | 153.6 |  |  | 10.6 | 164.2 | 185.9 | 166.3 | 161.2 | 156.4 | 155.5 | 160.0 | set partner |  |
| 131 | Stormshroud Gloves (21278) | 75.7 |  |  | 2.2 | 77.9 | 126.4 | 70.9 | 83.9 | 75.8 | 74.6 | 76.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 142 | Magister's Gloves (16684) | 83.8 |  |  | 13.0 | 96.8 | 107.0 | 97.7 | 98.7 | 96.6 | 94.7 | 96.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Devout Gloves (16692) | 79.1 |  |  | 13.0 | 92.0 | 102.6 | 92.9 | 94.0 | 92.1 | 90.0 | 92.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | Wildheart Gloves (16717) | 50.9 |  |  | 17.3 | 68.2 | 73.0 | 69.2 | 64.8 | 63.0 | 64.1 | 65.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (43 of 1610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 363.9 |  |  |  | 363.9 | 446.1 | 360.7 | 412.5 | 366.9 | 473.0 | 380.7 | top | yes |
| 2 | Blackmaw Chain Belt (280067) | 276.6 |  |  |  | 276.6 | 329.9 | 270.8 | 335.8 | 282.2 | 374.5 | 303.0 | top, current |  |
| 3 | Belt of Endless Marches (278256) | 272.5 |  |  |  | 272.5 | 329.7 | 278.1 | 327.7 | 280.4 | 360.3 | 303.2 | top |  |
| 4 | Warbelt of the Wildlord (279497) | 279.9 |  |  |  | 279.9 | 324.9 | 284.2 | 306.2 | 281.2 | 319.6 | 298.2 | top |  |
| 5 | Waistband of Ala'ro (278320) | 240.7 |  |  |  | 240.7 | 312.2 | 231.7 | 247.3 | 237.7 | 232.5 | 238.8 | top |  |
| 6 | Winterhide Cinch (278616) | 241.2 |  |  |  | 241.2 | 301.7 | 240.8 | 261.5 | 242.0 | 288.6 | 250.8 | top |  |
| 7 | Veilpiercer Girdle (280070) | 220.8 |  |  |  | 220.8 | 272.3 | 217.9 | 246.9 | 218.6 | 289.3 | 226.4 | top |  |
| 8 | Wildkeeper's Cord (278204) | 193.0 |  |  |  | 193.0 | 278.7 | 176.9 | 207.6 | 197.4 | 190.0 | 194.9 | top |  |
| 9 | Vosh'gajin's Strand (13962) | 208.3 |  |  |  | 208.3 | 247.7 | 199.8 | 238.9 | 203.7 | 275.2 | 212.1 | top |  |
| 10 | Girdle of The Five Thunders (227018) | 190.1 |  |  | 10.6 | 200.7 | 263.6 | 191.1 | 205.6 | 197.5 | 195.4 | 200.2 | top |  |
| 11 | Scalegut Belt (275617) | 214.3 |  |  |  | 214.3 | 258.5 | 217.9 | 245.7 | 218.4 | 259.0 | 230.8 | top, guide |  |
| 12 | Sash of the Grand Hunt (22207) | 209.9 |  |  |  | 209.9 | 252.0 | 213.6 | 242.0 | 213.1 | 258.0 | 226.9 | top |  |
| 13 | Dinosaur Hide Belt (287040) | 213.4 |  |  |  | 213.4 | 256.7 | 216.7 | 240.8 | 216.4 | 250.4 | 227.4 | top |  |
| 14 | Marksman's Girdle (22232) | 178.2 |  |  |  | 178.2 | 253.4 | 170.9 | 223.4 | 182.9 | 249.7 | 200.9 | top |  |
| 15 | Starcaller Cord (279489) | 219.7 |  |  |  | 219.7 | 250.6 | 221.4 | 221.8 | 210.7 | 210.2 | 218.7 | top |  |
| 16 | Belt of Faded Steps (278416) | 218.7 |  |  |  | 218.7 | 250.5 | 224.6 | 222.9 | 214.2 | 212.2 | 220.3 | top |  |
| 17 | Belt of the Trickster (22325) | 168.3 |  |  |  | 168.3 | 207.8 | 172.2 | 216.6 | 178.8 | 246.5 | 196.3 | top |  |
| 18 | Bloodmail Belt (14614) | 197.4 |  |  | 8.7 | 206.2 | 241.0 | 209.5 | 231.0 | 207.4 | 245.5 | 221.4 | top |  |
| 19 | Nagmara's Whipping Belt (11866) | 199.9 |  |  |  | 199.9 | 242.7 | 195.8 | 209.9 | 194.6 | 240.6 | 197.4 | top |  |
| 20 | Moonsplitter Cord (278308) | 157.1 |  |  |  | 157.1 | 195.1 | 163.6 | 213.2 | 160.2 | 241.7 | 190.8 | top |  |
| 21 | Foresight Girdle of the Monkey (13387, suffix 622) | 197.0 |  |  |  | 197.0 | 237.3 | 200.4 | 224.5 | 198.9 | 237.5 | 211.3 | top |  |
| 21 | Foresight Girdle of the Monkey (13387, suffix 621) | 195.3 |  |  |  | 195.3 | 235.8 | 198.9 | 224.6 | 197.5 | 239.6 | 210.8 | top |  |
| 22 | Flamescarred Girdle (13526) | 189.8 |  |  |  | 189.8 | 238.4 | 194.9 | 200.0 | 178.0 | 213.1 | 193.3 | top |  |
| 23 | Masterwork Girdle of the Monkey (10269, suffix 622) | 191.8 |  |  |  | 191.8 | 231.4 | 195.1 | 219.9 | 194.5 | 233.0 | 206.6 | top |  |
| 23 | Masterwork Girdle of the Monkey (10269, suffix 621) | 190.2 |  |  |  | 190.2 | 229.8 | 193.6 | 220.0 | 193.1 | 235.1 | 206.0 | top |  |
| 24 | Mercurial Girdle of the Monkey (10154, suffix 622) | 190.8 |  |  |  | 190.8 | 230.2 | 194.1 | 219.0 | 193.6 | 232.1 | 205.6 | top |  |
| 24 | Mercurial Girdle of the Monkey (10154, suffix 621) | 189.2 |  |  |  | 189.2 | 228.6 | 192.6 | 219.1 | 192.2 | 234.2 | 205.1 | top |  |
| 25 | Girdle of Soothing Winds (278295) | 205.1 |  |  |  | 205.1 | 233.8 | 211.1 | 207.4 | 198.4 | 195.8 | 202.8 | top |  |
| 26 | Frostwolf Mail Belt (19088) | 193.4 |  |  |  | 193.4 | 229.7 | 196.8 | 218.3 | 194.2 | 230.4 | 206.1 | top, guide |  |
| 28 | Warpwood Binding (18393) | 186.8 |  |  |  | 186.8 | 223.1 | 194.0 | 215.3 | 187.1 | 227.2 | 201.2 | top, guide |  |
| 33 | Shadowcraft Belt (16713) | 150.5 |  |  | 11.4 | 161.8 | 192.7 | 164.8 | 194.0 | 169.2 | 212.3 | 181.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Sash of The Five Thunders (227010) | 166.5 |  |  | 10.6 | 177.1 | 201.2 | 181.0 | 176.9 | 170.4 | 168.7 | 174.2 | set partner |  |
| 49 | Beaststalker's Belt (16680) | 155.6 |  |  | 11.4 | 167.0 | 193.8 | 169.9 | 185.4 | 165.6 | 198.4 | 177.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Cord of The Five Thunders (227008) | 165.0 |  |  | 10.6 | 175.6 | 198.3 | 181.4 | 176.0 | 168.1 | 167.1 | 172.8 | set partner |  |
| 58 | Defiler's Mail Girdle (20195) | 155.3 |  |  | 14.4 | 169.7 | 192.1 | 175.2 | 170.6 | 162.7 | 161.4 | 167.0 | set partner |  |
| 61 | Defiler's Chain Girdle (20150) | 152.2 |  |  | 15.5 | 167.7 | 190.5 | 173.3 | 168.9 | 161.8 | 159.5 | 165.1 | set partner |  |
| 94 | Cord of Elements (16673) | 130.7 |  |  | 13.0 | 143.7 | 160.1 | 144.8 | 142.3 | 135.1 | 137.8 | 143.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Defiler's Lizardhide Girdle (20171) | 121.9 |  |  | 14.4 | 136.3 | 152.9 | 141.5 | 137.5 | 130.8 | 130.0 | 134.4 | set partner |  |
| 105 | Defiler's Leather Girdle (20190) | 118.9 |  |  | 14.4 | 133.3 | 150.3 | 138.6 | 134.9 | 128.8 | 127.0 | 131.4 | set partner |  |
| 118 | Wildheart Belt (16716) | 104.3 |  |  | 17.3 | 121.5 | 135.0 | 122.7 | 122.7 | 119.8 | 117.8 | 120.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Dreadmist Belt (16702) | 97.0 |  |  | 13.0 | 110.0 | 122.6 | 110.6 | 113.8 | 109.9 | 108.0 | 111.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | Magister's Belt (16685) | 79.9 |  |  | 13.0 | 92.9 | 100.9 | 93.4 | 95.0 | 91.4 | 90.9 | 93.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Devout Belt (16696) | 63.7 |  |  | 13.0 | 76.6 | 82.0 | 77.4 | 77.2 | 75.5 | 74.8 | 76.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (40 of 2003 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greatbear Legguards (278958) | 428.7 |  |  |  | 428.7 | 537.1 | 423.0 | 460.6 | 424.2 | 525.8 | 435.2 | top |  |
| 2 | Leggings of Forgotten Duty (278248) | 421.8 |  |  |  | 421.8 | 521.9 | 413.9 | 436.0 | 412.1 | 481.2 | 411.1 | top |  |
| 3 | Outrider's Chain Leggings (22673) | 381.8 |  |  |  | 381.8 | 499.2 | 381.6 | 461.6 | 391.6 | 499.0 | 422.6 | top, current | yes |
| 4 | Prestor's Stride (278553) | 380.0 |  |  |  | 380.0 | 461.2 | 391.7 | 434.6 | 377.0 | 461.7 | 411.6 | top |  |
| 5 | Nightsaber Leggings (279488) | 345.6 |  |  |  | 345.6 | 456.2 | 339.6 | 417.4 | 364.6 | 440.4 | 382.9 | top |  |
| 6 | Legguards of the Chromatic Defier (12903) | 349.5 |  |  |  | 349.5 | 422.4 | 358.3 | 413.2 | 353.6 | 454.3 | 387.3 | top, guide |  |
| 7 | Warstrife Leggings (11821) | 346.4 |  |  |  | 346.4 | 414.0 | 335.2 | 395.7 | 348.4 | 443.9 | 361.6 | top |  |
| 8 | Outrider's Leather Pants (22740) | 348.6 |  |  |  | 348.6 | 423.1 | 358.5 | 416.5 | 361.8 | 443.7 | 385.6 | top |  |
| 9 | Overgrowth Leggings (279516) | 332.5 |  |  |  | 332.5 | 416.8 | 324.7 | 337.4 | 324.8 | 319.2 | 328.1 | top |  |
| 10 | Kaldorei Resistance Leggings (278511) | 342.5 |  |  |  | 342.5 | 399.0 | 347.3 | 368.5 | 340.9 | 377.8 | 358.5 | top |  |
| 11 | Spiritcaller Leggings (280954) | 332.3 |  |  | 6.1 | 338.4 | 391.6 | 343.5 | 364.2 | 335.8 | 376.7 | 354.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 12 | Tristam Legguards (12964) | 339.4 |  |  |  | 339.4 | 391.2 | 327.4 | 373.1 | 333.5 | 390.3 | 345.0 | top, guide |  |
| 13 | Leggings of Borrowed Flesh (278436) | 278.6 |  |  |  | 278.6 | 332.9 | 289.3 | 336.8 | 277.9 | 379.9 | 310.0 | top |  |
| 14 | Leggings of Freedom and Sorrow (270115) | 283.8 |  |  |  | 283.8 | 349.2 | 282.9 | 327.4 | 286.4 | 375.8 | 300.4 | top |  |
| 15 | Dusksong Dungarees (278294) | 281.7 |  |  |  | 281.7 | 343.2 | 290.8 | 344.2 | 294.4 | 371.7 | 316.3 | top |  |
| 16 | Leggings of Destruction (18524) | 305.9 |  |  |  | 305.9 | 362.3 | 314.3 | 338.0 | 304.7 | 345.3 | 320.7 | top, guide |  |
| 17 | Spiritcaller Leggings (273932) | 309.9 |  |  |  | 309.9 | 359.7 | 314.7 | 334.0 | 307.7 | 345.3 | 324.5 | top |  |
| 18 | Leggings of Ancient Council (278443) | 311.0 |  |  |  | 311.0 | 357.3 | 320.2 | 313.8 | 300.5 | 296.6 | 307.5 | top |  |
| 19 | Beaststalker's Pants (16678) | 258.7 |  |  | 11.4 | 270.1 | 321.4 | 276.1 | 318.9 | 271.5 | 356.0 | 298.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Plaguehound Leggings (18736) | 245.3 |  |  |  | 245.3 | 337.7 | 239.2 | 315.7 | 260.8 | 352.2 | 283.2 | top |  |
| 21 | Outrider's Lizardhide Pants (22741) | 305.4 |  |  |  | 305.4 | 351.4 | 309.7 | 329.4 | 306.7 | 336.9 | 321.0 | top |  |
| 22 | Spiritcaller Kilt (280960) | 289.8 |  |  | 20.7 | 310.5 | 350.6 | 314.2 | 307.4 | 299.0 | 296.3 | 304.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 23 | Savage Gladiator Leggings (11728) | 287.8 |  |  |  | 287.8 | 343.5 | 292.7 | 325.9 | 290.5 | 345.8 | 310.0 | top, unvalued: set not in the sim |  |
| 24 | Cured Staghide Leggings (276339) | 254.8 |  |  |  | 254.8 | 314.7 | 252.9 | 292.8 | 254.3 | 344.4 | 267.4 | top |  |
| 25 | Masterwork Legplates of the Monkey (10273, suffix 638) | 281.1 |  |  |  | 281.1 | 338.8 | 286.1 | 320.6 | 283.3 | 340.3 | 301.6 | top |  |
| 27 | Outrider's Mail Leggings (22676) | 294.2 |  |  |  | 294.2 | 336.6 | 301.1 | 296.2 | 283.8 | 282.7 | 293.0 | top |  |
| 28 | Kilt of The Five Thunders (227005) | 250.7 |  |  | 10.6 | 261.4 | 332.9 | 252.9 | 262.2 | 251.6 | 249.1 | 255.4 | set partner |  |
| 30 | Spiritcaller Kilt (276538) | 272.4 |  |  | 20.7 | 293.1 | 330.8 | 296.5 | 290.4 | 282.5 | 279.9 | 287.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 31 | Spiritcaller Pants (280947) | 282.9 |  |  | 2.8 | 285.7 | 327.9 | 292.8 | 286.2 | 274.9 | 271.4 | 281.0 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 32 | Bloodmail Legguards (14612) | 272.9 |  |  | 8.7 | 281.6 | 327.3 | 285.8 | 305.2 | 279.1 | 317.1 | 295.4 | set partner |  |
| 35 | Shadowcraft Pants (16709) | 226.2 |  |  | 11.4 | 237.6 | 288.5 | 242.5 | 292.9 | 248.9 | 324.9 | 269.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Legplates of The Five Thunders (227020) | 256.9 |  |  | 10.6 | 267.5 | 301.5 | 270.6 | 264.7 | 257.4 | 257.8 | 265.6 | set partner |  |
| 64 | Leggings of The Five Thunders (227012) | 228.7 |  |  | 10.6 | 239.3 | 272.2 | 242.4 | 234.7 | 227.4 | 226.1 | 233.0 | set partner |  |
| 66 | Defias Enforcer's Legguards (276746) | 186.6 |  |  |  | 186.6 | 271.4 | 184.3 | 235.5 | 188.2 | 259.7 | 215.0 | unvalued: set not in the sim |  |
| 105 | Kilt of Elements (16668) | 181.6 |  |  | 13.0 | 194.6 | 218.7 | 196.8 | 188.7 | 179.3 | 182.1 | 188.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Magister's Leggings (16687) | 139.8 |  |  | 13.0 | 152.8 | 205.4 | 143.6 | 161.7 | 155.6 | 150.6 | 153.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Wildheart Kilt (16719) | 165.1 |  |  | 17.3 | 182.3 | 203.6 | 184.1 | 184.3 | 180.4 | 178.9 | 183.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Stormshroud Pants (15057) | 144.8 |  |  | 2.2 | 147.0 | 168.3 | 145.8 | 172.4 | 142.6 | 183.9 | 152.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 143 | Dreadmist Leggings (16699) | 135.8 |  |  | 13.0 | 148.7 | 167.6 | 150.2 | 152.9 | 149.7 | 145.7 | 149.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Devout Skirt (16694) | 118.4 |  |  | 13.0 | 131.4 | 147.1 | 132.7 | 134.4 | 131.5 | 128.4 | 131.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (42 of 1675 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Boots of Emerald Lightning (278444) | 305.0 |  |  |  | 305.0 | 400.0 | 298.7 | 354.4 | 310.6 | 373.0 | 328.5 | top | yes |
| 2 | Ashleaf Treads (278409) | 294.5 |  |  |  | 294.5 | 391.1 | 279.4 | 314.1 | 295.9 | 326.3 | 296.7 | top |  |
| 3 | Pulsewalker Boots (278919) | 290.7 |  |  |  | 290.7 | 351.7 | 300.1 | 343.2 | 295.4 | 368.9 | 318.6 | top |  |
| 4 | Ash Covered Boots (18716) | 265.9 |  |  |  | 265.9 | 319.2 | 257.4 | 321.8 | 271.7 | 366.3 | 288.1 | top |  |
| 5 | Boots of Hidden Tracks (278503) | 273.4 |  |  |  | 273.4 | 332.0 | 277.8 | 323.2 | 285.7 | 341.9 | 300.9 | top |  |
| 6 | Summitrider Footpads (278274) | 231.6 |  |  |  | 231.6 | 335.4 | 212.4 | 249.1 | 237.8 | 227.8 | 233.9 | top |  |
| 7 | Stillwater Striders (278930) | 239.2 |  |  |  | 239.2 | 292.2 | 247.7 | 296.8 | 251.3 | 323.2 | 271.4 | top |  |
| 8 | Flame Walkers (18047) | 255.1 |  |  |  | 255.1 | 305.7 | 253.4 | 279.2 | 241.5 | 291.0 | 263.3 | top |  |
| 9 | Defiler's Chain Greaves (20154) | 242.2 |  |  | 15.5 | 257.7 | 304.8 | 261.8 | 288.8 | 258.7 | 303.6 | 273.5 | top, current |  |
| 10 | Defiler's Mail Greaves (20199) | 242.2 |  |  | 14.4 | 256.7 | 303.8 | 260.8 | 287.8 | 257.7 | 302.6 | 272.5 | top |  |
| 11 | Drudge Boots (21532) | 242.3 |  |  |  | 242.3 | 290.5 | 246.2 | 283.5 | 252.4 | 302.4 | 267.6 | top |  |
| 12 | Foreststalker Treads (278480) | 237.9 |  |  |  | 237.9 | 288.5 | 245.6 | 284.3 | 248.0 | 299.6 | 263.1 | top |  |
| 13 | Bloodmail Boots (14616) | 217.1 |  |  | 8.7 | 225.8 | 298.6 | 217.3 | 246.5 | 225.2 | 248.8 | 234.5 | top |  |
| 14 | Beaststalker's Boots (16675) | 216.6 |  |  | 11.4 | 228.0 | 273.8 | 232.7 | 269.4 | 230.8 | 296.9 | 250.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Legionstriders (278266) | 254.5 |  |  |  | 254.5 | 294.3 | 257.2 | 256.5 | 249.1 | 243.2 | 251.4 | top |  |
| 16 | Wind Dancer Boots (13260) | 207.1 |  |  |  | 207.1 | 244.2 | 200.7 | 248.6 | 203.8 | 284.7 | 223.2 | top |  |
| 17 | Timmy's Galoshes (13402) | 224.6 |  |  |  | 224.6 | 269.0 | 229.0 | 260.4 | 226.2 | 282.2 | 243.6 | top, guide |  |
| 18 | Spiritcaller Boots (280959) | 225.2 |  |  | 20.7 | 245.9 | 277.0 | 248.9 | 243.1 | 236.6 | 234.8 | 241.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 19 | Octoclaw Chain Boots (280017) | 232.9 |  |  |  | 232.9 | 275.2 | 236.5 | 255.5 | 231.6 | 263.9 | 243.5 | top |  |
| 20 | Boots of Ferocity (22472) | 215.0 |  |  |  | 215.0 | 260.3 | 214.0 | 241.1 | 215.3 | 274.8 | 225.9 | top |  |
| 21 | Swiftdart Battleboots (13284) | 218.0 |  |  |  | 218.0 | 260.8 | 222.2 | 251.9 | 219.4 | 272.1 | 235.9 | top, guide |  |
| 22 | Thornrot Treads (278238) | 232.2 |  |  |  | 232.2 | 271.0 | 235.1 | 227.8 | 220.0 | 218.0 | 225.7 | top |  |
| 23 | Windreaver Greaves (13967) | 193.7 |  |  |  | 193.7 | 270.0 | 186.6 | 235.3 | 195.8 | 259.7 | 213.8 | top |  |
| 24 | Savage Gladiator Greaves (11731) | 218.5 |  |  |  | 218.5 | 261.3 | 222.5 | 249.4 | 220.5 | 267.3 | 236.6 | top, guide: set not in the sim |  |
| 25 | Spiritcaller Treads (280953) | 228.9 |  |  | 6.1 | 235.1 | 265.6 | 237.8 | 233.4 | 227.3 | 227.3 | 234.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 26 | Shadowcraft Boots (16711) | 178.7 |  |  | 11.4 | 190.1 | 241.7 | 190.6 | 237.7 | 200.1 | 264.2 | 216.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Mongoose Boots (18506) | 180.1 |  |  |  | 180.1 | 221.9 | 184.3 | 229.8 | 190.0 | 261.1 | 208.8 | top |  |
| 28 | Defiler's Leather Boots (20186) | 203.7 |  |  | 14.4 | 218.2 | 258.2 | 221.5 | 245.5 | 221.7 | 255.8 | 232.2 | top |  |
| 29 | Spiritcaller Boots (276541) | 204.3 |  |  | 20.7 | 225.0 | 253.0 | 227.8 | 222.0 | 216.1 | 214.7 | 220.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 30 | Snowrunners (278656) | 220.4 |  |  |  | 220.4 | 251.5 | 223.2 | 217.7 | 211.0 | 209.2 | 215.7 | top |  |
| 33 | Spiritcaller Greaves (280945) | 215.1 |  |  | 2.8 | 218.0 | 249.3 | 220.7 | 215.5 | 209.2 | 206.9 | 213.3 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 38 | Defiler's Lizardhide Boots (20167) | 196.5 |  |  | 14.4 | 210.9 | 245.9 | 213.8 | 229.8 | 212.1 | 233.6 | 219.7 | set partner |  |
| 50 | Treads of The Five Thunders (227023) | 200.1 |  |  | 10.6 | 210.7 | 237.1 | 213.2 | 208.2 | 201.9 | 202.9 | 208.9 | set partner |  |
| 55 | Slippers of The Five Thunders (227007) | 195.0 |  |  | 10.6 | 205.6 | 231.2 | 208.3 | 201.9 | 195.9 | 195.2 | 200.6 | set partner |  |
| 72 | Greaves of The Five Thunders (227015) | 174.8 |  |  | 10.6 | 185.5 | 210.3 | 187.8 | 181.6 | 175.6 | 175.1 | 180.3 | set partner |  |
| 108 | Boots of Elements (16670) | 131.7 |  |  | 13.0 | 144.7 | 167.1 | 147.9 | 155.7 | 137.6 | 169.0 | 149.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Dreadmist Sandals (16704) | 130.0 |  |  | 13.0 | 143.0 | 163.7 | 144.1 | 148.6 | 145.5 | 140.6 | 144.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Defias Enforcer's Prowlers (287021) | 136.2 |  |  |  | 136.2 | 158.5 | 137.5 | 140.4 | 137.1 | 132.0 | 136.6 | unvalued: set not in the sim |  |
| 141 | Wildheart Boots (16715) | 109.3 |  |  | 17.3 | 126.6 | 142.7 | 127.8 | 127.3 | 124.2 | 122.1 | 125.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Devout Sandals (16691) | 85.3 |  |  | 13.0 | 98.3 | 110.2 | 99.2 | 100.5 | 98.3 | 95.9 | 98.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Magister's Boots (16682) | 82.3 |  |  | 13.0 | 95.3 | 104.7 | 96.3 | 96.5 | 94.5 | 92.9 | 95.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Stormcloth Boots (10039) | 91.9 |  |  |  | 91.9 | 104.5 | 92.9 | 94.3 | 92.4 | 90.1 | 92.8 | unvalued: set not in the sim |  |

## finger (31 of 996 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Vigilance (275984) | 228.3 |  |  |  | 228.3 | 297.9 | 220.3 | 229.4 | 221.3 | 266.4 | 215.9 | top, guide |  |
| 2 | Watcher's Signet of Vigilance (275980) | 217.3 |  |  |  | 217.3 | 284.7 | 209.3 | 217.4 | 209.7 | 255.4 | 204.4 | top, guide |  |
| 3 | Tracker's Signet of Vigilance (275975) | 196.9 |  |  |  | 196.9 | 259.6 | 189.4 | 195.4 | 189.3 | 230.3 | 184.1 | top, guide |  |
| 4 | Nordrassil's Ward (279518) | 209.5 |  |  |  | 209.5 | 253.5 | 206.0 | 220.9 | 206.6 | 245.8 | 208.6 | top | yes |
| 5 | Gloomrunner's Ring (278426) | 162.8 |  |  |  | 162.8 | 252.8 | 147.6 | 206.7 | 179.1 | 212.6 | 183.9 | top | yes |
| 6 | Drakeclaw Band of Eluding (10795, suffix 1769) | 143.7 |  |  |  | 143.7 | 173.7 | 132.9 | 187.7 | 147.6 | 234.9 | 159.4 | top, current |  |
| 7 | Initiate's Signet of Vigilance (275971) | 165.4 |  |  |  | 165.4 | 221.2 | 158.4 | 161.5 | 157.2 | 194.2 | 152.4 | top |  |
| 8 | Ring of Root and Star (278506) | 158.0 |  |  |  | 158.0 | 191.8 | 157.2 | 183.2 | 165.0 | 205.2 | 170.8 | top |  |
| 9 | Band of the Bound Wyrm (278395) | 128.9 |  |  |  | 128.9 | 193.9 | 115.8 | 143.3 | 137.4 | 130.0 | 133.1 | top |  |
| 10 | Ring of Awareness (272409) | 147.3 |  |  |  | 147.3 | 181.1 | 142.6 | 158.5 | 145.1 | 191.5 | 146.5 | top |  |
| 11 | Cutthroat's Signet (272408) | 125.5 |  |  |  | 125.5 | 190.8 | 116.2 | 166.0 | 139.2 | 178.7 | 146.5 | top, current |  |
| 12 | Basaltus' Seal (278269) | 155.5 |  |  |  | 155.5 | 190.5 | 152.6 | 167.8 | 157.3 | 183.8 | 156.1 | top |  |
| 13 | Prismatic Band of Eluding (12017, suffix 1772) | 110.0 |  |  |  | 110.0 | 130.8 | 101.6 | 153.4 | 117.2 | 186.0 | 129.2 | top |  |
| 14 | Band of the Better Half (284716) | 137.2 |  |  |  | 137.2 | 182.3 | 132.9 | 127.6 | 133.1 | 141.5 | 129.4 | top, unvalued: set not in the sim |  |
| 15 | Jungle Ring of Eluding (12016, suffix 1771) | 106.2 |  |  |  | 106.2 | 125.8 | 97.6 | 147.4 | 112.8 | 178.4 | 124.0 | top |  |
| 16 | Ezra's Seal of Authenticity (276396) | 140.5 |  |  |  | 140.5 | 166.1 | 134.3 | 160.4 | 144.2 | 177.7 | 147.3 | top |  |
| 17 | Warden's Signet of Ferocity (275981) | 118.8 |  |  |  | 118.8 | 174.2 | 107.9 | 132.4 | 127.5 | 119.7 | 122.6 | top |  |
| 18 | Band of the Steadfast Hero (22331) | 138.6 |  |  |  | 138.6 | 169.4 | 135.0 | 149.2 | 138.3 | 173.1 | 139.0 | top |  |
| 19 | Dark Iron Ring of Eluding (11945, suffix 1766) | 102.3 |  |  |  | 102.3 | 120.8 | 93.5 | 141.3 | 108.3 | 170.8 | 118.8 | top |  |
| 20 | Arctic Ring of Eluding (12014, suffix 1766) | 102.3 |  |  |  | 102.3 | 120.8 | 93.5 | 141.3 | 108.3 | 170.8 | 118.8 | top |  |
| 21 | Swamp Ring of Eluding (12015, suffix 1766) | 102.3 |  |  |  | 102.3 | 120.8 | 93.5 | 141.3 | 108.3 | 170.8 | 118.8 | top |  |
| 22 | Watcher's Signet of Ferocity (275976) | 111.6 |  |  |  | 111.6 | 166.0 | 100.6 | 124.7 | 119.9 | 112.5 | 115.2 | top |  |
| 23 | Purified Loop (278927) | 136.3 |  |  |  | 136.3 | 165.3 | 133.3 | 146.4 | 136.3 | 164.5 | 135.7 | top |  |
| 24 | Innervating Band (18701) | 107.8 |  |  |  | 107.8 | 134.3 | 110.2 | 144.3 | 119.2 | 163.7 | 129.4 | top |  |
| 25 | Myrmidon's Signet (2246) | 131.5 |  |  |  | 131.5 | 157.0 | 132.9 | 154.8 | 141.9 | 159.8 | 146.9 | top, guide |  |
| 26 | Naglering (11669) | 122.7 | 8.8 |  |  | 131.5 | 158.5 | 129.3 | 137.5 | 128.4 | 152.7 | 129.2 | top |  |
| 27 | Nighthunt Signet (278547) | 121.9 |  |  |  | 121.9 | 142.6 | 123.2 | 148.0 | 129.1 | 157.1 | 139.3 | top |  |
| 35 | Ring of Demonic Potency (18315) | 120.9 |  |  |  | 120.9 | 149.8 | 117.2 | 130.2 | 119.3 | 153.9 | 119.1 | top |  |
| 47 | Band of Flesh (13373) | 119.3 |  |  |  | 119.3 | 141.7 | 120.4 | 132.0 | 124.8 | 130.1 | 127.0 | top |  |
| 133 | Signet of the Soulless Rider (284102) | 27.4 |  |  |  | 27.4 | 47.1 | 21.8 | 31.4 | 30.2 | 30.8 | 31.2 | unvalued: set not in the sim |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (54 of 116 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 207.5 |  |  |  | 207.5 | 264.2 | 206.2 | 241.0 | 196.6 | 292.3 | 218.8 | top | yes |
| 2 | Frostwolf Insignia Rank 6 (17909) | 150.2 |  |  |  | 150.2 | 171.5 | 130.7 | 198.0 | 154.5 | 235.0 | 164.8 | top, current: unmodelled use |  |
| 3 | Seed of Eternity (278208) | 149.0 |  |  |  | 149.0 | 185.8 | 143.7 | 160.5 | 145.4 | 196.2 | 145.7 | top |  |
| 4 | Adaptive Combat Assistant (272437) | 59.4 | 98.6 |  |  | 158.0 | 190.3 | 153.6 | 144.1 | 149.8 | 158.5 | 144.9 | top |  |
| 5 | Flamebreak Talisman (280071) | 36.6 | 134.0 |  |  | 170.6 | 185.5 | 176.5 | 174.5 | 164.3 | 173.6 | 176.1 | top, current | yes |
| 6 | Defender's Grip Stabilizer (272440) | 122.1 |  |  |  | 122.1 | 155.9 | 114.9 | 131.1 | 113.1 | 183.5 | 115.0 | top, guide |  |
| 7 | Darkmoon Card: Heroism (19287) | 0.0 | 118.4 |  |  | 118.4 | 118.4 | 118.4 | 118.4 | 118.4 | 118.4 | 118.4 | top |  |
| 8 | Smotts' Compass (4130) | 75.1 |  |  |  | 75.1 | 85.7 | 65.4 | 99.0 | 77.2 | 117.5 | 82.4 | top |  |
| 9 | Mark of Tyranny (13966) | 75.1 |  |  |  | 75.1 | 85.7 | 65.4 | 99.0 | 77.2 | 117.5 | 82.4 | top, guide |  |
| 10 | Frostwolf Insignia Rank 3 (17906) | 75.1 |  |  |  | 75.1 | 85.7 | 65.4 | 99.0 | 77.2 | 117.5 | 82.4 | top, unvalued: unmodelled use |  |
| 11 | Frostwolf Insignia Rank 4 (17907) | 75.1 |  |  |  | 75.1 | 85.7 | 65.4 | 99.0 | 77.2 | 117.5 | 82.4 | top, unvalued: unmodelled use |  |
| 12 | Frostwolf Insignia Rank 5 (17908) | 75.1 |  |  |  | 75.1 | 85.7 | 65.4 | 99.0 | 77.2 | 117.5 | 82.4 | top, unvalued: unmodelled use |  |
| 13 | Arena Grand Master (19024) | 75.1 |  |  |  | 75.1 | 85.7 | 65.4 | 99.0 | 77.2 | 117.5 | 82.4 | top, unvalued: unmodelled use |  |
| 14 | The Lion Horn of Stormwind (14557) | 75.1 |  |  |  | 75.1 | 95.9 | 70.7 | 80.7 | 69.6 | 112.9 | 70.8 | top |  |
| 15 | Chained Essence of Eranikus (10455) | 0.0 | 111.4 |  |  | 111.4 | 111.4 | 111.4 | 111.4 | 111.4 | 111.4 | 111.4 | top, guide |  |
| 16 | Golden Banana (270226) | 0.0 | 85.7 |  |  | 85.7 | 85.7 | 85.7 | 85.7 | 85.7 | 85.7 | 85.7 | top |  |
| 17 | Fingerbreaker Stamp (276743) | 56.4 |  |  |  | 56.4 | 72.0 | 53.0 | 60.5 | 52.2 | 84.7 | 53.1 | top |  |
| 18 | Prism of Duality (278304) | 32.5 |  |  |  | 32.5 | 81.8 | 18.7 | 40.5 | 36.3 | 33.7 | 33.6 | top |  |
| 19 | Shen'dralar Relic (277559) | 64.7 |  |  |  | 64.7 | 80.5 | 67.3 | 70.3 | 65.3 | 65.9 | 68.8 | top |  |
| 20 | Defiler's Talisman (20072) | 66.1 |  |  |  | 66.1 | 79.0 | 66.4 | 71.5 | 70.1 | 66.0 | 68.7 | top, unvalued: unmodelled use |  |
| 21 | Relentless Raider's Seal (272060) | 63.7 |  |  |  | 63.7 | 78.0 | 65.3 | 69.1 | 65.7 | 64.4 | 67.1 | top |  |
| 23 | Force of Will (11810) | 37.6 | 9.8 |  |  | 47.4 | 57.8 | 45.1 | 50.1 | 44.6 | 66.3 | 45.2 | top |  |
| 25 | Defiler's Talisman (21115) | 55.1 |  |  |  | 55.1 | 65.9 | 55.3 | 59.6 | 58.4 | 55.0 | 57.2 | top, unvalued: unmodelled use |  |
| 26 | Eye of the Beast (13968) | 11.1 | 46.7 |  |  | 57.9 | 59.5 | 61.7 | 61.0 | 58.0 | 57.8 | 59.0 | top |  |
| 31 | Hyper-Radiant Flame Reflector (18638) | 38.7 |  |  |  | 38.7 | 54.5 | 45.0 | 42.9 | 32.1 | 42.0 | 44.6 | unvalued: unmodelled use |  |
| 38 | Cannonball Runner (13382) | 13.6 |  |  |  | 13.6 | 34.1 | 7.8 | 16.9 | 15.1 | 14.0 | 14.0 | unvalued: unmodelled use |  |
| 55 | Vigilance Charm (18370) | 9.6 |  |  |  | 9.6 | 9.1 | 9.7 | 10.2 | 10.4 | 11.7 | 12.1 | guide |  |
| 58 | Infernal Lasso (219345) | 7.8 |  |  |  | 7.8 | 7.7 | 8.0 | 7.7 | 7.7 | 7.9 | 7.9 | unvalued: unmodelled use |  |
| 68 | Ankh of Life (1713) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | 0.5 | 0.5 | 0.5 | 0.5 | unvalued: unmodelled use |  |
| 71 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.4 | 0.1 | 0.0 | unvalued: unmodelled use |  |
| 75 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (37 of 596 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 568.8 |  |  | 568.8 | 568.8 | 568.8 | 568.8 | 568.8 | 568.8 | 568.8 | top, current | yes |
| 2 | Greenhammer (279261) | 124.3 |  | 180.4 |  | 304.7 | 367.6 | 294.6 | 334.0 | 316.3 | 335.4 | 318.6 | top, guide |  |
| 3 | Stormwraith's Talon (278220) | 111.5 |  | 151.8 |  | 263.4 | 287.0 | 266.5 | 284.6 | 271.7 | 285.6 | 275.0 | top |  |
| 4 | Deepscar Knucklebreaker (278555) | 84.9 |  | 175.6 |  | 260.5 | 275.0 | 262.9 | 268.3 | 265.4 | 260.4 | 263.8 | top |  |
| 5 | Bagh Nakh (250618) | 78.0 |  | 143.7 |  | 221.7 | 241.7 | 223.7 | 252.1 | 230.7 | 270.2 | 239.8 | top |  |
| 6 | Dreadmire Hatchet (278227) | 82.2 |  | 172.8 |  | 255.1 | 268.5 | 255.4 | 261.5 | 260.3 | 257.3 | 260.5 | top |  |
| 7 | Bone Slicing Hatchet (18737) | 78.0 |  | 130.5 |  | 208.5 | 228.4 | 210.5 | 238.8 | 217.4 | 256.9 | 226.6 | top |  |
| 8 | Well Balanced Axe (18347) | 92.3 |  | 116.2 |  | 208.5 | 230.5 | 210.2 | 236.3 | 217.6 | 249.4 | 224.8 | top |  |
| 9 | Mastersmith's Hammer (18048) | 148.8 |  | 38.4 |  | 187.2 | 237.5 | 177.7 | 196.9 | 192.2 | 188.3 | 190.4 | top |  |
| 10 | Darkspear Skirmisher's Bludgeon (272091) | 76.4 |  | 137.6 |  | 213.9 | 227.7 | 214.3 | 220.0 | 218.5 | 213.9 | 216.7 | top |  |
| 11 | Bandalar's Grasp (278209) | 153.0 |  | 64.8 |  | 217.8 | 227.4 | 220.6 | 220.7 | 219.4 | 218.0 | 220.4 | top |  |
| 12 | Dream's Divide (279513) | 184.1 |  | -13.4 |  | 170.7 | 221.1 | 161.9 | 180.4 | 175.4 | 171.8 | 174.1 | top |  |
| 13 | Lefty's Brass Knuckle (22317) | 54.3 |  | 116.9 |  | 171.2 | 184.2 | 172.9 | 197.5 | 178.5 | 217.6 | 188.9 | top |  |
| 14 | The Tangleclaw (278668) | 162.8 |  | 44.1 |  | 206.9 | 216.8 | 208.9 | 211.9 | 205.5 | 206.8 | 211.3 | top |  |
| 15 | Matron's Call (278551) | 132.6 |  | 73.4 |  | 206.0 | 216.6 | 208.2 | 209.8 | 208.9 | 206.4 | 208.9 | top |  |
| 16 | Ironfoe (11684) | 0.0 | 95.3 | 121.0 |  | 216.2 | 216.2 | 216.2 | 216.2 | 216.2 | 216.2 | 216.2 | top, guide |  |
| 17 | Secare'alas, Edge of Shattering Skies (278461) | 71.2 |  | 95.3 |  | 166.5 | 216.1 | 155.1 | 176.7 | 172.3 | 167.4 | 169.0 | top |  |
| 18 | Timeworn Mace (18376) | 84.5 |  | 115.6 |  | 200.2 | 214.3 | 200.8 | 203.8 | 201.9 | 199.6 | 202.8 | top |  |
| 19 | Hurley's Tankard (18044) | 85.6 |  | 109.5 |  | 195.1 | 213.6 | 196.1 | 211.3 | 201.9 | 213.7 | 204.2 | top |  |
| 20 | Demon's Claw of the Channeler (15240, suffix 990630) | 105.6 |  | 97.4 |  | 203.0 | 211.4 | 204.8 | 205.8 | 204.8 | 203.1 | 205.1 | top |  |
| 21 | Ribsplitter of the Monkey (12527, suffix 602) | 70.0 |  | 112.6 |  | 182.6 | 197.8 | 183.9 | 201.1 | 189.1 | 208.7 | 193.3 | top |  |
| 22 | Mass of McGowan (13006) | 64.7 |  | 130.1 |  | 194.9 | 205.1 | 195.2 | 199.9 | 199.0 | 196.9 | 199.4 | top |  |
| 23 | Willey's Back Scratcher (22404) | 73.0 |  | 117.5 |  | 190.5 | 203.1 | 190.9 | 196.3 | 194.9 | 190.4 | 193.1 | top |  |
| 24 | Beastbreaker (278222) | 46.3 |  | 145.7 |  | 192.0 | 199.2 | 192.3 | 195.5 | 194.8 | 192.0 | 193.5 | top |  |
| 26 | Eskhandar's Right Claw (18203) | 0.0 | 51.5 | 142.2 | 3.7 | 197.3 | 197.3 | 197.3 | 197.3 | 197.3 | 197.3 | 197.3 | top |  |
| 29 | Deathbringer (17068) | 0.0 | 10.8 | 181.3 |  | 192.1 | 192.1 | 192.1 | 192.1 | 192.1 | 192.1 | 192.1 | top |  |
| 49 | Fist of Stone (17733) | 60.8 |  | 91.0 |  | 151.8 | 163.6 | 152.1 | 156.7 | 155.4 | 151.7 | 154.1 | unvalued: unmodelled chance on hit |  |
| 55 | Hand of Edward the Odd (2243) | 102.0 | 2.2 | 48.2 |  | 152.4 | 149.5 | 155.0 | 150.7 | 150.3 | 152.6 | 152.6 | guide |  |
| 89 | Masterwork Stormhammer (12794) | 0.0 | 11.5 | 110.2 |  | 121.8 | 121.8 | 121.8 | 121.8 | 121.8 | 121.8 | 121.8 | guide |  |
| 102 | Demonfork (12621) | 0.0 |  | 109.9 |  | 109.9 | 109.9 | 109.9 | 109.9 | 109.9 | 109.9 | 109.9 | unvalued: unmodelled chance on hit |  |
| 105 | Fist of the Damned (10804) | 18.8 |  | 78.4 |  | 97.2 | 102.4 | 96.1 | 98.6 | 95.8 | 106.7 | 96.1 | unvalued: unmodelled chance on hit |  |
| 108 | Hurd Smasher (13198) | 0.0 |  | 106.2 |  | 106.2 | 106.2 | 106.2 | 106.2 | 106.2 | 106.2 | 106.2 | unvalued: unmodelled chance on hit |  |
| 114 | Fist of Stone (17943) | 13.7 |  | 85.6 |  | 99.3 | 101.5 | 99.6 | 98.0 | 97.4 | 97.8 | 98.2 | unvalued: unmodelled chance on hit |  |
| 116 | Serenity (12781) | 0.0 |  | 98.7 |  | 98.7 | 98.7 | 98.7 | 98.7 | 98.7 | 98.7 | 98.7 | unvalued: unmodelled chance on hit |  |
| 160 | Keris of Zul'Serak (12582) | 0.0 | 2.4 | 25.8 |  | 28.2 | 28.2 | 28.2 | 28.2 | 28.2 | 28.2 | 28.2 | guide |  |
| 169 | Julie's Dagger (6660) | 0.0 |  | 14.6 |  | 14.6 | 14.6 | 14.6 | 14.6 | 14.6 | 14.6 | 14.6 | unvalued: unmodelled chance on hit |  |
| 171 | Enchanted Azsharite Felbane Dagger (10697) | 7.7 |  | 1.7 |  | 9.4 | 9.1 | 9.6 | 9.8 | 9.9 | 9.4 | 9.4 | unvalued: unmodelled use |  |

## offhand (47 of 2050 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Barrow Bastion (278992) | 1086.4 |  |  |  | 1086.4 | 1266.9 | 1084.3 | 1053.5 | 988.8 | 1234.6 | 1227.9 | top, top shield | yes |
| 2 | Crystalline Rampart (278658) | 992.0 |  |  |  | 992.0 | 1164.5 | 997.8 | 933.7 | 896.9 | 1069.9 | 1129.7 | top, top shield |  |
| 3 | Bulwark of Lost Seasons (278216) | 985.0 |  |  |  | 985.0 | 1154.3 | 988.9 | 925.6 | 875.8 | 1119.2 | 1112.7 | top, top shield |  |
| 4 | The Immovable Object (19321) | 901.1 |  |  |  | 901.1 | 1048.1 | 908.8 | 853.6 | 824.2 | 1071.9 | 1145.3 | top, top shield |  |
| 5 | Evergreen Shield (279262) | 981.3 |  |  |  | 981.3 | 1138.1 | 996.4 | 923.8 | 885.8 | 1058.7 | 1120.2 | top, top shield, current |  |
| 6 | Draconian Deflector (12602) | 911.5 |  |  |  | 911.5 | 1072.8 | 918.1 | 865.1 | 816.8 | 1034.2 | 1034.9 | top, top shield |  |
| 7 | Intricately Runed Shield (18696) | 813.3 |  |  |  | 813.3 | 944.0 | 820.4 | 767.3 | 740.7 | 975.0 | 1042.5 | top, top shield |  |
| 8 | Avalanchion's Stony Hide (18673) | 822.7 |  |  |  | 822.7 | 957.0 | 830.6 | 778.3 | 750.4 | 939.7 | 999.8 | top, top shield |  |
| 9 | Antique Bulwark (281637) | 851.8 |  |  |  | 851.8 | 998.2 | 856.2 | 808.7 | 769.3 | 953.9 | 960.7 | top, top shield |  |
| 10 | Darrowshire Strongguard (14002) | 852.9 |  |  |  | 852.9 | 995.2 | 859.4 | 801.5 | 765.2 | 950.5 | 976.5 | top, top shield |  |
| 11 | Barrier Shield (18499) | 756.8 |  |  |  | 756.8 | 902.6 | 773.4 | 751.1 | 716.2 | 982.0 | 990.8 | top, top shield |  |
| 12 | Observer's Shield (18485) | 818.9 |  |  |  | 818.9 | 983.6 | 816.6 | 771.9 | 739.3 | 888.4 | 938.4 | top, top shield |  |
| 13 | Bloodfur Bulwark (280063) | 784.8 |  |  |  | 784.8 | 936.7 | 802.2 | 782.5 | 746.4 | 977.1 | 981.1 | top, top shield |  |
| 14 | Petrified Bark Shield (18352) | 752.3 |  |  |  | 752.3 | 872.9 | 758.9 | 704.0 | 679.2 | 915.4 | 980.8 | top |  |
| 15 | Sacred Protector (16998) | 843.3 |  |  |  | 843.3 | 977.7 | 852.8 | 792.5 | 762.1 | 914.5 | 967.3 | top, top shield |  |
| 16 | Skullflame Shield (1168) | 818.7 | 21.0 |  |  | 839.7 | 974.7 | 853.0 | 780.1 | 743.7 | 911.5 | 964.7 | top, top shield, guide |  |
| 17 | Raptorscale Bulwark (280014) | 820.6 |  |  |  | 820.6 | 949.0 | 826.4 | 776.0 | 737.0 | 922.6 | 952.6 | top |  |
| 18 | Burrow Barricade (274418) | 815.8 |  |  |  | 815.8 | 948.0 | 825.2 | 765.3 | 735.5 | 877.0 | 927.2 | top |  |
| 19 | Draconian Aegis of the Legion (22336) | 818.0 |  |  |  | 818.0 | 945.9 | 827.8 | 762.4 | 732.8 | 892.0 | 944.2 | top |  |
| 20 | Husk of Nerub'enkan (13529) | 812.6 |  |  |  | 812.6 | 945.6 | 820.7 | 761.5 | 730.1 | 890.7 | 930.8 | top |  |
| 21 | Masterwork Shield of the Defender (10271, suffix 990423) | 809.2 |  |  |  | 809.2 | 943.3 | 815.6 | 764.1 | 730.9 | 901.0 | 929.9 | top |  |
| 21 | Masterwork Shield of the Monkey (10271, suffix 612) | 797.4 |  |  |  | 797.4 | 931.4 | 807.5 | 772.6 | 727.5 | 911.4 | 934.4 | top |  |
| 22 | Hyperion Shield of the Defender (10367, suffix 990423) | 809.2 |  |  |  | 809.2 | 943.3 | 815.6 | 764.1 | 730.9 | 901.0 | 929.9 | top |  |
| 22 | Hyperion Shield of the Monkey (10367, suffix 612) | 797.4 |  |  |  | 797.4 | 931.4 | 807.5 | 772.6 | 727.5 | 911.4 | 934.4 | top |  |
| 23 | Exalted Shield of the Defender (14982, suffix 990423) | 809.2 |  |  |  | 809.2 | 943.3 | 815.6 | 764.1 | 730.9 | 901.0 | 929.9 | top |  |
| 23 | Exalted Shield of the Monkey (14982, suffix 613) | 799.0 |  |  |  | 799.0 | 933.0 | 809.0 | 772.5 | 728.9 | 909.3 | 934.9 | top |  |
| 23 | Exalted Shield of the Monkey (14982, suffix 612) | 797.4 |  |  |  | 797.4 | 931.4 | 807.5 | 772.6 | 727.5 | 911.4 | 934.4 | top |  |
| 24 | Triumphant Shield of the Monkey (15687, suffix 614) | 802.9 |  |  |  | 802.9 | 938.0 | 813.0 | 778.5 | 733.4 | 916.9 | 940.1 | top |  |
| 25 | Argent Defender (13243) | 810.9 |  |  |  | 810.9 | 941.6 | 820.2 | 758.2 | 728.5 | 882.1 | 934.1 | top |  |
| 26 | Crest of Supremacy (10835) | 804.3 |  |  |  | 804.3 | 938.9 | 810.9 | 771.6 | 728.4 | 914.4 | 920.1 | top |  |
| 27 | Rattlecage Buckler (14528) | 807.4 |  |  |  | 807.4 | 933.0 | 816.9 | 753.0 | 723.5 | 878.7 | 929.8 | top |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 103.3 |  |  |  | 103.3 | 127.5 | 105.1 | 132.1 | 113.1 | 144.3 | 120.1 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 103.3 |  |  |  | 103.3 | 127.5 | 105.1 | 132.1 | 113.1 | 144.3 | 120.1 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 103.3 |  |  |  | 103.3 | 127.5 | 105.1 | 132.1 | 113.1 | 144.3 | 120.1 | top held |  |
| 95 | Elegant Scepter of the Monkey (15940, suffix 611) | 93.9 |  |  |  | 93.9 | 115.9 | 95.6 | 120.0 | 102.8 | 131.1 | 109.2 | top held |  |
| 96 | Bonecaster's Star of the Monkey (15986, suffix 611) | 93.9 |  |  |  | 93.9 | 115.9 | 95.6 | 120.0 | 102.8 | 131.1 | 109.2 | top held |  |
| 97 | Astral Orb of the Monkey (15987, suffix 611) | 93.9 |  |  |  | 93.9 | 115.9 | 95.6 | 120.0 | 102.8 | 131.1 | 109.2 | top held |  |
| 98 | Resplendent Orb of the Monkey (15988, suffix 611) | 93.9 |  |  |  | 93.9 | 115.9 | 95.6 | 120.0 | 102.8 | 131.1 | 109.2 | top held |  |
| 99 | Tome of the Darkspear Prophecy (272087) | 108.8 |  |  |  | 108.8 | 126.4 | 109.4 | 116.4 | 114.1 | 108.6 | 112.3 | top held |  |
| 100 | Tome of Knowledge (13385) | 91.1 |  |  |  | 91.1 | 107.8 | 92.6 | 112.6 | 98.8 | 122.5 | 105.2 | top held |  |
| 101 | Despair's End (278405) | 104.1 |  |  |  | 104.1 | 118.2 | 104.9 | 110.4 | 108.5 | 104.1 | 107.1 | top held |  |
| 102 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 84.5 |  |  |  | 84.5 | 104.3 | 86.0 | 108.0 | 92.5 | 118.0 | 98.2 | top held |  |
| 107 | Arachnidian Branch of the Monkey (15985, suffix 608) | 84.5 |  |  |  | 84.5 | 104.3 | 86.0 | 108.0 | 92.5 | 118.0 | 98.2 | top held |  |
| 117 | Ancient Cornerstone Grimoire (17067) | 78.4 |  |  |  | 78.4 | 85.6 | 79.3 | 81.8 | 80.5 | 78.4 | 80.1 | unvalued: unmodelled use |  |
| 122 | Book of the Dead (13353) | 60.0 |  |  |  | 60.0 | 67.6 | 60.4 | 63.9 | 62.5 | 59.9 | 61.6 | unvalued: unmodelled use |  |
| 124 | Furbolg Medicine Pouch (16768) | 55.1 |  |  |  | 55.1 | 65.9 | 55.3 | 59.6 | 58.4 | 55.0 | 57.2 | unvalued: unmodelled use |  |
| 159 | Lapidis Tankard of Tidesippe (4696) | -52.5 |  |  |  | -52.5 | -69.7 | -54.4 | -84.8 | -60.8 | -108.4 | -72.2 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 15.5 |  |  | 15.5 | 15.5 | 15.5 | 15.5 | 15.5 | 15.5 | 15.5 | top, current | yes |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Thunder (228176) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

