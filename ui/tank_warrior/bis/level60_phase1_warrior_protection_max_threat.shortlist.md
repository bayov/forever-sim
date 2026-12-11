# Shortlist: warrior_protection_max_threat

Made 2026-12-11 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `29ccc3b5d2f1d132793d`, in 3m8s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.1% (above 8% hit), Defense 312.0 (below 440 Defense), miss+dodge+parry+block 43.9% (below uncrushable).

Final set: hit 8.2% (above 8% hit), Defense 312.0 (below 440 Defense), miss+dodge+parry+block 44.0% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 50.8151, Crit 30.3755, Parry 4.1170, Hit 3.4646, Strength 2.7511, BlockValue 2.1263
- below 8% hit: Hit 63.0503, Expertise 52.3366, Crit 29.8085, Parry 4.4695, Strength 2.6299, BlockValue 2.0614
- above 8% hit: Expertise 50.8525, Crit 30.3736, Parry 4.3776, Hit 4.0092, Strength 2.7509, BlockValue 2.1256
- below 440 Defense: Expertise 55.6136, Crit 31.4854, Parry 4.1833, Hit 3.8849, Block 3.3855, Strength 2.7514
- above 440 Defense: Expertise 51.1845, Crit 31.3522, Strength 2.7378, Hit 2.7305, Parry 2.4440, BlockValue 2.0723
- below uncrushable: Expertise 51.4118, Crit 31.0977, Parry 5.0755, Block 3.9949, Hit 3.2885, Dodge 2.7963
- above uncrushable: Expertise 51.6786, Crit 31.3924, Hit 3.0987, Strength 2.7769, BlockValue 2.4259, Agility 1.5761

## head (39 of 2020 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 146.6 |  |  |  | 146.6 | 261.1 | 147.7 | 144.0 | 139.5 | 147.9 | 147.9 | top, current | yes |
| 2 | Stalwart Helm (250599) | 78.2 |  |  |  | 78.2 | 194.1 | 79.3 | 73.4 | 69.1 | 77.8 | 77.3 | top |  |
| 3 | Helm of the Unbreakable (278315) | 187.3 |  |  |  | 187.3 | 187.0 | 187.6 | 186.9 | 175.9 | 191.3 | 185.6 | top |  |
| 4 | Greathelm of the Colossus (278258) | 134.7 |  |  |  | 134.7 | 188.4 | 135.2 | 126.8 | 122.7 | 135.0 | 134.5 | top |  |
| 5 | Helm of the Executioner (22411) | 98.0 |  |  |  | 98.0 | 183.9 | 98.8 | 91.3 | 88.4 | 97.3 | 97.1 | top, guide |  |
| 6 | Mask of the Unforgiven (13404) | 58.7 |  |  |  | 58.7 | 178.0 | 60.0 | 58.8 | 54.0 | 61.4 | 56.7 | top, guide |  |
| 7 | Helm of Glory (280904) | 162.0 |  |  | 14.2 | 176.1 | 170.3 | 176.1 | 169.6 | 167.8 | 176.9 | 177.2 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 8 | Greathelm of Glory (280910) | 170.2 |  |  | 0.5 | 170.6 | 170.7 | 171.0 | 168.9 | 158.2 | 175.8 | 167.6 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 9 | Scarlet Executioner's Guise (284086) | 78.6 |  |  |  | 78.6 | 164.7 | 79.4 | 77.8 | 75.3 | 78.9 | 78.5 | top |  |
| 10 | Crown of Heroism (226860) | 142.5 |  |  | 13.8 | 156.3 | 151.5 | 156.3 | 149.3 | 148.0 | 156.5 | 156.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Moon Guard Warhelm (278524) | 154.2 |  |  |  | 154.2 | 149.0 | 154.2 | 150.8 | 150.3 | 155.2 | 155.8 | top |  |
| 12 | Mask of Festering Madness (278237) | 80.8 |  |  |  | 80.8 | 151.5 | 81.8 | 79.5 | 70.8 | 81.7 | 76.8 | top |  |
| 13 | Roostkeeper's Visage (278273) | 145.6 |  |  |  | 145.6 | 145.5 | 146.0 | 146.8 | 139.0 | 150.5 | 143.1 | top |  |
| 14 | Crown of the Blackmaw (278960) | 147.2 |  |  |  | 147.2 | 142.6 | 147.4 | 140.4 | 137.0 | 148.6 | 145.0 | top |  |
| 15 | Eye of Rend (12587) | 113.5 |  |  |  | 113.5 | 140.0 | 113.8 | 112.5 | 111.6 | 114.5 | 114.9 | top |  |
| 16 | Helm of the Empty Vessel (278432) | 132.4 |  |  |  | 132.4 | 128.0 | 132.6 | 125.3 | 120.5 | 132.9 | 130.8 | top |  |
| 17 | Faceguard of Heroism (226869) | 114.1 |  |  | 13.8 | 127.9 | 125.6 | 128.2 | 120.4 | 116.0 | 131.4 | 124.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 18 | Helm of Wrath (16963) | 126.3 |  |  |  | 126.3 | 124.0 | 126.6 | 117.0 | 111.6 | 130.4 | 122.0 | top, unvalued: Battlegear of Wrath: 3 piece bonus not modelled |  |
| 19 | Helm of Valor (16731) | 111.7 |  |  | 14.5 | 126.2 | 122.7 | 126.4 | 119.2 | 115.7 | 126.4 | 124.8 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Outlaw's Collar (279253) | 121.3 |  |  |  | 121.3 | 119.6 | 121.6 | 120.0 | 114.5 | 123.0 | 119.9 | top, guide |  |
| 21 | Crown of Tyranny (13359) | 120.4 |  |  |  | 120.4 | 116.5 | 120.4 | 116.4 | 116.1 | 120.8 | 121.2 | top |  |
| 22 | Mask of the Dreadmother (278936) | 113.9 |  |  |  | 113.9 | 112.8 | 114.4 | 111.9 | 104.3 | 119.2 | 109.1 | top |  |
| 23 | Defias Enforcer's Mask (287019) | 114.3 |  |  |  | 114.3 | 113.6 | 114.4 | 116.2 | 112.0 | 114.7 | 115.1 | top, guide: set not in the sim |  |
| 24 | Warbear Helm (252485) | 115.1 |  |  |  | 115.1 | 112.0 | 115.3 | 111.7 | 108.0 | 115.7 | 113.4 | top |  |
| 26 | Exalted Helmet of the Tiger (14979, suffix 723) | 110.0 |  |  |  | 110.0 | 106.5 | 110.2 | 106.2 | 99.3 | 111.5 | 107.9 | top |  |
| 31 | Imperial Plate Helm (12427) | 90.8 |  |  | 15.0 | 105.8 | 102.2 | 105.8 | 99.8 | 98.6 | 105.7 | 105.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 34 | Lightforge Helm (16727) | 98.4 |  |  | 2.3 | 100.7 | 97.4 | 100.8 | 94.1 | 91.0 | 100.8 | 99.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Shadowcraft Cap (16707) | 78.3 |  |  | 13.1 | 91.3 | 89.9 | 91.6 | 89.5 | 84.0 | 92.3 | 88.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Enchanted Thorium Helm (12620) | 87.8 |  |  |  | 87.8 | 86.5 | 88.1 | 81.4 | 76.8 | 91.4 | 84.4 | guide |  |
| 68 | Blessed Plate Helm (250593) | 66.9 |  |  | 18.7 | 85.7 | 82.8 | 85.7 | 80.4 | 79.0 | 85.5 | 85.5 | set partner |  |
| 77 | Savage Gladiator Helm (11729) | 83.4 |  |  |  | 83.4 | 81.3 | 83.6 | 79.2 | 75.7 | 83.7 | 81.7 | unvalued: set not in the sim |  |
| 78 | Beaststalker's Cap (16677) | 69.9 |  |  | 13.1 | 83.0 | 81.9 | 83.2 | 79.5 | 73.7 | 83.7 | 80.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Coif of Elements (16667) | 50.9 |  |  | 2.3 | 53.2 | 51.3 | 53.3 | 49.2 | 48.5 | 53.0 | 53.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Wildheart Cowl (16720) | 35.3 |  |  | 14.5 | 49.8 | 48.5 | 49.8 | 47.5 | 47.3 | 49.7 | 49.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Dreadmist Mask (16698) | 22.4 |  |  | 2.3 | 24.7 | 24.2 | 24.8 | 22.8 | 22.9 | 24.4 | 24.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Devout Crown (16693) | 18.7 |  |  | 2.3 | 21.1 | 20.6 | 21.1 | 19.3 | 19.4 | 20.7 | 20.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Magister's Crown (16686) | 16.6 |  |  | 2.3 | 18.9 | 18.4 | 18.9 | 17.4 | 17.4 | 18.6 | 18.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 223 | Twilight Cultist Cowl (20408) | 3.3 |  |  |  | 3.3 | 3.1 | 3.3 | 2.6 | 2.5 | 3.2 | 3.2 | unvalued: set not in the sim |  |
| 226 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (33 of 529 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 56.5 |  |  |  | 56.5 | 115.1 | 57.2 | 57.4 | 53.9 | 57.4 | 56.6 | top |  |
| 2 | Gorget of Remorse (278475) | 84.6 |  |  |  | 84.6 | 113.0 | 84.9 | 86.1 | 83.4 | 84.9 | 85.0 | top, current | yes |
| 3 | Great Bear's Mark (278323) | 100.2 |  |  |  | 100.2 | 101.0 | 100.4 | 104.3 | 98.2 | 103.1 | 99.5 | top |  |
| 4 | Beads of Ogre Might (22150) | 39.8 |  |  |  | 39.8 | 98.0 | 40.4 | 39.6 | 38.7 | 39.7 | 39.6 | top, guide |  |
| 5 | Skywarden Pendant (278298) | 35.7 |  |  |  | 35.7 | 95.2 | 36.5 | 36.1 | 31.7 | 36.2 | 33.8 | top |  |
| 6 | Horn of Ve'han (275736) | 15.7 |  |  |  | 15.7 | 94.0 | 16.6 | 15.9 | 12.8 | 17.5 | 13.5 | top, guide |  |
| 7 | Star of Mystaria (12103) | 11.7 |  |  |  | 11.7 | 89.1 | 12.4 | 11.7 | 10.4 | 11.3 | 11.1 | top |  |
| 8 | Sentimental Locket (276740) | 22.7 |  |  |  | 22.7 | 81.5 | 23.3 | 23.1 | 21.9 | 22.7 | 22.5 | top |  |
| 9 | Pendant of Celerity (22340) | 20.4 |  |  |  | 20.4 | 79.9 | 21.0 | 21.4 | 17.5 | 20.8 | 18.9 | top, guide |  |
| 10 | Riptide Pendant (278933) | 76.4 |  |  |  | 76.4 | 74.1 | 76.5 | 76.7 | 76.7 | 77.3 | 77.7 | top |  |
| 11 | Everstaring Abomination Eye (284097) | 16.9 |  |  |  | 16.9 | 76.2 | 17.4 | 16.2 | 15.4 | 16.4 | 16.3 | top |  |
| 12 | Seed of Unreason (278271) | 74.1 |  |  |  | 74.1 | 71.6 | 74.1 | 75.2 | 75.2 | 75.2 | 75.5 | top |  |
| 13 | Nacreous Shell Necklace (22403) | 12.8 |  |  |  | 12.8 | 72.1 | 13.3 | 12.6 | 11.6 | 12.4 | 12.3 | top |  |
| 14 | Amulet of the Darkmoon (19491) | 69.9 |  |  |  | 69.9 | 68.5 | 70.2 | 70.2 | 65.2 | 71.2 | 67.9 | top, guide |  |
| 15 | Mark of Fordring (15411) | 61.9 |  |  |  | 61.9 | 60.0 | 61.9 | 63.0 | 63.0 | 62.9 | 63.2 | top, guide |  |
| 16 | Eskhandar's Collar (18205) | 45.7 |  |  | 10.1 | 55.8 | 56.1 | 56.0 | 56.6 | 53.4 | 58.1 | 55.1 | top |  |
| 17 | Artifact Seeker's Pendant (277202) | 52.7 |  |  |  | 52.7 | 51.4 | 52.8 | 52.0 | 50.1 | 53.2 | 51.8 | top |  |
| 18 | Prismatic Pendant of the Tiger (12048, suffix 698) | 47.2 |  |  |  | 47.2 | 45.8 | 47.3 | 47.8 | 44.9 | 48.1 | 46.3 | top |  |
| 19 | Conqueror's Medallion (12059) | 47.3 |  |  |  | 47.3 | 45.9 | 47.4 | 46.7 | 45.5 | 47.6 | 46.8 | top |  |
| 20 | Imperial Jewel (11933) | 47.1 |  |  |  | 47.1 | 45.2 | 47.1 | 46.4 | 46.7 | 47.2 | 47.3 | top |  |
| 21 | Will of the Martyr (17044) | 46.7 |  |  |  | 46.7 | 44.9 | 46.7 | 45.9 | 46.2 | 46.8 | 46.9 | top, guide |  |
| 22 | Shockseed Amulet (278546) | 45.2 |  |  |  | 45.2 | 45.1 | 45.3 | 45.7 | 45.6 | 45.5 | 46.4 | top |  |
| 23 | Oath of Elune (278538) | 42.4 |  |  |  | 42.4 | 43.3 | 42.7 | 42.2 | 37.3 | 46.3 | 39.2 | top |  |
| 24 | Vermilion Necklace of the Tiger (12027, suffix 696) | 44.4 |  |  |  | 44.4 | 43.2 | 44.5 | 45.0 | 42.2 | 45.3 | 43.5 | top |  |
| 25 | Granite Necklace of the Tiger (12036, suffix 696) | 44.4 |  |  |  | 44.4 | 43.2 | 44.5 | 45.0 | 42.2 | 45.3 | 43.5 | top |  |
| 26 | Jungle Necklace of Strength (12046, suffix 307) | 41.3 |  |  |  | 41.3 | 39.4 | 41.3 | 41.3 | 41.1 | 41.7 | 41.7 | top |  |
| 26 | Jungle Necklace of the Tiger (12046, suffix 695) | 42.7 |  |  |  | 42.7 | 41.5 | 42.8 | 43.3 | 40.7 | 43.6 | 42.0 | top |  |
| 28 | Whisperchain Amulet (278453) | 42.3 |  |  |  | 42.3 | 41.5 | 42.3 | 42.6 | 42.7 | 42.8 | 43.2 | top |  |
| 29 | Emberfury Talisman (12929) | 41.8 |  |  |  | 41.8 | 40.8 | 41.9 | 42.0 | 41.7 | 42.4 | 43.0 | top |  |
| 30 | Woven Ivy Necklace (19159) | 42.0 |  |  |  | 42.0 | 41.1 | 42.1 | 41.7 | 39.5 | 42.5 | 41.0 | top |  |
| 31 | Quicksilver Pendant of Strength (12026, suffix 307) | 41.3 |  |  |  | 41.3 | 39.4 | 41.3 | 41.3 | 41.1 | 41.7 | 41.7 | top |  |
| 64 | Medallion of Grand Marshal Morris (13091) | 9.0 |  |  |  | 9.0 | 10.9 | 9.4 | 9.5 | 5.8 | 13.4 | 5.7 | guide |  |
| 75 | Lei of Lilies (1315) | 10.3 |  |  |  | 10.3 | 10.1 | 10.3 | 9.5 | 9.7 | 10.1 | 10.2 | unvalued: unmodelled use |  |

## shoulder (43 of 1774 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 133.0 |  |  |  | 133.0 | 189.4 | 133.8 | 127.8 | 119.7 | 136.6 | 129.1 | top |  |
| 2 | Shoulders of Glory (280903) | 168.0 |  |  | 14.2 | 182.1 | 179.8 | 182.3 | 180.6 | 171.5 | 183.3 | 181.4 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Shoulders of Glory (273946) | 155.3 |  |  | 14.2 | 169.5 | 167.3 | 169.7 | 167.9 | 159.6 | 170.6 | 168.8 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Pauldrons of Glory (280909) | 143.3 |  |  | 0.5 | 143.8 | 143.5 | 144.0 | 141.9 | 133.2 | 147.6 | 141.6 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 5 | Defiler's Plate Spaulders (20212) | 127.7 |  |  | 11.1 | 138.8 | 134.9 | 139.0 | 132.6 | 126.6 | 139.7 | 136.6 | top |  |
| 6 | Truestrike Shoulders (12927) | 51.4 |  |  |  | 51.4 | 139.0 | 52.2 | 49.9 | 48.1 | 51.0 | 50.8 | top, guide |  |
| 7 | Pauldrons of Glory (273950) | 131.1 |  |  | 0.5 | 131.6 | 131.2 | 131.8 | 129.7 | 121.9 | 134.9 | 129.7 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 8 | Lightforge Spaulders (16729) | 76.3 |  |  | 2.3 | 78.6 | 129.7 | 79.1 | 73.3 | 69.8 | 78.4 | 77.4 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Pauldrons of the Hollow God (278431) | 39.7 |  |  |  | 39.7 | 127.9 | 40.5 | 35.9 | 33.6 | 38.9 | 38.7 | top |  |
| 10 | Hermit's Pauldron (275737) | 50.1 |  |  |  | 50.1 | 125.5 | 50.8 | 48.0 | 45.7 | 50.0 | 49.7 | top |  |
| 11 | Drake Root Pauldrons (278394) | 122.4 |  |  |  | 122.4 | 118.9 | 122.8 | 116.6 | 109.6 | 124.0 | 118.2 | top |  |
| 12 | Defiler's Lamellar Spaulders (20184) | 122.5 |  |  |  | 122.5 | 118.7 | 122.7 | 116.7 | 110.6 | 123.5 | 120.4 | top |  |
| 13 | Twin Fang Mantle (278660) | 95.7 |  |  |  | 95.7 | 122.9 | 96.1 | 93.7 | 89.1 | 96.4 | 93.9 | top |  |
| 14 | Savage Gladiator Shoulders (277117) | 63.4 |  |  |  | 63.4 | 120.8 | 64.0 | 60.0 | 58.3 | 63.1 | 62.9 | top, guide: set not in the sim |  |
| 15 | Darkspear Spaulders (272108) | 120.0 |  |  |  | 120.0 | 116.2 | 120.0 | 113.3 | 112.1 | 120.2 | 120.5 | top |  |
| 16 | Spaulders of the King's Hunt (278410) | 61.9 |  |  |  | 61.9 | 120.4 | 62.6 | 58.5 | 53.1 | 62.1 | 59.5 | top |  |
| 17 | Spaulders of Lost Paths (278421) | 59.0 |  |  |  | 59.0 | 119.1 | 59.9 | 58.5 | 49.1 | 61.5 | 54.7 | top |  |
| 18 | Wyrmhide Spaulders (12082) | 25.7 |  |  |  | 25.7 | 114.1 | 26.5 | 25.1 | 23.1 | 25.4 | 25.1 | top |  |
| 19 | Spaulders of Heroism (226858) | 99.3 |  |  | 13.8 | 113.0 | 110.0 | 113.2 | 107.1 | 102.6 | 113.4 | 111.3 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 20 | Pauldrons of Heroism (226867) | 95.8 |  |  | 13.8 | 109.5 | 107.6 | 109.8 | 104.0 | 98.2 | 112.1 | 106.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 21 | Defiler's Leather Shoulders (20194) | 97.8 |  |  | 11.1 | 108.9 | 106.4 | 109.2 | 106.0 | 100.8 | 109.9 | 106.8 | top |  |
| 22 | Spaulders of Containment (287022) | 105.9 |  |  |  | 105.9 | 105.4 | 106.0 | 107.1 | 102.2 | 106.3 | 106.6 | top, guide |  |
| 23 | Darkspear Epaulets (272106) | 104.6 |  |  |  | 104.6 | 103.1 | 104.9 | 103.2 | 95.1 | 106.7 | 102.1 | top |  |
| 24 | Spaulders of Valor (16733) | 88.2 |  |  | 14.5 | 102.8 | 100.8 | 103.0 | 97.5 | 92.5 | 104.8 | 100.1 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Pauldrons of Zin-Azshari (278526) | 104.2 |  |  |  | 104.2 | 99.9 | 104.2 | 97.5 | 95.9 | 104.1 | 104.1 | top |  |
| 27 | Darkspear Pauldrons (272105) | 96.1 |  |  |  | 96.1 | 94.9 | 96.4 | 96.3 | 88.7 | 98.2 | 93.7 | top |  |
| 29 | Defiler's Mail Pauldrons (20203) | 82.0 |  |  | 11.1 | 93.1 | 90.7 | 93.2 | 89.0 | 85.7 | 93.5 | 91.7 | top |  |
| 30 | Black Dragonscale Shoulders (15051) | 73.3 |  |  | 19.4 | 92.6 | 89.4 | 92.6 | 88.9 | 88.2 | 92.7 | 92.9 | top |  |
| 38 | Ebonsteel Spaulders (12557) | 82.5 |  |  |  | 82.5 | 79.9 | 82.6 | 76.1 | 72.3 | 82.7 | 81.0 | guide |  |
| 42 | Defiler's Chain Pauldrons (20158) | 68.6 |  |  | 11.1 | 79.7 | 78.7 | 80.0 | 76.3 | 70.4 | 80.5 | 77.0 | set partner |  |
| 45 | Imperial Plate Shoulders (12428) | 64.1 |  |  | 15.0 | 79.2 | 76.6 | 79.1 | 74.4 | 73.4 | 79.0 | 79.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 46 | Shadowcraft Spaulders (16708) | 53.8 |  |  | 13.1 | 66.8 | 78.3 | 67.2 | 66.2 | 59.8 | 68.0 | 64.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Defias Enforcer's Shoulderpads (276741) | 68.6 |  |  |  | 68.6 | 66.3 | 68.6 | 66.9 | 66.9 | 68.8 | 69.1 | unvalued: set not in the sim |  |
| 80 | Beaststalker's Mantle (16679) | 50.0 |  |  | 13.1 | 63.0 | 62.1 | 63.2 | 59.6 | 56.3 | 63.2 | 61.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Blessed Plate Pauldrons (250586) | 43.9 |  |  | 18.7 | 62.6 | 60.8 | 62.6 | 58.3 | 57.2 | 62.4 | 62.3 | set partner |  |
| 86 | Sentinel's Pauldrons (250577) | 56.8 |  |  |  | 56.8 | 56.7 | 57.1 | 52.9 | 48.2 | 61.0 | 53.3 | guide |  |
| 94 | Stormshroud Shoulders (15058) | 50.2 |  |  | 5.8 | 56.0 | 56.1 | 56.2 | 55.7 | 52.1 | 58.3 | 55.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 119 | Pauldrons of Elements (16669) | 43.0 |  |  | 2.3 | 45.3 | 44.3 | 45.4 | 41.8 | 41.1 | 45.0 | 45.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Wildheart Spaulders (16718) | 17.5 |  |  | 14.5 | 32.0 | 31.5 | 32.0 | 30.0 | 29.8 | 31.7 | 31.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Dreadmist Mantle (16701) | 20.3 |  |  | 2.3 | 22.6 | 22.2 | 22.7 | 20.9 | 21.0 | 22.3 | 22.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 191 | Magister's Mantle (16689) | 11.4 |  |  | 2.3 | 13.7 | 13.4 | 13.7 | 12.6 | 12.5 | 13.5 | 13.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 202 | Devout Mantle (16695) | 8.4 |  |  | 2.3 | 10.7 | 10.5 | 10.7 | 9.7 | 9.6 | 10.6 | 10.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 222 | Twilight Cultist Mantle (20406) | 3.0 |  |  |  | 3.0 | 2.9 | 3.0 | 2.4 | 2.3 | 3.0 | 3.0 | unvalued: set not in the sim |  |

## back (32 of 1113 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Unerring (278412) | 71.5 |  |  |  | 71.5 | 129.0 | 72.2 | 70.9 | 67.8 | 71.9 | 70.5 | top, current | yes |
| 2 | Eskhandar's Pelt (18204) | 51.9 |  |  | 10.1 | 62.0 | 120.6 | 62.5 | 61.7 | 60.7 | 62.2 | 62.4 | top |  |
| 3 | Howler's Furs (272414) | 48.1 |  |  |  | 48.1 | 105.9 | 48.7 | 47.4 | 46.4 | 48.0 | 47.9 | top, guide |  |
| 4 | Cloak of the Verdant Conclave (278446) | 97.7 |  |  |  | 97.7 | 99.0 | 97.9 | 101.4 | 94.4 | 101.3 | 96.3 | top |  |
| 5 | Astral Veil (278539) | 20.9 |  |  |  | 20.9 | 86.0 | 21.6 | 20.0 | 18.8 | 20.4 | 20.3 | top |  |
| 6 | Stalwart Cloak (272415) | 24.5 |  |  |  | 24.5 | 83.5 | 25.0 | 22.4 | 21.3 | 23.9 | 23.8 | top, guide |  |
| 7 | Omenfur Pelt (278962) | 51.2 |  |  |  | 51.2 | 80.6 | 51.8 | 50.7 | 45.5 | 51.9 | 48.7 | top |  |
| 8 | Decayer's Drape (278270) | 17.7 |  |  |  | 17.7 | 78.6 | 18.3 | 18.0 | 16.2 | 17.1 | 17.9 | top |  |
| 9 | Drape of the Black Thorn (278215) | 68.5 |  |  |  | 68.5 | 66.8 | 68.5 | 67.6 | 67.9 | 69.0 | 69.4 | top |  |
| 10 | Arcanoweave Cloak (272411) | 9.6 |  |  |  | 9.6 | 68.9 | 10.2 | 9.6 | 8.2 | 9.4 | 9.2 | top |  |
| 11 | Cloak of Flames (3475) | 7.9 |  |  |  | 7.9 | 67.1 | 8.4 | 7.5 | 5.8 | 7.7 | 7.7 | top |  |
| 12 | Shroud of Bygone Thrones (278514) | 63.8 |  |  |  | 63.8 | 62.2 | 64.0 | 63.0 | 60.0 | 64.5 | 62.6 | top |  |
| 13 | Deathguard's Cloak (20068) | 63.7 |  |  |  | 63.7 | 61.5 | 63.7 | 62.5 | 61.4 | 64.1 | 63.3 | top |  |
| 14 | Shroud of Domination (22337) | 57.4 |  |  |  | 57.4 | 55.1 | 57.4 | 56.2 | 56.1 | 57.6 | 57.6 | top |  |
| 15 | Pale Moon Cloak (18734) | 40.5 |  |  |  | 40.5 | 56.9 | 40.6 | 39.1 | 38.9 | 40.4 | 40.4 | top |  |
| 16 | Phantom Commander Cloak (278259) | 51.9 |  |  |  | 51.9 | 51.2 | 52.2 | 52.7 | 46.6 | 53.4 | 49.5 | top |  |
| 17 | Cape of the Black Baron (13340) | 52.0 |  |  |  | 52.0 | 50.8 | 52.2 | 52.4 | 48.3 | 53.1 | 50.5 | top |  |
| 18 | Stoneskin Gargoyle Cape (13397) | 52.1 |  |  |  | 52.1 | 50.8 | 52.2 | 50.5 | 48.3 | 52.4 | 51.1 | top, guide |  |
| 19 | Phantasmal Cloak (18689) | 50.3 |  |  |  | 50.3 | 48.4 | 50.3 | 48.2 | 48.0 | 50.3 | 50.3 | top |  |
| 20 | Fel Cape (279269) | 49.5 |  |  |  | 49.5 | 48.5 | 49.5 | 48.7 | 48.9 | 49.8 | 50.2 | top, guide |  |
| 21 | Windserpent Scaled Cloak (284866) | 20.4 |  |  |  | 20.4 | 50.1 | 20.7 | 20.8 | 17.4 | 20.9 | 19.0 | top |  |
| 22 | Cloak of the Tidemistress (276737) | 20.2 |  |  |  | 20.2 | 49.5 | 20.5 | 18.3 | 17.8 | 19.7 | 19.7 | top, guide |  |
| 23 | Horseman's Unyielding Shroud (284100) | 48.5 |  |  |  | 48.5 | 46.7 | 48.5 | 46.9 | 47.2 | 48.4 | 48.5 | top, unvalued: set not in the sim |  |
| 24 | Chromatic Cloak (18509) | 46.3 |  |  |  | 46.3 | 45.1 | 46.3 | 45.6 | 44.9 | 46.9 | 47.5 | top |  |
| 25 | Master's Cloak of the Tiger (10249, suffix 696) | 46.4 |  |  |  | 46.4 | 45.1 | 46.6 | 46.7 | 43.7 | 47.3 | 45.5 | top |  |
| 26 | Adventurer's Cape of the Tiger (10258, suffix 696) | 46.4 |  |  |  | 46.4 | 45.1 | 46.6 | 46.7 | 43.7 | 47.3 | 45.5 | top |  |
| 27 | Masterwork Cape of the Tiger (10267, suffix 696) | 46.4 |  |  |  | 46.4 | 45.1 | 46.6 | 46.7 | 43.7 | 47.3 | 45.5 | top |  |
| 28 | Supreme Cape of the Tiger (15437, suffix 696) | 46.4 |  |  |  | 46.4 | 45.1 | 46.6 | 46.7 | 43.7 | 47.3 | 45.5 | top |  |
| 29 | Shadewood Cloak (18328) | 46.2 |  |  |  | 46.2 | 44.4 | 46.2 | 45.1 | 45.0 | 46.4 | 46.4 | top |  |
| 33 | Shifting Cloak (18511) | 40.4 |  |  |  | 40.4 | 41.3 | 40.8 | 41.1 | 33.2 | 43.2 | 36.7 | guide |  |
| 53 | Shadow Prowler's Cloak (22269) | 38.7 |  |  |  | 38.7 | 38.4 | 38.9 | 38.4 | 34.1 | 39.5 | 36.7 | guide |  |
| 82 | Redoubt Cloak (18495) | 19.1 |  |  |  | 19.1 | 20.1 | 19.3 | 18.1 | 15.7 | 21.9 | 16.6 | guide |  |

## chest (46 of 2470 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Glory (280902) | 202.3 |  |  | 14.2 | 216.5 | 315.6 | 217.4 | 215.7 | 204.7 | 216.8 | 216.9 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Breastplate of Heroism (226862) | 145.6 |  |  | 13.8 | 159.4 | 214.3 | 160.1 | 151.5 | 145.2 | 159.7 | 157.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Scarletfang Vest (278935) | 75.9 |  |  |  | 75.9 | 195.9 | 77.4 | 77.6 | 65.1 | 77.3 | 71.8 | top |  |
| 4 | Chestguard of Glory (280908) | 137.5 |  |  | 0.5 | 138.0 | 194.8 | 138.9 | 129.9 | 121.7 | 141.9 | 133.4 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 5 | Warplate of Burden (278452) | 185.2 |  |  |  | 185.2 | 179.1 | 185.3 | 180.0 | 171.8 | 187.6 | 184.1 | top |  |
| 6 | Breastplate of Bloodthirst (12757) | 129.7 |  |  |  | 129.7 | 186.5 | 130.7 | 128.3 | 119.0 | 131.4 | 126.1 | top |  |
| 7 | Dynastic Breastplate (279486) | 177.9 |  |  |  | 177.9 | 171.8 | 177.8 | 169.8 | 167.8 | 178.6 | 179.0 | top |  |
| 8 | Dawn Armor (252483) | 106.1 |  |  |  | 106.1 | 164.7 | 107.1 | 108.0 | 96.0 | 109.0 | 102.4 | top, guide |  |
| 9 | Timbermaw Tunic (252484) | 161.3 |  |  |  | 161.3 | 156.3 | 161.5 | 161.6 | 155.6 | 164.0 | 161.0 | top |  |
| 10 | Furbolg Rib Protector (280084) | 72.1 |  |  |  | 72.1 | 160.4 | 73.1 | 69.2 | 61.4 | 72.6 | 68.8 | top |  |
| 11 | Convergence Plate (278500) | 159.6 |  |  |  | 159.6 | 154.0 | 159.7 | 149.9 | 144.3 | 160.1 | 157.9 | top |  |
| 12 | Vest of the Lightless Sky (278509) | 158.0 |  |  |  | 158.0 | 153.8 | 158.3 | 156.3 | 151.0 | 159.9 | 157.1 | top |  |
| 13 | Chestguard of Heroism (226872) | 137.0 |  |  | 13.8 | 150.7 | 148.2 | 151.1 | 143.0 | 134.8 | 155.0 | 145.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 14 | Burnished Pridescales (280073) | 97.2 |  |  |  | 97.2 | 153.0 | 97.7 | 89.8 | 87.0 | 96.7 | 96.5 | top, guide |  |
| 15 | Savage Gladiator Chain (11726) | 151.0 |  |  |  | 151.0 | 147.0 | 151.2 | 148.3 | 143.4 | 152.8 | 150.8 | top, guide: set not in the sim |  |
| 16 | Breastplate of the Chromatic Flight (12895) | 148.7 |  |  |  | 148.7 | 145.0 | 149.0 | 140.4 | 131.8 | 152.0 | 144.9 | top, guide |  |
| 17 | Tunic of the Restless (278449) | 87.1 |  |  |  | 87.1 | 145.8 | 88.0 | 85.5 | 76.1 | 88.3 | 82.8 | top |  |
| 18 | Onyxia Scale Breastplate (15141) | 143.3 |  |  |  | 143.3 | 139.1 | 143.5 | 138.2 | 132.0 | 144.9 | 142.7 | top |  |
| 19 | Wildfang Chainmail (278544) | 84.6 |  |  |  | 84.6 | 142.8 | 85.4 | 80.5 | 72.4 | 85.3 | 81.0 | top |  |
| 20 | Robes of Dark Summons (280057) | 29.9 |  |  |  | 29.9 | 136.5 | 31.0 | 28.7 | 26.7 | 29.2 | 29.0 | top |  |
| 22 | Ritualforged Breastplate (280210) | 134.5 |  |  |  | 134.5 | 130.5 | 134.8 | 129.8 | 123.6 | 135.6 | 132.3 | top |  |
| 23 | Chain of the Dark Elder (278314) | 132.5 |  |  |  | 132.5 | 128.0 | 132.7 | 129.5 | 122.6 | 134.2 | 130.7 | top |  |
| 24 | Breastplate of Valor (16730) | 117.1 |  |  | 14.5 | 131.7 | 127.8 | 131.8 | 123.6 | 119.4 | 131.8 | 130.1 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Shadowcraft Tunic (16721) | 69.3 |  |  | 13.1 | 82.4 | 129.4 | 83.1 | 81.4 | 73.2 | 83.5 | 78.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Dreambound Husk (278429) | 123.3 |  |  |  | 123.3 | 120.9 | 123.7 | 120.4 | 115.8 | 128.5 | 120.0 | top |  |
| 27 | Cuirass of the Broken Oath (278275) | 120.7 |  |  |  | 120.7 | 118.7 | 121.0 | 117.2 | 109.3 | 122.4 | 118.1 | top |  |
| 28 | Ogre Forged Hauberk (18530) | 118.6 |  |  |  | 118.6 | 115.9 | 118.8 | 116.1 | 109.7 | 120.3 | 117.1 | top |  |
| 30 | Exalted Harness of the Tiger (14975, suffix 723) | 116.4 |  |  |  | 116.4 | 112.6 | 116.6 | 111.4 | 104.1 | 117.8 | 114.3 | top |  |
| 31 | Tombstone Breastplate (13944) | 115.2 |  |  |  | 115.2 | 112.0 | 115.2 | 114.7 | 114.0 | 116.6 | 117.2 | top |  |
| 34 | Blessed Plate Chest (250594) | 96.4 |  |  | 18.7 | 115.2 | 111.1 | 115.2 | 108.7 | 106.9 | 115.2 | 115.1 | set partner |  |
| 37 | Imperial Plate Chest (12422) | 96.7 |  |  | 15.0 | 111.7 | 107.9 | 111.7 | 104.6 | 103.1 | 111.6 | 111.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 39 | Black Dragonscale Breastplate (15050) | 90.0 |  |  | 19.4 | 109.4 | 105.3 | 109.3 | 104.7 | 103.4 | 109.6 | 109.9 | set partner |  |
| 40 | Lightforge Breastplate (16726) | 106.8 |  |  | 2.3 | 109.2 | 105.3 | 109.1 | 101.3 | 99.7 | 109.1 | 109.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Beaststalker's Tunic (16674) | 93.3 |  |  | 13.1 | 106.3 | 104.2 | 106.6 | 102.5 | 96.0 | 107.4 | 103.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Enchanted Thorium Breastplate (12618) | 95.7 |  |  |  | 95.7 | 94.0 | 96.0 | 87.8 | 82.9 | 99.1 | 92.2 | guide |  |
| 63 | Defias Enforcer's Chest (287020) | 95.2 |  |  |  | 95.2 | 92.9 | 95.4 | 94.0 | 87.6 | 96.6 | 92.7 | unvalued: set not in the sim |  |
| 64 | Ornate Adamantium Breastplate (15413) | 91.3 |  |  |  | 91.3 | 89.9 | 91.6 | 82.4 | 76.6 | 95.1 | 87.3 | guide |  |
| 97 | Bloodmail Hauberk (14611) | 65.4 |  |  | 16.5 | 81.9 | 80.6 | 82.0 | 77.8 | 73.6 | 83.5 | 80.1 | set partner |  |
| 105 | Stormshroud Armor (15056) | 70.2 |  |  | 5.8 | 76.0 | 75.6 | 76.1 | 77.4 | 73.3 | 79.2 | 76.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 160 | Vest of Elements (16666) | 39.0 |  |  | 2.3 | 41.3 | 40.4 | 41.4 | 36.8 | 35.8 | 40.7 | 41.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 169 | Wildheart Vest (16706) | 23.5 |  |  | 14.5 | 38.0 | 37.3 | 38.0 | 35.1 | 34.9 | 37.6 | 37.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 206 | Dragonscale Breastplate (8367) | 29.6 |  |  |  | 29.6 | 28.3 | 29.6 | 25.2 | 23.8 | 29.4 | 29.6 | unvalued: unmodelled use |  |
| 213 | Dreadmist Robe (16700) | 26.7 |  |  | 2.3 | 29.0 | 29.2 | 29.1 | 26.9 | 26.9 | 28.4 | 29.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 236 | Devout Robe (16690) | 19.7 |  |  | 2.3 | 22.0 | 21.5 | 22.0 | 20.0 | 20.1 | 21.6 | 21.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 246 | Magister's Robes (16688) | 16.7 |  |  | 2.3 | 19.0 | 18.5 | 19.1 | 17.4 | 17.3 | 18.8 | 18.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 288 | Twilight Cultist Robe (20407) | 4.0 |  |  |  | 4.0 | 3.8 | 4.0 | 3.2 | 3.0 | 4.0 | 4.0 | unvalued: set not in the sim |  |

## wrist (40 of 1543 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleborn Armbraces (12936) | 48.8 |  |  |  | 48.8 | 107.1 | 49.3 | 47.4 | 45.3 | 49.2 | 49.2 | top, guide |  |
| 2 | Spike Crested Bracers (280061) | 52.0 |  |  |  | 52.0 | 103.7 | 52.5 | 48.8 | 47.2 | 51.6 | 51.5 | top, guide |  |
| 3 | Gargantuan Wristguards (280010) | 53.3 |  |  |  | 53.3 | 99.0 | 53.8 | 49.9 | 48.4 | 53.0 | 52.9 | top, guide |  |
| 4 | Dream Prison Shackles (278507) | 45.5 |  |  |  | 45.5 | 98.7 | 46.2 | 41.2 | 37.6 | 47.0 | 43.0 | top |  |
| 5 | Bearclaw Bracers (278322) | 97.4 |  |  |  | 97.4 | 94.2 | 97.4 | 94.1 | 93.2 | 98.0 | 98.3 | top, current | yes |
| 6 | Astral Bindings (278300) | 94.1 |  |  |  | 94.1 | 95.1 | 94.4 | 96.7 | 90.7 | 97.1 | 92.9 | top |  |
| 7 | Berserker Bracers (19578) | 94.0 |  |  |  | 94.0 | 90.7 | 94.0 | 90.3 | 87.1 | 94.6 | 93.1 | top |  |
| 8 | Blackmist Armguards (12966) | 34.6 |  |  |  | 34.6 | 93.2 | 35.2 | 33.2 | 32.1 | 34.3 | 34.1 | top |  |
| 9 | Slashclaw Bracers (13211) | 30.6 |  |  |  | 30.6 | 89.7 | 31.2 | 29.3 | 25.9 | 30.6 | 29.2 | top, guide |  |
| 10 | Bracers of Royal Authority (278549) | 87.7 |  |  |  | 87.7 | 84.0 | 87.6 | 83.6 | 82.6 | 87.9 | 87.8 | top |  |
| 11 | Time-Forgotten Bindings (287041) | 24.9 |  |  |  | 24.9 | 83.9 | 25.5 | 22.7 | 21.4 | 24.4 | 24.3 | top |  |
| 12 | Black Court Bindings (279047) | 24.0 |  |  |  | 24.0 | 83.0 | 24.7 | 23.2 | 22.0 | 23.6 | 23.5 | top |  |
| 13 | Berserker Bracers (19580) | 82.2 |  |  |  | 82.2 | 79.3 | 82.3 | 79.1 | 76.4 | 82.8 | 81.5 | top |  |
| 14 | Bracers of Heroism (226863) | 68.6 |  |  | 13.8 | 82.3 | 80.0 | 82.4 | 78.5 | 76.4 | 82.5 | 81.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Bracers of Natural Order (278458) | 76.6 |  |  |  | 76.6 | 74.2 | 76.7 | 74.3 | 71.7 | 77.2 | 75.8 | top |  |
| 16 | Dreamsap Wristguards (278542) | 17.9 |  |  |  | 17.9 | 77.1 | 18.5 | 16.9 | 15.7 | 17.6 | 17.4 | top |  |
| 17 | Forest Stalker's Bracers (19587) | 75.1 |  |  |  | 75.1 | 73.4 | 75.3 | 74.7 | 69.3 | 76.4 | 73.0 | top |  |
| 18 | Wristguards of Heroism (226865) | 59.5 |  |  | 13.8 | 73.3 | 71.9 | 73.4 | 69.5 | 66.9 | 74.5 | 71.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 19 | Vambraces of the Sadist (13400) | 72.2 |  |  |  | 72.2 | 69.9 | 72.1 | 69.8 | 69.0 | 72.7 | 73.0 | top, guide |  |
| 20 | Gordok Bracers of Power (18533) | 68.9 |  |  |  | 68.9 | 66.1 | 68.9 | 65.5 | 64.6 | 69.1 | 69.0 | top |  |
| 21 | Blessed Plate Bracers (250590) | 49.7 |  |  | 18.7 | 68.4 | 66.4 | 68.4 | 65.6 | 64.8 | 68.5 | 68.4 | top |  |
| 22 | Bracers of Valor (16735) | 52.7 |  |  | 14.5 | 67.3 | 65.9 | 67.4 | 63.8 | 61.8 | 68.1 | 66.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Tranquil Wristguards (279256) | 67.9 |  |  |  | 67.9 | 65.3 | 67.9 | 64.9 | 64.5 | 68.0 | 68.0 | top |  |
| 24 | Vambraces of Bound Spirit (278445) | 64.2 |  |  |  | 64.2 | 63.1 | 64.5 | 59.9 | 56.3 | 66.4 | 60.2 | top |  |
| 25 | Forest Stalker's Bracers (19589) | 64.6 |  |  |  | 64.6 | 63.2 | 64.8 | 64.3 | 59.5 | 65.8 | 62.7 | top |  |
| 26 | Bands of the Abyss (278435) | 64.3 |  |  |  | 64.3 | 63.0 | 64.5 | 63.3 | 59.1 | 65.2 | 62.4 | top |  |
| 27 | Windtalker's Wristguards (19582) | 63.9 |  |  |  | 63.9 | 61.2 | 63.9 | 61.4 | 61.1 | 64.0 | 64.0 | top |  |
| 28 | Black Steel Bindings (22205) | 63.2 |  |  |  | 63.2 | 61.2 | 63.3 | 60.2 | 57.6 | 63.6 | 62.4 | top, guide |  |
| 30 | Fel Hardened Bracers (18754) | 60.7 |  |  |  | 60.7 | 58.9 | 60.8 | 57.1 | 55.3 | 61.9 | 59.6 | top |  |
| 32 | Officer's Wristguards (250581) | 60.7 |  |  |  | 60.7 | 58.6 | 60.7 | 58.0 | 55.8 | 61.1 | 60.0 | top |  |
| 33 | Bracers of the Eclipse (18375) | 59.3 |  |  |  | 59.3 | 57.6 | 59.4 | 58.3 | 55.7 | 59.9 | 58.2 | top |  |
| 34 | Imperial Plate Bracers (12425) | 44.7 |  |  | 15.0 | 59.7 | 58.0 | 59.7 | 56.8 | 56.2 | 59.7 | 59.7 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 36 | Lightforge Bracers (16722) | 54.4 |  |  | 2.3 | 56.7 | 54.9 | 56.8 | 53.5 | 51.5 | 56.9 | 56.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Beaststalker's Bindings (16681) | 41.3 |  |  | 13.1 | 54.4 | 53.9 | 54.6 | 53.1 | 48.8 | 55.1 | 52.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Shadowcraft Bracers (16710) | 36.3 |  |  | 13.1 | 49.3 | 49.1 | 49.5 | 48.9 | 44.8 | 50.1 | 47.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Bindings of Elements (16671) | 17.1 |  |  | 2.3 | 19.5 | 36.8 | 19.6 | 17.5 | 16.9 | 19.2 | 19.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Wildheart Bracers (16714) | 18.2 |  |  | 14.5 | 32.6 | 31.8 | 32.6 | 31.9 | 31.6 | 32.7 | 32.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Dreadmist Bracers (16703) | 13.3 |  |  | 2.3 | 15.6 | 15.3 | 15.7 | 14.4 | 14.6 | 15.4 | 15.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Devout Bracers (16697) | 10.0 |  |  | 2.3 | 12.3 | 12.1 | 12.3 | 11.4 | 11.4 | 12.1 | 12.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Magister's Bindings (16683) | 9.0 |  |  | 2.3 | 11.3 | 11.6 | 11.3 | 10.7 | 10.6 | 11.1 | 11.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (45 of 1910 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gauntlets of Glory (280899) | 167.5 |  |  | 14.2 | 181.6 | 180.1 | 181.8 | 182.2 | 172.2 | 183.1 | 181.0 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Gauntlets of Glory (273945) | 154.1 |  |  | 14.2 | 168.3 | 166.9 | 168.5 | 168.8 | 159.6 | 169.6 | 167.7 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 3 | Great-Horn Gauntlets (278537) | 106.9 |  |  |  | 106.9 | 162.5 | 107.4 | 100.9 | 98.6 | 106.6 | 106.4 | top |  |
| 4 | Voone's Vice Grips (13963) | 47.4 |  |  |  | 47.4 | 136.0 | 48.3 | 45.1 | 40.6 | 47.2 | 45.4 | top, guide |  |
| 5 | Gloves of Bitter Service (278464) | 75.5 |  |  |  | 75.5 | 134.2 | 76.3 | 74.4 | 69.6 | 79.5 | 72.4 | top |  |
| 6 | Raider Gauntlets (272095) | 132.3 |  |  |  | 132.3 | 127.7 | 132.5 | 127.1 | 122.8 | 133.2 | 131.2 | top |  |
| 7 | Starbreaker Gauntlets (278496) | 128.8 |  |  |  | 128.8 | 124.4 | 128.8 | 125.3 | 124.4 | 129.5 | 129.9 | top |  |
| 8 | Gauntlets of Heroism (226861) | 114.8 |  |  | 13.8 | 128.5 | 124.6 | 128.5 | 124.5 | 123.3 | 129.2 | 129.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Grips of Fading Life (278239) | 120.5 |  |  |  | 120.5 | 115.7 | 120.4 | 119.2 | 116.7 | 122.5 | 122.6 | top |  |
| 10 | Huntmaster's Gauntlets (278277) | 119.7 |  |  |  | 119.7 | 115.5 | 119.8 | 114.4 | 110.4 | 120.3 | 118.5 | top |  |
| 11 | Gemcutter's Grips (278918) | 116.1 |  |  |  | 116.1 | 112.1 | 116.1 | 113.4 | 112.6 | 117.0 | 117.3 | top |  |
| 12 | Gloves of Stolen Divinity (280209) | 113.9 |  |  |  | 113.9 | 111.5 | 114.1 | 114.1 | 108.0 | 115.9 | 112.5 | top |  |
| 13 | Raider Gauntlets (272096) | 113.0 |  |  |  | 113.0 | 109.1 | 113.1 | 108.7 | 104.8 | 113.8 | 112.0 | top |  |
| 14 | Chillhowl's Dominion (279493) | 107.1 |  |  |  | 107.1 | 103.9 | 107.2 | 101.3 | 97.4 | 109.9 | 105.1 | top |  |
| 15 | Storm Gauntlets (12632) | 26.2 | 24.7 |  |  | 50.9 | 109.6 | 51.5 | 48.5 | 46.9 | 50.4 | 50.2 | top |  |
| 16 | Death Grips (18722) | 83.3 |  |  |  | 83.3 | 109.4 | 83.5 | 79.4 | 77.4 | 83.6 | 83.4 | top |  |
| 17 | Handguards of Glory (280905) | 104.2 |  |  | 0.5 | 104.6 | 103.0 | 105.0 | 99.5 | 93.1 | 108.9 | 100.7 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 18 | Suffocating Gauntlets (278418) | 95.4 |  |  |  | 95.4 | 95.6 | 95.6 | 94.9 | 86.7 | 104.9 | 91.5 | top |  |
| 19 | Stormshroud Gloves (21278) | 39.5 |  |  | 5.8 | 45.3 | 104.1 | 45.9 | 45.8 | 44.1 | 45.8 | 45.9 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 20 | Heavy Thorium Gauntlets (279264) | 98.4 |  |  |  | 98.4 | 96.9 | 98.8 | 93.8 | 87.9 | 103.9 | 94.5 | top, guide |  |
| 21 | Bloodmail Gauntlets (14615) | 82.7 |  |  | 16.5 | 99.1 | 96.5 | 99.1 | 97.2 | 96.5 | 99.8 | 100.1 | top |  |
| 22 | Gauntlets of Valor (16737) | 83.0 |  |  | 14.5 | 97.5 | 95.2 | 97.7 | 93.4 | 89.9 | 99.6 | 95.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Gauntlets of Accuracy (18349) | 40.5 |  |  |  | 40.5 | 99.6 | 41.2 | 39.6 | 33.7 | 41.2 | 38.3 | top |  |
| 24 | Raider Gloves (272099) | 97.8 |  |  |  | 97.8 | 95.9 | 98.1 | 96.9 | 89.4 | 99.4 | 94.7 | top |  |
| 25 | Thunderwake Handguards (278510) | 40.2 |  |  |  | 40.2 | 98.6 | 40.8 | 36.5 | 35.0 | 39.5 | 39.4 | top |  |
| 26 | Reiver Claws (13162) | 96.8 |  |  |  | 96.8 | 93.7 | 96.8 | 92.7 | 91.6 | 97.3 | 97.6 | top, guide |  |
| 27 | Timbermaw Brawlers (19049) | 96.3 |  |  |  | 96.3 | 93.3 | 96.5 | 95.3 | 91.1 | 97.5 | 95.0 | top |  |
| 28 | Handguards of Glory (273949) | 93.0 |  |  | 0.5 | 93.4 | 92.0 | 93.8 | 88.6 | 83.0 | 97.2 | 89.9 | unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 29 | Godhunter Grips (278390) | 95.4 |  |  |  | 95.4 | 92.7 | 95.6 | 93.5 | 89.5 | 96.3 | 93.9 | top |  |
| 32 | Handguards of Heroism (226870) | 73.2 |  |  | 13.8 | 86.9 | 86.5 | 87.2 | 82.6 | 76.6 | 90.7 | 83.4 | guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 37 | Octofinger Gauntlets (280086) | 39.6 |  |  |  | 39.6 | 87.2 | 40.2 | 35.7 | 30.7 | 40.8 | 37.2 | guide |  |
| 44 | Dreadmist Wraps (16705) | 19.6 |  |  | 2.3 | 21.9 | 81.1 | 22.5 | 20.7 | 19.7 | 21.4 | 21.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Shadowcraft Gloves (16712) | 64.2 |  |  | 13.1 | 77.3 | 75.8 | 77.5 | 76.2 | 72.2 | 78.2 | 75.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Imperial Plate Gauntlets (250589) | 63.0 |  |  | 15.0 | 78.1 | 75.6 | 78.0 | 73.6 | 72.8 | 77.9 | 77.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 53 | Stronghold Gauntlets (12639) | 76.0 |  |  |  | 76.0 | 74.4 | 76.3 | 71.2 | 68.5 | 77.1 | 73.5 | guide |  |
| 59 | Gauntlets of Elements (16672) | 20.0 |  |  | 2.3 | 22.3 | 75.3 | 22.8 | 20.2 | 18.6 | 22.0 | 21.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Lightforge Gauntlets (16724) | 67.9 |  |  | 2.3 | 70.2 | 67.4 | 70.2 | 65.6 | 64.5 | 70.2 | 70.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Blessed Plate Gauntlet (250588) | 45.8 |  |  | 18.7 | 64.5 | 62.8 | 64.5 | 60.2 | 59.5 | 64.2 | 64.2 | set partner |  |
| 111 | Beaststalker's Gloves (16676) | 45.3 |  |  | 13.1 | 58.4 | 57.7 | 58.6 | 56.2 | 52.0 | 59.0 | 56.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Savage Gladiator Grips (11730) | 54.4 |  |  |  | 54.4 | 53.0 | 54.5 | 51.6 | 48.8 | 54.7 | 53.1 | unvalued: set not in the sim |  |
| 134 | Gloves of Holy Might (867) | 47.0 |  |  |  | 47.0 | 45.7 | 47.0 | 47.2 | 46.9 | 47.8 | 48.1 | guide |  |
| 165 | Edgemaster's Handguards (14551) | 61.3 |  | -29.9 |  | 31.4 | 32.4 | 31.4 | 34.1 | 29.1 | 31.9 | 32.1 | guide |  |
| 190 | Wildheart Gloves (16717) | 6.4 |  |  | 14.5 | 20.9 | 20.6 | 20.9 | 19.8 | 19.5 | 20.8 | 20.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 209 | Magister's Gloves (16684) | 12.6 |  |  | 2.3 | 14.9 | 14.6 | 14.9 | 13.7 | 13.8 | 14.7 | 14.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 211 | Devout Gloves (16692) | 12.1 |  |  | 2.3 | 14.4 | 14.1 | 14.5 | 13.3 | 13.3 | 14.2 | 14.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (41 of 1782 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shattering Star Girdle (278303) | 122.5 |  |  |  | 122.5 | 148.3 | 122.8 | 117.6 | 116.1 | 122.8 | 123.1 | top |  |
| 2 | Girdle of the Drowned (278424) | 86.8 |  |  |  | 86.8 | 143.0 | 87.4 | 81.9 | 79.6 | 86.5 | 86.3 | top |  |
| 3 | Brigam Girdle (13142) | 79.8 |  |  |  | 79.8 | 136.4 | 80.3 | 74.9 | 73.0 | 79.4 | 79.2 | top, guide |  |
| 4 | Winterhide Cinch (278616) | 126.4 |  |  |  | 126.4 | 125.6 | 126.6 | 129.2 | 121.6 | 127.8 | 125.8 | top |  |
| 5 | Warbelt of the Wildlord (279497) | 126.4 |  |  |  | 126.4 | 122.2 | 126.6 | 122.9 | 119.0 | 127.3 | 125.2 | top, current | yes |
| 6 | Defiler's Plate Girdle (20204) | 106.7 |  |  | 11.1 | 117.8 | 114.1 | 117.8 | 114.4 | 113.2 | 118.6 | 118.8 | top |  |
| 7 | Wildkeeper's Cord (278204) | 29.5 |  |  |  | 29.5 | 118.3 | 30.4 | 27.5 | 25.9 | 28.8 | 28.6 | top |  |
| 8 | Valiant's Waistguard (272403) | 110.5 |  |  |  | 110.5 | 107.6 | 110.7 | 107.1 | 99.5 | 112.0 | 107.6 | top, guide |  |
| 9 | Rootbound Girdle (278240) | 52.7 |  |  |  | 52.7 | 111.9 | 53.5 | 47.8 | 43.6 | 54.5 | 49.8 | top |  |
| 10 | Marksman's Girdle (22232) | 49.5 |  |  |  | 49.5 | 108.6 | 50.3 | 49.1 | 41.6 | 50.6 | 46.6 | top |  |
| 11 | Belt of Heroism (226864) | 92.4 |  |  | 13.8 | 106.1 | 103.2 | 106.3 | 101.7 | 98.0 | 106.7 | 104.9 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 12 | Defiler's Chain Girdle (20150) | 92.8 |  |  | 11.1 | 103.9 | 100.8 | 103.9 | 102.1 | 101.7 | 104.6 | 105.0 | top |  |
| 13 | Waistguard of Heroism (226866) | 83.8 |  |  | 13.8 | 97.6 | 96.2 | 97.9 | 93.3 | 88.4 | 100.8 | 94.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 14 | Belt of Faded Steps (278416) | 99.6 |  |  |  | 99.6 | 96.5 | 99.6 | 96.9 | 96.3 | 100.2 | 100.6 | top |  |
| 15 | Defiler's Leather Girdle (20190) | 87.2 |  |  | 11.1 | 98.3 | 95.4 | 98.3 | 97.2 | 96.9 | 99.1 | 99.4 | top |  |
| 16 | Belt of Valor (16736) | 81.6 |  |  | 14.5 | 96.1 | 94.6 | 96.4 | 92.7 | 87.6 | 99.2 | 93.3 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Frost Giant Belt (279517) | 98.0 |  |  |  | 98.0 | 93.9 | 97.9 | 92.9 | 91.6 | 98.2 | 98.1 | top |  |
| 18 | Defiler's Lamellar Girdle (20177) | 97.0 |  |  |  | 97.0 | 93.7 | 97.0 | 93.9 | 92.7 | 97.9 | 98.1 | top |  |
| 19 | Omokk's Girth Restrainer (13959) | 96.6 |  |  |  | 96.6 | 93.3 | 96.5 | 93.4 | 92.2 | 97.3 | 97.5 | top, guide |  |
| 20 | Waistband of Ala'ro (278320) | 38.8 |  |  |  | 38.8 | 97.4 | 39.5 | 35.4 | 34.0 | 38.1 | 38.0 | top |  |
| 21 | Might of the Timbermaw (19044) | 95.5 |  |  |  | 95.5 | 92.6 | 95.7 | 94.7 | 90.6 | 96.8 | 94.3 | top |  |
| 22 | Bloodmail Belt (14614) | 75.1 |  |  | 16.5 | 91.6 | 89.5 | 91.8 | 89.4 | 85.6 | 92.4 | 90.3 | top |  |
| 23 | Belt of Fallen Kingdoms (278513) | 87.2 |  |  |  | 87.2 | 85.9 | 87.7 | 82.0 | 76.7 | 91.0 | 81.7 | top |  |
| 24 | Frostwolf Plate Belt (19087) | 88.0 |  |  |  | 88.0 | 84.8 | 88.1 | 84.2 | 81.2 | 88.6 | 87.3 | top |  |
| 25 | Lightforge Belt (16723) | 57.9 |  |  | 2.3 | 60.2 | 87.8 | 60.5 | 56.3 | 54.8 | 60.0 | 59.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Cliff Walker's Cinch (260184) | 86.4 |  |  |  | 86.4 | 83.4 | 86.5 | 82.9 | 79.8 | 87.1 | 85.6 | top |  |
| 27 | Officer's Waistguard (250571) | 85.7 |  |  |  | 85.7 | 83.0 | 85.8 | 81.9 | 78.4 | 86.3 | 84.5 | top, guide |  |
| 29 | Girdle of the Dawn (19051) | 84.8 |  |  |  | 84.8 | 81.3 | 84.8 | 80.6 | 79.6 | 85.0 | 85.0 | top |  |
| 30 | Handcrafted Mastersmith Girdle (13502) | 84.5 |  |  |  | 84.5 | 81.7 | 84.6 | 79.0 | 74.9 | 85.0 | 83.1 | guide |  |
| 32 | Blessed Plate Belt (250592) | 64.9 |  |  | 18.7 | 83.6 | 80.9 | 83.6 | 80.1 | 79.0 | 83.8 | 83.7 | set partner |  |
| 38 | Shadowcraft Belt (16713) | 63.6 |  |  | 13.1 | 76.7 | 75.2 | 76.8 | 75.7 | 71.8 | 77.5 | 75.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Imperial Plate Belt (12424) | 59.2 |  |  | 15.0 | 74.2 | 71.9 | 74.2 | 70.4 | 69.7 | 74.1 | 74.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 48 | Sentinel's Waistguard (250572) | 68.9 |  |  |  | 68.9 | 68.3 | 69.2 | 65.5 | 60.9 | 73.3 | 65.5 | guide |  |
| 64 | Beaststalker's Belt (16680) | 55.1 |  |  | 13.1 | 68.2 | 66.7 | 68.3 | 66.4 | 63.1 | 68.9 | 67.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Girdle of Extracted Answers (276742) | 64.8 |  |  |  | 64.8 | 62.3 | 64.8 | 60.4 | 59.7 | 64.6 | 64.6 | guide |  |
| 80 | Defiler's Mail Girdle (20195) | 51.5 |  |  | 11.1 | 62.6 | 61.4 | 62.7 | 60.8 | 60.3 | 63.0 | 63.4 | set partner |  |
| 123 | Cord of Elements (16673) | 42.0 |  |  | 2.3 | 44.3 | 43.1 | 44.3 | 42.1 | 41.4 | 44.2 | 44.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Wildheart Belt (16716) | 15.0 |  |  | 14.5 | 29.5 | 29.1 | 29.5 | 27.8 | 27.8 | 29.3 | 29.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Dreadmist Belt (16702) | 15.3 |  |  | 2.3 | 17.6 | 17.5 | 17.7 | 16.5 | 16.5 | 17.3 | 17.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 201 | Magister's Belt (16685) | 10.7 |  |  | 2.3 | 13.0 | 13.0 | 13.1 | 12.2 | 12.1 | 12.8 | 13.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 210 | Devout Belt (16696) | 7.4 |  |  | 2.3 | 9.8 | 9.6 | 9.8 | 9.0 | 8.9 | 9.7 | 9.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (42 of 2133 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 151.0 |  |  |  | 151.0 | 264.5 | 152.0 | 146.9 | 142.3 | 151.9 | 151.6 | top, guide |  |
| 2 | Outrider's Plate Legguards (22651) | 172.3 |  |  |  | 172.3 | 225.9 | 172.9 | 165.1 | 162.2 | 172.7 | 172.8 | top |  |
| 3 | Legplates of Glory (280901) | 155.9 |  |  | 14.2 | 170.1 | 224.8 | 170.9 | 162.9 | 155.8 | 170.8 | 167.7 | top, guide: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 4 | Legplates of Glory (273944) | 143.8 |  |  | 14.2 | 158.0 | 207.1 | 158.7 | 151.4 | 144.7 | 158.6 | 155.7 | top, current: Battlegear of Glory: 3 piece bonus not modelled |  |
| 5 | Outrider's Chain Leggings (22673) | 127.4 |  |  |  | 127.4 | 185.3 | 128.4 | 126.1 | 114.6 | 129.7 | 123.6 | top |  |
| 6 | Mortal King Legguards (278486) | 181.2 |  |  |  | 181.2 | 175.6 | 181.4 | 174.6 | 169.0 | 182.6 | 180.4 | top |  |
| 7 | Legplates of Valor (16732) | 162.5 |  |  | 14.5 | 177.0 | 171.5 | 177.1 | 170.9 | 165.3 | 182.0 | 180.8 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Greatbear Legguards (278958) | 165.4 |  |  |  | 165.4 | 165.8 | 166.0 | 168.1 | 155.9 | 171.3 | 161.4 | top |  |
| 9 | Legguards of Heroism (226868) | 146.0 |  |  | 13.8 | 159.7 | 156.0 | 159.9 | 152.5 | 147.2 | 167.8 | 163.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Handcrafted Mastersmith Leggings (13498) | 160.5 |  |  |  | 160.5 | 157.5 | 160.5 | 158.8 | 152.7 | 161.2 | 161.4 | top, guide |  |
| 11 | Azerothium Legplates (279265) | 157.9 |  |  |  | 157.9 | 153.0 | 158.1 | 150.2 | 143.8 | 158.8 | 155.6 | top, guide |  |
| 12 | Legplates of Heroism (226859) | 141.3 |  |  | 13.8 | 155.1 | 150.1 | 155.2 | 148.5 | 143.4 | 155.9 | 153.7 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 13 | Undertow Legplates (278932) | 153.5 |  |  |  | 153.5 | 147.8 | 153.4 | 148.7 | 146.2 | 155.0 | 155.2 | top |  |
| 14 | Nightsaber Leggings (279488) | 87.0 |  |  |  | 87.0 | 145.6 | 87.9 | 84.9 | 76.6 | 87.8 | 83.0 | top |  |
| 15 | Talusguard Legplates (278920) | 136.7 |  |  |  | 136.7 | 134.4 | 137.0 | 130.8 | 123.3 | 143.8 | 132.8 | top |  |
| 16 | Cloudkeeper Legplates (14554) | 141.6 |  |  |  | 141.6 | 137.3 | 141.8 | 134.9 | 127.8 | 142.6 | 139.0 | top |  |
| 17 | Legguards of Bitter Cold (278611) | 139.4 |  |  |  | 139.4 | 134.5 | 139.4 | 135.4 | 134.3 | 140.3 | 140.6 | top |  |
| 18 | Legplates of Reinforced Crystal (280024) | 132.5 |  |  |  | 132.5 | 128.0 | 132.5 | 126.0 | 124.5 | 132.9 | 133.2 | top, guide |  |
| 19 | Blademaster Leggings (12963) | 72.9 |  |  |  | 72.9 | 132.5 | 73.7 | 74.5 | 66.1 | 77.3 | 70.5 | top, guide |  |
| 20 | Plaguehound Leggings (18736) | 71.4 |  |  |  | 71.4 | 130.4 | 72.3 | 71.3 | 61.7 | 72.8 | 67.3 | top |  |
| 21 | Warbear Woolies (15065) | 127.2 |  |  |  | 127.2 | 123.3 | 127.4 | 125.9 | 120.5 | 128.8 | 125.6 | top |  |
| 22 | Leggings of the White Summit (278319) | 127.7 |  |  |  | 127.7 | 123.6 | 127.8 | 124.8 | 124.6 | 128.4 | 128.8 | top |  |
| 23 | Kaldorei Resistance Leggings (278511) | 127.2 |  |  |  | 127.2 | 123.2 | 127.4 | 122.3 | 118.3 | 127.9 | 125.8 | top |  |
| 24 | Legguards of Glory (280907) | 116.6 |  |  | 0.5 | 117.1 | 115.5 | 117.7 | 110.1 | 102.1 | 123.2 | 109.9 | guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 26 | Legplates of Vigilance (22328) | 58.8 |  |  |  | 58.8 | 119.7 | 59.8 | 53.2 | 45.1 | 64.6 | 52.8 | guide |  |
| 29 | Lightforge Legplates (16728) | 113.7 |  |  | 2.3 | 116.0 | 112.0 | 116.1 | 109.8 | 105.7 | 116.5 | 114.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Legguards of Glory (273948) | 110.0 |  |  | 0.5 | 110.4 | 108.7 | 111.0 | 103.8 | 96.8 | 115.7 | 104.0 | unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 33 | Black Dragonscale Leggings (15052) | 93.9 |  |  | 19.4 | 113.2 | 108.9 | 113.2 | 108.8 | 107.5 | 113.5 | 113.8 | set partner |  |
| 36 | Bloodmail Legguards (14612) | 94.4 |  |  | 16.5 | 110.9 | 108.1 | 111.1 | 107.1 | 103.1 | 111.6 | 109.5 | set partner |  |
| 41 | Imperial Plate Leggings (12429) | 94.5 |  |  | 15.0 | 109.5 | 105.8 | 109.5 | 102.9 | 101.6 | 109.3 | 109.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 46 | Defias Enforcer's Legguards (276746) | 48.6 |  |  |  | 48.6 | 107.3 | 49.4 | 48.2 | 40.3 | 49.8 | 46.4 | unvalued: set not in the sim |  |
| 56 | Savage Gladiator Leggings (11728) | 98.4 |  |  |  | 98.4 | 95.9 | 98.7 | 94.9 | 89.5 | 99.3 | 96.2 | unvalued: set not in the sim |  |
| 57 | Beaststalker's Pants (16678) | 83.0 |  |  | 13.1 | 96.1 | 94.5 | 96.4 | 94.0 | 86.1 | 97.7 | 93.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Blessed Plate Leggings (250591) | 68.5 |  |  | 18.7 | 87.2 | 84.7 | 87.2 | 80.6 | 79.5 | 86.6 | 86.7 | set partner |  |
| 99 | Shadowcraft Pants (16709) | 64.5 |  |  | 13.1 | 77.6 | 77.0 | 77.9 | 76.4 | 69.5 | 78.8 | 74.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Stormshroud Pants (15057) | 68.9 |  |  | 5.8 | 74.7 | 74.3 | 74.8 | 76.3 | 72.3 | 77.9 | 75.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 102 | Magister's Leggings (16687) | 21.1 |  |  | 2.3 | 23.4 | 76.6 | 23.9 | 22.0 | 21.1 | 22.9 | 22.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Wildheart Kilt (16719) | 57.1 |  |  | 14.5 | 71.6 | 69.5 | 71.6 | 68.9 | 68.7 | 71.5 | 71.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Krol'dok Warplate Legplates (287013) | 65.4 |  |  |  | 65.4 | 64.7 | 65.6 | 60.3 | 56.4 | 68.6 | 62.4 | unvalued: set not in the sim |  |
| 184 | Kilt of Elements (16668) | 27.8 |  |  | 2.3 | 30.2 | 29.6 | 30.2 | 26.7 | 25.7 | 29.8 | 30.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 201 | Dreadmist Leggings (16699) | 22.2 |  |  | 2.3 | 24.5 | 24.0 | 24.6 | 22.5 | 22.7 | 24.1 | 24.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 218 | Devout Skirt (16694) | 18.2 |  |  | 2.3 | 20.5 | 20.1 | 20.6 | 18.8 | 18.8 | 20.2 | 20.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (44 of 1786 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleboots of Heroism (226857) | 103.6 |  |  | 13.8 | 117.3 | 173.0 | 117.9 | 111.3 | 109.0 | 117.0 | 116.8 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Greaves of Glory (280900) | 135.5 |  |  | 14.2 | 149.7 | 144.9 | 149.7 | 144.4 | 142.9 | 150.5 | 150.7 | top, guide: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Earthshaker Sabatons (278961) | 148.4 |  |  |  | 148.4 | 145.9 | 148.4 | 146.2 | 140.1 | 148.9 | 149.3 | top |  |
| 4 | Ashleaf Treads (278409) | 79.2 |  |  |  | 79.2 | 143.6 | 80.0 | 76.9 | 73.0 | 82.0 | 76.5 | top |  |
| 5 | Summitrider Footpads (278274) | 36.0 |  |  |  | 36.0 | 142.5 | 37.0 | 33.5 | 31.6 | 35.1 | 34.9 | top |  |
| 6 | Greaves of Glory (273947) | 126.0 |  |  | 14.2 | 140.2 | 135.7 | 140.2 | 135.5 | 134.0 | 141.0 | 141.2 | top, current: Battlegear of Glory: 3 piece bonus not modelled |  |
| 7 | Sabatons of Heroism (226871) | 87.3 |  |  | 13.8 | 101.0 | 140.3 | 101.5 | 94.7 | 91.9 | 101.7 | 99.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Bloodmail Boots (14616) | 64.9 |  |  | 16.5 | 81.4 | 139.1 | 82.0 | 79.0 | 75.0 | 81.6 | 80.0 | top |  |
| 9 | Sabatons of Glory (280906) | 129.9 |  |  | 0.5 | 130.4 | 130.1 | 130.7 | 128.2 | 120.1 | 134.5 | 127.8 | top, guide: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 10 | Boots of Emerald Lightning (278444) | 69.3 |  |  |  | 69.3 | 127.9 | 70.1 | 66.9 | 59.5 | 70.0 | 66.1 | top |  |
| 11 | Direclaw Greaves (278459) | 122.8 |  |  |  | 122.8 | 118.1 | 122.8 | 118.8 | 116.8 | 123.9 | 124.0 | top |  |
| 12 | Furbolg Berserker's Boots (287033) | 122.1 |  |  |  | 122.1 | 120.4 | 122.1 | 122.7 | 116.7 | 122.9 | 123.1 | top, guide |  |
| 13 | Sabatons of Glory (273951) | 117.9 |  |  | 0.5 | 118.4 | 118.0 | 118.6 | 116.1 | 108.9 | 122.1 | 116.0 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 14 | Rootbreaker Boots (278214) | 112.3 |  |  |  | 112.3 | 108.7 | 112.5 | 106.8 | 101.9 | 113.1 | 110.7 | top |  |
| 15 | Windreaver Greaves (13967) | 50.1 |  |  |  | 50.1 | 109.1 | 50.9 | 49.3 | 41.9 | 51.1 | 47.3 | top, guide |  |
| 16 | Defiler's Plate Greaves (20208) | 94.7 |  |  | 11.1 | 105.8 | 102.8 | 106.0 | 101.0 | 96.5 | 106.5 | 104.3 | top |  |
| 17 | Monolith Sabatons (278439) | 101.5 |  |  |  | 101.5 | 99.5 | 101.8 | 96.1 | 90.9 | 106.0 | 98.2 | top |  |
| 18 | Pulsewalker Boots (278919) | 102.3 |  |  |  | 102.3 | 100.8 | 102.6 | 100.6 | 93.5 | 104.1 | 100.2 | top |  |
| 19 | Stillwater Striders (278930) | 94.5 |  |  |  | 94.5 | 93.3 | 94.8 | 94.3 | 87.7 | 96.4 | 92.5 | top |  |
| 20 | Drudge Boots (21532) | 93.2 |  |  |  | 93.2 | 90.9 | 93.5 | 91.0 | 86.3 | 94.2 | 91.2 | top |  |
| 21 | Boots of Valor (16734) | 76.3 |  |  | 14.5 | 90.8 | 88.8 | 90.9 | 85.4 | 82.4 | 91.6 | 89.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Depleted Thorium Sabatons (279263) | 91.4 |  |  |  | 91.4 | 87.9 | 91.5 | 84.6 | 83.4 | 91.1 | 91.1 | top |  |
| 23 | Defiler's Lamellar Greaves (20181) | 90.6 |  |  |  | 90.6 | 87.6 | 90.7 | 86.1 | 81.5 | 91.3 | 89.1 | top |  |
| 24 | Sapphiron's Scale Boots (13070) | 89.9 |  |  |  | 89.9 | 86.9 | 90.0 | 85.0 | 81.5 | 90.3 | 88.7 | top, guide |  |
| 25 | Battlechaser's Greaves (12555) | 89.4 |  |  |  | 89.4 | 86.6 | 89.6 | 85.5 | 80.8 | 90.2 | 87.9 | top |  |
| 26 | Foreststalker Treads (278480) | 88.5 |  |  |  | 88.5 | 87.3 | 88.7 | 87.6 | 82.7 | 89.9 | 87.1 | top |  |
| 28 | Ribsteel Footguards (13259) | 86.8 |  |  |  | 86.8 | 84.2 | 86.9 | 81.4 | 77.7 | 87.1 | 85.3 | guide |  |
| 30 | Grimy Metal Boots (18521) | 83.7 |  |  |  | 83.7 | 81.3 | 83.8 | 78.3 | 73.3 | 85.6 | 82.0 | guide |  |
| 34 | Imperial Plate Boots (12426) | 68.2 |  |  | 15.0 | 83.3 | 80.5 | 83.2 | 78.4 | 77.3 | 83.1 | 83.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 37 | Shadowcraft Boots (16711) | 51.8 |  |  | 13.1 | 64.9 | 82.3 | 65.3 | 64.4 | 58.2 | 65.9 | 62.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Blessed Plate Boots (250587) | 62.2 |  |  | 18.7 | 80.9 | 78.3 | 80.9 | 76.9 | 75.8 | 80.9 | 80.9 | set partner |  |
| 45 | Defiler's Leather Boots (20186) | 65.6 |  |  | 11.1 | 76.8 | 75.2 | 76.9 | 74.3 | 71.0 | 77.2 | 75.2 | set partner |  |
| 46 | Savage Gladiator Greaves (11731) | 75.6 |  |  |  | 75.6 | 73.8 | 75.8 | 73.1 | 68.5 | 76.4 | 73.8 | unvalued: set not in the sim |  |
| 56 | Lightforge Boots (16725) | 70.9 |  |  | 2.3 | 73.2 | 70.6 | 73.2 | 67.5 | 66.5 | 72.9 | 72.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Beaststalker's Boots (16675) | 57.3 |  |  | 13.1 | 70.4 | 69.6 | 70.6 | 68.4 | 62.2 | 71.4 | 67.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Defiler's Chain Greaves (20154) | 55.1 |  |  | 11.1 | 66.3 | 65.4 | 66.4 | 63.2 | 58.8 | 66.7 | 64.1 | set partner |  |
| 75 | Defiler's Mail Greaves (20199) | 55.1 |  |  | 11.1 | 66.3 | 65.4 | 66.4 | 63.2 | 58.8 | 66.7 | 64.1 | set partner |  |
| 106 | Defias Enforcer's Prowlers (287021) | 56.0 |  |  |  | 56.0 | 53.9 | 56.0 | 53.6 | 53.7 | 55.8 | 55.9 | unvalued: set not in the sim |  |
| 161 | Boots of Elements (16670) | 31.0 |  |  | 2.3 | 33.3 | 32.6 | 33.4 | 31.4 | 28.2 | 33.7 | 32.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Wildheart Boots (16715) | 17.2 |  |  | 14.5 | 31.7 | 31.2 | 31.7 | 29.7 | 29.6 | 31.4 | 31.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 192 | Dreadmist Sandals (16704) | 22.6 |  |  | 2.3 | 25.0 | 24.5 | 25.0 | 23.0 | 23.2 | 24.5 | 24.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 221 | Devout Sandals (16691) | 13.2 |  |  | 2.3 | 15.6 | 15.2 | 15.6 | 14.2 | 14.3 | 15.3 | 15.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Magister's Boots (16682) | 12.3 |  |  | 2.3 | 14.7 | 14.3 | 14.7 | 13.5 | 13.5 | 14.5 | 14.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 226 | Stormcloth Boots (10039) | 14.5 |  |  |  | 14.5 | 14.1 | 14.5 | 13.2 | 13.3 | 14.2 | 14.3 | unvalued: set not in the sim |  |

## finger (33 of 831 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 40.6 |  |  |  | 40.6 | 129.7 | 41.6 | 40.9 | 35.9 | 40.8 | 38.3 | top |  |
| 2 | Band of the Better Half (284716) | 120.8 |  |  |  | 120.8 | 120.3 | 120.9 | 125.7 | 120.4 | 121.8 | 122.2 | top, current: set not in the sim | yes |
| 3 | Don Julio's Band (19325) | 61.1 |  |  |  | 61.1 | 119.2 | 61.7 | 61.8 | 60.8 | 61.6 | 61.8 | top, current | yes |
| 4 | Warden's Signet of Ferocity (275981) | 59.2 |  |  |  | 59.2 | 116.7 | 59.7 | 58.4 | 57.7 | 59.0 | 59.0 | top |  |
| 5 | Watcher's Signet of Ferocity (275976) | 53.3 |  |  |  | 53.3 | 111.0 | 53.8 | 52.6 | 51.9 | 53.1 | 53.1 | top |  |
| 6 | Ring of Violet Diamonds (278921) | 99.2 |  |  |  | 99.2 | 98.6 | 99.3 | 104.1 | 99.4 | 100.3 | 100.5 | top |  |
| 7 | Tracker's Signet of Ferocity (275972) | 43.9 |  |  |  | 43.9 | 102.0 | 44.5 | 43.4 | 42.6 | 43.7 | 43.7 | top |  |
| 8 | Initiate's Signet of Ferocity (275968) | 38.1 |  |  |  | 38.1 | 96.4 | 38.6 | 37.6 | 36.8 | 37.8 | 37.8 | top |  |
| 9 | Cutthroat's Signet (272408) | 35.4 |  |  |  | 35.4 | 94.8 | 36.1 | 36.0 | 31.2 | 35.9 | 33.3 | top, guide |  |
| 10 | Band of the Bound Wyrm (278395) | 22.9 |  |  |  | 22.9 | 94.0 | 23.6 | 22.1 | 21.1 | 22.3 | 22.2 | top |  |
| 11 | Blackstone Ring (17713) | 33.9 |  |  |  | 33.9 | 92.3 | 34.5 | 33.8 | 32.9 | 33.8 | 33.7 | top, guide |  |
| 12 | Ring of Last Light (278311) | 81.9 |  |  |  | 81.9 | 79.4 | 82.0 | 82.2 | 82.1 | 82.9 | 83.2 | top |  |
| 13 | Venomvessel Ring (280015) | 15.1 |  |  |  | 15.1 | 80.5 | 15.8 | 14.7 | 13.7 | 14.7 | 14.6 | top, guide |  |
| 14 | Tarnished Elven Ring (18500) | 20.4 |  |  |  | 20.4 | 79.9 | 21.0 | 21.4 | 17.5 | 20.8 | 18.9 | top |  |
| 15 | Loop of Lingering Echoes (278433) | 74.1 |  |  |  | 74.1 | 71.6 | 74.1 | 75.2 | 75.2 | 75.2 | 75.5 | top |  |
| 16 | Warden's Signet of Vigilance (275984) | 70.8 |  |  |  | 70.8 | 73.7 | 71.1 | 74.9 | 67.9 | 74.6 | 68.8 | top, guide |  |
| 17 | Watcher's Signet of Vigilance (275980) | 68.8 |  |  |  | 68.8 | 71.6 | 69.1 | 73.0 | 66.0 | 72.6 | 66.8 | top |  |
| 18 | Rune Band of Wizardry (22339) | 13.7 |  |  |  | 13.7 | 73.0 | 14.3 | 13.6 | 12.5 | 13.3 | 13.2 | top, guide |  |
| 19 | Tracker's Signet of Vigilance (275975) | 66.5 |  |  |  | 66.5 | 69.2 | 66.8 | 70.9 | 64.1 | 70.0 | 64.9 | top |  |
| 20 | Signet of the Soulless Rider (284102) | 40.2 |  |  |  | 40.2 | 68.3 | 40.5 | 40.5 | 39.7 | 40.5 | 40.4 | top, unvalued: set not in the sim |  |
| 21 | Initiate's Signet of Vigilance (275971) | 62.2 |  |  |  | 62.2 | 64.8 | 62.5 | 66.8 | 60.3 | 65.3 | 61.0 | top |  |
| 24 | Legionnaire's Band (19510) | 59.8 |  |  |  | 59.8 | 58.3 | 60.0 | 59.8 | 56.9 | 60.7 | 58.8 | top |  |
| 25 | Ring of Root and Star (278506) | 58.3 |  |  |  | 58.3 | 57.5 | 58.5 | 57.9 | 54.7 | 60.5 | 56.3 | top |  |
| 26 | Myrmidon's Signet (2246) | 59.6 |  |  |  | 59.6 | 58.0 | 59.7 | 58.6 | 57.0 | 60.0 | 58.9 | top, guide |  |
| 27 | Painweaver Band (13098) | 54.2 |  |  |  | 54.2 | 52.8 | 54.2 | 54.6 | 54.7 | 54.9 | 55.2 | top, guide |  |
| 28 | Engraved Band (260219) | 53.7 |  |  |  | 53.7 | 51.7 | 53.7 | 54.3 | 54.0 | 54.5 | 54.6 | top |  |
| 29 | Nighthunt Signet (278547) | 52.6 |  |  |  | 52.6 | 51.8 | 52.8 | 52.6 | 50.1 | 53.2 | 51.9 | top |  |
| 30 | Band of the Ogre King (18522) | 51.9 |  |  |  | 51.9 | 50.0 | 51.9 | 50.8 | 51.0 | 52.0 | 52.1 | top, guide |  |
| 31 | Ring of Feral Hunger (279512) | 51.1 |  |  |  | 51.1 | 49.2 | 51.2 | 50.2 | 50.3 | 51.2 | 51.3 | top |  |
| 32 | Queen Guard's Royal Seal (284282) | 50.0 |  |  |  | 50.0 | 48.5 | 50.1 | 49.9 | 47.8 | 50.7 | 49.3 | top |  |
| 58 | Ezra's Seal of Authenticity (276396) | 38.1 |  |  |  | 38.1 | 38.0 | 38.3 | 37.9 | 35.2 | 40.4 | 36.4 | guide |  |
| 59 | Band of Flesh (13373) | 40.1 |  |  |  | 40.1 | 39.1 | 40.2 | 38.6 | 38.0 | 40.1 | 39.7 | guide |  |
| 157 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (65 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 205.4 |  |  | 205.4 | 205.4 | 205.4 | 205.4 | 205.4 | 205.4 | 205.4 | top, current | yes |
| 2 | Adaptive Combat Assistant (272437) | 55.9 | 27.6 |  |  | 83.5 | 85.2 | 83.5 | 88.8 | 83.9 | 84.2 | 84.5 | top, current | yes |
| 3 | Prism of Duality (278304) | 4.2 |  |  |  | 4.2 | 75.7 | 4.8 | 4.7 | 3.3 | 3.9 | 3.7 | top |  |
| 4 | Royal Seal of Eldre'Thalas (18466) | 63.8 |  |  |  | 63.8 | 61.8 | 63.8 | 64.0 | 62.2 | 71.4 | 72.8 | top, guide |  |
| 5 | Smolderweb's Eye (13213) | 3.5 |  |  |  | 3.5 | 63.1 | 4.0 | 3.9 | 2.7 | 3.3 | 3.1 | top, guide |  |
| 6 | Rune of the Guard Captain (19120) | 19.4 |  |  |  | 19.4 | 60.4 | 19.8 | 19.7 | 18.9 | 19.4 | 19.3 | top, guide |  |
| 7 | Heart of Wyrmthalak (22321) | 3.4 | 42.9 |  |  | 46.3 | 45.8 | 46.3 | 45.7 | 45.0 | 46.4 | 46.7 | top, guide |  |
| 8 | Hand of Justice (11815) | 14.6 | 27.4 |  |  | 42.0 | 41.3 | 42.0 | 42.0 | 42.0 | 42.1 | 42.1 | top, guide |  |
| 9 | Behemoth Bones (280065) | 41.3 |  |  |  | 41.3 | 39.4 | 41.3 | 41.3 | 41.4 | 41.6 | 41.7 | top, guide |  |
| 10 | Darkmoon Card: Maelstrom (19289) | 0.0 | 38.0 |  |  | 38.0 | 38.0 | 38.0 | 38.0 | 38.0 | 38.0 | 38.0 | top, guide |  |
| 11 | Counterattack Lodestone (18537) | 36.4 |  |  |  | 36.4 | 34.8 | 36.4 | 36.4 | 36.5 | 36.7 | 36.8 | top, guide |  |
| 12 | The Hanging Thread (278939) | 36.4 |  |  |  | 36.4 | 34.8 | 36.4 | 36.4 | 36.5 | 36.7 | 36.8 | top |  |
| 13 | Cannonball Runner (13382) | 1.7 |  |  |  | 1.7 | 31.5 | 2.0 | 1.9 | 1.4 | 1.6 | 1.5 | top, guide: unmodelled use |  |
| 14 | Blackhand's Breadth (13965) | 30.4 |  |  |  | 30.4 | 29.8 | 30.4 | 31.5 | 31.4 | 31.1 | 31.4 | top, guide |  |
| 15 | Lucky Shovelnose Tuft (280060) | 30.3 |  |  |  | 30.3 | 28.9 | 30.3 | 30.3 | 30.1 | 30.6 | 30.5 | top |  |
| 16 | Vigilance Charm (18370) | 27.5 |  |  |  | 27.5 | 26.3 | 27.5 | 27.5 | 27.4 | 27.8 | 27.8 | top |  |
| 17 | Thaelemaches' Talisman (276337) | 23.4 |  |  |  | 23.4 | 22.2 | 23.4 | 23.2 | 22.9 | 23.6 | 23.8 | top |  |
| 18 | Mark of the Chosen (17774) | 0.0 | 22.9 |  |  | 22.9 | 22.9 | 22.9 | 22.9 | 22.9 | 22.9 | 22.9 | top |  |
| 19 | Scalding Flamehoof (280074) | 21.9 |  |  |  | 21.9 | 21.3 | 21.9 | 21.8 | 20.8 | 22.2 | 21.5 | top, guide |  |
| 20 | Winds of Tanaris (286556) | 19.4 |  |  |  | 19.4 | 18.6 | 19.4 | 19.4 | 19.5 | 19.6 | 19.6 | top |  |
| 21 | Jewel of the Guard Captain (270225) | 17.0 |  |  |  | 17.0 | 16.7 | 17.1 | 17.6 | 17.5 | 17.4 | 17.6 | top |  |
| 22 | Bolt's Charged Eyeball (280032) | 0.0 | 17.2 |  |  | 17.2 | 17.2 | 17.2 | 17.2 | 17.2 | 17.2 | 17.2 | top |  |
| 23 | Onyxia Blood Talisman (18406) | 12.1 |  |  |  | 12.1 | 13.2 | 12.6 | 12.0 | 5.8 | 16.9 | 7.3 | top |  |
| 25 | Darkmoon Card: Heroism (19287) | 0.0 | 15.9 |  |  | 15.9 | 15.9 | 15.9 | 15.9 | 15.9 | 15.9 | 15.9 | top |  |
| 26 | Defiler's Talisman (20072) | 12.4 |  |  |  | 12.4 | 12.2 | 12.4 | 11.4 | 11.7 | 12.1 | 12.2 | unvalued: unmodelled use |  |
| 29 | Defiler's Talisman (21115) | 10.3 |  |  |  | 10.3 | 10.1 | 10.3 | 9.5 | 9.7 | 10.1 | 10.2 | unvalued: unmodelled use |  |
| 32 | Defender's Grip Stabilizer (272440) | 2.4 |  |  |  | 2.4 | 5.0 | 2.8 | 3.7 | -1.3 | 8.3 | -1.8 | guide |  |
| 33 | Frostwolf Insignia Rank 6 (17909) | 1.9 |  |  |  | 1.9 | 4.1 | 2.2 | 3.5 | -3.2 | 5.6 | -1.3 | unvalued: unmodelled use |  |
| 34 | Hyper-Radiant Flame Reflector (18638) | 4.7 |  |  |  | 4.7 | 4.1 | 4.7 | 4.0 | 3.0 | 4.8 | 5.2 | unvalued: unmodelled use |  |
| 35 | Glimmering Mithril Insignia (10418) | 5.2 |  |  |  | 5.2 | 5.0 | 5.2 | 4.2 | 3.9 | 5.2 | 5.1 | unvalued: unmodelled use |  |
| 36 | The Lion Horn of Stormwind (14557) | 1.5 |  |  |  | 1.5 | 3.1 | 1.7 | 2.3 | -0.8 | 5.1 | -1.1 | guide |  |
| 38 | Force of Will (11810) | 0.7 | 1.9 |  |  | 2.6 | 3.4 | 2.7 | 3.0 | 1.5 | 4.4 | 1.3 | guide |  |
| 44 | Smotts' Compass (4130) | 0.9 |  |  |  | 0.9 | 2.1 | 1.1 | 1.7 | -1.6 | 2.8 | -0.6 | guide |  |
| 45 | Mark of Tyranny (13966) | 0.9 |  |  |  | 0.9 | 2.1 | 1.1 | 1.7 | -1.6 | 2.8 | -0.6 | guide |  |
| 46 | Frostwolf Insignia Rank 3 (17906) | 0.9 |  |  |  | 0.9 | 2.1 | 1.1 | 1.7 | -1.6 | 2.8 | -0.6 | unvalued: unmodelled use |  |
| 47 | Frostwolf Insignia Rank 4 (17907) | 0.9 |  |  |  | 0.9 | 2.1 | 1.1 | 1.7 | -1.6 | 2.8 | -0.6 | unvalued: unmodelled use |  |
| 48 | Frostwolf Insignia Rank 5 (17908) | 0.9 |  |  |  | 0.9 | 2.1 | 1.1 | 1.7 | -1.6 | 2.8 | -0.6 | unvalued: unmodelled use |  |
| 49 | Arena Grand Master (19024) | 0.9 |  |  |  | 0.9 | 2.1 | 1.1 | 1.7 | -1.6 | 2.8 | -0.6 | guide: unmodelled use |  |
| 53 | Infernal Lasso (219345) | 1.9 |  |  |  | 1.9 | 1.8 | 1.9 | 1.9 | 1.8 | 1.8 | 1.9 | unvalued: unmodelled use |  |
| 64 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (46 of 756 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Alcor's Sunrazor (14555) | 2.6 | 30.9 |  |  | 33.6 | 33.2 | 33.6 | 33.1 | 32.6 | 33.6 | 33.9 | top, current | yes |
| 2 | Secare'alas, Edge of Shattering Skies (278461) | 11.7 |  | -59.5 |  | -47.8 | 11.7 | -47.2 | -48.0 | -49.0 | -48.1 | -48.2 | top |  |
| 3 | Flurry Axe (871) | 0.0 | 134.3 | -139.1 |  | -4.7 | -4.7 | -4.7 | -4.7 | -4.7 | -4.7 | -4.7 | top |  |
| 4 | Pip's Skinner (12709) | 24.3 |  | -32.3 |  | -8.0 | -9.1 | -8.0 | -8.0 | -7.9 | -7.8 | -7.8 | top |  |
| 5 | Eskhandar's Right Claw (18203) | 0.0 | 73.9 | -97.2 | 10.1 | -13.2 | -13.2 | -13.2 | -13.2 | -13.2 | -13.2 | -13.2 | top |  |
| 6 | Bonescraper (13368) | 36.4 |  | -52.1 |  | -15.7 | -17.3 | -15.7 | -15.7 | -15.6 | -15.4 | -15.3 | top |  |
| 7 | Felstriker (12590) | 0.0 | 67.8 | -90.7 |  | -22.9 | -22.9 | -22.9 | -22.9 | -22.9 | -22.9 | -22.9 | top, guide |  |
| 8 | Frightalon (14024) | 24.3 |  | -56.9 |  | -32.6 | -33.7 | -32.6 | -32.6 | -32.6 | -32.4 | -32.4 | top |  |
| 9 | Dark Whisper Blade (20720) | 10.6 |  | -44.8 |  | -34.2 | -34.5 | -34.1 | -34.7 | -34.6 | -34.4 | -34.3 | top |  |
| 10 | Iceblade Hacker (13952) | 0.0 | 294.8 | -339.9 |  | -45.1 | -45.1 | -45.1 | -45.1 | -45.1 | -45.1 | -45.1 | top, guide |  |
| 11 | Julie's Dagger (6660) | 0.0 |  | -62.7 |  | -62.7 | -62.7 | -62.7 | -62.7 | -62.7 | -62.7 | -62.7 | top, unvalued: unmodelled chance on hit |  |
| 12 | Hookfang Shanker (11635) | 0.0 | 20.9 | -85.6 |  | -64.7 | -64.7 | -64.7 | -64.7 | -64.7 | -64.7 | -64.7 | top |  |
| 13 | Scarlet Kris (5267) | 27.2 |  | -93.0 |  | -65.8 | -66.0 | -65.7 | -66.0 | -68.5 | -65.4 | -67.1 | top |  |
| 14 | King Mosh's Tooth (286613) | 34.4 |  | -103.1 |  | -68.7 | -69.4 | -68.6 | -68.1 | -71.0 | -67.9 | -69.8 | top |  |
| 15 | Blood Talon (12795) | 0.0 | 14.1 | -85.5 |  | -71.4 | -71.4 | -71.4 | -71.4 | -71.4 | -71.4 | -71.4 | top |  |
| 16 | Shadowblade (2163) | 11.9 | 22.4 | -165.4 |  | -131.2 | -71.6 | -130.6 | -130.5 | -133.0 | -131.0 | -132.1 | top |  |
| 17 | Darrowspike (13984) | 0.0 | 25.4 | -99.4 |  | -74.0 | -74.0 | -74.0 | -74.0 | -74.0 | -74.0 | -74.0 | top |  |
| 18 | Tooth of the Matriarch (280021) | 32.1 |  | -115.5 |  | -83.4 | -83.7 | -83.3 | -82.2 | -85.0 | -82.4 | -84.0 | top |  |
| 19 | Dire Nail of Strength (10828, suffix 193) | 33.0 |  | -121.3 |  | -88.2 | -89.7 | -88.2 | -88.2 | -88.4 | -87.9 | -87.9 | top |  |
| 19 | Dire Nail of the Tiger (10828, suffix 689) | 33.8 |  | -121.3 |  | -87.4 | -88.4 | -87.3 | -87.0 | -89.0 | -86.7 | -88.0 | top |  |
| 20 | Scout's Blade (19542) | 27.1 |  | -117.0 |  | -89.9 | -90.0 | -89.7 | -89.5 | -92.9 | -89.2 | -91.4 | top |  |
| 21 | Lefty's Brass Knuckle (22317) | 42.3 |  | -133.6 |  | -91.3 | -92.3 | -91.2 | -90.6 | -94.0 | -90.3 | -92.5 | top |  |
| 22 | Tunnelweb Pincer (280085) | 33.1 |  | -124.5 |  | -91.5 | -91.8 | -91.4 | -91.2 | -93.0 | -90.9 | -91.9 | top |  |
| 23 | Vilerend Slicer (11603) | 0.0 | 43.2 | -135.4 |  | -92.2 | -92.2 | -92.2 | -92.2 | -92.2 | -92.2 | -92.2 | top |  |
| 28 | Ironfoe (11684) | 0.0 | 156.9 | -260.9 |  | -104.0 | -104.0 | -104.0 | -104.0 | -104.0 | -104.0 | -104.0 | guide |  |
| 29 | Silent Fang (13953) | 0.0 |  | -104.5 |  | -104.5 | -104.5 | -104.5 | -104.5 | -104.5 | -104.5 | -104.5 | unvalued: unmodelled chance on hit |  |
| 31 | Talon of Tor'Rel (280012) | 24.6 |  | -131.8 |  | -107.2 | -108.1 | -107.2 | -107.6 | -107.4 | -107.1 | -107.1 | guide |  |
| 34 | Mirah's Song (15806) | 40.0 |  | -152.5 |  | -112.5 | -113.6 | -112.4 | -111.9 | -114.5 | -111.7 | -113.3 | guide |  |
| 38 | Enchanted Azsharite Felbane Dagger (10697) | 21.9 |  | -136.8 |  | -115.0 | -115.9 | -115.0 | -115.0 | -114.9 | -114.8 | -114.8 | unvalued: unmodelled use |  |
| 39 | Ironwood Blade (279259) | 37.8 |  | -211.8 |  | -174.0 | -115.6 | -173.4 | -174.6 | -175.5 | -174.2 | -174.3 | guide |  |
| 45 | Quel'Serrar (18348) | 11.3 | 19.3 | -154.9 |  | -124.3 | -124.4 | -124.2 | -125.2 | -124.9 | -124.5 | -124.4 | guide |  |
| 55 | Greenhammer (279261) | 29.3 |  | -224.9 |  | -195.6 | -136.2 | -194.9 | -195.7 | -198.7 | -195.5 | -197.0 | guide |  |
| 77 | Scaleguard Scimitar (280022) | 50.8 |  | -220.8 |  | -170.1 | -171.8 | -170.1 | -170.7 | -171.2 | -167.1 | -166.5 | guide |  |
| 92 | Hurd Smasher (13198) | 0.0 |  | -190.8 |  | -190.8 | -190.8 | -190.8 | -190.8 | -190.8 | -190.8 | -190.8 | unvalued: unmodelled chance on hit |  |
| 97 | Thrash Blade (17705) | 0.0 | 134.5 | -331.7 |  | -197.2 | -197.2 | -197.2 | -197.2 | -197.2 | -197.2 | -197.2 | guide |  |
| 110 | Fist of Stone (17733) | 11.3 |  | -218.9 |  | -207.6 | -207.7 | -207.5 | -208.5 | -208.2 | -207.8 | -207.7 | unvalued: unmodelled chance on hit |  |
| 116 | Cinderedge Crescent (280029) | 42.5 |  | -254.7 |  | -212.2 | -213.4 | -212.2 | -212.5 | -212.3 | -211.9 | -211.7 | guide |  |
| 121 | Fist of Stone (17943) | 2.1 |  | -218.6 |  | -216.5 | -216.6 | -216.5 | -216.9 | -217.0 | -216.5 | -216.5 | unvalued: unmodelled chance on hit |  |
| 131 | Jang'thraze the Protector (9380) | 0.0 |  | -229.4 |  | -229.4 | -229.4 | -229.4 | -229.4 | -229.4 | -229.4 | -229.4 | unvalued: unmodelled use, chance on hit |  |
| 132 | Jang'thraze the Protector (11086) | 0.0 |  | -229.4 |  | -229.4 | -229.4 | -229.4 | -229.4 | -229.4 | -229.4 | -229.4 | unvalued: unmodelled use, chance on hit |  |
| 144 | Fist of the Damned (10804) | 0.4 |  | -240.0 |  | -239.6 | -239.2 | -239.6 | -239.4 | -240.2 | -238.7 | -240.3 | unvalued: unmodelled chance on hit |  |
| 146 | Krol Blade (2244) | 54.8 |  | -295.1 |  | -240.3 | -241.8 | -240.3 | -239.6 | -239.7 | -239.5 | -239.1 | guide |  |
| 155 | Blade of Senseless Slaughter (284101) | 42.2 |  | -290.5 |  | -248.4 | -249.8 | -248.3 | -248.5 | -249.7 | -247.9 | -248.6 | unvalued: set not in the sim |  |
| 158 | Dal'Rend's Sacred Charge (12940) | 41.4 |  | -293.2 |  | -251.9 | -252.9 | -251.9 | -250.7 | -250.9 | -251.0 | -250.7 | guide |  |
| 206 | Demonfork (12621) | 0.0 |  | -308.5 |  | -308.5 | -308.5 | -308.5 | -308.5 | -308.5 | -308.5 | -308.5 | unvalued: unmodelled chance on hit |  |
| 216 | Serenity (12781) | 0.0 |  | -321.0 |  | -321.0 | -321.0 | -321.0 | -321.0 | -321.0 | -321.0 | -321.0 | unvalued: unmodelled chance on hit |  |

## offhand (27 of 1097 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Immovable Object (19321) | 274.1 |  |  |  | 274.1 | 264.0 | 273.9 | 250.3 | 239.8 | 289.2 | 291.9 | top, guide | yes |
| 2 | Evergreen Shield (279262) | 270.9 |  |  |  | 270.9 | 261.0 | 270.7 | 246.1 | 236.3 | 281.0 | 282.9 | top, current |  |
| 3 | Intricately Runed Shield (18696) | 252.0 |  |  |  | 252.0 | 242.6 | 251.8 | 230.3 | 220.4 | 266.3 | 268.7 | top, guide |  |
| 4 | Barrier Shield (18499) | 243.7 |  |  |  | 243.7 | 236.8 | 243.5 | 228.1 | 213.5 | 264.8 | 259.2 | top, guide |  |
| 5 | Crystalline Rampart (278658) | 242.5 |  |  |  | 242.5 | 263.0 | 242.6 | 217.0 | 206.6 | 251.8 | 253.3 | top |  |
| 6 | Dreadguard's Protector (18756) | 248.1 |  |  |  | 248.1 | 238.1 | 247.9 | 226.6 | 217.7 | 257.2 | 258.5 | top, guide |  |
| 7 | Petrified Bark Shield (18352) | 240.7 |  |  |  | 240.7 | 231.5 | 240.5 | 220.0 | 210.0 | 255.2 | 257.6 | top |  |
| 8 | Barrow Bastion (278992) | 239.6 |  |  |  | 239.6 | 232.8 | 239.8 | 215.2 | 199.9 | 253.7 | 247.1 | top |  |
| 9 | Observer's Shield (18485) | 200.3 |  |  |  | 200.3 | 252.2 | 200.7 | 179.3 | 169.8 | 208.4 | 209.6 | top, guide |  |
| 10 | Bloodfur Bulwark (280063) | 231.5 |  |  |  | 231.5 | 225.2 | 231.4 | 215.7 | 202.0 | 250.2 | 244.3 | top, guide |  |
| 11 | Fatebound Buckler (279831) | 236.4 |  |  |  | 236.4 | 227.7 | 236.3 | 217.2 | 207.4 | 247.3 | 248.2 | top |  |
| 12 | Avalanchion's Stony Hide (18673) | 230.0 |  |  |  | 230.0 | 221.4 | 229.8 | 208.2 | 199.5 | 241.1 | 243.1 | top, guide |  |
| 13 | Raptorscale Bulwark (280014) | 232.7 |  |  |  | 232.7 | 223.6 | 232.7 | 211.3 | 201.2 | 242.6 | 241.5 | top |  |
| 14 | Triumphant Shield of the Tiger (15687, suffix 699) | 232.6 |  |  |  | 232.6 | 223.9 | 232.5 | 213.6 | 202.2 | 242.1 | 241.4 | top |  |
| 15 | Masterwork Shield of Blocking (10271, suffix 1677) | 219.4 |  |  |  | 219.4 | 215.2 | 219.3 | 210.6 | 193.1 | 241.5 | 226.8 | top |  |
| 15 | Masterwork Shield of the Tiger (10271, suffix 698) | 230.9 |  |  |  | 230.9 | 222.2 | 230.8 | 211.8 | 200.7 | 240.3 | 239.8 | top |  |
| 16 | Hyperion Shield of Blocking (10367, suffix 1678) | 219.4 |  |  |  | 219.4 | 215.2 | 219.3 | 210.6 | 193.1 | 241.5 | 226.8 | top |  |
| 16 | Hyperion Shield of the Tiger (10367, suffix 698) | 230.9 |  |  |  | 230.9 | 222.2 | 230.8 | 211.8 | 200.7 | 240.3 | 239.8 | top |  |
| 17 | Exalted Shield of Blocking (14982, suffix 1678) | 219.4 |  |  |  | 219.4 | 215.2 | 219.3 | 210.6 | 193.1 | 241.5 | 226.8 | top |  |
| 17 | Exalted Shield of the Tiger (14982, suffix 698) | 230.9 |  |  |  | 230.9 | 222.2 | 230.8 | 211.8 | 200.7 | 240.3 | 239.8 | top |  |
| 18 | Crest of Retribution (13375) | 227.3 |  |  |  | 227.3 | 219.5 | 227.1 | 210.1 | 198.7 | 240.1 | 236.6 | top |  |
| 19 | Bulwark of Lost Seasons (278216) | 224.3 |  |  |  | 224.3 | 217.9 | 224.5 | 201.0 | 186.3 | 239.5 | 231.7 | top |  |
| 20 | Mercurial Guard of Blocking (10158, suffix 1677) | 215.7 |  |  |  | 215.7 | 211.7 | 215.6 | 207.2 | 189.9 | 237.7 | 222.9 | top |  |
| 20 | Mercurial Guard of the Tiger (10158, suffix 698) | 227.2 |  |  |  | 227.2 | 218.7 | 227.2 | 208.5 | 197.5 | 236.5 | 235.9 | top |  |
| 21 | Demon Guard of the Tiger (10366, suffix 696) | 220.9 |  |  |  | 220.9 | 212.6 | 220.9 | 202.4 | 191.6 | 229.9 | 229.3 | top |  |
| 25 | Blackskull Shield (1169) | 218.5 |  |  |  | 218.5 | 213.3 | 218.4 | 204.0 | 192.2 | 225.5 | 226.7 | top, guide |  |
| 28 | Draconian Deflector (12602) | 208.4 |  |  |  | 208.4 | 202.1 | 208.5 | 187.0 | 174.1 | 221.7 | 215.5 | guide |  |

## ranged (28 of 332 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 26.6 |  |  |  | 26.6 | 85.4 | 27.2 | 26.6 | 25.6 | 26.5 | 26.3 | top, current | yes |
| 2 | Wraithfang Knives (278260) | 22.8 |  |  |  | 22.8 | 81.7 | 23.4 | 22.7 | 21.7 | 22.6 | 22.5 | top |  |
| 3 | Satyr's Bow (18323) | 8.3 |  |  |  | 8.3 | 67.7 | 8.9 | 8.7 | 7.6 | 8.2 | 8.0 | top, guide |  |
| 4 | Blackcrow (12651) | 8.2 |  |  |  | 8.2 | 61.8 | 8.7 | 8.7 | 6.9 | 8.2 | 7.5 | top, guide |  |
| 5 | Deep Jungle Rifle (280020) | 23.9 |  |  |  | 23.9 | 52.8 | 24.2 | 23.7 | 23.3 | 23.8 | 23.8 | top, guide |  |
| 6 | Bloodseeker (19107) | 33.8 |  |  |  | 33.8 | 32.9 | 33.9 | 34.3 | 32.2 | 34.5 | 33.2 | top, guide |  |
| 7 | Truesight Rifle (280083) | 29.0 |  |  |  | 29.0 | 28.2 | 29.0 | 29.2 | 29.3 | 29.4 | 29.6 | top, guide |  |
| 8 | Crystal Slugthrower (20722) | 28.4 |  |  |  | 28.4 | 27.2 | 28.4 | 28.1 | 28.2 | 28.5 | 28.6 | top |  |
| 9 | Precisely Calibrated Boomstick (2100) | 27.0 |  |  |  | 27.0 | 26.7 | 27.1 | 28.0 | 26.0 | 27.8 | 26.7 | top, guide |  |
| 10 | Starlight Throwing Knives (278540) | 25.5 |  |  |  | 25.5 | 25.2 | 25.6 | 25.9 | 24.3 | 27.6 | 24.4 | top |  |
| 11 | Archstrike Bow of the Tiger (15289, suffix 684) | 26.6 |  |  |  | 26.6 | 25.9 | 26.7 | 27.0 | 25.3 | 27.2 | 26.1 | top |  |
| 12 | Riphook (12653) | 26.7 |  |  |  | 26.7 | 25.5 | 26.7 | 26.7 | 26.8 | 26.9 | 27.0 | top |  |
| 13 | Hawkeye Bow of Strength (15296, suffix 190) | 24.8 |  |  |  | 24.8 | 23.7 | 24.8 | 24.8 | 24.6 | 25.0 | 25.0 | top |  |
| 13 | Hawkeye Bow of the Tiger (15296, suffix 683) | 25.0 |  |  |  | 25.0 | 24.2 | 25.0 | 25.3 | 23.8 | 25.4 | 24.5 | top |  |
| 14 | Flightblade Throwing Axe (13173) | 24.8 |  |  |  | 24.8 | 23.7 | 24.8 | 24.8 | 24.6 | 25.0 | 25.0 | top |  |
| 15 | Ankle Slicers (284587) | 23.8 |  |  |  | 23.8 | 23.0 | 23.9 | 23.1 | 23.4 | 23.8 | 23.8 | top |  |
| 16 | Houndmaster's Bow (11628) | 22.8 |  |  |  | 22.8 | 21.8 | 22.8 | 22.8 | 22.8 | 23.0 | 23.0 | top |  |
| 17 | Blasthorn Bow of Strength (15288, suffix 189) | 22.0 |  |  |  | 22.0 | 21.0 | 22.0 | 22.0 | 21.9 | 22.2 | 22.2 | top |  |
| 17 | Blasthorn Bow of the Tiger (15288, suffix 681) | 22.2 |  |  |  | 22.2 | 21.6 | 22.3 | 22.5 | 21.1 | 22.7 | 21.8 | top |  |
| 18 | Quillfire Bow of the Tiger (15295, suffix 681) | 22.2 |  |  |  | 22.2 | 21.6 | 22.3 | 22.5 | 21.1 | 22.7 | 21.8 | top |  |
| 19 | Burnside Rifle of Strength (15324, suffix 189) | 22.0 |  |  |  | 22.0 | 21.0 | 22.0 | 22.0 | 21.9 | 22.2 | 22.2 | top |  |
| 19 | Burnside Rifle of the Tiger (15324, suffix 681) | 22.2 |  |  |  | 22.2 | 21.6 | 22.3 | 22.5 | 21.1 | 22.7 | 21.8 | top |  |
| 20 | Sharpshooter Harquebus of Strength (15325, suffix 189) | 22.0 |  |  |  | 22.0 | 21.0 | 22.0 | 22.0 | 21.9 | 22.2 | 22.2 | top |  |
| 20 | Sharpshooter Harquebus of the Tiger (15325, suffix 681) | 22.2 |  |  |  | 22.2 | 21.6 | 22.3 | 22.5 | 21.1 | 22.7 | 21.8 | top |  |
| 21 | Vicious Throwing Stars (270106) | 22.2 |  |  |  | 22.2 | 21.6 | 22.3 | 22.5 | 21.1 | 22.7 | 21.8 | top |  |
| 22 | Guttbuster (13139) | 21.8 |  |  |  | 21.8 | 21.4 | 21.9 | 22.3 | 20.0 | 22.4 | 20.9 | top |  |
| 23 | Unsophisticated Hand Cannon (18460) | 22.0 |  |  |  | 22.0 | 21.0 | 22.0 | 22.0 | 21.9 | 22.2 | 22.2 | top |  |
| 32 | Gorewood Bow (16996) | 19.8 |  |  |  | 19.8 | 19.5 | 19.9 | 19.3 | 18.7 | 19.9 | 19.4 | guide |  |

