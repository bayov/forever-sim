# Shortlist: druid_bear_balanced

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `1c5c6647fe42d244f833`, in 2m10s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.3% (below 8% hit), Defense 369.0 (below 440 Defense).

Final set: hit 7.3% (below 8% hit), Defense 369.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 47.9444, Crit 37.9490, Hit 30.8312, Dodge 17.5944, Strength 3.6008, Defense 3.5788
- below 8% hit: Hit 73.6662, Expertise 47.2359, Crit 36.7915, Dodge 15.6698, Strength 3.4592, Defense 3.1877
- above 8% hit: Expertise 43.0208, Crit 34.7154, Dodge 12.3098, Strength 3.6440, Agility 3.0559, Defense 2.8992
- below 440 Defense: Expertise 49.9868, Crit 41.0873, Hit 31.8324, Dodge 29.0774, Agility 4.0562, Strength 3.6198
- above 440 Defense: Expertise 49.6822, Crit 41.9273, Hit 23.5414, Dodge 20.0756, Strength 3.6260, Agility 3.6052

## head (35 of 1248 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Roostkeeper's Visage (278273) | 303.3 |  |  |  | 303.3 | 288.7 | 280.4 | 280.4 | 276.5 | top, current | yes |
| 2 | Mask of the Unforgiven (13404) | 214.1 |  |  |  | 214.1 | 292.2 | 140.8 | 201.8 | 183.1 | top, guide |  |
| 3 | Mask of Festering Madness (278237) | 254.1 |  |  |  | 254.1 | 291.5 | 201.4 | 255.4 | 231.5 | top |  |
| 4 | Mask of the Dreadmother (278936) | 289.8 |  |  |  | 289.8 | 272.6 | 268.7 | 276.3 | 266.2 | top |  |
| 5 | Feralheart Faceguard (226801) | 265.3 |  |  | 13.9 | 279.2 | 264.9 | 260.8 | 264.0 | 257.6 | top, guide |  |
| 6 | Feralheart Cap (226792) | 263.9 |  |  | 13.9 | 277.7 | 264.3 | 262.6 | 275.3 | 267.2 | top |  |
| 7 | Grovekeeper Headdress (280986) | 254.0 |  |  | 22.1 | 276.1 | 261.3 | 253.5 | 263.8 | 250.8 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 8 | Outlaw's Collar (279253) | 275.2 |  |  |  | 275.2 | 260.2 | 252.3 | 273.9 | 264.3 | top, guide |  |
| 9 | Grovekeeper Antlers (280992) | 245.9 |  |  | 17.5 | 263.3 | 250.4 | 251.1 | 254.7 | 246.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Warbear Helm (252485) | 260.8 |  |  |  | 260.8 | 246.9 | 245.0 | 250.4 | 242.9 | top, guide |  |
| 11 | Scarlet Executioner's Guise (284086) | 199.1 |  |  |  | 199.1 | 257.5 | 152.3 | 187.4 | 172.9 | top |  |
| 12 | Eye of Rend (12587) | 233.9 |  |  |  | 233.9 | 246.8 | 206.7 | 222.3 | 217.9 | top |  |
| 13 | Grovekeeper Cowl (280998) | 165.9 |  |  | 30.3 | 196.2 | 233.0 | 156.5 | 177.3 | 167.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 14 | Shadowcraft Cap (16707) | 201.6 |  |  | 18.4 | 219.9 | 207.8 | 205.8 | 217.2 | 206.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Tattered Leather Hood (18698) | 184.3 |  |  |  | 184.3 | 218.5 | 142.0 | 175.3 | 161.3 | top, guide |  |
| 16 | Ghostshroud (11925) | 203.9 |  |  |  | 203.9 | 191.9 | 191.0 | 201.8 | 191.8 | top |  |
| 17 | Defias Enforcer's Mask (287019) | 203.6 |  |  |  | 203.6 | 196.2 | 190.7 | 190.1 | 188.6 | top, guide: set not in the sim |  |
| 18 | Supreme Crown of the Tiger (15439, suffix 723) | 193.9 |  |  |  | 193.9 | 183.1 | 186.4 | 195.4 | 184.9 | top |  |
| 19 | Blue Suede Hat (252482) | 190.9 |  |  |  | 190.9 | 180.4 | 182.3 | 189.3 | 180.4 | top |  |
| 20 | Bone Ring Helm (14539) | 190.0 |  |  |  | 190.0 | 179.7 | 174.5 | 173.1 | 168.7 | top, guide |  |
| 21 | Horns of Varrox (280076) | 189.0 |  |  |  | 189.0 | 181.1 | 181.5 | 172.3 | 170.9 | top |  |
| 22 | Adventurer's Bandana of the Tiger (10261, suffix 720) | 186.1 |  |  |  | 186.1 | 175.7 | 178.8 | 187.0 | 177.0 | top |  |
| 23 | Mighty Helmet of the Tiger (10150, suffix 720) | 185.6 |  |  |  | 185.6 | 175.3 | 178.4 | 186.6 | 176.6 | top |  |
| 24 | Grand Crown of the Tiger (15193, suffix 720) | 185.6 |  |  |  | 185.6 | 175.3 | 178.4 | 186.6 | 176.6 | top |  |
| 25 | Nightshade Helmet of the Tiger (10226, suffix 720) | 184.6 |  |  |  | 184.6 | 174.4 | 177.5 | 185.9 | 175.9 | top |  |
| 36 | Feralheart Cowl (226773) | 151.3 |  |  | 13.9 | 165.1 | 159.4 | 154.3 | 151.0 | 149.8 | set partner |  |
| 37 | Feralheart Headdress (226786) | 149.8 |  |  | 13.9 | 163.7 | 157.8 | 152.4 | 149.3 | 148.3 | set partner |  |
| 48 | Stormrage Cover (16900) | 134.7 |  |  |  | 134.7 | 128.7 | 124.7 | 113.3 | 111.0 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Wildheart Cowl (16720) | 113.7 |  |  | 19.9 | 133.6 | 128.9 | 127.7 | 118.2 | 116.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Grovekeeper Cover (280977) | 126.0 |  |  | 0.5 | 126.5 | 120.9 | 117.1 | 107.1 | 105.2 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 92 | Dreadmist Mask (16698) | 73.2 |  |  | 3.2 | 76.4 | 73.1 | 70.7 | 66.8 | 66.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Devout Crown (16693) | 66.8 |  |  | 3.2 | 70.0 | 67.0 | 64.7 | 60.8 | 60.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Magister's Crown (16686) | 61.2 |  |  | 3.2 | 64.4 | 61.7 | 60.0 | 55.8 | 54.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Twilight Cultist Cowl (20408) | 29.8 |  |  |  | 29.8 | 28.7 | 28.2 | 23.7 | 22.7 | unvalued: set not in the sim |  |
| 130 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (34 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 123.6 |  |  |  | 123.6 | 161.2 | 83.6 | 131.7 | 121.3 | top, current | yes |
| 2 | Gorget of Remorse (278475) | 127.5 |  |  |  | 127.5 | 144.6 | 107.4 | 126.9 | 123.1 | top |  |
| 3 | Great Bear's Mark (278323) | 144.3 |  |  |  | 144.3 | 138.0 | 132.4 | 142.0 | 141.1 | top |  |
| 4 | Skywarden Pendant (278298) | 97.5 |  |  |  | 97.5 | 135.0 | 61.8 | 106.2 | 92.4 | top |  |
| 5 | Amulet of the Darkmoon (19491) | 122.6 |  |  |  | 122.6 | 114.0 | 115.3 | 134.9 | 126.7 | top, guide |  |
| 6 | Horn of Ve'han (275736) | 81.5 |  |  |  | 81.5 | 133.9 | 36.9 | 79.1 | 67.6 | top, guide |  |
| 7 | Beads of Ogre Might (22150) | 87.3 |  |  |  | 87.3 | 127.6 | 56.3 | 87.2 | 79.2 | top, guide |  |
| 8 | Oath of Elune (278538) | 106.6 |  |  |  | 106.6 | 99.2 | 93.3 | 113.1 | 103.6 | top |  |
| 9 | Eskhandar's Collar (18205) | 88.5 |  |  | 12.0 | 100.5 | 95.5 | 88.1 | 112.4 | 104.7 | top |  |
| 10 | Star of Mystaria (12103) | 56.8 |  |  |  | 56.8 | 111.5 | 16.4 | 56.8 | 46.2 | top |  |
| 11 | Riptide Pendant (278933) | 108.3 |  |  |  | 108.3 | 104.0 | 102.8 | 109.8 | 111.0 | top |  |
| 12 | Pendant of Celerity (22340) | 64.0 |  |  |  | 64.0 | 103.8 | 31.8 | 72.4 | 59.6 | top |  |
| 13 | Everstaring Abomination Eye (284097) | 61.3 |  |  |  | 61.3 | 102.4 | 28.2 | 59.9 | 52.0 | top |  |
| 14 | Seed of Unreason (278271) | 97.8 |  |  |  | 97.8 | 94.3 | 95.3 | 101.3 | 102.2 | top |  |
| 15 | Sentimental Locket (276740) | 56.0 |  |  |  | 56.0 | 97.9 | 26.8 | 57.2 | 48.9 | top |  |
| 16 | Artifact Seeker's Pendant (277202) | 91.9 |  |  |  | 91.9 | 86.3 | 86.3 | 95.3 | 92.2 | top |  |
| 17 | Nacreous Shell Necklace (22403) | 49.9 |  |  |  | 49.9 | 91.8 | 18.5 | 49.6 | 41.5 | top |  |
| 18 | Mark of Fordring (15411) | 81.3 |  |  |  | 81.3 | 78.4 | 78.6 | 84.7 | 85.6 | top |  |
| 19 | Evil Eye Pendant (18381) | 74.9 |  |  |  | 74.9 | 67.5 | 66.1 | 83.4 | 75.1 | top, guide |  |
| 20 | Sentinel's Medallion (19538) | 73.3 |  |  |  | 73.3 | 67.4 | 66.6 | 82.5 | 76.0 | top |  |
| 21 | Talisman of Evasion (13177) | 65.6 |  |  |  | 65.6 | 58.9 | 54.2 | 80.9 | 66.9 | top, guide |  |
| 22 | Prismatic Pendant of the Tiger (12048, suffix 698) | 72.8 |  |  |  | 72.8 | 68.2 | 70.6 | 80.4 | 75.9 | top |  |
| 22 | Prismatic Pendant of the Tiger (12048, suffix 697) | 72.5 |  |  |  | 72.5 | 67.7 | 70.1 | 80.8 | 75.9 | top |  |
| 23 | Vermilion Necklace of the Tiger (12027, suffix 696) | 69.2 |  |  |  | 69.2 | 64.7 | 67.0 | 76.8 | 72.3 | top |  |
| 24 | Granite Necklace of the Tiger (12036, suffix 696) | 69.2 |  |  |  | 69.2 | 64.7 | 67.0 | 76.8 | 72.3 | top |  |
| 25 | Verek's Collar (11755) | 66.4 |  |  |  | 66.4 | 61.5 | 57.4 | 75.6 | 66.2 | top |  |
| 26 | Will of the Martyr (17044) | 73.5 |  |  |  | 73.5 | 70.2 | 71.4 | 71.9 | 72.3 | top |  |
| 27 | Jungle Necklace of the Tiger (12046, suffix 695) | 65.9 |  |  |  | 65.9 | 61.7 | 63.9 | 72.7 | 68.7 | top |  |
| 28 | Shockseed Amulet (278546) | 69.4 |  |  |  | 69.4 | 66.9 | 61.8 | 70.0 | 72.7 | top |  |
| 29 | Imperial Jewel (11933) | 72.2 |  |  |  | 72.2 | 69.0 | 70.6 | 70.9 | 71.3 | top |  |
| 36 | Mark of Captivity (287024) | 68.8 |  |  |  | 68.8 | 64.4 | 62.6 | 65.0 | 64.3 | top |  |
| 37 | Abyssal War Beads (20695) | 68.6 |  |  |  | 68.6 | 65.3 | 64.9 | 65.9 | 66.5 | top |  |
| 45 | Medallion of Grand Marshal Morris (13091) | 52.3 |  |  |  | 52.3 | 47.4 | 43.5 | 47.4 | 45.4 | guide |  |
| 70 | Lei of Lilies (1315) | 23.3 |  |  |  | 23.3 | 22.0 | 20.6 | 21.4 | 21.8 | unvalued: unmodelled use |  |

## shoulder (35 of 1108 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 235.5 |  |  | 22.1 | 257.6 | 243.9 | 240.0 | 242.6 | 235.3 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Highlander's Leather Shoulders (20059) | 232.6 |  |  | 14.5 | 247.1 | 234.4 | 232.2 | 240.0 | 231.3 | top |  |
| 3 | Spaulders of Lost Paths (278421) | 215.9 |  |  |  | 215.9 | 246.5 | 168.2 | 224.1 | 196.9 | top, current | yes |
| 4 | Twin Fang Mantle (278660) | 232.4 |  |  |  | 232.4 | 242.2 | 205.9 | 225.7 | 213.6 | top |  |
| 5 | Theramore Pauldrons (271955) | 225.8 |  |  |  | 225.8 | 212.2 | 208.4 | 232.1 | 218.9 | top |  |
| 6 | Truestrike Shoulders (12927) | 170.8 |  |  |  | 170.8 | 229.9 | 120.9 | 158.1 | 144.0 | top, guide |  |
| 7 | Grovekeeper Mantle (280993) | 205.2 |  |  | 17.5 | 222.7 | 212.3 | 211.8 | 211.5 | 205.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Highlander's Lizardhide Shoulders (20060) | 213.2 |  |  | 5.0 | 218.2 | 207.3 | 204.9 | 206.8 | 200.7 | top |  |
| 9 | Grovekeeper Spaulders (273898) | 215.5 |  |  |  | 215.5 | 203.1 | 199.7 | 201.5 | 195.0 | top, guide |  |
| 10 | Feralheart Pauldrons (226798) | 200.1 |  |  | 13.9 | 214.0 | 203.0 | 199.6 | 200.4 | 194.7 | top, guide |  |
| 11 | Feralheart Epaulets (226790) | 178.9 |  |  | 13.9 | 192.8 | 183.8 | 182.5 | 186.7 | 180.8 | top |  |
| 12 | Golden Mantle of the Dawn (19058) | 191.4 |  |  |  | 191.4 | 181.3 | 180.3 | 183.4 | 177.2 | top |  |
| 13 | Death's Clutch (14503) | 173.6 |  |  |  | 173.6 | 191.2 | 147.7 | 167.2 | 156.1 | top |  |
| 14 | Grovekeeper Mantle (273890) | 188.8 |  |  |  | 188.8 | 179.3 | 179.0 | 178.2 | 173.0 | top |  |
| 15 | Mantle of the Greatstag (278212) | 187.8 |  |  |  | 187.8 | 175.9 | 169.8 | 174.5 | 166.4 | top |  |
| 16 | Wyrmhide Spaulders (12082) | 119.7 |  |  |  | 119.7 | 181.2 | 72.8 | 110.3 | 96.1 | top |  |
| 17 | Shadowcraft Spaulders (16708) | 160.4 |  |  | 18.4 | 178.8 | 177.2 | 161.4 | 181.1 | 167.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Feralheart Spaulders (226778) | 126.3 |  |  | 13.9 | 140.1 | 179.1 | 104.3 | 125.9 | 115.8 | top |  |
| 19 | Flamescarred Shoulders (18374) | 177.7 |  |  |  | 177.7 | 168.0 | 165.8 | 172.4 | 165.3 | top |  |
| 20 | Dark Warder's Pauldrons (22241) | 170.2 |  |  |  | 170.2 | 160.4 | 161.2 | 169.7 | 160.5 | top |  |
| 21 | Wyrmtongue Shoulders (13358) | 162.3 |  |  |  | 162.3 | 151.6 | 150.2 | 164.5 | 152.4 | top |  |
| 22 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 153.6 |  |  |  | 153.6 | 145.3 | 147.6 | 152.5 | 144.4 | top |  |
| 23 | Supreme Shoulders of the Tiger (15441, suffix 708) | 153.6 |  |  |  | 153.6 | 145.3 | 147.6 | 152.5 | 144.4 | top |  |
| 24 | Spaulders of the Unseen (13116) | 150.7 |  |  |  | 150.7 | 140.8 | 139.7 | 153.1 | 141.3 | top |  |
| 25 | Stormshroud Shoulders (15058) | 143.3 |  |  | 7.6 | 151.0 | 144.1 | 136.0 | 151.1 | 141.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 26 | Defias Enforcer's Shoulderpads (276741) | 150.6 |  |  |  | 150.6 | 144.5 | 143.1 | 138.8 | 137.9 | unvalued: set not in the sim |  |
| 33 | Grovekeeper Shoulderpads (280999) | 112.7 |  |  | 30.3 | 142.9 | 138.7 | 133.5 | 125.3 | 125.8 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 35 | Atal'ai Spaulders of the Bear (10783, suffix 1215) | 140.1 |  |  |  | 140.1 | 134.4 | 132.6 | 124.8 | 124.3 | guide |  |
| 54 | Grovekeeper Pauldrons (280976) | 110.2 |  |  | 0.5 | 110.8 | 106.0 | 102.8 | 93.3 | 91.5 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 57 | Feralheart Mantle (226785) | 94.7 |  |  | 13.9 | 108.6 | 104.6 | 102.0 | 93.2 | 91.4 | set partner |  |
| 59 | Wildheart Spaulders (16718) | 83.7 |  |  | 19.9 | 103.6 | 100.1 | 98.0 | 89.6 | 87.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Dreadmist Mantle (16701) | 66.6 |  |  | 3.2 | 69.8 | 66.8 | 64.5 | 61.0 | 60.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Magister's Mantle (16689) | 47.4 |  |  | 3.2 | 50.6 | 48.6 | 47.4 | 43.4 | 42.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Devout Mantle (16695) | 41.5 |  |  | 3.2 | 44.7 | 43.0 | 42.1 | 37.9 | 36.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Twilight Cultist Mantle (20406) | 27.4 |  |  |  | 27.4 | 26.4 | 26.0 | 21.8 | 20.9 | unvalued: set not in the sim |  |

## back (30 of 1471 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Unerring (278412) | 160.0 |  |  |  | 160.0 | 196.1 | 124.6 | 159.3 | 147.5 | top, current | yes |
| 2 | Eskhandar's Pelt (18204) | 127.7 |  |  | 12.0 | 139.7 | 178.5 | 101.5 | 136.1 | 128.4 | top |  |
| 3 | Cloak of the Verdant Conclave (278446) | 167.9 |  |  |  | 167.9 | 160.2 | 153.3 | 160.0 | 157.9 | top |  |
| 4 | Howler's Furs (272414) | 118.1 |  |  |  | 118.1 | 157.2 | 85.7 | 113.3 | 104.7 | top, guide |  |
| 5 | Omenfur Pelt (278962) | 136.5 |  |  |  | 136.5 | 149.4 | 111.3 | 142.3 | 129.8 | top |  |
| 6 | Stalwart Cloak (272415) | 94.8 |  |  |  | 94.8 | 134.8 | 58.5 | 86.6 | 78.8 | top, guide |  |
| 7 | Shifting Cloak (18511) | 115.6 |  |  |  | 115.6 | 106.5 | 102.4 | 133.4 | 116.2 | top |  |
| 8 | Astral Veil (278539) | 86.0 |  |  |  | 86.0 | 130.9 | 49.6 | 80.4 | 70.7 | top |  |
| 9 | Shroud of Bygone Thrones (278514) | 128.5 |  |  |  | 128.5 | 121.1 | 121.6 | 129.8 | 124.4 | top |  |
| 10 | Drape of the Black Thorn (278215) | 127.3 |  |  |  | 127.3 | 121.9 | 118.1 | 122.3 | 123.0 | top |  |
| 11 | Phantom Commander Cloak (278259) | 113.4 |  |  |  | 113.4 | 105.1 | 106.5 | 124.8 | 114.1 | top |  |
| 12 | Cloak of the Honor Guard (20073) | 122.8 |  |  |  | 122.8 | 116.7 | 117.9 | 119.8 | 117.3 | top |  |
| 13 | Decayer's Drape (278270) | 74.2 |  |  |  | 74.2 | 116.1 | 39.3 | 68.5 | 63.2 | top |  |
| 14 | Stoneskin Gargoyle Cape (13397) | 111.3 |  |  |  | 111.3 | 105.1 | 103.5 | 109.1 | 105.8 | top, guide |  |
| 15 | Cape of the Black Baron (13340) | 104.4 |  |  |  | 104.4 | 97.7 | 99.7 | 111.3 | 103.9 | top |  |
| 16 | Regent's Veil (278550) | 110.2 |  |  |  | 110.2 | 104.1 | 101.0 | 100.3 | 99.3 | top |  |
| 17 | Cloak of Flames (3475) | 63.4 |  |  |  | 63.4 | 104.8 | 30.4 | 59.8 | 50.7 | top |  |
| 18 | Predator's Shroud (287044) | 101.5 |  |  |  | 101.5 | 95.4 | 94.4 | 101.4 | 97.1 | top |  |
| 19 | Shroud of Domination (22337) | 101.3 |  |  |  | 101.3 | 97.1 | 98.7 | 95.7 | 95.4 | top |  |
| 20 | Shadow Prowler's Cloak (22269) | 95.6 |  |  |  | 95.6 | 88.7 | 87.7 | 101.3 | 93.6 | top |  |
| 21 | Pale Moon Cloak (18734) | 90.7 |  |  |  | 90.7 | 99.9 | 77.8 | 84.6 | 81.9 | top |  |
| 22 | Chromatic Cloak (18509) | 99.4 |  |  |  | 99.4 | 95.2 | 88.5 | 96.4 | 96.8 | top |  |
| 23 | Fel Cape (279269) | 99.2 |  |  |  | 99.2 | 95.1 | 90.3 | 94.5 | 95.1 | top |  |
| 24 | Arcanoweave Cloak (272411) | 56.9 |  |  |  | 56.9 | 98.9 | 26.3 | 53.5 | 44.4 | top |  |
| 25 | Phantasmal Cloak (18689) | 98.0 |  |  |  | 98.0 | 93.9 | 92.9 | 90.0 | 90.4 | top |  |
| 26 | Horseman's Unyielding Shroud (284100) | 96.4 |  |  |  | 96.4 | 92.1 | 92.2 | 89.9 | 89.7 | top, unvalued: set not in the sim |  |
| 27 | Blackveil Cape (11626) | 86.0 |  |  |  | 86.0 | 80.2 | 81.6 | 92.7 | 85.9 | top |  |
| 29 | Adventurer's Cape of the Tiger (10258, suffix 696) | 87.7 |  |  |  | 87.7 | 82.5 | 84.5 | 91.4 | 86.4 | top |  |
| 57 | Redoubt Cloak (18495) | 81.6 |  |  |  | 81.6 | 76.1 | 71.6 | 71.9 | 70.1 | guide |  |
| 83 | Cloak of Warding (18413) | 58.5 |  |  |  | 58.5 | 55.2 | 50.4 | 47.9 | 47.6 | guide |  |

## chest (32 of 1835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Bloodthirst (12757) | 325.2 |  |  |  | 325.2 | 350.8 | 278.5 | 325.6 | 302.1 | top, current | yes |
| 2 | Scarletfang Vest (278935) | 265.2 |  |  |  | 265.2 | 338.1 | 190.8 | 272.1 | 240.4 | top |  |
| 3 | Vest of the Lightless Sky (278509) | 327.8 |  |  |  | 327.8 | 311.4 | 309.5 | 321.1 | 311.6 | top |  |
| 4 | Dawn Armor (252483) | 280.1 |  |  |  | 280.1 | 307.1 | 232.8 | 293.2 | 266.2 | top |  |
| 5 | Feralheart Armor (226804) | 292.2 |  |  | 13.9 | 306.1 | 290.5 | 285.1 | 286.8 | 279.6 | top, guide |  |
| 6 | Grovekeeper Armor (280988) | 283.2 |  |  | 22.1 | 305.3 | 289.3 | 285.3 | 286.5 | 277.6 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 7 | Timbermaw Tunic (252484) | 305.0 |  |  |  | 305.0 | 290.4 | 293.7 | 303.8 | 293.8 | top, guide |  |
| 8 | Dreambound Husk (278429) | 302.9 |  |  |  | 302.9 | 287.5 | 285.0 | 275.7 | 271.2 | top |  |
| 9 | Tunic of the Restless (278449) | 275.3 |  |  |  | 275.3 | 302.6 | 226.9 | 275.1 | 250.9 | top |  |
| 10 | Grovekeeper Leathers (280994) | 278.2 |  |  | 17.5 | 295.7 | 280.4 | 280.5 | 287.6 | 276.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Feralheart Tunic (226795) | 273.2 |  |  | 13.9 | 287.1 | 273.6 | 271.3 | 280.5 | 272.3 | top |  |
| 12 | Shadowcraft Tunic (16721) | 224.6 |  |  | 18.4 | 243.0 | 264.5 | 204.5 | 243.4 | 222.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Grovekeeper Vest (281000) | 182.4 |  |  | 30.3 | 212.6 | 257.8 | 166.9 | 190.8 | 178.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 14 | Songbird Blouse (13378) | 238.4 |  |  |  | 238.4 | 224.9 | 221.4 | 223.4 | 215.5 | top, guide |  |
| 15 | Cadaverous Armor (14637) | 213.7 |  |  | 18.8 | 232.4 | 223.3 | 224.0 | 220.1 | 213.4 | top |  |
| 16 | Tombstone Breastplate (13944) | 229.6 |  |  |  | 229.6 | 221.0 | 216.0 | 216.9 | 216.4 | top |  |
| 17 | Defias Enforcer's Chest (287020) | 223.1 |  |  |  | 223.1 | 210.2 | 211.0 | 222.3 | 210.4 | top, unvalued: set not in the sim |  |
| 18 | Nightbrace Tunic (12603) | 220.9 |  |  |  | 220.9 | 210.6 | 210.1 | 207.4 | 202.5 | top |  |
| 19 | Mixologist's Tunic (12793) | 215.1 |  |  |  | 215.1 | 204.3 | 204.3 | 204.0 | 197.7 | top |  |
| 20 | Adventurer's Tunic of the Tiger (10264, suffix 723) | 209.5 |  |  |  | 209.5 | 198.1 | 201.2 | 207.8 | 196.8 | top |  |
| 21 | Supreme Breastplate of the Tiger (15442, suffix 723) | 209.5 |  |  |  | 209.5 | 198.1 | 201.2 | 207.8 | 196.8 | top |  |
| 22 | Mighty Tunic of the Tiger (10151, suffix 723) | 208.6 |  |  |  | 208.6 | 197.2 | 200.3 | 207.1 | 196.1 | top |  |
| 24 | Robes of Dark Summons (280057) | 133.3 |  |  |  | 133.3 | 207.2 | 74.3 | 124.3 | 108.5 | top |  |
| 34 | Stormshroud Armor (15056) | 170.5 |  |  | 7.6 | 178.2 | 171.1 | 162.4 | 180.1 | 170.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 47 | Feralheart Embrace (226783) | 144.9 |  |  | 13.9 | 158.8 | 153.0 | 146.9 | 134.2 | 133.0 | set partner |  |
| 51 | Feralheart Vest (226776) | 135.5 |  |  | 13.9 | 149.4 | 144.7 | 138.7 | 128.0 | 128.5 | set partner |  |
| 53 | Grovekeeper Chestguard (280974) | 146.4 |  |  | 0.5 | 146.9 | 140.5 | 136.3 | 123.8 | 121.3 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 58 | Wildheart Vest (16706) | 115.4 |  |  | 19.9 | 135.3 | 130.5 | 127.4 | 115.9 | 113.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Dreadmist Robe (16700) | 90.4 |  |  | 3.2 | 93.6 | 89.7 | 85.0 | 81.1 | 81.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Devout Robe (16690) | 75.3 |  |  | 3.2 | 78.5 | 75.2 | 72.8 | 67.6 | 66.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Magister's Robes (16688) | 67.4 |  |  | 3.2 | 70.6 | 67.8 | 66.1 | 60.4 | 59.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Twilight Cultist Robe (20407) | 36.4 |  |  |  | 36.4 | 35.1 | 34.5 | 28.9 | 27.7 | unvalued: set not in the sim |  |

## wrist (30 of 953 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Bindings (278300) | 181.0 |  |  |  | 181.0 | 172.8 | 165.7 | 169.1 | 166.8 | top, current | yes |
| 2 | Forest Stalker's Bracers (19587) | 162.2 |  |  |  | 162.2 | 152.2 | 153.3 | 166.5 | 156.9 | top |  |
| 3 | Blackmist Armguards (12966) | 115.8 |  |  |  | 115.8 | 154.9 | 81.0 | 107.0 | 97.9 | top, guide |  |
| 4 | Bands of the Abyss (278435) | 151.0 |  |  |  | 151.0 | 141.9 | 141.4 | 152.1 | 144.1 | top |  |
| 5 | Feralheart Wristguards (226796) | 131.1 |  |  | 13.9 | 145.0 | 137.7 | 135.6 | 137.1 | 133.5 | top, guide |  |
| 6 | Forest Stalker's Bracers (19589) | 140.8 |  |  |  | 140.8 | 132.1 | 132.9 | 144.8 | 136.3 | top |  |
| 7 | Feralheart Bands (226788) | 121.5 |  |  | 13.9 | 135.4 | 128.9 | 129.3 | 132.2 | 127.6 | top |  |
| 8 | Dreamsap Wristguards (278542) | 91.2 |  |  |  | 91.2 | 131.6 | 57.7 | 82.6 | 73.2 | top |  |
| 9 | Bracers of the Eclipse (18375) | 130.3 |  |  |  | 130.3 | 123.2 | 123.8 | 128.8 | 123.5 | top |  |
| 10 | Black Court Bindings (279047) | 86.2 |  |  |  | 86.2 | 126.8 | 52.8 | 80.3 | 71.6 | top |  |
| 11 | Wristguards of Renown (22204) | 124.1 |  |  |  | 124.1 | 117.2 | 117.3 | 122.6 | 117.3 | top |  |
| 12 | Yeti Hide Bracers (19113) | 121.1 |  |  |  | 121.1 | 114.5 | 113.5 | 117.0 | 112.7 | top |  |
| 13 | Shadowcraft Bracers (16710) | 99.8 |  |  | 18.4 | 118.2 | 111.4 | 110.5 | 121.0 | 113.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Deepfury Bracers (13120) | 106.3 |  |  |  | 106.3 | 99.3 | 99.6 | 109.9 | 102.2 | top |  |
| 15 | Cinderhide Armsplints of the Tiger (11764, suffix 693) | 108.6 |  |  |  | 108.6 | 102.5 | 101.7 | 108.8 | 103.7 | top |  |
| 16 | Warpwood Bracers (270124) | 102.8 |  |  |  | 102.8 | 97.1 | 98.8 | 103.4 | 97.9 | top |  |
| 17 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 101.4 |  |  |  | 101.4 | 95.7 | 97.5 | 102.3 | 96.8 | top |  |
| 18 | Wild Wristguards (275739) | 102.2 |  |  |  | 102.2 | 98.0 | 99.0 | 93.9 | 93.0 | top |  |
| 19 | Mighty Armsplints of the Tiger (10147, suffix 696) | 100.9 |  |  |  | 100.9 | 95.2 | 97.0 | 101.9 | 96.4 | top |  |
| 20 | Supreme Bracers of the Tiger (15436, suffix 696) | 100.9 |  |  |  | 100.9 | 95.2 | 97.0 | 101.9 | 96.4 | top |  |
| 21 | Blue Suede Bracers (252559) | 99.0 |  |  |  | 99.0 | 94.4 | 95.4 | 93.7 | 91.6 | top |  |
| 22 | Malefic Bracers (18700) | 98.8 |  |  |  | 98.8 | 92.8 | 89.6 | 92.4 | 88.7 | top, guide |  |
| 23 | Tattered Explorer's Cuffs (287039) | 95.6 |  |  |  | 95.6 | 91.5 | 90.6 | 86.1 | 85.4 | top |  |
| 25 | Nightshade Armguards of the Tiger (10223, suffix 693) | 93.5 |  |  |  | 93.5 | 88.3 | 89.9 | 93.9 | 88.8 | top |  |
| 41 | Wildheart Bracers (16714) | 53.0 |  |  | 19.9 | 72.9 | 70.9 | 71.4 | 66.2 | 65.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Feralheart Wraps (226775) | 58.5 |  |  | 13.9 | 72.4 | 69.9 | 68.3 | 63.3 | 62.2 | set partner |  |
| 43 | Feralheart Bindings (226782) | 57.9 |  |  | 13.9 | 71.8 | 69.4 | 67.7 | 62.7 | 61.6 | set partner |  |
| 69 | Dreadmist Bracers (16703) | 41.8 |  |  | 3.2 | 44.9 | 43.0 | 41.4 | 39.7 | 39.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Devout Bracers (16697) | 34.2 |  |  | 3.2 | 37.4 | 35.9 | 34.7 | 32.8 | 32.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Magister's Bindings (16683) | 31.5 |  |  | 3.2 | 34.7 | 33.5 | 31.6 | 30.1 | 30.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (30 of 1167 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 239.5 |  |  | 22.1 | 261.6 | 250.6 | 243.4 | 245.3 | 242.0 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Gloves of Bitter Service (278464) | 218.8 |  |  |  | 218.8 | 251.6 | 177.0 | 202.4 | 190.7 | top |  |
| 3 | Gloves of Stolen Divinity (280209) | 231.3 |  |  |  | 231.3 | 218.6 | 216.9 | 236.1 | 226.0 | top |  |
| 4 | Theramore Gloves (271948) | 222.7 |  |  |  | 222.7 | 208.7 | 208.8 | 228.0 | 214.4 | top |  |
| 5 | Grovekeeper Gauntlets (273897) | 219.0 |  |  |  | 219.0 | 209.1 | 202.6 | 204.0 | 201.0 | top, guide |  |
| 6 | Grovekeeper Mitts (280997) | 196.4 |  |  | 17.5 | 213.9 | 202.7 | 202.7 | 210.9 | 202.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 7 | Godhunter Grips (278390) | 208.6 |  |  |  | 208.6 | 197.3 | 197.6 | 203.9 | 196.3 | top |  |
| 8 | Feralheart Grips (226802) | 191.8 |  |  | 13.9 | 205.7 | 193.5 | 187.5 | 206.7 | 191.9 | top, guide |  |
| 9 | Theramore Gloves (271949) | 191.7 |  |  |  | 191.7 | 179.7 | 180.0 | 196.0 | 184.4 | top |  |
| 10 | Timbermaw Brawlers (19049) | 193.9 |  |  |  | 193.9 | 183.5 | 185.9 | 192.5 | 184.9 | top |  |
| 11 | Devilsaur Gauntlets (15063) | 154.5 |  |  | 30.8 | 185.3 | 179.4 | 177.6 | 177.0 | 176.6 | top |  |
| 12 | Grovekeeper Mitts (273889) | 180.0 |  |  |  | 180.0 | 169.8 | 169.8 | 176.5 | 168.9 | top |  |
| 13 | Feralheart Fists (226793) | 158.0 |  |  | 13.9 | 171.9 | 163.3 | 163.8 | 168.6 | 161.9 | top |  |
| 14 | Shadowcraft Gloves (16712) | 151.9 |  |  | 18.4 | 170.3 | 161.6 | 161.6 | 168.7 | 161.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Panic Hands (260211) | 167.8 |  |  |  | 167.8 | 158.5 | 158.9 | 165.5 | 158.6 | top |  |
| 16 | Stormshroud Gloves (21278) | 120.3 |  |  | 7.6 | 127.9 | 167.7 | 92.4 | 121.5 | 112.3 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 17 | Cadaverous Gloves (14640) | 148.6 |  |  | 18.8 | 167.4 | 161.4 | 162.5 | 154.9 | 153.9 | top |  |
| 18 | Vaelorian's Clutches (278264) | 165.0 |  |  |  | 165.0 | 154.7 | 149.9 | 162.8 | 153.8 | top |  |
| 19 | Slaghide Gauntlets of the Tiger (13258, suffix 710) | 162.7 |  |  |  | 162.7 | 154.1 | 154.9 | 160.3 | 153.3 | top, guide |  |
| 19 | Slaghide Gauntlets of the Tiger (13258, suffix 709) | 162.5 |  |  |  | 162.5 | 153.7 | 154.3 | 160.7 | 153.3 | top |  |
| 20 | Quickdraw Gloves (18377) | 161.1 |  |  |  | 161.1 | 150.7 | 146.4 | 158.0 | 146.9 | top |  |
| 21 | Gargoyle Slashers (13957) | 152.8 |  |  |  | 152.8 | 146.8 | 144.0 | 143.4 | 143.1 | top |  |
| 29 | Grovekeeper Handguards (280965) | 135.7 |  |  | 0.5 | 136.3 | 130.7 | 125.6 | 124.4 | 123.8 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 34 | Grovekeeper Grips (281003) | 102.1 |  |  | 30.3 | 132.4 | 128.0 | 125.1 | 117.3 | 115.8 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 37 | Dreadmist Wraps (16705) | 86.2 |  |  | 3.2 | 89.4 | 129.6 | 55.0 | 83.0 | 74.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Feralheart Hands (226777) | 82.1 |  |  | 13.9 | 96.0 | 92.6 | 90.4 | 83.4 | 82.0 | set partner |  |
| 70 | Feralheart Gauntlets (226784) | 76.8 |  |  | 13.9 | 90.7 | 87.5 | 85.4 | 78.4 | 77.0 | set partner |  |
| 83 | Wildheart Gloves (16717) | 50.8 |  |  | 19.9 | 70.6 | 68.8 | 68.1 | 60.5 | 58.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Magister's Gloves (16684) | 45.6 |  |  | 3.2 | 48.8 | 46.8 | 45.4 | 42.3 | 41.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Devout Gloves (16692) | 44.9 |  |  | 3.2 | 48.1 | 46.1 | 44.6 | 41.6 | 41.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (33 of 965 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 238.2 |  |  |  | 238.2 | 222.3 | 216.1 | 228.0 | 217.5 | top, current | yes |
| 2 | Winterhide Cinch (278616) | 222.8 |  |  |  | 222.8 | 212.3 | 208.9 | 221.1 | 213.7 | top |  |
| 3 | Shifter's Belt (272396) | 205.2 |  |  |  | 205.2 | 192.5 | 193.8 | 210.9 | 198.9 | top, guide |  |
| 4 | Feralheart Girdle (226789) | 165.4 |  |  | 13.9 | 179.3 | 201.5 | 150.8 | 175.6 | 164.1 | top, guide |  |
| 5 | Wildkeeper's Cord (278204) | 141.6 |  |  |  | 141.6 | 201.5 | 89.5 | 129.0 | 115.3 | top |  |
| 6 | Feralheart Waistguard (226797) | 185.1 |  |  | 13.9 | 199.0 | 187.8 | 184.8 | 190.0 | 183.4 | top, guide |  |
| 7 | Might of the Timbermaw (19044) | 187.2 |  |  |  | 187.2 | 177.2 | 179.6 | 187.2 | 179.9 | top |  |
| 8 | Moonsplitter Cord (278308) | 170.9 |  |  |  | 170.9 | 161.3 | 156.9 | 180.7 | 171.9 | top |  |
| 9 | Highlander's Leather Girdle (20045) | 164.9 |  |  | 14.5 | 179.4 | 173.2 | 171.2 | 170.3 | 170.5 | top |  |
| 10 | Cadaverous Belt (14636) | 149.6 |  |  | 18.8 | 168.3 | 161.5 | 160.8 | 162.7 | 157.2 | top |  |
| 11 | Girdle of Beastial Fury (11686) | 165.9 |  |  |  | 165.9 | 157.6 | 157.8 | 153.6 | 151.4 | top |  |
| 12 | Shadowcraft Belt (16713) | 146.2 |  |  | 18.4 | 164.6 | 156.1 | 156.2 | 164.1 | 156.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Serpentine Sash (13118) | 155.3 |  |  |  | 155.3 | 146.3 | 145.8 | 154.2 | 147.0 | top |  |
| 14 | Stormpike Leather Girdle (19093) | 153.0 |  |  |  | 153.0 | 144.8 | 144.3 | 148.5 | 143.1 | top |  |
| 15 | Cloudrunner Girdle (13252) | 152.2 |  |  |  | 152.2 | 144.0 | 144.1 | 150.3 | 143.7 | top, guide |  |
| 16 | Belt of the Trickster (22325) | 140.1 |  |  |  | 140.1 | 130.4 | 129.4 | 145.1 | 134.0 | top |  |
| 17 | Frostbite Girdle (14502) | 142.2 |  |  |  | 142.2 | 133.5 | 131.8 | 140.9 | 133.2 | top |  |
| 18 | Mugger's Belt (18505) | 119.6 |  | 20.5 |  | 140.1 | 135.3 | 130.3 | 130.9 | 130.7 | top |  |
| 19 | Dinosaur Hide Belt (287040) | 139.7 |  |  |  | 139.7 | 131.6 | 127.0 | 133.0 | 127.6 | top, guide |  |
| 20 | Vosh'gajin's Strand (13962) | 136.0 |  |  |  | 136.0 | 128.2 | 119.4 | 138.2 | 127.4 | top |  |
| 21 | Webwoven Sash (278659) | 97.8 |  |  |  | 97.8 | 137.6 | 62.6 | 90.3 | 81.7 | top |  |
| 22 | Adventurer's Belt of the Tiger (10259, suffix 706) | 135.4 |  |  |  | 135.4 | 127.7 | 130.0 | 137.3 | 129.6 | top |  |
| 22 | Adventurer's Belt of the Tiger (10259, suffix 707) | 135.7 |  |  |  | 135.7 | 128.1 | 130.6 | 136.8 | 129.7 | top |  |
| 23 | Supreme Sash of the Tiger (15434, suffix 707) | 135.2 |  |  |  | 135.2 | 127.7 | 130.2 | 136.5 | 129.3 | top |  |
| 23 | Supreme Sash of the Tiger (15434, suffix 706) | 134.9 |  |  |  | 134.9 | 127.2 | 129.6 | 136.9 | 129.3 | top |  |
| 29 | Feralheart Sash (226772) | 113.1 |  |  | 13.9 | 127.0 | 122.7 | 118.5 | 118.4 | 117.9 | set partner |  |
| 41 | Hivethrasher's Girdle (275614) | 116.7 |  |  |  | 116.7 | 110.1 | 106.7 | 108.7 | 104.8 | guide |  |
| 43 | Highlander's Lizardhide Girdle (20046) | 109.0 |  |  | 5.0 | 114.0 | 109.9 | 105.1 | 104.7 | 104.7 | set partner |  |
| 55 | Feralheart Cord (226780) | 78.6 |  |  | 13.9 | 92.4 | 89.0 | 86.7 | 80.3 | 79.1 | set partner |  |
| 62 | Wildheart Belt (16716) | 66.8 |  |  | 19.9 | 86.7 | 83.8 | 81.9 | 76.0 | 74.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Belt (16702) | 48.2 |  |  | 3.2 | 51.4 | 49.3 | 47.3 | 45.0 | 45.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Magister's Belt (16685) | 38.7 |  |  | 3.2 | 41.9 | 40.4 | 38.9 | 36.4 | 36.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Devout Belt (16696) | 33.0 |  |  | 3.2 | 36.2 | 34.7 | 34.0 | 31.1 | 30.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (32 of 1316 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greatbear Legguards (278958) | 343.9 |  |  |  | 343.9 | 325.8 | 317.6 | 331.2 | 320.6 | top, current | yes |
| 2 | Grovekeeper Leggings (280989) | 292.2 |  |  | 22.1 | 314.3 | 297.1 | 294.5 | 302.1 | 291.3 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Nightsaber Leggings (279488) | 268.1 |  |  |  | 268.1 | 296.0 | 219.4 | 266.9 | 244.6 | top |  |
| 4 | Sentinel's Leather Pants (22749) | 283.2 |  |  |  | 283.2 | 266.7 | 259.5 | 283.4 | 270.4 | top |  |
| 5 | Feralheart Legguards (226799) | 268.3 |  |  | 13.9 | 282.1 | 266.7 | 261.8 | 264.4 | 257.0 | top, guide |  |
| 6 | Grovekeeper Kilt (280995) | 256.3 |  |  | 17.5 | 273.8 | 260.2 | 260.3 | 264.2 | 255.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 7 | Grovekeeper Leggings (273896) | 271.8 |  |  |  | 271.8 | 255.9 | 253.7 | 260.6 | 250.6 | top, guide |  |
| 8 | Leggings of the White Summit (278319) | 262.5 |  |  |  | 262.5 | 251.6 | 248.4 | 244.1 | 243.3 | top |  |
| 9 | Sentinel's Lizardhide Pants (22750) | 260.1 |  |  |  | 260.1 | 247.6 | 246.2 | 244.6 | 239.0 | top |  |
| 10 | Warbear Woolies (15065) | 256.0 |  |  |  | 256.0 | 242.4 | 245.6 | 253.7 | 243.9 | top, guide |  |
| 11 | Dusksong Dungarees (278294) | 253.1 |  |  |  | 253.1 | 238.3 | 233.2 | 254.8 | 241.9 | top |  |
| 12 | Plaguehound Leggings (18736) | 223.5 |  |  |  | 223.5 | 253.3 | 179.7 | 230.1 | 206.2 | top |  |
| 13 | Blademaster Leggings (12963) | 216.8 |  |  |  | 216.8 | 250.4 | 170.1 | 229.1 | 201.4 | top |  |
| 14 | Devilsaur Leggings (15062) | 212.8 |  |  | 30.8 | 243.7 | 235.4 | 234.4 | 230.6 | 229.6 | top |  |
| 15 | Leggings of Forgotten Duty (278248) | 242.9 |  |  |  | 242.9 | 229.2 | 216.4 | 215.1 | 210.3 | top |  |
| 16 | Grovekeeper Kilt (273888) | 238.2 |  |  |  | 238.2 | 225.5 | 225.5 | 229.1 | 221.0 | top |  |
| 17 | Cadaverous Leggings (14638) | 208.7 |  |  | 18.8 | 227.5 | 218.2 | 217.2 | 215.7 | 209.6 | top |  |
| 18 | Feralheart Trousers (226791) | 206.9 |  |  | 13.9 | 220.8 | 210.4 | 210.2 | 209.8 | 203.4 | top |  |
| 19 | Defias Enforcer's Legguards (276746) | 182.9 |  |  |  | 182.9 | 215.9 | 139.6 | 185.7 | 166.2 | top, unvalued: set not in the sim |  |
| 20 | Warstrife Leggings (11821) | 214.5 |  |  |  | 214.5 | 201.2 | 193.3 | 210.7 | 195.5 | top, guide |  |
| 21 | Shadowcraft Pants (16709) | 186.7 |  |  | 18.4 | 205.0 | 192.9 | 190.8 | 206.2 | 193.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Adventurer's Legguards of the Tiger (10262, suffix 723) | 198.6 |  |  |  | 198.6 | 187.7 | 190.9 | 199.2 | 188.5 | top |  |
| 23 | Mighty Leggings of the Tiger (10152, suffix 723) | 197.7 |  |  |  | 197.7 | 186.7 | 190.0 | 198.4 | 187.8 | top |  |
| 35 | Stormshroud Pants (15057) | 158.7 |  |  | 7.6 | 166.4 | 159.8 | 151.2 | 170.7 | 161.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 39 | Wildheart Kilt (16719) | 149.5 |  |  | 19.9 | 169.4 | 163.2 | 162.4 | 152.5 | 150.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Grovekeeper Trousers (281001) | 137.5 |  |  | 30.3 | 167.8 | 161.8 | 157.9 | 147.0 | 144.8 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 65 | Grovekeeper Legguards (280971) | 135.0 |  |  | 0.5 | 135.5 | 129.6 | 125.6 | 114.7 | 112.6 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 67 | Magister's Leggings (16687) | 94.1 |  |  | 3.2 | 97.2 | 132.8 | 65.5 | 88.6 | 80.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Feralheart Pants (226787) | 113.9 |  |  | 13.9 | 127.8 | 123.0 | 119.8 | 109.5 | 107.4 | set partner |  |
| 76 | Feralheart Kilt (226779) | 113.0 |  |  | 13.9 | 126.9 | 122.4 | 119.5 | 109.0 | 106.8 | set partner |  |
| 115 | Dreadmist Leggings (16699) | 74.6 |  |  | 3.2 | 77.7 | 74.4 | 71.8 | 67.6 | 66.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Devout Skirt (16694) | 66.5 |  |  | 3.2 | 69.7 | 66.8 | 64.6 | 60.2 | 59.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (34 of 1109 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ashleaf Treads (278409) | 236.1 |  |  |  | 236.1 | 272.7 | 189.2 | 217.0 | 205.1 | top |  |
| 2 | Grovekeeper Treads (280990) | 222.3 |  |  | 22.1 | 244.5 | 268.3 | 207.2 | 225.6 | 215.8 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 3 | Summitrider Footpads (278274) | 172.1 |  |  |  | 172.1 | 243.9 | 109.4 | 156.6 | 140.2 | top |  |
| 4 | Grovekeeper Sandals (280996) | 212.1 |  |  | 17.5 | 229.5 | 217.1 | 217.0 | 228.2 | 217.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 5 | Drudge Boots (21532) | 224.4 |  |  |  | 224.4 | 211.6 | 211.0 | 217.9 | 208.5 | top |  |
| 6 | Stillwater Striders (278930) | 219.6 |  |  |  | 219.6 | 206.6 | 202.2 | 224.1 | 212.5 | top |  |
| 7 | Grovekeeper Treads (273899) | 203.1 |  |  |  | 203.1 | 223.6 | 170.2 | 185.8 | 177.1 | top, guide |  |
| 8 | Feralheart Treads (226803) | 198.4 |  |  | 13.9 | 212.3 | 201.6 | 198.6 | 199.3 | 194.4 | top, guide |  |
| 9 | Foreststalker Treads (278480) | 209.1 |  |  |  | 209.1 | 197.4 | 192.2 | 208.4 | 199.7 | top |  |
| 10 | Grovekeeper Stompers (281002) | 136.8 |  |  | 30.3 | 167.0 | 205.3 | 129.8 | 151.8 | 141.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 11 | Boots of Hidden Tracks (278503) | 199.9 |  |  |  | 199.9 | 187.7 | 183.6 | 194.8 | 184.3 | top |  |
| 12 | Grovekeeper Sandals (273891) | 192.8 |  |  |  | 192.8 | 181.5 | 181.5 | 191.2 | 181.6 | top |  |
| 13 | Grovewalker Treads (278211) | 184.7 |  |  |  | 184.7 | 174.1 | 176.7 | 186.5 | 175.5 | top |  |
| 14 | Feralheart Walkers (226794) | 170.8 |  |  | 13.9 | 184.7 | 175.6 | 175.6 | 178.3 | 171.8 | top |  |
| 15 | Highlander's Leather Boots (20052) | 168.4 |  |  | 14.5 | 182.9 | 173.7 | 171.3 | 175.4 | 169.3 | top |  |
| 16 | Boots of Ferocity (22472) | 180.9 |  |  |  | 180.9 | 170.4 | 168.5 | 171.7 | 165.0 | top, guide |  |
| 17 | Dunestalker's Boots (20715) | 176.2 |  |  |  | 176.2 | 165.7 | 165.8 | 176.7 | 166.7 | top |  |
| 18 | Shadowcraft Boots (16711) | 154.5 |  |  | 18.4 | 172.9 | 176.1 | 153.1 | 175.8 | 162.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Dawn Treaders (19052) | 175.1 |  |  |  | 175.1 | 165.2 | 164.0 | 171.1 | 163.7 | top |  |
| 20 | Cadaverous Walkers (14641) | 147.5 |  |  | 18.8 | 166.3 | 159.9 | 157.4 | 150.2 | 149.4 | top, guide |  |
| 21 | Ash Covered Boots (18716) | 157.9 |  |  |  | 157.9 | 147.0 | 140.6 | 163.9 | 147.0 | top, guide |  |
| 22 | Swiftwalker Boots (12553) | 160.9 |  |  |  | 160.9 | 150.7 | 150.5 | 163.8 | 152.8 | top |  |
| 23 | Highlander's Lizardhide Boots (20053) | 155.4 |  |  | 5.0 | 160.4 | 152.5 | 149.9 | 150.1 | 145.7 | top |  |
| 25 | Mongoose Boots (18506) | 154.3 |  |  |  | 154.3 | 143.9 | 142.7 | 157.8 | 145.9 | top |  |
| 26 | Apprentice's Protective Treads (280078) | 155.7 |  |  |  | 155.7 | 147.6 | 143.4 | 153.7 | 148.3 | top |  |
| 40 | Defias Enforcer's Prowlers (287021) | 134.0 |  |  |  | 134.0 | 128.2 | 127.5 | 121.0 | 119.9 | unvalued: set not in the sim |  |
| 63 | Grovekeeper Boots (280967) | 105.4 |  |  | 0.5 | 105.9 | 101.2 | 98.2 | 89.7 | 88.0 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 64 | Feralheart Galoshes (226774) | 92.0 |  |  | 13.9 | 105.9 | 102.2 | 99.9 | 91.5 | 89.8 | set partner |  |
| 67 | Feralheart Sandals (226781) | 87.9 |  |  | 13.9 | 101.8 | 98.1 | 95.7 | 87.5 | 85.8 | set partner |  |
| 68 | Wildheart Boots (16715) | 79.1 |  |  | 19.9 | 98.9 | 95.6 | 93.4 | 85.9 | 84.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Sandals (16704) | 69.8 |  |  | 3.2 | 73.0 | 69.7 | 67.0 | 64.2 | 63.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Devout Sandals (16691) | 49.8 |  |  | 3.2 | 53.0 | 50.8 | 49.1 | 45.7 | 45.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Magister's Boots (16682) | 46.6 |  |  | 3.2 | 49.8 | 47.8 | 46.5 | 42.9 | 42.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Stormcloth Boots (10039) | 46.8 |  |  |  | 46.8 | 44.7 | 42.9 | 40.5 | 40.1 | unvalued: set not in the sim |  |

## finger (37 of 994 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 120.0 |  |  |  | 120.0 | 178.5 | 68.6 | 128.6 | 110.7 | top, current | yes |
| 2 | Warden's Signet of Ferocity (275981) | 120.4 |  |  |  | 120.4 | 159.2 | 87.7 | 119.1 | 111.4 | top |  |
| 3 | Don Julio's Band (19325) | 115.6 |  |  |  | 115.6 | 155.1 | 80.4 | 118.0 | 110.9 | top, current | yes |
| 4 | Watcher's Signet of Ferocity (275976) | 111.4 |  |  |  | 111.4 | 150.6 | 78.9 | 110.2 | 102.5 | top |  |
| 5 | Band of the Better Half (284716) | 145.9 |  |  |  | 145.9 | 141.1 | 138.0 | 146.8 | 146.8 | top, unvalued: set not in the sim |  |
| 6 | Tracker's Signet of Ferocity (275972) | 96.7 |  |  |  | 96.7 | 136.5 | 64.6 | 95.8 | 88.0 | top |  |
| 7 | Cutthroat's Signet (272408) | 96.1 |  |  |  | 96.1 | 133.6 | 60.7 | 105.9 | 91.6 | top, guide |  |
| 8 | Initiate's Signet of Ferocity (275968) | 87.7 |  |  |  | 87.7 | 127.9 | 55.8 | 87.0 | 79.1 | top |  |
| 9 | Band of the Bound Wyrm (278395) | 75.7 |  |  |  | 75.7 | 125.2 | 36.2 | 74.1 | 64.6 | top |  |
| 10 | Blackstone Ring (17713) | 78.3 |  |  |  | 78.3 | 119.0 | 47.5 | 78.3 | 70.3 | top |  |
| 11 | Warden's Signet of Vigilance (275984) | 118.9 |  |  |  | 118.9 | 112.7 | 103.6 | 114.7 | 113.2 | top, guide |  |
| 12 | Ring of Last Light (278311) | 115.5 |  |  |  | 115.5 | 110.9 | 110.1 | 117.0 | 118.3 | top |  |
| 13 | Watcher's Signet of Vigilance (275980) | 114.2 |  |  |  | 114.2 | 108.3 | 99.4 | 110.4 | 108.8 | top |  |
| 14 | Ring of Root and Star (278506) | 112.5 |  |  |  | 112.5 | 105.2 | 104.2 | 113.5 | 110.1 | top |  |
| 15 | Ring of Violet Diamonds (278921) | 110.3 |  |  |  | 110.3 | 107.3 | 106.2 | 112.6 | 112.3 | top |  |
| 16 | Nordrassil's Ward (279518) | 109.1 |  |  |  | 109.1 | 102.2 | 97.3 | 100.8 | 100.4 | top |  |
| 17 | Tracker's Signet of Vigilance (275975) | 105.9 |  |  |  | 105.9 | 100.6 | 92.4 | 102.8 | 101.4 | top |  |
| 18 | Protector's Band (19514) | 98.6 |  |  |  | 98.6 | 92.4 | 93.9 | 105.4 | 100.7 | top |  |
| 19 | Venomvessel Ring (280015) | 59.7 |  |  |  | 59.7 | 105.3 | 24.1 | 58.7 | 49.9 | top |  |
| 20 | Myrmidon's Signet (2246) | 102.8 |  |  |  | 102.8 | 96.9 | 96.8 | 105.0 | 102.5 | top |  |
| 21 | Tarnished Elven Ring (18500) | 64.0 |  |  |  | 64.0 | 103.8 | 31.8 | 72.4 | 59.6 | top |  |
| 22 | Loop of Lingering Echoes (278433) | 98.4 |  |  |  | 98.4 | 94.8 | 95.9 | 101.9 | 102.8 | top |  |
| 23 | Nighthunt Signet (278547) | 88.2 |  |  |  | 88.2 | 83.0 | 82.9 | 93.0 | 90.3 | top |  |
| 24 | Initiate's Signet of Vigilance (275971) | 92.9 |  |  |  | 92.9 | 88.6 | 81.2 | 90.9 | 89.6 | top |  |
| 26 | Magma Forged Band (22255) | 81.5 |  |  |  | 81.5 | 75.9 | 76.7 | 89.1 | 84.0 | top |  |
| 29 | Queen Guard's Royal Seal (284282) | 80.3 |  |  |  | 80.3 | 75.5 | 77.0 | 85.2 | 81.9 | top |  |
| 30 | Signet of the Soulless Rider (284102) | 65.7 |  |  |  | 65.7 | 85.1 | 51.5 | 66.5 | 62.4 | unvalued: set not in the sim |  |
| 31 | Magni's Will (12548) | 82.0 |  |  |  | 82.0 | 78.8 | 76.8 | 83.7 | 84.9 | top |  |
| 32 | Ring of Awareness (272409) | 84.5 |  |  |  | 84.5 | 78.6 | 76.0 | 79.6 | 78.0 | guide |  |
| 36 | Band of the Ogre King (18522) | 81.0 |  |  |  | 81.0 | 77.3 | 78.0 | 78.8 | 79.3 | top |  |
| 40 | Band of the Steadfast Hero (22331) | 78.5 |  |  |  | 78.5 | 73.2 | 70.7 | 73.8 | 72.7 | guide |  |
| 48 | Band of Flesh (13373) | 73.9 |  |  |  | 73.9 | 69.8 | 68.0 | 72.1 | 71.7 | guide |  |
| 60 | Ouroboros Ring (260216) | 67.4 |  |  |  | 67.4 | 64.4 | 62.0 | 62.4 | 63.8 | guide |  |
| 78 | Naglering (11669) | 48.4 | 6.9 |  |  | 55.3 | 51.8 | 47.9 | 50.0 | 49.8 | guide |  |
| 83 | Ring of Demonic Potency (18315) | 48.6 |  |  |  | 48.6 | 44.5 | 41.1 | 44.2 | 42.9 | guide |  |
| 90 | Ring of Protection (15855) | 38.6 |  |  |  | 38.6 | 37.0 | 32.9 | 32.9 | 34.6 | guide |  |
| 157 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (69 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 305.5 |  |  | 305.5 | 305.5 | 305.5 | 305.5 | 305.5 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 37.9 | 121.4 |  |  | 159.3 | 158.2 | 156.1 | 162.5 | 163.3 | top |  |
| 3 | Everlook Delivery Bot (274760) | 0.0 | 160.0 |  |  | 160.0 | 160.0 | 160.0 | 160.0 | 160.0 | top |  |
| 4 | Everlook Pathcarver (274759) | 0.3 | 137.8 |  |  | 138.1 | 137.8 | 138.1 | 137.8 | 137.8 | top |  |
| 5 | Heart of Wyrmthalak (22321) | 16.6 | 95.1 |  |  | 111.7 | 110.6 | 107.6 | 112.1 | 112.1 | top, guide |  |
| 6 | Adaptive Combat Assistant (272437) | 52.7 | 42.8 |  |  | 95.5 | 94.7 | 90.1 | 97.8 | 97.4 | top, current | yes |
| 7 | Prism of Duality (278304) | 37.0 |  |  |  | 37.0 | 88.4 | 1.5 | 38.2 | 28.2 | top |  |
| 8 | Smokey's Lighter (13171) | 0.0 | 88.2 |  |  | 88.2 | 88.2 | 88.2 | 88.2 | 88.2 | top |  |
| 9 | Darkmoon Card: Maelstrom (19289) | 0.0 | 83.5 |  |  | 83.5 | 83.5 | 83.5 | 83.5 | 83.5 | top, guide |  |
| 10 | Darkmoon Card: Heroism (19287) | 0.0 | 80.5 |  |  | 80.5 | 80.5 | 80.5 | 80.5 | 80.5 | top |  |
| 11 | Golden Banana (270226) | 0.0 | 76.5 |  |  | 76.5 | 76.5 | 76.5 | 76.5 | 76.5 | top |  |
| 12 | Cleansed Vilebranch Medallion (270275) | 44.9 |  |  |  | 44.9 | 74.0 | 24.5 | 45.7 | 40.0 | top, guide |  |
| 13 | Smolderweb's Eye (13213) | 30.9 |  |  |  | 30.9 | 73.7 | 1.3 | 31.8 | 23.5 | top |  |
| 14 | Flamebreak Talisman (280071) | 21.7 | 49.8 |  |  | 71.4 | 70.0 | 66.1 | 72.0 | 72.0 | top |  |
| 15 | Onyxia Blood Talisman (18406) | 60.5 |  |  |  | 60.5 | 55.3 | 47.2 | 58.4 | 56.6 | top |  |
| 16 | Seed of Eternity (278208) | 59.3 |  |  |  | 59.3 | 54.1 | 49.7 | 53.9 | 51.9 | top |  |
| 17 | Stormpike Insignia Rank 6 (17904) | 35.2 |  |  |  | 35.2 | 31.3 | 24.6 | 58.2 | 40.2 | top, unvalued: unmodelled use |  |
| 18 | Behemoth Bones (280065) | 56.7 |  |  |  | 56.7 | 54.5 | 57.4 | 57.0 | 57.1 | top |  |
| 19 | Counterattack Lodestone (18537) | 50.0 |  |  |  | 50.0 | 48.0 | 50.6 | 50.3 | 50.4 | top |  |
| 20 | The Hanging Thread (278939) | 50.0 |  |  |  | 50.0 | 48.0 | 50.6 | 50.3 | 50.4 | top |  |
| 21 | Defender's Grip Stabilizer (272440) | 46.5 |  |  |  | 46.5 | 41.4 | 37.7 | 41.9 | 39.0 | top, guide |  |
| 22 | Hand of Justice (11815) | 20.0 | 20.9 |  |  | 40.9 | 40.1 | 41.1 | 41.0 | 41.0 | top, guide |  |
| 23 | Linken's Boomerang (11905) | 0.0 | 41.0 |  |  | 41.0 | 41.0 | 41.0 | 41.0 | 41.0 | top |  |
| 24 | Lucky Shovelnose Tuft (280060) | 39.5 |  |  |  | 39.5 | 37.9 | 39.9 | 39.7 | 39.7 | top |  |
| 27 | Cannonball Runner (13382) | 15.4 |  |  |  | 15.4 | 36.8 | 0.6 | 15.9 | 11.8 | guide: unmodelled use |  |
| 28 | Vigilance Charm (18370) | 36.0 |  |  |  | 36.0 | 34.6 | 36.4 | 36.2 | 36.3 | guide |  |
| 31 | Mark of Tyranny (13966) | 17.6 |  |  |  | 17.6 | 15.7 | 12.3 | 29.1 | 20.1 | guide |  |
| 32 | Stormpike Insignia Rank 3 (17901) | 17.6 |  |  |  | 17.6 | 15.7 | 12.3 | 29.1 | 20.1 | unvalued: unmodelled use |  |
| 33 | Stormpike Insignia Rank 4 (17902) | 17.6 |  |  |  | 17.6 | 15.7 | 12.3 | 29.1 | 20.1 | unvalued: unmodelled use |  |
| 34 | Stormpike Insignia Rank 5 (17903) | 17.6 |  |  |  | 17.6 | 15.7 | 12.3 | 29.1 | 20.1 | unvalued: unmodelled use |  |
| 35 | Arena Grand Master (19024) | 17.6 |  |  |  | 17.6 | 15.7 | 12.3 | 29.1 | 20.1 | unvalued: unmodelled use |  |
| 37 | The Lion Horn of Stormwind (14557) | 28.6 |  |  |  | 28.6 | 25.5 | 23.2 | 25.8 | 24.0 | guide |  |
| 38 | Talisman of Arathor (20071) | 28.2 |  |  |  | 28.2 | 26.6 | 24.9 | 25.9 | 26.4 | unvalued: unmodelled use |  |
| 41 | Talisman of Arathor (21117) | 23.5 |  |  |  | 23.5 | 22.2 | 20.8 | 21.6 | 22.0 | unvalued: unmodelled use |  |
| 42 | Hyper-Radiant Flame Reflector (18638) | 22.9 |  |  |  | 22.9 | 21.4 | 17.3 | 23.5 | 23.5 | unvalued: unmodelled use |  |
| 44 | Mark of the Chosen (17774) | 0.0 | 23.0 |  |  | 23.0 | 23.0 | 23.0 | 23.0 | 23.0 | guide |  |
| 45 | Bolt's Charged Eyeball (280032) | 0.0 | 22.9 |  |  | 22.9 | 22.9 | 22.9 | 22.9 | 22.9 | guide |  |
| 51 | Force of Will (11810) | 14.3 | 4.8 |  |  | 19.2 | 17.6 | 16.4 | 17.7 | 16.8 | guide |  |
| 54 | Smoking Heart of the Mountain (11811) | 9.0 |  |  |  | 9.0 | 8.3 | 6.8 | 9.1 | 9.1 | guide |  |
| 59 | Infernal Lasso (219345) | 2.0 |  |  |  | 2.0 | 2.0 | 2.0 | 2.0 | 2.0 | unvalued: unmodelled use |  |
| 67 | Heart of Noxxion (17744) | 0.2 |  |  |  | 0.2 | 0.0 | 0.2 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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
| 113 | Ankh of Life (1713) | -0.2 |  |  |  | -0.2 | -0.2 | -0.2 | -0.2 | -0.2 | unvalued: unmodelled use |  |

## mainhand (55 of 883 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 74.2 | 687.0 |  |  | 761.2 | 757.4 | 760.6 | 765.2 | 763.0 | top, top two-hand, guide |  |
| 2 | Sorlandris, Branch of a Thousand Shapes (278477) | 176.8 |  |  |  | 176.8 | 164.8 | 166.1 | 191.4 | 181.2 | top, top two-hand |  |
| 3 | Worldspine Maul (278427) | 190.7 |  |  |  | 190.7 | 182.5 | 179.9 | 188.3 | 190.3 | top, top two-hand | yes |
| 4 | The Unstoppable Force (19323) | 180.7 |  |  |  | 180.7 | 173.6 | 170.3 | 184.1 | 186.5 | top, top two-hand, guide: unmodelled chance on hit |  |
| 5 | Impervious Giant (11921) | 133.6 |  |  |  | 133.6 | 172.2 | 93.6 | 135.1 | 128.9 | top, top two-hand, guide |  |
| 6 | Ironfoe (11684) | 0.0 | 168.0 |  |  | 168.0 | 168.0 | 168.0 | 168.0 | 168.0 | top, top one-hand |  |
| 7 | Ancient Verdict (278991) | 167.9 |  |  |  | 167.9 | 158.1 | 155.6 | 159.8 | 159.4 | top, top two-hand |  |
| 8 | Hammer of Thundering Hooves (280018) | 164.4 |  |  |  | 164.4 | 157.5 | 157.5 | 164.7 | 166.3 | top, top two-hand |  |
| 9 | Pylon Poker (287046) | 120.6 |  |  |  | 120.6 | 159.9 | 92.2 | 122.1 | 114.0 | top, top two-hand |  |
| 10 | Ironbark Staff (20069) | 154.7 |  |  |  | 154.7 | 149.6 | 141.3 | 154.3 | 157.5 | top, top two-hand |  |
| 11 | Abysswalker Greathammer (280206) | 150.1 |  |  |  | 150.1 | 143.2 | 144.6 | 146.0 | 147.0 | top, top two-hand, current |  |
| 12 | Enchanted Battlehammer (12776) | 61.7 |  |  |  | 61.7 | 147.3 | 2.6 | 63.7 | 47.1 | top, top two-hand |  |
| 13 | Alcaz Willcrusher (276732) | 127.6 |  |  |  | 127.6 | 121.6 | 119.9 | 142.6 | 134.5 | top, top two-hand |  |
| 14 | Lord Valthalak's Staff of Command (22335) | 99.0 |  |  |  | 99.0 | 139.0 | 64.2 | 96.1 | 88.3 | top |  |
| 15 | Fierce Mauler of the Tiger (15266, suffix 720) | 124.6 |  |  |  | 124.6 | 116.5 | 120.6 | 138.2 | 130.2 | top |  |
| 16 | Brutehammer of the Tiger (15267, suffix 720) | 124.6 |  |  |  | 124.6 | 116.5 | 120.6 | 138.2 | 130.2 | top, top two-hand |  |
| 17 | Bonecrusher (18420) | 131.6 |  |  |  | 131.6 | 126.7 | 129.5 | 135.2 | 136.2 | top, top two-hand |  |
| 18 | Fist of Omokk (13167) | 132.7 |  |  |  | 132.7 | 127.0 | 130.6 | 130.9 | 131.5 | top, top two-hand |  |
| 19 | Slavedriver's Cane (13372) | 132.7 |  |  |  | 132.7 | 127.0 | 130.6 | 130.9 | 131.5 | top, top two-hand |  |
| 20 | Painbringer of the Tiger (15265, suffix 717) | 117.7 |  |  |  | 117.7 | 110.0 | 113.9 | 130.5 | 122.9 | top |  |
| 21 | Magus Long Staff of the Tiger (15276, suffix 717) | 117.7 |  |  |  | 117.7 | 110.0 | 113.9 | 130.5 | 122.9 | top |  |
| 22 | Solstice Staff of the Tiger (15278, suffix 717) | 117.7 |  |  |  | 117.7 | 110.0 | 113.9 | 130.5 | 122.9 | top |  |
| 23 | Staff of Sorrow (280082) | 63.0 |  |  |  | 63.0 | 127.2 | 19.2 | 64.5 | 51.9 | top |  |
| 24 | Greenhammer (279261) | 85.6 |  |  |  | 85.6 | 124.4 | 50.6 | 90.2 | 78.7 | top one-hand, top, guide |  |
| 25 | Backbreaker of the Tiger (15264, suffix 714) | 110.8 |  |  |  | 110.8 | 103.6 | 107.2 | 122.8 | 115.7 | top |  |
| 26 | Dream's Divide (279513) | 79.5 |  |  |  | 79.5 | 121.0 | 47.6 | 78.4 | 70.3 | top one-hand, top |  |
| 30 | Blanchard's Stout (13046) | 113.7 |  |  |  | 113.7 | 108.4 | 108.8 | 111.4 | 112.0 | top |  |
| 31 | Mastersmith's Hammer (18048) | 71.2 |  |  |  | 71.2 | 112.7 | 39.3 | 70.2 | 62.1 | top one-hand |  |
| 35 | Unyielding Maul (18531) | 102.6 |  |  |  | 102.6 | 95.5 | 85.8 | 89.4 | 89.7 | guide |  |
| 36 | Shadowblade (2163) | 47.4 | 13.9 |  |  | 61.3 | 102.6 | 30.4 | 66.0 | 55.4 | top one-hand |  |
| 41 | Secare'alas, Edge of Shattering Skies (278461) | 49.6 |  |  |  | 49.6 | 91.4 | 17.9 | 49.1 | 41.1 | top one-hand |  |
| 46 | Sageclaw (20070) | 82.0 |  |  |  | 82.0 | 79.8 | 76.5 | 82.7 | 83.9 | top one-hand |  |
| 50 | Felstriker (12590) | 0.0 | 81.7 |  |  | 81.7 | 81.7 | 81.7 | 81.7 | 81.7 | top one-hand |  |
| 51 | Deepscar Knucklebreaker (278555) | 79.6 |  |  |  | 79.6 | 76.1 | 74.7 | 78.8 | 79.7 | top one-hand |  |
| 53 | Lefty's Brass Knuckle (22317) | 68.7 |  |  |  | 68.7 | 63.8 | 65.8 | 77.6 | 72.3 | top one-hand |  |
| 54 | Stormwraith's Talon (278220) | 74.2 |  |  |  | 74.2 | 69.8 | 66.8 | 77.3 | 75.5 | top one-hand |  |
| 55 | Swiftstrike Cudgel (11964) | 41.3 |  |  |  | 41.3 | 74.0 | 16.3 | 45.7 | 36.9 | top one-hand |  |
| 57 | Grove Subjugator's Blade (287034) | 69.0 |  |  |  | 69.0 | 67.1 | 64.6 | 70.9 | 71.8 | top one-hand |  |
| 60 | Enchanted Azsharite Felbane Staff (10698) | 66.7 |  |  |  | 66.7 | 64.1 | 67.5 | 67.0 | 67.2 | unvalued: unmodelled use |  |
| 62 | King Mosh's Tooth (286613) | 58.2 |  |  |  | 58.2 | 54.0 | 55.5 | 66.4 | 61.5 | top one-hand |  |
| 64 | Spire of the Stoneshaper (12532) | 63.7 |  |  |  | 63.7 | 61.0 | 58.6 | 59.9 | 60.4 | unvalued: unmodelled use |  |
| 74 | Mass of McGowan (13006) | 59.5 |  |  |  | 59.5 | 56.8 | 57.2 | 57.8 | 58.2 | top one-hand |  |
| 75 | Eskhandar's Right Claw (18203) | 0.0 | 46.9 |  | 12.0 | 58.9 | 58.9 | 58.9 | 58.9 | 58.9 | top one-hand |  |
| 84 | Hammer of the Titans (12796) | 54.0 |  |  |  | 54.0 | 51.9 | 54.7 | 54.3 | 54.4 | unvalued: unmodelled chance on hit |  |
| 156 | Enchanted Azsharite Felbane Dagger (10697) | 30.0 |  |  |  | 30.0 | 28.8 | 30.4 | 30.2 | 30.2 | unvalued: unmodelled use |  |
| 165 | Fist of Stone (17733) | 25.8 |  |  |  | 25.8 | 24.3 | 22.8 | 23.7 | 24.1 | unvalued: unmodelled chance on hit |  |
| 202 | Fist of the Damned (10804) | 7.2 |  |  |  | 7.2 | 6.4 | 5.8 | 6.4 | 6.0 | unvalued: unmodelled chance on hit |  |
| 205 | Fist of Stone (17943) | 4.7 |  |  |  | 4.7 | 4.5 | 3.8 | 3.6 | 4.0 | unvalued: unmodelled chance on hit |  |
| 210 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 212 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 213 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 214 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 215 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 217 | Malown's Slam (13393) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 219 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (27 of 725 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skull of Burning Shadows (13524) | 43.6 |  |  |  | 43.6 | 85.6 | 10.9 | 44.9 | 36.6 | top |  |
| 2 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 76.1 |  |  |  | 76.1 | 71.2 | 73.7 | 84.4 | 79.5 | top |  |
| 3 | Master's Rod of the Tiger (15942, suffix 699) | 76.1 |  |  |  | 76.1 | 71.2 | 73.7 | 84.4 | 79.5 | top |  |
| 4 | Eternal Rod of the Tiger (15989, suffix 699) | 76.1 |  |  |  | 76.1 | 71.2 | 73.7 | 84.4 | 79.5 | top |  |
| 5 | Tome of Knowledge (13385) | 74.6 |  |  |  | 74.6 | 69.9 | 70.6 | 79.1 | 75.8 | top |  |
| 6 | Elegant Scepter of the Tiger (15940, suffix 696) | 69.2 |  |  |  | 69.2 | 64.7 | 67.0 | 76.8 | 72.3 | top |  |
| 7 | Bonecaster's Star of the Tiger (15986, suffix 696) | 69.2 |  |  |  | 69.2 | 64.7 | 67.0 | 76.8 | 72.3 | top |  |
| 8 | Astral Orb of the Tiger (15987, suffix 696) | 69.2 |  |  |  | 69.2 | 64.7 | 67.0 | 76.8 | 72.3 | top |  |
| 9 | Resplendent Orb of the Tiger (15988, suffix 696) | 69.2 |  |  |  | 69.2 | 64.7 | 67.0 | 76.8 | 72.3 | top |  |
| 10 | Scepter of Interminable Focus (22329) | 53.6 |  |  |  | 53.6 | 73.9 | 35.6 | 57.3 | 54.0 | top |  |
| 11 | Abjurer's Crystal of the Tiger (9944, suffix 693) | 62.3 |  |  |  | 62.3 | 58.2 | 60.3 | 69.1 | 65.1 | top |  |
| 12 | Duskwoven Branch of the Tiger (15936, suffix 693) | 62.3 |  |  |  | 62.3 | 58.2 | 60.3 | 69.1 | 65.1 | top |  |
| 13 | Mystical Orb of the Tiger (15938, suffix 693) | 62.3 |  |  |  | 62.3 | 58.2 | 60.3 | 69.1 | 65.1 | top |  |
| 14 | Councillor's Scepter of the Tiger (15939, suffix 693) | 62.3 |  |  |  | 62.3 | 58.2 | 60.3 | 69.1 | 65.1 | top |  |
| 15 | Opulent Scepter of the Tiger (15984, suffix 693) | 62.3 |  |  |  | 62.3 | 58.2 | 60.3 | 69.1 | 65.1 | top |  |
| 16 | Arachnidian Branch of the Tiger (15985, suffix 693) | 62.3 |  |  |  | 62.3 | 58.2 | 60.3 | 69.1 | 65.1 | top |  |
| 17 | Gossamer Rod of the Tiger (7557, suffix 690) | 55.4 |  |  |  | 55.4 | 51.8 | 53.6 | 61.4 | 57.8 | top |  |
| 18 | Bloodwoven Rod of the Tiger (15982, suffix 690) | 55.4 |  |  |  | 55.4 | 51.8 | 53.6 | 61.4 | 57.8 | top |  |
| 19 | Gaea's Scepter of the Tiger (15983, suffix 690) | 55.4 |  |  |  | 55.4 | 51.8 | 53.6 | 61.4 | 57.8 | top |  |
| 20 | Cloud Stone (17737) | 25.0 |  |  |  | 25.0 | 59.3 | 1.4 | 25.9 | 19.2 | top |  |
| 21 | Insurgent's Manifesto (271932) | 42.3 |  |  |  | 42.3 | 40.0 | 37.7 | 39.1 | 39.6 | top |  |
| 22 | Drakestone of the Falcon (10796, suffix 441) | 33.6 |  |  |  | 33.6 | 30.5 | 31.0 | 41.1 | 36.5 | top |  |
| 24 | Despair's End (278405) | 36.3 |  |  |  | 36.3 | 34.4 | 32.5 | 33.7 | 34.1 | top |  |
| 33 | Ancient Cornerstone Grimoire (17067) | 24.3 |  |  |  | 24.3 | 23.2 | 22.3 | 22.9 | 23.1 | unvalued: unmodelled use |  |
| 35 | Furbolg Medicine Pouch (16768) | 23.5 |  |  |  | 23.5 | 22.2 | 20.8 | 21.6 | 22.0 | unvalued: unmodelled use |  |
| 38 | Book of the Dead (13353) | 19.4 |  |  |  | 19.4 | 18.3 | 17.2 | 18.0 | 18.2 | unvalued: unmodelled use |  |
| 72 | Lapidis Tankard of Tidesippe (4696) | -49.8 |  |  |  | -49.8 | -45.2 | -45.8 | -60.8 | -54.0 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 37.7 |  |  | 37.7 | 37.7 | 37.7 | 37.7 | 37.7 | top, guide |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 19.3 |  |  | 19.3 | 19.3 | 19.3 | 19.3 | 19.3 | top, guide |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, current | yes |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

