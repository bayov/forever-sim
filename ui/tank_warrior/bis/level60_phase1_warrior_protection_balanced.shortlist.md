# Shortlist: warrior_protection_balanced

Made 2026-12-17 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `492f453c95eda7bc187e`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.6% (above 8% hit), Defense 332.0 (below 440 Defense), miss+dodge+parry+block 48.2% (below uncrushable).

Final set: hit 7.6% (below 8% hit), Defense 354.0 (below 440 Defense), miss+dodge+parry+block 51.1% (below uncrushable).

Weights per point (the six largest):

- current: Crit 8.1531, MeleeHaste 6.0465, Expertise -3.0106, Hit 1.5818, Block -1.0207, Dodge 0.9560
- below 8% hit: Hit 11.7288, Parry 5.2801, Crit 5.0426, Dodge 4.2720, Expertise -1.7323, BlockValue 0.9027
- above 8% hit: Crit 8.0389, MeleeHaste 6.3379, Expertise -3.0961, Hit 1.4830, Dodge 0.8437, BlockValue 0.8412
- below 440 Defense: Expertise 11.8398, MeleeHaste 9.7084, Dodge 8.8565, Parry 8.0484, Crit 5.7073, Block 2.7085
- above 440 Defense: Dodge 9.5582, Parry 8.8764, Expertise 8.7526, MeleeHaste 8.6881, Crit 5.0733, Defense 1.2796
- below uncrushable: Crit 7.6432, Parry 6.3098, Dodge 6.1880, MeleeHaste 5.6728, Block 2.2591, Expertise -1.5860
- above uncrushable: Crit 7.3431, Parry 4.6673, MeleeHaste 3.5987, Dodge 3.3889, Expertise -1.6396, BlockValue 0.8710

## head (42 of 2022 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greathelm of Glory (280910) | 63.8 |  |  |  | 63.8 | 71.8 | 63.5 | 95.8 | 99.1 | 73.8 | 62.3 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 2 | Helm of Wrath (16963) | 77.4 |  |  |  | 77.4 | 84.9 | 77.4 | 92.2 | 98.2 | 86.0 | 73.7 | top, unvalued: Battlegear of Wrath: 3 piece bonus not modelled |  |
| 3 | Helm of the Unbreakable (278315) | 59.7 |  |  |  | 59.7 | 66.4 | 59.5 | 92.0 | 93.5 | 67.7 | 57.7 | top, current | yes |
| 4 | Helm of Glory (280904) | 81.3 |  |  | 5.6 | 86.9 | 76.3 | 86.9 | 89.2 | 90.5 | 84.5 | 75.8 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 5 | Faceguard of Heroism (226869) | 63.0 |  |  | 4.0 | 67.0 | 72.7 | 66.9 | 78.7 | 84.8 | 73.8 | 63.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Greathelm of the Colossus (278258) | 68.7 |  |  |  | 68.7 | 78.0 | 68.4 | 71.1 | 72.9 | 66.3 | 60.0 | top |  |
| 7 | Helm of the Empty Vessel (278432) | 57.6 |  |  |  | 57.6 | 58.1 | 57.6 | 77.4 | 76.6 | 58.6 | 52.3 | top |  |
| 8 | Vanguard Greathelm (279490) | 61.5 |  |  |  | 61.5 | 65.3 | 62.0 | 71.3 | 77.0 | 67.4 | 57.4 | top |  |
| 9 | Crown of Heroism (226860) | 69.9 |  |  | 4.0 | 73.8 | 69.6 | 73.8 | 74.5 | 76.3 | 72.4 | 66.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Lionheart Helm (12640) | 59.9 |  |  |  | 59.9 | 72.9 | 59.2 | 54.4 | 53.7 | 55.2 | 50.2 | top, guide |  |
| 11 | Helm of Valor (16731) | 59.2 |  |  | 3.8 | 63.0 | 65.5 | 63.3 | 69.0 | 72.5 | 64.5 | 57.3 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Crown of the Crescent Hunt (278302) | 46.8 |  |  |  | 46.8 | 71.9 | 47.7 | 61.0 | 65.1 | 53.1 | 43.7 | top |  |
| 13 | Thaloruun, Crown of the Wild King (278488) | 50.0 |  |  |  | 50.0 | 54.9 | 49.9 | 70.6 | 70.0 | 55.4 | 49.0 | top |  |
| 14 | Helm of the Executioner (22411) | 56.1 |  |  |  | 56.1 | 70.1 | 55.9 | 58.6 | 59.3 | 53.3 | 47.8 | top, guide |  |
| 15 | Roostkeeper's Visage (278273) | 40.3 |  |  |  | 40.3 | 49.4 | 40.1 | 67.7 | 70.0 | 50.6 | 42.7 | top |  |
| 16 | Crown of the Blackmaw (278960) | 68.3 |  |  |  | 68.3 | 64.0 | 68.1 | 67.8 | 69.9 | 66.7 | 60.4 | top |  |
| 17 | Enchanted Thorium Helm (12620) | 52.9 |  |  |  | 52.9 | 58.6 | 52.8 | 63.4 | 69.5 | 59.8 | 50.5 | top, guide |  |
| 18 | Mask of the Dreadmother (278936) | 42.6 |  |  |  | 42.6 | 55.9 | 42.7 | 60.7 | 67.2 | 54.7 | 45.0 | top |  |
| 19 | The Black Helm (276071) | 51.9 |  |  |  | 51.9 | 57.0 | 51.9 | 61.7 | 67.2 | 58.0 | 49.4 | top |  |
| 20 | Helm of Narv (2245) | 50.9 |  |  |  | 50.9 | 57.8 | 51.5 | 61.5 | 65.0 | 55.2 | 47.8 | top |  |
| 21 | Helm of Awareness (18313) | 42.1 |  |  |  | 42.1 | 47.3 | 42.1 | 59.1 | 62.6 | 51.8 | 41.5 | top |  |
| 22 | Stalwart Helm (250599) | 42.9 |  |  |  | 42.9 | 62.5 | 42.9 | 42.7 | 43.4 | 40.3 | 35.5 | top |  |
| 23 | Golem Skull Helm (11746) | 47.9 |  |  |  | 47.9 | 53.2 | 47.6 | 56.7 | 62.2 | 53.9 | 45.8 | top |  |
| 24 | Lightforge Helm (16727) | 53.1 |  |  | 1.4 | 54.5 | 56.2 | 54.7 | 58.7 | 62.0 | 55.4 | 49.0 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Mask of Festering Madness (278237) | 37.8 |  |  |  | 37.8 | 61.3 | 38.3 | 50.6 | 52.6 | 43.2 | 36.2 | top |  |
| 28 | Outlaw's Collar (279253) | 50.8 |  |  |  | 50.8 | 54.0 | 51.5 | 58.9 | 61.1 | 55.5 | 48.4 | top, guide |  |
| 29 | Crown of Vigilance (278451) | 59.8 |  |  |  | 59.8 | 54.9 | 60.0 | 58.7 | 60.9 | 58.6 | 52.1 | top |  |
| 34 | Ancient Giant's Gaze (284270) | 54.3 |  |  |  | 54.3 | 53.2 | 54.2 | 55.4 | 58.1 | 53.2 | 47.8 | top |  |
| 41 | Savage Gladiator Helm (11729) | 42.1 |  |  | 3.2 | 45.3 | 49.5 | 45.7 | 52.8 | 55.4 | 48.1 | 42.3 | set partner |  |
| 43 | Beaststalker's Cap (16677) | 38.2 |  |  | 2.9 | 41.1 | 48.2 | 41.8 | 50.5 | 54.3 | 45.9 | 39.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Grand Crusader's Helm (18718) | 51.1 |  |  |  | 51.1 | 50.7 | 51.1 | 52.8 | 53.9 | 50.3 | 45.3 | top |  |
| 47 | Imperial Plate Helm (12427) | 46.3 |  |  | 2.6 | 48.9 | 48.1 | 48.8 | 50.4 | 52.5 | 48.1 | 43.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 57 | Mask of the Unforgiven (13404) | 27.8 |  |  |  | 27.8 | 49.2 | 27.6 | 33.0 | 33.0 | 29.9 | 25.3 | guide |  |
| 62 | Shadowcraft Cap (16707) | 32.1 |  |  | 2.9 | 34.9 | 42.7 | 35.5 | 44.9 | 47.9 | 40.0 | 34.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Defias Enforcer's Mask (287019) | 24.0 |  |  |  | 24.0 | 25.7 | 23.9 | 41.6 | 38.9 | 25.2 | 23.1 | guide: set not in the sim |  |
| 116 | Coif of Elements (16667) | 30.0 |  |  | 1.4 | 31.4 | 30.9 | 31.6 | 32.8 | 34.1 | 31.2 | 28.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Wildheart Cowl (16720) | 18.2 |  |  | 3.2 | 21.3 | 21.1 | 21.4 | 22.6 | 23.2 | 21.3 | 19.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Dreadmist Mask (16698) | 15.5 |  |  | 1.4 | 16.9 | 16.8 | 17.2 | 19.0 | 19.2 | 17.3 | 15.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Devout Crown (16693) | 13.7 |  |  | 1.4 | 15.1 | 14.9 | 15.3 | 16.9 | 17.0 | 15.3 | 13.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Magister's Crown (16686) | 11.8 |  |  | 1.4 | 13.2 | 13.1 | 13.4 | 14.6 | 14.8 | 13.4 | 12.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Twilight Cultist Cowl (20408) | 3.6 |  |  |  | 3.6 | 3.4 | 3.6 | 3.4 | 3.7 | 3.5 | 3.0 | unvalued: set not in the sim |  |
| 228 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (36 of 532 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Locket of Forbidden Love (279498) | 19.9 |  |  |  | 19.9 | 20.5 | 20.0 | 36.2 | 33.3 | 23.2 | 20.4 | top |  |
| 2 | Hunter's Trophy (278980) | 14.6 |  |  |  | 14.6 | 35.6 | 14.8 | 21.1 | 20.7 | 15.9 | 13.1 | top |  |
| 3 | Great Bear's Mark (278323) | 13.6 |  |  |  | 13.6 | 19.0 | 13.4 | 35.5 | 34.3 | 19.4 | 16.3 | top |  |
| 4 | Oath of Elune (278538) | 17.2 |  |  |  | 17.2 | 24.5 | 17.1 | 32.3 | 34.9 | 26.8 | 20.9 | top |  |
| 5 | Gorget of Remorse (278475) | 15.2 |  |  |  | 15.2 | 22.1 | 15.0 | 33.9 | 29.9 | 16.2 | 15.2 | top, current | yes |
| 6 | Amulet of the Darkmoon (19491) | 18.4 |  |  |  | 18.4 | 26.3 | 18.8 | 26.9 | 29.4 | 23.3 | 19.3 | top, guide |  |
| 7 | Skywarden Pendant (278298) | 14.5 |  |  |  | 14.5 | 28.3 | 14.7 | 19.2 | 19.4 | 16.5 | 13.6 | top |  |
| 8 | Onyxia Tooth Pendant (18404) | 17.9 |  |  |  | 17.9 | 27.7 | 17.9 | 19.5 | 18.5 | 18.1 | 16.0 | top |  |
| 9 | Horn of Ve'han (275736) | 8.9 |  |  |  | 8.9 | 25.9 | 8.8 | 15.3 | 15.8 | 11.8 | 9.1 | top, guide |  |
| 10 | Talisman of Evasion (13177) | 3.5 |  |  |  | 3.5 | 14.7 | 3.4 | 19.8 | 24.0 | 16.0 | 9.2 | top |  |
| 11 | Riptide Pendant (278933) | 23.0 |  |  |  | 23.0 | 20.4 | 22.8 | 22.2 | 21.6 | 22.5 | 21.6 | top |  |
| 12 | Artifact Seeker's Pendant (277202) | 16.9 |  |  |  | 16.9 | 20.3 | 17.1 | 22.0 | 22.9 | 19.0 | 16.8 | top |  |
| 13 | Eskhandar's Collar (18205) | 20.8 |  |  | 1.4 | 22.3 | 19.8 | 22.1 | 21.7 | 21.0 | 21.8 | 20.8 | top |  |
| 14 | Verek's Collar (11755) | 8.5 |  |  |  | 8.5 | 14.3 | 8.4 | 20.3 | 22.2 | 16.4 | 11.9 | top |  |
| 15 | Beads of Ogre Might (22150) | 11.1 |  |  |  | 11.1 | 21.9 | 10.9 | 12.6 | 11.4 | 9.8 | 9.4 | top, guide |  |
| 16 | Evil Eye Pendant (18381) | 4.9 |  |  |  | 4.9 | 16.4 | 5.2 | 16.9 | 21.7 | 14.9 | 9.3 | top |  |
| 17 | Scout's Medallion (19534) | 12.4 |  |  |  | 12.4 | 18.4 | 12.9 | 19.4 | 21.2 | 16.4 | 13.2 | top |  |
| 18 | Everstaring Abomination Eye (284097) | 10.8 |  |  |  | 10.8 | 20.9 | 10.9 | 13.0 | 11.7 | 9.7 | 9.0 | top |  |
| 19 | Star of Mystaria (12103) | 7.0 |  |  |  | 7.0 | 20.2 | 7.0 | 8.4 | 6.9 | 5.5 | 5.1 | top |  |
| 20 | Whisperchain Amulet (278453) | 19.8 |  |  |  | 19.8 | 17.4 | 20.0 | 20.0 | 17.7 | 19.8 | 18.7 | top |  |
| 21 | Pendant of Celerity (22340) | 5.1 |  |  |  | 5.1 | 19.3 | 5.2 | 9.1 | 9.3 | 6.5 | 4.7 | top, guide |  |
| 22 | Woven Ivy Necklace (19159) | 13.0 |  |  |  | 13.0 | 16.8 | 13.3 | 17.9 | 18.9 | 15.4 | 13.2 | top |  |
| 23 | Shockseed Amulet (278546) | 18.4 |  |  |  | 18.4 | 16.0 | 18.9 | 18.8 | 17.4 | 18.4 | 17.3 | top |  |
| 24 | Medallion of Grand Marshal Morris (13091) | 4.5 |  |  |  | 4.5 | 12.2 | 4.4 | 14.6 | 18.7 | 13.2 | 8.6 | top, guide |  |
| 25 | Mark of Captivity (287024) | 10.4 |  |  |  | 10.4 | 14.7 | 10.3 | 16.7 | 18.7 | 14.8 | 12.1 | top |  |
| 26 | Prismatic Pendant of the Beast (12048, suffix 990309) | 13.3 |  |  |  | 13.3 | 16.2 | 13.5 | 17.7 | 18.4 | 15.2 | 13.2 | top |  |
| 27 | Conqueror's Medallion (12059) | 14.1 |  |  |  | 14.1 | 16.4 | 14.2 | 17.7 | 18.3 | 15.5 | 13.9 | top |  |
| 28 | Sentimental Locket (276740) | 6.5 |  |  |  | 6.5 | 17.5 | 6.4 | 7.5 | 5.1 | 5.4 | 5.4 | top |  |
| 29 | Nacreous Shell Necklace (22403) | 7.0 |  |  |  | 7.0 | 17.3 | 7.1 | 8.5 | 7.3 | 6.1 | 5.6 | top |  |
| 34 | Abyssal War Beads (20695) | 14.5 |  |  |  | 14.5 | 15.0 | 14.5 | 16.8 | 16.6 | 14.5 | 13.7 | top |  |
| 36 | Frostwolf Legionnaire's Pendant (19095) | 14.1 |  |  |  | 14.1 | 14.5 | 14.1 | 16.4 | 16.2 | 14.1 | 13.3 | top |  |
| 44 | Seed of Unreason (278271) | 14.9 |  |  |  | 14.9 | 12.9 | 14.5 | 12.8 | 12.3 | 14.3 | 14.0 | top |  |
| 47 | Will of the Martyr (17044) | 12.8 |  |  |  | 12.8 | 13.6 | 12.7 | 14.5 | 14.4 | 12.7 | 12.2 | guide |  |
| 48 | Emberfury Talisman (12929) | 14.2 |  |  |  | 14.2 | 11.1 | 14.2 | 13.0 | 12.2 | 13.9 | 13.1 | top |  |
| 52 | Mark of Fordring (15411) | 13.1 |  |  |  | 13.1 | 10.7 | 12.7 | 10.8 | 10.3 | 12.4 | 12.1 | top, guide |  |
| 71 | Lei of Lilies (1315) | 7.1 |  |  |  | 7.1 | 7.1 | 7.2 | 8.6 | 8.4 | 7.2 | 6.7 | unvalued: unmodelled use |  |

## shoulder (40 of 1778 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 57.6 |  |  |  | 57.6 | 68.6 | 57.4 | 86.5 | 90.7 | 67.7 | 56.8 | top |  |
| 2 | Shoulders of Glory (280903) | 58.4 |  |  | 5.6 | 64.1 | 68.9 | 64.2 | 84.8 | 86.1 | 67.5 | 59.5 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Pauldrons of Glory (280909) | 54.6 |  |  |  | 54.6 | 60.5 | 54.4 | 81.5 | 83.7 | 62.0 | 52.6 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 4 | Defiler's Plate Spaulders (20212) | 60.0 |  |  | 3.4 | 63.4 | 69.1 | 63.7 | 71.3 | 76.0 | 66.8 | 58.3 | top |  |
| 5 | Shoulders of Glory (273946) | 51.0 |  |  | 5.6 | 56.6 | 60.7 | 56.7 | 75.1 | 76.0 | 59.6 | 52.6 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 6 | Drake Root Pauldrons (278394) | 60.5 |  |  |  | 60.5 | 65.7 | 60.7 | 67.3 | 72.3 | 63.5 | 55.0 | top |  |
| 7 | Pauldrons of Glory (273950) | 47.7 |  |  |  | 47.7 | 52.7 | 47.5 | 69.0 | 71.4 | 54.0 | 45.8 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 8 | Pauldrons of Heroism (226867) | 50.5 |  |  | 4.0 | 54.4 | 61.2 | 54.6 | 64.1 | 69.8 | 60.5 | 51.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Defiler's Lamellar Spaulders (20184) | 56.4 |  |  |  | 56.4 | 62.2 | 56.7 | 63.6 | 68.4 | 59.8 | 51.6 | top |  |
| 10 | Darkspear Spaulders (272108) | 64.4 |  |  |  | 64.4 | 59.9 | 64.4 | 64.5 | 66.3 | 63.0 | 56.9 | top |  |
| 11 | Spaulders of Heroism (226858) | 52.1 |  |  | 4.0 | 56.1 | 59.8 | 56.4 | 62.1 | 65.9 | 58.4 | 51.2 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 12 | Spaulders of Valor (16733) | 46.9 |  |  | 3.8 | 50.7 | 56.4 | 50.9 | 59.0 | 64.0 | 55.7 | 47.8 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Pauldrons of Zin-Azshari (278526) | 47.9 |  |  |  | 47.9 | 48.3 | 47.9 | 63.6 | 63.3 | 48.7 | 43.3 | top |  |
| 14 | Darkspear Mantle (272107) | 57.4 |  |  |  | 57.4 | 52.8 | 57.7 | 57.2 | 58.9 | 56.4 | 50.4 | top |  |
| 15 | Mantle of Desire (278968) | 53.9 |  |  |  | 53.9 | 47.7 | 53.9 | 56.6 | 58.7 | 52.5 | 45.7 | top |  |
| 16 | Stockade Pauldrons (14552) | 41.3 |  |  |  | 41.3 | 47.8 | 41.5 | 52.3 | 58.4 | 49.6 | 40.5 | top |  |
| 17 | Ebonsteel Spaulders (12557) | 49.8 |  |  |  | 49.8 | 52.0 | 50.0 | 54.0 | 57.7 | 51.1 | 44.4 | top, guide |  |
| 18 | Mantle of the Greatstag (278212) | 33.9 |  |  |  | 33.9 | 46.6 | 34.1 | 51.2 | 57.7 | 46.1 | 37.0 | top |  |
| 19 | Darkspear Epaulets (272106) | 44.0 |  |  |  | 44.0 | 50.8 | 44.6 | 52.4 | 56.6 | 50.1 | 41.9 | top |  |
| 20 | Lightforge Spaulders (16729) | 44.8 |  |  | 1.4 | 46.2 | 56.2 | 46.2 | 49.3 | 51.1 | 45.6 | 40.2 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Spaulders of the King's Hunt (278410) | 38.2 |  |  |  | 38.2 | 56.0 | 38.7 | 46.8 | 49.5 | 41.3 | 34.5 | top |  |
| 22 | Patient Terror Pauldrons (278425) | 53.7 |  |  |  | 53.7 | 49.0 | 53.8 | 52.6 | 54.4 | 52.5 | 46.8 | top |  |
| 23 | Defiler's Leather Shoulders (20194) | 38.8 |  |  | 3.4 | 42.2 | 49.6 | 42.6 | 50.9 | 54.3 | 46.4 | 40.3 | top |  |
| 24 | Bile-etched Spaulders (18384) | 42.2 |  |  |  | 42.2 | 46.7 | 41.9 | 49.0 | 54.2 | 47.3 | 40.0 | top |  |
| 30 | Slamshot Shoulders (13166) | 46.3 |  |  |  | 46.3 | 50.6 | 46.4 | 48.4 | 49.9 | 44.9 | 40.1 | top |  |
| 32 | Sentinel's Pauldrons (250577) | 33.8 |  |  |  | 33.8 | 40.7 | 33.7 | 43.9 | 49.8 | 41.8 | 34.0 | guide |  |
| 44 | Savage Gladiator Shoulders (277117) | 32.5 |  |  | 3.2 | 35.7 | 45.4 | 35.6 | 37.8 | 37.7 | 34.1 | 31.2 | guide |  |
| 54 | Beaststalker's Mantle (16679) | 31.2 |  |  | 2.9 | 34.0 | 37.6 | 34.5 | 39.8 | 42.3 | 36.5 | 31.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Spaulders of Containment (287022) | 25.5 |  |  |  | 25.5 | 26.4 | 25.5 | 42.0 | 40.0 | 26.6 | 23.9 | guide |  |
| 62 | Imperial Plate Shoulders (12428) | 35.0 |  |  | 2.6 | 37.6 | 36.8 | 37.5 | 38.3 | 40.1 | 36.9 | 33.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 78 | Truestrike Shoulders (12927) | 21.4 |  |  |  | 21.4 | 36.9 | 21.2 | 23.2 | 22.0 | 19.3 | 17.7 | guide |  |
| 81 | Shadowcraft Spaulders (16708) | 21.7 |  |  | 2.9 | 24.6 | 35.1 | 25.2 | 33.7 | 36.8 | 29.9 | 24.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Stormshroud Shoulders (15058) | 24.8 |  |  | 0.8 | 25.7 | 25.4 | 25.6 | 32.5 | 33.0 | 30.3 | 25.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 105 | Pauldrons of Elements (16669) | 27.6 |  |  | 1.4 | 29.0 | 28.6 | 29.3 | 30.9 | 31.5 | 28.5 | 25.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Defias Enforcer's Shoulderpads (276741) | 25.2 |  |  |  | 25.2 | 24.1 | 25.1 | 25.8 | 25.9 | 24.7 | 22.9 | unvalued: set not in the sim |  |
| 165 | Wildheart Spaulders (16718) | 14.0 |  |  | 3.2 | 17.2 | 16.9 | 17.4 | 18.3 | 18.8 | 17.2 | 15.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Dreadmist Mantle (16701) | 14.2 |  |  | 1.4 | 15.6 | 15.5 | 15.9 | 17.6 | 17.8 | 15.9 | 14.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Magister's Mantle (16689) | 8.4 |  |  | 1.4 | 9.8 | 9.7 | 9.9 | 10.6 | 10.8 | 9.9 | 9.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Devout Mantle (16695) | 6.7 |  |  | 1.4 | 8.1 | 8.0 | 8.2 | 8.6 | 8.8 | 8.1 | 7.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 226 | Twilight Cultist Mantle (20406) | 3.3 |  |  |  | 3.3 | 3.1 | 3.3 | 3.2 | 3.4 | 3.2 | 2.8 | unvalued: set not in the sim |  |

## back (29 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 9.6 |  |  |  | 9.6 | 17.2 | 9.3 | 41.2 | 39.3 | 17.8 | 13.8 | top |  |
| 2 | Omenfur Pelt (278962) | 18.4 |  |  |  | 18.4 | 38.6 | 18.8 | 26.7 | 27.7 | 21.5 | 17.3 | top |  |
| 3 | Cloak of the Unerring (278412) | 23.0 |  |  |  | 23.0 | 36.2 | 22.9 | 27.6 | 27.6 | 23.5 | 21.0 | top, current | yes |
| 4 | Regent's Veil (278550) | 22.5 |  |  |  | 22.5 | 35.7 | 22.5 | 29.4 | 30.0 | 24.8 | 21.5 | top |  |
| 5 | Shifting Cloak (18511) | 15.4 |  |  |  | 15.4 | 25.4 | 15.7 | 30.6 | 33.6 | 25.0 | 18.4 | top, guide |  |
| 6 | Eskhandar's Pelt (18204) | 22.7 |  |  | 1.4 | 24.2 | 31.5 | 23.9 | 23.5 | 21.8 | 22.4 | 21.1 | top |  |
| 7 | Stalwart Cloak (272415) | 18.7 |  |  |  | 18.7 | 28.5 | 18.8 | 20.7 | 20.0 | 17.4 | 15.6 | top, guide |  |
| 8 | Shroud of Bygone Thrones (278514) | 20.3 |  |  |  | 20.3 | 24.8 | 20.5 | 26.1 | 27.7 | 23.1 | 20.0 | top |  |
| 9 | Stoneskin Gargoyle Cape (13397) | 21.3 |  |  |  | 21.3 | 24.4 | 21.6 | 26.1 | 27.5 | 23.3 | 20.4 | top, guide |  |
| 10 | Drape of the Black Thorn (278215) | 26.3 |  |  |  | 26.3 | 23.8 | 26.1 | 25.9 | 25.4 | 25.7 | 24.2 | top |  |
| 11 | Howler's Furs (272414) | 15.2 |  |  |  | 15.2 | 26.0 | 15.0 | 16.8 | 15.8 | 13.8 | 13.0 | top, guide |  |
| 12 | Phantom Commander Cloak (278259) | 12.9 |  |  |  | 12.9 | 22.4 | 13.4 | 21.4 | 24.7 | 18.8 | 14.3 | top |  |
| 13 | Redoubt Cloak (18495) | 12.9 |  |  |  | 12.9 | 18.1 | 13.0 | 21.3 | 24.3 | 19.0 | 14.9 | top, guide |  |
| 14 | Predator's Shroud (287044) | 17.7 |  |  |  | 17.7 | 21.4 | 18.0 | 23.0 | 24.2 | 20.0 | 17.3 | top |  |
| 15 | Astral Veil (278539) | 12.8 |  |  |  | 12.8 | 24.1 | 13.0 | 14.8 | 13.7 | 12.0 | 10.8 | top |  |
| 16 | Shadow Prowler's Cloak (22269) | 14.6 |  |  |  | 14.6 | 20.9 | 15.1 | 21.7 | 23.9 | 18.8 | 15.1 | top, guide |  |
| 17 | Deathguard's Cloak (20068) | 18.9 |  |  |  | 18.9 | 21.7 | 18.8 | 22.4 | 23.3 | 20.0 | 18.1 | top |  |
| 18 | Cloak of Wild Majesty (280205) | 17.6 |  |  |  | 17.6 | 12.0 | 18.1 | 22.9 | 22.0 | 17.5 | 14.3 | top |  |
| 19 | The Emperor's New Cape (11930) | 16.7 |  |  |  | 16.7 | 19.7 | 17.0 | 21.8 | 22.8 | 18.8 | 16.2 | top |  |
| 20 | Fel Cape (279269) | 22.4 |  |  |  | 22.4 | 19.1 | 22.5 | 22.1 | 21.5 | 22.0 | 20.4 | top, guide |  |
| 21 | Decayer's Drape (278270) | 11.4 |  |  |  | 11.4 | 22.4 | 12.0 | 14.2 | 12.1 | 10.5 | 9.6 | top |  |
| 22 | Phantasmal Cloak (18689) | 19.8 |  |  |  | 19.8 | 19.8 | 19.8 | 21.2 | 21.7 | 19.6 | 18.1 | top |  |
| 23 | Pale Moon Cloak (18734) | 17.6 |  |  |  | 17.6 | 21.4 | 17.6 | 20.0 | 18.4 | 17.4 | 16.3 | top |  |
| 24 | Bloodmoon Cloak (12967) | 14.7 |  |  |  | 14.7 | 16.8 | 14.8 | 20.0 | 21.0 | 17.5 | 15.3 | top |  |
| 25 | Chromatic Cloak (18509) | 20.3 |  |  |  | 20.3 | 17.9 | 20.4 | 20.0 | 17.7 | 20.1 | 18.9 | top |  |
| 26 | Cloak of the Tidemistress (276737) | 15.6 |  |  |  | 15.6 | 20.3 | 15.7 | 17.3 | 17.1 | 14.9 | 13.4 | top, guide |  |
| 27 | Horseman's Unyielding Shroud (284100) | 16.9 |  |  | 0.8 | 17.7 | 18.3 | 17.7 | 19.7 | 19.8 | 17.6 | 16.5 | top |  |
| 34 | Armswake Cloak (13203) | 16.2 |  |  |  | 16.2 | 16.4 | 16.2 | 18.3 | 18.4 | 16.1 | 15.0 | top |  |
| 44 | Shroud of Domination (22337) | 16.0 |  |  |  | 16.0 | 16.4 | 15.8 | 17.3 | 17.5 | 15.9 | 15.0 | top |  |

## chest (41 of 2472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Resolve (278979) | 101.1 |  |  |  | 101.1 | 108.7 | 100.8 | 115.9 | 120.6 | 110.4 | 96.9 | top |  |
| 2 | Breastplate of Glory (280902) | 71.7 |  |  | 5.6 | 77.3 | 96.4 | 76.9 | 104.2 | 100.5 | 75.7 | 67.9 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Chestguard of Glory (280908) | 82.3 |  |  |  | 82.3 | 101.6 | 82.2 | 96.5 | 103.9 | 89.7 | 76.2 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 4 | Chestguard of Heroism (226872) | 71.7 |  |  | 4.0 | 75.6 | 85.9 | 75.8 | 90.9 | 99.2 | 85.4 | 72.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Breastplate of the Chromatic Flight (12895) | 73.6 |  |  |  | 73.6 | 82.8 | 73.8 | 86.9 | 94.5 | 81.5 | 69.3 | top, guide |  |
| 6 | Ironoak Breastplate (278207) | 72.5 |  |  |  | 72.5 | 79.0 | 72.6 | 86.0 | 93.7 | 80.9 | 68.5 | top |  |
| 7 | Convergence Plate (278500) | 72.9 |  |  |  | 72.9 | 72.7 | 72.6 | 92.1 | 92.4 | 73.0 | 65.1 | top |  |
| 8 | Breastplate of Heroism (226862) | 73.3 |  |  | 4.0 | 77.2 | 91.2 | 77.4 | 84.5 | 88.2 | 78.2 | 69.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Warplate of Burden (278452) | 80.1 |  |  |  | 80.1 | 84.8 | 79.9 | 84.2 | 90.6 | 83.5 | 72.9 | top |  |
| 10 | Dynastic Breastplate (279486) | 82.3 |  |  |  | 82.3 | 89.3 | 81.8 | 80.4 | 81.4 | 78.5 | 71.1 | top |  |
| 11 | Ornate Adamantium Breastplate (15413) | 65.3 |  |  |  | 65.3 | 71.0 | 65.3 | 75.6 | 83.4 | 72.6 | 60.9 | top, guide |  |
| 12 | Kromcrush's Chestplate (18503) | 62.5 |  |  |  | 62.5 | 68.5 | 62.3 | 72.1 | 79.9 | 69.7 | 58.6 | top |  |
| 13 | Breastplate of Valor (16730) | 64.9 |  |  | 3.8 | 68.7 | 71.2 | 69.0 | 74.3 | 78.6 | 70.2 | 62.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Enchanted Thorium Breastplate (12618) | 61.0 |  |  |  | 61.0 | 66.4 | 61.0 | 71.4 | 78.1 | 67.7 | 57.4 | top, guide |  |
| 15 | Deathbone Chestplate (14624) | 46.9 |  |  | 2.5 | 49.5 | 60.7 | 49.3 | 65.6 | 75.5 | 63.1 | 50.1 | top |  |
| 16 | Warrior's Embrace (10845) | 45.5 |  |  |  | 45.5 | 57.4 | 45.5 | 67.4 | 75.1 | 60.9 | 47.1 | top |  |
| 17 | Cuirass of the Broken Oath (278275) | 62.1 |  |  |  | 62.1 | 67.0 | 62.8 | 70.3 | 74.7 | 67.8 | 57.9 | top |  |
| 18 | Dreambound Husk (278429) | 46.3 |  |  |  | 46.3 | 61.1 | 46.1 | 64.9 | 72.6 | 59.5 | 49.2 | top |  |
| 19 | General's Ceremonial Plate (12970) | 66.8 |  |  |  | 66.8 | 64.4 | 67.2 | 69.1 | 72.5 | 65.6 | 57.8 | top |  |
| 20 | Enriched Thorium Breastplate (250595) | 55.0 |  |  |  | 55.0 | 60.3 | 55.3 | 65.3 | 71.9 | 62.2 | 51.9 | top |  |
| 22 | Onyxia Scale Breastplate (15141) | 62.2 |  |  |  | 62.2 | 64.0 | 62.4 | 66.2 | 70.1 | 64.6 | 56.5 | top |  |
| 26 | Savage Gladiator Chain (11726) | 58.3 |  |  | 3.2 | 61.5 | 61.9 | 61.6 | 64.8 | 67.4 | 63.8 | 56.9 | top, guide |  |
| 27 | Silithid Queen's Husk (286590) | 65.4 |  |  |  | 65.4 | 61.1 | 65.4 | 64.8 | 67.0 | 63.8 | 57.3 | top |  |
| 28 | Tunic of the Restless (278449) | 41.1 |  |  |  | 41.1 | 66.9 | 42.0 | 55.9 | 57.8 | 47.6 | 39.3 | top |  |
| 29 | Lightforge Breastplate (16726) | 62.4 |  |  | 1.4 | 63.8 | 60.7 | 63.8 | 64.1 | 66.7 | 62.4 | 56.0 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Breastplate of Bloodthirst (12757) | 44.6 |  |  |  | 44.6 | 66.3 | 45.2 | 58.2 | 61.6 | 50.7 | 42.8 | top |  |
| 32 | Burnished Pridescales (280073) | 56.6 |  |  |  | 56.6 | 65.4 | 56.4 | 57.8 | 59.6 | 54.2 | 48.4 | top, guide |  |
| 33 | Vest of the Lightless Sky (278509) | 52.5 |  |  |  | 52.5 | 65.4 | 52.5 | 57.8 | 58.9 | 54.8 | 48.7 | top |  |
| 47 | Beaststalker's Tunic (16674) | 43.5 |  |  | 2.9 | 46.4 | 54.0 | 46.9 | 55.6 | 59.9 | 51.3 | 43.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Imperial Plate Chest (12422) | 52.8 |  |  | 2.6 | 55.4 | 54.3 | 55.3 | 56.6 | 59.3 | 54.4 | 49.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 63 | Dawn Armor (252483) | 33.4 |  |  |  | 33.4 | 54.9 | 34.0 | 44.4 | 48.4 | 41.0 | 32.6 | guide |  |
| 80 | Shadowcraft Tunic (16721) | 29.7 |  |  | 2.9 | 32.6 | 50.6 | 33.2 | 43.8 | 47.0 | 38.2 | 31.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Defias Enforcer's Chest (287020) | 30.8 |  |  |  | 30.8 | 39.7 | 31.3 | 40.3 | 43.9 | 36.3 | 30.5 | unvalued: set not in the sim |  |
| 138 | Vest of Elements (16666) | 31.7 |  |  | 1.4 | 33.1 | 32.7 | 33.7 | 34.9 | 36.1 | 33.1 | 29.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Stormshroud Armor (15056) | 26.6 |  |  | 0.8 | 27.4 | 24.0 | 27.0 | 30.0 | 30.2 | 31.3 | 26.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 167 | Dragonscale Breastplate (8367) | 28.8 |  |  |  | 28.8 | 28.1 | 28.9 | 30.4 | 29.0 | 28.4 | 26.5 | unvalued: unmodelled use |  |
| 206 | Wildheart Vest (16706) | 19.5 |  |  | 3.2 | 22.7 | 22.2 | 22.9 | 24.1 | 24.8 | 22.6 | 20.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 209 | Dreadmist Robe (16700) | 19.5 |  |  | 1.4 | 20.9 | 21.1 | 21.5 | 24.3 | 23.8 | 20.9 | 19.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 242 | Devout Robe (16690) | 14.7 |  |  | 1.4 | 16.1 | 15.9 | 16.3 | 17.8 | 18.1 | 16.2 | 14.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 250 | Magister's Robes (16688) | 12.1 |  |  | 1.4 | 13.5 | 13.4 | 13.8 | 14.8 | 15.1 | 13.8 | 12.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 290 | Twilight Cultist Robe (20407) | 4.4 |  |  |  | 4.4 | 4.2 | 4.4 | 4.2 | 4.6 | 4.2 | 3.7 | unvalued: set not in the sim |  |

## wrist (38 of 1549 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Vambraces of Bound Spirit (278445) | 37.9 |  |  |  | 37.9 | 43.7 | 37.8 | 49.2 | 53.0 | 45.1 | 38.4 | top |  |
| 2 | Dream Prison Shackles (278507) | 35.5 |  |  |  | 35.5 | 47.6 | 35.7 | 42.1 | 44.7 | 38.7 | 32.6 | top |  |
| 3 | Bracers of Borrowed Power (280211) | 39.3 |  |  |  | 39.3 | 42.4 | 39.4 | 43.6 | 46.5 | 41.0 | 35.9 | top | yes |
| 4 | Kindred Bands (278499) | 28.7 |  |  |  | 28.7 | 45.8 | 29.2 | 37.2 | 39.3 | 32.1 | 26.4 | top |  |
| 5 | Wristguards of Heroism (226865) | 32.8 |  |  | 4.0 | 36.8 | 39.7 | 36.9 | 42.3 | 45.2 | 39.7 | 34.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Bearclaw Bracers (278322) | 44.4 |  |  |  | 44.4 | 40.7 | 44.3 | 43.4 | 44.3 | 43.3 | 39.6 | top |  |
| 7 | Berserker Bracers (19578) | 37.7 |  |  |  | 37.7 | 40.6 | 37.7 | 41.7 | 44.3 | 39.2 | 34.6 | top, current |  |
| 8 | Nightwarden Bindings (278977) | 21.5 |  |  |  | 21.5 | 44.1 | 21.9 | 30.2 | 31.3 | 24.6 | 19.9 | top |  |
| 9 | Bracers of Heroism (226863) | 33.6 |  |  | 4.0 | 37.6 | 39.0 | 37.7 | 40.8 | 42.8 | 38.4 | 34.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Bracers of Royal Authority (278549) | 37.6 |  |  |  | 37.6 | 42.4 | 37.3 | 38.6 | 39.7 | 36.3 | 33.1 | top |  |
| 11 | Astral Bindings (278300) | 19.3 |  |  |  | 19.3 | 25.0 | 19.2 | 40.6 | 40.6 | 25.7 | 21.4 | top |  |
| 12 | Bracers of Valor (16735) | 29.0 |  |  | 3.8 | 32.8 | 35.0 | 32.9 | 37.1 | 39.5 | 34.9 | 30.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Deepwell Armguards (278657) | 34.2 |  |  |  | 34.2 | 27.8 | 34.7 | 39.0 | 39.4 | 33.6 | 28.2 | top |  |
| 14 | Berserker Bracers (19580) | 32.3 |  |  |  | 32.3 | 34.8 | 32.3 | 35.7 | 37.9 | 33.6 | 29.6 | top |  |
| 15 | Vigorsteel Vambraces (13951) | 31.2 |  |  |  | 31.2 | 36.2 | 31.5 | 35.6 | 37.3 | 32.3 | 27.9 | top |  |
| 16 | Gargantuan Wristguards (280010) | 29.2 |  |  |  | 29.2 | 37.1 | 29.1 | 30.5 | 30.9 | 27.7 | 24.9 | top, guide |  |
| 17 | Spike Crested Bracers (280061) | 28.0 |  |  |  | 28.0 | 36.9 | 27.8 | 29.1 | 29.3 | 26.3 | 23.6 | top, guide |  |
| 18 | Fel Hardened Bracers (18754) | 30.0 |  |  |  | 30.0 | 31.8 | 29.9 | 33.9 | 36.4 | 32.1 | 27.9 | top |  |
| 19 | Stillwind's Bindings (278502) | 20.2 |  |  |  | 20.2 | 36.1 | 20.6 | 27.4 | 28.5 | 22.8 | 18.8 | top |  |
| 20 | Sentinel's Wristguards (250582) | 23.4 |  |  |  | 23.4 | 29.0 | 23.2 | 31.7 | 36.0 | 29.9 | 24.1 | top |  |
| 21 | Scarlet Forgemaster's Bindings (284091) | 28.4 |  |  |  | 28.4 | 31.9 | 28.7 | 33.2 | 35.9 | 30.8 | 26.0 | top |  |
| 22 | Black Steel Bindings (22205) | 29.0 |  |  |  | 29.0 | 31.4 | 29.2 | 32.5 | 34.6 | 30.4 | 26.5 | top, guide |  |
| 23 | Bracers of Unending Watch (278978) | 28.4 |  |  |  | 28.4 | 20.6 | 29.0 | 34.5 | 34.0 | 27.9 | 22.9 | top |  |
| 24 | Warder's Wristguards (250583) | 21.0 |  |  |  | 21.0 | 26.6 | 21.1 | 29.4 | 33.7 | 27.8 | 22.0 | top |  |
| 25 | Lightforge Bracers (16722) | 27.4 |  |  | 1.4 | 28.8 | 30.3 | 28.9 | 31.5 | 33.4 | 29.7 | 26.2 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Vambraces of the Sadist (13400) | 32.7 |  |  |  | 32.7 | 29.0 | 32.5 | 30.7 | 31.4 | 31.7 | 28.8 | top, guide |  |
| 29 | Battleborn Armbraces (12936) | 26.1 |  |  |  | 26.1 | 32.3 | 25.9 | 23.2 | 22.8 | 23.8 | 21.3 | top, guide |  |
| 32 | Beaststalker's Bindings (16681) | 19.4 |  |  | 2.9 | 22.3 | 27.9 | 22.7 | 28.6 | 31.1 | 26.0 | 21.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Gordok Bracers of Power (18533) | 29.1 |  |  |  | 29.1 | 28.8 | 28.9 | 29.6 | 31.0 | 28.5 | 25.8 | top |  |
| 38 | Slashclaw Bracers (13211) | 17.9 |  |  |  | 17.9 | 30.4 | 18.0 | 21.4 | 21.8 | 18.2 | 15.4 | guide |  |
| 39 | Tranquil Wristguards (279256) | 27.6 |  |  |  | 27.6 | 27.5 | 27.6 | 29.4 | 30.2 | 27.3 | 25.1 | top |  |
| 57 | Imperial Plate Bracers (12425) | 22.6 |  |  | 2.6 | 25.2 | 24.8 | 25.2 | 25.9 | 27.0 | 24.8 | 22.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 66 | Shadowcraft Bracers (16710) | 14.3 |  |  | 2.9 | 17.2 | 23.0 | 17.6 | 23.5 | 25.7 | 21.0 | 17.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Bindings of Elements (16671) | 14.2 |  |  | 1.4 | 15.6 | 18.2 | 15.7 | 16.4 | 16.6 | 15.1 | 13.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Dreadmist Bracers (16703) | 9.4 |  |  | 1.4 | 10.8 | 10.7 | 11.0 | 12.2 | 12.2 | 10.9 | 10.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Wildheart Bracers (16714) | 6.5 |  |  | 3.2 | 9.7 | 9.7 | 9.6 | 9.6 | 10.0 | 9.6 | 9.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Devout Bracers (16697) | 7.2 |  |  | 1.4 | 8.6 | 8.5 | 8.7 | 9.6 | 9.6 | 8.7 | 8.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Magister's Bindings (16683) | 6.4 |  |  | 1.4 | 7.8 | 8.0 | 8.1 | 9.1 | 8.7 | 7.8 | 7.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (44 of 1914 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gauntlets of Glory (280899) | 49.5 |  |  | 5.6 | 55.1 | 60.8 | 55.2 | 79.0 | 79.3 | 59.3 | 52.0 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Handguards of Glory (280905) | 54.7 |  |  |  | 54.7 | 63.7 | 54.7 | 68.3 | 75.5 | 64.1 | 53.4 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 3 | Gauntlets of Glory (273945) | 42.7 |  |  | 5.6 | 48.4 | 53.4 | 48.5 | 70.0 | 70.1 | 52.1 | 45.8 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Great-Horn Gauntlets (278537) | 58.8 |  |  |  | 58.8 | 66.1 | 58.4 | 57.9 | 58.3 | 56.0 | 51.0 | top |  |
| 5 | Huntmaster's Gauntlets (278277) | 47.5 |  |  |  | 47.5 | 48.3 | 47.4 | 65.3 | 64.3 | 48.4 | 43.5 | top |  |
| 6 | Handguards of Heroism (226870) | 42.4 |  |  | 4.0 | 46.4 | 52.7 | 46.2 | 60.8 | 65.3 | 55.3 | 46.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Suffocating Gauntlets (278418) | 48.3 |  |  |  | 48.3 | 54.8 | 48.7 | 64.6 | 64.6 | 60.1 | 47.7 | top |  |
| 8 | Handguards of Glory (273949) | 47.4 |  |  |  | 47.4 | 54.7 | 47.4 | 58.5 | 64.5 | 54.9 | 46.0 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 9 | Heavy Thorium Gauntlets (279264) | 45.3 |  |  |  | 45.3 | 53.8 | 44.9 | 57.3 | 64.5 | 54.7 | 45.3 | top, guide |  |
| 10 | Talons of the Iron Raven (279503) | 22.8 |  |  |  | 22.8 | 34.9 | 22.5 | 64.1 | 62.8 | 33.9 | 27.3 | top |  |
| 11 | Raider Gauntlets (272095) | 53.2 |  |  |  | 53.2 | 57.0 | 53.2 | 58.5 | 62.2 | 55.1 | 48.6 | top |  |
| 12 | Chillhowl's Dominion (279493) | 49.4 |  |  |  | 49.4 | 53.2 | 49.0 | 55.5 | 60.6 | 53.5 | 46.1 | top |  |
| 13 | Stronghold Gauntlets (12639) | 47.1 |  |  |  | 47.1 | 47.0 | 47.0 | 53.2 | 55.2 | 51.3 | 44.9 | top, guide |  |
| 14 | Force Imbued Gauntlets (18383) | 36.9 | 4.3 |  |  | 41.3 | 45.2 | 41.3 | 48.4 | 53.4 | 46.5 | 39.1 | top |  |
| 15 | Sentinel's Gloves (250552) | 35.6 |  |  |  | 35.6 | 43.3 | 35.4 | 47.1 | 53.2 | 44.5 | 36.1 | top |  |
| 16 | Boneclenched Gauntlets (14525) | 40.7 |  |  |  | 40.7 | 45.4 | 40.5 | 48.4 | 53.2 | 46.0 | 39.0 | top |  |
| 17 | Raider Gauntlets (272096) | 45.0 |  |  |  | 45.0 | 48.5 | 45.0 | 49.6 | 52.9 | 46.8 | 41.2 | top |  |
| 18 | Gauntlets of Heroism (226861) | 48.7 |  |  | 4.0 | 52.7 | 49.0 | 52.5 | 51.5 | 52.7 | 51.4 | 47.3 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 19 | Stonegrip Gauntlets (13072) | 36.0 |  |  |  | 36.0 | 42.8 | 35.8 | 46.2 | 52.1 | 43.9 | 35.9 | top |  |
| 20 | Gauntlets of Valor (16737) | 37.8 |  |  | 3.8 | 41.5 | 45.2 | 41.4 | 46.9 | 50.9 | 45.0 | 39.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Deathbone Gauntlets (14622) | 32.2 |  |  | 2.5 | 34.7 | 41.3 | 34.7 | 44.8 | 50.7 | 42.7 | 34.7 | set partner |  |
| 22 | Venomclasp Gauntlets (278938) | 49.8 |  |  |  | 49.8 | 45.4 | 50.0 | 48.9 | 50.4 | 48.8 | 43.7 | top |  |
| 23 | Gloves of Bitter Service (278464) | 25.8 |  |  |  | 25.8 | 45.9 | 25.4 | 49.2 | 50.2 | 34.0 | 27.8 | top |  |
| 29 | Voone's Vice Grips (13963) | 28.8 |  |  |  | 28.8 | 47.0 | 29.1 | 34.2 | 34.5 | 29.1 | 24.9 | top, guide |  |
| 30 | Godhunter Grips (278390) | 33.8 |  |  |  | 33.8 | 46.7 | 34.1 | 43.0 | 45.5 | 37.9 | 32.6 | top |  |
| 31 | Reiver Claws (13162) | 46.6 |  |  |  | 46.6 | 42.6 | 46.4 | 45.4 | 46.5 | 45.3 | 41.1 | top, guide |  |
| 33 | Octofinger Gauntlets (280086) | 34.9 |  |  |  | 34.9 | 45.2 | 34.9 | 44.4 | 45.7 | 38.6 | 32.0 | guide |  |
| 34 | Legionmaster's Handgrips (278988) | 36.4 |  |  |  | 36.4 | 45.7 | 37.0 | 36.7 | 35.0 | 34.6 | 31.3 | top |  |
| 43 | Starbreaker Gauntlets (278496) | 42.8 |  |  |  | 42.8 | 39.4 | 42.4 | 41.3 | 42.1 | 41.6 | 38.4 | top |  |
| 47 | Gordok's Handguards (18366) | 42.2 |  |  |  | 42.2 | 38.2 | 42.0 | 40.3 | 41.5 | 41.0 | 37.1 | top |  |
| 50 | Gemcutter's Grips (278918) | 41.4 |  |  |  | 41.4 | 38.2 | 41.1 | 40.8 | 40.9 | 40.5 | 38.3 | top |  |
| 62 | Lightforge Gauntlets (16724) | 34.8 |  |  | 1.4 | 36.2 | 35.5 | 36.1 | 36.7 | 38.5 | 35.5 | 31.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Imperial Plate Gauntlets (250589) | 33.4 |  |  | 2.6 | 36.0 | 35.3 | 35.9 | 37.0 | 38.5 | 35.3 | 32.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 70 | Savage Gladiator Grips (11730) | 27.5 |  |  | 3.2 | 30.7 | 33.8 | 31.0 | 35.5 | 37.5 | 32.7 | 28.7 | set partner |  |
| 78 | Beaststalker's Gloves (16676) | 24.5 |  |  | 2.9 | 27.3 | 32.3 | 27.8 | 33.4 | 36.1 | 30.7 | 25.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Shadowcraft Gloves (16712) | 22.1 |  |  | 2.9 | 25.0 | 30.6 | 25.3 | 31.4 | 33.7 | 28.5 | 24.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 132 | Gauntlets of Elements (16672) | 17.0 |  |  | 1.4 | 18.4 | 27.0 | 18.4 | 18.8 | 18.8 | 17.1 | 15.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Dreadmist Wraps (16705) | 13.8 |  |  | 1.4 | 15.2 | 25.1 | 15.3 | 17.2 | 16.2 | 14.0 | 12.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Stormshroud Gloves (21278) | 16.0 |  |  | 0.8 | 16.8 | 23.5 | 16.5 | 14.3 | 13.1 | 14.8 | 13.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 199 | Gloves of Holy Might (867) | 14.9 |  |  |  | 14.9 | 11.9 | 14.8 | 12.4 | 12.2 | 14.2 | 13.3 | guide |  |
| 214 | Magister's Gloves (16684) | 9.0 |  |  | 1.4 | 10.4 | 10.4 | 10.6 | 11.5 | 11.7 | 10.6 | 9.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Devout Gloves (16692) | 8.9 |  |  | 1.4 | 10.3 | 10.2 | 10.5 | 11.4 | 11.6 | 10.4 | 9.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Wildheart Gloves (16717) | 6.2 |  |  | 3.2 | 9.4 | 9.1 | 9.4 | 9.2 | 9.7 | 9.3 | 8.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 256 | Edgemaster's Handguards (14551) | 8.5 |  | -21.2 |  | -12.7 | -12.0 | -12.8 | 1.6 | -0.5 | -11.7 | -13.3 | guide |  |

## waist (40 of 1785 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Belt of Fallen Kingdoms (278513) | 45.6 |  |  |  | 45.6 | 54.5 | 45.4 | 61.2 | 66.8 | 56.3 | 47.3 | top |  |
| 2 | Waistguard of Heroism (226866) | 41.9 |  |  | 4.0 | 45.8 | 52.5 | 45.8 | 55.8 | 61.0 | 52.5 | 44.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Cord of Ancient Burden (278497) | 29.6 |  |  |  | 29.6 | 49.2 | 30.0 | 52.0 | 60.9 | 46.6 | 35.1 | top |  |
| 4 | Valiant's Waistguard (272403) | 44.6 |  |  |  | 44.6 | 53.6 | 45.1 | 54.2 | 59.2 | 50.1 | 42.2 | top, guide |  |
| 5 | Shattering Star Girdle (278303) | 57.0 |  |  |  | 57.0 | 58.1 | 56.9 | 57.3 | 57.9 | 55.2 | 50.3 | top, current | yes |
| 6 | Rootbound Girdle (278240) | 41.1 |  |  |  | 41.1 | 54.9 | 41.3 | 49.1 | 52.2 | 45.0 | 37.9 | top |  |
| 7 | Belt of Valor (16736) | 36.6 |  |  | 3.8 | 40.4 | 47.2 | 40.3 | 49.4 | 54.4 | 46.7 | 39.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Belt of Heroism (226864) | 42.0 |  |  | 4.0 | 46.0 | 49.3 | 46.1 | 50.9 | 53.9 | 47.9 | 42.3 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Lover's Guile (278965) | 32.9 |  |  |  | 32.9 | 53.5 | 33.2 | 43.1 | 44.9 | 36.7 | 31.1 | top |  |
| 10 | Handcrafted Mastersmith Girdle (13502) | 45.3 |  |  |  | 45.3 | 48.1 | 45.4 | 49.2 | 52.9 | 46.9 | 40.5 | top, guide |  |
| 11 | Girdle of the Drowned (278424) | 43.3 |  |  |  | 43.3 | 52.9 | 43.2 | 44.9 | 45.7 | 41.6 | 37.5 | top |  |
| 12 | Primeval Beast Girdle (278393) | 37.8 |  |  |  | 37.8 | 42.7 | 37.9 | 46.5 | 51.8 | 44.1 | 36.3 | top |  |
| 13 | Brigam Girdle (13142) | 41.8 |  |  |  | 41.8 | 51.3 | 41.7 | 43.9 | 44.4 | 40.0 | 36.1 | top, guide |  |
| 14 | Frost Giant Belt (279517) | 50.6 |  |  |  | 50.6 | 47.0 | 50.2 | 49.0 | 50.4 | 49.2 | 45.0 | top |  |
| 15 | Waistguard of the Inexorable (278944) | 46.9 |  |  |  | 46.9 | 46.1 | 46.8 | 48.4 | 50.5 | 46.0 | 41.5 | top |  |
| 16 | Sentinel's Waistguard (250572) | 33.9 |  |  |  | 33.9 | 41.1 | 33.7 | 44.4 | 50.0 | 42.0 | 34.4 | top, guide |  |
| 17 | Warbelt of the Wildlord (279497) | 41.7 |  |  |  | 41.7 | 49.9 | 41.5 | 44.3 | 44.7 | 40.4 | 37.2 | top |  |
| 18 | Deathbone Girdle (14620) | 30.7 |  |  | 2.5 | 33.2 | 39.1 | 33.2 | 42.6 | 47.9 | 40.4 | 33.1 | top |  |
| 19 | Defiler's Plate Girdle (20204) | 44.1 |  |  | 3.4 | 47.5 | 43.8 | 47.2 | 45.7 | 46.9 | 46.2 | 42.5 | top |  |
| 20 | Waistguard of Hidden Splendor (278916) | 47.2 |  |  |  | 47.2 | 39.9 | 47.2 | 42.3 | 43.1 | 45.7 | 41.2 | top |  |
| 21 | Stonewall Girdle (11703) | 38.7 |  |  |  | 38.7 | 40.6 | 38.7 | 42.9 | 46.8 | 41.3 | 35.2 | top |  |
| 22 | Blackmaw Chain Belt (280067) | 27.0 |  |  |  | 27.0 | 36.6 | 27.4 | 42.4 | 46.1 | 36.4 | 28.3 | top |  |
| 23 | Officer's Waistguard (250571) | 37.6 |  |  |  | 37.6 | 41.1 | 37.8 | 42.5 | 45.3 | 39.6 | 34.6 | top, guide |  |
| 26 | Girdle of Living Granite (278268) | 37.5 |  |  |  | 37.5 | 25.3 | 38.2 | 43.9 | 43.9 | 36.3 | 28.7 | top |  |
| 30 | Goregasher Support (275623) | 38.5 |  |  |  | 38.5 | 37.5 | 38.5 | 40.0 | 41.5 | 37.8 | 34.1 | top |  |
| 33 | Omokk's Girth Restrainer (13959) | 41.1 |  |  |  | 41.1 | 37.4 | 40.8 | 39.2 | 40.2 | 39.9 | 36.3 | top, guide |  |
| 35 | Moonsplitter Cord (278308) | 24.5 |  |  |  | 24.5 | 40.9 | 24.8 | 30.9 | 32.8 | 28.8 | 23.4 | top |  |
| 38 | Defiler's Lamellar Girdle (20177) | 40.3 |  |  |  | 40.3 | 36.6 | 40.0 | 38.0 | 39.1 | 39.0 | 35.5 | top |  |
| 41 | Belt of Faded Steps (278416) | 39.7 |  |  |  | 39.7 | 36.4 | 39.4 | 38.9 | 39.3 | 38.7 | 35.8 | top |  |
| 50 | Lightforge Belt (16723) | 31.6 |  |  | 1.4 | 33.0 | 37.5 | 33.0 | 33.8 | 34.8 | 31.9 | 28.7 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Girdle of Extracted Answers (276742) | 34.0 |  |  |  | 34.0 | 33.4 | 34.0 | 35.5 | 36.9 | 33.5 | 30.2 | guide |  |
| 67 | Imperial Plate Belt (12424) | 29.6 |  |  | 2.6 | 32.2 | 31.7 | 32.1 | 33.2 | 34.5 | 31.6 | 28.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 80 | Shadowcraft Belt (16713) | 21.5 |  |  | 2.9 | 24.3 | 29.9 | 24.6 | 30.8 | 33.0 | 27.8 | 24.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Defiler's Leather Girdle (20190) | 28.6 |  |  | 3.4 | 32.0 | 29.4 | 31.7 | 30.5 | 30.6 | 31.1 | 29.2 | set partner |  |
| 89 | Beaststalker's Belt (16680) | 22.4 |  |  | 2.9 | 25.3 | 29.0 | 25.5 | 29.5 | 31.7 | 27.5 | 23.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Cord of Elements (16673) | 19.5 |  |  | 1.4 | 20.9 | 21.0 | 21.1 | 21.9 | 22.4 | 20.5 | 18.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Wildheart Belt (16716) | 11.9 |  |  | 3.2 | 15.1 | 14.9 | 15.3 | 16.2 | 16.5 | 15.1 | 13.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 189 | Dreadmist Belt (16702) | 10.3 |  |  | 1.4 | 11.7 | 11.8 | 12.0 | 13.4 | 13.3 | 11.9 | 11.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 208 | Magister's Belt (16685) | 7.3 |  |  | 1.4 | 8.7 | 8.9 | 9.0 | 9.8 | 9.8 | 8.9 | 8.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 215 | Devout Belt (16696) | 5.7 |  |  | 1.4 | 7.1 | 7.0 | 7.2 | 7.6 | 7.8 | 7.1 | 6.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (45 of 2136 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talusguard Legplates (278920) | 86.4 |  |  |  | 86.4 | 94.9 | 86.2 | 103.3 | 104.5 | 98.3 | 84.8 | top |  |
| 2 | Legplates of Glory (280901) | 80.4 |  |  | 5.6 | 86.0 | 102.1 | 86.2 | 94.6 | 98.7 | 87.5 | 77.4 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Mortal King Legguards (278486) | 75.9 |  |  |  | 75.9 | 79.6 | 75.8 | 99.8 | 100.6 | 80.0 | 70.2 | top |  |
| 4 | Legguards of Glory (280907) | 69.6 |  |  |  | 69.6 | 81.6 | 69.2 | 89.9 | 99.0 | 84.3 | 70.5 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 5 | Legguards of Heroism (226868) | 76.1 |  |  | 4.0 | 80.0 | 85.3 | 79.9 | 90.9 | 94.3 | 86.5 | 76.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Azerothium Legplates (279265) | 73.3 |  |  |  | 73.3 | 79.4 | 73.7 | 82.5 | 87.8 | 76.9 | 67.1 | top, guide |  |
| 7 | Legplates of Glory (273944) | 68.1 |  |  | 5.6 | 73.7 | 87.2 | 73.9 | 81.2 | 84.8 | 75.2 | 66.5 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 8 | Outrider's Plate Legguards (22651) | 78.6 |  |  |  | 78.6 | 84.5 | 78.2 | 79.0 | 80.2 | 75.7 | 68.8 | top |  |
| 9 | Legplates of Valor (16732) | 71.2 |  |  | 3.8 | 74.9 | 79.4 | 75.0 | 82.0 | 84.3 | 77.9 | 70.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Legguards of Glory (273948) | 58.3 |  |  |  | 58.3 | 68.7 | 58.0 | 75.8 | 83.4 | 71.0 | 59.4 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 11 | Legplates of Predatory Instinct (278411) | 69.2 |  |  |  | 69.2 | 83.3 | 69.1 | 71.5 | 73.1 | 66.4 | 59.6 | top |  |
| 12 | Legguards of the Last Stand (278267) | 61.1 |  |  |  | 61.1 | 68.1 | 61.7 | 77.1 | 81.7 | 72.7 | 59.0 | top |  |
| 13 | Cloudkeeper Legplates (14554) | 65.6 |  |  |  | 65.6 | 72.4 | 66.0 | 74.5 | 79.9 | 69.7 | 60.2 | top |  |
| 14 | Warmaster Legguards (12935) | 52.4 |  |  |  | 52.4 | 59.5 | 52.1 | 72.0 | 76.4 | 64.0 | 52.4 | top |  |
| 15 | Titanic Leggings (22385) | 59.1 |  |  |  | 59.1 | 75.5 | 58.3 | 56.1 | 56.3 | 54.8 | 49.8 | top, guide |  |
| 16 | Greatbear Legguards (278958) | 39.2 |  |  |  | 39.2 | 53.8 | 39.3 | 72.0 | 75.5 | 52.7 | 43.0 | top |  |
| 17 | Legplates of Heroism (226859) | 61.5 |  |  | 4.0 | 65.4 | 69.3 | 65.5 | 70.8 | 75.3 | 67.4 | 59.7 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 18 | Outrider's Chain Leggings (22673) | 53.5 |  |  |  | 53.5 | 73.6 | 54.3 | 65.5 | 69.8 | 60.3 | 50.1 | top |  |
| 19 | Legplates of Vigilance (22328) | 49.4 |  |  |  | 49.4 | 69.4 | 49.2 | 65.0 | 72.5 | 60.2 | 48.2 | top, guide |  |
| 20 | Wraithplate Leggings (18690) | 57.9 |  |  |  | 57.9 | 60.9 | 58.0 | 67.4 | 71.7 | 63.2 | 54.3 | top |  |
| 21 | Enchanted Thorium Leggings (12619) | 56.5 |  |  |  | 56.5 | 61.6 | 56.3 | 65.6 | 71.5 | 62.4 | 53.3 | top |  |
| 22 | Reinforced Muck Protectors (279902) | 55.8 |  |  |  | 55.8 | 60.8 | 55.6 | 65.0 | 70.9 | 61.7 | 52.7 | top |  |
| 23 | Dusksong Dungarees (278294) | 42.7 |  |  |  | 42.7 | 52.4 | 43.4 | 70.0 | 68.0 | 51.0 | 43.2 | top |  |
| 24 | Deathbone Legguards (14623) | 45.4 |  |  | 2.5 | 47.9 | 56.3 | 47.9 | 61.2 | 69.0 | 58.3 | 47.4 | set partner |  |
| 26 | Direwing Legguards (13075) | 56.3 |  |  |  | 56.3 | 61.1 | 56.6 | 62.8 | 67.5 | 59.2 | 51.1 | top |  |
| 27 | Legplates of Reinforced Crystal (280024) | 64.8 |  |  |  | 64.8 | 60.5 | 64.7 | 64.3 | 66.2 | 63.3 | 57.3 | top, guide |  |
| 28 | Prestor's Stride (278553) | 46.7 |  |  |  | 46.7 | 66.1 | 47.4 | 58.4 | 62.2 | 51.7 | 43.0 | top |  |
| 33 | Handcrafted Mastersmith Leggings (13498) | 48.2 |  |  |  | 48.2 | 48.6 | 47.8 | 63.7 | 63.2 | 48.5 | 43.5 | guide |  |
| 35 | Undertow Legplates (278932) | 63.4 |  |  |  | 63.4 | 57.7 | 62.8 | 58.4 | 60.9 | 61.2 | 55.5 | top |  |
| 36 | Lightforge Legplates (16728) | 54.0 |  |  | 1.4 | 55.4 | 58.0 | 55.5 | 59.6 | 63.4 | 56.7 | 50.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Nightsaber Leggings (279488) | 42.6 |  |  |  | 42.6 | 63.4 | 43.5 | 56.9 | 59.9 | 48.6 | 40.5 | top |  |
| 38 | Eldritch Reinforced Legplates (18380) | 61.8 |  |  |  | 61.8 | 57.5 | 61.6 | 61.3 | 62.8 | 60.4 | 55.2 | top |  |
| 46 | Savage Gladiator Leggings (11728) | 42.2 |  |  | 3.2 | 45.4 | 52.1 | 45.9 | 54.2 | 57.8 | 49.7 | 43.1 | set partner |  |
| 48 | Imperial Plate Leggings (12429) | 49.9 |  |  | 2.6 | 52.6 | 51.6 | 52.5 | 54.0 | 56.4 | 51.6 | 46.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 51 | Krol'dok Warplate Legplates (287013) | 41.3 |  |  |  | 41.3 | 46.4 | 41.2 | 50.3 | 55.5 | 47.5 | 39.7 | unvalued: set not in the sim |  |
| 66 | Beaststalker's Pants (16678) | 34.1 |  |  | 2.9 | 37.0 | 46.8 | 37.6 | 46.7 | 51.6 | 43.2 | 35.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Shadowcraft Pants (16709) | 27.3 |  |  | 2.9 | 30.2 | 39.8 | 30.9 | 41.0 | 44.8 | 36.6 | 30.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Blademaster Leggings (12963) | 25.0 |  |  |  | 25.0 | 38.9 | 24.3 | 38.4 | 38.9 | 33.3 | 26.2 | guide |  |
| 137 | Defias Enforcer's Legguards (276746) | 16.5 |  |  |  | 16.5 | 34.3 | 16.8 | 23.8 | 25.9 | 20.2 | 15.6 | unvalued: set not in the sim |  |
| 165 | Wildheart Kilt (16719) | 24.4 |  |  | 3.2 | 27.6 | 27.6 | 27.7 | 29.5 | 30.1 | 27.6 | 25.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Stormshroud Pants (15057) | 25.1 |  |  | 0.8 | 25.9 | 22.7 | 25.6 | 28.6 | 28.7 | 29.9 | 25.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 177 | Kilt of Elements (16668) | 23.9 |  |  | 1.4 | 25.3 | 24.9 | 25.7 | 26.1 | 27.1 | 25.1 | 22.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Magister's Leggings (16687) | 14.7 |  |  | 1.4 | 16.1 | 25.0 | 16.2 | 18.0 | 17.2 | 15.1 | 13.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 209 | Dreadmist Leggings (16699) | 15.7 |  |  | 1.4 | 17.1 | 16.9 | 17.4 | 19.2 | 19.4 | 17.4 | 15.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Devout Skirt (16694) | 13.3 |  |  | 1.4 | 14.7 | 14.5 | 14.9 | 16.3 | 16.6 | 14.9 | 13.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (41 of 1790 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sabatons of Glory (280906) | 52.1 |  |  |  | 52.1 | 59.2 | 51.9 | 74.9 | 78.9 | 60.8 | 51.0 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 2 | Monolith Sabatons (278439) | 51.7 |  |  |  | 51.7 | 69.3 | 51.4 | 62.8 | 66.8 | 58.3 | 49.2 | top |  |
| 3 | Greaves of Glory (280900) | 63.0 |  |  | 5.6 | 68.6 | 64.1 | 68.4 | 67.2 | 69.1 | 66.9 | 61.3 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 4 | Earthshaker Sabatons (278961) | 47.7 |  |  |  | 47.7 | 47.8 | 47.5 | 68.2 | 66.5 | 48.4 | 43.2 | top |  |
| 5 | Sabatons of Glory (273951) | 45.2 |  |  |  | 45.2 | 50.8 | 45.0 | 64.4 | 67.6 | 52.1 | 43.9 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 6 | Battleboots of Heroism (226857) | 51.7 |  |  | 4.0 | 55.7 | 65.0 | 55.5 | 57.9 | 58.9 | 53.6 | 48.8 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Sabatons of Heroism (226871) | 51.8 |  |  | 4.0 | 55.7 | 64.0 | 55.7 | 61.3 | 63.8 | 56.7 | 50.3 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Rootbreaker Boots (278214) | 53.0 |  |  |  | 53.0 | 57.1 | 53.2 | 58.7 | 62.8 | 55.4 | 48.1 | top |  |
| 9 | Greaves of Glory (273947) | 54.5 |  |  | 5.6 | 60.1 | 55.8 | 59.8 | 58.3 | 59.9 | 58.5 | 53.7 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 10 | Defiler's Plate Greaves (20208) | 44.9 |  |  | 3.4 | 48.3 | 52.3 | 48.5 | 53.5 | 57.2 | 50.6 | 44.3 | top |  |
| 11 | Boots of Valor (16734) | 44.2 |  |  | 3.8 | 48.0 | 50.5 | 48.2 | 53.5 | 56.9 | 50.3 | 44.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Grimy Metal Boots (18521) | 45.2 |  |  |  | 45.2 | 47.4 | 44.9 | 52.9 | 56.3 | 49.3 | 41.8 | top, guide |  |
| 13 | Depleted Thorium Sabatons (279263) | 51.4 |  |  |  | 51.4 | 50.6 | 51.6 | 53.6 | 55.9 | 51.1 | 45.8 | top |  |
| 14 | Boots of Emerald Lightning (278444) | 35.4 |  |  |  | 35.4 | 55.6 | 36.0 | 44.7 | 47.5 | 39.2 | 32.2 | top |  |
| 15 | Ribsteel Footguards (13259) | 46.6 |  |  |  | 46.6 | 49.6 | 46.9 | 52.0 | 55.2 | 48.5 | 42.2 | top, guide |  |
| 16 | Ashleaf Treads (278409) | 35.5 |  |  |  | 35.5 | 53.8 | 35.3 | 46.8 | 49.2 | 40.8 | 34.8 | top |  |
| 17 | Shalehusk Boots (11787) | 38.1 |  |  |  | 38.1 | 41.5 | 38.0 | 50.0 | 53.4 | 45.0 | 36.3 | top |  |
| 18 | Pulsewalker Boots (278919) | 41.5 |  |  |  | 41.5 | 47.2 | 42.0 | 48.8 | 52.5 | 46.8 | 39.3 | top |  |
| 19 | Sapphiron's Scale Boots (13070) | 43.3 |  |  |  | 43.3 | 46.1 | 43.5 | 47.7 | 50.8 | 44.9 | 39.2 | top, guide |  |
| 20 | Direclaw Greaves (278459) | 50.6 |  |  |  | 50.6 | 46.7 | 50.1 | 47.0 | 49.2 | 48.8 | 44.3 | top |  |
| 21 | Deathbone Sabatons (14621) | 32.4 |  |  | 2.5 | 34.9 | 41.3 | 34.8 | 44.4 | 50.5 | 42.8 | 34.6 | top |  |
| 22 | Sentinel's Sabatons (250562) | 35.8 |  |  |  | 35.8 | 42.0 | 35.5 | 45.0 | 50.5 | 42.8 | 35.4 | top |  |
| 23 | Defiler's Lamellar Greaves (20181) | 42.1 |  |  |  | 42.1 | 46.0 | 42.2 | 46.7 | 50.4 | 44.3 | 38.2 | top |  |
| 24 | Master Cannoneer Boots (13381) | 43.5 |  |  |  | 43.5 | 43.4 | 43.8 | 49.2 | 48.7 | 46.1 | 39.2 | top |  |
| 26 | Broodweaver's Sabatons (279496) | 45.0 |  |  |  | 45.0 | 43.6 | 45.4 | 46.0 | 48.6 | 44.6 | 39.1 | top |  |
| 31 | Corpselight Greaves (14537) | 44.2 |  |  |  | 44.2 | 44.0 | 44.4 | 46.7 | 47.2 | 43.7 | 39.2 | top |  |
| 32 | Lightforge Boots (16725) | 42.0 |  |  | 1.4 | 43.4 | 42.5 | 43.5 | 45.0 | 46.9 | 42.7 | 38.4 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Savage Gladiator Greaves (11731) | 31.9 |  |  | 3.2 | 35.1 | 40.7 | 35.5 | 42.0 | 45.0 | 38.7 | 33.4 | set partner |  |
| 47 | Furbolg Berserker's Boots (287033) | 29.0 |  |  |  | 29.0 | 29.6 | 28.6 | 43.0 | 42.0 | 29.5 | 26.2 | guide |  |
| 48 | Beaststalker's Boots (16675) | 27.5 |  |  | 2.9 | 30.4 | 38.1 | 30.9 | 38.8 | 42.5 | 35.5 | 29.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Imperial Plate Boots (12426) | 36.5 |  |  | 2.6 | 39.1 | 38.3 | 39.0 | 40.0 | 41.8 | 38.4 | 34.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 57 | Defiler's Leather Boots (20186) | 29.0 |  |  | 3.4 | 32.4 | 37.1 | 32.7 | 38.7 | 41.0 | 35.2 | 30.8 | set partner |  |
| 61 | Windreaver Greaves (13967) | 22.7 |  |  |  | 22.7 | 40.2 | 23.1 | 29.7 | 32.4 | 26.2 | 20.7 | guide |  |
| 92 | Shadowcraft Boots (16711) | 20.8 |  |  | 2.9 | 23.7 | 34.8 | 24.3 | 32.5 | 35.3 | 28.7 | 23.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Defias Enforcer's Prowlers (287021) | 22.7 |  |  |  | 22.7 | 23.1 | 22.6 | 24.9 | 25.3 | 22.5 | 20.8 | unvalued: set not in the sim |  |
| 160 | Boots of Elements (16670) | 17.6 |  |  | 1.4 | 19.0 | 22.2 | 19.3 | 21.9 | 24.3 | 21.3 | 17.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 189 | Dreadmist Sandals (16704) | 15.9 |  |  | 1.4 | 17.3 | 17.2 | 17.6 | 19.7 | 19.8 | 17.6 | 16.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Wildheart Boots (16715) | 13.9 |  |  | 3.2 | 17.1 | 16.8 | 17.2 | 18.3 | 18.7 | 17.1 | 15.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 226 | Devout Sandals (16691) | 9.9 |  |  | 1.4 | 11.3 | 11.2 | 11.5 | 12.5 | 12.7 | 11.4 | 10.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Stormcloth Boots (10039) | 10.1 |  |  |  | 10.1 | 10.1 | 10.3 | 11.5 | 11.6 | 10.3 | 9.4 | unvalued: set not in the sim |  |
| 231 | Magister's Boots (16682) | 8.8 |  |  | 1.4 | 10.2 | 10.1 | 10.4 | 11.2 | 11.4 | 10.4 | 9.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (46 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Basaltus' Seal (278269) | 33.9 |  |  |  | 33.9 | 40.1 | 33.8 | 44.3 | 44.3 | 40.8 | 36.4 | top | yes |
| 2 | Band of Fallen Ambition (280212) | 14.7 |  |  |  | 14.7 | 37.1 | 14.7 | 20.6 | 20.7 | 16.3 | 13.7 | top |  |
| 3 | Gloomrunner's Ring (278426) | 16.2 |  |  |  | 16.2 | 36.6 | 16.5 | 23.3 | 23.1 | 17.9 | 14.8 | top, current | yes |
| 4 | The Uncertain Circle (278945) | 12.9 |  |  |  | 12.9 | 22.0 | 13.4 | 35.3 | 35.0 | 19.5 | 15.2 | top |  |
| 5 | Warden's Signet of Vigilance (275984) | 9.4 |  |  |  | 9.4 | 16.8 | 9.4 | 34.2 | 34.1 | 17.9 | 13.5 | top, guide |  |
| 6 | Nordrassil's Ward (279518) | 20.7 |  |  |  | 20.7 | 26.8 | 20.6 | 30.4 | 33.9 | 27.5 | 22.5 | top |  |
| 7 | Ring of Root and Star (278506) | 10.4 |  |  |  | 10.4 | 15.0 | 10.3 | 32.6 | 30.7 | 15.5 | 12.9 | top |  |
| 8 | Watcher's Signet of Vigilance (275980) | 8.0 |  |  |  | 8.0 | 15.4 | 8.0 | 32.4 | 32.5 | 16.5 | 12.2 | top |  |
| 9 | Band of the Better Half (284716) | 11.7 |  |  |  | 11.7 | 13.7 | 11.5 | 31.2 | 27.5 | 13.4 | 12.7 | top |  |
| 10 | Tracker's Signet of Vigilance (275975) | 6.6 |  |  |  | 6.6 | 13.3 | 6.6 | 29.9 | 29.5 | 14.2 | 10.4 | top |  |
| 11 | Warden's Signet of Ferocity (275981) | 18.0 |  |  |  | 18.0 | 29.1 | 17.8 | 20.6 | 19.3 | 16.7 | 15.9 | top, current |  |
| 12 | Cutthroat's Signet (272408) | 12.2 |  |  |  | 12.2 | 28.0 | 12.5 | 18.8 | 19.4 | 14.7 | 11.7 | top, guide |  |
| 13 | Watcher's Signet of Ferocity (275976) | 16.5 |  |  |  | 16.5 | 27.5 | 16.3 | 18.9 | 17.7 | 15.3 | 14.5 | top |  |
| 14 | Ring of Last Light (278311) | 22.0 |  |  |  | 22.0 | 27.3 | 21.8 | 21.4 | 19.8 | 20.5 | 19.6 | top |  |
| 15 | Don Julio's Band (19325) | 19.5 |  |  |  | 19.5 | 26.9 | 19.3 | 18.9 | 17.0 | 17.8 | 16.9 | top, guide |  |
| 16 | Initiate's Signet of Vigilance (275971) | 3.8 |  |  |  | 3.8 | 9.7 | 3.7 | 25.6 | 24.9 | 10.5 | 7.4 | top |  |
| 17 | Myrmidon's Signet (2246) | 19.6 |  |  |  | 19.6 | 22.6 | 19.8 | 24.7 | 25.5 | 21.5 | 19.2 | top, guide |  |
| 18 | Tracker's Signet of Ferocity (275972) | 13.9 |  |  |  | 13.9 | 24.7 | 13.8 | 16.0 | 14.8 | 12.7 | 12.1 | top |  |
| 19 | Ring of Awareness (272409) | 10.3 |  |  |  | 10.3 | 17.5 | 10.2 | 20.1 | 23.8 | 18.1 | 13.8 | top |  |
| 20 | Initiate's Signet of Ferocity (275968) | 12.5 |  |  |  | 12.5 | 23.2 | 12.3 | 14.4 | 13.2 | 11.3 | 10.7 | top |  |
| 21 | Ezra's Seal of Authenticity (276396) | 13.0 |  |  |  | 13.0 | 17.2 | 12.9 | 21.5 | 23.0 | 18.2 | 14.9 | top, guide |  |
| 22 | Band of the Steadfast Hero (22331) | 11.4 |  |  |  | 11.4 | 17.0 | 11.3 | 19.6 | 22.4 | 17.5 | 13.9 | top |  |
| 23 | Signet of Darkhallow (278981) | 9.4 |  |  |  | 9.4 | 22.3 | 9.8 | 12.0 | 9.9 | 8.4 | 7.8 | top |  |
| 24 | Band of the Bound Wyrm (278395) | 8.6 |  |  |  | 8.6 | 21.9 | 8.7 | 10.3 | 8.8 | 7.4 | 6.8 | top |  |
| 25 | Legionnaire's Band (19510) | 15.0 |  |  |  | 15.0 | 19.8 | 15.2 | 20.4 | 21.8 | 17.9 | 15.4 | top |  |
| 26 | Drakeclaw Band of Eluding (10795, suffix 1769) | 3.6 |  |  |  | 3.6 | 13.2 | 3.6 | 18.1 | 21.5 | 14.4 | 8.4 | top |  |
| 27 | Nighthunt Signet (278547) | 15.1 |  |  |  | 15.1 | 19.2 | 15.5 | 20.2 | 21.4 | 17.9 | 15.5 | top |  |
| 28 | Band of Flesh (13373) | 17.5 |  |  |  | 17.5 | 18.7 | 17.6 | 20.8 | 21.3 | 18.3 | 16.5 | top, guide |  |
| 29 | Sawyer Family Seal (276333) | 18.2 |  |  |  | 18.2 | 19.0 | 18.3 | 21.1 | 19.6 | 19.3 | 18.2 | top |  |
| 30 | Venomvessel Ring (280015) | 9.6 |  |  |  | 9.6 | 20.7 | 9.6 | 11.5 | 10.1 | 8.3 | 7.7 | top, guide |  |
| 31 | Innervating Band (18701) | 11.7 |  |  |  | 11.7 | 17.7 | 12.1 | 18.5 | 20.3 | 15.7 | 12.5 | top |  |
| 32 | Blackstone Ring (17713) | 9.6 |  |  |  | 9.6 | 20.3 | 9.4 | 11.0 | 9.8 | 8.4 | 8.0 | top, guide |  |
| 33 | Ouroboros Ring (260216) | 18.2 |  |  |  | 18.2 | 18.0 | 18.2 | 19.8 | 20.2 | 18.0 | 16.5 | top |  |
| 34 | Tarnished Elven Ring (18500) | 5.4 |  |  |  | 5.4 | 19.7 | 5.5 | 9.9 | 9.5 | 7.0 | 5.9 | top |  |
| 40 | Rune Band of Wizardry (22339) | 7.5 |  |  |  | 7.5 | 17.9 | 7.6 | 9.3 | 7.7 | 6.8 | 6.8 | guide |  |
| 41 | Warden's Signet of Brilliance (275982) | 17.6 |  |  |  | 17.6 | 14.7 | 17.8 | 17.1 | 16.4 | 17.7 | 16.5 | top |  |
| 42 | Band of the Ogre King (18522) | 15.6 |  |  |  | 15.6 | 16.0 | 15.6 | 17.7 | 17.6 | 15.7 | 14.9 | top, guide |  |
| 43 | Thrall's Resolve (12544) | 16.3 |  |  |  | 16.3 | 16.0 | 16.3 | 17.0 | 17.6 | 16.0 | 14.4 | top |  |
| 47 | Ring of Feral Hunger (279512) | 15.2 |  |  |  | 15.2 | 15.7 | 15.2 | 17.2 | 17.2 | 15.5 | 14.7 | top |  |
| 55 | Painweaver Band (13098) | 16.8 |  |  |  | 16.8 | 14.0 | 16.7 | 15.8 | 15.1 | 16.4 | 15.5 | top, guide |  |
| 57 | Dragonslayer's Signet (18403) | 16.4 |  |  |  | 16.4 | 13.3 | 16.5 | 15.6 | 14.8 | 16.1 | 15.2 | top |  |
| 58 | Watcher's Signet of Brilliance (275977) | 16.1 |  |  |  | 16.1 | 13.1 | 16.2 | 15.3 | 14.5 | 16.1 | 15.1 | top |  |
| 59 | Don Mauricio's Band of Domination (22433) | 15.9 |  |  |  | 15.9 | 12.9 | 16.0 | 15.0 | 14.3 | 15.7 | 14.8 | top |  |
| 68 | Loop of Lingering Echoes (278433) | 15.3 |  |  |  | 15.3 | 13.4 | 14.9 | 13.2 | 12.7 | 14.6 | 14.3 | top |  |
| 81 | Signet of the Soulless Rider (284102) | 7.2 |  |  | 0.8 | 8.0 | 13.5 | 7.7 | 8.4 | 7.9 | 7.3 | 7.2 | set partner |  |
| 161 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (65 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 37.3 |  |  | 37.3 | 37.3 | 37.3 | 37.3 | 37.3 | 37.3 | 37.3 | top, current | yes |
| 2 | Royal Seal of Eldre'Thalas (18466) | 26.8 |  |  |  | 26.8 | 27.6 | 26.7 | 29.6 | 26.4 | 28.5 | 27.1 | top, guide | yes |
| 3 | Hand of Justice (11815) | 2.3 | 20.4 |  |  | 22.7 | 23.0 | 22.6 | 22.8 | 22.8 | 22.6 | 22.6 | top, guide |  |
| 4 | Darkmoon Card: Heroism (19287) | 0.0 | 22.0 |  |  | 22.0 | 22.0 | 22.0 | 22.0 | 22.0 | 22.0 | 22.0 | top |  |
| 5 | Seed of Eternity (278208) | 6.7 |  |  |  | 6.7 | 14.3 | 6.6 | 17.2 | 21.2 | 15.4 | 10.6 | top |  |
| 6 | Frostwolf Insignia Rank 6 (17909) | 1.9 |  |  |  | 1.9 | 8.5 | 1.7 | 17.7 | 19.1 | 12.4 | 6.8 | top, unvalued: unmodelled use |  |
| 7 | Onyxia Blood Talisman (18406) | 0.6 |  |  |  | 0.6 | 11.1 | 0.3 | 15.0 | 19.1 | 12.8 | 7.8 | top |  |
| 8 | The Hanging Thread (278939) | 15.7 |  |  |  | 15.7 | 17.6 | 15.7 | 18.3 | 16.1 | 16.0 | 15.4 | top |  |
| 9 | Adaptive Combat Assistant (272437) | -3.3 | 4.3 |  |  | 1.0 | 2.4 | 0.9 | 17.3 | 13.9 | 2.6 | 2.5 | top, current |  |
| 10 | Heart of Wyrmthalak (22321) | 0.0 | 17.2 |  |  | 17.2 | 17.2 | 17.2 | 17.2 | 17.2 | 17.2 | 17.2 | top, guide |  |
| 11 | Defender's Grip Stabilizer (272440) | -0.6 |  |  |  | -0.6 | 9.5 | -0.9 | 11.2 | 16.6 | 10.6 | 5.1 | top, guide |  |
| 12 | Darkmoon Card: Maelstrom (19289) | 0.0 | 16.3 |  |  | 16.3 | 16.3 | 16.3 | 16.3 | 16.3 | 16.3 | 16.3 | top, guide |  |
| 13 | Prism of Duality (278304) | 1.9 | 2.1 |  |  | 4.0 | 16.2 | 3.9 | 4.4 | 3.0 | 2.5 | 2.5 | top |  |
| 14 | Inverted Stopwatch (278975) | 9.1 |  |  |  | 9.1 | 0.7 | 9.5 | 14.6 | 13.0 | 8.5 | 5.4 | top |  |
| 15 | Smolderweb's Eye (13213) | 2.1 |  |  |  | 2.1 | 11.9 | 2.0 | 2.2 | 1.0 | 0.7 | 0.7 | top, guide |  |
| 16 | Rune of the Guard Captain (19120) | 3.7 |  |  |  | 3.7 | 11.3 | 3.6 | 4.1 | 3.3 | 2.8 | 2.8 | top, guide |  |
| 17 | Shen'dralar Relic (277559) | 8.7 |  |  |  | 8.7 | 8.8 | 8.8 | 10.5 | 8.9 | 8.8 | 8.8 | top |  |
| 18 | Defiler's Talisman (20072) | 8.5 |  |  |  | 8.5 | 8.5 | 8.7 | 10.3 | 10.1 | 8.7 | 8.0 | top, unvalued: unmodelled use |  |
| 19 | The Lion Horn of Stormwind (14557) | -0.4 |  |  |  | -0.4 | 5.8 | -0.5 | 6.9 | 10.2 | 6.5 | 3.2 | top, guide |  |
| 20 | Relentless Raider's Seal (272060) | 8.4 |  |  |  | 8.4 | 8.4 | 8.5 | 10.1 | 9.2 | 8.6 | 8.3 | top |  |
| 21 | Smotts' Compass (4130) | 1.0 |  |  |  | 1.0 | 4.3 | 0.8 | 8.9 | 9.6 | 6.2 | 3.4 | guide |  |
| 22 | Mark of Tyranny (13966) | 1.0 |  |  |  | 1.0 | 4.3 | 0.8 | 8.9 | 9.6 | 6.2 | 3.4 | top, guide |  |
| 23 | Frostwolf Insignia Rank 3 (17906) | 1.0 |  |  |  | 1.0 | 4.3 | 0.8 | 8.9 | 9.6 | 6.2 | 3.4 | top, unvalued: unmodelled use |  |
| 24 | Frostwolf Insignia Rank 4 (17907) | 1.0 |  |  |  | 1.0 | 4.3 | 0.8 | 8.9 | 9.6 | 6.2 | 3.4 | top, unvalued: unmodelled use |  |
| 25 | Frostwolf Insignia Rank 5 (17908) | 1.0 |  |  |  | 1.0 | 4.3 | 0.8 | 8.9 | 9.6 | 6.2 | 3.4 | top, unvalued: unmodelled use |  |
| 26 | Arena Grand Master (19024) | 1.0 |  |  |  | 1.0 | 4.3 | 0.8 | 8.9 | 9.6 | 6.2 | 3.4 | top, guide: unmodelled use |  |
| 27 | Mark of the Chosen (17774) | 0.0 | 9.0 |  |  | 9.0 | 9.0 | 9.0 | 9.0 | 9.0 | 9.0 | 9.0 | top |  |
| 28 | Scalding Flamehoof (280074) | 6.1 |  |  |  | 6.1 | 7.8 | 6.2 | 8.2 | 8.7 | 7.1 | 6.2 | top, guide |  |
| 29 | Defiler's Talisman (21115) | 7.1 |  |  |  | 7.1 | 7.1 | 7.2 | 8.6 | 8.4 | 7.2 | 6.7 | top, unvalued: unmodelled use |  |
| 30 | Darkspear Voodoo Seal (272061) | 7.1 |  |  |  | 7.1 | 7.1 | 7.2 | 8.6 | 8.4 | 7.2 | 6.7 | top |  |
| 31 | Bolt's Charged Eyeball (280032) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | top |  |
| 32 | Blackhand's Breadth (13965) | 8.2 |  |  |  | 8.2 | 5.0 | 8.0 | 5.7 | 5.1 | 7.6 | 7.3 | top, guide |  |
| 33 | Guardian Talisman (1490) | 6.4 |  |  |  | 6.4 | 6.4 | 6.5 | 7.7 | 7.6 | 6.5 | 6.0 | top |  |
| 35 | Behemoth Bones (280065) | 6.4 |  |  |  | 6.4 | 7.4 | 6.1 | 6.7 | 6.8 | 6.3 | 6.2 | top, guide |  |
| 37 | Counterattack Lodestone (18537) | 5.7 |  |  |  | 5.7 | 6.6 | 5.4 | 5.9 | 6.0 | 5.5 | 5.5 | guide |  |
| 38 | Force of Will (11810) | -0.2 | 1.3 |  |  | 1.1 | 4.2 | 1.0 | 4.7 | 6.4 | 4.5 | 2.8 | guide |  |
| 39 | Glimmering Mithril Insignia (10418) | 5.7 |  |  |  | 5.7 | 5.4 | 5.7 | 5.4 | 5.9 | 5.5 | 4.7 | unvalued: unmodelled use |  |
| 40 | Cannonball Runner (13382) | 0.8 |  |  |  | 0.8 | 5.9 | 0.7 | 0.9 | 0.4 | 0.2 | 0.2 | guide: unmodelled use |  |
| 43 | Ultra-Flash Shadow Reflector (18639) | 3.9 |  |  |  | 3.9 | 5.3 | 4.0 | 5.2 | 2.3 | 4.3 | 4.3 | unvalued: unmodelled use |  |
| 61 | Heart of Noxxion (17744) | 1.2 |  |  |  | 1.2 | 0.4 | 1.2 | 0.7 | 0.6 | 0.8 | 0.8 | unvalued: unmodelled use |  |
| 67 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 111 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (46 of 760 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Secare'alas, Edge of Shattering Skies (278461) | 7.8 | 0.6 | -2.5 |  | 5.8 | 19.0 | 5.8 | 7.4 | 5.8 | 4.3 | 3.8 | top |  |
| 2 | Stormwraith's Talon (278220) | 10.7 |  | -12.7 |  | -2.0 | 0.2 | -1.9 | 16.9 | 13.8 | 1.0 | -0.9 | top |  |
| 3 | Alcor's Sunrazor (14555) | 0.0 | 14.3 |  |  | 14.3 | 14.3 | 14.3 | 14.3 | 14.3 | 14.3 | 14.3 | top, current | yes |
| 4 | Edge of Obsession (278670) | 9.2 |  | -3.8 |  | 5.4 | 11.0 | 5.8 | 11.4 | 13.1 | 9.1 | 6.2 | top |  |
| 5 | Amalgamation Splitter (280207) | 11.3 |  | -9.7 |  | 1.6 | 7.2 | 2.0 | 8.1 | 9.8 | 5.4 | 2.3 | top |  |
| 6 | Scout's Blade (19542) | 8.1 |  | -7.8 |  | 0.3 | 5.5 | 0.7 | 5.8 | 7.4 | 3.7 | 1.1 | top |  |
| 7 | Bone Slicing Hatchet (18737) | 8.1 |  | -9.5 |  | -1.4 | 3.8 | -1.0 | 4.1 | 5.8 | 2.1 | -0.6 | top |  |
| 8 | Felstriker (12590) | 0.0 | 7.9 | -3.7 |  | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | top, guide |  |
| 9 | Iceblade Hacker (13952) | 0.0 | 90.3 | -89.8 |  | 0.4 | 0.4 | 0.4 | 0.4 | 0.4 | 0.4 | 0.4 | top, guide |  |
| 10 | Dark Whisper Blade (20720) | 5.3 |  | -6.4 |  | -1.1 | -0.9 | -0.8 | 0.0 | -0.0 | -0.6 | -1.1 | top |  |
| 11 | Bonescraper (13368) | 5.7 |  | -8.4 |  | -2.7 | -1.8 | -3.0 | -2.5 | -2.4 | -2.9 | -2.9 | top |  |
| 12 | Tooth of the Matriarch (280021) | 8.3 |  | -13.6 |  | -5.3 | -3.3 | -5.1 | -3.1 | -2.2 | -3.2 | -5.1 | top |  |
| 13 | Sacred Glade Talwar (278447) | 11.3 |  | -19.2 |  | -7.9 | -4.0 | -7.8 | -3.7 | -2.5 | -5.6 | -7.5 | top |  |
| 14 | Quel'Serrar (18348) | 7.8 | 16.7 | -28.7 |  | -4.2 | -4.3 | -4.1 | -2.7 | -2.8 | -4.1 | -4.7 | top, guide |  |
| 15 | Greenhammer (279261) | 12.9 |  | -29.0 |  | -16.1 | -2.8 | -15.8 | -11.1 | -11.4 | -15.1 | -17.2 | top, guide |  |
| 16 | Pip's Skinner (12709) | 3.8 |  | -7.7 |  | -4.0 | -3.4 | -4.1 | -3.8 | -3.7 | -4.1 | -4.1 | top |  |
| 17 | King Mosh's Tooth (286613) | 6.3 |  | -15.9 |  | -9.6 | -4.8 | -9.4 | -5.4 | -4.0 | -6.8 | -8.8 | top |  |
| 18 | Bloodstrike Dagger of the Bandit (15247, suffix 990255) | 9.7 |  | -18.9 |  | -9.1 | -7.3 | -9.0 | -6.3 | -5.9 | -8.1 | -9.3 | top |  |
| 18 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 8.5 |  | -18.9 |  | -10.3 | -7.9 | -10.3 | -6.2 | -5.0 | -7.7 | -9.5 | top |  |
| 18 | Bloodstrike Dagger of the Channeler (15247, suffix 990630) | 9.4 |  | -18.9 |  | -9.4 | -8.6 | -8.7 | -7.3 | -7.3 | -7.8 | -8.8 | top |  |
| 18 | Bloodstrike Dagger of the Monkey (15247, suffix 605) | 8.5 |  | -18.9 |  | -10.3 | -7.2 | -10.1 | -6.2 | -5.3 | -8.2 | -10.1 | top |  |
| 19 | Beastbreaker (278222) | 8.4 |  | -14.8 |  | -6.4 | -5.9 | -6.5 | -5.3 | -5.3 | -6.5 | -6.9 | top |  |
| 20 | Frightalon (14024) | 3.8 |  | -10.1 |  | -6.3 | -5.7 | -6.5 | -6.1 | -6.1 | -6.4 | -6.4 | top |  |
| 21 | Katerina's Shanker (276738) | 2.9 |  | -18.7 |  | -15.8 | -11.3 | -15.7 | -9.2 | -8.0 | -11.3 | -14.0 | top |  |
| 23 | Ironfoe (11684) | 0.0 | 46.6 | -54.9 |  | -8.3 | -8.3 | -8.3 | -8.3 | -8.3 | -8.3 | -8.3 | top, guide |  |
| 30 | Eskhandar's Right Claw (18203) | 0.0 | 13.6 | -28.0 | 1.4 | -12.9 | -12.9 | -12.9 | -12.9 | -12.9 | -12.9 | -12.9 | set partner |  |
| 39 | Mirah's Song (15806) | 7.3 |  | -28.2 |  | -21.0 | -17.0 | -20.9 | -17.5 | -16.3 | -18.7 | -20.3 | guide |  |
| 40 | Ironwood Blade (279259) | 13.8 |  | -40.4 |  | -26.6 | -16.3 | -26.7 | -24.5 | -25.7 | -27.8 | -28.5 | guide |  |
| 42 | Julie's Dagger (6660) | 0.0 |  | -17.0 |  | -17.0 | -17.0 | -17.0 | -17.0 | -17.0 | -17.0 | -17.0 | unvalued: unmodelled chance on hit |  |
| 50 | Silent Fang (13953) | 0.0 |  | -19.5 |  | -19.5 | -19.5 | -19.5 | -19.5 | -19.5 | -19.5 | -19.5 | unvalued: unmodelled chance on hit |  |
| 53 | Scaleguard Scimitar (280022) | 18.5 |  | -41.4 |  | -22.9 | -21.8 | -22.9 | -20.2 | -21.6 | -22.0 | -23.0 | guide |  |
| 55 | Talon of Tor'Rel (280012) | 6.6 |  | -28.1 |  | -21.6 | -21.1 | -21.6 | -20.7 | -20.7 | -21.6 | -21.9 | guide |  |
| 101 | Cinderedge Crescent (280029) | 13.8 |  | -52.5 |  | -38.6 | -39.8 | -38.7 | -38.3 | -38.7 | -38.8 | -39.6 | guide |  |
| 110 | Fist of Stone (17733) | 7.8 |  | -50.5 |  | -42.6 | -42.7 | -42.5 | -41.1 | -41.2 | -42.5 | -43.1 | unvalued: unmodelled chance on hit |  |
| 115 | Hurd Smasher (13198) | 0.0 |  | -42.5 |  | -42.5 | -42.5 | -42.5 | -42.5 | -42.5 | -42.5 | -42.5 | unvalued: unmodelled chance on hit |  |
| 120 | Blade of Senseless Slaughter (284101) | 10.0 |  | -57.2 | 0.8 | -46.4 | -44.5 | -46.4 | -44.1 | -43.5 | -45.4 | -46.4 | set partner |  |
| 123 | Enchanted Azsharite Felbane Dagger (10697) | 3.4 |  | -48.9 |  | -45.5 | -44.9 | -45.6 | -45.3 | -45.3 | -45.5 | -45.6 | unvalued: unmodelled use |  |
| 128 | Jang'thraze the Protector (9380) | 0.0 |  | -45.7 |  | -45.7 | -45.7 | -45.7 | -45.7 | -45.7 | -45.7 | -45.7 | unvalued: unmodelled use, chance on hit |  |
| 129 | Jang'thraze the Protector (11086) | 0.0 |  | -45.7 |  | -45.7 | -45.7 | -45.7 | -45.7 | -45.7 | -45.7 | -45.7 | unvalued: unmodelled use, chance on hit |  |
| 137 | Fist of the Damned (10804) | -0.1 |  | -49.6 |  | -49.7 | -48.1 | -49.7 | -47.8 | -47.0 | -47.9 | -48.8 | unvalued: unmodelled chance on hit |  |
| 145 | Fist of Stone (17943) | 2.3 |  | -50.9 |  | -48.6 | -48.7 | -48.6 | -48.7 | -48.5 | -48.7 | -49.0 | unvalued: unmodelled chance on hit |  |
| 150 | Thrash Blade (17705) | 0.0 | 20.2 | -70.0 |  | -49.9 | -49.9 | -49.9 | -49.9 | -49.9 | -49.9 | -49.9 | guide |  |
| 152 | Krol Blade (2244) | 14.9 |  | -65.0 |  | -50.1 | -53.0 | -50.2 | -51.7 | -52.3 | -50.6 | -51.2 | guide |  |
| 176 | Dal'Rend's Sacred Charge (12940) | 10.0 |  | -65.4 |  | -55.4 | -58.4 | -55.6 | -57.8 | -58.4 | -56.0 | -56.3 | guide |  |
| 218 | Demonfork (12621) | 0.0 |  | -72.3 |  | -72.3 | -72.3 | -72.3 | -72.3 | -72.3 | -72.3 | -72.3 | unvalued: unmodelled chance on hit |  |
| 221 | Serenity (12781) | 0.0 |  | -75.5 |  | -75.5 | -75.5 | -75.5 | -75.5 | -75.5 | -75.5 | -75.5 | unvalued: unmodelled chance on hit |  |

## offhand (25 of 1097 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bulwark of Lost Seasons (278216) | 200.3 |  |  |  | 200.3 | 201.8 | 200.1 | 208.1 | 218.9 | 205.7 | 179.3 | top | yes |
| 2 | Barrow Bastion (278992) | 190.3 |  |  |  | 190.3 | 193.2 | 190.0 | 204.0 | 214.2 | 198.9 | 171.9 | top |  |
| 3 | Crystalline Rampart (278658) | 201.9 |  |  |  | 201.9 | 207.6 | 201.9 | 202.6 | 209.1 | 199.6 | 176.4 | top |  |
| 4 | The Immovable Object (19321) | 196.4 |  |  |  | 196.4 | 193.8 | 196.3 | 200.0 | 204.0 | 196.8 | 175.6 | top, current |  |
| 5 | Evergreen Shield (279262) | 197.9 |  |  |  | 197.9 | 190.5 | 197.9 | 196.5 | 203.0 | 196.2 | 174.1 | top, guide |  |
| 6 | Intricately Runed Shield (18696) | 179.4 |  |  |  | 179.4 | 177.1 | 179.3 | 182.2 | 185.8 | 179.9 | 160.5 | top, guide |  |
| 7 | Draconian Deflector (12602) | 161.1 |  |  |  | 161.1 | 165.1 | 160.8 | 170.2 | 180.5 | 168.5 | 145.7 | top, guide |  |
| 8 | Barrier Shield (18499) | 171.3 |  |  |  | 171.3 | 171.0 | 171.5 | 180.4 | 179.2 | 178.2 | 154.7 | top, guide |  |
| 9 | Avalanchion's Stony Hide (18673) | 171.0 |  |  |  | 171.0 | 168.0 | 171.0 | 173.6 | 178.1 | 170.7 | 151.9 | top, guide |  |
| 10 | Petrified Bark Shield (18352) | 172.5 |  |  |  | 172.5 | 169.6 | 172.2 | 173.8 | 177.3 | 172.6 | 153.9 | top |  |
| 11 | Bloodfur Bulwark (280063) | 167.2 |  |  |  | 167.2 | 166.5 | 167.5 | 176.8 | 176.1 | 173.6 | 150.5 | top, guide |  |
| 12 | Darrowshire Strongguard (14002) | 163.0 |  |  |  | 163.0 | 162.5 | 162.8 | 167.3 | 175.4 | 165.8 | 145.1 | top |  |
| 13 | Raptorscale Bulwark (280014) | 163.6 |  |  |  | 163.6 | 162.2 | 163.2 | 166.6 | 173.3 | 165.1 | 145.9 | top |  |
| 14 | Dreadguard's Protector (18756) | 165.7 |  |  |  | 165.7 | 162.5 | 165.3 | 165.6 | 171.8 | 164.3 | 146.0 | top, guide |  |
| 15 | Sacred Protector (16998) | 164.6 |  |  |  | 164.6 | 160.9 | 164.6 | 165.7 | 171.6 | 163.5 | 144.7 | top |  |
| 16 | Antique Bulwark (281637) | 153.0 |  |  |  | 153.0 | 155.7 | 152.9 | 161.1 | 170.1 | 158.8 | 137.9 | top |  |
| 17 | Skullflame Shield (1168) | 164.4 | -0.1 |  |  | 164.4 | 161.1 | 164.2 | 163.7 | 168.9 | 163.1 | 144.1 | top |  |
| 18 | Draconian Aegis of the Legion (22336) | 162.6 |  |  |  | 162.6 | 159.1 | 162.6 | 162.8 | 168.9 | 161.8 | 143.0 | top |  |
| 19 | Argent Defender (13243) | 161.8 |  |  |  | 161.8 | 158.0 | 161.7 | 162.3 | 168.3 | 160.6 | 142.0 | top |  |
| 20 | Triumphant Shield of the Monkey (15687, suffix 614) | 156.5 |  |  |  | 156.5 | 157.5 | 156.7 | 161.3 | 168.1 | 158.3 | 139.0 | top |  |
| 21 | Husk of Nerub'enkan (13529) | 159.8 |  |  |  | 159.8 | 156.7 | 159.6 | 161.3 | 168.0 | 159.8 | 140.7 | top |  |
| 22 | Fatebound Buckler (279831) | 158.9 |  |  |  | 158.9 | 158.5 | 158.8 | 162.5 | 167.4 | 159.9 | 141.9 | top |  |
| 27 | Rattlecage Buckler (14528) | 160.6 |  |  |  | 160.6 | 157.4 | 160.5 | 161.0 | 166.1 | 159.6 | 141.2 | top |  |
| 30 | Observer's Shield (18485) | 157.8 |  |  |  | 157.8 | 164.3 | 157.6 | 158.1 | 162.9 | 155.4 | 137.3 | top, guide |  |
| 51 | Blackskull Shield (1169) | 134.0 |  |  |  | 134.0 | 131.7 | 133.8 | 148.1 | 150.9 | 134.0 | 117.8 | guide |  |

## ranged (34 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 8.7 |  |  |  | 8.7 | 20.2 | 8.5 | 10.0 | 8.7 | 7.3 | 6.9 | top, current | yes |
| 2 | Wraithfang Knives (278260) | 8.6 |  |  |  | 8.6 | 20.0 | 8.5 | 10.0 | 8.7 | 7.3 | 6.9 | top |  |
| 3 | Blackcrow (12651) | 2.5 |  |  |  | 2.5 | 12.8 | 2.5 | 3.9 | 3.2 | 2.2 | 1.6 | top, guide |  |
| 4 | Satyr's Bow (18323) | 2.3 |  |  |  | 2.3 | 12.6 | 2.2 | 2.7 | 1.5 | 1.1 | 1.1 | top, guide |  |
| 5 | Deep Jungle Rifle (280020) | 7.0 |  |  |  | 7.0 | 12.5 | 6.9 | 8.0 | 7.4 | 6.4 | 6.1 | top, guide |  |
| 6 | Eaglehorn Long Bow (13023) | 6.4 |  |  |  | 6.4 | 10.4 | 6.6 | 10.6 | 11.9 | 9.0 | 7.0 | top |  |
| 7 | Carapace Spine Crossbow (18738) | 8.2 |  |  |  | 8.2 | 10.1 | 8.4 | 11.3 | 11.8 | 9.6 | 8.2 | top |  |
| 8 | Outrider's Bow (19558) | 8.5 |  |  |  | 8.5 | 10.1 | 8.7 | 11.4 | 11.8 | 9.7 | 8.4 | top |  |
| 9 | Gorewood Bow (16996) | 8.4 |  |  |  | 8.4 | 9.6 | 8.5 | 10.8 | 11.1 | 9.2 | 8.2 | top, guide |  |
| 10 | Heartseeking Crossbow (13040) | 6.0 |  |  |  | 6.0 | 9.6 | 6.3 | 9.9 | 11.0 | 8.4 | 6.6 | top |  |
| 11 | Archstrike Bow of the Beast (15289, suffix 990031) | 7.8 |  |  |  | 7.8 | 9.4 | 7.9 | 10.3 | 10.7 | 8.8 | 7.7 | top |  |
| 12 | Hawkeye Bow of the Beast (15296, suffix 990031) | 7.8 |  |  |  | 7.8 | 9.4 | 7.9 | 10.3 | 10.7 | 8.8 | 7.7 | top |  |
| 13 | Gryphonwing Long Bow (13022) | 5.7 |  |  |  | 5.7 | 8.9 | 5.9 | 9.2 | 10.2 | 7.8 | 6.1 | top |  |
| 14 | Ankle Slicers (284587) | 8.7 |  |  |  | 8.7 | 9.0 | 8.7 | 10.1 | 10.0 | 8.7 | 8.2 | top |  |
| 15 | Starlight Throwing Knives (278540) | 4.4 |  |  |  | 4.4 | 7.8 | 4.1 | 8.1 | 9.9 | 7.7 | 6.0 | top |  |
| 16 | Bloodseeker (19107) | 6.1 |  |  |  | 6.1 | 9.2 | 6.1 | 8.8 | 9.8 | 7.9 | 6.6 | top, guide |  |
| 17 | Willey's Portable Howitzer (13380) | 8.3 |  |  |  | 8.3 | 8.5 | 8.3 | 9.7 | 9.6 | 8.3 | 7.8 | top |  |
| 18 | Ancient Bone Bow (18680) | 3.9 |  |  |  | 3.9 | 8.3 | 4.1 | 7.9 | 9.4 | 6.7 | 4.8 | top |  |
| 19 | Assassin's Throwing Axe (21135) | 3.9 |  |  |  | 3.9 | 8.3 | 4.1 | 7.9 | 9.4 | 6.7 | 4.8 | top |  |
| 20 | Escape Plan (287026) | 3.9 |  |  |  | 3.9 | 8.3 | 4.1 | 7.9 | 9.4 | 6.7 | 4.8 | top |  |
| 21 | Ogre Toothpick Shooter (18482) | 5.7 |  |  |  | 5.7 | 8.1 | 5.9 | 8.6 | 9.3 | 7.3 | 5.9 | top |  |
| 22 | Outrider's Bow (19559) | 6.8 |  |  |  | 6.8 | 7.9 | 6.9 | 9.0 | 9.3 | 7.6 | 6.6 | top |  |
| 23 | Blasthorn Bow of the Beast (15288, suffix 990159) | 6.7 |  |  |  | 6.7 | 8.0 | 6.8 | 8.7 | 9.0 | 7.5 | 6.6 | top |  |
| 23 | Blasthorn Bow of the Champion (15288, suffix 990160) | 5.5 |  |  |  | 5.5 | 7.2 | 5.5 | 8.3 | 9.0 | 7.3 | 6.1 | top |  |
| 24 | Burnside Rifle of the Beast (15324, suffix 990159) | 6.7 |  |  |  | 6.7 | 8.0 | 6.8 | 8.7 | 9.0 | 7.5 | 6.6 | top |  |
| 24 | Burnside Rifle of the Champion (15324, suffix 990160) | 5.5 |  |  |  | 5.5 | 7.2 | 5.5 | 8.3 | 9.0 | 7.3 | 6.1 | top |  |
| 25 | Sharpshooter Harquebus of the Beast (15325, suffix 990159) | 6.7 |  |  |  | 6.7 | 8.0 | 6.8 | 8.7 | 9.0 | 7.5 | 6.6 | top |  |
| 25 | Sharpshooter Harquebus of the Champion (15325, suffix 990160) | 5.5 |  |  |  | 5.5 | 7.2 | 5.5 | 8.3 | 9.0 | 7.3 | 6.1 | top |  |
| 26 | Burstshot Harquebus (13248) | 7.6 |  |  |  | 7.6 | 7.8 | 7.6 | 8.8 | 8.7 | 7.6 | 7.2 | top |  |
| 27 | Precisely Calibrated Boomstick (2100) | 6.5 |  |  |  | 6.5 | 7.8 | 6.6 | 7.9 | 8.5 | 8.1 | 6.7 | top, guide |  |
| 29 | Truesight Rifle (280083) | 8.4 |  |  |  | 8.4 | 7.1 | 8.4 | 7.9 | 7.5 | 8.2 | 7.8 | top, guide |  |
| 34 | Flawless Arcanite Rifle (16007) | 6.4 |  |  |  | 6.4 | 6.4 | 6.5 | 7.7 | 7.6 | 6.5 | 6.0 | top |  |
| 36 | Abigail's Hope (276332) | 6.5 |  |  |  | 6.5 | 6.7 | 6.5 | 7.5 | 7.4 | 6.6 | 6.2 | top |  |
| 37 | Crystal Slugthrower (20722) | 6.6 |  |  |  | 6.6 | 7.2 | 6.5 | 7.4 | 7.4 | 6.6 | 6.3 | top |  |

