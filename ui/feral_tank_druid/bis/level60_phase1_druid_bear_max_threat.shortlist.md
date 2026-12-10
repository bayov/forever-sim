# Shortlist: druid_bear_max_threat

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `46f9e3a09b37af42fab1`, in 1m33s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.8% (below 8% hit), Defense 329.0 (below 440 Defense).

Final set: hit 8.1% (above 8% hit), Defense 328.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 70.5021, Crit 50.1828, Hit 8.4847, Dodge 5.8350, Strength 3.9838, Agility 3.2583
- below 8% hit: Hit 92.9022, Expertise 72.1926, Crit 48.3171, Dodge 9.0190, Strength 3.7814, Agility 3.3190
- above 8% hit: Expertise 71.5536, Crit 50.4057, Dodge 4.6847, Strength 3.9908, Agility 3.2001, Hit 2.6395
- below 440 Defense: Expertise 70.6820, Crit 52.5996, Hit 6.5442, Dodge 6.1281, Strength 3.9760, Agility 3.4210
- above 440 Defense: Expertise 69.1907, Crit 52.8059, Dodge 8.8785, Hit 7.2503, Strength 3.9731, Agility 3.4660

## head (36 of 1248 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 112.8 |  |  |  | 112.8 | 284.3 | 100.7 | 104.0 | 103.2 | top, guide |  |
| 2 | Scarlet Executioner's Guise (284086) | 139.2 |  |  |  | 139.2 | 261.5 | 130.5 | 128.4 | 127.7 | top |  |
| 3 | Mask of Festering Madness (278237) | 151.8 |  |  |  | 151.8 | 257.6 | 143.3 | 143.7 | 143.0 | top |  |
| 4 | Feralheart Cap (226792) | 218.1 |  |  | 14.5 | 232.6 | 230.6 | 232.0 | 228.4 | 226.6 | top |  |
| 5 | Eye of Rend (12587) | 185.0 |  |  |  | 185.0 | 223.7 | 182.6 | 178.6 | 176.9 | top |  |
| 6 | Roostkeeper's Visage (278273) | 217.7 |  |  |  | 217.7 | 223.3 | 218.0 | 208.1 | 203.3 | top, current | yes |
| 7 | Outlaw's Collar (279253) | 204.9 |  |  |  | 204.9 | 207.1 | 204.1 | 201.1 | 199.3 | top, guide |  |
| 8 | Grovekeeper Antlers (280992) | 182.3 |  |  | 16.5 | 198.8 | 198.1 | 198.2 | 191.2 | 188.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Mask of the Dreadmother (278936) | 188.6 |  |  |  | 188.6 | 193.5 | 187.0 | 181.4 | 178.5 | top |  |
| 10 | Feralheart Faceguard (226801) | 173.3 |  |  | 14.5 | 187.8 | 190.6 | 186.9 | 178.9 | 175.8 | top, guide |  |
| 11 | Warbear Helm (252485) | 178.4 |  |  |  | 178.4 | 179.5 | 177.9 | 170.0 | 167.5 | top, guide |  |
| 12 | Tattered Leather Hood (18698) | 90.6 |  |  |  | 90.6 | 178.6 | 84.3 | 81.5 | 80.2 | top, guide |  |
| 13 | Grovekeeper Headdress (280986) | 143.3 |  |  | 21.1 | 164.4 | 172.0 | 162.3 | 155.5 | 155.1 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 14 | Defias Enforcer's Mask (287019) | 169.9 |  |  |  | 169.9 | 171.3 | 171.1 | 161.9 | 158.1 | top, guide: set not in the sim |  |
| 15 | Supreme Crown of the Tiger (15439, suffix 723) | 166.7 |  |  |  | 166.7 | 164.6 | 165.6 | 162.5 | 161.7 | top |  |
| 16 | Grovekeeper Cowl (280998) | 68.6 |  |  | 7.1 | 75.8 | 162.8 | 70.1 | 63.9 | 61.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 17 | Ragefury Eyepatch (11735) | 161.7 |  |  |  | 161.7 | 158.3 | 162.2 | 158.7 | 157.1 | top |  |
| 18 | Shadowcraft Cap (16707) | 136.7 |  |  | 20.1 | 156.7 | 159.3 | 155.7 | 150.9 | 149.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Adventurer's Bandana of the Tiger (10261, suffix 720) | 159.0 |  |  |  | 159.0 | 157.0 | 158.0 | 154.7 | 154.0 | top |  |
| 20 | Mighty Helmet of the Tiger (10150, suffix 720) | 158.8 |  |  |  | 158.8 | 156.8 | 157.8 | 154.6 | 153.8 | top |  |
| 21 | Grand Crown of the Tiger (15193, suffix 720) | 158.8 |  |  |  | 158.8 | 156.8 | 157.8 | 154.6 | 153.8 | top |  |
| 22 | Nightshade Helmet of the Tiger (10226, suffix 720) | 158.4 |  |  |  | 158.4 | 156.3 | 157.3 | 154.2 | 153.5 | top |  |
| 23 | Blue Suede Hat (252482) | 153.7 |  |  |  | 153.7 | 152.5 | 152.9 | 148.8 | 147.7 | top |  |
| 24 | Peerless Headband of the Tiger (15430, suffix 717) | 150.7 |  |  |  | 150.7 | 148.8 | 149.7 | 146.5 | 145.7 | top |  |
| 25 | Ghostshroud (11925) | 145.9 |  |  |  | 145.9 | 147.3 | 144.9 | 140.5 | 139.1 | top |  |
| 39 | Feralheart Cowl (226773) | 103.5 |  |  | 14.5 | 118.0 | 117.7 | 118.4 | 111.5 | 109.1 | set partner |  |
| 43 | Feralheart Headdress (226786) | 100.2 |  |  | 14.5 | 114.8 | 114.9 | 115.1 | 108.2 | 105.8 | set partner |  |
| 47 | Bone Ring Helm (14539) | 100.4 |  |  |  | 100.4 | 104.9 | 99.9 | 92.1 | 89.2 | guide |  |
| 55 | Wildheart Cowl (16720) | 65.4 |  |  | 21.7 | 87.1 | 87.4 | 87.2 | 79.1 | 76.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Stormrage Cover (16900) | 58.3 |  |  |  | 58.3 | 61.2 | 58.3 | 47.5 | 44.1 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Grovekeeper Cover (280977) | 55.4 |  |  | 0.6 | 55.9 | 58.4 | 56.1 | 46.2 | 43.4 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 88 | Dreadmist Mask (16698) | 32.9 |  |  | 3.2 | 36.2 | 37.7 | 36.3 | 31.7 | 29.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Devout Crown (16693) | 29.4 |  |  | 3.2 | 32.6 | 34.2 | 32.8 | 28.3 | 26.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Magister's Crown (16686) | 28.5 |  |  | 3.2 | 31.8 | 32.9 | 31.9 | 27.7 | 26.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Twilight Cultist Cowl (20408) | 13.9 |  |  |  | 13.9 | 14.2 | 13.8 | 10.5 | 9.7 | unvalued: set not in the sim |  |
| 130 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (33 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 92.3 |  |  |  | 92.3 | 176.2 | 86.3 | 92.5 | 93.8 | top |  |
| 2 | Gorget of Remorse (278475) | 114.0 |  |  |  | 114.0 | 155.1 | 111.8 | 112.1 | 111.2 | top |  |
| 3 | Skywarden Pendant (278298) | 59.2 |  |  |  | 59.2 | 145.4 | 52.7 | 58.7 | 59.6 | top |  |
| 4 | Beads of Ogre Might (22150) | 58.6 |  |  |  | 58.6 | 141.5 | 52.9 | 56.1 | 56.5 | top, guide |  |
| 5 | Great Bear's Mark (278323) | 135.5 |  |  |  | 135.5 | 138.6 | 136.3 | 135.2 | 132.9 | top, current | yes |
| 6 | Horn of Ve'han (275736) | 24.1 |  |  |  | 24.1 | 137.1 | 16.1 | 21.5 | 21.8 | top, guide |  |
| 7 | Star of Mystaria (12103) | 17.1 |  |  |  | 17.1 | 127.6 | 9.6 | 14.3 | 14.8 | top |  |
| 8 | Pendant of Celerity (22340) | 41.1 |  |  |  | 41.1 | 126.1 | 34.6 | 40.8 | 41.9 | top |  |
| 9 | Sentimental Locket (276740) | 36.4 |  |  |  | 36.4 | 119.4 | 30.6 | 34.4 | 35.1 | top |  |
| 10 | Seed of Unreason (278271) | 116.4 |  |  |  | 116.4 | 111.2 | 116.8 | 118.7 | 118.9 | top |  |
| 11 | Amulet of the Darkmoon (19491) | 110.1 |  |  |  | 110.1 | 110.2 | 109.1 | 112.4 | 112.9 | top, guide |  |
| 12 | Riptide Pendant (278933) | 110.3 |  |  |  | 110.3 | 106.8 | 110.7 | 112.0 | 111.7 | top |  |
| 13 | Everstaring Abomination Eye (284097) | 19.2 |  |  |  | 19.2 | 105.0 | 13.5 | 16.4 | 16.6 | top |  |
| 14 | Nacreous Shell Necklace (22403) | 17.1 |  |  |  | 17.1 | 102.1 | 11.4 | 14.9 | 15.2 | top |  |
| 15 | Mark of Fordring (15411) | 98.1 |  |  |  | 98.1 | 93.8 | 98.4 | 100.5 | 100.6 | top |  |
| 16 | Eskhandar's Collar (18205) | 67.7 |  |  | 17.5 | 85.2 | 87.9 | 84.4 | 87.0 | 89.4 | top |  |
| 17 | Prismatic Pendant of the Tiger (12048, suffix 698) | 76.4 |  |  |  | 76.4 | 74.8 | 75.9 | 77.9 | 78.4 | top |  |
| 18 | Vermilion Necklace of the Tiger (12027, suffix 696) | 72.4 |  |  |  | 72.4 | 71.0 | 71.9 | 74.0 | 74.4 | top |  |
| 19 | Granite Necklace of the Tiger (12036, suffix 696) | 72.4 |  |  |  | 72.4 | 71.0 | 71.9 | 74.0 | 74.4 | top |  |
| 20 | Artifact Seeker's Pendant (277202) | 73.6 |  |  |  | 73.6 | 73.7 | 73.3 | 73.9 | 73.7 | top |  |
| 21 | Jungle Necklace of the Tiger (12046, suffix 695) | 69.2 |  |  |  | 69.2 | 67.7 | 68.7 | 70.5 | 70.9 | top |  |
| 22 | Selenium Chain of the Tiger (12025, suffix 693) | 65.2 |  |  |  | 65.2 | 63.9 | 64.7 | 66.6 | 67.0 | top |  |
| 23 | Quicksilver Pendant of the Tiger (12026, suffix 693) | 65.2 |  |  |  | 65.2 | 63.9 | 64.7 | 66.6 | 67.0 | top |  |
| 24 | Marble Necklace of the Tiger (12034, suffix 693) | 65.2 |  |  |  | 65.2 | 63.9 | 64.7 | 66.6 | 67.0 | top |  |
| 25 | Obsidian Pendant of the Tiger (12035, suffix 693) | 65.2 |  |  |  | 65.2 | 63.9 | 64.7 | 66.6 | 67.0 | top |  |
| 26 | Swamp Pendant of the Tiger (12045, suffix 693) | 65.2 |  |  |  | 65.2 | 63.9 | 64.7 | 66.6 | 67.0 | top |  |
| 27 | Imperial Jewel (11933) | 65.7 |  |  |  | 65.7 | 63.5 | 65.9 | 65.0 | 64.7 | top |  |
| 28 | Shockseed Amulet (278546) | 63.5 |  |  |  | 63.5 | 63.0 | 63.9 | 65.1 | 64.7 | top |  |
| 29 | Will of the Martyr (17044) | 63.7 |  |  |  | 63.7 | 61.9 | 63.9 | 62.9 | 62.5 | top |  |
| 35 | Evil Eye Pendant (18381) | 55.5 |  |  |  | 55.5 | 59.6 | 53.9 | 58.8 | 59.1 | guide |  |
| 44 | Talisman of Evasion (13177) | 37.6 |  |  |  | 37.6 | 44.0 | 35.3 | 39.9 | 42.7 | guide |  |
| 54 | Medallion of Grand Marshal Morris (13091) | 15.3 |  |  |  | 15.3 | 20.5 | 14.3 | 16.0 | 15.3 | guide |  |
| 75 | Lei of Lilies (1315) | 8.1 |  |  |  | 8.1 | 9.1 | 8.2 | 7.4 | 7.0 | unvalued: unmodelled use |  |

## shoulder (38 of 1108 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Truestrike Shoulders (12927) | 93.8 |  |  |  | 93.8 | 219.7 | 85.1 | 83.1 | 82.2 | top, guide |  |
| 2 | Spaulders of Lost Paths (278421) | 119.0 |  |  |  | 119.0 | 209.9 | 111.0 | 111.1 | 113.1 | top |  |
| 3 | Twin Fang Mantle (278660) | 161.9 |  |  |  | 161.9 | 204.1 | 158.3 | 154.0 | 152.3 | top, current | yes |
| 4 | Highlander's Leather Shoulders (20059) | 166.9 |  |  | 18.1 | 185.0 | 186.0 | 183.8 | 177.2 | 175.0 | top |  |
| 5 | Wyrmhide Spaulders (12082) | 59.8 |  |  |  | 59.8 | 185.7 | 51.0 | 50.7 | 50.4 | top |  |
| 6 | Theramore Pauldrons (271955) | 180.8 |  |  |  | 180.8 | 182.4 | 179.5 | 178.8 | 178.0 | top |  |
| 7 | Grovekeeper Spaulders (280987) | 145.3 |  |  | 21.1 | 166.5 | 170.8 | 165.3 | 159.1 | 156.5 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 8 | Death's Clutch (14503) | 115.3 |  |  |  | 115.3 | 166.1 | 111.3 | 108.0 | 106.8 | top |  |
| 9 | Grovekeeper Mantle (280993) | 143.1 |  |  | 16.5 | 159.6 | 159.6 | 159.3 | 151.8 | 149.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Feralheart Spaulders (226778) | 53.4 |  |  | 14.5 | 67.9 | 153.6 | 62.1 | 58.0 | 56.5 | top |  |
| 11 | Feralheart Epaulets (226790) | 137.3 |  |  | 14.5 | 151.8 | 151.1 | 151.4 | 146.6 | 144.9 | top |  |
| 12 | Highlander's Lizardhide Shoulders (20060) | 147.9 |  |  | 1.9 | 149.8 | 150.5 | 149.0 | 141.3 | 138.6 | top |  |
| 13 | Shadowcraft Spaulders (16708) | 108.9 |  |  | 20.1 | 129.0 | 148.6 | 126.5 | 124.6 | 123.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Feralheart Pauldrons (226798) | 126.4 |  |  | 14.5 | 140.9 | 143.8 | 140.0 | 133.4 | 131.0 | top, guide |  |
| 15 | Grovekeeper Spaulders (273898) | 133.3 |  |  |  | 133.3 | 137.1 | 132.3 | 126.3 | 123.9 | top, guide |  |
| 16 | Auroral Epaulets (278607) | 49.2 |  |  |  | 49.2 | 133.7 | 43.4 | 39.5 | 38.2 | top |  |
| 17 | Golden Mantle of the Dawn (19058) | 132.8 |  |  |  | 132.8 | 133.3 | 132.3 | 126.1 | 124.2 | top |  |
| 18 | Dark Warder's Pauldrons (22241) | 132.0 |  |  |  | 132.0 | 132.0 | 131.0 | 127.5 | 126.5 | top |  |
| 19 | Grovekeeper Mantle (273890) | 131.9 |  |  |  | 131.9 | 131.8 | 131.6 | 124.6 | 122.5 | top |  |
| 20 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 127.9 |  |  |  | 127.9 | 126.4 | 127.0 | 123.5 | 122.7 | top |  |
| 21 | Supreme Shoulders of the Tiger (15441, suffix 708) | 127.9 |  |  |  | 127.9 | 126.4 | 127.0 | 123.5 | 122.7 | top |  |
| 22 | Dreamless Sky Epaulets (278441) | 42.2 |  |  |  | 42.2 | 127.8 | 36.5 | 35.6 | 34.6 | top |  |
| 23 | Flamescarred Shoulders (18374) | 124.4 |  |  |  | 124.4 | 124.4 | 123.6 | 117.5 | 116.4 | top |  |
| 24 | Mighty Spaulders of the Tiger (10153, suffix 705) | 120.4 |  |  |  | 120.4 | 119.0 | 119.6 | 115.9 | 115.1 | top |  |
| 25 | Nightshade Spaulders of the Tiger (10228, suffix 705) | 119.5 |  |  |  | 119.5 | 118.1 | 118.8 | 115.3 | 114.4 | top |  |
| 26 | Grand Shoulders of the Tiger (15693, suffix 705) | 119.3 |  |  |  | 119.3 | 117.9 | 118.5 | 115.1 | 114.3 | top |  |
| 27 | Peerless Shoulders of the Tiger (15432, suffix 705) | 119.1 |  |  |  | 119.1 | 117.7 | 118.3 | 114.9 | 114.1 | top |  |
| 29 | Defias Enforcer's Shoulderpads (276741) | 113.0 |  |  |  | 113.0 | 111.2 | 113.2 | 106.9 | 105.1 | unvalued: set not in the sim |  |
| 36 | Stormshroud Shoulders (15058) | 93.8 |  |  | 8.4 | 102.3 | 105.3 | 101.3 | 97.3 | 98.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 43 | Atal'ai Spaulders of Agility (10783, suffix 362) | 94.5 |  |  |  | 94.5 | 96.5 | 93.1 | 90.6 | 89.7 | guide |  |
| 58 | Grovekeeper Shoulderpads (280999) | 53.9 |  |  | 7.1 | 61.1 | 63.0 | 61.2 | 52.0 | 49.6 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 59 | Wildheart Spaulders (16718) | 38.2 |  |  | 21.7 | 59.9 | 61.2 | 59.9 | 52.7 | 50.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Feralheart Mantle (226785) | 42.4 |  |  | 14.5 | 56.9 | 58.6 | 57.0 | 48.9 | 46.6 | set partner |  |
| 74 | Grovekeeper Pauldrons (280976) | 48.8 |  |  | 0.6 | 49.3 | 51.4 | 49.4 | 40.4 | 37.9 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 87 | Dreadmist Mantle (16701) | 29.5 |  |  | 3.2 | 32.8 | 34.2 | 32.9 | 28.6 | 27.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Magister's Mantle (16689) | 22.4 |  |  | 3.2 | 25.7 | 26.4 | 25.7 | 22.1 | 20.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Devout Mantle (16695) | 19.5 |  |  | 3.2 | 22.7 | 23.4 | 22.7 | 19.3 | 18.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Twilight Cultist Mantle (20406) | 12.8 |  |  |  | 12.8 | 13.0 | 12.7 | 9.6 | 8.9 | unvalued: set not in the sim |  |

## back (33 of 1471 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Unerring (278412) | 112.1 |  |  |  | 112.1 | 195.3 | 106.0 | 107.6 | 107.6 | top, current | yes |
| 2 | Eskhandar's Pelt (18204) | 82.2 |  |  | 17.5 | 99.7 | 184.0 | 94.2 | 96.5 | 96.2 | top |  |
| 3 | Howler's Furs (272414) | 77.0 |  |  |  | 77.0 | 159.7 | 71.2 | 71.9 | 71.7 | top, guide |  |
| 4 | Cloak of the Verdant Conclave (278446) | 140.5 |  |  |  | 140.5 | 145.1 | 141.0 | 137.7 | 134.7 | top |  |
| 5 | Omenfur Pelt (278962) | 87.3 |  |  |  | 87.3 | 132.4 | 83.4 | 85.4 | 85.4 | top |  |
| 6 | Astral Veil (278539) | 34.0 |  |  |  | 34.0 | 127.7 | 27.7 | 28.7 | 28.3 | top |  |
| 7 | Stalwart Cloak (272415) | 34.7 |  |  |  | 34.7 | 121.0 | 28.8 | 28.3 | 27.5 | top, guide |  |
| 8 | Decayer's Drape (278270) | 30.8 |  |  |  | 30.8 | 116.2 | 25.0 | 25.2 | 25.2 | top |  |
| 9 | Arcanoweave Cloak (272411) | 23.3 |  |  |  | 23.3 | 107.6 | 17.5 | 19.0 | 19.1 | top |  |
| 10 | Cloak of Flames (3475) | 22.4 |  |  |  | 22.4 | 107.1 | 16.5 | 17.1 | 17.5 | top |  |
| 11 | Drape of the Black Thorn (278215) | 102.1 |  |  |  | 102.1 | 100.9 | 102.4 | 100.5 | 99.4 | top |  |
| 12 | Phantom Commander Cloak (278259) | 101.2 |  |  |  | 101.2 | 101.8 | 99.9 | 102.0 | 102.4 | top |  |
| 13 | Shroud of Bygone Thrones (278514) | 101.3 |  |  |  | 101.3 | 101.2 | 100.8 | 99.7 | 98.9 | top |  |
| 14 | Cloak of the Honor Guard (20073) | 99.2 |  |  |  | 99.2 | 97.6 | 99.1 | 96.4 | 95.6 | top |  |
| 15 | Cape of the Black Baron (13340) | 95.7 |  |  |  | 95.7 | 94.9 | 94.8 | 95.6 | 95.7 | top |  |
| 16 | Windserpent Scaled Cloak (284866) | 44.1 |  |  |  | 44.1 | 87.1 | 40.6 | 43.0 | 43.4 | top |  |
| 17 | Shroud of Domination (22337) | 84.3 |  |  |  | 84.3 | 81.9 | 84.5 | 81.2 | 80.3 | top |  |
| 18 | Shifting Cloak (18511) | 78.5 |  |  |  | 78.5 | 83.7 | 76.4 | 78.4 | 81.0 | top |  |
| 19 | Pale Moon Cloak (18734) | 58.1 |  |  |  | 58.1 | 83.0 | 56.5 | 54.3 | 53.5 | top |  |
| 20 | Master's Cloak of the Tiger (10249, suffix 696) | 81.0 |  |  |  | 81.0 | 79.8 | 80.5 | 80.4 | 80.4 | top |  |
| 21 | Adventurer's Cape of the Tiger (10258, suffix 696) | 81.0 |  |  |  | 81.0 | 79.8 | 80.5 | 80.4 | 80.4 | top |  |
| 22 | Masterwork Cape of the Tiger (10267, suffix 696) | 81.0 |  |  |  | 81.0 | 79.8 | 80.5 | 80.4 | 80.4 | top |  |
| 23 | Supreme Cape of the Tiger (15437, suffix 696) | 81.0 |  |  |  | 81.0 | 79.8 | 80.5 | 80.4 | 80.4 | top |  |
| 24 | Stoneskin Gargoyle Cape (13397) | 78.1 |  |  |  | 78.1 | 78.9 | 77.7 | 75.4 | 74.4 | top, guide |  |
| 25 | Blackveil Cape (11626) | 77.8 |  |  |  | 77.8 | 77.6 | 77.0 | 78.0 | 78.2 | top |  |
| 26 | Fel Cape (279269) | 74.6 |  |  |  | 74.6 | 74.5 | 74.9 | 73.2 | 72.2 | top |  |
| 27 | Chromatic Cloak (18509) | 74.1 |  |  |  | 74.1 | 73.5 | 74.3 | 72.2 | 71.9 | top |  |
| 28 | High Councillor's Cloak of the Tiger (10138, suffix 693) | 73.6 |  |  |  | 73.6 | 72.4 | 73.1 | 72.9 | 72.8 | top |  |
| 30 | Mercurial Cloak of the Tiger (10159, suffix 693) | 73.6 |  |  |  | 73.6 | 72.4 | 73.1 | 72.9 | 72.8 | top |  |
| 31 | Eternal Cloak of the Tiger (14331, suffix 693) | 73.6 |  |  |  | 73.6 | 72.4 | 73.1 | 72.9 | 72.8 | top |  |
| 48 | Horseman's Unyielding Shroud (284100) | 70.4 |  |  |  | 70.4 | 69.3 | 70.5 | 67.0 | 65.9 | unvalued: set not in the sim |  |
| 86 | Redoubt Cloak (18495) | 29.1 |  |  |  | 29.1 | 33.9 | 28.5 | 26.4 | 25.0 | guide |  |
| 91 | Cloak of Warding (18413) | 23.7 |  |  |  | 23.7 | 26.9 | 22.9 | 19.8 | 18.2 | guide |  |

## chest (34 of 1835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 171.9 |  |  |  | 171.9 | 343.5 | 158.2 | 162.4 | 163.1 | top, current | yes |
| 2 | Breastplate of Bloodthirst (12757) | 229.3 |  |  |  | 229.3 | 314.8 | 221.9 | 220.3 | 219.2 | top |  |
| 3 | Dawn Armor (252483) | 220.5 |  |  |  | 220.5 | 306.0 | 212.6 | 216.8 | 217.1 | top |  |
| 4 | Timbermaw Tunic (252484) | 281.6 |  |  |  | 281.6 | 274.8 | 280.8 | 276.4 | 275.1 | top, guide |  |
| 5 | Vest of the Lightless Sky (278509) | 263.1 |  |  |  | 263.1 | 260.8 | 262.5 | 256.0 | 253.7 | top |  |
| 6 | Tunic of the Restless (278449) | 168.1 |  |  |  | 168.1 | 257.3 | 160.5 | 158.8 | 157.6 | top |  |
| 7 | Feralheart Tunic (226795) | 218.3 |  |  | 14.5 | 232.8 | 231.1 | 232.3 | 226.5 | 224.3 | top |  |
| 8 | Shadowcraft Tunic (16721) | 141.0 |  |  | 20.1 | 161.1 | 232.2 | 154.8 | 153.3 | 152.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Grovekeeper Leathers (280994) | 202.6 |  |  | 16.5 | 219.1 | 219.4 | 218.1 | 210.3 | 207.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Feralheart Armor (226804) | 187.1 |  |  | 14.5 | 201.7 | 205.2 | 200.4 | 190.5 | 186.9 | top, guide |  |
| 11 | Robes of Dark Summons (280057) | 51.1 |  |  |  | 51.1 | 204.3 | 40.7 | 42.0 | 41.8 | top |  |
| 12 | Grovekeeper Armor (280988) | 177.1 |  |  | 21.1 | 198.3 | 202.6 | 197.0 | 188.3 | 185.2 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 13 | Dreambound Husk (278429) | 198.2 |  |  |  | 198.2 | 200.2 | 197.4 | 186.9 | 183.0 | top |  |
| 14 | Tombstone Breastplate (13944) | 196.6 |  |  |  | 196.6 | 192.3 | 197.1 | 191.0 | 188.9 | top |  |
| 15 | Grovekeeper Vest (281000) | 75.8 |  |  | 7.1 | 82.9 | 186.7 | 76.0 | 68.8 | 66.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 16 | Adventurer's Tunic of the Tiger (10264, suffix 723) | 174.0 |  |  |  | 174.0 | 172.0 | 172.9 | 167.9 | 166.8 | top |  |
| 17 | Supreme Breastplate of the Tiger (15442, suffix 723) | 174.0 |  |  |  | 174.0 | 172.0 | 172.9 | 167.9 | 166.8 | top |  |
| 18 | Mighty Tunic of the Tiger (10151, suffix 723) | 173.6 |  |  |  | 173.6 | 171.5 | 172.5 | 167.6 | 166.5 | top |  |
| 19 | Nightshade Tunic of the Tiger (10220, suffix 723) | 172.9 |  |  |  | 172.9 | 170.8 | 171.8 | 167.1 | 166.0 | top |  |
| 20 | Defias Enforcer's Chest (287020) | 171.1 |  |  |  | 171.1 | 171.3 | 169.8 | 165.3 | 164.0 | top, unvalued: set not in the sim |  |
| 21 | Cadaverous Armor (14637) | 159.9 |  |  | 7.3 | 167.1 | 164.8 | 166.7 | 157.0 | 155.9 | top |  |
| 22 | Grand Breastplate of the Tiger (15195, suffix 720) | 165.2 |  |  |  | 165.2 | 163.3 | 164.2 | 159.4 | 158.3 | top |  |
| 23 | Peerless Armor of the Tiger (15433, suffix 720) | 164.8 |  |  |  | 164.8 | 162.8 | 163.7 | 159.1 | 158.0 | top |  |
| 24 | Nightbrace Tunic (12603) | 162.2 |  |  |  | 162.2 | 159.7 | 161.9 | 152.1 | 150.2 | top |  |
| 29 | Songbird Blouse (13378) | 149.7 |  |  |  | 149.7 | 153.5 | 148.6 | 141.6 | 138.9 | guide |  |
| 30 | Stormshroud Armor (15056) | 142.2 |  |  | 8.4 | 150.6 | 150.7 | 149.8 | 146.8 | 148.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 52 | Feralheart Vest (226776) | 66.8 |  |  | 14.5 | 81.4 | 83.2 | 81.5 | 70.1 | 67.2 | set partner |  |
| 53 | Feralheart Embrace (226783) | 65.6 |  |  | 14.5 | 80.2 | 82.9 | 80.0 | 67.5 | 63.8 | set partner |  |
| 55 | Wildheart Vest (16706) | 51.5 |  |  | 21.7 | 73.2 | 75.2 | 73.2 | 63.1 | 60.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Grovekeeper Chestguard (280974) | 65.0 |  |  | 0.6 | 65.6 | 68.2 | 65.6 | 53.7 | 50.4 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 88 | Dreadmist Robe (16700) | 39.3 |  |  | 3.2 | 42.5 | 44.9 | 42.6 | 36.5 | 34.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Devout Robe (16690) | 33.4 |  |  | 3.2 | 36.6 | 38.2 | 36.7 | 31.3 | 29.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Magister's Robes (16688) | 31.7 |  |  | 3.2 | 34.9 | 36.0 | 35.0 | 30.0 | 28.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Twilight Cultist Robe (20407) | 17.0 |  |  |  | 17.0 | 17.3 | 16.9 | 12.8 | 11.9 | unvalued: set not in the sim |  |

## wrist (30 of 953 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Bindings (278300) | 140.0 |  |  |  | 140.0 | 144.5 | 140.5 | 134.9 | 131.5 | top, current | yes |
| 2 | Blackmist Armguards (12966) | 56.2 |  |  |  | 56.2 | 141.3 | 50.5 | 49.2 | 48.5 | top, guide |  |
| 3 | Forest Stalker's Bracers (19587) | 131.4 |  |  |  | 131.4 | 131.4 | 130.4 | 129.2 | 128.7 | top |  |
| 4 | Dreamsap Wristguards (278542) | 36.9 |  |  |  | 36.9 | 122.1 | 31.1 | 29.9 | 29.2 | top |  |
| 5 | Black Court Bindings (279047) | 36.7 |  |  |  | 36.7 | 121.5 | 31.0 | 31.3 | 31.0 | top |  |
| 6 | Forest Stalker's Bracers (19589) | 113.6 |  |  |  | 113.6 | 113.8 | 112.7 | 111.8 | 111.3 | top |  |
| 7 | Bands of the Abyss (278435) | 111.5 |  |  |  | 111.5 | 112.6 | 110.6 | 108.5 | 107.6 | top |  |
| 8 | Feralheart Bands (226788) | 91.3 |  |  | 14.5 | 105.9 | 105.6 | 105.5 | 102.3 | 101.2 | top |  |
| 9 | Bracers of the Eclipse (18375) | 101.1 |  |  |  | 101.1 | 100.7 | 100.6 | 97.9 | 97.1 | top |  |
| 10 | Feralheart Wristguards (226796) | 81.8 |  |  | 14.5 | 96.3 | 98.3 | 95.9 | 92.0 | 90.5 | top, guide |  |
| 11 | Wristguards of Renown (22204) | 93.1 |  |  |  | 93.1 | 93.2 | 92.6 | 90.0 | 89.1 | top |  |
| 12 | Shadowcraft Bracers (16710) | 70.4 |  |  | 20.1 | 90.5 | 92.3 | 89.6 | 88.5 | 88.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Warpwood Bracers (270124) | 88.1 |  |  |  | 88.1 | 87.0 | 87.5 | 85.8 | 85.3 | top |  |
| 14 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 87.4 |  |  |  | 87.4 | 86.3 | 86.9 | 85.3 | 84.9 | top |  |
| 15 | Mighty Armsplints of the Tiger (10147, suffix 696) | 87.2 |  |  |  | 87.2 | 86.1 | 86.6 | 85.1 | 84.7 | top |  |
| 16 | Supreme Bracers of the Tiger (15436, suffix 696) | 87.2 |  |  |  | 87.2 | 86.1 | 86.6 | 85.1 | 84.7 | top |  |
| 17 | Cinderhide Armsplints of the Tiger (11764, suffix 693) | 85.0 |  |  |  | 85.0 | 84.1 | 84.4 | 81.7 | 81.6 | top |  |
| 18 | Deepfury Bracers (13120) | 83.4 |  |  |  | 83.4 | 84.1 | 82.5 | 81.7 | 81.4 | top |  |
| 19 | Yeti Hide Bracers (19113) | 82.6 |  |  |  | 82.6 | 83.4 | 82.3 | 78.7 | 77.6 | top |  |
| 20 | Nightshade Armguards of the Tiger (10223, suffix 693) | 79.7 |  |  |  | 79.7 | 78.7 | 79.2 | 77.5 | 77.1 | top |  |
| 21 | Grand Armguards of the Tiger (15188, suffix 693) | 79.5 |  |  |  | 79.5 | 78.5 | 79.0 | 77.4 | 77.0 | top |  |
| 22 | Peerless Bracers of the Tiger (15425, suffix 693) | 79.1 |  |  |  | 79.1 | 78.1 | 78.6 | 77.0 | 76.7 | top |  |
| 23 | Wanderer's Bracers of the Tiger (10107, suffix 693) | 78.9 |  |  |  | 78.9 | 77.8 | 78.3 | 76.9 | 76.5 | top |  |
| 33 | Wildheart Bracers (16714) | 37.2 |  |  | 21.7 | 58.9 | 58.1 | 58.9 | 55.2 | 54.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Malefic Bracers (18700) | 50.7 |  |  |  | 50.7 | 53.8 | 50.2 | 46.9 | 45.6 | guide |  |
| 41 | Feralheart Wraps (226775) | 26.7 |  |  | 14.5 | 41.2 | 42.2 | 41.3 | 36.5 | 35.1 | set partner |  |
| 42 | Feralheart Bindings (226782) | 26.0 |  |  | 14.5 | 40.5 | 41.6 | 40.6 | 35.9 | 34.5 | set partner |  |
| 57 | Dreadmist Bracers (16703) | 17.9 |  |  | 3.2 | 21.1 | 22.2 | 21.2 | 18.7 | 17.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Devout Bracers (16697) | 14.9 |  |  | 3.2 | 18.1 | 18.9 | 18.2 | 15.9 | 15.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Magister's Bindings (16683) | 14.6 |  |  | 3.2 | 17.9 | 18.6 | 17.9 | 15.7 | 14.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (31 of 1167 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Devilsaur Gauntlets (15063) | 132.1 |  |  | 94.0 | 226.0 | 222.8 | 226.3 | 222.1 | 220.7 | top, current | yes |
| 2 | Gloves of Bitter Service (278464) | 127.4 |  |  |  | 127.4 | 214.2 | 120.8 | 118.7 | 117.0 | top |  |
| 3 | Grovekeeper Gauntlets (280991) | 185.6 |  |  | 21.1 | 206.8 | 211.3 | 207.2 | 199.7 | 195.7 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Gloves of Stolen Divinity (280209) | 198.8 |  |  |  | 198.8 | 197.5 | 197.8 | 197.0 | 196.3 | top |  |
| 5 | Grovekeeper Gauntlets (273897) | 170.2 |  |  |  | 170.2 | 174.1 | 170.6 | 163.6 | 160.0 | top, guide |  |
| 6 | Stormshroud Gloves (21278) | 82.7 |  |  | 8.4 | 91.2 | 174.1 | 85.4 | 85.7 | 85.3 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 7 | Theramore Gloves (271948) | 171.5 |  |  |  | 171.5 | 172.8 | 170.0 | 168.0 | 167.2 | top |  |
| 8 | Grovekeeper Mitts (280997) | 145.1 |  |  | 16.5 | 161.6 | 162.0 | 160.8 | 156.5 | 155.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Timbermaw Brawlers (19049) | 160.4 |  |  |  | 160.4 | 158.3 | 159.7 | 156.1 | 155.0 | top |  |
| 10 | Godhunter Grips (278390) | 155.9 |  |  |  | 155.9 | 155.6 | 155.3 | 150.3 | 148.6 | top |  |
| 11 | Theramore Gloves (271949) | 148.6 |  |  |  | 148.6 | 149.6 | 147.4 | 145.6 | 144.8 | top |  |
| 12 | Feralheart Grips (226802) | 115.4 |  |  | 14.5 | 130.0 | 136.5 | 127.8 | 125.2 | 126.1 | top, guide |  |
| 13 | Slaghide Gauntlets of the Tiger (13258, suffix 710) | 134.5 |  |  |  | 134.5 | 133.1 | 133.5 | 129.5 | 128.3 | top, guide |  |
| 14 | Feralheart Fists (226793) | 119.5 |  |  | 14.5 | 134.0 | 133.8 | 133.4 | 129.5 | 128.2 | top |  |
| 15 | Shadowcraft Gloves (16712) | 112.8 |  |  | 20.1 | 132.9 | 133.3 | 132.1 | 128.7 | 127.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Grovekeeper Mitts (273889) | 131.9 |  |  |  | 131.9 | 132.3 | 131.2 | 127.0 | 125.6 | top |  |
| 17 | Panic Hands (260211) | 127.1 |  |  |  | 127.1 | 126.9 | 126.4 | 122.7 | 121.6 | top |  |
| 18 | Gargoyle Slashers (13957) | 123.7 |  |  |  | 123.7 | 121.4 | 124.0 | 119.3 | 117.8 | top |  |
| 19 | Grimm's Packing Gloves (276395) | 36.7 |  |  |  | 36.7 | 123.3 | 30.9 | 30.5 | 29.8 | top |  |
| 20 | Cadaverous Gloves (14640) | 113.9 |  |  | 7.3 | 121.2 | 118.5 | 121.2 | 114.2 | 112.4 | top |  |
| 21 | Dreadmist Wraps (16705) | 31.1 |  |  | 3.2 | 34.3 | 120.3 | 28.5 | 28.8 | 28.2 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Adventurer's Gloves of the Tiger (10260, suffix 707) | 120.2 |  |  |  | 120.2 | 118.5 | 119.5 | 116.7 | 116.1 | top |  |
| 23 | Supreme Gloves of the Tiger (15438, suffix 707) | 120.2 |  |  |  | 120.2 | 118.5 | 119.5 | 116.7 | 116.1 | top |  |
| 25 | Mighty Gauntlets of the Tiger (10149, suffix 707) | 119.5 |  |  |  | 119.5 | 117.9 | 118.8 | 116.2 | 115.6 | top |  |
| 43 | Grovekeeper Handguards (280965) | 92.7 |  |  | 0.6 | 93.3 | 93.5 | 93.6 | 88.2 | 86.2 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 67 | Grovekeeper Grips (281003) | 47.2 |  |  | 7.1 | 54.3 | 56.0 | 54.5 | 46.8 | 44.6 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 71 | Feralheart Hands (226777) | 38.6 |  |  | 14.5 | 53.1 | 54.3 | 53.2 | 46.7 | 44.8 | set partner |  |
| 72 | Feralheart Gauntlets (226784) | 34.6 |  |  | 14.5 | 49.1 | 50.4 | 49.2 | 42.8 | 40.9 | set partner |  |
| 75 | Wildheart Gloves (16717) | 24.4 |  |  | 21.7 | 46.1 | 46.4 | 46.0 | 40.5 | 39.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Magister's Gloves (16684) | 20.5 |  |  | 3.2 | 23.8 | 24.7 | 23.8 | 20.6 | 19.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Devout Gloves (16692) | 19.7 |  |  | 3.2 | 23.0 | 23.9 | 23.0 | 19.8 | 18.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (33 of 965 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Winterhide Cinch (278616) | 198.5 |  |  |  | 198.5 | 199.8 | 198.8 | 193.9 | 191.0 | top, current | yes |
| 2 | Feralheart Girdle (226789) | 110.6 |  |  | 14.5 | 125.2 | 184.4 | 120.6 | 119.2 | 118.4 | top, guide |  |
| 3 | Wildkeeper's Cord (278204) | 52.8 |  |  |  | 52.8 | 181.7 | 44.1 | 42.9 | 41.7 | top |  |
| 4 | Shifter's Belt (272396) | 166.1 |  |  |  | 166.1 | 166.2 | 164.8 | 163.5 | 162.9 | top, guide |  |
| 5 | Highlander's Leather Girdle (20045) | 143.9 |  |  | 18.1 | 162.0 | 158.3 | 162.2 | 157.7 | 156.1 | top |  |
| 6 | Might of the Timbermaw (19044) | 157.3 |  |  |  | 157.3 | 155.2 | 156.6 | 153.7 | 152.9 | top |  |
| 7 | Moonsplitter Cord (278308) | 156.8 |  |  |  | 156.8 | 156.8 | 155.6 | 156.8 | 156.9 | top |  |
| 8 | Cord of Ancient Burden (278497) | 137.4 |  |  |  | 137.4 | 145.4 | 135.5 | 132.6 | 130.2 | top |  |
| 9 | Feralheart Waistguard (226797) | 117.3 |  |  | 14.5 | 131.8 | 135.5 | 130.7 | 127.3 | 125.4 | top, guide |  |
| 10 | Shadowcraft Belt (16713) | 110.2 |  |  | 20.1 | 130.2 | 130.6 | 129.5 | 126.7 | 125.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Cloudrunner Girdle (13252) | 124.9 |  |  |  | 124.9 | 124.0 | 123.9 | 120.4 | 119.3 | top, guide |  |
| 12 | Webwoven Sash (278659) | 37.3 |  |  |  | 37.3 | 123.2 | 31.6 | 31.2 | 30.6 | top |  |
| 13 | Girdle of Beastial Fury (11686) | 120.9 |  |  |  | 120.9 | 120.5 | 120.4 | 115.9 | 114.1 | top |  |
| 14 | Adventurer's Belt of the Tiger (10259, suffix 707) | 117.8 |  |  |  | 117.8 | 116.1 | 117.0 | 114.9 | 114.4 | top |  |
| 15 | Supreme Sash of the Tiger (15434, suffix 707) | 117.6 |  |  |  | 117.6 | 115.9 | 116.8 | 114.8 | 114.3 | top |  |
| 16 | Ban'thok Sash (11662) | 30.0 |  |  |  | 30.0 | 115.4 | 24.3 | 25.3 | 24.9 | top |  |
| 17 | Cadaverous Belt (14636) | 108.1 |  |  | 7.3 | 115.4 | 114.8 | 114.9 | 109.3 | 109.0 | top |  |
| 18 | Clutch of Andros (13956) | 28.6 |  |  |  | 28.6 | 114.3 | 22.9 | 23.7 | 23.1 | top |  |
| 19 | Serpentine Sash (13118) | 113.5 |  |  |  | 113.5 | 114.2 | 112.7 | 109.7 | 108.7 | top |  |
| 20 | Highlander's Leather Girdle (20115) | 113.8 |  |  |  | 113.8 | 111.2 | 114.0 | 110.4 | 109.1 | top |  |
| 21 | Mighty Girdle of the Tiger (10145, suffix 705) | 113.1 |  |  |  | 113.1 | 111.6 | 112.4 | 110.4 | 110.0 | top |  |
| 22 | Nightshade Girdle of the Tiger (10221, suffix 705) | 112.7 |  |  |  | 112.7 | 111.2 | 111.9 | 110.1 | 109.7 | top |  |
| 23 | Stormpike Leather Girdle (19093) | 109.9 |  |  |  | 109.9 | 110.1 | 109.4 | 105.2 | 103.9 | top |  |
| 24 | Grand Belt of the Tiger (15191, suffix 702) | 105.2 |  |  |  | 105.2 | 103.8 | 104.5 | 102.5 | 102.1 | top |  |
| 31 | Feralheart Sash (226772) | 84.7 |  |  | 14.5 | 99.2 | 98.6 | 99.5 | 95.7 | 94.1 | set partner |  |
| 34 | Dinosaur Hide Belt (287040) | 81.0 |  |  |  | 81.0 | 84.3 | 80.2 | 75.2 | 73.4 | guide |  |
| 35 | Highlander's Lizardhide Girdle (20046) | 82.1 |  |  | 1.9 | 83.9 | 83.5 | 84.0 | 80.0 | 78.2 | set partner |  |
| 52 | Hivethrasher's Girdle (275614) | 60.9 |  |  |  | 60.9 | 63.7 | 60.6 | 55.5 | 54.0 | guide |  |
| 60 | Wildheart Belt (16716) | 29.8 |  |  | 21.7 | 51.5 | 52.8 | 51.6 | 46.1 | 44.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Feralheart Cord (226780) | 34.8 |  |  | 14.5 | 49.3 | 50.9 | 49.4 | 43.2 | 41.3 | set partner |  |
| 85 | Dreadmist Belt (16702) | 22.2 |  |  | 3.2 | 25.4 | 26.4 | 25.5 | 22.4 | 21.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Magister's Belt (16685) | 18.8 |  |  | 3.2 | 22.0 | 22.7 | 22.1 | 19.4 | 18.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Devout Belt (16696) | 15.5 |  |  | 3.2 | 18.7 | 19.3 | 18.7 | 16.3 | 15.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (35 of 1316 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Devilsaur Leggings (15062) | 177.7 |  |  | 94.0 | 271.7 | 267.3 | 272.0 | 265.0 | 262.9 | top, current | yes |
| 2 | Greatbear Legguards (278958) | 262.0 |  |  |  | 262.0 | 268.6 | 261.4 | 254.2 | 249.7 | top |  |
| 3 | Nightsaber Leggings (279488) | 158.0 |  |  |  | 158.0 | 247.5 | 150.7 | 149.1 | 147.9 | top |  |
| 4 | Blademaster Leggings (12963) | 148.6 |  |  |  | 148.6 | 235.9 | 140.6 | 141.2 | 145.7 | top |  |
| 5 | Plaguehound Leggings (18736) | 147.3 |  |  |  | 147.3 | 235.0 | 139.6 | 141.3 | 141.2 | top |  |
| 6 | Grovekeeper Leggings (280989) | 197.6 |  |  | 21.1 | 218.7 | 222.3 | 217.2 | 211.1 | 208.5 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 7 | Warbear Woolies (15065) | 211.5 |  |  |  | 211.5 | 208.7 | 210.7 | 205.7 | 204.3 | top, guide |  |
| 8 | Sentinel's Leather Pants (22749) | 205.4 |  |  |  | 205.4 | 208.9 | 204.0 | 200.4 | 198.4 | top |  |
| 9 | Grovekeeper Kilt (280995) | 186.0 |  |  | 16.5 | 202.5 | 202.3 | 201.8 | 194.2 | 191.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Leggings of the White Summit (278319) | 198.5 |  |  |  | 198.5 | 195.6 | 199.0 | 189.5 | 186.6 | top |  |
| 11 | Defias Enforcer's Legguards (276746) | 110.8 |  |  |  | 110.8 | 197.1 | 103.6 | 103.1 | 103.7 | top, unvalued: set not in the sim |  |
| 12 | Dusksong Dungarees (278294) | 189.8 |  |  |  | 189.8 | 192.2 | 188.5 | 185.6 | 184.2 | top |  |
| 13 | Grovekeeper Leggings (273896) | 185.3 |  |  |  | 185.3 | 188.4 | 183.9 | 178.1 | 175.8 | top, guide |  |
| 14 | Sentinel's Lizardhide Pants (22750) | 185.6 |  |  |  | 185.6 | 184.9 | 185.2 | 175.4 | 172.1 | top |  |
| 15 | Feralheart Legguards (226799) | 162.7 |  |  | 14.5 | 177.3 | 182.4 | 176.1 | 168.9 | 165.7 | top, guide |  |
| 16 | Grovekeeper Kilt (273888) | 171.4 |  |  |  | 171.4 | 171.4 | 170.8 | 163.6 | 161.4 | top |  |
| 17 | Adventurer's Legguards of the Tiger (10262, suffix 723) | 168.9 |  |  |  | 168.9 | 166.8 | 167.8 | 164.1 | 163.2 | top |  |
| 18 | Mighty Leggings of the Tiger (10152, suffix 723) | 168.5 |  |  |  | 168.5 | 166.4 | 167.4 | 163.8 | 162.9 | top |  |
| 19 | Supreme Leggings of the Tiger (15440, suffix 723) | 168.5 |  |  |  | 168.5 | 166.4 | 167.4 | 163.8 | 162.9 | top |  |
| 20 | Feralheart Trousers (226791) | 146.3 |  |  | 14.5 | 160.8 | 160.6 | 160.4 | 152.7 | 150.3 | top |  |
| 21 | Nightshade Leggings of the Tiger (10227, suffix 720) | 160.8 |  |  |  | 160.8 | 158.8 | 159.8 | 156.1 | 155.2 | top |  |
| 22 | Grand Legguards of the Tiger (15194, suffix 720) | 160.4 |  |  |  | 160.4 | 158.4 | 159.3 | 155.7 | 154.9 | top |  |
| 23 | Cadaverous Leggings (14638) | 147.0 |  |  | 7.3 | 154.2 | 153.3 | 153.8 | 144.8 | 143.6 | top |  |
| 24 | Traveler's Leggings (8300) | 152.9 |  |  |  | 152.9 | 151.0 | 151.9 | 148.2 | 147.3 | top |  |
| 27 | Shadowcraft Pants (16709) | 126.0 |  |  | 20.1 | 146.1 | 149.6 | 144.6 | 141.0 | 139.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Stormshroud Pants (15057) | 136.7 |  |  | 8.4 | 145.1 | 145.1 | 144.3 | 142.7 | 144.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 42 | Warstrife Leggings (11821) | 117.3 |  |  |  | 117.3 | 125.2 | 115.1 | 110.1 | 110.3 | guide |  |
| 44 | Magister's Leggings (16687) | 36.8 |  |  | 3.2 | 40.0 | 117.4 | 34.8 | 33.5 | 32.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Wildheart Kilt (16719) | 95.2 |  |  | 21.7 | 116.9 | 116.4 | 117.0 | 107.9 | 105.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Grovekeeper Trousers (281001) | 62.4 |  |  | 7.1 | 69.5 | 71.9 | 69.7 | 59.0 | 56.0 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 80 | Feralheart Kilt (226779) | 53.5 |  |  | 14.5 | 68.0 | 69.5 | 68.1 | 58.7 | 56.1 | set partner |  |
| 81 | Feralheart Pants (226787) | 51.1 |  |  | 14.5 | 65.6 | 67.6 | 65.6 | 56.1 | 53.4 | set partner |  |
| 84 | Grovekeeper Legguards (280971) | 59.7 |  |  | 0.6 | 60.3 | 62.8 | 60.4 | 49.7 | 46.7 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 115 | Dreadmist Leggings (16699) | 32.9 |  |  | 3.2 | 36.1 | 37.7 | 36.3 | 31.2 | 29.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Devout Skirt (16694) | 29.3 |  |  | 3.2 | 32.6 | 34.0 | 32.7 | 27.9 | 26.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (39 of 1109 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ashleaf Treads (278409) | 126.6 |  |  |  | 126.6 | 222.6 | 119.7 | 116.1 | 113.9 | top | yes |
| 2 | Summitrider Footpads (278274) | 64.2 |  |  |  | 64.2 | 219.0 | 53.8 | 52.1 | 50.7 | top |  |
| 3 | Grovekeeper Treads (280990) | 124.8 |  |  | 21.1 | 145.9 | 216.4 | 140.6 | 136.4 | 134.3 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Grovekeeper Treads (273899) | 115.4 |  |  |  | 115.4 | 176.9 | 110.7 | 106.6 | 104.6 | top, guide |  |
| 5 | Grovekeeper Sandals (280996) | 156.8 |  |  | 16.5 | 173.3 | 174.2 | 172.2 | 168.1 | 166.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 6 | Stillwater Striders (278930) | 171.8 |  |  |  | 171.8 | 173.5 | 170.6 | 169.6 | 168.6 | top |  |
| 7 | Drudge Boots (21532) | 158.3 |  |  |  | 158.3 | 159.3 | 157.4 | 151.1 | 149.5 | top |  |
| 8 | Foreststalker Treads (278480) | 155.5 |  |  |  | 155.5 | 157.3 | 154.8 | 152.1 | 150.7 | top |  |
| 9 | Grovewalker Treads (278211) | 154.9 |  |  |  | 154.9 | 153.6 | 153.8 | 150.6 | 149.9 | top |  |
| 10 | Shadowcraft Boots (16711) | 103.9 |  |  | 20.1 | 123.9 | 151.9 | 120.9 | 119.9 | 119.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Grovekeeper Stompers (281002) | 56.1 |  |  | 7.1 | 63.2 | 149.5 | 57.5 | 53.0 | 51.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 12 | Grovekeeper Sandals (273891) | 142.6 |  |  |  | 142.6 | 143.3 | 141.6 | 137.6 | 136.4 | top |  |
| 13 | Feralheart Treads (226803) | 123.2 |  |  | 14.5 | 137.7 | 140.2 | 137.2 | 130.4 | 128.1 | top, guide |  |
| 14 | Feralheart Walkers (226794) | 123.0 |  |  | 14.5 | 137.5 | 137.6 | 137.0 | 131.6 | 129.9 | top |  |
| 15 | Dunestalker's Boots (20715) | 132.8 |  |  |  | 132.8 | 133.6 | 131.7 | 128.6 | 127.6 | top |  |
| 16 | Highlander's Leather Boots (20052) | 112.0 |  |  | 18.1 | 130.1 | 131.7 | 129.4 | 123.5 | 121.7 | top |  |
| 17 | Grovekeeper Stompers (273887) | 51.3 |  |  |  | 51.3 | 128.9 | 46.1 | 41.9 | 40.4 | top |  |
| 18 | Shriekstep Slippers (278463) | 25.1 |  |  |  | 25.1 | 126.7 | 18.0 | 19.0 | 19.1 | top |  |
| 19 | Supreme Shoes of the Tiger (15435, suffix 708) | 125.7 |  |  |  | 125.7 | 124.1 | 124.8 | 121.8 | 121.1 | top |  |
| 20 | Boots of Hidden Tracks (278503) | 120.6 |  |  |  | 120.6 | 125.0 | 119.6 | 113.8 | 111.9 | top |  |
| 21 | Dawn Treaders (19052) | 121.7 |  |  |  | 121.7 | 122.9 | 121.0 | 116.4 | 115.0 | top |  |
| 22 | Boots of Ferocity (22472) | 119.7 |  |  |  | 119.7 | 122.3 | 118.7 | 114.5 | 112.6 | top, guide |  |
| 23 | Swiftwalker Boots (12553) | 120.4 |  |  |  | 120.4 | 121.9 | 119.2 | 117.0 | 116.2 | top |  |
| 24 | Apprentice's Protective Treads (280078) | 120.8 |  |  |  | 120.8 | 121.2 | 120.3 | 118.0 | 116.9 | top |  |
| 26 | Adventurer's Boots of the Tiger (10257, suffix 705) | 118.2 |  |  |  | 118.2 | 116.8 | 117.4 | 114.3 | 113.5 | top |  |
| 27 | Mighty Boots of the Tiger (10146, suffix 705) | 117.8 |  |  |  | 117.8 | 116.3 | 117.0 | 113.9 | 113.2 | top |  |
| 28 | Grand Boots of the Tiger (15189, suffix 705) | 117.5 |  |  |  | 117.5 | 116.1 | 116.8 | 113.8 | 113.1 | top |  |
| 36 | Highlander's Lizardhide Boots (20053) | 99.3 |  |  | 1.9 | 101.2 | 102.6 | 100.7 | 94.2 | 92.0 | set partner |  |
| 42 | Cadaverous Walkers (14641) | 89.2 |  |  | 7.3 | 96.4 | 96.8 | 96.5 | 88.1 | 85.7 | guide |  |
| 45 | Ash Covered Boots (18716) | 87.9 |  |  |  | 87.9 | 95.0 | 85.7 | 83.4 | 84.7 | guide |  |
| 48 | Defias Enforcer's Prowlers (287021) | 88.2 |  |  |  | 88.2 | 87.6 | 88.3 | 81.3 | 79.4 | unvalued: set not in the sim |  |
| 64 | Feralheart Galoshes (226774) | 43.8 |  |  | 14.5 | 58.3 | 59.5 | 58.4 | 50.9 | 48.7 | set partner |  |
| 66 | Wildheart Boots (16715) | 35.0 |  |  | 21.7 | 56.7 | 58.1 | 56.7 | 49.9 | 48.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Feralheart Sandals (226781) | 39.4 |  |  | 14.5 | 53.9 | 55.4 | 53.9 | 46.5 | 44.3 | set partner |  |
| 79 | Grovekeeper Boots (280967) | 47.0 |  |  | 0.6 | 47.5 | 49.6 | 47.6 | 39.4 | 37.0 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 97 | Dreadmist Sandals (16704) | 29.6 |  |  | 3.2 | 32.8 | 34.6 | 33.0 | 28.6 | 27.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Devout Sandals (16691) | 21.6 |  |  | 3.2 | 24.9 | 26.0 | 24.9 | 21.3 | 20.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Magister's Boots (16682) | 21.6 |  |  | 3.2 | 24.8 | 25.6 | 24.9 | 21.4 | 20.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Stormcloth Boots (10039) | 20.4 |  |  |  | 20.4 | 21.4 | 20.5 | 17.3 | 16.4 | unvalued: set not in the sim |  |

## finger (40 of 994 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 65.9 |  |  |  | 65.9 | 194.6 | 56.5 | 64.3 | 65.4 | top, current | yes |
| 2 | Don Julio's Band (19325) | 92.8 |  |  |  | 92.8 | 175.1 | 87.3 | 92.6 | 93.1 | top, guide |  |
| 3 | Band of the Better Half (284716) | 164.7 |  |  |  | 164.7 | 164.0 | 166.1 | 164.1 | 161.8 | top, current: set not in the sim | yes |
| 4 | Warden's Signet of Ferocity (275981) | 82.9 |  |  |  | 82.9 | 165.5 | 77.3 | 79.9 | 80.0 | top |  |
| 5 | Watcher's Signet of Ferocity (275976) | 74.7 |  |  |  | 74.7 | 157.6 | 69.0 | 71.7 | 71.9 | top |  |
| 6 | Cutthroat's Signet (272408) | 60.8 |  |  |  | 60.8 | 146.8 | 54.2 | 60.6 | 61.6 | top, guide |  |
| 7 | Tracker's Signet of Ferocity (275972) | 61.9 |  |  |  | 61.9 | 145.2 | 56.3 | 59.2 | 59.4 | top |  |
| 8 | Ring of Violet Diamonds (278921) | 139.3 |  |  |  | 139.3 | 137.3 | 140.6 | 139.3 | 137.8 | top |  |
| 9 | Initiate's Signet of Ferocity (275968) | 53.7 |  |  |  | 53.7 | 137.3 | 48.0 | 51.0 | 51.3 | top |  |
| 10 | Blackstone Ring (17713) | 50.4 |  |  |  | 50.4 | 133.5 | 44.7 | 48.0 | 48.4 | top |  |
| 11 | Band of the Bound Wyrm (278395) | 26.4 |  |  |  | 26.4 | 128.9 | 19.6 | 23.1 | 23.4 | top |  |
| 12 | Tarnished Elven Ring (18500) | 41.1 |  |  |  | 41.1 | 126.1 | 34.6 | 40.8 | 41.9 | top |  |
| 13 | Ring of Last Light (278311) | 118.3 |  |  |  | 118.3 | 114.4 | 118.7 | 119.9 | 119.7 | top |  |
| 14 | Loop of Lingering Echoes (278433) | 117.0 |  |  |  | 117.0 | 111.8 | 117.4 | 119.4 | 119.5 | top |  |
| 15 | Venomvessel Ring (280015) | 18.4 |  |  |  | 18.4 | 112.3 | 12.0 | 15.5 | 15.8 | top |  |
| 16 | Rune Band of Wizardry (22339) | 17.8 |  |  |  | 17.8 | 102.6 | 12.1 | 15.4 | 15.8 | top |  |
| 17 | Warden's Signet of Vigilance (275984) | 93.1 |  |  |  | 93.1 | 100.2 | 93.5 | 93.0 | 90.4 | top, guide |  |
| 18 | Signet of the Soulless Rider (284102) | 59.9 |  |  |  | 59.9 | 99.3 | 57.0 | 58.8 | 59.1 | top, unvalued: set not in the sim |  |
| 19 | Watcher's Signet of Vigilance (275980) | 91.4 |  |  |  | 91.4 | 98.3 | 91.8 | 91.5 | 89.0 | top |  |
| 20 | Channeler's Ring (272406) | 11.6 |  |  |  | 11.6 | 95.9 | 5.8 | 9.9 | 10.4 | top |  |
| 21 | Tracker's Signet of Vigilance (275975) | 88.8 |  |  |  | 88.8 | 95.1 | 89.3 | 88.9 | 86.5 | top |  |
| 23 | Protector's Band (19514) | 90.3 |  |  |  | 90.3 | 89.4 | 89.8 | 91.5 | 91.6 | top |  |
| 24 | Initiate's Signet of Vigilance (275971) | 84.5 |  |  |  | 84.5 | 89.9 | 85.1 | 84.7 | 82.6 | top |  |
| 25 | Magni's Will (12548) | 84.7 |  |  |  | 84.7 | 82.3 | 85.1 | 86.6 | 86.4 | top |  |
| 26 | Ring of Root and Star (278506) | 82.9 |  |  |  | 82.9 | 84.4 | 82.3 | 83.5 | 83.0 | top |  |
| 27 | Engraved Band (260219) | 80.7 |  |  |  | 80.7 | 77.0 | 80.9 | 81.8 | 81.9 | top |  |
| 28 | Opal Ring of the Tiger (11980, suffix 699) | 79.7 |  |  |  | 79.7 | 78.1 | 79.1 | 81.4 | 81.8 | top |  |
| 29 | Painweaver Band (13098) | 79.8 |  |  |  | 79.8 | 77.7 | 80.2 | 81.6 | 81.4 | top |  |
| 30 | Myrmidon's Signet (2246) | 80.8 |  |  |  | 80.8 | 80.7 | 80.6 | 80.7 | 80.3 | top |  |
| 31 | Prismatic Band of the Tiger (12017, suffix 698) | 76.4 |  |  |  | 76.4 | 74.8 | 75.9 | 77.9 | 78.4 | top |  |
| 32 | Nighthunt Signet (278547) | 77.1 |  |  |  | 77.1 | 76.7 | 76.8 | 77.9 | 77.8 | top |  |
| 33 | Queen Guard's Royal Seal (284282) | 74.9 |  |  |  | 74.9 | 73.8 | 74.6 | 75.7 | 75.8 | top |  |
| 70 | Ring of Awareness (272409) | 48.7 |  |  |  | 48.7 | 52.2 | 48.0 | 49.1 | 48.2 | guide |  |
| 71 | Band of Flesh (13373) | 49.2 |  |  |  | 49.2 | 50.0 | 49.2 | 48.1 | 47.4 | guide |  |
| 74 | Band of the Steadfast Hero (22331) | 44.5 |  |  |  | 44.5 | 47.5 | 44.0 | 44.5 | 43.7 | guide |  |
| 78 | Ouroboros Ring (260216) | 44.2 |  |  |  | 44.2 | 44.5 | 44.2 | 42.0 | 41.0 | guide |  |
| 87 | Naglering (11669) | 16.3 | 8.1 |  |  | 24.4 | 27.9 | 23.9 | 23.6 | 22.7 | guide |  |
| 92 | Ring of Demonic Potency (18315) | 15.0 |  |  |  | 15.0 | 19.1 | 14.3 | 15.1 | 14.4 | guide |  |
| 93 | Ring of Protection (15855) | 15.7 |  |  |  | 15.7 | 17.3 | 15.5 | 13.2 | 12.1 | guide |  |
| 157 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (70 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 301.2 |  |  | 301.2 | 301.2 | 301.2 | 301.2 | 301.2 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 50.2 | 176.8 |  |  | 227.0 | 225.1 | 227.2 | 229.4 | 229.6 | top |  |
| 3 | Everlook Delivery Bot (274760) | 0.0 | 164.3 |  |  | 164.3 | 164.3 | 164.3 | 164.3 | 164.3 | top |  |
| 4 | Everlook Pathcarver (274759) | 0.0 | 146.2 |  |  | 146.2 | 146.2 | 146.2 | 146.2 | 146.5 | top |  |
| 5 | Adaptive Combat Assistant (272437) | 77.6 | 53.8 |  |  | 131.3 | 133.2 | 132.5 | 131.5 | 129.9 | top, guide |  |
| 6 | Prism of Duality (278304) | 10.2 |  |  |  | 10.2 | 111.5 | 3.2 | 7.9 | 8.7 | top |  |
| 7 | Heart of Wyrmthalak (22321) | 5.4 | 105.0 |  |  | 110.4 | 110.5 | 110.3 | 109.2 | 109.7 | top, current | yes |
| 8 | Smokey's Lighter (13171) | 0.0 | 103.5 |  |  | 103.5 | 103.5 | 103.5 | 103.5 | 103.5 | top |  |
| 9 | Smolderweb's Eye (13213) | 8.5 |  |  |  | 8.5 | 92.9 | 2.6 | 6.5 | 7.3 | top |  |
| 10 | Darkmoon Card: Maelstrom (19289) | 0.0 | 92.4 |  |  | 92.4 | 92.4 | 92.4 | 92.4 | 92.4 | top, guide |  |
| 11 | Cleansed Vilebranch Medallion (270275) | 31.8 |  |  |  | 31.8 | 89.5 | 27.7 | 30.4 | 30.8 | top, guide |  |
| 12 | Flamebreak Talisman (280071) | 7.1 | 80.3 |  |  | 87.4 | 87.5 | 87.3 | 85.9 | 86.5 | top |  |
| 13 | Golden Banana (270226) | 0.0 | 77.0 |  |  | 77.0 | 77.0 | 77.0 | 77.0 | 77.0 | top |  |
| 14 | Eye of the Beast (13968) | 50.2 | 13.3 |  |  | 63.5 | 61.7 | 63.8 | 65.9 | 66.2 | top |  |
| 15 | Behemoth Bones (280065) | 62.7 |  |  |  | 62.7 | 59.5 | 62.8 | 62.6 | 62.5 | top |  |
| 16 | Counterattack Lodestone (18537) | 55.3 |  |  |  | 55.3 | 52.5 | 55.4 | 55.2 | 55.2 | top |  |
| 17 | The Hanging Thread (278939) | 55.3 |  |  |  | 55.3 | 52.5 | 55.4 | 55.2 | 55.2 | top |  |
| 18 | Hand of Justice (11815) | 22.1 | 29.9 |  |  | 52.0 | 50.9 | 52.1 | 52.0 | 52.0 | top, guide |  |
| 19 | Cannonball Runner (13382) | 4.2 |  |  |  | 4.2 | 46.5 | 1.3 | 3.3 | 3.6 | top, guide: unmodelled use |  |
| 20 | Lucky Shovelnose Tuft (280060) | 43.6 |  |  |  | 43.6 | 41.4 | 43.7 | 43.6 | 43.5 | top |  |
| 21 | Linken's Boomerang (11905) | 0.0 | 41.2 |  |  | 41.2 | 41.2 | 41.2 | 41.2 | 41.2 | top |  |
| 22 | Vigilance Charm (18370) | 39.8 |  |  |  | 39.8 | 37.8 | 39.9 | 39.8 | 39.7 | top, guide |  |
| 23 | Thaelemaches' Talisman (276337) | 35.7 |  |  |  | 35.7 | 34.1 | 35.7 | 35.1 | 35.3 | top |  |
| 24 | Scalding Flamehoof (280074) | 32.5 |  |  |  | 32.5 | 32.3 | 32.3 | 32.9 | 32.8 | top |  |
| 25 | Darkmoon Card: Heroism (19287) | 0.0 | 32.7 |  |  | 32.7 | 32.7 | 32.7 | 32.7 | 32.7 | top |  |
| 28 | Bolt's Charged Eyeball (280032) | 0.0 | 24.0 |  |  | 24.0 | 24.0 | 24.0 | 24.0 | 24.0 | guide |  |
| 31 | Mark of the Chosen (17774) | 0.0 | 22.2 |  |  | 22.2 | 22.2 | 22.2 | 22.2 | 22.2 | guide |  |
| 34 | Defender's Grip Stabilizer (272440) | 12.3 |  |  |  | 12.3 | 18.2 | 11.0 | 13.8 | 13.2 | guide |  |
| 35 | Stormpike Insignia Rank 6 (17904) | 11.7 |  |  |  | 11.7 | 18.0 | 9.4 | 12.3 | 17.8 | unvalued: unmodelled use |  |
| 36 | Talisman of Arathor (20071) | 10.0 |  |  |  | 10.0 | 11.2 | 10.1 | 9.2 | 8.7 | unvalued: unmodelled use |  |
| 37 | The Lion Horn of Stormwind (14557) | 7.5 |  |  |  | 7.5 | 11.2 | 6.8 | 8.5 | 8.1 | guide |  |
| 39 | Talisman of Arathor (21117) | 8.3 |  |  |  | 8.3 | 9.3 | 8.4 | 7.7 | 7.3 | unvalued: unmodelled use |  |
| 42 | Mark of Tyranny (13966) | 5.8 |  |  |  | 5.8 | 9.0 | 4.7 | 6.1 | 8.9 | guide |  |
| 43 | Stormpike Insignia Rank 3 (17901) | 5.8 |  |  |  | 5.8 | 9.0 | 4.7 | 6.1 | 8.9 | unvalued: unmodelled use |  |
| 44 | Stormpike Insignia Rank 4 (17902) | 5.8 |  |  |  | 5.8 | 9.0 | 4.7 | 6.1 | 8.9 | unvalued: unmodelled use |  |
| 45 | Stormpike Insignia Rank 5 (17903) | 5.8 |  |  |  | 5.8 | 9.0 | 4.7 | 6.1 | 8.9 | unvalued: unmodelled use |  |
| 46 | Arena Grand Master (19024) | 5.8 |  |  |  | 5.8 | 9.0 | 4.7 | 6.1 | 8.9 | unvalued: unmodelled use |  |
| 49 | Force of Will (11810) | 3.8 | 2.6 |  |  | 6.4 | 8.2 | 6.0 | 6.9 | 6.7 | guide |  |
| 50 | Hyper-Radiant Flame Reflector (18638) | 7.5 |  |  |  | 7.5 | 7.7 | 7.4 | 5.9 | 6.6 | unvalued: unmodelled use |  |
| 56 | Smoking Heart of the Mountain (11811) | 2.9 |  |  |  | 2.9 | 3.0 | 2.9 | 2.3 | 2.7 | guide |  |
| 58 | Infernal Lasso (219345) | 2.1 |  |  |  | 2.1 | 2.0 | 2.2 | 2.1 | 2.1 | unvalued: unmodelled use |  |
| 67 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.2 | unvalued: unmodelled use |  |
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

## mainhand (59 of 883 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 80.0 | 442.1 |  |  | 522.1 | 519.2 | 521.9 | 522.8 | 523.0 | top, top two-hand, guide |  |
| 2 | The Unstoppable Force (19323) | 186.3 |  |  |  | 186.3 | 180.6 | 187.0 | 189.8 | 189.5 | top, top two-hand, guide: unmodelled chance on hit |  |
| 3 | Pylon Poker (287046) | 107.8 |  |  |  | 107.8 | 187.2 | 102.2 | 105.7 | 106.3 | top, top two-hand |  |
| 4 | Enchanted Battlehammer (12776) | 17.0 |  |  |  | 17.0 | 185.8 | 5.3 | 13.1 | 14.5 | top, top two-hand |  |
| 5 | Impervious Giant (11921) | 100.4 |  |  |  | 100.4 | 184.0 | 95.0 | 100.5 | 100.7 | top, top two-hand, guide |  |
| 6 | Ironfoe (11684) | 0.0 | 182.1 |  |  | 182.1 | 182.1 | 182.1 | 182.1 | 182.1 | top, top one-hand |  |
| 7 | Worldspine Maul (278427) | 164.2 |  |  |  | 164.2 | 160.8 | 165.0 | 164.4 | 163.4 | top, top two-hand | yes |
| 8 | Hammer of Thundering Hooves (280018) | 160.0 |  |  |  | 160.0 | 155.0 | 160.5 | 161.1 | 160.5 | top, top two-hand |  |
| 9 | Sorlandris, Branch of a Thousand Shapes (278477) | 153.8 |  |  |  | 153.8 | 154.0 | 152.7 | 156.6 | 156.7 | top, top two-hand |  |
| 10 | Bonecrusher (18420) | 153.8 |  |  |  | 153.8 | 146.6 | 154.2 | 156.0 | 156.1 | top, top two-hand |  |
| 11 | Staff of Sorrow (280082) | 30.8 |  |  |  | 30.8 | 156.0 | 22.3 | 28.1 | 29.0 | top, top two-hand |  |
| 12 | Ironbark Staff (20069) | 146.2 |  |  |  | 146.2 | 142.9 | 147.0 | 148.5 | 147.5 | top, top two-hand |  |
| 13 | Alcaz Willcrusher (276732) | 135.7 |  |  |  | 135.7 | 133.0 | 134.9 | 138.2 | 141.1 | top, top two-hand |  |
| 14 | Fierce Mauler of the Tiger (15266, suffix 720) | 130.4 |  |  |  | 130.4 | 127.8 | 129.4 | 133.1 | 133.9 | top, top two-hand |  |
| 15 | Brutehammer of the Tiger (15267, suffix 720) | 130.4 |  |  |  | 130.4 | 127.8 | 129.4 | 133.1 | 133.9 | top, top two-hand |  |
| 16 | Lord Valthalak's Staff of Command (22335) | 46.3 |  |  |  | 46.3 | 131.3 | 41.0 | 43.2 | 42.9 | top |  |
| 17 | Greenhammer (279261) | 44.6 |  |  |  | 44.6 | 130.7 | 38.4 | 43.1 | 43.7 | top, top one-hand, guide |  |
| 18 | Painbringer of the Tiger (15265, suffix 717) | 123.1 |  |  |  | 123.1 | 120.7 | 122.2 | 125.7 | 126.5 | top |  |
| 19 | Magus Long Staff of the Tiger (15276, suffix 717) | 123.1 |  |  |  | 123.1 | 120.7 | 122.2 | 125.7 | 126.5 | top |  |
| 20 | Solstice Staff of the Tiger (15278, suffix 717) | 123.1 |  |  |  | 123.1 | 120.7 | 122.2 | 125.7 | 126.5 | top |  |
| 21 | Fist of Omokk (13167) | 125.5 |  |  |  | 125.5 | 120.9 | 125.9 | 124.5 | 124.0 | top |  |
| 22 | Slavedriver's Cane (13372) | 125.5 |  |  |  | 125.5 | 120.9 | 125.9 | 124.5 | 124.0 | top |  |
| 23 | Dream's Divide (279513) | 42.3 |  |  |  | 42.3 | 125.8 | 37.0 | 39.6 | 39.9 | top, top one-hand |  |
| 24 | Abysswalker Greathammer (280206) | 123.6 |  |  |  | 123.6 | 120.7 | 124.0 | 121.8 | 120.8 | top, current |  |
| 25 | Shadowblade (2163) | 24.8 | 14.3 |  |  | 39.0 | 123.8 | 32.9 | 37.9 | 38.8 | top, top one-hand |  |
| 26 | Backbreaker of the Tiger (15264, suffix 714) | 115.9 |  |  |  | 115.9 | 113.6 | 115.1 | 118.4 | 119.0 | top |  |
| 27 | Mastersmith's Hammer (18048) | 35.0 |  |  |  | 35.0 | 118.8 | 29.5 | 32.3 | 32.7 | top one-hand |  |
| 28 | Ancient Verdict (278991) | 111.3 |  |  |  | 111.3 | 113.5 | 111.0 | 110.0 | 108.7 | top |  |
| 29 | Skullcracking Mace (18481) | 110.5 |  |  |  | 110.5 | 106.4 | 110.2 | 111.4 | 111.7 | top |  |
| 30 | Diviner Long Staff of the Tiger (15274, suffix 711) | 108.6 |  |  |  | 108.6 | 106.5 | 107.9 | 111.0 | 111.6 | top |  |
| 33 | Secare'alas, Edge of Shattering Skies (278461) | 15.2 |  |  |  | 15.2 | 100.4 | 9.4 | 12.7 | 13.1 | top one-hand |  |
| 37 | Felstriker (12590) | 0.0 | 94.4 |  |  | 94.4 | 94.4 | 94.4 | 94.4 | 94.4 | top one-hand |  |
| 39 | Swiftstrike Cudgel (11964) | 23.1 |  |  |  | 23.1 | 90.9 | 18.1 | 22.3 | 23.1 | top one-hand |  |
| 43 | Sageclaw (20070) | 82.0 |  |  |  | 82.0 | 79.0 | 82.6 | 83.3 | 83.2 | top one-hand |  |
| 47 | Grove Subjugator's Blade (287034) | 73.5 |  |  |  | 73.5 | 70.7 | 74.1 | 75.4 | 75.5 | top one-hand |  |
| 48 | Enchanted Azsharite Felbane Staff (10698) | 73.8 |  |  |  | 73.8 | 70.0 | 73.9 | 73.6 | 73.6 | unvalued: unmodelled use |  |
| 50 | Lefty's Brass Knuckle (22317) | 71.0 |  |  |  | 71.0 | 70.1 | 70.3 | 72.9 | 73.4 | top one-hand |  |
| 51 | Fist of Revelation (280077) | 20.9 |  |  |  | 20.9 | 71.2 | 17.6 | 19.3 | 19.5 | top one-hand |  |
| 54 | Deepscar Knucklebreaker (278555) | 69.1 |  |  |  | 69.1 | 67.8 | 69.4 | 69.4 | 69.0 | top one-hand |  |
| 55 | Heartseeker (12783) | 63.2 |  |  |  | 63.2 | 61.6 | 63.2 | 66.3 | 66.7 | top one-hand |  |
| 58 | The Jaw Breaker (22322) | 61.2 |  |  |  | 61.2 | 58.8 | 61.5 | 63.6 | 63.8 | top one-hand |  |
| 59 | King Mosh's Tooth (286613) | 59.8 |  |  |  | 59.8 | 59.3 | 59.2 | 61.6 | 62.0 | top one-hand |  |
| 60 | Tooth of the Matriarch (280021) | 57.7 |  |  |  | 57.7 | 57.3 | 57.2 | 60.5 | 61.2 | top one-hand |  |
| 61 | Hammer of the Titans (12796) | 59.8 |  |  |  | 59.8 | 56.7 | 59.9 | 59.6 | 59.6 | unvalued: unmodelled chance on hit |  |
| 62 | Stormstrike Hammer (19104) | 59.8 |  |  |  | 59.8 | 56.7 | 59.9 | 59.6 | 59.6 | top one-hand |  |
| 67 | Eskhandar's Right Claw (18203) | 0.0 | 40.9 |  | 17.5 | 58.4 | 58.4 | 58.4 | 58.4 | 58.4 | set partner |  |
| 88 | Unyielding Maul (18531) | 36.0 |  |  |  | 36.0 | 43.6 | 34.6 | 33.3 | 31.0 | guide |  |
| 113 | Spire of the Stoneshaper (12532) | 34.7 |  |  |  | 34.7 | 35.3 | 35.1 | 33.5 | 32.6 | unvalued: unmodelled use |  |
| 117 | Enchanted Azsharite Felbane Dagger (10697) | 33.2 |  |  |  | 33.2 | 31.5 | 33.3 | 33.1 | 33.1 | unvalued: unmodelled use |  |
| 194 | Fist of Stone (17733) | 9.1 |  |  |  | 9.1 | 10.2 | 9.2 | 8.4 | 7.9 | unvalued: unmodelled chance on hit |  |
| 206 | Fist of the Damned (10804) | 1.9 |  |  |  | 1.9 | 2.8 | 1.7 | 2.1 | 2.0 | unvalued: unmodelled chance on hit |  |
| 207 | Fist of Stone (17943) | 2.2 |  |  |  | 2.2 | 2.4 | 2.1 | 1.7 | 1.5 | unvalued: unmodelled chance on hit |  |
| 211 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 213 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 214 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 215 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 216 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 218 | Malown's Slam (13393) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 220 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (26 of 725 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skull of Burning Shadows (13524) | 12.7 |  |  |  | 12.7 | 97.2 | 6.8 | 9.8 | 10.9 | top |  |
| 2 | Scepter of Interminable Focus (22329) | 54.7 |  |  |  | 54.7 | 95.1 | 52.0 | 56.3 | 56.7 | top |  |
| 3 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 79.7 |  |  |  | 79.7 | 78.1 | 79.1 | 81.4 | 81.8 | top |  |
| 4 | Master's Rod of the Tiger (15942, suffix 699) | 79.7 |  |  |  | 79.7 | 78.1 | 79.1 | 81.4 | 81.8 | top |  |
| 5 | Eternal Rod of the Tiger (15989, suffix 699) | 79.7 |  |  |  | 79.7 | 78.1 | 79.1 | 81.4 | 81.8 | top |  |
| 6 | Cloud Stone (17737) | 7.2 |  |  |  | 7.2 | 74.8 | 2.5 | 5.8 | 6.2 | top |  |
| 7 | Elegant Scepter of the Tiger (15940, suffix 696) | 72.4 |  |  |  | 72.4 | 71.0 | 71.9 | 74.0 | 74.4 | top |  |
| 8 | Bonecaster's Star of the Tiger (15986, suffix 696) | 72.4 |  |  |  | 72.4 | 71.0 | 71.9 | 74.0 | 74.4 | top |  |
| 9 | Astral Orb of the Tiger (15987, suffix 696) | 72.4 |  |  |  | 72.4 | 71.0 | 71.9 | 74.0 | 74.4 | top |  |
| 10 | Resplendent Orb of the Tiger (15988, suffix 696) | 72.4 |  |  |  | 72.4 | 71.0 | 71.9 | 74.0 | 74.4 | top |  |
| 11 | Abjurer's Crystal of the Tiger (9944, suffix 693) | 65.2 |  |  |  | 65.2 | 63.9 | 64.7 | 66.6 | 67.0 | top |  |
| 12 | Duskwoven Branch of the Tiger (15936, suffix 693) | 65.2 |  |  |  | 65.2 | 63.9 | 64.7 | 66.6 | 67.0 | top |  |
| 13 | Mystical Orb of the Tiger (15938, suffix 693) | 65.2 |  |  |  | 65.2 | 63.9 | 64.7 | 66.6 | 67.0 | top |  |
| 14 | Councillor's Scepter of the Tiger (15939, suffix 693) | 65.2 |  |  |  | 65.2 | 63.9 | 64.7 | 66.6 | 67.0 | top |  |
| 15 | Opulent Scepter of the Tiger (15984, suffix 693) | 65.2 |  |  |  | 65.2 | 63.9 | 64.7 | 66.6 | 67.0 | top |  |
| 16 | Arachnidian Branch of the Tiger (15985, suffix 693) | 65.2 |  |  |  | 65.2 | 63.9 | 64.7 | 66.6 | 67.0 | top |  |
| 17 | Tome of Knowledge (13385) | 65.0 |  |  |  | 65.0 | 64.7 | 64.7 | 65.9 | 65.8 | top |  |
| 18 | Gossamer Rod of the Tiger (7557, suffix 690) | 57.9 |  |  |  | 57.9 | 56.8 | 57.5 | 59.2 | 59.5 | top |  |
| 19 | Bloodwoven Rod of the Tiger (15982, suffix 690) | 57.9 |  |  |  | 57.9 | 56.8 | 57.5 | 59.2 | 59.5 | top |  |
| 20 | Gaea's Scepter of the Tiger (15983, suffix 690) | 57.9 |  |  |  | 57.9 | 56.8 | 57.5 | 59.2 | 59.5 | top |  |
| 21 | Drakestone of the Falcon (10796, suffix 441) | 33.1 |  |  |  | 33.1 | 33.7 | 32.5 | 34.8 | 35.2 | top |  |
| 22 | Obsidian Bauble (18316) | 29.6 |  |  |  | 29.6 | 28.3 | 29.8 | 30.9 | 30.9 | top |  |
| 32 | Ancient Cornerstone Grimoire (17067) | 12.6 |  |  |  | 12.6 | 13.0 | 12.8 | 12.3 | 11.8 | unvalued: unmodelled use |  |
| 40 | Furbolg Medicine Pouch (16768) | 8.3 |  |  |  | 8.3 | 9.3 | 8.4 | 7.7 | 7.3 | unvalued: unmodelled use |  |
| 43 | Book of the Dead (13353) | 7.3 |  |  |  | 7.3 | 8.2 | 7.4 | 7.0 | 6.5 | unvalued: unmodelled use |  |
| 72 | Lapidis Tankard of Tidesippe (4696) | -48.9 |  |  |  | -48.9 | -49.7 | -48.0 | -51.2 | -52.0 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Ursine Twins (279251) | 0.0 | 19.7 |  |  | 19.7 | 19.7 | 19.7 | 19.7 | 19.7 | top, current | yes |
| 2 | Enraged Idol (272428) | 0.0 | 11.5 |  |  | 11.5 | 11.5 | 11.5 | 11.5 | 11.5 | top, guide |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

