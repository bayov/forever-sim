# Shortlist: paladin_protection_max_survival

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `d5c17888668a11ef8ff2`, in 6m32s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.3% (below 8% hit), Defense 440.0 (at 440 Defense), miss+dodge+parry+block 68.9% (below uncrushable).

Final set: hit 7.3% (below 8% hit), Defense 440.0 (at 440 Defense), miss+dodge+parry+block 68.9% (below uncrushable).

Weights per point (the six largest):

- current: Dodge 7.1240, Parry 6.7501, Block 6.0281, SpellHaste -5.4744, Hit 4.7250, Crit 4.7003
- below 8% hit: Hit 15.1956, Dodge 12.5600, Parry 11.1145, Expertise 9.8502, SpellHaste -7.0189, Block 6.9723
- above 8% hit: Dodge 8.9824, Parry 8.1223, Crit 5.2642, Hit 3.9922, SpellHaste -3.6140, Block 3.5673
- below 440 Defense: Parry 11.1633, Dodge 10.4561, Expertise 10.3143, Block 8.2995, Hit 8.2468, Crit 7.2597
- above 440 Defense: Dodge 13.7583, Parry 13.6652, Expertise 9.7153, Hit 7.2929, MeleeHaste 7.2452, Block 5.6672
- below uncrushable: Parry 4.9637, Dodge 4.9047, SpellHaste -4.7674, Hit 4.1260, Expertise 4.0640, MeleeHaste 3.5588
- above uncrushable: Parry 5.0880, Dodge 4.7924, Crit 4.4127, Hit 3.9534, SpellHaste -3.8096, MeleeHaste 3.6512

## head (50 of 2530 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Greathelm (280937) | 80.4 |  |  | 10.8 | 91.2 | 110.2 | 83.4 | 136.3 | 97.5 | 83.2 | 82.4 | top, current: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Vanguard Greathelm (279490) | 73.7 |  |  |  | 73.7 | 92.2 | 71.0 | 114.4 | 80.9 | 78.2 | 77.6 | top |  |
| 3 | Helm of the Unbreakable (278315) | 59.9 |  |  |  | 59.9 | 93.1 | 63.6 | 112.8 | 81.5 | 70.7 | 66.6 | top |  |
| 4 | Crown of the Crescent Hunt (278302) | 50.7 |  |  |  | 50.7 | 92.3 | 55.9 | 105.3 | 68.6 | 59.2 | 58.5 | top |  |
| 5 | Judgement Crown (16955) | 67.1 |  |  |  | 67.1 | 81.8 | 65.1 | 100.4 | 71.0 | 72.1 | 72.9 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 6 | Helm of the Empty Vessel (278432) | 55.3 |  |  |  | 55.3 | 80.3 | 56.9 | 99.9 | 69.0 | 66.1 | 63.9 | top |  |
| 7 | Soulforge Faceguard (226989) | 58.9 |  |  | 2.7 | 61.6 | 76.4 | 58.2 | 99.3 | 65.5 | 66.6 | 65.9 | top, guide |  |
| 8 | Crown of Vigilance (278451) | 56.9 |  |  |  | 56.9 | 68.4 | 53.7 | 91.6 | 57.7 | 60.0 | 61.0 | top |  |
| 9 | Justice Crown (280930) | 59.6 |  |  | 0.6 | 60.2 | 72.2 | 56.9 | 90.6 | 61.2 | 64.5 | 64.7 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 10 | Howling Peak Helm (279515) | 41.9 |  |  |  | 41.9 | 66.5 | 46.5 | 88.7 | 54.7 | 50.0 | 49.7 | top |  |
| 11 | Enriched Thorium Helm (250597) | 58.6 |  |  |  | 58.6 | 73.4 | 57.1 | 88.4 | 65.8 | 60.6 | 59.9 | top, guide |  |
| 12 | Greathelm of the Colossus (278258) | 58.2 |  |  |  | 58.2 | 79.8 | 53.9 | 88.2 | 58.9 | 62.0 | 61.2 | top |  |
| 13 | Justice Headpiece (280936) | 54.7 |  |  | 1.0 | 55.7 | 66.2 | 52.1 | 87.2 | 55.7 | 61.0 | 60.9 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 14 | Stalwart Helm (250599) | 58.5 |  |  |  | 58.5 | 86.5 | 55.9 | 79.4 | 65.0 | 58.9 | 59.4 | top, guide |  |
| 15 | Helm of Valor (16731) | 50.8 |  |  | 1.6 | 52.4 | 68.5 | 51.5 | 86.4 | 54.7 | 59.2 | 58.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Outlaw's Collar (279253) | 43.2 |  |  |  | 43.2 | 68.3 | 47.5 | 86.0 | 52.3 | 50.4 | 50.9 | top |  |
| 17 | Enchanted Thorium Helm (12620) | 53.9 |  |  |  | 53.9 | 69.2 | 51.8 | 85.8 | 60.2 | 55.7 | 54.2 | top, guide |  |
| 18 | Soulforge Greathelm (226976) | 53.7 |  |  | 2.7 | 56.5 | 68.7 | 54.3 | 85.8 | 57.7 | 59.1 | 60.1 | top |  |
| 19 | Mask of the Dreadmother (278936) | 45.6 |  |  |  | 45.6 | 70.9 | 48.6 | 85.6 | 61.0 | 49.0 | 47.4 | top |  |
| 20 | Thaloruun, Crown of the Wild King (278488) | 39.1 |  |  |  | 39.1 | 73.4 | 48.2 | 85.4 | 59.2 | 48.4 | 47.5 | top |  |
| 21 | Helm of Narv (2245) | 45.0 |  |  |  | 45.0 | 66.3 | 47.1 | 84.9 | 52.1 | 53.9 | 53.0 | top |  |
| 22 | Roostkeeper's Visage (278273) | 43.4 |  |  |  | 43.4 | 71.7 | 46.3 | 84.8 | 63.0 | 49.8 | 46.5 | top |  |
| 23 | Exalted Helmet of the Defender (14979, suffix 990598) | 50.0 |  |  |  | 50.0 | 63.2 | 48.5 | 77.8 | 56.2 | 51.6 | 50.7 | top |  |
| 24 | The Black Helm (276071) | 51.8 |  |  |  | 51.8 | 66.4 | 49.7 | 82.5 | 57.3 | 53.8 | 52.5 | top, guide |  |
| 25 | Crown of the Blackmaw (278960) | 54.2 |  |  |  | 54.2 | 66.0 | 51.3 | 82.2 | 52.1 | 57.6 | 57.9 | top |  |
| 26 | Hood of Fractured Halls (278972) | 41.3 |  |  |  | 41.3 | 79.7 | 43.7 | 81.8 | 55.6 | 46.3 | 45.6 | top |  |
| 27 | Lightforge Helm (16727) | 45.4 |  |  | 2.9 | 48.3 | 62.9 | 47.4 | 81.3 | 51.9 | 54.0 | 53.6 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Helm of the Executioner (22411) | 51.9 |  |  |  | 51.9 | 76.7 | 47.6 | 81.0 | 53.8 | 55.6 | 54.7 | top, guide |  |
| 29 | Lionheart Helm (12640) | 52.4 |  |  |  | 52.4 | 81.0 | 50.1 | 76.7 | 55.5 | 49.8 | 51.2 | top, guide |  |
| 30 | Mask of Festering Madness (278237) | 38.9 |  |  |  | 38.9 | 75.5 | 44.5 | 80.5 | 54.8 | 46.3 | 45.8 | top |  |
| 31 | Hyperion Helm of the Defender (10388, suffix 990598) | 49.7 |  |  |  | 49.7 | 62.8 | 48.2 | 77.3 | 55.9 | 51.3 | 50.3 | guide |  |
| 34 | Soulforge Crown (226981) | 48.7 |  |  | 2.7 | 51.4 | 61.2 | 49.0 | 78.9 | 51.4 | 53.9 | 54.8 | top |  |
| 35 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 48.2 |  |  |  | 48.2 | 61.3 | 45.7 | 77.0 | 54.5 | 49.4 | 48.2 | guide |  |
| 36 | Helm of the Murkwatch (278417) | 47.6 |  |  |  | 47.6 | 70.0 | 44.4 | 76.7 | 52.7 | 51.3 | 51.3 | top |  |
| 37 | Helm of Awareness (18313) | 50.2 |  |  |  | 50.2 | 67.2 | 51.2 | 76.0 | 61.4 | 49.6 | 48.9 | top |  |
| 39 | Beaststalker's Cap (16677) | 36.9 |  |  | 0.7 | 37.5 | 57.4 | 40.6 | 75.8 | 46.7 | 44.7 | 44.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Grand Crusader's Helm (18718) | 49.9 |  |  |  | 49.9 | 61.3 | 48.7 | 72.1 | 51.3 | 54.4 | 54.7 | top, guide |  |
| 49 | Starsong Circlet (278457) | 43.0 |  |  |  | 43.0 | 71.5 | 41.0 | 70.1 | 53.3 | 47.7 | 47.7 | top |  |
| 69 | Shadowcraft Cap (16707) | 29.5 |  |  | 0.7 | 30.2 | 49.7 | 34.1 | 62.3 | 39.1 | 37.1 | 36.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Blessed Plate Helm (250593) | 41.0 |  |  | 4.5 | 45.4 | 52.2 | 43.9 | 60.2 | 45.8 | 47.7 | 48.0 | set partner |  |
| 76 | Imperial Plate Helm (12427) | 37.8 |  |  | 3.2 | 41.0 | 48.6 | 38.4 | 60.1 | 39.5 | 44.4 | 43.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 101 | Coif of Elements (16667) | 30.7 |  |  | 2.9 | 33.6 | 40.6 | 31.6 | 53.5 | 35.4 | 36.0 | 36.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Defias Enforcer's Mask (287019) | 19.4 |  |  |  | 19.4 | 36.2 | 22.2 | 44.4 | 29.9 | 28.1 | 25.8 | unvalued: set not in the sim |  |
| 143 | Dreadmist Mask (16698) | 19.4 |  |  | 2.7 | 22.1 | 28.3 | 20.8 | 38.4 | 24.9 | 24.5 | 24.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Wildheart Cowl (16720) | 17.3 |  |  | 3.5 | 20.9 | 25.7 | 19.5 | 34.9 | 22.4 | 22.4 | 22.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | The Postmaster's Band (13390) | 16.9 |  |  | 3.5 | 20.4 | 25.5 | 19.4 | 34.5 | 23.4 | 21.9 | 22.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 167 | Magister's Crown (16686) | 15.3 |  |  | 2.7 | 18.1 | 22.8 | 16.8 | 33.2 | 21.1 | 19.4 | 19.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Devout Crown (16693) | 15.1 |  |  | 2.7 | 17.9 | 22.9 | 16.5 | 33.0 | 20.1 | 19.8 | 19.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Twilight Cultist Cowl (20408) | 3.3 |  |  |  | 3.3 | 3.6 | 3.1 | 4.6 | 3.1 | 3.5 | 3.5 | unvalued: set not in the sim |  |
| 230 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (40 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 19.5 |  |  |  | 19.5 | 46.9 | 21.0 | 41.9 | 29.2 | 22.4 | 21.8 | top |  |
| 2 | Locket of Forbidden Love (279498) | 16.2 |  |  |  | 16.2 | 39.3 | 23.5 | 46.1 | 31.8 | 23.1 | 22.4 | top |  |
| 3 | Oath of Elune (278538) | 24.4 |  |  |  | 24.4 | 38.3 | 25.9 | 41.8 | 35.8 | 23.1 | 22.1 | top, current | yes |
| 4 | Great Bear's Mark (278323) | 15.7 |  |  |  | 15.7 | 35.1 | 19.7 | 40.4 | 31.5 | 21.5 | 18.9 | top |  |
| 5 | Amulet of the Darkmoon (19491) | 16.6 |  |  |  | 16.6 | 32.7 | 21.3 | 39.6 | 25.7 | 21.4 | 21.1 | top |  |
| 6 | Skywarden Pendant (278298) | 16.5 |  |  |  | 16.5 | 38.1 | 19.3 | 36.3 | 25.1 | 18.6 | 18.6 | top |  |
| 7 | Onyxia Tooth Pendant (18404) | 17.3 |  |  |  | 17.3 | 36.9 | 18.6 | 34.0 | 23.6 | 18.0 | 18.6 | top |  |
| 8 | Horn of Ve'han (275736) | 17.0 |  |  |  | 17.0 | 36.4 | 16.1 | 31.0 | 24.9 | 16.0 | 15.2 | top, guide |  |
| 9 | Gorget of Remorse (278475) | 12.8 |  |  |  | 12.8 | 35.2 | 16.3 | 35.5 | 26.5 | 20.2 | 17.8 | top |  |
| 10 | Evil Eye Pendant (18381) | 13.8 |  |  |  | 13.8 | 28.5 | 18.9 | 33.0 | 27.3 | 14.0 | 13.4 | top |  |
| 11 | Talisman of Evasion (13177) | 16.8 |  |  |  | 16.8 | 31.5 | 21.6 | 32.1 | 32.6 | 13.8 | 13.2 | top, guide |  |
| 12 | Scout's Medallion (19534) | 12.7 |  |  |  | 12.7 | 25.2 | 16.3 | 31.6 | 19.7 | 16.9 | 16.6 | top |  |
| 13 | King's Covenant (278495) | 17.3 |  |  |  | 17.3 | 31.6 | 16.9 | 24.1 | 23.0 | 16.9 | 17.4 | top |  |
| 14 | Shockseed Amulet (278546) | 18.9 |  |  |  | 18.9 | 25.9 | 19.5 | 30.0 | 21.9 | 21.2 | 22.1 | top |  |
| 15 | Artifact Seeker's Pendant (277202) | 13.8 |  |  |  | 13.8 | 23.4 | 15.1 | 28.9 | 17.7 | 17.2 | 16.8 | top |  |
| 16 | Whisperchain Amulet (278453) | 17.3 |  |  |  | 17.3 | 25.3 | 18.6 | 28.6 | 19.8 | 19.1 | 20.3 | top |  |
| 17 | Pendant of Celerity (22340) | 9.3 |  |  |  | 9.3 | 26.4 | 11.3 | 21.8 | 16.5 | 10.4 | 10.2 | top |  |
| 18 | Nacreous Shell Necklace (22403) | 13.0 |  |  |  | 13.0 | 26.3 | 11.9 | 22.9 | 17.0 | 13.5 | 13.5 | top, guide |  |
| 19 | Prismatic Pendant of Eluding (12048, suffix 1773) | 11.2 |  |  |  | 11.2 | 22.7 | 15.6 | 22.7 | 22.1 | 10.6 | 10.4 | top |  |
| 19 | Prismatic Pendant of the Defender (12048, suffix 990423) | 13.7 |  |  |  | 13.7 | 19.9 | 13.7 | 23.7 | 17.9 | 14.2 | 13.8 | top |  |
| 19 | Prismatic Pendant of the Monkey (12048, suffix 613) | 11.0 |  |  |  | 11.0 | 20.4 | 13.1 | 26.0 | 15.7 | 14.5 | 14.2 | top |  |
| 19 | Prismatic Pendant of the Monkey (12048, suffix 612) | 10.9 |  |  |  | 10.9 | 20.7 | 13.3 | 26.2 | 16.0 | 14.4 | 14.1 | top |  |
| 20 | Everstaring Abomination Eye (284097) | 12.3 |  |  |  | 12.3 | 26.1 | 10.9 | 23.0 | 14.9 | 13.8 | 13.3 | top |  |
| 21 | Star of Mystaria (12103) | 10.5 |  |  |  | 10.5 | 26.1 | 8.9 | 20.7 | 14.3 | 10.7 | 10.4 | top |  |
| 22 | Medallion of Grand Marshal Morris (13091) | 14.1 |  |  |  | 14.1 | 22.4 | 15.0 | 26.0 | 23.3 | 11.6 | 10.7 | top, guide |  |
| 23 | Scout's Medallion (19535) | 10.2 |  |  |  | 10.2 | 20.1 | 13.0 | 25.3 | 15.8 | 13.5 | 13.3 | top |  |
| 24 | Verek's Collar (11755) | 15.5 |  |  |  | 15.5 | 25.2 | 17.3 | 25.3 | 25.0 | 13.2 | 12.7 | top, guide |  |
| 25 | Woven Ivy Necklace (19159) | 11.2 |  |  |  | 11.2 | 20.3 | 13.1 | 25.0 | 15.6 | 14.3 | 14.0 | top |  |
| 29 | Jungle Necklace of Eluding (12046, suffix 1769) | 10.8 |  |  |  | 10.8 | 21.5 | 14.8 | 21.3 | 21.1 | 9.9 | 9.8 | top |  |
| 30 | Orb of the Darkmoon (19426) | 16.1 |  |  |  | 16.1 | 21.1 | 16.0 | 23.3 | 18.1 | 18.2 | 18.4 | top, guide |  |
| 32 | Umbrinoth's Heart (278913) | 13.1 |  |  |  | 13.1 | 17.7 | 12.4 | 22.9 | 15.0 | 15.0 | 15.1 | top |  |
| 33 | Riptide Pendant (278933) | 14.2 |  |  |  | 14.2 | 20.1 | 14.1 | 22.9 | 14.5 | 14.2 | 14.9 | top |  |
| 35 | Eskhandar's Collar (18205) | 13.5 |  |  |  | 13.5 | 18.5 | 13.4 | 22.6 | 13.5 | 14.2 | 14.8 | top |  |
| 40 | Swamp Pendant of Eluding (12045, suffix 1766) | 10.3 |  |  |  | 10.3 | 20.4 | 14.1 | 19.9 | 20.2 | 9.3 | 9.2 | top |  |
| 43 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 10.3 |  |  |  | 10.3 | 20.4 | 14.1 | 19.9 | 20.2 | 9.3 | 9.2 | top |  |
| 52 | Archlight Talisman (15856) | 10.3 |  |  |  | 10.3 | 13.7 | 9.9 | 17.8 | 12.1 | 11.5 | 11.7 | guide |  |
| 53 | Beads of Ogre Mojo (22149) | 10.2 |  |  |  | 10.2 | 13.5 | 9.8 | 17.7 | 12.3 | 11.3 | 11.6 | guide |  |
| 77 | Lei of Lilies (1315) | 5.9 |  |  |  | 5.9 | 8.5 | 5.3 | 11.4 | 5.9 | 7.5 | 7.2 | unvalued: unmodelled use |  |
| 78 | Drakefire Amulet (16309) | 5.9 |  |  |  | 5.9 | 9.3 | 5.3 | 11.3 | 6.7 | 7.5 | 7.3 | guide |  |
| 86 | Lady Alizabeth's Pendant (13002) | 4.7 |  |  |  | 4.7 | 6.8 | 4.2 | 9.1 | 4.7 | 6.0 | 5.8 | guide |  |

## shoulder (44 of 2203 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Pauldrons (280942) | 64.5 |  |  | 10.8 | 75.4 | 90.3 | 72.9 | 111.5 | 80.3 | 80.2 | 79.5 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Thundercrest Pauldrons (278297) | 58.2 |  |  |  | 58.2 | 91.8 | 63.9 | 109.5 | 80.8 | 66.7 | 63.5 | top, current |  |
| 3 | Pit Lord Pauldrons (278613) | 52.2 |  |  |  | 52.2 | 83.6 | 57.0 | 99.0 | 75.0 | 61.3 | 57.3 | top |  |
| 4 | Justice Pauldrons (273918) | 56.2 |  |  | 10.8 | 67.1 | 80.0 | 64.9 | 98.3 | 71.2 | 71.4 | 70.8 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 5 | Defiler's Plate Spaulders (20212) | 52.4 |  |  | 2.6 | 55.0 | 75.1 | 56.6 | 93.1 | 61.0 | 62.1 | 61.5 | top |  |
| 6 | Drake Root Pauldrons (278394) | 52.8 |  |  |  | 52.8 | 71.6 | 54.2 | 89.0 | 58.2 | 59.2 | 58.7 | top |  |
| 7 | Defiler's Lamellar Spaulders (20184) | 49.8 |  |  |  | 49.8 | 68.9 | 51.4 | 87.7 | 56.6 | 55.9 | 55.5 | top |  |
| 8 | Soulforge Pauldrons (226987) | 52.6 |  |  | 2.7 | 55.3 | 67.2 | 50.7 | 85.2 | 59.2 | 51.6 | 50.9 | top, guide |  |
| 9 | Pauldrons of Zin-Azshari (278526) | 48.7 |  |  |  | 48.7 | 69.0 | 50.3 | 83.9 | 60.3 | 57.1 | 55.5 | top |  |
| 10 | Justice Spaulders (280929) | 54.3 |  |  | 0.6 | 54.8 | 75.4 | 51.2 | 82.7 | 57.5 | 57.6 | 57.4 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 11 | Darkspear Spaulders (272108) | 52.2 |  |  |  | 52.2 | 64.0 | 49.3 | 81.1 | 50.1 | 56.4 | 56.5 | top |  |
| 12 | Stockade Pauldrons (14552) | 51.9 |  |  |  | 51.9 | 66.4 | 50.7 | 80.9 | 60.2 | 52.7 | 51.7 | top, guide |  |
| 13 | Darkspear Mantle (272107) | 53.2 |  |  |  | 53.2 | 64.3 | 50.8 | 80.6 | 51.9 | 57.3 | 57.8 | top |  |
| 14 | Spaulders of the King's Hunt (278410) | 40.7 |  |  |  | 40.7 | 70.4 | 42.8 | 80.4 | 52.2 | 46.3 | 45.8 | top |  |
| 15 | Justice Epaulets (280935) | 51.6 |  |  | 1.0 | 52.6 | 62.8 | 50.1 | 80.3 | 51.8 | 55.8 | 56.6 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 16 | Darkspear Epaulets (272106) | 40.5 |  |  |  | 40.5 | 64.5 | 46.7 | 80.2 | 51.7 | 46.6 | 47.1 | top |  |
| 17 | Defiler's Chain Pauldrons (20158) | 36.6 |  |  | 2.6 | 39.2 | 58.7 | 42.2 | 77.6 | 48.6 | 46.0 | 45.6 | top |  |
| 18 | Patient Terror Pauldrons (278425) | 49.0 |  |  |  | 49.0 | 59.0 | 46.4 | 77.5 | 48.6 | 51.9 | 52.6 | top |  |
| 19 | Spaulders of Valor (16733) | 45.2 |  |  | 1.6 | 46.7 | 62.4 | 47.1 | 77.2 | 52.9 | 50.5 | 49.6 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Mantle of the Greatstag (278212) | 40.2 |  |  |  | 40.2 | 62.3 | 42.8 | 75.4 | 55.1 | 42.1 | 40.6 | top |  |
| 22 | Lightforge Spaulders (16729) | 42.3 |  |  | 2.9 | 45.2 | 64.6 | 43.1 | 73.4 | 48.8 | 48.6 | 48.1 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Ebonsteel Spaulders (12557) | 43.9 |  |  |  | 43.9 | 56.8 | 43.5 | 72.2 | 46.5 | 48.8 | 48.6 | top, guide |  |
| 25 | Soulforge Spaulders (226969) | 37.9 |  |  | 2.7 | 40.6 | 58.4 | 42.4 | 72.0 | 51.2 | 48.6 | 46.7 | top, guide |  |
| 26 | Doomwarden Spaulders (278987) | 33.7 |  |  |  | 33.7 | 61.0 | 38.0 | 71.8 | 54.8 | 40.7 | 37.2 | top |  |
| 27 | Justice Spaulders (273910) | 46.4 |  |  | 0.6 | 47.0 | 64.1 | 43.8 | 70.6 | 49.1 | 49.3 | 49.2 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 28 | Pauldrons of Shattered Summits (278915) | 49.2 |  |  |  | 49.2 | 68.1 | 47.1 | 70.2 | 50.0 | 47.8 | 48.8 | top |  |
| 29 | Justice Epaulets (273914) | 43.7 |  |  | 1.0 | 44.7 | 53.3 | 42.6 | 68.4 | 43.7 | 47.1 | 47.9 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 34 | Bile-etched Spaulders (18384) | 42.3 |  |  |  | 42.3 | 53.1 | 40.7 | 66.1 | 47.7 | 42.0 | 41.2 | guide |  |
| 37 | Warder's Pauldrons (250578) | 41.3 |  |  |  | 41.3 | 53.5 | 40.8 | 64.5 | 49.8 | 40.8 | 39.9 | guide |  |
| 39 | Slamshot Shoulders (13166) | 41.1 |  |  |  | 41.1 | 53.4 | 37.9 | 63.8 | 40.4 | 45.1 | 44.4 | guide |  |
| 48 | Soulforge Epaulets (226979) | 37.2 |  |  | 2.7 | 39.9 | 46.1 | 37.4 | 60.4 | 39.5 | 42.9 | 42.8 | set partner |  |
| 55 | Mantle of Desire (278968) | 41.8 |  |  |  | 41.8 | 46.5 | 41.1 | 58.7 | 50.4 | 43.5 | 45.0 | top |  |
| 64 | Beaststalker's Mantle (16679) | 29.2 |  |  | 0.7 | 29.9 | 42.7 | 30.9 | 56.2 | 34.5 | 35.0 | 34.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Shadowcraft Spaulders (16708) | 22.9 |  |  | 0.7 | 23.6 | 43.1 | 28.6 | 51.6 | 33.9 | 29.1 | 28.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Blessed Plate Pauldrons (250586) | 31.4 |  |  | 4.5 | 35.9 | 41.0 | 34.5 | 48.2 | 35.8 | 38.0 | 38.1 | set partner |  |
| 99 | Imperial Plate Shoulders (12428) | 29.0 |  |  | 3.2 | 32.2 | 37.5 | 30.2 | 46.3 | 30.8 | 34.6 | 34.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 108 | Pauldrons of Elements (16669) | 23.7 |  |  | 2.9 | 26.6 | 32.3 | 24.8 | 44.1 | 27.9 | 29.9 | 29.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Stormshroud Shoulders (15058) | 25.5 |  |  | 1.9 | 27.4 | 38.2 | 28.7 | 42.4 | 33.5 | 26.2 | 26.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 146 | Dreadmist Mantle (16701) | 16.9 |  |  | 2.7 | 19.6 | 24.8 | 18.5 | 32.9 | 21.5 | 21.9 | 22.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Wildheart Spaulders (16718) | 15.6 |  |  | 3.5 | 19.1 | 23.1 | 17.9 | 31.6 | 20.6 | 20.6 | 20.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Defias Enforcer's Shoulderpads (276741) | 18.3 |  |  |  | 18.3 | 23.1 | 17.4 | 29.0 | 17.8 | 19.9 | 20.1 | unvalued: set not in the sim |  |
| 181 | Magister's Mantle (16689) | 11.1 |  |  | 2.7 | 13.8 | 17.0 | 12.9 | 24.4 | 16.0 | 14.6 | 14.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 202 | Devout Mantle (16695) | 8.1 |  |  | 2.7 | 10.8 | 13.2 | 10.0 | 19.9 | 12.6 | 11.3 | 11.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 233 | Twilight Cultist Mantle (20406) | 3.1 |  |  |  | 3.1 | 3.3 | 2.9 | 4.2 | 2.8 | 3.2 | 3.2 | unvalued: set not in the sim |  |

## back (29 of 1461 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 22.8 |  |  |  | 22.8 | 51.1 | 26.1 | 50.1 | 34.4 | 26.9 | 26.4 | top |  |
| 2 | Cloak of the Verdant Conclave (278446) | 15.8 |  |  |  | 15.8 | 41.8 | 22.8 | 46.9 | 39.8 | 23.3 | 19.7 | top |  |
| 3 | Shifting Cloak (18511) | 22.1 |  |  |  | 22.1 | 41.0 | 28.0 | 46.0 | 36.5 | 24.2 | 23.9 | top, current |  |
| 4 | Regent's Veil (278550) | 25.3 |  |  |  | 25.3 | 44.4 | 23.7 | 44.8 | 31.4 | 26.6 | 25.6 | top |  |
| 5 | Cloak of the Unerring (278412) | 21.2 |  |  |  | 21.2 | 41.0 | 21.5 | 39.3 | 27.1 | 23.5 | 23.0 | top |  |
| 6 | Astral Veil (278539) | 22.5 |  |  |  | 22.5 | 38.8 | 21.1 | 36.3 | 27.6 | 23.6 | 23.7 | top |  |
| 7 | Shroud of Bygone Thrones (278514) | 17.3 |  |  |  | 17.3 | 29.2 | 19.2 | 38.0 | 23.4 | 20.9 | 20.7 | top |  |
| 8 | Phantom Commander Cloak (278259) | 14.0 |  |  |  | 14.0 | 29.6 | 20.2 | 35.8 | 24.5 | 18.1 | 18.1 | top |  |
| 9 | Shadow Prowler's Cloak (22269) | 14.9 |  |  |  | 14.9 | 28.0 | 18.7 | 35.1 | 22.2 | 19.3 | 19.0 | top |  |
| 10 | Stoneskin Gargoyle Cape (13397) | 18.1 |  |  |  | 18.1 | 27.9 | 19.1 | 35.1 | 21.9 | 21.6 | 21.4 | top |  |
| 11 | Eskhandar's Pelt (18204) | 19.2 |  |  |  | 19.2 | 34.4 | 18.3 | 31.8 | 21.5 | 19.1 | 19.6 | top |  |
| 12 | Decayer's Drape (278270) | 19.1 |  |  |  | 19.1 | 33.9 | 18.8 | 29.9 | 25.7 | 22.0 | 22.0 | top |  |
| 13 | Stalwart Cloak (272415) | 19.2 |  |  |  | 19.2 | 33.7 | 17.2 | 32.9 | 21.8 | 20.8 | 20.6 | top, guide |  |
| 14 | Redoubt Cloak (18495) | 18.2 |  |  |  | 18.2 | 26.7 | 18.1 | 32.9 | 24.4 | 18.2 | 17.2 | top, guide |  |
| 15 | Predator's Shroud (287044) | 15.5 |  |  |  | 15.5 | 25.2 | 17.0 | 32.1 | 19.5 | 19.3 | 19.0 | top |  |
| 16 | The Emperor's New Cape (11930) | 15.3 |  |  |  | 15.3 | 24.7 | 16.4 | 32.1 | 18.8 | 19.3 | 18.9 | top |  |
| 17 | Drape of the Black March (278917) | 18.8 |  |  |  | 18.8 | 24.9 | 19.0 | 30.1 | 19.7 | 18.4 | 19.9 | top |  |
| 18 | Sapphiron Drape (17078) | 18.9 |  |  |  | 18.9 | 24.5 | 18.3 | 30.0 | 21.2 | 19.9 | 20.8 | top |  |
| 19 | Drape of the Black Thorn (278215) | 17.8 |  |  |  | 17.8 | 23.5 | 17.4 | 29.0 | 17.6 | 18.9 | 19.4 | top |  |
| 20 | Fel Cape (279269) | 16.7 |  |  |  | 16.7 | 22.8 | 16.2 | 29.0 | 16.5 | 18.2 | 18.7 | top, guide |  |
| 21 | Bloodmoon Cloak (12967) | 15.6 |  |  |  | 15.6 | 22.0 | 14.6 | 28.3 | 18.2 | 17.3 | 16.7 | top, guide |  |
| 22 | Blisterbane Wrap (12552) | 11.5 |  |  |  | 11.5 | 23.7 | 16.1 | 28.2 | 19.5 | 15.2 | 15.3 | top |  |
| 26 | Howler's Furs (272414) | 14.1 |  |  |  | 14.1 | 26.9 | 12.8 | 23.0 | 16.5 | 14.8 | 14.4 | top |  |
| 27 | Arcanoweave Cloak (272411) | 14.4 |  |  |  | 14.4 | 26.9 | 13.7 | 21.7 | 18.9 | 14.0 | 14.3 | top, guide |  |
| 33 | Cloak of the Tidemistress (276737) | 14.8 |  |  |  | 14.8 | 23.7 | 13.4 | 25.6 | 16.1 | 16.6 | 16.4 | guide |  |
| 35 | Chromatic Cloak (18509) | 14.9 |  |  |  | 14.9 | 22.7 | 16.2 | 25.3 | 17.4 | 16.4 | 17.5 | top |  |
| 48 | Cloak of Warding (18413) | 15.5 |  |  |  | 15.5 | 19.8 | 15.4 | 23.9 | 20.3 | 13.6 | 13.8 | top |  |
| 57 | Regal Direhorn Drape (280045) | 15.6 |  |  |  | 15.6 | 19.8 | 15.1 | 23.1 | 16.5 | 17.5 | 17.5 | top, guide |  |
| 59 | Cloak of Wild Majesty (280205) | 12.4 |  |  |  | 12.4 | 14.7 | 13.0 | 22.8 | 22.2 | 15.1 | 16.3 | top |  |

## chest (46 of 3261 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Chestguard (280941) | 89.9 |  |  | 10.8 | 100.8 | 121.0 | 91.8 | 150.6 | 106.7 | 91.7 | 90.6 | top, current: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Warden's Resolve (278979) | 93.3 |  |  |  | 93.3 | 115.3 | 90.4 | 141.0 | 99.1 | 100.4 | 98.7 | top |  |
| 3 | Convergence Plate (278500) | 73.1 |  |  |  | 73.1 | 100.6 | 74.1 | 122.9 | 86.7 | 84.6 | 82.5 | top |  |
| 4 | Justice Breastplate (280928) | 66.1 |  |  | 0.6 | 66.6 | 97.1 | 69.3 | 119.7 | 83.6 | 80.5 | 77.5 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 5 | Soulforge Chestguards (226992) | 63.2 |  |  | 2.7 | 66.0 | 94.3 | 67.7 | 118.7 | 83.5 | 76.6 | 73.8 | top, guide |  |
| 6 | Breastplate of the Chromatic Flight (12895) | 70.1 |  |  |  | 70.1 | 95.9 | 71.0 | 118.2 | 80.6 | 76.1 | 74.9 | top, guide |  |
| 7 | Ironoak Breastplate (278207) | 73.7 |  |  |  | 73.7 | 93.9 | 70.5 | 117.9 | 80.9 | 77.2 | 75.3 | top |  |
| 8 | Cuirass of the Broken Oath (278275) | 55.7 |  |  |  | 55.7 | 84.0 | 60.8 | 108.8 | 67.7 | 62.7 | 63.6 | top |  |
| 9 | Warplate of Burden (278452) | 65.8 |  |  |  | 65.8 | 89.2 | 69.5 | 106.2 | 73.5 | 69.6 | 70.3 | top |  |
| 10 | Justice Tunic (280934) | 67.3 |  |  | 1.0 | 68.3 | 81.0 | 64.7 | 105.5 | 67.4 | 72.5 | 73.4 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 11 | Dynastic Breastplate (279486) | 69.5 |  |  |  | 69.5 | 96.2 | 65.5 | 105.2 | 70.2 | 71.5 | 72.0 | top |  |
| 12 | Ornate Adamantium Breastplate (15413) | 66.6 |  |  |  | 66.6 | 82.8 | 63.8 | 103.3 | 73.6 | 67.7 | 66.8 | top, guide |  |
| 13 | Warhide Vest (278973) | 49.7 |  |  |  | 49.7 | 76.4 | 54.4 | 101.5 | 63.0 | 58.6 | 58.2 | top |  |
| 14 | Deathbone Chestplate (14624) | 60.3 |  |  | 2.2 | 62.5 | 80.5 | 61.4 | 100.5 | 76.3 | 60.3 | 58.5 | top, guide |  |
| 15 | Enriched Thorium Breastplate (250595) | 63.9 |  |  |  | 63.9 | 79.9 | 61.8 | 98.5 | 70.7 | 66.4 | 65.3 | top, guide |  |
| 16 | Soulforge Breastplate (226973) | 62.5 |  |  | 2.7 | 65.2 | 77.8 | 62.5 | 96.8 | 65.6 | 68.0 | 69.0 | top |  |
| 17 | Enchanted Thorium Breastplate (12618) | 61.4 |  |  |  | 61.4 | 77.4 | 58.8 | 96.5 | 67.2 | 63.6 | 62.1 | top, guide |  |
| 18 | Kromcrush's Chestplate (18503) | 63.1 |  |  |  | 63.1 | 78.3 | 60.7 | 96.2 | 70.2 | 63.1 | 62.3 | top |  |
| 19 | Aerieguard Breastplate (278296) | 60.7 |  |  |  | 60.7 | 70.9 | 56.6 | 95.6 | 61.4 | 65.1 | 65.3 | top |  |
| 20 | Scarletfang Vest (278935) | 36.2 |  |  |  | 36.2 | 95.5 | 49.2 | 94.3 | 70.3 | 48.0 | 45.5 | top |  |
| 21 | Warrior's Embrace (10845) | 59.5 |  |  |  | 59.5 | 82.6 | 62.2 | 95.4 | 77.2 | 57.9 | 56.6 | top |  |
| 22 | Wildfang Chainmail (278544) | 48.1 |  |  |  | 48.1 | 80.2 | 50.8 | 95.4 | 61.3 | 54.7 | 54.2 | top |  |
| 23 | Breastplate of Valor (16730) | 56.4 |  |  | 1.6 | 58.0 | 74.7 | 57.1 | 94.0 | 60.3 | 64.8 | 64.1 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Tunic of the Restless (278449) | 44.5 |  |  |  | 44.5 | 86.7 | 51.5 | 93.4 | 63.3 | 53.7 | 53.2 | top |  |
| 28 | General's Ceremonial Plate (12970) | 58.9 |  |  |  | 58.9 | 69.6 | 54.4 | 91.3 | 56.5 | 65.0 | 64.7 | top |  |
| 29 | Doomseer Breastplate (278956) | 64.0 |  |  |  | 64.0 | 74.5 | 61.5 | 91.3 | 62.4 | 67.0 | 67.9 | top |  |
| 30 | Soulforge Embrace (226984) | 55.3 |  |  | 2.7 | 58.0 | 68.1 | 54.2 | 89.1 | 57.5 | 63.1 | 62.9 | top |  |
| 31 | Breastplate of Bloodthirst (12757) | 43.3 |  |  |  | 43.3 | 80.3 | 48.7 | 88.3 | 59.0 | 51.0 | 50.3 | top |  |
| 34 | Dreambound Husk (278429) | 48.5 |  |  |  | 48.5 | 74.2 | 51.7 | 87.0 | 65.5 | 49.7 | 48.2 | top |  |
| 37 | Lightforge Breastplate (16726) | 52.5 |  |  | 2.9 | 55.4 | 65.8 | 51.8 | 86.0 | 54.1 | 59.1 | 59.1 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Energized Chestplate (18312) | 53.9 |  |  |  | 53.9 | 64.3 | 50.7 | 81.6 | 53.9 | 58.3 | 58.2 | guide |  |
| 49 | Beaststalker's Tunic (16674) | 40.5 |  |  | 0.7 | 41.2 | 61.8 | 44.5 | 79.9 | 50.6 | 47.9 | 47.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Shadowcraft Tunic (16721) | 32.5 |  |  | 0.7 | 33.2 | 62.9 | 38.4 | 70.1 | 46.7 | 39.8 | 39.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Imperial Plate Chest (12422) | 43.8 |  |  | 3.2 | 47.0 | 55.1 | 44.0 | 68.4 | 45.0 | 50.6 | 50.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 81 | Blessed Plate Chest (250594) | 45.1 |  |  | 4.5 | 49.6 | 57.0 | 47.4 | 67.1 | 48.8 | 52.0 | 52.0 | set partner |  |
| 95 | Vest of Elements (16666) | 37.8 |  |  | 2.9 | 40.8 | 48.5 | 39.1 | 62.0 | 43.9 | 44.4 | 44.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Defias Enforcer's Chest (287020) | 27.6 |  |  |  | 27.6 | 46.9 | 32.5 | 57.2 | 37.6 | 33.3 | 33.0 | unvalued: set not in the sim |  |
| 177 | Dragonscale Breastplate (8367) | 26.0 |  |  |  | 26.0 | 34.0 | 25.3 | 40.0 | 27.7 | 30.1 | 30.4 | unvalued: unmodelled use |  |
| 179 | The Postmaster's Tunic (13388) | 20.7 |  |  | 3.5 | 24.3 | 30.3 | 23.2 | 39.2 | 27.1 | 26.4 | 26.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 181 | Wildheart Vest (16706) | 19.2 |  |  | 3.5 | 22.8 | 27.8 | 21.1 | 38.8 | 24.0 | 25.0 | 25.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Stormshroud Armor (15056) | 25.1 |  |  | 1.9 | 27.1 | 36.9 | 29.5 | 38.8 | 32.9 | 22.8 | 24.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 190 | Dreadmist Robe (16700) | 17.0 |  |  | 2.7 | 19.8 | 26.1 | 18.3 | 38.5 | 22.7 | 23.9 | 23.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 201 | Cadaverous Armor (14637) | 23.4 |  |  | 2.2 | 25.5 | 31.8 | 25.3 | 36.2 | 28.1 | 26.2 | 25.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 211 | Devout Robe (16690) | 16.1 |  |  | 2.7 | 18.8 | 23.9 | 17.4 | 34.3 | 21.0 | 20.8 | 20.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Magister's Robes (16688) | 16.1 |  |  | 2.7 | 18.8 | 23.5 | 17.6 | 33.3 | 21.7 | 20.1 | 20.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 299 | Twilight Cultist Robe (20407) | 4.1 |  |  |  | 4.1 | 4.4 | 3.8 | 5.6 | 3.7 | 4.2 | 4.2 | unvalued: set not in the sim |  |

## wrist (44 of 1972 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 47.5 |  |  |  | 47.5 | 67.9 | 45.7 | 72.4 | 54.7 | 49.0 | 48.5 | top, current |  |
| 2 | Kindred Bands (278499) | 31.7 |  |  |  | 31.7 | 58.9 | 34.5 | 65.8 | 43.1 | 36.6 | 36.2 | top |  |
| 3 | Vambraces of Bound Spirit (278445) | 40.7 |  |  |  | 40.7 | 53.7 | 40.0 | 65.1 | 48.6 | 41.5 | 40.7 | top |  |
| 4 | Bracers of Borrowed Power (280211) | 39.3 |  |  |  | 39.3 | 52.6 | 39.9 | 64.7 | 44.2 | 43.3 | 43.3 | top |  |
| 5 | Nightwarden Bindings (278977) | 26.6 |  |  |  | 26.6 | 57.8 | 29.8 | 56.3 | 38.9 | 30.8 | 30.2 | top |  |
| 6 | Armplates of Dominion (278685) | 28.9 |  |  |  | 28.9 | 47.1 | 31.7 | 55.4 | 39.9 | 36.7 | 34.4 | top |  |
| 7 | Soulforge Wristguards (226985) | 30.9 |  |  | 2.7 | 33.6 | 41.5 | 32.0 | 53.0 | 36.3 | 35.7 | 35.2 | top, guide |  |
| 8 | Bearclaw Bracers (278322) | 34.2 |  |  |  | 34.2 | 42.4 | 32.7 | 52.3 | 33.1 | 35.9 | 36.4 | top |  |
| 9 | Vigorsteel Vambraces (13951) | 29.5 |  |  |  | 29.5 | 42.6 | 29.2 | 51.8 | 32.3 | 33.9 | 33.3 | top, guide |  |
| 10 | Berserker Bracers (19578) | 31.1 |  |  |  | 31.1 | 42.2 | 31.5 | 51.6 | 33.9 | 34.7 | 34.3 | top |  |
| 11 | Astral Bindings (278300) | 22.1 |  |  |  | 22.1 | 41.7 | 25.4 | 49.2 | 37.3 | 27.6 | 25.0 | top |  |
| 12 | Scarlet Forgemaster's Bindings (284091) | 26.8 |  |  |  | 26.8 | 38.0 | 28.2 | 48.6 | 30.8 | 31.2 | 30.8 | top |  |
| 13 | Stillwind's Bindings (278502) | 23.1 |  |  |  | 23.1 | 46.7 | 25.6 | 48.1 | 32.3 | 27.1 | 26.6 | top |  |
| 14 | Warder's Wristguards (250583) | 29.7 |  |  |  | 29.7 | 39.3 | 29.5 | 47.1 | 36.7 | 29.2 | 28.5 | top, guide |  |
| 15 | Dawnbloom Bracers (278545) | 27.9 |  |  |  | 27.9 | 33.3 | 25.8 | 45.9 | 28.4 | 30.4 | 30.4 | top |  |
| 16 | Bracers of Valor (16735) | 26.8 |  |  | 1.6 | 28.4 | 36.9 | 27.8 | 45.9 | 30.7 | 30.9 | 30.4 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Bracers of Royal Authority (278549) | 30.8 |  |  |  | 30.8 | 42.0 | 28.7 | 45.8 | 31.2 | 32.5 | 32.1 | top |  |
| 18 | Sentinel's Wristguards (250582) | 27.9 |  |  |  | 27.9 | 37.3 | 27.5 | 45.2 | 34.4 | 27.2 | 26.3 | top |  |
| 19 | Soulforge Bracers (226970) | 27.6 |  |  | 2.7 | 30.3 | 35.9 | 28.7 | 44.9 | 30.8 | 32.4 | 32.4 | top, guide |  |
| 20 | Vambraces of Echoing Stone (279494) | 30.7 |  |  |  | 30.7 | 37.8 | 30.4 | 44.8 | 32.4 | 31.4 | 32.7 | top |  |
| 22 | Berserker Bracers (19580) | 26.5 |  |  |  | 26.5 | 36.1 | 27.0 | 44.0 | 29.0 | 29.5 | 29.2 | top |  |
| 23 | Lightforge Bracers (16722) | 23.8 |  |  | 2.9 | 26.7 | 34.4 | 26.4 | 44.0 | 28.6 | 29.5 | 29.2 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Destructive Bindings (278948) | 21.8 |  |  |  | 21.8 | 42.6 | 24.6 | 43.9 | 38.7 | 25.8 | 26.5 | top |  |
| 27 | Deepwell Armguards (278657) | 26.8 |  |  |  | 26.8 | 30.3 | 26.3 | 43.3 | 35.2 | 30.4 | 31.5 | top |  |
| 28 | Fel Hardened Bracers (18754) | 27.5 |  |  |  | 27.5 | 34.6 | 26.2 | 42.6 | 29.3 | 28.7 | 28.2 | top |  |
| 29 | Black Steel Bindings (22205) | 24.9 |  |  |  | 24.9 | 34.0 | 25.3 | 42.3 | 27.3 | 28.1 | 27.8 | guide |  |
| 31 | Gargantuan Wristguards (280010) | 27.0 |  |  |  | 27.0 | 39.4 | 24.8 | 41.6 | 27.8 | 28.8 | 28.4 | top, guide |  |
| 34 | Iron-Wrought Cuffs (287023) | 25.5 |  |  |  | 25.5 | 33.8 | 25.3 | 41.3 | 31.9 | 24.5 | 23.7 | top, guide |  |
| 35 | Beaststalker's Bindings (16681) | 19.3 |  |  | 0.7 | 20.0 | 32.6 | 23.2 | 40.8 | 26.4 | 24.3 | 24.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Spike Crested Bracers (280061) | 26.2 |  |  |  | 26.2 | 39.3 | 24.0 | 40.3 | 27.3 | 27.8 | 27.4 | top, guide |  |
| 43 | Soulforge Bindings (226977) | 23.2 |  |  | 2.7 | 25.9 | 30.0 | 24.4 | 38.9 | 25.9 | 27.8 | 27.8 | set partner |  |
| 46 | Battleborn Armbraces (12936) | 24.5 |  |  |  | 24.5 | 38.1 | 23.4 | 36.5 | 25.9 | 23.4 | 24.1 | top |  |
| 48 | Stormroot Bindings (278213) | 25.7 |  |  |  | 25.7 | 31.5 | 24.8 | 38.0 | 27.2 | 28.2 | 28.5 | top |  |
| 65 | Blackmist Armguards (12966) | 18.5 |  |  |  | 18.5 | 34.4 | 17.6 | 31.7 | 22.1 | 20.6 | 20.4 | guide |  |
| 67 | Shadowcraft Bracers (16710) | 14.7 |  |  | 0.7 | 15.4 | 27.4 | 18.8 | 34.1 | 22.1 | 19.3 | 19.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Blessed Plate Bracers (250590) | 20.1 |  |  | 4.5 | 24.6 | 28.4 | 23.5 | 33.2 | 24.2 | 25.9 | 25.8 | guide |  |
| 77 | Bracers of Unending Watch (278978) | 19.6 |  |  |  | 19.6 | 21.9 | 20.0 | 33.2 | 31.1 | 23.1 | 24.5 | top |  |
| 78 | Gordok Bracers of Power (18533) | 22.8 |  |  |  | 22.8 | 27.2 | 21.4 | 33.1 | 22.0 | 24.3 | 24.1 | guide |  |
| 94 | Imperial Plate Bracers (12425) | 18.4 |  |  | 3.2 | 21.6 | 25.3 | 20.4 | 30.9 | 20.9 | 23.2 | 23.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 105 | Bindings of Elements (16671) | 15.8 |  |  | 2.9 | 18.7 | 24.9 | 17.5 | 28.9 | 19.9 | 19.9 | 19.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Dreadmist Bracers (16703) | 10.2 |  |  | 2.7 | 13.0 | 16.4 | 12.2 | 22.2 | 14.1 | 14.5 | 14.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Devout Bracers (16697) | 7.9 |  |  | 2.7 | 10.7 | 13.3 | 10.1 | 17.5 | 11.5 | 11.8 | 11.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Magister's Bindings (16683) | 5.8 |  |  | 2.7 | 8.5 | 10.8 | 8.0 | 16.3 | 10.5 | 10.1 | 10.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Wildheart Bracers (16714) | 6.6 |  |  | 3.5 | 10.1 | 11.6 | 9.6 | 15.7 | 11.4 | 9.9 | 10.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (46 of 2334 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Handguards (280938) | 54.4 |  |  | 10.8 | 65.2 | 78.9 | 63.3 | 96.1 | 71.6 | 67.8 | 67.4 | top, current: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Suffocating Gauntlets (278418) | 60.8 |  |  |  | 60.8 | 76.5 | 53.8 | 94.0 | 64.9 | 51.1 | 49.6 | top |  |
| 3 | Justice Handguards (273917) | 47.2 |  |  | 10.8 | 58.0 | 69.8 | 56.3 | 84.9 | 63.3 | 60.4 | 60.1 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 4 | Huntmaster's Gauntlets (278277) | 45.0 |  |  |  | 45.0 | 66.9 | 47.1 | 81.1 | 57.6 | 54.1 | 52.1 | top |  |
| 5 | Justice Gauntlets (280925) | 51.5 |  |  | 0.6 | 52.1 | 73.0 | 48.6 | 79.6 | 55.3 | 55.2 | 55.0 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 6 | Heavy Thorium Gauntlets (279264) | 48.9 |  |  |  | 48.9 | 64.1 | 48.1 | 76.4 | 58.5 | 47.5 | 46.2 | top, guide |  |
| 7 | Talons of the Iron Raven (279503) | 27.7 |  |  |  | 27.7 | 66.5 | 38.7 | 75.6 | 60.5 | 39.4 | 34.9 | top |  |
| 8 | Soulforge Handguards (226990) | 45.5 |  |  | 2.7 | 48.2 | 61.8 | 47.8 | 75.3 | 58.7 | 48.3 | 48.0 | top, guide |  |
| 9 | Great-Horn Gauntlets (278537) | 49.4 |  |  |  | 49.4 | 70.5 | 46.6 | 74.9 | 50.6 | 50.7 | 50.9 | top |  |
| 10 | Raider Gauntlets (272095) | 43.8 |  |  |  | 43.8 | 59.1 | 44.3 | 72.3 | 47.6 | 48.7 | 48.2 | top |  |
| 11 | Mourning Handguards (279257) | 34.2 |  |  |  | 34.2 | 54.1 | 37.8 | 71.7 | 44.0 | 41.1 | 40.7 | top |  |
| 12 | Felclaw Gauntlets (278655) | 34.3 |  |  |  | 34.3 | 54.2 | 38.2 | 71.6 | 44.5 | 40.9 | 40.6 | top |  |
| 13 | Stronghold Gauntlets (12639) | 45.2 |  |  |  | 45.2 | 57.7 | 44.6 | 70.9 | 50.3 | 46.1 | 46.6 | top, guide |  |
| 14 | Warder's Gloves (250553) | 44.2 |  |  |  | 44.2 | 57.9 | 43.8 | 69.6 | 53.8 | 43.8 | 42.8 | top, guide |  |
| 15 | Venomclasp Gauntlets (278938) | 46.1 |  |  |  | 46.1 | 55.6 | 44.2 | 69.3 | 45.0 | 49.2 | 49.8 | top |  |
| 16 | Chillhowl's Dominion (279493) | 46.0 |  |  |  | 46.0 | 57.2 | 44.2 | 69.0 | 49.8 | 46.5 | 45.7 | top |  |
| 17 | Mooncrusher Handguards (278924) | 33.1 |  |  |  | 33.1 | 58.4 | 36.9 | 68.8 | 52.4 | 39.5 | 36.5 | top |  |
| 18 | Justice Gauntlets (273909) | 44.3 |  |  | 0.6 | 44.9 | 62.4 | 42.0 | 68.5 | 47.6 | 47.6 | 47.5 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 19 | Deathbone Gauntlets (14622) | 39.5 |  |  | 2.2 | 41.7 | 53.7 | 40.6 | 68.2 | 50.1 | 41.1 | 40.1 | top, guide |  |
| 20 | Justice Gloves (280931) | 41.5 |  |  | 1.0 | 42.5 | 50.4 | 39.5 | 68.1 | 43.0 | 46.3 | 46.3 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 21 | Gloves of Bitter Service (278464) | 34.1 |  |  |  | 34.1 | 67.1 | 36.7 | 66.9 | 54.7 | 36.4 | 33.6 | top |  |
| 22 | Sentinel's Gloves (250552) | 41.3 |  |  |  | 41.3 | 54.8 | 40.6 | 66.5 | 50.1 | 40.6 | 39.3 | top, guide |  |
| 25 | Force Imbued Gauntlets (18383) | 40.0 | 1.8 |  |  | 41.8 | 51.8 | 40.3 | 64.7 | 46.8 | 42.4 | 41.7 | top, guide |  |
| 26 | Stonegrip Gauntlets (13072) | 40.8 |  |  |  | 40.8 | 53.2 | 39.9 | 64.7 | 48.5 | 40.2 | 39.0 | top, guide |  |
| 27 | Legionmaster's Handgrips (278988) | 42.6 |  |  |  | 42.6 | 63.9 | 41.7 | 63.8 | 48.7 | 45.1 | 46.0 | top |  |
| 29 | Thunderwake Handguards (278510) | 40.0 |  |  |  | 40.0 | 62.3 | 37.3 | 63.5 | 45.1 | 42.7 | 42.6 | top |  |
| 32 | Octofinger Gauntlets (280086) | 39.9 |  |  |  | 39.9 | 59.2 | 39.0 | 62.3 | 47.1 | 40.6 | 39.9 | top |  |
| 33 | Raider Gauntlets (272096) | 37.2 |  |  |  | 37.2 | 50.5 | 37.8 | 61.6 | 40.7 | 41.3 | 40.9 | top |  |
| 36 | Gauntlets of Lunar Resolve (278310) | 39.3 |  |  |  | 39.3 | 46.7 | 36.8 | 60.8 | 39.3 | 42.9 | 42.8 | top |  |
| 39 | Soulforge Gauntlets (226975) | 37.4 |  |  | 2.7 | 40.2 | 48.1 | 38.7 | 59.5 | 40.3 | 41.2 | 42.2 | top, guide |  |
| 40 | Justice Gloves (273913) | 35.6 |  |  | 1.0 | 36.7 | 43.5 | 34.1 | 58.9 | 37.1 | 39.9 | 40.0 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 43 | Voone's Vice Grips (13963) | 31.6 |  |  |  | 31.6 | 57.9 | 31.4 | 57.6 | 38.8 | 35.2 | 34.5 | top |  |
| 45 | Gauntlets of Valor (16737) | 35.2 |  |  | 1.6 | 36.8 | 47.0 | 36.2 | 56.6 | 40.6 | 38.0 | 37.4 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Soulforge Fists (226982) | 30.4 |  |  | 2.7 | 33.1 | 38.4 | 31.2 | 49.8 | 33.1 | 35.6 | 35.6 | set partner |  |
| 71 | Beaststalker's Gloves (16676) | 24.0 |  |  | 0.7 | 24.7 | 37.7 | 27.0 | 49.8 | 31.1 | 29.1 | 28.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Blessed Plate Gauntlet (250588) | 29.2 |  |  | 4.5 | 33.6 | 39.3 | 31.9 | 47.8 | 33.1 | 36.5 | 36.3 | set partner |  |
| 87 | Lightforge Gauntlets (16724) | 28.7 |  |  | 2.9 | 31.6 | 36.9 | 29.6 | 46.2 | 30.7 | 33.6 | 33.3 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Imperial Plate Gauntlets (250589) | 27.4 |  |  | 3.2 | 30.6 | 36.0 | 28.7 | 44.4 | 29.4 | 33.1 | 32.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 117 | Shadowcraft Gloves (16712) | 19.7 |  |  | 0.7 | 20.4 | 33.5 | 23.3 | 41.0 | 26.7 | 24.5 | 24.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Gauntlets of Elements (16672) | 21.0 |  |  | 2.9 | 23.9 | 36.2 | 22.2 | 36.6 | 26.7 | 24.4 | 24.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Dreadmist Wraps (16705) | 15.3 |  |  | 2.7 | 18.1 | 32.4 | 16.2 | 32.1 | 21.1 | 19.5 | 19.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Stormshroud Gloves (21278) | 15.2 |  |  | 1.9 | 17.1 | 29.9 | 16.6 | 25.4 | 19.2 | 15.6 | 16.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 197 | Cadaverous Gloves (14640) | 15.9 |  |  | 2.2 | 18.1 | 21.2 | 17.1 | 25.8 | 17.7 | 19.6 | 19.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 208 | Magister's Gloves (16684) | 10.9 |  |  | 2.7 | 13.7 | 17.1 | 12.9 | 23.1 | 15.2 | 14.9 | 15.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 215 | Devout Gloves (16692) | 9.9 |  |  | 2.7 | 12.7 | 15.8 | 11.9 | 21.0 | 13.7 | 14.0 | 14.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 230 | Wildheart Gloves (16717) | 7.6 |  |  | 3.5 | 11.1 | 12.4 | 10.6 | 15.8 | 11.7 | 11.2 | 11.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (46 of 2168 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Fallen World Girdle (278926) | 64.7 |  |  |  | 64.7 | 81.2 | 63.5 | 98.7 | 71.5 | 69.7 | 68.5 | top, current |  |
| 2 | Primeval Beast Girdle (278393) | 58.2 |  |  |  | 58.2 | 73.5 | 57.2 | 88.0 | 67.8 | 59.5 | 59.4 | top |  |
| 3 | Cord of Ancient Burden (278497) | 40.7 |  |  |  | 40.7 | 70.8 | 48.1 | 84.7 | 63.5 | 43.5 | 42.1 | top |  |
| 4 | Rootbound Girdle (278240) | 54.1 |  |  |  | 54.1 | 77.4 | 52.1 | 83.4 | 62.4 | 56.0 | 55.3 | top |  |
| 5 | Belt of Fallen Kingdoms (278513) | 50.9 |  |  |  | 50.9 | 68.0 | 50.5 | 81.3 | 62.8 | 50.6 | 49.6 | top |  |
| 6 | Darklash Girdle (278951) | 37.5 |  |  |  | 37.5 | 59.3 | 42.1 | 77.1 | 47.9 | 42.9 | 43.5 | top |  |
| 7 | Shattering Star Girdle (278303) | 46.4 |  |  |  | 46.4 | 62.5 | 43.7 | 72.8 | 46.2 | 49.4 | 49.5 | top |  |
| 8 | Girdle of the Drowned (278424) | 44.7 |  |  |  | 44.7 | 63.5 | 41.7 | 68.9 | 48.2 | 47.0 | 46.9 | top |  |
| 9 | Lover's Guile (278965) | 33.4 |  |  |  | 33.4 | 65.5 | 36.9 | 68.1 | 46.0 | 38.9 | 38.2 | top |  |
| 10 | Belt of Endless Marches (278256) | 30.3 |  |  |  | 30.3 | 51.7 | 36.1 | 67.7 | 43.0 | 36.6 | 36.4 | top |  |
| 11 | Redeemer's Waistcord (272405) | 42.6 |  |  |  | 42.6 | 52.7 | 40.6 | 66.4 | 41.6 | 46.2 | 46.6 | top |  |
| 12 | Soulforge Waistguard (226986) | 39.2 |  |  | 2.7 | 42.0 | 51.4 | 40.0 | 65.8 | 45.2 | 44.6 | 44.3 | top, guide |  |
| 13 | Warder's Waistguard (250573) | 41.9 |  |  |  | 41.9 | 54.7 | 41.6 | 64.8 | 51.1 | 41.5 | 40.7 | top, guide |  |
| 14 | Handcrafted Mastersmith Girdle (13502) | 39.4 |  |  |  | 39.4 | 51.7 | 39.7 | 64.8 | 43.1 | 43.2 | 43.4 | top |  |
| 15 | Deathbone Girdle (14620) | 37.0 |  |  | 2.2 | 39.2 | 50.6 | 38.1 | 64.6 | 46.8 | 39.0 | 38.0 | top, guide |  |
| 16 | Belt of Valor (16736) | 37.1 |  |  | 1.6 | 38.7 | 53.0 | 39.6 | 63.9 | 46.4 | 40.3 | 39.4 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Waistguard of Hidden Splendor (278916) | 41.6 |  |  |  | 41.6 | 50.1 | 40.8 | 62.3 | 41.3 | 41.4 | 43.3 | top |  |
| 18 | Blackmaw Chain Belt (280067) | 32.5 |  |  |  | 32.5 | 53.1 | 37.7 | 61.8 | 46.3 | 35.7 | 35.2 | top |  |
| 19 | Worldbreaker Belt (278989) | 42.8 |  |  |  | 42.8 | 51.6 | 41.1 | 61.5 | 43.3 | 44.1 | 44.7 | top |  |
| 20 | Waistband of Ala'ro (278320) | 37.9 |  |  |  | 37.9 | 56.4 | 35.4 | 61.3 | 42.4 | 40.9 | 40.9 | top |  |
| 21 | Warbelt of the Wildlord (279497) | 38.3 |  |  |  | 38.3 | 55.8 | 35.6 | 60.9 | 41.5 | 40.7 | 40.4 | top |  |
| 22 | Sentinel's Waistguard (250572) | 38.0 |  |  |  | 38.0 | 50.6 | 37.4 | 60.8 | 46.1 | 37.2 | 36.0 | top, guide |  |
| 23 | Soulforge Belt (226971) | 37.2 |  |  | 2.7 | 39.9 | 56.6 | 37.1 | 60.7 | 42.7 | 41.6 | 41.5 | top, guide |  |
| 24 | Moonsplitter Cord (278308) | 26.6 |  |  |  | 26.6 | 55.8 | 32.3 | 59.8 | 40.9 | 29.0 | 29.8 | top |  |
| 25 | Brigam Girdle (13142) | 37.7 |  |  |  | 37.7 | 55.3 | 34.6 | 59.0 | 39.0 | 40.5 | 39.9 | top, guide |  |
| 27 | Waistguard of the Inexorable (278944) | 38.1 |  |  |  | 38.1 | 45.9 | 35.5 | 57.4 | 36.6 | 41.5 | 41.0 | top |  |
| 29 | Frost Giant Belt (279517) | 38.1 |  |  |  | 38.1 | 46.5 | 36.5 | 56.0 | 36.8 | 39.1 | 39.7 | top |  |
| 33 | Officer's Waistguard (250571) | 32.2 |  |  |  | 32.2 | 44.6 | 33.1 | 55.4 | 35.8 | 36.5 | 36.1 | guide |  |
| 35 | Vindicator's Belt (272404) | 38.9 |  |  |  | 38.9 | 46.9 | 37.2 | 54.4 | 39.2 | 41.2 | 41.3 | top, guide |  |
| 36 | Soulforge Cord (226978) | 32.4 |  |  | 2.7 | 35.2 | 41.6 | 33.3 | 54.3 | 35.1 | 37.2 | 37.6 | set partner |  |
| 40 | Defiler's Plate Girdle (20204) | 33.6 |  |  | 2.6 | 36.2 | 43.6 | 34.9 | 52.3 | 35.0 | 37.1 | 37.7 | set partner |  |
| 41 | Lightforge Belt (16723) | 31.2 |  |  | 2.9 | 34.1 | 45.0 | 31.8 | 52.2 | 36.0 | 35.7 | 35.7 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Clutchlord's Support (275626) | 32.2 |  |  |  | 32.2 | 39.5 | 29.8 | 50.9 | 30.9 | 36.4 | 35.8 | guide |  |
| 59 | Justicar's Waistguard (250575) | 33.9 |  |  |  | 33.9 | 40.8 | 32.3 | 48.7 | 34.2 | 36.7 | 36.7 | guide |  |
| 61 | Goregasher Support (275623) | 31.6 |  |  |  | 31.6 | 38.7 | 29.4 | 48.5 | 30.3 | 35.1 | 34.6 | guide |  |
| 91 | Blessed Plate Belt (250592) | 26.7 |  |  | 4.5 | 31.1 | 35.9 | 29.9 | 41.3 | 31.0 | 32.5 | 32.5 | set partner |  |
| 102 | Shadowcraft Belt (16713) | 19.0 |  |  | 0.7 | 19.7 | 32.8 | 22.7 | 40.1 | 26.1 | 23.8 | 23.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Beaststalker's Belt (16680) | 20.2 |  |  | 0.7 | 20.9 | 30.9 | 22.4 | 39.7 | 25.6 | 23.7 | 23.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Imperial Plate Belt (12424) | 24.0 |  |  | 3.2 | 27.2 | 32.1 | 25.5 | 39.4 | 26.2 | 29.3 | 29.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 109 | Defiler's Chain Girdle (20150) | 24.3 |  |  | 2.6 | 26.9 | 32.3 | 26.2 | 39.1 | 26.0 | 27.7 | 28.3 | set partner |  |
| 154 | Cadaverous Belt (14636) | 19.0 |  |  | 2.2 | 21.1 | 27.5 | 21.0 | 31.4 | 24.1 | 22.0 | 21.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 155 | Cord of Elements (16673) | 16.1 |  |  | 2.9 | 19.0 | 22.9 | 17.9 | 31.4 | 20.8 | 20.7 | 20.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Wildheart Belt (16716) | 12.4 |  |  | 3.5 | 16.0 | 19.5 | 14.8 | 27.3 | 17.3 | 17.4 | 17.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Dreadmist Belt (16702) | 12.7 |  |  | 2.7 | 15.4 | 19.5 | 14.7 | 26.1 | 17.7 | 17.4 | 17.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 198 | Magister's Belt (16685) | 9.6 |  |  | 2.7 | 12.4 | 15.5 | 11.7 | 22.5 | 15.0 | 13.6 | 13.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 206 | Devout Belt (16696) | 7.1 |  |  | 2.7 | 9.9 | 12.1 | 9.1 | 18.3 | 11.6 | 10.3 | 10.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (47 of 2633 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Legguards (280940) | 75.5 |  |  | 10.8 | 86.3 | 118.1 | 82.1 | 133.6 | 97.0 | 88.8 | 87.7 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Legguards of the Last Stand (278267) | 81.7 |  |  |  | 81.7 | 102.5 | 76.7 | 127.3 | 90.8 | 79.0 | 77.9 | top |  |
| 3 | Talusguard Legplates (278920) | 85.3 |  |  |  | 85.3 | 105.1 | 80.8 | 126.3 | 90.6 | 84.9 | 83.4 | top |  |
| 4 | Mortal King Legguards (278486) | 64.5 |  |  |  | 64.5 | 101.4 | 71.4 | 122.3 | 83.8 | 77.2 | 75.1 | top |  |
| 5 | Justice Legguards (273916) | 64.1 |  |  | 10.8 | 75.0 | 102.2 | 71.4 | 115.6 | 84.4 | 77.0 | 76.1 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 6 | Soulforge Legguards (226988) | 71.2 |  |  | 2.7 | 74.0 | 91.7 | 71.8 | 114.3 | 82.2 | 78.0 | 77.2 | top, guide |  |
| 7 | Azerothium Legplates (279265) | 63.1 |  |  |  | 63.1 | 86.6 | 64.3 | 108.0 | 69.4 | 71.6 | 70.8 | top, guide |  |
| 8 | Outrider's Chain Leggings (22673) | 53.3 |  |  |  | 53.3 | 94.2 | 60.7 | 106.4 | 70.7 | 60.9 | 61.1 | top |  |
| 9 | Legplates of Predatory Instinct (278411) | 67.8 |  |  |  | 67.8 | 95.6 | 62.9 | 104.7 | 71.7 | 71.4 | 71.0 | top |  |
| 10 | Cloudkeeper Legplates (14554) | 57.6 | 4.4 |  |  | 62.0 | 84.5 | 64.2 | 104.1 | 69.2 | 69.7 | 69.1 | top |  |
| 11 | Legplates of Vigilance (22328) | 62.9 |  |  |  | 62.9 | 91.0 | 60.9 | 102.1 | 76.8 | 61.8 | 59.8 | top, guide |  |
| 12 | Justice Leggings (280927) | 66.2 |  |  | 0.6 | 66.8 | 80.8 | 63.4 | 102.0 | 66.7 | 70.4 | 71.3 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 13 | Outrider's Plate Legguards (22651) | 65.2 |  |  |  | 65.2 | 89.4 | 61.2 | 100.1 | 65.7 | 68.7 | 68.6 | top |  |
| 14 | Prestor's Stride (278553) | 48.7 |  |  |  | 48.7 | 84.0 | 52.4 | 98.0 | 63.6 | 56.5 | 55.9 | top |  |
| 15 | Justice Legplates (280933) | 62.1 |  |  | 1.0 | 63.1 | 75.5 | 59.8 | 97.9 | 62.4 | 67.4 | 68.1 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 16 | Dusksong Dungarees (278294) | 39.9 |  |  |  | 39.9 | 81.0 | 52.6 | 96.4 | 66.4 | 54.3 | 53.1 | top |  |
| 17 | Greatbear Legguards (278958) | 44.1 |  |  |  | 44.1 | 80.2 | 51.4 | 95.2 | 70.5 | 52.6 | 49.3 | top |  |
| 18 | Legplates of Valor (16732) | 58.9 |  |  | 1.6 | 60.5 | 77.7 | 60.8 | 94.5 | 63.6 | 68.2 | 67.7 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Enriched Thorium Leggings (250596) | 60.7 |  |  |  | 60.7 | 76.7 | 58.8 | 94.4 | 67.8 | 63.1 | 62.0 | top, guide |  |
| 20 | Deathbone Legguards (14623) | 54.5 |  |  | 2.2 | 56.7 | 72.8 | 55.0 | 92.9 | 67.4 | 56.3 | 54.9 | top, guide |  |
| 21 | Legplates of the Eternal Guardian (11927) | 62.3 |  |  |  | 62.3 | 76.9 | 56.9 | 92.6 | 73.5 | 46.1 | 45.2 | top, guide |  |
| 23 | Nightsaber Leggings (279488) | 44.2 |  |  |  | 44.2 | 81.2 | 48.9 | 92.4 | 59.0 | 53.5 | 52.5 | top |  |
| 25 | Magically Fortified Legguards (284261) | 58.2 |  |  |  | 58.2 | 72.6 | 55.9 | 89.8 | 62.8 | 61.9 | 61.0 | top, guide |  |
| 26 | Wraithplate Leggings (18690) | 58.3 |  |  |  | 58.3 | 71.6 | 56.2 | 89.5 | 64.7 | 60.4 | 60.6 | top, guide |  |
| 27 | Warmaster Legguards (12935) | 59.4 |  |  |  | 59.4 | 79.4 | 60.7 | 88.6 | 73.3 | 57.8 | 57.2 | top, guide |  |
| 28 | Justice Leggings (273908) | 56.2 |  |  | 0.6 | 56.8 | 69.0 | 53.9 | 87.5 | 56.5 | 59.8 | 60.6 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 30 | Enchanted Thorium Leggings (12619) | 54.8 |  |  |  | 54.8 | 69.4 | 52.7 | 85.1 | 60.2 | 56.3 | 55.0 | guide |  |
| 33 | Justice Legplates (273912) | 53.2 |  |  | 1.0 | 54.3 | 65.1 | 51.5 | 84.2 | 53.7 | 57.7 | 58.5 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 35 | Undertow Legplates (278932) | 60.3 |  |  |  | 60.3 | 71.3 | 59.0 | 83.3 | 61.3 | 59.7 | 61.7 | top |  |
| 41 | Soulforge Legplates (226972) | 50.6 |  |  | 2.7 | 53.4 | 63.1 | 50.1 | 80.8 | 53.7 | 56.9 | 56.9 | set partner |  |
| 42 | Lightforge Legplates (16728) | 45.8 |  |  | 2.9 | 48.7 | 63.5 | 48.5 | 80.5 | 52.9 | 53.6 | 53.3 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Titanic Leggings (22385) | 52.0 |  |  |  | 52.0 | 80.0 | 48.9 | 74.9 | 55.3 | 50.4 | 50.9 | top |  |
| 57 | Soulforge Leggings (226980) | 45.3 |  |  | 2.7 | 48.1 | 55.7 | 45.0 | 73.0 | 47.7 | 51.7 | 51.6 | set partner |  |
| 58 | Blessed Plate Leggings (250591) | 44.8 |  |  | 4.5 | 49.3 | 58.0 | 46.7 | 71.0 | 48.5 | 53.6 | 53.3 | set partner |  |
| 63 | Beaststalker's Pants (16678) | 33.5 |  |  | 0.7 | 34.2 | 55.2 | 39.7 | 70.1 | 45.9 | 40.2 | 40.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Krol'dok Warplate Legplates (287013) | 43.4 |  |  |  | 43.4 | 55.8 | 41.9 | 69.2 | 49.2 | 44.4 | 43.3 | guide: set not in the sim |  |
| 80 | Imperial Plate Leggings (12429) | 41.1 |  |  | 3.2 | 44.2 | 52.3 | 41.4 | 65.0 | 42.5 | 47.9 | 47.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 88 | Shadowcraft Pants (16709) | 27.5 |  |  | 0.7 | 28.2 | 49.0 | 33.8 | 61.4 | 39.2 | 35.1 | 34.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Defias Enforcer's Legguards (276746) | 21.1 |  |  |  | 21.1 | 46.4 | 25.4 | 45.4 | 33.3 | 24.3 | 24.2 | unvalued: set not in the sim |  |
| 149 | Kilt of Elements (16668) | 27.3 |  |  | 2.9 | 30.2 | 35.4 | 29.0 | 45.5 | 32.4 | 32.8 | 33.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Cadaverous Leggings (14638) | 26.2 |  |  | 2.2 | 28.4 | 36.5 | 27.8 | 43.0 | 31.1 | 30.3 | 29.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 177 | Wildheart Kilt (16719) | 22.6 |  |  | 3.5 | 26.1 | 32.6 | 24.6 | 41.3 | 27.6 | 28.3 | 28.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | Magister's Leggings (16687) | 18.8 |  |  | 2.7 | 21.6 | 35.6 | 19.8 | 37.1 | 25.3 | 22.9 | 22.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 198 | Stormshroud Pants (15057) | 23.8 |  |  | 1.9 | 25.7 | 35.5 | 28.2 | 37.0 | 31.7 | 21.5 | 23.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 205 | Dreadmist Leggings (16699) | 18.5 |  |  | 2.7 | 21.2 | 27.0 | 20.1 | 35.2 | 23.1 | 23.7 | 23.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 206 | The Postmaster's Trousers (13389) | 17.4 |  |  | 3.5 | 20.9 | 26.1 | 19.8 | 34.8 | 23.3 | 22.8 | 23.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 219 | Devout Skirt (16694) | 15.0 |  |  | 2.7 | 17.7 | 22.4 | 16.7 | 30.2 | 19.3 | 19.7 | 19.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (50 of 2208 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Sabatons (280939) | 52.2 |  |  | 10.8 | 63.0 | 84.7 | 63.9 | 103.9 | 76.2 | 70.5 | 68.5 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Justice Sabatons (273919) | 46.1 |  |  | 10.8 | 56.9 | 76.2 | 57.8 | 92.9 | 69.0 | 63.2 | 61.4 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Monolith Sabatons (278439) | 56.5 |  |  |  | 56.5 | 83.1 | 55.6 | 88.8 | 68.2 | 56.5 | 55.4 | top, current |  |
| 4 | Dreadbound Sabatons (278974) | 60.2 |  |  |  | 60.2 | 74.1 | 59.1 | 87.0 | 67.4 | 61.9 | 61.7 | top |  |
| 5 | Boots of Emerald Lightning (278444) | 39.3 |  |  |  | 39.3 | 71.0 | 42.3 | 80.5 | 52.8 | 44.6 | 44.2 | top |  |
| 6 | Soulforge Sabatons (226991) | 46.9 |  |  | 2.7 | 49.6 | 61.0 | 46.8 | 79.1 | 52.1 | 53.7 | 53.0 | top, guide |  |
| 7 | Earthshaker Sabatons (278961) | 41.2 |  |  |  | 41.2 | 64.4 | 43.9 | 77.8 | 53.5 | 52.4 | 49.5 | top |  |
| 8 | Rootbreaker Boots (278214) | 46.2 |  |  |  | 46.2 | 63.1 | 47.5 | 77.8 | 50.9 | 52.2 | 51.7 | top |  |
| 9 | Justice Greaves (280926) | 52.1 |  |  | 0.6 | 52.6 | 63.3 | 50.7 | 77.2 | 52.8 | 54.7 | 55.7 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 10 | Justice Treads (280932) | 47.8 |  |  | 1.0 | 48.8 | 60.0 | 47.1 | 76.7 | 49.7 | 52.4 | 53.2 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 11 | Depleted Thorium Sabatons (279263) | 51.2 |  |  |  | 51.2 | 61.8 | 48.7 | 74.5 | 51.3 | 55.8 | 55.7 | top, guide |  |
| 12 | Pulsewalker Boots (278919) | 37.7 |  |  |  | 37.7 | 59.7 | 43.2 | 74.2 | 47.7 | 43.3 | 43.8 | top |  |
| 13 | Broodweaver's Sabatons (279496) | 49.5 |  |  |  | 49.5 | 58.0 | 46.8 | 74.1 | 50.1 | 53.3 | 53.5 | top |  |
| 14 | Stillwater Striders (278930) | 33.3 |  |  |  | 33.3 | 57.1 | 39.7 | 70.9 | 44.8 | 39.6 | 40.0 | top |  |
| 15 | Ribsteel Footguards (13259) | 40.9 |  |  |  | 40.9 | 54.9 | 41.0 | 69.5 | 43.9 | 46.5 | 45.9 | top |  |
| 16 | Defiler's Plate Greaves (20208) | 39.3 |  |  | 2.6 | 41.9 | 55.9 | 42.9 | 68.9 | 45.9 | 46.7 | 46.3 | top |  |
| 17 | Deathbone Sabatons (14621) | 39.9 |  |  | 2.2 | 42.2 | 53.6 | 41.0 | 68.6 | 50.6 | 41.1 | 40.2 | top, guide |  |
| 18 | Ashleaf Treads (278409) | 39.9 |  |  |  | 39.9 | 66.2 | 38.1 | 68.2 | 50.1 | 40.5 | 39.0 | top |  |
| 19 | Boots of Valor (16734) | 40.2 |  |  | 1.6 | 41.8 | 53.9 | 40.9 | 67.7 | 44.4 | 46.0 | 45.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Foreststalker Treads (278480) | 32.8 |  |  |  | 32.8 | 54.0 | 37.6 | 67.5 | 42.0 | 38.7 | 39.0 | top |  |
| 21 | Direclaw Greaves (278459) | 49.0 |  |  |  | 49.0 | 57.8 | 48.0 | 66.8 | 49.9 | 48.8 | 50.2 | top |  |
| 22 | Froststride Sabatons (278316) | 41.8 |  |  |  | 41.8 | 49.2 | 38.8 | 66.7 | 42.2 | 45.1 | 45.2 | top |  |
| 23 | Master Cannoneer Boots (13381) | 43.5 |  |  |  | 43.5 | 52.3 | 38.3 | 66.5 | 41.6 | 41.8 | 41.1 | top, guide |  |
| 25 | Justice Treads (273915) | 40.2 |  |  | 1.0 | 41.2 | 50.9 | 39.9 | 65.2 | 42.0 | 44.1 | 44.9 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 26 | Soulforge Warboots (226974) | 40.5 |  |  | 2.7 | 43.2 | 52.2 | 41.3 | 65.2 | 44.8 | 46.7 | 46.8 | top, guide |  |
| 27 | Warder's Sabatons (250563) | 42.6 |  |  |  | 42.6 | 54.6 | 42.1 | 65.2 | 50.5 | 42.5 | 41.8 | top, guide |  |
| 28 | Justice Greaves (273911) | 43.4 |  |  | 0.6 | 43.9 | 52.8 | 42.3 | 64.9 | 43.9 | 45.2 | 46.1 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 29 | Shalehusk Boots (11787) | 43.3 |  |  |  | 43.3 | 56.1 | 43.7 | 64.2 | 51.8 | 42.4 | 42.3 | top |  |
| 32 | Fallen Grove Sabatons (278253) | 40.8 |  |  |  | 40.8 | 48.2 | 38.1 | 63.4 | 40.6 | 44.5 | 44.4 | top |  |
| 35 | Grimy Metal Boots (18521) | 43.5 |  |  |  | 43.5 | 54.5 | 42.9 | 62.4 | 48.8 | 42.9 | 42.9 | top |  |
| 36 | Sapphiron's Scale Boots (13070) | 37.2 |  |  |  | 37.2 | 49.6 | 37.4 | 61.9 | 40.0 | 41.7 | 41.3 | guide |  |
| 37 | Defiler's Chain Greaves (20154) | 29.9 |  |  | 2.6 | 32.5 | 47.7 | 34.6 | 61.9 | 39.0 | 38.1 | 37.7 | set partner |  |
| 39 | Sentinel's Sabatons (250562) | 39.0 |  |  |  | 39.0 | 50.7 | 38.1 | 61.4 | 45.9 | 38.5 | 37.4 | top |  |
| 41 | Summitrider Footpads (278274) | 33.7 |  |  |  | 33.7 | 60.5 | 30.8 | 57.7 | 40.4 | 35.7 | 35.4 | top |  |
| 45 | Beaststalker's Boots (16675) | 27.6 |  |  | 0.7 | 28.3 | 45.5 | 32.6 | 57.7 | 37.3 | 33.9 | 33.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Soulforge Treads (226983) | 34.4 |  |  | 2.7 | 37.1 | 43.5 | 35.0 | 57.0 | 37.4 | 40.1 | 40.1 | set partner |  |
| 48 | Lightforge Boots (16725) | 35.2 |  |  | 2.9 | 38.1 | 45.3 | 35.6 | 56.9 | 36.6 | 41.7 | 41.2 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Entrenching Boots (22270) | 35.5 |  |  |  | 35.5 | 43.5 | 33.8 | 54.7 | 38.2 | 36.6 | 36.4 | guide |  |
| 73 | Shadowcraft Boots (16711) | 22.3 |  |  | 0.7 | 23.0 | 42.8 | 27.7 | 50.2 | 33.1 | 28.2 | 27.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Imperial Plate Boots (12426) | 30.1 |  |  | 3.2 | 33.3 | 39.0 | 31.2 | 48.1 | 32.0 | 35.8 | 35.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 108 | Blessed Plate Boots (250587) | 27.5 |  |  | 4.5 | 32.0 | 36.8 | 30.5 | 43.5 | 31.4 | 33.7 | 33.6 | set partner |  |
| 139 | Boots of Elements (16670) | 22.9 |  |  | 2.9 | 25.8 | 34.3 | 27.8 | 39.6 | 30.3 | 28.1 | 28.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Cadaverous Walkers (14641) | 21.8 |  |  | 2.2 | 24.0 | 29.7 | 22.3 | 38.1 | 23.6 | 27.3 | 27.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 173 | Dreadmist Sandals (16704) | 17.2 |  |  | 2.7 | 19.9 | 25.5 | 18.8 | 32.7 | 21.1 | 22.8 | 22.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | The Postmaster's Treads (13391) | 15.8 |  |  | 3.5 | 19.3 | 24.4 | 18.2 | 32.5 | 21.0 | 21.5 | 21.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 197 | Defias Enforcer's Prowlers (287021) | 17.2 |  |  |  | 17.2 | 21.7 | 15.9 | 28.0 | 16.7 | 19.9 | 19.5 | unvalued: set not in the sim |  |
| 198 | Wildheart Boots (16715) | 13.9 |  |  | 3.5 | 17.5 | 21.2 | 16.4 | 27.8 | 18.1 | 19.2 | 19.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 220 | Magister's Boots (16682) | 11.5 |  |  | 2.7 | 14.3 | 17.7 | 13.6 | 23.4 | 15.9 | 15.4 | 15.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 228 | Devout Sandals (16691) | 10.4 |  |  | 2.7 | 13.1 | 16.4 | 12.3 | 22.1 | 14.0 | 14.6 | 14.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 238 | Stormcloth Boots (10039) | 11.8 |  |  |  | 11.8 | 15.2 | 11.2 | 18.5 | 12.3 | 13.6 | 13.5 | unvalued: set not in the sim |  |

## finger (43 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Uncertain Circle (278945) | 15.0 |  |  |  | 15.0 | 41.3 | 23.7 | 50.0 | 34.2 | 25.2 | 23.2 | top |  |
| 2 | Basaltus' Seal (278269) | 31.4 |  |  |  | 31.4 | 42.4 | 31.5 | 49.8 | 36.8 | 35.0 | 34.1 | top, current | yes |
| 3 | Gloomrunner's Ring (278426) | 20.6 |  |  |  | 20.6 | 48.2 | 22.4 | 44.7 | 30.5 | 24.1 | 23.5 | top |  |
| 4 | Warden's Signet of Vigilance (275984) | 17.9 |  |  |  | 17.9 | 39.0 | 22.2 | 46.2 | 36.2 | 23.4 | 20.5 | top, guide | yes |
| 5 | Band of Fallen Ambition (280212) | 17.3 |  |  |  | 17.3 | 44.9 | 20.0 | 36.2 | 28.3 | 18.5 | 18.2 | top |  |
| 6 | Watcher's Signet of Vigilance (275980) | 16.1 |  |  |  | 16.1 | 36.5 | 20.6 | 42.8 | 34.4 | 21.1 | 18.3 | top |  |
| 7 | Nordrassil's Ward (279518) | 24.1 |  |  |  | 24.1 | 35.0 | 23.8 | 42.3 | 31.8 | 23.8 | 23.1 | top, current |  |
| 8 | Purified Loop (278927) | 24.0 |  |  |  | 24.0 | 33.7 | 24.4 | 39.1 | 32.2 | 24.1 | 24.0 | top |  |
| 9 | Tracker's Signet of Vigilance (275975) | 14.0 |  |  |  | 14.0 | 33.1 | 18.4 | 38.8 | 31.3 | 19.0 | 16.3 | top |  |
| 10 | Cutthroat's Signet (272408) | 15.8 |  |  |  | 15.8 | 37.6 | 18.5 | 36.3 | 24.9 | 18.9 | 18.5 | top, guide |  |
| 11 | Ring of Root and Star (278506) | 12.9 |  |  |  | 12.9 | 32.1 | 17.3 | 37.3 | 28.8 | 19.6 | 16.9 | top |  |
| 12 | Signet of Darkhallow (278981) | 18.3 |  |  |  | 18.3 | 35.2 | 17.5 | 31.2 | 25.2 | 20.2 | 20.2 | top |  |
| 13 | Nighthunt Signet (278547) | 18.3 |  |  |  | 18.3 | 29.2 | 20.3 | 34.9 | 24.6 | 21.3 | 21.5 | top |  |
| 14 | Band of the Bound Wyrm (278395) | 17.4 |  |  |  | 17.4 | 34.5 | 16.4 | 27.1 | 22.1 | 18.1 | 18.1 | top |  |
| 15 | Initiate's Signet of Vigilance (275971) | 10.6 |  |  |  | 10.6 | 28.1 | 15.1 | 32.4 | 27.1 | 15.4 | 12.9 | top |  |
| 16 | Myrmidon's Signet (2246) | 15.5 |  |  |  | 15.5 | 25.4 | 16.4 | 31.5 | 19.0 | 19.2 | 18.8 | top |  |
| 17 | Don Julio's Band (19325) | 16.4 |  |  |  | 16.4 | 31.3 | 15.7 | 28.0 | 18.9 | 16.2 | 16.7 | top, guide |  |
| 18 | Drakeclaw Band of Eluding (10795, suffix 1769) | 14.8 |  |  |  | 14.8 | 28.2 | 19.4 | 28.5 | 28.8 | 12.5 | 12.1 | top, guide |  |
| 18 | Drakeclaw Band of the Monkey (10795, suffix 609) | 13.8 |  |  |  | 13.8 | 25.4 | 16.6 | 30.9 | 22.2 | 15.6 | 15.0 | top |  |
| 19 | Warden's Signet of Brilliance (275982) | 20.2 |  |  |  | 20.2 | 27.1 | 20.5 | 30.8 | 21.8 | 21.4 | 22.4 | top, guide |  |
| 20 | Warden's Signet of Ferocity (275981) | 16.4 |  |  |  | 16.4 | 30.8 | 14.8 | 28.1 | 18.9 | 18.0 | 17.5 | top, guide |  |
| 21 | Ring of Last Light (278311) | 16.9 |  |  |  | 16.9 | 30.7 | 16.3 | 28.2 | 19.2 | 16.6 | 17.1 | top |  |
| 22 | Innervating Band (18701) | 12.1 |  |  |  | 12.1 | 24.3 | 15.7 | 30.5 | 19.1 | 16.2 | 15.9 | top |  |
| 23 | Ring of Awareness (272409) | 16.6 |  |  |  | 16.6 | 25.7 | 17.2 | 29.6 | 25.0 | 14.8 | 13.8 | top, guide |  |
| 24 | Watcher's Signet of Ferocity (275976) | 14.8 |  |  |  | 14.8 | 28.7 | 13.3 | 25.4 | 17.3 | 16.1 | 15.7 | top |  |
| 25 | Rune Band of Wizardry (22339) | 14.9 |  |  |  | 14.9 | 28.5 | 13.7 | 23.1 | 18.7 | 15.6 | 15.6 | top, guide |  |
| 26 | Band of the Better Half (284716) | 8.2 |  |  |  | 8.2 | 25.6 | 12.7 | 28.2 | 21.7 | 15.8 | 13.4 | top |  |
| 27 | Band of the Steadfast Hero (22331) | 15.5 |  |  |  | 15.5 | 23.7 | 15.7 | 28.0 | 22.1 | 14.8 | 14.0 | top, guide |  |
| 31 | Ezra's Seal of Authenticity (276396) | 15.5 |  |  |  | 15.5 | 24.0 | 16.1 | 26.5 | 21.8 | 15.1 | 14.5 | top, guide |  |
| 33 | Band of Flesh (13373) | 13.9 |  |  |  | 13.9 | 20.6 | 13.7 | 26.4 | 15.6 | 16.8 | 16.6 | guide |  |
| 36 | Ring of Feral Hunger (279512) | 15.8 |  |  |  | 15.8 | 21.5 | 15.2 | 26.1 | 18.0 | 17.5 | 17.6 | top |  |
| 37 | Venomvessel Ring (280015) | 11.6 |  |  |  | 11.6 | 26.0 | 10.2 | 21.6 | 14.5 | 12.7 | 12.3 | guide |  |
| 39 | Watcher's Signet of Brilliance (275977) | 17.2 |  |  |  | 17.2 | 23.0 | 17.5 | 25.9 | 18.5 | 17.8 | 18.8 | top |  |
| 40 | Ring of Violet Diamonds (278921) | 9.7 |  |  |  | 9.7 | 24.0 | 14.2 | 25.3 | 23.4 | 14.9 | 13.7 | top |  |
| 47 | Don Mauricio's Band of Domination (22433) | 15.4 |  |  |  | 15.4 | 20.9 | 15.7 | 24.0 | 16.3 | 16.0 | 16.9 | guide |  |
| 49 | Naglering (11669) | 13.8 | -0.5 |  |  | 13.3 | 19.3 | 13.1 | 23.9 | 18.0 | 13.0 | 12.6 | guide |  |
| 50 | Ouroboros Ring (260216) | 13.9 |  |  |  | 13.9 | 18.3 | 12.8 | 23.3 | 14.3 | 15.7 | 15.8 | guide |  |
| 51 | Ring of Binding (18813) | 9.8 |  |  |  | 9.8 | 22.1 | 13.1 | 22.7 | 22.7 | 11.3 | 10.5 | top |  |
| 59 | Sawyer Family Seal (276333) | 14.3 |  |  |  | 14.3 | 17.9 | 13.9 | 22.2 | 14.0 | 17.8 | 17.6 | top |  |
| 60 | Blackstone Ring (17713) | 9.9 |  |  |  | 9.9 | 21.9 | 8.8 | 16.7 | 12.4 | 10.2 | 9.9 | guide |  |
| 71 | Blood of the Martyr (17045) | 11.4 |  |  |  | 11.4 | 15.4 | 10.9 | 20.0 | 13.3 | 13.0 | 13.2 | guide |  |
| 88 | The Postmaster's Seal (13392) | 9.3 |  |  | 3.5 | 12.9 | 15.8 | 12.8 | 17.6 | 14.3 | 13.9 | 14.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (69 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 14.8 |  |  |  | 14.8 | 25.9 | 17.2 | 25.6 | 30.4 | 10.1 | 9.8 | top, current |  |
| 2 | Seed of Eternity (278208) | 15.9 |  |  |  | 15.9 | 24.9 | 16.6 | 29.3 | 25.0 | 13.9 | 12.9 | top |  |
| 3 | Frostwolf Insignia Rank 6 (17909) | 14.2 |  |  |  | 14.2 | 25.1 | 18.0 | 20.9 | 27.5 | 9.8 | 9.6 | top, current: unmodelled use |  |
| 4 | The Lion Horn of Stormwind (14557) | 8.0 | 10.9 |  |  | 18.9 | 24.2 | 20.0 | 25.4 | 26.3 | 16.1 | 15.5 | top, guide |  |
| 5 | Defender's Grip Stabilizer (272440) | 13.0 |  |  |  | 13.0 | 21.6 | 14.7 | 23.5 | 24.9 | 8.4 | 7.3 | top, guide |  |
| 6 | Cannonball Runner (13382) | 2.4 | 14.8 |  |  | 17.2 | 22.4 | 16.8 | 19.0 | 18.5 | 16.9 | 16.8 | top |  |
| 7 | Vigilance Charm (18370) | 2.1 | 17.5 |  |  | 19.6 | 20.5 | 19.6 | 20.0 | 19.8 | 19.4 | 19.4 | top |  |
| 8 | Darkmoon Card: Heroism (19287) | 0.0 | 18.0 |  |  | 18.0 | 18.0 | 18.0 | 18.0 | 18.0 | 18.0 | 18.0 | top |  |
| 9 | The Hanging Thread (278939) | 10.6 |  |  |  | 10.6 | 16.3 | 11.8 | 17.8 | 13.2 | 13.3 | 13.6 | top |  |
| 10 | Prism of Duality (278304) | 5.7 | -0.4 |  |  | 5.3 | 17.8 | 4.4 | 9.5 | 8.3 | 4.5 | 4.3 | top |  |
| 11 | Left Tusk of Umbrinoth (278990) | 5.2 |  |  |  | 5.2 | 16.7 | 4.4 | 9.1 | 8.0 | 4.5 | 4.3 | top |  |
| 12 | Smolderweb's Eye (13213) | 5.3 |  |  |  | 5.3 | 16.0 | 4.6 | 9.0 | 7.8 | 4.9 | 4.8 | top, guide |  |
| 13 | Chained Essence of Eranikus (10455) | 0.0 | 15.7 |  |  | 15.7 | 15.7 | 15.7 | 15.7 | 15.7 | 15.7 | 15.7 | top |  |
| 14 | Adaptive Combat Assistant (272437) | -1.4 | 3.5 |  |  | 2.1 | 14.3 | 6.9 | 14.9 | 14.2 | 8.0 | 6.0 | top, guide |  |
| 15 | Smotts' Compass (4130) | 7.1 |  |  |  | 7.1 | 12.6 | 9.0 | 10.5 | 13.8 | 4.9 | 4.8 | top, guide |  |
| 16 | Mark of Tyranny (13966) | 7.1 |  |  |  | 7.1 | 12.6 | 9.0 | 10.5 | 13.8 | 4.9 | 4.8 | top, guide |  |
| 17 | Frostwolf Insignia Rank 3 (17906) | 7.1 |  |  |  | 7.1 | 12.6 | 9.0 | 10.5 | 13.8 | 4.9 | 4.8 | top, unvalued: unmodelled use |  |
| 18 | Frostwolf Insignia Rank 4 (17907) | 7.1 |  |  |  | 7.1 | 12.6 | 9.0 | 10.5 | 13.8 | 4.9 | 4.8 | top, unvalued: unmodelled use |  |
| 19 | Frostwolf Insignia Rank 5 (17908) | 7.1 |  |  |  | 7.1 | 12.6 | 9.0 | 10.5 | 13.8 | 4.9 | 4.8 | top, unvalued: unmodelled use |  |
| 20 | Arena Grand Master (19024) | 7.1 |  |  |  | 7.1 | 12.6 | 9.0 | 10.5 | 13.8 | 4.9 | 4.8 | top, guide: unmodelled use |  |
| 21 | Shen'dralar Relic (277559) | 7.5 |  |  |  | 7.5 | 12.0 | 7.4 | 13.6 | 9.1 | 9.8 | 9.9 | top, guide |  |
| 22 | Defiler's Talisman (20072) | 7.0 |  |  |  | 7.0 | 10.0 | 6.4 | 13.6 | 7.0 | 8.9 | 8.7 | top, unvalued: unmodelled use |  |
| 23 | Relentless Raider's Seal (272060) | 7.1 |  |  |  | 7.1 | 10.9 | 6.8 | 13.3 | 8.0 | 9.2 | 9.2 | top |  |
| 24 | Blackhand's Breadth (13965) | 4.7 | 5.9 |  |  | 10.6 | 12.5 | 11.1 | 13.1 | 10.5 | 9.4 | 10.3 | top |  |
| 25 | Weakness Analyzer (272438) | 7.9 | 3.1 |  |  | 11.0 | 12.8 | 11.4 | 11.9 | 12.6 | 11.2 | 11.7 | top |  |
| 26 | Demon's Blood (10779) | 6.3 |  |  |  | 6.3 | 12.0 | 8.6 | 11.3 | 12.6 | 6.0 | 6.3 | top |  |
| 27 | Darkspear Voodoo Seal (272061) | 5.2 |  |  |  | 5.2 | 9.2 | 5.2 | 12.2 | 6.7 | 7.5 | 7.3 | top |  |
| 28 | Scalding Flamehoof (280074) | 5.1 |  |  |  | 5.1 | 9.3 | 5.9 | 12.1 | 7.4 | 6.3 | 6.3 | top |  |
| 30 | Fingerbreaker Stamp (276743) | 6.0 |  |  |  | 6.0 | 10.0 | 6.8 | 10.8 | 11.5 | 3.9 | 3.4 | top |  |
| 31 | Right Tusk of Umbrinoth (280573) | -1.4 |  |  |  | -1.4 | 10.8 | 3.3 | 11.3 | 10.7 | 4.5 | 2.5 | top |  |
| 32 | Defiler's Talisman (21115) | 5.9 |  |  |  | 5.9 | 8.3 | 5.3 | 11.3 | 5.9 | 7.5 | 7.2 | top, unvalued: unmodelled use |  |
| 33 | Guardian Talisman (1490) | 5.3 |  |  |  | 5.3 | 7.5 | 4.8 | 10.2 | 5.3 | 6.7 | 6.5 | guide |  |
| 34 | Hand of Justice (11815) | 1.0 | 8.2 |  |  | 9.1 | 9.2 | 9.1 | 9.1 | 9.1 | 9.1 | 9.1 | top |  |
| 36 | Force of Will (11810) | 4.0 | 1.1 |  |  | 5.1 | 7.7 | 5.6 | 8.3 | 8.8 | 3.7 | 3.3 | guide |  |
| 37 | Briarwood Reed (12930) | 6.6 |  |  |  | 6.6 | 8.1 | 7.0 | 7.4 | 8.0 | 6.8 | 7.2 | guide |  |
| 38 | Zarla's Snack Pouch (276744) | 6.3 |  |  |  | 6.3 | 8.0 | 6.6 | 7.3 | 7.0 | 7.1 | 7.3 | top |  |
| 40 | Ultra-Flash Shadow Reflector (18639) | 3.0 |  |  |  | 3.0 | 7.2 | 5.5 | 5.4 | 6.6 | 4.6 | 5.3 | unvalued: unmodelled use |  |
| 43 | Everlook Pathcarver (274759) | 2.3 | 4.0 |  |  | 6.3 | 7.1 | 6.2 | 6.9 | 5.8 | 7.2 | 7.2 | top |  |
| 44 | Glimmering Mithril Insignia (10418) | 4.8 |  |  |  | 4.8 | 5.3 | 4.4 | 6.8 | 5.0 | 4.7 | 5.1 | unvalued: unmodelled use |  |
| 47 | Heart of Wyrmthalak (22321) | 0.0 | 4.2 |  |  | 4.2 | 5.0 | 4.2 | 4.2 | 4.9 | 4.2 | 4.3 | guide |  |
| 50 | Darkmoon Card: Maelstrom (19289) | 0.0 | 4.6 |  |  | 4.6 | 4.6 | 4.6 | 4.6 | 4.6 | 4.6 | 4.6 | guide |  |
| 53 | Smoking Heart of the Mountain (11811) | 1.9 |  |  |  | 1.9 | 4.0 | 2.7 | 2.9 | 3.3 | 2.7 | 3.0 | guide |  |
| 72 | Heart of Noxxion (17744) | 1.4 |  |  |  | 1.4 | 1.9 | 1.4 | 1.8 | 1.1 | 1.9 | 1.9 | unvalued: unmodelled use |  |
| 75 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 1.1 | 0.0 | 0.0 | 1.0 | 0.0 | 0.1 | unvalued: unmodelled use |  |
| 80 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | 0.1 | 0.0 | 0.1 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 115 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 118 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (37 of 666 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blade of Necromancy (22332) | 31.7 |  |  |  | 31.7 | 38.8 | 33.4 | 35.4 | 38.2 | 32.7 | 34.4 | top, current |  |
| 2 | Hand of Edward the Odd (2243) | 40.0 |  | -13.5 |  | 26.6 | 35.9 | 28.3 | 34.6 | 35.7 | 27.5 | 29.9 | top, guide |  |
| 3 | Flurry Axe (871) | 0.0 | 21.0 | 4.0 |  | 25.0 | 25.0 | 25.0 | 25.0 | 25.0 | 25.0 | 25.0 | top, guide |  |
| 4 | Dimensional Blade of the Channeler (15219, suffix 990622) | 27.6 |  | -12.3 |  | 15.3 | 22.4 | 16.0 | 22.3 | 20.0 | 17.2 | 18.3 | top, guide |  |
| 5 | Amalgamation Splitter (280207) | 11.7 | 13.9 | -24.6 |  | 0.9 | 12.5 | 4.2 | 18.4 | 7.4 | 4.8 | 4.5 | top |  |
| 6 | Bone Slicing Hatchet (18737) | 8.9 |  | -9.4 |  | -0.5 | 9.4 | 2.8 | 13.9 | 5.6 | 2.6 | 2.4 | top |  |
| 7 | Quel'Serrar (18348) | 7.6 | 29.1 | -32.0 |  | 4.7 | 7.9 | 3.9 | 11.7 | 4.7 | 6.7 | 6.4 | top |  |
| 8 | Hanzo Sword (8190) | 0.0 | 4.1 | 5.1 |  | 9.2 | 9.2 | 9.2 | 9.2 | 9.2 | 9.2 | 9.2 | top |  |
| 9 | Rune Sword of the Channeler (15216, suffix 990606) | 23.0 |  | -20.4 |  | 2.6 | 8.6 | 3.2 | 8.6 | 6.5 | 4.3 | 5.2 | top |  |
| 10 | Swiftstrike Cudgel (11964) | 6.1 |  | -9.8 |  | -3.8 | 7.9 | -3.0 | 3.5 | 0.6 | -3.4 | -3.5 | top |  |
| 11 | Eluvi'tor (284042) | -0.0 |  | 1.6 |  | 1.6 | 1.7 | 1.6 | 1.7 | 1.6 | 1.6 | 1.6 | top |  |
| 12 | The Jaw Breaker (22322) | 5.2 |  | -10.1 |  | -4.9 | -3.0 | -4.4 | -2.3 | -5.0 | -6.1 | -5.2 | top |  |
| 13 | Masterwork Stormhammer (12794) | 0.0 | 7.0 | -9.9 |  | -2.9 | -2.9 | -2.9 | -2.9 | -2.9 | -2.9 | -2.9 | top |  |
| 14 | Eventide Blade (278221) | 47.9 |  | -63.1 |  | -15.2 | -3.7 | -12.4 | -7.6 | -6.4 | -15.1 | -11.8 | top |  |
| 15 | Grave Scepter (15863) | 20.5 |  | -30.6 |  | -10.2 | -5.3 | -9.3 | -5.7 | -5.4 | -9.7 | -8.5 | top, guide |  |
| 16 | Soul Breaker (13408) | 0.0 | 5.1 | -14.3 |  | -9.2 | -9.2 | -9.2 | -9.2 | -9.2 | -9.2 | -9.2 | top |  |
| 17 | Greenhammer (279261) | 15.4 |  | -43.9 |  | -28.5 | -9.7 | -27.7 | -11.2 | -22.2 | -25.8 | -26.3 | top, guide |  |
| 18 | Mirah's Song (15806) | 6.0 |  | -24.3 |  | -18.3 | -11.4 | -15.8 | -9.8 | -13.9 | -16.9 | -16.9 | top |  |
| 19 | Silent Fang (13953) | 0.0 |  | -10.6 |  | -10.6 | -10.6 | -10.6 | -10.6 | -10.6 | -10.6 | -10.6 | top, unvalued: unmodelled chance on hit |  |
| 20 | Riftbite (278665) | 0.0 |  | -11.7 |  | -11.7 | -11.7 | -11.7 | -11.7 | -11.7 | -11.7 | -11.7 | top |  |
| 22 | Felstone Reaver of the Channeler (15239, suffix 990622) | 27.6 |  | -47.1 |  | -19.5 | -12.4 | -18.8 | -12.5 | -14.8 | -17.6 | -16.5 | top |  |
| 23 | Beastbreaker (278222) | 5.6 |  | -24.1 |  | -18.6 | -16.7 | -19.0 | -14.7 | -18.6 | -17.5 | -17.7 | top |  |
| 26 | Linken's Sword of Mastery (11902) | 0.0 | 12.0 | -29.8 |  | -17.9 | -17.9 | -17.9 | -17.9 | -17.9 | -17.9 | -17.9 | top |  |
| 28 | Fist of Stone (17733) | 6.4 |  | -32.5 |  | -26.1 | -23.3 | -26.7 | -20.0 | -26.1 | -24.3 | -24.6 | unvalued: unmodelled chance on hit |  |
| 34 | Iceblade Hacker (13952) | 0.0 | 54.4 | -77.6 |  | -23.1 | -23.1 | -23.1 | -23.1 | -23.1 | -23.1 | -23.1 | guide |  |
| 37 | Mastersmith's Hammer (18048) | 40.5 |  | -85.1 |  | -44.5 | -24.9 | -44.3 | -32.1 | -35.8 | -42.6 | -41.4 | guide |  |
| 41 | Ironwood Blade (279259) | 13.5 |  | -55.8 |  | -42.3 | -28.2 | -43.8 | -32.0 | -39.6 | -41.2 | -41.6 | guide |  |
| 46 | Fist of Stone (17943) | 1.9 |  | -35.6 |  | -33.6 | -33.5 | -33.8 | -32.8 | -33.6 | -33.7 | -33.6 | unvalued: unmodelled chance on hit |  |
| 48 | Hammer of the Fallen Thane (227935) | 32.9 |  | -76.0 |  | -43.1 | -34.3 | -41.8 | -33.7 | -35.6 | -41.3 | -39.6 | guide: unmodelled chance on hit |  |
| 52 | Arbiter's Blade (11784) | 34.6 |  | -88.3 |  | -53.7 | -38.4 | -53.4 | -42.6 | -46.1 | -52.2 | -51.0 | guide |  |
| 61 | Fist of the Damned (10804) | 2.0 |  | -46.5 |  | -44.5 | -43.2 | -44.3 | -42.9 | -42.7 | -45.2 | -45.4 | unvalued: unmodelled chance on hit |  |
| 69 | Jang'thraze the Protector (9380) | 0.0 |  | -48.5 |  | -48.5 | -48.5 | -48.5 | -48.5 | -48.5 | -48.5 | -48.5 | unvalued: unmodelled use, chance on hit |  |
| 70 | Jang'thraze the Protector (11086) | 0.0 |  | -48.5 |  | -48.5 | -48.5 | -48.5 | -48.5 | -48.5 | -48.5 | -48.5 | unvalued: unmodelled use, chance on hit |  |
| 71 | Elderwild Construction Hammer (281586) | 34.9 |  | -94.5 |  | -59.6 | -50.6 | -58.7 | -49.1 | -52.6 | -57.6 | -56.0 | guide |  |
| 131 | Mass of McGowan (13006) | 8.0 |  | -98.3 |  | -90.4 | -87.0 | -91.0 | -84.5 | -90.1 | -89.0 | -89.2 | guide |  |
| 141 | Serenity (12781) | 0.0 |  | -87.7 |  | -87.7 | -87.7 | -87.7 | -87.7 | -87.7 | -87.7 | -87.7 | unvalued: unmodelled chance on hit |  |
| 158 | Demonfork (12621) | 0.0 |  | -99.2 |  | -99.2 | -99.2 | -99.2 | -99.2 | -99.2 | -99.2 | -99.2 | unvalued: unmodelled chance on hit |  |

## offhand (48 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 190.0 |  |  |  | 190.0 | 220.7 | 180.0 | 267.1 | 183.3 | 204.6 | 204.1 | top, top shield, current | yes |
| 2 | Bulwark of Lost Seasons (278216) | 185.7 |  |  |  | 185.7 | 209.6 | 177.3 | 263.1 | 181.3 | 198.4 | 196.7 | top, top shield |  |
| 3 | Barrow Bastion (278992) | 181.3 |  |  |  | 181.3 | 209.1 | 174.9 | 257.4 | 182.2 | 192.2 | 190.6 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 175.8 |  |  |  | 175.8 | 196.7 | 167.5 | 246.9 | 165.5 | 189.7 | 189.8 | top, top shield, guide |  |
| 5 | The Immovable Object (19321) | 171.2 |  |  |  | 171.2 | 190.5 | 163.0 | 239.5 | 160.6 | 188.7 | 187.8 | top, top shield, guide |  |
| 6 | Barrier Shield (18499) | 163.5 |  |  |  | 163.5 | 180.2 | 151.8 | 224.5 | 153.0 | 166.0 | 165.2 | top, top shield, guide |  |
| 7 | Bloodfur Bulwark (280063) | 160.3 |  |  |  | 160.3 | 178.2 | 148.1 | 223.4 | 150.1 | 162.8 | 161.8 | top, top shield, guide |  |
| 8 | Intricately Runed Shield (18696) | 158.8 |  |  |  | 158.8 | 176.2 | 151.6 | 219.9 | 149.5 | 174.5 | 173.8 | top, top shield, guide |  |
| 9 | Draconian Deflector (12602) | 153.2 |  |  |  | 153.2 | 174.6 | 146.9 | 217.2 | 153.2 | 161.8 | 160.3 | top, top shield, guide |  |
| 10 | Masterwork Shield of Blocking (10271, suffix 1678) | 155.0 |  |  |  | 155.0 | 171.6 | 138.6 | 212.8 | 145.0 | 141.5 | 140.6 | top |  |
| 11 | Hyperion Shield of Blocking (10367, suffix 1678) | 155.0 |  |  |  | 155.0 | 171.6 | 138.6 | 212.8 | 145.0 | 141.5 | 140.6 | top, top shield |  |
| 12 | Exalted Shield of Blocking (14982, suffix 1678) | 155.0 |  |  |  | 155.0 | 171.6 | 138.6 | 212.8 | 145.0 | 141.5 | 140.6 | top, top shield |  |
| 13 | Avalanchion's Stony Hide (18673) | 149.8 |  |  |  | 149.8 | 167.0 | 142.2 | 211.0 | 140.4 | 164.7 | 163.8 | top, top shield |  |
| 14 | Darrowshire Strongguard (14002) | 149.9 |  |  |  | 149.9 | 168.2 | 143.0 | 210.8 | 144.6 | 160.9 | 159.8 | top, guide |  |
| 15 | Mercurial Guard of Blocking (10158, suffix 1678) | 152.9 |  |  |  | 152.9 | 169.3 | 136.6 | 209.8 | 143.0 | 139.2 | 138.2 | top |  |
| 16 | Draconian Aegis of the Legion (22336) | 151.1 |  |  |  | 151.1 | 167.2 | 144.0 | 208.0 | 143.1 | 163.5 | 163.2 | top, top shield, guide |  |
| 17 | Sacred Protector (16998) | 145.8 |  |  |  | 145.8 | 162.2 | 137.7 | 207.9 | 137.1 | 158.9 | 158.1 | top, guide |  |
| 18 | Petrified Bark Shield (18352) | 150.9 |  |  |  | 150.9 | 166.0 | 144.2 | 207.0 | 141.0 | 165.6 | 165.1 | top, top shield |  |
| 19 | Antique Bulwark (281637) | 143.7 |  |  |  | 143.7 | 163.8 | 137.4 | 205.4 | 142.2 | 153.0 | 151.6 | top |  |
| 20 | Skullflame Shield (1168) | 146.0 | 3.6 |  |  | 149.6 | 165.3 | 143.3 | 205.0 | 141.9 | 161.7 | 161.5 | top, guide |  |
| 21 | Observer's Shield (18485) | 143.6 |  |  |  | 143.6 | 168.4 | 135.3 | 205.0 | 138.0 | 154.5 | 153.8 | top, guide |  |
| 23 | Rattlecage Buckler (14528) | 144.4 |  |  |  | 144.4 | 160.8 | 137.7 | 203.7 | 137.6 | 156.8 | 156.6 | top |  |
| 24 | Raptorscale Bulwark (280014) | 146.8 |  |  |  | 146.8 | 163.5 | 140.4 | 202.5 | 141.4 | 157.0 | 156.5 | top |  |
| 25 | Husk of Nerub'enkan (13529) | 144.0 |  |  |  | 144.0 | 160.5 | 136.7 | 202.0 | 136.2 | 156.1 | 155.2 | top |  |
| 26 | Argent Defender (13243) | 143.2 |  |  |  | 143.2 | 158.3 | 135.5 | 200.5 | 133.7 | 155.8 | 155.0 | top, guide |  |
| 27 | Plague Defiled Buckler (276456) | 144.3 |  |  |  | 144.3 | 160.0 | 137.3 | 199.5 | 136.0 | 156.7 | 156.3 | top |  |
| 34 | Garrett Family Crest (13083) | 139.1 |  |  |  | 139.1 | 155.1 | 133.4 | 196.1 | 132.3 | 150.8 | 150.3 | guide |  |
| 55 | Blackskull Shield (1169) | 120.3 |  |  |  | 120.3 | 143.3 | 117.9 | 179.4 | 123.5 | 135.0 | 133.0 | guide |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 11.5 |  |  |  | 11.5 | 21.5 | 13.9 | 27.3 | 16.6 | 15.1 | 14.8 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 11.5 |  |  |  | 11.5 | 21.5 | 13.9 | 27.3 | 16.6 | 15.1 | 14.8 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 11.5 |  |  |  | 11.5 | 21.5 | 13.9 | 27.3 | 16.6 | 15.1 | 14.8 | top held |  |
| 95 | Despair's End (278405) | 14.0 |  |  |  | 14.0 | 19.2 | 13.1 | 26.1 | 16.0 | 16.3 | 16.4 | top held |  |
| 96 | Tome of the Darkspear Prophecy (272087) | 13.7 |  |  |  | 13.7 | 18.9 | 12.8 | 25.1 | 15.0 | 16.4 | 16.3 | top held |  |
| 97 | Elegant Scepter of the Monkey (15940, suffix 611) | 10.4 |  |  |  | 10.4 | 19.6 | 12.6 | 24.9 | 15.1 | 13.8 | 13.5 | top held |  |
| 98 | Bonecaster's Star of the Monkey (15986, suffix 611) | 10.4 |  |  |  | 10.4 | 19.6 | 12.6 | 24.9 | 15.1 | 13.8 | 13.5 | top held |  |
| 99 | Astral Orb of the Monkey (15987, suffix 611) | 10.4 |  |  |  | 10.4 | 19.6 | 12.6 | 24.9 | 15.1 | 13.8 | 13.5 | top held |  |
| 100 | Resplendent Orb of the Monkey (15988, suffix 611) | 10.4 |  |  |  | 10.4 | 19.6 | 12.6 | 24.9 | 15.1 | 13.8 | 13.5 | top held |  |
| 101 | Tome of Knowledge (13385) | 10.3 |  |  |  | 10.3 | 18.5 | 11.8 | 24.2 | 14.8 | 12.6 | 12.5 | top held |  |
| 108 | Brightly Glowing Stone (18523) | 12.6 |  |  |  | 12.6 | 17.1 | 12.1 | 20.7 | 13.5 | 15.0 | 14.9 | top held |  |
| 109 | Ancient Cornerstone Grimoire (17067) | 14.4 | -3.1 |  |  | 11.3 | 15.8 | 11.0 | 20.3 | 14.3 | 12.6 | 13.1 | top held |  |
| 110 | Faintly Glowing Orb (279912) | 12.5 |  |  |  | 12.5 | 16.8 | 12.0 | 20.1 | 13.5 | 14.7 | 14.6 | top held |  |
| 115 | Tome of the Lost (22253) | 12.8 |  |  |  | 12.8 | 16.8 | 12.6 | 19.9 | 15.0 | 14.2 | 14.5 | top held |  |
| 116 | Skull of Burning Shadows (13524) | 6.2 |  |  |  | 6.2 | 19.4 | 6.7 | 11.0 | 11.1 | 6.4 | 6.7 | top held |  |
| 117 | Lei of the Lifegiver (19312) | 11.1 |  |  |  | 11.1 | 16.5 | 11.3 | 19.3 | 13.7 | 13.7 | 13.8 | top held |  |
| 119 | Therazane's Touch (19315) | 12.8 |  |  |  | 12.8 | 15.6 | 13.4 | 14.3 | 15.4 | 13.2 | 13.9 | top held |  |
| 132 | Furbolg Medicine Pouch (16768) | 5.9 |  |  |  | 5.9 | 8.3 | 5.3 | 11.3 | 5.9 | 7.5 | 7.2 | unvalued: unmodelled use |  |
| 150 | Testament of Hope (13315) | 2.6 |  |  |  | 2.6 | 3.3 | 2.8 | 3.0 | 3.2 | 2.7 | 2.9 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -6.7 |  |  |  | -6.7 | -16.4 | -10.9 | -18.8 | -13.3 | -9.4 | -9.3 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 19.2 |  |  |  | 19.2 | 22.4 | 19.5 | 25.8 | 18.7 | 23.8 | 23.7 | top, current | yes |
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

