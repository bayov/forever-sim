# Shortlist: druid_bear_max_survival

Made 2026-12-22 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `db5815c8afc72d6c2e98`, in 1s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 3.7% (below 8% hit), Defense 403.0 (below 440 Defense).

Final set: hit 3.7% (below 8% hit), Defense 411.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 42.4356, Hit 28.4105, Dodge 15.7706, Crit 14.7004, MeleeHaste 8.5137, Defense 4.2403
- below 8% hit: Dodge 20.6100, Hit 10.6319, Crit 7.3907, Defense 4.4171, Expertise 1.9225, Stamina 1.7179
- above 8% hit: Crit 13.6657, Dodge 11.8065, Expertise -11.6496, MeleeHaste 7.8310, Defense 3.6130, Stamina 1.5180
- below 440 Defense: Expertise 37.9143, Hit 23.8147, Dodge 23.3043, Crit 13.7190, Defense 5.2796, Agility 2.0017
- above 440 Defense: Hit 23.2187, Expertise 21.8496, MeleeHaste 10.7406, Dodge 10.5810, Crit 8.2884, Defense 2.8203

## head (34 of 1250 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Headdress (280986) | 207.2 |  |  | 24.3 | 231.5 | 238.8 | 214.8 | 254.8 | 204.1 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Roostkeeper's Visage (278273) | 241.2 |  |  |  | 241.2 | 207.2 | 179.1 | 254.2 | 203.1 | top |  |
| 3 | Thaloruun, Crown of the Wild King (278488) | 228.2 |  |  |  | 228.2 | 167.4 | 167.8 | 234.5 | 189.9 | top |  |
| 4 | Mask of the Dreadmother (278936) | 206.1 |  |  |  | 206.1 | 203.3 | 195.0 | 229.2 | 188.7 | top |  |
| 5 | Mask of Festering Madness (278237) | 195.4 |  |  |  | 195.4 | 161.7 | 159.2 | 205.8 | 181.4 | top |  |
| 6 | Feralheart Faceguard (226801) | 178.2 |  |  | 5.9 | 184.2 | 181.7 | 176.4 | 202.0 | 178.3 | top, guide |  |
| 7 | Outlaw's Collar (279253) | 184.9 |  |  |  | 184.9 | 168.5 | 181.2 | 201.0 | 173.8 | top, guide |  |
| 8 | Mask of the Unforgiven (13404) | 186.6 |  |  |  | 186.6 | 146.3 | 126.3 | 183.4 | 156.2 | top, guide |  |
| 9 | Warbear Helm (252485) | 163.3 |  |  |  | 163.3 | 159.4 | 158.2 | 177.8 | 162.7 | top, guide |  |
| 10 | Grovekeeper Cowl (280998) | 161.0 |  |  | 14.5 | 175.5 | 159.0 | 143.6 | 172.6 | 163.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 11 | Starsong Circlet (278457) | 175.3 |  |  |  | 175.3 | 148.3 | 121.0 | 172.2 | 160.6 | top |  |
| 12 | Grovekeeper Antlers (280992) | 161.8 |  |  | 2.6 | 164.4 | 157.5 | 157.8 | 173.8 | 156.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Feralheart Cap (226792) | 154.7 |  |  | 5.9 | 160.7 | 147.0 | 155.1 | 169.5 | 148.2 | top |  |
| 14 | Bone Ring Helm (14539) | 150.0 |  |  |  | 150.0 | 151.4 | 143.6 | 162.0 | 143.4 | top, guide |  |
| 15 | Shadowcraft Cap (16707) | 137.6 |  |  | 6.8 | 144.4 | 137.6 | 142.4 | 158.8 | 140.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Shapeshifter's Helm (270117) | 141.1 |  |  |  | 141.1 | 136.2 | 135.3 | 158.5 | 125.7 | top |  |
| 17 | Tattered Leather Hood (18698) | 150.4 |  |  |  | 150.4 | 131.2 | 121.3 | 155.9 | 144.0 | top, guide |  |
| 18 | Felhide Cap (18325) | 137.3 |  |  |  | 137.3 | 126.4 | 129.9 | 151.9 | 125.5 | top |  |
| 19 | Ghostshroud (11925) | 136.9 |  |  |  | 136.9 | 128.1 | 132.9 | 149.1 | 131.3 | top |  |
| 20 | Defias Enforcer's Mask (287019) | 147.9 |  |  |  | 147.9 | 108.3 | 90.0 | 146.5 | 124.7 | top, guide: set not in the sim |  |
| 21 | Eye of Rend (12587) | 147.4 |  |  |  | 147.4 | 128.2 | 128.6 | 145.5 | 130.4 | top |  |
| 22 | Stormrage Cover (16900) | 142.4 |  |  |  | 142.4 | 141.2 | 135.3 | 138.6 | 130.4 | top, unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Supreme Crown of the Champion (15439, suffix 990575) | 133.2 |  |  |  | 133.2 | 135.6 | 126.1 | 142.4 | 121.6 | top |  |
| 24 | Cowl of Winter's Grace (278313) | 141.2 |  |  |  | 141.2 | 136.4 | 136.2 | 141.5 | 129.1 | top |  |
| 25 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 132.2 |  |  |  | 132.2 | 134.5 | 125.0 | 141.4 | 120.7 | top |  |
| 32 | Grovekeeper Cover (280977) | 127.1 |  |  | 0.1 | 127.2 | 128.2 | 123.1 | 128.0 | 119.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 35 | Feralheart Headdress (226786) | 120.6 |  |  | 5.9 | 126.5 | 120.9 | 122.5 | 125.5 | 113.7 | set partner |  |
| 36 | Feralheart Cowl (226773) | 119.8 |  |  | 5.9 | 125.8 | 119.7 | 121.4 | 124.9 | 112.4 | set partner |  |
| 57 | Wildheart Cowl (16720) | 95.3 |  |  | 7.1 | 102.4 | 103.0 | 99.0 | 100.4 | 94.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Dreadmist Mask (16698) | 63.9 |  |  | 5.9 | 69.9 | 71.3 | 66.4 | 70.8 | 68.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Devout Crown (16693) | 60.4 |  |  | 5.9 | 66.4 | 67.8 | 63.2 | 66.5 | 64.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Magister's Crown (16686) | 56.4 |  |  | 5.9 | 62.3 | 63.4 | 58.9 | 61.1 | 58.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Twilight Cultist Cowl (20408) | 32.8 |  |  |  | 32.8 | 32.8 | 32.8 | 31.4 | 28.5 | unvalued: set not in the sim |  |
| 132 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (29 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Great Bear's Mark (278323) | 96.9 |  |  |  | 96.9 | 57.9 | 36.5 | 102.3 | 73.9 | top |  |
| 2 | Locket of Forbidden Love (279498) | 94.7 |  |  |  | 94.7 | 40.1 | 38.5 | 97.5 | 67.6 | top |  |
| 3 | Gorget of Remorse (278475) | 94.1 |  |  |  | 94.1 | 40.7 | 17.3 | 91.0 | 72.8 | top |  |
| 4 | Oath of Elune (278538) | 71.0 |  |  |  | 71.0 | 77.9 | 61.1 | 88.9 | 64.0 | top |  |
| 5 | Hunter's Trophy (278980) | 80.1 |  |  |  | 80.1 | 47.8 | 36.1 | 83.0 | 75.2 | top |  |
| 6 | Horn of Ve'han (275736) | 74.2 |  |  |  | 74.2 | 53.1 | 34.9 | 76.3 | 63.4 | top, guide |  |
| 7 | Onyxia Tooth Pendant (18404) | 69.0 |  |  |  | 69.0 | 41.4 | 36.4 | 71.5 | 56.0 | top |  |
| 8 | Talisman of Evasion (13177) | 52.5 |  |  |  | 52.5 | 55.0 | 45.0 | 71.0 | 38.9 | top, guide |  |
| 9 | Skywarden Pendant (278298) | 63.8 |  |  |  | 63.8 | 37.5 | 36.0 | 68.1 | 57.3 | top |  |
| 10 | Evil Eye Pendant (18381) | 50.9 |  |  |  | 50.9 | 45.7 | 47.0 | 67.0 | 41.0 | top, guide |  |
| 11 | Medallion of Grand Marshal Morris (13091) | 53.7 |  |  |  | 53.7 | 56.2 | 46.8 | 66.1 | 41.6 | top, guide |  |
| 12 | Amulet of the Darkmoon (19491) | 49.3 |  |  |  | 49.3 | 41.3 | 47.5 | 63.4 | 52.2 | top, current | yes |
| 13 | Verek's Collar (11755) | 43.5 |  |  |  | 43.5 | 49.1 | 36.2 | 56.3 | 36.1 | top |  |
| 14 | Mark of Captivity (287024) | 43.3 |  |  |  | 43.3 | 44.7 | 38.1 | 51.7 | 39.4 | top |  |
| 15 | Everstaring Abomination Eye (284097) | 49.3 |  |  |  | 49.3 | 32.9 | 21.0 | 48.4 | 48.1 | top |  |
| 16 | Sentinel's Medallion (19538) | 37.3 |  |  |  | 37.3 | 32.0 | 36.9 | 49.0 | 40.4 | top |  |
| 17 | Star of Mystaria (12103) | 48.9 |  |  |  | 48.9 | 26.5 | 12.4 | 44.2 | 43.8 | top |  |
| 18 | Whisperchain Amulet (278453) | 48.2 |  |  |  | 48.2 | 38.4 | 42.8 | 48.6 | 41.6 | top |  |
| 19 | Artifact Seeker's Pendant (277202) | 39.5 |  |  |  | 39.5 | 36.8 | 37.2 | 48.3 | 43.6 | top |  |
| 20 | Beads of Ogre Might (22150) | 46.7 |  |  |  | 46.7 | 28.6 | 17.3 | 44.2 | 43.4 | top, guide |  |
| 21 | Eskhandar's Collar (18205) | 40.4 |  |  | 3.1 | 43.6 | 36.6 | 40.0 | 46.1 | 40.6 | top |  |
| 22 | Prismatic Pendant of the Defender (12048, suffix 990423) | 36.6 |  |  |  | 36.6 | 38.5 | 32.8 | 44.4 | 34.4 | top |  |
| 24 | Sentimental Locket (276740) | 43.7 |  |  |  | 43.7 | 22.0 | 13.0 | 36.9 | 34.9 | top |  |
| 25 | Riptide Pendant (278933) | 41.5 |  |  |  | 41.5 | 33.7 | 37.1 | 43.6 | 37.8 | top |  |
| 26 | Vermilion Necklace of the Defender (12027, suffix 990424) | 35.0 |  |  |  | 35.0 | 36.7 | 31.3 | 42.5 | 32.5 | top |  |
| 27 | Granite Necklace of the Defender (12036, suffix 990424) | 35.0 |  |  |  | 35.0 | 36.7 | 31.3 | 42.5 | 32.5 | top |  |
| 28 | Jungle Necklace of the Defender (12046, suffix 990424) | 35.0 |  |  |  | 35.0 | 36.7 | 31.3 | 42.5 | 32.5 | top |  |
| 30 | Shockseed Amulet (278546) | 35.6 |  |  |  | 35.6 | 31.2 | 31.9 | 40.8 | 33.5 | top |  |
| 71 | Lei of Lilies (1315) | 16.1 |  |  |  | 16.1 | 17.1 | 15.1 | 18.9 | 19.1 | unvalued: unmodelled use |  |

## shoulder (35 of 1110 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 182.5 |  |  | 24.3 | 206.8 | 204.1 | 197.3 | 225.4 | 190.8 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Mantle of the Greatstag (278212) | 184.7 |  |  |  | 184.7 | 183.7 | 174.4 | 206.3 | 166.2 | top |  |
| 3 | Grovekeeper Spaulders (273898) | 157.9 |  |  | 24.3 | 182.1 | 180.5 | 173.8 | 197.5 | 168.1 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Highlander's Leather Shoulders (20059) | 151.2 |  |  | 5.9 | 157.1 | 149.8 | 153.6 | 172.1 | 153.9 | top |  |
| 5 | Spaulders of Lost Paths (278421) | 158.3 |  |  |  | 158.3 | 133.8 | 129.9 | 165.6 | 146.7 | top |  |
| 6 | Feralheart Pauldrons (226798) | 145.6 |  |  | 5.9 | 151.5 | 149.8 | 145.0 | 164.9 | 141.2 | top, guide |  |
| 7 | Theramore Pauldrons (271955) | 149.2 |  |  |  | 149.2 | 131.8 | 147.9 | 164.2 | 136.5 | top |  |
| 8 | Twin Fang Mantle (278660) | 152.9 |  |  |  | 152.9 | 138.2 | 134.7 | 159.1 | 143.8 | top |  |
| 9 | Highlander's Lizardhide Shoulders (20060) | 143.9 |  |  | 4.1 | 147.9 | 143.3 | 143.4 | 158.3 | 144.1 | top |  |
| 10 | Grovekeeper Mantle (280993) | 143.3 |  |  | 2.6 | 145.9 | 141.7 | 140.5 | 153.2 | 139.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Auroral Epaulets (278607) | 138.9 |  |  |  | 138.9 | 101.2 | 80.5 | 125.9 | 117.1 | top |  |
| 12 | Shadowcraft Spaulders (16708) | 117.4 |  |  | 6.8 | 124.2 | 112.3 | 118.6 | 135.9 | 117.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Truestrike Shoulders (12927) | 132.8 |  |  |  | 132.8 | 106.3 | 89.6 | 126.0 | 119.1 | top, guide |  |
| 14 | Grovekeeper Mantle (273890) | 124.1 |  |  | 2.6 | 126.7 | 123.3 | 122.0 | 132.6 | 120.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Golden Mantle of the Dawn (19058) | 123.0 |  |  |  | 123.0 | 119.4 | 119.7 | 132.5 | 120.1 | top |  |
| 16 | Wyrmtongue Shoulders (13358) | 117.3 |  |  |  | 117.3 | 108.7 | 117.1 | 130.7 | 111.5 | top |  |
| 17 | Grovekeeper Shoulderpads (280999) | 110.4 |  |  | 14.5 | 124.9 | 128.7 | 119.4 | 128.0 | 117.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 18 | Feralheart Epaulets (226790) | 117.3 |  |  | 5.9 | 123.2 | 115.7 | 119.7 | 127.8 | 113.4 | top |  |
| 19 | Stormshroud Shoulders (15058) | 115.3 |  |  | 3.0 | 118.3 | 117.3 | 112.3 | 125.5 | 101.8 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 20 | Death's Clutch (14503) | 122.7 |  |  |  | 122.7 | 108.1 | 103.6 | 124.9 | 113.0 | top |  |
| 21 | Feralheart Spaulders (226778) | 118.9 |  |  | 5.9 | 124.9 | 108.1 | 95.4 | 119.9 | 112.9 | top |  |
| 22 | Spaulders of the Unseen (13116) | 109.9 |  |  |  | 109.9 | 101.4 | 109.6 | 121.5 | 103.1 | top |  |
| 23 | Sunken Spaulders (278442) | 121.4 |  |  |  | 121.4 | 115.8 | 117.2 | 119.5 | 107.8 | top |  |
| 24 | Mantle of Malignant Ascension (279482) | 120.6 |  |  |  | 120.6 | 114.3 | 116.7 | 118.9 | 105.7 | top |  |
| 27 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 107.3 |  |  |  | 107.3 | 103.1 | 106.2 | 118.2 | 105.0 | guide |  |
| 31 | Grovekeeper Shoulderpads (273886) | 96.7 |  |  | 14.5 | 111.2 | 114.9 | 106.2 | 114.3 | 104.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 34 | Grovekeeper Pauldrons (280976) | 110.9 |  |  | 0.1 | 111.0 | 111.7 | 107.8 | 111.1 | 103.0 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 47 | Feralheart Mantle (226785) | 91.6 |  |  | 5.9 | 97.5 | 98.8 | 95.3 | 96.9 | 91.1 | set partner |  |
| 48 | Grovekeeper Pauldrons (273894) | 97.3 |  |  | 0.1 | 97.4 | 98.1 | 94.7 | 97.5 | 90.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 49 | Defias Enforcer's Shoulderpads (276741) | 96.2 |  |  |  | 96.2 | 92.9 | 92.7 | 97.1 | 88.9 | unvalued: set not in the sim |  |
| 56 | Wildheart Spaulders (16718) | 82.6 |  |  | 7.1 | 89.7 | 90.7 | 87.3 | 87.9 | 82.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Dreadmist Mantle (16701) | 57.8 |  |  | 5.9 | 63.7 | 65.1 | 61.0 | 65.2 | 62.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Magister's Mantle (16689) | 45.4 |  |  | 5.9 | 51.3 | 52.0 | 48.9 | 49.8 | 47.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Devout Mantle (16695) | 41.9 |  |  | 5.9 | 47.8 | 48.3 | 45.8 | 45.7 | 43.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Twilight Cultist Mantle (20406) | 30.2 |  |  |  | 30.2 | 30.2 | 30.2 | 28.9 | 26.2 | unvalued: set not in the sim |  |

## back (25 of 1472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 148.1 |  |  |  | 148.1 | 84.7 | 54.8 | 149.9 | 104.4 | top, current | yes |
| 2 | Regent's Veil (278550) | 110.6 |  |  |  | 110.6 | 95.2 | 78.1 | 115.1 | 102.4 | top |  |
| 3 | Omenfur Pelt (278962) | 104.5 |  |  |  | 104.5 | 74.8 | 68.9 | 110.8 | 97.5 | top, guide |  |
| 4 | Cloak of the Unerring (278412) | 95.8 |  |  |  | 95.8 | 74.9 | 65.5 | 97.7 | 90.3 | top |  |
| 5 | Shifting Cloak (18511) | 77.7 |  |  |  | 77.7 | 76.2 | 73.5 | 96.4 | 71.7 | top |  |
| 6 | Eskhandar's Pelt (18204) | 89.9 |  |  | 3.1 | 93.0 | 68.4 | 62.9 | 89.3 | 80.9 | top |  |
| 7 | Redoubt Cloak (18495) | 77.2 |  |  |  | 77.2 | 80.1 | 71.5 | 87.8 | 68.8 | top, guide |  |
| 8 | Stalwart Cloak (272415) | 84.1 |  |  |  | 84.1 | 67.7 | 55.3 | 84.5 | 81.4 | top, guide |  |
| 9 | Shroud of Bygone Thrones (278514) | 68.8 |  |  |  | 68.8 | 64.5 | 65.7 | 76.7 | 68.4 | top |  |
| 10 | Astral Veil (278539) | 76.3 |  |  |  | 76.3 | 57.5 | 44.3 | 72.6 | 69.3 | top |  |
| 11 | Stoneskin Gargoyle Cape (13397) | 66.9 |  |  |  | 66.9 | 64.3 | 64.6 | 76.0 | 68.9 | top, guide |  |
| 12 | Phantom Commander Cloak (278259) | 62.5 |  |  |  | 62.5 | 52.3 | 62.6 | 74.9 | 59.0 | top |  |
| 13 | Chromatic Cloak (18509) | 74.0 |  |  |  | 74.0 | 63.1 | 64.0 | 73.9 | 58.1 | top |  |
| 14 | Drape of the Black Thorn (278215) | 71.4 |  |  |  | 71.4 | 64.4 | 67.3 | 73.5 | 65.6 | top |  |
| 15 | Howler's Furs (272414) | 73.4 |  |  |  | 73.4 | 55.3 | 43.7 | 70.2 | 67.3 | top, guide |  |
| 16 | Bloodmoon Cloak (12967) | 64.4 |  |  |  | 64.4 | 66.8 | 60.7 | 72.5 | 62.4 | top |  |
| 17 | Cloak of Warding (18413) | 63.7 |  |  |  | 63.7 | 64.2 | 59.8 | 72.2 | 56.5 | top, guide |  |
| 18 | Shadow Prowler's Cloak (22269) | 60.5 |  |  |  | 60.5 | 54.7 | 60.2 | 71.5 | 60.3 | top |  |
| 19 | Predator's Shroud (287044) | 60.8 |  |  |  | 60.8 | 58.1 | 59.1 | 69.2 | 62.1 | top |  |
| 20 | Fel Cape (279269) | 66.5 |  |  |  | 66.5 | 60.9 | 64.0 | 68.9 | 61.5 | top |  |
| 21 | Pale Moon Cloak (18734) | 68.5 |  |  |  | 68.5 | 60.1 | 55.1 | 67.2 | 63.5 | top |  |
| 22 | The Emperor's New Cape (11930) | 59.4 |  |  |  | 59.4 | 57.8 | 58.2 | 67.8 | 61.4 | top |  |
| 23 | Decayer's Drape (278270) | 66.9 |  |  |  | 66.9 | 52.7 | 36.7 | 67.2 | 61.4 | top |  |
| 24 | Cloak of the Honor Guard (20073) | 60.7 |  |  |  | 60.7 | 58.3 | 57.6 | 65.8 | 60.4 | top |  |
| 25 | Cloak of the Tidemistress (276737) | 61.3 |  |  |  | 61.3 | 53.7 | 46.3 | 63.4 | 61.1 | top |  |

## chest (33 of 1836 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Armor (280988) | 224.3 |  |  | 24.3 | 248.5 | 245.0 | 238.2 | 268.2 | 229.4 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Scarletfang Vest (278935) | 263.9 |  |  |  | 263.9 | 167.7 | 151.3 | 267.5 | 217.1 | top |  |
| 3 | Dreambound Husk (278429) | 235.7 |  |  |  | 235.7 | 231.7 | 221.9 | 257.3 | 209.9 | top |  |
| 4 | Tunic of the Restless (278449) | 234.4 |  |  |  | 234.4 | 196.7 | 195.3 | 245.1 | 215.6 | top |  |
| 5 | Feralheart Armor (226804) | 206.3 |  |  | 5.9 | 212.2 | 209.3 | 203.6 | 231.8 | 203.0 | top, guide |  |
| 6 | Breastplate of Bloodthirst (12757) | 211.1 |  |  |  | 211.1 | 181.8 | 180.7 | 225.3 | 198.9 | top |  |
| 7 | Vest of the Lightless Sky (278509) | 217.0 |  |  |  | 217.0 | 180.3 | 184.2 | 221.7 | 193.0 | top |  |
| 8 | Grovekeeper Leathers (280994) | 196.1 |  |  | 2.6 | 198.7 | 189.2 | 192.8 | 212.3 | 188.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Dawn Armor (252483) | 192.7 |  |  |  | 192.7 | 152.0 | 165.7 | 204.7 | 168.6 | top |  |
| 10 | Grovekeeper Vest (281000) | 189.0 |  |  | 14.5 | 203.5 | 181.5 | 163.8 | 197.9 | 185.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 11 | Shadowcraft Tunic (16721) | 172.0 |  |  | 6.8 | 178.8 | 155.0 | 156.7 | 190.2 | 166.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Songbird Blouse (13378) | 173.9 |  |  |  | 173.9 | 172.1 | 165.8 | 189.8 | 159.2 | top, guide |  |
| 13 | Feralheart Tunic (226795) | 170.7 |  |  | 5.9 | 176.6 | 163.5 | 171.3 | 184.2 | 161.9 | top |  |
| 14 | Hyena Hide Jerkin (18478) | 151.9 |  |  |  | 151.9 | 148.3 | 146.9 | 168.3 | 135.5 | top |  |
| 15 | Timbermaw Tunic (252484) | 158.2 |  |  |  | 158.2 | 140.4 | 153.0 | 164.0 | 138.6 | top, guide |  |
| 16 | Ghansurok Hide Tunic (275708) | 147.1 |  |  |  | 147.1 | 135.7 | 146.2 | 161.7 | 136.5 | top |  |
| 17 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 152.6 |  |  |  | 152.6 | 155.0 | 145.3 | 161.3 | 139.0 | top |  |
| 18 | Supreme Breastplate of the Champion (15442, suffix 990595) | 152.6 |  |  |  | 152.6 | 155.0 | 145.3 | 161.3 | 139.0 | top |  |
| 19 | Mighty Tunic of the Champion (10151, suffix 990575) | 149.3 |  |  |  | 149.3 | 151.7 | 142.2 | 157.8 | 135.6 | top |  |
| 19 | Mighty Tunic of the Monkey (10151, suffix 638) | 142.3 |  |  |  | 142.3 | 136.3 | 141.1 | 155.2 | 137.0 | top |  |
| 20 | Nightshade Tunic of the Champion (10220, suffix 990575) | 147.8 |  |  |  | 147.8 | 150.2 | 140.6 | 156.3 | 134.2 | top |  |
| 21 | Grand Breastplate of the Champion (15195, suffix 990575) | 146.7 |  |  |  | 146.7 | 149.1 | 139.6 | 155.3 | 133.3 | top |  |
| 22 | Grovekeeper Chestguard (280974) | 153.6 |  |  | 0.1 | 153.7 | 155.1 | 149.2 | 153.8 | 143.1 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 23 | Cadaverous Armor (14637) | 130.9 |  |  | 20.6 | 151.5 | 152.6 | 144.8 | 154.7 | 139.8 | top |  |
| 25 | Defias Enforcer's Chest (287020) | 138.8 |  |  |  | 138.8 | 129.5 | 136.5 | 151.5 | 131.4 | unvalued: set not in the sim |  |
| 27 | Feralheart Embrace (226783) | 140.2 |  |  | 5.9 | 146.2 | 147.4 | 142.5 | 149.0 | 139.8 | top |  |
| 40 | Feralheart Vest (226776) | 125.1 |  |  | 5.9 | 131.0 | 136.3 | 125.2 | 134.8 | 123.5 | set partner |  |
| 41 | Stormshroud Armor (15056) | 129.9 |  |  | 3.0 | 133.0 | 123.3 | 127.0 | 134.9 | 103.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 52 | Wildheart Vest (16706) | 114.5 |  |  | 7.1 | 121.6 | 123.1 | 118.8 | 119.6 | 112.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Dreadmist Robe (16700) | 79.7 |  |  | 5.9 | 85.7 | 89.8 | 81.0 | 89.3 | 85.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Devout Robe (16690) | 69.8 |  |  | 5.9 | 75.7 | 77.1 | 72.5 | 75.4 | 72.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Magister's Robes (16688) | 64.0 |  |  | 5.9 | 69.9 | 70.9 | 66.7 | 68.3 | 65.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Twilight Cultist Robe (20407) | 40.0 |  |  |  | 40.0 | 40.1 | 40.1 | 38.3 | 34.8 | unvalued: set not in the sim |  |

## wrist (32 of 956 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Bindings (278300) | 143.6 |  |  |  | 143.6 | 109.4 | 88.1 | 149.1 | 116.0 | top |  |
| 2 | Nightwarden Bindings (278977) | 134.5 |  |  |  | 134.5 | 100.9 | 93.5 | 139.5 | 123.4 | top, current | yes |
| 3 | Stillwind's Bindings (278502) | 117.8 |  |  |  | 117.8 | 94.9 | 90.1 | 123.0 | 109.4 | top |  |
| 4 | Feralheart Wristguards (226796) | 91.7 |  |  | 5.9 | 97.6 | 97.1 | 93.3 | 106.6 | 92.7 | top, guide |  |
| 5 | Forest Stalker's Bracers (19587) | 91.4 |  |  |  | 91.4 | 83.2 | 89.7 | 103.1 | 87.9 | top |  |
| 6 | Magistrate's Cuffs (18726) | 91.8 |  |  |  | 91.8 | 94.7 | 86.1 | 101.7 | 81.4 | top |  |
| 7 | Blackmist Armguards (12966) | 101.0 |  |  |  | 101.0 | 81.7 | 70.0 | 96.7 | 91.7 | top, guide |  |
| 8 | Bands of the Abyss (278435) | 88.4 |  |  |  | 88.4 | 81.4 | 87.2 | 98.8 | 84.7 | top |  |
| 9 | Forest Stalker's Bracers (19589) | 80.0 |  |  |  | 80.0 | 72.7 | 78.6 | 90.4 | 76.9 | top |  |
| 10 | Malefic Bracers (18700) | 80.2 |  |  |  | 80.2 | 79.8 | 77.7 | 88.7 | 77.3 | top, guide |  |
| 11 | Dreamsap Wristguards (278542) | 88.0 |  |  |  | 88.0 | 70.8 | 59.2 | 82.9 | 78.1 | top |  |
| 12 | Shadowcraft Bracers (16710) | 69.4 |  |  | 6.8 | 76.3 | 70.7 | 76.1 | 85.5 | 73.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Yeti Hide Bracers (19113) | 78.3 |  |  |  | 78.3 | 75.8 | 76.3 | 85.4 | 77.2 | top |  |
| 14 | Feralheart Bands (226788) | 74.0 |  |  | 5.9 | 80.0 | 76.7 | 77.3 | 84.7 | 76.7 | top |  |
| 15 | Bracers of the Eclipse (18375) | 75.2 |  |  |  | 75.2 | 70.9 | 73.1 | 82.0 | 72.6 | top |  |
| 16 | Wristguards of Renown (22204) | 74.4 |  |  |  | 74.4 | 70.5 | 72.5 | 81.6 | 72.3 | top |  |
| 17 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 70.2 |  |  |  | 70.2 | 66.8 | 65.8 | 79.1 | 64.7 | top |  |
| 18 | Darkwater Bracers of the Monkey (10800, suffix 610) | 71.7 |  |  |  | 71.7 | 66.4 | 69.0 | 76.5 | 67.5 | top |  |
| 18 | Darkwater Bracers of the Monkey (10800, suffix 609) | 71.5 |  |  |  | 71.5 | 65.7 | 68.9 | 76.7 | 67.0 | top |  |
| 19 | Deepfury Bracers (13120) | 66.1 |  |  |  | 66.1 | 59.8 | 65.6 | 74.5 | 62.6 | top |  |
| 20 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 69.6 |  |  |  | 69.6 | 70.8 | 65.8 | 74.4 | 63.9 | top |  |
| 21 | Mighty Armsplints of the Champion (10147, suffix 990421) | 69.1 |  |  |  | 69.1 | 70.3 | 65.3 | 73.9 | 63.4 | top |  |
| 22 | Supreme Bracers of the Champion (15436, suffix 990421) | 69.1 |  |  |  | 69.1 | 70.3 | 65.3 | 73.9 | 63.4 | top |  |
| 23 | Black Court Bindings (279047) | 72.2 |  |  |  | 72.2 | 54.8 | 43.3 | 70.4 | 66.2 | top |  |
| 25 | Chillhide Bracers (13537) | 66.7 |  |  |  | 66.7 | 68.3 | 63.6 | 71.2 | 58.1 | top |  |
| 27 | Arena Bracers (18710) | 64.3 |  |  |  | 64.3 | 63.3 | 63.2 | 70.4 | 64.2 | top |  |
| 39 | Feralheart Wraps (226775) | 55.4 |  |  | 5.9 | 61.3 | 62.1 | 59.6 | 61.1 | 57.7 | set partner |  |
| 41 | Feralheart Bindings (226782) | 55.1 |  |  | 5.9 | 61.0 | 61.8 | 59.5 | 60.9 | 57.5 | set partner |  |
| 58 | Wildheart Bracers (16714) | 41.6 |  |  | 7.1 | 48.7 | 48.3 | 46.8 | 45.9 | 43.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Dreadmist Bracers (16703) | 35.6 |  |  | 5.9 | 41.5 | 42.6 | 39.6 | 42.7 | 41.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Devout Bracers (16697) | 30.4 |  |  | 5.9 | 36.3 | 37.0 | 35.0 | 36.9 | 35.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Magister's Bindings (16683) | 28.6 |  |  | 5.9 | 34.5 | 36.5 | 32.2 | 35.5 | 33.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (33 of 1170 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talons of the Iron Raven (279503) | 232.9 |  |  |  | 232.9 | 148.5 | 116.7 | 237.6 | 175.7 | top |  |
| 2 | Grovekeeper Gauntlets (280991) | 199.2 |  |  | 24.3 | 223.4 | 180.4 | 153.6 | 231.1 | 183.9 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 3 | Gloves of Bitter Service (278464) | 213.4 |  |  |  | 213.4 | 163.2 | 129.9 | 216.6 | 172.1 | top |  |
| 4 | Grovekeeper Gauntlets (273897) | 167.6 |  |  | 24.3 | 191.8 | 156.5 | 134.7 | 197.8 | 159.6 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Feralheart Grips (226802) | 142.6 |  |  | 5.9 | 148.5 | 152.3 | 137.5 | 169.4 | 130.4 | top, guide |  |
| 6 | Gloves of Stolen Divinity (280209) | 143.0 |  |  |  | 143.0 | 126.6 | 139.7 | 155.5 | 131.0 | top |  |
| 7 | Godhunter Grips (278390) | 144.7 |  |  |  | 144.7 | 127.8 | 127.8 | 155.1 | 137.5 | top |  |
| 8 | Songwood Grasps (278941) | 152.0 |  |  |  | 152.0 | 112.3 | 97.3 | 134.5 | 138.2 | top |  |
| 9 | Theramore Gloves (271948) | 133.2 |  |  |  | 133.2 | 122.4 | 131.1 | 150.8 | 129.4 | top |  |
| 10 | Grovekeeper Mitts (280997) | 129.9 |  |  | 2.6 | 132.5 | 125.5 | 128.0 | 142.8 | 126.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Quickdraw Gloves (18377) | 126.9 |  |  |  | 126.9 | 127.8 | 118.2 | 142.3 | 109.5 | top |  |
| 12 | Plaguebat Fur Gloves (18744) | 123.6 |  |  |  | 123.6 | 116.7 | 117.3 | 134.6 | 111.3 | top |  |
| 13 | Vaelorian's Clutches (278264) | 117.7 |  |  |  | 117.7 | 110.5 | 112.0 | 129.8 | 108.4 | top |  |
| 14 | Theramore Gloves (271949) | 114.3 |  |  |  | 114.3 | 105.0 | 112.5 | 129.0 | 110.6 | top |  |
| 15 | Grovekeeper Mitts (273889) | 113.8 |  |  | 2.6 | 116.5 | 110.4 | 112.6 | 125.5 | 111.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 111.0 |  |  |  | 111.0 | 105.9 | 109.7 | 123.9 | 109.7 | top |  |
| 16 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 111.2 |  |  |  | 111.2 | 106.6 | 109.8 | 123.8 | 110.2 | top, guide |  |
| 17 | Devilsaur Gauntlets (15063) | 90.9 |  |  | 28.4 | 119.3 | 111.9 | 115.7 | 118.8 | 108.4 | top |  |
| 18 | Grovekeeper Grips (281003) | 99.8 |  |  | 14.5 | 114.3 | 115.0 | 110.7 | 115.6 | 108.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 19 | Grovekeeper Handguards (280965) | 113.7 |  |  | 0.1 | 113.8 | 107.5 | 109.5 | 113.5 | 101.4 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 20 | Shadowcraft Gloves (16712) | 96.2 |  |  | 6.8 | 103.0 | 97.3 | 101.2 | 111.8 | 98.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Rothide Handguards (278430) | 111.2 |  |  |  | 111.2 | 109.6 | 105.3 | 110.3 | 103.4 | top |  |
| 23 | Feralheart Fists (226793) | 97.7 |  |  | 5.9 | 103.7 | 98.6 | 100.6 | 110.3 | 98.7 | set partner |  |
| 25 | Cadaverous Gloves (14640) | 86.4 |  |  | 20.6 | 107.0 | 106.1 | 103.2 | 108.2 | 102.7 | top |  |
| 30 | Grovekeeper Grips (273885) | 87.8 |  |  | 14.5 | 102.3 | 102.9 | 99.0 | 103.4 | 96.9 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 32 | Stormshroud Gloves (21278) | 99.8 |  |  | 3.0 | 102.8 | 77.8 | 74.7 | 94.8 | 83.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 36 | Grovekeeper Handguards (273893) | 101.6 |  |  | 0.1 | 101.7 | 95.3 | 97.9 | 101.4 | 90.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 55 | Dreadmist Wraps (16705) | 77.2 |  |  | 5.9 | 83.1 | 66.8 | 54.1 | 80.2 | 77.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Feralheart Hands (226777) | 76.0 |  |  | 5.9 | 82.0 | 82.9 | 79.5 | 82.1 | 77.0 | set partner |  |
| 58 | Feralheart Gauntlets (226784) | 73.7 |  |  | 5.9 | 79.6 | 80.6 | 77.7 | 79.3 | 74.6 | set partner |  |
| 83 | Wildheart Gloves (16717) | 55.6 |  |  | 7.1 | 62.7 | 62.7 | 61.9 | 59.6 | 55.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Magister's Gloves (16684) | 41.6 |  |  | 5.9 | 47.5 | 48.3 | 45.5 | 47.5 | 45.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Devout Gloves (16692) | 41.1 |  |  | 5.9 | 47.0 | 47.8 | 45.4 | 47.4 | 45.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (34 of 966 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 181.2 |  |  |  | 181.2 | 173.4 | 172.1 | 210.5 | 160.2 | top, current | yes |
| 2 | Lover's Guile (278965) | 158.5 |  |  |  | 158.5 | 128.9 | 123.4 | 167.4 | 149.0 | top |  |
| 3 | Feralheart Waistguard (226797) | 131.4 |  |  | 5.9 | 137.3 | 135.7 | 130.0 | 152.8 | 125.7 | top, guide |  |
| 4 | Winterhide Cinch (278616) | 142.6 |  |  |  | 142.6 | 99.3 | 88.7 | 138.0 | 113.4 | top |  |
| 5 | Moonsplitter Cord (278308) | 136.0 |  |  |  | 136.0 | 100.9 | 107.6 | 140.8 | 116.3 | top |  |
| 6 | Veilpiercer Girdle (280070) | 120.9 |  |  |  | 120.9 | 120.5 | 114.3 | 136.4 | 105.4 | top |  |
| 7 | Shifter's Belt (272396) | 114.6 |  |  |  | 114.6 | 104.3 | 112.3 | 129.6 | 110.7 | top, guide |  |
| 8 | Vosh'gajin's Strand (13962) | 115.0 |  |  |  | 115.0 | 114.3 | 105.7 | 127.4 | 90.2 | top |  |
| 9 | Nagmara's Whipping Belt (11866) | 112.0 |  |  |  | 112.0 | 114.5 | 104.0 | 123.5 | 97.3 | top |  |
| 10 | Wildkeeper's Cord (278204) | 123.1 |  |  |  | 123.1 | 97.6 | 80.0 | 116.9 | 110.9 | top |  |
| 11 | Feralheart Girdle (226789) | 112.1 |  |  | 5.9 | 118.0 | 101.8 | 96.1 | 120.7 | 110.1 | top, guide |  |
| 12 | Dinosaur Hide Belt (287040) | 108.0 |  |  |  | 108.0 | 104.6 | 106.2 | 120.5 | 108.5 | top, guide |  |
| 13 | Cadaverous Belt (14636) | 89.3 |  |  | 20.6 | 109.9 | 112.0 | 104.2 | 115.2 | 104.1 | top |  |
| 14 | Belt of the Trickster (22325) | 96.1 |  |  |  | 96.1 | 87.7 | 95.9 | 109.4 | 92.3 | top |  |
| 15 | Frostbite Girdle (14502) | 98.2 |  |  |  | 98.2 | 93.3 | 96.9 | 109.2 | 96.1 | top |  |
| 16 | Girdle of Beastial Fury (11686) | 101.6 |  |  |  | 101.6 | 101.8 | 93.8 | 109.0 | 89.7 | top |  |
| 17 | Flamescarred Girdle (13526) | 97.6 |  |  |  | 97.6 | 99.3 | 85.7 | 107.6 | 79.9 | top |  |
| 18 | Serpentine Sash (13118) | 95.9 |  |  |  | 95.9 | 90.7 | 93.7 | 106.1 | 93.7 | top |  |
| 19 | Shadowcraft Belt (16713) | 89.9 |  |  | 6.8 | 96.8 | 91.1 | 95.0 | 105.9 | 93.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Might of the Timbermaw (19044) | 95.9 |  |  |  | 95.9 | 89.0 | 92.5 | 104.8 | 92.0 | top |  |
| 21 | Stormpike Leather Girdle (19093) | 94.6 |  |  |  | 94.6 | 91.1 | 92.0 | 102.8 | 92.6 | top |  |
| 22 | Hivethrasher's Girdle (275614) | 92.9 |  |  |  | 92.9 | 91.8 | 91.0 | 101.0 | 92.3 | top, guide |  |
| 23 | Highlander's Leather Girdle (20045) | 94.3 |  |  | 5.9 | 100.1 | 92.0 | 96.0 | 100.6 | 89.9 | top |  |
| 24 | Cloudrunner Girdle (13252) | 91.2 |  |  |  | 91.2 | 83.8 | 89.3 | 100.5 | 86.7 | guide |  |
| 25 | Adventurer's Belt of the Champion (10259, suffix 990374) | 92.4 |  |  |  | 92.4 | 94.1 | 87.4 | 99.0 | 85.1 | top |  |
| 26 | Supreme Sash of the Champion (15434, suffix 990374) | 91.9 |  |  |  | 91.9 | 93.6 | 86.9 | 98.5 | 84.6 | top |  |
| 28 | Elderwild Waistcord (279252) | 92.0 |  |  |  | 92.0 | 94.1 | 89.9 | 95.9 | 90.7 | top |  |
| 31 | Feralheart Sash (226772) | 85.7 |  |  | 5.9 | 91.6 | 85.4 | 88.4 | 90.3 | 80.4 | set partner |  |
| 34 | Highlander's Lizardhide Girdle (20046) | 86.0 |  |  | 4.1 | 90.0 | 83.5 | 86.8 | 88.8 | 79.1 | set partner |  |
| 45 | Feralheart Cord (226780) | 73.9 |  |  | 5.9 | 79.8 | 81.1 | 77.6 | 80.0 | 75.8 | set partner |  |
| 54 | Wildheart Belt (16716) | 64.6 |  |  | 7.1 | 71.7 | 72.7 | 69.5 | 70.7 | 67.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Dreadmist Belt (16702) | 41.5 |  |  | 5.9 | 47.5 | 49.0 | 44.9 | 48.9 | 46.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Magister's Belt (16685) | 35.7 |  |  | 5.9 | 41.6 | 42.9 | 38.9 | 41.2 | 39.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Devout Belt (16696) | 32.4 |  |  | 5.9 | 38.4 | 38.8 | 36.4 | 36.7 | 35.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (38 of 1317 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greatbear Legguards (278958) | 250.0 |  |  |  | 250.0 | 206.7 | 185.0 | 268.2 | 211.4 | top, guide |  |
| 2 | Grovekeeper Leggings (280989) | 215.0 |  |  | 24.3 | 239.2 | 232.8 | 228.8 | 261.6 | 221.0 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 3 | Dusksong Dungarees (278294) | 247.3 |  |  |  | 247.3 | 180.9 | 181.4 | 255.3 | 206.3 | top |  |
| 4 | Leggings of Forgotten Duty (278248) | 224.3 |  |  |  | 224.3 | 207.1 | 182.9 | 239.9 | 189.2 | top |  |
| 5 | Grovekeeper Leggings (273896) | 184.4 |  |  | 24.3 | 208.7 | 203.3 | 199.6 | 227.7 | 192.7 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Nightsaber Leggings (279488) | 210.4 |  |  |  | 210.4 | 184.0 | 181.5 | 226.4 | 201.6 | top |  |
| 7 | Feralheart Legguards (226799) | 194.1 |  |  | 5.9 | 200.0 | 199.8 | 189.5 | 220.1 | 185.5 | top, guide |  |
| 8 | Sentinel's Leather Pants (22749) | 194.7 |  |  |  | 194.7 | 178.3 | 191.8 | 215.5 | 185.8 | top |  |
| 9 | Leggings of the White Summit (278319) | 203.7 |  |  |  | 203.7 | 174.4 | 161.6 | 201.0 | 186.4 | top |  |
| 10 | Warstrife Leggings (11821) | 170.7 |  |  |  | 170.7 | 175.6 | 159.4 | 192.8 | 152.3 | top, guide |  |
| 11 | Grovekeeper Kilt (280995) | 174.5 |  |  | 2.6 | 177.1 | 170.0 | 170.6 | 187.4 | 168.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Leggings of Freedom and Sorrow (270115) | 157.3 |  |  |  | 157.3 | 154.0 | 151.2 | 177.1 | 142.1 | top |  |
| 13 | Plaguehound Leggings (18736) | 164.4 |  |  |  | 164.4 | 134.9 | 137.4 | 176.6 | 151.7 | top |  |
| 14 | Sentinel's Lizardhide Pants (22750) | 166.4 |  |  |  | 166.4 | 162.2 | 159.2 | 175.5 | 161.2 | top |  |
| 15 | Blademaster Leggings (12963) | 161.7 |  |  |  | 161.7 | 145.4 | 124.1 | 167.9 | 129.1 | top |  |
| 16 | Grovekeeper Kilt (273888) | 152.8 |  |  | 2.6 | 155.4 | 149.2 | 149.7 | 164.8 | 148.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 17 | Cured Staghide Leggings (276339) | 146.0 |  |  |  | 146.0 | 143.1 | 139.6 | 164.4 | 128.4 | top |  |
| 18 | Unbridled Leggings (18298) | 146.9 |  |  |  | 146.9 | 149.6 | 138.0 | 158.4 | 129.8 | top |  |
| 19 | Shadowcraft Pants (16709) | 135.9 |  |  | 6.8 | 142.7 | 133.7 | 142.2 | 158.1 | 136.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Cadaverous Leggings (14638) | 130.0 |  |  | 20.6 | 150.6 | 152.9 | 143.7 | 156.5 | 142.9 | top |  |
| 21 | Grovekeeper Trousers (281001) | 140.1 |  |  | 14.5 | 154.6 | 155.7 | 149.8 | 155.7 | 145.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 22 | Crypt Stalker Leggings (13531) | 151.7 |  |  |  | 151.7 | 145.8 | 140.5 | 154.0 | 127.1 | top |  |
| 23 | Dreadspun Legwraps (278934) | 153.9 |  |  |  | 153.9 | 117.4 | 105.6 | 146.4 | 134.0 | top |  |
| 24 | Devilsaur Leggings (15062) | 124.4 |  |  | 28.4 | 152.8 | 144.9 | 147.7 | 152.2 | 139.6 | top |  |
| 25 | Cabochon-Stitched Leggings (278663) | 146.1 |  |  |  | 146.1 | 140.9 | 140.9 | 149.8 | 134.2 | top |  |
| 26 | Feralheart Trousers (226791) | 135.9 |  |  | 5.9 | 141.8 | 138.1 | 137.4 | 148.1 | 135.2 | top |  |
| 27 | Warbear Woolies (15065) | 136.2 |  |  |  | 136.2 | 127.5 | 131.7 | 147.4 | 129.8 | guide |  |
| 33 | Grovekeeper Legguards (280971) | 139.6 |  |  | 0.1 | 139.7 | 141.0 | 135.1 | 140.5 | 130.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 35 | Defias Enforcer's Legguards (276746) | 133.4 |  |  |  | 133.4 | 106.7 | 100.7 | 140.3 | 112.9 | unvalued: set not in the sim |  |
| 37 | Grovekeeper Trousers (273884) | 121.2 |  |  | 14.5 | 135.7 | 136.6 | 131.5 | 136.7 | 128.0 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 45 | Stormshroud Pants (15057) | 116.9 |  |  | 3.0 | 120.0 | 110.3 | 114.0 | 122.5 | 92.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 47 | Grovekeeper Legguards (273892) | 120.7 |  |  | 0.1 | 120.8 | 121.9 | 116.8 | 121.5 | 113.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 52 | Wildheart Kilt (16719) | 109.8 |  |  | 7.1 | 116.9 | 117.3 | 112.6 | 116.6 | 109.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Feralheart Pants (226787) | 109.3 |  |  | 5.9 | 115.3 | 116.8 | 112.5 | 114.8 | 107.9 | set partner |  |
| 59 | Feralheart Kilt (226779) | 106.9 |  |  | 5.9 | 112.8 | 113.9 | 109.8 | 112.3 | 104.7 | set partner |  |
| 96 | Magister's Leggings (16687) | 86.2 |  |  | 5.9 | 92.1 | 77.3 | 65.2 | 88.5 | 85.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Dreadmist Leggings (16699) | 65.6 |  |  | 5.9 | 71.5 | 72.9 | 68.8 | 73.2 | 70.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Devout Skirt (16694) | 60.6 |  |  | 5.9 | 66.6 | 67.7 | 64.1 | 67.1 | 64.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (34 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 177.7 |  |  | 24.3 | 202.0 | 189.2 | 170.5 | 209.7 | 181.4 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 194.8 |  |  |  | 194.8 | 176.4 | 152.6 | 202.0 | 175.0 | top, current | yes |
| 3 | Grovekeeper Treads (273899) | 155.5 |  |  | 24.3 | 179.8 | 168.5 | 152.3 | 186.3 | 161.6 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Stillwater Striders (278930) | 150.6 |  |  |  | 150.6 | 134.0 | 148.9 | 166.3 | 139.5 | top |  |
| 5 | Drudge Boots (21532) | 149.8 |  |  |  | 149.8 | 141.4 | 145.7 | 162.2 | 141.9 | top |  |
| 6 | Foreststalker Treads (278480) | 148.3 |  |  |  | 148.3 | 134.2 | 146.2 | 162.0 | 138.2 | top |  |
| 7 | Summitrider Footpads (278274) | 160.0 |  |  |  | 160.0 | 128.0 | 105.3 | 152.2 | 144.8 | top |  |
| 8 | Boots of Hidden Tracks (278503) | 141.3 |  |  |  | 141.3 | 130.0 | 141.2 | 159.0 | 134.7 | top |  |
| 9 | Grovekeeper Sandals (280996) | 141.0 |  |  | 2.6 | 143.6 | 134.5 | 139.9 | 156.7 | 136.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Feralheart Treads (226803) | 138.1 |  |  | 5.9 | 144.0 | 143.4 | 138.3 | 156.0 | 138.8 | top, guide |  |
| 11 | Ash Covered Boots (18716) | 129.2 |  |  |  | 129.2 | 130.5 | 122.6 | 148.6 | 115.7 | top, guide |  |
| 12 | Grovekeeper Stompers (281002) | 132.8 |  |  | 14.5 | 147.3 | 130.2 | 116.9 | 143.3 | 134.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 13 | Boots of Ferocity (22472) | 128.0 |  |  |  | 128.0 | 125.7 | 121.7 | 140.8 | 115.2 | top, guide |  |
| 14 | Grovewalker Treads (278211) | 133.7 |  |  |  | 133.7 | 106.6 | 105.8 | 138.0 | 119.2 | top |  |
| 15 | Grovekeeper Sandals (273891) | 123.1 |  |  | 2.6 | 125.7 | 117.9 | 122.6 | 137.0 | 119.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Highlander's Leather Boots (20052) | 117.3 |  |  | 5.9 | 123.1 | 119.0 | 120.7 | 133.6 | 120.7 | top |  |
| 17 | Grovekeeper Stompers (273887) | 117.4 |  |  | 14.5 | 131.9 | 116.5 | 104.6 | 128.3 | 120.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 18 | Shadowcraft Boots (16711) | 112.5 |  |  | 6.8 | 119.4 | 106.2 | 111.1 | 130.3 | 112.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Cadaverous Walkers (14641) | 105.2 |  |  | 20.6 | 125.8 | 126.9 | 122.2 | 130.0 | 124.3 | top, guide |  |
| 20 | Ravasaur Hide Footpads (279905) | 121.3 |  |  |  | 121.3 | 123.4 | 113.6 | 129.0 | 106.7 | top |  |
| 21 | Dawn Treaders (19052) | 113.7 |  |  |  | 113.7 | 109.0 | 111.3 | 124.7 | 111.3 | top |  |
| 22 | Highlander's Lizardhide Boots (20053) | 112.4 |  |  | 4.1 | 116.4 | 114.0 | 113.3 | 123.8 | 113.5 | top |  |
| 23 | Feralheart Walkers (226794) | 111.2 |  |  | 5.9 | 117.1 | 112.9 | 113.7 | 123.5 | 111.6 | top |  |
| 24 | Coal Miner Boots (18043) | 114.3 |  |  |  | 114.3 | 116.2 | 106.1 | 123.0 | 102.3 | top |  |
| 41 | Grovekeeper Boots (280967) | 105.1 |  |  | 0.1 | 105.2 | 106.1 | 101.3 | 104.7 | 97.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 57 | Grovekeeper Boots (273895) | 92.5 |  |  | 0.1 | 92.5 | 93.3 | 89.2 | 92.0 | 85.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 58 | Feralheart Galoshes (226774) | 86.3 |  |  | 5.9 | 92.3 | 93.2 | 89.6 | 91.8 | 85.9 | set partner |  |
| 59 | Feralheart Sandals (226781) | 85.3 |  |  | 5.9 | 91.2 | 92.3 | 89.1 | 90.5 | 85.1 | set partner |  |
| 61 | Defias Enforcer's Prowlers (287021) | 88.5 |  |  |  | 88.5 | 89.1 | 85.3 | 90.9 | 86.0 | unvalued: set not in the sim |  |
| 67 | Wildheart Boots (16715) | 76.9 |  |  | 7.1 | 84.0 | 85.1 | 82.3 | 83.6 | 78.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Dreadmist Sandals (16704) | 58.6 |  |  | 5.9 | 64.6 | 66.2 | 62.3 | 67.8 | 65.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Devout Sandals (16691) | 45.8 |  |  | 5.9 | 51.7 | 52.6 | 50.0 | 52.2 | 49.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Magister's Boots (16682) | 43.2 |  |  | 5.9 | 49.1 | 49.7 | 47.2 | 48.8 | 46.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Stormcloth Boots (10039) | 39.9 |  |  |  | 39.9 | 40.9 | 38.8 | 42.0 | 39.8 | unvalued: set not in the sim |  |

## finger (34 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Vigilance (275984) | 105.3 |  |  |  | 105.3 | 68.2 | 44.6 | 114.3 | 78.8 | top, guide |  |
| 2 | Watcher's Signet of Vigilance (275980) | 102.1 |  |  |  | 102.1 | 64.7 | 41.5 | 110.5 | 75.0 | top |  |
| 3 | Tracker's Signet of Vigilance (275975) | 94.7 |  |  |  | 94.7 | 56.9 | 34.9 | 101.4 | 68.3 | top |  |
| 4 | The Uncertain Circle (278945) | 85.8 |  |  |  | 85.8 | 42.1 | 36.6 | 96.9 | 71.0 | top |  |
| 5 | Ring of Root and Star (278506) | 92.2 |  |  |  | 92.2 | 49.3 | 27.8 | 95.7 | 68.3 | top |  |
| 6 | Nordrassil's Ward (279518) | 77.2 |  |  |  | 77.2 | 79.6 | 69.0 | 92.7 | 72.4 | top | yes |
| 7 | Initiate's Signet of Vigilance (275971) | 84.0 |  |  |  | 84.0 | 45.6 | 25.2 | 88.5 | 57.9 | top |  |
| 8 | Gloomrunner's Ring (278426) | 81.9 |  |  |  | 81.9 | 51.1 | 40.4 | 86.4 | 78.1 | top |  |
| 9 | Band of the Better Half (284716) | 78.3 |  |  |  | 78.3 | 29.2 | 9.9 | 76.0 | 56.4 | top |  |
| 10 | Band of Fallen Ambition (280212) | 75.3 |  |  |  | 75.3 | 39.4 | 30.0 | 76.4 | 66.8 | top |  |
| 11 | Ring of Awareness (272409) | 59.3 |  |  |  | 59.3 | 61.2 | 51.6 | 71.6 | 49.4 | top, guide |  |
| 12 | Cutthroat's Signet (272408) | 61.1 |  |  |  | 61.1 | 38.2 | 33.6 | 67.0 | 58.4 | top, current | yes |
| 13 | Basaltus' Seal (278269) | 55.3 |  |  |  | 55.3 | 57.1 | 48.8 | 65.9 | 51.1 | top |  |
| 14 | Band of the Steadfast Hero (22331) | 53.4 |  |  |  | 53.4 | 55.3 | 46.9 | 64.2 | 47.0 | top, guide |  |
| 15 | Don Julio's Band (19325) | 63.3 |  |  |  | 63.3 | 38.7 | 33.3 | 60.6 | 54.6 | top, guide |  |
| 16 | Ring of Last Light (278311) | 61.1 |  |  |  | 61.1 | 39.5 | 35.7 | 59.4 | 53.3 | top |  |
| 17 | Warden's Signet of Ferocity (275981) | 60.9 |  |  |  | 60.9 | 43.1 | 30.2 | 60.4 | 59.6 | top |  |
| 18 | Drakeclaw Band of Eluding (10795, suffix 1769) | 44.0 |  |  |  | 44.0 | 46.2 | 37.8 | 60.4 | 33.2 | top |  |
| 18 | Drakeclaw Band of the Monkey (10795, suffix 610) | 45.8 |  |  |  | 45.8 | 43.7 | 42.6 | 58.1 | 43.2 | top |  |
| 19 | Watcher's Signet of Ferocity (275976) | 58.1 |  |  |  | 58.1 | 40.4 | 27.8 | 57.4 | 56.6 | top |  |
| 20 | Purified Loop (278927) | 47.1 |  |  |  | 47.1 | 49.6 | 41.6 | 56.3 | 42.1 | top |  |
| 21 | Ring of Binding (18813) | 51.3 |  |  |  | 51.3 | 32.0 | 20.3 | 56.3 | 33.1 | top |  |
| 22 | Ezra's Seal of Authenticity (276396) | 45.6 |  |  |  | 45.6 | 49.0 | 39.3 | 56.0 | 42.2 | top |  |
| 23 | Ring of Demonic Potency (18315) | 45.8 |  |  |  | 45.8 | 48.1 | 40.5 | 55.9 | 38.9 | top, guide |  |
| 24 | Myrmidon's Signet (2246) | 44.2 |  |  |  | 44.2 | 42.0 | 41.3 | 53.3 | 49.2 | top, current |  |
| 25 | Tracker's Signet of Ferocity (275972) | 53.1 |  |  |  | 53.1 | 35.5 | 23.4 | 51.8 | 51.1 | top |  |
| 26 | Naglering (11669) | 44.2 | -2.3 |  |  | 42.0 | 43.8 | 37.6 | 51.5 | 38.9 | top, guide |  |
| 29 | Initiate's Signet of Ferocity (275968) | 50.3 |  |  |  | 50.3 | 32.8 | 21.0 | 48.7 | 48.0 | top |  |
| 33 | Innervating Band (18701) | 35.7 |  |  |  | 35.7 | 30.3 | 35.3 | 47.1 | 38.5 | top |  |
| 34 | Band of Flesh (13373) | 38.4 |  |  |  | 38.4 | 38.2 | 36.0 | 45.8 | 43.8 | top, guide |  |
| 35 | Protector's Band (19514) | 36.0 |  |  |  | 36.0 | 31.1 | 33.9 | 44.9 | 38.3 | top |  |
| 40 | Ouroboros Ring (260216) | 36.9 |  |  |  | 36.9 | 37.4 | 34.2 | 43.2 | 42.4 | top, guide |  |
| 59 | Ring of Protection (15855) | 31.8 |  |  |  | 31.8 | 32.4 | 30.3 | 38.1 | 37.0 | guide |  |
| 163 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (67 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 147.5 |  |  | 147.5 | 147.5 | 147.5 | 147.5 | 147.5 | top, current | yes |
| 2 | Cannonball Runner (13382) | 14.2 | 103.1 |  |  | 117.3 | 108.4 | 103.7 | 115.0 | 114.7 | top, guide |  |
| 3 | Everlook Pathcarver (274759) | 4.2 | 97.7 |  |  | 101.9 | 99.7 | 100.9 | 102.0 | 98.7 | top |  |
| 4 | Infernal Lasso (219345) | 0.4 | 92.6 |  |  | 93.0 | 92.8 | 92.8 | 93.3 | 92.9 | top |  |
| 5 | Everlook Delivery Bot (274760) | 0.0 | 87.7 |  |  | 87.7 | 87.7 | 87.7 | 87.7 | 87.7 | top |  |
| 6 | Smokey's Lighter (13171) | 0.0 | 81.4 |  |  | 81.4 | 81.4 | 81.4 | 81.4 | 81.4 | top |  |
| 7 | Seed of Eternity (278208) | 58.5 |  |  |  | 58.5 | 61.3 | 51.3 | 71.8 | 47.3 | top |  |
| 8 | Defender's Grip Stabilizer (272440) | 55.1 |  |  |  | 55.1 | 57.4 | 47.0 | 68.6 | 36.7 | top, guide |  |
| 9 | Blackhand's Breadth (13965) | 14.7 | 52.1 |  |  | 66.8 | 59.5 | 65.8 | 65.8 | 60.4 | top |  |
| 10 | Darkmoon Card: Heroism (19287) | 0.0 | 64.9 |  |  | 64.9 | 64.9 | 64.9 | 64.9 | 64.9 | top, current | yes |
| 11 | Onyxia Blood Talisman (18406) | 41.6 |  |  |  | 41.6 | 42.3 | 27.0 | 54.3 | 20.8 | top |  |
| 12 | Adaptive Combat Assistant (272437) | 46.7 | 2.4 |  |  | 49.1 | 4.5 | -10.4 | 44.1 | 26.5 | top, guide |  |
| 13 | Eye of the Beast (13968) | 14.7 | 32.4 |  |  | 47.1 | 39.8 | 46.1 | 46.2 | 40.7 | top |  |
| 14 | Stormpike Insignia Rank 6 (17904) | 31.5 |  |  |  | 31.5 | 41.2 | 23.6 | 46.6 | 21.2 | top, unvalued: unmodelled use |  |
| 15 | The Hanging Thread (278939) | 43.0 |  |  |  | 43.0 | 37.3 | 35.8 | 42.3 | 39.9 | top |  |
| 16 | The Lion Horn of Stormwind (14557) | 33.9 |  |  |  | 33.9 | 35.3 | 28.9 | 42.2 | 22.6 | top, guide |  |
| 17 | Linken's Boomerang (11905) | 0.0 | 39.3 |  |  | 39.3 | 39.3 | 39.3 | 39.3 | 39.3 | top |  |
| 18 | Hand of Justice (11815) | 3.5 | 32.4 |  |  | 35.9 | 35.4 | 35.1 | 36.0 | 35.8 | top, guide |  |
| 19 | Demon's Blood (10779) | 35.2 |  |  |  | 35.2 | 30.4 | 28.3 | 35.5 | 23.6 | top |  |
| 20 | Prism of Duality (278304) | 34.1 |  |  |  | 34.1 | 12.8 | 1.5 | 28.6 | 27.9 | top |  |
| 21 | Fingerbreaker Stamp (276743) | 25.4 |  |  |  | 25.4 | 26.5 | 21.7 | 31.7 | 16.9 | top |  |
| 25 | Golden Banana (270226) | 0.0 | 27.1 |  |  | 27.1 | 27.1 | 27.1 | 27.1 | 27.1 | top |  |
| 26 | Force of Will (11810) | 17.0 | 3.5 |  |  | 20.4 | 21.1 | 17.9 | 24.6 | 14.8 | guide |  |
| 27 | Ultra-Flash Shadow Reflector (18639) | 24.3 |  |  |  | 24.3 | 17.0 | 18.5 | 19.2 | 16.4 | unvalued: unmodelled use |  |
| 30 | Bolt's Charged Eyeball (280032) | 0.0 | 24.2 |  |  | 24.2 | 24.2 | 24.2 | 24.2 | 24.2 | top, guide |  |
| 31 | Cleansed Vilebranch Medallion (270275) | 24.0 |  |  |  | 24.0 | 10.9 | 4.0 | 20.8 | 20.2 | guide |  |
| 32 | Mark of the Chosen (17774) | 0.0 | 23.5 |  |  | 23.5 | 23.5 | 23.5 | 23.5 | 23.5 | top, guide |  |
| 34 | Mark of Tyranny (13966) | 15.8 |  |  |  | 15.8 | 20.6 | 11.8 | 23.3 | 10.6 | guide |  |
| 35 | Stormpike Insignia Rank 3 (17901) | 15.8 |  |  |  | 15.8 | 20.6 | 11.8 | 23.3 | 10.6 | unvalued: unmodelled use |  |
| 36 | Stormpike Insignia Rank 4 (17902) | 15.8 |  |  |  | 15.8 | 20.6 | 11.8 | 23.3 | 10.6 | unvalued: unmodelled use |  |
| 37 | Stormpike Insignia Rank 5 (17903) | 15.8 |  |  |  | 15.8 | 20.6 | 11.8 | 23.3 | 10.6 | unvalued: unmodelled use |  |
| 38 | Arena Grand Master (19024) | 15.8 |  |  |  | 15.8 | 20.6 | 11.8 | 23.3 | 10.6 | unvalued: unmodelled use |  |
| 40 | Talisman of Arathor (20071) | 19.3 |  |  |  | 19.3 | 20.6 | 18.2 | 22.7 | 22.9 | unvalued: unmodelled use |  |
| 41 | Darkmoon Card: Maelstrom (19289) | 0.0 | 22.1 |  |  | 22.1 | 22.1 | 22.1 | 22.1 | 22.1 | guide |  |
| 42 | Heart of Wyrmthalak (22321) | 4.0 | 14.4 |  |  | 18.4 | 18.0 | 13.4 | 20.6 | 13.4 | guide |  |
| 43 | Talisman of Arathor (21117) | 16.1 |  |  |  | 16.1 | 17.2 | 15.2 | 19.0 | 19.1 | unvalued: unmodelled use |  |
| 52 | Smoking Heart of the Mountain (11811) | 12.1 |  |  |  | 12.1 | 8.6 | 7.0 | 11.6 | 5.6 | guide |  |
| 55 | Hyper-Radiant Flame Reflector (18638) | 5.5 |  |  |  | 5.5 | 5.0 | -1.4 | 8.7 | -1.3 | unvalued: unmodelled use |  |
| 62 | Vigilance Charm (18370) | 6.3 |  |  |  | 6.3 | 5.4 | 4.9 | 6.4 | 6.1 | guide |  |
| 70 | Heart of Noxxion (17744) | 2.5 |  |  |  | 2.5 | 1.2 | 1.9 | 2.6 | 0.6 | unvalued: unmodelled use |  |
| 74 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 80 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 81 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 108 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 113 | Thunderbrew's Boot Flask (744) | -0.0 |  |  |  | -0.0 | -0.1 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 114 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.1 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |

## mainhand (57 of 887 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 17.1 | 203.9 |  |  | 221.1 | 217.5 | 218.9 | 224.2 | 220.8 | top, top two-hand, guide |  |
| 2 | Unyielding Maul (18531) | 98.5 |  |  |  | 98.5 | 101.4 | 89.1 | 120.2 | 91.4 | top, top two-hand, guide |  |
| 3 | Ancient Verdict (278991) | 93.7 |  |  |  | 93.7 | 94.7 | 83.0 | 109.8 | 90.1 | top, top two-hand |  |
| 4 | Sorlandris, Branch of a Thousand Shapes (278477) | 78.2 |  |  |  | 78.2 | 68.1 | 73.5 | 96.9 | 82.9 | top, top two-hand, current | yes |
| 5 | Worldspine Maul (278427) | 81.0 |  |  |  | 81.0 | 74.8 | 73.4 | 90.1 | 83.7 | top, top two-hand |  |
| 6 | Soulrip Staff (278229) | 81.1 |  |  |  | 81.1 | 67.5 | 72.7 | 88.7 | 74.6 | top, top two-hand |  |
| 7 | Ironbark Staff (20069) | 78.0 |  |  |  | 78.0 | 63.2 | 70.5 | 85.7 | 70.8 | top, top two-hand |  |
| 8 | Impervious Giant (11921) | 82.9 |  |  |  | 82.9 | 56.0 | 52.4 | 82.7 | 74.0 | top, top two-hand, guide |  |
| 9 | Stormwraith's Talon (278220) | 80.2 |  |  |  | 80.2 | 30.6 | 19.4 | 81.4 | 57.7 | top, top one-hand |  |
| 10 | Parallax (278671) | 67.7 |  |  |  | 67.7 | 54.5 | 59.6 | 58.6 | 77.8 | top, top two-hand |  |
| 11 | Fierce Mauler of the Champion (15266, suffix 990575) | 64.6 |  |  |  | 64.6 | 66.8 | 57.4 | 76.6 | 61.9 | top, top two-hand |  |
| 12 | Brutehammer of the Champion (15267, suffix 990575) | 64.6 |  |  |  | 64.6 | 66.8 | 57.4 | 76.6 | 61.9 | top, top two-hand |  |
| 13 | The Unstoppable Force (19323) | 68.1 |  |  |  | 68.1 | 53.7 | 61.9 | 71.2 | 60.1 | top, top two-hand, guide: unmodelled chance on hit |  |
| 14 | Gallowsbough (278664) | 66.7 |  |  |  | 66.7 | 57.2 | 59.1 | 71.1 | 61.9 | top, top two-hand |  |
| 15 | Lord Valthalak's Staff of Command (22335) | 67.8 |  |  |  | 67.8 | 50.8 | 35.4 | 69.6 | 66.9 | top, top two-hand |  |
| 16 | Headmaster's Charge (13937) | 52.7 | 2.8 |  |  | 55.5 | 56.7 | 50.6 | 67.1 | 63.5 | top |  |
| 17 | Painbringer of the Champion (15265, suffix 990546) | 56.5 |  |  |  | 56.5 | 58.4 | 50.2 | 66.9 | 54.6 | top, top two-hand |  |
| 17 | Painbringer of the Monkey (15265, suffix 632) | 51.4 |  |  |  | 51.4 | 46.0 | 50.4 | 66.3 | 56.6 | top |  |
| 18 | Magus Long Staff of the Monkey (15276, suffix 632) | 51.4 |  |  |  | 51.4 | 46.0 | 50.4 | 66.3 | 56.6 | top |  |
| 19 | Solstice Staff of the Beast (15278, suffix 990542) | 51.2 |  |  |  | 51.2 | 47.8 | 48.6 | 63.2 | 56.8 | top |  |
| 19 | Solstice Staff of the Monkey (15278, suffix 632) | 51.4 |  |  |  | 51.4 | 46.0 | 50.4 | 66.3 | 56.6 | top |  |
| 20 | Backbreaker of the Champion (15264, suffix 990516) | 54.9 |  |  |  | 54.9 | 56.7 | 48.7 | 65.0 | 52.7 | top |  |
| 21 | Abysswalker Greathammer (280206) | 57.2 | -1.8 |  |  | 55.4 | 55.7 | 49.2 | 62.9 | 62.5 | top |  |
| 22 | Greenhammer (279261) | 59.1 |  |  |  | 59.1 | 39.1 | 31.0 | 62.6 | 57.5 | top, top one-hand, guide |  |
| 23 | Hammer of Thundering Hooves (280018) | 57.2 |  |  |  | 57.2 | 49.5 | 51.1 | 61.3 | 55.5 | top |  |
| 24 | Hand of the Zealous (276397) | 55.0 |  |  |  | 55.0 | 48.7 | 49.1 | 61.1 | 53.6 | top |  |
| 25 | Secare'alas, Edge of Shattering Skies (278461) | 49.8 | 9.6 |  |  | 59.4 | 37.1 | 23.3 | 55.7 | 55.0 | top, top one-hand |  |
| 28 | Enchanted Battlehammer (12776) | 57.5 |  |  |  | 57.5 | 22.0 | 3.1 | 49.2 | 47.3 | top |  |
| 32 | Dream's Divide (279513) | 51.2 |  |  |  | 51.2 | 32.8 | 20.5 | 52.1 | 47.9 | top one-hand |  |
| 35 | Ironfoe (11684) | 0.0 | 48.8 |  |  | 48.8 | 48.8 | 48.8 | 48.8 | 48.8 | top one-hand, top |  |
| 37 | Mastersmith's Hammer (18048) | 47.9 |  |  |  | 47.9 | 29.7 | 18.2 | 48.4 | 44.9 | top one-hand |  |
| 40 | Bandalar's Grasp (278209) | 45.8 |  |  |  | 45.8 | 24.8 | 13.1 | 45.7 | 40.7 | top one-hand |  |
| 45 | Spire of the Stoneshaper (12532) | 37.0 |  |  |  | 37.0 | 37.9 | 32.3 | 43.2 | 41.3 | unvalued: unmodelled use |  |
| 51 | Sageclaw (20070) | 35.4 |  |  |  | 35.4 | 27.0 | 31.4 | 40.4 | 30.8 | top one-hand |  |
| 54 | Edge of Obsession (278670) | 29.5 |  |  |  | 29.5 | 24.1 | 29.3 | 39.4 | 31.4 | top one-hand |  |
| 55 | Scarlet Kris (5267) | 30.3 |  |  |  | 30.3 | 27.1 | 29.6 | 39.0 | 33.3 | top one-hand |  |
| 58 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 30.4 |  |  |  | 30.4 | 31.4 | 26.9 | 36.1 | 28.7 | top one-hand |  |
| 59 | Shadowblade (2163) | 35.5 | 0.6 |  |  | 36.0 | 16.1 | 9.0 | 34.4 | 30.9 | top one-hand |  |
| 61 | Sentinel's Blade (19546) | 26.4 |  |  |  | 26.4 | 21.4 | 26.4 | 35.5 | 28.0 | top one-hand |  |
| 62 | Bagh Nakh (250618) | 26.4 |  |  |  | 26.4 | 21.4 | 26.4 | 35.5 | 28.0 | top one-hand |  |
| 64 | Tunnelweb Pincer (280085) | 29.1 |  |  |  | 29.1 | 23.8 | 28.1 | 35.1 | 28.8 | top one-hand |  |
| 68 | Dire Nail of the Monkey (10828, suffix 604) | 28.9 |  |  |  | 28.9 | 24.9 | 26.9 | 34.0 | 29.3 | top one-hand |  |
| 70 | Might of Hakkar (10838) | 31.9 |  |  |  | 31.9 | 24.2 | 17.3 | 32.8 | 32.6 | top one-hand |  |
| 72 | Timeworn Mace (18376) | 27.9 |  |  |  | 27.9 | 28.3 | 25.6 | 32.4 | 31.9 | top one-hand |  |
| 119 | Fist of Stone (17733) | 17.7 |  |  |  | 17.7 | 18.9 | 16.7 | 20.8 | 21.0 | unvalued: unmodelled chance on hit |  |
| 157 | Enchanted Azsharite Felbane Staff (10698) | 11.6 |  |  |  | 11.6 | 9.9 | 9.0 | 11.9 | 11.4 | unvalued: unmodelled use |  |
| 160 | Fist of the Damned (10804) | 8.5 |  |  |  | 8.5 | 8.8 | 7.2 | 10.6 | 5.6 | unvalued: unmodelled chance on hit |  |
| 162 | Hammer of the Titans (12796) | 9.4 |  |  |  | 9.4 | 8.1 | 7.3 | 9.6 | 9.2 | unvalued: unmodelled chance on hit |  |
| 185 | Fist of Stone (17943) | 4.6 |  |  |  | 4.6 | 4.5 | 4.4 | 5.6 | 5.3 | unvalued: unmodelled chance on hit |  |
| 187 | Enchanted Azsharite Felbane Dagger (10697) | 5.2 |  |  |  | 5.2 | 4.5 | 4.1 | 5.3 | 5.1 | unvalued: unmodelled use |  |
| 209 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 211 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 212 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 213 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 214 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 217 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 222 | Eskhandar's Right Claw (18203) | 0.0 | -9.7 |  | 3.1 | -6.5 | -6.5 | -6.5 | -6.5 | -6.5 | set partner |  |

## offhand (30 of 726 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skull of Burning Shadows (13524) | 43.6 |  |  |  | 43.6 | 21.9 | 9.7 | 38.2 | 30.7 | top |  |
| 2 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 33.3 |  |  |  | 33.3 | 29.8 | 32.6 | 42.9 | 36.6 | top |  |
| 3 | Master's Rod of the Monkey (15942, suffix 614) | 33.3 |  |  |  | 33.3 | 29.8 | 32.6 | 42.9 | 36.6 | top |  |
| 4 | Eternal Rod of the Monkey (15989, suffix 614) | 33.3 |  |  |  | 33.3 | 29.8 | 32.6 | 42.9 | 36.6 | top |  |
| 5 | Elegant Scepter of the Monkey (15940, suffix 611) | 30.3 |  |  |  | 30.3 | 27.1 | 29.6 | 39.0 | 33.3 | top |  |
| 6 | Bonecaster's Star of the Monkey (15986, suffix 611) | 30.3 |  |  |  | 30.3 | 27.1 | 29.6 | 39.0 | 33.3 | top |  |
| 7 | Astral Orb of the Monkey (15987, suffix 611) | 30.3 |  |  |  | 30.3 | 27.1 | 29.6 | 39.0 | 33.3 | top |  |
| 8 | Resplendent Orb of the Monkey (15988, suffix 611) | 30.3 |  |  |  | 30.3 | 27.1 | 29.6 | 39.0 | 33.3 | top |  |
| 9 | Tome of Knowledge (13385) | 30.0 |  |  |  | 30.0 | 26.7 | 27.7 | 36.3 | 31.9 | top |  |
| 10 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 27.2 |  |  |  | 27.2 | 24.3 | 26.7 | 35.1 | 30.0 | top |  |
| 11 | Duskwoven Branch of the Monkey (15936, suffix 608) | 27.2 |  |  |  | 27.2 | 24.3 | 26.7 | 35.1 | 30.0 | top |  |
| 12 | Mystical Orb of the Monkey (15938, suffix 608) | 27.2 |  |  |  | 27.2 | 24.3 | 26.7 | 35.1 | 30.0 | top |  |
| 13 | Councillor's Scepter of the Monkey (15939, suffix 608) | 27.2 |  |  |  | 27.2 | 24.3 | 26.7 | 35.1 | 30.0 | top |  |
| 14 | Opulent Scepter of the Monkey (15984, suffix 608) | 27.2 |  |  |  | 27.2 | 24.3 | 26.7 | 35.1 | 30.0 | top |  |
| 15 | Arachnidian Branch of the Monkey (15985, suffix 608) | 27.2 |  |  |  | 27.2 | 24.3 | 26.7 | 35.1 | 30.0 | top |  |
| 16 | Insurgent's Manifesto (271932) | 28.4 |  |  |  | 28.4 | 30.1 | 26.1 | 32.9 | 33.1 | top |  |
| 17 | Gossamer Rod of the Monkey (7557, suffix 605) | 24.2 |  |  |  | 24.2 | 21.6 | 23.7 | 31.2 | 26.7 | top |  |
| 18 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 24.2 |  |  |  | 24.2 | 21.6 | 23.7 | 31.2 | 26.7 | top |  |
| 19 | Gaea's Scepter of the Monkey (15983, suffix 605) | 24.2 |  |  |  | 24.2 | 21.6 | 23.7 | 31.2 | 26.7 | top |  |
| 20 | Scepter of Interminable Focus (22329) | 29.6 |  |  |  | 29.6 | 13.5 | 14.4 | 25.6 | 20.2 | top |  |
| 21 | Despair's End (278405) | 25.9 |  |  |  | 25.9 | 27.4 | 23.3 | 29.4 | 29.6 | top |  |
| 22 | Brightly Glowing Stone (18523) | 23.0 |  |  |  | 23.0 | 24.3 | 21.5 | 27.4 | 27.1 | top |  |
| 23 | Insurgent's Manifesto (271933) | 23.4 |  |  |  | 23.4 | 24.8 | 21.5 | 27.0 | 27.2 | top |  |
| 24 | Faintly Glowing Orb (279912) | 21.5 |  |  |  | 21.5 | 22.6 | 20.0 | 25.5 | 25.2 | top |  |
| 25 | Cloud Stone (17737) | 25.2 |  |  |  | 25.2 | 11.0 | 2.5 | 23.0 | 21.0 | top |  |
| 31 | Furbolg Medicine Pouch (16768) | 16.1 |  |  |  | 16.1 | 17.2 | 15.2 | 19.0 | 19.1 | unvalued: unmodelled use |  |
| 34 | Ancient Cornerstone Grimoire (17067) | 15.2 |  |  |  | 15.2 | 15.7 | 12.9 | 16.9 | 16.7 | unvalued: unmodelled use |  |
| 36 | Book of the Dead (13353) | 14.3 |  |  |  | 14.3 | 15.2 | 12.4 | 15.1 | 15.9 | unvalued: unmodelled use |  |
| 65 | Testament of Hope (13315) | 0.3 |  |  |  | 0.3 | 0.1 | 0.1 | 0.5 | 0.2 | unvalued: unmodelled use |  |
| 73 | Lapidis Tankard of Tidesippe (4696) | -20.8 |  |  |  | -20.8 | -14.4 | -21.6 | -30.1 | -21.1 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 6.6 |  |  | 6.6 | 6.6 | 6.6 | 6.6 | 6.6 | top, guide |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 4.1 |  |  | 4.1 | 4.1 | 4.1 | 4.1 | 4.1 | top, guide |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, current | yes |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of the Wild Court (278460) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 11 | Idol of Primal Attraction (278969) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 12 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

