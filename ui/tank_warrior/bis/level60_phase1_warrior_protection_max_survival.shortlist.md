# Shortlist: warrior_protection_max_survival

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `de2019cd9d166a1b391f`, in 1s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.8% (below 8% hit), Defense 412.0 (below 440 Defense), miss+dodge+parry+block 62.4% (below uncrushable).

Final set: hit 7.9% (below 8% hit), Defense 405.0 (below 440 Defense), miss+dodge+parry+block 63.3% (below uncrushable).

Weights per point (the six largest):

- current: Dodge 22.9891, Parry 21.5440, MeleeHaste 10.0848, Hit 8.2022, Crit 2.6619, Block -2.5003
- below 8% hit: Hit 22.8808, Dodge 20.9802, Parry 20.9292, Expertise -9.0779, MeleeHaste -2.9387, Crit 2.6467
- above 8% hit: Dodge 21.7422, Parry 20.7459, MeleeHaste 10.3753, Crit 8.5731, Block 6.2428, Expertise -4.7534
- below 440 Defense: Dodge 20.3432, Parry 16.1083, MeleeHaste 11.8292, Expertise -6.8045, Hit 5.5381, Defense 2.0865
- above 440 Defense: Parry 33.4407, Dodge 30.2703, MeleeHaste 16.3845, Crit 5.0187, Defense 3.1105, Block 3.0236
- below uncrushable: Parry 26.1271, Dodge 22.6161, Crit 11.0321, MeleeHaste 8.6579, Expertise 5.3394, Hit 2.7571
- above uncrushable: Parry 26.7754, Dodge 25.5941, Crit 14.0921, MeleeHaste 12.5160, Hit 9.4152, Expertise 6.4305

## head (41 of 2022 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Helm of Wrath (16963) | 210.2 |  |  |  | 210.2 | 187.2 | 193.5 | 182.6 | 197.6 | 220.1 | 226.1 | top, current: Battlegear of Wrath: 3 piece bonus not modelled | yes |
| 2 | Greathelm of Glory (280910) | 183.0 |  |  | 10.8 | 193.8 | 166.5 | 174.9 | 160.4 | 186.4 | 211.3 | 218.0 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 3 | Helm of Glory (280904) | 166.2 |  |  | 8.1 | 174.4 | 146.2 | 171.9 | 155.5 | 166.7 | 186.9 | 197.4 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Faceguard of Heroism (226869) | 168.7 |  |  | 10.3 | 179.0 | 163.5 | 165.5 | 154.9 | 170.0 | 187.5 | 192.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Helm of the Unbreakable (278315) | 168.3 |  |  |  | 168.3 | 140.3 | 149.6 | 135.5 | 159.9 | 185.4 | 192.0 | top |  |
| 6 | Crown of the Crescent Hunt (278302) | 143.4 |  |  |  | 143.4 | 124.2 | 143.2 | 126.8 | 136.5 | 165.5 | 179.5 | top |  |
| 7 | Crown of Heroism (226860) | 147.8 |  |  | 10.3 | 158.1 | 139.9 | 151.5 | 134.7 | 143.5 | 170.7 | 176.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Vanguard Greathelm (279490) | 162.9 |  |  |  | 162.9 | 144.4 | 148.4 | 136.7 | 148.8 | 169.0 | 174.5 | top |  |
| 9 | Greathelm of the Colossus (278258) | 163.6 |  |  |  | 163.6 | 163.7 | 147.0 | 141.3 | 141.7 | 163.2 | 173.5 | top |  |
| 10 | Helm of Valor (16731) | 146.9 |  |  | 9.4 | 156.2 | 132.2 | 149.6 | 136.1 | 143.8 | 167.6 | 171.3 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Crown of the Blackmaw (278960) | 143.5 |  |  |  | 143.5 | 127.8 | 139.1 | 122.5 | 129.7 | 156.1 | 162.2 | top |  |
| 12 | Thaloruun, Crown of the Wild King (278488) | 111.6 |  |  |  | 111.6 | 82.2 | 122.7 | 96.5 | 119.6 | 149.9 | 160.2 | top |  |
| 13 | Helm of the Empty Vessel (278432) | 142.4 |  |  |  | 142.4 | 117.2 | 127.7 | 115.3 | 127.7 | 153.6 | 158.7 | top |  |
| 14 | Enchanted Thorium Helm (12620) | 145.4 |  |  |  | 145.4 | 132.8 | 134.5 | 125.0 | 138.3 | 153.2 | 157.6 | top, guide |  |
| 15 | Mask of the Dreadmother (278936) | 132.4 |  |  |  | 132.4 | 114.3 | 130.6 | 118.3 | 139.3 | 151.6 | 157.5 | top |  |
| 16 | Helm of Narv (2245) | 134.8 |  |  |  | 134.8 | 103.8 | 131.8 | 116.6 | 129.0 | 152.4 | 155.8 | top |  |
| 17 | Exalted Helmet of the Monkey (14979, suffix 638) | 131.1 |  |  |  | 131.1 | 101.1 | 132.1 | 114.9 | 124.0 | 149.8 | 153.9 | top |  |
| 18 | Outlaw's Collar (279253) | 113.3 |  |  |  | 113.3 | 81.8 | 122.0 | 96.2 | 114.8 | 145.3 | 153.4 | top, guide |  |
| 19 | Howling Peak Helm (279515) | 122.9 |  |  |  | 122.9 | 89.0 | 129.2 | 110.0 | 122.2 | 147.8 | 152.5 | top |  |
| 20 | Helm of Awareness (18313) | 143.0 |  |  |  | 143.0 | 124.6 | 131.7 | 121.3 | 143.3 | 144.7 | 152.2 | top |  |
| 21 | The Black Helm (276071) | 140.8 |  |  |  | 140.8 | 128.2 | 130.0 | 120.9 | 133.3 | 148.0 | 152.2 | top |  |
| 23 | Lightforge Helm (16727) | 130.7 |  |  | 4.1 | 134.8 | 115.0 | 129.4 | 117.6 | 123.0 | 144.2 | 147.5 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Helm of the Executioner (22411) | 138.8 |  |  |  | 138.8 | 145.3 | 118.3 | 115.8 | 114.3 | 134.3 | 146.8 | top, guide |  |
| 25 | Lionheart Helm (12640) | 115.7 |  |  |  | 115.7 | 138.8 | 111.5 | 98.7 | 97.6 | 124.8 | 146.7 | top, guide |  |
| 30 | Roostkeeper's Visage (278273) | 122.9 |  |  |  | 122.9 | 106.7 | 108.7 | 100.8 | 125.3 | 136.4 | 141.6 | top |  |
| 31 | Golem Skull Helm (11746) | 130.0 |  |  |  | 130.0 | 121.2 | 122.0 | 113.9 | 125.0 | 137.1 | 141.5 | top |  |
| 35 | Enriched Thorium Helm (250597) | 128.8 |  |  |  | 128.8 | 116.9 | 119.0 | 109.7 | 120.6 | 134.8 | 139.6 | top |  |
| 37 | Beaststalker's Cap (16677) | 107.6 |  |  | 6.5 | 114.2 | 85.9 | 116.5 | 101.1 | 111.3 | 132.9 | 136.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Stalwart Helm (250599) | 108.5 |  |  |  | 108.5 | 132.7 | 93.0 | 94.0 | 85.4 | 99.6 | 117.2 | top |  |
| 46 | Savage Gladiator Helm (11729) | 109.2 |  |  | 6.3 | 115.5 | 92.4 | 111.9 | 100.2 | 109.2 | 128.0 | 131.0 | set partner |  |
| 49 | Imperial Plate Helm (12427) | 108.2 |  |  | 12.8 | 121.0 | 109.5 | 113.4 | 106.2 | 108.9 | 124.3 | 126.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 54 | Shadowcraft Cap (16707) | 91.6 |  |  | 6.5 | 98.1 | 73.0 | 101.7 | 88.3 | 99.1 | 116.6 | 120.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Mask of the Unforgiven (13404) | 72.4 |  |  |  | 72.4 | 97.1 | 59.4 | 57.5 | 62.6 | 73.6 | 91.9 | guide |  |
| 117 | Coif of Elements (16667) | 70.6 |  |  | 4.1 | 74.7 | 66.4 | 69.1 | 64.1 | 66.1 | 76.3 | 78.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Defias Enforcer's Mask (287019) | 61.7 |  |  |  | 61.7 | 44.5 | 50.1 | 45.3 | 57.2 | 69.1 | 70.5 | guide: set not in the sim |  |
| 156 | Wildheart Cowl (16720) | 42.4 |  |  | 7.1 | 49.6 | 44.4 | 45.7 | 43.0 | 44.8 | 50.6 | 51.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Dreadmist Mask (16698) | 36.8 |  |  | 4.1 | 40.9 | 34.4 | 35.6 | 33.2 | 36.1 | 41.3 | 42.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Devout Crown (16693) | 32.7 |  |  | 4.1 | 36.8 | 30.8 | 32.0 | 29.9 | 32.4 | 37.3 | 38.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | Magister's Crown (16686) | 27.9 |  |  | 4.1 | 32.0 | 27.4 | 28.4 | 26.5 | 28.3 | 32.3 | 33.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Twilight Cultist Cowl (20408) | 8.7 |  |  |  | 8.7 | 7.7 | 8.3 | 7.5 | 7.3 | 8.9 | 9.1 | unvalued: set not in the sim |  |
| 228 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (42 of 532 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 71.9 |  |  |  | 71.9 | 65.7 | 64.9 | 61.5 | 80.5 | 74.8 | 79.6 | top, current | yes |
| 2 | Amulet of the Darkmoon (19491) | 57.0 |  |  |  | 57.0 | 39.4 | 64.6 | 54.3 | 63.1 | 74.0 | 77.1 | top, guide |  |
| 3 | Locket of Forbidden Love (279498) | 36.7 |  |  |  | 36.7 | 16.4 | 43.5 | 25.0 | 43.5 | 64.1 | 71.2 | top |  |
| 4 | Hunter's Trophy (278980) | 51.5 |  |  |  | 51.5 | 61.1 | 43.3 | 43.1 | 44.0 | 53.3 | 65.6 | top |  |
| 5 | Talisman of Evasion (13177) | 48.9 |  |  |  | 48.9 | 43.2 | 52.1 | 46.3 | 65.1 | 58.1 | 63.5 | top |  |
| 6 | Great Bear's Mark (278323) | 48.3 |  |  |  | 48.3 | 37.2 | 39.5 | 35.6 | 52.0 | 57.9 | 60.9 | top |  |
| 7 | Skywarden Pendant (278298) | 40.9 |  |  |  | 40.9 | 43.0 | 42.1 | 35.8 | 39.8 | 50.9 | 60.8 | top |  |
| 8 | Evil Eye Pendant (18381) | 39.4 |  |  |  | 39.4 | 30.7 | 47.7 | 39.8 | 52.1 | 55.4 | 59.0 | top |  |
| 9 | Scout's Medallion (19534) | 41.5 |  |  |  | 41.5 | 25.7 | 46.3 | 38.0 | 45.2 | 54.6 | 56.6 | top |  |
| 10 | Onyxia Tooth Pendant (18404) | 36.1 |  |  |  | 36.1 | 42.4 | 36.3 | 29.1 | 33.4 | 45.4 | 56.1 | top |  |
| 11 | Verek's Collar (11755) | 46.9 |  |  |  | 46.9 | 44.1 | 43.6 | 41.3 | 55.9 | 48.5 | 52.5 | top |  |
| 12 | Horn of Ve'han (275736) | 38.6 |  |  |  | 38.6 | 55.8 | 26.3 | 30.4 | 33.2 | 34.1 | 44.1 | top, guide |  |
| 13 | Artifact Seeker's Pendant (277202) | 45.2 |  |  |  | 45.2 | 34.3 | 45.2 | 40.0 | 45.9 | 52.9 | 54.5 | top |  |
| 14 | Gorget of Remorse (278475) | 42.7 |  |  |  | 42.7 | 37.3 | 31.0 | 29.5 | 39.5 | 48.0 | 53.6 | top |  |
| 15 | Prismatic Pendant of Eluding (12048, suffix 1772) | 37.6 |  |  |  | 37.6 | 28.5 | 41.3 | 35.4 | 48.4 | 44.9 | 49.0 | top |  |
| 16 | Riptide Pendant (278933) | 35.2 |  |  |  | 35.2 | 33.3 | 38.6 | 30.6 | 36.6 | 44.8 | 48.9 | top |  |
| 17 | Woven Ivy Necklace (19159) | 37.2 |  |  |  | 37.2 | 26.8 | 39.0 | 33.7 | 39.0 | 45.5 | 47.1 | top |  |
| 18 | Jungle Necklace of Eluding (12046, suffix 1769) | 36.0 |  |  |  | 36.0 | 27.7 | 39.1 | 33.8 | 46.4 | 42.4 | 46.4 | top |  |
| 19 | Scout's Medallion (19535) | 33.2 |  |  |  | 33.2 | 20.6 | 37.0 | 30.4 | 36.2 | 43.7 | 45.3 | top |  |
| 20 | Whisperchain Amulet (278453) | 32.5 |  |  |  | 32.5 | 24.4 | 34.3 | 28.1 | 31.1 | 41.0 | 44.8 | top |  |
| 21 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 34.3 |  |  |  | 34.3 | 26.9 | 37.0 | 32.1 | 44.4 | 39.9 | 43.8 | top |  |
| 22 | Swamp Pendant of Eluding (12045, suffix 1768) | 34.3 |  |  |  | 34.3 | 26.9 | 37.0 | 32.1 | 44.4 | 39.9 | 43.8 | top |  |
| 23 | Vermilion Necklace of Eluding (12027, suffix 1760) | 31.1 |  |  |  | 31.1 | 25.2 | 32.6 | 28.7 | 40.4 | 35.0 | 38.6 | top |  |
| 23 | Vermilion Necklace of the Monkey (12027, suffix 611) | 33.4 |  |  |  | 33.4 | 21.5 | 35.4 | 29.6 | 35.1 | 42.2 | 43.6 | top |  |
| 24 | Granite Necklace of Eluding (12036, suffix 1760) | 31.1 |  |  |  | 31.1 | 25.2 | 32.6 | 28.7 | 40.4 | 35.0 | 38.6 | top |  |
| 24 | Granite Necklace of the Monkey (12036, suffix 611) | 33.4 |  |  |  | 33.4 | 21.5 | 35.4 | 29.6 | 35.1 | 42.2 | 43.6 | top |  |
| 25 | Sunprism Pendant (20649) | 31.5 |  |  |  | 31.5 | 19.3 | 35.7 | 29.1 | 34.7 | 41.9 | 43.5 | top |  |
| 27 | Conqueror's Medallion (12059) | 36.0 |  |  |  | 36.0 | 28.9 | 35.5 | 32.0 | 36.3 | 41.2 | 42.5 | top |  |
| 28 | Arctic Pendant of Eluding (12044, suffix 1764) | 32.7 |  |  |  | 32.7 | 26.0 | 34.8 | 30.4 | 42.4 | 37.4 | 41.2 | top |  |
| 29 | Beads of Ogre Might (22150) | 29.1 |  |  |  | 29.1 | 41.8 | 19.9 | 23.9 | 22.2 | 24.0 | 30.5 | top, guide |  |
| 30 | Medallion of Grand Marshal Morris (13091) | 33.5 |  |  |  | 33.5 | 35.0 | 31.2 | 29.8 | 41.6 | 38.4 | 40.8 | top, guide |  |
| 32 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 31.1 |  |  |  | 31.1 | 25.2 | 32.6 | 28.7 | 40.4 | 35.0 | 38.6 | top |  |
| 33 | Obsidian Pendant of Eluding (12035, suffix 1760) | 31.1 |  |  |  | 31.1 | 25.2 | 32.6 | 28.7 | 40.4 | 35.0 | 38.6 | top |  |
| 34 | Everstaring Abomination Eye (284097) | 30.5 |  |  |  | 30.5 | 39.9 | 19.2 | 22.2 | 21.5 | 25.5 | 32.3 | top |  |
| 37 | Mark of Captivity (287024) | 35.2 |  |  |  | 35.2 | 33.4 | 31.4 | 30.4 | 38.0 | 37.9 | 39.1 | top |  |
| 38 | Star of Mystaria (12103) | 22.7 |  |  |  | 22.7 | 38.9 | 11.4 | 16.2 | 13.1 | 15.8 | 24.6 | top |  |
| 41 | Pendant of Celerity (22340) | 24.4 |  |  |  | 24.4 | 31.3 | 23.1 | 22.3 | 22.3 | 27.5 | 35.4 | top, guide |  |
| 43 | Nacreous Shell Necklace (22403) | 21.1 |  |  |  | 21.1 | 33.3 | 12.0 | 15.5 | 13.4 | 15.6 | 22.8 | top |  |
| 44 | Sentimental Locket (276740) | 20.6 |  |  |  | 20.6 | 33.3 | 14.4 | 20.5 | 14.3 | 15.5 | 22.6 | top |  |
| 48 | Will of the Martyr (17044) | 28.2 |  |  |  | 28.2 | 25.2 | 24.9 | 24.5 | 27.0 | 28.8 | 28.6 | guide |  |
| 57 | Mark of Fordring (15411) | 12.2 |  |  |  | 12.2 | 13.2 | 18.2 | 11.6 | 15.5 | 20.8 | 23.6 | guide |  |
| 73 | Lei of Lilies (1315) | 17.2 |  |  |  | 17.2 | 13.1 | 13.7 | 12.8 | 14.9 | 17.5 | 17.6 | unvalued: unmodelled use |  |

## shoulder (42 of 1778 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 167.7 |  |  |  | 167.7 | 140.7 | 161.5 | 144.2 | 167.1 | 191.7 | 199.4 | top |  |
| 2 | Shoulders of Glory (280903) | 153.2 |  |  | 8.1 | 161.3 | 127.9 | 155.5 | 137.8 | 152.2 | 182.3 | 187.7 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 3 | Pauldrons of Glory (280909) | 154.1 |  |  | 10.8 | 164.8 | 141.0 | 149.2 | 136.5 | 157.2 | 179.7 | 185.4 | top, current: Battleplate of Glory: 3 piece bonus not modelled | yes |
| 4 | Defiler's Plate Spaulders (20212) | 154.3 |  |  | 4.9 | 159.1 | 131.6 | 159.3 | 142.2 | 151.1 | 177.3 | 182.3 | top |  |
| 5 | Drake Root Pauldrons (278394) | 154.5 |  |  |  | 154.5 | 128.7 | 155.3 | 138.3 | 145.9 | 172.0 | 177.0 | top |  |
| 6 | Defiler's Lamellar Spaulders (20184) | 145.7 |  |  |  | 145.7 | 120.2 | 147.6 | 130.9 | 138.8 | 163.7 | 168.6 | top |  |
| 7 | Pauldrons of Heroism (226867) | 138.5 |  |  | 10.3 | 148.8 | 129.7 | 145.8 | 132.5 | 143.7 | 162.8 | 167.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Shoulders of Glory (273946) | 133.4 |  |  | 8.1 | 141.6 | 112.4 | 136.1 | 120.8 | 133.6 | 159.8 | 164.5 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 9 | Pauldrons of Glory (273950) | 133.7 |  |  | 10.8 | 144.5 | 125.0 | 131.4 | 120.7 | 137.7 | 156.6 | 161.4 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 10 | Spaulders of Heroism (226858) | 132.7 |  |  | 10.3 | 143.0 | 119.7 | 140.7 | 126.7 | 133.7 | 156.4 | 160.3 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Darkspear Spaulders (272108) | 135.9 |  |  |  | 135.9 | 118.1 | 129.9 | 113.5 | 121.5 | 148.0 | 153.5 | top |  |
| 12 | Spaulders of Valor (16733) | 127.0 |  |  | 9.4 | 136.3 | 118.4 | 133.3 | 121.2 | 130.9 | 148.8 | 153.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Darkspear Epaulets (272106) | 110.0 |  |  |  | 110.0 | 79.3 | 124.8 | 99.4 | 113.8 | 142.9 | 150.5 | top |  |
| 14 | Ebonsteel Spaulders (12557) | 125.4 |  |  |  | 125.4 | 104.5 | 122.0 | 109.2 | 114.3 | 136.1 | 139.5 | top, guide |  |
| 15 | Darkspear Mantle (272107) | 121.0 |  |  |  | 121.0 | 103.5 | 115.6 | 99.5 | 106.4 | 132.0 | 137.6 | top |  |
| 16 | Mantle of the Greatstag (278212) | 113.0 |  |  |  | 113.0 | 98.6 | 110.6 | 100.3 | 120.3 | 129.4 | 134.6 | top |  |
| 17 | Spaulders of the King's Hunt (278410) | 111.7 |  |  |  | 111.7 | 101.8 | 107.4 | 97.1 | 102.0 | 123.6 | 134.5 | top |  |
| 18 | Defiler's Chain Pauldrons (20158) | 106.3 |  |  | 4.9 | 111.1 | 83.5 | 114.1 | 98.7 | 108.4 | 129.9 | 133.6 | top |  |
| 19 | Stockade Pauldrons (14552) | 121.8 |  |  |  | 121.8 | 111.6 | 112.5 | 104.0 | 117.1 | 128.7 | 133.3 | top |  |
| 20 | Pauldrons of Zin-Azshari (278526) | 118.1 |  |  |  | 118.1 | 98.8 | 107.6 | 97.0 | 106.0 | 127.4 | 132.1 | top |  |
| 21 | Bleak Eye Shoulderplates (280075) | 113.5 |  |  |  | 113.5 | 89.5 | 113.5 | 99.3 | 105.6 | 127.7 | 131.1 | top |  |
| 22 | Defiler's Leather Shoulders (20194) | 104.9 |  |  | 4.9 | 109.8 | 86.0 | 112.4 | 99.3 | 108.7 | 126.8 | 129.8 | top |  |
| 23 | Mantle of Desire (278968) | 119.3 |  |  |  | 119.3 | 101.7 | 118.1 | 112.0 | 115.4 | 121.4 | 129.3 | top |  |
| 24 | Lightforge Spaulders (16729) | 114.0 |  |  | 4.1 | 118.1 | 115.3 | 107.2 | 101.3 | 102.0 | 120.2 | 128.9 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Bile-etched Spaulders (18384) | 114.3 |  |  |  | 114.3 | 108.1 | 109.0 | 101.5 | 109.9 | 120.7 | 124.7 | top |  |
| 29 | Bulky Iron Spaulders (18493) | 113.8 |  |  |  | 113.8 | 106.8 | 107.8 | 100.4 | 109.1 | 120.1 | 124.0 | top |  |
| 35 | Slamshot Shoulders (13166) | 112.2 |  |  |  | 112.2 | 104.6 | 98.8 | 93.5 | 95.2 | 112.1 | 116.8 | top |  |
| 41 | Sentinel's Pauldrons (250577) | 102.6 |  |  |  | 102.6 | 97.1 | 96.4 | 89.9 | 102.0 | 109.6 | 113.5 | guide |  |
| 54 | Beaststalker's Mantle (16679) | 83.6 |  |  | 6.5 | 90.1 | 70.6 | 88.7 | 78.5 | 85.1 | 101.1 | 103.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Shadowcraft Spaulders (16708) | 70.3 |  |  | 6.5 | 76.8 | 56.9 | 83.6 | 71.2 | 79.6 | 95.2 | 99.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Imperial Plate Shoulders (12428) | 82.0 |  |  | 12.8 | 94.8 | 86.1 | 89.4 | 83.7 | 85.2 | 97.3 | 99.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 71 | Savage Gladiator Shoulders (277117) | 80.6 |  |  | 6.3 | 86.9 | 92.6 | 73.6 | 73.2 | 72.6 | 83.5 | 91.6 | guide |  |
| 88 | Stormshroud Shoulders (15058) | 63.6 |  |  | 3.4 | 67.0 | 58.2 | 66.8 | 55.6 | 71.3 | 75.9 | 82.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 99 | Spaulders of Containment (287022) | 66.1 |  |  |  | 66.1 | 49.4 | 56.1 | 49.8 | 60.1 | 74.1 | 76.5 | guide |  |
| 106 | Pauldrons of Elements (16669) | 66.2 |  |  | 4.1 | 70.2 | 59.6 | 64.9 | 59.5 | 62.5 | 71.8 | 73.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Truestrike Shoulders (12927) | 56.1 |  |  |  | 56.1 | 72.9 | 41.7 | 45.9 | 42.7 | 48.9 | 59.1 | guide |  |
| 139 | Defias Enforcer's Shoulderpads (276741) | 49.8 |  |  |  | 49.8 | 43.8 | 47.7 | 42.0 | 46.6 | 55.0 | 56.8 | unvalued: set not in the sim |  |
| 164 | Wildheart Spaulders (16718) | 33.6 |  |  | 7.1 | 40.7 | 35.5 | 37.0 | 34.5 | 36.0 | 41.3 | 42.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 174 | Dreadmist Mantle (16701) | 33.9 |  |  | 4.1 | 37.9 | 31.8 | 32.9 | 30.8 | 33.5 | 38.4 | 39.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Magister's Mantle (16689) | 19.8 |  |  | 4.1 | 23.9 | 20.9 | 21.6 | 20.2 | 21.2 | 24.2 | 24.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 202 | Devout Mantle (16695) | 16.0 |  |  | 4.1 | 20.1 | 17.7 | 18.4 | 17.2 | 17.9 | 20.4 | 20.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 226 | Twilight Cultist Mantle (20406) | 8.0 |  |  |  | 8.0 | 7.1 | 7.6 | 6.9 | 6.8 | 8.2 | 8.4 | unvalued: set not in the sim |  |

## back (33 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 70.9 |  |  |  | 70.9 | 51.6 | 76.0 | 64.8 | 82.1 | 85.4 | 90.8 | top, guide |  |
| 2 | Omenfur Pelt (278962) | 63.9 |  |  |  | 63.9 | 64.1 | 61.2 | 56.2 | 59.8 | 72.6 | 83.9 | top, current | yes |
| 3 | Regent's Veil (278550) | 66.3 |  |  |  | 66.3 | 74.3 | 52.3 | 53.7 | 58.8 | 64.0 | 72.3 | top |  |
| 4 | Cloak of the Unerring (278412) | 62.1 |  |  |  | 62.1 | 67.6 | 55.5 | 54.4 | 56.1 | 64.0 | 72.7 | top |  |
| 5 | Phantom Commander Cloak (278259) | 48.2 |  |  |  | 48.2 | 29.8 | 60.5 | 48.7 | 56.5 | 68.0 | 71.0 | top |  |
| 6 | Shroud of Bygone Thrones (278514) | 55.3 |  |  |  | 55.3 | 42.4 | 57.5 | 50.3 | 56.7 | 65.8 | 68.1 | top |  |
| 7 | Stoneskin Gargoyle Cape (13397) | 56.3 |  |  |  | 56.3 | 43.8 | 55.7 | 49.3 | 54.9 | 64.3 | 66.1 | top, guide |  |
| 8 | Cloak of the Verdant Conclave (278446) | 47.5 |  |  |  | 47.5 | 33.6 | 37.9 | 32.5 | 54.1 | 61.6 | 65.7 | top |  |
| 9 | Shadow Prowler's Cloak (22269) | 47.6 |  |  |  | 47.6 | 30.7 | 53.0 | 43.7 | 51.0 | 61.7 | 64.0 | top, guide |  |
| 10 | Predator's Shroud (287044) | 48.6 |  |  |  | 48.6 | 35.6 | 48.5 | 42.4 | 48.5 | 56.9 | 58.3 | top |  |
| 11 | Stalwart Cloak (272415) | 49.6 |  |  |  | 49.6 | 56.6 | 37.1 | 38.5 | 37.6 | 45.1 | 52.2 | top, guide |  |
| 12 | Drape of the Black Thorn (278215) | 43.9 |  |  |  | 43.9 | 38.4 | 44.8 | 36.3 | 43.0 | 53.1 | 56.2 | top |  |
| 13 | The Emperor's New Cape (11930) | 46.4 |  |  |  | 46.4 | 32.9 | 45.0 | 39.0 | 45.0 | 53.8 | 55.2 | top |  |
| 14 | Eskhandar's Pelt (18204) | 40.8 |  |  |  | 40.8 | 51.2 | 36.2 | 32.0 | 34.3 | 44.4 | 54.2 | top |  |
| 15 | Blisterbane Wrap (12552) | 38.9 |  |  |  | 38.9 | 23.4 | 46.0 | 39.1 | 42.9 | 51.8 | 54.0 | top |  |
| 16 | Cape of the Black Baron (13340) | 37.9 |  |  |  | 37.9 | 26.2 | 46.0 | 38.3 | 43.6 | 51.0 | 52.9 | top |  |
| 17 | Redoubt Cloak (18495) | 47.0 |  |  |  | 47.0 | 43.3 | 41.6 | 39.2 | 49.4 | 50.9 | 52.8 | top, guide |  |
| 18 | Deathguard's Cloak (20068) | 46.4 |  |  |  | 46.4 | 38.5 | 45.2 | 41.7 | 46.0 | 51.4 | 52.1 | top |  |
| 19 | Howler's Furs (272414) | 38.6 |  |  |  | 38.6 | 50.3 | 28.8 | 32.2 | 30.6 | 33.8 | 40.4 | top, guide |  |
| 20 | Fel Cape (279269) | 37.0 |  |  |  | 37.0 | 29.7 | 37.1 | 27.9 | 34.7 | 46.1 | 49.5 | top, guide |  |
| 21 | Master's Cloak of the Monkey (10249, suffix 611) | 38.8 |  |  |  | 38.8 | 26.3 | 40.6 | 34.2 | 39.7 | 47.7 | 49.2 | top |  |
| 22 | Masterwork Cape of the Monkey (10267, suffix 611) | 38.8 |  |  |  | 38.8 | 26.3 | 40.6 | 34.2 | 39.7 | 47.7 | 49.2 | top |  |
| 23 | Supreme Cape of the Monkey (15437, suffix 611) | 38.8 |  |  |  | 38.8 | 26.3 | 40.6 | 34.2 | 39.7 | 47.7 | 49.2 | top |  |
| 24 | Blackveil Cape (11626) | 33.4 |  |  |  | 33.4 | 22.6 | 41.2 | 33.8 | 38.6 | 45.7 | 48.0 | top |  |
| 25 | Phantasmal Cloak (18689) | 45.4 |  |  |  | 45.4 | 40.7 | 41.6 | 39.2 | 41.5 | 46.9 | 47.9 | top |  |
| 27 | Astral Veil (278539) | 35.1 |  |  |  | 35.1 | 47.3 | 24.2 | 27.1 | 25.1 | 29.2 | 37.8 | top |  |
| 32 | Pale Moon Cloak (18734) | 44.0 |  |  |  | 44.0 | 40.8 | 38.3 | 40.0 | 38.4 | 43.3 | 46.2 | top |  |
| 34 | Bloodmoon Cloak (12967) | 42.4 |  |  |  | 42.4 | 35.9 | 36.7 | 33.7 | 39.9 | 44.5 | 45.5 | top |  |
| 35 | Cloak of Warding (18413) | 40.2 |  |  |  | 40.2 | 39.1 | 39.0 | 36.0 | 40.5 | 43.3 | 45.1 | top |  |
| 51 | Horseman's Unyielding Shroud (284100) | 38.3 |  |  | 3.0 | 41.3 | 36.3 | 36.6 | 35.4 | 38.4 | 42.1 | 42.1 | top |  |
| 52 | Cloak of the Tidemistress (276737) | 39.8 |  |  |  | 39.8 | 40.3 | 31.3 | 31.0 | 31.7 | 37.8 | 41.6 | top, guide |  |
| 53 | Cloak of Wild Majesty (280205) | 37.6 |  |  |  | 37.6 | 19.8 | 33.9 | 33.6 | 40.3 | 36.4 | 41.2 | top |  |
| 54 | Decayer's Drape (278270) | 32.9 |  |  |  | 32.9 | 40.5 | 25.4 | 26.1 | 25.5 | 27.1 | 35.5 | top |  |

## chest (41 of 2472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Resolve (278979) | 262.2 |  |  |  | 262.2 | 247.5 | 248.4 | 234.4 | 249.0 | 279.5 | 285.9 | top |  |
| 2 | Chestguard of Glory (280908) | 226.7 |  |  | 10.8 | 237.5 | 229.5 | 219.6 | 207.0 | 220.0 | 247.4 | 261.3 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 3 | Chestguard of Heroism (226872) | 198.9 |  |  | 10.3 | 209.3 | 184.0 | 202.9 | 185.2 | 203.1 | 228.2 | 235.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Warplate of Burden (278452) | 185.6 |  |  |  | 185.6 | 161.0 | 201.0 | 172.9 | 182.5 | 217.9 | 228.2 | top |  |
| 5 | Breastplate of the Chromatic Flight (12895) | 198.9 |  |  |  | 198.9 | 171.1 | 194.9 | 175.8 | 191.3 | 219.3 | 226.0 | top, guide |  |
| 6 | Breastplate of Heroism (226862) | 187.0 |  |  | 10.3 | 197.3 | 183.6 | 185.8 | 172.7 | 177.7 | 207.6 | 219.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Breastplate of Glory (280902) | 187.3 |  |  | 8.1 | 195.4 | 189.6 | 164.1 | 156.3 | 165.2 | 200.5 | 218.4 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 8 | Ironoak Breastplate (278207) | 197.7 |  |  |  | 197.7 | 177.6 | 181.2 | 167.9 | 185.2 | 207.4 | 213.0 | top |  |
| 9 | Dynastic Breastplate (279486) | 173.9 |  |  |  | 173.9 | 176.3 | 163.6 | 147.3 | 151.0 | 184.2 | 201.1 | top |  |
| 10 | Convergence Plate (278500) | 178.5 |  |  |  | 178.5 | 149.6 | 162.2 | 147.1 | 159.3 | 191.2 | 196.5 | top |  |
| 11 | Ornate Adamantium Breastplate (15413) | 178.4 |  |  |  | 178.4 | 162.8 | 166.6 | 153.9 | 166.7 | 187.4 | 192.7 | top, guide |  |
| 12 | Cuirass of the Broken Oath (278275) | 145.2 |  |  |  | 145.2 | 108.8 | 159.0 | 127.6 | 145.3 | 183.1 | 192.7 | top |  |
| 13 | Breastplate of Valor (16730) | 161.4 |  |  | 9.4 | 170.7 | 145.1 | 164.9 | 149.6 | 156.6 | 183.4 | 187.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Kromcrush's Chestplate (18503) | 170.3 |  |  |  | 170.3 | 158.5 | 161.2 | 149.4 | 161.2 | 179.4 | 184.9 | top |  |
| 15 | Warrior's Embrace (10845) | 163.4 |  |  |  | 163.4 | 145.0 | 156.7 | 142.8 | 169.3 | 174.4 | 183.2 | top |  |
| 16 | Deathbone Chestplate (14624) | 151.6 |  |  | 10.9 | 162.5 | 153.9 | 153.4 | 142.8 | 161.8 | 173.4 | 179.4 | top |  |
| 17 | Enchanted Thorium Breastplate (12618) | 165.2 |  |  |  | 165.2 | 150.2 | 153.1 | 141.9 | 155.1 | 173.4 | 178.3 | top, guide |  |
| 18 | Onyxia Scale Breastplate (15141) | 141.8 |  |  |  | 141.8 | 117.9 | 148.5 | 125.7 | 136.4 | 166.5 | 174.0 | top |  |
| 19 | Hyperion Armor of the Monkey (10384, suffix 638) | 148.0 |  |  |  | 148.0 | 116.2 | 148.3 | 129.6 | 138.3 | 167.2 | 171.6 | top |  |
| 20 | Exalted Harness of the Monkey (14975, suffix 638) | 148.0 |  |  |  | 148.0 | 116.2 | 148.3 | 129.6 | 138.3 | 167.2 | 171.6 | top |  |
| 21 | Dreambound Husk (278429) | 142.4 |  |  |  | 142.4 | 129.8 | 142.9 | 131.0 | 152.4 | 162.3 | 169.3 | top |  |
| 22 | General's Ceremonial Plate (12970) | 161.1 |  |  |  | 161.1 | 136.9 | 146.1 | 133.5 | 137.6 | 165.2 | 167.8 | top |  |
| 24 | Carapace of Anub'shiah (11678) | 148.3 |  |  |  | 148.3 | 121.8 | 144.1 | 130.5 | 136.0 | 161.1 | 165.1 | top |  |
| 25 | Savage Gladiator Chain (11726) | 122.8 |  |  | 6.3 | 129.1 | 107.3 | 138.2 | 114.4 | 127.7 | 156.5 | 165.0 | guide |  |
| 26 | Enriched Thorium Breastplate (250595) | 152.5 |  |  |  | 152.5 | 137.3 | 140.5 | 129.4 | 142.0 | 159.7 | 164.7 | top |  |
| 31 | Skul's Cold Embrace (13394) | 150.6 |  |  |  | 150.6 | 138.1 | 141.2 | 131.1 | 140.2 | 157.6 | 161.9 | top |  |
| 34 | Lightforge Breastplate (16726) | 139.5 |  |  | 4.1 | 143.6 | 126.8 | 136.1 | 122.5 | 127.2 | 151.7 | 156.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Beaststalker's Tunic (16674) | 119.7 |  |  | 6.5 | 126.2 | 98.7 | 130.5 | 114.0 | 123.7 | 146.4 | 150.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Dawn Armor (252483) | 96.6 |  |  |  | 96.6 | 79.5 | 114.9 | 91.4 | 103.6 | 131.7 | 146.8 | guide |  |
| 47 | Burnished Pridescales (280073) | 137.7 |  |  |  | 137.7 | 138.3 | 122.5 | 117.3 | 115.8 | 136.2 | 145.7 | top, guide |  |
| 49 | Imperial Plate Chest (12422) | 123.9 |  |  | 12.8 | 136.7 | 123.4 | 128.4 | 119.8 | 122.2 | 140.4 | 143.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 69 | Shadowcraft Tunic (16721) | 95.3 |  |  | 6.5 | 101.8 | 85.3 | 105.1 | 92.2 | 100.6 | 120.6 | 130.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Defias Enforcer's Chest (287020) | 88.7 |  |  |  | 88.7 | 66.4 | 96.9 | 83.0 | 92.8 | 109.1 | 113.2 | unvalued: set not in the sim |  |
| 141 | Vest of Elements (16666) | 76.4 |  |  | 4.1 | 80.4 | 69.2 | 75.1 | 68.3 | 70.4 | 81.6 | 84.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Stormshroud Armor (15056) | 50.7 |  |  | 3.4 | 54.1 | 49.7 | 63.8 | 46.2 | 62.7 | 71.1 | 80.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 160 | Dragonscale Breastplate (8367) | 71.8 |  |  |  | 71.8 | 57.9 | 68.1 | 64.3 | 59.9 | 73.3 | 74.1 | unvalued: unmodelled use |  |
| 201 | Wildheart Vest (16706) | 46.9 |  |  | 7.1 | 54.0 | 46.3 | 48.6 | 45.2 | 47.4 | 55.0 | 55.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 210 | Dreadmist Robe (16700) | 48.1 |  |  | 4.1 | 52.2 | 40.4 | 46.0 | 41.8 | 46.7 | 52.9 | 53.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 242 | Devout Robe (16690) | 35.2 |  |  | 4.1 | 39.3 | 33.0 | 34.4 | 32.1 | 34.5 | 39.9 | 40.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 250 | Magister's Robes (16688) | 28.8 |  |  | 4.1 | 32.9 | 28.5 | 29.5 | 27.5 | 29.0 | 33.2 | 34.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 291 | Twilight Cultist Robe (20407) | 10.6 |  |  |  | 10.6 | 9.4 | 10.1 | 9.2 | 9.0 | 10.9 | 11.1 | unvalued: set not in the sim |  |

## wrist (37 of 1549 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Vambraces of Bound Spirit (278445) | 114.2 |  |  |  | 114.2 | 103.6 | 105.5 | 95.4 | 116.7 | 122.2 | 125.3 | top |  |
| 2 | Bracers of Borrowed Power (280211) | 98.6 |  |  |  | 98.6 | 83.4 | 98.3 | 88.3 | 93.2 | 108.9 | 112.1 | top |  |
| 3 | Kindred Bands (278499) | 88.2 |  |  |  | 88.2 | 80.0 | 86.5 | 77.6 | 82.6 | 100.1 | 110.0 | top | yes |
| 4 | Dream Prison Shackles (278507) | 100.0 |  |  |  | 100.0 | 104.0 | 86.3 | 83.4 | 87.8 | 99.0 | 108.5 | top, current |  |
| 5 | Berserker Bracers (19578) | 93.5 |  |  |  | 93.5 | 80.3 | 93.2 | 84.2 | 88.8 | 102.9 | 106.0 | top |  |
| 6 | Wristguards of Heroism (226865) | 86.7 |  |  | 10.3 | 97.0 | 86.0 | 91.9 | 85.1 | 91.9 | 103.1 | 105.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Bearclaw Bracers (278322) | 87.4 |  |  |  | 87.4 | 78.0 | 87.0 | 74.3 | 80.4 | 98.4 | 103.3 | top |  |
| 8 | Bracers of Heroism (226863) | 82.8 |  |  | 10.3 | 93.1 | 80.4 | 89.9 | 82.5 | 86.6 | 99.6 | 101.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Nightwarden Bindings (278977) | 73.2 |  |  |  | 73.2 | 74.9 | 69.4 | 64.2 | 67.4 | 81.9 | 94.7 | top |  |
| 10 | Bracers of Royal Authority (278549) | 88.4 |  |  |  | 88.4 | 89.5 | 80.9 | 77.8 | 77.8 | 88.6 | 94.2 | top |  |
| 11 | Bracers of Valor (16735) | 75.4 |  |  | 9.4 | 84.8 | 74.6 | 80.5 | 74.3 | 79.8 | 90.1 | 92.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Vigorsteel Vambraces (13951) | 81.9 |  |  |  | 81.9 | 69.7 | 76.2 | 68.9 | 73.1 | 87.9 | 91.8 | top |  |
| 13 | Berserker Bracers (19580) | 80.0 |  |  |  | 80.0 | 68.9 | 80.1 | 72.4 | 76.3 | 88.2 | 90.9 | top |  |
| 14 | Scarlet Forgemaster's Bindings (284091) | 76.9 |  |  |  | 76.9 | 59.4 | 77.4 | 67.4 | 72.6 | 87.7 | 90.1 | top |  |
| 15 | Forest Stalker's Bracers (19587) | 66.3 |  |  |  | 66.3 | 48.3 | 74.1 | 62.9 | 71.1 | 83.7 | 87.0 | top |  |
| 16 | Black Steel Bindings (22205) | 73.5 |  |  |  | 73.5 | 61.3 | 72.9 | 65.3 | 69.3 | 81.3 | 83.6 | top, guide |  |
| 17 | Deepwell Armguards (278657) | 77.7 |  |  |  | 77.7 | 54.9 | 71.7 | 68.0 | 74.3 | 77.7 | 83.1 | top |  |
| 18 | Fel Hardened Bracers (18754) | 76.8 |  |  |  | 76.8 | 70.5 | 71.7 | 66.9 | 72.0 | 80.4 | 82.6 | top |  |
| 19 | Stillwind's Bindings (278502) | 64.8 |  |  |  | 64.8 | 61.8 | 61.8 | 56.4 | 60.1 | 72.8 | 81.8 | top |  |
| 20 | Emberplate Armguards of the Monkey (11767, suffix 611) | 69.5 |  |  |  | 69.5 | 54.0 | 70.0 | 60.8 | 65.7 | 79.4 | 81.6 | top |  |
| 21 | Sentinel's Wristguards (250582) | 73.3 |  |  |  | 73.3 | 69.6 | 68.5 | 64.1 | 74.1 | 78.6 | 81.5 | top |  |
| 22 | Beaststalker's Bindings (16681) | 58.4 |  |  | 6.5 | 64.9 | 47.7 | 69.6 | 59.6 | 66.0 | 78.5 | 81.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Lightforge Bracers (16722) | 68.4 |  |  | 4.1 | 72.5 | 61.6 | 70.7 | 64.0 | 67.3 | 78.5 | 80.4 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Warder's Wristguards (250583) | 68.5 |  |  |  | 68.5 | 64.4 | 63.5 | 59.1 | 68.9 | 73.3 | 76.3 | top |  |
| 32 | Gargantuan Wristguards (280010) | 72.3 |  |  |  | 72.3 | 76.0 | 61.4 | 60.5 | 59.5 | 69.6 | 75.6 | top, guide |  |
| 33 | Spike Crested Bracers (280061) | 69.6 |  |  |  | 69.6 | 75.4 | 58.4 | 58.3 | 56.7 | 66.2 | 73.0 | top, guide |  |
| 34 | Vambraces of the Sadist (13400) | 60.4 |  |  |  | 60.4 | 53.9 | 62.3 | 51.1 | 55.7 | 70.5 | 74.8 | guide |  |
| 40 | Gordok Bracers of Power (18533) | 66.9 |  |  |  | 66.9 | 61.8 | 63.7 | 59.5 | 60.6 | 69.1 | 70.9 | top |  |
| 43 | Imperial Plate Bracers (12425) | 52.8 |  |  | 12.8 | 65.6 | 60.1 | 62.0 | 58.5 | 59.8 | 67.2 | 68.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 44 | Shadowcraft Bracers (16710) | 46.1 |  |  | 6.5 | 52.6 | 37.0 | 58.1 | 49.1 | 55.5 | 65.9 | 68.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Battleborn Armbraces (12936) | 50.3 |  |  |  | 50.3 | 60.7 | 47.7 | 41.3 | 40.5 | 54.4 | 64.9 | guide |  |
| 62 | Slashclaw Bracers (13211) | 52.9 |  |  |  | 52.9 | 56.9 | 46.6 | 44.7 | 44.7 | 54.2 | 62.3 | guide |  |
| 131 | Bindings of Elements (16671) | 35.3 |  |  | 4.1 | 39.4 | 38.9 | 34.1 | 32.9 | 32.8 | 38.4 | 41.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Dreadmist Bracers (16703) | 22.4 |  |  | 4.1 | 26.5 | 22.2 | 22.9 | 21.6 | 23.5 | 26.8 | 27.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Wildheart Bracers (16714) | 14.6 |  |  | 7.1 | 21.7 | 21.4 | 21.6 | 20.7 | 20.6 | 22.2 | 22.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Devout Bracers (16697) | 17.2 |  |  | 4.1 | 21.3 | 18.1 | 18.7 | 17.6 | 19.0 | 21.5 | 21.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Magister's Bindings (16683) | 16.1 |  |  | 4.1 | 20.2 | 15.7 | 18.7 | 17.0 | 18.7 | 20.4 | 20.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (41 of 1914 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Handguards of Glory (280905) | 156.2 |  |  | 10.8 | 166.9 | 150.5 | 161.0 | 148.5 | 164.5 | 181.1 | 186.5 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 2 | Gauntlets of Glory (280899) | 134.1 |  |  | 8.1 | 142.2 | 108.8 | 137.6 | 120.5 | 136.4 | 164.7 | 170.0 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Handguards of Glory (273949) | 133.8 |  |  | 10.8 | 144.6 | 130.1 | 139.3 | 128.6 | 141.8 | 156.4 | 161.0 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 4 | Handguards of Heroism (226870) | 132.1 |  |  | 10.3 | 142.4 | 129.9 | 132.6 | 124.1 | 142.5 | 147.1 | 153.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Raider Gauntlets (272095) | 131.4 |  |  |  | 131.4 | 113.2 | 131.1 | 118.5 | 124.8 | 144.5 | 148.8 | top |  |
| 6 | Gauntlets of Glory (273945) | 116.1 |  |  | 8.1 | 124.2 | 94.9 | 120.0 | 105.1 | 119.3 | 144.0 | 148.7 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 7 | Heavy Thorium Gauntlets (279264) | 132.2 |  |  |  | 132.2 | 127.5 | 126.0 | 118.1 | 132.5 | 141.2 | 146.5 | top, guide |  |
| 8 | Suffocating Gauntlets (278418) | 129.1 |  |  |  | 129.1 | 125.3 | 136.6 | 118.6 | 133.0 | 139.0 | 144.8 | top |  |
| 9 | Great-Horn Gauntlets (278537) | 125.4 |  |  |  | 125.4 | 130.8 | 116.9 | 106.9 | 108.9 | 131.4 | 144.5 | top |  |
| 10 | Chillhowl's Dominion (279493) | 128.0 |  |  |  | 128.0 | 120.8 | 122.1 | 114.0 | 121.7 | 134.5 | 138.8 | top |  |
| 11 | Stronghold Gauntlets (12639) | 115.8 |  |  |  | 115.8 | 101.2 | 112.1 | 93.2 | 116.7 | 131.0 | 136.2 | top, guide |  |
| 12 | Huntmaster's Gauntlets (278277) | 116.8 |  |  |  | 116.8 | 97.2 | 105.5 | 95.5 | 106.2 | 126.8 | 131.5 | top |  |
| 13 | Raider Gauntlets (272096) | 111.7 |  |  |  | 111.7 | 96.0 | 112.0 | 101.1 | 106.4 | 123.3 | 127.1 | top |  |
| 14 | Raider Gloves (272099) | 96.4 |  |  |  | 96.4 | 68.7 | 106.0 | 89.7 | 102.0 | 120.9 | 125.5 | top |  |
| 15 | Gloves of Stolen Divinity (280209) | 89.2 |  |  |  | 89.2 | 66.7 | 103.0 | 82.2 | 95.7 | 117.8 | 124.9 | top |  |
| 16 | Gauntlets of Heroism (226861) | 97.0 |  |  | 10.3 | 107.3 | 98.0 | 107.1 | 93.9 | 99.7 | 118.7 | 123.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 17 | Mourning Handguards (279257) | 100.7 |  |  |  | 100.7 | 73.1 | 104.5 | 89.3 | 99.6 | 120.2 | 123.8 | top |  |
| 18 | Longwatch Handguards (278205) | 82.2 |  |  |  | 82.2 | 57.2 | 101.5 | 77.8 | 89.8 | 114.6 | 121.9 | top |  |
| 19 | Force Imbued Gauntlets (18383) | 104.8 | 8.1 |  |  | 112.9 | 103.1 | 105.3 | 97.6 | 106.4 | 118.5 | 121.6 | top |  |
| 20 | Deathbone Gauntlets (14622) | 100.2 |  |  | 10.9 | 111.2 | 103.9 | 104.1 | 97.2 | 109.2 | 117.8 | 121.5 | top |  |
| 21 | Boneclenched Gauntlets (14525) | 110.8 |  |  |  | 110.8 | 103.7 | 104.2 | 97.3 | 106.9 | 117.0 | 120.8 | top |  |
| 22 | Sentinel's Gloves (250552) | 108.9 |  |  |  | 108.9 | 102.9 | 101.8 | 95.1 | 109.0 | 116.4 | 120.7 | top |  |
| 24 | Gauntlets of Valor (16737) | 99.1 |  |  | 9.4 | 108.5 | 100.1 | 105.4 | 97.9 | 104.4 | 115.6 | 119.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Stonegrip Gauntlets (13072) | 107.6 |  |  |  | 107.6 | 101.5 | 101.0 | 94.2 | 106.5 | 114.7 | 118.8 | top |  |
| 28 | Octofinger Gauntlets (280086) | 108.3 |  |  |  | 108.3 | 105.9 | 93.9 | 89.7 | 99.2 | 105.6 | 115.1 | top, guide |  |
| 35 | Reiver Claws (13162) | 93.1 |  |  |  | 93.1 | 82.4 | 92.1 | 78.7 | 84.5 | 104.1 | 109.0 | guide |  |
| 36 | Gloves of Bitter Service (278464) | 91.3 |  |  |  | 91.3 | 99.4 | 75.7 | 74.9 | 90.7 | 96.8 | 108.9 | top |  |
| 53 | Voone's Vice Grips (13963) | 83.1 |  |  |  | 83.1 | 88.6 | 71.2 | 69.0 | 69.4 | 83.9 | 95.8 | guide |  |
| 58 | Imperial Plate Gauntlets (250589) | 78.1 |  |  | 12.8 | 90.9 | 82.4 | 85.4 | 80.1 | 82.0 | 93.2 | 94.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 65 | Beaststalker's Gloves (16676) | 69.9 |  |  | 6.5 | 76.4 | 58.1 | 79.3 | 68.8 | 75.1 | 89.5 | 92.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Savage Gladiator Grips (11730) | 72.2 |  |  | 6.3 | 78.5 | 63.2 | 77.6 | 69.3 | 74.9 | 87.7 | 89.9 | set partner |  |
| 71 | Lightforge Gauntlets (16724) | 81.2 |  |  | 4.1 | 85.3 | 77.6 | 80.7 | 75.0 | 76.2 | 87.8 | 89.7 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Shadowcraft Gloves (16712) | 62.5 |  |  | 6.5 | 69.0 | 53.5 | 73.1 | 64.0 | 70.8 | 82.1 | 84.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Gauntlets of Elements (16672) | 44.8 |  |  | 4.1 | 48.8 | 57.4 | 40.1 | 40.8 | 37.9 | 44.8 | 51.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Dreadmist Wraps (16705) | 37.7 |  |  | 4.1 | 41.7 | 50.3 | 30.1 | 32.4 | 31.6 | 36.9 | 43.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Edgemaster's Handguards (14551) | 26.9 |  | 8.4 |  | 35.3 | 23.9 | 30.1 | 25.5 | 32.6 | 42.1 | 43.8 | guide |  |
| 183 | Stormshroud Gloves (21278) | 25.9 |  |  | 3.4 | 29.3 | 42.3 | 27.7 | 23.4 | 23.2 | 32.6 | 42.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 206 | Gloves of Holy Might (867) | 18.2 |  |  |  | 18.2 | 17.2 | 23.6 | 15.7 | 19.1 | 27.0 | 30.2 | guide |  |
| 213 | Magister's Gloves (16684) | 21.5 |  |  | 4.1 | 25.6 | 21.9 | 22.7 | 21.2 | 22.7 | 25.9 | 26.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 216 | Devout Gloves (16692) | 21.3 |  |  | 4.1 | 25.4 | 21.6 | 22.4 | 21.0 | 22.5 | 25.7 | 26.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Wildheart Gloves (16717) | 14.8 |  |  | 7.1 | 21.9 | 20.5 | 21.4 | 20.1 | 19.7 | 22.2 | 22.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (38 of 1785 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Belt of Fallen Kingdoms (278513) | 142.4 |  |  |  | 142.4 | 131.8 | 132.7 | 120.5 | 148.6 | 153.3 | 157.7 | top, current | yes |
| 2 | Cord of Ancient Burden (278497) | 117.2 |  |  |  | 117.2 | 95.1 | 126.1 | 109.5 | 133.7 | 146.3 | 153.3 | top |  |
| 3 | Valiant's Waistguard (272403) | 123.4 |  |  |  | 123.4 | 96.2 | 131.4 | 113.7 | 123.5 | 146.4 | 151.5 | top, guide |  |
| 4 | Waistguard of Heroism (226866) | 118.1 |  |  | 10.3 | 128.4 | 116.1 | 123.5 | 114.1 | 126.1 | 138.7 | 142.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Shattering Star Girdle (278303) | 119.5 |  |  |  | 119.5 | 112.8 | 112.2 | 99.8 | 105.9 | 128.4 | 137.1 | top |  |
| 6 | Belt of Heroism (226864) | 106.1 |  |  | 10.3 | 116.4 | 99.1 | 115.7 | 104.7 | 110.4 | 127.6 | 131.0 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Handcrafted Mastersmith Girdle (13502) | 114.7 |  |  |  | 114.7 | 96.4 | 114.3 | 102.0 | 106.4 | 126.2 | 129.6 | top, guide |  |
| 8 | Belt of Valor (16736) | 104.4 |  |  | 9.4 | 113.8 | 102.7 | 112.3 | 103.1 | 113.5 | 125.0 | 129.1 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Rootbound Girdle (278240) | 116.2 |  |  |  | 116.2 | 119.7 | 100.1 | 96.7 | 102.4 | 115.3 | 125.9 | top |  |
| 10 | Lover's Guile (278965) | 98.5 |  |  |  | 98.5 | 92.9 | 96.3 | 87.9 | 94.3 | 111.4 | 123.2 | top |  |
| 11 | Blackmaw Chain Belt (280067) | 99.0 |  |  |  | 99.0 | 75.7 | 101.7 | 88.3 | 106.0 | 114.2 | 120.1 | top |  |
| 12 | Belt of Endless Marches (278256) | 91.1 |  |  |  | 91.1 | 63.1 | 101.8 | 84.7 | 94.9 | 115.2 | 119.5 | top |  |
| 13 | Primeval Beast Girdle (278393) | 109.3 |  |  |  | 109.3 | 98.8 | 100.5 | 92.8 | 103.6 | 115.3 | 118.7 | top |  |
| 14 | Frost Giant Belt (279517) | 100.3 |  |  |  | 100.3 | 92.6 | 101.4 | 88.1 | 93.3 | 112.0 | 117.6 | top |  |
| 15 | Waistguard of the Inexorable (278944) | 109.4 |  |  |  | 109.4 | 97.9 | 101.9 | 94.6 | 97.4 | 112.7 | 115.2 | top |  |
| 16 | Deathbone Girdle (14620) | 94.3 |  |  | 10.9 | 105.2 | 97.7 | 98.0 | 91.6 | 103.0 | 111.3 | 114.6 | top |  |
| 17 | Sentinel's Waistguard (250572) | 101.8 |  |  |  | 101.8 | 97.3 | 95.9 | 89.9 | 102.5 | 108.9 | 113.0 | top, guide |  |
| 18 | Girdle of the Drowned (278424) | 105.1 |  |  |  | 105.1 | 110.5 | 92.2 | 89.8 | 88.4 | 102.2 | 111.8 | top |  |
| 19 | Officer's Waistguard (250571) | 95.8 |  |  |  | 95.8 | 79.5 | 95.7 | 85.5 | 91.1 | 106.7 | 109.8 | top, guide |  |
| 20 | Brigam Girdle (13142) | 102.5 |  |  |  | 102.5 | 106.1 | 88.1 | 86.0 | 85.6 | 99.8 | 108.5 | top, guide |  |
| 21 | Stonewall Girdle (11703) | 101.2 |  |  |  | 101.2 | 91.5 | 94.6 | 87.2 | 92.6 | 105.7 | 108.4 | top |  |
| 22 | Defiler's Plate Girdle (20204) | 86.0 |  |  | 4.9 | 90.8 | 83.3 | 92.1 | 79.5 | 84.5 | 101.9 | 107.0 | set partner |  |
| 23 | Hyperion Girdle of the Monkey (10387, suffix 621) | 89.9 |  |  |  | 89.9 | 68.7 | 91.2 | 79.0 | 85.6 | 103.5 | 106.3 | top |  |
| 25 | Warbelt of the Wildlord (279497) | 98.7 |  |  |  | 98.7 | 102.8 | 87.1 | 85.3 | 86.1 | 97.1 | 105.2 | top |  |
| 29 | Warder's Waistguard (250573) | 91.5 |  |  |  | 91.5 | 86.0 | 85.1 | 79.0 | 91.2 | 97.5 | 101.7 | top |  |
| 36 | Omokk's Girth Restrainer (13959) | 79.3 |  |  |  | 79.3 | 72.1 | 80.8 | 68.5 | 73.3 | 90.1 | 95.0 | guide |  |
| 61 | Imperial Plate Belt (12424) | 68.9 |  |  | 12.8 | 81.7 | 74.5 | 76.9 | 72.4 | 74.2 | 83.8 | 85.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 63 | Lightforge Belt (16723) | 76.1 |  |  | 4.1 | 80.2 | 80.4 | 72.4 | 69.3 | 68.7 | 79.5 | 84.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Girdle of Extracted Answers (276742) | 79.7 |  |  |  | 79.7 | 70.3 | 73.3 | 68.0 | 70.6 | 82.0 | 83.7 | guide |  |
| 68 | Shadowcraft Belt (16713) | 60.8 |  |  | 6.5 | 67.3 | 52.0 | 71.5 | 62.5 | 69.4 | 80.4 | 83.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Defiler's Chain Girdle (20150) | 61.0 |  |  | 4.9 | 65.8 | 59.9 | 67.2 | 57.2 | 62.7 | 75.6 | 79.0 | set partner |  |
| 80 | Beaststalker's Belt (16680) | 60.3 |  |  | 6.5 | 66.8 | 54.7 | 69.6 | 61.7 | 66.0 | 76.7 | 79.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Defiler's Leather Girdle (20190) | 49.1 |  |  | 4.9 | 53.9 | 49.9 | 56.6 | 47.5 | 52.5 | 63.4 | 66.7 | set partner |  |
| 150 | Cord of Elements (16673) | 46.0 |  |  | 4.1 | 50.1 | 44.3 | 48.2 | 44.4 | 46.0 | 51.4 | 52.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Wildheart Belt (16716) | 28.6 |  |  | 7.1 | 35.7 | 30.9 | 32.1 | 30.1 | 31.8 | 36.3 | 36.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Dreadmist Belt (16702) | 24.8 |  |  | 4.1 | 28.9 | 23.8 | 25.8 | 23.8 | 26.0 | 29.1 | 30.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 206 | Magister's Belt (16685) | 17.8 |  |  | 4.1 | 21.8 | 18.3 | 20.1 | 18.5 | 19.9 | 22.0 | 22.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 214 | Devout Belt (16696) | 13.6 |  |  | 4.1 | 17.6 | 15.5 | 16.1 | 15.1 | 15.8 | 17.8 | 18.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (41 of 2136 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talusguard Legplates (278920) | 223.5 |  |  |  | 223.5 | 219.1 | 222.9 | 207.0 | 220.9 | 241.2 | 248.0 | top |  |
| 2 | Legguards of Glory (280907) | 211.0 |  |  | 10.8 | 221.8 | 208.1 | 209.9 | 192.8 | 227.2 | 237.2 | 243.9 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 3 | Legplates of Glory (280901) | 206.0 |  |  | 8.1 | 214.1 | 197.8 | 204.0 | 188.7 | 194.5 | 227.6 | 240.5 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 4 | Mortal King Legguards (278486) | 181.7 |  |  |  | 181.7 | 143.2 | 181.9 | 153.7 | 175.2 | 216.4 | 226.5 | top |  |
| 5 | Legguards of Heroism (226868) | 196.0 |  |  | 10.3 | 206.3 | 194.3 | 195.3 | 184.8 | 195.8 | 218.8 | 223.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Azerothium Legplates (279265) | 186.1 |  |  |  | 186.1 | 154.3 | 184.2 | 164.8 | 175.4 | 206.1 | 211.8 | top, guide |  |
| 7 | Legguards of Glory (273948) | 178.2 |  |  | 10.8 | 189.0 | 177.4 | 179.0 | 164.3 | 194.4 | 202.2 | 207.8 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 8 | Legplates of Valor (16732) | 175.5 |  |  | 9.4 | 184.9 | 166.1 | 183.7 | 169.6 | 175.5 | 202.3 | 206.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Legplates of Glory (273944) | 174.8 |  |  | 8.1 | 182.9 | 168.2 | 174.8 | 161.6 | 166.8 | 195.0 | 205.7 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 10 | Cloudkeeper Legplates (14554) | 169.7 |  |  |  | 169.7 | 139.2 | 171.3 | 151.9 | 161.7 | 190.9 | 196.5 | top |  |
| 11 | Outrider's Chain Leggings (22673) | 143.5 |  |  |  | 143.5 | 119.2 | 154.5 | 128.4 | 142.6 | 178.0 | 193.5 | top |  |
| 12 | Outrider's Plate Legguards (22651) | 171.4 |  |  |  | 171.4 | 168.9 | 158.9 | 145.5 | 150.1 | 179.2 | 192.5 | top |  |
| 13 | Warmaster Legguards (12935) | 172.9 |  |  |  | 172.9 | 155.1 | 161.9 | 148.7 | 177.5 | 177.5 | 186.2 | top |  |
| 14 | Legguards of the Last Stand (278267) | 168.9 |  |  |  | 168.9 | 155.3 | 163.3 | 146.4 | 162.8 | 178.3 | 185.1 | top |  |
| 15 | Legplates of Heroism (226859) | 152.3 |  |  | 10.3 | 162.6 | 141.5 | 162.0 | 147.2 | 153.4 | 177.1 | 181.9 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Legplates of Predatory Instinct (278411) | 168.3 |  |  |  | 168.3 | 174.6 | 148.0 | 143.5 | 141.5 | 164.5 | 178.7 | top |  |
| 17 | Wraithplate Leggings (18690) | 162.8 |  |  |  | 162.8 | 142.7 | 150.5 | 133.9 | 156.8 | 171.8 | 175.0 | top |  |
| 18 | Legplates of Vigilance (22328) | 157.3 |  |  |  | 157.3 | 160.9 | 139.6 | 133.6 | 148.5 | 161.8 | 173.8 | top, guide |  |
| 19 | Legguards of the Chromatic Defier (12903) | 137.0 |  |  |  | 137.0 | 100.5 | 147.9 | 127.3 | 138.1 | 165.7 | 171.3 | top |  |
| 20 | Outrider's Leather Pants (22740) | 126.5 |  |  |  | 126.5 | 90.1 | 137.1 | 110.8 | 129.0 | 160.4 | 168.1 | top |  |
| 22 | Direwing Legguards (13075) | 144.5 |  |  |  | 144.5 | 119.5 | 144.6 | 128.6 | 135.9 | 160.8 | 165.3 | top |  |
| 24 | Deathbone Legguards (14623) | 138.9 |  |  | 10.9 | 149.8 | 139.0 | 139.7 | 130.1 | 146.0 | 158.7 | 163.5 | top |  |
| 26 | Enchanted Thorium Leggings (12619) | 150.4 |  |  |  | 150.4 | 139.2 | 141.0 | 131.3 | 142.8 | 158.1 | 162.9 | top |  |
| 27 | Reinforced Muck Protectors (279902) | 149.1 |  |  |  | 149.1 | 137.4 | 139.2 | 129.6 | 141.3 | 156.7 | 161.3 | top |  |
| 31 | Legplates of Reinforced Crystal (280024) | 135.8 |  |  |  | 135.8 | 120.4 | 131.7 | 115.5 | 122.5 | 148.1 | 154.0 | guide |  |
| 34 | Lightforge Legplates (16728) | 133.3 |  |  | 4.1 | 137.4 | 118.8 | 135.4 | 122.7 | 127.6 | 148.7 | 152.7 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Titanic Leggings (22385) | 128.4 |  |  |  | 128.4 | 152.6 | 118.9 | 112.6 | 108.2 | 129.9 | 149.5 | top, guide |  |
| 43 | Savage Gladiator Leggings (11728) | 113.4 |  |  | 6.3 | 119.7 | 94.9 | 122.0 | 107.6 | 117.3 | 137.4 | 141.4 | set partner |  |
| 47 | Beaststalker's Pants (16678) | 101.2 |  |  | 6.5 | 107.8 | 81.0 | 118.5 | 101.2 | 110.6 | 131.6 | 136.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Imperial Plate Leggings (12429) | 116.9 |  |  | 12.8 | 129.7 | 117.0 | 121.5 | 113.6 | 116.4 | 133.2 | 135.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 52 | Handcrafted Mastersmith Leggings (13498) | 117.9 |  |  |  | 117.9 | 99.5 | 107.9 | 97.9 | 107.1 | 127.8 | 131.9 | guide |  |
| 60 | Krol'dok Warplate Legplates (287013) | 116.0 |  |  |  | 116.0 | 106.4 | 107.5 | 99.8 | 111.0 | 122.5 | 126.2 | unvalued: set not in the sim |  |
| 77 | Shadowcraft Pants (16709) | 85.2 |  |  | 6.5 | 91.8 | 64.2 | 99.8 | 84.3 | 95.4 | 114.0 | 117.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Blademaster Leggings (12963) | 86.9 |  |  |  | 86.9 | 96.1 | 82.6 | 75.5 | 95.2 | 89.8 | 105.7 | guide |  |
| 144 | Defias Enforcer's Legguards (276746) | 59.9 |  |  |  | 59.9 | 57.4 | 63.3 | 55.8 | 58.9 | 72.2 | 81.9 | unvalued: set not in the sim |  |
| 158 | Stormshroud Pants (15057) | 47.3 |  |  | 3.4 | 50.7 | 46.6 | 60.5 | 43.2 | 59.8 | 67.6 | 77.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 173 | Wildheart Kilt (16719) | 56.3 |  |  | 7.1 | 63.4 | 57.3 | 58.5 | 55.3 | 58.0 | 64.9 | 66.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Kilt of Elements (16668) | 57.7 |  |  | 4.1 | 61.7 | 53.3 | 58.6 | 53.1 | 54.2 | 62.7 | 64.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Magister's Leggings (16687) | 39.1 |  |  | 4.1 | 43.1 | 50.7 | 32.5 | 34.2 | 33.4 | 38.8 | 45.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 211 | Dreadmist Leggings (16699) | 37.3 |  |  | 4.1 | 41.4 | 34.7 | 36.0 | 33.6 | 36.5 | 41.9 | 42.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 226 | Devout Skirt (16694) | 31.8 |  |  | 4.1 | 35.9 | 30.2 | 31.4 | 29.3 | 31.6 | 36.3 | 37.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (43 of 1790 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sabatons of Glory (280906) | 150.1 |  |  | 10.8 | 160.8 | 142.3 | 147.5 | 136.2 | 155.8 | 174.0 | 179.5 | top, current: Battleplate of Glory: 3 piece bonus not modelled | yes |
| 2 | Monolith Sabatons (278439) | 150.5 |  |  |  | 150.5 | 154.4 | 136.6 | 134.2 | 139.9 | 153.0 | 164.8 | top |  |
| 3 | Greaves of Glory (280900) | 129.7 |  |  | 8.1 | 137.8 | 125.1 | 136.0 | 120.5 | 126.2 | 150.1 | 155.9 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Sabatons of Glory (273951) | 128.5 |  |  | 10.8 | 139.3 | 122.9 | 127.7 | 117.9 | 134.3 | 150.5 | 155.1 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 5 | Rootbreaker Boots (278214) | 134.4 |  |  |  | 134.4 | 111.7 | 135.3 | 120.7 | 126.9 | 149.6 | 153.7 | top |  |
| 6 | Sabatons of Heroism (226871) | 132.3 |  |  | 10.3 | 142.6 | 138.1 | 126.8 | 121.3 | 126.4 | 143.5 | 151.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Battleboots of Heroism (226857) | 125.3 |  |  | 10.3 | 135.6 | 137.6 | 120.2 | 116.7 | 116.6 | 133.7 | 142.9 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Pulsewalker Boots (278919) | 101.5 |  |  |  | 101.5 | 73.6 | 114.8 | 91.3 | 104.7 | 131.8 | 138.9 | top |  |
| 9 | Defiler's Plate Greaves (20208) | 114.9 |  |  | 4.9 | 119.8 | 100.5 | 120.3 | 107.7 | 113.4 | 132.9 | 136.6 | top |  |
| 10 | Greaves of Glory (273947) | 109.7 |  |  | 8.1 | 117.9 | 107.6 | 117.8 | 103.5 | 108.6 | 129.6 | 135.0 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 11 | Grimy Metal Boots (18521) | 126.3 |  |  |  | 126.3 | 115.3 | 120.4 | 111.4 | 121.7 | 129.2 | 134.7 | top, guide |  |
| 12 | Earthshaker Sabatons (278961) | 119.3 |  |  |  | 119.3 | 94.6 | 105.6 | 94.8 | 107.2 | 130.7 | 134.4 | top |  |
| 13 | Boots of Valor (16734) | 113.2 |  |  | 9.4 | 122.6 | 106.1 | 116.4 | 106.7 | 113.7 | 130.5 | 133.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Boots of Emerald Lightning (278444) | 107.7 |  |  |  | 107.7 | 98.9 | 106.0 | 95.2 | 100.0 | 121.5 | 133.4 | top |  |
| 15 | Ribsteel Footguards (13259) | 118.1 |  |  |  | 118.1 | 97.2 | 115.0 | 102.9 | 109.4 | 129.5 | 132.8 | top, guide |  |
| 16 | Shalehusk Boots (11787) | 122.8 |  |  |  | 122.8 | 107.9 | 114.4 | 105.0 | 120.5 | 124.5 | 130.6 | top |  |
| 17 | Stillwater Striders (278930) | 91.7 |  |  |  | 91.7 | 62.7 | 105.6 | 82.4 | 97.8 | 123.2 | 130.2 | top |  |
| 18 | Depleted Thorium Sabatons (279263) | 120.4 |  |  |  | 120.4 | 107.0 | 111.4 | 103.0 | 106.2 | 123.3 | 126.8 | top |  |
| 19 | Defiler's Lamellar Greaves (20181) | 108.0 |  |  |  | 108.0 | 90.4 | 110.0 | 97.7 | 102.5 | 121.0 | 124.7 | top |  |
| 20 | Foreststalker Treads (278480) | 88.8 |  |  |  | 88.8 | 62.5 | 98.8 | 77.9 | 92.2 | 116.1 | 122.5 | top |  |
| 21 | Sapphiron's Scale Boots (13070) | 108.7 |  |  |  | 108.7 | 91.4 | 107.1 | 96.2 | 101.4 | 119.1 | 122.4 | top, guide |  |
| 22 | Deathbone Sabatons (14621) | 100.6 |  |  | 10.9 | 111.5 | 104.8 | 105.2 | 98.1 | 109.4 | 118.2 | 121.9 | top |  |
| 26 | Direclaw Greaves (278459) | 100.1 |  |  |  | 100.1 | 95.0 | 104.2 | 90.3 | 92.9 | 111.9 | 117.8 | top |  |
| 29 | Ashleaf Treads (278409) | 105.9 |  |  |  | 105.9 | 116.3 | 88.9 | 89.1 | 98.6 | 105.4 | 116.8 | top |  |
| 30 | Sentinel's Sabatons (250562) | 104.2 |  |  |  | 104.2 | 98.7 | 98.3 | 91.8 | 103.0 | 111.0 | 114.9 | top |  |
| 32 | Broodweaver's Sabatons (279496) | 107.7 |  |  |  | 107.7 | 93.9 | 99.6 | 90.8 | 92.2 | 109.9 | 113.0 | top |  |
| 34 | Beaststalker's Boots (16675) | 82.5 |  |  | 6.5 | 89.1 | 65.4 | 96.1 | 81.9 | 90.3 | 108.1 | 111.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Corpselight Greaves (14537) | 107.5 |  |  |  | 107.5 | 89.9 | 98.2 | 93.3 | 93.2 | 109.8 | 111.4 | top |  |
| 37 | Savage Gladiator Greaves (11731) | 86.8 |  |  | 6.3 | 93.2 | 73.8 | 96.0 | 84.5 | 92.0 | 107.7 | 110.9 | set partner |  |
| 40 | Defiler's Chain Greaves (20154) | 86.9 |  |  | 4.9 | 91.7 | 69.7 | 93.0 | 80.9 | 88.7 | 106.0 | 108.8 | set partner |  |
| 42 | Lightforge Boots (16725) | 99.2 |  |  | 4.1 | 103.2 | 90.9 | 95.1 | 88.2 | 91.1 | 106.1 | 108.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Imperial Plate Boots (12426) | 85.4 |  |  | 12.8 | 98.2 | 89.2 | 92.6 | 86.7 | 88.4 | 100.8 | 102.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 58 | Windreaver Greaves (13967) | 74.6 |  |  |  | 74.6 | 69.9 | 77.3 | 68.6 | 71.2 | 87.1 | 97.1 | guide |  |
| 59 | Shadowcraft Boots (16711) | 67.8 |  |  | 6.5 | 74.3 | 56.9 | 80.0 | 68.7 | 76.4 | 91.3 | 96.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Defiler's Leather Boots (20186) | 77.7 |  |  | 4.9 | 82.6 | 64.6 | 82.6 | 73.3 | 80.5 | 94.1 | 96.2 | set partner |  |
| 92 | Furbolg Berserker's Boots (287033) | 72.9 |  |  |  | 72.9 | 60.5 | 67.5 | 60.2 | 67.0 | 81.6 | 84.8 | guide |  |
| 149 | Boots of Elements (16670) | 48.9 |  |  | 4.1 | 53.0 | 43.0 | 56.8 | 49.3 | 51.5 | 61.2 | 63.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 174 | Defias Enforcer's Prowlers (287021) | 52.2 |  |  |  | 52.2 | 45.2 | 46.2 | 43.9 | 47.4 | 53.4 | 53.6 | unvalued: set not in the sim |  |
| 191 | Dreadmist Sandals (16704) | 38.0 |  |  | 4.1 | 42.1 | 34.7 | 36.0 | 33.7 | 37.1 | 42.6 | 43.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 199 | Wildheart Boots (16715) | 33.4 |  |  | 7.1 | 40.5 | 34.9 | 36.4 | 34.1 | 35.8 | 41.1 | 41.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Devout Sandals (16691) | 23.8 |  |  | 4.1 | 27.9 | 23.5 | 24.5 | 22.9 | 24.6 | 28.3 | 28.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Magister's Boots (16682) | 20.8 |  |  | 4.1 | 24.9 | 21.6 | 22.3 | 20.9 | 22.1 | 25.1 | 25.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 230 | Stormcloth Boots (10039) | 24.1 |  |  |  | 24.1 | 19.7 | 20.5 | 19.0 | 20.9 | 24.4 | 25.1 | unvalued: set not in the sim |  |

## finger (44 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Basaltus' Seal (278269) | 93.4 |  |  |  | 93.4 | 93.0 | 88.7 | 86.5 | 96.1 | 102.9 | 105.3 | top | yes |
| 2 | The Uncertain Circle (278945) | 52.4 |  |  |  | 52.4 | 24.4 | 55.6 | 42.8 | 59.0 | 75.2 | 78.9 | top |  |
| 3 | Nordrassil's Ward (279518) | 66.3 |  |  |  | 66.3 | 62.3 | 60.1 | 56.9 | 68.9 | 71.4 | 74.1 | top |  |
| 4 | Gloomrunner's Ring (278426) | 55.7 |  |  |  | 55.7 | 62.3 | 48.1 | 46.8 | 48.8 | 59.0 | 70.8 | top, current | yes |
| 5 | Band of Fallen Ambition (280212) | 50.3 |  |  |  | 50.3 | 64.9 | 48.0 | 47.7 | 47.3 | 54.4 | 67.6 | top |  |
| 6 | Warden's Signet of Vigilance (275984) | 47.4 |  |  |  | 47.4 | 35.2 | 37.2 | 32.9 | 52.6 | 57.7 | 60.9 | top, current |  |
| 7 | Cutthroat's Signet (272408) | 44.7 |  |  |  | 44.7 | 45.1 | 42.7 | 39.3 | 42.3 | 51.4 | 59.9 | top, guide |  |
| 8 | Myrmidon's Signet (2246) | 50.5 |  |  |  | 50.5 | 39.5 | 49.1 | 44.0 | 50.3 | 57.6 | 59.2 | top, guide |  |
| 9 | Drakeclaw Band of Eluding (10795, suffix 1769) | 44.6 |  |  |  | 44.6 | 38.1 | 47.8 | 42.1 | 58.9 | 52.9 | 57.8 | top |  |
| 10 | Watcher's Signet of Vigilance (275980) | 43.9 |  |  |  | 43.9 | 32.6 | 34.4 | 30.4 | 49.6 | 54.2 | 57.4 | top |  |
| 11 | Naglering (11669) | 36.2 | 16.2 |  |  | 52.4 | 49.6 | 48.6 | 46.6 | 53.7 | 55.3 | 56.7 | top |  |
| 12 | Warden's Signet of Ferocity (275981) | 44.8 |  |  |  | 44.8 | 55.0 | 33.2 | 36.7 | 36.7 | 40.0 | 46.5 | top |  |
| 13 | Innervating Band (18701) | 39.8 |  |  |  | 39.8 | 24.4 | 44.9 | 36.7 | 43.7 | 52.8 | 54.9 | top |  |
| 14 | Legionnaire's Band (19510) | 42.4 |  |  |  | 42.4 | 32.1 | 46.4 | 40.2 | 45.9 | 52.7 | 54.8 | top |  |
| 15 | Watcher's Signet of Ferocity (275976) | 41.6 |  |  |  | 41.6 | 52.1 | 30.3 | 33.9 | 33.5 | 36.8 | 43.3 | top |  |
| 16 | Ring of Root and Star (278506) | 39.9 |  |  |  | 39.9 | 27.2 | 30.7 | 26.8 | 42.6 | 49.3 | 51.9 | top |  |
| 17 | Nighthunt Signet (278547) | 41.2 |  |  |  | 41.2 | 31.9 | 43.5 | 38.0 | 43.3 | 49.3 | 51.8 | top |  |
| 18 | Ezra's Seal of Authenticity (276396) | 46.7 |  |  |  | 46.7 | 43.2 | 42.4 | 40.4 | 51.2 | 48.8 | 51.5 | top, guide |  |
| 19 | Ring of Last Light (278311) | 37.3 |  |  |  | 37.3 | 46.4 | 34.9 | 30.2 | 33.4 | 42.2 | 51.3 | top |  |
| 20 | Ring of Awareness (272409) | 43.7 |  |  |  | 43.7 | 44.6 | 40.8 | 39.2 | 50.8 | 48.7 | 51.3 | top |  |
| 21 | Tracker's Signet of Vigilance (275975) | 38.4 |  |  |  | 38.4 | 27.4 | 29.5 | 25.7 | 43.5 | 48.1 | 51.0 | top |  |
| 22 | Magma Forged Band (22255) | 37.8 |  |  |  | 37.8 | 26.5 | 42.4 | 35.8 | 41.6 | 48.6 | 50.6 | top |  |
| 23 | Prismatic Band of Eluding (12017, suffix 1772) | 37.6 |  |  |  | 37.6 | 28.5 | 41.3 | 35.4 | 48.4 | 44.9 | 49.0 | top |  |
| 24 | Band of the Steadfast Hero (22331) | 42.0 |  |  |  | 42.0 | 41.0 | 38.3 | 36.7 | 46.6 | 46.0 | 48.1 | top |  |
| 25 | Opal Ring of the Monkey (11980, suffix 614) | 36.7 |  |  |  | 36.7 | 23.7 | 39.0 | 32.5 | 38.6 | 46.4 | 48.0 | top |  |
| 26 | Sawyer Family Seal (276333) | 43.9 |  |  |  | 43.9 | 41.3 | 40.7 | 39.6 | 41.5 | 47.6 | 47.9 | top |  |
| 27 | Band of Flesh (13373) | 43.3 |  |  |  | 43.3 | 34.6 | 39.5 | 36.0 | 40.5 | 46.8 | 47.8 | top, guide |  |
| 28 | Tracker's Signet of Ferocity (275972) | 35.9 |  |  |  | 35.9 | 47.0 | 25.4 | 29.0 | 28.1 | 31.0 | 37.6 | top |  |
| 29 | Jungle Ring of Eluding (12016, suffix 1771) | 36.0 |  |  |  | 36.0 | 27.7 | 39.1 | 33.8 | 46.4 | 42.4 | 46.4 | top |  |
| 30 | Don Julio's Band (19325) | 33.2 |  |  |  | 33.2 | 44.3 | 28.8 | 25.3 | 27.6 | 36.5 | 46.2 | top, guide |  |
| 32 | Dark Iron Ring of Eluding (11945, suffix 1766) | 34.3 |  |  |  | 34.3 | 26.9 | 37.0 | 32.1 | 44.4 | 39.9 | 43.8 | top |  |
| 33 | Arctic Ring of Eluding (12014, suffix 1766) | 34.3 |  |  |  | 34.3 | 26.9 | 37.0 | 32.1 | 44.4 | 39.9 | 43.8 | top |  |
| 34 | Swamp Ring of Eluding (12015, suffix 1767) | 34.3 |  |  |  | 34.3 | 26.9 | 37.0 | 32.1 | 44.4 | 39.9 | 43.8 | top |  |
| 35 | Ouroboros Ring (260216) | 42.4 |  |  |  | 42.4 | 36.5 | 37.7 | 35.3 | 37.9 | 43.6 | 44.4 | top |  |
| 36 | Initiate's Signet of Ferocity (275968) | 32.7 |  |  |  | 32.7 | 44.1 | 22.5 | 26.1 | 25.0 | 27.8 | 34.3 | top |  |
| 43 | Band of the Bound Wyrm (278395) | 25.8 |  |  |  | 25.8 | 42.4 | 14.4 | 19.0 | 16.1 | 18.6 | 28.2 | top |  |
| 45 | Signet of Darkhallow (278981) | 28.3 |  |  |  | 28.3 | 40.7 | 18.6 | 21.4 | 19.9 | 21.5 | 30.8 | top |  |
| 51 | Venomvessel Ring (280015) | 27.9 |  |  |  | 27.9 | 39.6 | 16.6 | 20.2 | 18.7 | 22.3 | 29.7 | top, guide |  |
| 55 | Blackstone Ring (17713) | 25.9 |  |  |  | 25.9 | 38.8 | 17.0 | 21.0 | 19.1 | 20.8 | 27.3 | guide |  |
| 63 | Band of the Ogre King (18522) | 35.0 |  |  |  | 35.0 | 31.5 | 31.3 | 30.0 | 33.1 | 36.2 | 37.0 | guide |  |
| 69 | Rune Band of Wizardry (22339) | 22.2 |  |  |  | 22.2 | 34.4 | 13.8 | 16.4 | 13.8 | 16.6 | 24.1 | guide |  |
| 70 | Painweaver Band (13098) | 22.5 |  |  |  | 22.5 | 19.3 | 25.4 | 17.7 | 23.3 | 31.3 | 34.3 | guide |  |
| 79 | Signet of the Soulless Rider (284102) | 16.8 |  |  | 3.0 | 19.7 | 28.8 | 17.1 | 19.1 | 17.7 | 17.8 | 21.8 | set partner |  |
| 163 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (64 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Royal Seal of Eldre'Thalas (18466) | 63.3 |  |  |  | 63.3 | 64.7 | 63.2 | 62.6 | 61.8 | 70.7 | 70.7 | top, current | yes |
| 2 | Frostwolf Insignia Rank 6 (17909) | 46.0 |  |  |  | 46.0 | 42.0 | 43.5 | 40.7 | 60.5 | 45.2 | 51.2 | top, unvalued: unmodelled use |  |
| 3 | Onyxia Blood Talisman (18406) | 39.1 |  |  |  | 39.1 | 42.9 | 38.5 | 33.1 | 58.9 | 47.9 | 50.4 | top |  |
| 4 | Darkmoon Card: Heroism (19287) | 0.0 | 55.8 |  |  | 55.8 | 55.8 | 55.8 | 55.8 | 55.8 | 55.8 | 55.8 | top | yes |
| 5 | Seed of Eternity (278208) | 38.6 |  |  |  | 38.6 | 39.0 | 35.3 | 33.7 | 46.0 | 43.6 | 46.1 | top |  |
| 6 | Defender's Grip Stabilizer (272440) | 27.9 |  |  |  | 27.9 | 33.6 | 28.0 | 27.1 | 40.4 | 34.0 | 37.0 | top, guide |  |
| 7 | The Hanging Thread (278939) | 38.4 |  |  |  | 38.4 | 30.6 | 35.4 | 38.2 | 35.9 | 38.7 | 38.9 | top |  |
| 8 | Darkmoon Card: Maelstrom (19289) | 0.0 | 31.6 |  |  | 31.6 | 31.6 | 31.6 | 31.6 | 31.6 | 31.6 | 31.6 | top, guide |  |
| 9 | Smotts' Compass (4130) | 23.0 |  |  |  | 23.0 | 21.0 | 21.7 | 20.3 | 30.3 | 22.6 | 25.6 | top, guide |  |
| 10 | Mark of Tyranny (13966) | 23.0 |  |  |  | 23.0 | 21.0 | 21.7 | 20.3 | 30.3 | 22.6 | 25.6 | top, guide |  |
| 11 | Frostwolf Insignia Rank 3 (17906) | 23.0 |  |  |  | 23.0 | 21.0 | 21.7 | 20.3 | 30.3 | 22.6 | 25.6 | top, unvalued: unmodelled use |  |
| 12 | Frostwolf Insignia Rank 4 (17907) | 23.0 |  |  |  | 23.0 | 21.0 | 21.7 | 20.3 | 30.3 | 22.6 | 25.6 | top, unvalued: unmodelled use |  |
| 13 | Frostwolf Insignia Rank 5 (17908) | 23.0 |  |  |  | 23.0 | 21.0 | 21.7 | 20.3 | 30.3 | 22.6 | 25.6 | top, unvalued: unmodelled use |  |
| 14 | Arena Grand Master (19024) | 23.0 |  |  |  | 23.0 | 21.0 | 21.7 | 20.3 | 30.3 | 22.6 | 25.6 | top, guide: unmodelled use |  |
| 15 | Hand of Justice (11815) | 4.4 | 21.5 |  |  | 25.9 | 26.3 | 25.9 | 26.2 | 26.3 | 26.0 | 25.9 | top, guide |  |
| 16 | Prism of Duality (278304) | 9.8 | -2.3 |  |  | 7.5 | 25.1 | -0.7 | 4.3 | 0.1 | 1.0 | 9.0 | top |  |
| 17 | The Lion Horn of Stormwind (14557) | 17.2 |  |  |  | 17.2 | 20.7 | 17.3 | 16.7 | 24.9 | 20.9 | 22.8 | top, guide |  |
| 18 | Inverted Stopwatch (278975) | 15.1 |  |  |  | 15.1 | -4.4 | 15.6 | 17.7 | 24.6 | 13.0 | 18.8 | top |  |
| 19 | Smolderweb's Eye (13213) | 9.0 |  |  |  | 9.0 | 23.3 | 2.2 | 6.3 | 2.6 | 3.5 | 10.1 | top, guide |  |
| 20 | Heart of Wyrmthalak (22321) | 0.2 | 22.6 |  |  | 22.8 | 23.3 | 22.9 | 22.8 | 22.9 | 23.0 | 23.0 | top, guide |  |
| 21 | Shen'dralar Relic (277559) | 22.2 |  |  |  | 22.2 | 15.7 | 19.9 | 19.6 | 18.5 | 22.5 | 22.5 | top |  |
| 22 | Demon's Blood (10779) | 18.7 |  |  |  | 18.7 | 15.7 | 19.1 | 22.0 | 21.3 | 20.4 | 21.6 | top |  |
| 23 | Rune of the Guard Captain (19120) | 10.9 |  |  |  | 10.9 | 21.7 | 6.2 | 9.3 | 7.1 | 7.2 | 11.7 | top, guide |  |
| 24 | Scalding Flamehoof (280074) | 17.0 |  |  |  | 17.0 | 12.7 | 18.0 | 15.7 | 18.0 | 20.7 | 21.5 | top, guide |  |
| 25 | Relentless Raider's Seal (272060) | 21.0 |  |  |  | 21.0 | 15.3 | 18.0 | 17.4 | 17.8 | 21.3 | 21.4 | top |  |
| 26 | Defiler's Talisman (20072) | 20.6 |  |  |  | 20.6 | 15.7 | 16.4 | 15.4 | 17.9 | 21.0 | 21.1 | top, unvalued: unmodelled use |  |
| 27 | Fingerbreaker Stamp (276743) | 12.9 |  |  |  | 12.9 | 15.5 | 12.9 | 12.5 | 18.7 | 15.7 | 17.1 | top |  |
| 28 | Ultra-Flash Shadow Reflector (18639) | 13.5 |  |  |  | 13.5 | 7.1 | 14.0 | 18.2 | 11.9 | 13.3 | 13.7 | unvalued: unmodelled use |  |
| 29 | Parachute-Priest Pager (274761) | 13.5 |  |  |  | 13.5 | 7.1 | 14.0 | 18.2 | 11.9 | 13.3 | 13.7 | top |  |
| 30 | Sayaad Charm (284231) | 13.5 |  |  |  | 13.5 | 7.1 | 14.0 | 18.2 | 11.9 | 13.3 | 13.7 | top |  |
| 31 | Defiler's Talisman (21115) | 17.2 |  |  |  | 17.2 | 13.1 | 13.7 | 12.8 | 14.9 | 17.5 | 17.6 | unvalued: unmodelled use |  |
| 34 | Glimmering Mithril Insignia (10418) | 13.8 |  |  |  | 13.8 | 12.2 | 13.2 | 11.9 | 11.6 | 14.1 | 14.4 | unvalued: unmodelled use |  |
| 35 | Blackhand's Breadth (13965) | 2.7 |  |  |  | 2.7 | 2.6 | 8.6 | 1.5 | 5.0 | 11.0 | 14.1 | guide |  |
| 36 | Force of Will (11810) | 8.6 | 1.6 |  |  | 10.2 | 12.0 | 10.3 | 10.0 | 14.1 | 12.1 | 13.0 | guide |  |
| 37 | Behemoth Bones (280065) | 12.5 |  |  |  | 12.5 | 13.8 | 12.7 | 13.3 | 13.7 | 12.8 | 12.5 | guide |  |
| 41 | Counterattack Lodestone (18537) | 11.1 |  |  |  | 11.1 | 12.2 | 11.2 | 11.7 | 12.1 | 11.3 | 11.0 | guide |  |
| 42 | Cannonball Runner (13382) | 4.1 |  |  |  | 4.1 | 11.4 | 0.7 | 2.8 | 1.0 | 1.4 | 4.7 | guide: unmodelled use |  |
| 44 | Adaptive Combat Assistant (272437) | -0.8 | 4.0 |  |  | 3.2 | -6.0 | -1.3 | -3.5 | 4.9 | 9.8 | 11.0 | current |  |
| 60 | Heart of Noxxion (17744) | 1.9 |  |  |  | 1.9 | 1.1 | 2.0 | 1.9 | 1.3 | 1.9 | 1.5 | unvalued: unmodelled use |  |
| 64 | Hyper-Radiant Flame Reflector (18638) | 0.3 |  |  |  | 0.3 | 0.9 | 0.4 | 0.2 | 0.4 | 0.6 | 0.6 | unvalued: unmodelled use |  |
| 70 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 113 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (50 of 760 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Alcor's Sunrazor (14555) | 0.2 | 6.2 |  |  | 6.4 | 6.8 | 6.5 | 6.4 | 6.5 | 6.6 | 6.6 | top, current | yes |
| 2 | Pip's Skinner (12709) | 7.4 |  | -13.9 |  | -6.5 | -5.8 | -6.4 | -6.1 | -5.8 | -6.4 | -6.5 | top |  |
| 3 | Edge of Obsession (278670) | 33.0 |  | -55.2 |  | -22.1 | -35.5 | -16.5 | -24.0 | -17.9 | -10.1 | -8.2 | top |  |
| 4 | Secare'alas, Edge of Shattering Skies (278461) | 24.4 | -11.1 | -40.8 |  | -27.5 | -11.7 | -39.2 | -34.5 | -37.3 | -34.3 | -25.6 | top |  |
| 5 | Scarlet Kris (5267) | 33.4 |  | -72.4 |  | -39.0 | -50.9 | -36.9 | -42.8 | -37.3 | -30.2 | -28.8 | top |  |
| 6 | Julie's Dagger (6660) | 0.0 |  | -29.1 |  | -29.1 | -29.1 | -29.1 | -29.1 | -29.1 | -29.1 | -29.1 | top, unvalued: unmodelled chance on hit |  |
| 7 | Dark Whisper Blade (20720) | 12.1 |  | -44.2 |  | -32.1 | -33.6 | -33.8 | -34.5 | -33.4 | -32.4 | -31.3 | top |  |
| 8 | Bonescraper (13368) | 11.1 |  | -46.2 |  | -35.1 | -34.0 | -35.0 | -34.5 | -34.1 | -34.9 | -35.1 | top |  |
| 9 | Scout's Blade (19542) | 29.7 |  | -80.5 |  | -50.8 | -63.0 | -45.4 | -52.2 | -46.7 | -39.6 | -37.8 | top |  |
| 10 | Frightalon (14024) | 7.4 |  | -48.7 |  | -41.3 | -40.6 | -41.3 | -40.9 | -40.7 | -41.2 | -41.4 | top |  |
| 11 | Bone Slicing Hatchet (18737) | 29.7 |  | -83.7 |  | -54.0 | -66.2 | -48.6 | -55.5 | -50.0 | -42.8 | -41.1 | top |  |
| 12 | Blood Talon (12795) | 0.0 | 0.3 | -41.3 |  | -41.1 | -41.1 | -41.1 | -41.1 | -41.1 | -41.1 | -41.1 | top |  |
| 13 | Amalgamation Splitter (280207) | 38.2 |  | -94.8 |  | -56.6 | -71.3 | -52.1 | -59.8 | -53.1 | -44.5 | -42.5 | top |  |
| 14 | Tunnelweb Pincer (280085) | 26.2 |  | -81.2 |  | -55.0 | -63.7 | -51.4 | -58.6 | -53.0 | -45.2 | -42.9 | top |  |
| 15 | Felstriker (12590) | 0.0 | 27.2 | -70.9 |  | -43.8 | -43.8 | -43.8 | -43.8 | -43.8 | -43.8 | -43.8 | top, guide |  |
| 16 | Dire Nail of the Bear (10828, suffix 1198) | 23.5 |  | -81.3 |  | -57.8 | -61.8 | -60.1 | -59.8 | -59.5 | -57.3 | -56.7 | top |  |
| 16 | Dire Nail of the Monkey (10828, suffix 604) | 28.5 |  | -81.3 |  | -52.8 | -63.1 | -51.6 | -54.7 | -52.2 | -46.7 | -45.6 | top |  |
| 16 | Dire Nail of the Monkey (10828, suffix 603) | 28.4 |  | -81.3 |  | -52.9 | -63.6 | -50.8 | -54.3 | -51.7 | -45.9 | -44.7 | top |  |
| 17 | Stormwraith's Talon (278220) | 29.2 |  | -94.6 |  | -65.4 | -83.8 | -67.4 | -77.1 | -62.6 | -49.1 | -45.5 | top |  |
| 18 | Lefty's Brass Knuckle (22317) | 26.7 |  | -86.9 |  | -60.2 | -68.6 | -53.2 | -59.1 | -54.8 | -49.6 | -47.6 | top |  |
| 19 | Tooth of the Matriarch (280021) | 18.7 |  | -83.3 |  | -64.6 | -72.9 | -56.1 | -64.7 | -59.9 | -52.0 | -49.3 | top |  |
| 20 | King Mosh's Tooth (286613) | 22.6 |  | -84.6 |  | -61.9 | -70.1 | -55.8 | -61.0 | -57.1 | -52.5 | -51.2 | top |  |
| 21 | Flurry Axe (871) | 0.0 | 36.8 | -88.0 |  | -51.2 | -51.2 | -51.2 | -51.2 | -51.2 | -51.2 | -51.2 | top |  |
| 23 | Iceblade Hacker (13952) | 0.0 | 158.4 | -214.2 |  | -55.8 | -55.8 | -55.8 | -55.8 | -55.8 | -55.8 | -55.8 | top, guide |  |
| 24 | Eskhandar's Right Claw (18203) | 0.0 | -6.9 | -49.8 |  | -56.7 | -56.7 | -56.7 | -56.7 | -56.7 | -56.7 | -56.7 | top |  |
| 26 | Quel'Serrar (18348) | 18.9 | 34.7 | -113.3 |  | -59.7 | -64.2 | -63.5 | -64.5 | -62.2 | -59.4 | -59.2 | top, guide |  |
| 27 | Hookfang Shanker (11635) | 0.0 | 4.2 | -64.0 |  | -59.9 | -59.9 | -59.9 | -59.9 | -59.9 | -59.9 | -59.9 | top |  |
| 28 | Riftbite (278665) | 0.0 |  | -60.1 |  | -60.1 | -60.1 | -60.1 | -60.1 | -60.1 | -60.1 | -60.1 | top |  |
| 31 | Darrowspike (13984) | 0.0 | 6.3 | -66.8 |  | -60.4 | -60.4 | -60.4 | -60.4 | -60.4 | -60.4 | -60.4 | top |  |
| 32 | Mirah's Song (15806) | 22.7 |  | -94.9 |  | -72.1 | -78.0 | -66.6 | -71.1 | -67.8 | -64.0 | -62.3 | guide |  |
| 49 | Talon of Tor'Rel (280012) | 14.5 |  | -91.2 |  | -76.7 | -78.1 | -78.4 | -78.5 | -77.3 | -76.4 | -76.5 | guide |  |
| 53 | Enchanted Azsharite Felbane Dagger (10697) | 6.6 |  | -86.4 |  | -79.8 | -79.1 | -79.7 | -79.4 | -79.2 | -79.7 | -79.8 | unvalued: unmodelled use |  |
| 56 | Scaleguard Scimitar (280022) | 43.2 |  | -128.0 |  | -84.8 | -86.6 | -87.6 | -88.3 | -86.4 | -81.5 | -81.3 | guide |  |
| 68 | Silent Fang (13953) | 0.0 |  | -90.7 |  | -90.7 | -90.7 | -90.7 | -90.7 | -90.7 | -90.7 | -90.7 | unvalued: unmodelled chance on hit |  |
| 71 | Ironfoe (11684) | 0.0 | 78.7 | -170.3 |  | -91.6 | -91.6 | -91.6 | -91.6 | -91.6 | -91.6 | -91.6 | guide |  |
| 72 | Greenhammer (279261) | 41.8 |  | -143.4 |  | -101.6 | -98.1 | -108.2 | -109.1 | -107.2 | -99.9 | -92.0 | guide |  |
| 93 | Ironwood Blade (279259) | 36.0 |  | -156.6 |  | -120.6 | -109.8 | -131.1 | -128.1 | -128.8 | -125.2 | -118.0 | guide |  |
| 99 | Fist of Stone (17733) | 18.9 |  | -134.3 |  | -115.4 | -119.9 | -119.2 | -120.2 | -117.9 | -115.0 | -114.9 | unvalued: unmodelled chance on hit |  |
| 109 | Hurd Smasher (13198) | 0.0 |  | -120.4 |  | -120.4 | -120.4 | -120.4 | -120.4 | -120.4 | -120.4 | -120.4 | unvalued: unmodelled chance on hit |  |
| 117 | Cinderedge Crescent (280029) | 23.7 |  | -157.6 |  | -134.0 | -137.6 | -134.4 | -138.6 | -134.6 | -129.4 | -127.9 | guide |  |
| 118 | Fist of Stone (17943) | 5.5 |  | -134.3 |  | -128.8 | -129.4 | -129.0 | -129.5 | -129.6 | -128.6 | -128.5 | unvalued: unmodelled chance on hit |  |
| 126 | Fist of the Damned (10804) | 4.3 |  | -138.5 |  | -134.2 | -133.3 | -134.2 | -134.3 | -132.2 | -133.2 | -132.8 | unvalued: unmodelled chance on hit |  |
| 129 | Jang'thraze the Protector (9380) | 0.0 |  | -134.3 |  | -134.3 | -134.3 | -134.3 | -134.3 | -134.3 | -134.3 | -134.3 | unvalued: unmodelled use, chance on hit |  |
| 130 | Jang'thraze the Protector (11086) | 0.0 |  | -134.3 |  | -134.3 | -134.3 | -134.3 | -134.3 | -134.3 | -134.3 | -134.3 | unvalued: unmodelled use, chance on hit |  |
| 168 | Blade of Senseless Slaughter (284101) | 25.0 |  | -200.7 | 3.0 | -172.7 | -176.5 | -171.7 | -174.1 | -171.4 | -168.6 | -167.5 | set partner |  |
| 180 | Krol Blade (2244) | 17.6 |  | -206.3 |  | -188.7 | -189.9 | -184.2 | -191.7 | -187.0 | -179.8 | -176.3 | guide |  |
| 190 | Thrash Blade (17705) | 0.0 | 48.4 | -232.0 |  | -183.6 | -183.6 | -183.6 | -183.6 | -183.6 | -183.6 | -183.6 | guide |  |
| 195 | Dal'Rend's Sacred Charge (12940) | 6.3 |  | -205.3 |  | -199.0 | -198.5 | -192.9 | -199.9 | -196.3 | -190.4 | -187.1 | guide |  |
| 208 | Serenity (12781) | 0.0 |  | -202.1 |  | -202.1 | -202.1 | -202.1 | -202.1 | -202.1 | -202.1 | -202.1 | unvalued: unmodelled chance on hit |  |
| 234 | Demonfork (12621) | 0.0 |  | -235.6 |  | -235.6 | -235.6 | -235.6 | -235.6 | -235.6 | -235.6 | -235.6 | unvalued: unmodelled chance on hit |  |

## offhand (28 of 1097 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bulwark of Lost Seasons (278216) | 500.6 |  |  |  | 500.6 | 463.0 | 480.5 | 445.1 | 448.6 | 527.1 | 537.4 | top |  |
| 2 | Barrow Bastion (278992) | 491.9 |  |  |  | 491.9 | 452.2 | 470.9 | 436.3 | 448.1 | 515.4 | 527.4 | top, current | yes |
| 3 | Crystalline Rampart (278658) | 490.0 |  |  |  | 490.0 | 465.3 | 464.0 | 433.4 | 424.7 | 506.7 | 522.9 | top |  |
| 4 | The Immovable Object (19321) | 473.0 |  |  |  | 473.0 | 438.3 | 454.4 | 423.6 | 420.2 | 498.8 | 506.5 | top, guide |  |
| 5 | Evergreen Shield (279262) | 459.5 |  |  |  | 459.5 | 419.9 | 445.4 | 405.5 | 405.4 | 488.9 | 500.3 | top, guide |  |
| 6 | Intricately Runed Shield (18696) | 431.8 |  |  |  | 431.8 | 402.0 | 416.4 | 388.2 | 384.0 | 455.6 | 463.0 | top, guide |  |
| 7 | Barrier Shield (18499) | 412.5 |  |  |  | 412.5 | 393.5 | 417.2 | 380.3 | 377.5 | 439.4 | 448.2 | top, guide |  |
| 8 | Petrified Bark Shield (18352) | 414.7 |  |  |  | 414.7 | 387.7 | 402.2 | 375.1 | 368.8 | 438.3 | 444.8 | top |  |
| 9 | Draconian Deflector (12602) | 410.9 |  |  |  | 410.9 | 383.6 | 395.8 | 367.0 | 372.7 | 434.3 | 443.4 | top, guide |  |
| 10 | Avalanchion's Stony Hide (18673) | 411.8 |  |  |  | 411.8 | 378.5 | 394.0 | 366.1 | 363.8 | 432.8 | 439.6 | top, guide |  |
| 11 | Bloodfur Bulwark (280063) | 402.6 |  |  |  | 402.6 | 379.7 | 404.3 | 367.4 | 366.9 | 427.3 | 435.9 | top, guide |  |
| 12 | Darrowshire Strongguard (14002) | 403.3 |  |  |  | 403.3 | 372.5 | 387.9 | 359.3 | 359.5 | 424.3 | 432.0 | top |  |
| 13 | Raptorscale Bulwark (280014) | 402.6 |  |  |  | 402.6 | 374.0 | 390.1 | 359.8 | 363.9 | 424.4 | 431.8 | top |  |
| 14 | Dreadguard's Protector (18756) | 395.7 |  |  |  | 395.7 | 367.2 | 382.3 | 354.9 | 350.4 | 414.8 | 422.5 | top, guide |  |
| 15 | Sacred Protector (16998) | 396.6 |  |  |  | 396.6 | 361.8 | 378.7 | 350.4 | 347.6 | 415.1 | 421.9 | top |  |
| 16 | Skullflame Shield (1168) | 398.3 | -4.2 |  |  | 394.1 | 360.7 | 381.0 | 354.4 | 345.0 | 413.0 | 420.2 | top |  |
| 17 | Triumphant Shield of the Monkey (15687, suffix 614) | 385.4 |  |  |  | 385.4 | 345.8 | 375.9 | 344.4 | 344.9 | 412.3 | 420.1 | top |  |
| 18 | Masterwork Shield of the Monkey (10271, suffix 612) | 383.7 |  |  |  | 383.7 | 344.5 | 374.5 | 343.1 | 343.4 | 410.6 | 418.3 | top |  |
| 19 | Hyperion Shield of the Monkey (10367, suffix 612) | 383.7 |  |  |  | 383.7 | 344.5 | 374.5 | 343.1 | 343.4 | 410.6 | 418.3 | top |  |
| 20 | Exalted Shield of the Monkey (14982, suffix 612) | 383.7 |  |  |  | 383.7 | 344.5 | 374.5 | 343.1 | 343.4 | 410.6 | 418.3 | top |  |
| 21 | Draconian Aegis of the Legion (22336) | 390.9 |  |  |  | 390.9 | 359.9 | 376.1 | 347.9 | 343.2 | 409.1 | 416.9 | top |  |
| 22 | Fatebound Buckler (279831) | 385.1 |  |  |  | 385.1 | 353.8 | 373.9 | 346.2 | 344.7 | 409.0 | 416.3 | top |  |
| 23 | Antique Bulwark (281637) | 386.8 |  |  |  | 386.8 | 358.0 | 370.5 | 343.4 | 348.7 | 407.7 | 415.9 | top |  |
| 24 | Argent Defender (13243) | 389.7 |  |  |  | 389.7 | 356.5 | 373.3 | 345.3 | 341.7 | 408.1 | 414.8 | top |  |
| 25 | Husk of Nerub'enkan (13529) | 388.3 |  |  |  | 388.3 | 355.7 | 372.5 | 344.8 | 342.3 | 407.1 | 413.8 | top |  |
| 26 | Rattlecage Buckler (14528) | 388.0 |  |  |  | 388.0 | 354.5 | 373.3 | 347.1 | 340.3 | 406.1 | 413.2 | top |  |
| 28 | Observer's Shield (18485) | 384.6 |  |  |  | 384.6 | 368.2 | 362.9 | 339.9 | 332.0 | 397.0 | 410.3 | top, guide |  |
| 60 | Blackskull Shield (1169) | 329.3 |  |  |  | 329.3 | 292.9 | 312.3 | 285.8 | 289.1 | 350.4 | 357.5 | guide |  |

## ranged (40 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 24.5 |  |  |  | 24.5 | 38.7 | 14.9 | 19.2 | 16.9 | 18.8 | 26.1 | top, current | yes |
| 2 | Wraithfang Knives (278260) | 24.7 |  |  |  | 24.7 | 38.4 | 14.8 | 18.9 | 16.7 | 19.0 | 26.3 | top |  |
| 3 | Eaglehorn Long Bow (13023) | 23.1 |  |  |  | 23.1 | 13.6 | 27.2 | 21.9 | 26.2 | 31.7 | 33.1 | top |  |
| 4 | Heartseeking Crossbow (13040) | 21.5 |  |  |  | 21.5 | 12.8 | 25.0 | 20.2 | 24.1 | 29.2 | 30.5 | top |  |
| 5 | Carapace Spine Crossbow (18738) | 23.6 |  |  |  | 23.6 | 16.0 | 23.2 | 19.9 | 23.5 | 28.1 | 28.8 | top |  |
| 6 | Ancient Bone Bow (18680) | 17.8 |  |  |  | 17.8 | 9.2 | 23.9 | 18.5 | 22.2 | 27.2 | 28.6 | top |  |
| 7 | Assassin's Throwing Axe (21135) | 17.8 |  |  |  | 17.8 | 9.2 | 23.9 | 18.5 | 22.2 | 27.2 | 28.6 | top |  |
| 8 | Escape Plan (287026) | 17.8 |  |  |  | 17.8 | 9.2 | 23.9 | 18.5 | 22.2 | 27.2 | 28.6 | top |  |
| 9 | Outrider's Bow (19558) | 23.7 |  |  |  | 23.7 | 16.5 | 22.4 | 19.5 | 23.0 | 27.4 | 28.0 | top |  |
| 10 | Gryphonwing Long Bow (13022) | 19.8 |  |  |  | 19.8 | 12.0 | 22.9 | 18.5 | 22.1 | 26.8 | 27.9 | top |  |
| 11 | Bloodseeker (19107) | 18.6 |  |  |  | 18.6 | 14.1 | 22.9 | 19.4 | 22.0 | 25.0 | 26.3 | top, guide |  |
| 12 | Archstrike Bow of the Beast (15289, suffix 990031) | 21.2 |  |  |  | 21.2 | 15.6 | 21.2 | 18.5 | 21.5 | 25.0 | 25.8 | top |  |
| 12 | Archstrike Bow of the Champion (15289, suffix 990176) | 19.9 |  |  |  | 19.9 | 18.5 | 17.8 | 17.0 | 20.6 | 21.3 | 22.0 | top |  |
| 12 | Archstrike Bow of the Monkey (15289, suffix 599) | 20.0 |  |  |  | 20.0 | 12.9 | 21.3 | 17.7 | 21.1 | 25.3 | 26.2 | top |  |
| 13 | Hawkeye Bow of the Beast (15296, suffix 990031) | 21.2 |  |  |  | 21.2 | 15.6 | 21.2 | 18.5 | 21.5 | 25.0 | 25.8 | top |  |
| 13 | Hawkeye Bow of the Champion (15296, suffix 990176) | 19.9 |  |  |  | 19.9 | 18.5 | 17.8 | 17.0 | 20.6 | 21.3 | 22.0 | top |  |
| 14 | Gorewood Bow (16996) | 22.1 |  |  |  | 22.1 | 16.4 | 20.8 | 18.5 | 21.5 | 25.1 | 25.7 | top, guide |  |
| 15 | Precisely Calibrated Boomstick (2100) | 12.7 |  |  |  | 12.7 | 7.2 | 19.5 | 12.5 | 16.6 | 22.8 | 25.3 | top, guide |  |
| 16 | Satyr's Bow (18323) | 9.7 |  |  |  | 9.7 | 24.5 | 2.8 | 7.1 | 3.7 | 4.3 | 10.9 | top, guide |  |
| 17 | Ogre Toothpick Shooter (18482) | 18.3 |  |  |  | 18.3 | 11.6 | 19.9 | 16.5 | 19.6 | 23.6 | 24.4 | top |  |
| 18 | Guttbuster (13139) | 15.7 |  |  |  | 15.7 | 9.8 | 20.3 | 16.3 | 19.1 | 22.7 | 23.8 | top |  |
| 19 | Deep Jungle Rifle (280020) | 17.8 |  |  |  | 17.8 | 23.7 | 12.7 | 14.6 | 14.1 | 15.4 | 18.6 | top, guide |  |
| 20 | Blackcrow (12651) | 12.3 |  |  |  | 12.3 | 23.1 | 7.7 | 10.0 | 7.9 | 9.9 | 16.3 | top, guide |  |
| 21 | Starlight Throwing Knives (278540) | 17.6 |  |  |  | 17.6 | 20.7 | 18.2 | 17.9 | 22.3 | 20.0 | 21.5 | top |  |
| 22 | Outrider's Bow (19559) | 18.6 |  |  |  | 18.6 | 13.0 | 17.5 | 15.3 | 18.0 | 21.4 | 21.9 | top |  |
| 23 | Blasthorn Bow of the Beast (15288, suffix 990159) | 17.9 |  |  |  | 17.9 | 13.5 | 17.6 | 15.6 | 18.0 | 20.8 | 21.4 | top |  |
| 23 | Blasthorn Bow of the Champion (15288, suffix 990160) | 17.3 |  |  |  | 17.3 | 16.1 | 15.4 | 14.7 | 18.1 | 18.6 | 19.3 | top |  |
| 23 | Blasthorn Bow of the Monkey (15288, suffix 596) | 16.7 |  |  |  | 16.7 | 10.8 | 17.7 | 14.8 | 17.6 | 21.1 | 21.8 | top |  |
| 24 | Quillfire Bow of the Monkey (15295, suffix 596) | 16.7 |  |  |  | 16.7 | 10.8 | 17.7 | 14.8 | 17.6 | 21.1 | 21.8 | top |  |
| 25 | Burnside Rifle of the Beast (15324, suffix 990159) | 17.9 |  |  |  | 17.9 | 13.5 | 17.6 | 15.6 | 18.0 | 20.8 | 21.4 | top |  |
| 25 | Burnside Rifle of the Champion (15324, suffix 990160) | 17.3 |  |  |  | 17.3 | 16.1 | 15.4 | 14.7 | 18.1 | 18.6 | 19.3 | top |  |
| 25 | Burnside Rifle of the Monkey (15324, suffix 596) | 16.7 |  |  |  | 16.7 | 10.8 | 17.7 | 14.8 | 17.6 | 21.1 | 21.8 | top |  |
| 26 | Sharpshooter Harquebus of the Beast (15325, suffix 990159) | 17.9 |  |  |  | 17.9 | 13.5 | 17.6 | 15.6 | 18.0 | 20.8 | 21.4 | top |  |
| 26 | Sharpshooter Harquebus of the Champion (15325, suffix 990160) | 17.3 |  |  |  | 17.3 | 16.1 | 15.4 | 14.7 | 18.1 | 18.6 | 19.3 | top |  |
| 26 | Sharpshooter Harquebus of the Monkey (15325, suffix 596) | 16.7 |  |  |  | 16.7 | 10.8 | 17.7 | 14.8 | 17.6 | 21.1 | 21.8 | top |  |
| 28 | Ankle Slicers (284587) | 19.9 |  |  |  | 19.9 | 16.6 | 16.8 | 16.2 | 18.3 | 20.2 | 20.2 | top |  |
| 35 | Willey's Portable Howitzer (13380) | 19.1 |  |  |  | 19.1 | 15.8 | 16.1 | 15.4 | 17.5 | 19.5 | 19.5 | top |  |
| 38 | Burstshot Harquebus (13248) | 17.4 |  |  |  | 17.4 | 14.5 | 14.7 | 14.1 | 16.0 | 17.7 | 17.7 | top |  |
| 39 | Truesight Rifle (280083) | 11.1 |  |  |  | 11.1 | 9.8 | 12.7 | 9.0 | 11.7 | 15.5 | 17.0 | guide |  |
| 42 | Crystal Slugthrower (20722) | 14.2 |  |  |  | 14.2 | 13.3 | 12.9 | 12.9 | 14.0 | 14.5 | 14.4 | top |  |

