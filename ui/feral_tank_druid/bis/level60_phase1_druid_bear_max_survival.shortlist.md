# Shortlist: druid_bear_max_survival

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `e77ac8dec386a4efb935`, in 1m22s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 2.8% (below 8% hit), Defense 414.0 (below 440 Defense).

Final set: hit 3.3% (below 8% hit), Defense 407.0 (below 440 Defense).

Weights per point (the six largest):

- current: Dodge 35.8076, Crit 30.8638, Hit 23.7683, Expertise 14.7566, Defense 3.9034, Agility 3.6036
- below 8% hit: Expertise 70.1735, Hit 60.7091, Dodge 43.4733, Crit 37.9102, Defense 6.5780, Agility 4.8301
- above 8% hit: Dodge 30.2444, Crit 25.6805, Expertise 11.0252, Agility 3.8186, Stamina 3.7673, Defense 3.4718
- below 440 Defense: Dodge 43.8883, Crit 36.8646, Hit 35.8434, Expertise 24.1100, Agility 4.7788, Defense 4.5549
- above 440 Defense: Crit 38.4298, Hit 32.2418, Dodge 31.1234, Expertise 26.7380, Defense 4.0909, Agility 3.7339

## head (38 of 1248 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Roostkeeper's Visage (278273) | 294.4 |  |  |  | 294.4 | 374.8 | 311.4 | 314.8 | 278.0 | top |  |
| 2 | Mask of the Dreadmother (278936) | 312.5 |  |  |  | 312.5 | 359.8 | 333.0 | 340.2 | 288.4 | top |  |
| 3 | Grovekeeper Headdress (280986) | 288.9 |  |  | 28.5 | 317.3 | 357.6 | 327.8 | 336.8 | 287.9 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 4 | Mask of Festering Madness (278237) | 276.7 |  |  |  | 276.7 | 355.7 | 270.9 | 326.8 | 264.3 | top |  |
| 5 | Outlaw's Collar (279253) | 302.6 |  |  |  | 302.6 | 340.8 | 318.7 | 341.8 | 287.7 | top, guide |  |
| 6 | Feralheart Faceguard (226801) | 289.2 |  |  | 13.2 | 302.3 | 330.7 | 327.1 | 323.9 | 275.9 | top, guide |  |
| 7 | Warbear Helm (252485) | 286.4 |  |  |  | 286.4 | 307.2 | 313.6 | 308.7 | 259.5 | top, guide |  |
| 8 | Feralheart Cap (226792) | 268.9 |  |  | 13.2 | 282.0 | 310.5 | 295.9 | 308.8 | 267.4 | top |  |
| 9 | Mask of the Unforgiven (13404) | 209.3 |  |  |  | 209.3 | 307.3 | 166.9 | 245.6 | 215.0 | top, guide |  |
| 10 | Grovekeeper Antlers (280992) | 257.7 |  |  | 8.9 | 266.7 | 285.8 | 288.1 | 285.2 | 241.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Shadowcraft Cap (16707) | 224.5 |  |  | 17.4 | 241.9 | 268.3 | 261.2 | 268.9 | 221.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Eye of Rend (12587) | 228.1 |  |  |  | 228.1 | 259.7 | 225.0 | 246.1 | 221.1 | top |  |
| 13 | Tattered Leather Hood (18698) | 206.0 |  |  |  | 206.0 | 256.7 | 201.4 | 234.2 | 192.3 | top, guide |  |
| 14 | Ghostshroud (11925) | 221.7 |  |  |  | 221.7 | 247.1 | 240.6 | 247.2 | 202.6 | top |  |
| 15 | Grovekeeper Cowl (280998) | 183.1 |  |  | 21.9 | 205.0 | 242.3 | 197.9 | 219.7 | 185.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 16 | Defias Enforcer's Mask (287019) | 180.6 |  |  |  | 180.6 | 238.5 | 193.1 | 193.5 | 171.4 | top, guide: set not in the sim |  |
| 17 | Bone Ring Helm (14539) | 219.7 |  |  |  | 219.7 | 238.5 | 238.4 | 233.1 | 194.3 | top, guide |  |
| 18 | Shapeshifter's Helm (270117) | 194.4 |  |  |  | 194.4 | 235.3 | 204.0 | 221.3 | 178.4 | top |  |
| 19 | Scarlet Executioner's Guise (284086) | 174.5 |  |  |  | 174.5 | 232.5 | 150.9 | 192.4 | 170.2 | top |  |
| 20 | Felhide Cap (18325) | 198.3 |  |  |  | 198.3 | 227.9 | 220.0 | 229.6 | 185.8 | top |  |
| 21 | Supreme Crown of the Beast (15439, suffix 990574) | 196.6 |  |  |  | 196.6 | 212.2 | 214.4 | 213.0 | 175.8 | top |  |
| 21 | Supreme Crown of the Monkey (15439, suffix 638) | 195.8 |  |  |  | 195.8 | 220.3 | 212.8 | 221.4 | 176.4 | top |  |
| 22 | Helm of Fire (8348) | 157.4 | 39.7 |  |  | 197.1 | 220.2 | 212.4 | 220.9 | 184.7 | top |  |
| 23 | Blue Suede Hat (252482) | 192.5 |  |  |  | 192.5 | 214.4 | 207.2 | 212.5 | 177.1 | top |  |
| 24 | Adventurer's Bandana of the Beast (10261, suffix 990574) | 195.6 |  |  |  | 195.6 | 211.2 | 213.4 | 212.0 | 175.1 | top |  |
| 25 | Mighty Helmet of the Beast (10150, suffix 990574) | 195.1 |  |  |  | 195.1 | 210.7 | 212.8 | 211.5 | 174.7 | top |  |
| 26 | Grand Crown of the Beast (15193, suffix 990574) | 195.1 |  |  |  | 195.1 | 210.7 | 212.8 | 211.5 | 174.7 | top |  |
| 27 | Nightshade Helmet of the Beast (10226, suffix 990574) | 194.1 |  |  |  | 194.1 | 209.7 | 211.8 | 210.6 | 174.0 | top |  |
| 42 | Feralheart Headdress (226786) | 160.5 |  |  | 13.2 | 173.6 | 180.8 | 179.7 | 181.2 | 157.0 | set partner |  |
| 43 | Feralheart Cowl (226773) | 160.3 |  |  | 13.2 | 173.5 | 180.7 | 179.3 | 180.8 | 157.1 | set partner |  |
| 46 | Stormrage Cover (16900) | 157.8 |  |  |  | 157.8 | 157.0 | 170.7 | 159.0 | 127.5 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Grovekeeper Cover (280977) | 147.6 |  |  | 0.4 | 148.0 | 148.3 | 161.9 | 150.3 | 121.4 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 54 | Wildheart Cowl (16720) | 121.9 |  |  | 18.6 | 140.5 | 140.6 | 149.8 | 140.8 | 119.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Dreadmist Mask (16698) | 88.9 |  |  | 6.6 | 95.4 | 94.8 | 103.4 | 96.5 | 80.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Devout Crown (16693) | 80.9 |  |  | 6.6 | 87.5 | 86.6 | 94.2 | 88.1 | 73.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Magister's Crown (16686) | 72.5 |  |  | 6.6 | 79.0 | 77.7 | 84.1 | 78.7 | 65.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Twilight Cultist Cowl (20408) | 30.8 |  |  |  | 30.8 | 31.0 | 32.8 | 30.7 | 23.2 | unvalued: set not in the sim |  |
| 130 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (32 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Great Bear's Mark (278323) | 119.0 |  |  |  | 119.0 | 189.5 | 122.8 | 134.3 | 127.1 | top |  |
| 2 | Onyxia Tooth Pendant (18404) | 117.2 |  |  |  | 117.2 | 172.9 | 101.4 | 149.2 | 136.9 | top |  |
| 3 | Oath of Elune (278538) | 138.2 |  |  |  | 138.2 | 160.8 | 140.7 | 152.9 | 128.8 | top |  |
| 4 | Gorget of Remorse (278475) | 109.0 |  |  |  | 109.0 | 157.2 | 105.6 | 122.0 | 115.0 | top |  |
| 5 | Skywarden Pendant (278298) | 103.7 |  |  |  | 103.7 | 157.0 | 88.7 | 132.9 | 110.7 | top |  |
| 6 | Amulet of the Darkmoon (19491) | 130.8 |  |  |  | 130.8 | 155.4 | 141.8 | 154.9 | 130.0 | top, current | yes |
| 7 | Horn of Ve'han (275736) | 83.5 |  |  |  | 83.5 | 145.3 | 56.9 | 104.3 | 92.3 | top, guide |  |
| 8 | Eskhandar's Collar (18205) | 113.0 |  |  | 8.7 | 121.6 | 137.0 | 117.3 | 138.3 | 120.1 | top |  |
| 9 | Talisman of Evasion (13177) | 88.1 |  |  |  | 88.1 | 121.6 | 81.6 | 109.4 | 85.5 | top, guide |  |
| 10 | Evil Eye Pendant (18381) | 81.4 |  |  |  | 81.4 | 118.5 | 81.6 | 103.6 | 84.6 | top, guide |  |
| 11 | Beads of Ogre Might (22150) | 78.2 |  |  |  | 78.2 | 116.5 | 61.6 | 91.6 | 84.5 | top, guide |  |
| 12 | Artifact Seeker's Pendant (277202) | 101.4 |  |  |  | 101.4 | 112.7 | 111.7 | 113.4 | 98.0 | top |  |
| 13 | Riptide Pendant (278933) | 101.9 |  |  |  | 101.9 | 110.6 | 104.4 | 109.8 | 106.3 | top |  |
| 14 | Pendant of Celerity (22340) | 59.8 |  |  |  | 59.8 | 109.0 | 39.6 | 83.6 | 69.6 | top |  |
| 15 | Sentinel's Medallion (19538) | 87.1 |  |  |  | 87.1 | 106.0 | 95.0 | 106.6 | 85.9 | top |  |
| 16 | Verek's Collar (11755) | 88.2 |  |  |  | 88.2 | 104.8 | 86.0 | 99.5 | 81.8 | top |  |
| 17 | Everstaring Abomination Eye (284097) | 66.7 |  |  |  | 66.7 | 104.2 | 50.3 | 81.1 | 71.0 | top |  |
| 18 | Star of Mystaria (12103) | 54.5 |  |  |  | 54.5 | 102.4 | 28.2 | 71.0 | 62.9 | top |  |
| 19 | Mark of Captivity (287024) | 75.5 |  |  |  | 75.5 | 89.9 | 79.9 | 80.7 | 72.9 | top |  |
| 20 | Prismatic Pendant of the Beast (12048, suffix 990309) | 79.5 |  |  |  | 79.5 | 89.1 | 87.7 | 89.9 | 76.6 | top |  |
| 21 | Medallion of Grand Marshal Morris (13091) | 62.2 |  |  |  | 62.2 | 89.2 | 61.1 | 70.0 | 61.8 | top, guide |  |
| 22 | Seed of Unreason (278271) | 77.7 |  |  |  | 77.7 | 86.3 | 76.3 | 83.7 | 85.2 | top |  |
| 24 | Sentinel's Medallion (19539) | 69.7 |  |  |  | 69.7 | 84.8 | 76.0 | 85.3 | 68.7 | top |  |
| 25 | Shockseed Amulet (278546) | 77.4 |  |  |  | 77.4 | 84.0 | 78.3 | 84.9 | 79.3 | top |  |
| 26 | Abyssal War Beads (20695) | 75.7 |  |  |  | 75.7 | 77.2 | 84.7 | 78.4 | 70.9 | top |  |
| 27 | Vermilion Necklace of the Beast (12027, suffix 990420) | 72.6 |  |  |  | 72.6 | 80.9 | 80.1 | 81.7 | 69.9 | top |  |
| 28 | Granite Necklace of the Beast (12036, suffix 990420) | 72.6 |  |  |  | 72.6 | 80.9 | 80.1 | 81.7 | 69.9 | top |  |
| 29 | Jungle Necklace of the Beast (12046, suffix 990420) | 72.6 |  |  |  | 72.6 | 80.9 | 80.1 | 81.7 | 69.9 | top |  |
| 30 | Stormpike Soldier's Pendant (19097) | 73.1 |  |  |  | 73.1 | 74.5 | 81.9 | 75.8 | 68.3 | top |  |
| 33 | Will of the Martyr (17044) | 72.2 |  |  |  | 72.2 | 73.9 | 79.9 | 74.0 | 69.0 | top |  |
| 36 | Emberfury Talisman (12929) | 66.1 |  |  |  | 66.1 | 75.6 | 69.4 | 76.6 | 74.8 | top |  |
| 69 | Lei of Lilies (1315) | 32.9 |  |  |  | 32.9 | 33.3 | 37.5 | 34.7 | 29.7 | unvalued: unmodelled use |  |

## shoulder (33 of 1108 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 256.2 |  |  | 28.5 | 284.7 | 320.0 | 302.5 | 304.7 | 262.0 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Spaulders of Lost Paths (278421) | 249.6 |  |  |  | 249.6 | 317.5 | 238.0 | 293.7 | 233.0 | top |  |
| 3 | Highlander's Leather Shoulders (20059) | 246.4 |  |  | 17.7 | 264.1 | 289.6 | 285.7 | 289.3 | 241.5 | top |  |
| 4 | Theramore Pauldrons (271955) | 240.1 |  |  |  | 240.1 | 281.3 | 251.0 | 279.9 | 229.7 | top |  |
| 5 | Twin Fang Mantle (278660) | 241.8 |  |  |  | 241.8 | 279.4 | 249.6 | 266.7 | 223.7 | top |  |
| 6 | Grovekeeper Spaulders (273898) | 234.3 |  |  |  | 234.3 | 265.5 | 250.9 | 252.1 | 213.1 | top, guide |  |
| 7 | Feralheart Pauldrons (226798) | 215.7 |  |  | 13.2 | 228.9 | 254.9 | 244.8 | 245.2 | 208.0 | top, guide |  |
| 8 | Highlander's Lizardhide Shoulders (20060) | 225.8 |  |  | 8.9 | 234.7 | 252.0 | 254.2 | 252.0 | 210.5 | top |  |
| 9 | Mantle of the Greatstag (278212) | 218.4 |  |  |  | 218.4 | 252.2 | 233.5 | 240.1 | 195.8 | top |  |
| 10 | Grovekeeper Mantle (280993) | 218.7 |  |  | 8.9 | 227.7 | 240.6 | 246.7 | 240.8 | 203.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Shadowcraft Spaulders (16708) | 175.8 |  |  | 17.4 | 193.2 | 228.4 | 201.7 | 223.0 | 179.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Golden Mantle of the Dawn (19058) | 206.8 |  |  |  | 206.8 | 222.8 | 225.5 | 223.2 | 186.4 | top |  |
| 13 | Truestrike Shoulders (12927) | 163.0 |  |  |  | 163.0 | 220.3 | 140.7 | 182.8 | 157.1 | top, guide |  |
| 14 | Grovekeeper Mantle (273890) | 200.6 |  |  |  | 200.6 | 212.2 | 218.0 | 212.3 | 178.6 | top |  |
| 15 | Feralheart Epaulets (226790) | 184.4 |  |  | 13.2 | 197.6 | 214.4 | 208.1 | 213.4 | 182.2 | top |  |
| 16 | Death's Clutch (14503) | 177.4 |  |  |  | 177.4 | 212.9 | 176.5 | 197.4 | 164.3 | top |  |
| 17 | Wyrmtongue Shoulders (13358) | 180.4 |  |  |  | 180.4 | 209.5 | 194.1 | 209.1 | 164.4 | top |  |
| 18 | Flamescarred Shoulders (18374) | 183.3 |  |  |  | 183.3 | 202.7 | 203.7 | 203.3 | 171.3 | top |  |
| 19 | Dark Warder's Pauldrons (22241) | 176.2 |  |  |  | 176.2 | 198.7 | 189.4 | 197.3 | 161.5 | top |  |
| 20 | Spaulders of the Unseen (13116) | 165.8 |  |  |  | 165.8 | 193.2 | 177.5 | 192.5 | 150.7 | top |  |
| 21 | Stormshroud Shoulders (15058) | 167.9 |  |  |  | 167.9 | 183.5 | 166.7 | 184.0 | 151.9 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 22 | Feralheart Spaulders (226778) | 131.4 |  |  | 13.2 | 144.6 | 181.8 | 131.2 | 157.7 | 132.4 | set partner |  |
| 23 | Adventurer's Shoulders of the Beast (10263, suffix 990353) | 161.1 |  |  |  | 161.1 | 173.8 | 175.4 | 174.3 | 143.1 | top |  |
| 25 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 155.1 |  |  |  | 155.1 | 172.8 | 169.1 | 173.5 | 137.9 | guide |  |
| 27 | Grovekeeper Shoulderpads (280999) | 133.9 |  |  | 21.9 | 155.8 | 155.6 | 168.7 | 157.1 | 130.5 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 34 | Defias Enforcer's Shoulderpads (276741) | 151.1 |  |  |  | 151.1 | 156.8 | 161.1 | 156.4 | 137.0 | unvalued: set not in the sim |  |
| 49 | Grovekeeper Pauldrons (280976) | 127.8 |  |  | 0.4 | 128.2 | 128.6 | 140.0 | 130.1 | 104.6 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 58 | Feralheart Mantle (226785) | 108.4 |  |  | 13.2 | 121.6 | 121.8 | 130.7 | 122.8 | 100.7 | set partner |  |
| 61 | Wildheart Spaulders (16718) | 94.6 |  |  | 18.6 | 113.2 | 112.9 | 120.4 | 113.5 | 94.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Dreadmist Mantle (16701) | 81.0 |  |  | 6.6 | 87.6 | 87.5 | 95.3 | 89.0 | 74.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Magister's Mantle (16689) | 54.5 |  |  | 6.6 | 61.1 | 60.1 | 64.6 | 60.6 | 50.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Devout Mantle (16695) | 46.9 |  |  | 6.6 | 53.5 | 52.4 | 56.0 | 52.7 | 43.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Twilight Cultist Mantle (20406) | 28.3 |  |  |  | 28.3 | 28.5 | 30.2 | 28.3 | 21.4 | unvalued: set not in the sim |  |

## back (26 of 1471 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 145.3 |  |  |  | 145.3 | 221.2 | 149.4 | 161.9 | 147.9 | top |  |
| 2 | Cloak of the Unerring (278412) | 157.0 |  |  |  | 157.0 | 204.5 | 146.7 | 179.4 | 156.5 | top | yes |
| 3 | Omenfur Pelt (278962) | 154.1 |  |  |  | 154.1 | 195.5 | 155.7 | 184.1 | 149.6 | top, current |  |
| 4 | Eskhandar's Pelt (18204) | 128.7 |  |  | 8.7 | 137.3 | 182.1 | 118.3 | 158.1 | 142.6 | top |  |
| 5 | Shifting Cloak (18511) | 147.0 |  |  |  | 147.0 | 176.0 | 150.3 | 176.4 | 136.2 | top |  |
| 6 | Shroud of Bygone Thrones (278514) | 136.8 |  |  |  | 136.8 | 151.2 | 148.1 | 151.1 | 127.7 | top |  |
| 7 | Howler's Furs (272414) | 109.2 |  |  |  | 109.2 | 147.8 | 94.9 | 122.7 | 109.6 | top, guide |  |
| 8 | Phantom Commander Cloak (278259) | 116.8 |  |  |  | 116.8 | 144.3 | 124.1 | 142.6 | 113.6 | top |  |
| 9 | Drape of the Black Thorn (278215) | 133.1 |  |  |  | 133.1 | 141.7 | 139.2 | 142.3 | 128.9 | top |  |
| 10 | Stalwart Cloak (272415) | 102.6 |  |  |  | 102.6 | 141.1 | 89.7 | 118.0 | 99.8 | top, guide |  |
| 11 | Regent's Veil (278550) | 126.6 |  |  |  | 126.6 | 139.0 | 137.3 | 132.8 | 115.0 | top |  |
| 12 | Stoneskin Gargoyle Cape (13397) | 123.4 |  |  |  | 123.4 | 135.1 | 135.6 | 135.8 | 113.9 | top, guide |  |
| 13 | Cloak of the Honor Guard (20073) | 123.2 |  |  |  | 123.2 | 131.4 | 134.4 | 131.0 | 114.3 | top |  |
| 14 | Shadow Prowler's Cloak (22269) | 109.4 |  |  |  | 109.4 | 129.6 | 118.4 | 129.8 | 103.2 | top |  |
| 15 | Astral Veil (278539) | 88.1 |  |  |  | 88.1 | 128.8 | 69.4 | 102.4 | 87.6 | top |  |
| 16 | Predator's Shroud (287044) | 114.1 |  |  |  | 114.1 | 126.3 | 125.0 | 127.2 | 105.7 | top |  |
| 17 | Cape of the Black Baron (13340) | 102.1 |  |  |  | 102.1 | 121.5 | 108.9 | 119.7 | 98.7 | top |  |
| 18 | Redoubt Cloak (18495) | 98.9 |  |  |  | 98.9 | 118.4 | 104.2 | 106.2 | 90.1 | top, guide |  |
| 19 | Decayer's Drape (278270) | 81.0 |  |  |  | 81.0 | 117.8 | 65.6 | 94.0 | 78.9 | top |  |
| 20 | Fel Cape (279269) | 108.2 |  |  |  | 108.2 | 116.1 | 112.0 | 117.1 | 104.7 | top |  |
| 21 | The Emperor's New Cape (11930) | 102.7 |  |  |  | 102.7 | 113.4 | 113.2 | 115.0 | 93.6 | top |  |
| 22 | Chromatic Cloak (18509) | 100.4 |  |  |  | 100.4 | 111.4 | 109.2 | 113.3 | 105.4 | top |  |
| 23 | Phantasmal Cloak (18689) | 101.8 |  |  |  | 101.8 | 104.2 | 112.4 | 104.5 | 91.8 | top |  |
| 24 | Horseman's Unyielding Shroud (284100) | 99.7 |  |  |  | 99.7 | 101.5 | 109.9 | 102.0 | 90.3 | top, unvalued: set not in the sim |  |
| 26 | Shroud of Domination (22337) | 98.1 |  |  |  | 98.1 | 100.2 | 107.2 | 99.5 | 90.1 | top |  |
| 77 | Cloak of Warding (18413) | 62.4 |  |  |  | 62.4 | 77.6 | 65.1 | 67.5 | 55.3 | guide |  |

## chest (35 of 1835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Bloodthirst (12757) | 336.9 |  |  |  | 336.9 | 412.5 | 339.9 | 386.5 | 320.0 | top |  |
| 2 | Scarletfang Vest (278935) | 268.1 |  |  |  | 268.1 | 382.6 | 238.2 | 330.4 | 264.0 | top |  |
| 3 | Tunic of the Restless (278449) | 300.8 |  |  |  | 300.8 | 376.2 | 301.3 | 352.0 | 282.7 | top |  |
| 4 | Grovekeeper Armor (280988) | 306.1 |  |  | 28.5 | 334.5 | 372.8 | 356.6 | 357.4 | 305.3 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 5 | Dawn Armor (252483) | 279.3 |  |  |  | 279.3 | 369.3 | 265.6 | 340.7 | 277.8 | top |  |
| 6 | Vest of the Lightless Sky (278509) | 335.2 |  |  |  | 335.2 | 368.1 | 356.1 | 366.4 | 314.2 | top |  |
| 7 | Feralheart Armor (226804) | 316.8 |  |  | 13.2 | 329.9 | 362.7 | 356.1 | 353.7 | 299.1 | top, guide |  |
| 8 | Dreambound Husk (278429) | 312.5 |  |  |  | 312.5 | 346.5 | 332.6 | 324.0 | 282.9 | top |  |
| 9 | Grovekeeper Leathers (280994) | 294.4 |  |  | 8.9 | 303.4 | 330.2 | 327.6 | 329.5 | 274.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Shadowcraft Tunic (16721) | 241.5 |  |  | 17.4 | 258.9 | 321.5 | 258.2 | 301.3 | 243.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Feralheart Tunic (226795) | 279.1 |  |  | 13.2 | 292.3 | 319.7 | 306.9 | 318.0 | 273.4 | top |  |
| 12 | Timbermaw Tunic (252484) | 283.5 |  |  |  | 283.5 | 316.3 | 295.8 | 310.5 | 270.9 | top, guide |  |
| 13 | Songbird Blouse (13378) | 257.6 |  |  |  | 257.6 | 291.4 | 275.3 | 277.8 | 233.5 | top, guide |  |
| 14 | Grovekeeper Vest (281000) | 195.7 |  |  | 21.9 | 217.6 | 262.5 | 206.0 | 234.4 | 196.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 15 | Defias Enforcer's Chest (287020) | 232.8 |  |  |  | 232.8 | 262.0 | 250.7 | 260.5 | 213.4 | top, unvalued: set not in the sim |  |
| 16 | Ghansurok Hide Tunic (275708) | 214.1 |  |  |  | 214.1 | 247.0 | 231.0 | 246.5 | 193.4 | top |  |
| 17 | Mixologist's Tunic (12793) | 225.4 |  |  |  | 225.4 | 240.6 | 245.0 | 240.2 | 202.0 | top |  |
| 18 | Cadaverous Armor (14637) | 213.3 |  |  | 16.1 | 229.4 | 236.7 | 242.9 | 235.1 | 203.2 | top |  |
| 19 | Adventurer's Tunic of the Beast (10264, suffix 990594) | 219.6 |  |  |  | 219.6 | 236.6 | 239.1 | 237.3 | 194.7 | top |  |
| 19 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 211.9 |  |  |  | 211.9 | 236.6 | 229.9 | 237.5 | 188.6 | top |  |
| 20 | Supreme Breastplate of the Beast (15442, suffix 990594) | 219.6 |  |  |  | 219.6 | 236.6 | 239.1 | 237.3 | 194.7 | top |  |
| 20 | Supreme Breastplate of the Monkey (15442, suffix 638) | 211.9 |  |  |  | 211.9 | 236.6 | 229.9 | 237.5 | 188.6 | top |  |
| 21 | Nightbrace Tunic (12603) | 214.8 |  |  |  | 214.8 | 228.0 | 237.9 | 227.7 | 197.0 | top |  |
| 22 | Hyena Hide Jerkin (18478) | 199.6 |  |  |  | 199.6 | 237.8 | 210.6 | 224.0 | 180.3 | top |  |
| 23 | Tombstone Breastplate (13944) | 221.5 |  |  |  | 221.5 | 237.8 | 224.9 | 235.5 | 211.9 | top |  |
| 24 | Mighty Tunic of the Monkey (10151, suffix 638) | 210.9 |  |  |  | 210.9 | 235.6 | 228.9 | 236.5 | 187.8 | top |  |
| 41 | Stormshroud Armor (15056) | 177.1 |  |  |  | 177.1 | 199.4 | 166.4 | 197.1 | 168.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 42 | Feralheart Embrace (226783) | 164.5 |  |  | 13.2 | 177.7 | 179.3 | 192.9 | 180.7 | 147.1 | set partner |  |
| 48 | Feralheart Vest (226776) | 158.7 |  |  | 13.2 | 171.9 | 171.8 | 186.5 | 173.2 | 141.4 | set partner |  |
| 49 | Grovekeeper Chestguard (280974) | 169.5 |  |  | 0.4 | 170.0 | 170.2 | 185.3 | 172.2 | 138.4 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 58 | Wildheart Vest (16706) | 131.2 |  |  | 18.6 | 149.8 | 149.6 | 160.1 | 150.6 | 123.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Dreadmist Robe (16700) | 113.9 |  |  | 6.6 | 120.5 | 119.9 | 131.9 | 122.4 | 101.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Devout Robe (16690) | 89.7 |  |  | 6.6 | 96.2 | 95.5 | 103.6 | 96.8 | 79.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Magister's Robes (16688) | 77.9 |  |  | 6.6 | 84.4 | 83.3 | 89.8 | 84.0 | 69.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Twilight Cultist Robe (20407) | 37.6 |  |  |  | 37.6 | 37.9 | 40.0 | 37.5 | 28.4 | unvalued: set not in the sim |  |

## wrist (32 of 953 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Bindings (278300) | 164.3 |  |  |  | 164.3 | 232.1 | 171.5 | 179.8 | 160.2 | top, current | yes |
| 2 | Forest Stalker's Bracers (19587) | 169.1 |  |  |  | 169.1 | 194.0 | 182.1 | 192.8 | 158.7 | top |  |
| 3 | Bands of the Abyss (278435) | 163.5 |  |  |  | 163.5 | 184.7 | 177.3 | 184.6 | 151.2 | top |  |
| 4 | Feralheart Wristguards (226796) | 144.6 |  |  | 13.2 | 157.8 | 173.6 | 169.3 | 168.4 | 144.4 | top, guide |  |
| 5 | Forest Stalker's Bracers (19589) | 147.4 |  |  |  | 147.4 | 169.6 | 158.7 | 168.5 | 138.3 | top |  |
| 6 | Blackmist Armguards (12966) | 119.0 |  |  |  | 119.0 | 157.2 | 106.2 | 133.3 | 114.1 | top, guide |  |
| 7 | Feralheart Bands (226788) | 127.2 |  |  | 13.2 | 140.3 | 151.1 | 150.4 | 150.7 | 128.4 | top |  |
| 8 | Shadowcraft Bracers (16710) | 111.9 |  |  | 17.4 | 129.3 | 148.2 | 138.0 | 148.1 | 120.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Bracers of the Eclipse (18375) | 134.2 |  |  |  | 134.2 | 148.1 | 145.4 | 147.6 | 123.6 | top |  |
| 10 | Yeti Hide Bracers (19113) | 133.2 |  |  |  | 133.2 | 144.5 | 145.4 | 145.1 | 120.6 | top |  |
| 11 | Wristguards of Renown (22204) | 131.6 |  |  |  | 131.6 | 145.3 | 142.7 | 145.1 | 120.8 | top |  |
| 12 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 114.7 |  |  |  | 114.7 | 130.4 | 130.2 | 132.4 | 109.6 | top |  |
| 13 | Magistrate's Cuffs (18726) | 112.6 |  |  |  | 112.6 | 132.2 | 118.8 | 119.8 | 100.4 | top |  |
| 14 | Deepfury Bracers (13120) | 112.7 |  |  |  | 112.7 | 131.8 | 120.9 | 131.0 | 105.1 | top |  |
| 15 | Malefic Bracers (18700) | 117.5 |  |  |  | 117.5 | 131.1 | 127.6 | 128.7 | 105.0 | top, guide |  |
| 16 | Dreamsap Wristguards (278542) | 92.0 |  |  |  | 92.0 | 129.0 | 75.2 | 104.6 | 87.3 | top |  |
| 17 | Black Court Bindings (279047) | 87.9 |  |  |  | 87.9 | 125.9 | 72.4 | 101.7 | 87.1 | top |  |
| 18 | Adventurer's Bracers of the Beast (10256, suffix 990420) | 105.8 |  |  |  | 105.8 | 114.3 | 115.5 | 114.8 | 95.0 | top |  |
| 18 | Adventurer's Bracers of the Monkey (10256, suffix 611) | 102.3 |  |  |  | 102.3 | 115.2 | 111.2 | 115.8 | 92.3 | top |  |
| 19 | Mighty Armsplints of the Beast (10147, suffix 990420) | 105.3 |  |  |  | 105.3 | 113.9 | 115.0 | 114.3 | 94.6 | top |  |
| 20 | Supreme Bracers of the Beast (15436, suffix 990420) | 105.3 |  |  |  | 105.3 | 113.9 | 115.0 | 114.3 | 94.6 | top |  |
| 21 | Tattered Explorer's Cuffs (287039) | 103.5 |  |  |  | 103.5 | 105.1 | 113.8 | 105.8 | 90.5 | top |  |
| 22 | Warpwood Bracers (270124) | 99.9 |  |  |  | 99.9 | 113.4 | 106.7 | 111.6 | 92.7 | top |  |
| 24 | Darkwater Bracers of the Monkey (10800, suffix 609) | 98.0 |  |  |  | 98.0 | 110.9 | 106.4 | 111.4 | 88.6 | top |  |
| 25 | Wild Wristguards (275739) | 100.6 |  |  |  | 100.6 | 102.5 | 109.5 | 101.8 | 89.4 | top |  |
| 26 | Arena Bracers (18710) | 99.2 |  |  |  | 99.2 | 107.4 | 108.9 | 108.7 | 87.9 | top |  |
| 43 | Feralheart Wraps (226775) | 67.4 |  |  | 13.2 | 80.6 | 80.5 | 86.2 | 81.2 | 67.9 | set partner |  |
| 45 | Feralheart Bindings (226782) | 66.9 |  |  | 13.2 | 80.0 | 80.1 | 85.7 | 80.8 | 67.4 | set partner |  |
| 56 | Wildheart Bracers (16714) | 51.1 |  |  | 18.6 | 69.8 | 69.4 | 72.3 | 68.7 | 60.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Dreadmist Bracers (16703) | 52.0 |  |  | 6.6 | 58.6 | 58.4 | 63.7 | 59.6 | 50.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Devout Bracers (16697) | 41.6 |  |  | 6.6 | 48.2 | 48.1 | 52.0 | 48.8 | 41.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Magister's Bindings (16683) | 39.7 |  |  | 6.6 | 46.3 | 45.6 | 49.8 | 46.3 | 38.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (30 of 1167 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 219.0 |  |  | 28.5 | 247.4 | 327.0 | 257.4 | 265.5 | 239.8 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Gloves of Bitter Service (278464) | 217.8 |  |  |  | 217.8 | 281.5 | 206.0 | 238.1 | 208.7 | top |  |
| 3 | Theramore Gloves (271948) | 239.1 |  |  |  | 239.1 | 274.3 | 258.3 | 273.5 | 223.1 | top |  |
| 4 | Feralheart Grips (226802) | 222.9 |  |  | 13.2 | 236.0 | 273.0 | 241.8 | 259.5 | 215.9 | top, guide |  |
| 5 | Grovekeeper Gauntlets (273897) | 200.1 |  |  |  | 200.1 | 271.3 | 209.5 | 216.3 | 192.7 | top, guide |  |
| 6 | Gloves of Stolen Divinity (280209) | 235.1 |  |  |  | 235.1 | 269.8 | 246.0 | 267.7 | 227.2 | top |  |
| 7 | Godhunter Grips (278390) | 220.4 |  |  |  | 220.4 | 239.8 | 239.0 | 239.5 | 201.2 | top |  |
| 8 | Grovekeeper Mitts (280997) | 209.6 |  |  | 8.9 | 218.6 | 239.6 | 235.9 | 239.3 | 200.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Theramore Gloves (271949) | 204.5 |  |  |  | 204.5 | 234.6 | 220.8 | 233.7 | 190.8 | top |  |
| 10 | Quickdraw Gloves (18377) | 181.6 |  |  |  | 181.6 | 214.7 | 186.6 | 200.7 | 164.8 | top |  |
| 11 | Timbermaw Brawlers (19049) | 193.9 |  |  |  | 193.9 | 213.7 | 209.3 | 211.8 | 180.0 | top |  |
| 12 | Vaelorian's Clutches (278264) | 185.1 |  |  |  | 185.1 | 209.9 | 206.6 | 212.1 | 172.8 | top |  |
| 13 | Grovekeeper Mitts (273889) | 192.2 |  |  |  | 192.2 | 210.7 | 208.2 | 210.5 | 174.8 | top |  |
| 14 | Shadowcraft Gloves (16712) | 161.0 |  |  | 17.4 | 178.4 | 197.2 | 191.4 | 196.6 | 164.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Panic Hands (260211) | 176.7 |  |  |  | 176.7 | 194.7 | 191.6 | 194.2 | 162.2 | top |  |
| 16 | Feralheart Fists (226793) | 164.9 |  |  | 13.2 | 178.0 | 193.9 | 190.8 | 193.2 | 162.8 | top |  |
| 17 | Plaguebat Fur Gloves (18744) | 159.1 |  |  |  | 159.1 | 186.7 | 169.8 | 179.4 | 144.7 | top |  |
| 18 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 165.2 |  |  |  | 165.2 | 185.5 | 180.3 | 186.4 | 148.3 | top, guide |  |
| 19 | Devilsaur Gauntlets (15063) | 147.5 |  |  | 23.8 | 171.2 | 180.2 | 176.4 | 178.8 | 163.6 | top |  |
| 20 | Cadaverous Gloves (14640) | 143.2 |  |  | 16.1 | 159.3 | 162.2 | 172.0 | 161.2 | 143.1 | top |  |
| 21 | Gordok's Gloves (18368) | 149.0 |  |  |  | 149.0 | 167.1 | 153.0 | 166.6 | 141.2 | top |  |
| 29 | Grovekeeper Handguards (280965) | 146.1 |  |  | 0.4 | 146.5 | 153.6 | 152.0 | 154.2 | 133.2 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 34 | Stormshroud Gloves (21278) | 107.9 |  |  |  | 107.9 | 152.2 | 83.8 | 125.8 | 110.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 36 | Grovekeeper Grips (281003) | 118.7 |  |  | 21.9 | 140.7 | 140.9 | 151.7 | 142.3 | 119.8 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 50 | Dreadmist Wraps (16705) | 92.7 |  |  | 6.6 | 99.3 | 136.3 | 84.0 | 113.1 | 96.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Feralheart Hands (226777) | 93.9 |  |  | 13.2 | 107.1 | 107.2 | 115.1 | 108.0 | 89.7 | set partner |  |
| 69 | Feralheart Gauntlets (226784) | 88.1 |  |  | 13.2 | 101.3 | 101.4 | 108.8 | 102.2 | 84.5 | set partner |  |
| 95 | Wildheart Gloves (16717) | 52.6 |  |  | 18.6 | 71.2 | 71.0 | 74.0 | 70.5 | 58.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Magister's Gloves (16684) | 54.3 |  |  | 6.6 | 60.8 | 60.4 | 65.4 | 61.2 | 51.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Devout Gloves (16692) | 53.5 |  |  | 6.6 | 60.0 | 59.9 | 64.8 | 60.7 | 50.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (29 of 965 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 268.4 |  |  |  | 268.4 | 321.1 | 284.0 | 298.4 | 249.4 | top, current | yes |
| 2 | Winterhide Cinch (278616) | 202.7 |  |  |  | 202.7 | 269.8 | 214.4 | 227.9 | 196.5 | top |  |
| 3 | Feralheart Waistguard (226797) | 201.3 |  |  | 13.2 | 214.4 | 246.3 | 227.4 | 232.7 | 199.0 | top, guide |  |
| 4 | Shifter's Belt (272396) | 214.6 |  |  |  | 214.6 | 246.1 | 231.3 | 244.7 | 201.7 | top, guide |  |
| 5 | Feralheart Girdle (226789) | 169.0 |  |  | 13.2 | 182.2 | 221.3 | 178.6 | 203.5 | 173.0 | top, guide |  |
| 6 | Moonsplitter Cord (278308) | 177.0 |  |  |  | 177.0 | 213.3 | 182.0 | 210.7 | 172.7 | top |  |
| 7 | Might of the Timbermaw (19044) | 187.0 |  |  |  | 187.0 | 206.8 | 202.0 | 205.0 | 174.8 | top |  |
| 8 | Wildkeeper's Cord (278204) | 150.4 |  |  |  | 150.4 | 206.0 | 127.7 | 170.7 | 143.2 | top |  |
| 9 | Shadowcraft Belt (16713) | 155.1 |  |  | 17.4 | 172.5 | 191.3 | 185.2 | 190.7 | 160.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Veilpiercer Girdle (280070) | 154.2 |  |  |  | 154.2 | 189.0 | 161.1 | 171.8 | 141.2 | top |  |
| 11 | Vosh'gajin's Strand (13962) | 156.3 |  |  |  | 156.3 | 187.7 | 148.8 | 175.3 | 147.1 | top |  |
| 12 | Serpentine Sash (13118) | 168.0 |  |  |  | 168.0 | 186.9 | 182.4 | 186.9 | 154.3 | top |  |
| 13 | Belt of the Trickster (22325) | 156.4 |  |  |  | 156.4 | 184.1 | 168.4 | 183.8 | 144.8 | top |  |
| 14 | Cadaverous Belt (14636) | 157.2 |  |  | 16.1 | 173.3 | 179.6 | 183.2 | 179.4 | 155.5 | top |  |
| 15 | Highlander's Leather Girdle (20045) | 154.3 |  |  | 17.7 | 172.0 | 181.6 | 177.9 | 179.8 | 164.4 | top |  |
| 16 | Girdle of Beastial Fury (11686) | 162.5 |  |  |  | 162.5 | 181.2 | 172.3 | 168.1 | 149.7 | top |  |
| 17 | Dinosaur Hide Belt (287040) | 162.8 |  |  |  | 162.8 | 179.5 | 178.7 | 181.1 | 145.4 | top, guide |  |
| 18 | Frostbite Girdle (14502) | 160.3 |  |  |  | 160.3 | 179.9 | 174.2 | 180.6 | 145.7 | top |  |
| 19 | Stormpike Leather Girdle (19093) | 164.2 |  |  |  | 164.2 | 178.4 | 178.8 | 178.6 | 149.3 | top |  |
| 20 | Nagmara's Whipping Belt (11866) | 148.3 |  |  |  | 148.3 | 174.0 | 155.5 | 156.6 | 134.8 | top |  |
| 21 | Cloudrunner Girdle (13252) | 150.0 |  |  |  | 150.0 | 169.8 | 161.4 | 167.6 | 138.4 | top, guide |  |
| 25 | Hivethrasher's Girdle (275614) | 140.1 |  |  |  | 140.1 | 149.9 | 154.4 | 152.1 | 123.2 | top, guide |  |
| 34 | Feralheart Sash (226772) | 117.1 |  |  | 13.2 | 130.3 | 137.3 | 132.3 | 137.0 | 121.5 | set partner |  |
| 47 | Highlander's Lizardhide Girdle (20046) | 111.3 |  |  | 8.9 | 120.2 | 127.3 | 121.5 | 126.9 | 111.7 | set partner |  |
| 55 | Feralheart Cord (226780) | 91.8 |  |  | 13.2 | 105.0 | 105.0 | 113.0 | 106.1 | 88.1 | set partner |  |
| 68 | Wildheart Belt (16716) | 77.3 |  |  | 18.6 | 95.9 | 95.5 | 102.0 | 96.3 | 80.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Dreadmist Belt (16702) | 59.3 |  |  | 6.6 | 65.9 | 65.5 | 71.4 | 66.6 | 56.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Magister's Belt (16685) | 46.4 |  |  | 6.6 | 52.9 | 51.8 | 56.2 | 52.4 | 43.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Devout Belt (16696) | 38.1 |  |  | 6.6 | 44.6 | 43.6 | 46.7 | 43.9 | 36.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (31 of 1316 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greatbear Legguards (278958) | 333.6 |  |  |  | 333.6 | 436.4 | 350.8 | 370.6 | 319.9 | top, current | yes |
| 2 | Grovekeeper Leggings (280989) | 311.2 |  |  | 28.5 | 339.7 | 384.1 | 361.3 | 367.9 | 314.9 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Nightsaber Leggings (279488) | 298.2 |  |  |  | 298.2 | 370.0 | 300.0 | 346.9 | 280.6 | top |  |
| 4 | Sentinel's Leather Pants (22749) | 313.1 |  |  |  | 313.1 | 356.8 | 333.0 | 357.4 | 294.1 | top |  |
| 5 | Feralheart Legguards (226799) | 295.0 |  |  | 13.2 | 308.2 | 346.6 | 329.3 | 330.1 | 282.0 | top, guide |  |
| 6 | Leggings of Forgotten Duty (278248) | 268.9 |  |  |  | 268.9 | 336.2 | 283.5 | 289.2 | 245.1 | top |  |
| 7 | Grovekeeper Leggings (273896) | 288.8 |  |  |  | 288.8 | 329.2 | 309.1 | 314.8 | 265.6 | top, guide |  |
| 8 | Dusksong Dungarees (278294) | 275.2 |  |  |  | 275.2 | 315.6 | 290.3 | 315.2 | 259.1 | top |  |
| 9 | Plaguehound Leggings (18736) | 235.9 |  |  |  | 235.9 | 310.5 | 228.9 | 284.7 | 227.2 | top |  |
| 10 | Grovekeeper Kilt (280995) | 271.2 |  |  | 8.9 | 280.1 | 300.7 | 303.0 | 300.4 | 253.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Sentinel's Lizardhide Pants (22750) | 272.9 |  |  |  | 272.9 | 288.1 | 296.3 | 287.9 | 243.5 | top |  |
| 12 | Blademaster Leggings (12963) | 232.8 |  |  |  | 232.8 | 293.6 | 201.5 | 266.9 | 221.0 | top |  |
| 13 | Warstrife Leggings (11821) | 254.8 |  |  |  | 254.8 | 292.0 | 264.3 | 279.6 | 228.1 | top, guide |  |
| 14 | Leggings of the White Summit (278319) | 269.0 |  |  |  | 269.0 | 279.8 | 286.8 | 279.7 | 247.2 | top |  |
| 15 | Warbear Woolies (15065) | 255.8 |  |  |  | 255.8 | 281.4 | 276.1 | 278.9 | 237.2 | top, guide |  |
| 16 | Grovekeeper Kilt (273888) | 253.0 |  |  |  | 253.0 | 272.1 | 274.4 | 272.0 | 227.6 | top |  |
| 17 | Shadowcraft Pants (16709) | 209.5 |  |  | 17.4 | 226.9 | 258.7 | 243.5 | 258.7 | 207.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Leggings of Freedom and Sorrow (270115) | 215.8 |  |  |  | 215.8 | 258.1 | 228.4 | 243.0 | 197.2 | top |  |
| 19 | Cadaverous Leggings (14638) | 218.6 |  |  | 16.1 | 234.7 | 241.9 | 250.3 | 241.8 | 208.6 | top |  |
| 20 | Feralheart Trousers (226791) | 218.1 |  |  | 13.2 | 231.2 | 245.4 | 249.2 | 245.1 | 207.2 | top |  |
| 21 | Defias Enforcer's Legguards (276746) | 180.6 |  |  |  | 180.6 | 247.0 | 177.4 | 222.9 | 183.6 | top, unvalued: set not in the sim |  |
| 22 | Devilsaur Leggings (15062) | 202.9 |  |  | 23.8 | 226.6 | 236.6 | 236.4 | 234.7 | 212.6 | top |  |
| 36 | Grovekeeper Trousers (281001) | 159.9 |  |  | 21.9 | 181.8 | 182.1 | 196.6 | 184.0 | 153.0 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 44 | Wildheart Kilt (16719) | 157.2 |  |  | 18.6 | 175.9 | 177.2 | 189.1 | 177.3 | 152.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Stormshroud Pants (15057) | 164.9 |  |  |  | 164.9 | 187.1 | 153.4 | 184.9 | 158.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 62 | Grovekeeper Legguards (280971) | 157.8 |  |  | 0.4 | 158.2 | 158.4 | 172.8 | 160.5 | 129.5 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 74 | Feralheart Pants (226787) | 130.9 |  |  | 13.2 | 144.0 | 144.2 | 155.2 | 145.5 | 119.1 | set partner |  |
| 82 | Feralheart Kilt (226779) | 127.4 |  |  | 13.2 | 140.5 | 140.8 | 151.1 | 141.6 | 116.1 | set partner |  |
| 85 | Magister's Leggings (16687) | 100.6 |  |  | 6.6 | 107.2 | 140.2 | 94.1 | 119.1 | 100.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Dreadmist Leggings (16699) | 90.0 |  |  | 6.6 | 96.6 | 96.7 | 105.2 | 98.3 | 81.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Devout Skirt (16694) | 79.4 |  |  | 6.6 | 85.9 | 85.7 | 93.0 | 87.0 | 72.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (33 of 1109 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 229.6 |  |  | 28.5 | 258.0 | 311.8 | 254.3 | 276.4 | 243.6 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Ashleaf Treads (278409) | 246.4 |  |  |  | 246.4 | 308.7 | 238.1 | 268.7 | 232.8 | top |  |
| 3 | Stillwater Striders (278930) | 236.7 |  |  |  | 236.7 | 274.3 | 248.3 | 273.7 | 226.0 | top |  |
| 4 | Drudge Boots (21532) | 241.6 |  |  |  | 241.6 | 265.0 | 263.5 | 265.1 | 218.7 | top |  |
| 5 | Grovekeeper Sandals (280996) | 227.2 |  |  | 8.9 | 236.1 | 262.3 | 254.7 | 261.8 | 216.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 6 | Boots of Hidden Tracks (278503) | 232.8 |  |  |  | 232.8 | 258.9 | 253.9 | 260.9 | 208.8 | top |  |
| 7 | Foreststalker Treads (278480) | 228.3 |  |  |  | 228.3 | 258.7 | 240.5 | 259.0 | 215.6 | top |  |
| 8 | Grovekeeper Treads (273899) | 209.4 |  |  |  | 209.4 | 256.5 | 206.8 | 225.5 | 195.6 | top, guide |  |
| 9 | Feralheart Treads (226803) | 220.0 |  |  | 13.2 | 233.2 | 252.5 | 252.2 | 248.0 | 211.2 | top, guide |  |
| 10 | Summitrider Footpads (278274) | 183.0 |  |  |  | 183.0 | 249.9 | 156.2 | 207.6 | 174.1 | top |  |
| 11 | Grovekeeper Sandals (273891) | 205.9 |  |  |  | 205.9 | 229.5 | 222.7 | 229.0 | 188.1 | top |  |
| 12 | Ash Covered Boots (18716) | 195.0 |  |  |  | 195.0 | 227.6 | 200.6 | 222.5 | 174.3 | top, guide |  |
| 13 | Shadowcraft Boots (16711) | 168.7 |  |  | 17.4 | 186.2 | 223.8 | 191.7 | 216.0 | 174.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Boots of Ferocity (22472) | 191.6 |  |  |  | 191.6 | 220.7 | 203.4 | 208.3 | 175.6 | top, guide |  |
| 15 | Highlander's Leather Boots (20052) | 183.7 |  |  | 17.7 | 201.4 | 218.4 | 218.0 | 218.9 | 182.4 | top |  |
| 16 | Dunestalker's Boots (20715) | 186.9 |  |  |  | 186.9 | 211.9 | 201.5 | 211.0 | 171.7 | top |  |
| 17 | Dawn Treaders (19052) | 192.0 |  |  |  | 192.0 | 211.1 | 209.0 | 211.6 | 174.4 | top |  |
| 18 | Grovewalker Treads (278211) | 182.3 |  |  |  | 182.3 | 208.7 | 194.4 | 205.7 | 168.6 | top |  |
| 19 | Feralheart Walkers (226794) | 180.6 |  |  | 13.2 | 193.8 | 208.5 | 208.1 | 208.1 | 175.1 | top |  |
| 20 | Grovekeeper Stompers (281002) | 146.9 |  |  | 21.9 | 168.8 | 206.1 | 157.9 | 182.7 | 155.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 21 | Mongoose Boots (18506) | 171.3 |  |  |  | 171.3 | 200.3 | 184.1 | 199.8 | 157.0 | top |  |
| 22 | Swiftwalker Boots (12553) | 172.9 |  |  |  | 172.9 | 199.9 | 185.9 | 198.9 | 159.3 | top |  |
| 23 | Highlander's Lizardhide Boots (20053) | 170.0 |  |  | 8.9 | 178.8 | 190.4 | 194.1 | 191.1 | 158.8 | top |  |
| 24 | Cadaverous Walkers (14641) | 160.1 |  |  | 16.1 | 176.2 | 178.9 | 192.5 | 180.2 | 155.1 | top, guide |  |
| 43 | Defias Enforcer's Prowlers (287021) | 140.7 |  |  |  | 140.7 | 142.9 | 154.3 | 143.5 | 123.1 | unvalued: set not in the sim |  |
| 58 | Grovekeeper Boots (280967) | 123.1 |  |  | 0.4 | 123.5 | 123.1 | 134.2 | 124.6 | 100.6 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 65 | Feralheart Galoshes (226774) | 104.0 |  |  | 13.2 | 117.2 | 117.2 | 125.7 | 118.0 | 97.4 | set partner |  |
| 66 | Feralheart Sandals (226781) | 100.6 |  |  | 13.2 | 113.8 | 113.8 | 122.1 | 114.7 | 94.2 | set partner |  |
| 72 | Wildheart Boots (16715) | 90.6 |  |  | 18.6 | 109.2 | 109.4 | 116.9 | 110.3 | 91.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Dreadmist Sandals (16704) | 86.8 |  |  | 6.6 | 93.4 | 93.9 | 102.8 | 95.9 | 80.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Devout Sandals (16691) | 59.5 |  |  | 6.6 | 66.1 | 66.0 | 71.5 | 67.0 | 55.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Magister's Boots (16682) | 54.3 |  |  | 6.6 | 60.8 | 60.5 | 65.2 | 61.1 | 50.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Stormcloth Boots (10039) | 56.7 |  |  |  | 56.7 | 57.3 | 62.9 | 58.4 | 48.1 | unvalued: set not in the sim |  |

## finger (35 of 994 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 125.5 |  |  |  | 125.5 | 197.4 | 100.7 | 161.2 | 135.8 | top, current | yes |
| 2 | Warden's Signet of Vigilance (275984) | 105.5 |  |  |  | 105.5 | 183.1 | 106.6 | 123.4 | 113.3 | top, current | yes |
| 3 | Watcher's Signet of Vigilance (275980) | 98.9 |  |  |  | 98.9 | 176.4 | 99.1 | 116.4 | 107.3 | top |  |
| 4 | Band of the Better Half (284716) | 103.4 |  |  |  | 103.4 | 172.0 | 107.7 | 116.4 | 114.5 | top, unvalued: set not in the sim |  |
| 5 | Tracker's Signet of Vigilance (275975) | 88.4 |  |  |  | 88.4 | 163.1 | 88.1 | 104.8 | 97.2 | top |  |
| 6 | Cutthroat's Signet (272408) | 100.7 |  |  |  | 100.7 | 155.1 | 85.0 | 130.7 | 108.4 | top, guide |  |
| 7 | Warden's Signet of Ferocity (275981) | 114.4 |  |  |  | 114.4 | 153.4 | 102.0 | 129.1 | 118.4 | top |  |
| 8 | Don Julio's Band (19325) | 106.0 |  |  |  | 106.0 | 151.0 | 84.5 | 125.9 | 118.8 | top, guide |  |
| 9 | Nordrassil's Ward (279518) | 124.2 |  |  |  | 124.2 | 147.9 | 132.5 | 133.6 | 118.7 | top |  |
| 10 | Watcher's Signet of Ferocity (275976) | 105.9 |  |  |  | 105.9 | 144.7 | 92.6 | 120.4 | 110.2 | top |  |
| 11 | Ring of Root and Star (278506) | 122.6 |  |  |  | 122.6 | 143.5 | 131.8 | 136.2 | 119.5 | top |  |
| 12 | Initiate's Signet of Vigilance (275971) | 71.2 |  |  |  | 71.2 | 143.1 | 69.5 | 86.3 | 81.2 | top |  |
| 13 | Tracker's Signet of Ferocity (275972) | 91.5 |  |  |  | 91.5 | 129.9 | 76.6 | 105.5 | 96.4 | top |  |
| 14 | Band of the Bound Wyrm (278395) | 80.9 |  |  |  | 80.9 | 126.1 | 61.3 | 98.2 | 86.3 | top |  |
| 15 | Myrmidon's Signet (2246) | 113.6 |  |  |  | 113.6 | 123.9 | 125.5 | 124.9 | 109.1 | top |  |
| 16 | Ring of Violet Diamonds (278921) | 65.4 |  |  |  | 65.4 | 122.5 | 65.8 | 74.7 | 77.2 | top |  |
| 17 | Initiate's Signet of Ferocity (275968) | 82.9 |  |  |  | 82.9 | 121.1 | 67.2 | 96.8 | 88.2 | top |  |
| 18 | Ring of Awareness (272409) | 91.6 |  |  |  | 91.6 | 116.8 | 94.2 | 99.3 | 90.1 | top, guide |  |
| 19 | Ring of Last Light (278311) | 107.8 |  |  |  | 107.8 | 116.6 | 110.7 | 115.6 | 112.1 | top |  |
| 20 | Protector's Band (19514) | 101.2 |  |  |  | 101.2 | 116.1 | 110.0 | 115.6 | 100.0 | top |  |
| 22 | Ezra's Seal of Authenticity (276396) | 95.6 |  |  |  | 95.6 | 108.8 | 99.1 | 103.8 | 90.0 | top |  |
| 23 | Drakeclaw Band of Eluding (10795, suffix 1769) | 80.3 |  |  |  | 80.3 | 108.4 | 74.7 | 100.3 | 77.4 | top |  |
| 25 | Band of the Steadfast Hero (22331) | 87.5 |  |  |  | 87.5 | 107.4 | 91.6 | 94.2 | 85.0 | top, guide |  |
| 26 | Nighthunt Signet (278547) | 95.8 |  |  |  | 95.8 | 107.2 | 104.3 | 107.3 | 92.4 | top |  |
| 28 | Innervating Band (18701) | 83.8 |  |  |  | 83.8 | 102.6 | 91.2 | 103.1 | 82.9 | top |  |
| 29 | Magma Forged Band (22255) | 86.9 |  |  |  | 86.9 | 102.5 | 94.3 | 102.2 | 86.2 | top |  |
| 31 | Band of Flesh (13373) | 86.3 |  |  |  | 86.3 | 91.6 | 96.5 | 93.2 | 81.0 | top, guide |  |
| 32 | Naglering (11669) | 60.2 | 19.6 |  |  | 79.7 | 94.1 | 83.4 | 85.4 | 76.5 | guide |  |
| 34 | Band of the Ogre King (18522) | 83.9 |  |  |  | 83.9 | 85.8 | 93.1 | 86.3 | 79.8 | top |  |
| 38 | Ring of Feral Hunger (279512) | 81.1 |  |  |  | 81.1 | 82.3 | 89.3 | 82.6 | 76.6 | top |  |
| 43 | Ouroboros Ring (260216) | 76.1 |  |  |  | 76.1 | 78.2 | 85.7 | 79.5 | 70.3 | guide |  |
| 54 | Ring of Demonic Potency (18315) | 60.4 |  |  |  | 60.4 | 79.6 | 62.0 | 66.8 | 58.5 | guide |  |
| 68 | Signet of the Soulless Rider (284102) | 52.7 |  |  |  | 52.7 | 72.5 | 44.8 | 58.7 | 56.9 | unvalued: set not in the sim |  |
| 86 | Ring of Protection (15855) | 48.7 |  |  |  | 48.7 | 50.5 | 55.8 | 51.9 | 43.4 | guide |  |
| 157 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (69 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 302.4 |  |  | 302.4 | 302.4 | 302.4 | 302.4 | 302.4 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 30.9 | 109.7 |  |  | 140.6 | 147.6 | 135.4 | 146.6 | 148.1 | top |  |
| 3 | Adaptive Combat Assistant (272437) | 16.2 | 69.0 |  |  | 85.2 | 146.2 | 81.1 | 95.5 | 98.4 | top, current | yes |
| 4 | Everlook Delivery Bot (274760) | 0.0 | 140.4 |  |  | 140.4 | 140.4 | 140.4 | 140.4 | 140.4 | top |  |
| 5 | Everlook Pathcarver (274759) | 0.0 | 125.1 |  |  | 125.1 | 125.1 | 126.2 | 125.1 | 125.1 | top |  |
| 6 | Flamebreak Talisman (280071) | 18.5 | 90.0 |  |  | 108.5 | 113.3 | 119.6 | 115.7 | 117.5 | top |  |
| 7 | Darkmoon Card: Heroism (19287) | 0.0 | 99.4 |  |  | 99.4 | 99.4 | 99.4 | 99.4 | 99.4 | top |  |
| 8 | Seed of Eternity (278208) | 72.1 |  |  |  | 72.1 | 99.3 | 72.4 | 80.4 | 70.8 | top |  |
| 9 | Heart of Wyrmthalak (22321) | 14.1 | 69.0 |  |  | 83.1 | 86.8 | 91.6 | 88.6 | 90.0 | top, guide |  |
| 10 | Stormpike Insignia Rank 6 (17904) | 71.6 |  |  |  | 71.6 | 86.9 | 60.5 | 87.8 | 62.2 | top, unvalued: unmodelled use |  |
| 11 | Onyxia Blood Talisman (18406) | 58.4 |  |  |  | 58.4 | 86.8 | 71.3 | 74.2 | 73.1 | top |  |
| 12 | Defender's Grip Stabilizer (272440) | 50.7 |  |  |  | 50.7 | 85.5 | 45.1 | 59.2 | 53.2 | top, guide |  |
| 13 | Smokey's Lighter (13171) | 0.0 | 81.5 |  |  | 81.5 | 81.5 | 81.5 | 81.5 | 81.5 | top |  |
| 14 | Prism of Duality (278304) | 28.5 |  |  |  | 28.5 | 72.9 | 1.7 | 43.0 | 38.7 | top |  |
| 15 | Eye of the Beast (13968) | 30.9 | 33.9 |  |  | 64.8 | 71.9 | 59.6 | 70.8 | 72.4 | top |  |
| 16 | Golden Banana (270226) | 0.0 | 68.6 |  |  | 68.6 | 68.6 | 68.6 | 68.6 | 68.6 | top |  |
| 17 | Cleansed Vilebranch Medallion (270275) | 34.9 |  |  |  | 34.9 | 61.3 | 20.7 | 43.4 | 40.8 | top, guide |  |
| 18 | Smolderweb's Eye (13213) | 23.8 |  |  |  | 23.8 | 60.7 | 1.7 | 35.8 | 32.2 | top |  |
| 19 | Darkmoon Card: Maelstrom (19289) | 0.0 | 60.7 |  |  | 60.7 | 60.7 | 60.7 | 60.7 | 60.7 | top, guide |  |
| 20 | The Lion Horn of Stormwind (14557) | 31.2 |  |  |  | 31.2 | 52.6 | 27.8 | 36.4 | 32.7 | top, guide |  |
| 21 | Behemoth Bones (280065) | 44.4 |  |  |  | 44.4 | 45.8 | 47.9 | 44.4 | 44.3 | top |  |
| 22 | Talisman of Arathor (20071) | 39.7 |  |  |  | 39.7 | 40.2 | 45.2 | 41.9 | 35.9 | top, unvalued: unmodelled use |  |
| 23 | Volunteer's Lucky Seal (271906) | 37.4 |  |  |  | 37.4 | 39.0 | 44.9 | 40.9 | 36.4 | top |  |
| 24 | Scalding Flamehoof (280074) | 39.6 |  |  |  | 39.6 | 44.8 | 43.0 | 44.8 | 38.6 | top |  |
| 25 | Hand of Justice (11815) | 15.7 | 27.6 |  |  | 43.2 | 43.7 | 44.5 | 43.2 | 43.2 | top, guide |  |
| 27 | Mark of Tyranny (13966) | 35.8 |  |  |  | 35.8 | 43.5 | 30.2 | 43.9 | 31.1 | top, guide |  |
| 28 | Stormpike Insignia Rank 3 (17901) | 35.8 |  |  |  | 35.8 | 43.5 | 30.2 | 43.9 | 31.1 | unvalued: unmodelled use |  |
| 29 | Stormpike Insignia Rank 4 (17902) | 35.8 |  |  |  | 35.8 | 43.5 | 30.2 | 43.9 | 31.1 | unvalued: unmodelled use |  |
| 30 | Stormpike Insignia Rank 5 (17903) | 35.8 |  |  |  | 35.8 | 43.5 | 30.2 | 43.9 | 31.1 | unvalued: unmodelled use |  |
| 31 | Arena Grand Master (19024) | 35.8 |  |  |  | 35.8 | 43.5 | 30.2 | 43.9 | 31.1 | top, unvalued: unmodelled use |  |
| 32 | Counterattack Lodestone (18537) | 39.2 |  |  |  | 39.2 | 40.4 | 42.3 | 39.1 | 39.1 | top |  |
| 35 | Talisman of Arathor (21117) | 33.1 |  |  |  | 33.1 | 33.5 | 37.7 | 34.9 | 29.9 | unvalued: unmodelled use |  |
| 40 | Force of Will (11810) | 15.6 | 6.8 |  |  | 22.5 | 33.1 | 20.7 | 25.1 | 23.2 | guide |  |
| 41 | Vigilance Charm (18370) | 29.2 |  |  |  | 29.2 | 30.2 | 31.6 | 29.2 | 29.2 | guide |  |
| 42 | Hyper-Radiant Flame Reflector (18638) | 19.6 |  |  |  | 19.6 | 24.6 | 31.4 | 27.2 | 29.1 | unvalued: unmodelled use |  |
| 43 | Mark of the Chosen (17774) | 0.0 | 30.7 |  |  | 30.7 | 30.7 | 30.7 | 30.7 | 30.7 | guide |  |
| 44 | Cannonball Runner (13382) | 11.9 |  |  |  | 11.9 | 30.4 | 0.7 | 17.9 | 16.1 | guide: unmodelled use |  |
| 48 | Bolt's Charged Eyeball (280032) | 0.0 | 25.5 |  |  | 25.5 | 25.5 | 25.5 | 25.5 | 25.5 | guide |  |
| 53 | Smoking Heart of the Mountain (11811) | 7.6 |  |  |  | 7.6 | 9.6 | 12.6 | 10.6 | 11.3 | guide |  |
| 60 | Infernal Lasso (219345) | 1.6 |  |  |  | 1.6 | 1.7 | 1.8 | 1.6 | 1.6 | unvalued: unmodelled use |  |
| 67 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.6 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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
| 113 | Ankh of Life (1713) | -0.1 |  |  |  | -0.1 | -0.2 | -0.2 | -0.1 | -0.2 | unvalued: unmodelled use |  |

## mainhand (62 of 883 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 64.8 | 517.9 |  |  | 582.7 | 590.3 | 587.5 | 588.6 | 583.3 | top, top two-hand, guide |  |
| 2 | Sorlandris, Branch of a Thousand Shapes (278477) | 191.1 |  |  |  | 191.1 | 221.6 | 207.0 | 221.5 | 187.5 | top, top two-hand |  |
| 3 | Worldspine Maul (278427) | 198.2 |  |  |  | 198.2 | 208.7 | 212.5 | 209.8 | 195.8 | top, top two-hand | yes |
| 4 | Ancient Verdict (278991) | 185.0 |  |  |  | 185.0 | 206.9 | 201.2 | 195.0 | 176.7 | top, top two-hand, current |  |
| 5 | The Unstoppable Force (19323) | 170.6 |  |  |  | 170.6 | 187.1 | 172.2 | 185.7 | 180.3 | top, top two-hand, guide: unmodelled chance on hit |  |
| 6 | Impervious Giant (11921) | 133.4 |  |  |  | 133.4 | 182.0 | 112.1 | 158.0 | 147.0 | top, top two-hand, guide |  |
| 7 | Abysswalker Greathammer (280206) | 155.4 |  |  |  | 155.4 | 158.8 | 172.5 | 159.7 | 147.7 | top, top two-hand |  |
| 8 | Ironbark Staff (20069) | 155.4 |  |  |  | 155.4 | 171.4 | 156.6 | 170.8 | 161.6 | top, top two-hand |  |
| 9 | Hammer of Thundering Hooves (280018) | 157.2 |  |  |  | 157.2 | 167.2 | 165.5 | 166.3 | 159.3 | top, top two-hand |  |
| 10 | Unyielding Maul (18531) | 122.8 |  |  |  | 122.8 | 155.2 | 129.7 | 135.3 | 116.2 | top, top two-hand, guide |  |
| 11 | Fierce Mauler of the Beast (15266, suffix 990574) | 132.1 |  |  |  | 132.1 | 147.3 | 145.7 | 148.7 | 127.2 | top, top two-hand |  |
| 11 | Fierce Mauler of the Monkey (15266, suffix 635) | 124.4 |  |  |  | 124.4 | 147.3 | 136.5 | 148.8 | 121.0 | top |  |
| 12 | Brutehammer of the Beast (15267, suffix 990574) | 132.1 |  |  |  | 132.1 | 147.3 | 145.7 | 148.7 | 127.2 | top, top two-hand |  |
| 12 | Brutehammer of the Monkey (15267, suffix 635) | 124.4 |  |  |  | 124.4 | 147.3 | 136.5 | 148.8 | 121.0 | top, top two-hand |  |
| 13 | Lord Valthalak's Staff of Command (22335) | 109.5 |  |  |  | 109.5 | 146.7 | 97.0 | 123.9 | 109.7 | top |  |
| 14 | Solstice Staff of the Beast (15278, suffix 990542) | 125.9 |  |  |  | 125.9 | 140.9 | 138.8 | 142.2 | 121.2 | top |  |
| 15 | Alcaz Willcrusher (276732) | 125.1 |  |  |  | 125.1 | 141.7 | 119.0 | 139.2 | 128.0 | top, top two-hand |  |
| 16 | Painbringer of the Beast (15265, suffix 990545) | 119.0 |  |  |  | 119.0 | 132.7 | 131.2 | 134.0 | 114.5 | top |  |
| 16 | Painbringer of the Monkey (15265, suffix 632) | 117.5 |  |  |  | 117.5 | 139.1 | 129.0 | 140.6 | 114.3 | top |  |
| 17 | Magus Long Staff of the Beast (15276, suffix 990545) | 119.0 |  |  |  | 119.0 | 132.7 | 131.2 | 134.0 | 114.5 | top |  |
| 17 | Magus Long Staff of the Monkey (15276, suffix 632) | 117.5 |  |  |  | 117.5 | 139.1 | 129.0 | 140.6 | 114.3 | top |  |
| 18 | Greenhammer (279261) | 92.3 |  |  |  | 92.3 | 139.6 | 77.2 | 115.9 | 98.0 | top one-hand, top, guide |  |
| 19 | Headmaster's Charge (13937) | 117.1 | 3.9 |  |  | 120.9 | 123.4 | 136.7 | 126.4 | 111.2 | top |  |
| 20 | Fist of Omokk (13167) | 124.5 |  |  |  | 124.5 | 127.6 | 136.7 | 126.6 | 120.6 | top |  |
| 21 | Slavedriver's Cane (13372) | 124.5 |  |  |  | 124.5 | 127.6 | 136.7 | 126.6 | 120.6 | top |  |
| 22 | Pylon Poker (287046) | 96.7 |  |  |  | 96.7 | 135.9 | 80.1 | 108.7 | 105.0 | top |  |
| 23 | Wild Malleus (260215) | 117.2 |  |  |  | 117.2 | 132.4 | 128.1 | 132.3 | 114.8 | top |  |
| 24 | Backbreaker of the Beast (15264, suffix 990515) | 115.6 |  |  |  | 115.6 | 129.4 | 127.5 | 130.5 | 111.5 | top |  |
| 24 | Backbreaker of the Monkey (15264, suffix 629) | 110.6 |  |  |  | 110.6 | 130.9 | 121.4 | 132.3 | 107.6 | top |  |
| 25 | Blanchard's Stout (13046) | 113.5 |  |  |  | 113.5 | 117.4 | 128.3 | 118.4 | 111.3 | top |  |
| 26 | Hand of the Zealous (276397) | 118.6 |  |  |  | 118.6 | 126.4 | 124.0 | 127.5 | 118.0 | top |  |
| 29 | Ironfoe (11684) | 0.0 | 123.2 |  |  | 123.2 | 123.2 | 123.2 | 123.2 | 123.2 | top, top one-hand |  |
| 33 | Dream's Divide (279513) | 79.0 |  |  |  | 79.0 | 117.1 | 63.3 | 92.6 | 83.3 | top one-hand |  |
| 37 | Mastersmith's Hammer (18048) | 70.5 |  |  |  | 70.5 | 108.8 | 54.3 | 84.4 | 75.6 | top one-hand |  |
| 43 | Stormwraith's Talon (278220) | 86.7 |  |  |  | 86.7 | 98.2 | 92.3 | 99.4 | 86.5 | top one-hand |  |
| 48 | Shadowblade (2163) | 41.8 | 10.5 |  |  | 52.3 | 95.4 | 31.0 | 70.3 | 61.5 | top one-hand |  |
| 50 | Spire of the Stoneshaper (12532) | 80.4 |  |  |  | 80.4 | 80.9 | 89.9 | 82.9 | 72.8 | unvalued: unmodelled use |  |
| 52 | Sageclaw (20070) | 78.8 |  |  |  | 78.8 | 87.6 | 79.9 | 86.6 | 83.1 | top one-hand |  |
| 53 | Secare'alas, Edge of Shattering Skies (278461) | 50.2 |  |  |  | 50.2 | 87.5 | 31.5 | 63.8 | 56.2 | top one-hand |  |
| 54 | Deepscar Knucklebreaker (278555) | 81.9 |  |  |  | 81.9 | 86.7 | 87.2 | 87.3 | 81.6 | top one-hand |  |
| 56 | Scarlet Kris (5267) | 69.1 |  |  |  | 69.1 | 81.8 | 75.9 | 82.7 | 67.2 | top one-hand |  |
| 57 | Lefty's Brass Knuckle (22317) | 66.6 |  |  |  | 66.6 | 82.1 | 71.1 | 80.7 | 68.2 | top one-hand |  |
| 59 | Bagh Nakh (250618) | 63.4 |  |  |  | 63.4 | 79.5 | 68.5 | 79.6 | 63.5 | top one-hand |  |
| 66 | Grove Subjugator's Blade (287034) | 64.5 |  |  |  | 64.5 | 72.7 | 63.6 | 71.6 | 70.0 | top one-hand |  |
| 70 | Timeworn Mace (18376) | 63.1 |  |  |  | 63.1 | 64.7 | 70.8 | 65.7 | 58.8 | top one-hand |  |
| 72 | Hammer of the Vesper (18683) | 63.1 |  |  |  | 63.1 | 64.3 | 70.4 | 65.3 | 59.2 | top one-hand |  |
| 75 | Mass of McGowan (13006) | 62.3 |  |  |  | 62.3 | 63.7 | 69.2 | 64.1 | 59.1 | top one-hand |  |
| 85 | Felstriker (12590) | 0.0 | 65.7 |  |  | 65.7 | 65.7 | 65.7 | 65.7 | 65.7 | top one-hand |  |
| 104 | Enchanted Azsharite Felbane Staff (10698) | 52.2 |  |  |  | 52.2 | 53.8 | 56.3 | 52.2 | 52.1 | unvalued: unmodelled use |  |
| 131 | Hammer of the Titans (12796) | 43.9 |  |  |  | 43.9 | 45.2 | 47.3 | 43.8 | 43.8 | unvalued: unmodelled chance on hit |  |
| 143 | Fist of Stone (17733) | 36.3 |  |  |  | 36.3 | 36.8 | 41.4 | 38.3 | 32.8 | unvalued: unmodelled chance on hit |  |
| 153 | Eskhandar's Right Claw (18203) | 0.0 | 25.7 |  | 8.7 | 34.4 | 34.4 | 34.4 | 34.4 | 34.4 | set partner |  |
| 172 | Enchanted Azsharite Felbane Dagger (10697) | 23.5 |  |  |  | 23.5 | 24.2 | 25.4 | 23.5 | 23.5 | unvalued: unmodelled use |  |
| 190 | Fist of the Damned (10804) | 7.8 |  |  |  | 7.8 | 13.2 | 6.9 | 9.1 | 8.2 | unvalued: unmodelled chance on hit |  |
| 202 | Fist of Stone (17943) | 5.0 |  |  |  | 5.0 | 5.4 | 5.8 | 5.5 | 4.4 | unvalued: unmodelled chance on hit |  |
| 205 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 207 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 208 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 209 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 210 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 212 | Malown's Slam (13393) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 214 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (26 of 725 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 76.0 |  |  |  | 76.0 | 90.0 | 83.4 | 90.9 | 74.0 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 76.0 |  |  |  | 76.0 | 90.0 | 83.4 | 90.9 | 74.0 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 76.0 |  |  |  | 76.0 | 90.0 | 83.4 | 90.9 | 74.0 | top |  |
| 4 | Tome of Knowledge (13385) | 79.3 |  |  |  | 79.3 | 89.7 | 86.1 | 89.6 | 77.3 | top |  |
| 5 | Elegant Scepter of the Monkey (15940, suffix 611) | 69.1 |  |  |  | 69.1 | 81.8 | 75.9 | 82.7 | 67.2 | top |  |
| 6 | Bonecaster's Star of the Monkey (15986, suffix 611) | 69.1 |  |  |  | 69.1 | 81.8 | 75.9 | 82.7 | 67.2 | top |  |
| 7 | Astral Orb of the Monkey (15987, suffix 611) | 69.1 |  |  |  | 69.1 | 81.8 | 75.9 | 82.7 | 67.2 | top |  |
| 8 | Resplendent Orb of the Monkey (15988, suffix 611) | 69.1 |  |  |  | 69.1 | 81.8 | 75.9 | 82.7 | 67.2 | top |  |
| 9 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 62.2 |  |  |  | 62.2 | 73.6 | 68.3 | 74.4 | 60.5 | top |  |
| 10 | Duskwoven Branch of the Monkey (15936, suffix 608) | 62.2 |  |  |  | 62.2 | 73.6 | 68.3 | 74.4 | 60.5 | top |  |
| 11 | Mystical Orb of the Monkey (15938, suffix 608) | 62.2 |  |  |  | 62.2 | 73.6 | 68.3 | 74.4 | 60.5 | top |  |
| 12 | Councillor's Scepter of the Monkey (15939, suffix 608) | 62.2 |  |  |  | 62.2 | 73.6 | 68.3 | 74.4 | 60.5 | top |  |
| 13 | Opulent Scepter of the Monkey (15984, suffix 608) | 62.2 |  |  |  | 62.2 | 73.6 | 68.3 | 74.4 | 60.5 | top |  |
| 14 | Arachnidian Branch of the Monkey (15985, suffix 608) | 62.2 |  |  |  | 62.2 | 73.6 | 68.3 | 74.4 | 60.5 | top |  |
| 15 | Skull of Burning Shadows (13524) | 34.6 |  |  |  | 34.6 | 74.4 | 18.8 | 50.9 | 48.4 | top |  |
| 16 | Scepter of Interminable Focus (22329) | 43.3 |  |  |  | 43.3 | 68.3 | 26.4 | 54.8 | 54.6 | top |  |
| 17 | Gossamer Rod of the Monkey (7557, suffix 605) | 55.3 |  |  |  | 55.3 | 65.4 | 60.7 | 66.1 | 53.8 | top |  |
| 18 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 55.3 |  |  |  | 55.3 | 65.4 | 60.7 | 66.1 | 53.8 | top |  |
| 19 | Gaea's Scepter of the Monkey (15983, suffix 605) | 55.3 |  |  |  | 55.3 | 65.4 | 60.7 | 66.1 | 53.8 | top |  |
| 20 | Insurgent's Manifesto (271932) | 58.4 |  |  |  | 58.4 | 58.8 | 66.0 | 61.0 | 52.6 | top |  |
| 21 | Despair's End (278405) | 49.6 |  |  |  | 49.6 | 49.4 | 55.4 | 51.2 | 44.3 | top |  |
| 22 | Brightly Glowing Stone (18523) | 48.3 |  |  |  | 48.3 | 49.0 | 55.0 | 50.9 | 43.8 | top |  |
| 31 | Furbolg Medicine Pouch (16768) | 33.1 |  |  |  | 33.1 | 33.5 | 37.7 | 34.9 | 29.9 | unvalued: unmodelled use |  |
| 34 | Ancient Cornerstone Grimoire (17067) | 31.6 |  |  |  | 31.6 | 31.2 | 34.8 | 32.0 | 28.1 | unvalued: unmodelled use |  |
| 37 | Book of the Dead (13353) | 27.6 |  |  |  | 27.6 | 26.9 | 30.3 | 28.0 | 24.1 | unvalued: unmodelled use |  |
| 72 | Lapidis Tankard of Tidesippe (4696) | -53.8 |  |  |  | -53.8 | -72.6 | -57.4 | -71.8 | -56.1 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 2 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, current | yes |
| 5 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Enraged Idol (272428) | 0.0 | -9.3 |  |  | -9.3 | -9.3 | -9.3 | -9.3 | -9.3 | top, guide |  |
| 10 | Idol of the Ursine Twins (279251) | 0.0 | -17.3 |  |  | -17.3 | -17.3 | -17.3 | -17.3 | -17.3 | top, guide |  |

