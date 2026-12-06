# Shortlist: warrior_protection_balanced

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `24253de8d91cbc2e2fb2`, in 5m4s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 328.0 (below 440 Defense).

Final set: hit 8.0% (at 8% hit), Defense 328.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 96.0417, Crit 29.4655, Parry 15.8262, Dodge 15.0857, Hit 5.7596, Block 4.4785
- below 8% hit: Expertise 78.8166, Hit 51.1293, Crit 26.4496, Parry 9.1193, Dodge 9.0165, Block 5.0618
- above 8% hit: Expertise 96.3543, Crit 29.6794, Parry 15.2955, Dodge 14.9286, Hit 6.1660, Block 5.2804
- below 440 Defense: Expertise 94.4472, Crit 29.1574, Parry 13.8495, Dodge 11.8555, Hit 7.3640, BlockValue 2.6794
- above 440 Defense: Expertise 105.0229, Crit 32.6988, Parry 17.2168, Dodge 16.2511, Block 8.4360, Hit 5.4733

## head (37 of 1994 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 178.0 |  |  |  | 178.0 | 259.7 | 179.8 | 173.0 | 175.3 | top, current |  |
| 2 | Helm of the Executioner (22411) | 154.0 |  |  |  | 154.0 | 220.1 | 155.3 | 153.6 | 147.8 | top, guide |  |
| 3 | Crown of Heroism (226860) | 201.4 |  |  | 12.7 | 214.1 | 208.8 | 215.1 | 212.0 | 212.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Faceguard of Heroism (226869) | 189.5 |  |  | 12.7 | 202.2 | 196.8 | 202.6 | 199.4 | 201.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Stalwart Helm (250599) | 113.1 |  |  |  | 113.1 | 200.9 | 114.5 | 108.7 | 104.0 | top |  |
| 6 | Outlaw's Collar (279253) | 185.4 |  |  |  | 185.4 | 168.2 | 184.4 | 174.0 | 196.1 | top, guide |  |
| 7 | Defias Enforcer's Mask (287019) | 182.7 |  |  |  | 182.7 | 164.3 | 183.3 | 183.2 | 191.7 | top, guide: set not in the sim |  |
| 8 | Helm of Valor (16731) | 177.4 |  |  | 12.9 | 190.3 | 182.7 | 190.3 | 182.0 | 187.3 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Mask of the Unforgiven (13404) | 92.8 |  |  |  | 92.8 | 178.4 | 93.8 | 95.3 | 97.9 | top, guide |  |
| 10 | Helm of Narv (2245) | 174.6 |  |  |  | 174.6 | 162.4 | 173.7 | 163.9 | 177.4 | top |  |
| 11 | Warbear Helm (252485) | 167.0 |  |  |  | 167.0 | 157.0 | 166.3 | 161.5 | 171.6 | top |  |
| 12 | Dinofrill Casque (280019) | 161.5 |  |  |  | 161.5 | 147.8 | 160.8 | 149.8 | 166.7 | top |  |
| 13 | Crown of Tyranny (13359) | 157.3 |  |  |  | 157.3 | 152.4 | 158.1 | 157.6 | 158.4 | top |  |
| 14 | Lightforge Helm (16727) | 154.9 |  |  | 2.6 | 157.6 | 151.2 | 157.7 | 149.4 | 153.3 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Enchanted Thorium Helm (12620) | 155.3 |  |  |  | 155.3 | 150.3 | 155.6 | 151.3 | 154.5 | top, guide |  |
| 16 | The Black Helm (276071) | 153.2 |  |  |  | 153.2 | 148.5 | 153.5 | 149.7 | 152.3 | top |  |
| 17 | Exalted Helmet of the Beast (14979, suffix 990574) | 150.3 |  |  |  | 150.3 | 142.0 | 150.1 | 139.8 | 147.5 | top |  |
| 17 | Exalted Helmet of the Tiger (14979, suffix 723) | 153.2 |  |  |  | 153.2 | 138.2 | 152.1 | 133.3 | 150.4 | top |  |
| 18 | Ancient Giant's Gaze (284270) | 150.5 |  |  |  | 150.5 | 147.5 | 151.2 | 145.6 | 143.3 | top |  |
| 19 | Eye of Rend (12587) | 134.2 |  |  |  | 134.2 | 151.0 | 135.0 | 135.9 | 138.6 | top |  |
| 20 | Hyperion Helm of the Beast (10388, suffix 990574) | 149.5 |  |  |  | 149.5 | 141.2 | 149.2 | 139.1 | 146.8 | top |  |
| 21 | Imperial Plate Helm (12427) | 130.6 |  |  | 17.5 | 148.1 | 145.7 | 148.6 | 145.1 | 142.9 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 22 | Backwood Helm (18421) | 143.8 |  |  |  | 143.8 | 128.5 | 142.9 | 128.6 | 148.4 | top |  |
| 23 | Commander's Helm of the Beast (10379, suffix 990574) | 147.9 |  |  |  | 147.9 | 139.6 | 147.6 | 137.6 | 145.4 | top |  |
| 24 | Golem Skull Helm (11746) | 147.3 |  |  |  | 147.3 | 141.9 | 147.5 | 142.8 | 146.0 | top |  |
| 25 | Scarlet Executioner's Guise (284086) | 80.6 |  |  |  | 80.6 | 145.9 | 81.3 | 81.1 | 78.1 | top |  |
| 26 | Beaststalker's Cap (16677) | 131.3 |  |  | 11.4 | 142.8 | 130.1 | 141.6 | 128.6 | 145.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Shadowcraft Cap (16707) | 127.0 |  |  | 11.4 | 138.4 | 125.5 | 137.1 | 126.4 | 143.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Savage Gladiator Helm (11729) | 138.0 |  |  |  | 138.0 | 129.8 | 137.5 | 130.9 | 139.4 | unvalued: set not in the sim |  |
| 60 | Blessed Plate Helm (250593) | 99.0 |  |  | 15.7 | 114.7 | 112.5 | 115.3 | 109.8 | 108.5 | set partner |  |
| 104 | Coif of Elements (16667) | 80.7 |  |  | 2.6 | 83.3 | 82.2 | 83.8 | 81.8 | 80.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Wildheart Cowl (16720) | 52.4 |  |  | 12.7 | 65.1 | 64.4 | 65.3 | 65.1 | 64.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Dreadmist Mask (16698) | 42.7 |  |  | 2.6 | 45.4 | 45.5 | 45.6 | 47.3 | 45.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Devout Crown (16693) | 37.1 |  |  | 2.6 | 39.7 | 39.9 | 39.9 | 41.3 | 40.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Magister's Crown (16686) | 31.6 |  |  | 2.6 | 34.2 | 34.3 | 34.4 | 35.2 | 34.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | Twilight Cultist Cowl (20408) | 7.4 |  |  |  | 7.4 | 7.2 | 7.4 | 6.5 | 6.4 | unvalued: set not in the sim |  |
| 200 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (32 of 517 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Amulet of the Darkmoon (19491) | 96.0 |  |  |  | 96.0 | 83.3 | 94.5 | 84.7 | 101.7 | top, guide |  |
| 2 | Horn of Ve'han (275736) | 36.1 |  |  |  | 36.1 | 93.5 | 36.5 | 39.2 | 39.3 | top, current |  |
| 3 | Beads of Ogre Might (22150) | 44.6 |  |  |  | 44.6 | 89.0 | 45.1 | 47.5 | 44.9 | top, guide |  |
| 4 | Star of Mystaria (12103) | 22.2 |  |  |  | 22.2 | 81.4 | 22.8 | 25.6 | 22.6 | top |  |
| 5 | Everstaring Abomination Eye (284097) | 33.1 |  |  |  | 33.1 | 78.9 | 33.6 | 37.2 | 34.2 | top |  |
| 6 | Artifact Seeker's Pendant (277202) | 72.1 |  |  |  | 72.1 | 66.5 | 71.6 | 69.2 | 75.5 | top |  |
| 7 | Pendant of Celerity (22340) | 33.1 |  |  |  | 33.1 | 72.1 | 32.6 | 27.7 | 35.2 | top, guide |  |
| 8 | Nacreous Shell Necklace (22403) | 22.3 |  |  |  | 22.3 | 67.8 | 22.8 | 25.3 | 22.8 | top |  |
| 9 | Scout's Medallion (19534) | 62.0 |  |  |  | 62.0 | 52.8 | 60.8 | 53.4 | 66.6 | top |  |
| 10 | Sentimental Locket (276740) | 21.9 |  |  |  | 21.9 | 66.6 | 22.4 | 23.6 | 21.7 | top |  |
| 11 | Woven Ivy Necklace (19159) | 59.5 |  |  |  | 59.5 | 53.5 | 58.8 | 55.1 | 62.7 | top |  |
| 12 | Conqueror's Medallion (12059) | 59.9 |  |  |  | 59.9 | 56.0 | 59.6 | 58.5 | 62.3 | top |  |
| 13 | Prismatic Pendant of the Beast (12048, suffix 990309) | 55.9 |  |  |  | 55.9 | 51.3 | 55.4 | 53.3 | 58.9 | top |  |
| 14 | Evil Eye Pendant (18381) | 51.5 |  |  |  | 51.5 | 39.5 | 50.0 | 39.8 | 58.8 | top |  |
| 15 | Mark of Fordring (15411) | 55.6 |  |  |  | 55.6 | 51.2 | 55.8 | 55.2 | 58.7 | top, guide |  |
| 16 | Emberfury Talisman (12929) | 52.3 |  |  |  | 52.3 | 50.9 | 52.9 | 53.2 | 56.3 | top |  |
| 17 | Abyssal War Beads (20695) | 51.6 |  |  |  | 51.6 | 51.1 | 51.8 | 54.4 | 53.1 | top |  |
| 18 | Vermilion Necklace of the Beast (12027, suffix 990420) | 51.1 |  |  |  | 51.1 | 47.1 | 50.7 | 49.0 | 53.7 | top |  |
| 19 | Granite Necklace of the Beast (12036, suffix 990420) | 51.1 |  |  |  | 51.1 | 47.1 | 50.7 | 49.0 | 53.7 | top |  |
| 20 | Jungle Necklace of the Beast (12046, suffix 990420) | 51.1 |  |  |  | 51.1 | 47.1 | 50.7 | 49.0 | 53.7 | top |  |
| 21 | Scout's Medallion (19535) | 49.6 |  |  |  | 49.6 | 42.3 | 48.7 | 42.7 | 53.3 | top |  |
| 22 | Will of the Martyr (17044) | 51.1 |  |  |  | 51.1 | 49.9 | 51.2 | 53.0 | 52.1 | top, guide |  |
| 23 | Frostwolf Legionnaire's Pendant (19095) | 49.6 |  |  |  | 49.6 | 49.2 | 49.8 | 52.4 | 51.1 | top |  |
| 24 | Talisman of Evasion (13177) | 46.0 |  |  |  | 46.0 | 32.6 | 44.9 | 36.1 | 52.2 | top |  |
| 25 | Verek's Collar (11755) | 48.2 |  |  |  | 48.2 | 40.6 | 48.0 | 45.8 | 51.7 | top |  |
| 26 | Sunprism Pendant (20649) | 47.5 |  |  |  | 47.5 | 40.1 | 46.6 | 40.4 | 51.1 | top |  |
| 27 | Imperial Jewel (11933) | 48.9 |  |  |  | 48.9 | 47.6 | 49.0 | 50.4 | 49.7 | top |  |
| 28 | Mark of Captivity (287024) | 45.8 |  |  |  | 45.8 | 43.5 | 45.6 | 46.9 | 49.4 | top |  |
| 30 | Obsidian Pendant of the Beast (12035, suffix 990088) | 46.6 |  |  |  | 46.6 | 42.8 | 46.3 | 44.4 | 49.2 | top |  |
| 34 | Strength of Mugamba (19574) | 43.3 |  |  |  | 43.3 | 41.3 | 43.2 | 44.5 | 46.4 | top |  |
| 40 | Medallion of Grand Marshal Morris (13091) | 29.8 |  |  |  | 29.8 | 26.3 | 29.4 | 29.3 | 35.7 | guide |  |
| 60 | Lei of Lilies (1315) | 21.0 |  |  |  | 21.0 | 21.3 | 21.1 | 22.9 | 22.1 | unvalued: unmodelled use |  |

## shoulder (36 of 1751 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defiler's Plate Spaulders (20212) | 194.6 |  |  | 12.7 | 207.4 | 194.2 | 206.7 | 191.8 | 205.2 | top, current | yes |
| 2 | Spaulders of Containment (287022) | 177.9 |  |  |  | 177.9 | 159.6 | 178.6 | 176.0 | 184.9 | top, guide |  |
| 3 | Defiler's Lamellar Spaulders (20184) | 184.1 |  |  |  | 184.1 | 170.8 | 183.4 | 167.6 | 181.4 | top |  |
| 4 | Darkspear Spaulders (272108) | 178.5 |  |  |  | 178.5 | 173.9 | 179.5 | 175.9 | 176.1 | top |  |
| 5 | Pauldrons of Heroism (226867) | 159.7 |  |  | 12.7 | 172.3 | 162.4 | 171.9 | 161.0 | 171.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Spaulders of Heroism (226858) | 159.7 |  |  | 12.7 | 172.3 | 163.0 | 172.0 | 160.7 | 169.5 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Darkspear Epaulets (272106) | 164.8 |  |  |  | 164.8 | 144.5 | 163.2 | 143.7 | 171.0 | top |  |
| 8 | Lightforge Spaulders (16729) | 126.1 |  |  | 2.6 | 128.7 | 164.9 | 129.2 | 123.1 | 124.0 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Defiler's Leather Shoulders (20194) | 145.1 |  |  | 12.7 | 157.9 | 145.0 | 156.8 | 144.9 | 159.9 | top |  |
| 10 | Spaulders of Valor (16733) | 146.7 |  |  | 12.9 | 159.5 | 150.7 | 159.2 | 149.4 | 158.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Darkspear Pauldrons (272105) | 145.7 |  |  |  | 145.7 | 125.7 | 143.9 | 126.8 | 154.4 | top |  |
| 12 | Darkspear Mantle (272107) | 147.0 |  |  |  | 147.0 | 143.4 | 148.0 | 143.8 | 144.2 | top |  |
| 13 | Defiler's Chain Pauldrons (20158) | 128.9 |  |  | 12.7 | 141.6 | 128.9 | 140.4 | 126.8 | 143.5 | top |  |
| 14 | Slamshot Shoulders (13166) | 122.0 |  |  |  | 122.0 | 143.3 | 122.8 | 120.3 | 116.7 | top |  |
| 15 | Ebonsteel Spaulders (12557) | 141.3 |  |  |  | 141.3 | 134.0 | 141.2 | 130.5 | 136.6 | top, guide |  |
| 16 | Defiler's Mail Pauldrons (20203) | 127.0 |  |  | 12.7 | 139.8 | 132.2 | 139.4 | 132.0 | 139.3 | top |  |
| 17 | Savage Gladiator Shoulders (277117) | 94.5 |  |  |  | 94.5 | 138.7 | 95.3 | 95.7 | 92.0 | top, guide: set not in the sim |  |
| 18 | Truestrike Shoulders (12927) | 68.8 |  |  |  | 68.8 | 135.7 | 69.6 | 71.3 | 67.4 | top, guide |  |
| 19 | Defiler's Lizardhide Shoulders (20175) | 128.7 |  |  | 5.7 | 134.5 | 125.3 | 133.9 | 125.7 | 135.1 | top |  |
| 20 | Bile-etched Spaulders (18384) | 127.6 |  |  |  | 127.6 | 122.4 | 127.7 | 121.6 | 124.8 | top |  |
| 21 | Bulky Iron Spaulders (18493) | 125.4 |  |  |  | 125.4 | 120.5 | 125.6 | 120.0 | 123.1 | top |  |
| 22 | Hyperion Pauldrons of the Beast (10390, suffix 990353) | 124.6 |  |  |  | 124.6 | 117.7 | 124.4 | 115.1 | 121.5 | top |  |
| 23 | Bleak Eye Shoulderplates (280075) | 124.3 |  |  |  | 124.3 | 114.8 | 123.7 | 110.6 | 121.6 | top |  |
| 35 | Imperial Plate Shoulders (12428) | 95.2 |  |  | 17.5 | 112.7 | 111.0 | 113.1 | 109.6 | 108.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 38 | Shadowcraft Spaulders (16708) | 95.0 |  |  | 11.4 | 106.4 | 101.6 | 104.9 | 91.3 | 110.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Beaststalker's Mantle (16679) | 96.8 |  |  | 11.4 | 108.3 | 101.3 | 107.8 | 100.2 | 108.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Sentinel's Pauldrons (250577) | 104.7 |  |  |  | 104.7 | 99.7 | 104.7 | 100.3 | 105.5 | guide |  |
| 66 | Stormshroud Shoulders (15058) | 84.5 |  |  | 5.7 | 90.2 | 81.2 | 90.5 | 87.3 | 93.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 72 | Blessed Plate Pauldrons (250586) | 72.9 |  |  | 15.7 | 88.7 | 87.4 | 89.1 | 85.0 | 83.7 | set partner |  |
| 82 | Defias Enforcer's Shoulderpads (276741) | 83.6 |  |  |  | 83.6 | 80.8 | 83.9 | 84.3 | 84.7 | unvalued: set not in the sim |  |
| 95 | Pauldrons of Elements (16669) | 74.1 |  |  | 2.6 | 76.7 | 75.3 | 77.0 | 75.0 | 73.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Wildheart Spaulders (16718) | 35.2 |  |  | 12.7 | 47.9 | 47.8 | 48.1 | 47.9 | 46.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Dreadmist Mantle (16701) | 39.2 |  |  | 2.6 | 41.8 | 42.0 | 42.1 | 43.7 | 42.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Magister's Mantle (16689) | 21.7 |  |  | 2.6 | 24.4 | 24.3 | 24.5 | 24.7 | 24.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Devout Mantle (16695) | 16.7 |  |  | 2.6 | 19.4 | 19.3 | 19.5 | 19.3 | 18.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 199 | Twilight Cultist Mantle (20406) | 6.8 |  |  |  | 6.8 | 6.6 | 6.8 | 6.0 | 5.9 | unvalued: set not in the sim |  |

## back (27 of 1100 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 56.1 |  |  |  | 56.1 | 100.2 | 56.6 | 58.5 | 55.8 | top, current |  |
| 2 | Stalwart Cloak (272415) | 49.9 |  |  |  | 49.9 | 95.4 | 50.6 | 52.5 | 49.1 | top, guide |  |
| 3 | Shifting Cloak (18511) | 83.9 |  |  |  | 83.9 | 67.3 | 82.5 | 69.7 | 89.3 | top, guide |  |
| 4 | Stoneskin Gargoyle Cape (13397) | 78.4 |  |  |  | 78.4 | 72.9 | 78.0 | 74.3 | 80.4 | top, guide |  |
| 5 | Deathguard's Cloak (20068) | 76.8 |  |  |  | 76.8 | 72.1 | 76.5 | 74.6 | 78.2 | top |  |
| 6 | Fel Cape (279269) | 68.9 |  |  |  | 68.9 | 66.3 | 69.4 | 71.0 | 73.1 | top, guide |  |
| 7 | Predator's Shroud (287044) | 70.1 |  |  |  | 70.1 | 64.2 | 69.5 | 65.8 | 73.0 | top |  |
| 8 | Shadow Prowler's Cloak (22269) | 67.9 |  |  |  | 67.9 | 57.9 | 66.7 | 57.8 | 72.0 | top, guide |  |
| 9 | Cape of the Black Baron (13340) | 66.3 |  |  |  | 66.3 | 55.7 | 65.1 | 55.1 | 69.2 | top |  |
| 10 | Chromatic Cloak (18509) | 64.3 |  |  |  | 64.3 | 63.9 | 65.2 | 64.6 | 67.6 | top |  |
| 11 | Pale Moon Cloak (18734) | 52.9 |  |  |  | 52.9 | 65.9 | 53.2 | 55.1 | 53.4 | top |  |
| 12 | Phantasmal Cloak (18689) | 64.2 |  |  |  | 64.2 | 63.0 | 64.4 | 64.8 | 63.6 | top |  |
| 13 | Cloak of the Tidemistress (276737) | 41.5 |  |  |  | 41.5 | 64.4 | 42.0 | 43.5 | 41.3 | top, guide |  |
| 14 | The Emperor's New Cape (11930) | 60.5 |  |  |  | 60.5 | 55.8 | 60.0 | 57.4 | 63.4 | top |  |
| 15 | Cloak of Flames (3475) | 16.4 |  |  |  | 16.4 | 63.0 | 17.1 | 16.9 | 15.2 | top |  |
| 16 | Shroud of Domination (22337) | 61.4 |  |  |  | 61.4 | 59.8 | 61.5 | 62.3 | 61.6 | top |  |
| 17 | Horseman's Unyielding Shroud (284100) | 59.6 |  |  |  | 59.6 | 58.5 | 59.7 | 61.4 | 60.2 | top, unvalued: set not in the sim |  |
| 18 | Arcanoweave Cloak (272411) | 14.5 |  |  |  | 14.5 | 59.5 | 14.9 | 15.5 | 13.5 | top |  |
| 19 | Blackveil Cape (11626) | 56.5 |  |  |  | 56.5 | 47.0 | 55.4 | 46.2 | 59.4 | top |  |
| 20 | Master's Cloak of the Beast (10249, suffix 990420) | 55.6 |  |  |  | 55.6 | 51.6 | 55.3 | 53.0 | 57.6 | top |  |
| 21 | Adventurer's Cape of the Beast (10258, suffix 990420) | 55.6 |  |  |  | 55.6 | 51.6 | 55.3 | 53.0 | 57.6 | top |  |
| 22 | Masterwork Cape of the Beast (10267, suffix 990420) | 55.6 |  |  |  | 55.6 | 51.6 | 55.3 | 53.0 | 57.6 | top |  |
| 23 | Supreme Cape of the Beast (15437, suffix 990420) | 55.6 |  |  |  | 55.6 | 51.6 | 55.3 | 53.0 | 57.6 | top |  |
| 24 | Blisterbane Wrap (12552) | 51.8 |  |  |  | 51.8 | 42.4 | 50.6 | 41.4 | 55.2 | top |  |
| 25 | Armswake Cloak (13203) | 52.6 |  |  |  | 52.6 | 52.2 | 52.8 | 54.9 | 53.5 | top |  |
| 26 | Frostwolf Legionnaire's Cloak (19083) | 52.2 |  |  |  | 52.2 | 51.3 | 52.4 | 53.7 | 52.6 | top |  |
| 37 | Redoubt Cloak (18495) | 47.4 |  |  |  | 47.4 | 45.1 | 47.2 | 48.4 | 51.9 | guide |  |

## chest (37 of 2444 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Heroism (226862) | 224.3 |  |  | 12.7 | 237.0 | 271.3 | 237.2 | 225.2 | 232.2 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Breastplate of the Chromatic Flight (12895) | 242.3 |  |  |  | 242.3 | 229.8 | 242.1 | 225.8 | 240.9 | top, guide |  |
| 3 | Chestguard of Heroism (226872) | 228.8 |  |  | 12.7 | 241.5 | 228.1 | 241.0 | 227.7 | 241.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Onyxia Scale Breastplate (15141) | 206.8 |  |  |  | 206.8 | 193.8 | 206.8 | 190.9 | 206.7 | top |  |
| 5 | Savage Gladiator Chain (11726) | 200.3 |  |  |  | 200.3 | 185.1 | 200.0 | 188.5 | 204.9 | top, guide: set not in the sim |  |
| 6 | Breastplate of Valor (16730) | 189.2 |  |  | 12.9 | 202.0 | 193.4 | 202.0 | 190.7 | 196.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Burnished Pridescales (280073) | 150.8 |  |  |  | 150.8 | 193.6 | 151.9 | 146.8 | 142.4 | top, guide |  |
| 8 | Furbolg Rib Protector (280084) | 134.2 |  |  |  | 134.2 | 189.4 | 133.6 | 120.9 | 135.0 | top |  |
| 9 | Timbermaw Tunic (252484) | 176.7 |  |  |  | 176.7 | 158.6 | 175.6 | 161.4 | 181.6 | top |  |
| 10 | Silithid Queen's Husk (286590) | 176.3 |  |  |  | 176.3 | 171.4 | 177.3 | 171.6 | 172.0 | top |  |
| 11 | Ornate Adamantium Breastplate (15413) | 176.4 |  |  |  | 176.4 | 170.6 | 176.9 | 167.8 | 171.5 | top, guide |  |
| 12 | Kromcrush's Chestplate (18503) | 176.5 |  |  |  | 176.5 | 169.9 | 176.9 | 167.1 | 171.4 | top |  |
| 13 | Dawn Armor (252483) | 158.1 |  |  |  | 158.1 | 176.7 | 155.8 | 130.9 | 167.1 | top, guide |  |
| 14 | Ogre Forged Hauberk (18530) | 172.5 |  |  |  | 172.5 | 155.6 | 171.5 | 155.7 | 176.4 | top |  |
| 15 | Breastplate of Bloodthirst (12757) | 168.3 |  |  |  | 168.3 | 155.1 | 168.9 | 165.7 | 175.2 | top |  |
| 16 | Enchanted Thorium Breastplate (12618) | 172.7 |  |  |  | 172.7 | 167.5 | 173.2 | 167.1 | 170.0 | top, guide |  |
| 17 | Hyperion Armor of the Beast (10384, suffix 990594) | 169.5 |  |  |  | 169.5 | 160.3 | 169.3 | 156.8 | 165.2 | top |  |
| 18 | Exalted Harness of the Beast (14975, suffix 990594) | 169.5 |  |  |  | 169.5 | 160.3 | 169.3 | 156.8 | 165.2 | top |  |
| 19 | Lightforge Breastplate (16726) | 165.7 |  |  | 2.6 | 168.3 | 164.7 | 169.2 | 163.2 | 162.0 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Carapace of Anub'shiah (11678) | 169.1 |  |  |  | 169.1 | 160.4 | 168.9 | 157.8 | 165.2 | top |  |
| 21 | Skul's Cold Embrace (13394) | 168.3 |  |  |  | 168.3 | 163.3 | 168.7 | 162.5 | 163.9 | top |  |
| 22 | Hydralick Armor (13067) | 167.0 |  |  |  | 167.0 | 162.0 | 167.4 | 157.0 | 162.1 | top |  |
| 23 | Beaststalker's Tunic (16674) | 152.7 |  |  | 11.4 | 164.1 | 149.7 | 162.9 | 147.5 | 165.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Imperial Plate Chest (12422) | 143.9 |  |  | 17.5 | 161.4 | 158.8 | 162.0 | 156.9 | 154.5 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 27 | Cutthroat Chestguard (276739) | 117.5 |  |  |  | 117.5 | 161.2 | 118.4 | 118.5 | 114.3 | top |  |
| 32 | Shadowcraft Tunic (16721) | 123.5 |  |  | 11.4 | 134.9 | 154.8 | 133.4 | 118.1 | 139.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Blessed Plate Chest (250594) | 133.4 |  |  | 15.7 | 149.1 | 145.9 | 149.7 | 142.8 | 141.2 | set partner |  |
| 49 | Defias Enforcer's Chest (287020) | 133.8 |  |  |  | 133.8 | 118.4 | 132.2 | 118.4 | 137.9 | unvalued: set not in the sim |  |
| 65 | Bloodmail Hauberk (14611) | 114.1 |  |  | 15.8 | 129.9 | 122.4 | 130.2 | 124.7 | 127.2 | set partner |  |
| 108 | Stormshroud Armor (15056) | 93.1 |  |  | 5.7 | 98.8 | 86.3 | 99.2 | 92.7 | 103.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 140 | Vest of Elements (16666) | 77.3 |  |  | 2.6 | 80.0 | 78.6 | 80.4 | 76.7 | 75.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Dragonscale Breastplate (8367) | 65.7 |  |  |  | 65.7 | 68.4 | 66.6 | 62.7 | 61.7 | unvalued: unmodelled use |  |
| 182 | Wildheart Vest (16706) | 48.7 |  |  | 12.7 | 61.4 | 61.4 | 61.7 | 61.5 | 60.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 189 | Dreadmist Robe (16700) | 55.5 |  |  | 2.6 | 58.1 | 57.4 | 58.2 | 59.5 | 58.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 213 | Devout Robe (16690) | 39.2 |  |  | 2.6 | 41.8 | 41.9 | 42.0 | 43.1 | 41.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Magister's Robes (16688) | 31.8 |  |  | 2.6 | 34.5 | 34.4 | 34.6 | 35.0 | 34.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 263 | Twilight Cultist Robe (20407) | 9.0 |  |  |  | 9.0 | 8.8 | 9.1 | 7.9 | 7.8 | unvalued: set not in the sim |  |

## wrist (34 of 1519 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Berserker Bracers (19578) | 126.6 |  |  |  | 126.6 | 119.2 | 126.3 | 118.8 | 124.8 | top, current |  |
| 2 | Spike Crested Bracers (280061) | 78.3 |  |  |  | 78.3 | 117.8 | 79.0 | 77.8 | 74.8 | top, guide |  |
| 3 | Gargantuan Wristguards (280010) | 81.3 |  |  |  | 81.3 | 116.3 | 82.0 | 80.7 | 77.7 | top, guide |  |
| 4 | Bracers of Heroism (226863) | 103.1 |  |  | 12.7 | 115.8 | 111.3 | 115.8 | 110.9 | 113.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Wristguards of Heroism (226865) | 99.4 |  |  | 12.7 | 112.1 | 108.1 | 112.1 | 108.5 | 111.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Battleborn Armbraces (12936) | 68.7 |  |  |  | 68.7 | 110.5 | 69.6 | 66.1 | 67.3 | top, guide |  |
| 7 | Berserker Bracers (19580) | 109.4 |  |  |  | 109.4 | 103.0 | 109.2 | 102.6 | 107.9 | top |  |
| 8 | Forest Stalker's Bracers (19587) | 104.2 |  |  |  | 104.2 | 91.1 | 102.8 | 91.3 | 108.3 | top |  |
| 9 | Bracers of Valor (16735) | 87.3 |  |  | 12.9 | 100.2 | 96.7 | 100.2 | 96.8 | 99.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Blackmist Armguards (12966) | 53.6 |  |  |  | 53.6 | 98.7 | 54.2 | 56.7 | 53.6 | top |  |
| 11 | Vigorsteel Vambraces (13951) | 89.6 |  |  |  | 89.6 | 98.7 | 89.6 | 84.6 | 88.6 | top |  |
| 12 | Slashclaw Bracers (13211) | 57.7 |  |  |  | 57.7 | 98.5 | 57.7 | 53.6 | 57.4 | top, guide |  |
| 13 | Time-Forgotten Bindings (287041) | 51.2 |  |  |  | 51.2 | 96.6 | 51.9 | 53.2 | 49.9 | top |  |
| 14 | Vambraces of the Sadist (13400) | 94.5 |  |  |  | 94.5 | 90.4 | 95.0 | 92.0 | 94.3 | top, guide |  |
| 15 | Forest Stalker's Bracers (19589) | 90.7 |  |  |  | 90.7 | 79.1 | 89.4 | 79.1 | 94.4 | top |  |
| 16 | Black Steel Bindings (22205) | 93.7 |  |  |  | 93.7 | 88.0 | 93.5 | 87.2 | 92.5 | top, guide |  |
| 17 | Fel Hardened Bracers (18754) | 90.6 |  |  |  | 90.6 | 87.9 | 90.8 | 88.5 | 89.1 | top |  |
| 18 | Beaststalker's Bindings (16681) | 75.0 |  |  | 11.4 | 86.5 | 76.9 | 85.5 | 75.5 | 88.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Gordok Bracers of Power (18533) | 87.5 |  |  |  | 87.5 | 85.4 | 87.9 | 85.0 | 83.9 | top |  |
| 20 | Emberplate Armguards of the Bear (11767, suffix 1206) | 81.5 |  |  |  | 81.5 | 82.1 | 82.2 | 79.3 | 78.3 | top |  |
| 20 | Emberplate Armguards of the Tiger (11767, suffix 696) | 87.8 |  |  |  | 87.8 | 81.8 | 87.6 | 76.7 | 86.0 | top |  |
| 21 | Scarlet Forgemaster's Bindings (284091) | 87.3 |  |  |  | 87.3 | 80.0 | 86.7 | 77.7 | 86.6 | top |  |
| 22 | Lightforge Bracers (16722) | 83.6 |  |  | 2.6 | 86.3 | 82.0 | 86.2 | 81.2 | 84.6 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Officer's Wristguards (250581) | 85.6 |  |  |  | 85.6 | 80.4 | 85.4 | 79.8 | 84.4 | top |  |
| 24 | Blessed Plate Bracers (250590) | 66.6 |  |  | 15.7 | 82.3 | 80.8 | 82.6 | 80.3 | 79.3 | top |  |
| 25 | Imperial Plate Bracers (12425) | 63.9 |  |  | 17.5 | 81.4 | 80.2 | 81.6 | 79.8 | 78.8 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 26 | Bracers of the Eclipse (18375) | 79.2 |  |  |  | 79.2 | 71.8 | 78.5 | 72.8 | 81.3 | top |  |
| 27 | Wristguards of Renown (22204) | 77.8 |  |  |  | 77.8 | 70.7 | 77.1 | 71.7 | 80.1 | top |  |
| 30 | Shadowcraft Bracers (16710) | 64.0 |  |  | 11.4 | 75.4 | 66.0 | 74.3 | 65.3 | 78.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Bindings of Elements (16671) | 34.8 |  |  | 2.6 | 37.4 | 50.9 | 37.7 | 37.2 | 35.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Wildheart Bracers (16714) | 20.5 |  |  | 12.7 | 33.2 | 32.5 | 33.2 | 32.2 | 32.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Dreadmist Bracers (16703) | 26.1 |  |  | 2.6 | 28.8 | 29.0 | 28.9 | 30.3 | 29.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Devout Bracers (16697) | 19.6 |  |  | 2.6 | 22.3 | 22.4 | 22.4 | 23.2 | 22.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Magister's Bindings (16683) | 18.7 |  |  | 2.6 | 21.4 | 20.7 | 21.4 | 21.2 | 21.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (40 of 1883 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Raider Gauntlets (272095) | 177.8 |  |  |  | 177.8 | 167.5 | 177.5 | 166.8 | 175.1 | top, current | yes |
| 2 | Gauntlets of Heroism (226861) | 146.4 |  |  | 12.7 | 159.1 | 153.8 | 159.8 | 156.2 | 157.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Voone's Vice Grips (13963) | 90.6 |  |  |  | 90.6 | 152.9 | 90.8 | 86.5 | 90.5 | top, guide |  |
| 4 | Raider Gauntlets (272096) | 151.6 |  |  |  | 151.6 | 142.4 | 151.2 | 141.6 | 149.3 | top |  |
| 5 | Raider Gloves (272099) | 145.0 |  |  |  | 145.0 | 127.1 | 143.1 | 127.4 | 151.3 | top |  |
| 6 | Heavy Thorium Gauntlets (279264) | 150.0 |  |  |  | 150.0 | 142.7 | 150.0 | 144.2 | 150.6 | top, guide |  |
| 7 | Handguards of Heroism (226870) | 136.0 |  |  | 12.7 | 148.7 | 139.4 | 148.9 | 143.1 | 148.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Edgemaster's Handguards (14551) | 119.5 |  | 19.3 |  | 138.8 | 121.1 | 139.3 | 134.5 | 144.7 | top, guide |  |
| 9 | Stronghold Gauntlets (12639) | 134.6 |  |  |  | 134.6 | 124.5 | 134.9 | 129.8 | 134.3 | top, guide |  |
| 10 | Reiver Claws (13162) | 132.9 |  |  |  | 132.9 | 128.3 | 133.6 | 130.1 | 131.6 | top, guide |  |
| 11 | Gauntlets of Valor (16737) | 119.6 |  |  | 12.9 | 132.5 | 126.8 | 132.5 | 126.3 | 130.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Raider Gloves (272100) | 123.7 |  |  |  | 123.7 | 108.3 | 122.1 | 108.5 | 129.0 | top |  |
| 13 | Mourning Handguards (279257) | 125.5 |  |  |  | 125.5 | 112.3 | 124.2 | 110.8 | 128.5 | top |  |
| 14 | Officer's Gloves (250551) | 126.8 |  |  |  | 126.8 | 119.1 | 126.5 | 117.8 | 124.7 | top |  |
| 15 | Octofinger Gauntlets (280086) | 96.9 |  |  |  | 96.9 | 126.8 | 97.5 | 92.9 | 93.7 | top, guide |  |
| 16 | Boneclenched Gauntlets (14525) | 126.3 |  |  |  | 126.3 | 121.6 | 126.5 | 122.4 | 125.3 | top |  |
| 17 | Timbermaw Brawlers (19049) | 118.2 |  |  |  | 118.2 | 107.2 | 117.2 | 108.7 | 121.0 | top |  |
| 18 | Death Grips (18722) | 100.9 |  |  |  | 100.9 | 120.4 | 101.5 | 96.3 | 94.7 | top |  |
| 19 | Gordok's Handguards (18366) | 119.4 |  |  |  | 119.4 | 114.8 | 120.0 | 115.7 | 117.7 | top |  |
| 20 | Bloodmail Gauntlets (14615) | 102.2 |  |  | 15.8 | 118.0 | 113.7 | 118.5 | 116.6 | 118.9 | top |  |
| 21 | Clutchmother's Guards (286618) | 72.1 |  |  |  | 72.1 | 117.1 | 72.9 | 71.6 | 68.0 | top |  |
| 22 | Storm Gauntlets (12632) | 49.7 | 20.8 |  |  | 70.5 | 115.4 | 71.2 | 70.5 | 67.6 | top |  |
| 23 | Sentinel's Gloves (250552) | 113.2 |  |  |  | 113.2 | 107.9 | 113.2 | 109.4 | 115.1 | top |  |
| 24 | Gloves of the Dawn (19057) | 113.9 |  |  |  | 113.9 | 111.2 | 114.4 | 110.3 | 108.9 | top |  |
| 25 | Fists of Phalanx (11745) | 112.0 |  |  |  | 112.0 | 109.2 | 112.4 | 108.8 | 107.4 | top |  |
| 26 | Stonegrip Gauntlets (13072) | 111.1 |  |  |  | 111.1 | 106.0 | 111.2 | 106.7 | 111.8 | top |  |
| 28 | Gauntlets of Deftness (22410) | 109.6 |  |  |  | 109.6 | 96.7 | 108.3 | 93.6 | 111.0 | top |  |
| 31 | Imperial Plate Gauntlets (250589) | 92.6 |  |  | 17.5 | 110.0 | 108.4 | 110.4 | 107.7 | 106.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 39 | Shadowcraft Gloves (16712) | 92.3 |  |  | 11.4 | 103.8 | 94.1 | 102.8 | 94.5 | 106.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Lightforge Gauntlets (16724) | 96.4 |  |  | 2.6 | 99.0 | 97.0 | 99.4 | 95.5 | 94.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Beaststalker's Gloves (16676) | 84.7 |  |  | 11.4 | 96.1 | 87.1 | 95.3 | 85.3 | 97.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Stormshroud Gloves (21278) | 48.0 |  |  | 5.7 | 53.7 | 95.8 | 54.4 | 53.5 | 54.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 67 | Blessed Plate Gauntlet (250588) | 78.2 |  |  | 15.7 | 93.9 | 93.0 | 94.3 | 92.0 | 90.3 | set partner |  |
| 78 | Savage Gladiator Grips (11730) | 90.2 |  |  |  | 90.2 | 84.0 | 89.8 | 83.7 | 90.6 | unvalued: set not in the sim |  |
| 85 | Dreadmist Wraps (16705) | 39.2 |  |  | 2.6 | 41.8 | 87.5 | 42.4 | 45.2 | 42.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Gauntlets of Elements (16672) | 40.3 |  |  | 2.6 | 42.9 | 83.3 | 43.6 | 42.2 | 39.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Gloves of Holy Might (867) | 49.5 |  |  |  | 49.5 | 45.8 | 49.8 | 48.0 | 51.4 | guide |  |
| 185 | Magister's Gloves (16684) | 24.3 |  |  | 2.6 | 27.0 | 27.0 | 27.1 | 27.8 | 27.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Devout Gloves (16692) | 23.9 |  |  | 2.6 | 26.6 | 26.6 | 26.7 | 27.4 | 26.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 194 | Wildheart Gloves (16717) | 13.1 |  |  | 12.7 | 25.8 | 25.5 | 25.9 | 24.4 | 24.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (37 of 1758 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Valiant's Waistguard (272403) | 166.0 |  |  |  | 166.0 | 148.9 | 164.4 | 146.1 | 167.1 | top, guide |  |
| 2 | Brigam Girdle (13142) | 119.1 |  |  |  | 119.1 | 162.7 | 120.0 | 119.1 | 115.0 | top, current |  |
| 3 | Waistguard of Heroism (226866) | 136.5 |  |  | 12.7 | 149.2 | 141.8 | 149.0 | 142.7 | 150.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Belt of Heroism (226864) | 135.8 |  |  | 12.7 | 148.5 | 140.2 | 148.1 | 139.0 | 146.6 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Defiler's Plate Girdle (20204) | 132.9 |  |  | 12.7 | 145.6 | 140.4 | 146.3 | 142.2 | 144.3 | top |  |
| 6 | Belt of Valor (16736) | 125.6 |  |  | 12.9 | 138.5 | 130.0 | 138.0 | 130.1 | 139.3 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Handcrafted Mastersmith Girdle (13502) | 134.4 |  |  |  | 134.4 | 126.1 | 134.1 | 122.2 | 129.9 | top, guide |  |
| 8 | Officer's Waistguard (250571) | 124.8 |  |  |  | 124.8 | 116.8 | 124.4 | 115.9 | 123.7 | top, guide |  |
| 9 | Bloodmail Belt (14614) | 107.2 |  |  | 15.8 | 123.0 | 114.1 | 122.3 | 114.0 | 124.1 | top |  |
| 10 | Defiler's Chain Girdle (20150) | 108.9 |  |  | 12.7 | 121.7 | 116.8 | 122.2 | 120.3 | 122.6 | top |  |
| 11 | Omokk's Girth Restrainer (13959) | 122.0 |  |  |  | 122.0 | 117.0 | 122.6 | 118.6 | 120.8 | top, guide |  |
| 12 | Defiler's Lamellar Girdle (20177) | 119.8 |  |  |  | 119.8 | 114.7 | 120.4 | 115.7 | 118.1 | top |  |
| 13 | Might of the Timbermaw (19044) | 116.5 |  |  |  | 116.5 | 105.6 | 115.6 | 107.3 | 119.6 | top |  |
| 14 | Frostwolf Plate Belt (19087) | 118.8 |  |  |  | 118.8 | 112.0 | 118.6 | 110.6 | 116.0 | top |  |
| 15 | Marksman's Girdle (22232) | 86.7 |  |  |  | 86.7 | 118.4 | 85.5 | 70.8 | 88.4 | top |  |
| 16 | Cliff Walker's Cinch (260184) | 117.9 |  |  |  | 117.9 | 110.7 | 117.6 | 109.6 | 115.9 | top |  |
| 17 | Sentinel's Waistguard (250572) | 112.5 |  |  |  | 112.5 | 107.1 | 112.4 | 108.9 | 114.2 | top, guide |  |
| 18 | Blackmaw Chain Belt (280067) | 110.3 |  |  |  | 110.3 | 93.4 | 109.0 | 94.7 | 113.7 | top |  |
| 19 | Warpwood Binding (18393) | 107.5 |  |  |  | 107.5 | 96.1 | 106.9 | 97.0 | 111.7 | top |  |
| 20 | Defiler's Leather Girdle (20190) | 96.9 |  |  | 12.7 | 109.6 | 104.8 | 110.1 | 108.4 | 111.0 | top |  |
| 21 | Lightforge Belt (16723) | 86.2 |  |  | 2.6 | 88.8 | 109.9 | 89.4 | 86.8 | 84.5 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Goregasher Support (275623) | 107.9 |  |  |  | 107.9 | 106.5 | 108.4 | 106.6 | 104.5 | top |  |
| 23 | Rainbow Girdle (13384) | 108.3 |  |  |  | 108.3 | 101.6 | 108.1 | 100.0 | 106.1 | top |  |
| 24 | Girdle of the Dawn (19051) | 107.3 |  |  |  | 107.3 | 104.7 | 107.7 | 104.4 | 103.1 | top |  |
| 25 | Defiler's Plate Girdle (20205) | 106.0 |  |  |  | 106.0 | 101.5 | 106.5 | 102.9 | 105.3 | top |  |
| 28 | Shadowcraft Belt (16713) | 90.9 |  |  | 11.4 | 102.3 | 92.7 | 101.4 | 93.2 | 105.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Imperial Plate Belt (12424) | 84.1 |  |  | 17.5 | 101.6 | 100.1 | 102.0 | 99.9 | 98.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 37 | Blessed Plate Belt (250592) | 83.8 |  |  | 15.7 | 99.6 | 97.4 | 99.9 | 96.3 | 95.4 | set partner |  |
| 40 | Girdle of Extracted Answers (276742) | 95.8 |  |  |  | 95.8 | 94.4 | 96.3 | 94.5 | 92.6 | guide |  |
| 52 | Beaststalker's Belt (16680) | 80.9 |  |  | 11.4 | 92.4 | 85.0 | 91.8 | 83.9 | 92.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Defiler's Mail Girdle (20195) | 74.8 |  |  | 12.7 | 87.5 | 84.4 | 88.0 | 86.3 | 88.6 | set partner |  |
| 111 | Defiler's Lizardhide Girdle (20171) | 62.7 |  |  | 5.7 | 68.5 | 65.3 | 68.9 | 67.3 | 70.0 | set partner |  |
| 130 | Cord of Elements (16673) | 58.0 |  |  | 2.6 | 60.6 | 58.7 | 60.8 | 58.4 | 58.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Wildheart Belt (16716) | 30.6 |  |  | 12.7 | 43.3 | 43.3 | 43.5 | 43.8 | 42.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Dreadmist Belt (16702) | 29.3 |  |  | 2.6 | 31.9 | 31.7 | 32.0 | 32.8 | 32.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Magister's Belt (16685) | 20.5 |  |  | 2.6 | 23.1 | 22.7 | 23.2 | 23.2 | 22.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Devout Belt (16696) | 14.6 |  |  | 2.6 | 17.3 | 17.2 | 17.3 | 17.4 | 17.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (37 of 2102 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Plate Legguards (22651) | 232.2 |  |  |  | 232.2 | 271.0 | 233.6 | 229.9 | 228.1 | top, current |  |
| 2 | Titanic Leggings (22385) | 180.2 |  |  |  | 180.2 | 263.5 | 181.7 | 175.0 | 173.8 | top, guide |  |
| 3 | Handcrafted Mastersmith Leggings (13498) | 243.1 |  |  |  | 243.1 | 222.4 | 244.0 | 236.3 | 245.0 | top, guide |  |
| 4 | Legguards of Heroism (226868) | 226.2 |  |  | 12.7 | 238.9 | 231.7 | 239.6 | 232.3 | 236.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Legplates of Valor (16732) | 226.7 |  |  | 12.9 | 239.6 | 227.6 | 239.5 | 225.8 | 235.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Azerothium Legplates (279265) | 236.8 |  |  |  | 236.8 | 222.4 | 236.2 | 220.7 | 234.2 | top, guide |  |
| 7 | Outrider's Chain Leggings (22673) | 204.8 |  |  |  | 204.8 | 224.7 | 203.0 | 179.5 | 212.2 | top |  |
| 8 | Cloudkeeper Legplates (14554) | 214.9 |  |  |  | 214.9 | 199.5 | 214.0 | 196.4 | 212.5 | top |  |
| 9 | Legplates of Heroism (226859) | 196.9 |  |  | 12.7 | 209.6 | 198.4 | 209.3 | 195.9 | 204.9 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Outrider's Leather Pants (22740) | 189.9 |  |  |  | 189.9 | 169.5 | 188.2 | 172.0 | 199.1 | top |  |
| 11 | Legplates of Reinforced Crystal (280024) | 184.5 |  |  |  | 184.5 | 179.0 | 185.4 | 180.6 | 181.2 | top, guide |  |
| 12 | Legguards of the Chromatic Defier (12903) | 181.2 |  |  |  | 181.2 | 161.5 | 179.2 | 157.3 | 184.8 | top |  |
| 13 | Legplates of Vigilance (22328) | 141.9 |  |  |  | 141.9 | 181.0 | 142.3 | 137.1 | 142.7 | top, guide |  |
| 14 | Direwing Legguards (13075) | 176.4 |  |  |  | 176.4 | 164.6 | 175.8 | 161.2 | 172.9 | top |  |
| 15 | Eldritch Reinforced Legplates (18380) | 172.3 |  |  |  | 172.3 | 167.1 | 173.2 | 168.1 | 169.0 | top |  |
| 16 | Enchanted Thorium Leggings (12619) | 169.6 |  |  |  | 169.6 | 164.0 | 170.0 | 164.4 | 167.2 | top |  |
| 17 | Lightforge Legplates (16728) | 165.3 |  |  | 2.6 | 167.9 | 159.4 | 167.8 | 156.8 | 163.1 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Warmaster Legguards (12935) | 167.3 |  |  |  | 167.3 | 150.4 | 167.5 | 155.3 | 163.1 | top |  |
| 19 | Reinforced Muck Protectors (279902) | 166.1 |  |  |  | 166.1 | 160.6 | 166.4 | 161.1 | 163.9 | top |  |
| 20 | Warbear Woolies (15065) | 155.7 |  |  |  | 155.7 | 141.5 | 154.4 | 143.5 | 159.3 | top |  |
| 21 | Outrider's Lizardhide Pants (22741) | 157.4 |  |  |  | 157.4 | 148.8 | 157.1 | 151.1 | 158.2 | top |  |
| 22 | Hyperion Legplates of the Tiger (10389, suffix 723) | 157.7 |  |  |  | 157.7 | 142.6 | 156.6 | 137.2 | 154.2 | top |  |
| 23 | Imperial Plate Leggings (12429) | 138.7 |  |  | 17.5 | 156.1 | 153.7 | 156.7 | 152.7 | 150.3 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 25 | Bloodmail Legguards (14612) | 137.9 |  |  | 15.8 | 153.7 | 144.4 | 153.1 | 144.1 | 153.5 | set partner |  |
| 27 | Savage Gladiator Leggings (11728) | 151.4 |  |  |  | 151.4 | 138.7 | 150.4 | 138.4 | 153.2 | unvalued: set not in the sim |  |
| 31 | Plaguehound Leggings (18736) | 124.3 |  |  |  | 124.3 | 150.7 | 122.5 | 104.6 | 129.9 | top |  |
| 34 | Beaststalker's Pants (16678) | 134.2 |  |  | 11.4 | 145.7 | 128.2 | 143.9 | 124.4 | 147.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Blademaster Leggings (12963) | 107.5 |  |  |  | 107.5 | 136.1 | 107.9 | 100.1 | 110.3 | guide |  |
| 45 | Blessed Plate Leggings (250591) | 118.3 |  |  | 15.7 | 134.0 | 132.7 | 134.7 | 131.2 | 128.6 | set partner |  |
| 49 | Shadowcraft Pants (16709) | 115.2 |  |  | 11.4 | 126.6 | 111.0 | 124.8 | 109.8 | 131.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Defias Enforcer's Legguards (276746) | 87.5 |  |  |  | 87.5 | 123.0 | 87.0 | 72.3 | 89.5 | unvalued: set not in the sim |  |
| 94 | Stormshroud Pants (15057) | 90.1 |  |  | 5.7 | 95.9 | 83.5 | 96.3 | 90.1 | 101.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 121 | Wildheart Kilt (16719) | 76.4 |  |  | 12.7 | 89.0 | 87.8 | 89.3 | 89.7 | 88.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Magister's Leggings (16687) | 40.7 |  |  | 2.6 | 43.4 | 84.3 | 44.0 | 46.1 | 43.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Kilt of Elements (16668) | 56.4 |  |  | 2.6 | 59.1 | 57.7 | 59.3 | 55.3 | 54.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Dreadmist Leggings (16699) | 42.9 |  |  | 2.6 | 45.5 | 45.7 | 45.8 | 47.4 | 46.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 189 | Devout Skirt (16694) | 35.8 |  |  | 2.6 | 38.4 | 38.5 | 38.6 | 39.7 | 38.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (37 of 1754 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleboots of Heroism (226857) | 148.9 |  |  | 12.7 | 161.6 | 204.5 | 162.6 | 160.7 | 156.3 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Furbolg Berserker's Boots (287033) | 186.4 |  |  |  | 186.4 | 166.4 | 187.0 | 179.1 | 189.0 | top, guide |  |
| 3 | Sabatons of Heroism (226871) | 145.9 |  |  | 12.7 | 158.5 | 187.7 | 159.4 | 157.7 | 155.4 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Defiler's Plate Greaves (20208) | 143.1 |  |  | 12.7 | 155.9 | 146.2 | 155.4 | 143.7 | 153.1 | top |  |
| 5 | Bloodmail Boots (14616) | 98.3 |  |  | 15.8 | 114.1 | 153.3 | 114.2 | 108.7 | 113.0 | top |  |
| 6 | Boots of Valor (16734) | 129.0 |  |  | 12.9 | 141.9 | 136.7 | 142.0 | 136.1 | 139.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Ribsteel Footguards (13259) | 141.5 |  |  |  | 141.5 | 133.8 | 141.3 | 132.2 | 139.2 | top, guide |  |
| 8 | Depleted Thorium Sabatons (279263) | 140.1 |  |  |  | 140.1 | 137.9 | 140.8 | 137.3 | 134.6 | top |  |
| 9 | Drudge Boots (21532) | 136.7 |  |  |  | 136.7 | 125.7 | 135.7 | 126.6 | 140.6 | top |  |
| 10 | Sapphiron's Scale Boots (13070) | 135.1 |  |  |  | 135.1 | 127.5 | 134.8 | 125.8 | 132.4 | top, guide |  |
| 11 | Defiler's Lamellar Greaves (20181) | 134.7 |  |  |  | 134.7 | 125.0 | 134.2 | 121.7 | 131.6 | top |  |
| 12 | Grimy Metal Boots (18521) | 133.6 |  |  |  | 133.6 | 124.7 | 134.0 | 124.2 | 127.0 | top, guide |  |
| 13 | Battlechaser's Greaves (12555) | 131.0 |  |  |  | 131.0 | 120.8 | 130.4 | 118.1 | 129.0 | top |  |
| 14 | Master Cannoneer Boots (13381) | 122.9 |  |  |  | 122.9 | 122.1 | 124.3 | 118.7 | 122.3 | top |  |
| 15 | Officer's Sabatons (250561) | 123.8 |  |  |  | 123.8 | 116.3 | 123.5 | 114.7 | 121.5 | top |  |
| 16 | Windreaver Greaves (13967) | 89.2 |  |  |  | 89.2 | 121.4 | 88.2 | 73.4 | 89.9 | top, guide |  |
| 17 | Lavawalker Greaves (13527) | 96.3 |  |  |  | 96.3 | 120.7 | 97.7 | 89.9 | 88.9 | top |  |
| 18 | Exalted Sabatons of the Beast (14978, suffix 990353) | 120.2 |  |  |  | 120.2 | 113.3 | 119.9 | 111.2 | 117.6 | top |  |
| 19 | Defiler's Plate Greaves (20211) | 118.5 |  |  |  | 118.5 | 110.5 | 118.1 | 108.2 | 116.1 | top |  |
| 20 | Defiler's Chain Greaves (20154) | 104.4 |  |  | 12.7 | 117.1 | 107.6 | 116.3 | 106.2 | 118.5 | top |  |
| 21 | Defiler's Mail Greaves (20199) | 104.4 |  |  | 12.7 | 117.1 | 107.6 | 116.3 | 106.2 | 118.5 | top |  |
| 22 | Imperial Plate Boots (12426) | 100.4 |  |  | 17.5 | 117.8 | 116.0 | 118.3 | 114.9 | 113.2 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 23 | Defiler's Leather Boots (20186) | 103.6 |  |  | 12.7 | 116.3 | 108.1 | 115.7 | 108.5 | 118.1 | top |  |
| 24 | Beaststalker's Boots (16675) | 104.3 |  |  | 11.4 | 115.7 | 102.2 | 114.3 | 99.5 | 118.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Savage Gladiator Greaves (11731) | 116.3 |  |  |  | 116.3 | 105.8 | 115.4 | 105.1 | 117.7 | top, unvalued: set not in the sim |  |
| 26 | Lightforge Boots (16725) | 112.8 |  |  | 2.6 | 115.4 | 113.9 | 116.0 | 113.1 | 110.8 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Clutchlord's Stompers (275627) | 113.6 |  |  |  | 113.6 | 111.2 | 114.1 | 109.9 | 108.4 | top |  |
| 37 | Shadowcraft Boots (16711) | 91.4 |  |  | 11.4 | 102.8 | 103.2 | 101.4 | 88.8 | 107.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Blessed Plate Boots (250587) | 86.0 |  |  | 15.7 | 101.7 | 99.8 | 102.1 | 98.4 | 97.3 | set partner |  |
| 54 | Defiler's Lizardhide Boots (20167) | 92.7 |  |  | 5.7 | 98.4 | 92.6 | 98.1 | 93.4 | 99.2 | set partner |  |
| 117 | Defias Enforcer's Prowlers (287021) | 74.0 |  |  |  | 74.0 | 72.9 | 74.3 | 75.6 | 74.0 | unvalued: set not in the sim |  |
| 142 | Boots of Elements (16670) | 55.5 |  |  | 2.6 | 58.2 | 51.8 | 57.6 | 48.6 | 56.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Dreadmist Sandals (16704) | 44.4 |  |  | 2.6 | 47.0 | 47.3 | 47.3 | 49.5 | 47.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Wildheart Boots (16715) | 35.3 |  |  | 12.7 | 48.0 | 48.0 | 48.2 | 48.3 | 47.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Devout Sandals (16691) | 26.5 |  |  | 2.6 | 29.2 | 29.3 | 29.3 | 30.1 | 29.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 192 | Stormcloth Boots (10039) | 27.9 |  |  |  | 27.9 | 28.1 | 28.1 | 29.3 | 28.3 | unvalued: set not in the sim |  |
| 196 | Magister's Boots (16682) | 23.4 |  |  | 2.6 | 26.0 | 26.0 | 26.1 | 26.6 | 25.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (29 of 797 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 70.3 |  |  |  | 70.3 | 112.3 | 71.0 | 73.5 | 74.3 | top, guide |  |
| 2 | Cutthroat's Signet (272408) | 60.8 |  |  |  | 60.8 | 97.6 | 60.1 | 54.1 | 64.7 | top, guide |  |
| 3 | Myrmidon's Signet (2246) | 80.3 |  |  |  | 80.3 | 75.3 | 79.9 | 78.7 | 83.8 | top, current |  |
| 4 | Blackstone Ring (17713) | 38.5 |  |  |  | 38.5 | 83.0 | 38.9 | 41.2 | 38.7 | top, guide |  |
| 5 | Venomvessel Ring (280015) | 29.5 |  |  |  | 29.5 | 79.7 | 30.0 | 33.3 | 30.3 | top, guide |  |
| 6 | Legionnaire's Band (19510) | 74.6 |  |  |  | 74.6 | 66.7 | 73.8 | 68.5 | 78.2 | top, current |  |
| 7 | Tarnished Elven Ring (18500) | 33.1 |  |  |  | 33.1 | 72.1 | 32.6 | 27.7 | 35.2 | top |  |
| 8 | Rune Band of Wizardry (22339) | 23.2 |  |  |  | 23.2 | 68.6 | 23.7 | 26.2 | 23.7 | top, guide |  |
| 9 | Magma Forged Band (22255) | 63.7 |  |  |  | 63.7 | 55.6 | 62.7 | 56.6 | 67.3 | top |  |
| 10 | Painweaver Band (13098) | 60.4 |  |  |  | 60.4 | 57.1 | 60.7 | 61.8 | 64.6 | top, guide |  |
| 11 | Innervating Band (18701) | 59.9 |  |  |  | 59.9 | 50.7 | 58.7 | 51.1 | 64.4 | top |  |
| 12 | Legionnaire's Band (19511) | 60.3 |  |  |  | 60.3 | 53.8 | 59.6 | 55.2 | 63.2 | top |  |
| 13 | Queen Guard's Royal Seal (284282) | 59.9 |  |  |  | 59.9 | 53.9 | 59.3 | 55.5 | 62.5 | top |  |
| 14 | Band of the Ogre King (18522) | 59.7 |  |  |  | 59.7 | 58.7 | 59.8 | 62.2 | 61.1 | top, guide |  |
| 15 | Band of Flesh (13373) | 60.4 |  |  |  | 60.4 | 58.3 | 60.3 | 60.8 | 62.2 | top, guide |  |
| 16 | Ezra's Seal of Authenticity (276396) | 58.1 |  |  |  | 58.1 | 53.4 | 58.0 | 58.3 | 61.6 | top, guide |  |
| 17 | Naglering (11669) | 35.6 | 21.5 |  |  | 57.0 | 55.3 | 57.0 | 57.2 | 59.7 | top |  |
| 18 | Sawyer Family Seal (276333) | 57.6 |  |  |  | 57.6 | 56.3 | 57.9 | 58.2 | 59.0 | top |  |
| 19 | Ring of Awareness (272409) | 53.1 |  |  |  | 53.1 | 49.2 | 52.8 | 53.4 | 58.9 | top |  |
| 20 | Opal Ring of the Beast (11980, suffix 990309) | 55.9 |  |  |  | 55.9 | 51.3 | 55.4 | 53.3 | 58.9 | top |  |
| 21 | Prismatic Band of the Beast (12017, suffix 990309) | 55.9 |  |  |  | 55.9 | 51.3 | 55.4 | 53.3 | 58.9 | top |  |
| 22 | Drakeclaw Band of the Tiger (10795, suffix 694) | 54.2 |  |  |  | 54.2 | 45.4 | 53.1 | 46.4 | 58.7 | top |  |
| 23 | Don Mauricio's Band of Domination (22433) | 52.8 |  |  |  | 52.8 | 49.9 | 53.1 | 54.4 | 57.1 | top |  |
| 24 | Band of the Steadfast Hero (22331) | 52.0 |  |  |  | 52.0 | 49.0 | 51.8 | 53.0 | 56.9 | top |  |
| 25 | Signet of the Soulless Rider (284102) | 35.2 |  |  |  | 35.2 | 56.5 | 35.5 | 36.1 | 35.2 | top, unvalued: set not in the sim |  |
| 26 | Ouroboros Ring (260216) | 55.2 |  |  |  | 55.2 | 54.6 | 55.4 | 56.3 | 55.0 | top |  |
| 28 | Insurgent's Band (272064) | 50.7 |  |  |  | 50.7 | 50.3 | 50.9 | 53.7 | 52.3 | top |  |
| 33 | Channeler's Ring (272406) | 7.6 |  |  |  | 7.6 | 52.9 | 8.1 | 9.3 | 7.4 | top |  |
| 123 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (60 of 103 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 217.4 |  |  | 217.4 | 217.4 | 217.4 | 217.4 | 217.4 | top, current |  |
| 2 | Adaptive Combat Assistant (272437) | 105.6 | 39.7 |  |  | 145.4 | 126.4 | 145.7 | 143.6 | 155.2 | top, current |  |
| 3 | Royal Seal of Eldre'Thalas (18466) | 82.9 |  |  |  | 82.9 | 80.1 | 83.2 | 80.4 | 83.8 | top, guide |  |
| 4 | Heart of Wyrmthalak (22321) | 8.9 | 42.5 |  |  | 51.5 | 54.0 | 52.0 | 50.7 | 51.2 | top, guide |  |
| 5 | Smolderweb's Eye (13213) | 5.8 |  |  |  | 5.8 | 51.3 | 6.2 | 7.4 | 5.5 | top, guide |  |
| 6 | Rune of the Guard Captain (19120) | 18.1 |  |  |  | 18.1 | 49.1 | 18.4 | 19.2 | 17.8 | top, guide |  |
| 7 | Darkmoon Card: Heroism (19287) | 0.0 | 40.6 |  |  | 40.6 | 40.6 | 40.6 | 40.6 | 40.6 | top |  |
| 8 | Darkmoon Card: Maelstrom (19289) | 0.0 | 37.8 |  |  | 37.8 | 37.8 | 37.8 | 37.8 | 37.8 | top, guide |  |
| 9 | Behemoth Bones (280065) | 34.1 |  |  |  | 34.1 | 32.4 | 34.1 | 34.0 | 34.0 | top, guide |  |
| 10 | Hand of Justice (11815) | 12.0 | 21.5 |  |  | 33.6 | 33.0 | 33.6 | 33.5 | 33.5 | top, guide |  |
| 11 | Blackhand's Breadth (13965) | 29.5 |  |  |  | 29.5 | 26.4 | 29.7 | 29.2 | 32.7 | top, guide |  |
| 12 | Frostwolf Insignia Rank 6 (17909) | 30.2 |  |  |  | 30.2 | 18.0 | 29.9 | 23.7 | 32.5 | top, unvalued: unmodelled use |  |
| 13 | Counterattack Lodestone (18537) | 30.1 |  |  |  | 30.1 | 28.6 | 30.1 | 30.0 | 30.0 | top, guide |  |
| 14 | Scalding Flamehoof (280074) | 28.6 |  |  |  | 28.6 | 25.8 | 28.3 | 26.6 | 30.0 | top, guide |  |
| 15 | Bolt's Charged Eyeball (280032) | 0.0 | 27.8 |  |  | 27.8 | 27.8 | 27.8 | 27.8 | 27.8 | top |  |
| 16 | Defiler's Talisman (20072) | 25.2 |  |  |  | 25.2 | 25.6 | 25.3 | 27.5 | 26.5 | top, unvalued: unmodelled use |  |
| 17 | Defender's Grip Stabilizer (272440) | 19.7 |  |  |  | 19.7 | 14.8 | 19.1 | 17.3 | 26.4 | top, guide |  |
| 18 | Shen'dralar Relic (277559) | 23.7 |  |  |  | 23.7 | 25.7 | 24.1 | 25.1 | 24.5 | top |  |
| 19 | Cannonball Runner (13382) | 2.9 |  |  |  | 2.9 | 25.6 | 3.1 | 3.7 | 2.7 | top, guide: unmodelled use |  |
| 20 | Lucky Shovelnose Tuft (280060) | 25.4 |  |  |  | 25.4 | 24.3 | 25.4 | 25.5 | 25.5 | top |  |
| 21 | Relentless Raider's Seal (272060) | 23.8 |  |  |  | 23.8 | 25.0 | 24.0 | 25.5 | 24.7 | top |  |
| 22 | Vigilance Charm (18370) | 23.1 |  |  |  | 23.1 | 22.1 | 23.1 | 23.1 | 23.2 | top |  |
| 23 | Defiler's Talisman (21115) | 21.0 |  |  |  | 21.0 | 21.3 | 21.1 | 22.9 | 22.1 | top, unvalued: unmodelled use |  |
| 24 | Darkspear Voodoo Seal (272061) | 21.0 |  |  |  | 21.0 | 21.3 | 21.1 | 22.9 | 22.1 | top |  |
| 25 | Thaelemaches' Talisman (276337) | 22.2 |  |  |  | 22.2 | 22.5 | 22.4 | 21.8 | 22.0 | top |  |
| 28 | Force of Will (11810) | 6.1 | 9.6 |  |  | 15.7 | 14.2 | 15.5 | 14.9 | 17.7 | guide |  |
| 29 | Smotts' Compass (4130) | 15.1 |  |  |  | 15.1 | 9.0 | 14.9 | 11.9 | 16.3 | guide |  |
| 30 | Mark of Tyranny (13966) | 15.1 |  |  |  | 15.1 | 9.0 | 14.9 | 11.9 | 16.3 | guide |  |
| 31 | Frostwolf Insignia Rank 3 (17906) | 15.1 |  |  |  | 15.1 | 9.0 | 14.9 | 11.9 | 16.3 | unvalued: unmodelled use |  |
| 32 | Frostwolf Insignia Rank 4 (17907) | 15.1 |  |  |  | 15.1 | 9.0 | 14.9 | 11.9 | 16.3 | unvalued: unmodelled use |  |
| 33 | Frostwolf Insignia Rank 5 (17908) | 15.1 |  |  |  | 15.1 | 9.0 | 14.9 | 11.9 | 16.3 | unvalued: unmodelled use |  |
| 34 | Arena Grand Master (19024) | 15.1 |  |  |  | 15.1 | 9.0 | 14.9 | 11.9 | 16.3 | guide: unmodelled use |  |
| 35 | The Lion Horn of Stormwind (14557) | 12.1 |  |  |  | 12.1 | 9.1 | 11.7 | 10.6 | 16.2 | guide |  |
| 37 | Hyper-Radiant Flame Reflector (18638) | 12.4 |  |  |  | 12.4 | 15.9 | 13.1 | 11.3 | 12.0 | unvalued: unmodelled use |  |
| 42 | Glimmering Mithril Insignia (10418) | 11.7 |  |  |  | 11.7 | 11.5 | 11.8 | 10.3 | 10.1 | unvalued: unmodelled use |  |
| 53 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.5 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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

## mainhand (44 of 736 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Alcor's Sunrazor (14555) | 6.9 | 21.0 |  |  | 27.8 | 29.8 | 28.2 | 27.3 | 27.6 | top, current |  |
| 2 | Pip's Skinner (12709) | 20.1 |  | -22.8 |  | -2.7 | -3.7 | -2.7 | -2.8 | -2.8 | top |  |
| 3 | Scarlet Kris (5267) | 48.3 |  | -65.1 |  | -16.8 | -22.8 | -17.5 | -21.8 | -13.3 | top |  |
| 4 | Iceblade Hacker (13952) | 0.0 | 293.1 | -307.6 |  | -14.5 | -14.5 | -14.5 | -14.5 | -14.5 | top, guide |  |
| 5 | Flurry Axe (871) | 0.0 | 82.1 | -98.6 |  | -16.4 | -16.4 | -16.4 | -16.4 | -16.4 | top |  |
| 6 | Bonescraper (13368) | 30.1 |  | -47.8 |  | -17.6 | -19.1 | -17.6 | -17.7 | -17.7 | top |  |
| 7 | Dark Whisper Blade (20720) | 16.6 |  | -41.0 |  | -24.4 | -24.4 | -24.3 | -23.2 | -23.7 | top |  |
| 8 | Frightalon (14024) | 20.1 |  | -51.6 |  | -31.5 | -32.5 | -31.5 | -31.6 | -31.6 | top |  |
| 9 | King Mosh's Tooth (286613) | 43.1 |  | -91.2 |  | -48.2 | -55.8 | -49.1 | -55.9 | -45.5 | top |  |
| 10 | Julie's Dagger (6660) | 0.0 |  | -47.3 |  | -47.3 | -47.3 | -47.3 | -47.3 | -47.3 | top, unvalued: unmodelled chance on hit |  |
| 11 | Darrowspike (13984) | 0.0 | 15.3 | -66.5 |  | -51.2 | -51.2 | -51.2 | -51.2 | -51.2 | top |  |
| 12 | Lefty's Brass Knuckle (22317) | 51.3 |  | -105.6 |  | -54.4 | -62.8 | -55.4 | -62.8 | -51.4 | top |  |
| 13 | Dire Nail of the Bear (10828, suffix 1199) | 33.2 |  | -92.4 |  | -59.2 | -59.8 | -59.1 | -57.8 | -58.4 | top |  |
| 13 | Dire Nail of the Tiger (10828, suffix 688) | 38.0 |  | -92.4 |  | -54.3 | -60.1 | -55.0 | -59.9 | -52.4 | top |  |
| 14 | Tunnelweb Pincer (280085) | 48.6 |  | -110.1 |  | -61.5 | -67.0 | -61.9 | -65.0 | -57.6 | top |  |
| 15 | Felstriker (12590) | 0.0 | 43.4 | -102.0 |  | -58.5 | -58.5 | -58.5 | -58.5 | -58.5 | top, guide |  |
| 16 | Blood Talon (12795) | 0.0 | 2.1 | -65.6 |  | -63.5 | -63.5 | -63.5 | -63.5 | -63.5 | top |  |
| 17 | Hookfang Shanker (11635) | 0.0 | 8.2 | -74.5 |  | -66.3 | -66.3 | -66.3 | -66.3 | -66.3 | top |  |
| 18 | Scout's Blade (19542) | 46.0 |  | -121.4 |  | -75.4 | -83.4 | -76.4 | -83.5 | -71.7 | top |  |
| 19 | Tooth of the Matriarch (280021) | 42.0 |  | -118.3 |  | -76.3 | -83.8 | -77.0 | -83.4 | -72.2 | top |  |
| 20 | Bone Slicing Hatchet (18737) | 46.0 |  | -126.2 |  | -80.2 | -88.2 | -81.2 | -88.3 | -76.5 | top |  |
| 21 | Shadowblade (2163) | 19.4 | 19.3 | -157.5 |  | -118.9 | -76.6 | -118.9 | -120.7 | -117.9 | top |  |
| 22 | Enchanted Azsharite Felbane Dagger (10697) | 18.1 |  | -96.6 |  | -78.6 | -79.5 | -78.6 | -78.6 | -78.6 | top, unvalued: unmodelled use |  |
| 24 | Hanzo Sword (8190) | 0.0 | 11.8 | -93.2 |  | -81.4 | -81.4 | -81.4 | -81.4 | -81.4 | top |  |
| 31 | Silent Fang (13953) | 0.0 |  | -93.1 |  | -93.1 | -93.1 | -93.1 | -93.1 | -93.1 | unvalued: unmodelled chance on hit |  |
| 37 | Talon of Tor'Rel (280012) | 26.6 |  | -128.2 |  | -101.7 | -102.3 | -101.6 | -100.7 | -101.2 | guide |  |
| 40 | Mirah's Song (15806) | 45.4 |  | -152.0 |  | -106.6 | -113.2 | -107.4 | -112.9 | -104.4 | guide |  |
| 46 | Greenhammer (279261) | 52.8 |  | -204.8 |  | -152.0 | -111.3 | -152.1 | -153.7 | -149.1 | guide |  |
| 47 | Ironwood Blade (279259) | 49.5 |  | -206.1 |  | -156.6 | -111.7 | -156.1 | -152.7 | -155.6 | guide |  |
| 61 | Scaleguard Scimitar (280022) | 64.0 |  | -198.9 |  | -134.9 | -136.7 | -134.7 | -134.4 | -133.7 | guide |  |
| 63 | Ironfoe (11684) | 0.0 | 114.8 | -250.3 |  | -135.5 | -135.5 | -135.5 | -135.5 | -135.5 | guide |  |
| 85 | Fist of Stone (17733) | 23.1 |  | -196.9 |  | -173.8 | -173.4 | -173.7 | -171.7 | -172.6 | unvalued: unmodelled chance on hit |  |
| 91 | Hurd Smasher (13198) | 0.0 |  | -175.9 |  | -175.9 | -175.9 | -175.9 | -175.9 | -175.9 | unvalued: unmodelled chance on hit |  |
| 99 | Cinderedge Crescent (280029) | 49.8 |  | -242.2 |  | -192.4 | -194.3 | -192.2 | -190.7 | -189.8 | guide |  |
| 100 | Fist of Stone (17943) | 4.7 |  | -198.8 |  | -194.2 | -194.2 | -194.1 | -194.7 | -194.8 | unvalued: unmodelled chance on hit |  |
| 122 | Thrash Blade (17705) | 0.0 | 84.7 | -301.3 |  | -216.6 | -216.6 | -216.6 | -216.6 | -216.6 | guide |  |
| 128 | Krol Blade (2244) | 56.2 |  | -280.4 |  | -224.3 | -227.8 | -224.0 | -223.6 | -220.5 | guide |  |
| 131 | Jang'thraze the Protector (9380) | 0.0 |  | -222.6 |  | -222.6 | -222.6 | -222.6 | -222.6 | -222.6 | unvalued: unmodelled use, chance on hit |  |
| 132 | Jang'thraze the Protector (11086) | 0.0 |  | -222.6 |  | -222.6 | -222.6 | -222.6 | -222.6 | -222.6 | unvalued: unmodelled use, chance on hit |  |
| 136 | Blade of Senseless Slaughter (284101) | 46.9 |  | -273.5 |  | -226.7 | -230.2 | -226.9 | -228.5 | -225.1 | unvalued: set not in the sim |  |
| 140 | Fist of the Damned (10804) | 3.0 |  | -230.2 |  | -227.2 | -227.9 | -227.3 | -227.5 | -226.1 | unvalued: unmodelled chance on hit |  |
| 155 | Dal'Rend's Sacred Charge (12940) | 38.7 |  | -279.8 |  | -241.1 | -244.6 | -240.9 | -241.4 | -237.9 | guide |  |
| 195 | Serenity (12781) | 0.0 |  | -292.3 |  | -292.3 | -292.3 | -292.3 | -292.3 | -292.3 | unvalued: unmodelled chance on hit |  |
| 197 | Demonfork (12621) | 0.0 |  | -292.6 |  | -292.6 | -292.6 | -292.6 | -292.6 | -292.6 | unvalued: unmodelled chance on hit |  |

## offhand (30 of 1093 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Immovable Object (19321) | 479.3 |  |  |  | 479.3 | 467.2 | 482.2 | 445.2 | 447.5 | top, current | yes |
| 2 | Evergreen Shield (279262) | 474.5 |  |  |  | 474.5 | 461.5 | 477.6 | 439.9 | 442.7 | top, guide |  |
| 3 | Intricately Runed Shield (18696) | 437.0 |  |  |  | 437.0 | 425.5 | 439.7 | 404.4 | 407.1 | top, guide |  |
| 4 | Barrier Shield (18499) | 427.9 |  |  |  | 427.9 | 417.4 | 432.1 | 389.2 | 405.0 | top, guide |  |
| 5 | Bloodfur Bulwark (280063) | 416.6 |  |  |  | 416.6 | 407.6 | 420.7 | 381.4 | 395.5 | top, guide |  |
| 6 | Petrified Bark Shield (18352) | 415.2 |  |  |  | 415.2 | 404.0 | 417.8 | 381.5 | 384.9 | top |  |
| 7 | Avalanchion's Stony Hide (18673) | 412.0 |  |  |  | 412.0 | 402.3 | 414.5 | 382.8 | 383.5 | top, guide |  |
| 8 | Blackskull Shield (1169) | 410.7 |  |  |  | 410.7 | 386.1 | 413.1 | 381.7 | 391.9 | top, guide |  |
| 9 | Dreadguard's Protector (18756) | 407.6 |  |  |  | 407.6 | 396.8 | 409.9 | 376.3 | 376.7 | top, guide |  |
| 10 | Observer's Shield (18485) | 369.4 |  |  |  | 369.4 | 406.1 | 372.2 | 340.6 | 338.8 | top, guide |  |
| 11 | Fatebound Buckler (279831) | 399.8 |  |  |  | 399.8 | 386.7 | 401.7 | 368.3 | 374.1 | top |  |
| 12 | Raptorscale Bulwark (280014) | 399.2 |  |  |  | 399.2 | 385.0 | 401.2 | 365.2 | 368.1 | top |  |
| 13 | Draconian Deflector (12602) | 397.3 |  |  |  | 397.3 | 386.0 | 399.5 | 363.5 | 371.0 | top, guide |  |
| 14 | Skullflame Shield (1168) | 380.8 | 8.9 |  |  | 389.8 | 382.2 | 392.6 | 355.0 | 356.0 | top |  |
| 15 | Triumphant Shield of the Bear (15687, suffix 1209) | 384.2 |  |  |  | 384.2 | 374.7 | 386.5 | 356.1 | 356.1 | top |  |
| 15 | Triumphant Shield of the Tiger (15687, suffix 699) | 391.1 |  |  |  | 391.1 | 374.3 | 392.3 | 353.2 | 364.5 | top |  |
| 16 | Masterwork Shield of Blocking (10271, suffix 1678) | 381.3 |  |  |  | 381.3 | 373.7 | 386.7 | 342.0 | 367.9 | top |  |
| 16 | Masterwork Shield of the Bear (10271, suffix 1208) | 382.1 |  |  |  | 382.1 | 372.6 | 384.3 | 353.8 | 353.9 | top |  |
| 16 | Masterwork Shield of the Tiger (10271, suffix 697) | 388.8 |  |  |  | 388.8 | 372.1 | 390.0 | 350.9 | 362.2 | top |  |
| 17 | Hyperion Shield of Blocking (10367, suffix 1677) | 381.3 |  |  |  | 381.3 | 373.7 | 386.7 | 342.0 | 367.9 | top |  |
| 17 | Hyperion Shield of the Bear (10367, suffix 1208) | 382.1 |  |  |  | 382.1 | 372.6 | 384.3 | 353.8 | 353.9 | top |  |
| 17 | Hyperion Shield of the Tiger (10367, suffix 697) | 388.8 |  |  |  | 388.8 | 372.1 | 390.0 | 350.9 | 362.2 | top |  |
| 18 | Exalted Shield of Blocking (14982, suffix 1677) | 381.3 |  |  |  | 381.3 | 373.7 | 386.7 | 342.0 | 367.9 | top |  |
| 18 | Exalted Shield of the Bear (14982, suffix 1208) | 382.1 |  |  |  | 382.1 | 372.6 | 384.3 | 353.8 | 353.9 | top |  |
| 18 | Exalted Shield of the Tiger (14982, suffix 697) | 388.8 |  |  |  | 388.8 | 372.1 | 390.0 | 350.9 | 362.2 | top |  |
| 19 | Sacred Protector (16998) | 387.0 |  |  |  | 387.0 | 378.3 | 389.4 | 357.6 | 357.0 | top |  |
| 20 | Darrowshire Strongguard (14002) | 386.3 |  |  |  | 386.3 | 375.8 | 388.5 | 354.1 | 357.7 | top |  |
| 21 | Crest of Retribution (13375) | 382.9 |  |  |  | 382.9 | 373.4 | 386.1 | 348.9 | 357.2 | top |  |
| 22 | Mercurial Guard of Blocking (10158, suffix 1678) | 375.1 |  |  |  | 375.1 | 367.7 | 380.5 | 336.3 | 362.1 | top |  |
| 25 | Wall of the Dead (1979) | 377.1 |  |  |  | 377.1 | 368.3 | 379.3 | 350.7 | 349.9 | top |  |

## ranged (26 of 328 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Satyr's Bow (18323) | 9.8 |  |  |  | 9.8 | 54.9 | 10.2 | 11.4 | 9.5 | top, guide |  |
| 2 | Blackcrow (12651) | 13.4 |  |  |  | 13.4 | 52.3 | 13.5 | 12.7 | 13.8 | top, guide |  |
| 3 | Deep Jungle Rifle (280020) | 27.4 |  |  |  | 27.4 | 49.6 | 27.7 | 29.2 | 27.8 | top, guide |  |
| 4 | Bloodseeker (19107) | 37.6 |  |  |  | 37.6 | 32.4 | 37.0 | 32.7 | 39.3 | top, guide |  |
| 5 | Eaglehorn Long Bow (13023) | 35.7 |  |  |  | 35.7 | 29.5 | 34.9 | 29.5 | 38.5 | top |  |
| 6 | Precisely Calibrated Boomstick (2100) | 33.8 |  |  |  | 33.8 | 27.9 | 33.4 | 28.8 | 37.2 | top, guide |  |
| 7 | Heartseeking Crossbow (13040) | 33.0 |  |  |  | 33.0 | 27.4 | 32.3 | 27.5 | 35.6 | top |  |
| 8 | Carapace Spine Crossbow (18738) | 32.6 |  |  |  | 32.6 | 29.7 | 32.2 | 30.8 | 34.7 | top, current |  |
| 9 | Archstrike Bow of the Beast (15289, suffix 990031) | 32.6 |  |  |  | 32.6 | 30.0 | 32.3 | 31.1 | 34.3 | top |  |
| 10 | Hawkeye Bow of the Beast (15296, suffix 990031) | 32.6 |  |  |  | 32.6 | 30.0 | 32.3 | 31.1 | 34.3 | top |  |
| 11 | Outrider's Bow (19558) | 31.9 |  |  |  | 31.9 | 29.7 | 31.7 | 31.1 | 34.0 | top |  |
| 12 | Gorewood Bow (16996) | 31.7 |  |  |  | 31.7 | 29.9 | 31.6 | 31.4 | 33.4 | top, guide |  |
| 13 | Truesight Rifle (280083) | 31.2 |  |  |  | 31.2 | 29.4 | 31.3 | 31.8 | 33.2 | top, guide |  |
| 14 | Ancient Bone Bow (18680) | 30.0 |  |  |  | 30.0 | 23.1 | 29.1 | 22.3 | 32.7 | top |  |
| 15 | Assassin's Throwing Axe (21135) | 30.0 |  |  |  | 30.0 | 23.1 | 29.1 | 22.3 | 32.7 | top |  |
| 16 | Escape Plan (287026) | 30.0 |  |  |  | 30.0 | 23.1 | 29.1 | 22.3 | 32.7 | top |  |
| 17 | Ankle Slicers (284587) | 31.0 |  |  |  | 31.0 | 30.6 | 31.1 | 32.7 | 31.9 | top |  |
| 18 | Gryphonwing Long Bow (13022) | 30.2 |  |  |  | 30.2 | 25.3 | 29.6 | 25.4 | 32.6 | top |  |
| 19 | Guttbuster (13139) | 28.8 |  |  |  | 28.8 | 23.4 | 28.1 | 23.2 | 30.7 | top |  |
| 20 | Willey's Portable Howitzer (13380) | 29.0 |  |  |  | 29.0 | 28.7 | 29.1 | 30.7 | 29.9 | top |  |
| 21 | Crystal Slugthrower (20722) | 28.5 |  |  |  | 28.5 | 27.6 | 28.5 | 29.2 | 28.8 | top |  |
| 22 | Blasthorn Bow of the Bandit (15288, suffix 990192) | 27.8 |  |  |  | 27.8 | 25.8 | 27.6 | 26.9 | 29.2 | top |  |
| 23 | Burnside Rifle of the Bandit (15324, suffix 990192) | 27.8 |  |  |  | 27.8 | 25.8 | 27.6 | 26.9 | 29.2 | top |  |
| 24 | Sharpshooter Harquebus of the Bandit (15325, suffix 990192) | 27.8 |  |  |  | 27.8 | 25.8 | 27.6 | 26.9 | 29.2 | top |  |
| 26 | Burstshot Harquebus (13248) | 26.9 |  |  |  | 26.9 | 26.6 | 26.9 | 28.4 | 27.7 | top |  |
| 31 | Abigail's Hope (276332) | 24.2 |  |  |  | 24.2 | 23.8 | 24.2 | 25.3 | 24.8 | top |  |

