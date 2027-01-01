# Shortlist: warrior_protection_max_survival

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `d93b7ed9c9e08ece8582`, in 6m36s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.1% (above 8% hit), Defense 414.0 (below 440 Defense), miss+dodge+parry+block 65.5% (below uncrushable).

Final set: hit 8.1% (above 8% hit), Defense 414.0 (below 440 Defense), miss+dodge+parry+block 65.5% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 17.8566, Parry 9.8249, Dodge 7.1515, MeleeHaste 5.6604, Crit 5.1841, Block 2.6840
- below 8% hit: Hit 14.3102, Parry 7.5968, Crit 5.3436, Dodge 4.5172, Expertise 1.9612, MeleeHaste 1.3292
- above 8% hit: Expertise 18.1200, Parry 9.8588, Dodge 6.9978, MeleeHaste 5.7009, Crit 5.3045, Block 2.7055
- below 440 Defense: Expertise 13.4766, Parry 11.8468, Dodge 9.0671, Crit 4.2324, MeleeHaste 2.9107, Block 2.1935
- above 440 Defense: Crit 8.1944, Parry 6.9585, Dodge 6.5987, Expertise 6.0769, MeleeHaste 4.1235, Hit 1.7816
- below uncrushable: Dodge 12.5039, Parry 11.5251, Expertise 5.1410, MeleeHaste 5.1264, Crit 4.5210, Hit 1.9440
- above uncrushable: Dodge 10.7784, Expertise 10.2322, Parry 9.8517, MeleeHaste 5.7975, Crit 4.7140, Hit 2.7580

## head (44 of 2023 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greathelm of Glory (280910) | 102.9 |  |  | 6.0 | 108.9 | 80.8 | 110.9 | 104.9 | 83.9 | 88.1 | 98.4 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 2 | Helm of the Unbreakable (278315) | 99.3 |  |  |  | 99.3 | 69.4 | 101.0 | 93.6 | 73.1 | 76.7 | 87.8 | top |  |
| 3 | Helm of Wrath (16963) | 89.3 |  |  |  | 89.3 | 83.2 | 91.0 | 91.0 | 78.3 | 85.2 | 88.7 | top, current: Battlegear of Wrath: 3 piece bonus not modelled |  |
| 4 | Helm of Glory (280904) | 76.2 |  |  | 6.2 | 82.4 | 76.1 | 83.4 | 77.3 | 77.9 | 77.7 | 83.8 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 5 | Helm of the Empty Vessel (278432) | 80.4 |  |  |  | 80.4 | 59.2 | 81.5 | 73.9 | 60.3 | 61.8 | 72.0 | top |  |
| 6 | Thaloruun, Crown of the Wild King (278488) | 78.4 |  |  |  | 78.4 | 57.0 | 80.5 | 75.1 | 68.5 | 66.1 | 70.2 | top |  |
| 7 | Greathelm of the Colossus (278258) | 66.5 |  |  |  | 66.5 | 78.1 | 68.1 | 65.2 | 61.7 | 65.3 | 70.9 | top |  |
| 8 | Faceguard of Heroism (226869) | 73.2 |  |  | 3.1 | 76.4 | 69.7 | 77.8 | 77.8 | 67.8 | 73.0 | 75.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Lionheart Helm (12640) | 48.5 |  |  |  | 48.5 | 76.4 | 51.0 | 45.4 | 53.4 | 48.4 | 55.1 | top, guide |  |
| 10 | Roostkeeper's Visage (278273) | 74.3 |  |  |  | 74.3 | 52.5 | 75.7 | 73.0 | 57.1 | 61.1 | 66.6 | top |  |
| 11 | Crown of the Crescent Hunt (278302) | 62.5 |  |  |  | 62.5 | 72.1 | 65.9 | 66.7 | 60.6 | 64.6 | 61.6 | top |  |
| 12 | Helm of the Executioner (22411) | 53.3 |  |  |  | 53.3 | 72.0 | 55.1 | 52.3 | 50.0 | 52.4 | 56.8 | top, guide |  |
| 13 | Crown of Heroism (226860) | 66.5 |  |  | 3.1 | 69.7 | 67.0 | 70.5 | 67.7 | 66.6 | 65.5 | 68.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 14 | Hood of Fractured Halls (278972) | 51.9 |  |  |  | 51.9 | 69.6 | 54.8 | 54.5 | 51.5 | 55.6 | 55.2 | top |  |
| 15 | Helm of Valor (16731) | 63.6 |  |  | 3.5 | 67.1 | 62.7 | 68.3 | 67.5 | 61.5 | 64.6 | 66.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Mask of the Dreadmother (278936) | 63.8 |  |  |  | 63.8 | 54.2 | 65.8 | 68.3 | 57.8 | 63.9 | 62.2 | top |  |
| 17 | Vanguard Greathelm (279490) | 66.7 |  |  |  | 66.7 | 60.9 | 67.9 | 67.5 | 58.2 | 61.9 | 64.3 | top |  |
| 18 | Crown of the Blackmaw (278960) | 64.1 |  |  |  | 64.1 | 62.0 | 64.9 | 61.9 | 61.2 | 60.2 | 64.3 | top |  |
| 19 | Helm of Narv (2245) | 61.8 |  |  |  | 61.8 | 55.0 | 63.3 | 63.9 | 57.2 | 60.3 | 57.8 | top |  |
| 20 | Enchanted Thorium Helm (12620) | 62.4 |  |  |  | 62.4 | 56.4 | 63.8 | 63.9 | 54.7 | 59.3 | 62.0 | top, guide |  |
| 21 | Stalwart Helm (250599) | 35.2 |  |  |  | 35.2 | 62.9 | 37.4 | 34.0 | 34.1 | 36.1 | 42.1 | top |  |
| 22 | Mask of Festering Madness (278237) | 51.7 |  |  |  | 51.7 | 62.0 | 54.6 | 55.4 | 50.6 | 54.7 | 51.5 | top |  |
| 23 | The Black Helm (276071) | 60.5 |  |  |  | 60.5 | 54.9 | 61.8 | 61.7 | 53.2 | 57.6 | 60.2 | top |  |
| 24 | Outlaw's Collar (279253) | 59.7 |  |  |  | 59.7 | 52.7 | 61.3 | 61.2 | 60.7 | 58.0 | 54.3 | top, guide |  |
| 25 | Helm of Awareness (18313) | 52.8 |  |  |  | 52.8 | 46.1 | 53.0 | 55.8 | 47.2 | 60.2 | 59.1 | top |  |
| 26 | Howling Peak Helm (279515) | 56.7 |  |  |  | 56.7 | 49.3 | 58.8 | 60.1 | 53.0 | 56.4 | 53.2 | top |  |
| 27 | Exalted Helmet of the Monkey (14979, suffix 638) | 57.3 |  |  |  | 57.3 | 51.5 | 59.0 | 59.2 | 52.6 | 55.5 | 54.6 | top |  |
| 28 | Lightforge Helm (16727) | 55.7 |  |  | 1.5 | 57.3 | 53.9 | 58.3 | 57.3 | 52.1 | 54.9 | 56.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Golem Skull Helm (11746) | 56.1 |  |  |  | 56.1 | 51.1 | 57.4 | 57.3 | 49.4 | 54.0 | 57.0 | top |  |
| 32 | Dinofrill Casque (280019) | 55.0 |  |  |  | 55.0 | 49.4 | 56.5 | 56.1 | 54.2 | 53.0 | 51.2 | top |  |
| 34 | Beaststalker's Cap (16677) | 49.1 |  |  | 3.1 | 52.2 | 46.2 | 53.7 | 54.6 | 48.7 | 51.4 | 49.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Savage Gladiator Helm (11729) | 49.4 |  |  | 3.6 | 53.0 | 48.1 | 54.1 | 54.3 | 49.1 | 51.6 | 50.6 | set partner |  |
| 37 | Mask of the Unforgiven (13404) | 29.7 |  |  |  | 29.7 | 54.1 | 32.0 | 30.2 | 32.1 | 31.0 | 32.9 | guide |  |
| 52 | Imperial Plate Helm (12427) | 45.4 |  |  | 3.8 | 49.2 | 47.5 | 49.7 | 48.3 | 44.7 | 46.9 | 50.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 53 | Shadowcraft Cap (16707) | 44.1 |  |  | 3.1 | 47.2 | 41.1 | 48.6 | 49.9 | 44.7 | 47.4 | 44.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Defias Enforcer's Mask (287019) | 46.0 |  |  |  | 46.0 | 28.1 | 46.5 | 41.3 | 31.7 | 31.9 | 36.8 | guide: set not in the sim |  |
| 129 | Coif of Elements (16667) | 28.8 |  |  | 1.5 | 30.3 | 29.1 | 30.7 | 29.8 | 27.3 | 28.5 | 30.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Wildheart Cowl (16720) | 18.0 |  |  | 3.1 | 21.1 | 20.2 | 21.3 | 20.8 | 19.4 | 20.1 | 20.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Dreadmist Mask (16698) | 15.6 |  |  | 1.5 | 17.1 | 15.8 | 17.2 | 17.1 | 15.5 | 15.9 | 15.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Devout Crown (16693) | 14.0 |  |  | 1.5 | 15.5 | 14.4 | 15.6 | 15.4 | 14.1 | 14.4 | 14.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Magister's Crown (16686) | 11.6 |  |  | 1.5 | 13.1 | 12.2 | 13.2 | 13.0 | 11.9 | 12.2 | 12.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 202 | The Postmaster's Band (13390) | 11.5 |  |  | 0.0 | 11.6 | 10.7 | 11.6 | 11.5 | 10.4 | 10.7 | 10.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 223 | Twilight Cultist Cowl (20408) | 3.2 |  |  |  | 3.2 | 3.2 | 3.2 | 3.1 | 2.8 | 2.9 | 3.3 | unvalued: set not in the sim |  |
| 229 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (38 of 532 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Locket of Forbidden Love (279498) | 42.7 |  |  |  | 42.7 | 24.0 | 43.8 | 38.4 | 34.6 | 29.3 | 32.5 | top |  |
| 2 | Great Bear's Mark (278323) | 42.0 |  |  |  | 42.0 | 22.6 | 42.8 | 39.0 | 27.6 | 29.2 | 34.0 | top |  |
| 3 | Gorget of Remorse (278475) | 39.3 |  |  |  | 39.3 | 27.4 | 40.1 | 34.4 | 25.8 | 26.1 | 32.4 | top |  |
| 4 | Hunter's Trophy (278980) | 20.3 |  |  |  | 20.3 | 39.0 | 22.3 | 22.1 | 21.7 | 23.2 | 22.0 | top |  |
| 5 | Oath of Elune (278538) | 31.0 |  |  |  | 31.0 | 24.7 | 31.3 | 34.3 | 27.7 | 35.9 | 33.6 | top, current |  |
| 6 | Amulet of the Darkmoon (19491) | 30.0 |  |  |  | 30.0 | 25.0 | 31.3 | 32.8 | 29.1 | 31.6 | 28.6 | top, guide |  |
| 7 | Onyxia Tooth Pendant (18404) | 18.0 |  |  |  | 18.0 | 30.7 | 19.3 | 17.9 | 23.0 | 20.3 | 20.4 | top |  |
| 8 | Skywarden Pendant (278298) | 19.5 |  |  |  | 19.5 | 30.3 | 21.2 | 21.0 | 22.0 | 21.6 | 20.0 | top |  |
| 9 | Horn of Ve'han (275736) | 14.0 |  |  |  | 14.0 | 29.2 | 15.5 | 15.5 | 13.8 | 15.7 | 16.1 | top, guide |  |
| 10 | Talisman of Evasion (13177) | 21.0 |  |  |  | 21.0 | 14.3 | 21.9 | 25.7 | 19.0 | 27.3 | 24.1 | top |  |
| 11 | Evil Eye Pendant (18381) | 21.3 |  |  |  | 21.3 | 15.3 | 22.9 | 25.4 | 19.5 | 22.9 | 20.3 | top |  |
| 12 | Verek's Collar (11755) | 19.0 |  |  |  | 19.0 | 14.5 | 19.1 | 21.7 | 17.1 | 24.3 | 22.5 | top |  |
| 13 | Artifact Seeker's Pendant (277202) | 22.8 |  |  |  | 22.8 | 19.8 | 23.4 | 24.0 | 21.6 | 23.1 | 21.6 | top |  |
| 14 | Scout's Medallion (19534) | 21.6 |  |  |  | 21.6 | 17.5 | 22.5 | 23.8 | 20.8 | 22.3 | 19.4 | top |  |
| 15 | Beads of Ogre Might (22150) | 10.7 |  |  |  | 10.7 | 23.8 | 11.6 | 10.6 | 11.4 | 12.1 | 12.6 | top, guide |  |
| 16 | Star of Mystaria (12103) | 6.1 |  |  |  | 6.1 | 23.6 | 7.1 | 6.2 | 7.4 | 7.7 | 8.4 | top |  |
| 17 | Everstaring Abomination Eye (284097) | 10.8 |  |  |  | 10.8 | 23.6 | 11.6 | 10.9 | 11.2 | 11.6 | 11.8 | top |  |
| 18 | Riptide Pendant (278933) | 21.4 |  |  |  | 21.4 | 20.6 | 21.7 | 20.4 | 23.5 | 21.0 | 21.7 | top |  |
| 19 | Eskhandar's Collar (18205) | 19.1 |  |  | 2.1 | 21.2 | 20.1 | 21.4 | 20.2 | 23.1 | 20.0 | 19.6 | top |  |
| 20 | Prismatic Pendant of Eluding (12048, suffix 1772) | 15.3 |  |  |  | 15.3 | 10.7 | 15.7 | 18.5 | 14.7 | 21.4 | 18.2 | top |  |
| 20 | Prismatic Pendant of the Beast (12048, suffix 990309) | 18.4 |  |  |  | 18.4 | 15.8 | 18.8 | 19.4 | 17.4 | 18.5 | 17.1 | top |  |
| 20 | Prismatic Pendant of the Monkey (12048, suffix 612) | 17.9 |  |  |  | 17.9 | 14.7 | 18.6 | 19.6 | 17.2 | 18.4 | 16.0 | top |  |
| 21 | Pendant of Celerity (22340) | 9.4 |  |  |  | 9.4 | 21.2 | 10.9 | 10.9 | 10.8 | 11.9 | 11.0 | top, guide |  |
| 22 | Sentimental Locket (276740) | 5.3 |  |  |  | 5.3 | 21.0 | 6.1 | 5.3 | 6.2 | 7.5 | 8.9 | top |  |
| 23 | Jungle Necklace of Eluding (12046, suffix 1769) | 14.4 |  |  |  | 14.4 | 10.0 | 14.7 | 17.5 | 13.8 | 20.5 | 17.4 | top |  |
| 24 | Woven Ivy Necklace (19159) | 19.1 |  |  |  | 19.1 | 16.2 | 19.7 | 20.4 | 18.2 | 19.6 | 17.9 | top |  |
| 25 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 13.5 |  |  |  | 13.5 | 9.4 | 13.8 | 16.4 | 12.9 | 19.5 | 16.6 | top |  |
| 26 | Swamp Pendant of Eluding (12045, suffix 1768) | 13.5 |  |  |  | 13.5 | 9.4 | 13.8 | 16.4 | 12.9 | 19.5 | 16.6 | top |  |
| 27 | Medallion of Grand Marshal Morris (13091) | 16.7 |  |  |  | 16.7 | 12.0 | 17.5 | 19.4 | 13.6 | 16.7 | 16.1 | top, guide |  |
| 28 | Nacreous Shell Necklace (22403) | 6.0 |  |  |  | 6.0 | 19.3 | 6.8 | 6.1 | 6.9 | 7.1 | 7.6 | top |  |
| 29 | Scout's Medallion (19535) | 17.3 |  |  |  | 17.3 | 14.0 | 18.0 | 19.1 | 16.6 | 17.9 | 15.5 | top |  |
| 30 | Conqueror's Medallion (12059) | 18.2 |  |  |  | 18.2 | 16.1 | 18.6 | 18.9 | 17.2 | 18.5 | 17.7 | top |  |
| 31 | Whisperchain Amulet (278453) | 17.2 |  |  |  | 17.2 | 18.3 | 17.4 | 16.4 | 18.9 | 16.2 | 15.9 | top |  |
| 32 | Mark of Captivity (287024) | 17.3 |  |  |  | 17.3 | 14.1 | 17.8 | 18.6 | 15.1 | 17.0 | 16.3 | top |  |
| 39 | Shockseed Amulet (278546) | 16.1 |  |  |  | 16.1 | 15.6 | 16.5 | 15.5 | 17.4 | 14.1 | 14.2 | top |  |
| 49 | Will of the Martyr (17044) | 13.9 |  |  |  | 13.9 | 12.7 | 14.0 | 13.8 | 12.9 | 13.6 | 13.1 | guide |  |
| 50 | Mark of Fordring (15411) | 10.3 |  |  |  | 10.3 | 10.2 | 10.5 | 9.2 | 13.1 | 9.9 | 10.1 | guide |  |
| 70 | Lei of Lilies (1315) | 8.0 |  |  |  | 8.0 | 7.1 | 8.0 | 8.1 | 7.2 | 7.4 | 6.9 | unvalued: unmodelled use |  |

## shoulder (41 of 1782 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 94.3 |  |  |  | 94.3 | 69.4 | 96.6 | 91.9 | 73.8 | 78.9 | 86.9 | top |  |
| 2 | Pauldrons of Glory (280909) | 87.7 |  |  | 6.0 | 93.7 | 69.1 | 95.3 | 89.5 | 71.6 | 74.8 | 84.5 | top, current: Battleplate of Glory: 3 piece bonus not modelled |  |
| 3 | Pit Lord Pauldrons (278613) | 91.8 |  |  |  | 91.8 | 61.5 | 93.6 | 85.7 | 65.5 | 68.9 | 81.3 | top |  |
| 4 | Shoulders of Glory (280903) | 85.0 |  |  | 6.2 | 91.2 | 70.6 | 92.9 | 87.5 | 73.8 | 76.1 | 83.4 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 5 | Shoulders of Glory (273946) | 74.6 |  |  | 6.2 | 80.8 | 62.5 | 82.3 | 77.4 | 65.3 | 67.3 | 73.8 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 6 | Pauldrons of Glory (273950) | 73.6 |  |  | 6.0 | 79.6 | 60.4 | 80.9 | 76.5 | 62.1 | 65.0 | 72.7 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 7 | Defiler's Plate Spaulders (20212) | 68.1 |  |  | 3.0 | 71.1 | 65.6 | 72.8 | 72.5 | 65.8 | 69.7 | 70.5 | top |  |
| 8 | Drake Root Pauldrons (278394) | 67.4 |  |  |  | 67.4 | 62.4 | 69.1 | 68.5 | 61.9 | 65.8 | 67.4 | top |  |
| 9 | Doomwarden Spaulders (278987) | 67.0 |  |  |  | 67.0 | 42.0 | 68.3 | 63.9 | 47.5 | 50.7 | 57.5 | top |  |
| 10 | Pauldrons of Zin-Azshari (278526) | 65.8 |  |  |  | 65.8 | 48.5 | 66.7 | 60.2 | 49.0 | 50.3 | 59.5 | top |  |
| 11 | Defiler's Lamellar Spaulders (20184) | 64.1 |  |  |  | 64.1 | 59.0 | 65.8 | 65.5 | 59.1 | 62.9 | 64.0 | top |  |
| 12 | Pauldrons of Shattered Summits (278915) | 50.3 |  |  |  | 50.3 | 65.5 | 52.0 | 47.5 | 52.0 | 49.1 | 55.6 | top |  |
| 13 | Pauldrons of Heroism (226867) | 60.5 |  |  | 3.1 | 63.6 | 57.7 | 65.2 | 65.4 | 57.5 | 61.8 | 63.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 14 | Spaulders of Heroism (226858) | 57.5 |  |  | 3.1 | 60.7 | 56.3 | 62.0 | 61.5 | 55.8 | 58.8 | 59.8 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Darkspear Spaulders (272108) | 60.6 |  |  |  | 60.6 | 58.3 | 61.3 | 58.6 | 57.8 | 56.3 | 59.4 | top |  |
| 16 | Spaulders of Valor (16733) | 55.3 |  |  | 3.5 | 58.8 | 53.6 | 60.2 | 60.3 | 53.3 | 57.0 | 58.3 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Mantle of the Greatstag (278212) | 54.2 |  |  |  | 54.2 | 45.2 | 56.0 | 58.5 | 48.5 | 54.0 | 52.3 | top |  |
| 18 | Darkspear Epaulets (272106) | 55.0 |  |  |  | 55.0 | 48.3 | 57.1 | 57.5 | 55.0 | 54.5 | 51.7 | top |  |
| 19 | Lightforge Spaulders (16729) | 45.0 |  |  | 1.5 | 46.5 | 56.6 | 48.1 | 46.4 | 43.5 | 45.7 | 48.4 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Spaulders of the King's Hunt (278410) | 46.6 |  |  |  | 46.6 | 56.5 | 49.0 | 48.8 | 44.7 | 47.5 | 46.7 | top |  |
| 21 | Mantle of Desire (278968) | 49.8 |  |  |  | 49.8 | 45.2 | 50.6 | 45.7 | 44.0 | 47.8 | 54.0 | top |  |
| 22 | Ebonsteel Spaulders (12557) | 52.8 |  |  |  | 52.8 | 49.4 | 54.0 | 53.1 | 47.9 | 50.4 | 52.2 | top, guide |  |
| 23 | Defiler's Leather Shoulders (20194) | 48.8 |  |  | 3.0 | 51.9 | 46.2 | 53.3 | 53.9 | 48.6 | 51.5 | 49.4 | top |  |
| 24 | Defiler's Chain Pauldrons (20158) | 48.3 |  |  | 3.0 | 51.3 | 45.5 | 52.9 | 53.7 | 47.9 | 50.5 | 48.4 | top |  |
| 25 | Darkspear Mantle (272107) | 52.4 |  |  |  | 52.4 | 50.4 | 53.0 | 50.5 | 49.9 | 47.6 | 50.2 | top |  |
| 29 | Slamshot Shoulders (13166) | 44.7 |  |  |  | 44.7 | 49.6 | 45.6 | 43.8 | 40.6 | 42.2 | 44.6 | top |  |
| 35 | Savage Gladiator Shoulders (277117) | 31.4 |  |  | 3.6 | 35.0 | 47.4 | 36.1 | 34.5 | 33.4 | 34.9 | 37.2 | guide |  |
| 37 | Spaulders of Containment (287022) | 46.5 |  |  |  | 46.5 | 29.2 | 47.0 | 41.7 | 31.9 | 32.3 | 38.7 | guide |  |
| 41 | Sentinel's Pauldrons (250577) | 44.3 |  |  |  | 44.3 | 39.0 | 45.6 | 46.3 | 38.3 | 42.5 | 44.6 | guide |  |
| 56 | Beaststalker's Mantle (16679) | 37.0 |  |  | 3.1 | 40.1 | 36.2 | 41.0 | 41.3 | 37.0 | 38.8 | 37.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Shadowcraft Spaulders (16708) | 33.6 |  |  | 3.1 | 36.7 | 34.0 | 38.3 | 39.7 | 35.4 | 37.8 | 34.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Truestrike Shoulders (12927) | 19.8 |  |  |  | 19.8 | 39.6 | 21.2 | 19.5 | 20.1 | 21.2 | 22.8 | guide |  |
| 69 | Imperial Plate Shoulders (12428) | 33.9 |  |  | 3.8 | 37.6 | 36.6 | 38.1 | 36.9 | 34.2 | 35.7 | 38.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 98 | Stormshroud Shoulders (15058) | 28.3 |  |  | 1.0 | 29.3 | 25.8 | 29.4 | 30.1 | 30.0 | 32.7 | 31.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 119 | Pauldrons of Elements (16669) | 27.4 |  |  | 1.5 | 29.0 | 28.0 | 29.4 | 28.7 | 25.6 | 26.7 | 28.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Defias Enforcer's Shoulderpads (276741) | 24.3 |  |  |  | 24.3 | 23.0 | 24.6 | 23.5 | 23.8 | 23.0 | 23.2 | unvalued: set not in the sim |  |
| 172 | Wildheart Spaulders (16718) | 13.6 |  |  | 3.1 | 16.7 | 15.9 | 16.8 | 16.5 | 15.2 | 15.5 | 15.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Dreadmist Mantle (16701) | 14.4 |  |  | 1.5 | 16.0 | 14.7 | 16.0 | 15.9 | 14.5 | 14.8 | 14.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 205 | Magister's Mantle (16689) | 8.0 |  |  | 1.5 | 9.6 | 9.0 | 9.6 | 9.5 | 8.7 | 8.9 | 9.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 206 | Devout Mantle (16695) | 6.4 |  |  | 1.5 | 8.0 | 7.6 | 8.0 | 7.9 | 7.2 | 7.4 | 7.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Twilight Cultist Mantle (20406) | 2.9 |  |  |  | 2.9 | 2.9 | 3.0 | 2.8 | 2.6 | 2.7 | 3.0 | unvalued: set not in the sim |  |

## back (32 of 1115 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 51.9 |  |  |  | 51.9 | 22.7 | 53.0 | 46.7 | 30.1 | 31.5 | 39.9 | top |  |
| 2 | Omenfur Pelt (278962) | 27.3 |  |  |  | 27.3 | 40.7 | 29.5 | 29.9 | 28.0 | 30.1 | 28.0 | top, current |  |
| 3 | Cloak of the Unerring (278412) | 26.8 |  |  |  | 26.8 | 38.1 | 28.2 | 27.7 | 26.8 | 28.8 | 29.1 | top |  |
| 4 | Regent's Veil (278550) | 27.6 |  |  |  | 27.6 | 38.1 | 28.9 | 28.7 | 26.0 | 28.2 | 28.6 | top |  |
| 5 | Shifting Cloak (18511) | 31.4 |  |  |  | 31.4 | 24.4 | 32.3 | 35.7 | 29.9 | 37.5 | 32.9 | top, guide |  |
| 6 | Eskhandar's Pelt (18204) | 19.2 |  |  | 2.1 | 21.3 | 34.4 | 22.3 | 20.3 | 24.5 | 21.5 | 22.4 | top |  |
| 7 | Stalwart Cloak (272415) | 18.0 |  |  |  | 18.0 | 30.7 | 18.9 | 17.8 | 17.5 | 18.1 | 19.0 | top, guide |  |
| 8 | Shroud of Bygone Thrones (278514) | 27.4 |  |  |  | 27.4 | 23.9 | 28.2 | 28.9 | 26.0 | 28.0 | 26.5 | top |  |
| 9 | Phantom Commander Cloak (278259) | 25.4 |  |  |  | 25.4 | 20.4 | 26.9 | 28.6 | 24.9 | 27.3 | 23.9 | top |  |
| 10 | Stoneskin Gargoyle Cape (13397) | 26.6 |  |  |  | 26.6 | 23.6 | 27.2 | 27.6 | 24.8 | 26.4 | 25.4 | top, guide |  |
| 11 | Howler's Furs (272414) | 14.6 |  |  |  | 14.6 | 27.6 | 15.6 | 14.4 | 14.9 | 15.8 | 16.5 | top, guide |  |
| 12 | Shadow Prowler's Cloak (22269) | 23.9 |  |  |  | 23.9 | 19.8 | 25.0 | 26.3 | 22.9 | 24.6 | 21.8 | top, guide |  |
| 13 | Drape of the Black Thorn (278215) | 24.4 |  |  |  | 24.4 | 23.1 | 24.7 | 23.3 | 25.8 | 23.0 | 22.8 | top |  |
| 14 | Astral Veil (278539) | 11.1 |  |  |  | 11.1 | 25.5 | 12.0 | 11.0 | 11.5 | 11.9 | 12.7 | top |  |
| 15 | Predator's Shroud (287044) | 23.7 |  |  |  | 23.7 | 20.4 | 24.3 | 24.9 | 22.2 | 23.6 | 21.7 | top |  |
| 16 | Decayer's Drape (278270) | 10.2 |  |  |  | 10.2 | 24.2 | 11.4 | 10.7 | 9.5 | 10.1 | 11.7 | top |  |
| 17 | Redoubt Cloak (18495) | 22.0 |  |  |  | 22.0 | 17.9 | 22.7 | 23.9 | 18.8 | 21.2 | 20.6 | top, guide |  |
| 18 | The Emperor's New Cape (11930) | 22.2 |  |  |  | 22.2 | 19.1 | 22.8 | 23.4 | 20.7 | 21.8 | 20.0 | top |  |
| 19 | Deathguard's Cloak (20068) | 22.5 |  |  |  | 22.5 | 20.2 | 23.0 | 23.0 | 21.1 | 22.5 | 21.4 | top |  |
| 20 | Pale Moon Cloak (18734) | 18.0 |  |  |  | 18.0 | 23.0 | 18.3 | 17.9 | 16.7 | 18.3 | 19.0 | top |  |
| 21 | Fel Cape (279269) | 20.5 |  |  |  | 20.5 | 19.3 | 20.7 | 19.6 | 22.0 | 18.7 | 18.4 | top, guide |  |
| 22 | Cape of the Black Baron (13340) | 19.8 |  |  |  | 19.8 | 16.4 | 20.8 | 21.8 | 19.3 | 21.1 | 18.9 | top |  |
| 23 | Cloak of the Tidemistress (276737) | 15.5 |  |  |  | 15.5 | 21.3 | 16.0 | 15.4 | 14.6 | 15.1 | 15.4 | top, guide |  |
| 24 | Blisterbane Wrap (12552) | 18.9 |  |  |  | 18.9 | 16.7 | 19.9 | 21.1 | 18.2 | 20.1 | 17.9 | top |  |
| 25 | Phantasmal Cloak (18689) | 20.4 |  |  |  | 20.4 | 19.3 | 20.6 | 20.1 | 18.7 | 19.8 | 20.7 | top |  |
| 26 | Drape of the Black March (278917) | 17.0 |  |  |  | 17.0 | 16.5 | 17.2 | 15.5 | 20.5 | 15.2 | 15.5 | top |  |
| 27 | Master's Cloak of the Monkey (10249, suffix 611) | 19.0 |  |  |  | 19.0 | 16.0 | 19.7 | 20.5 | 18.0 | 19.1 | 17.3 | top |  |
| 28 | Masterwork Cape of the Monkey (10267, suffix 611) | 19.0 |  |  |  | 19.0 | 16.0 | 19.7 | 20.5 | 18.0 | 19.1 | 17.3 | top |  |
| 29 | Supreme Cape of the Monkey (15437, suffix 611) | 19.0 |  |  |  | 19.0 | 16.0 | 19.7 | 20.5 | 18.0 | 19.1 | 17.3 | top |  |
| 30 | Chromatic Cloak (18509) | 17.2 |  |  |  | 17.2 | 19.9 | 17.4 | 15.9 | 20.2 | 17.7 | 18.7 | top |  |
| 31 | Bloodmoon Cloak (12967) | 19.0 |  |  |  | 19.0 | 16.8 | 19.3 | 20.0 | 17.1 | 18.1 | 17.4 | top |  |
| 36 | Horseman's Unyielding Shroud (284100) | 17.9 |  |  | 1.4 | 19.4 | 18.0 | 19.5 | 19.2 | 17.9 | 18.7 | 18.3 | top |  |

## chest (44 of 2475 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Resolve (278979) | 111.4 |  |  |  | 111.4 | 106.4 | 112.9 | 113.0 | 102.2 | 109.8 | 117.6 | top |  |
| 2 | Breastplate of Glory (280902) | 102.5 |  |  | 6.2 | 108.7 | 105.8 | 111.5 | 99.6 | 83.9 | 85.2 | 101.2 | top, current: Battlegear of Glory: 3 piece bonus not modelled |  |
| 3 | Chestguard of Glory (280908) | 94.6 |  |  | 6.0 | 100.6 | 107.4 | 103.7 | 102.8 | 91.7 | 98.1 | 102.8 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 4 | Convergence Plate (278500) | 95.3 |  |  |  | 95.3 | 73.9 | 96.5 | 88.3 | 73.5 | 75.8 | 87.8 | top |  |
| 5 | Chestguard of Heroism (226872) | 87.4 |  |  | 3.1 | 90.5 | 81.6 | 92.8 | 93.4 | 81.3 | 87.8 | 89.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Dynastic Breastplate (279486) | 74.1 |  |  |  | 74.1 | 90.3 | 76.2 | 71.2 | 73.7 | 71.5 | 77.9 | top |  |
| 7 | Breastplate of Heroism (226862) | 77.8 |  |  | 3.1 | 80.9 | 89.6 | 83.3 | 81.5 | 75.6 | 79.8 | 82.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Breastplate of the Chromatic Flight (12895) | 86.9 |  |  |  | 86.9 | 79.6 | 89.2 | 89.1 | 79.7 | 85.7 | 88.1 | top, guide |  |
| 9 | Warplate of Burden (278452) | 85.2 |  |  |  | 85.2 | 80.3 | 87.8 | 85.6 | 82.4 | 84.5 | 88.5 | top |  |
| 10 | Ironoak Breastplate (278207) | 84.0 |  |  |  | 84.0 | 76.2 | 85.7 | 85.6 | 73.4 | 79.2 | 82.4 | top |  |
| 11 | Ornate Adamantium Breastplate (15413) | 73.9 |  |  |  | 73.9 | 67.8 | 75.6 | 75.0 | 64.3 | 69.5 | 74.0 | top, guide |  |
| 12 | Cuirass of the Broken Oath (278275) | 71.6 |  |  |  | 71.6 | 64.2 | 73.9 | 73.3 | 71.5 | 69.6 | 67.3 | top |  |
| 13 | Breastplate of Valor (16730) | 68.8 |  |  | 3.5 | 72.3 | 67.9 | 73.6 | 72.5 | 66.0 | 69.3 | 71.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Dreambound Husk (278429) | 68.8 |  |  |  | 68.8 | 59.0 | 71.0 | 73.4 | 62.3 | 69.7 | 69.5 | top |  |
| 15 | Kromcrush's Chestplate (18503) | 71.0 |  |  |  | 71.0 | 65.3 | 72.7 | 72.1 | 61.9 | 67.4 | 72.4 | top |  |
| 16 | Deathbone Chestplate (14624) | 63.9 |  |  | 4.9 | 68.8 | 60.5 | 70.9 | 72.2 | 59.1 | 65.5 | 68.4 | top |  |
| 17 | Enchanted Thorium Breastplate (12618) | 69.8 |  |  |  | 69.8 | 63.8 | 71.3 | 71.0 | 61.2 | 66.1 | 69.5 | top, guide |  |
| 18 | Warrior's Embrace (10845) | 64.9 |  |  |  | 64.9 | 55.2 | 66.3 | 69.8 | 57.3 | 70.2 | 69.4 | top |  |
| 19 | Scarletfang Vest (278935) | 65.2 |  |  |  | 65.2 | 67.4 | 69.7 | 65.6 | 53.6 | 56.7 | 59.0 | top |  |
| 20 | Warhide Vest (278973) | 65.4 |  |  |  | 65.4 | 57.5 | 67.7 | 68.9 | 60.8 | 64.6 | 61.8 | top |  |
| 21 | Tunic of the Restless (278449) | 56.8 |  |  |  | 56.8 | 68.6 | 60.0 | 61.1 | 55.3 | 59.8 | 56.3 | top |  |
| 22 | Onyxia Scale Breastplate (15141) | 65.5 |  |  |  | 65.5 | 61.7 | 67.2 | 65.4 | 64.7 | 64.5 | 66.4 | top |  |
| 23 | Vest of the Lightless Sky (278509) | 57.6 |  |  |  | 57.6 | 66.4 | 60.0 | 58.4 | 60.8 | 59.0 | 59.0 | top |  |
| 24 | Savage Gladiator Chain (11726) | 61.3 |  |  | 3.6 | 64.9 | 60.4 | 66.4 | 64.7 | 65.4 | 63.1 | 63.4 | top, guide |  |
| 25 | Breastplate of Bloodthirst (12757) | 60.5 |  |  |  | 60.5 | 66.3 | 63.4 | 64.4 | 58.9 | 63.4 | 60.6 | top |  |
| 26 | Burnished Pridescales (280073) | 53.2 |  |  |  | 53.2 | 65.5 | 54.7 | 51.9 | 49.0 | 51.5 | 56.6 | top, guide |  |
| 30 | Skul's Cold Embrace (13394) | 63.6 |  |  |  | 63.6 | 59.2 | 64.8 | 64.0 | 56.2 | 60.6 | 64.6 | top |  |
| 40 | Lightforge Breastplate (16726) | 58.9 |  |  | 1.5 | 60.5 | 58.6 | 61.2 | 58.7 | 55.9 | 56.4 | 60.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Beaststalker's Tunic (16674) | 54.4 |  |  | 3.1 | 57.5 | 51.5 | 59.2 | 59.8 | 53.7 | 57.0 | 55.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Imperial Plate Chest (12422) | 51.2 |  |  | 3.8 | 55.0 | 53.3 | 55.6 | 53.8 | 49.7 | 52.1 | 56.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 56 | Dawn Armor (252483) | 48.5 |  |  |  | 48.5 | 54.7 | 52.0 | 52.6 | 51.6 | 51.8 | 47.9 | guide |  |
| 74 | Shadowcraft Tunic (16721) | 43.1 |  |  | 3.1 | 46.2 | 50.7 | 48.7 | 49.8 | 45.1 | 48.2 | 45.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Bloodmail Hauberk (14611) | 42.7 |  |  | 2.5 | 45.3 | 41.2 | 45.5 | 46.5 | 41.1 | 48.5 | 49.0 | set partner |  |
| 89 | Defias Enforcer's Chest (287020) | 43.4 |  |  |  | 43.4 | 37.6 | 45.0 | 46.3 | 41.3 | 44.6 | 42.3 | unvalued: set not in the sim |  |
| 138 | Cadaverous Armor (14637) | 32.1 |  |  | 1.0 | 33.1 | 30.2 | 33.3 | 33.4 | 30.4 | 35.0 | 34.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 159 | Vest of Elements (16666) | 29.5 |  |  | 1.5 | 31.0 | 30.1 | 31.5 | 30.5 | 27.1 | 28.0 | 30.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Stormshroud Armor (15056) | 25.8 |  |  | 1.0 | 26.8 | 24.4 | 27.0 | 26.5 | 31.2 | 30.0 | 29.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 165 | Dragonscale Breastplate (8367) | 26.1 |  |  |  | 26.1 | 30.3 | 26.4 | 25.8 | 25.6 | 26.0 | 28.7 | unvalued: unmodelled use |  |
| 207 | Dreadmist Robe (16700) | 21.0 |  |  | 1.5 | 22.5 | 21.3 | 22.9 | 22.8 | 19.7 | 20.4 | 20.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 211 | Wildheart Vest (16706) | 19.3 |  |  | 3.1 | 22.4 | 21.2 | 22.5 | 22.1 | 20.2 | 20.8 | 21.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 243 | Devout Robe (16690) | 14.9 |  |  | 1.5 | 16.4 | 15.3 | 16.5 | 16.3 | 14.9 | 15.2 | 15.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 248 | The Postmaster's Tunic (13388) | 14.8 |  |  | 0.0 | 14.8 | 13.7 | 14.9 | 14.7 | 13.3 | 13.7 | 13.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 254 | Magister's Robes (16688) | 11.7 |  |  | 1.5 | 13.2 | 12.4 | 13.3 | 13.1 | 12.0 | 12.3 | 12.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 286 | Twilight Cultist Robe (20407) | 3.9 |  |  |  | 3.9 | 3.9 | 4.0 | 3.7 | 3.4 | 3.5 | 4.0 | unvalued: set not in the sim |  |

## wrist (38 of 1551 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Armplates of Dominion (278685) | 57.5 |  |  |  | 57.5 | 39.0 | 58.3 | 51.9 | 41.1 | 42.3 | 51.1 | top |  |
| 2 | Vambraces of Bound Spirit (278445) | 49.4 |  |  |  | 49.4 | 44.2 | 50.1 | 51.4 | 42.3 | 48.5 | 48.9 | top |  |
| 3 | Astral Bindings (278300) | 46.3 |  |  |  | 46.3 | 27.9 | 47.2 | 43.9 | 32.2 | 34.1 | 38.8 | top |  |
| 4 | Dream Prison Shackles (278507) | 38.2 |  |  |  | 38.2 | 47.2 | 39.7 | 38.9 | 34.5 | 37.0 | 39.2 | top |  |
| 5 | Kindred Bands (278499) | 37.7 |  |  |  | 37.7 | 46.5 | 39.9 | 40.2 | 36.8 | 39.2 | 37.7 | top, current |  |
| 6 | Nightwarden Bindings (278977) | 30.5 |  |  |  | 30.5 | 46.5 | 33.0 | 33.2 | 31.2 | 33.5 | 31.7 | top |  |
| 7 | Bracers of Borrowed Power (280211) | 43.5 |  |  |  | 43.5 | 40.4 | 44.5 | 44.1 | 40.1 | 42.7 | 43.8 | top |  |
| 8 | Destructive Bindings (278948) | 36.0 |  |  |  | 36.0 | 43.1 | 37.8 | 34.4 | 34.2 | 37.6 | 38.1 | top |  |
| 9 | Berserker Bracers (19578) | 41.6 |  |  |  | 41.6 | 38.8 | 42.5 | 42.1 | 38.4 | 41.0 | 42.4 | top |  |
| 10 | Bracers of Royal Authority (278549) | 36.4 |  |  |  | 36.4 | 42.3 | 37.3 | 35.7 | 33.9 | 36.1 | 39.5 | top |  |
| 11 | Wristguards of Heroism (226865) | 37.7 |  |  | 3.1 | 40.8 | 37.5 | 41.6 | 41.5 | 36.8 | 39.3 | 40.3 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 12 | Bearclaw Bracers (278322) | 41.0 |  |  |  | 41.0 | 39.7 | 41.6 | 39.4 | 40.5 | 38.5 | 41.0 | top |  |
| 13 | Bracers of Heroism (226863) | 36.0 |  |  | 3.1 | 39.2 | 36.8 | 39.9 | 39.3 | 36.1 | 37.9 | 39.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 14 | Spike Crested Bracers (280061) | 26.1 |  |  |  | 26.1 | 37.6 | 27.2 | 25.6 | 24.7 | 25.8 | 27.9 | top, guide |  |
| 15 | Gargantuan Wristguards (280010) | 27.6 |  |  |  | 27.6 | 37.5 | 28.5 | 27.0 | 25.8 | 27.0 | 29.0 | top, guide |  |
| 16 | Stillwind's Bindings (278502) | 27.7 |  |  |  | 27.7 | 37.4 | 29.5 | 29.8 | 27.6 | 29.4 | 27.9 | top |  |
| 17 | Bracers of Valor (16735) | 32.7 |  |  | 3.5 | 36.2 | 33.5 | 36.9 | 36.7 | 32.9 | 34.8 | 35.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Berserker Bracers (19580) | 35.7 |  |  |  | 35.7 | 33.3 | 36.5 | 36.1 | 33.0 | 35.3 | 36.4 | top |  |
| 19 | Forest Stalker's Bracers (19587) | 33.3 |  |  |  | 33.3 | 28.4 | 34.6 | 35.9 | 32.0 | 34.6 | 32.3 | top |  |
| 20 | Vigorsteel Vambraces (13951) | 34.4 |  |  |  | 34.4 | 35.6 | 35.3 | 34.9 | 31.6 | 33.1 | 33.2 | top |  |
| 21 | Scarlet Forgemaster's Bindings (284091) | 33.5 |  |  |  | 33.5 | 30.2 | 34.5 | 34.6 | 30.8 | 32.4 | 32.0 | top |  |
| 22 | Battleborn Armbraces (12936) | 20.1 |  |  |  | 20.1 | 34.2 | 21.3 | 18.6 | 22.6 | 19.6 | 22.5 | top, guide |  |
| 23 | Sentinel's Wristguards (250582) | 32.3 |  |  |  | 32.3 | 28.0 | 33.2 | 34.0 | 27.8 | 31.1 | 32.2 | top |  |
| 24 | Fel Hardened Bracers (18754) | 33.1 |  |  |  | 33.1 | 30.7 | 33.7 | 33.3 | 29.4 | 31.7 | 33.6 | top |  |
| 25 | Black Steel Bindings (22205) | 32.4 |  |  |  | 32.4 | 29.9 | 33.1 | 32.9 | 29.8 | 31.7 | 32.3 | top, guide |  |
| 26 | Deepwell Armguards (278657) | 32.4 |  |  |  | 32.4 | 26.9 | 32.8 | 29.1 | 27.8 | 29.5 | 31.7 | top |  |
| 27 | Beaststalker's Bindings (16681) | 27.5 |  |  | 3.1 | 30.5 | 26.6 | 31.6 | 32.5 | 28.9 | 30.7 | 28.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Blackmist Armguards (12966) | 18.3 |  |  |  | 18.3 | 32.4 | 19.2 | 18.2 | 17.8 | 19.2 | 20.3 | top |  |
| 29 | Slashclaw Bracers (13211) | 20.2 |  |  |  | 20.2 | 32.0 | 21.6 | 20.9 | 20.0 | 21.2 | 21.5 | guide |  |
| 31 | Lightforge Bracers (16722) | 29.6 |  |  | 1.5 | 31.1 | 29.1 | 31.7 | 31.4 | 28.6 | 30.1 | 31.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Vambraces of the Sadist (13400) | 28.8 |  |  |  | 28.8 | 28.2 | 29.3 | 27.3 | 29.4 | 26.7 | 28.7 | guide |  |
| 48 | Shadowcraft Bracers (16710) | 22.8 |  |  | 3.1 | 25.8 | 22.0 | 26.8 | 27.9 | 24.8 | 26.4 | 24.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Imperial Plate Bracers (12425) | 22.2 |  |  | 3.8 | 25.9 | 25.2 | 26.2 | 25.5 | 23.8 | 24.8 | 26.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 120 | Bindings of Elements (16671) | 13.2 |  |  | 1.5 | 14.7 | 18.3 | 15.1 | 14.5 | 13.6 | 14.1 | 14.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Dreadmist Bracers (16703) | 9.8 |  |  | 1.5 | 11.3 | 10.4 | 11.3 | 11.3 | 10.3 | 10.5 | 10.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Wildheart Bracers (16714) | 6.0 |  |  | 3.1 | 9.1 | 9.0 | 9.2 | 8.9 | 8.6 | 9.0 | 9.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Devout Bracers (16697) | 7.4 |  |  | 1.5 | 8.9 | 8.3 | 8.9 | 8.9 | 8.1 | 8.3 | 8.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Magister's Bindings (16683) | 6.9 |  |  | 1.5 | 8.4 | 8.2 | 8.6 | 8.6 | 7.3 | 7.5 | 7.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (47 of 1917 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gauntlets of Glory (280899) | 81.1 |  |  | 6.2 | 87.3 | 63.6 | 89.0 | 83.0 | 68.4 | 70.3 | 77.8 | top, current: Battlegear of Glory: 3 piece bonus not modelled |  |
| 2 | Talons of the Iron Raven (279503) | 78.9 |  |  |  | 78.9 | 40.9 | 80.9 | 73.1 | 51.5 | 54.2 | 64.0 | top |  |
| 3 | Gauntlets of Glory (273945) | 71.4 |  |  | 6.2 | 77.5 | 56.1 | 79.1 | 73.6 | 60.5 | 62.1 | 68.9 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Handguards of Glory (280905) | 69.5 |  |  | 6.0 | 75.5 | 67.8 | 77.3 | 78.3 | 67.8 | 73.1 | 75.0 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 5 | Huntmaster's Gauntlets (278277) | 68.7 |  |  |  | 68.7 | 49.5 | 69.6 | 62.8 | 51.0 | 52.5 | 61.8 | top |  |
| 6 | Handguards of Glory (273949) | 59.5 |  |  | 6.0 | 65.5 | 59.0 | 67.0 | 67.7 | 58.9 | 63.4 | 65.0 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 7 | Great-Horn Gauntlets (278537) | 53.4 |  |  |  | 53.4 | 67.3 | 55.0 | 51.4 | 53.3 | 52.2 | 57.0 | top |  |
| 8 | Mooncrusher Handguards (278924) | 64.2 |  |  |  | 64.2 | 41.4 | 65.4 | 61.1 | 46.1 | 49.1 | 55.7 | top |  |
| 9 | Suffocating Gauntlets (278418) | 63.4 |  |  |  | 63.4 | 53.8 | 64.6 | 63.4 | 49.8 | 57.5 | 58.0 | top |  |
| 10 | Handguards of Heroism (226870) | 53.9 |  |  | 3.1 | 57.1 | 50.5 | 57.8 | 59.6 | 51.0 | 60.1 | 60.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Heavy Thorium Gauntlets (279264) | 58.0 |  |  |  | 58.0 | 51.7 | 59.6 | 60.3 | 50.7 | 56.5 | 59.7 | top, guide |  |
| 12 | Raider Gauntlets (272095) | 58.4 |  |  |  | 58.4 | 54.5 | 59.7 | 59.0 | 53.9 | 57.6 | 59.5 | top |  |
| 13 | Chillhowl's Dominion (279493) | 54.7 |  |  |  | 54.7 | 50.9 | 55.8 | 55.1 | 48.5 | 52.8 | 56.9 | top |  |
| 14 | Gloves of Bitter Service (278464) | 53.8 |  |  |  | 53.8 | 50.8 | 56.0 | 52.7 | 41.2 | 45.1 | 51.1 | top |  |
| 15 | Stronghold Gauntlets (12639) | 51.7 |  |  |  | 51.7 | 48.1 | 52.3 | 52.0 | 47.6 | 49.6 | 50.1 | top, guide |  |
| 16 | Raider Gloves (272099) | 48.0 |  |  |  | 48.0 | 40.8 | 49.9 | 51.7 | 45.9 | 49.5 | 45.7 | top |  |
| 17 | Raider Gauntlets (272096) | 49.7 |  |  |  | 49.7 | 46.3 | 50.9 | 50.3 | 45.9 | 49.1 | 50.7 | top |  |
| 18 | Force Imbued Gauntlets (18383) | 43.1 | 5.9 |  |  | 49.1 | 45.0 | 50.1 | 50.1 | 43.1 | 46.2 | 48.5 | top |  |
| 19 | Sentinel's Gloves (250552) | 47.6 |  |  |  | 47.6 | 41.7 | 49.0 | 49.9 | 41.2 | 45.8 | 47.6 | top |  |
| 20 | Gloves of Stolen Divinity (280209) | 47.8 |  |  |  | 47.8 | 42.1 | 49.5 | 49.8 | 48.8 | 48.4 | 45.9 | top |  |
| 21 | Voone's Vice Grips (13963) | 31.9 |  |  |  | 31.9 | 49.6 | 33.9 | 32.9 | 31.4 | 33.1 | 33.5 | top, guide |  |
| 22 | Deathbone Gauntlets (14622) | 42.4 |  |  | 4.9 | 47.4 | 42.0 | 48.6 | 49.3 | 41.2 | 45.0 | 46.7 | set partner |  |
| 23 | Mourning Handguards (279257) | 46.5 |  |  |  | 46.5 | 40.5 | 48.1 | 49.2 | 43.4 | 46.1 | 43.5 | top |  |
| 25 | Boneclenched Gauntlets (14525) | 48.0 |  |  |  | 48.0 | 43.6 | 49.0 | 49.0 | 42.2 | 46.2 | 48.8 | top |  |
| 26 | Gauntlets of Heroism (226861) | 45.0 |  |  | 3.1 | 48.2 | 46.9 | 48.8 | 46.4 | 47.3 | 45.6 | 48.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 28 | Gauntlets of Valor (16737) | 42.9 |  |  | 3.5 | 46.4 | 43.1 | 47.4 | 47.1 | 41.9 | 45.2 | 47.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Godhunter Grips (278390) | 44.8 |  |  |  | 44.8 | 46.2 | 46.6 | 47.3 | 43.2 | 46.6 | 45.0 | top |  |
| 30 | Legionmaster's Handgrips (278988) | 30.4 |  |  |  | 30.4 | 46.8 | 32.1 | 29.4 | 31.4 | 28.8 | 31.9 | top |  |
| 31 | Octofinger Gauntlets (280086) | 39.1 |  |  |  | 39.1 | 46.2 | 40.0 | 40.4 | 36.0 | 43.0 | 43.6 | top, guide |  |
| 32 | Thunderwake Handguards (278510) | 28.1 |  |  |  | 28.1 | 46.0 | 29.5 | 27.7 | 27.0 | 28.0 | 29.9 | top |  |
| 35 | Longwatch Handguards (278205) | 42.8 |  |  |  | 42.8 | 37.2 | 44.8 | 45.3 | 44.0 | 43.3 | 40.7 | top |  |
| 40 | Reiver Claws (13162) | 42.7 |  |  |  | 42.7 | 41.4 | 43.2 | 40.9 | 41.8 | 39.7 | 42.4 | guide |  |
| 70 | Savage Gladiator Grips (11730) | 32.4 |  |  | 3.6 | 36.0 | 32.8 | 36.8 | 37.0 | 33.5 | 35.2 | 34.7 | set partner |  |
| 71 | Imperial Plate Gauntlets (250589) | 32.6 |  |  | 3.8 | 36.4 | 35.2 | 36.8 | 35.7 | 33.1 | 34.6 | 36.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 76 | Beaststalker's Gloves (16676) | 31.7 |  |  | 3.1 | 34.8 | 30.9 | 35.9 | 36.4 | 32.5 | 34.4 | 33.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Lightforge Gauntlets (16724) | 33.5 |  |  | 1.5 | 35.1 | 34.1 | 35.5 | 34.2 | 31.7 | 33.3 | 36.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Edgemaster's Handguards (14551) | 28.0 |  | 7.3 |  | 35.3 | 19.4 | 35.8 | 30.5 | 22.2 | 21.6 | 28.0 | guide |  |
| 84 | Shadowcraft Gloves (16712) | 30.3 |  |  | 3.1 | 33.4 | 29.5 | 34.5 | 35.3 | 31.8 | 34.0 | 32.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Bloodmail Gauntlets (14615) | 29.9 |  |  | 2.5 | 32.5 | 31.6 | 32.9 | 31.0 | 33.1 | 30.7 | 32.4 | set partner |  |
| 128 | Gauntlets of Elements (16672) | 14.6 |  |  | 1.5 | 16.1 | 28.3 | 17.0 | 15.7 | 15.6 | 16.2 | 18.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Dreadmist Wraps (16705) | 13.4 |  |  | 1.5 | 14.9 | 27.7 | 15.8 | 14.9 | 15.0 | 15.5 | 16.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Stormshroud Gloves (21278) | 11.1 |  |  | 1.0 | 12.1 | 26.2 | 13.1 | 10.9 | 15.8 | 12.4 | 14.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 157 | Cadaverous Gloves (14640) | 22.8 |  |  | 1.0 | 23.8 | 22.5 | 24.0 | 23.3 | 21.8 | 23.0 | 23.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 204 | Gloves of Holy Might (867) | 11.5 |  |  |  | 11.5 | 11.6 | 11.7 | 10.3 | 13.9 | 10.5 | 11.3 | guide |  |
| 220 | Magister's Gloves (16684) | 9.0 |  |  | 1.5 | 10.5 | 9.9 | 10.6 | 10.5 | 9.6 | 9.8 | 9.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 221 | Devout Gloves (16692) | 9.0 |  |  | 1.5 | 10.5 | 9.9 | 10.6 | 10.5 | 9.6 | 9.8 | 9.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 232 | Wildheart Gloves (16717) | 5.3 |  |  | 3.1 | 8.4 | 8.4 | 8.5 | 8.2 | 7.7 | 7.9 | 8.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (43 of 1789 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Fallen World Girdle (278926) | 70.8 |  |  |  | 70.8 | 66.6 | 71.8 | 72.9 | 64.7 | 69.8 | 73.8 | top, current |  |
| 2 | Cord of Ancient Burden (278497) | 58.5 |  |  |  | 58.5 | 46.7 | 61.4 | 65.4 | 53.4 | 60.2 | 56.1 | top |  |
| 3 | Belt of Fallen Kingdoms (278513) | 62.2 |  |  |  | 62.2 | 55.1 | 63.3 | 65.3 | 53.1 | 61.6 | 62.2 | top |  |
| 4 | Valiant's Waistguard (272403) | 56.8 |  |  |  | 56.8 | 50.6 | 58.8 | 59.5 | 53.2 | 57.1 | 55.9 | top, guide |  |
| 5 | Shattering Star Girdle (278303) | 53.3 |  |  |  | 53.3 | 58.2 | 54.4 | 51.6 | 52.3 | 50.8 | 53.9 | top |  |
| 6 | Waistguard of Heroism (226866) | 52.2 |  |  | 3.1 | 55.4 | 49.7 | 56.7 | 57.2 | 49.6 | 53.8 | 55.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Lover's Guile (278965) | 44.1 |  |  |  | 44.1 | 54.8 | 46.5 | 46.9 | 43.6 | 46.9 | 45.1 | top |  |
| 8 | Rootbound Girdle (278240) | 44.8 |  |  |  | 44.8 | 54.5 | 46.5 | 45.8 | 40.4 | 43.4 | 45.7 | top |  |
| 9 | Girdle of the Drowned (278424) | 40.4 |  |  |  | 40.4 | 52.9 | 41.7 | 39.5 | 37.8 | 39.9 | 43.6 | top |  |
| 10 | Brigam Girdle (13142) | 40.3 |  |  |  | 40.3 | 52.5 | 41.5 | 39.6 | 37.7 | 39.7 | 42.8 | top, guide |  |
| 11 | Belt of Valor (16736) | 46.6 |  |  | 3.5 | 50.1 | 45.0 | 51.5 | 52.1 | 45.3 | 49.3 | 50.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Darklash Girdle (278951) | 50.1 |  |  |  | 50.1 | 44.3 | 51.9 | 52.0 | 50.3 | 49.3 | 46.8 | top |  |
| 13 | Belt of Heroism (226864) | 46.8 |  |  | 3.1 | 49.9 | 46.4 | 51.0 | 50.6 | 46.2 | 48.9 | 49.8 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 14 | Warbelt of the Wildlord (279497) | 40.9 |  |  |  | 40.9 | 50.2 | 42.0 | 40.3 | 38.6 | 41.1 | 44.0 | top |  |
| 15 | Handcrafted Mastersmith Girdle (13502) | 48.7 |  |  |  | 48.7 | 45.5 | 49.8 | 49.1 | 44.3 | 47.0 | 48.8 | top, guide |  |
| 16 | Frost Giant Belt (279517) | 46.7 |  |  |  | 46.7 | 45.6 | 47.3 | 44.8 | 45.8 | 44.5 | 48.2 | top |  |
| 17 | Worldbreaker Belt (278989) | 45.3 |  |  |  | 45.3 | 44.4 | 45.9 | 43.8 | 42.9 | 43.6 | 47.8 | top |  |
| 18 | Blackmaw Chain Belt (280067) | 42.3 |  |  |  | 42.3 | 35.0 | 43.5 | 46.4 | 39.5 | 47.5 | 43.7 | top |  |
| 19 | Primeval Beast Girdle (278393) | 45.8 |  |  |  | 45.8 | 40.9 | 46.9 | 47.2 | 39.5 | 42.9 | 44.7 | top |  |
| 20 | Sentinel's Waistguard (250572) | 45.0 |  |  |  | 45.0 | 39.6 | 46.2 | 47.0 | 39.1 | 43.6 | 45.5 | top, guide |  |
| 21 | Waistguard of the Inexorable (278944) | 46.0 |  |  |  | 46.0 | 44.3 | 46.6 | 45.1 | 41.5 | 43.7 | 46.9 | top |  |
| 22 | Deathbone Girdle (14620) | 40.1 |  |  | 4.9 | 45.0 | 40.0 | 46.1 | 46.8 | 39.3 | 42.8 | 44.2 | top |  |
| 23 | Belt of Endless Marches (278256) | 43.2 |  |  |  | 43.2 | 36.7 | 45.1 | 46.7 | 40.9 | 43.9 | 40.7 | top |  |
| 24 | Winterhide Cinch (278616) | 44.4 |  |  |  | 44.4 | 28.9 | 44.9 | 39.3 | 34.9 | 31.6 | 37.1 | top |  |
| 25 | Defiler's Plate Girdle (20204) | 40.1 |  |  | 3.0 | 43.1 | 42.3 | 43.7 | 41.4 | 42.8 | 40.9 | 44.0 | top |  |
| 26 | Officer's Waistguard (250571) | 42.6 |  |  |  | 42.6 | 39.2 | 43.7 | 43.4 | 39.4 | 41.9 | 42.5 | guide |  |
| 28 | Moonsplitter Cord (278308) | 32.9 |  |  |  | 32.9 | 41.9 | 35.5 | 35.3 | 36.5 | 35.4 | 33.2 | top |  |
| 29 | Waistguard of Hidden Splendor (278916) | 38.5 |  |  |  | 38.5 | 38.2 | 39.2 | 35.7 | 41.0 | 34.6 | 37.5 | top |  |
| 36 | Bloodmail Belt (14614) | 35.7 |  |  | 2.5 | 38.3 | 34.6 | 39.3 | 39.6 | 35.9 | 38.3 | 37.8 | set partner |  |
| 44 | Omokk's Girth Restrainer (13959) | 37.1 |  |  |  | 37.1 | 36.3 | 37.6 | 35.3 | 36.9 | 34.8 | 37.7 | guide |  |
| 47 | Lightforge Belt (16723) | 29.5 |  |  | 1.5 | 31.0 | 37.1 | 31.8 | 30.3 | 28.7 | 30.1 | 32.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Shadowcraft Belt (16713) | 29.7 |  |  | 3.1 | 32.8 | 28.9 | 33.8 | 34.7 | 31.3 | 33.5 | 31.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Girdle of Extracted Answers (276742) | 33.7 |  |  |  | 33.7 | 32.2 | 34.0 | 33.0 | 30.3 | 31.9 | 33.8 | guide |  |
| 71 | Defiler's Chain Girdle (20150) | 30.4 |  |  | 3.0 | 33.4 | 32.3 | 33.9 | 31.9 | 34.0 | 31.5 | 32.6 | set partner |  |
| 72 | Imperial Plate Belt (12424) | 29.1 |  |  | 3.8 | 32.8 | 31.8 | 33.2 | 32.3 | 30.0 | 31.4 | 33.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 88 | Beaststalker's Belt (16680) | 27.5 |  |  | 3.1 | 30.6 | 27.8 | 31.4 | 31.6 | 28.7 | 30.6 | 30.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Defiler's Leather Girdle (20190) | 25.5 |  |  | 3.0 | 28.5 | 27.7 | 28.9 | 27.1 | 29.7 | 27.1 | 27.9 | set partner |  |
| 105 | Cadaverous Belt (14636) | 25.9 |  |  | 1.0 | 26.9 | 24.2 | 27.1 | 27.5 | 24.8 | 28.9 | 28.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 158 | Cord of Elements (16673) | 19.3 |  |  | 1.5 | 20.8 | 20.5 | 21.2 | 20.6 | 18.5 | 19.6 | 21.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Wildheart Belt (16716) | 11.9 |  |  | 3.1 | 15.0 | 14.2 | 15.1 | 14.8 | 13.7 | 14.0 | 14.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Dreadmist Belt (16702) | 10.5 |  |  | 1.5 | 12.0 | 11.3 | 12.1 | 12.1 | 10.7 | 11.0 | 11.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 211 | Magister's Belt (16685) | 7.3 |  |  | 1.5 | 8.8 | 8.4 | 8.9 | 8.9 | 7.8 | 8.1 | 8.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 218 | Devout Belt (16696) | 5.5 |  |  | 1.5 | 7.0 | 6.7 | 7.1 | 7.0 | 6.4 | 6.6 | 6.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (47 of 2136 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mortal King Legguards (278486) | 106.7 |  |  |  | 106.7 | 80.9 | 109.0 | 100.9 | 88.0 | 87.7 | 97.0 | top |  |
| 2 | Talusguard Legplates (278920) | 99.7 |  |  |  | 99.7 | 93.6 | 101.0 | 100.8 | 89.1 | 98.0 | 104.4 | top, current |  |
| 3 | Legplates of Glory (280901) | 87.2 |  |  | 6.2 | 93.3 | 102.4 | 96.1 | 94.4 | 87.8 | 92.3 | 95.5 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Legguards of Glory (280907) | 91.3 |  |  | 6.0 | 97.3 | 87.7 | 99.1 | 101.2 | 84.4 | 95.3 | 98.3 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 5 | Legguards of Heroism (226868) | 83.5 |  |  | 3.1 | 86.6 | 82.8 | 87.7 | 87.7 | 79.7 | 85.3 | 90.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Legplates of Glory (273944) | 74.3 |  |  | 6.2 | 80.4 | 87.5 | 82.8 | 81.4 | 75.7 | 79.5 | 82.1 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 7 | Legguards of Glory (273948) | 77.4 |  |  | 6.0 | 83.4 | 75.1 | 84.9 | 86.9 | 72.3 | 81.8 | 84.2 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 8 | Outrider's Plate Legguards (22651) | 73.5 |  |  |  | 73.5 | 84.9 | 75.2 | 71.2 | 71.3 | 71.0 | 76.5 | top |  |
| 9 | Azerothium Legplates (279265) | 82.2 |  |  |  | 82.2 | 75.8 | 84.1 | 83.6 | 75.6 | 80.3 | 81.6 | top, guide |  |
| 10 | Legplates of Valor (16732) | 76.2 |  |  | 3.5 | 79.7 | 76.8 | 80.9 | 80.4 | 75.2 | 79.7 | 83.8 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Legplates of Predatory Instinct (278411) | 64.9 |  |  |  | 64.9 | 83.6 | 66.9 | 63.5 | 60.5 | 63.8 | 69.8 | top |  |
| 12 | Greatbear Legguards (278958) | 81.2 |  |  |  | 81.2 | 55.7 | 83.5 | 81.2 | 63.5 | 68.6 | 72.0 | top |  |
| 13 | Dusksong Dungarees (278294) | 77.8 |  |  |  | 77.8 | 56.0 | 80.1 | 75.8 | 64.4 | 64.0 | 65.8 | top |  |
| 14 | Titanic Leggings (22385) | 50.8 |  |  |  | 50.8 | 78.5 | 53.3 | 48.5 | 52.3 | 51.8 | 59.2 | top, guide |  |
| 15 | Cloudkeeper Legplates (14554) | 75.0 |  |  |  | 75.0 | 68.8 | 77.0 | 76.7 | 69.2 | 73.6 | 74.5 | top |  |
| 16 | Legguards of the Last Stand (278267) | 73.5 |  |  |  | 73.5 | 64.3 | 75.0 | 74.5 | 60.7 | 67.0 | 68.6 | top |  |
| 17 | Warmaster Legguards (12935) | 66.4 |  |  |  | 66.4 | 58.7 | 66.8 | 69.9 | 59.1 | 74.7 | 74.3 | top |  |
| 18 | Outrider's Chain Leggings (22673) | 67.6 |  |  |  | 67.6 | 72.9 | 71.1 | 71.2 | 68.5 | 69.0 | 65.9 | top |  |
| 19 | Legplates of Heroism (226859) | 66.4 |  |  | 3.1 | 69.5 | 65.4 | 71.0 | 70.0 | 64.1 | 68.1 | 70.8 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 20 | Legplates of Vigilance (22328) | 63.7 |  |  |  | 63.7 | 69.6 | 66.3 | 66.7 | 55.9 | 61.8 | 64.9 | top, guide |  |
| 21 | Handcrafted Mastersmith Leggings (13498) | 67.3 |  |  |  | 67.3 | 50.1 | 68.3 | 61.8 | 50.8 | 52.5 | 61.9 | top, guide |  |
| 22 | Legguards of the Chromatic Defier (12903) | 63.1 |  |  |  | 63.1 | 57.0 | 65.5 | 67.0 | 60.4 | 64.5 | 61.9 | top |  |
| 23 | Outrider's Leather Pants (22740) | 63.9 |  |  |  | 63.9 | 55.7 | 66.0 | 66.8 | 63.3 | 63.0 | 58.8 | top |  |
| 24 | Wraithplate Leggings (18690) | 65.5 |  |  |  | 65.5 | 61.1 | 66.3 | 66.6 | 55.7 | 62.8 | 64.7 | top |  |
| 25 | Prestor's Stride (278553) | 58.8 |  |  |  | 58.8 | 66.3 | 61.6 | 61.7 | 57.4 | 61.0 | 59.6 | top |  |
| 26 | Deathbone Legguards (14623) | 58.6 |  |  | 4.9 | 63.5 | 56.5 | 65.2 | 66.0 | 55.1 | 60.2 | 62.5 | set partner |  |
| 27 | Enchanted Thorium Leggings (12619) | 64.5 |  |  |  | 64.5 | 59.2 | 65.8 | 65.5 | 56.9 | 61.7 | 65.4 | top |  |
| 31 | Nightsaber Leggings (279488) | 58.2 |  |  |  | 58.2 | 63.6 | 61.0 | 62.2 | 56.2 | 59.7 | 55.7 | top |  |
| 32 | Leggings of the White Summit (278319) | 47.8 |  |  |  | 47.8 | 63.5 | 49.3 | 46.6 | 49.1 | 47.8 | 50.0 | top |  |
| 33 | Legplates of Reinforced Crystal (280024) | 60.6 |  |  |  | 60.6 | 58.7 | 61.4 | 58.5 | 58.0 | 56.8 | 60.6 | guide |  |
| 36 | Lightforge Legplates (16728) | 57.2 |  |  | 1.5 | 58.8 | 55.4 | 60.0 | 58.9 | 53.8 | 57.0 | 59.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Savage Gladiator Leggings (11728) | 52.3 |  |  | 3.6 | 55.9 | 50.2 | 57.4 | 57.9 | 52.3 | 55.5 | 54.2 | set partner |  |
| 51 | Beaststalker's Pants (16678) | 47.2 |  |  | 3.1 | 50.2 | 44.1 | 52.2 | 53.4 | 47.6 | 51.0 | 48.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Imperial Plate Leggings (12429) | 48.8 |  |  | 3.8 | 52.6 | 50.8 | 53.2 | 51.6 | 47.7 | 50.0 | 53.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 59 | Krol'dok Warplate Legplates (287013) | 49.7 |  |  |  | 49.7 | 44.6 | 50.8 | 51.0 | 43.3 | 47.2 | 49.3 | unvalued: set not in the sim |  |
| 61 | Bloodmail Legguards (14612) | 46.9 |  |  | 2.5 | 49.4 | 45.3 | 50.6 | 50.5 | 46.0 | 48.8 | 48.9 | set partner |  |
| 74 | Shadowcraft Pants (16709) | 41.4 |  |  | 3.1 | 44.5 | 37.9 | 46.2 | 47.9 | 42.4 | 45.2 | 41.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Blademaster Leggings (12963) | 32.4 |  |  |  | 32.4 | 40.9 | 33.2 | 34.8 | 34.5 | 43.5 | 42.0 | guide |  |
| 111 | Cadaverous Leggings (14638) | 35.8 |  |  | 1.0 | 36.8 | 33.3 | 37.0 | 37.2 | 33.7 | 38.2 | 37.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 124 | Defias Enforcer's Legguards (276746) | 24.9 |  |  |  | 24.9 | 35.9 | 27.2 | 27.2 | 27.4 | 29.7 | 29.1 | unvalued: set not in the sim |  |
| 166 | Stormshroud Pants (15057) | 24.5 |  |  | 1.0 | 25.5 | 23.2 | 25.7 | 25.2 | 30.1 | 28.9 | 28.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 174 | Wildheart Kilt (16719) | 24.6 |  |  | 3.1 | 27.7 | 26.3 | 27.9 | 27.4 | 25.5 | 26.7 | 27.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Magister's Leggings (16687) | 13.8 |  |  | 1.5 | 15.3 | 26.8 | 16.1 | 15.3 | 15.2 | 15.6 | 16.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Kilt of Elements (16668) | 21.9 |  |  | 1.5 | 23.4 | 23.1 | 23.9 | 23.0 | 20.3 | 21.1 | 23.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 209 | Dreadmist Leggings (16699) | 15.8 |  |  | 1.5 | 17.4 | 16.1 | 17.4 | 17.3 | 15.7 | 16.1 | 15.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 222 | Devout Skirt (16694) | 13.4 |  |  | 1.5 | 15.0 | 13.9 | 15.0 | 14.9 | 13.6 | 13.9 | 13.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | The Postmaster's Trousers (13389) | 13.4 |  |  | 0.0 | 13.5 | 12.4 | 13.5 | 13.4 | 12.1 | 12.4 | 12.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |

## feet (47 of 1791 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sabatons of Glory (280906) | 79.5 |  |  | 6.0 | 85.5 | 66.5 | 87.1 | 83.6 | 68.0 | 72.0 | 79.4 | top, current: Battleplate of Glory: 3 piece bonus not modelled |  |
| 2 | Sabatons of Glory (273951) | 68.2 |  |  | 6.0 | 74.2 | 57.9 | 75.6 | 72.4 | 59.2 | 62.5 | 68.9 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 3 | Earthshaker Sabatons (278961) | 73.9 |  |  |  | 73.9 | 51.4 | 74.8 | 67.2 | 53.6 | 54.2 | 64.5 | top |  |
| 4 | Monolith Sabatons (278439) | 60.2 |  |  |  | 60.2 | 70.6 | 62.5 | 61.9 | 53.8 | 59.9 | 64.3 | top |  |
| 5 | Greaves of Glory (280900) | 58.9 |  |  | 6.2 | 65.0 | 63.5 | 65.8 | 62.9 | 62.9 | 61.5 | 66.0 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 6 | Battleboots of Heroism (226857) | 49.9 |  |  | 3.1 | 53.0 | 65.0 | 54.4 | 52.1 | 49.6 | 52.1 | 56.1 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Sabatons of Heroism (226871) | 54.0 |  |  | 3.1 | 57.1 | 63.3 | 58.5 | 57.1 | 52.2 | 55.1 | 58.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Rootbreaker Boots (278214) | 59.4 |  |  |  | 59.4 | 55.0 | 60.8 | 60.4 | 54.7 | 57.7 | 59.4 | top |  |
| 9 | Greaves of Glory (273947) | 50.3 |  |  | 6.2 | 56.5 | 55.3 | 57.2 | 54.6 | 55.2 | 53.5 | 57.5 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 10 | Ashleaf Treads (278409) | 45.2 |  |  |  | 45.2 | 56.2 | 47.1 | 47.1 | 41.7 | 45.9 | 47.3 | top |  |
| 11 | Boots of Emerald Lightning (278444) | 45.1 |  |  |  | 45.1 | 56.1 | 47.8 | 47.8 | 43.8 | 46.8 | 45.6 | top |  |
| 12 | Grimy Metal Boots (18521) | 48.9 |  |  |  | 48.9 | 45.5 | 49.4 | 49.7 | 44.0 | 52.0 | 54.5 | top, guide |  |
| 13 | Defiler's Plate Greaves (20208) | 50.1 |  |  | 3.0 | 53.2 | 49.4 | 54.4 | 54.0 | 49.1 | 52.0 | 53.2 | top |  |
| 14 | Pulsewalker Boots (278919) | 51.0 |  |  |  | 51.0 | 44.9 | 52.9 | 53.0 | 51.1 | 50.4 | 47.9 | top |  |
| 15 | Boots of Valor (16734) | 48.6 |  |  | 3.5 | 52.1 | 48.3 | 53.0 | 52.5 | 47.2 | 49.8 | 51.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Ribsteel Footguards (13259) | 51.3 |  |  |  | 51.3 | 47.4 | 52.4 | 51.9 | 46.8 | 49.4 | 50.2 | top, guide |  |
| 17 | Stillwater Striders (278930) | 48.6 |  |  |  | 48.6 | 41.9 | 50.5 | 51.3 | 49.5 | 48.7 | 44.7 | top |  |
| 18 | Shalehusk Boots (11787) | 44.9 |  |  |  | 44.9 | 40.0 | 45.2 | 46.8 | 39.9 | 49.8 | 50.1 | top |  |
| 19 | Drudge Boots (21532) | 47.8 |  |  |  | 47.8 | 42.3 | 49.0 | 50.0 | 45.0 | 46.9 | 45.6 | top |  |
| 20 | Depleted Thorium Sabatons (279263) | 49.3 |  |  |  | 49.3 | 47.3 | 49.8 | 48.3 | 44.2 | 46.2 | 49.3 | top |  |
| 21 | Dreadbound Sabatons (278974) | 48.0 |  |  |  | 48.0 | 43.8 | 49.2 | 48.9 | 41.5 | 44.7 | 47.5 | top |  |
| 22 | Deathbone Sabatons (14621) | 42.0 |  |  | 4.9 | 47.0 | 41.9 | 48.3 | 48.9 | 40.7 | 44.6 | 46.7 | top |  |
| 23 | Boots of Hidden Tracks (278503) | 44.5 |  |  |  | 44.5 | 37.0 | 46.5 | 48.6 | 42.5 | 45.7 | 41.2 | top |  |
| 24 | Furbolg Berserker's Boots (287033) | 47.7 |  |  |  | 47.7 | 31.6 | 48.5 | 42.4 | 33.0 | 33.8 | 42.7 | top, guide |  |
| 25 | Foreststalker Treads (278480) | 46.5 |  |  |  | 46.5 | 40.5 | 48.1 | 48.5 | 47.1 | 45.9 | 42.6 | top |  |
| 26 | Sapphiron's Scale Boots (13070) | 47.2 |  |  |  | 47.2 | 44.0 | 48.3 | 47.7 | 43.3 | 45.9 | 47.2 | top, guide |  |
| 27 | Defiler's Lamellar Greaves (20181) | 46.9 |  |  |  | 46.9 | 43.5 | 48.2 | 47.7 | 43.2 | 46.0 | 47.4 | top |  |
| 28 | Direclaw Greaves (278459) | 44.9 |  |  |  | 44.9 | 44.8 | 45.7 | 42.6 | 44.0 | 42.8 | 47.9 | top |  |
| 29 | Summitrider Footpads (278274) | 22.4 |  |  |  | 22.4 | 47.3 | 24.1 | 22.3 | 22.8 | 23.6 | 25.2 | top |  |
| 33 | Bloodmail Boots (14616) | 32.5 |  |  | 2.5 | 35.0 | 46.3 | 36.6 | 35.7 | 33.9 | 36.0 | 37.1 | top |  |
| 34 | Savage Gladiator Greaves (11731) | 40.1 |  |  | 3.6 | 43.7 | 39.3 | 44.9 | 45.5 | 41.1 | 43.6 | 42.5 | set partner |  |
| 38 | Defiler's Chain Greaves (20154) | 39.3 |  |  | 3.0 | 42.3 | 37.7 | 43.5 | 44.1 | 39.4 | 41.5 | 39.9 | set partner |  |
| 40 | Beaststalker's Boots (16675) | 38.3 |  |  | 3.1 | 41.4 | 36.1 | 43.0 | 44.1 | 39.1 | 41.6 | 39.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Lightforge Boots (16725) | 41.2 |  |  | 1.5 | 42.7 | 41.0 | 43.2 | 41.9 | 38.4 | 40.1 | 42.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Windreaver Greaves (13967) | 31.0 |  |  |  | 31.0 | 40.6 | 33.3 | 33.4 | 30.7 | 33.1 | 32.2 | guide |  |
| 51 | Defiler's Leather Boots (20186) | 36.0 |  |  | 3.0 | 39.0 | 34.9 | 40.0 | 40.4 | 36.4 | 38.4 | 36.8 | set partner |  |
| 55 | Imperial Plate Boots (12426) | 35.4 |  |  | 3.8 | 39.2 | 38.0 | 39.7 | 38.4 | 35.6 | 37.3 | 39.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 67 | Shadowcraft Boots (16711) | 32.1 |  |  | 3.1 | 35.2 | 34.1 | 36.9 | 38.1 | 34.1 | 36.5 | 33.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Cadaverous Walkers (14641) | 28.7 |  |  | 1.0 | 29.7 | 27.7 | 29.9 | 29.4 | 26.9 | 28.0 | 28.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 160 | Defias Enforcer's Prowlers (287021) | 23.6 |  |  |  | 23.6 | 21.9 | 23.8 | 23.3 | 21.5 | 22.5 | 22.4 | unvalued: set not in the sim |  |
| 169 | Boots of Elements (16670) | 20.3 |  |  | 1.5 | 21.8 | 19.9 | 22.6 | 22.6 | 20.2 | 21.4 | 21.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Dreadmist Sandals (16704) | 16.5 |  |  | 1.5 | 18.0 | 16.6 | 18.1 | 18.0 | 16.4 | 16.8 | 16.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Wildheart Boots (16715) | 13.8 |  |  | 3.1 | 16.9 | 16.0 | 17.0 | 16.7 | 15.4 | 15.7 | 16.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 215 | The Postmaster's Treads (13391) | 14.2 |  |  | 0.0 | 14.3 | 13.1 | 14.3 | 14.2 | 12.8 | 13.2 | 12.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 225 | Devout Sandals (16691) | 10.1 |  |  | 1.5 | 11.6 | 10.9 | 11.7 | 11.6 | 10.6 | 10.8 | 10.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 230 | Stormcloth Boots (10039) | 10.3 |  |  |  | 10.3 | 9.4 | 10.3 | 10.2 | 9.2 | 9.5 | 9.3 | unvalued: set not in the sim |  |
| 232 | Magister's Boots (16682) | 8.5 |  |  | 1.5 | 10.1 | 9.4 | 10.1 | 10.0 | 9.1 | 9.4 | 9.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (43 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Basaltus' Seal (278269) | 43.1 |  |  |  | 43.1 | 40.7 | 43.5 | 45.2 | 41.2 | 45.0 | 46.9 | top, current |  |
| 2 | The Uncertain Circle (278945) | 43.8 |  |  |  | 43.8 | 24.2 | 45.3 | 42.8 | 32.2 | 33.4 | 34.1 | top |  |
| 3 | Warden's Signet of Vigilance (275984) | 41.9 |  |  |  | 41.9 | 21.1 | 42.9 | 39.8 | 26.7 | 28.4 | 32.4 | top, guide |  |
| 4 | Watcher's Signet of Vigilance (275980) | 39.5 |  |  |  | 39.5 | 19.0 | 40.5 | 37.4 | 24.5 | 26.2 | 30.3 | top |  |
| 5 | Band of Fallen Ambition (280212) | 21.1 |  |  |  | 21.1 | 40.2 | 23.3 | 23.0 | 23.1 | 25.6 | 25.5 | top |  |
| 6 | Ring of Root and Star (278506) | 39.5 |  |  |  | 39.5 | 19.0 | 40.1 | 35.8 | 24.3 | 25.1 | 30.3 | top |  |
| 7 | Gloomrunner's Ring (278426) | 22.7 |  |  |  | 22.7 | 39.7 | 24.8 | 24.8 | 23.8 | 25.5 | 23.9 | top, current |  |
| 8 | Band of the Better Half (284716) | 38.2 |  |  |  | 38.2 | 18.1 | 38.6 | 32.8 | 23.1 | 23.2 | 29.8 | top |  |
| 9 | Tracker's Signet of Vigilance (275975) | 36.8 |  |  |  | 36.8 | 16.9 | 37.7 | 34.4 | 22.2 | 23.6 | 27.8 | top |  |
| 10 | Initiate's Signet of Vigilance (275971) | 32.5 |  |  |  | 32.5 | 13.3 | 33.3 | 29.8 | 18.5 | 19.4 | 23.9 | top |  |
| 11 | Nordrassil's Ward (279518) | 31.2 |  |  |  | 31.2 | 26.3 | 32.0 | 33.2 | 27.2 | 30.5 | 30.4 | top |  |
| 12 | Warden's Signet of Ferocity (275981) | 19.3 |  |  |  | 19.3 | 31.5 | 20.2 | 19.2 | 19.2 | 20.3 | 20.4 | top |  |
| 13 | Cutthroat's Signet (272408) | 19.4 |  |  |  | 19.4 | 29.7 | 21.1 | 21.6 | 20.2 | 21.8 | 19.9 | top, guide |  |
| 14 | Ring of Last Light (278311) | 19.3 |  |  |  | 19.3 | 29.6 | 20.2 | 18.4 | 22.6 | 19.9 | 20.9 | top |  |
| 15 | Don Julio's Band (19325) | 16.3 |  |  |  | 16.3 | 29.4 | 17.3 | 15.4 | 19.8 | 16.8 | 17.3 | top, guide |  |
| 16 | Watcher's Signet of Ferocity (275976) | 16.7 |  |  |  | 16.7 | 29.2 | 17.6 | 16.6 | 16.8 | 17.8 | 18.0 | top |  |
| 17 | Tracker's Signet of Ferocity (275972) | 13.9 |  |  |  | 13.9 | 26.6 | 14.8 | 13.9 | 14.3 | 15.1 | 15.3 | top |  |
| 18 | Myrmidon's Signet (2246) | 25.3 |  |  |  | 25.3 | 22.2 | 25.8 | 26.3 | 23.9 | 25.4 | 24.1 | top, guide |  |
| 19 | Initiate's Signet of Ferocity (275968) | 12.3 |  |  |  | 12.3 | 25.2 | 13.2 | 12.3 | 12.8 | 13.5 | 13.8 | top |  |
| 20 | Drakeclaw Band of Eluding (10795, suffix 1769) | 18.8 |  |  |  | 18.8 | 12.9 | 19.5 | 23.0 | 17.2 | 25.0 | 21.9 | top |  |
| 20 | Drakeclaw Band of the Monkey (10795, suffix 609) | 20.7 |  |  |  | 20.7 | 16.1 | 21.6 | 23.3 | 19.0 | 21.2 | 19.0 | top |  |
| 21 | Signet of Darkhallow (278981) | 8.2 |  |  |  | 8.2 | 24.6 | 9.4 | 8.6 | 8.5 | 8.9 | 10.0 | top |  |
| 22 | Band of the Bound Wyrm (278395) | 6.9 |  |  |  | 6.9 | 24.3 | 7.9 | 7.0 | 8.1 | 8.5 | 9.1 | top |  |
| 23 | Ring of Awareness (272409) | 21.9 |  |  |  | 21.9 | 17.3 | 22.7 | 24.3 | 18.7 | 22.0 | 21.8 | top |  |
| 24 | Legionnaire's Band (19510) | 22.2 |  |  |  | 22.2 | 19.0 | 22.9 | 23.8 | 21.4 | 23.3 | 21.7 | top |  |
| 25 | Venomvessel Ring (280015) | 9.2 |  |  |  | 9.2 | 23.6 | 10.1 | 9.3 | 9.9 | 10.3 | 10.7 | top, guide |  |
| 26 | Ring of Violet Diamonds (278921) | 23.2 |  |  |  | 23.2 | 7.2 | 23.5 | 18.7 | 11.3 | 11.0 | 16.7 | top |  |
| 27 | Ezra's Seal of Authenticity (276396) | 20.9 |  |  |  | 20.9 | 17.2 | 21.1 | 22.6 | 18.8 | 23.4 | 22.4 | top, guide |  |
| 28 | Innervating Band (18701) | 20.8 |  |  |  | 20.8 | 16.8 | 21.7 | 23.0 | 20.1 | 21.6 | 18.7 | top |  |
| 29 | Band of the Steadfast Hero (22331) | 20.8 |  |  |  | 20.8 | 16.8 | 21.4 | 22.7 | 18.0 | 20.7 | 20.3 | top |  |
| 30 | Blackstone Ring (17713) | 9.1 |  |  |  | 9.1 | 22.3 | 10.0 | 9.1 | 9.9 | 10.5 | 11.1 | top, guide |  |
| 31 | Tarnished Elven Ring (18500) | 9.1 |  |  |  | 9.1 | 21.9 | 10.5 | 10.9 | 11.3 | 11.9 | 10.8 | top |  |
| 32 | Nighthunt Signet (278547) | 20.5 |  |  |  | 20.5 | 17.6 | 21.1 | 21.8 | 19.6 | 21.2 | 19.7 | top |  |
| 33 | Magma Forged Band (22255) | 19.9 |  |  |  | 19.9 | 16.6 | 20.7 | 21.6 | 19.2 | 20.9 | 18.9 | top |  |
| 34 | Prismatic Band of Eluding (12017, suffix 1772) | 15.3 |  |  |  | 15.3 | 10.7 | 15.7 | 18.5 | 14.7 | 21.4 | 18.2 | top |  |
| 35 | Sawyer Family Seal (276333) | 19.4 |  |  |  | 19.4 | 19.5 | 19.3 | 19.7 | 19.3 | 20.2 | 21.1 | top |  |
| 36 | Band of Flesh (13373) | 20.4 |  |  |  | 20.4 | 18.4 | 20.7 | 20.9 | 18.9 | 19.9 | 19.2 | guide |  |
| 40 | Rune Band of Wizardry (22339) | 5.7 |  |  |  | 5.7 | 19.8 | 6.5 | 6.0 | 7.2 | 7.1 | 7.4 | top, guide |  |
| 57 | Band of the Ogre King (18522) | 17.2 |  |  |  | 17.2 | 15.9 | 17.3 | 17.2 | 16.1 | 17.1 | 17.3 | guide |  |
| 58 | Painweaver Band (13098) | 14.7 |  |  |  | 14.7 | 14.0 | 14.9 | 13.8 | 17.0 | 13.7 | 13.4 | guide |  |
| 74 | Signet of the Soulless Rider (284102) | 7.0 |  |  | 1.4 | 8.4 | 15.3 | 8.9 | 8.3 | 9.0 | 9.9 | 11.1 | set partner |  |
| 138 | The Postmaster's Seal (13392) | 4.8 |  |  | 0.0 | 4.8 | 4.3 | 4.8 | 4.9 | 4.4 | 4.5 | 4.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 157 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (66 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Royal Seal of Eldre'Thalas (18466) | 27.8 |  |  |  | 27.8 | 29.7 | 27.6 | 28.4 | 28.9 | 29.8 | 33.4 | top, current |  |
| 2 | Adaptive Combat Assistant (272437) | 19.6 | 8.0 |  |  | 27.6 | 10.1 | 27.9 | 22.8 | 14.7 | 13.6 | 19.2 | top, guide |  |
| 3 | Darkmoon Card: Heroism (19287) | 0.0 | 25.2 |  |  | 25.2 | 25.2 | 25.2 | 25.2 | 25.2 | 25.2 | 25.2 | top, current |  |
| 4 | Frostwolf Insignia Rank 6 (17909) | 14.3 |  |  |  | 14.3 | 9.0 | 14.0 | 18.1 | 13.2 | 25.0 | 21.6 | top, unvalued: unmodelled use |  |
| 5 | Onyxia Blood Talisman (18406) | 17.9 |  |  |  | 17.9 | 14.5 | 18.6 | 21.4 | 16.1 | 23.1 | 22.7 | top |  |
| 6 | Seed of Eternity (278208) | 19.1 |  |  |  | 19.1 | 14.1 | 19.9 | 21.8 | 15.8 | 18.9 | 18.2 | top |  |
| 7 | Right Tusk of Umbrinoth (280573) | 19.6 |  |  |  | 19.6 | 2.2 | 19.9 | 14.8 | 6.7 | 5.7 | 11.3 | top |  |
| 8 | The Hanging Thread (278939) | 16.4 |  |  |  | 16.4 | 18.2 | 16.5 | 16.3 | 14.8 | 16.7 | 16.5 | top |  |
| 9 | Defender's Grip Stabilizer (272440) | 14.4 |  |  |  | 14.4 | 9.1 | 15.5 | 17.9 | 11.1 | 14.9 | 14.6 | top, guide |  |
| 10 | Prism of Duality (278304) | 0.5 | -0.7 |  |  | -0.2 | 16.5 | 0.8 | -0.2 | 1.5 | 1.7 | 2.6 | top |  |
| 11 | Left Tusk of Umbrinoth (278990) | 0.4 |  |  |  | 0.4 | 15.7 | 1.3 | 0.5 | 2.0 | 2.1 | 3.0 | top |  |
| 12 | Smolderweb's Eye (13213) | 0.9 |  |  |  | 0.9 | 14.9 | 1.7 | 1.0 | 2.3 | 2.2 | 3.2 | top, guide |  |
| 13 | Rune of the Guard Captain (19120) | 3.0 |  |  |  | 3.0 | 12.6 | 3.6 | 3.0 | 3.9 | 4.3 | 4.8 | top, guide |  |
| 14 | Smotts' Compass (4130) | 7.2 |  |  |  | 7.2 | 4.5 | 7.0 | 9.1 | 6.6 | 12.5 | 10.8 | top, guide |  |
| 15 | Mark of Tyranny (13966) | 7.2 |  |  |  | 7.2 | 4.5 | 7.0 | 9.1 | 6.6 | 12.5 | 10.8 | top, guide |  |
| 16 | Frostwolf Insignia Rank 3 (17906) | 7.2 |  |  |  | 7.2 | 4.5 | 7.0 | 9.1 | 6.6 | 12.5 | 10.8 | top, unvalued: unmodelled use |  |
| 17 | Frostwolf Insignia Rank 4 (17907) | 7.2 |  |  |  | 7.2 | 4.5 | 7.0 | 9.1 | 6.6 | 12.5 | 10.8 | top, unvalued: unmodelled use |  |
| 18 | Frostwolf Insignia Rank 5 (17908) | 7.2 |  |  |  | 7.2 | 4.5 | 7.0 | 9.1 | 6.6 | 12.5 | 10.8 | top, unvalued: unmodelled use |  |
| 19 | Arena Grand Master (19024) | 7.2 |  |  |  | 7.2 | 4.5 | 7.0 | 9.1 | 6.6 | 12.5 | 10.8 | top, guide: unmodelled use |  |
| 20 | Darkmoon Card: Maelstrom (19289) | 0.0 | 11.3 |  |  | 11.3 | 11.3 | 11.3 | 11.3 | 11.3 | 11.3 | 11.3 | top, guide |  |
| 21 | The Lion Horn of Stormwind (14557) | 8.9 |  |  |  | 8.9 | 5.6 | 9.5 | 11.0 | 6.8 | 9.2 | 9.0 | top, guide |  |
| 22 | Shen'dralar Relic (277559) | 8.6 |  |  |  | 8.6 | 10.6 | 8.6 | 8.8 | 9.1 | 9.1 | 9.3 | top |  |
| 23 | Heart of Wyrmthalak (22321) | -0.4 | 8.1 |  |  | 7.7 | 8.8 | 7.7 | 7.4 | 9.4 | 9.4 | 10.2 | top, guide |  |
| 24 | Defiler's Talisman (20072) | 9.6 |  |  |  | 9.6 | 8.6 | 9.6 | 9.7 | 8.7 | 8.9 | 8.3 | top, unvalued: unmodelled use |  |
| 25 | Relentless Raider's Seal (272060) | 8.8 |  |  |  | 8.8 | 9.5 | 8.8 | 8.9 | 8.7 | 8.8 | 8.7 | top |  |
| 26 | Scalding Flamehoof (280074) | 8.8 |  |  |  | 8.8 | 7.5 | 9.0 | 9.3 | 8.4 | 9.1 | 8.4 | top, guide |  |
| 27 | Inverted Stopwatch (278975) | 8.5 |  |  |  | 8.5 | 2.0 | 8.6 | 4.4 | 6.2 | 7.7 | 8.7 | top |  |
| 28 | Demon's Blood (10779) | 6.9 |  |  |  | 6.9 | 8.3 | 7.3 | 8.0 | 5.3 | 7.6 | 7.8 | top |  |
| 30 | Blackhand's Breadth (13965) | 5.2 |  |  |  | 5.2 | 5.3 | 5.3 | 4.2 | 8.2 | 4.5 | 4.7 | top, guide |  |
| 31 | Defiler's Talisman (21115) | 8.0 |  |  |  | 8.0 | 7.1 | 8.0 | 8.1 | 7.2 | 7.4 | 6.9 | top, unvalued: unmodelled use |  |
| 32 | Darkspear Voodoo Seal (272061) | 8.0 |  |  |  | 8.0 | 7.1 | 8.0 | 8.1 | 7.2 | 7.4 | 6.9 | top |  |
| 33 | Ultra-Flash Shadow Reflector (18639) | 3.3 |  |  |  | 3.3 | 7.3 | 3.3 | 3.4 | 2.5 | 4.0 | 4.4 | unvalued: unmodelled use |  |
| 34 | Parachute-Priest Pager (274761) | 3.3 |  |  |  | 3.3 | 7.3 | 3.3 | 3.4 | 2.5 | 4.0 | 4.4 | top |  |
| 36 | Guardian Talisman (1490) | 7.2 |  |  |  | 7.2 | 6.4 | 7.2 | 7.3 | 6.5 | 6.7 | 6.2 | top |  |
| 37 | Cannonball Runner (13382) | 0.2 |  |  |  | 0.2 | 7.2 | 0.6 | 0.2 | 0.9 | 1.0 | 1.4 | guide |  |
| 38 | Behemoth Bones (280065) | 6.7 |  |  |  | 6.7 | 6.3 | 6.8 | 6.5 | 6.4 | 7.0 | 7.0 | guide |  |
| 39 | Hand of Justice (11815) | 2.4 | 4.3 |  |  | 6.7 | 6.6 | 6.7 | 6.6 | 6.6 | 6.8 | 6.8 | guide |  |
| 41 | Force of Will (11810) | 4.4 | 0.8 |  |  | 5.2 | 3.6 | 5.5 | 6.3 | 4.2 | 5.4 | 5.3 | guide |  |
| 42 | Counterattack Lodestone (18537) | 5.9 |  |  |  | 5.9 | 5.6 | 6.0 | 5.7 | 5.6 | 6.2 | 6.2 | guide |  |
| 46 | Glimmering Mithril Insignia (10418) | 5.1 |  |  |  | 5.1 | 5.1 | 5.2 | 4.9 | 4.4 | 4.6 | 5.2 | unvalued: unmodelled use |  |
| 51 | Hyper-Radiant Flame Reflector (18638) | -0.6 |  |  |  | -0.6 | 0.9 | -0.6 | -1.1 | 1.7 | 1.7 | 2.8 | unvalued: unmodelled use |  |
| 63 | Heart of Noxxion (17744) | 1.3 |  |  |  | 1.3 | 1.3 | 1.3 | 1.3 | 1.3 | 0.7 | 1.1 | unvalued: unmodelled use |  |
| 66 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 113 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (47 of 763 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Secare'alas, Edge of Shattering Skies (278461) | 6.9 | 11.7 |  |  | 18.6 | 36.0 | 19.6 | 18.6 | 19.8 | 20.1 | 20.8 | top, current | yes |
| 2 | Yjn'raathma, Sword of the Still Wind (278224) | 11.6 | 6.3 | -15.1 |  | 2.8 | 16.1 | 4.1 | 3.9 | 3.9 | 4.8 | 4.2 | top |  |
| 3 | Greenhammer (279261) | 17.2 |  | -23.1 |  | -5.9 | 5.3 | -4.6 | -4.6 | -5.4 | -4.3 | -5.4 | top, guide |  |
| 4 | Ironwood Blade (279259) | 13.9 |  | -23.6 |  | -9.7 | 3.1 | -8.9 | -9.7 | -9.3 | -8.5 | -7.8 | top, guide |  |
| 5 | Deceit (228162) | 14.3 |  | -20.5 |  | -6.2 | -9.6 | -6.3 | -4.2 | -7.4 | -1.4 | -3.5 | top |  |
| 6 | Amalgamation Splitter (280207) | 19.9 | 11.9 | -37.4 |  | -5.6 | -9.4 | -4.7 | -3.5 | -6.3 | -4.9 | -7.6 | top |  |
| 7 | Edge of Obsession (278670) | 17.5 |  | -24.1 |  | -6.6 | -10.1 | -5.7 | -4.5 | -7.1 | -5.7 | -8.3 | top |  |
| 8 | Shadowblade (2163) | 4.9 | 6.7 | -30.7 |  | -19.1 | -6.3 | -18.0 | -18.4 | -17.7 | -17.1 | -17.1 | top |  |
| 9 | Alcor's Sunrazor (14555) | -0.3 | 6.8 | -17.6 |  | -11.2 | -10.3 | -11.2 | -11.4 | -9.9 | -9.9 | -9.3 | top |  |
| 10 | Quel'Serrar (18348) | 10.4 | 19.6 | -42.1 |  | -12.1 | -13.2 | -12.1 | -12.0 | -13.1 | -12.9 | -13.5 | top, guide |  |
| 11 | Iceblade Hacker (13952) | 0.0 | 82.7 | -95.7 |  | -13.0 | -13.0 | -13.0 | -13.0 | -13.0 | -13.0 | -13.0 | top, guide |  |
| 12 | Beastbreaker (278222) | 9.1 |  | -23.7 |  | -14.6 | -15.4 | -14.5 | -14.6 | -15.3 | -14.8 | -15.1 | top |  |
| 13 | Stormwraith's Talon (278220) | 36.5 |  | -52.9 |  | -16.5 | -36.1 | -15.7 | -20.8 | -28.7 | -30.9 | -26.7 | top |  |
| 14 | Sacred Glade Talwar (278447) | 17.0 |  | -36.3 |  | -19.3 | -21.7 | -18.6 | -18.0 | -19.8 | -18.3 | -19.4 | top |  |
| 15 | Flurry Axe (871) | 0.0 | 36.1 | -54.6 |  | -18.5 | -18.5 | -18.5 | -18.5 | -18.5 | -18.5 | -18.5 | top |  |
| 16 | Pip's Skinner (12709) | 3.9 |  | -26.8 |  | -22.9 | -23.1 | -22.8 | -23.0 | -23.1 | -22.7 | -22.7 | top |  |
| 17 | Dream's Divide (279513) | 9.2 |  | -44.9 |  | -35.8 | -22.8 | -35.0 | -35.7 | -35.2 | -34.8 | -34.6 | top |  |
| 18 | Heartseeker (12783) | 8.8 |  | -34.7 |  | -25.9 | -26.6 | -25.5 | -26.3 | -22.9 | -26.2 | -26.7 | top |  |
| 19 | Serathil (13015) | 9.4 |  | -33.7 |  | -24.3 | -24.4 | -24.2 | -24.6 | -25.1 | -24.4 | -23.2 | top |  |
| 20 | Tooth of Eranikus (10837) | 3.3 |  | -40.8 |  | -37.5 | -23.6 | -36.7 | -37.5 | -36.2 | -35.7 | -34.5 | top |  |
| 21 | Well Balanced Axe (18347) | 17.1 |  | -42.5 |  | -25.3 | -28.5 | -24.6 | -23.7 | -26.0 | -24.9 | -27.1 | top |  |
| 22 | Dark Whisper Blade (20720) | 4.8 |  | -29.1 |  | -24.3 | -24.8 | -24.3 | -24.3 | -24.8 | -24.7 | -25.0 | top |  |
| 23 | Tooth of the Matriarch (280021) | 12.4 |  | -38.9 |  | -26.5 | -28.5 | -25.8 | -25.5 | -25.0 | -26.3 | -27.6 | top |  |
| 24 | Felstriker (12590) | 0.0 | 11.5 | -37.2 |  | -25.6 | -25.6 | -25.6 | -25.6 | -25.6 | -25.6 | -25.6 | top, guide |  |
| 25 | Riftbite (278665) | 0.0 |  | -26.2 |  | -26.2 | -26.2 | -26.2 | -26.2 | -26.2 | -26.2 | -26.2 | top |  |
| 26 | Bonescraper (13368) | 5.9 |  | -32.4 |  | -26.5 | -26.9 | -26.4 | -26.7 | -26.8 | -26.2 | -26.2 | top |  |
| 30 | Eskhandar's Right Claw (18203) | 0.0 | 6.1 | -35.9 | 2.1 | -27.7 | -27.7 | -27.7 | -27.7 | -27.7 | -27.7 | -27.7 | set partner |  |
| 33 | Scaleguard Scimitar (280022) | 19.6 |  | -49.9 |  | -30.3 | -30.4 | -30.3 | -30.1 | -30.6 | -29.5 | -28.7 | guide |  |
| 37 | Mirah's Song (15806) | 12.5 |  | -44.3 |  | -31.7 | -33.8 | -31.1 | -30.5 | -31.9 | -30.5 | -31.5 | guide |  |
| 39 | Talon of Tor'Rel (280012) | 7.1 |  | -39.2 |  | -32.1 | -32.7 | -32.0 | -32.2 | -32.6 | -32.2 | -32.5 | guide |  |
| 45 | Ironfoe (11684) | 0.0 | 22.8 | -57.0 |  | -34.2 | -34.2 | -34.2 | -34.2 | -34.2 | -34.2 | -34.2 | guide |  |
| 52 | Julie's Dagger (6660) | 0.0 |  | -35.4 |  | -35.4 | -35.4 | -35.4 | -35.4 | -35.4 | -35.4 | -35.4 | unvalued: unmodelled chance on hit |  |
| 65 | Cinderedge Crescent (280029) | 13.3 |  | -52.8 |  | -39.5 | -40.4 | -39.4 | -40.0 | -38.8 | -40.2 | -40.6 | guide |  |
| 68 | Silent Fang (13953) | 0.0 |  | -39.3 |  | -39.3 | -39.3 | -39.3 | -39.3 | -39.3 | -39.3 | -39.3 | unvalued: unmodelled chance on hit |  |
| 78 | Thrash Blade (17705) | 0.0 | 31.2 | -73.6 |  | -42.4 | -42.4 | -42.4 | -42.4 | -42.4 | -42.4 | -42.4 | guide |  |
| 85 | Krol Blade (2244) | 12.6 |  | -58.2 |  | -45.7 | -46.0 | -45.5 | -46.6 | -43.1 | -46.3 | -45.9 | guide |  |
| 108 | Dal'Rend's Sacred Charge (12940) | 7.1 |  | -59.1 |  | -51.9 | -51.8 | -51.8 | -52.9 | -49.0 | -52.4 | -52.0 | guide |  |
| 111 | Blade of Senseless Slaughter (284101) | 13.0 |  | -64.8 | 1.4 | -50.4 | -51.8 | -50.1 | -49.9 | -50.9 | -49.8 | -50.1 | set partner |  |
| 113 | Jang'thraze the Protector (9380) | 0.0 |  | -50.1 |  | -50.1 | -50.1 | -50.1 | -50.1 | -50.1 | -50.1 | -50.1 | unvalued: unmodelled use, chance on hit |  |
| 114 | Jang'thraze the Protector (11086) | 0.0 |  | -50.1 |  | -50.1 | -50.1 | -50.1 | -50.1 | -50.1 | -50.1 | -50.1 | unvalued: unmodelled use, chance on hit |  |
| 119 | Enchanted Azsharite Felbane Dagger (10697) | 3.5 |  | -54.1 |  | -50.5 | -50.7 | -50.5 | -50.6 | -50.7 | -50.3 | -50.3 | unvalued: unmodelled use |  |
| 126 | Fist of Stone (17733) | 8.8 |  | -60.0 |  | -51.2 | -52.1 | -51.2 | -51.1 | -52.0 | -51.8 | -52.4 | unvalued: unmodelled chance on hit |  |
| 143 | Hurd Smasher (13198) | 0.0 |  | -53.8 |  | -53.8 | -53.8 | -53.8 | -53.8 | -53.8 | -53.8 | -53.8 | unvalued: unmodelled chance on hit |  |
| 147 | Fist of the Damned (10804) | 2.2 |  | -57.4 |  | -55.2 | -56.0 | -55.0 | -54.7 | -55.7 | -55.1 | -55.2 | unvalued: unmodelled chance on hit |  |
| 154 | Fist of Stone (17943) | 2.0 |  | -59.1 |  | -57.1 | -57.1 | -57.0 | -57.1 | -57.3 | -57.3 | -57.0 | unvalued: unmodelled chance on hit |  |
| 199 | Demonfork (12621) | 0.0 |  | -66.3 |  | -66.3 | -66.3 | -66.3 | -66.3 | -66.3 | -66.3 | -66.3 | unvalued: unmodelled chance on hit |  |
| 232 | Serenity (12781) | 0.0 |  | -78.9 |  | -78.9 | -78.9 | -78.9 | -78.9 | -78.9 | -78.9 | -78.9 | unvalued: unmodelled chance on hit |  |

## offhand (25 of 1097 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bulwark of Lost Seasons (278216) | 195.0 |  |  |  | 195.0 | 193.4 | 197.8 | 192.8 | 176.4 | 186.1 | 207.3 | top, current |  |
| 2 | Barrow Bastion (278992) | 190.2 |  |  |  | 190.2 | 186.3 | 192.5 | 189.7 | 172.4 | 186.4 | 204.7 | top |  |
| 3 | Crystalline Rampart (278658) | 184.9 |  |  |  | 184.9 | 200.6 | 187.9 | 180.6 | 169.9 | 177.4 | 199.7 | top |  |
| 4 | The Immovable Object (19321) | 184.8 |  |  |  | 184.8 | 187.4 | 186.4 | 181.5 | 171.1 | 178.8 | 199.7 | top, guide |  |
| 5 | Evergreen Shield (279262) | 181.3 |  |  |  | 181.3 | 182.6 | 183.4 | 176.3 | 168.5 | 171.7 | 191.6 | top, guide |  |
| 6 | Intricately Runed Shield (18696) | 167.9 |  |  |  | 167.9 | 170.8 | 169.4 | 164.8 | 155.6 | 162.7 | 182.4 | top, guide |  |
| 7 | Barrier Shield (18499) | 166.8 |  |  |  | 166.8 | 166.0 | 168.4 | 162.7 | 148.4 | 158.8 | 176.9 | top, guide |  |
| 8 | Petrified Bark Shield (18352) | 161.0 |  |  |  | 161.0 | 164.6 | 162.4 | 157.9 | 149.5 | 155.9 | 176.1 | top |  |
| 9 | Draconian Deflector (12602) | 160.3 |  |  |  | 160.3 | 158.6 | 162.9 | 159.2 | 145.6 | 154.5 | 172.4 | top, guide |  |
| 10 | Avalanchion's Stony Hide (18673) | 160.5 |  |  |  | 160.5 | 162.1 | 162.1 | 157.4 | 147.7 | 154.2 | 171.8 | top, guide |  |
| 11 | Bloodfur Bulwark (280063) | 163.7 |  |  |  | 163.7 | 161.5 | 165.3 | 159.7 | 144.6 | 154.6 | 170.9 | top, guide |  |
| 12 | Raptorscale Bulwark (280014) | 156.7 |  |  |  | 156.7 | 157.5 | 158.5 | 154.3 | 142.1 | 150.9 | 169.0 | top |  |
| 13 | Skullflame Shield (1168) | 150.4 | 3.0 |  |  | 153.4 | 158.6 | 155.3 | 149.4 | 140.9 | 147.7 | 167.3 | top |  |
| 14 | Darrowshire Strongguard (14002) | 156.9 |  |  |  | 156.9 | 156.5 | 159.0 | 154.7 | 142.3 | 149.3 | 167.2 | top |  |
| 15 | Dreadguard's Protector (18756) | 154.1 |  |  |  | 154.1 | 155.8 | 155.9 | 150.5 | 141.0 | 147.9 | 166.5 | top, guide |  |
| 16 | Fatebound Buckler (279831) | 151.8 |  |  |  | 151.8 | 152.6 | 153.6 | 149.6 | 140.3 | 147.1 | 163.3 | top |  |
| 17 | Sacred Protector (16998) | 153.4 |  |  |  | 153.4 | 154.3 | 155.1 | 149.9 | 139.7 | 145.7 | 162.8 | top |  |
| 18 | Antique Bulwark (281637) | 151.6 |  |  |  | 151.6 | 149.3 | 153.9 | 150.5 | 136.8 | 144.7 | 160.5 | top |  |
| 19 | Triumphant Shield of the Monkey (15687, suffix 614) | 151.9 |  |  |  | 151.9 | 150.7 | 154.1 | 150.3 | 139.4 | 146.1 | 160.4 | top |  |
| 20 | Observer's Shield (18485) | 144.9 |  |  |  | 144.9 | 160.4 | 147.4 | 141.5 | 133.4 | 139.3 | 157.2 | top, guide |  |
| 21 | Husk of Nerub'enkan (13529) | 150.7 |  |  |  | 150.7 | 151.2 | 152.6 | 147.9 | 137.1 | 142.8 | 160.2 | top |  |
| 22 | Argent Defender (13243) | 150.2 |  |  |  | 150.2 | 151.5 | 151.9 | 146.7 | 136.8 | 142.8 | 160.0 | top |  |
| 25 | Hyperion Shield of the Monkey (10367, suffix 612) | 151.1 |  |  |  | 151.1 | 150.0 | 153.3 | 149.5 | 138.7 | 145.3 | 159.7 | top |  |
| 26 | Exalted Shield of the Monkey (14982, suffix 612) | 151.1 |  |  |  | 151.1 | 150.0 | 153.3 | 149.5 | 138.7 | 145.3 | 159.7 | top |  |
| 49 | Blackskull Shield (1169) | 143.9 |  |  |  | 143.9 | 129.3 | 145.8 | 136.4 | 120.4 | 124.5 | 144.7 | guide |  |

## ranged (29 of 334 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 8.0 |  |  |  | 8.0 | 22.6 | 8.9 | 8.0 | 8.9 | 9.5 | 10.1 | top, current | yes |
| 2 | Wraithfang Knives (278260) | 8.0 |  |  |  | 8.0 | 22.6 | 8.9 | 8.0 | 8.9 | 9.4 | 10.0 | top |  |
| 3 | Satyr's Bow (18323) | 1.2 |  |  |  | 1.2 | 15.1 | 2.0 | 1.2 | 2.5 | 2.8 | 3.6 | top, guide |  |
| 4 | Blackcrow (12651) | 3.1 |  |  |  | 3.1 | 15.0 | 4.0 | 3.5 | 4.3 | 4.7 | 5.0 | top, guide |  |
| 5 | Eaglehorn Long Bow (13023) | 12.2 |  |  |  | 12.2 | 9.8 | 12.9 | 13.7 | 11.9 | 12.9 | 11.1 | top |  |
| 6 | Deep Jungle Rifle (280020) | 6.9 |  |  |  | 6.9 | 13.3 | 7.4 | 6.9 | 7.1 | 7.6 | 7.7 | top, guide |  |
| 7 | Heartseeking Crossbow (13040) | 11.3 |  |  |  | 11.3 | 9.1 | 11.9 | 12.7 | 11.0 | 11.9 | 10.2 | top |  |
| 8 | Carapace Spine Crossbow (18738) | 11.7 |  |  |  | 11.7 | 9.9 | 12.0 | 12.5 | 11.0 | 11.6 | 10.4 | top |  |
| 9 | Outrider's Bow (19558) | 11.6 |  |  |  | 11.6 | 9.9 | 11.9 | 12.3 | 10.9 | 11.4 | 10.2 | top |  |
| 10 | Gryphonwing Long Bow (13022) | 10.4 |  |  |  | 10.4 | 8.4 | 10.9 | 11.6 | 10.1 | 10.9 | 9.4 | top |  |
| 11 | Ancient Bone Bow (18680) | 10.0 |  |  |  | 10.0 | 7.6 | 10.6 | 11.6 | 9.9 | 10.9 | 9.1 | top |  |
| 12 | Assassin's Throwing Axe (21135) | 10.0 |  |  |  | 10.0 | 7.6 | 10.6 | 11.6 | 9.9 | 10.9 | 9.1 | top |  |
| 13 | Escape Plan (287026) | 10.0 |  |  |  | 10.0 | 7.6 | 10.6 | 11.6 | 9.9 | 10.9 | 9.1 | top |  |
| 14 | Gorewood Bow (16996) | 10.9 |  |  |  | 10.9 | 9.4 | 11.1 | 11.4 | 10.2 | 10.7 | 9.9 | top, guide |  |
| 15 | Archstrike Bow of the Beast (15289, suffix 990031) | 10.7 |  |  |  | 10.7 | 9.2 | 10.9 | 11.3 | 10.1 | 10.8 | 9.9 | top |  |
| 16 | Hawkeye Bow of the Beast (15296, suffix 990031) | 10.7 |  |  |  | 10.7 | 9.2 | 10.9 | 11.3 | 10.1 | 10.8 | 9.9 | top |  |
| 17 | Bloodseeker (19107) | 10.2 |  |  |  | 10.2 | 8.7 | 10.7 | 11.2 | 10.1 | 11.2 | 10.5 | top, guide |  |
| 18 | Precisely Calibrated Boomstick (2100) | 8.9 |  |  |  | 8.9 | 7.5 | 9.4 | 9.5 | 10.4 | 9.2 | 8.2 | top, guide |  |
| 19 | Starlight Throwing Knives (278540) | 9.3 |  |  |  | 9.3 | 7.6 | 9.7 | 10.3 | 8.2 | 9.9 | 10.4 | top |  |
| 20 | Ogre Toothpick Shooter (18482) | 9.4 |  |  |  | 9.4 | 7.7 | 9.8 | 10.3 | 9.0 | 9.7 | 8.4 | top |  |
| 21 | Guttbuster (13139) | 8.7 |  |  |  | 8.7 | 7.0 | 9.2 | 9.8 | 8.6 | 9.6 | 8.4 | top |  |
| 22 | Outrider's Bow (19559) | 9.1 |  |  |  | 9.1 | 7.8 | 9.3 | 9.6 | 8.5 | 8.9 | 8.0 | top |  |
| 23 | Ankle Slicers (284587) | 9.6 |  |  |  | 9.6 | 8.7 | 9.6 | 9.5 | 8.8 | 9.2 | 8.7 | top |  |
| 24 | Blasthorn Bow of the Beast (15288, suffix 990159) | 9.0 |  |  |  | 9.0 | 7.8 | 9.2 | 9.4 | 8.5 | 9.0 | 8.4 | top |  |
| 25 | Burnside Rifle of the Beast (15324, suffix 990159) | 9.0 |  |  |  | 9.0 | 7.8 | 9.2 | 9.4 | 8.5 | 9.0 | 8.4 | top |  |
| 26 | Sharpshooter Harquebus of the Beast (15325, suffix 990159) | 9.0 |  |  |  | 9.0 | 7.8 | 9.2 | 9.4 | 8.5 | 9.0 | 8.4 | top |  |
| 28 | Dragonslayer's Javelin (228165) | 8.2 |  |  |  | 8.2 | 7.8 | 8.2 | 7.6 | 9.2 | 7.7 | 7.6 | top |  |
| 29 | Willey's Portable Howitzer (13380) | 9.2 |  |  |  | 9.2 | 8.3 | 9.2 | 9.2 | 8.4 | 8.7 | 8.3 | top |  |
| 30 | Truesight Rifle (280083) | 7.4 |  |  |  | 7.4 | 7.0 | 7.5 | 6.9 | 8.5 | 6.9 | 6.8 | guide |  |

