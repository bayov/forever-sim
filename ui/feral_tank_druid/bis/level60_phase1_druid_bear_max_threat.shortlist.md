# Shortlist: druid_bear_max_threat

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `522484eca900f6bd1411`, in 1m18s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.5% (above 8% hit), Defense 306.0 (below 440 Defense).

Final set: hit 7.8% (below 8% hit), Defense 329.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 157.7367, Crit 42.9702, Dodge 7.4644, Strength 3.8292, Agility 2.7363, Defense 1.8093
- below 8% hit: Expertise 169.1525, Hit 92.2102, Crit 39.1605, Dodge 7.0799, Strength 3.6022, Agility 2.4250
- above 8% hit: Expertise 157.7872, Crit 42.9795, Dodge 7.4541, Strength 3.8299, Agility 2.7363, Defense 1.8082
- below 440 Defense: Expertise 156.4592, Crit 43.3066, Dodge 8.2374, Strength 3.8320, Agility 2.5951, AttackPower 1.7109
- above 440 Defense: Expertise 154.7847, Crit 43.7062, Dodge 6.9171, Strength 3.8315, Agility 2.8101, AttackPower 1.7107

## head (36 of 1247 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Roostkeeper's Visage (278273) | 320.7 |  |  |  | 320.7 | 323.2 | 320.8 | 293.1 | 293.8 | top | yes |
| 2 | Mask of the Unforgiven (13404) | 107.3 |  |  |  | 107.3 | 284.1 | 107.6 | 89.7 | 90.8 | top, current |  |
| 3 | Defias Enforcer's Mask (287019) | 266.2 |  |  |  | 266.2 | 272.1 | 266.3 | 251.4 | 248.5 | top, guide: set not in the sim |  |
| 4 | Scarlet Executioner's Guise (284086) | 130.9 |  |  |  | 130.9 | 261.9 | 131.2 | 119.5 | 117.9 | top |  |
| 5 | Mask of Festering Madness (278237) | 144.7 |  |  |  | 144.7 | 242.6 | 144.8 | 123.8 | 128.1 | top |  |
| 6 | Feralheart Cap (226792) | 212.4 |  |  | 13.4 | 225.7 | 211.3 | 225.7 | 209.1 | 211.4 | top |  |
| 7 | Grovekeeper Headdress (280986) | 168.0 |  |  | 49.2 | 217.2 | 210.6 | 217.1 | 192.0 | 193.0 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 8 | Eye of Rend (12587) | 181.1 |  |  |  | 181.1 | 215.3 | 181.2 | 167.0 | 166.2 | top |  |
| 9 | Mask of the Dreadmother (278936) | 204.4 |  |  |  | 204.4 | 193.2 | 204.4 | 176.8 | 181.9 | top |  |
| 10 | Outlaw's Collar (279253) | 202.1 |  |  |  | 202.1 | 186.0 | 202.1 | 181.1 | 184.8 | top, guide |  |
| 11 | Grovekeeper Antlers (280992) | 185.7 |  |  | 16.0 | 201.7 | 190.5 | 201.7 | 183.7 | 185.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Feralheart Faceguard (226801) | 187.5 |  |  | 13.4 | 200.9 | 189.7 | 200.9 | 177.0 | 179.3 | top, guide |  |
| 13 | Warbear Helm (252485) | 187.7 |  |  |  | 187.7 | 175.2 | 187.7 | 167.5 | 169.3 | top, guide |  |
| 14 | Tattered Leather Hood (18698) | 93.6 |  |  |  | 93.6 | 178.2 | 93.8 | 77.1 | 78.1 | top, guide |  |
| 15 | Grovekeeper Cowl (280998) | 76.5 |  |  | 1.2 | 77.7 | 165.7 | 77.9 | 60.9 | 59.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 16 | Supreme Crown of the Tiger (15439, suffix 723) | 159.6 |  |  |  | 159.6 | 149.4 | 159.6 | 146.3 | 148.9 | top |  |
| 17 | Shadowcraft Cap (16707) | 139.2 |  |  | 18.7 | 157.9 | 147.8 | 157.9 | 140.1 | 143.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Ragefury Eyepatch (11735) | 156.0 |  |  |  | 156.0 | 145.8 | 156.0 | 144.2 | 143.7 | top |  |
| 19 | Adventurer's Bandana of the Tiger (10261, suffix 720) | 152.5 |  |  |  | 152.5 | 142.9 | 152.5 | 139.5 | 142.0 | top |  |
| 20 | Mighty Helmet of the Tiger (10150, suffix 720) | 152.2 |  |  |  | 152.2 | 142.6 | 152.2 | 139.4 | 141.8 | top |  |
| 21 | Grand Crown of the Tiger (15193, suffix 720) | 152.2 |  |  |  | 152.2 | 142.6 | 152.2 | 139.4 | 141.8 | top |  |
| 22 | Nightshade Helmet of the Tiger (10226, suffix 720) | 151.7 |  |  |  | 151.7 | 142.1 | 151.7 | 139.0 | 141.4 | top |  |
| 23 | Blue Suede Hat (252482) | 150.9 |  |  |  | 150.9 | 141.3 | 151.0 | 137.3 | 139.4 | top |  |
| 24 | Ghostshroud (11925) | 147.1 |  |  |  | 147.1 | 136.7 | 147.1 | 130.6 | 133.4 | top |  |
| 25 | Peerless Headband of the Tiger (15430, suffix 717) | 144.6 |  |  |  | 144.6 | 135.5 | 144.6 | 132.2 | 134.5 | top |  |
| 35 | Feralheart Cowl (226773) | 107.6 |  |  | 13.4 | 120.9 | 115.1 | 121.0 | 106.9 | 105.8 | set partner |  |
| 41 | Feralheart Headdress (226786) | 104.9 |  |  | 13.4 | 118.2 | 112.7 | 118.3 | 104.1 | 103.0 | set partner |  |
| 42 | Bone Ring Helm (14539) | 117.9 |  |  |  | 117.9 | 111.7 | 117.9 | 97.4 | 98.6 | guide |  |
| 52 | Wildheart Cowl (16720) | 73.6 |  |  | 20.2 | 93.8 | 91.6 | 93.8 | 81.2 | 79.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Stormrage Cover (16900) | 72.7 |  |  |  | 72.7 | 71.0 | 72.7 | 55.2 | 53.4 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Grovekeeper Cover (280977) | 69.4 |  |  | 0.5 | 69.9 | 67.6 | 70.0 | 53.8 | 52.3 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 88 | Dreadmist Mask (16698) | 40.7 |  |  | 3.1 | 43.8 | 42.2 | 43.9 | 36.0 | 35.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Devout Crown (16693) | 36.5 |  |  | 3.1 | 39.6 | 38.4 | 39.6 | 32.1 | 31.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Magister's Crown (16686) | 34.1 |  |  | 3.1 | 37.2 | 36.4 | 37.2 | 30.4 | 29.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Twilight Cultist Cowl (20408) | 16.6 |  |  |  | 16.6 | 16.7 | 16.6 | 11.6 | 10.9 | unvalued: set not in the sim |  |
| 129 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (33 of 617 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Great Bear's Mark (278323) | 231.1 |  |  |  | 231.1 | 238.3 | 231.1 | 223.2 | 223.4 | top | yes |
| 2 | Gorget of Remorse (278475) | 156.7 |  |  |  | 156.7 | 202.5 | 156.8 | 153.6 | 152.9 | top |  |
| 3 | Onyxia Tooth Pendant (18404) | 77.8 |  |  |  | 77.8 | 161.4 | 77.9 | 74.6 | 76.3 | top |  |
| 4 | Horn of Ve'han (275736) | 23.1 |  |  |  | 23.1 | 140.3 | 23.3 | 17.2 | 19.0 | top, guide |  |
| 5 | Beads of Ogre Might (22150) | 51.0 |  |  |  | 51.0 | 138.5 | 51.1 | 49.6 | 49.7 | top, current |  |
| 6 | Skywarden Pendant (278298) | 49.2 |  |  |  | 49.2 | 134.7 | 49.3 | 45.4 | 48.3 | top |  |
| 7 | Star of Mystaria (12103) | 10.3 |  |  |  | 10.3 | 127.7 | 10.5 | 9.1 | 9.1 | top |  |
| 8 | Sentimental Locket (276740) | 28.2 |  |  |  | 28.2 | 117.4 | 28.3 | 28.1 | 28.0 | top |  |
| 9 | Pendant of Celerity (22340) | 28.8 |  |  |  | 28.8 | 116.5 | 28.9 | 27.2 | 29.3 | top |  |
| 10 | Everstaring Abomination Eye (284097) | 17.2 |  |  |  | 17.2 | 106.4 | 17.3 | 14.7 | 14.8 | top |  |
| 11 | Seed of Unreason (278271) | 104.4 |  |  |  | 104.4 | 96.9 | 104.4 | 104.8 | 105.2 | top |  |
| 12 | Riptide Pendant (278933) | 105.0 |  |  |  | 105.0 | 96.9 | 105.0 | 103.5 | 104.0 | top |  |
| 13 | Amulet of the Darkmoon (19491) | 102.5 |  |  |  | 102.5 | 93.1 | 102.5 | 98.0 | 102.2 | top, guide |  |
| 14 | Nacreous Shell Necklace (22403) | 12.3 |  |  |  | 12.3 | 102.2 | 12.5 | 11.1 | 11.2 | top |  |
| 15 | Mark of Fordring (15411) | 87.4 |  |  |  | 87.4 | 81.0 | 87.4 | 87.8 | 88.2 | top |  |
| 16 | Eskhandar's Collar (18205) | 67.6 |  |  | 12.7 | 80.3 | 74.3 | 80.3 | 78.8 | 78.1 | top |  |
| 17 | Artifact Seeker's Pendant (277202) | 73.5 |  |  |  | 73.5 | 67.2 | 73.5 | 69.8 | 71.7 | top |  |
| 18 | Prismatic Pendant of the Tiger (12048, suffix 698) | 69.5 |  |  |  | 69.5 | 63.9 | 69.5 | 68.1 | 70.2 | top |  |
| 19 | Oath of Elune (278538) | 69.2 |  |  |  | 69.2 | 65.1 | 69.2 | 62.7 | 63.4 | top |  |
| 20 | Vermilion Necklace of the Tiger (12027, suffix 696) | 65.7 |  |  |  | 65.7 | 60.3 | 65.7 | 64.3 | 66.4 | top |  |
| 21 | Granite Necklace of the Tiger (12036, suffix 696) | 65.7 |  |  |  | 65.7 | 60.3 | 65.7 | 64.3 | 66.4 | top |  |
| 22 | Imperial Jewel (11933) | 64.5 |  |  |  | 64.5 | 60.2 | 64.5 | 63.1 | 63.2 | top |  |
| 23 | Jungle Necklace of the Tiger (12046, suffix 695) | 62.9 |  |  |  | 62.9 | 57.8 | 62.9 | 61.7 | 63.6 | top |  |
| 24 | Will of the Martyr (17044) | 63.5 |  |  |  | 63.5 | 59.2 | 63.5 | 61.7 | 61.9 | top |  |
| 25 | Shockseed Amulet (278546) | 60.5 |  |  |  | 60.5 | 55.2 | 60.5 | 58.8 | 59.0 | top |  |
| 26 | Selenium Chain of the Tiger (12025, suffix 693) | 59.1 |  |  |  | 59.1 | 54.2 | 59.1 | 57.8 | 59.8 | top |  |
| 27 | Quicksilver Pendant of the Tiger (12026, suffix 693) | 59.1 |  |  |  | 59.1 | 54.2 | 59.1 | 57.8 | 59.8 | top |  |
| 28 | Marble Necklace of the Tiger (12034, suffix 693) | 59.1 |  |  |  | 59.1 | 54.2 | 59.1 | 57.8 | 59.8 | top |  |
| 29 | Obsidian Pendant of the Tiger (12035, suffix 693) | 59.1 |  |  |  | 59.1 | 54.2 | 59.1 | 57.8 | 59.8 | top |  |
| 34 | Evil Eye Pendant (18381) | 53.7 |  |  |  | 53.7 | 49.6 | 53.7 | 46.1 | 51.8 | guide |  |
| 47 | Talisman of Evasion (13177) | 40.2 |  |  |  | 40.2 | 37.8 | 40.2 | 35.1 | 37.6 | guide |  |
| 52 | Medallion of Grand Marshal Morris (13091) | 26.7 |  |  |  | 26.7 | 26.6 | 26.6 | 17.5 | 21.1 | guide |  |
| 73 | Lei of Lilies (1315) | 12.0 |  |  |  | 12.0 | 10.8 | 12.0 | 10.2 | 10.3 | unvalued: unmodelled use |  |

## shoulder (38 of 1108 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Truestrike Shoulders (12927) | 89.4 |  |  |  | 89.4 | 222.0 | 89.6 | 77.0 | 75.7 | top, current |  |
| 2 | Grovekeeper Spaulders (280987) | 161.2 |  |  | 49.2 | 210.4 | 202.1 | 210.4 | 186.5 | 189.9 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Spaulders of Lost Paths (278421) | 116.8 |  |  |  | 116.8 | 199.7 | 116.9 | 100.0 | 101.1 | top |  |
| 4 | Twin Fang Mantle (278660) | 161.5 |  |  |  | 161.5 | 196.9 | 161.5 | 144.6 | 146.1 | top | yes |
| 5 | Wyrmhide Spaulders (12082) | 52.4 |  |  |  | 52.4 | 187.5 | 52.6 | 43.2 | 41.8 | top |  |
| 6 | Highlander's Leather Shoulders (20059) | 168.2 |  |  | 14.6 | 182.8 | 171.7 | 182.8 | 162.5 | 164.8 | top |  |
| 7 | Theramore Pauldrons (271955) | 170.6 |  |  |  | 170.6 | 156.9 | 170.6 | 153.0 | 157.7 | top |  |
| 8 | Grovekeeper Mantle (280993) | 149.6 |  |  | 16.0 | 165.6 | 157.0 | 165.6 | 149.1 | 149.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Death's Clutch (14503) | 113.4 |  |  |  | 113.4 | 161.5 | 113.5 | 99.8 | 100.6 | top |  |
| 10 | Feralheart Spaulders (226778) | 55.7 |  |  | 13.4 | 69.1 | 158.4 | 69.2 | 56.3 | 54.9 | top |  |
| 11 | Highlander's Lizardhide Shoulders (20060) | 151.9 |  |  | 3.2 | 155.1 | 146.1 | 155.1 | 136.0 | 137.0 | top |  |
| 12 | Feralheart Pauldrons (226798) | 138.4 |  |  | 13.4 | 151.7 | 144.5 | 151.7 | 131.2 | 133.3 | top, guide |  |
| 13 | Feralheart Epaulets (226790) | 136.6 |  |  | 13.4 | 150.0 | 141.6 | 150.0 | 136.1 | 137.1 | top |  |
| 14 | Grovekeeper Spaulders (273898) | 147.7 |  |  |  | 147.7 | 140.1 | 147.7 | 125.9 | 128.9 | top, guide |  |
| 15 | Golden Mantle of the Dawn (19058) | 138.4 |  |  |  | 138.4 | 129.5 | 138.4 | 122.9 | 124.0 | top |  |
| 16 | Auroral Epaulets (278607) | 47.3 |  |  |  | 47.3 | 138.1 | 47.5 | 35.8 | 34.1 | top |  |
| 17 | Grovekeeper Mantle (273890) | 138.0 |  |  |  | 138.0 | 130.1 | 138.0 | 122.7 | 123.2 | top |  |
| 18 | Shadowcraft Spaulders (16708) | 105.0 |  |  | 18.7 | 123.7 | 133.9 | 123.7 | 108.7 | 112.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Dreamless Sky Epaulets (278441) | 42.4 |  |  |  | 42.4 | 131.5 | 42.5 | 34.3 | 33.6 | top |  |
| 20 | Dark Warder's Pauldrons (22241) | 129.4 |  |  |  | 129.4 | 120.8 | 129.4 | 115.9 | 118.3 | top |  |
| 21 | Flamescarred Shoulders (18374) | 126.2 |  |  |  | 126.2 | 118.6 | 126.2 | 111.3 | 112.2 | top |  |
| 22 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 123.6 |  |  |  | 123.6 | 116.1 | 123.6 | 112.0 | 113.7 | top |  |
| 23 | Supreme Shoulders of the Tiger (15441, suffix 708) | 123.6 |  |  |  | 123.6 | 116.1 | 123.6 | 112.0 | 113.7 | top |  |
| 24 | Mighty Spaulders of the Tiger (10153, suffix 705) | 116.7 |  |  |  | 116.7 | 109.8 | 116.8 | 105.4 | 106.9 | top |  |
| 25 | Nightshade Spaulders of the Tiger (10228, suffix 705) | 115.7 |  |  |  | 115.7 | 108.8 | 115.7 | 104.7 | 106.2 | top |  |
| 26 | Defias Enforcer's Shoulderpads (276741) | 115.6 |  |  |  | 115.6 | 109.3 | 115.6 | 104.2 | 103.3 | top, unvalued: set not in the sim |  |
| 27 | Grand Shoulders of the Tiger (15693, suffix 705) | 115.4 |  |  |  | 115.4 | 108.5 | 115.4 | 104.5 | 106.0 | top |  |
| 28 | Peerless Shoulders of the Tiger (15432, suffix 705) | 115.2 |  |  |  | 115.2 | 108.3 | 115.2 | 104.3 | 105.8 | top |  |
| 36 | Stormshroud Shoulders (15058) | 98.4 |  |  | 7.7 | 106.1 | 100.4 | 106.1 | 94.9 | 92.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 39 | Atal'ai Spaulders of the Bear (10783, suffix 1215) | 101.2 |  |  |  | 101.2 | 96.4 | 101.2 | 87.8 | 86.6 | guide |  |
| 56 | Wildheart Spaulders (16718) | 46.4 |  |  | 20.2 | 66.6 | 65.8 | 66.6 | 55.2 | 53.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Grovekeeper Shoulderpads (280999) | 64.9 |  |  | 1.2 | 66.2 | 64.3 | 66.2 | 51.8 | 49.9 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 58 | Feralheart Mantle (226785) | 52.3 |  |  | 13.4 | 65.7 | 64.4 | 65.7 | 52.9 | 51.5 | set partner |  |
| 61 | Grovekeeper Pauldrons (280976) | 60.8 |  |  | 0.5 | 61.4 | 59.5 | 61.4 | 46.8 | 45.4 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 90 | Dreadmist Mantle (16701) | 37.0 |  |  | 3.1 | 40.1 | 38.4 | 40.1 | 32.8 | 32.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Magister's Mantle (16689) | 26.5 |  |  | 3.1 | 29.6 | 29.2 | 29.6 | 23.9 | 23.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Devout Mantle (16695) | 22.9 |  |  | 3.1 | 26.0 | 25.9 | 26.0 | 20.7 | 20.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Twilight Cultist Mantle (20406) | 15.3 |  |  |  | 15.3 | 15.3 | 15.3 | 10.6 | 10.0 | unvalued: set not in the sim |  |

## back (32 of 1470 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Unerring (278412) | 105.9 |  |  |  | 105.9 | 189.6 | 106.0 | 98.6 | 99.6 | top | yes |
| 2 | Eskhandar's Pelt (18204) | 75.9 |  |  | 12.7 | 88.6 | 173.8 | 88.8 | 82.1 | 82.1 | top |  |
| 3 | Howler's Furs (272414) | 71.2 |  |  |  | 71.2 | 158.2 | 71.3 | 65.9 | 65.5 | top, current |  |
| 4 | Astral Veil (278539) | 31.7 |  |  |  | 31.7 | 130.1 | 31.8 | 25.9 | 25.4 | top |  |
| 5 | Stalwart Cloak (272415) | 36.3 |  |  |  | 36.3 | 125.1 | 36.5 | 28.0 | 27.5 | top, guide |  |
| 6 | Omenfur Pelt (278962) | 82.7 |  |  |  | 82.7 | 120.5 | 82.8 | 73.2 | 76.7 | top |  |
| 7 | Decayer's Drape (278270) | 27.9 |  |  |  | 27.9 | 117.6 | 28.0 | 22.4 | 21.3 | top |  |
| 8 | Cloak of Flames (3475) | 17.7 |  |  |  | 17.7 | 108.4 | 17.8 | 12.9 | 12.1 | top |  |
| 9 | Arcanoweave Cloak (272411) | 17.7 |  |  |  | 17.7 | 108.4 | 17.9 | 14.1 | 13.5 | top |  |
| 10 | Drape of the Black Thorn (278215) | 102.1 |  |  |  | 102.1 | 94.6 | 102.1 | 95.2 | 95.2 | top |  |
| 11 | Shroud of Bygone Thrones (278514) | 100.2 |  |  |  | 100.2 | 93.0 | 100.2 | 92.8 | 94.7 | top |  |
| 12 | Cloak of the Honor Guard (20073) | 98.5 |  |  |  | 98.5 | 92.1 | 98.5 | 91.8 | 92.4 | top |  |
| 13 | Phantom Commander Cloak (278259) | 90.5 |  |  |  | 90.5 | 82.7 | 90.5 | 83.4 | 87.5 | top |  |
| 14 | Cape of the Black Baron (13340) | 87.1 |  |  |  | 87.1 | 80.4 | 87.1 | 81.4 | 84.1 | top |  |
| 15 | Shroud of Domination (22337) | 86.8 |  |  |  | 86.8 | 81.9 | 86.8 | 81.7 | 81.3 | top |  |
| 16 | Pale Moon Cloak (18734) | 61.2 |  |  |  | 61.2 | 84.9 | 61.2 | 55.4 | 55.1 | top |  |
| 17 | Stoneskin Gargoyle Cape (13397) | 81.0 |  |  |  | 81.0 | 75.0 | 81.0 | 72.5 | 73.9 | top, guide |  |
| 18 | Windserpent Scaled Cloak (284866) | 36.8 |  |  |  | 36.8 | 79.1 | 36.8 | 32.6 | 34.4 | top |  |
| 19 | Shifting Cloak (18511) | 76.4 |  |  |  | 76.4 | 69.8 | 76.4 | 69.5 | 71.4 | top |  |
| 20 | Phantasmal Cloak (18689) | 76.0 |  |  |  | 76.0 | 71.6 | 76.0 | 68.7 | 68.3 | top |  |
| 21 | Master's Cloak of the Tiger (10249, suffix 696) | 75.9 |  |  |  | 75.9 | 70.6 | 76.0 | 71.4 | 73.1 | top |  |
| 22 | Adventurer's Cape of the Tiger (10258, suffix 696) | 75.9 |  |  |  | 75.9 | 70.6 | 76.0 | 71.4 | 73.1 | top |  |
| 23 | Masterwork Cape of the Tiger (10267, suffix 696) | 75.9 |  |  |  | 75.9 | 70.6 | 76.0 | 71.4 | 73.1 | top |  |
| 24 | Supreme Cape of the Tiger (15437, suffix 696) | 75.9 |  |  |  | 75.9 | 70.6 | 76.0 | 71.4 | 73.1 | top |  |
| 25 | Fel Cape (279269) | 75.7 |  |  |  | 75.7 | 69.9 | 75.7 | 69.1 | 69.2 | top |  |
| 26 | Cloak of the Tidemistress (276737) | 30.6 |  |  |  | 30.6 | 74.2 | 30.7 | 23.7 | 23.4 | top |  |
| 27 | Horseman's Unyielding Shroud (284100) | 73.7 |  |  |  | 73.7 | 69.3 | 73.7 | 67.8 | 67.5 | top, unvalued: set not in the sim |  |
| 28 | Chromatic Cloak (18509) | 73.2 |  |  |  | 73.2 | 67.9 | 73.2 | 66.8 | 66.4 | top |  |
| 29 | Predator's Shroud (287044) | 71.9 |  |  |  | 71.9 | 66.2 | 71.9 | 64.6 | 66.3 | top |  |
| 31 | Blackveil Cape (11626) | 71.3 |  |  |  | 71.3 | 65.6 | 71.3 | 66.2 | 68.8 | top |  |
| 79 | Redoubt Cloak (18495) | 42.9 |  |  |  | 42.9 | 41.6 | 42.9 | 31.0 | 33.2 | guide |  |
| 88 | Cloak of Warding (18413) | 32.7 |  |  |  | 32.7 | 32.6 | 32.7 | 21.0 | 22.0 | guide |  |

## chest (36 of 1835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 148.0 |  |  |  | 148.0 | 319.5 | 148.3 | 127.4 | 131.7 | top | yes |
| 2 | Breastplate of Bloodthirst (12757) | 220.4 |  |  |  | 220.4 | 296.0 | 220.6 | 197.4 | 201.7 | top |  |
| 3 | Dawn Armor (252483) | 194.9 |  |  |  | 194.9 | 270.6 | 195.1 | 174.9 | 181.1 | top |  |
| 4 | Timbermaw Tunic (252484) | 267.9 |  |  |  | 267.9 | 251.2 | 267.9 | 250.8 | 253.0 | top, current |  |
| 5 | Vest of the Lightless Sky (278509) | 260.4 |  |  |  | 260.4 | 243.0 | 260.4 | 238.2 | 240.6 | top |  |
| 6 | Grovekeeper Armor (280988) | 194.8 |  |  | 49.2 | 244.0 | 234.0 | 244.0 | 215.3 | 218.6 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 7 | Tunic of the Restless (278449) | 162.4 |  |  |  | 162.4 | 241.2 | 162.5 | 138.2 | 142.7 | top |  |
| 8 | Feralheart Tunic (226795) | 214.9 |  |  | 13.4 | 228.2 | 214.4 | 228.2 | 208.8 | 210.6 | top |  |
| 9 | Grovekeeper Leathers (280994) | 205.4 |  |  | 16.0 | 221.4 | 208.6 | 221.4 | 199.2 | 201.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Dreambound Husk (278429) | 221.2 |  |  |  | 221.2 | 212.0 | 221.2 | 192.2 | 194.2 | top |  |
| 11 | Feralheart Armor (226804) | 203.6 |  |  | 13.4 | 217.0 | 205.6 | 217.0 | 188.3 | 190.7 | top, guide |  |
| 12 | Shadowcraft Tunic (16721) | 134.4 |  |  | 18.7 | 153.1 | 216.1 | 153.2 | 132.8 | 136.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Robes of Dark Summons (280057) | 47.2 |  |  |  | 47.2 | 208.4 | 47.4 | 37.6 | 36.8 | top |  |
| 14 | Tombstone Breastplate (13944) | 192.5 |  |  |  | 192.5 | 180.7 | 192.5 | 177.0 | 176.0 | top |  |
| 15 | Grovekeeper Vest (281000) | 82.8 |  |  | 1.2 | 84.0 | 190.5 | 84.2 | 64.7 | 62.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 16 | Cadaverous Armor (14637) | 163.9 |  |  | 7.4 | 171.3 | 163.9 | 171.3 | 156.1 | 153.7 | top |  |
| 17 | Defias Enforcer's Chest (287020) | 168.4 |  |  |  | 168.4 | 157.1 | 168.4 | 150.8 | 153.9 | top, unvalued: set not in the sim |  |
| 18 | Adventurer's Tunic of the Tiger (10264, suffix 723) | 168.3 |  |  |  | 168.3 | 158.2 | 168.3 | 152.4 | 154.6 | top |  |
| 19 | Supreme Breastplate of the Tiger (15442, suffix 723) | 168.3 |  |  |  | 168.3 | 158.2 | 168.3 | 152.4 | 154.6 | top |  |
| 20 | Mighty Tunic of the Tiger (10151, suffix 723) | 167.7 |  |  |  | 167.7 | 157.6 | 167.8 | 152.0 | 154.3 | top |  |
| 21 | Nightshade Tunic of the Tiger (10220, suffix 723) | 167.0 |  |  |  | 167.0 | 156.9 | 167.0 | 151.5 | 153.8 | top |  |
| 22 | Songbird Blouse (13378) | 164.1 |  |  |  | 164.1 | 155.7 | 164.1 | 139.9 | 143.0 | top, guide |  |
| 23 | Nightbrace Tunic (12603) | 164.0 |  |  |  | 164.0 | 155.7 | 164.0 | 146.7 | 145.8 | top |  |
| 24 | Spiderchitin Wrap (280016) | 144.7 |  | 17.3 |  | 162.0 | 155.0 | 162.0 | 143.5 | 141.8 | top |  |
| 25 | Mixologist's Tunic (12793) | 160.0 |  |  |  | 160.0 | 150.6 | 160.0 | 142.7 | 143.3 | top |  |
| 26 | Grand Breastplate of the Tiger (15195, suffix 720) | 159.9 |  |  |  | 159.9 | 150.3 | 159.9 | 144.7 | 146.8 | top |  |
| 27 | Peerless Armor of the Tiger (15433, suffix 720) | 159.3 |  |  |  | 159.3 | 149.8 | 159.3 | 144.3 | 146.4 | top |  |
| 31 | Stormshroud Armor (15056) | 136.4 |  |  | 7.7 | 144.1 | 136.2 | 144.1 | 132.5 | 130.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 52 | Feralheart Embrace (226783) | 81.4 |  |  | 13.4 | 94.7 | 92.4 | 94.7 | 73.9 | 71.8 | set partner |  |
| 54 | Feralheart Vest (226776) | 79.4 |  |  | 13.4 | 92.8 | 90.5 | 92.8 | 75.4 | 73.0 | set partner |  |
| 56 | Wildheart Vest (16706) | 63.3 |  |  | 20.2 | 83.5 | 82.4 | 83.5 | 67.5 | 65.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Grovekeeper Chestguard (280974) | 80.8 |  |  | 0.5 | 81.4 | 79.0 | 81.4 | 62.1 | 60.2 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 95 | Dreadmist Robe (16700) | 49.5 |  |  | 3.1 | 52.6 | 50.6 | 52.6 | 42.4 | 41.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Devout Robe (16690) | 41.2 |  |  | 3.1 | 44.3 | 43.1 | 44.3 | 35.4 | 34.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Magister's Robes (16688) | 37.7 |  |  | 3.1 | 40.8 | 40.1 | 40.9 | 32.8 | 31.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Twilight Cultist Robe (20407) | 20.3 |  |  |  | 20.3 | 20.4 | 20.3 | 14.1 | 13.3 | unvalued: set not in the sim |  |

## wrist (30 of 952 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Bindings (278300) | 231.7 |  |  |  | 231.7 | 238.2 | 231.8 | 215.7 | 215.5 | top | yes |
| 2 | Blackmist Armguards (12966) | 56.8 |  |  |  | 56.8 | 144.8 | 56.9 | 48.1 | 47.3 | top, guide |  |
| 3 | Forest Stalker's Bracers (19587) | 126.6 |  |  |  | 126.6 | 117.2 | 126.6 | 115.6 | 118.8 | top, current |  |
| 4 | Dreamsap Wristguards (278542) | 35.7 |  |  |  | 35.7 | 125.6 | 35.8 | 27.6 | 26.7 | top |  |
| 5 | Black Court Bindings (279047) | 35.2 |  |  |  | 35.2 | 124.1 | 35.4 | 29.3 | 28.8 | top |  |
| 6 | Bands of the Abyss (278435) | 109.7 |  |  |  | 109.7 | 101.5 | 109.7 | 98.2 | 100.8 | top |  |
| 7 | Forest Stalker's Bracers (19589) | 109.3 |  |  |  | 109.3 | 101.2 | 109.3 | 99.7 | 102.6 | top |  |
| 8 | Feralheart Bands (226788) | 92.1 |  |  | 13.4 | 105.5 | 99.8 | 105.5 | 96.6 | 97.6 | top |  |
| 9 | Feralheart Wristguards (226796) | 90.2 |  |  | 13.4 | 103.5 | 98.4 | 103.5 | 91.2 | 92.6 | top, guide |  |
| 10 | Bracers of the Eclipse (18375) | 99.5 |  |  |  | 99.5 | 92.8 | 99.5 | 90.3 | 91.7 | top |  |
| 11 | Wristguards of Renown (22204) | 93.6 |  |  |  | 93.6 | 87.2 | 93.6 | 84.4 | 85.9 | top |  |
| 12 | Shadowcraft Bracers (16710) | 68.3 |  |  | 18.7 | 87.0 | 81.5 | 87.0 | 77.9 | 80.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Yeti Hide Bracers (19113) | 86.1 |  |  |  | 86.1 | 80.3 | 86.1 | 76.3 | 77.3 | top |  |
| 14 | Warpwood Bracers (270124) | 84.4 |  |  |  | 84.4 | 79.1 | 84.4 | 77.3 | 78.7 | top |  |
| 15 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 83.6 |  |  |  | 83.6 | 78.3 | 83.6 | 76.8 | 78.1 | top |  |
| 16 | Mighty Armsplints of the Tiger (10147, suffix 696) | 83.3 |  |  |  | 83.3 | 78.0 | 83.3 | 76.6 | 78.0 | top |  |
| 17 | Supreme Bracers of the Tiger (15436, suffix 696) | 83.3 |  |  |  | 83.3 | 78.0 | 83.3 | 76.6 | 78.0 | top |  |
| 18 | Cinderhide Armsplints of the Tiger (11764, suffix 693) | 82.3 |  |  |  | 82.3 | 77.3 | 82.3 | 74.4 | 75.3 | top |  |
| 19 | Wild Wristguards (275739) | 81.9 |  |  |  | 81.9 | 77.9 | 81.9 | 74.6 | 73.8 | top |  |
| 20 | Deepfury Bracers (13120) | 79.5 |  |  |  | 79.5 | 73.4 | 79.5 | 71.1 | 73.6 | top |  |
| 21 | Blue Suede Bracers (252559) | 79.2 |  |  |  | 79.2 | 74.8 | 79.2 | 72.3 | 72.3 | top |  |
| 22 | Nightshade Armguards of the Tiger (10223, suffix 693) | 76.5 |  |  |  | 76.5 | 71.7 | 76.5 | 70.0 | 71.2 | top |  |
| 23 | Grand Armguards of the Tiger (15188, suffix 693) | 76.2 |  |  |  | 76.2 | 71.4 | 76.2 | 69.8 | 71.0 | top |  |
| 33 | Wildheart Bracers (16714) | 38.8 |  |  | 20.2 | 59.0 | 58.2 | 59.0 | 53.7 | 52.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Malefic Bracers (18700) | 58.6 |  |  |  | 58.6 | 54.9 | 58.6 | 47.5 | 48.9 | guide |  |
| 42 | Feralheart Wraps (226775) | 32.6 |  |  | 13.4 | 46.0 | 45.1 | 46.0 | 38.5 | 37.7 | set partner |  |
| 43 | Feralheart Bindings (226782) | 32.1 |  |  | 13.4 | 45.5 | 44.6 | 45.5 | 37.9 | 37.1 | set partner |  |
| 62 | Dreadmist Bracers (16703) | 22.8 |  |  | 3.1 | 25.9 | 24.8 | 25.9 | 21.5 | 21.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Devout Bracers (16697) | 18.8 |  |  | 3.1 | 21.9 | 21.1 | 21.9 | 18.0 | 17.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Magister's Bindings (16683) | 17.6 |  |  | 3.1 | 20.7 | 20.3 | 20.7 | 17.2 | 16.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (32 of 1164 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 290.5 |  |  | 49.2 | 339.7 | 345.6 | 339.7 | 318.5 | 318.5 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Grovekeeper Gauntlets (273897) | 264.5 |  |  |  | 264.5 | 269.7 | 264.6 | 245.3 | 245.2 | top, guide |  |
| 3 | Gloves of Bitter Service (278464) | 136.1 |  |  |  | 136.1 | 221.9 | 136.2 | 116.5 | 118.4 | top |  |
| 4 | Devilsaur Gauntlets (15063) | 129.0 |  |  | 61.6 | 190.6 | 182.9 | 190.6 | 181.1 | 180.4 | top, current | yes |
| 5 | Stormshroud Gloves (21278) | 73.1 |  |  | 7.7 | 80.8 | 167.9 | 80.9 | 72.3 | 71.4 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 6 | Theramore Gloves (271948) | 166.8 |  |  |  | 166.8 | 154.1 | 166.8 | 150.4 | 155.0 | top |  |
| 7 | Timbermaw Brawlers (19049) | 158.0 |  |  |  | 158.0 | 147.8 | 158.0 | 145.8 | 147.7 | top |  |
| 8 | Godhunter Grips (278390) | 158.0 |  |  |  | 158.0 | 147.7 | 158.0 | 143.1 | 144.9 | top |  |
| 9 | Theramore Gloves (271949) | 144.4 |  |  |  | 144.4 | 133.5 | 144.4 | 130.3 | 134.2 | top |  |
| 10 | Feralheart Grips (226802) | 128.3 |  |  | 13.4 | 141.6 | 135.3 | 141.6 | 124.5 | 126.1 | top, guide |  |
| 11 | Grovekeeper Mitts (273889) | 133.1 |  |  |  | 133.1 | 124.5 | 133.1 | 119.4 | 121.4 | top |  |
| 12 | Feralheart Fists (226793) | 119.5 |  |  | 13.4 | 132.9 | 125.4 | 132.9 | 121.0 | 122.5 | top |  |
| 13 | Shadowcraft Gloves (16712) | 112.6 |  |  | 18.7 | 131.2 | 123.6 | 131.2 | 119.0 | 121.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Slaghide Gauntlets of the Tiger (13258, suffix 710) | 131.1 |  |  |  | 131.1 | 123.0 | 131.1 | 118.1 | 119.7 | top, guide |  |
| 15 | Grimm's Packing Gloves (276395) | 39.6 |  |  |  | 39.6 | 127.9 | 39.7 | 31.6 | 31.3 | top |  |
| 16 | Panic Hands (260211) | 127.6 |  |  |  | 127.6 | 119.1 | 127.6 | 115.4 | 117.3 | top |  |
| 17 | Gargoyle Slashers (13957) | 124.2 |  |  |  | 124.2 | 116.6 | 124.2 | 113.8 | 113.1 | top |  |
| 18 | Cadaverous Gloves (14640) | 116.6 |  |  | 7.4 | 124.0 | 118.3 | 124.0 | 113.0 | 111.9 | top |  |
| 19 | Compound Gloves (287018) | 35.0 |  |  |  | 35.0 | 123.6 | 35.1 | 28.3 | 27.9 | top |  |
| 20 | Dreadmist Wraps (16705) | 30.9 |  |  | 3.1 | 34.0 | 123.4 | 34.1 | 27.6 | 27.1 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Adventurer's Gloves of the Tiger (10260, suffix 707) | 115.6 |  |  |  | 115.6 | 108.4 | 115.6 | 105.7 | 107.4 | top |  |
| 22 | Supreme Gloves of the Tiger (15438, suffix 707) | 115.6 |  |  |  | 115.6 | 108.4 | 115.6 | 105.7 | 107.4 | top |  |
| 23 | Mighty Gauntlets of the Tiger (10149, suffix 707) | 114.8 |  |  |  | 114.8 | 107.6 | 114.8 | 105.2 | 106.9 | top |  |
| 24 | Skul's Fingerbone Claws (13395) | 112.1 |  |  |  | 112.1 | 106.7 | 112.1 | 101.9 | 100.8 | top |  |
| 25 | Grand Gauntlets of the Tiger (15192, suffix 705) | 110.7 |  |  |  | 110.7 | 103.8 | 110.7 | 101.2 | 102.9 | top |  |
| 37 | Grovekeeper Handguards (280965) | 96.4 |  |  | 0.5 | 96.9 | 91.4 | 97.0 | 84.8 | 84.1 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 61 | Feralheart Hands (226777) | 46.8 |  |  | 13.4 | 60.1 | 58.7 | 60.2 | 49.8 | 48.7 | set partner |  |
| 64 | Grovekeeper Grips (281003) | 57.9 |  |  | 1.2 | 59.1 | 57.0 | 59.2 | 46.6 | 45.5 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 68 | Feralheart Gauntlets (226784) | 42.6 |  |  | 13.4 | 56.0 | 54.9 | 56.0 | 45.8 | 44.7 | set partner |  |
| 75 | Wildheart Gloves (16717) | 28.5 |  |  | 20.2 | 48.7 | 48.9 | 48.7 | 40.5 | 39.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Magister's Gloves (16684) | 25.2 |  |  | 3.1 | 28.4 | 27.5 | 28.4 | 23.1 | 22.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Devout Gloves (16692) | 24.7 |  |  | 3.1 | 27.8 | 26.9 | 27.8 | 22.4 | 21.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (33 of 965 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Winterhide Cinch (278616) | 277.7 |  |  |  | 277.7 | 279.3 | 277.7 | 263.6 | 263.8 | top | yes |
| 2 | Wildkeeper's Cord (278204) | 53.4 |  |  |  | 53.4 | 187.7 | 53.6 | 41.4 | 40.3 | top |  |
| 3 | Feralheart Girdle (226789) | 107.1 |  |  | 13.4 | 120.5 | 177.6 | 120.6 | 109.1 | 110.2 | top, guide |  |
| 4 | Shifter's Belt (272396) | 160.2 |  |  |  | 160.2 | 148.2 | 160.2 | 146.5 | 150.6 | top, current |  |
| 5 | Highlander's Leather Girdle (20045) | 140.0 |  |  | 14.6 | 154.6 | 146.3 | 154.6 | 144.3 | 143.5 | top |  |
| 6 | Cord of Ancient Burden (278497) | 154.4 |  |  |  | 154.4 | 145.9 | 154.3 | 128.0 | 134.4 | top |  |
| 7 | Might of the Timbermaw (19044) | 154.3 |  |  |  | 154.3 | 144.1 | 154.3 | 143.2 | 145.3 | top |  |
| 8 | Feralheart Waistguard (226797) | 128.4 |  |  | 13.4 | 141.7 | 134.8 | 141.7 | 123.5 | 126.9 | top, guide |  |
| 9 | Moonsplitter Cord (278308) | 140.9 |  |  |  | 140.9 | 129.7 | 140.9 | 129.1 | 132.8 | top |  |
| 10 | Girdle of Beastial Fury (11686) | 128.5 |  |  |  | 128.5 | 122.9 | 128.5 | 114.8 | 116.1 | top |  |
| 11 | Shadowcraft Belt (16713) | 109.4 |  |  | 18.7 | 128.1 | 120.5 | 128.1 | 116.8 | 118.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Webwoven Sash (278659) | 38.7 |  |  |  | 38.7 | 127.3 | 38.9 | 31.2 | 30.7 | top |  |
| 13 | Cloudrunner Girdle (13252) | 121.7 |  |  |  | 121.7 | 114.0 | 121.7 | 109.1 | 110.9 | top, guide |  |
| 14 | Cadaverous Belt (14636) | 112.4 |  |  | 7.4 | 119.8 | 114.1 | 119.8 | 110.2 | 108.6 | top |  |
| 15 | Ban'thok Sash (11662) | 28.1 |  |  |  | 28.1 | 117.7 | 28.3 | 23.0 | 22.6 | top |  |
| 16 | Clutch of Andros (13956) | 26.7 |  |  |  | 26.7 | 116.8 | 26.9 | 21.4 | 20.9 | top |  |
| 17 | Serpentine Sash (13118) | 114.2 |  |  |  | 114.2 | 106.1 | 114.2 | 102.3 | 104.4 | top |  |
| 18 | Stormpike Leather Girdle (19093) | 112.9 |  |  |  | 112.9 | 105.4 | 112.9 | 101.2 | 102.4 | top |  |
| 19 | Adventurer's Belt of the Tiger (10259, suffix 707) | 112.7 |  |  |  | 112.7 | 105.5 | 112.7 | 103.7 | 105.5 | top |  |
| 20 | Supreme Sash of the Tiger (15434, suffix 707) | 112.4 |  |  |  | 112.4 | 105.2 | 112.4 | 103.5 | 105.3 | top |  |
| 21 | Highlander's Leather Girdle (20115) | 110.7 |  |  |  | 110.7 | 104.0 | 110.8 | 101.9 | 101.3 | top |  |
| 22 | Mighty Girdle of the Tiger (10145, suffix 705) | 108.0 |  |  |  | 108.0 | 101.1 | 108.0 | 99.3 | 101.2 | top |  |
| 23 | Nightshade Girdle of the Tiger (10221, suffix 705) | 107.5 |  |  |  | 107.5 | 100.6 | 107.5 | 99.0 | 100.8 | top |  |
| 24 | Grand Belt of the Tiger (15191, suffix 702) | 100.7 |  |  |  | 100.7 | 94.3 | 100.7 | 92.4 | 94.0 | top |  |
| 26 | Feralheart Sash (226772) | 85.1 |  |  | 13.4 | 98.4 | 93.5 | 98.5 | 89.1 | 88.5 | set partner |  |
| 35 | Dinosaur Hide Belt (287040) | 87.6 |  |  |  | 87.6 | 81.2 | 87.6 | 72.3 | 73.9 | guide |  |
| 37 | Highlander's Lizardhide Girdle (20046) | 82.1 |  |  | 3.2 | 85.3 | 80.8 | 85.3 | 75.3 | 74.6 | set partner |  |
| 47 | Hivethrasher's Girdle (275614) | 69.4 |  |  |  | 69.4 | 64.6 | 69.4 | 57.1 | 57.8 | guide |  |
| 58 | Wildheart Belt (16716) | 36.6 |  |  | 20.2 | 56.8 | 56.0 | 56.8 | 48.1 | 47.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Feralheart Cord (226780) | 43.3 |  |  | 13.4 | 56.6 | 55.3 | 56.7 | 46.6 | 45.6 | set partner |  |
| 89 | Dreadmist Belt (16702) | 27.2 |  |  | 3.1 | 30.3 | 29.2 | 30.3 | 25.2 | 24.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Magister's Belt (16685) | 22.0 |  |  | 3.1 | 25.1 | 24.7 | 25.1 | 20.9 | 20.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Devout Belt (16696) | 18.1 |  |  | 3.1 | 21.2 | 21.1 | 21.2 | 17.3 | 16.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (34 of 1315 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greatbear Legguards (278958) | 365.6 |  |  |  | 365.6 | 365.8 | 365.6 | 335.7 | 338.9 | top |  |
| 2 | Grovekeeper Leggings (280989) | 210.0 |  |  | 49.2 | 259.1 | 247.3 | 259.1 | 232.2 | 236.9 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Devilsaur Leggings (15062) | 175.3 |  |  | 61.6 | 236.9 | 227.0 | 236.9 | 223.2 | 222.1 | top, current | yes |
| 4 | Blademaster Leggings (12963) | 140.9 |  |  |  | 140.9 | 224.9 | 141.1 | 130.4 | 126.4 | top |  |
| 5 | Plaguehound Leggings (18736) | 134.6 |  |  |  | 134.6 | 215.0 | 134.7 | 116.4 | 121.2 | top |  |
| 6 | Warbear Woolies (15065) | 208.6 |  |  |  | 208.6 | 195.2 | 208.6 | 192.6 | 195.0 | top, guide |  |
| 7 | Grovekeeper Kilt (280995) | 190.5 |  |  | 16.0 | 206.4 | 194.9 | 206.5 | 186.8 | 188.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Leggings of the White Summit (278319) | 205.9 |  |  |  | 205.9 | 193.8 | 205.9 | 187.5 | 186.3 | top |  |
| 9 | Sentinel's Leather Pants (22749) | 202.5 |  |  |  | 202.5 | 186.5 | 202.5 | 178.6 | 183.3 | top |  |
| 10 | Leggings of Forgotten Duty (278248) | 195.1 |  |  |  | 195.1 | 197.4 | 195.1 | 162.8 | 165.4 | top |  |
| 11 | Grovekeeper Leggings (273896) | 196.2 |  |  |  | 196.2 | 185.1 | 196.2 | 171.5 | 175.7 | top, guide |  |
| 12 | Feralheart Legguards (226799) | 182.3 |  |  | 13.4 | 195.7 | 186.2 | 195.7 | 168.8 | 172.5 | top, guide |  |
| 13 | Sentinel's Lizardhide Pants (22750) | 193.5 |  |  |  | 193.5 | 182.6 | 193.5 | 172.5 | 172.9 | top |  |
| 14 | Dusksong Dungarees (278294) | 184.2 |  |  |  | 184.2 | 169.9 | 184.2 | 163.3 | 167.7 | top |  |
| 15 | Defias Enforcer's Legguards (276746) | 99.7 |  |  |  | 99.7 | 184.1 | 99.8 | 84.2 | 86.4 | top, unvalued: set not in the sim |  |
| 16 | Grovekeeper Kilt (273888) | 175.9 |  |  |  | 175.9 | 165.3 | 175.9 | 157.5 | 159.0 | top |  |
| 17 | Feralheart Trousers (226791) | 151.6 |  |  | 13.4 | 165.0 | 156.5 | 165.0 | 148.0 | 148.6 | top |  |
| 18 | Adventurer's Legguards of the Tiger (10262, suffix 723) | 162.2 |  |  |  | 162.2 | 152.1 | 162.2 | 148.2 | 150.7 | top |  |
| 19 | Mighty Leggings of the Tiger (10152, suffix 723) | 161.7 |  |  |  | 161.7 | 151.6 | 161.7 | 147.8 | 150.3 | top |  |
| 20 | Supreme Leggings of the Tiger (15440, suffix 723) | 161.7 |  |  |  | 161.7 | 151.6 | 161.7 | 147.8 | 150.3 | top |  |
| 21 | Cadaverous Leggings (14638) | 154.2 |  |  | 7.4 | 161.6 | 154.0 | 161.6 | 146.7 | 144.6 | top |  |
| 22 | Nightshade Leggings of the Tiger (10227, suffix 720) | 154.6 |  |  |  | 154.6 | 145.0 | 154.6 | 141.0 | 143.3 | top |  |
| 23 | Grand Legguards of the Tiger (15194, suffix 720) | 154.1 |  |  |  | 154.1 | 144.5 | 154.1 | 140.6 | 143.0 | top |  |
| 28 | Shadowcraft Pants (16709) | 124.9 |  |  | 18.7 | 143.6 | 134.1 | 143.6 | 125.5 | 129.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Stormshroud Pants (15057) | 129.8 |  |  | 7.7 | 137.5 | 129.6 | 137.5 | 127.9 | 125.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 33 | Warstrife Leggings (11821) | 134.8 |  |  |  | 134.8 | 128.3 | 134.8 | 113.5 | 114.8 | guide |  |
| 39 | Wildheart Kilt (16719) | 104.6 |  |  | 20.2 | 124.9 | 120.6 | 124.9 | 110.7 | 109.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Magister's Leggings (16687) | 37.6 |  |  | 3.1 | 40.7 | 121.2 | 40.9 | 32.7 | 32.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Grovekeeper Trousers (281001) | 77.1 |  |  | 1.2 | 78.3 | 75.7 | 78.3 | 61.0 | 59.3 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 75 | Feralheart Kilt (226779) | 64.5 |  |  | 13.4 | 77.9 | 76.1 | 77.9 | 63.1 | 61.4 | set partner |  |
| 76 | Feralheart Pants (226787) | 63.0 |  |  | 13.4 | 76.4 | 74.7 | 76.4 | 61.2 | 59.6 | set partner |  |
| 79 | Grovekeeper Legguards (280971) | 74.5 |  |  | 0.5 | 75.0 | 72.6 | 75.0 | 57.7 | 56.1 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 114 | Dreadmist Leggings (16699) | 41.3 |  |  | 3.1 | 44.4 | 42.6 | 44.5 | 35.9 | 35.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Devout Skirt (16694) | 36.6 |  |  | 3.1 | 39.7 | 38.4 | 39.7 | 31.8 | 31.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (38 of 1105 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 137.3 |  |  | 49.2 | 186.5 | 253.7 | 186.6 | 165.4 | 167.0 | top, unvalued: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Summitrider Footpads (278274) | 65.3 |  |  |  | 65.3 | 226.4 | 65.5 | 50.5 | 49.2 | top |  |
| 3 | Grovekeeper Treads (273899) | 126.7 |  |  |  | 126.7 | 185.2 | 126.8 | 107.6 | 108.8 | top, guide |  |
| 4 | Grovekeeper Sandals (280996) | 156.3 |  |  | 16.0 | 172.3 | 161.5 | 172.3 | 155.8 | 158.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 5 | Stillwater Striders (278930) | 164.1 |  |  |  | 164.1 | 150.9 | 164.1 | 147.2 | 151.4 | top |  |
| 6 | Drudge Boots (21532) | 162.1 |  |  |  | 162.1 | 151.4 | 162.1 | 143.4 | 145.6 | top, current |  |
| 7 | Foreststalker Treads (278480) | 152.6 |  |  |  | 152.6 | 140.7 | 152.6 | 135.8 | 138.8 | top |  |
| 8 | Grovekeeper Stompers (281002) | 60.5 |  |  | 1.2 | 61.7 | 150.5 | 61.8 | 48.0 | 46.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 9 | Feralheart Treads (226803) | 135.9 |  |  | 13.4 | 149.2 | 141.3 | 149.2 | 130.9 | 132.4 | top, guide |  |
| 10 | Grovewalker Treads (278211) | 148.0 |  |  |  | 148.0 | 138.5 | 148.1 | 134.3 | 137.1 | top |  |
| 11 | Grovekeeper Sandals (273891) | 142.2 |  |  |  | 142.2 | 132.5 | 142.2 | 127.0 | 129.7 | top |  |
| 12 | Feralheart Walkers (226794) | 125.4 |  |  | 13.4 | 138.8 | 131.4 | 138.8 | 125.0 | 126.1 | top |  |
| 13 | Shadowcraft Boots (16711) | 99.2 |  |  | 18.7 | 117.9 | 137.5 | 117.9 | 104.0 | 107.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Grovekeeper Stompers (273887) | 55.3 |  |  |  | 55.3 | 135.3 | 55.4 | 42.6 | 41.4 | top |  |
| 15 | Dunestalker's Boots (20715) | 130.6 |  |  |  | 130.6 | 121.5 | 130.6 | 116.4 | 119.3 | top |  |
| 16 | Highlander's Leather Boots (20052) | 116.0 |  |  | 14.6 | 130.5 | 123.0 | 130.5 | 114.7 | 116.0 | top |  |
| 17 | Shriekstep Slippers (278463) | 19.6 |  |  |  | 19.6 | 128.7 | 19.8 | 13.9 | 13.1 | top |  |
| 18 | Boots of Ferocity (22472) | 128.5 |  |  |  | 128.5 | 121.9 | 128.5 | 110.6 | 113.5 | top, guide |  |
| 19 | Boots of Hidden Tracks (278503) | 126.9 |  |  |  | 126.9 | 117.5 | 126.9 | 107.0 | 110.0 | top |  |
| 20 | Dawn Treaders (19052) | 124.9 |  |  |  | 124.9 | 116.3 | 124.9 | 110.5 | 112.4 | top |  |
| 21 | Kayser's Boots of Precision (22231) | 31.9 |  |  |  | 31.9 | 121.7 | 32.0 | 25.4 | 24.8 | top |  |
| 22 | Supreme Shoes of the Tiger (15435, suffix 708) | 120.9 |  |  |  | 120.9 | 113.5 | 120.9 | 110.2 | 111.9 | top |  |
| 23 | Apprentice's Protective Treads (280078) | 117.3 |  |  |  | 117.3 | 108.6 | 117.3 | 104.9 | 106.6 | top |  |
| 24 | Swiftwalker Boots (12553) | 116.7 |  |  |  | 116.7 | 108.1 | 116.7 | 103.1 | 106.4 | top |  |
| 25 | Pads of the Dread Wolf (13210) | 116.1 |  |  |  | 116.1 | 110.4 | 116.1 | 104.3 | 103.2 | top |  |
| 26 | Adventurer's Boots of the Tiger (10257, suffix 705) | 114.1 |  |  |  | 114.1 | 107.2 | 114.1 | 103.6 | 105.1 | top |  |
| 32 | Highlander's Lizardhide Boots (20053) | 105.1 |  |  | 3.2 | 108.3 | 102.2 | 108.3 | 93.2 | 93.7 | set partner |  |
| 33 | Cadaverous Walkers (14641) | 99.5 |  |  | 7.4 | 106.9 | 101.8 | 106.9 | 92.8 | 91.6 | guide |  |
| 45 | Ash Covered Boots (18716) | 95.5 |  |  |  | 95.5 | 89.7 | 95.5 | 80.2 | 81.6 | guide |  |
| 46 | Defias Enforcer's Prowlers (287021) | 95.2 |  |  |  | 95.2 | 90.3 | 95.2 | 83.8 | 82.9 | unvalued: set not in the sim |  |
| 62 | Feralheart Galoshes (226774) | 52.6 |  |  | 13.4 | 66.0 | 64.5 | 66.0 | 54.2 | 52.9 | set partner |  |
| 63 | Wildheart Boots (16715) | 43.5 |  |  | 20.2 | 63.7 | 62.6 | 63.7 | 52.8 | 51.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Feralheart Sandals (226781) | 48.5 |  |  | 13.4 | 61.9 | 60.7 | 61.9 | 50.0 | 48.8 | set partner |  |
| 66 | Grovekeeper Boots (280967) | 58.1 |  |  | 0.5 | 58.6 | 57.0 | 58.6 | 45.3 | 44.0 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 95 | Dreadmist Sandals (16704) | 38.3 |  |  | 3.1 | 41.4 | 39.3 | 41.5 | 33.9 | 33.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Devout Sandals (16691) | 27.2 |  |  | 3.1 | 30.3 | 29.3 | 30.3 | 24.3 | 23.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Magister's Boots (16682) | 26.1 |  |  | 3.1 | 29.2 | 28.5 | 29.2 | 23.6 | 23.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Stormcloth Boots (10039) | 26.2 |  |  |  | 26.2 | 24.7 | 26.2 | 20.7 | 20.3 | unvalued: set not in the sim |  |

## finger (40 of 992 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of the Better Half (284716) | 270.4 |  |  |  | 270.4 | 278.8 | 270.5 | 267.1 | 265.2 | top, unvalued: set not in the sim | yes |
| 2 | Ring of Violet Diamonds (278921) | 223.9 |  |  |  | 223.9 | 231.2 | 224.0 | 222.6 | 220.9 | top |  |
| 3 | Warden's Signet of Vigilance (275984) | 194.2 |  |  |  | 194.2 | 204.0 | 194.3 | 183.4 | 184.7 | top, guide |  |
| 4 | Watcher's Signet of Vigilance (275980) | 191.8 |  |  |  | 191.8 | 201.8 | 191.8 | 181.3 | 182.6 | top |  |
| 5 | Tracker's Signet of Vigilance (275975) | 187.5 |  |  |  | 187.5 | 197.7 | 187.6 | 178.2 | 179.1 | top |  |
| 6 | Initiate's Signet of Vigilance (275971) | 180.8 |  |  |  | 180.8 | 191.5 | 180.9 | 173.0 | 173.5 | top |  |
| 7 | Gloomrunner's Ring (278426) | 53.6 |  |  |  | 53.6 | 184.1 | 53.8 | 49.2 | 52.1 | top | yes |
| 8 | Don Julio's Band (19325) | 80.5 |  |  |  | 80.5 | 164.8 | 80.7 | 78.9 | 79.4 | top, current |  |
| 9 | Warden's Signet of Ferocity (275981) | 76.6 |  |  |  | 76.6 | 162.2 | 76.8 | 74.0 | 74.1 | top |  |
| 10 | Watcher's Signet of Ferocity (275976) | 68.6 |  |  |  | 68.6 | 154.7 | 68.7 | 66.1 | 66.2 | top |  |
| 11 | Tracker's Signet of Ferocity (275972) | 55.9 |  |  |  | 55.9 | 142.9 | 56.0 | 53.8 | 53.9 | top |  |
| 12 | Initiate's Signet of Ferocity (275968) | 47.8 |  |  |  | 47.8 | 135.3 | 48.0 | 45.9 | 46.0 | top |  |
| 13 | Cutthroat's Signet (272408) | 49.5 |  |  |  | 49.5 | 134.9 | 49.6 | 45.9 | 49.0 | top, guide |  |
| 14 | Blackstone Ring (17713) | 42.9 |  |  |  | 42.9 | 131.0 | 43.1 | 41.7 | 41.8 | top |  |
| 15 | Band of the Bound Wyrm (278395) | 23.6 |  |  |  | 23.6 | 130.3 | 23.8 | 20.7 | 20.8 | top |  |
| 16 | Tarnished Elven Ring (18500) | 28.8 |  |  |  | 28.8 | 116.5 | 28.9 | 27.2 | 29.3 | top |  |
| 17 | Venomvessel Ring (280015) | 14.9 |  |  |  | 14.9 | 113.4 | 15.0 | 12.7 | 12.8 | top |  |
| 18 | Ring of Last Light (278311) | 112.6 |  |  |  | 112.6 | 104.1 | 112.7 | 111.2 | 111.7 | top |  |
| 19 | Loop of Lingering Echoes (278433) | 104.6 |  |  |  | 104.6 | 97.3 | 104.6 | 105.2 | 105.6 | top |  |
| 20 | Rune Band of Wizardry (22339) | 13.3 |  |  |  | 13.3 | 102.9 | 13.4 | 11.9 | 11.9 | top |  |
| 21 | Signet of the Soulless Rider (284102) | 54.2 |  |  |  | 54.2 | 96.4 | 54.3 | 54.2 | 54.1 | unvalued: set not in the sim |  |
| 24 | Ring of Root and Star (278506) | 86.9 |  |  |  | 86.9 | 80.6 | 86.9 | 80.0 | 83.1 | top |  |
| 25 | Protector's Band (19514) | 85.8 |  |  |  | 85.8 | 78.7 | 85.8 | 82.9 | 85.3 | top, current |  |
| 26 | Myrmidon's Signet (2246) | 82.1 |  |  |  | 82.1 | 75.2 | 82.1 | 78.0 | 79.7 | top |  |
| 27 | Magni's Will (12548) | 79.6 |  |  |  | 79.6 | 73.1 | 79.6 | 78.5 | 79.0 | top |  |
| 28 | Engraved Band (260219) | 75.0 |  |  |  | 75.0 | 69.9 | 75.0 | 75.2 | 75.4 | top |  |
| 29 | Painweaver Band (13098) | 74.5 |  |  |  | 74.5 | 68.3 | 74.5 | 73.2 | 73.7 | top |  |
| 30 | Nighthunt Signet (278547) | 74.0 |  |  |  | 74.0 | 68.0 | 74.0 | 71.2 | 73.1 | top |  |
| 31 | Opal Ring of the Tiger (11980, suffix 699) | 72.2 |  |  |  | 72.2 | 66.3 | 72.2 | 70.7 | 73.1 | top |  |
| 32 | Nordrassil's Ward (279518) | 72.8 |  |  |  | 72.8 | 69.1 | 72.8 | 61.3 | 64.2 | top |  |
| 33 | Queen Guard's Royal Seal (284282) | 71.4 |  |  |  | 71.4 | 65.6 | 71.4 | 69.2 | 70.9 | top |  |
| 35 | Prismatic Band of the Tiger (12017, suffix 698) | 69.5 |  |  |  | 69.5 | 63.9 | 69.5 | 68.1 | 70.2 | top |  |
| 53 | Ring of Awareness (272409) | 59.2 |  |  |  | 59.2 | 56.8 | 59.1 | 50.2 | 53.5 | guide |  |
| 62 | Band of the Steadfast Hero (22331) | 54.2 |  |  |  | 54.2 | 51.6 | 54.2 | 46.5 | 49.1 | guide |  |
| 63 | Band of Flesh (13373) | 53.6 |  |  |  | 53.6 | 49.1 | 53.6 | 49.3 | 50.1 | guide |  |
| 71 | Ouroboros Ring (260216) | 49.8 |  |  |  | 49.8 | 46.2 | 49.8 | 45.0 | 45.0 | guide |  |
| 86 | Naglering (11669) | 25.6 | 8.3 |  |  | 33.8 | 32.7 | 33.8 | 26.6 | 28.3 | guide |  |
| 92 | Ring of Demonic Potency (18315) | 24.9 |  |  |  | 24.9 | 24.2 | 24.9 | 17.5 | 20.1 | guide |  |
| 93 | Ring of Protection (15855) | 21.7 |  |  |  | 21.7 | 20.0 | 21.7 | 16.3 | 16.2 | guide |  |
| 155 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (70 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 283.3 |  |  | 283.3 | 283.3 | 283.3 | 283.3 | 283.3 | top, current | yes |
| 2 | Adaptive Combat Assistant (272437) | 173.5 | 26.4 |  |  | 200.0 | 212.5 | 200.0 | 198.5 | 196.7 | top, current |  |
| 3 | Blackhand's Breadth (13965) | 43.0 | 126.1 |  |  | 169.1 | 165.3 | 169.1 | 169.4 | 169.8 | top |  |
| 4 | Everlook Delivery Bot (274760) | 0.0 | 139.9 |  |  | 139.9 | 139.9 | 139.9 | 139.9 | 139.9 | top |  |
| 5 | Everlook Pathcarver (274759) | 0.2 | 126.0 |  |  | 126.2 | 126.2 | 126.2 | 126.0 | 126.1 | top |  |
| 6 | Prism of Duality (278304) | 1.7 |  |  |  | 1.7 | 110.7 | 1.8 | 1.5 | 1.5 | top |  |
| 7 | Heart of Wyrmthalak (22321) | 5.8 | 95.5 |  |  | 101.3 | 101.0 | 101.3 | 100.1 | 99.7 | top, guide | yes |
| 8 | Smolderweb's Eye (13213) | 1.4 |  |  |  | 1.4 | 92.2 | 1.6 | 1.3 | 1.2 | top |  |
| 9 | Smokey's Lighter (13171) | 0.0 | 89.2 |  |  | 89.2 | 89.2 | 89.2 | 89.2 | 89.2 | top |  |
| 10 | Cleansed Vilebranch Medallion (270275) | 24.9 |  |  |  | 24.9 | 87.1 | 25.0 | 24.8 | 24.8 | top, guide |  |
| 11 | Darkmoon Card: Maelstrom (19289) | 0.0 | 84.1 |  |  | 84.1 | 84.1 | 84.1 | 84.1 | 84.1 | top, guide |  |
| 12 | Behemoth Bones (280065) | 58.1 |  |  |  | 58.1 | 54.7 | 58.1 | 58.2 | 58.2 | top |  |
| 13 | Counterattack Lodestone (18537) | 51.3 |  |  |  | 51.3 | 48.3 | 51.3 | 51.3 | 51.3 | top |  |
| 14 | The Hanging Thread (278939) | 51.3 |  |  |  | 51.3 | 48.3 | 51.3 | 51.3 | 51.3 | top |  |
| 15 | Cannonball Runner (13382) | 0.7 |  |  |  | 0.7 | 46.1 | 0.8 | 0.6 | 0.6 | top, guide: unmodelled use |  |
| 16 | Hand of Justice (11815) | 20.5 | 22.6 |  |  | 43.2 | 41.9 | 43.2 | 43.2 | 43.2 | top, guide |  |
| 17 | Lucky Shovelnose Tuft (280060) | 42.0 |  |  |  | 42.0 | 39.5 | 42.0 | 42.0 | 42.0 | top |  |
| 18 | Flamebreak Talisman (280071) | 7.6 | 33.2 |  |  | 40.8 | 40.5 | 40.8 | 39.2 | 38.7 | top |  |
| 19 | Vigilance Charm (18370) | 38.3 |  |  |  | 38.3 | 36.0 | 38.3 | 38.3 | 38.3 | top, guide |  |
| 20 | Golden Banana (270226) | 0.0 | 33.8 |  |  | 33.8 | 33.8 | 33.8 | 33.8 | 33.8 | top |  |
| 21 | Thaelemaches' Talisman (276337) | 33.4 |  |  |  | 33.4 | 31.5 | 33.5 | 32.9 | 32.7 | top |  |
| 22 | Scalding Flamehoof (280074) | 31.1 |  |  |  | 31.1 | 28.6 | 31.1 | 30.0 | 30.9 | top |  |
| 23 | Seed of Eternity (278208) | 30.3 |  |  |  | 30.3 | 29.9 | 30.3 | 20.6 | 24.2 | top |  |
| 24 | Darkmoon Card: Heroism (19287) | 0.0 | 27.7 |  |  | 27.7 | 27.7 | 27.7 | 27.7 | 27.7 | top |  |
| 25 | Winds of Tanaris (286556) | 27.5 |  |  |  | 27.5 | 25.8 | 27.5 | 27.4 | 27.4 | top |  |
| 28 | Defender's Grip Stabilizer (272440) | 23.5 |  |  |  | 23.5 | 24.6 | 23.5 | 13.3 | 17.8 | guide |  |
| 30 | Bolt's Charged Eyeball (280032) | 0.0 | 22.0 |  |  | 22.0 | 22.0 | 22.0 | 22.0 | 22.0 | guide |  |
| 31 | Mark of the Chosen (17774) | 0.0 | 20.6 |  |  | 20.6 | 20.6 | 20.6 | 20.6 | 20.6 | guide |  |
| 33 | Stormpike Insignia Rank 6 (17904) | 14.9 |  |  |  | 14.9 | 14.2 | 14.9 | 16.5 | 13.8 | unvalued: unmodelled use |  |
| 34 | The Lion Horn of Stormwind (14557) | 14.5 |  |  |  | 14.5 | 15.1 | 14.5 | 8.2 | 11.0 | guide |  |
| 35 | Talisman of Arathor (20071) | 14.7 |  |  |  | 14.7 | 13.1 | 14.7 | 12.5 | 12.6 | unvalued: unmodelled use |  |
| 40 | Talisman of Arathor (21117) | 12.2 |  |  |  | 12.2 | 11.0 | 12.2 | 10.4 | 10.5 | unvalued: unmodelled use |  |
| 44 | Force of Will (11810) | 7.2 | 2.5 |  |  | 9.8 | 10.1 | 9.8 | 6.6 | 8.0 | guide |  |
| 46 | Mark of Tyranny (13966) | 7.5 |  |  |  | 7.5 | 7.1 | 7.5 | 8.2 | 6.9 | guide |  |
| 47 | Stormpike Insignia Rank 3 (17901) | 7.5 |  |  |  | 7.5 | 7.1 | 7.5 | 8.2 | 6.9 | unvalued: unmodelled use |  |
| 48 | Stormpike Insignia Rank 4 (17902) | 7.5 |  |  |  | 7.5 | 7.1 | 7.5 | 8.2 | 6.9 | unvalued: unmodelled use |  |
| 49 | Stormpike Insignia Rank 5 (17903) | 7.5 |  |  |  | 7.5 | 7.1 | 7.5 | 8.2 | 6.9 | unvalued: unmodelled use |  |
| 50 | Arena Grand Master (19024) | 7.5 |  |  |  | 7.5 | 7.1 | 7.5 | 8.2 | 6.9 | unvalued: unmodelled use |  |
| 51 | Hyper-Radiant Flame Reflector (18638) | 8.0 |  |  |  | 8.0 | 7.7 | 8.0 | 6.4 | 5.9 | unvalued: unmodelled use |  |
| 56 | Smoking Heart of the Mountain (11811) | 3.2 |  |  |  | 3.2 | 3.0 | 3.2 | 2.5 | 2.3 | guide |  |
| 59 | Infernal Lasso (219345) | 2.0 |  |  |  | 2.0 | 1.9 | 2.1 | 2.0 | 2.0 | unvalued: unmodelled use |  |
| 67 | Heart of Noxxion (17744) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | 0.0 | 0.1 | unvalued: unmodelled use |  |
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

## mainhand (57 of 879 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 74.9 | 423.4 |  |  | 498.4 | 493.2 | 498.4 | 497.7 | 498.8 | top, top two-hand, guide |  |
| 2 | Enchanted Battlehammer (12776) | 2.8 |  |  |  | 2.8 | 184.4 | 3.0 | 2.5 | 2.5 | top, top two-hand |  |
| 3 | Pylon Poker (287046) | 96.9 |  |  |  | 96.9 | 182.1 | 97.0 | 96.8 | 96.8 | top, top two-hand |  |
| 4 | The Unstoppable Force (19323) | 175.7 |  |  |  | 175.7 | 161.8 | 175.7 | 173.3 | 174.3 | top, top two-hand, current: unmodelled chance on hit |  |
| 5 | Impervious Giant (11921) | 90.0 |  |  |  | 90.0 | 172.7 | 90.1 | 86.3 | 87.1 | top, top two-hand, guide |  |
| 6 | Hammer of Thundering Hooves (280018) | 155.7 |  |  |  | 155.7 | 144.2 | 155.7 | 153.0 | 153.6 | top, top two-hand |  |
| 7 | Staff of Sorrow (280082) | 18.8 |  |  |  | 18.8 | 153.9 | 19.1 | 19.0 | 18.9 | top, top two-hand |  |
| 8 | Ironfoe (11684) | 0.0 | 150.4 |  |  | 150.4 | 150.4 | 150.4 | 150.4 | 150.4 | top, top one-hand |  |
| 9 | Bonecrusher (18420) | 142.5 |  |  |  | 142.5 | 132.8 | 142.6 | 142.9 | 143.3 | top, top two-hand |  |
| 10 | Ironbark Staff (20069) | 139.1 |  |  |  | 139.1 | 127.1 | 139.3 | 133.8 | 134.6 | top, top two-hand |  |
| 11 | Lord Valthalak's Staff of Command (22335) | 45.7 |  |  |  | 45.7 | 132.7 | 46.0 | 42.2 | 42.4 | top, top two-hand |  |
| 12 | Abysswalker Greathammer (280206) | 128.9 |  |  |  | 128.9 | 120.0 | 128.9 | 124.6 | 124.9 | top, top two-hand | yes |
| 13 | Alcaz Willcrusher (276732) | 127.0 |  |  |  | 127.0 | 118.3 | 127.0 | 128.2 | 127.3 | top, top two-hand |  |
| 14 | Ancient Verdict (278991) | 126.1 |  |  |  | 126.1 | 118.3 | 126.1 | 115.0 | 117.9 | top, top two-hand |  |
| 15 | Fist of Omokk (13167) | 125.7 |  |  |  | 125.7 | 117.6 | 125.7 | 123.6 | 123.8 | top, top two-hand |  |
| 16 | Slavedriver's Cane (13372) | 125.7 |  |  |  | 125.7 | 117.6 | 125.7 | 123.6 | 123.8 | top, top two-hand |  |
| 17 | Dream's Divide (279513) | 38.2 |  |  |  | 38.2 | 125.7 | 38.5 | 36.1 | 36.2 | top, top one-hand |  |
| 18 | Greenhammer (279261) | 38.0 |  |  |  | 38.0 | 124.8 | 38.1 | 34.5 | 36.3 | top, top one-hand, guide |  |
| 19 | Fierce Mauler of the Tiger (15266, suffix 720) | 118.2 |  |  |  | 118.2 | 108.5 | 118.2 | 115.7 | 119.5 | top |  |
| 20 | Brutehammer of the Tiger (15267, suffix 720) | 118.2 |  |  |  | 118.2 | 108.5 | 118.2 | 115.7 | 119.5 | top, top two-hand |  |
| 21 | Mastersmith's Hammer (18048) | 31.0 |  |  |  | 31.0 | 119.0 | 31.3 | 29.0 | 29.0 | top, top one-hand |  |
| 22 | Shadowblade (2163) | 15.1 | 13.4 |  |  | 28.5 | 117.7 | 28.6 | 27.7 | 28.7 | top, top one-hand |  |
| 23 | Painbringer of the Tiger (15265, suffix 717) | 111.6 |  |  |  | 111.6 | 102.5 | 111.6 | 109.3 | 112.9 | top |  |
| 24 | Magus Long Staff of the Tiger (15276, suffix 717) | 111.6 |  |  |  | 111.6 | 102.5 | 111.6 | 109.3 | 112.9 | top |  |
| 25 | Solstice Staff of the Tiger (15278, suffix 717) | 111.6 |  |  |  | 111.6 | 102.5 | 111.6 | 109.3 | 112.9 | top |  |
| 26 | Backbreaker of the Tiger (15264, suffix 714) | 105.0 |  |  |  | 105.0 | 96.4 | 105.1 | 102.8 | 106.3 | top |  |
| 27 | Skullcracking Mace (18481) | 103.4 |  |  |  | 103.4 | 96.2 | 103.4 | 102.5 | 104.0 | top |  |
| 28 | Secare'alas, Edge of Shattering Skies (278461) | 11.2 |  |  |  | 11.2 | 101.0 | 11.3 | 9.6 | 9.7 | top one-hand |  |
| 29 | Diviner Long Staff of the Tiger (15274, suffix 711) | 98.5 |  |  |  | 98.5 | 90.4 | 98.5 | 96.4 | 99.6 | top |  |
| 30 | Thaumaturgist Staff of the Tiger (15275, suffix 711) | 98.5 |  |  |  | 98.5 | 90.4 | 98.5 | 96.4 | 99.6 | top |  |
| 38 | Swiftstrike Cudgel (11964) | 14.8 |  |  |  | 14.8 | 85.9 | 14.9 | 14.0 | 15.0 | top one-hand |  |
| 41 | Felstriker (12590) | 0.0 | 79.0 |  |  | 79.0 | 79.0 | 79.0 | 79.0 | 79.0 | top one-hand |  |
| 43 | Sageclaw (20070) | 77.4 |  |  |  | 77.4 | 70.4 | 77.6 | 75.4 | 75.8 | top one-hand |  |
| 46 | Fist of Revelation (280077) | 18.5 |  |  |  | 18.5 | 71.3 | 18.7 | 17.3 | 17.3 | top one-hand |  |
| 48 | Enchanted Azsharite Felbane Staff (10698) | 68.4 |  |  |  | 68.4 | 64.3 | 68.4 | 68.4 | 68.4 | unvalued: unmodelled use |  |
| 49 | Deepscar Knucklebreaker (278555) | 68.2 |  |  |  | 68.2 | 62.8 | 68.2 | 66.0 | 66.3 | top one-hand |  |
| 50 | Grove Subjugator's Blade (287034) | 67.8 |  |  |  | 67.8 | 61.7 | 68.0 | 67.0 | 67.4 | top one-hand |  |
| 53 | Lefty's Brass Knuckle (22317) | 63.5 |  |  |  | 63.5 | 57.9 | 63.5 | 61.8 | 64.4 | top one-hand |  |
| 55 | Hammer of the Titans (12796) | 57.4 |  |  |  | 57.4 | 54.0 | 57.4 | 57.5 | 57.5 | unvalued: unmodelled chance on hit |  |
| 56 | Stormstrike Hammer (19104) | 57.4 |  |  |  | 57.4 | 54.0 | 57.4 | 57.5 | 57.5 | top one-hand |  |
| 60 | Stormwraith's Talon (278220) | 56.3 |  |  |  | 56.3 | 50.6 | 56.3 | 52.8 | 54.5 | top one-hand |  |
| 61 | Unyielding Maul (18531) | 55.3 |  |  |  | 55.3 | 53.4 | 55.3 | 37.9 | 41.6 | guide |  |
| 62 | Heartseeker (12783) | 53.9 |  |  |  | 53.9 | 48.9 | 53.9 | 53.7 | 54.9 | top one-hand |  |
| 63 | The Jaw Breaker (22322) | 53.2 |  |  |  | 53.2 | 48.8 | 53.2 | 53.6 | 54.0 | top one-hand |  |
| 77 | Eskhandar's Right Claw (18203) | 0.0 | 34.9 |  | 12.7 | 47.6 | 47.6 | 47.6 | 47.6 | 47.6 | set partner |  |
| 89 | Spire of the Stoneshaper (12532) | 41.0 |  |  |  | 41.0 | 37.4 | 41.1 | 37.7 | 37.9 | unvalued: unmodelled use |  |
| 124 | Enchanted Azsharite Felbane Dagger (10697) | 30.8 |  |  |  | 30.8 | 29.0 | 30.8 | 30.8 | 30.8 | unvalued: unmodelled use |  |
| 182 | Fist of Stone (17733) | 13.4 |  |  |  | 13.4 | 12.0 | 13.4 | 11.4 | 11.5 | unvalued: unmodelled chance on hit |  |
| 201 | Fist of the Damned (10804) | 3.6 |  |  |  | 3.6 | 3.8 | 3.6 | 2.0 | 2.7 | unvalued: unmodelled chance on hit |  |
| 202 | Fist of Stone (17943) | 2.8 |  |  |  | 2.8 | 2.7 | 2.8 | 1.8 | 1.8 | unvalued: unmodelled chance on hit |  |
| 206 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 208 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 209 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 210 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 211 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 213 | Malown's Slam (13393) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 215 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (26 of 725 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skull of Burning Shadows (13524) | 5.8 |  |  |  | 5.8 | 96.5 | 6.0 | 4.8 | 4.5 | top |  |
| 2 | Scepter of Interminable Focus (22329) | 43.6 |  |  |  | 43.6 | 85.4 | 43.7 | 44.1 | 44.5 | top |  |
| 3 | Cloud Stone (17737) | 1.2 |  |  |  | 1.2 | 74.0 | 1.3 | 1.3 | 1.3 | top |  |
| 4 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 72.2 |  |  |  | 72.2 | 66.3 | 72.2 | 70.7 | 73.1 | top |  |
| 5 | Master's Rod of the Tiger (15942, suffix 699) | 72.2 |  |  |  | 72.2 | 66.3 | 72.2 | 70.7 | 73.1 | top |  |
| 6 | Eternal Rod of the Tiger (15989, suffix 699) | 72.2 |  |  |  | 72.2 | 66.3 | 72.2 | 70.7 | 73.1 | top |  |
| 7 | Elegant Scepter of the Tiger (15940, suffix 696) | 65.7 |  |  |  | 65.7 | 60.3 | 65.7 | 64.3 | 66.4 | top |  |
| 8 | Bonecaster's Star of the Tiger (15986, suffix 696) | 65.7 |  |  |  | 65.7 | 60.3 | 65.7 | 64.3 | 66.4 | top |  |
| 9 | Astral Orb of the Tiger (15987, suffix 696) | 65.7 |  |  |  | 65.7 | 60.3 | 65.7 | 64.3 | 66.4 | top |  |
| 10 | Resplendent Orb of the Tiger (15988, suffix 696) | 65.7 |  |  |  | 65.7 | 60.3 | 65.7 | 64.3 | 66.4 | top |  |
| 11 | Tome of Knowledge (13385) | 62.4 |  |  |  | 62.4 | 57.2 | 62.4 | 60.0 | 61.9 | top |  |
| 12 | Abjurer's Crystal of the Tiger (9944, suffix 693) | 59.1 |  |  |  | 59.1 | 54.2 | 59.1 | 57.8 | 59.8 | top |  |
| 13 | Duskwoven Branch of the Tiger (15936, suffix 693) | 59.1 |  |  |  | 59.1 | 54.2 | 59.1 | 57.8 | 59.8 | top |  |
| 14 | Mystical Orb of the Tiger (15938, suffix 693) | 59.1 |  |  |  | 59.1 | 54.2 | 59.1 | 57.8 | 59.8 | top |  |
| 15 | Councillor's Scepter of the Tiger (15939, suffix 693) | 59.1 |  |  |  | 59.1 | 54.2 | 59.1 | 57.8 | 59.8 | top |  |
| 16 | Opulent Scepter of the Tiger (15984, suffix 693) | 59.1 |  |  |  | 59.1 | 54.2 | 59.1 | 57.8 | 59.8 | top |  |
| 17 | Arachnidian Branch of the Tiger (15985, suffix 693) | 59.1 |  |  |  | 59.1 | 54.2 | 59.1 | 57.8 | 59.8 | top |  |
| 18 | Gossamer Rod of the Tiger (7557, suffix 690) | 52.5 |  |  |  | 52.5 | 48.2 | 52.5 | 51.4 | 53.1 | top |  |
| 19 | Bloodwoven Rod of the Tiger (15982, suffix 690) | 52.5 |  |  |  | 52.5 | 48.2 | 52.5 | 51.4 | 53.1 | top |  |
| 20 | Gaea's Scepter of the Tiger (15983, suffix 690) | 52.5 |  |  |  | 52.5 | 48.2 | 52.5 | 51.4 | 53.1 | top |  |
| 21 | Drakestone of the Falcon (10796, suffix 441) | 27.5 |  |  |  | 27.5 | 24.5 | 27.5 | 26.3 | 28.4 | top |  |
| 22 | Obsidian Bauble (18316) | 25.4 |  |  |  | 25.4 | 23.4 | 25.4 | 25.8 | 26.0 | top |  |
| 32 | Ancient Cornerstone Grimoire (17067) | 14.9 |  |  |  | 14.9 | 13.8 | 15.0 | 13.8 | 13.9 | unvalued: unmodelled use |  |
| 35 | Furbolg Medicine Pouch (16768) | 12.2 |  |  |  | 12.2 | 11.0 | 12.2 | 10.4 | 10.5 | unvalued: unmodelled use |  |
| 41 | Book of the Dead (13353) | 9.8 |  |  |  | 9.8 | 9.1 | 9.8 | 8.7 | 8.8 | unvalued: unmodelled use |  |
| 72 | Lapidis Tankard of Tidesippe (4696) | -41.2 |  |  |  | -41.2 | -36.4 | -41.2 | -39.0 | -42.2 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Ursine Twins (279251) | 0.0 | 19.5 |  |  | 19.5 | 19.5 | 19.5 | 19.5 | 19.5 | top, current | yes |
| 2 | Enraged Idol (272428) | 0.0 | 10.1 |  |  | 10.1 | 10.1 | 10.1 | 10.1 | 10.1 | top, guide |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

