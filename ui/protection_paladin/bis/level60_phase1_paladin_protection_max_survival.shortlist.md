# Shortlist: paladin_protection_max_survival

Made 2027-01-02 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `2a542a55b6933f115af7`, in 8m9s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.3% (below 8% hit), Defense 440.0 (at 440 Defense), miss+dodge+parry+block 67.9% (below uncrushable).

Final set: hit 7.3% (below 8% hit), Defense 440.0 (at 440 Defense), miss+dodge+parry+block 67.9% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 11.2268, Parry 10.1492, Dodge 8.8221, Hit 8.0520, Crit 7.0206, Block 5.5136
- below 8% hit: Hit 15.6121, Expertise 15.0889, Dodge 9.5613, Parry 9.4510, Crit 7.0382, SpellHaste -6.9318
- above 8% hit: Expertise 12.1874, Dodge 11.6709, Parry 9.7448, Crit 7.5012, Block 6.6825, Hit 6.0634
- below 440 Defense: Parry 17.8076, Dodge 15.8557, Block 10.7893, Expertise 10.5830, Crit 7.6646, SpellHaste -7.3923
- above 440 Defense: Expertise 10.3279, Parry 7.9240, Dodge 7.0771, Hit 6.7158, SpellHaste -6.3625, Crit 5.5228
- below uncrushable: Hit 11.4829, Expertise 9.3896, Crit 7.0507, MeleeHaste 3.6842, Parry 3.5310, Dodge 2.3843
- above uncrushable: Hit 10.8680, Expertise 10.8433, Crit 6.1646, MeleeHaste 5.0623, Parry 2.7451, SpellHaste -2.4136

## head (50 of 2534 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Greathelm (280937) | 94.2 |  |  | 7.9 | 102.2 | 98.6 | 102.0 | 128.8 | 98.3 | 90.0 | 85.2 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Helm of the Unbreakable (278315) | 93.6 |  |  |  | 93.6 | 96.4 | 91.4 | 108.7 | 88.5 | 86.6 | 85.3 | top |  |
| 3 | Vanguard Greathelm (279490) | 90.8 |  |  |  | 90.8 | 89.0 | 87.5 | 107.3 | 90.7 | 88.7 | 84.8 | top |  |
| 4 | Premier Warlord's Scaled Faceguard (274239) | 83.0 |  |  | 6.1 | 89.0 | 86.2 | 83.2 | 101.3 | 87.7 | 93.9 | 90.1 | top |  |
| 5 | Crown of the Crescent Hunt (278302) | 78.5 |  |  |  | 78.5 | 86.3 | 73.9 | 97.1 | 67.0 | 73.4 | 70.1 | top |  |
| 6 | Judgement Crown (16955) | 82.0 |  |  |  | 82.0 | 79.5 | 77.3 | 92.4 | 83.8 | 85.0 | 82.1 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 7 | Helm of the Empty Vessel (278432) | 82.4 |  |  |  | 82.4 | 84.6 | 78.4 | 91.3 | 81.4 | 83.3 | 82.7 | top |  |
| 8 | Soulforge Faceguard (226989) | 71.7 |  |  | 3.8 | 75.5 | 73.8 | 71.9 | 89.4 | 74.4 | 76.4 | 73.2 | top, guide |  |
| 9 | Stalwart Helm (250599) | 75.5 |  |  |  | 75.5 | 88.4 | 67.8 | 78.2 | 75.8 | 82.5 | 79.7 | top, guide |  |
| 10 | Premier Warlord's Lamellar Faceguard (274253) | 69.7 |  |  | 6.1 | 75.7 | 73.5 | 70.2 | 87.8 | 75.2 | 80.9 | 77.9 | top |  |
| 11 | Enriched Thorium Helm (250597) | 72.5 |  |  |  | 72.5 | 70.6 | 70.5 | 86.3 | 71.5 | 67.5 | 64.3 | top, guide |  |
| 12 | Thaloruun, Crown of the Wild King (278488) | 73.3 |  |  |  | 73.3 | 75.9 | 72.8 | 85.9 | 64.8 | 65.4 | 64.0 | top |  |
| 13 | Mask of the Dreadmother (278936) | 66.0 |  |  |  | 66.0 | 65.8 | 66.6 | 85.0 | 59.6 | 54.0 | 51.1 | top |  |
| 14 | Justice Crown (280930) | 72.2 |  |  | 2.9 | 75.1 | 72.7 | 70.3 | 84.4 | 76.6 | 78.1 | 75.8 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 15 | Roostkeeper's Visage (278273) | 68.7 |  |  |  | 68.7 | 72.2 | 69.9 | 82.9 | 65.8 | 60.4 | 58.9 | top |  |
| 16 | Enchanted Thorium Helm (12620) | 67.2 |  |  |  | 67.2 | 64.9 | 65.0 | 82.5 | 63.4 | 61.5 | 58.3 | top, guide |  |
| 17 | Greathelm of the Colossus (278258) | 73.6 |  |  |  | 73.6 | 77.6 | 65.2 | 81.9 | 71.0 | 79.8 | 76.9 | top |  |
| 18 | Lionheart Helm (12640) | 69.8 |  |  |  | 69.8 | 81.5 | 62.5 | 73.9 | 62.4 | 76.5 | 72.3 | top, guide |  |
| 19 | Helm of Valor (16731) | 65.9 |  |  | 2.5 | 68.4 | 65.2 | 63.0 | 81.3 | 64.7 | 68.4 | 65.8 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Helm of Awareness (18313) | 60.0 |  |  |  | 60.0 | 58.4 | 61.2 | 81.3 | 54.9 | 49.5 | 46.9 | top |  |
| 21 | Outlaw's Collar (279253) | 64.9 |  |  |  | 64.9 | 63.6 | 63.1 | 81.1 | 56.7 | 60.9 | 57.3 | top |  |
| 22 | Howling Peak Helm (279515) | 62.4 |  |  |  | 62.4 | 60.7 | 60.5 | 80.3 | 53.9 | 54.7 | 52.4 | top |  |
| 24 | Soulforge Greathelm (226976) | 66.6 |  |  | 3.8 | 70.4 | 68.5 | 66.6 | 79.3 | 69.1 | 72.9 | 70.0 | top |  |
| 25 | Crown of Vigilance (278451) | 68.5 |  |  |  | 68.5 | 66.4 | 64.8 | 79.2 | 66.5 | 71.9 | 68.7 | top |  |
| 26 | The Black Helm (276071) | 64.6 |  |  |  | 64.6 | 62.4 | 62.2 | 78.9 | 61.2 | 59.9 | 56.8 | guide |  |
| 28 | Mask of Festering Madness (278237) | 63.7 |  |  |  | 63.7 | 71.2 | 59.8 | 78.0 | 54.2 | 59.4 | 56.6 | top |  |
| 29 | Crown of the Blackmaw (278960) | 67.1 |  |  |  | 67.1 | 63.6 | 61.6 | 76.9 | 64.1 | 70.0 | 66.8 | top |  |
| 30 | Hood of Fractured Halls (278972) | 64.7 |  |  |  | 64.7 | 76.8 | 59.7 | 75.8 | 57.0 | 64.9 | 62.3 | top |  |
| 31 | Premier Scaled Headguard (274231) | 60.5 |  |  | 6.3 | 66.9 | 64.5 | 62.2 | 76.1 | 65.7 | 70.4 | 67.7 | top |  |
| 32 | Justice Headpiece (280936) | 64.6 |  |  | 1.1 | 65.7 | 63.0 | 61.0 | 75.8 | 66.0 | 69.5 | 67.0 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 33 | Hyperion Helm of the Defender (10388, suffix 990598) | 61.3 |  |  |  | 61.3 | 59.4 | 59.7 | 74.7 | 58.9 | 56.2 | 53.2 | guide |  |
| 36 | Helm of the Executioner (22411) | 66.3 |  |  |  | 66.3 | 74.5 | 57.9 | 73.3 | 62.9 | 74.4 | 71.3 | top, guide |  |
| 37 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 58.4 |  |  |  | 58.4 | 57.0 | 57.7 | 74.3 | 55.2 | 52.9 | 49.9 | guide |  |
| 38 | Lightforge Helm (16727) | 58.3 |  |  | 4.1 | 62.5 | 60.2 | 58.3 | 73.9 | 59.2 | 62.5 | 60.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Starsong Circlet (278457) | 58.6 |  |  |  | 58.6 | 71.8 | 53.7 | 60.2 | 59.3 | 68.0 | 65.0 | top |  |
| 42 | Soulforge Crown (226981) | 58.9 |  |  | 3.8 | 62.7 | 60.5 | 59.3 | 71.5 | 60.7 | 65.4 | 62.5 | set partner |  |
| 46 | Beaststalker's Cap (16677) | 53.4 |  |  | 2.2 | 55.6 | 54.0 | 53.4 | 70.2 | 49.3 | 50.7 | 48.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Grand Crusader's Helm (18718) | 61.5 |  |  |  | 61.5 | 58.5 | 56.9 | 69.4 | 62.1 | 63.8 | 61.3 | guide |  |
| 62 | Blessed Plate Helm (250593) | 49.7 |  |  | 6.7 | 56.4 | 54.3 | 52.7 | 61.5 | 57.9 | 57.4 | 55.8 | set partner |  |
| 65 | Imperial Plate Helm (12427) | 46.0 |  |  | 8.4 | 54.4 | 51.7 | 49.8 | 61.3 | 53.3 | 56.5 | 54.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 69 | Shadowcraft Cap (16707) | 45.8 |  |  | 2.2 | 48.0 | 46.9 | 46.2 | 60.8 | 42.4 | 42.8 | 41.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Coif of Elements (16667) | 37.1 |  |  | 4.1 | 41.3 | 41.0 | 39.4 | 46.8 | 41.9 | 43.4 | 42.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Defias Enforcer's Mask (287019) | 37.7 |  |  |  | 37.7 | 41.0 | 36.3 | 41.5 | 36.5 | 38.4 | 38.8 | unvalued: set not in the sim |  |
| 152 | Dreadmist Mask (16698) | 24.0 |  |  | 4.1 | 28.1 | 29.3 | 27.9 | 32.0 | 29.8 | 30.6 | 29.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | Wildheart Cowl (16720) | 21.1 |  |  | 5.4 | 26.6 | 26.9 | 25.8 | 30.1 | 26.9 | 28.2 | 27.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | The Postmaster's Band (13390) | 20.7 |  |  | 5.0 | 25.7 | 27.0 | 25.9 | 28.8 | 27.4 | 27.6 | 27.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 184 | Devout Crown (16693) | 18.5 |  |  | 4.1 | 22.6 | 23.6 | 22.5 | 26.2 | 23.4 | 24.9 | 24.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Magister's Crown (16686) | 18.6 |  |  | 4.1 | 22.7 | 24.1 | 23.1 | 26.0 | 23.9 | 24.7 | 24.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 233 | Twilight Cultist Cowl (20408) | 3.8 |  |  |  | 3.8 | 3.4 | 3.3 | 4.3 | 3.5 | 3.8 | 3.6 | unvalued: set not in the sim |  |
| 234 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (35 of 623 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 32.2 |  |  |  | 32.2 | 33.6 | 35.6 | 45.9 | 29.5 | 23.1 | 21.5 | top, current | yes |
| 2 | Locket of Forbidden Love (279498) | 39.5 |  |  |  | 39.5 | 43.2 | 40.8 | 45.6 | 33.7 | 35.1 | 34.5 | top |  |
| 3 | Hunter's Trophy (278980) | 33.4 |  |  |  | 33.4 | 45.3 | 29.8 | 38.4 | 28.1 | 35.7 | 33.9 | top |  |
| 4 | Gorget of Remorse (278475) | 32.5 |  |  |  | 32.5 | 40.7 | 31.4 | 33.6 | 31.4 | 33.9 | 34.7 | top |  |
| 5 | Talisman of Evasion (13177) | 25.6 |  |  |  | 25.6 | 26.7 | 30.8 | 40.1 | 20.0 | 10.0 | 8.8 | top, guide |  |
| 6 | Great Bear's Mark (278323) | 34.4 |  |  |  | 34.4 | 38.9 | 35.9 | 40.0 | 32.6 | 29.6 | 29.9 | top |  |
| 7 | Amulet of the Darkmoon (19491) | 30.1 |  |  |  | 30.1 | 29.9 | 29.8 | 39.6 | 25.3 | 23.9 | 23.0 | top |  |
| 8 | Skywarden Pendant (278298) | 29.3 |  |  |  | 29.3 | 36.6 | 27.5 | 34.9 | 23.7 | 28.5 | 26.8 | top |  |
| 9 | Evil Eye Pendant (18381) | 25.3 |  |  |  | 25.3 | 25.6 | 28.2 | 36.4 | 19.3 | 12.4 | 11.2 | top |  |
| 10 | Onyxia Tooth Pendant (18404) | 28.2 |  |  |  | 28.2 | 35.8 | 26.4 | 32.0 | 23.6 | 30.1 | 28.1 | top |  |
| 11 | Horn of Ve'han (275736) | 25.2 |  |  |  | 25.2 | 35.5 | 23.8 | 29.1 | 22.3 | 26.0 | 24.3 | top, guide |  |
| 12 | King's Covenant (278495) | 24.4 |  |  |  | 24.4 | 33.9 | 22.7 | 23.3 | 26.3 | 28.4 | 27.5 | top |  |
| 13 | Verek's Collar (11755) | 20.4 |  |  |  | 20.4 | 21.5 | 23.8 | 30.7 | 18.0 | 11.8 | 10.9 | top, guide |  |
| 14 | Scout's Medallion (19534) | 22.8 |  |  |  | 22.8 | 22.6 | 22.6 | 30.6 | 18.8 | 18.3 | 17.4 | top |  |
| 15 | Prismatic Pendant of Eluding (12048, suffix 1773) | 18.0 |  |  |  | 18.0 | 18.5 | 21.1 | 28.7 | 13.8 | 8.0 | 7.4 | top |  |
| 16 | Shockseed Amulet (278546) | 26.1 |  |  |  | 26.1 | 26.1 | 26.1 | 27.8 | 26.6 | 28.0 | 26.2 | top |  |
| 17 | Medallion of Grand Marshal Morris (13091) | 19.7 |  |  |  | 19.7 | 20.6 | 22.8 | 27.9 | 17.0 | 10.6 | 9.3 | top, guide |  |
| 18 | Whisperchain Amulet (278453) | 24.0 |  |  |  | 24.0 | 23.9 | 23.9 | 27.4 | 23.5 | 26.0 | 24.0 | top |  |
| 19 | Artifact Seeker's Pendant (277202) | 21.7 |  |  |  | 21.7 | 21.6 | 20.8 | 27.3 | 19.8 | 20.3 | 19.5 | top |  |
| 20 | Jungle Necklace of Eluding (12046, suffix 1769) | 17.0 |  |  |  | 17.0 | 17.5 | 20.0 | 27.3 | 13.0 | 7.4 | 6.8 | top |  |
| 21 | Nacreous Shell Necklace (22403) | 18.6 |  |  |  | 18.6 | 26.9 | 16.7 | 19.0 | 18.5 | 23.2 | 22.2 | top, guide |  |
| 22 | Star of Mystaria (12103) | 15.9 |  |  |  | 15.9 | 26.1 | 13.2 | 15.9 | 14.2 | 21.4 | 20.3 | top |  |
| 23 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 15.9 |  |  |  | 15.9 | 16.5 | 19.0 | 25.8 | 12.3 | 6.7 | 6.2 | top |  |
| 25 | Pendant of Celerity (22340) | 18.2 |  |  |  | 18.2 | 25.6 | 16.5 | 21.2 | 14.1 | 17.7 | 16.8 | top |  |
| 26 | Everstaring Abomination Eye (284097) | 17.9 |  |  |  | 17.9 | 25.5 | 15.1 | 19.0 | 16.7 | 23.1 | 21.9 | top |  |
| 29 | Beads of Ogre Might (22150) | 16.5 |  |  |  | 16.5 | 24.2 | 13.9 | 16.6 | 15.2 | 20.7 | 19.8 | top |  |
| 31 | Orb of the Darkmoon (19426) | 20.9 |  |  |  | 20.9 | 21.7 | 20.4 | 22.7 | 23.8 | 22.5 | 21.9 | top, guide |  |
| 38 | Riptide Pendant (278933) | 20.1 |  |  |  | 20.1 | 20.3 | 19.7 | 22.4 | 19.1 | 21.3 | 20.1 | top |  |
| 39 | Eskhandar's Collar (18205) | 19.0 |  |  |  | 19.0 | 19.2 | 18.6 | 21.6 | 17.6 | 20.5 | 19.1 | top |  |
| 45 | Umbrinoth's Heart (278913) | 16.7 |  |  |  | 16.7 | 17.6 | 16.5 | 19.0 | 18.4 | 18.5 | 18.0 | top |  |
| 52 | Archlight Talisman (15856) | 13.1 |  |  |  | 13.1 | 14.0 | 13.2 | 14.7 | 14.7 | 14.4 | 14.0 | guide |  |
| 53 | Beads of Ogre Mojo (22149) | 12.9 |  |  |  | 12.9 | 13.9 | 13.2 | 14.5 | 14.6 | 14.2 | 13.8 | guide |  |
| 79 | Lei of Lilies (1315) | 7.6 |  |  |  | 7.6 | 7.6 | 6.9 | 9.3 | 7.7 | 8.9 | 8.5 | unvalued: unmodelled use |  |
| 80 | Drakefire Amulet (16309) | 7.6 |  |  |  | 7.6 | 7.8 | 6.9 | 9.3 | 7.7 | 9.0 | 8.6 | guide |  |
| 88 | Lady Alizabeth's Pendant (13002) | 6.0 |  |  |  | 6.0 | 6.1 | 5.5 | 7.4 | 6.2 | 7.1 | 6.8 | guide |  |

## shoulder (45 of 2207 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 91.6 |  |  |  | 91.6 | 92.8 | 90.1 | 109.1 | 83.9 | 79.3 | 77.7 | top, current | yes |
| 2 | Justice Pauldrons (280942) | 78.7 |  |  | 7.9 | 86.6 | 84.1 | 83.3 | 100.6 | 84.0 | 85.0 | 81.9 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Pit Lord Pauldrons (278613) | 85.2 |  |  |  | 85.2 | 88.5 | 84.0 | 97.9 | 80.0 | 76.2 | 75.7 | top |  |
| 4 | Defiler's Plate Spaulders (20212) | 71.3 |  |  | 2.3 | 73.6 | 70.0 | 68.6 | 88.8 | 67.5 | 69.4 | 66.9 | top |  |
| 5 | Justice Pauldrons (273918) | 68.6 |  |  | 7.9 | 76.5 | 74.3 | 73.6 | 88.5 | 74.3 | 75.4 | 72.7 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 6 | Drake Root Pauldrons (278394) | 71.0 |  |  |  | 71.0 | 67.1 | 65.9 | 85.6 | 65.0 | 66.7 | 64.2 | top |  |
| 7 | Premier General's Scaled Pauldrons (274241) | 67.0 |  |  | 6.1 | 73.1 | 70.5 | 67.7 | 83.0 | 73.3 | 76.9 | 74.3 | top |  |
| 8 | Soulforge Pauldrons (226987) | 62.0 |  |  | 3.8 | 65.8 | 63.1 | 64.7 | 82.5 | 62.3 | 58.7 | 55.5 | top, guide |  |
| 9 | Defiler's Lamellar Spaulders (20184) | 67.7 |  |  |  | 67.7 | 64.5 | 63.5 | 82.4 | 61.6 | 63.1 | 60.7 | top |  |
| 10 | Stockade Pauldrons (14552) | 64.6 |  |  |  | 64.6 | 63.0 | 63.7 | 79.2 | 61.9 | 57.4 | 54.3 | top, guide |  |
| 11 | Darkspear Epaulets (272106) | 62.2 |  |  |  | 62.2 | 59.7 | 60.5 | 78.7 | 52.3 | 53.3 | 50.3 | top |  |
| 12 | Pauldrons of Zin-Azshari (278526) | 71.7 |  |  |  | 71.7 | 73.2 | 68.3 | 78.6 | 71.4 | 71.8 | 71.3 | top |  |
| 13 | Justice Spaulders (280929) | 67.8 |  |  | 2.9 | 70.7 | 76.3 | 64.0 | 77.3 | 69.6 | 76.6 | 73.9 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 14 | Premier General's Lamellar Pauldrons (274255) | 59.6 |  |  | 6.1 | 65.7 | 63.3 | 60.8 | 75.9 | 64.9 | 69.6 | 67.1 | top |  |
| 15 | Spaulders of Valor (16733) | 59.4 |  |  | 2.5 | 62.0 | 59.3 | 59.1 | 75.5 | 57.1 | 56.7 | 54.2 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Mantle of the Greatstag (278212) | 57.6 |  |  |  | 57.6 | 57.6 | 59.1 | 75.2 | 51.6 | 45.4 | 42.6 | top |  |
| 17 | Darkspear Mantle (272107) | 65.1 |  |  |  | 65.1 | 62.1 | 60.3 | 74.7 | 63.4 | 68.5 | 65.2 | top |  |
| 18 | Darkspear Spaulders (272108) | 64.4 |  |  |  | 64.4 | 61.2 | 59.1 | 74.5 | 61.5 | 68.0 | 64.7 | top |  |
| 19 | Justice Epaulets (280935) | 62.2 |  |  | 1.1 | 63.4 | 60.4 | 59.3 | 72.5 | 61.7 | 66.2 | 63.2 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 20 | Spaulders of the King's Hunt (278410) | 59.8 |  |  |  | 59.8 | 66.4 | 55.5 | 72.4 | 52.0 | 58.4 | 55.8 | top |  |
| 21 | Doomwarden Spaulders (278987) | 59.7 |  |  |  | 59.7 | 64.4 | 61.1 | 70.8 | 56.3 | 51.6 | 51.1 | top |  |
| 23 | Patient Terror Pauldrons (278425) | 59.3 |  |  |  | 59.3 | 56.9 | 55.6 | 68.5 | 57.0 | 62.3 | 59.3 | top |  |
| 24 | Pauldrons of Shattered Summits (278915) | 63.4 |  |  |  | 63.4 | 68.0 | 57.2 | 68.5 | 57.9 | 67.0 | 63.6 | top |  |
| 25 | Ebonsteel Spaulders (12557) | 55.9 |  |  |  | 55.9 | 53.1 | 51.5 | 67.8 | 52.0 | 55.1 | 52.8 | guide |  |
| 26 | Soulforge Spaulders (226969) | 57.9 |  |  | 3.8 | 61.7 | 63.2 | 58.9 | 67.7 | 60.2 | 61.5 | 61.3 | top, guide |  |
| 28 | Lightforge Spaulders (16729) | 54.9 |  |  | 4.1 | 59.0 | 63.4 | 53.5 | 67.1 | 55.1 | 62.3 | 59.9 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Justice Spaulders (273910) | 57.9 |  |  | 2.9 | 60.8 | 65.2 | 55.1 | 66.5 | 59.8 | 65.6 | 63.4 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 33 | Warder's Pauldrons (250578) | 51.8 |  |  |  | 51.8 | 50.6 | 52.0 | 64.3 | 49.0 | 43.6 | 41.0 | guide |  |
| 34 | Premier Scaled Shoulders (274233) | 50.1 |  |  | 6.3 | 56.5 | 54.2 | 52.1 | 64.0 | 56.1 | 59.1 | 57.2 | top |  |
| 35 | Bile-etched Spaulders (18384) | 52.3 |  |  |  | 52.3 | 50.5 | 50.9 | 63.5 | 49.1 | 46.7 | 44.5 | guide |  |
| 41 | Justice Epaulets (273914) | 52.7 |  |  | 1.1 | 53.8 | 51.2 | 50.4 | 61.7 | 51.8 | 56.2 | 53.5 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 51 | Slamshot Shoulders (13166) | 50.6 |  |  |  | 50.6 | 51.6 | 44.9 | 57.8 | 48.4 | 55.1 | 52.8 | guide |  |
| 62 | Soulforge Epaulets (226979) | 43.6 |  |  | 3.8 | 47.4 | 45.1 | 43.8 | 54.3 | 46.6 | 49.4 | 47.7 | set partner |  |
| 68 | Beaststalker's Mantle (16679) | 40.0 |  |  | 2.2 | 42.2 | 40.7 | 39.9 | 52.2 | 38.4 | 40.4 | 38.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Shadowcraft Spaulders (16708) | 38.4 |  |  | 2.2 | 40.5 | 40.8 | 39.3 | 52.0 | 33.9 | 33.8 | 32.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Blessed Plate Pauldrons (250586) | 37.8 |  |  | 6.7 | 44.5 | 42.7 | 41.5 | 48.9 | 45.2 | 45.5 | 44.2 | set partner |  |
| 84 | Imperial Plate Shoulders (12428) | 34.9 |  |  | 8.4 | 43.3 | 41.1 | 39.8 | 48.6 | 42.3 | 44.7 | 43.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 96 | Stormshroud Shoulders (15058) | 32.4 |  |  | 2.2 | 34.6 | 34.7 | 36.3 | 45.5 | 31.1 | 29.9 | 27.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 130 | Pauldrons of Elements (16669) | 28.8 |  |  | 4.1 | 33.0 | 31.7 | 31.0 | 37.4 | 32.2 | 35.1 | 33.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Dreadmist Mantle (16701) | 21.0 |  |  | 4.1 | 25.1 | 25.8 | 24.6 | 28.5 | 26.4 | 27.3 | 26.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Defias Enforcer's Shoulderpads (276741) | 23.9 |  |  |  | 23.9 | 23.4 | 22.3 | 27.4 | 22.8 | 25.5 | 24.3 | unvalued: set not in the sim |  |
| 160 | Wildheart Spaulders (16718) | 18.7 |  |  | 5.4 | 24.1 | 24.4 | 23.6 | 27.3 | 24.6 | 25.7 | 25.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | Magister's Mantle (16689) | 13.3 |  |  | 4.1 | 17.5 | 18.4 | 17.7 | 19.7 | 18.2 | 18.7 | 18.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 209 | Devout Mantle (16695) | 9.5 |  |  | 4.1 | 13.6 | 14.4 | 14.0 | 15.5 | 13.9 | 14.6 | 14.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 237 | Twilight Cultist Mantle (20406) | 3.5 |  |  |  | 3.5 | 3.1 | 3.1 | 4.0 | 3.3 | 3.5 | 3.3 | unvalued: set not in the sim |  |

## back (30 of 1466 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 35.0 |  |  |  | 35.0 | 35.1 | 37.5 | 50.8 | 28.5 | 23.0 | 21.7 | top, current | yes |
| 2 | Cloak of the Verdant Conclave (278446) | 42.1 |  |  |  | 42.1 | 48.7 | 44.9 | 48.2 | 38.9 | 33.4 | 34.5 | top |  |
| 3 | Omenfur Pelt (278962) | 39.3 |  |  |  | 39.3 | 48.5 | 36.2 | 47.4 | 32.6 | 38.1 | 36.2 | top |  |
| 4 | Regent's Veil (278550) | 35.1 |  |  |  | 35.1 | 42.8 | 32.7 | 40.8 | 32.9 | 37.3 | 35.3 | top |  |
| 5 | Cloak of the Unerring (278412) | 32.7 |  |  |  | 32.7 | 39.9 | 29.5 | 36.9 | 29.7 | 34.8 | 33.4 | top |  |
| 6 | Astral Veil (278539) | 30.6 |  |  |  | 30.6 | 39.7 | 28.0 | 31.8 | 31.4 | 36.0 | 34.6 | top |  |
| 7 | Phantom Commander Cloak (278259) | 27.8 |  |  |  | 27.8 | 27.0 | 28.0 | 37.6 | 21.3 | 18.7 | 17.9 | top |  |
| 8 | Eskhandar's Pelt (18204) | 27.7 |  |  |  | 27.7 | 35.1 | 25.1 | 29.4 | 24.8 | 32.4 | 30.4 | top |  |
| 9 | Shroud of Bygone Thrones (278514) | 27.0 |  |  |  | 27.0 | 27.1 | 26.5 | 34.3 | 24.2 | 24.4 | 23.5 | top |  |
| 10 | Decayer's Drape (278270) | 27.4 |  |  |  | 27.4 | 34.2 | 25.0 | 26.2 | 27.9 | 32.1 | 30.4 | top |  |
| 11 | Shadow Prowler's Cloak (22269) | 25.8 |  |  |  | 25.8 | 25.2 | 25.3 | 34.2 | 21.3 | 20.7 | 19.7 | top |  |
| 12 | Stoneskin Gargoyle Cape (13397) | 26.1 |  |  |  | 26.1 | 25.9 | 24.8 | 32.9 | 24.0 | 25.1 | 24.0 | top |  |
| 13 | Stalwart Cloak (272415) | 25.3 |  |  |  | 25.3 | 32.8 | 21.8 | 28.2 | 23.9 | 31.2 | 29.6 | top, guide |  |
| 14 | Redoubt Cloak (18495) | 24.1 |  |  |  | 24.1 | 24.5 | 25.3 | 32.0 | 22.2 | 19.1 | 17.7 | top, guide |  |
| 15 | Predator's Shroud (287044) | 23.7 |  |  |  | 23.7 | 23.4 | 22.7 | 30.2 | 21.3 | 22.0 | 21.1 | top |  |
| 16 | The Emperor's New Cape (11930) | 22.8 |  |  |  | 22.8 | 22.5 | 21.7 | 29.2 | 20.7 | 21.8 | 20.8 | top |  |
| 17 | Blisterbane Wrap (12552) | 21.4 |  |  |  | 21.4 | 20.6 | 21.4 | 28.7 | 17.1 | 16.0 | 15.1 | top |  |
| 18 | Arcanoweave Cloak (272411) | 20.1 |  |  |  | 20.1 | 28.2 | 18.3 | 19.6 | 20.6 | 23.7 | 22.9 | top, guide |  |
| 19 | Drape of the Black March (278917) | 25.1 |  |  |  | 25.1 | 25.4 | 25.3 | 28.1 | 23.9 | 26.4 | 24.6 | top |  |
| 20 | Howler's Furs (272414) | 20.5 |  |  |  | 20.5 | 28.0 | 17.5 | 21.2 | 19.0 | 24.9 | 23.8 | top |  |
| 21 | Drape of the Black Thorn (278215) | 24.2 |  |  |  | 24.2 | 24.2 | 23.3 | 27.7 | 22.7 | 26.0 | 24.5 | top |  |
| 22 | Sapphiron Drape (17078) | 23.9 |  |  |  | 23.9 | 25.1 | 24.2 | 27.2 | 25.6 | 25.7 | 24.6 | top |  |
| 23 | Cape of the Black Baron (13340) | 20.5 |  |  |  | 20.5 | 20.0 | 20.5 | 27.0 | 16.2 | 14.5 | 14.0 | top |  |
| 27 | Fel Cape (279269) | 22.1 |  |  |  | 22.1 | 21.9 | 21.2 | 25.9 | 20.6 | 24.3 | 22.6 | top, guide |  |
| 28 | Bloodmoon Cloak (12967) | 19.8 |  |  |  | 19.8 | 20.2 | 19.8 | 25.8 | 19.4 | 19.4 | 18.2 | guide |  |
| 40 | Chromatic Cloak (18509) | 20.5 |  |  |  | 20.5 | 19.9 | 20.3 | 24.0 | 18.8 | 22.2 | 20.2 | top |  |
| 51 | Cloak of the Tidemistress (276737) | 19.0 |  |  |  | 19.0 | 22.7 | 16.7 | 21.9 | 18.3 | 22.9 | 21.8 | top, guide |  |
| 56 | Regal Direhorn Drape (280045) | 20.2 |  |  |  | 20.2 | 20.5 | 19.2 | 22.4 | 21.7 | 21.7 | 21.0 | top, guide |  |
| 57 | Pale Moon Cloak (18734) | 19.6 |  |  |  | 19.6 | 21.3 | 18.0 | 22.3 | 19.3 | 22.3 | 21.1 | top |  |
| 60 | Cloak of Wild Majesty (280205) | 18.3 |  |  |  | 18.3 | 13.9 | 15.4 | 16.1 | 15.0 | 21.3 | 21.8 | top |  |

## chest (48 of 3265 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Chestguard (280941) | 104.9 |  |  | 7.9 | 112.8 | 107.9 | 111.9 | 142.8 | 107.1 | 98.8 | 93.3 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Warden's Resolve (278979) | 116.1 |  |  |  | 116.1 | 111.2 | 110.1 | 135.9 | 108.4 | 112.0 | 107.6 | top |  |
| 3 | Convergence Plate (278500) | 103.9 |  |  |  | 103.9 | 105.0 | 98.2 | 114.9 | 103.5 | 105.0 | 103.7 | top |  |
| 4 | Breastplate of the Chromatic Flight (12895) | 93.0 |  |  |  | 93.0 | 89.2 | 88.6 | 114.2 | 85.4 | 84.7 | 80.9 | top, guide |  |
| 5 | Justice Breastplate (280928) | 99.5 |  |  | 2.9 | 102.4 | 104.8 | 97.5 | 112.8 | 101.2 | 102.9 | 102.4 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 6 | Ironoak Breastplate (278207) | 91.2 |  |  |  | 91.2 | 87.8 | 87.5 | 111.8 | 86.2 | 85.2 | 80.7 | top |  |
| 7 | Soulforge Chestguards (226992) | 91.8 |  |  | 3.8 | 95.6 | 97.8 | 92.9 | 109.9 | 92.7 | 92.8 | 91.1 | top, guide |  |
| 8 | Warplate of Burden (278452) | 90.8 |  |  |  | 90.8 | 85.4 | 85.5 | 107.5 | 81.0 | 81.7 | 78.4 | top |  |
| 9 | Premier Warlord's Scaled Chestplate (274238) | 86.8 |  |  | 6.1 | 92.8 | 88.8 | 86.0 | 106.9 | 89.1 | 97.7 | 93.5 | top |  |
| 10 | Premier Warlord's Lamellar Chestplate (274252) | 82.9 |  |  | 6.1 | 89.0 | 85.6 | 82.6 | 102.7 | 87.2 | 94.0 | 90.2 | top |  |
| 11 | Warrior's Embrace (10845) | 75.3 |  |  |  | 75.3 | 73.5 | 77.8 | 101.4 | 67.0 | 57.3 | 53.8 | top |  |
| 12 | Cuirass of the Broken Oath (278275) | 80.8 |  |  |  | 80.8 | 78.4 | 78.7 | 100.9 | 69.8 | 73.5 | 69.5 | top |  |
| 13 | Deathbone Chestplate (14624) | 74.8 |  |  | 4.9 | 79.7 | 77.8 | 80.9 | 100.4 | 72.9 | 65.1 | 61.2 | top, guide |  |
| 14 | Ornate Adamantium Breastplate (15413) | 80.5 |  |  |  | 80.5 | 77.8 | 77.5 | 99.5 | 75.7 | 74.5 | 70.6 | top, guide |  |
| 15 | Dynastic Breastplate (279486) | 88.8 |  |  |  | 88.8 | 94.3 | 80.1 | 98.4 | 82.9 | 96.0 | 91.3 | top |  |
| 16 | Scarletfang Vest (278935) | 79.3 |  |  |  | 79.3 | 96.6 | 76.0 | 93.8 | 64.5 | 69.2 | 68.0 | top |  |
| 17 | Enriched Thorium Breastplate (250595) | 78.5 |  |  |  | 78.5 | 75.8 | 75.8 | 94.8 | 75.8 | 73.1 | 69.4 | top, guide |  |
| 18 | Kromcrush's Chestplate (18503) | 76.7 |  |  |  | 76.7 | 74.0 | 74.0 | 94.2 | 72.0 | 69.7 | 66.1 | top |  |
| 19 | Justice Tunic (280934) | 80.5 |  |  | 1.1 | 81.6 | 77.8 | 76.3 | 93.8 | 79.4 | 85.3 | 81.5 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 20 | Enchanted Thorium Breastplate (12618) | 75.8 |  |  |  | 75.8 | 72.7 | 72.6 | 92.4 | 71.5 | 70.3 | 66.7 | top, guide |  |
| 22 | Soulforge Breastplate (226973) | 76.6 |  |  | 3.8 | 80.4 | 77.6 | 75.7 | 90.4 | 79.1 | 83.0 | 79.7 | top |  |
| 23 | Tunic of the Restless (278449) | 72.2 |  |  |  | 72.2 | 79.8 | 67.9 | 89.3 | 61.3 | 67.3 | 63.9 | top |  |
| 25 | Breastplate of Valor (16730) | 72.5 |  |  | 2.5 | 75.0 | 70.9 | 68.9 | 89.0 | 70.5 | 74.2 | 71.4 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Doomseer Breastplate (278956) | 76.9 |  |  |  | 76.9 | 72.5 | 71.2 | 86.9 | 75.1 | 78.9 | 75.4 | top |  |
| 35 | Aerieguard Breastplate (278296) | 71.2 |  |  |  | 71.2 | 68.3 | 66.2 | 82.2 | 70.6 | 74.4 | 71.7 | top |  |
| 38 | General's Ceremonial Plate (12970) | 68.7 |  |  |  | 68.7 | 65.1 | 61.8 | 81.9 | 66.6 | 73.9 | 70.6 | top |  |
| 41 | Premier Scaled Breastplate (274230) | 63.7 |  |  | 6.3 | 70.0 | 66.8 | 64.6 | 80.5 | 67.5 | 73.5 | 70.6 | top |  |
| 43 | Soulforge Embrace (226984) | 65.4 |  |  | 3.8 | 69.2 | 66.2 | 63.9 | 79.7 | 68.5 | 72.8 | 70.1 | set partner |  |
| 46 | Ritualforged Breastplate (280210) | 71.6 |  |  |  | 71.6 | 77.9 | 65.6 | 78.4 | 72.1 | 78.0 | 75.4 | top |  |
| 49 | Lightforge Breastplate (16726) | 63.2 |  |  | 4.1 | 67.3 | 64.1 | 62.2 | 77.5 | 64.7 | 70.4 | 67.6 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Blightbark Hauberk (278251) | 65.5 |  |  |  | 65.5 | 76.6 | 59.4 | 70.5 | 65.4 | 73.6 | 70.8 | top |  |
| 55 | Beaststalker's Tunic (16674) | 58.4 |  |  | 2.2 | 60.6 | 58.5 | 58.0 | 75.5 | 53.8 | 54.6 | 52.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Energized Chestplate (18312) | 65.0 |  |  |  | 65.0 | 62.4 | 59.9 | 74.2 | 65.1 | 67.9 | 65.6 | guide |  |
| 67 | Imperial Plate Chest (12422) | 52.8 |  |  | 8.4 | 61.2 | 57.8 | 55.8 | 69.1 | 59.7 | 63.3 | 61.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 68 | Shadowcraft Tunic (16721) | 53.2 |  |  | 2.2 | 55.4 | 59.9 | 52.4 | 68.9 | 46.7 | 49.7 | 47.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Blessed Plate Chest (250594) | 54.6 |  |  | 6.7 | 61.3 | 58.2 | 56.5 | 67.7 | 61.3 | 62.2 | 60.5 | set partner |  |
| 88 | Bloodmail Hauberk (14611) | 45.4 |  |  | 5.0 | 50.4 | 50.1 | 50.5 | 63.8 | 47.8 | 46.2 | 44.4 | set partner |  |
| 104 | Defias Enforcer's Chest (287020) | 44.6 |  |  |  | 44.6 | 43.3 | 43.1 | 56.8 | 38.4 | 37.2 | 35.8 | unvalued: set not in the sim |  |
| 113 | Vest of Elements (16666) | 45.9 |  |  | 4.1 | 50.1 | 49.1 | 48.0 | 55.3 | 51.7 | 52.3 | 50.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Stormshroud Armor (15056) | 32.6 |  |  | 2.2 | 34.8 | 34.5 | 37.5 | 44.6 | 29.4 | 28.4 | 25.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 169 | Cadaverous Armor (14637) | 30.1 |  |  | 3.8 | 33.9 | 33.5 | 33.1 | 40.5 | 32.3 | 31.7 | 30.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 179 | Dragonscale Breastplate (8367) | 30.7 |  |  |  | 30.7 | 28.9 | 28.9 | 37.4 | 31.1 | 33.3 | 31.5 | unvalued: unmodelled use |  |
| 188 | The Postmaster's Tunic (13388) | 25.7 |  |  | 5.0 | 30.6 | 31.7 | 30.3 | 34.2 | 32.7 | 32.9 | 32.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 194 | Wildheart Vest (16706) | 23.0 |  |  | 5.4 | 28.4 | 28.4 | 27.3 | 32.8 | 28.4 | 30.5 | 29.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 213 | Dreadmist Robe (16700) | 21.5 |  |  | 4.1 | 25.6 | 25.6 | 24.9 | 29.4 | 25.5 | 28.8 | 27.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 231 | Devout Robe (16690) | 19.6 |  |  | 4.1 | 23.7 | 24.6 | 23.5 | 27.4 | 24.4 | 25.9 | 25.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 233 | Magister's Robes (16688) | 19.5 |  |  | 4.1 | 23.6 | 24.8 | 23.8 | 26.8 | 24.8 | 25.4 | 24.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 302 | Twilight Cultist Robe (20407) | 4.6 |  |  |  | 4.6 | 4.1 | 4.1 | 5.3 | 4.3 | 4.6 | 4.4 | unvalued: set not in the sim |  |

## wrist (44 of 1976 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 60.8 |  |  |  | 60.8 | 66.5 | 57.4 | 69.5 | 59.7 | 61.4 | 58.5 | top, current | yes |
| 2 | Vambraces of Bound Spirit (278445) | 51.9 |  |  |  | 51.9 | 49.6 | 49.2 | 67.1 | 48.2 | 45.1 | 42.4 | top |  |
| 3 | Bracers of Borrowed Power (280211) | 52.3 |  |  |  | 52.3 | 50.9 | 49.6 | 61.4 | 50.6 | 50.5 | 48.8 | top |  |
| 4 | Kindred Bands (278499) | 49.1 |  |  |  | 49.1 | 55.5 | 45.9 | 60.0 | 41.9 | 46.9 | 44.7 | top |  |
| 5 | Nightwarden Bindings (278977) | 44.6 |  |  |  | 44.6 | 55.0 | 40.8 | 53.2 | 37.1 | 43.6 | 41.5 | top |  |
| 6 | Armplates of Dominion (278685) | 49.5 |  |  |  | 49.5 | 51.7 | 47.0 | 53.7 | 47.8 | 48.6 | 49.0 | top |  |
| 7 | Berserker Bracers (19578) | 42.0 |  |  |  | 42.0 | 39.9 | 38.9 | 49.9 | 39.1 | 40.1 | 38.7 | top |  |
| 8 | Bearclaw Bracers (278322) | 43.1 |  |  |  | 43.1 | 41.2 | 40.0 | 49.2 | 40.8 | 45.0 | 42.7 | top |  |
| 9 | Soulforge Wristguards (226985) | 37.7 |  |  | 3.8 | 41.5 | 40.5 | 39.9 | 49.2 | 40.5 | 40.9 | 39.2 | top, guide |  |
| 10 | Astral Bindings (278300) | 40.8 |  |  |  | 40.8 | 44.4 | 41.8 | 48.2 | 38.4 | 35.4 | 35.2 | top |  |
| 11 | Vigorsteel Vambraces (13951) | 39.3 |  |  |  | 39.3 | 39.7 | 35.8 | 47.2 | 36.2 | 39.9 | 38.1 | top, guide |  |
| 12 | Warder's Wristguards (250583) | 37.6 |  |  |  | 37.6 | 37.2 | 38.3 | 47.2 | 35.6 | 31.2 | 29.3 | top, guide |  |
| 13 | Premier Legionnaire's Scaled Armguards (274234) | 40.1 |  |  |  | 40.1 | 38.5 | 36.5 | 46.8 | 39.3 | 42.9 | 41.3 | top |  |
| 14 | Premier Legionnaire's Lamellar Armguards (274248) | 39.6 |  |  |  | 39.6 | 38.4 | 36.6 | 46.6 | 39.4 | 42.8 | 41.1 | top |  |
| 15 | Scarlet Forgemaster's Bindings (284091) | 36.9 |  |  |  | 36.9 | 34.9 | 34.5 | 45.9 | 33.0 | 34.1 | 32.7 | top |  |
| 16 | Stillwind's Bindings (278502) | 37.4 |  |  |  | 37.4 | 44.1 | 34.5 | 45.2 | 31.8 | 36.4 | 34.7 | top |  |
| 17 | Sentinel's Wristguards (250582) | 35.6 |  |  |  | 35.6 | 34.9 | 36.0 | 45.2 | 32.8 | 29.0 | 27.2 | top |  |
| 18 | Bracers of Valor (16735) | 34.4 |  |  | 2.5 | 36.9 | 35.5 | 34.9 | 44.2 | 34.9 | 35.6 | 34.1 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Forest Stalker's Bracers (19587) | 34.1 |  |  |  | 34.1 | 33.3 | 33.3 | 43.9 | 28.9 | 27.6 | 26.5 | top |  |
| 20 | Bracers of Royal Authority (278549) | 39.2 |  |  |  | 39.2 | 41.1 | 34.9 | 43.3 | 37.9 | 42.1 | 40.6 | top |  |
| 21 | Vambraces of Echoing Stone (279494) | 38.8 |  |  |  | 38.8 | 38.6 | 37.9 | 42.8 | 39.5 | 40.2 | 38.3 | top |  |
| 22 | Berserker Bracers (19580) | 35.9 |  |  |  | 35.9 | 34.2 | 33.3 | 42.7 | 33.4 | 34.2 | 33.0 | top |  |
| 23 | Soulforge Bracers (226970) | 33.5 |  |  | 3.8 | 37.3 | 36.3 | 35.0 | 41.9 | 37.6 | 38.8 | 37.7 | top, guide |  |
| 25 | Lightforge Bracers (16722) | 31.0 |  |  | 4.1 | 35.1 | 33.8 | 33.0 | 41.4 | 33.1 | 34.6 | 33.4 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Iron-Wrought Cuffs (287023) | 32.1 |  |  |  | 32.1 | 31.3 | 32.8 | 41.3 | 29.2 | 25.3 | 23.5 | guide |  |
| 27 | Beaststalker's Bindings (16681) | 30.1 |  |  | 2.2 | 32.3 | 31.1 | 31.2 | 41.1 | 27.8 | 27.5 | 26.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Black Steel Bindings (22205) | 33.5 |  |  |  | 33.5 | 31.9 | 31.1 | 40.4 | 31.0 | 32.0 | 30.8 | guide |  |
| 31 | Destructive Bindings (278948) | 38.1 |  |  |  | 38.1 | 40.3 | 31.9 | 38.7 | 28.6 | 40.3 | 40.0 | top |  |
| 36 | Spike Crested Bracers (280061) | 33.8 |  |  |  | 33.8 | 39.0 | 29.4 | 36.9 | 31.7 | 38.2 | 36.6 | top, guide |  |
| 37 | Gargantuan Wristguards (280010) | 34.5 |  |  |  | 34.5 | 38.9 | 30.1 | 38.0 | 32.5 | 38.7 | 37.1 | top, guide |  |
| 40 | Battleborn Armbraces (12936) | 32.2 |  |  |  | 32.2 | 38.0 | 28.7 | 34.3 | 28.3 | 35.7 | 33.5 | top |  |
| 41 | Deepwell Armguards (278657) | 34.7 |  |  |  | 34.7 | 28.5 | 29.7 | 35.1 | 30.1 | 38.0 | 37.8 | top |  |
| 50 | Soulforge Bindings (226977) | 27.3 |  |  | 3.8 | 31.1 | 29.9 | 29.1 | 35.4 | 30.9 | 32.5 | 31.4 | set partner |  |
| 55 | Shadowcraft Bracers (16710) | 24.8 |  |  | 2.2 | 27.0 | 26.2 | 26.4 | 34.9 | 22.7 | 22.0 | 21.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Stormroot Bindings (278213) | 31.4 |  |  |  | 31.4 | 31.2 | 30.0 | 34.9 | 33.9 | 33.2 | 32.2 | top |  |
| 60 | Blessed Plate Bracers (250590) | 24.6 |  |  | 6.7 | 31.2 | 30.0 | 29.1 | 34.3 | 31.2 | 32.0 | 31.2 | guide |  |
| 61 | Imperial Plate Bracers (12425) | 22.4 |  |  | 8.4 | 30.8 | 29.5 | 28.6 | 34.2 | 30.3 | 31.8 | 31.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 70 | Blackmist Armguards (12966) | 25.9 |  |  |  | 25.9 | 32.8 | 22.6 | 28.1 | 24.5 | 31.1 | 29.5 | guide |  |
| 79 | Gordok Bracers of Power (18533) | 28.0 |  |  |  | 28.0 | 26.3 | 25.3 | 31.7 | 27.4 | 28.8 | 27.9 | guide |  |
| 113 | Bindings of Elements (16671) | 19.5 |  |  | 4.1 | 23.7 | 25.6 | 22.1 | 26.1 | 23.4 | 25.9 | 25.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Dreadmist Bracers (16703) | 12.7 |  |  | 4.1 | 16.8 | 17.4 | 16.5 | 19.2 | 17.4 | 18.4 | 17.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Devout Bracers (16697) | 9.8 |  |  | 4.1 | 14.0 | 14.3 | 13.7 | 15.7 | 14.4 | 15.1 | 14.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Wildheart Bracers (16714) | 7.8 |  |  | 5.4 | 13.3 | 13.6 | 13.4 | 14.3 | 13.4 | 13.5 | 13.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 192 | Magister's Bindings (16683) | 7.3 |  |  | 4.1 | 11.5 | 11.5 | 11.6 | 12.5 | 11.4 | 12.5 | 12.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (47 of 2338 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Suffocating Gauntlets (278418) | 72.0 |  |  |  | 72.0 | 68.3 | 71.8 | 95.7 | 65.8 | 58.4 | 54.3 | top |  |
| 2 | Justice Handguards (280938) | 66.5 |  |  | 7.9 | 74.5 | 73.2 | 72.8 | 86.9 | 74.4 | 71.8 | 69.0 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 3 | Talons of the Iron Raven (279503) | 66.6 |  |  |  | 66.6 | 74.0 | 69.2 | 77.6 | 60.2 | 53.4 | 54.5 | top |  |
| 4 | Heavy Thorium Gauntlets (279264) | 62.3 |  |  |  | 62.3 | 60.6 | 62.1 | 77.1 | 57.9 | 52.0 | 49.1 | top, guide |  |
| 5 | Soulforge Handguards (226990) | 57.2 |  |  | 3.8 | 61.0 | 59.4 | 59.4 | 77.0 | 58.1 | 53.1 | 50.3 | top, guide |  |
| 6 | Premier Champion's Scaled Gloves (274236) | 61.1 |  |  | 6.1 | 67.2 | 64.9 | 62.5 | 76.5 | 66.1 | 70.9 | 68.2 | top |  |
| 7 | Justice Handguards (273917) | 57.7 |  |  | 7.9 | 65.6 | 64.5 | 64.1 | 76.4 | 65.6 | 63.6 | 61.2 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 8 | Huntmaster's Gauntlets (278277) | 69.2 |  |  |  | 69.2 | 71.5 | 66.1 | 75.8 | 68.7 | 69.4 | 69.2 | top |  |
| 9 | Justice Gauntlets (280925) | 64.9 |  |  | 2.9 | 67.8 | 74.1 | 61.6 | 74.0 | 67.4 | 74.1 | 71.6 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 10 | Stronghold Gauntlets (12639) | 57.1 |  |  |  | 57.1 | 53.8 | 53.0 | 72.4 | 52.0 | 53.0 | 49.6 | top, guide |  |
| 11 | Premier Champion's Lamellar Gloves (274250) | 55.5 |  |  | 6.1 | 61.6 | 59.5 | 57.0 | 71.1 | 61.2 | 65.8 | 63.4 | top |  |
| 12 | Great-Horn Gauntlets (278537) | 64.0 |  |  |  | 64.0 | 69.4 | 57.5 | 70.3 | 59.9 | 69.6 | 66.3 | top |  |
| 13 | Raider Gauntlets (272095) | 58.9 |  |  |  | 58.9 | 56.0 | 54.5 | 69.9 | 54.9 | 56.3 | 54.4 | top |  |
| 14 | Warder's Gloves (250553) | 55.8 |  |  |  | 55.8 | 54.9 | 56.3 | 69.5 | 53.0 | 47.1 | 44.3 | top, guide |  |
| 15 | Gloves of Bitter Service (278464) | 57.8 |  |  |  | 57.8 | 69.4 | 57.7 | 66.8 | 53.0 | 51.9 | 50.4 | top |  |
| 16 | Chillhowl's Dominion (279493) | 57.2 |  |  |  | 57.2 | 54.6 | 54.4 | 68.1 | 54.2 | 52.5 | 50.2 | top |  |
| 17 | Mooncrusher Handguards (278924) | 57.0 |  |  |  | 57.0 | 61.4 | 58.0 | 67.7 | 53.9 | 50.2 | 49.5 | top |  |
| 18 | Deathbone Gauntlets (14622) | 48.9 |  |  | 4.9 | 53.8 | 52.8 | 54.3 | 67.1 | 49.8 | 46.0 | 43.4 | top, guide |  |
| 19 | Sentinel's Gloves (250552) | 52.4 |  |  |  | 52.4 | 51.3 | 52.7 | 66.1 | 48.5 | 43.5 | 40.9 | top, guide |  |
| 20 | Felclaw Gauntlets (278655) | 51.0 |  |  |  | 51.0 | 49.5 | 49.3 | 65.6 | 44.1 | 44.7 | 42.8 | top |  |
| 23 | Venomclasp Gauntlets (278938) | 56.5 |  |  |  | 56.5 | 53.9 | 52.5 | 64.6 | 54.8 | 59.2 | 56.3 | top |  |
| 25 | Legionmaster's Handgrips (278988) | 57.0 |  |  |  | 57.0 | 64.2 | 52.8 | 59.3 | 55.8 | 62.9 | 59.5 | top |  |
| 26 | Stonegrip Gauntlets (13072) | 51.3 |  |  |  | 51.3 | 49.9 | 51.1 | 64.2 | 47.5 | 43.2 | 40.6 | guide |  |
| 27 | Justice Gauntlets (273909) | 55.7 |  |  | 2.9 | 58.6 | 63.7 | 53.4 | 64.1 | 58.4 | 63.9 | 61.8 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 29 | Force Imbued Gauntlets (18383) | 48.3 | 2.0 |  |  | 50.3 | 48.7 | 48.9 | 62.4 | 47.0 | 45.8 | 43.3 | guide |  |
| 30 | Thunderwake Handguards (278510) | 52.0 |  |  |  | 52.0 | 62.2 | 47.0 | 56.1 | 51.9 | 59.6 | 57.2 | top |  |
| 36 | Premier Scaled Gauntlets (274227) | 45.5 |  |  | 6.3 | 51.8 | 50.0 | 48.0 | 58.6 | 51.7 | 54.4 | 52.7 | top |  |
| 38 | Justice Gloves (280931) | 48.7 |  |  | 1.1 | 49.9 | 48.1 | 46.6 | 57.7 | 50.0 | 52.8 | 50.9 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 41 | Gauntlets of Valor (16737) | 45.0 |  |  | 2.5 | 47.5 | 45.5 | 45.4 | 56.6 | 44.7 | 43.5 | 41.7 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Soulforge Gauntlets (226975) | 46.3 |  |  | 3.8 | 50.1 | 48.5 | 47.7 | 56.2 | 48.6 | 51.7 | 49.4 | guide |  |
| 43 | Voone's Vice Grips (13963) | 45.8 |  |  |  | 45.8 | 55.6 | 40.5 | 52.3 | 40.7 | 49.4 | 47.1 | top |  |
| 49 | Songwood Grasps (278941) | 43.5 |  |  |  | 43.5 | 53.3 | 36.3 | 40.0 | 38.3 | 53.2 | 52.3 | top |  |
| 61 | Justice Gloves (273913) | 41.9 |  |  | 1.1 | 43.0 | 41.5 | 40.2 | 49.8 | 43.0 | 45.5 | 43.9 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 73 | Blessed Plate Gauntlet (250588) | 35.3 |  |  | 6.7 | 41.9 | 40.3 | 38.9 | 47.0 | 42.0 | 43.7 | 42.4 | set partner |  |
| 74 | Beaststalker's Gloves (16676) | 35.0 |  |  | 2.2 | 37.2 | 36.0 | 35.9 | 46.8 | 32.6 | 33.2 | 31.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Imperial Plate Gauntlets (250589) | 33.3 |  |  | 8.4 | 41.7 | 39.7 | 38.3 | 46.7 | 40.8 | 43.2 | 41.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 86 | Soulforge Fists (226982) | 35.8 |  |  | 3.8 | 39.6 | 38.0 | 36.9 | 45.1 | 39.3 | 41.3 | 39.9 | set partner |  |
| 91 | Lightforge Gauntlets (16724) | 34.5 |  |  | 4.1 | 38.7 | 36.6 | 35.4 | 43.7 | 37.7 | 39.9 | 38.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Shadowcraft Gloves (16712) | 31.0 |  |  | 2.2 | 33.2 | 32.3 | 32.0 | 41.5 | 29.3 | 28.9 | 27.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Bloodmail Gauntlets (14615) | 31.8 |  |  | 5.0 | 36.8 | 36.0 | 35.4 | 41.4 | 34.8 | 38.3 | 36.5 | set partner |  |
| 124 | Gauntlets of Elements (16672) | 26.9 |  |  | 4.1 | 31.0 | 37.1 | 28.0 | 33.0 | 29.8 | 34.9 | 33.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Dreadmist Wraps (16705) | 21.1 |  |  | 4.1 | 25.3 | 33.0 | 22.5 | 27.2 | 23.9 | 30.6 | 29.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Stormshroud Gloves (21278) | 21.6 |  |  | 2.2 | 23.8 | 30.7 | 21.5 | 24.3 | 20.5 | 27.2 | 25.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 185 | Cadaverous Gloves (14640) | 20.4 |  |  | 3.8 | 24.2 | 23.8 | 22.5 | 27.1 | 23.8 | 25.4 | 24.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 209 | Magister's Gloves (16684) | 13.4 |  |  | 4.1 | 17.5 | 18.1 | 17.4 | 19.8 | 18.3 | 18.9 | 18.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Devout Gloves (16692) | 12.2 |  |  | 4.1 | 16.3 | 16.7 | 16.0 | 18.5 | 16.8 | 17.6 | 17.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 230 | Wildheart Gloves (16717) | 8.7 |  |  | 5.4 | 14.1 | 14.0 | 13.9 | 15.3 | 14.2 | 14.3 | 14.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (47 of 2172 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Fallen World Girdle (278926) | 81.0 |  |  |  | 81.0 | 78.6 | 78.4 | 95.6 | 76.1 | 76.7 | 73.4 | top, current | yes |
| 2 | Cord of Ancient Burden (278497) | 64.8 |  |  |  | 64.8 | 64.6 | 67.8 | 87.5 | 54.3 | 44.5 | 41.6 | top |  |
| 3 | Primeval Beast Girdle (278393) | 72.5 |  |  |  | 72.5 | 72.1 | 72.0 | 85.4 | 73.4 | 67.4 | 64.4 | top |  |
| 4 | Belt of Fallen Kingdoms (278513) | 65.5 |  |  |  | 65.5 | 63.0 | 63.1 | 85.3 | 60.4 | 54.6 | 51.2 | top |  |
| 5 | Rootbound Girdle (278240) | 69.4 |  |  |  | 69.4 | 75.6 | 65.5 | 79.7 | 67.8 | 69.8 | 66.5 | top |  |
| 6 | Darklash Girdle (278951) | 56.4 |  |  |  | 56.4 | 55.1 | 55.4 | 71.3 | 48.1 | 50.1 | 47.4 | top |  |
| 7 | Shattering Star Girdle (278303) | 59.2 |  |  |  | 59.2 | 60.7 | 54.0 | 67.0 | 56.2 | 64.1 | 60.9 | top |  |
| 8 | Warder's Waistguard (250573) | 52.9 |  |  |  | 52.9 | 52.3 | 53.5 | 65.2 | 51.1 | 44.9 | 42.4 | top, guide |  |
| 9 | Lover's Guile (278965) | 54.1 |  |  |  | 54.1 | 62.1 | 50.2 | 65.1 | 46.7 | 52.0 | 49.7 | top |  |
| 10 | Blackmaw Chain Belt (280067) | 47.2 |  |  |  | 47.2 | 46.4 | 48.4 | 65.1 | 40.3 | 35.8 | 33.9 | top |  |
| 11 | Belt of Valor (16736) | 49.8 |  |  | 2.5 | 52.3 | 50.7 | 51.2 | 64.4 | 47.9 | 45.0 | 42.9 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Belt of Endless Marches (278256) | 48.3 |  |  |  | 48.3 | 47.0 | 47.6 | 63.4 | 40.1 | 39.1 | 37.4 | top |  |
| 13 | Deathbone Girdle (14620) | 45.9 |  |  | 4.9 | 50.7 | 49.9 | 51.0 | 63.2 | 47.1 | 44.0 | 41.6 | top, guide |  |
| 14 | Girdle of the Drowned (278424) | 56.9 |  |  |  | 56.9 | 63.1 | 51.6 | 62.2 | 56.3 | 62.4 | 60.2 | top |  |
| 15 | Handcrafted Mastersmith Girdle (13502) | 50.7 |  |  |  | 50.7 | 48.6 | 47.0 | 62.0 | 46.8 | 49.0 | 47.0 | top |  |
| 16 | Redeemer's Waistcord (272405) | 52.7 |  |  |  | 52.7 | 50.7 | 49.1 | 60.9 | 51.2 | 56.1 | 53.3 | top |  |
| 17 | Sentinel's Waistguard (250572) | 48.6 |  |  |  | 48.6 | 47.6 | 48.8 | 60.9 | 45.1 | 40.4 | 38.0 | top, guide |  |
| 18 | Premier Legionnaire's Scaled Belt (274235) | 52.0 |  |  |  | 52.0 | 50.0 | 47.5 | 60.7 | 51.1 | 55.7 | 53.6 | top |  |
| 19 | Soulforge Waistguard (226986) | 47.7 |  |  | 3.8 | 51.5 | 50.5 | 49.6 | 60.5 | 51.0 | 51.3 | 49.3 | top, guide |  |
| 20 | Premier Legionnaire's Lamellar Belt (274249) | 50.9 |  |  |  | 50.9 | 49.5 | 47.0 | 59.8 | 50.7 | 54.9 | 52.7 | top |  |
| 21 | Worldbreaker Belt (278989) | 53.3 |  |  |  | 53.3 | 51.4 | 49.9 | 59.2 | 53.2 | 54.3 | 52.5 | top |  |
| 22 | Waistguard of Hidden Splendor (278916) | 51.8 |  |  |  | 51.8 | 49.8 | 49.8 | 58.5 | 48.5 | 53.1 | 49.9 | top |  |
| 23 | Moonsplitter Cord (278308) | 46.3 |  |  |  | 46.3 | 53.3 | 45.3 | 57.1 | 36.5 | 40.6 | 38.2 | top |  |
| 24 | Soulforge Belt (226971) | 47.1 |  |  | 3.8 | 50.9 | 57.0 | 46.0 | 55.4 | 49.5 | 56.0 | 54.0 | top, guide |  |
| 25 | Waistband of Ala'ro (278320) | 48.7 |  |  |  | 48.7 | 56.1 | 44.6 | 53.4 | 49.2 | 55.1 | 53.0 | top |  |
| 26 | Warbelt of the Wildlord (279497) | 49.9 |  |  |  | 49.9 | 55.4 | 45.5 | 54.8 | 49.7 | 55.0 | 53.2 | top |  |
| 30 | Frost Giant Belt (279517) | 48.0 |  |  |  | 48.0 | 45.6 | 44.4 | 54.1 | 45.6 | 49.2 | 47.0 | top |  |
| 31 | Brigam Girdle (13142) | 48.3 |  |  |  | 48.3 | 53.7 | 42.3 | 53.5 | 46.1 | 54.0 | 51.8 | top, guide |  |
| 32 | Vindicator's Belt (272404) | 48.3 |  |  |  | 48.3 | 46.6 | 44.7 | 53.5 | 49.5 | 49.6 | 48.2 | top, guide |  |
| 34 | Officer's Waistguard (250571) | 43.9 |  |  |  | 43.9 | 41.8 | 40.9 | 53.1 | 40.5 | 41.6 | 40.1 | guide |  |
| 39 | Bloodmail Belt (14614) | 36.7 |  |  | 5.0 | 41.7 | 40.7 | 40.1 | 50.5 | 38.0 | 38.5 | 37.3 | set partner |  |
| 40 | Defiler's Plate Girdle (20204) | 42.2 |  |  | 2.3 | 44.4 | 42.3 | 41.4 | 50.0 | 42.1 | 45.7 | 43.5 | set partner |  |
| 45 | Soulforge Cord (226978) | 38.9 |  |  | 3.8 | 42.8 | 41.2 | 40.3 | 48.9 | 41.5 | 44.7 | 42.9 | set partner |  |
| 54 | Lightforge Belt (16723) | 38.7 |  |  | 4.1 | 42.9 | 45.5 | 39.5 | 47.3 | 42.1 | 46.0 | 44.6 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Justicar's Waistguard (250575) | 41.6 |  |  |  | 41.6 | 40.2 | 38.5 | 46.6 | 42.8 | 43.4 | 42.0 | guide |  |
| 64 | Clutchlord's Support (275626) | 39.0 |  |  |  | 39.0 | 37.0 | 35.2 | 45.6 | 38.5 | 41.9 | 40.3 | guide |  |
| 70 | Goregasher Support (275623) | 38.5 |  |  |  | 38.5 | 36.4 | 34.8 | 44.4 | 38.2 | 40.8 | 39.4 | guide |  |
| 78 | Blessed Plate Belt (250592) | 32.7 |  |  | 6.7 | 39.3 | 37.7 | 36.6 | 42.9 | 39.7 | 39.9 | 38.9 | set partner |  |
| 83 | Imperial Plate Belt (12424) | 29.3 |  |  | 8.4 | 37.7 | 36.0 | 34.8 | 42.0 | 37.0 | 39.0 | 38.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 88 | Shadowcraft Belt (16713) | 30.3 |  |  | 2.2 | 32.5 | 31.7 | 31.4 | 40.7 | 28.6 | 28.2 | 27.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Beaststalker's Belt (16680) | 29.0 |  |  | 2.2 | 31.2 | 30.2 | 30.0 | 38.3 | 27.9 | 28.1 | 27.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Cadaverous Belt (14636) | 24.5 |  |  | 3.8 | 28.3 | 28.3 | 28.0 | 34.6 | 27.1 | 26.5 | 25.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 169 | Cord of Elements (16673) | 19.8 |  |  | 4.1 | 23.9 | 23.2 | 23.0 | 26.4 | 23.4 | 24.9 | 24.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Wildheart Belt (16716) | 14.9 |  |  | 5.4 | 20.4 | 20.7 | 20.0 | 23.2 | 20.6 | 21.9 | 21.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 189 | Dreadmist Belt (16702) | 15.9 |  |  | 4.1 | 20.1 | 20.6 | 19.9 | 22.2 | 21.1 | 21.7 | 21.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 205 | Magister's Belt (16685) | 11.9 |  |  | 4.1 | 16.0 | 16.8 | 16.4 | 17.7 | 16.7 | 17.3 | 16.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 213 | Devout Belt (16696) | 8.4 |  |  | 4.1 | 12.5 | 13.3 | 12.9 | 14.2 | 12.9 | 13.5 | 13.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (51 of 2638 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talusguard Legplates (278920) | 105.0 |  |  |  | 105.0 | 100.2 | 101.4 | 126.3 | 96.5 | 95.7 | 91.5 | top |  |
| 2 | Legguards of the Last Stand (278267) | 98.9 |  |  |  | 98.9 | 96.2 | 97.7 | 122.9 | 95.6 | 88.8 | 83.9 | top |  |
| 3 | Mortal King Legguards (278486) | 103.3 |  |  |  | 103.3 | 103.8 | 98.8 | 119.1 | 94.4 | 97.0 | 95.1 | top |  |
| 4 | Justice Legguards (280940) | 94.7 |  |  | 7.9 | 102.7 | 110.9 | 97.3 | 118.5 | 98.6 | 104.0 | 99.4 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 5 | Soulforge Legguards (226988) | 87.9 |  |  | 3.8 | 91.7 | 89.7 | 89.3 | 108.3 | 88.1 | 87.4 | 83.8 | top, guide |  |
| 6 | Premier General's Scaled Legplates (274240) | 89.2 |  |  | 6.1 | 95.3 | 91.7 | 88.6 | 108.0 | 93.8 | 100.0 | 95.9 | top |  |
| 7 | Outrider's Chain Leggings (22673) | 83.7 |  |  |  | 83.7 | 88.4 | 79.7 | 103.4 | 70.2 | 75.5 | 71.5 | top |  |
| 8 | Azerothium Legplates (279265) | 85.2 |  |  |  | 85.2 | 81.0 | 79.0 | 102.8 | 78.7 | 81.5 | 78.4 | top, guide |  |
| 9 | Cloudkeeper Legplates (14554) | 78.9 | 6.8 |  |  | 85.7 | 81.6 | 80.3 | 102.6 | 78.6 | 80.3 | 77.5 | top |  |
| 10 | Justice Legguards (273916) | 80.6 |  |  | 7.9 | 88.5 | 95.7 | 84.1 | 102.0 | 85.0 | 89.5 | 85.6 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 11 | Legplates of the Eternal Guardian (11927) | 71.6 |  |  |  | 71.6 | 68.2 | 75.1 | 99.8 | 62.2 | 48.0 | 43.4 | top, guide |  |
| 12 | Legplates of Vigilance (22328) | 80.6 |  |  |  | 80.6 | 86.0 | 78.6 | 99.0 | 73.4 | 72.1 | 67.6 | top, guide |  |
| 13 | Warmaster Legguards (12935) | 72.4 |  |  |  | 72.4 | 70.2 | 72.7 | 97.3 | 66.4 | 59.0 | 56.0 | top, guide |  |
| 14 | Premier General's Lamellar Legplates (274254) | 78.0 |  |  | 6.1 | 84.1 | 81.1 | 78.3 | 97.1 | 82.6 | 89.3 | 85.7 | top |  |
| 15 | Greatbear Legguards (278958) | 76.8 |  |  |  | 76.8 | 80.4 | 78.4 | 95.0 | 69.5 | 62.9 | 61.4 | top |  |
| 16 | Justice Leggings (280927) | 80.9 |  |  | 2.9 | 83.9 | 80.8 | 78.8 | 94.9 | 82.7 | 87.2 | 83.8 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 17 | Dusksong Dungarees (278294) | 77.5 |  |  |  | 77.5 | 79.6 | 77.5 | 94.6 | 67.0 | 68.0 | 65.9 | top |  |
| 18 | Legplates of Predatory Instinct (278411) | 85.7 |  |  |  | 85.7 | 94.1 | 76.9 | 94.3 | 83.5 | 93.9 | 90.5 | top |  |
| 19 | Outrider's Plate Legguards (22651) | 83.2 |  |  |  | 83.2 | 87.1 | 75.0 | 93.0 | 79.0 | 90.1 | 86.0 | top |  |
| 20 | Legplates of Valor (16732) | 77.3 |  |  | 2.5 | 79.8 | 75.8 | 73.9 | 92.1 | 73.8 | 78.5 | 76.1 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Enriched Thorium Leggings (250596) | 75.0 |  |  |  | 75.0 | 72.7 | 72.7 | 90.8 | 72.5 | 69.7 | 66.1 | top, guide |  |
| 22 | Wraithplate Leggings (18690) | 69.9 |  |  |  | 69.9 | 66.0 | 63.6 | 90.3 | 65.2 | 66.0 | 62.3 | guide |  |
| 23 | Deathbone Legguards (14623) | 67.3 |  |  | 4.9 | 72.2 | 70.6 | 72.4 | 90.2 | 66.9 | 62.3 | 58.8 | guide |  |
| 24 | Prestor's Stride (278553) | 72.6 |  |  |  | 72.6 | 78.1 | 68.1 | 89.4 | 62.9 | 68.9 | 65.8 | top |  |
| 27 | Justice Legplates (280933) | 74.6 |  |  | 1.1 | 75.7 | 72.4 | 70.8 | 87.0 | 74.0 | 79.4 | 75.9 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 29 | Magically Fortified Legguards (284261) | 71.5 |  |  |  | 71.5 | 69.2 | 68.2 | 85.2 | 70.2 | 69.3 | 66.1 | guide |  |
| 30 | Enchanted Thorium Leggings (12619) | 68.3 |  |  |  | 68.3 | 65.6 | 65.5 | 82.6 | 64.7 | 62.9 | 59.9 | guide |  |
| 32 | Undertow Legplates (278932) | 75.1 |  |  |  | 75.1 | 72.4 | 71.4 | 82.2 | 74.1 | 75.1 | 72.1 | top |  |
| 33 | Justice Leggings (273908) | 68.9 |  |  | 2.9 | 71.9 | 69.2 | 67.5 | 81.5 | 70.3 | 74.9 | 71.8 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 37 | Titanic Leggings (22385) | 68.7 |  |  |  | 68.7 | 80.2 | 60.5 | 72.3 | 62.9 | 75.2 | 71.8 | top |  |
| 38 | Premier Scaled Leggings (274232) | 63.4 |  |  | 6.3 | 69.8 | 66.8 | 64.4 | 79.1 | 68.5 | 73.1 | 70.3 | top |  |
| 43 | Champion's Legplates (250598) | 71.0 |  |  |  | 71.0 | 68.5 | 67.3 | 76.8 | 72.4 | 71.0 | 68.5 | top |  |
| 44 | Lightforge Legplates (16728) | 59.7 |  |  | 4.1 | 63.8 | 61.1 | 59.6 | 75.2 | 59.9 | 62.2 | 60.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Justice Legplates (273912) | 64.2 |  |  | 1.1 | 65.3 | 62.5 | 61.3 | 75.0 | 63.7 | 68.5 | 65.4 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 49 | Soulforge Legplates (226972) | 60.9 |  |  | 3.8 | 64.8 | 62.4 | 60.2 | 73.5 | 64.4 | 67.3 | 65.2 | set partner |  |
| 60 | Beaststalker's Pants (16678) | 51.9 |  |  | 2.2 | 54.1 | 52.1 | 52.6 | 68.8 | 46.0 | 44.8 | 43.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Blessed Plate Leggings (250591) | 54.2 |  |  | 6.7 | 60.9 | 58.3 | 56.2 | 68.5 | 61.1 | 63.6 | 61.5 | set partner |  |
| 66 | Krol'dok Warplate Legplates (287013) | 54.1 |  |  |  | 54.1 | 52.3 | 52.7 | 66.8 | 50.8 | 48.7 | 46.0 | guide: set not in the sim |  |
| 72 | Imperial Plate Leggings (12429) | 49.8 |  |  | 8.4 | 58.2 | 55.2 | 53.2 | 65.7 | 56.9 | 60.5 | 58.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 74 | Soulforge Leggings (226980) | 53.2 |  |  | 3.8 | 57.1 | 54.4 | 52.8 | 65.4 | 56.3 | 59.5 | 57.4 | set partner |  |
| 77 | Bloodmail Legguards (14612) | 48.3 |  |  | 5.0 | 53.3 | 52.0 | 50.9 | 64.2 | 49.3 | 50.9 | 49.2 | set partner |  |
| 87 | Shadowcraft Pants (16709) | 45.0 |  |  | 2.2 | 47.1 | 45.7 | 45.9 | 61.1 | 39.9 | 39.2 | 37.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Cadaverous Leggings (14638) | 33.8 |  |  | 3.8 | 37.5 | 37.3 | 36.5 | 45.4 | 36.2 | 36.5 | 35.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 144 | Defias Enforcer's Legguards (276746) | 36.6 |  |  |  | 36.6 | 43.1 | 34.2 | 44.9 | 29.3 | 32.3 | 30.8 | unvalued: set not in the sim |  |
| 159 | Stormshroud Pants (15057) | 31.1 |  |  | 2.2 | 33.3 | 33.2 | 36.2 | 42.8 | 28.0 | 26.9 | 24.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 170 | Kilt of Elements (16668) | 32.9 |  |  | 4.1 | 37.0 | 35.8 | 35.3 | 40.7 | 37.6 | 38.3 | 37.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Wildheart Kilt (16719) | 28.3 |  |  | 5.4 | 33.7 | 33.8 | 32.3 | 37.8 | 34.6 | 35.7 | 34.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Magister's Leggings (16687) | 25.1 |  |  | 4.1 | 29.3 | 36.6 | 27.0 | 31.5 | 28.8 | 34.3 | 33.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 210 | Dreadmist Leggings (16699) | 23.0 |  |  | 4.1 | 27.1 | 27.8 | 26.4 | 30.8 | 28.5 | 29.5 | 28.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 213 | The Postmaster's Trousers (13389) | 21.4 |  |  | 5.0 | 26.4 | 27.3 | 26.1 | 29.7 | 27.8 | 28.4 | 27.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 228 | Devout Skirt (16694) | 18.4 |  |  | 4.1 | 22.6 | 23.1 | 22.1 | 25.8 | 23.4 | 24.5 | 23.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (47 of 2212 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Sabatons (280939) | 73.4 |  |  | 7.9 | 81.3 | 82.5 | 79.5 | 93.4 | 79.5 | 78.4 | 76.8 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Monolith Sabatons (278439) | 73.6 |  |  |  | 73.6 | 78.4 | 70.4 | 87.3 | 68.0 | 69.0 | 65.1 | top, current | yes |
| 3 | Dreadbound Sabatons (278974) | 74.3 |  |  |  | 74.3 | 72.5 | 72.3 | 86.6 | 74.8 | 69.6 | 66.6 | top |  |
| 4 | Justice Sabatons (273919) | 64.8 |  |  | 7.9 | 72.8 | 73.9 | 71.5 | 83.7 | 71.1 | 69.6 | 68.1 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 5 | Premier Centurion's Scaled Boots (274237) | 64.2 |  |  | 6.1 | 70.2 | 67.9 | 65.1 | 79.7 | 70.6 | 74.0 | 71.6 | top |  |
| 6 | Justice Greaves (280926) | 64.1 |  |  | 2.9 | 67.0 | 64.6 | 63.3 | 74.8 | 66.5 | 69.0 | 66.3 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 7 | Rootbreaker Boots (278214) | 62.2 |  |  |  | 62.2 | 58.7 | 57.8 | 74.8 | 57.7 | 58.6 | 56.5 | top |  |
| 8 | Earthshaker Sabatons (278961) | 66.3 |  |  |  | 66.3 | 68.2 | 62.5 | 73.2 | 64.6 | 66.6 | 66.5 | top |  |
| 9 | Pulsewalker Boots (278919) | 57.6 |  |  |  | 57.6 | 55.4 | 56.0 | 72.6 | 48.6 | 49.8 | 47.1 | top |  |
| 10 | Premier Centurion's Lamellar Boots (274251) | 56.7 |  |  | 6.1 | 62.8 | 60.7 | 58.2 | 72.5 | 62.2 | 66.7 | 64.3 | top |  |
| 11 | Boots of Emerald Lightning (278444) | 59.5 |  |  |  | 59.5 | 67.0 | 55.7 | 72.4 | 50.8 | 56.8 | 54.3 | top |  |
| 12 | Soulforge Sabatons (226991) | 56.8 |  |  | 3.8 | 60.7 | 58.9 | 57.5 | 71.7 | 59.4 | 61.5 | 58.9 | top, guide |  |
| 13 | Depleted Thorium Sabatons (279263) | 62.8 |  |  |  | 62.8 | 60.5 | 57.9 | 70.7 | 64.1 | 65.6 | 63.4 | top, guide |  |
| 14 | Stillwater Striders (278930) | 54.0 |  |  |  | 54.0 | 52.6 | 53.1 | 69.2 | 45.0 | 46.0 | 43.3 | top |  |
| 15 | Justice Treads (280932) | 58.4 |  |  | 1.1 | 59.5 | 57.3 | 56.1 | 68.2 | 58.0 | 62.2 | 59.3 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 16 | Shalehusk Boots (11787) | 50.6 |  |  |  | 50.6 | 49.3 | 51.0 | 68.1 | 46.5 | 43.0 | 40.8 | top |  |
| 17 | Deathbone Sabatons (14621) | 49.1 |  |  | 4.9 | 54.0 | 52.8 | 54.5 | 67.3 | 49.8 | 45.8 | 43.3 | top, guide |  |
| 18 | Broodweaver's Sabatons (279496) | 58.9 |  |  |  | 58.9 | 56.7 | 54.8 | 66.9 | 59.7 | 61.3 | 59.2 | top |  |
| 19 | Direclaw Greaves (278459) | 61.0 |  |  |  | 61.0 | 58.8 | 57.8 | 66.5 | 60.9 | 61.0 | 58.8 | top |  |
| 20 | Defiler's Plate Greaves (20208) | 52.9 |  |  | 2.3 | 55.1 | 52.2 | 51.3 | 66.0 | 50.6 | 51.9 | 50.0 | top |  |
| 23 | Warder's Sabatons (250563) | 53.3 |  |  |  | 53.3 | 52.2 | 53.2 | 65.1 | 51.3 | 46.1 | 43.6 | top, guide |  |
| 25 | Ashleaf Treads (278409) | 54.7 |  |  |  | 54.7 | 63.8 | 52.2 | 64.7 | 51.0 | 54.1 | 51.2 | top |  |
| 26 | Boots of Valor (16734) | 51.4 |  |  | 2.5 | 53.9 | 51.5 | 50.4 | 64.5 | 50.9 | 52.6 | 50.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Master Cannoneer Boots (13381) | 50.8 |  |  |  | 50.8 | 47.4 | 47.5 | 63.5 | 48.1 | 48.7 | 46.2 | guide |  |
| 29 | Justice Greaves (273911) | 53.7 |  |  | 2.9 | 56.6 | 54.6 | 53.5 | 63.3 | 55.1 | 58.1 | 55.7 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 30 | Premier Scaled Sabatons (274226) | 47.5 |  |  | 6.3 | 53.8 | 51.9 | 49.9 | 61.1 | 53.6 | 56.5 | 54.7 | top |  |
| 33 | Summitrider Footpads (278274) | 45.8 |  |  |  | 45.8 | 60.5 | 40.7 | 48.5 | 44.7 | 55.1 | 52.8 | top |  |
| 37 | Soulforge Warboots (226974) | 49.4 |  |  | 3.8 | 53.2 | 51.7 | 49.7 | 59.9 | 53.5 | 55.1 | 53.4 | top, guide |  |
| 39 | Sapphiron's Scale Boots (13070) | 49.2 |  |  |  | 49.2 | 46.6 | 45.4 | 58.9 | 45.7 | 47.5 | 45.7 | guide |  |
| 40 | Justice Treads (273915) | 49.2 |  |  | 1.1 | 50.4 | 48.5 | 47.5 | 57.8 | 48.5 | 52.6 | 50.0 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 43 | Beaststalker's Boots (16675) | 42.5 |  |  | 2.2 | 44.7 | 43.0 | 43.2 | 57.1 | 38.2 | 37.8 | 36.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Lightforge Boots (16725) | 42.5 |  |  | 4.1 | 46.7 | 44.2 | 42.4 | 53.5 | 45.6 | 49.0 | 47.3 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Bloodmail Boots (14616) | 41.6 |  |  | 5.0 | 46.7 | 53.1 | 42.8 | 53.0 | 42.5 | 48.4 | 46.6 | top |  |
| 63 | Entrenching Boots (22270) | 43.4 |  |  |  | 43.4 | 41.9 | 41.4 | 51.0 | 42.3 | 41.8 | 40.2 | guide |  |
| 65 | Soulforge Treads (226983) | 40.6 |  |  | 3.8 | 44.4 | 42.5 | 41.2 | 50.9 | 43.7 | 46.2 | 44.6 | set partner |  |
| 67 | Shadowcraft Boots (16711) | 37.4 |  |  | 2.2 | 39.6 | 40.8 | 38.2 | 50.4 | 33.2 | 33.6 | 32.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Imperial Plate Boots (12426) | 36.4 |  |  | 8.4 | 44.8 | 42.5 | 41.1 | 50.2 | 43.8 | 46.3 | 44.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 98 | Blessed Plate Boots (250587) | 33.4 |  |  | 6.7 | 40.1 | 38.2 | 37.1 | 44.2 | 39.9 | 40.9 | 39.8 | set partner |  |
| 110 | Boots of Elements (16670) | 31.5 |  |  | 4.1 | 35.7 | 34.4 | 34.4 | 41.4 | 34.0 | 32.2 | 31.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Cadaverous Walkers (14641) | 27.2 |  |  | 3.8 | 31.0 | 30.6 | 28.7 | 36.1 | 30.8 | 33.9 | 32.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 181 | Dreadmist Sandals (16704) | 21.6 |  |  | 4.1 | 25.7 | 26.1 | 24.7 | 29.3 | 26.9 | 28.2 | 27.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | The Postmaster's Treads (13391) | 19.6 |  |  | 5.0 | 24.6 | 25.2 | 24.0 | 27.9 | 25.6 | 26.8 | 26.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 198 | Defias Enforcer's Prowlers (287021) | 22.0 |  |  |  | 22.0 | 21.6 | 20.1 | 25.6 | 21.8 | 24.1 | 23.2 | unvalued: set not in the sim |  |
| 201 | Wildheart Boots (16715) | 16.9 |  |  | 5.4 | 22.3 | 22.2 | 21.3 | 25.3 | 22.5 | 23.8 | 23.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 227 | Magister's Boots (16682) | 14.1 |  |  | 4.1 | 18.3 | 18.9 | 18.2 | 20.4 | 19.3 | 19.5 | 19.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 235 | Devout Sandals (16691) | 12.7 |  |  | 4.1 | 16.9 | 17.2 | 16.4 | 19.2 | 17.3 | 18.3 | 17.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 242 | Stormcloth Boots (10039) | 14.8 |  |  |  | 14.8 | 14.9 | 14.0 | 16.9 | 15.8 | 16.2 | 15.6 | unvalued: set not in the sim |  |

## finger (42 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Uncertain Circle (278945) | 39.5 |  |  |  | 39.5 | 42.6 | 40.1 | 49.1 | 33.4 | 31.6 | 31.8 | top |  |
| 2 | Basaltus' Seal (278269) | 41.8 |  |  |  | 41.8 | 41.7 | 41.5 | 49.1 | 38.4 | 39.3 | 37.9 | top, current | yes |
| 3 | Gloomrunner's Ring (278426) | 35.1 |  |  |  | 35.1 | 46.3 | 31.7 | 41.0 | 29.7 | 36.9 | 35.1 | top |  |
| 4 | Warden's Signet of Vigilance (275984) | 37.1 |  |  |  | 37.1 | 41.8 | 39.7 | 45.4 | 34.3 | 29.8 | 29.6 | top, current | yes |
| 5 | Band of Fallen Ambition (280212) | 32.3 |  |  |  | 32.3 | 44.2 | 29.2 | 36.3 | 26.7 | 32.1 | 30.8 | top |  |
| 6 | Watcher's Signet of Vigilance (275980) | 34.8 |  |  |  | 34.8 | 39.5 | 37.6 | 42.6 | 32.0 | 27.2 | 27.1 | top |  |
| 7 | Nordrassil's Ward (279518) | 31.6 |  |  |  | 31.6 | 32.7 | 32.9 | 41.6 | 29.8 | 26.5 | 24.7 | top |  |
| 8 | Tracker's Signet of Vigilance (275975) | 31.9 |  |  |  | 31.9 | 36.4 | 34.4 | 38.6 | 29.3 | 24.9 | 25.1 | top |  |
| 9 | Purified Loop (278927) | 31.8 |  |  |  | 31.8 | 33.5 | 33.7 | 38.4 | 33.1 | 27.8 | 26.4 | top |  |
| 10 | Ring of Root and Star (278506) | 31.7 |  |  |  | 31.7 | 36.5 | 33.1 | 36.4 | 30.0 | 27.7 | 28.2 | top |  |
| 11 | Signet of Darkhallow (278981) | 26.5 |  |  |  | 26.5 | 35.9 | 24.3 | 25.8 | 26.9 | 32.1 | 30.6 | top |  |
| 12 | Drakeclaw Band of Eluding (10795, suffix 1769) | 22.7 |  |  |  | 22.7 | 23.6 | 27.2 | 35.8 | 17.7 | 9.1 | 8.1 | top |  |
| 12 | Drakeclaw Band of the Monkey (10795, suffix 609) | 22.7 |  |  |  | 22.7 | 22.9 | 23.8 | 31.2 | 19.0 | 16.0 | 14.9 | guide |  |
| 13 | Cutthroat's Signet (272408) | 28.3 |  |  |  | 28.3 | 35.6 | 26.2 | 34.3 | 23.3 | 27.3 | 26.0 | top, guide |  |
| 14 | Band of the Bound Wyrm (278395) | 25.1 |  |  |  | 25.1 | 35.5 | 22.1 | 25.0 | 25.3 | 30.7 | 29.5 | top |  |
| 15 | Nighthunt Signet (278547) | 27.8 |  |  |  | 27.8 | 28.5 | 27.7 | 33.3 | 27.4 | 25.7 | 25.0 | top |  |
| 16 | Initiate's Signet of Vigilance (275971) | 27.4 |  |  |  | 27.4 | 31.9 | 29.9 | 32.7 | 25.0 | 20.9 | 21.3 | top |  |
| 17 | Don Julio's Band (19325) | 24.5 |  |  |  | 24.5 | 32.2 | 22.2 | 25.7 | 21.7 | 29.2 | 27.3 | top, guide |  |
| 18 | Warden's Signet of Ferocity (275981) | 24.0 |  |  |  | 24.0 | 31.8 | 20.8 | 25.4 | 22.7 | 29.2 | 28.0 | top, guide |  |
| 19 | Band of the Better Half (284716) | 26.9 |  |  |  | 26.9 | 31.7 | 27.1 | 27.8 | 26.3 | 25.8 | 27.2 | top |  |
| 20 | Ring of Awareness (272409) | 23.1 |  |  |  | 23.1 | 24.0 | 25.5 | 31.2 | 21.0 | 15.4 | 14.0 | top, guide |  |
| 21 | Ring of Last Light (278311) | 24.9 |  |  |  | 24.9 | 31.1 | 23.0 | 26.4 | 22.8 | 28.9 | 27.2 | top |  |
| 22 | Ring of Violet Diamonds (278921) | 25.9 |  |  |  | 25.9 | 30.9 | 27.3 | 25.4 | 27.5 | 24.1 | 25.5 | top |  |
| 23 | Warden's Signet of Brilliance (275982) | 27.1 |  |  |  | 27.1 | 27.8 | 27.0 | 29.9 | 28.1 | 29.0 | 27.4 | top, guide |  |
| 24 | Innervating Band (18701) | 22.1 |  |  |  | 22.1 | 21.8 | 21.9 | 29.7 | 18.1 | 17.4 | 16.6 | top |  |
| 25 | Watcher's Signet of Ferocity (275976) | 21.8 |  |  |  | 21.8 | 29.6 | 18.8 | 22.9 | 20.6 | 26.8 | 25.7 | top |  |
| 26 | Myrmidon's Signet (2246) | 23.6 |  |  |  | 23.6 | 23.6 | 22.5 | 29.3 | 22.1 | 23.0 | 22.1 | top |  |
| 27 | Rune Band of Wizardry (22339) | 20.7 |  |  |  | 20.7 | 29.2 | 18.9 | 21.6 | 21.5 | 25.5 | 24.5 | top, guide |  |
| 28 | Prismatic Band of Eluding (12017, suffix 1772) | 18.0 |  |  |  | 18.0 | 18.5 | 21.1 | 28.7 | 13.8 | 8.0 | 7.4 | top |  |
| 29 | Band of the Steadfast Hero (22331) | 21.4 |  |  |  | 21.4 | 22.2 | 23.0 | 28.4 | 19.8 | 16.0 | 14.7 | top, guide |  |
| 30 | Ezra's Seal of Authenticity (276396) | 20.7 |  |  |  | 20.7 | 21.5 | 22.3 | 28.4 | 19.4 | 16.0 | 15.1 | guide |  |
| 41 | Venomvessel Ring (280015) | 17.2 |  |  |  | 17.2 | 25.6 | 14.3 | 17.9 | 15.9 | 22.4 | 21.3 | guide |  |
| 42 | Watcher's Signet of Brilliance (275977) | 23.2 |  |  |  | 23.2 | 23.7 | 23.1 | 25.5 | 23.7 | 24.6 | 23.2 | top |  |
| 44 | Naglering (11669) | 17.7 | 1.0 |  |  | 18.6 | 19.3 | 19.6 | 24.8 | 17.3 | 15.4 | 14.3 | guide |  |
| 47 | Band of Flesh (13373) | 19.0 |  |  |  | 19.0 | 19.2 | 17.9 | 23.6 | 18.5 | 20.2 | 19.4 | guide |  |
| 51 | Ring of Feral Hunger (279512) | 20.9 |  |  |  | 20.9 | 22.0 | 20.5 | 23.2 | 23.0 | 22.6 | 22.1 | top |  |
| 52 | Don Mauricio's Band of Domination (22433) | 20.9 |  |  |  | 20.9 | 21.3 | 20.8 | 23.2 | 20.9 | 22.3 | 20.9 | guide |  |
| 56 | Blackstone Ring (17713) | 15.2 |  |  |  | 15.2 | 22.9 | 12.7 | 15.1 | 13.9 | 19.3 | 18.5 | guide |  |
| 67 | Ouroboros Ring (260216) | 17.0 |  |  |  | 17.0 | 17.3 | 15.7 | 20.7 | 17.2 | 19.3 | 18.5 | guide |  |
| 72 | The Postmaster's Seal (13392) | 12.0 |  |  | 5.0 | 17.0 | 17.6 | 16.9 | 18.1 | 18.7 | 17.9 | 17.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 85 | Blood of the Martyr (17045) | 14.6 |  |  |  | 14.6 | 15.5 | 14.5 | 16.6 | 16.2 | 16.2 | 15.7 | guide |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (57 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Arena Grand Master (19024) | 8.8 | 23.8 |  |  | 32.6 | 33.3 | 35.4 | 39.6 | 30.8 | 26.1 | 25.8 | top, current | yes |
| 2 | Onyxia Blood Talisman (18406) | 21.7 |  |  |  | 21.7 | 22.0 | 24.1 | 35.0 | 17.2 | 7.2 | 5.6 | top, current | yes |
| 3 | Defender's Grip Stabilizer (272440) | 18.7 | 4.9 |  |  | 23.6 | 24.7 | 28.2 | 32.8 | 20.1 | 10.6 | 9.2 | top, guide |  |
| 4 | Frostwolf Insignia Rank 6 (17909) | 17.6 |  |  |  | 17.6 | 19.1 | 23.3 | 31.7 | 14.2 | 4.8 | 4.1 | top, unvalued: unmodelled use |  |
| 5 | Seed of Eternity (278208) | 21.9 |  |  |  | 21.9 | 22.9 | 24.9 | 30.7 | 19.4 | 13.3 | 11.8 | top |  |
| 6 | Cannonball Runner (13382) | 4.0 | 17.3 |  |  | 21.3 | 25.1 | 20.3 | 20.7 | 20.6 | 23.0 | 22.7 | top |  |
| 7 | The Lion Horn of Stormwind (14557) | 11.5 | 5.6 |  |  | 17.1 | 17.8 | 19.9 | 22.7 | 14.9 | 9.1 | 8.2 | top, guide |  |
| 8 | Defiler's Talisman (20072) | 9.1 | 11.6 |  |  | 20.6 | 20.7 | 19.9 | 22.7 | 20.8 | 22.3 | 21.8 | top |  |
| 9 | Darkmoon Card: Heroism (19287) | 0.0 | 21.6 |  |  | 21.6 | 21.6 | 21.6 | 21.6 | 21.6 | 21.6 | 21.6 | top |  |
| 10 | Chained Essence of Eranikus (10455) | 0.0 | 20.3 |  |  | 20.3 | 20.3 | 20.3 | 20.3 | 20.3 | 20.3 | 20.3 | top |  |
| 11 | Adaptive Combat Assistant (272437) | 12.3 | 3.2 |  |  | 15.6 | 19.8 | 16.7 | 14.9 | 14.6 | 13.6 | 15.2 | top, guide |  |
| 12 | Prism of Duality (278304) | 9.7 | 0.7 |  |  | 10.4 | 19.5 | 8.0 | 9.1 | 8.8 | 14.5 | 13.8 | top |  |
| 13 | Vigilance Charm (18370) | 3.3 | 14.4 |  |  | 17.7 | 17.8 | 17.5 | 17.7 | 17.9 | 17.6 | 17.6 | top |  |
| 14 | The Hanging Thread (278939) | 15.3 |  |  |  | 15.3 | 14.9 | 14.8 | 17.8 | 15.2 | 16.7 | 15.7 | top |  |
| 15 | Defiler's Talisman (21115) | 7.6 | 8.3 |  |  | 15.9 | 15.9 | 15.2 | 17.6 | 16.0 | 17.2 | 16.8 | top |  |
| 16 | Left Tusk of Umbrinoth (278990) | 8.9 |  |  |  | 8.9 | 17.2 | 6.7 | 7.7 | 7.4 | 12.6 | 12.0 | top |  |
| 17 | Right Tusk of Umbrinoth (280573) | 12.3 |  |  |  | 12.3 | 16.6 | 13.4 | 11.6 | 11.4 | 10.3 | 11.9 | top |  |
| 18 | Smolderweb's Eye (13213) | 8.6 |  |  |  | 8.6 | 16.1 | 6.6 | 7.6 | 7.6 | 12.2 | 11.6 | top, guide |  |
| 19 | Smotts' Compass (4130) | 8.8 |  |  |  | 8.8 | 9.6 | 11.7 | 15.9 | 7.1 | 2.4 | 2.0 | top, guide |  |
| 20 | Frostwolf Insignia Rank 3 (17906) | 8.8 |  |  |  | 8.8 | 9.6 | 11.7 | 15.9 | 7.1 | 2.4 | 2.0 | top, unvalued: unmodelled use |  |
| 21 | Frostwolf Insignia Rank 4 (17907) | 8.8 |  |  |  | 8.8 | 9.6 | 11.7 | 15.9 | 7.1 | 2.4 | 2.0 | top, unvalued: unmodelled use |  |
| 22 | Frostwolf Insignia Rank 5 (17908) | 8.8 |  |  |  | 8.8 | 9.6 | 11.7 | 15.9 | 7.1 | 2.4 | 2.0 | top, unvalued: unmodelled use |  |
| 23 | Weakness Analyzer (272438) | 10.3 | 2.8 |  |  | 13.1 | 13.6 | 13.2 | 13.0 | 15.3 | 13.1 | 13.0 | top |  |
| 24 | Blackhand's Breadth (13965) | 7.0 | 7.3 |  |  | 14.3 | 14.3 | 14.8 | 14.9 | 12.8 | 14.3 | 13.4 | top |  |
| 25 | Mark of Tyranny (13966) | 8.8 | -1.4 |  |  | 7.4 | 8.2 | 10.3 | 14.5 | 5.7 | 1.0 | 0.6 | top, guide |  |
| 26 | Ankh of Life (1713) | 0.0 | 13.9 |  |  | 13.9 | 13.9 | 13.9 | 13.9 | 13.9 | 13.9 | 13.9 | top |  |
| 28 | Major Recombobulator (18637) | 0.0 | 12.9 |  |  | 12.9 | 12.9 | 12.9 | 12.9 | 12.9 | 12.9 | 12.9 | top |  |
| 31 | Shen'dralar Relic (277559) | 9.4 |  |  |  | 9.4 | 9.5 | 9.4 | 12.2 | 10.3 | 11.3 | 10.6 | top, guide |  |
| 32 | Heart of Wyrmthalak (22321) | 0.0 | 11.7 |  |  | 11.8 | 11.9 | 11.8 | 11.7 | 11.7 | 11.8 | 11.8 | top, guide |  |
| 33 | Infernal Lasso (219345) | 4.6 | 6.1 |  |  | 10.7 | 10.9 | 10.7 | 10.6 | 11.7 | 10.7 | 10.6 | top |  |
| 34 | Relentless Raider's Seal (272060) | 9.0 |  |  |  | 9.0 | 9.2 | 8.7 | 11.5 | 9.6 | 10.8 | 10.2 | top |  |
| 37 | Briarwood Reed (12930) | 8.6 |  |  |  | 8.6 | 9.1 | 8.7 | 8.5 | 10.5 | 8.7 | 8.5 | guide |  |
| 39 | Force of Will (11810) | 5.8 | 1.4 |  |  | 7.2 | 7.5 | 8.6 | 10.0 | 6.1 | 3.2 | 2.8 | guide |  |
| 41 | Darkmoon Card: Maelstrom (19289) | 0.0 | 9.2 |  |  | 9.2 | 9.2 | 9.2 | 9.2 | 9.2 | 9.2 | 9.2 | guide |  |
| 45 | Guardian Talisman (1490) | 6.8 |  |  |  | 6.8 | 6.9 | 6.2 | 8.3 | 6.9 | 8.0 | 7.6 | guide |  |
| 53 | Ultra-Flash Shadow Reflector (18639) | 5.1 |  |  |  | 5.1 | 4.3 | 5.5 | 6.2 | 4.8 | 5.4 | 4.5 | unvalued: unmodelled use |  |
| 68 | Smoking Heart of the Mountain (11811) | 2.6 | 0.6 |  |  | 3.2 | 2.8 | 3.3 | 3.6 | 3.6 | 3.5 | 3.2 | guide |  |
| 74 | Heart of Noxxion (17744) | 1.4 |  |  |  | 1.4 | 1.2 | 1.4 | 1.5 | 2.2 | 1.7 | 1.7 | unvalued: unmodelled use |  |
| 81 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.2 | 0.0 | 0.0 | 0.0 | 0.1 | 0.1 | unvalued: unmodelled use |  |
| 85 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 111 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 113 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (36 of 671 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hand of Edward the Odd (2243) | 51.7 | -0.0 | -12.7 |  | 39.1 | 42.5 | 40.5 | 39.1 | 50.3 | 39.7 | 39.0 | top, guide |  |
| 2 | Blade of Necromancy (22332) | 41.2 |  |  |  | 41.2 | 43.5 | 41.9 | 40.9 | 50.2 | 41.5 | 40.9 | top, current | yes |
| 3 | Flurry Axe (871) | 0.0 | 35.6 | 11.3 |  | 46.9 | 46.9 | 46.9 | 46.9 | 46.9 | 46.9 | 46.9 | top, guide |  |
| 4 | Amalgamation Splitter (280207) | 21.0 | 26.3 | -19.3 |  | 28.0 | 27.8 | 27.8 | 35.3 | 24.3 | 23.7 | 23.0 | top |  |
| 5 | Dimensional Blade of the Channeler (15219, suffix 990622) | 35.8 |  | -10.2 |  | 25.6 | 27.3 | 25.5 | 26.7 | 32.2 | 26.9 | 26.2 | top, guide |  |
| 6 | Hanzo Sword (8190) | 0.0 | 11.4 | 13.0 |  | 24.4 | 24.4 | 24.4 | 24.4 | 24.4 | 24.4 | 24.4 | top |  |
| 7 | Bone Slicing Hatchet (18737) | 17.0 |  | -3.1 |  | 13.9 | 13.7 | 13.9 | 20.1 | 10.4 | 9.5 | 8.9 | top |  |
| 8 | Rune Sword of the Channeler (15216, suffix 990606) | 29.9 |  | -18.5 |  | 11.4 | 12.8 | 11.3 | 12.4 | 16.8 | 12.5 | 11.9 | top |  |
| 9 | The Jaw Breaker (22322) | 7.8 |  | 6.0 |  | 13.8 | 13.9 | 14.3 | 14.5 | 12.3 | 13.8 | 12.9 | top |  |
| 10 | Swiftstrike Cudgel (11964) | 11.5 |  | -3.1 |  | 8.4 | 14.4 | 7.0 | 9.6 | 6.0 | 9.2 | 8.6 | top |  |
| 11 | Masterwork Stormhammer (12794) | 0.0 | 6.9 | 4.6 |  | 11.4 | 11.4 | 11.4 | 11.4 | 11.4 | 11.4 | 11.4 | top |  |
| 12 | Premier High Warlord's Quickblade (272684) | 16.8 |  | -8.2 |  | 8.6 | 8.8 | 7.9 | 11.3 | 8.0 | 10.4 | 9.4 | top |  |
| 13 | Quel'Serrar (18348) | 9.8 | 19.8 | -22.5 |  | 7.1 | 7.2 | 6.3 | 9.3 | 7.3 | 8.8 | 8.3 | top |  |
| 14 | Eluvi'tor (284042) | 0.0 |  | 7.8 |  | 7.8 | 7.8 | 7.8 | 7.8 | 7.8 | 7.8 | 7.8 | top |  |
| 15 | Soul Breaker (13408) | 0.0 | 7.3 | -2.5 |  | 4.8 | 4.8 | 4.8 | 4.8 | 4.8 | 4.8 | 4.8 | top |  |
| 16 | Beastbreaker (278222) | 7.6 |  | -5.2 |  | 2.4 | 2.6 | 1.9 | 3.6 | 2.5 | 3.3 | 3.0 | top |  |
| 17 | Silent Fang (13953) | 0.0 |  | 3.5 |  | 3.5 | 3.5 | 3.5 | 3.5 | 3.5 | 3.5 | 3.5 | top, unvalued: unmodelled chance on hit |  |
| 18 | Grave Scepter (15863) | 26.5 |  | -29.3 |  | -2.9 | -1.1 | -2.1 | -2.8 | 2.8 | -2.5 | -2.9 | top, guide |  |
| 19 | Eventide Blade (278221) | 63.1 |  | -72.4 |  | -9.3 | -6.2 | -8.0 | -9.1 | 1.4 | -8.8 | -10.5 | top |  |
| 20 | Mirah's Song (15806) | 12.1 |  | -15.1 |  | -3.0 | -3.1 | -2.9 | 0.7 | -5.3 | -6.6 | -6.9 | top |  |
| 21 | Riftbite (278665) | 0.0 |  | -2.7 |  | -2.7 | -2.7 | -2.7 | -2.7 | -2.7 | -2.7 | -2.7 | top |  |
| 26 | Iceblade Hacker (13952) | 0.0 | 73.9 | -86.9 |  | -13.0 | -13.0 | -13.0 | -13.0 | -13.0 | -13.0 | -13.0 | guide |  |
| 35 | Greenhammer (279261) | 25.3 |  | -50.9 |  | -25.7 | -18.2 | -28.2 | -21.4 | -29.0 | -23.7 | -25.1 | guide |  |
| 38 | Fist of Stone (17733) | 8.3 |  | -32.5 |  | -24.2 | -24.1 | -24.9 | -22.3 | -24.0 | -22.7 | -23.2 | unvalued: unmodelled chance on hit |  |
| 47 | Fist of Stone (17943) | 1.9 |  | -32.9 |  | -30.9 | -30.8 | -31.1 | -30.3 | -31.0 | -30.6 | -30.8 | unvalued: unmodelled chance on hit |  |
| 50 | Ironwood Blade (279259) | 19.7 |  | -59.6 |  | -39.9 | -32.2 | -42.8 | -38.9 | -40.9 | -34.9 | -36.0 | guide |  |
| 51 | Fist of the Damned (10804) | 2.9 |  | -36.6 |  | -33.7 | -33.6 | -33.0 | -32.3 | -34.3 | -35.7 | -35.9 | unvalued: unmodelled chance on hit |  |
| 57 | Hammer of the Fallen Thane (227935) | 42.8 |  | -89.2 |  | -46.4 | -43.6 | -45.5 | -45.5 | -37.9 | -45.2 | -46.0 | guide: unmodelled chance on hit |  |
| 59 | Mastersmith's Hammer (18048) | 54.5 |  | -104.1 |  | -49.6 | -39.8 | -51.6 | -49.2 | -42.3 | -44.5 | -46.1 | guide |  |
| 60 | Jang'thraze the Protector (9380) | 0.0 |  | -39.8 |  | -39.8 | -39.8 | -39.8 | -39.8 | -39.8 | -39.8 | -39.8 | unvalued: unmodelled use, chance on hit |  |
| 61 | Jang'thraze the Protector (11086) | 0.0 |  | -39.8 |  | -39.8 | -39.8 | -39.8 | -39.8 | -39.8 | -39.8 | -39.8 | unvalued: unmodelled use, chance on hit |  |
| 85 | Elderwild Construction Hammer (281586) | 45.1 |  | -109.0 |  | -63.8 | -61.2 | -63.3 | -62.4 | -55.3 | -62.3 | -63.1 | guide |  |
| 86 | Arbiter's Blade (11784) | 46.1 |  | -109.2 |  | -63.1 | -55.6 | -64.2 | -62.6 | -56.4 | -59.2 | -60.5 | guide |  |
| 136 | Mass of McGowan (13006) | 10.8 |  | -97.7 |  | -86.8 | -86.7 | -87.6 | -85.1 | -86.5 | -85.6 | -86.0 | guide |  |
| 140 | Serenity (12781) | 0.0 |  | -87.8 |  | -87.8 | -87.8 | -87.8 | -87.8 | -87.8 | -87.8 | -87.8 | unvalued: unmodelled chance on hit |  |
| 162 | Demonfork (12621) | 0.0 |  | -104.0 |  | -104.0 | -104.0 | -104.0 | -104.0 | -104.0 | -104.0 | -104.0 | unvalued: unmodelled chance on hit |  |

## offhand (50 of 2055 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bulwark of Lost Seasons (278216) | 218.8 |  |  |  | 218.8 | 201.4 | 199.7 | 251.1 | 202.6 | 216.3 | 208.1 | top, top shield |  |
| 2 | Crystalline Rampart (278658) | 224.8 |  |  |  | 224.8 | 215.4 | 201.8 | 250.4 | 211.9 | 233.8 | 225.8 | top, top shield, current | yes |
| 3 | Barrow Bastion (278992) | 213.5 |  |  |  | 213.5 | 197.8 | 198.0 | 250.3 | 197.9 | 206.9 | 198.9 | top, top shield |  |
| 4 | Premier High Warlord's Barricade (278469) | 210.4 |  |  |  | 210.4 | 193.6 | 189.3 | 237.9 | 197.6 | 216.9 | 209.5 | top, top shield |  |
| 5 | Premier High Warlord's Shield Wall (272591) | 210.4 |  |  |  | 210.4 | 192.9 | 188.5 | 237.4 | 197.1 | 216.5 | 209.1 | top, top shield |  |
| 6 | Evergreen Shield (279262) | 207.3 |  |  |  | 207.3 | 190.7 | 187.2 | 233.4 | 193.9 | 213.0 | 205.0 | top, top shield, guide |  |
| 7 | The Immovable Object (19321) | 201.6 |  |  |  | 201.6 | 185.2 | 181.1 | 225.8 | 187.3 | 208.5 | 201.8 | top, top shield, guide |  |
| 8 | Barrier Shield (18499) | 188.6 |  |  |  | 188.6 | 171.7 | 172.7 | 219.3 | 171.9 | 183.6 | 176.6 | top, top shield, guide |  |
| 9 | Bloodfur Bulwark (280063) | 185.0 |  |  |  | 185.0 | 168.8 | 169.4 | 216.6 | 169.4 | 180.6 | 173.5 | top, top shield, guide |  |
| 10 | Masterwork Shield of Blocking (10271, suffix 1678) | 175.2 |  |  |  | 175.2 | 158.2 | 163.8 | 214.6 | 158.2 | 158.5 | 150.9 | top |  |
| 11 | Hyperion Shield of Blocking (10367, suffix 1677) | 175.2 |  |  |  | 175.2 | 158.2 | 163.8 | 214.6 | 158.2 | 158.5 | 150.9 | top |  |
| 12 | Exalted Shield of Blocking (14982, suffix 1677) | 175.2 |  |  |  | 175.2 | 158.2 | 163.8 | 214.6 | 158.2 | 158.5 | 150.9 | top, top shield |  |
| 13 | Mercurial Guard of Blocking (10158, suffix 1677) | 172.6 |  |  |  | 172.6 | 155.9 | 161.5 | 211.7 | 155.8 | 155.9 | 148.3 | top |  |
| 14 | Draconian Deflector (12602) | 181.1 |  |  |  | 181.1 | 167.4 | 167.1 | 209.4 | 166.9 | 175.3 | 168.4 | top, guide |  |
| 15 | Intricately Runed Shield (18696) | 187.1 |  |  |  | 187.1 | 172.0 | 168.4 | 208.6 | 174.5 | 192.9 | 186.8 | top, top shield, guide |  |
| 16 | Darrowshire Strongguard (14002) | 175.9 |  |  |  | 175.9 | 161.4 | 160.0 | 200.8 | 163.7 | 175.4 | 168.9 | top, guide |  |
| 17 | Skullflame Shield (1168) | 170.2 | 6.9 |  |  | 177.1 | 161.3 | 159.4 | 198.5 | 165.0 | 180.4 | 174.2 | top, guide |  |
| 18 | Demon Guard of Blocking (10366, suffix 1675) | 164.6 |  |  |  | 164.6 | 148.9 | 152.5 | 198.2 | 149.6 | 152.7 | 145.8 | top |  |
| 19 | Draconian Aegis of the Legion (22336) | 177.1 |  |  |  | 177.1 | 162.9 | 159.6 | 198.1 | 167.8 | 181.2 | 175.2 | top, guide |  |
| 20 | Avalanchion's Stony Hide (18673) | 176.0 |  |  |  | 176.0 | 161.6 | 157.9 | 198.1 | 164.1 | 182.0 | 175.9 | top, top shield |  |
| 21 | Raptorscale Bulwark (280014) | 172.7 |  |  |  | 172.7 | 157.3 | 155.0 | 197.2 | 160.7 | 171.9 | 165.9 | top |  |
| 22 | Petrified Bark Shield (18352) | 176.9 |  |  |  | 176.9 | 161.6 | 158.8 | 196.8 | 164.2 | 181.8 | 176.2 | top, top shield |  |
| 26 | Sacred Protector (16998) | 170.2 |  |  |  | 170.2 | 156.2 | 152.8 | 192.8 | 159.0 | 175.5 | 169.5 | top, guide |  |
| 31 | Rattlecage Buckler (14528) | 168.9 |  |  |  | 168.9 | 154.8 | 152.3 | 190.5 | 158.1 | 173.2 | 167.2 | top |  |
| 33 | Observer's Shield (18485) | 169.6 |  |  |  | 169.6 | 163.5 | 151.2 | 189.5 | 157.1 | 177.2 | 171.0 | top, guide |  |
| 34 | Plague Defiled Buckler (276456) | 168.8 |  |  |  | 168.8 | 154.9 | 151.9 | 189.2 | 160.1 | 173.1 | 167.4 | top |  |
| 36 | Argent Defender (13243) | 167.0 |  |  |  | 167.0 | 152.6 | 149.4 | 188.6 | 155.8 | 171.6 | 165.7 | guide |  |
| 41 | Garrett Family Crest (13083) | 163.9 |  |  |  | 163.9 | 149.4 | 147.3 | 185.7 | 151.1 | 165.0 | 159.5 | guide |  |
| 63 | Blackskull Shield (1169) | 151.7 |  |  |  | 151.7 | 143.6 | 137.9 | 170.1 | 141.5 | 153.7 | 150.0 | guide |  |
| 94 | Premier High Warlord's Tome of Destruction (272685) | 23.1 |  |  |  | 23.1 | 24.3 | 22.6 | 26.7 | 25.3 | 26.0 | 25.1 | top held |  |
| 95 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 19.5 |  |  |  | 19.5 | 19.3 | 19.1 | 25.9 | 16.6 | 16.7 | 15.9 | top held |  |
| 96 | Master's Rod of the Monkey (15942, suffix 614) | 19.5 |  |  |  | 19.5 | 19.3 | 19.1 | 25.9 | 16.6 | 16.7 | 15.9 | top held |  |
| 97 | Eternal Rod of the Monkey (15989, suffix 614) | 19.5 |  |  |  | 19.5 | 19.3 | 19.1 | 25.9 | 16.6 | 16.7 | 15.9 | top held |  |
| 98 | Elegant Scepter of the Monkey (15940, suffix 611) | 17.7 |  |  |  | 17.7 | 17.6 | 17.4 | 23.5 | 15.1 | 15.1 | 14.4 | top held |  |
| 99 | Bonecaster's Star of the Monkey (15986, suffix 611) | 17.7 |  |  |  | 17.7 | 17.6 | 17.4 | 23.5 | 15.1 | 15.1 | 14.4 | top held |  |
| 100 | Astral Orb of the Monkey (15987, suffix 611) | 17.7 |  |  |  | 17.7 | 17.6 | 17.4 | 23.5 | 15.1 | 15.1 | 14.4 | top held |  |
| 101 | Resplendent Orb of the Monkey (15988, suffix 611) | 17.7 |  |  |  | 17.7 | 17.6 | 17.4 | 23.5 | 15.1 | 15.1 | 14.4 | top held |  |
| 102 | Tome of Knowledge (13385) | 16.9 |  |  |  | 16.9 | 17.2 | 16.9 | 21.8 | 15.0 | 14.9 | 14.4 | top held |  |
| 103 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 16.0 |  |  |  | 16.0 | 15.8 | 15.6 | 21.2 | 13.6 | 13.6 | 13.0 | top held |  |
| 109 | Despair's End (278405) | 17.9 |  |  |  | 17.9 | 18.9 | 17.6 | 20.8 | 19.4 | 20.2 | 19.5 | top held |  |
| 110 | Tome of the Darkspear Prophecy (272087) | 17.5 |  |  |  | 17.5 | 18.2 | 16.9 | 20.6 | 18.8 | 20.0 | 19.3 | top held |  |
| 111 | Therazane's Touch (19315) | 16.6 |  |  |  | 16.6 | 17.5 | 16.9 | 16.5 | 20.2 | 16.7 | 16.5 | top held |  |
| 115 | Tome of the Lost (22253) | 16.5 |  |  |  | 16.5 | 17.4 | 16.4 | 18.0 | 18.8 | 17.8 | 17.3 | top held |  |
| 116 | Brightly Glowing Stone (18523) | 16.3 |  |  |  | 16.3 | 16.7 | 15.5 | 18.7 | 17.8 | 18.3 | 17.6 | top held |  |
| 117 | Faintly Glowing Orb (279912) | 16.1 |  |  |  | 16.1 | 16.6 | 15.4 | 18.3 | 17.7 | 17.9 | 17.3 | top held |  |
| 118 | Skull of Burning Shadows (13524) | 10.6 |  |  |  | 10.6 | 17.9 | 8.8 | 10.1 | 9.1 | 14.2 | 13.2 | top held |  |
| 119 | Lei of the Lifegiver (19312) | 15.0 |  |  |  | 15.0 | 15.9 | 14.6 | 17.0 | 16.7 | 16.6 | 16.0 | top held |  |
| 134 | Furbolg Medicine Pouch (16768) | 7.6 |  |  |  | 7.6 | 7.6 | 6.9 | 9.3 | 7.7 | 8.9 | 8.5 | unvalued: unmodelled use |  |
| 151 | Testament of Hope (13315) | 3.4 |  |  |  | 3.4 | 3.6 | 3.5 | 3.4 | 4.2 | 3.5 | 3.4 | unvalued: unmodelled use |  |
| 164 | Lapidis Tankard of Tidesippe (4696) | -15.2 |  |  |  | -15.2 | -14.6 | -15.3 | -21.1 | -11.1 | -9.2 | -8.7 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 24.6 |  |  |  | 24.6 | 23.7 | 22.9 | 25.3 | 21.9 | 26.7 | 26.4 | top, current | yes |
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

