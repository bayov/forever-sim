# Shortlist: druid_bear_balanced

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `975a5e899a7eab88a981`, in 2m18s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.0% (below 8% hit), Defense 306.0 (below 440 Defense).

Final set: hit 7.0% (below 8% hit), Defense 317.0 (below 440 Defense).

Weights per point (the six largest):

- current: Dodge 9.4207, Expertise 4.6550, Crit 4.1569, Hit 2.5560, Defense 2.5043, Stamina 1.7172
- below 8% hit: Dodge 8.6914, Hit 7.3616, Crit 3.3103, Expertise 3.0603, Defense 2.6506, Stamina 2.0183
- above 8% hit: Expertise 13.1875, Dodge 11.0422, Crit 5.3344, Defense 2.7547, Stamina 1.7822, ShadowResistance 0.7207
- below 440 Defense: Expertise 9.9277, Hit 5.4464, Crit 5.0099, Defense 1.9288, Stamina 1.2612, ShadowResistance 0.3843
- above 440 Defense: Dodge 11.3660, Expertise 9.7225, Hit 3.9275, Crit 3.0119, Defense 1.5643, Stamina 1.0890

## head (31 of 1231 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Faceguard (226801) | 140.4 |  |  | 4.0 | 144.4 | 155.8 | 147.3 | 101.2 | 92.0 | top, guide |  |
| 2 | Warbear Helm (252485) | 130.7 |  |  |  | 130.7 | 142.8 | 133.1 | 90.1 | 83.8 | top, guide |  |
| 3 | Bone Ring Helm (14539) | 122.2 |  |  |  | 122.2 | 132.9 | 125.6 | 85.6 | 75.1 | top, guide |  |
| 4 | Feralheart Cap (226792) | 107.8 |  |  | 4.0 | 111.9 | 118.4 | 114.4 | 78.9 | 74.2 | top |  |
| 5 | Shadowcraft Cap (16707) | 105.7 |  |  | 4.0 | 109.7 | 117.9 | 111.5 | 74.2 | 72.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Tattered Leather Hood (18698) | 104.0 |  |  |  | 104.0 | 117.6 | 104.2 | 74.5 | 67.2 | top, guide |  |
| 7 | Mask of the Unforgiven (13404) | 98.8 |  |  |  | 98.8 | 112.9 | 98.9 | 78.6 | 63.6 | top, current |  |
| 8 | Supreme Crown of the Champion (15439, suffix 990575) | 104.0 |  |  |  | 104.0 | 111.7 | 107.0 | 73.9 | 62.9 | top |  |
| 8 | Supreme Crown of the Monkey (15439, suffix 638) | 98.4 |  |  |  | 98.4 | 106.0 | 100.3 | 64.9 | 63.6 | top |  |
| 9 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 103.2 |  |  |  | 103.2 | 110.9 | 106.2 | 73.4 | 62.5 | top |  |
| 10 | Ghostshroud (11925) | 102.4 |  |  |  | 102.4 | 110.8 | 104.0 | 67.8 | 67.6 | top |  |
| 11 | Mighty Helmet of the Champion (10150, suffix 990575) | 102.8 |  |  |  | 102.8 | 110.5 | 105.8 | 73.1 | 62.3 | top |  |
| 12 | Grand Crown of the Champion (15193, suffix 990575) | 102.8 |  |  |  | 102.8 | 110.5 | 105.8 | 73.1 | 62.3 | top |  |
| 13 | Nightshade Helmet of the Champion (10226, suffix 990575) | 102.0 |  |  |  | 102.0 | 109.7 | 105.0 | 72.6 | 61.8 | top |  |
| 14 | Horns of Varrox (280076) | 100.1 |  |  |  | 100.1 | 108.7 | 101.3 | 69.3 | 62.5 | top |  |
| 15 | Shapeshifter's Helm (270117) | 100.8 |  |  |  | 100.8 | 107.2 | 103.9 | 67.7 | 64.9 | top |  |
| 16 | Peerless Headband of the Champion (15430, suffix 990543) | 99.5 |  |  |  | 99.5 | 106.9 | 102.5 | 70.8 | 60.3 | top |  |
| 17 | Felhide Cap (18325) | 98.3 |  |  |  | 98.3 | 106.7 | 100.4 | 63.2 | 65.7 | top |  |
| 18 | Eye of Rend (12587) | 96.6 |  |  |  | 96.6 | 103.8 | 98.6 | 72.6 | 60.1 | top |  |
| 19 | Defias Enforcer's Mask (287019) | 91.2 |  |  |  | 91.2 | 96.4 | 101.0 | 70.9 | 62.2 | top, guide: set not in the sim |  |
| 20 | Wanderer's Hat of the Champion (10111, suffix 990546) | 93.1 |  |  |  | 93.1 | 100.0 | 95.7 | 66.1 | 56.3 | top |  |
| 21 | Praetorian Coif of the Champion (15185, suffix 990546) | 93.1 |  |  |  | 93.1 | 100.0 | 95.7 | 66.1 | 56.3 | top |  |
| 22 | Feralheart Headdress (226786) | 90.9 |  |  | 4.0 | 95.0 | 99.6 | 97.8 | 68.7 | 57.7 | top |  |
| 24 | Feralheart Cowl (226773) | 89.2 |  |  | 4.0 | 93.3 | 97.6 | 96.1 | 67.4 | 56.6 | top |  |
| 43 | Wildheart Cowl (16720) | 74.2 |  |  | 4.0 | 78.3 | 82.0 | 79.4 | 55.0 | 47.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Dreadmist Mask (16698) | 53.8 |  |  | 4.0 | 57.9 | 62.7 | 59.1 | 41.6 | 36.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Devout Crown (16693) | 50.4 |  |  | 4.0 | 54.4 | 58.6 | 55.6 | 39.1 | 33.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Magister's Crown (16686) | 45.2 |  |  | 4.0 | 49.3 | 52.6 | 50.2 | 35.3 | 30.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | The Postmaster's Band (13390) | 44.8 |  |  | 1.0 | 45.8 | 49.1 | 46.8 | 32.0 | 27.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 106 | Twilight Cultist Cowl (20408) | 24.9 |  |  |  | 24.9 | 25.2 | 25.2 | 16.6 | 14.0 | unvalued: set not in the sim |  |
| 113 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (28 of 607 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Horn of Ve'han (275736) | 33.0 |  |  |  | 33.0 | 43.0 | 32.3 | 29.3 | 23.8 | top, guide |  |
| 2 | Medallion of Grand Marshal Morris (13091) | 37.1 |  |  |  | 37.1 | 40.6 | 40.0 | 28.1 | 23.3 | top, guide |  |
| 3 | Amulet of the Darkmoon (19491) | 33.0 |  |  |  | 33.0 | 37.6 | 33.4 | 21.0 | 26.9 | top, current |  |
| 4 | Mark of Captivity (287024) | 33.0 |  |  |  | 33.0 | 37.2 | 34.7 | 25.1 | 21.4 | top |  |
| 5 | Artifact Seeker's Pendant (277202) | 31.7 |  |  |  | 31.7 | 36.8 | 32.4 | 22.2 | 23.1 | top |  |
| 6 | Prismatic Pendant of the Champion (12048, suffix 990417) | 29.7 |  |  |  | 29.7 | 33.9 | 31.0 | 22.5 | 19.4 | top |  |
| 6 | Prismatic Pendant of the Defender (12048, suffix 990423) | 30.6 |  |  |  | 30.6 | 34.8 | 32.4 | 22.8 | 19.3 | top |  |
| 7 | Everstaring Abomination Eye (284097) | 24.9 |  |  |  | 24.9 | 33.6 | 23.7 | 21.8 | 18.1 | top |  |
| 8 | Talisman of Evasion (13177) | 30.2 |  |  |  | 30.2 | 30.9 | 33.3 | 14.2 | 26.5 | top, guide |  |
| 9 | Verek's Collar (11755) | 30.3 |  |  |  | 30.3 | 32.3 | 32.9 | 15.9 | 25.1 | top |  |
| 10 | Vermilion Necklace of the Defender (12027, suffix 990424) | 28.9 |  |  |  | 28.9 | 32.8 | 30.6 | 21.6 | 18.2 | top |  |
| 11 | Granite Necklace of the Defender (12036, suffix 990424) | 28.9 |  |  |  | 28.9 | 32.8 | 30.6 | 21.6 | 18.2 | top |  |
| 12 | Jungle Necklace of the Defender (12046, suffix 990424) | 28.9 |  |  |  | 28.9 | 32.8 | 30.6 | 21.6 | 18.2 | top |  |
| 13 | Abyssal War Beads (20695) | 27.9 |  |  |  | 27.9 | 32.6 | 28.5 | 21.0 | 18.5 | top |  |
| 14 | Stormpike Soldier's Pendant (19097) | 27.6 |  |  |  | 27.6 | 32.3 | 28.3 | 20.8 | 18.2 | top |  |
| 15 | Sentinel's Medallion (19538) | 27.9 |  |  |  | 27.9 | 32.0 | 28.6 | 17.5 | 21.7 | top |  |
| 16 | Anastari Heirloom (18728) | 26.5 |  |  |  | 26.5 | 31.2 | 27.9 | 18.9 | 16.8 | top |  |
| 17 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 27.2 |  |  |  | 27.2 | 30.8 | 28.8 | 20.3 | 17.1 | top |  |
| 18 | Obsidian Pendant of the Defender (12035, suffix 990244) | 27.2 |  |  |  | 27.2 | 30.8 | 28.8 | 20.3 | 17.1 | top |  |
| 19 | Swamp Pendant of the Defender (12045, suffix 990244) | 27.2 |  |  |  | 27.2 | 30.8 | 28.8 | 20.3 | 17.1 | top |  |
| 20 | Evil Eye Pendant (18381) | 28.3 |  |  |  | 28.3 | 30.3 | 30.1 | 18.4 | 21.8 | top, guide |  |
| 21 | Necklace of the Dawn (13811) | 25.8 |  |  |  | 25.8 | 30.3 | 26.7 | 18.9 | 16.3 | top |  |
| 22 | Seal of the Expedition (271917) | 25.8 |  |  |  | 25.8 | 30.3 | 26.7 | 18.9 | 16.3 | top |  |
| 23 | Selenium Chain of the Defender (12025, suffix 990245) | 25.5 |  |  |  | 25.5 | 28.8 | 27.1 | 19.1 | 16.1 | top |  |
| 24 | Marble Necklace of the Defender (12034, suffix 990245) | 25.5 |  |  |  | 25.5 | 28.8 | 27.1 | 19.1 | 16.1 | top |  |
| 30 | Sentinel's Medallion (19539) | 22.3 |  |  |  | 22.3 | 25.6 | 22.9 | 14.0 | 17.4 | top |  |
| 32 | Beads of Ogre Might (22150) | 17.1 |  |  |  | 17.1 | 24.3 | 15.1 | 16.7 | 14.1 | guide |  |
| 47 | Lei of Lilies (1315) | 17.2 |  |  |  | 17.2 | 20.2 | 17.8 | 12.6 | 10.9 | unvalued: unmodelled use |  |

## shoulder (35 of 1091 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Highlander's Leather Shoulders (20059) | 115.8 |  |  | 5.7 | 121.5 | 128.6 | 122.4 | 82.3 | 79.0 | top, current |  |
| 2 | Highlander's Lizardhide Shoulders (20060) | 111.5 |  |  | 5.7 | 117.2 | 123.9 | 118.1 | 80.4 | 74.7 | top |  |
| 3 | Feralheart Pauldrons (226798) | 111.1 |  |  | 4.0 | 115.1 | 122.6 | 117.6 | 80.7 | 72.8 | top, guide |  |
| 4 | Theramore Pauldrons (271955) | 102.6 |  |  |  | 102.6 | 107.9 | 105.3 | 67.9 | 68.3 | top |  |
| 5 | Golden Mantle of the Dawn (19058) | 96.1 |  |  |  | 96.1 | 103.8 | 97.6 | 65.6 | 61.3 | top |  |
| 6 | Atal'ai Spaulders of Stamina (10783, suffix 337) | 87.8 |  |  |  | 87.8 | 94.1 | 89.3 | 60.3 | 51.0 | top, guide |  |
| 6 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 85.1 |  |  |  | 85.1 | 90.2 | 86.2 | 55.7 | 52.8 | top |  |
| 7 | Feralheart Epaulets (226790) | 84.1 |  |  | 4.0 | 88.1 | 92.6 | 89.8 | 61.7 | 57.2 | top |  |
| 8 | Shadowcraft Spaulders (16708) | 81.9 |  |  | 4.0 | 85.9 | 91.7 | 86.7 | 57.1 | 58.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Adventurer's Shoulders of the Champion (10263, suffix 990458) | 85.2 |  |  |  | 85.2 | 91.1 | 87.4 | 60.2 | 51.2 | top |  |
| 10 | Supreme Shoulders of the Champion (15441, suffix 990458) | 85.2 |  |  |  | 85.2 | 91.1 | 87.4 | 60.2 | 51.2 | top |  |
| 11 | Wyrmtongue Shoulders (13358) | 85.8 |  |  |  | 85.8 | 91.0 | 87.1 | 54.9 | 56.7 | top |  |
| 12 | Mighty Spaulders of the Champion (10153, suffix 990374) | 84.6 |  |  |  | 84.6 | 90.4 | 86.8 | 59.7 | 50.8 | top |  |
| 12 | Mighty Spaulders of the Monkey (10153, suffix 622) | 80.4 |  |  |  | 80.4 | 86.0 | 81.8 | 53.2 | 51.0 | top |  |
| 13 | Theramore Shoulders (271954) | 84.3 |  |  |  | 84.3 | 89.4 | 85.9 | 57.9 | 49.1 | top |  |
| 14 | Nightshade Spaulders of the Champion (10228, suffix 990374) | 83.0 |  |  |  | 83.0 | 88.8 | 85.2 | 58.6 | 49.9 | top |  |
| 15 | Stormshroud Shoulders (15058) | 84.0 |  |  | 0.3 | 84.3 | 86.9 | 88.4 | 53.6 | 55.7 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 16 | Feralheart Spaulders (226778) | 75.2 |  |  | 4.0 | 79.3 | 87.9 | 78.5 | 59.1 | 50.1 | top |  |
| 17 | Death's Clutch (14503) | 79.9 |  |  |  | 79.9 | 87.3 | 79.6 | 55.8 | 51.8 | top |  |
| 18 | Grand Shoulders of the Champion (15693, suffix 990438) | 80.9 |  |  |  | 80.9 | 86.4 | 83.1 | 57.1 | 48.6 | top |  |
| 19 | Icy Tomb Spaulders (18699) | 80.3 |  |  |  | 80.3 | 86.3 | 81.7 | 52.2 | 51.4 | top |  |
| 20 | Peerless Shoulders of the Champion (15432, suffix 990438) | 80.5 |  |  |  | 80.5 | 86.0 | 82.7 | 56.9 | 48.4 | top |  |
| 21 | Truestrike Shoulders (12927) | 74.5 |  |  |  | 74.5 | 85.5 | 72.3 | 57.2 | 47.9 | top, guide |  |
| 22 | Flamescarred Shoulders (18374) | 79.5 |  |  |  | 79.5 | 84.6 | 80.7 | 52.8 | 51.2 | top |  |
| 23 | Highlander's Epaulets (20061) | 72.7 |  |  | 5.7 | 78.4 | 83.9 | 79.5 | 55.4 | 47.8 | top |  |
| 24 | Spaulders of the Unseen (13116) | 78.7 |  |  |  | 78.7 | 82.9 | 79.8 | 50.0 | 52.1 | top |  |
| 25 | Wanderer's Shoulders of the Champion (10113, suffix 990439) | 77.8 |  |  |  | 77.8 | 82.9 | 79.9 | 54.8 | 46.6 | top |  |
| 26 | Feralheart Mantle (226785) | 74.4 |  |  | 4.0 | 78.4 | 82.6 | 79.8 | 54.9 | 47.2 | top |  |
| 29 | Dark Warder's Pauldrons (22241) | 74.8 |  |  |  | 74.8 | 78.9 | 75.5 | 48.9 | 49.4 | top |  |
| 33 | Defias Enforcer's Shoulderpads (276741) | 72.8 |  |  |  | 72.8 | 77.1 | 74.3 | 52.0 | 44.1 | unvalued: set not in the sim |  |
| 39 | Wildheart Spaulders (16718) | 65.7 |  |  | 4.0 | 69.7 | 72.9 | 70.8 | 48.8 | 42.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Dreadmist Mantle (16701) | 49.3 |  |  | 4.0 | 53.4 | 57.9 | 54.6 | 38.5 | 33.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Magister's Mantle (16689) | 35.6 |  |  | 4.0 | 39.6 | 41.7 | 40.3 | 28.4 | 24.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Devout Mantle (16695) | 32.2 |  |  | 4.0 | 36.2 | 37.7 | 36.7 | 25.9 | 22.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Twilight Cultist Mantle (20406) | 22.9 |  |  |  | 22.9 | 23.2 | 23.2 | 15.3 | 12.8 | unvalued: set not in the sim |  |

## back (22 of 1457 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Redoubt Cloak (18495) | 61.1 |  |  |  | 61.1 | 66.8 | 64.0 | 44.3 | 37.3 | top, guide |  |
| 2 | Stalwart Cloak (272415) | 53.6 |  |  |  | 53.6 | 62.6 | 52.4 | 40.5 | 33.6 | top, guide |  |
| 3 | Bloodmoon Cloak (12967) | 54.8 |  |  |  | 54.8 | 60.6 | 56.9 | 39.4 | 33.5 | top |  |
| 4 | Stoneskin Gargoyle Cape (13397) | 54.2 |  |  |  | 54.2 | 59.2 | 54.9 | 36.7 | 35.0 | top, guide |  |
| 5 | Shifting Cloak (18511) | 54.3 |  |  |  | 54.3 | 57.4 | 56.7 | 28.2 | 43.0 | top |  |
| 6 | The Emperor's New Cape (11930) | 50.2 |  |  |  | 50.2 | 55.8 | 51.4 | 34.1 | 32.7 | top |  |
| 7 | Pale Moon Cloak (18734) | 47.8 |  |  |  | 47.8 | 55.0 | 48.1 | 34.2 | 31.6 | top |  |
| 8 | Predator's Shroud (287044) | 48.6 |  |  |  | 48.6 | 53.8 | 49.6 | 33.0 | 32.4 | top |  |
| 9 | Chromatic Cloak (18509) | 48.1 |  |  |  | 48.1 | 53.1 | 50.7 | 34.1 | 31.3 | top |  |
| 10 | Cloak of the Tidemistress (276737) | 44.8 |  |  |  | 44.8 | 51.2 | 44.6 | 32.8 | 27.5 | top |  |
| 11 | Phantasmal Cloak (18689) | 46.6 |  |  |  | 46.6 | 50.3 | 46.9 | 32.7 | 28.2 | top |  |
| 12 | Graverot Cape (11677) | 45.6 |  |  |  | 45.6 | 50.2 | 46.6 | 31.8 | 27.1 | top |  |
| 13 | Cloak of the Honor Guard (20073) | 45.8 |  |  |  | 45.8 | 50.0 | 46.2 | 32.2 | 30.3 | top |  |
| 14 | Cloak of Warding (18413) | 48.6 |  |  |  | 48.6 | 49.1 | 49.4 | 32.5 | 26.6 | top, guide |  |
| 15 | Armswake Cloak (13203) | 44.4 |  |  |  | 44.4 | 49.3 | 45.3 | 31.9 | 27.6 | top |  |
| 16 | Shadow Prowler's Cloak (22269) | 44.7 |  |  |  | 44.7 | 48.7 | 45.5 | 28.4 | 31.3 | top |  |
| 17 | Master's Cloak of the Defender (10249, suffix 990424) | 44.3 |  |  |  | 44.3 | 48.4 | 46.2 | 31.9 | 26.9 | top |  |
| 18 | Adventurer's Cape of the Defender (10258, suffix 990424) | 44.3 |  |  |  | 44.3 | 48.4 | 46.2 | 31.9 | 26.9 | top |  |
| 19 | Masterwork Cape of the Defender (10267, suffix 990424) | 44.3 |  |  |  | 44.3 | 48.4 | 46.2 | 31.9 | 26.9 | top |  |
| 20 | Supreme Cape of the Defender (15437, suffix 990424) | 44.3 |  |  |  | 44.3 | 48.4 | 46.2 | 31.9 | 26.9 | top |  |
| 22 | Horseman's Unyielding Shroud (284100) | 42.5 |  |  |  | 42.5 | 46.9 | 43.1 | 30.7 | 26.8 | top |  |
| 32 | Howler's Furs (272414) | 37.4 |  |  |  | 37.4 | 45.1 | 35.7 | 30.5 | 25.8 | top, current |  |

## chest (35 of 1819 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Armor (226804) | 161.2 |  |  | 4.0 | 165.3 | 176.5 | 168.3 | 114.7 | 103.6 | top, guide |  |
| 2 | Breastplate of Bloodthirst (12757) | 136.5 |  |  |  | 136.5 | 150.6 | 136.2 | 93.9 | 92.6 | top |  |
| 3 | Songbird Blouse (13378) | 130.8 |  |  |  | 130.8 | 140.2 | 134.3 | 91.0 | 81.9 | top, guide |  |
| 4 | Feralheart Tunic (226795) | 120.7 |  |  | 4.0 | 124.8 | 131.3 | 127.4 | 87.6 | 81.0 | top |  |
| 5 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 119.0 |  |  |  | 119.0 | 127.2 | 122.2 | 84.1 | 71.6 | top |  |
| 6 | Supreme Breastplate of the Champion (15442, suffix 990595) | 119.0 |  |  |  | 119.0 | 127.2 | 122.2 | 84.1 | 71.6 | top |  |
| 7 | Shadowcraft Tunic (16721) | 112.5 |  |  | 4.0 | 116.6 | 126.9 | 116.6 | 79.6 | 79.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Feralheart Embrace (226783) | 116.0 |  |  | 4.0 | 120.0 | 125.3 | 121.4 | 82.1 | 69.9 | top |  |
| 9 | Mighty Tunic of the Champion (10151, suffix 990575) | 116.2 |  |  |  | 116.2 | 124.1 | 119.4 | 82.1 | 69.8 | top |  |
| 9 | Mighty Tunic of the Monkey (10151, suffix 638) | 110.7 |  |  |  | 110.7 | 118.4 | 112.6 | 73.1 | 70.5 | top |  |
| 10 | Nightshade Tunic of the Champion (10220, suffix 990575) | 115.1 |  |  |  | 115.1 | 122.9 | 118.2 | 81.3 | 69.1 | top |  |
| 11 | Spiderchitin Wrap (280016) | 114.8 |  | -1.1 |  | 113.7 | 122.2 | 115.5 | 79.5 | 68.2 | top |  |
| 12 | Grand Breastplate of the Champion (15195, suffix 990575) | 114.3 |  |  |  | 114.3 | 122.1 | 117.4 | 80.8 | 68.7 | top |  |
| 13 | Peerless Armor of the Champion (15433, suffix 990575) | 113.5 |  |  |  | 113.5 | 121.3 | 116.6 | 80.3 | 68.2 | top |  |
| 14 | Wanderer's Armor of the Champion (10105, suffix 990543) | 111.0 |  |  |  | 111.0 | 118.5 | 114.0 | 78.5 | 66.7 | top |  |
| 15 | Hyena Hide Jerkin (18478) | 111.5 |  |  |  | 111.5 | 118.1 | 114.8 | 75.3 | 70.0 | top |  |
| 16 | Feralheart Vest (226776) | 104.5 |  |  | 4.0 | 108.5 | 115.0 | 111.7 | 74.0 | 64.8 | top |  |
| 17 | Dawn Armor (252483) | 107.1 |  |  |  | 107.1 | 114.4 | 107.2 | 71.8 | 75.1 | top, current |  |
| 18 | Ghansurok Hide Tunic (275708) | 107.3 |  |  |  | 107.3 | 113.8 | 108.9 | 69.4 | 70.1 | top |  |
| 19 | Swashbuckler's Breastplate of Stamina (10182, suffix 343) | 104.0 |  |  |  | 104.0 | 112.4 | 106.3 | 72.3 | 61.5 | top |  |
| 19 | Swashbuckler's Breastplate of the Champion (10182, suffix 990546) | 104.9 |  |  |  | 104.9 | 112.0 | 107.7 | 74.0 | 62.9 | top |  |
| 20 | Mixologist's Tunic (12793) | 104.5 |  |  |  | 104.5 | 111.8 | 105.9 | 71.5 | 65.9 | top |  |
| 21 | Praetorian Padded Armor of the Champion (15179, suffix 990546) | 104.2 |  |  |  | 104.2 | 111.2 | 106.9 | 73.5 | 62.5 | top |  |
| 22 | Hakkari Breastplate (10781) | 103.0 |  |  |  | 103.0 | 109.9 | 106.4 | 71.8 | 62.3 | top |  |
| 28 | Defias Enforcer's Chest (287020) | 99.4 |  |  |  | 99.4 | 105.3 | 100.4 | 65.2 | 65.6 | top, unvalued: set not in the sim |  |
| 29 | Tombstone Breastplate (13944) | 100.4 |  |  |  | 100.4 | 103.3 | 103.9 | 73.6 | 60.4 | top |  |
| 31 | Cadaverous Armor (14637) | 96.2 |  |  | 2.6 | 98.8 | 102.8 | 100.1 | 66.7 | 63.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 36 | Wildheart Vest (16706) | 91.9 |  |  | 4.0 | 95.9 | 100.6 | 97.5 | 66.7 | 57.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Timbermaw Tunic (252484) | 98.2 |  |  |  | 98.2 | 100.3 | 99.3 | 67.3 | 65.0 | top, guide |  |
| 61 | Stormshroud Armor (15056) | 82.2 |  |  | 0.3 | 82.5 | 80.8 | 87.2 | 53.2 | 53.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 72 | Dreadmist Robe (16700) | 70.6 |  |  | 4.0 | 74.6 | 81.3 | 77.0 | 52.6 | 46.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Devout Robe (16690) | 57.5 |  |  | 4.0 | 61.5 | 65.8 | 62.8 | 43.8 | 37.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | The Postmaster's Tunic (13388) | 56.7 |  |  | 1.0 | 57.7 | 62.0 | 58.9 | 40.2 | 34.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 118 | Magister's Robes (16688) | 50.6 |  |  | 4.0 | 54.7 | 57.8 | 55.6 | 38.8 | 33.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Twilight Cultist Robe (20407) | 30.4 |  |  |  | 30.4 | 30.8 | 30.8 | 20.3 | 17.1 | unvalued: set not in the sim |  |

## wrist (32 of 943 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Wristguards (226796) | 71.6 |  |  | 4.0 | 75.6 | 81.8 | 77.5 | 54.2 | 49.1 | top, guide |  |
| 2 | Magistrate's Cuffs (18726) | 72.2 |  |  |  | 72.2 | 78.0 | 75.2 | 51.6 | 43.5 | top |  |
| 3 | Blackmist Armguards (12966) | 61.3 |  |  |  | 61.3 | 71.8 | 60.5 | 45.9 | 40.2 | top, current |  |
| 4 | Malefic Bracers (18700) | 65.2 |  |  |  | 65.2 | 71.1 | 67.1 | 44.9 | 40.8 | top, guide |  |
| 5 | Forest Stalker's Bracers (19587) | 63.7 |  |  |  | 63.7 | 68.1 | 64.4 | 41.3 | 44.0 | top |  |
| 6 | Yeti Hide Bracers (19113) | 61.7 |  |  |  | 61.7 | 67.0 | 62.8 | 42.1 | 39.7 | top |  |
| 7 | Darkwater Bracers of Stamina (10800, suffix 287) | 56.8 |  |  |  | 56.8 | 62.8 | 58.2 | 39.0 | 34.8 | top |  |
| 7 | Darkwater Bracers of the Monkey (10800, suffix 610) | 54.6 |  |  |  | 54.6 | 59.8 | 55.7 | 35.6 | 35.9 | top |  |
| 8 | Feralheart Bands (226788) | 54.6 |  |  | 4.0 | 58.7 | 62.5 | 59.3 | 41.0 | 39.4 | top |  |
| 9 | Wristguards of Renown (22204) | 55.6 |  |  |  | 55.6 | 59.8 | 56.3 | 37.3 | 36.6 | top |  |
| 10 | Forest Stalker's Bracers (19589) | 55.8 |  |  |  | 55.8 | 59.7 | 56.4 | 36.1 | 38.6 | top |  |
| 11 | Bracers of the Eclipse (18375) | 55.2 |  |  |  | 55.2 | 59.1 | 55.7 | 37.1 | 36.4 | top |  |
| 12 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 54.6 |  |  |  | 54.6 | 58.8 | 56.2 | 38.9 | 33.1 | top |  |
| 12 | Adventurer's Bracers of the Monkey (10256, suffix 611) | 51.2 |  |  |  | 51.2 | 55.2 | 52.2 | 33.8 | 33.2 | top |  |
| 13 | Cinderhide Armsplints of Stamina (11764, suffix 287) | 53.3 |  |  |  | 53.3 | 58.6 | 54.9 | 37.0 | 32.2 | top |  |
| 13 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 51.9 |  |  |  | 51.9 | 56.3 | 53.1 | 34.0 | 33.9 | top |  |
| 14 | Arena Bracers (18710) | 53.6 |  |  |  | 53.6 | 58.5 | 54.8 | 36.5 | 33.8 | top |  |
| 15 | Mighty Armsplints of the Champion (10147, suffix 990421) | 54.2 |  |  |  | 54.2 | 58.4 | 55.8 | 38.6 | 32.9 | top |  |
| 16 | Supreme Bracers of the Champion (15436, suffix 990421) | 54.2 |  |  |  | 54.2 | 58.4 | 55.8 | 38.6 | 32.9 | top |  |
| 17 | Shadowcraft Bracers (16710) | 50.8 |  |  | 4.0 | 54.9 | 58.3 | 55.7 | 36.5 | 38.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Tattered Explorer's Cuffs (287039) | 53.3 |  |  |  | 53.3 | 57.8 | 54.3 | 37.6 | 32.4 | top |  |
| 19 | Nightshade Armguards of Stamina (10223, suffix 287) | 51.9 |  |  |  | 51.9 | 56.6 | 53.1 | 36.3 | 31.0 | top |  |
| 19 | Nightshade Armguards of the Champion (10223, suffix 990240) | 52.1 |  |  |  | 52.1 | 56.0 | 53.6 | 37.1 | 31.6 | top |  |
| 19 | Nightshade Armguards of the Monkey (10223, suffix 610) | 49.7 |  |  |  | 49.7 | 53.6 | 50.7 | 32.9 | 32.0 | top |  |
| 20 | Grand Armguards of the Champion (15188, suffix 990240) | 51.7 |  |  |  | 51.7 | 55.6 | 53.2 | 36.8 | 31.4 | top |  |
| 26 | Feralheart Wraps (226775) | 45.0 |  |  | 4.0 | 49.0 | 51.7 | 49.9 | 34.9 | 30.3 | set partner |  |
| 27 | Feralheart Bindings (226782) | 45.0 |  |  | 4.0 | 49.0 | 51.7 | 49.9 | 34.9 | 30.3 | set partner |  |
| 32 | Deepfury Bracers (13120) | 45.8 |  |  |  | 45.8 | 48.4 | 46.2 | 29.0 | 31.4 | top |  |
| 55 | Dreadmist Bracers (16703) | 31.0 |  |  | 4.0 | 35.0 | 38.2 | 35.8 | 25.9 | 22.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Wildheart Bracers (16714) | 29.2 |  |  | 4.0 | 33.2 | 33.6 | 33.4 | 23.8 | 20.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Devout Bracers (16697) | 25.9 |  |  | 4.0 | 29.9 | 32.1 | 30.5 | 22.1 | 19.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Magister's Bindings (16683) | 24.9 |  |  | 4.0 | 28.9 | 31.0 | 29.9 | 20.8 | 18.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (34 of 1148 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Grips (226802) | 102.8 |  |  | 4.0 | 106.9 | 112.9 | 111.4 | 69.5 | 74.2 | top, guide |  |
| 2 | Theramore Gloves (271948) | 96.1 |  |  |  | 96.1 | 103.3 | 97.4 | 62.5 | 65.6 | top, current |  |
| 3 | Plaguebat Fur Gloves (18744) | 91.1 |  |  |  | 91.1 | 99.0 | 93.7 | 60.6 | 59.2 | top |  |
| 4 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 89.1 |  |  |  | 89.1 | 94.8 | 90.2 | 58.3 | 55.4 | top, guide |  |
| 5 | Quickdraw Gloves (18377) | 89.8 |  |  |  | 89.8 | 94.6 | 93.3 | 58.9 | 59.0 | top |  |
| 6 | Hivethrasher's Claws (275613) | 80.9 |  |  |  | 80.9 | 88.2 | 82.7 | 55.4 | 50.2 | top |  |
| 7 | Theramore Gloves (271949) | 82.0 |  |  |  | 82.0 | 87.9 | 83.0 | 53.3 | 55.9 | top |  |
| 8 | Adventurer's Gloves of the Champion (10260, suffix 990458) | 77.3 |  |  |  | 77.3 | 83.1 | 79.4 | 54.9 | 46.8 | top |  |
| 9 | Supreme Gloves of the Champion (15438, suffix 990458) | 77.3 |  |  |  | 77.3 | 83.1 | 79.4 | 54.9 | 46.8 | top |  |
| 10 | Mighty Gauntlets of the Champion (10149, suffix 990374) | 75.9 |  |  |  | 75.9 | 81.6 | 78.0 | 53.9 | 45.9 | top |  |
| 10 | Mighty Gauntlets of the Monkey (10149, suffix 622) | 71.7 |  |  |  | 71.7 | 77.2 | 73.0 | 47.4 | 46.1 | top |  |
| 11 | Grand Gauntlets of the Champion (15192, suffix 990374) | 75.5 |  |  |  | 75.5 | 81.2 | 77.6 | 53.6 | 45.7 | top |  |
| 12 | Bileblister Claws (275610) | 74.0 |  |  |  | 74.0 | 80.3 | 75.6 | 51.7 | 43.9 | top |  |
| 13 | Feralheart Fists (226793) | 71.1 |  |  | 4.0 | 75.1 | 79.8 | 75.9 | 51.6 | 50.3 | top |  |
| 14 | Panic Hands (260211) | 74.0 |  |  |  | 74.0 | 79.6 | 75.0 | 49.8 | 48.7 | top |  |
| 15 | Shadowcraft Gloves (16712) | 70.7 |  |  | 4.0 | 74.7 | 79.4 | 75.6 | 50.8 | 50.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Nightshade Gloves of the Champion (10225, suffix 990438) | 73.4 |  |  |  | 73.4 | 78.8 | 75.5 | 52.1 | 44.4 | top |  |
| 16 | Nightshade Gloves of the Monkey (10225, suffix 620) | 69.2 |  |  |  | 69.2 | 74.4 | 70.5 | 45.6 | 44.6 | top |  |
| 17 | Peerless Gloves of the Champion (15429, suffix 990438) | 73.0 |  |  |  | 73.0 | 78.4 | 75.1 | 51.9 | 44.2 | top |  |
| 17 | Peerless Gloves of the Monkey (15429, suffix 620) | 68.8 |  |  |  | 68.8 | 74.0 | 70.1 | 45.4 | 44.4 | top |  |
| 18 | Timbermaw Brawlers (19049) | 72.4 |  |  |  | 72.4 | 77.1 | 72.9 | 48.7 | 48.4 | top |  |
| 19 | Stonebark Gauntlets (18344) | 70.5 |  |  |  | 70.5 | 75.6 | 71.7 | 46.6 | 45.5 | top |  |
| 20 | Wanderer's Gloves of the Champion (10110, suffix 990439) | 69.5 |  |  |  | 69.5 | 74.5 | 71.5 | 49.3 | 42.0 | top |  |
| 21 | Gordok's Gloves (18368) | 69.7 |  |  |  | 69.7 | 72.9 | 72.0 | 48.5 | 43.9 | top |  |
| 22 | Gargoyle Slashers (13957) | 69.3 |  |  |  | 69.3 | 72.8 | 71.4 | 50.5 | 42.1 | top |  |
| 23 | Cadaverous Gloves (14640) | 65.7 |  |  | 2.6 | 68.3 | 71.9 | 68.5 | 48.7 | 42.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 28 | Feralheart Hands (226777) | 61.6 |  |  | 4.0 | 65.6 | 69.4 | 66.8 | 46.3 | 39.9 | set partner |  |
| 30 | Devilsaur Gauntlets (15063) | 63.3 |  |  | 2.6 | 65.8 | 68.4 | 67.6 | 48.9 | 41.2 | top |  |
| 34 | Feralheart Gauntlets (226784) | 59.9 |  |  | 4.0 | 63.9 | 67.4 | 65.0 | 45.0 | 38.9 | set partner |  |
| 48 | Dreadmist Wraps (16705) | 45.4 |  |  | 4.0 | 49.5 | 58.4 | 48.5 | 39.5 | 33.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Stormshroud Gloves (21278) | 49.8 |  |  | 0.3 | 50.1 | 54.5 | 49.8 | 39.4 | 31.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 69 | Wildheart Gloves (16717) | 41.5 |  |  | 4.0 | 45.5 | 46.0 | 46.0 | 31.6 | 27.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Magister's Gloves (16684) | 34.3 |  |  | 4.0 | 38.3 | 41.0 | 39.1 | 27.8 | 24.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Devout Gloves (16692) | 34.3 |  |  | 4.0 | 38.3 | 41.0 | 39.1 | 27.8 | 24.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (34 of 953 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Waistguard (226797) | 97.6 |  |  | 4.0 | 101.7 | 109.5 | 104.7 | 72.4 | 66.2 | top, guide |  |
| 2 | Dinosaur Hide Belt (287040) | 88.8 |  |  |  | 88.8 | 95.3 | 90.1 | 58.8 | 55.0 | top, guide |  |
| 3 | Veilpiercer Girdle (280070) | 88.9 |  |  |  | 88.9 | 95.1 | 92.5 | 61.9 | 55.5 | top |  |
| 4 | Nagmara's Whipping Belt (11866) | 83.5 |  |  |  | 83.5 | 89.7 | 86.8 | 60.2 | 50.9 | top |  |
| 5 | Shifter's Belt (272396) | 80.2 |  |  |  | 80.2 | 86.1 | 81.1 | 52.1 | 55.5 | top, current |  |
| 6 | Hivethrasher's Girdle (275614) | 78.3 |  |  |  | 78.3 | 85.7 | 80.1 | 53.7 | 48.9 | top, guide |  |
| 7 | Feralheart Girdle (226789) | 70.4 |  |  | 4.0 | 74.4 | 82.5 | 73.9 | 54.0 | 50.9 | top, guide |  |
| 8 | Frostbite Girdle (14502) | 75.9 |  |  |  | 75.9 | 81.9 | 77.2 | 50.3 | 49.6 | top |  |
| 9 | Vosh'gajin's Strand (13962) | 76.5 |  |  |  | 76.5 | 78.0 | 81.6 | 49.1 | 51.3 | top |  |
| 10 | Stormpike Leather Girdle (19093) | 72.9 |  |  |  | 72.9 | 78.8 | 74.0 | 49.6 | 47.1 | top |  |
| 11 | Adventurer's Belt of the Champion (10259, suffix 990374) | 72.7 |  |  |  | 72.7 | 78.4 | 74.9 | 51.8 | 44.1 | top |  |
| 11 | Adventurer's Belt of the Monkey (10259, suffix 622) | 68.5 |  |  |  | 68.5 | 74.0 | 69.9 | 45.3 | 44.3 | top |  |
| 12 | Serpentine Sash (13118) | 72.4 |  |  |  | 72.4 | 78.2 | 73.5 | 48.4 | 47.8 | top |  |
| 13 | Supreme Sash of the Champion (15434, suffix 990374) | 72.3 |  |  |  | 72.3 | 78.0 | 74.5 | 51.5 | 43.9 | top |  |
| 13 | Supreme Sash of the Monkey (15434, suffix 622) | 68.1 |  |  |  | 68.1 | 73.6 | 69.5 | 45.1 | 44.1 | top |  |
| 14 | Girdle of Beastial Fury (11686) | 72.3 |  |  |  | 72.3 | 77.1 | 74.1 | 52.4 | 45.0 | top |  |
| 15 | Flamescarred Girdle (13526) | 70.9 |  |  |  | 70.9 | 76.5 | 73.9 | 49.3 | 42.8 | top |  |
| 16 | Mighty Girdle of the Champion (10145, suffix 990438) | 69.8 |  |  |  | 69.8 | 75.2 | 71.9 | 49.8 | 42.4 | top |  |
| 17 | Shadowcraft Belt (16713) | 65.9 |  |  | 4.0 | 70.0 | 74.6 | 70.8 | 47.6 | 47.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Cadaverous Belt (14636) | 67.9 |  |  | 2.6 | 70.5 | 74.6 | 71.9 | 47.4 | 47.1 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 19 | Nightshade Girdle of the Champion (10221, suffix 990438) | 69.0 |  |  |  | 69.0 | 74.4 | 71.1 | 49.2 | 41.9 | top |  |
| 20 | Belt of the Trickster (22325) | 69.5 |  |  |  | 69.5 | 74.2 | 70.6 | 44.1 | 47.2 | top |  |
| 22 | Highlander's Leather Girdle (20045) | 65.5 |  |  | 5.7 | 71.2 | 73.1 | 72.5 | 53.1 | 45.1 | top |  |
| 24 | Wicked Leather Belt (15088) | 66.7 |  |  |  | 66.7 | 72.0 | 68.0 | 43.9 | 43.5 | top |  |
| 26 | Might of the Timbermaw (19044) | 66.9 |  |  |  | 66.9 | 71.5 | 67.3 | 45.0 | 45.3 | top |  |
| 31 | Highlander's Lizardhide Girdle (20046) | 61.9 |  |  | 5.7 | 67.6 | 69.2 | 69.5 | 49.6 | 41.5 | top |  |
| 32 | Feralheart Cord (226780) | 60.9 |  |  | 4.0 | 65.0 | 69.0 | 66.2 | 46.0 | 39.7 | set partner |  |
| 34 | Feralheart Sash (226772) | 61.7 |  |  | 4.0 | 65.7 | 68.3 | 68.0 | 48.5 | 40.5 | top |  |
| 40 | Cloudrunner Girdle (13252) | 63.6 |  |  |  | 63.6 | 65.1 | 63.3 | 40.4 | 40.5 | guide |  |
| 43 | Wildheart Belt (16716) | 52.2 |  |  | 4.0 | 56.3 | 59.4 | 57.2 | 39.8 | 34.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Highlander's Cloth Girdle (20047) | 46.9 |  |  | 5.7 | 52.7 | 53.9 | 54.1 | 39.3 | 32.7 | set partner |  |
| 71 | Dreadmist Belt (16702) | 35.7 |  |  | 4.0 | 39.8 | 43.0 | 40.8 | 28.7 | 25.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Magister's Belt (16685) | 28.8 |  |  | 4.0 | 32.9 | 35.0 | 33.7 | 23.7 | 21.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Devout Belt (16696) | 25.1 |  |  | 4.0 | 29.1 | 30.5 | 29.6 | 21.2 | 18.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (33 of 1293 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Legguards (226799) | 149.0 |  |  | 4.0 | 153.0 | 165.4 | 157.5 | 109.0 | 97.5 | top, guide |  |
| 2 | Sentinel's Leather Pants (22749) | 145.5 |  |  |  | 145.5 | 155.4 | 149.1 | 97.7 | 94.1 | top, current |  |
| 3 | Warstrife Leggings (11821) | 128.4 |  |  |  | 128.4 | 136.7 | 133.6 | 83.1 | 85.1 | top, guide |  |
| 4 | Sentinel's Lizardhide Pants (22750) | 128.1 |  |  |  | 128.1 | 136.5 | 129.3 | 87.3 | 79.3 | top |  |
| 5 | Leggings of Freedom and Sorrow (270115) | 116.9 |  |  |  | 116.9 | 125.2 | 120.8 | 79.7 | 74.2 | top |  |
| 6 | Crypt Stalker Leggings (13531) | 113.2 |  |  |  | 113.2 | 122.9 | 116.6 | 77.7 | 69.3 | top |  |
| 7 | Unbridled Leggings (18298) | 111.2 |  |  |  | 111.2 | 118.9 | 114.9 | 79.3 | 67.2 | top |  |
| 8 | Adventurer's Legguards of the Champion (10262, suffix 990575) | 107.9 |  |  |  | 107.9 | 115.7 | 111.0 | 76.6 | 65.1 | top |  |
| 8 | Adventurer's Legguards of the Monkey (10262, suffix 638) | 102.3 |  |  |  | 102.3 | 110.0 | 104.3 | 67.5 | 65.9 | top |  |
| 9 | Mighty Leggings of the Champion (10152, suffix 990575) | 107.1 |  |  |  | 107.1 | 114.9 | 110.2 | 76.0 | 64.7 | top |  |
| 10 | Supreme Leggings of the Champion (15440, suffix 990575) | 107.1 |  |  |  | 107.1 | 114.9 | 110.2 | 76.0 | 64.7 | top |  |
| 11 | Nightshade Leggings of the Champion (10227, suffix 990575) | 106.4 |  |  |  | 106.4 | 114.1 | 109.4 | 75.5 | 64.3 | top |  |
| 12 | Feralheart Trousers (226791) | 103.1 |  |  | 4.0 | 107.2 | 114.1 | 108.5 | 74.3 | 68.9 | top |  |
| 13 | Grand Legguards of the Champion (15194, suffix 990575) | 105.6 |  |  |  | 105.6 | 113.3 | 108.6 | 75.0 | 63.8 | top |  |
| 14 | Cured Staghide Leggings (276339) | 105.9 |  |  |  | 105.9 | 112.6 | 109.6 | 72.3 | 66.9 | top |  |
| 15 | Shadowcraft Pants (16709) | 101.2 |  |  | 4.0 | 105.2 | 111.8 | 106.9 | 69.3 | 70.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Peerless Leggings of the Champion (15431, suffix 990543) | 102.7 |  |  |  | 102.7 | 110.1 | 105.6 | 72.9 | 62.1 | top |  |
| 17 | Plaguehound Leggings (18736) | 99.5 |  |  |  | 99.5 | 109.8 | 98.9 | 66.6 | 69.0 | top |  |
| 18 | Cadaverous Leggings (14638) | 100.4 |  |  | 2.6 | 103.0 | 109.3 | 104.8 | 70.1 | 66.7 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 19 | Wanderer's Leggings of the Champion (10112, suffix 990546) | 97.4 |  |  |  | 97.4 | 104.4 | 100.1 | 69.0 | 58.7 | top |  |
| 20 | Warbear Woolies (15065) | 95.8 |  |  |  | 95.8 | 102.0 | 96.4 | 64.5 | 63.9 | top, guide |  |
| 21 | Swashbuckler's Leggings of the Champion (10188, suffix 990516) | 94.1 |  |  |  | 94.1 | 100.8 | 96.7 | 66.7 | 56.8 | top |  |
| 26 | Feralheart Pants (226787) | 89.0 |  |  | 4.0 | 93.0 | 98.2 | 94.7 | 65.0 | 55.8 | set partner |  |
| 27 | Wildheart Kilt (16719) | 86.0 |  |  | 4.0 | 90.0 | 95.2 | 91.2 | 63.8 | 55.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Devilsaur Leggings (15062) | 88.1 |  |  | 2.6 | 90.7 | 94.5 | 92.5 | 66.4 | 56.3 | set partner |  |
| 31 | Feralheart Kilt (226779) | 85.6 |  |  | 4.0 | 89.6 | 94.2 | 91.2 | 62.5 | 53.6 | set partner |  |
| 32 | Blademaster Leggings (12963) | 89.0 |  |  |  | 89.0 | 92.4 | 91.6 | 53.4 | 66.3 | top |  |
| 58 | Defias Enforcer's Legguards (276746) | 70.6 |  |  |  | 70.6 | 78.1 | 69.7 | 47.3 | 49.1 | unvalued: set not in the sim |  |
| 62 | Stormshroud Pants (15057) | 72.3 |  |  | 0.3 | 72.6 | 70.8 | 77.2 | 46.6 | 48.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 85 | Magister's Leggings (16687) | 52.9 |  |  | 4.0 | 57.0 | 65.2 | 56.3 | 44.0 | 37.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Leggings (16699) | 55.8 |  |  | 4.0 | 59.8 | 64.7 | 61.1 | 42.9 | 37.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Devout Skirt (16694) | 50.6 |  |  | 4.0 | 54.7 | 58.6 | 55.8 | 39.1 | 33.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | The Postmaster's Trousers (13389) | 50.6 |  |  | 1.0 | 51.6 | 55.6 | 52.7 | 36.1 | 30.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |

## feet (37 of 1087 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Treads (226803) | 110.0 |  |  | 4.0 | 114.1 | 123.7 | 116.7 | 80.9 | 73.0 | top, guide |  |
| 2 | Drudge Boots (21532) | 113.5 |  |  |  | 113.5 | 122.6 | 115.2 | 77.0 | 73.3 | top, current |  |
| 3 | Highlander's Leather Boots (20052) | 92.2 |  |  | 5.7 | 97.9 | 104.1 | 99.0 | 67.3 | 63.5 | top |  |
| 4 | Highlander's Lizardhide Boots (20053) | 89.3 |  |  | 5.7 | 95.0 | 100.9 | 96.1 | 66.0 | 60.6 | top |  |
| 5 | Ash Covered Boots (18716) | 95.2 |  |  |  | 95.2 | 100.2 | 99.0 | 57.5 | 65.7 | top, guide |  |
| 6 | Boots of Ferocity (22472) | 93.1 |  |  |  | 93.1 | 99.3 | 95.6 | 64.6 | 58.9 | top, guide |  |
| 7 | Cadaverous Walkers (14641) | 87.9 |  |  | 2.6 | 90.6 | 97.2 | 91.8 | 64.0 | 55.2 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 8 | Ravasaur Hide Footpads (279905) | 91.0 |  |  |  | 91.0 | 97.0 | 93.9 | 64.7 | 54.8 | top |  |
| 9 | Dawn Treaders (19052) | 88.0 |  |  |  | 88.0 | 95.1 | 89.4 | 59.2 | 57.0 | top |  |
| 10 | Coal Miner Boots (18043) | 87.7 |  |  |  | 87.7 | 94.5 | 90.4 | 62.2 | 53.3 | top |  |
| 11 | Feralheart Walkers (226794) | 83.0 |  |  | 4.0 | 87.1 | 92.6 | 88.2 | 60.1 | 57.0 | top |  |
| 12 | Sedge Boots (18424) | 82.9 |  |  |  | 82.9 | 89.9 | 84.7 | 57.1 | 49.6 | top |  |
| 13 | Supreme Shoes of the Champion (15435, suffix 990458) | 81.3 |  |  |  | 81.3 | 87.1 | 83.4 | 57.5 | 49.0 | top |  |
| 14 | Shadefiend Boots (11675) | 80.4 |  |  |  | 80.4 | 87.0 | 81.6 | 53.5 | 52.4 | top |  |
| 15 | Shadowcraft Boots (16711) | 76.7 |  |  | 4.0 | 80.7 | 86.8 | 81.3 | 54.1 | 55.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Adventurer's Boots of the Champion (10257, suffix 990374) | 80.6 |  |  |  | 80.6 | 86.4 | 82.8 | 57.1 | 48.6 | top |  |
| 17 | Dunestalker's Boots (20715) | 80.6 |  |  |  | 80.6 | 85.7 | 81.5 | 52.6 | 53.5 | top |  |
| 18 | Mighty Boots of the Champion (10146, suffix 990374) | 79.8 |  |  |  | 79.8 | 85.6 | 82.0 | 56.5 | 48.1 | top |  |
| 19 | Slitherscale Boots (10801) | 80.4 |  |  |  | 80.4 | 85.6 | 83.2 | 57.1 | 48.2 | top |  |
| 20 | Grand Boots of the Champion (15189, suffix 990374) | 79.4 |  |  |  | 79.4 | 85.2 | 81.6 | 56.3 | 47.9 | top |  |
| 21 | Mud Stained Boots (18476) | 79.2 |  |  |  | 79.2 | 85.0 | 81.5 | 56.1 | 47.7 | top |  |
| 22 | Mongoose Boots (18506) | 79.3 |  |  |  | 79.3 | 84.2 | 80.5 | 50.4 | 53.0 | top |  |
| 23 | Nightshade Boots of the Champion (10222, suffix 990438) | 77.3 |  |  |  | 77.3 | 82.8 | 79.5 | 54.7 | 46.6 | top |  |
| 25 | Peerless Boots of the Champion (15426, suffix 990438) | 76.5 |  |  |  | 76.5 | 82.0 | 78.7 | 54.2 | 46.2 | top |  |
| 26 | Hivethrasher's Boots (275615) | 76.3 |  |  |  | 76.3 | 81.3 | 77.5 | 49.3 | 50.2 | top |  |
| 28 | Apprentice's Protective Treads (280078) | 76.9 |  |  |  | 76.9 | 80.9 | 79.4 | 53.2 | 48.8 | top |  |
| 30 | Swiftwalker Boots (12553) | 75.3 |  |  |  | 75.3 | 79.8 | 76.3 | 48.3 | 50.5 | top |  |
| 36 | Defias Enforcer's Prowlers (287021) | 71.9 |  |  |  | 71.9 | 77.5 | 73.0 | 50.7 | 43.7 | unvalued: set not in the sim |  |
| 37 | Feralheart Galoshes (226774) | 69.1 |  |  | 4.0 | 73.1 | 77.0 | 74.4 | 51.3 | 44.1 | set partner |  |
| 38 | Feralheart Sandals (226781) | 69.1 |  |  | 4.0 | 73.1 | 77.0 | 74.4 | 51.3 | 44.1 | set partner |  |
| 42 | Highlander's Cloth Boots (20054) | 62.6 |  |  | 5.7 | 68.3 | 73.2 | 69.2 | 48.6 | 41.9 | set partner |  |
| 47 | Wildheart Boots (16715) | 62.6 |  |  | 4.0 | 66.7 | 70.2 | 67.8 | 46.9 | 40.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Dreadmist Sandals (16704) | 52.1 |  |  | 4.0 | 56.2 | 61.5 | 57.5 | 40.7 | 35.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | The Postmaster's Treads (13391) | 47.8 |  |  | 1.0 | 48.7 | 53.2 | 49.9 | 34.4 | 29.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 88 | Devout Sandals (16691) | 38.4 |  |  | 4.0 | 42.4 | 45.4 | 43.3 | 30.6 | 26.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Magister's Boots (16682) | 34.9 |  |  | 4.0 | 39.0 | 41.3 | 39.7 | 28.1 | 24.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Stormcloth Boots (10039) | 35.0 |  |  |  | 35.0 | 38.2 | 35.8 | 24.5 | 20.9 | unvalued: set not in the sim |  |

## finger (30 of 961 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ring of Awareness (272409) | 41.5 |  |  |  | 41.5 | 46.0 | 44.1 | 31.7 | 26.8 | top, guide |  |
| 2 | Band of the Steadfast Hero (22331) | 39.7 |  |  |  | 39.7 | 44.5 | 42.0 | 30.2 | 25.6 | top, guide |  |
| 3 | Myrmidon's Signet (2246) | 36.6 |  |  |  | 36.6 | 42.5 | 37.4 | 26.1 | 26.1 | top |  |
| 4 | Drakeclaw Band of Stamina (10795, suffix 287) | 35.8 |  |  |  | 35.8 | 40.9 | 37.8 | 26.6 | 22.6 | top |  |
| 4 | Drakeclaw Band of the Monkey (10795, suffix 610) | 33.6 |  |  |  | 33.6 | 37.8 | 35.3 | 23.3 | 23.6 | top |  |
| 5 | Band of Flesh (13373) | 35.3 |  |  |  | 35.3 | 40.4 | 36.1 | 25.1 | 23.1 | top, guide |  |
| 6 | Ezra's Seal of Authenticity (276396) | 34.8 |  |  |  | 34.8 | 38.7 | 36.9 | 22.9 | 25.5 | top |  |
| 7 | Ouroboros Ring (260216) | 34.9 |  |  |  | 34.9 | 38.7 | 35.1 | 24.5 | 21.1 | top, guide |  |
| 8 | Ring of Demonic Potency (18315) | 34.7 |  |  |  | 34.7 | 38.7 | 37.1 | 26.1 | 21.8 | top, guide |  |
| 9 | Naglering (11669) | 36.3 | -2.7 |  |  | 33.6 | 37.2 | 35.3 | 23.5 | 19.2 | top, guide |  |
| 10 | Opal Ring of the Defender (11980, suffix 990423) | 30.6 |  |  |  | 30.6 | 34.8 | 32.4 | 22.8 | 19.3 | top |  |
| 10 | Opal Ring of the Monkey (11980, suffix 614) | 26.8 |  |  |  | 26.8 | 30.8 | 27.5 | 17.5 | 19.9 | top |  |
| 11 | Prismatic Band of the Champion (12017, suffix 990417) | 29.7 |  |  |  | 29.7 | 33.9 | 31.0 | 22.5 | 19.4 | top |  |
| 11 | Prismatic Band of the Defender (12017, suffix 990423) | 30.6 |  |  |  | 30.6 | 34.8 | 32.4 | 22.8 | 19.3 | top |  |
| 12 | Cutthroat's Signet (272408) | 26.3 |  |  |  | 26.3 | 34.5 | 24.9 | 20.1 | 22.7 | top, current |  |
| 13 | Ring of Protection (15855) | 32.0 |  |  |  | 32.0 | 34.3 | 32.0 | 21.3 | 17.7 | top, guide |  |
| 14 | Theramore Signet (271908) | 29.3 |  |  |  | 29.3 | 34.3 | 30.0 | 21.9 | 19.2 | top |  |
| 15 | Peridot Circle of the Defender (11979, suffix 990424) | 28.9 |  |  |  | 28.9 | 32.8 | 30.6 | 21.6 | 18.2 | top |  |
| 16 | Vermilion Band of the Defender (11992, suffix 990424) | 28.9 |  |  |  | 28.9 | 32.8 | 30.6 | 21.6 | 18.2 | top |  |
| 17 | Granite Ring of the Defender (12005, suffix 990424) | 28.9 |  |  |  | 28.9 | 32.8 | 30.6 | 21.6 | 18.2 | top |  |
| 18 | Jungle Ring of the Defender (12016, suffix 990424) | 28.9 |  |  |  | 28.9 | 32.8 | 30.6 | 21.6 | 18.2 | top |  |
| 19 | Don Julio's Band (19325) | 25.4 |  |  |  | 25.4 | 32.5 | 24.9 | 24.5 | 19.3 | top, current |  |
| 20 | Militant's Band (271913) | 27.5 |  |  |  | 27.5 | 32.3 | 28.5 | 20.2 | 17.4 | top |  |
| 21 | Jasper Link of the Defender (11978, suffix 990244) | 27.2 |  |  |  | 27.2 | 30.8 | 28.8 | 20.3 | 17.1 | top |  |
| 23 | Obsidian Band of the Defender (12004, suffix 990244) | 27.2 |  |  |  | 27.2 | 30.8 | 28.8 | 20.3 | 17.1 | top |  |
| 25 | Ironback Signet (284041) | 27.2 |  |  |  | 27.2 | 30.8 | 28.8 | 20.3 | 17.1 | top |  |
| 29 | Innervating Band (18701) | 26.2 |  |  |  | 26.2 | 29.9 | 26.8 | 16.3 | 20.6 | top |  |
| 41 | Protector's Band (19514) | 24.2 |  |  |  | 24.2 | 27.8 | 24.5 | 16.3 | 19.4 | top |  |
| 90 | The Postmaster's Seal (13392) | 10.3 |  |  | 1.0 | 11.3 | 13.1 | 11.7 | 8.5 | 7.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 119 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (65 of 111 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defender's Grip Stabilizer (272440) | 32.6 |  |  |  | 32.6 | 34.5 | 35.8 | 25.1 | 20.3 | top, guide |  |
| 2 | Volunteer's Lucky Seal (271906) | 20.5 |  |  |  | 20.5 | 24.6 | 21.4 | 14.7 | 13.8 | top |  |
| 3 | Talisman of Arathor (20071) | 20.6 |  |  |  | 20.6 | 24.2 | 21.4 | 15.1 | 13.1 | top, unvalued: unmodelled use |  |
| 4 | Demon's Blood (10779) | 20.5 |  |  |  | 20.5 | 23.8 | 21.8 | 13.5 | 14.5 | top |  |
| 5 | Stormpike Insignia Rank 6 (17904) | 18.8 |  |  |  | 18.8 | 17.4 | 22.1 | -0.1 | 22.7 | top, unvalued: unmodelled use |  |
| 6 | The Lion Horn of Stormwind (14557) | 20.0 |  |  |  | 20.0 | 21.2 | 22.0 | 15.4 | 12.5 | top, guide |  |
| 7 | Chained Essence of Eranikus (10455) | 0.0 | 21.0 |  |  | 21.0 | 21.0 | 21.0 | 21.0 | 21.0 | top, current |  |
| 8 | Adaptive Combat Assistant (272437) | 5.1 | 5.8 |  |  | 10.9 | 9.2 | 20.3 | 16.7 | 16.5 | top, current |  |
| 9 | Talisman of Arathor (21117) | 17.2 |  |  |  | 17.2 | 20.2 | 17.8 | 12.6 | 10.9 | top, unvalued: unmodelled use |  |
| 10 | Enriched Seal (271903) | 17.2 |  |  |  | 17.2 | 20.2 | 17.8 | 12.6 | 10.9 | top |  |
| 11 | Guardian Talisman (1490) | 15.5 |  |  |  | 15.5 | 18.2 | 16.0 | 11.4 | 9.8 | top |  |
| 12 | Ultra-Flash Shadow Reflector (18639) | 14.0 |  |  |  | 14.0 | 17.6 | 14.4 | 7.7 | 11.0 | top, unvalued: unmodelled use |  |
| 13 | Parachute-Priest Pager (274761) | 14.0 |  |  |  | 14.0 | 17.6 | 14.4 | 7.7 | 11.0 | top |  |
| 14 | Sayaad Charm (284231) | 14.0 |  |  |  | 14.0 | 17.6 | 14.4 | 7.7 | 11.0 | top |  |
| 15 | Fingerbreaker Stamp (276743) | 15.0 |  |  |  | 15.0 | 15.9 | 16.5 | 11.6 | 9.4 | top |  |
| 16 | Darkmoon Card: Heroism (19287) | 0.0 | 15.2 |  |  | 15.2 | 15.2 | 15.2 | 15.2 | 15.2 | top |  |
| 17 | Mark of the Chosen (17774) | 0.0 | 13.4 |  |  | 13.4 | 13.4 | 13.4 | 13.4 | 13.4 | top, guide |  |
| 18 | Mushgog's Crown of Thorns (277558) | 10.5 |  |  |  | 10.5 | 13.2 | 10.8 | 5.8 | 8.3 | top |  |
| 19 | Scalding Flamehoof (280074) | 10.6 |  |  |  | 10.6 | 12.2 | 10.8 | 7.2 | 8.2 | top |  |
| 20 | Force of Will (11810) | 10.0 | 0.8 |  |  | 10.8 | 11.4 | 11.8 | 8.5 | 7.0 | top, guide |  |
| 21 | Smotts' Compass (4130) | 9.4 |  |  |  | 9.4 | 8.7 | 11.0 | -0.0 | 11.4 | top |  |
| 22 | Mark of Tyranny (13966) | 9.4 |  |  |  | 9.4 | 8.7 | 11.0 | -0.0 | 11.4 | top, guide |  |
| 23 | Stormpike Insignia Rank 3 (17901) | 9.4 |  |  |  | 9.4 | 8.7 | 11.0 | -0.0 | 11.4 | top, unvalued: unmodelled use |  |
| 24 | Stormpike Insignia Rank 4 (17902) | 9.4 |  |  |  | 9.4 | 8.7 | 11.0 | -0.0 | 11.4 | top, unvalued: unmodelled use |  |
| 25 | Stormpike Insignia Rank 5 (17903) | 9.4 |  |  |  | 9.4 | 8.7 | 11.0 | -0.0 | 11.4 | top, unvalued: unmodelled use |  |
| 26 | Arena Grand Master (19024) | 9.4 |  |  |  | 9.4 | 8.7 | 11.0 | -0.0 | 11.4 | top, unvalued: unmodelled use |  |
| 27 | Cannonball Runner (13382) | 1.3 | 6.5 |  |  | 7.7 | 10.1 | 6.7 | 9.2 | 8.4 | top, guide |  |
| 28 | Hand of Justice (11815) | 1.3 | 7.0 |  |  | 8.2 | 8.3 | 8.0 | 8.2 | 8.2 | top, guide |  |
| 30 | Infernal Lasso (219345) | 0.0 | 7.9 |  |  | 7.9 | 7.9 | 7.9 | 7.9 | 7.9 | top |  |
| 31 | Barov Peasant Caller (14023) | 0.0 | 7.9 |  |  | 7.9 | 7.9 | 7.9 | 7.9 | 7.9 | top |  |
| 33 | Heart of Wyrmthalak (22321) | -0.6 | 7.6 |  |  | 6.9 | 7.5 | 7.3 | 6.8 | 7.7 | guide |  |
| 35 | Smoking Heart of the Mountain (11811) | 5.4 |  |  |  | 5.4 | 7.3 | 5.7 | 3.1 | 4.5 | guide |  |
| 37 | Cleansed Vilebranch Medallion (270275) | 3.3 |  |  |  | 3.3 | 6.8 | 1.6 | 5.3 | 4.2 | guide |  |
| 39 | Darkmoon Card: Maelstrom (19289) | 0.0 | 4.8 |  |  | 4.8 | 4.8 | 4.8 | 4.8 | 4.8 | guide |  |
| 43 | Bolt's Charged Eyeball (280032) | 0.0 | 4.3 |  |  | 4.3 | 4.3 | 4.3 | 4.3 | 4.3 | guide |  |
| 53 | Vigilance Charm (18370) | 2.2 |  |  |  | 2.2 | 2.5 | 1.9 | 2.2 | 2.3 | guide |  |
| 55 | Heart of Noxxion (17744) | 1.5 |  |  |  | 1.5 | 2.0 | 1.5 | 1.4 | 1.0 | unvalued: unmodelled use |  |
| 58 | Hyper-Radiant Flame Reflector (18638) | -0.9 |  |  |  | -0.9 | -0.1 | -0.4 | -1.1 | 0.2 | unvalued: unmodelled use |  |
| 61 | Thunderbrew's Boot Flask (744) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 73 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 74 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 103 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (62 of 888 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Unyielding Maul (18531) | 79.7 |  |  |  | 79.7 | 85.3 | 82.6 | 56.0 | 46.3 | top, top two-hand, guide | yes |
| 2 | Tuskblade Halberd (280059) | 50.2 |  |  |  | 50.2 | 53.4 | 68.5 | 47.1 | 49.1 | top, top two-hand, guide |  |
| 3 | Headmaster's Charge (13937) | 51.5 | 0.2 |  |  | 51.7 | 60.7 | 53.7 | 38.0 | 32.9 | top, top two-hand |  |
| 4 | Ice Barbed Spear (19106) | 52.2 |  |  |  | 52.2 | 60.1 | 53.2 | 34.9 | 39.9 | top, top two-hand |  |
| 5 | Fierce Mauler of the Champion (15266, suffix 990575) | 51.8 |  |  |  | 51.8 | 59.0 | 54.3 | 39.2 | 33.7 | top, top two-hand |  |
| 6 | Brutehammer of the Champion (15267, suffix 990575) | 51.8 |  |  |  | 51.8 | 59.0 | 54.3 | 39.2 | 33.7 | top, top two-hand |  |
| 7 | Headspike (10799) | 51.7 |  |  |  | 51.7 | 58.6 | 54.2 | 39.5 | 34.0 | top, top two-hand |  |
| 8 | Manual Crowd Pummeler (9449) | 7.1 | 49.8 |  |  | 57.0 | 57.7 | 56.5 | 55.0 | 57.1 | top, top two-hand, guide |  |
| 9 | Ironbark Staff (20069) | 52.4 |  |  |  | 52.4 | 55.9 | 55.5 | 40.7 | 32.0 | top, top two-hand |  |
| 10 | Painbringer of Stamina (15265, suffix 343) | 44.6 |  |  |  | 44.6 | 52.5 | 46.3 | 32.8 | 28.3 | top |  |
| 10 | Painbringer of the Champion (15265, suffix 990546) | 45.6 |  |  |  | 45.6 | 52.1 | 47.8 | 34.5 | 29.7 | top, top two-hand |  |
| 10 | Painbringer of the Monkey (15265, suffix 632) | 41.3 |  |  |  | 41.3 | 47.7 | 42.5 | 27.0 | 30.8 | top |  |
| 11 | Magus Long Staff of Stamina (15276, suffix 343) | 44.6 |  |  |  | 44.6 | 52.5 | 46.3 | 32.8 | 28.3 | top, top two-hand |  |
| 11 | Magus Long Staff of the Monkey (15276, suffix 632) | 41.3 |  |  |  | 41.3 | 47.7 | 42.5 | 27.0 | 30.8 | top |  |
| 12 | Solstice Staff of Stamina (15278, suffix 343) | 44.6 |  |  |  | 44.6 | 52.5 | 46.3 | 32.8 | 28.3 | top |  |
| 12 | Solstice Staff of the Monkey (15278, suffix 632) | 41.3 |  |  |  | 41.3 | 47.7 | 42.5 | 27.0 | 30.8 | top |  |
| 13 | Impervious Giant (11921) | 43.0 |  |  |  | 43.0 | 51.9 | 43.8 | 37.6 | 29.6 | top, top two-hand, guide |  |
| 14 | Backbreaker of Stamina (15264, suffix 342) | 42.9 |  |  |  | 42.9 | 50.5 | 44.6 | 31.5 | 27.2 | top |  |
| 14 | Backbreaker of the Champion (15264, suffix 990516) | 43.9 |  |  |  | 43.9 | 50.0 | 46.0 | 33.3 | 28.6 | top |  |
| 14 | Backbreaker of the Monkey (15264, suffix 629) | 38.9 |  |  |  | 38.9 | 44.8 | 40.0 | 25.4 | 29.0 | top |  |
| 15 | Crackling Staff (19102) | 42.9 |  |  |  | 42.9 | 50.5 | 44.6 | 31.5 | 27.2 | top |  |
| 16 | Lord Valthalak's Staff of Command (22335) | 38.6 |  |  |  | 38.6 | 49.7 | 38.0 | 31.9 | 26.8 | top |  |
| 17 | Monstrous Glaive (18502) | 42.0 |  |  |  | 42.0 | 49.2 | 43.1 | 31.5 | 27.6 | top |  |
| 18 | Scarlet Bonebreaker (276403) | 41.8 |  |  |  | 41.8 | 48.9 | 42.9 | 31.2 | 27.4 | top |  |
| 19 | Hand of the Zealous (276397) | 41.9 |  |  |  | 41.9 | 47.7 | 44.5 | 32.8 | 27.0 | top |  |
| 20 | Diviner Long Staff of Stamina (15274, suffix 340) | 39.5 |  |  |  | 39.5 | 46.4 | 41.0 | 29.0 | 25.0 | top |  |
| 23 | The Unstoppable Force (19323) | 41.5 |  |  |  | 41.5 | 45.4 | 44.4 | 35.4 | 28.7 | top, top two-hand, current: unmodelled chance on hit |  |
| 25 | Stoneraven (13059) | 37.9 |  |  |  | 37.9 | 43.7 | 38.6 | 26.0 | 28.7 | top |  |
| 26 | Hammer of Thundering Hooves (280018) | 38.6 |  |  |  | 38.6 | 43.6 | 40.2 | 31.7 | 27.0 | top |  |
| 27 | Thorium Poleaxe (250615) | 37.9 |  |  |  | 37.9 | 43.0 | 38.3 | 23.6 | 31.9 | top, top two-hand |  |
| 32 | Spire of the Stoneshaper (12532) | 34.3 |  |  |  | 34.3 | 40.4 | 35.6 | 25.2 | 21.8 | unvalued: unmodelled use |  |
| 33 | Bear Poking Stick (274419) | 35.4 |  |  |  | 35.4 | 40.1 | 35.7 | 22.0 | 30.0 | top |  |
| 35 | Flame Wrath (11809) | 31.4 | 1.0 |  |  | 32.4 | 37.8 | 33.2 | 24.6 | 21.8 | guide |  |
| 50 | Blade of the New Moon (18372) | 25.8 |  |  |  | 25.8 | 30.3 | 26.7 | 18.9 | 16.3 | top one-hand |  |
| 53 | Timeworn Mace (18376) | 25.9 |  |  |  | 25.9 | 29.3 | 26.3 | 18.7 | 16.2 | top one-hand |  |
| 54 | Dire Nail of Stamina (10828, suffix 188) | 24.1 |  |  |  | 24.1 | 28.6 | 25.0 | 17.1 | 15.8 | top one-hand |  |
| 54 | Dire Nail of the Monkey (10828, suffix 604) | 22.2 |  |  |  | 22.2 | 26.0 | 22.9 | 14.3 | 16.5 | top one-hand |  |
| 55 | Hurley's Tankard (18044) | 24.2 |  |  |  | 24.2 | 28.1 | 25.0 | 16.8 | 16.7 | top one-hand |  |
| 56 | Scarlet Kris (5267) | 24.3 |  |  |  | 24.3 | 28.0 | 25.0 | 15.9 | 18.1 | top one-hand |  |
| 57 | Mastersmith's Hammer (18048) | 19.7 |  |  |  | 19.7 | 27.5 | 18.4 | 18.1 | 14.8 | top one-hand |  |
| 58 | Guerrilla's Jagged Mace (271936) | 23.4 |  |  |  | 23.4 | 27.4 | 24.1 | 17.4 | 15.2 | top one-hand |  |
| 59 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 24.1 |  |  |  | 24.1 | 27.4 | 25.3 | 18.2 | 15.6 | top one-hand |  |
| 61 | Hammer of the Vesper (18683) | 22.4 |  |  |  | 22.4 | 26.2 | 22.9 | 16.9 | 14.9 | top one-hand |  |
| 63 | Willey's Back Scratcher (22404) | 22.3 |  |  |  | 22.3 | 26.1 | 22.8 | 16.8 | 14.8 | top one-hand |  |
| 65 | Dustwallow Dirk (279474) | 21.5 |  |  |  | 21.5 | 24.9 | 22.1 | 14.6 | 15.2 | top one-hand |  |
| 74 | Tunnelweb Pincer (280085) | 20.5 |  |  |  | 20.5 | 23.1 | 21.6 | 14.5 | 15.1 | top one-hand |  |
| 75 | Sageclaw (20070) | 21.2 |  |  |  | 21.2 | 22.7 | 22.8 | 17.1 | 13.3 | top one-hand |  |
| 79 | Fist of Stone (17733) | 18.9 |  |  |  | 18.9 | 22.2 | 19.6 | 13.9 | 12.0 | unvalued: unmodelled chance on hit |  |
| 140 | Fist of the Damned (10804) | 5.0 |  |  |  | 5.0 | 5.3 | 5.5 | 3.9 | 3.1 | unvalued: unmodelled chance on hit |  |
| 145 | Enchanted Azsharite Felbane Staff (10698) | 4.2 |  |  |  | 4.2 | 4.6 | 3.5 | 4.1 | 4.2 | unvalued: unmodelled use |  |
| 147 | Fist of Stone (17943) | 4.4 |  |  |  | 4.4 | 4.3 | 4.3 | 2.6 | 2.1 | unvalued: unmodelled chance on hit |  |
| 151 | Hammer of the Titans (12796) | 3.3 |  |  |  | 3.3 | 3.7 | 2.9 | 3.3 | 3.4 | unvalued: unmodelled chance on hit |  |
| 170 | Enchanted Azsharite Felbane Dagger (10697) | 1.9 |  |  |  | 1.9 | 2.1 | 1.6 | 1.8 | 1.9 | unvalued: unmodelled use |  |
| 196 | Smoldering Claw (12243) | -0.5 |  |  |  | -0.5 | -0.1 | -0.2 | -0.6 | 0.1 | unvalued: unmodelled chance on hit |  |
| 200 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 201 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 203 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 205 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 206 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 207 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 209 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 216 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (40 of 724 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Insurgent's Manifesto (271932) | 29.2 |  |  |  | 29.2 | 34.3 | 30.3 | 21.4 | 18.5 | top |  |
| 2 | High Councillor's Scepter of Stamina (15941, suffix 333) | 27.5 |  |  |  | 27.5 | 32.3 | 28.5 | 20.2 | 17.4 | top |  |
| 2 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 26.8 |  |  |  | 26.8 | 30.8 | 27.5 | 17.5 | 19.9 | top |  |
| 3 | Master's Rod of Stamina (15942, suffix 333) | 27.5 |  |  |  | 27.5 | 32.3 | 28.5 | 20.2 | 17.4 | top |  |
| 3 | Master's Rod of the Monkey (15942, suffix 614) | 26.8 |  |  |  | 26.8 | 30.8 | 27.5 | 17.5 | 19.9 | top |  |
| 4 | Eternal Rod of Stamina (15989, suffix 333) | 27.5 |  |  |  | 27.5 | 32.3 | 28.5 | 20.2 | 17.4 | top |  |
| 4 | Eternal Rod of the Monkey (15989, suffix 614) | 26.8 |  |  |  | 26.8 | 30.8 | 27.5 | 17.5 | 19.9 | top |  |
| 5 | Elegant Scepter of Stamina (15940, suffix 287) | 25.8 |  |  |  | 25.8 | 30.3 | 26.7 | 18.9 | 16.3 | top |  |
| 5 | Elegant Scepter of the Monkey (15940, suffix 611) | 24.3 |  |  |  | 24.3 | 28.0 | 25.0 | 15.9 | 18.1 | top |  |
| 6 | Bonecaster's Star of Stamina (15986, suffix 287) | 25.8 |  |  |  | 25.8 | 30.3 | 26.7 | 18.9 | 16.3 | top |  |
| 6 | Bonecaster's Star of the Monkey (15986, suffix 611) | 24.3 |  |  |  | 24.3 | 28.0 | 25.0 | 15.9 | 18.1 | top |  |
| 7 | Astral Orb of Stamina (15987, suffix 287) | 25.8 |  |  |  | 25.8 | 30.3 | 26.7 | 18.9 | 16.3 | top |  |
| 7 | Astral Orb of the Monkey (15987, suffix 611) | 24.3 |  |  |  | 24.3 | 28.0 | 25.0 | 15.9 | 18.1 | top |  |
| 8 | Resplendent Orb of Stamina (15988, suffix 287) | 25.8 |  |  |  | 25.8 | 30.3 | 26.7 | 18.9 | 16.3 | top |  |
| 8 | Resplendent Orb of the Monkey (15988, suffix 611) | 24.3 |  |  |  | 24.3 | 28.0 | 25.0 | 15.9 | 18.1 | top |  |
| 9 | Mystical Orb of Stamina (15938, suffix 218) | 24.0 |  |  |  | 24.0 | 28.3 | 25.0 | 17.7 | 15.2 | top |  |
| 9 | Mystical Orb of the Monkey (15938, suffix 608) | 21.9 |  |  |  | 21.9 | 25.2 | 22.5 | 14.3 | 16.3 | top |  |
| 10 | Councillor's Scepter of Stamina (15939, suffix 218) | 24.0 |  |  |  | 24.0 | 28.3 | 25.0 | 17.7 | 15.2 | top |  |
| 10 | Councillor's Scepter of the Monkey (15939, suffix 608) | 21.9 |  |  |  | 21.9 | 25.2 | 22.5 | 14.3 | 16.3 | top |  |
| 11 | Opulent Scepter of Stamina (15984, suffix 218) | 24.0 |  |  |  | 24.0 | 28.3 | 25.0 | 17.7 | 15.2 | top |  |
| 11 | Opulent Scepter of the Monkey (15984, suffix 608) | 21.9 |  |  |  | 21.9 | 25.2 | 22.5 | 14.3 | 16.3 | top |  |
| 12 | Arachnidian Branch of Stamina (15985, suffix 218) | 24.0 |  |  |  | 24.0 | 28.3 | 25.0 | 17.7 | 15.2 | top |  |
| 12 | Arachnidian Branch of the Monkey (15985, suffix 608) | 21.9 |  |  |  | 21.9 | 25.2 | 22.5 | 14.3 | 16.3 | top |  |
| 13 | Brightly Glowing Stone (18523) | 24.0 |  |  |  | 24.0 | 28.3 | 25.0 | 17.7 | 15.2 | top |  |
| 14 | Insurgent's Manifesto (271933) | 24.0 |  |  |  | 24.0 | 28.3 | 25.0 | 17.7 | 15.2 | top |  |
| 15 | Abjurer's Crystal of Stamina (9944, suffix 217) | 22.3 |  |  |  | 22.3 | 26.2 | 23.2 | 16.4 | 14.2 | top |  |
| 15 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 21.9 |  |  |  | 21.9 | 25.2 | 22.5 | 14.3 | 16.3 | top |  |
| 16 | Duskwoven Branch of Stamina (15936, suffix 217) | 22.3 |  |  |  | 22.3 | 26.2 | 23.2 | 16.4 | 14.2 | top |  |
| 16 | Duskwoven Branch of the Monkey (15936, suffix 608) | 21.9 |  |  |  | 21.9 | 25.2 | 22.5 | 14.3 | 16.3 | top |  |
| 17 | Faintly Glowing Orb (279912) | 22.3 |  |  |  | 22.3 | 26.2 | 23.2 | 16.4 | 14.2 | top |  |
| 18 | Tome of Knowledge (13385) | 21.2 |  |  |  | 21.2 | 24.4 | 21.5 | 14.5 | 16.3 | top |  |
| 19 | Gossamer Rod of Stamina (7557, suffix 188) | 20.6 |  |  |  | 20.6 | 24.2 | 21.4 | 15.1 | 13.1 | top |  |
| 19 | Gossamer Rod of the Monkey (7557, suffix 605) | 19.5 |  |  |  | 19.5 | 22.4 | 20.0 | 12.7 | 14.5 | top |  |
| 20 | Bloodwoven Rod of Stamina (15982, suffix 188) | 20.6 |  |  |  | 20.6 | 24.2 | 21.4 | 15.1 | 13.1 | top |  |
| 20 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 19.5 |  |  |  | 19.5 | 22.4 | 20.0 | 12.7 | 14.5 | top |  |
| 21 | Gaea's Scepter of Stamina (15983, suffix 188) | 20.6 |  |  |  | 20.6 | 24.2 | 21.4 | 15.1 | 13.1 | top |  |
| 21 | Gaea's Scepter of the Monkey (15983, suffix 605) | 19.5 |  |  |  | 19.5 | 22.4 | 20.0 | 12.7 | 14.5 | top |  |
| 25 | Furbolg Medicine Pouch (16768) | 17.2 |  |  |  | 17.2 | 20.2 | 17.8 | 12.6 | 10.9 | unvalued: unmodelled use |  |
| 54 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Lapidis Tankard of Tidesippe (4696) | -10.7 |  |  |  | -10.7 | -11.8 | -10.8 | -4.9 | -10.8 | unvalued: unmodelled use |  |

## ranged (8 of 8 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 2.0 |  |  | 2.0 | 2.0 | 2.0 | 2.0 | 2.0 | top, current |  |
| 2 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 6 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

