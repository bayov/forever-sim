# Shortlist: druid_bear_max_threat

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `63381c43011e22b75158`, in 1m47s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 9.0% (above 8% hit), Defense 306.0 (below 440 Defense).

Final set: hit 8.5% (above 8% hit), Defense 306.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 161.8207, Crit 38.5043, Dodge 4.2351, Strength 3.8036, Agility 2.1667, AttackPower 1.6982
- below 8% hit: Expertise 175.3053, Hit 95.3424, Crit 34.7352, Dodge 4.4557, Strength 3.5733, Agility 2.0536
- above 8% hit: Expertise 161.8207, Crit 38.5043, Dodge 4.2351, Strength 3.8036, Agility 2.1667, AttackPower 1.6982
- below 440 Defense: Expertise 160.8673, Crit 39.9064, Dodge 4.8663, Strength 3.7999, Agility 2.3564, AttackPower 1.6966
- above 440 Defense: Expertise 160.3745, Crit 39.6328, Dodge 8.8369, Strength 3.8010, Agility 2.4445, AttackPower 1.6970

## head (32 of 1233 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 100.0 |  |  |  | 100.0 | 283.0 | 100.0 | 87.3 | 83.7 | top, current |  |
| 2 | Defias Enforcer's Mask (287019) | 269.0 |  |  |  | 269.0 | 276.5 | 269.0 | 255.5 | 253.0 | top, guide: set not in the sim |  |
| 3 | Scarlet Executioner's Guise (284086) | 130.2 |  |  |  | 130.2 | 265.5 | 130.2 | 119.3 | 117.2 | top |  |
| 4 | Feralheart Cap (226792) | 197.7 |  |  | 13.1 | 210.8 | 198.6 | 210.8 | 201.3 | 200.1 | top |  |
| 5 | Eye of Rend (12587) | 173.2 |  |  |  | 173.2 | 208.5 | 173.2 | 161.7 | 159.1 | top |  |
| 6 | Feralheart Faceguard (226801) | 177.7 |  |  | 13.1 | 190.8 | 181.4 | 190.8 | 174.1 | 171.4 | top, guide |  |
| 7 | Outlaw's Collar (279253) | 181.9 |  |  |  | 181.9 | 169.4 | 181.9 | 171.1 | 170.0 | top, guide |  |
| 8 | Warbear Helm (252485) | 177.7 |  |  |  | 177.7 | 167.2 | 177.7 | 163.6 | 162.5 | top, guide |  |
| 9 | Tattered Leather Hood (18698) | 86.7 |  |  |  | 86.7 | 175.9 | 86.7 | 74.8 | 73.6 | top, guide |  |
| 10 | Supreme Crown of the Tiger (15439, suffix 723) | 148.2 |  |  |  | 148.2 | 141.5 | 148.2 | 141.7 | 141.4 | top |  |
| 11 | Ragefury Eyepatch (11735) | 146.3 |  |  |  | 146.3 | 135.9 | 146.3 | 137.6 | 135.0 | top |  |
| 12 | Shadowcraft Cap (16707) | 126.6 |  |  | 18.2 | 144.9 | 138.3 | 144.9 | 134.8 | 134.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Adventurer's Bandana of the Tiger (10261, suffix 720) | 141.7 |  |  |  | 141.7 | 135.3 | 141.7 | 135.2 | 134.8 | top |  |
| 14 | Mighty Helmet of the Tiger (10150, suffix 720) | 141.4 |  |  |  | 141.4 | 135.1 | 141.4 | 135.0 | 134.7 | top |  |
| 15 | Grand Crown of the Tiger (15193, suffix 720) | 141.4 |  |  |  | 141.4 | 135.1 | 141.4 | 135.0 | 134.7 | top |  |
| 16 | Blue Suede Hat (252482) | 141.0 |  |  |  | 141.0 | 134.1 | 141.0 | 133.3 | 132.8 | top |  |
| 17 | Nightshade Helmet of the Tiger (10226, suffix 720) | 140.9 |  |  |  | 140.9 | 134.5 | 140.9 | 134.6 | 134.3 | top |  |
| 18 | Horns of Varrox (280076) | 139.8 |  |  |  | 139.8 | 132.2 | 139.8 | 126.3 | 124.1 | top |  |
| 19 | Ghostshroud (11925) | 135.1 |  |  |  | 135.1 | 128.1 | 135.1 | 125.9 | 125.6 | top |  |
| 20 | Peerless Headband of the Tiger (15430, suffix 717) | 134.4 |  |  |  | 134.4 | 128.4 | 134.4 | 128.1 | 127.7 | top |  |
| 21 | Wanderer's Hat of the Tiger (10111, suffix 714) | 127.1 |  |  |  | 127.1 | 121.4 | 127.1 | 121.0 | 120.6 | top |  |
| 22 | Praetorian Coif of the Tiger (15185, suffix 714) | 127.1 |  |  |  | 127.1 | 121.4 | 127.1 | 121.0 | 120.6 | top |  |
| 23 | Jadefire Cap of the Tiger (15391, suffix 714) | 126.6 |  |  |  | 126.6 | 120.9 | 126.6 | 120.6 | 120.3 | top |  |
| 29 | Feralheart Cowl (226773) | 102.4 |  |  | 13.1 | 115.5 | 108.9 | 115.5 | 103.4 | 100.9 | set partner |  |
| 30 | Feralheart Headdress (226786) | 99.8 |  |  | 13.1 | 112.9 | 106.4 | 112.9 | 100.6 | 98.0 | set partner |  |
| 32 | Bone Ring Helm (14539) | 112.0 |  |  |  | 112.0 | 106.3 | 112.0 | 96.5 | 93.8 | guide |  |
| 39 | Wildheart Cowl (16720) | 73.2 |  |  | 19.7 | 92.9 | 89.7 | 92.9 | 80.8 | 78.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Dreadmist Mask (16698) | 40.2 |  |  | 2.7 | 42.9 | 40.4 | 42.9 | 35.4 | 34.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Devout Crown (16693) | 36.1 |  |  | 2.7 | 38.8 | 36.6 | 38.8 | 31.6 | 30.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Magister's Crown (16686) | 33.9 |  |  | 2.7 | 36.7 | 34.7 | 36.7 | 30.0 | 28.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Twilight Cultist Cowl (20408) | 16.6 |  |  |  | 16.6 | 16.5 | 16.6 | 11.8 | 10.9 | unvalued: set not in the sim |  |
| 115 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (31 of 606 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Horn of Ve'han (275736) | 20.8 |  |  |  | 20.8 | 142.3 | 20.8 | 17.6 | 16.4 | top, guide |  |
| 2 | Beads of Ogre Might (22150) | 50.4 |  |  |  | 50.4 | 140.9 | 50.4 | 49.2 | 49.1 | top, current |  |
| 3 | Star of Mystaria (12103) | 10.1 |  |  |  | 10.1 | 131.2 | 10.1 | 9.0 | 8.9 | top |  |
| 4 | Sentimental Locket (276740) | 28.0 |  |  |  | 28.0 | 120.4 | 28.0 | 27.9 | 27.9 | top |  |
| 5 | Pendant of Celerity (22340) | 23.1 |  |  |  | 23.1 | 115.9 | 23.1 | 24.8 | 25.7 | top |  |
| 6 | Everstaring Abomination Eye (284097) | 16.6 |  |  |  | 16.6 | 108.8 | 16.6 | 14.5 | 14.4 | top |  |
| 7 | Nacreous Shell Necklace (22403) | 12.1 |  |  |  | 12.1 | 104.8 | 12.1 | 10.9 | 10.9 | top |  |
| 8 | Amulet of the Darkmoon (19491) | 91.0 |  |  |  | 91.0 | 85.2 | 91.0 | 93.0 | 94.7 | top, guide |  |
| 9 | Mark of Fordring (15411) | 82.7 |  |  |  | 82.7 | 76.2 | 82.7 | 84.0 | 83.8 | top |  |
| 10 | Artifact Seeker's Pendant (277202) | 68.1 |  |  |  | 68.1 | 63.2 | 68.1 | 67.4 | 68.0 | top |  |
| 11 | Prismatic Pendant of the Tiger (12048, suffix 698) | 63.5 |  |  |  | 63.5 | 59.8 | 63.5 | 65.4 | 66.3 | top |  |
| 12 | Imperial Jewel (11933) | 63.8 |  |  |  | 63.8 | 59.4 | 63.8 | 62.5 | 62.5 | top |  |
| 13 | Will of the Martyr (17044) | 62.7 |  |  |  | 62.7 | 58.3 | 62.7 | 61.1 | 61.1 | top |  |
| 14 | Vermilion Necklace of the Tiger (12027, suffix 696) | 59.7 |  |  |  | 59.7 | 56.3 | 59.7 | 61.6 | 62.5 | top |  |
| 15 | Granite Necklace of the Tiger (12036, suffix 696) | 59.7 |  |  |  | 59.7 | 56.3 | 59.7 | 61.6 | 62.5 | top |  |
| 16 | Jungle Necklace of the Tiger (12046, suffix 695) | 57.5 |  |  |  | 57.5 | 54.2 | 57.5 | 59.2 | 60.0 | top |  |
| 17 | Quicksilver Pendant of Strength (12026, suffix 307) | 57.1 |  |  |  | 57.1 | 53.6 | 57.1 | 57.0 | 57.0 | top |  |
| 18 | Selenium Chain of the Tiger (12025, suffix 693) | 53.7 |  |  |  | 53.7 | 50.6 | 53.7 | 55.4 | 56.2 | top |  |
| 19 | Marble Necklace of the Tiger (12034, suffix 693) | 53.7 |  |  |  | 53.7 | 50.6 | 53.7 | 55.4 | 56.2 | top |  |
| 20 | Obsidian Pendant of the Tiger (12035, suffix 693) | 53.7 |  |  |  | 53.7 | 50.6 | 53.7 | 55.4 | 56.2 | top |  |
| 21 | Swamp Pendant of the Tiger (12045, suffix 693) | 53.7 |  |  |  | 53.7 | 50.6 | 53.7 | 55.4 | 56.2 | top |  |
| 22 | Fire Opal Necklace of the Tiger (11946, suffix 692) | 51.6 |  |  |  | 51.6 | 48.6 | 51.6 | 53.1 | 53.8 | top |  |
| 23 | Emberfury Talisman (12929) | 52.6 |  |  |  | 52.6 | 47.1 | 52.6 | 52.3 | 51.9 | top |  |
| 24 | Abyssal War Beads (20695) | 51.6 |  |  |  | 51.6 | 47.5 | 51.6 | 49.3 | 49.2 | top |  |
| 25 | Vanadium Talisman of the Tiger (12024, suffix 690) | 47.8 |  |  |  | 47.8 | 45.0 | 47.8 | 49.3 | 50.0 | top |  |
| 26 | Arctic Pendant of the Tiger (12044, suffix 690) | 47.8 |  |  |  | 47.8 | 45.0 | 47.8 | 49.3 | 50.0 | top |  |
| 27 | Stormpike Soldier's Pendant (19097) | 48.2 |  |  |  | 48.2 | 44.3 | 48.2 | 45.9 | 45.8 | top |  |
| 30 | Evil Eye Pendant (18381) | 42.6 |  |  |  | 42.6 | 41.9 | 42.6 | 43.3 | 43.1 | guide |  |
| 38 | Talisman of Evasion (13177) | 30.3 |  |  |  | 30.3 | 30.4 | 30.3 | 30.5 | 33.9 | guide |  |
| 42 | Medallion of Grand Marshal Morris (13091) | 22.7 |  |  |  | 22.7 | 23.1 | 22.7 | 18.5 | 16.4 | guide |  |
| 64 | Lei of Lilies (1315) | 11.6 |  |  |  | 11.6 | 10.2 | 11.6 | 10.0 | 10.0 | unvalued: unmodelled use |  |

## shoulder (32 of 1092 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Truestrike Shoulders (12927) | 88.6 |  |  |  | 88.6 | 225.5 | 88.6 | 77.0 | 75.0 | top, current |  |
| 2 | Wyrmhide Spaulders (12082) | 52.2 |  |  |  | 52.2 | 191.7 | 52.2 | 43.5 | 41.7 | top |  |
| 3 | Highlander's Leather Shoulders (20059) | 156.5 |  |  | 13.2 | 169.7 | 161.6 | 169.7 | 156.8 | 155.5 | top |  |
| 4 | Feralheart Spaulders (226778) | 55.2 |  |  | 13.1 | 68.2 | 160.1 | 68.2 | 56.2 | 54.2 | top |  |
| 5 | Death's Clutch (14503) | 107.0 |  |  |  | 107.0 | 158.3 | 107.0 | 97.4 | 96.3 | top |  |
| 6 | Theramore Pauldrons (271955) | 150.1 |  |  |  | 150.1 | 141.4 | 150.1 | 143.5 | 143.4 | top |  |
| 7 | Highlander's Lizardhide Shoulders (20060) | 143.8 |  |  | 3.2 | 147.0 | 139.5 | 147.0 | 133.1 | 131.2 | top |  |
| 8 | Feralheart Pauldrons (226798) | 130.7 |  |  | 13.1 | 143.8 | 138.0 | 143.8 | 129.5 | 126.7 | top, guide |  |
| 9 | Feralheart Epaulets (226790) | 128.0 |  |  | 13.1 | 141.1 | 134.0 | 141.1 | 131.7 | 130.4 | top |  |
| 10 | Golden Mantle of the Dawn (19058) | 130.8 |  |  |  | 130.8 | 123.6 | 130.8 | 120.0 | 118.9 | top |  |
| 11 | Shadowcraft Spaulders (16708) | 92.0 |  |  | 18.2 | 110.2 | 125.1 | 110.2 | 103.3 | 103.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Dark Warder's Pauldrons (22241) | 119.0 |  |  |  | 119.0 | 113.4 | 119.0 | 111.9 | 111.5 | top |  |
| 13 | Flamescarred Shoulders (18374) | 118.6 |  |  |  | 118.6 | 112.5 | 118.6 | 108.8 | 107.6 | top |  |
| 14 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 115.2 |  |  |  | 115.2 | 110.2 | 115.2 | 108.7 | 108.1 | top |  |
| 15 | Supreme Shoulders of the Tiger (15441, suffix 708) | 115.2 |  |  |  | 115.2 | 110.2 | 115.2 | 108.7 | 108.1 | top |  |
| 16 | Soulstealer Mantle (13374) | 18.8 |  |  |  | 18.8 | 112.4 | 18.8 | 14.0 | 13.0 | top |  |
| 17 | Defias Enforcer's Shoulderpads (276741) | 112.4 |  |  |  | 112.4 | 105.7 | 112.4 | 102.3 | 100.4 | top, unvalued: set not in the sim |  |
| 18 | Mighty Spaulders of the Tiger (10153, suffix 705) | 108.9 |  |  |  | 108.9 | 104.3 | 108.9 | 102.3 | 101.7 | top |  |
| 19 | Nightshade Spaulders of the Tiger (10228, suffix 705) | 107.9 |  |  |  | 107.9 | 103.3 | 107.9 | 101.6 | 101.0 | top |  |
| 20 | Grand Shoulders of the Tiger (15693, suffix 705) | 107.6 |  |  |  | 107.6 | 103.0 | 107.6 | 101.4 | 100.8 | top |  |
| 21 | Peerless Shoulders of the Tiger (15432, suffix 705) | 107.3 |  |  |  | 107.3 | 102.7 | 107.3 | 101.2 | 100.7 | top |  |
| 22 | Wildhammer Soldier's Spaulders (284105) | 102.5 |  |  |  | 102.5 | 98.1 | 102.5 | 96.1 | 95.4 | top |  |
| 23 | Wanderer's Shoulders of the Tiger (10113, suffix 702) | 100.8 |  |  |  | 100.8 | 96.6 | 100.8 | 94.7 | 94.1 | top |  |
| 24 | Clouddrift Mantle (11874) | 100.3 |  |  |  | 100.3 | 96.1 | 100.3 | 94.3 | 93.7 | top |  |
| 26 | Atal'ai Spaulders of the Bear (10783, suffix 1215) | 100.0 |  |  |  | 100.0 | 94.8 | 100.0 | 87.7 | 85.5 | guide |  |
| 27 | Stormshroud Shoulders (15058) | 90.0 |  |  | 7.7 | 97.8 | 92.4 | 97.8 | 88.4 | 90.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 45 | Wildheart Spaulders (16718) | 46.1 |  |  | 19.7 | 65.8 | 64.1 | 65.8 | 54.9 | 53.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Feralheart Mantle (226785) | 51.8 |  |  | 13.1 | 64.9 | 62.9 | 64.9 | 52.9 | 50.8 | set partner |  |
| 72 | Dreadmist Mantle (16701) | 36.4 |  |  | 2.7 | 39.2 | 36.8 | 39.2 | 32.3 | 31.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Magister's Mantle (16689) | 26.4 |  |  | 2.7 | 29.2 | 27.9 | 29.2 | 23.6 | 22.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Devout Mantle (16695) | 22.9 |  |  | 2.7 | 25.7 | 24.8 | 25.7 | 20.4 | 19.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Twilight Cultist Mantle (20406) | 15.3 |  |  |  | 15.3 | 15.2 | 15.3 | 10.9 | 10.0 | unvalued: set not in the sim |  |

## back (32 of 1458 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 70.5 |  |  |  | 70.5 | 160.4 | 70.5 | 65.6 | 64.8 | top, current |  |
| 2 | Stalwart Cloak (272415) | 35.5 |  |  |  | 35.5 | 127.2 | 35.5 | 28.0 | 26.8 | top, guide |  |
| 3 | Arcanoweave Cloak (272411) | 17.7 |  |  |  | 17.7 | 111.2 | 17.7 | 14.1 | 13.5 | top |  |
| 4 | Cloak of Flames (3475) | 17.7 |  |  |  | 17.7 | 111.1 | 17.7 | 13.4 | 12.4 | top |  |
| 5 | Cloak of the Honor Guard (20073) | 94.7 |  |  |  | 94.7 | 89.1 | 94.7 | 90.1 | 89.8 | top |  |
| 6 | Shroud of Domination (22337) | 85.9 |  |  |  | 85.9 | 80.9 | 85.9 | 81.2 | 80.5 | top |  |
| 7 | Pale Moon Cloak (18734) | 60.4 |  |  |  | 60.4 | 84.8 | 60.4 | 55.1 | 54.4 | top |  |
| 8 | Cape of the Black Baron (13340) | 78.3 |  |  |  | 78.3 | 74.5 | 78.3 | 77.7 | 78.4 | top |  |
| 9 | Windserpent Scaled Cloak (284866) | 31.0 |  |  |  | 31.0 | 76.8 | 31.0 | 30.4 | 30.8 | top |  |
| 10 | Stoneskin Gargoyle Cape (13397) | 75.5 |  |  |  | 75.5 | 70.8 | 75.5 | 70.4 | 70.1 | top, guide |  |
| 11 | Phantasmal Cloak (18689) | 75.0 |  |  |  | 75.0 | 70.4 | 75.0 | 68.4 | 67.3 | top |  |
| 12 | Cloak of the Tidemistress (276737) | 29.9 |  |  |  | 29.9 | 74.8 | 29.9 | 23.7 | 22.7 | top |  |
| 13 | Horseman's Unyielding Shroud (284100) | 72.8 |  |  |  | 72.8 | 68.1 | 72.8 | 67.4 | 66.7 | top, unvalued: set not in the sim |  |
| 14 | Fel Cape (279269) | 70.5 |  |  |  | 70.5 | 64.5 | 70.5 | 65.6 | 64.6 | top |  |
| 15 | Master's Cloak of the Tiger (10249, suffix 696) | 70.0 |  |  |  | 70.0 | 66.5 | 70.0 | 68.9 | 69.2 | top |  |
| 16 | Adventurer's Cape of the Tiger (10258, suffix 696) | 70.0 |  |  |  | 70.0 | 66.5 | 70.0 | 68.9 | 69.2 | top |  |
| 17 | Masterwork Cape of the Tiger (10267, suffix 696) | 70.0 |  |  |  | 70.0 | 66.5 | 70.0 | 68.9 | 69.2 | top |  |
| 18 | Supreme Cape of the Tiger (15437, suffix 696) | 70.0 |  |  |  | 70.0 | 66.5 | 70.0 | 68.9 | 69.2 | top |  |
| 19 | Shadewood Cloak (18328) | 69.9 |  |  |  | 69.9 | 65.8 | 69.9 | 65.5 | 64.8 | top |  |
| 20 | Chromatic Cloak (18509) | 68.3 |  |  |  | 68.3 | 62.3 | 68.3 | 63.8 | 62.5 | top |  |
| 21 | Shifting Cloak (18511) | 63.1 |  |  |  | 63.1 | 60.3 | 63.1 | 62.1 | 66.8 | top |  |
| 22 | Predator's Shroud (287044) | 66.0 |  |  |  | 66.0 | 61.9 | 66.0 | 62.3 | 62.4 | top |  |
| 23 | Stormpike Soldier's Cloak (19084) | 65.0 |  |  |  | 65.0 | 61.0 | 65.0 | 60.0 | 59.4 | top |  |
| 24 | Tattered Hakkari Cape (20219) | 64.7 |  |  |  | 64.7 | 60.7 | 64.7 | 59.9 | 59.2 | top |  |
| 25 | High Councillor's Cloak of the Tiger (10138, suffix 693) | 63.7 |  |  |  | 63.7 | 60.6 | 63.7 | 62.5 | 62.8 | top |  |
| 26 | Mighty Cloak of the Tiger (10148, suffix 693) | 63.7 |  |  |  | 63.7 | 60.6 | 63.7 | 62.5 | 62.8 | top |  |
| 27 | Mercurial Cloak of the Tiger (10159, suffix 693) | 63.7 |  |  |  | 63.7 | 60.6 | 63.7 | 62.5 | 62.8 | top |  |
| 28 | Eternal Cloak of the Tiger (14331, suffix 693) | 63.7 |  |  |  | 63.7 | 60.6 | 63.7 | 62.5 | 62.8 | top |  |
| 29 | Triumphant Cloak of the Tiger (15681, suffix 693) | 63.7 |  |  |  | 63.7 | 60.6 | 63.7 | 62.5 | 62.8 | top |  |
| 30 | Blackveil Cape (11626) | 63.1 |  |  |  | 63.1 | 60.1 | 63.1 | 62.9 | 63.5 | top |  |
| 69 | Redoubt Cloak (18495) | 39.6 |  |  |  | 39.6 | 38.5 | 39.6 | 31.8 | 29.5 | guide |  |
| 78 | Cloak of Warding (18413) | 30.5 |  |  |  | 30.5 | 30.6 | 30.5 | 22.0 | 19.2 | guide |  |

## chest (31 of 1819 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dawn Armor (252483) | 169.3 |  |  |  | 169.3 | 255.0 | 169.3 | 163.4 | 163.6 | top |  |
| 2 | Timbermaw Tunic (252484) | 252.2 |  |  |  | 252.2 | 238.6 | 252.2 | 242.8 | 241.3 | top, current |  |
| 3 | Feralheart Tunic (226795) | 200.7 |  |  | 13.1 | 213.8 | 202.0 | 213.8 | 201.5 | 199.7 | top |  |
| 4 | Robes of Dark Summons (280057) | 46.3 |  |  |  | 46.3 | 213.1 | 46.3 | 37.6 | 36.3 | top |  |
| 5 | Shadowcraft Tunic (16721) | 118.9 |  |  | 18.2 | 137.1 | 207.3 | 137.1 | 126.6 | 126.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Feralheart Armor (226804) | 192.8 |  |  | 13.1 | 205.9 | 196.5 | 205.9 | 185.5 | 181.9 | top, guide |  |
| 7 | Breastplate of Bloodthirst (12757) | 204.3 |  |  |  | 204.3 | 190.9 | 204.3 | 190.2 | 190.7 | top |  |
| 8 | Tombstone Breastplate (13944) | 182.6 |  |  |  | 182.6 | 170.4 | 182.6 | 170.3 | 167.1 | top |  |
| 9 | Cadaverous Armor (14637) | 161.1 |  |  | 6.9 | 168.0 | 160.3 | 168.0 | 153.6 | 153.0 | top |  |
| 10 | Nightbrace Tunic (12603) | 159.5 |  |  |  | 159.5 | 151.4 | 159.5 | 145.4 | 143.0 | top |  |
| 11 | Adventurer's Tunic of the Tiger (10264, suffix 723) | 156.8 |  |  |  | 156.8 | 150.1 | 156.8 | 147.9 | 147.1 | top |  |
| 12 | Supreme Breastplate of the Tiger (15442, suffix 723) | 156.8 |  |  |  | 156.8 | 150.1 | 156.8 | 147.9 | 147.1 | top |  |
| 13 | Mighty Tunic of the Tiger (10151, suffix 723) | 156.3 |  |  |  | 156.3 | 149.6 | 156.3 | 147.5 | 146.8 | top |  |
| 14 | Nightshade Tunic of the Tiger (10220, suffix 723) | 155.5 |  |  |  | 155.5 | 148.8 | 155.5 | 147.0 | 146.2 | top |  |
| 15 | Defias Enforcer's Chest (287020) | 154.9 |  |  |  | 154.9 | 147.5 | 154.9 | 145.5 | 145.1 | top, unvalued: set not in the sim |  |
| 16 | Songbird Blouse (13378) | 154.4 |  |  |  | 154.4 | 147.8 | 154.4 | 138.2 | 135.0 | top, guide |  |
| 17 | Mixologist's Tunic (12793) | 152.9 |  |  |  | 152.9 | 145.0 | 152.9 | 140.0 | 138.4 | top |  |
| 18 | Grand Breastplate of the Tiger (15195, suffix 720) | 149.0 |  |  |  | 149.0 | 142.6 | 149.0 | 140.4 | 139.6 | top |  |
| 19 | Peerless Armor of the Tiger (15433, suffix 720) | 148.5 |  |  |  | 148.5 | 142.1 | 148.5 | 140.1 | 139.3 | top |  |
| 20 | Spiderchitin Wrap (280016) | 143.1 |  | 1.9 |  | 145.0 | 137.3 | 145.0 | 127.9 | 125.2 | top |  |
| 21 | Wanderer's Armor of the Tiger (10105, suffix 717) | 142.0 |  |  |  | 142.0 | 136.0 | 142.0 | 133.5 | 132.7 | top |  |
| 22 | Swashbuckler's Breastplate of the Tiger (10182, suffix 717) | 141.0 |  |  |  | 141.0 | 134.9 | 141.0 | 132.8 | 132.0 | top |  |
| 23 | Praetorian Padded Armor of the Tiger (15179, suffix 717) | 140.4 |  |  |  | 140.4 | 134.4 | 140.4 | 132.4 | 131.7 | top |  |
| 26 | Stormshroud Armor (15056) | 124.1 |  |  | 7.7 | 131.9 | 124.3 | 131.9 | 123.0 | 123.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 43 | Feralheart Embrace (226783) | 80.4 |  |  | 13.1 | 93.5 | 90.2 | 93.5 | 74.1 | 70.4 | set partner |  |
| 44 | Feralheart Vest (226776) | 79.1 |  |  | 13.1 | 92.2 | 88.4 | 92.2 | 75.2 | 72.2 | set partner |  |
| 46 | Wildheart Vest (16706) | 62.8 |  |  | 19.7 | 82.5 | 80.3 | 82.5 | 67.4 | 64.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Dreadmist Robe (16700) | 49.1 |  |  | 2.7 | 51.8 | 48.4 | 51.8 | 41.9 | 40.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Devout Robe (16690) | 40.9 |  |  | 2.7 | 43.6 | 41.3 | 43.6 | 35.0 | 33.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Magister's Robes (16688) | 37.6 |  |  | 2.7 | 40.3 | 38.5 | 40.3 | 32.4 | 31.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Twilight Cultist Robe (20407) | 20.3 |  |  |  | 20.3 | 20.2 | 20.3 | 14.4 | 13.3 | unvalued: set not in the sim |  |

## wrist (28 of 943 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmist Armguards (12966) | 56.0 |  |  |  | 56.0 | 146.9 | 56.0 | 48.0 | 46.8 | top, guide |  |
| 2 | Forest Stalker's Bracers (19587) | 115.1 |  |  |  | 115.1 | 109.2 | 115.1 | 110.9 | 111.2 | top, current |  |
| 3 | Feralheart Bands (226788) | 87.0 |  |  | 13.1 | 100.1 | 95.5 | 100.1 | 94.3 | 93.8 | top |  |
| 4 | Forest Stalker's Bracers (19589) | 99.0 |  |  |  | 99.0 | 94.0 | 99.0 | 95.5 | 95.8 | top |  |
| 5 | Feralheart Wristguards (226796) | 85.2 |  |  | 13.1 | 98.3 | 94.1 | 98.3 | 89.9 | 88.4 | top, guide |  |
| 6 | Bracers of the Eclipse (18375) | 93.0 |  |  |  | 93.0 | 88.1 | 93.0 | 87.7 | 87.4 | top |  |
| 7 | Wristguards of Renown (22204) | 87.2 |  |  |  | 87.2 | 82.5 | 87.2 | 81.9 | 81.6 | top |  |
| 8 | Wild Wristguards (275739) | 81.1 |  |  |  | 81.1 | 76.9 | 81.1 | 74.3 | 73.2 | top |  |
| 9 | Yeti Hide Bracers (19113) | 80.7 |  |  |  | 80.7 | 76.2 | 80.7 | 74.2 | 73.7 | top |  |
| 10 | Warpwood Bracers (270124) | 78.4 |  |  |  | 78.4 | 74.9 | 78.4 | 74.9 | 74.7 | top |  |
| 11 | Shadowcraft Bracers (16710) | 59.4 |  |  | 18.2 | 77.6 | 74.9 | 77.6 | 74.0 | 74.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 77.6 |  |  |  | 77.6 | 74.1 | 77.6 | 74.3 | 74.2 | top |  |
| 13 | Mighty Armsplints of the Tiger (10147, suffix 696) | 77.3 |  |  |  | 77.3 | 73.8 | 77.3 | 74.1 | 74.0 | top |  |
| 14 | Supreme Bracers of the Tiger (15436, suffix 696) | 77.3 |  |  |  | 77.3 | 73.8 | 77.3 | 74.1 | 74.0 | top |  |
| 15 | Cinderhide Armsplints of the Tiger (11764, suffix 693) | 76.9 |  |  |  | 76.9 | 73.1 | 76.9 | 72.6 | 72.1 | top |  |
| 16 | Blue Suede Bracers (252559) | 76.8 |  |  |  | 76.8 | 72.8 | 76.8 | 71.4 | 70.6 | top |  |
| 17 | Nightshade Armguards of the Tiger (10223, suffix 693) | 71.1 |  |  |  | 71.1 | 67.9 | 71.1 | 67.8 | 67.6 | top |  |
| 18 | Grand Armguards of the Tiger (15188, suffix 693) | 70.8 |  |  |  | 70.8 | 67.7 | 70.8 | 67.6 | 67.4 | top |  |
| 19 | Deepfury Bracers (13120) | 70.6 |  |  |  | 70.6 | 67.3 | 70.6 | 67.6 | 67.8 | top |  |
| 20 | Peerless Bracers of the Tiger (15425, suffix 693) | 70.3 |  |  |  | 70.3 | 67.1 | 70.3 | 67.2 | 67.1 | top |  |
| 21 | Wanderer's Bracers of the Tiger (10107, suffix 693) | 70.0 |  |  |  | 70.0 | 66.9 | 70.0 | 67.0 | 66.9 | top |  |
| 28 | Wildheart Bracers (16714) | 38.8 |  |  | 19.7 | 58.5 | 57.1 | 58.5 | 53.3 | 52.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Malefic Bracers (18700) | 53.7 |  |  |  | 53.7 | 51.0 | 53.7 | 46.3 | 45.2 | guide |  |
| 38 | Feralheart Wraps (226775) | 32.3 |  |  | 13.1 | 45.4 | 44.0 | 45.4 | 38.3 | 37.1 | set partner |  |
| 39 | Feralheart Bindings (226782) | 31.8 |  |  | 13.1 | 44.9 | 43.5 | 44.9 | 37.7 | 36.5 | set partner |  |
| 54 | Dreadmist Bracers (16703) | 22.4 |  |  | 2.7 | 25.2 | 23.6 | 25.2 | 21.0 | 20.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Devout Bracers (16697) | 18.5 |  |  | 2.7 | 21.2 | 20.1 | 21.2 | 17.6 | 17.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Magister's Bindings (16683) | 17.7 |  |  | 2.7 | 20.4 | 19.2 | 20.4 | 16.8 | 16.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (30 of 1147 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stormshroud Gloves (21278) | 68.6 |  |  | 7.7 | 76.3 | 166.4 | 76.3 | 69.4 | 67.4 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 2 | Devilsaur Gauntlets (15063) | 123.8 |  |  | 41.8 | 165.6 | 157.5 | 165.6 | 157.7 | 155.9 | top, current |  |
| 3 | Theramore Gloves (271948) | 150.4 |  |  |  | 150.4 | 142.6 | 150.4 | 143.8 | 144.3 | top |  |
| 4 | Timbermaw Brawlers (19049) | 149.0 |  |  |  | 149.0 | 141.2 | 149.0 | 142.1 | 141.7 | top |  |
| 5 | Feralheart Grips (226802) | 117.5 |  |  | 13.1 | 130.6 | 126.2 | 130.6 | 119.8 | 121.2 | top, guide |  |
| 6 | Theramore Gloves (271949) | 130.4 |  |  |  | 130.4 | 123.7 | 130.4 | 124.7 | 125.1 | top |  |
| 7 | Grimm's Packing Gloves (276395) | 38.6 |  |  |  | 38.6 | 129.8 | 38.6 | 31.5 | 30.6 | top |  |
| 8 | Compound Gloves (287018) | 34.2 |  |  |  | 34.2 | 125.8 | 34.2 | 28.2 | 27.4 | top |  |
| 9 | Dreadmist Wraps (16705) | 30.4 |  |  | 2.7 | 33.1 | 125.2 | 33.1 | 27.1 | 26.3 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Feralheart Fists (226793) | 112.0 |  |  | 13.1 | 125.1 | 119.4 | 125.1 | 117.7 | 117.1 | top |  |
| 11 | Cadaverous Gloves (14640) | 115.6 |  |  | 6.9 | 122.5 | 116.5 | 122.5 | 112.3 | 110.5 | top |  |
| 12 | Slaghide Gauntlets of the Tiger (13258, suffix 710) | 122.4 |  |  |  | 122.4 | 116.9 | 122.4 | 114.8 | 113.8 | top, guide |  |
| 13 | Shadowcraft Gloves (16712) | 103.8 |  |  | 18.2 | 122.0 | 116.9 | 122.0 | 115.2 | 114.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Panic Hands (260211) | 119.2 |  |  |  | 119.2 | 112.9 | 119.2 | 112.1 | 111.7 | top |  |
| 15 | Gargoyle Slashers (13957) | 118.8 |  |  |  | 118.8 | 111.0 | 118.8 | 110.2 | 108.3 | top |  |
| 16 | Skul's Fingerbone Claws (13395) | 111.1 |  |  |  | 111.1 | 105.2 | 111.1 | 101.5 | 99.9 | top |  |
| 17 | Adventurer's Gloves of the Tiger (10260, suffix 707) | 107.7 |  |  |  | 107.7 | 102.9 | 107.7 | 102.6 | 102.2 | top |  |
| 18 | Supreme Gloves of the Tiger (15438, suffix 707) | 107.7 |  |  |  | 107.7 | 102.9 | 107.7 | 102.6 | 102.2 | top |  |
| 19 | Mighty Gauntlets of the Tiger (10149, suffix 707) | 106.9 |  |  |  | 106.9 | 102.1 | 106.9 | 102.0 | 101.7 | top |  |
| 20 | Grand Gauntlets of the Tiger (15192, suffix 705) | 102.9 |  |  |  | 102.9 | 98.3 | 102.9 | 98.0 | 97.7 | top |  |
| 21 | Nightshade Gloves of the Tiger (10225, suffix 705) | 102.6 |  |  |  | 102.6 | 98.0 | 102.6 | 97.8 | 97.6 | top |  |
| 22 | Peerless Gloves of the Tiger (15429, suffix 705) | 102.3 |  |  |  | 102.3 | 97.8 | 102.3 | 97.7 | 97.4 | top |  |
| 23 | Gloves of the Pathfinder (21319) | 100.2 |  |  |  | 100.2 | 95.7 | 100.2 | 95.3 | 94.9 | top |  |
| 24 | Gordok's Gloves (18368) | 97.9 |  |  |  | 97.9 | 91.5 | 97.9 | 91.5 | 90.4 | top |  |
| 26 | Wanderer's Gloves of the Tiger (10110, suffix 702) | 95.3 |  |  |  | 95.3 | 91.1 | 95.3 | 90.7 | 90.5 | top |  |
| 44 | Feralheart Hands (226777) | 46.2 |  |  | 13.1 | 59.3 | 57.3 | 59.3 | 49.6 | 48.0 | set partner |  |
| 52 | Feralheart Gauntlets (226784) | 42.2 |  |  | 13.1 | 55.3 | 53.6 | 55.3 | 45.7 | 44.0 | set partner |  |
| 58 | Wildheart Gloves (16717) | 28.6 |  |  | 19.7 | 48.3 | 48.0 | 48.3 | 40.4 | 38.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Magister's Gloves (16684) | 25.0 |  |  | 2.7 | 27.7 | 26.3 | 27.7 | 22.7 | 21.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Devout Gloves (16692) | 24.4 |  |  | 2.7 | 27.1 | 25.7 | 27.1 | 22.0 | 21.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (31 of 955 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Girdle (226789) | 100.8 |  |  | 13.1 | 113.9 | 174.4 | 113.9 | 106.3 | 105.6 | top, guide |  |
| 2 | Highlander's Leather Girdle (20045) | 134.7 |  |  | 13.2 | 147.9 | 139.3 | 147.9 | 139.3 | 137.2 | top |  |
| 3 | Shifter's Belt (272396) | 145.6 |  |  |  | 145.6 | 138.0 | 145.6 | 140.5 | 141.0 | top, current |  |
| 4 | Might of the Timbermaw (19044) | 145.3 |  |  |  | 145.3 | 137.5 | 145.3 | 139.4 | 139.3 | top |  |
| 5 | Feralheart Waistguard (226797) | 119.5 |  |  | 13.1 | 132.6 | 127.4 | 132.6 | 121.6 | 119.3 | top, guide |  |
| 6 | Girdle of Beastial Fury (11686) | 125.3 |  |  |  | 125.3 | 119.7 | 125.3 | 115.0 | 112.4 | top |  |
| 7 | Ban'thok Sash (11662) | 27.7 |  |  |  | 27.7 | 120.0 | 27.7 | 22.9 | 22.2 | top |  |
| 8 | Shadowcraft Belt (16713) | 100.7 |  |  | 18.2 | 118.9 | 113.7 | 118.9 | 112.9 | 112.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Clutch of Andros (13956) | 26.5 |  |  |  | 26.5 | 118.9 | 26.5 | 21.3 | 20.5 | top |  |
| 10 | Cadaverous Belt (14636) | 109.7 |  |  | 6.9 | 116.7 | 110.9 | 116.7 | 107.7 | 108.2 | top |  |
| 11 | Cloudrunner Girdle (13252) | 113.1 |  |  |  | 113.1 | 107.9 | 113.1 | 105.9 | 105.0 | top, guide |  |
| 12 | Stormpike Leather Girdle (19093) | 106.2 |  |  |  | 106.2 | 100.3 | 106.2 | 98.5 | 97.9 | top |  |
| 13 | Highlander's Leather Girdle (20115) | 105.6 |  |  |  | 105.6 | 98.7 | 105.6 | 98.5 | 96.6 | top |  |
| 14 | Serpentine Sash (13118) | 105.3 |  |  |  | 105.3 | 99.6 | 105.3 | 98.8 | 98.6 | top |  |
| 15 | Adventurer's Belt of the Tiger (10259, suffix 707) | 104.8 |  |  |  | 104.8 | 100.0 | 104.8 | 100.5 | 100.3 | top |  |
| 16 | Supreme Sash of the Tiger (15434, suffix 707) | 104.6 |  |  |  | 104.6 | 99.8 | 104.6 | 100.3 | 100.2 | top |  |
| 17 | Mighty Girdle of the Tiger (10145, suffix 705) | 100.2 |  |  |  | 100.2 | 95.7 | 100.2 | 96.2 | 96.0 | top |  |
| 18 | Nightshade Girdle of the Tiger (10221, suffix 705) | 99.7 |  |  |  | 99.7 | 95.1 | 99.7 | 95.8 | 95.7 | top |  |
| 19 | Grand Belt of the Tiger (15191, suffix 702) | 93.5 |  |  |  | 93.5 | 89.3 | 93.5 | 89.4 | 89.3 | top |  |
| 20 | Feralheart Sash (226772) | 80.2 |  |  | 13.1 | 93.3 | 87.7 | 93.3 | 85.6 | 83.7 | top |  |
| 21 | Peerless Belt of the Tiger (15428, suffix 702) | 93.2 |  |  |  | 93.2 | 89.0 | 93.2 | 89.2 | 89.1 | top |  |
| 22 | Wanderer's Belt of the Tiger (10109, suffix 701) | 90.5 |  |  |  | 90.5 | 86.4 | 90.5 | 86.5 | 86.3 | top |  |
| 23 | Praetorian Girdle of the Tiger (15180, suffix 701) | 90.0 |  |  |  | 90.0 | 85.9 | 90.0 | 86.1 | 85.9 | top |  |
| 31 | Highlander's Lizardhide Girdle (20046) | 77.4 |  |  | 3.2 | 80.6 | 75.3 | 80.6 | 72.2 | 70.1 | set partner |  |
| 33 | Dinosaur Hide Belt (287040) | 79.6 |  |  |  | 79.6 | 75.3 | 79.6 | 69.6 | 68.5 | guide |  |
| 42 | Hivethrasher's Girdle (275614) | 64.4 |  |  |  | 64.4 | 60.6 | 64.4 | 55.4 | 54.6 | guide |  |
| 48 | Wildheart Belt (16716) | 36.4 |  |  | 19.7 | 56.1 | 54.5 | 56.1 | 47.8 | 46.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Feralheart Cord (226780) | 42.8 |  |  | 13.1 | 55.9 | 53.9 | 55.9 | 46.4 | 44.9 | set partner |  |
| 80 | Dreadmist Belt (16702) | 26.9 |  |  | 2.7 | 29.6 | 27.8 | 29.6 | 24.6 | 23.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Magister's Belt (16685) | 22.0 |  |  | 2.7 | 24.7 | 23.4 | 24.7 | 20.4 | 19.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Devout Belt (16696) | 18.2 |  |  | 2.7 | 20.9 | 20.0 | 20.9 | 17.0 | 16.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (30 of 1294 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blademaster Leggings (12963) | 129.6 |  |  |  | 129.6 | 217.6 | 129.6 | 120.5 | 125.8 | top |  |
| 2 | Devilsaur Leggings (15062) | 169.7 |  |  | 41.8 | 211.5 | 201.2 | 211.5 | 199.8 | 197.2 | top, current |  |
| 3 | Plaguehound Leggings (18736) | 117.0 |  |  |  | 117.0 | 206.1 | 117.0 | 109.7 | 110.0 | top |  |
| 4 | Warbear Woolies (15065) | 197.0 |  |  |  | 197.0 | 186.7 | 197.0 | 187.7 | 187.1 | top, guide |  |
| 5 | Sentinel's Lizardhide Pants (22750) | 186.2 |  |  |  | 186.2 | 176.0 | 186.2 | 169.7 | 167.4 | top |  |
| 6 | Feralheart Legguards (226799) | 172.0 |  |  | 13.1 | 185.1 | 177.2 | 185.1 | 167.1 | 163.4 | top, guide |  |
| 7 | Sentinel's Leather Pants (22749) | 180.7 |  |  |  | 180.7 | 169.6 | 180.7 | 168.8 | 167.9 | top |  |
| 8 | Defias Enforcer's Legguards (276746) | 88.2 |  |  |  | 88.2 | 178.7 | 88.2 | 80.5 | 79.8 | top, unvalued: set not in the sim |  |
| 9 | Cadaverous Leggings (14638) | 151.1 |  |  | 6.9 | 158.1 | 150.1 | 158.1 | 144.1 | 143.8 | top |  |
| 10 | Feralheart Trousers (226791) | 144.8 |  |  | 13.1 | 157.9 | 150.5 | 157.9 | 145.1 | 143.5 | top |  |
| 11 | Adventurer's Legguards of the Tiger (10262, suffix 723) | 150.8 |  |  |  | 150.8 | 144.1 | 150.8 | 143.6 | 143.1 | top |  |
| 12 | Mighty Leggings of the Tiger (10152, suffix 723) | 150.3 |  |  |  | 150.3 | 143.6 | 150.3 | 143.2 | 142.8 | top |  |
| 13 | Supreme Leggings of the Tiger (15440, suffix 723) | 150.3 |  |  |  | 150.3 | 143.6 | 150.3 | 143.2 | 142.8 | top |  |
| 14 | Nightshade Leggings of the Tiger (10227, suffix 720) | 143.8 |  |  |  | 143.8 | 137.4 | 143.8 | 136.7 | 136.2 | top |  |
| 15 | Grand Legguards of the Tiger (15194, suffix 720) | 143.2 |  |  |  | 143.2 | 136.9 | 143.2 | 136.3 | 135.9 | top |  |
| 16 | Windscale Sarong (10842) | 50.7 |  |  |  | 50.7 | 142.9 | 50.7 | 38.7 | 36.6 | top |  |
| 17 | Traveler's Leggings (8300) | 137.0 |  |  |  | 137.0 | 131.0 | 137.0 | 130.0 | 129.4 | top |  |
| 18 | Peerless Leggings of the Tiger (15431, suffix 717) | 136.5 |  |  |  | 136.5 | 130.5 | 136.5 | 129.6 | 129.1 | top |  |
| 19 | Wanderer's Leggings of the Tiger (10112, suffix 717) | 136.0 |  |  |  | 136.0 | 130.0 | 136.0 | 129.2 | 128.8 | top |  |
| 20 | Swashbuckler's Leggings of the Tiger (10188, suffix 714) | 128.9 |  |  |  | 128.9 | 123.3 | 128.9 | 122.3 | 121.8 | top |  |
| 21 | Praetorian Leggings of the Tiger (15186, suffix 714) | 128.7 |  |  |  | 128.7 | 123.0 | 128.7 | 122.1 | 121.6 | top |  |
| 22 | Shadowcraft Pants (16709) | 109.9 |  |  | 18.2 | 128.1 | 123.2 | 128.1 | 119.4 | 119.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Stormshroud Pants (15057) | 117.6 |  |  | 7.7 | 125.3 | 117.8 | 125.3 | 118.3 | 119.6 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 24 | Warstrife Leggings (11821) | 123.8 |  |  |  | 123.8 | 119.1 | 123.8 | 109.2 | 110.1 | guide |  |
| 25 | Wildheart Kilt (16719) | 103.7 |  |  | 19.7 | 123.5 | 118.3 | 123.5 | 110.0 | 107.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Magister's Leggings (16687) | 37.2 |  |  | 2.7 | 39.9 | 122.5 | 39.9 | 32.3 | 31.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Feralheart Kilt (226779) | 63.9 |  |  | 13.1 | 77.0 | 74.4 | 77.0 | 63.0 | 60.6 | set partner |  |
| 57 | Feralheart Pants (226787) | 62.4 |  |  | 13.1 | 75.5 | 72.9 | 75.5 | 61.2 | 58.8 | set partner |  |
| 93 | Dreadmist Leggings (16699) | 40.7 |  |  | 2.7 | 43.4 | 40.9 | 43.4 | 35.5 | 34.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Devout Skirt (16694) | 36.2 |  |  | 2.7 | 38.9 | 36.9 | 38.9 | 31.4 | 30.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (32 of 1087 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drudge Boots (21532) | 150.9 |  |  |  | 150.9 | 143.2 | 150.9 | 139.2 | 138.3 | top, current |  |
| 2 | Feralheart Treads (226803) | 129.2 |  |  | 13.1 | 142.3 | 135.4 | 142.3 | 129.0 | 127.0 | top, guide |  |
| 3 | Feralheart Walkers (226794) | 118.4 |  |  | 13.1 | 131.5 | 125.4 | 131.5 | 122.0 | 121.0 | top |  |
| 4 | Shadowcraft Boots (16711) | 86.8 |  |  | 18.2 | 105.0 | 129.4 | 105.0 | 98.8 | 98.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Kayser's Boots of Precision (22231) | 31.6 |  |  |  | 31.6 | 123.7 | 31.6 | 25.4 | 24.4 | top |  |
| 6 | Highlander's Leather Boots (20052) | 108.0 |  |  | 13.2 | 121.2 | 115.6 | 121.2 | 110.5 | 109.3 | top |  |
| 7 | Boots of Ferocity (22472) | 120.2 |  |  |  | 120.2 | 115.3 | 120.2 | 109.1 | 106.7 | top, guide |  |
| 8 | Dunestalker's Boots (20715) | 119.0 |  |  |  | 119.0 | 113.3 | 119.0 | 111.9 | 111.7 | top |  |
| 9 | Dawn Treaders (19052) | 115.8 |  |  |  | 115.8 | 109.5 | 115.8 | 107.0 | 106.4 | top |  |
| 10 | Pads of the Dread Wolf (13210) | 114.9 |  |  |  | 114.9 | 108.8 | 114.9 | 103.9 | 102.1 | top |  |
| 11 | Supreme Shoes of the Tiger (15435, suffix 708) | 112.5 |  |  |  | 112.5 | 107.6 | 112.5 | 106.8 | 106.4 | top |  |
| 12 | Adventurer's Boots of the Tiger (10257, suffix 705) | 106.3 |  |  |  | 106.3 | 101.7 | 106.3 | 100.5 | 100.0 | top |  |
| 13 | Apprentice's Protective Treads (280078) | 105.9 |  |  |  | 105.9 | 99.1 | 105.9 | 99.1 | 98.1 | top |  |
| 14 | Shadefiend Boots (11675) | 105.9 |  |  |  | 105.9 | 100.4 | 105.9 | 97.7 | 96.9 | top |  |
| 15 | Mighty Boots of the Tiger (10146, suffix 705) | 105.8 |  |  |  | 105.8 | 101.2 | 105.8 | 100.1 | 99.6 | top |  |
| 16 | Grand Boots of the Tiger (15189, suffix 705) | 105.5 |  |  |  | 105.5 | 100.9 | 105.5 | 99.9 | 99.5 | top |  |
| 17 | Nightshade Boots of the Tiger (10222, suffix 705) | 105.2 |  |  |  | 105.2 | 100.6 | 105.2 | 99.7 | 99.3 | top |  |
| 18 | Cadaverous Walkers (14641) | 98.1 |  |  | 6.9 | 105.1 | 99.6 | 105.1 | 92.1 | 90.1 | top, guide |  |
| 19 | Peerless Boots of the Tiger (15426, suffix 705) | 104.7 |  |  |  | 104.7 | 100.1 | 104.7 | 99.3 | 98.9 | top |  |
| 20 | Swiftwalker Boots (12553) | 104.2 |  |  |  | 104.2 | 99.4 | 104.2 | 98.2 | 98.3 | top |  |
| 21 | Highlander's Lizardhide Boots (20053) | 99.5 |  |  | 3.2 | 102.7 | 97.5 | 102.7 | 91.3 | 89.8 | top |  |
| 22 | Wanderer's Boots of the Tiger (10106, suffix 702) | 98.0 |  |  |  | 98.0 | 93.7 | 98.0 | 92.6 | 92.2 | top |  |
| 23 | Praetorian Boots of the Tiger (15181, suffix 702) | 97.7 |  |  |  | 97.7 | 93.4 | 97.7 | 92.4 | 92.0 | top |  |
| 24 | Defias Enforcer's Prowlers (287021) | 94.0 |  |  |  | 94.0 | 88.8 | 94.0 | 83.6 | 81.9 | unvalued: set not in the sim |  |
| 37 | Ash Covered Boots (18716) | 83.1 |  |  |  | 83.1 | 80.3 | 83.1 | 74.3 | 77.0 | guide |  |
| 47 | Feralheart Galoshes (226774) | 52.1 |  |  | 13.1 | 65.2 | 63.0 | 65.2 | 54.0 | 52.1 | set partner |  |
| 49 | Wildheart Boots (16715) | 43.0 |  |  | 19.7 | 62.7 | 61.1 | 62.7 | 52.5 | 50.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Feralheart Sandals (226781) | 48.1 |  |  | 13.1 | 61.2 | 59.3 | 61.2 | 50.0 | 48.1 | set partner |  |
| 73 | Dreadmist Sandals (16704) | 37.6 |  |  | 2.7 | 40.3 | 37.7 | 40.3 | 33.3 | 32.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Devout Sandals (16691) | 26.9 |  |  | 2.7 | 29.6 | 28.1 | 29.6 | 23.9 | 23.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Magister's Boots (16682) | 25.9 |  |  | 2.7 | 28.6 | 27.3 | 28.6 | 23.3 | 22.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Stormcloth Boots (10039) | 25.6 |  |  |  | 25.6 | 24.1 | 25.6 | 20.7 | 20.0 | unvalued: set not in the sim |  |

## finger (37 of 960 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 75.5 |  |  |  | 75.5 | 162.8 | 75.5 | 75.2 | 74.8 | top, current | yes |
| 2 | Blackstone Ring (17713) | 42.4 |  |  |  | 42.4 | 133.5 | 42.4 | 41.3 | 41.3 | top |  |
| 3 | Cutthroat's Signet (272408) | 41.2 |  |  |  | 41.2 | 132.4 | 41.2 | 42.4 | 43.6 | top, guide |  |
| 4 | Venomvessel Ring (280015) | 14.4 |  |  |  | 14.4 | 116.2 | 14.4 | 12.5 | 12.5 | top |  |
| 5 | Tarnished Elven Ring (18500) | 23.1 |  |  |  | 23.1 | 115.9 | 23.1 | 24.8 | 25.7 | top |  |
| 6 | Rune Band of Wizardry (22339) | 12.9 |  |  |  | 12.9 | 105.7 | 12.9 | 11.7 | 11.7 | top |  |
| 7 | Channeler's Ring (272406) | 4.0 |  |  |  | 4.0 | 97.7 | 4.0 | 4.0 | 4.0 | top |  |
| 8 | Signet of the Soulless Rider (284102) | 53.8 |  |  |  | 53.8 | 97.6 | 53.8 | 53.7 | 53.7 | top, current: set not in the sim |  |
| 9 | Ring of Demonic Guile (18314) | 1.5 |  |  |  | 1.5 | 95.4 | 1.5 | 1.5 | 1.5 | top |  |
| 10 | Protector's Band (19514) | 78.9 |  |  |  | 78.9 | 73.8 | 78.9 | 79.7 | 80.7 | top | yes |
| 11 | Myrmidon's Signet (2246) | 77.0 |  |  |  | 77.0 | 71.4 | 77.0 | 75.7 | 76.3 | top |  |
| 12 | Magni's Will (12548) | 74.6 |  |  |  | 74.6 | 68.1 | 74.6 | 74.7 | 74.4 | top |  |
| 13 | Engraved Band (260219) | 72.4 |  |  |  | 72.4 | 67.3 | 72.4 | 73.0 | 72.9 | top |  |
| 14 | Painweaver Band (13098) | 69.5 |  |  |  | 69.5 | 63.3 | 69.5 | 69.5 | 69.2 | top |  |
| 15 | Opal Ring of the Tiger (11980, suffix 699) | 65.7 |  |  |  | 65.7 | 61.9 | 65.7 | 67.7 | 68.7 | top |  |
| 16 | Band of the Ogre King (18522) | 68.6 |  |  |  | 68.6 | 63.6 | 68.6 | 66.5 | 66.5 | top |  |
| 17 | Queen Guard's Royal Seal (284282) | 66.2 |  |  |  | 66.2 | 62.0 | 66.2 | 66.8 | 67.5 | top |  |
| 18 | Prismatic Band of the Tiger (12017, suffix 698) | 63.5 |  |  |  | 63.5 | 59.8 | 63.5 | 65.4 | 66.3 | top |  |
| 19 | Protector's Band (19516) | 64.6 |  |  |  | 64.6 | 60.5 | 64.6 | 65.3 | 66.1 | top |  |
| 20 | Drakeclaw Band of the Tiger (10795, suffix 695) | 63.3 |  |  |  | 63.3 | 60.6 | 63.3 | 63.8 | 63.7 | top |  |
| 21 | Magma Forged Band (22255) | 60.9 |  |  |  | 60.9 | 56.9 | 60.9 | 62.0 | 63.1 | top |  |
| 22 | Peridot Circle of the Tiger (11979, suffix 696) | 59.7 |  |  |  | 59.7 | 56.3 | 59.7 | 61.6 | 62.5 | top |  |
| 23 | Vermilion Band of the Tiger (11992, suffix 696) | 59.7 |  |  |  | 59.7 | 56.3 | 59.7 | 61.6 | 62.5 | top |  |
| 24 | Granite Ring of the Tiger (12005, suffix 696) | 59.7 |  |  |  | 59.7 | 56.3 | 59.7 | 61.6 | 62.5 | top |  |
| 25 | Jungle Ring of the Tiger (12016, suffix 696) | 59.7 |  |  |  | 59.7 | 56.3 | 59.7 | 61.6 | 62.5 | top |  |
| 26 | Obsidian Band of Strength (12004, suffix 307) | 57.1 |  |  |  | 57.1 | 53.6 | 57.1 | 57.0 | 57.0 | top |  |
| 28 | Jasper Link of the Tiger (11978, suffix 693) | 53.7 |  |  |  | 53.7 | 50.6 | 53.7 | 55.4 | 56.2 | top |  |
| 31 | Marble Circle of the Tiger (12002, suffix 693) | 53.7 |  |  |  | 53.7 | 50.6 | 53.7 | 55.4 | 56.2 | top |  |
| 34 | Ring of Awareness (272409) | 55.2 |  |  |  | 55.2 | 53.3 | 55.2 | 50.9 | 48.9 | top, guide |  |
| 35 | Ezra's Seal of Authenticity (276396) | 54.8 |  |  |  | 54.8 | 51.6 | 54.8 | 52.3 | 53.6 | top |  |
| 40 | Band of Flesh (13373) | 50.9 |  |  |  | 50.9 | 46.9 | 50.9 | 48.1 | 48.1 | guide |  |
| 41 | Band of the Steadfast Hero (22331) | 50.9 |  |  |  | 50.9 | 48.6 | 50.9 | 46.8 | 45.3 | guide |  |
| 46 | Ouroboros Ring (260216) | 48.9 |  |  |  | 48.9 | 45.1 | 48.9 | 44.6 | 44.0 | guide |  |
| 62 | Naglering (11669) | 23.2 | 8.1 |  |  | 31.3 | 30.4 | 31.3 | 26.9 | 25.4 | guide |  |
| 67 | Ring of Demonic Potency (18315) | 21.9 |  |  |  | 21.9 | 21.5 | 21.9 | 18.2 | 16.7 | guide |  |
| 68 | Ring of Protection (15855) | 21.0 |  |  |  | 21.0 | 19.2 | 21.0 | 16.3 | 15.4 | guide |  |
| 123 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (66 of 109 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 280.0 |  |  | 280.0 | 280.0 | 280.0 | 280.0 | 280.0 | top, current |  |
| 2 | Adaptive Combat Assistant (272437) | 178.0 | 27.4 |  |  | 205.4 | 220.3 | 205.4 | 204.4 | 203.8 | top, current |  |
| 3 | Blackhand's Breadth (13965) | 38.5 | 112.3 |  |  | 150.8 | 147.1 | 150.8 | 152.2 | 152.0 | top |  |
| 4 | Everlook Delivery Bot (274760) | 0.0 | 145.1 |  |  | 145.1 | 145.1 | 145.1 | 145.1 | 145.1 | top |  |
| 5 | Everlook Pathcarver (274759) | 0.0 | 129.0 |  |  | 129.0 | 129.2 | 129.0 | 129.0 | 129.0 | top |  |
| 6 | Heart of Wyrmthalak (22321) | 5.9 | 99.0 |  |  | 104.9 | 104.0 | 104.9 | 104.1 | 103.7 | top, guide |  |
| 7 | Smolderweb's Eye (13213) | 1.4 |  |  |  | 1.4 | 95.4 | 1.4 | 1.3 | 1.2 | top |  |
| 8 | Cleansed Vilebranch Medallion (270275) | 24.8 |  |  |  | 24.8 | 89.1 | 24.8 | 24.6 | 24.6 | top, guide |  |
| 9 | Smokey's Lighter (13171) | 0.0 | 87.4 |  |  | 87.4 | 87.4 | 87.4 | 87.4 | 87.4 | top |  |
| 10 | Darkmoon Card: Maelstrom (19289) | 0.0 | 83.5 |  |  | 83.5 | 83.5 | 83.5 | 83.5 | 83.5 | top, guide |  |
| 11 | Behemoth Bones (280065) | 57.7 |  |  |  | 57.7 | 54.2 | 57.7 | 57.7 | 57.7 | top |  |
| 12 | Counterattack Lodestone (18537) | 50.9 |  |  |  | 50.9 | 47.9 | 50.9 | 50.9 | 50.9 | top |  |
| 13 | Cannonball Runner (13382) | 0.7 |  |  |  | 0.7 | 47.7 | 0.7 | 0.6 | 0.6 | top, guide: unmodelled use |  |
| 14 | Lucky Shovelnose Tuft (280060) | 41.7 |  |  |  | 41.7 | 39.2 | 41.7 | 41.6 | 41.7 | top |  |
| 15 | Hand of Justice (11815) | 20.4 | 20.8 |  |  | 41.2 | 40.0 | 41.2 | 41.2 | 41.2 | top, guide |  |
| 16 | Vigilance Charm (18370) | 38.0 |  |  |  | 38.0 | 35.7 | 38.0 | 38.0 | 38.0 | top, guide |  |
| 17 | Thaelemaches' Talisman (276337) | 33.3 |  |  |  | 33.3 | 31.0 | 33.3 | 32.9 | 32.7 | top |  |
| 18 | Golden Banana (270226) | 0.0 | 29.2 |  |  | 29.2 | 29.2 | 29.2 | 29.2 | 29.2 | top |  |
| 19 | Scalding Flamehoof (280074) | 28.6 |  |  |  | 28.6 | 26.7 | 28.6 | 28.8 | 29.1 | top |  |
| 20 | Winds of Tanaris (286556) | 27.2 |  |  |  | 27.2 | 25.6 | 27.2 | 27.1 | 27.2 | top |  |
| 21 | Second Wind (11819) | 1.2 | 23.9 |  |  | 25.2 | 25.1 | 25.2 | 25.2 | 25.2 | top |  |
| 22 | Flamebreak Talisman (280071) | 7.7 | 17.0 |  |  | 24.7 | 23.5 | 24.7 | 23.7 | 23.2 | top |  |
| 23 | Darkmoon Card: Heroism (19287) | 0.0 | 24.0 |  |  | 24.0 | 24.0 | 24.0 | 24.0 | 24.0 | top |  |
| 24 | Bolt's Charged Eyeball (280032) | 0.0 | 23.1 |  |  | 23.1 | 23.1 | 23.1 | 23.1 | 23.1 | guide |  |
| 26 | Defender's Grip Stabilizer (272440) | 18.8 |  |  |  | 18.8 | 20.6 | 18.8 | 14.8 | 12.0 | guide |  |
| 27 | Mark of the Chosen (17774) | 0.0 | 19.2 |  |  | 19.2 | 19.2 | 19.2 | 19.2 | 19.2 | guide |  |
| 28 | Stormpike Insignia Rank 6 (17904) | 8.5 |  |  |  | 8.5 | 8.9 | 8.5 | 9.7 | 17.7 | unvalued: unmodelled use |  |
| 29 | Talisman of Arathor (20071) | 14.1 |  |  |  | 14.1 | 12.5 | 14.1 | 12.3 | 12.2 | unvalued: unmodelled use |  |
| 33 | The Lion Horn of Stormwind (14557) | 11.6 |  |  |  | 11.6 | 12.7 | 11.6 | 9.1 | 7.4 | guide |  |
| 35 | Talisman of Arathor (21117) | 11.8 |  |  |  | 11.8 | 10.4 | 11.8 | 10.2 | 10.2 | unvalued: unmodelled use |  |
| 39 | Force of Will (11810) | 5.8 | 2.8 |  |  | 8.6 | 9.1 | 8.6 | 7.4 | 6.5 | guide |  |
| 41 | Mark of Tyranny (13966) | 4.2 |  |  |  | 4.2 | 4.5 | 4.2 | 4.9 | 8.8 | guide |  |
| 42 | Stormpike Insignia Rank 3 (17901) | 4.2 |  |  |  | 4.2 | 4.5 | 4.2 | 4.9 | 8.8 | unvalued: unmodelled use |  |
| 43 | Stormpike Insignia Rank 4 (17902) | 4.2 |  |  |  | 4.2 | 4.5 | 4.2 | 4.9 | 8.8 | unvalued: unmodelled use |  |
| 44 | Stormpike Insignia Rank 5 (17903) | 4.2 |  |  |  | 4.2 | 4.5 | 4.2 | 4.9 | 8.8 | unvalued: unmodelled use |  |
| 45 | Arena Grand Master (19024) | 4.2 |  |  |  | 4.2 | 4.5 | 4.2 | 4.9 | 8.8 | unvalued: unmodelled use |  |
| 46 | Hyper-Radiant Flame Reflector (18638) | 8.1 |  |  |  | 8.1 | 6.9 | 8.1 | 7.1 | 6.6 | unvalued: unmodelled use |  |
| 57 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.1 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 65 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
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
| 84 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 94 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 102 | Thunderbrew's Boot Flask (744) | -0.1 |  |  |  | -0.1 | -0.1 | -0.1 | -0.1 | -0.1 | unvalued: unmodelled use |  |
| 103 | Ankh of Life (1713) | -0.2 |  |  |  | -0.2 | -0.2 | -0.2 | -0.2 | -0.2 | unvalued: unmodelled use |  |

## mainhand (46 of 866 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Unstoppable Force (19323) | 165.5 |  |  |  | 165.5 | 151.5 | 165.5 | 165.6 | 165.0 | top, top two-hand, current: unmodelled chance on hit |  |
| 2 | Hammer of Thundering Hooves (280018) | 149.8 |  | -66.7 |  | 83.2 | 71.5 | 83.2 | 81.8 | 81.5 | top, top two-hand |  |
| 3 | Crystal Spiked Maul (20696) | 137.9 |  | -64.5 |  | 73.4 | 62.2 | 73.4 | 76.1 | 75.6 | top, top two-hand |  |
| 4 | Pylon Poker (287046) | 96.3 |  | -113.8 |  | -17.6 | 70.6 | -17.6 | -17.8 | -17.8 | top, top two-hand |  |
| 5 | Bonecrusher (18420) | 137.4 |  | -71.6 |  | 65.8 | 56.1 | 65.8 | 67.1 | 66.9 | top, top two-hand |  |
| 6 | Slavedriver's Cane (13372) | 124.4 |  | -129.9 |  | -5.4 | -13.8 | -5.4 | -7.4 | -7.4 | top, top two-hand |  |
| 7 | Fist of Omokk (13167) | 124.4 |  | -131.0 |  | -6.5 | -14.9 | -6.5 | -8.5 | -8.5 | top, top two-hand |  |
| 8 | Enchanted Battlehammer (12776) | 2.8 |  | -201.7 |  | -198.9 | -11.0 | -198.9 | -199.1 | -199.2 | top, top two-hand |  |
| 9 | Impervious Giant (11921) | 82.4 |  | -180.7 |  | -98.2 | -12.5 | -98.2 | -99.7 | -100.4 | top, top two-hand, guide |  |
| 10 | Shimmering Platinum Warhammer (15418) | 0.0 | 55.1 | -70.2 |  | -15.1 | -15.1 | -15.1 | -15.1 | -15.1 | top, top two-hand |  |
| 11 | Hammer of the Titans (12796) | 57.1 |  | -74.8 |  | -17.7 | -21.2 | -17.7 | -17.8 | -17.8 | top, top two-hand, unvalued: unmodelled chance on hit |  |
| 12 | Seeping Willow (12969) | 0.0 | 36.8 | -69.8 |  | -33.0 | -33.0 | -33.0 | -33.0 | -33.0 | top, top two-hand |  |
| 13 | Unyielding Maul (18531) | 50.2 |  | -89.4 |  | -39.2 | -40.6 | -39.2 | -50.2 | -54.0 | top, guide |  |
| 14 | Lorekeeper's Staff (19570) | 24.8 |  | -66.2 |  | -41.3 | -44.3 | -41.3 | -44.5 | -44.6 | top |  |
| 15 | Scarlet Bonebreaker (276403) | 64.3 |  | -126.9 |  | -62.6 | -68.1 | -62.6 | -66.3 | -66.3 | top |  |
| 16 | Brutehammer of the Tiger (15267, suffix 720) | 107.5 |  | -176.2 |  | -68.7 | -74.9 | -68.7 | -65.4 | -63.8 | top |  |
| 17 | Staff of Hale Magefire (13000) | 0.3 |  | -89.4 |  | -89.1 | -89.3 | -89.1 | -88.9 | -88.9 | top |  |
| 18 | Twig of the World Tree (13047) | 77.8 |  | -168.6 |  | -90.8 | -96.9 | -90.8 | -94.1 | -94.2 | top |  |
| 19 | Taran Icebreaker (2915) | 16.5 | 35.6 | -147.8 |  | -95.6 | -97.5 | -95.6 | -97.8 | -97.8 | top |  |
| 20 | Greenhammer (279261) | 32.9 |  | -221.9 |  | -189.0 | -97.6 | -189.0 | -189.5 | -188.9 | top one-hand, top, guide |  |
| 21 | Lavastone Hammer (22208) | 71.2 |  | -168.9 |  | -97.7 | -103.1 | -97.7 | -99.8 | -99.8 | top |  |
| 22 | Fierce Mauler of the Tiger (15266, suffix 720) | 107.5 |  | -213.2 |  | -105.8 | -111.9 | -105.8 | -102.4 | -100.8 | top |  |
| 23 | Malown's Slam (13393) | 0.0 |  | -111.7 |  | -111.7 | -111.7 | -111.7 | -111.7 | -111.7 | unvalued: unmodelled chance on hit |  |
| 30 | Manual Crowd Pummeler (9449) | 71.7 | 431.6 | -659.7 |  | -156.4 | -160.7 | -156.4 | -155.5 | -155.1 | guide |  |
| 33 | Ironfoe (11684) | 0.0 | 147.9 | -313.6 |  | -165.6 | -165.6 | -165.6 | -165.6 | -165.6 | top one-hand |  |
| 36 | Enchanted Azsharite Felbane Staff (10698) | 67.9 |  | -241.7 |  | -173.8 | -177.9 | -173.8 | -173.9 | -173.9 | unvalued: unmodelled use |  |
| 39 | Dark Iron Pulverizer (11608) | 0.0 |  | -221.7 |  | -221.7 | -221.7 | -221.7 | -221.7 | -221.7 | unvalued: unmodelled chance on hit |  |
| 44 | Princess Theradras' Scepter (17766) | 0.0 |  | -244.4 |  | -244.4 | -244.4 | -244.4 | -244.4 | -244.4 | unvalued: unmodelled chance on hit |  |
| 48 | Felstriker (12590) | 0.0 | 73.4 | -340.9 |  | -267.5 | -267.5 | -267.5 | -267.5 | -267.5 | top one-hand |  |
| 50 | The Judge's Gavel (12528) | 0.0 |  | -279.1 |  | -279.1 | -279.1 | -279.1 | -279.1 | -279.1 | unvalued: unmodelled chance on hit |  |
| 51 | Stormstrike Hammer (19104) | 57.1 |  | -339.0 |  | -282.0 | -285.4 | -282.0 | -282.0 | -282.0 | top one-hand |  |
| 57 | Alcor's Sunrazor (14555) | 4.5 | 24.2 | -345.7 |  | -317.0 | -317.7 | -317.0 | -317.6 | -317.9 | top one-hand |  |
| 59 | Bagh Nakh (250618) | 34.1 |  | -360.4 |  | -326.3 | -328.5 | -326.3 | -324.6 | -323.5 | top one-hand |  |
| 60 | Mass of McGowan (13006) | 49.8 |  | -375.8 |  | -326.0 | -329.7 | -326.0 | -327.6 | -327.6 | top one-hand |  |
| 62 | Guerrilla's Jagged Mace (271936) | 32.3 |  | -362.2 |  | -329.9 | -332.7 | -329.9 | -331.9 | -332.0 | top one-hand |  |
| 64 | The Jaw Breaker (22322) | 48.7 |  | -388.2 |  | -339.6 | -343.9 | -339.6 | -338.2 | -338.4 | top one-hand |  |
| 65 | Timeworn Mace (18376) | 43.0 |  | -382.9 |  | -339.9 | -343.2 | -339.9 | -342.7 | -343.0 | top one-hand |  |
| 66 | Bloody Claws of Attack (280068) | 32.8 |  | -375.6 |  | -342.8 | -345.5 | -342.8 | -342.1 | -342.2 | top one-hand |  |
| 96 | Hurd Smasher (13198) | 0.0 |  | -410.5 |  | -410.5 | -410.5 | -410.5 | -410.5 | -410.5 | unvalued: unmodelled chance on hit |  |
| 118 | Serenity (12781) | 0.0 |  | -454.2 |  | -454.2 | -454.2 | -454.2 | -454.2 | -454.2 | unvalued: unmodelled chance on hit |  |
| 119 | Spire of the Stoneshaper (12532) | 39.9 |  | -496.8 |  | -457.0 | -460.9 | -457.0 | -459.9 | -459.7 | unvalued: unmodelled use |  |
| 137 | Fist of the Damned (10804) | 2.9 |  | -497.8 |  | -494.9 | -494.6 | -494.9 | -495.5 | -495.9 | unvalued: unmodelled chance on hit |  |
| 138 | Fist of Stone (17733) | 12.9 |  | -508.5 |  | -495.6 | -497.1 | -495.6 | -497.3 | -497.3 | unvalued: unmodelled chance on hit |  |
| 142 | Fist of Stone (17943) | 2.8 |  | -509.1 |  | -506.4 | -506.5 | -506.4 | -507.2 | -507.5 | unvalued: unmodelled chance on hit |  |
| 156 | Enchanted Azsharite Felbane Dagger (10697) | 30.6 |  | -576.3 |  | -545.7 | -547.5 | -545.7 | -545.7 | -545.7 | unvalued: unmodelled use |  |
| 158 | Julie's Dagger (6660) | 0.0 |  | -555.6 |  | -555.6 | -555.6 | -555.6 | -555.6 | -555.6 | unvalued: unmodelled chance on hit |  |

## offhand (26 of 723 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skull of Burning Shadows (13524) | 5.9 |  |  |  | 5.9 | 99.2 | 5.9 | 5.2 | 4.9 | top |  |
| 2 | Scepter of Interminable Focus (22329) | 39.3 |  |  |  | 39.3 | 82.4 | 39.3 | 40.7 | 40.4 | top |  |
| 3 | Cloud Stone (17737) | 1.3 |  |  |  | 1.3 | 76.4 | 1.3 | 1.3 | 1.3 | top |  |
| 4 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 65.7 |  |  |  | 65.7 | 61.9 | 65.7 | 67.7 | 68.7 | top |  |
| 5 | Master's Rod of the Tiger (15942, suffix 699) | 65.7 |  |  |  | 65.7 | 61.9 | 65.7 | 67.7 | 68.7 | top |  |
| 6 | Eternal Rod of the Tiger (15989, suffix 699) | 65.7 |  |  |  | 65.7 | 61.9 | 65.7 | 67.7 | 68.7 | top |  |
| 7 | Elegant Scepter of the Tiger (15940, suffix 696) | 59.7 |  |  |  | 59.7 | 56.3 | 59.7 | 61.6 | 62.5 | top |  |
| 8 | Bonecaster's Star of the Tiger (15986, suffix 696) | 59.7 |  |  |  | 59.7 | 56.3 | 59.7 | 61.6 | 62.5 | top |  |
| 9 | Astral Orb of the Tiger (15987, suffix 696) | 59.7 |  |  |  | 59.7 | 56.3 | 59.7 | 61.6 | 62.5 | top |  |
| 10 | Resplendent Orb of the Tiger (15988, suffix 696) | 59.7 |  |  |  | 59.7 | 56.3 | 59.7 | 61.6 | 62.5 | top |  |
| 11 | Tome of Knowledge (13385) | 57.4 |  |  |  | 57.4 | 53.5 | 57.4 | 57.7 | 58.4 | top |  |
| 12 | Abjurer's Crystal of the Tiger (9944, suffix 693) | 53.7 |  |  |  | 53.7 | 50.6 | 53.7 | 55.4 | 56.2 | top |  |
| 13 | Duskwoven Branch of the Tiger (15936, suffix 693) | 53.7 |  |  |  | 53.7 | 50.6 | 53.7 | 55.4 | 56.2 | top |  |
| 14 | Mystical Orb of the Tiger (15938, suffix 693) | 53.7 |  |  |  | 53.7 | 50.6 | 53.7 | 55.4 | 56.2 | top |  |
| 15 | Councillor's Scepter of the Tiger (15939, suffix 693) | 53.7 |  |  |  | 53.7 | 50.6 | 53.7 | 55.4 | 56.2 | top |  |
| 16 | Opulent Scepter of the Tiger (15984, suffix 693) | 53.7 |  |  |  | 53.7 | 50.6 | 53.7 | 55.4 | 56.2 | top |  |
| 17 | Arachnidian Branch of the Tiger (15985, suffix 693) | 53.7 |  |  |  | 53.7 | 50.6 | 53.7 | 55.4 | 56.2 | top |  |
| 18 | Gossamer Rod of the Tiger (7557, suffix 690) | 47.8 |  |  |  | 47.8 | 45.0 | 47.8 | 49.3 | 50.0 | top |  |
| 19 | Bloodwoven Rod of the Tiger (15982, suffix 690) | 47.8 |  |  |  | 47.8 | 45.0 | 47.8 | 49.3 | 50.0 | top |  |
| 20 | Gaea's Scepter of the Tiger (15983, suffix 690) | 47.8 |  |  |  | 47.8 | 45.0 | 47.8 | 49.3 | 50.0 | top |  |
| 21 | Drakestone of the Falcon (10796, suffix 441) | 21.9 |  |  |  | 21.9 | 20.7 | 21.9 | 23.9 | 24.7 | top |  |
| 22 | Obsidian Bauble (18316) | 23.2 |  |  |  | 23.2 | 21.0 | 23.2 | 24.0 | 23.9 | top |  |
| 23 | Insurgent's Manifesto (271932) | 22.2 |  |  |  | 22.2 | 19.7 | 22.2 | 19.6 | 19.6 | top |  |
| 33 | Furbolg Medicine Pouch (16768) | 11.8 |  |  |  | 11.8 | 10.4 | 11.8 | 10.2 | 10.2 | unvalued: unmodelled use |  |
| 38 | Book of the Dead (13353) | 9.7 |  |  |  | 9.7 | 8.4 | 9.7 | 8.5 | 8.5 | unvalued: unmodelled use |  |
| 70 | Lapidis Tankard of Tidesippe (4696) | -32.6 |  |  |  | -32.6 | -30.9 | -32.6 | -35.4 | -36.7 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Ursine Twins (279251) | 0.0 | 18.5 |  |  | 18.5 | 18.5 | 18.5 | 18.5 | 18.5 | top, current |  |
| 2 | Enraged Idol (272428) | 0.0 | 10.2 |  |  | 10.2 | 10.2 | 10.2 | 10.2 | 10.2 | top, guide |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

