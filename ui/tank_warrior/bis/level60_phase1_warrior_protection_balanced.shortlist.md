# Shortlist: warrior_protection_balanced

Made 2026-12-17 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `492f453c95eda7bc187e`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.6% (above 8% hit), Defense 332.0 (below 440 Defense), miss+dodge+parry+block 48.2% (below uncrushable).

Final set: hit 7.6% (below 8% hit), Defense 354.0 (below 440 Defense), miss+dodge+parry+block 51.1% (below uncrushable).

Weights per point (the six largest):

- current: Crit 4.0766, MeleeHaste 3.0232, Expertise -1.5053, Hit 0.7909, Block -0.5103, Dodge 0.4780
- below 8% hit: Hit 5.8644, Parry 2.6401, Crit 2.5213, Dodge 2.1360, Expertise -0.8661, BlockValue 0.4513
- above 8% hit: Crit 4.0194, MeleeHaste 3.1690, Expertise -1.5480, Hit 0.7415, Dodge 0.4219, BlockValue 0.4206
- below 440 Defense: Expertise 5.9199, MeleeHaste 4.8542, Dodge 4.4283, Parry 4.0242, Crit 2.8537, Block 1.3542
- above 440 Defense: Dodge 4.7791, Parry 4.4382, Expertise 4.3763, MeleeHaste 4.3441, Crit 2.5366, Defense 0.6398
- below uncrushable: Crit 3.8216, Parry 3.1549, Dodge 3.0940, MeleeHaste 2.8364, Block 1.1296, Expertise -0.7930
- above uncrushable: Crit 3.6715, Parry 2.3337, MeleeHaste 1.7994, Dodge 1.6945, Expertise -0.8198, BlockValue 0.4355

## head (42 of 2022 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greathelm of Glory (280910) | 31.9 |  |  |  | 31.9 | 35.9 | 31.8 | 47.9 | 49.5 | 36.9 | 31.1 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 2 | Helm of Wrath (16963) | 38.7 |  |  |  | 38.7 | 42.5 | 38.7 | 46.1 | 49.1 | 43.0 | 36.9 | top, unvalued: Battlegear of Wrath: 3 piece bonus not modelled |  |
| 3 | Helm of the Unbreakable (278315) | 29.9 |  |  |  | 29.9 | 33.2 | 29.8 | 46.0 | 46.8 | 33.9 | 28.9 | top, current | yes |
| 4 | Helm of Glory (280904) | 40.6 |  |  | 2.8 | 43.5 | 38.1 | 43.5 | 44.6 | 45.2 | 42.2 | 37.9 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 5 | Faceguard of Heroism (226869) | 31.5 |  |  | 2.0 | 33.5 | 36.4 | 33.5 | 39.4 | 42.4 | 36.9 | 31.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Greathelm of the Colossus (278258) | 34.4 |  |  |  | 34.4 | 39.0 | 34.2 | 35.5 | 36.5 | 33.1 | 30.0 | top |  |
| 7 | Helm of the Empty Vessel (278432) | 28.8 |  |  |  | 28.8 | 29.1 | 28.8 | 38.7 | 38.3 | 29.3 | 26.1 | top |  |
| 8 | Vanguard Greathelm (279490) | 30.8 |  |  |  | 30.8 | 32.6 | 31.0 | 35.6 | 38.5 | 33.7 | 28.7 | top |  |
| 9 | Crown of Heroism (226860) | 35.0 |  |  | 2.0 | 36.9 | 34.8 | 36.9 | 37.2 | 38.1 | 36.2 | 33.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Lionheart Helm (12640) | 29.9 |  |  |  | 29.9 | 36.5 | 29.6 | 27.2 | 26.9 | 27.6 | 25.1 | top, guide |  |
| 11 | Helm of Valor (16731) | 29.6 |  |  | 1.9 | 31.5 | 32.8 | 31.6 | 34.5 | 36.2 | 32.2 | 28.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Crown of the Crescent Hunt (278302) | 23.4 |  |  |  | 23.4 | 36.0 | 23.9 | 30.5 | 32.5 | 26.6 | 21.9 | top |  |
| 13 | Thaloruun, Crown of the Wild King (278488) | 25.0 |  |  |  | 25.0 | 27.4 | 24.9 | 35.3 | 35.0 | 27.7 | 24.5 | top |  |
| 14 | Helm of the Executioner (22411) | 28.1 |  |  |  | 28.1 | 35.0 | 27.9 | 29.3 | 29.6 | 26.6 | 23.9 | top, guide |  |
| 15 | Roostkeeper's Visage (278273) | 20.1 |  |  |  | 20.1 | 24.7 | 20.1 | 33.9 | 35.0 | 25.3 | 21.4 | top |  |
| 16 | Crown of the Blackmaw (278960) | 34.1 |  |  |  | 34.1 | 32.0 | 34.0 | 33.9 | 35.0 | 33.4 | 30.2 | top |  |
| 17 | Enchanted Thorium Helm (12620) | 26.4 |  |  |  | 26.4 | 29.3 | 26.4 | 31.7 | 34.8 | 29.9 | 25.2 | top, guide |  |
| 18 | Mask of the Dreadmother (278936) | 21.3 |  |  |  | 21.3 | 27.9 | 21.4 | 30.4 | 33.6 | 27.4 | 22.5 | top |  |
| 19 | The Black Helm (276071) | 25.9 |  |  |  | 25.9 | 28.5 | 25.9 | 30.9 | 33.6 | 29.0 | 24.7 | top |  |
| 20 | Helm of Narv (2245) | 25.4 |  |  |  | 25.4 | 28.9 | 25.8 | 30.8 | 32.5 | 27.6 | 23.9 | top |  |
| 21 | Helm of Awareness (18313) | 21.1 |  |  |  | 21.1 | 23.6 | 21.1 | 29.6 | 31.3 | 25.9 | 20.8 | top |  |
| 22 | Stalwart Helm (250599) | 21.4 |  |  |  | 21.4 | 31.2 | 21.4 | 21.4 | 21.7 | 20.1 | 17.8 | top |  |
| 23 | Golem Skull Helm (11746) | 23.9 |  |  |  | 23.9 | 26.6 | 23.8 | 28.4 | 31.1 | 26.9 | 22.9 | top |  |
| 24 | Lightforge Helm (16727) | 26.6 |  |  | 0.7 | 27.2 | 28.1 | 27.4 | 29.4 | 31.0 | 27.7 | 24.5 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Mask of Festering Madness (278237) | 18.9 |  |  |  | 18.9 | 30.6 | 19.1 | 25.3 | 26.3 | 21.6 | 18.1 | top |  |
| 28 | Outlaw's Collar (279253) | 25.4 |  |  |  | 25.4 | 27.0 | 25.8 | 29.4 | 30.6 | 27.8 | 24.2 | top, guide |  |
| 29 | Crown of Vigilance (278451) | 29.9 |  |  |  | 29.9 | 27.4 | 30.0 | 29.4 | 30.4 | 29.3 | 26.1 | top |  |
| 34 | Ancient Giant's Gaze (284270) | 27.1 |  |  |  | 27.1 | 26.6 | 27.1 | 27.7 | 29.1 | 26.6 | 23.9 | top |  |
| 41 | Savage Gladiator Helm (11729) | 21.1 |  |  | 1.6 | 22.6 | 24.8 | 22.9 | 26.4 | 27.7 | 24.1 | 21.1 | set partner |  |
| 43 | Beaststalker's Cap (16677) | 19.1 |  |  | 1.4 | 20.6 | 24.1 | 20.9 | 25.2 | 27.1 | 22.9 | 19.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Grand Crusader's Helm (18718) | 25.6 |  |  |  | 25.6 | 25.4 | 25.6 | 26.4 | 26.9 | 25.1 | 22.6 | top |  |
| 47 | Imperial Plate Helm (12427) | 23.1 |  |  | 1.3 | 24.4 | 24.1 | 24.4 | 25.2 | 26.2 | 24.1 | 21.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 57 | Mask of the Unforgiven (13404) | 13.9 |  |  |  | 13.9 | 24.6 | 13.8 | 16.5 | 16.5 | 14.9 | 12.7 | guide |  |
| 62 | Shadowcraft Cap (16707) | 16.1 |  |  | 1.4 | 17.4 | 21.4 | 17.8 | 22.4 | 23.9 | 20.0 | 17.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Defias Enforcer's Mask (287019) | 12.0 |  |  |  | 12.0 | 12.8 | 11.9 | 20.8 | 19.4 | 12.6 | 11.6 | guide: set not in the sim |  |
| 116 | Coif of Elements (16667) | 15.0 |  |  | 0.7 | 15.7 | 15.4 | 15.8 | 16.4 | 17.1 | 15.6 | 14.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Wildheart Cowl (16720) | 9.1 |  |  | 1.6 | 10.7 | 10.6 | 10.7 | 11.3 | 11.6 | 10.7 | 9.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Dreadmist Mask (16698) | 7.8 |  |  | 0.7 | 8.4 | 8.4 | 8.6 | 9.5 | 9.6 | 8.7 | 7.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Devout Crown (16693) | 6.8 |  |  | 0.7 | 7.5 | 7.5 | 7.7 | 8.4 | 8.5 | 7.7 | 7.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Magister's Crown (16686) | 5.9 |  |  | 0.7 | 6.6 | 6.5 | 6.7 | 7.3 | 7.4 | 6.7 | 6.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Twilight Cultist Cowl (20408) | 1.8 |  |  |  | 1.8 | 1.7 | 1.8 | 1.7 | 1.9 | 1.8 | 1.5 | unvalued: set not in the sim |  |
| 228 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (36 of 532 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Locket of Forbidden Love (279498) | 9.9 |  |  |  | 9.9 | 10.2 | 10.0 | 18.1 | 16.6 | 11.6 | 10.2 | top |  |
| 2 | Hunter's Trophy (278980) | 7.3 |  |  |  | 7.3 | 17.8 | 7.4 | 10.6 | 10.3 | 8.0 | 6.5 | top |  |
| 3 | Great Bear's Mark (278323) | 6.8 |  |  |  | 6.8 | 9.5 | 6.7 | 17.8 | 17.1 | 9.7 | 8.2 | top |  |
| 4 | Oath of Elune (278538) | 8.6 |  |  |  | 8.6 | 12.2 | 8.6 | 16.1 | 17.4 | 13.4 | 10.4 | top |  |
| 5 | Gorget of Remorse (278475) | 7.6 |  |  |  | 7.6 | 11.1 | 7.5 | 16.9 | 14.9 | 8.1 | 7.6 | top, current | yes |
| 6 | Amulet of the Darkmoon (19491) | 9.2 |  |  |  | 9.2 | 13.2 | 9.4 | 13.4 | 14.7 | 11.7 | 9.7 | top, guide |  |
| 7 | Skywarden Pendant (278298) | 7.2 |  |  |  | 7.2 | 14.2 | 7.3 | 9.6 | 9.7 | 8.2 | 6.8 | top |  |
| 8 | Onyxia Tooth Pendant (18404) | 8.9 |  |  |  | 8.9 | 13.8 | 8.9 | 9.8 | 9.2 | 9.1 | 8.0 | top |  |
| 9 | Horn of Ve'han (275736) | 4.5 |  |  |  | 4.5 | 12.9 | 4.4 | 7.7 | 7.9 | 5.9 | 4.5 | top, guide |  |
| 10 | Talisman of Evasion (13177) | 1.8 |  |  |  | 1.8 | 7.3 | 1.7 | 9.9 | 12.0 | 8.0 | 4.6 | top |  |
| 11 | Riptide Pendant (278933) | 11.5 |  |  |  | 11.5 | 10.2 | 11.4 | 11.1 | 10.8 | 11.2 | 10.8 | top |  |
| 12 | Artifact Seeker's Pendant (277202) | 8.4 |  |  |  | 8.4 | 10.2 | 8.6 | 11.0 | 11.4 | 9.5 | 8.4 | top |  |
| 13 | Eskhandar's Collar (18205) | 10.4 |  |  | 0.7 | 11.2 | 9.9 | 11.1 | 10.8 | 10.5 | 10.9 | 10.4 | top |  |
| 14 | Verek's Collar (11755) | 4.2 |  |  |  | 4.2 | 7.2 | 4.2 | 10.2 | 11.1 | 8.2 | 6.0 | top |  |
| 15 | Beads of Ogre Might (22150) | 5.5 |  |  |  | 5.5 | 10.9 | 5.5 | 6.3 | 5.7 | 4.9 | 4.7 | top, guide |  |
| 16 | Evil Eye Pendant (18381) | 2.5 |  |  |  | 2.5 | 8.2 | 2.6 | 8.4 | 10.8 | 7.5 | 4.7 | top |  |
| 17 | Scout's Medallion (19534) | 6.2 |  |  |  | 6.2 | 9.2 | 6.5 | 9.7 | 10.6 | 8.2 | 6.6 | top |  |
| 18 | Everstaring Abomination Eye (284097) | 5.4 |  |  |  | 5.4 | 10.4 | 5.5 | 6.5 | 5.8 | 4.8 | 4.5 | top |  |
| 19 | Star of Mystaria (12103) | 3.5 |  |  |  | 3.5 | 10.1 | 3.5 | 4.2 | 3.5 | 2.8 | 2.5 | top |  |
| 20 | Whisperchain Amulet (278453) | 9.9 |  |  |  | 9.9 | 8.7 | 10.0 | 10.0 | 8.8 | 9.9 | 9.3 | top |  |
| 21 | Pendant of Celerity (22340) | 2.5 |  |  |  | 2.5 | 9.7 | 2.6 | 4.5 | 4.7 | 3.2 | 2.4 | top, guide |  |
| 22 | Woven Ivy Necklace (19159) | 6.5 |  |  |  | 6.5 | 8.4 | 6.7 | 8.9 | 9.4 | 7.7 | 6.6 | top |  |
| 23 | Shockseed Amulet (278546) | 9.2 |  |  |  | 9.2 | 8.0 | 9.4 | 9.4 | 8.7 | 9.2 | 8.7 | top |  |
| 24 | Medallion of Grand Marshal Morris (13091) | 2.2 |  |  |  | 2.2 | 6.1 | 2.2 | 7.3 | 9.3 | 6.6 | 4.3 | top, guide |  |
| 25 | Mark of Captivity (287024) | 5.2 |  |  |  | 5.2 | 7.3 | 5.2 | 8.3 | 9.3 | 7.4 | 6.0 | top |  |
| 26 | Prismatic Pendant of the Beast (12048, suffix 990309) | 6.7 |  |  |  | 6.7 | 8.1 | 6.8 | 8.8 | 9.2 | 7.6 | 6.6 | top |  |
| 27 | Conqueror's Medallion (12059) | 7.0 |  |  |  | 7.0 | 8.2 | 7.1 | 8.8 | 9.2 | 7.8 | 7.0 | top |  |
| 28 | Sentimental Locket (276740) | 3.2 |  |  |  | 3.2 | 8.8 | 3.2 | 3.8 | 2.5 | 2.7 | 2.7 | top |  |
| 29 | Nacreous Shell Necklace (22403) | 3.5 |  |  |  | 3.5 | 8.7 | 3.5 | 4.2 | 3.6 | 3.0 | 2.8 | top |  |
| 34 | Abyssal War Beads (20695) | 7.2 |  |  |  | 7.2 | 7.5 | 7.2 | 8.4 | 8.3 | 7.2 | 6.8 | top |  |
| 36 | Frostwolf Legionnaire's Pendant (19095) | 7.0 |  |  |  | 7.0 | 7.2 | 7.0 | 8.2 | 8.1 | 7.0 | 6.7 | top |  |
| 44 | Seed of Unreason (278271) | 7.5 |  |  |  | 7.5 | 6.5 | 7.2 | 6.4 | 6.2 | 7.2 | 7.0 | top |  |
| 47 | Will of the Martyr (17044) | 6.4 |  |  |  | 6.4 | 6.8 | 6.3 | 7.2 | 7.2 | 6.3 | 6.1 | guide |  |
| 48 | Emberfury Talisman (12929) | 7.1 |  |  |  | 7.1 | 5.5 | 7.1 | 6.5 | 6.1 | 7.0 | 6.5 | top |  |
| 52 | Mark of Fordring (15411) | 6.5 |  |  |  | 6.5 | 5.3 | 6.3 | 5.4 | 5.2 | 6.2 | 6.0 | top, guide |  |
| 71 | Lei of Lilies (1315) | 3.5 |  |  |  | 3.5 | 3.5 | 3.6 | 4.3 | 4.2 | 3.6 | 3.4 | unvalued: unmodelled use |  |

## shoulder (40 of 1778 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 28.8 |  |  |  | 28.8 | 34.3 | 28.7 | 43.2 | 45.4 | 33.9 | 28.4 | top |  |
| 2 | Shoulders of Glory (280903) | 29.2 |  |  | 2.8 | 32.0 | 34.5 | 32.1 | 42.4 | 43.0 | 33.8 | 29.8 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Pauldrons of Glory (280909) | 27.3 |  |  |  | 27.3 | 30.2 | 27.2 | 40.8 | 41.9 | 31.0 | 26.3 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 4 | Defiler's Plate Spaulders (20212) | 30.0 |  |  | 1.7 | 31.7 | 34.5 | 31.9 | 35.6 | 38.0 | 33.4 | 29.1 | top |  |
| 5 | Shoulders of Glory (273946) | 25.5 |  |  | 2.8 | 28.3 | 30.4 | 28.4 | 37.5 | 38.0 | 29.8 | 26.3 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 6 | Drake Root Pauldrons (278394) | 30.2 |  |  |  | 30.2 | 32.9 | 30.4 | 33.6 | 36.1 | 31.8 | 27.5 | top |  |
| 7 | Pauldrons of Glory (273950) | 23.9 |  |  |  | 23.9 | 26.4 | 23.8 | 34.5 | 35.7 | 27.0 | 22.9 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 8 | Pauldrons of Heroism (226867) | 25.2 |  |  | 2.0 | 27.2 | 30.6 | 27.3 | 32.0 | 34.9 | 30.2 | 25.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Defiler's Lamellar Spaulders (20184) | 28.2 |  |  |  | 28.2 | 31.1 | 28.4 | 31.8 | 34.2 | 29.9 | 25.8 | top |  |
| 10 | Darkspear Spaulders (272108) | 32.2 |  |  |  | 32.2 | 29.9 | 32.2 | 32.2 | 33.1 | 31.5 | 28.4 | top |  |
| 11 | Spaulders of Heroism (226858) | 26.1 |  |  | 2.0 | 28.1 | 29.9 | 28.2 | 31.1 | 33.0 | 29.2 | 25.6 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 12 | Spaulders of Valor (16733) | 23.4 |  |  | 1.9 | 25.4 | 28.2 | 25.4 | 29.5 | 32.0 | 27.9 | 23.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Pauldrons of Zin-Azshari (278526) | 23.9 |  |  |  | 23.9 | 24.1 | 23.9 | 31.8 | 31.6 | 24.4 | 21.6 | top |  |
| 14 | Darkspear Mantle (272107) | 28.7 |  |  |  | 28.7 | 26.4 | 28.9 | 28.6 | 29.4 | 28.2 | 25.2 | top |  |
| 15 | Mantle of Desire (278968) | 26.9 |  |  |  | 26.9 | 23.9 | 26.9 | 28.3 | 29.4 | 26.2 | 22.9 | top |  |
| 16 | Stockade Pauldrons (14552) | 20.6 |  |  |  | 20.6 | 23.9 | 20.8 | 26.1 | 29.2 | 24.8 | 20.2 | top |  |
| 17 | Ebonsteel Spaulders (12557) | 24.9 |  |  |  | 24.9 | 26.0 | 25.0 | 27.0 | 28.9 | 25.6 | 22.2 | top, guide |  |
| 18 | Mantle of the Greatstag (278212) | 16.9 |  |  |  | 16.9 | 23.3 | 17.1 | 25.6 | 28.9 | 23.1 | 18.5 | top |  |
| 19 | Darkspear Epaulets (272106) | 22.0 |  |  |  | 22.0 | 25.4 | 22.3 | 26.2 | 28.3 | 25.1 | 20.9 | top |  |
| 20 | Lightforge Spaulders (16729) | 22.4 |  |  | 0.7 | 23.1 | 28.1 | 23.1 | 24.6 | 25.6 | 22.8 | 20.1 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Spaulders of the King's Hunt (278410) | 19.1 |  |  |  | 19.1 | 28.0 | 19.4 | 23.4 | 24.8 | 20.6 | 17.2 | top |  |
| 22 | Patient Terror Pauldrons (278425) | 26.9 |  |  |  | 26.9 | 24.5 | 26.9 | 26.3 | 27.2 | 26.2 | 23.4 | top |  |
| 23 | Defiler's Leather Shoulders (20194) | 19.4 |  |  | 1.7 | 21.1 | 24.8 | 21.3 | 25.4 | 27.1 | 23.2 | 20.1 | top |  |
| 24 | Bile-etched Spaulders (18384) | 21.1 |  |  |  | 21.1 | 23.4 | 20.9 | 24.5 | 27.1 | 23.6 | 20.0 | top |  |
| 30 | Slamshot Shoulders (13166) | 23.1 |  |  |  | 23.1 | 25.3 | 23.2 | 24.2 | 24.9 | 22.4 | 20.1 | top |  |
| 32 | Sentinel's Pauldrons (250577) | 16.9 |  |  |  | 16.9 | 20.4 | 16.9 | 21.9 | 24.9 | 20.9 | 17.0 | guide |  |
| 44 | Savage Gladiator Shoulders (277117) | 16.2 |  |  | 1.6 | 17.9 | 22.7 | 17.8 | 18.9 | 18.9 | 17.1 | 15.6 | guide |  |
| 54 | Beaststalker's Mantle (16679) | 15.6 |  |  | 1.4 | 17.0 | 18.8 | 17.2 | 19.9 | 21.1 | 18.2 | 15.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Spaulders of Containment (287022) | 12.8 |  |  |  | 12.8 | 13.2 | 12.8 | 21.0 | 20.0 | 13.3 | 11.9 | guide |  |
| 62 | Imperial Plate Shoulders (12428) | 17.5 |  |  | 1.3 | 18.8 | 18.4 | 18.8 | 19.1 | 20.1 | 18.4 | 16.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 78 | Truestrike Shoulders (12927) | 10.7 |  |  |  | 10.7 | 18.4 | 10.6 | 11.6 | 11.0 | 9.7 | 8.8 | guide |  |
| 81 | Shadowcraft Spaulders (16708) | 10.8 |  |  | 1.4 | 12.3 | 17.6 | 12.6 | 16.9 | 18.4 | 14.9 | 12.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Stormshroud Shoulders (15058) | 12.4 |  |  | 0.4 | 12.8 | 12.7 | 12.8 | 16.2 | 16.5 | 15.2 | 12.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 105 | Pauldrons of Elements (16669) | 13.8 |  |  | 0.7 | 14.5 | 14.3 | 14.7 | 15.4 | 15.8 | 14.2 | 12.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Defias Enforcer's Shoulderpads (276741) | 12.6 |  |  |  | 12.6 | 12.1 | 12.6 | 12.9 | 12.9 | 12.3 | 11.4 | unvalued: set not in the sim |  |
| 165 | Wildheart Spaulders (16718) | 7.0 |  |  | 1.6 | 8.6 | 8.4 | 8.7 | 9.2 | 9.4 | 8.6 | 7.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Dreadmist Mantle (16701) | 7.1 |  |  | 0.7 | 7.8 | 7.8 | 8.0 | 8.8 | 8.9 | 8.0 | 7.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Magister's Mantle (16689) | 4.2 |  |  | 0.7 | 4.9 | 4.8 | 5.0 | 5.3 | 5.4 | 5.0 | 4.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Devout Mantle (16695) | 3.4 |  |  | 0.7 | 4.0 | 4.0 | 4.1 | 4.3 | 4.4 | 4.0 | 3.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 226 | Twilight Cultist Mantle (20406) | 1.6 |  |  |  | 1.6 | 1.6 | 1.6 | 1.6 | 1.7 | 1.6 | 1.4 | unvalued: set not in the sim |  |

## back (29 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 4.8 |  |  |  | 4.8 | 8.6 | 4.7 | 20.6 | 19.6 | 8.9 | 6.9 | top |  |
| 2 | Omenfur Pelt (278962) | 9.2 |  |  |  | 9.2 | 19.3 | 9.4 | 13.3 | 13.8 | 10.8 | 8.7 | top |  |
| 3 | Cloak of the Unerring (278412) | 11.5 |  |  |  | 11.5 | 18.1 | 11.4 | 13.8 | 13.8 | 11.8 | 10.5 | top, current | yes |
| 4 | Regent's Veil (278550) | 11.2 |  |  |  | 11.2 | 17.9 | 11.2 | 14.7 | 15.0 | 12.4 | 10.8 | top |  |
| 5 | Shifting Cloak (18511) | 7.7 |  |  |  | 7.7 | 12.7 | 7.8 | 15.3 | 16.8 | 12.5 | 9.2 | top, guide |  |
| 6 | Eskhandar's Pelt (18204) | 11.3 |  |  | 0.7 | 12.1 | 15.8 | 11.9 | 11.8 | 10.9 | 11.2 | 10.6 | top |  |
| 7 | Stalwart Cloak (272415) | 9.3 |  |  |  | 9.3 | 14.2 | 9.4 | 10.3 | 10.0 | 8.7 | 7.8 | top, guide |  |
| 8 | Shroud of Bygone Thrones (278514) | 10.2 |  |  |  | 10.2 | 12.4 | 10.2 | 13.1 | 13.8 | 11.6 | 10.0 | top |  |
| 9 | Stoneskin Gargoyle Cape (13397) | 10.7 |  |  |  | 10.7 | 12.2 | 10.8 | 13.1 | 13.8 | 11.7 | 10.2 | top, guide |  |
| 10 | Drape of the Black Thorn (278215) | 13.2 |  |  |  | 13.2 | 11.9 | 13.1 | 12.9 | 12.7 | 12.8 | 12.1 | top |  |
| 11 | Howler's Furs (272414) | 7.6 |  |  |  | 7.6 | 13.0 | 7.5 | 8.4 | 7.9 | 6.9 | 6.5 | top, guide |  |
| 12 | Phantom Commander Cloak (278259) | 6.5 |  |  |  | 6.5 | 11.2 | 6.7 | 10.7 | 12.3 | 9.4 | 7.2 | top |  |
| 13 | Redoubt Cloak (18495) | 6.5 |  |  |  | 6.5 | 9.1 | 6.5 | 10.7 | 12.2 | 9.5 | 7.5 | top, guide |  |
| 14 | Predator's Shroud (287044) | 8.8 |  |  |  | 8.8 | 10.7 | 9.0 | 11.5 | 12.1 | 10.0 | 8.7 | top |  |
| 15 | Astral Veil (278539) | 6.4 |  |  |  | 6.4 | 12.1 | 6.5 | 7.4 | 6.8 | 6.0 | 5.4 | top |  |
| 16 | Shadow Prowler's Cloak (22269) | 7.3 |  |  |  | 7.3 | 10.4 | 7.5 | 10.8 | 11.9 | 9.4 | 7.5 | top, guide |  |
| 17 | Deathguard's Cloak (20068) | 9.4 |  |  |  | 9.4 | 10.8 | 9.4 | 11.2 | 11.7 | 10.0 | 9.1 | top |  |
| 18 | Cloak of Wild Majesty (280205) | 8.8 |  |  |  | 8.8 | 6.0 | 9.1 | 11.4 | 11.0 | 8.8 | 7.2 | top |  |
| 19 | The Emperor's New Cape (11930) | 8.3 |  |  |  | 8.3 | 9.8 | 8.5 | 10.9 | 11.4 | 9.4 | 8.1 | top |  |
| 20 | Fel Cape (279269) | 11.2 |  |  |  | 11.2 | 9.6 | 11.2 | 11.1 | 10.8 | 11.0 | 10.2 | top, guide |  |
| 21 | Decayer's Drape (278270) | 5.7 |  |  |  | 5.7 | 11.2 | 6.0 | 7.1 | 6.0 | 5.2 | 4.8 | top |  |
| 22 | Phantasmal Cloak (18689) | 9.9 |  |  |  | 9.9 | 9.9 | 9.9 | 10.6 | 10.8 | 9.8 | 9.1 | top |  |
| 23 | Pale Moon Cloak (18734) | 8.8 |  |  |  | 8.8 | 10.7 | 8.8 | 10.0 | 9.2 | 8.7 | 8.2 | top |  |
| 24 | Bloodmoon Cloak (12967) | 7.3 |  |  |  | 7.3 | 8.4 | 7.4 | 10.0 | 10.5 | 8.8 | 7.7 | top |  |
| 25 | Chromatic Cloak (18509) | 10.2 |  |  |  | 10.2 | 8.9 | 10.2 | 10.0 | 8.8 | 10.1 | 9.4 | top |  |
| 26 | Cloak of the Tidemistress (276737) | 7.8 |  |  |  | 7.8 | 10.2 | 7.8 | 8.7 | 8.6 | 7.5 | 6.7 | top, guide |  |
| 27 | Horseman's Unyielding Shroud (284100) | 8.4 |  |  | 0.4 | 8.8 | 9.2 | 8.8 | 9.8 | 9.9 | 8.8 | 8.2 | top |  |
| 34 | Armswake Cloak (13203) | 8.1 |  |  |  | 8.1 | 8.2 | 8.1 | 9.2 | 9.2 | 8.1 | 7.5 | top |  |
| 44 | Shroud of Domination (22337) | 8.0 |  |  |  | 8.0 | 8.2 | 7.9 | 8.7 | 8.8 | 8.0 | 7.5 | top |  |

## chest (41 of 2472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Resolve (278979) | 50.5 |  |  |  | 50.5 | 54.4 | 50.4 | 58.0 | 60.3 | 55.2 | 48.5 | top |  |
| 2 | Breastplate of Glory (280902) | 35.9 |  |  | 2.8 | 38.6 | 48.2 | 38.5 | 52.1 | 50.2 | 37.9 | 34.0 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Chestguard of Glory (280908) | 41.1 |  |  |  | 41.1 | 50.8 | 41.1 | 48.2 | 52.0 | 44.9 | 38.1 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 4 | Chestguard of Heroism (226872) | 35.9 |  |  | 2.0 | 37.8 | 43.0 | 37.9 | 45.5 | 49.6 | 42.7 | 36.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Breastplate of the Chromatic Flight (12895) | 36.8 |  |  |  | 36.8 | 41.4 | 36.9 | 43.5 | 47.2 | 40.8 | 34.6 | top, guide |  |
| 6 | Ironoak Breastplate (278207) | 36.2 |  |  |  | 36.2 | 39.5 | 36.3 | 43.0 | 46.9 | 40.5 | 34.2 | top |  |
| 7 | Convergence Plate (278500) | 36.5 |  |  |  | 36.5 | 36.4 | 36.3 | 46.0 | 46.2 | 36.5 | 32.5 | top |  |
| 8 | Breastplate of Heroism (226862) | 36.6 |  |  | 2.0 | 38.6 | 45.6 | 38.7 | 42.2 | 44.1 | 39.1 | 34.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Warplate of Burden (278452) | 40.0 |  |  |  | 40.0 | 42.4 | 40.0 | 42.1 | 45.3 | 41.8 | 36.5 | top |  |
| 10 | Dynastic Breastplate (279486) | 41.1 |  |  |  | 41.1 | 44.6 | 40.9 | 40.2 | 40.7 | 39.2 | 35.5 | top |  |
| 11 | Ornate Adamantium Breastplate (15413) | 32.6 |  |  |  | 32.6 | 35.5 | 32.6 | 37.8 | 41.7 | 36.3 | 30.4 | top, guide |  |
| 12 | Kromcrush's Chestplate (18503) | 31.2 |  |  |  | 31.2 | 34.2 | 31.1 | 36.0 | 40.0 | 34.9 | 29.3 | top |  |
| 13 | Breastplate of Valor (16730) | 32.5 |  |  | 1.9 | 34.4 | 35.6 | 34.5 | 37.1 | 39.3 | 35.1 | 31.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Enchanted Thorium Breastplate (12618) | 30.5 |  |  |  | 30.5 | 33.2 | 30.5 | 35.7 | 39.0 | 33.9 | 28.7 | top, guide |  |
| 15 | Deathbone Chestplate (14624) | 23.4 |  |  | 1.2 | 24.8 | 30.4 | 24.6 | 32.8 | 37.8 | 31.6 | 25.1 | top |  |
| 16 | Warrior's Embrace (10845) | 22.8 |  |  |  | 22.8 | 28.7 | 22.8 | 33.7 | 37.5 | 30.4 | 23.6 | top |  |
| 17 | Cuirass of the Broken Oath (278275) | 31.1 |  |  |  | 31.1 | 33.5 | 31.4 | 35.1 | 37.4 | 33.9 | 28.9 | top |  |
| 18 | Dreambound Husk (278429) | 23.1 |  |  |  | 23.1 | 30.6 | 23.1 | 32.5 | 36.3 | 29.8 | 24.6 | top |  |
| 19 | General's Ceremonial Plate (12970) | 33.4 |  |  |  | 33.4 | 32.2 | 33.6 | 34.5 | 36.2 | 32.8 | 28.9 | top |  |
| 20 | Enriched Thorium Breastplate (250595) | 27.5 |  |  |  | 27.5 | 30.1 | 27.6 | 32.6 | 36.0 | 31.1 | 25.9 | top |  |
| 22 | Onyxia Scale Breastplate (15141) | 31.1 |  |  |  | 31.1 | 32.0 | 31.2 | 33.1 | 35.0 | 32.3 | 28.2 | top |  |
| 26 | Savage Gladiator Chain (11726) | 29.1 |  |  | 1.6 | 30.8 | 30.9 | 30.8 | 32.4 | 33.7 | 31.9 | 28.4 | top, guide |  |
| 27 | Silithid Queen's Husk (286590) | 32.7 |  |  |  | 32.7 | 30.6 | 32.7 | 32.4 | 33.5 | 31.9 | 28.6 | top |  |
| 28 | Tunic of the Restless (278449) | 20.6 |  |  |  | 20.6 | 33.5 | 21.0 | 27.9 | 28.9 | 23.8 | 19.6 | top |  |
| 29 | Lightforge Breastplate (16726) | 31.2 |  |  | 0.7 | 31.9 | 30.4 | 31.9 | 32.0 | 33.4 | 31.2 | 28.0 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Breastplate of Bloodthirst (12757) | 22.3 |  |  |  | 22.3 | 33.1 | 22.6 | 29.1 | 30.8 | 25.4 | 21.4 | top |  |
| 32 | Burnished Pridescales (280073) | 28.3 |  |  |  | 28.3 | 32.7 | 28.2 | 28.9 | 29.8 | 27.1 | 24.2 | top, guide |  |
| 33 | Vest of the Lightless Sky (278509) | 26.2 |  |  |  | 26.2 | 32.7 | 26.2 | 28.9 | 29.4 | 27.4 | 24.4 | top |  |
| 47 | Beaststalker's Tunic (16674) | 21.8 |  |  | 1.4 | 23.2 | 27.0 | 23.4 | 27.8 | 29.9 | 25.6 | 21.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Imperial Plate Chest (12422) | 26.4 |  |  | 1.3 | 27.7 | 27.1 | 27.6 | 28.3 | 29.6 | 27.2 | 24.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 63 | Dawn Armor (252483) | 16.7 |  |  |  | 16.7 | 27.4 | 17.0 | 22.2 | 24.2 | 20.5 | 16.3 | guide |  |
| 80 | Shadowcraft Tunic (16721) | 14.8 |  |  | 1.4 | 16.3 | 25.3 | 16.6 | 21.9 | 23.5 | 19.1 | 15.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Defias Enforcer's Chest (287020) | 15.4 |  |  |  | 15.4 | 19.9 | 15.7 | 20.1 | 21.9 | 18.1 | 15.2 | unvalued: set not in the sim |  |
| 138 | Vest of Elements (16666) | 15.8 |  |  | 0.7 | 16.6 | 16.4 | 16.9 | 17.4 | 18.1 | 16.6 | 14.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Stormshroud Armor (15056) | 13.3 |  |  | 0.4 | 13.7 | 12.0 | 13.5 | 15.0 | 15.1 | 15.7 | 13.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 167 | Dragonscale Breastplate (8367) | 14.4 |  |  |  | 14.4 | 14.1 | 14.4 | 15.2 | 14.5 | 14.2 | 13.2 | unvalued: unmodelled use |  |
| 206 | Wildheart Vest (16706) | 9.8 |  |  | 1.6 | 11.3 | 11.1 | 11.4 | 12.1 | 12.4 | 11.3 | 10.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 209 | Dreadmist Robe (16700) | 9.8 |  |  | 0.7 | 10.4 | 10.6 | 10.8 | 12.2 | 11.9 | 10.4 | 9.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 242 | Devout Robe (16690) | 7.3 |  |  | 0.7 | 8.1 | 8.0 | 8.2 | 8.9 | 9.1 | 8.1 | 7.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 250 | Magister's Robes (16688) | 6.0 |  |  | 0.7 | 6.8 | 6.7 | 6.9 | 7.4 | 7.5 | 6.9 | 6.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 290 | Twilight Cultist Robe (20407) | 2.2 |  |  |  | 2.2 | 2.1 | 2.2 | 2.1 | 2.3 | 2.1 | 1.9 | unvalued: set not in the sim |  |

## wrist (38 of 1549 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Vambraces of Bound Spirit (278445) | 18.9 |  |  |  | 18.9 | 21.9 | 18.9 | 24.6 | 26.5 | 22.6 | 19.2 | top |  |
| 2 | Dream Prison Shackles (278507) | 17.8 |  |  |  | 17.8 | 23.8 | 17.9 | 21.1 | 22.4 | 19.4 | 16.3 | top |  |
| 3 | Bracers of Borrowed Power (280211) | 19.6 |  |  |  | 19.6 | 21.2 | 19.7 | 21.8 | 23.2 | 20.5 | 17.9 | top | yes |
| 4 | Kindred Bands (278499) | 14.3 |  |  |  | 14.3 | 22.9 | 14.6 | 18.6 | 19.6 | 16.1 | 13.2 | top |  |
| 5 | Wristguards of Heroism (226865) | 16.4 |  |  | 2.0 | 18.4 | 19.9 | 18.4 | 21.1 | 22.6 | 19.9 | 17.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Bearclaw Bracers (278322) | 22.2 |  |  |  | 22.2 | 20.4 | 22.1 | 21.7 | 22.1 | 21.6 | 19.8 | top |  |
| 7 | Berserker Bracers (19578) | 18.9 |  |  |  | 18.9 | 20.3 | 18.9 | 20.9 | 22.1 | 19.6 | 17.3 | top, current |  |
| 8 | Nightwarden Bindings (278977) | 10.8 |  |  |  | 10.8 | 22.1 | 10.9 | 15.1 | 15.7 | 12.3 | 9.9 | top |  |
| 9 | Bracers of Heroism (226863) | 16.8 |  |  | 2.0 | 18.8 | 19.5 | 18.9 | 20.4 | 21.4 | 19.2 | 17.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Bracers of Royal Authority (278549) | 18.8 |  |  |  | 18.8 | 21.2 | 18.6 | 19.3 | 19.9 | 18.1 | 16.6 | top |  |
| 11 | Astral Bindings (278300) | 9.7 |  |  |  | 9.7 | 12.5 | 9.6 | 20.3 | 20.3 | 12.8 | 10.7 | top |  |
| 12 | Bracers of Valor (16735) | 14.5 |  |  | 1.9 | 16.4 | 17.5 | 16.4 | 18.6 | 19.8 | 17.4 | 15.3 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Deepwell Armguards (278657) | 17.1 |  |  |  | 17.1 | 13.9 | 17.4 | 19.5 | 19.7 | 16.8 | 14.1 | top |  |
| 14 | Berserker Bracers (19580) | 16.1 |  |  |  | 16.1 | 17.4 | 16.1 | 17.9 | 18.9 | 16.8 | 14.8 | top |  |
| 15 | Vigorsteel Vambraces (13951) | 15.6 |  |  |  | 15.6 | 18.1 | 15.8 | 17.8 | 18.6 | 16.1 | 13.9 | top |  |
| 16 | Gargantuan Wristguards (280010) | 14.6 |  |  |  | 14.6 | 18.6 | 14.6 | 15.2 | 15.4 | 13.8 | 12.4 | top, guide |  |
| 17 | Spike Crested Bracers (280061) | 14.0 |  |  |  | 14.0 | 18.4 | 13.9 | 14.6 | 14.7 | 13.2 | 11.8 | top, guide |  |
| 18 | Fel Hardened Bracers (18754) | 15.0 |  |  |  | 15.0 | 15.9 | 14.9 | 16.9 | 18.2 | 16.1 | 13.9 | top |  |
| 19 | Stillwind's Bindings (278502) | 10.1 |  |  |  | 10.1 | 18.1 | 10.3 | 13.7 | 14.2 | 11.4 | 9.4 | top |  |
| 20 | Sentinel's Wristguards (250582) | 11.7 |  |  |  | 11.7 | 14.5 | 11.6 | 15.8 | 18.0 | 14.9 | 12.1 | top |  |
| 21 | Scarlet Forgemaster's Bindings (284091) | 14.2 |  |  |  | 14.2 | 15.9 | 14.3 | 16.6 | 17.9 | 15.4 | 13.0 | top |  |
| 22 | Black Steel Bindings (22205) | 14.5 |  |  |  | 14.5 | 15.7 | 14.6 | 16.2 | 17.3 | 15.2 | 13.2 | top, guide |  |
| 23 | Bracers of Unending Watch (278978) | 14.2 |  |  |  | 14.2 | 10.3 | 14.5 | 17.2 | 17.0 | 13.9 | 11.4 | top |  |
| 24 | Warder's Wristguards (250583) | 10.5 |  |  |  | 10.5 | 13.3 | 10.6 | 14.7 | 16.9 | 13.9 | 11.0 | top |  |
| 25 | Lightforge Bracers (16722) | 13.7 |  |  | 0.7 | 14.4 | 15.2 | 14.4 | 15.8 | 16.7 | 14.8 | 13.1 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Vambraces of the Sadist (13400) | 16.4 |  |  |  | 16.4 | 14.5 | 16.2 | 15.3 | 15.7 | 15.8 | 14.4 | top, guide |  |
| 29 | Battleborn Armbraces (12936) | 13.1 |  |  |  | 13.1 | 16.1 | 12.9 | 11.6 | 11.4 | 11.9 | 10.7 | top, guide |  |
| 32 | Beaststalker's Bindings (16681) | 9.7 |  |  | 1.4 | 11.2 | 13.9 | 11.3 | 14.3 | 15.6 | 13.0 | 10.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Gordok Bracers of Power (18533) | 14.6 |  |  |  | 14.6 | 14.4 | 14.4 | 14.8 | 15.5 | 14.2 | 12.9 | top |  |
| 38 | Slashclaw Bracers (13211) | 8.9 |  |  |  | 8.9 | 15.2 | 9.0 | 10.7 | 10.9 | 9.1 | 7.7 | guide |  |
| 39 | Tranquil Wristguards (279256) | 13.8 |  |  |  | 13.8 | 13.8 | 13.8 | 14.7 | 15.1 | 13.7 | 12.6 | top |  |
| 57 | Imperial Plate Bracers (12425) | 11.3 |  |  | 1.3 | 12.6 | 12.4 | 12.6 | 12.9 | 13.5 | 12.4 | 11.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 66 | Shadowcraft Bracers (16710) | 7.2 |  |  | 1.4 | 8.6 | 11.5 | 8.8 | 11.8 | 12.8 | 10.5 | 8.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Bindings of Elements (16671) | 7.1 |  |  | 0.7 | 7.8 | 9.1 | 7.8 | 8.2 | 8.3 | 7.5 | 6.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Dreadmist Bracers (16703) | 4.7 |  |  | 0.7 | 5.4 | 5.3 | 5.5 | 6.1 | 6.1 | 5.5 | 5.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Wildheart Bracers (16714) | 3.2 |  |  | 1.6 | 4.8 | 4.8 | 4.8 | 4.8 | 5.0 | 4.8 | 4.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Devout Bracers (16697) | 3.6 |  |  | 0.7 | 4.3 | 4.2 | 4.3 | 4.8 | 4.8 | 4.3 | 4.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Magister's Bindings (16683) | 3.2 |  |  | 0.7 | 3.9 | 4.0 | 4.0 | 4.5 | 4.3 | 3.9 | 3.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (44 of 1914 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gauntlets of Glory (280899) | 24.8 |  |  | 2.8 | 27.6 | 30.4 | 27.6 | 39.5 | 39.6 | 29.6 | 26.0 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Handguards of Glory (280905) | 27.4 |  |  |  | 27.4 | 31.9 | 27.4 | 34.1 | 37.8 | 32.0 | 26.7 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 3 | Gauntlets of Glory (273945) | 21.4 |  |  | 2.8 | 24.2 | 26.7 | 24.2 | 35.0 | 35.0 | 26.1 | 22.9 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Great-Horn Gauntlets (278537) | 29.4 |  |  |  | 29.4 | 33.0 | 29.2 | 28.9 | 29.1 | 28.0 | 25.5 | top |  |
| 5 | Huntmaster's Gauntlets (278277) | 23.8 |  |  |  | 23.8 | 24.1 | 23.7 | 32.6 | 32.1 | 24.2 | 21.8 | top |  |
| 6 | Handguards of Heroism (226870) | 21.2 |  |  | 2.0 | 23.2 | 26.4 | 23.1 | 30.4 | 32.6 | 27.6 | 23.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Suffocating Gauntlets (278418) | 24.1 |  |  |  | 24.1 | 27.4 | 24.4 | 32.3 | 32.3 | 30.1 | 23.9 | top |  |
| 8 | Handguards of Glory (273949) | 23.7 |  |  |  | 23.7 | 27.4 | 23.7 | 29.2 | 32.2 | 27.4 | 23.0 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 9 | Heavy Thorium Gauntlets (279264) | 22.6 |  |  |  | 22.6 | 26.9 | 22.4 | 28.6 | 32.2 | 27.4 | 22.6 | top, guide |  |
| 10 | Talons of the Iron Raven (279503) | 11.4 |  |  |  | 11.4 | 17.4 | 11.2 | 32.0 | 31.4 | 16.9 | 13.7 | top |  |
| 11 | Raider Gauntlets (272095) | 26.6 |  |  |  | 26.6 | 28.5 | 26.6 | 29.2 | 31.1 | 27.6 | 24.3 | top |  |
| 12 | Chillhowl's Dominion (279493) | 24.7 |  |  |  | 24.7 | 26.6 | 24.5 | 27.8 | 30.3 | 26.8 | 23.1 | top |  |
| 13 | Stronghold Gauntlets (12639) | 23.6 |  |  |  | 23.6 | 23.5 | 23.5 | 26.6 | 27.6 | 25.6 | 22.4 | top, guide |  |
| 14 | Force Imbued Gauntlets (18383) | 18.4 | 2.1 |  |  | 20.6 | 22.6 | 20.6 | 24.2 | 26.7 | 23.2 | 19.6 | top |  |
| 15 | Sentinel's Gloves (250552) | 17.8 |  |  |  | 17.8 | 21.6 | 17.7 | 23.6 | 26.6 | 22.2 | 18.1 | top |  |
| 16 | Boneclenched Gauntlets (14525) | 20.4 |  |  |  | 20.4 | 22.7 | 20.2 | 24.2 | 26.6 | 23.0 | 19.5 | top |  |
| 17 | Raider Gauntlets (272096) | 22.5 |  |  |  | 22.5 | 24.2 | 22.5 | 24.8 | 26.4 | 23.4 | 20.6 | top |  |
| 18 | Gauntlets of Heroism (226861) | 24.4 |  |  | 2.0 | 26.4 | 24.5 | 26.2 | 25.8 | 26.4 | 25.7 | 23.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 19 | Stonegrip Gauntlets (13072) | 18.0 |  |  |  | 18.0 | 21.4 | 17.9 | 23.1 | 26.1 | 21.9 | 17.9 | top |  |
| 20 | Gauntlets of Valor (16737) | 18.9 |  |  | 1.9 | 20.8 | 22.6 | 20.7 | 23.4 | 25.4 | 22.5 | 19.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Deathbone Gauntlets (14622) | 16.1 |  |  | 1.2 | 17.4 | 20.6 | 17.4 | 22.4 | 25.4 | 21.4 | 17.4 | set partner |  |
| 22 | Venomclasp Gauntlets (278938) | 24.9 |  |  |  | 24.9 | 22.7 | 25.0 | 24.4 | 25.2 | 24.4 | 21.9 | top |  |
| 23 | Gloves of Bitter Service (278464) | 12.9 |  |  |  | 12.9 | 22.9 | 12.7 | 24.6 | 25.1 | 17.0 | 13.9 | top |  |
| 29 | Voone's Vice Grips (13963) | 14.4 |  |  |  | 14.4 | 23.5 | 14.6 | 17.1 | 17.2 | 14.6 | 12.4 | top, guide |  |
| 30 | Godhunter Grips (278390) | 16.9 |  |  |  | 16.9 | 23.4 | 17.1 | 21.5 | 22.8 | 18.9 | 16.3 | top |  |
| 31 | Reiver Claws (13162) | 23.3 |  |  |  | 23.3 | 21.3 | 23.2 | 22.7 | 23.2 | 22.6 | 20.6 | top, guide |  |
| 33 | Octofinger Gauntlets (280086) | 17.4 |  |  |  | 17.4 | 22.6 | 17.4 | 22.2 | 22.9 | 19.3 | 16.0 | guide |  |
| 34 | Legionmaster's Handgrips (278988) | 18.2 |  |  |  | 18.2 | 22.9 | 18.5 | 18.4 | 17.5 | 17.3 | 15.7 | top |  |
| 43 | Starbreaker Gauntlets (278496) | 21.4 |  |  |  | 21.4 | 19.7 | 21.2 | 20.6 | 21.1 | 20.8 | 19.2 | top |  |
| 47 | Gordok's Handguards (18366) | 21.1 |  |  |  | 21.1 | 19.1 | 21.0 | 20.1 | 20.8 | 20.5 | 18.6 | top |  |
| 50 | Gemcutter's Grips (278918) | 20.7 |  |  |  | 20.7 | 19.1 | 20.6 | 20.4 | 20.4 | 20.2 | 19.1 | top |  |
| 62 | Lightforge Gauntlets (16724) | 17.4 |  |  | 0.7 | 18.1 | 17.8 | 18.1 | 18.4 | 19.2 | 17.8 | 15.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Imperial Plate Gauntlets (250589) | 16.7 |  |  | 1.3 | 18.0 | 17.6 | 17.9 | 18.5 | 19.2 | 17.6 | 16.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 70 | Savage Gladiator Grips (11730) | 13.8 |  |  | 1.6 | 15.3 | 16.9 | 15.5 | 17.8 | 18.8 | 16.4 | 14.3 | set partner |  |
| 78 | Beaststalker's Gloves (16676) | 12.2 |  |  | 1.4 | 13.7 | 16.1 | 13.9 | 16.7 | 18.1 | 15.3 | 12.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Shadowcraft Gloves (16712) | 11.1 |  |  | 1.4 | 12.5 | 15.3 | 12.7 | 15.7 | 16.9 | 14.2 | 12.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 132 | Gauntlets of Elements (16672) | 8.5 |  |  | 0.7 | 9.2 | 13.5 | 9.2 | 9.4 | 9.4 | 8.6 | 7.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Dreadmist Wraps (16705) | 6.9 |  |  | 0.7 | 7.6 | 12.6 | 7.7 | 8.6 | 8.1 | 7.0 | 6.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Stormshroud Gloves (21278) | 8.0 |  |  | 0.4 | 8.4 | 11.8 | 8.2 | 7.2 | 6.5 | 7.4 | 6.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 199 | Gloves of Holy Might (867) | 7.5 |  |  |  | 7.5 | 6.0 | 7.4 | 6.2 | 6.1 | 7.1 | 6.7 | guide |  |
| 214 | Magister's Gloves (16684) | 4.5 |  |  | 0.7 | 5.2 | 5.2 | 5.3 | 5.8 | 5.8 | 5.3 | 4.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Devout Gloves (16692) | 4.5 |  |  | 0.7 | 5.2 | 5.1 | 5.2 | 5.7 | 5.8 | 5.2 | 4.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Wildheart Gloves (16717) | 3.1 |  |  | 1.6 | 4.7 | 4.5 | 4.7 | 4.6 | 4.8 | 4.7 | 4.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 256 | Edgemaster's Handguards (14551) | 4.2 |  | -10.6 |  | -6.3 | -6.0 | -6.4 | 0.8 | -0.2 | -5.8 | -6.7 | guide |  |

## waist (40 of 1785 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Belt of Fallen Kingdoms (278513) | 22.8 |  |  |  | 22.8 | 27.2 | 22.7 | 30.6 | 33.4 | 28.1 | 23.6 | top |  |
| 2 | Waistguard of Heroism (226866) | 20.9 |  |  | 2.0 | 22.9 | 26.2 | 22.9 | 27.9 | 30.5 | 26.2 | 22.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Cord of Ancient Burden (278497) | 14.8 |  |  |  | 14.8 | 24.6 | 15.0 | 26.0 | 30.4 | 23.3 | 17.6 | top |  |
| 4 | Valiant's Waistguard (272403) | 22.3 |  |  |  | 22.3 | 26.8 | 22.6 | 27.1 | 29.6 | 25.1 | 21.1 | top, guide |  |
| 5 | Shattering Star Girdle (278303) | 28.5 |  |  |  | 28.5 | 29.1 | 28.4 | 28.6 | 28.9 | 27.6 | 25.1 | top, current | yes |
| 6 | Rootbound Girdle (278240) | 20.6 |  |  |  | 20.6 | 27.4 | 20.6 | 24.6 | 26.1 | 22.5 | 18.9 | top |  |
| 7 | Belt of Valor (16736) | 18.3 |  |  | 1.9 | 20.2 | 23.6 | 20.1 | 24.7 | 27.2 | 23.4 | 19.8 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Belt of Heroism (226864) | 21.0 |  |  | 2.0 | 23.0 | 24.6 | 23.1 | 25.4 | 26.9 | 23.9 | 21.1 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Lover's Guile (278965) | 16.4 |  |  |  | 16.4 | 26.8 | 16.6 | 21.6 | 22.4 | 18.4 | 15.6 | top |  |
| 10 | Handcrafted Mastersmith Girdle (13502) | 22.6 |  |  |  | 22.6 | 24.1 | 22.7 | 24.6 | 26.4 | 23.4 | 20.2 | top, guide |  |
| 11 | Girdle of the Drowned (278424) | 21.6 |  |  |  | 21.6 | 26.4 | 21.6 | 22.4 | 22.9 | 20.8 | 18.8 | top |  |
| 12 | Primeval Beast Girdle (278393) | 18.9 |  |  |  | 18.9 | 21.4 | 18.9 | 23.2 | 25.9 | 22.1 | 18.1 | top |  |
| 13 | Brigam Girdle (13142) | 20.9 |  |  |  | 20.9 | 25.6 | 20.9 | 21.9 | 22.2 | 20.0 | 18.1 | top, guide |  |
| 14 | Frost Giant Belt (279517) | 25.3 |  |  |  | 25.3 | 23.5 | 25.1 | 24.5 | 25.2 | 24.6 | 22.5 | top |  |
| 15 | Waistguard of the Inexorable (278944) | 23.4 |  |  |  | 23.4 | 23.1 | 23.4 | 24.2 | 25.2 | 23.0 | 20.8 | top |  |
| 16 | Sentinel's Waistguard (250572) | 16.9 |  |  |  | 16.9 | 20.6 | 16.9 | 22.2 | 25.0 | 21.0 | 17.2 | top, guide |  |
| 17 | Warbelt of the Wildlord (279497) | 20.9 |  |  |  | 20.9 | 24.9 | 20.8 | 22.1 | 22.4 | 20.2 | 18.6 | top |  |
| 18 | Deathbone Girdle (14620) | 15.3 |  |  | 1.2 | 16.6 | 19.6 | 16.6 | 21.3 | 23.9 | 20.2 | 16.6 | top |  |
| 19 | Defiler's Plate Girdle (20204) | 22.1 |  |  | 1.7 | 23.8 | 21.9 | 23.6 | 22.9 | 23.4 | 23.1 | 21.2 | top |  |
| 20 | Waistguard of Hidden Splendor (278916) | 23.6 |  |  |  | 23.6 | 19.9 | 23.6 | 21.1 | 21.6 | 22.9 | 20.6 | top |  |
| 21 | Stonewall Girdle (11703) | 19.4 |  |  |  | 19.4 | 20.3 | 19.4 | 21.4 | 23.4 | 20.6 | 17.6 | top |  |
| 22 | Blackmaw Chain Belt (280067) | 13.5 |  |  |  | 13.5 | 18.3 | 13.7 | 21.2 | 23.1 | 18.2 | 14.2 | top |  |
| 23 | Officer's Waistguard (250571) | 18.8 |  |  |  | 18.8 | 20.6 | 18.9 | 21.2 | 22.6 | 19.8 | 17.3 | top, guide |  |
| 26 | Girdle of Living Granite (278268) | 18.8 |  |  |  | 18.8 | 12.7 | 19.1 | 21.9 | 21.9 | 18.1 | 14.3 | top |  |
| 30 | Goregasher Support (275623) | 19.2 |  |  |  | 19.2 | 18.8 | 19.2 | 20.0 | 20.8 | 18.9 | 17.1 | top |  |
| 33 | Omokk's Girth Restrainer (13959) | 20.6 |  |  |  | 20.6 | 18.7 | 20.4 | 19.6 | 20.1 | 19.9 | 18.1 | top, guide |  |
| 35 | Moonsplitter Cord (278308) | 12.2 |  |  |  | 12.2 | 20.4 | 12.4 | 15.4 | 16.4 | 14.4 | 11.7 | top |  |
| 38 | Defiler's Lamellar Girdle (20177) | 20.1 |  |  |  | 20.1 | 18.3 | 20.0 | 19.0 | 19.6 | 19.5 | 17.8 | top |  |
| 41 | Belt of Faded Steps (278416) | 19.9 |  |  |  | 19.9 | 18.2 | 19.7 | 19.4 | 19.6 | 19.4 | 17.9 | top |  |
| 50 | Lightforge Belt (16723) | 15.8 |  |  | 0.7 | 16.5 | 18.8 | 16.5 | 16.9 | 17.4 | 15.9 | 14.3 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Girdle of Extracted Answers (276742) | 17.0 |  |  |  | 17.0 | 16.7 | 17.0 | 17.8 | 18.4 | 16.8 | 15.1 | guide |  |
| 67 | Imperial Plate Belt (12424) | 14.8 |  |  | 1.3 | 16.1 | 15.8 | 16.1 | 16.6 | 17.2 | 15.8 | 14.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 80 | Shadowcraft Belt (16713) | 10.8 |  |  | 1.4 | 12.2 | 14.9 | 12.3 | 15.4 | 16.5 | 13.9 | 12.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Defiler's Leather Girdle (20190) | 14.3 |  |  | 1.7 | 16.0 | 14.7 | 15.8 | 15.2 | 15.3 | 15.6 | 14.6 | set partner |  |
| 89 | Beaststalker's Belt (16680) | 11.2 |  |  | 1.4 | 12.7 | 14.5 | 12.8 | 14.8 | 15.8 | 13.8 | 11.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Cord of Elements (16673) | 9.8 |  |  | 0.7 | 10.4 | 10.5 | 10.6 | 10.9 | 11.2 | 10.2 | 9.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Wildheart Belt (16716) | 6.0 |  |  | 1.6 | 7.5 | 7.5 | 7.7 | 8.1 | 8.2 | 7.5 | 7.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 189 | Dreadmist Belt (16702) | 5.2 |  |  | 0.7 | 5.8 | 5.9 | 6.0 | 6.7 | 6.7 | 6.0 | 5.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 208 | Magister's Belt (16685) | 3.6 |  |  | 0.7 | 4.3 | 4.5 | 4.5 | 4.9 | 4.9 | 4.5 | 4.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 215 | Devout Belt (16696) | 2.9 |  |  | 0.7 | 3.5 | 3.5 | 3.6 | 3.8 | 3.9 | 3.5 | 3.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (45 of 2136 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talusguard Legplates (278920) | 43.2 |  |  |  | 43.2 | 47.5 | 43.1 | 51.6 | 52.2 | 49.1 | 42.4 | top |  |
| 2 | Legplates of Glory (280901) | 40.2 |  |  | 2.8 | 43.0 | 51.0 | 43.1 | 47.3 | 49.4 | 43.8 | 38.7 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Mortal King Legguards (278486) | 38.0 |  |  |  | 38.0 | 39.8 | 37.9 | 49.9 | 50.3 | 40.0 | 35.1 | top |  |
| 4 | Legguards of Glory (280907) | 34.8 |  |  |  | 34.8 | 40.8 | 34.6 | 45.0 | 49.5 | 42.1 | 35.2 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 5 | Legguards of Heroism (226868) | 38.0 |  |  | 2.0 | 40.0 | 42.6 | 40.0 | 45.5 | 47.1 | 43.2 | 38.3 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Azerothium Legplates (279265) | 36.6 |  |  |  | 36.6 | 39.7 | 36.9 | 41.2 | 43.9 | 38.5 | 33.5 | top, guide |  |
| 7 | Legplates of Glory (273944) | 34.0 |  |  | 2.8 | 36.9 | 43.6 | 37.0 | 40.6 | 42.4 | 37.6 | 33.2 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 8 | Outrider's Plate Legguards (22651) | 39.3 |  |  |  | 39.3 | 42.2 | 39.1 | 39.5 | 40.1 | 37.9 | 34.4 | top |  |
| 9 | Legplates of Valor (16732) | 35.6 |  |  | 1.9 | 37.5 | 39.7 | 37.5 | 41.0 | 42.1 | 39.0 | 35.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Legguards of Glory (273948) | 29.1 |  |  |  | 29.1 | 34.4 | 29.0 | 37.9 | 41.7 | 35.5 | 29.7 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 11 | Legplates of Predatory Instinct (278411) | 34.6 |  |  |  | 34.6 | 41.6 | 34.5 | 35.8 | 36.5 | 33.2 | 29.8 | top |  |
| 12 | Legguards of the Last Stand (278267) | 30.6 |  |  |  | 30.6 | 34.0 | 30.9 | 38.5 | 40.9 | 36.4 | 29.5 | top |  |
| 13 | Cloudkeeper Legplates (14554) | 32.8 |  |  |  | 32.8 | 36.2 | 33.0 | 37.2 | 40.0 | 34.9 | 30.1 | top |  |
| 14 | Warmaster Legguards (12935) | 26.2 |  |  |  | 26.2 | 29.8 | 26.1 | 36.0 | 38.2 | 32.0 | 26.2 | top |  |
| 15 | Titanic Leggings (22385) | 29.6 |  |  |  | 29.6 | 37.8 | 29.1 | 28.1 | 28.1 | 27.4 | 24.9 | top, guide |  |
| 16 | Greatbear Legguards (278958) | 19.6 |  |  |  | 19.6 | 26.9 | 19.6 | 36.0 | 37.8 | 26.4 | 21.5 | top |  |
| 17 | Legplates of Heroism (226859) | 30.8 |  |  | 2.0 | 32.7 | 34.6 | 32.8 | 35.4 | 37.6 | 33.7 | 29.9 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 18 | Outrider's Chain Leggings (22673) | 26.8 |  |  |  | 26.8 | 36.8 | 27.1 | 32.8 | 34.9 | 30.1 | 25.1 | top |  |
| 19 | Legplates of Vigilance (22328) | 24.7 |  |  |  | 24.7 | 34.7 | 24.6 | 32.5 | 36.2 | 30.1 | 24.1 | top, guide |  |
| 20 | Wraithplate Leggings (18690) | 28.9 |  |  |  | 28.9 | 30.4 | 29.0 | 33.7 | 35.9 | 31.6 | 27.1 | top |  |
| 21 | Enchanted Thorium Leggings (12619) | 28.2 |  |  |  | 28.2 | 30.8 | 28.1 | 32.8 | 35.8 | 31.2 | 26.6 | top |  |
| 22 | Reinforced Muck Protectors (279902) | 27.9 |  |  |  | 27.9 | 30.4 | 27.8 | 32.5 | 35.5 | 30.9 | 26.4 | top |  |
| 23 | Dusksong Dungarees (278294) | 21.4 |  |  |  | 21.4 | 26.2 | 21.7 | 35.0 | 34.0 | 25.5 | 21.6 | top |  |
| 24 | Deathbone Legguards (14623) | 22.7 |  |  | 1.2 | 23.9 | 28.1 | 23.9 | 30.6 | 34.5 | 29.1 | 23.7 | set partner |  |
| 26 | Direwing Legguards (13075) | 28.1 |  |  |  | 28.1 | 30.6 | 28.3 | 31.4 | 33.8 | 29.6 | 25.6 | top |  |
| 27 | Legplates of Reinforced Crystal (280024) | 32.4 |  |  |  | 32.4 | 30.2 | 32.4 | 32.1 | 33.1 | 31.6 | 28.6 | top, guide |  |
| 28 | Prestor's Stride (278553) | 23.4 |  |  |  | 23.4 | 33.0 | 23.7 | 29.2 | 31.1 | 25.9 | 21.5 | top |  |
| 33 | Handcrafted Mastersmith Leggings (13498) | 24.1 |  |  |  | 24.1 | 24.3 | 23.9 | 31.9 | 31.6 | 24.2 | 21.8 | guide |  |
| 35 | Undertow Legplates (278932) | 31.7 |  |  |  | 31.7 | 28.9 | 31.4 | 29.2 | 30.4 | 30.6 | 27.8 | top |  |
| 36 | Lightforge Legplates (16728) | 27.0 |  |  | 0.7 | 27.7 | 29.0 | 27.8 | 29.8 | 31.7 | 28.4 | 25.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Nightsaber Leggings (279488) | 21.3 |  |  |  | 21.3 | 31.7 | 21.8 | 28.4 | 29.9 | 24.3 | 20.2 | top |  |
| 38 | Eldritch Reinforced Legplates (18380) | 30.9 |  |  |  | 30.9 | 28.8 | 30.8 | 30.6 | 31.4 | 30.2 | 27.6 | top |  |
| 46 | Savage Gladiator Leggings (11728) | 21.1 |  |  | 1.6 | 22.7 | 26.1 | 22.9 | 27.1 | 28.9 | 24.9 | 21.6 | set partner |  |
| 48 | Imperial Plate Leggings (12429) | 24.9 |  |  | 1.3 | 26.3 | 25.8 | 26.2 | 27.0 | 28.2 | 25.8 | 23.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 51 | Krol'dok Warplate Legplates (287013) | 20.6 |  |  |  | 20.6 | 23.2 | 20.6 | 25.1 | 27.8 | 23.8 | 19.9 | unvalued: set not in the sim |  |
| 66 | Beaststalker's Pants (16678) | 17.1 |  |  | 1.4 | 18.5 | 23.4 | 18.8 | 23.4 | 25.8 | 21.6 | 17.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Shadowcraft Pants (16709) | 13.7 |  |  | 1.4 | 15.1 | 19.9 | 15.4 | 20.5 | 22.4 | 18.3 | 15.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Blademaster Leggings (12963) | 12.5 |  |  |  | 12.5 | 19.4 | 12.2 | 19.2 | 19.4 | 16.6 | 13.1 | guide |  |
| 137 | Defias Enforcer's Legguards (276746) | 8.2 |  |  |  | 8.2 | 17.1 | 8.4 | 11.9 | 12.9 | 10.1 | 7.8 | unvalued: set not in the sim |  |
| 165 | Wildheart Kilt (16719) | 12.2 |  |  | 1.6 | 13.8 | 13.8 | 13.8 | 14.8 | 15.1 | 13.8 | 12.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Stormshroud Pants (15057) | 12.6 |  |  | 0.4 | 12.9 | 11.3 | 12.8 | 14.3 | 14.3 | 14.9 | 12.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 177 | Kilt of Elements (16668) | 11.9 |  |  | 0.7 | 12.7 | 12.4 | 12.8 | 13.1 | 13.6 | 12.6 | 11.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Magister's Leggings (16687) | 7.3 |  |  | 0.7 | 8.1 | 12.5 | 8.1 | 9.0 | 8.6 | 7.5 | 6.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 209 | Dreadmist Leggings (16699) | 7.8 |  |  | 0.7 | 8.6 | 8.4 | 8.7 | 9.6 | 9.7 | 8.7 | 7.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Devout Skirt (16694) | 6.7 |  |  | 0.7 | 7.3 | 7.2 | 7.5 | 8.2 | 8.3 | 7.5 | 6.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (41 of 1790 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sabatons of Glory (280906) | 26.1 |  |  |  | 26.1 | 29.6 | 25.9 | 37.5 | 39.5 | 30.4 | 25.5 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 2 | Monolith Sabatons (278439) | 25.9 |  |  |  | 25.9 | 34.6 | 25.7 | 31.4 | 33.4 | 29.1 | 24.6 | top |  |
| 3 | Greaves of Glory (280900) | 31.5 |  |  | 2.8 | 34.3 | 32.0 | 34.2 | 33.6 | 34.5 | 33.5 | 30.6 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 4 | Earthshaker Sabatons (278961) | 23.9 |  |  |  | 23.9 | 23.9 | 23.8 | 34.1 | 33.2 | 24.2 | 21.6 | top |  |
| 5 | Sabatons of Glory (273951) | 22.6 |  |  |  | 22.6 | 25.4 | 22.5 | 32.2 | 33.8 | 26.1 | 21.9 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 6 | Battleboots of Heroism (226857) | 25.9 |  |  | 2.0 | 27.9 | 32.5 | 27.8 | 28.9 | 29.4 | 26.8 | 24.4 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Sabatons of Heroism (226871) | 25.9 |  |  | 2.0 | 27.9 | 32.0 | 27.9 | 30.6 | 31.9 | 28.4 | 25.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Rootbreaker Boots (278214) | 26.5 |  |  |  | 26.5 | 28.6 | 26.6 | 29.4 | 31.4 | 27.7 | 24.1 | top |  |
| 9 | Greaves of Glory (273947) | 27.2 |  |  | 2.8 | 30.1 | 27.9 | 29.9 | 29.1 | 29.9 | 29.2 | 26.9 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 10 | Defiler's Plate Greaves (20208) | 22.4 |  |  | 1.7 | 24.1 | 26.1 | 24.2 | 26.8 | 28.6 | 25.3 | 22.1 | top |  |
| 11 | Boots of Valor (16734) | 22.1 |  |  | 1.9 | 24.0 | 25.2 | 24.1 | 26.8 | 28.4 | 25.1 | 22.1 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Grimy Metal Boots (18521) | 22.6 |  |  |  | 22.6 | 23.7 | 22.4 | 26.4 | 28.1 | 24.6 | 20.9 | top, guide |  |
| 13 | Depleted Thorium Sabatons (279263) | 25.7 |  |  |  | 25.7 | 25.3 | 25.8 | 26.8 | 27.9 | 25.6 | 22.9 | top |  |
| 14 | Boots of Emerald Lightning (278444) | 17.7 |  |  |  | 17.7 | 27.8 | 18.0 | 22.4 | 23.8 | 19.6 | 16.1 | top |  |
| 15 | Ribsteel Footguards (13259) | 23.3 |  |  |  | 23.3 | 24.8 | 23.4 | 26.0 | 27.6 | 24.2 | 21.1 | top, guide |  |
| 16 | Ashleaf Treads (278409) | 17.8 |  |  |  | 17.8 | 26.9 | 17.6 | 23.4 | 24.6 | 20.4 | 17.4 | top |  |
| 17 | Shalehusk Boots (11787) | 19.1 |  |  |  | 19.1 | 20.8 | 19.0 | 25.0 | 26.7 | 22.5 | 18.1 | top |  |
| 18 | Pulsewalker Boots (278919) | 20.8 |  |  |  | 20.8 | 23.6 | 21.0 | 24.4 | 26.2 | 23.4 | 19.6 | top |  |
| 19 | Sapphiron's Scale Boots (13070) | 21.6 |  |  |  | 21.6 | 23.1 | 21.8 | 23.9 | 25.4 | 22.4 | 19.6 | top, guide |  |
| 20 | Direclaw Greaves (278459) | 25.3 |  |  |  | 25.3 | 23.4 | 25.1 | 23.5 | 24.6 | 24.4 | 22.1 | top |  |
| 21 | Deathbone Sabatons (14621) | 16.2 |  |  | 1.2 | 17.4 | 20.6 | 17.4 | 22.2 | 25.2 | 21.4 | 17.3 | top |  |
| 22 | Sentinel's Sabatons (250562) | 17.9 |  |  |  | 17.9 | 21.0 | 17.8 | 22.5 | 25.2 | 21.4 | 17.7 | top |  |
| 23 | Defiler's Lamellar Greaves (20181) | 21.1 |  |  |  | 21.1 | 23.0 | 21.1 | 23.4 | 25.2 | 22.1 | 19.1 | top |  |
| 24 | Master Cannoneer Boots (13381) | 21.8 |  |  |  | 21.8 | 21.7 | 21.9 | 24.6 | 24.4 | 23.1 | 19.6 | top |  |
| 26 | Broodweaver's Sabatons (279496) | 22.5 |  |  |  | 22.5 | 21.8 | 22.7 | 23.0 | 24.3 | 22.3 | 19.6 | top |  |
| 31 | Corpselight Greaves (14537) | 22.1 |  |  |  | 22.1 | 22.0 | 22.2 | 23.4 | 23.6 | 21.9 | 19.6 | top |  |
| 32 | Lightforge Boots (16725) | 21.0 |  |  | 0.7 | 21.7 | 21.2 | 21.8 | 22.5 | 23.4 | 21.4 | 19.2 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Savage Gladiator Greaves (11731) | 15.9 |  |  | 1.6 | 17.6 | 20.4 | 17.8 | 21.0 | 22.5 | 19.4 | 16.7 | set partner |  |
| 47 | Furbolg Berserker's Boots (287033) | 14.5 |  |  |  | 14.5 | 14.8 | 14.3 | 21.5 | 21.0 | 14.8 | 13.1 | guide |  |
| 48 | Beaststalker's Boots (16675) | 13.8 |  |  | 1.4 | 15.2 | 19.1 | 15.4 | 19.4 | 21.2 | 17.8 | 14.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Imperial Plate Boots (12426) | 18.2 |  |  | 1.3 | 19.6 | 19.1 | 19.5 | 20.0 | 20.9 | 19.2 | 17.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 57 | Defiler's Leather Boots (20186) | 14.5 |  |  | 1.7 | 16.2 | 18.6 | 16.4 | 19.4 | 20.5 | 17.6 | 15.4 | set partner |  |
| 61 | Windreaver Greaves (13967) | 11.3 |  |  |  | 11.3 | 20.1 | 11.6 | 14.8 | 16.2 | 13.1 | 10.3 | guide |  |
| 92 | Shadowcraft Boots (16711) | 10.4 |  |  | 1.4 | 11.8 | 17.4 | 12.2 | 16.2 | 17.6 | 14.3 | 11.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Defias Enforcer's Prowlers (287021) | 11.3 |  |  |  | 11.3 | 11.6 | 11.3 | 12.4 | 12.7 | 11.2 | 10.4 | unvalued: set not in the sim |  |
| 160 | Boots of Elements (16670) | 8.8 |  |  | 0.7 | 9.5 | 11.1 | 9.7 | 10.9 | 12.2 | 10.7 | 8.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 189 | Dreadmist Sandals (16704) | 8.0 |  |  | 0.7 | 8.7 | 8.6 | 8.8 | 9.8 | 9.9 | 8.8 | 8.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Wildheart Boots (16715) | 7.0 |  |  | 1.6 | 8.6 | 8.4 | 8.6 | 9.2 | 9.3 | 8.6 | 7.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 226 | Devout Sandals (16691) | 5.0 |  |  | 0.7 | 5.7 | 5.6 | 5.8 | 6.2 | 6.3 | 5.7 | 5.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Stormcloth Boots (10039) | 5.0 |  |  |  | 5.0 | 5.0 | 5.2 | 5.8 | 5.8 | 5.2 | 4.7 | unvalued: set not in the sim |  |
| 231 | Magister's Boots (16682) | 4.4 |  |  | 0.7 | 5.1 | 5.0 | 5.2 | 5.6 | 5.7 | 5.2 | 4.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (46 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Basaltus' Seal (278269) | 16.9 |  |  |  | 16.9 | 20.1 | 16.9 | 22.1 | 22.1 | 20.4 | 18.2 | top | yes |
| 2 | Band of Fallen Ambition (280212) | 7.3 |  |  |  | 7.3 | 18.6 | 7.3 | 10.3 | 10.3 | 8.2 | 6.8 | top |  |
| 3 | Gloomrunner's Ring (278426) | 8.1 |  |  |  | 8.1 | 18.3 | 8.2 | 11.7 | 11.6 | 8.9 | 7.4 | top, current | yes |
| 4 | The Uncertain Circle (278945) | 6.5 |  |  |  | 6.5 | 11.0 | 6.7 | 17.6 | 17.5 | 9.8 | 7.6 | top |  |
| 5 | Warden's Signet of Vigilance (275984) | 4.7 |  |  |  | 4.7 | 8.4 | 4.7 | 17.1 | 17.1 | 8.9 | 6.8 | top, guide |  |
| 6 | Nordrassil's Ward (279518) | 10.3 |  |  |  | 10.3 | 13.4 | 10.3 | 15.2 | 16.9 | 13.8 | 11.2 | top |  |
| 7 | Ring of Root and Star (278506) | 5.2 |  |  |  | 5.2 | 7.5 | 5.2 | 16.3 | 15.3 | 7.8 | 6.5 | top |  |
| 8 | Watcher's Signet of Vigilance (275980) | 4.0 |  |  |  | 4.0 | 7.7 | 4.0 | 16.2 | 16.2 | 8.2 | 6.1 | top |  |
| 9 | Band of the Better Half (284716) | 5.8 |  |  |  | 5.8 | 6.8 | 5.8 | 15.6 | 13.8 | 6.7 | 6.3 | top |  |
| 10 | Tracker's Signet of Vigilance (275975) | 3.3 |  |  |  | 3.3 | 6.7 | 3.3 | 14.9 | 14.8 | 7.1 | 5.2 | top |  |
| 11 | Warden's Signet of Ferocity (275981) | 9.0 |  |  |  | 9.0 | 14.6 | 8.9 | 10.3 | 9.7 | 8.3 | 8.0 | top, current |  |
| 12 | Cutthroat's Signet (272408) | 6.1 |  |  |  | 6.1 | 14.0 | 6.2 | 9.4 | 9.7 | 7.3 | 5.8 | top, guide |  |
| 13 | Watcher's Signet of Ferocity (275976) | 8.2 |  |  |  | 8.2 | 13.8 | 8.2 | 9.4 | 8.8 | 7.7 | 7.2 | top |  |
| 14 | Ring of Last Light (278311) | 11.0 |  |  |  | 11.0 | 13.7 | 10.9 | 10.7 | 9.9 | 10.2 | 9.8 | top |  |
| 15 | Don Julio's Band (19325) | 9.8 |  |  |  | 9.8 | 13.4 | 9.7 | 9.4 | 8.5 | 8.9 | 8.4 | top, guide |  |
| 16 | Initiate's Signet of Vigilance (275971) | 1.9 |  |  |  | 1.9 | 4.8 | 1.9 | 12.8 | 12.4 | 5.2 | 3.7 | top |  |
| 17 | Myrmidon's Signet (2246) | 9.8 |  |  |  | 9.8 | 11.3 | 9.9 | 12.3 | 12.8 | 10.8 | 9.6 | top, guide |  |
| 18 | Tracker's Signet of Ferocity (275972) | 7.0 |  |  |  | 7.0 | 12.3 | 6.9 | 8.0 | 7.4 | 6.3 | 6.0 | top |  |
| 19 | Ring of Awareness (272409) | 5.2 |  |  |  | 5.2 | 8.8 | 5.1 | 10.1 | 11.9 | 9.1 | 6.9 | top |  |
| 20 | Initiate's Signet of Ferocity (275968) | 6.2 |  |  |  | 6.2 | 11.6 | 6.2 | 7.2 | 6.6 | 5.7 | 5.3 | top |  |
| 21 | Ezra's Seal of Authenticity (276396) | 6.5 |  |  |  | 6.5 | 8.6 | 6.5 | 10.8 | 11.5 | 9.1 | 7.5 | top, guide |  |
| 22 | Band of the Steadfast Hero (22331) | 5.7 |  |  |  | 5.7 | 8.5 | 5.7 | 9.8 | 11.2 | 8.8 | 7.0 | top |  |
| 23 | Signet of Darkhallow (278981) | 4.7 |  |  |  | 4.7 | 11.2 | 4.9 | 6.0 | 5.0 | 4.2 | 3.9 | top |  |
| 24 | Band of the Bound Wyrm (278395) | 4.3 |  |  |  | 4.3 | 10.9 | 4.3 | 5.2 | 4.4 | 3.7 | 3.4 | top |  |
| 25 | Legionnaire's Band (19510) | 7.5 |  |  |  | 7.5 | 9.9 | 7.6 | 10.2 | 10.9 | 8.9 | 7.7 | top |  |
| 26 | Drakeclaw Band of Eluding (10795, suffix 1769) | 1.8 |  |  |  | 1.8 | 6.6 | 1.8 | 9.1 | 10.8 | 7.2 | 4.2 | top |  |
| 27 | Nighthunt Signet (278547) | 7.5 |  |  |  | 7.5 | 9.6 | 7.8 | 10.1 | 10.7 | 8.9 | 7.8 | top |  |
| 28 | Band of Flesh (13373) | 8.8 |  |  |  | 8.8 | 9.3 | 8.8 | 10.4 | 10.7 | 9.2 | 8.2 | top, guide |  |
| 29 | Sawyer Family Seal (276333) | 9.1 |  |  |  | 9.1 | 9.5 | 9.2 | 10.6 | 9.8 | 9.7 | 9.1 | top |  |
| 30 | Venomvessel Ring (280015) | 4.8 |  |  |  | 4.8 | 10.3 | 4.8 | 5.8 | 5.0 | 4.2 | 3.9 | top, guide |  |
| 31 | Innervating Band (18701) | 5.8 |  |  |  | 5.8 | 8.8 | 6.0 | 9.2 | 10.2 | 7.8 | 6.2 | top |  |
| 32 | Blackstone Ring (17713) | 4.8 |  |  |  | 4.8 | 10.2 | 4.7 | 5.5 | 4.9 | 4.2 | 4.0 | top, guide |  |
| 33 | Ouroboros Ring (260216) | 9.1 |  |  |  | 9.1 | 9.0 | 9.1 | 9.9 | 10.1 | 9.0 | 8.2 | top |  |
| 34 | Tarnished Elven Ring (18500) | 2.7 |  |  |  | 2.7 | 9.8 | 2.8 | 5.0 | 4.8 | 3.5 | 3.0 | top |  |
| 40 | Rune Band of Wizardry (22339) | 3.8 |  |  |  | 3.8 | 8.9 | 3.8 | 4.7 | 3.9 | 3.4 | 3.4 | guide |  |
| 41 | Warden's Signet of Brilliance (275982) | 8.8 |  |  |  | 8.8 | 7.3 | 8.9 | 8.6 | 8.2 | 8.8 | 8.2 | top |  |
| 42 | Band of the Ogre King (18522) | 7.8 |  |  |  | 7.8 | 8.0 | 7.8 | 8.8 | 8.8 | 7.8 | 7.5 | top, guide |  |
| 43 | Thrall's Resolve (12544) | 8.2 |  |  |  | 8.2 | 8.0 | 8.2 | 8.5 | 8.8 | 8.0 | 7.2 | top |  |
| 47 | Ring of Feral Hunger (279512) | 7.6 |  |  |  | 7.6 | 7.8 | 7.6 | 8.6 | 8.6 | 7.8 | 7.3 | top |  |
| 55 | Painweaver Band (13098) | 8.4 |  |  |  | 8.4 | 7.0 | 8.3 | 7.9 | 7.5 | 8.2 | 7.8 | top, guide |  |
| 57 | Dragonslayer's Signet (18403) | 8.2 |  |  |  | 8.2 | 6.7 | 8.2 | 7.8 | 7.4 | 8.1 | 7.6 | top |  |
| 58 | Watcher's Signet of Brilliance (275977) | 8.1 |  |  |  | 8.1 | 6.5 | 8.1 | 7.7 | 7.2 | 8.1 | 7.5 | top |  |
| 59 | Don Mauricio's Band of Domination (22433) | 8.0 |  |  |  | 8.0 | 6.5 | 8.0 | 7.5 | 7.2 | 7.8 | 7.4 | top |  |
| 68 | Loop of Lingering Echoes (278433) | 7.7 |  |  |  | 7.7 | 6.7 | 7.5 | 6.6 | 6.3 | 7.3 | 7.2 | top |  |
| 81 | Signet of the Soulless Rider (284102) | 3.6 |  |  | 0.4 | 4.0 | 6.8 | 3.9 | 4.2 | 4.0 | 3.6 | 3.6 | set partner |  |
| 161 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (65 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 18.6 |  |  | 18.6 | 18.6 | 18.6 | 18.6 | 18.6 | 18.6 | 18.6 | top, current | yes |
| 2 | Royal Seal of Eldre'Thalas (18466) | 13.4 |  |  |  | 13.4 | 13.8 | 13.3 | 14.8 | 13.2 | 14.2 | 13.6 | top, guide | yes |
| 3 | Hand of Justice (11815) | 1.1 | 10.2 |  |  | 11.3 | 11.5 | 11.3 | 11.4 | 11.4 | 11.3 | 11.3 | top, guide |  |
| 4 | Darkmoon Card: Heroism (19287) | 0.0 | 11.0 |  |  | 11.0 | 11.0 | 11.0 | 11.0 | 11.0 | 11.0 | 11.0 | top |  |
| 5 | Seed of Eternity (278208) | 3.4 |  |  |  | 3.4 | 7.2 | 3.3 | 8.6 | 10.6 | 7.7 | 5.3 | top |  |
| 6 | Frostwolf Insignia Rank 6 (17909) | 0.9 |  |  |  | 0.9 | 4.2 | 0.8 | 8.8 | 9.6 | 6.2 | 3.4 | top, unvalued: unmodelled use |  |
| 7 | Onyxia Blood Talisman (18406) | 0.3 |  |  |  | 0.3 | 5.5 | 0.1 | 7.5 | 9.6 | 6.4 | 3.9 | top |  |
| 8 | The Hanging Thread (278939) | 7.8 |  |  |  | 7.8 | 8.8 | 7.8 | 9.2 | 8.1 | 8.0 | 7.7 | top |  |
| 9 | Adaptive Combat Assistant (272437) | -1.6 | 2.1 |  |  | 0.5 | 1.2 | 0.5 | 8.7 | 7.0 | 1.3 | 1.2 | top, current |  |
| 10 | Heart of Wyrmthalak (22321) | 0.0 | 8.6 |  |  | 8.6 | 8.6 | 8.6 | 8.6 | 8.6 | 8.6 | 8.6 | top, guide |  |
| 11 | Defender's Grip Stabilizer (272440) | -0.3 |  |  |  | -0.3 | 4.8 | -0.5 | 5.6 | 8.3 | 5.3 | 2.5 | top, guide |  |
| 12 | Darkmoon Card: Maelstrom (19289) | 0.0 | 8.2 |  |  | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | top, guide |  |
| 13 | Prism of Duality (278304) | 0.9 | 1.1 |  |  | 2.0 | 8.1 | 1.9 | 2.2 | 1.5 | 1.2 | 1.2 | top |  |
| 14 | Inverted Stopwatch (278975) | 4.5 |  |  |  | 4.5 | 0.3 | 4.8 | 7.3 | 6.5 | 4.2 | 2.7 | top |  |
| 15 | Smolderweb's Eye (13213) | 1.1 |  |  |  | 1.1 | 6.0 | 1.0 | 1.1 | 0.5 | 0.3 | 0.3 | top, guide |  |
| 16 | Rune of the Guard Captain (19120) | 1.9 |  |  |  | 1.9 | 5.7 | 1.8 | 2.0 | 1.6 | 1.4 | 1.4 | top, guide |  |
| 17 | Shen'dralar Relic (277559) | 4.3 |  |  |  | 4.3 | 4.4 | 4.4 | 5.2 | 4.5 | 4.4 | 4.4 | top |  |
| 18 | Defiler's Talisman (20072) | 4.2 |  |  |  | 4.2 | 4.2 | 4.3 | 5.2 | 5.0 | 4.3 | 4.0 | top, unvalued: unmodelled use |  |
| 19 | The Lion Horn of Stormwind (14557) | -0.2 |  |  |  | -0.2 | 2.9 | -0.2 | 3.5 | 5.1 | 3.2 | 1.6 | top, guide |  |
| 20 | Relentless Raider's Seal (272060) | 4.2 |  |  |  | 4.2 | 4.2 | 4.2 | 5.0 | 4.6 | 4.3 | 4.2 | top |  |
| 21 | Smotts' Compass (4130) | 0.5 |  |  |  | 0.5 | 2.1 | 0.4 | 4.5 | 4.8 | 3.1 | 1.7 | guide |  |
| 22 | Mark of Tyranny (13966) | 0.5 |  |  |  | 0.5 | 2.1 | 0.4 | 4.5 | 4.8 | 3.1 | 1.7 | top, guide |  |
| 23 | Frostwolf Insignia Rank 3 (17906) | 0.5 |  |  |  | 0.5 | 2.1 | 0.4 | 4.5 | 4.8 | 3.1 | 1.7 | top, unvalued: unmodelled use |  |
| 24 | Frostwolf Insignia Rank 4 (17907) | 0.5 |  |  |  | 0.5 | 2.1 | 0.4 | 4.5 | 4.8 | 3.1 | 1.7 | top, unvalued: unmodelled use |  |
| 25 | Frostwolf Insignia Rank 5 (17908) | 0.5 |  |  |  | 0.5 | 2.1 | 0.4 | 4.5 | 4.8 | 3.1 | 1.7 | top, unvalued: unmodelled use |  |
| 26 | Arena Grand Master (19024) | 0.5 |  |  |  | 0.5 | 2.1 | 0.4 | 4.5 | 4.8 | 3.1 | 1.7 | top, guide: unmodelled use |  |
| 27 | Mark of the Chosen (17774) | 0.0 | 4.5 |  |  | 4.5 | 4.5 | 4.5 | 4.5 | 4.5 | 4.5 | 4.5 | top |  |
| 28 | Scalding Flamehoof (280074) | 3.0 |  |  |  | 3.0 | 3.9 | 3.1 | 4.1 | 4.3 | 3.5 | 3.1 | top, guide |  |
| 29 | Defiler's Talisman (21115) | 3.5 |  |  |  | 3.5 | 3.5 | 3.6 | 4.3 | 4.2 | 3.6 | 3.4 | top, unvalued: unmodelled use |  |
| 30 | Darkspear Voodoo Seal (272061) | 3.5 |  |  |  | 3.5 | 3.5 | 3.6 | 4.3 | 4.2 | 3.6 | 3.4 | top |  |
| 31 | Bolt's Charged Eyeball (280032) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | top |  |
| 32 | Blackhand's Breadth (13965) | 4.1 |  |  |  | 4.1 | 2.5 | 4.0 | 2.9 | 2.5 | 3.8 | 3.6 | top, guide |  |
| 33 | Guardian Talisman (1490) | 3.2 |  |  |  | 3.2 | 3.2 | 3.2 | 3.9 | 3.8 | 3.2 | 3.0 | top |  |
| 35 | Behemoth Bones (280065) | 3.2 |  |  |  | 3.2 | 3.7 | 3.0 | 3.4 | 3.4 | 3.1 | 3.1 | top, guide |  |
| 37 | Counterattack Lodestone (18537) | 2.9 |  |  |  | 2.9 | 3.3 | 2.7 | 3.0 | 3.0 | 2.8 | 2.8 | guide |  |
| 38 | Force of Will (11810) | -0.1 | 0.7 |  |  | 0.6 | 2.1 | 0.5 | 2.4 | 3.2 | 2.2 | 1.4 | guide |  |
| 39 | Glimmering Mithril Insignia (10418) | 2.9 |  |  |  | 2.9 | 2.7 | 2.9 | 2.7 | 3.0 | 2.8 | 2.4 | unvalued: unmodelled use |  |
| 40 | Cannonball Runner (13382) | 0.4 |  |  |  | 0.4 | 3.0 | 0.3 | 0.5 | 0.2 | 0.1 | 0.1 | guide: unmodelled use |  |
| 43 | Ultra-Flash Shadow Reflector (18639) | 1.9 |  |  |  | 1.9 | 2.6 | 2.0 | 2.6 | 1.1 | 2.1 | 2.1 | unvalued: unmodelled use |  |
| 61 | Heart of Noxxion (17744) | 0.6 |  |  |  | 0.6 | 0.2 | 0.6 | 0.3 | 0.3 | 0.4 | 0.4 | unvalued: unmodelled use |  |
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
| 1 | Secare'alas, Edge of Shattering Skies (278461) | 3.9 | 0.3 | -1.2 |  | 2.9 | 9.5 | 2.9 | 3.7 | 2.9 | 2.1 | 1.9 | top |  |
| 2 | Stormwraith's Talon (278220) | 5.3 |  | -6.3 |  | -1.0 | 0.1 | -0.9 | 8.4 | 6.9 | 0.5 | -0.5 | top |  |
| 3 | Alcor's Sunrazor (14555) | 0.0 | 7.2 |  |  | 7.2 | 7.2 | 7.2 | 7.2 | 7.2 | 7.2 | 7.2 | top, current | yes |
| 4 | Edge of Obsession (278670) | 4.6 |  | -1.9 |  | 2.7 | 5.5 | 2.9 | 5.7 | 6.5 | 4.5 | 3.1 | top |  |
| 5 | Amalgamation Splitter (280207) | 5.7 |  | -4.8 |  | 0.8 | 3.6 | 1.0 | 4.0 | 4.9 | 2.7 | 1.1 | top |  |
| 6 | Scout's Blade (19542) | 4.0 |  | -3.9 |  | 0.1 | 2.8 | 0.3 | 2.9 | 3.7 | 1.9 | 0.6 | top |  |
| 7 | Bone Slicing Hatchet (18737) | 4.0 |  | -4.8 |  | -0.7 | 1.9 | -0.5 | 2.0 | 2.9 | 1.1 | -0.3 | top |  |
| 8 | Felstriker (12590) | 0.0 | 4.0 | -1.9 |  | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | top, guide |  |
| 9 | Iceblade Hacker (13952) | 0.0 | 45.1 | -44.9 |  | 0.2 | 0.2 | 0.2 | 0.2 | 0.2 | 0.2 | 0.2 | top, guide |  |
| 10 | Dark Whisper Blade (20720) | 2.6 |  | -3.2 |  | -0.6 | -0.5 | -0.4 | 0.0 | -0.0 | -0.3 | -0.6 | top |  |
| 11 | Bonescraper (13368) | 2.9 |  | -4.2 |  | -1.4 | -0.9 | -1.5 | -1.2 | -1.2 | -1.4 | -1.4 | top |  |
| 12 | Tooth of the Matriarch (280021) | 4.2 |  | -6.8 |  | -2.6 | -1.6 | -2.5 | -1.6 | -1.1 | -1.6 | -2.5 | top |  |
| 13 | Sacred Glade Talwar (278447) | 5.7 |  | -9.6 |  | -4.0 | -2.0 | -3.9 | -1.9 | -1.2 | -2.8 | -3.8 | top |  |
| 14 | Quel'Serrar (18348) | 3.9 | 8.3 | -14.3 |  | -2.1 | -2.1 | -2.0 | -1.4 | -1.4 | -2.0 | -2.4 | top, guide |  |
| 15 | Greenhammer (279261) | 6.5 |  | -14.5 |  | -8.1 | -1.4 | -7.9 | -5.5 | -5.7 | -7.5 | -8.6 | top, guide |  |
| 16 | Pip's Skinner (12709) | 1.9 |  | -3.9 |  | -2.0 | -1.7 | -2.0 | -1.9 | -1.9 | -2.0 | -2.0 | top |  |
| 17 | King Mosh's Tooth (286613) | 3.1 |  | -8.0 |  | -4.8 | -2.4 | -4.7 | -2.7 | -2.0 | -3.4 | -4.4 | top |  |
| 18 | Bloodstrike Dagger of the Bandit (15247, suffix 990255) | 4.8 |  | -9.4 |  | -4.5 | -3.6 | -4.5 | -3.1 | -3.0 | -4.0 | -4.7 | top |  |
| 18 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 4.2 |  | -9.4 |  | -5.2 | -4.0 | -5.2 | -3.1 | -2.5 | -3.9 | -4.8 | top |  |
| 18 | Bloodstrike Dagger of the Channeler (15247, suffix 990630) | 4.7 |  | -9.4 |  | -4.7 | -4.3 | -4.3 | -3.6 | -3.6 | -3.9 | -4.4 | top |  |
| 18 | Bloodstrike Dagger of the Monkey (15247, suffix 605) | 4.2 |  | -9.4 |  | -5.2 | -3.6 | -5.0 | -3.1 | -2.6 | -4.1 | -5.0 | top |  |
| 19 | Beastbreaker (278222) | 4.2 |  | -7.4 |  | -3.2 | -3.0 | -3.2 | -2.6 | -2.6 | -3.2 | -3.5 | top |  |
| 20 | Frightalon (14024) | 1.9 |  | -5.0 |  | -3.1 | -2.9 | -3.2 | -3.0 | -3.0 | -3.2 | -3.2 | top |  |
| 21 | Katerina's Shanker (276738) | 1.4 |  | -9.3 |  | -7.9 | -5.7 | -7.8 | -4.6 | -4.0 | -5.7 | -7.0 | top |  |
| 23 | Ironfoe (11684) | 0.0 | 23.3 | -27.4 |  | -4.2 | -4.2 | -4.2 | -4.2 | -4.2 | -4.2 | -4.2 | top, guide |  |
| 30 | Eskhandar's Right Claw (18203) | 0.0 | 6.8 | -14.0 | 0.7 | -6.5 | -6.5 | -6.5 | -6.5 | -6.5 | -6.5 | -6.5 | set partner |  |
| 39 | Mirah's Song (15806) | 3.6 |  | -14.1 |  | -10.5 | -8.5 | -10.4 | -8.8 | -8.2 | -9.3 | -10.2 | guide |  |
| 40 | Ironwood Blade (279259) | 6.9 |  | -20.2 |  | -13.3 | -8.2 | -13.3 | -12.2 | -12.8 | -13.9 | -14.2 | guide |  |
| 42 | Julie's Dagger (6660) | 0.0 |  | -8.5 |  | -8.5 | -8.5 | -8.5 | -8.5 | -8.5 | -8.5 | -8.5 | unvalued: unmodelled chance on hit |  |
| 50 | Silent Fang (13953) | 0.0 |  | -9.8 |  | -9.8 | -9.8 | -9.8 | -9.8 | -9.8 | -9.8 | -9.8 | unvalued: unmodelled chance on hit |  |
| 53 | Scaleguard Scimitar (280022) | 9.2 |  | -20.7 |  | -11.4 | -10.9 | -11.4 | -10.1 | -10.8 | -11.0 | -11.5 | guide |  |
| 55 | Talon of Tor'Rel (280012) | 3.3 |  | -14.1 |  | -10.8 | -10.6 | -10.8 | -10.3 | -10.3 | -10.8 | -10.9 | guide |  |
| 101 | Cinderedge Crescent (280029) | 6.9 |  | -26.2 |  | -19.3 | -19.9 | -19.4 | -19.1 | -19.4 | -19.4 | -19.8 | guide |  |
| 110 | Fist of Stone (17733) | 3.9 |  | -25.2 |  | -21.3 | -21.4 | -21.2 | -20.6 | -20.6 | -21.2 | -21.6 | unvalued: unmodelled chance on hit |  |
| 115 | Hurd Smasher (13198) | 0.0 |  | -21.2 |  | -21.2 | -21.2 | -21.2 | -21.2 | -21.2 | -21.2 | -21.2 | unvalued: unmodelled chance on hit |  |
| 120 | Blade of Senseless Slaughter (284101) | 5.0 |  | -28.6 | 0.4 | -23.2 | -22.2 | -23.2 | -22.1 | -21.8 | -22.7 | -23.2 | set partner |  |
| 123 | Enchanted Azsharite Felbane Dagger (10697) | 1.7 |  | -24.4 |  | -22.8 | -22.4 | -22.8 | -22.6 | -22.6 | -22.8 | -22.8 | unvalued: unmodelled use |  |
| 128 | Jang'thraze the Protector (9380) | 0.0 |  | -22.9 |  | -22.9 | -22.9 | -22.9 | -22.9 | -22.9 | -22.9 | -22.9 | unvalued: unmodelled use, chance on hit |  |
| 129 | Jang'thraze the Protector (11086) | 0.0 |  | -22.9 |  | -22.9 | -22.9 | -22.9 | -22.9 | -22.9 | -22.9 | -22.9 | unvalued: unmodelled use, chance on hit |  |
| 137 | Fist of the Damned (10804) | -0.1 |  | -24.8 |  | -24.9 | -24.1 | -24.9 | -23.9 | -23.5 | -23.9 | -24.4 | unvalued: unmodelled chance on hit |  |
| 145 | Fist of Stone (17943) | 1.1 |  | -25.4 |  | -24.3 | -24.4 | -24.3 | -24.4 | -24.2 | -24.4 | -24.5 | unvalued: unmodelled chance on hit |  |
| 150 | Thrash Blade (17705) | 0.0 | 10.1 | -35.0 |  | -24.9 | -24.9 | -24.9 | -24.9 | -24.9 | -24.9 | -24.9 | guide |  |
| 152 | Krol Blade (2244) | 7.5 |  | -32.5 |  | -25.1 | -26.5 | -25.1 | -25.9 | -26.1 | -25.3 | -25.6 | guide |  |
| 176 | Dal'Rend's Sacred Charge (12940) | 5.0 |  | -32.7 |  | -27.7 | -29.2 | -27.8 | -28.9 | -29.2 | -28.0 | -28.1 | guide |  |
| 218 | Demonfork (12621) | 0.0 |  | -36.1 |  | -36.1 | -36.1 | -36.1 | -36.1 | -36.1 | -36.1 | -36.1 | unvalued: unmodelled chance on hit |  |
| 221 | Serenity (12781) | 0.0 |  | -37.8 |  | -37.8 | -37.8 | -37.8 | -37.8 | -37.8 | -37.8 | -37.8 | unvalued: unmodelled chance on hit |  |

## offhand (25 of 1097 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bulwark of Lost Seasons (278216) | 100.2 |  |  |  | 100.2 | 100.9 | 100.0 | 104.0 | 109.5 | 102.8 | 89.7 | top | yes |
| 2 | Barrow Bastion (278992) | 95.2 |  |  |  | 95.2 | 96.6 | 95.0 | 102.0 | 107.1 | 99.5 | 86.0 | top |  |
| 3 | Crystalline Rampart (278658) | 101.0 |  |  |  | 101.0 | 103.8 | 101.0 | 101.3 | 104.5 | 99.8 | 88.2 | top |  |
| 4 | The Immovable Object (19321) | 98.2 |  |  |  | 98.2 | 96.9 | 98.2 | 100.0 | 102.0 | 98.4 | 87.8 | top, current |  |
| 5 | Evergreen Shield (279262) | 99.0 |  |  |  | 99.0 | 95.2 | 99.0 | 98.2 | 101.5 | 98.1 | 87.0 | top, guide |  |
| 6 | Intricately Runed Shield (18696) | 89.7 |  |  |  | 89.7 | 88.5 | 89.7 | 91.1 | 92.9 | 90.0 | 80.2 | top, guide |  |
| 7 | Draconian Deflector (12602) | 80.5 |  |  |  | 80.5 | 82.5 | 80.4 | 85.1 | 90.2 | 84.2 | 72.8 | top, guide |  |
| 8 | Barrier Shield (18499) | 85.7 |  |  |  | 85.7 | 85.5 | 85.8 | 90.2 | 89.6 | 89.1 | 77.3 | top, guide |  |
| 9 | Avalanchion's Stony Hide (18673) | 85.5 |  |  |  | 85.5 | 84.0 | 85.5 | 86.8 | 89.0 | 85.3 | 76.0 | top, guide |  |
| 10 | Petrified Bark Shield (18352) | 86.2 |  |  |  | 86.2 | 84.8 | 86.1 | 86.9 | 88.7 | 86.3 | 77.0 | top |  |
| 11 | Bloodfur Bulwark (280063) | 83.6 |  |  |  | 83.6 | 83.2 | 83.8 | 88.4 | 88.0 | 86.8 | 75.2 | top, guide |  |
| 12 | Darrowshire Strongguard (14002) | 81.5 |  |  |  | 81.5 | 81.2 | 81.4 | 83.7 | 87.7 | 82.9 | 72.5 | top |  |
| 13 | Raptorscale Bulwark (280014) | 81.8 |  |  |  | 81.8 | 81.1 | 81.6 | 83.3 | 86.7 | 82.5 | 73.0 | top |  |
| 14 | Dreadguard's Protector (18756) | 82.8 |  |  |  | 82.8 | 81.2 | 82.7 | 82.8 | 85.9 | 82.2 | 73.0 | top, guide |  |
| 15 | Sacred Protector (16998) | 82.3 |  |  |  | 82.3 | 80.5 | 82.3 | 82.8 | 85.8 | 81.8 | 72.3 | top |  |
| 16 | Antique Bulwark (281637) | 76.5 |  |  |  | 76.5 | 77.8 | 76.5 | 80.5 | 85.0 | 79.4 | 69.0 | top |  |
| 17 | Skullflame Shield (1168) | 82.2 | -0.1 |  |  | 82.2 | 80.5 | 82.1 | 81.8 | 84.5 | 81.5 | 72.0 | top |  |
| 18 | Draconian Aegis of the Legion (22336) | 81.3 |  |  |  | 81.3 | 79.5 | 81.3 | 81.4 | 84.5 | 80.9 | 71.5 | top |  |
| 19 | Argent Defender (13243) | 80.9 |  |  |  | 80.9 | 79.0 | 80.8 | 81.2 | 84.2 | 80.3 | 71.0 | top |  |
| 20 | Triumphant Shield of the Monkey (15687, suffix 614) | 78.2 |  |  |  | 78.2 | 78.8 | 78.3 | 80.7 | 84.0 | 79.2 | 69.5 | top |  |
| 21 | Husk of Nerub'enkan (13529) | 79.9 |  |  |  | 79.9 | 78.3 | 79.8 | 80.7 | 84.0 | 79.9 | 70.3 | top |  |
| 22 | Fatebound Buckler (279831) | 79.5 |  |  |  | 79.5 | 79.2 | 79.4 | 81.2 | 83.7 | 80.0 | 71.0 | top |  |
| 27 | Rattlecage Buckler (14528) | 80.3 |  |  |  | 80.3 | 78.7 | 80.2 | 80.5 | 83.0 | 79.8 | 70.6 | top |  |
| 30 | Observer's Shield (18485) | 78.9 |  |  |  | 78.9 | 82.2 | 78.8 | 79.0 | 81.5 | 77.7 | 68.7 | top, guide |  |
| 51 | Blackskull Shield (1169) | 67.0 |  |  |  | 67.0 | 65.8 | 66.9 | 74.0 | 75.5 | 67.0 | 58.9 | guide |  |

## ranged (34 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 4.3 |  |  |  | 4.3 | 10.1 | 4.2 | 5.0 | 4.3 | 3.6 | 3.5 | top, current | yes |
| 2 | Wraithfang Knives (278260) | 4.3 |  |  |  | 4.3 | 10.0 | 4.2 | 5.0 | 4.3 | 3.6 | 3.5 | top |  |
| 3 | Blackcrow (12651) | 1.2 |  |  |  | 1.2 | 6.4 | 1.2 | 1.9 | 1.6 | 1.1 | 0.8 | top, guide |  |
| 4 | Satyr's Bow (18323) | 1.1 |  |  |  | 1.1 | 6.3 | 1.1 | 1.4 | 0.8 | 0.6 | 0.6 | top, guide |  |
| 5 | Deep Jungle Rifle (280020) | 3.5 |  |  |  | 3.5 | 6.2 | 3.5 | 4.0 | 3.7 | 3.2 | 3.0 | top, guide |  |
| 6 | Eaglehorn Long Bow (13023) | 3.2 |  |  |  | 3.2 | 5.2 | 3.3 | 5.3 | 6.0 | 4.5 | 3.5 | top |  |
| 7 | Carapace Spine Crossbow (18738) | 4.1 |  |  |  | 4.1 | 5.0 | 4.2 | 5.7 | 5.9 | 4.8 | 4.1 | top |  |
| 8 | Outrider's Bow (19558) | 4.2 |  |  |  | 4.2 | 5.0 | 4.3 | 5.7 | 5.9 | 4.8 | 4.2 | top |  |
| 9 | Gorewood Bow (16996) | 4.2 |  |  |  | 4.2 | 4.8 | 4.2 | 5.4 | 5.5 | 4.6 | 4.1 | top, guide |  |
| 10 | Heartseeking Crossbow (13040) | 3.0 |  |  |  | 3.0 | 4.8 | 3.1 | 5.0 | 5.5 | 4.2 | 3.3 | top |  |
| 11 | Archstrike Bow of the Beast (15289, suffix 990031) | 3.9 |  |  |  | 3.9 | 4.7 | 4.0 | 5.2 | 5.3 | 4.4 | 3.9 | top |  |
| 12 | Hawkeye Bow of the Beast (15296, suffix 990031) | 3.9 |  |  |  | 3.9 | 4.7 | 4.0 | 5.2 | 5.3 | 4.4 | 3.9 | top |  |
| 13 | Gryphonwing Long Bow (13022) | 2.9 |  |  |  | 2.9 | 4.5 | 3.0 | 4.6 | 5.1 | 3.9 | 3.0 | top |  |
| 14 | Ankle Slicers (284587) | 4.3 |  |  |  | 4.3 | 4.5 | 4.3 | 5.0 | 5.0 | 4.3 | 4.1 | top |  |
| 15 | Starlight Throwing Knives (278540) | 2.2 |  |  |  | 2.2 | 3.9 | 2.0 | 4.0 | 5.0 | 3.9 | 3.0 | top |  |
| 16 | Bloodseeker (19107) | 3.0 |  |  |  | 3.0 | 4.6 | 3.0 | 4.4 | 4.9 | 4.0 | 3.3 | top, guide |  |
| 17 | Willey's Portable Howitzer (13380) | 4.2 |  |  |  | 4.2 | 4.2 | 4.2 | 4.8 | 4.8 | 4.2 | 3.9 | top |  |
| 18 | Ancient Bone Bow (18680) | 1.9 |  |  |  | 1.9 | 4.2 | 2.0 | 4.0 | 4.7 | 3.4 | 2.4 | top |  |
| 19 | Assassin's Throwing Axe (21135) | 1.9 |  |  |  | 1.9 | 4.2 | 2.0 | 4.0 | 4.7 | 3.4 | 2.4 | top |  |
| 20 | Escape Plan (287026) | 1.9 |  |  |  | 1.9 | 4.2 | 2.0 | 4.0 | 4.7 | 3.4 | 2.4 | top |  |
| 21 | Ogre Toothpick Shooter (18482) | 2.9 |  |  |  | 2.9 | 4.0 | 3.0 | 4.3 | 4.7 | 3.6 | 3.0 | top |  |
| 22 | Outrider's Bow (19559) | 3.4 |  |  |  | 3.4 | 4.0 | 3.5 | 4.5 | 4.7 | 3.8 | 3.3 | top |  |
| 23 | Blasthorn Bow of the Beast (15288, suffix 990159) | 3.4 |  |  |  | 3.4 | 4.0 | 3.4 | 4.3 | 4.5 | 3.8 | 3.3 | top |  |
| 23 | Blasthorn Bow of the Champion (15288, suffix 990160) | 2.8 |  |  |  | 2.8 | 3.6 | 2.8 | 4.2 | 4.5 | 3.6 | 3.0 | top |  |
| 24 | Burnside Rifle of the Beast (15324, suffix 990159) | 3.4 |  |  |  | 3.4 | 4.0 | 3.4 | 4.3 | 4.5 | 3.8 | 3.3 | top |  |
| 24 | Burnside Rifle of the Champion (15324, suffix 990160) | 2.8 |  |  |  | 2.8 | 3.6 | 2.8 | 4.2 | 4.5 | 3.6 | 3.0 | top |  |
| 25 | Sharpshooter Harquebus of the Beast (15325, suffix 990159) | 3.4 |  |  |  | 3.4 | 4.0 | 3.4 | 4.3 | 4.5 | 3.8 | 3.3 | top |  |
| 25 | Sharpshooter Harquebus of the Champion (15325, suffix 990160) | 2.8 |  |  |  | 2.8 | 3.6 | 2.8 | 4.2 | 4.5 | 3.6 | 3.0 | top |  |
| 26 | Burstshot Harquebus (13248) | 3.8 |  |  |  | 3.8 | 3.9 | 3.8 | 4.4 | 4.3 | 3.8 | 3.6 | top |  |
| 27 | Precisely Calibrated Boomstick (2100) | 3.2 |  |  |  | 3.2 | 3.9 | 3.3 | 4.0 | 4.2 | 4.0 | 3.4 | top, guide |  |
| 29 | Truesight Rifle (280083) | 4.2 |  |  |  | 4.2 | 3.5 | 4.2 | 4.0 | 3.8 | 4.1 | 3.9 | top, guide |  |
| 34 | Flawless Arcanite Rifle (16007) | 3.2 |  |  |  | 3.2 | 3.2 | 3.2 | 3.9 | 3.8 | 3.2 | 3.0 | top |  |
| 36 | Abigail's Hope (276332) | 3.2 |  |  |  | 3.2 | 3.4 | 3.2 | 3.8 | 3.7 | 3.3 | 3.1 | top |  |
| 37 | Crystal Slugthrower (20722) | 3.3 |  |  |  | 3.3 | 3.6 | 3.2 | 3.7 | 3.7 | 3.3 | 3.1 | top |  |

