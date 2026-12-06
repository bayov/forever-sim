# Shortlist: warrior_protection_max_threat

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `2c085445551e405be576`, in 5m9s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 312.0 (below 440 Defense).

Final set: hit 8.0% (at 8% hit), Defense 312.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 74.7930, Crit 30.3936, Parry 9.6603, Dodge 5.4821, Hit 2.8515, Strength 2.6766
- below 8% hit: Expertise 67.0218, Hit 59.6412, Crit 30.3704, Parry 7.9655, Dodge 4.5739, Strength 2.5479
- above 8% hit: Expertise 74.9550, Crit 30.4059, Parry 9.6255, Dodge 5.4990, Hit 3.4275, Strength 2.6770
- below 440 Defense: Expertise 68.7319, Crit 30.4743, Dodge -3.1890, Hit 3.0354, Strength 2.6631, BlockValue 2.1439
- above 440 Defense: Expertise 69.4697, Crit 30.6755, Parry 8.2348, Dodge 4.2408, Block 2.7864, Strength 2.6739

## head (39 of 1994 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 156.4 |  |  |  | 156.4 | 267.1 | 157.5 | 151.4 | 146.6 | top, current |  |
| 2 | Helm of the Executioner (22411) | 118.6 |  |  |  | 118.6 | 199.3 | 119.6 | 112.1 | 105.5 | top, guide |  |
| 3 | Stalwart Helm (250599) | 88.0 |  |  |  | 88.0 | 199.1 | 89.2 | 83.1 | 77.8 | top |  |
| 4 | Crown of Heroism (226860) | 167.7 |  |  | 13.2 | 180.9 | 175.1 | 181.0 | 173.4 | 167.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Mask of the Unforgiven (13404) | 69.2 |  |  |  | 69.2 | 180.6 | 70.4 | 62.1 | 64.1 | top, guide |  |
| 6 | Scarlet Executioner's Guise (284086) | 78.9 |  |  |  | 78.9 | 160.9 | 79.8 | 77.6 | 76.0 | top |  |
| 7 | Faceguard of Heroism (226869) | 144.6 |  |  | 13.2 | 157.8 | 150.8 | 158.0 | 142.1 | 142.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Helm of Valor (16731) | 138.1 |  |  | 14.8 | 152.9 | 146.5 | 153.2 | 142.0 | 140.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Defias Enforcer's Mask (287019) | 148.4 |  |  |  | 148.4 | 137.1 | 148.7 | 139.7 | 138.0 | top, guide: set not in the sim |  |
| 10 | Eye of Rend (12587) | 123.4 |  |  |  | 123.4 | 148.1 | 123.8 | 120.9 | 118.7 | top |  |
| 11 | Outlaw's Collar (279253) | 147.0 |  |  |  | 147.0 | 140.5 | 147.7 | 134.4 | 141.6 | top, guide |  |
| 12 | Warbear Helm (252485) | 137.8 |  |  |  | 137.8 | 129.9 | 138.3 | 127.8 | 131.2 | top |  |
| 13 | Crown of Tyranny (13359) | 136.1 |  |  |  | 136.1 | 131.3 | 136.2 | 131.5 | 127.4 | top |  |
| 14 | Helm of Narv (2245) | 132.9 |  |  |  | 132.9 | 125.5 | 133.5 | 120.0 | 124.1 | top |  |
| 15 | Exalted Helmet of the Tiger (14979, suffix 723) | 125.8 |  |  |  | 125.8 | 119.9 | 126.3 | 112.8 | 118.6 | top |  |
| 16 | Dinofrill Casque (280019) | 123.5 |  |  |  | 123.5 | 118.2 | 124.0 | 111.8 | 116.2 | top |  |
| 17 | Ancient Giant's Gaze (284270) | 123.6 |  |  |  | 123.6 | 118.9 | 123.6 | 116.7 | 111.1 | top |  |
| 18 | Lightforge Helm (16727) | 120.8 |  |  | 2.6 | 123.4 | 118.1 | 123.6 | 113.9 | 111.8 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Tattered Leather Hood (18698) | 70.6 |  |  |  | 70.6 | 123.3 | 71.5 | 63.5 | 65.1 | top |  |
| 20 | Imperial Plate Helm (12427) | 107.5 |  |  | 14.9 | 122.5 | 118.2 | 122.6 | 116.8 | 112.1 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 21 | Hyperion Helm of the Tiger (10388, suffix 720) | 120.6 |  |  |  | 120.6 | 114.9 | 121.1 | 108.1 | 113.5 | top |  |
| 22 | Commander's Helm of the Tiger (10379, suffix 720) | 119.6 |  |  |  | 119.6 | 113.9 | 120.0 | 107.2 | 112.7 | top |  |
| 23 | Golem Skull Helm (11746) | 115.5 |  |  |  | 115.5 | 110.1 | 115.6 | 102.4 | 103.8 | top |  |
| 24 | Heroic Skullcap of the Tiger (14935, suffix 717) | 114.3 |  |  |  | 114.3 | 108.9 | 114.7 | 102.4 | 107.4 | top |  |
| 25 | The Black Helm (276071) | 114.5 |  |  |  | 114.5 | 109.0 | 114.6 | 100.8 | 101.4 | top |  |
| 26 | Enchanted Thorium Helm (12620) | 114.2 |  |  |  | 114.2 | 108.8 | 114.4 | 99.4 | 100.6 | guide |  |
| 27 | Glorious Headdress of the Tiger (14969, suffix 717) | 113.7 |  |  |  | 113.7 | 108.4 | 114.2 | 102.0 | 107.0 | top |  |
| 28 | Emerald Helm of the Tiger (10279, suffix 717) | 113.1 |  |  |  | 113.1 | 107.8 | 113.6 | 101.5 | 106.6 | top |  |
| 30 | Shadowcraft Cap (16707) | 97.4 |  |  | 12.7 | 110.1 | 104.0 | 110.7 | 98.7 | 106.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Beaststalker's Cap (16677) | 92.9 |  |  | 12.7 | 105.5 | 100.1 | 106.1 | 92.7 | 98.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Savage Gladiator Helm (11729) | 105.5 |  |  |  | 105.5 | 99.8 | 105.9 | 95.8 | 97.7 | unvalued: set not in the sim |  |
| 54 | Blessed Plate Helm (250593) | 79.3 |  |  | 17.5 | 96.8 | 94.1 | 96.9 | 92.0 | 87.9 | set partner |  |
| 101 | Coif of Elements (16667) | 63.0 |  |  | 2.6 | 65.6 | 63.1 | 65.6 | 61.9 | 58.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Wildheart Cowl (16720) | 42.7 |  |  | 14.0 | 56.7 | 54.8 | 56.7 | 54.6 | 52.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Dreadmist Mask (16698) | 31.1 |  |  | 2.6 | 33.6 | 32.0 | 33.7 | 32.0 | 30.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Devout Crown (16693) | 26.5 |  |  | 2.6 | 29.1 | 27.7 | 29.1 | 27.5 | 25.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Magister's Crown (16686) | 22.8 |  |  | 2.6 | 25.4 | 24.3 | 25.5 | 24.1 | 22.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | Twilight Cultist Cowl (20408) | 4.6 |  |  |  | 4.6 | 4.6 | 4.6 | 4.1 | 3.6 | unvalued: set not in the sim |  |
| 200 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (30 of 517 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Beads of Ogre Might (22150) | 40.8 |  |  |  | 40.8 | 95.7 | 41.4 | 40.5 | 39.5 | top, current |  |
| 2 | Horn of Ve'han (275736) | 21.9 |  |  |  | 21.9 | 94.1 | 22.7 | 17.0 | 19.5 | top, guide |  |
| 3 | Star of Mystaria (12103) | 14.3 |  |  |  | 14.3 | 87.5 | 15.1 | 14.0 | 12.9 | top |  |
| 4 | Amulet of the Darkmoon (19491) | 80.5 |  |  |  | 80.5 | 75.2 | 81.1 | 71.5 | 80.4 | top, guide |  |
| 5 | Pendant of Celerity (22340) | 23.2 |  |  |  | 23.2 | 78.3 | 24.0 | 19.1 | 23.6 | top, guide |  |
| 6 | Everstaring Abomination Eye (284097) | 22.5 |  |  |  | 22.5 | 78.1 | 23.1 | 21.8 | 20.3 | top |  |
| 7 | Sentimental Locket (276740) | 21.6 |  |  |  | 21.6 | 77.5 | 22.2 | 21.7 | 21.3 | top |  |
| 8 | Nacreous Shell Necklace (22403) | 15.5 |  |  |  | 15.5 | 71.5 | 16.1 | 15.2 | 14.1 | top |  |
| 9 | Artifact Seeker's Pendant (277202) | 61.5 |  |  |  | 61.5 | 57.7 | 61.8 | 57.0 | 60.0 | top |  |
| 10 | Mark of Fordring (15411) | 60.1 |  |  |  | 60.1 | 58.6 | 60.1 | 60.1 | 60.3 | top, guide |  |
| 11 | Conqueror's Medallion (12059) | 53.6 |  |  |  | 53.6 | 50.4 | 53.8 | 50.5 | 52.3 | top |  |
| 12 | Prismatic Pendant of the Tiger (12048, suffix 698) | 49.8 |  |  |  | 49.8 | 46.7 | 50.1 | 45.3 | 50.5 | top |  |
| 13 | Woven Ivy Necklace (19159) | 49.5 |  |  |  | 49.5 | 46.3 | 49.8 | 44.8 | 48.6 | top |  |
| 14 | Will of the Martyr (17044) | 49.4 |  |  |  | 49.4 | 46.8 | 49.4 | 48.6 | 47.9 | top, guide |  |
| 15 | Imperial Jewel (11933) | 48.6 |  |  |  | 48.6 | 46.2 | 48.7 | 48.0 | 47.4 | top |  |
| 16 | Vermilion Necklace of the Tiger (12027, suffix 696) | 47.1 |  |  |  | 47.1 | 44.2 | 47.4 | 42.7 | 47.8 | top |  |
| 17 | Granite Necklace of the Tiger (12036, suffix 696) | 47.1 |  |  |  | 47.1 | 44.2 | 47.4 | 42.7 | 47.8 | top |  |
| 18 | Emberfury Talisman (12929) | 46.4 |  |  |  | 46.4 | 44.8 | 46.7 | 44.9 | 44.4 | top |  |
| 19 | Scout's Medallion (19534) | 45.6 |  |  |  | 45.6 | 42.2 | 46.1 | 38.5 | 45.2 | top |  |
| 20 | Jungle Necklace of the Tiger (12046, suffix 695) | 45.1 |  |  |  | 45.1 | 42.3 | 45.3 | 41.1 | 45.7 | top |  |
| 21 | Abyssal War Beads (20695) | 45.5 |  |  |  | 45.5 | 43.0 | 45.6 | 44.4 | 43.3 | top |  |
| 22 | Frostwolf Legionnaire's Pendant (19095) | 43.2 |  |  |  | 43.2 | 40.9 | 43.3 | 42.1 | 41.0 | top |  |
| 23 | Selenium Chain of the Tiger (12025, suffix 693) | 42.4 |  |  |  | 42.4 | 39.8 | 42.6 | 38.4 | 43.0 | top |  |
| 24 | Quicksilver Pendant of Strength (12026, suffix 307) | 40.1 |  |  |  | 40.1 | 38.2 | 40.2 | 39.9 | 40.1 | top |  |
| 24 | Quicksilver Pendant of the Tiger (12026, suffix 693) | 42.4 |  |  |  | 42.4 | 39.8 | 42.6 | 38.4 | 43.0 | top |  |
| 25 | Marble Necklace of the Tiger (12034, suffix 693) | 42.4 |  |  |  | 42.4 | 39.8 | 42.6 | 38.4 | 43.0 | top |  |
| 26 | Obsidian Pendant of the Tiger (12035, suffix 693) | 42.4 |  |  |  | 42.4 | 39.8 | 42.6 | 38.4 | 43.0 | top |  |
| 27 | Swamp Pendant of the Tiger (12045, suffix 693) | 42.4 |  |  |  | 42.4 | 39.8 | 42.6 | 38.4 | 43.0 | top |  |
| 56 | Medallion of Grand Marshal Morris (13091) | 16.7 |  |  |  | 16.7 | 14.7 | 16.8 | 7.3 | 14.7 | guide |  |
| 61 | Lei of Lilies (1315) | 15.1 |  |  |  | 15.1 | 14.2 | 15.2 | 14.4 | 13.6 | unvalued: unmodelled use |  |

## shoulder (42 of 1751 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defiler's Plate Spaulders (20212) | 153.8 |  |  | 12.0 | 165.8 | 158.4 | 166.4 | 151.7 | 154.5 | top |  |
| 2 | Defiler's Lamellar Spaulders (20184) | 146.3 |  |  |  | 146.3 | 139.3 | 146.8 | 132.5 | 135.7 | top |  |
| 3 | Darkspear Spaulders (272108) | 144.2 |  |  |  | 144.2 | 139.6 | 144.3 | 137.0 | 130.9 | top |  |
| 4 | Lightforge Spaulders (16729) | 94.2 |  |  | 2.6 | 96.8 | 144.1 | 97.5 | 89.2 | 86.5 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Spaulders of Containment (287022) | 141.4 |  |  |  | 141.4 | 130.8 | 141.7 | 132.0 | 129.9 | top, current | yes |
| 6 | Truestrike Shoulders (12927) | 56.3 |  |  |  | 56.3 | 139.2 | 57.2 | 54.6 | 52.1 | top, guide |  |
| 7 | Spaulders of Heroism (226858) | 122.7 |  |  | 13.2 | 135.9 | 130.2 | 136.3 | 124.5 | 125.2 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Pauldrons of Heroism (226867) | 120.2 |  |  | 13.2 | 133.4 | 127.4 | 133.7 | 118.5 | 122.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Savage Gladiator Shoulders (277117) | 75.2 |  |  |  | 75.2 | 128.9 | 75.9 | 71.8 | 68.2 | top, guide: set not in the sim |  |
| 10 | Defiler's Leather Shoulders (20194) | 115.6 |  |  | 12.0 | 127.6 | 121.2 | 128.2 | 116.2 | 121.9 | top |  |
| 11 | Darkspear Epaulets (272106) | 126.5 |  |  |  | 126.5 | 120.6 | 127.3 | 111.2 | 121.5 | top |  |
| 12 | Spaulders of Valor (16733) | 110.6 |  |  | 14.8 | 125.4 | 120.0 | 125.7 | 112.2 | 115.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Hermit's Pauldron (275737) | 53.3 |  |  |  | 53.3 | 125.5 | 54.1 | 51.0 | 48.3 | top |  |
| 14 | Slamshot Shoulders (13166) | 90.7 |  |  |  | 90.7 | 115.7 | 91.1 | 84.9 | 79.3 | top |  |
| 15 | Darkspear Pauldrons (272105) | 114.4 |  |  |  | 114.4 | 108.7 | 115.2 | 100.7 | 112.3 | top |  |
| 16 | Defiler's Mail Pauldrons (20203) | 100.0 |  |  | 12.0 | 112.0 | 107.0 | 112.4 | 103.4 | 104.7 | top |  |
| 17 | Wyrmhide Spaulders (12082) | 26.3 |  |  |  | 26.3 | 110.8 | 27.2 | 25.5 | 23.9 | top |  |
| 18 | Darkspear Mantle (272107) | 110.2 |  |  |  | 110.2 | 107.3 | 110.3 | 103.5 | 97.4 | top |  |
| 19 | Defiler's Lizardhide Shoulders (20175) | 103.4 |  |  | 3.7 | 107.1 | 101.8 | 107.5 | 98.3 | 101.0 | top |  |
| 20 | Ebonsteel Spaulders (12557) | 104.7 |  |  |  | 104.7 | 100.3 | 105.0 | 94.5 | 93.5 | top, guide |  |
| 21 | Death's Clutch (14503) | 73.6 |  |  |  | 73.6 | 103.7 | 74.3 | 67.4 | 70.4 | top |  |
| 22 | Defiler's Chain Pauldrons (20158) | 90.9 |  |  | 12.0 | 103.0 | 97.7 | 103.5 | 90.2 | 96.3 | top |  |
| 23 | Bile-etched Spaulders (18384) | 100.7 |  |  |  | 100.7 | 96.3 | 100.8 | 89.0 | 90.2 | top |  |
| 24 | Black Dragonscale Shoulders (15051) | 81.1 |  |  | 19.3 | 100.4 | 96.6 | 100.6 | 96.3 | 93.6 | top |  |
| 25 | Bulky Iron Spaulders (18493) | 97.3 |  |  |  | 97.3 | 92.9 | 97.3 | 85.6 | 86.7 | top |  |
| 26 | Hyperion Pauldrons of the Tiger (10390, suffix 707) | 97.0 |  |  |  | 97.0 | 92.7 | 97.3 | 87.0 | 90.2 | top |  |
| 27 | Golden Mantle of the Dawn (19058) | 97.0 |  |  |  | 97.0 | 91.5 | 97.3 | 89.4 | 92.5 | top |  |
| 28 | Exalted Epaulets of the Tiger (14981, suffix 707) | 96.5 |  |  |  | 96.5 | 92.2 | 96.8 | 86.6 | 89.8 | top |  |
| 29 | Wyrmslayer Spaulders (13066) | 96.3 |  |  |  | 96.3 | 92.0 | 96.5 | 88.1 | 88.1 | top |  |
| 35 | Imperial Plate Shoulders (12428) | 76.8 |  |  | 14.9 | 91.7 | 88.9 | 91.8 | 87.3 | 83.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 36 | Shadowcraft Spaulders (16708) | 68.3 |  |  | 12.7 | 81.0 | 87.7 | 81.7 | 69.7 | 78.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Beaststalker's Mantle (16679) | 67.7 |  |  | 12.7 | 80.4 | 76.7 | 80.7 | 72.0 | 74.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Defias Enforcer's Shoulderpads (276741) | 75.3 |  |  |  | 75.3 | 72.5 | 75.4 | 73.3 | 71.5 | unvalued: set not in the sim |  |
| 63 | Sentinel's Pauldrons (250577) | 74.9 |  |  |  | 74.9 | 71.0 | 74.9 | 61.5 | 65.5 | guide |  |
| 70 | Blessed Plate Pauldrons (250586) | 54.9 |  |  | 17.5 | 72.4 | 70.5 | 72.4 | 68.4 | 64.9 | set partner |  |
| 78 | Stormshroud Shoulders (15058) | 63.3 |  |  | 5.5 | 68.8 | 66.7 | 68.9 | 58.2 | 63.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 99 | Pauldrons of Elements (16669) | 56.0 |  |  | 2.6 | 58.5 | 55.7 | 58.7 | 54.4 | 51.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Wildheart Spaulders (16718) | 24.6 |  |  | 14.0 | 38.5 | 37.5 | 38.6 | 36.8 | 35.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Dreadmist Mantle (16701) | 28.4 |  |  | 2.6 | 30.9 | 29.4 | 31.0 | 29.4 | 27.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Magister's Mantle (16689) | 15.6 |  |  | 2.6 | 18.2 | 17.4 | 18.2 | 17.2 | 16.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Devout Mantle (16695) | 11.7 |  |  | 2.6 | 14.2 | 13.8 | 14.3 | 13.4 | 12.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 199 | Twilight Cultist Mantle (20406) | 4.3 |  |  |  | 4.3 | 4.2 | 4.3 | 3.7 | 3.3 | unvalued: set not in the sim |  |

## back (30 of 1100 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 50.3 |  |  |  | 50.3 | 104.8 | 50.9 | 49.4 | 48.0 | top, current |  |
| 2 | Stalwart Cloak (272415) | 33.3 |  |  |  | 33.3 | 88.7 | 34.0 | 31.3 | 28.8 | top, guide |  |
| 3 | Deathguard's Cloak (20068) | 69.3 |  |  |  | 69.3 | 65.6 | 69.5 | 65.8 | 67.1 | top |  |
| 4 | Arcanoweave Cloak (272411) | 9.8 |  |  |  | 9.8 | 66.4 | 10.4 | 9.6 | 8.8 | top |  |
| 5 | Cloak of Flames (3475) | 9.1 |  |  |  | 9.1 | 65.1 | 9.9 | 7.8 | 6.9 | top |  |
| 6 | Stoneskin Gargoyle Cape (13397) | 63.1 |  |  |  | 63.1 | 59.5 | 63.4 | 57.7 | 60.0 | top, guide |  |
| 7 | Pale Moon Cloak (18734) | 46.3 |  |  |  | 46.3 | 61.1 | 46.6 | 45.0 | 43.7 | top |  |
| 8 | Shroud of Domination (22337) | 60.9 |  |  |  | 60.9 | 57.9 | 61.0 | 59.7 | 58.9 | top |  |
| 9 | Fel Cape (279269) | 58.3 |  |  |  | 58.3 | 56.7 | 58.4 | 56.8 | 55.3 | top, guide |  |
| 10 | Phantasmal Cloak (18689) | 57.2 |  |  |  | 57.2 | 54.5 | 57.2 | 55.2 | 53.5 | top |  |
| 11 | Cape of the Black Baron (13340) | 56.7 |  |  |  | 56.7 | 53.1 | 57.1 | 49.8 | 56.9 | top |  |
| 12 | Shifting Cloak (18511) | 55.7 |  |  |  | 55.7 | 51.2 | 56.2 | 38.7 | 53.7 | top, guide |  |
| 13 | Predator's Shroud (287044) | 55.2 |  |  |  | 55.2 | 51.8 | 55.5 | 49.9 | 53.0 | top |  |
| 14 | Cloak of the Tidemistress (276737) | 28.3 |  |  |  | 28.3 | 55.3 | 28.6 | 26.5 | 24.5 | top, guide |  |
| 15 | Chromatic Cloak (18509) | 53.5 |  |  |  | 53.5 | 51.2 | 53.9 | 50.6 | 49.6 | top |  |
| 16 | Horseman's Unyielding Shroud (284100) | 53.7 |  |  |  | 53.7 | 51.0 | 53.8 | 52.3 | 51.0 | top, unvalued: set not in the sim |  |
| 17 | Windserpent Scaled Cloak (284866) | 24.2 |  |  |  | 24.2 | 50.9 | 24.8 | 19.7 | 24.2 | top |  |
| 18 | Master's Cloak of the Tiger (10249, suffix 696) | 50.0 |  |  |  | 50.0 | 47.0 | 50.3 | 45.2 | 50.0 | top |  |
| 19 | Adventurer's Cape of the Tiger (10258, suffix 696) | 50.0 |  |  |  | 50.0 | 47.0 | 50.3 | 45.2 | 50.0 | top |  |
| 20 | Masterwork Cape of the Tiger (10267, suffix 696) | 50.0 |  |  |  | 50.0 | 47.0 | 50.3 | 45.2 | 50.0 | top |  |
| 21 | Supreme Cape of the Tiger (15437, suffix 696) | 50.0 |  |  |  | 50.0 | 47.0 | 50.3 | 45.2 | 50.0 | top |  |
| 22 | Shadewood Cloak (18328) | 50.0 |  |  |  | 50.0 | 47.5 | 50.0 | 48.9 | 48.1 | top |  |
| 23 | Shadow Prowler's Cloak (22269) | 49.5 |  |  |  | 49.5 | 46.0 | 49.9 | 41.6 | 48.5 | top, guide |  |
| 24 | Blackveil Cape (11626) | 47.3 |  |  |  | 47.3 | 44.2 | 47.7 | 40.9 | 47.7 | top |  |
| 25 | Tattered Hakkari Cape (20219) | 47.7 |  |  |  | 47.7 | 45.3 | 47.7 | 46.4 | 45.4 | top |  |
| 26 | Frostwolf Legionnaire's Cloak (19083) | 47.2 |  |  |  | 47.2 | 44.8 | 47.2 | 46.0 | 44.8 | top |  |
| 28 | Mighty Cloak of the Bear (10148, suffix 1205) | 43.2 |  |  |  | 43.2 | 41.0 | 43.2 | 42.1 | 41.2 | top |  |
| 30 | Eternal Cloak of the Tiger (14331, suffix 693) | 45.2 |  |  |  | 45.2 | 42.5 | 45.4 | 40.9 | 45.2 | top |  |
| 44 | Armswake Cloak (13203) | 44.1 |  |  |  | 44.1 | 41.8 | 44.2 | 42.6 | 41.1 | top |  |
| 68 | Redoubt Cloak (18495) | 30.3 |  |  |  | 30.3 | 27.9 | 30.4 | 22.6 | 26.6 | guide |  |

## chest (43 of 2444 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Heroism (226862) | 175.3 |  |  | 13.2 | 188.5 | 237.5 | 189.5 | 174.6 | 173.4 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Chestguard of Heroism (226872) | 172.4 |  |  | 13.2 | 185.6 | 176.9 | 186.1 | 163.8 | 169.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Breastplate of the Chromatic Flight (12895) | 184.3 |  |  |  | 184.3 | 174.3 | 185.1 | 162.3 | 167.1 | top, guide |  |
| 4 | Dawn Armor (252483) | 122.3 |  |  |  | 122.3 | 172.8 | 123.9 | 105.0 | 121.7 | top, guide |  |
| 5 | Furbolg Rib Protector (280084) | 92.6 |  |  |  | 92.6 | 172.8 | 94.1 | 80.1 | 85.5 | top |  |
| 6 | Savage Gladiator Chain (11726) | 171.4 |  |  |  | 171.4 | 165.0 | 171.8 | 160.5 | 163.7 | top, guide: set not in the sim |  |
| 7 | Timbermaw Tunic (252484) | 169.1 |  |  |  | 169.1 | 161.8 | 169.7 | 159.3 | 167.4 | top |  |
| 8 | Burnished Pridescales (280073) | 116.9 |  |  |  | 116.9 | 169.6 | 117.5 | 109.8 | 103.2 | top, guide |  |
| 9 | Onyxia Scale Breastplate (15141) | 167.5 |  |  |  | 167.5 | 160.2 | 168.2 | 153.4 | 155.8 | top |  |
| 10 | Breastplate of Valor (16730) | 145.3 |  |  | 14.8 | 160.1 | 153.7 | 160.4 | 147.7 | 145.8 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Cutthroat Chestguard (276739) | 93.4 |  |  |  | 93.4 | 146.3 | 94.0 | 89.1 | 84.6 | top |  |
| 12 | Breastplate of Bloodthirst (12757) | 145.3 |  |  |  | 145.3 | 140.7 | 145.5 | 133.5 | 138.4 | top |  |
| 13 | Shadowcraft Tunic (16721) | 87.8 |  |  | 12.7 | 100.5 | 140.3 | 101.7 | 86.9 | 97.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Ogre Forged Hauberk (18530) | 139.1 |  |  |  | 139.1 | 133.2 | 139.7 | 126.2 | 132.6 | top |  |
| 15 | Silithid Queen's Husk (286590) | 139.6 |  |  |  | 139.6 | 135.6 | 139.7 | 132.1 | 125.5 | top |  |
| 16 | Robes of Dark Summons (280057) | 37.2 |  |  |  | 37.2 | 137.7 | 38.3 | 35.8 | 33.2 | top |  |
| 17 | Hyperion Armor of the Tiger (10384, suffix 723) | 134.9 |  |  |  | 134.9 | 128.8 | 135.4 | 120.8 | 125.6 | top |  |
| 18 | Exalted Harness of the Tiger (14975, suffix 723) | 134.9 |  |  |  | 134.9 | 128.8 | 135.4 | 120.8 | 125.6 | top |  |
| 19 | Lightforge Breastplate (16726) | 130.2 |  |  | 2.6 | 132.8 | 128.6 | 132.9 | 125.1 | 118.5 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Skul's Cold Embrace (13394) | 131.0 |  |  |  | 131.0 | 125.4 | 131.1 | 118.2 | 116.7 | top |  |
| 21 | Imperial Plate Chest (12422) | 116.0 |  |  | 14.9 | 130.9 | 126.5 | 131.0 | 124.2 | 118.5 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 22 | Kromcrush's Chestplate (18503) | 130.5 |  |  |  | 130.5 | 125.0 | 130.6 | 113.0 | 113.8 | top |  |
| 23 | Commander's Armor of the Tiger (10378, suffix 720) | 128.9 |  |  |  | 128.9 | 123.1 | 129.3 | 115.3 | 119.8 | top |  |
| 24 | Beaststalker's Tunic (16674) | 115.6 |  |  | 12.7 | 128.3 | 122.0 | 128.9 | 114.6 | 121.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Blessed Plate Chest (250594) | 111.3 |  |  | 17.5 | 128.8 | 124.8 | 128.8 | 122.6 | 117.6 | top |  |
| 26 | Heroic Armor of the Tiger (14931, suffix 720) | 128.2 |  |  |  | 128.2 | 122.4 | 128.7 | 114.8 | 119.3 | top |  |
| 27 | Carapace of Anub'shiah (11678) | 127.7 |  |  |  | 127.7 | 121.9 | 128.1 | 115.9 | 115.2 | top |  |
| 28 | Glorious Breastplate of the Tiger (14966, suffix 720) | 127.5 |  |  |  | 127.5 | 121.8 | 128.0 | 114.2 | 118.8 | top |  |
| 30 | Scales of the Devourer (282027) | 126.4 |  |  |  | 126.4 | 119.9 | 126.8 | 115.6 | 118.4 | top |  |
| 31 | Enchanted Thorium Breastplate (12618) | 125.4 |  |  |  | 125.4 | 119.8 | 125.6 | 109.3 | 109.4 | guide |  |
| 32 | Tombstone Breastplate (13944) | 123.9 |  |  |  | 123.9 | 121.0 | 124.0 | 121.4 | 119.7 | top |  |
| 33 | Ornate Adamantium Breastplate (15413) | 123.0 |  |  |  | 123.0 | 117.9 | 123.1 | 105.0 | 104.9 | guide |  |
| 36 | Black Dragonscale Breastplate (15050) | 99.0 |  |  | 19.3 | 118.3 | 113.3 | 118.7 | 112.6 | 109.3 | set partner |  |
| 46 | Defias Enforcer's Chest (287020) | 110.4 |  |  |  | 110.4 | 103.8 | 111.0 | 98.5 | 107.6 | unvalued: set not in the sim |  |
| 73 | Bloodmail Hauberk (14611) | 84.2 |  |  | 17.0 | 101.2 | 97.2 | 101.3 | 88.0 | 91.5 | set partner |  |
| 106 | Stormshroud Armor (15056) | 78.3 |  |  | 5.5 | 83.8 | 82.7 | 83.8 | 73.8 | 80.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 139 | Vest of Elements (16666) | 53.9 |  |  | 2.6 | 56.5 | 54.0 | 56.7 | 51.6 | 47.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Wildheart Vest (16706) | 33.6 |  |  | 14.0 | 47.5 | 46.1 | 47.6 | 45.0 | 42.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Dragonscale Breastplate (8367) | 42.5 |  |  |  | 42.5 | 39.9 | 42.9 | 37.0 | 33.8 | unvalued: unmodelled use |  |
| 183 | Dreadmist Robe (16700) | 39.5 |  |  | 2.6 | 42.1 | 39.1 | 42.3 | 38.9 | 36.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 210 | Devout Robe (16690) | 27.8 |  |  | 2.6 | 30.4 | 29.0 | 30.4 | 28.7 | 26.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 221 | Magister's Robes (16688) | 22.9 |  |  | 2.6 | 25.4 | 24.4 | 25.5 | 24.0 | 22.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 263 | Twilight Cultist Robe (20407) | 5.7 |  |  |  | 5.7 | 5.6 | 5.7 | 5.0 | 4.4 | unvalued: set not in the sim |  |

## wrist (33 of 1519 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleborn Armbraces (12936) | 54.4 |  |  |  | 54.4 | 111.0 | 55.0 | 52.0 | 49.5 | top, guide |  |
| 2 | Spike Crested Bracers (280061) | 60.7 |  |  |  | 60.7 | 109.6 | 61.3 | 57.6 | 54.3 | top, guide |  |
| 3 | Berserker Bracers (19578) | 107.6 |  |  |  | 107.6 | 102.6 | 107.9 | 100.1 | 100.9 | top, current |  |
| 4 | Gargantuan Wristguards (280010) | 62.9 |  |  |  | 62.9 | 106.0 | 63.4 | 59.6 | 56.1 | top, guide |  |
| 5 | Blackmist Armguards (12966) | 41.6 |  |  |  | 41.6 | 96.4 | 42.2 | 40.1 | 38.0 | top |  |
| 6 | Bracers of Heroism (226863) | 82.6 |  |  | 13.2 | 95.8 | 92.0 | 96.0 | 89.8 | 89.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Slashclaw Bracers (13211) | 39.1 |  |  |  | 39.1 | 94.0 | 39.9 | 34.4 | 35.6 | top, guide |  |
| 8 | Berserker Bracers (19580) | 93.7 |  |  |  | 93.7 | 89.2 | 93.9 | 87.2 | 88.0 | top |  |
| 9 | Time-Forgotten Bindings (287041) | 34.0 |  |  |  | 34.0 | 89.4 | 34.6 | 31.8 | 29.1 | top |  |
| 10 | Wristguards of Heroism (226865) | 75.4 |  |  | 13.2 | 88.6 | 84.9 | 88.7 | 80.6 | 81.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Forest Stalker's Bracers (19587) | 86.5 |  |  |  | 86.5 | 81.2 | 87.1 | 76.9 | 85.2 | top |  |
| 12 | Vambraces of the Sadist (13400) | 81.5 |  |  |  | 81.5 | 79.6 | 81.5 | 78.3 | 75.8 | top, guide |  |
| 13 | Bracers of Valor (16735) | 66.5 |  |  | 14.8 | 81.3 | 78.1 | 81.4 | 74.7 | 74.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Gordok Bracers of Power (18533) | 77.3 |  |  |  | 77.3 | 74.2 | 77.3 | 73.9 | 71.2 | top |  |
| 15 | Vigorsteel Vambraces (13951) | 61.7 |  |  |  | 61.7 | 75.8 | 62.1 | 54.9 | 54.7 | top |  |
| 16 | Black Steel Bindings (22205) | 75.4 |  |  |  | 75.4 | 71.8 | 75.6 | 69.1 | 69.9 | top, guide |  |
| 17 | Forest Stalker's Bracers (19589) | 74.8 |  |  |  | 74.8 | 70.1 | 75.3 | 66.2 | 73.6 | top |  |
| 18 | Blessed Plate Bracers (250590) | 56.9 |  |  | 17.5 | 74.4 | 72.2 | 74.4 | 71.6 | 69.4 | top |  |
| 19 | Fel Hardened Bracers (18754) | 73.0 |  |  |  | 73.0 | 69.7 | 73.0 | 66.7 | 66.0 | top |  |
| 20 | Officer's Wristguards (250581) | 70.8 |  |  |  | 70.8 | 67.5 | 71.0 | 65.4 | 66.0 | top |  |
| 21 | Emberplate Armguards of the Tiger (11767, suffix 696) | 70.1 |  |  |  | 70.1 | 65.8 | 70.6 | 61.7 | 64.7 | top |  |
| 22 | Windtalker's Wristguards (19582) | 68.9 |  |  |  | 68.9 | 66.0 | 68.9 | 66.6 | 64.6 | top |  |
| 23 | Lightforge Bracers (16722) | 66.0 |  |  | 2.6 | 68.6 | 65.5 | 68.7 | 63.2 | 62.9 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Imperial Plate Bracers (12425) | 52.8 |  |  | 14.9 | 67.7 | 65.7 | 67.8 | 65.0 | 62.7 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 25 | Bracers of the Eclipse (18375) | 67.0 |  |  |  | 67.0 | 63.1 | 67.3 | 61.3 | 65.0 | top |  |
| 26 | Beaststalker's Bindings (16681) | 53.5 |  |  | 12.7 | 66.2 | 62.8 | 66.6 | 57.8 | 63.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Wristguards of Renown (22204) | 65.0 |  |  |  | 65.0 | 61.2 | 65.3 | 59.2 | 62.9 | top |  |
| 37 | Shadowcraft Bracers (16710) | 46.3 |  |  | 12.7 | 59.0 | 55.8 | 59.4 | 51.4 | 57.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Bindings of Elements (16671) | 23.5 |  |  | 2.6 | 26.1 | 42.3 | 26.3 | 24.3 | 22.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Wildheart Bracers (16714) | 19.3 |  |  | 14.0 | 33.3 | 32.5 | 33.3 | 32.6 | 32.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Dreadmist Bracers (16703) | 18.8 |  |  | 2.6 | 21.4 | 20.4 | 21.4 | 20.4 | 19.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Devout Bracers (16697) | 14.1 |  |  | 2.6 | 16.6 | 15.9 | 16.7 | 15.8 | 15.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Magister's Bindings (16683) | 13.4 |  |  | 2.6 | 16.0 | 14.8 | 16.2 | 14.6 | 13.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (39 of 1883 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Raider Gauntlets (272095) | 151.4 |  |  |  | 151.4 | 144.3 | 151.7 | 140.9 | 141.9 | top, current | yes |
| 2 | Voone's Vice Grips (13963) | 61.6 |  |  |  | 61.6 | 143.7 | 62.7 | 54.9 | 55.7 | top, guide |  |
| 3 | Gauntlets of Heroism (226861) | 128.8 |  |  | 13.2 | 141.9 | 138.0 | 142.0 | 137.1 | 133.3 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Raider Gauntlets (272096) | 129.1 |  |  |  | 129.1 | 123.0 | 129.4 | 120.0 | 121.2 | top |  |
| 5 | Heavy Thorium Gauntlets (279264) | 118.7 |  |  |  | 118.7 | 112.8 | 118.8 | 102.5 | 107.5 | top, guide |  |
| 6 | Raider Gloves (272099) | 116.1 |  |  |  | 116.1 | 108.8 | 116.9 | 102.2 | 113.7 | top |  |
| 7 | Death Grips (18722) | 90.1 |  |  |  | 90.1 | 115.4 | 90.4 | 86.2 | 83.0 | top |  |
| 8 | Storm Gauntlets (12632) | 33.6 | 23.9 |  |  | 57.5 | 113.2 | 58.1 | 55.2 | 52.5 | top |  |
| 9 | Gauntlets of Valor (16737) | 97.7 |  |  | 14.8 | 112.4 | 108.0 | 112.6 | 103.1 | 104.1 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Reiver Claws (13162) | 111.9 |  |  |  | 111.9 | 108.7 | 112.0 | 107.1 | 103.1 | top, guide |  |
| 11 | Handguards of Heroism (226870) | 97.2 |  |  | 13.2 | 110.4 | 105.3 | 110.5 | 92.1 | 99.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 12 | Bloodmail Gauntlets (14615) | 91.6 |  |  | 17.0 | 108.6 | 106.0 | 108.6 | 105.7 | 103.5 | top |  |
| 13 | Timbermaw Brawlers (19049) | 106.2 |  |  |  | 106.2 | 100.3 | 106.6 | 98.3 | 104.0 | top |  |
| 14 | Officer's Gloves (250551) | 104.4 |  |  |  | 104.4 | 99.6 | 104.7 | 96.2 | 97.2 | top |  |
| 15 | Edgemaster's Handguards (14551) | 89.6 |  | 14.7 |  | 104.4 | 96.4 | 104.5 | 96.4 | 95.6 | top, guide |  |
| 16 | Gauntlets of Accuracy (18349) | 50.0 |  |  |  | 50.0 | 104.1 | 51.0 | 41.6 | 46.9 | top |  |
| 17 | Stormshroud Gloves (21278) | 41.3 |  |  | 5.5 | 46.8 | 103.5 | 47.4 | 46.0 | 44.9 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 18 | Clutchmother's Guards (286618) | 47.2 |  |  |  | 47.2 | 102.5 | 47.8 | 43.3 | 39.2 | top |  |
| 19 | Octofinger Gauntlets (280086) | 59.5 |  |  |  | 59.5 | 102.2 | 60.0 | 46.4 | 49.2 | top, guide |  |
| 20 | Gordok's Handguards (18366) | 101.2 |  |  |  | 101.2 | 98.7 | 101.3 | 96.8 | 93.2 | top |  |
| 21 | Raider Gloves (272100) | 99.7 |  |  |  | 99.7 | 93.4 | 100.3 | 87.8 | 97.6 | top |  |
| 22 | Stronghold Gauntlets (12639) | 99.8 |  |  |  | 99.8 | 96.1 | 99.9 | 86.4 | 88.4 | top, guide |  |
| 23 | Boneclenched Gauntlets (14525) | 99.6 |  |  |  | 99.6 | 94.9 | 99.7 | 88.4 | 89.7 | top |  |
| 24 | Gloves of the Dawn (19057) | 99.2 |  |  |  | 99.2 | 95.3 | 99.2 | 94.6 | 91.0 | top |  |
| 25 | Fists of Phalanx (11745) | 98.8 |  |  |  | 98.8 | 94.9 | 98.8 | 94.5 | 91.1 | top |  |
| 26 | Vice Grips of the Tiger (9640, suffix 701) | 94.8 |  |  |  | 94.8 | 90.5 | 95.1 | 86.8 | 89.9 | top |  |
| 28 | Hyperion Gauntlets of the Tiger (10386, suffix 707) | 91.1 |  |  |  | 91.1 | 86.8 | 91.4 | 81.9 | 85.6 | top |  |
| 30 | Imperial Plate Gauntlets (250589) | 75.3 |  |  | 14.9 | 90.2 | 87.3 | 90.3 | 86.1 | 82.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 33 | Shadowcraft Gloves (16712) | 75.4 |  |  | 12.7 | 88.1 | 83.6 | 88.5 | 80.3 | 85.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Dreadmist Wraps (16705) | 26.4 |  |  | 2.6 | 28.9 | 84.5 | 29.6 | 27.7 | 25.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Lightforge Gauntlets (16724) | 79.6 |  |  | 2.6 | 82.2 | 79.2 | 82.2 | 77.7 | 74.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Gauntlets of Elements (16672) | 26.0 |  |  | 2.6 | 28.6 | 79.1 | 29.2 | 26.5 | 24.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Blessed Plate Gauntlet (250588) | 58.6 |  |  | 17.5 | 76.1 | 73.9 | 76.2 | 72.1 | 68.6 | set partner |  |
| 75 | Beaststalker's Gloves (16676) | 59.7 |  |  | 12.7 | 72.3 | 68.9 | 72.8 | 63.6 | 68.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Savage Gladiator Grips (11730) | 68.4 |  |  |  | 68.4 | 64.8 | 68.7 | 61.6 | 63.4 | unvalued: set not in the sim |  |
| 135 | Gloves of Holy Might (867) | 48.2 |  |  |  | 48.2 | 47.5 | 48.2 | 47.4 | 47.0 | guide |  |
| 178 | Wildheart Gloves (16717) | 8.6 |  |  | 14.0 | 22.6 | 22.5 | 22.6 | 21.7 | 20.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Magister's Gloves (16684) | 17.5 |  |  | 2.6 | 20.1 | 19.2 | 20.1 | 19.1 | 18.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Devout Gloves (16692) | 17.1 |  |  | 2.6 | 19.6 | 18.8 | 19.7 | 18.6 | 17.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (34 of 1758 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Brigam Girdle (13142) | 94.8 |  |  |  | 94.8 | 147.8 | 95.4 | 90.1 | 85.4 | top, guide |  |
| 2 | Valiant's Waistguard (272403) | 131.4 |  |  |  | 131.4 | 124.2 | 132.0 | 116.5 | 124.7 | top, current |  |
| 3 | Defiler's Plate Girdle (20204) | 118.3 |  |  | 12.0 | 130.3 | 126.8 | 130.3 | 126.0 | 122.7 | top |  |
| 4 | Belt of Heroism (226864) | 109.7 |  |  | 13.2 | 122.9 | 117.7 | 123.2 | 113.9 | 115.0 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Waistguard of Heroism (226866) | 104.5 |  |  | 13.2 | 117.7 | 112.3 | 117.9 | 104.4 | 108.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Belt of Valor (16736) | 98.7 |  |  | 14.8 | 113.5 | 108.3 | 113.7 | 100.9 | 105.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Marksman's Girdle (22232) | 60.5 |  |  |  | 60.5 | 113.6 | 61.6 | 49.8 | 58.2 | top |  |
| 8 | Defiler's Chain Girdle (20150) | 99.7 |  |  | 12.0 | 111.7 | 108.7 | 111.7 | 109.0 | 106.9 | top |  |
| 9 | Omokk's Girth Restrainer (13959) | 107.5 |  |  |  | 107.5 | 104.6 | 107.6 | 103.5 | 100.4 | top, guide |  |
| 10 | Defiler's Lamellar Girdle (20177) | 106.9 |  |  |  | 106.9 | 104.0 | 106.9 | 102.9 | 99.9 | top |  |
| 11 | Might of the Timbermaw (19044) | 105.2 |  |  |  | 105.2 | 99.2 | 105.6 | 97.4 | 103.2 | top |  |
| 12 | Bloodmail Belt (14614) | 88.1 |  |  | 17.0 | 105.1 | 100.4 | 105.5 | 97.1 | 100.8 | top |  |
| 13 | Defiler's Leather Girdle (20190) | 91.5 |  |  | 12.0 | 103.5 | 100.9 | 103.6 | 101.6 | 100.0 | top |  |
| 14 | Handcrafted Mastersmith Girdle (13502) | 103.2 |  |  |  | 103.2 | 98.8 | 103.5 | 93.2 | 93.5 | top, guide |  |
| 15 | Officer's Waistguard (250571) | 101.4 |  |  |  | 101.4 | 96.5 | 101.7 | 93.0 | 94.6 | top, guide |  |
| 16 | Frostwolf Plate Belt (19087) | 100.6 |  |  |  | 100.6 | 96.1 | 100.8 | 93.5 | 93.8 | top |  |
| 17 | Cliff Walker's Cinch (260184) | 99.3 |  |  |  | 99.3 | 94.7 | 99.6 | 92.0 | 92.9 | top |  |
| 18 | Lightforge Belt (16723) | 68.5 |  |  | 2.6 | 71.1 | 97.0 | 71.4 | 67.3 | 63.8 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Girdle of the Dawn (19051) | 95.0 |  |  |  | 95.0 | 91.2 | 95.0 | 90.9 | 87.7 | top |  |
| 20 | Defiler's Plate Girdle (20205) | 92.4 |  |  |  | 92.4 | 90.1 | 92.4 | 88.8 | 86.0 | top |  |
| 21 | Blessed Plate Belt (250592) | 73.0 |  |  | 17.5 | 90.5 | 87.7 | 90.5 | 87.0 | 84.3 | top |  |
| 22 | Defiler's Lamellar Girdle (20179) | 89.0 |  |  |  | 89.0 | 86.9 | 89.0 | 85.7 | 83.3 | top |  |
| 25 | Shadowcraft Belt (16713) | 74.6 |  |  | 12.7 | 87.2 | 82.7 | 87.6 | 79.5 | 85.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Sentinel's Waistguard (250572) | 86.0 |  |  |  | 86.0 | 81.4 | 86.1 | 72.9 | 77.4 | guide |  |
| 32 | Imperial Plate Belt (12424) | 69.8 |  |  | 14.9 | 84.7 | 81.9 | 84.8 | 81.1 | 78.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 48 | Beaststalker's Belt (16680) | 65.1 |  |  | 12.7 | 77.7 | 74.3 | 78.0 | 71.1 | 74.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Girdle of Extracted Answers (276742) | 77.9 |  |  |  | 77.9 | 74.7 | 78.0 | 73.8 | 70.3 | guide |  |
| 64 | Defiler's Mail Girdle (20195) | 60.9 |  |  | 12.0 | 72.9 | 71.7 | 72.9 | 70.3 | 68.1 | set partner |  |
| 102 | Defiler's Lizardhide Girdle (20171) | 52.7 |  |  | 3.7 | 56.5 | 55.7 | 56.5 | 54.6 | 53.0 | set partner |  |
| 114 | Cord of Elements (16673) | 49.2 |  |  | 2.6 | 51.8 | 49.2 | 51.9 | 48.8 | 46.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Wildheart Belt (16716) | 21.4 |  |  | 14.0 | 35.4 | 34.4 | 35.4 | 33.9 | 32.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Dreadmist Belt (16702) | 21.4 |  |  | 2.6 | 24.0 | 22.6 | 24.1 | 22.6 | 21.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Magister's Belt (16685) | 14.9 |  |  | 2.6 | 17.5 | 16.5 | 17.6 | 16.4 | 15.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 189 | Devout Belt (16696) | 10.3 |  |  | 2.6 | 12.9 | 12.4 | 12.9 | 12.2 | 11.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (38 of 2102 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 160.5 |  |  |  | 160.5 | 269.8 | 161.7 | 155.0 | 149.8 | top, current |  |
| 2 | Outrider's Plate Legguards (22651) | 196.7 |  |  |  | 196.7 | 246.8 | 197.4 | 188.7 | 181.5 | top |  |
| 3 | Outrider's Chain Leggings (22673) | 154.0 |  |  |  | 154.0 | 203.3 | 155.6 | 134.8 | 148.0 | top |  |
| 4 | Handcrafted Mastersmith Leggings (13498) | 200.3 |  |  |  | 200.3 | 187.8 | 200.5 | 188.0 | 183.7 | top, guide |  |
| 5 | Legplates of Valor (16732) | 184.4 |  |  | 14.8 | 199.2 | 191.4 | 199.5 | 187.7 | 187.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Azerothium Legplates (279265) | 189.4 |  |  |  | 189.4 | 180.3 | 190.0 | 173.4 | 175.5 | top, guide |  |
| 7 | Legguards of Heroism (226868) | 173.1 |  |  | 13.2 | 186.3 | 179.2 | 186.4 | 172.3 | 170.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Legplates of Heroism (226859) | 163.7 |  |  | 13.2 | 176.9 | 169.6 | 177.3 | 164.7 | 165.1 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Cloudkeeper Legplates (14554) | 170.0 |  |  |  | 170.0 | 161.8 | 170.6 | 154.0 | 157.8 | top |  |
| 10 | Legplates of Reinforced Crystal (280024) | 154.3 |  |  |  | 154.3 | 149.4 | 154.4 | 147.2 | 141.4 | top, guide |  |
| 11 | Outrider's Leather Pants (22740) | 145.4 |  |  |  | 145.4 | 138.0 | 146.3 | 129.4 | 139.6 | top |  |
| 12 | Eldritch Reinforced Legplates (18380) | 142.6 |  |  |  | 142.6 | 138.3 | 142.7 | 135.8 | 130.1 | top |  |
| 13 | Warbear Woolies (15065) | 140.2 |  |  |  | 140.2 | 132.4 | 140.7 | 129.9 | 137.2 | top |  |
| 14 | Legplates of Vigilance (22328) | 87.7 |  |  |  | 87.7 | 140.0 | 88.4 | 67.7 | 72.9 | top, guide |  |
| 15 | Plaguehound Leggings (18736) | 88.7 |  |  |  | 88.7 | 139.6 | 90.1 | 74.0 | 86.6 | top |  |
| 16 | Legguards of the Chromatic Defier (12903) | 137.5 |  |  |  | 137.5 | 128.9 | 138.5 | 118.9 | 130.6 | top |  |
| 17 | Direwing Legguards (13075) | 137.3 |  |  |  | 137.3 | 130.9 | 137.8 | 124.2 | 126.1 | top |  |
| 18 | Lightforge Legplates (16728) | 134.1 |  |  | 2.6 | 136.7 | 130.9 | 137.0 | 126.4 | 125.6 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Blademaster Leggings (12963) | 83.0 |  |  |  | 83.0 | 136.5 | 83.6 | 64.4 | 77.8 | top, guide |  |
| 20 | Outrider's Lizardhide Pants (22741) | 134.4 |  |  |  | 134.4 | 127.5 | 134.7 | 125.8 | 127.3 | top |  |
| 21 | Enchanted Thorium Leggings (12619) | 132.6 |  |  |  | 132.6 | 126.6 | 132.7 | 118.4 | 118.8 | top |  |
| 22 | Lavacrest Leggings (11802) | 129.6 |  |  |  | 129.6 | 124.6 | 129.7 | 123.5 | 118.6 | top |  |
| 23 | Bloodmail Legguards (14612) | 112.0 |  |  | 17.0 | 129.0 | 123.4 | 129.4 | 119.6 | 122.0 | top |  |
| 24 | Hyperion Legplates of the Tiger (10389, suffix 723) | 128.6 |  |  |  | 128.6 | 122.6 | 129.1 | 115.3 | 120.8 | top |  |
| 26 | Outrider's Mail Leggings (22676) | 128.0 |  |  |  | 128.0 | 123.8 | 128.1 | 123.0 | 118.7 | top |  |
| 27 | Imperial Plate Leggings (12429) | 112.8 |  |  | 14.9 | 127.8 | 123.4 | 127.8 | 121.5 | 116.3 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 31 | Black Dragonscale Leggings (15052) | 102.1 |  |  | 19.3 | 121.5 | 116.1 | 121.9 | 115.8 | 112.7 | set partner |  |
| 32 | Savage Gladiator Leggings (11728) | 119.3 |  |  |  | 119.3 | 112.8 | 119.9 | 107.3 | 112.6 | unvalued: set not in the sim |  |
| 38 | Beaststalker's Pants (16678) | 101.3 |  |  | 12.7 | 113.9 | 108.0 | 114.7 | 99.3 | 109.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Defias Enforcer's Legguards (276746) | 59.6 |  |  |  | 59.6 | 111.2 | 61.2 | 47.5 | 55.9 | unvalued: set not in the sim |  |
| 52 | Blessed Plate Leggings (250591) | 88.1 |  |  | 17.5 | 105.6 | 102.3 | 105.7 | 99.6 | 94.2 | set partner |  |
| 67 | Shadowcraft Pants (16709) | 83.1 |  |  | 12.7 | 95.8 | 90.2 | 96.5 | 82.6 | 92.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Stormshroud Pants (15057) | 76.5 |  |  | 5.5 | 82.0 | 80.9 | 82.0 | 72.2 | 78.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 92 | Magister's Leggings (16687) | 27.9 |  |  | 2.6 | 30.5 | 80.3 | 31.0 | 29.1 | 27.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Wildheart Kilt (16719) | 66.2 |  |  | 14.0 | 80.2 | 77.1 | 80.2 | 77.6 | 75.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Kilt of Elements (16668) | 38.7 |  |  | 2.6 | 41.3 | 39.6 | 41.5 | 37.3 | 34.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Dreadmist Leggings (16699) | 31.0 |  |  | 2.6 | 33.6 | 31.9 | 33.6 | 31.8 | 30.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Devout Skirt (16694) | 25.6 |  |  | 2.6 | 28.1 | 26.8 | 28.2 | 26.6 | 25.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (39 of 1754 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleboots of Heroism (226857) | 121.3 |  |  | 13.2 | 134.5 | 186.5 | 135.2 | 128.6 | 123.1 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Sabatons of Heroism (226871) | 110.0 |  |  | 13.2 | 123.2 | 158.2 | 123.7 | 114.2 | 110.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Furbolg Berserker's Boots (287033) | 153.7 |  |  |  | 153.7 | 143.3 | 153.9 | 143.6 | 141.2 | top, current |  |
| 4 | Bloodmail Boots (14616) | 76.6 |  |  | 17.0 | 93.6 | 146.8 | 94.4 | 87.2 | 88.1 | top |  |
| 5 | Defiler's Plate Greaves (20208) | 113.4 |  |  | 12.0 | 125.4 | 120.1 | 125.8 | 115.0 | 116.7 | top |  |
| 6 | Windreaver Greaves (13967) | 61.8 |  |  |  | 61.8 | 115.1 | 62.9 | 51.1 | 58.6 | top, guide |  |
| 7 | Boots of Valor (16734) | 97.0 |  |  | 14.8 | 111.8 | 107.3 | 112.0 | 102.4 | 101.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Drudge Boots (21532) | 111.1 |  |  |  | 111.1 | 104.7 | 111.7 | 100.8 | 106.7 | top |  |
| 9 | Depleted Thorium Sabatons (279263) | 111.4 |  |  |  | 111.4 | 106.9 | 111.5 | 105.0 | 99.5 | top |  |
| 10 | Ribsteel Footguards (13259) | 108.2 |  |  |  | 108.2 | 103.1 | 108.5 | 98.3 | 98.5 | top, guide |  |
| 11 | Sapphiron's Scale Boots (13070) | 107.7 |  |  |  | 107.7 | 102.8 | 108.0 | 98.8 | 99.1 | top, guide |  |
| 12 | Defiler's Lamellar Greaves (20181) | 107.3 |  |  |  | 107.3 | 102.5 | 107.7 | 97.2 | 99.2 | top |  |
| 13 | Battlechaser's Greaves (12555) | 105.3 |  |  |  | 105.3 | 100.3 | 105.7 | 95.3 | 98.2 | top |  |
| 14 | Grimy Metal Boots (18521) | 102.3 |  |  |  | 102.3 | 98.1 | 102.4 | 87.8 | 90.5 | top, guide |  |
| 15 | Officer's Sabatons (250561) | 99.0 |  |  |  | 99.0 | 94.4 | 99.3 | 90.6 | 91.4 | top |  |
| 16 | Lavawalker Greaves (13527) | 73.8 |  |  |  | 73.8 | 98.1 | 74.6 | 66.5 | 62.8 | top |  |
| 17 | Clutchlord's Stompers (275627) | 96.8 |  |  |  | 96.8 | 93.0 | 96.8 | 91.9 | 88.1 | top |  |
| 18 | Imperial Plate Boots (12426) | 81.4 |  |  | 14.9 | 96.4 | 93.3 | 96.4 | 91.8 | 87.9 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 19 | Exalted Sabatons of the Tiger (14978, suffix 707) | 94.2 |  |  |  | 94.2 | 89.9 | 94.5 | 84.6 | 88.0 | top |  |
| 20 | Hyperion Greaves of the Tiger (10385, suffix 707) | 93.7 |  |  |  | 93.7 | 89.5 | 94.1 | 84.2 | 87.7 | top |  |
| 21 | Defiler's Plate Greaves (20211) | 93.2 |  |  |  | 93.2 | 88.9 | 93.5 | 84.5 | 85.8 | top |  |
| 22 | Master Cannoneer Boots (13381) | 92.6 |  |  |  | 92.6 | 89.3 | 92.7 | 87.0 | 83.0 | top |  |
| 23 | Defiler's Leather Boots (20186) | 80.2 |  |  | 12.0 | 92.2 | 87.8 | 92.6 | 84.2 | 87.6 | top |  |
| 24 | Greaves of Withering Despair (22240) | 36.5 |  |  |  | 36.5 | 92.1 | 37.2 | 34.0 | 31.0 | top |  |
| 25 | Savage Gladiator Greaves (11731) | 91.5 |  |  |  | 91.5 | 86.4 | 91.9 | 81.8 | 86.6 | top, unvalued: set not in the sim |  |
| 26 | Shadowcraft Boots (16711) | 65.7 |  |  | 12.7 | 78.3 | 91.0 | 79.1 | 67.7 | 76.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Lightforge Boots (16725) | 88.0 |  |  | 2.6 | 90.5 | 87.1 | 90.6 | 85.2 | 80.5 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Blessed Plate Boots (250587) | 72.0 |  |  | 17.5 | 89.5 | 86.8 | 89.5 | 85.6 | 82.5 | top |  |
| 34 | Beaststalker's Boots (16675) | 74.0 |  |  | 12.7 | 86.7 | 82.2 | 87.3 | 74.8 | 82.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Defiler's Chain Greaves (20154) | 73.5 |  |  | 12.0 | 85.5 | 81.4 | 86.0 | 75.6 | 79.8 | set partner |  |
| 37 | Defiler's Mail Greaves (20199) | 73.5 |  |  | 12.0 | 85.5 | 81.4 | 86.0 | 75.6 | 79.8 | set partner |  |
| 62 | Defiler's Lizardhide Boots (20167) | 72.1 |  |  | 3.7 | 75.8 | 72.0 | 76.1 | 69.6 | 70.9 | set partner |  |
| 96 | Defias Enforcer's Prowlers (287021) | 63.9 |  |  |  | 63.9 | 60.8 | 64.0 | 61.7 | 59.7 | unvalued: set not in the sim |  |
| 142 | Boots of Elements (16670) | 39.2 |  |  | 2.6 | 41.7 | 39.9 | 42.0 | 35.7 | 38.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Wildheart Boots (16715) | 24.5 |  |  | 14.0 | 38.5 | 37.4 | 38.5 | 36.7 | 35.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Dreadmist Sandals (16704) | 32.0 |  |  | 2.6 | 34.6 | 32.8 | 34.7 | 32.9 | 31.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 189 | Devout Sandals (16691) | 18.8 |  |  | 2.6 | 21.4 | 20.4 | 21.4 | 20.2 | 19.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 192 | Stormcloth Boots (10039) | 20.2 |  |  |  | 20.2 | 19.1 | 20.3 | 19.1 | 18.0 | unvalued: set not in the sim |  |
| 194 | Magister's Boots (16682) | 16.9 |  |  | 2.6 | 19.5 | 18.6 | 19.5 | 18.5 | 17.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (31 of 797 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 64.3 |  |  |  | 64.3 | 119.4 | 65.0 | 63.9 | 62.8 | top, current |  |
| 2 | Cutthroat's Signet (272408) | 43.4 |  |  |  | 43.4 | 97.2 | 44.4 | 37.0 | 42.9 | top, guide |  |
| 3 | Blackstone Ring (17713) | 34.8 |  |  |  | 34.8 | 89.9 | 35.4 | 34.5 | 33.5 | top, guide |  |
| 4 | Venomvessel Ring (280015) | 19.8 |  |  |  | 19.8 | 81.2 | 20.4 | 19.2 | 17.8 | top, guide |  |
| 5 | Tarnished Elven Ring (18500) | 23.2 |  |  |  | 23.2 | 78.3 | 24.0 | 19.1 | 23.6 | top |  |
| 6 | Rune Band of Wizardry (22339) | 16.3 |  |  |  | 16.3 | 72.3 | 17.0 | 16.1 | 15.0 | top, guide |  |
| 7 | Myrmidon's Signet (2246) | 69.4 |  |  |  | 69.4 | 65.2 | 69.7 | 65.0 | 67.3 | top, current |  |
| 8 | Legionnaire's Band (19510) | 66.6 |  |  |  | 66.6 | 62.5 | 66.9 | 61.1 | 66.2 | top |  |
| 9 | Signet of the Soulless Rider (284102) | 38.9 |  |  |  | 38.9 | 65.5 | 39.2 | 38.8 | 38.7 | top, unvalued: set not in the sim |  |
| 10 | Channeler's Ring (272406) | 4.9 |  |  |  | 4.9 | 61.5 | 5.5 | 5.1 | 4.6 | top |  |
| 11 | Ring of Demonic Guile (18314) | 2.9 |  |  |  | 2.9 | 59.6 | 3.4 | 3.0 | 2.5 | top |  |
| 12 | Painweaver Band (13098) | 57.7 |  |  |  | 57.7 | 56.2 | 57.7 | 57.1 | 56.6 | top, guide |  |
| 13 | Band of the Ogre King (18522) | 57.1 |  |  |  | 57.1 | 54.1 | 57.2 | 56.0 | 55.2 | top, guide |  |
| 14 | Queen Guard's Royal Seal (284282) | 54.8 |  |  |  | 54.8 | 51.5 | 55.0 | 50.8 | 54.4 | top |  |
| 15 | Legionnaire's Band (19511) | 54.2 |  |  |  | 54.2 | 50.8 | 54.4 | 49.7 | 53.9 | top |  |
| 16 | Magma Forged Band (22255) | 53.7 |  |  |  | 53.7 | 50.2 | 54.1 | 48.0 | 53.5 | top |  |
| 17 | Engraved Band (260219) | 52.7 |  |  |  | 52.7 | 50.9 | 52.7 | 52.5 | 52.8 | top |  |
| 18 | Opal Ring of the Tiger (11980, suffix 699) | 51.8 |  |  |  | 51.8 | 48.6 | 52.1 | 47.0 | 52.6 | top |  |
| 19 | Prismatic Band of the Tiger (12017, suffix 698) | 49.8 |  |  |  | 49.8 | 46.7 | 50.1 | 45.3 | 50.5 | top |  |
| 20 | Band of Flesh (13373) | 49.3 |  |  |  | 49.3 | 46.5 | 49.5 | 46.4 | 46.4 | top, guide |  |
| 21 | Don Mauricio's Band of Domination (22433) | 48.0 |  |  |  | 48.0 | 46.9 | 48.0 | 47.4 | 46.8 | top |  |
| 22 | Peridot Circle of the Tiger (11979, suffix 696) | 47.1 |  |  |  | 47.1 | 44.2 | 47.4 | 42.7 | 47.8 | top |  |
| 23 | Vermilion Band of the Tiger (11992, suffix 696) | 47.1 |  |  |  | 47.1 | 44.2 | 47.4 | 42.7 | 47.8 | top |  |
| 24 | Granite Ring of the Tiger (12005, suffix 696) | 47.1 |  |  |  | 47.1 | 44.2 | 47.4 | 42.7 | 47.8 | top |  |
| 25 | Jungle Ring of the Tiger (12016, suffix 696) | 47.1 |  |  |  | 47.1 | 44.2 | 47.4 | 42.7 | 47.8 | top |  |
| 26 | Drakeclaw Band of the Tiger (10795, suffix 695) | 47.5 |  |  |  | 47.5 | 44.2 | 47.8 | 40.0 | 47.8 | top |  |
| 27 | Ezra's Seal of Authenticity (276396) | 46.8 |  |  |  | 46.8 | 43.7 | 46.9 | 38.8 | 44.1 | top, guide |  |
| 28 | Band of Vigor (18302) | 46.2 |  |  |  | 46.2 | 43.4 | 46.5 | 42.6 | 45.7 | top |  |
| 29 | Ouroboros Ring (260216) | 45.8 |  |  |  | 45.8 | 43.6 | 45.8 | 43.8 | 42.1 | top |  |
| 32 | Sawyer Family Seal (276333) | 43.8 |  |  |  | 43.8 | 42.0 | 43.9 | 43.0 | 41.9 | top |  |
| 123 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (60 of 103 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 210.7 |  |  | 210.7 | 210.7 | 210.7 | 210.7 | 210.7 | top, current |  |
| 2 | Adaptive Combat Assistant (272437) | 82.3 | 26.7 |  |  | 109.0 | 100.5 | 109.2 | 102.3 | 103.2 | top, current |  |
| 3 | Royal Seal of Eldre'Thalas (18466) | 64.8 |  |  |  | 64.8 | 62.7 | 64.7 | 64.3 | 63.6 | top, guide |  |
| 4 | Smolderweb's Eye (13213) | 2.9 |  |  |  | 2.9 | 59.6 | 3.4 | 3.0 | 2.6 | top, guide |  |
| 5 | Rune of the Guard Captain (19120) | 18.0 |  |  |  | 18.0 | 57.0 | 18.4 | 18.1 | 17.8 | top, guide |  |
| 6 | Heart of Wyrmthalak (22321) | 4.8 | 42.3 |  |  | 47.1 | 45.7 | 47.5 | 45.1 | 45.1 | top, guide |  |
| 7 | Behemoth Bones (280065) | 38.8 |  |  |  | 38.8 | 37.0 | 38.8 | 38.7 | 38.8 | top, guide |  |
| 8 | Hand of Justice (11815) | 13.7 | 23.6 |  |  | 37.3 | 36.7 | 37.3 | 37.3 | 37.3 | top, guide |  |
| 9 | Darkmoon Card: Maelstrom (19289) | 0.0 | 35.7 |  |  | 35.7 | 35.7 | 35.7 | 35.7 | 35.7 | top, guide |  |
| 10 | Counterattack Lodestone (18537) | 34.2 |  |  |  | 34.2 | 32.6 | 34.2 | 34.2 | 34.2 | top, guide |  |
| 11 | Blackhand's Breadth (13965) | 30.4 |  |  |  | 30.4 | 30.4 | 30.4 | 30.5 | 30.7 | top, guide |  |
| 12 | Cannonball Runner (13382) | 1.4 |  |  |  | 1.4 | 29.8 | 1.7 | 1.5 | 1.3 | top, guide: unmodelled use |  |
| 13 | Lucky Shovelnose Tuft (280060) | 29.4 |  |  |  | 29.4 | 28.0 | 29.4 | 29.3 | 29.4 | top |  |
| 14 | Vigilance Charm (18370) | 26.8 |  |  |  | 26.8 | 25.5 | 26.8 | 26.6 | 26.7 | top |  |
| 15 | Scalding Flamehoof (280074) | 24.9 |  |  |  | 24.9 | 23.3 | 25.0 | 22.8 | 24.6 | top, guide |  |
| 16 | Thaelemaches' Talisman (276337) | 22.8 |  |  |  | 22.8 | 21.1 | 22.9 | 21.8 | 21.8 | top |  |
| 17 | Winds of Tanaris (286556) | 18.3 |  |  |  | 18.3 | 17.4 | 18.3 | 18.2 | 18.3 | top |  |
| 18 | Darkmoon Card: Heroism (19287) | 0.0 | 18.2 |  |  | 18.2 | 18.2 | 18.2 | 18.2 | 18.2 | top |  |
| 19 | Defiler's Talisman (20072) | 18.2 |  |  |  | 18.2 | 17.0 | 18.2 | 17.3 | 16.4 | top, unvalued: unmodelled use |  |
| 20 | Bolt's Charged Eyeball (280032) | 0.0 | 17.5 |  |  | 17.5 | 17.5 | 17.5 | 17.5 | 17.5 | top |  |
| 21 | Jewel of the Guard Captain (270225) | 17.0 |  |  |  | 17.0 | 16.9 | 17.0 | 17.1 | 17.1 | top |  |
| 22 | Relentless Raider's Seal (272060) | 16.6 |  |  |  | 16.6 | 15.2 | 16.7 | 15.3 | 14.5 | top |  |
| 24 | Defiler's Talisman (21115) | 15.1 |  |  |  | 15.1 | 14.2 | 15.2 | 14.4 | 13.6 | unvalued: unmodelled use |  |
| 27 | Frostwolf Insignia Rank 6 (17909) | 11.0 |  |  |  | 11.0 | 9.1 | 11.0 | -6.4 | 8.5 | unvalued: unmodelled use |  |
| 28 | Defender's Grip Stabilizer (272440) | 7.9 |  |  |  | 7.9 | 6.3 | 8.0 | -3.6 | 6.7 | guide |  |
| 29 | Glimmering Mithril Insignia (10418) | 7.4 |  |  |  | 7.4 | 7.3 | 7.4 | 6.4 | 5.7 | unvalued: unmodelled use |  |
| 30 | Hyper-Radiant Flame Reflector (18638) | 6.6 |  |  |  | 6.6 | 4.6 | 7.1 | 3.9 | 3.8 | unvalued: unmodelled use |  |
| 31 | Force of Will (11810) | 2.4 | 4.5 |  |  | 6.9 | 6.4 | 7.0 | 3.4 | 6.6 | guide |  |
| 35 | Smotts' Compass (4130) | 5.5 |  |  |  | 5.5 | 4.6 | 5.5 | -3.2 | 4.2 | guide |  |
| 36 | Mark of Tyranny (13966) | 5.5 |  |  |  | 5.5 | 4.6 | 5.5 | -3.2 | 4.2 | guide |  |
| 37 | Frostwolf Insignia Rank 3 (17906) | 5.5 |  |  |  | 5.5 | 4.6 | 5.5 | -3.2 | 4.2 | unvalued: unmodelled use |  |
| 38 | Frostwolf Insignia Rank 4 (17907) | 5.5 |  |  |  | 5.5 | 4.6 | 5.5 | -3.2 | 4.2 | unvalued: unmodelled use |  |
| 39 | Frostwolf Insignia Rank 5 (17908) | 5.5 |  |  |  | 5.5 | 4.6 | 5.5 | -3.2 | 4.2 | unvalued: unmodelled use |  |
| 40 | Arena Grand Master (19024) | 5.5 |  |  |  | 5.5 | 4.6 | 5.5 | -3.2 | 4.2 | guide: unmodelled use |  |
| 41 | The Lion Horn of Stormwind (14557) | 4.9 |  |  |  | 4.9 | 3.8 | 4.9 | -2.2 | 4.1 | guide |  |
| 53 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (43 of 736 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Alcor's Sunrazor (14555) | 3.7 | 29.8 |  |  | 33.5 | 32.4 | 33.8 | 32.0 | 31.9 | top, current |  |
| 2 | Pip's Skinner (12709) | 22.8 |  | -25.6 |  | -2.8 | -3.9 | -2.8 | -2.8 | -2.8 | top |  |
| 3 | Bonescraper (13368) | 34.2 |  | -57.6 |  | -23.4 | -25.0 | -23.4 | -23.4 | -23.4 | top |  |
| 4 | Iceblade Hacker (13952) | 0.0 | 340.3 | -365.3 |  | -25.0 | -25.0 | -25.0 | -25.0 | -25.0 | top, guide |  |
| 5 | Dark Whisper Blade (20720) | 13.3 |  | -51.3 |  | -38.0 | -38.8 | -37.9 | -38.3 | -38.8 | top |  |
| 6 | Frightalon (14024) | 22.8 |  | -62.0 |  | -39.2 | -40.3 | -39.2 | -39.2 | -39.2 | top |  |
| 7 | Flurry Axe (871) | 0.0 | 118.0 | -157.5 |  | -39.4 | -39.4 | -39.4 | -39.4 | -39.4 | top |  |
| 8 | Felstriker (12590) | 0.0 | 60.7 | -113.5 |  | -52.8 | -52.8 | -52.8 | -52.8 | -52.8 | top, guide |  |
| 9 | Julie's Dagger (6660) | 0.0 |  | -53.9 |  | -53.9 | -53.9 | -53.9 | -53.9 | -53.9 | top, unvalued: unmodelled chance on hit |  |
| 10 | Blood Talon (12795) | 0.0 | 8.2 | -75.1 |  | -66.9 | -66.9 | -66.9 | -66.9 | -66.9 | top |  |
| 11 | Hookfang Shanker (11635) | 0.0 | 19.0 | -88.5 |  | -69.5 | -69.5 | -69.5 | -69.5 | -69.5 | top |  |
| 12 | King Mosh's Tooth (286613) | 37.2 |  | -117.0 |  | -79.8 | -82.3 | -79.5 | -84.6 | -79.1 | top |  |
| 13 | Scarlet Kris (5267) | 35.5 |  | -116.1 |  | -80.7 | -83.3 | -80.4 | -85.7 | -81.5 | top |  |
| 14 | Darrowspike (13984) | 0.0 | 26.2 | -120.6 |  | -94.4 | -94.4 | -94.4 | -94.4 | -94.4 | top |  |
| 15 | Tunnelweb Pincer (280085) | 39.4 |  | -137.9 |  | -98.5 | -100.4 | -98.3 | -102.0 | -99.1 | top |  |
| 16 | Vilerend Slicer (11603) | 0.0 | 36.4 | -134.7 |  | -98.3 | -98.3 | -98.3 | -98.3 | -98.3 | top |  |
| 17 | Shadowblade (2163) | 13.0 | 22.3 | -191.4 |  | -156.1 | -100.1 | -155.4 | -158.0 | -156.0 | top |  |
| 18 | Tooth of the Matriarch (280021) | 35.5 |  | -137.8 |  | -102.3 | -104.0 | -102.0 | -106.6 | -101.4 | top |  |
| 19 | Scout's Blade (19542) | 34.0 |  | -138.1 |  | -104.1 | -106.7 | -103.7 | -110.0 | -103.9 | top |  |
| 20 | Dire Nail of the Tiger (10828, suffix 689) | 35.7 |  | -143.3 |  | -107.6 | -109.8 | -107.4 | -110.7 | -107.1 | top |  |
| 21 | Lefty's Brass Knuckle (22317) | 45.8 |  | -154.7 |  | -108.8 | -111.8 | -108.5 | -114.1 | -108.0 | top |  |
| 23 | Darkspear Insurgent's Spellblade (272083) | 28.2 |  | -140.2 |  | -112.0 | -113.8 | -111.9 | -112.3 | -113.0 | top |  |
| 30 | Silent Fang (13953) | 0.0 |  | -121.2 |  | -121.2 | -121.2 | -121.2 | -121.2 | -121.2 | unvalued: unmodelled chance on hit |  |
| 33 | Enchanted Azsharite Felbane Dagger (10697) | 20.5 |  | -155.5 |  | -134.9 | -135.9 | -134.9 | -135.0 | -134.9 | unvalued: unmodelled use |  |
| 34 | Talon of Tor'Rel (280012) | 25.8 |  | -161.0 |  | -135.2 | -136.5 | -135.1 | -135.5 | -135.9 | guide |  |
| 38 | Mirah's Song (15806) | 42.4 |  | -181.5 |  | -139.1 | -141.8 | -138.9 | -143.1 | -138.5 | guide |  |
| 51 | Ironwood Blade (279259) | 42.4 |  | -254.0 |  | -211.5 | -156.9 | -210.9 | -212.3 | -213.6 | guide |  |
| 54 | Ironfoe (11684) | 0.0 | 143.2 | -301.0 |  | -157.9 | -157.9 | -157.9 | -157.9 | -157.9 | guide |  |
| 57 | Greenhammer (279261) | 37.3 |  | -252.4 |  | -215.1 | -160.8 | -214.3 | -219.2 | -216.6 | guide |  |
| 80 | Scaleguard Scimitar (280022) | 54.0 |  | -262.7 |  | -208.7 | -211.0 | -208.7 | -209.5 | -210.4 | guide |  |
| 84 | Hurd Smasher (13198) | 0.0 |  | -216.6 |  | -216.6 | -216.6 | -216.6 | -216.6 | -216.6 | unvalued: unmodelled chance on hit |  |
| 94 | Fist of Stone (17733) | 16.6 |  | -243.4 |  | -226.8 | -227.8 | -226.7 | -227.5 | -228.4 | unvalued: unmodelled chance on hit |  |
| 99 | Fist of Stone (17943) | 3.0 |  | -242.6 |  | -239.7 | -239.7 | -239.7 | -240.1 | -240.4 | unvalued: unmodelled chance on hit |  |
| 104 | Jang'thraze the Protector (9380) | 0.0 |  | -245.9 |  | -245.9 | -245.9 | -245.9 | -245.9 | -245.9 | unvalued: unmodelled use, chance on hit |  |
| 105 | Jang'thraze the Protector (11086) | 0.0 |  | -245.9 |  | -245.9 | -245.9 | -245.9 | -245.9 | -245.9 | unvalued: unmodelled use, chance on hit |  |
| 107 | Cinderedge Crescent (280029) | 46.3 |  | -293.5 |  | -247.2 | -248.9 | -247.2 | -247.9 | -248.6 | guide |  |
| 108 | Thrash Blade (17705) | 0.0 | 121.8 | -370.1 |  | -248.3 | -248.3 | -248.3 | -248.3 | -248.3 | guide |  |
| 116 | Fist of the Damned (10804) | 1.2 |  | -256.2 |  | -254.9 | -255.2 | -254.9 | -256.7 | -255.1 | unvalued: unmodelled chance on hit |  |
| 138 | Krol Blade (2244) | 56.7 |  | -336.9 |  | -280.2 | -281.6 | -280.2 | -280.6 | -280.7 | guide |  |
| 144 | Blade of Senseless Slaughter (284101) | 45.1 |  | -331.1 |  | -286.0 | -288.5 | -285.9 | -288.2 | -286.5 | unvalued: set not in the sim |  |
| 149 | Dal'Rend's Sacred Charge (12940) | 41.1 |  | -332.9 |  | -291.8 | -292.4 | -291.8 | -291.8 | -291.6 | guide |  |
| 194 | Demonfork (12621) | 0.0 |  | -351.5 |  | -351.5 | -351.5 | -351.5 | -351.5 | -351.5 | unvalued: unmodelled chance on hit |  |
| 198 | Serenity (12781) | 0.0 |  | -364.6 |  | -364.6 | -364.6 | -364.6 | -364.6 | -364.6 | unvalued: unmodelled chance on hit |  |

## offhand (23 of 1093 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Evergreen Shield (279262) | 333.5 |  |  |  | 333.5 | 327.0 | 333.5 | 308.9 | 287.2 | top, guide |  |
| 2 | The Immovable Object (19321) | 332.7 |  |  |  | 332.7 | 325.2 | 332.7 | 309.4 | 288.6 | top, guide |  |
| 3 | Intricately Runed Shield (18696) | 303.8 |  |  |  | 303.8 | 297.1 | 303.8 | 282.6 | 263.6 | top, guide |  |
| 4 | Observer's Shield (18485) | 249.6 |  |  |  | 249.6 | 301.6 | 250.2 | 229.3 | 210.8 | top, guide |  |
| 5 | Dreadguard's Protector (18756) | 296.4 |  |  |  | 296.4 | 289.4 | 296.4 | 275.6 | 257.6 | top, guide |  |
| 6 | Barrier Shield (18499) | 293.8 |  |  |  | 293.8 | 288.7 | 293.7 | 273.5 | 256.9 | top, guide |  |
| 7 | Petrified Bark Shield (18352) | 288.0 |  |  |  | 288.0 | 282.2 | 287.9 | 267.7 | 249.6 | top |  |
| 8 | Blackskull Shield (1169) | 287.0 |  |  |  | 287.0 | 275.2 | 287.1 | 262.5 | 247.1 | top, current | yes |
| 9 | Bloodfur Bulwark (280063) | 284.7 |  |  |  | 284.7 | 279.4 | 284.8 | 264.4 | 247.9 | top, guide |  |
| 10 | Fatebound Buckler (279831) | 284.6 |  |  |  | 284.6 | 277.3 | 284.7 | 263.3 | 249.0 | top |  |
| 11 | Avalanchion's Stony Hide (18673) | 283.9 |  |  |  | 283.9 | 277.5 | 283.9 | 262.9 | 244.1 | top, guide |  |
| 12 | Raptorscale Bulwark (280014) | 283.1 |  |  |  | 283.1 | 276.2 | 283.1 | 257.5 | 243.6 | top |  |
| 13 | Triumphant Shield of the Tiger (15687, suffix 699) | 279.6 |  |  |  | 279.6 | 272.3 | 279.9 | 255.8 | 244.8 | top |  |
| 14 | Masterwork Shield of the Tiger (10271, suffix 698) | 277.6 |  |  |  | 277.6 | 270.4 | 277.8 | 254.2 | 242.7 | top |  |
| 15 | Hyperion Shield of the Tiger (10367, suffix 698) | 277.6 |  |  |  | 277.6 | 270.4 | 277.8 | 254.2 | 242.7 | top |  |
| 16 | Exalted Shield of the Tiger (14982, suffix 698) | 277.6 |  |  |  | 277.6 | 270.4 | 277.8 | 254.2 | 242.7 | top |  |
| 17 | Mercurial Guard of the Tiger (10158, suffix 698) | 273.3 |  |  |  | 273.3 | 266.2 | 273.5 | 250.2 | 239.0 | top |  |
| 18 | Crest of Retribution (13375) | 273.3 |  |  |  | 273.3 | 267.9 | 273.3 | 253.7 | 237.7 | top |  |
| 19 | Wall of the Dead (1979) | 268.5 |  |  |  | 268.5 | 261.8 | 268.5 | 248.7 | 231.5 | top |  |
| 20 | Demon Guard of the Tiger (10366, suffix 696) | 266.4 |  |  |  | 266.4 | 259.5 | 266.6 | 243.6 | 232.6 | top |  |
| 21 | Draconian Deflector (12602) | 264.9 |  |  |  | 264.9 | 257.7 | 265.1 | 233.7 | 223.0 | top, guide |  |
| 23 | Heroic Guard of the Tiger (15887, suffix 696) | 264.3 |  |  |  | 264.3 | 257.5 | 264.5 | 241.8 | 231.0 | top |  |
| 25 | Sacred Protector (16998) | 263.4 |  |  |  | 263.4 | 257.7 | 263.4 | 242.0 | 223.1 | top |  |

## ranged (31 of 328 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Satyr's Bow (18323) | 7.4 |  |  |  | 7.4 | 64.0 | 8.0 | 7.6 | 7.1 | top, guide |  |
| 2 | Blackcrow (12651) | 8.7 |  |  |  | 8.7 | 59.3 | 9.3 | 7.5 | 8.6 | top, guide |  |
| 3 | Deep Jungle Rifle (280020) | 25.0 |  |  |  | 25.0 | 52.1 | 25.3 | 24.7 | 24.1 | top, guide |  |
| 4 | Bloodseeker (19107) | 35.7 |  |  |  | 35.7 | 33.5 | 35.8 | 32.5 | 36.1 | top, current |  |
| 5 | Truesight Rifle (280083) | 30.4 |  |  |  | 30.4 | 29.6 | 30.4 | 30.1 | 29.9 | top, guide |  |
| 6 | Precisely Calibrated Boomstick (2100) | 29.4 |  |  |  | 29.4 | 28.3 | 29.6 | 26.5 | 30.1 | top, guide |  |
| 7 | Crystal Slugthrower (20722) | 28.9 |  |  |  | 28.9 | 27.4 | 28.9 | 28.6 | 28.3 | top |  |
| 8 | Archstrike Bow of the Tiger (15289, suffix 684) | 28.3 |  |  |  | 28.3 | 26.5 | 28.4 | 25.6 | 28.7 | top |  |
| 9 | Ankle Slicers (284587) | 27.3 |  |  |  | 27.3 | 25.8 | 27.3 | 26.6 | 26.0 | top |  |
| 10 | Hawkeye Bow of the Bear (15296, suffix 1194) | 25.1 |  |  |  | 25.1 | 23.8 | 25.2 | 24.6 | 24.2 | top |  |
| 10 | Hawkeye Bow of the Beast (15296, suffix 990031) | 26.8 |  |  |  | 26.8 | 25.0 | 26.9 | 24.5 | 26.0 | top |  |
| 10 | Hawkeye Bow of the Tiger (15296, suffix 683) | 26.2 |  |  |  | 26.2 | 24.6 | 26.4 | 24.0 | 26.6 | top |  |
| 11 | Eaglehorn Long Bow (13023) | 26.4 |  |  |  | 26.4 | 24.4 | 26.7 | 21.8 | 26.5 | top |  |
| 12 | Gorewood Bow (16996) | 25.1 |  |  |  | 25.1 | 23.5 | 25.2 | 23.1 | 23.9 | top, guide |  |
| 13 | Riphook (12653) | 25.1 |  |  |  | 25.1 | 23.9 | 25.1 | 25.1 | 25.1 | top |  |
| 14 | Willey's Portable Howitzer (13380) | 25.0 |  |  |  | 25.0 | 23.6 | 25.1 | 24.4 | 23.7 | top |  |
| 15 | Guttbuster (13139) | 24.3 |  |  |  | 24.3 | 22.6 | 24.5 | 20.8 | 24.9 | top |  |
| 16 | Heartseeking Crossbow (13040) | 24.4 |  |  |  | 24.4 | 22.5 | 24.6 | 20.2 | 24.4 | top |  |
| 17 | Flightblade Throwing Axe (13173) | 24.1 |  |  |  | 24.1 | 22.9 | 24.1 | 24.0 | 24.1 | top |  |
| 18 | Carapace Spine Crossbow (18738) | 23.8 |  |  |  | 23.8 | 22.1 | 24.0 | 21.0 | 22.8 | top |  |
| 19 | Blasthorn Bow of the Beast (15288, suffix 990159) | 23.2 |  |  |  | 23.2 | 21.8 | 23.3 | 21.5 | 22.5 | top |  |
| 19 | Blasthorn Bow of the Tiger (15288, suffix 681) | 23.6 |  |  |  | 23.6 | 22.1 | 23.7 | 21.3 | 23.9 | top |  |
| 20 | Quillfire Bow of the Tiger (15295, suffix 681) | 23.6 |  |  |  | 23.6 | 22.1 | 23.7 | 21.3 | 23.9 | top |  |
| 21 | Burnside Rifle of the Beast (15324, suffix 990159) | 23.2 |  |  |  | 23.2 | 21.8 | 23.3 | 21.5 | 22.5 | top |  |
| 21 | Burnside Rifle of the Tiger (15324, suffix 681) | 23.6 |  |  |  | 23.6 | 22.1 | 23.7 | 21.3 | 23.9 | top |  |
| 22 | Sharpshooter Harquebus of the Beast (15325, suffix 990159) | 23.2 |  |  |  | 23.2 | 21.8 | 23.3 | 21.5 | 22.5 | top |  |
| 22 | Sharpshooter Harquebus of the Tiger (15325, suffix 681) | 23.6 |  |  |  | 23.6 | 22.1 | 23.7 | 21.3 | 23.9 | top |  |
| 23 | Vicious Throwing Stars (270106) | 23.6 |  |  |  | 23.6 | 22.1 | 23.7 | 21.3 | 23.9 | top |  |
| 24 | Burstshot Harquebus (13248) | 23.5 |  |  |  | 23.5 | 22.2 | 23.5 | 22.9 | 22.3 | top |  |
| 30 | Abigail's Hope (276332) | 22.5 |  |  |  | 22.5 | 21.2 | 22.5 | 22.0 | 21.6 | top |  |
| 34 | Houndmaster's Bow (11628) | 21.7 |  |  |  | 21.7 | 20.7 | 21.7 | 21.7 | 21.7 | top |  |

