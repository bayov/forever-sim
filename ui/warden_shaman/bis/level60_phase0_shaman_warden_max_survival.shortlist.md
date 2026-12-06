# Shortlist: shaman_warden_max_survival

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `08b3a1b17f6e21e03e09`, in 12m6s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 5.0% (below 8% hit), Defense 337.0 (below 440 Defense).

Final set: hit 6.0% (below 8% hit), Defense 321.0 (below 440 Defense).

Weights per point (the six largest):

- current: Parry 85.9214, Dodge 84.5079, Hit 39.8682, Expertise 21.9672, Crit 16.6645, Block 13.3546
- below 8% hit: Parry 85.9214, Dodge 84.5079, Hit 39.8682, Expertise 21.9672, Crit 16.6645, Block 13.3546
- above 8% hit: Parry 91.7788, Dodge 85.8292, Crit 18.7672, Block 13.2513, Hit 12.6370, Defense 9.3256
- below 440 Defense: Parry 51.8856, Dodge 48.5917, Hit 43.1423, Expertise 26.5100, Crit 24.1803, Block -16.0153
- above 440 Defense: Parry 80.4239, Dodge 75.1616, Hit 40.3926, Crit 19.2475, Block 17.9670, Expertise 11.2022

## head (34 of 1899 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Helm of Narv (2245) | 447.2 |  |  |  | 447.2 | 447.2 | 453.3 | 376.3 | 400.7 | top, current | yes |
| 2 | Outlaw's Collar (279253) | 418.1 |  |  |  | 418.1 | 418.1 | 424.9 | 361.0 | 386.0 | top |  |
| 3 | Dinofrill Casque (280019) | 395.2 |  |  |  | 395.2 | 395.2 | 402.3 | 336.6 | 354.3 | top, guide |  |
| 4 | Beaststalker's Cap (16677) | 383.2 |  |  | 9.5 | 392.8 | 392.8 | 397.7 | 325.0 | 348.9 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Warbear Helm (252485) | 373.6 |  |  |  | 373.6 | 373.6 | 378.6 | 322.9 | 343.9 | top |  |
| 6 | Savage Gladiator Helm (11729) | 355.6 |  |  |  | 355.6 | 355.6 | 361.0 | 302.8 | 317.7 | top, guide: set not in the sim |  |
| 7 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 351.8 |  |  |  | 351.8 | 351.8 | 356.0 | 283.8 | 310.2 | top |  |
| 8 | Backwood Helm (18421) | 348.7 |  |  |  | 348.7 | 348.7 | 355.1 | 291.4 | 309.5 | top, guide |  |
| 9 | Masterwork Circlet of the Monkey (10272, suffix 635) | 337.4 |  |  |  | 337.4 | 337.4 | 341.5 | 272.3 | 297.2 | top |  |
| 10 | Mercurial Circlet of the Monkey (10160, suffix 635) | 335.9 |  |  |  | 335.9 | 335.9 | 339.9 | 271.0 | 295.9 | top |  |
| 11 | Magnificent Helmet of the Monkey (15670, suffix 635) | 334.3 |  |  |  | 334.3 | 334.3 | 338.3 | 269.7 | 294.7 | top |  |
| 12 | Shadowcraft Cap (16707) | 316.2 |  |  | 9.5 | 325.8 | 325.8 | 328.6 | 264.2 | 295.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Bone Ring Helm (14539) | 323.6 |  |  |  | 323.6 | 323.6 | 327.0 | 282.6 | 299.9 | top |  |
| 14 | Impenetrable Helmet of the Monkey (15664, suffix 632) | 319.9 |  |  |  | 319.9 | 319.9 | 323.8 | 258.2 | 281.6 | top |  |
| 15 | Warstrike Helmet (14814) | 318.3 |  |  |  | 318.3 | 318.3 | 323.3 | 271.6 | 282.1 | top |  |
| 16 | Engraved Helm of the Monkey (10235, suffix 632) | 318.4 |  |  |  | 318.4 | 318.4 | 322.2 | 256.9 | 280.4 | top |  |
| 17 | Shapeshifter's Helm (270117) | 320.2 |  |  |  | 320.2 | 320.2 | 320.4 | 245.6 | 292.9 | top |  |
| 18 | Black Dragonscale Helm (252605) | 313.4 |  |  |  | 313.4 | 313.4 | 320.1 | 263.2 | 275.6 | top |  |
| 19 | Crown of Tyranny (13359) | 306.7 |  |  |  | 306.7 | 306.7 | 315.5 | 288.6 | 277.9 | top |  |
| 20 | Heavy Scorpid Helm (15080) | 310.6 |  |  |  | 310.6 | 310.6 | 314.9 | 257.7 | 274.5 | top |  |
| 21 | Tattered Leather Hood (18698) | 311.5 |  |  |  | 311.5 | 311.5 | 287.6 | 275.9 | 287.6 | top |  |
| 22 | Face of The Five Thunders (227021) | 288.9 |  |  | 8.6 | 297.5 | 297.5 | 307.0 | 286.2 | 269.9 | top, current |  |
| 28 | Skyfury Helm (20134) | 290.9 |  |  |  | 290.9 | 290.9 | 300.9 | 280.9 | 263.7 | top |  |
| 31 | Mask of the Unforgiven (13404) | 286.3 |  |  |  | 286.3 | 286.3 | 234.9 | 267.0 | 273.8 | top |  |
| 33 | Coif of The Five Thunders (227002) | 271.1 |  |  | 8.6 | 279.7 | 279.7 | 284.5 | 264.5 | 250.3 | top |  |
| 34 | Crown of The Five Thunders (227013) | 266.8 |  |  | 8.6 | 275.4 | 275.4 | 283.8 | 263.1 | 246.8 | set partner |  |
| 45 | Coif of Elements (16667) | 235.2 |  |  | 11.2 | 246.4 | 246.4 | 253.0 | 231.0 | 218.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Defias Enforcer's Mask (287019) | 207.1 |  |  |  | 207.1 | 207.1 | 187.1 | 198.6 | 181.1 | unvalued: set not in the sim |  |
| 91 | Dreadmist Mask (16698) | 154.3 |  |  | 11.2 | 165.5 | 165.5 | 169.2 | 163.8 | 155.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Wildheart Cowl (16720) | 146.0 |  |  | 15.4 | 161.5 | 161.5 | 165.3 | 155.9 | 147.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Devout Crown (16693) | 137.4 |  |  | 11.2 | 148.7 | 148.7 | 151.8 | 147.8 | 139.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Magister's Crown (16686) | 127.0 |  |  | 11.2 | 138.2 | 138.2 | 141.7 | 140.4 | 130.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Twilight Cultist Cowl (20408) | 24.7 |  |  |  | 24.7 | 24.7 | 25.4 | 20.6 | 19.3 | unvalued: set not in the sim |  |
| 158 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (29 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Amulet of the Darkmoon (19491) | 196.9 |  |  |  | 196.9 | 196.9 | 197.4 | 150.1 | 182.3 | top, current | yes |
| 2 | Talisman of Evasion (13177) | 194.9 |  |  |  | 194.9 | 194.9 | 194.2 | 119.1 | 178.9 | top, guide |  |
| 3 | Evil Eye Pendant (18381) | 166.2 |  |  |  | 166.2 | 166.2 | 163.5 | 106.3 | 154.6 | top, guide |  |
| 4 | Verek's Collar (11755) | 162.5 |  |  |  | 162.5 | 162.5 | 163.9 | 114.5 | 151.1 | top, guide |  |
| 5 | Horn of Ve'han (275736) | 161.9 |  |  |  | 161.9 | 161.9 | 125.8 | 145.7 | 158.8 | top |  |
| 6 | Scout's Medallion (19534) | 160.8 |  |  |  | 160.8 | 160.8 | 161.0 | 122.8 | 148.2 | top |  |
| 7 | Artifact Seeker's Pendant (277202) | 148.2 |  |  |  | 148.2 | 148.2 | 149.5 | 126.1 | 139.8 | top |  |
| 8 | Prismatic Pendant of Eluding (12048, suffix 1772) | 143.8 |  |  |  | 143.8 | 143.8 | 144.8 | 86.8 | 128.5 | top |  |
| 8 | Prismatic Pendant of the Monkey (12048, suffix 613) | 134.0 |  |  |  | 134.0 | 134.0 | 134.6 | 107.5 | 124.5 | top |  |
| 9 | Medallion of Grand Marshal Morris (13091) | 139.5 |  |  |  | 139.5 | 139.5 | 137.2 | 102.3 | 135.4 | top |  |
| 10 | Jungle Necklace of Eluding (12046, suffix 1769) | 137.2 |  |  |  | 137.2 | 137.2 | 138.2 | 82.5 | 122.6 | top |  |
| 10 | Jungle Necklace of the Monkey (12046, suffix 610) | 121.3 |  |  |  | 121.3 | 121.3 | 121.7 | 97.4 | 112.6 | top |  |
| 11 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 130.6 |  |  |  | 130.6 | 130.6 | 131.7 | 78.3 | 116.6 | top |  |
| 12 | Swamp Pendant of Eluding (12045, suffix 1767) | 130.6 |  |  |  | 130.6 | 130.6 | 131.7 | 78.3 | 116.6 | top |  |
| 13 | Scout's Medallion (19535) | 128.6 |  |  |  | 128.6 | 128.6 | 128.8 | 98.3 | 118.5 | top |  |
| 14 | Vermilion Necklace of the Monkey (12027, suffix 611) | 127.8 |  |  |  | 127.8 | 127.8 | 128.3 | 101.6 | 118.5 | top |  |
| 15 | Granite Necklace of the Monkey (12036, suffix 611) | 127.8 |  |  |  | 127.8 | 127.8 | 128.3 | 101.6 | 118.5 | top |  |
| 16 | Woven Ivy Necklace (19159) | 127.1 |  |  |  | 127.1 | 127.1 | 127.8 | 103.6 | 118.9 | top |  |
| 17 | Arctic Pendant of Eluding (12044, suffix 1764) | 124.1 |  |  |  | 124.1 | 124.1 | 125.1 | 74.0 | 110.7 | top |  |
| 18 | Mark of Captivity (287024) | 122.6 |  |  |  | 122.6 | 122.6 | 122.3 | 102.2 | 118.9 | top |  |
| 19 | Sunprism Pendant (20649) | 122.4 |  |  |  | 122.4 | 122.4 | 122.5 | 92.3 | 112.6 | top |  |
| 20 | Everstaring Abomination Eye (284097) | 120.2 |  |  |  | 120.2 | 120.2 | 94.0 | 119.7 | 117.2 | top |  |
| 22 | Obsidian Pendant of Eluding (12035, suffix 1760) | 117.5 |  |  |  | 117.5 | 117.5 | 118.6 | 69.8 | 104.8 | top |  |
| 28 | Star of Mystaria (12103) | 101.1 |  |  |  | 101.1 | 101.1 | 66.5 | 105.5 | 100.0 | top |  |
| 29 | Darkspear Warding Pendant (272072) | 101.7 |  |  |  | 101.7 | 101.7 | 103.4 | 100.8 | 98.0 | top |  |
| 30 | Abyssal War Beads (20695) | 101.4 |  |  |  | 101.4 | 101.4 | 103.1 | 97.6 | 97.9 | top |  |
| 31 | Nacreous Shell Necklace (22403) | 99.1 |  |  |  | 99.1 | 99.1 | 73.3 | 103.0 | 97.8 | top |  |
| 63 | Lei of Lilies (1315) | 61.4 |  |  |  | 61.4 | 61.4 | 62.1 | 58.3 | 58.6 | unvalued: unmodelled use |  |
| 76 | Mark of Fordring (15411) | 27.7 |  |  |  | 27.7 | 27.7 | 30.3 | 35.7 | 30.9 | current |  |

## shoulder (38 of 1614 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defiler's Chain Pauldrons (20158) | 380.5 |  |  | 21.0 | 401.5 | 401.5 | 406.6 | 334.7 | 357.0 | top, guide | yes |
| 2 | Darkspear Epaulets (272106) | 391.1 |  |  |  | 391.1 | 391.1 | 396.9 | 311.5 | 345.8 | top, current |  |
| 3 | Defiler's Leather Shoulders (20194) | 337.7 |  |  | 21.0 | 358.7 | 358.7 | 363.1 | 295.4 | 320.7 | top |  |
| 4 | Defiler's Mail Pauldrons (20203) | 324.6 |  |  | 21.0 | 345.6 | 345.6 | 351.7 | 302.8 | 308.6 | top |  |
| 5 | Defiler's Lizardhide Shoulders (20175) | 308.7 |  |  | 21.0 | 329.7 | 329.7 | 334.9 | 284.4 | 296.0 | top |  |
| 6 | Darkspear Pauldrons (272105) | 326.9 |  |  |  | 326.9 | 326.9 | 330.7 | 258.0 | 295.6 | top |  |
| 7 | Stratholme Militia Shoulderguard (18742) | 310.2 |  |  |  | 310.2 | 310.2 | 313.5 | 240.6 | 270.5 | top |  |
| 8 | Bone Golem Shoulders (18686) | 298.8 |  |  |  | 298.8 | 298.8 | 302.6 | 237.7 | 260.6 | top, guide |  |
| 9 | Beaststalker's Mantle (16679) | 287.9 |  |  | 9.5 | 297.4 | 297.4 | 301.9 | 251.6 | 262.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Golem Fitted Pauldrons (22212) | 294.2 |  |  |  | 294.2 | 294.2 | 298.3 | 244.6 | 259.7 | top |  |
| 11 | Demondash Spaulders (18320) | 288.8 |  |  |  | 288.8 | 288.8 | 292.9 | 235.7 | 254.2 | top |  |
| 12 | Masterwork Pauldrons of the Monkey (10274, suffix 622) | 271.5 |  |  |  | 271.5 | 271.5 | 275.2 | 220.6 | 237.4 | top |  |
| 12 | Masterwork Pauldrons of the Monkey (10274, suffix 621) | 271.9 |  |  |  | 271.9 | 271.9 | 275.4 | 218.9 | 237.4 | top |  |
| 13 | Triumphant Shoulder Pads of the Monkey (15686, suffix 621) | 271.9 |  |  |  | 271.9 | 271.9 | 275.4 | 218.9 | 237.4 | top |  |
| 13 | Triumphant Shoulder Pads of the Monkey (15686, suffix 622) | 271.5 |  |  |  | 271.5 | 271.5 | 275.2 | 220.6 | 237.4 | top |  |
| 14 | Mercurial Pauldrons of the Monkey (10163, suffix 621) | 270.3 |  |  |  | 270.3 | 270.3 | 273.8 | 217.6 | 236.2 | top |  |
| 14 | Mercurial Pauldrons of the Monkey (10163, suffix 622) | 269.9 |  |  |  | 269.9 | 269.9 | 273.6 | 219.3 | 236.2 | top |  |
| 15 | Magnificent Shoulders of the Monkey (15677, suffix 621) | 268.7 |  |  |  | 268.7 | 268.7 | 272.2 | 216.3 | 234.9 | top |  |
| 15 | Magnificent Shoulders of the Monkey (15677, suffix 622) | 268.3 |  |  |  | 268.3 | 268.3 | 271.9 | 217.9 | 234.9 | top |  |
| 16 | Heavy Scorpid Shoulders (15081) | 268.3 |  |  |  | 268.3 | 268.3 | 271.9 | 217.9 | 234.9 | top |  |
| 17 | Eternity Pauldrons (279255) | 264.0 |  |  |  | 264.0 | 264.0 | 269.9 | 237.3 | 231.3 | top |  |
| 18 | Shadowcraft Spaulders (16708) | 258.5 |  |  | 9.5 | 268.0 | 268.0 | 263.9 | 206.2 | 240.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Wyrmtongue Shoulders (13358) | 265.2 |  |  |  | 265.2 | 265.2 | 266.7 | 199.8 | 235.9 | top |  |
| 20 | Golden Mantle of the Dawn (19058) | 259.5 |  |  |  | 259.5 | 259.5 | 263.0 | 220.6 | 236.8 | top |  |
| 23 | Pauldrons of The Five Thunders (227003) | 249.2 |  |  | 8.6 | 257.9 | 257.9 | 236.5 | 243.2 | 230.9 | top |  |
| 24 | Crystalline Pauldrons (279904) | 248.1 |  |  |  | 248.1 | 248.1 | 254.8 | 228.5 | 220.5 | top |  |
| 25 | Savage Gladiator Shoulders (277117) | 249.1 |  |  |  | 249.1 | 249.1 | 226.9 | 232.1 | 224.4 | top, unvalued: set not in the sim |  |
| 29 | Darkspear Shoulderguards (272958) | 236.0 |  |  |  | 236.0 | 236.0 | 242.7 | 220.9 | 206.4 | top |  |
| 30 | Spaulders of The Five Thunders (227019) | 229.3 |  |  | 8.6 | 238.0 | 238.0 | 219.9 | 225.0 | 200.6 | top, current |  |
| 36 | Stormshroud Shoulders (15058) | 224.8 |  |  | 1.9 | 226.8 | 226.8 | 232.8 | 186.8 | 206.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 37 | Pauldrons of Elements (16669) | 218.4 |  |  | 11.2 | 229.6 | 229.6 | 232.0 | 208.9 | 202.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Mantle of The Five Thunders (227011) | 206.1 |  |  | 8.6 | 214.8 | 214.8 | 220.0 | 196.7 | 187.1 | set partner |  |
| 86 | Dreadmist Mantle (16701) | 135.8 |  |  | 11.2 | 147.0 | 147.0 | 150.1 | 143.7 | 138.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Defias Enforcer's Shoulderpads (276741) | 145.8 |  |  |  | 145.8 | 145.8 | 149.9 | 138.9 | 134.4 | unvalued: set not in the sim |  |
| 90 | Wildheart Spaulders (16718) | 129.6 |  |  | 15.4 | 145.0 | 145.0 | 148.4 | 139.9 | 132.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Magister's Mantle (16689) | 89.5 |  |  | 11.2 | 100.7 | 100.7 | 103.3 | 101.9 | 94.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Devout Mantle (16695) | 72.8 |  |  | 11.2 | 84.0 | 84.0 | 86.2 | 85.3 | 77.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Twilight Cultist Mantle (20406) | 22.7 |  |  |  | 22.7 | 22.7 | 23.4 | 18.9 | 17.7 | unvalued: set not in the sim |  |

## back (32 of 1447 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 264.9 |  |  |  | 264.9 | 264.9 | 266.8 | 183.7 | 238.0 | top, current | yes |
| 2 | Stoneskin Gargoyle Cape (13397) | 183.0 |  |  |  | 183.0 | 183.0 | 185.4 | 154.7 | 166.5 | top, guide |  |
| 3 | Shadow Prowler's Cloak (22269) | 178.8 |  |  |  | 178.8 | 178.8 | 179.5 | 135.8 | 161.9 | top |  |
| 4 | Redoubt Cloak (18495) | 177.9 |  |  |  | 177.9 | 177.9 | 177.6 | 146.1 | 168.4 | top, guide |  |
| 5 | Stalwart Cloak (272415) | 175.9 |  |  |  | 175.9 | 175.9 | 151.4 | 167.1 | 161.9 | top |  |
| 6 | The Emperor's New Cape (11930) | 168.7 |  |  |  | 168.7 | 168.7 | 170.2 | 142.7 | 155.4 | top, guide |  |
| 7 | Predator's Shroud (287044) | 167.5 |  |  |  | 167.5 | 167.5 | 169.1 | 139.9 | 154.4 | top |  |
| 8 | Bloodmoon Cloak (12967) | 151.8 |  |  |  | 151.8 | 151.8 | 152.9 | 133.6 | 142.7 | top |  |
| 9 | Master's Cloak of the Monkey (10249, suffix 611) | 143.1 |  |  |  | 143.1 | 143.1 | 144.0 | 114.3 | 130.5 | top |  |
| 10 | Masterwork Cape of the Monkey (10267, suffix 611) | 143.1 |  |  |  | 143.1 | 143.1 | 144.0 | 114.3 | 130.5 | top |  |
| 11 | Supreme Cape of the Monkey (15437, suffix 611) | 143.1 |  |  |  | 143.1 | 143.1 | 144.0 | 114.3 | 130.5 | top |  |
| 12 | Cape of the Fire Salamander (11812) | 135.0 |  |  |  | 135.0 | 135.0 | 144.0 | 120.3 | 132.8 | top |  |
| 13 | Fel Cape (279269) | 135.4 |  |  |  | 135.4 | 135.4 | 139.4 | 135.2 | 129.4 | top |  |
| 14 | Cloak of the Tidemistress (276737) | 138.4 |  |  |  | 138.4 | 138.4 | 127.1 | 130.2 | 126.9 | top |  |
| 15 | Adventurer's Cape of the Monkey (10258, suffix 610) | 136.5 |  |  |  | 136.5 | 136.5 | 137.5 | 110.1 | 124.5 | top |  |
| 15 | Adventurer's Cape of the Monkey (10258, suffix 609) | 136.9 |  |  |  | 136.9 | 136.9 | 137.7 | 108.4 | 124.5 | top |  |
| 16 | Mighty Cloak of the Monkey (10148, suffix 609) | 136.5 |  |  |  | 136.5 | 136.5 | 137.3 | 108.1 | 124.2 | top |  |
| 16 | Mighty Cloak of the Monkey (10148, suffix 610) | 136.1 |  |  |  | 136.1 | 136.1 | 137.1 | 109.8 | 124.2 | top |  |
| 17 | Mercurial Cloak of the Monkey (10159, suffix 609) | 136.5 |  |  |  | 136.5 | 136.5 | 137.3 | 108.1 | 124.2 | top |  |
| 17 | Mercurial Cloak of the Monkey (10159, suffix 610) | 136.1 |  |  |  | 136.1 | 136.1 | 137.1 | 109.8 | 124.2 | top |  |
| 18 | Triumphant Cloak of the Monkey (15681, suffix 610) | 136.1 |  |  |  | 136.1 | 136.1 | 137.1 | 109.8 | 124.2 | top |  |
| 18 | Triumphant Cloak of the Monkey (15681, suffix 609) | 136.5 |  |  |  | 136.5 | 136.5 | 137.3 | 108.1 | 124.2 | top |  |
| 19 | Deathguard's Cloak (20068) | 135.1 |  |  |  | 135.1 | 135.1 | 137.1 | 117.6 | 125.3 | top |  |
| 20 | Cloak of Earth and Sky (279270) | 130.9 |  |  |  | 130.9 | 130.9 | 133.6 | 122.8 | 122.0 | top |  |
| 21 | Cloak of Warding (18413) | 131.9 |  |  |  | 131.9 | 131.9 | 133.0 | 100.3 | 112.4 | top |  |
| 22 | Blisterbane Wrap (12552) | 132.7 |  |  |  | 132.7 | 132.7 | 132.8 | 94.1 | 118.6 | top |  |
| 33 | Chromatic Cloak (18509) | 118.6 |  |  |  | 118.6 | 118.6 | 129.2 | 128.7 | 122.9 | top |  |
| 35 | Phantasmal Cloak (18689) | 124.4 |  |  |  | 124.4 | 124.4 | 127.3 | 114.7 | 112.6 | top |  |
| 36 | Graverot Cape (11677) | 123.7 |  |  |  | 123.7 | 123.7 | 125.8 | 114.3 | 112.8 | top |  |
| 43 | Howler's Furs (272414) | 119.3 |  |  |  | 119.3 | 119.3 | 93.9 | 117.9 | 114.4 | top |  |
| 57 | Horseman's Unyielding Shroud (284100) | 109.2 |  |  |  | 109.2 | 109.2 | 111.4 | 103.2 | 102.6 | unvalued: set not in the sim |  |
| 84 | Arcanoweave Cloak (272411) | 80.6 |  |  |  | 80.6 | 80.6 | 55.1 | 83.4 | 77.1 | current |  |

## chest (33 of 2500 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Scale Breastplate (15141) | 465.3 |  |  |  | 465.3 | 465.3 | 481.2 | 409.2 | 414.5 | top, current | yes |
| 2 | Furbolg Rib Protector (280084) | 416.9 |  |  |  | 416.9 | 416.9 | 380.6 | 348.6 | 371.4 | top, guide |  |
| 3 | Beaststalker's Tunic (16674) | 401.4 |  |  | 9.5 | 410.9 | 410.9 | 416.8 | 337.7 | 361.8 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Savage Gladiator Chain (11726) | 388.8 |  |  |  | 388.8 | 388.8 | 398.2 | 339.2 | 348.1 | top, guide: set not in the sim |  |
| 5 | Ogre Forged Hauberk (18530) | 386.7 |  |  |  | 386.7 | 386.7 | 394.3 | 323.0 | 342.0 | top, guide |  |
| 6 | Royal Decorated Armor (11820) | 383.6 |  |  |  | 383.6 | 383.6 | 389.9 | 326.3 | 339.8 | top |  |
| 7 | Scales of the Devourer (282027) | 377.0 |  |  |  | 377.0 | 377.0 | 383.9 | 316.1 | 332.3 | top |  |
| 8 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 378.8 |  |  |  | 378.8 | 378.8 | 383.8 | 306.3 | 331.3 | top |  |
| 9 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 378.8 |  |  |  | 378.8 | 378.8 | 383.8 | 306.3 | 331.3 | top |  |
| 10 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 376.8 |  |  |  | 376.8 | 376.8 | 381.8 | 304.6 | 329.8 | top |  |
| 11 | Dawn Armor (252483) | 373.6 |  |  |  | 373.6 | 373.6 | 349.2 | 285.3 | 336.0 | top |  |
| 12 | Magnificent Breastplate of the Monkey (15669, suffix 635) | 360.1 |  |  |  | 360.1 | 360.1 | 364.9 | 291.2 | 314.9 | top |  |
| 13 | Impenetrable Breastplate of the Monkey (15660, suffix 635) | 358.2 |  |  |  | 358.2 | 358.2 | 362.9 | 289.6 | 313.4 | top |  |
| 14 | Bloodmail Hauberk (14611) | 341.7 |  |  | 12.4 | 354.1 | 354.1 | 362.1 | 295.9 | 310.9 | top |  |
| 15 | Shadowcraft Tunic (16721) | 352.2 |  |  | 9.5 | 361.8 | 361.8 | 342.1 | 288.0 | 326.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Breastplate of the Chosen (13090) | 349.3 |  |  |  | 349.3 | 349.3 | 355.5 | 293.5 | 305.7 | top |  |
| 17 | Atal'ai Breastplate of the Monkey (10784, suffix 632) | 348.5 |  |  |  | 348.5 | 348.5 | 353.4 | 283.9 | 306.4 | top |  |
| 18 | Songbird Blouse (13378) | 347.7 |  |  |  | 347.7 | 347.7 | 349.8 | 283.6 | 320.5 | top |  |
| 19 | Engraved Breastplate of the Monkey (10230, suffix 632) | 343.4 |  |  |  | 343.4 | 343.4 | 348.1 | 277.8 | 300.0 | top |  |
| 20 | Ornate Breastplate of the Monkey (10118, suffix 632) | 339.9 |  |  |  | 339.9 | 339.9 | 344.4 | 274.9 | 297.2 | top |  |
| 21 | Chain of The Five Thunders (227024) | 321.7 |  |  | 8.6 | 330.3 | 330.3 | 341.0 | 314.3 | 296.4 | top, current |  |
| 22 | Breastplate of Bloodthirst (12757) | 328.7 |  |  |  | 328.7 | 328.7 | 338.9 | 290.8 | 303.9 | top |  |
| 30 | Tunic of The Five Thunders (227016) | 295.9 |  |  | 8.6 | 304.5 | 304.5 | 313.8 | 287.1 | 269.6 | top |  |
| 35 | Vest of The Five Thunders (227004) | 299.7 |  |  | 8.6 | 308.4 | 308.4 | 308.9 | 275.6 | 268.1 | set partner |  |
| 44 | Vest of Elements (16666) | 275.3 |  |  | 11.2 | 286.5 | 286.5 | 291.2 | 260.4 | 249.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Defias Enforcer's Chest (287020) | 287.8 |  |  |  | 287.8 | 287.8 | 290.4 | 223.8 | 257.9 | unvalued: set not in the sim |  |
| 86 | Dragonscale Breastplate (8367) | 206.7 |  |  |  | 206.7 | 206.7 | 217.0 | 191.2 | 186.5 | unvalued: unmodelled use |  |
| 108 | Dreadmist Robe (16700) | 191.3 |  |  | 11.2 | 202.5 | 202.5 | 201.9 | 191.0 | 187.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Stormshroud Armor (15056) | 181.7 |  |  | 1.9 | 183.6 | 183.6 | 191.1 | 152.1 | 165.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 118 | Wildheart Vest (16706) | 171.1 |  |  | 15.4 | 186.6 | 186.6 | 190.7 | 177.5 | 168.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Devout Robe (16690) | 144.5 |  |  | 11.2 | 155.7 | 155.7 | 159.1 | 153.7 | 144.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Magister's Robes (16688) | 126.7 |  |  | 11.2 | 137.9 | 137.9 | 141.5 | 138.5 | 128.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 213 | Twilight Cultist Robe (20407) | 30.2 |  |  |  | 30.2 | 30.2 | 31.1 | 25.1 | 23.5 | unvalued: set not in the sim |  |

## wrist (34 of 1472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Forest Stalker's Bracers (19587) | 219.1 |  |  |  | 219.1 | 219.1 | 220.6 | 167.4 | 197.8 | top | yes |
| 2 | Beaststalker's Bindings (16681) | 206.4 |  |  | 9.5 | 215.9 | 215.9 | 217.8 | 168.8 | 191.1 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 3 | Pyremail Wristguards of Fire Protection (11765, suffix 990603) | 165.0 |  |  |  | 165.0 | 165.0 | 184.7 | 173.3 | 170.3 | current |  |
| 3 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 203.5 |  |  |  | 203.5 | 203.5 | 211.6 | 174.6 | 188.5 | top |  |
| 4 | Rubicund Armguards (11679) | 198.1 |  |  |  | 198.1 | 198.1 | 200.8 | 167.1 | 176.8 | top, guide |  |
| 5 | Forest Stalker's Bracers (19589) | 193.5 |  |  |  | 193.5 | 193.5 | 194.7 | 147.3 | 174.6 | top |  |
| 6 | Slashclaw Bracers (13211) | 189.7 |  |  |  | 189.7 | 189.7 | 164.6 | 164.3 | 170.3 | top, guide |  |
| 7 | Magistrate's Cuffs (18726) | 188.8 |  |  |  | 188.8 | 188.8 | 188.9 | 155.2 | 177.0 | top |  |
| 8 | Marksman Bands (18296) | 185.8 |  |  |  | 185.8 | 185.8 | 187.8 | 145.9 | 163.2 | top |  |
| 9 | Malefic Bracers (18700) | 186.1 |  |  |  | 186.1 | 186.1 | 187.5 | 155.8 | 171.2 | top |  |
| 10 | Masterwork Bracers of the Monkey (10265, suffix 611) | 184.6 |  |  |  | 184.6 | 184.6 | 186.8 | 148.9 | 162.9 | top |  |
| 11 | Triumphant Bracers of the Monkey (15679, suffix 611) | 183.9 |  |  |  | 183.9 | 183.9 | 186.0 | 148.3 | 162.3 | top |  |
| 12 | Time-Forgotten Bindings (287041) | 180.9 |  |  |  | 180.9 | 180.9 | 156.6 | 170.4 | 164.6 | top |  |
| 13 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 173.3 |  |  |  | 173.3 | 173.3 | 180.5 | 149.5 | 165.0 | top |  |
| 14 | Shadowcraft Bracers (16710) | 170.0 |  |  | 9.5 | 179.6 | 179.6 | 180.4 | 137.8 | 161.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Mercurial Bracers of the Monkey (10156, suffix 610) | 176.5 |  |  |  | 176.5 | 176.5 | 178.7 | 143.4 | 155.7 | top |  |
| 15 | Mercurial Bracers of the Monkey (10156, suffix 609) | 176.9 |  |  |  | 176.9 | 176.9 | 178.9 | 141.7 | 155.7 | top |  |
| 16 | Yeti Hide Bracers (19113) | 176.4 |  |  |  | 176.4 | 176.4 | 178.5 | 149.2 | 161.3 | top |  |
| 17 | Magnificent Bracers of the Monkey (15668, suffix 609) | 175.3 |  |  |  | 175.3 | 175.3 | 177.3 | 140.4 | 154.5 | top |  |
| 17 | Magnificent Bracers of the Monkey (15668, suffix 610) | 174.9 |  |  |  | 174.9 | 174.9 | 177.0 | 142.1 | 154.5 | top |  |
| 18 | Demon Howl Wristguards (18394) | 172.2 |  |  |  | 172.2 | 172.2 | 175.8 | 157.2 | 154.2 | top |  |
| 19 | Lordly Armguards (13135) | 168.2 |  |  |  | 168.2 | 168.2 | 171.1 | 142.2 | 148.9 | top |  |
| 20 | Engraved Bracers of the Monkey (10229, suffix 608) | 166.8 |  |  |  | 166.8 | 166.8 | 168.7 | 134.5 | 147.0 | top |  |
| 21 | Impenetrable Bindings of the Monkey (15659, suffix 608) | 166.0 |  |  |  | 166.0 | 166.0 | 167.9 | 133.9 | 146.4 | top |  |
| 22 | Wristguards of Renown (22204) | 165.6 |  |  |  | 165.6 | 165.6 | 167.3 | 135.1 | 150.6 | top |  |
| 23 | Bands of The Five Thunders (227017) | 152.8 |  |  | 8.6 | 161.5 | 161.5 | 165.6 | 151.2 | 145.2 | top, current |  |
| 29 | Bindings of The Five Thunders (227001) | 147.0 |  |  | 8.6 | 155.6 | 155.6 | 155.0 | 139.2 | 137.1 | set partner |  |
| 30 | Blackmist Armguards (12966) | 155.4 |  |  |  | 155.4 | 155.4 | 130.5 | 150.4 | 146.2 | top |  |
| 44 | Bracers of The Five Thunders (227009) | 129.9 |  |  | 8.6 | 138.6 | 138.6 | 141.8 | 128.1 | 122.1 | set partner |  |
| 51 | Bindings of Elements (16671) | 124.9 |  |  | 11.2 | 136.1 | 136.1 | 130.8 | 127.8 | 121.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Dreadmist Bracers (16703) | 90.1 |  |  | 11.2 | 101.3 | 101.3 | 103.2 | 99.6 | 95.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Magister's Bindings (16683) | 71.7 |  |  | 11.2 | 82.9 | 82.9 | 81.6 | 78.5 | 77.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Devout Bracers (16697) | 68.6 |  |  | 11.2 | 79.8 | 79.8 | 81.2 | 77.9 | 74.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Wildheart Bracers (16714) | 49.6 |  |  | 15.4 | 65.0 | 65.0 | 66.9 | 65.6 | 59.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (37 of 1737 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mourning Handguards (279257) | 364.0 |  |  |  | 364.0 | 364.0 | 368.4 | 297.3 | 323.3 | top, current | yes |
| 2 | Raider Gloves (272099) | 329.7 |  |  |  | 329.7 | 329.7 | 331.9 | 254.8 | 298.0 | top |  |
| 3 | Gauntlets of Deftness (22410) | 313.0 |  |  |  | 313.0 | 313.0 | 316.8 | 246.2 | 272.2 | top, guide |  |
| 4 | Albinofur Grips (280026) | 281.0 |  | 16.9 |  | 297.9 | 297.9 | 301.7 | 249.7 | 265.3 | top |  |
| 5 | Desertstalkers's Gauntlets (20713) | 297.6 |  |  |  | 297.6 | 297.6 | 301.4 | 244.1 | 263.4 | top |  |
| 6 | Voone's Vice Grips (13963) | 298.6 |  |  |  | 298.6 | 298.6 | 261.3 | 263.8 | 270.4 | top, guide |  |
| 7 | Quickdraw Gloves (18377) | 281.6 |  |  |  | 281.6 | 281.6 | 282.8 | 213.7 | 258.8 | top |  |
| 8 | Raider Gloves (272100) | 277.9 |  |  |  | 277.9 | 277.9 | 279.8 | 214.2 | 250.9 | top |  |
| 9 | Scalegut Clenchers (275616) | 275.1 |  |  |  | 275.1 | 275.1 | 278.1 | 229.3 | 244.1 | top, guide |  |
| 10 | Raider Handguards (272101) | 268.1 |  |  |  | 268.1 | 268.1 | 275.4 | 247.1 | 233.4 | top |  |
| 11 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 266.6 |  |  |  | 266.6 | 266.6 | 269.7 | 214.0 | 235.2 | top |  |
| 11 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 266.2 |  |  |  | 266.2 | 266.2 | 269.4 | 215.7 | 235.2 | top |  |
| 12 | Beaststalker's Gloves (16676) | 248.0 |  |  | 9.5 | 257.6 | 257.6 | 260.8 | 210.7 | 227.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Masterwork Gauntlets of the Monkey (10268, suffix 621) | 255.0 |  |  |  | 255.0 | 255.0 | 258.1 | 204.9 | 224.2 | top |  |
| 13 | Masterwork Gauntlets of the Monkey (10268, suffix 622) | 254.6 |  |  |  | 254.6 | 254.6 | 257.8 | 206.5 | 224.2 | top |  |
| 14 | Triumphant Gauntlets of the Monkey (15682, suffix 622) | 254.6 |  |  |  | 254.6 | 254.6 | 257.8 | 206.5 | 224.2 | top |  |
| 14 | Triumphant Gauntlets of the Monkey (15682, suffix 621) | 255.0 |  |  |  | 255.0 | 255.0 | 258.1 | 204.9 | 224.2 | top |  |
| 15 | Mercurial Gauntlets of the Monkey (10161, suffix 621) | 252.7 |  |  |  | 252.7 | 252.7 | 255.7 | 202.9 | 222.4 | top |  |
| 15 | Mercurial Gauntlets of the Monkey (10161, suffix 622) | 252.3 |  |  |  | 252.3 | 252.3 | 255.4 | 204.6 | 222.4 | top |  |
| 16 | Molten Fists (11814) | 245.6 |  |  |  | 245.6 | 245.6 | 255.1 | 215.7 | 224.9 | top |  |
| 17 | Plaguebat Fur Gloves (18744) | 251.2 |  |  |  | 251.2 | 251.2 | 251.9 | 196.0 | 229.1 | top |  |
| 18 | Savage Gladiator Grips (11730) | 244.1 |  |  |  | 244.1 | 244.1 | 248.2 | 209.5 | 216.9 | top, unvalued: set not in the sim |  |
| 19 | Magnificent Gauntlets of the Monkey (15672, suffix 620) | 244.9 |  |  |  | 244.9 | 244.9 | 247.9 | 197.7 | 215.6 | top |  |
| 20 | Engraved Gauntlets of the Monkey (10232, suffix 620) | 242.6 |  |  |  | 242.6 | 242.6 | 245.5 | 195.7 | 213.7 | top |  |
| 21 | Skyfury Gauntlets (20133) | 242.1 |  |  |  | 242.1 | 242.1 | 221.7 | 233.2 | 220.4 | top, current |  |
| 23 | Gauntlets of The Five Thunders (227006) | 225.3 |  |  | 8.6 | 234.0 | 234.0 | 211.6 | 223.6 | 212.2 | top |  |
| 27 | Raider Handguards (272102) | 220.7 |  |  |  | 220.7 | 220.7 | 226.8 | 203.0 | 191.7 | top |  |
| 33 | Shadowcraft Gloves (16712) | 203.6 |  |  | 9.5 | 213.2 | 213.2 | 215.1 | 171.0 | 192.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Fists of The Five Thunders (227022) | 192.3 |  |  | 8.6 | 201.0 | 201.0 | 207.9 | 194.9 | 182.5 | set partner |  |
| 41 | Bloodmail Gauntlets (14615) | 186.2 |  |  | 12.4 | 198.6 | 198.6 | 205.2 | 192.6 | 180.3 | set partner |  |
| 71 | Grasp of The Five Thunders (227014) | 168.2 |  |  | 8.6 | 176.9 | 176.9 | 181.1 | 162.6 | 155.0 | set partner |  |
| 77 | Gauntlets of Elements (16672) | 160.1 |  |  | 11.2 | 171.3 | 171.3 | 150.4 | 161.8 | 152.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Wraps (16705) | 148.1 |  |  | 11.2 | 159.4 | 159.4 | 134.1 | 158.3 | 152.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Stormshroud Gloves (21278) | 99.2 |  |  | 1.9 | 101.2 | 101.2 | 77.4 | 104.8 | 94.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 124 | Magister's Gloves (16684) | 88.6 |  |  | 11.2 | 99.8 | 99.8 | 101.9 | 98.4 | 93.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Devout Gloves (16692) | 84.3 |  |  | 11.2 | 95.5 | 95.5 | 97.3 | 92.7 | 88.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Wildheart Gloves (16717) | 53.1 |  |  | 15.4 | 68.5 | 68.5 | 70.2 | 64.1 | 59.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (39 of 1593 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmaw Chain Belt (280067) | 350.0 |  |  |  | 350.0 | 350.0 | 354.1 | 257.6 | 308.8 | top, current | yes |
| 2 | Scalegut Belt (275617) | 274.0 |  |  |  | 274.0 | 274.0 | 276.3 | 223.0 | 243.4 | top, guide |  |
| 3 | Sash of the Grand Hunt (22207) | 268.8 |  |  |  | 268.8 | 268.8 | 272.0 | 218.7 | 238.2 | top |  |
| 4 | Dinosaur Hide Belt (287040) | 267.7 |  |  |  | 267.7 | 267.7 | 271.1 | 221.7 | 238.1 | top |  |
| 5 | Bloodmail Belt (14614) | 245.9 |  |  | 12.4 | 258.3 | 258.3 | 262.1 | 217.6 | 231.1 | top |  |
| 6 | Veilpiercer Girdle (280070) | 257.5 |  |  |  | 257.5 | 257.5 | 256.7 | 196.9 | 238.3 | top |  |
| 7 | Marksman's Girdle (22232) | 257.1 |  |  |  | 257.1 | 257.1 | 231.3 | 197.7 | 226.2 | top |  |
| 8 | Foresight Girdle of the Monkey (13387, suffix 621) | 251.9 |  |  |  | 251.9 | 251.9 | 254.9 | 202.2 | 221.8 | top |  |
| 8 | Foresight Girdle of the Monkey (13387, suffix 622) | 251.5 |  |  |  | 251.5 | 251.5 | 254.6 | 203.9 | 221.8 | top |  |
| 9 | Masterwork Girdle of the Monkey (10269, suffix 621) | 246.0 |  |  |  | 246.0 | 246.0 | 248.8 | 197.3 | 217.2 | top |  |
| 9 | Masterwork Girdle of the Monkey (10269, suffix 622) | 245.6 |  |  |  | 245.6 | 245.6 | 248.5 | 199.0 | 217.2 | top |  |
| 10 | Mercurial Girdle of the Monkey (10154, suffix 621) | 244.9 |  |  |  | 244.9 | 244.9 | 247.6 | 196.4 | 216.3 | top |  |
| 10 | Mercurial Girdle of the Monkey (10154, suffix 622) | 244.5 |  |  |  | 244.5 | 244.5 | 247.3 | 198.0 | 216.3 | top |  |
| 11 | Warpwood Binding (18393) | 242.5 |  |  |  | 242.5 | 242.5 | 247.5 | 205.7 | 216.8 | top, guide |  |
| 12 | Frostwolf Mail Belt (19088) | 241.9 |  |  |  | 241.9 | 241.9 | 245.3 | 201.3 | 214.0 | top, guide |  |
| 13 | Triumphant Girdle of the Monkey (15683, suffix 620) | 237.1 |  |  |  | 237.1 | 237.1 | 239.8 | 191.1 | 209.4 | top |  |
| 14 | Belt of the Trickster (22325) | 238.7 |  |  |  | 238.7 | 238.7 | 239.7 | 178.2 | 213.4 | top |  |
| 15 | Magnificent Belt of the Monkey (15673, suffix 620) | 235.1 |  |  |  | 235.1 | 235.1 | 237.8 | 189.5 | 207.9 | top |  |
| 16 | Vosh'gajin's Strand (13962) | 233.2 |  |  |  | 233.2 | 233.2 | 236.6 | 175.8 | 215.4 | top |  |
| 17 | Frostbite Girdle (14502) | 233.1 |  |  |  | 233.1 | 233.1 | 235.0 | 187.5 | 210.9 | top |  |
| 18 | Girdle of The Five Thunders (227018) | 219.0 |  |  | 8.6 | 227.7 | 227.7 | 205.4 | 218.1 | 207.8 | top |  |
| 19 | Serpentine Sash (13118) | 223.7 |  |  |  | 223.7 | 223.7 | 225.9 | 181.6 | 203.5 | top |  |
| 20 | Engraved Girdle of the Monkey (10233, suffix 617) | 221.2 |  |  |  | 221.2 | 221.2 | 223.8 | 178.4 | 195.1 | top |  |
| 21 | Heavy Scorpid Belt (15082) | 220.0 |  |  |  | 220.0 | 220.0 | 222.6 | 177.4 | 194.2 | top |  |
| 24 | Broodwatcher's Belt (275620) | 212.6 |  |  |  | 212.6 | 212.6 | 216.3 | 193.5 | 190.2 | top |  |
| 25 | Nagmara's Whipping Belt (11866) | 215.9 |  |  |  | 215.9 | 215.9 | 215.9 | 175.0 | 203.1 | top |  |
| 29 | Shadowcraft Belt (16713) | 198.9 |  |  | 9.5 | 208.5 | 208.5 | 210.2 | 167.1 | 189.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Beaststalker's Belt (16680) | 193.9 |  |  | 9.5 | 203.5 | 203.5 | 206.6 | 168.9 | 179.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Defiler's Mail Girdle (20195) | 175.0 |  |  | 21.0 | 196.0 | 196.0 | 202.2 | 192.7 | 178.5 | top |  |
| 38 | Defiler's Chain Girdle (20150) | 174.5 |  |  | 21.0 | 195.5 | 195.5 | 201.6 | 187.2 | 178.3 | top |  |
| 40 | Cord of The Five Thunders (227008) | 185.5 |  |  | 8.6 | 194.2 | 194.2 | 200.9 | 189.4 | 175.9 | top, current |  |
| 42 | Sash of The Five Thunders (227010) | 184.9 |  |  | 8.6 | 193.6 | 193.6 | 198.9 | 183.9 | 173.4 | set partner |  |
| 72 | Defiler's Lizardhide Girdle (20171) | 137.3 |  |  | 21.0 | 158.3 | 158.3 | 163.6 | 159.0 | 145.8 | set partner |  |
| 75 | Defiler's Leather Girdle (20190) | 136.7 |  |  | 21.0 | 157.7 | 157.7 | 163.0 | 153.5 | 145.6 | set partner |  |
| 78 | Cord of Elements (16673) | 145.8 |  |  | 11.2 | 157.0 | 157.0 | 158.2 | 144.2 | 138.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Wildheart Belt (16716) | 111.6 |  |  | 15.4 | 127.0 | 127.0 | 129.8 | 123.7 | 116.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Dreadmist Belt (16702) | 105.6 |  |  | 11.2 | 116.8 | 116.8 | 117.8 | 113.0 | 109.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Magister's Belt (16685) | 85.4 |  |  | 11.2 | 96.6 | 96.6 | 97.5 | 96.4 | 90.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Devout Belt (16696) | 64.9 |  |  | 11.2 | 76.1 | 76.1 | 78.0 | 78.3 | 71.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (32 of 1976 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 522.7 |  |  |  | 522.7 | 522.7 | 501.7 | 423.4 | 467.3 | top | yes |
| 2 | Outrider's Leather Pants (22740) | 459.7 |  |  |  | 459.7 | 459.7 | 465.7 | 378.8 | 416.5 | top |  |
| 3 | Legguards of the Chromatic Defier (12903) | 458.4 |  |  |  | 458.4 | 458.4 | 465.5 | 364.3 | 408.0 | top, current |  |
| 4 | Warstrife Leggings (11821) | 398.4 |  |  |  | 398.4 | 398.4 | 401.4 | 306.4 | 365.2 | top |  |
| 5 | Tristam Legguards (12964) | 381.2 |  |  |  | 381.2 | 381.2 | 389.4 | 301.9 | 335.5 | top, guide |  |
| 6 | Leggings of Destruction (18524) | 377.3 |  |  |  | 377.3 | 377.3 | 385.1 | 329.2 | 337.5 | top, guide |  |
| 7 | Savage Gladiator Leggings (11728) | 363.9 |  |  |  | 363.9 | 363.9 | 368.9 | 297.8 | 322.3 | top, unvalued: set not in the sim |  |
| 8 | Masterwork Legplates of the Monkey (10273, suffix 638) | 360.0 |  |  |  | 360.0 | 360.0 | 364.4 | 290.6 | 316.7 | top |  |
| 9 | Outrider's Lizardhide Pants (22741) | 356.3 |  |  |  | 356.3 | 356.3 | 363.5 | 317.9 | 323.1 | top |  |
| 10 | Beaststalker's Pants (16678) | 346.0 |  |  | 9.5 | 355.6 | 355.6 | 359.5 | 275.7 | 310.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Plaguehound Leggings (18736) | 352.9 |  |  |  | 352.9 | 352.9 | 327.0 | 273.3 | 318.0 | top |  |
| 12 | Mercurial Legguards of the Monkey (10162, suffix 635) | 345.7 |  |  |  | 345.7 | 345.7 | 350.0 | 279.1 | 303.6 | top |  |
| 13 | Triumphant Legplates of the Monkey (15685, suffix 635) | 345.7 |  |  |  | 345.7 | 345.7 | 350.0 | 279.1 | 303.6 | top |  |
| 14 | Leggings of Freedom and Sorrow (270115) | 347.9 |  |  |  | 347.9 | 347.9 | 348.1 | 268.2 | 318.9 | top |  |
| 15 | Bloodmail Legguards (14612) | 329.3 |  |  | 12.4 | 341.7 | 341.7 | 347.8 | 294.4 | 303.9 | top |  |
| 16 | Magnificent Leggings of the Monkey (15676, suffix 635) | 342.1 |  |  |  | 342.1 | 342.1 | 346.4 | 276.2 | 300.8 | top |  |
| 17 | Outrider's Mail Leggings (22676) | 327.5 |  |  |  | 327.5 | 327.5 | 337.4 | 312.9 | 294.5 | top |  |
| 18 | Impenetrable Legguards of the Monkey (15665, suffix 632) | 327.8 |  |  |  | 327.8 | 327.8 | 331.9 | 264.7 | 287.7 | top |  |
| 19 | Engraved Leggings of the Monkey (10236, suffix 632) | 326.2 |  |  |  | 326.2 | 326.2 | 330.3 | 263.4 | 286.5 | top |  |
| 20 | Spearfisher's Waders (287031) | 317.1 |  |  |  | 317.1 | 317.1 | 321.9 | 233.7 | 272.6 | top |  |
| 21 | Shadowcraft Pants (16709) | 309.7 |  |  | 9.5 | 319.2 | 319.2 | 321.1 | 246.6 | 285.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Silvermoon Leggings (18378) | 305.0 |  |  |  | 305.0 | 305.0 | 308.7 | 265.9 | 267.8 | top |  |
| 30 | Legplates of The Five Thunders (227020) | 282.1 |  |  | 8.6 | 290.7 | 290.7 | 298.5 | 271.1 | 258.6 | top |  |
| 34 | Kilt of The Five Thunders (227005) | 285.5 |  |  | 8.6 | 294.1 | 294.1 | 273.7 | 276.4 | 262.0 | top, current |  |
| 50 | Leggings of The Five Thunders (227012) | 251.6 |  |  | 8.6 | 260.3 | 260.3 | 266.6 | 238.7 | 227.2 | set partner |  |
| 61 | Defias Enforcer's Legguards (276746) | 254.0 |  |  |  | 254.0 | 254.0 | 237.1 | 212.6 | 240.6 | unvalued: set not in the sim |  |
| 86 | Kilt of Elements (16668) | 202.6 |  |  | 11.2 | 213.8 | 213.8 | 216.5 | 191.0 | 183.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Wildheart Kilt (16719) | 178.8 |  |  | 15.4 | 194.3 | 194.3 | 198.7 | 185.6 | 178.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Stormshroud Pants (15057) | 171.9 |  |  | 1.9 | 173.8 | 173.8 | 181.0 | 143.9 | 157.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 114 | Magister's Leggings (16687) | 159.3 |  |  | 11.2 | 170.5 | 170.5 | 148.7 | 169.5 | 161.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Dreadmist Leggings (16699) | 146.0 |  |  | 11.2 | 157.2 | 157.2 | 160.4 | 152.1 | 146.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Devout Skirt (16694) | 126.4 |  |  | 11.2 | 137.6 | 137.6 | 140.3 | 133.6 | 127.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (37 of 1647 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defiler's Chain Greaves (20154) | 304.9 |  |  | 21.0 | 325.9 | 325.9 | 330.0 | 272.2 | 290.0 | top, current | yes |
| 2 | Defiler's Mail Greaves (20199) | 304.9 |  |  | 21.0 | 325.9 | 325.9 | 330.0 | 272.2 | 290.0 | top |  |
| 3 | Ash Covered Boots (18716) | 325.8 |  |  |  | 325.8 | 325.8 | 328.2 | 237.5 | 293.5 | top |  |
| 4 | Drudge Boots (21532) | 312.6 |  |  |  | 312.6 | 312.6 | 313.2 | 254.8 | 282.9 | top |  |
| 5 | Beaststalker's Boots (16675) | 290.8 |  |  | 9.5 | 300.3 | 300.3 | 303.2 | 233.8 | 263.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Timmy's Galoshes (13402) | 291.1 |  |  |  | 291.1 | 291.1 | 294.7 | 233.1 | 255.5 | top, guide |  |
| 7 | Flame Walkers (18047) | 276.6 |  |  |  | 276.6 | 276.6 | 292.4 | 234.2 | 255.7 | top |  |
| 8 | Octoclaw Chain Boots (280017) | 283.8 |  |  |  | 283.8 | 283.8 | 288.4 | 241.4 | 250.7 | top |  |
| 9 | Swiftdart Battleboots (13284) | 281.4 |  |  |  | 281.4 | 281.4 | 284.9 | 226.3 | 247.2 | top, guide |  |
| 10 | Savage Gladiator Greaves (11731) | 279.4 |  |  |  | 279.4 | 279.4 | 283.1 | 225.9 | 246.6 | top, guide: set not in the sim |  |
| 11 | Bloodmail Boots (14616) | 268.8 |  |  | 12.4 | 281.2 | 281.2 | 258.3 | 250.6 | 253.4 | top |  |
| 12 | Defiler's Leather Boots (20186) | 255.9 |  |  | 21.0 | 276.9 | 276.9 | 280.2 | 232.7 | 249.5 | top |  |
| 13 | Windreaver Greaves (13967) | 271.9 |  |  |  | 271.9 | 271.9 | 247.0 | 213.4 | 238.0 | top |  |
| 14 | Masterwork Boots of the Monkey (10270, suffix 621) | 263.3 |  |  |  | 263.3 | 263.3 | 266.6 | 211.7 | 230.7 | top |  |
| 14 | Masterwork Boots of the Monkey (10270, suffix 622) | 262.9 |  |  |  | 262.9 | 262.9 | 266.3 | 213.4 | 230.7 | top |  |
| 15 | Triumphant Sabatons of the Monkey (15678, suffix 621) | 263.3 |  |  |  | 263.3 | 263.3 | 266.6 | 211.7 | 230.7 | top |  |
| 15 | Triumphant Sabatons of the Monkey (15678, suffix 622) | 262.9 |  |  |  | 262.9 | 262.9 | 266.3 | 213.4 | 230.7 | top |  |
| 16 | Mercurial Greaves of the Monkey (10155, suffix 621) | 260.9 |  |  |  | 260.9 | 260.9 | 264.1 | 209.7 | 228.8 | top |  |
| 16 | Mercurial Greaves of the Monkey (10155, suffix 622) | 260.5 |  |  |  | 260.5 | 260.5 | 263.9 | 211.4 | 228.8 | top |  |
| 17 | Wind Dancer Boots (13260) | 259.7 |  |  |  | 259.7 | 259.7 | 263.4 | 179.1 | 221.0 | top |  |
| 18 | Defiler's Lizardhide Boots (20167) | 236.5 |  |  | 21.0 | 257.5 | 257.5 | 261.4 | 225.4 | 233.0 | top |  |
| 19 | Shadowcraft Boots (16711) | 251.1 |  |  | 9.5 | 260.7 | 260.7 | 253.8 | 202.4 | 234.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Dawn Treaders (19052) | 257.1 |  |  |  | 257.1 | 257.1 | 259.9 | 212.4 | 233.9 | top |  |
| 21 | Boots of Ferocity (22472) | 255.4 |  |  |  | 255.4 | 255.4 | 256.4 | 202.6 | 235.4 | top |  |
| 22 | Magnificent Greaves of the Monkey (15674, suffix 620) | 252.8 |  |  |  | 252.8 | 252.8 | 256.0 | 204.2 | 221.7 | top |  |
| 30 | Heavy Timbermaw Boots (19048) | 235.3 |  |  |  | 235.3 | 235.3 | 240.4 | 213.7 | 209.0 | top |  |
| 33 | Treads of The Five Thunders (227023) | 219.1 |  |  | 8.6 | 227.7 | 227.7 | 233.7 | 211.1 | 202.3 | top |  |
| 41 | Slippers of The Five Thunders (227007) | 212.8 |  |  | 8.6 | 221.4 | 221.4 | 227.3 | 205.5 | 195.3 | set partner |  |
| 60 | Greaves of Withering Despair (22240) | 206.8 |  |  |  | 206.8 | 206.8 | 184.0 | 196.2 | 186.0 | current |  |
| 65 | Greaves of The Five Thunders (227015) | 191.3 |  |  | 8.6 | 199.9 | 199.9 | 204.7 | 183.1 | 174.1 | set partner |  |
| 80 | Boots of Elements (16670) | 166.4 |  |  | 11.2 | 177.6 | 177.6 | 180.7 | 140.3 | 150.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Dreadmist Sandals (16704) | 142.6 |  |  | 11.2 | 153.8 | 153.8 | 156.7 | 147.3 | 144.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Defias Enforcer's Prowlers (287021) | 152.1 |  |  |  | 152.1 | 152.1 | 155.3 | 141.3 | 139.5 | unvalued: set not in the sim |  |
| 117 | Wildheart Boots (16715) | 119.1 |  |  | 15.4 | 134.5 | 134.5 | 137.2 | 126.8 | 122.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | Devout Sandals (16691) | 91.5 |  |  | 11.2 | 102.7 | 102.7 | 104.6 | 99.2 | 95.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Stormcloth Boots (10039) | 100.9 |  |  |  | 100.9 | 100.9 | 103.3 | 95.0 | 93.9 | unvalued: set not in the sim |  |
| 142 | Magister's Boots (16682) | 86.7 |  |  | 11.2 | 97.9 | 97.9 | 100.2 | 96.4 | 91.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (33 of 976 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Vigilance (275984) | 210.4 |  |  |  | 210.4 | 210.4 | 185.8 | 181.8 | 193.1 | top, guide | yes |
| 2 | Watcher's Signet of Vigilance (275980) | 198.0 |  |  |  | 198.0 | 198.0 | 173.2 | 169.9 | 181.2 | top, current |  |
| 3 | Cutthroat's Signet (272408) | 181.7 |  |  |  | 181.7 | 181.7 | 154.5 | 149.9 | 170.8 | top, guide |  |
| 4 | Tracker's Signet of Vigilance (275975) | 176.0 |  |  |  | 176.0 | 176.0 | 151.3 | 152.0 | 160.0 | top, current |  |
| 5 | Drakeclaw Band of Eluding (10795, suffix 1769) | 175.7 |  |  |  | 175.7 | 175.7 | 175.5 | 106.9 | 160.1 | top | yes |
| 5 | Drakeclaw Band of the Monkey (10795, suffix 610) | 159.7 |  |  |  | 159.7 | 159.7 | 159.0 | 121.7 | 150.2 | top |  |
| 6 | Myrmidon's Signet (2246) | 162.1 |  |  |  | 162.1 | 162.1 | 163.8 | 141.7 | 153.7 | top, guide |  |
| 7 | Ring of Awareness (272409) | 156.3 |  |  |  | 156.3 | 156.3 | 154.9 | 122.3 | 152.2 | top |  |
| 8 | Ezra's Seal of Authenticity (276396) | 154.2 |  |  |  | 154.2 | 154.2 | 155.4 | 122.9 | 146.3 | top |  |
| 9 | Innervating Band (18701) | 154.6 |  |  |  | 154.6 | 154.6 | 154.7 | 116.9 | 142.2 | top |  |
| 10 | Band of the Steadfast Hero (22331) | 148.4 |  |  |  | 148.4 | 148.4 | 147.8 | 120.9 | 144.2 | top |  |
| 11 | Prismatic Band of Eluding (12017, suffix 1773) | 143.8 |  |  |  | 143.8 | 143.8 | 144.8 | 86.8 | 128.5 | top |  |
| 12 | Band of Flesh (13373) | 140.4 |  |  |  | 140.4 | 140.4 | 142.4 | 126.7 | 131.1 | top |  |
| 13 | Initiate's Signet of Vigilance (275971) | 141.6 |  |  |  | 141.6 | 141.6 | 116.9 | 122.2 | 126.8 | top |  |
| 14 | Opal Ring of the Monkey (11980, suffix 614) | 140.6 |  |  |  | 140.6 | 140.6 | 141.1 | 111.8 | 130.4 | top |  |
| 15 | Warden's Signet of Ferocity (275981) | 141.0 |  |  |  | 141.0 | 141.0 | 115.6 | 141.0 | 138.6 | top |  |
| 16 | Naglering (11669) | 133.5 | 5.4 |  |  | 138.9 | 138.9 | 139.0 | 114.6 | 130.0 | top |  |
| 17 | Jungle Ring of Eluding (12016, suffix 1770) | 137.2 |  |  |  | 137.2 | 137.2 | 138.2 | 82.5 | 122.6 | top |  |
| 18 | Legionnaire's Band (19510) | 133.7 |  |  |  | 133.7 | 133.7 | 134.5 | 106.4 | 125.1 | top |  |
| 19 | Watcher's Signet of Ferocity (275976) | 133.1 |  |  |  | 133.1 | 133.1 | 107.6 | 133.3 | 130.9 | top |  |
| 20 | Don Julio's Band (19325) | 124.4 |  |  |  | 124.4 | 124.4 | 100.4 | 132.7 | 125.2 | top |  |
| 21 | Dark Iron Ring of Eluding (11945, suffix 1766) | 130.6 |  |  |  | 130.6 | 130.6 | 131.7 | 78.3 | 116.6 | top |  |
| 22 | Arctic Ring of Eluding (12014, suffix 1766) | 130.6 |  |  |  | 130.6 | 130.6 | 131.7 | 78.3 | 116.6 | top |  |
| 23 | Swamp Ring of Eluding (12015, suffix 1767) | 130.6 |  |  |  | 130.6 | 130.6 | 131.7 | 78.3 | 116.6 | top |  |
| 24 | Magma Forged Band (22255) | 129.2 |  |  |  | 129.2 | 129.2 | 129.7 | 99.6 | 119.9 | top |  |
| 25 | Ring of Demonic Potency (18315) | 129.3 |  |  |  | 129.3 | 129.3 | 128.1 | 101.8 | 125.0 | top |  |
| 26 | Ouroboros Ring (260216) | 126.5 |  |  |  | 126.5 | 126.5 | 129.1 | 116.8 | 115.0 | top |  |
| 31 | Tracker's Signet of Ferocity (275972) | 118.2 |  |  |  | 118.2 | 118.2 | 92.3 | 118.8 | 116.3 | top |  |
| 42 | Venomvessel Ring (280015) | 111.6 |  |  |  | 111.6 | 111.6 | 82.6 | 112.0 | 109.2 | top |  |
| 53 | Watcher's Signet of Brilliance (275977) | 93.3 |  |  |  | 93.3 | 93.3 | 97.0 | 98.0 | 93.0 | current |  |
| 91 | Channeler's Ring (272406) | 61.0 |  |  |  | 61.0 | 61.0 | 34.9 | 68.8 | 61.7 | current |  |
| 120 | Signet of the Soulless Rider (284102) | 33.2 |  |  |  | 33.2 | 33.2 | 20.2 | 35.5 | 34.4 | unvalued: set not in the sim |  |
| 140 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (52 of 103 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Frostwolf Insignia Rank 6 (17909) | 169.0 |  |  |  | 169.0 | 169.0 | 171.7 | 97.2 | 150.3 | top, guide: unmodelled use | yes |
| 2 | Flamebreak Talisman (280071) | 30.0 | 89.3 |  |  | 119.3 | 119.3 | 129.4 | 131.3 | 131.3 | top | yes |
| 3 | Defender's Grip Stabilizer (272440) | 125.0 |  |  |  | 125.0 | 125.0 | 121.2 | 79.2 | 122.1 | top, current |  |
| 4 | Adaptive Combat Assistant (272437) | 24.2 | 85.0 |  |  | 109.2 | 109.2 | 83.0 | 114.2 | 97.4 | top, current |  |
| 5 | Darkmoon Card: Heroism (19287) | 0.0 | 111.2 |  |  | 111.2 | 111.2 | 111.2 | 111.2 | 111.2 | top |  |
| 6 | Chained Essence of Eranikus (10455) | 0.0 | 100.2 |  |  | 100.2 | 100.2 | 100.2 | 100.2 | 100.2 | top, current |  |
| 7 | Smotts' Compass (4130) | 84.5 |  |  |  | 84.5 | 84.5 | 85.8 | 48.6 | 75.2 | top |  |
| 8 | Mark of Tyranny (13966) | 84.5 |  |  |  | 84.5 | 84.5 | 85.8 | 48.6 | 75.2 | top, guide |  |
| 9 | Frostwolf Insignia Rank 3 (17906) | 84.5 |  |  |  | 84.5 | 84.5 | 85.8 | 48.6 | 75.2 | top, unvalued: unmodelled use |  |
| 10 | Frostwolf Insignia Rank 4 (17907) | 84.5 |  |  |  | 84.5 | 84.5 | 85.8 | 48.6 | 75.2 | top, unvalued: unmodelled use |  |
| 11 | Frostwolf Insignia Rank 5 (17908) | 84.5 |  |  |  | 84.5 | 84.5 | 85.8 | 48.6 | 75.2 | top, unvalued: unmodelled use |  |
| 12 | Arena Grand Master (19024) | 84.5 |  |  |  | 84.5 | 84.5 | 85.8 | 48.6 | 75.2 | top, unvalued: unmodelled use |  |
| 13 | Eye of the Beast (13968) | 16.7 | 54.4 |  |  | 71.1 | 71.1 | 73.2 | 78.6 | 73.6 | top |  |
| 14 | The Lion Horn of Stormwind (14557) | 76.9 |  |  |  | 76.9 | 76.9 | 74.6 | 48.7 | 75.1 | top |  |
| 15 | Defiler's Talisman (20072) | 74.3 |  |  |  | 74.3 | 74.3 | 75.3 | 71.0 | 71.1 | top, unvalued: unmodelled use |  |
| 16 | Blackhand's Breadth (13965) | 16.7 | 49.9 |  |  | 66.6 | 66.6 | 68.7 | 74.1 | 69.2 | top |  |
| 17 | Shen'dralar Relic (277559) | 69.1 |  |  |  | 69.1 | 69.1 | 73.0 | 70.6 | 71.5 | top |  |
| 18 | Relentless Raider's Seal (272060) | 69.6 |  |  |  | 69.6 | 69.6 | 72.2 | 69.1 | 69.6 | top |  |
| 19 | Golden Banana (270226) | 0.0 | 69.9 |  |  | 69.9 | 69.9 | 69.9 | 69.9 | 69.9 | top |  |
| 20 | Heart of Wyrmthalak (22321) | 23.0 | 32.3 |  |  | 55.3 | 55.3 | 62.9 | 64.4 | 64.4 | top |  |
| 21 | Defiler's Talisman (21115) | 61.9 |  |  |  | 61.9 | 61.9 | 62.8 | 59.2 | 59.3 | top, unvalued: unmodelled use |  |
| 22 | Darkspear Voodoo Seal (272061) | 61.2 |  |  |  | 61.2 | 61.2 | 61.9 | 58.2 | 58.4 | top |  |
| 23 | Scalding Flamehoof (280074) | 58.4 |  |  |  | 58.4 | 58.4 | 58.9 | 49.4 | 55.0 | top |  |
| 25 | Guardian Talisman (1490) | 55.7 |  |  |  | 55.7 | 55.7 | 56.5 | 53.3 | 53.4 | top |  |
| 27 | Hyper-Radiant Flame Reflector (18638) | 31.8 |  |  |  | 31.8 | 31.8 | 42.5 | 44.5 | 44.5 | unvalued: unmodelled use |  |
| 39 | Cannonball Runner (13382) | 19.9 |  |  |  | 19.9 | 19.9 | 6.3 | 21.6 | 20.2 | unvalued: unmodelled use |  |
| 52 | Vigilance Charm (18370) | 9.7 |  |  |  | 9.7 | 9.7 | 10.2 | 10.4 | 10.4 | guide |  |
| 58 | Heart of Noxxion (17744) | 1.8 |  |  |  | 1.8 | 1.8 | 0.0 | 0.0 | 1.4 | unvalued: unmodelled use |  |
| 60 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (34 of 582 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 609.1 |  |  | 609.1 | 609.1 | 609.1 | 609.1 | 609.1 | top, current | yes |
| 2 | Greenhammer (279261) | 166.9 |  | 137.4 |  | 304.4 | 304.4 | 277.8 | 285.5 | 296.4 | top, guide |  |
| 3 | Bagh Nakh (250618) | 116.6 |  | 146.3 |  | 263.0 | 263.0 | 262.8 | 231.1 | 253.0 | top |  |
| 4 | Hurley's Tankard (18044) | 107.2 |  | 143.3 |  | 250.4 | 250.4 | 251.2 | 235.3 | 243.9 | top |  |
| 5 | Well Balanced Axe (18347) | 128.2 |  | 116.2 |  | 244.5 | 244.5 | 244.8 | 216.1 | 234.7 | top |  |
| 6 | Bone Slicing Hatchet (18737) | 116.6 |  | 124.0 |  | 240.7 | 240.7 | 240.6 | 208.8 | 230.7 | top |  |
| 7 | Darkspear Skirmisher's Bludgeon (272091) | 85.2 |  | 149.5 |  | 234.7 | 234.7 | 236.0 | 231.3 | 231.5 | top |  |
| 8 | Demon's Claw of the Channeler (15240, suffix 990630) | 111.5 |  | 109.9 |  | 221.4 | 221.4 | 225.0 | 218.3 | 217.9 | top |  |
| 9 | Mass of McGowan (13006) | 71.6 |  | 151.6 |  | 223.2 | 223.2 | 224.6 | 221.1 | 221.3 | top |  |
| 10 | Willey's Back Scratcher (22404) | 81.1 |  | 135.6 |  | 216.7 | 216.7 | 218.0 | 213.7 | 213.9 | top |  |
| 11 | Ironfoe (11684) | 0.0 | 68.6 | 149.0 |  | 217.6 | 217.6 | 217.6 | 217.6 | 217.6 | top, guide |  |
| 12 | Hammer of the Vesper (18683) | 82.1 |  | 132.9 |  | 215.0 | 215.0 | 216.4 | 212.2 | 212.4 | top |  |
| 13 | Ribsplitter of the Monkey (12527, suffix 602) | 93.7 |  | 119.2 |  | 212.9 | 212.9 | 213.4 | 194.7 | 206.6 | top |  |
| 14 | Cinderedge Crescent (280029) | 76.2 |  | 134.2 |  | 210.4 | 210.4 | 212.5 | 211.6 | 209.3 | top |  |
| 15 | Felstone Reaver of the Channeler (15239, suffix 990622) | 100.4 |  | 104.5 |  | 204.9 | 204.9 | 208.1 | 202.1 | 201.7 | top |  |
| 16 | Timeworn Mace (18376) | 94.5 |  | 108.9 |  | 203.4 | 203.4 | 205.3 | 197.6 | 196.7 | top |  |
| 17 | Corpse Harvester of the Channeler (15237, suffix 990614) | 96.5 |  | 100.7 |  | 197.3 | 197.3 | 200.3 | 194.5 | 194.2 | top |  |
| 18 | Warlord's Axe of the Channeler (15238, suffix 990622) | 100.4 |  | 94.7 |  | 195.1 | 195.1 | 198.4 | 192.3 | 192.0 | top |  |
| 19 | Mastersmith's Hammer (18048) | 168.6 |  | 26.2 |  | 194.9 | 194.9 | 171.9 | 194.7 | 191.4 | top |  |
| 20 | Hedgecutter (18498) | 73.0 | 7.7 | 110.3 |  | 191.0 | 191.0 | 192.2 | 188.3 | 188.5 | top |  |
| 21 | Grizzle's Skinner (11702) | 84.5 |  | 106.4 |  | 190.8 | 190.8 | 191.5 | 175.6 | 185.8 | top |  |
| 22 | Axe of the Deep Woods (811) | 0.0 | 24.1 | 166.4 |  | 190.5 | 190.5 | 190.5 | 190.5 | 190.5 | top |  |
| 33 | Fist of Stone (17733) | 67.9 |  | 113.0 |  | 180.9 | 180.9 | 181.8 | 177.8 | 177.9 | unvalued: unmodelled chance on hit |  |
| 49 | Hand of Edward the Odd (2243) | 99.5 | 2.3 | 57.1 |  | 158.9 | 158.9 | 163.9 | 162.0 | 157.4 | guide |  |
| 66 | Annihilator (12798) | 5.9 |  | 135.8 |  | 141.7 | 141.7 | 142.0 | 142.0 | 142.0 | current |  |
| 67 | Demonfork (12621) | 0.0 |  | 141.1 |  | 141.1 | 141.1 | 141.1 | 141.1 | 141.1 | unvalued: unmodelled chance on hit |  |
| 82 | Masterwork Stormhammer (12794) | 0.0 | 9.3 | 117.3 |  | 126.6 | 126.6 | 126.6 | 126.6 | 126.6 | guide |  |
| 85 | Hurd Smasher (13198) | 0.0 |  | 123.1 |  | 123.1 | 123.1 | 123.1 | 123.1 | 123.1 | unvalued: unmodelled chance on hit |  |
| 87 | Serenity (12781) | 0.0 |  | 121.7 |  | 121.7 | 121.7 | 121.7 | 121.7 | 121.7 | unvalued: unmodelled chance on hit |  |
| 89 | Fist of Stone (17943) | 15.7 |  | 104.6 |  | 120.2 | 120.2 | 120.7 | 117.6 | 116.8 | unvalued: unmodelled chance on hit |  |
| 99 | Fist of the Damned (10804) | 19.2 |  | 93.9 |  | 113.1 | 113.1 | 112.5 | 106.1 | 112.7 | unvalued: unmodelled chance on hit |  |
| 141 | Keris of Zul'Serak (12582) | 0.0 | 5.6 | 46.1 |  | 51.7 | 51.7 | 51.7 | 51.7 | 51.7 | guide |  |
| 154 | Enchanted Azsharite Felbane Dagger (10697) | 7.6 |  | 18.0 |  | 25.7 | 25.7 | 26.0 | 26.0 | 26.1 | unvalued: unmodelled use |  |
| 158 | Julie's Dagger (6660) | 0.0 |  | 17.1 |  | 17.1 | 17.1 | 17.1 | 17.1 | 17.1 | unvalued: unmodelled chance on hit |  |

## offhand (40 of 2043 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Evergreen Shield (279262) | 1109.2 |  |  |  | 1109.2 | 1109.2 | 1148.2 | 977.8 | 910.5 | top, top shield, current | yes |
| 2 | The Immovable Object (19321) | 1009.5 |  |  |  | 1009.5 | 1009.5 | 1046.4 | 896.3 | 831.7 | top, top shield |  |
| 3 | Draconian Deflector (12602) | 1012.4 |  |  |  | 1012.4 | 1012.4 | 1045.7 | 864.6 | 842.7 | top, top shield, current |  |
| 4 | Darrowshire Strongguard (14002) | 957.8 |  |  |  | 957.8 | 957.8 | 986.4 | 820.3 | 783.1 | top, top shield |  |
| 5 | Skullflame Shield (1168) | 916.7 | 30.7 |  |  | 947.4 | 947.4 | 985.4 | 831.5 | 774.4 | top, top shield, guide |  |
| 6 | Antique Bulwark (281637) | 952.3 |  |  |  | 952.3 | 952.3 | 979.6 | 812.2 | 788.2 | top, top shield |  |
| 7 | Sacred Protector (16998) | 947.5 |  |  |  | 947.5 | 947.5 | 979.6 | 831.8 | 775.0 | top, top shield |  |
| 8 | Triumphant Shield of the Monkey (15687, suffix 614) | 928.8 |  |  |  | 928.8 | 928.8 | 957.8 | 794.2 | 762.0 | top, top shield |  |
| 9 | Raptorscale Bulwark (280014) | 923.3 |  |  |  | 923.3 | 923.3 | 956.9 | 786.0 | 749.4 | top, top shield |  |
| 10 | Avalanchion's Stony Hide (18673) | 924.1 |  |  |  | 924.1 | 924.1 | 956.4 | 815.8 | 760.3 | top, top shield |  |
| 11 | Draconian Aegis of the Legion (22336) | 919.7 |  |  |  | 919.7 | 919.7 | 952.1 | 801.4 | 746.4 | top |  |
| 12 | Masterwork Shield of the Monkey (10271, suffix 613) | 922.2 |  |  |  | 922.2 | 922.2 | 951.2 | 789.9 | 756.1 | top |  |
| 12 | Masterwork Shield of the Monkey (10271, suffix 612) | 922.6 |  |  |  | 922.6 | 922.6 | 951.5 | 788.2 | 756.1 | top |  |
| 13 | Hyperion Shield of the Monkey (10367, suffix 612) | 922.6 |  |  |  | 922.6 | 922.6 | 951.5 | 788.2 | 756.1 | top |  |
| 13 | Hyperion Shield of the Monkey (10367, suffix 613) | 922.2 |  |  |  | 922.2 | 922.2 | 951.2 | 789.9 | 756.1 | top |  |
| 14 | Exalted Shield of the Monkey (14982, suffix 612) | 922.6 |  |  |  | 922.6 | 922.6 | 951.5 | 788.2 | 756.1 | top |  |
| 14 | Exalted Shield of the Monkey (14982, suffix 613) | 922.2 |  |  |  | 922.2 | 922.2 | 951.2 | 789.9 | 756.1 | top |  |
| 15 | Burrow Barricade (274418) | 919.9 |  |  |  | 919.9 | 919.9 | 950.6 | 802.1 | 750.0 | top |  |
| 16 | Bloodfur Bulwark (280063) | 914.8 |  |  |  | 914.8 | 914.8 | 946.7 | 751.3 | 762.9 | top, top shield |  |
| 17 | Argent Defender (13243) | 913.9 |  |  |  | 913.9 | 913.9 | 945.2 | 796.1 | 742.2 | top |  |
| 18 | Intricately Runed Shield (18696) | 910.1 |  |  |  | 910.1 | 910.1 | 944.3 | 807.2 | 747.0 | top, top shield |  |
| 19 | Husk of Nerub'enkan (13529) | 916.2 |  |  |  | 916.2 | 916.2 | 944.2 | 790.9 | 746.3 | top |  |
| 20 | Crest of Supremacy (10835) | 912.4 |  |  |  | 912.4 | 912.4 | 939.5 | 776.7 | 752.3 | top |  |
| 21 | Mercurial Guard of the Monkey (10158, suffix 613) | 910.5 |  |  |  | 910.5 | 910.5 | 939.0 | 779.4 | 746.5 | top |  |
| 22 | Rattlecage Buckler (14528) | 905.9 |  |  |  | 905.9 | 905.9 | 937.6 | 793.1 | 735.5 | top |  |
| 23 | Observer's Shield (18485) | 928.4 |  |  |  | 928.4 | 928.4 | 932.2 | 821.0 | 761.1 | top, top shield |  |
| 87 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 140.6 |  |  |  | 140.6 | 140.6 | 141.1 | 111.8 | 130.4 | top held |  |
| 88 | Master's Rod of the Monkey (15942, suffix 614) | 140.6 |  |  |  | 140.6 | 140.6 | 141.1 | 111.8 | 130.4 | top held |  |
| 89 | Eternal Rod of the Monkey (15989, suffix 614) | 140.6 |  |  |  | 140.6 | 140.6 | 141.1 | 111.8 | 130.4 | top held |  |
| 90 | Elegant Scepter of the Monkey (15940, suffix 611) | 127.8 |  |  |  | 127.8 | 127.8 | 128.3 | 101.6 | 118.5 | top held |  |
| 91 | Bonecaster's Star of the Monkey (15986, suffix 611) | 127.8 |  |  |  | 127.8 | 127.8 | 128.3 | 101.6 | 118.5 | top held |  |
| 92 | Astral Orb of the Monkey (15987, suffix 611) | 127.8 |  |  |  | 127.8 | 127.8 | 128.3 | 101.6 | 118.5 | top held |  |
| 93 | Resplendent Orb of the Monkey (15988, suffix 611) | 127.8 |  |  |  | 127.8 | 127.8 | 128.3 | 101.6 | 118.5 | top held |  |
| 94 | Tome of the Darkspear Prophecy (272087) | 119.3 |  |  |  | 119.3 | 119.3 | 121.5 | 116.8 | 114.8 | top held |  |
| 95 | Tome of Knowledge (13385) | 117.1 |  |  |  | 117.1 | 117.1 | 118.2 | 99.2 | 110.4 | top held |  |
| 96 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 115.1 |  |  |  | 115.1 | 115.1 | 115.4 | 91.4 | 106.7 | top held |  |
| 105 | Brightly Glowing Stone (18523) | 99.0 |  |  |  | 99.0 | 99.0 | 100.6 | 95.0 | 95.1 | top held |  |
| 116 | Book of the Dead (13353) | 62.4 |  |  |  | 62.4 | 62.4 | 63.6 | 64.8 | 60.5 | unvalued: unmodelled use |  |
| 117 | Furbolg Medicine Pouch (16768) | 61.9 |  |  |  | 61.9 | 61.9 | 62.8 | 59.2 | 59.3 | unvalued: unmodelled use |  |
| 152 | Lapidis Tankard of Tidesippe (4696) | -95.1 |  |  |  | -95.1 | -95.1 | -94.3 | -58.6 | -85.1 | unvalued: unmodelled use |  |

## ranged (7 of 7 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 15.4 |  |  | 15.4 | 15.4 | 15.4 | 15.4 | 15.4 | top, current | yes |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, current |  |
| 7 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

