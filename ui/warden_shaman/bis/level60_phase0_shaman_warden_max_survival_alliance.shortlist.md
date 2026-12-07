# Shortlist: shaman_warden_max_survival

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `2ace4fe6d6fdc56268c0`, in 9m18s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 313.0 (below 440 Defense).

Final set: hit 8.0% (at 8% hit), Defense 313.0 (below 440 Defense).

Weights per point (the six largest):

- current: Parry 56.5237, Dodge 53.8293, Expertise 48.4053, Block -14.5261, Crit 14.4745, Hit 11.9239
- below 8% hit: Expertise 76.0286, Hit 67.8332, Parry 67.3567, Dodge 66.8442, Defense 11.0490, Crit 8.9820
- above 8% hit: Parry 56.4201, Dodge 53.7634, Expertise 48.0480, Crit 14.6649, Block -14.5261, Hit 12.7899
- below 440 Defense: Parry 76.1255, Dodge 73.3947, Expertise 53.0597, Block 21.5590, Crit 12.9792, Hit 12.0851
- above 440 Defense: Parry 77.0948, Dodge 74.2659, Expertise 33.1398, Hit 12.0968, Crit 11.5278, Block 10.8066

## head (33 of 1900 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Helm of Narv (2245) | 355.2 |  |  |  | 355.2 | 363.3 | 355.1 | 373.9 | 374.2 | top, current |  |
| 2 | Outlaw's Collar (279253) | 322.2 |  |  |  | 322.2 | 322.2 | 322.3 | 344.0 | 343.7 | top |  |
| 3 | Mask of the Unforgiven (13404) | 199.9 |  |  |  | 199.9 | 327.3 | 201.7 | 211.0 | 211.4 | top |  |
| 4 | Warbear Helm (252485) | 299.5 |  |  |  | 299.5 | 305.0 | 299.4 | 323.8 | 325.3 | top |  |
| 5 | Dinofrill Casque (280019) | 311.1 |  |  |  | 311.1 | 313.5 | 311.2 | 321.9 | 320.6 | top, guide |  |
| 6 | Beaststalker's Cap (16677) | 297.1 |  |  | 7.5 | 304.6 | 312.3 | 304.5 | 315.0 | 315.8 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Savage Gladiator Helm (11729) | 287.1 |  |  |  | 287.1 | 293.2 | 287.0 | 300.5 | 300.3 | top, guide: set not in the sim |  |
| 8 | Bone Ring Helm (14539) | 269.8 |  |  |  | 269.8 | 286.2 | 269.7 | 293.7 | 295.5 | top |  |
| 9 | Tattered Leather Hood (18698) | 227.9 |  |  |  | 227.9 | 288.8 | 228.7 | 245.0 | 245.5 | top |  |
| 10 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 269.9 |  |  |  | 269.9 | 277.8 | 269.8 | 280.1 | 280.7 | top |  |
| 11 | Crown of Tyranny (13359) | 268.7 |  |  |  | 268.7 | 265.9 | 268.9 | 275.2 | 271.5 | top |  |
| 12 | Backwood Helm (18421) | 269.1 |  |  |  | 269.1 | 270.7 | 269.1 | 272.4 | 271.5 | top, guide |  |
| 13 | Shapeshifter's Helm (270117) | 242.0 |  |  |  | 242.0 | 270.0 | 241.8 | 261.3 | 266.6 | top |  |
| 14 | Masterwork Circlet of the Monkey (10272, suffix 635) | 259.4 |  |  |  | 259.4 | 266.9 | 259.2 | 268.6 | 269.1 | top |  |
| 15 | Warstrike Helmet (14814) | 257.8 |  |  |  | 257.8 | 263.6 | 257.8 | 267.9 | 267.2 | top |  |
| 16 | Mercurial Circlet of the Monkey (10160, suffix 635) | 258.0 |  |  |  | 258.0 | 265.5 | 257.9 | 267.4 | 267.9 | top |  |
| 17 | Magnificent Helmet of the Monkey (15670, suffix 635) | 256.6 |  |  |  | 256.6 | 264.1 | 256.5 | 266.2 | 266.7 | top |  |
| 18 | Face of The Five Thunders (227021) | 258.2 |  |  | 7.6 | 265.8 | 261.3 | 266.1 | 265.4 | 262.1 | top |  |
| 19 | Shadowcraft Cap (16707) | 237.2 |  |  | 7.5 | 244.8 | 251.6 | 244.6 | 261.4 | 263.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Impenetrable Helmet of the Monkey (15664, suffix 632) | 246.1 |  |  |  | 246.1 | 253.2 | 246.0 | 254.7 | 255.1 | top |  |
| 21 | Heavy Scorpid Helm (15080) | 245.2 |  |  |  | 245.2 | 251.5 | 245.1 | 254.8 | 254.6 | top |  |
| 22 | Engraved Helm of the Monkey (10235, suffix 632) | 244.7 |  |  |  | 244.7 | 251.8 | 244.6 | 253.5 | 253.9 | top |  |
| 23 | Carrion Scorpid Helm (18479) | 194.8 |  |  |  | 194.8 | 252.8 | 195.9 | 195.0 | 192.8 | top |  |
| 25 | Crown of The Five Thunders (227013) | 236.4 |  |  | 7.6 | 243.9 | 240.4 | 244.2 | 241.8 | 238.2 | top |  |
| 26 | Coif of The Five Thunders (227002) | 235.8 |  |  | 7.6 | 243.4 | 240.0 | 243.9 | 242.8 | 235.4 | set partner |  |
| 31 | Defias Enforcer's Mask (287019) | 210.3 |  |  |  | 210.3 | 239.3 | 209.9 | 225.6 | 204.8 | unvalued: set not in the sim |  |
| 43 | Coif of Elements (16667) | 210.9 |  |  | 9.3 | 220.2 | 221.1 | 220.3 | 218.4 | 216.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Mask (16698) | 138.4 |  |  | 9.3 | 147.7 | 147.4 | 147.8 | 155.4 | 155.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Wildheart Cowl (16720) | 131.3 |  |  | 13.6 | 144.9 | 145.0 | 144.9 | 146.8 | 146.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Devout Crown (16693) | 123.2 |  |  | 9.3 | 132.4 | 132.3 | 132.5 | 138.8 | 138.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Magister's Crown (16686) | 115.6 |  |  | 9.3 | 124.9 | 124.1 | 125.0 | 129.1 | 128.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Twilight Cultist Cowl (20408) | 21.8 |  |  |  | 21.8 | 22.2 | 21.8 | 19.4 | 18.9 | unvalued: set not in the sim |  |
| 159 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (30 of 603 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Horn of Ve'han (275736) | 107.7 |  |  |  | 107.7 | 197.1 | 108.8 | 121.6 | 124.1 | top |  |
| 2 | Talisman of Evasion (13177) | 131.6 |  |  |  | 131.6 | 165.8 | 131.4 | 161.7 | 166.7 | top, guide |  |
| 3 | Amulet of the Darkmoon (19491) | 136.1 |  |  |  | 136.1 | 140.8 | 136.0 | 150.7 | 153.9 | top, current |  |
| 4 | Verek's Collar (11755) | 120.5 |  |  |  | 120.5 | 143.2 | 120.4 | 149.3 | 151.9 | top, guide |  |
| 5 | Medallion of Grand Marshal Morris (13091) | 115.4 |  |  |  | 115.4 | 148.1 | 115.3 | 133.4 | 138.3 | top |  |
| 6 | Evil Eye Pendant (18381) | 112.5 |  |  |  | 112.5 | 138.7 | 112.3 | 126.8 | 132.5 | top, guide |  |
| 7 | Everstaring Abomination Eye (284097) | 80.7 |  |  |  | 80.7 | 137.4 | 81.5 | 90.3 | 90.4 | top |  |
| 8 | Star of Mystaria (12103) | 58.7 |  |  |  | 58.7 | 131.5 | 59.8 | 63.9 | 64.0 | top |  |
| 9 | Artifact Seeker's Pendant (277202) | 114.1 |  |  |  | 114.1 | 116.4 | 114.0 | 127.6 | 129.1 | top |  |
| 10 | Sentinel's Medallion (19538) | 110.7 |  |  |  | 110.7 | 115.0 | 110.6 | 123.3 | 125.6 | top |  |
| 11 | Mark of Captivity (287024) | 104.0 |  |  |  | 104.0 | 120.4 | 103.9 | 118.8 | 121.3 | top |  |
| 12 | Nacreous Shell Necklace (22403) | 65.3 |  |  |  | 65.3 | 120.9 | 66.2 | 70.3 | 70.4 | top |  |
| 13 | Prismatic Pendant of the Defender (12048, suffix 990423) | 101.0 |  |  |  | 101.0 | 114.4 | 101.0 | 114.8 | 116.8 | top |  |
| 14 | Beads of Ogre Might (22150) | 59.4 |  |  |  | 59.4 | 115.1 | 60.3 | 65.2 | 65.4 | top |  |
| 15 | Vermilion Necklace of the Defender (12027, suffix 990424) | 95.7 |  |  |  | 95.7 | 109.1 | 95.7 | 108.8 | 110.7 | top |  |
| 16 | Granite Necklace of the Defender (12036, suffix 990424) | 95.7 |  |  |  | 95.7 | 109.1 | 95.7 | 108.8 | 110.7 | top |  |
| 17 | Jungle Necklace of the Defender (12046, suffix 990424) | 95.7 |  |  |  | 95.7 | 109.1 | 95.7 | 108.8 | 110.7 | top |  |
| 18 | Pendant of Celerity (22340) | 50.4 |  |  |  | 50.4 | 108.7 | 51.2 | 54.1 | 55.6 | top |  |
| 19 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 80.7 |  |  |  | 80.7 | 95.5 | 80.6 | 102.8 | 104.7 | top |  |
| 20 | Swamp Pendant of Eluding (12045, suffix 1768) | 80.7 |  |  |  | 80.7 | 95.5 | 80.6 | 102.8 | 104.7 | top |  |
| 20 | Swamp Pendant of the Defender (12045, suffix 990244) | 89.4 |  |  |  | 89.4 | 102.7 | 89.4 | 101.7 | 103.7 | top |  |
| 21 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 89.4 |  |  |  | 89.4 | 102.7 | 89.4 | 101.7 | 103.7 | top |  |
| 22 | Obsidian Pendant of the Defender (12035, suffix 990244) | 89.4 |  |  |  | 89.4 | 102.7 | 89.4 | 101.7 | 103.7 | top |  |
| 23 | Sentinel's Medallion (19539) | 88.6 |  |  |  | 88.6 | 92.0 | 88.5 | 98.7 | 100.5 | top |  |
| 24 | Arctic Pendant of Eluding (12044, suffix 1764) | 76.9 |  |  |  | 76.9 | 91.4 | 76.8 | 98.6 | 100.4 | top |  |
| 25 | Abyssal War Beads (20695) | 88.2 |  |  |  | 88.2 | 88.6 | 88.2 | 99.6 | 99.8 | top |  |
| 26 | Seal of the Expedition (271917) | 88.6 |  |  |  | 88.6 | 89.0 | 88.5 | 99.5 | 99.6 | top |  |
| 27 | Stormpike Soldier's Pendant (19097) | 87.3 |  |  |  | 87.3 | 87.8 | 87.3 | 98.7 | 98.8 | top |  |
| 34 | Drakefire Amulet (16309) | 87.5 |  |  |  | 87.5 | 88.3 | 87.5 | 89.9 | 89.0 | top |  |
| 58 | Lei of Lilies (1315) | 52.5 |  |  |  | 52.5 | 53.1 | 52.4 | 59.7 | 59.8 | unvalued: unmodelled use |  |

## shoulder (34 of 1611 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Highlander's Chain Pauldrons (20055) | 295.4 |  |  | 14.3 | 309.7 | 317.2 | 309.6 | 318.2 | 318.8 | top | yes |
| 2 | Theramore Epaulets (271956) | 289.7 |  |  |  | 289.7 | 293.8 | 289.8 | 294.9 | 294.9 | top |  |
| 3 | Highlander's Mail Pauldrons (20056) | 267.4 |  |  | 14.3 | 281.7 | 286.1 | 281.6 | 287.1 | 286.7 | top |  |
| 4 | Highlander's Leather Shoulders (20059) | 261.5 |  |  | 14.3 | 275.8 | 282.3 | 275.7 | 285.5 | 286.3 | top |  |
| 5 | Highlander's Lizardhide Shoulders (20060) | 249.2 |  |  | 14.3 | 263.5 | 267.9 | 263.4 | 271.0 | 271.1 | top |  |
| 6 | Spaulders of The Five Thunders (227019) | 233.5 |  |  | 7.6 | 241.1 | 270.0 | 240.8 | 243.4 | 221.5 | top |  |
| 7 | Pauldrons of The Five Thunders (227003) | 199.0 |  |  | 7.6 | 206.5 | 263.8 | 207.6 | 203.5 | 201.3 | top |  |
| 8 | Savage Gladiator Shoulders (277117) | 195.6 |  |  |  | 195.6 | 253.7 | 196.5 | 198.5 | 196.8 | top, unvalued: set not in the sim |  |
| 9 | Spaulders of Containment (287022) | 218.5 |  |  |  | 218.5 | 248.2 | 218.2 | 226.0 | 204.5 | top |  |
| 10 | Theramore Pauldrons (271955) | 233.1 |  |  |  | 233.1 | 236.0 | 233.1 | 244.4 | 245.7 | top |  |
| 11 | Beaststalker's Mantle (16679) | 230.4 |  |  | 7.5 | 237.9 | 243.3 | 237.9 | 244.2 | 243.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Golem Fitted Pauldrons (22212) | 231.9 |  |  |  | 231.9 | 237.7 | 231.8 | 239.6 | 239.5 | top |  |
| 13 | Stratholme Militia Shoulderguard (18742) | 229.6 |  |  |  | 229.6 | 237.2 | 229.5 | 234.0 | 235.1 | top |  |
| 14 | Eternity Pauldrons (279255) | 231.1 |  |  |  | 231.1 | 234.3 | 231.2 | 234.4 | 232.0 | top |  |
| 15 | Bone Golem Shoulders (18686) | 226.2 |  |  |  | 226.2 | 232.8 | 226.1 | 229.2 | 229.9 | top, guide |  |
| 16 | Demondash Spaulders (18320) | 226.3 |  |  |  | 226.3 | 231.9 | 226.2 | 232.3 | 232.5 | top |  |
| 17 | Golden Mantle of the Dawn (19058) | 206.0 |  |  |  | 206.0 | 210.1 | 205.9 | 220.4 | 221.4 | top |  |
| 18 | Diemetradon Scale Spaulders (279903) | 217.8 |  |  |  | 217.8 | 217.6 | 218.0 | 220.3 | 217.3 | top |  |
| 19 | Masterwork Pauldrons of the Monkey (10274, suffix 622) | 211.7 |  |  |  | 211.7 | 217.6 | 211.6 | 217.0 | 216.9 | top |  |
| 20 | Triumphant Shoulder Pads of the Monkey (15686, suffix 622) | 211.7 |  |  |  | 211.7 | 217.6 | 211.6 | 217.0 | 216.9 | top |  |
| 21 | Mercurial Pauldrons of the Monkey (10163, suffix 622) | 210.3 |  |  |  | 210.3 | 216.1 | 210.2 | 215.8 | 215.7 | top |  |
| 22 | Heavy Scorpid Shoulders (15081) | 208.9 |  |  |  | 208.9 | 214.7 | 208.8 | 214.6 | 214.5 | top |  |
| 23 | Magnificent Shoulders of the Monkey (15677, suffix 622) | 208.9 |  |  |  | 208.9 | 214.7 | 208.8 | 214.6 | 214.5 | top |  |
| 24 | Theramore Shoulderguards (272957) | 211.8 |  |  |  | 211.8 | 212.8 | 212.0 | 208.3 | 206.0 | top |  |
| 30 | Shadowcraft Spaulders (16708) | 178.6 |  |  | 7.5 | 186.1 | 204.2 | 186.2 | 195.8 | 198.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Pauldrons of Elements (16669) | 188.2 |  |  | 9.3 | 197.4 | 200.0 | 197.5 | 200.9 | 196.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Stormshroud Shoulders (15058) | 175.5 |  |  | 2.4 | 177.9 | 187.1 | 178.0 | 200.1 | 198.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 38 | Mantle of The Five Thunders (227011) | 182.6 |  |  | 7.6 | 190.2 | 192.1 | 190.3 | 187.9 | 185.8 | set partner |  |
| 83 | Dreadmist Mantle (16701) | 120.9 |  |  | 9.3 | 130.2 | 130.4 | 130.3 | 137.7 | 137.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Defias Enforcer's Shoulderpads (276741) | 128.0 |  |  |  | 128.0 | 126.2 | 128.1 | 133.1 | 131.6 | unvalued: set not in the sim |  |
| 86 | Wildheart Spaulders (16718) | 116.2 |  |  | 13.6 | 129.8 | 130.1 | 129.8 | 131.2 | 130.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Magister's Mantle (16689) | 81.8 |  |  | 9.3 | 91.0 | 90.4 | 91.1 | 92.7 | 92.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Devout Mantle (16695) | 66.8 |  |  | 9.3 | 76.0 | 75.5 | 76.1 | 76.2 | 76.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Twilight Cultist Mantle (20406) | 20.0 |  |  |  | 20.0 | 20.5 | 20.0 | 17.9 | 17.4 | unvalued: set not in the sim |  |

## back (27 of 1446 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 178.2 |  |  |  | 178.2 | 196.2 | 178.0 | 207.8 | 210.9 | top, current |  |
| 2 | Stalwart Cloak (272415) | 129.7 |  |  |  | 129.7 | 187.4 | 130.6 | 135.4 | 134.4 | top |  |
| 3 | Redoubt Cloak (18495) | 149.9 |  |  |  | 149.9 | 173.8 | 149.9 | 168.2 | 171.3 | top, guide |  |
| 4 | Stoneskin Gargoyle Cape (13397) | 144.5 |  |  |  | 144.5 | 147.6 | 144.5 | 154.5 | 155.1 | top, guide |  |
| 5 | Bloodmoon Cloak (12967) | 129.2 |  |  |  | 129.2 | 140.3 | 129.2 | 143.8 | 145.0 | top |  |
| 6 | The Emperor's New Cape (11930) | 130.5 |  |  |  | 130.5 | 133.8 | 130.4 | 143.4 | 144.3 | top, guide |  |
| 7 | Predator's Shroud (287044) | 128.5 |  |  |  | 128.5 | 131.6 | 128.4 | 140.5 | 141.6 | top |  |
| 8 | Howler's Furs (272414) | 82.3 |  |  |  | 82.3 | 138.3 | 83.2 | 87.2 | 87.0 | top |  |
| 9 | Cloak of the Tidemistress (276737) | 108.4 |  |  |  | 108.4 | 137.9 | 108.9 | 114.4 | 113.6 | top |  |
| 10 | Shadow Prowler's Cloak (22269) | 124.8 |  |  |  | 124.8 | 129.6 | 124.7 | 135.4 | 137.4 | top |  |
| 11 | Cloak of Warding (18413) | 113.1 |  |  |  | 113.1 | 130.7 | 113.1 | 111.5 | 112.2 | top |  |
| 12 | Cape of the Fire Salamander (11812) | 116.2 |  |  |  | 116.2 | 123.7 | 116.1 | 127.0 | 126.4 | top |  |
| 13 | Fel Cape (279269) | 116.6 |  |  |  | 116.6 | 112.5 | 116.8 | 125.0 | 123.1 | top |  |
| 14 | Cloak of Earth and Sky (279270) | 114.8 |  |  |  | 114.8 | 115.6 | 114.9 | 124.2 | 123.8 | top |  |
| 15 | Master's Cloak of the Defender (10249, suffix 990424) | 109.2 |  |  |  | 109.2 | 122.8 | 109.2 | 120.8 | 122.4 | top |  |
| 16 | Adventurer's Cape of the Defender (10258, suffix 990424) | 109.2 |  |  |  | 109.2 | 122.8 | 109.2 | 120.8 | 122.4 | top |  |
| 17 | Masterwork Cape of the Defender (10267, suffix 990424) | 109.2 |  |  |  | 109.2 | 122.8 | 109.2 | 120.8 | 122.4 | top |  |
| 18 | Supreme Cape of the Defender (15437, suffix 990424) | 109.2 |  |  |  | 109.2 | 122.8 | 109.2 | 120.8 | 122.4 | top |  |
| 19 | Cloak of the Honor Guard (20073) | 109.5 |  |  |  | 109.5 | 110.9 | 109.5 | 118.2 | 118.8 | top |  |
| 20 | High Councillor's Cloak of the Defender (10138, suffix 990244) | 102.5 |  |  |  | 102.5 | 116.1 | 102.5 | 113.4 | 115.1 | top |  |
| 21 | Mighty Cloak of the Defender (10148, suffix 990244) | 102.5 |  |  |  | 102.5 | 116.1 | 102.5 | 113.4 | 115.1 | top |  |
| 22 | Mercurial Cloak of the Defender (10159, suffix 990244) | 102.5 |  |  |  | 102.5 | 116.1 | 102.5 | 113.4 | 115.1 | top |  |
| 23 | Eternal Cloak of the Defender (14331, suffix 990244) | 102.5 |  |  |  | 102.5 | 116.1 | 102.5 | 113.4 | 115.1 | top |  |
| 28 | Graverot Cape (11677) | 106.7 |  |  |  | 106.7 | 108.2 | 106.7 | 114.6 | 114.1 | top |  |
| 29 | Phantasmal Cloak (18689) | 109.8 |  |  |  | 109.8 | 110.6 | 109.8 | 114.2 | 113.7 | top |  |
| 30 | Chromatic Cloak (18509) | 111.7 |  |  |  | 111.7 | 107.3 | 111.9 | 111.8 | 109.2 | top |  |
| 45 | Horseman's Unyielding Shroud (284100) | 95.8 |  |  |  | 95.8 | 96.2 | 95.8 | 104.2 | 104.1 | unvalued: set not in the sim |  |

## chest (34 of 2498 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Scale Breastplate (15141) | 388.9 |  |  |  | 388.9 | 390.4 | 388.9 | 380.7 | 377.2 | top, current |  |
| 2 | Furbolg Rib Protector (280084) | 291.1 |  |  |  | 291.1 | 383.3 | 292.3 | 296.8 | 297.0 | top, guide |  |
| 3 | Beaststalker's Tunic (16674) | 312.9 |  |  | 7.5 | 320.5 | 328.2 | 320.4 | 326.0 | 326.6 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Royal Decorated Armor (11820) | 311.9 |  |  |  | 311.9 | 318.5 | 311.9 | 322.8 | 322.1 | top |  |
| 5 | Savage Gladiator Chain (11726) | 314.6 |  |  |  | 314.6 | 312.6 | 314.8 | 317.5 | 314.9 | top, guide: set not in the sim |  |
| 6 | Scales of the Devourer (282027) | 306.6 |  |  |  | 306.6 | 312.2 | 306.7 | 311.5 | 311.0 | top |  |
| 7 | Songbird Blouse (13378) | 281.0 |  |  |  | 281.0 | 307.8 | 280.9 | 304.2 | 308.3 | top |  |
| 8 | Bloodmail Hauberk (14611) | 281.6 |  |  | 7.2 | 288.8 | 304.0 | 288.7 | 306.3 | 304.8 | top |  |
| 9 | Ogre Forged Hauberk (18530) | 301.7 |  |  |  | 301.7 | 303.6 | 301.7 | 303.4 | 302.3 | top, guide |  |
| 10 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 293.7 |  |  |  | 293.7 | 302.1 | 293.6 | 301.4 | 301.3 | top |  |
| 11 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 293.7 |  |  |  | 293.7 | 302.1 | 293.6 | 301.4 | 301.3 | top |  |
| 12 | Cutthroat Chestguard (276739) | 243.1 |  |  |  | 243.1 | 301.7 | 243.9 | 246.5 | 244.1 | top |  |
| 13 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 292.0 |  |  |  | 292.0 | 300.3 | 291.9 | 299.8 | 299.8 | top |  |
| 14 | Shadowcraft Tunic (16721) | 238.8 |  |  | 7.5 | 246.4 | 299.6 | 246.9 | 258.5 | 261.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Chain of The Five Thunders (227024) | 287.8 |  |  | 7.6 | 295.4 | 291.2 | 295.8 | 292.1 | 288.2 | top |  |
| 16 | Dawn Armor (252483) | 233.3 |  |  |  | 233.3 | 294.0 | 234.1 | 238.0 | 240.5 | top |  |
| 17 | Breastplate of Bloodthirst (12757) | 267.6 |  |  |  | 267.6 | 271.5 | 267.9 | 292.4 | 289.2 | top |  |
| 18 | Breastplate of the Chosen (13090) | 282.0 |  |  |  | 282.0 | 287.5 | 281.9 | 283.9 | 283.7 | top |  |
| 19 | Magnificent Breastplate of the Monkey (15669, suffix 635) | 279.4 |  |  |  | 279.4 | 287.3 | 279.3 | 286.5 | 286.5 | top |  |
| 20 | Impenetrable Breastplate of the Monkey (15660, suffix 635) | 277.7 |  |  |  | 277.7 | 285.6 | 277.6 | 285.0 | 285.0 | top |  |
| 21 | Atal'ai Breastplate of the Monkey (10784, suffix 632) | 272.5 |  |  |  | 272.5 | 279.4 | 272.4 | 279.8 | 279.9 | top |  |
| 22 | Engraved Breastplate of the Monkey (10230, suffix 632) | 266.8 |  |  |  | 266.8 | 274.3 | 266.7 | 273.2 | 273.1 | top |  |
| 23 | Ornate Breastplate of the Monkey (10118, suffix 632) | 263.7 |  |  |  | 263.7 | 271.2 | 263.6 | 270.4 | 270.4 | top |  |
| 24 | Tunic of The Five Thunders (227016) | 262.1 |  |  | 7.6 | 269.7 | 266.7 | 270.0 | 264.8 | 260.6 | top |  |
| 25 | Vest of The Five Thunders (227004) | 255.4 |  |  | 7.6 | 263.0 | 266.7 | 263.3 | 265.7 | 256.9 | set partner |  |
| 32 | Vest of Elements (16666) | 241.6 |  |  | 9.3 | 250.9 | 253.2 | 251.2 | 248.9 | 243.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Defias Enforcer's Chest (287020) | 210.9 |  |  |  | 210.9 | 217.2 | 210.8 | 221.6 | 224.1 | unvalued: set not in the sim |  |
| 92 | Dragonscale Breastplate (8367) | 189.7 |  |  |  | 189.7 | 191.6 | 189.7 | 180.3 | 176.9 | unvalued: unmodelled use |  |
| 94 | Dreadmist Robe (16700) | 160.9 |  |  | 9.3 | 170.2 | 172.3 | 170.3 | 185.8 | 181.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Wildheart Vest (16706) | 151.9 |  |  | 13.6 | 165.5 | 166.4 | 165.5 | 168.0 | 167.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Stormshroud Armor (15056) | 139.1 |  |  | 2.4 | 141.5 | 144.7 | 141.8 | 152.0 | 148.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 141 | Devout Robe (16690) | 129.4 |  |  | 9.3 | 138.7 | 138.7 | 138.7 | 144.4 | 144.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Magister's Robes (16688) | 115.4 |  |  | 9.3 | 124.7 | 124.0 | 124.8 | 127.4 | 127.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 211 | Twilight Cultist Robe (20407) | 26.6 |  |  |  | 26.6 | 27.1 | 26.6 | 23.7 | 23.1 | unvalued: set not in the sim |  |

## wrist (30 of 1471 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Time-Forgotten Bindings (287041) | 134.2 |  |  |  | 134.2 | 192.1 | 135.1 | 138.1 | 136.9 | top |  |
| 2 | Slashclaw Bracers (13211) | 129.2 |  |  |  | 129.2 | 188.4 | 130.0 | 131.1 | 130.9 | top, guide |  |
| 3 | Magistrate's Cuffs (18726) | 159.6 |  |  |  | 159.6 | 183.6 | 159.5 | 176.8 | 179.7 | top |  |
| 4 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 165.6 |  |  |  | 165.6 | 169.9 | 165.5 | 167.7 | 167.3 | top | yes |
| 5 | Blackmist Armguards (12966) | 112.5 |  |  |  | 112.5 | 169.5 | 113.4 | 119.6 | 119.1 | top |  |
| 6 | Forest Stalker's Bracers (19587) | 156.2 |  |  |  | 156.2 | 161.4 | 156.1 | 166.2 | 168.7 | top, current |  |
| 7 | Beaststalker's Bindings (16681) | 151.2 |  |  | 7.5 | 158.8 | 164.0 | 158.7 | 164.4 | 165.4 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Rubicund Armguards (11679) | 157.1 |  |  |  | 157.1 | 160.9 | 157.1 | 164.8 | 164.9 | top, guide |  |
| 9 | Malefic Bracers (18700) | 148.5 |  |  |  | 148.5 | 157.9 | 148.4 | 162.2 | 163.5 | top |  |
| 10 | Demon Howl Wristguards (18394) | 149.8 |  |  |  | 149.8 | 151.8 | 149.8 | 156.4 | 155.2 | top |  |
| 11 | Yeti Hide Bracers (19113) | 138.7 |  |  |  | 138.7 | 141.7 | 138.6 | 149.2 | 150.0 | top |  |
| 12 | Forest Stalker's Bracers (19589) | 137.4 |  |  |  | 137.4 | 142.0 | 137.3 | 146.2 | 148.5 | top |  |
| 13 | Masterwork Bracers of the Monkey (10265, suffix 611) | 141.6 |  |  |  | 141.6 | 145.7 | 141.5 | 147.0 | 147.3 | top |  |
| 14 | Triumphant Bracers of the Monkey (15679, suffix 611) | 140.9 |  |  |  | 140.9 | 145.0 | 140.8 | 146.4 | 146.7 | top |  |
| 15 | Bands of The Five Thunders (227017) | 136.9 |  |  | 7.6 | 144.5 | 145.0 | 144.6 | 145.8 | 144.8 | top |  |
| 16 | Marksman Bands (18296) | 139.0 |  |  |  | 139.0 | 143.5 | 138.9 | 143.6 | 144.2 | top |  |
| 17 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 139.0 |  |  |  | 139.0 | 142.7 | 138.9 | 143.9 | 144.2 | top |  |
| 18 | Mercurial Bracers of the Monkey (10156, suffix 610) | 136.4 |  |  |  | 136.4 | 140.2 | 136.3 | 141.6 | 141.8 | top |  |
| 19 | Magnificent Bracers of the Monkey (15668, suffix 610) | 135.0 |  |  |  | 135.0 | 138.8 | 134.9 | 140.4 | 140.6 | top |  |
| 20 | Lordly Armguards (13135) | 135.2 |  |  |  | 135.2 | 137.8 | 135.2 | 138.1 | 138.2 | top |  |
| 21 | Shadowcraft Bracers (16710) | 119.3 |  |  | 7.5 | 126.9 | 131.5 | 126.8 | 134.7 | 136.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Wristguards of Renown (22204) | 126.1 |  |  |  | 126.1 | 129.2 | 126.0 | 134.7 | 135.9 | top |  |
| 23 | Shamanic Wristguards (280069) | 131.7 |  |  |  | 131.7 | 133.2 | 131.7 | 135.2 | 134.1 | top |  |
| 24 | Bindings of The Five Thunders (227001) | 123.7 |  |  | 7.6 | 131.2 | 133.2 | 131.4 | 135.1 | 130.3 | top |  |
| 28 | Bindings of Elements (16671) | 103.7 |  |  | 9.3 | 113.0 | 130.6 | 113.2 | 112.3 | 111.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Bracers of The Five Thunders (227009) | 115.4 |  |  | 7.6 | 122.9 | 123.9 | 123.0 | 122.2 | 121.1 | set partner |  |
| 77 | Dreadmist Bracers (16703) | 79.9 |  |  | 9.3 | 89.1 | 89.3 | 89.2 | 94.9 | 94.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Magister's Bindings (16683) | 59.1 |  |  | 9.3 | 68.4 | 69.1 | 68.4 | 74.4 | 71.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Devout Bracers (16697) | 60.9 |  |  | 9.3 | 70.2 | 70.4 | 70.2 | 73.8 | 73.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Wildheart Bracers (16714) | 46.8 |  |  | 13.6 | 60.4 | 59.7 | 60.4 | 57.8 | 57.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (34 of 1735 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Voone's Vice Grips (13963) | 208.4 |  |  |  | 208.4 | 297.0 | 209.7 | 214.5 | 214.1 | top, guide |  |
| 2 | Mourning Handguards (279257) | 278.6 |  |  |  | 278.6 | 286.1 | 278.5 | 289.4 | 290.6 | top, current |  |
| 3 | Theramore Gloves (271948) | 236.9 |  |  |  | 236.9 | 244.7 | 236.8 | 253.4 | 256.8 | top |  |
| 4 | Quickdraw Gloves (18377) | 218.3 |  |  |  | 218.3 | 249.9 | 218.2 | 243.4 | 248.0 | top |  |
| 5 | Gauntlets of Deftness (22410) | 235.9 |  |  |  | 235.9 | 243.2 | 235.8 | 239.3 | 240.0 | top, guide |  |
| 6 | Skyfury Gauntlets (20133) | 190.2 |  |  |  | 190.2 | 242.6 | 191.4 | 188.0 | 184.4 | top |  |
| 7 | Gauntlets of The Five Thunders (227006) | 176.9 |  |  | 7.6 | 184.5 | 241.6 | 185.5 | 184.6 | 183.0 | top |  |
| 8 | Theramore Handguards (271950) | 238.9 |  |  |  | 238.9 | 240.8 | 239.1 | 235.9 | 233.1 | top |  |
| 9 | Desertstalkers's Gauntlets (20713) | 229.9 |  |  |  | 229.9 | 235.9 | 229.8 | 237.8 | 238.4 | top |  |
| 10 | Scalegut Clenchers (275616) | 217.8 |  |  |  | 217.8 | 222.8 | 217.7 | 227.1 | 227.0 | top, guide |  |
| 11 | Theramore Gloves (271949) | 199.4 |  |  |  | 199.4 | 206.0 | 199.3 | 212.8 | 215.7 | top |  |
| 12 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 204.9 |  |  |  | 204.9 | 210.8 | 204.8 | 213.1 | 213.5 | top |  |
| 13 | Plaguebat Fur Gloves (18744) | 191.1 |  |  |  | 191.1 | 208.9 | 191.0 | 207.3 | 210.4 | top |  |
| 14 | Molten Fists (11814) | 203.9 |  |  |  | 203.9 | 208.2 | 203.9 | 204.1 | 203.4 | top |  |
| 15 | Gauntlets of Accuracy (18349) | 146.8 |  |  |  | 146.8 | 208.0 | 147.6 | 143.8 | 144.2 | top |  |
| 16 | Storm Gauntlets (12632) | 142.5 | 7.3 |  |  | 149.8 | 206.9 | 150.8 | 146.5 | 144.6 | top |  |
| 17 | Masterwork Gauntlets of the Monkey (10268, suffix 622) | 196.8 |  |  |  | 196.8 | 202.4 | 196.7 | 203.8 | 204.0 | top |  |
| 18 | Triumphant Gauntlets of the Monkey (15682, suffix 622) | 196.8 |  |  |  | 196.8 | 202.4 | 196.7 | 203.8 | 204.0 | top |  |
| 19 | Beaststalker's Gloves (16676) | 190.8 |  |  | 7.5 | 198.3 | 203.5 | 198.2 | 202.3 | 202.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Savage Gladiator Grips (11730) | 197.6 |  |  |  | 197.6 | 201.3 | 197.5 | 203.3 | 203.2 | top, unvalued: set not in the sim |  |
| 21 | Mercurial Gauntlets of the Monkey (10161, suffix 622) | 194.7 |  |  |  | 194.7 | 200.3 | 194.6 | 201.9 | 202.2 | top |  |
| 22 | Theramore Handguards (271951) | 196.7 |  |  |  | 196.7 | 198.3 | 196.8 | 193.7 | 191.4 | top |  |
| 23 | Magnificent Gauntlets of the Monkey (15672, suffix 620) | 188.4 |  |  |  | 188.4 | 193.8 | 188.3 | 195.0 | 195.3 | top |  |
| 26 | Engraved Gauntlets of the Monkey (10232, suffix 620) | 186.3 |  |  |  | 186.3 | 191.7 | 186.2 | 193.1 | 193.5 | top |  |
| 27 | Gauntlets of Elements (16672) | 121.7 |  |  | 9.3 | 131.0 | 182.3 | 131.8 | 125.5 | 123.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Fists of The Five Thunders (227022) | 171.6 |  |  | 7.6 | 179.2 | 174.5 | 179.5 | 176.9 | 174.0 | set partner |  |
| 39 | Bloodmail Gauntlets (14615) | 165.3 |  |  | 7.2 | 172.5 | 168.1 | 172.7 | 170.4 | 167.6 | set partner |  |
| 40 | Dreadmist Wraps (16705) | 106.4 |  |  | 9.3 | 115.7 | 172.4 | 116.5 | 123.2 | 123.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Shadowcraft Gloves (16712) | 151.8 |  |  | 7.5 | 159.3 | 163.6 | 159.2 | 168.0 | 169.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Grasp of The Five Thunders (227014) | 149.4 |  |  | 7.6 | 156.9 | 158.3 | 157.0 | 155.5 | 153.9 | set partner |  |
| 104 | Stormshroud Gloves (21278) | 64.1 |  |  | 2.4 | 66.5 | 117.7 | 67.6 | 61.1 | 58.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 120 | Magister's Gloves (16684) | 79.5 |  |  | 9.3 | 88.8 | 88.7 | 88.8 | 92.3 | 92.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Devout Gloves (16692) | 75.0 |  |  | 9.3 | 84.3 | 84.5 | 84.3 | 87.9 | 87.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Wildheart Gloves (16717) | 48.5 |  |  | 13.6 | 62.1 | 62.2 | 62.1 | 57.8 | 57.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (36 of 1590 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmaw Chain Belt (280067) | 252.6 |  |  |  | 252.6 | 272.0 | 252.5 | 279.4 | 281.2 | top, current |  |
| 2 | Girdle of The Five Thunders (227018) | 172.2 |  |  | 7.6 | 179.7 | 236.4 | 180.7 | 180.2 | 178.9 | top |  |
| 3 | Veilpiercer Girdle (280070) | 203.4 |  |  |  | 203.4 | 235.9 | 203.3 | 223.6 | 228.5 | top |  |
| 4 | Marksman's Girdle (22232) | 162.1 |  |  |  | 162.1 | 224.6 | 162.9 | 162.1 | 163.6 | top |  |
| 5 | Scalegut Belt (275617) | 211.2 |  |  |  | 211.2 | 216.6 | 211.1 | 220.8 | 221.4 | top, guide |  |
| 6 | Dinosaur Hide Belt (287040) | 209.7 |  |  |  | 209.7 | 215.2 | 209.6 | 219.7 | 219.9 | top |  |
| 7 | Sash of the Grand Hunt (22207) | 206.1 |  |  |  | 206.1 | 211.8 | 206.0 | 214.1 | 214.8 | top |  |
| 8 | Nagmara's Whipping Belt (11866) | 183.5 |  |  |  | 183.5 | 213.6 | 183.4 | 202.4 | 206.4 | top |  |
| 9 | Vosh'gajin's Strand (13962) | 179.9 |  |  |  | 179.9 | 207.8 | 180.0 | 206.5 | 208.1 | top |  |
| 10 | Bloodmail Belt (14614) | 194.4 |  |  | 7.2 | 201.6 | 205.5 | 201.5 | 206.9 | 207.5 | top |  |
| 11 | Foresight Girdle of the Monkey (13387, suffix 622) | 194.0 |  |  |  | 194.0 | 199.6 | 194.0 | 201.3 | 201.6 | top |  |
| 12 | Flamescarred Girdle (13526) | 182.6 |  |  |  | 182.6 | 200.4 | 182.6 | 187.6 | 188.0 | top |  |
| 13 | Masterwork Girdle of the Monkey (10269, suffix 622) | 188.9 |  |  |  | 188.9 | 194.3 | 188.8 | 196.7 | 197.1 | top |  |
| 14 | Mercurial Girdle of the Monkey (10154, suffix 622) | 187.8 |  |  |  | 187.8 | 193.2 | 187.7 | 195.8 | 196.2 | top |  |
| 15 | Stormpike Mail Girdle (19092) | 189.3 |  |  |  | 189.3 | 193.9 | 189.3 | 194.8 | 195.1 | top, guide |  |
| 16 | Broodwatcher's Belt (275620) | 184.8 |  |  |  | 184.8 | 187.1 | 184.9 | 192.5 | 191.0 | top |  |
| 17 | Warpwood Binding (18393) | 187.4 |  |  |  | 187.4 | 186.8 | 187.5 | 189.5 | 188.4 | top, guide |  |
| 18 | Triumphant Girdle of the Monkey (15683, suffix 620) | 181.5 |  |  |  | 181.5 | 186.8 | 181.4 | 188.8 | 189.3 | top |  |
| 19 | Frostbite Girdle (14502) | 174.1 |  |  |  | 174.1 | 179.3 | 174.0 | 186.9 | 188.4 | top |  |
| 20 | Magnificent Belt of the Monkey (15673, suffix 620) | 179.7 |  |  |  | 179.7 | 185.0 | 179.7 | 187.3 | 187.8 | top |  |
| 21 | Hivethrasher's Girdle (275614) | 170.8 |  |  |  | 170.8 | 174.2 | 170.7 | 184.8 | 185.1 | top |  |
| 22 | Serpentine Sash (13118) | 168.9 |  |  |  | 168.9 | 173.4 | 168.8 | 181.1 | 182.8 | top |  |
| 29 | Windseeker's Belt (272410) | 173.5 |  |  |  | 173.5 | 173.7 | 173.7 | 174.4 | 173.3 | top |  |
| 30 | Cord of The Five Thunders (227008) | 165.1 |  |  | 7.6 | 172.7 | 168.2 | 173.0 | 170.1 | 167.0 | set partner |  |
| 33 | Sash of The Five Thunders (227010) | 163.6 |  |  | 7.6 | 171.2 | 169.8 | 171.3 | 170.8 | 168.6 | set partner |  |
| 36 | Highlander's Mail Girdle (20044) | 154.7 |  |  | 14.3 | 168.9 | 164.7 | 169.1 | 166.9 | 163.9 | set partner |  |
| 38 | Highlander's Chain Girdle (20043) | 154.1 |  |  | 14.3 | 168.3 | 164.1 | 168.5 | 167.1 | 164.1 | set partner |  |
| 42 | Shadowcraft Belt (16713) | 147.6 |  |  | 7.5 | 155.2 | 159.4 | 155.1 | 164.3 | 166.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Beaststalker's Belt (16680) | 152.7 |  |  | 7.5 | 160.2 | 163.5 | 160.1 | 161.2 | 161.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Cord of Elements (16673) | 126.3 |  |  | 9.3 | 135.6 | 136.7 | 135.6 | 136.1 | 132.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Highlander's Lizardhide Girdle (20046) | 121.8 |  |  | 14.3 | 136.1 | 131.4 | 136.3 | 133.6 | 131.1 | set partner |  |
| 82 | Highlander's Leather Girdle (20045) | 121.2 |  |  | 14.3 | 135.5 | 130.7 | 135.7 | 133.9 | 131.3 | set partner |  |
| 102 | Wildheart Belt (16716) | 99.7 |  |  | 13.6 | 113.3 | 113.5 | 113.3 | 116.1 | 115.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Dreadmist Belt (16702) | 92.1 |  |  | 9.3 | 101.4 | 101.7 | 101.5 | 108.1 | 106.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Magister's Belt (16685) | 75.5 |  |  | 9.3 | 84.8 | 84.5 | 84.9 | 88.6 | 87.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Devout Belt (16696) | 59.7 |  |  | 9.3 | 68.9 | 68.4 | 68.9 | 69.8 | 69.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (33 of 1976 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sentinel's Chain Leggings (22748) | 366.3 |  |  |  | 366.3 | 428.8 | 367.1 | 374.7 | 375.5 | top | yes |
| 2 | Sentinel's Leather Pants (22749) | 345.8 |  |  |  | 345.8 | 350.6 | 345.9 | 365.3 | 366.1 | top |  |
| 3 | Warstrife Leggings (11821) | 310.0 |  |  |  | 310.0 | 349.3 | 309.9 | 352.2 | 356.7 | top |  |
| 4 | Legguards of the Chromatic Defier (12903) | 346.6 |  |  |  | 346.6 | 356.3 | 346.4 | 353.8 | 355.6 | top, guide |  |
| 5 | Tristam Legguards (12964) | 304.6 |  |  |  | 304.6 | 326.5 | 304.5 | 335.8 | 334.6 | top, guide |  |
| 6 | Leggings of Destruction (18524) | 303.3 |  |  |  | 303.3 | 304.3 | 303.4 | 309.9 | 308.1 | top, guide |  |
| 7 | Sentinel's Lizardhide Pants (22750) | 298.6 |  |  |  | 298.6 | 301.5 | 298.6 | 309.1 | 309.4 | top |  |
| 8 | Leggings of Freedom and Sorrow (270115) | 267.3 |  |  |  | 267.3 | 299.1 | 267.2 | 291.2 | 296.5 | top |  |
| 9 | Kilt of The Five Thunders (227005) | 231.1 |  |  | 7.6 | 238.6 | 296.2 | 239.7 | 235.0 | 232.4 | top |  |
| 10 | Savage Gladiator Leggings (11728) | 284.3 |  |  |  | 284.3 | 291.3 | 284.2 | 294.1 | 294.8 | top, unvalued: set not in the sim |  |
| 11 | Plaguehound Leggings (18736) | 227.5 |  |  |  | 227.5 | 292.4 | 228.2 | 239.2 | 242.4 | top |  |
| 12 | Masterwork Legplates of the Monkey (10273, suffix 638) | 277.1 |  |  |  | 277.1 | 285.2 | 277.0 | 286.6 | 287.0 | top |  |
| 13 | Bloodmail Legguards (14612) | 268.4 |  |  | 7.2 | 275.6 | 280.1 | 275.5 | 280.4 | 280.3 | top |  |
| 14 | Mercurial Legguards of the Monkey (10162, suffix 635) | 266.6 |  |  |  | 266.6 | 274.3 | 266.5 | 275.1 | 275.4 | top |  |
| 15 | Triumphant Legplates of the Monkey (15685, suffix 635) | 266.6 |  |  |  | 266.6 | 274.3 | 266.5 | 275.1 | 275.4 | top |  |
| 16 | Blademaster Leggings (12963) | 197.6 |  |  |  | 197.6 | 274.5 | 198.6 | 230.2 | 229.3 | top |  |
| 17 | Magnificent Leggings of the Monkey (15676, suffix 635) | 263.5 |  |  |  | 263.5 | 271.1 | 263.4 | 272.3 | 272.7 | top |  |
| 18 | Cured Staghide Leggings (276339) | 237.8 |  |  |  | 237.8 | 272.0 | 237.7 | 259.0 | 264.5 | top |  |
| 19 | Beaststalker's Pants (16678) | 255.2 |  |  | 7.5 | 262.7 | 270.8 | 262.6 | 264.7 | 266.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Legplates of The Five Thunders (227020) | 252.5 |  |  | 7.6 | 260.1 | 261.2 | 260.2 | 260.3 | 258.3 | top |  |
| 21 | Impenetrable Legguards of the Monkey (15665, suffix 632) | 253.0 |  |  |  | 253.0 | 260.2 | 252.9 | 260.9 | 261.1 | top |  |
| 22 | Engraved Leggings of the Monkey (10236, suffix 632) | 251.6 |  |  |  | 251.6 | 258.8 | 251.5 | 259.6 | 259.9 | top |  |
| 23 | Silvermoon Leggings (18378) | 254.3 |  |  |  | 254.3 | 258.4 | 254.5 | 258.6 | 254.7 | top |  |
| 25 | Searingscale Leggings (11749) | 249.1 |  |  |  | 249.1 | 254.5 | 249.0 | 249.4 | 248.6 | top |  |
| 30 | Shadowcraft Pants (16709) | 221.7 |  |  | 7.5 | 229.2 | 237.3 | 229.1 | 242.6 | 245.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Defias Enforcer's Legguards (276746) | 173.3 |  |  |  | 173.3 | 235.2 | 174.0 | 170.1 | 170.9 | unvalued: set not in the sim |  |
| 40 | Leggings of The Five Thunders (227012) | 223.1 |  |  | 7.6 | 230.7 | 232.9 | 230.7 | 228.4 | 226.0 | set partner |  |
| 78 | Kilt of Elements (16668) | 176.5 |  |  | 9.3 | 185.8 | 187.9 | 185.9 | 181.5 | 176.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Magister's Leggings (16687) | 120.4 |  |  | 9.3 | 129.6 | 180.3 | 130.4 | 135.3 | 135.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Wildheart Kilt (16719) | 160.3 |  |  | 13.6 | 173.9 | 174.1 | 173.9 | 178.7 | 178.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Dreadmist Leggings (16699) | 129.7 |  |  | 9.3 | 138.9 | 139.3 | 139.0 | 146.5 | 146.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Stormshroud Pants (15057) | 130.5 |  |  | 2.4 | 132.9 | 135.9 | 133.2 | 144.3 | 141.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 130 | Devout Skirt (16694) | 112.6 |  |  | 9.3 | 121.9 | 122.1 | 121.9 | 127.3 | 127.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (35 of 1644 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ash Covered Boots (18716) | 237.0 |  |  |  | 237.0 | 264.6 | 236.9 | 270.1 | 273.5 | top |  |
| 2 | Bloodmail Boots (14616) | 199.1 |  |  | 7.2 | 206.3 | 265.5 | 207.1 | 207.7 | 207.3 | top |  |
| 3 | Highlander's Chain Greaves (20050) | 237.8 |  |  | 14.3 | 252.1 | 258.2 | 252.0 | 259.5 | 259.8 | top, guide | yes |
| 4 | Highlander's Mail Greaves (20051) | 237.8 |  |  | 14.3 | 252.1 | 258.2 | 252.0 | 259.5 | 259.8 | top |  |
| 5 | Drudge Boots (21532) | 240.1 |  |  |  | 240.1 | 244.2 | 240.0 | 253.9 | 255.6 | top |  |
| 6 | Flame Walkers (18047) | 235.0 |  |  |  | 235.0 | 250.6 | 234.9 | 246.6 | 244.2 | top |  |
| 7 | Windreaver Greaves (13967) | 177.8 |  |  |  | 177.8 | 240.1 | 178.5 | 175.7 | 176.7 | top |  |
| 8 | Octoclaw Chain Boots (280017) | 227.8 |  |  |  | 227.8 | 232.7 | 227.8 | 233.8 | 233.5 | top |  |
| 9 | Beaststalker's Boots (16675) | 214.1 |  |  | 7.5 | 221.6 | 228.9 | 221.5 | 226.6 | 227.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Timmy's Galoshes (13402) | 220.8 |  |  |  | 220.8 | 227.2 | 220.7 | 226.1 | 226.8 | top, guide |  |
| 11 | Boots of Ferocity (22472) | 203.4 |  |  |  | 203.4 | 225.8 | 203.3 | 220.0 | 223.7 | top |  |
| 12 | Highlander's Leather Boots (20052) | 200.4 |  |  | 14.3 | 214.7 | 219.6 | 214.7 | 224.2 | 224.7 | top |  |
| 13 | Savage Gladiator Greaves (11731) | 216.2 |  |  |  | 216.2 | 221.8 | 216.1 | 222.7 | 223.4 | top, guide: set not in the sim |  |
| 14 | Swiftdart Battleboots (13284) | 214.2 |  |  |  | 214.2 | 220.3 | 214.1 | 219.4 | 220.1 | top, guide |  |
| 15 | Greaves of Withering Despair (22240) | 160.3 |  |  |  | 160.3 | 217.5 | 161.3 | 159.3 | 157.6 | top |  |
| 16 | Highlander's Lizardhide Boots (20053) | 192.3 |  |  | 14.3 | 206.5 | 210.0 | 206.5 | 214.6 | 214.5 | top |  |
| 17 | Dawn Treaders (19052) | 197.7 |  |  |  | 197.7 | 202.6 | 197.7 | 212.1 | 213.5 | top |  |
| 18 | Ravasaur Hide Footpads (279905) | 189.5 |  |  |  | 189.5 | 212.7 | 189.4 | 204.6 | 207.5 | top |  |
| 19 | Heavy Timbermaw Boots (19048) | 205.4 |  |  |  | 205.4 | 208.0 | 205.4 | 211.9 | 210.0 | top |  |
| 20 | Masterwork Boots of the Monkey (10270, suffix 622) | 204.1 |  |  |  | 204.1 | 209.8 | 204.0 | 210.2 | 210.3 | top |  |
| 21 | Triumphant Sabatons of the Monkey (15678, suffix 622) | 204.1 |  |  |  | 204.1 | 209.8 | 204.0 | 210.2 | 210.3 | top |  |
| 22 | Mercurial Greaves of the Monkey (10155, suffix 622) | 202.0 |  |  |  | 202.0 | 207.7 | 201.9 | 208.4 | 208.5 | top |  |
| 23 | Coal Miner Boots (18043) | 190.8 |  |  |  | 190.8 | 208.4 | 190.8 | 204.0 | 205.5 | top |  |
| 24 | Treads of The Five Thunders (227023) | 196.1 |  |  | 7.6 | 203.7 | 204.6 | 203.8 | 203.4 | 201.8 | top |  |
| 26 | Odious Greaves (18379) | 199.8 |  |  |  | 199.8 | 201.7 | 199.8 | 204.0 | 202.2 | top |  |
| 27 | Shadowcraft Boots (16711) | 171.8 |  |  | 7.5 | 179.3 | 202.6 | 179.5 | 189.1 | 191.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Slippers of The Five Thunders (227007) | 190.6 |  |  | 7.6 | 198.2 | 199.2 | 198.4 | 196.3 | 194.3 | set partner |  |
| 49 | Greaves of The Five Thunders (227015) | 169.5 |  |  | 7.6 | 177.1 | 178.8 | 177.1 | 174.7 | 172.9 | set partner |  |
| 83 | Dreadmist Sandals (16704) | 125.2 |  |  | 9.3 | 134.4 | 135.3 | 134.5 | 144.4 | 144.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Boots of Elements (16670) | 131.0 |  |  | 9.3 | 140.2 | 143.6 | 140.3 | 134.0 | 133.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Defias Enforcer's Prowlers (287021) | 133.2 |  |  |  | 133.2 | 134.3 | 133.2 | 141.6 | 140.9 | unvalued: set not in the sim |  |
| 111 | Wildheart Boots (16715) | 105.1 |  |  | 13.6 | 118.7 | 119.6 | 118.7 | 121.4 | 120.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Stormcloth Boots (10039) | 90.4 |  |  |  | 90.4 | 90.6 | 90.7 | 95.5 | 95.1 | unvalued: set not in the sim |  |
| 136 | Devout Sandals (16691) | 81.0 |  |  | 9.3 | 90.3 | 90.6 | 90.3 | 94.4 | 94.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Magister's Boots (16682) | 78.3 |  |  | 9.3 | 87.5 | 87.4 | 87.6 | 90.1 | 89.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (28 of 960 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cutthroat's Signet (272408) | 108.2 |  |  |  | 108.2 | 168.0 | 109.0 | 119.2 | 121.3 | top, current | yes |
| 2 | Ring of Awareness (272409) | 131.5 |  |  |  | 131.5 | 160.7 | 131.5 | 150.8 | 155.6 | top |  |
| 3 | Band of the Steadfast Hero (22331) | 125.5 |  |  |  | 125.5 | 148.4 | 125.4 | 143.6 | 147.3 | top |  |
| 4 | Ezra's Seal of Authenticity (276396) | 123.1 |  |  |  | 123.1 | 139.5 | 123.0 | 146.0 | 148.2 | top |  |
| 5 | Drakeclaw Band of Eluding (10795, suffix 1769) | 115.9 |  |  |  | 115.9 | 143.8 | 115.8 | 143.4 | 147.5 | top, current | yes |
| 5 | Drakeclaw Band of the Monkey (10795, suffix 610) | 119.0 |  |  |  | 119.0 | 134.7 | 118.9 | 134.6 | 137.9 | top |  |
| 6 | Myrmidon's Signet (2246) | 128.1 |  |  |  | 128.1 | 130.3 | 128.1 | 143.6 | 145.1 | top, guide |  |
| 7 | Don Julio's Band (19325) | 85.5 |  |  |  | 85.5 | 136.2 | 86.5 | 91.8 | 90.4 | top |  |
| 8 | Venomvessel Ring (280015) | 71.1 |  |  |  | 71.1 | 133.4 | 72.1 | 79.3 | 79.4 | top |  |
| 9 | Ring of Demonic Potency (18315) | 107.8 |  |  |  | 107.8 | 131.0 | 107.8 | 124.2 | 127.6 | top |  |
| 10 | Naglering (11669) | 112.9 | -0.8 |  |  | 112.1 | 129.3 | 112.1 | 123.6 | 125.6 | top |  |
| 11 | Band of Flesh (13373) | 116.3 |  |  |  | 116.3 | 118.0 | 116.2 | 127.8 | 128.2 | top |  |
| 12 | Innervating Band (18701) | 105.4 |  |  |  | 105.4 | 109.7 | 105.3 | 117.3 | 119.6 | top |  |
| 13 | Rune Band of Wizardry (22339) | 62.1 |  |  |  | 62.1 | 118.0 | 63.1 | 67.1 | 67.1 | top |  |
| 14 | Opal Ring of the Defender (11980, suffix 990423) | 101.0 |  |  |  | 101.0 | 114.4 | 101.0 | 114.8 | 116.8 | top |  |
| 15 | Prismatic Band of the Defender (12017, suffix 990423) | 101.0 |  |  |  | 101.0 | 114.4 | 101.0 | 114.8 | 116.8 | top |  |
| 16 | Ouroboros Ring (260216) | 110.5 |  |  |  | 110.5 | 111.7 | 110.5 | 116.7 | 116.1 | top |  |
| 17 | Peridot Circle of the Defender (11979, suffix 990424) | 95.7 |  |  |  | 95.7 | 109.1 | 95.7 | 108.8 | 110.7 | top |  |
| 18 | Vermilion Band of the Defender (11992, suffix 990424) | 95.7 |  |  |  | 95.7 | 109.1 | 95.7 | 108.8 | 110.7 | top |  |
| 19 | Granite Ring of the Defender (12005, suffix 990424) | 95.7 |  |  |  | 95.7 | 109.1 | 95.7 | 108.8 | 110.7 | top |  |
| 20 | Jungle Ring of the Defender (12016, suffix 990424) | 95.7 |  |  |  | 95.7 | 109.1 | 95.7 | 108.8 | 110.7 | top |  |
| 21 | Protector's Band (19514) | 96.8 |  |  |  | 96.8 | 99.3 | 96.7 | 107.2 | 109.2 | top |  |
| 24 | Dark Iron Ring of Eluding (11945, suffix 1766) | 80.7 |  |  |  | 80.7 | 95.5 | 80.6 | 102.8 | 104.7 | top |  |
| 25 | Arctic Ring of Eluding (12014, suffix 1766) | 80.7 |  |  |  | 80.7 | 95.5 | 80.6 | 102.8 | 104.7 | top |  |
| 27 | Theramore Signet (271908) | 92.2 |  |  |  | 92.2 | 92.8 | 92.2 | 104.3 | 104.4 | top |  |
| 33 | Ring of Protection (15855) | 99.6 |  |  |  | 99.6 | 101.2 | 99.6 | 100.5 | 99.3 | top |  |
| 97 | Signet of the Soulless Rider (284102) | 19.7 |  |  |  | 19.7 | 46.8 | 20.1 | 20.4 | 21.0 | unvalued: set not in the sim |  |
| 123 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (50 of 104 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Flamebreak Talisman (280071) | 39.1 | 120.2 |  |  | 159.2 | 159.4 | 159.2 | 153.7 | 152.6 | top, current | yes |
| 2 | Adaptive Combat Assistant (272437) | 53.2 | 73.5 |  |  | 126.7 | 157.1 | 126.3 | 131.8 | 109.9 | top |  |
| 3 | Stormpike Insignia Rank 6 (17904) | 107.7 |  |  |  | 107.7 | 133.7 | 107.5 | 146.8 | 148.5 | top, guide: unmodelled use | yes |
| 4 | Defender's Grip Stabilizer (272440) | 101.8 |  |  |  | 101.8 | 143.6 | 101.7 | 118.5 | 124.9 | top, guide |  |
| 5 | Chained Essence of Eranikus (10455) | 0.0 | 107.5 |  |  | 107.5 | 107.5 | 107.5 | 107.5 | 107.5 | top, guide |  |
| 6 | The Lion Horn of Stormwind (14557) | 62.6 |  |  |  | 62.6 | 88.4 | 62.6 | 72.9 | 76.8 | top |  |
| 7 | Darkmoon Card: Heroism (19287) | 0.0 | 86.1 |  |  | 86.1 | 86.1 | 86.1 | 86.1 | 86.1 | top |  |
| 8 | Smotts' Compass (4130) | 53.8 |  |  |  | 53.8 | 66.8 | 53.8 | 73.4 | 74.3 | top |  |
| 9 | Mark of Tyranny (13966) | 53.8 |  |  |  | 53.8 | 66.8 | 53.8 | 73.4 | 74.3 | top, guide |  |
| 10 | Stormpike Insignia Rank 3 (17901) | 53.8 |  |  |  | 53.8 | 66.8 | 53.8 | 73.4 | 74.3 | top, unvalued: unmodelled use |  |
| 11 | Stormpike Insignia Rank 4 (17902) | 53.8 |  |  |  | 53.8 | 66.8 | 53.8 | 73.4 | 74.3 | top, unvalued: unmodelled use |  |
| 12 | Stormpike Insignia Rank 5 (17903) | 53.8 |  |  |  | 53.8 | 66.8 | 53.8 | 73.4 | 74.3 | top, unvalued: unmodelled use |  |
| 13 | Arena Grand Master (19024) | 53.8 |  |  |  | 53.8 | 66.8 | 53.8 | 73.4 | 74.3 | top, unvalued: unmodelled use |  |
| 14 | Talisman of Arathor (20071) | 63.7 |  |  |  | 63.7 | 64.4 | 63.7 | 72.4 | 72.5 | top, unvalued: unmodelled use |  |
| 15 | Volunteer's Lucky Seal (271906) | 62.6 |  |  |  | 62.6 | 62.9 | 62.6 | 68.2 | 68.0 | top |  |
| 16 | Shen'dralar Relic (277559) | 64.4 |  |  |  | 64.4 | 64.5 | 64.4 | 68.1 | 67.7 | top |  |
| 17 | Smolderweb's Eye (13213) | 12.3 |  |  |  | 12.3 | 67.8 | 13.2 | 12.1 | 12.1 | top |  |
| 18 | Fingerbreaker Stamp (276743) | 47.0 |  |  |  | 47.0 | 66.3 | 46.9 | 54.7 | 57.6 | top |  |
| 19 | Force of Will (11810) | 31.3 | 20.5 |  |  | 51.8 | 64.7 | 51.7 | 56.9 | 58.9 | top |  |
| 20 | Talisman of Arathor (21117) | 53.0 |  |  |  | 53.0 | 53.7 | 53.0 | 60.4 | 60.4 | top, unvalued: unmodelled use |  |
| 21 | Heart of Wyrmthalak (22321) | 29.9 | 30.0 |  |  | 59.9 | 60.0 | 59.9 | 55.6 | 54.8 | top |  |
| 22 | Enriched Seal (271903) | 52.2 |  |  |  | 52.2 | 53.0 | 52.2 | 59.5 | 59.6 | top |  |
| 29 | Hyper-Radiant Flame Reflector (18638) | 41.4 |  |  |  | 41.4 | 41.6 | 41.4 | 35.5 | 34.4 | unvalued: unmodelled use |  |
| 34 | Cannonball Runner (13382) | 6.0 |  |  |  | 6.0 | 33.9 | 6.4 | 6.0 | 6.0 | unvalued: unmodelled use |  |
| 50 | Vigilance Charm (18370) | 10.0 |  |  |  | 10.0 | 9.4 | 10.0 | 10.6 | 10.9 | guide |  |
| 57 | Heart of Noxxion (17744) | 1.0 |  |  |  | 1.0 | 0.0 | 1.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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
| 83 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (33 of 577 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 609.2 |  |  | 609.2 | 609.2 | 609.2 | 609.2 | 609.2 | top, current |  |
| 2 | Greenhammer (279261) | 106.3 |  | 187.3 |  | 293.6 | 352.3 | 294.4 | 305.4 | 306.6 | top, guide |  |
| 3 | Bagh Nakh (250618) | 76.5 |  | 183.3 |  | 259.8 | 263.3 | 259.7 | 268.0 | 270.0 | top |  |
| 4 | Guerrilla's Jagged Mace (271936) | 73.3 |  | 164.1 |  | 237.4 | 238.0 | 237.4 | 247.1 | 247.2 | top |  |
| 5 | Demon's Claw of the Channeler (15240, suffix 990630) | 104.8 |  | 118.1 |  | 222.9 | 221.2 | 223.5 | 228.1 | 228.0 | top |  |
| 6 | Hurley's Tankard (18044) | 82.8 |  | 133.5 |  | 216.2 | 218.3 | 216.2 | 226.8 | 227.6 | top |  |
| 7 | Mass of McGowan (13006) | 63.1 |  | 155.7 |  | 218.8 | 218.8 | 218.8 | 226.6 | 227.0 | top |  |
| 8 | Willey's Back Scratcher (22404) | 70.6 |  | 146.0 |  | 216.6 | 216.9 | 216.6 | 225.7 | 225.8 | top |  |
| 9 | Bone Slicing Hatchet (18737) | 76.5 |  | 137.6 |  | 214.1 | 217.6 | 214.0 | 222.4 | 224.3 | top |  |
| 10 | Hammer of the Vesper (18683) | 71.7 |  | 143.0 |  | 214.7 | 215.0 | 214.7 | 223.9 | 224.2 | top |  |
| 11 | Timeworn Mace (18376) | 82.7 |  | 133.7 |  | 216.3 | 217.0 | 216.3 | 222.9 | 222.7 | top |  |
| 12 | Mastersmith's Hammer (18048) | 133.3 |  | 34.5 |  | 167.8 | 221.6 | 169.4 | 173.8 | 173.6 | top |  |
| 13 | Felstone Reaver of the Channeler (15239, suffix 990622) | 94.5 |  | 119.8 |  | 214.2 | 212.7 | 214.8 | 218.9 | 218.8 | top |  |
| 14 | Well Balanced Axe (18347) | 90.0 |  | 108.3 |  | 198.3 | 201.6 | 198.3 | 208.8 | 210.5 | top |  |
| 15 | Ironfoe (11684) | 0.0 | 71.5 | 131.6 |  | 203.0 | 203.0 | 203.0 | 203.0 | 203.0 | top, guide |  |
| 16 | Cinderedge Crescent (280029) | 66.3 |  | 124.3 |  | 190.6 | 188.1 | 190.7 | 197.5 | 196.9 | top |  |
| 17 | Ancient Mattock (287045) | 42.1 |  | 145.5 |  | 187.6 | 188.2 | 187.6 | 193.4 | 193.5 | top |  |
| 18 | Guerrilla's Jagged Mace (271937) | 62.2 |  | 120.9 |  | 183.1 | 183.6 | 183.1 | 191.4 | 191.5 | top |  |
| 19 | Corpse Harvester of the Channeler (15237, suffix 990614) | 90.5 |  | 95.4 |  | 185.9 | 184.5 | 186.4 | 190.7 | 190.6 | top |  |
| 20 | Warlord's Axe of the Channeler (15238, suffix 990622) | 94.5 |  | 89.6 |  | 184.1 | 182.6 | 184.7 | 188.8 | 188.6 | top |  |
| 21 | Blesswind Hammer of the Channeler (15229, suffix 990614) | 90.5 |  | 92.4 |  | 182.9 | 181.5 | 183.4 | 187.7 | 187.5 | top |  |
| 24 | Might of Hakkar (10838) | 64.2 |  | 92.3 |  | 156.5 | 185.2 | 156.9 | 164.6 | 164.7 | top |  |
| 42 | Hand of Edward the Odd (2243) | 101.8 | 3.1 | 50.7 |  | 155.6 | 151.3 | 156.5 | 153.4 | 153.3 | guide |  |
| 45 | Fist of Stone (17733) | 58.2 |  | 85.0 |  | 143.2 | 143.9 | 143.2 | 151.2 | 151.2 | unvalued: unmodelled chance on hit |  |
| 71 | Masterwork Stormhammer (12794) | 0.0 | 13.6 | 110.4 |  | 124.0 | 124.0 | 124.0 | 124.0 | 124.0 | guide |  |
| 72 | Demonfork (12621) | 0.0 |  | 123.3 |  | 123.3 | 123.3 | 123.3 | 123.3 | 123.3 | unvalued: unmodelled chance on hit |  |
| 81 | Serenity (12781) | 0.0 |  | 108.0 |  | 108.0 | 108.0 | 108.0 | 108.0 | 108.0 | unvalued: unmodelled chance on hit |  |
| 86 | Hurd Smasher (13198) | 0.0 |  | 102.8 |  | 102.8 | 102.8 | 102.8 | 102.8 | 102.8 | unvalued: unmodelled chance on hit |  |
| 97 | Fist of Stone (17943) | 13.8 |  | 81.2 |  | 95.0 | 95.3 | 95.0 | 93.5 | 93.2 | unvalued: unmodelled chance on hit |  |
| 103 | Fist of the Damned (10804) | 15.7 |  | 67.1 |  | 82.8 | 89.2 | 82.7 | 85.3 | 86.3 | unvalued: unmodelled chance on hit |  |
| 140 | Keris of Zul'Serak (12582) | 0.0 | 6.7 | 20.7 |  | 27.4 | 27.4 | 27.4 | 27.4 | 27.4 | guide |  |
| 151 | Julie's Dagger (6660) | 0.0 |  | 2.9 |  | 2.9 | 2.9 | 2.9 | 2.9 | 2.9 | unvalued: unmodelled chance on hit |  |
| 154 | Enchanted Azsharite Felbane Dagger (10697) | 7.8 |  | -7.5 |  | 0.3 | -0.2 | 0.3 | 0.7 | 0.8 | unvalued: unmodelled use |  |

## offhand (37 of 2045 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Evergreen Shield (279262) | 989.5 |  |  |  | 989.5 | 997.0 | 989.7 | 919.7 | 905.7 | top, top shield, current |  |
| 2 | Draconian Deflector (12602) | 902.6 |  |  |  | 902.6 | 945.9 | 902.6 | 848.8 | 842.6 | top, top shield |  |
| 3 | The Immovable Object (19321) | 907.0 |  |  |  | 907.0 | 916.3 | 907.0 | 850.4 | 843.3 | top, top shield |  |
| 4 | Antique Bulwark (281637) | 843.0 |  |  |  | 843.0 | 879.5 | 842.9 | 798.4 | 792.3 | top, top shield |  |
| 5 | Darrowshire Strongguard (14002) | 851.3 |  |  |  | 851.3 | 877.6 | 851.2 | 793.5 | 785.3 | top, top shield |  |
| 6 | Observer's Shield (18485) | 807.1 |  |  |  | 807.1 | 873.1 | 808.0 | 745.0 | 734.6 | top, top shield |  |
| 7 | Skullflame Shield (1168) | 827.4 | 29.1 |  |  | 856.5 | 867.9 | 856.5 | 780.3 | 768.1 | top, top shield, guide |  |
| 8 | Sacred Protector (16998) | 845.7 |  |  |  | 845.7 | 856.6 | 845.7 | 788.4 | 777.9 | top, top shield |  |
| 9 | Avalanchion's Stony Hide (18673) | 826.8 |  |  |  | 826.8 | 836.5 | 826.8 | 775.8 | 767.8 | top, top shield |  |
| 10 | Draconian Aegis of the Legion (22336) | 824.1 |  |  |  | 824.1 | 834.3 | 824.3 | 759.6 | 748.9 | top, top shield |  |
| 11 | Husk of Nerub'enkan (13529) | 815.4 |  |  |  | 815.4 | 831.6 | 815.4 | 756.7 | 747.2 | top |  |
| 12 | Raptorscale Bulwark (280014) | 815.6 |  |  |  | 815.6 | 831.1 | 815.6 | 758.0 | 748.3 | top |  |
| 13 | Burrow Barricade (274418) | 819.3 |  |  |  | 819.3 | 830.7 | 819.3 | 762.9 | 752.1 | top |  |
| 14 | Masterwork Shield of the Defender (10271, suffix 990423) | 807.1 |  |  |  | 807.1 | 830.0 | 807.1 | 757.8 | 750.2 | top |  |
| 15 | Hyperion Shield of the Defender (10367, suffix 990423) | 807.1 |  |  |  | 807.1 | 830.0 | 807.1 | 757.8 | 750.2 | top |  |
| 16 | Exalted Shield of the Defender (14982, suffix 990423) | 807.1 |  |  |  | 807.1 | 830.0 | 807.1 | 757.8 | 750.2 | top |  |
| 17 | Triumphant Shield of the Defender (15687, suffix 990423) | 807.1 |  |  |  | 807.1 | 830.0 | 807.1 | 757.8 | 750.2 | top |  |
| 18 | Intricately Runed Shield (18696) | 820.0 |  |  |  | 820.0 | 828.0 | 820.0 | 764.0 | 757.6 | top, top shield |  |
| 19 | Crest of Supremacy (10835) | 800.3 |  |  |  | 800.3 | 827.2 | 800.3 | 752.0 | 745.9 | top |  |
| 20 | Argent Defender (13243) | 815.5 |  |  |  | 815.5 | 826.6 | 815.5 | 755.3 | 744.7 | top |  |
| 21 | Rattlecage Buckler (14528) | 811.4 |  |  |  | 811.4 | 821.4 | 811.4 | 748.0 | 737.6 | top |  |
| 28 | Bloodfur Bulwark (280063) | 767.8 |  |  |  | 767.8 | 798.8 | 767.8 | 785.4 | 756.4 | top, top shield |  |
| 39 | Barrier Shield (18499) | 742.4 |  |  |  | 742.4 | 772.2 | 742.4 | 753.0 | 725.0 | top |  |
| 85 | Insurgent's Manifesto (271932) | 104.5 |  |  |  | 104.5 | 105.0 | 104.6 | 116.7 | 116.8 | top held |  |
| 86 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 100.6 |  |  |  | 100.6 | 104.1 | 100.6 | 112.6 | 114.2 | top held |  |
| 87 | Master's Rod of the Monkey (15942, suffix 614) | 100.6 |  |  |  | 100.6 | 104.1 | 100.6 | 112.6 | 114.2 | top held |  |
| 88 | Eternal Rod of the Monkey (15989, suffix 614) | 100.6 |  |  |  | 100.6 | 104.1 | 100.6 | 112.6 | 114.2 | top held |  |
| 89 | Elegant Scepter of the Monkey (15940, suffix 611) | 91.5 |  |  |  | 91.5 | 94.6 | 91.4 | 102.3 | 103.9 | top held |  |
| 90 | Bonecaster's Star of the Monkey (15986, suffix 611) | 91.5 |  |  |  | 91.5 | 94.6 | 91.4 | 102.3 | 103.9 | top held |  |
| 91 | Astral Orb of the Monkey (15987, suffix 611) | 91.5 |  |  |  | 91.5 | 94.6 | 91.4 | 102.3 | 103.9 | top held |  |
| 92 | Resplendent Orb of the Monkey (15988, suffix 611) | 91.5 |  |  |  | 91.5 | 94.6 | 91.4 | 102.3 | 103.9 | top held |  |
| 93 | Tome of Knowledge (13385) | 88.4 |  |  |  | 88.4 | 90.0 | 88.4 | 97.5 | 99.0 | top held |  |
| 94 | Brightly Glowing Stone (18523) | 86.7 |  |  |  | 86.7 | 87.2 | 86.8 | 96.7 | 96.8 | top held |  |
| 102 | Skull of Burning Shadows (13524) | 34.9 |  |  |  | 34.9 | 90.9 | 35.8 | 31.8 | 31.2 | top held |  |
| 113 | Book of the Dead (13353) | 55.5 |  |  |  | 55.5 | 55.3 | 55.5 | 61.2 | 61.5 | unvalued: unmodelled use |  |
| 115 | Furbolg Medicine Pouch (16768) | 53.0 |  |  |  | 53.0 | 53.7 | 53.0 | 60.4 | 60.4 | unvalued: unmodelled use |  |
| 154 | Lapidis Tankard of Tidesippe (4696) | -53.8 |  |  |  | -53.8 | -57.7 | -53.7 | -59.3 | -61.3 | unvalued: unmodelled use |  |

## ranged (7 of 7 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | 16.0 | 16.0 | top, current |  |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

