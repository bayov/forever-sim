# Shortlist: shaman_warden_max_survival

Made 2026-12-11 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `4884ab671e6b5157c9e4`, in 14m44s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.5% (above 8% hit), Defense 360.0 (below 440 Defense), miss+dodge+parry+block 59.6% (below uncrushable).

Final set: hit 8.5% (above 8% hit), Defense 360.0 (below 440 Defense), miss+dodge+parry+block 59.6% (below uncrushable).

Weights per point (the six largest):

- current: Parry 83.3996, Dodge 80.7132, Expertise 36.5894, Crit 22.0856, Hit 14.6646, Defense 8.9289
- below 8% hit: Parry 70.3035, Dodge 66.9271, Hit 44.3376, Expertise 34.8674, Crit 16.5098, Block 12.9782
- above 8% hit: Parry 83.5551, Dodge 80.8237, Expertise 36.8028, Crit 22.2076, Hit 15.0716, Defense 8.9288
- below 440 Defense: Parry 79.1399, Dodge 73.1738, Crit 21.1038, Hit 15.6771, Expertise 13.7525, Block -13.0392
- above 440 Defense: Parry 105.2797, Dodge 102.2366, Expertise 48.4422, Crit 25.6391, Hit 15.0170, Defense 10.8831
- below uncrushable: Dodge 110.3611, Parry 110.0569, Block 33.9333, Expertise 31.6217, Crit 18.3429, Hit 14.6646
- above uncrushable: Parry 78.8262, Dodge 76.5321, Expertise 24.8915, Crit 19.9421, Hit 14.6646, Defense 8.4099

## head (40 of 1924 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 393.0 |  |  |  | 393.0 | 373.1 | 393.1 | 368.7 | 482.8 | 440.3 | 378.1 | top |  |
| 2 | Howling Peak Helm (279515) | 367.8 |  |  |  | 367.8 | 352.2 | 367.9 | 348.1 | 444.5 | 405.8 | 352.9 | top |  |
| 3 | Mask of the Dreadmother (278936) | 376.9 |  |  |  | 376.9 | 375.0 | 376.9 | 382.2 | 442.1 | 436.5 | 368.8 | top |  |
| 4 | Outlaw's Collar (279253) | 359.0 |  |  |  | 359.0 | 348.9 | 359.2 | 346.0 | 430.2 | 385.3 | 348.8 | top |  |
| 5 | Helm of Narv (2245) | 374.7 |  |  |  | 374.7 | 378.2 | 374.7 | 361.8 | 427.8 | 390.9 | 361.0 | top, current | yes |
| 6 | Mask of Festering Madness (278237) | 325.6 |  |  |  | 325.6 | 347.0 | 326.0 | 309.5 | 405.5 | 370.8 | 318.6 | top |  |
| 7 | Roostkeeper's Visage (278273) | 362.6 |  |  |  | 362.6 | 377.2 | 362.8 | 357.2 | 400.4 | 388.1 | 344.5 | top |  |
| 8 | Dinofrill Casque (280019) | 336.7 |  |  |  | 336.7 | 331.1 | 336.9 | 321.9 | 387.5 | 348.3 | 321.3 | top, guide |  |
| 9 | Beaststalker's Cap (16677) | 317.7 |  |  | 7.4 | 325.1 | 318.1 | 325.1 | 309.9 | 382.0 | 349.5 | 311.9 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Warbear Helm (252485) | 316.2 |  |  |  | 316.2 | 322.6 | 316.2 | 310.7 | 364.4 | 337.4 | 313.4 | top |  |
| 11 | Backwood Helm (18421) | 296.1 |  |  |  | 296.1 | 280.4 | 296.2 | 278.4 | 350.3 | 314.4 | 280.6 | top, guide |  |
| 12 | Spiritcaller Crown (280957) | 314.8 |  |  | 5.3 | 320.0 | 325.7 | 320.2 | 312.5 | 342.6 | 320.3 | 309.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 13 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 290.3 |  |  |  | 290.3 | 284.5 | 290.3 | 274.7 | 342.1 | 311.7 | 278.0 | top |  |
| 14 | Spiritcaller Headdress (280963) | 283.9 |  |  | 6.5 | 290.4 | 340.5 | 291.0 | 286.0 | 291.8 | 274.4 | 280.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 15 | Shapeshifter's Helm (270117) | 269.6 |  |  |  | 269.6 | 254.7 | 269.7 | 267.2 | 337.1 | 327.6 | 260.5 | top |  |
| 16 | Savage Gladiator Helm (11729) | 299.3 |  |  |  | 299.3 | 305.4 | 299.3 | 290.1 | 334.4 | 307.2 | 288.9 | top, guide: set not in the sim |  |
| 17 | Helm of the Murkwatch (278417) | 286.9 |  |  |  | 286.9 | 333.2 | 287.5 | 285.3 | 287.5 | 267.0 | 271.9 | top |  |
| 18 | Shadowcraft Cap (16707) | 261.5 |  |  | 7.4 | 268.9 | 260.8 | 268.9 | 255.9 | 328.7 | 302.0 | 264.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Masterwork Circlet of the Monkey (10272, suffix 635) | 278.6 |  |  |  | 278.6 | 273.2 | 278.6 | 263.5 | 327.2 | 298.1 | 266.4 | top |  |
| 20 | Mercurial Circlet of the Monkey (10160, suffix 635) | 277.3 |  |  |  | 277.3 | 271.8 | 277.2 | 262.3 | 326.1 | 297.0 | 265.3 | top |  |
| 21 | Black Dragonscale Helm (252605) | 264.9 |  |  |  | 264.9 | 236.9 | 265.2 | 247.1 | 325.1 | 292.2 | 248.7 | top |  |
| 22 | Magnificent Helmet of the Monkey (15670, suffix 635) | 275.9 |  |  |  | 275.9 | 270.4 | 275.9 | 261.0 | 324.9 | 296.0 | 264.1 | top |  |
| 23 | Helm of Fire (8348) | 188.5 | 83.5 |  |  | 272.0 | 262.7 | 272.0 | 263.8 | 324.3 | 304.1 | 273.3 | top |  |
| 26 | Bone Ring Helm (14539) | 279.6 |  |  |  | 279.6 | 292.4 | 279.6 | 284.8 | 309.8 | 296.6 | 272.6 | top |  |
| 28 | Dreamcaller's Visage (278206) | 283.9 |  |  |  | 283.9 | 304.4 | 284.1 | 282.5 | 285.2 | 263.1 | 269.0 | top |  |
| 30 | Helmet of Ten Storms (16947) | 290.1 |  |  |  | 290.1 | 300.0 | 290.3 | 285.7 | 292.7 | 264.6 | 270.5 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Crown of Tyranny (13359) | 272.8 |  |  |  | 272.8 | 285.9 | 272.9 | 270.2 | 276.4 | 248.4 | 257.2 | top |  |
| 39 | Moon Guard Warhelm (278524) | 277.0 |  |  |  | 277.0 | 284.2 | 277.2 | 271.7 | 279.6 | 248.9 | 258.7 | top |  |
| 42 | Spiritcaller Helmet (280951) | 266.6 |  |  | 2.8 | 269.4 | 284.0 | 269.7 | 265.6 | 268.3 | 249.5 | 254.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 46 | Face of The Five Thunders (227021) | 260.8 |  |  | 7.6 | 268.3 | 274.9 | 268.6 | 265.7 | 272.0 | 250.1 | 255.7 | set partner |  |
| 57 | Crown of The Five Thunders (227013) | 239.6 |  |  | 7.6 | 247.2 | 254.1 | 247.4 | 242.8 | 249.5 | 225.7 | 231.2 | set partner |  |
| 62 | Coif of The Five Thunders (227002) | 238.6 |  |  | 7.6 | 246.1 | 252.3 | 246.5 | 241.4 | 249.9 | 229.2 | 232.9 | set partner |  |
| 71 | Coif of Elements (16667) | 205.7 |  |  | 9.1 | 214.8 | 224.3 | 215.0 | 212.5 | 214.6 | 200.8 | 203.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Defias Enforcer's Mask (287019) | 197.8 |  |  |  | 197.8 | 209.7 | 198.0 | 176.2 | 213.5 | 183.5 | 180.6 | unvalued: set not in the sim |  |
| 117 | Dreadmist Mask (16698) | 136.8 |  |  | 9.1 | 145.9 | 154.3 | 146.1 | 149.4 | 153.5 | 144.2 | 142.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Wildheart Cowl (16720) | 129.0 |  |  | 13.3 | 142.3 | 148.7 | 142.4 | 142.6 | 145.6 | 137.5 | 137.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Devout Crown (16693) | 121.6 |  |  | 9.1 | 130.7 | 138.1 | 130.8 | 133.8 | 137.9 | 129.3 | 127.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Magister's Crown (16686) | 112.5 |  |  | 9.1 | 121.6 | 126.3 | 121.7 | 125.6 | 128.8 | 121.5 | 118.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Twilight Cultist Cowl (20408) | 20.8 |  |  |  | 20.8 | 21.6 | 20.8 | 19.2 | 18.7 | 17.0 | 18.0 | unvalued: set not in the sim |  |
| 183 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (31 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 229.9 |  |  |  | 229.9 | 225.1 | 230.0 | 232.5 | 268.4 | 278.9 | 224.9 | top, current | yes |
| 2 | Talisman of Evasion (13177) | 174.8 |  |  |  | 174.8 | 149.4 | 175.0 | 169.4 | 230.8 | 244.3 | 167.6 | top, guide |  |
| 3 | Amulet of the Darkmoon (19491) | 159.9 |  |  |  | 159.9 | 144.5 | 159.8 | 149.9 | 218.1 | 201.2 | 162.1 | top, guide |  |
| 4 | Eskhandar's Collar (18205) | 178.0 |  |  | 6.6 | 184.6 | 174.3 | 184.8 | 178.9 | 214.9 | 209.4 | 178.3 | top |  |
| 5 | Great Bear's Mark (278323) | 173.6 |  |  |  | 173.6 | 178.7 | 173.8 | 160.5 | 201.6 | 189.0 | 161.9 | top |  |
| 6 | Evil Eye Pendant (18381) | 138.5 |  |  |  | 138.5 | 118.6 | 138.5 | 137.2 | 194.8 | 196.9 | 135.0 | top, guide |  |
| 7 | Verek's Collar (11755) | 151.0 |  |  |  | 151.0 | 140.1 | 151.1 | 148.8 | 181.4 | 192.8 | 146.6 | top, guide |  |
| 8 | Scout's Medallion (19534) | 129.7 |  |  |  | 129.7 | 119.4 | 129.7 | 121.9 | 176.1 | 160.5 | 129.8 | top |  |
| 9 | Skywarden Pendant (278298) | 134.3 |  |  |  | 134.3 | 155.8 | 134.7 | 128.8 | 175.3 | 160.8 | 134.3 | top |  |
| 10 | Prismatic Pendant of Eluding (12048, suffix 1773) | 126.3 |  |  |  | 126.3 | 102.5 | 126.4 | 112.9 | 173.4 | 174.9 | 122.2 | top |  |
| 10 | Prismatic Pendant of the Defender (12048, suffix 990423) | 106.1 |  |  |  | 106.1 | 111.8 | 106.2 | 113.4 | 118.3 | 120.5 | 104.1 | top |  |
| 11 | Onyxia Tooth Pendant (18404) | 134.4 |  |  |  | 134.4 | 159.6 | 134.9 | 139.2 | 169.8 | 153.5 | 145.3 | top |  |
| 12 | Jungle Necklace of Eluding (12046, suffix 1769) | 121.3 |  |  |  | 121.3 | 98.5 | 121.4 | 108.5 | 165.5 | 167.8 | 117.1 | top |  |
| 12 | Jungle Necklace of the Defender (12046, suffix 990424) | 100.8 |  |  |  | 100.8 | 105.8 | 100.8 | 107.8 | 112.6 | 115.2 | 98.7 | top |  |
| 13 | Medallion of Grand Marshal Morris (13091) | 126.9 |  |  |  | 126.9 | 127.0 | 126.9 | 140.5 | 149.1 | 164.5 | 121.7 | top |  |
| 14 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 116.2 |  |  |  | 116.2 | 94.6 | 116.3 | 104.1 | 157.6 | 160.6 | 112.0 | top |  |
| 15 | Swamp Pendant of Eluding (12045, suffix 1768) | 116.2 |  |  |  | 116.2 | 94.6 | 116.3 | 104.1 | 157.6 | 160.6 | 112.0 | top |  |
| 16 | Horn of Ve'han (275736) | 117.4 |  |  |  | 117.4 | 160.2 | 117.9 | 126.9 | 131.4 | 135.7 | 114.9 | top |  |
| 17 | Arctic Pendant of Eluding (12044, suffix 1763) | 111.1 |  |  |  | 111.1 | 90.6 | 111.2 | 99.7 | 149.7 | 153.4 | 107.0 | top |  |
| 18 | Artifact Seeker's Pendant (277202) | 124.6 |  |  |  | 124.6 | 124.2 | 124.6 | 122.6 | 153.1 | 142.2 | 126.6 | top |  |
| 19 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 106.1 |  |  |  | 106.1 | 86.7 | 106.2 | 95.2 | 141.8 | 146.2 | 101.9 | top |  |
| 20 | Vermilion Necklace of Eluding (12027, suffix 1760) | 106.1 |  |  |  | 106.1 | 86.7 | 106.2 | 95.2 | 141.8 | 146.2 | 101.9 | top |  |
| 20 | Vermilion Necklace of the Defender (12027, suffix 990424) | 100.8 |  |  |  | 100.8 | 105.8 | 100.8 | 107.8 | 112.6 | 115.2 | 98.7 | top |  |
| 21 | Obsidian Pendant of Eluding (12035, suffix 1760) | 106.1 |  |  |  | 106.1 | 86.7 | 106.2 | 95.2 | 141.8 | 146.2 | 101.9 | top |  |
| 22 | Granite Necklace of Eluding (12036, suffix 1760) | 106.1 |  |  |  | 106.1 | 86.7 | 106.2 | 95.2 | 141.8 | 146.2 | 101.9 | top |  |
| 22 | Granite Necklace of the Defender (12036, suffix 990424) | 100.8 |  |  |  | 100.8 | 105.8 | 100.8 | 107.8 | 112.6 | 115.2 | 98.7 | top |  |
| 29 | Gorget of Remorse (278475) | 111.2 |  |  |  | 111.2 | 132.8 | 111.5 | 103.5 | 123.2 | 111.1 | 108.9 | top |  |
| 30 | Mark of Captivity (287024) | 110.1 |  |  |  | 110.1 | 114.6 | 110.1 | 118.6 | 124.3 | 128.3 | 107.5 | top |  |
| 31 | Everstaring Abomination Eye (284097) | 84.6 |  |  |  | 84.6 | 122.6 | 85.0 | 87.9 | 89.8 | 83.5 | 84.6 | top |  |
| 32 | Shockseed Amulet (278546) | 107.0 |  |  |  | 107.0 | 112.1 | 107.2 | 108.7 | 119.0 | 106.8 | 107.8 | top |  |
| 69 | Lei of Lilies (1315) | 53.9 |  |  |  | 53.9 | 60.4 | 53.9 | 55.1 | 57.6 | 53.1 | 54.0 | unvalued: unmodelled use |  |

## shoulder (42 of 1634 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkspear Epaulets (272106) | 326.6 |  |  |  | 326.6 | 302.1 | 326.8 | 302.5 | 400.9 | 359.5 | 310.6 | top, guide |  |
| 2 | Spaulders of Lost Paths (278421) | 321.8 |  |  |  | 321.8 | 329.4 | 322.3 | 302.7 | 395.7 | 378.7 | 311.2 | top |  |
| 3 | Defiler's Chain Pauldrons (20158) | 315.1 |  |  | 14.2 | 329.2 | 320.9 | 329.3 | 314.1 | 385.8 | 353.5 | 315.4 | top, current | yes |
| 4 | Darkspear Pauldrons (272105) | 272.4 |  |  |  | 272.4 | 246.0 | 272.5 | 252.4 | 352.1 | 315.4 | 263.7 | top |  |
| 5 | Mantle of the Greatstag (278212) | 296.4 |  |  |  | 296.4 | 298.2 | 296.4 | 297.9 | 345.2 | 335.2 | 286.2 | top |  |
| 6 | Defiler's Leather Shoulders (20194) | 280.6 |  |  | 14.2 | 294.8 | 288.0 | 294.8 | 280.3 | 344.2 | 315.4 | 283.4 | top |  |
| 7 | Spaulders of the King's Hunt (278410) | 297.0 |  |  |  | 297.0 | 325.3 | 297.5 | 285.9 | 336.2 | 308.2 | 283.2 | top |  |
| 8 | Defiler's Mail Pauldrons (20203) | 275.3 |  |  | 14.2 | 289.5 | 292.0 | 289.6 | 281.4 | 318.3 | 295.0 | 278.0 | top |  |
| 9 | Stratholme Militia Shoulderguard (18742) | 252.7 |  |  |  | 252.7 | 236.6 | 252.8 | 234.2 | 310.9 | 283.0 | 240.9 | top |  |
| 10 | Defiler's Lizardhide Shoulders (20175) | 260.0 |  |  | 14.0 | 273.9 | 273.0 | 274.0 | 264.9 | 308.7 | 284.0 | 262.5 | top |  |
| 11 | Bone Golem Shoulders (18686) | 245.1 |  |  |  | 245.1 | 231.9 | 245.1 | 229.0 | 295.6 | 269.5 | 232.9 | top, guide |  |
| 12 | Twin Fang Mantle (278660) | 248.6 |  |  |  | 248.6 | 259.5 | 248.8 | 242.0 | 293.6 | 272.7 | 245.6 | top |  |
| 13 | Pauldrons of the Hollow God (278431) | 234.8 |  |  |  | 234.8 | 290.6 | 235.5 | 234.0 | 234.6 | 217.9 | 220.9 | top |  |
| 14 | Golem Fitted Pauldrons (22212) | 244.8 |  |  |  | 244.8 | 243.6 | 244.8 | 234.2 | 280.9 | 256.4 | 233.7 | top |  |
| 15 | Wyrmtongue Shoulders (13358) | 214.0 |  |  |  | 214.0 | 196.2 | 214.0 | 197.6 | 278.6 | 253.5 | 208.2 | top |  |
| 16 | Beaststalker's Mantle (16679) | 240.9 |  |  | 7.4 | 248.2 | 249.5 | 248.2 | 238.2 | 278.3 | 254.8 | 236.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Demondash Spaulders (18320) | 240.4 |  |  |  | 240.4 | 236.2 | 240.4 | 227.9 | 277.3 | 254.7 | 230.8 | top |  |
| 18 | Shadowcraft Spaulders (16708) | 204.8 |  |  | 7.4 | 212.2 | 200.7 | 212.3 | 196.6 | 273.8 | 250.0 | 206.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Spiritcaller Spaulders (280956) | 252.8 |  |  | 5.3 | 258.1 | 273.1 | 258.2 | 256.2 | 258.4 | 241.9 | 247.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 20 | Masterwork Pauldrons of the Monkey (10274, suffix 621) | 224.5 |  |  |  | 224.5 | 220.1 | 224.5 | 211.5 | 260.6 | 237.3 | 213.3 | top |  |
| 21 | Triumphant Shoulder Pads of the Monkey (15686, suffix 621) | 224.5 |  |  |  | 224.5 | 220.1 | 224.5 | 211.5 | 260.6 | 237.3 | 213.3 | top |  |
| 22 | Mercurial Pauldrons of the Monkey (10163, suffix 621) | 223.2 |  |  |  | 223.2 | 218.7 | 223.2 | 210.3 | 259.5 | 236.2 | 212.1 | top |  |
| 27 | Gravesilk Mantle (278942) | 236.6 |  |  |  | 236.6 | 252.0 | 236.8 | 234.7 | 236.6 | 218.3 | 222.8 | top |  |
| 28 | Spiritcaller Mantle (280962) | 237.4 |  |  | 6.5 | 243.9 | 250.5 | 244.2 | 240.0 | 246.0 | 222.1 | 228.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 29 | Spiritcaller Spaulders (273934) | 231.0 |  |  | 5.3 | 236.3 | 249.9 | 236.4 | 234.4 | 236.4 | 221.3 | 226.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 32 | Eternity Pauldrons (279255) | 228.7 |  |  |  | 228.7 | 245.6 | 228.8 | 224.1 | 225.9 | 207.8 | 214.9 | top |  |
| 33 | Final Bloom Spaulders (278481) | 227.6 |  |  |  | 227.6 | 243.2 | 227.8 | 223.6 | 224.1 | 206.9 | 213.9 | top |  |
| 34 | Pauldrons of The Five Thunders (227003) | 197.0 |  |  | 7.6 | 204.6 | 243.0 | 205.1 | 201.9 | 201.6 | 188.1 | 191.9 | top |  |
| 35 | Savage Gladiator Shoulders (277117) | 195.4 |  |  |  | 195.4 | 237.8 | 195.8 | 193.8 | 194.0 | 180.8 | 186.5 | unvalued: set not in the sim |  |
| 36 | Stormshroud Shoulders (15058) | 208.9 |  |  | 1.8 | 210.8 | 200.6 | 211.0 | 201.5 | 236.2 | 227.9 | 198.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 38 | Spiritcaller Mantle (276540) | 221.3 |  |  | 6.5 | 227.8 | 233.8 | 228.1 | 223.9 | 229.7 | 206.9 | 212.9 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 39 | Spaulders of The Five Thunders (227019) | 217.0 |  |  | 7.6 | 224.6 | 231.6 | 224.9 | 198.5 | 233.7 | 205.0 | 202.3 | set partner |  |
| 43 | Spiritcaller Epaulets (280944) | 213.7 |  |  | 2.8 | 216.5 | 228.9 | 216.6 | 213.0 | 215.1 | 198.5 | 202.8 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 55 | Spiritcaller Epaulets (273938) | 198.3 |  |  | 2.8 | 201.1 | 212.8 | 201.2 | 197.7 | 199.6 | 184.1 | 188.4 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 60 | Pauldrons of Elements (16669) | 185.0 |  |  | 9.1 | 194.1 | 206.9 | 194.2 | 191.2 | 194.8 | 182.1 | 185.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Mantle of The Five Thunders (227011) | 178.6 |  |  | 7.6 | 186.2 | 196.1 | 186.3 | 182.4 | 183.6 | 169.8 | 173.5 | set partner |  |
| 105 | Defias Enforcer's Shoulderpads (276741) | 130.8 |  |  |  | 130.8 | 137.1 | 130.9 | 130.4 | 134.1 | 120.8 | 124.6 | unvalued: set not in the sim |  |
| 107 | Dreadmist Mantle (16701) | 119.5 |  |  | 9.1 | 128.6 | 136.9 | 128.7 | 131.6 | 134.5 | 126.0 | 125.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Wildheart Spaulders (16718) | 113.7 |  |  | 13.3 | 127.0 | 132.8 | 127.1 | 127.5 | 129.6 | 121.5 | 121.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Magister's Mantle (16689) | 79.2 |  |  | 9.1 | 88.3 | 91.1 | 88.4 | 90.7 | 92.7 | 87.6 | 85.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Devout Mantle (16695) | 64.7 |  |  | 9.1 | 73.8 | 75.6 | 73.9 | 75.2 | 77.3 | 73.1 | 71.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Twilight Cultist Mantle (20406) | 19.2 |  |  |  | 19.2 | 19.9 | 19.2 | 17.7 | 17.3 | 15.6 | 16.6 | unvalued: set not in the sim |  |

## back (29 of 1460 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 225.7 |  |  |  | 225.7 | 198.6 | 225.8 | 207.5 | 296.9 | 287.6 | 219.5 | top, current | yes |
| 2 | Omenfur Pelt (278962) | 201.1 |  |  |  | 201.1 | 206.6 | 201.3 | 191.7 | 256.6 | 234.6 | 198.9 | top |  |
| 3 | Cloak of the Verdant Conclave (278446) | 206.0 |  |  |  | 206.0 | 210.9 | 206.2 | 194.0 | 236.1 | 225.6 | 190.7 | top |  |
| 4 | Shroud of Bygone Thrones (278514) | 156.5 |  |  |  | 156.5 | 151.2 | 156.5 | 152.4 | 193.5 | 179.8 | 156.7 | top |  |
| 5 | Phantom Commander Cloak (278259) | 132.3 |  |  |  | 132.3 | 108.1 | 132.3 | 116.7 | 193.2 | 175.6 | 130.1 | top |  |
| 6 | Shadow Prowler's Cloak (22269) | 144.3 |  |  |  | 144.3 | 132.7 | 144.3 | 134.5 | 191.6 | 174.5 | 142.4 | top |  |
| 7 | Redoubt Cloak (18495) | 157.9 |  |  |  | 157.9 | 165.0 | 157.9 | 168.4 | 175.8 | 180.7 | 152.4 | top, guide |  |
| 8 | Regent's Veil (278550) | 166.5 |  |  |  | 166.5 | 177.9 | 166.5 | 174.5 | 180.6 | 178.6 | 163.8 | top |  |
| 9 | Stoneskin Gargoyle Cape (13397) | 153.7 |  |  |  | 153.7 | 154.5 | 153.7 | 149.3 | 179.0 | 165.1 | 151.1 | top, guide |  |
| 10 | Cloak of the Unerring (278412) | 145.9 |  |  |  | 145.9 | 175.2 | 146.3 | 144.2 | 169.9 | 159.7 | 146.9 | top |  |
| 11 | Eskhandar's Pelt (18204) | 133.9 |  |  | 6.6 | 140.5 | 174.8 | 141.0 | 142.3 | 148.3 | 132.4 | 136.1 | top |  |
| 12 | Stalwart Cloak (272415) | 131.5 |  |  |  | 131.5 | 171.7 | 131.9 | 132.2 | 132.9 | 122.6 | 125.9 | top |  |
| 13 | Predator's Shroud (287044) | 139.7 |  |  |  | 139.7 | 138.9 | 139.7 | 135.7 | 169.3 | 154.9 | 137.9 | top |  |
| 14 | The Emperor's New Cape (11930) | 140.7 |  |  |  | 140.7 | 142.6 | 140.7 | 137.6 | 168.0 | 153.6 | 138.9 | top, guide |  |
| 15 | Astral Veil (278539) | 112.4 |  |  |  | 112.4 | 150.7 | 113.0 | 115.4 | 116.6 | 110.2 | 110.3 | top |  |
| 16 | Drape of the Black Thorn (278215) | 141.2 |  |  |  | 141.2 | 147.5 | 141.4 | 142.8 | 150.1 | 133.0 | 136.9 | top |  |
| 17 | Cape of the Fire Salamander (11812) | 125.4 |  |  |  | 125.4 | 129.4 | 125.4 | 131.4 | 148.5 | 147.4 | 137.1 | top |  |
| 18 | Master's Cloak of the Defender (10249, suffix 990424) | 113.7 |  |  |  | 113.7 | 119.2 | 113.7 | 119.7 | 124.2 | 125.7 | 109.9 | top |  |
| 18 | Master's Cloak of the Monkey (10249, suffix 611) | 117.3 |  |  |  | 117.3 | 113.0 | 117.3 | 111.8 | 148.1 | 135.2 | 115.6 | top |  |
| 19 | Masterwork Cape of the Monkey (10267, suffix 611) | 117.3 |  |  |  | 117.3 | 113.0 | 117.3 | 111.8 | 148.1 | 135.2 | 115.6 | top |  |
| 20 | Supreme Cape of the Monkey (15437, suffix 611) | 117.3 |  |  |  | 117.3 | 113.0 | 117.3 | 111.8 | 148.1 | 135.2 | 115.6 | top |  |
| 21 | Blisterbane Wrap (12552) | 105.1 |  |  |  | 105.1 | 90.6 | 105.1 | 94.8 | 147.4 | 134.0 | 103.4 | top |  |
| 22 | Bloodmoon Cloak (12967) | 133.0 |  |  |  | 133.0 | 143.1 | 133.0 | 138.9 | 143.7 | 140.3 | 129.5 | top |  |
| 23 | Adventurer's Cape of the Defender (10258, suffix 990424) | 113.7 |  |  |  | 113.7 | 119.2 | 113.7 | 119.7 | 124.2 | 125.7 | 109.9 | top |  |
| 37 | Cloak of the Tidemistress (276737) | 109.2 |  |  |  | 109.2 | 133.6 | 109.4 | 109.9 | 111.1 | 102.2 | 104.9 | top |  |
| 40 | Decayer's Drape (278270) | 90.5 |  |  |  | 90.5 | 132.7 | 91.0 | 88.9 | 95.7 | 93.5 | 94.9 | top |  |
| 42 | Fel Cape (279269) | 124.6 |  |  |  | 124.6 | 129.9 | 124.7 | 125.6 | 132.4 | 116.4 | 120.2 | top |  |
| 43 | Chromatic Cloak (18509) | 114.7 |  |  |  | 114.7 | 120.7 | 114.8 | 123.9 | 130.8 | 117.7 | 126.1 | top |  |
| 74 | Horseman's Unyielding Shroud (284100) | 95.8 |  |  |  | 95.8 | 104.2 | 95.8 | 97.7 | 99.7 | 92.1 | 93.9 | unvalued: set not in the sim |  |

## chest (39 of 2522 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cuirass of the Broken Oath (278275) | 433.4 |  |  |  | 433.4 | 417.9 | 433.6 | 411.8 | 509.1 | 459.5 | 412.8 | top |  |
| 2 | Wildfang Chainmail (278544) | 394.2 |  |  |  | 394.2 | 414.2 | 394.7 | 376.5 | 457.9 | 419.0 | 375.7 | top |  |
| 3 | Onyxia Scale Breastplate (15141) | 403.6 |  |  |  | 403.6 | 399.0 | 403.8 | 390.7 | 448.5 | 409.8 | 392.0 | top, current | yes |
| 4 | Tunic of the Restless (278449) | 350.1 |  |  |  | 350.1 | 362.6 | 350.5 | 330.9 | 437.2 | 399.3 | 341.4 | top |  |
| 5 | Breastplate of Bloodthirst (12757) | 348.7 |  |  |  | 348.7 | 360.1 | 349.1 | 330.7 | 433.5 | 400.0 | 344.0 | top |  |
| 6 | Ritualforged Breastplate (280210) | 382.9 |  |  |  | 382.9 | 377.4 | 383.0 | 364.7 | 431.3 | 399.9 | 368.8 | top |  |
| 7 | Beaststalker's Tunic (16674) | 333.3 |  |  | 7.4 | 340.7 | 330.4 | 340.7 | 322.5 | 397.0 | 364.7 | 326.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Dawn Armor (252483) | 286.2 |  |  |  | 286.2 | 271.0 | 286.7 | 257.2 | 388.8 | 348.8 | 275.8 | top |  |
| 9 | Ogre Forged Hauberk (18530) | 328.4 |  |  |  | 328.4 | 312.0 | 328.6 | 309.1 | 383.5 | 346.3 | 311.8 | top, guide |  |
| 10 | Vest of the Lightless Sky (278509) | 324.6 |  |  |  | 324.6 | 314.8 | 324.7 | 312.6 | 382.8 | 349.6 | 318.8 | top |  |
| 11 | Savage Gladiator Chain (11726) | 338.6 |  |  |  | 338.6 | 329.5 | 338.8 | 323.0 | 379.1 | 341.6 | 322.4 | top, guide: set not in the sim |  |
| 12 | Furbolg Rib Protector (280084) | 315.8 |  |  |  | 315.8 | 351.4 | 316.4 | 298.7 | 367.4 | 335.8 | 300.8 | top, guide |  |
| 13 | Scarletfang Vest (278935) | 275.8 |  |  |  | 275.8 | 306.3 | 276.7 | 248.7 | 366.5 | 338.9 | 272.7 | top |  |
| 14 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 313.2 |  |  |  | 313.2 | 308.1 | 313.2 | 295.8 | 362.6 | 330.2 | 297.8 | top |  |
| 15 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 313.2 |  |  |  | 313.2 | 308.1 | 313.2 | 295.8 | 362.6 | 330.2 | 297.8 | top |  |
| 16 | Dreambound Husk (278429) | 328.1 |  |  |  | 328.1 | 340.0 | 328.1 | 343.1 | 354.4 | 362.5 | 320.4 | top |  |
| 17 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 311.5 |  |  |  | 311.5 | 306.4 | 311.5 | 294.2 | 361.1 | 328.9 | 296.3 | top |  |
| 18 | Royal Decorated Armor (11820) | 323.1 |  |  |  | 323.1 | 329.9 | 323.1 | 312.2 | 356.0 | 327.0 | 309.8 | top |  |
| 19 | Scales of the Devourer (282027) | 319.1 |  |  |  | 319.1 | 317.8 | 319.1 | 304.8 | 354.0 | 327.7 | 306.1 | top |  |
| 20 | Shadowcraft Tunic (16721) | 271.8 |  |  | 7.4 | 279.1 | 284.2 | 279.4 | 260.4 | 352.1 | 322.0 | 271.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Songbird Blouse (13378) | 299.7 |  |  |  | 299.7 | 300.7 | 299.7 | 302.6 | 345.4 | 338.5 | 291.8 | top |  |
| 24 | Spiritcaller Armor (280955) | 319.2 |  |  | 5.3 | 324.5 | 342.4 | 324.6 | 322.0 | 324.8 | 303.9 | 310.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 27 | Breastplate of the Drowned Moon (278931) | 317.7 |  |  |  | 317.7 | 331.9 | 318.0 | 314.1 | 318.4 | 292.2 | 298.2 | top |  |
| 28 | Bloodmail Hauberk (14611) | 303.5 |  |  | 8.7 | 312.2 | 310.9 | 312.4 | 301.1 | 331.1 | 323.3 | 294.4 | top |  |
| 36 | Spiritcaller Embrace (280961) | 298.2 |  |  | 6.5 | 304.7 | 314.7 | 305.0 | 298.1 | 304.7 | 276.2 | 284.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 37 | Blightbark Hauberk (278251) | 293.7 |  |  |  | 293.7 | 313.0 | 293.8 | 286.6 | 288.2 | 266.1 | 275.2 | top |  |
| 44 | Chain of The Five Thunders (227024) | 288.8 |  |  | 7.6 | 296.4 | 303.5 | 296.7 | 291.9 | 297.6 | 273.7 | 280.5 | set partner |  |
| 45 | Spiritcaller Breastplate (280950) | 282.1 |  |  | 2.8 | 284.9 | 301.4 | 285.1 | 280.0 | 282.6 | 260.6 | 266.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 47 | Defias Enforcer's Chest (287020) | 236.0 |  |  |  | 236.0 | 219.5 | 236.0 | 220.5 | 298.2 | 274.8 | 232.1 | unvalued: set not in the sim |  |
| 57 | Tunic of The Five Thunders (227016) | 264.3 |  |  | 7.6 | 271.9 | 279.6 | 272.1 | 265.6 | 271.5 | 245.7 | 252.6 | set partner |  |
| 60 | Vest of The Five Thunders (227004) | 251.3 |  |  | 7.6 | 258.8 | 274.9 | 259.1 | 252.3 | 258.4 | 242.9 | 246.4 | set partner |  |
| 71 | Vest of Elements (16666) | 236.0 |  |  | 9.1 | 245.1 | 257.4 | 245.3 | 239.9 | 242.2 | 226.5 | 230.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Stormshroud Armor (15056) | 178.8 |  |  | 1.8 | 180.7 | 157.6 | 181.0 | 167.0 | 203.8 | 192.8 | 164.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 120 | Dragonscale Breastplate (8367) | 180.4 |  |  |  | 180.4 | 195.1 | 180.4 | 184.3 | 185.0 | 171.6 | 183.8 | unvalued: unmodelled use |  |
| 127 | Dreadmist Robe (16700) | 161.0 |  |  | 9.1 | 170.1 | 185.6 | 170.2 | 172.9 | 180.4 | 169.5 | 169.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Wildheart Vest (16706) | 149.4 |  |  | 13.3 | 162.8 | 171.7 | 162.9 | 162.5 | 165.6 | 154.3 | 155.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Devout Robe (16690) | 127.6 |  |  | 9.1 | 136.6 | 144.2 | 136.8 | 139.3 | 143.2 | 134.2 | 132.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Magister's Robes (16688) | 112.6 |  |  | 9.1 | 121.6 | 126.1 | 121.8 | 124.3 | 127.5 | 120.2 | 117.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 236 | Twilight Cultist Robe (20407) | 25.5 |  |  |  | 25.5 | 26.4 | 25.5 | 23.5 | 22.9 | 20.7 | 22.0 | unvalued: set not in the sim |  |

## wrist (35 of 1490 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 242.6 |  |  |  | 242.6 | 230.3 | 242.6 | 229.4 | 297.3 | 271.5 | 233.4 | top, current | yes |
| 2 | Sky-Shorn Bracers (278473) | 210.7 |  |  |  | 210.7 | 204.7 | 210.8 | 201.2 | 251.7 | 230.0 | 202.7 | top |  |
| 3 | Astral Bindings (278300) | 220.1 |  |  |  | 220.1 | 228.1 | 220.3 | 208.6 | 246.8 | 231.8 | 202.7 | top |  |
| 4 | Bands of the Abyss (278435) | 186.2 |  |  |  | 186.2 | 177.3 | 186.2 | 176.3 | 233.9 | 213.5 | 182.4 | top |  |
| 5 | Forest Stalker's Bracers (19587) | 178.5 |  |  |  | 178.5 | 162.9 | 178.5 | 166.1 | 233.3 | 214.9 | 177.2 | top |  |
| 6 | Beaststalker's Bindings (16681) | 168.0 |  |  | 7.4 | 175.3 | 165.4 | 175.3 | 163.4 | 215.9 | 197.1 | 168.8 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Bracers of Natural Order (278458) | 188.9 |  |  |  | 188.9 | 188.2 | 188.9 | 183.6 | 213.2 | 198.6 | 184.1 | top |  |
| 8 | Pyremail Wristguards of Fire Protection (11765, suffix 990603) | 153.0 |  |  |  | 153.0 | 171.6 | 153.0 | 173.6 | 176.5 | 168.4 | 184.2 | top |  |
| 8 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 172.6 |  |  |  | 172.6 | 173.3 | 172.6 | 172.1 | 208.4 | 192.4 | 179.0 | top |  |
| 9 | Forest Stalker's Bracers (19589) | 157.4 |  |  |  | 157.4 | 143.3 | 157.4 | 146.2 | 206.4 | 189.9 | 156.1 | top |  |
| 10 | Snowdrift Bindings (278321) | 185.1 |  |  |  | 185.1 | 195.0 | 185.3 | 185.2 | 189.9 | 172.6 | 176.0 | top |  |
| 11 | Rubicund Armguards (11679) | 165.5 |  |  |  | 165.5 | 167.0 | 165.5 | 159.9 | 189.3 | 172.9 | 159.2 | top, guide |  |
| 12 | Magistrate's Cuffs (18726) | 167.2 |  |  |  | 167.2 | 174.6 | 167.2 | 176.9 | 184.1 | 188.3 | 160.4 | top |  |
| 13 | Shadowcraft Bracers (16710) | 137.1 |  |  | 7.4 | 144.5 | 133.0 | 144.5 | 134.3 | 187.3 | 171.1 | 141.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Cinderhide Armsplints of Fire Protection (11764, suffix 990603) | 127.5 |  |  |  | 127.5 | 145.2 | 127.5 | 150.1 | 153.6 | 147.7 | 162.1 | top |  |
| 14 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 147.1 |  |  |  | 147.1 | 147.0 | 147.1 | 148.5 | 185.5 | 171.7 | 157.0 | top |  |
| 15 | Marksman Bands (18296) | 152.1 |  |  |  | 152.1 | 145.5 | 152.1 | 142.2 | 184.3 | 167.7 | 145.6 | top |  |
| 16 | Malefic Bracers (18700) | 158.0 |  |  |  | 158.0 | 161.6 | 158.0 | 157.9 | 182.6 | 172.6 | 153.8 | top |  |
| 17 | Masterwork Bracers of the Monkey (10265, suffix 611) | 152.4 |  |  |  | 152.4 | 149.3 | 152.4 | 144.2 | 179.7 | 163.7 | 145.9 | top |  |
| 18 | Triumphant Bracers of the Monkey (15679, suffix 611) | 151.7 |  |  |  | 151.7 | 148.6 | 151.7 | 143.6 | 179.1 | 163.1 | 145.4 | top |  |
| 19 | Vambraces of Echoing Stone (279494) | 175.6 |  |  |  | 175.6 | 178.1 | 175.9 | 173.0 | 178.5 | 160.2 | 164.3 | top |  |
| 20 | Time-Forgotten Bindings (287041) | 135.8 |  |  |  | 135.8 | 175.7 | 136.2 | 135.3 | 135.9 | 125.2 | 128.9 | top |  |
| 21 | Yeti Hide Bracers (19113) | 148.1 |  |  |  | 148.1 | 148.7 | 148.1 | 144.1 | 173.9 | 160.5 | 146.2 | top |  |
| 24 | Tranquil Wristguards (279256) | 159.2 |  |  |  | 159.2 | 168.8 | 159.3 | 159.5 | 161.5 | 151.9 | 154.6 | top, guide |  |
| 26 | Slashclaw Bracers (13211) | 139.2 |  |  |  | 139.2 | 167.3 | 139.6 | 132.6 | 156.8 | 143.8 | 132.3 | top, guide |  |
| 34 | Demon Howl Wristguards (18394) | 148.5 |  |  |  | 148.5 | 161.1 | 148.5 | 148.0 | 149.7 | 137.2 | 141.4 | top |  |
| 37 | Blackmist Armguards (12966) | 114.9 |  |  |  | 114.9 | 153.5 | 115.3 | 116.8 | 117.9 | 110.1 | 112.5 | top |  |
| 42 | Bands of The Five Thunders (227017) | 134.1 |  |  | 7.6 | 141.6 | 148.5 | 141.7 | 140.9 | 142.0 | 133.9 | 136.2 | set partner |  |
| 56 | Bindings of The Five Thunders (227001) | 122.1 |  |  | 7.6 | 129.6 | 138.6 | 129.8 | 127.1 | 130.7 | 123.5 | 125.1 | set partner |  |
| 67 | Bracers of The Five Thunders (227009) | 113.2 |  |  | 7.6 | 120.7 | 127.0 | 120.8 | 118.7 | 119.8 | 111.3 | 113.3 | set partner |  |
| 70 | Bindings of Elements (16671) | 102.6 |  |  | 9.1 | 111.7 | 126.1 | 111.8 | 110.1 | 110.9 | 103.3 | 105.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Dreadmist Bracers (16703) | 79.3 |  |  | 9.1 | 88.3 | 94.3 | 88.4 | 90.6 | 93.0 | 87.2 | 86.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Devout Bracers (16697) | 60.7 |  |  | 9.1 | 69.8 | 74.0 | 69.8 | 70.8 | 72.7 | 68.4 | 68.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Magister's Bindings (16683) | 59.1 |  |  | 9.1 | 68.2 | 73.5 | 68.3 | 69.1 | 72.9 | 69.7 | 68.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Wildheart Bracers (16714) | 44.3 |  |  | 13.3 | 57.6 | 57.1 | 57.7 | 58.0 | 58.6 | 56.9 | 55.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (45 of 1761 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mourning Handguards (279257) | 300.5 |  |  |  | 300.5 | 290.6 | 300.6 | 285.6 | 361.0 | 329.6 | 289.0 | top, current | yes |
| 2 | Raider Gloves (272099) | 268.9 |  |  |  | 268.9 | 249.2 | 268.9 | 251.7 | 347.8 | 319.3 | 265.9 | top |  |
| 3 | Longwatch Handguards (278205) | 255.5 |  |  |  | 255.5 | 221.8 | 255.7 | 232.0 | 329.7 | 294.8 | 241.9 | top |  |
| 4 | Gauntlets of Deftness (22410) | 256.2 |  |  |  | 256.2 | 243.2 | 256.3 | 238.6 | 308.2 | 280.6 | 243.3 | top, guide |  |
| 5 | Gloves of Stolen Divinity (280209) | 239.1 |  |  |  | 239.1 | 218.0 | 239.2 | 224.0 | 303.0 | 273.5 | 234.0 | top |  |
| 6 | Quickdraw Gloves (18377) | 247.4 |  |  |  | 247.4 | 235.1 | 247.5 | 247.7 | 296.9 | 301.3 | 238.4 | top |  |
| 7 | Raider Gloves (272100) | 226.6 |  |  |  | 226.6 | 209.3 | 226.6 | 211.7 | 293.4 | 269.5 | 224.0 | top |  |
| 8 | Desertstalkers's Gauntlets (20713) | 246.2 |  |  |  | 246.2 | 239.9 | 246.3 | 234.2 | 291.6 | 266.1 | 236.0 | top |  |
| 9 | Vaelorian's Clutches (278264) | 232.0 |  |  |  | 232.0 | 228.5 | 232.0 | 228.8 | 290.8 | 267.7 | 239.6 | top |  |
| 10 | Godhunter Grips (278390) | 231.5 |  |  |  | 231.5 | 227.4 | 231.6 | 224.8 | 276.6 | 256.9 | 229.8 | top |  |
| 11 | Thunderwake Handguards (278510) | 228.6 |  |  |  | 228.6 | 271.1 | 229.2 | 228.3 | 229.5 | 213.5 | 217.1 | top |  |
| 12 | Voone's Vice Grips (13963) | 221.3 |  |  |  | 221.3 | 267.9 | 221.9 | 214.4 | 245.6 | 225.4 | 211.5 | top, guide |  |
| 13 | Starbreaker Gauntlets (278496) | 259.1 |  |  |  | 259.1 | 267.4 | 259.3 | 255.3 | 261.0 | 240.3 | 248.7 | top |  |
| 14 | Albinofur Grips (280026) | 233.9 |  | -2.4 |  | 231.6 | 232.4 | 231.6 | 221.5 | 264.7 | 241.1 | 221.3 | top |  |
| 15 | Gloves of Bitter Service (278464) | 228.7 |  |  |  | 228.7 | 263.9 | 229.1 | 240.9 | 248.9 | 258.2 | 222.5 | top |  |
| 16 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 219.7 |  |  |  | 219.7 | 214.3 | 219.7 | 207.5 | 260.6 | 237.4 | 210.5 | top |  |
| 16 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 220.0 |  |  |  | 220.0 | 216.4 | 220.0 | 208.6 | 258.5 | 235.5 | 210.8 | top |  |
| 17 | Scalegut Clenchers (275616) | 229.1 |  |  |  | 229.1 | 231.4 | 229.1 | 220.1 | 260.2 | 237.3 | 219.7 | top, guide |  |
| 18 | Spiritcaller Gloves (280958) | 211.5 |  |  | 6.5 | 218.0 | 259.5 | 218.6 | 216.4 | 217.9 | 202.7 | 206.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 19 | Plaguebat Fur Gloves (18744) | 210.9 |  |  |  | 210.9 | 204.8 | 210.9 | 207.5 | 257.4 | 246.1 | 204.3 | top |  |
| 20 | Beaststalker's Gloves (16676) | 205.1 |  |  | 7.4 | 212.4 | 205.1 | 212.5 | 200.5 | 250.6 | 229.4 | 202.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Masterwork Gauntlets of the Monkey (10268, suffix 621) | 210.3 |  |  |  | 210.3 | 205.4 | 210.3 | 198.4 | 247.9 | 225.7 | 201.0 | top |  |
| 22 | Triumphant Gauntlets of the Monkey (15682, suffix 621) | 210.3 |  |  |  | 210.3 | 205.4 | 210.3 | 198.4 | 247.9 | 225.7 | 201.0 | top |  |
| 23 | Mercurial Gauntlets of the Monkey (10161, suffix 621) | 208.3 |  |  |  | 208.3 | 203.3 | 208.3 | 196.6 | 246.1 | 224.1 | 199.2 | top |  |
| 24 | Molten Fists (11814) | 209.0 |  |  |  | 209.0 | 210.5 | 209.1 | 208.5 | 245.2 | 226.5 | 212.5 | top |  |
| 25 | Raider Handguards (272101) | 232.6 |  |  |  | 232.6 | 244.3 | 232.8 | 229.1 | 230.2 | 212.8 | 216.6 | top |  |
| 28 | Spiritcaller Gloves (276539) | 191.5 |  |  | 6.5 | 198.0 | 235.1 | 198.5 | 196.3 | 197.6 | 183.8 | 187.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 29 | Savage Gladiator Grips (11730) | 205.3 |  |  |  | 205.3 | 205.6 | 205.3 | 198.7 | 231.8 | 213.2 | 197.0 | unvalued: set not in the sim |  |
| 30 | Skyfury Gauntlets (20133) | 197.5 |  |  |  | 197.5 | 231.6 | 198.1 | 193.5 | 197.3 | 177.4 | 184.3 | top |  |
| 31 | Spiritcaller Grips (280952) | 212.2 |  |  | 5.3 | 217.5 | 228.3 | 217.6 | 216.4 | 218.3 | 205.6 | 209.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 33 | Soulwake Gauntlets (278438) | 215.0 |  |  |  | 215.0 | 223.8 | 215.2 | 210.1 | 216.4 | 193.8 | 201.3 | top |  |
| 34 | Gauntlets of The Five Thunders (227006) | 176.3 |  |  | 7.6 | 183.9 | 222.5 | 184.4 | 182.9 | 183.9 | 171.5 | 174.0 | top |  |
| 39 | Shadowcraft Gloves (16712) | 168.4 |  |  | 7.4 | 175.8 | 167.4 | 175.8 | 165.8 | 216.3 | 199.9 | 173.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Spiritcaller Gauntlets (280949) | 201.9 |  |  | 2.8 | 204.8 | 216.1 | 204.9 | 204.2 | 206.6 | 191.1 | 193.4 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 45 | Spiritcaller Grips (273933) | 197.1 |  |  | 5.3 | 202.4 | 212.6 | 202.5 | 201.3 | 203.2 | 191.1 | 194.8 | unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 62 | Spiritcaller Gauntlets (273937) | 182.5 |  |  | 2.8 | 185.4 | 195.3 | 185.5 | 184.5 | 186.6 | 172.6 | 174.8 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 72 | Fists of The Five Thunders (227022) | 175.5 |  |  | 7.6 | 183.0 | 185.0 | 183.2 | 180.1 | 185.3 | 168.3 | 172.9 | set partner |  |
| 80 | Bloodmail Gauntlets (14615) | 169.2 |  |  | 8.7 | 177.9 | 180.1 | 178.1 | 175.1 | 180.4 | 163.5 | 168.1 | set partner |  |
| 98 | Grasp of The Five Thunders (227014) | 146.7 |  |  | 7.6 | 154.2 | 162.3 | 154.3 | 151.0 | 152.5 | 141.5 | 144.3 | set partner |  |
| 100 | Gauntlets of Elements (16672) | 121.1 |  |  | 9.1 | 130.2 | 161.1 | 130.7 | 126.8 | 126.6 | 118.1 | 120.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Dreadmist Wraps (16705) | 109.2 |  |  | 9.1 | 118.3 | 156.4 | 118.7 | 121.0 | 123.5 | 115.6 | 116.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Stormshroud Gloves (21278) | 72.8 |  |  | 1.8 | 74.7 | 100.0 | 75.2 | 71.9 | 74.9 | 64.2 | 67.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 145 | Magister's Gloves (16684) | 78.7 |  |  | 9.1 | 87.8 | 92.4 | 87.9 | 89.1 | 91.7 | 86.3 | 85.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Devout Gloves (16692) | 74.8 |  |  | 9.1 | 83.9 | 88.8 | 83.9 | 84.5 | 87.0 | 81.7 | 81.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Wildheart Gloves (16717) | 47.2 |  |  | 13.3 | 60.6 | 61.1 | 60.6 | 57.9 | 58.7 | 55.6 | 55.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (45 of 1610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 371.1 |  |  |  | 371.1 | 366.8 | 371.0 | 378.3 | 443.1 | 440.2 | 360.9 | top, current | yes |
| 2 | Belt of Endless Marches (278256) | 296.4 |  |  |  | 296.4 | 279.1 | 296.4 | 277.1 | 369.6 | 336.9 | 286.1 | top |  |
| 3 | Blackmaw Chain Belt (280067) | 298.2 |  |  |  | 298.2 | 275.4 | 298.3 | 276.8 | 365.7 | 350.2 | 285.0 | top, guide |  |
| 4 | Warbelt of the Wildlord (279497) | 287.2 |  |  |  | 287.2 | 286.2 | 287.2 | 278.4 | 322.1 | 301.3 | 280.9 | top |  |
| 5 | Winterhide Cinch (278616) | 235.1 |  |  |  | 235.1 | 227.6 | 235.3 | 208.4 | 287.7 | 255.1 | 222.7 | top |  |
| 6 | Veilpiercer Girdle (280070) | 223.0 |  |  |  | 223.0 | 219.5 | 222.9 | 228.4 | 264.8 | 267.2 | 214.0 | top |  |
| 7 | Scalegut Belt (275617) | 226.3 |  |  |  | 226.3 | 223.7 | 226.3 | 215.5 | 265.9 | 242.3 | 217.9 | top, guide |  |
| 8 | Moonsplitter Cord (278308) | 194.5 |  |  |  | 194.5 | 169.2 | 194.7 | 172.4 | 265.4 | 240.2 | 193.1 | top |  |
| 9 | Sash of the Grand Hunt (22207) | 221.9 |  |  |  | 221.9 | 216.0 | 222.0 | 210.7 | 264.3 | 241.1 | 213.1 | top |  |
| 10 | Vosh'gajin's Strand (13962) | 220.0 |  |  |  | 220.0 | 203.0 | 220.3 | 217.6 | 255.9 | 262.5 | 206.4 | top |  |
| 11 | Waistband of Ala'ro (278320) | 220.0 |  |  |  | 220.0 | 262.2 | 220.6 | 220.4 | 221.8 | 206.5 | 209.7 | top |  |
| 12 | Dinosaur Hide Belt (287040) | 222.7 |  |  |  | 222.7 | 223.1 | 222.7 | 213.5 | 256.9 | 234.3 | 214.0 | top |  |
| 13 | Belt of the Trickster (22325) | 192.0 |  |  |  | 192.0 | 174.2 | 192.0 | 176.9 | 254.5 | 231.6 | 187.7 | top |  |
| 14 | Bloodmail Belt (14614) | 205.8 |  |  | 8.7 | 214.6 | 209.3 | 214.6 | 205.6 | 248.6 | 230.6 | 208.2 | top |  |
| 15 | Warpwood Binding (18393) | 208.0 |  |  |  | 208.0 | 195.6 | 208.2 | 196.0 | 246.3 | 219.5 | 196.9 | top, guide |  |
| 16 | Foresight Girdle of the Monkey (13387, suffix 622) | 207.9 |  |  |  | 207.9 | 204.7 | 207.9 | 197.1 | 243.3 | 221.7 | 199.0 | top |  |
| 16 | Foresight Girdle of the Monkey (13387, suffix 621) | 207.6 |  |  |  | 207.6 | 202.6 | 207.6 | 196.0 | 245.5 | 223.6 | 198.7 | top |  |
| 17 | Marksman's Girdle (22232) | 188.0 |  |  |  | 188.0 | 196.6 | 188.4 | 170.1 | 241.2 | 219.8 | 179.0 | top |  |
| 18 | Masterwork Girdle of the Monkey (10269, suffix 622) | 203.0 |  |  |  | 203.0 | 199.6 | 203.0 | 192.5 | 238.9 | 217.7 | 194.7 | top |  |
| 18 | Masterwork Girdle of the Monkey (10269, suffix 621) | 202.7 |  |  |  | 202.7 | 197.5 | 202.7 | 191.4 | 241.0 | 219.6 | 194.4 | top |  |
| 19 | Mercurial Girdle of the Monkey (10154, suffix 622) | 202.0 |  |  |  | 202.0 | 198.5 | 202.0 | 191.6 | 238.0 | 216.9 | 193.8 | top |  |
| 19 | Mercurial Girdle of the Monkey (10154, suffix 621) | 201.7 |  |  |  | 201.7 | 196.5 | 201.7 | 190.5 | 240.1 | 218.8 | 193.5 | top |  |
| 20 | Frostbite Girdle (14502) | 192.0 |  |  |  | 192.0 | 185.8 | 192.0 | 182.8 | 237.1 | 216.9 | 188.3 | top |  |
| 21 | Frostwolf Mail Belt (19088) | 200.9 |  |  |  | 200.9 | 196.6 | 200.9 | 191.9 | 235.2 | 214.9 | 192.1 | top, guide |  |
| 24 | Belt of Faded Steps (278416) | 221.3 |  |  |  | 221.3 | 228.3 | 221.5 | 220.5 | 227.5 | 207.0 | 211.8 | top |  |
| 26 | Starcaller Cord (279489) | 209.8 |  |  |  | 209.8 | 224.3 | 210.1 | 208.6 | 213.6 | 200.3 | 202.4 | top |  |
| 27 | Wildkeeper's Cord (278204) | 166.9 |  |  |  | 166.9 | 223.7 | 167.6 | 171.1 | 173.3 | 160.9 | 162.0 | top |  |
| 28 | Nagmara's Whipping Belt (11866) | 192.9 |  |  |  | 192.9 | 198.5 | 192.8 | 204.8 | 213.2 | 222.3 | 186.0 | top |  |
| 29 | Girdle of The Five Thunders (227018) | 171.3 |  |  | 7.6 | 178.8 | 216.4 | 179.3 | 178.5 | 178.9 | 168.7 | 171.5 | top |  |
| 34 | Shadowcraft Belt (16713) | 164.5 |  |  | 7.4 | 171.8 | 163.2 | 171.8 | 162.1 | 212.7 | 196.7 | 169.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Girdle of Soothing Winds (278295) | 205.8 |  |  |  | 205.8 | 210.7 | 206.0 | 205.0 | 211.9 | 190.4 | 193.3 | top |  |
| 40 | Flamescarred Girdle (13526) | 179.9 |  |  |  | 179.9 | 194.2 | 179.9 | 201.5 | 208.2 | 209.5 | 199.0 | top |  |
| 48 | Broodwatcher's Belt (275620) | 183.1 |  |  |  | 183.1 | 198.6 | 183.1 | 182.3 | 184.4 | 169.4 | 174.6 | top |  |
| 50 | Beaststalker's Belt (16680) | 162.1 |  |  | 7.4 | 169.5 | 163.4 | 169.5 | 160.2 | 195.9 | 181.3 | 162.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Cord of The Five Thunders (227008) | 168.9 |  |  | 7.6 | 176.5 | 178.4 | 176.7 | 173.8 | 179.3 | 161.1 | 164.8 | set partner |  |
| 67 | Sash of The Five Thunders (227010) | 164.5 |  |  | 7.6 | 172.1 | 178.4 | 172.2 | 169.6 | 173.7 | 158.2 | 161.5 | set partner |  |
| 70 | Defiler's Mail Girdle (20195) | 158.4 |  |  | 14.2 | 172.6 | 174.7 | 172.8 | 170.6 | 176.4 | 158.1 | 161.2 | set partner |  |
| 72 | Defiler's Chain Girdle (20150) | 159.0 |  |  | 14.2 | 173.2 | 175.8 | 173.3 | 169.4 | 174.2 | 155.8 | 161.8 | set partner |  |
| 96 | Defiler's Lizardhide Girdle (20171) | 126.1 |  |  | 14.0 | 140.1 | 139.7 | 140.2 | 138.7 | 144.4 | 128.8 | 130.9 | set partner |  |
| 99 | Defiler's Leather Girdle (20190) | 126.7 |  |  | 14.2 | 140.9 | 140.9 | 141.0 | 137.7 | 142.4 | 126.8 | 131.6 | set partner |  |
| 105 | Cord of Elements (16673) | 123.5 |  |  | 9.1 | 132.6 | 139.0 | 132.7 | 130.3 | 133.4 | 126.9 | 127.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Wildheart Belt (16716) | 97.9 |  |  | 13.3 | 111.2 | 116.8 | 111.3 | 112.4 | 114.8 | 107.7 | 107.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 132 | Dreadmist Belt (16702) | 91.7 |  |  | 9.1 | 100.8 | 107.5 | 100.9 | 102.5 | 106.1 | 100.5 | 99.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Magister's Belt (16685) | 73.8 |  |  | 9.1 | 82.9 | 86.5 | 83.0 | 85.2 | 88.2 | 84.1 | 81.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Devout Belt (16696) | 57.9 |  |  | 9.1 | 67.0 | 68.6 | 67.1 | 68.8 | 70.9 | 67.2 | 65.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (41 of 2003 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 415.2 |  |  |  | 415.2 | 413.9 | 415.7 | 386.1 | 511.8 | 461.5 | 396.9 | top, current | yes |
| 2 | Greatbear Legguards (278958) | 417.8 |  |  |  | 417.8 | 414.3 | 418.0 | 399.9 | 494.4 | 471.7 | 397.4 | top |  |
| 3 | Prestor's Stride (278553) | 395.6 |  |  |  | 395.6 | 389.3 | 395.6 | 387.6 | 477.8 | 439.8 | 399.0 | top |  |
| 4 | Outrider's Leather Pants (22740) | 386.1 |  |  |  | 386.1 | 369.3 | 386.2 | 366.4 | 471.5 | 424.8 | 373.7 | top |  |
| 5 | Legguards of the Chromatic Defier (12903) | 377.5 |  |  |  | 377.5 | 357.3 | 377.5 | 356.4 | 465.7 | 427.3 | 370.5 | top, guide |  |
| 6 | Nightsaber Leggings (279488) | 359.2 |  |  |  | 359.2 | 378.6 | 359.6 | 343.8 | 440.8 | 403.1 | 351.6 | top |  |
| 7 | Leggings of Forgotten Duty (278248) | 399.2 |  |  |  | 399.2 | 418.0 | 399.3 | 408.0 | 440.6 | 436.6 | 378.5 | top |  |
| 8 | Warstrife Leggings (11821) | 352.4 |  |  |  | 352.4 | 343.0 | 352.5 | 350.0 | 411.4 | 414.5 | 339.9 | top |  |
| 9 | Leggings of Borrowed Flesh (278436) | 316.9 |  |  |  | 316.9 | 279.4 | 317.1 | 288.5 | 400.4 | 359.5 | 298.6 | top |  |
| 10 | Dusksong Dungarees (278294) | 318.5 |  |  |  | 318.5 | 298.7 | 318.7 | 300.2 | 397.6 | 357.3 | 308.8 | top |  |
| 11 | Kaldorei Resistance Leggings (278511) | 345.7 |  |  |  | 345.7 | 349.7 | 345.8 | 336.7 | 381.4 | 354.2 | 334.6 | top |  |
| 12 | Spiritcaller Leggings (280954) | 337.7 |  |  | 5.3 | 342.9 | 342.7 | 343.1 | 331.8 | 379.3 | 352.6 | 331.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 13 | Tristam Legguards (12964) | 341.1 |  |  |  | 341.1 | 334.9 | 341.2 | 325.6 | 370.0 | 364.1 | 320.3 | top, guide |  |
| 14 | Leggings of Destruction (18524) | 323.6 |  |  |  | 323.6 | 318.7 | 323.8 | 311.2 | 366.6 | 329.8 | 307.1 | top, guide |  |
| 15 | Leggings of Freedom and Sorrow (270115) | 294.9 |  |  |  | 294.9 | 286.6 | 294.9 | 294.3 | 358.0 | 349.2 | 284.7 | top |  |
| 16 | Beaststalker's Pants (16678) | 282.5 |  |  | 7.4 | 289.8 | 267.2 | 289.8 | 266.9 | 357.6 | 327.6 | 277.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Overgrowth Leggings (279516) | 307.9 |  |  |  | 307.9 | 354.7 | 308.5 | 307.0 | 308.9 | 287.1 | 291.8 | top |  |
| 18 | Spiritcaller Leggings (273932) | 315.0 |  |  | 5.3 | 320.3 | 320.5 | 320.4 | 310.0 | 353.9 | 329.0 | 309.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 19 | Savage Gladiator Leggings (11728) | 303.0 |  |  |  | 303.0 | 297.9 | 303.0 | 288.1 | 352.1 | 323.7 | 292.5 | top, unvalued: set not in the sim |  |
| 20 | Plaguehound Leggings (18736) | 265.4 |  |  |  | 265.4 | 269.0 | 265.8 | 244.7 | 349.1 | 318.5 | 258.7 | top |  |
| 21 | Masterwork Legplates of the Monkey (10273, suffix 638) | 297.3 |  |  |  | 297.3 | 291.7 | 297.3 | 281.1 | 348.3 | 317.3 | 284.0 | top |  |
| 22 | Outrider's Lizardhide Pants (22741) | 306.4 |  |  |  | 306.4 | 309.4 | 306.5 | 301.0 | 339.9 | 317.8 | 299.6 | top |  |
| 26 | Shadowcraft Pants (16709) | 251.8 |  |  | 7.4 | 259.1 | 241.9 | 259.1 | 241.0 | 330.2 | 301.4 | 252.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Leggings of Ancient Council (278443) | 316.7 |  |  |  | 316.7 | 326.1 | 317.0 | 312.5 | 321.3 | 289.1 | 297.3 | top |  |
| 29 | Cured Staghide Leggings (276339) | 263.8 |  |  |  | 263.8 | 254.0 | 263.8 | 265.0 | 321.7 | 318.7 | 253.5 | top |  |
| 30 | Bloodmail Legguards (14612) | 277.9 |  |  | 8.7 | 286.6 | 285.3 | 286.7 | 276.7 | 320.2 | 296.9 | 275.9 | set partner |  |
| 35 | Outrider's Mail Leggings (22676) | 292.4 |  |  |  | 292.4 | 303.4 | 292.7 | 290.3 | 297.5 | 271.1 | 277.1 | top |  |
| 38 | Spiritcaller Kilt (280960) | 278.6 |  |  | 6.5 | 285.1 | 300.2 | 285.4 | 282.2 | 284.3 | 264.0 | 269.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 43 | Spiritcaller Pants (280947) | 282.1 |  |  | 2.8 | 284.9 | 295.3 | 285.1 | 280.4 | 287.9 | 260.1 | 266.8 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 50 | Spiritcaller Kilt (276538) | 261.8 |  |  | 6.5 | 268.3 | 282.6 | 268.5 | 265.7 | 267.8 | 248.8 | 253.5 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 54 | Spiritcaller Pants (273936) | 266.1 |  |  | 2.8 | 268.9 | 278.5 | 269.2 | 264.9 | 272.3 | 245.6 | 251.9 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 55 | Kilt of The Five Thunders (227005) | 228.7 |  |  | 7.6 | 236.2 | 276.4 | 236.8 | 232.6 | 233.0 | 217.0 | 221.2 | set partner |  |
| 63 | Legplates of The Five Thunders (227020) | 246.5 |  |  | 7.6 | 254.1 | 266.3 | 254.2 | 252.1 | 253.9 | 238.6 | 242.7 | set partner |  |
| 69 | Defias Enforcer's Legguards (276746) | 192.4 |  |  |  | 192.4 | 207.4 | 192.8 | 189.3 | 258.7 | 240.0 | 207.2 | unvalued: set not in the sim |  |
| 86 | Leggings of The Five Thunders (227012) | 218.6 |  |  | 7.6 | 226.1 | 238.3 | 226.2 | 221.7 | 223.4 | 206.7 | 211.1 | set partner |  |
| 111 | Stormshroud Pants (15057) | 170.5 |  |  | 1.8 | 172.4 | 149.0 | 172.7 | 159.4 | 196.4 | 186.0 | 157.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 119 | Kilt of Elements (16668) | 172.9 |  |  | 9.1 | 182.0 | 190.5 | 182.1 | 175.3 | 177.7 | 166.4 | 169.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Wildheart Kilt (16719) | 158.1 |  |  | 13.3 | 171.5 | 180.4 | 171.6 | 172.1 | 175.1 | 166.0 | 167.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Magister's Leggings (16687) | 122.2 |  |  | 9.1 | 131.3 | 165.4 | 131.8 | 133.5 | 136.4 | 128.2 | 128.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Dreadmist Leggings (16699) | 129.3 |  |  | 9.1 | 138.4 | 147.6 | 138.5 | 140.1 | 144.0 | 134.9 | 135.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Devout Skirt (16694) | 112.1 |  |  | 9.1 | 121.2 | 128.6 | 121.3 | 122.4 | 125.9 | 118.1 | 117.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (42 of 1675 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pulsewalker Boots (278919) | 324.3 |  |  |  | 324.3 | 305.5 | 324.4 | 303.6 | 392.4 | 352.2 | 309.5 | top |  |
| 2 | Boots of Emerald Lightning (278444) | 308.5 |  |  |  | 308.5 | 326.6 | 308.9 | 293.5 | 367.5 | 336.4 | 295.8 | top, current | yes |
| 3 | Boots of Hidden Tracks (278503) | 291.6 |  |  |  | 291.6 | 287.8 | 291.6 | 279.9 | 353.0 | 322.2 | 284.9 | top |  |
| 4 | Stillwater Striders (278930) | 274.7 |  |  |  | 274.7 | 254.1 | 274.8 | 257.8 | 347.8 | 311.8 | 266.6 | top |  |
| 5 | Ash Covered Boots (18716) | 282.3 |  |  |  | 282.3 | 262.3 | 282.4 | 269.5 | 347.5 | 342.4 | 271.3 | top |  |
| 6 | Foreststalker Treads (278480) | 265.7 |  |  |  | 265.7 | 254.5 | 265.9 | 253.6 | 323.3 | 289.9 | 257.6 | top |  |
| 7 | Ashleaf Treads (278409) | 272.6 |  |  |  | 272.6 | 319.1 | 273.1 | 284.6 | 292.5 | 292.1 | 266.2 | top |  |
| 8 | Drudge Boots (21532) | 258.7 |  |  |  | 258.7 | 253.3 | 258.7 | 247.6 | 309.8 | 285.3 | 254.9 | top |  |
| 9 | Defiler's Chain Greaves (20154) | 252.8 |  |  | 14.2 | 267.0 | 262.9 | 267.0 | 255.0 | 308.7 | 282.9 | 255.7 | top, guide |  |
| 10 | Defiler's Mail Greaves (20199) | 252.8 |  |  | 14.2 | 267.0 | 262.9 | 267.0 | 255.0 | 308.7 | 282.9 | 255.7 | top |  |
| 11 | Beaststalker's Boots (16675) | 236.6 |  |  | 7.4 | 244.0 | 228.8 | 244.0 | 226.4 | 299.5 | 273.2 | 233.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Timmy's Galoshes (13402) | 239.2 |  |  |  | 239.2 | 228.2 | 239.2 | 224.7 | 288.3 | 262.8 | 228.4 | top, guide |  |
| 13 | Flame Walkers (18047) | 252.0 |  |  |  | 252.0 | 254.4 | 252.1 | 254.2 | 284.5 | 281.1 | 260.1 | top |  |
| 14 | Swiftdart Battleboots (13284) | 231.5 |  |  |  | 231.5 | 221.5 | 231.5 | 217.9 | 278.0 | 253.5 | 221.0 | top, guide |  |
| 15 | Savage Gladiator Greaves (11731) | 231.8 |  |  |  | 231.8 | 225.6 | 231.8 | 219.1 | 272.0 | 249.9 | 223.4 | top, guide: set not in the sim |  |
| 16 | Wind Dancer Boots (13260) | 223.5 |  |  |  | 223.5 | 199.2 | 223.6 | 201.0 | 270.7 | 263.2 | 208.3 | top |  |
| 17 | Summitrider Footpads (278274) | 201.1 |  |  |  | 201.1 | 269.3 | 201.8 | 205.2 | 208.2 | 193.3 | 195.1 | top |  |
| 18 | Mongoose Boots (18506) | 204.6 |  |  |  | 204.6 | 186.1 | 204.6 | 188.3 | 269.3 | 245.0 | 199.4 | top |  |
| 19 | Octoclaw Chain Boots (280017) | 237.4 |  |  |  | 237.4 | 237.4 | 237.5 | 228.8 | 269.0 | 245.9 | 226.1 | top |  |
| 20 | Shadowcraft Boots (16711) | 197.2 |  |  | 7.4 | 204.6 | 197.1 | 204.7 | 190.0 | 263.8 | 241.0 | 199.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Legionstriders (278266) | 245.2 |  |  |  | 245.2 | 262.6 | 245.3 | 244.5 | 247.3 | 227.3 | 232.5 | top |  |
| 22 | Defiler's Leather Boots (20186) | 213.4 |  |  | 14.2 | 227.6 | 226.2 | 227.6 | 218.6 | 261.9 | 240.4 | 219.6 | top |  |
| 23 | Boots of Ferocity (22472) | 219.8 |  |  |  | 219.8 | 216.2 | 219.8 | 221.5 | 258.8 | 255.9 | 214.1 | top |  |
| 32 | Bloodmail Boots (14616) | 207.6 |  |  | 8.7 | 216.3 | 245.2 | 216.8 | 209.6 | 237.5 | 220.7 | 207.3 | top |  |
| 37 | Thornrot Treads (278238) | 225.2 |  |  |  | 225.2 | 240.8 | 225.3 | 219.6 | 219.7 | 201.2 | 208.9 | top |  |
| 40 | Defiler's Lizardhide Boots (20167) | 199.7 |  |  | 14.0 | 213.6 | 216.2 | 213.7 | 208.3 | 238.2 | 219.4 | 205.6 | set partner |  |
| 41 | Spiritcaller Treads (280953) | 221.0 |  |  | 5.3 | 226.2 | 237.5 | 226.4 | 224.3 | 226.0 | 212.7 | 217.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 42 | Spiritcaller Boots (280959) | 217.4 |  |  | 6.5 | 223.9 | 235.5 | 224.1 | 221.0 | 222.2 | 206.8 | 211.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 45 | Spiritcaller Greaves (280945) | 206.6 |  |  | 2.8 | 209.4 | 221.7 | 209.6 | 206.2 | 208.2 | 192.5 | 196.9 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 46 | Spiritcaller Treads (273935) | 205.2 |  |  | 5.3 | 210.5 | 221.0 | 210.6 | 208.7 | 210.3 | 197.6 | 201.8 | unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 61 | Spiritcaller Boots (276541) | 197.2 |  |  | 6.5 | 203.7 | 213.9 | 203.9 | 200.8 | 201.8 | 187.8 | 192.0 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 68 | Treads of The Five Thunders (227023) | 192.4 |  |  | 7.6 | 199.9 | 209.7 | 200.1 | 197.9 | 198.9 | 187.0 | 190.7 | set partner |  |
| 74 | Slippers of The Five Thunders (227007) | 186.5 |  |  | 7.6 | 194.0 | 203.0 | 194.2 | 191.0 | 192.5 | 179.4 | 182.3 | set partner |  |
| 76 | Spiritcaller Greaves (273939) | 187.2 |  |  | 2.8 | 190.0 | 200.8 | 190.1 | 186.8 | 188.5 | 174.3 | 178.4 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 92 | Greaves of The Five Thunders (227015) | 166.6 |  |  | 7.6 | 174.1 | 183.4 | 174.2 | 170.2 | 171.8 | 159.0 | 162.3 | set partner |  |
| 104 | Boots of Elements (16670) | 139.2 |  |  | 9.1 | 148.3 | 140.5 | 148.4 | 135.3 | 165.4 | 152.5 | 137.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Dreadmist Sandals (16704) | 125.3 |  |  | 9.1 | 134.4 | 145.2 | 134.4 | 136.6 | 140.0 | 130.6 | 131.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Defias Enforcer's Prowlers (287021) | 132.6 |  |  |  | 132.6 | 143.5 | 132.6 | 133.5 | 135.6 | 124.8 | 127.9 | unvalued: set not in the sim |  |
| 143 | Wildheart Boots (16715) | 104.2 |  |  | 13.3 | 117.5 | 124.6 | 117.6 | 116.9 | 119.1 | 111.1 | 112.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Stormcloth Boots (10039) | 90.2 |  |  |  | 90.2 | 96.3 | 90.3 | 90.8 | 92.0 | 86.6 | 88.3 | unvalued: set not in the sim |  |
| 167 | Devout Sandals (16691) | 80.8 |  |  | 9.1 | 89.8 | 95.6 | 89.9 | 90.6 | 93.1 | 87.2 | 87.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Magister's Boots (16682) | 77.3 |  |  | 9.1 | 86.4 | 90.3 | 86.5 | 87.3 | 89.7 | 84.6 | 83.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (31 of 996 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Vigilance (275984) | 204.7 |  |  |  | 204.7 | 211.0 | 204.9 | 195.3 | 238.9 | 228.8 | 188.9 | top, guide |  |
| 2 | Nordrassil's Ward (279518) | 202.4 |  |  |  | 202.4 | 211.0 | 202.4 | 214.2 | 222.7 | 228.3 | 196.5 | top, current | yes |
| 3 | Watcher's Signet of Vigilance (275980) | 193.9 |  |  |  | 193.9 | 199.0 | 194.2 | 184.1 | 227.4 | 218.3 | 178.2 | top, guide |  |
| 4 | Drakeclaw Band of Eluding (10795, suffix 1769) | 157.0 |  |  |  | 157.0 | 132.5 | 157.1 | 149.1 | 209.0 | 218.8 | 150.8 | top |  |
| 5 | Tracker's Signet of Vigilance (275975) | 174.3 |  |  |  | 174.3 | 178.5 | 174.5 | 162.8 | 205.1 | 194.9 | 159.0 | top, guide |  |
| 6 | Gloomrunner's Ring (278426) | 157.7 |  |  |  | 157.7 | 196.1 | 158.3 | 153.4 | 200.0 | 184.1 | 157.8 | top, current | yes |
| 7 | Ring of Root and Star (278506) | 162.6 |  |  |  | 162.6 | 162.1 | 162.6 | 166.4 | 196.6 | 193.7 | 162.9 | top |  |
| 8 | Ring of Awareness (272409) | 141.9 |  |  |  | 141.9 | 144.0 | 141.9 | 155.3 | 163.8 | 177.2 | 139.0 | top |  |
| 9 | Prismatic Band of Eluding (12017, suffix 1772) | 126.3 |  |  |  | 126.3 | 102.5 | 126.4 | 112.9 | 173.4 | 174.9 | 122.2 | top |  |
| 10 | Basaltus' Seal (278269) | 150.2 |  |  |  | 150.2 | 159.2 | 150.2 | 161.2 | 168.7 | 171.7 | 147.2 | top |  |
| 11 | Cutthroat's Signet (272408) | 128.6 |  |  |  | 128.6 | 147.8 | 129.0 | 122.1 | 171.7 | 157.4 | 128.7 | top, guide |  |
| 12 | Initiate's Signet of Vigilance (275971) | 143.9 |  |  |  | 143.9 | 145.9 | 144.1 | 130.4 | 171.2 | 161.0 | 129.1 | top |  |
| 13 | Innervating Band (18701) | 124.4 |  |  |  | 124.4 | 113.4 | 124.4 | 116.4 | 170.3 | 155.2 | 124.5 | top |  |
| 14 | Jungle Ring of Eluding (12016, suffix 1771) | 121.3 |  |  |  | 121.3 | 98.5 | 121.4 | 108.5 | 165.5 | 167.8 | 117.1 | top |  |
| 15 | Ezra's Seal of Authenticity (276396) | 140.4 |  |  |  | 140.4 | 139.5 | 140.5 | 143.2 | 162.1 | 167.7 | 138.8 | top |  |
| 16 | Myrmidon's Signet (2246) | 137.6 |  |  |  | 137.6 | 140.1 | 137.6 | 137.0 | 164.5 | 153.3 | 140.1 | top, guide |  |
| 17 | Nighthunt Signet (278547) | 128.5 |  |  |  | 128.5 | 125.3 | 128.6 | 125.8 | 161.7 | 152.6 | 132.5 | top |  |
| 18 | Band of the Steadfast Hero (22331) | 133.8 |  |  |  | 133.8 | 138.1 | 133.8 | 145.1 | 152.5 | 161.1 | 131.7 | top |  |
| 19 | Dark Iron Ring of Eluding (11945, suffix 1766) | 116.2 |  |  |  | 116.2 | 94.6 | 116.3 | 104.1 | 157.6 | 160.6 | 112.0 | top |  |
| 20 | Arctic Ring of Eluding (12014, suffix 1766) | 116.2 |  |  |  | 116.2 | 94.6 | 116.3 | 104.1 | 157.6 | 160.6 | 112.0 | top |  |
| 21 | Swamp Ring of Eluding (12015, suffix 1766) | 116.2 |  |  |  | 116.2 | 94.6 | 116.3 | 104.1 | 157.6 | 160.6 | 112.0 | top |  |
| 22 | Band of the Bound Wyrm (278395) | 112.1 |  |  |  | 112.1 | 156.8 | 112.6 | 116.2 | 117.9 | 110.9 | 112.2 | top |  |
| 23 | Purified Loop (278927) | 129.9 |  |  |  | 129.9 | 135.0 | 129.9 | 140.9 | 148.1 | 153.1 | 126.8 | top |  |
| 33 | Warden's Signet of Ferocity (275981) | 104.3 |  |  |  | 104.3 | 142.3 | 104.7 | 108.5 | 110.5 | 103.2 | 104.3 | top |  |
| 34 | Ring of Demonic Potency (18315) | 116.2 |  |  |  | 116.2 | 119.5 | 116.2 | 126.8 | 133.6 | 142.2 | 112.6 | top |  |
| 42 | Naglering (11669) | 118.2 | 4.1 |  |  | 122.3 | 127.2 | 122.2 | 128.9 | 133.8 | 136.9 | 117.0 | top |  |
| 43 | Watcher's Signet of Ferocity (275976) | 97.2 |  |  |  | 97.2 | 134.6 | 97.6 | 101.2 | 103.0 | 96.2 | 97.3 | top |  |
| 44 | Band of the Better Half (284716) | 115.3 |  |  |  | 115.3 | 118.7 | 115.5 | 90.8 | 134.4 | 112.3 | 105.2 | unvalued: set not in the sim |  |
| 45 | Band of Flesh (13373) | 120.3 |  |  |  | 120.3 | 127.4 | 120.3 | 120.8 | 133.8 | 124.1 | 119.8 | top |  |
| 138 | Signet of the Soulless Rider (284102) | 21.2 |  |  |  | 21.2 | 35.4 | 21.4 | 21.9 | 22.2 | 24.2 | 24.3 | unvalued: set not in the sim |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (53 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 202.8 |  |  |  | 202.8 | 195.8 | 203.0 | 227.8 | 261.9 | 281.9 | 226.7 | top, current | yes |
| 2 | Frostwolf Insignia Rank 6 (17909) | 161.4 |  |  |  | 161.4 | 133.9 | 161.6 | 146.3 | 204.5 | 220.7 | 153.1 | top, guide: unmodelled use |  |
| 3 | Seed of Eternity (278208) | 143.0 |  |  |  | 143.0 | 145.0 | 143.0 | 157.2 | 166.3 | 180.4 | 137.8 | top |  |
| 4 | Defender's Grip Stabilizer (272440) | 116.1 |  |  |  | 116.1 | 110.3 | 116.1 | 131.9 | 141.5 | 165.8 | 109.3 | top, guide |  |
| 5 | Flamebreak Talisman (280071) | 32.6 | 84.8 |  |  | 117.4 | 123.9 | 117.4 | 130.6 | 132.1 | 132.2 | 139.5 | top, current | yes |
| 6 | Adaptive Combat Assistant (272437) | 40.2 | 81.0 |  |  | 121.3 | 119.4 | 121.5 | 96.2 | 134.3 | 115.8 | 108.4 | top |  |
| 7 | Smotts' Compass (4130) | 80.7 |  |  |  | 80.7 | 66.9 | 80.8 | 73.2 | 102.2 | 110.4 | 76.5 | top |  |
| 8 | Mark of Tyranny (13966) | 80.7 |  |  |  | 80.7 | 66.9 | 80.8 | 73.2 | 102.2 | 110.4 | 76.5 | top, guide |  |
| 9 | Frostwolf Insignia Rank 3 (17906) | 80.7 |  |  |  | 80.7 | 66.9 | 80.8 | 73.2 | 102.2 | 110.4 | 76.5 | top, unvalued: unmodelled use |  |
| 10 | Frostwolf Insignia Rank 4 (17907) | 80.7 |  |  |  | 80.7 | 66.9 | 80.8 | 73.2 | 102.2 | 110.4 | 76.5 | top, unvalued: unmodelled use |  |
| 11 | Frostwolf Insignia Rank 5 (17908) | 80.7 |  |  |  | 80.7 | 66.9 | 80.8 | 73.2 | 102.2 | 110.4 | 76.5 | top, unvalued: unmodelled use |  |
| 12 | Arena Grand Master (19024) | 80.7 |  |  |  | 80.7 | 66.9 | 80.8 | 73.2 | 102.2 | 110.4 | 76.5 | top, unvalued: unmodelled use |  |
| 13 | The Lion Horn of Stormwind (14557) | 71.4 |  |  |  | 71.4 | 67.9 | 71.4 | 81.2 | 87.1 | 102.0 | 67.3 | top |  |
| 14 | Darkmoon Card: Heroism (19287) | 0.0 | 94.7 |  |  | 94.7 | 94.7 | 94.7 | 94.7 | 94.7 | 94.7 | 94.7 | top |  |
| 15 | Chained Essence of Eranikus (10455) | 0.0 | 76.8 |  |  | 76.8 | 76.8 | 76.8 | 76.8 | 76.8 | 76.8 | 76.8 | top, guide |  |
| 16 | Fingerbreaker Stamp (276743) | 53.6 |  |  |  | 53.6 | 50.9 | 53.6 | 60.9 | 65.3 | 76.5 | 50.5 | top |  |
| 17 | Defiler's Talisman (20072) | 64.4 |  |  |  | 64.4 | 72.2 | 64.4 | 66.9 | 68.9 | 63.5 | 64.5 | top, unvalued: unmodelled use |  |
| 18 | Shen'dralar Relic (277559) | 62.0 |  |  |  | 62.0 | 70.4 | 62.0 | 69.0 | 71.4 | 67.2 | 71.3 | top |  |
| 19 | Relentless Raider's Seal (272060) | 61.5 |  |  |  | 61.5 | 69.4 | 61.5 | 66.5 | 68.7 | 64.1 | 66.8 | top |  |
| 20 | Heart of Wyrmthalak (22321) | 25.0 | 25.7 |  |  | 50.7 | 55.6 | 50.7 | 60.8 | 61.9 | 62.0 | 67.6 | top |  |
| 21 | Scalding Flamehoof (280074) | 49.0 |  |  |  | 49.0 | 46.6 | 49.0 | 47.7 | 62.9 | 58.6 | 49.9 | top |  |
| 22 | Darkspear Voodoo Seal (272061) | 53.8 |  |  |  | 53.8 | 60.6 | 53.9 | 55.9 | 57.6 | 53.0 | 53.9 | top |  |
| 24 | Defiler's Talisman (21115) | 53.7 |  |  |  | 53.7 | 60.1 | 53.7 | 55.7 | 57.5 | 52.9 | 53.7 | top, unvalued: unmodelled use |  |
| 25 | Hyper-Radiant Flame Reflector (18638) | 34.6 |  |  |  | 34.6 | 41.5 | 34.6 | 48.6 | 50.1 | 50.3 | 58.0 | top, unvalued: unmodelled use |  |
| 40 | Cannonball Runner (13382) | 7.3 |  |  |  | 7.3 | 22.2 | 7.5 | 7.8 | 7.5 | 7.3 | 7.3 | unvalued: unmodelled use |  |
| 52 | Vigilance Charm (18370) | 9.8 |  |  |  | 9.8 | 9.3 | 9.8 | 10.3 | 10.5 | 11.9 | 12.0 | guide |  |
| 55 | Infernal Lasso (219345) | 8.0 |  |  |  | 8.0 | 7.6 | 8.0 | 7.9 | 7.8 | 8.0 | 8.0 | unvalued: unmodelled use |  |
| 68 | Heart of Noxxion (17744) | 0.4 |  |  |  | 0.4 | 0.2 | 0.4 | 0.0 | 0.3 | 0.0 | 0.6 | unvalued: unmodelled use |  |
| 70 | Ankh of Life (1713) | 0.2 |  |  |  | 0.2 | 0.2 | 0.2 | -0.5 | 0.1 | 0.2 | 0.2 | unvalued: unmodelled use |  |
| 72 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (35 of 596 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 578.6 |  |  | 578.6 | 578.6 | 578.6 | 578.6 | 578.6 | 578.6 | 578.6 | top, current | yes |
| 2 | Greenhammer (279261) | 119.7 |  | 135.8 |  | 255.5 | 283.9 | 255.9 | 253.7 | 283.0 | 271.4 | 255.6 | top, guide |  |
| 3 | Stormwraith's Talon (278220) | 122.0 |  | 128.5 |  | 250.5 | 250.7 | 250.6 | 249.1 | 274.9 | 260.0 | 249.5 | top |  |
| 4 | Bagh Nakh (250618) | 92.8 |  | 139.9 |  | 232.6 | 221.3 | 232.6 | 225.1 | 271.4 | 259.6 | 232.7 | top |  |
| 5 | Deepscar Knucklebreaker (278555) | 88.5 |  | 171.3 |  | 259.8 | 265.0 | 259.8 | 262.1 | 266.8 | 256.9 | 258.8 | top |  |
| 6 | Dreadmire Hatchet (278227) | 80.6 |  | 173.3 |  | 253.9 | 261.7 | 253.9 | 257.1 | 259.5 | 255.2 | 256.3 | top |  |
| 7 | Bandalar's Grasp (278209) | 152.7 |  | 99.8 |  | 252.5 | 255.9 | 253.0 | 253.3 | 254.8 | 251.7 | 252.7 | top |  |
| 8 | Bone Slicing Hatchet (18737) | 92.8 |  | 113.0 |  | 205.7 | 194.4 | 205.7 | 198.2 | 244.5 | 232.7 | 205.8 | top |  |
| 9 | The Tangleclaw (278668) | 160.7 |  | 76.6 |  | 237.3 | 242.4 | 237.8 | 238.2 | 242.4 | 240.8 | 240.4 | top |  |
| 10 | Ironfoe (11684) | 0.0 | 88.8 | 150.8 |  | 239.6 | 239.6 | 239.6 | 239.6 | 239.6 | 239.6 | 239.6 | top, guide |  |
| 11 | Willey's Back Scratcher (22404) | 71.2 |  | 153.0 |  | 224.3 | 231.7 | 224.3 | 226.9 | 229.1 | 223.3 | 224.3 | top |  |
| 12 | Hurley's Tankard (18044) | 89.8 |  | 119.2 |  | 209.1 | 211.2 | 209.0 | 208.0 | 227.7 | 218.6 | 209.1 | top |  |
| 13 | Timeworn Mace (18376) | 82.5 |  | 137.5 |  | 220.0 | 227.3 | 220.0 | 221.3 | 222.9 | 217.5 | 219.3 | top |  |
| 14 | Mastersmith's Hammer (18048) | 136.0 |  | 54.1 |  | 190.1 | 223.6 | 190.9 | 192.5 | 192.9 | 189.4 | 190.3 | top |  |
| 15 | Cinderedge Crescent (280029) | 70.7 |  | 142.6 |  | 213.3 | 216.6 | 213.3 | 215.0 | 219.0 | 210.6 | 212.2 | top |  |
| 16 | Hammer of the Vesper (18683) | 72.3 |  | 139.4 |  | 211.7 | 219.0 | 211.7 | 214.5 | 216.7 | 212.4 | 213.5 | top |  |
| 17 | Darkspear Skirmisher's Bludgeon (272091) | 74.5 |  | 136.4 |  | 210.8 | 219.0 | 210.8 | 213.6 | 215.9 | 209.8 | 210.9 | top |  |
| 18 | Well Balanced Axe (18347) | 104.1 |  | 77.1 |  | 181.2 | 174.7 | 181.2 | 175.8 | 215.8 | 203.6 | 181.3 | top |  |
| 19 | Eskhandar's Right Claw (18203) | 0.0 | 38.1 | 162.1 | 6.6 | 206.8 | 206.8 | 206.8 | 206.8 | 206.8 | 206.8 | 206.8 | top |  |
| 20 | Might of Hakkar (10838) | 66.5 |  | 115.9 |  | 182.3 | 204.2 | 182.5 | 184.9 | 186.6 | 181.4 | 182.4 | top |  |
| 21 | Matron's Call (278551) | 131.7 |  | 66.1 |  | 197.8 | 203.1 | 198.1 | 199.5 | 201.0 | 197.1 | 198.3 | top |  |
| 22 | Mass of McGowan (13006) | 63.5 |  | 131.6 |  | 195.2 | 201.1 | 195.1 | 197.7 | 199.5 | 196.5 | 197.4 | top |  |
| 23 | Ancient Mattock (287045) | 43.1 |  | 150.3 |  | 193.3 | 198.5 | 193.3 | 194.5 | 196.3 | 192.7 | 193.4 | top |  |
| 24 | Demon's Claw of the Channeler (15240, suffix 990630) | 105.1 |  | 88.1 |  | 193.2 | 196.8 | 193.5 | 194.2 | 195.5 | 192.5 | 193.4 | top |  |
| 31 | Hand of Edward the Odd (2243) | 100.2 | 5.7 | 80.9 |  | 186.8 | 182.4 | 187.3 | 187.1 | 187.7 | 189.1 | 187.0 | guide |  |
| 50 | Fist of Stone (17733) | 59.2 |  | 99.2 |  | 158.3 | 165.5 | 158.3 | 160.3 | 162.4 | 157.5 | 158.4 | unvalued: unmodelled chance on hit |  |
| 65 | Masterwork Stormhammer (12794) | 0.0 | 12.6 | 139.3 |  | 152.0 | 152.0 | 152.0 | 152.0 | 152.0 | 152.0 | 152.0 | guide |  |
| 91 | Serenity (12781) | 0.0 |  | 122.4 |  | 122.4 | 122.4 | 122.4 | 122.4 | 122.4 | 122.4 | 122.4 | unvalued: unmodelled chance on hit |  |
| 94 | Demonfork (12621) | 0.0 |  | 119.0 |  | 119.0 | 119.0 | 119.0 | 119.0 | 119.0 | 119.0 | 119.0 | unvalued: unmodelled chance on hit |  |
| 108 | Hurd Smasher (13198) | 0.0 |  | 109.6 |  | 109.6 | 109.6 | 109.6 | 109.6 | 109.6 | 109.6 | 109.6 | unvalued: unmodelled chance on hit |  |
| 119 | Fist of Stone (17943) | 13.2 |  | 88.7 |  | 102.0 | 102.4 | 102.0 | 101.0 | 100.6 | 99.5 | 100.2 | unvalued: unmodelled chance on hit |  |
| 137 | Fist of the Damned (10804) | 17.9 |  | 55.5 |  | 73.3 | 72.4 | 73.3 | 75.8 | 77.2 | 81.0 | 72.3 | unvalued: unmodelled chance on hit |  |
| 157 | Julie's Dagger (6660) | 0.0 |  | 40.1 |  | 40.1 | 40.1 | 40.1 | 40.1 | 40.1 | 40.1 | 40.1 | unvalued: unmodelled chance on hit |  |
| 161 | Keris of Zul'Serak (12582) | 0.0 | 4.6 | 28.4 |  | 33.0 | 33.0 | 33.0 | 33.0 | 33.0 | 33.0 | 33.0 | guide |  |
| 163 | Enchanted Azsharite Felbane Dagger (10697) | 7.6 |  | 20.9 |  | 28.6 | 28.2 | 28.6 | 28.8 | 28.9 | 28.6 | 28.6 | unvalued: unmodelled use |  |

## offhand (56 of 2050 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Barrow Bastion (278992) | 1053.2 |  |  |  | 1053.2 | 1073.5 | 1053.3 | 1014.8 | 1038.8 | 1116.0 | 1127.3 | top, top shield, current | yes |
| 2 | The Immovable Object (19321) | 865.3 |  |  |  | 865.3 | 899.1 | 865.3 | 842.6 | 837.9 | 969.0 | 1050.4 | top, top shield |  |
| 3 | Evergreen Shield (279262) | 955.8 |  |  |  | 955.8 | 987.6 | 956.0 | 917.2 | 912.1 | 962.6 | 1035.0 | top, top shield, guide |  |
| 4 | Crystalline Rampart (278658) | 947.3 |  |  |  | 947.3 | 997.0 | 947.7 | 911.1 | 901.5 | 959.9 | 1028.6 | top, top shield |  |
| 5 | Bulwark of Lost Seasons (278216) | 945.1 |  |  |  | 945.1 | 967.1 | 945.1 | 918.9 | 915.4 | 1002.8 | 1020.1 | top, top shield |  |
| 6 | Draconian Deflector (12602) | 874.1 |  |  |  | 874.1 | 901.0 | 874.1 | 859.0 | 857.8 | 935.0 | 957.2 | top, top shield |  |
| 7 | Intricately Runed Shield (18696) | 780.9 |  |  |  | 780.9 | 808.7 | 780.9 | 759.2 | 754.1 | 880.6 | 956.1 | top, top shield |  |
| 8 | Avalanchion's Stony Hide (18673) | 790.9 |  |  |  | 790.9 | 823.6 | 790.8 | 766.6 | 761.4 | 849.1 | 916.7 | top, top shield |  |
| 9 | Barrier Shield (18499) | 738.4 |  |  |  | 738.4 | 780.8 | 738.4 | 682.7 | 721.9 | 900.2 | 907.1 | top, top shield |  |
| 10 | Skullflame Shield (1168) | 785.1 | 31.5 |  |  | 816.6 | 845.3 | 816.6 | 786.9 | 776.4 | 835.3 | 902.9 | top, top shield, guide |  |
| 11 | Bloodfur Bulwark (280063) | 766.6 |  |  |  | 766.6 | 814.9 | 766.6 | 710.0 | 750.0 | 897.9 | 899.0 | top, top shield |  |
| 12 | Petrified Bark Shield (18352) | 721.7 |  |  |  | 721.7 | 744.1 | 721.7 | 699.0 | 693.0 | 823.7 | 898.5 | top |  |
| 13 | Darrowshire Strongguard (14002) | 819.8 |  |  |  | 819.8 | 846.3 | 819.8 | 792.3 | 787.1 | 854.2 | 895.2 | top, top shield |  |
| 14 | Sacred Protector (16998) | 809.4 |  |  |  | 809.4 | 841.8 | 809.5 | 779.2 | 772.2 | 824.5 | 884.4 | top, top shield |  |
| 15 | Antique Bulwark (281637) | 818.5 |  |  |  | 818.5 | 845.4 | 818.5 | 798.1 | 796.3 | 859.3 | 882.0 | top, top shield |  |
| 16 | Raptorscale Bulwark (280014) | 794.0 |  |  |  | 794.0 | 809.1 | 794.1 | 756.8 | 762.5 | 828.5 | 871.9 | top |  |
| 17 | Draconian Aegis of the Legion (22336) | 787.3 |  |  |  | 787.3 | 814.9 | 787.4 | 753.7 | 744.3 | 803.1 | 865.2 | top |  |
| 18 | Triumphant Shield of the Defender (15687, suffix 990423) | 778.1 |  |  |  | 778.1 | 805.6 | 778.1 | 754.0 | 749.6 | 812.3 | 853.2 | top |  |
| 18 | Triumphant Shield of the Monkey (15687, suffix 614) | 786.8 |  |  |  | 786.8 | 803.3 | 786.8 | 750.5 | 781.4 | 828.9 | 864.0 | top, top shield |  |
| 19 | Masterwork Shield of Blocking (10271, suffix 1678) | 696.7 |  |  |  | 696.7 | 756.8 | 696.7 | 600.8 | 683.1 | 841.9 | 763.5 | top |  |
| 19 | Masterwork Shield of the Defender (10271, suffix 990423) | 778.1 |  |  |  | 778.1 | 805.6 | 778.1 | 754.0 | 749.6 | 812.3 | 853.2 | top |  |
| 19 | Masterwork Shield of the Monkey (10271, suffix 613) | 781.7 |  |  |  | 781.7 | 799.4 | 781.7 | 746.1 | 773.5 | 821.7 | 858.9 | top |  |
| 19 | Masterwork Shield of the Monkey (10271, suffix 612) | 781.4 |  |  |  | 781.4 | 797.3 | 781.4 | 744.9 | 775.7 | 823.6 | 858.6 | top |  |
| 20 | Hyperion Shield of Blocking (10367, suffix 1677) | 696.7 |  |  |  | 696.7 | 756.8 | 696.7 | 600.8 | 683.1 | 841.9 | 763.5 | top |  |
| 20 | Hyperion Shield of the Defender (10367, suffix 990423) | 778.1 |  |  |  | 778.1 | 805.6 | 778.1 | 754.0 | 749.6 | 812.3 | 853.2 | top |  |
| 20 | Hyperion Shield of the Monkey (10367, suffix 613) | 781.7 |  |  |  | 781.7 | 799.4 | 781.7 | 746.1 | 773.5 | 821.7 | 858.9 | top |  |
| 20 | Hyperion Shield of the Monkey (10367, suffix 612) | 781.4 |  |  |  | 781.4 | 797.3 | 781.4 | 744.9 | 775.7 | 823.6 | 858.6 | top |  |
| 21 | Exalted Shield of Blocking (14982, suffix 1678) | 696.7 |  |  |  | 696.7 | 756.8 | 696.7 | 600.8 | 683.1 | 841.9 | 763.5 | top |  |
| 21 | Exalted Shield of the Defender (14982, suffix 990423) | 778.1 |  |  |  | 778.1 | 805.6 | 778.1 | 754.0 | 749.6 | 812.3 | 853.2 | top |  |
| 21 | Exalted Shield of the Monkey (14982, suffix 613) | 781.7 |  |  |  | 781.7 | 799.4 | 781.7 | 746.1 | 773.5 | 821.7 | 858.9 | top |  |
| 21 | Exalted Shield of the Monkey (14982, suffix 612) | 781.4 |  |  |  | 781.4 | 797.3 | 781.4 | 744.9 | 775.7 | 823.6 | 858.6 | top |  |
| 22 | Argent Defender (13243) | 779.8 |  |  |  | 779.8 | 810.3 | 779.8 | 747.5 | 739.0 | 793.5 | 854.8 | top |  |
| 23 | Husk of Nerub'enkan (13529) | 781.8 |  |  |  | 781.8 | 810.1 | 781.8 | 751.5 | 744.7 | 800.9 | 853.0 | top |  |
| 26 | Burrow Barricade (274418) | 785.0 |  |  |  | 785.0 | 817.6 | 784.9 | 753.1 | 745.2 | 789.9 | 848.9 | top |  |
| 27 | Mercurial Guard of Blocking (10158, suffix 1678) | 686.6 |  |  |  | 686.6 | 746.4 | 686.6 | 591.0 | 673.3 | 829.8 | 750.3 | top |  |
| 27 | Mercurial Guard of the Monkey (10158, suffix 612) | 771.3 |  |  |  | 771.3 | 786.9 | 771.3 | 735.1 | 765.9 | 811.6 | 845.5 | top |  |
| 28 | Observer's Shield (18485) | 773.3 |  |  |  | 773.3 | 829.6 | 773.8 | 743.3 | 734.6 | 787.9 | 845.4 | top |  |
| 29 | Crest of Supremacy (10835) | 779.8 |  |  |  | 779.8 | 795.9 | 779.9 | 752.9 | 769.9 | 824.9 | 844.7 | top |  |
| 33 | A Bigger Shield (260210) | 764.4 |  |  |  | 764.4 | 780.6 | 764.4 | 734.4 | 753.5 | 805.3 | 828.4 | top |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 114.8 |  |  |  | 114.8 | 109.6 | 114.8 | 109.9 | 150.2 | 137.1 | 114.9 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 114.8 |  |  |  | 114.8 | 109.6 | 114.8 | 109.9 | 150.2 | 137.1 | 114.9 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 114.8 |  |  |  | 114.8 | 109.6 | 114.8 | 109.9 | 150.2 | 137.1 | 114.9 | top held |  |
| 95 | Elegant Scepter of the Monkey (15940, suffix 611) | 104.4 |  |  |  | 104.4 | 99.6 | 104.4 | 99.9 | 136.5 | 124.7 | 104.5 | top held |  |
| 96 | Bonecaster's Star of the Monkey (15986, suffix 611) | 104.4 |  |  |  | 104.4 | 99.6 | 104.4 | 99.9 | 136.5 | 124.7 | 104.5 | top held |  |
| 97 | Astral Orb of the Monkey (15987, suffix 611) | 104.4 |  |  |  | 104.4 | 99.6 | 104.4 | 99.9 | 136.5 | 124.7 | 104.5 | top held |  |
| 98 | Resplendent Orb of the Monkey (15988, suffix 611) | 104.4 |  |  |  | 104.4 | 99.6 | 104.4 | 99.9 | 136.5 | 124.7 | 104.5 | top held |  |
| 99 | Tome of Knowledge (13385) | 97.9 |  |  |  | 97.9 | 93.1 | 97.9 | 95.7 | 125.7 | 117.1 | 99.7 | top held |  |
| 100 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 94.0 |  |  |  | 94.0 | 89.7 | 94.0 | 89.9 | 122.9 | 112.2 | 94.0 | top held |  |
| 105 | Arachnidian Branch of the Monkey (15985, suffix 608) | 94.0 |  |  |  | 94.0 | 89.7 | 94.0 | 89.9 | 122.9 | 112.2 | 94.0 | top held |  |
| 106 | Tome of the Darkspear Prophecy (272087) | 104.9 |  |  |  | 104.9 | 115.1 | 105.0 | 109.2 | 112.6 | 104.8 | 105.0 | top held |  |
| 110 | Despair's End (278405) | 99.4 |  |  |  | 99.4 | 107.2 | 99.5 | 104.0 | 107.2 | 100.5 | 99.6 | top held |  |
| 111 | Brightly Glowing Stone (18523) | 87.5 |  |  |  | 87.5 | 96.2 | 87.6 | 90.3 | 92.6 | 86.4 | 87.6 | top held |  |
| 117 | Ancient Cornerstone Grimoire (17067) | 74.3 |  |  |  | 74.3 | 77.8 | 74.5 | 77.2 | 79.7 | 76.1 | 74.4 | unvalued: unmodelled use |  |
| 123 | Book of the Dead (13353) | 55.3 |  |  |  | 55.3 | 59.5 | 55.3 | 58.3 | 61.3 | 57.2 | 55.4 | unvalued: unmodelled use |  |
| 124 | Furbolg Medicine Pouch (16768) | 53.7 |  |  |  | 53.7 | 60.1 | 53.7 | 55.7 | 57.5 | 52.9 | 53.7 | unvalued: unmodelled use |  |
| 159 | Lapidis Tankard of Tidesippe (4696) | -71.7 |  |  |  | -71.7 | -55.2 | -71.7 | -62.1 | -113.4 | -102.5 | -71.8 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 15.8 |  |  | 15.8 | 15.8 | 15.8 | 15.8 | 15.8 | 15.8 | 15.8 | top, current | yes |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Thunder (228176) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

