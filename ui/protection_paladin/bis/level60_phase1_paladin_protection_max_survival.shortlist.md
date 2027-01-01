# Shortlist: paladin_protection_max_survival

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `386ba774ffe4bdac4a79`, in 31m57s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.3% (below 8% hit), Defense 405.0 (below 440 Defense), miss+dodge+parry+block 61.8% (below uncrushable).

Final set: hit 7.3% (below 8% hit), Defense 414.0 (below 440 Defense), miss+dodge+parry+block 64.3% (below uncrushable).

Weights per point (the six largest):

- current: Dodge 17.6461, Parry 17.1592, Hit 7.4344, Block 6.4170, Expertise 6.1993, Crit 4.3300
- below 8% hit: Dodge 18.0186, Parry 17.8619, Hit 13.5423, Expertise 11.6692, Block 5.6048, Crit 5.2195
- above 8% hit: Dodge 14.9487, Parry 14.4974, Block 6.7420, Expertise 5.9428, Crit 5.7851, MeleeHaste 4.4042
- below 440 Defense: Parry 20.4585, Dodge 20.3175, Block 9.4822, Expertise 8.0239, Hit 7.0108, Crit 5.2553
- above 440 Defense: Dodge 18.1398, Parry 17.6417, Hit 7.9548, Expertise 7.1168, Crit 6.3039, Block 6.0034
- below uncrushable: Parry 11.3907, Dodge 10.8469, Expertise 5.1884, Crit 4.7363, Hit 4.0029, SpellHaste -3.8314
- above uncrushable: Parry 11.3210, Dodge 10.8064, Expertise 6.5579, Crit 4.7550, Hit 4.0586, MeleeHaste 3.5178

## head (46 of 2529 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Greathelm (280937) | 119.5 |  |  | 8.4 | 127.9 | 128.0 | 125.5 | 133.6 | 123.7 | 104.8 | 103.2 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Helm of the Unbreakable (278315) | 108.7 |  |  |  | 108.7 | 120.2 | 104.0 | 111.2 | 105.8 | 95.6 | 97.5 | top |  |
| 3 | Vanguard Greathelm (279490) | 115.1 |  |  |  | 115.1 | 118.5 | 111.2 | 114.5 | 111.2 | 104.5 | 103.7 | top |  |
| 4 | Crown of the Crescent Hunt (278302) | 102.3 |  |  |  | 102.3 | 111.1 | 89.0 | 104.8 | 96.6 | 82.2 | 81.1 | top |  |
| 5 | Judgement Crown (16955) | 99.1 |  |  |  | 99.1 | 101.8 | 98.3 | 97.5 | 94.2 | 96.0 | 94.3 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 6 | Stalwart Helm (250599) | 84.5 |  |  |  | 84.5 | 101.7 | 75.2 | 83.0 | 83.2 | 76.0 | 76.2 | top, guide |  |
| 7 | Helm of the Empty Vessel (278432) | 90.9 |  |  |  | 90.9 | 99.8 | 89.0 | 90.6 | 87.7 | 87.8 | 88.2 | top |  |
| 8 | Soulforge Faceguard (226989) | 91.7 |  |  | 4.5 | 96.2 | 97.7 | 93.1 | 94.5 | 92.2 | 89.6 | 88.3 | top, guide |  |
| 9 | Enriched Thorium Helm (250597) | 93.5 |  |  |  | 93.5 | 97.0 | 90.2 | 94.2 | 90.8 | 82.2 | 82.2 | top, guide |  |
| 10 | Greathelm of the Colossus (278258) | 86.2 |  |  |  | 86.2 | 96.2 | 79.2 | 83.2 | 81.4 | 80.6 | 80.7 | top |  |
| 11 | Helm of Awareness (18313) | 89.7 |  |  |  | 89.7 | 92.7 | 82.8 | 93.0 | 86.8 | 74.7 | 74.5 | top |  |
| 12 | Justice Crown (280930) | 86.0 |  |  | 4.0 | 90.0 | 92.5 | 89.0 | 87.8 | 86.0 | 88.1 | 86.7 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 13 | Mask of the Dreadmother (278936) | 87.8 |  |  |  | 87.8 | 89.3 | 80.5 | 91.3 | 84.7 | 68.3 | 68.2 | top |  |
| 14 | Enchanted Thorium Helm (12620) | 88.7 |  |  |  | 88.7 | 91.3 | 84.7 | 89.2 | 85.5 | 76.3 | 76.2 | top, guide |  |
| 15 | Helm of the Executioner (22411) | 78.0 |  |  |  | 78.0 | 90.1 | 68.8 | 74.9 | 74.2 | 71.0 | 71.2 | top, guide |  |
| 16 | Lionheart Helm (12640) | 72.8 |  |  |  | 72.8 | 89.8 | 66.3 | 72.8 | 74.8 | 65.6 | 65.8 | top, guide |  |
| 17 | Helm of Valor (16731) | 83.1 |  |  | 3.4 | 86.4 | 89.5 | 82.2 | 85.1 | 80.5 | 80.5 | 80.3 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Mask of Festering Madness (278237) | 80.8 |  |  |  | 80.8 | 89.5 | 68.6 | 83.3 | 75.8 | 63.0 | 62.8 | top |  |
| 19 | The Black Helm (276071) | 84.6 |  |  |  | 84.6 | 87.2 | 80.8 | 84.8 | 81.3 | 73.4 | 73.3 | top, guide |  |
| 20 | Howling Peak Helm (279515) | 84.8 |  |  |  | 84.8 | 84.8 | 78.8 | 87.0 | 79.2 | 71.5 | 69.8 | top |  |
| 21 | Exalted Helmet of the Defender (14979, suffix 990598) | 81.8 |  |  |  | 81.8 | 84.5 | 78.6 | 82.5 | 79.2 | 70.8 | 70.7 | top |  |
| 21 | Exalted Helmet of the Monkey (14979, suffix 638) | 84.1 |  |  |  | 84.1 | 86.8 | 79.0 | 84.9 | 78.0 | 74.0 | 73.8 | top |  |
| 22 | Roostkeeper's Visage (278273) | 80.5 |  |  |  | 80.5 | 86.7 | 75.0 | 83.5 | 79.5 | 65.2 | 66.3 | top |  |
| 24 | Helm of Narv (2245) | 82.0 |  |  |  | 82.0 | 84.0 | 75.7 | 82.1 | 75.9 | 72.0 | 71.9 | top |  |
| 25 | Hyperion Helm of Agility (10388, suffix 370) | 79.7 |  |  |  | 79.7 | 82.3 | 74.7 | 83.1 | 74.1 | 66.0 | 65.8 | top |  |
| 25 | Hyperion Helm of the Defender (10388, suffix 990598) | 81.2 |  |  |  | 81.2 | 83.8 | 78.0 | 81.9 | 78.7 | 70.2 | 70.2 | guide |  |
| 26 | Crown of Vigilance (278451) | 82.2 |  |  |  | 82.2 | 83.7 | 83.0 | 80.7 | 80.4 | 81.1 | 79.0 | top |  |
| 27 | Soulforge Greathelm (226976) | 77.0 |  |  | 4.5 | 81.6 | 83.4 | 81.7 | 80.8 | 79.7 | 79.8 | 78.3 | top |  |
| 28 | Justice Headpiece (280936) | 80.2 |  |  | 1.4 | 81.6 | 83.3 | 80.8 | 79.3 | 77.7 | 79.4 | 78.0 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 29 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 80.5 |  |  |  | 80.5 | 83.0 | 77.4 | 81.7 | 77.8 | 68.5 | 68.5 | guide |  |
| 31 | Crown of the Blackmaw (278960) | 77.8 |  |  |  | 77.8 | 82.2 | 77.1 | 76.2 | 74.8 | 76.3 | 76.3 | top |  |
| 33 | Lightforge Helm (16727) | 75.0 |  |  | 5.6 | 80.7 | 80.0 | 77.3 | 79.8 | 75.2 | 74.8 | 73.2 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Grand Crusader's Helm (18718) | 73.8 |  |  |  | 73.8 | 77.3 | 72.5 | 72.8 | 69.0 | 70.8 | 70.8 | guide |  |
| 42 | Soulforge Crown (226981) | 69.7 |  |  | 4.5 | 74.2 | 76.8 | 75.2 | 73.5 | 73.0 | 72.8 | 71.5 | set partner |  |
| 43 | Beaststalker's Cap (16677) | 71.6 |  |  | 3.0 | 74.7 | 75.2 | 69.7 | 76.0 | 69.8 | 64.4 | 63.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Blessed Plate Helm (250593) | 59.0 |  |  | 6.9 | 65.9 | 69.5 | 65.3 | 64.8 | 63.3 | 64.5 | 64.5 | set partner |  |
| 60 | Imperial Plate Helm (12427) | 56.0 |  |  | 9.5 | 65.5 | 68.2 | 63.9 | 63.6 | 61.8 | 64.0 | 64.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 67 | Shadowcraft Cap (16707) | 60.0 |  |  | 3.0 | 63.1 | 64.7 | 57.8 | 64.9 | 58.8 | 52.7 | 52.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Coif of Elements (16667) | 44.9 |  |  | 5.6 | 50.5 | 50.6 | 50.2 | 49.5 | 48.9 | 49.3 | 47.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Defias Enforcer's Mask (287019) | 36.9 |  |  |  | 36.9 | 43.4 | 34.7 | 37.2 | 35.6 | 34.9 | 36.2 | unvalued: set not in the sim |  |
| 154 | Dreadmist Mask (16698) | 28.1 |  |  | 5.6 | 33.8 | 32.8 | 33.4 | 33.0 | 33.3 | 33.0 | 31.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Wildheart Cowl (16720) | 25.3 |  |  | 6.5 | 31.8 | 31.2 | 31.9 | 31.4 | 31.2 | 30.8 | 29.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Magister's Crown (16686) | 22.5 |  |  | 5.6 | 28.1 | 26.0 | 28.1 | 27.4 | 27.9 | 27.9 | 25.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Devout Crown (16693) | 22.4 |  |  | 5.6 | 27.9 | 26.6 | 27.8 | 27.3 | 27.6 | 27.2 | 25.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 228 | Twilight Cultist Cowl (20408) | 5.0 |  |  |  | 5.0 | 5.2 | 5.0 | 4.8 | 4.7 | 4.8 | 4.8 | unvalued: set not in the sim |  |
| 229 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (34 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 47.9 |  |  |  | 47.9 | 48.5 | 42.4 | 51.1 | 47.7 | 34.5 | 34.5 | top, current | yes |
| 2 | Talisman of Evasion (13177) | 43.8 |  |  |  | 43.8 | 44.1 | 38.4 | 49.8 | 44.3 | 26.2 | 26.1 | top, guide |  |
| 3 | Hunter's Trophy (278980) | 39.5 |  |  |  | 39.5 | 49.6 | 28.8 | 40.0 | 38.2 | 28.2 | 28.2 | top |  |
| 4 | Evil Eye Pendant (18381) | 38.9 |  |  |  | 38.9 | 39.0 | 34.7 | 43.5 | 38.3 | 23.8 | 23.6 | top |  |
| 5 | Locket of Forbidden Love (279498) | 36.5 |  |  |  | 36.5 | 43.5 | 35.6 | 40.5 | 38.5 | 31.2 | 32.5 | top |  |
| 6 | Amulet of the Darkmoon (19491) | 39.6 |  |  |  | 39.6 | 40.4 | 35.0 | 41.9 | 36.6 | 30.6 | 30.4 | top |  |
| 7 | Great Bear's Mark (278323) | 35.6 |  |  |  | 35.6 | 41.5 | 32.8 | 38.1 | 36.0 | 28.1 | 29.4 | top |  |
| 8 | Skywarden Pendant (278298) | 34.2 |  |  |  | 34.2 | 41.0 | 27.2 | 35.9 | 33.8 | 24.9 | 24.8 | top |  |
| 9 | Horn of Ve'han (275736) | 30.6 |  |  |  | 30.6 | 38.5 | 22.6 | 31.1 | 31.4 | 19.9 | 20.0 | top, guide |  |
| 10 | Gorget of Remorse (278475) | 27.6 |  |  |  | 27.6 | 37.2 | 23.4 | 28.4 | 27.6 | 24.4 | 25.9 | top |  |
| 11 | Onyxia Tooth Pendant (18404) | 29.3 |  |  |  | 29.3 | 36.5 | 24.0 | 30.4 | 30.4 | 22.9 | 22.9 | top |  |
| 12 | Verek's Collar (11755) | 32.6 |  |  |  | 32.6 | 33.2 | 28.6 | 35.9 | 33.0 | 22.1 | 22.0 | top, guide |  |
| 13 | Prismatic Pendant of Eluding (12048, suffix 1773) | 30.9 |  |  |  | 30.9 | 31.4 | 26.6 | 35.0 | 30.4 | 20.0 | 19.9 | top |  |
| 14 | Jungle Necklace of Eluding (12046, suffix 1769) | 29.4 |  |  |  | 29.4 | 29.9 | 25.2 | 33.4 | 29.1 | 19.0 | 18.9 | top |  |
| 15 | Medallion of Grand Marshal Morris (13091) | 30.2 |  |  |  | 30.2 | 29.9 | 27.6 | 33.1 | 31.2 | 18.1 | 18.1 | top, guide |  |
| 16 | Scout's Medallion (19534) | 31.1 |  |  |  | 31.1 | 31.5 | 27.4 | 32.8 | 28.8 | 24.0 | 23.9 | top |  |
| 17 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 27.9 |  |  |  | 27.9 | 28.5 | 24.0 | 31.7 | 27.7 | 18.0 | 17.9 | top |  |
| 18 | Swamp Pendant of Eluding (12045, suffix 1766) | 27.9 |  |  |  | 27.9 | 28.5 | 24.0 | 31.7 | 27.7 | 18.0 | 17.9 | top |  |
| 19 | King's Covenant (278495) | 24.0 |  |  |  | 24.0 | 31.6 | 19.0 | 23.8 | 25.1 | 20.0 | 19.6 | top |  |
| 20 | Arctic Pendant of Eluding (12044, suffix 1764) | 26.5 |  |  |  | 26.5 | 27.0 | 22.7 | 30.1 | 26.4 | 16.9 | 16.9 | top |  |
| 21 | Pendant of Celerity (22340) | 22.2 |  |  |  | 22.2 | 28.5 | 15.7 | 23.3 | 21.6 | 14.2 | 14.2 | top |  |
| 24 | Obsidian Pendant of Eluding (12035, suffix 1760) | 25.0 |  |  |  | 25.0 | 25.5 | 21.4 | 28.4 | 24.9 | 15.9 | 15.8 | top |  |
| 25 | Granite Necklace of Eluding (12036, suffix 1760) | 25.0 |  |  |  | 25.0 | 25.5 | 21.4 | 28.4 | 24.9 | 15.9 | 15.8 | top |  |
| 26 | Artifact Seeker's Pendant (277202) | 26.8 |  |  |  | 26.8 | 27.2 | 23.8 | 27.1 | 24.7 | 22.6 | 22.6 | top |  |
| 30 | Shockseed Amulet (278546) | 24.4 |  |  |  | 24.4 | 26.4 | 24.9 | 25.1 | 26.1 | 24.9 | 25.0 | top |  |
| 32 | Whisperchain Amulet (278453) | 24.6 |  |  |  | 24.6 | 25.6 | 24.9 | 25.2 | 24.8 | 23.6 | 23.6 | top |  |
| 35 | Nacreous Shell Necklace (22403) | 19.4 |  |  |  | 19.4 | 25.1 | 14.2 | 18.5 | 19.6 | 15.7 | 15.2 | guide |  |
| 36 | Woven Ivy Necklace (19159) | 23.9 |  |  |  | 23.9 | 24.2 | 21.1 | 24.6 | 22.0 | 19.4 | 19.3 | top |  |
| 38 | Orb of the Darkmoon (19426) | 22.4 |  |  |  | 22.4 | 23.9 | 21.6 | 22.1 | 22.1 | 21.6 | 21.6 | top, guide |  |
| 52 | Archlight Talisman (15856) | 14.6 |  |  |  | 14.6 | 14.3 | 14.2 | 14.2 | 14.4 | 14.3 | 13.7 | guide |  |
| 53 | Beads of Ogre Mojo (22149) | 14.4 |  |  |  | 14.4 | 13.9 | 14.1 | 14.1 | 14.4 | 14.2 | 13.3 | guide |  |
| 76 | Lei of Lilies (1315) | 8.8 |  |  |  | 8.8 | 9.1 | 8.2 | 8.4 | 8.2 | 8.0 | 8.0 | unvalued: unmodelled use |  |
| 77 | Drakefire Amulet (16309) | 9.0 |  |  |  | 9.0 | 9.1 | 8.1 | 8.3 | 8.2 | 8.7 | 8.7 | guide |  |
| 87 | Lady Alizabeth's Pendant (13002) | 7.0 |  |  |  | 7.0 | 7.3 | 6.5 | 6.8 | 6.6 | 6.3 | 6.3 | guide |  |

## shoulder (42 of 2199 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 110.8 |  |  |  | 110.8 | 120.3 | 105.3 | 115.2 | 107.3 | 93.5 | 94.8 | top, current | yes |
| 2 | Justice Pauldrons (280942) | 99.0 |  |  | 8.4 | 107.5 | 109.8 | 105.2 | 106.6 | 104.2 | 101.1 | 100.0 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Defiler's Plate Spaulders (20212) | 91.5 |  |  | 2.2 | 93.7 | 97.1 | 88.7 | 94.0 | 87.3 | 84.2 | 84.0 | top |  |
| 4 | Justice Pauldrons (273918) | 86.0 |  |  | 8.4 | 94.4 | 96.5 | 92.5 | 93.5 | 91.5 | 89.2 | 88.3 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 5 | Drake Root Pauldrons (278394) | 91.2 |  |  |  | 91.2 | 94.8 | 86.7 | 91.5 | 84.9 | 82.2 | 82.0 | top |  |
| 6 | Justice Spaulders (280929) | 79.3 |  |  | 4.0 | 83.3 | 92.5 | 77.4 | 81.0 | 80.2 | 78.0 | 77.2 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 7 | Defiler's Lamellar Spaulders (20184) | 87.5 |  |  |  | 87.5 | 89.8 | 83.2 | 88.1 | 81.7 | 78.2 | 77.4 | top |  |
| 8 | Stockade Pauldrons (14552) | 86.2 |  |  |  | 86.2 | 88.8 | 82.5 | 87.5 | 84.0 | 72.8 | 72.7 | top, guide |  |
| 9 | Soulforge Pauldrons (226987) | 80.5 |  |  | 4.5 | 85.0 | 85.7 | 83.2 | 87.8 | 81.9 | 71.3 | 70.4 | top, guide |  |
| 10 | Pauldrons of Zin-Azshari (278526) | 79.0 |  |  |  | 79.0 | 87.2 | 78.0 | 79.1 | 76.5 | 76.3 | 76.8 | top |  |
| 11 | Spaulders of the King's Hunt (278410) | 77.0 |  |  |  | 77.0 | 84.1 | 67.5 | 77.8 | 73.0 | 63.7 | 62.5 | top |  |
| 12 | Spaulders of Valor (16733) | 78.2 |  |  | 3.4 | 81.5 | 84.0 | 77.5 | 82.3 | 77.3 | 71.2 | 71.1 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Darkspear Epaulets (272106) | 79.7 |  |  |  | 79.7 | 82.5 | 75.2 | 83.4 | 76.2 | 66.8 | 66.7 | top |  |
| 14 | Mantle of the Greatstag (278212) | 78.7 |  |  |  | 78.7 | 79.7 | 72.2 | 82.3 | 76.5 | 59.5 | 59.4 | top |  |
| 15 | Darkspear Mantle (272107) | 76.6 |  |  |  | 76.6 | 80.8 | 76.0 | 75.1 | 74.2 | 75.2 | 75.2 | top |  |
| 16 | Lightforge Spaulders (16729) | 67.6 |  |  | 5.6 | 73.2 | 80.2 | 67.0 | 71.8 | 69.8 | 66.6 | 65.9 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Justice Spaulders (273910) | 67.8 |  |  | 4.0 | 71.8 | 79.5 | 67.0 | 69.8 | 69.2 | 67.3 | 66.7 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 18 | Darkspear Spaulders (272108) | 75.5 |  |  |  | 75.5 | 79.3 | 74.5 | 73.7 | 72.5 | 74.0 | 74.0 | top |  |
| 19 | Justice Epaulets (280935) | 73.3 |  |  | 1.4 | 74.7 | 77.8 | 75.5 | 73.8 | 73.0 | 73.2 | 72.4 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 20 | Ebonsteel Spaulders (12557) | 73.0 |  |  |  | 73.0 | 75.9 | 70.0 | 72.3 | 67.9 | 67.3 | 67.2 | top, guide |  |
| 21 | Soulforge Spaulders (226969) | 64.0 |  |  | 4.5 | 68.5 | 75.8 | 67.6 | 68.8 | 66.3 | 66.2 | 66.8 | top, guide |  |
| 22 | Defiler's Chain Pauldrons (20158) | 71.3 |  |  | 2.2 | 73.5 | 73.6 | 68.7 | 74.8 | 68.8 | 63.5 | 62.1 | top |  |
| 23 | Bleak Eye Shoulderplates (280075) | 72.2 |  |  |  | 72.2 | 73.5 | 68.9 | 72.5 | 67.5 | 64.8 | 63.8 | top |  |
| 24 | Patient Terror Pauldrons (278425) | 70.7 |  |  |  | 70.7 | 72.8 | 71.0 | 69.3 | 68.9 | 69.5 | 68.5 | top |  |
| 25 | Skullforged Pauldrons (278925) | 70.6 |  |  |  | 70.6 | 70.5 | 66.2 | 72.6 | 66.1 | 59.9 | 58.2 | top |  |
| 26 | Warder's Pauldrons (250578) | 70.5 |  |  |  | 70.5 | 72.4 | 67.4 | 72.5 | 69.3 | 57.5 | 57.4 | top, guide |  |
| 29 | Bile-etched Spaulders (18384) | 68.9 |  |  |  | 68.9 | 70.5 | 66.8 | 69.8 | 66.8 | 59.4 | 58.8 | guide |  |
| 38 | Slamshot Shoulders (13166) | 61.8 |  |  |  | 61.8 | 67.2 | 57.5 | 59.3 | 58.0 | 58.4 | 58.5 | guide |  |
| 41 | Justice Epaulets (273914) | 61.8 |  |  | 1.4 | 63.1 | 65.8 | 64.0 | 62.5 | 62.0 | 62.0 | 61.4 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 50 | Soulforge Epaulets (226979) | 55.5 |  |  | 4.5 | 60.0 | 61.5 | 59.7 | 58.5 | 57.1 | 58.4 | 57.5 | set partner |  |
| 60 | Shadowcraft Spaulders (16708) | 52.1 |  |  | 3.0 | 55.1 | 57.5 | 49.4 | 57.6 | 51.5 | 44.0 | 43.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Beaststalker's Mantle (16679) | 52.9 |  |  | 3.0 | 55.9 | 56.8 | 52.8 | 56.1 | 52.4 | 49.8 | 49.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Blessed Plate Pauldrons (250586) | 45.7 |  |  | 6.9 | 52.6 | 55.3 | 52.1 | 51.6 | 50.4 | 51.5 | 51.5 | set partner |  |
| 71 | Imperial Plate Shoulders (12428) | 43.0 |  |  | 9.5 | 52.5 | 54.6 | 51.5 | 51.1 | 49.7 | 51.5 | 51.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 97 | Stormshroud Shoulders (15058) | 42.8 |  |  | 1.4 | 44.2 | 46.1 | 41.9 | 46.8 | 45.1 | 37.2 | 37.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 120 | Pauldrons of Elements (16669) | 35.5 |  |  | 5.6 | 41.0 | 41.1 | 40.5 | 40.0 | 39.4 | 40.6 | 39.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Dreadmist Mantle (16701) | 24.8 |  |  | 5.6 | 30.4 | 29.8 | 29.6 | 29.4 | 29.6 | 29.9 | 28.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Wildheart Spaulders (16718) | 23.0 |  |  | 6.5 | 29.5 | 28.8 | 29.4 | 28.9 | 28.9 | 28.9 | 27.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Defias Enforcer's Shoulderpads (276741) | 25.6 |  |  |  | 25.6 | 26.9 | 25.1 | 25.1 | 25.0 | 25.1 | 25.1 | unvalued: set not in the sim |  |
| 187 | Magister's Mantle (16689) | 16.2 |  |  | 5.6 | 21.8 | 20.3 | 21.9 | 21.3 | 21.7 | 21.6 | 20.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 199 | Devout Mantle (16695) | 11.9 |  |  | 5.6 | 17.5 | 16.1 | 17.9 | 17.3 | 17.6 | 17.2 | 15.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Twilight Cultist Mantle (20406) | 4.6 |  |  |  | 4.6 | 4.8 | 4.6 | 4.5 | 4.3 | 4.5 | 4.5 | unvalued: set not in the sim |  |

## back (32 of 1460 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 53.8 |  |  |  | 53.8 | 54.7 | 47.1 | 58.5 | 51.5 | 38.9 | 38.7 | top, current | yes |
| 2 | Omenfur Pelt (278962) | 49.2 |  |  |  | 49.2 | 57.8 | 38.9 | 50.7 | 46.9 | 36.1 | 36.0 | top |  |
| 3 | Cloak of the Verdant Conclave (278446) | 42.5 |  |  |  | 42.5 | 51.6 | 39.6 | 47.0 | 43.9 | 32.1 | 34.2 | top |  |
| 4 | Regent's Veil (278550) | 41.9 |  |  |  | 41.9 | 48.4 | 34.3 | 41.4 | 41.0 | 32.9 | 32.9 | top |  |
| 5 | Cloak of the Unerring (278412) | 37.0 |  |  |  | 37.0 | 44.0 | 29.6 | 36.8 | 35.4 | 29.8 | 29.8 | top |  |
| 6 | Phantom Commander Cloak (278259) | 39.0 |  |  |  | 39.0 | 39.8 | 34.7 | 42.5 | 36.1 | 28.4 | 28.1 | top |  |
| 7 | Astral Veil (278539) | 32.8 |  |  |  | 32.8 | 39.8 | 26.9 | 31.7 | 32.9 | 28.4 | 27.9 | top |  |
| 8 | Shadow Prowler's Cloak (22269) | 35.3 |  |  |  | 35.3 | 35.9 | 31.5 | 37.1 | 32.6 | 27.6 | 27.5 | top |  |
| 9 | Stalwart Cloak (272415) | 29.6 |  |  |  | 29.6 | 36.3 | 23.6 | 28.0 | 28.4 | 25.4 | 25.5 | top, guide |  |
| 10 | Shroud of Bygone Thrones (278514) | 34.4 |  |  |  | 34.4 | 34.1 | 31.4 | 35.2 | 32.1 | 28.9 | 28.1 | top |  |
| 11 | Redoubt Cloak (18495) | 33.8 |  |  |  | 33.8 | 33.9 | 31.1 | 35.1 | 33.5 | 25.0 | 24.9 | top, guide |  |
| 12 | Decayer's Drape (278270) | 27.3 |  |  |  | 27.3 | 34.8 | 22.3 | 27.2 | 28.1 | 24.6 | 24.6 | top |  |
| 13 | Stoneskin Gargoyle Cape (13397) | 33.4 |  |  |  | 33.4 | 34.2 | 30.5 | 33.5 | 30.9 | 29.1 | 29.0 | top |  |
| 14 | Eskhandar's Pelt (18204) | 26.2 |  |  |  | 26.2 | 33.7 | 22.0 | 26.0 | 27.7 | 22.7 | 22.8 | top |  |
| 15 | Blisterbane Wrap (12552) | 30.3 |  |  |  | 30.3 | 30.5 | 27.3 | 32.6 | 27.6 | 22.8 | 22.6 | top |  |
| 16 | Predator's Shroud (287044) | 30.4 |  |  |  | 30.4 | 30.9 | 27.4 | 30.8 | 28.1 | 25.6 | 25.6 | top |  |
| 17 | The Emperor's New Cape (11930) | 29.6 |  |  |  | 29.6 | 30.1 | 26.6 | 29.8 | 27.3 | 25.4 | 25.4 | top |  |
| 18 | Cape of the Black Baron (13340) | 27.6 |  |  |  | 27.6 | 28.2 | 24.8 | 29.8 | 25.6 | 20.5 | 20.4 | top |  |
| 19 | Cloak of Warding (18413) | 27.9 |  |  |  | 27.9 | 28.6 | 26.9 | 29.2 | 27.6 | 21.5 | 21.4 | top |  |
| 20 | Master's Cloak of the Defender (10249, suffix 990424) | 26.0 |  |  |  | 26.0 | 26.4 | 24.2 | 26.6 | 25.7 | 20.8 | 20.8 | top |  |
| 20 | Master's Cloak of the Monkey (10249, suffix 611) | 26.9 |  |  |  | 26.9 | 27.3 | 24.1 | 27.7 | 24.8 | 21.9 | 21.9 | top |  |
| 21 | Masterwork Cape of the Monkey (10267, suffix 611) | 26.9 |  |  |  | 26.9 | 27.3 | 24.1 | 27.7 | 24.8 | 21.9 | 21.9 | top |  |
| 22 | Supreme Cape of the Monkey (15437, suffix 611) | 26.9 |  |  |  | 26.9 | 27.3 | 24.1 | 27.7 | 24.8 | 21.9 | 21.9 | top |  |
| 23 | Howler's Furs (272414) | 20.9 |  |  |  | 20.9 | 27.6 | 15.4 | 19.9 | 20.6 | 16.9 | 17.1 | top |  |
| 25 | Adventurer's Cape of the Defender (10258, suffix 990424) | 26.0 |  |  |  | 26.0 | 26.4 | 24.2 | 26.6 | 25.7 | 20.8 | 20.8 | top |  |
| 30 | Arcanoweave Cloak (272411) | 20.6 |  |  |  | 20.6 | 27.1 | 16.2 | 20.3 | 21.4 | 17.1 | 16.6 | guide |  |
| 31 | Bloodmoon Cloak (12967) | 26.3 |  |  |  | 26.3 | 26.6 | 24.2 | 26.3 | 25.2 | 22.2 | 22.2 | top, guide |  |
| 33 | Sapphiron Drape (17078) | 25.6 |  |  |  | 25.6 | 26.4 | 26.0 | 25.7 | 26.2 | 25.4 | 24.7 | top |  |
| 34 | Cloak of the Tidemistress (276737) | 22.8 |  |  |  | 22.8 | 26.4 | 19.2 | 21.6 | 21.6 | 20.4 | 20.5 | guide |  |
| 43 | Drape of the Black Thorn (278215) | 23.6 |  |  |  | 23.6 | 25.1 | 23.6 | 23.5 | 24.1 | 23.2 | 23.2 | top |  |
| 53 | Fel Cape (279269) | 22.7 |  |  |  | 22.7 | 23.9 | 22.7 | 22.5 | 23.2 | 22.6 | 22.6 | top, guide |  |
| 55 | Regal Direhorn Drape (280045) | 22.1 |  |  |  | 22.1 | 23.2 | 21.0 | 21.4 | 21.1 | 21.4 | 21.4 | guide |  |

## chest (42 of 3258 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Resolve (278979) | 143.8 |  |  |  | 143.8 | 149.6 | 139.8 | 142.7 | 138.6 | 135.4 | 135.4 | top |  |
| 2 | Justice Chestguard (280941) | 134.7 |  |  | 8.4 | 143.1 | 143.6 | 140.5 | 149.2 | 137.8 | 117.2 | 115.8 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 3 | Convergence Plate (278500) | 115.7 |  |  |  | 115.7 | 126.5 | 113.5 | 115.2 | 111.0 | 111.8 | 112.3 | top |  |
| 4 | Breastplate of the Chromatic Flight (12895) | 121.8 |  |  |  | 121.8 | 125.8 | 115.3 | 123.2 | 115.2 | 105.6 | 105.5 | top, guide |  |
| 5 | Justice Breastplate (280928) | 109.2 |  |  | 4.0 | 113.2 | 125.2 | 111.3 | 113.3 | 109.3 | 109.3 | 110.3 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 6 | Ironoak Breastplate (278207) | 120.6 |  |  |  | 120.6 | 124.0 | 115.2 | 120.6 | 115.7 | 105.0 | 105.0 | top |  |
| 7 | Soulforge Chestguards (226992) | 108.6 |  |  | 4.5 | 113.2 | 121.7 | 110.0 | 114.0 | 110.0 | 104.0 | 104.3 | top, guide |  |
| 8 | Warrior's Embrace (10845) | 111.9 |  |  |  | 111.9 | 115.0 | 104.1 | 117.7 | 109.3 | 88.1 | 87.9 | top |  |
| 9 | Warplate of Burden (278452) | 111.2 |  |  |  | 111.2 | 117.2 | 108.4 | 114.0 | 106.2 | 99.8 | 99.6 | top |  |
| 10 | Deathbone Chestplate (14624) | 106.0 |  |  | 7.4 | 113.3 | 114.7 | 109.1 | 116.9 | 111.8 | 91.8 | 90.8 | top, guide |  |
| 11 | Scarletfang Vest (278935) | 94.0 |  |  |  | 94.0 | 113.8 | 77.3 | 100.6 | 90.8 | 68.3 | 69.6 | top |  |
| 12 | Dynastic Breastplate (279486) | 99.7 |  |  |  | 99.7 | 113.0 | 93.8 | 97.8 | 97.7 | 93.6 | 93.8 | top |  |
| 13 | Ornate Adamantium Breastplate (15413) | 109.0 |  |  |  | 109.0 | 112.7 | 105.2 | 109.5 | 104.8 | 95.0 | 94.8 | top, guide |  |
| 14 | Kromcrush's Chestplate (18503) | 103.2 |  |  |  | 103.2 | 106.8 | 99.8 | 104.2 | 99.4 | 89.2 | 89.2 | top |  |
| 15 | Enriched Thorium Breastplate (250595) | 103.2 |  |  |  | 103.2 | 106.8 | 99.5 | 103.7 | 99.8 | 90.6 | 90.5 | top, guide |  |
| 16 | Cuirass of the Broken Oath (278275) | 101.5 |  |  |  | 101.5 | 103.5 | 97.4 | 104.8 | 98.0 | 88.5 | 87.1 | top |  |
| 17 | Enchanted Thorium Breastplate (12618) | 100.0 |  |  |  | 100.0 | 103.2 | 95.9 | 100.2 | 96.0 | 87.3 | 87.2 | top, guide |  |
| 18 | Tunic of the Restless (278449) | 94.0 |  |  |  | 94.0 | 103.2 | 80.5 | 97.0 | 87.7 | 73.5 | 73.3 | top |  |
| 19 | Justice Tunic (280934) | 96.8 |  |  | 1.4 | 98.2 | 101.2 | 98.8 | 96.3 | 95.3 | 96.6 | 95.1 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 20 | Breastplate of Valor (16730) | 92.0 |  |  | 3.4 | 95.3 | 99.2 | 91.6 | 94.4 | 89.2 | 88.4 | 88.3 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Ursa's Embrace (21322) | 92.6 |  |  |  | 92.6 | 95.1 | 87.8 | 97.7 | 89.5 | 72.0 | 71.8 | top |  |
| 23 | Soulforge Breastplate (226973) | 89.1 |  |  | 4.5 | 93.6 | 97.3 | 94.0 | 92.3 | 91.4 | 92.2 | 91.0 | top |  |
| 25 | Exalted Harness of the Defender (14975, suffix 990600) | 93.0 |  |  |  | 93.0 | 96.2 | 89.8 | 93.4 | 89.8 | 81.7 | 81.7 | top |  |
| 26 | Dreambound Husk (278429) | 92.2 |  |  |  | 92.2 | 94.2 | 85.2 | 96.7 | 89.7 | 70.8 | 70.6 | top |  |
| 29 | General's Ceremonial Plate (12970) | 89.3 |  |  |  | 89.3 | 93.0 | 86.8 | 85.9 | 83.0 | 87.0 | 87.0 | top |  |
| 33 | Aerieguard Breastplate (278296) | 90.2 |  |  |  | 90.2 | 91.5 | 90.0 | 87.8 | 86.0 | 88.0 | 85.8 | top |  |
| 39 | Soulforge Embrace (226984) | 82.3 |  |  | 4.5 | 86.8 | 89.3 | 85.8 | 84.5 | 82.5 | 84.5 | 83.4 | set partner |  |
| 44 | Lightforge Breastplate (16726) | 77.1 |  |  | 5.6 | 82.7 | 85.0 | 82.2 | 80.8 | 79.2 | 81.0 | 79.8 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Energized Chestplate (18312) | 79.4 |  |  |  | 79.4 | 82.2 | 78.0 | 77.1 | 75.2 | 77.5 | 76.8 | guide |  |
| 53 | Beaststalker's Tunic (16674) | 77.3 |  |  | 3.0 | 80.3 | 81.5 | 75.5 | 82.0 | 75.3 | 69.5 | 68.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Shadowcraft Tunic (16721) | 69.8 |  |  | 3.0 | 72.8 | 79.3 | 63.4 | 75.6 | 68.7 | 57.1 | 57.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Imperial Plate Chest (12422) | 65.0 |  |  | 9.5 | 74.5 | 77.7 | 73.0 | 72.4 | 70.2 | 72.8 | 72.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 64 | Blessed Plate Chest (250594) | 65.6 |  |  | 6.9 | 72.5 | 76.5 | 71.8 | 71.1 | 69.0 | 70.9 | 71.0 | set partner |  |
| 101 | Vest of Elements (16666) | 55.0 |  |  | 5.6 | 60.6 | 61.6 | 60.4 | 59.6 | 59.0 | 60.0 | 58.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Defias Enforcer's Chest (287020) | 58.3 |  |  |  | 58.3 | 59.9 | 53.1 | 60.7 | 54.1 | 47.5 | 47.4 | unvalued: set not in the sim |  |
| 156 | Stormshroud Armor (15056) | 39.2 |  |  | 1.4 | 40.6 | 43.5 | 41.0 | 44.9 | 44.2 | 34.4 | 34.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 168 | Dragonscale Breastplate (8367) | 40.0 |  |  |  | 40.0 | 41.0 | 39.5 | 39.5 | 36.3 | 38.0 | 38.0 | unvalued: unmodelled use |  |
| 183 | Wildheart Vest (16706) | 28.6 |  |  | 6.5 | 35.1 | 34.5 | 35.0 | 34.4 | 34.2 | 34.0 | 32.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 208 | Dreadmist Robe (16700) | 25.7 |  |  | 5.6 | 31.3 | 30.0 | 30.6 | 30.4 | 30.6 | 31.2 | 29.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 221 | Devout Robe (16690) | 23.8 |  |  | 5.6 | 29.4 | 28.1 | 29.2 | 28.7 | 28.9 | 28.6 | 26.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 223 | Magister's Robes (16688) | 23.4 |  |  | 5.6 | 28.9 | 27.4 | 29.1 | 28.4 | 28.9 | 28.4 | 26.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 295 | Twilight Cultist Robe (20407) | 6.1 |  |  |  | 6.1 | 6.5 | 6.1 | 6.0 | 5.7 | 6.0 | 6.0 | unvalued: set not in the sim |  |

## wrist (41 of 1970 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 74.7 |  |  |  | 74.7 | 82.9 | 68.1 | 74.5 | 73.2 | 64.3 | 64.3 | top, current | yes |
| 2 | Vambraces of Bound Spirit (278445) | 70.1 |  |  |  | 70.1 | 72.5 | 65.4 | 72.2 | 67.8 | 59.5 | 59.4 | top |  |
| 3 | Kindred Bands (278499) | 63.3 |  |  |  | 63.3 | 69.6 | 54.4 | 64.6 | 60.0 | 50.6 | 49.7 | top |  |
| 4 | Bracers of Borrowed Power (280211) | 63.9 |  |  |  | 63.9 | 65.9 | 61.2 | 64.0 | 60.3 | 58.5 | 57.9 | top |  |
| 5 | Nightwarden Bindings (278977) | 55.6 |  |  |  | 55.6 | 65.7 | 44.1 | 57.1 | 53.1 | 41.4 | 41.3 | top |  |
| 6 | Berserker Bracers (19578) | 52.1 |  |  |  | 52.1 | 54.4 | 49.5 | 52.1 | 48.6 | 47.4 | 47.4 | top |  |
| 7 | Soulforge Wristguards (226985) | 48.9 |  |  | 4.5 | 53.4 | 54.2 | 51.7 | 52.9 | 51.5 | 48.9 | 48.3 | top, guide |  |
| 8 | Stillwind's Bindings (278502) | 47.1 |  |  |  | 47.1 | 54.0 | 38.7 | 48.1 | 44.7 | 36.4 | 36.3 | top |  |
| 9 | Vigorsteel Vambraces (13951) | 50.3 |  |  |  | 50.3 | 53.6 | 46.1 | 49.6 | 47.0 | 45.0 | 45.0 | top, guide |  |
| 10 | Warder's Wristguards (250583) | 51.3 |  |  |  | 51.3 | 52.5 | 48.8 | 53.0 | 50.7 | 41.0 | 41.0 | top, guide |  |
| 11 | Astral Bindings (278300) | 45.5 |  |  |  | 45.5 | 51.0 | 42.3 | 47.9 | 45.4 | 36.7 | 37.9 | top |  |
| 12 | Bearclaw Bracers (278322) | 48.1 |  |  |  | 48.1 | 51.0 | 48.1 | 47.5 | 47.1 | 47.4 | 47.4 | top |  |
| 13 | Scarlet Forgemaster's Bindings (284091) | 49.2 |  |  |  | 49.2 | 50.8 | 46.3 | 49.7 | 45.7 | 43.4 | 43.3 | top |  |
| 14 | Bracers of Royal Authority (278549) | 45.3 |  |  |  | 45.3 | 50.6 | 41.9 | 43.9 | 42.9 | 42.5 | 42.5 | top |  |
| 15 | Sentinel's Wristguards (250582) | 48.9 |  |  |  | 48.9 | 49.9 | 46.2 | 50.5 | 48.0 | 38.6 | 38.5 | top |  |
| 16 | Bracers of Valor (16735) | 44.2 |  |  | 3.4 | 47.5 | 49.0 | 45.4 | 47.4 | 45.1 | 42.9 | 42.8 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Iron-Wrought Cuffs (287023) | 45.5 |  |  |  | 45.5 | 46.5 | 43.5 | 47.5 | 45.0 | 35.1 | 35.1 | top, guide |  |
| 18 | Forest Stalker's Bracers (19587) | 44.9 |  |  |  | 44.9 | 46.0 | 40.5 | 47.1 | 41.6 | 35.7 | 35.5 | top |  |
| 19 | Gargantuan Wristguards (280010) | 40.4 |  |  |  | 40.4 | 46.9 | 35.8 | 39.0 | 38.5 | 36.5 | 36.5 | top, guide |  |
| 20 | Berserker Bracers (19580) | 44.5 |  |  |  | 44.5 | 46.5 | 42.3 | 44.5 | 41.5 | 40.5 | 40.4 | top |  |
| 21 | Spike Crested Bracers (280061) | 39.3 |  |  |  | 39.3 | 46.2 | 34.1 | 37.8 | 37.5 | 35.2 | 35.3 | top, guide |  |
| 22 | Soulforge Bracers (226970) | 40.4 |  |  | 4.5 | 44.9 | 46.1 | 44.2 | 43.8 | 43.0 | 44.0 | 43.4 | top, guide |  |
| 23 | Lightforge Bracers (16722) | 39.5 |  |  | 5.6 | 45.0 | 45.9 | 43.4 | 44.7 | 42.5 | 42.0 | 41.5 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Emberplate Armguards of the Monkey (11767, suffix 611) | 44.4 |  |  |  | 44.4 | 45.8 | 41.8 | 44.9 | 41.2 | 39.1 | 39.0 | top |  |
| 25 | Beaststalker's Bindings (16681) | 41.0 |  |  | 3.0 | 44.1 | 45.1 | 40.6 | 45.6 | 41.1 | 36.8 | 36.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Deepwell Armguards (278657) | 45.6 |  |  |  | 45.6 | 43.0 | 43.9 | 43.2 | 42.6 | 41.6 | 42.4 | top |  |
| 28 | Sky-Shorn Bracers (278473) | 43.2 |  |  |  | 43.2 | 43.0 | 40.4 | 44.8 | 40.5 | 36.0 | 35.0 | top |  |
| 29 | Black Steel Bindings (22205) | 42.5 |  |  |  | 42.5 | 44.2 | 40.3 | 42.5 | 39.6 | 38.5 | 38.5 | guide |  |
| 31 | Vambraces of Echoing Stone (279494) | 41.5 |  |  |  | 41.5 | 44.0 | 42.6 | 41.9 | 42.5 | 41.2 | 40.8 | top |  |
| 37 | Dawnbloom Bracers (278545) | 41.8 |  |  |  | 41.8 | 42.0 | 41.3 | 40.4 | 39.7 | 41.0 | 39.8 | top |  |
| 45 | Soulforge Bindings (226977) | 34.4 |  |  | 4.5 | 38.9 | 39.9 | 38.8 | 38.1 | 37.3 | 37.9 | 37.2 | set partner |  |
| 47 | Shadowcraft Bracers (16710) | 34.0 |  |  | 3.0 | 37.1 | 37.8 | 33.7 | 38.9 | 34.5 | 29.9 | 29.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Imperial Plate Bracers (12425) | 27.3 |  |  | 9.5 | 36.9 | 38.1 | 36.0 | 35.9 | 35.0 | 36.1 | 36.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 51 | Blessed Plate Bracers (250590) | 29.3 |  |  | 6.9 | 36.2 | 37.8 | 35.6 | 35.4 | 34.5 | 35.5 | 35.5 | guide |  |
| 66 | Blackmist Armguards (12966) | 29.4 |  |  |  | 29.4 | 35.7 | 23.4 | 28.2 | 27.7 | 24.6 | 24.7 | guide |  |
| 69 | Gordok Bracers of Power (18533) | 33.4 |  |  |  | 33.4 | 35.2 | 32.6 | 32.4 | 31.2 | 32.5 | 32.5 | guide |  |
| 92 | Bindings of Elements (16671) | 23.4 |  |  | 5.6 | 29.0 | 31.1 | 27.4 | 28.4 | 28.3 | 27.2 | 26.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Dreadmist Bracers (16703) | 15.2 |  |  | 5.6 | 20.8 | 20.2 | 20.2 | 20.2 | 20.2 | 20.3 | 19.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Devout Bracers (16697) | 11.7 |  |  | 5.6 | 17.2 | 17.0 | 17.1 | 16.9 | 16.9 | 16.7 | 16.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Wildheart Bracers (16714) | 9.4 |  |  | 6.5 | 15.9 | 15.0 | 16.3 | 15.8 | 15.9 | 15.8 | 14.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Magister's Bindings (16683) | 8.6 |  |  | 5.6 | 14.2 | 13.2 | 14.3 | 14.1 | 14.3 | 14.4 | 13.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (42 of 2331 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Suffocating Gauntlets (278418) | 91.8 |  |  |  | 91.8 | 92.6 | 88.8 | 97.9 | 87.7 | 69.0 | 68.9 | top |  |
| 2 | Justice Handguards (280938) | 84.9 |  |  | 8.4 | 93.3 | 95.0 | 91.0 | 93.3 | 91.0 | 84.7 | 83.5 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 3 | Justice Gauntlets (280925) | 75.2 |  |  | 4.0 | 79.2 | 88.0 | 73.0 | 76.9 | 76.5 | 73.9 | 73.0 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 4 | Heavy Thorium Gauntlets (279264) | 83.2 |  |  |  | 83.2 | 85.5 | 79.3 | 85.5 | 81.4 | 67.5 | 67.4 | top, guide |  |
| 5 | Soulforge Handguards (226990) | 77.8 |  |  | 4.5 | 82.2 | 84.0 | 78.2 | 85.0 | 80.8 | 70.6 | 69.7 | top, guide |  |
| 6 | Justice Handguards (273917) | 73.4 |  |  | 8.4 | 81.8 | 83.3 | 79.8 | 81.8 | 79.7 | 74.6 | 73.7 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 7 | Talons of the Iron Raven (279503) | 70.8 |  |  |  | 70.8 | 83.0 | 65.8 | 77.4 | 70.8 | 55.1 | 57.8 | top |  |
| 8 | Huntmaster's Gauntlets (278277) | 74.4 |  |  |  | 74.4 | 82.8 | 72.8 | 74.5 | 72.0 | 71.7 | 72.3 | top |  |
| 9 | Great-Horn Gauntlets (278537) | 70.8 |  |  |  | 70.8 | 81.4 | 65.7 | 69.5 | 69.5 | 66.0 | 66.0 | top |  |
| 10 | Gloves of Bitter Service (278464) | 66.0 |  |  |  | 66.0 | 78.1 | 57.0 | 69.2 | 66.8 | 48.8 | 49.8 | top |  |
| 11 | Warder's Gloves (250553) | 75.5 |  |  |  | 75.5 | 77.5 | 72.0 | 77.8 | 74.5 | 61.4 | 61.2 | top, guide |  |
| 12 | Deathbone Gauntlets (14622) | 68.5 |  |  | 7.4 | 75.9 | 76.3 | 73.2 | 77.7 | 74.7 | 63.1 | 62.2 | top, guide |  |
| 13 | Raider Gauntlets (272095) | 73.2 |  |  |  | 73.2 | 76.3 | 69.5 | 73.0 | 68.2 | 66.6 | 66.5 | top |  |
| 14 | Stronghold Gauntlets (12639) | 72.6 |  |  |  | 72.6 | 76.2 | 69.9 | 74.8 | 71.5 | 66.0 | 65.9 | top, guide |  |
| 15 | Chillhowl's Dominion (279493) | 73.2 |  |  |  | 73.2 | 76.1 | 70.8 | 73.5 | 70.2 | 64.5 | 64.5 | top |  |
| 16 | Justice Gauntlets (273909) | 64.7 |  |  | 4.0 | 68.7 | 76.0 | 63.5 | 66.7 | 66.3 | 64.3 | 63.5 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 17 | Octofinger Gauntlets (280086) | 67.5 |  |  |  | 67.5 | 74.5 | 59.8 | 68.2 | 65.3 | 56.9 | 56.9 | top |  |
| 18 | Sentinel's Gloves (250552) | 71.5 |  |  |  | 71.5 | 73.2 | 68.0 | 73.7 | 70.2 | 57.4 | 57.2 | top, guide |  |
| 19 | Stonegrip Gauntlets (13072) | 69.8 |  |  |  | 69.8 | 71.7 | 66.6 | 71.7 | 68.2 | 56.8 | 56.7 | top, guide |  |
| 20 | Legionmaster's Handgrips (278988) | 59.5 |  |  |  | 59.5 | 70.5 | 54.6 | 59.5 | 60.9 | 55.6 | 55.8 | top |  |
| 21 | Mourning Handguards (279257) | 68.5 |  |  |  | 68.5 | 68.7 | 63.5 | 70.0 | 63.9 | 58.1 | 56.9 | top |  |
| 22 | Longwatch Handguards (278205) | 65.4 |  |  |  | 65.4 | 66.6 | 62.4 | 70.0 | 63.4 | 53.1 | 52.0 | top |  |
| 23 | Venomclasp Gauntlets (278938) | 65.9 |  |  |  | 65.9 | 69.7 | 65.8 | 64.8 | 64.2 | 64.8 | 64.8 | top |  |
| 24 | Force Imbued Gauntlets (18383) | 66.7 | 0.9 |  |  | 67.7 | 69.7 | 65.2 | 68.3 | 65.3 | 58.1 | 58.0 | top, guide |  |
| 26 | Raider Gloves (272099) | 65.9 |  |  |  | 65.9 | 67.4 | 59.4 | 68.9 | 61.0 | 52.9 | 52.6 | top |  |
| 27 | Boneclenched Gauntlets (14525) | 66.3 |  |  |  | 66.3 | 68.5 | 63.5 | 67.0 | 64.0 | 56.7 | 56.6 | top |  |
| 33 | Gauntlets of Valor (16737) | 57.8 |  |  | 3.4 | 61.1 | 63.5 | 58.9 | 61.8 | 58.6 | 53.6 | 53.5 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Justice Gloves (280931) | 61.1 |  |  | 1.4 | 62.5 | 62.8 | 61.9 | 60.5 | 59.5 | 61.2 | 59.5 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 42 | Soulforge Gauntlets (226975) | 52.5 |  |  | 4.5 | 57.0 | 59.4 | 57.9 | 56.6 | 56.5 | 56.3 | 55.6 | guide |  |
| 57 | Justice Gloves (273913) | 52.5 |  |  | 1.4 | 53.9 | 54.1 | 53.4 | 52.2 | 51.3 | 52.9 | 51.4 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 63 | Imperial Plate Gauntlets (250589) | 40.7 |  |  | 9.5 | 50.2 | 52.1 | 49.1 | 48.9 | 47.5 | 49.1 | 49.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 65 | Blessed Plate Gauntlet (250588) | 43.1 |  |  | 6.9 | 50.0 | 52.1 | 48.9 | 48.6 | 47.5 | 48.9 | 48.9 | set partner |  |
| 70 | Beaststalker's Gloves (16676) | 47.2 |  |  | 3.0 | 50.4 | 50.8 | 47.4 | 51.6 | 47.4 | 43.0 | 42.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Soulforge Fists (226982) | 45.0 |  |  | 4.5 | 49.5 | 51.0 | 49.5 | 48.6 | 47.5 | 48.0 | 47.2 | set partner |  |
| 77 | Lightforge Gauntlets (16724) | 42.3 |  |  | 5.6 | 47.9 | 49.8 | 47.5 | 46.9 | 45.5 | 46.5 | 46.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Shadowcraft Gloves (16712) | 40.1 |  |  | 3.0 | 43.2 | 44.5 | 39.8 | 44.8 | 40.4 | 35.9 | 35.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Gauntlets of Elements (16672) | 31.2 |  |  | 5.6 | 36.9 | 43.0 | 33.0 | 36.2 | 36.5 | 32.8 | 32.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Dreadmist Wraps (16705) | 23.5 |  |  | 5.6 | 29.1 | 34.9 | 23.8 | 28.1 | 28.9 | 24.9 | 24.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Stormshroud Gloves (21278) | 20.4 |  |  | 1.4 | 21.9 | 29.3 | 18.6 | 22.1 | 23.8 | 18.6 | 18.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 202 | Magister's Gloves (16684) | 15.8 |  |  | 5.6 | 21.4 | 20.9 | 21.4 | 21.2 | 21.3 | 20.8 | 19.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 208 | Devout Gloves (16692) | 14.4 |  |  | 5.6 | 20.1 | 19.9 | 19.9 | 19.9 | 19.8 | 19.2 | 18.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 218 | Wildheart Gloves (16717) | 10.8 |  |  | 6.5 | 17.2 | 17.4 | 18.0 | 17.6 | 17.4 | 16.4 | 15.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (43 of 2164 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 92.2 |  |  |  | 92.2 | 93.2 | 83.6 | 99.2 | 89.4 | 65.5 | 65.1 | top |  |
| 2 | Rootbound Girdle (278240) | 85.6 |  |  |  | 85.6 | 94.7 | 78.0 | 85.3 | 83.7 | 73.5 | 73.5 | top |  |
| 3 | Primeval Beast Girdle (278393) | 90.7 |  |  |  | 90.7 | 93.2 | 87.8 | 92.0 | 88.8 | 79.5 | 78.7 | top |  |
| 4 | Belt of Fallen Kingdoms (278513) | 89.2 |  |  |  | 89.2 | 92.1 | 83.2 | 92.8 | 87.0 | 73.7 | 73.5 | top, current | yes |
| 5 | Lover's Guile (278965) | 66.8 |  |  |  | 66.8 | 75.5 | 55.6 | 68.2 | 63.1 | 52.2 | 52.1 | top |  |
| 6 | Blackmaw Chain Belt (280067) | 69.5 |  |  |  | 69.5 | 71.2 | 62.6 | 73.7 | 66.2 | 54.2 | 54.1 | top |  |
| 7 | Girdle of the Drowned (278424) | 65.7 |  |  |  | 65.7 | 73.7 | 60.0 | 63.8 | 63.5 | 61.0 | 60.1 | top |  |
| 8 | Shattering Star Girdle (278303) | 66.7 |  |  |  | 66.7 | 73.0 | 63.5 | 65.0 | 64.8 | 63.7 | 63.8 | top |  |
| 9 | Warder's Waistguard (250573) | 70.8 |  |  |  | 70.8 | 72.8 | 67.6 | 72.8 | 69.9 | 57.8 | 57.7 | top, guide |  |
| 10 | Deathbone Girdle (14620) | 63.9 |  |  | 7.4 | 71.2 | 71.5 | 68.5 | 72.7 | 70.0 | 59.6 | 58.8 | top, guide |  |
| 11 | Belt of Valor (16736) | 66.0 |  |  | 3.4 | 69.3 | 71.3 | 65.8 | 71.2 | 66.8 | 57.8 | 57.7 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Belt of Endless Marches (278256) | 67.0 |  |  |  | 67.0 | 67.2 | 62.0 | 70.3 | 62.6 | 54.0 | 52.6 | top |  |
| 13 | Handcrafted Mastersmith Girdle (13502) | 66.8 |  |  |  | 66.8 | 69.7 | 64.0 | 66.8 | 62.2 | 60.9 | 60.8 | top |  |
| 14 | Sentinel's Waistguard (250572) | 65.5 |  |  |  | 65.5 | 67.1 | 62.1 | 67.4 | 64.2 | 52.5 | 52.5 | top, guide |  |
| 15 | Soulforge Belt (226971) | 55.1 |  |  | 4.5 | 59.7 | 67.2 | 54.3 | 57.9 | 57.8 | 55.2 | 54.5 | top, guide |  |
| 16 | Soulforge Waistguard (226986) | 61.0 |  |  | 4.5 | 65.5 | 66.6 | 63.9 | 64.8 | 63.2 | 60.8 | 59.9 | top, guide |  |
| 17 | Brigam Girdle (13142) | 56.5 |  |  |  | 56.5 | 64.7 | 50.0 | 54.2 | 53.6 | 51.7 | 51.8 | top, guide |  |
| 18 | Redeemer's Waistcord (272405) | 61.0 |  |  |  | 61.0 | 64.2 | 60.4 | 59.8 | 59.4 | 60.0 | 60.0 | top |  |
| 19 | Moonsplitter Cord (278308) | 56.6 |  |  |  | 56.6 | 63.2 | 49.4 | 60.5 | 56.2 | 42.6 | 41.5 | top |  |
| 20 | Waistband of Ala'ro (278320) | 56.1 |  |  |  | 56.1 | 63.0 | 50.1 | 54.1 | 54.6 | 51.6 | 50.6 | top |  |
| 22 | Stonewall Girdle (11703) | 59.3 |  |  |  | 59.3 | 61.5 | 57.5 | 59.0 | 56.5 | 53.2 | 53.1 | top |  |
| 24 | Rainbow Girdle (13384) | 57.1 |  |  |  | 57.1 | 60.0 | 54.9 | 57.4 | 54.0 | 52.1 | 52.0 | top |  |
| 25 | Hyperion Girdle of the Monkey (10387, suffix 621) | 58.1 |  |  |  | 58.1 | 60.0 | 54.5 | 58.9 | 54.0 | 50.8 | 50.7 | top |  |
| 26 | Waistguard of Hidden Splendor (278916) | 56.4 |  |  |  | 56.4 | 59.8 | 59.1 | 57.0 | 58.0 | 56.2 | 55.6 | top |  |
| 27 | Waistguard of the Inexorable (278944) | 56.5 |  |  |  | 56.5 | 59.1 | 54.8 | 54.5 | 52.6 | 55.0 | 55.0 | top |  |
| 28 | Vindicator's Belt (272404) | 55.7 |  |  |  | 55.7 | 59.1 | 54.5 | 54.5 | 53.0 | 54.3 | 54.4 | top, guide |  |
| 30 | Officer's Waistguard (250571) | 55.7 |  |  |  | 55.7 | 57.8 | 52.6 | 55.8 | 51.8 | 50.0 | 50.0 | guide |  |
| 34 | Lightforge Belt (16723) | 46.1 |  |  | 5.6 | 51.8 | 55.5 | 49.0 | 50.4 | 50.0 | 49.2 | 48.1 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Soulforge Cord (226978) | 47.0 |  |  | 4.5 | 51.5 | 52.9 | 51.9 | 50.8 | 50.3 | 50.4 | 49.5 | set partner |  |
| 44 | Defiler's Plate Girdle (20204) | 46.9 |  |  | 2.2 | 49.1 | 52.1 | 49.5 | 48.7 | 48.2 | 48.4 | 48.4 | set partner |  |
| 47 | Justicar's Waistguard (250575) | 49.1 |  |  |  | 49.1 | 51.8 | 47.9 | 47.9 | 46.6 | 47.9 | 47.9 | guide |  |
| 55 | Clutchlord's Support (275626) | 48.0 |  |  |  | 48.0 | 49.8 | 46.1 | 46.0 | 44.6 | 46.7 | 46.7 | guide |  |
| 61 | Goregasher Support (275623) | 46.3 |  |  |  | 46.3 | 48.3 | 44.7 | 44.5 | 43.1 | 45.0 | 45.0 | guide |  |
| 65 | Blessed Plate Belt (250592) | 38.5 |  |  | 6.9 | 45.4 | 47.7 | 44.8 | 44.5 | 43.4 | 44.4 | 44.4 | set partner |  |
| 69 | Imperial Plate Belt (12424) | 35.5 |  |  | 9.5 | 45.0 | 46.8 | 44.0 | 43.9 | 42.6 | 44.1 | 44.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 81 | Shadowcraft Belt (16713) | 39.1 |  |  | 3.0 | 42.2 | 43.5 | 38.9 | 43.8 | 39.5 | 35.0 | 34.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Beaststalker's Belt (16680) | 37.8 |  |  | 3.0 | 40.9 | 41.4 | 38.9 | 41.9 | 38.6 | 35.5 | 34.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Defiler's Chain Girdle (20150) | 33.0 |  |  | 2.2 | 35.2 | 37.4 | 35.6 | 35.1 | 35.3 | 34.7 | 34.7 | set partner |  |
| 153 | Cord of Elements (16673) | 23.6 |  |  | 5.6 | 29.1 | 28.8 | 29.4 | 28.8 | 28.5 | 29.0 | 27.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Wildheart Belt (16716) | 18.5 |  |  | 6.5 | 25.0 | 24.1 | 24.9 | 24.4 | 24.5 | 24.4 | 23.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Dreadmist Belt (16702) | 18.3 |  |  | 5.6 | 23.9 | 23.4 | 23.7 | 23.6 | 23.8 | 23.6 | 22.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Magister's Belt (16685) | 14.1 |  |  | 5.6 | 19.6 | 18.1 | 19.8 | 19.4 | 19.8 | 19.8 | 18.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Devout Belt (16696) | 10.4 |  |  | 5.6 | 16.1 | 14.6 | 16.4 | 15.8 | 16.2 | 15.8 | 14.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (42 of 2633 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Legguards (280940) | 119.5 |  |  | 8.4 | 127.9 | 137.8 | 118.2 | 127.0 | 125.0 | 111.7 | 110.1 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Talusguard Legplates (278920) | 127.7 |  |  |  | 127.7 | 132.1 | 125.0 | 130.2 | 123.3 | 114.7 | 114.6 | top |  |
| 3 | Legguards of the Last Stand (278267) | 127.5 |  |  |  | 127.5 | 129.7 | 123.5 | 130.9 | 123.5 | 106.9 | 106.0 | top |  |
| 4 | Mortal King Legguards (278486) | 116.1 |  |  |  | 116.1 | 128.4 | 112.5 | 119.3 | 112.2 | 105.8 | 107.5 | top |  |
| 5 | Soulforge Legguards (226988) | 112.0 |  |  | 4.5 | 116.5 | 119.1 | 113.5 | 116.5 | 113.7 | 106.9 | 105.7 | top, guide |  |
| 6 | Justice Legguards (273916) | 101.7 |  |  | 8.4 | 110.1 | 118.4 | 101.8 | 109.4 | 107.8 | 96.0 | 94.6 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 7 | Legplates of Vigilance (22328) | 108.5 |  |  |  | 108.5 | 117.0 | 99.1 | 110.8 | 106.9 | 85.8 | 85.7 | top, guide |  |
| 8 | Outrider's Chain Leggings (22673) | 105.7 |  |  |  | 105.7 | 115.1 | 94.8 | 110.0 | 101.3 | 85.7 | 85.5 | top |  |
| 9 | Legplates of Predatory Instinct (278411) | 100.2 |  |  |  | 100.2 | 112.4 | 91.6 | 97.0 | 96.2 | 93.0 | 92.0 | top |  |
| 10 | Azerothium Legplates (279265) | 108.2 |  |  |  | 108.2 | 112.2 | 102.2 | 108.0 | 100.6 | 97.8 | 97.7 | top, guide |  |
| 11 | Legplates of the Eternal Guardian (11927) | 101.7 |  |  |  | 101.7 | 102.6 | 99.7 | 111.7 | 99.8 | 69.8 | 69.7 | top, guide |  |
| 12 | Cloudkeeper Legplates (14554) | 101.5 | 5.2 |  |  | 106.7 | 110.5 | 101.2 | 107.4 | 99.7 | 95.7 | 95.5 | top |  |
| 13 | Warmaster Legguards (12935) | 105.4 |  |  |  | 105.4 | 109.5 | 97.5 | 110.0 | 102.3 | 87.9 | 87.8 | top, guide |  |
| 14 | Outrider's Plate Legguards (22651) | 94.4 |  |  |  | 94.4 | 105.2 | 88.5 | 92.0 | 91.3 | 89.2 | 89.2 | top |  |
| 15 | Deathbone Legguards (14623) | 93.8 |  |  | 7.4 | 101.2 | 102.0 | 97.5 | 103.3 | 99.3 | 84.5 | 83.3 | top, guide |  |
| 16 | Enriched Thorium Leggings (250596) | 98.5 |  |  |  | 98.5 | 101.7 | 94.5 | 99.0 | 95.2 | 85.9 | 85.8 | top, guide |  |
| 17 | Prestor's Stride (278553) | 94.7 |  |  |  | 94.7 | 101.5 | 83.8 | 96.2 | 89.2 | 78.2 | 77.0 | top |  |
| 18 | Justice Leggings (280927) | 93.9 |  |  | 4.0 | 97.9 | 101.2 | 98.0 | 96.2 | 95.2 | 96.3 | 94.9 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 19 | Legplates of Valor (16732) | 93.3 |  |  | 3.4 | 96.7 | 101.2 | 93.7 | 95.8 | 91.2 | 93.3 | 93.2 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Wraithplate Leggings (18690) | 96.7 |  |  |  | 96.7 | 100.8 | 91.8 | 98.0 | 91.9 | 87.7 | 87.6 | top, guide |  |
| 21 | Greatbear Legguards (278958) | 93.7 |  |  |  | 93.7 | 100.6 | 86.1 | 99.0 | 91.5 | 73.2 | 74.3 | top |  |
| 22 | Dusksong Dungarees (278294) | 90.5 |  |  |  | 90.5 | 98.1 | 84.8 | 96.5 | 86.5 | 75.1 | 76.4 | top |  |
| 25 | Magically Fortified Legguards (284261) | 92.0 |  |  |  | 92.0 | 95.2 | 88.5 | 91.4 | 88.3 | 82.8 | 82.8 | top, guide |  |
| 26 | Justice Legplates (280933) | 88.8 |  |  | 1.4 | 90.2 | 93.2 | 90.8 | 88.7 | 87.8 | 88.2 | 86.8 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 27 | Enchanted Thorium Leggings (12619) | 88.7 |  |  |  | 88.7 | 91.7 | 85.1 | 89.0 | 85.2 | 77.3 | 77.3 | guide |  |
| 36 | Justice Leggings (273908) | 79.5 |  |  | 4.0 | 83.5 | 86.3 | 83.7 | 82.0 | 81.3 | 82.2 | 81.0 | unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 40 | Lightforge Legplates (16728) | 76.3 |  |  | 5.6 | 81.9 | 82.3 | 78.8 | 81.7 | 76.7 | 75.5 | 74.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Soulforge Legplates (226972) | 74.5 |  |  | 4.5 | 79.0 | 81.0 | 78.0 | 76.9 | 75.2 | 77.4 | 76.1 | set partner |  |
| 46 | Justice Legplates (273912) | 75.8 |  |  | 1.4 | 77.1 | 79.8 | 77.8 | 76.0 | 75.3 | 75.5 | 74.4 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 51 | Beaststalker's Pants (16678) | 70.5 |  |  | 3.0 | 73.6 | 74.9 | 68.8 | 76.9 | 69.0 | 60.7 | 59.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Blessed Plate Leggings (250591) | 66.2 |  |  | 6.9 | 73.0 | 76.2 | 71.3 | 71.0 | 69.2 | 71.3 | 71.4 | set partner |  |
| 59 | Krol'dok Warplate Legplates (287013) | 72.2 |  |  |  | 72.2 | 74.2 | 69.0 | 73.0 | 69.8 | 61.4 | 61.3 | guide: set not in the sim |  |
| 60 | Soulforge Leggings (226980) | 67.3 |  |  | 4.5 | 71.9 | 73.8 | 71.6 | 70.2 | 68.6 | 69.9 | 68.8 | set partner |  |
| 64 | Imperial Plate Leggings (12429) | 61.0 |  |  | 9.5 | 70.5 | 73.3 | 68.8 | 68.4 | 66.3 | 68.8 | 68.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 83 | Shadowcraft Pants (16709) | 61.1 |  |  | 3.0 | 64.2 | 65.7 | 58.6 | 67.2 | 59.9 | 51.7 | 51.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Defias Enforcer's Legguards (276746) | 47.9 |  |  |  | 47.9 | 55.0 | 39.5 | 50.2 | 45.5 | 35.0 | 35.0 | unvalued: set not in the sim |  |
| 152 | Kilt of Elements (16668) | 39.5 |  |  | 5.6 | 45.1 | 46.2 | 45.6 | 45.0 | 44.3 | 44.2 | 43.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Stormshroud Pants (15057) | 37.2 |  |  | 1.4 | 38.6 | 41.5 | 39.0 | 43.0 | 42.4 | 32.5 | 32.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 181 | Wildheart Kilt (16719) | 32.6 |  |  | 6.5 | 39.2 | 39.5 | 38.5 | 38.4 | 38.0 | 38.0 | 37.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Magister's Leggings (16687) | 28.0 |  |  | 5.6 | 33.6 | 38.7 | 29.1 | 32.8 | 33.6 | 29.4 | 28.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 204 | Dreadmist Leggings (16699) | 26.8 |  |  | 5.6 | 32.5 | 32.5 | 31.9 | 31.9 | 31.8 | 31.2 | 30.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 220 | Devout Skirt (16694) | 21.9 |  |  | 5.6 | 27.4 | 27.1 | 27.2 | 27.1 | 27.1 | 26.4 | 25.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (44 of 2207 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Monolith Sabatons (278439) | 95.1 |  |  |  | 95.1 | 103.4 | 87.1 | 96.6 | 92.2 | 77.3 | 77.3 | top, current | yes |
| 2 | Justice Sabatons (280939) | 88.0 |  |  | 8.4 | 96.4 | 102.2 | 93.8 | 97.2 | 94.0 | 88.1 | 88.0 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Justice Sabatons (273919) | 78.0 |  |  | 8.4 | 86.5 | 91.5 | 84.2 | 87.4 | 84.5 | 78.5 | 78.5 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 4 | Boots of Emerald Lightning (278444) | 77.2 |  |  |  | 77.2 | 84.4 | 67.1 | 78.7 | 73.5 | 62.4 | 60.9 | top |  |
| 5 | Rootbreaker Boots (278214) | 78.7 |  |  |  | 78.7 | 81.8 | 74.8 | 79.0 | 73.2 | 70.8 | 70.7 | top |  |
| 6 | Earthshaker Sabatons (278961) | 70.6 |  |  |  | 70.6 | 80.5 | 68.5 | 70.8 | 67.5 | 67.7 | 69.4 | top |  |
| 7 | Justice Greaves (280926) | 72.6 |  |  | 4.0 | 76.6 | 80.2 | 77.3 | 75.8 | 75.2 | 75.5 | 74.7 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 8 | Soulforge Sabatons (226991) | 73.0 |  |  | 4.5 | 77.5 | 78.9 | 75.0 | 76.0 | 74.1 | 72.5 | 71.5 | top, guide |  |
| 9 | Shalehusk Boots (11787) | 75.8 |  |  |  | 75.8 | 78.7 | 71.0 | 78.2 | 73.2 | 64.3 | 64.3 | top |  |
| 10 | Depleted Thorium Sabatons (279263) | 74.7 |  |  |  | 74.7 | 78.7 | 72.8 | 72.7 | 70.8 | 72.8 | 72.8 | top, guide |  |
| 11 | Deathbone Sabatons (14621) | 69.2 |  |  | 7.4 | 76.5 | 76.8 | 74.2 | 78.4 | 75.4 | 63.8 | 62.7 | top, guide |  |
| 12 | Pulsewalker Boots (278919) | 73.2 |  |  |  | 73.2 | 75.8 | 69.2 | 76.5 | 70.2 | 61.8 | 61.6 | top |  |
| 13 | Ashleaf Treads (278409) | 67.0 |  |  |  | 67.0 | 75.3 | 57.1 | 67.2 | 66.0 | 52.2 | 52.2 | top |  |
| 14 | Broodweaver's Sabatons (279496) | 72.8 |  |  |  | 72.8 | 75.2 | 72.1 | 71.0 | 69.5 | 71.2 | 70.3 | top |  |
| 15 | Grimy Metal Boots (18521) | 71.5 |  |  |  | 71.5 | 74.8 | 68.0 | 72.7 | 68.4 | 63.2 | 63.2 | top |  |
| 16 | Warder's Sabatons (250563) | 71.0 |  |  |  | 71.0 | 73.2 | 68.2 | 72.7 | 69.8 | 59.1 | 59.1 | top, guide |  |
| 17 | Defiler's Plate Greaves (20208) | 67.8 |  |  | 2.2 | 70.0 | 72.8 | 66.7 | 70.3 | 65.4 | 63.3 | 63.2 | top |  |
| 18 | Stillwater Striders (278930) | 68.2 |  |  |  | 68.2 | 70.4 | 63.5 | 71.9 | 65.5 | 56.1 | 55.9 | top |  |
| 19 | Boots of Valor (16734) | 66.0 |  |  | 3.4 | 69.3 | 71.7 | 66.2 | 68.8 | 65.4 | 63.3 | 63.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Ribsteel Footguards (13259) | 69.1 |  |  |  | 69.1 | 71.7 | 65.5 | 68.6 | 64.2 | 63.1 | 63.0 | top |  |
| 21 | Justice Treads (280932) | 69.8 |  |  | 1.4 | 71.1 | 70.8 | 71.0 | 70.5 | 68.8 | 68.8 | 67.0 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 22 | Direclaw Greaves (278459) | 66.7 |  |  |  | 66.7 | 71.0 | 68.2 | 67.0 | 66.0 | 65.7 | 65.1 | top |  |
| 23 | Boots of Hidden Tracks (278503) | 67.2 |  |  |  | 67.2 | 68.5 | 60.5 | 70.8 | 62.1 | 52.9 | 52.6 | top |  |
| 24 | Ash Covered Boots (18716) | 65.0 |  |  |  | 65.0 | 66.2 | 58.2 | 69.7 | 63.0 | 48.2 | 48.0 | top |  |
| 25 | Justice Greaves (273911) | 60.9 |  |  | 4.0 | 64.9 | 68.0 | 65.7 | 64.5 | 64.0 | 64.0 | 63.5 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 31 | Soulforge Warboots (226974) | 60.9 |  |  | 4.5 | 65.4 | 65.1 | 64.0 | 64.2 | 61.8 | 63.0 | 61.5 | top, guide |  |
| 32 | Sapphiron's Scale Boots (13070) | 62.5 |  |  |  | 62.5 | 65.0 | 59.5 | 62.2 | 58.1 | 57.1 | 57.0 | guide |  |
| 33 | Master Cannoneer Boots (13381) | 62.5 |  |  |  | 62.5 | 64.1 | 61.0 | 63.5 | 58.2 | 54.6 | 54.6 | guide |  |
| 37 | Beaststalker's Boots (16675) | 58.2 |  |  | 3.0 | 61.3 | 62.5 | 56.8 | 63.5 | 57.1 | 51.0 | 50.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Lightforge Boots (16725) | 52.5 |  |  | 5.6 | 58.1 | 60.5 | 56.6 | 56.4 | 54.6 | 56.4 | 56.4 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Justice Treads (273915) | 58.7 |  |  | 1.4 | 60.0 | 59.4 | 60.1 | 59.8 | 58.2 | 58.0 | 56.3 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 47 | Defiler's Chain Greaves (20154) | 57.1 |  |  | 2.2 | 59.3 | 60.0 | 55.4 | 60.1 | 55.4 | 51.6 | 51.0 | set partner |  |
| 60 | Soulforge Treads (226983) | 51.9 |  |  | 4.5 | 56.4 | 56.8 | 56.0 | 55.5 | 53.6 | 54.1 | 52.9 | set partner |  |
| 62 | Imperial Plate Boots (12426) | 44.7 |  |  | 9.5 | 54.2 | 56.4 | 53.0 | 52.8 | 51.2 | 53.0 | 53.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 63 | Entrenching Boots (22270) | 55.0 |  |  |  | 55.0 | 56.4 | 53.8 | 54.6 | 52.9 | 50.3 | 49.6 | guide |  |
| 64 | Shadowcraft Boots (16711) | 50.4 |  |  | 3.0 | 53.5 | 56.3 | 47.4 | 55.8 | 50.0 | 42.4 | 42.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Blessed Plate Boots (250587) | 40.1 |  |  | 6.9 | 47.0 | 49.4 | 46.4 | 46.0 | 44.8 | 46.0 | 46.0 | set partner |  |
| 94 | Boots of Elements (16670) | 40.0 |  |  | 5.6 | 45.6 | 48.0 | 44.5 | 47.1 | 44.0 | 40.5 | 40.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Dreadmist Sandals (16704) | 25.3 |  |  | 5.6 | 30.9 | 31.2 | 29.8 | 30.0 | 29.8 | 29.9 | 29.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 194 | Wildheart Boots (16715) | 20.6 |  |  | 6.5 | 27.1 | 27.3 | 26.9 | 26.6 | 26.4 | 26.1 | 25.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Defias Enforcer's Prowlers (287021) | 25.4 |  |  |  | 25.4 | 26.2 | 23.8 | 24.1 | 23.6 | 24.5 | 24.5 | unvalued: set not in the sim |  |
| 220 | Magister's Boots (16682) | 16.6 |  |  | 5.6 | 22.2 | 21.8 | 22.2 | 22.0 | 22.1 | 21.5 | 20.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 227 | Devout Sandals (16691) | 15.2 |  |  | 5.6 | 20.9 | 20.6 | 20.7 | 20.6 | 20.5 | 20.1 | 19.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 236 | Stormcloth Boots (10039) | 17.2 |  |  |  | 17.2 | 17.9 | 16.2 | 16.6 | 16.3 | 16.7 | 16.7 | unvalued: set not in the sim |  |

## finger (39 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 42.0 |  |  |  | 42.0 | 51.5 | 31.4 | 42.6 | 40.4 | 30.6 | 30.6 | top |  |
| 2 | The Uncertain Circle (278945) | 45.9 |  |  |  | 45.9 | 51.3 | 40.9 | 49.9 | 43.6 | 35.5 | 36.6 | top |  |
| 3 | Basaltus' Seal (278269) | 48.7 |  |  |  | 48.7 | 50.2 | 46.5 | 49.0 | 48.2 | 45.7 | 45.6 | top, current | yes |
| 4 | Band of Fallen Ambition (280212) | 36.6 |  |  |  | 36.6 | 47.1 | 26.3 | 38.1 | 35.8 | 24.6 | 24.6 | top |  |
| 5 | Warden's Signet of Vigilance (275984) | 41.5 |  |  |  | 41.5 | 46.9 | 38.0 | 45.0 | 42.4 | 30.6 | 31.9 | top, guide |  |
| 6 | Watcher's Signet of Vigilance (275980) | 39.8 |  |  |  | 39.8 | 45.1 | 36.4 | 43.2 | 40.7 | 28.8 | 30.1 | top |  |
| 7 | Nordrassil's Ward (279518) | 43.2 |  |  |  | 43.2 | 43.8 | 39.9 | 44.7 | 42.6 | 33.0 | 33.0 | top, current | yes |
| 8 | Drakeclaw Band of Eluding (10795, suffix 1769) | 39.0 |  |  |  | 39.0 | 39.4 | 34.0 | 44.3 | 39.2 | 23.8 | 23.7 | top, guide |  |
| 9 | Cutthroat's Signet (272408) | 35.3 |  |  |  | 35.3 | 41.8 | 27.2 | 36.5 | 33.6 | 25.2 | 25.2 | top, guide |  |
| 10 | Tracker's Signet of Vigilance (275975) | 35.5 |  |  |  | 35.5 | 40.9 | 32.6 | 38.9 | 36.5 | 25.9 | 27.1 | top |  |
| 11 | Purified Loop (278927) | 39.0 |  |  |  | 39.0 | 39.2 | 36.7 | 40.5 | 39.2 | 31.2 | 30.6 | top |  |
| 12 | Ring of Root and Star (278506) | 31.7 |  |  |  | 31.7 | 37.9 | 29.1 | 34.1 | 32.1 | 25.4 | 26.8 | top |  |
| 13 | Ring of Awareness (272409) | 32.5 |  |  |  | 32.5 | 32.6 | 29.8 | 35.0 | 33.1 | 21.6 | 21.4 | top, guide |  |
| 14 | Prismatic Band of Eluding (12017, suffix 1772) | 30.9 |  |  |  | 30.9 | 31.4 | 26.6 | 35.0 | 30.4 | 20.0 | 19.9 | top |  |
| 15 | Initiate's Signet of Vigilance (275971) | 29.6 |  |  |  | 29.6 | 34.9 | 27.1 | 32.8 | 30.6 | 21.1 | 22.4 | top |  |
| 16 | Band of the Bound Wyrm (278395) | 25.5 |  |  |  | 25.5 | 34.3 | 18.6 | 24.6 | 25.8 | 20.6 | 20.7 | top |  |
| 17 | Nighthunt Signet (278547) | 33.0 |  |  |  | 33.0 | 33.5 | 30.6 | 34.0 | 31.6 | 28.5 | 27.9 | top |  |
| 18 | Signet of Darkhallow (278981) | 26.4 |  |  |  | 26.4 | 33.9 | 20.4 | 25.9 | 27.4 | 22.6 | 22.1 | top |  |
| 19 | Jungle Ring of Eluding (12016, suffix 1771) | 29.4 |  |  |  | 29.4 | 29.9 | 25.2 | 33.4 | 29.1 | 19.0 | 18.9 | top |  |
| 20 | Innervating Band (18701) | 30.2 |  |  |  | 30.2 | 30.6 | 26.6 | 32.0 | 27.9 | 23.1 | 23.0 | top |  |
| 21 | Dark Iron Ring of Eluding (11945, suffix 1766) | 27.9 |  |  |  | 27.9 | 28.5 | 24.0 | 31.7 | 27.7 | 18.0 | 17.9 | top |  |
| 22 | Arctic Ring of Eluding (12014, suffix 1766) | 27.9 |  |  |  | 27.9 | 28.5 | 24.0 | 31.7 | 27.7 | 18.0 | 17.9 | top |  |
| 24 | Band of the Steadfast Hero (22331) | 29.4 |  |  |  | 29.4 | 29.4 | 26.8 | 30.9 | 29.4 | 20.6 | 20.6 | top, guide |  |
| 25 | Ezra's Seal of Authenticity (276396) | 29.1 |  |  |  | 29.1 | 29.6 | 25.9 | 30.7 | 28.9 | 21.8 | 21.7 | top, guide |  |
| 26 | Warden's Signet of Ferocity (275981) | 23.3 |  |  |  | 23.3 | 29.8 | 17.1 | 21.9 | 22.6 | 19.1 | 19.2 | guide |  |
| 27 | Don Julio's Band (19325) | 22.1 |  |  |  | 22.1 | 29.3 | 17.9 | 21.9 | 23.8 | 18.7 | 18.8 | guide |  |
| 29 | Myrmidon's Signet (2246) | 28.5 |  |  |  | 28.5 | 29.1 | 25.4 | 28.4 | 26.3 | 24.7 | 24.6 | top |  |
| 30 | Rune Band of Wizardry (22339) | 21.6 |  |  |  | 21.6 | 28.6 | 16.4 | 21.0 | 21.8 | 17.9 | 17.9 | guide |  |
| 50 | Warden's Signet of Brilliance (275982) | 24.9 |  |  |  | 24.9 | 26.9 | 25.2 | 25.2 | 26.2 | 24.8 | 24.8 | top, guide |  |
| 54 | Venomvessel Ring (280015) | 17.9 |  |  |  | 17.9 | 24.9 | 11.9 | 17.0 | 17.9 | 13.6 | 13.7 | guide |  |
| 56 | Naglering (11669) | 25.4 | -2.4 |  |  | 23.0 | 23.1 | 21.1 | 23.9 | 22.7 | 16.6 | 16.6 | guide |  |
| 57 | Band of Flesh (13373) | 23.4 |  |  |  | 23.4 | 23.9 | 21.2 | 22.7 | 21.5 | 21.4 | 21.3 | guide |  |
| 58 | Watcher's Signet of Brilliance (275977) | 21.9 |  |  |  | 21.9 | 23.8 | 22.5 | 22.4 | 23.4 | 21.9 | 21.9 | top |  |
| 63 | Sawyer Family Seal (276333) | 19.4 |  |  |  | 19.4 | 20.3 | 18.9 | 18.3 | 18.6 | 21.9 | 21.9 | top |  |
| 64 | Ouroboros Ring (260216) | 20.9 |  |  |  | 20.9 | 21.6 | 19.6 | 19.9 | 19.3 | 20.2 | 20.2 | guide |  |
| 65 | Don Mauricio's Band of Domination (22433) | 19.6 |  |  |  | 19.6 | 21.2 | 20.2 | 20.1 | 21.1 | 19.6 | 19.7 | guide |  |
| 66 | Blackstone Ring (17713) | 14.8 |  |  |  | 14.8 | 21.1 | 9.4 | 13.9 | 14.8 | 10.9 | 11.1 | guide |  |
| 80 | Blood of the Martyr (17045) | 16.4 |  |  |  | 16.4 | 16.1 | 15.8 | 15.9 | 16.1 | 16.1 | 15.4 | guide |  |
| 164 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (61 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 36.2 |  |  |  | 36.2 | 36.8 | 32.0 | 42.3 | 38.0 | 21.1 | 20.9 | top, current | yes |
| 2 | Frostwolf Insignia Rank 6 (17909) | 35.3 |  |  |  | 35.3 | 36.0 | 29.9 | 40.6 | 36.3 | 21.7 | 21.6 | top, current: unmodelled use | yes |
| 3 | Seed of Eternity (278208) | 32.9 |  |  |  | 32.9 | 32.7 | 30.0 | 35.7 | 33.7 | 20.8 | 20.7 | top |  |
| 4 | Defender's Grip Stabilizer (272440) | 31.1 |  |  |  | 31.1 | 30.7 | 28.4 | 35.5 | 33.1 | 15.7 | 15.6 | top, guide |  |
| 5 | The Lion Horn of Stormwind (14557) | 19.1 |  |  |  | 19.1 | 18.9 | 17.5 | 21.9 | 20.4 | 9.7 | 9.6 | top, guide |  |
| 6 | Smotts' Compass (4130) | 17.6 |  |  |  | 17.6 | 18.0 | 14.9 | 20.3 | 18.1 | 10.8 | 10.8 | top, guide |  |
| 7 | Mark of Tyranny (13966) | 17.6 |  |  |  | 17.6 | 18.0 | 14.9 | 20.3 | 18.1 | 10.8 | 10.8 | top, guide |  |
| 8 | Frostwolf Insignia Rank 3 (17906) | 17.6 |  |  |  | 17.6 | 18.0 | 14.9 | 20.3 | 18.1 | 10.8 | 10.8 | top, unvalued: unmodelled use |  |
| 9 | Frostwolf Insignia Rank 4 (17907) | 17.6 |  |  |  | 17.6 | 18.0 | 14.9 | 20.3 | 18.1 | 10.8 | 10.8 | top, unvalued: unmodelled use |  |
| 10 | Frostwolf Insignia Rank 5 (17908) | 17.6 |  |  |  | 17.6 | 18.0 | 14.9 | 20.3 | 18.1 | 10.8 | 10.8 | top, unvalued: unmodelled use |  |
| 11 | Arena Grand Master (19024) | 17.6 |  |  |  | 17.6 | 18.0 | 14.9 | 20.3 | 18.1 | 10.8 | 10.8 | top, guide: unmodelled use |  |
| 12 | Prism of Duality (278304) | 8.9 | 1.8 |  |  | 10.8 | 18.1 | 5.1 | 10.2 | 11.3 | 6.6 | 6.7 | top |  |
| 13 | Chained Essence of Eranikus (10455) | 0.0 | 18.1 |  |  | 18.1 | 18.1 | 18.1 | 18.1 | 18.1 | 18.1 | 18.1 | top |  |
| 14 | The Hanging Thread (278939) | 17.9 |  |  |  | 17.9 | 17.5 | 16.9 | 17.8 | 15.5 | 15.9 | 15.9 | top |  |
| 15 | Demon's Blood (10779) | 15.6 |  |  |  | 15.6 | 14.7 | 14.8 | 17.5 | 14.7 | 9.4 | 9.3 | top |  |
| 16 | Fingerbreaker Stamp (276743) | 14.3 |  |  |  | 14.3 | 14.2 | 13.2 | 16.4 | 15.2 | 7.2 | 7.2 | top |  |
| 17 | Adaptive Combat Assistant (272437) | 6.8 | 3.5 |  |  | 10.3 | 16.4 | 10.1 | 12.3 | 11.3 | 9.2 | 10.8 | top, guide |  |
| 18 | Darkmoon Card: Heroism (19287) | 0.0 | 16.3 |  |  | 16.3 | 16.3 | 16.3 | 16.3 | 16.3 | 16.3 | 16.3 | top |  |
| 19 | Smolderweb's Eye (13213) | 7.8 |  |  |  | 7.8 | 13.8 | 3.1 | 7.3 | 8.2 | 4.3 | 4.4 | top, guide |  |
| 20 | Weakness Analyzer (272438) | 10.3 | 1.4 |  |  | 11.8 | 12.8 | 11.8 | 12.0 | 12.1 | 11.6 | 11.6 | top |  |
| 21 | Blackhand's Breadth (13965) | 4.3 | 6.1 |  |  | 10.4 | 11.3 | 11.9 | 11.3 | 12.4 | 10.8 | 10.8 | top |  |
| 22 | Force of Will (11810) | 9.6 | 1.1 |  |  | 10.7 | 10.6 | 9.9 | 12.1 | 11.3 | 6.0 | 6.0 | top, guide |  |
| 23 | Shen'dralar Relic (277559) | 11.8 |  |  |  | 11.8 | 11.6 | 11.1 | 11.6 | 10.3 | 10.9 | 10.9 | top, guide |  |
| 25 | Relentless Raider's Seal (272060) | 11.1 |  |  |  | 11.1 | 11.1 | 10.3 | 10.7 | 9.9 | 10.4 | 10.4 | top |  |
| 27 | Defiler's Talisman (20072) | 10.8 |  |  |  | 10.8 | 10.9 | 9.7 | 10.1 | 9.9 | 10.4 | 10.4 | top, unvalued: unmodelled use |  |
| 29 | Briarwood Reed (12930) | 8.6 |  |  |  | 8.6 | 9.4 | 8.7 | 8.8 | 8.8 | 8.4 | 8.4 | guide |  |
| 31 | Defiler's Talisman (21115) | 9.0 |  |  |  | 9.0 | 9.1 | 8.1 | 8.3 | 8.2 | 8.7 | 8.7 | unvalued: unmodelled use |  |
| 32 | Ultra-Flash Shadow Reflector (18639) | 8.0 |  |  |  | 8.0 | 7.0 | 8.1 | 8.8 | 6.0 | 6.1 | 6.1 | unvalued: unmodelled use |  |
| 35 | Guardian Talisman (1490) | 8.1 |  |  |  | 8.1 | 8.2 | 7.3 | 7.5 | 7.5 | 7.8 | 7.8 | guide |  |
| 37 | Glimmering Mithril Insignia (10418) | 7.3 |  |  |  | 7.3 | 7.8 | 7.3 | 7.2 | 6.8 | 7.1 | 7.1 | unvalued: unmodelled use |  |
| 39 | Cannonball Runner (13382) | 3.7 |  |  |  | 3.7 | 6.8 | 1.4 | 3.5 | 4.0 | 2.0 | 2.0 | unvalued: unmodelled use |  |
| 48 | Smoking Heart of the Mountain (11811) | 3.2 |  |  |  | 3.2 | 2.9 | 3.4 | 3.5 | 2.5 | 2.6 | 2.6 | guide |  |
| 58 | Darkmoon Card: Maelstrom (19289) | 0.0 | 1.5 |  |  | 1.5 | 1.5 | 1.5 | 1.5 | 1.5 | 1.5 | 1.5 | guide |  |
| 67 | Heart of Noxxion (17744) | 0.8 |  |  |  | 0.8 | 0.7 | 0.8 | 0.8 | 0.8 | 0.8 | 0.8 | unvalued: unmodelled use |  |
| 70 | Ankh of Life (1713) | -0.2 |  |  |  | -0.2 | 0.1 | 0.1 | 0.1 | 0.0 | -0.6 | -0.6 | unvalued: unmodelled use |  |
| 72 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 109 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 113 | Heart of Wyrmthalak (22321) | 0.0 | -0.8 |  |  | -0.8 | -0.8 | -0.8 | -0.8 | -0.8 | -0.8 | -0.8 | guide |  |

## mainhand (35 of 664 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hand of Edward the Odd (2243) | 52.2 | -0.5 | -10.1 |  | 41.7 | 45.5 | 42.4 | 42.9 | 43.6 | 40.5 | 39.6 | top, guide |  |
| 2 | Blade of Necromancy (22332) | 41.4 |  |  |  | 41.4 | 45.4 | 41.4 | 42.2 | 42.5 | 40.5 | 40.6 | top, current | yes |
| 3 | Flurry Axe (871) | 0.0 | 27.9 | 5.5 |  | 33.5 | 33.5 | 33.5 | 33.5 | 33.5 | 33.5 | 33.5 | top, guide |  |
| 4 | Dimensional Blade of the Channeler (15219, suffix 990622) | 37.0 |  | -7.0 |  | 30.0 | 33.0 | 29.4 | 30.2 | 30.4 | 29.0 | 29.0 | top, guide |  |
| 5 | Rune Sword of the Channeler (15216, suffix 990606) | 30.9 |  | -15.8 |  | 15.1 | 17.6 | 14.6 | 15.2 | 15.3 | 14.2 | 14.2 | top |  |
| 6 | Bone Slicing Hatchet (18737) | 23.7 |  | -10.1 |  | 13.6 | 13.8 | 10.7 | 15.2 | 11.8 | 7.5 | 7.4 | top |  |
| 7 | Grave Scepter (15863) | 26.8 |  | -16.6 |  | 10.2 | 12.0 | 10.6 | 10.8 | 11.2 | 9.6 | 9.1 | top, guide |  |
| 8 | Swiftstrike Cudgel (11964) | 13.3 |  | -8.5 |  | 4.8 | 9.8 | 0.1 | 5.2 | 4.7 | -0.2 | -0.2 | top |  |
| 9 | The Jaw Breaker (22322) | 4.9 |  | 3.0 |  | 7.8 | 8.8 | 9.2 | 8.8 | 9.8 | 8.2 | 8.2 | top |  |
| 10 | Hanzo Sword (8190) | 0.0 | 2.1 | 6.8 |  | 8.9 | 8.9 | 8.9 | 8.9 | 8.9 | 8.9 | 8.9 | top |  |
| 11 | Masterwork Stormhammer (12794) | 0.0 | 4.6 | 1.4 |  | 6.0 | 6.0 | 6.0 | 6.0 | 6.0 | 6.0 | 6.0 | top |  |
| 12 | Eluvi'tor (284042) | -0.1 |  | 3.0 |  | 2.8 | 3.0 | 3.0 | 3.0 | 3.0 | 2.5 | 2.5 | top |  |
| 13 | Soul Breaker (13408) | 0.0 | 4.8 | -3.6 |  | 1.1 | 1.1 | 1.1 | 1.1 | 1.1 | 1.1 | 1.1 | top |  |
| 14 | Silent Fang (13953) | 0.0 |  | 0.6 |  | 0.6 | 0.6 | 0.6 | 0.6 | 0.6 | 0.6 | 0.6 | top, unvalued: unmodelled chance on hit |  |
| 15 | Quel'Serrar (18348) | 9.9 | 24.9 | -42.2 |  | -7.5 | -7.4 | -8.5 | -8.2 | -8.3 | -7.8 | -7.8 | top |  |
| 16 | Mirah's Song (15806) | 15.6 |  | -25.9 |  | -10.3 | -9.8 | -12.1 | -8.9 | -11.3 | -14.4 | -14.6 | top |  |
| 17 | Eventide Blade (278221) | 60.6 |  | -76.6 |  | -15.9 | -9.7 | -14.4 | -13.9 | -12.3 | -16.6 | -16.6 | top |  |
| 18 | Beastbreaker (278222) | 8.1 |  | -20.3 |  | -12.2 | -12.1 | -13.0 | -12.7 | -12.8 | -12.7 | -12.6 | top |  |
| 19 | Amalgamation Splitter (280207) | 28.8 |  | -43.3 |  | -14.6 | -14.2 | -18.0 | -12.9 | -16.8 | -21.2 | -21.3 | top |  |
| 20 | Riftbite (278665) | 0.0 |  | -15.7 |  | -15.7 | -15.7 | -15.7 | -15.7 | -15.7 | -15.7 | -15.7 | top |  |
| 25 | Greenhammer (279261) | 30.1 |  | -60.5 |  | -30.4 | -24.1 | -37.7 | -30.4 | -31.7 | -37.9 | -37.9 | guide |  |
| 29 | Fist of Stone (17733) | 9.8 |  | -37.9 |  | -28.0 | -27.9 | -28.9 | -28.6 | -28.8 | -28.5 | -28.5 | unvalued: unmodelled chance on hit |  |
| 34 | Iceblade Hacker (13952) | 0.0 | 53.0 | -85.0 |  | -32.0 | -32.0 | -32.0 | -32.0 | -32.0 | -32.0 | -32.0 | guide |  |
| 37 | Fist of Stone (17943) | 3.0 |  | -38.9 |  | -36.0 | -35.8 | -36.0 | -36.0 | -36.1 | -36.0 | -36.0 | unvalued: unmodelled chance on hit |  |
| 45 | Fist of the Damned (10804) | 4.8 |  | -45.3 |  | -40.5 | -40.5 | -40.9 | -39.9 | -40.2 | -42.9 | -42.9 | unvalued: unmodelled chance on hit |  |
| 48 | Mastersmith's Hammer (18048) | 55.5 |  | -106.0 |  | -50.5 | -40.5 | -56.0 | -50.7 | -49.5 | -54.9 | -54.9 | guide |  |
| 50 | Hammer of the Fallen Thane (227935) | 44.5 |  | -87.8 |  | -43.2 | -41.6 | -43.6 | -42.6 | -42.5 | -44.5 | -45.6 | guide: unmodelled chance on hit |  |
| 54 | Jang'thraze the Protector (9380) | 0.0 |  | -46.7 |  | -46.7 | -46.7 | -46.7 | -46.7 | -46.7 | -46.7 | -46.7 | unvalued: unmodelled use, chance on hit |  |
| 55 | Jang'thraze the Protector (11086) | 0.0 |  | -46.7 |  | -46.7 | -46.7 | -46.7 | -46.7 | -46.7 | -46.7 | -46.7 | unvalued: unmodelled use, chance on hit |  |
| 63 | Ironwood Blade (279259) | 20.3 |  | -77.0 |  | -56.6 | -50.2 | -62.5 | -57.9 | -57.1 | -60.5 | -60.5 | guide |  |
| 71 | Arbiter's Blade (11784) | 47.1 |  | -112.2 |  | -65.0 | -57.9 | -68.9 | -65.2 | -64.2 | -68.3 | -68.5 | guide |  |
| 82 | Elderwild Construction Hammer (281586) | 46.7 |  | -117.6 |  | -70.9 | -68.0 | -71.2 | -70.5 | -70.0 | -71.9 | -72.5 | guide |  |
| 111 | Serenity (12781) | 0.0 |  | -86.0 |  | -86.0 | -86.0 | -86.0 | -86.0 | -86.0 | -86.0 | -86.0 | unvalued: unmodelled chance on hit |  |
| 144 | Mass of McGowan (13006) | 11.6 |  | -118.0 |  | -106.3 | -106.0 | -107.4 | -107.0 | -107.2 | -106.8 | -106.8 | guide |  |
| 158 | Demonfork (12621) | 0.0 |  | -122.8 |  | -122.8 | -122.8 | -122.8 | -122.8 | -122.8 | -122.8 | -122.8 | unvalued: unmodelled chance on hit |  |

## offhand (50 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 276.8 |  |  |  | 276.8 | 297.3 | 273.6 | 269.1 | 263.3 | 277.9 | 277.2 | top, top shield, current | yes |
| 2 | Bulwark of Lost Seasons (278216) | 278.8 |  |  |  | 278.8 | 293.1 | 278.2 | 273.9 | 265.3 | 273.9 | 273.8 | top, top shield |  |
| 3 | Barrow Bastion (278992) | 276.9 |  |  |  | 276.9 | 290.6 | 273.6 | 274.4 | 264.4 | 267.0 | 266.9 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 254.1 |  |  |  | 254.1 | 268.9 | 256.1 | 247.8 | 242.2 | 258.4 | 258.4 | top, top shield, guide |  |
| 5 | The Immovable Object (19321) | 247.1 |  |  |  | 247.1 | 261.1 | 248.2 | 239.4 | 233.9 | 255.9 | 255.9 | top, top shield, guide |  |
| 6 | Draconian Deflector (12602) | 232.8 |  |  |  | 232.8 | 244.3 | 231.9 | 230.2 | 222.6 | 224.9 | 224.8 | top, top shield, guide |  |
| 7 | Barrier Shield (18499) | 230.7 |  |  |  | 230.7 | 241.9 | 233.6 | 230.5 | 218.6 | 226.5 | 226.5 | top, top shield, guide |  |
| 8 | Intricately Runed Shield (18696) | 228.5 |  |  |  | 228.5 | 241.8 | 230.0 | 221.8 | 216.7 | 236.8 | 236.8 | top, top shield, guide |  |
| 9 | Bloodfur Bulwark (280063) | 227.3 |  |  |  | 227.3 | 237.9 | 229.1 | 227.0 | 214.9 | 221.2 | 221.2 | top, top shield, guide |  |
| 10 | Darrowshire Strongguard (14002) | 222.4 |  |  |  | 222.4 | 234.1 | 222.5 | 218.1 | 211.3 | 220.4 | 220.4 | top, top shield, guide |  |
| 11 | Draconian Aegis of the Legion (22336) | 219.2 |  |  |  | 219.2 | 232.1 | 220.4 | 213.5 | 207.8 | 223.1 | 223.1 | top, guide |  |
| 12 | Avalanchion's Stony Hide (18673) | 217.5 |  |  |  | 217.5 | 229.6 | 217.9 | 210.8 | 205.4 | 223.4 | 223.4 | top, top shield |  |
| 13 | Raptorscale Bulwark (280014) | 216.7 |  |  |  | 216.7 | 229.2 | 216.7 | 213.1 | 205.6 | 217.2 | 217.2 | top |  |
| 14 | Skullflame Shield (1168) | 214.8 | 2.5 |  |  | 217.2 | 229.1 | 219.2 | 211.9 | 204.5 | 220.3 | 220.3 | top, guide |  |
| 15 | Petrified Bark Shield (18352) | 215.9 |  |  |  | 215.9 | 228.7 | 218.2 | 209.7 | 204.8 | 224.7 | 224.7 | top, top shield |  |
| 16 | Antique Bulwark (281637) | 217.6 |  |  |  | 217.6 | 228.3 | 216.4 | 214.4 | 207.5 | 211.4 | 211.4 | top |  |
| 17 | Observer's Shield (18485) | 210.4 |  |  |  | 210.4 | 226.5 | 207.2 | 204.2 | 199.8 | 210.8 | 209.9 | top, guide |  |
| 18 | Triumphant Shield of the Monkey (15687, suffix 614) | 213.1 |  |  |  | 213.1 | 224.2 | 211.7 | 208.9 | 200.7 | 211.8 | 211.8 | top |  |
| 19 | Sacred Protector (16998) | 213.3 |  |  |  | 213.3 | 223.9 | 213.9 | 206.8 | 201.3 | 217.0 | 216.3 | top, guide |  |
| 20 | Masterwork Shield of Blocking (10271, suffix 1678) | 215.7 |  |  |  | 215.7 | 223.7 | 218.4 | 222.8 | 203.6 | 194.0 | 194.0 | top |  |
| 21 | Hyperion Shield of Blocking (10367, suffix 1678) | 215.7 |  |  |  | 215.7 | 223.7 | 218.4 | 222.8 | 203.6 | 194.0 | 194.0 | top, top shield |  |
| 22 | Exalted Shield of Blocking (14982, suffix 1678) | 215.7 |  |  |  | 215.7 | 223.7 | 218.4 | 222.8 | 203.6 | 194.0 | 194.0 | top, top shield |  |
| 23 | Rattlecage Buckler (14528) | 211.8 |  |  |  | 211.8 | 222.2 | 213.3 | 206.2 | 199.9 | 215.1 | 214.2 | top |  |
| 25 | Argent Defender (13243) | 209.2 |  |  |  | 209.2 | 220.8 | 209.9 | 203.1 | 197.3 | 212.9 | 212.9 | top, guide |  |
| 26 | Plague Defiled Buckler (276456) | 208.8 |  |  |  | 208.8 | 220.7 | 209.8 | 203.1 | 197.6 | 212.3 | 212.3 | top |  |
| 27 | Dreadguard's Protector (18756) | 208.4 |  |  |  | 208.4 | 220.6 | 209.4 | 202.7 | 196.8 | 212.1 | 212.2 | top |  |
| 28 | Mercurial Guard of Blocking (10158, suffix 1678) | 212.6 |  |  |  | 212.6 | 220.3 | 215.3 | 219.8 | 200.6 | 190.8 | 190.8 | top |  |
| 30 | Garrett Family Crest (13083) | 206.6 |  |  |  | 206.6 | 218.2 | 207.8 | 202.3 | 195.3 | 207.8 | 207.6 | guide |  |
| 50 | Blackskull Shield (1169) | 184.2 |  |  |  | 184.2 | 199.8 | 184.9 | 181.1 | 174.9 | 185.7 | 187.1 | guide |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 26.1 |  |  |  | 26.1 | 26.4 | 23.1 | 27.1 | 24.1 | 20.8 | 20.7 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 26.1 |  |  |  | 26.1 | 26.4 | 23.1 | 27.1 | 24.1 | 20.8 | 20.7 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 26.1 |  |  |  | 26.1 | 26.4 | 23.1 | 27.1 | 24.1 | 20.8 | 20.7 | top held |  |
| 95 | Elegant Scepter of the Monkey (15940, suffix 611) | 23.8 |  |  |  | 23.8 | 24.1 | 21.0 | 24.6 | 21.9 | 18.9 | 18.9 | top held |  |
| 96 | Bonecaster's Star of the Monkey (15986, suffix 611) | 23.8 |  |  |  | 23.8 | 24.1 | 21.0 | 24.6 | 21.9 | 18.9 | 18.9 | top held |  |
| 97 | Astral Orb of the Monkey (15987, suffix 611) | 23.8 |  |  |  | 23.8 | 24.1 | 21.0 | 24.6 | 21.9 | 18.9 | 18.9 | top held |  |
| 98 | Resplendent Orb of the Monkey (15988, suffix 611) | 23.8 |  |  |  | 23.8 | 24.1 | 21.0 | 24.6 | 21.9 | 18.9 | 18.9 | top held |  |
| 99 | Mystical Orb of Agility (15938, suffix 212) | 20.6 |  |  |  | 20.6 | 20.9 | 18.1 | 22.8 | 19.1 | 14.2 | 14.2 | top held |  |
| 100 | Councillor's Scepter of Agility (15939, suffix 212) | 20.6 |  |  |  | 20.6 | 20.9 | 18.1 | 22.8 | 19.1 | 14.2 | 14.2 | top held |  |
| 100 | Councillor's Scepter of the Monkey (15939, suffix 608) | 21.4 |  |  |  | 21.4 | 21.6 | 18.9 | 22.2 | 19.7 | 17.1 | 16.9 | top held |  |
| 102 | Arachnidian Branch of Agility (15985, suffix 212) | 20.6 |  |  |  | 20.6 | 20.9 | 18.1 | 22.8 | 19.1 | 14.2 | 14.2 | top held |  |
| 102 | Arachnidian Branch of the Monkey (15985, suffix 608) | 21.4 |  |  |  | 21.4 | 21.6 | 18.9 | 22.2 | 19.7 | 17.1 | 16.9 | top held |  |
| 103 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 21.4 |  |  |  | 21.4 | 21.6 | 18.9 | 22.2 | 19.7 | 17.1 | 16.9 | top held |  |
| 105 | Tome of Knowledge (13385) | 21.4 |  |  |  | 21.4 | 21.1 | 19.4 | 22.1 | 20.1 | 17.6 | 16.9 | top held |  |
| 106 | Despair's End (278405) | 20.5 |  |  |  | 20.5 | 19.9 | 19.5 | 19.6 | 19.9 | 20.1 | 19.2 | top held |  |
| 107 | Tome of the Darkspear Prophecy (272087) | 20.3 |  |  |  | 20.3 | 20.1 | 18.9 | 19.2 | 19.3 | 19.8 | 19.3 | top held |  |
| 108 | Ancient Cornerstone Grimoire (17067) | 19.9 |  |  |  | 19.9 | 19.8 | 19.7 | 19.7 | 20.1 | 19.4 | 18.4 | top held, unvalued: unmodelled use |  |
| 131 | Furbolg Medicine Pouch (16768) | 9.0 |  |  |  | 9.0 | 9.1 | 8.1 | 8.3 | 8.2 | 8.7 | 8.7 | unvalued: unmodelled use |  |
| 135 | Book of the Dead (13353) | 7.8 |  |  |  | 7.8 | 6.5 | 7.7 | 7.5 | 7.8 | 7.5 | 6.4 | unvalued: unmodelled use |  |
| 148 | Testament of Hope (13315) | 3.4 |  |  |  | 3.4 | 3.8 | 3.5 | 3.5 | 3.5 | 3.1 | 3.1 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -22.1 |  |  |  | -22.1 | -22.6 | -18.9 | -24.1 | -20.1 | -15.8 | -15.9 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 24.2 |  |  |  | 24.2 | 25.9 | 24.9 | 23.1 | 23.9 | 30.2 | 30.2 | top, current | yes |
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

