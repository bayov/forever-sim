# Shortlist: warrior_protection_max_survival

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `de2019cd9d166a1b391f`, in 1s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.8% (below 8% hit), Defense 412.0 (below 440 Defense), miss+dodge+parry+block 62.4% (below uncrushable).

Final set: hit 7.9% (below 8% hit), Defense 405.0 (below 440 Defense), miss+dodge+parry+block 63.3% (below uncrushable).

Weights per point (the six largest):

- current: Dodge 11.4946, Parry 10.7720, MeleeHaste 5.0424, Hit 4.1011, Crit 1.3310, Block -1.2502
- below 8% hit: Hit 11.4404, Dodge 10.4901, Parry 10.4646, Expertise -4.5389, MeleeHaste -1.4693, Crit 1.3234
- above 8% hit: Dodge 10.8711, Parry 10.3729, MeleeHaste 5.1876, Crit 4.2866, Block 3.1214, Expertise -2.3767
- below 440 Defense: Dodge 10.1716, Parry 8.0541, MeleeHaste 5.9146, Expertise -3.4022, Hit 2.7691, Defense 1.0433
- above 440 Defense: Parry 16.7203, Dodge 15.1351, MeleeHaste 8.1922, Crit 2.5093, Defense 1.5553, Block 1.5118
- below uncrushable: Parry 13.0635, Dodge 11.3080, Crit 5.5160, MeleeHaste 4.3289, Expertise 2.6697, Hit 1.3785
- above uncrushable: Parry 13.3877, Dodge 12.7971, Crit 7.0461, MeleeHaste 6.2580, Hit 4.7076, Expertise 3.2153

## head (41 of 2022 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Helm of Wrath (16963) | 105.1 |  |  |  | 105.1 | 93.6 | 96.8 | 91.3 | 98.8 | 110.0 | 113.0 | top, current: Battlegear of Wrath: 3 piece bonus not modelled | yes |
| 2 | Greathelm of Glory (280910) | 91.5 |  |  | 5.4 | 96.9 | 83.2 | 87.5 | 80.2 | 93.2 | 105.7 | 109.0 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 3 | Helm of Glory (280904) | 83.1 |  |  | 4.0 | 87.2 | 73.1 | 86.0 | 77.8 | 83.3 | 93.5 | 98.7 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Faceguard of Heroism (226869) | 84.3 |  |  | 5.2 | 89.5 | 81.8 | 82.8 | 77.5 | 85.0 | 93.8 | 96.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Helm of the Unbreakable (278315) | 84.2 |  |  |  | 84.2 | 70.2 | 74.8 | 67.8 | 80.0 | 92.7 | 96.0 | top |  |
| 6 | Crown of the Crescent Hunt (278302) | 71.7 |  |  |  | 71.7 | 62.1 | 71.6 | 63.4 | 68.2 | 82.8 | 89.8 | top |  |
| 7 | Crown of Heroism (226860) | 73.9 |  |  | 5.2 | 79.0 | 70.0 | 75.8 | 67.3 | 71.8 | 85.3 | 88.3 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Vanguard Greathelm (279490) | 81.5 |  |  |  | 81.5 | 72.2 | 74.2 | 68.3 | 74.4 | 84.5 | 87.2 | top |  |
| 9 | Greathelm of the Colossus (278258) | 81.8 |  |  |  | 81.8 | 81.8 | 73.5 | 70.7 | 70.8 | 81.6 | 86.8 | top |  |
| 10 | Helm of Valor (16731) | 73.5 |  |  | 4.7 | 78.1 | 66.1 | 74.8 | 68.0 | 71.9 | 83.8 | 85.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Crown of the Blackmaw (278960) | 71.8 |  |  |  | 71.8 | 63.9 | 69.5 | 61.2 | 64.8 | 78.0 | 81.1 | top |  |
| 12 | Thaloruun, Crown of the Wild King (278488) | 55.8 |  |  |  | 55.8 | 41.1 | 61.4 | 48.2 | 59.8 | 75.0 | 80.1 | top |  |
| 13 | Helm of the Empty Vessel (278432) | 71.2 |  |  |  | 71.2 | 58.6 | 63.9 | 57.6 | 63.9 | 76.8 | 79.3 | top |  |
| 14 | Enchanted Thorium Helm (12620) | 72.7 |  |  |  | 72.7 | 66.4 | 67.2 | 62.5 | 69.2 | 76.6 | 78.8 | top, guide |  |
| 15 | Mask of the Dreadmother (278936) | 66.2 |  |  |  | 66.2 | 57.1 | 65.3 | 59.1 | 69.7 | 75.8 | 78.8 | top |  |
| 16 | Helm of Narv (2245) | 67.4 |  |  |  | 67.4 | 51.9 | 65.9 | 58.3 | 64.5 | 76.2 | 77.9 | top |  |
| 17 | Exalted Helmet of the Monkey (14979, suffix 638) | 65.5 |  |  |  | 65.5 | 50.5 | 66.0 | 57.5 | 62.0 | 74.9 | 77.0 | top |  |
| 18 | Outlaw's Collar (279253) | 56.6 |  |  |  | 56.6 | 40.9 | 61.0 | 48.1 | 57.4 | 72.7 | 76.7 | top, guide |  |
| 19 | Howling Peak Helm (279515) | 61.5 |  |  |  | 61.5 | 44.5 | 64.6 | 55.0 | 61.1 | 73.9 | 76.2 | top |  |
| 20 | Helm of Awareness (18313) | 71.5 |  |  |  | 71.5 | 62.3 | 65.8 | 60.6 | 71.7 | 72.3 | 76.1 | top |  |
| 21 | The Black Helm (276071) | 70.4 |  |  |  | 70.4 | 64.1 | 65.0 | 60.5 | 66.7 | 74.0 | 76.1 | top |  |
| 23 | Lightforge Helm (16727) | 65.3 |  |  | 2.0 | 67.4 | 57.5 | 64.7 | 58.8 | 61.5 | 72.1 | 73.8 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Helm of the Executioner (22411) | 69.4 |  |  |  | 69.4 | 72.7 | 59.1 | 57.9 | 57.1 | 67.2 | 73.4 | top, guide |  |
| 25 | Lionheart Helm (12640) | 57.9 |  |  |  | 57.9 | 69.4 | 55.8 | 49.4 | 48.8 | 62.4 | 73.3 | top, guide |  |
| 30 | Roostkeeper's Visage (278273) | 61.5 |  |  |  | 61.5 | 53.4 | 54.4 | 50.4 | 62.6 | 68.2 | 70.8 | top |  |
| 31 | Golem Skull Helm (11746) | 65.0 |  |  |  | 65.0 | 60.6 | 61.0 | 57.0 | 62.5 | 68.5 | 70.8 | top |  |
| 35 | Enriched Thorium Helm (250597) | 64.4 |  |  |  | 64.4 | 58.5 | 59.5 | 54.9 | 60.3 | 67.4 | 69.8 | top |  |
| 37 | Beaststalker's Cap (16677) | 53.8 |  |  | 3.2 | 57.1 | 43.0 | 58.2 | 50.5 | 55.6 | 66.5 | 68.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Stalwart Helm (250599) | 54.2 |  |  |  | 54.2 | 66.3 | 46.5 | 47.0 | 42.7 | 49.8 | 58.6 | top |  |
| 46 | Savage Gladiator Helm (11729) | 54.6 |  |  | 3.1 | 57.8 | 46.2 | 56.0 | 50.1 | 54.6 | 64.0 | 65.5 | set partner |  |
| 49 | Imperial Plate Helm (12427) | 54.1 |  |  | 6.4 | 60.5 | 54.8 | 56.7 | 53.1 | 54.5 | 62.1 | 63.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 54 | Shadowcraft Cap (16707) | 45.8 |  |  | 3.2 | 49.0 | 36.5 | 50.9 | 44.1 | 49.5 | 58.3 | 60.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Mask of the Unforgiven (13404) | 36.2 |  |  |  | 36.2 | 48.5 | 29.7 | 28.8 | 31.3 | 36.8 | 46.0 | guide |  |
| 117 | Coif of Elements (16667) | 35.3 |  |  | 2.0 | 37.4 | 33.2 | 34.5 | 32.0 | 33.0 | 38.1 | 39.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Defias Enforcer's Mask (287019) | 30.9 |  |  |  | 30.9 | 22.2 | 25.1 | 22.6 | 28.6 | 34.5 | 35.2 | guide: set not in the sim |  |
| 156 | Wildheart Cowl (16720) | 21.2 |  |  | 3.5 | 24.8 | 22.2 | 22.9 | 21.5 | 22.4 | 25.3 | 25.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Dreadmist Mask (16698) | 18.4 |  |  | 2.0 | 20.4 | 17.2 | 17.8 | 16.6 | 18.1 | 20.6 | 21.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Devout Crown (16693) | 16.4 |  |  | 2.0 | 18.4 | 15.4 | 16.0 | 14.9 | 16.2 | 18.6 | 19.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | Magister's Crown (16686) | 13.9 |  |  | 2.0 | 16.0 | 13.7 | 14.2 | 13.2 | 14.2 | 16.1 | 16.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Twilight Cultist Cowl (20408) | 4.3 |  |  |  | 4.3 | 3.9 | 4.2 | 3.8 | 3.6 | 4.5 | 4.5 | unvalued: set not in the sim |  |
| 228 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (42 of 532 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 36.0 |  |  |  | 36.0 | 32.9 | 32.5 | 30.8 | 40.2 | 37.4 | 39.8 | top, current | yes |
| 2 | Amulet of the Darkmoon (19491) | 28.5 |  |  |  | 28.5 | 19.7 | 32.3 | 27.1 | 31.6 | 37.0 | 38.5 | top, guide |  |
| 3 | Locket of Forbidden Love (279498) | 18.4 |  |  |  | 18.4 | 8.2 | 21.8 | 12.5 | 21.8 | 32.0 | 35.6 | top |  |
| 4 | Hunter's Trophy (278980) | 25.8 |  |  |  | 25.8 | 30.6 | 21.6 | 21.6 | 22.0 | 26.6 | 32.8 | top |  |
| 5 | Talisman of Evasion (13177) | 24.4 |  |  |  | 24.4 | 21.6 | 26.1 | 23.1 | 32.5 | 29.1 | 31.8 | top |  |
| 6 | Great Bear's Mark (278323) | 24.1 |  |  |  | 24.1 | 18.6 | 19.8 | 17.8 | 26.0 | 28.9 | 30.4 | top |  |
| 7 | Skywarden Pendant (278298) | 20.4 |  |  |  | 20.4 | 21.5 | 21.1 | 17.9 | 19.9 | 25.4 | 30.4 | top |  |
| 8 | Evil Eye Pendant (18381) | 19.7 |  |  |  | 19.7 | 15.3 | 23.9 | 19.9 | 26.1 | 27.7 | 29.5 | top |  |
| 9 | Scout's Medallion (19534) | 20.8 |  |  |  | 20.8 | 12.8 | 23.1 | 19.0 | 22.6 | 27.3 | 28.3 | top |  |
| 10 | Onyxia Tooth Pendant (18404) | 18.1 |  |  |  | 18.1 | 21.2 | 18.1 | 14.6 | 16.7 | 22.7 | 28.1 | top |  |
| 11 | Verek's Collar (11755) | 23.4 |  |  |  | 23.4 | 22.1 | 21.8 | 20.6 | 27.9 | 24.2 | 26.2 | top |  |
| 12 | Horn of Ve'han (275736) | 19.3 |  |  |  | 19.3 | 27.9 | 13.2 | 15.2 | 16.6 | 17.1 | 22.1 | top, guide |  |
| 13 | Artifact Seeker's Pendant (277202) | 22.6 |  |  |  | 22.6 | 17.1 | 22.6 | 20.0 | 22.9 | 26.4 | 27.2 | top |  |
| 14 | Gorget of Remorse (278475) | 21.4 |  |  |  | 21.4 | 18.6 | 15.5 | 14.8 | 19.8 | 24.0 | 26.8 | top |  |
| 15 | Prismatic Pendant of Eluding (12048, suffix 1772) | 18.8 |  |  |  | 18.8 | 14.2 | 20.6 | 17.7 | 24.2 | 22.4 | 24.5 | top |  |
| 16 | Riptide Pendant (278933) | 17.6 |  |  |  | 17.6 | 16.6 | 19.3 | 15.3 | 18.3 | 22.4 | 24.4 | top |  |
| 17 | Woven Ivy Necklace (19159) | 18.6 |  |  |  | 18.6 | 13.4 | 19.5 | 16.9 | 19.5 | 22.8 | 23.6 | top |  |
| 18 | Jungle Necklace of Eluding (12046, suffix 1769) | 18.0 |  |  |  | 18.0 | 13.8 | 19.6 | 16.9 | 23.2 | 21.2 | 23.2 | top |  |
| 19 | Scout's Medallion (19535) | 16.6 |  |  |  | 16.6 | 10.3 | 18.5 | 15.2 | 18.1 | 21.9 | 22.6 | top |  |
| 20 | Whisperchain Amulet (278453) | 16.2 |  |  |  | 16.2 | 12.2 | 17.1 | 14.1 | 15.6 | 20.5 | 22.4 | top |  |
| 21 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 17.1 |  |  |  | 17.1 | 13.4 | 18.5 | 16.1 | 22.2 | 19.9 | 21.9 | top |  |
| 22 | Swamp Pendant of Eluding (12045, suffix 1768) | 17.1 |  |  |  | 17.1 | 13.4 | 18.5 | 16.1 | 22.2 | 19.9 | 21.9 | top |  |
| 23 | Vermilion Necklace of Eluding (12027, suffix 1760) | 15.6 |  |  |  | 15.6 | 12.6 | 16.3 | 14.3 | 20.2 | 17.5 | 19.3 | top |  |
| 23 | Vermilion Necklace of the Monkey (12027, suffix 611) | 16.7 |  |  |  | 16.7 | 10.8 | 17.7 | 14.8 | 17.6 | 21.1 | 21.8 | top |  |
| 24 | Granite Necklace of Eluding (12036, suffix 1760) | 15.6 |  |  |  | 15.6 | 12.6 | 16.3 | 14.3 | 20.2 | 17.5 | 19.3 | top |  |
| 24 | Granite Necklace of the Monkey (12036, suffix 611) | 16.7 |  |  |  | 16.7 | 10.8 | 17.7 | 14.8 | 17.6 | 21.1 | 21.8 | top |  |
| 25 | Sunprism Pendant (20649) | 15.8 |  |  |  | 15.8 | 9.7 | 17.9 | 14.6 | 17.4 | 20.9 | 21.8 | top |  |
| 27 | Conqueror's Medallion (12059) | 18.0 |  |  |  | 18.0 | 14.4 | 17.8 | 16.0 | 18.1 | 20.6 | 21.2 | top |  |
| 28 | Arctic Pendant of Eluding (12044, suffix 1764) | 16.4 |  |  |  | 16.4 | 13.0 | 17.4 | 15.2 | 21.2 | 18.7 | 20.6 | top |  |
| 29 | Beads of Ogre Might (22150) | 14.6 |  |  |  | 14.6 | 20.9 | 9.9 | 11.9 | 11.1 | 12.0 | 15.2 | top, guide |  |
| 30 | Medallion of Grand Marshal Morris (13091) | 16.8 |  |  |  | 16.8 | 17.5 | 15.6 | 14.9 | 20.8 | 19.2 | 20.4 | top, guide |  |
| 32 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 15.6 |  |  |  | 15.6 | 12.6 | 16.3 | 14.3 | 20.2 | 17.5 | 19.3 | top |  |
| 33 | Obsidian Pendant of Eluding (12035, suffix 1760) | 15.6 |  |  |  | 15.6 | 12.6 | 16.3 | 14.3 | 20.2 | 17.5 | 19.3 | top |  |
| 34 | Everstaring Abomination Eye (284097) | 15.2 |  |  |  | 15.2 | 19.9 | 9.6 | 11.1 | 10.8 | 12.8 | 16.1 | top |  |
| 37 | Mark of Captivity (287024) | 17.6 |  |  |  | 17.6 | 16.7 | 15.7 | 15.2 | 19.0 | 18.9 | 19.6 | top |  |
| 38 | Star of Mystaria (12103) | 11.3 |  |  |  | 11.3 | 19.4 | 5.7 | 8.1 | 6.5 | 7.9 | 12.3 | top |  |
| 41 | Pendant of Celerity (22340) | 12.2 |  |  |  | 12.2 | 15.7 | 11.6 | 11.2 | 11.2 | 13.8 | 17.7 | top, guide |  |
| 43 | Nacreous Shell Necklace (22403) | 10.6 |  |  |  | 10.6 | 16.6 | 6.0 | 7.8 | 6.7 | 7.8 | 11.4 | top |  |
| 44 | Sentimental Locket (276740) | 10.3 |  |  |  | 10.3 | 16.6 | 7.2 | 10.2 | 7.2 | 7.8 | 11.3 | top |  |
| 48 | Will of the Martyr (17044) | 14.1 |  |  |  | 14.1 | 12.6 | 12.4 | 12.2 | 13.5 | 14.4 | 14.3 | guide |  |
| 57 | Mark of Fordring (15411) | 6.1 |  |  |  | 6.1 | 6.6 | 9.1 | 5.8 | 7.8 | 10.4 | 11.8 | guide |  |
| 73 | Lei of Lilies (1315) | 8.6 |  |  |  | 8.6 | 6.5 | 6.8 | 6.4 | 7.5 | 8.8 | 8.8 | unvalued: unmodelled use |  |

## shoulder (42 of 1778 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 83.8 |  |  |  | 83.8 | 70.3 | 80.8 | 72.1 | 83.5 | 95.8 | 99.7 | top |  |
| 2 | Shoulders of Glory (280903) | 76.6 |  |  | 4.0 | 80.7 | 64.0 | 77.8 | 68.9 | 76.1 | 91.2 | 93.8 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 3 | Pauldrons of Glory (280909) | 77.0 |  |  | 5.4 | 82.4 | 70.5 | 74.6 | 68.2 | 78.6 | 89.8 | 92.7 | top, current: Battleplate of Glory: 3 piece bonus not modelled | yes |
| 4 | Defiler's Plate Spaulders (20212) | 77.2 |  |  | 2.5 | 79.5 | 65.8 | 79.7 | 71.1 | 75.5 | 88.7 | 91.2 | top |  |
| 5 | Drake Root Pauldrons (278394) | 77.2 |  |  |  | 77.2 | 64.3 | 77.7 | 69.2 | 73.0 | 86.0 | 88.5 | top |  |
| 6 | Defiler's Lamellar Spaulders (20184) | 72.8 |  |  |  | 72.8 | 60.1 | 73.8 | 65.5 | 69.4 | 81.8 | 84.3 | top |  |
| 7 | Pauldrons of Heroism (226867) | 69.2 |  |  | 5.2 | 74.4 | 64.8 | 72.9 | 66.2 | 71.8 | 81.4 | 83.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Shoulders of Glory (273946) | 66.7 |  |  | 4.0 | 70.8 | 56.2 | 68.0 | 60.4 | 66.8 | 79.9 | 82.2 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 9 | Pauldrons of Glory (273950) | 66.8 |  |  | 5.4 | 72.2 | 62.5 | 65.7 | 60.4 | 68.8 | 78.3 | 80.7 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 10 | Spaulders of Heroism (226858) | 66.3 |  |  | 5.2 | 71.5 | 59.9 | 70.3 | 63.4 | 66.8 | 78.2 | 80.2 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Darkspear Spaulders (272108) | 68.0 |  |  |  | 68.0 | 59.0 | 65.0 | 56.8 | 60.8 | 74.0 | 76.8 | top |  |
| 12 | Spaulders of Valor (16733) | 63.5 |  |  | 4.7 | 68.2 | 59.2 | 66.7 | 60.6 | 65.5 | 74.4 | 76.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Darkspear Epaulets (272106) | 55.0 |  |  |  | 55.0 | 39.6 | 62.4 | 49.7 | 56.9 | 71.5 | 75.2 | top |  |
| 14 | Ebonsteel Spaulders (12557) | 62.7 |  |  |  | 62.7 | 52.2 | 61.0 | 54.6 | 57.1 | 68.0 | 69.8 | top, guide |  |
| 15 | Darkspear Mantle (272107) | 60.5 |  |  |  | 60.5 | 51.8 | 57.8 | 49.8 | 53.2 | 66.0 | 68.8 | top |  |
| 16 | Mantle of the Greatstag (278212) | 56.5 |  |  |  | 56.5 | 49.3 | 55.3 | 50.1 | 60.1 | 64.7 | 67.3 | top |  |
| 17 | Spaulders of the King's Hunt (278410) | 55.9 |  |  |  | 55.9 | 50.9 | 53.7 | 48.5 | 51.0 | 61.8 | 67.2 | top |  |
| 18 | Defiler's Chain Pauldrons (20158) | 53.1 |  |  | 2.5 | 55.5 | 41.8 | 57.0 | 49.4 | 54.2 | 65.0 | 66.8 | top |  |
| 19 | Stockade Pauldrons (14552) | 60.9 |  |  |  | 60.9 | 55.8 | 56.2 | 52.0 | 58.5 | 64.3 | 66.7 | top |  |
| 20 | Pauldrons of Zin-Azshari (278526) | 59.0 |  |  |  | 59.0 | 49.4 | 53.8 | 48.5 | 53.0 | 63.7 | 66.0 | top |  |
| 21 | Bleak Eye Shoulderplates (280075) | 56.8 |  |  |  | 56.8 | 44.8 | 56.8 | 49.6 | 52.8 | 63.9 | 65.5 | top |  |
| 22 | Defiler's Leather Shoulders (20194) | 52.5 |  |  | 2.5 | 54.9 | 43.0 | 56.2 | 49.6 | 54.4 | 63.4 | 64.9 | top |  |
| 23 | Mantle of Desire (278968) | 59.6 |  |  |  | 59.6 | 50.9 | 59.0 | 56.0 | 57.7 | 60.7 | 64.7 | top |  |
| 24 | Lightforge Spaulders (16729) | 57.0 |  |  | 2.0 | 59.0 | 57.6 | 53.6 | 50.6 | 51.0 | 60.1 | 64.5 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Bile-etched Spaulders (18384) | 57.1 |  |  |  | 57.1 | 54.0 | 54.5 | 50.8 | 55.0 | 60.4 | 62.4 | top |  |
| 29 | Bulky Iron Spaulders (18493) | 56.9 |  |  |  | 56.9 | 53.4 | 53.9 | 50.2 | 54.5 | 60.0 | 62.0 | top |  |
| 35 | Slamshot Shoulders (13166) | 56.1 |  |  |  | 56.1 | 52.3 | 49.4 | 46.8 | 47.6 | 56.0 | 58.4 | top |  |
| 41 | Sentinel's Pauldrons (250577) | 51.3 |  |  |  | 51.3 | 48.5 | 48.2 | 45.0 | 51.0 | 54.8 | 56.8 | guide |  |
| 54 | Beaststalker's Mantle (16679) | 41.8 |  |  | 3.2 | 45.0 | 35.3 | 44.4 | 39.2 | 42.5 | 50.5 | 51.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Shadowcraft Spaulders (16708) | 35.1 |  |  | 3.2 | 38.4 | 28.4 | 41.8 | 35.6 | 39.8 | 47.6 | 49.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Imperial Plate Shoulders (12428) | 41.0 |  |  | 6.4 | 47.4 | 43.0 | 44.7 | 41.9 | 42.6 | 48.6 | 49.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 71 | Savage Gladiator Shoulders (277117) | 40.3 |  |  | 3.1 | 43.5 | 46.3 | 36.8 | 36.6 | 36.3 | 41.8 | 45.8 | guide |  |
| 88 | Stormshroud Shoulders (15058) | 31.8 |  |  | 1.7 | 33.5 | 29.1 | 33.4 | 27.8 | 35.6 | 38.0 | 41.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 99 | Spaulders of Containment (287022) | 33.0 |  |  |  | 33.0 | 24.7 | 28.1 | 24.9 | 30.1 | 37.0 | 38.2 | guide |  |
| 106 | Pauldrons of Elements (16669) | 33.1 |  |  | 2.0 | 35.1 | 29.8 | 32.5 | 29.8 | 31.2 | 35.9 | 36.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Truestrike Shoulders (12927) | 28.1 |  |  |  | 28.1 | 36.5 | 20.9 | 22.9 | 21.4 | 24.4 | 29.6 | guide |  |
| 139 | Defias Enforcer's Shoulderpads (276741) | 24.9 |  |  |  | 24.9 | 21.9 | 23.9 | 21.0 | 23.3 | 27.5 | 28.4 | unvalued: set not in the sim |  |
| 164 | Wildheart Spaulders (16718) | 16.8 |  |  | 3.5 | 20.4 | 17.8 | 18.5 | 17.2 | 18.0 | 20.6 | 21.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 174 | Dreadmist Mantle (16701) | 16.9 |  |  | 2.0 | 18.9 | 15.9 | 16.4 | 15.4 | 16.8 | 19.2 | 19.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Magister's Mantle (16689) | 9.9 |  |  | 2.0 | 11.9 | 10.4 | 10.8 | 10.1 | 10.6 | 12.1 | 12.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 202 | Devout Mantle (16695) | 8.0 |  |  | 2.0 | 10.1 | 8.8 | 9.2 | 8.6 | 8.9 | 10.2 | 10.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 226 | Twilight Cultist Mantle (20406) | 4.0 |  |  |  | 4.0 | 3.5 | 3.8 | 3.5 | 3.4 | 4.1 | 4.2 | unvalued: set not in the sim |  |

## back (33 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 35.5 |  |  |  | 35.5 | 25.8 | 38.0 | 32.4 | 41.0 | 42.7 | 45.4 | top, guide |  |
| 2 | Omenfur Pelt (278962) | 31.9 |  |  |  | 31.9 | 32.0 | 30.6 | 28.1 | 29.9 | 36.3 | 42.0 | top, current | yes |
| 3 | Regent's Veil (278550) | 33.1 |  |  |  | 33.1 | 37.1 | 26.1 | 26.9 | 29.4 | 32.0 | 36.1 | top |  |
| 4 | Cloak of the Unerring (278412) | 31.1 |  |  |  | 31.1 | 33.8 | 27.8 | 27.2 | 28.1 | 32.0 | 36.4 | top |  |
| 5 | Phantom Commander Cloak (278259) | 24.1 |  |  |  | 24.1 | 14.9 | 30.2 | 24.4 | 28.2 | 34.0 | 35.5 | top |  |
| 6 | Shroud of Bygone Thrones (278514) | 27.6 |  |  |  | 27.6 | 21.2 | 28.8 | 25.1 | 28.4 | 32.9 | 34.0 | top |  |
| 7 | Stoneskin Gargoyle Cape (13397) | 28.1 |  |  |  | 28.1 | 21.9 | 27.9 | 24.6 | 27.4 | 32.1 | 33.0 | top, guide |  |
| 8 | Cloak of the Verdant Conclave (278446) | 23.8 |  |  |  | 23.8 | 16.8 | 18.9 | 16.2 | 27.1 | 30.8 | 32.9 | top |  |
| 9 | Shadow Prowler's Cloak (22269) | 23.8 |  |  |  | 23.8 | 15.3 | 26.5 | 21.9 | 25.5 | 30.9 | 32.0 | top, guide |  |
| 10 | Predator's Shroud (287044) | 24.3 |  |  |  | 24.3 | 17.8 | 24.2 | 21.2 | 24.2 | 28.4 | 29.1 | top |  |
| 11 | Stalwart Cloak (272415) | 24.8 |  |  |  | 24.8 | 28.3 | 18.6 | 19.2 | 18.8 | 22.6 | 26.1 | top, guide |  |
| 12 | Drape of the Black Thorn (278215) | 21.9 |  |  |  | 21.9 | 19.2 | 22.4 | 18.1 | 21.5 | 26.6 | 28.1 | top |  |
| 13 | The Emperor's New Cape (11930) | 23.2 |  |  |  | 23.2 | 16.4 | 22.5 | 19.5 | 22.5 | 26.9 | 27.6 | top |  |
| 14 | Eskhandar's Pelt (18204) | 20.4 |  |  |  | 20.4 | 25.6 | 18.1 | 16.0 | 17.1 | 22.2 | 27.1 | top |  |
| 15 | Blisterbane Wrap (12552) | 19.4 |  |  |  | 19.4 | 11.7 | 23.0 | 19.6 | 21.4 | 25.9 | 27.0 | top |  |
| 16 | Cape of the Black Baron (13340) | 18.9 |  |  |  | 18.9 | 13.1 | 23.0 | 19.1 | 21.8 | 25.5 | 26.4 | top |  |
| 17 | Redoubt Cloak (18495) | 23.5 |  |  |  | 23.5 | 21.6 | 20.8 | 19.6 | 24.7 | 25.4 | 26.4 | top, guide |  |
| 18 | Deathguard's Cloak (20068) | 23.2 |  |  |  | 23.2 | 19.2 | 22.6 | 20.9 | 23.0 | 25.7 | 26.1 | top |  |
| 19 | Howler's Furs (272414) | 19.3 |  |  |  | 19.3 | 25.1 | 14.4 | 16.1 | 15.3 | 16.9 | 20.2 | top, guide |  |
| 20 | Fel Cape (279269) | 18.5 |  |  |  | 18.5 | 14.8 | 18.6 | 13.9 | 17.4 | 23.1 | 24.8 | top, guide |  |
| 21 | Master's Cloak of the Monkey (10249, suffix 611) | 19.4 |  |  |  | 19.4 | 13.2 | 20.3 | 17.1 | 19.9 | 23.9 | 24.6 | top |  |
| 22 | Masterwork Cape of the Monkey (10267, suffix 611) | 19.4 |  |  |  | 19.4 | 13.2 | 20.3 | 17.1 | 19.9 | 23.9 | 24.6 | top |  |
| 23 | Supreme Cape of the Monkey (15437, suffix 611) | 19.4 |  |  |  | 19.4 | 13.2 | 20.3 | 17.1 | 19.9 | 23.9 | 24.6 | top |  |
| 24 | Blackveil Cape (11626) | 16.7 |  |  |  | 16.7 | 11.3 | 20.6 | 16.9 | 19.3 | 22.9 | 24.0 | top |  |
| 25 | Phantasmal Cloak (18689) | 22.7 |  |  |  | 22.7 | 20.4 | 20.8 | 19.6 | 20.8 | 23.4 | 23.9 | top |  |
| 27 | Astral Veil (278539) | 17.6 |  |  |  | 17.6 | 23.6 | 12.1 | 13.6 | 12.6 | 14.6 | 18.9 | top |  |
| 32 | Pale Moon Cloak (18734) | 22.0 |  |  |  | 22.0 | 20.4 | 19.1 | 20.0 | 19.2 | 21.6 | 23.1 | top |  |
| 34 | Bloodmoon Cloak (12967) | 21.2 |  |  |  | 21.2 | 17.9 | 18.4 | 16.9 | 19.9 | 22.2 | 22.8 | top |  |
| 35 | Cloak of Warding (18413) | 20.1 |  |  |  | 20.1 | 19.6 | 19.5 | 18.0 | 20.2 | 21.6 | 22.6 | top |  |
| 51 | Horseman's Unyielding Shroud (284100) | 19.1 |  |  | 1.5 | 20.6 | 18.1 | 18.3 | 17.7 | 19.2 | 21.1 | 21.1 | top |  |
| 52 | Cloak of the Tidemistress (276737) | 19.9 |  |  |  | 19.9 | 20.1 | 15.7 | 15.5 | 15.8 | 18.9 | 20.8 | top, guide |  |
| 53 | Cloak of Wild Majesty (280205) | 18.8 |  |  |  | 18.8 | 9.9 | 16.9 | 16.8 | 20.1 | 18.2 | 20.6 | top |  |
| 54 | Decayer's Drape (278270) | 16.4 |  |  |  | 16.4 | 20.2 | 12.7 | 13.1 | 12.8 | 13.6 | 17.8 | top |  |

## chest (41 of 2472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Resolve (278979) | 131.1 |  |  |  | 131.1 | 123.8 | 124.2 | 117.2 | 124.5 | 139.8 | 142.9 | top |  |
| 2 | Chestguard of Glory (280908) | 113.3 |  |  | 5.4 | 118.8 | 114.8 | 109.8 | 103.5 | 110.0 | 123.7 | 130.7 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 3 | Chestguard of Heroism (226872) | 99.5 |  |  | 5.2 | 104.7 | 92.0 | 101.5 | 92.6 | 101.5 | 114.1 | 117.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Warplate of Burden (278452) | 92.8 |  |  |  | 92.8 | 80.5 | 100.5 | 86.5 | 91.2 | 109.0 | 114.1 | top |  |
| 5 | Breastplate of the Chromatic Flight (12895) | 99.5 |  |  |  | 99.5 | 85.5 | 97.5 | 87.9 | 95.7 | 109.7 | 113.0 | top, guide |  |
| 6 | Breastplate of Heroism (226862) | 93.5 |  |  | 5.2 | 98.7 | 91.8 | 92.9 | 86.3 | 88.8 | 103.8 | 109.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Breastplate of Glory (280902) | 93.7 |  |  | 4.0 | 97.7 | 94.8 | 82.0 | 78.2 | 82.6 | 100.2 | 109.2 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 8 | Ironoak Breastplate (278207) | 98.8 |  |  |  | 98.8 | 88.8 | 90.6 | 84.0 | 92.6 | 103.7 | 106.5 | top |  |
| 9 | Dynastic Breastplate (279486) | 87.0 |  |  |  | 87.0 | 88.2 | 81.8 | 73.7 | 75.5 | 92.1 | 100.5 | top |  |
| 10 | Convergence Plate (278500) | 89.2 |  |  |  | 89.2 | 74.8 | 81.1 | 73.5 | 79.7 | 95.6 | 98.2 | top |  |
| 11 | Ornate Adamantium Breastplate (15413) | 89.2 |  |  |  | 89.2 | 81.4 | 83.3 | 77.0 | 83.3 | 93.7 | 96.3 | top, guide |  |
| 12 | Cuirass of the Broken Oath (278275) | 72.6 |  |  |  | 72.6 | 54.4 | 79.5 | 63.8 | 72.7 | 91.5 | 96.3 | top |  |
| 13 | Breastplate of Valor (16730) | 80.7 |  |  | 4.7 | 85.3 | 72.5 | 82.5 | 74.8 | 78.3 | 91.7 | 93.8 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Kromcrush's Chestplate (18503) | 85.2 |  |  |  | 85.2 | 79.2 | 80.6 | 74.7 | 80.6 | 89.7 | 92.5 | top |  |
| 15 | Warrior's Embrace (10845) | 81.7 |  |  |  | 81.7 | 72.5 | 78.3 | 71.4 | 84.7 | 87.2 | 91.6 | top |  |
| 16 | Deathbone Chestplate (14624) | 75.8 |  |  | 5.5 | 81.2 | 77.0 | 76.7 | 71.4 | 80.9 | 86.7 | 89.7 | top |  |
| 17 | Enchanted Thorium Breastplate (12618) | 82.6 |  |  |  | 82.6 | 75.1 | 76.5 | 71.0 | 77.5 | 86.7 | 89.2 | top, guide |  |
| 18 | Onyxia Scale Breastplate (15141) | 70.9 |  |  |  | 70.9 | 59.0 | 74.2 | 62.9 | 68.2 | 83.2 | 87.0 | top |  |
| 19 | Hyperion Armor of the Monkey (10384, suffix 638) | 74.0 |  |  |  | 74.0 | 58.1 | 74.2 | 64.8 | 69.2 | 83.6 | 85.8 | top |  |
| 20 | Exalted Harness of the Monkey (14975, suffix 638) | 74.0 |  |  |  | 74.0 | 58.1 | 74.2 | 64.8 | 69.2 | 83.6 | 85.8 | top |  |
| 21 | Dreambound Husk (278429) | 71.2 |  |  |  | 71.2 | 64.9 | 71.5 | 65.5 | 76.2 | 81.2 | 84.7 | top |  |
| 22 | General's Ceremonial Plate (12970) | 80.5 |  |  |  | 80.5 | 68.5 | 73.0 | 66.8 | 68.8 | 82.6 | 83.9 | top |  |
| 24 | Carapace of Anub'shiah (11678) | 74.2 |  |  |  | 74.2 | 60.9 | 72.0 | 65.2 | 68.0 | 80.5 | 82.5 | top |  |
| 25 | Savage Gladiator Chain (11726) | 61.4 |  |  | 3.1 | 64.5 | 53.6 | 69.1 | 57.2 | 63.9 | 78.2 | 82.5 | guide |  |
| 26 | Enriched Thorium Breastplate (250595) | 76.2 |  |  |  | 76.2 | 68.7 | 70.2 | 64.7 | 71.0 | 79.8 | 82.3 | top |  |
| 31 | Skul's Cold Embrace (13394) | 75.3 |  |  |  | 75.3 | 69.0 | 70.6 | 65.5 | 70.1 | 78.8 | 81.0 | top |  |
| 34 | Lightforge Breastplate (16726) | 69.8 |  |  | 2.0 | 71.8 | 63.4 | 68.0 | 61.2 | 63.6 | 75.8 | 78.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Beaststalker's Tunic (16674) | 59.9 |  |  | 3.2 | 63.1 | 49.4 | 65.2 | 57.0 | 61.9 | 73.2 | 75.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Dawn Armor (252483) | 48.3 |  |  |  | 48.3 | 39.8 | 57.5 | 45.7 | 51.8 | 65.8 | 73.4 | guide |  |
| 47 | Burnished Pridescales (280073) | 68.8 |  |  |  | 68.8 | 69.2 | 61.2 | 58.6 | 57.9 | 68.1 | 72.8 | top, guide |  |
| 49 | Imperial Plate Chest (12422) | 62.0 |  |  | 6.4 | 68.3 | 61.7 | 64.2 | 59.9 | 61.1 | 70.2 | 71.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 69 | Shadowcraft Tunic (16721) | 47.6 |  |  | 3.2 | 50.9 | 42.6 | 52.5 | 46.1 | 50.3 | 60.3 | 65.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Defias Enforcer's Chest (287020) | 44.4 |  |  |  | 44.4 | 33.2 | 48.5 | 41.5 | 46.4 | 54.5 | 56.6 | unvalued: set not in the sim |  |
| 141 | Vest of Elements (16666) | 38.2 |  |  | 2.0 | 40.2 | 34.6 | 37.5 | 34.1 | 35.2 | 40.8 | 42.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Stormshroud Armor (15056) | 25.4 |  |  | 1.7 | 27.1 | 24.9 | 31.9 | 23.1 | 31.4 | 35.5 | 40.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 160 | Dragonscale Breastplate (8367) | 35.9 |  |  |  | 35.9 | 28.9 | 34.0 | 32.1 | 29.9 | 36.6 | 37.0 | unvalued: unmodelled use |  |
| 201 | Wildheart Vest (16706) | 23.4 |  |  | 3.5 | 27.0 | 23.1 | 24.3 | 22.6 | 23.7 | 27.5 | 27.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 210 | Dreadmist Robe (16700) | 24.1 |  |  | 2.0 | 26.1 | 20.2 | 23.0 | 20.9 | 23.4 | 26.4 | 26.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 242 | Devout Robe (16690) | 17.6 |  |  | 2.0 | 19.6 | 16.5 | 17.2 | 16.1 | 17.2 | 19.9 | 20.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 250 | Magister's Robes (16688) | 14.4 |  |  | 2.0 | 16.4 | 14.2 | 14.8 | 13.8 | 14.5 | 16.6 | 17.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 291 | Twilight Cultist Robe (20407) | 5.3 |  |  |  | 5.3 | 4.7 | 5.0 | 4.6 | 4.5 | 5.5 | 5.5 | unvalued: set not in the sim |  |

## wrist (37 of 1549 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Vambraces of Bound Spirit (278445) | 57.1 |  |  |  | 57.1 | 51.8 | 52.8 | 47.7 | 58.4 | 61.1 | 62.6 | top |  |
| 2 | Bracers of Borrowed Power (280211) | 49.3 |  |  |  | 49.3 | 41.7 | 49.1 | 44.1 | 46.6 | 54.5 | 56.0 | top |  |
| 3 | Kindred Bands (278499) | 44.1 |  |  |  | 44.1 | 40.0 | 43.2 | 38.8 | 41.3 | 50.0 | 55.0 | top | yes |
| 4 | Dream Prison Shackles (278507) | 50.0 |  |  |  | 50.0 | 52.0 | 43.1 | 41.7 | 43.9 | 49.5 | 54.2 | top, current |  |
| 5 | Berserker Bracers (19578) | 46.8 |  |  |  | 46.8 | 40.1 | 46.6 | 42.1 | 44.4 | 51.5 | 53.0 | top |  |
| 6 | Wristguards of Heroism (226865) | 43.4 |  |  | 5.2 | 48.5 | 43.0 | 46.0 | 42.5 | 46.0 | 51.5 | 52.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Bearclaw Bracers (278322) | 43.7 |  |  |  | 43.7 | 39.0 | 43.5 | 37.1 | 40.2 | 49.2 | 51.6 | top |  |
| 8 | Bracers of Heroism (226863) | 41.4 |  |  | 5.2 | 46.5 | 40.2 | 45.0 | 41.2 | 43.3 | 49.8 | 50.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Nightwarden Bindings (278977) | 36.6 |  |  |  | 36.6 | 37.5 | 34.7 | 32.1 | 33.7 | 41.0 | 47.4 | top |  |
| 10 | Bracers of Royal Authority (278549) | 44.2 |  |  |  | 44.2 | 44.8 | 40.5 | 38.9 | 38.9 | 44.3 | 47.1 | top |  |
| 11 | Bracers of Valor (16735) | 37.7 |  |  | 4.7 | 42.4 | 37.3 | 40.2 | 37.1 | 39.9 | 45.0 | 46.1 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Vigorsteel Vambraces (13951) | 41.0 |  |  |  | 41.0 | 34.9 | 38.1 | 34.5 | 36.5 | 44.0 | 45.9 | top |  |
| 13 | Berserker Bracers (19580) | 40.0 |  |  |  | 40.0 | 34.5 | 40.0 | 36.2 | 38.1 | 44.1 | 45.5 | top |  |
| 14 | Scarlet Forgemaster's Bindings (284091) | 38.5 |  |  |  | 38.5 | 29.7 | 38.7 | 33.7 | 36.3 | 43.9 | 45.0 | top |  |
| 15 | Forest Stalker's Bracers (19587) | 33.1 |  |  |  | 33.1 | 24.1 | 37.0 | 31.4 | 35.5 | 41.9 | 43.5 | top |  |
| 16 | Black Steel Bindings (22205) | 36.8 |  |  |  | 36.8 | 30.6 | 36.5 | 32.6 | 34.6 | 40.6 | 41.8 | top, guide |  |
| 17 | Deepwell Armguards (278657) | 38.9 |  |  |  | 38.9 | 27.4 | 35.9 | 34.0 | 37.1 | 38.9 | 41.5 | top |  |
| 18 | Fel Hardened Bracers (18754) | 38.4 |  |  |  | 38.4 | 35.2 | 35.9 | 33.5 | 36.0 | 40.2 | 41.3 | top |  |
| 19 | Stillwind's Bindings (278502) | 32.4 |  |  |  | 32.4 | 30.9 | 30.9 | 28.2 | 30.1 | 36.4 | 40.9 | top |  |
| 20 | Emberplate Armguards of the Monkey (11767, suffix 611) | 34.8 |  |  |  | 34.8 | 27.0 | 35.0 | 30.4 | 32.9 | 39.7 | 40.8 | top |  |
| 21 | Sentinel's Wristguards (250582) | 36.6 |  |  |  | 36.6 | 34.8 | 34.2 | 32.0 | 37.0 | 39.3 | 40.8 | top |  |
| 22 | Beaststalker's Bindings (16681) | 29.2 |  |  | 3.2 | 32.5 | 23.9 | 34.8 | 29.8 | 33.0 | 39.2 | 40.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Lightforge Bracers (16722) | 34.2 |  |  | 2.0 | 36.2 | 30.8 | 35.4 | 32.0 | 33.6 | 39.2 | 40.2 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Warder's Wristguards (250583) | 34.2 |  |  |  | 34.2 | 32.2 | 31.8 | 29.6 | 34.5 | 36.6 | 38.1 | top |  |
| 32 | Gargantuan Wristguards (280010) | 36.1 |  |  |  | 36.1 | 38.0 | 30.7 | 30.2 | 29.8 | 34.8 | 37.8 | top, guide |  |
| 33 | Spike Crested Bracers (280061) | 34.8 |  |  |  | 34.8 | 37.7 | 29.2 | 29.1 | 28.4 | 33.1 | 36.5 | top, guide |  |
| 34 | Vambraces of the Sadist (13400) | 30.2 |  |  |  | 30.2 | 26.9 | 31.1 | 25.6 | 27.9 | 35.2 | 37.4 | guide |  |
| 40 | Gordok Bracers of Power (18533) | 33.5 |  |  |  | 33.5 | 30.9 | 31.9 | 29.8 | 30.3 | 34.5 | 35.5 | top |  |
| 43 | Imperial Plate Bracers (12425) | 26.4 |  |  | 6.4 | 32.8 | 30.1 | 31.0 | 29.2 | 29.9 | 33.6 | 34.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 44 | Shadowcraft Bracers (16710) | 23.1 |  |  | 3.2 | 26.3 | 18.5 | 29.1 | 24.6 | 27.8 | 33.0 | 34.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Battleborn Armbraces (12936) | 25.1 |  |  |  | 25.1 | 30.4 | 23.9 | 20.6 | 20.2 | 27.2 | 32.5 | guide |  |
| 62 | Slashclaw Bracers (13211) | 26.4 |  |  |  | 26.4 | 28.4 | 23.3 | 22.4 | 22.4 | 27.1 | 31.1 | guide |  |
| 131 | Bindings of Elements (16671) | 17.6 |  |  | 2.0 | 19.7 | 19.4 | 17.1 | 16.4 | 16.4 | 19.2 | 20.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Dreadmist Bracers (16703) | 11.2 |  |  | 2.0 | 13.2 | 11.1 | 11.4 | 10.8 | 11.8 | 13.4 | 13.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Wildheart Bracers (16714) | 7.3 |  |  | 3.5 | 10.8 | 10.7 | 10.8 | 10.3 | 10.3 | 11.1 | 11.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Devout Bracers (16697) | 8.6 |  |  | 2.0 | 10.7 | 9.1 | 9.3 | 8.8 | 9.5 | 10.8 | 10.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Magister's Bindings (16683) | 8.1 |  |  | 2.0 | 10.1 | 7.8 | 9.3 | 8.5 | 9.3 | 10.2 | 10.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (41 of 1914 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Handguards of Glory (280905) | 78.1 |  |  | 5.4 | 83.5 | 75.2 | 80.5 | 74.2 | 82.2 | 90.5 | 93.2 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 2 | Gauntlets of Glory (280899) | 67.0 |  |  | 4.0 | 71.1 | 54.4 | 68.8 | 60.2 | 68.2 | 82.3 | 85.0 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Handguards of Glory (273949) | 66.9 |  |  | 5.4 | 72.3 | 65.0 | 69.7 | 64.3 | 70.9 | 78.2 | 80.5 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 4 | Handguards of Heroism (226870) | 66.0 |  |  | 5.2 | 71.2 | 65.0 | 66.3 | 62.0 | 71.2 | 73.5 | 76.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Raider Gauntlets (272095) | 65.7 |  |  |  | 65.7 | 56.6 | 65.5 | 59.2 | 62.4 | 72.2 | 74.4 | top |  |
| 6 | Gauntlets of Glory (273945) | 58.0 |  |  | 4.0 | 62.1 | 47.5 | 60.0 | 52.5 | 59.6 | 72.0 | 74.3 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 7 | Heavy Thorium Gauntlets (279264) | 66.1 |  |  |  | 66.1 | 63.8 | 63.0 | 59.0 | 66.2 | 70.6 | 73.2 | top, guide |  |
| 8 | Suffocating Gauntlets (278418) | 64.5 |  |  |  | 64.5 | 62.6 | 68.3 | 59.3 | 66.5 | 69.5 | 72.4 | top |  |
| 9 | Great-Horn Gauntlets (278537) | 62.7 |  |  |  | 62.7 | 65.4 | 58.5 | 53.5 | 54.5 | 65.7 | 72.2 | top |  |
| 10 | Chillhowl's Dominion (279493) | 64.0 |  |  |  | 64.0 | 60.4 | 61.0 | 57.0 | 60.9 | 67.2 | 69.4 | top |  |
| 11 | Stronghold Gauntlets (12639) | 57.9 |  |  |  | 57.9 | 50.6 | 56.0 | 46.6 | 58.4 | 65.5 | 68.1 | top, guide |  |
| 12 | Huntmaster's Gauntlets (278277) | 58.4 |  |  |  | 58.4 | 48.6 | 52.8 | 47.8 | 53.1 | 63.4 | 65.8 | top |  |
| 13 | Raider Gauntlets (272096) | 55.9 |  |  |  | 55.9 | 48.0 | 56.0 | 50.5 | 53.2 | 61.6 | 63.5 | top |  |
| 14 | Raider Gloves (272099) | 48.2 |  |  |  | 48.2 | 34.4 | 53.0 | 44.9 | 51.0 | 60.5 | 62.8 | top |  |
| 15 | Gloves of Stolen Divinity (280209) | 44.6 |  |  |  | 44.6 | 33.4 | 51.5 | 41.1 | 47.9 | 58.9 | 62.5 | top |  |
| 16 | Gauntlets of Heroism (226861) | 48.5 |  |  | 5.2 | 53.6 | 49.0 | 53.5 | 47.0 | 49.9 | 59.4 | 62.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 17 | Mourning Handguards (279257) | 50.4 |  |  |  | 50.4 | 36.5 | 52.2 | 44.6 | 49.8 | 60.1 | 61.9 | top |  |
| 18 | Longwatch Handguards (278205) | 41.1 |  |  |  | 41.1 | 28.6 | 50.8 | 38.9 | 44.9 | 57.3 | 61.0 | top |  |
| 19 | Force Imbued Gauntlets (18383) | 52.4 | 4.0 |  |  | 56.5 | 51.5 | 52.6 | 48.8 | 53.2 | 59.2 | 60.8 | top |  |
| 20 | Deathbone Gauntlets (14622) | 50.1 |  |  | 5.5 | 55.6 | 52.0 | 52.0 | 48.6 | 54.6 | 58.9 | 60.8 | top |  |
| 21 | Boneclenched Gauntlets (14525) | 55.4 |  |  |  | 55.4 | 51.9 | 52.1 | 48.6 | 53.5 | 58.5 | 60.4 | top |  |
| 22 | Sentinel's Gloves (250552) | 54.5 |  |  |  | 54.5 | 51.5 | 50.9 | 47.5 | 54.5 | 58.2 | 60.4 | top |  |
| 24 | Gauntlets of Valor (16737) | 49.5 |  |  | 4.7 | 54.2 | 50.0 | 52.7 | 49.0 | 52.2 | 57.8 | 59.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Stonegrip Gauntlets (13072) | 53.8 |  |  |  | 53.8 | 50.8 | 50.5 | 47.1 | 53.2 | 57.4 | 59.4 | top |  |
| 28 | Octofinger Gauntlets (280086) | 54.1 |  |  |  | 54.1 | 53.0 | 47.0 | 44.9 | 49.6 | 52.8 | 57.5 | top, guide |  |
| 35 | Reiver Claws (13162) | 46.5 |  |  |  | 46.5 | 41.2 | 46.0 | 39.4 | 42.2 | 52.0 | 54.5 | guide |  |
| 36 | Gloves of Bitter Service (278464) | 45.6 |  |  |  | 45.6 | 49.7 | 37.9 | 37.5 | 45.4 | 48.4 | 54.5 | top |  |
| 53 | Voone's Vice Grips (13963) | 41.5 |  |  |  | 41.5 | 44.3 | 35.6 | 34.5 | 34.7 | 42.0 | 47.9 | guide |  |
| 58 | Imperial Plate Gauntlets (250589) | 39.0 |  |  | 6.4 | 45.5 | 41.2 | 42.7 | 40.0 | 41.0 | 46.6 | 47.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 65 | Beaststalker's Gloves (16676) | 35.0 |  |  | 3.2 | 38.2 | 29.1 | 39.6 | 34.4 | 37.5 | 44.8 | 46.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Savage Gladiator Grips (11730) | 36.1 |  |  | 3.1 | 39.2 | 31.6 | 38.8 | 34.6 | 37.5 | 43.9 | 45.0 | set partner |  |
| 71 | Lightforge Gauntlets (16724) | 40.6 |  |  | 2.0 | 42.6 | 38.8 | 40.4 | 37.5 | 38.1 | 43.9 | 44.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Shadowcraft Gloves (16712) | 31.2 |  |  | 3.2 | 34.5 | 26.8 | 36.5 | 32.0 | 35.4 | 41.0 | 42.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Gauntlets of Elements (16672) | 22.4 |  |  | 2.0 | 24.4 | 28.7 | 20.1 | 20.4 | 18.9 | 22.4 | 25.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Dreadmist Wraps (16705) | 18.9 |  |  | 2.0 | 20.9 | 25.1 | 15.1 | 16.2 | 15.8 | 18.4 | 21.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Edgemaster's Handguards (14551) | 13.4 |  | 4.2 |  | 17.6 | 11.9 | 15.1 | 12.8 | 16.3 | 21.1 | 21.9 | guide |  |
| 183 | Stormshroud Gloves (21278) | 12.9 |  |  | 1.7 | 14.7 | 21.1 | 13.8 | 11.7 | 11.6 | 16.3 | 21.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 206 | Gloves of Holy Might (867) | 9.1 |  |  |  | 9.1 | 8.6 | 11.8 | 7.8 | 9.6 | 13.5 | 15.1 | guide |  |
| 213 | Magister's Gloves (16684) | 10.8 |  |  | 2.0 | 12.8 | 10.9 | 11.3 | 10.6 | 11.3 | 12.9 | 13.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 216 | Devout Gloves (16692) | 10.7 |  |  | 2.0 | 12.7 | 10.8 | 11.2 | 10.5 | 11.2 | 12.8 | 13.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Wildheart Gloves (16717) | 7.4 |  |  | 3.5 | 10.9 | 10.2 | 10.7 | 10.1 | 9.8 | 11.1 | 11.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (38 of 1785 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Belt of Fallen Kingdoms (278513) | 71.2 |  |  |  | 71.2 | 65.9 | 66.3 | 60.2 | 74.3 | 76.7 | 78.8 | top, current | yes |
| 2 | Cord of Ancient Burden (278497) | 58.6 |  |  |  | 58.6 | 47.5 | 63.0 | 54.8 | 66.8 | 73.2 | 76.7 | top |  |
| 3 | Valiant's Waistguard (272403) | 61.7 |  |  |  | 61.7 | 48.1 | 65.7 | 56.9 | 61.8 | 73.2 | 75.8 | top, guide |  |
| 4 | Waistguard of Heroism (226866) | 59.0 |  |  | 5.2 | 64.2 | 58.0 | 61.8 | 57.0 | 63.0 | 69.3 | 71.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Shattering Star Girdle (278303) | 59.8 |  |  |  | 59.8 | 56.4 | 56.1 | 49.9 | 53.0 | 64.2 | 68.5 | top |  |
| 6 | Belt of Heroism (226864) | 53.0 |  |  | 5.2 | 58.2 | 49.5 | 57.9 | 52.4 | 55.2 | 63.8 | 65.5 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Handcrafted Mastersmith Girdle (13502) | 57.4 |  |  |  | 57.4 | 48.2 | 57.1 | 51.0 | 53.2 | 63.1 | 64.8 | top, guide |  |
| 8 | Belt of Valor (16736) | 52.2 |  |  | 4.7 | 56.9 | 51.4 | 56.1 | 51.5 | 56.8 | 62.5 | 64.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Rootbound Girdle (278240) | 58.1 |  |  |  | 58.1 | 59.9 | 50.0 | 48.4 | 51.2 | 57.6 | 63.0 | top |  |
| 10 | Lover's Guile (278965) | 49.2 |  |  |  | 49.2 | 46.5 | 48.1 | 44.0 | 47.1 | 55.7 | 61.6 | top |  |
| 11 | Blackmaw Chain Belt (280067) | 49.5 |  |  |  | 49.5 | 37.9 | 50.9 | 44.1 | 53.0 | 57.1 | 60.0 | top |  |
| 12 | Belt of Endless Marches (278256) | 45.5 |  |  |  | 45.5 | 31.6 | 50.9 | 42.4 | 47.5 | 57.6 | 59.8 | top |  |
| 13 | Primeval Beast Girdle (278393) | 54.6 |  |  |  | 54.6 | 49.4 | 50.2 | 46.4 | 51.8 | 57.6 | 59.4 | top |  |
| 14 | Frost Giant Belt (279517) | 50.1 |  |  |  | 50.1 | 46.3 | 50.7 | 44.0 | 46.6 | 56.0 | 58.8 | top |  |
| 15 | Waistguard of the Inexorable (278944) | 54.7 |  |  |  | 54.7 | 49.0 | 51.0 | 47.3 | 48.7 | 56.4 | 57.6 | top |  |
| 16 | Deathbone Girdle (14620) | 47.1 |  |  | 5.5 | 52.6 | 48.9 | 49.0 | 45.8 | 51.5 | 55.6 | 57.3 | top |  |
| 17 | Sentinel's Waistguard (250572) | 50.9 |  |  |  | 50.9 | 48.6 | 48.0 | 45.0 | 51.2 | 54.5 | 56.5 | top, guide |  |
| 18 | Girdle of the Drowned (278424) | 52.5 |  |  |  | 52.5 | 55.2 | 46.1 | 44.9 | 44.2 | 51.1 | 55.9 | top |  |
| 19 | Officer's Waistguard (250571) | 47.9 |  |  |  | 47.9 | 39.8 | 47.9 | 42.8 | 45.5 | 53.4 | 54.9 | top, guide |  |
| 20 | Brigam Girdle (13142) | 51.2 |  |  |  | 51.2 | 53.0 | 44.0 | 43.0 | 42.8 | 49.9 | 54.2 | top, guide |  |
| 21 | Stonewall Girdle (11703) | 50.6 |  |  |  | 50.6 | 45.8 | 47.3 | 43.6 | 46.3 | 52.9 | 54.2 | top |  |
| 22 | Defiler's Plate Girdle (20204) | 43.0 |  |  | 2.5 | 45.4 | 41.6 | 46.0 | 39.8 | 42.2 | 51.0 | 53.5 | set partner |  |
| 23 | Hyperion Girdle of the Monkey (10387, suffix 621) | 45.0 |  |  |  | 45.0 | 34.4 | 45.6 | 39.5 | 42.8 | 51.8 | 53.1 | top |  |
| 25 | Warbelt of the Wildlord (279497) | 49.4 |  |  |  | 49.4 | 51.4 | 43.5 | 42.6 | 43.0 | 48.5 | 52.6 | top |  |
| 29 | Warder's Waistguard (250573) | 45.8 |  |  |  | 45.8 | 43.0 | 42.5 | 39.5 | 45.6 | 48.8 | 50.9 | top |  |
| 36 | Omokk's Girth Restrainer (13959) | 39.6 |  |  |  | 39.6 | 36.0 | 40.4 | 34.2 | 36.6 | 45.0 | 47.5 | guide |  |
| 61 | Imperial Plate Belt (12424) | 34.5 |  |  | 6.4 | 40.9 | 37.2 | 38.5 | 36.2 | 37.1 | 41.9 | 42.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 63 | Lightforge Belt (16723) | 38.0 |  |  | 2.0 | 40.1 | 40.2 | 36.2 | 34.6 | 34.4 | 39.8 | 42.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Girdle of Extracted Answers (276742) | 39.9 |  |  |  | 39.9 | 35.1 | 36.6 | 34.0 | 35.3 | 41.0 | 41.9 | guide |  |
| 68 | Shadowcraft Belt (16713) | 30.4 |  |  | 3.2 | 33.6 | 26.0 | 35.8 | 31.2 | 34.7 | 40.2 | 41.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Defiler's Chain Girdle (20150) | 30.5 |  |  | 2.5 | 32.9 | 29.9 | 33.6 | 28.6 | 31.4 | 37.8 | 39.5 | set partner |  |
| 80 | Beaststalker's Belt (16680) | 30.1 |  |  | 3.2 | 33.4 | 27.4 | 34.8 | 30.9 | 33.0 | 38.4 | 39.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Defiler's Leather Girdle (20190) | 24.6 |  |  | 2.5 | 26.9 | 24.9 | 28.3 | 23.8 | 26.2 | 31.7 | 33.4 | set partner |  |
| 150 | Cord of Elements (16673) | 23.0 |  |  | 2.0 | 25.1 | 22.1 | 24.1 | 22.2 | 23.0 | 25.7 | 26.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Wildheart Belt (16716) | 14.3 |  |  | 3.5 | 17.9 | 15.4 | 16.1 | 15.1 | 15.9 | 18.1 | 18.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Dreadmist Belt (16702) | 12.4 |  |  | 2.0 | 14.4 | 11.9 | 12.9 | 11.9 | 13.0 | 14.6 | 15.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 206 | Magister's Belt (16685) | 8.9 |  |  | 2.0 | 10.9 | 9.2 | 10.1 | 9.2 | 9.9 | 11.0 | 11.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 214 | Devout Belt (16696) | 6.8 |  |  | 2.0 | 8.8 | 7.8 | 8.1 | 7.5 | 7.9 | 8.9 | 9.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (41 of 2136 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talusguard Legplates (278920) | 111.8 |  |  |  | 111.8 | 109.5 | 111.5 | 103.5 | 110.5 | 120.6 | 124.0 | top |  |
| 2 | Legguards of Glory (280907) | 105.5 |  |  | 5.4 | 110.9 | 104.0 | 105.0 | 96.4 | 113.6 | 118.6 | 122.0 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 3 | Legplates of Glory (280901) | 103.0 |  |  | 4.0 | 107.0 | 98.9 | 102.0 | 94.3 | 97.2 | 113.8 | 120.2 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 4 | Mortal King Legguards (278486) | 90.8 |  |  |  | 90.8 | 71.6 | 91.0 | 76.8 | 87.6 | 108.2 | 113.2 | top |  |
| 5 | Legguards of Heroism (226868) | 98.0 |  |  | 5.2 | 103.2 | 97.2 | 97.7 | 92.4 | 97.9 | 109.4 | 111.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Azerothium Legplates (279265) | 93.0 |  |  |  | 93.0 | 77.2 | 92.1 | 82.4 | 87.7 | 103.0 | 105.9 | top, guide |  |
| 7 | Legguards of Glory (273948) | 89.1 |  |  | 5.4 | 94.5 | 88.7 | 89.5 | 82.2 | 97.2 | 101.1 | 103.9 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 8 | Legplates of Valor (16732) | 87.8 |  |  | 4.7 | 92.5 | 83.0 | 91.8 | 84.8 | 87.8 | 101.2 | 103.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Legplates of Glory (273944) | 87.4 |  |  | 4.0 | 91.5 | 84.1 | 87.4 | 80.8 | 83.4 | 97.5 | 102.8 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 10 | Cloudkeeper Legplates (14554) | 84.8 |  |  |  | 84.8 | 69.6 | 85.7 | 76.0 | 80.8 | 95.5 | 98.2 | top |  |
| 11 | Outrider's Chain Leggings (22673) | 71.8 |  |  |  | 71.8 | 59.6 | 77.2 | 64.2 | 71.3 | 89.0 | 96.8 | top |  |
| 12 | Outrider's Plate Legguards (22651) | 85.7 |  |  |  | 85.7 | 84.5 | 79.5 | 72.8 | 75.0 | 89.6 | 96.2 | top |  |
| 13 | Warmaster Legguards (12935) | 86.5 |  |  |  | 86.5 | 77.5 | 81.0 | 74.3 | 88.8 | 88.8 | 93.1 | top |  |
| 14 | Legguards of the Last Stand (278267) | 84.5 |  |  |  | 84.5 | 77.7 | 81.7 | 73.2 | 81.4 | 89.2 | 92.5 | top |  |
| 15 | Legplates of Heroism (226859) | 76.2 |  |  | 5.2 | 81.3 | 70.8 | 81.0 | 73.6 | 76.7 | 88.5 | 91.0 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Legplates of Predatory Instinct (278411) | 84.2 |  |  |  | 84.2 | 87.3 | 74.0 | 71.8 | 70.8 | 82.2 | 89.3 | top |  |
| 17 | Wraithplate Leggings (18690) | 81.4 |  |  |  | 81.4 | 71.3 | 75.2 | 67.0 | 78.4 | 85.9 | 87.5 | top |  |
| 18 | Legplates of Vigilance (22328) | 78.7 |  |  |  | 78.7 | 80.5 | 69.8 | 66.8 | 74.2 | 80.9 | 86.9 | top, guide |  |
| 19 | Legguards of the Chromatic Defier (12903) | 68.5 |  |  |  | 68.5 | 50.2 | 74.0 | 63.6 | 69.0 | 82.8 | 85.7 | top |  |
| 20 | Outrider's Leather Pants (22740) | 63.2 |  |  |  | 63.2 | 45.0 | 68.5 | 55.4 | 64.5 | 80.2 | 84.0 | top |  |
| 22 | Direwing Legguards (13075) | 72.2 |  |  |  | 72.2 | 59.8 | 72.3 | 64.3 | 68.0 | 80.4 | 82.7 | top |  |
| 24 | Deathbone Legguards (14623) | 69.5 |  |  | 5.5 | 74.9 | 69.5 | 69.8 | 65.0 | 73.0 | 79.3 | 81.8 | top |  |
| 26 | Enchanted Thorium Leggings (12619) | 75.2 |  |  |  | 75.2 | 69.6 | 70.5 | 65.7 | 71.4 | 79.0 | 81.5 | top |  |
| 27 | Reinforced Muck Protectors (279902) | 74.5 |  |  |  | 74.5 | 68.7 | 69.6 | 64.8 | 70.7 | 78.3 | 80.7 | top |  |
| 31 | Legplates of Reinforced Crystal (280024) | 67.9 |  |  |  | 67.9 | 60.2 | 65.8 | 57.8 | 61.2 | 74.0 | 77.0 | guide |  |
| 34 | Lightforge Legplates (16728) | 66.7 |  |  | 2.0 | 68.7 | 59.4 | 67.7 | 61.4 | 63.8 | 74.3 | 76.3 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Titanic Leggings (22385) | 64.2 |  |  |  | 64.2 | 76.3 | 59.5 | 56.3 | 54.1 | 65.0 | 74.8 | top, guide |  |
| 43 | Savage Gladiator Leggings (11728) | 56.7 |  |  | 3.1 | 59.9 | 47.5 | 61.0 | 53.8 | 58.6 | 68.7 | 70.7 | set partner |  |
| 47 | Beaststalker's Pants (16678) | 50.6 |  |  | 3.2 | 53.9 | 40.5 | 59.2 | 50.6 | 55.3 | 65.8 | 68.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Imperial Plate Leggings (12429) | 58.5 |  |  | 6.4 | 64.8 | 58.5 | 60.8 | 56.8 | 58.2 | 66.6 | 67.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 52 | Handcrafted Mastersmith Leggings (13498) | 59.0 |  |  |  | 59.0 | 49.8 | 54.0 | 49.0 | 53.5 | 63.9 | 66.0 | guide |  |
| 60 | Krol'dok Warplate Legplates (287013) | 58.0 |  |  |  | 58.0 | 53.2 | 53.8 | 49.9 | 55.5 | 61.2 | 63.1 | unvalued: set not in the sim |  |
| 77 | Shadowcraft Pants (16709) | 42.6 |  |  | 3.2 | 45.9 | 32.1 | 49.9 | 42.1 | 47.7 | 57.0 | 59.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Blademaster Leggings (12963) | 43.5 |  |  |  | 43.5 | 48.0 | 41.3 | 37.8 | 47.6 | 44.9 | 52.9 | guide |  |
| 144 | Defias Enforcer's Legguards (276746) | 29.9 |  |  |  | 29.9 | 28.7 | 31.6 | 27.9 | 29.4 | 36.1 | 41.0 | unvalued: set not in the sim |  |
| 158 | Stormshroud Pants (15057) | 23.6 |  |  | 1.7 | 25.4 | 23.3 | 30.2 | 21.6 | 29.9 | 33.8 | 38.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 173 | Wildheart Kilt (16719) | 28.1 |  |  | 3.5 | 31.7 | 28.6 | 29.2 | 27.6 | 29.0 | 32.5 | 33.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Kilt of Elements (16668) | 28.9 |  |  | 2.0 | 30.9 | 26.6 | 29.3 | 26.6 | 27.1 | 31.4 | 32.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Magister's Leggings (16687) | 19.6 |  |  | 2.0 | 21.6 | 25.4 | 16.2 | 17.1 | 16.7 | 19.4 | 22.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 211 | Dreadmist Leggings (16699) | 18.6 |  |  | 2.0 | 20.7 | 17.4 | 18.0 | 16.8 | 18.2 | 20.9 | 21.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 226 | Devout Skirt (16694) | 15.9 |  |  | 2.0 | 17.9 | 15.1 | 15.7 | 14.7 | 15.8 | 18.1 | 18.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (43 of 1790 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sabatons of Glory (280906) | 75.0 |  |  | 5.4 | 80.4 | 71.2 | 73.8 | 68.1 | 77.9 | 87.0 | 89.8 | top, current: Battleplate of Glory: 3 piece bonus not modelled | yes |
| 2 | Monolith Sabatons (278439) | 75.2 |  |  |  | 75.2 | 77.2 | 68.3 | 67.1 | 70.0 | 76.5 | 82.4 | top |  |
| 3 | Greaves of Glory (280900) | 64.8 |  |  | 4.0 | 68.9 | 62.5 | 68.0 | 60.2 | 63.1 | 75.0 | 78.0 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Sabatons of Glory (273951) | 64.2 |  |  | 5.4 | 69.7 | 61.5 | 63.9 | 59.0 | 67.2 | 75.2 | 77.5 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 5 | Rootbreaker Boots (278214) | 67.2 |  |  |  | 67.2 | 55.9 | 67.7 | 60.4 | 63.5 | 74.8 | 76.8 | top |  |
| 6 | Sabatons of Heroism (226871) | 66.2 |  |  | 5.2 | 71.3 | 69.0 | 63.4 | 60.6 | 63.2 | 71.8 | 75.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Battleboots of Heroism (226857) | 62.6 |  |  | 5.2 | 67.8 | 68.8 | 60.1 | 58.4 | 58.3 | 66.8 | 71.5 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Pulsewalker Boots (278919) | 50.8 |  |  |  | 50.8 | 36.8 | 57.4 | 45.6 | 52.4 | 65.9 | 69.5 | top |  |
| 9 | Defiler's Plate Greaves (20208) | 57.5 |  |  | 2.5 | 59.9 | 50.2 | 60.1 | 53.9 | 56.7 | 66.5 | 68.3 | top |  |
| 10 | Greaves of Glory (273947) | 54.9 |  |  | 4.0 | 59.0 | 53.8 | 58.9 | 51.8 | 54.3 | 64.8 | 67.5 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 11 | Grimy Metal Boots (18521) | 63.1 |  |  |  | 63.1 | 57.6 | 60.2 | 55.7 | 60.9 | 64.6 | 67.3 | top, guide |  |
| 12 | Earthshaker Sabatons (278961) | 59.6 |  |  |  | 59.6 | 47.3 | 52.8 | 47.4 | 53.6 | 65.3 | 67.2 | top |  |
| 13 | Boots of Valor (16734) | 56.6 |  |  | 4.7 | 61.3 | 53.0 | 58.2 | 53.4 | 56.9 | 65.2 | 66.8 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Boots of Emerald Lightning (278444) | 53.9 |  |  |  | 53.9 | 49.5 | 53.0 | 47.6 | 50.0 | 60.8 | 66.7 | top |  |
| 15 | Ribsteel Footguards (13259) | 59.0 |  |  |  | 59.0 | 48.6 | 57.5 | 51.5 | 54.7 | 64.8 | 66.4 | top, guide |  |
| 16 | Shalehusk Boots (11787) | 61.4 |  |  |  | 61.4 | 54.0 | 57.2 | 52.5 | 60.2 | 62.2 | 65.3 | top |  |
| 17 | Stillwater Striders (278930) | 45.9 |  |  |  | 45.9 | 31.4 | 52.8 | 41.2 | 48.9 | 61.6 | 65.1 | top |  |
| 18 | Depleted Thorium Sabatons (279263) | 60.2 |  |  |  | 60.2 | 53.5 | 55.7 | 51.5 | 53.1 | 61.6 | 63.4 | top |  |
| 19 | Defiler's Lamellar Greaves (20181) | 54.0 |  |  |  | 54.0 | 45.2 | 55.0 | 48.9 | 51.2 | 60.5 | 62.4 | top |  |
| 20 | Foreststalker Treads (278480) | 44.4 |  |  |  | 44.4 | 31.2 | 49.4 | 39.0 | 46.1 | 58.0 | 61.2 | top |  |
| 21 | Sapphiron's Scale Boots (13070) | 54.4 |  |  |  | 54.4 | 45.7 | 53.5 | 48.1 | 50.7 | 59.5 | 61.2 | top, guide |  |
| 22 | Deathbone Sabatons (14621) | 50.3 |  |  | 5.5 | 55.8 | 52.4 | 52.6 | 49.0 | 54.7 | 59.1 | 61.0 | top |  |
| 26 | Direclaw Greaves (278459) | 50.0 |  |  |  | 50.0 | 47.5 | 52.1 | 45.1 | 46.5 | 56.0 | 58.9 | top |  |
| 29 | Ashleaf Treads (278409) | 53.0 |  |  |  | 53.0 | 58.1 | 44.5 | 44.5 | 49.3 | 52.7 | 58.4 | top |  |
| 30 | Sentinel's Sabatons (250562) | 52.1 |  |  |  | 52.1 | 49.4 | 49.1 | 45.9 | 51.5 | 55.5 | 57.5 | top |  |
| 32 | Broodweaver's Sabatons (279496) | 53.9 |  |  |  | 53.9 | 47.0 | 49.8 | 45.4 | 46.1 | 55.0 | 56.5 | top |  |
| 34 | Beaststalker's Boots (16675) | 41.2 |  |  | 3.2 | 44.5 | 32.7 | 48.0 | 41.0 | 45.1 | 54.0 | 55.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Corpselight Greaves (14537) | 53.8 |  |  |  | 53.8 | 45.0 | 49.1 | 46.6 | 46.6 | 54.9 | 55.7 | top |  |
| 37 | Savage Gladiator Greaves (11731) | 43.4 |  |  | 3.1 | 46.6 | 36.9 | 48.0 | 42.2 | 46.0 | 53.9 | 55.5 | set partner |  |
| 40 | Defiler's Chain Greaves (20154) | 43.5 |  |  | 2.5 | 45.9 | 34.9 | 46.5 | 40.5 | 44.4 | 53.0 | 54.4 | set partner |  |
| 42 | Lightforge Boots (16725) | 49.6 |  |  | 2.0 | 51.6 | 45.5 | 47.5 | 44.1 | 45.5 | 53.0 | 54.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Imperial Plate Boots (12426) | 42.7 |  |  | 6.4 | 49.1 | 44.6 | 46.3 | 43.4 | 44.2 | 50.4 | 51.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 58 | Windreaver Greaves (13967) | 37.3 |  |  |  | 37.3 | 35.0 | 38.6 | 34.3 | 35.6 | 43.5 | 48.5 | guide |  |
| 59 | Shadowcraft Boots (16711) | 33.9 |  |  | 3.2 | 37.1 | 28.4 | 40.0 | 34.4 | 38.2 | 45.6 | 48.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Defiler's Leather Boots (20186) | 38.9 |  |  | 2.5 | 41.3 | 32.3 | 41.3 | 36.6 | 40.2 | 47.0 | 48.1 | set partner |  |
| 92 | Furbolg Berserker's Boots (287033) | 36.5 |  |  |  | 36.5 | 30.2 | 33.8 | 30.1 | 33.5 | 40.8 | 42.4 | guide |  |
| 149 | Boots of Elements (16670) | 24.4 |  |  | 2.0 | 26.5 | 21.5 | 28.4 | 24.6 | 25.8 | 30.6 | 31.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 174 | Defias Enforcer's Prowlers (287021) | 26.1 |  |  |  | 26.1 | 22.6 | 23.1 | 21.9 | 23.7 | 26.7 | 26.8 | unvalued: set not in the sim |  |
| 191 | Dreadmist Sandals (16704) | 19.0 |  |  | 2.0 | 21.1 | 17.4 | 18.0 | 16.9 | 18.6 | 21.3 | 21.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 199 | Wildheart Boots (16715) | 16.7 |  |  | 3.5 | 20.2 | 17.4 | 18.2 | 17.1 | 17.9 | 20.6 | 20.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Devout Sandals (16691) | 11.9 |  |  | 2.0 | 13.9 | 11.8 | 12.2 | 11.4 | 12.3 | 14.2 | 14.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Magister's Boots (16682) | 10.4 |  |  | 2.0 | 12.4 | 10.8 | 11.2 | 10.4 | 11.1 | 12.6 | 12.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 230 | Stormcloth Boots (10039) | 12.1 |  |  |  | 12.1 | 9.8 | 10.2 | 9.5 | 10.4 | 12.2 | 12.6 | unvalued: set not in the sim |  |

## finger (44 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Basaltus' Seal (278269) | 46.7 |  |  |  | 46.7 | 46.5 | 44.4 | 43.2 | 48.0 | 51.5 | 52.6 | top | yes |
| 2 | The Uncertain Circle (278945) | 26.2 |  |  |  | 26.2 | 12.2 | 27.8 | 21.4 | 29.5 | 37.6 | 39.5 | top |  |
| 3 | Nordrassil's Ward (279518) | 33.1 |  |  |  | 33.1 | 31.1 | 30.1 | 28.4 | 34.5 | 35.7 | 37.0 | top |  |
| 4 | Gloomrunner's Ring (278426) | 27.9 |  |  |  | 27.9 | 31.1 | 24.1 | 23.4 | 24.4 | 29.5 | 35.4 | top, current | yes |
| 5 | Band of Fallen Ambition (280212) | 25.1 |  |  |  | 25.1 | 32.5 | 24.0 | 23.9 | 23.6 | 27.2 | 33.8 | top |  |
| 6 | Warden's Signet of Vigilance (275984) | 23.7 |  |  |  | 23.7 | 17.6 | 18.6 | 16.4 | 26.3 | 28.9 | 30.4 | top, current |  |
| 7 | Cutthroat's Signet (272408) | 22.4 |  |  |  | 22.4 | 22.6 | 21.4 | 19.6 | 21.1 | 25.7 | 29.9 | top, guide |  |
| 8 | Myrmidon's Signet (2246) | 25.2 |  |  |  | 25.2 | 19.8 | 24.6 | 22.0 | 25.1 | 28.8 | 29.6 | top, guide |  |
| 9 | Drakeclaw Band of Eluding (10795, suffix 1769) | 22.3 |  |  |  | 22.3 | 19.1 | 23.9 | 21.1 | 29.4 | 26.4 | 28.9 | top |  |
| 10 | Watcher's Signet of Vigilance (275980) | 21.9 |  |  |  | 21.9 | 16.3 | 17.2 | 15.2 | 24.8 | 27.1 | 28.7 | top |  |
| 11 | Naglering (11669) | 18.1 | 8.1 |  |  | 26.2 | 24.8 | 24.3 | 23.3 | 26.9 | 27.6 | 28.4 | top |  |
| 12 | Warden's Signet of Ferocity (275981) | 22.4 |  |  |  | 22.4 | 27.5 | 16.6 | 18.4 | 18.4 | 20.0 | 23.2 | top |  |
| 13 | Innervating Band (18701) | 19.9 |  |  |  | 19.9 | 12.2 | 22.4 | 18.4 | 21.9 | 26.4 | 27.4 | top |  |
| 14 | Legionnaire's Band (19510) | 21.2 |  |  |  | 21.2 | 16.1 | 23.2 | 20.1 | 22.9 | 26.4 | 27.4 | top |  |
| 15 | Watcher's Signet of Ferocity (275976) | 20.8 |  |  |  | 20.8 | 26.1 | 15.2 | 16.9 | 16.8 | 18.4 | 21.6 | top |  |
| 16 | Ring of Root and Star (278506) | 19.9 |  |  |  | 19.9 | 13.6 | 15.3 | 13.4 | 21.3 | 24.6 | 25.9 | top |  |
| 17 | Nighthunt Signet (278547) | 20.6 |  |  |  | 20.6 | 15.9 | 21.8 | 19.0 | 21.6 | 24.6 | 25.9 | top |  |
| 18 | Ezra's Seal of Authenticity (276396) | 23.4 |  |  |  | 23.4 | 21.6 | 21.2 | 20.2 | 25.6 | 24.4 | 25.8 | top, guide |  |
| 19 | Ring of Last Light (278311) | 18.6 |  |  |  | 18.6 | 23.2 | 17.4 | 15.1 | 16.7 | 21.1 | 25.6 | top |  |
| 20 | Ring of Awareness (272409) | 21.9 |  |  |  | 21.9 | 22.3 | 20.4 | 19.6 | 25.4 | 24.4 | 25.6 | top |  |
| 21 | Tracker's Signet of Vigilance (275975) | 19.2 |  |  |  | 19.2 | 13.7 | 14.8 | 12.8 | 21.8 | 24.1 | 25.5 | top |  |
| 22 | Magma Forged Band (22255) | 18.9 |  |  |  | 18.9 | 13.2 | 21.2 | 17.9 | 20.8 | 24.3 | 25.3 | top |  |
| 23 | Prismatic Band of Eluding (12017, suffix 1772) | 18.8 |  |  |  | 18.8 | 14.2 | 20.6 | 17.7 | 24.2 | 22.4 | 24.5 | top |  |
| 24 | Band of the Steadfast Hero (22331) | 21.0 |  |  |  | 21.0 | 20.5 | 19.1 | 18.4 | 23.3 | 23.0 | 24.1 | top |  |
| 25 | Opal Ring of the Monkey (11980, suffix 614) | 18.4 |  |  |  | 18.4 | 11.8 | 19.5 | 16.2 | 19.3 | 23.2 | 24.0 | top |  |
| 26 | Sawyer Family Seal (276333) | 21.9 |  |  |  | 21.9 | 20.6 | 20.4 | 19.8 | 20.8 | 23.8 | 23.9 | top |  |
| 27 | Band of Flesh (13373) | 21.6 |  |  |  | 21.6 | 17.3 | 19.8 | 18.0 | 20.2 | 23.4 | 23.9 | top, guide |  |
| 28 | Tracker's Signet of Ferocity (275972) | 17.9 |  |  |  | 17.9 | 23.5 | 12.7 | 14.5 | 14.1 | 15.5 | 18.8 | top |  |
| 29 | Jungle Ring of Eluding (12016, suffix 1771) | 18.0 |  |  |  | 18.0 | 13.8 | 19.6 | 16.9 | 23.2 | 21.2 | 23.2 | top |  |
| 30 | Don Julio's Band (19325) | 16.6 |  |  |  | 16.6 | 22.1 | 14.4 | 12.7 | 13.8 | 18.2 | 23.1 | top, guide |  |
| 32 | Dark Iron Ring of Eluding (11945, suffix 1766) | 17.1 |  |  |  | 17.1 | 13.4 | 18.5 | 16.1 | 22.2 | 19.9 | 21.9 | top |  |
| 33 | Arctic Ring of Eluding (12014, suffix 1766) | 17.1 |  |  |  | 17.1 | 13.4 | 18.5 | 16.1 | 22.2 | 19.9 | 21.9 | top |  |
| 34 | Swamp Ring of Eluding (12015, suffix 1767) | 17.1 |  |  |  | 17.1 | 13.4 | 18.5 | 16.1 | 22.2 | 19.9 | 21.9 | top |  |
| 35 | Ouroboros Ring (260216) | 21.2 |  |  |  | 21.2 | 18.2 | 18.9 | 17.6 | 18.9 | 21.8 | 22.2 | top |  |
| 36 | Initiate's Signet of Ferocity (275968) | 16.4 |  |  |  | 16.4 | 22.1 | 11.2 | 13.1 | 12.5 | 13.9 | 17.1 | top |  |
| 43 | Band of the Bound Wyrm (278395) | 12.9 |  |  |  | 12.9 | 21.2 | 7.2 | 9.5 | 8.1 | 9.3 | 14.1 | top |  |
| 45 | Signet of Darkhallow (278981) | 14.2 |  |  |  | 14.2 | 20.4 | 9.3 | 10.7 | 9.9 | 10.8 | 15.4 | top |  |
| 51 | Venomvessel Ring (280015) | 13.9 |  |  |  | 13.9 | 19.8 | 8.3 | 10.1 | 9.3 | 11.2 | 14.8 | top, guide |  |
| 55 | Blackstone Ring (17713) | 12.9 |  |  |  | 12.9 | 19.4 | 8.5 | 10.5 | 9.6 | 10.4 | 13.7 | guide |  |
| 63 | Band of the Ogre King (18522) | 17.5 |  |  |  | 17.5 | 15.8 | 15.7 | 15.0 | 16.6 | 18.1 | 18.5 | guide |  |
| 69 | Rune Band of Wizardry (22339) | 11.1 |  |  |  | 11.1 | 17.2 | 6.9 | 8.2 | 6.9 | 8.3 | 12.1 | guide |  |
| 70 | Painweaver Band (13098) | 11.2 |  |  |  | 11.2 | 9.7 | 12.7 | 8.8 | 11.7 | 15.7 | 17.1 | guide |  |
| 79 | Signet of the Soulless Rider (284102) | 8.4 |  |  | 1.5 | 9.8 | 14.4 | 8.6 | 9.6 | 8.8 | 8.9 | 10.9 | set partner |  |
| 163 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (64 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Royal Seal of Eldre'Thalas (18466) | 31.6 |  |  |  | 31.6 | 32.4 | 31.6 | 31.3 | 30.9 | 35.4 | 35.4 | top, current | yes |
| 2 | Frostwolf Insignia Rank 6 (17909) | 23.0 |  |  |  | 23.0 | 21.0 | 21.8 | 20.4 | 30.2 | 22.6 | 25.6 | top, unvalued: unmodelled use |  |
| 3 | Onyxia Blood Talisman (18406) | 19.6 |  |  |  | 19.6 | 21.4 | 19.2 | 16.6 | 29.4 | 23.9 | 25.2 | top |  |
| 4 | Darkmoon Card: Heroism (19287) | 0.0 | 27.9 |  |  | 27.9 | 27.9 | 27.9 | 27.9 | 27.9 | 27.9 | 27.9 | top | yes |
| 5 | Seed of Eternity (278208) | 19.3 |  |  |  | 19.3 | 19.5 | 17.6 | 16.9 | 23.0 | 21.8 | 23.1 | top |  |
| 6 | Defender's Grip Stabilizer (272440) | 13.9 |  |  |  | 13.9 | 16.8 | 14.0 | 13.6 | 20.2 | 17.0 | 18.5 | top, guide |  |
| 7 | The Hanging Thread (278939) | 19.2 |  |  |  | 19.2 | 15.3 | 17.7 | 19.1 | 17.9 | 19.4 | 19.4 | top |  |
| 8 | Darkmoon Card: Maelstrom (19289) | 0.0 | 15.8 |  |  | 15.8 | 15.8 | 15.8 | 15.8 | 15.8 | 15.8 | 15.8 | top, guide |  |
| 9 | Smotts' Compass (4130) | 11.5 |  |  |  | 11.5 | 10.5 | 10.8 | 10.2 | 15.2 | 11.3 | 12.8 | top, guide |  |
| 10 | Mark of Tyranny (13966) | 11.5 |  |  |  | 11.5 | 10.5 | 10.8 | 10.2 | 15.2 | 11.3 | 12.8 | top, guide |  |
| 11 | Frostwolf Insignia Rank 3 (17906) | 11.5 |  |  |  | 11.5 | 10.5 | 10.8 | 10.2 | 15.2 | 11.3 | 12.8 | top, unvalued: unmodelled use |  |
| 12 | Frostwolf Insignia Rank 4 (17907) | 11.5 |  |  |  | 11.5 | 10.5 | 10.8 | 10.2 | 15.2 | 11.3 | 12.8 | top, unvalued: unmodelled use |  |
| 13 | Frostwolf Insignia Rank 5 (17908) | 11.5 |  |  |  | 11.5 | 10.5 | 10.8 | 10.2 | 15.2 | 11.3 | 12.8 | top, unvalued: unmodelled use |  |
| 14 | Arena Grand Master (19024) | 11.5 |  |  |  | 11.5 | 10.5 | 10.8 | 10.2 | 15.2 | 11.3 | 12.8 | top, guide: unmodelled use |  |
| 15 | Hand of Justice (11815) | 2.2 | 10.8 |  |  | 12.9 | 13.2 | 12.9 | 13.1 | 13.2 | 13.0 | 12.9 | top, guide |  |
| 16 | Prism of Duality (278304) | 4.9 | -1.1 |  |  | 3.8 | 12.6 | -0.3 | 2.1 | 0.1 | 0.5 | 4.5 | top |  |
| 17 | The Lion Horn of Stormwind (14557) | 8.6 |  |  |  | 8.6 | 10.3 | 8.7 | 8.3 | 12.4 | 10.4 | 11.4 | top, guide |  |
| 18 | Inverted Stopwatch (278975) | 7.5 |  |  |  | 7.5 | -2.2 | 7.8 | 8.8 | 12.3 | 6.5 | 9.4 | top |  |
| 19 | Smolderweb's Eye (13213) | 4.5 |  |  |  | 4.5 | 11.7 | 1.1 | 3.1 | 1.3 | 1.8 | 5.0 | top, guide |  |
| 20 | Heart of Wyrmthalak (22321) | 0.1 | 11.3 |  |  | 11.4 | 11.7 | 11.4 | 11.4 | 11.4 | 11.5 | 11.5 | top, guide |  |
| 21 | Shen'dralar Relic (277559) | 11.1 |  |  |  | 11.1 | 7.8 | 9.9 | 9.8 | 9.2 | 11.2 | 11.2 | top |  |
| 22 | Demon's Blood (10779) | 9.3 |  |  |  | 9.3 | 7.8 | 9.6 | 11.0 | 10.7 | 10.2 | 10.8 | top |  |
| 23 | Rune of the Guard Captain (19120) | 5.5 |  |  |  | 5.5 | 10.8 | 3.1 | 4.7 | 3.5 | 3.6 | 5.8 | top, guide |  |
| 24 | Scalding Flamehoof (280074) | 8.5 |  |  |  | 8.5 | 6.3 | 9.0 | 7.8 | 9.0 | 10.3 | 10.8 | top, guide |  |
| 25 | Relentless Raider's Seal (272060) | 10.5 |  |  |  | 10.5 | 7.7 | 9.0 | 8.7 | 8.9 | 10.7 | 10.7 | top |  |
| 26 | Defiler's Talisman (20072) | 10.3 |  |  |  | 10.3 | 7.8 | 8.2 | 7.7 | 8.9 | 10.5 | 10.6 | top, unvalued: unmodelled use |  |
| 27 | Fingerbreaker Stamp (276743) | 6.5 |  |  |  | 6.5 | 7.8 | 6.5 | 6.2 | 9.3 | 7.8 | 8.6 | top |  |
| 28 | Ultra-Flash Shadow Reflector (18639) | 6.8 |  |  |  | 6.8 | 3.5 | 7.0 | 9.1 | 6.0 | 6.7 | 6.8 | unvalued: unmodelled use |  |
| 29 | Parachute-Priest Pager (274761) | 6.8 |  |  |  | 6.8 | 3.5 | 7.0 | 9.1 | 6.0 | 6.7 | 6.8 | top |  |
| 30 | Sayaad Charm (284231) | 6.8 |  |  |  | 6.8 | 3.5 | 7.0 | 9.1 | 6.0 | 6.7 | 6.8 | top |  |
| 31 | Defiler's Talisman (21115) | 8.6 |  |  |  | 8.6 | 6.5 | 6.8 | 6.4 | 7.5 | 8.8 | 8.8 | unvalued: unmodelled use |  |
| 34 | Glimmering Mithril Insignia (10418) | 6.9 |  |  |  | 6.9 | 6.1 | 6.6 | 6.0 | 5.8 | 7.0 | 7.2 | unvalued: unmodelled use |  |
| 35 | Blackhand's Breadth (13965) | 1.4 |  |  |  | 1.4 | 1.3 | 4.3 | 0.8 | 2.5 | 5.5 | 7.0 | guide |  |
| 36 | Force of Will (11810) | 4.3 | 0.8 |  |  | 5.1 | 6.0 | 5.2 | 5.0 | 7.0 | 6.0 | 6.5 | guide |  |
| 37 | Behemoth Bones (280065) | 6.2 |  |  |  | 6.2 | 6.9 | 6.3 | 6.7 | 6.8 | 6.4 | 6.2 | guide |  |
| 41 | Counterattack Lodestone (18537) | 5.5 |  |  |  | 5.5 | 6.1 | 5.6 | 5.8 | 6.0 | 5.7 | 5.5 | guide |  |
| 42 | Cannonball Runner (13382) | 2.0 |  |  |  | 2.0 | 5.7 | 0.3 | 1.4 | 0.5 | 0.7 | 2.4 | guide: unmodelled use |  |
| 44 | Adaptive Combat Assistant (272437) | -0.4 | 2.0 |  |  | 1.6 | -3.0 | -0.7 | -1.8 | 2.5 | 4.9 | 5.5 | current |  |
| 60 | Heart of Noxxion (17744) | 0.9 |  |  |  | 0.9 | 0.6 | 1.0 | 0.9 | 0.7 | 0.9 | 0.8 | unvalued: unmodelled use |  |
| 64 | Hyper-Radiant Flame Reflector (18638) | 0.1 |  |  |  | 0.1 | 0.5 | 0.2 | 0.1 | 0.2 | 0.3 | 0.3 | unvalued: unmodelled use |  |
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
| 1 | Alcor's Sunrazor (14555) | 0.1 | 3.1 |  |  | 3.2 | 3.4 | 3.2 | 3.2 | 3.2 | 3.3 | 3.3 | top, current | yes |
| 2 | Pip's Skinner (12709) | 3.7 |  | -7.0 |  | -3.2 | -2.9 | -3.2 | -3.0 | -2.9 | -3.2 | -3.2 | top |  |
| 3 | Edge of Obsession (278670) | 16.5 |  | -27.6 |  | -11.1 | -17.8 | -8.2 | -12.0 | -8.9 | -5.0 | -4.1 | top |  |
| 4 | Secare'alas, Edge of Shattering Skies (278461) | 12.2 | -5.5 | -20.4 |  | -13.8 | -5.8 | -19.6 | -17.2 | -18.6 | -17.1 | -12.8 | top |  |
| 5 | Scarlet Kris (5267) | 16.7 |  | -36.2 |  | -19.5 | -25.4 | -18.4 | -21.4 | -18.6 | -15.1 | -14.4 | top |  |
| 6 | Julie's Dagger (6660) | 0.0 |  | -14.6 |  | -14.6 | -14.6 | -14.6 | -14.6 | -14.6 | -14.6 | -14.6 | top, unvalued: unmodelled chance on hit |  |
| 7 | Dark Whisper Blade (20720) | 6.0 |  | -22.1 |  | -16.1 | -16.8 | -16.9 | -17.2 | -16.7 | -16.2 | -15.7 | top |  |
| 8 | Bonescraper (13368) | 5.5 |  | -23.1 |  | -17.6 | -17.0 | -17.5 | -17.2 | -17.1 | -17.4 | -17.6 | top |  |
| 9 | Scout's Blade (19542) | 14.8 |  | -40.2 |  | -25.4 | -31.5 | -22.7 | -26.1 | -23.4 | -19.8 | -18.9 | top |  |
| 10 | Frightalon (14024) | 3.7 |  | -24.4 |  | -20.6 | -20.3 | -20.6 | -20.4 | -20.4 | -20.6 | -20.7 | top |  |
| 11 | Bone Slicing Hatchet (18737) | 14.8 |  | -41.9 |  | -27.0 | -33.1 | -24.3 | -27.8 | -25.0 | -21.4 | -20.6 | top |  |
| 12 | Blood Talon (12795) | 0.0 | 0.1 | -20.6 |  | -20.6 | -20.6 | -20.6 | -20.6 | -20.6 | -20.6 | -20.6 | top |  |
| 13 | Amalgamation Splitter (280207) | 19.1 |  | -47.4 |  | -28.3 | -35.6 | -26.1 | -29.9 | -26.6 | -22.2 | -21.2 | top |  |
| 14 | Tunnelweb Pincer (280085) | 13.1 |  | -40.6 |  | -27.5 | -31.9 | -25.7 | -29.3 | -26.5 | -22.6 | -21.4 | top |  |
| 15 | Felstriker (12590) | 0.0 | 13.6 | -35.5 |  | -21.9 | -21.9 | -21.9 | -21.9 | -21.9 | -21.9 | -21.9 | top, guide |  |
| 16 | Dire Nail of the Bear (10828, suffix 1198) | 11.8 |  | -40.6 |  | -28.9 | -30.9 | -30.1 | -29.9 | -29.8 | -28.6 | -28.4 | top |  |
| 16 | Dire Nail of the Monkey (10828, suffix 604) | 14.2 |  | -40.6 |  | -26.4 | -31.6 | -25.8 | -27.4 | -26.1 | -23.4 | -22.8 | top |  |
| 16 | Dire Nail of the Monkey (10828, suffix 603) | 14.2 |  | -40.6 |  | -26.4 | -31.8 | -25.4 | -27.1 | -25.9 | -22.9 | -22.4 | top |  |
| 17 | Stormwraith's Talon (278220) | 14.6 |  | -47.3 |  | -32.7 | -41.9 | -33.7 | -38.5 | -31.3 | -24.6 | -22.8 | top |  |
| 18 | Lefty's Brass Knuckle (22317) | 13.3 |  | -43.5 |  | -30.1 | -34.3 | -26.6 | -29.6 | -27.4 | -24.8 | -23.8 | top |  |
| 19 | Tooth of the Matriarch (280021) | 9.3 |  | -41.6 |  | -32.3 | -36.5 | -28.1 | -32.4 | -29.9 | -26.0 | -24.6 | top |  |
| 20 | King Mosh's Tooth (286613) | 11.3 |  | -42.3 |  | -30.9 | -35.0 | -27.9 | -30.5 | -28.6 | -26.2 | -25.6 | top |  |
| 21 | Flurry Axe (871) | 0.0 | 18.4 | -44.0 |  | -25.6 | -25.6 | -25.6 | -25.6 | -25.6 | -25.6 | -25.6 | top |  |
| 23 | Iceblade Hacker (13952) | 0.0 | 79.2 | -107.1 |  | -27.9 | -27.9 | -27.9 | -27.9 | -27.9 | -27.9 | -27.9 | top, guide |  |
| 24 | Eskhandar's Right Claw (18203) | 0.0 | -3.5 | -24.9 |  | -28.4 | -28.4 | -28.4 | -28.4 | -28.4 | -28.4 | -28.4 | top |  |
| 26 | Quel'Serrar (18348) | 9.4 | 17.4 | -56.6 |  | -29.9 | -32.1 | -31.8 | -32.2 | -31.1 | -29.7 | -29.6 | top, guide |  |
| 27 | Hookfang Shanker (11635) | 0.0 | 2.1 | -32.0 |  | -29.9 | -29.9 | -29.9 | -29.9 | -29.9 | -29.9 | -29.9 | top |  |
| 28 | Riftbite (278665) | 0.0 |  | -30.1 |  | -30.1 | -30.1 | -30.1 | -30.1 | -30.1 | -30.1 | -30.1 | top |  |
| 31 | Darrowspike (13984) | 0.0 | 3.1 | -33.4 |  | -30.2 | -30.2 | -30.2 | -30.2 | -30.2 | -30.2 | -30.2 | top |  |
| 32 | Mirah's Song (15806) | 11.3 |  | -47.5 |  | -36.0 | -39.0 | -33.3 | -35.5 | -33.9 | -32.0 | -31.1 | guide |  |
| 49 | Talon of Tor'Rel (280012) | 7.2 |  | -45.6 |  | -38.4 | -39.0 | -39.2 | -39.2 | -38.6 | -38.2 | -38.2 | guide |  |
| 53 | Enchanted Azsharite Felbane Dagger (10697) | 3.3 |  | -43.2 |  | -39.9 | -39.5 | -39.9 | -39.7 | -39.6 | -39.9 | -39.9 | unvalued: unmodelled use |  |
| 56 | Scaleguard Scimitar (280022) | 21.6 |  | -64.0 |  | -42.4 | -43.3 | -43.8 | -44.1 | -43.2 | -40.8 | -40.6 | guide |  |
| 68 | Silent Fang (13953) | 0.0 |  | -45.4 |  | -45.4 | -45.4 | -45.4 | -45.4 | -45.4 | -45.4 | -45.4 | unvalued: unmodelled chance on hit |  |
| 71 | Ironfoe (11684) | 0.0 | 39.4 | -85.2 |  | -45.8 | -45.8 | -45.8 | -45.8 | -45.8 | -45.8 | -45.8 | guide |  |
| 72 | Greenhammer (279261) | 20.9 |  | -71.7 |  | -50.8 | -49.0 | -54.1 | -54.5 | -53.6 | -50.0 | -46.0 | guide |  |
| 93 | Ironwood Blade (279259) | 18.0 |  | -78.3 |  | -60.3 | -54.9 | -65.5 | -64.0 | -64.4 | -62.6 | -59.0 | guide |  |
| 99 | Fist of Stone (17733) | 9.4 |  | -67.2 |  | -57.7 | -60.0 | -59.6 | -60.1 | -59.0 | -57.5 | -57.5 | unvalued: unmodelled chance on hit |  |
| 109 | Hurd Smasher (13198) | 0.0 |  | -60.2 |  | -60.2 | -60.2 | -60.2 | -60.2 | -60.2 | -60.2 | -60.2 | unvalued: unmodelled chance on hit |  |
| 117 | Cinderedge Crescent (280029) | 11.8 |  | -78.8 |  | -67.0 | -68.8 | -67.2 | -69.3 | -67.3 | -64.7 | -64.0 | guide |  |
| 118 | Fist of Stone (17943) | 2.8 |  | -67.2 |  | -64.4 | -64.7 | -64.5 | -64.8 | -64.8 | -64.3 | -64.2 | unvalued: unmodelled chance on hit |  |
| 126 | Fist of the Damned (10804) | 2.1 |  | -69.2 |  | -67.1 | -66.7 | -67.1 | -67.2 | -66.1 | -66.6 | -66.4 | unvalued: unmodelled chance on hit |  |
| 129 | Jang'thraze the Protector (9380) | 0.0 |  | -67.2 |  | -67.2 | -67.2 | -67.2 | -67.2 | -67.2 | -67.2 | -67.2 | unvalued: unmodelled use, chance on hit |  |
| 130 | Jang'thraze the Protector (11086) | 0.0 |  | -67.2 |  | -67.2 | -67.2 | -67.2 | -67.2 | -67.2 | -67.2 | -67.2 | unvalued: unmodelled use, chance on hit |  |
| 168 | Blade of Senseless Slaughter (284101) | 12.5 |  | -100.3 | 1.5 | -86.3 | -88.2 | -85.8 | -87.0 | -85.7 | -84.3 | -83.8 | set partner |  |
| 180 | Krol Blade (2244) | 8.8 |  | -103.2 |  | -94.3 | -95.0 | -92.1 | -95.8 | -93.5 | -89.9 | -88.2 | guide |  |
| 190 | Thrash Blade (17705) | 0.0 | 24.2 | -116.0 |  | -91.8 | -91.8 | -91.8 | -91.8 | -91.8 | -91.8 | -91.8 | guide |  |
| 195 | Dal'Rend's Sacred Charge (12940) | 3.1 |  | -102.7 |  | -99.5 | -99.2 | -96.5 | -100.0 | -98.2 | -95.2 | -93.5 | guide |  |
| 208 | Serenity (12781) | 0.0 |  | -101.0 |  | -101.0 | -101.0 | -101.0 | -101.0 | -101.0 | -101.0 | -101.0 | unvalued: unmodelled chance on hit |  |
| 234 | Demonfork (12621) | 0.0 |  | -117.8 |  | -117.8 | -117.8 | -117.8 | -117.8 | -117.8 | -117.8 | -117.8 | unvalued: unmodelled chance on hit |  |

## offhand (28 of 1097 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bulwark of Lost Seasons (278216) | 250.3 |  |  |  | 250.3 | 231.5 | 240.2 | 222.6 | 224.3 | 263.6 | 268.7 | top |  |
| 2 | Barrow Bastion (278992) | 245.9 |  |  |  | 245.9 | 226.1 | 235.4 | 218.2 | 224.1 | 257.7 | 263.7 | top, current | yes |
| 3 | Crystalline Rampart (278658) | 245.0 |  |  |  | 245.0 | 232.7 | 232.0 | 216.7 | 212.3 | 253.3 | 261.4 | top |  |
| 4 | The Immovable Object (19321) | 236.5 |  |  |  | 236.5 | 219.2 | 227.2 | 211.8 | 210.1 | 249.4 | 253.2 | top, guide |  |
| 5 | Evergreen Shield (279262) | 229.8 |  |  |  | 229.8 | 209.9 | 222.7 | 202.8 | 202.7 | 244.4 | 250.2 | top, guide |  |
| 6 | Intricately Runed Shield (18696) | 215.9 |  |  |  | 215.9 | 201.0 | 208.2 | 194.1 | 192.0 | 227.8 | 231.5 | top, guide |  |
| 7 | Barrier Shield (18499) | 206.2 |  |  |  | 206.2 | 196.8 | 208.6 | 190.2 | 188.8 | 219.7 | 224.1 | top, guide |  |
| 8 | Petrified Bark Shield (18352) | 207.3 |  |  |  | 207.3 | 193.8 | 201.1 | 187.6 | 184.4 | 219.2 | 222.4 | top |  |
| 9 | Draconian Deflector (12602) | 205.4 |  |  |  | 205.4 | 191.8 | 197.9 | 183.5 | 186.3 | 217.2 | 221.7 | top, guide |  |
| 10 | Avalanchion's Stony Hide (18673) | 205.9 |  |  |  | 205.9 | 189.2 | 197.0 | 183.1 | 181.9 | 216.4 | 219.8 | top, guide |  |
| 11 | Bloodfur Bulwark (280063) | 201.3 |  |  |  | 201.3 | 189.8 | 202.2 | 183.7 | 183.4 | 213.7 | 217.9 | top, guide |  |
| 12 | Darrowshire Strongguard (14002) | 201.7 |  |  |  | 201.7 | 186.2 | 193.9 | 179.7 | 179.8 | 212.2 | 216.0 | top |  |
| 13 | Raptorscale Bulwark (280014) | 201.3 |  |  |  | 201.3 | 187.0 | 195.1 | 179.9 | 181.9 | 212.2 | 215.9 | top |  |
| 14 | Dreadguard's Protector (18756) | 197.8 |  |  |  | 197.8 | 183.6 | 191.2 | 177.4 | 175.2 | 207.4 | 211.2 | top, guide |  |
| 15 | Sacred Protector (16998) | 198.3 |  |  |  | 198.3 | 180.9 | 189.3 | 175.2 | 173.8 | 207.6 | 210.9 | top |  |
| 16 | Skullflame Shield (1168) | 199.2 | -2.1 |  |  | 197.1 | 180.3 | 190.5 | 177.2 | 172.5 | 206.5 | 210.1 | top |  |
| 17 | Triumphant Shield of the Monkey (15687, suffix 614) | 192.7 |  |  |  | 192.7 | 172.9 | 187.9 | 172.2 | 172.4 | 206.2 | 210.1 | top |  |
| 18 | Masterwork Shield of the Monkey (10271, suffix 612) | 191.8 |  |  |  | 191.8 | 172.2 | 187.2 | 171.6 | 171.7 | 205.3 | 209.2 | top |  |
| 19 | Hyperion Shield of the Monkey (10367, suffix 612) | 191.8 |  |  |  | 191.8 | 172.2 | 187.2 | 171.6 | 171.7 | 205.3 | 209.2 | top |  |
| 20 | Exalted Shield of the Monkey (14982, suffix 612) | 191.8 |  |  |  | 191.8 | 172.2 | 187.2 | 171.6 | 171.7 | 205.3 | 209.2 | top |  |
| 21 | Draconian Aegis of the Legion (22336) | 195.4 |  |  |  | 195.4 | 179.9 | 188.1 | 173.9 | 171.6 | 204.6 | 208.4 | top |  |
| 22 | Fatebound Buckler (279831) | 192.6 |  |  |  | 192.6 | 176.9 | 186.9 | 173.1 | 172.3 | 204.5 | 208.2 | top |  |
| 23 | Antique Bulwark (281637) | 193.4 |  |  |  | 193.4 | 179.0 | 185.2 | 171.7 | 174.3 | 203.8 | 207.9 | top |  |
| 24 | Argent Defender (13243) | 194.8 |  |  |  | 194.8 | 178.2 | 186.7 | 172.7 | 170.8 | 204.1 | 207.4 | top |  |
| 25 | Husk of Nerub'enkan (13529) | 194.2 |  |  |  | 194.2 | 177.8 | 186.2 | 172.4 | 171.2 | 203.6 | 206.9 | top |  |
| 26 | Rattlecage Buckler (14528) | 194.0 |  |  |  | 194.0 | 177.2 | 186.7 | 173.6 | 170.2 | 203.1 | 206.6 | top |  |
| 28 | Observer's Shield (18485) | 192.3 |  |  |  | 192.3 | 184.1 | 181.4 | 169.9 | 166.0 | 198.5 | 205.2 | top, guide |  |
| 60 | Blackskull Shield (1169) | 164.7 |  |  |  | 164.7 | 146.4 | 156.2 | 142.9 | 144.6 | 175.2 | 178.8 | guide |  |

## ranged (40 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 12.2 |  |  |  | 12.2 | 19.4 | 7.5 | 9.6 | 8.4 | 9.4 | 13.1 | top, current | yes |
| 2 | Wraithfang Knives (278260) | 12.3 |  |  |  | 12.3 | 19.2 | 7.4 | 9.4 | 8.3 | 9.5 | 13.2 | top |  |
| 3 | Eaglehorn Long Bow (13023) | 11.6 |  |  |  | 11.6 | 6.8 | 13.6 | 10.9 | 13.1 | 15.8 | 16.6 | top |  |
| 4 | Heartseeking Crossbow (13040) | 10.8 |  |  |  | 10.8 | 6.4 | 12.5 | 10.1 | 12.1 | 14.6 | 15.2 | top |  |
| 5 | Carapace Spine Crossbow (18738) | 11.8 |  |  |  | 11.8 | 8.0 | 11.6 | 9.9 | 11.8 | 14.1 | 14.4 | top |  |
| 6 | Ancient Bone Bow (18680) | 8.9 |  |  |  | 8.9 | 4.6 | 11.9 | 9.2 | 11.1 | 13.6 | 14.3 | top |  |
| 7 | Assassin's Throwing Axe (21135) | 8.9 |  |  |  | 8.9 | 4.6 | 11.9 | 9.2 | 11.1 | 13.6 | 14.3 | top |  |
| 8 | Escape Plan (287026) | 8.9 |  |  |  | 8.9 | 4.6 | 11.9 | 9.2 | 11.1 | 13.6 | 14.3 | top |  |
| 9 | Outrider's Bow (19558) | 11.8 |  |  |  | 11.8 | 8.2 | 11.2 | 9.8 | 11.5 | 13.7 | 14.0 | top |  |
| 10 | Gryphonwing Long Bow (13022) | 9.9 |  |  |  | 9.9 | 6.0 | 11.4 | 9.2 | 11.1 | 13.4 | 13.9 | top |  |
| 11 | Bloodseeker (19107) | 9.3 |  |  |  | 9.3 | 7.0 | 11.4 | 9.7 | 11.0 | 12.5 | 13.2 | top, guide |  |
| 12 | Archstrike Bow of the Beast (15289, suffix 990031) | 10.6 |  |  |  | 10.6 | 7.8 | 10.6 | 9.2 | 10.8 | 12.5 | 12.9 | top |  |
| 12 | Archstrike Bow of the Champion (15289, suffix 990176) | 9.9 |  |  |  | 9.9 | 9.2 | 8.9 | 8.5 | 10.3 | 10.7 | 11.0 | top |  |
| 12 | Archstrike Bow of the Monkey (15289, suffix 599) | 10.0 |  |  |  | 10.0 | 6.5 | 10.7 | 8.8 | 10.6 | 12.7 | 13.1 | top |  |
| 13 | Hawkeye Bow of the Beast (15296, suffix 990031) | 10.6 |  |  |  | 10.6 | 7.8 | 10.6 | 9.2 | 10.8 | 12.5 | 12.9 | top |  |
| 13 | Hawkeye Bow of the Champion (15296, suffix 990176) | 9.9 |  |  |  | 9.9 | 9.2 | 8.9 | 8.5 | 10.3 | 10.7 | 11.0 | top |  |
| 14 | Gorewood Bow (16996) | 11.1 |  |  |  | 11.1 | 8.2 | 10.4 | 9.2 | 10.8 | 12.6 | 12.8 | top, guide |  |
| 15 | Precisely Calibrated Boomstick (2100) | 6.3 |  |  |  | 6.3 | 3.6 | 9.8 | 6.2 | 8.3 | 11.4 | 12.7 | top, guide |  |
| 16 | Satyr's Bow (18323) | 4.8 |  |  |  | 4.8 | 12.2 | 1.4 | 3.5 | 1.9 | 2.1 | 5.5 | top, guide |  |
| 17 | Ogre Toothpick Shooter (18482) | 9.2 |  |  |  | 9.2 | 5.8 | 9.9 | 8.2 | 9.8 | 11.8 | 12.2 | top |  |
| 18 | Guttbuster (13139) | 7.8 |  |  |  | 7.8 | 4.9 | 10.2 | 8.2 | 9.6 | 11.3 | 11.9 | top |  |
| 19 | Deep Jungle Rifle (280020) | 8.9 |  |  |  | 8.9 | 11.8 | 6.3 | 7.3 | 7.0 | 7.7 | 9.3 | top, guide |  |
| 20 | Blackcrow (12651) | 6.2 |  |  |  | 6.2 | 11.6 | 3.9 | 5.0 | 4.0 | 5.0 | 8.2 | top, guide |  |
| 21 | Starlight Throwing Knives (278540) | 8.8 |  |  |  | 8.8 | 10.3 | 9.1 | 8.9 | 11.2 | 10.0 | 10.8 | top |  |
| 22 | Outrider's Bow (19559) | 9.3 |  |  |  | 9.3 | 6.5 | 8.8 | 7.7 | 9.0 | 10.7 | 10.9 | top |  |
| 23 | Blasthorn Bow of the Beast (15288, suffix 990159) | 8.9 |  |  |  | 8.9 | 6.8 | 8.8 | 7.8 | 9.0 | 10.4 | 10.7 | top |  |
| 23 | Blasthorn Bow of the Champion (15288, suffix 990160) | 8.7 |  |  |  | 8.7 | 8.1 | 7.7 | 7.3 | 9.1 | 9.3 | 9.7 | top |  |
| 23 | Blasthorn Bow of the Monkey (15288, suffix 596) | 8.3 |  |  |  | 8.3 | 5.4 | 8.8 | 7.4 | 8.8 | 10.6 | 10.9 | top |  |
| 24 | Quillfire Bow of the Monkey (15295, suffix 596) | 8.3 |  |  |  | 8.3 | 5.4 | 8.8 | 7.4 | 8.8 | 10.6 | 10.9 | top |  |
| 25 | Burnside Rifle of the Beast (15324, suffix 990159) | 8.9 |  |  |  | 8.9 | 6.8 | 8.8 | 7.8 | 9.0 | 10.4 | 10.7 | top |  |
| 25 | Burnside Rifle of the Champion (15324, suffix 990160) | 8.7 |  |  |  | 8.7 | 8.1 | 7.7 | 7.3 | 9.1 | 9.3 | 9.7 | top |  |
| 25 | Burnside Rifle of the Monkey (15324, suffix 596) | 8.3 |  |  |  | 8.3 | 5.4 | 8.8 | 7.4 | 8.8 | 10.6 | 10.9 | top |  |
| 26 | Sharpshooter Harquebus of the Beast (15325, suffix 990159) | 8.9 |  |  |  | 8.9 | 6.8 | 8.8 | 7.8 | 9.0 | 10.4 | 10.7 | top |  |
| 26 | Sharpshooter Harquebus of the Champion (15325, suffix 990160) | 8.7 |  |  |  | 8.7 | 8.1 | 7.7 | 7.3 | 9.1 | 9.3 | 9.7 | top |  |
| 26 | Sharpshooter Harquebus of the Monkey (15325, suffix 596) | 8.3 |  |  |  | 8.3 | 5.4 | 8.8 | 7.4 | 8.8 | 10.6 | 10.9 | top |  |
| 28 | Ankle Slicers (284587) | 9.9 |  |  |  | 9.9 | 8.3 | 8.4 | 8.1 | 9.2 | 10.1 | 10.1 | top |  |
| 35 | Willey's Portable Howitzer (13380) | 9.6 |  |  |  | 9.6 | 7.9 | 8.1 | 7.7 | 8.8 | 9.8 | 9.8 | top |  |
| 38 | Burstshot Harquebus (13248) | 8.7 |  |  |  | 8.7 | 7.2 | 7.3 | 7.0 | 8.0 | 8.8 | 8.8 | top |  |
| 39 | Truesight Rifle (280083) | 5.5 |  |  |  | 5.5 | 4.9 | 6.3 | 4.5 | 5.8 | 7.8 | 8.5 | guide |  |
| 42 | Crystal Slugthrower (20722) | 7.1 |  |  |  | 7.1 | 6.7 | 6.5 | 6.5 | 7.0 | 7.2 | 7.2 | top |  |

