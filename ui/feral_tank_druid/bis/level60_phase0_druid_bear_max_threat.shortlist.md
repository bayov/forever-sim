# Shortlist: druid_bear_max_threat

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `50610bbf69a255c6e5ca`, in 1m46s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.5% (below 8% hit), Defense 315.0 (below 440 Defense).

Final set: hit 7.5% (below 8% hit), Defense 322.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 124.7876, Crit 46.6813, Hit 23.4162, Dodge 8.3020, Strength 4.0331, Agility 3.0446
- below 8% hit: Expertise 110.5087, Hit 82.2178, Crit 44.4631, Dodge 8.9754, Strength 3.8765, Agility 2.9103
- above 8% hit: Expertise 121.6240, Crit 46.4198, Dodge 8.5855, Strength 4.0700, Agility 3.0171, AttackPower 1.8171
- below 440 Defense: Expertise 123.2278, Crit 46.6253, Hit 23.0590, Dodge 5.4442, Strength 4.0280, Agility 3.0240
- above 440 Defense: Expertise 123.5519, Crit 47.0463, Hit 23.3580, Dodge 7.7091, Strength 4.0263, Agility 3.0048

## head (32 of 1231 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 145.5 |  |  |  | 145.5 | 261.9 | 101.7 | 132.7 | 130.1 | top, guide | yes |
| 2 | Scarlet Executioner's Guise (284086) | 167.6 |  |  |  | 167.6 | 252.1 | 135.6 | 157.0 | 154.8 | top |  |
| 3 | Feralheart Cap (226792) | 214.9 |  |  | 14.1 | 229.0 | 222.7 | 229.7 | 217.4 | 214.1 | top, current |  |
| 4 | Defias Enforcer's Mask (287019) | 224.5 |  |  |  | 224.5 | 209.1 | 222.6 | 213.7 | 210.8 | top, current: set not in the sim |  |
| 5 | Eye of Rend (12587) | 190.7 |  |  |  | 190.7 | 215.2 | 180.5 | 179.9 | 177.2 | top |  |
| 6 | Outlaw's Collar (279253) | 196.6 |  |  |  | 196.6 | 192.0 | 196.8 | 184.1 | 180.0 | top, guide |  |
| 7 | Feralheart Faceguard (226801) | 176.0 |  |  | 14.1 | 190.2 | 187.8 | 191.8 | 175.8 | 170.8 | top, guide |  |
| 8 | Warbear Helm (252485) | 177.2 |  |  |  | 177.2 | 174.1 | 178.8 | 165.4 | 160.8 | top, guide |  |
| 9 | Supreme Crown of the Tiger (15439, suffix 723) | 168.1 |  |  |  | 168.1 | 162.6 | 168.4 | 158.3 | 155.5 | top |  |
| 10 | Tattered Leather Hood (18698) | 104.6 |  |  |  | 104.6 | 163.3 | 83.3 | 94.3 | 90.9 | top, guide |  |
| 11 | Adventurer's Bandana of the Tiger (10261, suffix 720) | 160.6 |  |  |  | 160.6 | 155.3 | 160.8 | 150.9 | 148.1 | top |  |
| 12 | Mighty Helmet of the Tiger (10150, suffix 720) | 160.3 |  |  |  | 160.3 | 155.1 | 160.6 | 150.7 | 147.9 | top |  |
| 13 | Grand Crown of the Tiger (15193, suffix 720) | 160.3 |  |  |  | 160.3 | 155.1 | 160.6 | 150.7 | 147.9 | top |  |
| 14 | Nightshade Helmet of the Tiger (10226, suffix 720) | 159.8 |  |  |  | 159.8 | 154.6 | 160.1 | 150.4 | 147.6 | top |  |
| 15 | Ragefury Eyepatch (11735) | 158.3 |  |  |  | 158.3 | 153.4 | 158.4 | 148.6 | 146.5 | top |  |
| 16 | Blue Suede Hat (252482) | 154.6 |  |  |  | 154.6 | 150.1 | 155.1 | 145.1 | 142.0 | top |  |
| 17 | Shadowcraft Cap (16707) | 134.9 |  |  | 19.6 | 154.5 | 151.9 | 155.0 | 143.7 | 139.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Peerless Headband of the Tiger (15430, suffix 717) | 152.2 |  |  |  | 152.2 | 147.3 | 152.5 | 142.9 | 140.2 | top |  |
| 19 | Ghostshroud (11925) | 144.5 |  |  |  | 144.5 | 141.3 | 145.1 | 134.4 | 130.7 | top |  |
| 20 | Wanderer's Hat of the Tiger (10111, suffix 714) | 143.8 |  |  |  | 143.8 | 139.2 | 144.1 | 135.0 | 132.4 | top |  |
| 21 | Praetorian Coif of the Tiger (15185, suffix 714) | 143.8 |  |  |  | 143.8 | 139.2 | 144.1 | 135.0 | 132.4 | top |  |
| 22 | Jadefire Cap of the Tiger (15391, suffix 714) | 143.3 |  |  |  | 143.3 | 138.7 | 143.6 | 134.6 | 132.1 | top |  |
| 23 | Swashbuckler's Eyepatch of the Tiger (10187, suffix 714) | 143.1 |  |  |  | 143.1 | 138.4 | 143.3 | 134.4 | 131.9 | top |  |
| 31 | Feralheart Cowl (226773) | 103.1 |  |  | 14.1 | 117.3 | 115.1 | 117.8 | 106.1 | 103.3 | set partner |  |
| 32 | Feralheart Headdress (226786) | 99.8 |  |  | 14.1 | 113.9 | 112.1 | 114.4 | 102.7 | 99.8 | set partner |  |
| 37 | Bone Ring Helm (14539) | 102.9 |  |  |  | 102.9 | 103.0 | 104.1 | 90.5 | 86.1 | guide |  |
| 40 | Wildheart Cowl (16720) | 69.3 |  |  | 21.2 | 90.4 | 89.7 | 91.1 | 80.0 | 77.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Dreadmist Mask (16698) | 33.4 |  |  | 3.2 | 36.5 | 36.7 | 37.2 | 30.9 | 29.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Devout Crown (16693) | 30.1 |  |  | 3.2 | 33.3 | 33.5 | 33.8 | 27.7 | 26.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Magister's Crown (16686) | 29.6 |  |  | 3.2 | 32.8 | 32.7 | 33.2 | 27.1 | 25.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Twilight Cultist Cowl (20408) | 16.1 |  |  |  | 16.1 | 16.1 | 16.1 | 11.6 | 10.4 | unvalued: set not in the sim |  |
| 113 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (30 of 606 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Beads of Ogre Might (22150) | 71.6 |  |  |  | 71.6 | 129.0 | 50.2 | 71.0 | 71.0 | top, current | yes |
| 2 | Horn of Ve'han (275736) | 45.2 |  |  |  | 45.2 | 122.4 | 16.8 | 42.4 | 41.9 | top, guide |  |
| 3 | Star of Mystaria (12103) | 35.6 |  |  |  | 35.6 | 112.3 | 7.3 | 34.9 | 35.1 | top |  |
| 4 | Pendant of Celerity (22340) | 53.9 |  |  |  | 53.9 | 111.3 | 31.6 | 53.3 | 53.4 | top |  |
| 5 | Sentimental Locket (276740) | 51.6 |  |  |  | 51.6 | 109.4 | 29.9 | 51.3 | 51.5 | top |  |
| 6 | Amulet of the Darkmoon (19491) | 105.2 |  |  |  | 105.2 | 101.6 | 105.4 | 104.6 | 103.7 | top, current |  |
| 7 | Mark of Fordring (15411) | 93.5 |  |  |  | 93.5 | 89.5 | 93.7 | 93.4 | 93.8 | top |  |
| 8 | Everstaring Abomination Eye (284097) | 32.5 |  |  |  | 32.5 | 91.9 | 10.9 | 31.8 | 31.6 | top |  |
| 9 | Nacreous Shell Necklace (22403) | 31.1 |  |  |  | 31.1 | 90.0 | 9.4 | 30.5 | 30.6 | top |  |
| 10 | Prismatic Pendant of the Tiger (12048, suffix 698) | 74.8 |  |  |  | 74.8 | 71.7 | 74.9 | 74.5 | 74.3 | top |  |
| 11 | Artifact Seeker's Pendant (277202) | 70.5 |  |  |  | 70.5 | 68.7 | 71.1 | 70.0 | 69.2 | top |  |
| 12 | Vermilion Necklace of the Tiger (12027, suffix 696) | 70.8 |  |  |  | 70.8 | 67.9 | 70.9 | 70.5 | 70.3 | top |  |
| 13 | Granite Necklace of the Tiger (12036, suffix 696) | 70.8 |  |  |  | 70.8 | 67.9 | 70.9 | 70.5 | 70.3 | top |  |
| 14 | Jungle Necklace of the Tiger (12046, suffix 695) | 67.7 |  |  |  | 67.7 | 65.0 | 67.9 | 67.5 | 67.3 | top |  |
| 15 | Imperial Jewel (11933) | 63.2 |  |  |  | 63.2 | 61.4 | 64.1 | 63.0 | 62.6 | top |  |
| 16 | Selenium Chain of the Tiger (12025, suffix 693) | 63.7 |  |  |  | 63.7 | 61.1 | 63.8 | 63.5 | 63.3 | top |  |
| 17 | Quicksilver Pendant of the Tiger (12026, suffix 693) | 63.7 |  |  |  | 63.7 | 61.1 | 63.8 | 63.5 | 63.3 | top |  |
| 18 | Marble Necklace of the Tiger (12034, suffix 693) | 63.7 |  |  |  | 63.7 | 61.1 | 63.8 | 63.5 | 63.3 | top |  |
| 19 | Obsidian Pendant of the Tiger (12035, suffix 693) | 63.7 |  |  |  | 63.7 | 61.1 | 63.8 | 63.5 | 63.3 | top |  |
| 20 | Swamp Pendant of the Tiger (12045, suffix 693) | 63.7 |  |  |  | 63.7 | 61.1 | 63.8 | 63.5 | 63.3 | top |  |
| 21 | Will of the Martyr (17044) | 61.1 |  |  |  | 61.1 | 59.4 | 61.9 | 60.8 | 60.3 | top |  |
| 22 | Fire Opal Necklace of the Tiger (11946, suffix 692) | 60.7 |  |  |  | 60.7 | 58.2 | 60.8 | 60.4 | 60.3 | top |  |
| 23 | Emberfury Talisman (12929) | 57.5 |  |  |  | 57.5 | 55.5 | 57.7 | 57.2 | 55.8 | top |  |
| 24 | Vanadium Talisman of the Tiger (12024, suffix 690) | 56.6 |  |  |  | 56.6 | 54.3 | 56.7 | 56.4 | 56.2 | top |  |
| 25 | Arctic Pendant of the Tiger (12044, suffix 690) | 56.6 |  |  |  | 56.6 | 54.3 | 56.7 | 56.4 | 56.2 | top |  |
| 26 | Evil Eye Pendant (18381) | 56.4 |  |  |  | 56.4 | 54.8 | 55.9 | 53.3 | 52.3 | top, guide |  |
| 27 | Sentinel's Medallion (19538) | 52.7 |  |  |  | 52.7 | 51.2 | 52.6 | 52.2 | 51.5 | top |  |
| 35 | Talisman of Evasion (13177) | 41.9 |  |  |  | 41.9 | 41.8 | 41.8 | 36.4 | 37.9 | guide |  |
| 43 | Medallion of Grand Marshal Morris (13091) | 20.3 |  |  |  | 20.3 | 21.2 | 20.4 | 16.1 | 14.7 | guide |  |
| 65 | Lei of Lilies (1315) | 6.8 |  |  |  | 6.8 | 7.3 | 7.2 | 6.6 | 6.2 | unvalued: unmodelled use |  |

## shoulder (31 of 1092 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Truestrike Shoulders (12927) | 118.3 |  |  |  | 118.3 | 205.3 | 86.1 | 108.4 | 106.0 | top, current | yes |
| 2 | Highlander's Leather Shoulders (20059) | 165.5 |  |  | 15.4 | 181.0 | 177.6 | 181.8 | 167.9 | 163.6 | top |  |
| 3 | Theramore Pauldrons (271955) | 175.1 |  |  |  | 175.1 | 169.8 | 174.6 | 163.8 | 160.4 | top, current |  |
| 4 | Wyrmhide Spaulders (12082) | 85.5 |  |  |  | 85.5 | 172.9 | 52.8 | 77.0 | 75.3 | top |  |
| 5 | Death's Clutch (14503) | 125.8 |  |  |  | 125.8 | 158.5 | 113.1 | 115.7 | 112.9 | top |  |
| 6 | Feralheart Epaulets (226790) | 137.1 |  |  | 14.1 | 151.3 | 147.6 | 151.7 | 141.0 | 138.1 | top |  |
| 7 | Highlander's Lizardhide Shoulders (20060) | 147.9 |  |  | 1.7 | 149.6 | 146.9 | 150.7 | 136.5 | 132.4 | top |  |
| 8 | Feralheart Pauldrons (226798) | 131.0 |  |  | 14.1 | 145.1 | 143.5 | 146.1 | 132.0 | 127.8 | top, guide |  |
| 9 | Feralheart Spaulders (226778) | 71.5 |  |  | 14.1 | 85.6 | 144.5 | 64.2 | 75.3 | 72.7 | top |  |
| 10 | Shadowcraft Spaulders (16708) | 110.4 |  |  | 19.6 | 129.9 | 139.2 | 125.4 | 120.3 | 117.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Golden Mantle of the Dawn (19058) | 132.9 |  |  |  | 132.9 | 130.4 | 133.9 | 123.1 | 119.6 | top |  |
| 12 | Dark Warder's Pauldrons (22241) | 132.2 |  |  |  | 132.2 | 128.5 | 132.4 | 123.0 | 120.1 | top |  |
| 13 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 129.7 |  |  |  | 129.7 | 125.6 | 129.9 | 120.9 | 118.3 | top |  |
| 14 | Supreme Shoulders of the Tiger (15441, suffix 708) | 129.7 |  |  |  | 129.7 | 125.6 | 129.9 | 120.9 | 118.3 | top |  |
| 15 | Flamescarred Shoulders (18374) | 126.5 |  |  |  | 126.5 | 123.6 | 127.2 | 116.6 | 111.3 | top |  |
| 16 | Mighty Spaulders of the Tiger (10153, suffix 705) | 122.4 |  |  |  | 122.4 | 118.6 | 122.6 | 113.6 | 111.1 | top |  |
| 17 | Nightshade Spaulders of the Tiger (10228, suffix 705) | 121.3 |  |  |  | 121.3 | 117.6 | 121.6 | 112.9 | 110.5 | top |  |
| 18 | Grand Shoulders of the Tiger (15693, suffix 705) | 121.1 |  |  |  | 121.1 | 117.3 | 121.3 | 112.7 | 110.3 | top |  |
| 19 | Peerless Shoulders of the Tiger (15432, suffix 705) | 120.8 |  |  |  | 120.8 | 117.1 | 121.0 | 112.5 | 110.1 | top |  |
| 20 | Wildhammer Soldier's Spaulders (284105) | 114.2 |  |  |  | 114.2 | 110.7 | 114.5 | 106.1 | 103.8 | top |  |
| 21 | Wanderer's Shoulders of the Tiger (10113, suffix 702) | 113.2 |  |  |  | 113.2 | 109.8 | 113.4 | 105.1 | 102.8 | top |  |
| 22 | Defias Enforcer's Shoulderpads (276741) | 112.2 |  |  |  | 112.2 | 109.8 | 113.1 | 103.8 | 101.2 | top, unvalued: set not in the sim |  |
| 23 | Clouddrift Mantle (11874) | 112.7 |  |  |  | 112.7 | 109.3 | 112.9 | 104.7 | 102.4 | top |  |
| 29 | Stormshroud Shoulders (15058) | 95.6 |  |  | 8.1 | 103.7 | 102.8 | 104.3 | 91.7 | 91.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 33 | Atal'ai Spaulders of the Bear (10783, suffix 1215) | 95.5 |  |  |  | 95.5 | 94.3 | 96.6 | 85.8 | 82.8 | guide |  |
| 47 | Wildheart Spaulders (16718) | 41.4 |  |  | 21.2 | 62.6 | 62.7 | 63.0 | 53.1 | 50.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Feralheart Mantle (226785) | 45.5 |  |  | 14.1 | 59.6 | 59.9 | 60.2 | 49.6 | 46.7 | set partner |  |
| 78 | Dreadmist Mantle (16701) | 29.9 |  |  | 3.2 | 33.0 | 33.3 | 33.6 | 28.0 | 26.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Magister's Mantle (16689) | 23.8 |  |  | 3.2 | 27.0 | 26.8 | 27.3 | 22.0 | 20.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Devout Mantle (16695) | 21.2 |  |  | 3.2 | 24.3 | 24.2 | 24.5 | 19.4 | 18.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Twilight Cultist Mantle (20406) | 14.8 |  |  |  | 14.8 | 14.8 | 14.8 | 10.7 | 9.6 | unvalued: set not in the sim |  |

## back (29 of 1458 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 91.2 |  |  |  | 91.2 | 148.4 | 70.0 | 87.4 | 86.4 | top, current | yes |
| 2 | Stalwart Cloak (272415) | 50.1 |  |  |  | 50.1 | 109.8 | 28.7 | 44.8 | 43.3 | top, guide |  |
| 3 | Cloak of Flames (3475) | 39.8 |  |  |  | 39.8 | 98.5 | 17.9 | 35.8 | 33.6 | top |  |
| 4 | Arcanoweave Cloak (272411) | 39.8 |  |  |  | 39.8 | 98.2 | 17.9 | 36.1 | 35.6 | top |  |
| 5 | Cloak of the Honor Guard (20073) | 96.9 |  |  |  | 96.9 | 94.4 | 97.8 | 93.0 | 91.5 | top |  |
| 6 | Cape of the Black Baron (13340) | 93.2 |  |  |  | 93.2 | 89.8 | 93.1 | 89.6 | 88.5 | top, current |  |
| 7 | Shroud of Domination (22337) | 85.7 |  |  |  | 85.7 | 83.4 | 86.6 | 82.2 | 81.0 | top |  |
| 8 | Master's Cloak of the Tiger (10249, suffix 696) | 80.7 |  |  |  | 80.7 | 77.8 | 80.8 | 77.7 | 76.8 | top |  |
| 9 | Adventurer's Cape of the Tiger (10258, suffix 696) | 80.7 |  |  |  | 80.7 | 77.8 | 80.8 | 77.7 | 76.8 | top |  |
| 10 | Masterwork Cape of the Tiger (10267, suffix 696) | 80.7 |  |  |  | 80.7 | 77.8 | 80.8 | 77.7 | 76.8 | top |  |
| 11 | Supreme Cape of the Tiger (15437, suffix 696) | 80.7 |  |  |  | 80.7 | 77.8 | 80.8 | 77.7 | 76.8 | top |  |
| 12 | Pale Moon Cloak (18734) | 63.0 |  |  |  | 63.0 | 79.8 | 57.2 | 59.5 | 58.2 | top |  |
| 13 | Windserpent Scaled Cloak (284866) | 50.6 |  |  |  | 50.6 | 78.6 | 39.3 | 47.9 | 47.2 | top |  |
| 14 | Shifting Cloak (18511) | 77.9 |  |  |  | 77.9 | 76.7 | 78.1 | 71.2 | 71.9 | top |  |
| 15 | Stoneskin Gargoyle Cape (13397) | 76.8 |  |  |  | 76.8 | 75.5 | 77.5 | 72.4 | 70.6 | top, guide |  |
| 16 | Blackveil Cape (11626) | 76.5 |  |  |  | 76.5 | 73.6 | 76.3 | 73.5 | 72.5 | top |  |
| 17 | High Councillor's Cloak of the Tiger (10138, suffix 693) | 73.4 |  |  |  | 73.4 | 70.8 | 73.5 | 70.5 | 69.6 | top |  |
| 18 | Mighty Cloak of the Tiger (10148, suffix 693) | 73.4 |  |  |  | 73.4 | 70.8 | 73.5 | 70.5 | 69.6 | top |  |
| 19 | Mercurial Cloak of the Tiger (10159, suffix 693) | 73.4 |  |  |  | 73.4 | 70.8 | 73.5 | 70.5 | 69.6 | top |  |
| 20 | Eternal Cloak of the Tiger (14331, suffix 693) | 73.4 |  |  |  | 73.4 | 70.8 | 73.5 | 70.5 | 69.6 | top |  |
| 21 | Triumphant Cloak of the Tiger (15681, suffix 693) | 73.4 |  |  |  | 73.4 | 70.8 | 73.5 | 70.5 | 69.6 | top |  |
| 22 | Elegant Cloak of the Tiger (10212, suffix 693) | 73.1 |  |  |  | 73.1 | 70.5 | 73.2 | 70.3 | 69.4 | top |  |
| 23 | Nightshade Cloak of the Tiger (10224, suffix 693) | 73.1 |  |  |  | 73.1 | 70.5 | 73.2 | 70.3 | 69.4 | top |  |
| 24 | Engraved Cape of the Tiger (10231, suffix 693) | 72.9 |  |  |  | 72.9 | 70.3 | 73.0 | 70.1 | 69.2 | top |  |
| 26 | Grand Cloak of the Tiger (15190, suffix 693) | 72.9 |  |  |  | 72.9 | 70.3 | 73.0 | 70.1 | 69.2 | top |  |
| 27 | Magnificent Cloak of the Tiger (15671, suffix 693) | 72.9 |  |  |  | 72.9 | 70.3 | 73.0 | 70.1 | 69.2 | top |  |
| 37 | Horseman's Unyielding Shroud (284100) | 69.0 |  |  |  | 69.0 | 67.7 | 69.9 | 65.5 | 64.1 | unvalued: set not in the sim |  |
| 73 | Redoubt Cloak (18495) | 32.8 |  |  |  | 32.8 | 33.9 | 33.2 | 26.4 | 24.2 | guide |  |
| 76 | Cloak of Warding (18413) | 29.7 |  |  |  | 29.7 | 30.4 | 29.9 | 21.7 | 19.7 | guide |  |

## chest (30 of 1819 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Timbermaw Tunic (252484) | 282.3 |  |  |  | 282.3 | 272.5 | 282.9 | 268.5 | 265.0 | top, current | yes |
| 2 | Dawn Armor (252483) | 230.4 |  |  |  | 230.4 | 282.1 | 207.3 | 216.1 | 212.6 | top, current |  |
| 3 | Feralheart Tunic (226795) | 216.5 |  |  | 14.1 | 230.6 | 224.6 | 231.3 | 216.6 | 212.6 | top |  |
| 4 | Breastplate of Bloodthirst (12757) | 216.6 |  |  |  | 216.6 | 211.8 | 217.7 | 199.8 | 198.4 | top |  |
| 5 | Shadowcraft Tunic (16721) | 151.7 |  |  | 19.6 | 171.3 | 215.5 | 153.6 | 157.8 | 153.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Feralheart Armor (226804) | 192.0 |  |  | 14.1 | 206.2 | 203.8 | 207.8 | 188.1 | 182.1 | top, guide |  |
| 7 | Tombstone Breastplate (13944) | 194.6 |  |  |  | 194.6 | 188.9 | 195.1 | 181.9 | 178.9 | top |  |
| 8 | Robes of Dark Summons (280057) | 79.0 |  |  |  | 79.0 | 185.2 | 40.0 | 72.2 | 70.5 | top |  |
| 9 | Cadaverous Armor (14637) | 163.1 |  |  | 15.3 | 178.4 | 175.1 | 180.0 | 164.5 | 161.9 | top |  |
| 10 | Adventurer's Tunic of the Tiger (10264, suffix 723) | 176.6 |  |  |  | 176.6 | 171.1 | 176.9 | 164.4 | 160.9 | top |  |
| 11 | Supreme Breastplate of the Tiger (15442, suffix 723) | 176.6 |  |  |  | 176.6 | 171.1 | 176.9 | 164.4 | 160.9 | top |  |
| 12 | Mighty Tunic of the Tiger (10151, suffix 723) | 176.0 |  |  |  | 176.0 | 170.5 | 176.4 | 164.1 | 160.6 | top |  |
| 13 | Nightshade Tunic of the Tiger (10220, suffix 723) | 175.3 |  |  |  | 175.3 | 169.8 | 175.6 | 163.5 | 160.1 | top |  |
| 14 | Defias Enforcer's Chest (287020) | 171.0 |  |  |  | 171.0 | 166.4 | 171.4 | 159.2 | 155.4 | top, unvalued: set not in the sim |  |
| 15 | Grand Breastplate of the Tiger (15195, suffix 720) | 167.7 |  |  |  | 167.7 | 162.5 | 168.0 | 156.1 | 152.7 | top |  |
| 16 | Peerless Armor of the Tiger (15433, suffix 720) | 167.2 |  |  |  | 167.2 | 162.0 | 167.5 | 155.7 | 152.4 | top |  |
| 17 | Nightbrace Tunic (12603) | 164.4 |  |  |  | 164.4 | 160.5 | 165.6 | 151.7 | 145.7 | top |  |
| 18 | Wanderer's Armor of the Tiger (10105, suffix 717) | 159.6 |  |  |  | 159.6 | 154.7 | 159.9 | 148.3 | 145.1 | top |  |
| 19 | Swashbuckler's Breastplate of the Tiger (10182, suffix 717) | 158.6 |  |  |  | 158.6 | 153.7 | 158.9 | 147.6 | 144.4 | top |  |
| 20 | Praetorian Padded Armor of the Tiger (15179, suffix 717) | 158.1 |  |  |  | 158.1 | 153.1 | 158.3 | 147.2 | 144.1 | top |  |
| 21 | Mixologist's Tunic (12793) | 156.0 |  |  |  | 156.0 | 152.7 | 157.1 | 144.2 | 140.2 | top |  |
| 22 | Songbird Blouse (13378) | 155.2 |  |  |  | 155.2 | 153.2 | 156.3 | 140.0 | 135.0 | top, guide |  |
| 23 | Stormshroud Armor (15056) | 143.2 |  |  | 8.1 | 151.4 | 147.6 | 151.3 | 136.9 | 137.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 44 | Feralheart Vest (226776) | 71.4 |  |  | 14.1 | 85.6 | 85.4 | 86.7 | 72.0 | 66.6 | set partner |  |
| 45 | Feralheart Embrace (226783) | 71.1 |  |  | 14.1 | 85.3 | 86.0 | 86.2 | 69.3 | 64.8 | set partner |  |
| 46 | Wildheart Vest (16706) | 55.8 |  |  | 21.2 | 77.0 | 77.3 | 77.6 | 64.0 | 60.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Dreadmist Robe (16700) | 40.0 |  |  | 3.2 | 43.1 | 43.7 | 44.0 | 36.1 | 33.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Devout Robe (16690) | 34.7 |  |  | 3.2 | 37.9 | 38.1 | 38.4 | 31.0 | 29.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Magister's Robes (16688) | 33.5 |  |  | 3.2 | 36.7 | 36.6 | 37.2 | 29.8 | 28.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Twilight Cultist Robe (20407) | 19.6 |  |  |  | 19.6 | 19.7 | 19.7 | 14.2 | 12.8 | unvalued: set not in the sim |  |

## wrist (28 of 943 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmist Armguards (12966) | 72.4 |  |  |  | 72.4 | 131.0 | 51.1 | 66.3 | 64.6 | top, current |  |
| 2 | Forest Stalker's Bracers (19587) | 129.8 |  |  |  | 129.8 | 125.9 | 130.0 | 123.1 | 120.8 | top | yes |
| 3 | Forest Stalker's Bracers (19589) | 112.1 |  |  |  | 112.1 | 108.8 | 112.3 | 106.3 | 104.2 | top |  |
| 4 | Feralheart Bands (226788) | 91.6 |  |  | 14.1 | 105.8 | 103.5 | 106.3 | 99.7 | 97.7 | top |  |
| 5 | Bracers of the Eclipse (18375) | 99.4 |  |  |  | 99.4 | 96.8 | 99.9 | 93.6 | 91.5 | top |  |
| 6 | Feralheart Wristguards (226796) | 83.5 |  |  | 14.1 | 97.6 | 96.7 | 98.4 | 90.4 | 87.8 | top, guide |  |
| 7 | Wristguards of Renown (22204) | 92.6 |  |  |  | 92.6 | 90.4 | 93.1 | 87.0 | 84.9 | top |  |
| 8 | Warpwood Bracers (270124) | 88.9 |  |  |  | 88.9 | 86.0 | 89.0 | 83.6 | 82.1 | top |  |
| 9 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 88.1 |  |  |  | 88.1 | 85.2 | 88.3 | 83.1 | 81.6 | top |  |
| 10 | Shadowcraft Bracers (16710) | 68.7 |  |  | 19.6 | 88.3 | 86.6 | 88.2 | 82.8 | 80.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Mighty Armsplints of the Tiger (10147, suffix 696) | 87.9 |  |  |  | 87.9 | 85.0 | 88.0 | 82.9 | 81.4 | top |  |
| 12 | Supreme Bracers of the Tiger (15436, suffix 696) | 87.9 |  |  |  | 87.9 | 85.0 | 88.0 | 82.9 | 81.4 | top |  |
| 13 | Cinderhide Armsplints of the Tiger (11764, suffix 693) | 87.0 |  |  |  | 87.0 | 84.3 | 87.2 | 81.6 | 77.9 | top |  |
| 14 | Yeti Hide Bracers (19113) | 82.1 |  |  |  | 82.1 | 80.6 | 82.7 | 76.1 | 73.9 | top |  |
| 15 | Deepfury Bracers (13120) | 82.2 |  |  |  | 82.2 | 79.8 | 82.1 | 76.9 | 75.2 | top |  |
| 16 | Wild Wristguards (275739) | 80.4 |  |  |  | 80.4 | 78.6 | 81.2 | 74.9 | 73.2 | top |  |
| 17 | Nightshade Armguards of the Tiger (10223, suffix 693) | 80.5 |  |  |  | 80.5 | 77.9 | 80.7 | 75.6 | 74.2 | top |  |
| 18 | Grand Armguards of the Tiger (15188, suffix 693) | 80.3 |  |  |  | 80.3 | 77.7 | 80.4 | 75.5 | 74.1 | top |  |
| 19 | Peerless Bracers of the Tiger (15425, suffix 693) | 79.8 |  |  |  | 79.8 | 77.2 | 79.9 | 75.1 | 73.7 | top |  |
| 20 | Wanderer's Bracers of the Tiger (10107, suffix 693) | 79.5 |  |  |  | 79.5 | 76.9 | 79.6 | 74.9 | 73.6 | top |  |
| 21 | Blue Suede Bracers (252559) | 78.8 |  |  |  | 78.8 | 76.9 | 79.5 | 73.9 | 72.3 | top |  |
| 29 | Wildheart Bracers (16714) | 39.8 |  |  | 21.2 | 61.0 | 60.0 | 61.3 | 55.8 | 54.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Malefic Bracers (18700) | 51.0 |  |  |  | 51.0 | 51.1 | 51.4 | 44.6 | 42.2 | guide |  |
| 37 | Feralheart Wraps (226775) | 28.3 |  |  | 14.1 | 42.5 | 42.6 | 42.9 | 36.6 | 34.9 | set partner |  |
| 38 | Feralheart Bindings (226782) | 27.7 |  |  | 14.1 | 41.8 | 42.0 | 42.2 | 36.0 | 34.2 | set partner |  |
| 51 | Dreadmist Bracers (16703) | 17.8 |  |  | 3.2 | 20.9 | 21.2 | 21.3 | 18.1 | 17.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Magister's Bindings (16683) | 15.2 |  |  | 3.2 | 18.4 | 18.4 | 18.7 | 15.6 | 14.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Devout Bracers (16697) | 15.2 |  |  | 3.2 | 18.3 | 18.5 | 18.6 | 15.6 | 14.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (29 of 1147 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Devilsaur Gauntlets (15063) | 129.7 |  |  | 76.9 | 206.6 | 202.9 | 207.2 | 199.0 | 197.1 | top, current | yes |
| 2 | Theramore Gloves (271948) | 168.5 |  |  |  | 168.5 | 163.9 | 168.8 | 158.9 | 155.4 | top |  |
| 3 | Stormshroud Gloves (21278) | 97.9 |  |  | 8.1 | 106.0 | 162.6 | 83.9 | 97.9 | 96.6 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 4 | Timbermaw Brawlers (19049) | 160.9 |  |  |  | 160.9 | 156.2 | 161.7 | 152.8 | 150.1 | top, current |  |
| 5 | Theramore Gloves (271949) | 146.3 |  |  |  | 146.3 | 142.3 | 146.6 | 137.9 | 134.9 | top |  |
| 6 | Feralheart Grips (226802) | 122.8 |  |  | 14.1 | 137.0 | 136.1 | 138.0 | 123.1 | 121.9 | top, guide |  |
| 7 | Slaghide Gauntlets of the Tiger (13258, suffix 710) | 136.8 |  |  |  | 136.8 | 132.8 | 137.2 | 127.2 | 124.5 | top, guide |  |
| 8 | Feralheart Fists (226793) | 119.9 |  |  | 14.1 | 134.1 | 130.9 | 134.6 | 125.8 | 123.2 | top |  |
| 9 | Shadowcraft Gloves (16712) | 112.6 |  |  | 19.6 | 132.1 | 129.4 | 132.5 | 124.2 | 121.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Cadaverous Gloves (14640) | 114.8 |  |  | 15.3 | 130.1 | 127.5 | 131.3 | 121.7 | 119.2 | top |  |
| 11 | Panic Hands (260211) | 126.7 |  |  |  | 126.7 | 123.5 | 127.3 | 119.0 | 116.3 | top |  |
| 12 | Gargoyle Slashers (13957) | 122.7 |  |  |  | 122.7 | 119.6 | 123.4 | 114.8 | 112.7 | top |  |
| 13 | Adventurer's Gloves of the Tiger (10260, suffix 707) | 121.5 |  |  |  | 121.5 | 117.6 | 121.8 | 114.2 | 112.0 | top |  |
| 14 | Supreme Gloves of the Tiger (15438, suffix 707) | 121.5 |  |  |  | 121.5 | 117.6 | 121.8 | 114.2 | 112.0 | top |  |
| 15 | Mighty Gauntlets of the Tiger (10149, suffix 707) | 120.8 |  |  |  | 120.8 | 116.9 | 121.0 | 113.6 | 111.5 | top |  |
| 16 | Grand Gauntlets of the Tiger (15192, suffix 705) | 116.5 |  |  |  | 116.5 | 112.7 | 116.7 | 109.4 | 107.3 | top |  |
| 17 | Nightshade Gloves of the Tiger (10225, suffix 705) | 116.2 |  |  |  | 116.2 | 112.5 | 116.4 | 109.2 | 107.1 | top |  |
| 18 | Peerless Gloves of the Tiger (15429, suffix 705) | 116.0 |  |  |  | 116.0 | 112.2 | 116.2 | 109.0 | 107.0 | top |  |
| 19 | Gloves of the Pathfinder (21319) | 112.9 |  |  |  | 112.9 | 109.3 | 113.2 | 106.0 | 104.0 | top |  |
| 20 | Skul's Fingerbone Claws (13395) | 110.0 |  |  |  | 110.0 | 107.5 | 111.1 | 102.1 | 99.7 | top |  |
| 21 | Grimm's Packing Gloves (276395) | 50.7 |  |  |  | 50.7 | 110.5 | 29.5 | 46.3 | 44.8 | top |  |
| 22 | Gordok's Gloves (18368) | 108.7 |  |  |  | 108.7 | 105.6 | 108.6 | 100.6 | 98.5 | top |  |
| 23 | Dreadmist Wraps (16705) | 46.1 |  |  | 3.2 | 49.2 | 108.6 | 27.7 | 44.8 | 43.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Wanderer's Gloves of the Tiger (10110, suffix 702) | 107.9 |  |  |  | 107.9 | 104.4 | 108.1 | 101.2 | 99.3 | top |  |
| 54 | Feralheart Hands (226777) | 40.8 |  |  | 14.1 | 54.9 | 55.0 | 55.5 | 46.9 | 44.6 | set partner |  |
| 55 | Feralheart Gauntlets (226784) | 37.0 |  |  | 14.1 | 51.2 | 51.4 | 51.6 | 43.2 | 40.9 | set partner |  |
| 59 | Wildheart Gloves (16717) | 28.0 |  |  | 21.2 | 49.2 | 49.0 | 49.3 | 41.6 | 39.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Magister's Gloves (16684) | 21.3 |  |  | 3.2 | 24.4 | 24.5 | 24.8 | 20.4 | 19.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Devout Gloves (16692) | 20.5 |  |  | 3.2 | 23.6 | 23.8 | 24.0 | 19.7 | 18.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (31 of 955 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Girdle (226789) | 121.5 |  |  | 14.1 | 135.6 | 174.3 | 120.8 | 127.5 | 125.3 | top, guide |  |
| 2 | Shifter's Belt (272396) | 163.8 |  |  |  | 163.8 | 158.9 | 164.1 | 155.7 | 152.8 | top, current | yes |
| 3 | Might of the Timbermaw (19044) | 157.4 |  |  |  | 157.4 | 152.7 | 158.1 | 150.2 | 147.8 | top |  |
| 4 | Highlander's Leather Girdle (20045) | 141.9 |  |  | 15.4 | 157.3 | 153.3 | 158.0 | 149.1 | 147.1 | top |  |
| 5 | Feralheart Waistguard (226797) | 121.2 |  |  | 14.1 | 135.3 | 133.7 | 136.1 | 124.7 | 121.1 | top, guide |  |
| 6 | Shadowcraft Belt (16713) | 109.5 |  |  | 19.6 | 129.1 | 126.3 | 129.5 | 122.0 | 119.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Cloudrunner Girdle (13252) | 126.9 |  |  |  | 126.9 | 123.3 | 127.3 | 117.8 | 115.3 | top, guide |  |
| 8 | Girdle of Beastial Fury (11686) | 125.2 |  |  |  | 125.2 | 122.7 | 126.3 | 116.2 | 113.4 | top |  |
| 9 | Cadaverous Belt (14636) | 109.4 |  |  | 15.3 | 124.7 | 122.8 | 126.0 | 116.1 | 114.8 | top |  |
| 10 | Adventurer's Belt of the Tiger (10259, suffix 707) | 118.7 |  |  |  | 118.7 | 114.8 | 119.0 | 112.1 | 110.2 | top |  |
| 11 | Supreme Sash of the Tiger (15434, suffix 707) | 118.5 |  |  |  | 118.5 | 114.6 | 118.7 | 111.9 | 110.0 | top |  |
| 12 | Mighty Girdle of the Tiger (10145, suffix 705) | 113.9 |  |  |  | 113.9 | 110.2 | 114.1 | 107.5 | 105.7 | top |  |
| 13 | Nightshade Girdle of the Tiger (10221, suffix 705) | 113.4 |  |  |  | 113.4 | 109.7 | 113.6 | 107.2 | 105.3 | top |  |
| 14 | Serpentine Sash (13118) | 112.2 |  |  |  | 112.2 | 109.6 | 112.7 | 105.1 | 102.5 | top |  |
| 15 | Highlander's Leather Girdle (20115) | 112.0 |  |  |  | 112.0 | 108.8 | 112.4 | 104.9 | 103.2 | top |  |
| 16 | Stormpike Leather Girdle (19093) | 109.6 |  |  |  | 109.6 | 107.3 | 110.3 | 102.3 | 99.7 | top |  |
| 17 | Grand Belt of the Tiger (15191, suffix 702) | 106.1 |  |  |  | 106.1 | 102.6 | 106.3 | 99.9 | 98.1 | top |  |
| 18 | Peerless Belt of the Tiger (15428, suffix 702) | 105.8 |  |  |  | 105.8 | 102.4 | 106.0 | 99.8 | 98.0 | top |  |
| 19 | Ban'thok Sash (11662) | 45.1 |  |  |  | 45.1 | 104.1 | 23.6 | 41.4 | 40.6 | top |  |
| 20 | Clutch of Andros (13956) | 43.9 |  |  |  | 43.9 | 103.0 | 22.3 | 39.6 | 38.8 | top |  |
| 21 | Wanderer's Belt of the Tiger (10109, suffix 701) | 102.3 |  |  |  | 102.3 | 98.9 | 102.5 | 96.4 | 94.6 | top |  |
| 22 | Praetorian Girdle of the Tiger (15180, suffix 701) | 101.8 |  |  |  | 101.8 | 98.4 | 102.0 | 96.0 | 94.3 | top |  |
| 26 | Feralheart Sash (226772) | 83.4 |  |  | 14.1 | 97.5 | 95.4 | 97.7 | 89.9 | 88.1 | set partner |  |
| 30 | Highlander's Lizardhide Girdle (20046) | 81.6 |  |  | 1.7 | 83.3 | 81.4 | 83.4 | 74.8 | 73.1 | set partner |  |
| 32 | Dinosaur Hide Belt (287040) | 80.3 |  |  |  | 80.3 | 79.8 | 80.8 | 71.1 | 67.9 | guide |  |
| 46 | Hivethrasher's Girdle (275614) | 59.8 |  |  |  | 59.8 | 60.0 | 60.5 | 52.7 | 49.9 | guide |  |
| 55 | Wildheart Belt (16716) | 31.8 |  |  | 21.2 | 53.0 | 53.2 | 53.4 | 46.0 | 44.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Feralheart Cord (226780) | 36.7 |  |  | 14.1 | 50.9 | 51.2 | 51.4 | 43.3 | 41.0 | set partner |  |
| 78 | Dreadmist Belt (16702) | 22.5 |  |  | 3.2 | 25.6 | 25.7 | 26.1 | 22.0 | 20.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Magister's Belt (16685) | 19.6 |  |  | 3.2 | 22.8 | 22.6 | 23.1 | 19.1 | 18.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Devout Belt (16696) | 16.5 |  |  | 3.2 | 19.7 | 19.5 | 19.9 | 16.0 | 15.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (29 of 1294 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Devilsaur Leggings (15062) | 175.7 |  |  | 76.9 | 252.6 | 247.8 | 253.6 | 241.8 | 238.9 | top, current | yes |
| 2 | Blademaster Leggings (12963) | 169.2 |  |  |  | 169.2 | 225.5 | 148.0 | 152.1 | 154.5 | top |  |
| 3 | Plaguehound Leggings (18736) | 159.8 |  |  |  | 159.8 | 215.1 | 137.5 | 148.0 | 144.5 | top |  |
| 4 | Warbear Woolies (15065) | 212.4 |  |  |  | 212.4 | 206.2 | 213.5 | 201.6 | 198.0 | top, current |  |
| 5 | Sentinel's Leather Pants (22749) | 198.9 |  |  |  | 198.9 | 194.4 | 199.0 | 184.4 | 179.7 | top |  |
| 6 | Sentinel's Lizardhide Pants (22750) | 188.4 |  |  |  | 188.4 | 184.5 | 190.1 | 173.6 | 169.1 | top |  |
| 7 | Feralheart Legguards (226799) | 168.4 |  |  | 14.1 | 182.5 | 180.9 | 183.9 | 166.6 | 161.2 | top, guide |  |
| 8 | Defias Enforcer's Legguards (276746) | 127.8 |  |  |  | 127.8 | 183.8 | 105.5 | 117.1 | 110.9 | top, unvalued: set not in the sim |  |
| 9 | Adventurer's Legguards of the Tiger (10262, suffix 723) | 170.7 |  |  |  | 170.7 | 165.2 | 171.0 | 160.2 | 157.1 | top |  |
| 10 | Mighty Leggings of the Tiger (10152, suffix 723) | 170.2 |  |  |  | 170.2 | 164.7 | 170.5 | 159.8 | 156.8 | top |  |
| 11 | Supreme Leggings of the Tiger (15440, suffix 723) | 170.2 |  |  |  | 170.2 | 164.7 | 170.5 | 159.8 | 156.8 | top |  |
| 12 | Cadaverous Leggings (14638) | 148.7 |  |  | 15.3 | 164.0 | 161.6 | 165.8 | 151.5 | 149.0 | top |  |
| 13 | Feralheart Trousers (226791) | 148.2 |  |  | 14.1 | 162.4 | 159.2 | 163.4 | 150.3 | 146.5 | top |  |
| 14 | Nightshade Leggings of the Tiger (10227, suffix 720) | 162.6 |  |  |  | 162.6 | 157.4 | 162.9 | 152.4 | 149.4 | top |  |
| 15 | Grand Legguards of the Tiger (15194, suffix 720) | 162.1 |  |  |  | 162.1 | 156.9 | 162.4 | 152.0 | 149.1 | top |  |
| 16 | Traveler's Leggings (8300) | 154.7 |  |  |  | 154.7 | 149.8 | 155.0 | 144.8 | 141.9 | top |  |
| 17 | Peerless Leggings of the Tiger (15431, suffix 717) | 154.2 |  |  |  | 154.2 | 149.3 | 154.5 | 144.4 | 141.6 | top |  |
| 18 | Wanderer's Leggings of the Tiger (10112, suffix 717) | 153.7 |  |  |  | 153.7 | 148.8 | 154.0 | 144.1 | 141.2 | top |  |
| 19 | Swashbuckler's Leggings of the Tiger (10188, suffix 714) | 145.6 |  |  |  | 145.6 | 141.0 | 145.9 | 136.3 | 133.5 | top |  |
| 20 | Praetorian Leggings of the Tiger (15186, suffix 714) | 145.4 |  |  |  | 145.4 | 140.7 | 145.6 | 136.1 | 133.4 | top |  |
| 21 | Stormshroud Pants (15057) | 136.9 |  |  | 8.1 | 145.0 | 141.3 | 144.9 | 132.3 | 132.8 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 22 | Shadowcraft Pants (16709) | 124.0 |  |  | 19.6 | 143.6 | 140.9 | 143.5 | 132.2 | 128.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Warstrife Leggings (11821) | 124.8 |  |  |  | 124.8 | 124.8 | 126.0 | 108.3 | 106.1 | guide |  |
| 33 | Wildheart Kilt (16719) | 99.1 |  |  | 21.2 | 120.3 | 118.8 | 121.4 | 109.2 | 105.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Magister's Leggings (16687) | 51.2 |  |  | 3.2 | 54.4 | 107.6 | 35.1 | 48.2 | 46.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Feralheart Kilt (226779) | 57.2 |  |  | 14.1 | 71.4 | 71.4 | 72.1 | 59.6 | 56.3 | set partner |  |
| 65 | Feralheart Pants (226787) | 54.6 |  |  | 14.1 | 68.7 | 69.1 | 69.4 | 56.9 | 53.4 | set partner |  |
| 96 | Dreadmist Leggings (16699) | 33.5 |  |  | 3.2 | 36.7 | 37.0 | 37.3 | 30.8 | 28.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Devout Skirt (16694) | 30.4 |  |  | 3.2 | 33.5 | 33.8 | 34.1 | 27.7 | 26.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (32 of 1086 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drudge Boots (21532) | 158.0 |  |  |  | 158.0 | 155.2 | 159.2 | 146.2 | 142.1 | top, current | yes |
| 2 | Shadowcraft Boots (16711) | 106.6 |  |  | 19.6 | 126.2 | 141.5 | 119.4 | 117.3 | 114.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 3 | Feralheart Treads (226803) | 125.0 |  |  | 14.1 | 139.1 | 137.8 | 140.4 | 128.2 | 124.2 | top, guide |  |
| 4 | Feralheart Walkers (226794) | 123.9 |  |  | 14.1 | 138.0 | 135.2 | 138.7 | 128.3 | 125.3 | top |  |
| 5 | Dunestalker's Boots (20715) | 132.0 |  |  |  | 132.0 | 128.6 | 132.3 | 122.9 | 119.8 | top |  |
| 6 | Highlander's Leather Boots (20052) | 111.3 |  |  | 15.4 | 126.7 | 125.0 | 127.4 | 116.5 | 113.1 | top |  |
| 7 | Supreme Shoes of the Tiger (15435, suffix 708) | 127.1 |  |  |  | 127.1 | 123.1 | 127.4 | 119.0 | 116.7 | top |  |
| 8 | Boots of Ferocity (22472) | 124.2 |  |  |  | 124.2 | 122.2 | 124.9 | 113.0 | 109.4 | top, guide |  |
| 9 | Dawn Treaders (19052) | 120.7 |  |  |  | 120.7 | 118.3 | 121.3 | 111.9 | 108.7 | top |  |
| 10 | Adventurer's Boots of the Tiger (10257, suffix 705) | 119.8 |  |  |  | 119.8 | 116.0 | 120.0 | 111.8 | 109.5 | top |  |
| 11 | Mighty Boots of the Tiger (10146, suffix 705) | 119.3 |  |  |  | 119.3 | 115.5 | 119.5 | 111.4 | 109.1 | top |  |
| 12 | Grand Boots of the Tiger (15189, suffix 705) | 119.0 |  |  |  | 119.0 | 115.3 | 119.2 | 111.2 | 109.0 | top |  |
| 13 | Swiftwalker Boots (12553) | 119.1 |  |  |  | 119.1 | 115.9 | 119.0 | 110.3 | 107.4 | top |  |
| 14 | Nightshade Boots of the Tiger (10222, suffix 705) | 118.8 |  |  |  | 118.8 | 115.0 | 119.0 | 111.1 | 108.8 | top |  |
| 15 | Peerless Boots of the Tiger (15426, suffix 705) | 118.3 |  |  |  | 118.3 | 114.5 | 118.5 | 110.7 | 108.5 | top |  |
| 16 | Apprentice's Protective Treads (280078) | 117.2 |  |  |  | 117.2 | 114.1 | 117.1 | 108.7 | 106.3 | top |  |
| 17 | Pads of the Dread Wolf (13210) | 111.5 |  |  |  | 111.5 | 109.4 | 112.7 | 102.9 | 100.1 | top |  |
| 18 | Shadefiend Boots (11675) | 110.8 |  |  |  | 110.8 | 108.4 | 111.4 | 102.5 | 99.7 | top |  |
| 19 | Wanderer's Boots of the Tiger (10106, suffix 702) | 110.4 |  |  |  | 110.4 | 107.0 | 110.6 | 103.1 | 100.9 | top |  |
| 20 | Praetorian Boots of the Tiger (15181, suffix 702) | 110.2 |  |  |  | 110.2 | 106.7 | 110.4 | 102.9 | 100.8 | top |  |
| 21 | Kayser's Boots of Precision (22231) | 48.4 |  |  |  | 48.4 | 107.5 | 26.9 | 43.4 | 42.3 | top |  |
| 23 | Cadaverous Walkers (14641) | 89.9 |  |  | 15.3 | 105.3 | 104.7 | 106.5 | 95.8 | 92.5 | guide |  |
| 26 | Highlander's Lizardhide Boots (20053) | 99.5 |  |  | 1.7 | 101.3 | 99.9 | 102.0 | 91.0 | 87.8 | set partner |  |
| 32 | Ash Covered Boots (18716) | 91.7 |  |  |  | 91.7 | 91.5 | 92.2 | 78.8 | 77.7 | guide |  |
| 35 | Defias Enforcer's Prowlers (287021) | 88.4 |  |  |  | 88.4 | 87.3 | 89.6 | 80.6 | 78.0 | unvalued: set not in the sim |  |
| 49 | Feralheart Galoshes (226774) | 46.6 |  |  | 14.1 | 60.8 | 60.7 | 61.4 | 51.4 | 48.7 | set partner |  |
| 50 | Wildheart Boots (16715) | 37.6 |  |  | 21.2 | 58.8 | 59.1 | 59.3 | 50.4 | 47.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Feralheart Sandals (226781) | 42.3 |  |  | 14.1 | 56.4 | 56.7 | 57.0 | 47.1 | 44.4 | set partner |  |
| 81 | Dreadmist Sandals (16704) | 29.3 |  |  | 3.2 | 32.5 | 33.1 | 33.2 | 28.0 | 26.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Magister's Boots (16682) | 22.6 |  |  | 3.2 | 25.8 | 25.8 | 26.1 | 21.3 | 20.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Devout Sandals (16691) | 22.5 |  |  | 3.2 | 25.6 | 25.9 | 26.0 | 21.2 | 19.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Stormcloth Boots (10039) | 20.6 |  |  |  | 20.6 | 21.0 | 21.1 | 17.3 | 16.0 | unvalued: set not in the sim |  |

## finger (39 of 974 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 102.3 |  |  |  | 102.3 | 158.4 | 80.7 | 101.7 | 102.0 | top, guide |  |
| 2 | Warden's Signet of Ferocity (275981) | 94.5 |  |  |  | 94.5 | 151.6 | 73.5 | 93.8 | 93.4 | top |  |
| 3 | Warden's Signet of Vigilance (275984) | 149.7 |  |  |  | 149.7 | 136.8 | 147.1 | 144.5 | 143.3 | top, guide | yes |
| 4 | Watcher's Signet of Vigilance (275980) | 148.3 |  |  |  | 148.3 | 135.3 | 145.6 | 143.2 | 142.0 | top, current | yes |
| 5 | Tracker's Signet of Vigilance (275975) | 145.4 |  |  |  | 145.4 | 132.2 | 142.6 | 140.7 | 139.7 | top, current |  |
| 6 | Watcher's Signet of Ferocity (275976) | 86.6 |  |  |  | 86.6 | 143.9 | 65.5 | 85.9 | 85.6 | top |  |
| 7 | Initiate's Signet of Vigilance (275971) | 141.0 |  |  |  | 141.0 | 127.6 | 138.1 | 136.8 | 136.1 | top |  |
| 8 | Tracker's Signet of Ferocity (275972) | 74.4 |  |  |  | 74.4 | 132.0 | 53.1 | 73.7 | 73.5 | top |  |
| 9 | Cutthroat's Signet (272408) | 71.7 |  |  |  | 71.7 | 129.0 | 49.6 | 70.9 | 70.5 | top, current |  |
| 10 | Initiate's Signet of Ferocity (275968) | 66.5 |  |  |  | 66.5 | 124.4 | 45.1 | 65.8 | 65.7 | top |  |
| 11 | Blackstone Ring (17713) | 63.6 |  |  |  | 63.6 | 121.3 | 42.2 | 63.1 | 63.1 | top |  |
| 12 | Tarnished Elven Ring (18500) | 53.9 |  |  |  | 53.9 | 111.3 | 31.6 | 53.3 | 53.4 | top |  |
| 13 | Venomvessel Ring (280015) | 33.4 |  |  |  | 33.4 | 98.6 | 9.5 | 32.7 | 32.6 | top |  |
| 14 | Signet of the Soulless Rider (284102) | 68.0 |  |  |  | 68.0 | 95.3 | 57.6 | 67.8 | 67.9 | top, unvalued: set not in the sim |  |
| 15 | Rune Band of Wizardry (22339) | 31.8 |  |  |  | 31.8 | 90.7 | 10.1 | 31.3 | 31.3 | top |  |
| 16 | Protector's Band (19514) | 87.5 |  |  |  | 87.5 | 84.6 | 87.9 | 87.1 | 86.5 | top, current |  |
| 17 | Channeler's Ring (272406) | 26.5 |  |  |  | 26.5 | 85.0 | 4.6 | 26.0 | 26.4 | top |  |
| 18 | Ring of Demonic Guile (18314) | 23.8 |  |  |  | 23.8 | 82.5 | 1.8 | 23.3 | 23.7 | top |  |
| 19 | Magni's Will (12548) | 80.5 |  |  |  | 80.5 | 77.6 | 80.8 | 80.3 | 80.3 | top |  |
| 20 | Engraved Band (260219) | 79.7 |  |  |  | 79.7 | 76.4 | 80.0 | 79.6 | 79.8 | top |  |
| 21 | Myrmidon's Signet (2246) | 77.6 |  |  |  | 77.6 | 75.8 | 78.4 | 77.1 | 76.2 | top |  |
| 22 | Opal Ring of the Tiger (11980, suffix 699) | 77.9 |  |  |  | 77.9 | 74.7 | 78.0 | 77.6 | 77.3 | top |  |
| 23 | Prismatic Band of the Tiger (12017, suffix 698) | 74.8 |  |  |  | 74.8 | 71.7 | 74.9 | 74.5 | 74.3 | top |  |
| 24 | Painweaver Band (13098) | 74.6 |  |  |  | 74.6 | 72.0 | 74.9 | 74.3 | 74.4 | top |  |
| 25 | Drakeclaw Band of the Tiger (10795, suffix 695) | 73.9 |  |  |  | 73.9 | 71.3 | 73.9 | 72.0 | 71.4 | top |  |
| 26 | Queen Guard's Royal Seal (284282) | 72.9 |  |  |  | 72.9 | 70.4 | 73.3 | 72.6 | 72.2 | top |  |
| 27 | Protector's Band (19516) | 72.0 |  |  |  | 72.0 | 69.5 | 72.3 | 71.6 | 71.1 | top |  |
| 28 | Peridot Circle of the Tiger (11979, suffix 696) | 70.8 |  |  |  | 70.8 | 67.9 | 70.9 | 70.5 | 70.3 | top |  |
| 29 | Vermilion Band of the Tiger (11992, suffix 696) | 70.8 |  |  |  | 70.8 | 67.9 | 70.9 | 70.5 | 70.3 | top |  |
| 30 | Granite Ring of the Tiger (12005, suffix 696) | 70.8 |  |  |  | 70.8 | 67.9 | 70.9 | 70.5 | 70.3 | top |  |
| 31 | Jungle Ring of the Tiger (12016, suffix 696) | 70.8 |  |  |  | 70.8 | 67.9 | 70.9 | 70.5 | 70.3 | top |  |
| 53 | Ring of Awareness (272409) | 53.1 |  |  |  | 53.1 | 52.9 | 53.6 | 49.2 | 47.8 | guide |  |
| 57 | Band of the Steadfast Hero (22331) | 47.4 |  |  |  | 47.4 | 47.3 | 48.0 | 44.3 | 43.0 | guide |  |
| 58 | Band of Flesh (13373) | 47.1 |  |  |  | 47.1 | 46.7 | 47.9 | 46.0 | 45.1 | guide |  |
| 64 | Ouroboros Ring (260216) | 43.7 |  |  |  | 43.7 | 43.5 | 44.6 | 41.7 | 40.8 | guide |  |
| 76 | Naglering (11669) | 18.5 | 7.9 |  |  | 26.4 | 27.3 | 26.7 | 23.1 | 21.9 | guide |  |
| 79 | Ring of Demonic Potency (18315) | 17.8 |  |  |  | 17.8 | 18.7 | 18.0 | 14.7 | 13.6 | guide |  |
| 80 | Ring of Protection (15855) | 15.9 |  |  |  | 15.9 | 16.7 | 16.4 | 13.1 | 12.2 | guide |  |
| 137 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (65 of 109 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 279.1 |  |  | 279.1 | 279.1 | 279.1 | 279.1 | 279.1 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 46.7 | 128.5 |  |  | 175.2 | 173.0 | 175.0 | 175.2 | 175.6 | top |  |
| 3 | Adaptive Combat Assistant (272437) | 137.3 | 25.2 |  |  | 162.4 | 146.7 | 159.0 | 160.7 | 161.1 | top, current | yes |
| 4 | Everlook Delivery Bot (274760) | 0.0 | 147.8 |  |  | 147.8 | 147.8 | 147.8 | 147.8 | 147.8 | top |  |
| 5 | Everlook Pathcarver (274759) | 0.0 | 128.5 |  |  | 128.5 | 129.0 | 128.8 | 128.5 | 128.5 | top |  |
| 6 | Heart of Wyrmthalak (22321) | 6.7 | 96.1 |  |  | 102.8 | 102.7 | 103.0 | 102.7 | 99.8 | top, guide |  |
| 7 | Darkmoon Card: Maelstrom (19289) | 0.0 | 84.7 |  |  | 84.7 | 84.7 | 84.7 | 84.7 | 84.7 | top, current |  |
| 8 | Smokey's Lighter (13171) | 0.0 | 83.9 |  |  | 83.9 | 83.9 | 83.9 | 83.9 | 83.9 | top |  |
| 9 | Smolderweb's Eye (13213) | 23.4 |  |  |  | 23.4 | 82.3 | 1.5 | 23.1 | 23.4 | top |  |
| 10 | Cleansed Vilebranch Medallion (270275) | 41.6 |  |  |  | 41.6 | 81.8 | 26.4 | 41.3 | 41.5 | top, guide |  |
| 11 | Behemoth Bones (280065) | 61.2 |  |  |  | 61.2 | 58.8 | 61.8 | 61.1 | 61.1 | top |  |
| 12 | Counterattack Lodestone (18537) | 54.0 |  |  |  | 54.0 | 51.9 | 54.5 | 54.0 | 53.9 | top |  |
| 13 | Hand of Justice (11815) | 21.6 | 27.7 |  |  | 49.3 | 48.5 | 49.5 | 49.3 | 49.3 | top, guide |  |
| 14 | Lucky Shovelnose Tuft (280060) | 44.2 |  |  |  | 44.2 | 42.5 | 44.6 | 44.2 | 44.1 | top |  |
| 15 | Cannonball Runner (13382) | 11.7 |  |  |  | 11.7 | 41.1 | 0.7 | 11.5 | 11.7 | top, guide: unmodelled use |  |
| 16 | Vigilance Charm (18370) | 40.3 |  |  |  | 40.3 | 38.8 | 40.7 | 40.3 | 40.3 | top, guide |  |
| 17 | Flamebreak Talisman (280071) | 8.8 | 31.1 |  |  | 39.9 | 39.7 | 40.1 | 39.7 | 35.9 | top |  |
| 18 | Thaelemaches' Talisman (276337) | 35.5 |  |  |  | 35.5 | 34.2 | 35.9 | 35.4 | 34.1 | top |  |
| 19 | Scalding Flamehoof (280074) | 31.3 |  |  |  | 31.3 | 30.3 | 31.5 | 31.0 | 30.8 | top |  |
| 20 | Winds of Tanaris (286556) | 28.8 |  |  |  | 28.8 | 28.0 | 29.3 | 28.8 | 28.8 | top |  |
| 21 | Golden Banana (270226) | 0.0 | 28.1 |  |  | 28.1 | 28.1 | 28.1 | 28.1 | 28.1 | top |  |
| 22 | Second Wind (11819) | 1.3 | 24.8 |  |  | 26.1 | 26.0 | 26.1 | 26.1 | 26.1 | top |  |
| 25 | Bolt's Charged Eyeball (280032) | 0.0 | 23.5 |  |  | 23.5 | 23.5 | 23.5 | 23.5 | 23.5 | guide |  |
| 26 | Defender's Grip Stabilizer (272440) | 20.0 |  |  |  | 20.0 | 20.7 | 19.8 | 14.7 | 13.3 | guide |  |
| 27 | Mark of the Chosen (17774) | 0.0 | 20.6 |  |  | 20.6 | 20.6 | 20.6 | 20.6 | 20.6 | guide |  |
| 28 | Stormpike Insignia Rank 6 (17904) | 16.6 |  |  |  | 16.6 | 18.0 | 17.2 | 10.9 | 15.4 | unvalued: unmodelled use |  |
| 31 | The Lion Horn of Stormwind (14557) | 12.3 |  |  |  | 12.3 | 12.7 | 12.2 | 9.0 | 8.2 | guide |  |
| 35 | Hyper-Radiant Flame Reflector (18638) | 9.3 |  |  |  | 9.3 | 9.1 | 9.5 | 9.1 | 5.1 | unvalued: unmodelled use |  |
| 36 | Talisman of Arathor (20071) | 8.4 |  |  |  | 8.4 | 9.0 | 8.9 | 8.2 | 7.7 | unvalued: unmodelled use |  |
| 38 | Mark of Tyranny (13966) | 8.3 |  |  |  | 8.3 | 9.0 | 8.6 | 5.4 | 7.7 | guide |  |
| 39 | Stormpike Insignia Rank 3 (17901) | 8.3 |  |  |  | 8.3 | 9.0 | 8.6 | 5.4 | 7.7 | unvalued: unmodelled use |  |
| 40 | Stormpike Insignia Rank 4 (17902) | 8.3 |  |  |  | 8.3 | 9.0 | 8.6 | 5.4 | 7.7 | unvalued: unmodelled use |  |
| 41 | Stormpike Insignia Rank 5 (17903) | 8.3 |  |  |  | 8.3 | 9.0 | 8.6 | 5.4 | 7.7 | unvalued: unmodelled use |  |
| 42 | Arena Grand Master (19024) | 8.3 |  |  |  | 8.3 | 9.0 | 8.6 | 5.4 | 7.7 | unvalued: unmodelled use |  |
| 43 | Force of Will (11810) | 6.1 | 1.9 |  |  | 8.0 | 8.3 | 8.0 | 6.4 | 6.0 | guide |  |
| 46 | Talisman of Arathor (21117) | 7.0 |  |  |  | 7.0 | 7.5 | 7.4 | 6.8 | 6.4 | unvalued: unmodelled use |  |
| 57 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.3 | 0.2 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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

## mainhand (45 of 866 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Unstoppable Force (19323) | 177.9 |  | 66.4 |  | 244.4 | 237.9 | 245.1 | 243.8 | 243.9 | top, top two-hand, guide: unmodelled chance on hit | yes |
| 2 | Pylon Poker (287046) | 124.0 |  | -21.5 |  | 102.5 | 157.4 | 81.4 | 102.0 | 102.2 | top, top two-hand |  |
| 3 | Hammer of Thundering Hooves (280018) | 155.4 |  |  |  | 155.4 | 150.3 | 156.7 | 154.9 | 154.5 | top, top two-hand, current |  |
| 4 | Crystal Spiked Maul (20696) | 157.9 |  | -7.0 |  | 150.9 | 144.0 | 151.0 | 150.7 | 151.5 | top, top two-hand, current |  |
| 5 | Bonecrusher (18420) | 151.5 |  | -6.0 |  | 145.5 | 139.2 | 146.2 | 145.3 | 145.7 | top, top two-hand |  |
| 6 | Slavedriver's Cane (13372) | 125.4 |  | -59.0 |  | 66.4 | 62.4 | 67.9 | 66.0 | 65.4 | top, top two-hand |  |
| 7 | Fist of Omokk (13167) | 125.4 |  | -60.2 |  | 65.2 | 61.3 | 66.7 | 64.8 | 64.2 | top, top two-hand |  |
| 8 | Shimmering Platinum Warhammer (15418) | 0.0 | 58.9 | 3.3 |  | 62.1 | 62.1 | 62.1 | 62.1 | 62.1 | top, top two-hand |  |
| 9 | Hammer of the Titans (12796) | 60.5 |  | -1.2 |  | 59.2 | 56.9 | 59.8 | 59.2 | 59.1 | top, top two-hand, unvalued: unmodelled chance on hit |  |
| 10 | Impervious Giant (11921) | 108.0 |  | -105.7 |  | 2.3 | 58.7 | -19.4 | 0.9 | 1.0 | top, top two-hand, guide |  |
| 11 | Seeping Willow (12969) | 0.0 | 37.6 | 3.7 |  | 41.3 | 41.3 | 41.3 | 41.3 | 41.3 | top, top two-hand |  |
| 12 | Unyielding Maul (18531) | 42.7 |  | -17.5 |  | 25.2 | 27.2 | 25.9 | 16.4 | 13.6 | top, guide |  |
| 13 | Enchanted Battlehammer (12776) | 46.8 |  | -140.1 |  | -93.2 | 24.4 | -137.3 | -94.0 | -93.4 | top |  |
| 14 | Lorekeeper's Staff (19570) | 15.2 |  | 7.4 |  | 22.5 | 23.4 | 23.3 | 21.9 | 21.1 | top |  |
| 15 | Scarlet Bonebreaker (276403) | 55.6 |  | -56.8 |  | -1.2 | -1.6 | -0.1 | -1.8 | -2.8 | top |  |
| 16 | Brutehammer of the Tiger (15267, suffix 720) | 127.4 |  | -128.3 |  | -0.9 | -6.1 | -0.7 | -1.3 | -1.7 | top |  |
| 17 | Staff of Hale Magefire (13000) | 1.0 |  | -18.7 |  | -17.7 | -18.1 | -17.7 | -18.1 | -17.8 | top |  |
| 18 | Taran Icebreaker (2915) | 9.8 | 39.3 | -69.4 |  | -20.3 | -19.6 | -19.8 | -20.6 | -21.2 | top |  |
| 19 | Greenhammer (279261) | 56.2 |  | -137.6 |  | -81.4 | -23.1 | -103.2 | -82.2 | -82.5 | top one-hand, top, guide |  |
| 20 | Twig of the World Tree (13047) | 71.1 |  | -101.1 |  | -30.0 | -31.2 | -28.8 | -30.5 | -31.4 | top |  |
| 21 | Lavastone Hammer (22208) | 68.2 |  | -102.1 |  | -33.9 | -35.8 | -32.8 | -34.4 | -34.9 | top |  |
| 22 | Fierce Mauler of the Tiger (15266, suffix 720) | 127.4 |  | -165.9 |  | -38.5 | -43.7 | -38.3 | -38.9 | -39.3 | top |  |
| 23 | Malown's Slam (13393) | 0.0 |  | -41.1 |  | -41.1 | -41.1 | -41.1 | -41.1 | -41.1 | unvalued: unmodelled chance on hit |  |
| 32 | Ironfoe (11684) | 0.0 | 161.9 | -256.5 |  | -94.6 | -94.6 | -94.6 | -94.6 | -94.6 | top one-hand |  |
| 34 | Enchanted Azsharite Felbane Staff (10698) | 72.0 |  | -179.4 |  | -107.4 | -110.2 | -106.7 | -107.5 | -107.5 | unvalued: unmodelled use |  |
| 36 | Manual Crowd Pummeler (9449) | 79.8 | 427.4 | -626.6 |  | -119.5 | -122.7 | -119.1 | -119.7 | -119.8 | guide |  |
| 38 | Dark Iron Pulverizer (11608) | 0.0 |  | -158.5 |  | -158.5 | -158.5 | -158.5 | -158.5 | -158.5 | unvalued: unmodelled chance on hit |  |
| 44 | Princess Theradras' Scepter (17766) | 0.0 |  | -182.7 |  | -182.7 | -182.7 | -182.7 | -182.7 | -182.7 | unvalued: unmodelled chance on hit |  |
| 45 | Felstriker (12590) | 0.0 | 85.6 | -285.6 |  | -200.0 | -200.0 | -200.0 | -200.0 | -200.0 | top one-hand |  |
| 50 | The Judge's Gavel (12528) | 0.0 |  | -219.8 |  | -219.8 | -219.8 | -219.8 | -219.8 | -219.8 | unvalued: unmodelled chance on hit |  |
| 51 | Stormstrike Hammer (19104) | 60.5 |  | -283.3 |  | -222.8 | -225.1 | -222.2 | -222.9 | -222.9 | top one-hand |  |
| 56 | Alcor's Sunrazor (14555) | 5.2 | 25.4 | -291.1 |  | -260.5 | -260.6 | -260.4 | -260.7 | -262.9 | top one-hand |  |
| 57 | Bagh Nakh (250618) | 43.1 |  | -311.2 |  | -268.1 | -269.6 | -268.3 | -268.5 | -268.9 | top one-hand |  |
| 60 | Mass of McGowan (13006) | 47.4 |  | -323.4 |  | -276.0 | -277.1 | -275.3 | -276.3 | -276.7 | top one-hand |  |
| 61 | Bloody Claws of Attack (280068) | 37.7 |  | -315.6 |  | -277.8 | -279.5 | -277.8 | -277.9 | -277.7 | top one-hand |  |
| 62 | Guerrilla's Jagged Mace (271936) | 27.2 |  | -308.0 |  | -280.8 | -280.9 | -280.2 | -281.1 | -281.7 | top one-hand |  |
| 63 | Lefty's Brass Knuckle (22317) | 68.8 |  | -350.8 |  | -282.0 | -284.9 | -282.0 | -282.3 | -282.5 | top one-hand |  |
| 97 | Hurd Smasher (13198) | 0.0 |  | -359.8 |  | -359.8 | -359.8 | -359.8 | -359.8 | -359.8 | unvalued: unmodelled chance on hit |  |
| 117 | Serenity (12781) | 0.0 |  | -406.4 |  | -406.4 | -406.4 | -406.4 | -406.4 | -406.4 | unvalued: unmodelled chance on hit |  |
| 121 | Spire of the Stoneshaper (12532) | 31.9 |  | -452.4 |  | -420.5 | -420.9 | -419.4 | -421.1 | -421.7 | unvalued: unmodelled use |  |
| 136 | Fist of the Damned (10804) | 3.1 |  | -452.7 |  | -449.6 | -449.5 | -449.7 | -450.5 | -450.7 | unvalued: unmodelled chance on hit |  |
| 139 | Fist of Stone (17733) | 7.7 |  | -464.4 |  | -456.7 | -456.2 | -456.3 | -457.0 | -457.4 | unvalued: unmodelled chance on hit |  |
| 143 | Fist of Stone (17943) | 2.5 |  | -465.1 |  | -462.5 | -462.4 | -462.5 | -463.2 | -463.4 | unvalued: unmodelled chance on hit |  |
| 155 | Enchanted Azsharite Felbane Dagger (10697) | 32.4 |  | -536.1 |  | -503.7 | -505.0 | -503.4 | -503.8 | -503.8 | unvalued: unmodelled use |  |
| 160 | Julie's Dagger (6660) | 0.0 |  | -514.2 |  | -514.2 | -514.2 | -514.2 | -514.2 | -514.2 | unvalued: unmodelled chance on hit |  |

## offhand (25 of 723 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skull of Burning Shadows (13524) | 28.6 |  |  |  | 28.6 | 87.3 | 6.7 | 28.1 | 26.2 | top |  |
| 2 | Scepter of Interminable Focus (22329) | 58.7 |  |  |  | 58.7 | 85.8 | 47.4 | 58.3 | 59.0 | top |  |
| 3 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 77.9 |  |  |  | 77.9 | 74.7 | 78.0 | 77.6 | 77.3 | top |  |
| 4 | Master's Rod of the Tiger (15942, suffix 699) | 77.9 |  |  |  | 77.9 | 74.7 | 78.0 | 77.6 | 77.3 | top |  |
| 5 | Eternal Rod of the Tiger (15989, suffix 699) | 77.9 |  |  |  | 77.9 | 74.7 | 78.0 | 77.6 | 77.3 | top |  |
| 6 | Elegant Scepter of the Tiger (15940, suffix 696) | 70.8 |  |  |  | 70.8 | 67.9 | 70.9 | 70.5 | 70.3 | top |  |
| 7 | Bonecaster's Star of the Tiger (15986, suffix 696) | 70.8 |  |  |  | 70.8 | 67.9 | 70.9 | 70.5 | 70.3 | top |  |
| 8 | Astral Orb of the Tiger (15987, suffix 696) | 70.8 |  |  |  | 70.8 | 67.9 | 70.9 | 70.5 | 70.3 | top |  |
| 9 | Resplendent Orb of the Tiger (15988, suffix 696) | 70.8 |  |  |  | 70.8 | 67.9 | 70.9 | 70.5 | 70.3 | top |  |
| 10 | Cloud Stone (17737) | 19.1 |  |  |  | 19.1 | 66.1 | 1.5 | 18.7 | 19.1 | top |  |
| 11 | Abjurer's Crystal of the Tiger (9944, suffix 693) | 63.7 |  |  |  | 63.7 | 61.1 | 63.8 | 63.5 | 63.3 | top |  |
| 12 | Duskwoven Branch of the Tiger (15936, suffix 693) | 63.7 |  |  |  | 63.7 | 61.1 | 63.8 | 63.5 | 63.3 | top |  |
| 13 | Mystical Orb of the Tiger (15938, suffix 693) | 63.7 |  |  |  | 63.7 | 61.1 | 63.8 | 63.5 | 63.3 | top |  |
| 14 | Councillor's Scepter of the Tiger (15939, suffix 693) | 63.7 |  |  |  | 63.7 | 61.1 | 63.8 | 63.5 | 63.3 | top |  |
| 15 | Opulent Scepter of the Tiger (15984, suffix 693) | 63.7 |  |  |  | 63.7 | 61.1 | 63.8 | 63.5 | 63.3 | top |  |
| 16 | Arachnidian Branch of the Tiger (15985, suffix 693) | 63.7 |  |  |  | 63.7 | 61.1 | 63.8 | 63.5 | 63.3 | top |  |
| 17 | Tome of Knowledge (13385) | 62.7 |  |  |  | 62.7 | 60.6 | 63.0 | 62.2 | 61.8 | top |  |
| 18 | Gossamer Rod of the Tiger (7557, suffix 690) | 56.6 |  |  |  | 56.6 | 54.3 | 56.7 | 56.4 | 56.2 | top |  |
| 19 | Bloodwoven Rod of the Tiger (15982, suffix 690) | 56.6 |  |  |  | 56.6 | 54.3 | 56.7 | 56.4 | 56.2 | top |  |
| 20 | Gaea's Scepter of the Tiger (15983, suffix 690) | 56.6 |  |  |  | 56.6 | 54.3 | 56.7 | 56.4 | 56.2 | top |  |
| 21 | Drakestone of the Falcon (10796, suffix 441) | 30.9 |  |  |  | 30.9 | 29.4 | 30.6 | 30.6 | 30.5 | top |  |
| 22 | Obsidian Bauble (18316) | 27.8 |  |  |  | 27.8 | 26.3 | 27.7 | 27.6 | 28.0 | top |  |
| 39 | Furbolg Medicine Pouch (16768) | 7.0 |  |  |  | 7.0 | 7.5 | 7.4 | 6.8 | 6.4 | unvalued: unmodelled use |  |
| 45 | Book of the Dead (13353) | 6.3 |  |  |  | 6.3 | 6.5 | 6.5 | 5.9 | 5.7 | unvalued: unmodelled use |  |
| 70 | Lapidis Tankard of Tidesippe (4696) | -45.6 |  |  |  | -45.6 | -43.7 | -45.2 | -45.4 | -45.1 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Ursine Twins (279251) | 0.0 | 19.1 |  |  | 19.1 | 19.1 | 19.1 | 19.1 | 19.1 | top, current | yes |
| 2 | Enraged Idol (272428) | 0.0 | 11.4 |  |  | 11.4 | 11.4 | 11.4 | 11.4 | 11.4 | top, guide |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, current |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

