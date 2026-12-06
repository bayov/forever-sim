# Shortlist: warrior_protection_balanced

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `41deca702c469a384eef`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 9.2% (above 8% hit), Defense 337.0 (below 440 Defense).

Final set: hit 8.0% (at 8% hit), Defense 328.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 115.3218, Crit 25.0743, Parry 15.5739, Dodge 11.2111, Hit 6.8335, Block 3.7245
- below 8% hit: Expertise 105.2956, Hit 61.5726, Crit 24.0939, Parry 16.8049, Dodge 13.2125, Block 3.1009
- above 8% hit: Expertise 115.2009, Crit 25.0310, Parry 16.4615, Dodge 12.1189, Hit 7.3049, Block 3.8837
- below 440 Defense: Expertise 118.1860, Crit 25.9312, Parry 24.6630, Dodge 19.2343, Hit 8.5724, BlockValue 2.8583
- above 440 Defense: Expertise 115.8539, Crit 26.0987, Parry 20.4440, Dodge 19.9762, Hit 4.3543, BlockValue 2.8531

## head (37 of 1994 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 173.0 |  |  |  | 173.0 | 283.0 | 176.1 | 180.0 | 166.6 | top, current | yes |
| 2 | Helm of the Executioner (22411) | 149.0 |  |  |  | 149.0 | 234.5 | 152.3 | 160.2 | 142.6 | top, guide |  |
| 3 | Stalwart Helm (250599) | 115.3 |  |  |  | 115.3 | 227.5 | 118.6 | 120.6 | 107.1 | top |  |
| 4 | Faceguard of Heroism (226869) | 177.1 |  |  | 12.4 | 189.6 | 199.4 | 193.5 | 212.5 | 196.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Crown of Heroism (226860) | 188.4 |  |  | 12.4 | 200.8 | 203.2 | 203.6 | 212.4 | 199.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Defias Enforcer's Mask (287019) | 196.3 |  |  |  | 196.3 | 186.6 | 197.1 | 205.7 | 196.8 | top, guide: set not in the sim |  |
| 7 | Mask of the Unforgiven (13404) | 84.2 |  |  |  | 84.2 | 198.4 | 86.6 | 100.4 | 86.2 | top, guide |  |
| 8 | Helm of Valor (16731) | 163.6 |  |  | 14.3 | 177.9 | 183.5 | 181.1 | 190.8 | 180.5 | top, current: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Outlaw's Collar (279253) | 154.5 |  |  |  | 154.5 | 160.4 | 156.9 | 172.9 | 167.9 | top, guide |  |
| 10 | Helm of Narv (2245) | 152.7 |  |  |  | 152.7 | 159.6 | 155.7 | 169.6 | 162.1 | top |  |
| 11 | Enchanted Thorium Helm (12620) | 145.0 |  |  |  | 145.0 | 155.1 | 148.7 | 165.5 | 152.1 | top, guide |  |
| 12 | Scarlet Executioner's Guise (284086) | 84.9 |  |  |  | 84.9 | 165.2 | 86.0 | 87.7 | 80.2 | top |  |
| 13 | Warbear Helm (252485) | 148.6 |  |  |  | 148.6 | 152.0 | 150.6 | 163.7 | 156.4 | top |  |
| 14 | The Black Helm (276071) | 143.3 |  |  |  | 143.3 | 152.4 | 146.8 | 162.5 | 149.5 | top |  |
| 15 | Lightforge Helm (16727) | 144.7 |  |  | 3.3 | 148.0 | 153.1 | 151.0 | 158.1 | 149.4 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Golem Skull Helm (11746) | 140.4 |  |  |  | 140.4 | 148.3 | 143.5 | 157.3 | 146.5 | top |  |
| 17 | Crown of Tyranny (13359) | 145.8 |  |  |  | 145.8 | 146.4 | 147.6 | 155.4 | 145.9 | top |  |
| 18 | Ancient Giant's Gaze (284270) | 146.9 |  |  |  | 146.9 | 149.8 | 149.5 | 153.5 | 143.7 | top |  |
| 19 | Dinofrill Casque (280019) | 137.6 |  |  |  | 137.6 | 144.0 | 140.3 | 152.6 | 147.2 | top |  |
| 20 | Exalted Helmet of the Tiger (14979, suffix 723) | 142.7 |  |  |  | 142.7 | 149.0 | 145.8 | 150.9 | 150.7 | top |  |
| 21 | Eye of Rend (12587) | 123.9 |  |  |  | 123.9 | 149.8 | 124.9 | 131.5 | 123.7 | top |  |
| 22 | Imperial Plate Helm (12427) | 126.4 |  |  | 15.0 | 141.4 | 143.6 | 143.5 | 147.9 | 139.0 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 23 | Hyperion Helm of the Beast (10388, suffix 990574) | 136.2 |  |  |  | 136.2 | 142.4 | 139.2 | 147.5 | 140.1 | top |  |
| 23 | Hyperion Helm of the Tiger (10388, suffix 720) | 137.4 |  |  |  | 137.4 | 143.5 | 140.4 | 145.2 | 144.8 | top |  |
| 24 | Commander's Helm of the Beast (10379, suffix 990574) | 134.5 |  |  |  | 134.5 | 140.7 | 137.5 | 145.9 | 138.5 | top |  |
| 24 | Commander's Helm of the Tiger (10379, suffix 720) | 135.8 |  |  |  | 135.8 | 141.8 | 138.7 | 143.5 | 143.3 | top |  |
| 28 | Beaststalker's Cap (16677) | 111.3 |  |  | 12.7 | 124.0 | 131.9 | 126.8 | 137.9 | 134.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Savage Gladiator Helm (11729) | 122.1 |  |  |  | 122.1 | 127.1 | 124.4 | 134.9 | 127.9 | unvalued: set not in the sim |  |
| 33 | Shadowcraft Cap (16707) | 107.8 |  |  | 12.7 | 120.5 | 126.3 | 122.6 | 133.8 | 131.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Blessed Plate Helm (250593) | 96.9 |  |  | 16.5 | 113.5 | 115.9 | 115.5 | 117.0 | 110.9 | set partner |  |
| 102 | Coif of Elements (16667) | 76.5 |  |  | 3.3 | 79.8 | 81.7 | 81.3 | 84.7 | 78.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Wildheart Cowl (16720) | 49.4 |  |  | 13.8 | 63.2 | 64.0 | 64.0 | 66.7 | 62.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Dreadmist Mask (16698) | 37.2 |  |  | 3.3 | 40.6 | 41.5 | 41.1 | 45.3 | 40.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Devout Crown (16693) | 32.4 |  |  | 3.3 | 35.7 | 36.7 | 36.3 | 39.9 | 35.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Magister's Crown (16686) | 27.9 |  |  | 3.3 | 31.2 | 32.0 | 31.7 | 34.4 | 31.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | Twilight Cultist Cowl (20408) | 7.3 |  |  |  | 7.3 | 7.8 | 7.6 | 7.5 | 6.9 | unvalued: set not in the sim |  |
| 200 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (35 of 517 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Horn of Ve'han (275736) | 32.6 |  |  |  | 32.6 | 107.6 | 34.0 | 44.1 | 34.9 | top, current | yes |
| 2 | Beads of Ogre Might (22150) | 44.3 |  |  |  | 44.3 | 98.2 | 44.9 | 48.2 | 42.1 | top, guide |  |
| 3 | Amulet of the Darkmoon (19491) | 81.5 |  |  |  | 81.5 | 85.1 | 82.7 | 91.0 | 92.6 | top, guide |  |
| 4 | Star of Mystaria (12103) | 21.2 |  |  |  | 21.2 | 92.6 | 22.0 | 25.6 | 18.1 | top |  |
| 5 | Everstaring Abomination Eye (284097) | 29.7 |  |  |  | 29.7 | 84.9 | 30.4 | 35.3 | 27.5 | top |  |
| 6 | Pendant of Celerity (22340) | 27.7 |  |  |  | 27.7 | 84.8 | 28.7 | 32.9 | 31.0 | top, guide |  |
| 7 | Sentimental Locket (276740) | 23.8 |  |  |  | 23.8 | 77.7 | 24.3 | 25.5 | 21.3 | top |  |
| 8 | Nacreous Shell Necklace (22403) | 20.8 |  |  |  | 20.8 | 75.7 | 21.4 | 24.7 | 18.5 | top |  |
| 9 | Artifact Seeker's Pendant (277202) | 63.2 |  |  |  | 63.2 | 64.4 | 63.9 | 70.0 | 68.1 | top |  |
| 10 | Conqueror's Medallion (12059) | 54.1 |  |  |  | 54.1 | 54.4 | 54.5 | 59.0 | 57.1 | top |  |
| 11 | Scout's Medallion (19534) | 48.9 |  |  |  | 48.9 | 52.7 | 49.9 | 57.1 | 57.7 | top |  |
| 12 | Woven Ivy Necklace (19159) | 50.9 |  |  |  | 50.9 | 52.6 | 51.6 | 57.0 | 56.3 | top |  |
| 13 | Evil Eye Pendant (18381) | 39.8 |  |  |  | 39.8 | 48.2 | 41.5 | 53.8 | 55.9 | top |  |
| 14 | Verek's Collar (11755) | 41.8 |  |  |  | 41.8 | 45.3 | 43.1 | 55.6 | 53.9 | top |  |
| 15 | Talisman of Evasion (13177) | 35.2 |  |  |  | 35.2 | 43.3 | 37.3 | 53.5 | 55.0 | top |  |
| 16 | Prismatic Pendant of the Beast (12048, suffix 990309) | 47.9 |  |  |  | 47.9 | 49.3 | 48.5 | 53.8 | 52.1 | top |  |
| 16 | Prismatic Pendant of the Tiger (12048, suffix 697) | 47.2 |  |  |  | 47.2 | 48.6 | 47.8 | 51.0 | 53.5 | top |  |
| 17 | Mark of Fordring (15411) | 52.3 |  |  |  | 52.3 | 50.1 | 52.3 | 53.3 | 53.5 | top, guide |  |
| 18 | Will of the Martyr (17044) | 49.0 |  |  |  | 49.0 | 48.0 | 49.2 | 52.1 | 49.4 | top, guide |  |
| 19 | Abyssal War Beads (20695) | 47.4 |  |  |  | 47.4 | 46.9 | 47.7 | 51.9 | 47.8 | top |  |
| 20 | Vermilion Necklace of the Beast (12027, suffix 990420) | 44.0 |  |  |  | 44.0 | 45.2 | 44.5 | 49.3 | 47.7 | top |  |
| 20 | Vermilion Necklace of the Tiger (12027, suffix 696) | 45.1 |  |  |  | 45.1 | 46.2 | 45.7 | 48.5 | 50.8 | top |  |
| 21 | Granite Necklace of the Beast (12036, suffix 990420) | 44.0 |  |  |  | 44.0 | 45.2 | 44.5 | 49.3 | 47.7 | top |  |
| 21 | Granite Necklace of the Tiger (12036, suffix 696) | 45.1 |  |  |  | 45.1 | 46.2 | 45.7 | 48.5 | 50.8 | top |  |
| 22 | Mark of Captivity (287024) | 41.2 |  |  |  | 41.2 | 44.3 | 42.0 | 50.8 | 46.8 | top |  |
| 23 | Imperial Jewel (11933) | 47.6 |  |  |  | 47.6 | 46.4 | 47.8 | 50.1 | 48.0 | top |  |
| 24 | Frostwolf Legionnaire's Pendant (19095) | 45.3 |  |  |  | 45.3 | 44.9 | 45.6 | 49.8 | 45.7 | top |  |
| 25 | Jungle Necklace of the Beast (12046, suffix 990420) | 44.0 |  |  |  | 44.0 | 45.2 | 44.5 | 49.3 | 47.7 | top |  |
| 25 | Jungle Necklace of the Tiger (12046, suffix 694) | 42.7 |  |  |  | 42.7 | 43.9 | 43.2 | 46.1 | 48.4 | top |  |
| 26 | Emberfury Talisman (12929) | 46.0 |  |  |  | 46.0 | 44.5 | 46.6 | 48.9 | 47.2 | top |  |
| 28 | Scout's Medallion (19535) | 39.1 |  |  |  | 39.1 | 42.2 | 40.0 | 45.7 | 46.2 | top |  |
| 31 | Marble Necklace of the Tiger (12034, suffix 693) | 40.6 |  |  |  | 40.6 | 41.6 | 41.1 | 43.7 | 45.7 | top |  |
| 32 | Obsidian Pendant of the Tiger (12035, suffix 693) | 40.6 |  |  |  | 40.6 | 41.6 | 41.1 | 43.7 | 45.7 | top |  |
| 38 | Medallion of Grand Marshal Morris (13091) | 24.5 |  |  |  | 24.5 | 31.7 | 25.8 | 39.2 | 35.3 | guide |  |
| 61 | Lei of Lilies (1315) | 17.6 |  |  |  | 17.6 | 17.9 | 17.8 | 20.6 | 17.8 | unvalued: unmodelled use |  |

## shoulder (39 of 1750 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defiler's Plate Spaulders (20212) | 178.4 |  |  | 10.0 | 188.4 | 195.5 | 192.0 | 202.0 | 195.3 | top | yes |
| 2 | Spaulders of Containment (287022) | 193.0 |  |  |  | 193.0 | 184.2 | 194.1 | 201.0 | 192.5 | top, guide |  |
| 3 | Defiler's Lamellar Spaulders (20184) | 169.6 |  |  |  | 169.6 | 176.5 | 173.1 | 181.7 | 176.4 | top |  |
| 4 | Darkspear Spaulders (272108) | 165.8 |  |  |  | 165.8 | 168.9 | 168.5 | 176.5 | 164.1 | top |  |
| 5 | Lightforge Spaulders (16729) | 119.3 |  |  | 3.3 | 122.6 | 176.4 | 125.5 | 131.9 | 120.8 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Pauldrons of Heroism (226867) | 146.5 |  |  | 12.4 | 158.9 | 168.1 | 162.5 | 175.7 | 167.4 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Spaulders of Heroism (226858) | 146.3 |  |  | 12.4 | 158.7 | 165.0 | 161.9 | 170.2 | 163.1 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Spaulders of Valor (16733) | 134.7 |  |  | 14.3 | 149.0 | 157.0 | 152.2 | 163.7 | 156.0 | top, current: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Darkspear Epaulets (272106) | 138.6 |  |  |  | 138.6 | 147.0 | 141.7 | 153.5 | 153.6 | top |  |
| 10 | Defiler's Leather Shoulders (20194) | 128.8 |  |  | 10.0 | 138.8 | 144.4 | 141.2 | 151.1 | 148.2 | top |  |
| 11 | Truestrike Shoulders (12927) | 67.9 |  |  |  | 67.9 | 150.4 | 69.4 | 74.1 | 63.8 | top, guide |  |
| 12 | Savage Gladiator Shoulders (277117) | 91.1 |  |  |  | 91.1 | 147.2 | 92.9 | 98.4 | 87.5 | top, guide: set not in the sim |  |
| 13 | Slamshot Shoulders (13166) | 115.8 |  |  |  | 115.8 | 146.9 | 118.4 | 124.6 | 112.4 | top |  |
| 14 | Darkspear Mantle (272107) | 133.6 |  |  |  | 133.6 | 137.9 | 136.3 | 143.5 | 132.0 | top |  |
| 15 | Ebonsteel Spaulders (12557) | 130.4 |  |  |  | 130.4 | 136.7 | 133.5 | 140.1 | 132.7 | top, guide |  |
| 16 | Hermit's Pauldron (275737) | 67.4 |  |  |  | 67.4 | 139.6 | 69.1 | 70.7 | 62.7 | top |  |
| 17 | Bile-etched Spaulders (18384) | 123.6 |  |  |  | 123.6 | 130.8 | 126.5 | 136.9 | 128.4 | top |  |
| 18 | Darkspear Pauldrons (272105) | 119.6 |  |  |  | 119.6 | 126.7 | 122.0 | 134.0 | 135.6 | top |  |
| 19 | Defiler's Mail Pauldrons (20203) | 115.4 |  |  | 10.0 | 125.4 | 129.6 | 127.6 | 135.2 | 129.7 | top |  |
| 20 | Bulky Iron Spaulders (18493) | 120.5 |  |  |  | 120.5 | 127.9 | 123.4 | 134.4 | 125.4 | top |  |
| 21 | Defiler's Chain Pauldrons (20158) | 109.5 |  |  | 10.0 | 119.5 | 127.5 | 122.4 | 132.9 | 129.6 | top |  |
| 22 | Defiler's Lizardhide Shoulders (20175) | 116.2 |  |  | 3.7 | 120.0 | 124.2 | 122.1 | 130.2 | 126.0 | top |  |
| 23 | Stockade Pauldrons (14552) | 104.3 |  |  |  | 104.3 | 115.7 | 107.8 | 124.4 | 112.7 | top |  |
| 24 | Wailing Nightbane Pauldrons (13405) | 114.2 |  |  |  | 114.2 | 118.8 | 116.6 | 123.6 | 115.0 | top |  |
| 25 | Hyperion Pauldrons of the Beast (10390, suffix 990353) | 114.0 |  |  |  | 114.0 | 119.6 | 116.7 | 123.1 | 116.9 | top |  |
| 25 | Hyperion Pauldrons of the Tiger (10390, suffix 706) | 112.6 |  |  |  | 112.6 | 118.1 | 115.3 | 118.9 | 118.0 | top |  |
| 30 | Exalted Epaulets of the Tiger (14981, suffix 706) | 111.8 |  |  |  | 111.8 | 117.2 | 114.4 | 118.1 | 117.2 | top |  |
| 38 | Imperial Plate Shoulders (12428) | 92.5 |  |  | 15.0 | 107.5 | 109.6 | 109.2 | 112.0 | 105.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 39 | Shadowcraft Spaulders (16708) | 77.8 |  |  | 12.7 | 90.5 | 108.0 | 92.6 | 101.6 | 102.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Beaststalker's Mantle (16679) | 83.7 |  |  | 12.7 | 96.3 | 101.8 | 98.4 | 106.2 | 101.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Blessed Plate Pauldrons (250586) | 70.5 |  |  | 16.5 | 87.0 | 89.5 | 88.6 | 90.3 | 85.0 | set partner |  |
| 70 | Stormshroud Shoulders (15058) | 72.0 |  |  | 5.2 | 77.2 | 79.7 | 78.8 | 90.1 | 86.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 81 | Defias Enforcer's Shoulderpads (276741) | 78.1 |  |  |  | 78.1 | 77.7 | 78.8 | 82.9 | 78.4 | unvalued: set not in the sim |  |
| 89 | Pauldrons of Elements (16669) | 69.9 |  |  | 3.3 | 73.2 | 76.1 | 74.8 | 79.3 | 71.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Wildheart Spaulders (16718) | 31.9 |  |  | 13.8 | 45.7 | 46.9 | 46.4 | 48.8 | 45.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Dreadmist Mantle (16701) | 34.1 |  |  | 3.3 | 37.4 | 38.3 | 38.0 | 41.8 | 37.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Magister's Mantle (16689) | 19.5 |  |  | 3.3 | 22.8 | 23.4 | 23.2 | 24.8 | 22.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Devout Mantle (16695) | 15.2 |  |  | 3.3 | 18.5 | 19.1 | 18.9 | 19.9 | 18.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 198 | Twilight Cultist Mantle (20406) | 6.7 |  |  |  | 6.7 | 7.2 | 7.0 | 6.9 | 6.4 | unvalued: set not in the sim |  |

## back (32 of 1100 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 55.6 |  |  |  | 55.6 | 109.7 | 56.4 | 60.0 | 53.2 | top, current | yes |
| 2 | Stalwart Cloak (272415) | 46.1 |  |  |  | 46.1 | 102.3 | 47.3 | 52.4 | 43.2 | top, guide |  |
| 3 | Shifting Cloak (18511) | 66.3 |  |  |  | 66.3 | 73.0 | 68.6 | 82.8 | 84.7 | top, guide |  |
| 4 | Deathguard's Cloak (20068) | 71.2 |  |  |  | 71.2 | 71.6 | 71.9 | 76.5 | 74.2 | top |  |
| 5 | Stoneskin Gargoyle Cape (13397) | 69.2 |  |  |  | 69.2 | 71.5 | 70.3 | 76.4 | 73.5 | top, guide |  |
| 6 | Cloak of Flames (3475) | 18.3 |  |  |  | 18.3 | 72.8 | 19.5 | 19.9 | 15.6 | top |  |
| 7 | Arcanoweave Cloak (272411) | 15.1 |  |  |  | 15.1 | 70.0 | 15.8 | 17.0 | 12.4 | top |  |
| 8 | Predator's Shroud (287044) | 59.9 |  |  |  | 59.9 | 62.4 | 60.9 | 67.4 | 65.2 | top |  |
| 9 | Pale Moon Cloak (18734) | 50.1 |  |  |  | 50.1 | 66.2 | 50.6 | 54.3 | 49.4 | top |  |
| 10 | Cloak of the Tidemistress (276737) | 37.5 |  |  |  | 37.5 | 66.2 | 38.4 | 42.6 | 36.0 | top, guide |  |
| 11 | Cape of the Black Baron (13340) | 57.4 |  |  |  | 57.4 | 60.4 | 58.5 | 62.9 | 65.9 | top |  |
| 12 | Phantasmal Cloak (18689) | 61.7 |  |  |  | 61.7 | 61.5 | 62.3 | 65.3 | 61.2 | top |  |
| 13 | Fel Cape (279269) | 59.0 |  |  |  | 59.0 | 59.0 | 59.5 | 64.8 | 60.1 | top, guide |  |
| 14 | Shadow Prowler's Cloak (22269) | 54.4 |  |  |  | 54.4 | 58.9 | 55.7 | 62.8 | 63.6 | top, guide |  |
| 15 | Shroud of Domination (22337) | 60.6 |  |  |  | 60.6 | 59.1 | 60.8 | 63.0 | 60.4 | top |  |
| 16 | Chromatic Cloak (18509) | 58.0 |  |  |  | 58.0 | 56.7 | 59.2 | 61.4 | 59.0 | top |  |
| 17 | Horseman's Unyielding Shroud (284100) | 56.3 |  |  |  | 56.3 | 55.8 | 56.7 | 60.4 | 56.5 | top, unvalued: set not in the sim |  |
| 18 | Windserpent Scaled Cloak (284866) | 28.1 |  |  |  | 28.1 | 58.1 | 29.0 | 32.5 | 32.4 | top |  |
| 19 | The Emperor's New Cape (11930) | 49.8 |  |  |  | 49.8 | 52.6 | 50.8 | 57.5 | 54.5 | top |  |
| 20 | Blackveil Cape (11626) | 48.2 |  |  |  | 48.2 | 51.0 | 49.1 | 53.1 | 56.0 | top |  |
| 21 | Master's Cloak of the Beast (10249, suffix 990420) | 48.5 |  |  |  | 48.5 | 50.0 | 49.2 | 54.0 | 52.0 | top |  |
| 21 | Master's Cloak of the Tiger (10249, suffix 696) | 49.6 |  |  |  | 49.6 | 51.1 | 50.3 | 53.2 | 55.1 | top |  |
| 22 | Adventurer's Cape of the Beast (10258, suffix 990420) | 48.5 |  |  |  | 48.5 | 50.0 | 49.2 | 54.0 | 52.0 | top |  |
| 22 | Adventurer's Cape of the Tiger (10258, suffix 696) | 49.6 |  |  |  | 49.6 | 51.1 | 50.3 | 53.2 | 55.1 | top |  |
| 23 | Masterwork Cape of the Beast (10267, suffix 990420) | 48.5 |  |  |  | 48.5 | 50.0 | 49.2 | 54.0 | 52.0 | top |  |
| 23 | Masterwork Cape of the Tiger (10267, suffix 696) | 49.6 |  |  |  | 49.6 | 51.1 | 50.3 | 53.2 | 55.1 | top |  |
| 24 | Supreme Cape of the Beast (15437, suffix 990420) | 48.5 |  |  |  | 48.5 | 50.0 | 49.2 | 54.0 | 52.0 | top |  |
| 24 | Supreme Cape of the Tiger (15437, suffix 696) | 49.6 |  |  |  | 49.6 | 51.1 | 50.3 | 53.2 | 55.1 | top |  |
| 25 | Redoubt Cloak (18495) | 40.1 |  |  |  | 40.1 | 45.9 | 41.4 | 53.6 | 47.7 | top, guide |  |
| 26 | Shadewood Cloak (18328) | 50.5 |  |  |  | 50.5 | 49.6 | 50.8 | 53.3 | 50.5 | top |  |
| 27 | Frostwolf Legionnaire's Cloak (19083) | 49.5 |  |  |  | 49.5 | 49.1 | 49.9 | 53.0 | 49.6 | top |  |
| 33 | Eternal Cloak of the Tiger (14331, suffix 693) | 45.0 |  |  |  | 45.0 | 46.3 | 45.7 | 48.2 | 49.9 | top |  |

## chest (40 of 2444 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Heroism (226862) | 209.9 |  |  | 12.4 | 222.3 | 284.2 | 226.8 | 238.5 | 223.8 | top, current: Battlegear of Heroism: 3 piece bonus not modelled | yes |
| 2 | Chestguard of Heroism (226872) | 209.9 |  |  | 12.4 | 222.4 | 236.0 | 227.4 | 248.7 | 235.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Breastplate of the Chromatic Flight (12895) | 224.6 |  |  |  | 224.6 | 235.8 | 230.2 | 247.1 | 236.0 | top, guide |  |
| 4 | Furbolg Rib Protector (280084) | 117.5 |  |  |  | 117.5 | 207.7 | 121.1 | 132.7 | 123.7 | top |  |
| 5 | Burnished Pridescales (280073) | 147.6 |  |  |  | 147.6 | 206.3 | 151.0 | 156.2 | 141.7 | top, guide |  |
| 6 | Breastplate of Valor (16730) | 175.6 |  |  | 14.3 | 189.9 | 196.7 | 193.6 | 202.6 | 192.3 | top, current: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Onyxia Scale Breastplate (15141) | 190.0 |  |  |  | 190.0 | 195.0 | 194.0 | 201.8 | 196.7 | top |  |
| 8 | Dawn Armor (252483) | 130.7 |  |  |  | 130.7 | 194.8 | 134.1 | 146.8 | 149.4 | top, guide |  |
| 9 | Savage Gladiator Chain (11726) | 180.1 |  |  |  | 180.1 | 183.6 | 182.6 | 192.7 | 187.8 | top, guide: set not in the sim |  |
| 10 | Kromcrush's Chestplate (18503) | 169.2 |  |  |  | 169.2 | 181.3 | 173.8 | 189.1 | 175.6 | top |  |
| 11 | Ornate Adamantium Breastplate (15413) | 166.2 |  |  |  | 166.2 | 179.6 | 171.1 | 188.1 | 172.6 | top, guide |  |
| 12 | Enchanted Thorium Breastplate (12618) | 161.9 |  |  |  | 161.9 | 173.2 | 166.2 | 183.2 | 168.3 | top, guide |  |
| 13 | Skul's Cold Embrace (13394) | 161.3 |  |  |  | 161.3 | 169.1 | 164.9 | 176.8 | 164.4 | top |  |
| 14 | Timbermaw Tunic (252484) | 164.4 |  |  |  | 164.4 | 165.1 | 166.0 | 171.9 | 174.5 | top |  |
| 15 | Silithid Queen's Husk (286590) | 164.5 |  |  |  | 164.5 | 168.5 | 167.6 | 174.5 | 162.5 | top |  |
| 16 | Cutthroat Chestguard (276739) | 112.9 |  |  |  | 112.9 | 169.5 | 115.1 | 121.8 | 109.1 | top |  |
| 17 | Lightforge Breastplate (16726) | 157.2 |  |  | 3.3 | 160.5 | 164.6 | 163.5 | 169.3 | 157.6 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Hyperion Armor of the Beast (10384, suffix 990594) | 155.1 |  |  |  | 155.1 | 162.7 | 158.7 | 167.5 | 158.8 | top |  |
| 18 | Hyperion Armor of the Tiger (10384, suffix 723) | 157.0 |  |  |  | 157.0 | 164.3 | 160.6 | 165.5 | 164.2 | top |  |
| 19 | Exalted Harness of the Beast (14975, suffix 990594) | 155.1 |  |  |  | 155.1 | 162.7 | 158.7 | 167.5 | 158.8 | top |  |
| 19 | Exalted Harness of the Tiger (14975, suffix 723) | 157.0 |  |  |  | 157.0 | 164.3 | 160.6 | 165.5 | 164.2 | top |  |
| 20 | Carapace of Anub'shiah (11678) | 155.2 |  |  |  | 155.2 | 162.0 | 158.6 | 167.5 | 158.6 | top |  |
| 21 | Shadowcraft Tunic (16721) | 102.9 |  |  | 12.7 | 115.6 | 167.5 | 118.5 | 130.5 | 127.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Hydralick Armor (13067) | 157.3 |  |  |  | 157.3 | 162.1 | 161.1 | 167.3 | 159.0 | top |  |
| 23 | Breastplate of Bloodthirst (12757) | 150.1 |  |  |  | 150.1 | 150.8 | 152.1 | 166.4 | 160.2 | top |  |
| 24 | Ogre Forged Hauberk (18530) | 151.3 |  |  |  | 151.3 | 157.6 | 154.2 | 164.2 | 162.0 | top |  |
| 25 | Imperial Plate Chest (12422) | 139.6 |  |  | 15.0 | 154.6 | 157.8 | 157.2 | 161.5 | 151.6 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 26 | Commander's Armor of the Tiger (10378, suffix 720) | 150.4 |  |  |  | 150.4 | 157.4 | 153.8 | 158.5 | 157.1 | top |  |
| 27 | Beaststalker's Tunic (16674) | 134.2 |  |  | 12.7 | 146.9 | 154.5 | 150.0 | 160.2 | 157.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Blessed Plate Chest (250594) | 132.1 |  |  | 16.5 | 148.6 | 151.1 | 151.1 | 152.9 | 145.4 | set partner |  |
| 58 | Bloodmail Hauberk (14611) | 106.0 |  |  | 12.9 | 118.9 | 123.1 | 121.5 | 132.5 | 125.8 | set partner |  |
| 65 | Defias Enforcer's Chest (287020) | 117.3 |  |  |  | 117.3 | 122.4 | 119.4 | 128.6 | 129.2 | unvalued: set not in the sim |  |
| 117 | Stormshroud Armor (15056) | 80.2 |  |  | 5.2 | 85.4 | 86.8 | 86.9 | 95.7 | 95.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 136 | Vest of Elements (16666) | 72.3 |  |  | 3.3 | 75.7 | 79.6 | 77.7 | 81.9 | 73.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Dragonscale Breastplate (8367) | 63.6 |  |  |  | 63.6 | 65.6 | 66.0 | 67.7 | 62.3 | unvalued: unmodelled use |  |
| 176 | Wildheart Vest (16706) | 44.0 |  |  | 13.8 | 57.8 | 59.7 | 58.8 | 62.3 | 57.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Dreadmist Robe (16700) | 49.0 |  |  | 3.3 | 52.3 | 54.8 | 53.4 | 60.2 | 51.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 215 | Devout Robe (16690) | 34.5 |  |  | 3.3 | 37.8 | 38.9 | 38.4 | 42.0 | 37.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Magister's Robes (16688) | 28.4 |  |  | 3.3 | 31.7 | 32.6 | 32.3 | 34.7 | 31.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 263 | Twilight Cultist Robe (20407) | 8.9 |  |  |  | 8.9 | 9.6 | 9.2 | 9.2 | 8.5 | unvalued: set not in the sim |  |

## wrist (33 of 1519 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spike Crested Bracers (280061) | 76.4 |  |  |  | 76.4 | 127.4 | 78.2 | 82.0 | 73.0 | top, guide |  |
| 2 | Berserker Bracers (19578) | 119.6 |  |  |  | 119.6 | 122.2 | 121.5 | 126.6 | 122.5 | top | yes |
| 3 | Gargantuan Wristguards (280010) | 79.0 |  |  |  | 79.0 | 124.7 | 80.8 | 84.8 | 75.7 | top, guide |  |
| 4 | Battleborn Armbraces (12936) | 65.1 |  |  |  | 65.1 | 121.3 | 66.8 | 68.7 | 62.0 | top, guide |  |
| 5 | Bracers of Heroism (226863) | 96.1 |  |  | 12.4 | 108.5 | 111.3 | 110.2 | 115.3 | 109.9 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Wristguards of Heroism (226865) | 91.8 |  |  | 12.4 | 104.2 | 109.1 | 106.2 | 114.8 | 107.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Slashclaw Bracers (13211) | 51.7 |  |  |  | 51.7 | 109.6 | 53.4 | 58.5 | 52.5 | top, guide |  |
| 8 | Berserker Bracers (19580) | 103.6 |  |  |  | 103.6 | 105.7 | 105.2 | 109.5 | 106.1 | top |  |
| 9 | Blackmist Armguards (12966) | 50.8 |  |  |  | 50.8 | 106.0 | 51.8 | 56.6 | 48.1 | top |  |
| 10 | Time-Forgotten Bindings (287041) | 47.7 |  |  |  | 47.7 | 104.2 | 49.0 | 53.8 | 44.6 | top |  |
| 11 | Bracers of Valor (16735) | 80.6 |  |  | 14.3 | 94.8 | 98.7 | 96.5 | 103.4 | 97.4 | top, current: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Forest Stalker's Bracers (19587) | 90.4 |  |  |  | 90.4 | 94.5 | 91.9 | 99.6 | 100.9 | top |  |
| 13 | Vigorsteel Vambraces (13951) | 79.3 |  |  |  | 79.3 | 100.4 | 81.4 | 88.3 | 81.4 | top |  |
| 14 | Fel Hardened Bracers (18754) | 86.7 |  |  |  | 86.7 | 90.1 | 88.4 | 94.9 | 88.5 | top |  |
| 15 | Black Steel Bindings (22205) | 86.7 |  |  |  | 86.7 | 89.7 | 88.3 | 92.9 | 89.4 | top, guide |  |
| 16 | Vambraces of the Sadist (13400) | 87.9 |  |  |  | 87.9 | 88.6 | 89.1 | 92.0 | 87.5 | top, guide |  |
| 17 | Gordok Bracers of Power (18533) | 86.8 |  |  |  | 86.8 | 87.4 | 88.1 | 89.8 | 85.2 | top |  |
| 18 | Forest Stalker's Bracers (19589) | 78.3 |  |  |  | 78.3 | 82.1 | 79.7 | 86.5 | 87.8 | top |  |
| 19 | Emberplate Armguards of the Tiger (11767, suffix 696) | 83.5 |  |  |  | 83.5 | 85.9 | 85.8 | 87.3 | 87.7 | top |  |
| 20 | Lightforge Bracers (16722) | 77.7 |  |  | 3.3 | 81.0 | 83.7 | 82.5 | 86.6 | 82.6 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Officer's Wristguards (250581) | 80.1 |  |  |  | 80.1 | 82.3 | 81.5 | 85.2 | 82.3 | top |  |
| 22 | Sentinel's Wristguards (250582) | 70.4 |  |  |  | 70.4 | 77.6 | 72.5 | 84.5 | 77.8 | top |  |
| 23 | Blessed Plate Bracers (250590) | 65.5 |  |  | 16.5 | 82.0 | 82.8 | 83.0 | 84.5 | 80.7 | top |  |
| 24 | Scarlet Forgemaster's Bindings (284091) | 76.1 |  |  |  | 76.1 | 81.5 | 78.2 | 84.2 | 81.0 | top |  |
| 25 | Beaststalker's Bindings (16681) | 62.5 |  |  | 12.7 | 75.2 | 80.2 | 76.8 | 83.3 | 83.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Imperial Plate Bracers (12425) | 62.0 |  |  | 15.0 | 77.0 | 78.0 | 78.0 | 80.0 | 75.8 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 29 | Bracers of the Eclipse (18375) | 70.6 |  |  |  | 70.6 | 72.8 | 71.7 | 77.2 | 76.3 | top |  |
| 35 | Shadowcraft Bracers (16710) | 51.8 |  |  | 12.7 | 64.5 | 68.9 | 65.8 | 72.1 | 72.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Bindings of Elements (16671) | 32.4 |  |  | 3.3 | 35.8 | 53.6 | 36.7 | 38.9 | 34.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Wildheart Bracers (16714) | 20.9 |  |  | 13.8 | 34.7 | 34.7 | 35.0 | 34.9 | 34.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Dreadmist Bracers (16703) | 22.6 |  |  | 3.3 | 25.9 | 26.5 | 26.3 | 29.0 | 26.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Magister's Bindings (16683) | 16.9 |  |  | 3.3 | 20.2 | 21.5 | 20.7 | 23.2 | 19.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Devout Bracers (16697) | 17.1 |  |  | 3.3 | 20.5 | 20.9 | 20.7 | 22.7 | 20.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (42 of 1881 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Raider Gauntlets (272095) | 168.3 |  |  |  | 168.3 | 171.9 | 171.0 | 177.9 | 172.1 | top | yes |
| 2 | Voone's Vice Grips (13963) | 81.0 |  |  |  | 81.0 | 167.6 | 83.5 | 92.0 | 81.5 | top, guide |  |
| 3 | Heavy Thorium Gauntlets (279264) | 143.6 |  |  |  | 143.6 | 153.8 | 147.1 | 164.3 | 154.0 | top, guide |  |
| 4 | Handguards of Heroism (226870) | 124.7 |  |  | 12.4 | 137.2 | 145.3 | 140.6 | 158.7 | 149.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Gauntlets of Heroism (226861) | 138.9 |  |  | 12.4 | 151.4 | 151.9 | 153.1 | 157.6 | 150.3 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Raider Gauntlets (272096) | 143.3 |  |  |  | 143.3 | 146.6 | 145.7 | 151.5 | 146.9 | top |  |
| 7 | Stronghold Gauntlets (12639) | 123.4 |  |  |  | 123.4 | 128.0 | 126.4 | 140.2 | 127.1 | top, guide |  |
| 8 | Gauntlets of Valor (16737) | 114.7 |  |  | 14.3 | 129.0 | 134.0 | 131.3 | 139.2 | 132.9 | top, current: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Raider Gloves (272099) | 123.6 |  |  |  | 123.6 | 130.2 | 126.0 | 137.8 | 138.8 | top |  |
| 10 | Octofinger Gauntlets (280086) | 88.0 |  |  |  | 88.0 | 137.5 | 91.2 | 103.5 | 93.0 | top, guide |  |
| 11 | Boneclenched Gauntlets (14525) | 120.6 |  |  |  | 120.6 | 127.4 | 123.3 | 135.1 | 125.9 | top |  |
| 12 | Death Grips (18722) | 103.6 |  |  |  | 103.6 | 131.7 | 105.4 | 105.7 | 99.9 | top |  |
| 13 | Reiver Claws (13162) | 124.3 |  |  |  | 124.3 | 125.8 | 126.1 | 130.9 | 123.3 | top, guide |  |
| 14 | Clutchmother's Guards (286618) | 68.4 |  |  |  | 68.4 | 126.4 | 70.5 | 75.2 | 64.3 | top |  |
| 15 | Officer's Gloves (250551) | 118.8 |  |  |  | 118.8 | 122.3 | 120.9 | 126.3 | 122.0 | top |  |
| 16 | Sentinel's Gloves (250552) | 105.2 |  |  |  | 105.2 | 115.4 | 108.3 | 125.0 | 115.2 | top |  |
| 17 | Gauntlets of Accuracy (18349) | 64.2 |  |  |  | 64.2 | 124.3 | 66.5 | 71.9 | 69.0 | top |  |
| 18 | Stonegrip Gauntlets (13072) | 104.1 |  |  |  | 104.1 | 113.7 | 107.1 | 122.1 | 112.7 | top |  |
| 19 | Storm Gauntlets (12632) | 47.8 | 16.9 |  |  | 64.7 | 121.2 | 66.2 | 69.3 | 61.1 | top |  |
| 20 | Mourning Handguards (279257) | 105.6 |  |  |  | 105.6 | 113.3 | 108.3 | 119.1 | 116.6 | top |  |
| 21 | Raider Gloves (272100) | 105.9 |  |  |  | 105.9 | 111.4 | 107.8 | 117.7 | 118.7 | top |  |
| 22 | Gordok's Handguards (18366) | 112.4 |  |  |  | 112.4 | 113.8 | 114.1 | 117.5 | 111.3 | top |  |
| 23 | Gloves of the Dawn (19057) | 112.9 |  |  |  | 112.9 | 114.0 | 114.6 | 116.8 | 110.7 | top |  |
| 24 | Backusarian Gauntlets (12637) | 102.2 |  |  |  | 102.2 | 109.8 | 104.9 | 116.7 | 107.7 | top |  |
| 25 | Timbermaw Brawlers (19049) | 108.4 |  |  |  | 108.4 | 110.3 | 109.7 | 116.1 | 115.9 | top |  |
| 26 | Fists of Phalanx (11745) | 111.1 |  |  |  | 111.1 | 111.8 | 112.7 | 114.9 | 109.1 | top |  |
| 28 | Bloodmail Gauntlets (14615) | 95.4 |  |  | 12.9 | 108.3 | 108.2 | 109.3 | 112.8 | 108.2 | top |  |
| 29 | Gauntlets of Undead Slaying (23078) | 105.3 |  |  |  | 105.3 | 107.9 | 107.3 | 111.3 | 103.4 | top |  |
| 31 | Vice Grips of the Tiger (9640, suffix 700) | 104.6 |  |  |  | 104.6 | 108.2 | 106.6 | 109.9 | 109.6 | top |  |
| 32 | Hyperion Gauntlets of the Tiger (10386, suffix 706) | 103.4 |  |  |  | 103.4 | 108.2 | 105.7 | 109.4 | 109.2 | top |  |
| 33 | Imperial Plate Gauntlets (250589) | 89.5 |  |  | 15.0 | 104.5 | 106.3 | 106.1 | 109.1 | 102.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 39 | Stormshroud Gloves (21278) | 44.5 |  |  | 5.2 | 49.7 | 104.4 | 50.6 | 52.7 | 47.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 44 | Lightforge Gauntlets (16724) | 94.5 |  |  | 3.3 | 97.9 | 99.7 | 99.6 | 101.8 | 95.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Shadowcraft Gloves (16712) | 80.8 |  |  | 12.7 | 93.5 | 96.9 | 94.9 | 101.6 | 101.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Blessed Plate Gauntlet (250588) | 73.8 |  |  | 16.5 | 90.3 | 92.7 | 91.9 | 95.3 | 88.7 | set partner |  |
| 64 | Dreadmist Wraps (16705) | 35.7 |  |  | 3.3 | 39.1 | 94.7 | 40.0 | 44.9 | 36.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Gauntlets of Elements (16672) | 39.6 |  |  | 3.3 | 42.9 | 94.0 | 44.3 | 46.4 | 39.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Beaststalker's Gloves (16676) | 72.0 |  |  | 12.7 | 84.7 | 90.2 | 86.7 | 93.3 | 91.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Savage Gladiator Grips (11730) | 80.0 |  |  |  | 80.0 | 83.7 | 81.6 | 88.0 | 84.2 | unvalued: set not in the sim |  |
| 181 | Wildheart Gloves (16717) | 12.9 |  |  | 13.8 | 26.7 | 27.5 | 27.2 | 27.1 | 26.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Magister's Gloves (16684) | 21.4 |  |  | 3.3 | 24.7 | 25.3 | 25.1 | 27.3 | 24.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Devout Gloves (16692) | 21.0 |  |  | 3.3 | 24.4 | 25.0 | 24.7 | 26.9 | 24.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (37 of 1758 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Brigam Girdle (13142) | 115.2 |  |  |  | 115.2 | 172.0 | 117.5 | 123.5 | 111.0 | top, guide | yes |
| 2 | Valiant's Waistguard (272403) | 148.0 |  |  |  | 148.0 | 155.5 | 151.1 | 160.8 | 159.7 | top, guide |  |
| 3 | Waistguard of Heroism (226866) | 126.2 |  |  | 12.4 | 138.6 | 146.9 | 141.6 | 155.7 | 147.1 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Belt of Heroism (226864) | 125.9 |  |  | 12.4 | 138.4 | 142.5 | 140.7 | 147.2 | 142.1 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Belt of Valor (16736) | 116.5 |  |  | 14.3 | 130.8 | 138.1 | 133.4 | 145.4 | 139.4 | top, current: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Defiler's Plate Girdle (20204) | 126.7 |  |  | 10.0 | 136.7 | 137.1 | 138.3 | 141.7 | 135.7 | top |  |
| 7 | Marksman's Girdle (22232) | 74.0 |  |  |  | 74.0 | 135.4 | 76.6 | 83.7 | 82.4 | top |  |
| 8 | Handcrafted Mastersmith Girdle (13502) | 125.3 |  |  |  | 125.3 | 131.0 | 128.2 | 133.4 | 128.2 | top, guide |  |
| 9 | Sentinel's Waistguard (250572) | 105.9 |  |  |  | 105.9 | 114.5 | 108.6 | 123.7 | 115.0 | top, guide |  |
| 10 | Officer's Waistguard (250571) | 115.2 |  |  |  | 115.2 | 119.0 | 117.4 | 123.6 | 119.3 | top, guide |  |
| 11 | Omokk's Girth Restrainer (13959) | 115.8 |  |  |  | 115.8 | 116.4 | 117.3 | 120.4 | 114.9 | top, guide |  |
| 12 | Frostwolf Plate Belt (19087) | 113.3 |  |  |  | 113.3 | 115.9 | 115.2 | 119.2 | 115.3 | top |  |
| 13 | Defiler's Lamellar Girdle (20177) | 114.8 |  |  |  | 114.8 | 115.3 | 116.3 | 118.6 | 113.7 | top |  |
| 14 | Bloodmail Belt (14614) | 96.9 |  |  | 12.9 | 109.8 | 113.2 | 111.5 | 117.8 | 115.7 | top |  |
| 15 | Cliff Walker's Cinch (260184) | 111.3 |  |  |  | 111.3 | 114.1 | 113.2 | 117.8 | 114.2 | top |  |
| 16 | Defiler's Chain Girdle (20150) | 102.4 |  |  | 10.0 | 112.4 | 111.9 | 113.4 | 117.1 | 112.6 | top |  |
| 17 | Lightforge Belt (16723) | 84.3 |  |  | 3.3 | 87.7 | 116.9 | 89.4 | 92.3 | 84.6 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Might of the Timbermaw (19044) | 106.8 |  |  |  | 106.8 | 108.6 | 108.0 | 114.5 | 114.4 | top |  |
| 19 | Girdle of the Dawn (19051) | 106.3 |  |  |  | 106.3 | 106.9 | 107.8 | 110.0 | 104.4 | top |  |
| 20 | Goregasher Support (275623) | 103.4 |  |  |  | 103.4 | 105.2 | 105.1 | 109.8 | 101.8 | top |  |
| 21 | Blackmaw Chain Belt (280067) | 91.2 |  |  |  | 91.2 | 99.3 | 94.2 | 109.4 | 108.8 | top |  |
| 22 | Rainbow Girdle (13384) | 100.3 |  |  |  | 100.3 | 104.0 | 102.3 | 107.1 | 103.1 | top |  |
| 24 | Defiler's Leather Girdle (20190) | 91.4 |  |  | 10.0 | 101.4 | 100.5 | 102.2 | 105.1 | 101.9 | top |  |
| 25 | Hyperion Girdle of the Tiger (10387, suffix 706) | 98.5 |  |  |  | 98.5 | 102.9 | 100.6 | 104.4 | 104.6 | top |  |
| 26 | Elemental Plate Girdle of Arcane Resistance (18529, suffix 1316) | 100.3 |  |  |  | 100.3 | 101.6 | 101.9 | 104.4 | 98.4 | top |  |
| 31 | Blessed Plate Belt (250592) | 83.4 |  |  | 16.5 | 99.9 | 100.7 | 101.2 | 102.3 | 98.1 | set partner |  |
| 34 | Imperial Plate Belt (12424) | 81.5 |  |  | 15.0 | 96.5 | 97.8 | 97.8 | 100.6 | 95.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 35 | Shadowcraft Belt (16713) | 79.4 |  |  | 12.7 | 92.1 | 95.4 | 93.5 | 100.2 | 99.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Girdle of Extracted Answers (276742) | 91.8 |  |  |  | 91.8 | 93.5 | 93.3 | 97.2 | 90.2 | guide |  |
| 53 | Beaststalker's Belt (16680) | 73.2 |  |  | 12.7 | 85.9 | 89.1 | 87.3 | 91.7 | 90.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Defiler's Mail Girdle (20195) | 66.8 |  |  | 10.0 | 76.8 | 77.9 | 77.8 | 81.3 | 76.8 | set partner |  |
| 118 | Cord of Elements (16673) | 57.1 |  |  | 3.3 | 60.4 | 61.9 | 61.5 | 63.9 | 59.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Defiler's Lizardhide Girdle (20171) | 55.8 |  |  | 3.7 | 59.6 | 60.2 | 60.3 | 63.0 | 59.8 | set partner |  |
| 150 | Wildheart Belt (16716) | 27.4 |  |  | 13.8 | 41.2 | 42.2 | 41.7 | 44.2 | 40.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Dreadmist Belt (16702) | 25.8 |  |  | 3.3 | 29.1 | 30.1 | 29.6 | 32.8 | 29.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Magister's Belt (16685) | 18.3 |  |  | 3.3 | 21.7 | 22.5 | 22.1 | 24.2 | 21.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 189 | Devout Belt (16696) | 13.1 |  |  | 3.3 | 16.4 | 16.9 | 16.7 | 17.8 | 16.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (38 of 2102 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 180.8 |  |  |  | 180.8 | 290.7 | 184.1 | 187.0 | 173.3 | top, guide |  |
| 2 | Outrider's Plate Legguards (22651) | 222.2 |  |  |  | 222.2 | 278.9 | 225.7 | 234.9 | 217.5 | top | yes |
| 3 | Handcrafted Mastersmith Leggings (13498) | 260.6 |  |  |  | 260.6 | 252.5 | 262.9 | 268.7 | 258.1 | top, current |  |
| 4 | Legguards of Heroism (226868) | 217.4 |  |  | 12.4 | 229.9 | 240.3 | 233.6 | 249.6 | 236.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Legplates of Valor (16732) | 216.8 |  |  | 14.3 | 231.1 | 237.3 | 234.3 | 242.6 | 235.8 | top, current: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Outrider's Chain Leggings (22673) | 173.4 |  |  |  | 173.4 | 239.0 | 177.7 | 193.9 | 190.3 | top |  |
| 7 | Azerothium Legplates (279265) | 218.1 |  |  |  | 218.1 | 225.8 | 222.3 | 234.5 | 225.2 | top, guide |  |
| 8 | Cloudkeeper Legplates (14554) | 196.9 |  |  |  | 196.9 | 205.0 | 200.9 | 211.8 | 205.2 | top |  |
| 9 | Legplates of Heroism (226859) | 186.6 |  |  | 12.4 | 199.0 | 204.1 | 202.4 | 209.5 | 202.6 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Legplates of Vigilance (22328) | 130.4 |  |  |  | 130.4 | 201.2 | 135.5 | 159.6 | 141.1 | top, guide |  |
| 11 | Legplates of Reinforced Crystal (280024) | 174.1 |  |  |  | 174.1 | 176.5 | 176.8 | 183.4 | 172.2 | top, guide |  |
| 12 | Warmaster Legguards (12935) | 155.0 |  |  |  | 155.0 | 163.3 | 159.8 | 181.3 | 171.4 | top |  |
| 13 | Enchanted Thorium Leggings (12619) | 161.9 |  |  |  | 161.9 | 170.5 | 165.5 | 180.0 | 167.4 | top |  |
| 14 | Outrider's Leather Pants (22740) | 158.0 |  |  |  | 158.0 | 166.5 | 161.1 | 177.4 | 174.4 | top |  |
| 15 | Reinforced Muck Protectors (279902) | 157.7 |  |  |  | 157.7 | 166.6 | 161.3 | 176.1 | 163.4 | top |  |
| 16 | Direwing Legguards (13075) | 162.4 |  |  |  | 162.4 | 169.5 | 166.0 | 174.3 | 168.0 | top |  |
| 17 | Legguards of the Chromatic Defier (12903) | 157.4 |  |  |  | 157.4 | 166.6 | 161.3 | 173.8 | 173.5 | top |  |
| 18 | Eldritch Reinforced Legplates (18380) | 162.3 |  |  |  | 162.3 | 164.9 | 164.9 | 170.9 | 160.4 | top |  |
| 19 | Lightforge Legplates (16728) | 156.5 |  |  | 3.3 | 159.8 | 164.6 | 162.8 | 168.9 | 162.0 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Plaguehound Leggings (18736) | 102.8 |  |  |  | 102.8 | 166.2 | 105.9 | 118.2 | 116.9 | top |  |
| 21 | Wraithplate Leggings (18690) | 140.3 |  |  |  | 140.3 | 148.7 | 144.9 | 159.7 | 142.2 | top |  |
| 23 | Imperial Plate Leggings (12429) | 134.1 |  |  | 15.0 | 149.1 | 151.7 | 151.4 | 156.0 | 146.4 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 24 | Hyperion Legplates of the Tiger (10389, suffix 723) | 147.1 |  |  |  | 147.1 | 153.7 | 150.4 | 155.4 | 154.9 | top |  |
| 25 | Blademaster Leggings (12963) | 97.3 |  |  |  | 97.3 | 155.3 | 100.2 | 116.6 | 112.6 | guide |  |
| 26 | Lavacrest Leggings (11802) | 148.2 |  |  |  | 148.2 | 149.7 | 150.5 | 153.4 | 145.2 | top |  |
| 27 | Warbear Woolies (15065) | 143.1 |  |  |  | 143.1 | 145.4 | 144.8 | 153.2 | 152.7 | top |  |
| 31 | Bloodmail Legguards (14612) | 126.1 |  |  | 12.9 | 138.9 | 143.1 | 141.2 | 148.8 | 144.3 | set partner |  |
| 33 | Savage Gladiator Leggings (11728) | 134.4 |  |  |  | 134.4 | 140.3 | 137.0 | 147.2 | 143.4 | unvalued: set not in the sim |  |
| 39 | Beaststalker's Pants (16678) | 115.8 |  |  | 12.7 | 128.5 | 136.8 | 131.4 | 140.4 | 141.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Defias Enforcer's Legguards (276746) | 77.6 |  |  |  | 77.6 | 136.7 | 80.9 | 85.9 | 85.8 | unvalued: set not in the sim |  |
| 47 | Blessed Plate Leggings (250591) | 111.5 |  |  | 16.5 | 128.0 | 131.8 | 130.4 | 135.6 | 125.6 | set partner |  |
| 63 | Shadowcraft Pants (16709) | 94.1 |  |  | 12.7 | 106.8 | 114.5 | 109.2 | 120.2 | 120.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Stormshroud Pants (15057) | 77.3 |  |  | 5.2 | 82.5 | 83.7 | 83.9 | 92.8 | 92.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 108 | Wildheart Kilt (16719) | 72.7 |  |  | 13.8 | 86.5 | 86.6 | 87.3 | 91.0 | 85.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Magister's Leggings (16687) | 37.4 |  |  | 3.3 | 40.7 | 90.9 | 41.7 | 46.1 | 38.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Kilt of Elements (16668) | 53.7 |  |  | 3.3 | 57.0 | 60.5 | 58.7 | 61.3 | 55.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Dreadmist Leggings (16699) | 37.4 |  |  | 3.3 | 40.8 | 41.7 | 41.4 | 45.5 | 40.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 191 | Devout Skirt (16694) | 31.4 |  |  | 3.3 | 34.7 | 35.7 | 35.3 | 38.6 | 34.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (41 of 1754 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleboots of Heroism (226857) | 145.0 |  |  | 12.4 | 157.5 | 214.4 | 160.2 | 166.6 | 152.6 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Furbolg Berserker's Boots (287033) | 207.3 |  |  |  | 207.3 | 198.6 | 208.8 | 211.5 | 205.3 | top, guide |  |
| 3 | Sabatons of Heroism (226871) | 137.8 |  |  | 12.4 | 150.2 | 194.0 | 153.3 | 164.5 | 149.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled | yes |
| 4 | Bloodmail Boots (14616) | 91.6 |  |  | 12.9 | 104.4 | 162.4 | 106.5 | 112.7 | 105.3 | top |  |
| 5 | Defiler's Plate Greaves (20208) | 132.5 |  |  | 10.0 | 142.5 | 147.8 | 145.2 | 151.7 | 147.0 | top |  |
| 6 | Boots of Valor (16734) | 119.0 |  |  | 14.3 | 133.3 | 139.0 | 135.9 | 144.9 | 136.2 | top, current: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Depleted Thorium Sabatons (279263) | 133.6 |  |  |  | 133.6 | 136.5 | 136.0 | 141.5 | 131.1 | top |  |
| 8 | Grimy Metal Boots (18521) | 128.7 |  |  |  | 128.7 | 133.5 | 132.0 | 140.6 | 134.4 | top, guide |  |
| 9 | Ribsteel Footguards (13259) | 129.3 |  |  |  | 129.3 | 134.8 | 132.0 | 139.9 | 132.9 | top, guide |  |
| 10 | Windreaver Greaves (13967) | 77.1 |  |  |  | 77.1 | 138.7 | 79.8 | 86.7 | 84.7 | top, guide |  |
| 11 | Sapphiron's Scale Boots (13070) | 125.7 |  |  |  | 125.7 | 130.1 | 128.2 | 134.3 | 128.7 | top, guide |  |
| 12 | Drudge Boots (21532) | 120.3 |  |  |  | 120.3 | 125.0 | 122.2 | 133.6 | 129.8 | top |  |
| 13 | Defiler's Lamellar Greaves (20181) | 125.4 |  |  |  | 125.4 | 130.6 | 128.1 | 133.4 | 129.8 | top |  |
| 14 | Battlechaser's Greaves (12555) | 121.2 |  |  |  | 121.2 | 126.1 | 123.7 | 129.3 | 126.4 | top |  |
| 15 | Lavawalker Greaves (13527) | 100.4 |  |  |  | 100.4 | 128.2 | 103.8 | 101.7 | 96.5 | top |  |
| 16 | Sentinel's Sabatons (250562) | 106.5 |  |  |  | 106.5 | 114.9 | 109.3 | 122.9 | 114.2 | top |  |
| 17 | Officer's Sabatons (250561) | 115.0 |  |  |  | 115.0 | 119.1 | 117.3 | 122.9 | 118.2 | top |  |
| 18 | Master Cannoneer Boots (13381) | 115.7 |  |  |  | 115.7 | 118.2 | 118.0 | 121.3 | 110.1 | top |  |
| 19 | Exalted Sabatons of the Beast (14978, suffix 990353) | 109.6 |  |  |  | 109.6 | 114.9 | 112.1 | 118.6 | 112.7 | top |  |
| 19 | Exalted Sabatons of the Tiger (14978, suffix 706) | 108.2 |  |  |  | 108.2 | 113.4 | 110.7 | 114.4 | 113.8 | top |  |
| 20 | Lightforge Boots (16725) | 107.5 |  |  | 3.3 | 110.8 | 113.7 | 112.9 | 117.6 | 108.7 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Defiler's Plate Greaves (20211) | 109.5 |  |  |  | 109.5 | 114.1 | 111.8 | 117.2 | 113.2 | top |  |
| 22 | Imperial Plate Boots (12426) | 97.4 |  |  | 15.0 | 112.4 | 114.4 | 114.1 | 117.2 | 110.3 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 23 | Clutchlord's Stompers (275627) | 112.0 |  |  |  | 112.0 | 113.6 | 113.9 | 116.5 | 109.8 | top |  |
| 24 | Hyperion Greaves of the Tiger (10385, suffix 706) | 107.5 |  |  |  | 107.5 | 112.6 | 110.0 | 113.7 | 113.2 | top |  |
| 24 | Hyperion Greaves of the Tiger (10385, suffix 707) | 107.9 |  |  |  | 107.9 | 112.6 | 110.3 | 113.7 | 112.9 | top |  |
| 25 | Savage Gladiator Greaves (11731) | 103.0 |  |  |  | 103.0 | 107.8 | 105.0 | 112.8 | 110.5 | top, unvalued: set not in the sim |  |
| 29 | Beaststalker's Boots (16675) | 87.4 |  |  | 12.7 | 100.1 | 107.4 | 102.5 | 110.9 | 111.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Defiler's Leather Boots (20186) | 90.9 |  |  | 10.0 | 100.9 | 105.1 | 102.7 | 110.5 | 107.2 | set partner |  |
| 31 | Shadowcraft Boots (16711) | 75.0 |  |  | 12.7 | 87.7 | 110.3 | 89.7 | 98.6 | 98.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Defiler's Chain Greaves (20154) | 89.0 |  |  | 10.0 | 99.0 | 105.2 | 101.2 | 109.8 | 106.5 | set partner |  |
| 33 | Defiler's Mail Greaves (20199) | 89.0 |  |  | 10.0 | 99.0 | 105.2 | 101.2 | 109.8 | 106.5 | set partner |  |
| 41 | Blessed Plate Boots (250587) | 84.6 |  |  | 16.5 | 101.1 | 102.6 | 102.6 | 104.3 | 99.2 | set partner |  |
| 59 | Defiler's Lizardhide Boots (20167) | 82.6 |  |  | 3.7 | 86.3 | 89.5 | 87.9 | 94.6 | 90.3 | set partner |  |
| 115 | Defias Enforcer's Prowlers (287021) | 69.7 |  |  |  | 69.7 | 69.8 | 70.4 | 74.9 | 69.6 | unvalued: set not in the sim |  |
| 142 | Boots of Elements (16670) | 49.2 |  |  | 3.3 | 52.5 | 56.4 | 54.0 | 56.5 | 56.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Wildheart Boots (16715) | 31.7 |  |  | 13.8 | 45.5 | 46.7 | 46.2 | 48.9 | 45.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Dreadmist Sandals (16704) | 38.3 |  |  | 3.3 | 41.7 | 42.6 | 42.2 | 46.9 | 41.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Devout Sandals (16691) | 23.3 |  |  | 3.3 | 26.6 | 27.4 | 27.1 | 29.5 | 26.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 193 | Stormcloth Boots (10039) | 24.3 |  |  |  | 24.3 | 24.9 | 24.7 | 27.4 | 24.3 | unvalued: set not in the sim |  |
| 196 | Magister's Boots (16682) | 20.7 |  |  | 3.3 | 24.0 | 24.6 | 24.4 | 26.3 | 23.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (34 of 797 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 64.2 |  |  |  | 64.2 | 117.6 | 64.8 | 69.8 | 63.0 | top, guide |  |
| 2 | Cutthroat's Signet (272408) | 50.1 |  |  |  | 50.1 | 108.4 | 51.6 | 59.1 | 55.9 | top, guide |  |
| 3 | Blackstone Ring (17713) | 38.3 |  |  |  | 38.3 | 92.4 | 38.9 | 42.0 | 36.1 | top, guide |  |
| 4 | Venomvessel Ring (280015) | 26.9 |  |  |  | 26.9 | 87.5 | 27.6 | 32.1 | 24.4 | top, guide |  |
| 5 | Tarnished Elven Ring (18500) | 27.7 |  |  |  | 27.7 | 84.8 | 28.7 | 32.9 | 31.0 | top |  |
| 6 | Myrmidon's Signet (2246) | 71.2 |  |  |  | 71.2 | 72.1 | 71.9 | 78.6 | 75.6 | top, guide | yes |
| 7 | Rune Band of Wizardry (22339) | 21.6 |  |  |  | 21.6 | 76.4 | 22.2 | 25.4 | 19.3 | top, guide |  |
| 8 | Legionnaire's Band (19510) | 66.2 |  |  |  | 66.2 | 67.5 | 66.9 | 72.3 | 72.6 | top | yes |
| 9 | Ezra's Seal of Authenticity (276396) | 52.2 |  |  |  | 52.2 | 54.6 | 53.2 | 63.5 | 60.1 | top, guide |  |
| 10 | Channeler's Ring (272406) | 8.5 |  |  |  | 8.5 | 63.1 | 9.0 | 10.2 | 6.1 | top |  |
| 11 | Signet of the Soulless Rider (284102) | 37.4 |  |  |  | 37.4 | 63.0 | 37.6 | 38.2 | 36.1 | top, unvalued: set not in the sim |  |
| 12 | Ring of Awareness (272409) | 48.0 |  |  |  | 48.0 | 53.6 | 49.2 | 62.2 | 57.8 | top |  |
| 13 | Ring of Demonic Guile (18314) | 6.8 |  |  |  | 6.8 | 61.6 | 7.3 | 8.6 | 4.4 | top |  |
| 14 | Magma Forged Band (22255) | 54.3 |  |  |  | 54.3 | 56.5 | 55.1 | 60.5 | 61.4 | top |  |
| 15 | Band of the Ogre King (18522) | 56.9 |  |  |  | 56.9 | 55.6 | 57.0 | 60.6 | 57.1 | top, guide |  |
| 16 | Band of Flesh (13373) | 53.6 |  |  |  | 53.6 | 54.5 | 54.2 | 59.5 | 55.5 | top, guide |  |
| 17 | Band of the Steadfast Hero (22331) | 46.6 |  |  |  | 46.6 | 51.1 | 47.6 | 59.0 | 54.4 | top |  |
| 18 | Legionnaire's Band (19511) | 53.6 |  |  |  | 53.6 | 54.7 | 54.2 | 58.4 | 58.9 | top |  |
| 19 | Queen Guard's Royal Seal (284282) | 54.0 |  |  |  | 54.0 | 54.7 | 54.5 | 58.4 | 58.6 | top |  |
| 20 | Sawyer Family Seal (276333) | 54.7 |  |  |  | 54.7 | 56.0 | 54.9 | 58.5 | 56.0 | top |  |
| 21 | Drakeclaw Band of the Tiger (10795, suffix 695) | 47.9 |  |  |  | 47.9 | 51.6 | 48.8 | 56.0 | 57.3 | top |  |
| 21 | Drakeclaw Band of the Tiger (10795, suffix 694) | 47.6 |  |  |  | 47.6 | 51.6 | 48.6 | 56.0 | 57.5 | top |  |
| 22 | Painweaver Band (13098) | 53.5 |  |  |  | 53.5 | 52.3 | 53.6 | 57.1 | 54.8 | top, guide |  |
| 23 | Innervating Band (18701) | 47.1 |  |  |  | 47.1 | 51.0 | 48.2 | 55.0 | 56.0 | top |  |
| 24 | Opal Ring of the Beast (11980, suffix 990309) | 47.9 |  |  |  | 47.9 | 49.3 | 48.5 | 53.8 | 52.1 | top |  |
| 24 | Opal Ring of the Tiger (11980, suffix 699) | 49.6 |  |  |  | 49.6 | 50.9 | 50.2 | 53.4 | 55.9 | top |  |
| 25 | Ouroboros Ring (260216) | 51.5 |  |  |  | 51.5 | 51.9 | 52.1 | 55.6 | 51.1 | top |  |
| 26 | Prismatic Band of the Beast (12017, suffix 990309) | 47.9 |  |  |  | 47.9 | 49.3 | 48.5 | 53.8 | 52.1 | top |  |
| 26 | Prismatic Band of the Tiger (12017, suffix 697) | 47.2 |  |  |  | 47.2 | 48.6 | 47.8 | 51.0 | 53.5 | top |  |
| 27 | Naglering (11669) | 30.6 | 11.5 |  |  | 42.1 | 46.5 | 43.2 | 51.6 | 47.4 | top |  |
| 30 | Granite Ring of the Tiger (12005, suffix 696) | 45.1 |  |  |  | 45.1 | 46.2 | 45.7 | 48.5 | 50.8 | top |  |
| 33 | Band of Vigor (18302) | 46.3 |  |  |  | 46.3 | 47.2 | 46.8 | 50.8 | 50.5 | top |  |
| 36 | Engraved Band (260219) | 46.5 |  |  |  | 46.5 | 44.3 | 46.4 | 46.8 | 47.0 | top |  |
| 123 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (59 of 103 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 221.0 |  |  | 221.0 | 221.0 | 221.0 | 221.0 | 221.0 | top, current | yes |
| 2 | Adaptive Combat Assistant (272437) | 126.9 | 50.2 |  |  | 177.1 | 166.1 | 177.0 | 180.2 | 177.7 | top, current | yes |
| 3 | Royal Seal of Eldre'Thalas (18466) | 83.2 |  |  |  | 83.2 | 85.7 | 83.2 | 86.5 | 85.8 | top, guide |  |
| 4 | Smolderweb's Eye (13213) | 6.8 |  |  |  | 6.8 | 61.6 | 7.3 | 8.8 | 4.4 | top, guide |  |
| 5 | Heart of Wyrmthalak (22321) | 10.6 | 46.1 |  |  | 56.7 | 55.5 | 57.7 | 56.0 | 56.7 | top, guide |  |
| 6 | Rune of the Guard Captain (19120) | 19.4 |  |  |  | 19.4 | 57.1 | 19.8 | 20.7 | 17.8 | top, guide |  |
| 7 | Hand of Justice (11815) | 12.6 | 31.3 |  |  | 43.9 | 43.3 | 43.9 | 43.9 | 44.0 | top, guide |  |
| 8 | Darkmoon Card: Maelstrom (19289) | 0.0 | 43.6 |  |  | 43.6 | 43.6 | 43.6 | 43.6 | 43.6 | top, guide |  |
| 9 | Darkmoon Card: Heroism (19287) | 0.0 | 42.2 |  |  | 42.2 | 42.2 | 42.2 | 42.2 | 42.2 | top |  |
| 10 | Frostwolf Insignia Rank 6 (17909) | 22.4 |  |  |  | 22.4 | 26.4 | 24.2 | 38.5 | 40.0 | top, unvalued: unmodelled use |  |
| 11 | Behemoth Bones (280065) | 35.6 |  |  |  | 35.6 | 34.0 | 35.6 | 35.8 | 35.8 | top, guide |  |
| 12 | Defender's Grip Stabilizer (272440) | 15.8 |  |  |  | 15.8 | 24.9 | 17.3 | 32.2 | 29.7 | top, guide |  |
| 13 | Counterattack Lodestone (18537) | 31.4 |  |  |  | 31.4 | 30.0 | 31.4 | 31.6 | 31.6 | top, guide |  |
| 14 | Cannonball Runner (13382) | 3.4 |  |  |  | 3.4 | 30.8 | 3.7 | 4.3 | 2.2 | top, guide: unmodelled use |  |
| 15 | Scalding Flamehoof (280074) | 25.1 |  |  |  | 25.1 | 25.7 | 25.4 | 27.6 | 27.5 | top, guide |  |
| 16 | Lucky Shovelnose Tuft (280060) | 26.7 |  |  |  | 26.7 | 25.3 | 26.6 | 26.6 | 26.7 | top |  |
| 17 | Blackhand's Breadth (13965) | 25.1 |  |  |  | 25.1 | 24.1 | 25.0 | 25.9 | 26.1 | top, guide |  |
| 18 | Defiler's Talisman (20072) | 21.1 |  |  |  | 21.1 | 21.5 | 21.4 | 24.7 | 21.4 | top, unvalued: unmodelled use |  |
| 19 | Vigilance Charm (18370) | 24.3 |  |  |  | 24.3 | 23.0 | 24.2 | 24.2 | 24.2 | top |  |
| 20 | Shen'dralar Relic (277559) | 21.6 |  |  |  | 21.6 | 21.3 | 22.2 | 24.2 | 21.9 | top |  |
| 21 | Thaelemaches' Talisman (276337) | 23.8 |  |  |  | 23.8 | 22.4 | 24.2 | 23.5 | 23.9 | top |  |
| 22 | Relentless Raider's Seal (272060) | 20.9 |  |  |  | 20.9 | 20.9 | 21.3 | 23.8 | 21.2 | top |  |
| 23 | Defiler's Talisman (21115) | 17.6 |  |  |  | 17.6 | 17.9 | 17.8 | 20.6 | 17.8 | unvalued: unmodelled use |  |
| 24 | Darkspear Voodoo Seal (272061) | 17.6 |  |  |  | 17.6 | 17.9 | 17.8 | 20.6 | 17.8 | top |  |
| 25 | Smotts' Compass (4130) | 11.2 |  |  |  | 11.2 | 13.2 | 12.1 | 19.2 | 20.0 | guide |  |
| 26 | Mark of Tyranny (13966) | 11.2 |  |  |  | 11.2 | 13.2 | 12.1 | 19.2 | 20.0 | guide |  |
| 27 | Frostwolf Insignia Rank 3 (17906) | 11.2 |  |  |  | 11.2 | 13.2 | 12.1 | 19.2 | 20.0 | unvalued: unmodelled use |  |
| 28 | Frostwolf Insignia Rank 4 (17907) | 11.2 |  |  |  | 11.2 | 13.2 | 12.1 | 19.2 | 20.0 | unvalued: unmodelled use |  |
| 29 | Frostwolf Insignia Rank 5 (17908) | 11.2 |  |  |  | 11.2 | 13.2 | 12.1 | 19.2 | 20.0 | unvalued: unmodelled use |  |
| 30 | Arena Grand Master (19024) | 11.2 |  |  |  | 11.2 | 13.2 | 12.1 | 19.2 | 20.0 | top, guide: unmodelled use |  |
| 31 | The Lion Horn of Stormwind (14557) | 9.7 |  |  |  | 9.7 | 15.3 | 10.7 | 19.8 | 18.3 | guide |  |
| 34 | Hyper-Radiant Flame Reflector (18638) | 14.7 |  |  |  | 14.7 | 13.0 | 16.0 | 13.7 | 14.7 | unvalued: unmodelled use |  |
| 37 | Force of Will (11810) | 4.9 | 4.9 |  |  | 9.8 | 12.6 | 10.2 | 14.8 | 14.1 | guide |  |
| 42 | Glimmering Mithril Insignia (10418) | 11.6 |  |  |  | 11.6 | 12.4 | 12.0 | 11.9 | 11.0 | unvalued: unmodelled use |  |
| 53 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.2 | 0.0 | 0.6 | 0.2 | unvalued: unmodelled use |  |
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

## mainhand (45 of 736 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Alcor's Sunrazor (14555) | 8.2 | 26.6 | 303.4 |  | 338.2 | 337.2 | 338.9 | 337.6 | 338.2 | top | yes |
| 2 | Pip's Skinner (12709) | 21.0 |  | 280.5 |  | 301.4 | 300.5 | 301.5 | 301.5 | 301.6 | top |  |
| 3 | Iceblade Hacker (13952) | 0.0 | 301.4 |  |  | 301.4 | 301.4 | 301.4 | 301.4 | 301.4 | top, current |  |
| 4 | Bonescraper (13368) | 31.4 |  | 257.3 |  | 288.7 | 287.3 | 288.7 | 288.8 | 288.9 | top |  |
| 5 | Flurry Axe (871) | 0.0 | 93.1 | 187.6 |  | 280.8 | 280.8 | 280.8 | 280.8 | 280.8 | top |  |
| 6 | Dark Whisper Blade (20720) | 14.1 |  | 263.7 |  | 277.8 | 277.7 | 277.9 | 279.6 | 278.0 | top |  |
| 7 | Frightalon (14024) | 21.0 |  | 253.3 |  | 274.2 | 273.3 | 274.2 | 274.3 | 274.3 | top |  |
| 8 | Scarlet Kris (5267) | 38.4 |  | 224.3 |  | 262.7 | 265.4 | 263.5 | 269.2 | 268.7 | top |  |
| 9 | Julie's Dagger (6660) | 0.0 |  | 255.0 |  | 255.0 | 255.0 | 255.0 | 255.0 | 255.0 | top, unvalued: unmodelled chance on hit |  |
| 10 | Felstriker (12590) | 0.0 | 44.6 | 203.1 |  | 247.7 | 247.7 | 247.7 | 247.7 | 247.7 | top, guide |  |
| 11 | King Mosh's Tooth (286613) | 36.5 |  | 203.4 |  | 240.0 | 242.0 | 240.6 | 243.9 | 246.4 | top |  |
| 12 | Darrowspike (13984) | 0.0 | 25.3 | 221.1 |  | 246.4 | 246.4 | 246.4 | 246.4 | 246.4 | top |  |
| 13 | Hookfang Shanker (11635) | 0.0 | 10.5 | 229.4 |  | 239.9 | 239.9 | 239.9 | 239.9 | 239.9 | top |  |
| 14 | Lefty's Brass Knuckle (22317) | 44.4 |  | 188.1 |  | 232.5 | 234.3 | 233.2 | 236.6 | 239.4 | top |  |
| 15 | Shadowblade (2163) | 17.3 | 21.9 | 144.3 |  | 183.4 | 239.4 | 184.2 | 186.9 | 183.8 | top |  |
| 16 | Dire Nail of the Tiger (10828, suffix 689) | 34.0 |  | 198.3 |  | 232.4 | 233.0 | 232.7 | 234.7 | 236.3 | top |  |
| 16 | Dire Nail of the Tiger (10828, suffix 688) | 33.7 |  | 198.3 |  | 232.0 | 233.0 | 232.4 | 234.7 | 236.6 | top |  |
| 17 | Blood Talon (12795) | 0.0 | -3.1 | 235.9 |  | 232.8 | 232.8 | 232.8 | 232.8 | 232.8 | top |  |
| 18 | Tunnelweb Pincer (280085) | 39.4 |  | 182.5 |  | 221.9 | 223.4 | 222.5 | 227.1 | 226.6 | top |  |
| 19 | Darkspear Insurgent's Spellblade (272083) | 27.5 |  | 187.5 |  | 215.0 | 214.2 | 215.2 | 217.4 | 215.5 | top |  |
| 20 | Blade of the New Moon (18372) | 26.4 |  | 183.8 |  | 210.2 | 210.7 | 210.5 | 214.7 | 210.5 | top |  |
| 21 | Tooth of the Matriarch (280021) | 33.4 |  | 174.1 |  | 207.4 | 209.4 | 208.0 | 211.7 | 213.8 | top |  |
| 22 | Hanzo Sword (8190) | 0.0 | 19.7 | 193.2 |  | 212.9 | 212.9 | 212.9 | 212.9 | 212.9 | top |  |
| 25 | Vilerend Slicer (11603) | 0.0 | 23.4 | 187.7 |  | 211.1 | 211.1 | 211.1 | 211.1 | 211.1 | top, current |  |
| 26 | Greenhammer (279261) | 44.6 |  | 108.1 |  | 152.7 | 209.7 | 153.9 | 160.8 | 155.1 | guide |  |
| 28 | Enchanted Azsharite Felbane Dagger (10697) | 18.9 |  | 189.6 |  | 208.4 | 207.6 | 208.4 | 208.5 | 208.5 | unvalued: unmodelled use |  |
| 30 | Ironwood Blade (279259) | 47.4 |  | 105.8 |  | 153.2 | 207.3 | 153.8 | 158.4 | 150.9 | guide |  |
| 32 | Talon of Tor'Rel (280012) | 25.6 |  | 178.8 |  | 204.4 | 203.8 | 204.5 | 205.9 | 204.6 | guide |  |
| 33 | Mirah's Song (15806) | 40.6 |  | 156.1 |  | 196.7 | 197.7 | 197.2 | 199.7 | 201.8 | guide |  |
| 36 | Silent Fang (13953) | 0.0 |  | 196.0 |  | 196.0 | 196.0 | 196.0 | 196.0 | 196.0 | unvalued: unmodelled chance on hit |  |
| 53 | Ironfoe (11684) | 0.0 | 109.8 | 62.9 |  | 172.7 | 172.7 | 172.7 | 172.7 | 172.7 | guide |  |
| 56 | Scaleguard Scimitar (280022) | 62.0 |  | 105.4 |  | 167.4 | 168.0 | 167.6 | 170.9 | 168.7 | guide |  |
| 89 | Fist of Stone (17733) | 19.4 |  | 106.1 |  | 125.5 | 125.8 | 125.7 | 128.8 | 125.7 | unvalued: unmodelled chance on hit |  |
| 90 | Hurd Smasher (13198) | 0.0 |  | 127.8 |  | 127.8 | 127.8 | 127.8 | 127.8 | 127.8 | unvalued: unmodelled chance on hit |  |
| 100 | Cinderedge Crescent (280029) | 44.8 |  | 69.6 |  | 114.4 | 113.6 | 114.5 | 117.8 | 115.2 | guide |  |
| 102 | Fist of Stone (17943) | 4.6 |  | 105.2 |  | 109.8 | 110.1 | 110.0 | 109.9 | 109.6 | unvalued: unmodelled chance on hit |  |
| 107 | Thrash Blade (17705) | 0.0 | 91.8 | 15.0 |  | 106.8 | 106.8 | 106.8 | 106.8 | 106.8 | guide |  |
| 127 | Blade of Senseless Slaughter (284101) | 43.9 |  | 43.5 |  | 87.3 | 87.1 | 87.6 | 90.1 | 89.7 | unvalued: set not in the sim |  |
| 130 | Jang'thraze the Protector (9380) | 0.0 |  | 87.8 |  | 87.8 | 87.8 | 87.8 | 87.8 | 87.8 | unvalued: unmodelled use, chance on hit |  |
| 131 | Jang'thraze the Protector (11086) | 0.0 |  | 87.8 |  | 87.8 | 87.8 | 87.8 | 87.8 | 87.8 | unvalued: unmodelled use, chance on hit |  |
| 141 | Fist of the Damned (10804) | 2.4 |  | 78.9 |  | 81.3 | 82.7 | 81.6 | 83.9 | 83.5 | unvalued: unmodelled chance on hit |  |
| 145 | Krol Blade (2244) | 50.9 |  | 26.3 |  | 77.2 | 75.5 | 77.2 | 79.5 | 78.3 | guide |  |
| 164 | Dal'Rend's Sacred Charge (12940) | 34.8 |  | 26.4 |  | 61.2 | 59.7 | 61.2 | 62.0 | 62.2 | guide |  |
| 195 | Serenity (12781) | 0.0 |  | 25.6 |  | 25.6 | 25.6 | 25.6 | 25.6 | 25.6 | unvalued: unmodelled chance on hit |  |
| 197 | Demonfork (12621) | 0.0 |  | 17.2 |  | 17.2 | 17.2 | 17.2 | 17.2 | 17.2 | unvalued: unmodelled chance on hit |  |

## offhand (25 of 1092 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Immovable Object (19321) | 472.9 |  |  |  | 472.9 | 497.9 | 483.0 | 490.7 | 465.2 | top, guide | yes |
| 2 | Evergreen Shield (279262) | 462.5 |  |  |  | 462.5 | 486.2 | 473.3 | 480.5 | 453.1 | top, current |  |
| 3 | Intricately Runed Shield (18696) | 432.7 |  |  |  | 432.7 | 455.6 | 441.9 | 447.8 | 425.5 | top, guide |  |
| 4 | Barrier Shield (18499) | 424.9 |  |  |  | 424.9 | 446.4 | 434.4 | 433.4 | 410.6 | top, guide |  |
| 5 | Observer's Shield (18485) | 366.4 |  |  |  | 366.4 | 442.0 | 375.9 | 380.8 | 355.0 | top, guide |  |
| 6 | Petrified Bark Shield (18352) | 413.8 |  |  |  | 413.8 | 436.4 | 422.7 | 426.9 | 406.7 | top |  |
| 7 | Bloodfur Bulwark (280063) | 410.2 |  |  |  | 410.2 | 430.8 | 419.5 | 420.7 | 395.8 | top, guide |  |
| 8 | Avalanchion's Stony Hide (18673) | 405.0 |  |  |  | 405.0 | 426.8 | 414.1 | 421.2 | 397.4 | top, guide |  |
| 9 | Dreadguard's Protector (18756) | 406.2 |  |  |  | 406.2 | 425.1 | 415.3 | 418.3 | 397.0 | top, guide |  |
| 10 | Raptorscale Bulwark (280014) | 398.7 |  |  |  | 398.7 | 419.4 | 408.3 | 415.5 | 392.4 | top |  |
| 11 | Draconian Deflector (12602) | 391.2 |  |  |  | 391.2 | 419.0 | 402.3 | 416.4 | 392.7 | top, current |  |
| 12 | Fatebound Buckler (279831) | 393.0 |  |  |  | 393.0 | 413.1 | 401.5 | 407.9 | 388.7 | top |  |
| 13 | Skullflame Shield (1168) | 380.3 | 6.7 |  |  | 387.0 | 408.3 | 397.3 | 397.8 | 377.1 | top |  |
| 14 | Darrowshire Strongguard (14002) | 380.4 |  |  |  | 380.4 | 405.6 | 390.3 | 400.5 | 376.7 | top |  |
| 15 | Triumphant Shield of the Tiger (15687, suffix 699) | 383.7 |  |  |  | 383.7 | 404.6 | 392.7 | 397.6 | 381.5 | top |  |
| 16 | Masterwork Shield of the Tiger (10271, suffix 697) | 381.2 |  |  |  | 381.2 | 402.3 | 390.3 | 395.2 | 379.1 | top |  |
| 16 | Masterwork Shield of the Tiger (10271, suffix 698) | 381.6 |  |  |  | 381.6 | 402.3 | 390.5 | 395.1 | 378.9 | top |  |
| 17 | Hyperion Shield of the Tiger (10367, suffix 698) | 381.6 |  |  |  | 381.6 | 402.3 | 390.5 | 395.1 | 378.9 | top |  |
| 17 | Hyperion Shield of the Tiger (10367, suffix 697) | 381.2 |  |  |  | 381.2 | 402.3 | 390.3 | 395.2 | 379.1 | top |  |
| 18 | Exalted Shield of the Tiger (14982, suffix 698) | 381.6 |  |  |  | 381.6 | 402.3 | 390.5 | 395.1 | 378.9 | top |  |
| 18 | Exalted Shield of the Tiger (14982, suffix 697) | 381.2 |  |  |  | 381.2 | 402.3 | 390.3 | 395.2 | 379.1 | top |  |
| 19 | Sacred Protector (16998) | 380.1 |  |  |  | 380.1 | 401.6 | 389.5 | 395.4 | 371.3 | top |  |
| 20 | Crest of Retribution (13375) | 382.0 |  |  |  | 382.0 | 399.9 | 390.9 | 389.8 | 368.8 | top |  |
| 21 | Draconian Aegis of the Legion (22336) | 375.9 |  |  |  | 375.9 | 397.2 | 385.2 | 388.9 | 366.8 | top |  |
| 22 | Mercurial Guard of the Tiger (10158, suffix 697) | 375.1 |  |  |  | 375.1 | 395.8 | 384.0 | 388.8 | 373.0 | top |  |

## ranged (26 of 328 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Satyr's Bow (18323) | 11.0 |  |  |  | 11.0 | 65.6 | 11.5 | 12.8 | 8.6 | top, guide |  |
| 2 | Blackcrow (12651) | 12.4 |  |  |  | 12.4 | 62.4 | 13.0 | 15.0 | 11.9 | top, current |  |
| 3 | Deep Jungle Rifle (280020) | 26.9 |  |  |  | 26.9 | 53.8 | 27.2 | 29.3 | 25.8 | top, guide |  |
| 4 | Bloodseeker (19107) | 34.0 |  |  |  | 34.0 | 34.7 | 34.4 | 36.4 | 38.0 | top, guide |  |
| 5 | Eaglehorn Long Bow (13023) | 27.9 |  |  |  | 27.9 | 30.4 | 28.6 | 32.6 | 33.7 | top |  |
| 6 | Precisely Calibrated Boomstick (2100) | 27.1 |  |  |  | 27.1 | 28.3 | 27.5 | 30.0 | 31.7 | top, guide |  |
| 7 | Archstrike Bow of the Beast (15289, suffix 990031) | 27.9 |  |  |  | 27.9 | 28.8 | 28.3 | 31.4 | 30.4 | top |  |
| 7 | Archstrike Bow of the Tiger (15289, suffix 684) | 27.1 |  |  |  | 27.1 | 27.7 | 27.4 | 29.1 | 30.5 | top |  |
| 8 | Hawkeye Bow of the Beast (15296, suffix 990031) | 27.9 |  |  |  | 27.9 | 28.8 | 28.3 | 31.4 | 30.4 | top |  |
| 9 | Ankle Slicers (284587) | 28.4 |  |  |  | 28.4 | 28.2 | 28.6 | 31.1 | 28.7 | top |  |
| 10 | Heartseeking Crossbow (13040) | 25.8 |  |  |  | 25.8 | 28.1 | 26.4 | 30.1 | 31.1 | top |  |
| 11 | Carapace Spine Crossbow (18738) | 26.3 |  |  |  | 26.3 | 27.7 | 26.7 | 30.7 | 29.4 | top | yes |
| 12 | Gorewood Bow (16996) | 27.0 |  |  |  | 27.0 | 27.7 | 27.3 | 30.7 | 28.9 | top, guide |  |
| 13 | Outrider's Bow (19558) | 25.9 |  |  |  | 25.9 | 27.2 | 26.4 | 30.3 | 28.5 | top |  |
| 14 | Truesight Rifle (280083) | 28.0 |  |  |  | 28.0 | 27.2 | 28.0 | 29.6 | 28.6 | top, guide |  |
| 15 | Crystal Slugthrower (20722) | 28.0 |  |  |  | 28.0 | 27.2 | 28.1 | 29.3 | 28.2 | top |  |
| 16 | Ancient Bone Bow (18680) | 22.9 |  |  |  | 22.9 | 25.5 | 23.6 | 26.8 | 29.3 | top |  |
| 17 | Assassin's Throwing Axe (21135) | 22.9 |  |  |  | 22.9 | 25.5 | 23.6 | 26.8 | 29.3 | top |  |
| 18 | Escape Plan (287026) | 22.9 |  |  |  | 22.9 | 25.5 | 23.6 | 26.8 | 29.3 | top |  |
| 19 | Willey's Portable Howitzer (13380) | 26.3 |  |  |  | 26.3 | 26.2 | 26.5 | 29.0 | 26.6 | top |  |
| 20 | Guttbuster (13139) | 24.0 |  |  |  | 24.0 | 25.5 | 24.4 | 26.7 | 28.5 | top |  |
| 21 | Gryphonwing Long Bow (13022) | 23.7 |  |  |  | 23.7 | 25.7 | 24.3 | 27.7 | 28.4 | top |  |
| 22 | Blasthorn Bow of the Bandit (15288, suffix 990192) | 24.1 |  |  |  | 24.1 | 24.7 | 24.4 | 27.0 | 26.1 | top |  |
| 23 | Burnside Rifle of the Bandit (15324, suffix 990192) | 24.1 |  |  |  | 24.1 | 24.7 | 24.4 | 27.0 | 26.1 | top |  |
| 24 | Sharpshooter Harquebus of the Bandit (15325, suffix 990192) | 24.1 |  |  |  | 24.1 | 24.7 | 24.4 | 27.0 | 26.1 | top |  |
| 25 | Burstshot Harquebus (13248) | 24.6 |  |  |  | 24.6 | 24.4 | 24.7 | 27.0 | 24.8 | top |  |

