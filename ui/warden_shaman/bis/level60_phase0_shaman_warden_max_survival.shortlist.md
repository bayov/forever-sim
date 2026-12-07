# Shortlist: shaman_warden_max_survival

Made 2026-12-07 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `7e0eb182f2fa17bfec1f`, in 3m57s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.0% (below 8% hit), Defense 313.0 (below 440 Defense).

Final set: hit 7.0% (below 8% hit), Defense 313.0 (below 440 Defense).

Weights per point (the six largest):

- current: Parry 79.1331, Dodge 75.7820, Expertise 57.7637, Hit 28.0593, Crit 10.6301, Defense 8.7108
- below 8% hit: Parry 80.5397, Dodge 68.8484, Expertise 62.3362, Hit 61.3380, Defense 10.5941, Crit 9.6520
- above 8% hit: Parry 73.1464, Dodge 65.6723, Expertise 44.5701, Crit 14.4338, Hit 12.8711, Defense 8.8809
- below 440 Defense: Parry 91.6328, Dodge 89.3643, Expertise 52.7883, Hit 30.6600, Block 13.4235, Defense 9.4861
- above 440 Defense: Parry 77.7973, Dodge 74.7109, Expertise 42.6287, Hit 29.1436, Crit 12.2849, Block 10.7054

## head (34 of 1903 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Helm of Narv (2245) | 349.2 |  |  |  | 349.2 | 372.7 | 360.1 | 382.3 | 366.8 | top, current | yes |
| 2 | Outlaw's Collar (279253) | 311.0 |  |  |  | 311.0 | 332.7 | 328.3 | 347.6 | 338.0 | top |  |
| 3 | Beaststalker's Cap (16677) | 292.1 |  |  | 11.3 | 303.4 | 324.2 | 313.4 | 333.6 | 314.4 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Warbear Helm (252485) | 293.5 |  |  |  | 293.5 | 312.6 | 303.4 | 328.1 | 317.9 | top |  |
| 5 | Dinofrill Casque (280019) | 302.2 |  |  |  | 302.2 | 322.1 | 315.2 | 325.1 | 315.4 | top, guide |  |
| 6 | Mask of the Unforgiven (13404) | 232.1 |  |  |  | 232.1 | 314.7 | 208.4 | 238.9 | 241.7 | top |  |
| 7 | Savage Gladiator Helm (11729) | 282.0 |  |  |  | 282.0 | 300.0 | 290.0 | 303.9 | 294.2 | top, guide: set not in the sim |  |
| 8 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 265.0 |  |  |  | 265.0 | 285.1 | 274.2 | 293.7 | 275.3 | top |  |
| 9 | Bone Ring Helm (14539) | 269.7 |  |  |  | 269.7 | 290.6 | 276.6 | 291.1 | 288.7 | top |  |
| 10 | Tattered Leather Hood (18698) | 240.5 |  |  |  | 240.5 | 288.6 | 232.3 | 266.7 | 257.7 | top |  |
| 11 | Masterwork Circlet of the Monkey (10272, suffix 635) | 254.6 |  |  |  | 254.6 | 273.9 | 263.4 | 281.4 | 264.0 | top |  |
| 12 | Backwood Helm (18421) | 260.8 |  |  |  | 260.8 | 278.1 | 273.2 | 281.2 | 268.0 | top, guide |  |
| 13 | Shadowcraft Cap (16707) | 232.4 |  |  | 11.3 | 243.7 | 262.5 | 253.6 | 280.5 | 261.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Mercurial Circlet of the Monkey (10160, suffix 635) | 253.3 |  |  |  | 253.3 | 272.4 | 262.0 | 280.2 | 262.8 | top |  |
| 15 | Shapeshifter's Helm (270117) | 244.8 |  |  |  | 244.8 | 272.8 | 254.1 | 280.1 | 260.4 | top |  |
| 16 | Magnificent Helmet of the Monkey (15670, suffix 635) | 251.9 |  |  |  | 251.9 | 271.0 | 260.7 | 279.0 | 261.6 | top |  |
| 17 | Crown of Tyranny (13359) | 261.4 |  |  |  | 261.4 | 271.5 | 269.1 | 258.6 | 267.4 | top |  |
| 18 | Warstrike Helmet (14814) | 253.8 |  |  |  | 253.8 | 270.0 | 260.6 | 270.5 | 262.3 | top |  |
| 19 | Face of The Five Thunders (227021) | 250.8 |  |  | 10.7 | 261.4 | 268.5 | 268.6 | 254.0 | 262.1 | top |  |
| 20 | Impenetrable Helmet of the Monkey (15664, suffix 632) | 241.6 |  |  |  | 241.6 | 259.8 | 249.9 | 266.8 | 250.2 | top |  |
| 21 | Engraved Helm of the Monkey (10235, suffix 632) | 240.2 |  |  |  | 240.2 | 258.4 | 248.5 | 265.6 | 249.1 | top |  |
| 22 | Heavy Scorpid Helm (15080) | 241.0 |  |  |  | 241.0 | 257.9 | 248.4 | 261.6 | 249.8 | top |  |
| 23 | Fervent Helm of Arcane Resistance (18319, suffix 1320) | 247.5 |  |  |  | 247.5 | 257.1 | 243.5 | 255.8 | 243.1 | top |  |
| 24 | Skyfury Helm (20134) | 248.0 |  |  |  | 248.0 | 255.4 | 256.9 | 238.8 | 250.1 | top |  |
| 33 | Crown of The Five Thunders (227013) | 230.1 |  |  | 10.7 | 240.7 | 248.3 | 247.4 | 231.6 | 239.3 | set partner |  |
| 34 | Coif of The Five Thunders (227002) | 232.5 |  |  | 10.7 | 243.1 | 247.9 | 248.0 | 232.3 | 235.4 | top |  |
| 41 | Defias Enforcer's Mask (287019) | 217.5 |  |  |  | 217.5 | 229.2 | 207.3 | 218.4 | 210.9 | unvalued: set not in the sim |  |
| 42 | Coif of Elements (16667) | 208.4 |  |  | 13.1 | 221.4 | 228.2 | 224.1 | 216.3 | 217.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Mask (16698) | 137.2 |  |  | 13.1 | 150.3 | 154.7 | 153.2 | 155.1 | 157.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Wildheart Cowl (16720) | 129.8 |  |  | 17.3 | 147.1 | 151.1 | 149.1 | 146.9 | 148.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Devout Crown (16693) | 122.3 |  |  | 13.1 | 135.3 | 139.3 | 137.8 | 139.2 | 141.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Magister's Crown (16686) | 115.0 |  |  | 13.1 | 128.0 | 130.7 | 130.2 | 130.4 | 131.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Twilight Cultist Cowl (20408) | 21.5 |  |  |  | 21.5 | 22.4 | 21.5 | 18.9 | 18.7 | unvalued: set not in the sim |  |
| 162 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (34 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talisman of Evasion (13177) | 157.8 |  |  |  | 157.8 | 166.6 | 151.5 | 188.8 | 164.0 | top, guide |  |
| 2 | Horn of Ve'han (275736) | 132.4 |  |  |  | 132.4 | 188.1 | 114.9 | 144.9 | 142.9 | top |  |
| 3 | Amulet of the Darkmoon (19491) | 132.5 |  |  |  | 132.5 | 145.5 | 140.6 | 168.7 | 150.1 | top, current | yes |
| 4 | Verek's Collar (11755) | 144.2 |  |  |  | 144.2 | 144.8 | 135.7 | 164.2 | 149.8 | top, guide |  |
| 5 | Evil Eye Pendant (18381) | 116.8 |  |  |  | 116.8 | 138.2 | 123.2 | 146.2 | 128.2 | top, guide |  |
| 6 | Medallion of Grand Marshal Morris (13091) | 123.8 |  |  |  | 123.8 | 144.7 | 126.5 | 135.2 | 133.4 | top |  |
| 7 | Scout's Medallion (19534) | 108.2 |  |  |  | 108.2 | 119.5 | 114.8 | 137.4 | 122.8 | top |  |
| 8 | Prismatic Pendant of Eluding (12048, suffix 1772) | 109.3 |  |  |  | 109.3 | 107.3 | 102.3 | 137.2 | 113.0 | top |  |
| 8 | Prismatic Pendant of the Defender (12048, suffix 990423) | 103.6 |  |  |  | 103.6 | 114.6 | 106.2 | 112.9 | 113.4 | top |  |
| 9 | Everstaring Abomination Eye (284097) | 95.9 |  |  |  | 95.9 | 133.1 | 82.6 | 105.2 | 105.6 | top |  |
| 10 | Artifact Seeker's Pendant (277202) | 111.5 |  |  |  | 111.5 | 119.7 | 116.4 | 132.2 | 125.9 | top |  |
| 11 | Jungle Necklace of Eluding (12046, suffix 1769) | 105.6 |  |  |  | 105.6 | 103.0 | 98.2 | 131.9 | 108.7 | top |  |
| 11 | Jungle Necklace of the Defender (12046, suffix 990424) | 98.4 |  |  |  | 98.4 | 109.1 | 100.8 | 107.1 | 107.5 | top |  |
| 12 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 101.9 |  |  |  | 101.9 | 98.8 | 94.1 | 126.6 | 104.5 | top |  |
| 13 | Swamp Pendant of Eluding (12045, suffix 1767) | 101.9 |  |  |  | 101.9 | 98.8 | 94.1 | 126.6 | 104.5 | top |  |
| 13 | Swamp Pendant of the Defender (12045, suffix 990244) | 92.2 |  |  |  | 92.2 | 102.6 | 94.4 | 100.4 | 100.7 | top |  |
| 14 | Star of Mystaria (12103) | 79.3 |  |  |  | 79.3 | 124.4 | 60.7 | 86.3 | 85.5 | top |  |
| 15 | Arctic Pendant of Eluding (12044, suffix 1764) | 98.1 |  |  |  | 98.1 | 94.5 | 90.1 | 121.3 | 100.2 | top |  |
| 16 | Mark of Captivity (287024) | 107.5 |  |  |  | 107.5 | 119.9 | 110.0 | 117.4 | 117.7 | top |  |
| 17 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 94.4 |  |  |  | 94.4 | 90.2 | 86.0 | 116.0 | 96.0 | top |  |
| 17 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 92.2 |  |  |  | 92.2 | 102.6 | 94.4 | 100.4 | 100.7 | top |  |
| 18 | Vermilion Necklace of Eluding (12027, suffix 1760) | 94.4 |  |  |  | 94.4 | 90.2 | 86.0 | 116.0 | 96.0 | top |  |
| 18 | Vermilion Necklace of the Defender (12027, suffix 990424) | 98.4 |  |  |  | 98.4 | 109.1 | 100.8 | 107.1 | 107.5 | top |  |
| 19 | Obsidian Pendant of Eluding (12035, suffix 1760) | 94.4 |  |  |  | 94.4 | 90.2 | 86.0 | 116.0 | 96.0 | top |  |
| 19 | Obsidian Pendant of the Defender (12035, suffix 990244) | 92.2 |  |  |  | 92.2 | 102.6 | 94.4 | 100.4 | 100.7 | top |  |
| 20 | Granite Necklace of Eluding (12036, suffix 1760) | 94.4 |  |  |  | 94.4 | 90.2 | 86.0 | 116.0 | 96.0 | top |  |
| 20 | Granite Necklace of the Defender (12036, suffix 990424) | 98.4 |  |  |  | 98.4 | 109.1 | 100.8 | 107.1 | 107.5 | top |  |
| 21 | Nacreous Shell Necklace (22403) | 81.0 |  |  |  | 81.0 | 115.8 | 67.1 | 87.1 | 86.7 | top |  |
| 22 | Woven Ivy Necklace (19159) | 91.5 |  |  |  | 91.5 | 99.2 | 96.1 | 111.5 | 103.5 | top |  |
| 25 | Marble Necklace of Eluding (12034, suffix 1757) | 90.7 |  |  |  | 90.7 | 85.9 | 81.9 | 110.6 | 91.7 | top |  |
| 26 | Scout's Medallion (19535) | 86.6 |  |  |  | 86.6 | 95.6 | 91.8 | 109.9 | 98.2 | top |  |
| 27 | Beads of Ogre Might (22150) | 74.9 |  |  |  | 74.9 | 109.8 | 60.9 | 81.6 | 81.3 | top |  |
| 29 | Pendant of Celerity (22340) | 65.3 |  |  |  | 65.3 | 104.1 | 53.5 | 83.8 | 71.7 | top |  |
| 64 | Lei of Lilies (1315) | 51.8 |  |  |  | 51.8 | 54.8 | 53.2 | 56.9 | 58.4 | unvalued: unmodelled use |  |

## shoulder (34 of 1614 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defiler's Chain Pauldrons (20158) | 290.6 |  |  | 12.6 | 303.2 | 323.5 | 313.0 | 331.8 | 312.3 | top, current | yes |
| 2 | Darkspear Epaulets (272106) | 280.3 |  |  |  | 280.3 | 302.2 | 295.1 | 312.4 | 290.4 | top, guide |  |
| 3 | Defiler's Leather Shoulders (20194) | 256.7 |  |  | 12.5 | 269.2 | 287.3 | 278.1 | 296.8 | 279.4 | top |  |
| 4 | Defiler's Mail Pauldrons (20203) | 263.1 |  |  | 12.5 | 275.6 | 290.0 | 282.2 | 289.0 | 280.5 | top |  |
| 5 | Defiler's Lizardhide Shoulders (20175) | 245.3 |  |  | 12.5 | 257.9 | 272.3 | 264.9 | 276.0 | 265.1 | top |  |
| 6 | Pauldrons of The Five Thunders (227003) | 212.9 |  |  | 10.7 | 223.6 | 263.4 | 210.6 | 219.9 | 219.1 | top |  |
| 7 | Darkspear Pauldrons (272105) | 224.4 |  |  |  | 224.4 | 244.0 | 239.2 | 263.3 | 241.8 | top |  |
| 8 | Spaulders of The Five Thunders (227019) | 240.2 |  |  | 10.7 | 250.8 | 261.8 | 239.8 | 240.5 | 231.4 | top |  |
| 9 | Stratholme Militia Shoulderguard (18742) | 225.2 |  |  |  | 225.2 | 243.6 | 234.1 | 254.1 | 231.1 | top |  |
| 10 | Beaststalker's Mantle (16679) | 226.8 |  |  | 11.3 | 238.1 | 252.8 | 244.5 | 253.6 | 243.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Savage Gladiator Shoulders (277117) | 208.7 |  |  |  | 208.7 | 250.0 | 196.0 | 209.9 | 210.2 | top, unvalued: set not in the sim |  |
| 12 | Golem Fitted Pauldrons (22212) | 228.1 |  |  |  | 228.1 | 243.7 | 235.1 | 247.5 | 235.3 | top |  |
| 13 | Bone Golem Shoulders (18686) | 222.2 |  |  |  | 222.2 | 238.9 | 230.3 | 246.0 | 226.4 | top, guide |  |
| 14 | Demondash Spaulders (18320) | 221.8 |  |  |  | 221.8 | 237.0 | 228.8 | 241.4 | 227.9 | top |  |
| 15 | Eternity Pauldrons (279255) | 228.0 |  |  |  | 228.0 | 238.7 | 231.3 | 225.8 | 228.0 | top |  |
| 16 | Spaulders of Containment (287022) | 225.0 |  |  |  | 225.0 | 237.1 | 214.2 | 219.0 | 210.5 | top |  |
| 17 | Masterwork Pauldrons of the Monkey (10274, suffix 622) | 207.9 |  |  |  | 207.9 | 222.9 | 214.4 | 225.5 | 212.9 | top |  |
| 18 | Triumphant Shoulder Pads of the Monkey (15686, suffix 622) | 207.9 |  |  |  | 207.9 | 222.9 | 214.4 | 225.5 | 212.9 | top |  |
| 19 | Golden Mantle of the Dawn (19058) | 201.8 |  |  |  | 201.8 | 215.2 | 208.7 | 225.4 | 216.4 | top |  |
| 20 | Shadowcraft Spaulders (16708) | 177.9 |  |  | 11.3 | 189.3 | 212.5 | 195.1 | 224.3 | 201.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Mercurial Pauldrons of the Monkey (10163, suffix 622) | 206.6 |  |  |  | 206.6 | 221.5 | 213.0 | 224.3 | 211.7 | top |  |
| 22 | Heavy Scorpid Shoulders (15081) | 205.2 |  |  |  | 205.2 | 220.1 | 211.7 | 223.1 | 210.5 | top |  |
| 23 | Magnificent Shoulders of the Monkey (15677, suffix 622) | 205.2 |  |  |  | 205.2 | 220.1 | 211.7 | 223.1 | 210.5 | top |  |
| 24 | Crystalline Pauldrons (279904) | 213.0 |  |  |  | 213.0 | 221.8 | 218.0 | 209.2 | 214.0 | top |  |
| 26 | Darkspear Shoulderguards (272958) | 209.8 |  |  |  | 209.8 | 216.5 | 212.3 | 203.1 | 204.1 | top |  |
| 29 | Pauldrons of Elements (16669) | 187.7 |  |  | 13.1 | 200.7 | 207.4 | 202.0 | 197.8 | 196.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Stormshroud Shoulders (15058) | 192.2 |  |  | 2.0 | 194.1 | 191.7 | 189.6 | 204.5 | 197.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 38 | Mantle of The Five Thunders (227011) | 180.6 |  |  | 10.7 | 191.2 | 198.4 | 193.4 | 185.6 | 186.7 | set partner |  |
| 81 | Dreadmist Mantle (16701) | 119.8 |  |  | 13.1 | 132.8 | 137.1 | 135.3 | 137.4 | 139.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Wildheart Spaulders (16718) | 115.2 |  |  | 17.3 | 132.5 | 136.2 | 134.2 | 131.9 | 133.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Defias Enforcer's Shoulderpads (276741) | 124.4 |  |  |  | 124.4 | 129.0 | 128.4 | 124.9 | 129.6 | unvalued: set not in the sim |  |
| 116 | Magister's Mantle (16689) | 81.3 |  |  | 13.1 | 94.4 | 96.1 | 95.8 | 94.9 | 95.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Devout Mantle (16695) | 66.5 |  |  | 13.1 | 79.6 | 80.9 | 80.6 | 79.1 | 79.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Twilight Cultist Mantle (20406) | 19.8 |  |  |  | 19.8 | 20.6 | 19.8 | 17.4 | 17.2 | unvalued: set not in the sim |  |

## back (32 of 1448 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 197.3 |  |  |  | 197.3 | 202.8 | 194.2 | 240.2 | 208.4 | top, current |  |
| 2 | Stalwart Cloak (272415) | 144.3 |  |  |  | 144.3 | 183.6 | 131.1 | 149.0 | 149.1 | top |  |
| 3 | Redoubt Cloak (18495) | 154.8 |  |  |  | 154.8 | 173.2 | 158.2 | 166.2 | 166.3 | top, guide |  |
| 4 | Stoneskin Gargoyle Cape (13397) | 141.7 |  |  |  | 141.7 | 151.3 | 146.6 | 158.4 | 151.7 | top, guide |  |
| 5 | Shadow Prowler's Cloak (22269) | 122.0 |  |  |  | 122.0 | 134.2 | 128.8 | 150.4 | 134.5 | top |  |
| 6 | The Emperor's New Cape (11930) | 128.2 |  |  |  | 128.2 | 138.0 | 133.3 | 147.6 | 141.2 | top, guide |  |
| 7 | Predator's Shroud (287044) | 126.1 |  |  |  | 126.1 | 135.7 | 131.3 | 146.3 | 138.6 | top |  |
| 8 | Bloodmoon Cloak (12967) | 130.5 |  |  |  | 130.5 | 141.9 | 133.4 | 139.8 | 141.3 | top |  |
| 9 | Cloak of the Tidemistress (276737) | 115.1 |  |  |  | 115.1 | 137.1 | 109.4 | 119.2 | 120.0 | top |  |
| 10 | Cape of the Fire Salamander (11812) | 123.9 |  |  |  | 123.9 | 125.6 | 122.2 | 134.3 | 120.8 | top |  |
| 11 | Howler's Furs (272414) | 97.5 |  |  |  | 97.5 | 133.3 | 83.7 | 103.0 | 102.6 | top |  |
| 12 | Cloak of Warding (18413) | 116.5 |  |  |  | 116.5 | 129.0 | 117.3 | 111.5 | 109.5 | top |  |
| 13 | Master's Cloak of the Defender (10249, suffix 990424) | 111.7 |  |  |  | 111.7 | 122.9 | 114.1 | 118.8 | 119.1 | top |  |
| 13 | Master's Cloak of the Monkey (10249, suffix 611) | 102.9 |  |  |  | 102.9 | 111.9 | 107.7 | 122.4 | 113.1 | top |  |
| 14 | Adventurer's Cape of the Defender (10258, suffix 990424) | 111.7 |  |  |  | 111.7 | 122.9 | 114.1 | 118.8 | 119.1 | top |  |
| 15 | Masterwork Cape of the Defender (10267, suffix 990424) | 111.7 |  |  |  | 111.7 | 122.9 | 114.1 | 118.8 | 119.1 | top |  |
| 15 | Masterwork Cape of the Monkey (10267, suffix 611) | 102.9 |  |  |  | 102.9 | 111.9 | 107.7 | 122.4 | 113.1 | top |  |
| 16 | Supreme Cape of the Defender (15437, suffix 990424) | 111.7 |  |  |  | 111.7 | 122.9 | 114.1 | 118.8 | 119.1 | top |  |
| 16 | Supreme Cape of the Monkey (15437, suffix 611) | 102.9 |  |  |  | 102.9 | 111.9 | 107.7 | 122.4 | 113.1 | top |  |
| 17 | Fel Cape (279269) | 111.4 |  |  |  | 111.4 | 116.0 | 117.5 | 113.4 | 121.5 | top |  |
| 18 | Cloak of Earth and Sky (279270) | 113.3 |  |  |  | 113.3 | 118.4 | 115.9 | 119.2 | 121.3 | top |  |
| 19 | Deathguard's Cloak (20068) | 107.7 |  |  |  | 107.7 | 113.8 | 111.2 | 120.0 | 116.3 | top |  |
| 20 | Mighty Cloak of the Monkey (10148, suffix 610) | 98.8 |  |  |  | 98.8 | 107.3 | 103.3 | 116.8 | 108.5 | top |  |
| 21 | Mercurial Cloak of the Defender (10159, suffix 990244) | 105.1 |  |  |  | 105.1 | 116.1 | 107.3 | 111.8 | 111.9 | top |  |
| 21 | Mercurial Cloak of the Monkey (10159, suffix 610) | 98.8 |  |  |  | 98.8 | 107.3 | 103.3 | 116.8 | 108.5 | top |  |
| 22 | Triumphant Cloak of the Monkey (15681, suffix 610) | 98.8 |  |  |  | 98.8 | 107.3 | 103.3 | 116.8 | 108.5 | top |  |
| 23 | High Councillor's Cloak of the Defender (10138, suffix 990244) | 105.1 |  |  |  | 105.1 | 116.1 | 107.3 | 111.8 | 111.9 | top |  |
| 24 | Eternal Cloak of the Defender (14331, suffix 990244) | 105.1 |  |  |  | 105.1 | 116.1 | 107.3 | 111.8 | 111.9 | top |  |
| 28 | Phantasmal Cloak (18689) | 107.7 |  |  |  | 107.7 | 112.1 | 109.5 | 109.5 | 111.1 | top |  |
| 29 | Chromatic Cloak (18509) | 104.5 |  |  |  | 104.5 | 109.1 | 111.8 | 104.1 | 103.9 | top |  |
| 30 | Graverot Cape (11677) | 105.3 |  |  |  | 105.3 | 110.9 | 107.4 | 109.8 | 111.7 | top |  |
| 48 | Horseman's Unyielding Shroud (284100) | 94.5 |  |  |  | 94.5 | 98.5 | 96.6 | 100.0 | 101.9 | unvalued: set not in the sim |  |

## chest (33 of 2500 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Scale Breastplate (15141) | 377.0 |  |  |  | 377.0 | 396.9 | 390.2 | 383.3 | 368.9 | top, current |  |
| 2 | Furbolg Rib Protector (280084) | 310.3 |  |  |  | 310.3 | 380.5 | 296.5 | 340.0 | 317.4 | top, guide |  |
| 3 | Beaststalker's Tunic (16674) | 307.2 |  |  | 11.3 | 318.6 | 339.4 | 328.5 | 345.8 | 325.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Royal Decorated Armor (11820) | 306.5 |  |  |  | 306.5 | 325.4 | 314.5 | 325.6 | 315.7 | top |  |
| 5 | Savage Gladiator Chain (11726) | 303.0 |  |  |  | 303.0 | 319.3 | 316.5 | 314.2 | 310.1 | top, guide: set not in the sim |  |
| 6 | Scales of the Devourer (282027) | 300.7 |  |  |  | 300.7 | 318.0 | 308.7 | 318.1 | 304.9 | top |  |
| 7 | Bloodmail Hauberk (14611) | 300.4 |  |  | 7.6 | 308.0 | 309.8 | 300.6 | 315.4 | 302.4 | top |  |
| 8 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 288.5 |  |  |  | 288.5 | 309.6 | 297.7 | 314.4 | 295.7 | top |  |
| 9 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 288.5 |  |  |  | 288.5 | 309.6 | 297.7 | 314.4 | 295.7 | top |  |
| 10 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 286.8 |  |  |  | 286.8 | 307.8 | 296.0 | 312.9 | 294.3 | top |  |
| 11 | Ogre Forged Hauberk (18530) | 292.4 |  |  |  | 292.4 | 310.9 | 305.2 | 312.3 | 298.0 | top, guide |  |
| 12 | Songbird Blouse (13378) | 282.7 |  |  |  | 282.7 | 309.8 | 290.8 | 309.8 | 300.2 | top |  |
| 13 | Shadowcraft Tunic (16721) | 246.9 |  |  | 11.3 | 258.2 | 305.5 | 256.8 | 301.2 | 273.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Cutthroat Chestguard (276739) | 256.1 |  |  |  | 256.1 | 299.4 | 244.0 | 256.5 | 257.0 | top |  |
| 15 | Magnificent Breastplate of the Monkey (15669, suffix 635) | 274.4 |  |  |  | 274.4 | 294.5 | 283.2 | 298.8 | 281.1 | top |  |
| 16 | Chain of The Five Thunders (227024) | 279.9 |  |  | 10.7 | 290.6 | 298.6 | 297.8 | 280.1 | 287.9 | top |  |
| 17 | Impenetrable Breastplate of the Monkey (15660, suffix 635) | 272.7 |  |  |  | 272.7 | 292.7 | 281.5 | 297.3 | 279.7 | top |  |
| 18 | Dawn Armor (252483) | 240.2 |  |  |  | 240.2 | 295.5 | 241.5 | 289.8 | 254.2 | top |  |
| 19 | Breastplate of the Chosen (13090) | 276.9 |  |  |  | 276.9 | 293.1 | 284.3 | 292.3 | 278.9 | top |  |
| 20 | Atal'ai Breastplate of the Monkey (10784, suffix 632) | 267.6 |  |  |  | 267.6 | 286.1 | 276.1 | 291.2 | 274.7 | top |  |
| 21 | Breastplate of Bloodthirst (12757) | 278.7 |  |  |  | 278.7 | 278.0 | 279.3 | 287.1 | 287.0 | top |  |
| 22 | Engraved Breastplate of the Monkey (10230, suffix 632) | 262.0 |  |  |  | 262.0 | 281.1 | 270.3 | 284.7 | 268.0 | top |  |
| 24 | Vest of The Five Thunders (227004) | 257.4 |  |  | 10.7 | 268.0 | 274.9 | 268.2 | 259.8 | 254.5 | top |  |
| 25 | Tunic of The Five Thunders (227016) | 255.4 |  |  | 10.7 | 266.1 | 274.7 | 272.7 | 253.9 | 261.4 | top |  |
| 33 | Vest of Elements (16666) | 240.8 |  |  | 13.1 | 253.9 | 261.2 | 255.5 | 245.4 | 243.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Defias Enforcer's Chest (287020) | 205.8 |  |  |  | 205.8 | 222.8 | 215.2 | 241.2 | 219.2 | unvalued: set not in the sim |  |
| 90 | Dragonscale Breastplate (8367) | 183.9 |  |  |  | 183.9 | 193.3 | 187.6 | 177.2 | 170.1 | unvalued: unmodelled use |  |
| 102 | Dreadmist Robe (16700) | 162.2 |  |  | 13.1 | 175.3 | 180.8 | 176.9 | 182.5 | 181.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Wildheart Vest (16706) | 150.5 |  |  | 17.3 | 167.8 | 173.4 | 170.1 | 167.2 | 169.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Stormshroud Armor (15056) | 152.6 |  |  | 2.0 | 154.6 | 148.0 | 152.1 | 152.8 | 149.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 142 | Devout Robe (16690) | 128.4 |  |  | 13.1 | 141.5 | 145.7 | 143.9 | 144.6 | 146.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Magister's Robes (16688) | 114.7 |  |  | 13.1 | 127.8 | 130.5 | 129.8 | 128.8 | 130.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 213 | Twilight Cultist Robe (20407) | 26.2 |  |  |  | 26.2 | 27.3 | 26.2 | 23.1 | 22.8 | unvalued: set not in the sim |  |

## wrist (28 of 1472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Time-Forgotten Bindings (287041) | 148.8 |  |  |  | 148.8 | 188.2 | 135.4 | 151.7 | 151.6 | top |  |
| 2 | Slashclaw Bracers (13211) | 143.3 |  |  |  | 143.3 | 184.7 | 131.5 | 154.2 | 145.8 | top, guide |  |
| 3 | Forest Stalker's Bracers (19587) | 152.2 |  |  |  | 152.2 | 165.8 | 160.1 | 183.9 | 164.8 | top, current |  |
| 4 | Magistrate's Cuffs (18726) | 164.4 |  |  |  | 164.4 | 183.1 | 167.7 | 174.6 | 174.6 | top |  |
| 5 | Beaststalker's Bindings (16681) | 148.2 |  |  | 11.3 | 159.5 | 172.3 | 165.8 | 181.5 | 166.2 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 161.0 |  |  |  | 161.0 | 173.2 | 167.6 | 176.6 | 160.8 | top |  |
| 7 | Rubicund Armguards (11679) | 154.6 |  |  |  | 154.6 | 165.1 | 159.4 | 168.8 | 161.8 | top, guide |  |
| 8 | Blackmist Armguards (12966) | 127.0 |  |  |  | 127.0 | 165.1 | 113.8 | 133.6 | 133.8 | top |  |
| 9 | Malefic Bracers (18700) | 148.1 |  |  |  | 148.1 | 161.0 | 152.8 | 164.6 | 159.7 | top |  |
| 10 | Forest Stalker's Bracers (19589) | 133.9 |  |  |  | 133.9 | 146.1 | 140.9 | 162.2 | 145.1 | top |  |
| 11 | Demon Howl Wristguards (18394) | 147.8 |  |  |  | 147.8 | 155.0 | 150.3 | 150.2 | 152.2 | top |  |
| 12 | Masterwork Bracers of the Monkey (10265, suffix 611) | 139.0 |  |  |  | 139.0 | 149.6 | 143.9 | 154.2 | 144.5 | top |  |
| 13 | Marksman Bands (18296) | 136.3 |  |  |  | 136.3 | 147.4 | 141.6 | 153.6 | 141.5 | top |  |
| 14 | Triumphant Bracers of the Monkey (15679, suffix 611) | 138.3 |  |  |  | 138.3 | 148.9 | 143.2 | 153.6 | 143.9 | top |  |
| 15 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 134.7 |  |  |  | 134.7 | 145.8 | 141.3 | 153.5 | 137.9 | top |  |
| 16 | Yeti Hide Bracers (19113) | 135.9 |  |  |  | 135.9 | 145.3 | 140.8 | 153.3 | 146.7 | top |  |
| 17 | Shadowcraft Bracers (16710) | 116.7 |  |  | 11.3 | 128.0 | 139.4 | 134.2 | 152.7 | 137.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Bands of The Five Thunders (227017) | 134.9 |  |  | 10.7 | 145.5 | 150.0 | 147.5 | 144.4 | 145.6 | top |  |
| 19 | Mercurial Bracers of the Monkey (10156, suffix 610) | 133.9 |  |  |  | 133.9 | 143.9 | 138.4 | 147.7 | 139.1 | top |  |
| 20 | Magnificent Bracers of the Monkey (15668, suffix 610) | 132.6 |  |  |  | 132.6 | 142.5 | 137.1 | 146.5 | 137.9 | top |  |
| 21 | Lordly Armguards (13135) | 132.8 |  |  |  | 132.8 | 140.7 | 136.6 | 142.3 | 135.8 | top |  |
| 24 | Bindings of The Five Thunders (227001) | 125.1 |  |  | 10.7 | 135.8 | 139.0 | 135.7 | 133.4 | 130.2 | top |  |
| 29 | Bindings of Elements (16671) | 107.4 |  |  | 13.1 | 120.5 | 134.3 | 117.2 | 118.7 | 118.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Bracers of The Five Thunders (227009) | 114.1 |  |  | 10.7 | 124.7 | 129.1 | 126.2 | 121.9 | 122.7 | set partner |  |
| 78 | Dreadmist Bracers (16703) | 79.1 |  |  | 13.1 | 92.2 | 95.2 | 93.9 | 95.9 | 97.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Devout Bracers (16697) | 60.4 |  |  | 13.1 | 73.4 | 75.7 | 74.7 | 75.6 | 76.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Magister's Bindings (16683) | 60.6 |  |  | 13.1 | 73.6 | 74.8 | 73.6 | 75.6 | 74.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Wildheart Bracers (16714) | 46.4 |  |  | 17.3 | 63.7 | 63.9 | 64.1 | 61.2 | 61.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (34 of 1739 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mourning Handguards (279257) | 273.9 |  |  |  | 273.9 | 294.0 | 283.9 | 306.2 | 285.7 | top, current |  |
| 2 | Voone's Vice Grips (13963) | 229.4 |  |  |  | 229.4 | 292.0 | 211.9 | 246.4 | 236.0 | top, guide |  |
| 3 | Raider Gloves (272099) | 231.3 |  |  |  | 231.3 | 251.9 | 242.9 | 277.9 | 251.1 | top |  |
| 4 | Quickdraw Gloves (18377) | 233.0 |  |  |  | 233.0 | 251.0 | 233.6 | 259.2 | 242.8 | top |  |
| 5 | Gauntlets of Deftness (22410) | 231.5 |  |  |  | 231.5 | 249.4 | 239.9 | 256.7 | 235.9 | top, guide |  |
| 6 | Desertstalkers's Gauntlets (20713) | 226.0 |  |  |  | 226.0 | 242.3 | 233.8 | 249.9 | 234.4 | top |  |
| 7 | Raider Handguards (272101) | 236.3 |  |  |  | 236.3 | 244.9 | 239.2 | 229.2 | 230.4 | top |  |
| 8 | Gauntlets of The Five Thunders (227006) | 191.3 |  |  | 10.7 | 201.9 | 241.2 | 189.0 | 201.4 | 201.1 | top |  |
| 9 | Skyfury Gauntlets (20133) | 200.2 |  |  |  | 200.2 | 239.4 | 190.9 | 194.2 | 199.6 | top |  |
| 10 | Raider Gloves (272100) | 194.6 |  |  |  | 194.6 | 212.0 | 204.4 | 233.8 | 210.9 | top |  |
| 11 | Scalegut Clenchers (275616) | 213.7 |  |  |  | 213.7 | 228.5 | 220.2 | 232.3 | 222.8 | top, guide |  |
| 12 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 201.2 |  |  |  | 201.2 | 216.4 | 208.2 | 222.8 | 209.4 | top |  |
| 13 | Plaguebat Fur Gloves (18744) | 191.6 |  |  |  | 191.6 | 212.0 | 198.8 | 218.5 | 205.2 | top |  |
| 14 | Beaststalker's Gloves (16676) | 187.6 |  |  | 11.3 | 198.9 | 212.4 | 205.3 | 217.5 | 203.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Masterwork Gauntlets of the Monkey (10268, suffix 622) | 193.3 |  |  |  | 193.3 | 207.6 | 199.7 | 212.6 | 200.1 | top |  |
| 16 | Triumphant Gauntlets of the Monkey (15682, suffix 622) | 193.3 |  |  |  | 193.3 | 207.6 | 199.7 | 212.6 | 200.1 | top |  |
| 17 | Molten Fists (11814) | 199.1 |  |  |  | 199.1 | 212.2 | 206.1 | 212.6 | 196.8 | top |  |
| 18 | Mercurial Gauntlets of the Monkey (10161, suffix 622) | 191.2 |  |  |  | 191.2 | 205.5 | 197.7 | 210.8 | 198.3 | top |  |
| 19 | Savage Gladiator Grips (11730) | 194.4 |  |  |  | 194.4 | 205.9 | 199.8 | 207.8 | 199.8 | top, unvalued: set not in the sim |  |
| 20 | Gauntlets of Accuracy (18349) | 160.1 |  |  |  | 160.1 | 204.8 | 150.1 | 177.2 | 159.1 | top |  |
| 21 | Magnificent Gauntlets of the Monkey (15672, suffix 620) | 185.0 |  |  |  | 185.0 | 198.9 | 191.3 | 204.2 | 191.6 | top |  |
| 23 | Engraved Gauntlets of the Monkey (10232, suffix 620) | 182.9 |  |  |  | 182.9 | 196.8 | 189.2 | 202.4 | 189.8 | top |  |
| 24 | Raider Handguards (272102) | 194.6 |  |  |  | 194.6 | 201.6 | 196.9 | 188.2 | 189.2 | top |  |
| 25 | Wastewalker's Gauntlets (20712) | 186.5 |  |  |  | 186.5 | 197.5 | 191.7 | 198.8 | 189.3 | top |  |
| 32 | Shadowcraft Gloves (16712) | 148.3 |  |  | 11.3 | 159.6 | 171.4 | 166.0 | 183.4 | 169.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Fists of The Five Thunders (227022) | 165.5 |  |  | 10.7 | 176.1 | 180.4 | 181.9 | 168.4 | 175.4 | set partner |  |
| 36 | Gauntlets of Elements (16672) | 135.0 |  |  | 13.1 | 148.1 | 181.8 | 135.3 | 143.3 | 142.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Bloodmail Gauntlets (14615) | 159.1 |  |  | 7.6 | 166.7 | 171.2 | 172.4 | 159.2 | 166.3 | set partner |  |
| 49 | Dreadmist Wraps (16705) | 121.6 |  |  | 13.1 | 134.6 | 172.2 | 121.5 | 141.8 | 142.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Grasp of The Five Thunders (227014) | 147.7 |  |  | 10.7 | 158.4 | 164.0 | 160.2 | 154.2 | 155.2 | set partner |  |
| 109 | Stormshroud Gloves (21278) | 75.8 |  |  | 2.0 | 77.8 | 111.7 | 66.4 | 71.6 | 75.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 120 | Magister's Gloves (16684) | 78.9 |  |  | 13.1 | 91.9 | 94.4 | 93.5 | 93.8 | 95.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Devout Gloves (16692) | 74.4 |  |  | 13.1 | 87.4 | 90.1 | 88.8 | 89.3 | 90.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Wildheart Gloves (16717) | 48.1 |  |  | 17.3 | 65.4 | 66.5 | 65.6 | 60.9 | 60.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (36 of 1593 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmaw Chain Belt (280067) | 270.8 |  |  |  | 270.8 | 279.7 | 268.2 | 309.4 | 277.7 | top, current | yes |
| 2 | Veilpiercer Girdle (280070) | 209.0 |  |  |  | 209.0 | 235.6 | 215.1 | 231.5 | 222.0 | top |  |
| 3 | Girdle of The Five Thunders (227018) | 185.9 |  |  | 10.7 | 196.6 | 235.3 | 183.6 | 196.8 | 196.5 | top |  |
| 4 | Scalegut Belt (275617) | 206.9 |  |  |  | 206.9 | 222.5 | 214.2 | 230.1 | 217.2 | top, guide |  |
| 5 | Dinosaur Hide Belt (287040) | 206.1 |  |  |  | 206.1 | 220.9 | 212.8 | 226.5 | 215.6 | top |  |
| 6 | Sash of the Grand Hunt (22207) | 202.5 |  |  |  | 202.5 | 217.6 | 209.7 | 225.5 | 211.0 | top |  |
| 7 | Marksman's Girdle (22232) | 174.8 |  |  |  | 174.8 | 222.5 | 166.8 | 202.5 | 178.0 | top |  |
| 8 | Bloodmail Belt (14614) | 190.6 |  |  | 7.6 | 198.2 | 210.2 | 204.3 | 215.7 | 204.3 | top |  |
| 9 | Vosh'gajin's Strand (13962) | 202.5 |  |  |  | 202.5 | 209.0 | 198.0 | 215.6 | 205.8 | top |  |
| 10 | Nagmara's Whipping Belt (11866) | 189.5 |  |  |  | 189.5 | 211.6 | 193.2 | 200.7 | 200.1 | top |  |
| 11 | Foresight Girdle of the Monkey (13387, suffix 622) | 190.5 |  |  |  | 190.5 | 204.8 | 197.0 | 210.2 | 197.8 | top |  |
| 12 | Masterwork Girdle of the Monkey (10269, suffix 622) | 185.4 |  |  |  | 185.4 | 199.5 | 191.9 | 205.8 | 193.3 | top |  |
| 13 | Mercurial Girdle of the Monkey (10154, suffix 622) | 184.4 |  |  |  | 184.4 | 198.4 | 190.9 | 204.9 | 192.4 | top |  |
| 14 | Frostwolf Mail Belt (19088) | 186.3 |  |  |  | 186.3 | 199.0 | 192.4 | 203.6 | 192.1 | top, guide |  |
| 15 | Flamescarred Girdle (13526) | 181.7 |  |  |  | 181.7 | 199.3 | 187.7 | 188.9 | 176.6 | top |  |
| 16 | Frostbite Girdle (14502) | 170.6 |  |  |  | 170.6 | 184.6 | 178.0 | 198.5 | 184.4 | top |  |
| 17 | Triumphant Girdle of the Monkey (15683, suffix 620) | 178.2 |  |  |  | 178.2 | 191.8 | 184.5 | 198.2 | 185.6 | top |  |
| 18 | Belt of the Trickster (22325) | 162.1 |  |  |  | 162.1 | 178.3 | 170.9 | 197.9 | 175.4 | top |  |
| 19 | Magnificent Belt of the Monkey (15673, suffix 620) | 176.4 |  |  |  | 176.4 | 190.0 | 182.8 | 196.7 | 184.1 | top |  |
| 20 | Warpwood Binding (18393) | 180.5 |  |  |  | 180.5 | 192.0 | 190.2 | 193.3 | 186.2 | top, guide |  |
| 21 | Serpentine Sash (13118) | 165.2 |  |  |  | 165.2 | 178.0 | 172.2 | 191.7 | 178.7 | top |  |
| 22 | Broodwatcher's Belt (275620) | 182.0 |  |  |  | 182.0 | 191.1 | 185.2 | 185.0 | 187.5 | top |  |
| 23 | Hivethrasher's Girdle (275614) | 167.7 |  |  |  | 167.7 | 179.2 | 173.1 | 186.0 | 181.4 | top |  |
| 29 | Shadowcraft Belt (16713) | 144.2 |  |  | 11.3 | 155.5 | 167.2 | 162.0 | 179.8 | 166.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Sash of The Five Thunders (227010) | 160.0 |  |  | 10.7 | 170.6 | 176.3 | 174.6 | 165.8 | 170.1 | top |  |
| 35 | Cord of The Five Thunders (227008) | 159.6 |  |  | 10.7 | 170.3 | 174.6 | 176.0 | 162.3 | 169.2 | top |  |
| 41 | Beaststalker's Belt (16680) | 149.7 |  |  | 11.3 | 161.1 | 170.5 | 165.7 | 172.8 | 162.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Defiler's Mail Girdle (20195) | 149.4 |  |  | 12.5 | 162.0 | 166.4 | 167.5 | 154.5 | 161.5 | set partner |  |
| 47 | Defiler's Chain Girdle (20150) | 148.3 |  |  | 12.6 | 160.9 | 165.2 | 166.4 | 153.9 | 160.9 | set partner |  |
| 73 | Cord of Elements (16673) | 126.5 |  |  | 13.1 | 139.5 | 142.4 | 139.8 | 135.7 | 133.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Defiler's Lizardhide Girdle (20171) | 117.0 |  |  | 12.5 | 129.6 | 132.4 | 134.7 | 122.5 | 129.2 | set partner |  |
| 90 | Defiler's Leather Girdle (20190) | 115.9 |  |  | 12.5 | 128.4 | 131.2 | 133.5 | 121.9 | 128.6 | set partner |  |
| 101 | Wildheart Belt (16716) | 98.9 |  |  | 17.3 | 116.2 | 119.5 | 117.9 | 117.0 | 118.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Dreadmist Belt (16702) | 92.2 |  |  | 13.1 | 105.3 | 107.9 | 106.6 | 108.6 | 108.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Magister's Belt (16685) | 76.0 |  |  | 13.1 | 89.1 | 90.3 | 89.9 | 90.5 | 90.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Devout Belt (16696) | 59.5 |  |  | 13.1 | 72.5 | 73.6 | 73.5 | 72.8 | 73.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (34 of 1976 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 371.6 |  |  |  | 371.6 | 432.8 | 374.4 | 418.5 | 386.6 | top, current |  |
| 2 | Legguards of the Chromatic Defier (12903) | 338.2 |  |  |  | 338.2 | 364.9 | 352.2 | 382.1 | 347.5 | top, guide |  |
| 3 | Outrider's Leather Pants (22740) | 335.7 |  |  |  | 335.7 | 361.5 | 352.9 | 380.5 | 359.7 | top |  |
| 4 | Warstrife Leggings (11821) | 334.6 |  |  |  | 334.6 | 353.0 | 331.4 | 370.8 | 349.7 | top |  |
| 5 | Tristam Legguards (12964) | 334.4 |  |  |  | 334.4 | 333.4 | 322.1 | 351.6 | 331.4 | top, guide |  |
| 6 | Leggings of Destruction (18524) | 295.0 |  |  |  | 295.0 | 312.2 | 306.9 | 310.8 | 304.0 | top, guide |  |
| 7 | Outrider's Lizardhide Pants (22741) | 293.4 |  |  |  | 293.4 | 307.3 | 301.0 | 311.4 | 304.0 | top |  |
| 8 | Leggings of Freedom and Sorrow (270115) | 270.5 |  |  |  | 270.5 | 301.8 | 280.0 | 306.0 | 288.8 | top |  |
| 9 | Savage Gladiator Leggings (11728) | 278.6 |  |  |  | 278.6 | 297.9 | 287.7 | 305.9 | 288.8 | top, unvalued: set not in the sim |  |
| 10 | Masterwork Legplates of the Monkey (10273, suffix 638) | 272.1 |  |  |  | 272.1 | 292.6 | 281.4 | 300.0 | 281.5 | top |  |
| 11 | Kilt of The Five Thunders (227005) | 244.7 |  |  | 10.7 | 255.4 | 296.4 | 242.8 | 250.5 | 250.0 | top |  |
| 12 | Plaguehound Leggings (18736) | 238.7 |  |  |  | 238.7 | 293.3 | 235.1 | 287.6 | 254.9 | top |  |
| 13 | Beaststalker's Pants (16678) | 249.9 |  |  | 11.3 | 261.3 | 281.2 | 271.3 | 293.3 | 265.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Outrider's Mail Leggings (22676) | 282.2 |  |  |  | 282.2 | 291.8 | 289.8 | 275.4 | 284.2 | top |  |
| 15 | Mercurial Legguards of the Monkey (10162, suffix 635) | 261.8 |  |  |  | 261.8 | 281.3 | 270.6 | 287.7 | 270.2 | top |  |
| 16 | Triumphant Legplates of the Monkey (15685, suffix 635) | 261.8 |  |  |  | 261.8 | 281.3 | 270.6 | 287.7 | 270.2 | top |  |
| 17 | Bloodmail Legguards (14612) | 263.6 |  |  | 7.6 | 271.2 | 286.0 | 278.2 | 286.9 | 276.0 | top |  |
| 18 | Magnificent Leggings of the Monkey (15676, suffix 635) | 258.7 |  |  |  | 258.7 | 278.1 | 267.5 | 285.0 | 267.5 | top |  |
| 19 | Cured Staghide Leggings (276339) | 242.6 |  |  |  | 242.6 | 272.9 | 250.8 | 273.3 | 257.3 | top |  |
| 20 | Blademaster Leggings (12963) | 252.9 |  |  |  | 252.9 | 273.1 | 221.5 | 272.5 | 247.3 | top |  |
| 21 | Impenetrable Legguards of the Monkey (15665, suffix 632) | 248.4 |  |  |  | 248.4 | 266.9 | 256.7 | 272.8 | 256.2 | top |  |
| 22 | Spearfisher's Waders (287031) | 246.5 |  |  |  | 246.5 | 253.6 | 244.2 | 272.6 | 241.6 | top |  |
| 23 | Engraved Leggings of the Monkey (10236, suffix 632) | 247.0 |  |  |  | 247.0 | 265.5 | 255.3 | 271.6 | 255.0 | top |  |
| 24 | Shadowcraft Pants (16709) | 217.0 |  |  | 11.3 | 228.3 | 248.4 | 238.9 | 269.2 | 244.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Legplates of The Five Thunders (227020) | 248.8 |  |  | 10.7 | 259.4 | 267.7 | 262.8 | 255.5 | 257.5 | top |  |
| 26 | Silvermoon Leggings (18378) | 252.8 |  |  |  | 252.8 | 263.9 | 256.8 | 257.5 | 250.0 | top |  |
| 43 | Leggings of The Five Thunders (227012) | 220.6 |  |  | 10.7 | 231.3 | 239.9 | 233.9 | 224.9 | 226.4 | set partner |  |
| 48 | Defias Enforcer's Legguards (276746) | 183.1 |  |  |  | 183.1 | 231.8 | 177.5 | 212.8 | 179.7 | unvalued: set not in the sim |  |
| 75 | Kilt of Elements (16668) | 176.4 |  |  | 13.1 | 189.5 | 194.6 | 190.0 | 180.1 | 177.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Magister's Leggings (16687) | 133.9 |  |  | 13.1 | 146.9 | 180.9 | 135.4 | 152.2 | 152.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Wildheart Kilt (16719) | 157.9 |  |  | 17.3 | 175.2 | 180.4 | 177.9 | 177.0 | 179.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Dreadmist Leggings (16699) | 128.4 |  |  | 13.1 | 141.4 | 146.2 | 144.1 | 145.9 | 148.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Stormshroud Pants (15057) | 144.1 |  |  | 2.0 | 146.0 | 139.1 | 143.5 | 145.3 | 142.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 130 | Devout Skirt (16694) | 111.6 |  |  | 13.1 | 124.6 | 128.6 | 126.8 | 127.6 | 129.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (34 of 1648 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ash Covered Boots (18716) | 258.6 |  |  |  | 258.6 | 270.1 | 255.3 | 297.2 | 269.3 | top |  |
| 2 | Defiler's Chain Greaves (20154) | 233.9 |  |  | 12.6 | 246.5 | 262.9 | 254.0 | 268.3 | 253.9 | top, current | yes |
| 3 | Defiler's Mail Greaves (20199) | 233.9 |  |  | 12.5 | 246.4 | 262.8 | 254.0 | 268.2 | 253.8 | top |  |
| 4 | Drudge Boots (21532) | 233.3 |  |  |  | 233.3 | 250.4 | 242.3 | 265.4 | 250.6 | top |  |
| 5 | Bloodmail Boots (14616) | 212.0 |  |  | 7.6 | 219.6 | 263.1 | 208.9 | 230.7 | 221.7 | top |  |
| 6 | Flame Walkers (18047) | 251.4 |  |  |  | 251.4 | 253.9 | 245.8 | 260.8 | 235.8 | top |  |
| 7 | Beaststalker's Boots (16675) | 209.9 |  |  | 11.3 | 221.2 | 238.8 | 229.8 | 249.5 | 227.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Timmy's Galoshes (13402) | 216.9 |  |  |  | 216.9 | 233.3 | 224.9 | 241.4 | 223.2 | top, guide |  |
| 9 | Octoclaw Chain Boots (280017) | 224.5 |  |  |  | 224.5 | 238.5 | 230.8 | 240.0 | 229.9 | top |  |
| 10 | Windreaver Greaves (13967) | 190.4 |  |  |  | 190.4 | 238.0 | 182.1 | 214.7 | 191.1 | top |  |
| 11 | Swiftdart Battleboots (13284) | 210.5 |  |  |  | 210.5 | 226.2 | 218.1 | 233.7 | 216.5 | top, guide |  |
| 12 | Savage Gladiator Greaves (11731) | 211.7 |  |  |  | 211.7 | 226.9 | 218.9 | 233.5 | 218.8 | top, guide: set not in the sim |  |
| 13 | Defiler's Leather Boots (20186) | 196.9 |  |  | 12.5 | 209.5 | 223.1 | 216.0 | 229.8 | 218.8 | top |  |
| 14 | Boots of Ferocity (22472) | 205.3 |  |  |  | 205.3 | 226.6 | 211.5 | 227.0 | 217.6 | top |  |
| 15 | Wind Dancer Boots (13260) | 204.1 |  |  |  | 204.1 | 207.2 | 198.1 | 226.4 | 198.3 | top |  |
| 16 | Dawn Treaders (19052) | 193.6 |  |  |  | 193.6 | 208.0 | 201.2 | 221.3 | 208.8 | top |  |
| 17 | Masterwork Boots of the Monkey (10270, suffix 622) | 200.4 |  |  |  | 200.4 | 215.1 | 206.9 | 218.9 | 206.3 | top |  |
| 18 | Triumphant Sabatons of the Monkey (15678, suffix 622) | 200.4 |  |  |  | 200.4 | 215.1 | 206.9 | 218.9 | 206.3 | top |  |
| 19 | Shadowcraft Boots (16711) | 172.9 |  |  | 11.3 | 184.3 | 210.1 | 188.2 | 218.5 | 196.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Mercurial Greaves of the Monkey (10155, suffix 622) | 198.4 |  |  |  | 198.4 | 213.0 | 204.9 | 217.1 | 204.6 | top |  |
| 21 | Defiler's Lizardhide Boots (20167) | 189.4 |  |  | 12.5 | 201.9 | 213.1 | 207.2 | 216.0 | 209.3 | top |  |
| 22 | Greaves of Withering Despair (22240) | 174.8 |  |  |  | 174.8 | 213.6 | 161.5 | 173.5 | 172.8 | top |  |
| 23 | Heavy Timbermaw Boots (19048) | 202.6 |  |  |  | 202.6 | 212.1 | 205.8 | 203.8 | 206.1 | top |  |
| 24 | Potent Treads (279906) | 193.7 |  |  |  | 193.7 | 212.0 | 197.2 | 202.2 | 202.3 | top |  |
| 25 | Treads of The Five Thunders (227023) | 193.2 |  |  | 10.7 | 203.9 | 210.4 | 206.5 | 200.3 | 201.8 | top |  |
| 35 | Slippers of The Five Thunders (227007) | 188.5 |  |  | 10.7 | 199.2 | 205.6 | 201.7 | 194.2 | 195.2 | top |  |
| 48 | Greaves of The Five Thunders (227015) | 167.7 |  |  | 10.7 | 178.3 | 184.9 | 180.3 | 172.9 | 174.0 | set partner |  |
| 83 | Boots of Elements (16670) | 128.6 |  |  | 13.1 | 141.6 | 149.6 | 145.0 | 145.6 | 135.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Sandals (16704) | 123.7 |  |  | 13.1 | 136.8 | 142.3 | 139.6 | 143.1 | 145.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Defias Enforcer's Prowlers (287021) | 131.4 |  |  |  | 131.4 | 137.2 | 133.9 | 136.0 | 138.2 | unvalued: set not in the sim |  |
| 114 | Wildheart Boots (16715) | 104.0 |  |  | 17.3 | 121.3 | 125.6 | 123.0 | 121.6 | 123.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Devout Sandals (16691) | 80.3 |  |  | 13.1 | 93.3 | 96.4 | 94.9 | 95.5 | 96.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Stormcloth Boots (10039) | 89.2 |  |  |  | 89.2 | 92.4 | 91.2 | 92.1 | 93.3 | unvalued: set not in the sim |  |
| 141 | Magister's Boots (16682) | 77.6 |  |  | 13.1 | 90.7 | 92.9 | 92.2 | 91.8 | 92.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (34 of 963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drakeclaw Band of Eluding (10795, suffix 1769) | 140.4 |  |  |  | 140.4 | 145.4 | 133.7 | 169.9 | 145.6 | top, current | yes |
| 2 | Cutthroat's Signet (272408) | 122.1 |  |  |  | 122.1 | 165.4 | 112.8 | 151.2 | 135.9 | top, current | yes |
| 3 | Ring of Awareness (272409) | 138.2 |  |  |  | 138.2 | 157.9 | 141.4 | 151.0 | 150.1 | top |  |
| 4 | Ezra's Seal of Authenticity (276396) | 135.3 |  |  |  | 135.3 | 140.7 | 132.6 | 151.3 | 145.1 | top |  |
| 5 | Band of the Steadfast Hero (22331) | 130.3 |  |  |  | 130.3 | 146.9 | 133.4 | 142.5 | 142.5 | top |  |
| 6 | Myrmidon's Signet (2246) | 125.4 |  |  |  | 125.4 | 133.9 | 130.4 | 146.2 | 141.4 | top, guide |  |
| 7 | Prismatic Band of Eluding (12017, suffix 1773) | 109.3 |  |  |  | 109.3 | 107.3 | 102.3 | 137.2 | 113.0 | top |  |
| 7 | Prismatic Band of the Defender (12017, suffix 990423) | 103.6 |  |  |  | 103.6 | 114.6 | 106.2 | 112.9 | 113.4 | top |  |
| 8 | Don Julio's Band (19325) | 97.0 |  |  |  | 97.0 | 132.0 | 87.1 | 100.8 | 106.7 | top |  |
| 9 | Jungle Ring of Eluding (12016, suffix 1770) | 105.6 |  |  |  | 105.6 | 103.0 | 98.2 | 131.9 | 108.7 | top |  |
| 9 | Jungle Ring of the Defender (12016, suffix 990424) | 98.4 |  |  |  | 98.4 | 109.1 | 100.8 | 107.1 | 107.5 | top |  |
| 10 | Innervating Band (18701) | 103.0 |  |  |  | 103.0 | 113.9 | 109.4 | 131.6 | 116.9 | top |  |
| 11 | Ring of Demonic Potency (18315) | 113.3 |  |  |  | 113.3 | 129.5 | 116.0 | 124.0 | 123.5 | top |  |
| 12 | Venomvessel Ring (280015) | 88.1 |  |  |  | 88.1 | 128.0 | 73.0 | 96.6 | 96.6 | top |  |
| 13 | Naglering (11669) | 116.4 | -3.0 |  |  | 113.4 | 126.7 | 115.7 | 120.0 | 119.8 | top |  |
| 14 | Dark Iron Ring of Eluding (11945, suffix 1766) | 101.9 |  |  |  | 101.9 | 98.8 | 94.1 | 126.6 | 104.5 | top |  |
| 15 | Arctic Ring of Eluding (12014, suffix 1766) | 101.9 |  |  |  | 101.9 | 98.8 | 94.1 | 126.6 | 104.5 | top |  |
| 16 | Swamp Ring of Eluding (12015, suffix 1768) | 101.9 |  |  |  | 101.9 | 98.8 | 94.1 | 126.6 | 104.5 | top |  |
| 17 | Band of Flesh (13373) | 114.2 |  |  |  | 114.2 | 121.0 | 117.6 | 126.1 | 125.2 | top |  |
| 18 | Opal Ring of the Defender (11980, suffix 990423) | 103.6 |  |  |  | 103.6 | 114.6 | 106.2 | 112.9 | 113.4 | top |  |
| 18 | Opal Ring of the Monkey (11980, suffix 614) | 98.6 |  |  |  | 98.6 | 107.9 | 103.9 | 121.8 | 111.7 | top |  |
| 19 | Legionnaire's Band (19510) | 94.1 |  |  |  | 94.1 | 102.0 | 99.2 | 116.6 | 106.4 | top |  |
| 20 | Jasper Link of Eluding (11978, suffix 1760) | 94.4 |  |  |  | 94.4 | 90.2 | 86.0 | 116.0 | 96.0 | top |  |
| 21 | Peridot Circle of the Defender (11979, suffix 990424) | 98.4 |  |  |  | 98.4 | 109.1 | 100.8 | 107.1 | 107.5 | top |  |
| 23 | Vermilion Band of the Defender (11992, suffix 990424) | 98.4 |  |  |  | 98.4 | 109.1 | 100.8 | 107.1 | 107.5 | top |  |
| 24 | Obsidian Band of Eluding (12004, suffix 1760) | 94.4 |  |  |  | 94.4 | 90.2 | 86.0 | 116.0 | 96.0 | top |  |
| 25 | Granite Ring of Eluding (12005, suffix 1760) | 94.4 |  |  |  | 94.4 | 90.2 | 86.0 | 116.0 | 96.0 | top |  |
| 25 | Granite Ring of the Defender (12005, suffix 990424) | 98.4 |  |  |  | 98.4 | 109.1 | 100.8 | 107.1 | 107.5 | top |  |
| 26 | Ouroboros Ring (260216) | 108.7 |  |  |  | 108.7 | 113.7 | 110.7 | 111.8 | 113.6 | top |  |
| 27 | Rune Band of Wizardry (22339) | 77.6 |  |  |  | 77.6 | 112.7 | 63.7 | 83.6 | 83.0 | top |  |
| 37 | Ring of Protection (15855) | 98.2 |  |  |  | 98.2 | 103.1 | 99.5 | 96.7 | 97.6 | top |  |
| 41 | Thrall's Resolve (12544) | 93.4 |  |  |  | 93.4 | 97.4 | 94.5 | 91.3 | 92.0 | top |  |
| 99 | Signet of the Soulless Rider (284102) | 26.8 |  |  |  | 26.8 | 42.8 | 19.5 | 29.0 | 28.7 | unvalued: set not in the sim |  |
| 127 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (52 of 107 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Frostwolf Insignia Rank 6 (17909) | 151.6 |  |  |  | 151.6 | 137.7 | 131.3 | 178.7 | 149.4 | top, current: unmodelled use |  |
| 2 | Flamebreak Talisman (280071) | 35.6 | 134.7 |  |  | 170.3 | 173.0 | 173.2 | 171.3 | 160.8 | top, current |  |
| 3 | Adaptive Combat Assistant (272437) | 63.5 | 95.1 |  |  | 158.6 | 163.6 | 144.1 | 153.1 | 142.0 | top |  |
| 4 | Defender's Grip Stabilizer (272440) | 113.2 |  |  |  | 113.2 | 137.7 | 115.5 | 123.3 | 119.7 | top, guide |  |
| 5 | Darkmoon Card: Heroism (19287) | 0.0 | 127.3 |  |  | 127.3 | 127.3 | 127.3 | 127.3 | 127.3 | top |  |
| 6 | Chained Essence of Eranikus (10455) | 0.0 | 114.2 |  |  | 114.2 | 114.2 | 114.2 | 114.2 | 114.2 | top, guide |  |
| 7 | Smotts' Compass (4130) | 75.8 |  |  |  | 75.8 | 68.8 | 65.7 | 89.4 | 74.7 | top |  |
| 8 | Mark of Tyranny (13966) | 75.8 |  |  |  | 75.8 | 68.8 | 65.7 | 89.4 | 74.7 | top, guide |  |
| 9 | Frostwolf Insignia Rank 3 (17906) | 75.8 |  |  |  | 75.8 | 68.8 | 65.7 | 89.4 | 74.7 | top, unvalued: unmodelled use |  |
| 10 | Frostwolf Insignia Rank 4 (17907) | 75.8 |  |  |  | 75.8 | 68.8 | 65.7 | 89.4 | 74.7 | top, unvalued: unmodelled use |  |
| 11 | Frostwolf Insignia Rank 5 (17908) | 75.8 |  |  |  | 75.8 | 68.8 | 65.7 | 89.4 | 74.7 | top, unvalued: unmodelled use |  |
| 12 | Arena Grand Master (19024) | 75.8 |  |  |  | 75.8 | 68.8 | 65.7 | 89.4 | 74.7 | top, unvalued: unmodelled use |  |
| 13 | Golden Banana (270226) | 0.0 | 85.8 |  |  | 85.8 | 85.8 | 85.8 | 85.8 | 85.8 | top |  |
| 14 | The Lion Horn of Stormwind (14557) | 69.7 |  |  |  | 69.7 | 84.8 | 71.0 | 75.9 | 73.7 | top |  |
| 15 | Defiler's Talisman (20072) | 62.8 |  |  |  | 62.8 | 66.4 | 64.5 | 69.1 | 70.8 | top, unvalued: unmodelled use |  |
| 16 | Shen'dralar Relic (277559) | 61.8 |  |  |  | 61.8 | 65.6 | 64.3 | 66.9 | 64.1 | top |  |
| 17 | Relentless Raider's Seal (272060) | 60.7 |  |  |  | 60.7 | 64.4 | 62.9 | 66.2 | 65.3 | top |  |
| 18 | Fingerbreaker Stamp (276743) | 52.3 |  |  |  | 52.3 | 63.6 | 53.3 | 56.9 | 55.3 | top |  |
| 19 | Smolderweb's Eye (13213) | 28.1 |  |  |  | 28.1 | 61.3 | 12.9 | 30.7 | 29.3 | top |  |
| 20 | Defiler's Talisman (21115) | 52.4 |  |  |  | 52.4 | 55.4 | 53.8 | 57.6 | 59.0 | top, unvalued: unmodelled use |  |
| 21 | Darkspear Voodoo Seal (272061) | 51.6 |  |  |  | 51.6 | 54.7 | 53.0 | 56.7 | 58.2 | top |  |
| 22 | Heart of Wyrmthalak (22321) | 27.2 | 27.8 |  |  | 55.0 | 57.1 | 57.3 | 55.7 | 47.8 | top |  |
| 24 | Smokey's Lighter (13171) | 0.0 | 52.3 |  |  | 52.3 | 52.3 | 52.3 | 52.3 | 52.3 | top |  |
| 30 | Hyper-Radiant Flame Reflector (18638) | 37.7 |  |  |  | 37.7 | 40.5 | 40.8 | 38.7 | 27.7 | unvalued: unmodelled use |  |
| 38 | Cannonball Runner (13382) | 14.0 |  |  |  | 14.0 | 30.7 | 6.4 | 15.3 | 14.6 | unvalued: unmodelled use |  |
| 52 | Vigilance Charm (18370) | 9.4 |  |  |  | 9.4 | 8.9 | 9.6 | 10.1 | 10.3 | guide |  |
| 60 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.4 | unvalued: unmodelled use |  |
| 62 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 103 | Ankh of Life (1713) | -0.4 |  |  |  | -0.4 | -0.5 | -0.4 | -0.6 | -0.5 | unvalued: unmodelled use |  |

## mainhand (32 of 583 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 586.7 |  |  | 586.7 | 586.7 | 586.7 | 586.7 | 586.7 | top, current |  |
| 2 | Greenhammer (279261) | 120.7 |  | 179.6 |  | 300.2 | 341.5 | 289.5 | 321.9 | 313.5 | top, guide |  |
| 3 | Bagh Nakh (250618) | 74.6 |  | 165.3 |  | 239.9 | 248.5 | 245.0 | 263.2 | 250.1 | top |  |
| 4 | Well Balanced Axe (18347) | 88.1 |  | 116.8 |  | 204.9 | 213.6 | 209.9 | 227.1 | 216.7 | top |  |
| 5 | Hurley's Tankard (18044) | 81.3 |  | 129.4 |  | 210.7 | 217.1 | 214.2 | 225.0 | 221.4 | top |  |
| 6 | Darkspear Skirmisher's Bludgeon (272091) | 72.7 |  | 135.6 |  | 208.3 | 212.0 | 210.3 | 215.4 | 217.3 | top |  |
| 7 | Mastersmith's Hammer (18048) | 147.8 |  | 31.5 |  | 179.4 | 214.0 | 167.2 | 186.0 | 185.5 | top |  |
| 8 | Ribsplitter of the Monkey (12527, suffix 602) | 67.0 |  | 130.6 |  | 197.5 | 203.3 | 201.0 | 212.6 | 206.1 | top |  |
| 9 | Timeworn Mace (18376) | 81.2 |  | 123.9 |  | 205.1 | 208.9 | 206.8 | 209.3 | 210.9 | top |  |
| 10 | Bone Slicing Hatchet (18737) | 74.6 |  | 111.0 |  | 185.6 | 194.2 | 190.7 | 208.9 | 195.7 | top |  |
| 11 | Demon's Claw of the Channeler (15240, suffix 990630) | 103.4 |  | 100.6 |  | 204.0 | 205.4 | 206.6 | 207.6 | 208.7 | top |  |
| 12 | Ironfoe (11684) | 0.0 | 100.6 | 107.1 |  | 207.7 | 207.7 | 207.7 | 207.7 | 207.7 | top, guide |  |
| 13 | Willey's Back Scratcher (22404) | 69.6 |  | 124.6 |  | 194.2 | 197.5 | 196.1 | 200.8 | 202.6 | top |  |
| 14 | Mass of McGowan (13006) | 61.7 |  | 129.3 |  | 191.0 | 193.6 | 192.7 | 196.9 | 198.6 | top |  |
| 15 | Hammer of the Vesper (18683) | 70.3 |  | 117.2 |  | 187.5 | 190.8 | 189.4 | 194.4 | 196.3 | top |  |
| 16 | Felstone Reaver of the Channeler (15239, suffix 990622) | 93.2 |  | 95.9 |  | 189.1 | 190.2 | 191.4 | 192.3 | 193.2 | top |  |
| 17 | Hedgecutter (18498) | 62.3 | 15.9 | 104.7 |  | 182.9 | 186.0 | 184.6 | 189.0 | 190.7 | top |  |
| 18 | Bloodfist (11744) | 36.5 | 60.1 | 87.0 |  | 183.6 | 185.2 | 184.5 | 187.0 | 187.9 | top |  |
| 19 | Smashing Star of the Channeler (15228, suffix 990606) | 79.1 |  | 103.1 |  | 182.1 | 183.2 | 184.2 | 185.0 | 185.8 | top |  |
| 20 | Warlord's Axe of the Channeler (15238, suffix 990622) | 93.2 |  | 84.6 |  | 177.8 | 179.0 | 180.2 | 181.0 | 181.9 | top |  |
| 22 | Wraith Scythe (11920) | 0.0 | 74.3 | 102.5 |  | 176.8 | 176.8 | 176.8 | 176.8 | 176.8 | top |  |
| 40 | Fist of Stone (17733) | 57.4 |  | 89.9 |  | 147.3 | 150.6 | 148.9 | 153.0 | 154.6 | unvalued: unmodelled chance on hit |  |
| 43 | Hand of Edward the Odd (2243) | 100.8 | 2.2 | 44.4 |  | 147.4 | 144.8 | 149.7 | 145.8 | 145.6 | guide |  |
| 71 | Masterwork Stormhammer (12794) | 0.0 | 14.0 | 103.4 |  | 117.3 | 117.3 | 117.3 | 117.3 | 117.3 | guide |  |
| 78 | Demonfork (12621) | 0.0 |  | 109.8 |  | 109.8 | 109.8 | 109.8 | 109.8 | 109.8 | unvalued: unmodelled chance on hit |  |
| 84 | Hurd Smasher (13198) | 0.0 |  | 103.5 |  | 103.5 | 103.5 | 103.5 | 103.5 | 103.5 | unvalued: unmodelled chance on hit |  |
| 94 | Fist of Stone (17943) | 13.6 |  | 82.5 |  | 96.2 | 96.7 | 96.2 | 94.5 | 94.4 | unvalued: unmodelled chance on hit |  |
| 95 | Serenity (12781) | 0.0 |  | 96.3 |  | 96.3 | 96.3 | 96.3 | 96.3 | 96.3 | unvalued: unmodelled chance on hit |  |
| 96 | Fist of the Damned (10804) | 17.4 |  | 75.1 |  | 92.5 | 96.3 | 92.9 | 94.1 | 93.5 | unvalued: unmodelled chance on hit |  |
| 143 | Keris of Zul'Serak (12582) | 0.0 | 6.9 | 22.8 |  | 29.7 | 29.7 | 29.7 | 29.7 | 29.7 | guide |  |
| 152 | Julie's Dagger (6660) | 0.0 |  | 10.3 |  | 10.3 | 10.3 | 10.3 | 10.3 | 10.3 | unvalued: unmodelled chance on hit |  |
| 158 | Enchanted Azsharite Felbane Dagger (10697) | 7.6 |  | -4.7 |  | 3.0 | 2.6 | 3.1 | 3.3 | 3.5 | unvalued: unmodelled use |  |

## offhand (40 of 2045 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Evergreen Shield (279262) | 967.9 |  |  |  | 967.9 | 1004.2 | 974.9 | 889.0 | 888.8 | top, top shield, current |  |
| 2 | Draconian Deflector (12602) | 894.8 |  |  |  | 894.8 | 945.4 | 899.5 | 835.2 | 821.0 | top, top shield |  |
| 3 | The Immovable Object (19321) | 888.0 |  |  |  | 888.0 | 920.9 | 891.0 | 829.5 | 823.1 | top, top shield |  |
| 4 | Antique Bulwark (281637) | 835.8 |  |  |  | 835.8 | 881.1 | 839.6 | 782.1 | 774.9 | top, top shield |  |
| 5 | Darrowshire Strongguard (14002) | 839.7 |  |  |  | 839.7 | 879.9 | 842.3 | 776.3 | 768.9 | top, top shield |  |
| 6 | Observer's Shield (18485) | 809.0 |  |  |  | 809.0 | 871.5 | 795.6 | 745.6 | 738.1 | top, top shield |  |
| 7 | Skullflame Shield (1168) | 810.3 | 23.8 |  |  | 834.1 | 865.6 | 836.5 | 758.9 | 745.1 | top, top shield, guide |  |
| 8 | Sacred Protector (16998) | 830.6 |  |  |  | 830.6 | 862.7 | 833.5 | 767.9 | 762.9 | top, top shield |  |
| 9 | Raptorscale Bulwark (280014) | 813.0 |  |  |  | 813.0 | 841.7 | 810.3 | 749.8 | 734.8 | top, top shield |  |
| 10 | Avalanchion's Stony Hide (18673) | 810.5 |  |  |  | 810.5 | 841.7 | 813.5 | 755.7 | 750.6 | top, top shield |  |
| 11 | Draconian Aegis of the Legion (22336) | 808.8 |  |  |  | 808.8 | 838.8 | 810.8 | 740.6 | 734.1 | top, top shield |  |
| 12 | Burrow Barricade (274418) | 804.5 |  |  |  | 804.5 | 836.6 | 807.2 | 742.3 | 737.3 | top |  |
| 13 | Husk of Nerub'enkan (13529) | 801.2 |  |  |  | 801.2 | 835.6 | 803.6 | 738.3 | 732.4 | top |  |
| 14 | Masterwork Shield of the Defender (10271, suffix 990423) | 796.2 |  |  |  | 796.2 | 833.2 | 799.3 | 740.5 | 734.2 | top |  |
| 14 | Masterwork Shield of the Monkey (10271, suffix 613) | 787.4 |  |  |  | 787.4 | 822.2 | 793.0 | 744.1 | 728.2 | top |  |
| 15 | Hyperion Shield of the Defender (10367, suffix 990423) | 796.2 |  |  |  | 796.2 | 833.2 | 799.3 | 740.5 | 734.2 | top |  |
| 15 | Hyperion Shield of the Monkey (10367, suffix 613) | 787.4 |  |  |  | 787.4 | 822.2 | 793.0 | 744.1 | 728.2 | top |  |
| 16 | Exalted Shield of the Defender (14982, suffix 990423) | 796.2 |  |  |  | 796.2 | 833.2 | 799.3 | 740.5 | 734.2 | top |  |
| 16 | Exalted Shield of the Monkey (14982, suffix 613) | 787.4 |  |  |  | 787.4 | 822.2 | 793.0 | 744.1 | 728.2 | top |  |
| 17 | Triumphant Shield of the Defender (15687, suffix 990423) | 796.2 |  |  |  | 796.2 | 833.2 | 799.3 | 740.5 | 734.2 | top |  |
| 17 | Triumphant Shield of the Monkey (15687, suffix 614) | 791.1 |  |  |  | 791.1 | 826.4 | 797.1 | 749.4 | 732.4 | top |  |
| 18 | Argent Defender (13243) | 800.4 |  |  |  | 800.4 | 831.7 | 802.6 | 735.6 | 729.9 | top |  |
| 19 | Intricately Runed Shield (18696) | 802.5 |  |  |  | 802.5 | 831.3 | 804.8 | 746.0 | 739.3 | top, top shield |  |
| 20 | Crest of Supremacy (10835) | 790.3 |  |  |  | 790.3 | 830.1 | 795.0 | 743.4 | 730.3 | top |  |
| 21 | Rattlecage Buckler (14528) | 796.7 |  |  |  | 796.7 | 826.3 | 798.7 | 729.8 | 723.7 | top |  |
| 24 | Bloodfur Bulwark (280063) | 778.3 |  |  |  | 778.3 | 814.3 | 780.4 | 750.8 | 739.4 | top, top shield |  |
| 89 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 98.6 |  |  |  | 98.6 | 107.9 | 103.9 | 121.8 | 111.7 | top held |  |
| 90 | Master's Rod of the Monkey (15942, suffix 614) | 98.6 |  |  |  | 98.6 | 107.9 | 103.9 | 121.8 | 111.7 | top held |  |
| 91 | Eternal Rod of the Monkey (15989, suffix 614) | 98.6 |  |  |  | 98.6 | 107.9 | 103.9 | 121.8 | 111.7 | top held |  |
| 92 | Tome of the Darkspear Prophecy (272087) | 103.3 |  |  |  | 103.3 | 108.0 | 106.1 | 112.2 | 114.6 | top held |  |
| 93 | Elegant Scepter of the Monkey (15940, suffix 611) | 89.6 |  |  |  | 89.6 | 98.1 | 94.5 | 110.8 | 101.5 | top held |  |
| 94 | Bonecaster's Star of the Monkey (15986, suffix 611) | 89.6 |  |  |  | 89.6 | 98.1 | 94.5 | 110.8 | 101.5 | top held |  |
| 95 | Astral Orb of the Monkey (15987, suffix 611) | 89.6 |  |  |  | 89.6 | 98.1 | 94.5 | 110.8 | 101.5 | top held |  |
| 96 | Resplendent Orb of the Monkey (15988, suffix 611) | 89.6 |  |  |  | 89.6 | 98.1 | 94.5 | 110.8 | 101.5 | top held |  |
| 97 | Tome of Knowledge (13385) | 86.5 |  |  |  | 86.5 | 92.7 | 90.7 | 104.1 | 97.0 | top held |  |
| 98 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 80.6 |  |  |  | 80.6 | 88.3 | 85.0 | 99.7 | 91.4 | top held |  |
| 104 | Brightly Glowing Stone (18523) | 85.6 |  |  |  | 85.6 | 89.6 | 87.8 | 92.7 | 94.7 | top held |  |
| 117 | Book of the Dead (13353) | 55.3 |  |  |  | 55.3 | 57.1 | 56.7 | 59.5 | 60.9 | unvalued: unmodelled use |  |
| 119 | Furbolg Medicine Pouch (16768) | 52.4 |  |  |  | 52.4 | 55.4 | 53.8 | 57.6 | 59.0 | unvalued: unmodelled use |  |
| 154 | Lapidis Tankard of Tidesippe (4696) | -51.9 |  |  |  | -51.9 | -60.3 | -56.9 | -75.9 | -59.7 | unvalued: unmodelled use |  |

## ranged (8 of 8 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 15.7 |  |  | 15.7 | 15.7 | 15.7 | 15.7 | 15.7 | top, current |  |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Thunder (228176) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

