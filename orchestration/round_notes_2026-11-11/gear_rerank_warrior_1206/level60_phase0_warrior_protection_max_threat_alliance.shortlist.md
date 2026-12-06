# Shortlist: warrior_protection_max_threat

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `fc9097916862c1205cf6`, in 2m52s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 312.0 (below 440 Defense).

Final set: hit 8.0% (at 8% hit), Defense 312.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 76.6515, Crit 28.4977, Parry 7.6984, Dodge 3.6074, Strength 2.6821, BlockValue 2.2448
- below 8% hit: Expertise 69.5324, Hit 57.8393, Crit 27.9200, Parry 5.2235, Strength 2.5575, BlockValue 2.1210
- above 8% hit: Expertise 76.6567, Crit 28.5038, Parry 7.6948, Dodge 3.6074, Strength 2.6821, BlockValue 2.2447
- below 440 Defense: Expertise 70.7015, Crit 28.1770, Block 3.0377, Dodge -2.9388, Strength 2.6792, Parry 2.3900
- above 440 Defense: Expertise 73.7928, Crit 28.9145, Parry 6.9753, Dodge 2.9964, Strength 2.6840, Block 2.2259

## head (37 of 1993 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 149.8 |  |  |  | 149.8 | 257.2 | 150.1 | 144.0 | 141.9 | top, current |  |
| 2 | Stalwart Helm (250599) | 85.2 |  |  |  | 85.2 | 194.2 | 85.6 | 80.3 | 76.7 | top |  |
| 3 | Helm of the Executioner (22411) | 107.3 |  |  |  | 107.3 | 185.6 | 107.5 | 103.6 | 99.1 | top, guide |  |
| 4 | Mask of the Unforgiven (13404) | 58.5 |  |  |  | 58.5 | 167.1 | 58.7 | 53.6 | 56.3 | top, guide |  |
| 5 | Crown of Heroism (226860) | 153.5 |  |  | 12.7 | 166.2 | 158.2 | 166.2 | 162.7 | 158.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Scarlet Executioner's Guise (284086) | 77.1 |  |  |  | 77.1 | 158.0 | 77.3 | 75.5 | 74.6 | top |  |
| 7 | Faceguard of Heroism (226869) | 129.7 |  |  | 12.7 | 142.3 | 132.6 | 142.4 | 133.8 | 134.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Defias Enforcer's Mask (287019) | 142.3 |  |  |  | 142.3 | 131.0 | 142.3 | 136.3 | 137.6 | top, guide: set not in the sim |  |
| 9 | Helm of Valor (16731) | 125.2 |  |  | 14.2 | 139.4 | 130.6 | 139.4 | 134.2 | 131.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Eye of Rend (12587) | 113.2 |  |  |  | 113.2 | 136.2 | 113.2 | 112.2 | 111.5 | top |  |
| 11 | Outlaw's Collar (279253) | 127.3 |  |  |  | 127.3 | 117.1 | 127.3 | 122.1 | 124.9 | top, guide |  |
| 12 | Crown of Tyranny (13359) | 124.1 |  |  |  | 124.1 | 117.7 | 124.1 | 122.5 | 120.1 | top |  |
| 13 | Warbear Helm (252485) | 121.7 |  |  |  | 121.7 | 111.7 | 121.7 | 118.7 | 119.0 | top |  |
| 14 | Exalted Helmet of the Tiger (14979, suffix 723) | 121.7 |  |  |  | 121.7 | 113.0 | 121.7 | 113.1 | 114.1 | top |  |
| 15 | Ancient Giant's Gaze (284270) | 116.9 |  |  |  | 116.9 | 110.8 | 116.9 | 112.8 | 108.5 | top |  |
| 16 | Hyperion Helm of the Tiger (10388, suffix 720) | 116.7 |  |  |  | 116.7 | 108.4 | 116.6 | 108.4 | 109.2 | top |  |
| 17 | Helm of Narv (2245) | 116.3 |  |  |  | 116.3 | 106.0 | 116.3 | 111.0 | 111.2 | top |  |
| 18 | Commander's Helm of the Tiger (10379, suffix 720) | 115.6 |  |  |  | 115.6 | 107.4 | 115.6 | 107.5 | 108.4 | top |  |
| 19 | Imperial Plate Helm (12427) | 100.6 |  |  | 14.3 | 114.8 | 109.3 | 114.8 | 111.8 | 108.2 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 20 | Lightforge Helm (16727) | 111.1 |  |  | 2.0 | 113.1 | 105.7 | 113.1 | 108.0 | 105.3 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Heroic Skullcap of the Tiger (14935, suffix 717) | 110.5 |  |  |  | 110.5 | 102.7 | 110.5 | 102.7 | 103.5 | top |  |
| 22 | Glorious Headdress of the Tiger (14969, suffix 717) | 110.0 |  |  |  | 110.0 | 102.2 | 110.0 | 102.2 | 103.1 | top |  |
| 23 | Emerald Helm of the Tiger (10279, suffix 717) | 109.4 |  |  |  | 109.4 | 101.6 | 109.4 | 101.7 | 102.6 | top |  |
| 24 | Dinofrill Casque (280019) | 108.3 |  |  |  | 108.3 | 99.8 | 108.3 | 102.7 | 103.8 | top |  |
| 25 | Tattered Leather Hood (18698) | 57.2 |  |  |  | 57.2 | 107.7 | 57.3 | 54.7 | 54.6 | top |  |
| 32 | Enchanted Thorium Helm (12620) | 102.5 |  |  |  | 102.5 | 94.4 | 102.5 | 93.8 | 94.8 | guide |  |
| 40 | Shadowcraft Cap (16707) | 85.2 |  |  | 12.1 | 97.3 | 88.8 | 97.3 | 92.4 | 94.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Blessed Plate Helm (250593) | 76.3 |  |  | 17.5 | 93.9 | 90.1 | 93.9 | 90.5 | 87.3 | set partner |  |
| 50 | Beaststalker's Cap (16677) | 80.5 |  |  | 12.1 | 92.7 | 84.4 | 92.6 | 86.5 | 87.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Savage Gladiator Helm (11729) | 92.5 |  |  |  | 92.5 | 84.6 | 92.4 | 88.6 | 88.0 | unvalued: set not in the sim |  |
| 99 | Coif of Elements (16667) | 57.7 |  |  | 2.0 | 59.7 | 56.3 | 59.7 | 57.9 | 55.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Wildheart Cowl (16720) | 38.7 |  |  | 13.5 | 52.1 | 49.8 | 52.1 | 51.4 | 50.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Dreadmist Mask (16698) | 25.0 |  |  | 2.0 | 27.0 | 25.0 | 27.1 | 27.3 | 26.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Devout Crown (16693) | 21.2 |  |  | 2.0 | 23.2 | 21.5 | 23.3 | 23.3 | 22.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Magister's Crown (16686) | 18.8 |  |  | 2.0 | 20.8 | 19.4 | 20.8 | 20.8 | 19.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Twilight Cultist Cowl (20408) | 4.6 |  |  |  | 4.6 | 4.4 | 4.6 | 4.1 | 3.7 | unvalued: set not in the sim |  |
| 199 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (29 of 513 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Beads of Ogre Might (22150) | 36.8 |  |  |  | 36.8 | 91.0 | 37.0 | 36.9 | 36.5 | top, current |  |
| 2 | Horn of Ve'han (275736) | 15.4 |  |  |  | 15.4 | 86.2 | 15.6 | 12.5 | 15.0 | top, guide |  |
| 3 | Star of Mystaria (12103) | 9.9 |  |  |  | 9.9 | 82.2 | 10.0 | 9.9 | 9.4 | top |  |
| 4 | Sentimental Locket (276740) | 20.4 |  |  |  | 20.4 | 75.7 | 20.5 | 20.1 | 20.1 | top |  |
| 5 | Pendant of Celerity (22340) | 19.9 |  |  |  | 19.9 | 73.6 | 20.0 | 17.3 | 19.3 | top, guide |  |
| 6 | Amulet of the Darkmoon (19491) | 72.7 |  |  |  | 72.7 | 65.5 | 72.7 | 68.7 | 72.1 | top, guide |  |
| 7 | Everstaring Abomination Eye (284097) | 16.1 |  |  |  | 16.1 | 70.8 | 16.2 | 16.4 | 15.7 | top |  |
| 8 | Nacreous Shell Necklace (22403) | 11.4 |  |  |  | 11.4 | 66.8 | 11.6 | 11.6 | 11.1 | top |  |
| 9 | Mark of Fordring (15411) | 58.2 |  |  |  | 58.2 | 56.3 | 58.2 | 57.9 | 58.7 | top, guide |  |
| 10 | Artifact Seeker's Pendant (277202) | 54.3 |  |  |  | 54.3 | 49.6 | 54.3 | 53.1 | 54.1 | top |  |
| 11 | Prismatic Pendant of the Tiger (12048, suffix 698) | 47.8 |  |  |  | 47.8 | 43.9 | 47.8 | 45.4 | 47.5 | top |  |
| 12 | Will of the Martyr (17044) | 45.4 |  |  |  | 45.4 | 42.7 | 45.4 | 45.9 | 45.4 | top, guide |  |
| 13 | Imperial Jewel (11933) | 45.5 |  |  |  | 45.5 | 42.9 | 45.5 | 45.9 | 45.5 | top |  |
| 14 | Vermilion Necklace of the Tiger (12027, suffix 696) | 45.1 |  |  |  | 45.1 | 41.3 | 45.1 | 42.7 | 44.9 | top |  |
| 15 | Granite Necklace of the Tiger (12036, suffix 696) | 45.1 |  |  |  | 45.1 | 41.3 | 45.1 | 42.7 | 44.9 | top |  |
| 16 | Jungle Necklace of the Tiger (12046, suffix 695) | 43.3 |  |  |  | 43.3 | 39.7 | 43.3 | 41.1 | 43.1 | top |  |
| 17 | Emberfury Talisman (12929) | 40.9 |  |  |  | 40.9 | 38.9 | 40.9 | 40.5 | 41.1 | top |  |
| 18 | Selenium Chain of the Tiger (12025, suffix 693) | 40.6 |  |  |  | 40.6 | 37.2 | 40.6 | 38.4 | 40.4 | top |  |
| 19 | Quicksilver Pendant of Strength (12026, suffix 307) | 40.2 |  |  |  | 40.2 | 38.4 | 40.2 | 40.2 | 40.3 | top |  |
| 19 | Quicksilver Pendant of the Tiger (12026, suffix 693) | 40.6 |  |  |  | 40.6 | 37.2 | 40.6 | 38.4 | 40.4 | top |  |
| 20 | Marble Necklace of the Tiger (12034, suffix 693) | 40.6 |  |  |  | 40.6 | 37.2 | 40.6 | 38.4 | 40.4 | top |  |
| 21 | Obsidian Pendant of the Tiger (12035, suffix 693) | 40.6 |  |  |  | 40.6 | 37.2 | 40.6 | 38.4 | 40.4 | top |  |
| 22 | Swamp Pendant of the Tiger (12045, suffix 693) | 40.6 |  |  |  | 40.6 | 37.2 | 40.6 | 38.4 | 40.4 | top |  |
| 23 | Abyssal War Beads (20695) | 39.6 |  |  |  | 39.6 | 36.8 | 39.6 | 40.3 | 39.5 | top |  |
| 24 | Fire Opal Necklace of the Tiger (11946, suffix 692) | 38.8 |  |  |  | 38.8 | 35.6 | 38.8 | 36.9 | 38.6 | top |  |
| 25 | Sentinel's Medallion (19538) | 38.5 |  |  |  | 38.5 | 33.6 | 38.5 | 35.5 | 38.1 | top |  |
| 26 | Stormpike Soldier's Pendant (19097) | 37.3 |  |  |  | 37.3 | 34.6 | 37.3 | 38.0 | 37.2 | top |  |
| 56 | Medallion of Grand Marshal Morris (13091) | 12.2 |  |  |  | 12.2 | 9.1 | 12.2 | 6.5 | 12.1 | guide |  |
| 59 | Lei of Lilies (1315) | 11.1 |  |  |  | 11.1 | 10.0 | 11.1 | 11.6 | 11.1 | unvalued: unmodelled use |  |

## shoulder (42 of 1748 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Highlander's Plate Spaulders (20057) | 142.1 |  |  | 11.1 | 153.2 | 142.7 | 153.2 | 145.6 | 144.7 | top |  |
| 2 | Highlander's Lamellar Spaulders (20058) | 136.5 |  |  | 11.1 | 147.7 | 137.7 | 147.6 | 139.8 | 139.2 | top |  |
| 3 | Spaulders of Containment (287022) | 137.2 |  |  |  | 137.2 | 126.5 | 137.2 | 130.0 | 130.9 | top, current |  |
| 4 | Lightforge Spaulders (16729) | 85.8 |  |  | 2.0 | 87.8 | 132.9 | 87.9 | 83.2 | 80.6 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Truestrike Shoulders (12927) | 50.4 |  |  |  | 50.4 | 132.0 | 50.6 | 49.5 | 48.1 | top, guide |  |
| 6 | Theramore Spaulders (271959) | 131.2 |  |  |  | 131.2 | 124.4 | 131.2 | 127.6 | 123.5 | top |  |
| 7 | Spaulders of Heroism (226858) | 112.4 |  |  | 12.7 | 125.0 | 116.8 | 125.0 | 118.9 | 117.3 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Hermit's Pauldron (275737) | 51.6 |  |  |  | 51.6 | 122.5 | 51.7 | 49.0 | 47.3 | top |  |
| 9 | Pauldrons of Heroism (226867) | 109.8 |  |  | 12.7 | 122.5 | 113.7 | 122.5 | 113.7 | 114.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Savage Gladiator Shoulders (277117) | 67.5 |  |  |  | 67.5 | 119.8 | 67.6 | 65.9 | 63.5 | top, guide: set not in the sim |  |
| 11 | Highlander's Leather Shoulders (20059) | 105.0 |  |  | 11.1 | 116.2 | 107.3 | 116.1 | 110.6 | 111.9 | top |  |
| 12 | Spaulders of Valor (16733) | 101.0 |  |  | 14.2 | 115.3 | 107.3 | 115.2 | 107.6 | 108.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Theramore Epaulets (271956) | 114.0 |  |  |  | 114.0 | 104.3 | 114.0 | 105.4 | 109.2 | top |  |
| 14 | Wyrmhide Spaulders (12082) | 24.4 |  |  |  | 24.4 | 107.8 | 24.6 | 23.1 | 22.3 | top |  |
| 15 | Slamshot Shoulders (13166) | 81.4 |  |  |  | 81.4 | 104.7 | 81.5 | 78.4 | 74.4 | top |  |
| 16 | Theramore Pauldrons (271955) | 102.0 |  |  |  | 102.0 | 92.8 | 102.0 | 94.7 | 99.5 | top |  |
| 17 | Theramore Mantle (271957) | 98.4 |  |  |  | 98.4 | 93.3 | 98.4 | 94.7 | 90.7 | top |  |
| 18 | Highlander's Lizardhide Shoulders (20060) | 94.0 |  |  | 3.0 | 97.0 | 89.7 | 97.0 | 92.9 | 92.9 | top |  |
| 19 | Ebonsteel Spaulders (12557) | 96.2 |  |  |  | 96.2 | 89.4 | 96.2 | 90.2 | 87.9 | top, guide |  |
| 20 | Bile-etched Spaulders (18384) | 95.3 |  |  |  | 95.3 | 89.0 | 95.3 | 87.5 | 88.3 | top |  |
| 21 | Death's Clutch (14503) | 66.8 |  |  |  | 66.8 | 95.2 | 66.8 | 63.6 | 64.4 | top |  |
| 22 | Black Dragonscale Shoulders (15051) | 77.1 |  |  | 17.8 | 94.9 | 90.6 | 94.9 | 92.8 | 90.9 | top |  |
| 23 | Hyperion Pauldrons of the Tiger (10390, suffix 707) | 94.1 |  |  |  | 94.1 | 87.7 | 94.1 | 87.3 | 87.3 | top |  |
| 24 | Highlander's Mail Pauldrons (20056) | 90.6 |  |  | 3.0 | 93.6 | 86.7 | 93.6 | 89.5 | 88.8 | top |  |
| 25 | Exalted Epaulets of the Tiger (14981, suffix 707) | 93.6 |  |  |  | 93.6 | 87.2 | 93.6 | 86.8 | 86.9 | top |  |
| 26 | Commander's Pauldrons of the Tiger (10383, suffix 707) | 93.1 |  |  |  | 93.1 | 86.7 | 93.1 | 86.4 | 86.5 | top |  |
| 27 | Bulky Iron Spaulders (18493) | 91.1 |  |  |  | 91.1 | 84.8 | 91.1 | 83.5 | 84.2 | top |  |
| 28 | Highlander's Chain Pauldrons (20055) | 79.4 |  |  | 11.1 | 90.6 | 82.5 | 90.5 | 84.1 | 85.4 | top |  |
| 29 | Wyrmslayer Spaulders (13066) | 89.7 |  |  |  | 89.7 | 83.5 | 89.6 | 85.0 | 83.6 | top |  |
| 34 | Imperial Plate Shoulders (12428) | 72.2 |  |  | 14.3 | 86.5 | 82.6 | 86.5 | 83.9 | 81.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 50 | Shadowcraft Spaulders (16708) | 59.8 |  |  | 12.1 | 71.9 | 76.2 | 71.9 | 66.1 | 69.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Beaststalker's Mantle (16679) | 58.5 |  |  | 12.1 | 70.6 | 65.1 | 70.6 | 66.6 | 66.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Blessed Plate Pauldrons (250586) | 51.9 |  |  | 17.5 | 69.4 | 66.7 | 69.4 | 66.7 | 64.1 | set partner |  |
| 64 | Defias Enforcer's Shoulderpads (276741) | 69.2 |  |  |  | 69.2 | 65.6 | 69.2 | 68.7 | 67.7 | unvalued: set not in the sim |  |
| 65 | Sentinel's Pauldrons (250577) | 67.8 |  |  |  | 67.8 | 61.8 | 67.8 | 59.2 | 62.3 | guide |  |
| 90 | Stormshroud Shoulders (15058) | 54.7 |  |  | 5.6 | 60.3 | 55.7 | 60.3 | 53.0 | 58.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 106 | Pauldrons of Elements (16669) | 48.9 |  |  | 2.0 | 51.0 | 47.8 | 51.0 | 49.2 | 47.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Wildheart Spaulders (16718) | 20.9 |  |  | 13.5 | 34.3 | 32.9 | 34.3 | 33.8 | 32.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Dreadmist Mantle (16701) | 22.7 |  |  | 2.0 | 24.7 | 22.9 | 24.8 | 25.0 | 23.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Magister's Mantle (16689) | 13.2 |  |  | 2.0 | 15.2 | 14.2 | 15.2 | 15.0 | 14.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Devout Mantle (16695) | 10.0 |  |  | 2.0 | 12.0 | 11.4 | 12.1 | 11.7 | 11.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Twilight Cultist Mantle (20406) | 4.2 |  |  |  | 4.2 | 4.1 | 4.2 | 3.8 | 3.4 | unvalued: set not in the sim |  |

## back (29 of 1099 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 45.9 |  |  |  | 45.9 | 99.6 | 46.0 | 45.7 | 44.9 | top, current |  |
| 2 | Stalwart Cloak (272415) | 26.4 |  |  |  | 26.4 | 80.7 | 26.5 | 25.8 | 24.2 | top, guide |  |
| 3 | Arcanoweave Cloak (272411) | 8.5 |  |  |  | 8.5 | 64.5 | 8.7 | 8.0 | 7.7 | top |  |
| 4 | Cloak of the Honor Guard (20073) | 63.9 |  |  |  | 63.9 | 59.5 | 63.9 | 62.9 | 63.0 | top |  |
| 5 | Cloak of Flames (3475) | 7.4 |  |  |  | 7.4 | 63.0 | 7.5 | 6.3 | 6.2 | top |  |
| 6 | Shroud of Domination (22337) | 57.8 |  |  |  | 57.8 | 54.6 | 57.8 | 57.8 | 57.1 | top |  |
| 7 | Stoneskin Gargoyle Cape (13397) | 55.9 |  |  |  | 55.9 | 51.1 | 55.8 | 53.9 | 54.2 | top, guide |  |
| 8 | Pale Moon Cloak (18734) | 41.2 |  |  |  | 41.2 | 55.5 | 41.2 | 41.3 | 40.4 | top |  |
| 9 | Cape of the Black Baron (13340) | 53.6 |  |  |  | 53.6 | 48.6 | 53.6 | 49.7 | 52.6 | top |  |
| 10 | Phantasmal Cloak (18689) | 52.8 |  |  |  | 52.8 | 49.7 | 52.8 | 52.3 | 51.1 | top |  |
| 11 | Fel Cape (279269) | 50.0 |  |  |  | 50.0 | 47.4 | 50.0 | 50.0 | 49.6 | top, guide |  |
| 12 | Horseman's Unyielding Shroud (284100) | 48.6 |  |  |  | 48.6 | 45.6 | 48.6 | 48.8 | 47.9 | top, unvalued: set not in the sim |  |
| 13 | Cloak of the Tidemistress (276737) | 22.4 |  |  |  | 22.4 | 48.7 | 22.4 | 22.1 | 20.7 | top, guide |  |
| 14 | Master's Cloak of the Tiger (10249, suffix 696) | 48.0 |  |  |  | 48.0 | 44.0 | 47.9 | 45.2 | 47.1 | top |  |
| 15 | Adventurer's Cape of the Tiger (10258, suffix 696) | 48.0 |  |  |  | 48.0 | 44.0 | 47.9 | 45.2 | 47.1 | top |  |
| 16 | Masterwork Cape of the Tiger (10267, suffix 696) | 48.0 |  |  |  | 48.0 | 44.0 | 47.9 | 45.2 | 47.1 | top |  |
| 17 | Supreme Cape of the Tiger (15437, suffix 696) | 48.0 |  |  |  | 48.0 | 44.0 | 47.9 | 45.2 | 47.1 | top |  |
| 18 | Predator's Shroud (287044) | 47.8 |  |  |  | 47.8 | 43.2 | 47.7 | 46.0 | 46.8 | top |  |
| 19 | Shifting Cloak (18511) | 47.1 |  |  |  | 47.1 | 39.4 | 47.1 | 36.5 | 45.3 | top, guide |  |
| 20 | Windserpent Scaled Cloak (284866) | 21.5 |  |  |  | 21.5 | 47.0 | 21.5 | 18.7 | 20.6 | top |  |
| 21 | Shadewood Cloak (18328) | 46.9 |  |  |  | 46.9 | 44.2 | 46.9 | 46.8 | 46.2 | top |  |
| 22 | Chromatic Cloak (18509) | 46.8 |  |  |  | 46.8 | 44.1 | 46.8 | 45.8 | 46.2 | top |  |
| 23 | Blackveil Cape (11626) | 44.5 |  |  |  | 44.5 | 40.0 | 44.4 | 40.8 | 43.6 | top |  |
| 24 | Tattered Hakkari Cape (20219) | 43.7 |  |  |  | 43.7 | 41.1 | 43.7 | 43.8 | 43.1 | top |  |
| 25 | High Councillor's Cloak of the Tiger (10138, suffix 693) | 43.4 |  |  |  | 43.4 | 39.8 | 43.4 | 40.9 | 42.6 | top |  |
| 28 | Eternal Cloak of the Tiger (14331, suffix 693) | 43.4 |  |  |  | 43.4 | 39.8 | 43.4 | 40.9 | 42.6 | top |  |
| 42 | Stormpike Soldier's Cloak (19084) | 42.8 |  |  |  | 42.8 | 40.2 | 42.8 | 43.0 | 42.2 | top |  |
| 43 | Shadow Prowler's Cloak (22269) | 42.6 |  |  |  | 42.6 | 37.3 | 42.5 | 38.9 | 41.4 | guide |  |
| 73 | Redoubt Cloak (18495) | 23.1 |  |  |  | 23.1 | 19.6 | 23.1 | 19.2 | 22.3 | guide |  |

## chest (41 of 2442 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Heroism (226862) | 160.7 |  |  | 12.7 | 173.4 | 218.7 | 173.5 | 165.6 | 162.7 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Chestguard of Heroism (226872) | 156.5 |  |  | 12.7 | 169.2 | 156.4 | 169.2 | 156.6 | 158.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Breastplate of the Chromatic Flight (12895) | 168.5 |  |  |  | 168.5 | 154.9 | 168.5 | 156.1 | 157.6 | top, guide |  |
| 4 | Timbermaw Tunic (252484) | 163.6 |  |  |  | 163.6 | 153.7 | 163.6 | 157.4 | 160.9 | top |  |
| 5 | Burnished Pridescales (280073) | 108.9 |  |  |  | 108.9 | 159.5 | 109.1 | 104.2 | 99.4 | top, guide |  |
| 6 | Savage Gladiator Chain (11726) | 158.3 |  |  |  | 158.3 | 148.7 | 158.3 | 152.3 | 153.2 | top, guide: set not in the sim |  |
| 7 | Dawn Armor (252483) | 111.4 |  |  |  | 111.4 | 157.1 | 111.5 | 100.6 | 107.9 | top, guide |  |
| 8 | Furbolg Rib Protector (280084) | 80.4 |  |  |  | 80.4 | 156.9 | 80.5 | 73.2 | 74.4 | top |  |
| 9 | Onyxia Scale Breastplate (15141) | 155.7 |  |  |  | 155.7 | 145.4 | 155.7 | 147.4 | 147.6 | top |  |
| 10 | Breastplate of Valor (16730) | 133.3 |  |  | 14.2 | 147.5 | 138.4 | 147.5 | 140.8 | 137.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Cutthroat Chestguard (276739) | 84.0 |  |  |  | 84.0 | 135.4 | 84.1 | 82.1 | 79.0 | top |  |
| 12 | Breastplate of Bloodthirst (12757) | 131.6 |  |  |  | 131.6 | 123.7 | 131.6 | 123.8 | 129.0 | top |  |
| 13 | Hyperion Armor of the Tiger (10384, suffix 723) | 130.7 |  |  |  | 130.7 | 121.6 | 130.7 | 121.1 | 121.4 | top |  |
| 14 | Exalted Harness of the Tiger (14975, suffix 723) | 130.7 |  |  |  | 130.7 | 121.6 | 130.7 | 121.1 | 121.4 | top |  |
| 15 | Robes of Dark Summons (280057) | 29.3 |  |  |  | 29.3 | 128.5 | 29.6 | 29.0 | 27.6 | top |  |
| 16 | Silithid Queen's Husk (286590) | 128.2 |  |  |  | 128.2 | 121.8 | 128.2 | 123.7 | 119.3 | top |  |
| 17 | Ogre Forged Hauberk (18530) | 127.7 |  |  |  | 127.7 | 118.4 | 127.7 | 120.2 | 122.3 | top |  |
| 18 | Blessed Plate Chest (250594) | 107.8 |  |  | 17.5 | 125.4 | 120.1 | 125.4 | 121.0 | 117.1 | top |  |
| 19 | Commander's Armor of the Tiger (10378, suffix 720) | 124.9 |  |  |  | 124.9 | 116.2 | 124.8 | 115.6 | 115.8 | top |  |
| 20 | Shadowcraft Tunic (16721) | 76.1 |  |  | 12.1 | 88.2 | 124.6 | 88.3 | 81.1 | 84.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Heroic Armor of the Tiger (14931, suffix 720) | 124.2 |  |  |  | 124.2 | 115.6 | 124.2 | 115.1 | 115.3 | top |  |
| 22 | Glorious Breastplate of the Tiger (14966, suffix 720) | 123.5 |  |  |  | 123.5 | 115.0 | 123.5 | 114.5 | 114.8 | top |  |
| 23 | Imperial Plate Chest (12422) | 108.9 |  |  | 14.3 | 123.2 | 117.3 | 123.2 | 119.2 | 114.9 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 24 | Lightforge Breastplate (16726) | 120.6 |  |  | 2.0 | 122.6 | 116.3 | 122.6 | 118.0 | 113.2 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Kromcrush's Chestplate (18503) | 122.0 |  |  |  | 122.0 | 113.5 | 122.0 | 110.2 | 110.7 | top |  |
| 26 | Skul's Cold Embrace (13394) | 121.7 |  |  |  | 121.7 | 113.8 | 121.8 | 113.8 | 112.6 | top |  |
| 29 | Beaststalker's Tunic (16674) | 104.7 |  |  | 12.1 | 116.8 | 107.5 | 116.8 | 109.6 | 110.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Tombstone Breastplate (13944) | 115.3 |  |  |  | 115.3 | 110.7 | 115.3 | 113.7 | 113.5 | top |  |
| 34 | Enchanted Thorium Breastplate (12618) | 113.2 |  |  |  | 113.2 | 104.6 | 113.2 | 103.5 | 103.6 | guide |  |
| 35 | Black Dragonscale Breastplate (15050) | 94.9 |  |  | 17.8 | 112.8 | 107.4 | 112.8 | 109.5 | 107.5 | set partner |  |
| 36 | Ornate Adamantium Breastplate (15413) | 112.1 |  |  |  | 112.1 | 103.7 | 112.1 | 100.4 | 100.3 | guide |  |
| 53 | Defias Enforcer's Chest (287020) | 101.4 |  |  |  | 101.4 | 92.3 | 101.4 | 95.4 | 98.6 | unvalued: set not in the sim |  |
| 79 | Bloodmail Hauberk (14611) | 76.1 |  |  | 16.3 | 92.4 | 86.0 | 92.4 | 83.6 | 86.6 | set partner |  |
| 103 | Stormshroud Armor (15056) | 72.5 |  |  | 5.6 | 78.2 | 74.2 | 78.2 | 69.6 | 76.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 140 | Vest of Elements (16666) | 47.2 |  |  | 2.0 | 49.2 | 46.2 | 49.3 | 46.7 | 44.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Wildheart Vest (16706) | 28.2 |  |  | 13.5 | 41.7 | 39.7 | 41.7 | 40.9 | 39.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Dragonscale Breastplate (8367) | 37.6 |  |  |  | 37.6 | 34.6 | 37.6 | 34.6 | 32.7 | unvalued: unmodelled use |  |
| 188 | Dreadmist Robe (16700) | 29.5 |  |  | 2.0 | 31.5 | 28.7 | 31.5 | 31.4 | 30.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 215 | Devout Robe (16690) | 22.6 |  |  | 2.0 | 24.6 | 22.8 | 24.6 | 24.5 | 23.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Magister's Robes (16688) | 19.2 |  |  | 2.0 | 21.2 | 19.8 | 21.3 | 21.0 | 20.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 261 | Twilight Cultist Robe (20407) | 5.6 |  |  |  | 5.6 | 5.4 | 5.6 | 5.0 | 4.5 | unvalued: set not in the sim |  |

## wrist (36 of 1517 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleborn Armbraces (12936) | 51.1 |  |  |  | 51.1 | 105.9 | 51.2 | 48.2 | 47.1 | top, guide |  |
| 2 | Spike Crested Bracers (280061) | 55.5 |  |  |  | 55.5 | 103.1 | 55.6 | 53.5 | 51.2 | top, guide |  |
| 3 | Berserker Bracers (19578) | 101.5 |  |  |  | 101.5 | 94.8 | 101.5 | 97.4 | 96.6 | top, current |  |
| 4 | Gargantuan Wristguards (280010) | 57.4 |  |  |  | 57.4 | 99.2 | 57.5 | 55.4 | 53.0 | top, guide |  |
| 5 | Blackmist Armguards (12966) | 35.1 |  |  |  | 35.1 | 89.0 | 35.2 | 34.8 | 33.6 | top |  |
| 6 | Bracers of Heroism (226863) | 75.9 |  |  | 12.7 | 88.6 | 83.4 | 88.6 | 85.6 | 84.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Berserker Bracers (19580) | 88.5 |  |  |  | 88.5 | 82.8 | 88.5 | 85.0 | 84.4 | top |  |
| 8 | Slashclaw Bracers (13211) | 33.5 |  |  |  | 33.5 | 86.7 | 33.6 | 30.7 | 30.8 | top, guide |  |
| 9 | Time-Forgotten Bindings (287041) | 27.4 |  |  |  | 27.4 | 81.7 | 27.5 | 26.5 | 24.8 | top |  |
| 10 | Wristguards of Heroism (226865) | 67.7 |  |  | 12.7 | 80.4 | 75.2 | 80.4 | 76.2 | 76.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Forest Stalker's Bracers (19587) | 79.4 |  |  |  | 79.4 | 72.0 | 79.4 | 74.6 | 77.7 | top |  |
| 12 | Vambraces of the Sadist (13400) | 76.2 |  |  |  | 76.2 | 73.0 | 76.2 | 74.0 | 72.7 | top, guide |  |
| 13 | Gordok Bracers of Power (18533) | 74.4 |  |  |  | 74.4 | 70.6 | 74.4 | 72.3 | 70.2 | top |  |
| 14 | Bracers of Valor (16735) | 59.8 |  |  | 14.2 | 74.0 | 69.6 | 74.0 | 70.6 | 70.1 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Blessed Plate Bracers (250590) | 54.4 |  |  | 17.5 | 72.0 | 69.2 | 72.0 | 70.3 | 68.6 | top |  |
| 16 | Black Steel Bindings (22205) | 69.8 |  |  |  | 69.8 | 64.9 | 69.8 | 66.5 | 65.9 | top, guide |  |
| 17 | Forest Stalker's Bracers (19589) | 68.5 |  |  |  | 68.5 | 62.0 | 68.5 | 64.2 | 66.9 | top |  |
| 18 | Fel Hardened Bracers (18754) | 67.6 |  |  |  | 67.6 | 63.2 | 67.6 | 64.0 | 63.4 | top |  |
| 19 | Emberplate Armguards of the Tiger (11767, suffix 696) | 67.3 |  |  |  | 67.3 | 62.0 | 67.3 | 62.1 | 63.0 | top |  |
| 20 | Officer's Wristguards (250581) | 66.3 |  |  |  | 66.3 | 61.8 | 66.3 | 63.3 | 62.8 | top |  |
| 21 | Windtalker's Wristguards (19582) | 65.7 |  |  |  | 65.7 | 62.2 | 65.7 | 64.6 | 63.0 | top |  |
| 22 | Vigorsteel Vambraces (13951) | 52.9 |  |  |  | 52.9 | 65.2 | 52.9 | 49.7 | 48.5 | top |  |
| 23 | Imperial Plate Bracers (12425) | 49.5 |  |  | 14.3 | 63.8 | 61.1 | 63.8 | 62.3 | 60.5 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 24 | Lightforge Bracers (16722) | 60.8 |  |  | 2.0 | 62.8 | 58.6 | 62.8 | 60.0 | 58.9 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Hyperion Vambraces of the Tiger (10391, suffix 695) | 61.5 |  |  |  | 61.5 | 57.2 | 61.5 | 57.3 | 57.7 | top |  |
| 26 | Bracers of the Eclipse (18375) | 61.3 |  |  |  | 61.3 | 56.3 | 61.3 | 58.8 | 59.9 | top |  |
| 27 | Commander's Vambraces of the Tiger (10377, suffix 695) | 61.2 |  |  |  | 61.2 | 56.9 | 61.2 | 57.0 | 57.5 | top |  |
| 29 | Beaststalker's Bindings (16681) | 47.2 |  |  | 12.1 | 59.3 | 54.1 | 59.2 | 54.9 | 56.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Wristguards of Renown (22204) | 59.0 |  |  |  | 59.0 | 53.9 | 58.9 | 56.5 | 57.6 | top |  |
| 31 | Windtalker's Wristguards (19583) | 58.1 |  |  |  | 58.1 | 55.1 | 58.1 | 57.1 | 55.8 | top |  |
| 44 | Shadowcraft Bracers (16710) | 40.4 |  |  | 12.1 | 52.5 | 47.7 | 52.5 | 48.7 | 51.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Bindings of Elements (16671) | 20.2 |  |  | 2.0 | 22.2 | 37.8 | 22.3 | 21.3 | 20.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Wildheart Bracers (16714) | 19.3 |  |  | 13.5 | 32.7 | 31.9 | 32.7 | 32.1 | 31.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | Dreadmist Bracers (16703) | 14.8 |  |  | 2.0 | 16.8 | 15.5 | 16.8 | 17.0 | 16.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Devout Bracers (16697) | 11.2 |  |  | 2.0 | 13.3 | 12.3 | 13.3 | 13.3 | 12.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Magister's Bindings (16683) | 9.7 |  |  | 2.0 | 11.7 | 10.8 | 11.7 | 11.5 | 11.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (39 of 1881 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Theramore Gauntlets (271940) | 142.9 |  |  |  | 142.9 | 133.7 | 142.9 | 137.2 | 136.0 | top | yes |
| 2 | Gauntlets of Heroism (226861) | 121.1 |  |  | 12.7 | 133.8 | 128.2 | 133.8 | 130.8 | 128.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Voone's Vice Grips (13963) | 51.7 |  |  |  | 51.7 | 131.4 | 51.9 | 48.1 | 47.8 | top, guide |  |
| 4 | Theramore Gauntlets (271941) | 122.1 |  |  |  | 122.1 | 114.1 | 122.1 | 117.0 | 116.1 | top |  |
| 5 | Death Grips (18722) | 89.4 |  |  |  | 89.4 | 113.5 | 89.4 | 85.8 | 83.4 | top |  |
| 6 | Heavy Thorium Gauntlets (279264) | 110.9 |  |  |  | 110.9 | 102.5 | 111.0 | 100.5 | 104.2 | top, guide |  |
| 7 | Storm Gauntlets (12632) | 29.4 | 24.0 |  |  | 53.4 | 108.0 | 53.6 | 51.8 | 50.0 | top |  |
| 8 | Gauntlets of Valor (16737) | 92.2 |  |  | 14.2 | 106.4 | 100.3 | 106.4 | 100.5 | 100.8 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Theramore Gloves (271948) | 104.5 |  |  |  | 104.5 | 94.2 | 104.5 | 97.9 | 102.0 | top |  |
| 10 | Reiver Claws (13162) | 103.8 |  |  |  | 103.8 | 99.0 | 103.8 | 100.9 | 98.4 | top, guide |  |
| 11 | Bloodmail Gauntlets (14615) | 85.6 |  |  | 16.3 | 101.9 | 98.1 | 101.9 | 100.1 | 99.0 | top |  |
| 12 | Timbermaw Brawlers (19049) | 99.8 |  |  |  | 99.8 | 92.2 | 99.7 | 96.0 | 97.8 | top |  |
| 13 | Stormshroud Gloves (21278) | 38.1 |  |  | 5.6 | 43.7 | 99.1 | 43.8 | 42.3 | 42.3 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 14 | Handguards of Heroism (226870) | 86.3 |  |  | 12.7 | 99.0 | 90.7 | 99.0 | 87.1 | 92.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Officer's Gloves (250551) | 98.0 |  |  |  | 98.0 | 91.4 | 98.0 | 93.4 | 92.6 | top |  |
| 16 | Gauntlets of Accuracy (18349) | 45.5 |  |  |  | 45.5 | 97.2 | 45.6 | 39.8 | 41.5 | top |  |
| 17 | Gloves of the Dawn (19057) | 95.5 |  |  |  | 95.5 | 90.6 | 95.5 | 92.5 | 89.7 | top |  |
| 18 | Edgemaster's Handguards (14551) | 91.4 |  | 4.1 |  | 95.4 | 87.7 | 95.4 | 87.8 | 89.7 | top, guide |  |
| 19 | Gordok's Handguards (18366) | 95.1 |  |  |  | 95.1 | 91.0 | 95.1 | 92.0 | 89.9 | top |  |
| 20 | Fists of Phalanx (11745) | 95.1 |  |  |  | 95.1 | 90.3 | 95.1 | 92.4 | 89.8 | top |  |
| 21 | Clutchmother's Guards (286618) | 40.5 |  |  |  | 40.5 | 94.3 | 40.6 | 38.1 | 35.3 | top |  |
| 22 | Vice Grips of the Tiger (9640, suffix 701) | 92.4 |  |  |  | 92.4 | 86.4 | 92.4 | 87.1 | 87.4 | top |  |
| 23 | Boneclenched Gauntlets (14525) | 92.3 |  |  |  | 92.3 | 85.7 | 92.3 | 85.3 | 86.4 | top |  |
| 24 | Theramore Gloves (271949) | 90.1 |  |  |  | 90.1 | 81.3 | 90.1 | 84.4 | 87.9 | top |  |
| 25 | Octofinger Gauntlets (280086) | 50.0 |  |  |  | 50.0 | 89.7 | 50.1 | 40.9 | 43.7 | guide |  |
| 26 | Stronghold Gauntlets (12639) | 88.5 |  |  |  | 88.5 | 82.1 | 88.5 | 80.1 | 81.7 | top, guide |  |
| 27 | Hyperion Gauntlets of the Tiger (10386, suffix 707) | 88.2 |  |  |  | 88.2 | 82.1 | 88.2 | 82.1 | 82.6 | top |  |
| 30 | Imperial Plate Gauntlets (250589) | 70.3 |  |  | 14.3 | 84.6 | 80.8 | 84.6 | 82.4 | 79.7 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 37 | Shadowcraft Gloves (16712) | 68.5 |  |  | 12.1 | 80.6 | 74.5 | 80.6 | 76.9 | 78.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Lightforge Gauntlets (16724) | 75.8 |  |  | 2.0 | 77.8 | 73.9 | 77.8 | 75.0 | 72.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Dreadmist Wraps (16705) | 19.9 |  |  | 2.0 | 21.9 | 76.5 | 22.0 | 21.8 | 20.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Gauntlets of Elements (16672) | 23.2 |  |  | 2.0 | 25.2 | 74.7 | 25.3 | 23.4 | 21.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Blessed Plate Gauntlet (250588) | 53.2 |  |  | 17.5 | 70.8 | 67.7 | 70.8 | 68.8 | 66.1 | set partner |  |
| 90 | Beaststalker's Gloves (16676) | 52.7 |  |  | 12.1 | 64.8 | 59.4 | 64.8 | 60.2 | 61.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Savage Gladiator Grips (11730) | 60.9 |  |  |  | 60.9 | 55.7 | 60.9 | 57.7 | 57.5 | unvalued: set not in the sim |  |
| 125 | Gloves of Holy Might (867) | 46.2 |  |  |  | 46.2 | 44.9 | 46.2 | 45.2 | 45.4 | guide |  |
| 170 | Wildheart Gloves (16717) | 8.6 |  |  | 13.5 | 22.0 | 21.7 | 22.0 | 21.2 | 20.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Magister's Gloves (16684) | 14.3 |  |  | 2.0 | 16.3 | 15.2 | 16.3 | 16.3 | 15.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Devout Gloves (16692) | 13.8 |  |  | 2.0 | 15.8 | 14.7 | 15.9 | 15.8 | 15.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (34 of 1755 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Brigam Girdle (13142) | 86.2 |  |  |  | 86.2 | 137.5 | 86.3 | 83.7 | 80.5 | top, guide |  |
| 2 | Highlander's Plate Girdle (20041) | 112.2 |  |  | 11.1 | 123.4 | 118.4 | 123.4 | 120.4 | 118.4 | top |  |
| 3 | Valiant's Waistguard (272403) | 121.8 |  |  |  | 121.8 | 111.6 | 121.8 | 113.5 | 115.6 | top, current |  |
| 4 | Belt of Heroism (226864) | 101.9 |  |  | 12.7 | 114.6 | 107.4 | 114.6 | 109.7 | 108.8 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Highlander's Lamellar Girdle (20042) | 102.4 |  |  | 11.1 | 113.6 | 109.3 | 113.6 | 110.4 | 108.6 | top |  |
| 6 | Waistguard of Heroism (226866) | 94.9 |  |  | 12.7 | 107.6 | 99.9 | 107.6 | 99.9 | 101.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Belt of Valor (16736) | 91.3 |  |  | 14.2 | 105.5 | 98.2 | 105.5 | 98.0 | 100.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Marksman's Girdle (22232) | 54.8 |  |  |  | 54.8 | 105.0 | 54.9 | 47.9 | 51.0 | top |  |
| 9 | Highlander's Chain Girdle (20043) | 93.7 |  |  | 11.1 | 104.9 | 100.8 | 104.9 | 103.3 | 102.3 | top |  |
| 10 | Omokk's Girth Restrainer (13959) | 101.9 |  |  |  | 101.9 | 97.5 | 101.9 | 99.1 | 97.2 | top, guide |  |
| 11 | Might of the Timbermaw (19044) | 98.7 |  |  |  | 98.7 | 91.3 | 98.7 | 95.0 | 97.0 | top |  |
| 12 | Highlander's Leather Girdle (20045) | 86.8 |  |  | 11.1 | 98.0 | 94.3 | 98.0 | 96.7 | 96.1 | top |  |
| 13 | Bloodmail Belt (14614) | 81.1 |  |  | 16.3 | 97.4 | 91.0 | 97.4 | 93.4 | 94.2 | top |  |
| 14 | Handcrafted Mastersmith Girdle (13502) | 96.9 |  |  |  | 96.9 | 90.3 | 96.9 | 90.7 | 89.1 | top, guide |  |
| 15 | Stormpike Plate Girdle (19091) | 95.8 |  |  |  | 95.8 | 89.8 | 95.8 | 91.6 | 90.5 | top |  |
| 16 | Officer's Waistguard (250571) | 94.0 |  |  |  | 94.0 | 87.3 | 94.0 | 89.6 | 89.0 | top, guide |  |
| 17 | Cliff Walker's Cinch (260184) | 93.9 |  |  |  | 93.9 | 87.8 | 93.9 | 89.8 | 89.0 | top |  |
| 18 | Girdle of the Dawn (19051) | 91.3 |  |  |  | 91.3 | 86.6 | 91.3 | 88.8 | 86.4 | top |  |
| 19 | Lightforge Belt (16723) | 64.2 |  |  | 2.0 | 66.2 | 90.9 | 66.2 | 63.7 | 61.1 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Blessed Plate Belt (250592) | 70.9 |  |  | 17.5 | 88.4 | 85.0 | 88.4 | 86.1 | 83.9 | top |  |
| 21 | Highlander's Plate Girdle (20124) | 87.1 |  |  |  | 87.1 | 83.5 | 87.1 | 84.6 | 83.0 | top |  |
| 22 | Highlander's Lamellar Girdle (20106) | 85.4 |  |  |  | 85.4 | 82.0 | 85.4 | 82.6 | 81.3 | top |  |
| 29 | Shadowcraft Belt (16713) | 67.7 |  |  | 12.1 | 79.8 | 73.7 | 79.7 | 76.2 | 78.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Imperial Plate Belt (12424) | 65.3 |  |  | 14.3 | 79.6 | 76.0 | 79.6 | 77.7 | 75.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 32 | Sentinel's Waistguard (250572) | 78.6 |  |  |  | 78.6 | 72.0 | 78.6 | 70.5 | 73.8 | guide |  |
| 50 | Beaststalker's Belt (16680) | 60.5 |  |  | 12.1 | 72.6 | 67.8 | 72.6 | 69.0 | 69.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Girdle of Extracted Answers (276742) | 71.8 |  |  |  | 71.8 | 67.7 | 71.8 | 69.9 | 67.2 | guide |  |
| 92 | Highlander's Mail Girdle (20044) | 54.8 |  |  | 3.0 | 57.8 | 55.5 | 57.8 | 56.3 | 55.2 | set partner |  |
| 100 | Highlander's Lizardhide Girdle (20046) | 47.9 |  |  | 3.0 | 50.9 | 49.0 | 50.9 | 49.6 | 49.0 | set partner |  |
| 110 | Cord of Elements (16673) | 45.4 |  |  | 2.0 | 47.4 | 44.9 | 47.4 | 45.9 | 44.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | Wildheart Belt (16716) | 17.7 |  |  | 13.5 | 31.2 | 29.8 | 31.2 | 30.9 | 29.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | Dreadmist Belt (16702) | 16.8 |  |  | 2.0 | 18.8 | 17.3 | 18.8 | 18.8 | 18.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Magister's Belt (16685) | 11.9 |  |  | 2.0 | 13.9 | 12.9 | 13.9 | 13.7 | 13.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Devout Belt (16696) | 8.7 |  |  | 2.0 | 10.7 | 10.1 | 10.7 | 10.6 | 10.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (37 of 2103 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 155.9 |  |  |  | 155.9 | 262.3 | 156.2 | 150.1 | 147.2 | top, current |  |
| 2 | Sentinel's Plate Legguards (22672) | 182.5 |  |  |  | 182.5 | 229.7 | 182.6 | 177.8 | 173.2 | top, guide |  |
| 3 | Sentinel's Lamellar Legguards (22753) | 162.7 |  |  |  | 162.7 | 211.2 | 162.9 | 157.9 | 153.5 | top |  |
| 4 | Handcrafted Mastersmith Leggings (13498) | 197.2 |  |  |  | 197.2 | 183.9 | 197.2 | 187.2 | 186.4 | top, guide |  |
| 5 | Legplates of Valor (16732) | 177.4 |  |  | 14.2 | 191.6 | 180.5 | 191.6 | 183.8 | 181.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Sentinel's Chain Leggings (22748) | 137.4 |  |  |  | 137.4 | 181.3 | 137.5 | 126.3 | 131.3 | top |  |
| 7 | Legguards of Heroism (226868) | 163.8 |  |  | 12.7 | 176.5 | 165.8 | 176.5 | 166.8 | 165.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Azerothium Legplates (279265) | 174.6 |  |  |  | 174.6 | 162.0 | 174.6 | 166.2 | 164.7 | top, guide |  |
| 9 | Legplates of Heroism (226859) | 155.0 |  |  | 12.7 | 167.7 | 157.8 | 167.7 | 160.6 | 158.7 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Cloudkeeper Legplates (14554) | 157.6 |  |  |  | 157.6 | 145.9 | 157.6 | 148.7 | 148.1 | top |  |
| 11 | Legplates of Reinforced Crystal (280024) | 143.3 |  |  |  | 143.3 | 136.3 | 143.3 | 139.3 | 135.4 | top, guide |  |
| 12 | Eldritch Reinforced Legplates (18380) | 132.4 |  |  |  | 132.4 | 126.0 | 132.4 | 128.3 | 124.6 | top |  |
| 13 | Warbear Woolies (15065) | 131.7 |  |  |  | 131.7 | 121.9 | 131.7 | 126.8 | 129.2 | top |  |
| 14 | Lightforge Legplates (16728) | 126.4 |  |  | 2.0 | 128.4 | 120.4 | 128.4 | 122.3 | 120.1 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Direwing Legguards (13075) | 127.5 |  |  |  | 127.5 | 118.3 | 127.5 | 120.0 | 118.8 | top |  |
| 16 | Sentinel's Leather Pants (22749) | 126.8 |  |  |  | 126.8 | 115.3 | 126.7 | 119.2 | 122.9 | top |  |
| 17 | Blademaster Leggings (12963) | 76.0 |  |  |  | 76.0 | 125.4 | 76.2 | 61.1 | 72.7 | top, guide |  |
| 18 | Plaguehound Leggings (18736) | 77.6 |  |  |  | 77.6 | 124.7 | 77.7 | 69.4 | 74.2 | top |  |
| 19 | Lavacrest Leggings (11802) | 124.6 |  |  |  | 124.6 | 118.3 | 124.6 | 120.7 | 117.0 | top |  |
| 20 | Legguards of the Chromatic Defier (12903) | 124.6 |  |  |  | 124.6 | 112.5 | 124.6 | 114.8 | 118.5 | top |  |
| 21 | Hyperion Legplates of the Tiger (10389, suffix 723) | 124.5 |  |  |  | 124.5 | 115.7 | 124.4 | 115.6 | 116.4 | top |  |
| 22 | Sentinel's Lizardhide Pants (22750) | 123.5 |  |  |  | 123.5 | 114.8 | 123.5 | 120.0 | 119.4 | top |  |
| 23 | Legplates of Vigilance (22328) | 74.8 |  |  |  | 74.8 | 123.3 | 74.9 | 61.7 | 66.0 | top, guide |  |
| 25 | Imperial Plate Leggings (12429) | 105.4 |  |  | 14.3 | 119.7 | 113.9 | 119.7 | 116.3 | 112.3 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 27 | Bloodmail Legguards (14612) | 103.0 |  |  | 16.3 | 119.3 | 111.6 | 119.3 | 114.6 | 114.4 | set partner |  |
| 31 | Black Dragonscale Leggings (15052) | 98.1 |  |  | 17.8 | 115.9 | 110.3 | 115.9 | 112.8 | 111.0 | set partner |  |
| 35 | Savage Gladiator Leggings (11728) | 107.9 |  |  |  | 107.9 | 98.8 | 107.9 | 102.1 | 103.1 | unvalued: set not in the sim |  |
| 45 | Beaststalker's Pants (16678) | 93.3 |  |  | 12.1 | 105.4 | 96.4 | 105.4 | 97.0 | 100.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Defias Enforcer's Legguards (276746) | 53.2 |  |  |  | 53.2 | 102.7 | 53.3 | 46.0 | 50.0 | unvalued: set not in the sim |  |
| 55 | Blessed Plate Leggings (250591) | 79.9 |  |  | 17.5 | 97.4 | 92.7 | 97.5 | 94.4 | 90.3 | set partner |  |
| 79 | Shadowcraft Pants (16709) | 72.3 |  |  | 12.1 | 84.4 | 75.9 | 84.3 | 77.9 | 81.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Stormshroud Pants (15057) | 70.7 |  |  | 5.6 | 76.3 | 72.5 | 76.4 | 68.0 | 74.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 96 | Wildheart Kilt (16719) | 60.5 |  |  | 13.5 | 74.0 | 70.4 | 74.0 | 73.4 | 71.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Magister's Leggings (16687) | 21.9 |  |  | 2.0 | 23.9 | 72.9 | 24.1 | 23.7 | 22.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Kilt of Elements (16668) | 34.5 |  |  | 2.0 | 36.5 | 34.4 | 36.5 | 34.1 | 32.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Dreadmist Leggings (16699) | 24.9 |  |  | 2.0 | 27.0 | 24.9 | 27.0 | 27.1 | 25.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 191 | Devout Skirt (16694) | 20.7 |  |  | 2.0 | 22.7 | 21.1 | 22.7 | 22.7 | 21.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (40 of 1752 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleboots of Heroism (226857) | 111.9 |  |  | 12.7 | 124.6 | 174.6 | 124.7 | 121.4 | 117.4 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Furbolg Berserker's Boots (287033) | 155.4 |  |  |  | 155.4 | 144.8 | 155.4 | 146.0 | 146.6 | top, current |  |
| 3 | Sabatons of Heroism (226871) | 98.0 |  |  | 12.7 | 110.6 | 143.5 | 110.7 | 106.0 | 103.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Bloodmail Boots (14616) | 69.6 |  |  | 16.3 | 85.8 | 137.0 | 86.0 | 82.1 | 81.7 | top |  |
| 5 | Highlander's Plate Greaves (20048) | 105.9 |  |  | 11.1 | 117.1 | 109.5 | 117.0 | 111.0 | 110.2 | top |  |
| 6 | Highlander's Lamellar Greaves (20049) | 101.5 |  |  | 11.1 | 112.6 | 105.5 | 112.6 | 106.4 | 105.8 | top |  |
| 7 | Windreaver Greaves (13967) | 56.2 |  |  |  | 56.2 | 106.6 | 56.3 | 49.2 | 51.8 | top, guide |  |
| 8 | Depleted Thorium Sabatons (279263) | 102.7 |  |  |  | 102.7 | 96.9 | 102.8 | 99.6 | 95.4 | top |  |
| 9 | Boots of Valor (16734) | 87.4 |  |  | 14.2 | 101.7 | 95.3 | 101.7 | 96.7 | 95.3 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Sapphiron's Scale Boots (13070) | 100.1 |  |  |  | 100.1 | 93.2 | 100.1 | 95.2 | 93.8 | top, guide |  |
| 11 | Drudge Boots (21532) | 99.8 |  |  |  | 99.8 | 91.0 | 99.7 | 95.3 | 96.8 | top |  |
| 12 | Battlechaser's Greaves (12555) | 99.3 |  |  |  | 99.3 | 92.1 | 99.2 | 93.3 | 93.2 | top |  |
| 13 | Ribsteel Footguards (13259) | 98.3 |  |  |  | 98.3 | 91.0 | 98.3 | 93.2 | 91.6 | top, guide |  |
| 14 | Grimy Metal Boots (18521) | 97.4 |  |  |  | 97.4 | 90.5 | 97.4 | 86.6 | 88.8 | top, guide |  |
| 15 | Lavawalker Greaves (13527) | 71.7 |  |  |  | 71.7 | 95.5 | 71.8 | 66.5 | 64.7 | top |  |
| 16 | Clutchlord's Stompers (275627) | 92.6 |  |  |  | 92.6 | 87.9 | 92.6 | 89.6 | 86.6 | top |  |
| 17 | Officer's Sabatons (250561) | 92.2 |  |  |  | 92.2 | 85.8 | 92.2 | 87.5 | 86.5 | top |  |
| 18 | Exalted Sabatons of the Tiger (14978, suffix 707) | 91.3 |  |  |  | 91.3 | 85.0 | 91.3 | 84.8 | 85.1 | top |  |
| 19 | Hyperion Greaves of the Tiger (10385, suffix 707) | 90.9 |  |  |  | 90.9 | 84.6 | 90.9 | 84.4 | 84.7 | top |  |
| 20 | Imperial Plate Boots (12426) | 76.5 |  |  | 14.3 | 90.7 | 86.6 | 90.7 | 88.1 | 85.1 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 21 | Commander's Boots of the Tiger (10376, suffix 705) | 87.3 |  |  |  | 87.3 | 81.2 | 87.3 | 81.0 | 81.4 | top |  |
| 22 | Highlander's Plate Greaves (20127) | 86.9 |  |  |  | 86.9 | 80.7 | 86.9 | 81.9 | 81.1 | top |  |
| 23 | Blessed Plate Boots (250587) | 69.0 |  |  | 17.5 | 86.6 | 83.1 | 86.6 | 84.1 | 81.7 | top |  |
| 25 | Greaves of Withering Despair (22240) | 31.1 |  |  |  | 31.1 | 85.5 | 31.3 | 29.7 | 27.7 | top |  |
| 26 | Master Cannoneer Boots (13381) | 84.2 |  |  |  | 84.2 | 77.8 | 84.2 | 82.6 | 78.1 | top |  |
| 28 | Savage Gladiator Greaves (11731) | 83.1 |  |  |  | 83.1 | 76.0 | 83.1 | 78.2 | 79.3 | unvalued: set not in the sim |  |
| 30 | Lightforge Boots (16725) | 80.6 |  |  | 2.0 | 82.6 | 77.9 | 82.6 | 79.9 | 76.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Highlander's Leather Boots (20052) | 71.3 |  |  | 11.1 | 82.4 | 76.2 | 82.4 | 78.9 | 79.4 | set partner |  |
| 37 | Shadowcraft Boots (16711) | 57.3 |  |  | 12.1 | 69.4 | 79.5 | 69.4 | 63.9 | 67.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Beaststalker's Boots (16675) | 66.0 |  |  | 12.1 | 78.1 | 71.0 | 78.0 | 71.6 | 74.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Highlander's Chain Greaves (20050) | 63.9 |  |  | 11.1 | 75.0 | 68.6 | 75.0 | 70.2 | 70.9 | set partner |  |
| 72 | Highlander's Lizardhide Boots (20053) | 64.0 |  |  | 3.0 | 66.9 | 61.7 | 66.9 | 64.3 | 64.0 | set partner |  |
| 73 | Highlander's Mail Greaves (20051) | 63.9 |  |  | 3.0 | 66.9 | 60.4 | 66.8 | 62.0 | 62.7 | set partner |  |
| 96 | Defias Enforcer's Prowlers (287021) | 57.5 |  |  |  | 57.5 | 53.9 | 57.5 | 57.4 | 55.9 | unvalued: set not in the sim |  |
| 138 | Boots of Elements (16670) | 37.2 |  |  | 2.0 | 39.2 | 36.0 | 39.2 | 35.1 | 35.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Wildheart Boots (16715) | 20.4 |  |  | 13.5 | 33.9 | 32.4 | 33.9 | 33.4 | 32.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Dreadmist Sandals (16704) | 25.2 |  |  | 2.0 | 27.2 | 25.0 | 27.2 | 27.6 | 26.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 191 | Devout Sandals (16691) | 15.2 |  |  | 2.0 | 17.2 | 15.9 | 17.2 | 17.1 | 16.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 193 | Stormcloth Boots (10039) | 16.2 |  |  |  | 16.2 | 14.9 | 16.2 | 16.4 | 15.5 | unvalued: set not in the sim |  |
| 194 | Magister's Boots (16682) | 14.1 |  |  | 2.0 | 16.1 | 15.0 | 16.1 | 16.0 | 15.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (30 of 795 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 57.2 |  |  |  | 57.2 | 111.0 | 57.4 | 57.2 | 57.3 | top, current |  |
| 2 | Cutthroat's Signet (272408) | 36.1 |  |  |  | 36.1 | 87.9 | 36.2 | 32.9 | 35.4 | top, guide |  |
| 3 | Blackstone Ring (17713) | 31.1 |  |  |  | 31.1 | 85.7 | 31.3 | 31.2 | 30.8 | top, guide |  |
| 4 | Venomvessel Ring (280015) | 14.0 |  |  |  | 14.0 | 74.6 | 14.1 | 14.3 | 13.6 | top, guide |  |
| 5 | Tarnished Elven Ring (18500) | 19.9 |  |  |  | 19.9 | 73.6 | 20.0 | 17.3 | 19.3 | top |  |
| 6 | Rune Band of Wizardry (22339) | 12.3 |  |  |  | 12.3 | 67.6 | 12.5 | 12.5 | 12.0 | top, guide |  |
| 7 | Signet of the Soulless Rider (284102) | 38.3 |  |  |  | 38.3 | 64.7 | 38.4 | 38.2 | 38.2 | top, unvalued: set not in the sim |  |
| 8 | Myrmidon's Signet (2246) | 61.2 |  |  |  | 61.2 | 56.1 | 61.2 | 60.4 | 61.0 | top, current |  |
| 9 | Protector's Band (19514) | 61.2 |  |  |  | 61.2 | 56.0 | 61.2 | 59.0 | 60.9 | top |  |
| 10 | Channeler's Ring (272406) | 3.6 |  |  |  | 3.6 | 59.8 | 3.8 | 3.4 | 3.4 | top |  |
| 11 | Ring of Demonic Guile (18314) | 1.6 |  |  |  | 1.6 | 57.8 | 1.7 | 1.4 | 1.3 | top |  |
| 12 | Magni's Will (12548) | 56.2 |  |  |  | 56.2 | 53.8 | 56.2 | 56.2 | 56.6 | top, guide |  |
| 13 | Painweaver Band (13098) | 52.2 |  |  |  | 52.2 | 50.0 | 52.2 | 52.4 | 52.6 | top, guide |  |
| 14 | Band of the Ogre King (18522) | 52.0 |  |  |  | 52.0 | 48.8 | 52.0 | 52.6 | 52.0 | top, guide |  |
| 15 | Engraved Band (260219) | 51.8 |  |  |  | 51.8 | 49.8 | 51.8 | 51.6 | 52.0 | top |  |
| 16 | Queen Guard's Royal Seal (284282) | 50.8 |  |  |  | 50.8 | 46.7 | 50.8 | 49.2 | 50.6 | top |  |
| 17 | Protector's Band (19516) | 49.9 |  |  |  | 49.9 | 45.7 | 49.9 | 48.1 | 49.7 | top |  |
| 18 | Opal Ring of the Tiger (11980, suffix 699) | 49.6 |  |  |  | 49.6 | 45.4 | 49.6 | 47.0 | 49.3 | top |  |
| 19 | Magma Forged Band (22255) | 48.5 |  |  |  | 48.5 | 43.8 | 48.5 | 46.0 | 48.2 | top |  |
| 20 | Prismatic Band of the Tiger (12017, suffix 698) | 47.8 |  |  |  | 47.8 | 43.9 | 47.8 | 45.4 | 47.5 | top |  |
| 21 | Peridot Circle of the Tiger (11979, suffix 696) | 45.1 |  |  |  | 45.1 | 41.3 | 45.1 | 42.7 | 44.9 | top |  |
| 22 | Vermilion Band of the Tiger (11992, suffix 696) | 45.1 |  |  |  | 45.1 | 41.3 | 45.1 | 42.7 | 44.9 | top |  |
| 23 | Granite Ring of the Tiger (12005, suffix 696) | 45.1 |  |  |  | 45.1 | 41.3 | 45.1 | 42.7 | 44.9 | top |  |
| 24 | Jungle Ring of the Tiger (12016, suffix 696) | 45.1 |  |  |  | 45.1 | 41.3 | 45.1 | 42.7 | 44.9 | top |  |
| 25 | Drakeclaw Band of the Tiger (10795, suffix 695) | 45.0 |  |  |  | 45.0 | 40.6 | 45.0 | 40.5 | 44.8 | top |  |
| 26 | Don Mauricio's Band of Domination (22433) | 42.1 |  |  |  | 42.1 | 40.3 | 42.1 | 42.3 | 42.5 | top |  |
| 27 | Band of Flesh (13373) | 42.3 |  |  |  | 42.3 | 38.9 | 42.3 | 42.0 | 41.6 | top, guide |  |
| 28 | Band of Vigor (18302) | 42.0 |  |  |  | 42.0 | 38.5 | 42.0 | 40.7 | 41.8 | top |  |
| 29 | Ezra's Seal of Authenticity (276396) | 40.6 |  |  |  | 40.6 | 36.3 | 40.6 | 36.1 | 40.3 | guide |  |
| 121 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (60 of 105 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 213.5 |  |  | 213.5 | 213.5 | 213.5 | 213.5 | 213.5 | top, current |  |
| 2 | Adaptive Combat Assistant (272437) | 84.3 | 27.3 |  |  | 111.6 | 103.8 | 111.6 | 105.1 | 108.5 | top, current |  |
| 3 | Royal Seal of Eldre'Thalas (18466) | 67.5 |  |  |  | 67.5 | 63.7 | 67.5 | 65.0 | 64.6 | top, guide |  |
| 4 | Smolderweb's Eye (13213) | 1.6 |  |  |  | 1.6 | 57.9 | 1.8 | 1.4 | 1.3 | top, guide |  |
| 5 | Cleansed Vilebranch Medallion (270275) | 17.1 |  |  |  | 17.1 | 55.8 | 17.2 | 17.0 | 16.9 | top, guide |  |
| 6 | Heart of Wyrmthalak (22321) | 4.0 | 41.5 |  |  | 45.5 | 44.6 | 45.5 | 44.7 | 45.2 | top, guide |  |
| 7 | Behemoth Bones (280065) | 38.9 |  |  |  | 38.9 | 37.1 | 38.9 | 38.9 | 38.9 | top, guide |  |
| 8 | Hand of Justice (11815) | 13.7 | 23.2 |  |  | 36.9 | 36.3 | 36.9 | 36.9 | 36.9 | top, guide |  |
| 9 | Darkmoon Card: Maelstrom (19289) | 0.0 | 35.2 |  |  | 35.2 | 35.2 | 35.2 | 35.2 | 35.2 | top, guide |  |
| 10 | Counterattack Lodestone (18537) | 34.3 |  |  |  | 34.3 | 32.7 | 34.3 | 34.3 | 34.3 | top, guide |  |
| 11 | Lucky Shovelnose Tuft (280060) | 29.5 |  |  |  | 29.5 | 28.1 | 29.5 | 29.5 | 29.5 | top |  |
| 12 | Cannonball Runner (13382) | 0.8 |  |  |  | 0.8 | 28.9 | 0.9 | 0.7 | 0.6 | top, guide: unmodelled use |  |
| 13 | Blackhand's Breadth (13965) | 28.5 |  |  |  | 28.5 | 27.9 | 28.5 | 28.2 | 28.9 | top, guide |  |
| 14 | Vigilance Charm (18370) | 26.8 |  |  |  | 26.8 | 25.6 | 26.8 | 26.8 | 26.8 | top |  |
| 15 | Scalding Flamehoof (280074) | 22.5 |  |  |  | 22.5 | 20.5 | 22.5 | 21.7 | 22.4 | top, guide |  |
| 16 | Thaelemaches' Talisman (276337) | 22.4 |  |  |  | 22.4 | 21.1 | 22.4 | 22.0 | 22.3 | top |  |
| 17 | Bolt's Charged Eyeball (280032) | 0.0 | 18.9 |  |  | 18.9 | 18.9 | 18.9 | 18.9 | 18.9 | top |  |
| 18 | Winds of Tanaris (286556) | 18.4 |  |  |  | 18.4 | 17.5 | 18.4 | 18.3 | 18.3 | top |  |
| 19 | Cleansed Vilebranch Icon (270276) | 16.0 |  |  |  | 16.0 | 15.7 | 16.1 | 15.9 | 16.3 | top |  |
| 20 | Darkmoon Card: Heroism (19287) | 0.0 | 14.6 |  |  | 14.6 | 14.6 | 14.6 | 14.6 | 14.6 | top |  |
| 21 | Talisman of Arathor (20071) | 13.4 |  |  |  | 13.4 | 12.0 | 13.4 | 13.9 | 13.3 | top, guide: unmodelled use |  |
| 22 | Volunteer's Lucky Seal (271906) | 12.4 |  |  |  | 12.4 | 11.0 | 12.4 | 12.6 | 12.2 | top |  |
| 24 | Talisman of Arathor (21117) | 11.1 |  |  |  | 11.1 | 10.0 | 11.1 | 11.6 | 11.1 | unvalued: unmodelled use |  |
| 27 | Glimmering Mithril Insignia (10418) | 7.3 |  |  |  | 7.3 | 7.0 | 7.3 | 6.5 | 5.9 | unvalued: unmodelled use |  |
| 28 | Stormpike Insignia Rank 6 (17904) | 7.2 |  |  |  | 7.2 | 2.6 | 7.2 | -5.9 | 6.0 | unvalued: unmodelled use |  |
| 29 | Defender's Grip Stabilizer (272440) | 5.7 |  |  |  | 5.7 | 2.7 | 5.8 | -2.2 | 5.7 | guide |  |
| 30 | Hyper-Radiant Flame Reflector (18638) | 5.5 |  |  |  | 5.5 | 4.2 | 5.5 | 4.3 | 5.1 | unvalued: unmodelled use |  |
| 32 | Force of Will (11810) | 1.8 | 3.1 |  |  | 4.9 | 4.0 | 4.9 | 2.5 | 4.9 | guide |  |
| 36 | Smotts' Compass (4130) | 3.6 |  |  |  | 3.6 | 1.3 | 3.6 | -2.9 | 3.0 | guide |  |
| 37 | Mark of Tyranny (13966) | 3.6 |  |  |  | 3.6 | 1.3 | 3.6 | -2.9 | 3.0 | guide |  |
| 38 | Stormpike Insignia Rank 3 (17901) | 3.6 |  |  |  | 3.6 | 1.3 | 3.6 | -2.9 | 3.0 | unvalued: unmodelled use |  |
| 39 | Stormpike Insignia Rank 4 (17902) | 3.6 |  |  |  | 3.6 | 1.3 | 3.6 | -2.9 | 3.0 | unvalued: unmodelled use |  |
| 40 | Stormpike Insignia Rank 5 (17903) | 3.6 |  |  |  | 3.6 | 1.3 | 3.6 | -2.9 | 3.0 | unvalued: unmodelled use |  |
| 41 | Arena Grand Master (19024) | 3.6 |  |  |  | 3.6 | 1.3 | 3.6 | -2.9 | 3.0 | guide: unmodelled use |  |
| 42 | The Lion Horn of Stormwind (14557) | 3.5 |  |  |  | 3.5 | 1.6 | 3.5 | -1.3 | 3.5 | guide |  |
| 54 | Heart of Noxxion (17744) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (43 of 730 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Alcor's Sunrazor (14555) | 3.1 | 29.4 |  |  | 32.5 | 31.7 | 32.5 | 31.8 | 32.2 | top, current |  |
| 2 | Pip's Skinner (12709) | 22.9 |  | -25.9 |  | -3.0 | -4.1 | -3.0 | -3.0 | -3.0 | top |  |
| 3 | Iceblade Hacker (13952) | 0.0 | 341.9 | -353.3 |  | -11.5 | -11.5 | -11.5 | -11.5 | -11.5 | top, guide |  |
| 4 | Bonescraper (13368) | 34.3 |  | -56.0 |  | -21.7 | -23.2 | -21.7 | -21.7 | -21.6 | top |  |
| 5 | Dark Whisper Blade (20720) | 10.9 |  | -48.0 |  | -37.1 | -37.9 | -37.0 | -36.7 | -37.0 | top |  |
| 6 | Frightalon (14024) | 22.9 |  | -60.4 |  | -37.6 | -38.6 | -37.6 | -37.6 | -37.6 | top |  |
| 7 | Flurry Axe (871) | 0.0 | 112.5 | -152.6 |  | -40.0 | -40.0 | -40.0 | -40.0 | -40.0 | top |  |
| 8 | Felstriker (12590) | 0.0 | 58.8 | -106.3 |  | -47.6 | -47.6 | -47.6 | -47.6 | -47.6 | top, guide |  |
| 9 | Julie's Dagger (6660) | 0.0 |  | -54.4 |  | -54.4 | -54.4 | -54.4 | -54.4 | -54.4 | top, unvalued: unmodelled chance on hit |  |
| 10 | Blood Talon (12795) | 0.0 | 8.2 | -75.8 |  | -67.6 | -67.6 | -67.6 | -67.6 | -67.6 | top |  |
| 11 | Hookfang Shanker (11635) | 0.0 | 18.5 | -87.2 |  | -68.6 | -68.6 | -68.6 | -68.6 | -68.6 | top |  |
| 12 | Skilled Fighting Blade (12062) | 0.0 |  | -78.5 |  | -78.5 | -78.5 | -78.5 | -78.5 | -78.5 | top |  |
| 13 | King Mosh's Tooth (286613) | 35.0 |  | -114.6 |  | -79.6 | -83.1 | -79.6 | -82.2 | -79.9 | top |  |
| 14 | Scarlet Kris (5267) | 29.4 |  | -114.5 |  | -85.1 | -88.8 | -85.1 | -87.0 | -85.5 | top |  |
| 15 | Darrowspike (13984) | 0.0 | 25.6 | -115.4 |  | -89.8 | -89.8 | -89.8 | -89.8 | -89.8 | top |  |
| 16 | Shadowblade (2163) | 10.7 | 21.2 | -185.2 |  | -153.3 | -98.3 | -153.2 | -154.7 | -153.7 | top |  |
| 17 | Vilerend Slicer (11603) | 0.0 | 33.9 | -133.8 |  | -99.8 | -99.8 | -99.8 | -99.8 | -99.8 | top |  |
| 18 | Tunnelweb Pincer (280085) | 33.9 |  | -134.0 |  | -100.1 | -103.0 | -100.1 | -101.5 | -100.1 | top |  |
| 19 | Tooth of the Matriarch (280021) | 32.6 |  | -134.6 |  | -102.1 | -104.9 | -102.1 | -104.6 | -102.2 | top |  |
| 20 | Sentinel's Blade (19546) | 29.3 |  | -136.4 |  | -107.1 | -110.9 | -107.1 | -109.9 | -107.4 | top |  |
| 21 | Dire Nail of the Tiger (10828, suffix 689) | 34.3 |  | -144.4 |  | -110.2 | -113.0 | -110.2 | -111.9 | -110.4 | top |  |
| 22 | Clever Expeditionary's Spellblade (271928) | 25.0 |  | -136.8 |  | -111.8 | -113.3 | -111.6 | -110.9 | -111.5 | top |  |
| 28 | Silent Fang (13953) | 0.0 |  | -115.4 |  | -115.4 | -115.4 | -115.4 | -115.4 | -115.4 | unvalued: unmodelled chance on hit |  |
| 34 | Enchanted Azsharite Felbane Dagger (10697) | 20.6 |  | -150.5 |  | -129.9 | -130.9 | -129.9 | -129.9 | -129.9 | unvalued: unmodelled use |  |
| 35 | Talon of Tor'Rel (280012) | 23.9 |  | -154.3 |  | -130.4 | -131.8 | -130.4 | -130.2 | -130.5 | guide |  |
| 39 | Mirah's Song (15806) | 40.6 |  | -175.3 |  | -134.7 | -138.1 | -134.7 | -136.9 | -134.9 | guide |  |
| 47 | Ironfoe (11684) | 0.0 | 141.9 | -293.0 |  | -151.1 | -151.1 | -151.1 | -151.1 | -151.1 | guide |  |
| 56 | Ironwood Blade (279259) | 36.4 |  | -247.4 |  | -211.0 | -157.1 | -210.9 | -210.7 | -211.4 | guide |  |
| 60 | Greenhammer (279261) | 29.6 |  | -246.8 |  | -217.2 | -164.4 | -217.1 | -218.7 | -217.8 | guide |  |
| 79 | Scaleguard Scimitar (280022) | 51.9 |  | -253.2 |  | -201.4 | -204.5 | -201.4 | -201.9 | -202.5 | guide |  |
| 84 | Hurd Smasher (13198) | 0.0 |  | -209.1 |  | -209.1 | -209.1 | -209.1 | -209.1 | -209.1 | unvalued: unmodelled chance on hit |  |
| 94 | Fist of Stone (17733) | 12.2 |  | -234.5 |  | -222.3 | -223.5 | -222.3 | -221.8 | -222.4 | unvalued: unmodelled chance on hit |  |
| 99 | Fist of Stone (17943) | 2.9 |  | -235.4 |  | -232.5 | -232.6 | -232.5 | -232.8 | -233.1 | unvalued: unmodelled chance on hit |  |
| 103 | Thrash Blade (17705) | 0.0 | 122.7 | -360.0 |  | -237.3 | -237.3 | -237.3 | -237.3 | -237.3 | guide |  |
| 104 | Jang'thraze the Protector (9380) | 0.0 |  | -238.5 |  | -238.5 | -238.5 | -238.5 | -238.5 | -238.5 | unvalued: unmodelled use, chance on hit |  |
| 105 | Jang'thraze the Protector (11086) | 0.0 |  | -238.5 |  | -238.5 | -238.5 | -238.5 | -238.5 | -238.5 | unvalued: unmodelled use, chance on hit |  |
| 110 | Cinderedge Crescent (280029) | 41.4 |  | -286.3 |  | -244.9 | -247.1 | -244.9 | -244.6 | -244.8 | guide |  |
| 114 | Fist of the Damned (10804) | 0.9 |  | -249.1 |  | -248.2 | -248.7 | -248.2 | -249.4 | -248.2 | unvalued: unmodelled chance on hit |  |
| 135 | Krol Blade (2244) | 52.8 |  | -328.3 |  | -275.5 | -277.5 | -275.5 | -275.6 | -275.1 | guide |  |
| 142 | Blade of Senseless Slaughter (284101) | 42.4 |  | -321.8 |  | -279.4 | -282.4 | -279.5 | -280.2 | -279.6 | unvalued: set not in the sim |  |
| 145 | Dal'Rend's Sacred Charge (12940) | 39.2 |  | -324.0 |  | -284.8 | -285.8 | -284.8 | -285.1 | -284.3 | guide |  |
| 187 | Demonfork (12621) | 0.0 |  | -339.8 |  | -339.8 | -339.8 | -339.8 | -339.8 | -339.8 | unvalued: unmodelled chance on hit |  |
| 194 | Serenity (12781) | 0.0 |  | -351.6 |  | -351.6 | -351.6 | -351.6 | -351.6 | -351.6 | unvalued: unmodelled chance on hit |  |

## offhand (24 of 1091 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Immovable Object (19321) | 331.4 |  |  |  | 331.4 | 314.7 | 331.4 | 308.0 | 292.2 | top, guide |  |
| 2 | Evergreen Shield (279262) | 327.5 |  |  |  | 327.5 | 312.1 | 327.5 | 304.2 | 288.2 | top, guide |  |
| 3 | Intricately Runed Shield (18696) | 304.6 |  |  |  | 304.6 | 289.6 | 304.6 | 282.7 | 268.3 | top, guide |  |
| 4 | Barrier Shield (18499) | 298.3 |  |  |  | 298.3 | 281.4 | 298.3 | 278.1 | 262.5 | top, guide |  |
| 5 | Dreadguard's Protector (18756) | 296.6 |  |  |  | 296.6 | 282.6 | 296.6 | 276.2 | 262.4 | top, guide |  |
| 6 | Petrified Bark Shield (18352) | 292.1 |  |  |  | 292.1 | 278.1 | 292.1 | 270.0 | 256.2 | top |  |
| 7 | Observer's Shield (18485) | 247.5 |  |  |  | 247.5 | 292.0 | 247.7 | 227.4 | 213.6 | top, guide |  |
| 8 | Blackskull Shield (1169) | 288.2 |  |  |  | 288.2 | 271.1 | 288.2 | 264.5 | 255.3 | top, current |  |
| 9 | Bloodfur Bulwark (280063) | 284.5 |  |  |  | 284.5 | 267.8 | 284.5 | 266.1 | 250.5 | top, guide |  |
| 10 | Raptorscale Bulwark (280014) | 284.2 |  |  |  | 284.2 | 269.8 | 284.2 | 260.0 | 249.0 | top |  |
| 11 | Fatebound Buckler (279831) | 282.8 |  |  |  | 282.8 | 268.1 | 282.7 | 262.7 | 251.0 | top |  |
| 12 | Avalanchion's Stony Hide (18673) | 280.6 |  |  |  | 280.6 | 266.4 | 280.6 | 260.5 | 246.2 | top, guide |  |
| 13 | Triumphant Shield of the Tiger (15687, suffix 699) | 279.4 |  |  |  | 279.4 | 264.6 | 279.4 | 257.5 | 247.2 | top |  |
| 14 | Masterwork Shield of the Tiger (10271, suffix 698) | 277.6 |  |  |  | 277.6 | 263.0 | 277.6 | 256.0 | 245.4 | top |  |
| 15 | Hyperion Shield of the Tiger (10367, suffix 698) | 277.6 |  |  |  | 277.6 | 263.0 | 277.6 | 256.0 | 245.4 | top |  |
| 16 | Exalted Shield of the Tiger (14982, suffix 698) | 277.6 |  |  |  | 277.6 | 263.0 | 277.6 | 256.0 | 245.4 | top |  |
| 17 | Crest of Retribution (13375) | 275.7 |  |  |  | 275.7 | 261.4 | 275.7 | 257.0 | 242.9 | top |  |
| 18 | Mercurial Guard of the Tiger (10158, suffix 698) | 273.2 |  |  |  | 273.2 | 258.9 | 273.2 | 251.9 | 241.5 | top |  |
| 19 | Demon Guard of the Tiger (10366, suffix 696) | 266.3 |  |  |  | 266.3 | 252.2 | 266.2 | 245.2 | 235.0 | top |  |
| 20 | Wall of the Dead (1979) | 264.3 |  |  |  | 264.3 | 251.2 | 264.3 | 246.3 | 233.1 | top |  |
| 21 | Magnificent Guard of the Tiger (15675, suffix 696) | 264.2 |  |  |  | 264.2 | 250.3 | 264.2 | 243.4 | 233.4 | top |  |
| 22 | Heroic Guard of the Tiger (15887, suffix 696) | 264.2 |  |  |  | 264.2 | 250.3 | 264.2 | 243.4 | 233.4 | top |  |
| 23 | Skullflame Shield (1168) | 257.9 | 6.2 |  |  | 264.2 | 251.7 | 264.2 | 241.8 | 227.7 | top |  |
| 24 | Draconian Deflector (12602) | 262.0 |  |  |  | 262.0 | 246.8 | 262.0 | 234.8 | 227.0 | guide |  |

## ranged (28 of 324 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Satyr's Bow (18323) | 6.2 |  |  |  | 6.2 | 62.2 | 6.3 | 5.9 | 5.9 | top, guide |  |
| 2 | Blackcrow (12651) | 6.9 |  |  |  | 6.9 | 56.8 | 7.0 | 6.0 | 6.6 | top, guide |  |
| 3 | Deep Jungle Rifle (280020) | 22.4 |  |  |  | 22.4 | 49.2 | 22.4 | 22.5 | 22.2 | top, guide |  |
| 4 | Bloodseeker (19107) | 34.3 |  |  |  | 34.3 | 31.5 | 34.2 | 32.6 | 34.1 | top, current |  |
| 5 | Truesight Rifle (280083) | 27.8 |  |  |  | 27.8 | 26.7 | 27.9 | 27.9 | 28.0 | top, guide |  |
| 6 | Crystal Slugthrower (20722) | 27.3 |  |  |  | 27.3 | 25.8 | 27.3 | 27.5 | 27.3 | top |  |
| 7 | Precisely Calibrated Boomstick (2100) | 27.0 |  |  |  | 27.0 | 25.0 | 27.0 | 25.2 | 27.1 | top, guide |  |
| 8 | Archstrike Bow of the Tiger (15289, suffix 684) | 27.1 |  |  |  | 27.1 | 24.8 | 27.1 | 25.6 | 26.9 | top |  |
| 9 | Hawkeye Bow of Strength (15296, suffix 190) | 24.1 |  |  |  | 24.1 | 23.0 | 24.1 | 24.1 | 24.2 | top |  |
| 9 | Hawkeye Bow of the Tiger (15296, suffix 683) | 25.2 |  |  |  | 25.2 | 23.2 | 25.2 | 24.0 | 25.1 | top |  |
| 10 | Riphook (12653) | 25.2 |  |  |  | 25.2 | 24.0 | 25.2 | 25.2 | 25.2 | top |  |
| 11 | Ankle Slicers (284587) | 23.7 |  |  |  | 23.7 | 22.1 | 23.7 | 24.2 | 23.7 | top |  |
| 12 | Flightblade Throwing Axe (13173) | 24.1 |  |  |  | 24.1 | 23.0 | 24.1 | 24.1 | 24.2 | top |  |
| 13 | Eaglehorn Long Bow (13023) | 22.7 |  |  |  | 22.7 | 19.7 | 22.7 | 20.6 | 22.4 | top |  |
| 14 | Guttbuster (13139) | 22.7 |  |  |  | 22.7 | 20.3 | 22.7 | 20.8 | 22.5 | top |  |
| 15 | Blasthorn Bow of Strength (15288, suffix 189) | 21.5 |  |  |  | 21.5 | 20.5 | 21.5 | 21.4 | 21.5 | top |  |
| 15 | Blasthorn Bow of the Tiger (15288, suffix 681) | 22.5 |  |  |  | 22.5 | 20.7 | 22.5 | 21.4 | 22.4 | top |  |
| 16 | Quillfire Bow of the Tiger (15295, suffix 681) | 22.5 |  |  |  | 22.5 | 20.7 | 22.5 | 21.4 | 22.4 | top |  |
| 17 | Burnside Rifle of Strength (15324, suffix 189) | 21.5 |  |  |  | 21.5 | 20.5 | 21.5 | 21.4 | 21.5 | top |  |
| 17 | Burnside Rifle of the Tiger (15324, suffix 681) | 22.5 |  |  |  | 22.5 | 20.7 | 22.5 | 21.4 | 22.4 | top |  |
| 18 | Sharpshooter Harquebus of Strength (15325, suffix 189) | 21.5 |  |  |  | 21.5 | 20.5 | 21.5 | 21.4 | 21.5 | top |  |
| 18 | Sharpshooter Harquebus of the Tiger (15325, suffix 681) | 22.5 |  |  |  | 22.5 | 20.7 | 22.5 | 21.4 | 22.4 | top |  |
| 19 | Willey's Portable Howitzer (13380) | 21.5 |  |  |  | 21.5 | 19.9 | 21.5 | 21.9 | 21.4 | top |  |
| 20 | Houndmaster's Bow (11628) | 21.8 |  |  |  | 21.8 | 20.8 | 21.8 | 21.8 | 21.8 | top |  |
| 21 | Unsophisticated Hand Cannon (18460) | 21.5 |  |  |  | 21.5 | 20.5 | 21.5 | 21.4 | 21.5 | top |  |
| 22 | Heartseeking Crossbow (13040) | 20.9 |  |  |  | 20.9 | 18.2 | 20.9 | 19.0 | 20.6 | top |  |
| 23 | Gorewood Bow (16996) | 20.9 |  |  |  | 20.9 | 18.8 | 20.9 | 20.6 | 20.7 | top, guide |  |
| 24 | Burstshot Harquebus (13248) | 20.3 |  |  |  | 20.3 | 18.9 | 20.3 | 20.7 | 20.3 | top |  |

