# Shortlist: druid_bear_balanced

Made 2026-12-11 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `f38dd0854525e54e0d1d`, in 3m25s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.3% (below 8% hit), Defense 369.0 (below 440 Defense).

Final set: hit 7.3% (below 8% hit), Defense 369.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 50.2011, Crit 40.4781, Hit 30.6350, Dodge 16.1803, Strength 3.7580, Agility 3.5992
- below 8% hit: Hit 77.1724, Expertise 49.2342, Crit 34.3689, Dodge 14.6242, Strength 3.6093, Agility 3.1459
- above 8% hit: Expertise 37.7105, Crit 36.8679, Dodge 13.4910, Strength 3.8059, Agility 3.3831, Defense 2.9827
- below 440 Defense: Expertise 47.9165, Crit 42.1748, Dodge 30.6977, Hit 25.8179, Agility 4.1727, Strength 3.7754
- above 440 Defense: Expertise 46.2212, Crit 41.2223, Hit 24.0883, Dodge 21.5205, Agility 3.7827, Strength 3.7823

## head (35 of 1248 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Roostkeeper's Visage (278273) | 307.0 |  |  |  | 307.0 | 289.1 | 282.4 | 285.7 | 276.3 | top, current | yes |
| 2 | Mask of Festering Madness (278237) | 261.2 |  |  |  | 261.2 | 297.7 | 212.2 | 252.3 | 234.9 | top |  |
| 3 | Mask of the Dreadmother (278936) | 295.2 |  |  |  | 295.2 | 273.0 | 279.4 | 284.7 | 271.7 | top |  |
| 4 | Mask of the Unforgiven (13404) | 215.2 |  |  |  | 215.2 | 294.3 | 145.0 | 193.1 | 183.8 | top, guide |  |
| 5 | Feralheart Cap (226792) | 273.0 |  |  | 14.1 | 287.1 | 265.4 | 274.2 | 281.5 | 270.2 | top |  |
| 6 | Feralheart Faceguard (226801) | 270.8 |  |  | 14.1 | 284.9 | 266.3 | 270.6 | 270.6 | 260.5 | top, guide |  |
| 7 | Outlaw's Collar (279253) | 284.9 |  |  |  | 284.9 | 257.3 | 264.7 | 279.3 | 264.0 | top, guide |  |
| 8 | Grovekeeper Headdress (280986) | 253.6 |  |  | 22.4 | 276.1 | 258.8 | 261.1 | 272.5 | 255.8 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 9 | Grovekeeper Antlers (280992) | 252.4 |  |  | 17.6 | 270.0 | 253.9 | 260.7 | 260.0 | 250.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Warbear Helm (252485) | 267.6 |  |  |  | 267.6 | 249.4 | 254.8 | 256.1 | 245.1 | top, guide |  |
| 11 | Scarlet Executioner's Guise (284086) | 202.3 |  |  |  | 202.3 | 266.0 | 157.2 | 182.4 | 177.6 | top |  |
| 12 | Eye of Rend (12587) | 239.9 |  |  |  | 239.9 | 245.9 | 214.0 | 224.1 | 217.9 | top |  |
| 13 | Grovekeeper Cowl (280998) | 165.0 |  |  | 30.0 | 195.1 | 234.4 | 157.9 | 171.3 | 164.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 14 | Shadowcraft Cap (16707) | 208.0 |  |  | 19.3 | 227.3 | 210.9 | 216.0 | 222.4 | 210.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Tattered Leather Hood (18698) | 186.9 |  |  |  | 186.9 | 221.7 | 147.2 | 171.5 | 161.3 | top, guide |  |
| 16 | Ghostshroud (11925) | 210.6 |  |  |  | 210.6 | 194.7 | 200.4 | 206.4 | 195.1 | top |  |
| 17 | Defias Enforcer's Mask (287019) | 206.2 |  |  |  | 206.2 | 197.1 | 187.4 | 189.2 | 183.6 | top, guide: set not in the sim |  |
| 18 | Supreme Crown of the Tiger (15439, suffix 723) | 201.9 |  |  |  | 201.9 | 188.1 | 196.5 | 200.9 | 191.4 | top |  |
| 19 | Blue Suede Hat (252482) | 197.8 |  |  |  | 197.8 | 184.4 | 191.3 | 194.3 | 185.3 | top |  |
| 20 | Adventurer's Bandana of the Tiger (10261, suffix 720) | 193.6 |  |  |  | 193.6 | 180.5 | 188.4 | 192.2 | 183.1 | top |  |
| 21 | Mighty Helmet of the Tiger (10150, suffix 720) | 193.2 |  |  |  | 193.2 | 180.0 | 188.0 | 191.9 | 182.7 | top |  |
| 22 | Grand Crown of the Tiger (15193, suffix 720) | 193.2 |  |  |  | 193.2 | 180.0 | 188.0 | 191.9 | 182.7 | top |  |
| 23 | Nightshade Helmet of the Tiger (10226, suffix 720) | 192.2 |  |  |  | 192.2 | 179.1 | 187.1 | 191.1 | 182.0 | top |  |
| 24 | Bone Ring Helm (14539) | 191.6 |  |  |  | 191.6 | 178.2 | 179.4 | 176.6 | 168.5 | guide |  |
| 25 | Horns of Varrox (280076) | 189.4 |  |  |  | 189.4 | 180.2 | 183.7 | 173.7 | 169.7 | top |  |
| 38 | Feralheart Cowl (226773) | 153.1 |  |  | 14.1 | 167.2 | 155.8 | 157.7 | 152.4 | 147.4 | set partner |  |
| 39 | Feralheart Headdress (226786) | 151.7 |  |  | 14.1 | 165.8 | 154.1 | 155.9 | 150.9 | 145.8 | set partner |  |
| 51 | Wildheart Cowl (16720) | 113.9 |  |  | 20.8 | 134.7 | 129.6 | 130.2 | 120.0 | 116.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Stormrage Cover (16900) | 133.6 |  |  |  | 133.6 | 126.8 | 125.7 | 113.3 | 108.2 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Grovekeeper Cover (280977) | 125.3 |  |  | 0.5 | 125.8 | 119.2 | 118.6 | 107.5 | 102.8 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 92 | Dreadmist Mask (16698) | 72.6 |  |  | 4.0 | 76.6 | 72.7 | 71.8 | 67.4 | 64.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Devout Crown (16693) | 66.1 |  |  | 4.0 | 70.1 | 66.6 | 65.8 | 61.3 | 58.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Magister's Crown (16686) | 60.3 |  |  | 4.0 | 64.3 | 61.5 | 60.8 | 56.0 | 53.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Twilight Cultist Cowl (20408) | 29.7 |  |  |  | 29.7 | 28.5 | 28.6 | 23.8 | 22.7 | unvalued: set not in the sim |  |
| 130 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (33 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 128.9 |  |  |  | 128.9 | 162.1 | 89.0 | 127.3 | 121.0 | top, current | yes |
| 2 | Gorget of Remorse (278475) | 131.2 |  |  |  | 131.2 | 149.1 | 107.9 | 125.7 | 122.9 | top |  |
| 3 | Great Bear's Mark (278323) | 147.9 |  |  |  | 147.9 | 139.7 | 130.1 | 143.5 | 139.3 | top |  |
| 4 | Skywarden Pendant (278298) | 101.1 |  |  |  | 101.1 | 139.7 | 66.5 | 102.0 | 94.2 | top |  |
| 5 | Amulet of the Darkmoon (19491) | 129.6 |  |  |  | 129.6 | 117.5 | 123.5 | 138.9 | 130.7 | top, guide |  |
| 6 | Horn of Ve'han (275736) | 80.6 |  |  |  | 80.6 | 136.7 | 37.9 | 72.9 | 68.5 | top, guide |  |
| 7 | Beads of Ogre Might (22150) | 87.4 |  |  |  | 87.4 | 131.0 | 57.0 | 81.6 | 79.3 | top, guide |  |
| 8 | Oath of Elune (278538) | 105.9 |  |  |  | 105.9 | 97.2 | 97.0 | 117.7 | 105.8 | top |  |
| 9 | Eskhandar's Collar (18205) | 89.7 |  |  | 12.6 | 102.3 | 91.9 | 92.6 | 116.1 | 104.7 | top |  |
| 10 | Star of Mystaria (12103) | 56.4 |  |  |  | 56.4 | 115.6 | 16.6 | 48.9 | 46.0 | top |  |
| 11 | Riptide Pendant (278933) | 113.0 |  |  |  | 113.0 | 103.0 | 107.5 | 113.1 | 111.4 | top |  |
| 12 | Pendant of Celerity (22340) | 66.6 |  |  |  | 66.6 | 108.6 | 35.2 | 67.5 | 61.9 | top |  |
| 13 | Everstaring Abomination Eye (284097) | 61.3 |  |  |  | 61.3 | 105.3 | 28.8 | 54.2 | 51.3 | top |  |
| 14 | Seed of Unreason (278271) | 100.8 |  |  |  | 100.8 | 92.3 | 97.9 | 102.7 | 101.9 | top |  |
| 15 | Sentimental Locket (276740) | 56.9 |  |  |  | 56.9 | 102.4 | 28.0 | 52.2 | 50.6 | top |  |
| 16 | Artifact Seeker's Pendant (277202) | 95.7 |  |  |  | 95.7 | 88.0 | 91.0 | 98.0 | 93.7 | top |  |
| 17 | Nacreous Shell Necklace (22403) | 49.5 |  |  |  | 49.5 | 94.8 | 18.6 | 43.5 | 41.1 | top |  |
| 18 | Evil Eye Pendant (18381) | 78.0 |  |  |  | 78.0 | 67.7 | 71.6 | 87.0 | 79.5 | top, guide |  |
| 19 | Mark of Fordring (15411) | 84.1 |  |  |  | 84.1 | 76.3 | 81.1 | 86.0 | 85.1 | top |  |
| 20 | Talisman of Evasion (13177) | 65.5 |  |  |  | 65.5 | 57.4 | 58.5 | 85.0 | 71.3 | top, guide |  |
| 21 | Sentinel's Medallion (19538) | 77.6 |  |  |  | 77.6 | 68.9 | 71.9 | 84.5 | 77.7 | top |  |
| 22 | Prismatic Pendant of the Tiger (12048, suffix 698) | 77.3 |  |  |  | 77.3 | 71.2 | 75.7 | 83.3 | 79.4 | top |  |
| 22 | Prismatic Pendant of the Tiger (12048, suffix 697) | 77.2 |  |  |  | 77.2 | 70.7 | 75.3 | 83.7 | 79.4 | top |  |
| 23 | Vermilion Necklace of the Tiger (12027, suffix 696) | 73.6 |  |  |  | 73.6 | 67.6 | 71.9 | 79.5 | 75.7 | top |  |
| 24 | Granite Necklace of the Tiger (12036, suffix 696) | 73.6 |  |  |  | 73.6 | 67.6 | 71.9 | 79.5 | 75.7 | top |  |
| 25 | Verek's Collar (11755) | 65.5 |  |  |  | 65.5 | 60.3 | 60.1 | 79.1 | 68.6 | top |  |
| 26 | Jungle Necklace of the Tiger (12046, suffix 695) | 70.0 |  |  |  | 70.0 | 64.4 | 68.5 | 75.3 | 71.9 | top |  |
| 26 | Jungle Necklace of the Tiger (12046, suffix 694) | 69.8 |  |  |  | 69.8 | 63.9 | 68.1 | 75.7 | 71.9 | top |  |
| 27 | Will of the Martyr (17044) | 74.0 |  |  |  | 74.0 | 70.0 | 72.2 | 72.5 | 71.6 | top |  |
| 28 | Imperial Jewel (11933) | 72.6 |  |  |  | 72.6 | 68.9 | 71.3 | 71.5 | 70.8 | top |  |
| 36 | Abyssal War Beads (20695) | 69.0 |  |  |  | 69.0 | 64.7 | 65.8 | 66.6 | 65.2 | top |  |
| 46 | Medallion of Grand Marshal Morris (13091) | 50.8 |  |  |  | 50.8 | 44.5 | 44.7 | 50.2 | 47.2 | guide |  |
| 70 | Lei of Lilies (1315) | 23.4 |  |  |  | 23.4 | 21.5 | 21.0 | 21.7 | 20.8 | unvalued: unmodelled use |  |

## shoulder (36 of 1108 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 238.9 |  |  | 22.4 | 261.3 | 243.8 | 248.3 | 249.2 | 239.1 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Highlander's Leather Shoulders (20059) | 238.1 |  |  | 16.4 | 254.5 | 237.6 | 242.7 | 245.1 | 234.6 | top |  |
| 3 | Spaulders of Lost Paths (278421) | 219.2 |  |  |  | 219.2 | 250.1 | 177.1 | 222.6 | 200.7 | top, current | yes |
| 4 | Twin Fang Mantle (278660) | 238.3 |  |  |  | 238.3 | 246.8 | 214.5 | 227.3 | 216.9 | top |  |
| 5 | Grovekeeper Spaulders (273898) | 218.7 |  |  | 22.4 | 241.1 | 225.2 | 229.4 | 229.7 | 220.5 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Theramore Pauldrons (271955) | 235.7 |  |  |  | 235.7 | 212.3 | 220.9 | 237.1 | 221.9 | top |  |
| 7 | Truestrike Shoulders (12927) | 170.6 |  |  |  | 170.6 | 234.5 | 122.6 | 149.9 | 144.2 | top, guide |  |
| 8 | Grovekeeper Mantle (280993) | 209.8 |  |  | 17.6 | 227.4 | 214.5 | 219.0 | 215.6 | 207.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Highlander's Lizardhide Shoulders (20060) | 216.7 |  |  | 6.6 | 223.3 | 209.3 | 212.9 | 210.5 | 202.4 | top |  |
| 10 | Feralheart Pauldrons (226798) | 203.5 |  |  | 14.1 | 217.7 | 203.5 | 206.8 | 205.6 | 197.6 | top, guide |  |
| 11 | Grovekeeper Mantle (273890) | 193.0 |  |  | 17.6 | 210.6 | 198.8 | 203.1 | 199.5 | 192.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Feralheart Epaulets (226790) | 184.0 |  |  | 14.1 | 198.2 | 184.6 | 189.7 | 190.4 | 182.7 | top |  |
| 13 | Golden Mantle of the Dawn (19058) | 196.4 |  |  |  | 196.4 | 183.3 | 187.7 | 187.6 | 179.3 | top |  |
| 14 | Death's Clutch (14503) | 177.4 |  |  |  | 177.4 | 195.2 | 153.6 | 166.6 | 158.5 | top |  |
| 15 | Mantle of the Greatstag (278212) | 189.7 |  |  |  | 189.7 | 174.0 | 176.0 | 178.6 | 167.9 | top |  |
| 16 | Wyrmhide Spaulders (12082) | 119.3 |  |  |  | 119.3 | 186.3 | 73.7 | 101.7 | 97.2 | top |  |
| 17 | Shadowcraft Spaulders (16708) | 166.4 |  |  | 19.3 | 185.7 | 181.0 | 170.8 | 184.0 | 172.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Flamescarred Shoulders (18374) | 183.5 |  |  |  | 183.5 | 169.6 | 173.3 | 175.6 | 167.7 | top |  |
| 19 | Feralheart Spaulders (226778) | 125.5 |  |  | 14.1 | 139.7 | 181.8 | 105.6 | 120.3 | 115.2 | top |  |
| 20 | Dark Warder's Pauldrons (22241) | 176.5 |  |  |  | 176.5 | 163.6 | 169.6 | 173.9 | 164.6 | top |  |
| 21 | Wyrmtongue Shoulders (13358) | 168.5 |  |  |  | 168.5 | 153.8 | 159.0 | 167.8 | 155.6 | top |  |
| 22 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 159.5 |  |  |  | 159.5 | 148.9 | 155.1 | 156.7 | 149.2 | top |  |
| 23 | Supreme Shoulders of the Tiger (15441, suffix 708) | 159.5 |  |  |  | 159.5 | 148.9 | 155.1 | 156.7 | 149.2 | top |  |
| 25 | Stormshroud Shoulders (15058) | 144.3 |  |  | 7.7 | 152.0 | 139.7 | 140.7 | 154.5 | 141.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 26 | Defias Enforcer's Shoulderpads (276741) | 152.1 |  |  |  | 152.1 | 142.6 | 145.8 | 140.2 | 136.7 | unvalued: set not in the sim |  |
| 34 | Grovekeeper Shoulderpads (280999) | 113.2 |  |  | 30.0 | 143.2 | 137.5 | 135.0 | 123.6 | 123.5 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 35 | Atal'ai Spaulders of the Bear (10783, suffix 1215) | 142.3 |  |  |  | 142.3 | 135.3 | 136.5 | 127.4 | 124.8 | guide |  |
| 42 | Grovekeeper Shoulderpads (273886) | 103.5 |  |  | 30.0 | 133.5 | 128.4 | 125.9 | 115.2 | 115.5 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 56 | Grovekeeper Pauldrons (280976) | 109.7 |  |  | 0.5 | 110.2 | 104.6 | 104.1 | 93.7 | 89.6 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 58 | Feralheart Mantle (226785) | 94.2 |  |  | 14.1 | 108.3 | 103.7 | 103.2 | 93.6 | 90.1 | set partner |  |
| 60 | Wildheart Spaulders (16718) | 83.0 |  |  | 20.8 | 103.8 | 100.0 | 99.5 | 90.5 | 87.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Grovekeeper Pauldrons (273894) | 100.0 |  |  | 0.5 | 100.6 | 95.4 | 95.1 | 85.3 | 81.6 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 87 | Dreadmist Mantle (16701) | 66.2 |  |  | 4.0 | 70.2 | 66.5 | 65.8 | 61.8 | 59.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Magister's Mantle (16689) | 46.7 |  |  | 4.0 | 50.7 | 48.7 | 48.2 | 43.7 | 42.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Devout Mantle (16695) | 40.8 |  |  | 4.0 | 44.8 | 43.2 | 42.8 | 38.2 | 36.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Twilight Cultist Mantle (20406) | 27.3 |  |  |  | 27.3 | 26.3 | 26.3 | 21.9 | 20.9 | unvalued: set not in the sim |  |

## back (30 of 1471 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Unerring (278412) | 164.1 |  |  |  | 164.1 | 202.0 | 130.3 | 156.8 | 150.5 | top, current | yes |
| 2 | Eskhandar's Pelt (18204) | 130.1 |  |  | 12.6 | 142.7 | 179.3 | 105.3 | 132.3 | 127.4 | top |  |
| 3 | Cloak of the Verdant Conclave (278446) | 170.7 |  |  |  | 170.7 | 161.0 | 151.1 | 161.8 | 156.3 | top |  |
| 4 | Howler's Furs (272414) | 118.2 |  |  |  | 118.2 | 160.5 | 86.8 | 107.9 | 104.8 | top, guide |  |
| 5 | Omenfur Pelt (278962) | 141.4 |  |  |  | 141.4 | 152.5 | 118.2 | 142.0 | 131.7 | top |  |
| 6 | Stalwart Cloak (272415) | 94.9 |  |  |  | 94.9 | 137.3 | 60.1 | 81.0 | 77.7 | top, guide |  |
| 7 | Shifting Cloak (18511) | 118.9 |  |  |  | 118.9 | 107.2 | 109.8 | 137.3 | 119.9 | top |  |
| 8 | Astral Veil (278539) | 85.5 |  |  |  | 85.5 | 134.0 | 50.1 | 73.8 | 70.1 | top |  |
| 9 | Shroud of Bygone Thrones (278514) | 133.0 |  |  |  | 133.0 | 123.3 | 127.4 | 132.8 | 126.6 | top |  |
| 10 | Drape of the Black Thorn (278215) | 130.0 |  |  |  | 130.0 | 118.6 | 121.5 | 124.1 | 120.7 | top |  |
| 11 | Phantom Commander Cloak (278259) | 119.5 |  |  |  | 119.5 | 108.0 | 114.1 | 127.6 | 118.1 | top |  |
| 12 | Cloak of the Honor Guard (20073) | 124.6 |  |  |  | 124.6 | 117.0 | 120.7 | 121.2 | 117.4 | top |  |
| 13 | Decayer's Drape (278270) | 75.7 |  |  |  | 75.7 | 119.7 | 40.7 | 60.6 | 62.9 | top |  |
| 14 | Stoneskin Gargoyle Cape (13397) | 114.9 |  |  |  | 114.9 | 106.3 | 108.5 | 111.6 | 106.7 | top, guide |  |
| 15 | Cape of the Black Baron (13340) | 108.7 |  |  |  | 108.7 | 99.8 | 105.2 | 113.3 | 106.8 | top |  |
| 16 | Regent's Veil (278550) | 110.8 |  |  |  | 110.8 | 103.0 | 103.7 | 103.1 | 99.5 | top |  |
| 17 | Cloak of Flames (3475) | 63.7 |  |  |  | 63.7 | 107.6 | 31.1 | 53.5 | 50.8 | top |  |
| 18 | Predator's Shroud (287044) | 104.2 |  |  |  | 104.2 | 95.9 | 98.3 | 103.0 | 97.5 | top |  |
| 19 | Shroud of Domination (22337) | 104.0 |  |  |  | 104.0 | 99.1 | 102.1 | 98.7 | 97.3 | top |  |
| 20 | Shadow Prowler's Cloak (22269) | 100.0 |  |  |  | 100.0 | 90.2 | 93.6 | 103.5 | 95.6 | top |  |
| 21 | Chromatic Cloak (18509) | 103.1 |  |  |  | 103.1 | 91.2 | 92.0 | 97.3 | 94.4 | top |  |
| 22 | Arcanoweave Cloak (272411) | 56.4 |  |  |  | 56.4 | 102.2 | 26.4 | 47.3 | 44.7 | top |  |
| 23 | Fel Cape (279269) | 101.8 |  |  |  | 101.8 | 91.7 | 93.5 | 96.1 | 92.8 | top |  |
| 24 | Pale Moon Cloak (18734) | 92.1 |  |  |  | 92.1 | 101.6 | 80.1 | 84.6 | 82.3 | top |  |
| 25 | Phantasmal Cloak (18689) | 100.1 |  |  |  | 100.1 | 94.9 | 96.1 | 92.3 | 91.0 | top |  |
| 26 | Horseman's Unyielding Shroud (284100) | 96.7 |  |  |  | 96.7 | 91.6 | 93.4 | 90.6 | 88.7 | top, unvalued: set not in the sim |  |
| 27 | Blackveil Cape (11626) | 90.8 |  |  |  | 90.8 | 82.9 | 87.4 | 95.4 | 89.3 | top |  |
| 29 | Adventurer's Cape of the Tiger (10258, suffix 696) | 91.9 |  |  |  | 91.9 | 85.2 | 89.6 | 94.2 | 89.7 | top |  |
| 57 | Redoubt Cloak (18495) | 80.6 |  |  |  | 80.6 | 73.4 | 73.1 | 74.3 | 70.4 | guide |  |
| 86 | Cloak of Warding (18413) | 58.1 |  |  |  | 58.1 | 53.7 | 52.2 | 49.2 | 48.3 | guide |  |

## chest (33 of 1835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Bloodthirst (12757) | 335.6 |  |  |  | 335.6 | 359.2 | 292.8 | 326.7 | 308.6 | top, current | yes |
| 2 | Scarletfang Vest (278935) | 275.0 |  |  |  | 275.0 | 349.5 | 203.5 | 262.5 | 247.5 | top |  |
| 3 | Vest of the Lightless Sky (278509) | 338.8 |  |  |  | 338.8 | 313.1 | 323.5 | 329.0 | 315.6 | top |  |
| 4 | Timbermaw Tunic (252484) | 317.3 |  |  |  | 317.3 | 294.8 | 308.3 | 312.6 | 301.6 | top, guide |  |
| 5 | Dawn Armor (252483) | 292.3 |  |  |  | 292.3 | 312.6 | 248.3 | 293.1 | 272.7 | top |  |
| 6 | Feralheart Armor (226804) | 297.9 |  |  | 14.1 | 312.0 | 291.6 | 295.8 | 293.8 | 282.8 | top, guide |  |
| 7 | Grovekeeper Armor (280988) | 287.5 |  |  | 22.4 | 309.9 | 289.6 | 295.2 | 294.0 | 282.0 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 8 | Tunic of the Restless (278449) | 283.3 |  |  |  | 283.3 | 308.5 | 238.9 | 273.7 | 254.8 | top |  |
| 9 | Dreambound Husk (278429) | 306.0 |  |  |  | 306.0 | 287.6 | 293.2 | 284.7 | 276.5 | top |  |
| 10 | Grovekeeper Leathers (280994) | 286.1 |  |  | 17.6 | 303.7 | 284.3 | 292.2 | 293.6 | 280.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Feralheart Tunic (226795) | 281.9 |  |  | 14.1 | 296.1 | 274.3 | 282.8 | 286.6 | 275.1 | top |  |
| 12 | Shadowcraft Tunic (16721) | 231.5 |  |  | 19.3 | 250.8 | 270.6 | 215.7 | 243.3 | 227.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Grovekeeper Vest (281000) | 181.4 |  |  | 30.0 | 211.4 | 260.0 | 168.5 | 183.8 | 176.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 14 | Songbird Blouse (13378) | 242.2 |  |  |  | 242.2 | 224.9 | 229.6 | 229.6 | 219.2 | top, guide |  |
| 15 | Tombstone Breastplate (13944) | 236.3 |  |  |  | 236.3 | 216.9 | 223.9 | 221.7 | 215.8 | top |  |
| 16 | Cadaverous Armor (14637) | 213.4 |  |  | 19.4 | 232.8 | 223.0 | 227.4 | 222.8 | 214.5 | top |  |
| 17 | Defias Enforcer's Chest (287020) | 231.2 |  |  |  | 231.2 | 214.2 | 221.9 | 227.7 | 215.5 | top, unvalued: set not in the sim |  |
| 18 | Nightbrace Tunic (12603) | 223.7 |  |  |  | 223.7 | 210.2 | 214.7 | 208.9 | 202.6 | top |  |
| 19 | Mixologist's Tunic (12793) | 220.5 |  |  |  | 220.5 | 207.0 | 212.2 | 208.9 | 200.7 | top |  |
| 20 | Adventurer's Tunic of the Tiger (10264, suffix 723) | 217.5 |  |  |  | 217.5 | 203.1 | 211.5 | 213.4 | 203.3 | top |  |
| 21 | Supreme Breastplate of the Tiger (15442, suffix 723) | 217.5 |  |  |  | 217.5 | 203.1 | 211.5 | 213.4 | 203.3 | top |  |
| 22 | Mighty Tunic of the Tiger (10151, suffix 723) | 216.5 |  |  |  | 216.5 | 202.2 | 210.6 | 212.7 | 202.5 | top |  |
| 23 | Nightshade Tunic of the Tiger (10220, suffix 723) | 215.1 |  |  |  | 215.1 | 200.8 | 209.3 | 211.5 | 201.5 | top |  |
| 24 | Robes of Dark Summons (280057) | 132.9 |  |  |  | 132.9 | 212.5 | 75.6 | 114.0 | 108.1 | top |  |
| 36 | Stormshroud Armor (15056) | 173.9 |  |  | 7.7 | 181.5 | 164.9 | 168.9 | 184.4 | 170.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 49 | Feralheart Embrace (226783) | 144.6 |  |  | 14.1 | 158.8 | 151.6 | 149.4 | 134.7 | 130.7 | set partner |  |
| 53 | Feralheart Vest (226776) | 136.2 |  |  | 14.1 | 150.4 | 143.9 | 140.8 | 126.6 | 126.6 | set partner |  |
| 54 | Grovekeeper Chestguard (280974) | 145.6 |  |  | 0.5 | 146.1 | 138.6 | 138.0 | 124.1 | 118.7 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 59 | Wildheart Vest (16706) | 114.7 |  |  | 20.8 | 135.5 | 130.0 | 129.4 | 116.9 | 112.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Dreadmist Robe (16700) | 90.6 |  |  | 4.0 | 94.6 | 89.3 | 86.9 | 81.0 | 80.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Devout Robe (16690) | 74.6 |  |  | 4.0 | 78.6 | 74.8 | 74.0 | 68.1 | 65.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Magister's Robes (16688) | 66.5 |  |  | 4.0 | 70.5 | 67.6 | 66.9 | 60.7 | 58.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Twilight Cultist Robe (20407) | 36.2 |  |  |  | 36.2 | 34.9 | 35.0 | 29.1 | 27.8 | unvalued: set not in the sim |  |

## wrist (30 of 953 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Bindings (278300) | 182.3 |  |  |  | 182.3 | 172.1 | 163.0 | 169.7 | 163.7 | top, current | yes |
| 2 | Forest Stalker's Bracers (19587) | 169.1 |  |  |  | 169.1 | 155.8 | 162.2 | 170.9 | 161.3 | top |  |
| 3 | Blackmist Armguards (12966) | 116.4 |  |  |  | 116.4 | 158.3 | 82.9 | 102.3 | 98.1 | top, guide |  |
| 4 | Bands of the Abyss (278435) | 155.6 |  |  |  | 155.6 | 143.2 | 147.9 | 154.7 | 145.8 | top |  |
| 5 | Forest Stalker's Bracers (19589) | 146.9 |  |  |  | 146.9 | 135.1 | 140.7 | 148.6 | 140.1 | top |  |
| 6 | Feralheart Wristguards (226796) | 133.3 |  |  | 14.1 | 147.5 | 138.0 | 140.2 | 140.6 | 135.1 | top, guide |  |
| 7 | Feralheart Bands (226788) | 125.0 |  |  | 14.1 | 139.1 | 131.0 | 134.4 | 135.0 | 129.8 | top |  |
| 8 | Dreamsap Wristguards (278542) | 90.6 |  |  |  | 90.6 | 134.4 | 58.3 | 76.6 | 72.8 | top |  |
| 9 | Bracers of the Eclipse (18375) | 133.3 |  |  |  | 133.3 | 124.1 | 128.2 | 130.6 | 124.7 | top |  |
| 10 | Black Court Bindings (279047) | 85.9 |  |  |  | 85.9 | 129.7 | 53.6 | 74.7 | 71.1 | top |  |
| 11 | Wristguards of Renown (22204) | 128.3 |  |  |  | 128.3 | 119.1 | 122.9 | 125.6 | 119.5 | top |  |
| 12 | Yeti Hide Bracers (19113) | 124.4 |  |  |  | 124.4 | 115.7 | 118.3 | 119.6 | 113.9 | top |  |
| 13 | Shadowcraft Bracers (16710) | 104.0 |  |  | 19.3 | 123.3 | 113.8 | 117.1 | 124.1 | 116.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Cinderhide Armsplints of the Tiger (11764, suffix 693) | 113.3 |  |  |  | 113.3 | 104.1 | 107.1 | 111.0 | 106.1 | top |  |
| 15 | Deepfury Bracers (13120) | 111.0 |  |  |  | 111.0 | 101.5 | 105.8 | 112.6 | 105.2 | top |  |
| 16 | Warpwood Bracers (270124) | 107.0 |  |  |  | 107.0 | 99.7 | 104.1 | 106.3 | 101.3 | top |  |
| 17 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 105.6 |  |  |  | 105.6 | 98.3 | 102.8 | 105.2 | 100.2 | top |  |
| 18 | Mighty Armsplints of the Tiger (10147, suffix 696) | 105.1 |  |  |  | 105.1 | 97.9 | 102.3 | 104.8 | 99.8 | top |  |
| 19 | Supreme Bracers of the Tiger (15436, suffix 696) | 105.1 |  |  |  | 105.1 | 97.9 | 102.3 | 104.8 | 99.8 | top |  |
| 20 | Wild Wristguards (275739) | 104.4 |  |  |  | 104.4 | 99.6 | 102.1 | 96.5 | 94.6 | top |  |
| 21 | Blue Suede Bracers (252559) | 101.6 |  |  |  | 101.6 | 96.1 | 99.0 | 96.3 | 93.5 | top |  |
| 22 | Malefic Bracers (18700) | 100.1 |  |  |  | 100.1 | 92.0 | 92.9 | 94.3 | 88.7 | top, guide |  |
| 23 | Nightshade Armguards of the Tiger (10223, suffix 693) | 97.3 |  |  |  | 97.3 | 90.7 | 94.7 | 96.5 | 91.9 | top |  |
| 25 | Grand Armguards of the Tiger (15188, suffix 693) | 96.8 |  |  |  | 96.8 | 90.2 | 94.2 | 96.1 | 91.5 | top |  |
| 40 | Wildheart Bracers (16714) | 53.2 |  |  | 20.8 | 74.0 | 72.2 | 73.1 | 67.6 | 66.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Feralheart Wraps (226775) | 58.1 |  |  | 14.1 | 72.3 | 69.4 | 69.1 | 63.6 | 61.4 | set partner |  |
| 43 | Feralheart Bindings (226782) | 57.6 |  |  | 14.1 | 71.7 | 68.9 | 68.5 | 63.0 | 60.9 | set partner |  |
| 68 | Dreadmist Bracers (16703) | 41.5 |  |  | 4.0 | 45.5 | 43.0 | 42.5 | 40.5 | 39.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Devout Bracers (16697) | 34.0 |  |  | 4.0 | 38.0 | 36.1 | 35.8 | 33.6 | 32.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Magister's Bindings (16683) | 31.6 |  |  | 4.0 | 35.6 | 33.9 | 32.7 | 30.1 | 30.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (32 of 1167 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 243.0 |  |  | 22.4 | 265.4 | 251.9 | 243.4 | 248.9 | 241.5 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Gloves of Bitter Service (278464) | 220.0 |  |  |  | 220.0 | 254.5 | 182.1 | 202.2 | 195.0 | top |  |
| 3 | Grovekeeper Gauntlets (273897) | 222.3 |  |  | 22.4 | 244.7 | 232.5 | 224.9 | 229.5 | 222.7 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Gloves of Stolen Divinity (280209) | 241.3 |  |  |  | 241.3 | 219.7 | 228.9 | 241.9 | 229.7 | top |  |
| 5 | Theramore Gloves (271948) | 231.9 |  |  |  | 231.9 | 212.9 | 220.9 | 233.6 | 219.6 | top |  |
| 6 | Grovekeeper Mitts (280997) | 202.5 |  |  | 17.6 | 220.1 | 205.6 | 211.5 | 215.3 | 205.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 7 | Godhunter Grips (278390) | 214.9 |  |  |  | 214.9 | 200.4 | 206.2 | 208.7 | 199.5 | top |  |
| 8 | Feralheart Grips (226802) | 193.0 |  |  | 14.1 | 207.1 | 192.4 | 194.9 | 213.7 | 196.9 | top, guide |  |
| 9 | Grovekeeper Mitts (273889) | 185.4 |  |  | 17.6 | 203.0 | 189.9 | 195.1 | 197.9 | 189.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Timbermaw Brawlers (19049) | 200.9 |  |  |  | 200.9 | 187.8 | 195.0 | 197.9 | 189.9 | top |  |
| 11 | Theramore Gloves (271949) | 199.6 |  |  |  | 199.6 | 183.4 | 190.3 | 200.9 | 189.0 | top |  |
| 12 | Devilsaur Gauntlets (15063) | 157.2 |  |  | 30.6 | 187.8 | 176.3 | 180.9 | 178.7 | 175.2 | top |  |
| 13 | Feralheart Fists (226793) | 162.8 |  |  | 14.1 | 177.0 | 166.0 | 170.7 | 172.3 | 164.9 | top |  |
| 14 | Shadowcraft Gloves (16712) | 157.1 |  |  | 19.3 | 176.4 | 164.9 | 169.6 | 173.2 | 165.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Panic Hands (260211) | 173.4 |  |  |  | 173.4 | 161.3 | 166.4 | 169.6 | 161.7 | top |  |
| 16 | Vaelorian's Clutches (278264) | 170.5 |  |  |  | 170.5 | 155.1 | 157.4 | 165.1 | 154.7 | top |  |
| 17 | Slaghide Gauntlets of the Tiger (13258, suffix 710) | 169.0 |  |  |  | 169.0 | 157.9 | 163.2 | 164.4 | 157.8 | top, guide |  |
| 17 | Slaghide Gauntlets of the Tiger (13258, suffix 709) | 168.9 |  |  |  | 168.9 | 157.4 | 162.8 | 164.8 | 157.8 | top |  |
| 18 | Stormshroud Gloves (21278) | 122.4 |  |  | 7.7 | 130.1 | 168.6 | 95.4 | 116.9 | 112.3 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 19 | Cadaverous Gloves (14640) | 149.0 |  |  | 19.4 | 168.4 | 161.6 | 164.9 | 156.4 | 154.0 | top |  |
| 20 | Quickdraw Gloves (18377) | 162.3 |  |  |  | 162.3 | 149.6 | 152.2 | 162.9 | 150.7 | top |  |
| 21 | Gargoyle Slashers (13957) | 156.8 |  |  |  | 156.8 | 144.9 | 149.0 | 146.7 | 142.8 | top |  |
| 33 | Grovekeeper Handguards (280965) | 137.7 |  |  | 0.5 | 138.2 | 126.9 | 128.9 | 125.7 | 121.1 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 36 | Dreadmist Wraps (16705) | 85.8 |  |  | 4.0 | 89.8 | 133.0 | 56.5 | 77.9 | 74.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Grovekeeper Handguards (273893) | 131.5 |  |  | 0.5 | 132.0 | 121.0 | 123.1 | 120.4 | 116.1 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 38 | Grovekeeper Grips (281003) | 101.5 |  |  | 30.0 | 131.5 | 126.4 | 125.9 | 117.3 | 113.6 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 45 | Grovekeeper Grips (273885) | 94.8 |  |  | 30.0 | 124.9 | 120.0 | 119.6 | 111.5 | 108.1 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 65 | Feralheart Hands (226777) | 81.6 |  |  | 14.1 | 95.7 | 91.8 | 91.4 | 83.8 | 80.9 | set partner |  |
| 72 | Feralheart Gauntlets (226784) | 76.4 |  |  | 14.1 | 90.5 | 86.8 | 86.4 | 78.8 | 76.0 | set partner |  |
| 83 | Wildheart Gloves (16717) | 50.3 |  |  | 20.8 | 71.1 | 69.3 | 69.4 | 61.4 | 59.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Magister's Gloves (16684) | 45.2 |  |  | 4.0 | 49.2 | 46.9 | 46.4 | 43.0 | 41.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Devout Gloves (16692) | 44.6 |  |  | 4.0 | 48.6 | 46.2 | 45.8 | 42.4 | 40.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (34 of 965 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 241.7 |  |  |  | 241.7 | 220.6 | 225.1 | 235.1 | 221.8 | top, current | yes |
| 2 | Winterhide Cinch (278616) | 230.2 |  |  |  | 230.2 | 216.8 | 211.5 | 223.1 | 213.4 | top |  |
| 3 | Shifter's Belt (272396) | 213.9 |  |  |  | 213.9 | 197.0 | 205.0 | 216.4 | 204.3 | top, guide |  |
| 4 | Feralheart Girdle (226789) | 169.2 |  |  | 14.1 | 183.4 | 206.1 | 156.8 | 174.6 | 166.7 | top, guide |  |
| 5 | Wildkeeper's Cord (278204) | 140.8 |  |  |  | 140.8 | 205.3 | 90.7 | 120.2 | 114.0 | top |  |
| 6 | Feralheart Waistguard (226797) | 188.3 |  |  | 14.1 | 202.4 | 187.9 | 191.8 | 195.6 | 187.1 | top, guide |  |
| 7 | Might of the Timbermaw (19044) | 194.4 |  |  |  | 194.4 | 181.5 | 188.6 | 192.6 | 184.8 | top |  |
| 8 | Highlander's Leather Girdle (20045) | 167.8 |  |  | 16.4 | 184.2 | 172.3 | 176.9 | 174.0 | 171.1 | top |  |
| 9 | Moonsplitter Cord (278308) | 181.4 |  |  |  | 181.4 | 162.3 | 168.2 | 182.9 | 175.5 | top |  |
| 10 | Shadowcraft Belt (16713) | 151.5 |  |  | 19.3 | 170.8 | 159.5 | 164.2 | 168.6 | 160.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Cadaverous Belt (14636) | 149.2 |  |  | 19.4 | 168.6 | 161.1 | 163.6 | 165.1 | 157.9 | top |  |
| 12 | Girdle of Beastial Fury (11686) | 166.5 |  |  |  | 166.5 | 156.8 | 160.9 | 157.3 | 153.5 | top |  |
| 13 | Serpentine Sash (13118) | 160.6 |  |  |  | 160.6 | 148.5 | 153.1 | 157.8 | 149.6 | top |  |
| 14 | Cloudrunner Girdle (13252) | 158.3 |  |  |  | 158.3 | 147.5 | 152.2 | 154.1 | 147.8 | top, guide |  |
| 15 | Stormpike Leather Girdle (19093) | 157.5 |  |  |  | 157.5 | 146.7 | 150.6 | 152.0 | 145.2 | top |  |
| 16 | Belt of the Trickster (22325) | 146.1 |  |  |  | 146.1 | 132.6 | 137.6 | 148.2 | 137.1 | top |  |
| 17 | Frostbite Girdle (14502) | 146.8 |  |  |  | 146.8 | 134.9 | 138.5 | 143.8 | 134.9 | top |  |
| 18 | Mugger's Belt (18505) | 122.1 |  | 21.3 |  | 143.3 | 132.5 | 134.4 | 133.4 | 129.3 | top |  |
| 19 | Dinosaur Hide Belt (287040) | 143.3 |  |  |  | 143.3 | 131.9 | 133.0 | 135.1 | 127.7 | top, guide |  |
| 20 | Vosh'gajin's Strand (13962) | 136.1 |  |  |  | 136.1 | 122.6 | 124.1 | 142.9 | 129.1 | top |  |
| 21 | Adventurer's Belt of the Tiger (10259, suffix 706) | 141.1 |  |  |  | 141.1 | 131.3 | 137.3 | 141.2 | 134.2 | top |  |
| 21 | Adventurer's Belt of the Tiger (10259, suffix 707) | 141.3 |  |  |  | 141.3 | 131.7 | 137.7 | 140.8 | 134.2 | top |  |
| 22 | Supreme Sash of the Tiger (15434, suffix 707) | 140.8 |  |  |  | 140.8 | 131.3 | 137.2 | 140.4 | 133.9 | top |  |
| 22 | Supreme Sash of the Tiger (15434, suffix 706) | 140.7 |  |  |  | 140.7 | 130.8 | 136.8 | 140.8 | 133.9 | top |  |
| 23 | Webwoven Sash (278659) | 97.7 |  |  |  | 97.7 | 140.1 | 63.7 | 84.9 | 80.7 | top |  |
| 24 | Mighty Girdle of the Tiger (10145, suffix 705) | 136.1 |  |  |  | 136.1 | 126.8 | 132.5 | 135.9 | 129.4 | top |  |
| 29 | Feralheart Sash (226772) | 115.1 |  |  | 14.1 | 129.2 | 119.5 | 121.6 | 119.7 | 116.1 | set partner |  |
| 41 | Hivethrasher's Girdle (275614) | 118.6 |  |  |  | 118.6 | 109.7 | 110.6 | 110.4 | 104.1 | guide |  |
| 42 | Highlander's Lizardhide Girdle (20046) | 111.1 |  |  | 6.6 | 117.7 | 108.3 | 109.7 | 107.2 | 104.3 | set partner |  |
| 57 | Feralheart Cord (226780) | 78.1 |  |  | 14.1 | 92.2 | 88.2 | 87.7 | 80.7 | 77.8 | set partner |  |
| 62 | Wildheart Belt (16716) | 66.2 |  |  | 20.8 | 87.0 | 83.8 | 83.3 | 76.9 | 74.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Dreadmist Belt (16702) | 48.0 |  |  | 4.0 | 52.0 | 49.4 | 48.4 | 45.4 | 44.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Magister's Belt (16685) | 38.3 |  |  | 4.0 | 42.3 | 40.6 | 39.7 | 36.4 | 35.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Devout Belt (16696) | 32.4 |  |  | 4.0 | 36.4 | 35.0 | 34.6 | 31.4 | 30.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (34 of 1316 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greatbear Legguards (278958) | 351.5 |  |  |  | 351.5 | 328.1 | 323.0 | 337.5 | 322.6 | top, current | yes |
| 2 | Grovekeeper Leggings (280989) | 298.4 |  |  | 22.4 | 320.8 | 298.8 | 306.3 | 310.6 | 297.3 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Nightsaber Leggings (279488) | 275.4 |  |  |  | 275.4 | 301.2 | 230.6 | 265.2 | 247.4 | top |  |
| 4 | Grovekeeper Leggings (273896) | 277.7 |  |  | 22.4 | 300.1 | 279.8 | 286.9 | 290.6 | 278.4 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Sentinel's Leather Pants (22749) | 293.6 |  |  |  | 293.6 | 266.1 | 273.5 | 288.9 | 271.9 | top |  |
| 6 | Feralheart Legguards (226799) | 271.9 |  |  | 14.1 | 286.0 | 266.3 | 270.7 | 271.9 | 260.7 | top, guide |  |
| 7 | Grovekeeper Kilt (280995) | 263.0 |  |  | 17.6 | 280.6 | 263.6 | 270.3 | 269.7 | 258.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Leggings of the White Summit (278319) | 268.4 |  |  |  | 268.4 | 250.6 | 256.4 | 249.8 | 243.5 | top |  |
| 9 | Sentinel's Lizardhide Pants (22750) | 265.8 |  |  |  | 265.8 | 250.3 | 255.0 | 249.4 | 241.1 | top |  |
| 10 | Warbear Woolies (15065) | 265.2 |  |  |  | 265.2 | 248.0 | 257.4 | 260.8 | 250.4 | top, guide |  |
| 11 | Dusksong Dungarees (278294) | 262.8 |  |  |  | 262.8 | 237.9 | 245.8 | 259.9 | 244.0 | top |  |
| 12 | Grovekeeper Kilt (273888) | 244.3 |  |  | 17.6 | 262.0 | 246.0 | 252.2 | 251.6 | 241.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Plaguehound Leggings (18736) | 231.4 |  |  |  | 231.4 | 259.9 | 190.9 | 228.2 | 211.3 | top |  |
| 14 | Blademaster Leggings (12963) | 216.2 |  |  |  | 216.2 | 249.2 | 175.9 | 228.1 | 204.4 | top |  |
| 15 | Devilsaur Leggings (15062) | 215.7 |  |  | 30.6 | 246.3 | 232.2 | 238.3 | 232.6 | 228.1 | top |  |
| 16 | Leggings of Forgotten Duty (278248) | 241.9 |  |  |  | 241.9 | 224.3 | 217.6 | 219.2 | 208.6 | top |  |
| 17 | Cadaverous Leggings (14638) | 208.5 |  |  | 19.4 | 227.9 | 217.5 | 220.8 | 218.5 | 209.9 | top |  |
| 18 | Feralheart Trousers (226791) | 211.7 |  |  | 14.1 | 225.8 | 212.9 | 217.6 | 214.1 | 206.0 | top |  |
| 19 | Defias Enforcer's Legguards (276746) | 189.4 |  |  |  | 189.4 | 220.5 | 147.9 | 181.6 | 169.4 | top, unvalued: set not in the sim |  |
| 20 | Warstrife Leggings (11821) | 215.2 |  |  |  | 215.2 | 199.0 | 200.5 | 217.2 | 199.1 | top, guide |  |
| 21 | Shadowcraft Pants (16709) | 193.5 |  |  | 19.3 | 212.8 | 196.0 | 201.5 | 210.8 | 197.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Adventurer's Legguards of the Tiger (10262, suffix 723) | 206.6 |  |  |  | 206.6 | 192.7 | 201.1 | 204.7 | 195.0 | top |  |
| 23 | Mighty Leggings of the Tiger (10152, suffix 723) | 205.7 |  |  |  | 205.7 | 191.7 | 200.2 | 204.0 | 194.2 | top |  |
| 36 | Stormshroud Pants (15057) | 162.1 |  |  | 7.7 | 169.8 | 153.5 | 157.6 | 174.9 | 161.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 40 | Wildheart Kilt (16719) | 150.8 |  |  | 20.8 | 171.6 | 164.6 | 166.3 | 155.5 | 151.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Grovekeeper Trousers (281001) | 136.8 |  |  | 30.0 | 166.8 | 159.8 | 159.2 | 147.0 | 142.0 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 50 | Grovekeeper Trousers (273884) | 129.0 |  |  | 30.0 | 159.0 | 152.4 | 151.8 | 140.4 | 135.7 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 67 | Magister's Leggings (16687) | 93.4 |  |  | 4.0 | 97.4 | 135.8 | 66.9 | 84.0 | 80.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Grovekeeper Legguards (280971) | 134.3 |  |  | 0.5 | 134.8 | 127.8 | 127.1 | 115.0 | 110.1 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 74 | Feralheart Pants (226787) | 113.3 |  |  | 14.1 | 127.4 | 121.8 | 121.2 | 110.0 | 105.8 | set partner |  |
| 76 | Grovekeeper Legguards (273892) | 126.5 |  |  | 0.5 | 127.0 | 120.3 | 119.7 | 108.4 | 103.7 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 77 | Feralheart Kilt (226779) | 112.3 |  |  | 14.1 | 126.5 | 121.3 | 120.8 | 109.4 | 105.3 | set partner |  |
| 115 | Dreadmist Leggings (16699) | 74.2 |  |  | 4.0 | 78.2 | 74.1 | 73.3 | 68.5 | 65.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Devout Skirt (16694) | 66.1 |  |  | 4.0 | 70.1 | 66.6 | 65.9 | 61.0 | 58.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (35 of 1109 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ashleaf Treads (278409) | 237.1 |  |  |  | 237.1 | 275.4 | 194.2 | 215.6 | 207.5 | top |  |
| 2 | Grovekeeper Treads (280990) | 223.4 |  |  | 22.4 | 245.8 | 270.3 | 212.6 | 226.6 | 219.2 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 3 | Summitrider Footpads (278274) | 171.3 |  |  |  | 171.3 | 248.5 | 110.9 | 146.2 | 138.7 | top |  |
| 4 | Grovekeeper Treads (273899) | 204.2 |  |  | 22.4 | 226.6 | 247.6 | 197.4 | 209.0 | 202.3 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Grovekeeper Sandals (280996) | 219.1 |  |  | 17.6 | 236.8 | 220.4 | 227.0 | 233.0 | 221.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 6 | Drudge Boots (21532) | 231.0 |  |  |  | 231.0 | 214.4 | 220.9 | 222.8 | 211.7 | top |  |
| 7 | Stillwater Striders (278930) | 228.7 |  |  |  | 228.7 | 206.1 | 213.7 | 228.8 | 214.6 | top |  |
| 8 | Grovekeeper Sandals (273891) | 199.2 |  |  | 17.6 | 216.8 | 202.0 | 208.1 | 213.1 | 202.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Foreststalker Treads (278480) | 216.5 |  |  |  | 216.5 | 195.9 | 201.9 | 212.5 | 200.3 | top |  |
| 10 | Feralheart Treads (226803) | 201.8 |  |  | 14.1 | 215.9 | 202.1 | 205.2 | 204.1 | 196.1 | top, guide |  |
| 11 | Grovekeeper Stompers (281002) | 136.1 |  |  | 30.0 | 166.1 | 207.2 | 130.9 | 145.8 | 140.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 12 | Boots of Hidden Tracks (278503) | 205.4 |  |  |  | 205.4 | 188.6 | 192.2 | 198.3 | 185.4 | top |  |
| 13 | Grovewalker Treads (278211) | 192.4 |  |  |  | 192.4 | 178.6 | 186.5 | 191.5 | 181.5 | top |  |
| 14 | Grovekeeper Stompers (273887) | 123.8 |  |  | 30.0 | 153.8 | 190.8 | 122.2 | 135.2 | 130.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 15 | Feralheart Walkers (226794) | 175.3 |  |  | 14.1 | 189.4 | 178.0 | 182.3 | 181.9 | 174.3 | top |  |
| 16 | Highlander's Leather Boots (20052) | 172.0 |  |  | 16.4 | 188.3 | 176.1 | 179.1 | 179.6 | 171.7 | top |  |
| 17 | Boots of Ferocity (22472) | 184.3 |  |  |  | 184.3 | 170.9 | 175.2 | 176.9 | 168.8 | top, guide |  |
| 18 | Dunestalker's Boots (20715) | 182.8 |  |  |  | 182.8 | 168.7 | 174.7 | 180.9 | 170.6 | top |  |
| 19 | Dawn Treaders (19052) | 180.4 |  |  |  | 180.4 | 167.2 | 171.5 | 174.9 | 165.9 | top |  |
| 20 | Shadowcraft Boots (16711) | 160.2 |  |  | 19.3 | 179.5 | 180.1 | 162.1 | 177.9 | 166.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Ash Covered Boots (18716) | 159.5 |  |  |  | 159.5 | 145.9 | 147.6 | 168.5 | 150.3 | top, guide |  |
| 22 | Swiftwalker Boots (12553) | 167.4 |  |  |  | 167.4 | 153.5 | 159.3 | 167.5 | 156.6 | top |  |
| 23 | Cadaverous Walkers (14641) | 147.8 |  |  | 19.4 | 167.2 | 159.4 | 160.2 | 151.8 | 148.3 | top, guide |  |
| 24 | Highlander's Lizardhide Boots (20053) | 157.7 |  |  | 6.6 | 164.3 | 154.0 | 156.0 | 153.3 | 147.0 | top |  |
| 26 | Mongoose Boots (18506) | 160.5 |  |  |  | 160.5 | 146.2 | 151.4 | 161.1 | 149.2 | top |  |
| 42 | Defias Enforcer's Prowlers (287021) | 134.2 |  |  |  | 134.2 | 127.4 | 129.2 | 121.9 | 118.7 | unvalued: set not in the sim |  |
| 63 | Feralheart Galoshes (226774) | 91.3 |  |  | 14.1 | 105.5 | 101.3 | 100.8 | 91.8 | 88.5 | set partner |  |
| 64 | Grovekeeper Boots (280967) | 104.6 |  |  | 0.5 | 105.1 | 99.7 | 99.1 | 89.6 | 85.8 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 66 | Feralheart Sandals (226781) | 87.4 |  |  | 14.1 | 101.5 | 97.3 | 96.8 | 87.9 | 84.6 | set partner |  |
| 68 | Wildheart Boots (16715) | 78.7 |  |  | 20.8 | 99.5 | 95.6 | 95.2 | 87.1 | 84.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Grovekeeper Boots (273895) | 95.3 |  |  | 0.5 | 95.8 | 91.0 | 90.5 | 81.6 | 78.0 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 92 | Dreadmist Sandals (16704) | 69.7 |  |  | 4.0 | 73.7 | 69.4 | 68.6 | 65.4 | 62.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Devout Sandals (16691) | 49.5 |  |  | 4.0 | 53.5 | 50.9 | 50.4 | 46.6 | 44.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Magister's Boots (16682) | 46.1 |  |  | 4.0 | 50.1 | 47.9 | 47.5 | 43.5 | 41.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Stormcloth Boots (10039) | 46.8 |  |  |  | 46.8 | 44.0 | 43.7 | 40.9 | 39.2 | unvalued: set not in the sim |  |

## finger (39 of 994 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 123.5 |  |  |  | 123.5 | 184.8 | 73.6 | 121.4 | 112.6 | top, current | yes |
| 2 | Warden's Signet of Ferocity (275981) | 120.8 |  |  |  | 120.8 | 162.3 | 88.8 | 113.8 | 110.9 | top |  |
| 3 | Don Julio's Band (19325) | 118.2 |  |  |  | 118.2 | 155.8 | 83.2 | 113.5 | 109.9 | top, current | yes |
| 4 | Watcher's Signet of Ferocity (275976) | 111.7 |  |  |  | 111.7 | 153.7 | 79.9 | 104.8 | 102.0 | top |  |
| 5 | Band of the Better Half (284716) | 151.5 |  |  |  | 151.5 | 145.7 | 135.0 | 147.4 | 144.5 | top, unvalued: set not in the sim |  |
| 6 | Tracker's Signet of Ferocity (275972) | 96.9 |  |  |  | 96.9 | 139.7 | 65.4 | 90.4 | 87.7 | top |  |
| 7 | Cutthroat's Signet (272408) | 99.9 |  |  |  | 99.9 | 138.6 | 65.7 | 101.8 | 93.8 | top, guide |  |
| 8 | Initiate's Signet of Ferocity (275968) | 87.8 |  |  |  | 87.8 | 131.1 | 56.5 | 81.4 | 78.8 | top |  |
| 9 | Band of the Bound Wyrm (278395) | 75.6 |  |  |  | 75.6 | 128.6 | 36.9 | 67.2 | 63.8 | top |  |
| 10 | Blackstone Ring (17713) | 78.4 |  |  |  | 78.4 | 122.4 | 48.0 | 72.7 | 70.4 | top |  |
| 11 | Ring of Last Light (278311) | 120.5 |  |  |  | 120.5 | 110.2 | 115.2 | 120.7 | 118.9 | top |  |
| 12 | Warden's Signet of Vigilance (275984) | 120.1 |  |  |  | 120.1 | 111.7 | 99.7 | 115.2 | 110.0 | top, guide |  |
| 13 | Ring of Root and Star (278506) | 115.7 |  |  |  | 115.7 | 106.0 | 109.3 | 117.5 | 112.5 | top |  |
| 14 | Watcher's Signet of Vigilance (275980) | 115.4 |  |  |  | 115.4 | 107.4 | 95.5 | 110.8 | 105.8 | top |  |
| 15 | Ring of Violet Diamonds (278921) | 115.0 |  |  |  | 115.0 | 111.7 | 103.4 | 112.9 | 111.3 | top |  |
| 16 | Nordrassil's Ward (279518) | 109.5 |  |  |  | 109.5 | 100.4 | 100.6 | 104.6 | 101.6 | top |  |
| 17 | Protector's Band (19514) | 103.6 |  |  |  | 103.6 | 95.3 | 99.8 | 108.7 | 103.8 | top |  |
| 18 | Tarnished Elven Ring (18500) | 66.6 |  |  |  | 66.6 | 108.6 | 35.2 | 67.5 | 61.9 | top |  |
| 19 | Venomvessel Ring (280015) | 59.6 |  |  |  | 59.6 | 108.6 | 24.7 | 52.4 | 49.5 | top |  |
| 20 | Myrmidon's Signet (2246) | 106.7 |  |  |  | 106.7 | 98.6 | 101.6 | 108.0 | 103.7 | top |  |
| 21 | Tracker's Signet of Vigilance (275975) | 107.3 |  |  |  | 107.3 | 100.1 | 88.3 | 103.0 | 98.3 | top |  |
| 22 | Loop of Lingering Echoes (278433) | 101.0 |  |  |  | 101.0 | 92.6 | 98.2 | 103.0 | 102.2 | top |  |
| 24 | Nighthunt Signet (278547) | 92.3 |  |  |  | 92.3 | 85.1 | 87.5 | 94.7 | 91.9 | top |  |
| 25 | Initiate's Signet of Vigilance (275971) | 94.4 |  |  |  | 94.4 | 88.5 | 76.8 | 90.7 | 86.7 | top |  |
| 26 | Magma Forged Band (22255) | 86.0 |  |  |  | 86.0 | 78.2 | 82.1 | 91.8 | 86.6 | top |  |
| 27 | Drakeclaw Band of the Tiger (10795, suffix 695) | 83.7 |  |  |  | 83.7 | 76.1 | 80.4 | 89.3 | 84.9 | top |  |
| 28 | Signet of the Soulless Rider (284102) | 67.8 |  |  |  | 67.8 | 89.0 | 53.8 | 65.6 | 64.9 | unvalued: set not in the sim |  |
| 29 | Protector's Band (19516) | 84.2 |  |  |  | 84.2 | 77.4 | 81.2 | 88.4 | 84.5 | top |  |
| 30 | Queen Guard's Royal Seal (284282) | 84.3 |  |  |  | 84.3 | 77.9 | 81.6 | 88.0 | 84.5 | top |  |
| 32 | Magni's Will (12548) | 85.7 |  |  |  | 85.7 | 77.0 | 80.5 | 86.1 | 84.5 | top |  |
| 34 | Ring of Awareness (272409) | 84.5 |  |  |  | 84.5 | 77.0 | 78.5 | 83.5 | 80.5 | guide |  |
| 36 | Band of the Ogre King (18522) | 83.3 |  |  |  | 83.3 | 78.7 | 80.8 | 81.3 | 80.2 | top |  |
| 45 | Band of the Steadfast Hero (22331) | 78.6 |  |  |  | 78.6 | 71.8 | 73.0 | 77.1 | 74.4 | guide |  |
| 48 | Band of Flesh (13373) | 75.9 |  |  |  | 75.9 | 70.3 | 71.0 | 73.8 | 71.4 | guide |  |
| 59 | Ouroboros Ring (260216) | 68.9 |  |  |  | 68.9 | 64.7 | 64.4 | 63.8 | 63.2 | guide |  |
| 79 | Naglering (11669) | 47.9 | 7.0 |  |  | 54.9 | 50.1 | 49.3 | 51.7 | 50.0 | guide |  |
| 83 | Ring of Demonic Potency (18315) | 47.6 |  |  |  | 47.6 | 42.2 | 42.1 | 46.3 | 43.7 | guide |  |
| 90 | Ring of Protection (15855) | 39.1 |  |  |  | 39.1 | 36.4 | 34.4 | 33.1 | 33.1 | guide |  |
| 157 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (69 of 119 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 305.7 |  |  | 305.7 | 305.7 | 305.7 | 305.7 | 305.7 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 40.5 | 122.7 |  |  | 163.2 | 157.1 | 159.6 | 164.9 | 163.9 | top |  |
| 3 | Everlook Delivery Bot (274760) | 0.0 | 160.5 |  |  | 160.5 | 160.5 | 160.5 | 160.5 | 160.5 | top |  |
| 4 | Everlook Pathcarver (274759) | 0.2 | 138.9 |  |  | 139.1 | 138.9 | 139.6 | 138.9 | 138.9 | top |  |
| 5 | Heart of Wyrmthalak (22321) | 17.7 | 92.9 |  |  | 110.7 | 107.5 | 106.1 | 109.3 | 109.1 | top, guide |  |
| 6 | Adaptive Combat Assistant (272437) | 55.2 | 43.5 |  |  | 98.7 | 97.6 | 85.0 | 96.2 | 94.3 | top, current | yes |
| 7 | Prism of Duality (278304) | 36.8 |  |  |  | 36.8 | 92.6 | 1.6 | 31.0 | 28.9 | top |  |
| 8 | Smokey's Lighter (13171) | 0.0 | 91.0 |  |  | 91.0 | 91.0 | 91.0 | 91.0 | 91.0 | top |  |
| 9 | Darkmoon Card: Heroism (19287) | 0.0 | 81.5 |  |  | 81.5 | 81.5 | 81.5 | 81.5 | 81.5 | top |  |
| 10 | Darkmoon Card: Maelstrom (19289) | 0.0 | 81.4 |  |  | 81.4 | 81.4 | 81.4 | 81.4 | 81.4 | top, guide |  |
| 11 | Golden Banana (270226) | 0.0 | 78.5 |  |  | 78.5 | 78.5 | 78.5 | 78.5 | 78.5 | top |  |
| 12 | Smolderweb's Eye (13213) | 30.7 |  |  |  | 30.7 | 77.2 | 1.5 | 25.8 | 24.1 | top |  |
| 13 | Flamebreak Talisman (280071) | 23.2 | 53.6 |  |  | 76.8 | 72.6 | 70.8 | 75.0 | 74.7 | top |  |
| 14 | Cleansed Vilebranch Medallion (270275) | 44.9 |  |  |  | 44.9 | 76.6 | 24.7 | 41.7 | 40.5 | top, guide |  |
| 15 | Onyxia Blood Talisman (18406) | 61.5 |  |  |  | 61.5 | 51.5 | 49.1 | 59.4 | 57.0 | top |  |
| 16 | Stormpike Insignia Rank 6 (17904) | 32.4 |  |  |  | 32.4 | 29.2 | 27.0 | 61.4 | 43.0 | top, unvalued: unmodelled use |  |
| 17 | Seed of Eternity (278208) | 57.9 |  |  |  | 57.9 | 51.0 | 51.0 | 56.8 | 53.5 | top |  |
| 18 | Behemoth Bones (280065) | 57.0 |  |  |  | 57.0 | 54.8 | 57.8 | 57.3 | 57.4 | top |  |
| 19 | Counterattack Lodestone (18537) | 50.3 |  |  |  | 50.3 | 48.3 | 51.0 | 50.6 | 50.7 | top |  |
| 20 | The Hanging Thread (278939) | 50.3 |  |  |  | 50.3 | 48.3 | 51.0 | 50.6 | 50.7 | top |  |
| 21 | Defender's Grip Stabilizer (272440) | 44.5 |  |  |  | 44.5 | 38.2 | 38.8 | 45.3 | 42.2 | top, guide |  |
| 22 | Hand of Justice (11815) | 20.1 | 24.7 |  |  | 44.9 | 44.1 | 45.1 | 45.0 | 45.0 | top, guide |  |
| 23 | Linken's Boomerang (11905) | 0.0 | 44.3 |  |  | 44.3 | 44.3 | 44.3 | 44.3 | 44.3 | top |  |
| 24 | Lucky Shovelnose Tuft (280060) | 41.2 |  |  |  | 41.2 | 39.6 | 41.7 | 41.4 | 41.5 | top |  |
| 26 | Cannonball Runner (13382) | 15.3 |  |  |  | 15.3 | 38.6 | 0.7 | 12.9 | 12.0 | guide: unmodelled use |  |
| 28 | Vigilance Charm (18370) | 37.6 |  |  |  | 37.6 | 36.1 | 38.1 | 37.8 | 37.8 | guide |  |
| 31 | Mark of Tyranny (13966) | 16.2 |  |  |  | 16.2 | 14.6 | 13.5 | 30.7 | 21.5 | guide |  |
| 32 | Stormpike Insignia Rank 3 (17901) | 16.2 |  |  |  | 16.2 | 14.6 | 13.5 | 30.7 | 21.5 | unvalued: unmodelled use |  |
| 33 | Stormpike Insignia Rank 4 (17902) | 16.2 |  |  |  | 16.2 | 14.6 | 13.5 | 30.7 | 21.5 | unvalued: unmodelled use |  |
| 34 | Stormpike Insignia Rank 5 (17903) | 16.2 |  |  |  | 16.2 | 14.6 | 13.5 | 30.7 | 21.5 | unvalued: unmodelled use |  |
| 35 | Arena Grand Master (19024) | 16.2 |  |  |  | 16.2 | 14.6 | 13.5 | 30.7 | 21.5 | unvalued: unmodelled use |  |
| 37 | Talisman of Arathor (20071) | 28.4 |  |  |  | 28.4 | 26.0 | 25.4 | 26.3 | 25.2 | unvalued: unmodelled use |  |
| 38 | The Lion Horn of Stormwind (14557) | 27.4 |  |  |  | 27.4 | 23.5 | 23.9 | 27.9 | 26.0 | guide |  |
| 41 | Hyper-Radiant Flame Reflector (18638) | 24.6 |  |  |  | 24.6 | 20.1 | 18.2 | 22.7 | 22.4 | unvalued: unmodelled use |  |
| 42 | Talisman of Arathor (21117) | 23.6 |  |  |  | 23.6 | 21.7 | 21.2 | 21.9 | 21.0 | unvalued: unmodelled use |  |
| 44 | Bolt's Charged Eyeball (280032) | 0.0 | 23.0 |  |  | 23.0 | 23.0 | 23.0 | 23.0 | 23.0 | guide |  |
| 46 | Mark of the Chosen (17774) | 0.0 | 21.6 |  |  | 21.6 | 21.6 | 21.6 | 21.6 | 21.6 | guide |  |
| 51 | Force of Will (11810) | 13.7 | 5.4 |  |  | 19.1 | 17.2 | 17.3 | 19.4 | 18.4 | guide |  |
| 54 | Smoking Heart of the Mountain (11811) | 9.6 |  |  |  | 9.6 | 7.8 | 7.3 | 8.8 | 8.7 | guide |  |
| 60 | Infernal Lasso (219345) | 2.0 |  |  |  | 2.0 | 2.0 | 2.0 | 1.9 | 1.9 | unvalued: unmodelled use |  |
| 68 | Heart of Noxxion (17744) | 0.1 |  |  |  | 0.1 | 0.0 | 0.4 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 76 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 77 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 105 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 113 | Thunderbrew's Boot Flask (744) | -0.1 |  |  |  | -0.1 | -0.1 | -0.1 | -0.1 | -0.1 | unvalued: unmodelled use |  |
| 114 | Ankh of Life (1713) | -0.2 |  |  |  | -0.2 | -0.2 | -0.2 | -0.2 | -0.2 | unvalued: unmodelled use |  |

## mainhand (55 of 883 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 78.1 | 687.0 |  |  | 765.1 | 760.5 | 764.8 | 768.3 | 766.4 | top, top two-hand, guide |  |
| 2 | Worldspine Maul (278427) | 196.8 |  |  |  | 196.8 | 181.6 | 186.8 | 193.5 | 189.8 | top, top two-hand, current | yes |
| 3 | Sorlandris, Branch of a Thousand Shapes (278477) | 185.6 |  |  |  | 185.6 | 169.1 | 176.7 | 196.5 | 185.6 | top, top two-hand |  |
| 4 | The Unstoppable Force (19323) | 188.8 |  |  |  | 188.8 | 170.6 | 178.3 | 189.5 | 186.2 | top, top two-hand, guide: unmodelled chance on hit |  |
| 5 | Impervious Giant (11921) | 137.5 |  |  |  | 137.5 | 171.1 | 97.9 | 131.2 | 126.5 | top, top two-hand, guide |  |
| 6 | Hammer of Thundering Hooves (280018) | 170.8 |  |  |  | 170.8 | 157.8 | 164.2 | 170.0 | 167.7 | top, top two-hand |  |
| 7 | Ancient Verdict (278991) | 170.2 |  |  |  | 170.2 | 157.8 | 161.1 | 165.6 | 161.3 | top, top two-hand |  |
| 8 | Ironfoe (11684) | 0.0 | 168.0 |  |  | 168.0 | 168.0 | 168.0 | 168.0 | 168.0 | top, top one-hand |  |
| 9 | Pylon Poker (287046) | 124.4 |  |  |  | 124.4 | 167.2 | 96.3 | 120.0 | 118.4 | top, top two-hand |  |
| 10 | Ironbark Staff (20069) | 159.7 |  |  |  | 159.7 | 143.5 | 146.7 | 156.2 | 153.2 | top, top two-hand |  |
| 11 | Abysswalker Greathammer (280206) | 154.4 |  |  |  | 154.4 | 145.9 | 149.8 | 150.7 | 148.7 | top, top two-hand |  |
| 12 | Enchanted Battlehammer (12776) | 61.3 |  |  |  | 61.3 | 154.3 | 2.7 | 51.6 | 48.2 | top, top two-hand |  |
| 13 | Alcaz Willcrusher (276732) | 131.8 |  |  |  | 131.8 | 121.2 | 126.5 | 148.4 | 138.4 | top, top two-hand |  |
| 14 | Fierce Mauler of the Tiger (15266, suffix 720) | 132.4 |  |  |  | 132.4 | 121.6 | 129.4 | 143.1 | 136.2 | top |  |
| 15 | Brutehammer of the Tiger (15267, suffix 720) | 132.4 |  |  |  | 132.4 | 121.6 | 129.4 | 143.1 | 136.2 | top, top two-hand |  |
| 16 | Lord Valthalak's Staff of Command (22335) | 98.3 |  |  |  | 98.3 | 141.2 | 64.5 | 89.7 | 86.0 | top |  |
| 17 | Bonecrusher (18420) | 138.2 |  |  |  | 138.2 | 128.2 | 135.8 | 140.3 | 139.6 | top, top two-hand |  |
| 18 | Fist of Omokk (13167) | 137.3 |  |  |  | 137.3 | 130.7 | 135.8 | 135.8 | 134.9 | top, top two-hand |  |
| 19 | Slavedriver's Cane (13372) | 137.3 |  |  |  | 137.3 | 130.7 | 135.8 | 135.8 | 134.9 | top |  |
| 20 | Painbringer of the Tiger (15265, suffix 717) | 125.1 |  |  |  | 125.1 | 114.8 | 122.2 | 135.1 | 128.6 | top |  |
| 21 | Magus Long Staff of the Tiger (15276, suffix 717) | 125.1 |  |  |  | 125.1 | 114.8 | 122.2 | 135.1 | 128.6 | top |  |
| 22 | Solstice Staff of the Tiger (15278, suffix 717) | 125.1 |  |  |  | 125.1 | 114.8 | 122.2 | 135.1 | 128.6 | top |  |
| 23 | Staff of Sorrow (280082) | 62.1 |  |  |  | 62.1 | 132.3 | 18.7 | 54.8 | 52.1 | top |  |
| 24 | Greenhammer (279261) | 87.8 |  |  |  | 87.8 | 128.4 | 53.8 | 85.5 | 79.5 | top one-hand, top, guide |  |
| 25 | Backbreaker of the Tiger (15264, suffix 714) | 117.7 |  |  |  | 117.7 | 108.1 | 115.0 | 127.2 | 121.0 | top |  |
| 26 | Dream's Divide (279513) | 79.1 |  |  |  | 79.1 | 123.8 | 47.8 | 72.2 | 69.4 | top one-hand, top |  |
| 30 | Blanchard's Stout (13046) | 117.4 |  |  |  | 117.4 | 110.3 | 113.0 | 114.6 | 113.3 | top |  |
| 31 | Mastersmith's Hammer (18048) | 70.9 |  |  |  | 70.9 | 115.7 | 39.8 | 64.3 | 61.6 | top one-hand |  |
| 35 | Shadowblade (2163) | 48.6 | 13.9 |  |  | 62.5 | 106.8 | 32.1 | 60.6 | 56.9 | top one-hand |  |
| 37 | Unyielding Maul (18531) | 101.7 |  |  |  | 101.7 | 91.8 | 89.1 | 92.6 | 90.0 | guide |  |
| 40 | Secare'alas, Edge of Shattering Skies (278461) | 49.5 |  |  |  | 49.5 | 94.5 | 18.3 | 43.3 | 40.9 | top one-hand |  |
| 48 | Sageclaw (20070) | 84.5 |  |  |  | 84.5 | 76.9 | 79.2 | 83.8 | 82.2 | top one-hand |  |
| 50 | Felstriker (12590) | 0.0 | 81.7 |  |  | 81.7 | 81.7 | 81.7 | 81.7 | 81.7 | top one-hand |  |
| 51 | Deepscar Knucklebreaker (278555) | 81.2 |  |  |  | 81.2 | 74.4 | 76.6 | 79.9 | 78.3 | top one-hand |  |
| 52 | Lefty's Brass Knuckle (22317) | 73.3 |  |  |  | 73.3 | 66.6 | 71.0 | 80.3 | 75.7 | top one-hand |  |
| 53 | Stormwraith's Talon (278220) | 77.3 |  |  |  | 77.3 | 68.6 | 70.5 | 79.0 | 74.8 | top one-hand |  |
| 55 | Swiftstrike Cudgel (11964) | 42.5 |  |  |  | 42.5 | 77.5 | 18.0 | 41.5 | 38.2 | top one-hand |  |
| 57 | Grove Subjugator's Blade (287034) | 71.5 |  |  |  | 71.5 | 64.3 | 66.9 | 72.0 | 70.4 | top one-hand |  |
| 60 | Enchanted Azsharite Felbane Staff (10698) | 67.1 |  |  |  | 67.1 | 64.5 | 68.0 | 67.4 | 67.5 | unvalued: unmodelled use |  |
| 61 | King Mosh's Tooth (286613) | 61.4 |  |  |  | 61.4 | 55.6 | 59.3 | 67.8 | 63.6 | top one-hand |  |
| 69 | Spire of the Stoneshaper (12532) | 63.3 |  |  |  | 63.3 | 59.7 | 58.9 | 59.7 | 57.8 | unvalued: unmodelled use |  |
| 73 | Mass of McGowan (13006) | 61.2 |  |  |  | 61.2 | 57.8 | 59.3 | 59.6 | 58.8 | top one-hand |  |
| 77 | Eskhandar's Right Claw (18203) | 0.0 | 46.9 |  | 12.6 | 59.5 | 59.5 | 59.5 | 59.5 | 59.5 | top one-hand |  |
| 82 | Hammer of the Titans (12796) | 56.4 |  |  |  | 56.4 | 54.1 | 57.1 | 56.6 | 56.7 | unvalued: unmodelled chance on hit |  |
| 156 | Enchanted Azsharite Felbane Dagger (10697) | 30.2 |  |  |  | 30.2 | 29.0 | 30.6 | 30.3 | 30.4 | unvalued: unmodelled use |  |
| 164 | Fist of Stone (17733) | 25.9 |  |  |  | 25.9 | 23.8 | 23.2 | 24.0 | 23.0 | unvalued: unmodelled chance on hit |  |
| 202 | Fist of the Damned (10804) | 6.9 |  |  |  | 6.9 | 5.9 | 6.0 | 7.0 | 6.5 | unvalued: unmodelled chance on hit |  |
| 205 | Fist of Stone (17943) | 4.8 |  |  |  | 4.8 | 4.5 | 4.1 | 3.6 | 3.8 | unvalued: unmodelled chance on hit |  |
| 210 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 212 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 213 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 214 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 215 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 217 | Malown's Slam (13393) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 219 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (26 of 725 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skull of Burning Shadows (13524) | 44.3 |  |  |  | 44.3 | 88.4 | 11.5 | 38.4 | 36.5 | top |  |
| 2 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 80.9 |  |  |  | 80.9 | 74.3 | 79.1 | 87.4 | 83.2 | top |  |
| 3 | Master's Rod of the Tiger (15942, suffix 699) | 80.9 |  |  |  | 80.9 | 74.3 | 79.1 | 87.4 | 83.2 | top |  |
| 4 | Eternal Rod of the Tiger (15989, suffix 699) | 80.9 |  |  |  | 80.9 | 74.3 | 79.1 | 87.4 | 83.2 | top |  |
| 5 | Tome of Knowledge (13385) | 77.9 |  |  |  | 77.9 | 71.6 | 74.6 | 81.3 | 77.5 | top |  |
| 6 | Elegant Scepter of the Tiger (15940, suffix 696) | 73.6 |  |  |  | 73.6 | 67.6 | 71.9 | 79.5 | 75.7 | top |  |
| 7 | Bonecaster's Star of the Tiger (15986, suffix 696) | 73.6 |  |  |  | 73.6 | 67.6 | 71.9 | 79.5 | 75.7 | top |  |
| 8 | Astral Orb of the Tiger (15987, suffix 696) | 73.6 |  |  |  | 73.6 | 67.6 | 71.9 | 79.5 | 75.7 | top |  |
| 9 | Resplendent Orb of the Tiger (15988, suffix 696) | 73.6 |  |  |  | 73.6 | 67.6 | 71.9 | 79.5 | 75.7 | top |  |
| 10 | Scepter of Interminable Focus (22329) | 55.8 |  |  |  | 55.8 | 73.1 | 37.6 | 55.1 | 53.3 | top |  |
| 11 | Abjurer's Crystal of the Tiger (9944, suffix 693) | 66.2 |  |  |  | 66.2 | 60.8 | 64.7 | 71.5 | 68.1 | top |  |
| 12 | Duskwoven Branch of the Tiger (15936, suffix 693) | 66.2 |  |  |  | 66.2 | 60.8 | 64.7 | 71.5 | 68.1 | top |  |
| 13 | Mystical Orb of the Tiger (15938, suffix 693) | 66.2 |  |  |  | 66.2 | 60.8 | 64.7 | 71.5 | 68.1 | top |  |
| 14 | Councillor's Scepter of the Tiger (15939, suffix 693) | 66.2 |  |  |  | 66.2 | 60.8 | 64.7 | 71.5 | 68.1 | top |  |
| 15 | Opulent Scepter of the Tiger (15984, suffix 693) | 66.2 |  |  |  | 66.2 | 60.8 | 64.7 | 71.5 | 68.1 | top |  |
| 16 | Arachnidian Branch of the Tiger (15985, suffix 693) | 66.2 |  |  |  | 66.2 | 60.8 | 64.7 | 71.5 | 68.1 | top |  |
| 17 | Gossamer Rod of the Tiger (7557, suffix 690) | 58.9 |  |  |  | 58.9 | 54.0 | 57.5 | 63.6 | 60.5 | top |  |
| 18 | Bloodwoven Rod of the Tiger (15982, suffix 690) | 58.9 |  |  |  | 58.9 | 54.0 | 57.5 | 63.6 | 60.5 | top |  |
| 19 | Gaea's Scepter of the Tiger (15983, suffix 690) | 58.9 |  |  |  | 58.9 | 54.0 | 57.5 | 63.6 | 60.5 | top |  |
| 20 | Cloud Stone (17737) | 24.7 |  |  |  | 24.7 | 62.0 | 1.2 | 20.8 | 19.4 | top |  |
| 21 | Insurgent's Manifesto (271932) | 42.3 |  |  |  | 42.3 | 39.1 | 38.2 | 39.3 | 37.7 | top |  |
| 22 | Drakestone of the Falcon (10796, suffix 441) | 36.2 |  |  |  | 36.2 | 31.7 | 34.0 | 41.9 | 38.0 | top |  |
| 33 | Ancient Cornerstone Grimoire (17067) | 24.0 |  |  |  | 24.0 | 22.6 | 22.2 | 22.6 | 21.8 | unvalued: unmodelled use |  |
| 34 | Furbolg Medicine Pouch (16768) | 23.6 |  |  |  | 23.6 | 21.7 | 21.2 | 21.9 | 21.0 | unvalued: unmodelled use |  |
| 38 | Book of the Dead (13353) | 19.1 |  |  |  | 19.1 | 17.7 | 17.1 | 17.7 | 16.9 | unvalued: unmodelled use |  |
| 72 | Lapidis Tankard of Tidesippe (4696) | -54.1 |  |  |  | -54.1 | -47.2 | -50.9 | -62.7 | -56.9 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 29.5 |  |  | 29.5 | 29.5 | 29.5 | 29.5 | 29.5 | top, guide |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 12.2 |  |  | 12.2 | 12.2 | 12.2 | 12.2 | 12.2 | top, guide |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, current | yes |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of the Wild Court (278460) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 11 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

