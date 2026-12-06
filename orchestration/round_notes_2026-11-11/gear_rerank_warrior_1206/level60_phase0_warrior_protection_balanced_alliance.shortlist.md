# Shortlist: warrior_protection_balanced

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `466545bdc8ee7e9ec611`, in 3m6s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 328.0 (below 440 Defense).

Final set: hit 8.0% (at 8% hit), Defense 328.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 89.2391, Crit 26.0394, Parry 11.4905, Dodge 9.6488, Hit 3.5281, BlockValue 2.7615
- below 8% hit: Expertise 78.6965, Hit 56.6480, Crit 23.3614, Dodge 10.6926, Parry 10.2742, Block 5.5653
- above 8% hit: Expertise 88.6325, Crit 26.1867, Parry 11.1760, Dodge 8.8162, Hit 2.8913, BlockValue 2.7182
- below 440 Defense: Expertise 88.5209, Crit 24.2408, Parry 13.1932, Dodge 10.6747, Hit 3.4658, BlockValue 2.6585
- above 440 Defense: Expertise 97.4436, Crit 26.8118, Parry 13.6248, Dodge 11.5582, BlockValue 2.6679, Agility 2.3582

## head (38 of 1993 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 166.5 |  |  |  | 166.5 | 265.2 | 165.6 | 152.7 | 150.8 | top, current |  |
| 2 | Helm of the Executioner (22411) | 141.9 |  |  |  | 141.9 | 223.7 | 140.6 | 136.3 | 129.3 | top, guide |  |
| 3 | Stalwart Helm (250599) | 108.3 |  |  |  | 108.3 | 212.6 | 107.3 | 98.3 | 91.1 | top |  |
| 4 | Crown of Heroism (226860) | 186.6 |  |  | 12.7 | 199.3 | 199.5 | 199.0 | 192.7 | 191.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Faceguard of Heroism (226869) | 172.7 |  |  | 12.7 | 185.4 | 190.1 | 184.4 | 184.0 | 179.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Mask of the Unforgiven (13404) | 77.1 |  |  |  | 77.1 | 183.7 | 75.4 | 77.0 | 73.0 | top, guide |  |
| 7 | Helm of Valor (16731) | 162.5 |  |  | 12.5 | 175.0 | 176.6 | 173.8 | 167.7 | 168.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Defias Enforcer's Mask (287019) | 168.4 |  |  |  | 168.4 | 159.8 | 167.5 | 168.9 | 176.2 | top, guide: set not in the sim |  |
| 9 | Outlaw's Collar (279253) | 157.8 |  |  |  | 157.8 | 156.0 | 155.5 | 151.6 | 162.2 | top, guide |  |
| 10 | Helm of Narv (2245) | 153.3 |  |  |  | 153.3 | 155.0 | 151.1 | 148.1 | 152.8 | top |  |
| 11 | Scarlet Executioner's Guise (284086) | 77.3 |  |  |  | 77.3 | 154.1 | 76.3 | 74.6 | 70.7 | top |  |
| 12 | Warbear Helm (252485) | 147.5 |  |  |  | 147.5 | 149.0 | 145.6 | 146.3 | 150.3 | top |  |
| 13 | Lightforge Helm (16727) | 143.7 |  |  | 2.3 | 145.9 | 146.7 | 145.0 | 138.0 | 137.8 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Enchanted Thorium Helm (12620) | 141.4 |  |  |  | 141.4 | 145.5 | 140.6 | 139.3 | 134.8 | top, guide |  |
| 15 | Eye of Rend (12587) | 121.6 |  |  |  | 121.6 | 145.3 | 121.2 | 119.2 | 120.6 | top |  |
| 16 | Ancient Giant's Gaze (284270) | 144.3 |  |  |  | 144.3 | 144.6 | 144.1 | 136.6 | 133.4 | top |  |
| 17 | Crown of Tyranny (13359) | 144.5 |  |  |  | 144.5 | 144.1 | 144.3 | 141.6 | 141.5 | top |  |
| 18 | The Black Helm (276071) | 139.8 |  |  |  | 139.8 | 143.6 | 139.0 | 137.8 | 133.5 | top |  |
| 19 | Exalted Helmet of the Tiger (14979, suffix 723) | 143.2 |  |  |  | 143.2 | 138.3 | 141.5 | 129.1 | 135.2 | top |  |
| 20 | Dinofrill Casque (280019) | 140.2 |  |  |  | 140.2 | 139.1 | 138.4 | 132.3 | 139.6 | top |  |
| 21 | Imperial Plate Helm (12427) | 124.1 |  |  | 15.2 | 139.4 | 140.1 | 139.1 | 134.1 | 131.4 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 22 | Tattered Leather Hood (18698) | 84.1 |  |  |  | 84.1 | 140.0 | 82.1 | 83.1 | 83.2 | top |  |
| 23 | Golem Skull Helm (11746) | 136.5 |  |  |  | 136.5 | 138.5 | 135.8 | 133.7 | 129.9 | top |  |
| 24 | Hyperion Helm of the Beast (10388, suffix 990574) | 136.2 |  |  |  | 136.2 | 136.9 | 134.9 | 127.9 | 129.5 | top |  |
| 24 | Hyperion Helm of the Tiger (10388, suffix 720) | 137.8 |  |  |  | 137.8 | 133.2 | 136.3 | 124.2 | 129.8 | top |  |
| 25 | Commander's Helm of the Beast (10379, suffix 990574) | 134.5 |  |  |  | 134.5 | 135.3 | 133.3 | 126.5 | 128.1 | top |  |
| 25 | Commander's Helm of the Tiger (10379, suffix 720) | 136.2 |  |  |  | 136.2 | 131.5 | 134.6 | 122.8 | 128.5 | top |  |
| 32 | Beaststalker's Cap (16677) | 113.4 |  |  | 11.1 | 124.5 | 125.0 | 122.3 | 117.0 | 123.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Savage Gladiator Helm (11729) | 122.1 |  |  |  | 122.1 | 123.8 | 120.5 | 118.2 | 120.9 | unvalued: set not in the sim |  |
| 36 | Shadowcraft Cap (16707) | 109.2 |  |  | 11.1 | 120.2 | 120.1 | 118.0 | 115.4 | 122.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Blessed Plate Helm (250593) | 96.1 |  |  | 15.7 | 111.9 | 111.4 | 111.9 | 104.9 | 102.5 | set partner |  |
| 98 | Coif of Elements (16667) | 75.7 |  |  | 2.3 | 78.0 | 79.2 | 77.8 | 74.9 | 73.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Wildheart Cowl (16720) | 48.6 |  |  | 12.3 | 61.0 | 61.9 | 60.8 | 60.1 | 59.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Dreadmist Mask (16698) | 37.1 |  |  | 2.3 | 39.4 | 41.7 | 39.2 | 40.7 | 39.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Devout Crown (16693) | 32.2 |  |  | 2.3 | 34.5 | 36.6 | 34.3 | 35.4 | 34.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Magister's Crown (16686) | 27.8 |  |  | 2.3 | 30.1 | 31.6 | 30.0 | 30.5 | 29.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Twilight Cultist Cowl (20408) | 7.3 |  |  |  | 7.3 | 7.3 | 7.3 | 6.2 | 5.9 | unvalued: set not in the sim |  |
| 199 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (37 of 513 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Horn of Ve'han (275736) | 27.0 |  |  |  | 27.0 | 98.4 | 25.7 | 30.3 | 26.2 | top, current |  |
| 2 | Beads of Ogre Might (22150) | 39.8 |  |  |  | 39.8 | 92.9 | 39.0 | 40.9 | 38.1 | top, guide |  |
| 3 | Star of Mystaria (12103) | 16.7 |  |  |  | 16.7 | 87.0 | 15.8 | 17.8 | 14.4 | top |  |
| 4 | Amulet of the Darkmoon (19491) | 82.5 |  |  |  | 82.5 | 80.3 | 80.5 | 78.8 | 86.6 | top, guide |  |
| 5 | Everstaring Abomination Eye (284097) | 26.1 |  |  |  | 26.1 | 81.4 | 25.2 | 28.2 | 25.2 | top |  |
| 6 | Pendant of Celerity (22340) | 25.6 |  |  |  | 25.6 | 77.3 | 24.1 | 22.8 | 24.7 | top, guide |  |
| 7 | Sentimental Locket (276740) | 19.7 |  |  |  | 19.7 | 72.0 | 19.1 | 19.6 | 17.4 | top |  |
| 8 | Nacreous Shell Necklace (22403) | 17.5 |  |  |  | 17.5 | 71.7 | 16.8 | 18.6 | 15.9 | top |  |
| 9 | Artifact Seeker's Pendant (277202) | 62.8 |  |  |  | 62.8 | 63.0 | 61.8 | 62.8 | 65.7 | top |  |
| 10 | Sentinel's Medallion (19538) | 50.5 |  |  |  | 50.5 | 50.0 | 48.9 | 47.9 | 53.9 | top |  |
| 11 | Mark of Fordring (15411) | 52.2 |  |  |  | 52.2 | 48.2 | 52.3 | 50.3 | 52.9 | top, guide |  |
| 12 | Prismatic Pendant of the Beast (12048, suffix 990309) | 47.9 |  |  |  | 47.9 | 48.3 | 47.0 | 47.9 | 50.4 | top |  |
| 13 | Will of the Martyr (17044) | 47.5 |  |  |  | 47.5 | 47.7 | 47.3 | 49.1 | 48.6 | top, guide |  |
| 14 | Abyssal War Beads (20695) | 46.1 |  |  |  | 46.1 | 47.6 | 45.8 | 48.6 | 47.8 | top |  |
| 15 | Imperial Jewel (11933) | 46.0 |  |  |  | 46.0 | 45.8 | 45.9 | 47.3 | 46.9 | top |  |
| 16 | Emberfury Talisman (12929) | 45.2 |  |  |  | 45.2 | 44.6 | 45.1 | 44.9 | 46.9 | top |  |
| 17 | Vermilion Necklace of the Beast (12027, suffix 990420) | 43.9 |  |  |  | 43.9 | 44.3 | 43.1 | 44.0 | 46.1 | top |  |
| 17 | Vermilion Necklace of the Tiger (12027, suffix 696) | 45.3 |  |  |  | 45.3 | 42.7 | 44.3 | 42.4 | 46.8 | top |  |
| 18 | Granite Necklace of the Beast (12036, suffix 990420) | 43.9 |  |  |  | 43.9 | 44.3 | 43.1 | 44.0 | 46.1 | top |  |
| 18 | Granite Necklace of the Tiger (12036, suffix 696) | 45.3 |  |  |  | 45.3 | 42.7 | 44.3 | 42.4 | 46.8 | top |  |
| 19 | Stormpike Soldier's Pendant (19097) | 44.1 |  |  |  | 44.1 | 45.7 | 43.8 | 46.6 | 45.8 | top |  |
| 20 | Jungle Necklace of the Beast (12046, suffix 990420) | 43.9 |  |  |  | 43.9 | 44.3 | 43.1 | 44.0 | 46.1 | top |  |
| 21 | Evil Eye Pendant (18381) | 40.3 |  |  |  | 40.3 | 39.1 | 38.6 | 38.4 | 44.1 | top |  |
| 22 | Sentinel's Medallion (19539) | 40.4 |  |  |  | 40.4 | 40.0 | 39.1 | 38.3 | 43.1 | top |  |
| 23 | Mark of Captivity (287024) | 39.3 |  |  |  | 39.3 | 41.0 | 38.8 | 42.7 | 41.6 | top |  |
| 24 | Verek's Collar (11755) | 38.8 |  |  |  | 38.8 | 40.7 | 37.6 | 41.9 | 42.2 | top |  |
| 25 | Selenium Chain of the Tiger (12025, suffix 693) | 40.8 |  |  |  | 40.8 | 38.4 | 39.9 | 38.2 | 42.1 | top |  |
| 26 | Quicksilver Pendant of the Beast (12026, suffix 990088) | 39.9 |  |  |  | 39.9 | 40.2 | 39.1 | 39.8 | 42.0 | top |  |
| 26 | Quicksilver Pendant of the Tiger (12026, suffix 693) | 40.8 |  |  |  | 40.8 | 38.4 | 39.9 | 38.2 | 42.1 | top |  |
| 27 | Marble Necklace of the Tiger (12034, suffix 693) | 40.8 |  |  |  | 40.8 | 38.4 | 39.9 | 38.2 | 42.1 | top |  |
| 28 | Obsidian Pendant of the Beast (12035, suffix 990088) | 39.9 |  |  |  | 39.9 | 40.2 | 39.1 | 39.8 | 42.0 | top |  |
| 28 | Obsidian Pendant of the Tiger (12035, suffix 693) | 40.8 |  |  |  | 40.8 | 38.4 | 39.9 | 38.2 | 42.1 | top |  |
| 29 | Swamp Pendant of the Beast (12045, suffix 990088) | 39.9 |  |  |  | 39.9 | 40.2 | 39.1 | 39.8 | 42.0 | top |  |
| 29 | Swamp Pendant of the Tiger (12045, suffix 693) | 40.8 |  |  |  | 40.8 | 38.4 | 39.9 | 38.2 | 42.1 | top |  |
| 31 | Strength of Mugamba (19574) | 37.6 |  |  |  | 37.6 | 39.0 | 37.2 | 40.6 | 39.8 | top |  |
| 43 | Medallion of Grand Marshal Morris (13091) | 22.4 |  |  |  | 22.4 | 24.9 | 21.7 | 26.8 | 25.4 | guide |  |
| 56 | Lei of Lilies (1315) | 17.3 |  |  |  | 17.3 | 19.0 | 17.1 | 19.0 | 18.5 | unvalued: unmodelled use |  |

## shoulder (38 of 1748 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Highlander's Plate Spaulders (20057) | 178.2 |  |  | 11.6 | 189.8 | 188.7 | 188.0 | 178.6 | 182.5 | top | yes |
| 2 | Highlander's Lamellar Spaulders (20058) | 169.5 |  |  | 11.6 | 181.1 | 179.2 | 179.4 | 169.1 | 173.3 | top |  |
| 3 | Spaulders of Containment (287022) | 165.5 |  |  |  | 165.5 | 156.3 | 164.6 | 163.1 | 170.4 | top, guide |  |
| 4 | Lightforge Spaulders (16729) | 115.7 |  |  | 2.3 | 117.9 | 166.5 | 116.7 | 110.7 | 107.9 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Theramore Spaulders (271959) | 164.9 |  |  |  | 164.9 | 165.3 | 164.6 | 157.8 | 156.7 | top |  |
| 6 | Spaulders of Heroism (226858) | 146.1 |  |  | 12.7 | 158.9 | 159.0 | 157.5 | 149.7 | 151.7 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Pauldrons of Heroism (226867) | 145.1 |  |  | 12.7 | 157.8 | 158.7 | 156.4 | 150.7 | 151.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Spaulders of Valor (16733) | 133.5 |  |  | 12.5 | 146.0 | 146.9 | 144.8 | 139.4 | 139.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Theramore Epaulets (271956) | 142.8 |  |  |  | 142.8 | 138.3 | 140.3 | 129.9 | 142.0 | top |  |
| 10 | Slamshot Shoulders (13166) | 112.8 |  |  |  | 112.8 | 142.0 | 112.3 | 108.1 | 103.7 | top |  |
| 11 | Truestrike Shoulders (12927) | 61.7 |  |  |  | 61.7 | 141.9 | 60.6 | 61.0 | 56.4 | top, guide |  |
| 12 | Highlander's Leather Shoulders (20059) | 129.4 |  |  | 11.6 | 141.0 | 139.8 | 139.1 | 134.2 | 139.9 | top |  |
| 13 | Savage Gladiator Shoulders (277117) | 86.2 |  |  |  | 86.2 | 140.8 | 85.3 | 84.4 | 80.2 | top, guide: set not in the sim |  |
| 14 | Theramore Mantle (271957) | 134.3 |  |  |  | 134.3 | 135.5 | 134.2 | 126.9 | 125.7 | top |  |
| 15 | Ebonsteel Spaulders (12557) | 130.4 |  |  |  | 130.4 | 130.9 | 129.4 | 120.8 | 121.4 | top, guide |  |
| 16 | Hermit's Pauldron (275737) | 62.1 |  |  |  | 62.1 | 129.8 | 61.3 | 57.2 | 52.9 | top |  |
| 17 | Theramore Pauldrons (271955) | 123.7 |  |  |  | 123.7 | 119.2 | 121.2 | 113.7 | 126.6 | top |  |
| 18 | Highlander's Chain Pauldrons (20055) | 111.7 |  |  | 11.6 | 123.3 | 123.5 | 121.2 | 115.2 | 121.4 | top |  |
| 19 | Bile-etched Spaulders (18384) | 120.2 |  |  |  | 120.2 | 120.9 | 119.7 | 115.6 | 112.3 | top |  |
| 20 | Highlander's Lizardhide Shoulders (20060) | 116.1 |  |  | 4.5 | 120.6 | 120.3 | 119.3 | 115.5 | 118.6 | top |  |
| 21 | Highlander's Mail Pauldrons (20056) | 115.0 |  |  | 4.5 | 119.5 | 119.9 | 118.3 | 114.2 | 116.3 | top |  |
| 22 | Bulky Iron Spaulders (18493) | 117.3 |  |  |  | 117.3 | 118.5 | 116.8 | 113.3 | 109.9 | top |  |
| 23 | Hyperion Pauldrons of the Beast (10390, suffix 990353) | 114.1 |  |  |  | 114.1 | 114.6 | 113.1 | 106.2 | 107.4 | top |  |
| 24 | Wyrmslayer Spaulders (13066) | 113.1 |  |  |  | 113.1 | 112.6 | 112.2 | 105.7 | 106.8 | top |  |
| 25 | Wailing Nightbane Pauldrons (13405) | 111.8 |  |  |  | 111.8 | 112.9 | 111.5 | 107.2 | 104.3 | top |  |
| 35 | Imperial Plate Shoulders (12428) | 91.0 |  |  | 15.2 | 106.2 | 106.7 | 106.1 | 101.4 | 99.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 41 | Shadowcraft Spaulders (16708) | 79.7 |  |  | 11.1 | 90.8 | 99.8 | 88.5 | 83.8 | 91.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Sentinel's Pauldrons (250577) | 94.8 |  |  |  | 94.8 | 97.5 | 94.1 | 93.7 | 90.3 | guide |  |
| 46 | Beaststalker's Mantle (16679) | 84.7 |  |  | 11.1 | 95.8 | 97.1 | 94.5 | 90.8 | 93.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Blessed Plate Pauldrons (250586) | 70.1 |  |  | 15.7 | 85.9 | 86.2 | 85.9 | 80.5 | 78.5 | set partner |  |
| 81 | Stormshroud Shoulders (15058) | 71.1 |  |  | 4.9 | 76.1 | 76.4 | 75.2 | 75.1 | 77.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 84 | Defias Enforcer's Shoulderpads (276741) | 77.0 |  |  |  | 77.0 | 76.5 | 76.9 | 76.3 | 76.4 | unvalued: set not in the sim |  |
| 96 | Pauldrons of Elements (16669) | 66.5 |  |  | 2.3 | 68.7 | 70.8 | 68.4 | 67.1 | 65.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Wildheart Spaulders (16718) | 31.8 |  |  | 12.3 | 44.1 | 45.5 | 44.0 | 43.4 | 42.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Dreadmist Mantle (16701) | 34.0 |  |  | 2.3 | 36.2 | 38.4 | 36.0 | 37.5 | 36.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Magister's Mantle (16689) | 19.5 |  |  | 2.3 | 21.7 | 22.6 | 21.7 | 21.6 | 21.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Devout Mantle (16695) | 15.2 |  |  | 2.3 | 17.4 | 18.1 | 17.4 | 17.0 | 16.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Twilight Cultist Mantle (20406) | 6.7 |  |  |  | 6.7 | 6.7 | 6.8 | 5.7 | 5.4 | unvalued: set not in the sim |  |

## back (31 of 1099 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 50.9 |  |  |  | 50.9 | 103.9 | 50.1 | 51.3 | 48.3 | top, current |  |
| 2 | Stalwart Cloak (272415) | 42.4 |  |  |  | 42.4 | 97.9 | 41.6 | 42.5 | 38.9 | top, guide |  |
| 3 | Shifting Cloak (18511) | 66.7 |  |  |  | 66.7 | 66.7 | 64.1 | 63.4 | 71.0 | top, guide |  |
| 4 | Cloak of the Honor Guard (20073) | 70.1 |  |  |  | 70.1 | 69.5 | 69.4 | 69.6 | 71.0 | top |  |
| 5 | Stoneskin Gargoyle Cape (13397) | 69.1 |  |  |  | 69.1 | 69.5 | 68.1 | 67.5 | 69.9 | top, guide |  |
| 6 | Cloak of Flames (3475) | 13.4 |  |  |  | 13.4 | 67.3 | 12.6 | 12.6 | 9.9 | top |  |
| 7 | Arcanoweave Cloak (272411) | 12.2 |  |  |  | 12.2 | 65.0 | 11.6 | 11.3 | 8.8 | top |  |
| 8 | Pale Moon Cloak (18734) | 47.8 |  |  |  | 47.8 | 64.7 | 47.4 | 49.0 | 47.6 | top |  |
| 9 | Cloak of the Tidemistress (276737) | 35.6 |  |  |  | 35.6 | 64.3 | 35.0 | 36.0 | 33.8 | top, guide |  |
| 10 | Predator's Shroud (287044) | 60.2 |  |  |  | 60.2 | 60.7 | 59.1 | 59.2 | 62.2 | top |  |
| 11 | Fel Cape (279269) | 59.6 |  |  |  | 59.6 | 59.6 | 59.4 | 59.6 | 61.1 | top, guide |  |
| 12 | Phantasmal Cloak (18689) | 60.1 |  |  |  | 60.1 | 60.6 | 59.9 | 59.9 | 59.0 | top |  |
| 13 | Cape of the Black Baron (13340) | 58.5 |  |  |  | 58.5 | 55.4 | 57.1 | 53.4 | 59.7 | top |  |
| 14 | Shroud of Domination (22337) | 58.5 |  |  |  | 58.5 | 57.8 | 58.3 | 58.9 | 58.6 | top |  |
| 15 | Shadow Prowler's Cloak (22269) | 56.2 |  |  |  | 56.2 | 55.4 | 54.6 | 52.4 | 58.6 | top, guide |  |
| 16 | Chromatic Cloak (18509) | 55.9 |  |  |  | 55.9 | 56.3 | 55.6 | 55.2 | 56.8 | top |  |
| 17 | Horseman's Unyielding Shroud (284100) | 54.8 |  |  |  | 54.8 | 55.6 | 54.5 | 56.1 | 55.3 | top, unvalued: set not in the sim |  |
| 18 | Windserpent Scaled Cloak (284866) | 27.7 |  |  |  | 27.7 | 52.8 | 26.5 | 24.3 | 27.2 | top |  |
| 19 | The Emperor's New Cape (11930) | 50.4 |  |  |  | 50.4 | 52.0 | 49.4 | 50.1 | 52.5 | top |  |
| 20 | Blackveil Cape (11626) | 49.3 |  |  |  | 49.3 | 46.6 | 48.0 | 44.6 | 50.5 | top |  |
| 21 | Master's Cloak of the Beast (10249, suffix 990420) | 48.4 |  |  |  | 48.4 | 48.9 | 47.7 | 47.9 | 49.8 | top |  |
| 21 | Master's Cloak of the Tiger (10249, suffix 696) | 49.8 |  |  |  | 49.8 | 47.2 | 48.9 | 46.2 | 50.5 | top |  |
| 22 | Adventurer's Cape of the Beast (10258, suffix 990420) | 48.4 |  |  |  | 48.4 | 48.9 | 47.7 | 47.9 | 49.8 | top |  |
| 22 | Adventurer's Cape of the Tiger (10258, suffix 696) | 49.8 |  |  |  | 49.8 | 47.2 | 48.9 | 46.2 | 50.5 | top |  |
| 23 | Masterwork Cape of the Tiger (10267, suffix 696) | 49.8 |  |  |  | 49.8 | 47.2 | 48.9 | 46.2 | 50.5 | top |  |
| 24 | Supreme Cape of the Tiger (15437, suffix 696) | 49.8 |  |  |  | 49.8 | 47.2 | 48.9 | 46.2 | 50.5 | top |  |
| 25 | Shadewood Cloak (18328) | 48.9 |  |  |  | 48.9 | 48.7 | 48.7 | 49.4 | 49.0 | top |  |
| 26 | Stormpike Soldier's Cloak (19084) | 48.2 |  |  |  | 48.2 | 48.8 | 48.0 | 49.2 | 48.5 | top |  |
| 27 | Armswake Cloak (13203) | 47.1 |  |  |  | 47.1 | 48.8 | 46.8 | 48.8 | 47.9 | top |  |
| 28 | Tattered Hakkari Cape (20219) | 47.7 |  |  |  | 47.7 | 48.1 | 47.5 | 48.6 | 48.0 | top |  |
| 50 | Redoubt Cloak (18495) | 38.4 |  |  |  | 38.4 | 41.9 | 37.7 | 42.4 | 40.7 | guide |  |

## chest (40 of 2442 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Heroism (226862) | 205.4 |  |  | 12.7 | 218.1 | 271.3 | 215.9 | 206.7 | 205.7 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Breastplate of the Chromatic Flight (12895) | 220.3 |  |  |  | 220.3 | 222.3 | 218.0 | 210.2 | 211.4 | top, guide |  |
| 3 | Chestguard of Heroism (226872) | 207.1 |  |  | 12.7 | 219.8 | 222.2 | 217.8 | 212.2 | 212.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Burnished Pridescales (280073) | 142.3 |  |  |  | 142.3 | 196.3 | 141.5 | 133.7 | 127.8 | top, guide |  |
| 5 | Furbolg Rib Protector (280084) | 114.8 |  |  |  | 114.8 | 194.1 | 111.8 | 105.6 | 108.4 | top |  |
| 6 | Onyxia Scale Breastplate (15141) | 188.9 |  |  |  | 188.9 | 185.9 | 187.2 | 175.8 | 181.5 | top |  |
| 7 | Breastplate of Valor (16730) | 174.8 |  |  | 12.5 | 187.3 | 188.2 | 186.0 | 176.9 | 177.1 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Savage Gladiator Chain (11726) | 181.1 |  |  |  | 181.1 | 176.3 | 179.8 | 171.0 | 178.4 | top, guide: set not in the sim |  |
| 9 | Dawn Armor (252483) | 133.1 |  |  |  | 133.1 | 178.3 | 129.3 | 117.5 | 132.7 | top, guide |  |
| 10 | Kromcrush's Chestplate (18503) | 165.3 |  |  |  | 165.3 | 167.5 | 164.6 | 157.5 | 152.2 | top |  |
| 11 | Ornate Adamantium Breastplate (15413) | 162.9 |  |  |  | 162.9 | 167.0 | 162.2 | 155.7 | 149.9 | top, guide |  |
| 12 | Timbermaw Tunic (252484) | 164.0 |  |  |  | 164.0 | 154.9 | 162.4 | 153.7 | 163.5 | top |  |
| 13 | Silithid Queen's Husk (286590) | 164.0 |  |  |  | 164.0 | 164.0 | 163.9 | 154.9 | 153.3 | top |  |
| 14 | Cutthroat Chestguard (276739) | 107.7 |  |  |  | 107.7 | 162.6 | 106.8 | 105.3 | 100.5 | top |  |
| 15 | Enchanted Thorium Breastplate (12618) | 158.4 |  |  |  | 158.4 | 162.6 | 157.5 | 154.1 | 149.0 | top, guide |  |
| 16 | Skul's Cold Embrace (13394) | 157.6 |  |  |  | 157.6 | 159.6 | 157.1 | 151.9 | 147.6 | top |  |
| 17 | Lightforge Breastplate (16726) | 155.8 |  |  | 2.3 | 158.1 | 158.8 | 157.9 | 149.1 | 146.5 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Hyperion Armor of the Beast (10384, suffix 990594) | 155.2 |  |  |  | 155.2 | 156.0 | 153.9 | 144.5 | 145.9 | top |  |
| 18 | Hyperion Armor of the Tiger (10384, suffix 723) | 157.5 |  |  |  | 157.5 | 152.5 | 155.8 | 141.2 | 146.7 | top |  |
| 19 | Exalted Harness of the Beast (14975, suffix 990594) | 155.2 |  |  |  | 155.2 | 156.0 | 153.9 | 144.5 | 145.9 | top |  |
| 19 | Exalted Harness of the Tiger (14975, suffix 723) | 157.5 |  |  |  | 157.5 | 152.5 | 155.8 | 141.2 | 146.7 | top |  |
| 20 | Hydralick Armor (13067) | 154.2 |  |  |  | 154.2 | 156.0 | 152.9 | 145.4 | 145.2 | top |  |
| 21 | Carapace of Anub'shiah (11678) | 154.9 |  |  |  | 154.9 | 155.8 | 153.7 | 145.4 | 146.5 | top |  |
| 22 | Shadowcraft Tunic (16721) | 103.3 |  |  | 11.1 | 114.4 | 155.3 | 111.3 | 106.1 | 113.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Ogre Forged Hauberk (18530) | 153.7 |  |  |  | 153.7 | 149.5 | 151.9 | 142.0 | 150.9 | top |  |
| 24 | Imperial Plate Chest (12422) | 137.4 |  |  | 15.2 | 152.6 | 153.4 | 152.4 | 145.4 | 142.1 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 25 | Commander's Armor of the Tiger (10378, suffix 720) | 150.8 |  |  |  | 150.8 | 146.2 | 149.3 | 135.2 | 140.4 | top |  |
| 26 | Breastplate of Bloodthirst (12757) | 148.6 |  |  |  | 148.6 | 146.1 | 147.7 | 146.0 | 150.3 | top |  |
| 30 | Beaststalker's Tunic (16674) | 135.7 |  |  | 11.1 | 146.8 | 145.5 | 144.6 | 137.0 | 143.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Blessed Plate Chest (250594) | 130.1 |  |  | 15.7 | 145.9 | 144.7 | 145.9 | 137.0 | 134.1 | set partner |  |
| 64 | Bloodmail Hauberk (14611) | 102.9 |  |  | 15.2 | 118.1 | 120.4 | 117.0 | 115.3 | 113.9 | set partner |  |
| 68 | Defias Enforcer's Chest (287020) | 118.3 |  |  |  | 118.3 | 115.3 | 116.0 | 111.1 | 119.4 | unvalued: set not in the sim |  |
| 118 | Stormshroud Armor (15056) | 80.7 |  |  | 4.9 | 85.6 | 81.3 | 85.1 | 80.2 | 85.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 138 | Vest of Elements (16666) | 70.0 |  |  | 2.3 | 72.2 | 74.4 | 72.1 | 68.7 | 67.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Dragonscale Breastplate (8367) | 60.5 |  |  |  | 60.5 | 63.6 | 60.1 | 57.0 | 54.8 | unvalued: unmodelled use |  |
| 171 | Wildheart Vest (16706) | 43.8 |  |  | 12.3 | 56.1 | 58.2 | 55.9 | 55.2 | 53.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Dreadmist Robe (16700) | 44.6 |  |  | 2.3 | 46.9 | 50.7 | 46.3 | 49.7 | 49.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 213 | Devout Robe (16690) | 34.3 |  |  | 2.3 | 36.6 | 38.7 | 36.4 | 37.2 | 36.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 223 | Magister's Robes (16688) | 28.4 |  |  | 2.3 | 30.7 | 32.0 | 30.6 | 30.6 | 29.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 261 | Twilight Cultist Robe (20407) | 8.9 |  |  |  | 8.9 | 8.9 | 9.0 | 7.6 | 7.2 | unvalued: set not in the sim |  |

## wrist (33 of 1517 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spike Crested Bracers (280061) | 72.4 |  |  |  | 72.4 | 120.9 | 71.8 | 69.2 | 65.3 | top, guide |  |
| 2 | Gargantuan Wristguards (280010) | 75.3 |  |  |  | 75.3 | 118.7 | 74.7 | 72.1 | 68.3 | top, guide |  |
| 3 | Berserker Bracers (19578) | 118.3 |  |  |  | 118.3 | 116.8 | 117.4 | 112.1 | 113.7 | top, current |  |
| 4 | Battleborn Armbraces (12936) | 62.9 |  |  |  | 62.9 | 113.4 | 62.5 | 56.0 | 54.9 | top, guide |  |
| 5 | Bracers of Heroism (226863) | 95.2 |  |  | 12.7 | 107.9 | 108.3 | 107.2 | 103.6 | 103.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Wristguards of Heroism (226865) | 90.3 |  |  | 12.7 | 103.0 | 104.8 | 102.4 | 100.6 | 99.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Slashclaw Bracers (13211) | 49.1 |  |  |  | 49.1 | 102.4 | 47.8 | 45.6 | 45.1 | top, guide |  |
| 8 | Berserker Bracers (19580) | 102.4 |  |  |  | 102.4 | 100.9 | 101.6 | 97.0 | 98.5 | top |  |
| 9 | Blackmist Armguards (12966) | 46.6 |  |  |  | 46.6 | 101.3 | 45.7 | 47.3 | 44.1 | top |  |
| 10 | Time-Forgotten Bindings (287041) | 44.1 |  |  |  | 44.1 | 99.4 | 43.2 | 43.5 | 39.8 | top |  |
| 11 | Vigorsteel Vambraces (13951) | 78.9 |  |  |  | 78.9 | 96.7 | 77.8 | 74.8 | 74.9 | top |  |
| 12 | Bracers of Valor (16735) | 79.5 |  |  | 12.5 | 92.0 | 93.4 | 91.4 | 89.5 | 88.8 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Forest Stalker's Bracers (19587) | 91.4 |  |  |  | 91.4 | 88.7 | 89.4 | 85.8 | 93.3 | top |  |
| 14 | Vambraces of the Sadist (13400) | 87.9 |  |  |  | 87.9 | 85.8 | 88.0 | 82.7 | 83.6 | top, guide |  |
| 15 | Black Steel Bindings (22205) | 86.3 |  |  |  | 86.3 | 85.8 | 85.5 | 81.4 | 82.8 | top, guide |  |
| 16 | Fel Hardened Bracers (18754) | 84.5 |  |  |  | 84.5 | 85.6 | 84.2 | 82.5 | 80.4 | top |  |
| 17 | Gordok Bracers of Power (18533) | 84.8 |  |  |  | 84.8 | 84.0 | 84.7 | 80.9 | 79.4 | top |  |
| 18 | Emberplate Armguards of the Tiger (11767, suffix 696) | 81.4 |  |  |  | 81.4 | 80.0 | 80.3 | 74.2 | 77.1 | top |  |
| 19 | Forest Stalker's Bracers (19589) | 79.3 |  |  |  | 79.3 | 77.0 | 77.6 | 74.3 | 81.0 | top |  |
| 20 | Blessed Plate Bracers (250590) | 64.2 |  |  | 15.7 | 80.0 | 79.6 | 79.9 | 76.8 | 75.5 | top |  |
| 21 | Lightforge Bracers (16722) | 77.2 |  |  | 2.3 | 79.5 | 79.5 | 78.9 | 75.1 | 75.7 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Officer's Wristguards (250581) | 79.4 |  |  |  | 79.4 | 78.7 | 78.8 | 75.0 | 76.2 | top |  |
| 23 | Scarlet Forgemaster's Bindings (284091) | 77.3 |  |  |  | 77.3 | 77.6 | 76.2 | 70.9 | 73.7 | top |  |
| 24 | Imperial Plate Bracers (12425) | 60.8 |  |  | 15.2 | 76.1 | 76.4 | 76.0 | 73.4 | 72.1 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 25 | Beaststalker's Bindings (16681) | 64.2 |  |  | 11.1 | 75.3 | 74.5 | 73.8 | 69.8 | 75.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Windtalker's Wristguards (19582) | 73.2 |  |  |  | 73.2 | 72.6 | 73.1 | 71.3 | 70.0 | top |  |
| 30 | Bracers of the Eclipse (18375) | 70.7 |  |  |  | 70.7 | 69.5 | 69.6 | 68.0 | 71.5 | top |  |
| 38 | Shadowcraft Bracers (16710) | 53.6 |  |  | 11.1 | 64.6 | 63.7 | 63.1 | 60.3 | 66.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Bindings of Elements (16671) | 31.4 |  |  | 2.3 | 33.7 | 50.7 | 33.4 | 32.2 | 30.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Wildheart Bracers (16714) | 20.4 |  |  | 12.3 | 32.8 | 32.1 | 32.8 | 31.5 | 31.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Dreadmist Bracers (16703) | 22.4 |  |  | 2.3 | 24.7 | 26.3 | 24.5 | 25.8 | 25.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Devout Bracers (16697) | 17.0 |  |  | 2.3 | 19.3 | 20.4 | 19.2 | 19.8 | 19.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Magister's Bindings (16683) | 14.2 |  |  | 2.3 | 16.5 | 17.8 | 16.2 | 17.6 | 17.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (42 of 1881 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Theramore Gauntlets (271940) | 166.4 |  |  |  | 166.4 | 164.2 | 165.2 | 157.6 | 159.8 | top | yes |
| 2 | Voone's Vice Grips (13963) | 76.9 |  |  |  | 76.9 | 157.8 | 74.9 | 72.9 | 71.4 | top, guide |  |
| 3 | Gauntlets of Heroism (226861) | 137.6 |  |  | 12.7 | 150.4 | 147.9 | 150.3 | 143.9 | 144.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Theramore Gauntlets (271941) | 141.8 |  |  |  | 141.8 | 139.8 | 140.7 | 134.0 | 136.2 | top |  |
| 5 | Heavy Thorium Gauntlets (279264) | 138.7 |  |  |  | 138.7 | 140.3 | 137.9 | 136.8 | 133.0 | top, guide |  |
| 6 | Handguards of Heroism (226870) | 120.6 |  |  | 12.7 | 133.3 | 137.1 | 131.8 | 132.3 | 130.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Octofinger Gauntlets (280086) | 83.5 |  |  |  | 83.5 | 129.8 | 82.0 | 80.6 | 77.1 | top, guide |  |
| 8 | Theramore Gloves (271948) | 125.5 |  |  |  | 125.5 | 122.9 | 122.7 | 118.1 | 128.6 | top |  |
| 9 | Gauntlets of Valor (16737) | 112.3 |  |  | 12.5 | 124.8 | 124.6 | 124.2 | 120.1 | 118.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Edgemaster's Handguards (14551) | 112.6 |  | 7.5 |  | 120.1 | 109.5 | 119.5 | 115.8 | 123.8 | top, guide |  |
| 11 | Reiver Claws (13162) | 123.7 |  |  |  | 123.7 | 122.3 | 123.7 | 117.4 | 117.5 | top, guide |  |
| 12 | Death Grips (18722) | 99.7 |  |  |  | 99.7 | 123.6 | 99.4 | 92.4 | 89.6 | top |  |
| 13 | Clutchmother's Guards (286618) | 64.8 |  |  |  | 64.8 | 120.2 | 64.1 | 61.1 | 56.6 | top |  |
| 14 | Stronghold Gauntlets (12639) | 119.9 |  |  |  | 119.9 | 119.1 | 119.6 | 115.1 | 115.2 | top, guide |  |
| 15 | Storm Gauntlets (12632) | 44.7 | 20.9 |  |  | 65.6 | 119.6 | 64.9 | 62.9 | 59.2 | top |  |
| 16 | Boneclenched Gauntlets (14525) | 117.1 |  |  |  | 117.1 | 118.8 | 116.5 | 114.8 | 111.6 | top |  |
| 17 | Officer's Gloves (250551) | 118.0 |  |  |  | 118.0 | 116.7 | 117.0 | 110.9 | 112.7 | top |  |
| 18 | Gauntlets of Accuracy (18349) | 62.8 |  |  |  | 62.8 | 113.8 | 60.9 | 54.6 | 57.6 | top |  |
| 19 | Gordok's Handguards (18366) | 112.1 |  |  |  | 112.1 | 109.9 | 112.1 | 105.0 | 105.4 | top |  |
| 20 | Gloves of the Dawn (19057) | 110.5 |  |  |  | 110.5 | 109.5 | 110.3 | 104.9 | 102.9 | top |  |
| 21 | Bloodmail Gauntlets (14615) | 95.0 |  |  | 15.2 | 110.1 | 107.9 | 110.1 | 106.0 | 107.2 | top |  |
| 22 | Theramore Gloves (271949) | 107.4 |  |  |  | 107.4 | 104.9 | 105.0 | 100.9 | 109.9 | top |  |
| 23 | Fists of Phalanx (11745) | 108.6 |  |  |  | 108.6 | 107.6 | 108.4 | 103.5 | 101.6 | top |  |
| 24 | Timbermaw Brawlers (19049) | 107.6 |  |  |  | 107.6 | 104.7 | 106.1 | 103.2 | 108.5 | top |  |
| 25 | Mourning Handguards (279257) | 107.8 |  |  |  | 107.8 | 107.9 | 105.6 | 100.4 | 107.3 | top |  |
| 26 | Sentinel's Gloves (250552) | 101.8 |  |  |  | 101.8 | 104.9 | 100.9 | 101.7 | 98.1 | top |  |
| 27 | Gauntlets of Undead Slaying (23078) | 103.8 |  |  |  | 103.8 | 104.8 | 103.6 | 99.0 | 96.4 | top |  |
| 28 | Vice Grips of the Tiger (9640, suffix 700) | 104.4 |  |  |  | 104.4 | 100.7 | 103.4 | 95.2 | 98.9 | top |  |
| 28 | Vice Grips of the Tiger (9640, suffix 701) | 104.5 |  |  |  | 104.5 | 100.9 | 103.6 | 95.5 | 98.9 | top |  |
| 32 | Imperial Plate Gauntlets (250589) | 88.0 |  |  | 15.2 | 103.2 | 103.8 | 103.0 | 99.2 | 97.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 39 | Stormshroud Gloves (21278) | 42.2 |  |  | 4.9 | 47.2 | 97.6 | 46.7 | 43.4 | 43.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 43 | Lightforge Gauntlets (16724) | 92.9 |  |  | 2.3 | 95.1 | 95.0 | 95.0 | 89.8 | 87.7 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Shadowcraft Gloves (16712) | 81.3 |  |  | 11.1 | 92.4 | 91.0 | 90.9 | 88.2 | 93.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Blessed Plate Gauntlet (250588) | 73.2 |  |  | 15.7 | 88.9 | 90.4 | 88.8 | 85.4 | 83.3 | set partner |  |
| 59 | Dreadmist Wraps (16705) | 32.1 |  |  | 2.3 | 34.4 | 89.7 | 33.5 | 35.6 | 32.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Gauntlets of Elements (16672) | 36.7 |  |  | 2.3 | 38.9 | 87.3 | 38.4 | 35.7 | 32.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Beaststalker's Gloves (16676) | 73.6 |  |  | 11.1 | 84.7 | 84.4 | 83.3 | 78.6 | 83.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Savage Gladiator Grips (11730) | 80.3 |  |  |  | 80.3 | 80.8 | 79.2 | 76.3 | 78.6 | unvalued: set not in the sim |  |
| 157 | Gloves of Holy Might (867) | 46.1 |  |  |  | 46.1 | 42.9 | 46.3 | 42.8 | 44.9 | guide |  |
| 184 | Wildheart Gloves (16717) | 13.0 |  |  | 12.3 | 25.3 | 25.3 | 25.4 | 23.5 | 23.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Magister's Gloves (16684) | 21.3 |  |  | 2.3 | 23.6 | 24.8 | 23.5 | 24.0 | 23.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Devout Gloves (16692) | 20.9 |  |  | 2.3 | 23.2 | 24.5 | 23.1 | 23.6 | 23.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (35 of 1755 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Brigam Girdle (13142) | 110.0 |  |  |  | 110.0 | 164.5 | 109.1 | 106.4 | 101.7 | top, current |  |
| 2 | Valiant's Waistguard (272403) | 149.3 |  |  |  | 149.3 | 146.1 | 146.9 | 137.5 | 145.7 | top, guide |  |
| 3 | Waistguard of Heroism (226866) | 123.7 |  |  | 12.7 | 136.4 | 138.1 | 135.3 | 133.6 | 132.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Belt of Heroism (226864) | 125.3 |  |  | 12.7 | 138.0 | 137.2 | 136.8 | 130.8 | 132.8 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Highlander's Plate Girdle (20041) | 125.6 |  |  | 11.6 | 137.2 | 134.3 | 137.2 | 130.6 | 131.1 | top |  |
| 6 | Belt of Valor (16736) | 114.5 |  |  | 12.5 | 127.0 | 127.2 | 125.8 | 122.9 | 123.3 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Highlander's Lamellar Girdle (20042) | 114.0 |  |  | 11.6 | 125.7 | 122.3 | 125.8 | 118.3 | 119.1 | top |  |
| 8 | Handcrafted Mastersmith Girdle (13502) | 125.2 |  |  |  | 125.2 | 124.2 | 124.2 | 114.9 | 116.4 | top, guide |  |
| 9 | Marksman's Girdle (22232) | 73.4 |  |  |  | 73.4 | 123.6 | 70.9 | 63.9 | 69.6 | top |  |
| 10 | Omokk's Girth Restrainer (13959) | 115.1 |  |  |  | 115.1 | 112.3 | 115.1 | 108.5 | 109.2 | top, guide |  |
| 11 | Officer's Waistguard (250571) | 114.7 |  |  |  | 114.7 | 113.8 | 113.6 | 108.3 | 110.6 | top, guide |  |
| 12 | Highlander's Chain Girdle (20043) | 101.7 |  |  | 11.6 | 113.3 | 110.6 | 113.3 | 109.5 | 110.6 | top |  |
| 13 | Stormpike Plate Girdle (19091) | 112.0 |  |  |  | 112.0 | 110.3 | 111.3 | 105.1 | 106.3 | top |  |
| 14 | Bloodmail Belt (14614) | 96.9 |  |  | 15.2 | 112.0 | 110.8 | 110.7 | 106.9 | 110.7 | top |  |
| 15 | Lightforge Belt (16723) | 81.6 |  |  | 2.3 | 83.8 | 110.6 | 83.4 | 79.3 | 76.2 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Cliff Walker's Cinch (260184) | 110.3 |  |  |  | 110.3 | 108.7 | 109.4 | 103.8 | 105.5 | top |  |
| 17 | Might of the Timbermaw (19044) | 106.0 |  |  |  | 106.0 | 103.1 | 104.5 | 101.8 | 107.2 | top |  |
| 18 | Sentinel's Waistguard (250572) | 102.2 |  |  |  | 102.2 | 104.4 | 101.5 | 102.1 | 99.0 | top, guide |  |
| 19 | Girdle of the Dawn (19051) | 103.9 |  |  |  | 103.9 | 102.9 | 103.7 | 99.3 | 97.5 | top |  |
| 20 | Goregasher Support (275623) | 101.5 |  |  |  | 101.5 | 102.7 | 101.2 | 98.3 | 96.1 | top |  |
| 21 | Highlander's Leather Girdle (20045) | 90.8 |  |  | 11.6 | 102.4 | 99.2 | 102.5 | 99.0 | 100.4 | top |  |
| 22 | Rainbow Girdle (13384) | 100.3 |  |  |  | 100.3 | 99.5 | 99.4 | 93.7 | 95.1 | top |  |
| 23 | Highlander's Plate Girdle (20124) | 99.4 |  |  |  | 99.4 | 96.9 | 99.5 | 93.4 | 94.3 | top |  |
| 26 | Blessed Plate Belt (250592) | 81.9 |  |  | 15.7 | 97.6 | 96.6 | 97.6 | 92.9 | 91.3 | set partner |  |
| 30 | Imperial Plate Belt (12424) | 80.0 |  |  | 15.2 | 95.2 | 95.7 | 95.0 | 92.0 | 90.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 36 | Shadowcraft Belt (16713) | 79.9 |  |  | 11.1 | 91.0 | 89.7 | 89.5 | 87.1 | 92.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Girdle of Extracted Answers (276742) | 90.1 |  |  |  | 90.1 | 91.3 | 89.9 | 87.1 | 85.1 | guide |  |
| 53 | Beaststalker's Belt (16680) | 73.5 |  |  | 11.1 | 84.5 | 83.2 | 83.5 | 79.3 | 82.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Highlander's Mail Girdle (20044) | 67.5 |  |  | 4.5 | 72.0 | 71.0 | 72.0 | 68.3 | 69.4 | set partner |  |
| 111 | Highlander's Lizardhide Girdle (20046) | 56.6 |  |  | 4.5 | 61.1 | 59.6 | 61.2 | 57.7 | 59.2 | set partner |  |
| 124 | Cord of Elements (16673) | 53.4 |  |  | 2.3 | 55.7 | 55.9 | 55.5 | 54.0 | 53.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Wildheart Belt (16716) | 27.2 |  |  | 12.3 | 39.5 | 41.0 | 39.4 | 39.4 | 38.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | Dreadmist Belt (16702) | 24.4 |  |  | 2.3 | 26.7 | 28.4 | 26.5 | 27.9 | 27.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Magister's Belt (16685) | 17.1 |  |  | 2.3 | 19.3 | 20.4 | 19.2 | 19.9 | 19.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Devout Belt (16696) | 13.1 |  |  | 2.3 | 15.4 | 16.0 | 15.3 | 15.2 | 14.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (38 of 2103 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 172.1 |  |  |  | 172.1 | 272.1 | 171.0 | 159.5 | 154.9 | top, guide |  |
| 2 | Sentinel's Plate Legguards (22672) | 216.3 |  |  |  | 216.3 | 268.0 | 215.3 | 207.5 | 203.7 | top, guide |  |
| 3 | Sentinel's Lamellar Legguards (22753) | 194.8 |  |  |  | 194.8 | 245.9 | 194.1 | 185.0 | 181.5 | top |  |
| 4 | Handcrafted Mastersmith Leggings (13498) | 231.6 |  |  |  | 231.6 | 220.2 | 230.8 | 223.2 | 229.2 | top, guide | yes |
| 5 | Legguards of Heroism (226868) | 213.6 |  |  | 12.7 | 226.3 | 228.5 | 224.7 | 219.9 | 215.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Legplates of Valor (16732) | 215.2 |  |  | 12.5 | 227.8 | 225.2 | 225.8 | 215.5 | 217.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Sentinel's Chain Leggings (22748) | 175.2 |  |  |  | 175.2 | 223.2 | 171.4 | 159.6 | 172.4 | top |  |
| 8 | Azerothium Legplates (279265) | 217.2 |  |  |  | 217.2 | 216.4 | 215.2 | 205.2 | 208.9 | top, guide |  |
| 9 | Legplates of Heroism (226859) | 184.9 |  |  | 12.7 | 197.6 | 195.3 | 196.3 | 186.0 | 188.0 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Cloudkeeper Legplates (14554) | 196.9 |  |  |  | 196.9 | 195.1 | 194.8 | 183.7 | 188.6 | top |  |
| 11 | Legplates of Vigilance (22328) | 123.8 |  |  |  | 123.8 | 182.7 | 122.1 | 122.3 | 114.5 | top, guide |  |
| 12 | Legplates of Reinforced Crystal (280024) | 172.6 |  |  |  | 172.6 | 171.6 | 172.5 | 164.4 | 163.4 | top, guide |  |
| 13 | Sentinel's Leather Pants (22749) | 161.8 |  |  |  | 161.8 | 159.7 | 158.9 | 152.5 | 164.7 | top |  |
| 14 | Direwing Legguards (13075) | 162.4 |  |  |  | 162.4 | 161.3 | 160.9 | 150.7 | 153.9 | top |  |
| 15 | Eldritch Reinforced Legplates (18380) | 161.2 |  |  |  | 161.2 | 160.1 | 161.1 | 152.8 | 151.9 | top |  |
| 16 | Enchanted Thorium Leggings (12619) | 157.7 |  |  |  | 157.7 | 160.0 | 157.0 | 153.7 | 149.3 | top |  |
| 17 | Legguards of the Chromatic Defier (12903) | 158.9 |  |  |  | 158.9 | 156.5 | 155.7 | 146.5 | 157.5 | top |  |
| 18 | Lightforge Legplates (16728) | 155.2 |  |  | 2.3 | 157.5 | 156.2 | 156.5 | 147.4 | 148.2 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Expeditionary Legplates (279901) | 153.7 |  |  |  | 153.7 | 156.4 | 153.0 | 150.1 | 145.7 | top |  |
| 20 | Plaguehound Leggings (18736) | 103.1 |  |  |  | 103.1 | 153.5 | 99.6 | 93.4 | 102.8 | top |  |
| 21 | Warmaster Legguards (12935) | 148.5 |  |  |  | 148.5 | 151.3 | 146.6 | 143.8 | 142.4 | top |  |
| 22 | Imperial Plate Leggings (12429) | 131.8 |  |  | 15.2 | 147.0 | 148.0 | 146.8 | 141.1 | 138.0 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 23 | Hyperion Legplates of the Tiger (10389, suffix 723) | 147.6 |  |  |  | 147.6 | 142.7 | 145.9 | 132.8 | 138.7 | top |  |
| 25 | Sentinel's Lizardhide Pants (22750) | 144.0 |  |  |  | 144.0 | 143.6 | 142.7 | 140.2 | 142.5 | top |  |
| 26 | Warbear Woolies (15065) | 142.0 |  |  |  | 142.0 | 138.1 | 140.0 | 136.2 | 143.1 | top |  |
| 27 | Blademaster Leggings (12963) | 90.9 |  |  |  | 90.9 | 142.2 | 88.8 | 88.3 | 89.6 | guide |  |
| 30 | Bloodmail Legguards (14612) | 125.6 |  |  | 15.2 | 140.8 | 140.0 | 139.4 | 134.4 | 137.5 | set partner |  |
| 33 | Savage Gladiator Leggings (11728) | 134.9 |  |  |  | 134.9 | 134.2 | 132.9 | 127.8 | 133.3 | unvalued: set not in the sim |  |
| 38 | Beaststalker's Pants (16678) | 118.4 |  |  | 11.1 | 129.5 | 126.1 | 127.0 | 117.6 | 127.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Blessed Plate Leggings (250591) | 110.6 |  |  | 15.7 | 126.3 | 128.7 | 126.1 | 121.1 | 117.9 | set partner |  |
| 46 | Defias Enforcer's Legguards (276746) | 73.1 |  |  |  | 73.1 | 125.2 | 70.3 | 65.3 | 70.5 | unvalued: set not in the sim |  |
| 65 | Shadowcraft Pants (16709) | 97.0 |  |  | 11.1 | 108.0 | 106.8 | 105.5 | 100.7 | 110.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Magister's Leggings (16687) | 34.2 |  |  | 2.3 | 36.5 | 86.2 | 35.7 | 37.1 | 34.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Wildheart Kilt (16719) | 71.1 |  |  | 12.3 | 83.5 | 84.3 | 83.2 | 83.1 | 81.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Stormshroud Pants (15057) | 77.8 |  |  | 4.9 | 82.7 | 78.4 | 82.2 | 77.7 | 83.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 158 | Kilt of Elements (16668) | 51.3 |  |  | 2.3 | 53.6 | 54.9 | 53.5 | 50.0 | 48.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Dreadmist Leggings (16699) | 37.3 |  |  | 2.3 | 39.6 | 41.9 | 39.3 | 40.8 | 39.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 192 | Devout Skirt (16694) | 31.3 |  |  | 2.3 | 33.5 | 35.4 | 33.3 | 34.2 | 33.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (39 of 1752 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleboots of Heroism (226857) | 139.1 |  |  | 12.7 | 151.8 | 206.0 | 150.9 | 146.8 | 141.5 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Sabatons of Heroism (226871) | 133.0 |  |  | 12.7 | 145.7 | 186.3 | 144.7 | 142.7 | 137.4 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Furbolg Berserker's Boots (287033) | 179.4 |  |  |  | 179.4 | 166.7 | 178.8 | 171.3 | 178.4 | top, guide |  |
| 4 | Bloodmail Boots (14616) | 88.1 |  |  | 15.2 | 103.2 | 155.9 | 101.7 | 98.2 | 97.8 | top |  |
| 5 | Highlander's Plate Greaves (20048) | 132.3 |  |  | 11.6 | 143.9 | 142.6 | 142.6 | 134.5 | 137.1 | top |  |
| 6 | Highlander's Lamellar Greaves (20049) | 125.3 |  |  | 11.6 | 137.0 | 135.0 | 135.8 | 126.9 | 129.7 | top |  |
| 7 | Depleted Thorium Sabatons (279263) | 132.0 |  |  |  | 132.0 | 133.6 | 131.8 | 126.6 | 123.4 | top |  |
| 8 | Boots of Valor (16734) | 117.9 |  |  | 12.5 | 130.4 | 132.3 | 129.5 | 125.5 | 124.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Ribsteel Footguards (13259) | 129.1 |  |  |  | 129.1 | 129.7 | 127.9 | 121.7 | 123.2 | top, guide |  |
| 10 | Windreaver Greaves (13967) | 76.4 |  |  |  | 76.4 | 126.7 | 74.0 | 66.4 | 71.5 | top, guide |  |
| 11 | Grimy Metal Boots (18521) | 125.3 |  |  |  | 125.3 | 125.5 | 124.4 | 117.7 | 115.9 | top, guide |  |
| 12 | Sapphiron's Scale Boots (13070) | 125.0 |  |  |  | 125.0 | 124.5 | 124.0 | 117.5 | 118.9 | top, guide |  |
| 13 | Drudge Boots (21532) | 120.5 |  |  |  | 120.5 | 119.9 | 118.5 | 116.2 | 122.0 | top |  |
| 14 | Battlechaser's Greaves (12555) | 121.2 |  |  |  | 121.2 | 119.0 | 119.9 | 111.8 | 115.3 | top |  |
| 15 | Lavawalker Greaves (13527) | 92.9 |  |  |  | 92.9 | 120.4 | 92.2 | 85.4 | 81.8 | top |  |
| 16 | Master Cannoneer Boots (13381) | 111.0 |  |  |  | 111.0 | 118.4 | 110.3 | 105.8 | 105.1 | top |  |
| 17 | Officer's Sabatons (250561) | 114.5 |  |  |  | 114.5 | 113.7 | 113.5 | 107.3 | 109.0 | top |  |
| 18 | Imperial Plate Boots (12426) | 95.7 |  |  | 15.2 | 111.0 | 111.5 | 110.8 | 106.2 | 103.9 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 19 | Exalted Sabatons of the Beast (14978, suffix 990353) | 109.7 |  |  |  | 109.7 | 110.2 | 108.7 | 102.5 | 103.8 | top |  |
| 20 | Lightforge Boots (16725) | 105.9 |  |  | 2.3 | 108.2 | 109.9 | 107.9 | 103.7 | 101.0 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Clutchlord's Stompers (275627) | 109.8 |  |  |  | 109.8 | 109.3 | 109.6 | 104.1 | 101.9 | top |  |
| 22 | Highlander's Plate Greaves (20127) | 109.4 |  |  |  | 109.4 | 108.4 | 108.4 | 101.5 | 103.6 | top |  |
| 23 | Hyperion Greaves of the Tiger (10385, suffix 707) | 108.1 |  |  |  | 108.1 | 104.6 | 107.0 | 97.3 | 101.1 | top |  |
| 24 | Sentinel's Sabatons (250562) | 103.2 |  |  |  | 103.2 | 105.2 | 102.5 | 101.7 | 98.5 | top |  |
| 27 | Savage Gladiator Greaves (11731) | 103.6 |  |  |  | 103.6 | 102.6 | 102.0 | 97.4 | 102.3 | top, unvalued: set not in the sim |  |
| 28 | Highlander's Leather Boots (20052) | 91.4 |  |  | 11.6 | 103.0 | 103.2 | 101.6 | 99.1 | 102.6 | top |  |
| 32 | Highlander's Chain Greaves (20050) | 90.5 |  |  | 11.6 | 102.1 | 102.7 | 100.5 | 96.1 | 100.6 | set partner |  |
| 33 | Shadowcraft Boots (16711) | 76.5 |  |  | 11.1 | 87.5 | 102.0 | 85.3 | 81.1 | 88.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Beaststalker's Boots (16675) | 89.9 |  |  | 11.1 | 101.0 | 99.5 | 99.0 | 92.3 | 99.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Blessed Plate Boots (250587) | 83.2 |  |  | 15.7 | 99.0 | 98.5 | 98.9 | 94.1 | 92.3 | set partner |  |
| 44 | Highlander's Mail Greaves (20051) | 90.5 |  |  | 4.5 | 95.0 | 95.6 | 93.4 | 89.0 | 93.5 | set partner |  |
| 58 | Highlander's Lizardhide Boots (20053) | 82.5 |  |  | 4.5 | 87.0 | 87.8 | 86.0 | 84.2 | 86.0 | set partner |  |
| 114 | Defias Enforcer's Prowlers (287021) | 68.1 |  |  |  | 68.1 | 69.4 | 67.8 | 68.9 | 67.6 | unvalued: set not in the sim |  |
| 143 | Boots of Elements (16670) | 50.7 |  |  | 2.3 | 52.9 | 51.4 | 52.2 | 46.2 | 48.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Wildheart Boots (16715) | 31.5 |  |  | 12.3 | 43.8 | 45.5 | 43.7 | 43.5 | 42.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Dreadmist Sandals (16704) | 38.1 |  |  | 2.3 | 40.3 | 43.0 | 40.0 | 42.2 | 41.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Devout Sandals (16691) | 23.2 |  |  | 2.3 | 25.4 | 26.9 | 25.3 | 25.9 | 25.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 191 | Stormcloth Boots (10039) | 24.2 |  |  |  | 24.2 | 25.8 | 24.1 | 25.1 | 24.4 | unvalued: set not in the sim |  |
| 195 | Magister's Boots (16682) | 20.7 |  |  | 2.3 | 23.0 | 24.0 | 22.9 | 23.1 | 22.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (33 of 795 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 61.0 |  |  |  | 61.0 | 112.4 | 60.3 | 60.8 | 60.5 | top, guide | yes |
| 2 | Cutthroat's Signet (272408) | 48.4 |  |  |  | 48.4 | 100.8 | 46.3 | 45.7 | 49.0 | top, guide |  |
| 3 | Blackstone Ring (17713) | 34.0 |  |  |  | 34.0 | 87.2 | 33.3 | 34.9 | 32.3 | top, guide |  |
| 4 | Venomvessel Ring (280015) | 22.9 |  |  |  | 22.9 | 83.2 | 22.0 | 24.7 | 21.6 | top, guide |  |
| 5 | Tarnished Elven Ring (18500) | 25.6 |  |  |  | 25.6 | 77.3 | 24.1 | 22.8 | 24.7 | top |  |
| 6 | Myrmidon's Signet (2246) | 70.4 |  |  |  | 70.4 | 71.0 | 69.4 | 71.2 | 73.6 | top, current | yes |
| 7 | Rune Band of Wizardry (22339) | 18.3 |  |  |  | 18.3 | 72.4 | 17.6 | 19.5 | 16.8 | top, guide |  |
| 8 | Protector's Band (19514) | 66.0 |  |  |  | 66.0 | 64.4 | 64.8 | 64.2 | 68.7 | top |  |
| 9 | Signet of the Soulless Rider (284102) | 34.2 |  |  |  | 34.2 | 59.1 | 33.8 | 34.1 | 33.1 | top, unvalued: set not in the sim |  |
| 10 | Channeler's Ring (272406) | 5.4 |  |  |  | 5.4 | 58.4 | 4.8 | 5.3 | 3.0 | top |  |
| 11 | Magni's Will (12548) | 56.1 |  |  |  | 56.1 | 54.0 | 56.1 | 55.6 | 57.9 | top, guide |  |
| 12 | Magma Forged Band (22255) | 54.9 |  |  |  | 54.9 | 53.5 | 53.6 | 52.6 | 57.5 | top |  |
| 13 | Band of the Ogre King (18522) | 55.0 |  |  |  | 55.0 | 55.5 | 54.7 | 57.1 | 56.6 | top, guide |  |
| 14 | Ring of Demonic Guile (18314) | 3.5 |  |  |  | 3.5 | 56.6 | 2.9 | 3.5 | 1.1 | top |  |
| 15 | Protector's Band (19516) | 53.5 |  |  |  | 53.5 | 52.0 | 52.5 | 51.9 | 55.6 | top |  |
| 16 | Queen Guard's Royal Seal (284282) | 53.6 |  |  |  | 53.6 | 52.2 | 52.7 | 52.3 | 55.5 | top |  |
| 17 | Painweaver Band (13098) | 53.7 |  |  |  | 53.7 | 51.9 | 53.7 | 53.4 | 55.5 | top, guide |  |
| 18 | Band of Flesh (13373) | 52.9 |  |  |  | 52.9 | 54.5 | 52.3 | 54.0 | 54.4 | top, guide |  |
| 19 | Ezra's Seal of Authenticity (276396) | 49.5 |  |  |  | 49.5 | 51.4 | 48.7 | 53.0 | 52.7 | top, guide |  |
| 20 | Innervating Band (18701) | 48.8 |  |  |  | 48.8 | 48.1 | 47.2 | 46.0 | 52.0 | top |  |
| 21 | Ouroboros Ring (260216) | 50.4 |  |  |  | 50.4 | 51.7 | 50.1 | 50.8 | 49.7 | top |  |
| 22 | Opal Ring of the Beast (11980, suffix 990309) | 47.9 |  |  |  | 47.9 | 48.3 | 47.0 | 47.9 | 50.4 | top |  |
| 22 | Opal Ring of the Tiger (11980, suffix 699) | 49.8 |  |  |  | 49.8 | 47.0 | 48.8 | 46.6 | 51.5 | top |  |
| 23 | Prismatic Band of the Beast (12017, suffix 990309) | 47.9 |  |  |  | 47.9 | 48.3 | 47.0 | 47.9 | 50.4 | top |  |
| 24 | Ring of Awareness (272409) | 45.1 |  |  |  | 45.1 | 47.0 | 44.4 | 49.7 | 48.3 | top |  |
| 25 | Drakeclaw Band of the Tiger (10795, suffix 695) | 47.2 |  |  |  | 47.2 | 45.2 | 46.1 | 45.9 | 49.4 | top |  |
| 25 | Drakeclaw Band of the Tiger (10795, suffix 694) | 47.1 |  |  |  | 47.1 | 45.1 | 45.9 | 45.5 | 49.5 | top |  |
| 26 | Band of the Steadfast Hero (22331) | 44.2 |  |  |  | 44.2 | 46.3 | 43.5 | 48.5 | 47.2 | top |  |
| 27 | Band of Vigor (18302) | 46.1 |  |  |  | 46.1 | 45.4 | 45.3 | 45.3 | 48.1 | top |  |
| 28 | Don Mauricio's Band of Domination (22433) | 45.6 |  |  |  | 45.6 | 44.5 | 45.6 | 45.5 | 47.6 | top |  |
| 29 | Theramore Signet (271908) | 44.8 |  |  |  | 44.8 | 46.7 | 44.5 | 47.5 | 46.7 | top |  |
| 34 | Engraved Band (260219) | 45.5 |  |  |  | 45.5 | 42.5 | 45.5 | 44.5 | 45.9 | top |  |
| 121 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (60 of 105 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 224.7 |  |  | 224.7 | 224.7 | 224.7 | 224.7 | 224.7 | top, current |  |
| 2 | Adaptive Combat Assistant (272437) | 98.2 | 46.4 |  |  | 144.6 | 133.0 | 143.9 | 143.8 | 153.6 | top, current |  |
| 3 | Royal Seal of Eldre'Thalas (18466) | 82.8 |  |  |  | 82.8 | 81.4 | 81.5 | 79.8 | 80.0 | top, guide |  |
| 4 | Smolderweb's Eye (13213) | 3.5 |  |  |  | 3.5 | 56.6 | 2.9 | 3.5 | 1.1 | top, guide |  |
| 5 | Cleansed Vilebranch Medallion (270275) | 16.5 |  |  |  | 16.5 | 53.0 | 16.1 | 16.5 | 14.8 | top, guide |  |
| 6 | Darkmoon Card: Heroism (19287) | 0.0 | 40.7 |  |  | 40.7 | 40.7 | 40.7 | 40.7 | 40.7 | top |  |
| 7 | Behemoth Bones (280065) | 34.2 |  |  |  | 34.2 | 32.5 | 34.2 | 34.1 | 34.1 | top, guide |  |
| 8 | Heart of Wyrmthalak (22321) | 7.6 | 24.4 |  |  | 31.9 | 33.4 | 31.6 | 32.2 | 31.9 | top, guide |  |
| 9 | Darkmoon Card: Maelstrom (19289) | 0.0 | 30.5 |  |  | 30.5 | 30.5 | 30.5 | 30.5 | 30.5 | top, guide |  |
| 10 | Counterattack Lodestone (18537) | 30.1 |  |  |  | 30.1 | 28.6 | 30.2 | 30.1 | 30.1 | top, guide |  |
| 11 | Cannonball Runner (13382) | 1.8 |  |  |  | 1.8 | 28.3 | 1.4 | 1.7 | 0.6 | top, guide: unmodelled use |  |
| 12 | Blackhand's Breadth (13965) | 26.0 |  |  |  | 26.0 | 23.4 | 26.2 | 24.2 | 26.8 | top, guide |  |
| 13 | Hand of Justice (11815) | 12.1 | 14.2 |  |  | 26.3 | 25.7 | 26.3 | 26.2 | 26.2 | top, guide |  |
| 14 | Scalding Flamehoof (280074) | 25.0 |  |  |  | 25.0 | 24.7 | 24.6 | 24.6 | 26.1 | top, guide |  |
| 15 | Lucky Shovelnose Tuft (280060) | 25.5 |  |  |  | 25.5 | 24.2 | 25.4 | 25.4 | 25.6 | top |  |
| 16 | Vigilance Charm (18370) | 23.2 |  |  |  | 23.2 | 22.0 | 23.1 | 23.1 | 23.2 | top |  |
| 17 | Stormpike Insignia Rank 6 (17904) | 19.3 |  |  |  | 19.3 | 21.4 | 17.6 | 21.3 | 23.1 | top, unvalued: unmodelled use |  |
| 18 | Talisman of Arathor (20071) | 20.8 |  |  |  | 20.8 | 22.8 | 20.6 | 22.8 | 22.2 | top, guide: unmodelled use |  |
| 19 | Shen'dralar Relic (277559) | 19.7 |  |  |  | 19.7 | 22.0 | 19.3 | 21.3 | 20.7 | top |  |
| 20 | Volunteer's Lucky Seal (271906) | 19.7 |  |  |  | 19.7 | 21.8 | 19.4 | 21.4 | 20.8 | top |  |
| 21 | Thaelemaches' Talisman (276337) | 21.6 |  |  |  | 21.6 | 21.4 | 21.5 | 21.7 | 21.5 | top |  |
| 22 | Bolt's Charged Eyeball (280032) | 0.0 | 20.1 |  |  | 20.1 | 20.1 | 20.1 | 20.1 | 20.1 | top |  |
| 23 | Talisman of Arathor (21117) | 17.3 |  |  |  | 17.3 | 19.0 | 17.1 | 19.0 | 18.5 | unvalued: unmodelled use |  |
| 24 | Enriched Seal (271903) | 17.3 |  |  |  | 17.3 | 19.0 | 17.1 | 19.0 | 18.5 | top |  |
| 25 | Defender's Grip Stabilizer (272440) | 13.3 |  |  |  | 13.3 | 15.1 | 12.6 | 17.6 | 16.2 | guide |  |
| 29 | Force of Will (11810) | 4.1 | 8.1 |  |  | 12.2 | 12.7 | 12.0 | 13.5 | 13.1 | guide |  |
| 30 | Hyper-Radiant Flame Reflector (18638) | 10.5 |  |  |  | 10.5 | 12.6 | 10.1 | 10.8 | 10.4 | unvalued: unmodelled use |  |
| 32 | Glimmering Mithril Insignia (10418) | 11.6 |  |  |  | 11.6 | 11.6 | 11.6 | 9.9 | 9.4 | unvalued: unmodelled use |  |
| 33 | Smotts' Compass (4130) | 9.6 |  |  |  | 9.6 | 10.7 | 8.8 | 10.7 | 11.6 | guide |  |
| 34 | Mark of Tyranny (13966) | 9.6 |  |  |  | 9.6 | 10.7 | 8.8 | 10.7 | 11.6 | guide |  |
| 35 | Stormpike Insignia Rank 3 (17901) | 9.6 |  |  |  | 9.6 | 10.7 | 8.8 | 10.7 | 11.6 | unvalued: unmodelled use |  |
| 36 | Stormpike Insignia Rank 4 (17902) | 9.6 |  |  |  | 9.6 | 10.7 | 8.8 | 10.7 | 11.6 | unvalued: unmodelled use |  |
| 37 | Stormpike Insignia Rank 5 (17903) | 9.6 |  |  |  | 9.6 | 10.7 | 8.8 | 10.7 | 11.6 | unvalued: unmodelled use |  |
| 38 | Arena Grand Master (19024) | 9.6 |  |  |  | 9.6 | 10.7 | 8.8 | 10.7 | 11.6 | guide: unmodelled use |  |
| 39 | The Lion Horn of Stormwind (14557) | 8.2 |  |  |  | 8.2 | 9.3 | 7.7 | 10.8 | 10.0 | guide |  |
| 52 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (43 of 730 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Alcor's Sunrazor (14555) | 5.8 | 25.7 |  |  | 31.6 | 32.7 | 31.3 | 31.7 | 31.5 | top, current |  |
| 2 | Pip's Skinner (12709) | 20.1 |  | -22.0 |  | -1.9 | -2.9 | -1.9 | -1.9 | -1.9 | top |  |
| 3 | Iceblade Hacker (13952) | 0.0 | 291.0 | -299.4 |  | -8.5 | -8.5 | -8.5 | -8.5 | -8.5 | top, guide |  |
| 4 | Bonescraper (13368) | 30.1 |  | -57.0 |  | -26.9 | -28.4 | -26.9 | -26.9 | -27.0 | top |  |
| 5 | Dark Whisper Blade (20720) | 14.3 |  | -49.1 |  | -34.8 | -34.1 | -34.9 | -33.8 | -34.1 | top |  |
| 6 | Flurry Axe (871) | 0.0 | 76.5 | -111.0 |  | -34.5 | -34.5 | -34.5 | -34.5 | -34.5 | top |  |
| 7 | Scarlet Kris (5267) | 39.4 |  | -78.7 |  | -39.3 | -39.0 | -40.4 | -40.4 | -36.6 | top |  |
| 8 | Frightalon (14024) | 20.1 |  | -60.9 |  | -40.8 | -41.8 | -40.8 | -40.8 | -40.8 | top |  |
| 9 | Julie's Dagger (6660) | 0.0 |  | -46.7 |  | -46.7 | -46.7 | -46.7 | -46.7 | -46.7 | top, unvalued: unmodelled chance on hit |  |
| 10 | King Mosh's Tooth (286613) | 37.4 |  | -94.2 |  | -56.8 | -59.1 | -57.8 | -60.0 | -55.2 | top |  |
| 11 | Felstriker (12590) | 0.0 | 43.1 | -98.4 |  | -55.3 | -55.3 | -55.3 | -55.3 | -55.3 | top, guide |  |
| 12 | Darrowspike (13984) | 0.0 | 23.4 | -78.7 |  | -55.3 | -55.3 | -55.3 | -55.3 | -55.3 | top |  |
| 13 | Blood Talon (12795) | 0.0 | 2.3 | -65.2 |  | -62.9 | -62.9 | -62.9 | -62.9 | -62.9 | top |  |
| 14 | Shadowblade (2163) | 14.6 | 16.9 | -152.2 |  | -120.7 | -68.3 | -121.8 | -122.2 | -122.4 | top |  |
| 15 | Hookfang Shanker (11635) | 0.0 | 14.8 | -84.0 |  | -69.2 | -69.2 | -69.2 | -69.2 | -69.2 | top |  |
| 16 | Dire Nail of the Tiger (10828, suffix 689) | 34.0 |  | -105.2 |  | -71.2 | -73.1 | -71.9 | -73.2 | -70.1 | top |  |
| 16 | Dire Nail of the Tiger (10828, suffix 688) | 33.9 |  | -105.2 |  | -71.3 | -73.3 | -72.1 | -73.6 | -70.1 | top |  |
| 17 | Lefty's Brass Knuckle (22317) | 45.1 |  | -117.7 |  | -72.6 | -75.3 | -73.8 | -76.1 | -70.8 | top |  |
| 18 | Skilled Fighting Blade (12062) | 0.0 |  | -73.2 |  | -73.2 | -73.2 | -73.2 | -73.2 | -73.2 | top |  |
| 19 | Tunnelweb Pincer (280085) | 40.5 |  | -116.8 |  | -76.3 | -77.1 | -77.0 | -77.7 | -73.9 | top |  |
| 20 | Sentinel's Blade (19546) | 37.4 |  | -118.7 |  | -81.3 | -82.3 | -82.6 | -84.2 | -78.8 | top |  |
| 21 | Tooth of the Matriarch (280021) | 35.1 |  | -116.3 |  | -81.1 | -83.9 | -82.0 | -84.9 | -79.3 | top |  |
| 23 | Greenhammer (279261) | 42.0 |  | -181.9 |  | -139.9 | -85.9 | -141.5 | -140.2 | -139.7 | guide |  |
| 25 | Enchanted Azsharite Felbane Dagger (10697) | 18.1 |  | -109.0 |  | -90.9 | -91.8 | -90.9 | -90.9 | -91.0 | unvalued: unmodelled use |  |
| 28 | Mirah's Song (15806) | 40.8 |  | -136.2 |  | -95.5 | -97.8 | -96.3 | -98.1 | -94.1 | guide |  |
| 34 | Silent Fang (13953) | 0.0 |  | -98.3 |  | -98.3 | -98.3 | -98.3 | -98.3 | -98.3 | unvalued: unmodelled chance on hit |  |
| 39 | Ironwood Blade (279259) | 42.9 |  | -198.5 |  | -155.6 | -101.4 | -156.5 | -153.7 | -156.5 | guide |  |
| 41 | Talon of Tor'Rel (280012) | 24.7 |  | -128.3 |  | -103.5 | -103.5 | -103.6 | -102.7 | -102.9 | guide |  |
| 62 | Ironfoe (11684) | 0.0 | 107.5 | -243.2 |  | -135.7 | -135.7 | -135.7 | -135.7 | -135.7 | guide |  |
| 63 | Scaleguard Scimitar (280022) | 61.1 |  | -197.2 |  | -136.2 | -136.1 | -136.9 | -136.1 | -136.4 | guide |  |
| 91 | Fist of Stone (17733) | 19.1 |  | -196.8 |  | -177.8 | -175.9 | -178.0 | -175.9 | -176.4 | unvalued: unmodelled chance on hit |  |
| 93 | Hurd Smasher (13198) | 0.0 |  | -177.9 |  | -177.9 | -177.9 | -177.9 | -177.9 | -177.9 | unvalued: unmodelled chance on hit |  |
| 100 | Cinderedge Crescent (280029) | 44.4 |  | -233.6 |  | -189.1 | -189.5 | -189.3 | -188.4 | -187.6 | guide |  |
| 104 | Fist of Stone (17943) | 4.6 |  | -199.6 |  | -194.9 | -194.9 | -194.9 | -195.6 | -195.8 | unvalued: unmodelled chance on hit |  |
| 109 | Thrash Blade (17705) | 0.0 | 86.4 | -285.5 |  | -199.1 | -199.1 | -199.1 | -199.1 | -199.1 | guide |  |
| 124 | Blade of Senseless Slaughter (284101) | 43.0 |  | -253.9 |  | -210.9 | -212.0 | -211.4 | -211.3 | -209.7 | unvalued: set not in the sim |  |
| 131 | Jang'thraze the Protector (9380) | 0.0 |  | -217.4 |  | -217.4 | -217.4 | -217.4 | -217.4 | -217.4 | unvalued: unmodelled use, chance on hit |  |
| 132 | Jang'thraze the Protector (11086) | 0.0 |  | -217.4 |  | -217.4 | -217.4 | -217.4 | -217.4 | -217.4 | unvalued: unmodelled use, chance on hit |  |
| 134 | Krol Blade (2244) | 50.9 |  | -270.7 |  | -219.7 | -222.4 | -219.7 | -220.7 | -218.3 | guide |  |
| 144 | Fist of the Damned (10804) | 2.0 |  | -225.9 |  | -223.8 | -223.6 | -224.0 | -223.2 | -223.4 | unvalued: unmodelled chance on hit |  |
| 157 | Dal'Rend's Sacred Charge (12940) | 35.3 |  | -267.5 |  | -232.2 | -235.3 | -232.0 | -234.0 | -231.4 | guide |  |
| 191 | Serenity (12781) | 0.0 |  | -275.1 |  | -275.1 | -275.1 | -275.1 | -275.1 | -275.1 | unvalued: unmodelled chance on hit |  |
| 192 | Demonfork (12621) | 0.0 |  | -279.5 |  | -279.5 | -279.5 | -279.5 | -279.5 | -279.5 | unvalued: unmodelled chance on hit |  |

## offhand (28 of 1091 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Immovable Object (19321) | 472.6 |  |  |  | 472.6 | 471.9 | 470.2 | 428.0 | 417.2 | top, current |  |
| 2 | Evergreen Shield (279262) | 463.5 |  |  |  | 463.5 | 461.4 | 462.3 | 416.7 | 407.3 | top, guide |  |
| 3 | Intricately Runed Shield (18696) | 432.6 |  |  |  | 432.6 | 431.0 | 430.5 | 390.5 | 380.7 | top, guide |  |
| 4 | Barrier Shield (18499) | 418.7 |  |  |  | 418.7 | 425.8 | 415.9 | 373.2 | 368.2 | top, guide |  |
| 5 | Observer's Shield (18485) | 363.2 |  |  |  | 363.2 | 415.8 | 361.5 | 323.8 | 311.7 | top, guide |  |
| 6 | Petrified Bark Shield (18352) | 413.8 |  |  |  | 413.8 | 410.9 | 411.8 | 370.9 | 361.6 | top |  |
| 7 | Bloodfur Bulwark (280063) | 403.7 |  |  |  | 403.7 | 412.9 | 401.1 | 362.0 | 356.7 | top, guide |  |
| 8 | Avalanchion's Stony Hide (18673) | 404.7 |  |  |  | 404.7 | 405.1 | 402.9 | 366.2 | 356.2 | top, guide |  |
| 9 | Dreadguard's Protector (18756) | 404.4 |  |  |  | 404.4 | 401.3 | 403.2 | 364.0 | 354.3 | top, guide |  |
| 10 | Blackskull Shield (1169) | 400.8 |  |  |  | 400.8 | 389.8 | 399.4 | 364.7 | 364.7 | top, guide |  |
| 11 | Raptorscale Bulwark (280014) | 395.2 |  |  |  | 395.2 | 391.2 | 393.9 | 354.3 | 345.0 | top |  |
| 12 | Fatebound Buckler (279831) | 392.6 |  |  |  | 392.6 | 390.4 | 390.6 | 354.7 | 348.0 | top |  |
| 13 | Draconian Deflector (12602) | 387.5 |  |  |  | 387.5 | 389.1 | 385.6 | 350.3 | 339.0 | top, guide |  |
| 14 | Skullflame Shield (1168) | 378.3 | 8.0 |  |  | 386.3 | 385.6 | 385.1 | 342.9 | 332.4 | top |  |
| 15 | Triumphant Shield of the Tiger (15687, suffix 699) | 384.1 |  |  |  | 384.1 | 379.5 | 382.1 | 342.4 | 338.4 | top |  |
| 16 | Masterwork Shield of Blocking (10271, suffix 1678) | 364.4 |  |  |  | 364.4 | 381.2 | 361.7 | 322.0 | 322.0 | top |  |
| 16 | Masterwork Shield of the Tiger (10271, suffix 698) | 381.9 |  |  |  | 381.9 | 377.4 | 379.9 | 340.5 | 336.0 | top |  |
| 16 | Masterwork Shield of the Tiger (10271, suffix 697) | 381.8 |  |  |  | 381.8 | 377.3 | 379.8 | 340.1 | 336.0 | top |  |
| 17 | Hyperion Shield of Blocking (10367, suffix 1677) | 364.4 |  |  |  | 364.4 | 381.2 | 361.7 | 322.0 | 322.0 | top |  |
| 17 | Hyperion Shield of the Tiger (10367, suffix 697) | 381.8 |  |  |  | 381.8 | 377.3 | 379.8 | 340.1 | 336.0 | top |  |
| 17 | Hyperion Shield of the Tiger (10367, suffix 698) | 381.9 |  |  |  | 381.9 | 377.4 | 379.9 | 340.5 | 336.0 | top |  |
| 18 | Exalted Shield of Blocking (14982, suffix 1678) | 364.4 |  |  |  | 364.4 | 381.2 | 361.7 | 322.0 | 322.0 | top |  |
| 18 | Exalted Shield of the Tiger (14982, suffix 697) | 381.8 |  |  |  | 381.8 | 377.3 | 379.8 | 340.1 | 336.0 | top |  |
| 18 | Exalted Shield of the Tiger (14982, suffix 698) | 381.9 |  |  |  | 381.9 | 377.4 | 379.9 | 340.5 | 336.0 | top |  |
| 19 | Sacred Protector (16998) | 380.0 |  |  |  | 380.0 | 380.8 | 378.7 | 341.4 | 331.0 | top |  |
| 20 | Darrowshire Strongguard (14002) | 379.5 |  |  |  | 379.5 | 379.7 | 378.0 | 340.6 | 330.0 | top |  |
| 21 | Crest of Retribution (13375) | 376.9 |  |  |  | 376.9 | 379.6 | 375.4 | 335.8 | 329.3 | top |  |
| 23 | Mercurial Guard of the Tiger (10158, suffix 697) | 375.7 |  |  |  | 375.7 | 371.2 | 373.7 | 334.6 | 330.7 | top |  |

## ranged (25 of 324 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Satyr's Bow (18323) | 7.5 |  |  |  | 7.5 | 60.5 | 6.9 | 7.5 | 5.1 | top, guide |  |
| 2 | Blackcrow (12651) | 9.8 |  |  |  | 9.8 | 57.2 | 9.0 | 8.9 | 8.1 | top, guide |  |
| 3 | Deep Jungle Rifle (280020) | 24.5 |  |  |  | 24.5 | 51.2 | 24.1 | 25.3 | 23.9 | top, guide |  |
| 4 | Bloodseeker (19107) | 34.0 |  |  |  | 34.0 | 32.1 | 33.3 | 32.0 | 35.1 | top, guide |  |
| 5 | Eaglehorn Long Bow (13023) | 29.0 |  |  |  | 29.0 | 28.3 | 28.0 | 26.9 | 31.0 | top |  |
| 6 | Precisely Calibrated Boomstick (2100) | 28.5 |  |  |  | 28.5 | 26.2 | 27.9 | 25.6 | 29.9 | top, guide |  |
| 7 | Archstrike Bow of the Beast (15289, suffix 990031) | 27.9 |  |  |  | 27.9 | 28.2 | 27.4 | 28.0 | 29.4 | top |  |
| 8 | Hawkeye Bow of the Beast (15296, suffix 990031) | 27.9 |  |  |  | 27.9 | 28.2 | 27.4 | 28.0 | 29.4 | top |  |
| 9 | Ankle Slicers (284587) | 27.7 |  |  |  | 27.7 | 28.6 | 27.5 | 29.1 | 28.7 | top |  |
| 10 | Truesight Rifle (280083) | 28.0 |  |  |  | 28.0 | 26.9 | 28.0 | 27.8 | 28.8 | top, guide |  |
| 11 | Heartseeking Crossbow (13040) | 26.8 |  |  |  | 26.8 | 26.2 | 25.9 | 25.0 | 28.6 | top |  |
| 12 | Carapace Spine Crossbow (18738) | 26.7 |  |  |  | 26.7 | 27.5 | 26.0 | 26.8 | 28.5 | top, current |  |
| 13 | Gorewood Bow (16996) | 26.9 |  |  |  | 26.9 | 27.7 | 26.4 | 27.5 | 28.4 | top, guide |  |
| 14 | Outrunner's Bow (19562) | 26.2 |  |  |  | 26.2 | 27.3 | 25.6 | 26.7 | 28.0 | top |  |
| 15 | Crystal Slugthrower (20722) | 27.0 |  |  |  | 27.0 | 26.7 | 27.0 | 27.7 | 27.5 | top |  |
| 16 | Willey's Portable Howitzer (13380) | 25.6 |  |  |  | 25.6 | 26.7 | 25.5 | 27.1 | 26.7 | top |  |
| 17 | Gryphonwing Long Bow (13022) | 24.6 |  |  |  | 24.6 | 24.2 | 23.8 | 23.0 | 26.3 | top |  |
| 18 | Ancient Bone Bow (18680) | 24.3 |  |  |  | 24.3 | 22.8 | 23.3 | 21.2 | 25.9 | top |  |
| 19 | Assassin's Throwing Axe (21135) | 24.3 |  |  |  | 24.3 | 22.8 | 23.3 | 21.2 | 25.9 | top |  |
| 20 | Escape Plan (287026) | 24.3 |  |  |  | 24.3 | 22.8 | 23.3 | 21.2 | 25.9 | top |  |
| 21 | Guttbuster (13139) | 24.6 |  |  |  | 24.6 | 23.1 | 23.9 | 22.4 | 25.8 | top |  |
| 22 | Burstshot Harquebus (13248) | 23.9 |  |  |  | 23.9 | 24.8 | 23.8 | 25.2 | 24.8 | top |  |
| 23 | Blasthorn Bow of the Bandit (15288, suffix 990192) | 24.1 |  |  |  | 24.1 | 24.3 | 23.7 | 24.2 | 25.2 | top |  |
| 24 | Burnside Rifle of the Bandit (15324, suffix 990192) | 24.1 |  |  |  | 24.1 | 24.3 | 23.7 | 24.2 | 25.2 | top |  |
| 25 | Sharpshooter Harquebus of the Bandit (15325, suffix 990192) | 24.1 |  |  |  | 24.1 | 24.3 | 23.7 | 24.2 | 25.2 | top |  |

