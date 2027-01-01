# Shortlist: paladin_protection_max_survival

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `6c478f79a72859a7445d`, in 6m54s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.3% (below 8% hit), Defense 440.0 (at 440 Defense), miss+dodge+parry+block 68.9% (below uncrushable).

Final set: hit 7.3% (below 8% hit), Defense 440.0 (at 440 Defense), miss+dodge+parry+block 67.9% (below uncrushable).

Weights per point (the six largest):

- current: Dodge 13.7441, Parry 12.2167, Expertise 9.4402, Hit 8.6170, Crit 6.0380, Block 5.9920
- below 8% hit: Hit 10.9640, Parry 9.9679, Dodge 8.7925, Expertise 4.8427, Block 4.6874, Crit 4.0382
- above 8% hit: Dodge 9.9304, Parry 9.6506, Expertise 7.3008, Hit 5.1977, Block 4.8912, Crit 4.6217
- below 440 Defense: Dodge 11.0681, Parry 10.9474, Hit 5.4587, SpellHaste -5.3101, Crit 4.8824, Block 3.9606
- above 440 Defense: Parry 14.0984, Dodge 13.6696, Block 8.0040, Hit 6.2630, Crit 5.4419, Expertise 4.6510
- below uncrushable: Hit 6.8477, SpellHaste -5.9603, Parry 5.1537, Crit 3.6001, Dodge 3.1718, Expertise 1.6291
- above uncrushable: Hit 7.0320, Parry 5.6018, SpellHaste -4.9922, Crit 4.7705, Expertise 4.2725, Dodge 3.6200

## head (47 of 2530 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Greathelm (280937) | 91.5 |  |  | 5.0 | 96.6 | 87.8 | 98.3 | 94.8 | 96.8 | 69.9 | 75.2 | top, current: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Vanguard Greathelm (279490) | 86.1 |  |  |  | 86.1 | 80.0 | 87.9 | 89.0 | 82.0 | 70.8 | 76.2 | top |  |
| 3 | Helm of the Unbreakable (278315) | 88.2 |  |  |  | 88.2 | 75.1 | 84.7 | 78.9 | 76.7 | 64.5 | 73.1 | top |  |
| 4 | Judgement Crown (16955) | 71.2 |  |  |  | 71.2 | 71.6 | 80.0 | 71.6 | 65.9 | 66.2 | 70.5 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 5 | Helm of the Empty Vessel (278432) | 71.2 |  |  |  | 71.2 | 66.6 | 76.0 | 63.3 | 61.2 | 60.0 | 67.0 | top |  |
| 6 | Soulforge Faceguard (226989) | 68.3 |  |  | 2.9 | 71.2 | 67.1 | 75.5 | 74.4 | 66.7 | 61.6 | 66.1 | top, guide |  |
| 7 | Crown of the Crescent Hunt (278302) | 72.4 |  |  |  | 72.4 | 70.6 | 68.7 | 75.1 | 72.4 | 56.2 | 61.4 | top |  |
| 8 | Stalwart Helm (250599) | 66.3 |  |  |  | 66.3 | 72.9 | 63.4 | 59.1 | 60.9 | 59.6 | 62.6 | top, guide |  |
| 9 | Enriched Thorium Helm (250597) | 70.0 |  |  |  | 70.0 | 63.5 | 69.0 | 71.9 | 67.5 | 54.9 | 59.2 | top, guide |  |
| 10 | Justice Crown (280930) | 61.9 |  |  | 1.6 | 63.5 | 64.6 | 71.5 | 63.7 | 60.0 | 61.5 | 65.1 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 11 | Crown of Vigilance (278451) | 61.6 |  |  |  | 61.6 | 59.7 | 69.7 | 62.9 | 57.1 | 55.6 | 60.4 | top |  |
| 12 | Greathelm of the Colossus (278258) | 65.3 |  |  |  | 65.3 | 68.8 | 66.1 | 63.0 | 58.8 | 64.2 | 68.0 | top |  |
| 13 | Enchanted Thorium Helm (12620) | 66.6 |  |  |  | 66.6 | 59.3 | 65.0 | 68.8 | 62.9 | 53.1 | 57.1 | top, guide |  |
| 14 | Mask of the Dreadmother (278936) | 64.7 |  |  |  | 64.7 | 54.6 | 58.2 | 68.4 | 63.5 | 45.7 | 49.8 | top |  |
| 15 | Roostkeeper's Visage (278273) | 67.8 |  |  |  | 67.8 | 54.2 | 60.4 | 62.0 | 59.6 | 45.6 | 51.4 | top |  |
| 16 | Justice Headpiece (280936) | 58.6 |  |  | 0.9 | 59.5 | 59.3 | 67.4 | 61.3 | 56.4 | 55.6 | 59.5 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 17 | Helm of Awareness (18313) | 66.9 |  |  |  | 66.9 | 56.6 | 62.6 | 63.4 | 64.6 | 43.8 | 47.6 | top |  |
| 18 | Soulforge Greathelm (226976) | 57.6 |  |  | 2.9 | 60.5 | 59.5 | 66.6 | 60.4 | 56.2 | 56.3 | 60.6 | top |  |
| 19 | The Black Helm (276071) | 63.5 |  |  |  | 63.5 | 57.0 | 62.3 | 65.5 | 59.8 | 51.4 | 55.3 | top, guide |  |
| 20 | Lionheart Helm (12640) | 62.9 |  |  |  | 62.9 | 65.2 | 57.4 | 54.1 | 55.6 | 55.2 | 59.8 | top, guide |  |
| 21 | Helm of the Executioner (22411) | 61.6 |  |  |  | 61.6 | 65.2 | 59.9 | 58.5 | 54.7 | 58.0 | 61.7 | top, guide |  |
| 22 | Helm of Valor (16731) | 59.1 |  |  | 1.5 | 60.6 | 59.3 | 62.9 | 63.8 | 58.6 | 56.0 | 60.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Helm of Narv (2245) | 58.2 |  |  |  | 58.2 | 54.4 | 57.5 | 63.5 | 58.2 | 48.9 | 53.5 | top |  |
| 24 | Exalted Helmet of the Defender (14979, suffix 990598) | 61.3 |  |  |  | 61.3 | 54.7 | 60.1 | 63.4 | 58.8 | 47.5 | 51.3 | top |  |
| 25 | Outlaw's Collar (279253) | 59.3 |  |  |  | 59.3 | 51.9 | 55.2 | 63.1 | 59.2 | 45.5 | 51.6 | top |  |
| 26 | Hyperion Helm of the Defender (10388, suffix 990598) | 61.0 |  |  |  | 61.0 | 54.3 | 59.7 | 63.1 | 58.5 | 47.2 | 50.9 | top, guide |  |
| 27 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 61.1 |  |  |  | 61.1 | 53.6 | 59.6 | 62.5 | 58.3 | 45.8 | 49.5 | guide |  |
| 29 | Crown of the Blackmaw (278960) | 59.3 |  |  |  | 59.3 | 57.7 | 61.8 | 59.5 | 55.0 | 56.3 | 61.1 | top |  |
| 30 | Thaloruun, Crown of the Wild King (278488) | 61.6 |  |  |  | 61.6 | 52.2 | 56.1 | 55.0 | 57.0 | 44.1 | 51.5 | top |  |
| 31 | Lightforge Helm (16727) | 51.7 |  |  | 3.2 | 54.9 | 54.6 | 61.6 | 57.6 | 52.2 | 51.3 | 54.9 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Soulforge Crown (226981) | 53.0 |  |  | 2.9 | 55.9 | 54.1 | 61.1 | 56.6 | 52.5 | 50.4 | 54.8 | set partner |  |
| 35 | Hood of Fractured Halls (278972) | 58.1 |  |  |  | 58.1 | 59.9 | 52.8 | 56.1 | 54.6 | 48.3 | 51.7 | top |  |
| 40 | Helm of the Murkwatch (278417) | 56.0 |  |  |  | 56.0 | 58.5 | 56.7 | 54.0 | 50.1 | 49.8 | 53.1 | top |  |
| 41 | Grand Crusader's Helm (18718) | 54.2 |  |  |  | 54.2 | 54.0 | 57.9 | 54.3 | 50.2 | 50.8 | 54.3 | guide |  |
| 49 | Beaststalker's Cap (16677) | 48.6 |  |  | 1.2 | 49.7 | 46.4 | 51.4 | 54.7 | 50.6 | 40.4 | 44.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Imperial Plate Helm (12427) | 40.5 |  |  | 8.3 | 48.8 | 49.3 | 51.8 | 49.7 | 45.9 | 48.6 | 51.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 58 | Blessed Plate Helm (250593) | 42.1 |  |  | 5.8 | 47.9 | 49.0 | 51.1 | 47.9 | 46.6 | 45.7 | 48.2 | set partner |  |
| 71 | Shadowcraft Cap (16707) | 41.1 |  |  | 1.2 | 42.2 | 39.1 | 40.5 | 46.5 | 43.7 | 33.8 | 37.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Coif of Elements (16667) | 32.3 |  |  | 3.2 | 35.5 | 36.0 | 41.4 | 36.6 | 32.8 | 33.8 | 35.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Defias Enforcer's Mask (287019) | 33.6 |  |  |  | 33.6 | 28.1 | 31.7 | 27.4 | 26.7 | 24.4 | 28.7 | unvalued: set not in the sim |  |
| 144 | Dreadmist Mask (16698) | 21.3 |  |  | 3.2 | 24.5 | 24.3 | 28.7 | 25.7 | 22.1 | 22.2 | 23.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | The Postmaster's Band (13390) | 17.9 |  |  | 4.2 | 22.1 | 22.2 | 26.7 | 22.9 | 20.1 | 20.0 | 21.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 156 | Wildheart Cowl (16720) | 18.4 |  |  | 4.0 | 22.4 | 22.8 | 26.7 | 23.2 | 20.2 | 21.6 | 22.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Magister's Crown (16686) | 16.2 |  |  | 3.2 | 19.5 | 19.4 | 25.0 | 20.5 | 17.2 | 17.7 | 18.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Devout Crown (16693) | 16.7 |  |  | 3.2 | 20.0 | 19.8 | 24.4 | 21.2 | 17.7 | 18.4 | 19.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Twilight Cultist Cowl (20408) | 3.4 |  |  |  | 3.4 | 3.5 | 3.9 | 3.5 | 3.3 | 3.3 | 3.5 | unvalued: set not in the sim |  |
| 230 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (39 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 38.2 |  |  |  | 38.2 | 28.8 | 31.3 | 36.7 | 36.1 | 20.6 | 22.5 | top, current |  |
| 2 | Locket of Forbidden Love (279498) | 34.7 |  |  |  | 34.7 | 25.2 | 29.0 | 27.4 | 30.0 | 18.9 | 24.7 | top |  |
| 3 | Hunter's Trophy (278980) | 32.5 |  |  |  | 32.5 | 34.0 | 25.4 | 30.0 | 30.0 | 24.5 | 26.4 | top |  |
| 4 | Talisman of Evasion (13177) | 32.2 |  |  |  | 32.2 | 21.6 | 24.2 | 30.9 | 33.5 | 10.6 | 12.0 | top, guide |  |
| 5 | Great Bear's Mark (278323) | 33.1 |  |  |  | 33.1 | 24.3 | 27.9 | 26.1 | 26.2 | 18.7 | 22.7 | top |  |
| 6 | Evil Eye Pendant (18381) | 26.5 |  |  |  | 26.5 | 19.1 | 20.9 | 28.9 | 29.1 | 11.4 | 13.0 | top |  |
| 7 | Amulet of the Darkmoon (19491) | 25.7 |  |  |  | 25.7 | 23.2 | 23.3 | 28.7 | 28.0 | 18.9 | 21.0 | top |  |
| 8 | Horn of Ve'han (275736) | 28.3 |  |  |  | 28.3 | 26.9 | 20.9 | 25.1 | 24.2 | 18.7 | 19.9 | top, guide |  |
| 9 | Gorget of Remorse (278475) | 28.1 |  |  |  | 28.1 | 24.2 | 23.7 | 18.2 | 19.7 | 19.4 | 23.2 | top |  |
| 10 | Skywarden Pendant (278298) | 27.5 |  |  |  | 27.5 | 26.7 | 21.7 | 26.1 | 26.7 | 19.2 | 21.4 | top |  |
| 11 | Onyxia Tooth Pendant (18404) | 26.8 |  |  |  | 26.8 | 25.7 | 20.9 | 24.2 | 24.4 | 20.0 | 22.4 | top |  |
| 12 | Verek's Collar (11755) | 25.8 |  |  |  | 25.8 | 18.4 | 20.2 | 23.4 | 24.8 | 11.3 | 12.4 | top, guide |  |
| 13 | Medallion of Grand Marshal Morris (13091) | 24.5 |  |  |  | 24.5 | 16.3 | 18.9 | 25.3 | 23.6 | 10.6 | 11.6 | top, guide |  |
| 14 | King's Covenant (278495) | 21.2 |  |  |  | 21.2 | 24.3 | 18.4 | 17.2 | 18.7 | 16.9 | 17.6 | top |  |
| 15 | Shockseed Amulet (278546) | 23.8 |  |  |  | 23.8 | 19.9 | 21.7 | 21.6 | 21.3 | 17.4 | 20.2 | top |  |
| 16 | Scout's Medallion (19534) | 20.6 |  |  |  | 20.6 | 18.0 | 18.6 | 23.5 | 22.4 | 14.3 | 16.1 | top |  |
| 17 | Prismatic Pendant of Eluding (12048, suffix 1773) | 21.6 |  |  |  | 21.6 | 15.4 | 16.7 | 20.2 | 23.2 | 7.6 | 8.8 | top |  |
| 17 | Prismatic Pendant of the Defender (12048, suffix 990423) | 19.3 |  |  |  | 19.3 | 15.6 | 16.8 | 20.2 | 18.2 | 12.7 | 13.8 | top |  |
| 18 | Whisperchain Amulet (278453) | 22.5 |  |  |  | 22.5 | 18.7 | 20.9 | 21.5 | 19.4 | 17.1 | 19.6 | top |  |
| 19 | Jungle Necklace of Eluding (12046, suffix 1769) | 20.7 |  |  |  | 20.7 | 14.7 | 15.9 | 19.2 | 22.1 | 7.1 | 8.2 | top |  |
| 19 | Jungle Necklace of the Defender (12046, suffix 990424) | 18.6 |  |  |  | 18.6 | 14.9 | 16.1 | 19.4 | 17.5 | 12.0 | 13.1 | top |  |
| 20 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 19.8 |  |  |  | 19.8 | 14.0 | 15.2 | 18.2 | 21.1 | 6.6 | 7.6 | top |  |
| 21 | Swamp Pendant of Eluding (12045, suffix 1766) | 19.8 |  |  |  | 19.8 | 14.0 | 15.2 | 18.2 | 21.1 | 6.6 | 7.6 | top |  |
| 22 | Artifact Seeker's Pendant (277202) | 19.0 |  |  |  | 19.0 | 17.6 | 17.8 | 20.8 | 18.8 | 16.0 | 17.5 | top |  |
| 23 | Everstaring Abomination Eye (284097) | 18.4 |  |  |  | 18.4 | 20.1 | 14.7 | 16.2 | 14.8 | 15.8 | 16.9 | top |  |
| 24 | Mark of Captivity (287024) | 19.1 |  |  |  | 19.1 | 14.6 | 16.0 | 20.0 | 17.9 | 11.7 | 12.7 | top |  |
| 25 | Arctic Pendant of Eluding (12044, suffix 1764) | 19.0 |  |  |  | 19.0 | 13.2 | 14.4 | 17.2 | 20.0 | 6.1 | 7.0 | top |  |
| 26 | Nacreous Shell Necklace (22403) | 17.8 |  |  |  | 17.8 | 20.0 | 15.6 | 15.1 | 14.6 | 14.8 | 15.6 | top, guide |  |
| 28 | Granite Necklace of the Defender (12036, suffix 990424) | 18.6 |  |  |  | 18.6 | 14.9 | 16.1 | 19.4 | 17.5 | 12.0 | 13.1 | top |  |
| 29 | Star of Mystaria (12103) | 16.5 |  |  |  | 16.5 | 19.3 | 13.1 | 13.0 | 12.5 | 13.8 | 14.4 | top |  |
| 33 | Pendant of Celerity (22340) | 17.3 |  |  |  | 17.3 | 18.4 | 12.7 | 15.6 | 16.8 | 11.8 | 12.7 | top |  |
| 35 | Orb of the Darkmoon (19426) | 17.8 |  |  |  | 17.8 | 17.6 | 17.4 | 18.1 | 17.1 | 15.2 | 16.4 | top, guide |  |
| 41 | Eskhandar's Collar (18205) | 16.8 |  |  |  | 16.8 | 14.2 | 15.0 | 16.5 | 15.1 | 13.7 | 15.6 | top |  |
| 42 | Riptide Pendant (278933) | 16.4 |  |  |  | 16.4 | 14.7 | 14.8 | 15.2 | 14.2 | 15.0 | 16.8 | top |  |
| 51 | Beads of Ogre Mojo (22149) | 10.9 |  |  |  | 10.9 | 10.9 | 12.8 | 11.3 | 9.9 | 9.4 | 10.0 | guide |  |
| 52 | Archlight Talisman (15856) | 11.3 |  |  |  | 11.3 | 11.1 | 12.8 | 11.7 | 10.2 | 9.7 | 10.4 | guide |  |
| 76 | Drakefire Amulet (16309) | 7.5 |  |  |  | 7.5 | 7.0 | 7.3 | 8.5 | 6.6 | 7.7 | 8.4 | guide |  |
| 78 | Lei of Lilies (1315) | 7.5 |  |  |  | 7.5 | 7.1 | 7.3 | 8.3 | 6.6 | 6.9 | 7.6 | unvalued: unmodelled use |  |
| 87 | Lady Alizabeth's Pendant (13002) | 6.0 |  |  |  | 6.0 | 5.7 | 5.8 | 6.6 | 5.3 | 5.5 | 6.1 | guide |  |

## shoulder (43 of 2203 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 84.4 |  |  |  | 84.4 | 72.8 | 80.5 | 78.5 | 77.7 | 61.2 | 68.6 | top, current |  |
| 2 | Justice Pauldrons (280942) | 73.9 |  |  | 5.0 | 78.9 | 75.2 | 84.0 | 82.7 | 77.0 | 69.7 | 74.2 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Pit Lord Pauldrons (278613) | 79.2 |  |  |  | 79.2 | 66.6 | 75.6 | 67.9 | 68.2 | 55.9 | 63.8 | top |  |
| 4 | Justice Pauldrons (273918) | 64.1 |  |  | 5.0 | 69.2 | 66.2 | 73.8 | 72.5 | 67.6 | 61.5 | 65.5 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 5 | Defiler's Plate Spaulders (20212) | 62.8 |  |  | 2.8 | 65.6 | 63.8 | 67.3 | 69.3 | 65.5 | 58.7 | 63.2 | top |  |
| 6 | Stockade Pauldrons (14552) | 65.0 |  |  |  | 65.0 | 56.8 | 62.5 | 67.1 | 62.5 | 48.3 | 52.2 | top, guide |  |
| 7 | Justice Spaulders (280929) | 60.4 |  |  | 1.6 | 62.0 | 65.5 | 64.6 | 58.8 | 56.8 | 58.7 | 61.9 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 8 | Drake Root Pauldrons (278394) | 62.1 |  |  |  | 62.1 | 60.8 | 64.4 | 65.5 | 62.1 | 55.8 | 60.2 | top |  |
| 9 | Pauldrons of Zin-Azshari (278526) | 61.2 |  |  |  | 61.2 | 57.8 | 65.3 | 54.0 | 53.5 | 51.6 | 57.3 | top |  |
| 10 | Soulforge Pauldrons (226987) | 60.5 |  |  | 2.9 | 63.4 | 58.0 | 65.0 | 63.4 | 62.6 | 47.6 | 51.2 | top, guide |  |
| 11 | Defiler's Lamellar Spaulders (20184) | 59.0 |  |  |  | 59.0 | 57.6 | 62.6 | 62.6 | 59.0 | 52.4 | 56.6 | top |  |
| 12 | Mantle of the Greatstag (278212) | 58.6 |  |  |  | 58.6 | 48.0 | 51.9 | 62.0 | 57.6 | 39.0 | 42.6 | top |  |
| 13 | Justice Epaulets (280935) | 56.2 |  |  | 0.9 | 57.1 | 55.0 | 61.8 | 57.4 | 54.2 | 51.6 | 56.2 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 14 | Darkspear Mantle (272107) | 59.2 |  |  |  | 59.2 | 56.6 | 61.2 | 60.2 | 55.9 | 53.2 | 58.2 | top |  |
| 15 | Darkspear Spaulders (272108) | 58.3 |  |  |  | 58.3 | 56.0 | 60.3 | 59.2 | 54.0 | 54.3 | 59.2 | top |  |
| 16 | Spaulders of Valor (16733) | 55.6 |  |  | 1.5 | 57.1 | 52.9 | 57.0 | 59.8 | 56.1 | 47.4 | 51.2 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Darkspear Epaulets (272106) | 55.4 |  |  |  | 55.4 | 49.5 | 52.9 | 59.5 | 58.4 | 41.5 | 46.7 | top |  |
| 18 | Patient Terror Pauldrons (278425) | 53.8 |  |  |  | 53.8 | 51.6 | 58.8 | 54.7 | 50.1 | 48.4 | 52.9 | top |  |
| 19 | Doomwarden Spaulders (278987) | 58.3 |  |  |  | 58.3 | 45.4 | 51.5 | 50.4 | 49.2 | 36.6 | 42.4 | top |  |
| 20 | Pauldrons of Shattered Summits (278915) | 55.4 |  |  |  | 55.4 | 56.9 | 54.1 | 49.8 | 50.2 | 50.9 | 54.9 | top |  |
| 21 | Soulforge Spaulders (226969) | 50.3 |  |  | 2.9 | 53.2 | 49.3 | 56.5 | 46.4 | 46.0 | 44.1 | 49.3 | top, guide |  |
| 22 | Spaulders of the King's Hunt (278410) | 55.5 |  |  |  | 55.5 | 55.2 | 54.3 | 56.5 | 53.9 | 44.8 | 48.6 | top |  |
| 23 | Justice Spaulders (273910) | 51.4 |  |  | 1.6 | 53.1 | 56.0 | 55.5 | 50.4 | 48.7 | 50.4 | 53.2 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 24 | Defiler's Chain Pauldrons (20158) | 47.9 |  |  | 2.8 | 50.7 | 47.5 | 53.2 | 55.6 | 51.6 | 41.4 | 45.2 | top |  |
| 25 | Lightforge Spaulders (16729) | 50.4 |  |  | 3.2 | 53.6 | 55.3 | 54.8 | 52.8 | 49.6 | 49.1 | 52.3 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Warder's Pauldrons (250578) | 53.2 |  |  |  | 53.2 | 45.2 | 50.1 | 54.7 | 51.4 | 37.4 | 40.4 | top, guide |  |
| 27 | Ebonsteel Spaulders (12557) | 50.7 |  |  |  | 50.7 | 49.4 | 53.3 | 53.2 | 49.8 | 46.0 | 49.7 | top, guide |  |
| 29 | Justice Epaulets (273914) | 47.7 |  |  | 0.9 | 48.6 | 46.5 | 52.4 | 48.7 | 46.1 | 43.8 | 47.8 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 33 | Bile-etched Spaulders (18384) | 50.1 |  |  |  | 50.1 | 45.6 | 51.3 | 51.0 | 47.3 | 40.8 | 43.5 | guide |  |
| 43 | Slamshot Shoulders (13166) | 47.1 |  |  |  | 47.1 | 47.7 | 48.3 | 47.6 | 43.4 | 44.1 | 47.2 | guide |  |
| 44 | Soulforge Epaulets (226979) | 39.5 |  |  | 2.9 | 42.4 | 42.7 | 48.2 | 44.0 | 40.2 | 40.1 | 42.8 | set partner |  |
| 63 | Imperial Plate Shoulders (12428) | 30.8 |  |  | 8.3 | 39.2 | 39.6 | 41.7 | 39.8 | 37.2 | 38.9 | 41.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 65 | Beaststalker's Mantle (16679) | 36.8 |  |  | 1.2 | 37.9 | 35.9 | 39.4 | 41.2 | 37.7 | 32.2 | 35.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Blessed Plate Pauldrons (250586) | 32.8 |  |  | 5.8 | 38.6 | 39.1 | 41.1 | 38.9 | 37.5 | 36.6 | 38.7 | set partner |  |
| 78 | Shadowcraft Spaulders (16708) | 34.5 |  |  | 1.2 | 35.7 | 32.8 | 33.1 | 39.0 | 38.3 | 26.2 | 29.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Stormshroud Shoulders (15058) | 35.6 |  |  | 2.9 | 38.5 | 31.0 | 33.9 | 35.7 | 36.6 | 24.5 | 27.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 103 | Pauldrons of Elements (16669) | 26.8 |  |  | 3.2 | 30.0 | 29.1 | 34.1 | 30.2 | 26.9 | 27.9 | 29.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Dreadmist Mantle (16701) | 18.8 |  |  | 3.2 | 22.0 | 21.6 | 24.8 | 23.1 | 20.1 | 20.1 | 21.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Wildheart Spaulders (16718) | 16.7 |  |  | 4.0 | 20.7 | 20.7 | 24.6 | 21.6 | 19.0 | 19.3 | 20.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Defias Enforcer's Shoulderpads (276741) | 21.2 |  |  |  | 21.2 | 19.8 | 21.0 | 21.7 | 19.6 | 19.1 | 20.9 | unvalued: set not in the sim |  |
| 182 | Magister's Mantle (16689) | 11.5 |  |  | 3.2 | 14.7 | 14.8 | 18.9 | 15.4 | 13.2 | 13.5 | 14.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 202 | Devout Mantle (16695) | 8.3 |  |  | 3.2 | 11.5 | 11.7 | 15.6 | 12.1 | 10.1 | 10.8 | 11.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 233 | Twilight Cultist Mantle (20406) | 3.1 |  |  |  | 3.1 | 3.2 | 3.6 | 3.2 | 3.1 | 3.0 | 3.2 | unvalued: set not in the sim |  |

## back (33 of 1461 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 40.7 |  |  |  | 40.7 | 27.9 | 33.6 | 28.8 | 31.5 | 19.0 | 24.5 | top |  |
| 2 | Shifting Cloak (18511) | 37.2 |  |  |  | 37.2 | 29.5 | 31.5 | 37.6 | 39.4 | 19.6 | 22.1 | top, current |  |
| 3 | Omenfur Pelt (278962) | 37.1 |  |  |  | 37.1 | 37.2 | 30.7 | 36.4 | 36.4 | 27.3 | 29.8 | top |  |
| 4 | Regent's Veil (278550) | 36.1 |  |  |  | 36.1 | 34.5 | 30.4 | 34.3 | 31.4 | 28.2 | 30.2 | top |  |
| 5 | Cloak of the Unerring (278412) | 29.4 |  |  |  | 29.4 | 31.0 | 25.3 | 27.4 | 26.5 | 25.7 | 27.3 | top |  |
| 6 | Astral Veil (278539) | 28.1 |  |  |  | 28.1 | 30.5 | 26.2 | 25.1 | 24.3 | 23.8 | 25.1 | top |  |
| 7 | Redoubt Cloak (18495) | 27.2 |  |  |  | 27.2 | 20.9 | 23.3 | 28.6 | 25.6 | 16.7 | 18.3 | top, guide |  |
| 8 | Phantom Commander Cloak (278259) | 23.6 |  |  |  | 23.6 | 20.7 | 21.2 | 27.0 | 27.8 | 14.9 | 16.8 | top |  |
| 9 | Stalwart Cloak (272415) | 25.6 |  |  |  | 25.6 | 27.0 | 22.7 | 23.4 | 21.7 | 22.7 | 24.2 | top, guide |  |
| 10 | Decayer's Drape (278270) | 26.7 |  |  |  | 26.7 | 26.7 | 23.0 | 21.1 | 22.3 | 19.9 | 21.8 | top |  |
| 11 | Shadow Prowler's Cloak (22269) | 23.1 |  |  |  | 23.1 | 20.5 | 21.4 | 26.2 | 25.2 | 16.5 | 18.5 | top |  |
| 12 | Eskhandar's Pelt (18204) | 26.1 |  |  |  | 26.1 | 26.1 | 21.4 | 22.6 | 22.2 | 21.3 | 23.4 | top |  |
| 13 | Shroud of Bygone Thrones (278514) | 23.2 |  |  |  | 23.2 | 21.8 | 24.0 | 25.4 | 23.1 | 19.3 | 21.0 | top |  |
| 14 | Stoneskin Gargoyle Cape (13397) | 23.5 |  |  |  | 23.5 | 22.0 | 22.9 | 25.3 | 23.3 | 20.1 | 22.0 | top |  |
| 15 | Predator's Shroud (287044) | 21.6 |  |  |  | 21.6 | 19.7 | 20.4 | 23.9 | 21.9 | 17.2 | 19.0 | top |  |
| 16 | The Emperor's New Cape (11930) | 21.3 |  |  |  | 21.3 | 19.4 | 20.3 | 23.7 | 21.3 | 17.2 | 19.1 | top |  |
| 17 | Bloodmoon Cloak (12967) | 21.5 |  |  |  | 21.5 | 18.2 | 19.8 | 22.5 | 19.7 | 15.9 | 17.4 | top, guide |  |
| 18 | Sapphiron Drape (17078) | 21.0 |  |  |  | 21.0 | 19.9 | 22.3 | 20.4 | 19.5 | 17.1 | 18.8 | top |  |
| 19 | Drape of the Black March (278917) | 22.0 |  |  |  | 22.0 | 18.8 | 21.1 | 20.8 | 20.1 | 16.9 | 19.6 | top |  |
| 20 | Master's Cloak of the Defender (10249, suffix 990424) | 20.7 |  |  |  | 20.7 | 17.0 | 18.5 | 21.5 | 19.6 | 14.0 | 15.2 | top |  |
| 21 | Adventurer's Cape of the Defender (10258, suffix 990424) | 20.7 |  |  |  | 20.7 | 17.0 | 18.5 | 21.5 | 19.6 | 14.0 | 15.2 | top |  |
| 22 | Masterwork Cape of the Defender (10267, suffix 990424) | 20.7 |  |  |  | 20.7 | 17.0 | 18.5 | 21.5 | 19.6 | 14.0 | 15.2 | top |  |
| 23 | Supreme Cape of the Defender (15437, suffix 990424) | 20.7 |  |  |  | 20.7 | 17.0 | 18.5 | 21.5 | 19.6 | 14.0 | 15.2 | top |  |
| 24 | Drape of the Black Thorn (278215) | 21.5 |  |  |  | 21.5 | 18.9 | 20.0 | 21.4 | 19.5 | 18.2 | 20.4 | top |  |
| 25 | Blisterbane Wrap (12552) | 19.3 |  |  |  | 19.3 | 16.6 | 17.9 | 21.5 | 20.9 | 12.5 | 14.2 | top |  |
| 26 | Howler's Furs (272414) | 19.3 |  |  |  | 19.3 | 21.4 | 16.0 | 16.8 | 16.2 | 17.1 | 17.9 | top |  |
| 27 | Fel Cape (279269) | 20.8 |  |  |  | 20.8 | 17.9 | 19.4 | 20.9 | 18.6 | 17.2 | 19.7 | top, guide |  |
| 28 | Arcanoweave Cloak (272411) | 18.1 |  |  |  | 18.1 | 20.8 | 16.3 | 14.7 | 15.5 | 14.8 | 15.4 | top, guide |  |
| 29 | Cloak of Warding (18413) | 20.4 |  |  |  | 20.4 | 16.2 | 19.1 | 20.3 | 19.9 | 13.2 | 14.2 | top |  |
| 39 | Cape of the Black Baron (13340) | 17.1 |  |  |  | 17.1 | 15.3 | 15.5 | 19.3 | 19.8 | 11.4 | 12.7 | top |  |
| 41 | Cloak of the Tidemistress (276737) | 19.1 |  |  |  | 19.1 | 19.4 | 17.7 | 18.4 | 16.5 | 17.1 | 18.5 | top, guide |  |
| 52 | Pale Moon Cloak (18734) | 18.7 |  |  |  | 18.7 | 18.1 | 17.9 | 17.7 | 15.1 | 16.7 | 18.0 | top |  |
| 55 | Regal Direhorn Drape (280045) | 17.3 |  |  |  | 17.3 | 17.0 | 17.3 | 17.9 | 16.4 | 15.6 | 16.7 | guide |  |

## chest (46 of 3261 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Resolve (278979) | 107.3 |  |  |  | 107.3 | 103.6 | 111.9 | 114.3 | 105.4 | 98.5 | 105.0 | top |  |
| 2 | Justice Chestguard (280941) | 102.5 |  |  | 5.0 | 107.5 | 97.8 | 109.6 | 105.7 | 107.8 | 78.4 | 84.3 | top, current: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Convergence Plate (278500) | 89.2 |  |  |  | 89.2 | 85.3 | 95.1 | 81.0 | 78.9 | 77.3 | 85.2 | top |  |
| 4 | Ironoak Breastplate (278207) | 90.5 |  |  |  | 90.5 | 81.2 | 89.2 | 94.1 | 85.5 | 73.0 | 78.8 | top |  |
| 5 | Justice Breastplate (280928) | 86.5 |  |  | 1.6 | 88.2 | 81.6 | 93.2 | 76.7 | 76.6 | 73.2 | 81.9 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 6 | Soulforge Chestguards (226992) | 85.9 |  |  | 2.9 | 88.8 | 78.8 | 91.0 | 82.6 | 78.7 | 68.4 | 76.4 | top, guide |  |
| 7 | Breastplate of the Chromatic Flight (12895) | 86.4 |  |  |  | 86.4 | 80.1 | 86.1 | 90.8 | 84.9 | 72.2 | 78.0 | top, guide |  |
| 8 | Deathbone Chestplate (14624) | 79.2 |  |  | 3.2 | 82.3 | 69.0 | 79.4 | 85.0 | 79.1 | 57.3 | 61.6 | top, guide |  |
| 9 | Warrior's Embrace (10845) | 82.4 |  |  |  | 82.4 | 67.8 | 75.5 | 81.2 | 81.2 | 51.6 | 56.2 | top |  |
| 10 | Ornate Adamantium Breastplate (15413) | 80.2 |  |  |  | 80.2 | 72.1 | 80.1 | 82.3 | 76.5 | 64.7 | 69.6 | top, guide |  |
| 11 | Justice Tunic (280934) | 72.7 |  |  | 0.9 | 73.6 | 71.3 | 81.5 | 74.3 | 69.6 | 67.0 | 72.7 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 12 | Dynastic Breastplate (279486) | 80.0 |  |  |  | 80.0 | 81.0 | 78.5 | 75.4 | 72.2 | 73.7 | 79.6 | top |  |
| 13 | Enriched Thorium Breastplate (250595) | 77.1 |  |  |  | 77.1 | 69.7 | 76.4 | 79.7 | 74.0 | 61.0 | 65.9 | top, guide |  |
| 14 | Warplate of Burden (278452) | 75.8 |  |  |  | 75.8 | 73.9 | 77.9 | 76.9 | 76.7 | 67.3 | 72.9 | top |  |
| 15 | Cuirass of the Broken Oath (278275) | 72.5 |  |  |  | 72.5 | 65.4 | 73.2 | 77.1 | 73.3 | 56.6 | 63.3 | top |  |
| 16 | Enchanted Thorium Breastplate (12618) | 74.4 |  |  |  | 74.4 | 67.3 | 73.8 | 76.8 | 70.5 | 60.6 | 65.2 | top, guide |  |
| 17 | Kromcrush's Chestplate (18503) | 75.3 |  |  |  | 75.3 | 68.0 | 75.2 | 76.6 | 72.0 | 60.9 | 65.3 | top |  |
| 18 | Soulforge Breastplate (226973) | 66.4 |  |  | 2.9 | 69.3 | 68.4 | 75.5 | 69.2 | 65.1 | 64.5 | 69.4 | top |  |
| 19 | Aerieguard Breastplate (278296) | 63.8 |  |  |  | 63.8 | 64.4 | 74.9 | 66.2 | 60.0 | 59.8 | 63.9 | top |  |
| 20 | Doomseer Breastplate (278956) | 68.5 |  |  |  | 68.5 | 67.4 | 72.7 | 68.8 | 66.0 | 62.0 | 67.3 | top |  |
| 21 | Scarletfang Vest (278935) | 71.8 |  |  |  | 71.8 | 66.7 | 59.6 | 62.7 | 68.6 | 44.9 | 51.9 | top |  |
| 22 | Warhide Vest (278973) | 65.1 |  |  |  | 65.1 | 60.9 | 68.5 | 71.7 | 67.1 | 52.1 | 57.2 | top |  |
| 23 | Hyperion Armor of the Defender (10384, suffix 990600) | 69.2 |  |  |  | 69.2 | 62.6 | 68.8 | 71.5 | 66.4 | 55.0 | 59.3 | top |  |
| 24 | Exalted Harness of the Defender (14975, suffix 990600) | 69.2 |  |  |  | 69.2 | 62.6 | 68.8 | 71.5 | 66.4 | 55.0 | 59.3 | top |  |
| 25 | General's Ceremonial Plate (12970) | 65.0 |  |  |  | 65.0 | 63.7 | 70.1 | 67.8 | 61.2 | 61.6 | 66.5 | top |  |
| 27 | Soulforge Embrace (226984) | 59.5 |  |  | 2.9 | 62.4 | 62.4 | 69.7 | 64.9 | 58.9 | 58.7 | 62.8 | set partner |  |
| 28 | Breastplate of Valor (16730) | 64.8 |  |  | 1.5 | 66.3 | 65.3 | 69.5 | 69.6 | 64.6 | 61.3 | 66.0 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Tunic of the Restless (278449) | 67.8 |  |  |  | 67.8 | 64.7 | 60.9 | 69.4 | 66.9 | 50.7 | 55.7 | top |  |
| 34 | Lightforge Breastplate (16726) | 56.6 |  |  | 3.2 | 59.8 | 59.3 | 66.3 | 61.2 | 55.5 | 57.3 | 61.5 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Ritualforged Breastplate (280210) | 62.7 |  |  |  | 62.7 | 66.0 | 64.8 | 60.3 | 56.7 | 58.9 | 62.3 | top |  |
| 43 | Energized Chestplate (18312) | 57.1 |  |  |  | 57.1 | 57.7 | 63.3 | 58.6 | 53.7 | 54.7 | 58.4 | guide |  |
| 56 | Imperial Plate Chest (12422) | 46.6 |  |  | 8.3 | 55.0 | 55.6 | 58.8 | 56.0 | 52.0 | 54.6 | 57.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 63 | Beaststalker's Tunic (16674) | 51.7 |  |  | 1.2 | 52.9 | 50.2 | 55.1 | 57.4 | 53.9 | 44.0 | 47.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Blessed Plate Chest (250594) | 46.3 |  |  | 5.8 | 52.1 | 53.6 | 56.2 | 52.1 | 50.1 | 51.4 | 54.1 | set partner |  |
| 80 | Shadowcraft Tunic (16721) | 48.8 |  |  | 1.2 | 50.0 | 48.0 | 45.2 | 52.4 | 51.5 | 37.6 | 41.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Vest of Elements (16666) | 40.8 |  |  | 3.2 | 44.0 | 43.4 | 49.7 | 44.1 | 41.2 | 39.3 | 42.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Defias Enforcer's Chest (287020) | 38.2 |  |  |  | 38.2 | 35.6 | 36.6 | 41.7 | 40.5 | 30.3 | 33.2 | unvalued: set not in the sim |  |
| 141 | Stormshroud Armor (15056) | 34.6 |  |  | 2.9 | 37.5 | 28.8 | 32.1 | 32.7 | 36.0 | 21.8 | 25.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 167 | Dragonscale Breastplate (8367) | 30.9 |  |  |  | 30.9 | 28.8 | 33.1 | 29.6 | 28.2 | 27.4 | 29.6 | unvalued: unmodelled use |  |
| 170 | Cadaverous Armor (14637) | 28.4 |  |  | 4.1 | 32.5 | 30.0 | 31.4 | 32.1 | 31.3 | 26.4 | 27.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 177 | The Postmaster's Tunic (13388) | 22.4 |  |  | 4.2 | 26.6 | 26.5 | 30.4 | 27.5 | 24.6 | 24.0 | 25.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 183 | Wildheart Vest (16706) | 21.1 |  |  | 4.0 | 25.1 | 25.0 | 29.6 | 26.4 | 22.8 | 23.6 | 25.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 194 | Dreadmist Robe (16700) | 21.4 |  |  | 3.2 | 24.6 | 22.5 | 28.3 | 24.9 | 20.8 | 21.4 | 23.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 216 | Devout Robe (16690) | 17.7 |  |  | 3.2 | 20.9 | 20.8 | 25.5 | 22.2 | 18.6 | 19.3 | 20.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 218 | Magister's Robes (16688) | 16.9 |  |  | 3.2 | 20.1 | 20.2 | 25.5 | 21.0 | 18.0 | 18.3 | 19.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 299 | Twilight Cultist Robe (20407) | 4.2 |  |  |  | 4.2 | 4.3 | 4.7 | 4.3 | 4.1 | 4.0 | 4.3 | unvalued: set not in the sim |  |

## wrist (43 of 1972 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 58.8 |  |  |  | 58.8 | 56.8 | 55.3 | 57.4 | 54.8 | 47.0 | 50.3 | top, current |  |
| 2 | Vambraces of Bound Spirit (278445) | 52.0 |  |  |  | 52.0 | 46.8 | 49.9 | 52.5 | 50.8 | 40.0 | 43.1 | top |  |
| 3 | Bracers of Borrowed Power (280211) | 44.5 |  |  |  | 44.5 | 44.2 | 47.3 | 46.1 | 43.7 | 40.1 | 43.0 | top |  |
| 4 | Kindred Bands (278499) | 45.5 |  |  |  | 45.5 | 45.0 | 43.0 | 46.4 | 44.8 | 35.4 | 38.5 | top |  |
| 5 | Nightwarden Bindings (278977) | 42.1 |  |  |  | 42.1 | 42.6 | 35.2 | 40.9 | 41.0 | 31.5 | 34.2 | top |  |
| 6 | Armplates of Dominion (278685) | 41.8 |  |  |  | 41.8 | 37.8 | 42.0 | 33.3 | 34.2 | 34.1 | 38.9 | top |  |
| 7 | Soulforge Wristguards (226985) | 36.4 |  |  | 2.9 | 39.3 | 36.6 | 40.9 | 40.9 | 37.1 | 33.2 | 35.6 | top, guide |  |
| 8 | Warder's Wristguards (250583) | 39.2 |  |  |  | 39.2 | 32.7 | 36.2 | 40.4 | 37.8 | 26.7 | 28.9 | top, guide |  |
| 9 | Astral Bindings (278300) | 39.9 |  |  |  | 39.9 | 30.7 | 35.0 | 34.1 | 33.3 | 24.5 | 28.7 | top |  |
| 10 | Bearclaw Bracers (278322) | 37.9 |  |  |  | 37.9 | 36.2 | 38.7 | 37.6 | 34.9 | 35.3 | 38.6 | top |  |
| 11 | Vigorsteel Vambraces (13951) | 36.8 |  |  |  | 36.8 | 35.9 | 36.6 | 38.4 | 35.4 | 32.0 | 34.8 | top, guide |  |
| 12 | Sentinel's Wristguards (250582) | 37.1 |  |  |  | 37.1 | 30.9 | 34.3 | 38.2 | 35.4 | 25.8 | 27.9 | top |  |
| 13 | Berserker Bracers (19578) | 35.9 |  |  |  | 35.9 | 35.6 | 37.1 | 37.3 | 35.2 | 33.4 | 35.9 | top |  |
| 14 | Scarlet Forgemaster's Bindings (284091) | 33.6 |  |  |  | 33.6 | 31.9 | 34.2 | 36.4 | 34.3 | 28.3 | 30.9 | top |  |
| 15 | Bracers of Royal Authority (278549) | 33.9 |  |  |  | 33.9 | 36.1 | 34.5 | 32.4 | 30.5 | 34.0 | 35.9 | top |  |
| 16 | Iron-Wrought Cuffs (287023) | 34.6 |  |  |  | 34.6 | 28.3 | 31.8 | 35.7 | 33.3 | 22.9 | 24.7 | top, guide |  |
| 17 | Soulforge Bracers (226970) | 29.0 |  |  | 2.9 | 31.9 | 32.3 | 35.4 | 32.5 | 29.9 | 30.8 | 32.6 | top, guide |  |
| 18 | Bracers of Valor (16735) | 32.3 |  |  | 1.5 | 33.8 | 31.7 | 34.0 | 35.3 | 32.4 | 29.3 | 31.5 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Stillwind's Bindings (278502) | 35.2 |  |  |  | 35.2 | 35.0 | 30.5 | 35.1 | 34.5 | 26.9 | 29.3 | top |  |
| 20 | Dawnbloom Bracers (278545) | 29.9 |  |  |  | 29.9 | 29.9 | 35.1 | 31.3 | 27.7 | 28.0 | 30.0 | top |  |
| 21 | Vambraces of Echoing Stone (279494) | 33.3 |  |  |  | 33.3 | 31.5 | 34.4 | 32.5 | 31.7 | 28.0 | 30.8 | top |  |
| 22 | Gargantuan Wristguards (280010) | 32.3 |  |  |  | 32.3 | 34.0 | 31.3 | 30.9 | 29.0 | 29.7 | 31.5 | top, guide |  |
| 23 | Spike Crested Bracers (280061) | 31.7 |  |  |  | 31.7 | 33.6 | 30.3 | 29.9 | 28.3 | 29.0 | 30.8 | top, guide |  |
| 24 | Hyperion Vambraces of the Defender (10391, suffix 990424) | 32.0 |  |  |  | 32.0 | 28.7 | 31.4 | 33.1 | 30.7 | 25.0 | 27.0 | top |  |
| 25 | Emberplate Armguards of the Monkey (11767, suffix 611) | 30.3 |  |  |  | 30.3 | 28.8 | 30.9 | 33.0 | 30.9 | 26.0 | 28.4 | top |  |
| 26 | Lightforge Bracers (16722) | 27.4 |  |  | 3.2 | 30.6 | 30.1 | 32.9 | 32.1 | 29.6 | 28.4 | 30.3 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Fel Hardened Bracers (18754) | 32.1 |  |  |  | 32.1 | 30.0 | 32.3 | 32.9 | 30.1 | 28.0 | 29.9 | top |  |
| 28 | Forest Stalker's Bracers (19587) | 29.1 |  |  |  | 29.1 | 26.8 | 27.3 | 32.0 | 31.3 | 22.3 | 24.6 | top |  |
| 29 | Berserker Bracers (19580) | 30.6 |  |  |  | 30.6 | 30.4 | 31.6 | 31.8 | 30.1 | 28.5 | 30.6 | top |  |
| 32 | Beaststalker's Bindings (16681) | 27.1 |  |  | 1.2 | 28.2 | 26.0 | 27.4 | 31.2 | 30.1 | 21.8 | 24.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Soulforge Bindings (226977) | 24.7 |  |  | 2.9 | 27.5 | 27.8 | 31.1 | 28.5 | 26.1 | 26.0 | 27.6 | set partner |  |
| 36 | Black Steel Bindings (22205) | 29.4 |  |  |  | 29.4 | 28.7 | 30.3 | 31.0 | 29.1 | 26.6 | 28.7 | guide |  |
| 37 | Battleborn Armbraces (12936) | 30.2 |  |  |  | 30.2 | 31.0 | 27.5 | 26.2 | 26.9 | 25.4 | 27.8 | top |  |
| 47 | Imperial Plate Bracers (12425) | 19.7 |  |  | 8.3 | 28.0 | 28.3 | 29.5 | 28.4 | 26.6 | 28.0 | 29.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 54 | Blessed Plate Bracers (250590) | 20.9 |  |  | 5.8 | 26.7 | 27.3 | 28.3 | 26.8 | 25.5 | 26.6 | 27.9 | guide |  |
| 60 | Blackmist Armguards (12966) | 25.7 |  |  |  | 25.7 | 26.8 | 22.6 | 22.9 | 20.8 | 22.4 | 23.9 | guide |  |
| 71 | Shadowcraft Bracers (16710) | 22.2 |  |  | 1.2 | 23.3 | 21.0 | 21.9 | 26.1 | 25.4 | 17.1 | 19.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Gordok Bracers of Power (18533) | 23.7 |  |  |  | 23.7 | 24.5 | 25.6 | 23.7 | 22.0 | 24.3 | 25.7 | guide |  |
| 101 | Bindings of Elements (16671) | 18.0 |  |  | 3.2 | 21.3 | 22.0 | 22.6 | 21.0 | 19.4 | 19.6 | 20.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Dreadmist Bracers (16703) | 11.6 |  |  | 3.2 | 14.8 | 14.5 | 16.8 | 15.7 | 13.4 | 13.7 | 14.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Devout Bracers (16697) | 8.9 |  |  | 3.2 | 12.1 | 12.0 | 13.6 | 12.7 | 11.1 | 11.3 | 11.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Wildheart Bracers (16714) | 6.0 |  |  | 4.0 | 10.0 | 10.5 | 13.2 | 10.0 | 9.1 | 10.1 | 10.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Magister's Bindings (16683) | 7.4 |  |  | 3.2 | 10.6 | 9.6 | 12.9 | 10.2 | 8.9 | 9.0 | 9.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (46 of 2334 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Suffocating Gauntlets (278418) | 71.1 |  |  |  | 71.1 | 63.0 | 68.0 | 68.8 | 71.5 | 48.5 | 52.5 | top |  |
| 2 | Justice Handguards (280938) | 63.4 |  |  | 5.0 | 68.4 | 63.4 | 70.9 | 69.9 | 65.8 | 56.3 | 60.0 | top, current: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Heavy Thorium Gauntlets (279264) | 62.0 |  |  |  | 62.0 | 53.6 | 58.6 | 63.0 | 59.1 | 46.2 | 49.4 | top, guide |  |
| 4 | Justice Gauntlets (280925) | 58.1 |  |  | 1.6 | 59.7 | 62.8 | 61.5 | 56.7 | 54.5 | 55.8 | 59.0 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 5 | Justice Handguards (273917) | 54.9 |  |  | 5.0 | 59.9 | 55.6 | 62.1 | 61.2 | 57.5 | 49.6 | 52.9 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 6 | Huntmaster's Gauntlets (278277) | 58.7 |  |  |  | 58.7 | 54.9 | 61.8 | 50.8 | 50.1 | 49.3 | 55.1 | top |  |
| 7 | Talons of the Iron Raven (279503) | 60.9 |  |  |  | 60.9 | 45.5 | 52.5 | 47.2 | 51.0 | 33.1 | 40.7 | top |  |
| 8 | Soulforge Handguards (226990) | 57.1 |  |  | 2.9 | 60.0 | 54.2 | 59.7 | 60.7 | 59.2 | 45.0 | 48.2 | top, guide |  |
| 9 | Warder's Gloves (250553) | 57.4 |  |  |  | 57.4 | 48.6 | 53.7 | 59.2 | 55.4 | 40.0 | 43.3 | top, guide |  |
| 10 | Great-Horn Gauntlets (278537) | 57.3 |  |  |  | 57.3 | 58.7 | 55.5 | 53.3 | 51.2 | 53.2 | 57.2 | top |  |
| 11 | Gloves of Bitter Service (278464) | 58.0 |  |  |  | 58.0 | 49.4 | 47.7 | 49.0 | 49.0 | 37.0 | 41.3 | top |  |
| 12 | Deathbone Gauntlets (14622) | 51.3 |  |  | 3.2 | 54.4 | 46.4 | 53.6 | 56.5 | 51.9 | 39.4 | 42.3 | top, guide |  |
| 13 | Sentinel's Gloves (250552) | 54.2 |  |  |  | 54.2 | 45.6 | 50.5 | 55.7 | 51.7 | 38.6 | 41.6 | top, guide |  |
| 14 | Stronghold Gauntlets (12639) | 55.6 |  |  |  | 55.6 | 50.8 | 54.5 | 55.1 | 54.7 | 44.2 | 48.6 | top, guide |  |
| 15 | Mooncrusher Handguards (278924) | 55.4 |  |  |  | 55.4 | 43.7 | 49.6 | 48.0 | 46.9 | 35.9 | 41.4 | top |  |
| 16 | Justice Gauntlets (273909) | 49.9 |  |  | 1.6 | 51.5 | 54.0 | 53.1 | 49.0 | 47.1 | 48.2 | 50.9 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 17 | Stonegrip Gauntlets (13072) | 52.4 |  |  |  | 52.4 | 44.8 | 49.6 | 53.9 | 50.1 | 38.3 | 41.2 | top, guide |  |
| 18 | Chillhowl's Dominion (279493) | 53.2 |  |  |  | 53.2 | 49.7 | 53.6 | 53.8 | 50.3 | 45.7 | 48.6 | top |  |
| 19 | Force Imbued Gauntlets (18383) | 49.4 | 1.9 |  |  | 51.4 | 45.4 | 50.7 | 53.0 | 49.3 | 40.1 | 43.2 | top, guide |  |
| 20 | Octofinger Gauntlets (280086) | 52.8 |  |  |  | 52.8 | 49.3 | 48.7 | 49.3 | 48.9 | 39.2 | 42.2 | top |  |
| 21 | Venomclasp Gauntlets (278938) | 51.2 |  |  |  | 51.2 | 48.8 | 52.8 | 51.7 | 48.4 | 45.7 | 50.1 | top |  |
| 22 | Legionmaster's Handgrips (278988) | 52.8 |  |  |  | 52.8 | 51.8 | 48.6 | 46.3 | 47.0 | 42.5 | 46.7 | top |  |
| 23 | Justice Gloves (280931) | 44.1 |  |  | 0.9 | 45.0 | 44.8 | 52.5 | 46.4 | 42.4 | 42.2 | 45.1 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 24 | Raider Gauntlets (272095) | 50.3 |  |  |  | 50.3 | 50.0 | 52.2 | 52.3 | 49.4 | 47.0 | 50.4 | top |  |
| 25 | Thunderwake Handguards (278510) | 48.4 |  |  |  | 48.4 | 51.3 | 46.8 | 45.3 | 42.9 | 42.6 | 45.3 | top |  |
| 26 | Mourning Handguards (279257) | 45.9 |  |  |  | 45.9 | 42.5 | 47.4 | 50.8 | 47.2 | 36.4 | 40.1 | top |  |
| 27 | Felclaw Gauntlets (278655) | 45.9 |  |  |  | 45.9 | 42.6 | 47.6 | 50.8 | 47.6 | 36.2 | 39.8 | top |  |
| 28 | Boneclenched Gauntlets (14525) | 49.3 |  |  |  | 49.3 | 44.3 | 48.1 | 50.3 | 46.6 | 39.7 | 42.5 | top |  |
| 33 | Soulforge Gauntlets (226975) | 40.3 |  |  | 2.9 | 43.2 | 41.8 | 46.2 | 42.7 | 40.5 | 39.5 | 42.8 | top, guide |  |
| 35 | Voone's Vice Grips (13963) | 44.0 |  |  |  | 44.0 | 45.7 | 39.1 | 41.9 | 40.5 | 36.6 | 39.4 | top |  |
| 36 | Justice Gloves (273913) | 37.9 |  |  | 0.9 | 38.9 | 38.6 | 45.4 | 40.1 | 36.5 | 36.4 | 38.9 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 40 | Raider Gauntlets (272096) | 42.9 |  |  |  | 42.9 | 42.5 | 44.4 | 44.5 | 42.2 | 39.8 | 42.7 | top |  |
| 42 | Gauntlets of Valor (16737) | 41.5 |  |  | 1.5 | 43.1 | 40.5 | 43.2 | 44.0 | 41.5 | 36.9 | 39.3 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Imperial Plate Gauntlets (250589) | 29.4 |  |  | 8.3 | 37.7 | 38.0 | 39.9 | 38.4 | 35.7 | 37.5 | 39.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 64 | Soulforge Fists (226982) | 32.3 |  |  | 2.9 | 35.2 | 35.5 | 39.8 | 36.4 | 33.4 | 33.1 | 35.3 | set partner |  |
| 67 | Blessed Plate Gauntlet (250588) | 31.5 |  |  | 5.8 | 37.3 | 37.3 | 39.3 | 38.2 | 35.6 | 35.7 | 37.8 | set partner |  |
| 77 | Lightforge Gauntlets (16724) | 30.0 |  |  | 3.2 | 33.2 | 34.1 | 36.8 | 33.8 | 31.1 | 33.3 | 35.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Beaststalker's Gloves (16676) | 31.5 |  |  | 1.2 | 32.7 | 30.7 | 34.2 | 35.9 | 33.6 | 26.4 | 28.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Gauntlets of Elements (16672) | 25.2 |  |  | 3.2 | 28.4 | 30.9 | 28.6 | 26.1 | 25.3 | 25.6 | 26.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Shadowcraft Gloves (16712) | 26.9 |  |  | 1.2 | 28.1 | 26.4 | 27.0 | 30.5 | 29.2 | 22.8 | 24.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Dreadmist Wraps (16705) | 21.2 |  |  | 3.2 | 24.5 | 26.4 | 22.7 | 22.5 | 20.4 | 21.8 | 23.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Stormshroud Gloves (21278) | 20.5 |  |  | 2.9 | 23.4 | 23.9 | 19.4 | 19.3 | 20.3 | 19.0 | 20.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 184 | Cadaverous Gloves (14640) | 17.5 |  |  | 4.1 | 21.6 | 21.4 | 22.2 | 22.3 | 20.5 | 20.9 | 21.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 205 | Magister's Gloves (16684) | 11.9 |  |  | 3.2 | 15.1 | 15.2 | 17.8 | 15.8 | 13.8 | 13.9 | 14.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 213 | Devout Gloves (16692) | 11.0 |  |  | 3.2 | 14.2 | 14.2 | 16.2 | 14.9 | 13.0 | 13.2 | 14.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 227 | Wildheart Gloves (16717) | 7.4 |  |  | 4.0 | 11.4 | 12.0 | 13.8 | 11.6 | 10.9 | 10.9 | 11.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (47 of 2168 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Fallen World Girdle (278926) | 77.0 |  |  |  | 77.0 | 72.3 | 78.5 | 82.7 | 76.5 | 66.5 | 71.2 | top, current |  |
| 2 | Primeval Beast Girdle (278393) | 68.6 |  |  |  | 68.6 | 62.5 | 68.9 | 70.0 | 66.2 | 52.8 | 56.7 | top |  |
| 3 | Cord of Ancient Burden (278497) | 64.9 |  |  |  | 64.9 | 51.8 | 55.9 | 70.0 | 67.6 | 38.5 | 42.6 | top |  |
| 4 | Rootbound Girdle (278240) | 67.5 |  |  |  | 67.5 | 64.7 | 63.3 | 66.1 | 62.8 | 53.7 | 57.6 | top |  |
| 5 | Belt of Fallen Kingdoms (278513) | 66.3 |  |  |  | 66.3 | 58.6 | 62.5 | 66.6 | 65.0 | 49.0 | 52.7 | top |  |
| 6 | Warder's Waistguard (250573) | 53.8 |  |  |  | 53.8 | 45.8 | 50.3 | 55.2 | 52.0 | 37.5 | 40.5 | top, guide |  |
| 7 | Darklash Girdle (278951) | 50.5 |  |  |  | 50.5 | 45.1 | 50.7 | 54.2 | 51.6 | 38.3 | 43.0 | top |  |
| 8 | Shattering Star Girdle (278303) | 53.5 |  |  |  | 53.5 | 52.6 | 53.0 | 52.3 | 48.4 | 49.5 | 53.8 | top |  |
| 9 | Girdle of the Drowned (278424) | 50.4 |  |  |  | 50.4 | 53.6 | 52.0 | 47.9 | 45.2 | 47.3 | 50.0 | top |  |
| 10 | Deathbone Girdle (14620) | 48.0 |  |  | 3.2 | 51.1 | 43.8 | 50.5 | 53.1 | 48.6 | 37.4 | 40.2 | top, guide |  |
| 11 | Soulforge Waistguard (226986) | 45.1 |  |  | 2.9 | 48.0 | 45.4 | 51.0 | 49.8 | 45.3 | 41.1 | 44.0 | top, guide |  |
| 12 | Belt of Valor (16736) | 47.4 |  |  | 1.5 | 49.0 | 43.9 | 47.1 | 50.8 | 48.0 | 38.2 | 41.1 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Sentinel's Waistguard (250572) | 49.4 |  |  |  | 49.4 | 41.9 | 46.1 | 50.6 | 47.0 | 35.8 | 38.4 | top, guide |  |
| 14 | Blackmaw Chain Belt (280067) | 48.5 |  |  |  | 48.5 | 40.8 | 43.9 | 49.4 | 50.2 | 30.4 | 33.7 | top |  |
| 15 | Redeemer's Waistcord (272405) | 48.4 |  |  |  | 48.4 | 45.5 | 49.2 | 49.3 | 45.2 | 43.0 | 47.4 | top |  |
| 16 | Lover's Guile (278965) | 49.1 |  |  |  | 49.1 | 48.9 | 43.0 | 49.0 | 48.0 | 39.0 | 42.3 | top |  |
| 17 | Soulforge Belt (226971) | 42.6 |  |  | 2.9 | 45.5 | 48.4 | 46.6 | 43.1 | 40.9 | 42.6 | 44.9 | top, guide |  |
| 18 | Worldbreaker Belt (278989) | 44.0 |  |  |  | 44.0 | 44.8 | 47.9 | 43.1 | 41.2 | 42.9 | 45.7 | top |  |
| 19 | Belt of Endless Marches (278256) | 42.8 |  |  |  | 42.8 | 39.3 | 43.9 | 47.8 | 46.0 | 31.6 | 35.0 | top |  |
| 20 | Handcrafted Mastersmith Girdle (13502) | 45.4 |  |  |  | 45.4 | 44.3 | 47.8 | 47.3 | 45.2 | 41.1 | 44.3 | top |  |
| 21 | Waistguard of Hidden Splendor (278916) | 45.8 |  |  |  | 45.8 | 42.1 | 47.6 | 44.4 | 43.1 | 38.8 | 43.3 | top |  |
| 22 | Brigam Girdle (13142) | 44.5 |  |  |  | 44.5 | 46.9 | 43.4 | 42.4 | 39.4 | 42.2 | 44.9 | top, guide |  |
| 23 | Waistband of Ala'ro (278320) | 44.8 |  |  |  | 44.8 | 46.8 | 45.2 | 43.1 | 40.0 | 39.7 | 42.3 | top |  |
| 24 | Warbelt of the Wildlord (279497) | 43.3 |  |  |  | 43.3 | 46.0 | 44.2 | 41.1 | 37.9 | 42.0 | 44.2 | top |  |
| 25 | Stonewall Girdle (11703) | 43.1 |  |  |  | 43.1 | 39.7 | 44.2 | 44.0 | 41.0 | 36.6 | 39.4 | top |  |
| 26 | Waistguard of the Inexorable (278944) | 40.8 |  |  |  | 40.8 | 41.3 | 43.8 | 41.6 | 37.9 | 40.7 | 43.4 | top |  |
| 29 | Vindicator's Belt (272404) | 40.1 |  |  |  | 40.1 | 41.4 | 42.6 | 39.8 | 37.8 | 39.6 | 41.9 | top, guide |  |
| 30 | Frost Giant Belt (279517) | 40.8 |  |  |  | 40.8 | 39.9 | 42.2 | 39.8 | 37.7 | 39.2 | 42.5 | top |  |
| 31 | Moonsplitter Cord (278308) | 41.6 |  |  |  | 41.6 | 39.0 | 37.1 | 41.1 | 42.4 | 28.1 | 31.7 | top |  |
| 32 | Soulforge Cord (226978) | 35.2 |  |  | 2.9 | 38.1 | 37.3 | 42.2 | 39.0 | 35.7 | 34.9 | 37.7 | set partner |  |
| 38 | Lightforge Belt (16723) | 34.3 |  |  | 3.2 | 37.5 | 39.3 | 40.8 | 36.6 | 34.1 | 35.8 | 37.7 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Officer's Waistguard (250571) | 38.4 |  |  |  | 38.4 | 37.4 | 39.3 | 40.5 | 38.1 | 34.5 | 37.3 | guide |  |
| 41 | Defiler's Plate Girdle (20204) | 36.4 |  |  | 2.8 | 39.2 | 38.0 | 40.3 | 38.4 | 36.5 | 37.1 | 40.2 | set partner |  |
| 51 | Justicar's Waistguard (250575) | 35.9 |  |  |  | 35.9 | 36.3 | 38.0 | 36.4 | 34.1 | 34.1 | 36.4 | guide |  |
| 53 | Clutchlord's Support (275626) | 35.9 |  |  |  | 35.9 | 35.3 | 37.9 | 37.2 | 33.4 | 34.5 | 37.2 | guide |  |
| 60 | Goregasher Support (275623) | 34.3 |  |  |  | 34.3 | 34.2 | 36.4 | 34.8 | 32.0 | 33.9 | 36.2 | guide |  |
| 63 | Imperial Plate Belt (12424) | 25.7 |  |  | 8.3 | 34.0 | 34.3 | 35.9 | 34.6 | 32.2 | 34.0 | 35.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 72 | Blessed Plate Belt (250592) | 27.2 |  |  | 5.8 | 33.0 | 34.0 | 35.2 | 32.8 | 31.7 | 32.8 | 34.3 | set partner |  |
| 96 | Defiler's Chain Girdle (20150) | 27.5 |  |  | 2.8 | 30.3 | 28.2 | 30.1 | 30.1 | 28.5 | 27.0 | 29.5 | set partner |  |
| 102 | Shadowcraft Belt (16713) | 26.3 |  |  | 1.2 | 27.4 | 25.7 | 26.2 | 29.8 | 28.6 | 22.2 | 24.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Cadaverous Belt (14636) | 24.3 |  |  | 4.1 | 28.4 | 25.6 | 26.7 | 28.0 | 27.1 | 22.3 | 23.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 117 | Beaststalker's Belt (16680) | 25.0 |  |  | 1.2 | 26.2 | 25.4 | 27.9 | 28.1 | 26.5 | 22.5 | 24.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Cord of Elements (16673) | 17.5 |  |  | 3.2 | 20.7 | 20.4 | 24.9 | 20.1 | 18.2 | 19.6 | 20.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Wildheart Belt (16716) | 13.6 |  |  | 4.0 | 17.6 | 17.5 | 21.0 | 18.5 | 15.9 | 16.5 | 17.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Dreadmist Belt (16702) | 14.5 |  |  | 3.2 | 17.7 | 17.1 | 20.1 | 17.9 | 15.9 | 15.6 | 16.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 198 | Magister's Belt (16685) | 10.6 |  |  | 3.2 | 13.8 | 13.4 | 17.6 | 13.9 | 12.0 | 12.1 | 12.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 207 | Devout Belt (16696) | 7.3 |  |  | 3.2 | 10.5 | 10.7 | 14.3 | 11.1 | 9.2 | 9.8 | 10.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (46 of 2633 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talusguard Legplates (278920) | 96.3 |  |  |  | 96.3 | 92.8 | 99.4 | 100.1 | 97.4 | 84.1 | 89.5 | top |  |
| 2 | Justice Legguards (280940) | 93.1 |  |  | 5.0 | 98.1 | 94.5 | 97.6 | 96.2 | 90.8 | 80.6 | 85.8 | top, current: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Legguards of the Last Stand (278267) | 96.6 |  |  |  | 96.6 | 86.9 | 96.3 | 97.7 | 94.4 | 71.5 | 77.3 | top |  |
| 4 | Soulforge Legguards (226988) | 83.6 |  |  | 2.9 | 86.5 | 81.0 | 90.5 | 91.3 | 84.2 | 73.2 | 78.3 | top, guide |  |
| 5 | Mortal King Legguards (278486) | 89.4 |  |  |  | 89.4 | 80.4 | 88.2 | 81.5 | 81.9 | 70.8 | 80.3 | top |  |
| 6 | Legplates of Vigilance (22328) | 85.1 |  |  |  | 85.1 | 75.1 | 77.2 | 84.7 | 79.6 | 60.7 | 65.3 | top, guide |  |
| 7 | Justice Legguards (273916) | 79.3 |  |  | 5.0 | 84.3 | 81.1 | 83.9 | 82.6 | 78.0 | 69.1 | 73.6 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 8 | Legplates of Predatory Instinct (278411) | 76.7 |  |  |  | 76.7 | 81.4 | 79.0 | 73.2 | 68.7 | 72.6 | 76.8 | top |  |
| 9 | Legplates of the Eternal Guardian (11927) | 76.9 |  |  |  | 76.9 | 63.0 | 71.5 | 73.7 | 79.6 | 43.1 | 46.7 | top, guide |  |
| 10 | Azerothium Legplates (279265) | 74.9 |  |  |  | 74.9 | 73.0 | 77.0 | 79.2 | 74.0 | 67.6 | 73.0 | top, guide |  |
| 11 | Justice Leggings (280927) | 70.5 |  |  | 1.6 | 72.2 | 70.9 | 79.0 | 71.8 | 67.7 | 67.8 | 72.9 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 12 | Outrider's Chain Leggings (22673) | 76.1 |  |  |  | 76.1 | 71.4 | 69.5 | 78.4 | 77.8 | 57.1 | 63.5 | top |  |
| 13 | Warmaster Legguards (12935) | 77.7 |  |  |  | 77.7 | 67.3 | 72.9 | 73.1 | 75.6 | 52.9 | 57.1 | top, guide |  |
| 14 | Cloudkeeper Legplates (14554) | 69.2 | 4.2 |  |  | 73.4 | 71.4 | 75.2 | 77.5 | 73.7 | 65.4 | 70.4 | top |  |
| 15 | Enriched Thorium Leggings (250596) | 74.0 |  |  |  | 74.0 | 66.4 | 72.7 | 76.6 | 70.9 | 58.0 | 62.6 | top, guide |  |
| 16 | Deathbone Legguards (14623) | 70.2 |  |  | 3.2 | 73.3 | 62.8 | 72.4 | 76.1 | 69.8 | 53.5 | 57.6 | top, guide |  |
| 17 | Outrider's Plate Legguards (22651) | 74.6 |  |  |  | 74.6 | 75.6 | 74.0 | 71.7 | 67.3 | 70.2 | 75.6 | top |  |
| 18 | Justice Legplates (280933) | 67.5 |  |  | 0.9 | 68.4 | 66.2 | 75.0 | 69.1 | 64.6 | 62.1 | 67.4 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 19 | Greatbear Legguards (278958) | 73.7 |  |  |  | 73.7 | 59.1 | 65.2 | 69.6 | 67.8 | 47.0 | 53.7 | top |  |
| 20 | Legplates of Valor (16732) | 65.5 |  |  | 1.5 | 67.1 | 68.8 | 72.2 | 71.9 | 67.7 | 66.6 | 71.0 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Magically Fortified Legguards (284261) | 68.9 |  |  |  | 68.9 | 63.5 | 69.0 | 71.4 | 65.8 | 56.7 | 61.2 | top, guide |  |
| 22 | Wraithplate Leggings (18690) | 69.2 |  |  |  | 69.2 | 65.6 | 71.0 | 69.5 | 68.6 | 58.0 | 62.6 | top, guide |  |
| 23 | Dusksong Dungarees (278294) | 70.5 |  |  |  | 70.5 | 57.2 | 64.6 | 65.7 | 65.3 | 45.4 | 54.1 | top |  |
| 24 | Prestor's Stride (278553) | 66.9 |  |  |  | 66.9 | 65.3 | 65.4 | 69.8 | 66.4 | 53.9 | 58.7 | top |  |
| 27 | Justice Leggings (273908) | 60.2 |  |  | 1.6 | 61.9 | 60.4 | 67.4 | 61.5 | 57.8 | 58.1 | 62.6 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 29 | Enchanted Thorium Leggings (12619) | 65.6 |  |  |  | 65.6 | 59.9 | 65.1 | 67.2 | 62.0 | 54.4 | 58.3 | guide |  |
| 31 | Undertow Legplates (278932) | 61.5 |  |  |  | 61.5 | 61.4 | 66.4 | 58.8 | 58.5 | 57.1 | 61.5 | top |  |
| 33 | Titanic Leggings (22385) | 60.7 |  |  |  | 60.7 | 65.7 | 56.9 | 52.4 | 53.4 | 56.5 | 60.0 | top |  |
| 36 | Justice Legplates (273912) | 58.1 |  |  | 0.9 | 59.0 | 56.8 | 64.3 | 59.4 | 55.7 | 53.3 | 58.0 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 37 | Soulforge Legplates (226972) | 53.0 |  |  | 2.9 | 55.9 | 56.9 | 63.3 | 57.1 | 52.2 | 54.4 | 57.7 | set partner |  |
| 42 | Lightforge Legplates (16728) | 51.7 |  |  | 3.2 | 54.9 | 55.0 | 61.1 | 57.1 | 53.0 | 51.5 | 54.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Soulforge Leggings (226980) | 48.2 |  |  | 2.9 | 51.1 | 51.5 | 58.0 | 52.9 | 48.3 | 48.1 | 51.4 | set partner |  |
| 53 | Blessed Plate Leggings (250591) | 48.4 |  |  | 5.8 | 54.2 | 54.2 | 57.3 | 55.6 | 51.6 | 51.6 | 54.9 | set partner |  |
| 56 | Krol'dok Warplate Legplates (287013) | 54.2 |  |  |  | 54.2 | 47.8 | 52.6 | 56.0 | 51.4 | 42.2 | 45.5 | guide: set not in the sim |  |
| 57 | Imperial Plate Leggings (12429) | 44.0 |  |  | 8.3 | 52.3 | 52.8 | 55.7 | 53.4 | 49.3 | 52.0 | 54.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 76 | Beaststalker's Pants (16678) | 45.2 |  |  | 1.2 | 46.4 | 43.6 | 47.3 | 50.8 | 49.6 | 36.2 | 39.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Shadowcraft Pants (16709) | 40.4 |  |  | 1.2 | 41.5 | 37.8 | 39.4 | 46.4 | 44.7 | 31.0 | 34.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Kilt of Elements (16668) | 29.4 |  |  | 3.2 | 32.6 | 32.3 | 37.2 | 32.3 | 30.5 | 29.2 | 31.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Cadaverous Leggings (14638) | 32.6 |  |  | 4.1 | 36.7 | 33.7 | 35.3 | 36.8 | 34.8 | 30.2 | 32.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 142 | Stormshroud Pants (15057) | 33.3 |  |  | 2.9 | 36.2 | 27.4 | 30.5 | 31.4 | 34.7 | 20.5 | 23.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 152 | Defias Enforcer's Legguards (276746) | 33.5 |  |  |  | 33.5 | 33.4 | 28.7 | 33.6 | 34.7 | 24.8 | 27.0 | unvalued: set not in the sim |  |
| 176 | Wildheart Kilt (16719) | 24.2 |  |  | 4.0 | 28.2 | 28.6 | 31.4 | 28.8 | 25.7 | 27.5 | 28.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Magister's Leggings (16687) | 24.0 |  |  | 3.2 | 27.2 | 29.2 | 27.0 | 25.4 | 23.3 | 24.1 | 25.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 206 | The Postmaster's Trousers (13389) | 18.9 |  |  | 4.2 | 23.0 | 23.0 | 26.8 | 24.0 | 21.1 | 21.0 | 22.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 207 | Dreadmist Leggings (16699) | 20.7 |  |  | 3.2 | 23.9 | 23.7 | 26.5 | 25.0 | 21.9 | 21.7 | 23.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 217 | Devout Skirt (16694) | 16.7 |  |  | 3.2 | 19.9 | 19.8 | 22.8 | 20.9 | 18.1 | 18.3 | 19.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (48 of 2208 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Sabatons (280939) | 69.3 |  |  | 5.0 | 74.3 | 66.1 | 76.0 | 70.0 | 67.5 | 57.8 | 63.8 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Monolith Sabatons (278439) | 73.8 |  |  |  | 73.8 | 68.0 | 68.7 | 71.4 | 67.1 | 56.9 | 60.7 | top, current |  |
| 3 | Dreadbound Sabatons (278974) | 69.7 |  |  |  | 69.7 | 64.6 | 69.5 | 70.9 | 67.9 | 55.4 | 59.4 | top |  |
| 4 | Justice Sabatons (273919) | 61.5 |  |  | 5.0 | 66.5 | 58.9 | 67.6 | 62.7 | 60.6 | 51.2 | 56.5 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 5 | Justice Greaves (280926) | 55.0 |  |  | 1.6 | 56.7 | 55.6 | 60.9 | 55.6 | 53.8 | 52.6 | 56.6 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 6 | Soulforge Sabatons (226991) | 54.2 |  |  | 2.9 | 57.1 | 54.1 | 60.5 | 59.7 | 53.6 | 49.9 | 53.6 | top, guide |  |
| 7 | Justice Treads (280932) | 52.4 |  |  | 0.9 | 53.3 | 51.4 | 60.0 | 53.5 | 50.1 | 47.9 | 52.1 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 8 | Earthshaker Sabatons (278961) | 58.1 |  |  |  | 58.1 | 52.3 | 58.7 | 48.6 | 49.3 | 47.5 | 53.9 | top |  |
| 9 | Broodweaver's Sabatons (279496) | 52.3 |  |  |  | 52.3 | 52.6 | 58.6 | 53.8 | 49.8 | 48.4 | 51.8 | top |  |
| 10 | Depleted Thorium Sabatons (279263) | 54.7 |  |  |  | 54.7 | 55.1 | 57.9 | 55.6 | 51.8 | 52.0 | 55.5 | top, guide |  |
| 11 | Rootbreaker Boots (278214) | 54.3 |  |  |  | 54.3 | 52.8 | 56.1 | 56.4 | 54.7 | 48.8 | 52.6 | top |  |
| 12 | Deathbone Sabatons (14621) | 51.2 |  |  | 3.2 | 54.4 | 46.6 | 54.4 | 56.3 | 51.9 | 39.4 | 42.2 | top, guide |  |
| 13 | Ashleaf Treads (278409) | 55.8 |  |  |  | 55.8 | 51.8 | 47.8 | 53.5 | 49.5 | 42.5 | 45.4 | top |  |
| 14 | Boots of Emerald Lightning (278444) | 54.9 |  |  |  | 54.9 | 54.7 | 53.6 | 55.8 | 53.8 | 43.2 | 46.8 | top |  |
| 15 | Shalehusk Boots (11787) | 55.6 |  |  |  | 55.6 | 47.9 | 53.4 | 52.7 | 53.9 | 38.1 | 41.3 | top |  |
| 16 | Pulsewalker Boots (278919) | 51.4 |  |  |  | 51.4 | 45.9 | 49.0 | 55.0 | 53.8 | 38.6 | 43.5 | top |  |
| 17 | Warder's Sabatons (250563) | 53.5 |  |  |  | 53.5 | 46.4 | 51.0 | 54.8 | 51.8 | 38.6 | 41.7 | top, guide |  |
| 18 | Direclaw Greaves (278459) | 49.7 |  |  |  | 49.7 | 50.1 | 53.6 | 47.5 | 47.4 | 46.7 | 50.0 | top |  |
| 19 | Soulforge Warboots (226974) | 42.6 |  |  | 2.9 | 45.5 | 46.6 | 52.5 | 46.4 | 42.5 | 43.8 | 46.4 | top, guide |  |
| 20 | Stillwater Striders (278930) | 48.3 |  |  |  | 48.3 | 42.1 | 44.5 | 52.3 | 50.9 | 34.8 | 39.6 | top |  |
| 21 | Froststride Sabatons (278316) | 44.3 |  |  |  | 44.3 | 44.5 | 51.8 | 46.2 | 41.4 | 41.6 | 44.5 | top |  |
| 22 | Defiler's Plate Greaves (20208) | 46.3 |  |  | 2.8 | 49.1 | 48.1 | 50.8 | 51.6 | 49.1 | 44.3 | 47.6 | top |  |
| 23 | Boots of Valor (16734) | 47.7 |  |  | 1.5 | 49.2 | 46.8 | 50.2 | 51.5 | 47.3 | 43.5 | 46.8 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Grimy Metal Boots (18521) | 51.2 |  |  |  | 51.2 | 47.1 | 51.3 | 48.6 | 49.1 | 40.8 | 43.6 | top |  |
| 25 | Ribsteel Footguards (13259) | 48.4 |  |  |  | 48.4 | 47.0 | 50.0 | 51.3 | 47.5 | 43.6 | 47.1 | top |  |
| 26 | Justice Greaves (273911) | 46.1 |  |  | 1.6 | 47.8 | 46.8 | 51.2 | 47.1 | 44.8 | 44.2 | 47.8 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 27 | Justice Treads (273915) | 44.3 |  |  | 0.9 | 45.2 | 43.4 | 51.1 | 45.2 | 42.3 | 40.4 | 44.2 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 28 | Sentinel's Sabatons (250562) | 49.4 |  |  |  | 49.4 | 42.7 | 47.0 | 50.5 | 47.1 | 37.0 | 39.7 | top |  |
| 33 | Master Cannoneer Boots (13381) | 47.2 |  |  |  | 47.2 | 45.7 | 48.8 | 46.7 | 46.3 | 39.8 | 42.9 | guide |  |
| 35 | Summitrider Footpads (278274) | 43.8 |  |  |  | 43.8 | 47.9 | 40.6 | 39.2 | 37.0 | 37.9 | 40.1 | top |  |
| 40 | Soulforge Treads (226983) | 36.6 |  |  | 2.9 | 39.5 | 40.1 | 45.9 | 41.0 | 37.2 | 37.3 | 39.8 | set partner |  |
| 41 | Defiler's Chain Greaves (20154) | 38.9 |  |  | 2.8 | 41.7 | 39.2 | 42.9 | 45.5 | 42.3 | 34.6 | 37.7 | set partner |  |
| 43 | Sapphiron's Scale Boots (13070) | 43.3 |  |  |  | 43.3 | 42.5 | 45.0 | 45.4 | 42.6 | 39.6 | 42.6 | guide |  |
| 46 | Lightforge Boots (16725) | 38.3 |  |  | 3.2 | 41.5 | 41.7 | 44.3 | 42.8 | 38.9 | 40.7 | 43.4 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Beaststalker's Boots (16675) | 38.0 |  |  | 1.2 | 39.2 | 36.2 | 38.8 | 43.2 | 41.8 | 30.3 | 33.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Imperial Plate Boots (12426) | 32.1 |  |  | 8.3 | 40.4 | 40.8 | 43.0 | 41.1 | 38.3 | 40.2 | 42.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 55 | Entrenching Boots (22270) | 39.7 |  |  |  | 39.7 | 38.0 | 42.5 | 40.4 | 37.4 | 34.7 | 37.0 | guide |  |
| 76 | Shadowcraft Boots (16711) | 33.8 |  |  | 1.2 | 35.0 | 32.5 | 32.1 | 37.9 | 37.2 | 25.8 | 28.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Blessed Plate Boots (250587) | 28.5 |  |  | 5.8 | 34.3 | 35.1 | 36.7 | 34.5 | 32.8 | 34.0 | 35.8 | set partner |  |
| 122 | Boots of Elements (16670) | 26.9 |  |  | 3.2 | 30.1 | 29.7 | 30.7 | 31.4 | 31.7 | 25.0 | 26.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Cadaverous Walkers (14641) | 25.3 |  |  | 4.1 | 29.4 | 28.4 | 29.9 | 30.9 | 27.3 | 27.9 | 29.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 175 | The Postmaster's Treads (13391) | 17.7 |  |  | 4.2 | 21.9 | 21.5 | 24.7 | 23.0 | 20.0 | 20.2 | 21.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 179 | Dreadmist Sandals (16704) | 19.9 |  |  | 3.2 | 23.1 | 22.5 | 24.3 | 24.3 | 21.2 | 21.1 | 22.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 191 | Wildheart Boots (16715) | 15.5 |  |  | 4.0 | 19.5 | 19.4 | 21.7 | 20.4 | 18.0 | 18.3 | 19.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 194 | Defias Enforcer's Prowlers (287021) | 19.9 |  |  |  | 19.9 | 19.3 | 20.2 | 21.2 | 18.3 | 18.8 | 20.2 | unvalued: set not in the sim |  |
| 218 | Magister's Boots (16682) | 12.4 |  |  | 3.2 | 15.6 | 15.7 | 18.3 | 16.2 | 14.3 | 14.2 | 15.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Devout Sandals (16691) | 11.7 |  |  | 3.2 | 14.9 | 14.8 | 16.9 | 15.7 | 13.6 | 13.9 | 14.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 239 | Stormcloth Boots (10039) | 13.4 |  |  |  | 13.4 | 13.0 | 13.5 | 14.0 | 12.6 | 12.0 | 13.0 | unvalued: set not in the sim |  |

## finger (41 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Basaltus' Seal (278269) | 38.8 |  |  |  | 38.8 | 36.7 | 38.8 | 43.1 | 39.1 | 35.3 | 37.5 | top, current |  |
| 2 | Warden's Signet of Vigilance (275984) | 39.1 |  |  |  | 39.1 | 27.2 | 32.2 | 33.0 | 32.4 | 19.3 | 23.7 | top, current |  |
| 3 | Watcher's Signet of Vigilance (275980) | 36.8 |  |  |  | 36.8 | 25.1 | 30.0 | 30.5 | 30.4 | 17.3 | 21.5 | top |  |
| 4 | Nordrassil's Ward (279518) | 34.2 |  |  |  | 34.2 | 27.2 | 30.0 | 35.3 | 31.9 | 22.9 | 24.8 | top |  |
| 5 | Gloomrunner's Ring (278426) | 34.0 |  |  |  | 34.0 | 35.1 | 27.1 | 32.1 | 31.7 | 25.7 | 27.8 | top |  |
| 6 | The Uncertain Circle (278945) | 34.9 |  |  |  | 34.9 | 27.4 | 30.4 | 31.8 | 33.2 | 19.6 | 24.4 | top |  |
| 7 | Tracker's Signet of Vigilance (275975) | 33.4 |  |  |  | 33.4 | 22.5 | 27.1 | 26.9 | 27.2 | 15.3 | 19.3 | top |  |
| 8 | Purified Loop (278927) | 31.3 |  |  |  | 31.3 | 26.3 | 29.0 | 32.0 | 29.9 | 20.4 | 22.0 | top |  |
| 9 | Band of Fallen Ambition (280212) | 28.7 |  |  |  | 28.7 | 31.4 | 21.6 | 24.9 | 26.9 | 22.1 | 23.4 | top |  |
| 10 | Ring of Root and Star (278506) | 30.5 |  |  |  | 30.5 | 21.8 | 25.7 | 22.9 | 23.5 | 16.3 | 20.4 | top |  |
| 11 | Drakeclaw Band of Eluding (10795, suffix 1769) | 28.4 |  |  |  | 28.4 | 19.3 | 21.5 | 27.0 | 29.7 | 9.4 | 10.7 | top, guide |  |
| 12 | Initiate's Signet of Vigilance (275971) | 28.5 |  |  |  | 28.5 | 18.6 | 22.9 | 21.7 | 22.6 | 12.0 | 15.7 | top |  |
| 13 | Cutthroat's Signet (272408) | 26.8 |  |  |  | 26.8 | 26.8 | 21.6 | 26.3 | 26.3 | 19.3 | 21.1 | top, guide |  |
| 14 | Signet of Darkhallow (278981) | 25.5 |  |  |  | 25.5 | 26.8 | 22.5 | 20.5 | 20.8 | 19.7 | 21.1 | top |  |
| 15 | Ring of Awareness (272409) | 26.2 |  |  |  | 26.2 | 19.0 | 21.1 | 26.8 | 24.7 | 14.2 | 15.4 | top, guide |  |
| 16 | Band of the Bound Wyrm (278395) | 23.7 |  |  |  | 23.7 | 26.5 | 19.0 | 19.8 | 20.1 | 19.6 | 20.7 | top |  |
| 17 | Band of the Steadfast Hero (22331) | 23.7 |  |  |  | 23.7 | 17.9 | 19.6 | 24.4 | 22.1 | 14.2 | 15.4 | top, guide |  |
| 18 | Nighthunt Signet (278547) | 23.0 |  |  |  | 23.0 | 22.0 | 23.0 | 24.4 | 23.2 | 18.6 | 20.1 | top |  |
| 19 | Warden's Signet of Ferocity (275981) | 22.7 |  |  |  | 22.7 | 24.3 | 18.8 | 20.6 | 18.9 | 20.1 | 21.2 | top, guide |  |
| 20 | Warden's Signet of Brilliance (275982) | 23.6 |  |  |  | 23.6 | 21.1 | 21.8 | 23.0 | 22.1 | 18.8 | 21.2 | top, guide |  |
| 21 | Don Julio's Band (19325) | 23.3 |  |  |  | 23.3 | 23.1 | 18.2 | 19.7 | 19.4 | 18.5 | 20.5 | top, guide |  |
| 22 | Ezra's Seal of Authenticity (276396) | 23.2 |  |  |  | 23.2 | 18.1 | 19.4 | 22.4 | 21.6 | 14.0 | 15.1 | top, guide |  |
| 23 | Prismatic Band of Eluding (12017, suffix 1772) | 21.6 |  |  |  | 21.6 | 15.4 | 16.7 | 20.2 | 23.2 | 7.6 | 8.8 | top |  |
| 24 | Innervating Band (18701) | 19.8 |  |  |  | 19.8 | 17.3 | 17.8 | 22.7 | 21.8 | 13.6 | 15.4 | top |  |
| 25 | Watcher's Signet of Ferocity (275976) | 20.8 |  |  |  | 20.8 | 22.5 | 16.9 | 18.5 | 17.2 | 18.3 | 19.3 | top |  |
| 26 | Ring of Last Light (278311) | 22.5 |  |  |  | 22.5 | 22.4 | 18.1 | 18.9 | 18.6 | 19.2 | 21.1 | top |  |
| 27 | Myrmidon's Signet (2246) | 20.7 |  |  |  | 20.7 | 19.4 | 19.5 | 22.5 | 20.0 | 18.1 | 19.7 | top |  |
| 29 | Rune Band of Wizardry (22339) | 20.2 |  |  |  | 20.2 | 22.3 | 16.5 | 16.7 | 17.3 | 16.3 | 17.2 | top, guide |  |
| 30 | Jungle Ring of Eluding (12016, suffix 1771) | 20.7 |  |  |  | 20.7 | 14.7 | 15.9 | 19.2 | 22.1 | 7.1 | 8.2 | top |  |
| 31 | Ring of Demonic Potency (18315) | 21.0 |  |  |  | 21.0 | 14.9 | 16.9 | 21.9 | 19.9 | 10.9 | 12.0 | top |  |
| 36 | Tracker's Signet of Ferocity (275972) | 18.8 |  |  |  | 18.8 | 20.6 | 15.0 | 16.4 | 15.4 | 16.4 | 17.3 | top |  |
| 39 | Venomvessel Ring (280015) | 17.8 |  |  |  | 17.8 | 19.8 | 13.7 | 15.1 | 14.1 | 15.1 | 16.1 | guide |  |
| 47 | Sawyer Family Seal (276333) | 15.6 |  |  |  | 15.6 | 16.8 | 17.5 | 18.3 | 16.1 | 17.8 | 19.0 | top |  |
| 51 | Band of Flesh (13373) | 17.6 |  |  |  | 17.6 | 16.5 | 17.2 | 18.9 | 16.4 | 16.0 | 17.4 | guide |  |
| 55 | Don Mauricio's Band of Domination (22433) | 18.3 |  |  |  | 18.3 | 15.9 | 16.6 | 17.6 | 17.0 | 14.3 | 16.4 | guide |  |
| 62 | Naglering (11669) | 20.1 | -3.0 |  |  | 17.1 | 12.5 | 14.5 | 17.9 | 15.9 | 9.6 | 10.8 | guide |  |
| 64 | Blackstone Ring (17713) | 14.7 |  |  |  | 14.7 | 16.8 | 11.1 | 12.0 | 11.8 | 12.6 | 13.2 | guide |  |
| 65 | Ouroboros Ring (260216) | 15.9 |  |  |  | 15.9 | 15.3 | 16.3 | 16.3 | 14.2 | 15.5 | 16.7 | guide |  |
| 72 | The Postmaster's Seal (13392) | 10.2 |  |  | 4.2 | 14.4 | 14.4 | 14.7 | 14.5 | 13.8 | 12.9 | 13.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 79 | Blood of the Martyr (17045) | 12.8 |  |  |  | 12.8 | 12.5 | 14.2 | 13.4 | 11.5 | 11.1 | 11.9 | guide |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (57 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Arena Grand Master (19024) | 13.7 | 22.8 |  |  | 36.6 | 31.6 | 32.8 | 33.9 | 36.5 | 26.0 | 26.4 | top, guide | yes |
| 2 | Defender's Grip Stabilizer (272440) | 25.0 | 4.5 |  |  | 29.5 | 19.4 | 22.4 | 29.9 | 29.2 | 12.0 | 12.7 | top, guide |  |
| 3 | Onyxia Blood Talisman (18406) | 27.6 |  |  |  | 27.6 | 19.2 | 20.7 | 27.0 | 29.3 | 11.1 | 12.0 | top, current | yes |
| 4 | The Lion Horn of Stormwind (14557) | 15.4 | 13.0 |  |  | 28.3 | 22.1 | 24.0 | 28.6 | 28.2 | 17.6 | 18.1 | top, guide |  |
| 5 | Seed of Eternity (278208) | 26.7 |  |  |  | 26.7 | 18.4 | 21.1 | 27.8 | 25.6 | 12.6 | 13.9 | top |  |
| 6 | Frostwolf Insignia Rank 6 (17909) | 27.5 |  |  |  | 27.5 | 17.6 | 19.9 | 22.1 | 27.3 | 6.3 | 7.2 | top, current: unmodelled use |  |
| 7 | Defiler's Talisman (20072) | 9.0 | 15.4 |  |  | 24.5 | 23.8 | 24.2 | 25.4 | 23.4 | 23.7 | 24.5 | top |  |
| 8 | Vigilance Charm (18370) | 1.7 | 21.3 |  |  | 23.0 | 23.5 | 23.0 | 22.5 | 22.6 | 24.0 | 23.9 | top |  |
| 9 | Defiler's Talisman (21115) | 7.5 | 14.0 |  |  | 21.5 | 20.9 | 21.3 | 22.3 | 20.6 | 20.9 | 21.6 | top |  |
| 10 | Darkmoon Card: Heroism (19287) | 0.0 | 22.2 |  |  | 22.2 | 22.2 | 22.2 | 22.2 | 22.2 | 22.2 | 22.2 | top |  |
| 11 | Cannonball Runner (13382) | 4.3 | 15.0 |  |  | 19.4 | 20.5 | 17.6 | 17.8 | 18.2 | 18.5 | 18.6 | top |  |
| 12 | Ankh of Life (1713) | 0.0 | 19.8 |  |  | 19.8 | 20.0 | 19.8 | 19.8 | 19.8 | 19.8 | 19.8 | top |  |
| 13 | Prism of Duality (278304) | 10.3 | 5.5 |  |  | 15.8 | 18.6 | 11.7 | 12.0 | 13.0 | 13.7 | 13.9 | top |  |
| 14 | Major Recombobulator (18637) | 0.0 | 18.0 |  |  | 18.0 | 18.0 | 18.0 | 18.0 | 18.0 | 18.0 | 18.0 | top |  |
| 15 | Lifestone (833) | 0.0 | 17.1 |  |  | 17.1 | 17.1 | 17.1 | 17.1 | 17.1 | 17.1 | 17.1 | top |  |
| 16 | Mark of Tyranny (13966) | 13.7 | 2.6 |  |  | 16.3 | 11.4 | 12.5 | 13.7 | 16.3 | 5.8 | 6.2 | top, guide |  |
| 17 | Behemoth Bones (280065) | 2.7 | 12.4 |  |  | 15.1 | 15.3 | 15.0 | 15.1 | 15.1 | 15.2 | 15.1 | top |  |
| 18 | Chained Essence of Eranikus (10455) | 0.0 | 14.8 |  |  | 14.8 | 14.8 | 14.8 | 14.8 | 14.8 | 14.8 | 14.8 | top |  |
| 19 | The Hanging Thread (278939) | 14.7 |  |  |  | 14.7 | 12.6 | 14.6 | 14.6 | 11.6 | 11.9 | 13.0 | top |  |
| 20 | Blackhand's Breadth (13965) | 6.0 | 7.8 |  |  | 13.9 | 11.9 | 12.5 | 12.7 | 13.3 | 11.4 | 12.6 | top |  |
| 21 | Smotts' Compass (4130) | 13.7 |  |  |  | 13.7 | 8.8 | 9.9 | 11.1 | 13.7 | 3.2 | 3.6 | guide |  |
| 22 | Frostwolf Insignia Rank 3 (17906) | 13.7 |  |  |  | 13.7 | 8.8 | 9.9 | 11.1 | 13.7 | 3.2 | 3.6 | top, unvalued: unmodelled use |  |
| 23 | Frostwolf Insignia Rank 4 (17907) | 13.7 |  |  |  | 13.7 | 8.8 | 9.9 | 11.1 | 13.7 | 3.2 | 3.6 | top, unvalued: unmodelled use |  |
| 24 | Frostwolf Insignia Rank 5 (17908) | 13.7 |  |  |  | 13.7 | 8.8 | 9.9 | 11.1 | 13.7 | 3.2 | 3.6 | top, unvalued: unmodelled use |  |
| 25 | Mark of Resolution (17759) | 0.0 | 12.9 |  |  | 12.9 | 12.9 | 12.9 | 12.9 | 12.9 | 12.9 | 12.9 | top |  |
| 27 | Left Tusk of Umbrinoth (278990) | 9.5 |  |  |  | 9.5 | 12.1 | 5.7 | 6.0 | 6.9 | 7.5 | 7.7 | top |  |
| 29 | Adaptive Combat Assistant (272437) | 10.4 | 1.2 |  |  | 11.6 | 6.5 | 9.2 | 3.1 | 6.3 | 3.0 | 5.9 | guide |  |
| 30 | Smolderweb's Eye (13213) | 9.2 |  |  |  | 9.2 | 11.4 | 5.7 | 5.7 | 7.1 | 7.4 | 7.6 | guide |  |
| 31 | Shen'dralar Relic (277559) | 10.5 |  |  |  | 10.5 | 8.9 | 10.4 | 9.8 | 8.9 | 8.6 | 9.5 | top, guide |  |
| 37 | Flamebreak Talisman (280071) | 0.0 | 7.9 |  |  | 7.9 | 7.9 | 7.9 | 8.1 | 7.9 | 8.8 | 8.8 | top |  |
| 39 | Force of Will (11810) | 7.7 | 0.2 |  |  | 7.9 | 4.8 | 5.7 | 8.0 | 7.8 | 2.5 | 2.7 | guide |  |
| 41 | Smoking Heart of the Mountain (11811) | 3.0 | 4.6 |  |  | 7.7 | 6.7 | 7.8 | 6.9 | 7.0 | 6.9 | 7.2 | guide |  |
| 43 | Guardian Talisman (1490) | 6.8 |  |  |  | 6.8 | 6.2 | 6.6 | 7.4 | 5.9 | 6.2 | 6.8 | guide |  |
| 44 | Heart of Wyrmthalak (22321) | 0.0 | 6.4 |  |  | 6.4 | 6.4 | 6.4 | 6.5 | 6.4 | 7.1 | 7.1 | guide |  |
| 46 | Briarwood Reed (12930) | 6.5 |  |  |  | 6.5 | 6.7 | 6.4 | 6.1 | 6.7 | 5.2 | 5.5 | guide |  |
| 47 | Ultra-Flash Shadow Reflector (18639) | 6.4 |  |  |  | 6.4 | 4.2 | 6.7 | 5.3 | 3.5 | 3.5 | 4.0 | unvalued: unmodelled use |  |
| 61 | Darkmoon Card: Maelstrom (19289) | 0.0 | 3.4 |  |  | 3.4 | 3.4 | 3.4 | 3.4 | 3.4 | 3.4 | 3.4 | guide |  |
| 78 | Heart of Noxxion (17744) | 1.3 |  |  |  | 1.3 | 0.9 | 1.3 | 0.6 | 1.9 | 1.2 | 1.2 | unvalued: unmodelled use |  |
| 83 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.1 | 0.0 | 0.3 | 0.0 | 1.0 | 1.0 | unvalued: unmodelled use |  |
| 88 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 115 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 117 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (37 of 666 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blade of Necromancy (22332) | 31.2 |  |  |  | 31.2 | 32.4 | 30.8 | 29.5 | 32.2 | 25.0 | 26.3 | top, current |  |
| 2 | Hand of Edward the Odd (2243) | 39.1 |  | -10.6 |  | 28.5 | 30.2 | 30.3 | 26.5 | 29.1 | 20.7 | 22.3 | top, guide |  |
| 3 | Flurry Axe (871) | 0.0 | 24.2 | 5.2 |  | 29.4 | 29.4 | 29.4 | 29.4 | 29.4 | 29.4 | 29.4 | top, guide |  |
| 4 | Dimensional Blade of the Channeler (15219, suffix 990622) | 28.6 |  | -7.1 |  | 21.5 | 21.9 | 21.0 | 20.8 | 21.5 | 16.5 | 18.0 | top, guide |  |
| 5 | Amalgamation Splitter (280207) | 19.0 | 17.8 | -23.0 |  | 13.7 | 11.4 | 11.9 | 16.4 | 15.5 | 7.9 | 9.6 | top |  |
| 6 | Rune Sword of the Channeler (15216, suffix 990606) | 23.9 |  | -11.0 |  | 12.9 | 13.3 | 12.5 | 12.4 | 12.9 | 8.8 | 10.1 | top |  |
| 7 | Bone Slicing Hatchet (18737) | 15.1 |  | -5.3 |  | 9.8 | 7.8 | 8.1 | 12.0 | 11.7 | 4.6 | 5.9 | top |  |
| 8 | Hanzo Sword (8190) | 0.0 | 2.0 | 6.3 |  | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | top |  |
| 9 | Swiftstrike Cudgel (11964) | 11.2 |  | -5.3 |  | 5.9 | 7.1 | 2.6 | 4.1 | 4.9 | 2.6 | 3.1 | top |  |
| 10 | Quel'Serrar (18348) | 9.8 | 17.5 | -25.1 |  | 2.2 | 1.4 | 1.9 | 3.2 | 1.0 | 1.4 | 2.3 | top |  |
| 11 | Eluvi'tor (284042) | 0.0 |  | 3.1 |  | 3.1 | 3.2 | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | top |  |
| 12 | Masterwork Stormhammer (12794) | 0.0 | 3.0 | -0.2 |  | 2.8 | 2.8 | 2.8 | 2.8 | 2.8 | 2.8 | 2.8 | top |  |
| 13 | The Jaw Breaker (22322) | 6.5 |  | -3.8 |  | 2.7 | 0.8 | 1.3 | 1.6 | 2.1 | 0.3 | 1.5 | top |  |
| 14 | Grave Scepter (15863) | 20.0 |  | -19.9 |  | 0.1 | 1.0 | 1.3 | -0.9 | 0.3 | -3.9 | -3.1 | top, guide |  |
| 15 | Silent Fang (13953) | 0.0 |  | -0.9 |  | -0.9 | -0.9 | -0.9 | -0.9 | -0.9 | -0.9 | -0.9 | top, unvalued: unmodelled chance on hit |  |
| 16 | Soul Breaker (13408) | 0.0 | 1.5 | -4.7 |  | -3.2 | -3.2 | -3.2 | -3.2 | -3.2 | -3.2 | -3.2 | top |  |
| 17 | Beastbreaker (278222) | 6.7 |  | -13.6 |  | -6.9 | -7.2 | -7.2 | -6.4 | -7.6 | -7.3 | -6.9 | top |  |
| 18 | Riftbite (278665) | 0.0 |  | -7.3 |  | -7.3 | -7.3 | -7.3 | -7.3 | -7.3 | -7.3 | -7.3 | top |  |
| 19 | Eventide Blade (278221) | 48.5 |  | -57.6 |  | -9.1 | -9.5 | -11.0 | -12.6 | -8.3 | -19.9 | -17.0 | top |  |
| 20 | Well Balanced Axe (18347) | 16.3 |  | -30.3 |  | -13.9 | -15.9 | -15.4 | -11.7 | -12.7 | -18.6 | -17.2 | top |  |
| 21 | Linken's Sword of Mastery (11902) | 0.0 | 13.7 | -25.5 |  | -11.8 | -11.8 | -11.8 | -11.8 | -11.8 | -11.8 | -11.8 | top |  |
| 23 | Talon of Tor'Rel (280012) | 5.0 |  | -18.9 |  | -13.8 | -14.0 | -14.0 | -13.5 | -14.3 | -14.1 | -13.8 | top |  |
| 29 | Fist of Stone (17733) | 8.3 |  | -28.5 |  | -20.2 | -20.8 | -20.4 | -19.4 | -21.2 | -20.9 | -20.1 | unvalued: unmodelled chance on hit |  |
| 33 | Iceblade Hacker (13952) | 0.0 | 48.6 | -69.9 |  | -21.3 | -21.3 | -21.3 | -21.3 | -21.3 | -21.3 | -21.3 | guide |  |
| 41 | Fist of Stone (17943) | 2.0 |  | -28.1 |  | -26.2 | -26.2 | -25.9 | -26.2 | -26.2 | -26.3 | -26.1 | unvalued: unmodelled chance on hit |  |
| 42 | Greenhammer (279261) | 24.6 |  | -51.8 |  | -27.2 | -26.6 | -31.8 | -28.3 | -29.2 | -32.7 | -31.1 | guide |  |
| 47 | Fist of the Damned (10804) | 3.8 |  | -35.2 |  | -31.4 | -32.9 | -32.4 | -31.3 | -31.4 | -34.1 | -33.9 | unvalued: unmodelled chance on hit |  |
| 49 | Mastersmith's Hammer (18048) | 45.6 |  | -81.8 |  | -36.1 | -33.3 | -40.1 | -40.2 | -38.5 | -44.4 | -42.3 | guide |  |
| 51 | Ironwood Blade (279259) | 19.0 |  | -54.5 |  | -35.5 | -33.4 | -39.2 | -38.2 | -39.3 | -37.2 | -36.3 | guide |  |
| 52 | Jang'thraze the Protector (9380) | 0.0 |  | -33.9 |  | -33.9 | -33.9 | -33.9 | -33.9 | -33.9 | -33.9 | -33.9 | unvalued: unmodelled use, chance on hit |  |
| 53 | Jang'thraze the Protector (11086) | 0.0 |  | -33.9 |  | -33.9 | -33.9 | -33.9 | -33.9 | -33.9 | -33.9 | -33.9 | unvalued: unmodelled use, chance on hit |  |
| 55 | Hammer of the Fallen Thane (227935) | 33.1 |  | -69.5 |  | -36.4 | -35.3 | -34.2 | -37.5 | -36.5 | -42.6 | -41.1 | guide: unmodelled chance on hit |  |
| 75 | Elderwild Construction Hammer (281586) | 35.5 |  | -83.6 |  | -48.0 | -47.3 | -46.8 | -48.9 | -48.3 | -54.4 | -52.7 | guide |  |
| 77 | Arbiter's Blade (11784) | 38.1 |  | -87.5 |  | -49.4 | -47.2 | -51.4 | -52.4 | -51.2 | -56.3 | -54.5 | guide |  |
| 132 | Serenity (12781) | 0.0 |  | -80.6 |  | -80.6 | -80.6 | -80.6 | -80.6 | -80.6 | -80.6 | -80.6 | unvalued: unmodelled chance on hit |  |
| 144 | Mass of McGowan (13006) | 9.2 |  | -96.9 |  | -87.6 | -87.7 | -87.9 | -87.4 | -89.0 | -87.3 | -86.7 | guide |  |
| 157 | Demonfork (12621) | 0.0 |  | -93.6 |  | -93.6 | -93.6 | -93.6 | -93.6 | -93.6 | -93.6 | -93.6 | unvalued: unmodelled chance on hit |  |

## offhand (49 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 198.3 |  |  |  | 198.3 | 209.8 | 223.5 | 206.2 | 196.0 | 199.0 | 211.5 | top, top shield, current |  |
| 2 | Bulwark of Lost Seasons (278216) | 198.3 |  |  |  | 198.3 | 200.6 | 220.7 | 210.0 | 198.2 | 191.5 | 204.2 | top, top shield |  |
| 3 | Barrow Bastion (278992) | 198.7 |  |  |  | 198.7 | 196.5 | 216.4 | 206.4 | 198.8 | 183.4 | 195.8 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 182.6 |  |  |  | 182.6 | 188.4 | 205.9 | 192.1 | 181.8 | 182.8 | 195.7 | top, top shield, guide |  |
| 5 | The Immovable Object (19321) | 175.9 |  |  |  | 175.9 | 186.2 | 202.7 | 189.7 | 178.1 | 184.1 | 195.8 | top, top shield, guide |  |
| 6 | Barrier Shield (18499) | 165.6 |  |  |  | 165.6 | 173.5 | 188.7 | 173.5 | 172.9 | 161.9 | 172.2 | top, top shield, guide |  |
| 7 | Intricately Runed Shield (18696) | 162.2 |  |  |  | 162.2 | 172.4 | 187.4 | 174.6 | 164.9 | 169.8 | 180.5 | top, top shield, guide |  |
| 8 | Bloodfur Bulwark (280063) | 164.0 |  |  |  | 164.0 | 170.1 | 185.0 | 171.2 | 169.6 | 157.9 | 168.4 | top, top shield, guide |  |
| 9 | Draconian Deflector (12602) | 166.0 |  |  |  | 166.0 | 165.5 | 182.6 | 175.6 | 166.3 | 156.6 | 167.0 | top, top shield, guide |  |
| 10 | Skullflame Shield (1168) | 150.3 | 8.1 |  |  | 158.4 | 165.2 | 181.5 | 166.8 | 158.0 | 161.4 | 171.3 | top, top shield, guide |  |
| 11 | Petrified Bark Shield (18352) | 153.0 |  |  |  | 153.0 | 163.1 | 178.1 | 164.3 | 156.8 | 161.6 | 171.5 | top, top shield |  |
| 12 | Darrowshire Strongguard (14002) | 158.2 |  |  |  | 158.2 | 161.3 | 177.5 | 167.1 | 159.0 | 155.0 | 165.1 | top, top shield, guide |  |
| 13 | Avalanchion's Stony Hide (18673) | 154.7 |  |  |  | 154.7 | 162.6 | 177.3 | 165.9 | 155.4 | 159.9 | 170.3 | top, top shield |  |
| 14 | Draconian Aegis of the Legion (22336) | 154.6 |  |  |  | 154.6 | 162.2 | 176.5 | 163.4 | 155.4 | 156.7 | 166.8 | top, guide |  |
| 15 | Sacred Protector (16998) | 150.5 |  |  |  | 150.5 | 157.2 | 173.7 | 160.2 | 149.7 | 153.5 | 163.5 | top, guide |  |
| 16 | Masterwork Shield of Blocking (10271, suffix 1678) | 156.6 |  |  |  | 156.6 | 159.3 | 172.8 | 156.1 | 165.4 | 137.1 | 146.3 | top |  |
| 16 | Masterwork Shield of the Defender (10271, suffix 990423) | 149.9 |  |  |  | 149.9 | 153.5 | 168.0 | 159.0 | 150.0 | 147.3 | 157.0 | top |  |
| 17 | Hyperion Shield of Blocking (10367, suffix 1678) | 156.6 |  |  |  | 156.6 | 159.3 | 172.8 | 156.1 | 165.4 | 137.1 | 146.3 | top, top shield |  |
| 17 | Hyperion Shield of the Defender (10367, suffix 990423) | 149.9 |  |  |  | 149.9 | 153.5 | 168.0 | 159.0 | 150.0 | 147.3 | 157.0 | top |  |
| 18 | Exalted Shield of Blocking (14982, suffix 1678) | 156.6 |  |  |  | 156.6 | 159.3 | 172.8 | 156.1 | 165.4 | 137.1 | 146.3 | top, top shield |  |
| 18 | Exalted Shield of the Defender (14982, suffix 990423) | 149.9 |  |  |  | 149.9 | 153.5 | 168.0 | 159.0 | 150.0 | 147.3 | 157.0 | top |  |
| 19 | Rattlecage Buckler (14528) | 148.9 |  |  |  | 148.9 | 155.4 | 172.7 | 157.6 | 147.9 | 150.9 | 160.7 | top |  |
| 20 | Raptorscale Bulwark (280014) | 152.0 |  |  |  | 152.0 | 158.7 | 172.6 | 158.7 | 154.3 | 152.9 | 162.4 | top |  |
| 21 | Antique Bulwark (281637) | 155.5 |  |  |  | 155.5 | 155.6 | 171.3 | 164.7 | 155.1 | 147.6 | 157.5 | top |  |
| 22 | Observer's Shield (18485) | 150.7 |  |  |  | 150.7 | 160.2 | 171.0 | 156.6 | 148.1 | 152.3 | 161.8 | top, guide |  |
| 23 | Mercurial Guard of Blocking (10158, suffix 1678) | 154.4 |  |  |  | 154.4 | 156.9 | 170.2 | 153.7 | 163.1 | 134.8 | 143.8 | top |  |
| 25 | Argent Defender (13243) | 147.4 |  |  |  | 147.4 | 154.3 | 168.9 | 156.7 | 147.5 | 150.7 | 160.6 | top, guide |  |
| 27 | Triumphant Shield of the Monkey (15687, suffix 614) | 148.5 |  |  |  | 148.5 | 153.6 | 167.5 | 159.1 | 150.7 | 147.7 | 157.8 | top |  |
| 28 | Dreadguard's Protector (18756) | 145.9 |  |  |  | 145.9 | 154.2 | 167.6 | 153.9 | 145.9 | 151.3 | 160.7 | top |  |
| 32 | Garrett Family Crest (13083) | 143.5 |  |  |  | 143.5 | 150.7 | 165.4 | 152.8 | 145.4 | 145.6 | 155.1 | guide |  |
| 57 | Blackskull Shield (1169) | 134.0 |  |  |  | 134.0 | 134.9 | 150.4 | 133.2 | 129.2 | 128.4 | 139.3 | guide |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 17.9 |  |  |  | 17.9 | 15.7 | 16.3 | 20.3 | 18.9 | 13.0 | 14.6 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 17.9 |  |  |  | 17.9 | 15.7 | 16.3 | 20.3 | 18.9 | 13.0 | 14.6 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 17.9 |  |  |  | 17.9 | 15.7 | 16.3 | 20.3 | 18.9 | 13.0 | 14.6 | top held |  |
| 95 | Elegant Scepter of the Monkey (15940, suffix 611) | 16.2 |  |  |  | 16.2 | 14.3 | 14.8 | 18.4 | 17.2 | 11.8 | 13.3 | top held |  |
| 96 | Bonecaster's Star of the Monkey (15986, suffix 611) | 16.2 |  |  |  | 16.2 | 14.3 | 14.8 | 18.4 | 17.2 | 11.8 | 13.3 | top held |  |
| 97 | Astral Orb of the Monkey (15987, suffix 611) | 16.2 |  |  |  | 16.2 | 14.3 | 14.8 | 18.4 | 17.2 | 11.8 | 13.3 | top held |  |
| 98 | Resplendent Orb of the Monkey (15988, suffix 611) | 16.2 |  |  |  | 16.2 | 14.3 | 14.8 | 18.4 | 17.2 | 11.8 | 13.3 | top held |  |
| 99 | Despair's End (278405) | 16.1 |  |  |  | 16.1 | 15.5 | 18.0 | 17.1 | 14.3 | 14.2 | 15.3 | top held |  |
| 100 | Tome of the Darkspear Prophecy (272087) | 16.3 |  |  |  | 16.3 | 15.5 | 17.1 | 17.4 | 14.5 | 14.5 | 15.8 | top held |  |
| 101 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 14.6 |  |  |  | 14.6 | 12.9 | 13.3 | 16.6 | 15.4 | 10.6 | 12.0 | top held |  |
| 104 | Councillor's Scepter of the Monkey (15939, suffix 608) | 14.6 |  |  |  | 14.6 | 12.9 | 13.3 | 16.6 | 15.4 | 10.6 | 12.0 | top held |  |
| 106 | Arachnidian Branch of the Monkey (15985, suffix 608) | 14.6 |  |  |  | 14.6 | 12.9 | 13.3 | 16.6 | 15.4 | 10.6 | 12.0 | top held |  |
| 108 | Brightly Glowing Stone (18523) | 14.9 |  |  |  | 14.9 | 14.2 | 14.5 | 15.7 | 13.7 | 13.1 | 14.3 | top held |  |
| 109 | Faintly Glowing Orb (279912) | 14.6 |  |  |  | 14.6 | 14.1 | 14.2 | 15.2 | 13.5 | 12.8 | 13.9 | top held |  |
| 110 | Lei of the Lifegiver (19312) | 13.1 |  |  |  | 13.1 | 13.0 | 15.0 | 13.7 | 11.9 | 11.3 | 12.2 | top held |  |
| 130 | Furbolg Medicine Pouch (16768) | 7.5 |  |  |  | 7.5 | 6.9 | 7.3 | 8.3 | 6.6 | 6.9 | 7.6 | unvalued: unmodelled use |  |
| 149 | Testament of Hope (13315) | 2.6 |  |  |  | 2.6 | 2.8 | 2.6 | 2.5 | 2.7 | 2.1 | 2.2 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -13.0 |  |  |  | -13.0 | -10.8 | -10.4 | -15.1 | -16.1 | -7.4 | -8.6 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 18.9 |  |  |  | 18.9 | 22.7 | 23.5 | 23.4 | 21.7 | 24.9 | 26.1 | top, current |  |
| 2 | Libram of Truth (22400) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Libram of Hope (22401) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Libram of Divinity (23201) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Libram of Divinity (23202) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Libram of Fervor (23203) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 7 | Sentinel's Libram (272434) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Libram of Law (272435) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 9 | Libram of Economy (272436) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Libram of the Wild Sky (278278) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 11 | Libram of Infusion (279248) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

