# Shortlist: warrior_protection_max_survival

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `1e060a7f1d4b5626eadd`, in 5m56s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 9.2% (above 8% hit), Defense 405.0 (below 440 Defense), miss+dodge+parry+block 64.4% (below uncrushable).

Final set: hit 8.1% (above 8% hit), Defense 414.0 (below 440 Defense), miss+dodge+parry+block 65.5% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 14.0727, Parry 8.3887, Crit 7.7534, Dodge 7.1229, MeleeHaste 4.7265, Hit 1.8820
- below 8% hit: Hit 16.5529, Parry 11.5323, Expertise 8.9392, Dodge 8.1914, Crit 6.9498, MeleeHaste 5.7746
- above 8% hit: Expertise 14.5464, Parry 8.3889, Crit 7.7535, Dodge 7.1231, MeleeHaste 4.7266, Block 0.9803
- below 440 Defense: Parry 11.3426, Dodge 7.2993, Crit 6.9266, Expertise 5.1666, Block 1.8401, Hit 1.3583
- above 440 Defense: Crit 7.7928, Dodge 6.1289, Parry 5.5406, Hit 2.3821, BlockValue 0.8775, Defense 0.8673
- below uncrushable: Dodge 12.2801, Parry 11.5884, Expertise 9.5852, MeleeHaste 7.6121, Crit 6.0593, Hit 4.0050
- above uncrushable: Dodge 8.7198, Parry 8.0386, Expertise 5.0969, Crit 5.0191, MeleeHaste 3.8199, Hit 3.6659

## head (42 of 2023 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greathelm of Glory (280910) | 85.8 |  |  | 5.3 | 91.1 | 95.9 | 90.1 | 83.4 | 69.7 | 92.0 | 79.9 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 2 | Helm of Wrath (16963) | 75.9 |  |  |  | 75.9 | 90.1 | 73.9 | 80.5 | 72.8 | 84.0 | 75.8 | top, current: Battlegear of Wrath: 3 piece bonus not modelled | yes |
| 3 | Helm of the Unbreakable (278315) | 83.1 |  |  |  | 83.1 | 85.4 | 82.3 | 73.6 | 58.4 | 81.4 | 69.5 | top |  |
| 4 | Lionheart Helm (12640) | 52.9 |  |  |  | 52.9 | 84.9 | 50.0 | 50.3 | 49.6 | 53.7 | 50.3 | top, guide |  |
| 5 | Helm of Glory (280904) | 70.5 |  |  | 5.9 | 76.4 | 84.6 | 75.2 | 75.0 | 68.2 | 79.8 | 71.8 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 6 | Greathelm of the Colossus (278258) | 60.6 |  |  |  | 60.6 | 83.2 | 58.0 | 64.1 | 56.7 | 64.8 | 61.4 | top |  |
| 7 | Helm of the Executioner (22411) | 48.7 |  |  |  | 48.7 | 77.3 | 45.6 | 51.9 | 46.3 | 53.7 | 50.1 | top, guide |  |
| 8 | Crown of the Crescent Hunt (278302) | 54.3 |  |  |  | 54.3 | 76.4 | 51.5 | 60.5 | 56.9 | 70.1 | 60.5 | top |  |
| 9 | Faceguard of Heroism (226869) | 62.4 |  |  | 3.6 | 66.1 | 76.2 | 64.5 | 70.4 | 63.4 | 71.8 | 66.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Hood of Fractured Halls (278972) | 47.8 |  |  |  | 47.8 | 75.8 | 44.7 | 51.9 | 49.3 | 60.3 | 53.8 | top |  |
| 11 | Thaloruun, Crown of the Wild King (278488) | 72.1 |  |  |  | 72.1 | 68.9 | 71.8 | 66.7 | 58.3 | 73.9 | 62.2 | top |  |
| 12 | Crown of Heroism (226860) | 61.1 |  |  | 3.6 | 64.8 | 71.6 | 63.3 | 69.2 | 61.7 | 65.5 | 60.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 13 | Helm of the Empty Vessel (278432) | 68.6 |  |  |  | 68.6 | 69.7 | 67.9 | 61.8 | 47.6 | 65.0 | 56.5 | top |  |
| 14 | Stalwart Helm (250599) | 34.4 |  |  |  | 34.4 | 67.8 | 31.5 | 33.5 | 31.3 | 38.6 | 37.1 | top |  |
| 15 | Mask of Festering Madness (278237) | 45.6 |  |  |  | 45.6 | 66.5 | 43.2 | 50.4 | 48.3 | 60.1 | 51.8 | top |  |
| 16 | Roostkeeper's Visage (278273) | 62.0 |  |  |  | 62.0 | 66.0 | 61.1 | 57.7 | 49.0 | 65.0 | 55.4 | top |  |
| 17 | Crown of the Blackmaw (278960) | 59.4 |  |  |  | 59.4 | 65.8 | 58.1 | 62.6 | 55.7 | 59.6 | 55.4 | top |  |
| 18 | Vanguard Greathelm (279490) | 55.7 |  |  |  | 55.7 | 65.2 | 54.1 | 60.4 | 53.2 | 60.4 | 54.8 | top |  |
| 19 | Mask of the Dreadmother (278936) | 53.9 |  |  |  | 53.9 | 60.7 | 52.6 | 58.6 | 54.9 | 64.8 | 57.2 | top |  |
| 20 | Helm of Valor (16731) | 54.9 |  |  | 3.1 | 58.0 | 64.6 | 56.5 | 63.6 | 56.0 | 63.4 | 58.1 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Mask of the Unforgiven (13404) | 30.9 |  |  |  | 30.9 | 63.2 | 27.8 | 30.3 | 31.8 | 36.4 | 32.1 | top, guide |  |
| 22 | Outlaw's Collar (279253) | 54.7 |  |  |  | 54.7 | 57.1 | 53.3 | 61.0 | 57.1 | 62.2 | 52.8 | top, guide |  |
| 23 | Enchanted Thorium Helm (12620) | 52.9 |  |  |  | 52.9 | 61.8 | 51.6 | 55.9 | 50.3 | 57.9 | 53.0 | top, guide |  |
| 24 | Helm of Narv (2245) | 52.3 |  |  |  | 52.3 | 57.5 | 50.7 | 59.5 | 53.0 | 61.4 | 54.2 | top |  |
| 25 | The Black Helm (276071) | 51.5 |  |  |  | 51.5 | 59.9 | 50.2 | 54.6 | 49.0 | 56.2 | 51.5 | top |  |
| 26 | Howling Peak Helm (279515) | 47.5 |  |  |  | 47.5 | 50.6 | 46.3 | 53.7 | 48.9 | 58.6 | 50.6 | top |  |
| 31 | Dinofrill Casque (280019) | 49.4 |  |  |  | 49.4 | 52.5 | 48.2 | 54.5 | 50.3 | 55.6 | 48.2 | top |  |
| 32 | Warbear Helm (252485) | 47.6 |  |  |  | 47.6 | 52.4 | 46.2 | 54.7 | 48.7 | 55.6 | 49.2 | top |  |
| 33 | Lightforge Helm (16727) | 48.3 |  |  | 0.6 | 48.9 | 54.8 | 47.8 | 53.2 | 46.5 | 53.0 | 48.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Beaststalker's Cap (16677) | 41.1 |  |  | 2.4 | 43.5 | 46.7 | 42.4 | 49.1 | 44.5 | 52.2 | 45.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Savage Gladiator Helm (11729) | 42.0 |  |  | 2.1 | 44.1 | 48.6 | 42.9 | 49.9 | 44.3 | 50.6 | 45.1 | set partner |  |
| 53 | Shadowcraft Cap (16707) | 37.2 |  |  | 2.4 | 39.6 | 42.1 | 38.6 | 45.1 | 41.3 | 48.5 | 42.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Imperial Plate Helm (12427) | 40.0 |  |  | 2.9 | 42.9 | 48.4 | 41.9 | 45.8 | 39.9 | 44.3 | 42.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 96 | Defias Enforcer's Mask (287019) | 38.4 |  |  |  | 38.4 | 37.0 | 38.1 | 32.7 | 23.6 | 35.8 | 29.4 | guide: set not in the sim |  |
| 131 | Coif of Elements (16667) | 25.0 |  |  | 0.6 | 25.6 | 29.3 | 24.9 | 27.9 | 24.0 | 26.6 | 24.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Wildheart Cowl (16720) | 15.7 |  |  | 2.4 | 18.1 | 20.3 | 17.6 | 19.8 | 17.3 | 18.9 | 17.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Dreadmist Mask (16698) | 13.0 |  |  | 0.6 | 13.6 | 15.7 | 13.0 | 16.1 | 13.8 | 14.8 | 13.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Devout Crown (16693) | 11.6 |  |  | 0.6 | 12.3 | 14.2 | 11.7 | 14.5 | 12.4 | 13.3 | 11.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | Magister's Crown (16686) | 9.7 |  |  | 0.6 | 10.3 | 11.9 | 9.9 | 12.0 | 10.3 | 11.1 | 9.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 201 | The Postmaster's Band (13390) | 9.6 |  |  | 0.1 | 9.7 | 11.3 | 9.3 | 11.4 | 9.7 | 10.5 | 9.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 223 | Twilight Cultist Cowl (20408) | 2.8 |  |  |  | 2.8 | 3.2 | 2.7 | 2.8 | 2.4 | 2.7 | 2.6 | unvalued: set not in the sim |  |
| 229 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (35 of 532 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 19.2 |  |  |  | 19.2 | 43.4 | 16.7 | 21.5 | 21.7 | 27.8 | 23.7 | top |  |
| 2 | Locket of Forbidden Love (279498) | 39.7 |  |  |  | 39.7 | 34.1 | 39.8 | 32.4 | 27.0 | 37.1 | 28.0 | top |  |
| 3 | Gorget of Remorse (278475) | 33.9 |  |  |  | 33.9 | 37.9 | 33.3 | 26.3 | 18.4 | 31.5 | 25.1 | top |  |
| 4 | Onyxia Tooth Pendant (18404) | 20.3 |  |  |  | 20.3 | 35.8 | 18.7 | 21.0 | 22.1 | 23.5 | 20.1 | top |  |
| 5 | Oath of Elune (278538) | 27.1 |  |  |  | 27.1 | 31.7 | 26.4 | 29.5 | 26.6 | 35.5 | 29.3 | top, current | yes |
| 6 | Great Bear's Mark (278323) | 34.7 |  |  |  | 34.7 | 33.0 | 34.5 | 27.7 | 20.7 | 33.4 | 26.4 | top |  |
| 7 | Horn of Ve'han (275736) | 13.2 |  |  |  | 13.2 | 34.6 | 11.2 | 13.4 | 14.4 | 18.5 | 16.1 | top, guide |  |
| 8 | Skywarden Pendant (278298) | 19.4 |  |  |  | 19.4 | 33.8 | 17.8 | 20.9 | 21.5 | 25.9 | 21.7 | top |  |
| 9 | Amulet of the Darkmoon (19491) | 25.7 |  |  |  | 25.7 | 26.4 | 25.2 | 29.4 | 27.6 | 33.5 | 28.7 | top, guide |  |
| 10 | Talisman of Evasion (13177) | 18.1 |  |  |  | 18.1 | 20.4 | 18.1 | 18.2 | 18.1 | 28.2 | 22.0 | top |  |
| 11 | Beads of Ogre Might (22150) | 11.1 |  |  |  | 11.1 | 27.1 | 9.6 | 11.6 | 11.4 | 14.0 | 13.3 | top, guide |  |
| 12 | Star of Mystaria (12103) | 7.0 |  |  |  | 7.0 | 26.9 | 5.1 | 7.5 | 8.0 | 10.4 | 9.2 | top |  |
| 13 | Everstaring Abomination Eye (284097) | 10.4 |  |  |  | 10.4 | 26.5 | 8.6 | 12.1 | 11.4 | 13.6 | 11.9 | top |  |
| 14 | Evil Eye Pendant (18381) | 17.1 |  |  |  | 17.1 | 18.2 | 17.0 | 17.6 | 18.8 | 24.9 | 20.6 | top |  |
| 15 | Verek's Collar (11755) | 17.2 |  |  |  | 17.2 | 20.0 | 16.9 | 18.1 | 16.3 | 24.0 | 19.3 | top |  |
| 16 | Scout's Medallion (19534) | 17.8 |  |  |  | 17.8 | 18.3 | 17.3 | 21.1 | 19.7 | 24.0 | 19.9 | top |  |
| 17 | Artifact Seeker's Pendant (277202) | 19.6 |  |  |  | 19.6 | 21.2 | 19.0 | 22.8 | 20.6 | 23.8 | 20.8 | top |  |
| 18 | Riptide Pendant (278933) | 22.7 |  |  |  | 22.7 | 23.7 | 22.3 | 23.5 | 22.4 | 22.1 | 20.1 | top |  |
| 19 | Pendant of Celerity (22340) | 9.4 |  |  |  | 9.4 | 23.6 | 8.0 | 9.9 | 10.9 | 15.1 | 12.7 | top, guide |  |
| 20 | Sentimental Locket (276740) | 6.7 |  |  |  | 6.7 | 23.4 | 5.4 | 5.7 | 7.0 | 10.1 | 8.7 | top |  |
| 21 | Eskhandar's Collar (18205) | 19.9 |  |  | 1.4 | 21.3 | 22.3 | 20.8 | 22.3 | 21.3 | 20.8 | 18.7 | top |  |
| 22 | Prismatic Pendant of Eluding (12048, suffix 1772) | 13.8 |  |  |  | 13.8 | 14.5 | 13.8 | 15.0 | 13.8 | 22.3 | 16.9 | top |  |
| 22 | Prismatic Pendant of the Beast (12048, suffix 990309) | 15.6 |  |  |  | 15.6 | 16.8 | 15.1 | 18.3 | 16.5 | 19.2 | 16.5 | top |  |
| 23 | Nacreous Shell Necklace (22403) | 6.5 |  |  |  | 6.5 | 21.9 | 4.9 | 7.1 | 7.3 | 9.2 | 8.1 | top |  |
| 24 | Jungle Necklace of Eluding (12046, suffix 1769) | 13.1 |  |  |  | 13.1 | 13.8 | 13.0 | 14.1 | 12.9 | 21.1 | 16.0 | top |  |
| 25 | Whisperchain Amulet (278453) | 17.8 |  |  |  | 17.8 | 20.4 | 17.3 | 18.6 | 18.5 | 18.5 | 14.8 | top |  |
| 26 | Woven Ivy Necklace (19159) | 16.2 |  |  |  | 16.2 | 17.2 | 15.8 | 18.9 | 17.3 | 20.4 | 17.6 | top |  |
| 27 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 12.4 |  |  |  | 12.4 | 13.1 | 12.3 | 13.3 | 12.1 | 20.0 | 15.1 | top |  |
| 28 | Swamp Pendant of Eluding (12045, suffix 1768) | 12.4 |  |  |  | 12.4 | 13.1 | 12.3 | 13.3 | 12.1 | 20.0 | 15.1 | top |  |
| 31 | Conqueror's Medallion (12059) | 15.9 |  |  |  | 15.9 | 17.3 | 15.4 | 18.3 | 16.4 | 18.7 | 16.7 | top |  |
| 32 | Shockseed Amulet (278546) | 16.6 |  |  |  | 16.6 | 18.5 | 16.0 | 18.1 | 17.0 | 16.8 | 13.6 | top |  |
| 40 | Medallion of Grand Marshal Morris (13091) | 13.0 |  |  |  | 13.0 | 16.2 | 12.7 | 12.6 | 13.5 | 17.0 | 14.5 | guide |  |
| 48 | Will of the Martyr (17044) | 12.4 |  |  |  | 12.4 | 14.1 | 12.0 | 13.8 | 12.1 | 13.5 | 12.8 | guide |  |
| 51 | Mark of Fordring (15411) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | 11.8 | 12.3 | 11.3 | 10.6 | guide |  |
| 69 | Lei of Lilies (1315) | 6.6 |  |  |  | 6.6 | 7.7 | 6.2 | 8.2 | 7.0 | 7.4 | 6.3 | unvalued: unmodelled use |  |

## shoulder (42 of 1782 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 79.9 |  |  |  | 79.9 | 82.5 | 79.3 | 73.0 | 61.4 | 83.1 | 72.1 | top |  |
| 2 | Pauldrons of Glory (280909) | 73.4 |  |  | 5.3 | 78.7 | 81.8 | 78.0 | 71.0 | 58.6 | 78.3 | 68.0 | top, current: Battleplate of Glory: 3 piece bonus not modelled | yes |
| 3 | Shoulders of Glory (280903) | 72.2 |  |  | 5.9 | 78.1 | 79.4 | 77.4 | 74.0 | 61.7 | 80.3 | 70.2 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Pit Lord Pauldrons (278613) | 77.3 |  |  |  | 77.3 | 77.6 | 77.0 | 64.6 | 50.6 | 74.2 | 63.1 | top |  |
| 5 | Pauldrons of Shattered Summits (278915) | 51.7 |  |  |  | 51.7 | 71.5 | 49.9 | 50.1 | 47.5 | 51.6 | 48.9 | top |  |
| 6 | Shoulders of Glory (273946) | 63.4 |  |  | 5.9 | 69.3 | 70.3 | 68.7 | 65.5 | 54.5 | 71.0 | 62.1 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 7 | Pauldrons of Glory (273950) | 61.7 |  |  | 5.3 | 67.0 | 70.4 | 66.3 | 61.6 | 51.5 | 67.2 | 59.0 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 8 | Defiler's Plate Spaulders (20212) | 58.9 |  |  | 2.0 | 60.9 | 66.6 | 59.6 | 66.2 | 59.2 | 68.6 | 62.4 | top |  |
| 9 | Drake Root Pauldrons (278394) | 58.5 |  |  |  | 58.5 | 64.3 | 57.4 | 63.1 | 56.2 | 65.6 | 59.9 | top |  |
| 10 | Defiler's Lamellar Spaulders (20184) | 55.6 |  |  |  | 55.6 | 60.8 | 54.6 | 60.1 | 53.7 | 63.0 | 57.3 | top |  |
| 11 | Pauldrons of Heroism (226867) | 51.6 |  |  | 3.6 | 55.2 | 61.8 | 54.2 | 58.7 | 53.4 | 61.9 | 56.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 12 | Darkspear Spaulders (272108) | 55.6 |  |  |  | 55.6 | 61.8 | 54.2 | 59.5 | 52.7 | 56.0 | 51.4 | top |  |
| 13 | Spaulders of the King's Hunt (278410) | 40.8 |  |  |  | 40.8 | 59.9 | 38.5 | 44.9 | 41.8 | 51.0 | 44.7 | top |  |
| 14 | Spaulders of Heroism (226858) | 49.6 |  |  | 3.6 | 53.2 | 58.5 | 52.1 | 57.8 | 51.5 | 59.0 | 53.9 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Lightforge Spaulders (16729) | 40.3 |  |  | 0.6 | 40.9 | 59.0 | 38.9 | 43.7 | 39.2 | 45.8 | 42.2 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Darkspear Epaulets (272106) | 49.5 |  |  |  | 49.5 | 50.9 | 48.6 | 53.7 | 50.8 | 58.3 | 50.1 | top |  |
| 17 | Pauldrons of Zin-Azshari (278526) | 56.3 |  |  |  | 56.3 | 57.0 | 55.9 | 49.7 | 38.2 | 52.8 | 46.2 | top |  |
| 18 | Spaulders of Valor (16733) | 47.3 |  |  | 3.1 | 50.4 | 56.3 | 49.4 | 53.7 | 48.6 | 56.3 | 51.3 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Doomwarden Spaulders (278987) | 55.6 |  |  |  | 55.6 | 56.1 | 55.1 | 47.6 | 38.0 | 55.4 | 45.9 | top |  |
| 20 | Mantle of the Greatstag (278212) | 45.1 |  |  |  | 45.1 | 51.4 | 44.0 | 48.6 | 46.1 | 54.9 | 48.1 | top |  |
| 21 | Darkspear Mantle (272107) | 47.8 |  |  |  | 47.8 | 53.1 | 46.5 | 51.1 | 45.2 | 47.7 | 43.3 | top |  |
| 22 | Slamshot Shoulders (13166) | 39.2 |  |  |  | 39.2 | 52.3 | 37.5 | 42.4 | 36.9 | 41.9 | 39.0 | top |  |
| 23 | Defiler's Leather Shoulders (20194) | 41.7 |  |  | 2.0 | 43.7 | 47.1 | 42.8 | 48.3 | 44.0 | 51.7 | 46.2 | top |  |
| 24 | Darkspear Pauldrons (272105) | 42.3 |  |  |  | 42.3 | 42.6 | 41.6 | 46.4 | 44.7 | 51.2 | 43.2 | top |  |
| 25 | Mantle of Desire (278968) | 45.0 |  |  |  | 45.0 | 51.0 | 44.6 | 40.9 | 36.0 | 48.1 | 43.6 | top |  |
| 26 | Defiler's Chain Pauldrons (20158) | 40.4 |  |  | 2.0 | 42.4 | 45.5 | 41.4 | 47.7 | 43.2 | 50.9 | 44.5 | top |  |
| 27 | Ebonsteel Spaulders (12557) | 45.4 |  |  |  | 45.4 | 50.6 | 44.4 | 49.2 | 43.1 | 49.8 | 45.5 | top, guide |  |
| 30 | Savage Gladiator Shoulders (277117) | 28.9 |  |  | 2.1 | 31.0 | 49.6 | 29.0 | 33.3 | 30.1 | 34.5 | 32.2 | guide |  |
| 45 | Truestrike Shoulders (12927) | 19.7 |  |  |  | 19.7 | 44.1 | 17.3 | 20.4 | 19.5 | 23.8 | 22.4 | guide |  |
| 46 | Sentinel's Pauldrons (250577) | 37.3 |  |  |  | 37.3 | 43.9 | 36.6 | 38.0 | 35.4 | 41.7 | 38.1 | guide |  |
| 57 | Shadowcraft Spaulders (16708) | 28.3 |  |  | 2.4 | 30.7 | 34.5 | 29.8 | 34.5 | 32.6 | 39.7 | 34.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Spaulders of Containment (287022) | 39.0 |  |  |  | 39.0 | 37.5 | 38.8 | 32.7 | 23.5 | 35.8 | 29.5 | guide |  |
| 64 | Beaststalker's Mantle (16679) | 31.0 |  |  | 2.4 | 33.4 | 36.5 | 32.5 | 37.5 | 33.5 | 38.6 | 34.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Imperial Plate Shoulders (12428) | 29.8 |  |  | 2.9 | 32.6 | 36.8 | 32.0 | 34.6 | 30.2 | 33.5 | 31.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 94 | Stormshroud Shoulders (15058) | 28.3 |  |  | 0.6 | 28.9 | 31.3 | 28.3 | 30.3 | 27.6 | 33.2 | 27.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 118 | Pauldrons of Elements (16669) | 23.5 |  |  | 0.6 | 24.1 | 28.5 | 23.4 | 26.7 | 22.7 | 25.8 | 23.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Defias Enforcer's Shoulderpads (276741) | 22.9 |  |  |  | 22.9 | 25.3 | 22.3 | 24.5 | 22.1 | 23.3 | 21.6 | unvalued: set not in the sim |  |
| 177 | Wildheart Spaulders (16718) | 11.5 |  |  | 2.4 | 13.9 | 15.7 | 13.4 | 15.4 | 13.4 | 14.5 | 13.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Dreadmist Mantle (16701) | 12.0 |  |  | 0.6 | 12.6 | 14.6 | 12.1 | 15.0 | 12.8 | 13.7 | 12.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 205 | Magister's Mantle (16689) | 6.7 |  |  | 0.6 | 7.4 | 8.5 | 7.1 | 8.4 | 7.2 | 7.8 | 7.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 209 | Devout Mantle (16695) | 5.4 |  |  | 0.6 | 6.1 | 6.9 | 5.9 | 6.8 | 5.8 | 6.4 | 5.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Twilight Cultist Mantle (20406) | 2.5 |  |  |  | 2.5 | 2.9 | 2.5 | 2.6 | 2.2 | 2.5 | 2.4 | unvalued: set not in the sim |  |

## back (31 of 1115 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 24.7 |  |  |  | 24.7 | 44.4 | 22.5 | 27.6 | 27.2 | 34.7 | 29.5 | top, current | yes |
| 2 | Regent's Veil (278550) | 24.7 |  |  |  | 24.7 | 43.4 | 22.6 | 27.1 | 25.6 | 30.0 | 26.8 | top |  |
| 3 | Cloak of the Verdant Conclave (278446) | 42.2 |  |  |  | 42.2 | 37.6 | 42.6 | 28.6 | 19.3 | 38.4 | 28.9 | top |  |
| 4 | Cloak of the Unerring (278412) | 25.2 |  |  |  | 25.2 | 41.9 | 23.4 | 27.5 | 25.9 | 31.1 | 28.1 | top |  |
| 5 | Shifting Cloak (18511) | 27.2 |  |  |  | 27.2 | 28.7 | 26.7 | 30.5 | 28.0 | 39.1 | 31.2 | top, guide |  |
| 6 | Eskhandar's Pelt (18204) | 21.5 |  |  | 1.4 | 22.9 | 38.5 | 21.2 | 23.1 | 23.2 | 24.2 | 21.9 | top |  |
| 7 | Stalwart Cloak (272415) | 16.6 |  |  |  | 16.6 | 33.6 | 14.7 | 18.5 | 16.9 | 19.8 | 17.8 | top, guide |  |
| 8 | Howler's Furs (272414) | 14.6 |  |  |  | 14.6 | 31.0 | 13.0 | 15.2 | 14.5 | 17.6 | 16.7 | top, guide |  |
| 9 | Phantom Commander Cloak (278259) | 21.4 |  |  |  | 21.4 | 21.0 | 21.2 | 23.8 | 23.2 | 29.8 | 25.1 | top |  |
| 10 | Shroud of Bygone Thrones (278514) | 23.7 |  |  |  | 23.7 | 25.3 | 23.1 | 26.9 | 24.5 | 28.8 | 25.3 | top |  |
| 11 | Astral Veil (278539) | 10.9 |  |  |  | 10.9 | 28.5 | 9.1 | 12.0 | 11.5 | 14.0 | 12.5 | top |  |
| 12 | Decayer's Drape (278270) | 9.8 |  |  |  | 9.8 | 27.9 | 8.1 | 11.0 | 10.1 | 13.9 | 11.4 | top |  |
| 13 | Stoneskin Gargoyle Cape (13397) | 22.7 |  |  |  | 22.7 | 24.8 | 22.1 | 26.0 | 23.2 | 26.8 | 23.6 | top, guide |  |
| 14 | Shadow Prowler's Cloak (22269) | 19.8 |  |  |  | 19.8 | 20.4 | 19.4 | 23.1 | 21.6 | 26.3 | 22.1 | top, guide |  |
| 15 | Drape of the Black Thorn (278215) | 24.6 |  |  |  | 24.6 | 26.2 | 24.0 | 25.9 | 24.2 | 24.2 | 22.0 | top |  |
| 16 | Pale Moon Cloak (18734) | 16.3 |  |  |  | 16.3 | 24.7 | 15.4 | 17.6 | 16.4 | 19.3 | 16.8 | top |  |
| 17 | Predator's Shroud (287044) | 19.9 |  |  |  | 19.9 | 21.6 | 19.3 | 23.2 | 20.9 | 24.4 | 21.2 | top |  |
| 18 | Cloak of the Tidemistress (276737) | 13.7 |  |  |  | 13.7 | 23.1 | 12.5 | 15.7 | 13.9 | 15.8 | 14.1 | top, guide |  |
| 19 | Deathguard's Cloak (20068) | 19.7 |  |  |  | 19.7 | 21.8 | 19.2 | 21.9 | 19.7 | 22.7 | 20.9 | top |  |
| 20 | Chromatic Cloak (18509) | 18.5 |  |  |  | 18.5 | 22.7 | 18.1 | 18.7 | 19.1 | 18.7 | 15.2 | top |  |
| 21 | Cape of the Black Baron (13340) | 17.1 |  |  |  | 17.1 | 17.1 | 16.9 | 18.5 | 17.9 | 22.6 | 19.8 | top |  |
| 22 | The Emperor's New Cape (11930) | 18.4 |  |  |  | 18.4 | 20.1 | 17.7 | 21.9 | 19.6 | 22.5 | 19.2 | top |  |
| 23 | Fel Cape (279269) | 20.4 |  |  |  | 20.4 | 21.7 | 19.8 | 22.3 | 20.8 | 20.0 | 17.2 | top, guide |  |
| 24 | Blisterbane Wrap (12552) | 15.8 |  |  |  | 15.8 | 16.9 | 15.5 | 17.6 | 17.3 | 22.2 | 18.1 | top |  |
| 25 | Redoubt Cloak (18495) | 17.7 |  |  |  | 17.7 | 21.4 | 17.1 | 19.1 | 18.2 | 21.3 | 18.4 | top, guide |  |
| 26 | Phantasmal Cloak (18689) | 18.1 |  |  |  | 18.1 | 20.5 | 17.6 | 20.0 | 17.3 | 19.1 | 17.9 | top |  |
| 27 | Blackveil Cape (11626) | 15.1 |  |  |  | 15.1 | 15.0 | 15.0 | 16.6 | 16.0 | 20.2 | 17.4 | top |  |
| 28 | Master's Cloak of the Monkey (10249, suffix 611) | 15.7 |  |  |  | 15.7 | 16.7 | 15.3 | 18.5 | 16.9 | 20.1 | 17.0 | top |  |
| 29 | Masterwork Cape of the Monkey (10267, suffix 611) | 15.7 |  |  |  | 15.7 | 16.7 | 15.3 | 18.5 | 16.9 | 20.1 | 17.0 | top |  |
| 32 | Drape of the Black March (278917) | 19.3 |  |  |  | 19.3 | 19.3 | 19.0 | 19.4 | 19.3 | 17.4 | 14.9 | top |  |
| 37 | Horseman's Unyielding Shroud (284100) | 15.7 |  |  | 1.2 | 16.9 | 19.2 | 16.4 | 18.9 | 16.6 | 18.2 | 17.1 | top |  |

## chest (44 of 2475 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Glory (280902) | 89.8 |  |  | 5.9 | 95.8 | 123.9 | 92.7 | 83.8 | 67.6 | 94.4 | 82.5 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Chestguard of Glory (280908) | 82.3 |  |  | 5.3 | 87.6 | 115.7 | 84.5 | 91.7 | 84.7 | 98.8 | 90.7 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 3 | Warden's Resolve (278979) | 98.9 |  |  |  | 98.9 | 114.3 | 97.2 | 101.3 | 94.7 | 108.8 | 102.3 | top |  |
| 4 | Dynastic Breastplate (279486) | 72.0 |  |  |  | 72.0 | 97.9 | 69.1 | 73.8 | 67.9 | 73.9 | 68.8 | top |  |
| 5 | Breastplate of Heroism (226862) | 69.0 |  |  | 3.6 | 72.6 | 94.8 | 69.8 | 78.0 | 70.3 | 81.5 | 74.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Chestguard of Heroism (226872) | 74.4 |  |  | 3.6 | 78.0 | 88.0 | 76.4 | 83.0 | 75.6 | 87.7 | 79.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Warplate of Burden (278452) | 79.0 |  |  |  | 79.0 | 84.1 | 78.3 | 80.8 | 74.5 | 85.5 | 79.1 | top |  |
| 8 | Breastplate of the Chromatic Flight (12895) | 75.0 |  |  |  | 75.0 | 85.1 | 73.4 | 80.3 | 72.7 | 84.2 | 76.5 | top, guide |  |
| 9 | Convergence Plate (278500) | 81.8 |  |  |  | 81.8 | 84.7 | 81.0 | 75.2 | 59.2 | 78.3 | 69.4 | top |  |
| 10 | Ironoak Breastplate (278207) | 70.8 |  |  |  | 70.8 | 82.7 | 68.9 | 75.5 | 67.5 | 77.3 | 70.4 | top |  |
| 11 | Scarletfang Vest (278935) | 56.6 |  |  |  | 56.6 | 80.0 | 54.2 | 49.9 | 44.6 | 69.5 | 55.9 | top |  |
| 12 | Cuirass of the Broken Oath (278275) | 65.1 |  |  |  | 65.1 | 68.0 | 63.9 | 70.5 | 66.0 | 73.8 | 63.9 | top |  |
| 13 | Vest of the Lightless Sky (278509) | 56.7 |  |  |  | 56.7 | 73.3 | 54.6 | 59.5 | 57.5 | 64.3 | 57.1 | top |  |
| 14 | Ornate Adamantium Breastplate (15413) | 62.7 |  |  |  | 62.7 | 73.0 | 61.3 | 65.0 | 58.3 | 67.5 | 62.3 | top, guide |  |
| 15 | Tunic of the Restless (278449) | 49.4 |  |  |  | 49.4 | 72.8 | 46.7 | 55.0 | 52.9 | 66.2 | 55.8 | top |  |
| 16 | Breastplate of Bloodthirst (12757) | 53.3 |  |  |  | 53.3 | 70.9 | 51.0 | 59.4 | 55.7 | 67.8 | 59.3 | top |  |
| 17 | Kromcrush's Chestplate (18503) | 60.8 |  |  |  | 60.8 | 70.7 | 59.7 | 62.1 | 56.1 | 65.4 | 60.9 | top |  |
| 18 | Dreambound Husk (278429) | 59.2 |  |  |  | 59.2 | 66.7 | 58.2 | 62.3 | 59.0 | 70.1 | 63.1 | top |  |
| 19 | Breastplate of Valor (16730) | 59.4 |  |  | 3.1 | 62.5 | 69.5 | 61.1 | 67.8 | 59.7 | 68.0 | 62.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Warrior's Embrace (10845) | 56.0 |  |  |  | 56.0 | 64.4 | 55.0 | 58.1 | 52.3 | 69.4 | 59.1 | top |  |
| 21 | Burnished Pridescales (280073) | 48.2 |  |  |  | 48.2 | 69.3 | 45.9 | 50.5 | 44.6 | 51.5 | 48.6 | top, guide |  |
| 22 | Enchanted Thorium Breastplate (12618) | 59.3 |  |  |  | 59.3 | 69.1 | 57.9 | 62.5 | 55.9 | 64.3 | 59.1 | top, guide |  |
| 24 | Deathbone Chestplate (14624) | 52.7 |  |  | 4.3 | 57.1 | 67.1 | 56.0 | 57.2 | 54.1 | 63.8 | 58.1 | top |  |
| 27 | Warhide Vest (278973) | 54.9 |  |  |  | 54.9 | 58.8 | 53.6 | 61.5 | 55.8 | 66.7 | 58.0 | top |  |
| 28 | Onyxia Scale Breastplate (15141) | 60.4 |  |  |  | 60.4 | 65.6 | 59.4 | 63.8 | 58.7 | 64.9 | 58.7 | top |  |
| 29 | Savage Gladiator Chain (11726) | 57.9 |  |  | 2.1 | 60.1 | 63.3 | 59.0 | 63.5 | 59.3 | 64.1 | 57.4 | top, guide |  |
| 31 | General's Ceremonial Plate (12970) | 54.6 |  |  |  | 54.6 | 63.0 | 53.0 | 59.9 | 50.8 | 56.6 | 52.2 | top |  |
| 37 | Lightforge Breastplate (16726) | 52.8 |  |  | 0.6 | 53.5 | 60.1 | 52.3 | 56.8 | 49.6 | 54.2 | 50.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Dawn Armor (252483) | 45.5 |  |  |  | 45.5 | 59.0 | 43.8 | 48.2 | 48.7 | 59.2 | 50.0 | guide |  |
| 46 | Beaststalker's Tunic (16674) | 46.3 |  |  | 2.4 | 48.7 | 52.3 | 47.7 | 53.8 | 48.8 | 57.5 | 51.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Imperial Plate Chest (12422) | 45.0 |  |  | 2.9 | 47.9 | 54.1 | 46.8 | 50.9 | 44.2 | 49.2 | 46.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 57 | Shadowcraft Tunic (16721) | 37.2 |  |  | 2.4 | 39.6 | 52.8 | 37.8 | 44.2 | 42.0 | 51.6 | 44.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Bloodmail Hauberk (14611) | 38.1 |  |  | 3.5 | 41.6 | 47.1 | 40.8 | 44.4 | 38.5 | 48.0 | 42.4 | set partner |  |
| 86 | Defias Enforcer's Chest (287020) | 37.4 |  |  |  | 37.4 | 39.2 | 36.7 | 41.6 | 38.5 | 46.4 | 40.6 | unvalued: set not in the sim |  |
| 140 | Cadaverous Armor (14637) | 29.3 |  |  | 1.4 | 30.6 | 34.7 | 30.2 | 32.0 | 28.2 | 34.5 | 32.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 151 | Stormshroud Armor (15056) | 29.8 |  |  | 0.6 | 30.4 | 30.9 | 30.3 | 28.9 | 28.4 | 32.1 | 26.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 161 | Dragonscale Breastplate (8367) | 22.9 |  |  |  | 22.9 | 30.5 | 22.4 | 24.3 | 22.7 | 25.9 | 21.9 | unvalued: unmodelled use |  |
| 162 | Vest of Elements (16666) | 25.0 |  |  | 0.6 | 25.6 | 30.3 | 24.8 | 28.0 | 23.7 | 27.0 | 24.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 211 | Dreadmist Robe (16700) | 17.3 |  |  | 0.6 | 18.0 | 22.1 | 17.1 | 21.5 | 18.1 | 20.4 | 17.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 218 | Wildheart Vest (16706) | 16.3 |  |  | 2.4 | 18.6 | 21.2 | 18.0 | 20.9 | 18.0 | 19.6 | 17.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 249 | Devout Robe (16690) | 12.4 |  |  | 0.6 | 13.1 | 15.1 | 12.5 | 15.3 | 13.0 | 14.1 | 12.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 251 | The Postmaster's Tunic (13388) | 12.3 |  |  | 0.1 | 12.4 | 14.4 | 11.9 | 14.7 | 12.4 | 13.4 | 11.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 258 | Magister's Robes (16688) | 9.8 |  |  | 0.6 | 10.5 | 12.0 | 10.1 | 12.0 | 10.2 | 11.1 | 10.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 287 | Twilight Cultist Robe (20407) | 3.4 |  |  |  | 3.4 | 3.9 | 3.3 | 3.4 | 2.9 | 3.3 | 3.2 | unvalued: set not in the sim |  |

## wrist (37 of 1551 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 33.3 |  |  |  | 33.3 | 51.9 | 31.2 | 35.0 | 32.2 | 38.1 | 34.5 | top |  |
| 2 | Destructive Bindings (278948) | 32.7 |  |  |  | 32.7 | 51.9 | 30.8 | 30.5 | 29.3 | 43.3 | 35.3 | top |  |
| 3 | Nightwarden Bindings (278977) | 27.7 |  |  |  | 27.7 | 50.6 | 25.2 | 30.7 | 30.2 | 38.5 | 32.9 | top |  |
| 4 | Vambraces of Bound Spirit (278445) | 42.1 |  |  |  | 42.1 | 50.3 | 41.2 | 47.2 | 38.1 | 47.6 | 41.6 | top |  |
| 5 | Kindred Bands (278499) | 33.1 |  |  |  | 33.1 | 49.6 | 31.1 | 36.7 | 34.7 | 42.9 | 37.1 | top, current | yes |
| 6 | Armplates of Dominion (278685) | 49.5 |  |  |  | 49.5 | 48.3 | 49.4 | 41.5 | 31.0 | 45.6 | 39.3 | top |  |
| 7 | Bracers of Royal Authority (278549) | 33.6 |  |  |  | 33.6 | 45.1 | 32.3 | 35.1 | 31.1 | 35.7 | 34.1 | top |  |
| 8 | Bearclaw Bracers (278322) | 39.2 |  |  |  | 39.2 | 42.8 | 38.4 | 41.0 | 37.2 | 38.8 | 35.8 | top |  |
| 9 | Bracers of Borrowed Power (280211) | 38.1 |  |  |  | 38.1 | 41.9 | 37.3 | 41.1 | 36.5 | 42.4 | 38.9 | top |  |
| 10 | Spike Crested Bracers (280061) | 24.1 |  |  |  | 24.1 | 40.6 | 22.4 | 25.3 | 22.8 | 26.9 | 25.4 | top, guide |  |
| 11 | Berserker Bracers (19578) | 36.7 |  |  |  | 36.7 | 40.4 | 36.0 | 39.5 | 35.1 | 40.6 | 37.5 | top |  |
| 12 | Stillwind's Bindings (278502) | 24.6 |  |  |  | 24.6 | 40.4 | 22.7 | 27.5 | 26.4 | 32.9 | 28.3 | top |  |
| 13 | Wristguards of Heroism (226865) | 32.2 |  |  | 3.6 | 35.8 | 40.4 | 35.0 | 38.4 | 34.6 | 39.2 | 36.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 14 | Gargantuan Wristguards (280010) | 25.2 |  |  |  | 25.2 | 40.4 | 23.6 | 26.5 | 23.8 | 27.8 | 26.2 | top, guide |  |
| 15 | Bracers of Heroism (226863) | 31.3 |  |  | 3.6 | 34.9 | 38.6 | 34.2 | 37.9 | 33.7 | 37.9 | 35.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Astral Bindings (278300) | 38.2 |  |  |  | 38.2 | 38.0 | 37.9 | 32.3 | 25.3 | 37.8 | 30.8 | top |  |
| 17 | Battleborn Armbraces (12936) | 22.2 |  |  |  | 22.2 | 37.9 | 20.8 | 20.9 | 20.9 | 22.5 | 20.7 | top, guide |  |
| 18 | Vigorsteel Vambraces (13951) | 29.4 |  |  |  | 29.4 | 37.2 | 28.1 | 32.9 | 29.1 | 33.8 | 30.0 | top |  |
| 19 | Forest Stalker's Bracers (19587) | 28.6 |  |  |  | 28.6 | 29.7 | 28.1 | 32.0 | 29.9 | 36.3 | 31.5 | top |  |
| 20 | Blackmist Armguards (12966) | 17.3 |  |  |  | 17.3 | 35.5 | 15.5 | 18.6 | 17.7 | 21.4 | 18.8 | top |  |
| 21 | Bracers of Valor (16735) | 28.0 |  |  | 3.1 | 31.1 | 35.0 | 30.4 | 33.5 | 30.1 | 34.0 | 31.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Berserker Bracers (19580) | 31.5 |  |  |  | 31.5 | 34.7 | 31.0 | 33.9 | 30.2 | 34.9 | 32.3 | top |  |
| 23 | Slashclaw Bracers (13211) | 18.5 |  |  |  | 18.5 | 34.6 | 16.8 | 19.9 | 19.0 | 23.6 | 20.9 | guide |  |
| 25 | Fel Hardened Bracers (18754) | 28.7 |  |  |  | 28.7 | 33.1 | 28.1 | 30.3 | 27.0 | 30.7 | 28.6 | top |  |
| 26 | Scarlet Forgemaster's Bindings (284091) | 28.2 |  |  |  | 28.2 | 30.9 | 27.6 | 31.3 | 28.0 | 32.9 | 29.1 | top |  |
| 29 | Bands of the Abyss (278435) | 25.0 |  |  |  | 25.0 | 26.1 | 24.5 | 28.1 | 26.2 | 31.9 | 27.6 | top |  |
| 31 | Black Steel Bindings (22205) | 28.1 |  |  |  | 28.1 | 31.0 | 27.5 | 30.6 | 27.2 | 31.5 | 28.7 | top, guide |  |
| 32 | Beaststalker's Bindings (16681) | 22.9 |  |  | 2.4 | 25.3 | 26.5 | 24.8 | 28.3 | 26.3 | 31.3 | 27.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Vambraces of the Sadist (13400) | 28.5 |  |  |  | 28.5 | 30.6 | 28.0 | 29.0 | 26.8 | 27.4 | 25.1 | top, guide |  |
| 35 | Lightforge Bracers (16722) | 25.7 |  |  | 0.6 | 26.3 | 29.2 | 25.7 | 28.6 | 25.2 | 28.9 | 26.5 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Shadowcraft Bracers (16710) | 18.9 |  |  | 2.4 | 21.3 | 21.9 | 20.9 | 24.1 | 22.7 | 27.2 | 23.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Imperial Plate Bracers (12425) | 19.5 |  |  | 2.9 | 22.4 | 25.1 | 21.9 | 23.8 | 20.9 | 23.1 | 22.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 117 | Bindings of Elements (16671) | 11.6 |  |  | 0.6 | 12.3 | 18.4 | 11.5 | 13.4 | 11.8 | 13.4 | 12.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Dreadmist Bracers (16703) | 8.1 |  |  | 0.6 | 8.7 | 10.1 | 8.3 | 10.4 | 8.9 | 9.5 | 8.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Wildheart Bracers (16714) | 5.6 |  |  | 2.4 | 7.9 | 8.6 | 7.9 | 8.0 | 7.3 | 8.0 | 7.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Magister's Bindings (16683) | 5.7 |  |  | 0.6 | 6.3 | 8.1 | 6.0 | 7.5 | 6.2 | 7.3 | 6.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Devout Bracers (16697) | 6.1 |  |  | 0.6 | 6.8 | 7.8 | 6.5 | 8.0 | 6.8 | 7.3 | 6.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (47 of 1917 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gauntlets of Glory (280899) | 68.5 |  |  | 5.9 | 74.4 | 73.6 | 74.0 | 68.1 | 55.8 | 75.8 | 65.1 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Great-Horn Gauntlets (278537) | 52.2 |  |  |  | 52.2 | 73.2 | 49.9 | 53.4 | 49.3 | 54.1 | 50.6 | top |  |
| 3 | Handguards of Glory (280905) | 58.9 |  |  | 5.3 | 64.2 | 73.0 | 63.0 | 67.4 | 62.5 | 72.4 | 66.0 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 4 | Gauntlets of Glory (273945) | 60.2 |  |  | 5.9 | 66.2 | 65.1 | 65.8 | 60.2 | 49.2 | 67.1 | 57.5 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 5 | Talons of the Iron Raven (279503) | 65.3 |  |  |  | 65.3 | 59.4 | 65.6 | 49.5 | 36.8 | 63.5 | 50.0 | top |  |
| 6 | Gloves of Bitter Service (278464) | 46.8 |  |  |  | 46.8 | 64.6 | 45.1 | 40.1 | 35.1 | 50.4 | 43.1 | top |  |
| 7 | Handguards of Glory (273949) | 50.5 |  |  | 5.3 | 55.8 | 63.2 | 54.7 | 58.7 | 54.3 | 62.6 | 57.2 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 8 | Suffocating Gauntlets (278418) | 51.7 |  |  |  | 51.7 | 61.9 | 50.4 | 56.4 | 46.9 | 61.4 | 49.7 | top |  |
| 9 | Huntmaster's Gauntlets (278277) | 59.0 |  |  |  | 59.0 | 59.2 | 58.6 | 52.0 | 39.8 | 55.5 | 48.3 | top |  |
| 10 | Handguards of Heroism (226870) | 47.1 |  |  | 3.6 | 50.7 | 58.2 | 49.7 | 53.6 | 47.7 | 59.2 | 52.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Heavy Thorium Gauntlets (279264) | 49.8 |  |  |  | 49.8 | 58.1 | 49.0 | 50.4 | 46.9 | 55.1 | 51.0 | top, guide |  |
| 12 | Raider Gauntlets (272095) | 51.5 |  |  |  | 51.5 | 56.8 | 50.6 | 55.4 | 49.2 | 56.9 | 52.6 | top |  |
| 13 | Chillhowl's Dominion (279493) | 47.9 |  |  |  | 47.9 | 55.1 | 47.1 | 49.1 | 44.2 | 51.0 | 48.1 | top |  |
| 14 | Stronghold Gauntlets (12639) | 47.3 |  |  |  | 47.3 | 54.4 | 46.3 | 52.6 | 42.4 | 50.0 | 42.9 | top, guide |  |
| 15 | Mooncrusher Handguards (278924) | 53.5 |  |  |  | 53.5 | 54.2 | 53.0 | 46.2 | 37.0 | 53.2 | 44.4 | top |  |
| 16 | Voone's Vice Grips (13963) | 29.1 |  |  |  | 29.1 | 53.8 | 26.4 | 31.8 | 30.0 | 36.6 | 32.4 | top, guide |  |
| 17 | Songwood Grasps (278941) | 21.9 |  |  |  | 21.9 | 53.0 | 19.0 | 18.7 | 18.5 | 29.7 | 23.8 | top |  |
| 18 | Legionmaster's Handgrips (278988) | 30.8 |  |  |  | 30.8 | 52.5 | 28.6 | 31.7 | 29.9 | 33.6 | 29.4 | top |  |
| 19 | Octofinger Gauntlets (280086) | 35.5 |  |  |  | 35.5 | 52.4 | 33.6 | 38.0 | 33.2 | 43.4 | 37.3 | top, guide |  |
| 20 | Raider Gloves (272099) | 40.8 |  |  |  | 40.8 | 42.6 | 40.0 | 46.3 | 43.0 | 51.9 | 44.7 | top |  |
| 21 | Gloves of Stolen Divinity (280209) | 44.3 |  |  |  | 44.3 | 45.3 | 43.6 | 47.9 | 45.7 | 51.7 | 44.8 | top |  |
| 22 | Gauntlets of Heroism (226861) | 43.0 |  |  | 3.6 | 46.6 | 50.6 | 45.8 | 48.3 | 44.0 | 46.2 | 43.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 24 | Godhunter Grips (278390) | 39.6 |  |  |  | 39.6 | 49.3 | 38.1 | 43.9 | 40.8 | 48.9 | 43.3 | top |  |
| 25 | Raider Gauntlets (272096) | 43.9 |  |  |  | 43.9 | 48.2 | 43.1 | 47.1 | 41.9 | 48.6 | 44.9 | top |  |
| 26 | Boneclenched Gauntlets (14525) | 41.3 |  |  |  | 41.3 | 47.9 | 40.5 | 42.8 | 38.8 | 44.9 | 41.7 | top |  |
| 27 | Felclaw Gauntlets (278655) | 38.8 |  |  |  | 38.8 | 41.4 | 37.9 | 43.8 | 39.9 | 47.8 | 41.3 | top |  |
| 28 | Mourning Handguards (279257) | 38.9 |  |  |  | 38.9 | 41.7 | 37.9 | 44.3 | 40.1 | 47.8 | 41.3 | top |  |
| 29 | Longwatch Handguards (278205) | 39.3 |  |  |  | 39.3 | 39.0 | 39.0 | 41.5 | 40.5 | 47.2 | 40.3 | top |  |
| 33 | Deathbone Gauntlets (14622) | 35.1 |  |  | 4.3 | 39.4 | 45.9 | 38.6 | 40.3 | 37.7 | 43.7 | 39.8 | set partner |  |
| 34 | Venomclasp Gauntlets (278938) | 41.4 |  |  |  | 41.4 | 45.7 | 40.3 | 43.9 | 39.1 | 40.9 | 37.2 | top |  |
| 35 | Gauntlets of Valor (16737) | 37.4 |  |  | 3.1 | 40.5 | 45.7 | 39.9 | 42.0 | 38.2 | 43.9 | 41.1 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Reiver Claws (13162) | 40.4 |  |  |  | 40.4 | 44.3 | 39.6 | 42.2 | 38.1 | 39.9 | 36.8 | guide |  |
| 71 | Imperial Plate Gauntlets (250589) | 28.6 |  |  | 2.9 | 31.5 | 35.5 | 30.8 | 33.6 | 29.3 | 32.5 | 30.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 73 | Bloodmail Gauntlets (14615) | 29.6 |  |  | 3.5 | 33.1 | 35.3 | 32.5 | 34.0 | 31.6 | 32.3 | 29.9 | set partner |  |
| 80 | Beaststalker's Gloves (16676) | 26.6 |  |  | 2.4 | 29.0 | 30.9 | 28.3 | 32.2 | 29.4 | 34.7 | 30.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Shadowcraft Gloves (16712) | 26.0 |  |  | 2.4 | 28.4 | 30.0 | 27.9 | 31.6 | 29.2 | 34.4 | 30.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Lightforge Gauntlets (16724) | 29.7 |  |  | 0.6 | 30.3 | 34.4 | 29.8 | 32.0 | 27.7 | 31.1 | 29.7 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Savage Gladiator Grips (11730) | 27.6 |  |  | 2.1 | 29.7 | 32.5 | 29.0 | 33.1 | 29.7 | 34.1 | 30.5 | set partner |  |
| 107 | Dreadmist Wraps (16705) | 12.7 |  |  | 0.6 | 13.3 | 29.8 | 11.5 | 15.0 | 14.0 | 16.5 | 14.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Stormshroud Gloves (21278) | 14.4 |  |  | 0.6 | 15.0 | 29.6 | 13.7 | 13.7 | 14.9 | 15.4 | 13.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 112 | Gauntlets of Elements (16672) | 13.9 |  |  | 0.6 | 14.5 | 29.6 | 13.1 | 14.8 | 13.8 | 16.6 | 15.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Cadaverous Gloves (14640) | 20.4 |  |  | 1.4 | 21.8 | 24.6 | 21.4 | 23.0 | 20.4 | 22.8 | 22.2 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 164 | Edgemaster's Handguards (14551) | 22.9 |  | -0.1 |  | 22.8 | 18.9 | 23.1 | 13.9 | 7.2 | 18.2 | 13.4 | guide |  |
| 205 | Gloves of Holy Might (867) | 13.5 |  |  |  | 13.5 | 13.4 | 13.4 | 12.6 | 12.7 | 11.8 | 10.8 | guide |  |
| 224 | Magister's Gloves (16684) | 7.5 |  |  | 0.6 | 8.2 | 9.4 | 7.8 | 9.5 | 8.2 | 8.8 | 7.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Devout Gloves (16692) | 7.5 |  |  | 0.6 | 8.2 | 9.4 | 7.8 | 9.5 | 8.2 | 8.8 | 7.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 234 | Wildheart Gloves (16717) | 4.6 |  |  | 2.4 | 7.0 | 7.6 | 6.9 | 7.0 | 6.3 | 6.9 | 6.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (43 of 1789 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Fallen World Girdle (278926) | 62.0 |  |  |  | 62.0 | 72.4 | 60.8 | 63.6 | 60.5 | 69.9 | 64.8 | top, current | yes |
| 2 | Belt of Fallen Kingdoms (278513) | 53.1 |  |  |  | 53.1 | 63.5 | 52.0 | 58.6 | 48.1 | 60.4 | 52.9 | top |  |
| 3 | Cord of Ancient Burden (278497) | 48.3 |  |  |  | 48.3 | 52.9 | 47.5 | 51.7 | 50.8 | 63.0 | 53.9 | top |  |
| 4 | Shattering Star Girdle (278303) | 50.5 |  |  |  | 50.5 | 63.0 | 48.7 | 53.6 | 48.4 | 51.9 | 47.6 | top |  |
| 5 | Rootbound Girdle (278240) | 38.9 |  |  |  | 38.9 | 60.0 | 36.6 | 41.1 | 37.8 | 44.5 | 40.3 | top |  |
| 6 | Lover's Guile (278965) | 39.5 |  |  |  | 39.5 | 59.3 | 37.2 | 43.9 | 41.7 | 51.1 | 44.7 | top |  |
| 7 | Valiant's Waistguard (272403) | 48.9 |  |  |  | 48.9 | 52.1 | 48.1 | 53.4 | 48.8 | 58.5 | 52.0 | top, guide |  |
| 8 | Girdle of the Drowned (278424) | 37.1 |  |  |  | 37.1 | 56.6 | 35.0 | 39.1 | 34.9 | 40.4 | 38.1 | top |  |
| 9 | Brigam Girdle (13142) | 36.7 |  |  |  | 36.7 | 56.3 | 34.5 | 39.3 | 35.0 | 40.4 | 37.7 | top, guide |  |
| 10 | Waistguard of Heroism (226866) | 44.5 |  |  | 3.6 | 48.1 | 54.6 | 47.1 | 50.7 | 46.6 | 53.8 | 49.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Warbelt of the Wildlord (279497) | 37.8 |  |  |  | 37.8 | 54.3 | 35.9 | 40.5 | 36.2 | 41.3 | 38.9 | top |  |
| 12 | Darklash Girdle (278951) | 45.3 |  |  |  | 45.3 | 46.9 | 44.5 | 49.5 | 46.6 | 52.7 | 45.2 | top |  |
| 13 | Belt of Heroism (226864) | 40.7 |  |  | 3.6 | 44.3 | 48.5 | 43.5 | 47.9 | 42.9 | 49.1 | 45.2 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 14 | Frost Giant Belt (279517) | 44.9 |  |  |  | 44.9 | 49.0 | 44.2 | 46.1 | 41.8 | 44.3 | 41.7 | top |  |
| 15 | Blackmaw Chain Belt (280067) | 36.6 |  |  |  | 36.6 | 39.5 | 35.9 | 40.6 | 36.5 | 48.7 | 40.1 | top |  |
| 16 | Belt of Valor (16736) | 40.0 |  |  | 3.1 | 43.1 | 48.3 | 42.4 | 45.0 | 41.7 | 48.7 | 44.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Worldbreaker Belt (278989) | 42.5 |  |  |  | 42.5 | 47.0 | 41.8 | 43.5 | 38.8 | 42.5 | 40.6 | top |  |
| 18 | Handcrafted Mastersmith Girdle (13502) | 42.2 |  |  |  | 42.2 | 46.6 | 41.4 | 45.1 | 39.9 | 46.5 | 42.7 | top, guide |  |
| 19 | Belt of Endless Marches (278256) | 36.1 |  |  |  | 36.1 | 37.4 | 35.5 | 40.4 | 37.7 | 46.4 | 39.7 | top |  |
| 20 | Waistguard of the Inexorable (278944) | 40.6 |  |  |  | 40.6 | 46.1 | 39.6 | 43.5 | 37.5 | 42.0 | 39.7 | top |  |
| 21 | Moonsplitter Cord (278308) | 32.4 |  |  |  | 32.4 | 46.0 | 30.9 | 33.7 | 34.8 | 41.5 | 35.0 | top |  |
| 22 | Primeval Beast Girdle (278393) | 38.1 |  |  |  | 38.1 | 44.8 | 37.1 | 39.9 | 36.2 | 42.0 | 38.0 | top |  |
| 23 | Sentinel's Waistguard (250572) | 38.2 |  |  |  | 38.2 | 44.8 | 37.4 | 39.1 | 36.4 | 42.8 | 39.1 | top, guide |  |
| 24 | Defiler's Plate Girdle (20204) | 38.8 |  |  | 2.0 | 40.8 | 44.1 | 40.2 | 41.7 | 38.2 | 40.0 | 37.5 | top |  |
| 25 | Deathbone Girdle (14620) | 33.1 |  |  | 4.3 | 37.4 | 43.6 | 36.6 | 38.6 | 36.0 | 41.5 | 37.8 | top |  |
| 27 | Officer's Waistguard (250571) | 37.1 |  |  |  | 37.1 | 40.7 | 36.3 | 40.4 | 36.0 | 41.8 | 38.0 | top, guide |  |
| 28 | Waistguard of Hidden Splendor (278916) | 39.6 |  |  |  | 39.6 | 41.6 | 39.1 | 39.2 | 37.2 | 36.5 | 33.0 | top |  |
| 31 | Winterhide Cinch (278616) | 40.8 |  |  |  | 40.8 | 38.2 | 40.7 | 34.4 | 27.4 | 36.4 | 29.8 | top |  |
| 33 | Bloodmail Belt (14614) | 30.9 |  |  | 3.5 | 34.4 | 36.9 | 33.8 | 37.6 | 34.3 | 39.7 | 35.9 | set partner |  |
| 35 | Omokk's Girth Restrainer (13959) | 36.0 |  |  |  | 36.0 | 39.0 | 35.4 | 36.8 | 33.6 | 35.1 | 32.7 | guide |  |
| 39 | Lightforge Belt (16723) | 26.7 |  |  | 0.6 | 27.4 | 38.3 | 26.1 | 28.7 | 25.4 | 29.1 | 27.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Defiler's Chain Girdle (20150) | 30.0 |  |  | 2.0 | 32.0 | 34.3 | 31.5 | 32.6 | 30.4 | 31.3 | 29.3 | set partner |  |
| 65 | Shadowcraft Belt (16713) | 25.5 |  |  | 2.4 | 27.9 | 29.4 | 27.4 | 31.1 | 28.8 | 33.9 | 29.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Girdle of Extracted Answers (276742) | 29.5 |  |  |  | 29.5 | 33.6 | 28.7 | 32.1 | 27.6 | 30.7 | 28.8 | guide |  |
| 74 | Imperial Plate Belt (12424) | 25.6 |  |  | 2.9 | 28.5 | 32.0 | 27.9 | 30.4 | 26.6 | 29.4 | 27.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 91 | Beaststalker's Belt (16680) | 23.8 |  |  | 2.4 | 26.2 | 28.0 | 25.8 | 28.3 | 25.9 | 30.3 | 27.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Defiler's Leather Girdle (20190) | 25.9 |  |  | 2.0 | 27.9 | 29.6 | 27.5 | 28.0 | 26.5 | 26.9 | 25.4 | set partner |  |
| 102 | Cadaverous Belt (14636) | 23.4 |  |  | 1.4 | 24.8 | 28.1 | 24.3 | 26.6 | 23.3 | 28.6 | 26.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 157 | Cord of Elements (16673) | 17.0 |  |  | 0.6 | 17.7 | 20.8 | 17.3 | 18.8 | 16.2 | 18.7 | 17.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Wildheart Belt (16716) | 10.0 |  |  | 2.4 | 12.4 | 14.0 | 12.0 | 13.9 | 12.1 | 13.0 | 12.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 198 | Dreadmist Belt (16702) | 8.7 |  |  | 0.6 | 9.3 | 11.2 | 8.9 | 11.1 | 9.4 | 10.4 | 9.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 212 | Magister's Belt (16685) | 6.1 |  |  | 0.6 | 6.7 | 8.1 | 6.4 | 7.8 | 6.6 | 7.4 | 6.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 218 | Devout Belt (16696) | 4.6 |  |  | 0.6 | 5.3 | 6.0 | 5.1 | 6.0 | 5.2 | 5.6 | 5.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (46 of 2136 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Legplates of Glory (280901) | 77.2 |  |  | 5.9 | 83.1 | 107.5 | 80.1 | 89.2 | 81.2 | 94.3 | 86.6 | top, current: Battlegear of Glory: 3 piece bonus not modelled |  |
| 2 | Talusguard Legplates (278920) | 88.2 |  |  |  | 88.2 | 102.6 | 87.0 | 90.1 | 83.3 | 100.0 | 91.2 | top | yes |
| 3 | Legguards of Glory (280907) | 78.0 |  |  | 5.3 | 83.4 | 98.2 | 82.0 | 88.9 | 76.4 | 93.3 | 83.8 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 4 | Mortal King Legguards (278486) | 94.4 |  |  |  | 94.4 | 94.0 | 93.8 | 87.1 | 72.8 | 94.3 | 81.3 | top |  |
| 5 | Legplates of Glory (273944) | 65.7 |  |  | 5.9 | 71.6 | 91.8 | 69.1 | 76.8 | 70.1 | 81.3 | 74.6 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 6 | Outrider's Plate Legguards (22651) | 69.4 |  |  |  | 69.4 | 91.5 | 66.7 | 72.8 | 65.8 | 72.2 | 67.2 | top |  |
| 7 | Legplates of Predatory Instinct (278411) | 59.4 |  |  |  | 59.4 | 89.3 | 56.2 | 62.5 | 55.7 | 64.4 | 60.7 | top |  |
| 8 | Legguards of Heroism (226868) | 74.0 |  |  | 3.6 | 77.6 | 89.1 | 76.3 | 80.0 | 74.6 | 84.9 | 80.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Titanic Leggings (22385) | 52.5 |  |  |  | 52.5 | 86.0 | 49.5 | 50.7 | 48.5 | 55.2 | 52.8 | top, guide |  |
| 10 | Legguards of Glory (273948) | 66.1 |  |  | 5.3 | 71.5 | 84.2 | 70.3 | 76.4 | 65.3 | 80.1 | 71.8 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 11 | Azerothium Legplates (279265) | 71.3 |  |  |  | 71.3 | 78.6 | 69.7 | 77.9 | 69.1 | 80.0 | 72.7 | top, guide |  |
| 12 | Legplates of Valor (16732) | 68.5 |  |  | 3.1 | 71.6 | 79.4 | 70.6 | 74.8 | 69.0 | 79.3 | 74.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Legplates of Vigilance (22328) | 54.2 |  |  |  | 54.2 | 78.6 | 51.7 | 55.1 | 52.3 | 62.8 | 56.7 | top, guide |  |
| 14 | Outrider's Chain Leggings (22673) | 61.6 |  |  |  | 61.6 | 78.0 | 59.3 | 66.6 | 64.0 | 75.7 | 65.1 | top |  |
| 15 | Dusksong Dungarees (278294) | 67.5 |  |  |  | 67.5 | 66.4 | 66.9 | 62.6 | 54.6 | 74.2 | 58.4 | top |  |
| 16 | Greatbear Legguards (278958) | 67.6 |  |  |  | 67.6 | 69.2 | 66.8 | 63.2 | 54.2 | 74.0 | 61.9 | top |  |
| 17 | Cloudkeeper Legplates (14554) | 64.9 |  |  |  | 64.9 | 71.1 | 63.6 | 70.6 | 63.1 | 73.8 | 66.8 | top |  |
| 18 | Warmaster Legguards (12935) | 59.7 |  |  |  | 59.7 | 69.0 | 58.7 | 64.1 | 53.0 | 72.5 | 61.5 | top |  |
| 19 | Legguards of the Last Stand (278267) | 60.0 |  |  |  | 60.0 | 71.4 | 58.3 | 64.8 | 56.1 | 68.3 | 58.4 | top |  |
| 20 | Leggings of the White Summit (278319) | 47.2 |  |  |  | 47.2 | 70.6 | 44.4 | 50.5 | 47.0 | 50.8 | 46.3 | top |  |
| 21 | Prestor's Stride (278553) | 51.3 |  |  |  | 51.3 | 70.5 | 48.9 | 57.0 | 53.1 | 63.8 | 55.7 | top |  |
| 22 | Legplates of Heroism (226859) | 58.4 |  |  | 3.6 | 62.0 | 68.1 | 61.0 | 66.0 | 58.9 | 67.7 | 63.0 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 23 | Nightsaber Leggings (279488) | 49.9 |  |  |  | 49.9 | 67.8 | 47.2 | 57.3 | 53.3 | 64.4 | 55.0 | top |  |
| 24 | Legguards of the Chromatic Defier (12903) | 53.9 |  |  |  | 53.9 | 58.6 | 52.9 | 59.6 | 55.6 | 67.1 | 57.8 | top |  |
| 25 | Outrider's Leather Pants (22740) | 56.6 |  |  |  | 56.6 | 59.1 | 55.2 | 63.4 | 59.1 | 67.1 | 57.2 | top |  |
| 26 | Wraithplate Leggings (18690) | 55.9 |  |  |  | 55.9 | 66.6 | 54.7 | 63.0 | 48.6 | 60.9 | 53.4 | top |  |
| 29 | Legplates of Reinforced Crystal (280024) | 56.2 |  |  |  | 56.2 | 62.3 | 55.0 | 59.3 | 52.8 | 56.3 | 52.2 | guide |  |
| 30 | Deathbone Legguards (14623) | 48.5 |  |  | 4.3 | 52.8 | 61.8 | 51.7 | 54.3 | 50.4 | 58.5 | 53.3 | set partner |  |
| 34 | Handcrafted Mastersmith Leggings (13498) | 58.2 |  |  |  | 58.2 | 59.0 | 57.9 | 51.5 | 40.0 | 54.9 | 48.5 | top, guide |  |
| 39 | Lightforge Legplates (16728) | 50.1 |  |  | 0.6 | 50.8 | 56.3 | 49.8 | 54.3 | 47.9 | 55.2 | 51.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Savage Gladiator Leggings (11728) | 44.8 |  |  | 2.1 | 46.9 | 50.6 | 45.9 | 52.1 | 47.2 | 55.0 | 49.0 | set partner |  |
| 52 | Blademaster Leggings (12963) | 35.3 |  |  |  | 35.3 | 52.8 | 33.9 | 34.1 | 32.4 | 46.1 | 37.7 | guide |  |
| 54 | Beaststalker's Pants (16678) | 40.1 |  |  | 2.4 | 42.5 | 44.3 | 41.9 | 46.4 | 43.2 | 52.3 | 46.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Imperial Plate Leggings (12429) | 42.9 |  |  | 2.9 | 45.7 | 51.7 | 44.7 | 48.9 | 42.5 | 47.2 | 44.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 63 | Bloodmail Legguards (14612) | 40.6 |  |  | 3.5 | 44.1 | 48.0 | 43.2 | 48.2 | 43.4 | 49.8 | 45.4 | set partner |  |
| 67 | Krol'dok Warplate Legplates (287013) | 41.9 |  |  |  | 41.9 | 49.1 | 40.9 | 44.0 | 39.8 | 46.1 | 42.1 | unvalued: set not in the sim |  |
| 74 | Shadowcraft Pants (16709) | 34.4 |  |  | 2.4 | 36.8 | 38.3 | 36.0 | 41.9 | 39.0 | 46.9 | 40.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Defias Enforcer's Legguards (276746) | 23.2 |  |  |  | 23.2 | 39.5 | 21.7 | 24.8 | 25.3 | 31.9 | 27.5 | unvalued: set not in the sim |  |
| 112 | Cadaverous Leggings (14638) | 32.0 |  |  | 1.4 | 33.4 | 38.0 | 32.6 | 36.1 | 31.5 | 37.8 | 34.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 158 | Stormshroud Pants (15057) | 28.7 |  |  | 0.6 | 29.3 | 29.6 | 29.2 | 27.8 | 27.5 | 31.0 | 25.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 172 | Magister's Leggings (16687) | 12.9 |  |  | 0.6 | 13.5 | 28.6 | 11.9 | 15.1 | 14.0 | 16.4 | 14.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Wildheart Kilt (16719) | 21.6 |  |  | 2.4 | 24.0 | 27.0 | 23.4 | 26.4 | 23.1 | 25.3 | 23.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 192 | Kilt of Elements (16668) | 18.6 |  |  | 0.6 | 19.3 | 22.9 | 18.7 | 20.6 | 17.4 | 20.2 | 18.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 218 | Dreadmist Leggings (16699) | 13.2 |  |  | 0.6 | 13.8 | 16.0 | 13.2 | 16.4 | 13.9 | 15.0 | 13.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Devout Skirt (16694) | 11.2 |  |  | 0.6 | 11.9 | 13.7 | 11.3 | 13.9 | 11.9 | 12.8 | 11.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | The Postmaster's Trousers (13389) | 11.2 |  |  | 0.1 | 11.3 | 13.1 | 10.8 | 13.3 | 11.3 | 12.2 | 10.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |

## feet (46 of 1791 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Monolith Sabatons (278439) | 53.2 |  |  |  | 53.2 | 78.1 | 51.0 | 53.3 | 50.7 | 61.2 | 55.7 | top |  |
| 2 | Sabatons of Glory (280906) | 66.6 |  |  | 5.3 | 71.9 | 77.1 | 71.0 | 67.2 | 57.8 | 73.9 | 65.3 | top, current: Battleplate of Glory: 3 piece bonus not modelled | yes |
| 3 | Battleboots of Heroism (226857) | 45.4 |  |  | 3.6 | 49.1 | 69.8 | 46.7 | 52.0 | 46.5 | 52.9 | 49.9 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Sabatons of Heroism (226871) | 47.4 |  |  | 3.6 | 51.0 | 68.4 | 48.8 | 54.7 | 49.0 | 55.6 | 51.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Sabatons of Glory (273951) | 57.2 |  |  | 5.3 | 62.5 | 66.9 | 61.8 | 58.6 | 50.2 | 64.0 | 56.6 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 6 | Greaves of Glory (280900) | 55.1 |  |  | 5.9 | 61.1 | 66.9 | 60.1 | 63.3 | 57.5 | 61.2 | 57.6 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 7 | Ashleaf Treads (278409) | 40.2 |  |  |  | 40.2 | 64.3 | 37.6 | 42.7 | 40.5 | 47.8 | 43.2 | top |  |
| 8 | Earthshaker Sabatons (278961) | 62.6 |  |  |  | 62.6 | 62.3 | 62.2 | 54.4 | 41.1 | 58.8 | 50.1 | top |  |
| 9 | Boots of Emerald Lightning (278444) | 39.7 |  |  |  | 39.7 | 59.6 | 37.4 | 43.4 | 41.0 | 50.9 | 44.4 | top |  |
| 10 | Greaves of Glory (273947) | 47.7 |  |  | 5.9 | 53.6 | 58.4 | 52.9 | 55.2 | 50.5 | 53.4 | 50.4 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 11 | Rootbreaker Boots (278214) | 51.5 |  |  |  | 51.5 | 56.7 | 50.5 | 55.5 | 49.8 | 58.2 | 53.0 | top |  |
| 12 | Pulsewalker Boots (278919) | 46.1 |  |  |  | 46.1 | 47.4 | 45.3 | 49.9 | 47.3 | 53.9 | 46.3 | top |  |
| 13 | Stillwater Striders (278930) | 43.9 |  |  |  | 43.9 | 44.6 | 43.0 | 48.6 | 46.3 | 52.8 | 44.6 | top |  |
| 14 | Summitrider Footpads (278274) | 21.7 |  |  |  | 21.7 | 52.5 | 18.5 | 23.8 | 22.5 | 27.1 | 24.4 | top |  |
| 15 | Defiler's Plate Greaves (20208) | 43.5 |  |  | 2.0 | 45.5 | 49.8 | 44.7 | 48.9 | 43.8 | 50.8 | 46.5 | top |  |
| 16 | Bloodmail Boots (14616) | 29.7 |  |  | 3.5 | 33.2 | 50.5 | 31.3 | 35.2 | 32.9 | 39.0 | 35.7 | top |  |
| 17 | Grimy Metal Boots (18521) | 44.3 |  |  |  | 44.3 | 50.3 | 43.6 | 45.8 | 39.3 | 50.0 | 45.0 | top, guide |  |
| 18 | Boots of Valor (16734) | 41.6 |  |  | 3.1 | 44.7 | 50.2 | 43.6 | 48.4 | 43.0 | 48.7 | 44.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Foreststalker Treads (278480) | 42.1 |  |  |  | 42.1 | 43.4 | 41.1 | 46.8 | 44.2 | 49.5 | 41.9 | top |  |
| 20 | Drudge Boots (21532) | 40.5 |  |  |  | 40.5 | 44.3 | 39.6 | 45.9 | 42.1 | 49.4 | 43.3 | top |  |
| 21 | Ribsteel Footguards (13259) | 44.1 |  |  |  | 44.1 | 48.9 | 43.0 | 48.4 | 42.7 | 49.1 | 44.5 | top, guide |  |
| 22 | Depleted Thorium Sabatons (279263) | 42.9 |  |  |  | 42.9 | 49.0 | 41.7 | 46.5 | 39.9 | 44.5 | 41.7 | top |  |
| 23 | Boots of Hidden Tracks (278503) | 37.0 |  |  |  | 37.0 | 38.0 | 36.2 | 42.3 | 39.6 | 48.7 | 41.1 | top |  |
| 24 | Shalehusk Boots (11787) | 39.9 |  |  |  | 39.9 | 45.9 | 39.2 | 42.0 | 35.6 | 48.2 | 41.0 | top |  |
| 25 | Direclaw Greaves (278459) | 43.9 |  |  |  | 43.9 | 47.6 | 43.5 | 43.2 | 39.4 | 42.3 | 40.6 | top |  |
| 27 | Defiler's Lamellar Greaves (20181) | 40.9 |  |  |  | 40.9 | 44.7 | 40.2 | 43.7 | 39.0 | 45.9 | 42.0 | top |  |
| 28 | Deathbone Sabatons (14621) | 34.8 |  |  | 4.3 | 39.2 | 45.6 | 38.5 | 39.6 | 37.1 | 43.2 | 39.6 | set partner |  |
| 30 | Sapphiron's Scale Boots (13070) | 41.1 |  |  |  | 41.1 | 45.5 | 40.2 | 44.5 | 39.3 | 45.5 | 41.6 | top, guide |  |
| 35 | Windreaver Greaves (13967) | 27.7 |  |  |  | 27.7 | 43.1 | 26.1 | 29.3 | 28.7 | 36.9 | 32.1 | guide |  |
| 36 | Savage Gladiator Greaves (11731) | 34.4 |  |  | 2.1 | 36.5 | 39.2 | 35.8 | 40.4 | 36.7 | 43.0 | 38.3 | set partner |  |
| 39 | Beaststalker's Boots (16675) | 32.1 |  |  | 2.4 | 34.5 | 36.1 | 33.9 | 38.3 | 35.5 | 42.7 | 37.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Lightforge Boots (16725) | 35.8 |  |  | 0.6 | 36.4 | 41.6 | 35.5 | 39.6 | 34.0 | 37.9 | 35.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Defiler's Chain Greaves (20154) | 32.9 |  |  | 2.0 | 34.9 | 37.6 | 34.0 | 39.2 | 35.4 | 41.4 | 36.3 | set partner |  |
| 45 | Furbolg Berserker's Boots (287033) | 41.2 |  |  |  | 41.2 | 39.4 | 41.4 | 32.4 | 23.5 | 36.8 | 31.8 | top, guide |  |
| 54 | Shadowcraft Boots (16711) | 27.2 |  |  | 2.4 | 29.6 | 34.8 | 28.6 | 33.2 | 31.5 | 38.5 | 33.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Imperial Plate Boots (12426) | 31.2 |  |  | 2.9 | 34.0 | 38.4 | 33.3 | 36.2 | 31.5 | 35.0 | 33.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 59 | Defiler's Leather Boots (20186) | 30.5 |  |  | 2.0 | 32.5 | 35.2 | 31.7 | 36.4 | 32.9 | 38.1 | 33.9 | set partner |  |
| 120 | Cadaverous Walkers (14641) | 24.7 |  |  | 1.4 | 26.1 | 29.8 | 25.2 | 29.3 | 25.3 | 27.8 | 25.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 160 | Defias Enforcer's Prowlers (287021) | 20.5 |  |  |  | 20.5 | 23.6 | 19.8 | 23.0 | 19.9 | 22.0 | 20.5 | unvalued: set not in the sim |  |
| 174 | Boots of Elements (16670) | 17.3 |  |  | 0.6 | 17.9 | 19.0 | 17.7 | 18.9 | 17.3 | 21.0 | 18.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | Dreadmist Sandals (16704) | 13.7 |  |  | 0.6 | 14.3 | 16.6 | 13.7 | 17.2 | 14.7 | 15.7 | 13.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 206 | Wildheart Boots (16715) | 11.6 |  |  | 2.4 | 14.0 | 15.8 | 13.5 | 15.7 | 13.7 | 14.7 | 13.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 215 | The Postmaster's Treads (13391) | 11.8 |  |  | 0.1 | 11.9 | 13.8 | 11.3 | 14.3 | 12.1 | 13.0 | 11.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 228 | Devout Sandals (16691) | 8.4 |  |  | 0.6 | 9.1 | 10.5 | 8.7 | 10.6 | 9.1 | 9.8 | 8.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Stormcloth Boots (10039) | 8.5 |  |  |  | 8.5 | 9.9 | 8.1 | 10.2 | 8.6 | 9.3 | 8.2 | unvalued: set not in the sim |  |
| 234 | Magister's Boots (16682) | 7.1 |  |  | 0.6 | 7.8 | 8.9 | 7.5 | 9.0 | 7.7 | 8.3 | 7.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (41 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Basaltus' Seal (278269) | 39.2 |  |  |  | 39.2 | 45.5 | 38.6 | 40.0 | 39.9 | 45.9 | 42.9 | top, current | yes |
| 2 | Band of Fallen Ambition (280212) | 21.3 |  |  |  | 21.3 | 44.9 | 19.2 | 22.0 | 22.9 | 30.1 | 26.8 | top |  |
| 3 | Gloomrunner's Ring (278426) | 21.1 |  |  |  | 21.1 | 44.0 | 18.6 | 23.9 | 23.7 | 30.0 | 25.5 | top, current | yes |
| 4 | The Uncertain Circle (278945) | 35.5 |  |  |  | 35.5 | 31.4 | 35.3 | 31.6 | 25.2 | 39.6 | 30.3 | top |  |
| 5 | Warden's Signet of Ferocity (275981) | 18.5 |  |  |  | 18.5 | 35.6 | 16.7 | 20.2 | 18.9 | 22.2 | 20.7 | top |  |
| 6 | Ring of Last Light (278311) | 21.7 |  |  |  | 21.7 | 34.3 | 20.3 | 22.2 | 22.0 | 22.7 | 20.5 | top |  |
| 7 | Don Julio's Band (19325) | 18.9 |  |  |  | 18.9 | 34.2 | 17.3 | 19.1 | 19.6 | 20.3 | 18.0 | top, guide |  |
| 8 | Warden's Signet of Vigilance (275984) | 33.3 |  |  |  | 33.3 | 32.2 | 33.0 | 26.3 | 20.0 | 33.0 | 25.2 | top, guide |  |
| 9 | Watcher's Signet of Ferocity (275976) | 16.2 |  |  |  | 16.2 | 33.0 | 14.5 | 17.7 | 16.6 | 19.7 | 18.3 | top |  |
| 10 | Cutthroat's Signet (272408) | 17.6 |  |  |  | 17.6 | 32.6 | 15.9 | 19.9 | 19.9 | 25.4 | 21.4 | top, guide |  |
| 11 | Band of the Better Half (284716) | 32.3 |  |  |  | 32.3 | 28.0 | 32.5 | 23.3 | 14.8 | 28.0 | 21.7 | top |  |
| 12 | Ring of Root and Star (278506) | 32.1 |  |  |  | 32.1 | 29.4 | 32.1 | 24.2 | 16.9 | 29.9 | 22.7 | top |  |
| 13 | Watcher's Signet of Vigilance (275980) | 31.3 |  |  |  | 31.3 | 29.9 | 31.2 | 23.8 | 17.9 | 30.8 | 23.3 | top |  |
| 14 | Nordrassil's Ward (279518) | 26.0 |  |  |  | 26.0 | 30.8 | 25.2 | 27.8 | 26.1 | 30.2 | 26.9 | top |  |
| 15 | Tracker's Signet of Ferocity (275972) | 13.8 |  |  |  | 13.8 | 30.2 | 12.1 | 14.9 | 14.2 | 17.0 | 15.8 | top |  |
| 16 | Tracker's Signet of Vigilance (275975) | 29.1 |  |  |  | 29.1 | 27.3 | 29.1 | 21.5 | 15.6 | 28.2 | 21.0 | top |  |
| 17 | Initiate's Signet of Ferocity (275968) | 12.3 |  |  |  | 12.3 | 28.5 | 10.7 | 13.3 | 12.8 | 15.4 | 14.3 | top |  |
| 18 | Signet of Darkhallow (278981) | 8.5 |  |  |  | 8.5 | 28.4 | 6.5 | 9.5 | 9.3 | 12.6 | 10.4 | top |  |
| 19 | Band of the Bound Wyrm (278395) | 7.7 |  |  |  | 7.7 | 27.7 | 5.7 | 8.4 | 8.7 | 11.1 | 9.8 | top |  |
| 20 | Venomvessel Ring (280015) | 9.3 |  |  |  | 9.3 | 26.6 | 7.5 | 10.6 | 10.3 | 12.5 | 11.0 | top, guide |  |
| 21 | Myrmidon's Signet (2246) | 21.8 |  |  |  | 21.8 | 23.8 | 21.1 | 25.4 | 22.7 | 25.9 | 22.8 | top, guide |  |
| 22 | Drakeclaw Band of Eluding (10795, suffix 1769) | 16.5 |  |  |  | 16.5 | 18.2 | 16.4 | 16.9 | 16.4 | 25.9 | 20.0 | top |  |
| 22 | Drakeclaw Band of the Monkey (10795, suffix 609) | 16.7 |  |  |  | 16.7 | 18.3 | 16.3 | 18.7 | 18.2 | 22.4 | 18.8 | top |  |
| 23 | Initiate's Signet of Vigilance (275971) | 25.7 |  |  |  | 25.7 | 23.1 | 25.8 | 17.5 | 12.0 | 24.0 | 17.5 | top |  |
| 24 | Blackstone Ring (17713) | 9.7 |  |  |  | 9.7 | 25.5 | 8.2 | 10.0 | 10.0 | 12.5 | 11.8 | guide |  |
| 25 | Legionnaire's Band (19510) | 19.4 |  |  |  | 19.4 | 20.3 | 19.0 | 21.9 | 20.3 | 24.2 | 21.2 | top |  |
| 27 | Innervating Band (18701) | 17.1 |  |  |  | 17.1 | 17.5 | 16.7 | 20.2 | 19.0 | 23.3 | 19.3 | top |  |
| 28 | Ezra's Seal of Authenticity (276396) | 18.4 |  |  |  | 18.4 | 21.4 | 17.9 | 20.0 | 18.1 | 23.1 | 19.6 | top, guide |  |
| 29 | Prismatic Band of Eluding (12017, suffix 1772) | 13.8 |  |  |  | 13.8 | 14.5 | 13.8 | 15.0 | 13.8 | 22.3 | 16.9 | top |  |
| 30 | Ring of Awareness (272409) | 18.1 |  |  |  | 18.1 | 21.7 | 17.7 | 18.3 | 18.4 | 22.1 | 19.5 | top |  |
| 31 | Magma Forged Band (22255) | 17.0 |  |  |  | 17.0 | 17.6 | 16.6 | 19.5 | 18.2 | 22.0 | 18.9 | top |  |
| 32 | Nighthunt Signet (278547) | 17.7 |  |  |  | 17.7 | 18.8 | 17.3 | 20.4 | 18.7 | 21.9 | 19.1 | top |  |
| 33 | Rune Band of Wizardry (22339) | 6.3 |  |  |  | 6.3 | 21.9 | 4.8 | 7.1 | 7.4 | 9.3 | 7.8 | guide |  |
| 35 | Sawyer Family Seal (276333) | 18.0 |  |  |  | 18.0 | 20.7 | 17.7 | 19.0 | 18.6 | 20.8 | 19.5 | top |  |
| 37 | Band of Flesh (13373) | 17.4 |  |  |  | 17.4 | 19.6 | 16.8 | 20.5 | 17.9 | 19.9 | 17.6 | top, guide |  |
| 42 | Ring of Violet Diamonds (278921) | 19.5 |  |  |  | 19.5 | 14.8 | 19.9 | 10.6 | 4.8 | 15.2 | 10.8 | top |  |
| 55 | Band of the Ogre King (18522) | 15.4 |  |  |  | 15.4 | 17.4 | 14.9 | 17.6 | 15.3 | 16.7 | 15.5 | guide |  |
| 57 | Signet of the Soulless Rider (284102) | 7.8 |  |  | 1.2 | 9.0 | 16.9 | 8.4 | 8.8 | 8.7 | 10.3 | 10.3 | set partner |  |
| 65 | Painweaver Band (13098) | 16.0 |  |  |  | 16.0 | 16.4 | 15.6 | 16.6 | 16.1 | 15.1 | 13.3 | guide |  |
| 139 | The Postmaster's Seal (13392) | 3.9 |  |  | 0.1 | 4.0 | 4.7 | 3.8 | 5.0 | 4.3 | 4.5 | 3.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 157 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (65 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Royal Seal of Eldre'Thalas (18466) | 27.1 |  |  |  | 27.1 | 31.3 | 27.1 | 26.1 | 27.9 | 32.1 | 31.2 | top, current | yes |
| 2 | Darkmoon Card: Heroism (19287) | 0.0 | 26.3 |  |  | 26.3 | 26.3 | 26.3 | 26.3 | 26.3 | 26.3 | 26.3 | top, current | yes |
| 3 | Frostwolf Insignia Rank 6 (17909) | 14.2 |  |  |  | 14.2 | 16.4 | 14.2 | 14.6 | 12.3 | 24.6 | 17.4 | top, unvalued: unmodelled use |  |
| 4 | Onyxia Blood Talisman (18406) | 15.7 |  |  |  | 15.7 | 23.3 | 15.7 | 17.2 | 13.6 | 20.6 | 16.0 | top |  |
| 5 | Adaptive Combat Assistant (272437) | 15.5 | 3.4 |  |  | 18.9 | 13.2 | 19.4 | 9.1 | 3.2 | 13.9 | 9.0 | top, guide |  |
| 6 | The Hanging Thread (278939) | 14.6 |  |  |  | 14.6 | 19.4 | 14.2 | 15.3 | 14.6 | 17.7 | 15.2 | top |  |
| 7 | Seed of Eternity (278208) | 15.0 |  |  |  | 15.0 | 18.6 | 14.6 | 15.1 | 15.6 | 19.2 | 16.4 | top |  |
| 8 | Prism of Duality (278304) | 2.3 | -0.9 |  |  | 1.3 | 19.0 | -0.2 | 0.7 | 1.9 | 3.9 | 3.5 | top |  |
| 9 | Left Tusk of Umbrinoth (278990) | 2.1 |  |  |  | 2.1 | 18.2 | 0.7 | 1.5 | 2.6 | 4.4 | 4.0 | top |  |
| 10 | Smolderweb's Eye (13213) | 2.3 |  |  |  | 2.3 | 17.1 | 1.0 | 1.8 | 2.9 | 4.6 | 4.2 | top, guide |  |
| 11 | Right Tusk of Umbrinoth (280573) | 15.5 |  |  |  | 15.5 | 9.8 | 16.0 | 5.7 | -0.2 | 10.5 | 5.6 | top |  |
| 12 | Defender's Grip Stabilizer (272440) | 10.9 |  |  |  | 10.9 | 14.1 | 10.9 | 8.9 | 11.3 | 15.3 | 13.1 | top, guide |  |
| 13 | Rune of the Guard Captain (19120) | 4.0 |  |  |  | 4.0 | 14.6 | 3.1 | 3.6 | 4.1 | 5.6 | 5.6 | top, guide |  |
| 14 | Smotts' Compass (4130) | 7.1 |  |  |  | 7.1 | 8.2 | 7.1 | 7.3 | 6.1 | 12.3 | 8.7 | top, guide |  |
| 15 | Mark of Tyranny (13966) | 7.1 |  |  |  | 7.1 | 8.2 | 7.1 | 7.3 | 6.1 | 12.3 | 8.7 | top, guide |  |
| 16 | Frostwolf Insignia Rank 3 (17906) | 7.1 |  |  |  | 7.1 | 8.2 | 7.1 | 7.3 | 6.1 | 12.3 | 8.7 | top, unvalued: unmodelled use |  |
| 17 | Frostwolf Insignia Rank 4 (17907) | 7.1 |  |  |  | 7.1 | 8.2 | 7.1 | 7.3 | 6.1 | 12.3 | 8.7 | top, unvalued: unmodelled use |  |
| 18 | Frostwolf Insignia Rank 5 (17908) | 7.1 |  |  |  | 7.1 | 8.2 | 7.1 | 7.3 | 6.1 | 12.3 | 8.7 | top, unvalued: unmodelled use |  |
| 19 | Arena Grand Master (19024) | 7.1 |  |  |  | 7.1 | 8.2 | 7.1 | 7.3 | 6.1 | 12.3 | 8.7 | top, guide: unmodelled use |  |
| 20 | Inverted Stopwatch (278975) | 7.1 |  |  |  | 7.1 | 8.7 | 7.1 | 0.7 | 1.1 | 11.4 | 5.7 | top |  |
| 21 | Shen'dralar Relic (277559) | 7.5 |  |  |  | 7.5 | 10.9 | 7.2 | 8.8 | 8.6 | 9.5 | 7.2 | top |  |
| 22 | Relentless Raider's Seal (272060) | 7.5 |  |  |  | 7.5 | 10.0 | 7.1 | 9.0 | 8.3 | 9.0 | 7.2 | top |  |
| 23 | Defiler's Talisman (20072) | 7.9 |  |  |  | 7.9 | 9.2 | 7.4 | 9.9 | 8.4 | 8.9 | 7.6 | top, unvalued: unmodelled use |  |
| 24 | Demon's Blood (10779) | 5.6 |  |  |  | 5.6 | 9.6 | 5.6 | 4.2 | 5.9 | 8.9 | 6.4 | top |  |
| 25 | The Lion Horn of Stormwind (14557) | 6.7 |  |  |  | 6.7 | 8.7 | 6.7 | 5.5 | 6.9 | 9.4 | 8.0 | top, guide |  |
| 26 | Scalding Flamehoof (280074) | 7.6 |  |  |  | 7.6 | 8.0 | 7.4 | 8.7 | 8.0 | 9.4 | 8.2 | top, guide |  |
| 27 | Cannonball Runner (13382) | 0.9 |  |  |  | 0.9 | 8.3 | 0.3 | 0.7 | 1.2 | 2.0 | 1.8 | top, guide |  |
| 28 | Defiler's Talisman (21115) | 6.6 |  |  |  | 6.6 | 7.7 | 6.2 | 8.2 | 7.0 | 7.4 | 6.3 | top, unvalued: unmodelled use |  |
| 29 | Darkspear Voodoo Seal (272061) | 6.6 |  |  |  | 6.6 | 7.7 | 6.2 | 8.2 | 7.0 | 7.4 | 6.3 | top |  |
| 30 | Blackhand's Breadth (13965) | 7.8 |  |  |  | 7.8 | 6.9 | 7.8 | 6.9 | 7.8 | 6.1 | 5.0 | top, guide |  |
| 31 | Guardian Talisman (1490) | 5.9 |  |  |  | 5.9 | 6.9 | 5.6 | 7.4 | 6.3 | 6.6 | 5.7 | top |  |
| 32 | Force of Will (11810) | 3.4 | 2.6 |  |  | 6.0 | 7.0 | 6.0 | 5.4 | 6.1 | 7.3 | 6.7 | guide |  |
| 33 | Behemoth Bones (280065) | 6.6 |  |  |  | 6.6 | 7.3 | 6.6 | 6.3 | 5.9 | 6.9 | 7.3 | top, guide |  |
| 35 | Ultra-Flash Shadow Reflector (18639) | 3.0 |  |  |  | 3.0 | 7.0 | 3.0 | 1.9 | 3.3 | 5.6 | 3.2 | unvalued: unmodelled use |  |
| 39 | Hand of Justice (11815) | 2.3 | 4.1 |  |  | 6.4 | 6.6 | 6.4 | 6.3 | 6.1 | 6.5 | 6.6 | top, guide |  |
| 40 | Darkmoon Card: Maelstrom (19289) | 0.0 | 6.5 |  |  | 6.5 | 6.5 | 6.5 | 6.5 | 6.5 | 6.5 | 6.5 | top, guide |  |
| 41 | Counterattack Lodestone (18537) | 5.8 |  |  |  | 5.8 | 6.5 | 5.8 | 5.6 | 5.2 | 6.1 | 6.5 | guide |  |
| 45 | Glimmering Mithril Insignia (10418) | 4.4 |  |  |  | 4.4 | 5.0 | 4.3 | 4.4 | 3.8 | 4.3 | 4.2 | unvalued: unmodelled use |  |
| 47 | Heart of Wyrmthalak (22321) | 0.3 | 3.2 |  |  | 3.4 | 4.7 | 3.4 | 3.4 | 3.7 | 2.9 | 3.1 | guide |  |
| 55 | Hyper-Radiant Flame Reflector (18638) | 0.4 |  |  |  | 0.4 | 2.2 | 0.4 | 0.3 | 0.8 | -0.3 | -0.0 | unvalued: unmodelled use |  |
| 63 | Heart of Noxxion (17744) | 0.9 |  |  |  | 0.9 | 1.3 | 0.9 | 1.0 | 1.2 | 1.5 | 1.2 | unvalued: unmodelled use |  |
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

## mainhand (44 of 762 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Secare'alas, Edge of Shattering Skies (278461) | 7.7 | 10.4 |  |  | 18.1 | 38.1 | 16.2 | 18.8 | 19.1 | 21.5 | 20.3 | top, current | yes |
| 2 | Amalgamation Splitter (280207) | 16.4 | 8.6 | -0.7 |  | 24.2 | 24.6 | 23.7 | 27.2 | 26.0 | 30.0 | 26.2 | top |  |
| 3 | Quel'Serrar (18348) | 8.5 | 16.7 | -8.5 |  | 16.7 | 18.2 | 16.2 | 18.9 | 17.2 | 17.8 | 16.4 | top, guide |  |
| 4 | Yjn'raathma, Sword of the Still Wind (278224) | 11.2 | 3.4 | -15.2 |  | -0.6 | 16.0 | -2.2 | 0.6 | 1.0 | 4.8 | 2.4 | top |  |
| 5 | Edge of Obsession (278670) | 14.4 |  | -4.8 |  | 9.6 | 9.7 | 9.3 | 12.1 | 11.3 | 15.1 | 11.7 | top |  |
| 6 | Alcor's Sunrazor (14555) | 0.2 | 12.2 | -1.5 |  | 10.9 | 11.9 | 10.9 | 10.8 | 11.1 | 10.5 | 10.6 | top |  |
| 7 | Iceblade Hacker (13952) | 0.0 | 76.0 | -67.4 |  | 8.7 | 8.7 | 8.7 | 8.7 | 8.7 | 8.7 | 8.7 | top, guide |  |
| 8 | Greenhammer (279261) | 15.7 |  | -23.1 |  | -7.4 | 8.3 | -9.2 | -5.0 | -5.6 | -1.4 | -4.6 | top, guide |  |
| 9 | Ironwood Blade (279259) | 13.7 |  | -24.7 |  | -11.0 | 5.3 | -12.8 | -9.5 | -10.4 | -7.8 | -9.3 | top, guide |  |
| 10 | Sacred Glade Talwar (278447) | 14.9 |  | -13.6 |  | 1.3 | 1.9 | 1.1 | 3.1 | 2.0 | 5.2 | 2.9 | top |  |
| 11 | Stormwraith's Talon (278220) | 31.1 |  | -27.1 |  | 4.0 | -1.1 | 4.0 | -3.7 | -10.6 | 1.2 | -6.6 | top |  |
| 12 | Felstriker (12590) | 0.0 | 12.1 | -11.8 |  | 0.2 | 0.2 | 0.2 | 0.2 | 0.2 | 0.2 | 0.2 | top, guide |  |
| 13 | Scout's Blade (19542) | 13.0 |  | -18.6 |  | -5.6 | -5.6 | -5.9 | -3.3 | -4.0 | -0.5 | -3.6 | top |  |
| 14 | Flurry Axe (871) | 0.0 | 35.8 | -36.3 |  | -0.5 | -0.5 | -0.5 | -0.5 | -0.5 | -0.5 | -0.5 | top |  |
| 15 | Beastbreaker (278222) | 8.1 |  | -10.3 |  | -2.2 | -1.0 | -2.5 | -1.2 | -2.3 | -1.5 | -2.0 | top |  |
| 16 | Shadowblade (2163) | 5.6 | 13.0 | -34.8 |  | -16.1 | -1.7 | -17.4 | -16.1 | -15.1 | -12.2 | -13.6 | top |  |
| 17 | Bone Slicing Hatchet (18737) | 13.0 |  | -20.0 |  | -7.0 | -7.0 | -7.3 | -4.8 | -5.5 | -1.9 | -5.1 | top |  |
| 18 | Well Balanced Axe (18347) | 14.1 |  | -21.2 |  | -7.1 | -6.6 | -7.5 | -4.4 | -5.6 | -2.4 | -5.6 | top |  |
| 19 | Ironfoe (11684) | 0.0 | 32.4 | -36.0 |  | -3.6 | -3.6 | -3.6 | -3.6 | -3.6 | -3.6 | -3.6 | top, guide |  |
| 20 | Pip's Skinner (12709) | 3.9 |  | -8.6 |  | -4.7 | -4.3 | -4.7 | -4.9 | -5.1 | -4.5 | -4.3 | top |  |
| 21 | Riftbite (278665) | 0.0 |  | -5.0 |  | -5.0 | -5.0 | -5.0 | -5.0 | -5.0 | -5.0 | -5.0 | top |  |
| 22 | Tooth of the Matriarch (280021) | 11.9 |  | -21.3 |  | -9.4 | -10.0 | -9.4 | -8.7 | -8.1 | -6.3 | -9.0 | top |  |
| 24 | Bonescraper (13368) | 5.8 |  | -14.1 |  | -8.3 | -7.6 | -8.3 | -8.5 | -8.9 | -8.0 | -7.6 | top |  |
| 25 | Hedgecutter (18498) | 9.7 | 3.8 | -23.1 |  | -9.6 | -8.1 | -10.0 | -7.7 | -9.3 | -8.6 | -9.7 | top |  |
| 27 | Mirah's Song (15806) | 11.1 |  | -22.7 |  | -11.5 | -11.5 | -11.6 | -10.6 | -11.0 | -8.1 | -9.9 | guide |  |
| 29 | Eskhandar's Right Claw (18203) | 0.0 | 7.6 | -18.0 | 1.4 | -9.0 | -9.0 | -9.0 | -9.0 | -9.0 | -9.0 | -9.0 | top |  |
| 32 | Scaleguard Scimitar (280022) | 18.3 |  | -31.1 |  | -12.7 | -10.1 | -13.0 | -11.9 | -12.6 | -10.2 | -11.1 | guide |  |
| 40 | Talon of Tor'Rel (280012) | 6.4 |  | -22.2 |  | -15.8 | -14.9 | -16.0 | -15.1 | -16.0 | -15.3 | -15.6 | guide |  |
| 48 | Julie's Dagger (6660) | 0.0 |  | -16.9 |  | -16.9 | -16.9 | -16.9 | -16.9 | -16.9 | -16.9 | -16.9 | unvalued: unmodelled chance on hit |  |
| 51 | Cinderedge Crescent (280029) | 13.2 |  | -31.6 |  | -18.4 | -17.4 | -18.8 | -17.3 | -18.3 | -18.3 | -19.7 | guide |  |
| 60 | Silent Fang (13953) | 0.0 |  | -19.5 |  | -19.5 | -19.5 | -19.5 | -19.5 | -19.5 | -19.5 | -19.5 | unvalued: unmodelled chance on hit |  |
| 78 | Thrash Blade (17705) | 0.0 | 31.2 | -54.9 |  | -23.7 | -23.7 | -23.7 | -23.7 | -23.7 | -23.7 | -23.7 | guide |  |
| 86 | Krol Blade (2244) | 14.5 |  | -40.2 |  | -25.7 | -25.6 | -25.9 | -25.7 | -25.7 | -26.9 | -28.4 | guide |  |
| 91 | Blade of Senseless Slaughter (284101) | 11.7 |  | -41.4 | 1.2 | -28.5 | -27.7 | -28.7 | -27.2 | -28.4 | -26.5 | -27.7 | set partner |  |
| 110 | Dal'Rend's Sacred Charge (12940) | 9.7 |  | -40.1 |  | -30.4 | -31.0 | -30.4 | -31.2 | -30.5 | -32.0 | -33.0 | guide |  |
| 120 | Fist of Stone (17733) | 7.2 |  | -40.7 |  | -33.5 | -32.3 | -33.9 | -31.6 | -33.0 | -32.6 | -33.7 | unvalued: unmodelled chance on hit |  |
| 123 | Enchanted Azsharite Felbane Dagger (10697) | 3.5 |  | -35.6 |  | -32.1 | -31.7 | -32.1 | -32.3 | -32.5 | -32.0 | -31.7 | unvalued: unmodelled use |  |
| 132 | Hurd Smasher (13198) | 0.0 |  | -33.7 |  | -33.7 | -33.7 | -33.7 | -33.7 | -33.7 | -33.7 | -33.7 | unvalued: unmodelled chance on hit |  |
| 148 | Fist of the Damned (10804) | 1.7 |  | -38.1 |  | -36.4 | -35.9 | -36.4 | -36.7 | -36.4 | -35.7 | -36.1 | unvalued: unmodelled chance on hit |  |
| 151 | Jang'thraze the Protector (9380) | 0.0 |  | -36.4 |  | -36.4 | -36.4 | -36.4 | -36.4 | -36.4 | -36.4 | -36.4 | unvalued: unmodelled use, chance on hit |  |
| 152 | Jang'thraze the Protector (11086) | 0.0 |  | -36.4 |  | -36.4 | -36.4 | -36.4 | -36.4 | -36.4 | -36.4 | -36.4 | unvalued: unmodelled use, chance on hit |  |
| 164 | Fist of Stone (17943) | 1.8 |  | -40.9 |  | -39.2 | -38.9 | -39.2 | -39.2 | -39.4 | -39.2 | -39.2 | unvalued: unmodelled chance on hit |  |
| 208 | Demonfork (12621) | 0.0 |  | -51.6 |  | -51.6 | -51.6 | -51.6 | -51.6 | -51.6 | -51.6 | -51.6 | unvalued: unmodelled chance on hit |  |
| 233 | Serenity (12781) | 0.0 |  | -62.6 |  | -62.6 | -62.6 | -62.6 | -62.6 | -62.6 | -62.6 | -62.6 | unvalued: unmodelled chance on hit |  |

## offhand (29 of 1097 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 166.6 |  |  |  | 166.6 | 205.1 | 163.2 | 166.9 | 151.4 | 175.0 | 168.4 | top |  |
| 2 | Bulwark of Lost Seasons (278216) | 172.7 |  |  |  | 172.7 | 198.8 | 170.5 | 172.6 | 157.3 | 181.9 | 174.1 | top, current | yes |
| 3 | Barrow Bastion (278992) | 169.0 |  |  |  | 169.0 | 194.6 | 166.9 | 169.9 | 154.0 | 182.8 | 171.7 | top |  |
| 4 | The Immovable Object (19321) | 166.7 |  |  |  | 166.7 | 190.9 | 164.7 | 167.3 | 153.6 | 176.0 | 169.7 | top, guide |  |
| 5 | Evergreen Shield (279262) | 164.5 |  |  |  | 164.5 | 186.5 | 162.3 | 165.4 | 150.1 | 169.0 | 161.6 | top, guide |  |
| 6 | Intricately Runed Shield (18696) | 151.9 |  |  |  | 151.9 | 173.8 | 150.2 | 151.5 | 139.6 | 160.2 | 154.8 | top, guide |  |
| 7 | Barrier Shield (18499) | 148.6 |  |  |  | 148.6 | 171.9 | 147.2 | 148.6 | 133.6 | 161.7 | 149.8 | top, guide |  |
| 8 | Bloodfur Bulwark (280063) | 144.5 |  |  |  | 144.5 | 167.5 | 142.8 | 146.6 | 130.3 | 157.2 | 144.5 | top, guide |  |
| 9 | Petrified Bark Shield (18352) | 146.0 |  |  |  | 146.0 | 167.2 | 144.6 | 144.3 | 133.8 | 154.1 | 149.5 | top |  |
| 10 | Avalanchion's Stony Hide (18673) | 143.9 |  |  |  | 143.9 | 164.9 | 142.0 | 145.4 | 132.2 | 151.2 | 145.4 | top, guide |  |
| 11 | Draconian Deflector (12602) | 142.2 |  |  |  | 142.2 | 164.8 | 140.5 | 140.8 | 129.8 | 150.3 | 143.8 | top, guide |  |
| 12 | Observer's Shield (18485) | 130.9 |  |  |  | 130.9 | 164.3 | 128.0 | 130.8 | 119.0 | 137.9 | 132.8 | top, guide |  |
| 13 | Raptorscale Bulwark (280014) | 140.7 |  |  |  | 140.7 | 162.0 | 139.3 | 141.6 | 125.6 | 147.8 | 141.4 | top |  |
| 14 | Darrowshire Strongguard (14002) | 139.2 |  |  |  | 139.2 | 160.2 | 137.5 | 138.9 | 126.8 | 146.5 | 140.5 | top |  |
| 15 | Dreadguard's Protector (18756) | 138.8 |  |  |  | 138.8 | 158.4 | 137.3 | 138.8 | 125.4 | 143.9 | 139.5 | top, guide |  |
| 16 | Skullflame Shield (1168) | 135.2 | -0.5 |  |  | 134.7 | 156.9 | 133.3 | 133.3 | 121.3 | 140.1 | 134.8 | top |  |
| 17 | Sacred Protector (16998) | 136.6 |  |  |  | 136.6 | 156.5 | 134.6 | 138.2 | 124.2 | 142.2 | 136.5 | top |  |
| 18 | Fatebound Buckler (279831) | 136.6 |  |  |  | 136.6 | 155.4 | 134.9 | 137.5 | 125.7 | 144.8 | 139.0 | top |  |
| 19 | Antique Bulwark (281637) | 133.8 |  |  |  | 133.8 | 154.3 | 132.0 | 134.0 | 122.4 | 141.6 | 135.1 | top |  |
| 20 | Husk of Nerub'enkan (13529) | 133.8 |  |  |  | 133.8 | 153.9 | 132.1 | 134.5 | 122.0 | 140.3 | 134.6 | top |  |
| 23 | Triumphant Shield of the Monkey (15687, suffix 614) | 134.9 |  |  |  | 134.9 | 152.8 | 133.1 | 137.1 | 124.5 | 144.1 | 136.9 | top |  |
| 24 | Masterwork Shield of Blocking (10271, suffix 1678) | 129.3 |  |  |  | 129.3 | 151.4 | 128.0 | 131.8 | 112.1 | 144.7 | 126.2 | top |  |
| 24 | Masterwork Shield of the Monkey (10271, suffix 612) | 134.2 |  |  |  | 134.2 | 152.1 | 132.5 | 136.2 | 123.8 | 143.4 | 136.3 | top |  |
| 25 | Hyperion Shield of Blocking (10367, suffix 1678) | 129.3 |  |  |  | 129.3 | 151.4 | 128.0 | 131.8 | 112.1 | 144.7 | 126.2 | top |  |
| 25 | Hyperion Shield of the Monkey (10367, suffix 612) | 134.2 |  |  |  | 134.2 | 152.1 | 132.5 | 136.2 | 123.8 | 143.4 | 136.3 | top |  |
| 26 | Exalted Shield of Blocking (14982, suffix 1678) | 129.3 |  |  |  | 129.3 | 151.4 | 128.0 | 131.8 | 112.1 | 144.7 | 126.2 | top |  |
| 26 | Exalted Shield of the Monkey (14982, suffix 612) | 134.2 |  |  |  | 134.2 | 152.1 | 132.5 | 136.2 | 123.8 | 143.4 | 136.3 | top |  |
| 30 | Mercurial Guard of Blocking (10158, suffix 1677) | 127.1 |  |  |  | 127.1 | 149.0 | 125.9 | 129.7 | 110.1 | 142.4 | 124.0 | top |  |
| 50 | Blackskull Shield (1169) | 126.4 |  |  |  | 126.4 | 137.5 | 125.4 | 117.7 | 100.7 | 125.5 | 117.0 | guide |  |

## ranged (29 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 8.7 |  |  |  | 8.7 | 25.8 | 7.1 | 9.0 | 9.2 | 11.7 | 10.8 | top, current | yes |
| 2 | Wraithfang Knives (278260) | 8.6 |  |  |  | 8.6 | 25.7 | 6.9 | 9.1 | 9.2 | 11.6 | 10.6 | top |  |
| 3 | Satyr's Bow (18323) | 2.7 |  |  |  | 2.7 | 17.4 | 1.4 | 2.1 | 3.1 | 4.8 | 4.5 | top, guide |  |
| 4 | Blackcrow (12651) | 3.9 |  |  |  | 3.9 | 17.0 | 2.8 | 3.8 | 4.7 | 6.9 | 6.0 | top, guide |  |
| 5 | Deep Jungle Rifle (280020) | 6.9 |  |  |  | 6.9 | 15.1 | 6.1 | 7.4 | 7.1 | 8.5 | 8.0 | top, guide |  |
| 6 | Eaglehorn Long Bow (13023) | 10.1 |  |  |  | 10.1 | 10.1 | 9.9 | 11.8 | 11.3 | 14.0 | 11.6 | top |  |
| 7 | Heartseeking Crossbow (13040) | 9.3 |  |  |  | 9.3 | 9.4 | 9.1 | 11.0 | 10.4 | 12.9 | 10.7 | top |  |
| 8 | Ancient Bone Bow (18680) | 8.2 |  |  |  | 8.2 | 7.8 | 8.1 | 9.4 | 9.4 | 12.2 | 10.0 | top |  |
| 9 | Assassin's Throwing Axe (21135) | 8.2 |  |  |  | 8.2 | 7.8 | 8.1 | 9.4 | 9.4 | 12.2 | 10.0 | top |  |
| 10 | Escape Plan (287026) | 8.2 |  |  |  | 8.2 | 7.8 | 8.1 | 9.4 | 9.4 | 12.2 | 10.0 | top |  |
| 11 | Carapace Spine Crossbow (18738) | 9.6 |  |  |  | 9.6 | 10.4 | 9.3 | 11.7 | 10.5 | 12.2 | 10.2 | top |  |
| 12 | Bloodseeker (19107) | 9.2 |  |  |  | 9.2 | 9.2 | 9.1 | 9.9 | 9.5 | 11.8 | 10.5 | top, guide |  |
| 13 | Gryphonwing Long Bow (13022) | 8.6 |  |  |  | 8.6 | 8.7 | 8.4 | 10.1 | 9.6 | 11.8 | 9.8 | top |  |
| 14 | Outrider's Bow (19558) | 9.6 |  |  |  | 9.6 | 10.5 | 9.1 | 11.7 | 10.4 | 11.8 | 9.9 | top |  |
| 15 | Archstrike Bow of the Beast (15289, suffix 990031) | 9.1 |  |  |  | 9.1 | 9.8 | 8.8 | 10.7 | 9.6 | 11.1 | 9.6 | top |  |
| 16 | Hawkeye Bow of the Beast (15296, suffix 990031) | 9.1 |  |  |  | 9.1 | 9.8 | 8.8 | 10.7 | 9.6 | 11.1 | 9.6 | top |  |
| 17 | Gorewood Bow (16996) | 9.1 |  |  |  | 9.1 | 10.1 | 8.8 | 11.0 | 9.7 | 11.0 | 9.4 | top, guide |  |
| 18 | Precisely Calibrated Boomstick (2100) | 9.1 |  |  |  | 9.1 | 8.4 | 9.1 | 9.4 | 9.8 | 10.8 | 8.8 | top, guide |  |
| 19 | Guttbuster (13139) | 7.4 |  |  |  | 7.4 | 7.2 | 7.4 | 8.3 | 8.1 | 10.4 | 8.8 | top |  |
| 20 | Ogre Toothpick Shooter (18482) | 7.8 |  |  |  | 7.8 | 8.1 | 7.5 | 9.3 | 8.6 | 10.3 | 8.6 | top |  |
| 21 | Starlight Throwing Knives (278540) | 8.3 |  |  |  | 8.3 | 9.7 | 8.3 | 7.6 | 8.0 | 9.8 | 9.2 | top |  |
| 22 | Ankle Slicers (284587) | 8.2 |  |  |  | 8.2 | 9.5 | 7.9 | 9.7 | 8.3 | 9.1 | 8.3 | top |  |
| 23 | Willey's Portable Howitzer (13380) | 7.8 |  |  |  | 7.8 | 9.1 | 7.5 | 9.3 | 8.0 | 8.7 | 7.8 | top |  |
| 24 | Blasthorn Bow of the Beast (15288, suffix 990159) | 7.6 |  |  |  | 7.6 | 8.3 | 7.4 | 9.0 | 8.1 | 9.3 | 8.1 | top |  |
| 24 | Blasthorn Bow of the Champion (15288, suffix 990160) | 7.1 |  |  |  | 7.1 | 8.4 | 6.9 | 7.8 | 7.3 | 8.3 | 7.4 | top |  |
| 25 | Burnside Rifle of the Beast (15324, suffix 990159) | 7.6 |  |  |  | 7.6 | 8.3 | 7.4 | 9.0 | 8.1 | 9.3 | 8.1 | top |  |
| 25 | Burnside Rifle of the Champion (15324, suffix 990160) | 7.1 |  |  |  | 7.1 | 8.4 | 6.9 | 7.8 | 7.3 | 8.3 | 7.4 | top |  |
| 28 | Outrider's Bow (19559) | 7.5 |  |  |  | 7.5 | 8.3 | 7.2 | 9.2 | 8.1 | 9.2 | 7.8 | top |  |
| 37 | Truesight Rifle (280083) | 8.1 |  |  |  | 8.1 | 8.3 | 7.9 | 8.2 | 8.1 | 7.6 | 6.8 | top, guide |  |

