# Shortlist: warrior_protection_max_survival

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `580f3e3d59b40744b580`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.9% (below 8% hit), Defense 403.0 (below 440 Defense), miss+dodge+parry+block 64.8% (below uncrushable).

Final set: hit 7.9% (below 8% hit), Defense 405.0 (below 440 Defense), miss+dodge+parry+block 64.4% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 9.6567, Dodge 9.1001, Parry 8.6165, MeleeHaste 5.7789, Crit 5.5793, Hit 5.3549
- below 8% hit: Hit 18.4254, Expertise 15.2604, Parry 13.8443, Dodge 13.4215, Crit 10.6586, MeleeHaste 9.3205
- above 8% hit: Expertise 9.7282, Parry 7.2556, Dodge 6.8212, MeleeHaste 4.9278, Crit 2.4520, Hit 1.6593
- below 440 Defense: Expertise 11.6167, Parry 11.0408, Dodge 10.3725, Crit 9.4428, MeleeHaste 7.0047, Hit 3.5434
- above 440 Defense: Parry 12.0795, MeleeHaste 10.2508, Dodge 9.8572, Crit 9.8516, Expertise 9.2657, Block 5.1340
- below uncrushable: Dodge 11.9659, Parry 11.5290, MeleeHaste 10.3918, Expertise 8.8250, Crit 7.6708, Hit 3.0093
- above uncrushable: Parry 14.7972, Dodge 13.0528, Expertise 10.9111, MeleeHaste 6.7898, Crit 4.8148, Hit 3.8197

## head (42 of 2023 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greathelm of Glory (280910) | 95.7 |  |  | 4.8 | 100.5 | 109.8 | 94.0 | 101.5 | 88.2 | 104.8 | 108.9 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 2 | Helm of Wrath (16963) | 94.0 |  |  |  | 94.0 | 96.8 | 86.0 | 90.1 | 80.7 | 98.6 | 102.0 | top, current: Battlegear of Wrath: 3 piece bonus not modelled | yes |
| 3 | Helm of the Unbreakable (278315) | 89.5 |  |  |  | 89.5 | 98.4 | 84.2 | 90.5 | 77.9 | 92.3 | 97.2 | top |  |
| 4 | Crown of the Crescent Hunt (278302) | 69.3 |  |  |  | 69.3 | 92.3 | 60.6 | 80.4 | 52.5 | 74.4 | 73.8 | top |  |
| 5 | Helm of Glory (280904) | 77.8 |  |  | 3.6 | 81.3 | 85.3 | 75.2 | 86.3 | 79.0 | 91.3 | 82.7 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 6 | Lionheart Helm (12640) | 58.6 |  |  |  | 58.6 | 91.0 | 44.1 | 63.0 | 56.0 | 60.5 | 55.1 | top, guide |  |
| 7 | Thaloruun, Crown of the Wild King (278488) | 69.5 |  |  |  | 69.5 | 88.2 | 62.9 | 85.7 | 67.7 | 78.3 | 74.7 | top |  |
| 8 | Hood of Fractured Halls (278972) | 59.5 |  |  |  | 59.5 | 86.9 | 51.0 | 64.7 | 46.7 | 61.6 | 61.8 | top |  |
| 9 | Faceguard of Heroism (226869) | 76.0 |  |  | 3.0 | 79.0 | 80.8 | 73.3 | 76.8 | 68.2 | 83.2 | 85.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Roostkeeper's Visage (278273) | 69.6 |  |  |  | 69.6 | 81.0 | 64.2 | 69.7 | 62.8 | 73.3 | 77.3 | top |  |
| 11 | Greathelm of the Colossus (278258) | 72.0 |  |  |  | 72.0 | 80.7 | 66.3 | 69.0 | 58.4 | 72.3 | 72.4 | top |  |
| 12 | Mask of Festering Madness (278237) | 57.9 |  |  |  | 57.9 | 80.7 | 50.1 | 66.4 | 45.0 | 61.8 | 61.7 | top |  |
| 13 | Helm of the Executioner (22411) | 62.2 |  |  |  | 62.2 | 77.3 | 54.6 | 58.2 | 48.0 | 60.2 | 61.2 | top, guide |  |
| 14 | Mask of the Unforgiven (13404) | 41.6 |  |  |  | 41.6 | 75.8 | 28.1 | 40.9 | 37.6 | 40.8 | 41.4 | top, guide |  |
| 15 | Crown of Heroism (226860) | 68.8 |  |  | 3.0 | 71.8 | 72.2 | 66.2 | 74.0 | 64.2 | 75.5 | 72.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Mask of the Dreadmother (278936) | 65.2 |  |  |  | 65.2 | 75.5 | 59.2 | 69.5 | 57.5 | 72.2 | 74.3 | top |  |
| 17 | Outlaw's Collar (279253) | 61.9 |  |  |  | 61.9 | 73.5 | 53.8 | 75.3 | 56.6 | 69.8 | 65.2 | top, guide |  |
| 18 | Vanguard Greathelm (279490) | 70.5 |  |  |  | 70.5 | 69.0 | 65.0 | 68.3 | 58.0 | 73.2 | 75.2 | top |  |
| 19 | Helm of the Empty Vessel (278432) | 71.8 |  |  |  | 71.8 | 73.5 | 69.8 | 73.0 | 60.3 | 72.8 | 74.8 | top |  |
| 20 | Helm of Valor (16731) | 65.0 |  |  | 3.5 | 68.5 | 66.6 | 65.6 | 71.1 | 55.9 | 72.1 | 71.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Enchanted Thorium Helm (12620) | 64.9 |  |  |  | 64.9 | 66.8 | 59.5 | 63.1 | 56.0 | 68.8 | 70.9 | top, guide |  |
| 22 | Crown of the Blackmaw (278960) | 65.7 |  |  |  | 65.7 | 66.0 | 60.5 | 68.3 | 59.0 | 69.8 | 66.5 | top |  |
| 23 | Helm of Narv (2245) | 63.5 |  |  |  | 63.5 | 65.5 | 60.0 | 69.7 | 50.5 | 68.0 | 67.5 | top |  |
| 24 | Howling Peak Helm (279515) | 57.2 |  |  |  | 57.2 | 61.8 | 53.6 | 68.5 | 45.0 | 64.2 | 62.7 | top |  |
| 25 | The Black Helm (276071) | 62.9 |  |  |  | 62.9 | 64.3 | 57.9 | 61.1 | 54.0 | 66.5 | 68.3 | top |  |
| 26 | Helm of Awareness (18313) | 58.6 |  |  |  | 58.6 | 62.5 | 52.1 | 60.2 | 51.1 | 65.1 | 67.1 | top |  |
| 27 | Dinofrill Casque (280019) | 56.8 |  |  |  | 56.8 | 63.6 | 50.6 | 67.0 | 49.9 | 63.1 | 59.7 | top |  |
| 29 | Exalted Helmet of the Monkey (14979, suffix 638) | 58.3 |  |  |  | 58.3 | 59.1 | 55.0 | 65.9 | 45.7 | 63.6 | 62.5 | top |  |
| 35 | Lightforge Helm (16727) | 56.7 |  |  | 0.9 | 57.6 | 55.4 | 55.2 | 59.8 | 46.9 | 60.9 | 60.1 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Beaststalker's Cap (16677) | 50.0 |  |  | 2.5 | 52.5 | 55.2 | 49.4 | 60.4 | 41.6 | 57.5 | 56.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Savage Gladiator Helm (11729) | 50.8 |  |  | 3.7 | 54.5 | 55.3 | 51.9 | 58.4 | 44.2 | 57.9 | 57.5 | set partner |  |
| 53 | Shadowcraft Cap (16707) | 44.5 |  |  | 2.5 | 47.0 | 51.5 | 44.4 | 54.9 | 38.0 | 52.0 | 51.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Imperial Plate Helm (12427) | 46.2 |  |  | 6.3 | 52.5 | 49.0 | 50.9 | 51.5 | 44.3 | 54.1 | 53.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 95 | Defias Enforcer's Mask (287019) | 39.0 |  |  |  | 39.0 | 43.4 | 37.9 | 39.7 | 33.2 | 38.3 | 40.8 | guide: set not in the sim |  |
| 135 | Coif of Elements (16667) | 29.8 |  |  | 0.9 | 30.8 | 28.1 | 29.6 | 30.0 | 24.9 | 31.5 | 31.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Wildheart Cowl (16720) | 18.6 |  |  | 2.5 | 21.1 | 19.9 | 20.4 | 20.5 | 17.6 | 21.5 | 21.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Dreadmist Mask (16698) | 16.9 |  |  | 0.9 | 17.9 | 16.8 | 16.9 | 16.9 | 14.0 | 17.6 | 18.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Devout Crown (16693) | 15.2 |  |  | 0.9 | 16.1 | 15.1 | 15.2 | 15.3 | 12.7 | 15.9 | 16.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 194 | The Postmaster's Band (13390) | 12.4 |  |  | 1.8 | 14.2 | 13.3 | 13.5 | 13.6 | 11.4 | 14.1 | 14.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 198 | Magister's Crown (16686) | 12.5 |  |  | 0.9 | 13.4 | 12.6 | 12.8 | 12.8 | 10.7 | 13.3 | 13.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 223 | Twilight Cultist Cowl (20408) | 3.2 |  |  |  | 3.2 | 2.7 | 3.1 | 3.2 | 2.5 | 3.4 | 3.3 | unvalued: set not in the sim |  |
| 229 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (38 of 532 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 28.5 |  |  |  | 28.5 | 52.7 | 21.2 | 30.4 | 20.0 | 27.4 | 28.4 | top |  |
| 2 | Locket of Forbidden Love (279498) | 35.4 |  |  |  | 35.4 | 51.3 | 29.6 | 47.0 | 37.6 | 39.9 | 37.5 | top |  |
| 3 | Gorget of Remorse (278475) | 33.0 |  |  |  | 33.0 | 46.1 | 30.7 | 33.4 | 28.6 | 31.4 | 34.3 | top |  |
| 4 | Great Bear's Mark (278323) | 34.8 |  |  |  | 34.8 | 44.2 | 32.5 | 35.6 | 32.4 | 35.6 | 39.4 | top |  |
| 5 | Skywarden Pendant (278298) | 24.5 |  |  |  | 24.5 | 43.9 | 18.1 | 30.2 | 20.6 | 26.2 | 25.1 | top |  |
| 6 | Onyxia Tooth Pendant (18404) | 24.6 |  |  |  | 24.6 | 43.5 | 16.1 | 27.1 | 23.0 | 25.2 | 22.7 | top |  |
| 7 | Oath of Elune (278538) | 34.3 |  |  |  | 34.3 | 42.2 | 29.4 | 34.2 | 32.5 | 38.6 | 41.5 | top, current | yes |
| 8 | Horn of Ve'han (275736) | 21.7 |  |  |  | 21.7 | 42.0 | 14.6 | 18.5 | 17.1 | 19.9 | 22.6 | top, guide |  |
| 9 | Amulet of the Darkmoon (19491) | 29.3 |  |  |  | 29.3 | 35.2 | 27.6 | 37.4 | 24.2 | 34.2 | 33.3 | top, guide |  |
| 10 | Talisman of Evasion (13177) | 22.9 |  |  |  | 22.9 | 34.1 | 18.1 | 27.7 | 23.6 | 29.6 | 31.6 | top |  |
| 11 | Evil Eye Pendant (18381) | 21.0 |  |  |  | 21.0 | 30.7 | 17.6 | 27.6 | 19.8 | 26.8 | 27.6 | top |  |
| 12 | Pendant of Celerity (22340) | 13.8 |  |  |  | 13.8 | 29.9 | 9.5 | 16.6 | 9.5 | 14.0 | 14.2 | top, guide |  |
| 13 | Star of Mystaria (12103) | 13.2 |  |  |  | 13.2 | 29.9 | 8.0 | 10.3 | 8.2 | 9.9 | 11.2 | top |  |
| 14 | Everstaring Abomination Eye (284097) | 16.9 |  |  |  | 16.9 | 29.5 | 12.4 | 14.2 | 11.6 | 14.2 | 15.5 | top |  |
| 15 | Beads of Ogre Might (22150) | 15.8 |  |  |  | 15.8 | 29.1 | 11.8 | 13.5 | 11.8 | 13.6 | 14.4 | top, guide |  |
| 16 | Eskhandar's Collar (18205) | 20.1 |  |  | 3.0 | 23.1 | 28.1 | 19.4 | 26.1 | 24.9 | 25.1 | 22.5 | top |  |
| 17 | Verek's Collar (11755) | 21.4 |  |  |  | 21.4 | 28.0 | 17.8 | 22.1 | 21.4 | 25.2 | 27.2 | top |  |
| 18 | Scout's Medallion (19534) | 21.6 |  |  |  | 21.6 | 25.8 | 20.1 | 27.9 | 17.0 | 25.1 | 24.6 | top |  |
| 19 | Riptide Pendant (278933) | 21.7 |  |  |  | 21.7 | 27.4 | 18.3 | 24.9 | 24.2 | 24.4 | 21.6 | top |  |
| 20 | Artifact Seeker's Pendant (277202) | 23.1 |  |  |  | 23.1 | 25.5 | 21.9 | 25.8 | 19.0 | 25.1 | 25.0 | top |  |
| 21 | Whisperchain Amulet (278453) | 19.6 |  |  |  | 19.6 | 25.4 | 15.0 | 21.6 | 21.4 | 21.2 | 19.6 | top |  |
| 22 | Medallion of Grand Marshal Morris (13091) | 17.9 |  |  |  | 17.9 | 25.1 | 14.2 | 17.1 | 18.4 | 20.7 | 23.4 | top, guide |  |
| 25 | Prismatic Pendant of Eluding (12048, suffix 1772) | 16.8 |  |  |  | 16.8 | 23.8 | 13.9 | 22.1 | 16.0 | 21.9 | 22.4 | top |  |
| 25 | Prismatic Pendant of the Beast (12048, suffix 990309) | 18.7 |  |  |  | 18.7 | 20.7 | 17.7 | 21.1 | 15.2 | 20.4 | 20.4 | top |  |
| 25 | Prismatic Pendant of the Monkey (12048, suffix 612) | 18.2 |  |  |  | 18.2 | 21.2 | 16.9 | 22.6 | 14.3 | 20.6 | 20.4 | top |  |
| 26 | Shockseed Amulet (278546) | 18.0 |  |  |  | 18.0 | 23.4 | 14.0 | 20.1 | 19.6 | 19.7 | 17.1 | top |  |
| 27 | Jungle Necklace of Eluding (12046, suffix 1769) | 15.9 |  |  |  | 15.9 | 22.6 | 13.1 | 20.9 | 15.3 | 20.8 | 21.4 | top |  |
| 28 | Woven Ivy Necklace (19159) | 19.1 |  |  |  | 19.1 | 21.8 | 18.1 | 22.6 | 15.6 | 21.4 | 21.1 | top |  |
| 29 | Scout's Medallion (19535) | 17.3 |  |  |  | 17.3 | 20.6 | 16.1 | 22.2 | 13.6 | 20.1 | 19.6 | top |  |
| 30 | Mark of Captivity (287024) | 18.3 |  |  |  | 18.3 | 21.9 | 16.0 | 17.4 | 17.1 | 19.6 | 21.1 | top |  |
| 33 | Sunprism Pendant (20649) | 16.4 |  |  |  | 16.4 | 19.8 | 15.2 | 21.4 | 12.9 | 19.1 | 18.8 | top |  |
| 34 | Vermilion Necklace of the Monkey (12027, suffix 611) | 17.4 |  |  |  | 17.4 | 20.1 | 16.1 | 21.3 | 13.6 | 19.6 | 19.4 | top |  |
| 35 | Granite Necklace of the Monkey (12036, suffix 611) | 17.4 |  |  |  | 17.4 | 20.1 | 16.1 | 21.3 | 13.6 | 19.6 | 19.4 | top |  |
| 38 | Conqueror's Medallion (12059) | 18.2 |  |  |  | 18.2 | 19.9 | 17.5 | 19.9 | 15.3 | 19.8 | 19.6 | top |  |
| 47 | Abyssal War Beads (20695) | 16.9 |  |  |  | 16.9 | 16.6 | 16.1 | 15.8 | 13.8 | 16.6 | 17.1 | top |  |
| 49 | Mark of Fordring (15411) | 10.2 |  |  |  | 10.2 | 15.7 | 7.2 | 14.0 | 14.6 | 12.6 | 9.5 | guide |  |
| 50 | Will of the Martyr (17044) | 14.2 |  |  |  | 14.2 | 14.3 | 13.8 | 13.4 | 12.2 | 14.2 | 14.4 | guide |  |
| 71 | Lei of Lilies (1315) | 8.8 |  |  |  | 8.8 | 8.6 | 8.3 | 8.2 | 6.8 | 8.6 | 9.0 | unvalued: unmodelled use |  |

## shoulder (43 of 1782 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 85.7 |  |  |  | 85.7 | 96.7 | 80.5 | 91.7 | 75.4 | 92.2 | 95.0 | top |  |
| 2 | Pauldrons of Glory (280909) | 80.4 |  |  | 4.8 | 85.2 | 92.5 | 80.2 | 86.5 | 74.6 | 88.6 | 91.8 | top, current: Battleplate of Glory: 3 piece bonus not modelled | yes |
| 3 | Pit Lord Pauldrons (278613) | 79.8 |  |  |  | 79.8 | 90.0 | 75.4 | 81.8 | 71.2 | 83.1 | 87.6 | top |  |
| 4 | Shoulders of Glory (280903) | 77.4 |  |  | 3.6 | 81.0 | 85.5 | 78.3 | 88.5 | 67.8 | 85.8 | 85.5 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 5 | Defiler's Plate Spaulders (20212) | 68.3 |  |  | 3.9 | 72.2 | 72.8 | 69.2 | 78.9 | 59.5 | 78.2 | 76.7 | top |  |
| 6 | Pauldrons of Glory (273950) | 68.3 |  |  | 4.8 | 73.2 | 78.8 | 68.8 | 73.9 | 64.1 | 76.2 | 78.8 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 7 | Shoulders of Glory (273946) | 67.8 |  |  | 3.6 | 71.5 | 75.4 | 69.0 | 77.8 | 59.9 | 75.4 | 75.3 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 8 | Drake Root Pauldrons (278394) | 67.3 |  |  |  | 67.3 | 67.3 | 64.4 | 73.8 | 54.9 | 73.3 | 71.6 | top |  |
| 9 | Pauldrons of Shattered Summits (278915) | 55.5 |  |  |  | 55.5 | 73.4 | 45.9 | 59.5 | 52.7 | 58.8 | 53.9 | top |  |
| 10 | Doomwarden Spaulders (278987) | 59.0 |  |  |  | 59.0 | 71.0 | 54.6 | 59.5 | 53.9 | 61.2 | 66.3 | top |  |
| 11 | Defiler's Lamellar Spaulders (20184) | 63.9 |  |  |  | 63.9 | 64.7 | 61.1 | 70.9 | 52.1 | 70.0 | 68.3 | top |  |
| 12 | Darkspear Epaulets (272106) | 55.2 |  |  |  | 55.2 | 65.3 | 49.0 | 70.8 | 49.0 | 64.4 | 59.9 | top |  |
| 13 | Pauldrons of Heroism (226867) | 61.5 |  |  | 3.0 | 64.5 | 66.9 | 60.3 | 67.9 | 54.7 | 69.8 | 70.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 14 | Spaulders of the King's Hunt (278410) | 52.6 |  |  |  | 52.6 | 69.3 | 45.8 | 58.4 | 39.6 | 55.1 | 54.9 | top |  |
| 15 | Darkspear Spaulders (272108) | 63.0 |  |  |  | 63.0 | 63.1 | 57.5 | 65.3 | 55.9 | 66.4 | 63.5 | top |  |
| 16 | Mantle of the Greatstag (278212) | 55.9 |  |  |  | 55.9 | 65.8 | 49.9 | 59.0 | 49.8 | 62.1 | 64.7 | top |  |
| 17 | Spaulders of Heroism (226858) | 58.2 |  |  | 3.0 | 61.2 | 60.5 | 58.5 | 65.7 | 49.9 | 65.5 | 64.5 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 18 | Spaulders of Valor (16733) | 56.3 |  |  | 3.5 | 59.8 | 61.4 | 56.1 | 62.9 | 50.5 | 64.5 | 64.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Darkspear Pauldrons (272105) | 46.8 |  |  |  | 46.8 | 58.3 | 41.0 | 62.3 | 42.4 | 55.5 | 51.3 | top |  |
| 20 | Defiler's Chain Pauldrons (20158) | 49.0 |  |  | 3.9 | 52.9 | 55.6 | 50.0 | 61.0 | 42.4 | 58.1 | 57.1 | top |  |
| 21 | Pauldrons of Zin-Azshari (278526) | 58.1 |  |  |  | 58.1 | 59.2 | 56.6 | 59.5 | 49.0 | 59.3 | 60.6 | top |  |
| 22 | Lightforge Spaulders (16729) | 50.4 |  |  | 0.9 | 51.4 | 60.5 | 46.0 | 51.2 | 40.0 | 51.7 | 51.8 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Defiler's Leather Shoulders (20194) | 49.0 |  |  | 3.9 | 52.9 | 56.0 | 50.4 | 60.0 | 43.5 | 57.8 | 56.7 | top |  |
| 24 | Spaulders of Lost Paths (278421) | 43.6 |  |  |  | 43.6 | 60.0 | 37.5 | 49.6 | 32.5 | 46.0 | 45.2 | top |  |
| 25 | Stockade Pauldrons (14552) | 53.8 |  |  |  | 53.8 | 56.4 | 48.2 | 52.2 | 46.4 | 57.3 | 59.8 | top |  |
| 26 | Darkspear Mantle (272107) | 55.2 |  |  |  | 55.2 | 54.8 | 49.6 | 57.8 | 48.5 | 58.0 | 55.2 | top |  |
| 27 | Ebonsteel Spaulders (12557) | 53.7 |  |  |  | 53.7 | 51.5 | 51.2 | 57.0 | 42.9 | 57.2 | 56.2 | top, guide |  |
| 28 | Mantle of Desire (278968) | 48.8 |  |  |  | 48.8 | 48.6 | 47.1 | 50.2 | 47.2 | 56.4 | 51.2 | top |  |
| 37 | Sentinel's Pauldrons (250577) | 46.0 |  |  |  | 46.0 | 50.1 | 41.2 | 44.9 | 41.3 | 49.9 | 52.1 | guide |  |
| 38 | Savage Gladiator Shoulders (277117) | 37.2 |  |  | 3.7 | 41.0 | 51.9 | 36.0 | 38.2 | 32.5 | 39.4 | 40.2 | guide |  |
| 56 | Truestrike Shoulders (12927) | 27.8 |  |  |  | 27.8 | 46.4 | 21.6 | 24.4 | 20.4 | 24.6 | 25.8 | guide |  |
| 58 | Shadowcraft Spaulders (16708) | 34.3 |  |  | 2.5 | 36.8 | 44.5 | 33.8 | 45.9 | 29.2 | 41.8 | 40.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Beaststalker's Mantle (16679) | 38.1 |  |  | 2.5 | 40.5 | 41.0 | 38.3 | 44.5 | 32.2 | 43.5 | 43.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Spaulders of Containment (287022) | 39.2 |  |  |  | 39.2 | 42.9 | 38.1 | 40.2 | 33.4 | 39.0 | 41.1 | guide |  |
| 71 | Imperial Plate Shoulders (12428) | 34.4 |  |  | 6.3 | 40.7 | 37.7 | 39.5 | 40.1 | 34.5 | 42.0 | 41.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 79 | Stormshroud Shoulders (15058) | 31.8 |  |  | 1.4 | 33.2 | 41.1 | 26.9 | 37.6 | 34.4 | 38.2 | 36.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 123 | Pauldrons of Elements (16669) | 28.9 |  |  | 0.9 | 29.8 | 27.8 | 28.4 | 28.4 | 24.1 | 30.3 | 30.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Defias Enforcer's Shoulderpads (276741) | 25.2 |  |  |  | 25.2 | 26.8 | 22.8 | 26.2 | 23.4 | 26.4 | 25.1 | unvalued: set not in the sim |  |
| 177 | Wildheart Spaulders (16718) | 14.5 |  |  | 2.5 | 16.9 | 15.6 | 16.2 | 16.4 | 13.7 | 17.0 | 17.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Dreadmist Mantle (16701) | 15.7 |  |  | 0.9 | 16.6 | 15.7 | 15.8 | 15.8 | 13.1 | 16.4 | 16.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 205 | Magister's Mantle (16689) | 8.6 |  |  | 0.9 | 9.6 | 8.8 | 9.1 | 9.2 | 7.7 | 9.6 | 9.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 208 | Devout Mantle (16695) | 6.8 |  |  | 0.9 | 7.8 | 7.1 | 7.5 | 7.5 | 6.2 | 7.8 | 7.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Twilight Cultist Mantle (20406) | 3.0 |  |  |  | 3.0 | 2.5 | 2.9 | 3.0 | 2.4 | 3.1 | 3.0 | unvalued: set not in the sim |  |

## back (32 of 1115 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 33.7 |  |  |  | 33.7 | 55.4 | 27.1 | 39.0 | 24.6 | 35.0 | 35.2 | top, current | yes |
| 2 | Cloak of the Verdant Conclave (278446) | 39.5 |  |  |  | 39.5 | 53.5 | 36.8 | 41.9 | 37.9 | 40.7 | 45.9 | top |  |
| 3 | Regent's Veil (278550) | 34.3 |  |  |  | 34.3 | 49.6 | 28.1 | 31.0 | 27.7 | 33.0 | 35.5 | top |  |
| 4 | Cloak of the Unerring (278412) | 31.6 |  |  |  | 31.6 | 46.7 | 26.9 | 32.2 | 24.9 | 31.6 | 32.0 | top |  |
| 5 | Eskhandar's Pelt (18204) | 25.2 |  |  | 3.0 | 28.1 | 45.8 | 20.8 | 29.5 | 27.2 | 27.9 | 26.1 | top |  |
| 6 | Shifting Cloak (18511) | 33.1 |  |  |  | 33.1 | 41.9 | 29.2 | 41.7 | 28.8 | 40.0 | 40.4 | top, guide |  |
| 7 | Stalwart Cloak (272415) | 24.2 |  |  |  | 24.2 | 35.8 | 19.5 | 21.6 | 17.3 | 21.8 | 22.9 | top, guide |  |
| 8 | Phantom Commander Cloak (278259) | 24.1 |  |  |  | 24.1 | 30.6 | 22.4 | 34.5 | 19.6 | 29.9 | 28.4 | top |  |
| 9 | Howler's Furs (272414) | 19.8 |  |  |  | 19.8 | 32.6 | 15.7 | 17.4 | 15.1 | 17.6 | 18.4 | top, guide |  |
| 10 | Shroud of Bygone Thrones (278514) | 27.2 |  |  |  | 27.2 | 30.4 | 25.9 | 31.6 | 22.6 | 30.4 | 29.9 | top |  |
| 11 | Astral Veil (278539) | 17.4 |  |  |  | 17.4 | 31.0 | 12.7 | 14.8 | 11.8 | 14.7 | 15.9 | top |  |
| 12 | Shadow Prowler's Cloak (22269) | 23.9 |  |  |  | 23.9 | 28.1 | 22.2 | 30.6 | 18.9 | 27.7 | 27.0 | top, guide |  |
| 13 | Decayer's Drape (278270) | 16.6 |  |  |  | 16.6 | 30.1 | 12.1 | 12.8 | 11.8 | 14.1 | 14.8 | top |  |
| 14 | Drape of the Black Thorn (278215) | 25.5 |  |  |  | 25.5 | 30.1 | 21.6 | 28.4 | 26.4 | 27.6 | 25.1 | top |  |
| 15 | Stoneskin Gargoyle Cape (13397) | 27.0 |  |  |  | 27.0 | 28.6 | 25.6 | 29.9 | 21.9 | 29.2 | 29.0 | top, guide |  |
| 16 | Redoubt Cloak (18495) | 23.8 |  |  |  | 23.8 | 28.1 | 20.5 | 22.6 | 21.6 | 25.6 | 27.9 | top, guide |  |
| 17 | Predator's Shroud (287044) | 24.2 |  |  |  | 24.2 | 26.2 | 22.8 | 27.4 | 19.4 | 26.2 | 26.1 | top |  |
| 18 | Fel Cape (279269) | 22.3 |  |  |  | 22.3 | 26.4 | 18.2 | 25.1 | 22.8 | 24.1 | 21.8 | top, guide |  |
| 19 | The Emperor's New Cape (11930) | 23.1 |  |  |  | 23.1 | 24.7 | 21.7 | 25.8 | 18.1 | 24.8 | 24.9 | top |  |
| 20 | Pale Moon Cloak (18734) | 20.9 |  |  |  | 20.9 | 25.6 | 18.4 | 18.5 | 17.4 | 20.3 | 21.4 | top |  |
| 21 | Cape of the Black Baron (13340) | 18.6 |  |  |  | 18.6 | 23.1 | 17.6 | 25.5 | 15.7 | 22.6 | 21.5 | top |  |
| 22 | Drape of the Black March (278917) | 18.2 |  |  |  | 18.2 | 25.1 | 13.1 | 23.6 | 22.4 | 21.4 | 17.3 | top |  |
| 23 | Blisterbane Wrap (12552) | 19.0 |  |  |  | 19.0 | 23.7 | 17.2 | 25.0 | 15.4 | 22.6 | 22.1 | top |  |
| 24 | Chromatic Cloak (18509) | 20.7 |  |  |  | 20.7 | 25.0 | 15.0 | 19.9 | 22.1 | 21.7 | 19.5 | top |  |
| 25 | Cloak of the Tidemistress (276737) | 19.1 |  |  |  | 19.1 | 24.4 | 16.4 | 17.4 | 14.1 | 17.9 | 18.6 | guide |  |
| 26 | Deathguard's Cloak (20068) | 22.6 |  |  |  | 22.6 | 23.9 | 21.7 | 24.1 | 19.0 | 24.0 | 23.8 | top |  |
| 27 | Master's Cloak of the Monkey (10249, suffix 611) | 19.4 |  |  |  | 19.4 | 21.7 | 18.1 | 23.3 | 15.2 | 21.6 | 21.4 | top |  |
| 28 | Masterwork Cape of the Monkey (10267, suffix 611) | 19.4 |  |  |  | 19.4 | 21.7 | 18.1 | 23.3 | 15.2 | 21.6 | 21.4 | top |  |
| 31 | Cloak of Wild Majesty (280205) | 18.4 |  |  |  | 18.4 | 21.1 | 16.8 | 18.9 | 19.9 | 22.8 | 19.6 | top |  |
| 32 | Bloodmoon Cloak (12967) | 20.9 |  |  |  | 20.9 | 22.2 | 18.6 | 19.8 | 17.9 | 21.4 | 22.8 | top |  |
| 39 | Horseman's Unyielding Shroud (284100) | 18.6 |  |  | 2.9 | 21.4 | 21.1 | 20.8 | 20.6 | 18.4 | 21.5 | 21.7 | top |  |
| 41 | Phantasmal Cloak (18689) | 20.7 |  |  |  | 20.7 | 20.0 | 20.1 | 20.1 | 17.4 | 21.4 | 21.4 | top |  |

## chest (47 of 2475 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Glory (280902) | 99.7 |  |  | 3.6 | 103.3 | 130.7 | 93.8 | 102.7 | 83.7 | 100.5 | 103.5 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Chestguard of Glory (280908) | 103.0 |  |  | 4.8 | 107.8 | 124.3 | 96.8 | 107.5 | 90.0 | 112.6 | 113.9 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 3 | Warden's Resolve (278979) | 115.2 |  |  |  | 115.2 | 121.0 | 107.2 | 114.3 | 101.5 | 122.0 | 123.0 | top |  |
| 4 | Scarletfang Vest (278935) | 64.2 |  |  |  | 64.2 | 106.2 | 54.0 | 80.2 | 49.8 | 68.5 | 69.8 | top |  |
| 5 | Dynastic Breastplate (279486) | 82.2 |  |  |  | 82.2 | 101.0 | 70.3 | 84.5 | 73.1 | 84.8 | 80.7 | top |  |
| 6 | Chestguard of Heroism (226872) | 89.3 |  |  | 3.0 | 92.3 | 96.7 | 85.8 | 95.8 | 78.8 | 99.8 | 101.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Breastplate of Heroism (226862) | 83.6 |  |  | 3.0 | 86.5 | 97.9 | 79.5 | 89.3 | 69.2 | 89.5 | 89.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Warplate of Burden (278452) | 82.9 |  |  |  | 82.9 | 89.5 | 77.3 | 97.2 | 75.2 | 94.5 | 88.2 | top |  |
| 9 | Breastplate of the Chromatic Flight (12895) | 89.2 |  |  |  | 89.2 | 91.1 | 82.8 | 92.1 | 74.5 | 96.1 | 95.8 | top, guide |  |
| 10 | Ironoak Breastplate (278207) | 87.9 |  |  |  | 87.9 | 89.0 | 80.8 | 85.3 | 74.5 | 92.5 | 95.3 | top |  |
| 11 | Convergence Plate (278500) | 86.6 |  |  |  | 86.6 | 86.6 | 84.1 | 87.8 | 72.5 | 88.5 | 89.9 | top |  |
| 12 | Cuirass of the Broken Oath (278275) | 72.9 |  |  |  | 72.9 | 84.1 | 64.3 | 89.8 | 65.5 | 83.2 | 77.3 | top |  |
| 13 | Tunic of the Restless (278449) | 64.5 |  |  |  | 64.5 | 89.3 | 55.2 | 74.0 | 49.4 | 68.8 | 69.1 | top |  |
| 14 | Vest of the Lightless Sky (278509) | 62.3 |  |  |  | 62.3 | 87.4 | 51.9 | 73.7 | 58.2 | 68.8 | 64.0 | top |  |
| 15 | Breastplate of Bloodthirst (12757) | 64.8 |  |  |  | 64.8 | 85.2 | 58.0 | 75.0 | 51.4 | 70.4 | 69.6 | top |  |
| 16 | Ornate Adamantium Breastplate (15413) | 76.6 |  |  |  | 76.6 | 76.8 | 70.5 | 75.0 | 65.3 | 81.4 | 83.2 | top, guide |  |
| 17 | Warrior's Embrace (10845) | 69.8 |  |  |  | 69.8 | 78.5 | 61.2 | 73.3 | 62.2 | 78.8 | 81.8 | top |  |
| 18 | Deathbone Chestplate (14624) | 67.0 |  |  | 4.2 | 71.1 | 77.7 | 63.0 | 69.6 | 64.1 | 77.2 | 81.0 | top |  |
| 19 | Dreambound Husk (278429) | 68.9 |  |  |  | 68.9 | 80.9 | 62.9 | 73.2 | 63.0 | 77.4 | 79.4 | top |  |
| 20 | Dawn Armor (252483) | 52.1 |  |  |  | 52.1 | 79.7 | 42.4 | 71.1 | 45.3 | 61.4 | 56.8 | top, guide |  |
| 21 | Kromcrush's Chestplate (18503) | 72.8 |  |  |  | 72.8 | 73.8 | 67.1 | 71.6 | 63.1 | 78.0 | 79.5 | top |  |
| 22 | Enchanted Thorium Breastplate (12618) | 72.5 |  |  |  | 72.5 | 73.3 | 66.8 | 70.7 | 61.9 | 76.8 | 78.7 | top, guide |  |
| 23 | Warhide Vest (278973) | 66.0 |  |  |  | 66.0 | 70.0 | 62.0 | 78.1 | 51.9 | 73.7 | 72.0 | top |  |
| 24 | Furbolg Rib Protector (280084) | 55.8 |  |  |  | 55.8 | 78.0 | 47.4 | 61.3 | 41.5 | 57.5 | 57.6 | top |  |
| 25 | Breastplate of Valor (16730) | 70.0 |  |  | 3.5 | 73.5 | 70.8 | 70.4 | 76.7 | 59.9 | 77.7 | 76.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Savage Gladiator Chain (11726) | 62.0 |  |  | 3.7 | 65.8 | 74.7 | 58.6 | 77.0 | 62.3 | 73.6 | 68.2 | top, guide |  |
| 28 | Onyxia Scale Breastplate (15141) | 66.8 |  |  |  | 66.8 | 70.9 | 60.2 | 74.7 | 59.4 | 73.8 | 69.0 | top |  |
| 30 | Exalted Harness of the Beast (14975, suffix 990594) | 64.3 |  |  |  | 64.3 | 62.4 | 61.2 | 68.7 | 51.3 | 68.7 | 67.5 | top |  |
| 31 | Enriched Thorium Breastplate (250595) | 66.0 |  |  |  | 66.0 | 66.2 | 60.2 | 64.2 | 55.5 | 69.5 | 71.7 | top |  |
| 35 | General's Ceremonial Plate (12970) | 67.5 |  |  |  | 67.5 | 59.7 | 64.2 | 65.8 | 52.5 | 68.7 | 68.5 | top |  |
| 39 | Burnished Pridescales (280073) | 59.1 |  |  |  | 59.1 | 67.0 | 53.5 | 56.5 | 46.5 | 58.8 | 58.9 | guide |  |
| 42 | Shadowcraft Tunic (16721) | 47.0 |  |  | 2.5 | 49.4 | 65.8 | 43.6 | 59.1 | 38.2 | 54.0 | 53.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Beaststalker's Tunic (16674) | 54.5 |  |  | 2.5 | 57.0 | 60.0 | 54.0 | 65.7 | 46.1 | 63.0 | 61.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Lightforge Breastplate (16726) | 60.8 |  |  | 0.9 | 61.7 | 58.5 | 57.9 | 62.5 | 52.5 | 64.5 | 62.5 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Imperial Plate Chest (12422) | 52.0 |  |  | 6.3 | 58.4 | 53.9 | 56.5 | 57.5 | 48.9 | 60.2 | 59.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 79 | Bloodmail Hauberk (14611) | 45.6 |  |  | 3.8 | 49.4 | 50.6 | 45.6 | 49.8 | 43.2 | 53.2 | 54.1 | set partner |  |
| 85 | Defias Enforcer's Chest (287020) | 42.5 |  |  |  | 42.5 | 48.1 | 40.4 | 51.9 | 35.0 | 48.7 | 47.3 | unvalued: set not in the sim |  |
| 123 | Stormshroud Armor (15056) | 28.6 |  |  | 1.4 | 30.1 | 43.2 | 21.2 | 39.1 | 37.6 | 37.5 | 32.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 140 | Cadaverous Armor (14637) | 33.0 |  |  | 2.8 | 35.8 | 37.0 | 34.0 | 35.6 | 32.3 | 38.0 | 38.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 162 | Vest of Elements (16666) | 31.2 |  |  | 0.9 | 32.1 | 29.0 | 30.6 | 30.8 | 25.4 | 32.6 | 32.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 169 | Dragonscale Breastplate (8367) | 30.6 |  |  |  | 30.6 | 27.3 | 26.9 | 26.9 | 25.2 | 30.8 | 29.4 | unvalued: unmodelled use |  |
| 210 | Dreadmist Robe (16700) | 23.2 |  |  | 0.9 | 24.2 | 23.5 | 22.7 | 22.0 | 19.1 | 23.8 | 24.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 217 | Wildheart Vest (16706) | 20.6 |  |  | 2.5 | 23.0 | 21.1 | 21.9 | 22.2 | 18.4 | 23.1 | 23.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 243 | The Postmaster's Tunic (13388) | 15.9 |  |  | 1.8 | 17.8 | 16.6 | 16.9 | 16.9 | 14.1 | 17.6 | 18.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 246 | Devout Robe (16690) | 16.1 |  |  | 0.9 | 17.1 | 15.8 | 16.1 | 16.2 | 13.4 | 16.9 | 17.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 254 | Magister's Robes (16688) | 12.6 |  |  | 0.9 | 13.5 | 12.4 | 12.8 | 12.9 | 10.7 | 13.5 | 13.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 286 | Twilight Cultist Robe (20407) | 4.0 |  |  |  | 4.0 | 3.3 | 3.8 | 4.0 | 3.1 | 4.2 | 4.0 | unvalued: set not in the sim |  |

## wrist (39 of 1551 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Destructive Bindings (278948) | 41.3 |  |  |  | 41.3 | 62.4 | 35.0 | 45.0 | 38.4 | 47.1 | 43.4 | top |  |
| 2 | Nightwarden Bindings (278977) | 37.9 |  |  |  | 37.9 | 62.0 | 30.4 | 43.2 | 27.6 | 39.0 | 39.3 | top |  |
| 3 | Kindred Bands (278499) | 42.9 |  |  |  | 42.9 | 59.5 | 36.8 | 49.0 | 32.2 | 45.4 | 45.1 | top, current | yes |
| 4 | Vambraces of Bound Spirit (278445) | 50.0 |  |  |  | 50.0 | 54.0 | 46.0 | 50.8 | 46.0 | 54.4 | 58.0 | top |  |
| 5 | Dream Prison Shackles (278507) | 44.8 |  |  |  | 44.8 | 56.5 | 38.0 | 42.0 | 35.8 | 44.6 | 46.6 | top |  |
| 6 | Armplates of Dominion (278685) | 48.4 |  |  |  | 48.4 | 52.2 | 47.5 | 50.0 | 42.2 | 49.3 | 50.9 | top |  |
| 7 | Stillwind's Bindings (278502) | 32.9 |  |  |  | 32.9 | 49.2 | 27.4 | 37.2 | 24.3 | 34.1 | 34.3 | top |  |
| 8 | Astral Bindings (278300) | 40.4 |  |  |  | 40.4 | 49.0 | 37.4 | 40.8 | 36.8 | 41.6 | 45.4 | top |  |
| 9 | Bracers of Borrowed Power (280211) | 43.5 |  |  |  | 43.5 | 43.5 | 41.7 | 47.0 | 35.8 | 47.0 | 46.1 | top |  |
| 10 | Bearclaw Bracers (278322) | 42.1 |  |  |  | 42.1 | 44.6 | 37.8 | 45.2 | 39.9 | 45.5 | 42.4 | top |  |
| 11 | Berserker Bracers (19578) | 41.3 |  |  |  | 41.3 | 41.5 | 39.8 | 44.4 | 34.5 | 44.8 | 43.8 | top |  |
| 12 | Wristguards of Heroism (226865) | 38.9 |  |  | 3.0 | 41.9 | 42.4 | 39.2 | 42.2 | 35.5 | 44.2 | 44.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 13 | Bracers of Royal Authority (278549) | 38.7 |  |  |  | 38.7 | 43.2 | 36.0 | 37.3 | 32.0 | 39.3 | 39.1 | top |  |
| 14 | Bracers of Heroism (226863) | 36.5 |  |  | 3.0 | 39.5 | 38.6 | 38.0 | 41.0 | 32.8 | 41.7 | 41.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Battleborn Armbraces (12936) | 25.7 |  |  |  | 25.7 | 41.4 | 18.3 | 27.9 | 24.1 | 26.1 | 23.6 | top, guide |  |
| 16 | Spike Crested Bracers (280061) | 31.4 |  |  |  | 31.4 | 40.7 | 26.9 | 29.1 | 23.9 | 29.8 | 30.4 | top, guide |  |
| 17 | Forest Stalker's Bracers (19587) | 32.4 |  |  |  | 32.4 | 37.6 | 30.7 | 40.6 | 26.8 | 37.6 | 36.5 | top |  |
| 18 | Gargantuan Wristguards (280010) | 32.4 |  |  |  | 32.4 | 40.2 | 28.2 | 30.2 | 24.9 | 31.1 | 31.6 | top, guide |  |
| 19 | Vigorsteel Vambraces (13951) | 37.1 |  |  |  | 37.1 | 40.2 | 34.1 | 38.8 | 28.6 | 38.4 | 38.5 | top |  |
| 20 | Bracers of Valor (16735) | 33.7 |  |  | 3.5 | 37.2 | 37.2 | 35.1 | 37.7 | 31.4 | 39.2 | 39.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Slashclaw Bracers (13211) | 25.5 |  |  |  | 25.5 | 39.1 | 20.6 | 26.4 | 18.5 | 25.1 | 25.4 | top, guide |  |
| 22 | Deepwell Armguards (278657) | 33.9 |  |  |  | 33.9 | 34.2 | 31.6 | 34.4 | 32.1 | 39.0 | 35.4 | top |  |
| 23 | Scarlet Forgemaster's Bindings (284091) | 34.1 |  |  |  | 34.1 | 34.5 | 32.2 | 38.5 | 26.8 | 37.2 | 36.5 | top |  |
| 24 | Sentinel's Wristguards (250582) | 33.6 |  |  |  | 33.6 | 37.5 | 29.9 | 32.6 | 30.4 | 36.5 | 38.5 | top |  |
| 25 | Berserker Bracers (19580) | 35.4 |  |  |  | 35.4 | 35.6 | 34.1 | 38.1 | 29.6 | 38.4 | 37.5 | top |  |
| 26 | Blackmist Armguards (12966) | 24.8 |  |  |  | 24.8 | 37.8 | 19.7 | 21.4 | 18.8 | 22.4 | 23.9 | top |  |
| 27 | Beaststalker's Bindings (16681) | 27.4 |  |  | 2.5 | 29.9 | 32.9 | 28.1 | 36.3 | 24.1 | 33.8 | 32.9 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Fel Hardened Bracers (18754) | 33.9 |  |  |  | 33.9 | 33.9 | 31.8 | 33.0 | 29.1 | 35.8 | 36.2 | top |  |
| 33 | Black Steel Bindings (22205) | 32.5 |  |  |  | 32.5 | 32.5 | 31.1 | 35.1 | 26.6 | 35.1 | 34.5 | top, guide |  |
| 34 | Bracers of Unending Watch (278978) | 28.4 |  |  |  | 28.4 | 30.9 | 26.3 | 29.4 | 29.6 | 34.6 | 30.1 | top |  |
| 39 | Vambraces of the Sadist (13400) | 29.8 |  |  |  | 29.8 | 32.5 | 25.8 | 33.2 | 29.5 | 32.6 | 29.6 | top, guide |  |
| 42 | Lightforge Bracers (16722) | 29.9 |  |  | 0.9 | 30.9 | 30.2 | 29.6 | 32.6 | 25.3 | 33.0 | 32.5 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Shadowcraft Bracers (16710) | 22.6 |  |  | 2.5 | 25.1 | 28.7 | 23.6 | 31.5 | 20.3 | 28.8 | 28.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Imperial Plate Bracers (12425) | 22.5 |  |  | 6.3 | 28.8 | 27.1 | 28.1 | 28.4 | 24.9 | 29.6 | 29.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 130 | Bindings of Elements (16671) | 15.4 |  |  | 0.9 | 16.4 | 18.8 | 14.6 | 15.4 | 12.5 | 15.8 | 16.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Dreadmist Bracers (16703) | 10.7 |  |  | 0.9 | 11.6 | 11.0 | 11.0 | 11.0 | 9.2 | 11.4 | 11.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Devout Bracers (16697) | 8.0 |  |  | 0.9 | 8.9 | 8.4 | 8.5 | 8.5 | 7.2 | 8.8 | 9.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Magister's Bindings (16683) | 7.8 |  |  | 0.9 | 8.7 | 8.7 | 8.2 | 7.7 | 7.1 | 8.6 | 8.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Wildheart Bracers (16714) | 5.8 |  |  | 2.5 | 8.2 | 7.9 | 8.2 | 8.2 | 7.5 | 8.7 | 8.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (49 of 1917 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Handguards of Glory (280905) | 71.5 |  |  | 4.8 | 76.4 | 81.4 | 70.5 | 78.5 | 66.8 | 82.9 | 83.8 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 2 | Gauntlets of Glory (280899) | 71.6 |  |  | 3.6 | 75.2 | 82.0 | 72.8 | 83.7 | 63.4 | 79.8 | 80.0 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Talons of the Iron Raven (279503) | 62.4 |  |  |  | 62.4 | 81.2 | 58.9 | 70.0 | 57.6 | 66.3 | 71.5 | top |  |
| 4 | Gloves of Bitter Service (278464) | 53.6 |  |  |  | 53.6 | 79.3 | 45.5 | 52.0 | 48.2 | 54.3 | 59.4 | top |  |
| 5 | Great-Horn Gauntlets (278537) | 59.6 |  |  |  | 59.6 | 75.5 | 51.0 | 60.7 | 52.9 | 61.1 | 58.5 | top |  |
| 6 | Gauntlets of Glory (273945) | 62.6 |  |  | 3.6 | 66.3 | 72.4 | 64.2 | 73.7 | 56.0 | 70.1 | 70.5 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 7 | Handguards of Glory (273949) | 61.2 |  |  | 4.8 | 66.0 | 69.9 | 61.1 | 67.8 | 57.6 | 71.5 | 72.1 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 8 | Handguards of Heroism (226870) | 57.6 |  |  | 3.0 | 60.5 | 65.2 | 54.9 | 60.5 | 54.0 | 65.9 | 68.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Suffocating Gauntlets (278418) | 59.1 |  |  |  | 59.1 | 61.3 | 55.2 | 62.1 | 62.0 | 67.6 | 65.4 | top |  |
| 10 | Mooncrusher Handguards (278924) | 56.7 |  |  |  | 56.7 | 67.3 | 52.8 | 57.2 | 51.5 | 59.0 | 63.5 | top |  |
| 11 | Heavy Thorium Gauntlets (279264) | 59.2 |  |  |  | 59.2 | 64.8 | 53.7 | 58.0 | 54.0 | 64.6 | 67.0 | top, guide |  |
| 12 | Huntmaster's Gauntlets (278277) | 60.0 |  |  |  | 60.0 | 62.6 | 58.6 | 61.4 | 51.4 | 61.2 | 62.9 | top |  |
| 13 | Raider Gauntlets (272095) | 57.9 |  |  |  | 57.9 | 58.1 | 55.9 | 62.1 | 48.4 | 62.8 | 61.4 | top |  |
| 14 | Gloves of Stolen Divinity (280209) | 47.4 |  |  |  | 47.4 | 58.2 | 42.1 | 60.6 | 44.2 | 55.6 | 51.4 | top |  |
| 15 | Voone's Vice Grips (13963) | 40.4 |  |  |  | 40.4 | 60.2 | 32.9 | 40.9 | 29.3 | 39.1 | 40.0 | top, guide |  |
| 16 | Songwood Grasps (278941) | 33.3 |  |  |  | 33.3 | 60.1 | 24.5 | 30.4 | 28.9 | 33.5 | 31.6 | top |  |
| 17 | Chillhowl's Dominion (279493) | 55.1 |  |  |  | 55.1 | 55.9 | 51.8 | 54.4 | 48.5 | 59.2 | 59.8 | top |  |
| 18 | Stronghold Gauntlets (12639) | 52.8 |  |  |  | 52.8 | 58.8 | 46.4 | 58.0 | 52.0 | 58.4 | 58.8 | top, guide |  |
| 19 | Raider Gloves (272099) | 47.3 |  |  |  | 47.3 | 54.5 | 44.6 | 58.8 | 38.5 | 54.4 | 53.0 | top |  |
| 20 | Longwatch Handguards (278205) | 42.0 |  |  |  | 42.0 | 52.9 | 36.5 | 58.2 | 38.8 | 51.3 | 46.4 | top |  |
| 21 | Godhunter Grips (278390) | 46.5 |  |  |  | 46.5 | 58.1 | 42.6 | 53.5 | 37.9 | 51.0 | 50.2 | top |  |
| 22 | Octofinger Gauntlets (280086) | 46.8 |  |  |  | 46.8 | 57.8 | 39.9 | 45.6 | 38.0 | 48.2 | 50.0 | top, guide |  |
| 23 | Legionmaster's Handgrips (278988) | 38.6 |  |  |  | 38.6 | 57.5 | 29.6 | 38.4 | 34.1 | 38.2 | 36.0 | top |  |
| 24 | Sentinel's Gloves (250552) | 49.5 |  |  |  | 49.5 | 54.5 | 44.2 | 48.2 | 44.5 | 53.7 | 56.2 | top |  |
| 25 | Felclaw Gauntlets (278655) | 46.8 |  |  |  | 46.8 | 50.4 | 43.9 | 55.9 | 36.7 | 52.4 | 51.2 | top |  |
| 26 | Mourning Handguards (279257) | 47.2 |  |  |  | 47.2 | 50.6 | 44.2 | 55.7 | 37.0 | 52.5 | 51.5 | top |  |
| 27 | Deathbone Gauntlets (14622) | 44.6 |  |  | 4.2 | 48.8 | 52.3 | 43.8 | 47.6 | 43.5 | 52.4 | 54.8 | top |  |
| 28 | Stonegrip Gauntlets (13072) | 48.1 |  |  |  | 48.1 | 52.2 | 43.3 | 47.0 | 43.1 | 52.2 | 54.4 | top |  |
| 29 | Force Imbued Gauntlets (18383) | 45.2 | 4.8 |  |  | 50.0 | 50.6 | 45.9 | 49.0 | 43.2 | 52.9 | 54.4 | top |  |
| 30 | Boneclenched Gauntlets (14525) | 49.1 |  |  |  | 49.1 | 51.1 | 45.4 | 48.0 | 43.2 | 52.6 | 54.0 | top |  |
| 31 | Raider Gauntlets (272096) | 49.2 |  |  |  | 49.2 | 49.6 | 47.5 | 53.1 | 41.1 | 53.5 | 52.3 | top |  |
| 32 | Gauntlets of Heroism (226861) | 45.9 |  |  | 3.0 | 48.9 | 51.0 | 44.5 | 52.0 | 46.2 | 52.5 | 49.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 35 | Gauntlets of Valor (16737) | 43.2 |  |  | 3.5 | 46.8 | 47.8 | 44.1 | 47.5 | 41.0 | 50.2 | 50.5 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Reiver Claws (13162) | 44.0 |  |  |  | 44.0 | 45.8 | 39.5 | 47.0 | 41.0 | 47.3 | 44.1 | guide |  |
| 68 | Imperial Plate Gauntlets (250589) | 33.2 |  |  | 6.3 | 39.5 | 36.8 | 38.3 | 38.9 | 33.5 | 40.6 | 40.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 72 | Beaststalker's Gloves (16676) | 32.0 |  |  | 2.5 | 34.5 | 36.4 | 32.5 | 40.2 | 27.6 | 38.1 | 37.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Savage Gladiator Grips (11730) | 33.0 |  |  | 3.7 | 36.8 | 37.5 | 35.0 | 40.0 | 30.1 | 39.4 | 38.9 | set partner |  |
| 82 | Shadowcraft Gloves (16712) | 30.0 |  |  | 2.5 | 32.5 | 35.9 | 30.9 | 38.2 | 27.1 | 36.4 | 35.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Bloodmail Gauntlets (14615) | 30.7 |  |  | 3.8 | 34.5 | 37.9 | 30.5 | 37.8 | 34.4 | 37.4 | 34.4 | set partner |  |
| 92 | Lightforge Gauntlets (16724) | 33.8 |  |  | 0.9 | 34.8 | 31.9 | 33.7 | 34.4 | 28.9 | 36.2 | 35.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Stormshroud Gloves (21278) | 16.6 |  |  | 1.4 | 18.0 | 35.2 | 10.9 | 20.1 | 18.4 | 18.0 | 15.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 115 | Dreadmist Wraps (16705) | 19.5 |  |  | 0.9 | 20.5 | 32.7 | 16.0 | 17.9 | 14.6 | 17.9 | 19.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Gauntlets of Elements (16672) | 19.6 |  |  | 0.9 | 20.6 | 30.3 | 16.6 | 18.7 | 14.9 | 18.9 | 19.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Edgemaster's Handguards (14551) | 20.0 |  | 4.7 |  | 24.7 | 28.6 | 24.4 | 26.8 | 22.1 | 24.4 | 26.1 | guide |  |
| 165 | Cadaverous Gloves (14640) | 22.9 |  |  | 2.8 | 25.6 | 24.9 | 25.1 | 25.0 | 22.4 | 26.2 | 26.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 200 | Gloves of Holy Might (867) | 11.8 |  |  |  | 11.8 | 16.2 | 8.5 | 15.7 | 15.2 | 14.2 | 11.1 | guide |  |
| 222 | Magister's Gloves (16684) | 9.8 |  |  | 0.9 | 10.7 | 10.0 | 10.2 | 10.2 | 8.5 | 10.7 | 10.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 223 | Devout Gloves (16692) | 9.8 |  |  | 0.9 | 10.7 | 10.0 | 10.2 | 10.2 | 8.5 | 10.7 | 10.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 233 | Wildheart Gloves (16717) | 5.4 |  |  | 2.5 | 7.8 | 7.0 | 7.6 | 7.8 | 6.7 | 8.1 | 7.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (44 of 1789 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Fallen World Girdle (278926) | 74.6 |  |  |  | 74.6 | 80.7 | 68.1 | 73.8 | 65.9 | 78.9 | 80.7 | top | yes |
| 2 | Cord of Ancient Burden (278497) | 59.0 |  |  |  | 59.0 | 74.5 | 52.1 | 69.5 | 52.5 | 69.2 | 70.8 | top |  |
| 3 | Belt of Fallen Kingdoms (278513) | 62.8 |  |  |  | 62.8 | 69.7 | 57.2 | 63.7 | 59.0 | 69.0 | 73.8 | top, current |  |
| 4 | Lover's Guile (278965) | 49.6 |  |  |  | 49.6 | 70.8 | 43.0 | 56.1 | 38.5 | 52.5 | 52.4 | top |  |
| 5 | Valiant's Waistguard (272403) | 56.0 |  |  |  | 56.0 | 60.2 | 53.2 | 66.4 | 45.6 | 63.2 | 61.4 | top, guide |  |
| 6 | Shattering Star Girdle (278303) | 57.6 |  |  |  | 57.6 | 65.8 | 50.8 | 59.2 | 51.5 | 59.9 | 57.4 | top |  |
| 7 | Rootbound Girdle (278240) | 52.4 |  |  |  | 52.4 | 65.6 | 44.5 | 49.0 | 42.0 | 52.2 | 54.6 | top |  |
| 8 | Darklash Girdle (278951) | 50.9 |  |  |  | 50.9 | 59.9 | 44.9 | 63.9 | 45.5 | 58.6 | 54.5 | top |  |
| 9 | Waistguard of Heroism (226866) | 53.5 |  |  | 3.0 | 56.5 | 60.0 | 52.2 | 57.5 | 49.4 | 61.0 | 62.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Moonsplitter Cord (278308) | 37.1 |  |  |  | 37.1 | 61.5 | 28.4 | 50.1 | 33.4 | 43.0 | 39.3 | top |  |
| 11 | Brigam Girdle (13142) | 46.2 |  |  |  | 46.2 | 56.3 | 41.0 | 43.4 | 36.1 | 45.1 | 45.7 | top, guide |  |
| 12 | Belt of Valor (16736) | 47.1 |  |  | 3.5 | 50.6 | 54.6 | 47.0 | 53.0 | 44.7 | 55.4 | 56.1 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Girdle of the Drowned (278424) | 46.0 |  |  |  | 46.0 | 55.8 | 40.9 | 43.4 | 36.1 | 45.1 | 45.5 | top |  |
| 14 | Belt of Endless Marches (278256) | 42.6 |  |  |  | 42.6 | 48.4 | 39.9 | 54.5 | 33.7 | 49.6 | 48.0 | top |  |
| 15 | Warbelt of the Wildlord (279497) | 45.1 |  |  |  | 45.1 | 54.0 | 41.0 | 42.6 | 36.9 | 44.8 | 45.2 | top |  |
| 16 | Belt of Heroism (226864) | 46.9 |  |  | 3.0 | 49.9 | 49.9 | 47.9 | 53.6 | 41.4 | 53.6 | 52.7 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 17 | Primeval Beast Girdle (278393) | 48.2 |  |  |  | 48.2 | 49.7 | 43.5 | 46.9 | 41.1 | 51.2 | 53.1 | top |  |
| 18 | Blackmaw Chain Belt (280067) | 44.6 |  |  |  | 44.6 | 51.9 | 40.1 | 53.0 | 37.8 | 51.8 | 52.0 | top |  |
| 19 | Handcrafted Mastersmith Girdle (13502) | 48.8 |  |  |  | 48.8 | 47.5 | 46.7 | 52.9 | 39.5 | 52.8 | 51.5 | top, guide |  |
| 20 | Sentinel's Waistguard (250572) | 46.4 |  |  |  | 46.4 | 51.2 | 41.7 | 45.2 | 42.1 | 50.5 | 52.6 | top, guide |  |
| 21 | Deathbone Girdle (14620) | 42.2 |  |  | 4.2 | 46.5 | 49.5 | 41.8 | 45.2 | 41.2 | 49.6 | 51.8 | top |  |
| 22 | Marksman's Girdle (22232) | 33.6 |  |  |  | 33.6 | 51.2 | 28.1 | 41.5 | 25.1 | 37.0 | 36.1 | top |  |
| 23 | Frost Giant Belt (279517) | 46.9 |  |  |  | 46.9 | 49.4 | 42.8 | 50.2 | 44.9 | 51.0 | 47.5 | top |  |
| 24 | Waistguard of the Inexorable (278944) | 46.7 |  |  |  | 46.7 | 43.2 | 45.1 | 45.8 | 38.5 | 48.4 | 48.0 | top |  |
| 25 | Worldbreaker Belt (278989) | 45.0 |  |  |  | 45.0 | 44.7 | 42.5 | 46.6 | 41.0 | 48.4 | 46.0 | top |  |
| 26 | Defiler's Plate Girdle (20204) | 40.7 |  |  | 3.9 | 44.5 | 47.0 | 40.5 | 48.0 | 43.0 | 48.2 | 44.8 | top |  |
| 27 | Waistguard of Hidden Splendor (278916) | 40.2 |  |  |  | 40.2 | 46.4 | 32.7 | 47.6 | 42.5 | 45.4 | 39.1 | top |  |
| 29 | Warder's Waistguard (250573) | 40.8 |  |  |  | 40.8 | 45.0 | 36.0 | 39.6 | 36.3 | 44.2 | 46.7 | top |  |
| 30 | Officer's Waistguard (250571) | 42.6 |  |  |  | 42.6 | 43.2 | 40.9 | 46.5 | 35.0 | 46.4 | 45.4 | guide |  |
| 38 | Bloodmail Belt (14614) | 35.5 |  |  | 3.8 | 39.2 | 41.4 | 37.6 | 44.1 | 32.9 | 43.0 | 42.1 | set partner |  |
| 50 | Omokk's Girth Restrainer (13959) | 37.7 |  |  |  | 37.7 | 40.1 | 33.6 | 41.1 | 36.5 | 41.1 | 37.8 | guide |  |
| 64 | Defiler's Chain Girdle (20150) | 31.2 |  |  | 3.9 | 35.1 | 38.5 | 31.1 | 38.2 | 35.0 | 37.8 | 34.7 | set partner |  |
| 69 | Shadowcraft Belt (16713) | 29.4 |  |  | 2.5 | 31.9 | 35.4 | 30.4 | 37.6 | 26.6 | 35.7 | 35.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Lightforge Belt (16723) | 32.5 |  |  | 0.9 | 33.5 | 37.2 | 30.6 | 32.0 | 26.7 | 33.4 | 33.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Imperial Plate Belt (12424) | 29.5 |  |  | 6.3 | 35.8 | 33.6 | 34.9 | 35.2 | 30.6 | 36.9 | 36.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 83 | Girdle of Extracted Answers (276742) | 34.5 |  |  |  | 34.5 | 31.9 | 33.2 | 33.6 | 28.2 | 35.5 | 35.4 | guide |  |
| 92 | Defiler's Leather Girdle (20190) | 26.0 |  |  | 3.9 | 29.9 | 33.9 | 26.2 | 33.2 | 31.1 | 32.5 | 29.4 | set partner |  |
| 93 | Beaststalker's Belt (16680) | 27.2 |  |  | 2.5 | 29.6 | 31.1 | 28.4 | 33.9 | 24.7 | 32.8 | 31.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Cadaverous Belt (14636) | 27.3 |  |  | 2.8 | 30.1 | 31.6 | 28.2 | 29.9 | 27.0 | 31.9 | 32.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 165 | Cord of Elements (16673) | 19.7 |  |  | 0.9 | 20.7 | 19.8 | 20.0 | 19.8 | 17.5 | 21.4 | 21.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Wildheart Belt (16716) | 12.8 |  |  | 2.5 | 15.2 | 14.1 | 14.5 | 14.7 | 12.3 | 15.2 | 15.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 194 | Dreadmist Belt (16702) | 11.6 |  |  | 0.9 | 12.5 | 12.0 | 11.8 | 11.6 | 9.9 | 12.3 | 12.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 213 | Magister's Belt (16685) | 8.0 |  |  | 0.9 | 8.9 | 8.6 | 8.4 | 8.3 | 7.2 | 8.9 | 9.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Devout Belt (16696) | 5.9 |  |  | 0.9 | 6.8 | 6.3 | 6.5 | 6.7 | 5.5 | 6.9 | 7.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (48 of 2136 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Legguards of Glory (280907) | 92.5 |  |  | 4.8 | 97.3 | 105.7 | 89.3 | 98.8 | 90.4 | 106.8 | 111.4 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 2 | Legplates of Glory (280901) | 93.5 |  |  | 3.6 | 97.1 | 110.5 | 89.4 | 102.1 | 77.8 | 101.6 | 99.7 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Mortal King Legguards (278486) | 96.3 |  |  |  | 96.3 | 108.1 | 90.2 | 109.1 | 86.1 | 103.9 | 101.8 | top |  |
| 4 | Talusguard Legplates (278920) | 99.1 |  |  |  | 99.1 | 106.7 | 92.7 | 101.1 | 94.6 | 108.2 | 107.0 | top |  |
| 5 | Outrider's Chain Leggings (22673) | 72.8 |  |  |  | 72.8 | 97.8 | 62.0 | 90.0 | 61.3 | 81.5 | 77.4 | top |  |
| 6 | Legguards of Glory (273948) | 78.3 |  |  | 4.8 | 83.2 | 90.6 | 76.3 | 84.7 | 77.7 | 91.3 | 95.5 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 7 | Legguards of Heroism (226868) | 86.4 |  |  | 3.0 | 89.3 | 93.2 | 83.5 | 88.5 | 78.7 | 94.2 | 95.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Legplates of Glory (273944) | 79.5 |  |  | 3.6 | 83.1 | 94.2 | 76.6 | 87.7 | 66.7 | 87.1 | 85.4 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 9 | Outrider's Plate Legguards (22651) | 80.0 |  |  |  | 80.0 | 93.2 | 70.8 | 80.6 | 69.5 | 82.2 | 79.5 | top |  |
| 10 | Legplates of Vigilance (22328) | 72.0 |  |  |  | 72.0 | 90.5 | 60.8 | 68.4 | 61.5 | 75.0 | 79.4 | top, guide |  |
| 11 | Greatbear Legguards (278958) | 74.2 |  |  |  | 74.2 | 90.1 | 68.5 | 80.6 | 66.3 | 80.5 | 84.7 | top |  |
| 12 | Dusksong Dungarees (278294) | 71.1 |  |  |  | 71.1 | 89.8 | 63.5 | 86.5 | 64.1 | 78.5 | 77.8 | top |  |
| 13 | Azerothium Legplates (279265) | 82.7 |  |  |  | 82.7 | 83.0 | 79.1 | 89.5 | 67.5 | 89.3 | 87.7 | top, guide |  |
| 14 | Legplates of Predatory Instinct (278411) | 73.4 |  |  |  | 73.4 | 87.6 | 65.7 | 69.5 | 57.8 | 72.3 | 72.8 | top |  |
| 15 | Titanic Leggings (22385) | 59.9 |  |  |  | 59.9 | 87.5 | 48.6 | 60.4 | 52.9 | 60.4 | 57.5 | top, guide |  |
| 16 | Legplates of Valor (16732) | 76.7 |  |  | 3.5 | 80.2 | 82.4 | 76.9 | 85.0 | 68.8 | 85.8 | 84.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Nightsaber Leggings (279488) | 64.3 |  |  |  | 64.3 | 83.3 | 56.8 | 73.5 | 48.9 | 68.5 | 68.5 | top |  |
| 18 | Cloudkeeper Legplates (14554) | 75.0 |  |  |  | 75.0 | 76.1 | 71.7 | 83.1 | 61.1 | 82.0 | 80.2 | top |  |
| 19 | Warmaster Legguards (12935) | 71.0 |  |  |  | 71.0 | 76.9 | 64.0 | 73.7 | 64.5 | 79.5 | 82.4 | top |  |
| 20 | Legguards of the Last Stand (278267) | 74.3 |  |  |  | 74.3 | 75.3 | 68.0 | 74.4 | 67.8 | 80.6 | 81.3 | top |  |
| 21 | Prestor's Stride (278553) | 65.3 |  |  |  | 65.3 | 81.2 | 57.2 | 72.0 | 49.6 | 69.2 | 68.2 | top |  |
| 22 | Outrider's Leather Pants (22740) | 65.3 |  |  |  | 65.3 | 75.9 | 58.4 | 80.3 | 56.6 | 74.1 | 70.2 | top |  |
| 23 | Leggings of the White Summit (278319) | 55.9 |  |  |  | 55.9 | 76.7 | 46.5 | 55.8 | 49.5 | 55.9 | 54.4 | top |  |
| 24 | Legguards of the Chromatic Defier (12903) | 63.8 |  |  |  | 63.8 | 70.0 | 59.4 | 76.0 | 51.8 | 72.2 | 69.7 | top |  |
| 25 | Wraithplate Leggings (18690) | 66.5 |  |  |  | 66.5 | 65.6 | 62.1 | 68.2 | 58.2 | 71.2 | 74.7 | top |  |
| 26 | Legplates of Heroism (226859) | 66.0 |  |  | 3.0 | 69.0 | 68.2 | 66.5 | 73.7 | 57.7 | 74.4 | 72.8 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 28 | Deathbone Legguards (14623) | 61.6 |  |  | 4.2 | 65.8 | 70.0 | 59.1 | 64.2 | 58.1 | 70.5 | 73.6 | top |  |
| 29 | Enchanted Thorium Leggings (12619) | 66.1 |  |  |  | 66.1 | 67.5 | 61.4 | 64.7 | 57.4 | 70.4 | 71.8 | top |  |
| 36 | Blademaster Leggings (12963) | 41.4 |  |  |  | 41.4 | 67.2 | 29.8 | 45.9 | 42.8 | 47.5 | 47.1 | guide |  |
| 37 | Legplates of Reinforced Crystal (280024) | 62.3 |  |  |  | 62.3 | 62.7 | 57.1 | 65.0 | 56.1 | 66.2 | 62.9 | guide |  |
| 44 | Savage Gladiator Leggings (11728) | 52.5 |  |  | 3.7 | 56.2 | 59.0 | 53.5 | 63.4 | 46.2 | 61.5 | 60.4 | set partner |  |
| 45 | Legplates of the Eternal Guardian (11927) | 51.8 |  |  |  | 51.8 | 58.0 | 45.8 | 56.1 | 58.4 | 63.0 | 61.8 | top |  |
| 47 | Lightforge Legplates (16728) | 57.2 |  |  | 0.9 | 58.2 | 56.7 | 56.0 | 61.6 | 48.0 | 62.5 | 61.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Handcrafted Mastersmith Leggings (13498) | 59.1 |  |  |  | 59.1 | 61.0 | 57.9 | 60.5 | 50.8 | 60.7 | 61.9 | guide |  |
| 54 | Beaststalker's Pants (16678) | 46.2 |  |  | 2.5 | 48.6 | 53.9 | 46.0 | 60.3 | 39.6 | 56.0 | 54.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Imperial Plate Leggings (12429) | 49.7 |  |  | 6.3 | 56.0 | 52.0 | 54.2 | 55.0 | 47.0 | 57.8 | 57.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 59 | Krol'dok Warplate Legplates (287013) | 51.7 |  |  |  | 51.7 | 53.8 | 47.1 | 50.4 | 44.8 | 55.0 | 56.9 | unvalued: set not in the sim |  |
| 61 | Bloodmail Legguards (14612) | 47.0 |  |  | 3.8 | 50.8 | 51.9 | 48.6 | 55.3 | 42.2 | 54.9 | 53.9 | set partner |  |
| 69 | Shadowcraft Pants (16709) | 41.4 |  |  | 2.5 | 43.9 | 49.6 | 41.1 | 54.4 | 35.0 | 50.0 | 48.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Defias Enforcer's Legguards (276746) | 30.4 |  |  |  | 30.4 | 46.5 | 23.9 | 34.2 | 22.4 | 32.4 | 31.1 | unvalued: set not in the sim |  |
| 113 | Cadaverous Leggings (14638) | 37.5 |  |  | 2.8 | 40.2 | 41.4 | 38.0 | 39.6 | 35.4 | 42.1 | 42.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 116 | Stormshroud Pants (15057) | 27.4 |  |  | 1.4 | 28.9 | 42.1 | 20.0 | 37.9 | 36.6 | 36.2 | 31.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 175 | Magister's Leggings (16687) | 19.4 |  |  | 0.9 | 20.3 | 31.1 | 16.1 | 17.9 | 14.7 | 18.1 | 19.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Wildheart Kilt (16719) | 25.2 |  |  | 2.5 | 27.6 | 26.6 | 26.8 | 26.9 | 23.4 | 28.3 | 28.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 191 | Kilt of Elements (16668) | 23.1 |  |  | 0.9 | 24.0 | 21.6 | 22.9 | 23.1 | 19.1 | 24.6 | 24.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 217 | Dreadmist Leggings (16699) | 17.1 |  |  | 0.9 | 18.1 | 17.0 | 17.1 | 17.2 | 14.2 | 17.9 | 18.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 221 | The Postmaster's Trousers (13389) | 14.5 |  |  | 1.8 | 16.3 | 15.2 | 15.4 | 15.6 | 13.0 | 16.1 | 16.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 224 | Devout Skirt (16694) | 14.5 |  |  | 0.9 | 15.5 | 14.4 | 14.7 | 14.8 | 12.2 | 15.3 | 15.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (48 of 1791 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sabatons of Glory (280906) | 75.4 |  |  | 4.8 | 80.2 | 87.2 | 74.8 | 80.7 | 71.0 | 84.5 | 87.4 | top, current: Battleplate of Glory: 3 piece bonus not modelled | yes |
| 2 | Monolith Sabatons (278439) | 67.5 |  |  |  | 67.5 | 84.9 | 58.0 | 63.5 | 58.3 | 69.8 | 73.0 | top |  |
| 3 | Sabatons of Glory (273951) | 64.7 |  |  | 4.8 | 69.5 | 75.0 | 64.9 | 69.9 | 61.3 | 72.9 | 75.3 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 4 | Ashleaf Treads (278409) | 53.0 |  |  |  | 53.0 | 73.5 | 44.5 | 49.0 | 44.9 | 53.1 | 56.5 | top |  |
| 5 | Boots of Emerald Lightning (278444) | 51.1 |  |  |  | 51.1 | 70.3 | 44.0 | 58.4 | 38.5 | 54.1 | 53.8 | top |  |
| 6 | Sabatons of Heroism (226871) | 59.6 |  |  | 3.0 | 62.5 | 69.7 | 56.8 | 59.6 | 51.0 | 62.9 | 64.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Greaves of Glory (280900) | 60.0 |  |  | 3.6 | 63.7 | 64.5 | 58.9 | 67.2 | 58.4 | 68.3 | 63.9 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 8 | Battleboots of Heroism (226857) | 55.8 |  |  | 3.0 | 58.8 | 68.2 | 53.3 | 55.9 | 47.2 | 58.1 | 58.5 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Earthshaker Sabatons (278961) | 64.7 |  |  |  | 64.7 | 67.5 | 62.9 | 66.8 | 54.3 | 65.7 | 66.8 | top |  |
| 10 | Rootbreaker Boots (278214) | 59.6 |  |  |  | 59.6 | 59.5 | 57.1 | 66.0 | 48.4 | 65.3 | 62.7 | top |  |
| 11 | Pulsewalker Boots (278919) | 51.4 |  |  |  | 51.4 | 60.8 | 45.4 | 65.5 | 45.9 | 59.7 | 55.4 | top |  |
| 12 | Stillwater Striders (278930) | 49.1 |  |  |  | 49.1 | 60.3 | 43.1 | 63.9 | 44.1 | 57.5 | 53.5 | top |  |
| 13 | Foreststalker Treads (278480) | 47.5 |  |  |  | 47.5 | 57.1 | 41.7 | 59.8 | 42.8 | 54.6 | 51.0 | top |  |
| 14 | Greaves of Glory (273947) | 51.3 |  |  | 3.6 | 54.9 | 56.4 | 50.5 | 58.6 | 51.3 | 59.2 | 54.9 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 15 | Defiler's Plate Greaves (20208) | 50.1 |  |  | 3.9 | 54.0 | 54.0 | 51.9 | 58.9 | 44.8 | 58.5 | 57.2 | top |  |
| 16 | Boots of Hidden Tracks (278503) | 44.0 |  |  |  | 44.0 | 51.4 | 41.1 | 57.0 | 34.8 | 51.5 | 49.9 | top |  |
| 17 | Drudge Boots (21532) | 48.7 |  |  |  | 48.7 | 51.7 | 46.4 | 56.6 | 39.0 | 54.4 | 51.4 | top |  |
| 18 | Summitrider Footpads (278274) | 33.5 |  |  |  | 33.5 | 56.5 | 25.2 | 28.9 | 23.2 | 28.9 | 30.9 | top |  |
| 19 | Boots of Valor (16734) | 50.0 |  |  | 3.5 | 53.5 | 52.6 | 50.6 | 54.5 | 44.4 | 56.2 | 56.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Grimy Metal Boots (18521) | 51.0 |  |  |  | 51.0 | 51.2 | 47.5 | 52.0 | 44.5 | 55.9 | 56.0 | top, guide |  |
| 21 | Ribsteel Footguards (13259) | 52.1 |  |  |  | 52.1 | 51.2 | 49.7 | 55.6 | 41.9 | 55.7 | 54.9 | top, guide |  |
| 22 | Shalehusk Boots (11787) | 49.1 |  |  |  | 49.1 | 50.8 | 44.0 | 50.5 | 42.5 | 54.4 | 55.5 | top |  |
| 23 | Bloodmail Boots (14616) | 37.5 |  |  | 3.8 | 41.3 | 54.8 | 36.2 | 42.6 | 32.7 | 41.8 | 41.9 | top |  |
| 24 | Dreadbound Sabatons (278974) | 50.2 |  |  |  | 50.2 | 50.1 | 45.9 | 49.2 | 42.4 | 53.3 | 54.7 | top |  |
| 25 | Deathbone Sabatons (14621) | 44.0 |  |  | 4.2 | 48.2 | 51.5 | 43.2 | 47.2 | 43.0 | 52.0 | 54.1 | top |  |
| 27 | Grovewalker Treads (278211) | 33.6 |  |  |  | 33.6 | 52.1 | 28.6 | 41.1 | 26.3 | 37.1 | 36.3 | top |  |
| 28 | Depleted Thorium Sabatons (279263) | 50.6 |  |  |  | 50.6 | 46.4 | 48.7 | 49.5 | 41.0 | 52.1 | 51.8 | top |  |
| 29 | Windreaver Greaves (13967) | 35.1 |  |  |  | 35.1 | 52.0 | 29.6 | 42.5 | 26.3 | 38.2 | 37.5 | top, guide |  |
| 30 | Defiler's Lamellar Greaves (20181) | 46.5 |  |  |  | 46.5 | 46.7 | 44.6 | 51.7 | 38.1 | 51.1 | 49.7 | top |  |
| 31 | Sapphiron's Scale Boots (13070) | 47.5 |  |  |  | 47.5 | 46.9 | 45.5 | 50.9 | 38.8 | 51.1 | 50.1 | top, guide |  |
| 35 | Savage Gladiator Greaves (11731) | 40.1 |  |  | 3.7 | 43.8 | 46.4 | 41.8 | 50.0 | 36.2 | 48.2 | 47.2 | set partner |  |
| 37 | Defiler's Chain Greaves (20154) | 40.0 |  |  | 3.9 | 44.0 | 45.8 | 41.5 | 49.9 | 35.3 | 47.8 | 47.1 | set partner |  |
| 39 | Beaststalker's Boots (16675) | 38.2 |  |  | 2.5 | 40.6 | 44.5 | 38.2 | 49.8 | 32.5 | 46.1 | 44.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Direclaw Greaves (278459) | 44.2 |  |  |  | 44.2 | 46.0 | 40.5 | 48.4 | 43.0 | 49.0 | 44.8 | top |  |
| 49 | Defiler's Leather Boots (20186) | 36.5 |  |  | 3.9 | 40.5 | 42.2 | 38.5 | 44.9 | 33.1 | 43.5 | 43.0 | set partner |  |
| 50 | Shadowcraft Boots (16711) | 33.4 |  |  | 2.5 | 35.8 | 44.8 | 32.6 | 44.4 | 28.3 | 40.3 | 39.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Lightforge Boots (16725) | 42.5 |  |  | 0.9 | 43.4 | 39.8 | 41.8 | 42.4 | 35.2 | 44.5 | 44.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Imperial Plate Boots (12426) | 36.0 |  |  | 6.3 | 42.4 | 39.3 | 41.1 | 41.7 | 35.9 | 43.6 | 43.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 66 | Furbolg Berserker's Boots (287033) | 38.8 |  |  |  | 38.8 | 41.8 | 38.4 | 41.0 | 34.1 | 40.0 | 41.0 | guide |  |
| 120 | Cadaverous Walkers (14641) | 30.1 |  |  | 2.8 | 32.9 | 31.2 | 31.6 | 31.6 | 27.1 | 33.0 | 33.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 164 | Boots of Elements (16670) | 20.0 |  |  | 0.9 | 21.0 | 21.6 | 19.9 | 25.2 | 16.8 | 23.8 | 22.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Defias Enforcer's Prowlers (287021) | 24.6 |  |  |  | 24.6 | 23.6 | 23.6 | 23.4 | 20.1 | 24.6 | 24.9 | unvalued: set not in the sim |  |
| 196 | Dreadmist Sandals (16704) | 18.0 |  |  | 0.9 | 19.0 | 17.9 | 17.9 | 17.9 | 14.8 | 18.7 | 19.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 205 | The Postmaster's Treads (13391) | 15.4 |  |  | 1.8 | 17.2 | 16.2 | 16.4 | 16.4 | 13.7 | 17.0 | 17.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 206 | Wildheart Boots (16715) | 14.8 |  |  | 2.5 | 17.2 | 15.9 | 16.4 | 16.6 | 13.8 | 17.2 | 17.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 227 | Devout Sandals (16691) | 10.9 |  |  | 0.9 | 11.9 | 11.2 | 11.3 | 11.3 | 9.4 | 11.8 | 12.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Stormcloth Boots (10039) | 11.2 |  |  |  | 11.2 | 10.4 | 10.5 | 10.6 | 8.6 | 11.0 | 11.3 | unvalued: set not in the sim |  |
| 232 | Magister's Boots (16682) | 9.2 |  |  | 0.9 | 10.2 | 9.4 | 9.7 | 9.7 | 8.1 | 10.1 | 10.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (40 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Basaltus' Seal (278269) | 45.1 |  |  |  | 45.1 | 53.7 | 41.2 | 44.8 | 42.5 | 48.1 | 49.5 | top, current | yes |
| 2 | Gloomrunner's Ring (278426) | 30.6 |  |  |  | 30.6 | 53.7 | 23.5 | 33.0 | 21.8 | 29.9 | 30.9 | top, current | yes |
| 3 | Band of Fallen Ambition (280212) | 27.4 |  |  |  | 27.4 | 53.3 | 20.8 | 30.9 | 21.1 | 27.9 | 28.0 | top |  |
| 4 | The Uncertain Circle (278945) | 36.4 |  |  |  | 36.4 | 47.0 | 34.5 | 46.5 | 30.1 | 40.2 | 41.4 | top |  |
| 5 | Warden's Signet of Vigilance (275984) | 35.9 |  |  |  | 35.9 | 46.8 | 32.1 | 36.3 | 33.1 | 36.9 | 41.7 | top, guide |  |
| 6 | Watcher's Signet of Vigilance (275980) | 33.2 |  |  |  | 33.2 | 44.2 | 29.6 | 33.9 | 31.1 | 34.3 | 39.0 | top |  |
| 7 | Cutthroat's Signet (272408) | 24.4 |  |  |  | 24.4 | 41.4 | 19.3 | 28.4 | 17.7 | 25.2 | 25.5 | top, guide |  |
| 8 | Tracker's Signet of Vigilance (275975) | 30.2 |  |  |  | 30.2 | 40.6 | 27.1 | 31.1 | 28.4 | 31.1 | 35.5 | top |  |
| 9 | Ring of Root and Star (278506) | 31.6 |  |  |  | 31.6 | 40.6 | 29.6 | 32.6 | 29.0 | 31.8 | 35.5 | top |  |
| 10 | Don Julio's Band (19325) | 22.2 |  |  |  | 22.2 | 40.3 | 14.9 | 23.6 | 21.9 | 21.9 | 20.1 | top, guide |  |
| 11 | Ring of Last Light (278311) | 23.9 |  |  |  | 23.9 | 39.7 | 17.4 | 25.6 | 24.2 | 24.4 | 22.4 | top |  |
| 12 | Warden's Signet of Ferocity (275981) | 24.9 |  |  |  | 24.9 | 38.0 | 20.5 | 22.0 | 19.2 | 22.4 | 23.6 | top |  |
| 13 | Nordrassil's Ward (279518) | 32.9 |  |  |  | 32.9 | 38.0 | 29.1 | 31.4 | 30.0 | 35.4 | 37.8 | top |  |
| 14 | Band of the Better Half (284716) | 28.1 |  |  |  | 28.1 | 35.5 | 27.9 | 29.9 | 25.9 | 27.9 | 30.4 | top |  |
| 15 | Watcher's Signet of Ferocity (275976) | 22.2 |  |  |  | 22.2 | 35.3 | 17.9 | 19.4 | 16.9 | 19.8 | 20.9 | top |  |
| 16 | Initiate's Signet of Vigilance (275971) | 25.6 |  |  |  | 25.6 | 35.3 | 23.0 | 26.6 | 24.3 | 26.2 | 30.2 | top |  |
| 17 | Tracker's Signet of Ferocity (275972) | 19.4 |  |  |  | 19.4 | 32.5 | 15.2 | 16.8 | 14.5 | 16.9 | 18.0 | top |  |
| 18 | Signet of Darkhallow (278981) | 15.3 |  |  |  | 15.3 | 31.4 | 10.2 | 11.7 | 10.3 | 12.2 | 13.3 | top |  |
| 19 | Initiate's Signet of Ferocity (275968) | 17.8 |  |  |  | 17.8 | 30.8 | 13.6 | 15.2 | 13.1 | 15.3 | 16.4 | top |  |
| 20 | Band of the Bound Wyrm (278395) | 14.1 |  |  |  | 14.1 | 30.8 | 8.8 | 11.2 | 8.9 | 10.8 | 12.2 | top |  |
| 21 | Naglering (11669) | 17.8 | 9.8 |  |  | 27.6 | 30.4 | 25.1 | 26.7 | 25.8 | 28.9 | 30.4 | top |  |
| 22 | Drakeclaw Band of Eluding (10795, suffix 1769) | 20.6 |  |  |  | 20.6 | 30.3 | 16.4 | 25.4 | 20.8 | 26.6 | 28.2 | top |  |
| 24 | Venomvessel Ring (280015) | 15.6 |  |  |  | 15.6 | 29.6 | 10.9 | 12.9 | 10.4 | 12.8 | 14.1 | guide |  |
| 25 | Ring of Awareness (272409) | 22.9 |  |  |  | 22.9 | 29.6 | 19.4 | 21.9 | 22.7 | 25.6 | 28.1 | top |  |
| 26 | Myrmidon's Signet (2246) | 25.7 |  |  |  | 25.7 | 27.9 | 24.5 | 27.9 | 21.2 | 27.6 | 27.6 | top, guide |  |
| 27 | Blackstone Ring (17713) | 14.2 |  |  |  | 14.2 | 27.4 | 10.3 | 11.9 | 10.4 | 11.9 | 12.8 | guide |  |
| 28 | Innervating Band (18701) | 20.8 |  |  |  | 20.8 | 24.9 | 19.2 | 27.0 | 16.4 | 24.2 | 23.6 | top |  |
| 29 | Ezra's Seal of Authenticity (276396) | 22.6 |  |  |  | 22.6 | 27.0 | 19.9 | 22.3 | 21.2 | 25.0 | 26.6 | top, guide |  |
| 30 | Band of the Steadfast Hero (22331) | 21.9 |  |  |  | 21.9 | 27.0 | 18.9 | 20.8 | 20.9 | 23.9 | 26.1 | top |  |
| 31 | Legionnaire's Band (19510) | 21.6 |  |  |  | 21.6 | 25.2 | 20.6 | 26.1 | 18.3 | 24.7 | 24.1 | top |  |
| 32 | Rune Band of Wizardry (22339) | 11.6 |  |  |  | 11.6 | 24.5 | 7.2 | 9.5 | 8.1 | 9.1 | 10.1 | guide |  |
| 33 | Magma Forged Band (22255) | 19.4 |  |  |  | 19.4 | 23.1 | 18.4 | 24.4 | 16.1 | 22.6 | 21.9 | top |  |
| 35 | Nighthunt Signet (278547) | 20.4 |  |  |  | 20.4 | 23.2 | 19.4 | 23.9 | 16.9 | 22.8 | 22.4 | top |  |
| 38 | Sawyer Family Seal (276333) | 20.8 |  |  |  | 20.8 | 22.9 | 19.5 | 20.6 | 18.4 | 21.2 | 21.2 | top |  |
| 41 | Band of Flesh (13373) | 21.3 |  |  |  | 21.3 | 21.7 | 20.2 | 21.7 | 17.2 | 22.1 | 22.4 | top, guide |  |
| 52 | Painweaver Band (13098) | 15.7 |  |  |  | 15.7 | 20.6 | 12.1 | 18.9 | 18.1 | 17.6 | 15.1 | guide |  |
| 65 | Signet of the Soulless Rider (284102) | 8.7 |  |  | 2.9 | 11.6 | 18.8 | 9.9 | 10.7 | 10.5 | 11.2 | 11.2 | set partner |  |
| 71 | Band of the Ogre King (18522) | 17.4 |  |  |  | 17.4 | 17.8 | 17.0 | 16.7 | 15.1 | 17.9 | 18.1 | guide |  |
| 133 | The Postmaster's Seal (13392) | 5.3 |  |  | 1.8 | 7.0 | 6.9 | 6.8 | 6.7 | 5.8 | 6.9 | 7.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 157 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (65 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Royal Seal of Eldre'Thalas (18466) | 29.6 |  |  |  | 29.6 | 34.4 | 27.9 | 31.6 | 27.5 | 31.8 | 29.3 | top, current | yes |
| 2 | Onyxia Blood Talisman (18406) | 19.4 |  |  |  | 19.4 | 27.9 | 13.4 | 15.9 | 23.7 | 23.2 | 27.6 | top |  |
| 3 | Seed of Eternity (278208) | 20.6 |  |  |  | 20.6 | 27.7 | 16.6 | 19.6 | 20.5 | 23.3 | 26.1 | top |  |
| 4 | Frostwolf Insignia Rank 6 (17909) | 18.2 |  |  |  | 18.2 | 26.9 | 13.7 | 20.8 | 19.7 | 23.9 | 26.1 | top, unvalued: unmodelled use |  |
| 5 | Adaptive Combat Assistant (272437) | 10.6 | 8.3 |  |  | 18.9 | 25.1 | 19.1 | 21.1 | 18.6 | 18.1 | 20.4 | top, guide |  |
| 6 | Defender's Grip Stabilizer (272440) | 15.3 |  |  |  | 15.3 | 24.9 | 10.8 | 14.8 | 17.9 | 19.1 | 22.4 | top, guide |  |
| 7 | Prism of Duality (278304) | 6.5 | 0.4 |  |  | 6.8 | 22.5 | 2.4 | 4.7 | 3.6 | 4.0 | 5.0 | top |  |
| 8 | Darkmoon Card: Heroism (19287) | 0.0 | 20.8 |  |  | 20.8 | 20.8 | 20.8 | 20.8 | 20.8 | 20.8 | 20.8 | top, current | yes |
| 9 | Left Tusk of Umbrinoth (278990) | 5.9 |  |  |  | 5.9 | 20.2 | 1.9 | 3.9 | 3.0 | 3.3 | 4.2 | top |  |
| 10 | The Hanging Thread (278939) | 18.1 |  |  |  | 18.1 | 19.8 | 16.4 | 15.7 | 16.1 | 17.9 | 19.0 | top |  |
| 11 | Smolderweb's Eye (13213) | 6.1 |  |  |  | 6.1 | 18.9 | 2.4 | 4.6 | 3.1 | 4.0 | 4.2 | top, guide |  |
| 12 | Right Tusk of Umbrinoth (280573) | 10.6 |  |  |  | 10.6 | 16.8 | 10.7 | 12.8 | 10.2 | 9.7 | 12.0 | top |  |
| 13 | Rune of the Guard Captain (19120) | 6.2 |  |  |  | 6.2 | 15.6 | 3.7 | 5.0 | 4.4 | 4.8 | 5.2 | top, guide |  |
| 14 | Inverted Stopwatch (278975) | 8.7 |  |  |  | 8.7 | 14.0 | 7.4 | 10.5 | 15.4 | 15.6 | 10.2 | top |  |
| 15 | The Lion Horn of Stormwind (14557) | 9.4 |  |  |  | 9.4 | 15.3 | 6.7 | 9.1 | 10.9 | 11.8 | 13.8 | top, guide |  |
| 16 | Smotts' Compass (4130) | 9.1 |  |  |  | 9.1 | 13.4 | 6.8 | 10.3 | 9.8 | 11.9 | 13.1 | top, guide |  |
| 17 | Mark of Tyranny (13966) | 9.1 |  |  |  | 9.1 | 13.4 | 6.8 | 10.3 | 9.8 | 11.9 | 13.1 | top, guide |  |
| 18 | Frostwolf Insignia Rank 3 (17906) | 9.1 |  |  |  | 9.1 | 13.4 | 6.8 | 10.3 | 9.8 | 11.9 | 13.1 | top, unvalued: unmodelled use |  |
| 19 | Frostwolf Insignia Rank 4 (17907) | 9.1 |  |  |  | 9.1 | 13.4 | 6.8 | 10.3 | 9.8 | 11.9 | 13.1 | top, unvalued: unmodelled use |  |
| 20 | Frostwolf Insignia Rank 5 (17908) | 9.1 |  |  |  | 9.1 | 13.4 | 6.8 | 10.3 | 9.8 | 11.9 | 13.1 | top, unvalued: unmodelled use |  |
| 21 | Arena Grand Master (19024) | 9.1 |  |  |  | 9.1 | 13.4 | 6.8 | 10.3 | 9.8 | 11.9 | 13.1 | top, guide: unmodelled use |  |
| 22 | Demon's Blood (10779) | 8.6 |  |  |  | 8.6 | 13.2 | 6.0 | 6.8 | 9.4 | 9.5 | 11.4 | top |  |
| 24 | Shen'dralar Relic (277559) | 11.2 |  |  |  | 11.2 | 10.7 | 9.3 | 8.9 | 9.4 | 10.8 | 10.5 | top |  |
| 25 | Defiler's Talisman (20072) | 10.6 |  |  |  | 10.6 | 10.2 | 9.9 | 9.8 | 8.2 | 10.3 | 10.8 | top, unvalued: unmodelled use |  |
| 26 | Relentless Raider's Seal (272060) | 10.7 |  |  |  | 10.7 | 10.2 | 9.3 | 9.1 | 8.7 | 10.3 | 10.3 | top |  |
| 27 | Blackhand's Breadth (13965) | 5.6 |  |  |  | 5.6 | 10.7 | 2.5 | 9.4 | 9.8 | 7.7 | 4.8 | top, guide |  |
| 28 | Scalding Flamehoof (280074) | 8.7 |  |  |  | 8.7 | 9.9 | 8.2 | 10.2 | 7.2 | 9.8 | 9.6 | top, guide |  |
| 29 | Force of Will (11810) | 4.7 | 2.3 |  |  | 7.0 | 9.9 | 5.6 | 6.8 | 7.8 | 8.2 | 9.2 | guide |  |
| 30 | Darkmoon Card: Maelstrom (19289) | 0.0 | 9.6 |  |  | 9.6 | 9.6 | 9.6 | 9.6 | 9.6 | 9.6 | 9.6 | top, guide |  |
| 31 | Cannonball Runner (13382) | 2.7 |  |  |  | 2.7 | 9.2 | 0.8 | 1.8 | 1.4 | 1.5 | 1.9 | guide |  |
| 32 | Defiler's Talisman (21115) | 8.8 |  |  |  | 8.8 | 8.6 | 8.3 | 8.2 | 6.8 | 8.6 | 9.0 | top, unvalued: unmodelled use |  |
| 33 | Darkspear Voodoo Seal (272061) | 8.8 |  |  |  | 8.8 | 8.6 | 8.3 | 8.2 | 6.8 | 8.6 | 9.0 | top |  |
| 34 | Heart of Wyrmthalak (22321) | 0.8 | 7.7 |  |  | 8.4 | 7.0 | 7.5 | 5.5 | 8.1 | 7.7 | 7.2 | top, guide |  |
| 35 | Guardian Talisman (1490) | 8.0 |  |  |  | 8.0 | 7.7 | 7.5 | 7.4 | 6.1 | 7.7 | 8.1 | top |  |
| 36 | Ultra-Flash Shadow Reflector (18639) | 5.2 |  |  |  | 5.2 | 7.3 | 3.5 | 3.0 | 5.3 | 4.8 | 6.1 | unvalued: unmodelled use |  |
| 39 | Behemoth Bones (280065) | 6.0 |  |  |  | 6.0 | 6.5 | 6.2 | 6.0 | 6.2 | 6.4 | 6.2 | guide |  |
| 40 | Counterattack Lodestone (18537) | 5.3 |  |  |  | 5.3 | 5.8 | 5.5 | 5.2 | 5.4 | 5.7 | 5.4 | guide |  |
| 42 | Glimmering Mithril Insignia (10418) | 5.2 |  |  |  | 5.2 | 4.3 | 5.0 | 5.2 | 4.0 | 5.4 | 5.2 | unvalued: unmodelled use |  |
| 49 | Hand of Justice (11815) | 2.1 | 2.1 |  |  | 4.2 | 4.4 | 4.3 | 4.2 | 4.2 | 4.3 | 4.2 | guide |  |
| 58 | Heart of Noxxion (17744) | 1.8 |  |  |  | 1.8 | 1.3 | 1.8 | 2.5 | 1.0 | 2.4 | 1.0 | unvalued: unmodelled use |  |
| 61 | Hyper-Radiant Flame Reflector (18638) | 1.1 |  |  |  | 1.1 | -0.9 | -0.3 | -3.0 | 0.5 | -0.1 | -0.7 | unvalued: unmodelled use |  |
| 65 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 112 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (45 of 762 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Secare'alas, Edge of Shattering Skies (278461) | 14.1 | 13.9 | -13.2 |  | 14.8 | 31.6 | 9.6 | 11.9 | 9.8 | 11.6 | 12.9 | top |  |
| 2 | Amalgamation Splitter (280207) | 19.9 | 7.5 | -7.6 |  | 19.8 | 23.7 | 18.4 | 25.6 | 15.6 | 22.9 | 22.5 | top |  |
| 3 | Yjn'raathma, Sword of the Still Wind (278224) | 17.1 | 11.1 | -27.9 |  | 0.4 | 16.6 | -4.5 | 1.2 | -5.0 | -0.7 | 0.1 | top |  |
| 4 | Quel'Serrar (18348) | 11.5 | 17.2 | -13.2 |  | 15.4 | 15.1 | 14.8 | 14.7 | 12.8 | 15.2 | 15.7 | top, guide |  |
| 5 | Stormwraith's Talon (278220) | 28.2 |  | -24.0 |  | 4.2 | 14.4 | 1.8 | 10.3 | 2.6 | 5.5 | 6.5 | top |  |
| 6 | Edge of Obsession (278670) | 17.2 |  | -10.8 |  | 6.5 | 10.5 | 5.2 | 12.5 | 2.9 | 9.8 | 9.2 | top |  |
| 7 | Greenhammer (279261) | 22.8 |  | -31.2 |  | -8.4 | 6.7 | -13.3 | -7.4 | -14.9 | -9.2 | -8.3 | top, guide |  |
| 8 | Alcor's Sunrazor (14555) | 0.6 | 5.2 |  |  | 5.8 | 4.7 | 5.0 | 3.5 | 5.5 | 5.2 | 4.8 | top, current | yes |
| 9 | Sacred Glade Talwar (278447) | 16.4 |  | -15.4 |  | 0.9 | 4.0 | 0.2 | 4.8 | -1.4 | 3.5 | 3.0 | top |  |
| 10 | Ironwood Blade (279259) | 19.4 |  | -28.2 |  | -8.9 | 4.2 | -13.1 | -11.4 | -13.8 | -11.1 | -10.0 | top, guide |  |
| 11 | Iceblade Hacker (13952) | 0.0 | 69.2 | -66.9 |  | 2.3 | 2.3 | 2.3 | 2.3 | 2.3 | 2.3 | 2.3 | top, guide |  |
| 12 | Scout's Blade (19542) | 15.5 |  | -21.8 |  | -6.3 | -2.6 | -7.5 | -0.7 | -9.6 | -3.2 | -3.9 | top |  |
| 13 | Felstriker (12590) | 0.0 | 12.5 | -14.3 |  | -1.9 | -1.9 | -1.9 | -1.9 | -1.9 | -1.9 | -1.9 | top, guide |  |
| 14 | Bone Slicing Hatchet (18737) | 15.5 |  | -23.2 |  | -7.8 | -4.0 | -8.9 | -2.1 | -11.0 | -4.7 | -5.3 | top |  |
| 15 | Flurry Axe (871) | 0.0 | 37.1 | -39.4 |  | -2.2 | -2.2 | -2.2 | -2.2 | -2.2 | -2.2 | -2.2 | top |  |
| 16 | Pip's Skinner (12709) | 3.5 |  | -8.0 |  | -4.4 | -4.2 | -4.3 | -4.5 | -4.4 | -4.2 | -4.4 | top |  |
| 17 | Tooth of the Matriarch (280021) | 12.3 |  | -23.6 |  | -11.2 | -6.0 | -13.4 | -4.2 | -11.2 | -7.4 | -10.2 | top |  |
| 18 | Ironfoe (11684) | 0.0 | 30.5 | -35.5 |  | -5.0 | -5.0 | -5.0 | -5.0 | -5.0 | -5.0 | -5.0 | top, guide |  |
| 19 | Shadowblade (2163) | 9.6 | 3.8 | -33.5 |  | -20.1 | -5.5 | -24.1 | -19.6 | -23.6 | -21.2 | -20.6 | top |  |
| 20 | King Mosh's Tooth (286613) | 11.7 |  | -22.9 |  | -11.2 | -7.8 | -11.9 | -6.2 | -13.1 | -8.4 | -9.2 | top |  |
| 21 | Beastbreaker (278222) | 9.4 |  | -16.4 |  | -7.0 | -7.0 | -7.3 | -7.5 | -8.4 | -7.0 | -6.9 | top |  |
| 22 | Scarlet Kris (5267) | 17.4 |  | -29.1 |  | -11.8 | -9.1 | -12.9 | -7.8 | -15.5 | -9.6 | -9.8 | top |  |
| 23 | Dark Whisper Blade (20720) | 5.3 |  | -13.4 |  | -8.1 | -8.3 | -8.4 | -8.5 | -9.3 | -8.2 | -8.0 | top |  |
| 26 | Scaleguard Scimitar (280022) | 20.5 |  | -32.8 |  | -12.2 | -10.2 | -13.2 | -12.4 | -14.3 | -11.8 | -11.8 | guide |  |
| 27 | Riftbite (278665) | 0.0 |  | -10.2 |  | -10.2 | -10.2 | -10.2 | -10.2 | -10.2 | -10.2 | -10.2 | top |  |
| 32 | Vis'kag the Bloodletter (17075) | 0.0 | 12.3 | -24.5 |  | -12.2 | -12.2 | -12.2 | -12.2 | -12.2 | -12.2 | -12.2 | top |  |
| 34 | Eskhandar's Right Claw (18203) | 0.0 | 4.0 | -20.5 | 3.0 | -13.6 | -13.6 | -13.6 | -13.6 | -13.6 | -13.6 | -13.6 | set partner |  |
| 36 | Mirah's Song (15806) | 11.5 |  | -31.2 |  | -19.7 | -16.6 | -20.1 | -15.6 | -21.1 | -17.0 | -17.8 | guide |  |
| 40 | Julie's Dagger (6660) | 0.0 |  | -16.6 |  | -16.6 | -16.6 | -16.6 | -16.6 | -16.6 | -16.6 | -16.6 | unvalued: unmodelled chance on hit |  |
| 44 | Cinderedge Crescent (280029) | 14.2 |  | -35.2 |  | -21.1 | -18.7 | -23.2 | -19.9 | -21.1 | -20.2 | -21.4 | guide |  |
| 48 | Thrash Blade (17705) | 0.0 | 32.5 | -52.1 |  | -19.6 | -19.6 | -19.6 | -19.6 | -19.6 | -19.6 | -19.6 | guide |  |
| 51 | Talon of Tor'Rel (280012) | 7.2 |  | -27.4 |  | -20.1 | -20.0 | -20.3 | -20.4 | -21.1 | -20.1 | -19.9 | guide |  |
| 67 | Krol Blade (2244) | 13.0 |  | -41.4 |  | -28.4 | -23.1 | -31.6 | -24.8 | -24.9 | -26.0 | -28.8 | guide |  |
| 82 | Silent Fang (13953) | 0.0 |  | -25.9 |  | -25.9 | -25.9 | -25.9 | -25.9 | -25.9 | -25.9 | -25.9 | unvalued: unmodelled chance on hit |  |
| 85 | Dal'Rend's Sacred Charge (12940) | 7.3 |  | -38.9 |  | -31.6 | -26.3 | -34.6 | -27.7 | -27.2 | -29.3 | -32.2 | guide |  |
| 94 | Blade of Senseless Slaughter (284101) | 12.5 |  | -44.5 | 2.9 | -29.0 | -27.4 | -29.4 | -27.5 | -30.5 | -27.6 | -27.9 | set partner |  |
| 131 | Enchanted Azsharite Felbane Dagger (10697) | 3.2 |  | -38.4 |  | -35.2 | -35.0 | -35.1 | -35.2 | -35.1 | -35.0 | -35.1 | unvalued: unmodelled use |  |
| 146 | Fist of Stone (17733) | 9.7 |  | -47.0 |  | -37.3 | -37.6 | -37.9 | -38.0 | -39.5 | -37.5 | -37.1 | unvalued: unmodelled chance on hit |  |
| 157 | Hurd Smasher (13198) | 0.0 |  | -39.0 |  | -39.0 | -39.0 | -39.0 | -39.0 | -39.0 | -39.0 | -39.0 | unvalued: unmodelled chance on hit |  |
| 173 | Fist of the Damned (10804) | 2.4 |  | -44.7 |  | -42.4 | -40.9 | -43.0 | -42.5 | -42.0 | -41.8 | -41.2 | unvalued: unmodelled chance on hit |  |
| 174 | Jang'thraze the Protector (9380) | 0.0 |  | -41.0 |  | -41.0 | -41.0 | -41.0 | -41.0 | -41.0 | -41.0 | -41.0 | unvalued: unmodelled use, chance on hit |  |
| 175 | Jang'thraze the Protector (11086) | 0.0 |  | -41.0 |  | -41.0 | -41.0 | -41.0 | -41.0 | -41.0 | -41.0 | -41.0 | unvalued: unmodelled use, chance on hit |  |
| 191 | Fist of Stone (17943) | 2.0 |  | -46.6 |  | -44.6 | -45.0 | -44.6 | -44.5 | -45.0 | -44.5 | -44.5 | unvalued: unmodelled chance on hit |  |
| 202 | Demonfork (12621) | 0.0 |  | -49.5 |  | -49.5 | -49.5 | -49.5 | -49.5 | -49.5 | -49.5 | -49.5 | unvalued: unmodelled chance on hit |  |
| 225 | Serenity (12781) | 0.0 |  | -59.2 |  | -59.2 | -59.2 | -59.2 | -59.2 | -59.2 | -59.2 | -59.2 | unvalued: unmodelled chance on hit |  |

## offhand (30 of 1097 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bulwark of Lost Seasons (278216) | 200.9 |  |  |  | 200.9 | 192.0 | 189.3 | 202.1 | 168.7 | 211.7 | 208.5 | top, current | yes |
| 2 | Barrow Bastion (278992) | 198.2 |  |  |  | 198.2 | 192.4 | 185.4 | 201.1 | 167.3 | 210.9 | 207.8 | top |  |
| 3 | Crystalline Rampart (278658) | 195.1 |  |  |  | 195.1 | 193.4 | 182.7 | 194.9 | 159.0 | 201.2 | 196.8 | top |  |
| 4 | The Immovable Object (19321) | 190.6 |  |  |  | 190.6 | 182.1 | 181.4 | 192.6 | 159.8 | 199.0 | 194.0 | top, guide |  |
| 5 | Evergreen Shield (279262) | 186.9 |  |  |  | 186.9 | 177.9 | 175.4 | 191.9 | 158.9 | 196.8 | 189.2 | top, guide |  |
| 6 | Intricately Runed Shield (18696) | 172.8 |  |  |  | 172.8 | 165.3 | 164.7 | 175.1 | 145.3 | 180.8 | 176.0 | top, guide |  |
| 7 | Barrier Shield (18499) | 164.8 |  |  |  | 164.8 | 158.5 | 157.6 | 172.2 | 150.2 | 178.2 | 169.2 | top, guide |  |
| 8 | Draconian Deflector (12602) | 165.8 |  |  |  | 165.8 | 160.5 | 154.7 | 165.1 | 140.7 | 175.2 | 173.1 | top, guide |  |
| 9 | Bloodfur Bulwark (280063) | 162.2 |  |  |  | 162.2 | 154.4 | 155.0 | 168.6 | 146.5 | 174.6 | 166.4 | top, guide |  |
| 10 | Petrified Bark Shield (18352) | 165.7 |  |  |  | 165.7 | 158.2 | 157.9 | 168.9 | 139.4 | 174.2 | 167.9 | top |  |
| 11 | Avalanchion's Stony Hide (18673) | 165.7 |  |  |  | 165.7 | 156.2 | 157.8 | 166.9 | 137.7 | 172.7 | 168.6 | top, guide |  |
| 12 | Darrowshire Strongguard (14002) | 161.8 |  |  |  | 161.8 | 153.3 | 152.9 | 163.7 | 135.1 | 170.7 | 166.5 | top |  |
| 13 | Raptorscale Bulwark (280014) | 159.2 |  |  |  | 159.2 | 150.9 | 151.8 | 163.2 | 135.4 | 169.2 | 165.2 | top |  |
| 14 | Antique Bulwark (281637) | 156.4 |  |  |  | 156.4 | 151.1 | 146.8 | 157.1 | 131.8 | 165.1 | 163.2 | top |  |
| 15 | Dreadguard's Protector (18756) | 156.9 |  |  |  | 156.9 | 146.2 | 150.4 | 158.6 | 131.2 | 164.8 | 160.1 | top, guide |  |
| 16 | Sacred Protector (16998) | 158.1 |  |  |  | 158.1 | 146.2 | 150.7 | 159.0 | 130.0 | 164.7 | 160.8 | top |  |
| 17 | Triumphant Shield of the Monkey (15687, suffix 614) | 155.4 |  |  |  | 155.4 | 148.1 | 147.9 | 161.6 | 128.0 | 164.5 | 160.0 | top |  |
| 18 | Masterwork Shield of Blocking (10271, suffix 1678) | 139.7 |  |  |  | 139.7 | 131.8 | 134.7 | 150.9 | 138.9 | 157.2 | 145.0 | top |  |
| 18 | Masterwork Shield of the Monkey (10271, suffix 612) | 154.6 |  |  |  | 154.6 | 147.2 | 147.1 | 160.8 | 127.3 | 163.7 | 159.1 | top |  |
| 19 | Hyperion Shield of Blocking (10367, suffix 1678) | 139.7 |  |  |  | 139.7 | 131.8 | 134.7 | 150.9 | 138.9 | 157.2 | 145.0 | top |  |
| 19 | Hyperion Shield of the Monkey (10367, suffix 612) | 154.6 |  |  |  | 154.6 | 147.2 | 147.1 | 160.8 | 127.3 | 163.7 | 159.1 | top |  |
| 20 | Exalted Shield of Blocking (14982, suffix 1678) | 139.7 |  |  |  | 139.7 | 131.8 | 134.7 | 150.9 | 138.9 | 157.2 | 145.0 | top |  |
| 20 | Exalted Shield of the Monkey (14982, suffix 612) | 154.6 |  |  |  | 154.6 | 147.2 | 147.1 | 160.8 | 127.3 | 163.7 | 159.1 | top |  |
| 21 | Fatebound Buckler (279831) | 155.3 |  |  |  | 155.3 | 148.7 | 148.2 | 159.2 | 130.0 | 163.6 | 159.2 | top |  |
| 22 | Husk of Nerub'enkan (13529) | 155.7 |  |  |  | 155.7 | 144.8 | 147.9 | 157.8 | 128.4 | 163.6 | 158.3 | top |  |
| 23 | Skullflame Shield (1168) | 155.8 | 0.3 |  |  | 156.2 | 143.7 | 147.7 | 154.8 | 129.3 | 162.8 | 158.2 | top |  |
| 24 | Argent Defender (13243) | 154.5 |  |  |  | 154.5 | 142.8 | 147.4 | 155.7 | 127.2 | 161.3 | 157.2 | top |  |
| 25 | Mercurial Guard of Blocking (10158, suffix 1677) | 137.2 |  |  |  | 137.2 | 129.5 | 132.4 | 148.4 | 136.9 | 154.7 | 142.6 | top |  |
| 30 | Observer's Shield (18485) | 153.8 |  |  |  | 153.8 | 155.3 | 143.3 | 153.4 | 125.1 | 158.2 | 154.8 | top, guide |  |
| 53 | Blackskull Shield (1169) | 139.1 |  |  |  | 139.1 | 133.4 | 133.2 | 142.2 | 115.5 | 144.1 | 142.4 | guide |  |

## ranged (37 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wraithfang Knives (278260) | 13.8 |  |  |  | 13.8 | 28.1 | 9.4 | 11.4 | 9.6 | 11.2 | 12.3 | top |  |
| 2 | Crystalstring Hornbow (278666) | 13.7 |  |  |  | 13.7 | 28.1 | 9.3 | 11.2 | 9.6 | 11.1 | 12.1 | top, current | yes |
| 3 | Blackcrow (12651) | 7.4 |  |  |  | 7.4 | 20.1 | 3.9 | 7.1 | 4.5 | 6.0 | 6.5 | top, guide |  |
| 4 | Satyr's Bow (18323) | 6.0 |  |  |  | 6.0 | 19.2 | 2.4 | 4.2 | 3.5 | 3.8 | 4.5 | top, guide |  |
| 5 | Eaglehorn Long Bow (13023) | 12.1 |  |  |  | 12.1 | 14.9 | 11.2 | 16.4 | 9.6 | 14.4 | 13.9 | top |  |
| 6 | Deep Jungle Rifle (280020) | 9.6 |  |  |  | 9.6 | 16.2 | 7.5 | 8.3 | 7.2 | 8.4 | 8.9 | top, guide |  |
| 7 | Heartseeking Crossbow (13040) | 11.2 |  |  |  | 11.2 | 13.8 | 10.4 | 15.1 | 8.8 | 13.3 | 12.9 | top |  |
| 8 | Ancient Bone Bow (18680) | 9.3 |  |  |  | 9.3 | 12.7 | 8.7 | 14.4 | 7.5 | 12.1 | 11.4 | top |  |
| 9 | Assassin's Throwing Axe (21135) | 9.3 |  |  |  | 9.3 | 12.7 | 8.7 | 14.4 | 7.5 | 12.1 | 11.4 | top |  |
| 10 | Escape Plan (287026) | 9.3 |  |  |  | 9.3 | 12.7 | 8.7 | 14.4 | 7.5 | 12.1 | 11.4 | top |  |
| 11 | Carapace Spine Crossbow (18738) | 12.2 |  |  |  | 12.2 | 13.4 | 11.4 | 13.9 | 9.5 | 13.2 | 13.2 | top |  |
| 12 | Precisely Calibrated Boomstick (2100) | 8.8 |  |  |  | 8.8 | 13.4 | 6.8 | 13.9 | 9.7 | 11.5 | 9.7 | top, guide |  |
| 13 | Gryphonwing Long Bow (13022) | 10.3 |  |  |  | 10.3 | 12.7 | 9.6 | 13.8 | 8.2 | 12.2 | 11.9 | top |  |
| 14 | Outrider's Bow (19558) | 12.2 |  |  |  | 12.2 | 13.2 | 11.4 | 13.4 | 9.5 | 12.9 | 13.1 | top |  |
| 15 | Archstrike Bow of the Beast (15289, suffix 990031) | 10.9 |  |  |  | 10.9 | 12.0 | 10.3 | 12.2 | 8.8 | 11.8 | 11.8 | top |  |
| 15 | Archstrike Bow of the Champion (15289, suffix 990176) | 10.2 |  |  |  | 10.2 | 11.7 | 9.2 | 9.8 | 9.3 | 10.8 | 11.6 | top |  |
| 15 | Archstrike Bow of the Monkey (15289, suffix 599) | 10.4 |  |  |  | 10.4 | 12.1 | 9.7 | 12.8 | 8.2 | 11.8 | 11.6 | top |  |
| 16 | Bloodseeker (19107) | 9.4 |  |  |  | 9.4 | 11.9 | 9.1 | 12.6 | 8.3 | 11.6 | 10.9 | top, guide |  |
| 17 | Starlight Throwing Knives (278540) | 8.9 |  |  |  | 8.9 | 12.4 | 7.8 | 8.8 | 9.9 | 10.7 | 11.5 | top |  |
| 18 | Hawkeye Bow of the Beast (15296, suffix 990031) | 10.9 |  |  |  | 10.9 | 12.0 | 10.3 | 12.2 | 8.8 | 11.8 | 11.8 | top |  |
| 18 | Hawkeye Bow of the Champion (15296, suffix 990176) | 10.2 |  |  |  | 10.2 | 11.7 | 9.2 | 9.8 | 9.3 | 10.8 | 11.6 | top |  |
| 19 | Gorewood Bow (16996) | 11.3 |  |  |  | 11.3 | 12.1 | 10.7 | 12.2 | 9.1 | 11.9 | 12.1 | top, guide |  |
| 20 | Ogre Toothpick Shooter (18482) | 9.6 |  |  |  | 9.6 | 11.2 | 8.8 | 11.9 | 7.5 | 10.8 | 10.7 | top |  |
| 21 | Guttbuster (13139) | 8.1 |  |  |  | 8.1 | 10.7 | 7.6 | 11.8 | 6.8 | 10.2 | 9.7 | top |  |
| 22 | Blasthorn Bow of the Beast (15288, suffix 990159) | 9.2 |  |  |  | 9.2 | 10.0 | 8.7 | 10.2 | 7.5 | 9.9 | 9.9 | top |  |
| 22 | Blasthorn Bow of the Champion (15288, suffix 990160) | 8.9 |  |  |  | 8.9 | 10.4 | 8.0 | 8.5 | 8.2 | 9.6 | 10.2 | top |  |
| 22 | Blasthorn Bow of the Monkey (15288, suffix 596) | 8.7 |  |  |  | 8.7 | 10.0 | 8.1 | 10.7 | 6.8 | 9.8 | 9.7 | top |  |
| 23 | Quillfire Bow of the Monkey (15295, suffix 596) | 8.7 |  |  |  | 8.7 | 10.0 | 8.1 | 10.7 | 6.8 | 9.8 | 9.7 | top |  |
| 24 | Burnside Rifle of the Beast (15324, suffix 990159) | 9.2 |  |  |  | 9.2 | 10.0 | 8.7 | 10.2 | 7.5 | 9.9 | 9.9 | top |  |
| 24 | Burnside Rifle of the Champion (15324, suffix 990160) | 8.9 |  |  |  | 8.9 | 10.4 | 8.0 | 8.5 | 8.2 | 9.6 | 10.2 | top |  |
| 24 | Burnside Rifle of the Monkey (15324, suffix 596) | 8.7 |  |  |  | 8.7 | 10.0 | 8.1 | 10.7 | 6.8 | 9.8 | 9.7 | top |  |
| 25 | Sharpshooter Harquebus of the Beast (15325, suffix 990159) | 9.2 |  |  |  | 9.2 | 10.0 | 8.7 | 10.2 | 7.5 | 9.9 | 9.9 | top |  |
| 25 | Sharpshooter Harquebus of the Champion (15325, suffix 990160) | 8.9 |  |  |  | 8.9 | 10.4 | 8.0 | 8.5 | 8.2 | 9.6 | 10.2 | top |  |
| 26 | Outrider's Bow (19559) | 9.7 |  |  |  | 9.7 | 10.3 | 9.0 | 10.5 | 7.5 | 10.2 | 10.3 | top |  |
| 28 | Truesight Rifle (280083) | 7.8 |  |  |  | 7.8 | 10.3 | 6.0 | 9.4 | 9.1 | 8.8 | 7.5 | top, guide |  |
| 29 | Ankle Slicers (284587) | 10.1 |  |  |  | 10.1 | 10.0 | 9.7 | 9.5 | 8.2 | 10.0 | 10.2 | top |  |
| 31 | Willey's Portable Howitzer (13380) | 9.8 |  |  |  | 9.8 | 9.6 | 9.3 | 9.2 | 7.9 | 9.6 | 9.9 | top |  |

