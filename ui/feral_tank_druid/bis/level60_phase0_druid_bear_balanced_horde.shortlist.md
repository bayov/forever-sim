# Shortlist: druid_bear_balanced

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `58bcdd60b8be4cddd236`, in 2m17s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.0% (below 8% hit), Defense 306.0 (below 440 Defense).

Final set: hit 7.0% (below 8% hit), Defense 317.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 8.9587, Dodge 6.2490, Hit 4.1447, Defense 3.0964, Crit 2.5176, Stamina 1.5397
- below 8% hit: Crit 5.5220, Hit 4.6606, Expertise 3.9682, Defense 2.4666, Dodge 2.3027, Stamina 1.5158
- above 8% hit: Expertise 9.2453, Dodge 6.9952, Defense 2.7622, Crit 2.3844, Stamina 1.8272, Hit 1.4153
- below 440 Defense: Expertise 6.3645, Dodge 5.3803, Hit 2.9102, Crit 2.1147, Defense 1.7736, Stamina 1.1458
- above 440 Defense: Dodge 9.7648, Expertise 5.5767, Hit 3.0524, Defense 1.6487, Stamina 1.0368, Crit 1.0133

## head (30 of 1233 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Faceguard (226801) | 135.6 |  |  | 1.3 | 136.9 | 130.7 | 144.8 | 96.7 | 90.1 | top, guide |  |
| 2 | Warbear Helm (252485) | 123.7 |  |  |  | 123.7 | 120.7 | 134.2 | 89.3 | 83.9 | top, guide |  |
| 3 | Bone Ring Helm (14539) | 117.8 |  |  |  | 117.8 | 112.1 | 125.8 | 81.8 | 75.6 | top, guide |  |
| 4 | Shadowcraft Cap (16707) | 101.1 |  |  | 2.0 | 103.1 | 99.7 | 110.2 | 74.1 | 70.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Feralheart Cap (226792) | 102.1 |  |  | 1.3 | 103.4 | 103.7 | 109.3 | 75.0 | 70.3 | top |  |
| 6 | Supreme Crown of the Champion (15439, suffix 990575) | 102.6 |  |  |  | 102.6 | 96.5 | 106.8 | 69.8 | 64.4 | top |  |
| 7 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 101.8 |  |  |  | 101.8 | 95.7 | 106.0 | 69.3 | 64.0 | top |  |
| 8 | Mighty Helmet of the Champion (10150, suffix 990575) | 101.5 |  |  |  | 101.5 | 95.4 | 105.7 | 69.0 | 63.7 | top |  |
| 9 | Grand Crown of the Champion (15193, suffix 990575) | 101.5 |  |  |  | 101.5 | 95.4 | 105.7 | 69.0 | 63.7 | top |  |
| 10 | Tattered Leather Hood (18698) | 99.9 |  |  |  | 99.9 | 97.0 | 105.3 | 70.4 | 66.0 | top, guide |  |
| 11 | Nightshade Helmet of the Champion (10226, suffix 990575) | 100.7 |  |  |  | 100.7 | 94.6 | 104.9 | 68.5 | 63.3 | top |  |
| 12 | Ghostshroud (11925) | 98.7 |  |  |  | 98.7 | 94.8 | 104.5 | 70.1 | 67.0 | top |  |
| 13 | Shapeshifter's Helm (270117) | 101.8 |  |  |  | 101.8 | 94.2 | 104.2 | 68.9 | 65.4 | top |  |
| 14 | Peerless Headband of the Champion (15430, suffix 990543) | 98.4 |  |  |  | 98.4 | 92.4 | 102.3 | 66.9 | 61.8 | top |  |
| 15 | Felhide Cap (18325) | 96.3 |  |  |  | 96.3 | 91.5 | 101.0 | 66.9 | 64.4 | top |  |
| 16 | Horns of Varrox (280076) | 96.4 |  |  |  | 96.4 | 92.3 | 100.8 | 67.2 | 62.9 | top |  |
| 17 | Mask of the Unforgiven (13404) | 100.0 |  |  |  | 100.0 | 97.5 | 96.8 | 66.9 | 61.3 | top, current |  |
| 18 | Defias Enforcer's Mask (287019) | 90.6 |  |  |  | 90.6 | 83.6 | 97.0 | 64.3 | 59.1 | top, guide: set not in the sim |  |
| 19 | Wanderer's Hat of the Champion (10111, suffix 990546) | 91.6 |  |  |  | 91.6 | 86.3 | 95.5 | 62.4 | 57.6 | top |  |
| 20 | Praetorian Coif of the Champion (15185, suffix 990546) | 91.6 |  |  |  | 91.6 | 86.3 | 95.5 | 62.4 | 57.6 | top |  |
| 21 | Eye of Rend (12587) | 90.4 |  |  |  | 90.4 | 92.9 | 94.2 | 64.2 | 58.1 | top |  |
| 24 | Feralheart Headdress (226786) | 84.6 |  |  | 1.3 | 86.0 | 85.8 | 91.2 | 59.9 | 53.9 | set partner |  |
| 25 | Feralheart Cowl (226773) | 83.1 |  |  | 1.3 | 84.5 | 84.3 | 89.4 | 58.8 | 52.9 | set partner |  |
| 41 | Wildheart Cowl (16720) | 70.9 |  |  | 2.0 | 72.9 | 70.4 | 76.4 | 51.0 | 46.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Dreadmist Mask (16698) | 50.3 |  |  | 1.3 | 51.6 | 50.0 | 56.3 | 36.8 | 33.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Devout Crown (16693) | 47.2 |  |  | 1.3 | 48.5 | 47.0 | 52.7 | 34.5 | 31.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Magister's Crown (16686) | 42.6 |  |  | 1.3 | 43.9 | 42.5 | 47.3 | 31.1 | 28.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | The Postmaster's Band (13390) | 42.2 |  |  | 1.6 | 43.9 | 42.4 | 47.1 | 31.1 | 28.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 108 | Twilight Cultist Cowl (20408) | 24.2 |  |  |  | 24.2 | 23.0 | 24.5 | 15.9 | 14.7 | unvalued: set not in the sim |  |
| 115 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (33 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Medallion of Grand Marshal Morris (13091) | 41.7 |  |  |  | 41.7 | 35.3 | 40.4 | 25.8 | 23.7 | top, guide |  |
| 2 | Horn of Ve'han (275736) | 36.3 |  |  |  | 36.3 | 33.5 | 33.9 | 24.1 | 22.6 | top, guide |  |
| 3 | Mark of Captivity (287024) | 34.1 |  |  |  | 34.1 | 31.1 | 35.5 | 23.3 | 21.6 | top |  |
| 4 | Amulet of the Darkmoon (19491) | 31.8 |  |  |  | 31.8 | 31.6 | 35.3 | 25.4 | 25.8 | top, current |  |
| 5 | Artifact Seeker's Pendant (277202) | 29.6 |  |  |  | 29.6 | 29.5 | 33.8 | 23.1 | 22.3 | top |  |
| 6 | Prismatic Pendant of the Champion (12048, suffix 990417) | 29.4 |  |  |  | 29.4 | 27.7 | 31.8 | 20.9 | 19.3 | top |  |
| 6 | Prismatic Pendant of the Defender (12048, suffix 990423) | 30.9 |  |  |  | 30.9 | 28.1 | 33.0 | 20.8 | 19.0 | top |  |
| 7 | Evil Eye Pendant (18381) | 32.8 |  |  |  | 32.8 | 27.9 | 31.0 | 21.4 | 21.5 | top, guide |  |
| 8 | Vermilion Necklace of the Champion (12027, suffix 990421) | 27.7 |  |  |  | 27.7 | 25.8 | 29.7 | 19.5 | 18.0 | top |  |
| 8 | Vermilion Necklace of the Defender (12027, suffix 990424) | 29.3 |  |  |  | 29.3 | 26.5 | 31.1 | 19.7 | 18.0 | top |  |
| 9 | Granite Necklace of the Champion (12036, suffix 990421) | 27.7 |  |  |  | 27.7 | 25.8 | 29.7 | 19.5 | 18.0 | top |  |
| 9 | Granite Necklace of the Defender (12036, suffix 990424) | 29.3 |  |  |  | 29.3 | 26.5 | 31.1 | 19.7 | 18.0 | top |  |
| 10 | Jungle Necklace of the Champion (12046, suffix 990421) | 27.7 |  |  |  | 27.7 | 25.8 | 29.7 | 19.5 | 18.0 | top |  |
| 10 | Jungle Necklace of the Defender (12046, suffix 990424) | 29.3 |  |  |  | 29.3 | 26.5 | 31.1 | 19.7 | 18.0 | top |  |
| 11 | Talisman of Evasion (13177) | 30.7 |  |  |  | 30.7 | 22.8 | 29.8 | 20.8 | 25.0 | top, guide |  |
| 12 | Scout's Medallion (19534) | 26.5 |  |  |  | 26.5 | 25.8 | 29.9 | 20.4 | 20.4 | top |  |
| 13 | Abyssal War Beads (20695) | 25.3 |  |  |  | 25.3 | 25.5 | 29.5 | 19.6 | 18.1 | top |  |
| 14 | Verek's Collar (11755) | 27.7 |  |  |  | 27.7 | 22.1 | 29.4 | 20.3 | 23.6 | top |  |
| 15 | Quicksilver Pendant of the Champion (12026, suffix 990240) | 26.1 |  |  |  | 26.1 | 24.3 | 27.9 | 18.3 | 17.0 | top |  |
| 15 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 27.8 |  |  |  | 27.8 | 25.0 | 29.3 | 18.6 | 17.0 | top |  |
| 16 | Obsidian Pendant of the Champion (12035, suffix 990240) | 26.1 |  |  |  | 26.1 | 24.3 | 27.9 | 18.3 | 17.0 | top |  |
| 16 | Obsidian Pendant of the Defender (12035, suffix 990244) | 27.8 |  |  |  | 27.8 | 25.0 | 29.3 | 18.6 | 17.0 | top |  |
| 17 | Swamp Pendant of the Champion (12045, suffix 990240) | 26.1 |  |  |  | 26.1 | 24.3 | 27.9 | 18.3 | 17.0 | top |  |
| 17 | Swamp Pendant of the Defender (12045, suffix 990244) | 27.8 |  |  |  | 27.8 | 25.0 | 29.3 | 18.6 | 17.0 | top |  |
| 18 | Frostwolf Legionnaire's Pendant (19095) | 25.1 |  |  |  | 25.1 | 25.2 | 29.3 | 19.4 | 17.9 | top |  |
| 19 | Anastari Heirloom (18728) | 24.4 |  |  |  | 24.4 | 23.4 | 28.3 | 17.3 | 15.7 | top |  |
| 20 | Selenium Chain of the Defender (12025, suffix 990245) | 26.2 |  |  |  | 26.2 | 23.5 | 27.5 | 17.4 | 15.9 | top |  |
| 21 | Marble Necklace of the Defender (12034, suffix 990245) | 26.2 |  |  |  | 26.2 | 23.5 | 27.5 | 17.4 | 15.9 | top |  |
| 25 | Woven Ivy Necklace (19159) | 23.5 |  |  |  | 23.5 | 23.3 | 26.6 | 18.4 | 18.0 | top |  |
| 26 | Conqueror's Medallion (12059) | 23.0 |  |  |  | 23.0 | 23.2 | 26.2 | 18.2 | 17.5 | top |  |
| 31 | Everstaring Abomination Eye (284097) | 24.2 |  |  |  | 24.2 | 24.4 | 25.2 | 17.8 | 16.5 | top |  |
| 43 | Beads of Ogre Might (22150) | 17.6 |  |  |  | 17.6 | 18.6 | 16.7 | 13.8 | 13.4 | guide |  |
| 50 | Lei of Lilies (1315) | 15.4 |  |  |  | 15.4 | 15.1 | 18.2 | 11.4 | 10.3 | unvalued: unmodelled use |  |

## shoulder (33 of 1093 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defiler's Leather Shoulders (20194) | 110.6 |  |  | 4.9 | 115.5 | 111.2 | 121.2 | 83.6 | 78.8 | top, current |  |
| 2 | Defiler's Lizardhide Shoulders (20175) | 106.2 |  |  | 4.9 | 111.1 | 107.0 | 116.6 | 80.2 | 74.8 | top |  |
| 3 | Feralheart Pauldrons (226798) | 109.1 |  |  | 1.3 | 110.5 | 104.2 | 114.6 | 76.5 | 71.3 | top, guide |  |
| 4 | Darkspear Pauldrons (272105) | 97.7 |  |  |  | 97.7 | 96.8 | 102.7 | 69.4 | 66.0 | top, guide |  |
| 5 | Golden Mantle of the Dawn (19058) | 91.5 |  |  |  | 91.5 | 89.0 | 98.1 | 65.5 | 61.7 | top |  |
| 6 | Atal'ai Spaulders of Stamina (10783, suffix 337) | 82.2 |  |  |  | 82.2 | 78.6 | 88.2 | 56.9 | 51.4 | top, guide |  |
| 6 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 81.0 |  |  |  | 81.0 | 77.2 | 85.5 | 56.6 | 52.8 | top |  |
| 7 | Wyrmtongue Shoulders (13358) | 83.0 |  |  |  | 83.0 | 79.6 | 87.4 | 58.6 | 56.5 | top |  |
| 8 | Adventurer's Shoulders of the Champion (10263, suffix 990458) | 83.6 |  |  |  | 83.6 | 79.0 | 87.1 | 57.0 | 52.6 | top |  |
| 9 | Supreme Shoulders of the Champion (15441, suffix 990458) | 83.6 |  |  |  | 83.6 | 79.0 | 87.1 | 57.0 | 52.6 | top |  |
| 10 | Mighty Spaulders of the Champion (10153, suffix 990374) | 83.0 |  |  |  | 83.0 | 78.3 | 86.4 | 56.5 | 52.1 | top |  |
| 11 | Feralheart Epaulets (226790) | 80.1 |  |  | 1.3 | 81.5 | 80.4 | 85.5 | 58.1 | 54.4 | top |  |
| 12 | Shadowcraft Spaulders (16708) | 79.6 |  |  | 2.0 | 81.7 | 78.5 | 85.1 | 58.2 | 56.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Darkspear Shoulders (272104) | 79.8 |  |  |  | 79.8 | 76.8 | 84.9 | 55.0 | 50.1 | top |  |
| 14 | Nightshade Spaulders of the Champion (10228, suffix 990374) | 81.5 |  |  |  | 81.5 | 76.9 | 84.9 | 55.5 | 51.2 | top |  |
| 15 | Grand Shoulders of the Champion (15693, suffix 990438) | 79.6 |  |  |  | 79.6 | 75.0 | 82.7 | 54.1 | 49.9 | top |  |
| 16 | Peerless Shoulders of the Champion (15432, suffix 990438) | 79.2 |  |  |  | 79.2 | 74.6 | 82.3 | 53.8 | 49.7 | top |  |
| 17 | Flamescarred Shoulders (18374) | 77.0 |  |  |  | 77.0 | 75.8 | 81.6 | 55.0 | 51.9 | top |  |
| 18 | Icy Tomb Spaulders (18699) | 78.1 |  |  |  | 78.1 | 73.3 | 81.0 | 53.1 | 50.5 | top |  |
| 19 | Stormshroud Shoulders (15058) | 75.5 |  |  | 0.6 | 76.1 | 72.5 | 80.8 | 53.7 | 53.2 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 20 | Death's Clutch (14503) | 77.9 |  |  |  | 77.9 | 75.8 | 80.0 | 55.0 | 52.2 | top |  |
| 21 | Spaulders of the Unseen (13116) | 76.5 |  |  |  | 76.5 | 73.3 | 79.9 | 53.8 | 52.0 | top |  |
| 22 | Wanderer's Shoulders of the Champion (10113, suffix 990439) | 76.6 |  |  |  | 76.6 | 72.1 | 79.5 | 51.9 | 47.9 | top |  |
| 26 | Feralheart Mantle (226785) | 70.6 |  |  | 1.3 | 72.0 | 69.1 | 76.1 | 49.7 | 45.5 | set partner |  |
| 27 | Dark Warder's Pauldrons (22241) | 72.8 |  |  |  | 72.8 | 70.4 | 75.8 | 51.9 | 50.1 | top |  |
| 28 | Feralheart Spaulders (226778) | 73.2 |  |  | 1.3 | 74.6 | 72.3 | 75.7 | 51.4 | 47.5 | set partner |  |
| 31 | Truestrike Shoulders (12927) | 73.7 |  |  |  | 73.7 | 72.5 | 73.0 | 51.4 | 48.1 | guide |  |
| 34 | Defias Enforcer's Shoulderpads (276741) | 68.5 |  |  |  | 68.5 | 68.2 | 72.5 | 48.4 | 44.4 | unvalued: set not in the sim |  |
| 41 | Wildheart Spaulders (16718) | 62.5 |  |  | 2.0 | 64.6 | 62.0 | 67.8 | 44.7 | 41.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Dreadmist Mantle (16701) | 46.1 |  |  | 1.3 | 47.4 | 45.9 | 51.8 | 33.8 | 30.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Magister's Mantle (16689) | 33.8 |  |  | 1.3 | 35.1 | 33.8 | 37.2 | 24.7 | 22.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Devout Mantle (16695) | 30.7 |  |  | 1.3 | 32.0 | 30.8 | 33.5 | 22.4 | 20.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Twilight Cultist Mantle (20406) | 22.2 |  |  |  | 22.2 | 21.1 | 22.5 | 14.7 | 13.5 | unvalued: set not in the sim |  |

## back (29 of 1458 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Redoubt Cloak (18495) | 62.0 |  |  |  | 62.0 | 56.4 | 64.2 | 41.0 | 37.6 | top, guide |  |
| 2 | Bloodmoon Cloak (12967) | 53.3 |  |  |  | 53.3 | 49.6 | 57.0 | 36.3 | 33.5 | top |  |
| 3 | Stoneskin Gargoyle Cape (13397) | 51.0 |  |  |  | 51.0 | 49.4 | 55.3 | 37.1 | 34.7 | top, guide |  |
| 4 | Shifting Cloak (18511) | 49.5 |  |  |  | 49.5 | 44.0 | 53.4 | 36.8 | 40.6 | top |  |
| 5 | Stalwart Cloak (272415) | 51.4 |  |  |  | 51.4 | 49.7 | 52.6 | 36.0 | 32.6 | top, guide |  |
| 6 | The Emperor's New Cape (11930) | 47.0 |  |  |  | 47.0 | 45.6 | 52.1 | 34.0 | 32.0 | top |  |
| 7 | Predator's Shroud (287044) | 45.9 |  |  |  | 45.9 | 44.8 | 50.4 | 33.6 | 32.0 | top |  |
| 8 | Cloak of Warding (18413) | 49.4 |  |  |  | 49.4 | 43.4 | 47.4 | 31.5 | 27.7 | top, guide |  |
| 9 | Chromatic Cloak (18509) | 45.6 |  |  |  | 45.6 | 46.5 | 48.3 | 31.3 | 27.8 | top |  |
| 10 | Pale Moon Cloak (18734) | 46.5 |  |  |  | 46.5 | 44.1 | 48.3 | 32.3 | 30.5 | top |  |
| 11 | Deathguard's Cloak (20068) | 43.6 |  |  |  | 43.6 | 43.1 | 46.9 | 32.3 | 30.8 | top |  |
| 12 | Phantasmal Cloak (18689) | 43.7 |  |  |  | 43.7 | 42.4 | 46.7 | 31.6 | 28.7 | top |  |
| 13 | Graverot Cape (11677) | 42.1 |  |  |  | 42.1 | 40.5 | 46.4 | 29.7 | 26.8 | top |  |
| 14 | Shadow Prowler's Cloak (22269) | 42.9 |  |  |  | 42.9 | 41.4 | 46.3 | 31.2 | 30.5 | top |  |
| 15 | Master's Cloak of the Champion (10249, suffix 990421) | 42.6 |  |  |  | 42.6 | 40.1 | 44.9 | 29.3 | 27.1 | top |  |
| 15 | Master's Cloak of the Defender (10249, suffix 990424) | 44.3 |  |  |  | 44.3 | 40.8 | 46.3 | 29.6 | 27.1 | top |  |
| 16 | Adventurer's Cape of the Champion (10258, suffix 990421) | 42.6 |  |  |  | 42.6 | 40.1 | 44.9 | 29.3 | 27.1 | top |  |
| 16 | Adventurer's Cape of the Defender (10258, suffix 990424) | 44.3 |  |  |  | 44.3 | 40.8 | 46.3 | 29.6 | 27.1 | top |  |
| 17 | Masterwork Cape of the Champion (10267, suffix 990421) | 42.6 |  |  |  | 42.6 | 40.1 | 44.9 | 29.3 | 27.1 | top |  |
| 17 | Masterwork Cape of the Defender (10267, suffix 990424) | 44.3 |  |  |  | 44.3 | 40.8 | 46.3 | 29.6 | 27.1 | top |  |
| 18 | Supreme Cape of the Champion (15437, suffix 990421) | 42.6 |  |  |  | 42.6 | 40.1 | 44.9 | 29.3 | 27.1 | top |  |
| 18 | Supreme Cape of the Defender (15437, suffix 990424) | 44.3 |  |  |  | 44.3 | 40.8 | 46.3 | 29.6 | 27.1 | top |  |
| 19 | Armswake Cloak (13203) | 41.4 |  |  |  | 41.4 | 40.6 | 45.8 | 30.0 | 27.6 | top |  |
| 20 | Cloak of the Tidemistress (276737) | 42.3 |  |  |  | 42.3 | 40.8 | 44.6 | 29.8 | 26.9 | top |  |
| 22 | High Councillor's Cloak of the Defender (10138, suffix 990244) | 42.3 |  |  |  | 42.3 | 38.9 | 44.1 | 28.2 | 25.8 | top |  |
| 24 | Mercurial Cloak of the Defender (10159, suffix 990244) | 42.3 |  |  |  | 42.3 | 38.9 | 44.1 | 28.2 | 25.8 | top |  |
| 25 | Eternal Cloak of the Defender (14331, suffix 990244) | 42.3 |  |  |  | 42.3 | 38.9 | 44.1 | 28.2 | 25.8 | top |  |
| 29 | Horseman's Unyielding Shroud (284100) | 39.9 |  |  |  | 39.9 | 39.4 | 43.6 | 29.3 | 27.2 | top |  |
| 57 | Howler's Furs (272414) | 37.2 |  |  |  | 37.2 | 37.4 | 36.8 | 27.1 | 25.7 | current |  |

## chest (32 of 1819 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Armor (226804) | 156.3 |  |  | 1.3 | 157.6 | 149.5 | 164.9 | 110.2 | 102.2 | top, guide |  |
| 2 | Breastplate of Bloodthirst (12757) | 133.3 |  |  |  | 133.3 | 129.8 | 138.0 | 95.6 | 92.1 | top |  |
| 3 | Songbird Blouse (13378) | 129.5 |  |  |  | 129.5 | 122.0 | 134.5 | 89.0 | 83.3 | top, guide |  |
| 4 | Feralheart Tunic (226795) | 114.5 |  |  | 1.3 | 115.9 | 115.4 | 121.9 | 83.0 | 77.5 | top |  |
| 5 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 117.0 |  |  |  | 117.0 | 110.3 | 121.7 | 79.6 | 73.4 | top |  |
| 6 | Supreme Breastplate of the Champion (15442, suffix 990595) | 117.0 |  |  |  | 117.0 | 110.3 | 121.7 | 79.6 | 73.4 | top |  |
| 7 | Mighty Tunic of the Champion (10151, suffix 990575) | 114.5 |  |  |  | 114.5 | 107.8 | 118.9 | 77.6 | 71.7 | top |  |
| 8 | Nightshade Tunic of the Champion (10220, suffix 990575) | 113.3 |  |  |  | 113.3 | 106.7 | 117.7 | 76.9 | 71.0 | top |  |
| 9 | Grand Breastplate of the Champion (15195, suffix 990575) | 112.6 |  |  |  | 112.6 | 105.9 | 116.9 | 76.4 | 70.5 | top |  |
| 10 | Peerless Armor of the Champion (15433, suffix 990575) | 111.8 |  |  |  | 111.8 | 105.2 | 116.1 | 75.9 | 70.0 | top |  |
| 11 | Feralheart Embrace (226783) | 109.6 |  |  | 1.3 | 111.0 | 105.4 | 116.0 | 76.1 | 68.6 | top |  |
| 12 | Shadowcraft Tunic (16721) | 110.0 |  |  | 2.0 | 112.1 | 108.0 | 115.4 | 79.3 | 76.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Hyena Hide Jerkin (18478) | 111.8 |  |  |  | 111.8 | 103.7 | 114.5 | 75.2 | 70.9 | top |  |
| 14 | Wanderer's Armor of the Champion (10105, suffix 990543) | 109.5 |  |  |  | 109.5 | 103.0 | 113.5 | 74.2 | 68.5 | top |  |
| 15 | Ghansurok Hide Tunic (275708) | 104.3 |  |  |  | 104.3 | 100.5 | 109.5 | 72.9 | 70.4 | top |  |
| 16 | Swashbuckler's Breastplate of the Champion (10182, suffix 990546) | 103.1 |  |  |  | 103.1 | 97.2 | 107.2 | 70.0 | 64.6 | top |  |
| 17 | Feralheart Vest (226776) | 100.9 |  |  | 1.3 | 102.3 | 96.7 | 106.9 | 68.3 | 62.6 | top |  |
| 18 | Praetorian Padded Armor of the Champion (15179, suffix 990546) | 102.3 |  |  |  | 102.3 | 96.5 | 106.4 | 69.5 | 64.2 | top |  |
| 19 | Mixologist's Tunic (12793) | 100.0 |  |  |  | 100.0 | 97.3 | 106.0 | 71.2 | 67.1 | top |  |
| 20 | Hakkari Breastplate (10781) | 102.6 |  |  |  | 102.6 | 95.1 | 105.9 | 68.4 | 63.3 | top |  |
| 21 | Dawn Armor (252483) | 105.7 |  |  |  | 105.7 | 104.6 | 105.1 | 74.4 | 72.3 | top, current |  |
| 25 | Nightbrace Tunic (12603) | 99.0 |  |  |  | 99.0 | 95.9 | 102.4 | 69.3 | 65.2 | top |  |
| 27 | Defias Enforcer's Chest (287020) | 96.4 |  |  |  | 96.4 | 93.3 | 100.9 | 68.8 | 66.3 | top, unvalued: set not in the sim |  |
| 31 | Cadaverous Armor (14637) | 91.1 |  |  | 2.4 | 93.5 | 89.6 | 97.1 | 67.3 | 65.4 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 34 | Timbermaw Tunic (252484) | 95.4 |  |  |  | 95.4 | 96.2 | 96.4 | 68.7 | 65.7 | top, guide |  |
| 38 | Wildheart Vest (16706) | 87.5 |  |  | 2.0 | 89.5 | 85.9 | 94.1 | 61.7 | 56.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Stormshroud Armor (15056) | 73.8 |  |  | 0.6 | 74.3 | 73.3 | 75.6 | 51.4 | 50.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 81 | Dreadmist Robe (16700) | 66.8 |  |  | 1.3 | 68.1 | 65.2 | 73.8 | 47.2 | 43.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Devout Robe (16690) | 54.1 |  |  | 1.3 | 55.4 | 53.5 | 59.7 | 39.0 | 35.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | The Postmaster's Tunic (13388) | 53.4 |  |  | 1.6 | 55.0 | 53.1 | 59.2 | 38.8 | 35.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 119 | Magister's Robes (16688) | 48.0 |  |  | 1.3 | 49.3 | 47.5 | 52.4 | 34.5 | 31.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Twilight Cultist Robe (20407) | 29.5 |  |  |  | 29.5 | 28.1 | 29.9 | 19.5 | 18.0 | unvalued: set not in the sim |  |

## wrist (30 of 943 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Wristguards (226796) | 69.8 |  |  | 1.3 | 71.2 | 67.7 | 75.2 | 50.0 | 46.8 | top, guide |  |
| 2 | Magistrate's Cuffs (18726) | 72.8 |  |  |  | 72.8 | 66.6 | 75.1 | 48.1 | 44.1 | top |  |
| 3 | Malefic Bracers (18700) | 62.9 |  |  |  | 62.9 | 59.7 | 67.4 | 43.7 | 40.7 | top, guide |  |
| 4 | Forest Stalker's Bracers (19587) | 62.0 |  |  |  | 62.0 | 60.2 | 65.2 | 45.1 | 44.0 | top |  |
| 5 | Yeti Hide Bracers (19113) | 58.7 |  |  |  | 58.7 | 57.0 | 63.2 | 42.1 | 39.7 | top |  |
| 6 | Blackmist Armguards (12966) | 60.3 |  |  |  | 60.3 | 58.0 | 61.0 | 41.6 | 38.9 | top, current |  |
| 7 | War Painted Cuffs (277222) | 57.7 |  |  |  | 57.7 | 52.5 | 58.6 | 37.7 | 34.6 | top |  |
| 8 | Darkwater Bracers of Stamina (10800, suffix 287) | 53.8 |  |  |  | 53.8 | 50.9 | 57.8 | 36.9 | 34.0 | top |  |
| 8 | Darkwater Bracers of the Monkey (10800, suffix 610) | 52.8 |  |  |  | 52.8 | 49.7 | 55.7 | 36.5 | 34.8 | top |  |
| 9 | Forest Stalker's Bracers (19589) | 54.3 |  |  |  | 54.3 | 52.7 | 57.1 | 39.5 | 38.6 | top |  |
| 10 | Feralheart Bands (226788) | 52.5 |  |  | 1.3 | 53.8 | 52.4 | 56.9 | 39.1 | 37.2 | top |  |
| 11 | Wristguards of Renown (22204) | 53.3 |  |  |  | 53.3 | 51.9 | 56.8 | 38.5 | 36.8 | top |  |
| 12 | Bracers of the Eclipse (18375) | 53.1 |  |  |  | 53.1 | 51.7 | 56.2 | 38.4 | 36.8 | top |  |
| 13 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 53.7 |  |  |  | 53.7 | 50.6 | 56.1 | 36.7 | 33.9 | top |  |
| 14 | Mighty Armsplints of the Champion (10147, suffix 990421) | 53.3 |  |  |  | 53.3 | 50.3 | 55.7 | 36.4 | 33.6 | top |  |
| 15 | Supreme Bracers of the Champion (15436, suffix 990421) | 53.3 |  |  |  | 53.3 | 50.3 | 55.7 | 36.4 | 33.6 | top |  |
| 16 | Cinderhide Armsplints of Stamina (11764, suffix 287) | 50.2 |  |  |  | 50.2 | 49.7 | 55.7 | 35.6 | 32.1 | top |  |
| 16 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 49.9 |  |  |  | 49.9 | 49.2 | 54.3 | 35.8 | 33.6 | top |  |
| 17 | Arena Bracers (18710) | 50.5 |  |  |  | 50.5 | 48.8 | 55.1 | 35.8 | 33.4 | top |  |
| 18 | Tattered Explorer's Cuffs (287039) | 50.3 |  |  |  | 50.3 | 49.0 | 54.3 | 35.7 | 32.9 | top |  |
| 19 | Shadowcraft Bracers (16710) | 49.1 |  |  | 2.0 | 51.1 | 49.2 | 54.0 | 37.0 | 35.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Nightshade Armguards of the Champion (10223, suffix 990240) | 51.4 |  |  |  | 51.4 | 48.4 | 53.5 | 35.0 | 32.4 | top |  |
| 21 | Grand Armguards of the Champion (15188, suffix 990240) | 51.0 |  |  |  | 51.0 | 48.0 | 53.1 | 34.8 | 32.1 | top |  |
| 22 | Chillhide Bracers (13537) | 51.5 |  |  |  | 51.5 | 47.4 | 52.6 | 33.8 | 31.1 | top |  |
| 30 | Feralheart Wraps (226775) | 42.6 |  |  | 1.3 | 43.9 | 42.3 | 46.7 | 30.6 | 28.0 | set partner |  |
| 31 | Feralheart Bindings (226782) | 42.6 |  |  | 1.3 | 43.9 | 42.3 | 46.6 | 30.6 | 28.0 | set partner |  |
| 57 | Dreadmist Bracers (16703) | 28.8 |  |  | 1.3 | 30.1 | 29.3 | 33.2 | 21.8 | 19.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Wildheart Bracers (16714) | 28.4 |  |  | 2.0 | 30.5 | 29.4 | 30.8 | 21.5 | 20.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Devout Bracers (16697) | 24.2 |  |  | 1.3 | 25.5 | 24.7 | 27.7 | 18.3 | 16.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Magister's Bindings (16683) | 23.9 |  |  | 1.3 | 25.2 | 23.9 | 26.8 | 17.3 | 15.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (29 of 1151 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Grips (226802) | 100.2 |  |  | 1.3 | 101.6 | 91.2 | 104.9 | 70.7 | 71.1 | top, guide |  |
| 2 | Raider Gloves (272099) | 92.9 |  |  |  | 92.9 | 90.0 | 98.6 | 67.3 | 65.3 | top, current |  |
| 3 | Plaguebat Fur Gloves (18744) | 90.8 |  |  |  | 90.8 | 83.7 | 93.5 | 61.2 | 58.2 | top |  |
| 4 | Quickdraw Gloves (18377) | 89.6 |  |  |  | 89.6 | 81.1 | 91.2 | 60.8 | 59.5 | top |  |
| 5 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 84.5 |  |  |  | 84.5 | 80.5 | 89.5 | 59.4 | 55.2 | top, guide |  |
| 6 | Raider Gloves (272100) | 79.3 |  |  |  | 79.3 | 76.8 | 83.9 | 57.4 | 55.7 | top, guide |  |
| 7 | Hivethrasher's Claws (275613) | 76.5 |  |  |  | 76.5 | 74.1 | 83.1 | 53.7 | 50.2 | top |  |
| 8 | Adventurer's Gloves of the Champion (10260, suffix 990458) | 76.0 |  |  |  | 76.0 | 71.7 | 79.3 | 51.9 | 47.9 | top |  |
| 9 | Supreme Gloves of the Champion (15438, suffix 990458) | 76.0 |  |  |  | 76.0 | 71.7 | 79.3 | 51.9 | 47.9 | top |  |
| 10 | Mighty Gauntlets of the Champion (10149, suffix 990374) | 74.6 |  |  |  | 74.6 | 70.3 | 77.9 | 50.9 | 47.0 | top |  |
| 11 | Grand Gauntlets of the Champion (15192, suffix 990374) | 74.2 |  |  |  | 74.2 | 70.0 | 77.5 | 50.6 | 46.7 | top |  |
| 12 | Panic Hands (260211) | 71.1 |  |  |  | 71.1 | 69.2 | 75.6 | 51.3 | 49.0 | top |  |
| 13 | Bileblister Claws (275610) | 69.5 |  |  |  | 69.5 | 67.3 | 75.6 | 48.4 | 44.2 | top |  |
| 14 | Nightshade Gloves of the Champion (10225, suffix 990438) | 72.3 |  |  |  | 72.3 | 68.1 | 75.3 | 49.2 | 45.5 | top |  |
| 15 | Peerless Gloves of the Champion (15429, suffix 990438) | 71.9 |  |  |  | 71.9 | 67.7 | 74.9 | 49.0 | 45.2 | top |  |
| 16 | Shadowcraft Gloves (16712) | 68.1 |  |  | 2.0 | 70.2 | 68.0 | 73.9 | 50.7 | 48.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Feralheart Fists (226793) | 68.5 |  |  | 1.3 | 69.9 | 67.9 | 73.6 | 50.5 | 48.2 | top |  |
| 18 | Timbermaw Brawlers (19049) | 70.3 |  |  |  | 70.3 | 68.8 | 73.6 | 51.2 | 49.4 | top |  |
| 19 | Stonebark Gauntlets (18344) | 68.2 |  |  |  | 68.2 | 66.0 | 72.4 | 47.6 | 45.8 | top |  |
| 20 | Wanderer's Gloves of the Champion (10110, suffix 990439) | 68.6 |  |  |  | 68.6 | 64.4 | 71.3 | 46.6 | 43.0 | top |  |
| 21 | Gordok's Gloves (18368) | 65.2 |  |  |  | 65.2 | 65.7 | 68.8 | 45.9 | 42.1 | top |  |
| 26 | Cadaverous Gloves (14640) | 62.8 |  |  | 2.4 | 65.2 | 63.7 | 67.8 | 47.1 | 43.9 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 33 | Feralheart Hands (226777) | 58.3 |  |  | 1.3 | 59.7 | 57.4 | 63.4 | 41.4 | 37.9 | set partner |  |
| 38 | Feralheart Gauntlets (226784) | 56.8 |  |  | 1.3 | 58.1 | 55.9 | 61.5 | 40.2 | 36.9 | set partner |  |
| 56 | Stormshroud Gloves (21278) | 48.4 |  |  | 0.6 | 49.0 | 50.5 | 46.7 | 33.2 | 30.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 66 | Dreadmist Wraps (16705) | 44.1 |  |  | 1.3 | 45.4 | 44.6 | 46.7 | 32.4 | 29.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Wildheart Gloves (16717) | 40.2 |  |  | 2.0 | 42.3 | 40.3 | 42.8 | 28.7 | 26.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Magister's Gloves (16684) | 32.2 |  |  | 1.3 | 33.6 | 32.4 | 36.1 | 23.8 | 21.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Devout Gloves (16692) | 32.2 |  |  | 1.3 | 33.6 | 32.4 | 36.1 | 23.7 | 21.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (33 of 954 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Waistguard (226797) | 97.8 |  |  | 1.3 | 99.1 | 92.7 | 102.6 | 68.4 | 64.4 | top, guide |  |
| 2 | Veilpiercer Girdle (280070) | 91.0 |  |  |  | 91.0 | 82.9 | 92.5 | 60.2 | 56.3 | top |  |
| 3 | Dinosaur Hide Belt (287040) | 83.8 |  |  |  | 83.8 | 80.0 | 89.5 | 59.1 | 54.7 | top, guide |  |
| 4 | Nagmara's Whipping Belt (11866) | 85.5 |  |  |  | 85.5 | 78.2 | 86.8 | 56.6 | 52.3 | top |  |
| 5 | Shifter's Belt (272396) | 77.9 |  |  |  | 77.9 | 75.7 | 82.2 | 56.9 | 55.5 | top, current |  |
| 6 | Hivethrasher's Girdle (275614) | 73.7 |  |  |  | 73.7 | 71.4 | 80.6 | 52.1 | 48.5 | top, guide |  |
| 7 | Frostbite Girdle (14502) | 72.5 |  |  |  | 72.5 | 70.0 | 77.8 | 51.7 | 49.2 | top |  |
| 8 | Flamescarred Girdle (13526) | 71.4 |  |  |  | 71.4 | 68.5 | 75.2 | 48.3 | 43.5 | top |  |
| 9 | Adventurer's Belt of the Champion (10259, suffix 990374) | 71.5 |  |  |  | 71.5 | 67.4 | 74.8 | 48.9 | 45.1 | top |  |
| 10 | Frostwolf Leather Belt (19089) | 69.5 |  |  |  | 69.5 | 67.7 | 74.5 | 50.0 | 47.4 | top |  |
| 11 | Supreme Sash of the Champion (15434, suffix 990374) | 71.1 |  |  |  | 71.1 | 67.0 | 74.4 | 48.6 | 44.9 | top |  |
| 12 | Girdle of Beastial Fury (11686) | 73.3 |  |  |  | 73.3 | 68.9 | 74.3 | 50.3 | 47.1 | top |  |
| 13 | Serpentine Sash (13118) | 69.3 |  |  |  | 69.3 | 67.3 | 74.2 | 50.0 | 47.8 | top |  |
| 14 | Vosh'gajin's Strand (13962) | 73.0 |  |  |  | 73.0 | 66.3 | 73.8 | 49.1 | 49.0 | top |  |
| 15 | Feralheart Girdle (226789) | 68.7 |  |  | 1.3 | 70.1 | 68.5 | 72.1 | 50.5 | 48.1 | top, guide |  |
| 16 | Mighty Girdle of the Champion (10145, suffix 990438) | 68.8 |  |  |  | 68.8 | 64.8 | 71.8 | 47.0 | 43.4 | top |  |
| 17 | Belt of the Trickster (22325) | 67.3 |  |  |  | 67.3 | 64.6 | 71.2 | 48.0 | 46.6 | top |  |
| 18 | Nightshade Girdle of the Champion (10221, suffix 990438) | 68.1 |  |  |  | 68.1 | 64.1 | 71.0 | 46.5 | 42.9 | top |  |
| 19 | Bramblewood Belt (22761) | 65.1 |  |  |  | 65.1 | 63.3 | 70.0 | 44.6 | 41.3 | top |  |
| 20 | Mugger's Belt (18505) | 63.2 |  | 2.1 |  | 65.3 | 66.1 | 69.9 | 46.2 | 41.5 | top |  |
| 21 | Cadaverous Belt (14636) | 63.2 |  |  | 2.4 | 65.6 | 62.5 | 69.6 | 48.2 | 47.4 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 22 | Shadowcraft Belt (16713) | 63.5 |  |  | 2.0 | 65.6 | 63.7 | 69.3 | 47.7 | 45.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Grand Belt of the Champion (15191, suffix 990439) | 65.9 |  |  |  | 65.9 | 61.9 | 68.6 | 44.8 | 41.4 | top |  |
| 27 | Might of the Timbermaw (19044) | 64.9 |  |  |  | 64.9 | 63.7 | 68.1 | 47.6 | 46.1 | top |  |
| 28 | Defiler's Leather Girdle (20190) | 61.1 |  |  | 4.9 | 66.0 | 67.1 | 67.9 | 48.3 | 43.9 | top |  |
| 36 | Defiler's Lizardhide Girdle (20171) | 57.3 |  |  | 4.9 | 62.2 | 62.5 | 64.4 | 44.4 | 39.5 | set partner |  |
| 38 | Feralheart Cord (226780) | 57.6 |  |  | 1.3 | 58.9 | 56.7 | 62.9 | 41.1 | 37.5 | set partner |  |
| 39 | Cloudrunner Girdle (13252) | 61.9 |  |  |  | 61.9 | 59.0 | 62.3 | 43.8 | 41.5 | guide |  |
| 40 | Feralheart Sash (226772) | 57.0 |  |  | 1.3 | 58.4 | 59.3 | 61.6 | 40.9 | 36.5 | set partner |  |
| 44 | Wildheart Belt (16716) | 49.5 |  |  | 2.0 | 51.5 | 49.6 | 54.6 | 36.1 | 33.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Dreadmist Belt (16702) | 33.7 |  |  | 1.3 | 35.0 | 33.6 | 37.9 | 24.6 | 22.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Magister's Belt (16685) | 27.5 |  |  | 1.3 | 28.8 | 27.6 | 30.7 | 20.2 | 18.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Devout Belt (16696) | 23.8 |  |  | 1.3 | 25.1 | 24.2 | 26.5 | 17.8 | 16.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (30 of 1291 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Legguards (226799) | 147.4 |  |  | 1.3 | 148.8 | 140.0 | 155.5 | 102.8 | 96.0 | top, guide |  |
| 2 | Outrider's Leather Pants (22740) | 137.2 |  |  |  | 137.2 | 134.7 | 146.4 | 97.6 | 91.3 | top, current |  |
| 3 | Warstrife Leggings (11821) | 124.1 |  |  |  | 124.1 | 112.7 | 129.7 | 85.7 | 84.6 | top, guide |  |
| 4 | Outrider's Lizardhide Pants (22741) | 121.9 |  |  |  | 121.9 | 118.0 | 128.8 | 87.0 | 80.7 | top, guide |  |
| 5 | Leggings of Freedom and Sorrow (270115) | 117.2 |  |  |  | 117.2 | 108.7 | 121.0 | 79.3 | 74.7 | top |  |
| 6 | Crypt Stalker Leggings (13531) | 114.2 |  |  |  | 114.2 | 104.5 | 115.7 | 73.8 | 69.1 | top |  |
| 7 | Unbridled Leggings (18298) | 111.9 |  |  |  | 111.9 | 103.8 | 114.6 | 74.9 | 69.2 | top |  |
| 8 | Adventurer's Legguards of the Champion (10262, suffix 990575) | 106.4 |  |  |  | 106.4 | 100.1 | 110.7 | 72.3 | 66.8 | top |  |
| 9 | Mighty Leggings of the Champion (10152, suffix 990575) | 105.7 |  |  |  | 105.7 | 99.4 | 109.9 | 71.8 | 66.3 | top |  |
| 10 | Supreme Leggings of the Champion (15440, suffix 990575) | 105.7 |  |  |  | 105.7 | 99.4 | 109.9 | 71.8 | 66.3 | top |  |
| 11 | Cured Staghide Leggings (276339) | 107.7 |  |  |  | 107.7 | 98.9 | 109.5 | 71.9 | 67.7 | top |  |
| 12 | Nightshade Leggings of the Champion (10227, suffix 990575) | 104.9 |  |  |  | 104.9 | 98.7 | 109.2 | 71.3 | 65.8 | top |  |
| 13 | Grand Legguards of the Champion (15194, suffix 990575) | 104.1 |  |  |  | 104.1 | 97.9 | 108.4 | 70.8 | 65.4 | top |  |
| 14 | Feralheart Trousers (226791) | 98.7 |  |  | 1.3 | 100.1 | 97.3 | 105.9 | 71.6 | 67.3 | top |  |
| 15 | Peerless Leggings of the Champion (15431, suffix 990543) | 101.4 |  |  |  | 101.4 | 95.3 | 105.4 | 68.9 | 63.6 | top |  |
| 16 | Shadowcraft Pants (16709) | 97.5 |  |  | 2.0 | 99.6 | 95.6 | 105.2 | 70.9 | 68.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Cadaverous Leggings (14638) | 94.1 |  |  | 2.4 | 96.5 | 92.6 | 102.4 | 69.9 | 67.5 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 18 | Plaguehound Leggings (18736) | 98.5 |  |  |  | 98.5 | 95.0 | 100.1 | 69.6 | 67.8 | top |  |
| 19 | Wanderer's Leggings of the Champion (10112, suffix 990546) | 95.8 |  |  |  | 95.8 | 90.3 | 99.8 | 65.2 | 60.2 | top |  |
| 20 | Warbear Woolies (15065) | 92.9 |  |  |  | 92.9 | 91.0 | 97.3 | 67.7 | 65.3 | top, guide |  |
| 26 | Feralheart Pants (226787) | 84.4 |  |  | 1.3 | 85.8 | 82.4 | 90.9 | 59.2 | 54.2 | set partner |  |
| 30 | Wildheart Kilt (16719) | 81.9 |  |  | 2.0 | 84.0 | 81.5 | 88.6 | 59.3 | 54.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Feralheart Kilt (226779) | 81.3 |  |  | 1.3 | 82.7 | 79.4 | 87.2 | 56.9 | 52.1 | set partner |  |
| 45 | Blademaster Leggings (12963) | 80.9 |  |  |  | 80.9 | 74.2 | 80.1 | 57.6 | 62.6 | top |  |
| 64 | Defias Enforcer's Legguards (276746) | 71.7 |  |  |  | 71.7 | 70.9 | 71.6 | 50.4 | 48.5 | unvalued: set not in the sim |  |
| 76 | Stormshroud Pants (15057) | 64.2 |  |  | 0.6 | 64.7 | 64.2 | 65.9 | 45.1 | 44.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 87 | Dreadmist Leggings (16699) | 52.2 |  |  | 1.3 | 53.5 | 51.8 | 58.2 | 37.9 | 34.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Magister's Leggings (16687) | 51.3 |  |  | 1.3 | 52.6 | 51.4 | 54.0 | 37.1 | 34.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | The Postmaster's Trousers (13389) | 47.6 |  |  | 1.6 | 49.2 | 47.6 | 53.1 | 34.8 | 31.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 97 | Devout Skirt (16694) | 47.6 |  |  | 1.3 | 48.9 | 47.2 | 52.8 | 34.5 | 31.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (33 of 1089 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drudge Boots (21532) | 109.1 |  |  |  | 109.1 | 106.6 | 116.6 | 77.6 | 74.1 | top, current |  |
| 2 | Feralheart Treads (226803) | 106.1 |  |  | 1.3 | 107.4 | 103.0 | 114.6 | 75.9 | 70.8 | top, guide |  |
| 3 | Defiler's Leather Boots (20186) | 87.7 |  |  | 4.9 | 92.6 | 89.3 | 97.9 | 67.0 | 63.0 | top |  |
| 4 | Boots of Ferocity (22472) | 93.4 |  |  |  | 93.4 | 87.4 | 95.8 | 63.9 | 60.2 | top, guide |  |
| 5 | Ash Covered Boots (18716) | 90.4 |  |  |  | 90.4 | 81.6 | 94.9 | 63.2 | 64.4 | top, guide |  |
| 6 | Defiler's Lizardhide Boots (20167) | 84.8 |  |  | 4.9 | 89.7 | 86.5 | 94.8 | 64.7 | 60.3 | top |  |
| 7 | Potent Treads (279906) | 91.4 |  |  |  | 91.4 | 84.9 | 93.6 | 61.3 | 56.5 | top |  |
| 8 | Cadaverous Walkers (14641) | 82.7 |  |  | 2.4 | 85.1 | 82.5 | 91.1 | 60.7 | 55.8 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 9 | Coal Miner Boots (18043) | 86.7 |  |  |  | 86.7 | 82.2 | 90.8 | 59.3 | 54.4 | top |  |
| 10 | Dawn Treaders (19052) | 83.9 |  |  |  | 83.9 | 81.4 | 90.0 | 60.2 | 57.1 | top |  |
| 11 | Feralheart Walkers (226794) | 79.7 |  |  | 1.3 | 81.0 | 78.7 | 85.7 | 58.2 | 55.1 | top |  |
| 12 | Sedge Boots (18424) | 78.7 |  |  |  | 78.7 | 75.2 | 84.1 | 53.9 | 49.6 | top |  |
| 13 | Supreme Shoes of the Champion (15435, suffix 990458) | 79.8 |  |  |  | 79.8 | 75.3 | 83.2 | 54.4 | 50.3 | top |  |
| 14 | Slitherscale Boots (10801) | 81.2 |  |  |  | 81.2 | 74.8 | 82.7 | 53.8 | 49.6 | top |  |
| 15 | Adventurer's Boots of the Champion (10257, suffix 990374) | 79.2 |  |  |  | 79.2 | 74.7 | 82.6 | 53.9 | 49.8 | top |  |
| 16 | Dunestalker's Boots (20715) | 78.0 |  |  |  | 78.0 | 75.4 | 82.0 | 55.7 | 53.7 | top |  |
| 17 | Mighty Boots of the Champion (10146, suffix 990374) | 78.4 |  |  |  | 78.4 | 74.0 | 81.8 | 53.4 | 49.3 | top |  |
| 18 | Shadefiend Boots (11675) | 77.8 |  |  |  | 77.8 | 74.3 | 81.6 | 54.6 | 52.0 | top |  |
| 19 | Grand Boots of the Champion (15189, suffix 990374) | 78.0 |  |  |  | 78.0 | 73.6 | 81.4 | 53.2 | 49.1 | top |  |
| 20 | Mud Stained Boots (18476) | 77.8 |  |  |  | 77.8 | 73.3 | 81.2 | 52.9 | 48.8 | top |  |
| 21 | Mongoose Boots (18506) | 76.9 |  |  |  | 76.9 | 73.7 | 80.9 | 54.4 | 52.7 | top |  |
| 22 | Shadowcraft Boots (16711) | 74.7 |  |  | 2.0 | 76.8 | 73.9 | 79.8 | 54.9 | 53.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Hivethrasher's Boots (275615) | 73.7 |  |  |  | 73.7 | 70.9 | 77.9 | 52.0 | 50.0 | top |  |
| 28 | Swiftwalker Boots (12553) | 73.1 |  |  |  | 73.1 | 70.4 | 76.7 | 52.1 | 50.5 | top |  |
| 35 | Defias Enforcer's Prowlers (287021) | 68.0 |  |  |  | 68.0 | 66.4 | 72.9 | 48.3 | 44.7 | unvalued: set not in the sim |  |
| 40 | Feralheart Galoshes (226774) | 65.6 |  |  | 1.3 | 67.0 | 64.3 | 70.8 | 46.3 | 42.3 | set partner |  |
| 41 | Feralheart Sandals (226781) | 65.6 |  |  | 1.3 | 67.0 | 64.3 | 70.7 | 46.2 | 42.3 | set partner |  |
| 51 | Wildheart Boots (16715) | 59.5 |  |  | 2.0 | 61.5 | 59.1 | 64.9 | 42.7 | 39.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Dreadmist Sandals (16704) | 48.4 |  |  | 1.3 | 49.7 | 48.2 | 54.9 | 35.5 | 32.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | The Postmaster's Treads (13391) | 44.6 |  |  | 1.6 | 46.2 | 44.8 | 50.5 | 33.0 | 30.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 94 | Devout Sandals (16691) | 36.1 |  |  | 1.3 | 37.4 | 36.1 | 40.3 | 26.4 | 24.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Magister's Boots (16682) | 33.0 |  |  | 1.3 | 34.3 | 33.1 | 36.6 | 24.2 | 22.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Stormcloth Boots (10039) | 32.6 |  |  |  | 32.6 | 31.6 | 35.7 | 22.8 | 20.9 | unvalued: set not in the sim |  |

## finger (35 of 963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ring of Awareness (272409) | 45.2 |  |  |  | 45.2 | 39.7 | 44.9 | 29.5 | 27.4 | top, guide |  |
| 2 | Band of the Steadfast Hero (22331) | 41.8 |  |  |  | 41.8 | 37.5 | 42.8 | 28.0 | 25.9 | top, guide |  |
| 3 | Myrmidon's Signet (2246) | 34.0 |  |  |  | 34.0 | 34.0 | 39.0 | 26.5 | 25.3 | top |  |
| 4 | Drakeclaw Band of Stamina (10795, suffix 287) | 35.5 |  |  |  | 35.5 | 32.6 | 38.5 | 24.3 | 22.1 | top |  |
| 4 | Drakeclaw Band of the Monkey (10795, suffix 610) | 34.4 |  |  |  | 34.4 | 31.4 | 36.3 | 23.9 | 23.0 | top |  |
| 5 | Ring of Demonic Potency (18315) | 37.1 |  |  |  | 37.1 | 32.4 | 37.6 | 23.9 | 21.9 | top, guide |  |
| 6 | Band of Flesh (13373) | 32.3 |  |  |  | 32.3 | 31.7 | 36.8 | 24.4 | 22.4 | top, guide |  |
| 7 | Naglering (11669) | 36.9 | -1.1 |  |  | 35.8 | 31.7 | 36.8 | 23.2 | 20.7 | top, guide |  |
| 8 | Ezra's Seal of Authenticity (276396) | 33.0 |  |  |  | 33.0 | 29.4 | 35.7 | 24.1 | 24.7 | top |  |
| 9 | Ouroboros Ring (260216) | 31.7 |  |  |  | 31.7 | 30.6 | 35.0 | 23.4 | 20.8 | top, guide |  |
| 10 | Opal Ring of the Champion (11980, suffix 990417) | 29.4 |  |  |  | 29.4 | 27.7 | 31.8 | 20.9 | 19.3 | top |  |
| 10 | Opal Ring of the Defender (11980, suffix 990423) | 30.9 |  |  |  | 30.9 | 28.1 | 33.0 | 20.8 | 19.0 | top |  |
| 11 | Prismatic Band of the Champion (12017, suffix 990417) | 29.4 |  |  |  | 29.4 | 27.7 | 31.8 | 20.9 | 19.3 | top |  |
| 11 | Prismatic Band of the Defender (12017, suffix 990423) | 30.9 |  |  |  | 30.9 | 28.1 | 33.0 | 20.8 | 19.0 | top |  |
| 12 | Peridot Circle of the Champion (11979, suffix 990421) | 27.7 |  |  |  | 27.7 | 25.8 | 29.7 | 19.5 | 18.0 | top |  |
| 12 | Peridot Circle of the Defender (11979, suffix 990424) | 29.3 |  |  |  | 29.3 | 26.5 | 31.1 | 19.7 | 18.0 | top |  |
| 13 | Vermilion Band of the Champion (11992, suffix 990421) | 27.7 |  |  |  | 27.7 | 25.8 | 29.7 | 19.5 | 18.0 | top |  |
| 13 | Vermilion Band of the Defender (11992, suffix 990424) | 29.3 |  |  |  | 29.3 | 26.5 | 31.1 | 19.7 | 18.0 | top |  |
| 14 | Granite Ring of the Champion (12005, suffix 990421) | 27.7 |  |  |  | 27.7 | 25.8 | 29.7 | 19.5 | 18.0 | top |  |
| 14 | Granite Ring of the Defender (12005, suffix 990424) | 29.3 |  |  |  | 29.3 | 26.5 | 31.1 | 19.7 | 18.0 | top |  |
| 15 | Jungle Ring of the Champion (12016, suffix 990421) | 27.7 |  |  |  | 27.7 | 25.8 | 29.7 | 19.5 | 18.0 | top |  |
| 15 | Jungle Ring of the Defender (12016, suffix 990424) | 29.3 |  |  |  | 29.3 | 26.5 | 31.1 | 19.7 | 18.0 | top |  |
| 16 | Insurgent's Band (272064) | 26.5 |  |  |  | 26.5 | 26.6 | 31.0 | 20.4 | 18.8 | top |  |
| 17 | Ring of Protection (15855) | 28.9 |  |  |  | 28.9 | 26.9 | 31.0 | 20.4 | 17.4 | top, guide |  |
| 18 | Jasper Link of the Defender (11978, suffix 990244) | 27.8 |  |  |  | 27.8 | 25.0 | 29.3 | 18.6 | 17.0 | top |  |
| 19 | Quicksilver Ring of the Defender (11991, suffix 990244) | 27.8 |  |  |  | 27.8 | 25.0 | 29.3 | 18.6 | 17.0 | top |  |
| 20 | Obsidian Band of the Defender (12004, suffix 990244) | 27.8 |  |  |  | 27.8 | 25.0 | 29.3 | 18.6 | 17.0 | top |  |
| 22 | Ironback Signet (284041) | 27.8 |  |  |  | 27.8 | 25.0 | 29.3 | 18.6 | 17.0 | top |  |
| 24 | Thrall's Resolve (12544) | 27.3 |  |  |  | 27.3 | 25.6 | 28.7 | 19.7 | 17.0 | top, guide |  |
| 25 | Innervating Band (18701) | 25.0 |  |  |  | 25.0 | 24.3 | 28.1 | 19.3 | 19.3 | top |  |
| 32 | Don Julio's Band (19325) | 23.6 |  |  |  | 23.6 | 27.3 | 23.5 | 18.2 | 16.2 | top, current |  |
| 35 | Cutthroat's Signet (272408) | 26.8 |  |  |  | 26.8 | 26.7 | 26.9 | 20.4 | 20.7 | top, current |  |
| 40 | Legionnaire's Band (19510) | 23.3 |  |  |  | 23.3 | 23.5 | 25.9 | 18.8 | 18.9 | top |  |
| 89 | The Postmaster's Seal (13392) | 9.2 |  |  | 1.6 | 10.9 | 10.7 | 12.6 | 8.5 | 7.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 126 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (63 of 109 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defender's Grip Stabilizer (272440) | 40.3 |  |  |  | 40.3 | 32.1 | 35.9 | 23.1 | 21.4 | top, guide |  |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 25.3 |  |  | 25.3 | 25.3 | 25.3 | 25.3 | 25.3 | top, current |  |
| 3 | The Lion Horn of Stormwind (14557) | 24.8 |  |  |  | 24.8 | 19.7 | 22.1 | 14.2 | 13.2 | top, guide |  |
| 4 | Demon's Blood (10779) | 24.1 |  |  |  | 24.1 | 18.7 | 21.3 | 13.5 | 13.1 | top |  |
| 5 | Shen'dralar Relic (277559) | 21.0 |  |  |  | 21.0 | 19.9 | 23.1 | 14.4 | 13.7 | top |  |
| 6 | Relentless Raider's Seal (272060) | 19.5 |  |  |  | 19.5 | 18.7 | 22.1 | 13.8 | 12.9 | top |  |
| 7 | Defiler's Talisman (20072) | 18.5 |  |  |  | 18.5 | 18.2 | 21.9 | 13.8 | 12.4 | top, guide: unmodelled use |  |
| 8 | Frostwolf Insignia Rank 6 (17909) | 12.5 |  |  |  | 12.5 | 4.6 | 14.0 | 10.8 | 19.5 | top, guide: unmodelled use |  |
| 9 | Cannonball Runner (13382) | 2.1 | 16.4 |  |  | 18.4 | 18.7 | 17.1 | 17.8 | 17.9 | top, guide |  |
| 10 | Fingerbreaker Stamp (276743) | 18.6 |  |  |  | 18.6 | 14.8 | 16.6 | 10.6 | 9.9 | top |  |
| 11 | Defiler's Talisman (21115) | 15.4 |  |  |  | 15.4 | 15.2 | 18.3 | 11.5 | 10.4 | top, unvalued: unmodelled use |  |
| 12 | Darkspear Voodoo Seal (272061) | 15.4 |  |  |  | 15.4 | 15.1 | 18.2 | 11.4 | 10.3 | top |  |
| 13 | Darkmoon Card: Heroism (19287) | 0.0 | 18.2 |  |  | 18.2 | 18.2 | 18.2 | 18.2 | 18.2 | top |  |
| 14 | Guardian Talisman (1490) | 13.9 |  |  |  | 13.9 | 13.6 | 16.4 | 10.3 | 9.3 | top |  |
| 15 | Ultra-Flash Shadow Reflector (18639) | 15.6 |  |  |  | 15.6 | 11.7 | 13.7 | 8.5 | 8.7 | top, unvalued: unmodelled use |  |
| 16 | Parachute-Priest Pager (274761) | 15.6 |  |  |  | 15.6 | 11.7 | 13.7 | 8.5 | 8.7 | top |  |
| 17 | Sayaad Charm (284231) | 15.6 |  |  |  | 15.6 | 11.7 | 13.7 | 8.5 | 8.7 | top |  |
| 18 | Force of Will (11810) | 12.4 | 1.2 |  |  | 13.6 | 11.0 | 12.2 | 8.3 | 7.8 | top, guide |  |
| 19 | Adaptive Combat Assistant (272437) | 9.9 | 3.0 |  |  | 12.8 | 7.3 | 13.1 | 10.0 | 9.1 | top, current |  |
| 20 | Mushgog's Crown of Thorns (277558) | 11.7 |  |  |  | 11.7 | 8.8 | 10.2 | 6.4 | 6.5 | top |  |
| 21 | Scalding Flamehoof (280074) | 10.1 |  |  |  | 10.1 | 10.1 | 11.3 | 8.0 | 7.9 | top |  |
| 22 | Everlook Pathcarver (274759) | 2.9 | 7.7 |  |  | 10.6 | 11.3 | 11.1 | 9.4 | 9.8 | top |  |
| 23 | Smotts' Compass (4130) | 6.2 |  |  |  | 6.2 | 2.3 | 7.0 | 5.4 | 9.8 | top |  |
| 24 | Mark of Tyranny (13966) | 6.2 |  |  |  | 6.2 | 2.3 | 7.0 | 5.4 | 9.8 | top, guide |  |
| 25 | Frostwolf Insignia Rank 3 (17906) | 6.2 |  |  |  | 6.2 | 2.3 | 7.0 | 5.4 | 9.8 | top, unvalued: unmodelled use |  |
| 26 | Frostwolf Insignia Rank 4 (17907) | 6.2 |  |  |  | 6.2 | 2.3 | 7.0 | 5.4 | 9.8 | top, unvalued: unmodelled use |  |
| 27 | Frostwolf Insignia Rank 5 (17908) | 6.2 |  |  |  | 6.2 | 2.3 | 7.0 | 5.4 | 9.8 | top, unvalued: unmodelled use |  |
| 28 | Arena Grand Master (19024) | 6.2 |  |  |  | 6.2 | 2.3 | 7.0 | 5.4 | 9.8 | top, unvalued: unmodelled use |  |
| 29 | Mark of the Chosen (17774) | 0.0 | 9.1 |  |  | 9.1 | 9.1 | 9.1 | 9.1 | 9.1 | top, guide |  |
| 30 | Infernal Lasso (219345) | 0.0 | 8.8 |  |  | 8.8 | 8.8 | 8.8 | 8.8 | 8.8 | top |  |
| 33 | Smoking Heart of the Mountain (11811) | 6.4 |  |  |  | 6.4 | 6.1 | 6.4 | 3.9 | 3.8 | guide |  |
| 34 | Hand of Justice (11815) | 1.3 | 4.4 |  |  | 5.8 | 6.1 | 5.7 | 5.9 | 6.0 | guide |  |
| 36 | Heart of Wyrmthalak (22321) | -0.1 | 3.9 |  |  | 3.8 | 5.4 | 4.8 | 4.5 | 3.9 | guide |  |
| 45 | Vigilance Charm (18370) | 2.4 |  |  |  | 2.4 | 2.9 | 2.2 | 2.6 | 2.7 | guide |  |
| 50 | Heart of Noxxion (17744) | 1.7 |  |  |  | 1.7 | 2.1 | 2.0 | 1.0 | 1.3 | unvalued: unmodelled use |  |
| 51 | Hyper-Radiant Flame Reflector (18638) | -0.1 |  |  |  | -0.1 | 2.0 | 1.3 | 0.8 | -0.1 | unvalued: unmodelled use |  |
| 56 | Darkmoon Card: Maelstrom (19289) | 0.0 | 1.3 |  |  | 1.3 | 1.3 | 1.3 | 1.3 | 1.3 | guide |  |
| 57 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 65 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 66 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 100 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 104 | Bolt's Charged Eyeball (280032) | 0.0 | -0.4 |  |  | -0.4 | -0.4 | -0.4 | -0.4 | -0.4 | guide |  |

## mainhand (59 of 895 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Unyielding Maul (18531) | 81.3 |  |  |  | 81.3 | 71.1 | 81.1 | 52.9 | 46.6 | top, top two-hand, guide | yes |
| 2 | Manual Crowd Pummeler (9449) | 7.5 | 66.6 |  |  | 74.2 | 74.9 | 74.1 | 73.8 | 74.4 | top, top two-hand, guide |  |
| 3 | Tuskblade Halberd (280059) | 56.0 |  |  |  | 56.0 | 45.2 | 62.2 | 41.7 | 39.2 | top, top two-hand, guide |  |
| 4 | Nature's Cull (281588) | 54.2 |  |  |  | 54.2 | 52.7 | 61.1 | 40.3 | 36.1 | top, top two-hand |  |
| 5 | Headmaster's Charge (13937) | 46.2 | 2.2 |  |  | 48.3 | 47.6 | 56.9 | 36.5 | 33.2 | top, top two-hand |  |
| 6 | Ice Barbed Spear (19106) | 49.4 |  |  |  | 49.4 | 49.0 | 55.8 | 38.8 | 38.3 | top, top two-hand |  |
| 7 | Headspike (10799) | 53.0 |  |  |  | 53.0 | 49.0 | 55.6 | 36.9 | 34.3 | top, top two-hand |  |
| 8 | Fierce Mauler of the Champion (15266, suffix 990575) | 52.0 |  |  |  | 52.0 | 48.4 | 55.6 | 36.4 | 33.7 | top, top two-hand |  |
| 9 | Brutehammer of the Champion (15267, suffix 990575) | 52.0 |  |  |  | 52.0 | 48.4 | 55.6 | 36.4 | 33.7 | top, top two-hand |  |
| 10 | Ironbark Staff (20220) | 44.8 |  |  |  | 44.8 | 49.0 | 49.3 | 33.1 | 27.1 | top, top two-hand |  |
| 11 | Painbringer of the Champion (15265, suffix 990546) | 45.6 |  |  |  | 45.6 | 42.6 | 49.0 | 32.1 | 29.7 | top, top two-hand |  |
| 12 | Magus Long Staff of Stamina (15276, suffix 343) | 40.0 |  |  |  | 40.0 | 39.4 | 47.5 | 29.8 | 27.0 | top |  |
| 12 | Magus Long Staff of the Monkey (15276, suffix 632) | 38.8 |  |  |  | 38.8 | 37.8 | 44.3 | 29.6 | 29.0 | top |  |
| 13 | Solstice Staff of Stamina (15278, suffix 343) | 40.0 |  |  |  | 40.0 | 39.4 | 47.5 | 29.8 | 27.0 | top |  |
| 13 | Solstice Staff of the Beast (15278, suffix 990542) | 39.3 |  |  |  | 39.3 | 39.0 | 45.1 | 30.4 | 29.2 | top |  |
| 14 | Backbreaker of the Champion (15264, suffix 990516) | 44.0 |  |  |  | 44.0 | 41.0 | 47.1 | 30.9 | 28.6 | top |  |
| 15 | Whiteout Staff (19101) | 38.5 |  |  |  | 38.5 | 38.0 | 45.8 | 29.0 | 25.9 | top |  |
| 16 | Monstrous Glaive (18502) | 38.1 |  |  |  | 38.1 | 38.1 | 44.5 | 29.2 | 26.9 | top |  |
| 17 | Scarlet Bonebreaker (276403) | 37.9 |  |  |  | 37.9 | 37.8 | 44.3 | 29.0 | 26.6 | top |  |
| 18 | Impervious Giant (11921) | 38.7 |  |  |  | 38.7 | 42.9 | 40.8 | 28.7 | 24.9 | top, guide |  |
| 19 | Hand of the Zealous (276397) | 36.4 |  |  |  | 36.4 | 38.9 | 42.6 | 27.5 | 23.8 | top |  |
| 20 | The Unstoppable Force (19323) | 35.5 |  |  |  | 35.5 | 42.1 | 39.9 | 28.4 | 24.6 | top, current: unmodelled chance on hit |  |
| 21 | Diviner Long Staff of Stamina (15274, suffix 340) | 35.4 |  |  |  | 35.4 | 34.9 | 42.0 | 26.4 | 23.8 | top |  |
| 22 | Thaumaturgist Staff of Stamina (15275, suffix 340) | 35.4 |  |  |  | 35.4 | 34.9 | 42.0 | 26.4 | 23.8 | top |  |
| 24 | Thorium Poleaxe (250615) | 37.0 |  |  |  | 37.0 | 36.7 | 40.6 | 29.7 | 30.6 | top, top two-hand |  |
| 25 | Royal Mallet of the Champion (15263, suffix 990458) | 37.6 |  |  |  | 37.6 | 35.3 | 40.5 | 26.6 | 24.6 | top |  |
| 26 | Stoneraven (13059) | 35.8 |  |  |  | 35.8 | 35.8 | 40.4 | 28.3 | 27.8 | top |  |
| 28 | Hammer of Thundering Hooves (280018) | 34.4 |  |  |  | 34.4 | 38.4 | 38.8 | 27.8 | 25.2 | top |  |
| 35 | Bear Poking Stick (274419) | 34.6 |  |  |  | 34.6 | 34.4 | 37.9 | 27.9 | 28.8 | top |  |
| 36 | Spire of the Stoneshaper (12532) | 30.8 |  |  |  | 30.8 | 30.4 | 36.6 | 23.1 | 20.7 | unvalued: unmodelled use |  |
| 39 | Flame Wrath (11809) | 28.6 | 0.6 |  |  | 29.1 | 29.3 | 33.9 | 22.6 | 21.0 | guide |  |
| 53 | Blade of the New Moon (18372) | 23.1 |  |  |  | 23.1 | 22.7 | 27.4 | 17.2 | 15.6 | top one-hand |  |
| 55 | Timeworn Mace (18376) | 23.6 |  |  |  | 23.6 | 23.2 | 26.5 | 17.8 | 16.0 | top one-hand |  |
| 56 | Scarlet Kris (5267) | 22.8 |  |  |  | 22.8 | 22.3 | 26.0 | 17.4 | 17.0 | top one-hand |  |
| 58 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 24.3 |  |  |  | 24.3 | 22.5 | 25.9 | 16.9 | 15.7 | top one-hand |  |
| 59 | Hurley's Tankard (18044) | 22.2 |  |  |  | 22.2 | 21.7 | 25.8 | 16.7 | 15.8 | top one-hand |  |
| 60 | Dire Nail of Stamina (10828, suffix 188) | 22.4 |  |  |  | 22.4 | 21.1 | 25.3 | 15.9 | 14.6 | top one-hand |  |
| 60 | Dire Nail of the Monkey (10828, suffix 604) | 21.4 |  |  |  | 21.4 | 20.0 | 23.5 | 15.5 | 15.1 | top one-hand |  |
| 61 | Darkspear Skirmisher's Bludgeon (272091) | 21.2 |  |  |  | 21.2 | 21.2 | 24.9 | 16.2 | 14.9 | top one-hand |  |
| 63 | Hammer of the Vesper (18683) | 20.4 |  |  |  | 20.4 | 20.5 | 23.7 | 15.8 | 14.6 | top one-hand |  |
| 64 | Willey's Back Scratcher (22404) | 20.3 |  |  |  | 20.3 | 20.4 | 23.6 | 15.7 | 14.5 | top one-hand |  |
| 67 | Dustwallow Dirk (279474) | 19.8 |  |  |  | 19.8 | 19.4 | 22.9 | 15.0 | 14.4 | top one-hand |  |
| 73 | Blesswind Hammer of the Defender (15229, suffix 990177) | 20.1 |  |  |  | 20.1 | 18.0 | 21.1 | 13.3 | 12.2 | top one-hand |  |
| 78 | Mindfang (20214) | 17.9 |  |  |  | 17.9 | 20.3 | 19.9 | 13.3 | 10.9 | top one-hand |  |
| 81 | Fist of Stone (17733) | 16.9 |  |  |  | 16.9 | 16.7 | 20.1 | 12.6 | 11.4 | unvalued: unmodelled chance on hit |  |
| 147 | Fist of the Damned (10804) | 6.2 |  |  |  | 6.2 | 4.9 | 5.5 | 3.5 | 3.3 | unvalued: unmodelled chance on hit |  |
| 152 | Enchanted Azsharite Felbane Staff (10698) | 4.5 |  |  |  | 4.5 | 5.5 | 4.2 | 4.8 | 5.1 | unvalued: unmodelled use |  |
| 158 | Hammer of the Titans (12796) | 3.6 |  |  |  | 3.6 | 4.4 | 3.4 | 3.9 | 4.1 | unvalued: unmodelled chance on hit |  |
| 162 | Fist of Stone (17943) | 4.0 |  |  |  | 4.0 | 3.5 | 3.9 | 2.7 | 2.2 | unvalued: unmodelled chance on hit |  |
| 181 | Enchanted Azsharite Felbane Dagger (10697) | 2.0 |  |  |  | 2.0 | 2.5 | 1.9 | 2.2 | 2.3 | unvalued: unmodelled use |  |
| 199 | Smoldering Claw (12243) | -0.1 |  |  |  | -0.1 | 1.1 | 0.7 | 0.4 | -0.0 | unvalued: unmodelled chance on hit |  |
| 216 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 217 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 219 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 221 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 222 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 223 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 224 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 227 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (50 of 720 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Tome of the Darkspear Prophecy (272087) | 26.2 |  |  |  | 26.2 | 25.8 | 31.1 | 19.6 | 17.6 | top |  |
| 2 | High Councillor's Scepter of Shadow Protection (15941, suffix 990319) | 25.5 |  |  |  | 25.5 | 23.1 | 27.6 | 17.3 | 16.2 | top |  |
| 2 | High Councillor's Scepter of Stamina (15941, suffix 333) | 24.6 |  |  |  | 24.6 | 24.3 | 29.2 | 18.3 | 16.6 | top |  |
| 2 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 25.1 |  |  |  | 25.1 | 24.5 | 28.6 | 19.2 | 18.7 | top |  |
| 3 | Master's Rod of Shadow Protection (15942, suffix 990319) | 25.5 |  |  |  | 25.5 | 23.1 | 27.6 | 17.3 | 16.2 | top |  |
| 3 | Master's Rod of Stamina (15942, suffix 333) | 24.6 |  |  |  | 24.6 | 24.3 | 29.2 | 18.3 | 16.6 | top |  |
| 3 | Master's Rod of the Monkey (15942, suffix 614) | 25.1 |  |  |  | 25.1 | 24.5 | 28.6 | 19.2 | 18.7 | top |  |
| 4 | Eternal Rod of Shadow Protection (15989, suffix 990319) | 25.5 |  |  |  | 25.5 | 23.1 | 27.6 | 17.3 | 16.2 | top |  |
| 4 | Eternal Rod of Stamina (15989, suffix 333) | 24.6 |  |  |  | 24.6 | 24.3 | 29.2 | 18.3 | 16.6 | top |  |
| 4 | Eternal Rod of the Monkey (15989, suffix 614) | 25.1 |  |  |  | 25.1 | 24.5 | 28.6 | 19.2 | 18.7 | top |  |
| 5 | Elegant Scepter of Shadow Protection (15940, suffix 990414) | 23.2 |  |  |  | 23.2 | 21.0 | 25.1 | 15.7 | 14.7 | top |  |
| 5 | Elegant Scepter of Stamina (15940, suffix 287) | 23.1 |  |  |  | 23.1 | 22.7 | 27.4 | 17.2 | 15.6 | top |  |
| 5 | Elegant Scepter of the Monkey (15940, suffix 611) | 22.8 |  |  |  | 22.8 | 22.3 | 26.0 | 17.4 | 17.0 | top |  |
| 6 | Bonecaster's Star of Shadow Protection (15986, suffix 990414) | 23.2 |  |  |  | 23.2 | 21.0 | 25.1 | 15.7 | 14.7 | top |  |
| 6 | Bonecaster's Star of Stamina (15986, suffix 287) | 23.1 |  |  |  | 23.1 | 22.7 | 27.4 | 17.2 | 15.6 | top |  |
| 6 | Bonecaster's Star of the Monkey (15986, suffix 611) | 22.8 |  |  |  | 22.8 | 22.3 | 26.0 | 17.4 | 17.0 | top |  |
| 7 | Astral Orb of Shadow Protection (15987, suffix 990414) | 23.2 |  |  |  | 23.2 | 21.0 | 25.1 | 15.7 | 14.7 | top |  |
| 7 | Astral Orb of Stamina (15987, suffix 287) | 23.1 |  |  |  | 23.1 | 22.7 | 27.4 | 17.2 | 15.6 | top |  |
| 7 | Astral Orb of the Monkey (15987, suffix 611) | 22.8 |  |  |  | 22.8 | 22.3 | 26.0 | 17.4 | 17.0 | top |  |
| 8 | Resplendent Orb of Shadow Protection (15988, suffix 990414) | 23.2 |  |  |  | 23.2 | 21.0 | 25.1 | 15.7 | 14.7 | top |  |
| 8 | Resplendent Orb of Stamina (15988, suffix 287) | 23.1 |  |  |  | 23.1 | 22.7 | 27.4 | 17.2 | 15.6 | top |  |
| 8 | Resplendent Orb of the Monkey (15988, suffix 611) | 22.8 |  |  |  | 22.8 | 22.3 | 26.0 | 17.4 | 17.0 | top |  |
| 9 | Tome of the Darkspear Prophecy (272088) | 21.6 |  |  |  | 21.6 | 21.2 | 25.6 | 16.1 | 14.5 | top |  |
| 10 | Mystical Orb of Stamina (15938, suffix 218) | 21.6 |  |  |  | 21.6 | 21.2 | 25.6 | 16.0 | 14.5 | top |  |
| 10 | Mystical Orb of the Monkey (15938, suffix 608) | 20.5 |  |  |  | 20.5 | 20.0 | 23.4 | 15.7 | 15.3 | top |  |
| 11 | Councillor's Scepter of Stamina (15939, suffix 218) | 21.6 |  |  |  | 21.6 | 21.2 | 25.6 | 16.0 | 14.5 | top |  |
| 11 | Councillor's Scepter of the Monkey (15939, suffix 608) | 20.5 |  |  |  | 20.5 | 20.0 | 23.4 | 15.7 | 15.3 | top |  |
| 12 | Opulent Scepter of Stamina (15984, suffix 218) | 21.6 |  |  |  | 21.6 | 21.2 | 25.6 | 16.0 | 14.5 | top |  |
| 12 | Opulent Scepter of the Monkey (15984, suffix 608) | 20.5 |  |  |  | 20.5 | 20.0 | 23.4 | 15.7 | 15.3 | top |  |
| 13 | Arachnidian Branch of Stamina (15985, suffix 218) | 21.6 |  |  |  | 21.6 | 21.2 | 25.6 | 16.0 | 14.5 | top |  |
| 13 | Arachnidian Branch of the Monkey (15985, suffix 608) | 20.5 |  |  |  | 20.5 | 20.0 | 23.4 | 15.7 | 15.3 | top |  |
| 14 | Brightly Glowing Stone (18523) | 21.6 |  |  |  | 21.6 | 21.2 | 25.6 | 16.0 | 14.5 | top |  |
| 15 | Abjurer's Crystal of Shadow Protection (9944, suffix 990075) | 20.9 |  |  |  | 20.9 | 18.9 | 22.6 | 14.1 | 13.3 | top |  |
| 15 | Abjurer's Crystal of Stamina (9944, suffix 217) | 20.0 |  |  |  | 20.0 | 19.7 | 23.8 | 14.9 | 13.5 | top |  |
| 15 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 20.5 |  |  |  | 20.5 | 20.0 | 23.4 | 15.7 | 15.3 | top |  |
| 16 | Duskwoven Branch of Shadow Protection (15936, suffix 990075) | 20.9 |  |  |  | 20.9 | 18.9 | 22.6 | 14.1 | 13.3 | top |  |
| 16 | Duskwoven Branch of Stamina (15936, suffix 217) | 20.0 |  |  |  | 20.0 | 19.7 | 23.8 | 14.9 | 13.5 | top |  |
| 16 | Duskwoven Branch of the Monkey (15936, suffix 608) | 20.5 |  |  |  | 20.5 | 20.0 | 23.4 | 15.7 | 15.3 | top |  |
| 17 | Faintly Glowing Orb (279912) | 20.0 |  |  |  | 20.0 | 19.7 | 23.7 | 14.9 | 13.5 | top |  |
| 18 | Tome of Knowledge (13385) | 20.1 |  |  |  | 20.1 | 20.2 | 22.7 | 16.1 | 15.8 | top |  |
| 19 | Gossamer Rod of the Monkey (7557, suffix 605) | 18.2 |  |  |  | 18.2 | 17.8 | 20.8 | 13.9 | 13.6 | top |  |
| 20 | Bloodwoven Rod of Shadow Protection (15982, suffix 990208) | 18.5 |  |  |  | 18.5 | 16.8 | 20.1 | 12.6 | 11.8 | top |  |
| 20 | Bloodwoven Rod of Stamina (15982, suffix 188) | 18.5 |  |  |  | 18.5 | 18.2 | 21.9 | 13.8 | 12.4 | top |  |
| 20 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 18.2 |  |  |  | 18.2 | 17.8 | 20.8 | 13.9 | 13.6 | top |  |
| 21 | Gaea's Scepter of Shadow Protection (15983, suffix 990208) | 18.5 |  |  |  | 18.5 | 16.8 | 20.1 | 12.6 | 11.8 | top |  |
| 21 | Gaea's Scepter of Stamina (15983, suffix 188) | 18.5 |  |  |  | 18.5 | 18.2 | 21.9 | 13.8 | 12.4 | top |  |
| 21 | Gaea's Scepter of the Monkey (15983, suffix 605) | 18.2 |  |  |  | 18.2 | 17.8 | 20.8 | 13.9 | 13.6 | top |  |
| 25 | Furbolg Medicine Pouch (16768) | 15.4 |  |  |  | 15.4 | 15.2 | 18.3 | 11.5 | 10.4 | unvalued: unmodelled use |  |
| 60 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 66 | Lapidis Tankard of Tidesippe (4696) | -11.1 |  |  |  | -11.1 | -10.7 | -11.7 | -8.9 | -10.0 | unvalued: unmodelled use |  |

## ranged (8 of 8 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 3.7 |  |  | 3.7 | 3.7 | 3.7 | 3.7 | 3.7 | top, current |  |
| 2 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 6 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

