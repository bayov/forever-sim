# Shortlist: warrior_protection_balanced

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `775de90cdbb9d9d14800`, in 8m45s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.6% (below 8% hit), Defense 354.0 (below 440 Defense), miss+dodge+parry+block 55.9% (below uncrushable).

Final set: hit 7.5% (below 8% hit), Defense 375.0 (below 440 Defense), miss+dodge+parry+block 59.6% (below uncrushable).

Weights per point (the six largest):

- current: Crit 5.5389, Expertise 4.9990, Parry 3.2462, Dodge 2.9099, Hit 2.5696, MeleeHaste 2.1412
- below 8% hit: Hit 8.6989, Crit 4.6004, Parry 3.7235, Dodge 3.1217, Expertise 1.9294, MeleeHaste 0.9760
- above 8% hit: Crit 4.6628, Expertise 3.6764, Parry 3.6695, Dodge 3.4001, MeleeHaste 2.2254, Hit 0.8350
- below 440 Defense: Crit 4.9541, MeleeHaste 3.3881, Hit 3.2982, Parry 2.8874, Dodge 2.7854, Expertise 2.3899
- above 440 Defense: Crit 4.4947, MeleeHaste 3.7553, Parry 2.7637, Dodge 2.5108, Hit 2.1590, Defense 0.4630
- below uncrushable: Expertise 6.8245, Parry 5.4303, Dodge 5.4102, Crit 4.6289, MeleeHaste 2.3814, Hit 1.6700
- above uncrushable: Crit 5.8506, Dodge 4.6931, Parry 4.3966, Expertise 3.6410, MeleeHaste 1.9723, Hit 1.9678

## head (42 of 2023 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greathelm of Glory (280910) | 43.9 |  |  | 2.0 | 46.0 | 41.1 | 44.9 | 37.2 | 31.3 | 52.5 | 41.0 | top, guide: Battleplate of Glory: 3 piece bonus not modelled | yes |
| 2 | Helm of the Unbreakable (278315) | 42.5 |  |  |  | 42.5 | 36.9 | 41.0 | 33.2 | 26.9 | 48.0 | 36.8 | top, current |  |
| 3 | Lionheart Helm (12640) | 37.0 |  |  |  | 37.0 | 46.6 | 31.1 | 33.2 | 28.4 | 32.5 | 33.5 | top, guide |  |
| 4 | Helm of Wrath (16963) | 41.9 |  |  |  | 41.9 | 40.6 | 43.0 | 36.5 | 33.1 | 46.6 | 38.3 | top, unvalued: Battlegear of Wrath: 3 piece bonus not modelled |  |
| 5 | Helm of Glory (280904) | 41.6 |  |  | 3.9 | 45.5 | 42.6 | 44.5 | 41.0 | 37.5 | 45.0 | 40.9 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 6 | Thaloruun, Crown of the Wild King (278488) | 41.0 |  |  |  | 41.0 | 38.2 | 37.2 | 35.8 | 29.4 | 44.9 | 38.2 | top |  |
| 7 | Crown of the Crescent Hunt (278302) | 35.3 |  |  |  | 35.3 | 44.8 | 31.1 | 34.0 | 27.4 | 38.5 | 31.8 | top |  |
| 8 | Hood of Fractured Halls (278972) | 30.9 |  |  |  | 30.9 | 42.9 | 26.9 | 30.5 | 25.2 | 32.8 | 27.9 | top |  |
| 9 | Greathelm of the Colossus (278258) | 36.9 |  |  |  | 36.9 | 42.2 | 35.1 | 32.3 | 27.8 | 36.1 | 31.2 | top |  |
| 10 | Faceguard of Heroism (226869) | 34.7 |  |  | 2.4 | 37.0 | 36.2 | 37.8 | 32.0 | 29.4 | 40.5 | 33.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Helm of the Executioner (22411) | 30.6 |  |  |  | 30.6 | 38.8 | 28.1 | 27.3 | 22.5 | 29.3 | 25.2 | top, guide |  |
| 12 | Crown of Heroism (226860) | 36.4 |  |  | 2.4 | 38.7 | 36.7 | 38.1 | 33.2 | 29.2 | 38.1 | 33.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 13 | Helm of the Empty Vessel (278432) | 36.4 |  |  |  | 36.4 | 31.6 | 34.8 | 28.1 | 22.0 | 38.5 | 29.9 | top |  |
| 14 | Mask of Festering Madness (278237) | 29.4 |  |  |  | 29.4 | 38.4 | 25.9 | 29.3 | 24.0 | 32.5 | 27.1 | top |  |
| 15 | Roostkeeper's Visage (278273) | 30.1 |  |  |  | 30.1 | 27.6 | 30.1 | 25.5 | 21.9 | 37.0 | 28.1 | top |  |
| 16 | Helm of Valor (16731) | 32.4 |  |  | 2.3 | 34.6 | 34.3 | 34.3 | 30.3 | 26.2 | 36.0 | 30.1 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Mask of the Dreadmother (278936) | 29.7 |  |  |  | 29.7 | 30.9 | 29.8 | 27.7 | 25.3 | 36.0 | 29.1 | top |  |
| 18 | Outlaw's Collar (279253) | 33.5 |  |  |  | 33.5 | 33.0 | 31.6 | 31.1 | 26.1 | 35.8 | 31.1 | top, guide |  |
| 19 | Crown of the Blackmaw (278960) | 35.8 |  |  |  | 35.8 | 33.9 | 35.0 | 30.2 | 26.5 | 34.9 | 31.2 | top |  |
| 20 | Stalwart Helm (250599) | 24.3 |  |  |  | 24.3 | 35.6 | 20.1 | 21.8 | 17.8 | 21.5 | 20.2 | top |  |
| 21 | Vanguard Greathelm (279490) | 31.4 |  |  |  | 31.4 | 29.9 | 32.0 | 26.2 | 23.0 | 33.7 | 27.3 | top |  |
| 22 | Helm of Narv (2245) | 30.7 |  |  |  | 30.7 | 31.3 | 30.1 | 27.9 | 23.3 | 33.6 | 26.9 | top |  |
| 23 | Howling Peak Helm (279515) | 29.1 |  |  |  | 29.1 | 30.3 | 27.6 | 26.8 | 22.2 | 32.8 | 26.4 | top |  |
| 24 | Enchanted Thorium Helm (12620) | 29.5 |  |  |  | 29.5 | 28.7 | 30.1 | 25.1 | 22.9 | 32.6 | 26.9 | top, guide |  |
| 25 | Dinofrill Casque (280019) | 30.4 |  |  |  | 30.4 | 29.9 | 28.8 | 27.4 | 23.0 | 32.0 | 27.6 | top |  |
| 26 | Mask of the Unforgiven (13404) | 20.8 |  |  |  | 20.8 | 31.9 | 16.9 | 20.4 | 17.1 | 20.3 | 19.6 | top, guide |  |
| 28 | The Black Helm (276071) | 28.8 |  |  |  | 28.8 | 28.0 | 29.2 | 24.4 | 22.3 | 31.6 | 26.1 | top |  |
| 30 | Lightforge Helm (16727) | 28.8 |  |  | 0.8 | 29.4 | 29.0 | 29.0 | 25.3 | 21.8 | 30.3 | 25.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Crown of Vigilance (278451) | 30.2 |  |  |  | 30.2 | 27.7 | 29.2 | 24.8 | 21.1 | 28.7 | 25.8 | top |  |
| 36 | Beaststalker's Cap (16677) | 24.9 |  |  | 1.6 | 26.5 | 27.2 | 25.4 | 24.2 | 20.4 | 29.4 | 23.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Savage Gladiator Helm (11729) | 24.5 |  |  | 1.8 | 26.3 | 26.6 | 26.1 | 23.8 | 20.2 | 28.4 | 23.1 | set partner |  |
| 49 | Shadowcraft Cap (16707) | 22.2 |  |  | 1.6 | 23.8 | 24.9 | 22.9 | 22.6 | 19.1 | 27.1 | 21.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Imperial Plate Helm (12427) | 23.4 |  |  | 3.5 | 26.9 | 26.1 | 26.9 | 23.1 | 20.6 | 26.9 | 23.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 95 | Defias Enforcer's Mask (287019) | 18.6 |  |  |  | 18.6 | 15.2 | 17.7 | 14.3 | 10.2 | 20.8 | 14.9 | guide: set not in the sim |  |
| 134 | Coif of Elements (16667) | 14.6 |  |  | 0.8 | 15.3 | 14.7 | 15.4 | 12.8 | 11.2 | 15.3 | 12.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Wildheart Cowl (16720) | 8.9 |  |  | 1.6 | 10.6 | 10.3 | 10.7 | 9.2 | 8.2 | 10.8 | 9.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Dreadmist Mask (16698) | 7.0 |  |  | 0.8 | 7.7 | 7.4 | 8.2 | 6.8 | 5.7 | 8.1 | 6.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Devout Crown (16693) | 6.3 |  |  | 0.8 | 7.0 | 6.8 | 7.4 | 6.2 | 5.2 | 7.4 | 5.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | The Postmaster's Band (13390) | 5.3 |  |  | 0.9 | 6.2 | 5.9 | 6.5 | 5.5 | 4.6 | 6.4 | 5.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 198 | Magister's Crown (16686) | 5.3 |  |  | 0.8 | 6.0 | 5.8 | 6.3 | 5.3 | 4.5 | 6.2 | 5.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 223 | Twilight Cultist Cowl (20408) | 1.8 |  |  |  | 1.8 | 1.6 | 1.7 | 1.4 | 1.1 | 1.6 | 1.4 | unvalued: set not in the sim |  |
| 229 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (36 of 532 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 13.7 |  |  |  | 13.7 | 24.3 | 10.5 | 14.8 | 11.2 | 14.3 | 12.1 | top |  |
| 2 | Locket of Forbidden Love (279498) | 21.6 |  |  |  | 21.6 | 17.8 | 18.6 | 18.0 | 13.3 | 23.8 | 20.1 | top |  |
| 3 | Skywarden Pendant (278298) | 13.8 |  |  |  | 13.8 | 20.4 | 10.9 | 14.2 | 11.3 | 14.4 | 13.1 | top |  |
| 4 | Great Bear's Mark (278323) | 15.4 |  |  |  | 15.4 | 12.6 | 14.8 | 12.2 | 9.3 | 19.7 | 13.8 | top |  |
| 5 | Onyxia Tooth Pendant (18404) | 14.4 |  |  |  | 14.4 | 19.7 | 11.6 | 14.2 | 11.6 | 13.8 | 13.7 | top |  |
| 6 | Amulet of the Darkmoon (19491) | 15.6 |  |  |  | 15.6 | 17.1 | 14.6 | 15.4 | 13.1 | 18.6 | 15.0 | top, guide |  |
| 7 | Gorget of Remorse (278475) | 16.1 |  |  |  | 16.1 | 16.1 | 14.3 | 13.0 | 8.8 | 18.6 | 13.2 | top, current | yes |
| 8 | Oath of Elune (278538) | 12.8 |  |  |  | 12.8 | 13.2 | 14.2 | 12.1 | 11.2 | 17.9 | 14.3 | top |  |
| 9 | Horn of Ve'han (275736) | 8.4 |  |  |  | 8.4 | 16.4 | 6.7 | 9.1 | 7.5 | 9.3 | 8.0 | top, guide |  |
| 10 | Eskhandar's Collar (18205) | 12.1 |  |  | 2.6 | 14.6 | 13.8 | 14.1 | 13.6 | 12.3 | 14.2 | 13.9 | top |  |
| 11 | Talisman of Evasion (13177) | 9.0 |  |  |  | 9.0 | 10.0 | 9.1 | 8.9 | 8.7 | 14.6 | 12.2 | top |  |
| 12 | Pendant of Celerity (22340) | 7.5 |  |  |  | 7.5 | 14.4 | 5.1 | 8.4 | 6.4 | 8.0 | 7.0 | top, guide |  |
| 13 | Evil Eye Pendant (18381) | 9.9 |  |  |  | 9.9 | 11.2 | 9.1 | 10.1 | 9.6 | 14.2 | 11.7 | top |  |
| 14 | Beads of Ogre Might (22150) | 7.6 |  |  |  | 7.6 | 13.9 | 6.1 | 8.0 | 6.4 | 7.0 | 6.4 | top, guide |  |
| 15 | Riptide Pendant (278933) | 13.6 |  |  |  | 13.6 | 12.9 | 13.1 | 12.5 | 11.3 | 13.3 | 13.1 | top |  |
| 16 | Star of Mystaria (12103) | 5.7 |  |  |  | 5.7 | 13.6 | 3.6 | 6.5 | 4.5 | 4.8 | 4.3 | top |  |
| 17 | Scout's Medallion (19534) | 10.8 |  |  |  | 10.8 | 11.8 | 10.1 | 10.7 | 8.8 | 13.2 | 10.2 | top |  |
| 18 | Artifact Seeker's Pendant (277202) | 11.1 |  |  |  | 11.1 | 11.8 | 11.1 | 10.8 | 9.1 | 12.9 | 10.1 | top |  |
| 19 | Everstaring Abomination Eye (284097) | 6.9 |  |  |  | 6.9 | 12.9 | 5.7 | 7.2 | 5.3 | 6.5 | 5.3 | top |  |
| 20 | Verek's Collar (11755) | 8.0 |  |  |  | 8.0 | 8.3 | 8.8 | 7.5 | 7.2 | 11.8 | 9.8 | top |  |
| 21 | Sentimental Locket (276740) | 5.0 |  |  |  | 5.0 | 11.2 | 3.5 | 6.2 | 5.1 | 4.8 | 4.8 | top |  |
| 22 | Woven Ivy Necklace (19159) | 9.4 |  |  |  | 9.4 | 10.2 | 9.2 | 9.2 | 7.8 | 11.2 | 8.8 | top |  |
| 23 | Prismatic Pendant of Eluding (12048, suffix 1772) | 7.3 |  |  |  | 7.3 | 8.2 | 7.2 | 7.4 | 6.3 | 11.1 | 9.3 | top |  |
| 23 | Prismatic Pendant of the Beast (12048, suffix 990309) | 8.8 |  |  |  | 8.8 | 9.3 | 8.8 | 8.6 | 7.2 | 10.3 | 8.0 | top |  |
| 23 | Prismatic Pendant of the Monkey (12048, suffix 612) | 8.8 |  |  |  | 8.8 | 9.5 | 8.3 | 8.7 | 7.0 | 10.7 | 8.2 | top |  |
| 24 | Nacreous Shell Necklace (22403) | 4.9 |  |  |  | 4.9 | 10.9 | 3.4 | 5.5 | 3.9 | 4.2 | 3.8 | top |  |
| 25 | Whisperchain Amulet (278453) | 10.4 |  |  |  | 10.4 | 9.2 | 10.2 | 10.1 | 8.8 | 10.7 | 10.3 | top |  |
| 26 | Scout's Medallion (19535) | 8.6 |  |  |  | 8.6 | 9.4 | 8.1 | 8.6 | 7.0 | 10.6 | 8.2 | top |  |
| 27 | Jungle Necklace of Eluding (12046, suffix 1769) | 6.9 |  |  |  | 6.9 | 7.7 | 6.8 | 6.8 | 5.9 | 10.4 | 8.8 | top |  |
| 28 | Shockseed Amulet (278546) | 10.4 |  |  |  | 10.4 | 9.2 | 10.0 | 9.1 | 7.7 | 10.2 | 9.8 | top |  |
| 29 | Conqueror's Medallion (12059) | 8.9 |  |  |  | 8.9 | 9.4 | 8.9 | 8.6 | 7.3 | 10.2 | 8.1 | top |  |
| 35 | Seed of Unreason (278271) | 9.7 |  |  |  | 9.7 | 9.0 | 8.7 | 8.8 | 8.3 | 8.7 | 9.8 | top |  |
| 37 | Medallion of Grand Marshal Morris (13091) | 5.8 |  |  |  | 5.8 | 6.0 | 6.5 | 5.6 | 6.3 | 9.4 | 7.5 | guide |  |
| 44 | Mark of Fordring (15411) | 8.5 |  |  |  | 8.5 | 7.8 | 7.5 | 7.7 | 7.2 | 7.5 | 8.7 | guide |  |
| 50 | Will of the Martyr (17044) | 6.8 |  |  |  | 6.8 | 6.9 | 7.0 | 6.2 | 5.6 | 7.0 | 5.8 | guide |  |
| 70 | Lei of Lilies (1315) | 3.3 |  |  |  | 3.3 | 3.2 | 3.7 | 3.0 | 2.4 | 3.7 | 2.5 | unvalued: unmodelled use |  |

## shoulder (43 of 1782 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 43.0 |  |  |  | 43.0 | 39.9 | 40.9 | 35.4 | 29.9 | 49.0 | 39.0 | top |  |
| 2 | Shoulders of Glory (280903) | 39.9 |  |  | 3.9 | 43.8 | 40.8 | 41.4 | 36.6 | 30.1 | 47.4 | 38.2 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Pauldrons of Glory (280909) | 37.8 |  |  | 2.0 | 39.8 | 35.3 | 38.5 | 31.9 | 26.6 | 44.8 | 35.2 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 4 | Pit Lord Pauldrons (278613) | 39.3 |  |  |  | 39.3 | 33.7 | 37.2 | 30.2 | 24.5 | 44.6 | 34.5 | top |  |
| 5 | Shoulders of Glory (273946) | 34.9 |  |  | 3.9 | 38.8 | 36.0 | 36.6 | 32.5 | 26.7 | 42.0 | 33.9 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 6 | Defiler's Plate Spaulders (20212) | 35.5 |  |  | 2.8 | 38.3 | 38.6 | 37.1 | 34.0 | 29.6 | 40.5 | 34.2 | top |  |
| 7 | Pauldrons of Shattered Summits (278915) | 34.6 |  |  |  | 34.6 | 39.2 | 30.6 | 30.1 | 26.3 | 31.4 | 31.2 | top |  |
| 8 | Pauldrons of Glory (273950) | 32.0 |  |  | 2.0 | 34.0 | 30.6 | 33.1 | 27.6 | 23.3 | 38.1 | 30.2 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 9 | Drake Root Pauldrons (278394) | 35.6 |  |  |  | 35.6 | 35.9 | 34.2 | 31.1 | 26.8 | 37.5 | 31.5 | top |  |
| 10 | Defiler's Lamellar Spaulders (20184) | 33.9 |  |  |  | 33.9 | 34.3 | 32.5 | 29.8 | 25.6 | 35.9 | 30.1 | top |  |
| 11 | Pauldrons of Heroism (226867) | 30.2 |  |  | 2.4 | 32.5 | 32.5 | 32.0 | 28.6 | 25.6 | 35.4 | 29.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 12 | Darkspear Epaulets (272106) | 31.6 |  |  |  | 31.6 | 32.0 | 28.9 | 29.1 | 24.6 | 34.2 | 29.9 | top |  |
| 13 | Spaulders of the King's Hunt (278410) | 26.6 |  |  |  | 26.6 | 34.0 | 23.5 | 25.1 | 20.1 | 28.1 | 23.4 | top |  |
| 14 | Spaulders of Heroism (226858) | 29.8 |  |  | 2.4 | 32.1 | 32.0 | 31.3 | 28.2 | 24.4 | 33.6 | 28.3 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Darkspear Spaulders (272108) | 33.4 |  |  |  | 33.4 | 31.2 | 32.7 | 28.1 | 24.3 | 32.5 | 28.8 | top |  |
| 16 | Spaulders of Valor (16733) | 27.8 |  |  | 2.3 | 30.1 | 29.9 | 29.6 | 26.4 | 23.6 | 32.5 | 27.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Doomwarden Spaulders (278987) | 26.4 |  |  |  | 26.4 | 22.8 | 25.7 | 21.2 | 17.3 | 32.4 | 24.0 | top |  |
| 18 | Pauldrons of Zin-Azshari (278526) | 30.2 |  |  |  | 30.2 | 26.2 | 28.6 | 23.1 | 18.1 | 31.6 | 24.9 | top |  |
| 19 | Lightforge Spaulders (16729) | 25.4 |  |  | 0.8 | 26.1 | 31.1 | 24.1 | 23.2 | 19.4 | 25.8 | 22.1 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Mantle of the Greatstag (278212) | 24.5 |  |  |  | 24.5 | 25.4 | 24.8 | 22.8 | 21.1 | 30.4 | 24.4 | top |  |
| 21 | Defiler's Leather Shoulders (20194) | 25.2 |  |  | 2.8 | 27.9 | 28.9 | 26.9 | 25.8 | 22.4 | 30.4 | 25.5 | top |  |
| 22 | Defiler's Chain Pauldrons (20158) | 24.6 |  |  | 2.8 | 27.4 | 28.1 | 26.2 | 25.1 | 21.2 | 30.1 | 24.8 | top |  |
| 23 | Darkspear Pauldrons (272105) | 27.1 |  |  |  | 27.1 | 27.8 | 24.6 | 25.6 | 21.5 | 29.9 | 26.1 | top |  |
| 24 | Darkspear Mantle (272107) | 29.0 |  |  |  | 29.0 | 26.6 | 28.3 | 24.1 | 20.4 | 27.9 | 24.8 | top |  |
| 25 | Ebonsteel Spaulders (12557) | 27.5 |  |  |  | 27.5 | 27.1 | 26.7 | 23.4 | 19.9 | 28.3 | 23.6 | top, guide |  |
| 26 | Spaulders of Lost Paths (278421) | 21.1 |  |  |  | 21.1 | 28.2 | 18.5 | 20.9 | 16.6 | 23.2 | 19.0 | top |  |
| 27 | Patient Terror Pauldrons (278425) | 27.4 |  |  |  | 27.4 | 25.1 | 26.4 | 22.6 | 19.2 | 26.0 | 23.4 | top |  |
| 31 | Mantle of Desire (278968) | 26.9 |  |  |  | 26.9 | 25.1 | 26.1 | 23.6 | 22.2 | 26.4 | 23.6 | top |  |
| 37 | Savage Gladiator Shoulders (277117) | 18.1 |  |  | 1.8 | 19.9 | 25.6 | 18.4 | 18.2 | 15.3 | 19.2 | 16.7 | guide |  |
| 46 | Sentinel's Pauldrons (250577) | 20.6 |  |  |  | 20.6 | 20.1 | 20.9 | 17.5 | 16.8 | 23.8 | 19.9 | guide |  |
| 53 | Truestrike Shoulders (12927) | 13.5 |  |  |  | 13.5 | 22.6 | 11.1 | 13.3 | 10.6 | 12.2 | 11.1 | guide |  |
| 54 | Shadowcraft Spaulders (16708) | 17.9 |  |  | 1.6 | 19.6 | 22.1 | 17.9 | 18.9 | 15.8 | 22.4 | 18.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Beaststalker's Mantle (16679) | 18.6 |  |  | 1.6 | 20.1 | 20.2 | 19.7 | 18.1 | 15.2 | 21.8 | 17.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Spaulders of Containment (287022) | 19.3 |  |  |  | 19.3 | 15.8 | 18.2 | 14.6 | 10.5 | 21.4 | 15.6 | guide |  |
| 68 | Imperial Plate Shoulders (12428) | 17.6 |  |  | 3.5 | 21.1 | 20.4 | 20.9 | 18.1 | 16.2 | 20.9 | 18.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 79 | Stormshroud Shoulders (15058) | 15.9 |  |  | 2.0 | 18.1 | 16.9 | 17.9 | 16.1 | 14.3 | 19.8 | 18.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 124 | Pauldrons of Elements (16669) | 13.8 |  |  | 0.8 | 14.6 | 13.9 | 14.7 | 12.1 | 10.3 | 14.8 | 12.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Defias Enforcer's Shoulderpads (276741) | 13.5 |  |  |  | 13.5 | 12.9 | 13.3 | 11.9 | 10.4 | 13.2 | 11.9 | unvalued: set not in the sim |  |
| 173 | Wildheart Spaulders (16718) | 6.5 |  |  | 1.6 | 8.2 | 7.8 | 8.3 | 7.0 | 6.1 | 8.2 | 6.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Dreadmist Mantle (16701) | 6.5 |  |  | 0.8 | 7.2 | 6.9 | 7.6 | 6.3 | 5.2 | 7.5 | 5.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 205 | Magister's Mantle (16689) | 3.8 |  |  | 0.8 | 4.5 | 4.3 | 4.7 | 3.9 | 3.4 | 4.6 | 3.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 208 | Devout Mantle (16695) | 3.1 |  |  | 0.8 | 3.9 | 3.6 | 3.9 | 3.3 | 2.9 | 3.9 | 3.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Twilight Cultist Mantle (20406) | 1.6 |  |  |  | 1.6 | 1.5 | 1.6 | 1.2 | 1.1 | 1.5 | 1.4 | unvalued: set not in the sim |  |

## back (28 of 1115 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 17.0 |  |  |  | 17.0 | 26.1 | 13.8 | 17.6 | 13.8 | 18.5 | 15.4 | top | yes |
| 2 | Cloak of the Verdant Conclave (278446) | 18.1 |  |  |  | 18.1 | 13.4 | 16.4 | 13.1 | 9.2 | 23.8 | 16.4 | top |  |
| 3 | Cloak of the Unerring (278412) | 16.0 |  |  |  | 16.0 | 22.8 | 14.1 | 15.9 | 13.2 | 16.6 | 14.2 | top, current |  |
| 4 | Eskhandar's Pelt (18204) | 14.7 |  |  | 2.6 | 17.2 | 22.4 | 14.9 | 16.6 | 14.2 | 15.7 | 15.9 | top |  |
| 5 | Regent's Veil (278550) | 14.3 |  |  |  | 14.3 | 20.4 | 13.4 | 14.1 | 11.8 | 15.6 | 12.8 | top |  |
| 6 | Shifting Cloak (18511) | 15.3 |  |  |  | 15.3 | 16.6 | 14.8 | 14.9 | 12.5 | 20.4 | 16.6 | top, guide |  |
| 7 | Phantom Commander Cloak (278259) | 14.0 |  |  |  | 14.0 | 15.8 | 12.3 | 13.9 | 11.8 | 16.9 | 14.1 | top |  |
| 8 | Stalwart Cloak (272415) | 10.8 |  |  |  | 10.8 | 16.4 | 9.3 | 10.2 | 7.8 | 10.1 | 8.4 | top, guide |  |
| 9 | Shroud of Bygone Thrones (278514) | 13.9 |  |  |  | 13.9 | 14.8 | 13.4 | 13.2 | 11.3 | 15.9 | 12.8 | top |  |
| 10 | Howler's Furs (272414) | 9.7 |  |  |  | 9.7 | 15.9 | 8.1 | 9.7 | 7.9 | 8.9 | 8.2 | top, guide |  |
| 11 | Drape of the Black Thorn (278215) | 14.8 |  |  |  | 14.8 | 13.8 | 14.2 | 13.3 | 11.8 | 14.2 | 13.7 | top |  |
| 12 | Stoneskin Gargoyle Cape (13397) | 13.2 |  |  |  | 13.2 | 13.7 | 13.0 | 12.2 | 10.3 | 14.8 | 11.8 | top, guide |  |
| 13 | Shadow Prowler's Cloak (22269) | 12.2 |  |  |  | 12.2 | 13.2 | 11.3 | 11.9 | 9.8 | 14.6 | 11.5 | top, guide |  |
| 14 | Astral Veil (278539) | 7.6 |  |  |  | 7.6 | 14.2 | 6.0 | 7.8 | 5.8 | 6.9 | 6.0 | top |  |
| 15 | Decayer's Drape (278270) | 7.5 |  |  |  | 7.5 | 13.4 | 6.0 | 7.1 | 5.1 | 7.3 | 6.1 | top |  |
| 16 | Predator's Shroud (287044) | 11.6 |  |  |  | 11.6 | 12.1 | 11.3 | 10.9 | 9.2 | 13.2 | 10.4 | top |  |
| 17 | Cape of the Black Baron (13340) | 10.9 |  |  |  | 10.9 | 12.2 | 9.8 | 10.8 | 9.3 | 12.8 | 10.9 | top |  |
| 18 | Drape of the Black March (278917) | 12.5 |  |  |  | 12.5 | 10.9 | 11.4 | 11.1 | 9.7 | 11.3 | 12.1 | top |  |
| 19 | Deathguard's Cloak (20068) | 11.4 |  |  |  | 11.4 | 11.8 | 11.3 | 10.6 | 9.2 | 12.3 | 10.2 | top |  |
| 20 | Blisterbane Wrap (12552) | 9.8 |  |  |  | 9.8 | 10.8 | 9.0 | 10.1 | 8.5 | 12.3 | 10.0 | top |  |
| 21 | Fel Cape (279269) | 12.2 |  |  |  | 12.2 | 11.1 | 11.9 | 10.9 | 9.2 | 11.8 | 11.1 | top, guide |  |
| 22 | The Emperor's New Cape (11930) | 10.5 |  |  |  | 10.5 | 10.8 | 10.4 | 9.9 | 8.1 | 12.1 | 9.2 | top |  |
| 23 | Blackveil Cape (11626) | 9.7 |  |  |  | 9.7 | 10.8 | 8.7 | 9.6 | 8.2 | 11.6 | 9.7 | top |  |
| 24 | Redoubt Cloak (18495) | 8.7 |  |  |  | 8.7 | 8.7 | 9.4 | 8.0 | 7.7 | 11.5 | 8.9 | top, guide |  |
| 25 | Chromatic Cloak (18509) | 11.2 |  |  |  | 11.2 | 9.3 | 10.8 | 10.3 | 9.2 | 11.2 | 11.1 | top |  |
| 26 | Cloak of the Tidemistress (276737) | 8.3 |  |  |  | 8.3 | 11.1 | 7.8 | 7.7 | 6.0 | 8.2 | 6.5 | top, guide |  |
| 36 | Phantasmal Cloak (18689) | 10.2 |  |  |  | 10.2 | 10.1 | 10.4 | 8.9 | 7.8 | 10.6 | 8.7 | top |  |
| 39 | Horseman's Unyielding Shroud (284100) | 8.6 |  |  | 1.4 | 10.1 | 10.1 | 10.3 | 9.2 | 8.2 | 10.4 | 8.7 | top |  |

## chest (45 of 2475 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Resolve (278979) | 55.0 |  |  |  | 55.0 | 54.6 | 56.0 | 47.1 | 43.8 | 59.3 | 50.4 | top |  |
| 2 | Breastplate of Glory (280902) | 50.1 |  |  | 3.9 | 54.0 | 59.2 | 48.1 | 44.7 | 34.5 | 55.3 | 44.9 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Chestguard of Glory (280908) | 48.6 |  |  | 2.0 | 50.6 | 56.9 | 48.6 | 45.0 | 39.9 | 54.1 | 46.0 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 4 | Dynastic Breastplate (279486) | 46.0 |  |  |  | 46.0 | 51.4 | 42.1 | 40.1 | 34.4 | 43.1 | 40.2 | top |  |
| 5 | Warplate of Burden (278452) | 50.0 |  |  |  | 50.0 | 50.0 | 46.5 | 43.8 | 38.9 | 51.1 | 46.5 | top |  |
| 6 | Breastplate of Heroism (226862) | 42.6 |  |  | 2.4 | 45.0 | 50.9 | 42.4 | 40.3 | 34.3 | 45.8 | 39.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Chestguard of Heroism (226872) | 42.9 |  |  | 2.4 | 45.2 | 45.1 | 44.9 | 39.7 | 35.8 | 49.9 | 41.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Breastplate of the Chromatic Flight (12895) | 44.0 |  |  |  | 44.0 | 43.7 | 43.1 | 38.1 | 33.8 | 47.9 | 40.0 | top, guide |  |
| 9 | Scarletfang Vest (278935) | 35.2 |  |  |  | 35.2 | 46.5 | 27.4 | 33.0 | 24.1 | 40.1 | 32.0 | top |  |
| 10 | Convergence Plate (278500) | 44.5 |  |  |  | 44.5 | 39.5 | 42.6 | 34.7 | 27.9 | 46.3 | 36.9 | top |  |
| 11 | Ironoak Breastplate (278207) | 39.6 |  |  |  | 39.6 | 38.2 | 40.4 | 33.4 | 30.1 | 43.3 | 35.5 | top |  |
| 12 | Cuirass of the Broken Oath (278275) | 41.1 |  |  |  | 41.1 | 40.6 | 38.1 | 37.1 | 31.4 | 43.3 | 38.2 | top |  |
| 13 | Vest of the Lightless Sky (278509) | 36.7 |  |  |  | 36.7 | 42.8 | 32.6 | 34.8 | 29.8 | 37.4 | 34.5 | top |  |
| 14 | Breastplate of Bloodthirst (12757) | 33.6 |  |  |  | 33.6 | 41.8 | 30.3 | 32.8 | 27.1 | 37.3 | 30.9 | top |  |
| 15 | Tunic of the Restless (278449) | 31.8 |  |  |  | 31.8 | 41.4 | 28.1 | 31.9 | 25.9 | 35.8 | 29.4 | top |  |
| 16 | Dreambound Husk (278429) | 32.8 |  |  |  | 32.8 | 34.3 | 32.7 | 30.4 | 28.6 | 39.5 | 32.8 | top |  |
| 17 | Dawn Armor (252483) | 31.7 |  |  |  | 31.7 | 39.3 | 26.2 | 31.1 | 25.8 | 34.5 | 31.0 | top, guide |  |
| 18 | Breastplate of Valor (16730) | 35.5 |  |  | 2.3 | 37.8 | 37.3 | 37.1 | 32.7 | 28.3 | 39.0 | 32.8 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Ornate Adamantium Breastplate (15413) | 35.9 |  |  |  | 35.9 | 34.5 | 36.0 | 29.7 | 27.1 | 38.5 | 32.4 | top, guide |  |
| 20 | Savage Gladiator Chain (11726) | 36.0 |  |  | 1.8 | 37.8 | 36.9 | 35.6 | 34.0 | 29.8 | 38.5 | 35.2 | top, guide |  |
| 21 | Onyxia Scale Breastplate (15141) | 37.6 |  |  |  | 37.6 | 36.5 | 35.5 | 32.7 | 28.4 | 38.4 | 34.2 | top |  |
| 22 | Wildfang Chainmail (278544) | 31.4 |  |  |  | 31.4 | 38.2 | 28.1 | 29.1 | 23.7 | 33.4 | 27.8 | top |  |
| 23 | Furbolg Rib Protector (280084) | 28.2 |  |  |  | 28.2 | 38.0 | 24.4 | 26.9 | 21.5 | 29.4 | 24.8 | top |  |
| 24 | Kromcrush's Chestplate (18503) | 35.0 |  |  |  | 35.0 | 33.9 | 34.9 | 29.1 | 26.9 | 37.6 | 32.0 | top |  |
| 25 | Warhide Vest (278973) | 33.9 |  |  |  | 33.9 | 34.9 | 31.9 | 30.7 | 25.5 | 37.5 | 30.5 | top |  |
| 26 | Warrior's Embrace (10845) | 30.6 |  |  |  | 30.6 | 30.4 | 31.1 | 26.4 | 23.8 | 37.2 | 31.3 | top |  |
| 27 | Enchanted Thorium Breastplate (12618) | 33.5 |  |  |  | 33.5 | 32.4 | 33.9 | 28.1 | 25.6 | 36.4 | 30.2 | top, guide |  |
| 29 | Burnished Pridescales (280073) | 30.1 |  |  |  | 30.1 | 35.2 | 28.1 | 25.9 | 21.9 | 28.8 | 25.1 | guide |  |
| 34 | Silithid Queen's Husk (286590) | 33.8 |  |  |  | 33.8 | 31.4 | 32.9 | 28.1 | 24.2 | 32.4 | 29.1 | top |  |
| 40 | Beaststalker's Tunic (16674) | 28.3 |  |  | 1.6 | 29.9 | 30.8 | 28.6 | 27.2 | 23.2 | 32.8 | 27.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Lightforge Breastplate (16726) | 31.8 |  |  | 0.8 | 32.5 | 30.7 | 31.9 | 27.0 | 23.5 | 31.7 | 27.7 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Shadowcraft Tunic (16721) | 24.2 |  |  | 1.6 | 25.8 | 32.2 | 22.9 | 25.2 | 20.7 | 28.7 | 23.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Imperial Plate Chest (12422) | 26.6 |  |  | 3.5 | 30.1 | 29.1 | 29.9 | 25.5 | 22.7 | 29.9 | 25.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 80 | Defias Enforcer's Chest (287020) | 22.8 |  |  |  | 22.8 | 24.4 | 21.4 | 21.6 | 18.4 | 26.1 | 21.4 | unvalued: set not in the sim |  |
| 83 | Bloodmail Hauberk (14611) | 21.1 |  |  | 1.9 | 23.0 | 22.6 | 23.6 | 19.9 | 17.6 | 25.5 | 21.8 | set partner |  |
| 116 | Stormshroud Armor (15056) | 18.6 |  |  | 2.0 | 20.6 | 18.6 | 19.1 | 18.2 | 16.6 | 20.9 | 22.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 138 | Cadaverous Armor (14637) | 16.4 |  |  | 1.4 | 17.8 | 18.0 | 18.1 | 15.9 | 14.6 | 19.0 | 16.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 165 | Vest of Elements (16666) | 15.1 |  |  | 0.8 | 15.8 | 14.8 | 15.8 | 12.7 | 10.7 | 15.7 | 12.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Dragonscale Breastplate (8367) | 13.4 |  |  |  | 13.4 | 12.2 | 13.5 | 11.4 | 10.0 | 14.6 | 12.3 | unvalued: unmodelled use |  |
| 203 | Dreadmist Robe (16700) | 9.7 |  |  | 0.8 | 10.4 | 9.9 | 11.0 | 8.9 | 7.2 | 11.2 | 8.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 209 | Wildheart Vest (16706) | 9.2 |  |  | 1.6 | 10.8 | 10.3 | 11.1 | 9.3 | 8.0 | 11.0 | 9.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 247 | The Postmaster's Tunic (13388) | 6.8 |  |  | 0.9 | 7.7 | 7.3 | 8.0 | 6.7 | 5.6 | 8.0 | 6.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 248 | Devout Robe (16690) | 6.8 |  |  | 0.8 | 7.5 | 7.2 | 7.9 | 6.6 | 5.5 | 7.8 | 6.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 255 | Magister's Robes (16688) | 5.5 |  |  | 0.8 | 6.2 | 6.0 | 6.4 | 5.3 | 4.5 | 6.3 | 5.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 286 | Twilight Cultist Robe (20407) | 2.1 |  |  |  | 2.1 | 2.0 | 2.0 | 1.6 | 1.4 | 2.0 | 1.8 | unvalued: set not in the sim |  |

## wrist (37 of 1551 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 19.2 |  |  |  | 19.2 | 29.6 | 15.6 | 19.7 | 15.4 | 20.6 | 17.4 | top |  |
| 2 | Kindred Bands (278499) | 21.8 |  |  |  | 21.8 | 28.8 | 18.9 | 21.1 | 16.9 | 23.5 | 19.6 | top |  |
| 3 | Armplates of Dominion (278685) | 25.6 |  |  |  | 25.6 | 21.9 | 23.9 | 19.6 | 15.2 | 27.6 | 21.4 | top | yes |
| 4 | Destructive Bindings (278948) | 20.2 |  |  |  | 20.2 | 26.6 | 17.9 | 21.5 | 18.6 | 21.4 | 18.2 | top |  |
| 5 | Vambraces of Bound Spirit (278445) | 22.5 |  |  |  | 22.5 | 22.3 | 23.2 | 19.2 | 17.4 | 25.8 | 21.1 | top |  |
| 6 | Dream Prison Shackles (278507) | 20.1 |  |  |  | 20.1 | 24.8 | 18.9 | 17.8 | 15.2 | 20.8 | 17.5 | top |  |
| 7 | Bracers of Borrowed Power (280211) | 22.9 |  |  |  | 22.9 | 23.1 | 22.1 | 20.1 | 17.4 | 24.1 | 20.2 | top, current |  |
| 8 | Bearclaw Bracers (278322) | 23.9 |  |  |  | 23.9 | 22.4 | 23.1 | 20.4 | 17.9 | 23.1 | 21.2 | top |  |
| 9 | Stillwind's Bindings (278502) | 16.4 |  |  |  | 16.4 | 23.4 | 13.8 | 16.4 | 12.9 | 17.7 | 14.7 | top |  |
| 10 | Bracers of Royal Authority (278549) | 20.4 |  |  |  | 20.4 | 23.2 | 19.4 | 17.9 | 15.7 | 20.1 | 17.6 | top |  |
| 11 | Berserker Bracers (19578) | 21.9 |  |  |  | 21.9 | 22.2 | 21.3 | 19.3 | 16.9 | 23.1 | 19.5 | top |  |
| 12 | Wristguards of Heroism (226865) | 18.4 |  |  | 2.4 | 20.7 | 20.4 | 20.8 | 18.2 | 16.4 | 22.2 | 18.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 13 | Astral Bindings (278300) | 17.8 |  |  |  | 17.8 | 15.1 | 17.3 | 14.2 | 11.3 | 22.1 | 16.0 | top |  |
| 14 | Bracers of Heroism (226863) | 18.4 |  |  | 2.4 | 20.8 | 20.7 | 20.6 | 18.4 | 16.1 | 21.6 | 18.3 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Battleborn Armbraces (12936) | 16.1 |  |  |  | 16.1 | 20.8 | 13.2 | 14.3 | 11.9 | 13.8 | 14.4 | top, guide |  |
| 16 | Spike Crested Bracers (280061) | 15.6 |  |  |  | 15.6 | 20.6 | 14.0 | 14.0 | 11.5 | 14.6 | 12.8 | top, guide |  |
| 17 | Forest Stalker's Bracers (19587) | 17.6 |  |  |  | 17.6 | 19.0 | 16.4 | 16.9 | 14.4 | 20.4 | 16.7 | top |  |
| 18 | Gargantuan Wristguards (280010) | 16.0 |  |  |  | 16.0 | 20.4 | 14.6 | 14.2 | 11.8 | 15.1 | 13.2 | top, guide |  |
| 19 | Berserker Bracers (19580) | 18.9 |  |  |  | 18.9 | 19.1 | 18.3 | 16.6 | 14.6 | 19.9 | 16.9 | top |  |
| 20 | Bracers of Valor (16735) | 16.1 |  |  | 2.3 | 18.4 | 18.1 | 18.4 | 16.2 | 14.5 | 19.6 | 16.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Vigorsteel Vambraces (13951) | 17.8 |  |  |  | 17.8 | 19.4 | 17.1 | 15.8 | 12.9 | 18.6 | 15.1 | top |  |
| 22 | Slashclaw Bracers (13211) | 12.7 |  |  |  | 12.7 | 18.9 | 10.6 | 12.3 | 9.7 | 12.7 | 10.9 | top, guide |  |
| 23 | Scarlet Forgemaster's Bindings (284091) | 17.3 |  |  |  | 17.3 | 17.4 | 16.6 | 15.2 | 12.7 | 18.6 | 15.2 | top |  |
| 24 | Forest Stalker's Bracers (19589) | 15.3 |  |  |  | 15.3 | 16.6 | 14.3 | 14.8 | 12.6 | 17.9 | 14.7 | top |  |
| 25 | Beaststalker's Bindings (16681) | 14.2 |  |  | 1.6 | 15.8 | 16.6 | 14.9 | 14.9 | 12.6 | 17.9 | 14.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Black Steel Bindings (22205) | 16.9 |  |  |  | 16.9 | 17.0 | 16.4 | 14.8 | 12.8 | 17.9 | 14.8 | top, guide |  |
| 27 | Vambraces of the Sadist (13400) | 17.8 |  |  |  | 17.8 | 16.4 | 16.9 | 15.1 | 13.3 | 16.8 | 16.1 | top, guide |  |
| 29 | Fel Hardened Bracers (18754) | 16.3 |  |  |  | 16.3 | 15.9 | 16.4 | 13.8 | 12.6 | 17.4 | 14.6 | top |  |
| 33 | Lightforge Bracers (16722) | 15.3 |  |  | 0.8 | 16.1 | 16.0 | 15.7 | 14.0 | 12.2 | 16.7 | 14.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Deepwell Armguards (278657) | 15.5 |  |  |  | 15.5 | 13.5 | 15.7 | 14.2 | 12.8 | 15.6 | 12.8 | top |  |
| 42 | Shadowcraft Bracers (16710) | 11.8 |  |  | 1.6 | 13.3 | 14.3 | 12.5 | 12.9 | 10.9 | 15.5 | 12.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Imperial Plate Bracers (12425) | 11.4 |  |  | 3.5 | 14.9 | 14.6 | 14.9 | 13.1 | 11.8 | 14.9 | 13.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 125 | Bindings of Elements (16671) | 7.2 |  |  | 0.8 | 8.0 | 9.4 | 7.5 | 7.0 | 5.8 | 7.7 | 6.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Dreadmist Bracers (16703) | 4.3 |  |  | 0.8 | 5.0 | 4.8 | 5.3 | 4.5 | 3.8 | 5.3 | 4.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Wildheart Bracers (16714) | 3.4 |  |  | 1.6 | 5.0 | 5.0 | 4.9 | 4.5 | 4.2 | 5.0 | 4.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Magister's Bindings (16683) | 3.4 |  |  | 0.8 | 4.0 | 3.9 | 4.2 | 3.4 | 2.9 | 4.4 | 3.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Devout Bracers (16697) | 3.3 |  |  | 0.8 | 4.0 | 3.9 | 4.2 | 3.6 | 3.0 | 4.2 | 3.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (44 of 1917 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gauntlets of Glory (280899) | 37.0 |  |  | 3.9 | 40.9 | 37.6 | 38.2 | 34.1 | 27.4 | 45.1 | 35.9 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Gauntlets of Glory (273945) | 32.4 |  |  | 3.9 | 36.2 | 33.2 | 33.9 | 30.2 | 24.3 | 40.0 | 31.8 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 3 | Handguards of Glory (280905) | 33.1 |  |  | 2.0 | 35.1 | 35.1 | 35.0 | 31.1 | 28.6 | 39.8 | 33.2 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 4 | Talons of the Iron Raven (279503) | 30.9 |  |  |  | 30.9 | 25.8 | 27.9 | 24.2 | 18.1 | 38.7 | 28.1 | top |  |
| 5 | Great-Horn Gauntlets (278537) | 33.3 |  |  |  | 33.3 | 38.5 | 30.4 | 29.4 | 25.3 | 31.4 | 29.2 | top |  |
| 6 | Handguards of Glory (273949) | 28.4 |  |  | 2.0 | 30.4 | 30.4 | 30.4 | 26.9 | 24.8 | 34.2 | 28.7 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 7 | Huntmaster's Gauntlets (278277) | 31.1 |  |  |  | 31.1 | 27.1 | 29.5 | 24.1 | 18.9 | 33.0 | 25.8 | top |  |
| 8 | Suffocating Gauntlets (278418) | 27.1 |  |  |  | 27.1 | 27.3 | 28.8 | 23.8 | 20.8 | 33.0 | 26.6 | top |  |
| 9 | Raider Gauntlets (272095) | 30.9 |  |  |  | 30.9 | 31.2 | 29.9 | 27.1 | 23.8 | 32.4 | 27.4 | top |  |
| 10 | Handguards of Heroism (226870) | 25.4 |  |  | 2.4 | 27.7 | 27.3 | 28.6 | 24.2 | 22.1 | 32.0 | 27.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Heavy Thorium Gauntlets (279264) | 27.6 |  |  |  | 27.6 | 27.4 | 27.9 | 23.8 | 22.9 | 31.6 | 26.8 | top, guide |  |
| 12 | Mooncrusher Handguards (278924) | 25.8 |  |  |  | 25.8 | 22.4 | 25.1 | 20.7 | 17.0 | 31.1 | 23.3 | top |  |
| 13 | Gloves of Stolen Divinity (280209) | 27.8 |  |  |  | 27.8 | 28.4 | 25.6 | 26.1 | 22.6 | 30.2 | 26.8 | top |  |
| 14 | Chillhowl's Dominion (279493) | 27.6 |  |  |  | 27.6 | 27.1 | 27.4 | 23.3 | 21.6 | 29.4 | 25.2 | top |  |
| 15 | Raider Gloves (272099) | 24.9 |  |  |  | 24.9 | 26.8 | 23.4 | 23.9 | 20.1 | 29.0 | 23.4 | top |  |
| 16 | Gloves of Bitter Service (278464) | 24.4 |  |  |  | 24.4 | 28.9 | 22.1 | 21.4 | 18.1 | 28.8 | 22.9 | top |  |
| 17 | Godhunter Grips (278390) | 24.4 |  |  |  | 24.4 | 28.9 | 22.5 | 23.4 | 19.9 | 27.1 | 22.4 | top |  |
| 18 | Voone's Vice Grips (13963) | 19.5 |  |  |  | 19.5 | 28.8 | 16.5 | 18.9 | 14.7 | 19.4 | 16.5 | top, guide |  |
| 19 | Gauntlets of Heroism (226861) | 26.2 |  |  | 2.4 | 28.6 | 27.1 | 27.6 | 24.6 | 22.1 | 27.6 | 25.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 20 | Longwatch Handguards (278205) | 26.2 |  |  |  | 26.2 | 26.8 | 23.1 | 24.3 | 20.7 | 28.4 | 25.6 | top |  |
| 21 | Stronghold Gauntlets (12639) | 27.1 |  |  |  | 27.1 | 25.6 | 26.8 | 22.8 | 19.7 | 28.1 | 25.1 | top, guide |  |
| 22 | Raider Gauntlets (272096) | 26.4 |  |  |  | 26.4 | 26.7 | 25.5 | 23.2 | 20.4 | 27.7 | 23.5 | top |  |
| 23 | Legionmaster's Handgrips (278988) | 21.4 |  |  |  | 21.4 | 26.9 | 18.4 | 18.9 | 15.3 | 19.6 | 18.6 | top |  |
| 24 | Felclaw Gauntlets (278655) | 23.9 |  |  |  | 23.9 | 24.8 | 22.6 | 21.9 | 18.1 | 26.9 | 21.6 | top |  |
| 26 | Gauntlets of Valor (16737) | 21.8 |  |  | 2.3 | 24.1 | 23.9 | 23.8 | 20.9 | 19.4 | 25.6 | 22.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Boneclenched Gauntlets (14525) | 23.2 |  |  |  | 23.2 | 22.8 | 23.4 | 19.8 | 18.4 | 25.6 | 21.5 | top |  |
| 29 | Venomclasp Gauntlets (278938) | 25.4 |  |  |  | 25.4 | 23.2 | 24.6 | 21.0 | 17.9 | 24.1 | 21.9 | top |  |
| 31 | Octofinger Gauntlets (280086) | 20.7 |  |  |  | 20.7 | 24.9 | 19.9 | 18.2 | 14.9 | 22.4 | 18.9 | guide |  |
| 34 | Reiver Claws (13162) | 24.7 |  |  |  | 24.7 | 23.1 | 23.9 | 20.9 | 18.3 | 23.8 | 21.9 | top, guide |  |
| 64 | Imperial Plate Gauntlets (250589) | 16.8 |  |  | 3.5 | 20.2 | 19.7 | 20.2 | 17.5 | 15.7 | 20.2 | 17.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 65 | Bloodmail Gauntlets (14615) | 18.2 |  |  | 1.9 | 20.1 | 18.9 | 19.4 | 17.6 | 15.8 | 19.4 | 18.6 | set partner |  |
| 72 | Beaststalker's Gloves (16676) | 16.4 |  |  | 1.6 | 18.0 | 18.5 | 17.1 | 16.4 | 13.9 | 19.8 | 16.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Savage Gladiator Grips (11730) | 16.4 |  |  | 1.8 | 18.2 | 18.4 | 17.8 | 16.4 | 14.2 | 19.6 | 16.2 | set partner |  |
| 77 | Shadowcraft Gloves (16712) | 15.7 |  |  | 1.6 | 17.3 | 18.3 | 16.6 | 16.4 | 14.2 | 19.5 | 16.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Lightforge Gauntlets (16724) | 17.7 |  |  | 0.8 | 18.4 | 17.9 | 18.2 | 15.3 | 13.7 | 18.2 | 15.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Stormshroud Gloves (21278) | 11.2 |  |  | 2.0 | 13.2 | 18.2 | 10.5 | 12.7 | 10.8 | 11.2 | 12.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 123 | Gauntlets of Elements (16672) | 9.8 |  |  | 0.8 | 10.4 | 15.5 | 8.8 | 9.6 | 7.7 | 9.3 | 8.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Dreadmist Wraps (16705) | 8.3 |  |  | 0.8 | 9.1 | 14.9 | 7.8 | 9.1 | 7.0 | 8.6 | 7.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Cadaverous Gloves (14640) | 11.8 |  |  | 1.4 | 13.2 | 13.2 | 13.2 | 11.8 | 10.8 | 13.2 | 11.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 188 | Gloves of Holy Might (867) | 9.1 |  |  |  | 9.1 | 8.1 | 8.1 | 7.8 | 7.2 | 8.0 | 8.9 | guide |  |
| 222 | Magister's Gloves (16684) | 4.1 |  |  | 0.8 | 4.8 | 4.7 | 5.0 | 4.3 | 3.6 | 5.0 | 4.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 223 | Devout Gloves (16692) | 4.1 |  |  | 0.8 | 4.8 | 4.7 | 5.0 | 4.3 | 3.6 | 5.0 | 4.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 227 | Wildheart Gloves (16717) | 3.0 |  |  | 1.6 | 4.5 | 4.3 | 4.4 | 3.9 | 3.5 | 4.3 | 4.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Edgemaster's Handguards (14551) | 10.6 |  | -7.7 |  | 3.0 | -0.5 | 1.4 | -1.0 | -4.0 | 4.4 | 0.6 | guide |  |

## waist (42 of 1789 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Fallen World Girdle (278926) | 33.7 |  |  |  | 33.7 | 33.4 | 34.7 | 29.0 | 27.1 | 37.5 | 31.4 | top | yes |
| 2 | Cord of Ancient Burden (278497) | 27.6 |  |  |  | 27.6 | 29.6 | 26.5 | 26.5 | 24.3 | 35.5 | 28.8 | top |  |
| 3 | Lover's Guile (278965) | 25.4 |  |  |  | 25.4 | 34.2 | 22.3 | 25.2 | 20.6 | 27.8 | 23.1 | top |  |
| 4 | Valiant's Waistguard (272403) | 30.2 |  |  |  | 30.2 | 31.4 | 28.4 | 27.5 | 23.5 | 33.3 | 27.8 | top, guide |  |
| 5 | Belt of Fallen Kingdoms (278513) | 28.2 |  |  |  | 28.2 | 28.1 | 29.1 | 24.2 | 22.4 | 32.9 | 27.1 | top |  |
| 6 | Shattering Star Girdle (278303) | 30.9 |  |  |  | 30.9 | 32.2 | 29.4 | 26.9 | 23.1 | 29.8 | 26.9 | top, current |  |
| 7 | Darklash Girdle (278951) | 28.6 |  |  |  | 28.6 | 28.7 | 26.4 | 26.2 | 22.1 | 30.8 | 26.9 | top |  |
| 8 | Waistguard of Heroism (226866) | 25.1 |  |  | 2.4 | 27.5 | 27.4 | 27.5 | 24.3 | 22.4 | 30.6 | 25.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Moonsplitter Cord (278308) | 23.1 |  |  |  | 23.1 | 29.9 | 18.7 | 22.9 | 18.9 | 24.3 | 22.6 | top |  |
| 10 | Girdle of the Drowned (278424) | 23.3 |  |  |  | 23.3 | 28.8 | 21.5 | 20.6 | 17.3 | 22.4 | 19.4 | top |  |
| 11 | Rootbound Girdle (278240) | 23.2 |  |  |  | 23.2 | 28.5 | 22.0 | 20.6 | 17.6 | 24.3 | 20.4 | top |  |
| 12 | Brigam Girdle (13142) | 22.8 |  |  |  | 22.8 | 28.2 | 21.2 | 20.4 | 16.9 | 22.0 | 18.9 | top, guide |  |
| 13 | Belt of Valor (16736) | 23.0 |  |  | 2.3 | 25.3 | 25.5 | 25.0 | 22.6 | 20.9 | 28.2 | 24.1 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Belt of Heroism (226864) | 24.4 |  |  | 2.4 | 26.8 | 26.9 | 26.1 | 23.8 | 20.8 | 28.1 | 23.9 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Warbelt of the Wildlord (279497) | 22.8 |  |  |  | 22.8 | 27.6 | 21.6 | 20.6 | 17.8 | 22.6 | 19.4 | top |  |
| 16 | Frost Giant Belt (279517) | 27.5 |  |  |  | 27.5 | 26.1 | 26.4 | 23.4 | 21.0 | 26.6 | 24.8 | top |  |
| 17 | Handcrafted Mastersmith Girdle (13502) | 25.9 |  |  |  | 25.9 | 25.7 | 24.9 | 22.1 | 19.1 | 26.7 | 22.6 | top, guide |  |
| 18 | Defiler's Plate Girdle (20204) | 23.9 |  |  | 2.8 | 26.6 | 25.2 | 25.6 | 23.1 | 20.9 | 25.6 | 24.2 | top |  |
| 19 | Belt of Endless Marches (278256) | 22.9 |  |  |  | 22.9 | 24.4 | 20.9 | 21.4 | 17.9 | 26.3 | 21.4 | top |  |
| 20 | Marksman's Girdle (22232) | 18.6 |  |  |  | 18.6 | 25.9 | 15.2 | 18.4 | 14.8 | 20.1 | 17.4 | top |  |
| 21 | Waistguard of Hidden Splendor (278916) | 25.9 |  |  |  | 25.9 | 23.0 | 23.8 | 21.5 | 18.9 | 23.4 | 23.8 | top |  |
| 22 | Blackmaw Chain Belt (280067) | 21.0 |  |  |  | 21.0 | 21.9 | 20.4 | 19.4 | 16.3 | 25.8 | 21.1 | top |  |
| 23 | Worldbreaker Belt (278989) | 25.8 |  |  |  | 25.8 | 24.9 | 24.9 | 21.8 | 19.6 | 25.1 | 22.9 | top |  |
| 24 | Sentinel's Waistguard (250572) | 20.9 |  |  |  | 20.9 | 20.6 | 21.2 | 18.1 | 17.4 | 24.2 | 20.3 | top, guide |  |
| 25 | Waistguard of the Inexorable (278944) | 23.8 |  |  |  | 23.8 | 23.1 | 23.8 | 19.9 | 17.4 | 23.8 | 20.1 | top |  |
| 26 | Primeval Beast Girdle (278393) | 21.2 |  |  |  | 21.2 | 20.4 | 21.6 | 17.7 | 16.2 | 23.7 | 19.4 | top |  |
| 27 | Officer's Waistguard (250571) | 22.2 |  |  |  | 22.2 | 22.5 | 21.6 | 19.6 | 16.9 | 23.6 | 19.7 | top, guide |  |
| 30 | Bloodmail Belt (14614) | 18.6 |  |  | 1.9 | 20.6 | 21.2 | 19.8 | 18.9 | 16.5 | 22.4 | 18.8 | set partner |  |
| 31 | Omokk's Girth Restrainer (13959) | 22.3 |  |  |  | 22.3 | 20.9 | 21.2 | 18.9 | 16.8 | 21.2 | 20.1 | guide |  |
| 40 | Defiler's Chain Girdle (20150) | 18.6 |  |  | 2.8 | 21.3 | 20.1 | 20.4 | 18.8 | 17.1 | 20.2 | 19.6 | set partner |  |
| 50 | Lightforge Belt (16723) | 16.6 |  |  | 0.8 | 17.4 | 19.8 | 16.4 | 15.0 | 12.8 | 16.7 | 14.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Shadowcraft Belt (16713) | 15.3 |  |  | 1.6 | 17.0 | 17.9 | 16.2 | 16.1 | 14.0 | 19.2 | 15.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Defiler's Leather Girdle (20190) | 16.2 |  |  | 2.8 | 18.9 | 17.9 | 18.0 | 16.9 | 15.4 | 17.9 | 17.8 | set partner |  |
| 70 | Imperial Plate Belt (12424) | 14.9 |  |  | 3.5 | 18.4 | 18.0 | 18.4 | 16.1 | 14.4 | 18.4 | 16.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 83 | Beaststalker's Belt (16680) | 14.6 |  |  | 1.6 | 16.2 | 16.7 | 15.4 | 14.8 | 12.9 | 17.5 | 14.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Girdle of Extracted Answers (276742) | 17.1 |  |  |  | 17.1 | 16.6 | 17.2 | 14.4 | 12.5 | 17.2 | 14.3 | guide |  |
| 105 | Cadaverous Belt (14636) | 12.7 |  |  | 1.4 | 14.1 | 14.2 | 14.6 | 12.8 | 11.6 | 15.6 | 13.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 157 | Cord of Elements (16673) | 10.2 |  |  | 0.8 | 11.0 | 10.7 | 10.9 | 9.2 | 8.1 | 11.2 | 9.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Wildheart Belt (16716) | 5.6 |  |  | 1.6 | 7.2 | 6.9 | 7.4 | 6.3 | 5.5 | 7.3 | 6.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Dreadmist Belt (16702) | 4.8 |  |  | 0.8 | 5.5 | 5.3 | 5.8 | 4.8 | 4.0 | 5.9 | 4.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 211 | Magister's Belt (16685) | 3.5 |  |  | 0.8 | 4.2 | 4.0 | 4.3 | 3.6 | 3.0 | 4.4 | 3.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 217 | Devout Belt (16696) | 2.6 |  |  | 0.8 | 3.4 | 3.2 | 3.5 | 3.0 | 2.5 | 3.4 | 2.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (45 of 2136 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Legplates of Glory (280901) | 47.6 |  |  | 3.9 | 51.5 | 58.5 | 48.4 | 46.8 | 40.1 | 53.1 | 45.5 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Mortal King Legguards (278486) | 53.5 |  |  |  | 53.5 | 48.6 | 49.5 | 44.0 | 35.7 | 56.8 | 47.1 | top |  |
| 3 | Talusguard Legplates (278920) | 48.0 |  |  |  | 48.0 | 48.5 | 49.4 | 41.8 | 39.0 | 53.8 | 45.8 | top |  |
| 4 | Legguards of Glory (280907) | 42.2 |  |  | 2.0 | 44.2 | 44.0 | 44.9 | 38.1 | 35.6 | 50.6 | 42.8 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 5 | Legplates of Glory (273944) | 40.5 |  |  | 3.9 | 44.4 | 50.1 | 41.7 | 40.4 | 34.7 | 45.9 | 39.4 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 6 | Outrider's Chain Leggings (22673) | 40.6 |  |  |  | 40.6 | 47.5 | 35.6 | 38.5 | 31.8 | 43.4 | 37.9 | top |  |
| 7 | Outrider's Plate Legguards (22651) | 43.0 |  |  |  | 43.0 | 47.1 | 40.4 | 37.6 | 32.3 | 41.3 | 37.2 | top |  |
| 8 | Legguards of Heroism (226868) | 41.2 |  |  | 2.4 | 43.5 | 43.1 | 44.2 | 37.6 | 35.0 | 46.6 | 39.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Titanic Leggings (22385) | 35.8 |  |  |  | 35.8 | 46.5 | 30.6 | 32.1 | 27.6 | 32.3 | 31.7 | top, guide |  |
| 10 | Legplates of Predatory Instinct (278411) | 37.2 |  |  |  | 37.2 | 45.3 | 34.5 | 32.7 | 27.5 | 35.7 | 31.1 | top |  |
| 11 | Azerothium Legplates (279265) | 42.6 |  |  |  | 42.6 | 43.0 | 41.5 | 37.5 | 32.2 | 45.1 | 37.5 | top, guide |  |
| 12 | Legplates of Valor (16732) | 40.1 |  |  | 2.3 | 42.5 | 43.0 | 41.8 | 37.4 | 33.6 | 44.4 | 38.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Dusksong Dungarees (278294) | 37.4 |  |  |  | 37.4 | 34.4 | 34.0 | 33.5 | 26.2 | 43.5 | 34.9 | top |  |
| 14 | Legguards of Glory (273948) | 35.6 |  |  | 2.0 | 37.6 | 37.5 | 38.2 | 32.5 | 30.4 | 43.2 | 36.5 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 15 | Greatbear Legguards (278958) | 34.5 |  |  |  | 34.5 | 32.6 | 33.3 | 29.9 | 25.2 | 42.6 | 32.5 | top |  |
| 16 | Cloudkeeper Legplates (14554) | 39.4 |  |  |  | 39.4 | 39.9 | 37.9 | 34.7 | 29.8 | 41.9 | 35.0 | top |  |
| 17 | Prestor's Stride (278553) | 33.0 |  |  |  | 33.0 | 39.6 | 29.6 | 30.7 | 24.9 | 35.4 | 29.4 | top |  |
| 18 | Legplates of Heroism (226859) | 35.2 |  |  | 2.4 | 37.6 | 37.8 | 36.5 | 32.9 | 29.1 | 39.0 | 33.5 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 19 | Nightsaber Leggings (279488) | 31.2 |  |  |  | 31.2 | 38.8 | 28.4 | 30.4 | 24.4 | 34.9 | 27.9 | top |  |
| 20 | Outrider's Leather Pants (22740) | 34.9 |  |  |  | 34.9 | 35.4 | 32.8 | 32.5 | 27.1 | 38.3 | 32.5 | top |  |
| 21 | Legguards of the Chromatic Defier (12903) | 33.2 |  |  |  | 33.2 | 34.7 | 31.1 | 30.9 | 26.2 | 38.0 | 31.2 | top |  |
| 22 | Warmaster Legguards (12935) | 32.1 |  |  |  | 32.1 | 31.7 | 33.1 | 27.2 | 23.9 | 37.6 | 32.0 | top |  |
| 23 | Legguards of the Last Stand (278267) | 32.6 |  |  |  | 32.6 | 31.6 | 33.9 | 27.6 | 24.2 | 37.5 | 30.2 | top |  |
| 24 | Legplates of Vigilance (22328) | 31.2 |  |  |  | 31.2 | 36.4 | 30.1 | 27.4 | 24.9 | 35.0 | 29.4 | top, guide |  |
| 25 | Leggings of the White Summit (278319) | 29.3 |  |  |  | 29.3 | 36.2 | 26.9 | 27.4 | 23.1 | 28.3 | 25.7 | top |  |
| 26 | Undertow Legplates (278932) | 35.0 |  |  |  | 35.0 | 32.8 | 32.7 | 29.1 | 26.4 | 32.6 | 31.9 | top |  |
| 30 | Legplates of Reinforced Crystal (280024) | 34.0 |  |  |  | 34.0 | 32.0 | 33.1 | 28.6 | 25.1 | 33.0 | 29.6 | top, guide |  |
| 34 | Handcrafted Mastersmith Leggings (13498) | 31.2 |  |  |  | 31.2 | 27.6 | 29.6 | 24.3 | 19.4 | 32.9 | 26.1 | guide |  |
| 39 | Lightforge Legplates (16728) | 30.2 |  |  | 0.8 | 31.0 | 30.9 | 30.1 | 26.7 | 23.4 | 31.9 | 27.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Savage Gladiator Leggings (11728) | 26.9 |  |  | 1.8 | 28.6 | 29.5 | 27.6 | 26.2 | 22.6 | 31.4 | 25.9 | set partner |  |
| 47 | Beaststalker's Pants (16678) | 25.4 |  |  | 1.6 | 27.0 | 28.4 | 24.9 | 25.0 | 21.4 | 30.1 | 25.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Imperial Plate Leggings (12429) | 25.2 |  |  | 3.5 | 28.6 | 27.8 | 28.6 | 24.4 | 21.8 | 28.6 | 24.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 56 | Bloodmail Legguards (14612) | 24.2 |  |  | 1.9 | 26.2 | 26.6 | 25.5 | 23.6 | 20.6 | 28.1 | 23.5 | set partner |  |
| 66 | Blademaster Leggings (12963) | 20.9 |  |  |  | 20.9 | 26.5 | 19.1 | 19.6 | 17.1 | 23.8 | 23.4 | guide |  |
| 67 | Shadowcraft Pants (16709) | 21.2 |  |  | 1.6 | 22.9 | 24.3 | 21.4 | 21.9 | 18.3 | 26.4 | 21.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Krol'dok Warplate Legplates (287013) | 23.4 |  |  |  | 23.4 | 22.7 | 23.8 | 19.8 | 18.2 | 26.0 | 21.5 | unvalued: set not in the sim |  |
| 88 | Defias Enforcer's Legguards (276746) | 16.7 |  |  |  | 16.7 | 23.4 | 13.2 | 16.3 | 13.2 | 17.9 | 15.7 | unvalued: set not in the sim |  |
| 103 | Stormshroud Pants (15057) | 17.9 |  |  | 2.0 | 19.9 | 17.9 | 18.5 | 17.7 | 16.1 | 20.3 | 21.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 114 | Cadaverous Leggings (14638) | 17.6 |  |  | 1.4 | 18.9 | 19.0 | 19.5 | 17.0 | 15.2 | 20.5 | 17.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 178 | Magister's Leggings (16687) | 8.4 |  |  | 0.8 | 9.2 | 14.4 | 8.0 | 9.0 | 7.0 | 8.7 | 7.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Wildheart Kilt (16719) | 12.2 |  |  | 1.6 | 13.8 | 13.7 | 14.1 | 12.2 | 10.8 | 14.2 | 11.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Kilt of Elements (16668) | 11.5 |  |  | 0.8 | 12.2 | 11.4 | 12.1 | 9.7 | 8.2 | 12.1 | 10.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 214 | Dreadmist Leggings (16699) | 7.1 |  |  | 0.8 | 7.8 | 7.5 | 8.3 | 7.0 | 5.8 | 8.2 | 6.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | The Postmaster's Trousers (13389) | 6.1 |  |  | 0.9 | 7.0 | 6.7 | 7.3 | 6.2 | 5.2 | 7.3 | 5.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 226 | Devout Skirt (16694) | 6.1 |  |  | 0.8 | 6.8 | 6.5 | 7.2 | 6.0 | 5.0 | 7.2 | 5.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (44 of 1791 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sabatons of Glory (280906) | 34.7 |  |  | 2.0 | 36.7 | 33.6 | 36.0 | 30.2 | 26.3 | 41.8 | 33.5 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 2 | Greaves of Glory (280900) | 33.2 |  |  | 3.9 | 37.1 | 35.6 | 36.1 | 32.2 | 28.9 | 36.4 | 33.5 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Monolith Sabatons (278439) | 31.2 |  |  |  | 31.2 | 36.6 | 29.9 | 28.2 | 25.8 | 34.0 | 29.4 | top |  |
| 4 | Sabatons of Glory (273951) | 29.9 |  |  | 2.0 | 31.9 | 29.2 | 31.2 | 26.2 | 22.8 | 36.0 | 28.9 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 5 | Battleboots of Heroism (226857) | 27.9 |  |  | 2.4 | 30.2 | 35.6 | 28.6 | 27.0 | 23.1 | 29.5 | 25.7 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Earthshaker Sabatons (278961) | 32.2 |  |  |  | 32.2 | 27.6 | 30.4 | 24.8 | 18.9 | 34.9 | 26.6 | top |  |
| 7 | Boots of Emerald Lightning (278444) | 26.4 |  |  |  | 26.4 | 34.7 | 22.9 | 25.2 | 20.4 | 28.1 | 23.6 | top |  |
| 8 | Sabatons of Heroism (226871) | 28.0 |  |  | 2.4 | 30.3 | 33.7 | 29.5 | 26.8 | 23.2 | 30.9 | 26.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Rootbreaker Boots (278214) | 31.0 |  |  |  | 31.0 | 31.4 | 29.8 | 27.3 | 23.6 | 33.0 | 27.7 | top |  |
| 10 | Greaves of Glory (273947) | 29.0 |  |  | 3.9 | 32.9 | 31.4 | 31.8 | 28.6 | 25.9 | 32.1 | 29.9 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 11 | Pulsewalker Boots (278919) | 29.4 |  |  |  | 29.4 | 29.6 | 26.9 | 26.9 | 22.8 | 31.6 | 27.8 | top |  |
| 12 | Stillwater Striders (278930) | 27.7 |  |  |  | 27.7 | 28.2 | 25.4 | 26.1 | 21.9 | 30.6 | 26.5 | top |  |
| 13 | Defiler's Plate Greaves (20208) | 26.5 |  |  | 2.8 | 29.2 | 29.4 | 28.2 | 25.8 | 22.6 | 30.6 | 26.1 | top |  |
| 14 | Ashleaf Treads (278409) | 23.0 |  |  |  | 23.0 | 30.4 | 21.9 | 21.9 | 19.4 | 25.6 | 21.2 | top |  |
| 15 | Foreststalker Treads (278480) | 26.2 |  |  |  | 26.2 | 26.4 | 24.4 | 24.5 | 20.6 | 28.6 | 24.7 | top |  |
| 16 | Boots of Valor (16734) | 24.2 |  |  | 2.3 | 26.5 | 26.1 | 26.4 | 23.1 | 20.3 | 27.9 | 23.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Direclaw Greaves (278459) | 27.7 |  |  |  | 27.7 | 26.2 | 26.1 | 23.1 | 21.0 | 26.1 | 25.1 | top |  |
| 18 | Ribsteel Footguards (13259) | 26.3 |  |  |  | 26.3 | 26.2 | 25.7 | 22.9 | 19.4 | 27.6 | 22.8 | top, guide |  |
| 19 | Bloodmail Boots (14616) | 19.2 |  |  | 1.9 | 21.2 | 27.6 | 18.9 | 20.0 | 16.8 | 21.4 | 18.7 | top |  |
| 20 | Boots of Hidden Tracks (278503) | 23.1 |  |  |  | 23.1 | 25.0 | 21.3 | 22.2 | 18.4 | 27.4 | 21.9 | top |  |
| 21 | Grimy Metal Boots (18521) | 25.4 |  |  |  | 25.4 | 24.8 | 25.4 | 21.1 | 18.8 | 27.3 | 23.9 | top, guide |  |
| 22 | Drudge Boots (21532) | 23.5 |  |  |  | 23.5 | 24.9 | 22.6 | 22.2 | 18.9 | 27.1 | 21.8 | top |  |
| 23 | Grovewalker Treads (278211) | 19.1 |  |  |  | 19.1 | 26.7 | 15.8 | 19.1 | 15.7 | 20.8 | 18.1 | top |  |
| 24 | Windreaver Greaves (13967) | 19.4 |  |  |  | 19.4 | 26.6 | 15.9 | 18.8 | 15.2 | 20.7 | 17.9 | top, guide |  |
| 25 | Defiler's Lamellar Greaves (20181) | 25.1 |  |  |  | 25.1 | 25.4 | 24.0 | 21.9 | 18.9 | 26.4 | 22.4 | top |  |
| 27 | Sapphiron's Scale Boots (13070) | 24.7 |  |  |  | 24.7 | 24.7 | 24.0 | 21.4 | 18.5 | 25.8 | 21.6 | top, guide |  |
| 30 | Depleted Thorium Sabatons (279263) | 25.1 |  |  |  | 25.1 | 24.1 | 25.1 | 20.9 | 18.0 | 25.1 | 20.9 | top |  |
| 32 | Savage Gladiator Greaves (11731) | 20.8 |  |  | 1.8 | 22.6 | 23.3 | 21.6 | 20.8 | 17.9 | 24.8 | 20.6 | set partner |  |
| 33 | Defiler's Chain Greaves (20154) | 19.9 |  |  | 2.8 | 22.6 | 23.1 | 21.9 | 20.7 | 17.6 | 24.8 | 20.4 | set partner |  |
| 35 | Beaststalker's Boots (16675) | 20.1 |  |  | 1.6 | 21.8 | 22.8 | 20.3 | 20.2 | 17.1 | 24.4 | 20.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Furbolg Berserker's Boots (287033) | 21.6 |  |  |  | 21.6 | 18.1 | 19.8 | 16.0 | 12.3 | 22.9 | 18.1 | guide |  |
| 47 | Defiler's Leather Boots (20186) | 18.1 |  |  | 2.8 | 20.9 | 21.4 | 20.4 | 19.3 | 16.6 | 22.7 | 18.9 | set partner |  |
| 48 | Shadowcraft Boots (16711) | 17.4 |  |  | 1.6 | 19.0 | 22.1 | 17.2 | 18.6 | 15.4 | 21.6 | 17.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Imperial Plate Boots (12426) | 18.4 |  |  | 3.5 | 21.9 | 21.2 | 21.8 | 18.8 | 16.8 | 21.8 | 18.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 53 | Lightforge Boots (16725) | 20.9 |  |  | 0.8 | 21.6 | 20.8 | 21.7 | 18.1 | 15.7 | 21.6 | 18.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Cadaverous Walkers (14641) | 13.8 |  |  | 1.4 | 15.2 | 14.8 | 15.7 | 13.4 | 11.7 | 15.6 | 12.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 163 | Boots of Elements (16670) | 11.2 |  |  | 0.8 | 11.9 | 12.1 | 10.9 | 10.4 | 8.9 | 12.6 | 10.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Defias Enforcer's Prowlers (287021) | 11.4 |  |  |  | 11.4 | 11.3 | 11.8 | 10.1 | 8.8 | 11.8 | 9.6 | unvalued: set not in the sim |  |
| 203 | Dreadmist Sandals (16704) | 7.2 |  |  | 0.8 | 8.0 | 7.7 | 8.6 | 7.2 | 5.9 | 8.5 | 6.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 204 | Wildheart Boots (16715) | 6.5 |  |  | 1.6 | 8.2 | 7.8 | 8.4 | 7.1 | 6.2 | 8.3 | 6.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 212 | The Postmaster's Treads (13391) | 6.3 |  |  | 0.9 | 7.2 | 7.0 | 7.7 | 6.5 | 5.3 | 7.7 | 5.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 225 | Devout Sandals (16691) | 4.6 |  |  | 0.8 | 5.3 | 5.1 | 5.6 | 4.7 | 4.0 | 5.5 | 4.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 230 | Stormcloth Boots (10039) | 4.6 |  |  |  | 4.6 | 4.4 | 4.9 | 4.0 | 3.2 | 4.8 | 3.6 | unvalued: set not in the sim |  |
| 231 | Magister's Boots (16682) | 4.0 |  |  | 0.8 | 4.7 | 4.5 | 4.8 | 4.1 | 3.5 | 4.8 | 3.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (42 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 15.5 |  |  |  | 15.5 | 26.8 | 11.7 | 16.6 | 13.6 | 16.2 | 14.7 | top | yes |
| 2 | Gloomrunner's Ring (278426) | 14.6 |  |  |  | 14.6 | 24.6 | 11.6 | 15.6 | 11.8 | 15.5 | 12.9 | top, current |  |
| 3 | Basaltus' Seal (278269) | 20.0 |  |  |  | 20.0 | 20.8 | 21.2 | 18.4 | 17.9 | 23.6 | 19.8 | top, current | yes |
| 4 | The Uncertain Circle (278945) | 18.4 |  |  |  | 18.4 | 17.1 | 16.2 | 16.1 | 11.3 | 23.2 | 16.6 | top |  |
| 5 | Warden's Signet of Vigilance (275984) | 14.1 |  |  |  | 14.1 | 11.1 | 13.8 | 10.9 | 8.2 | 19.4 | 13.1 | top, guide |  |
| 6 | Cutthroat's Signet (272408) | 12.2 |  |  |  | 12.2 | 19.3 | 9.8 | 12.9 | 10.0 | 13.4 | 11.2 | top, guide |  |
| 7 | Ring of Last Light (278311) | 14.2 |  |  |  | 14.2 | 18.4 | 12.3 | 13.8 | 11.8 | 13.2 | 13.2 | top |  |
| 8 | Don Julio's Band (19325) | 13.0 |  |  |  | 13.0 | 18.2 | 10.8 | 12.8 | 10.6 | 11.6 | 11.9 | top, guide |  |
| 9 | Watcher's Signet of Vigilance (275980) | 13.1 |  |  |  | 13.1 | 10.1 | 12.7 | 10.1 | 7.5 | 18.2 | 12.3 | top |  |
| 10 | Ring of Root and Star (278506) | 13.8 |  |  |  | 13.8 | 10.6 | 13.1 | 10.4 | 7.3 | 17.9 | 12.1 | top |  |
| 11 | Warden's Signet of Ferocity (275981) | 11.6 |  |  |  | 11.6 | 17.8 | 10.2 | 11.6 | 9.4 | 11.2 | 9.7 | top |  |
| 12 | Band of the Better Half (284716) | 14.3 |  |  |  | 14.3 | 10.9 | 13.1 | 10.7 | 7.1 | 17.2 | 11.8 | top |  |
| 13 | Tracker's Signet of Vigilance (275975) | 12.1 |  |  |  | 12.1 | 9.1 | 11.6 | 9.1 | 6.6 | 16.8 | 11.2 | top |  |
| 14 | Nordrassil's Ward (279518) | 13.2 |  |  |  | 13.2 | 13.3 | 14.1 | 12.1 | 11.6 | 16.6 | 13.2 | top |  |
| 15 | Watcher's Signet of Ferocity (275976) | 10.3 |  |  |  | 10.3 | 16.6 | 8.9 | 10.4 | 8.4 | 9.8 | 8.6 | top |  |
| 16 | Tracker's Signet of Ferocity (275972) | 8.9 |  |  |  | 8.9 | 15.2 | 7.5 | 9.2 | 7.3 | 8.4 | 7.4 | top |  |
| 17 | Initiate's Signet of Vigilance (275971) | 10.4 |  |  |  | 10.4 | 7.4 | 9.7 | 7.5 | 5.2 | 14.7 | 9.7 | top |  |
| 18 | Tarnished Elven Ring (18500) | 7.7 |  |  |  | 7.7 | 14.6 | 5.3 | 8.4 | 6.4 | 8.4 | 7.5 | top |  |
| 19 | Initiate's Signet of Ferocity (275968) | 8.2 |  |  |  | 8.2 | 14.3 | 6.8 | 8.5 | 6.7 | 7.6 | 6.7 | top |  |
| 20 | Myrmidon's Signet (2246) | 12.2 |  |  |  | 12.2 | 12.8 | 12.2 | 11.7 | 9.9 | 13.9 | 10.9 | top, guide |  |
| 21 | Band of the Bound Wyrm (278395) | 6.0 |  |  |  | 6.0 | 13.9 | 4.0 | 6.8 | 4.8 | 5.2 | 4.6 | top |  |
| 22 | Signet of Darkhallow (278981) | 6.6 |  |  |  | 6.6 | 13.8 | 4.8 | 6.9 | 4.8 | 6.2 | 5.2 | top |  |
| 23 | Legionnaire's Band (19510) | 11.4 |  |  |  | 11.4 | 12.5 | 10.9 | 11.2 | 9.7 | 13.4 | 10.9 | top |  |
| 24 | Drakeclaw Band of Eluding (10795, suffix 1769) | 8.3 |  |  |  | 8.3 | 9.2 | 8.3 | 8.2 | 7.8 | 13.2 | 11.1 | top |  |
| 24 | Drakeclaw Band of the Tiger (10795, suffix 694) | 8.8 |  |  |  | 8.8 | 9.9 | 8.3 | 8.8 | 8.4 | 11.7 | 9.8 | top |  |
| 25 | Venomvessel Ring (280015) | 6.5 |  |  |  | 6.5 | 13.1 | 5.0 | 7.0 | 5.0 | 5.9 | 5.0 | top, guide |  |
| 26 | Blackstone Ring (17713) | 6.8 |  |  |  | 6.8 | 13.1 | 5.2 | 7.2 | 5.7 | 6.2 | 5.7 | top, guide |  |
| 27 | Innervating Band (18701) | 10.4 |  |  |  | 10.4 | 11.4 | 9.7 | 10.4 | 8.5 | 12.8 | 9.9 | top |  |
| 28 | Naglering (11669) | 6.8 | 3.6 |  |  | 10.3 | 10.3 | 10.8 | 9.7 | 9.4 | 12.3 | 10.4 | top |  |
| 29 | Ring of Awareness (272409) | 8.7 |  |  |  | 8.7 | 9.1 | 9.3 | 8.2 | 8.7 | 12.2 | 9.8 | top |  |
| 30 | Magma Forged Band (22255) | 10.2 |  |  |  | 10.2 | 11.2 | 9.6 | 10.1 | 8.6 | 12.2 | 9.8 | top |  |
| 31 | Nighthunt Signet (278547) | 10.3 |  |  |  | 10.3 | 11.1 | 10.0 | 10.0 | 8.6 | 12.1 | 9.6 | top |  |
| 32 | Ezra's Seal of Authenticity (276396) | 9.0 |  |  |  | 9.0 | 9.3 | 9.8 | 8.4 | 7.9 | 11.8 | 9.6 | top, guide |  |
| 35 | Rune Band of Wizardry (22339) | 5.0 |  |  |  | 5.0 | 11.1 | 3.5 | 5.5 | 3.9 | 4.6 | 4.0 | guide |  |
| 38 | Band of Flesh (13373) | 9.6 |  |  |  | 9.6 | 9.7 | 9.9 | 8.8 | 7.4 | 10.6 | 8.2 | top, guide |  |
| 43 | Sawyer Family Seal (276333) | 9.3 |  |  |  | 9.3 | 9.6 | 9.9 | 8.5 | 7.8 | 10.2 | 8.4 | top |  |
| 48 | Loop of Lingering Echoes (278433) | 9.8 |  |  |  | 9.8 | 9.2 | 8.9 | 9.0 | 8.5 | 8.9 | 10.0 | top |  |
| 49 | Signet of the Soulless Rider (284102) | 5.2 |  |  | 1.4 | 6.6 | 10.0 | 5.7 | 6.8 | 6.2 | 6.3 | 6.2 | set partner |  |
| 50 | Painweaver Band (13098) | 9.9 |  |  |  | 9.9 | 8.9 | 9.3 | 9.0 | 8.0 | 9.3 | 9.4 | guide |  |
| 64 | Band of the Ogre King (18522) | 8.2 |  |  |  | 8.2 | 8.4 | 8.7 | 7.7 | 6.8 | 8.9 | 7.2 | guide |  |
| 131 | The Postmaster's Seal (13392) | 2.0 |  |  | 0.9 | 2.9 | 2.8 | 3.1 | 2.8 | 2.4 | 3.1 | 2.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 157 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (65 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 16.4 |  |  | 16.4 | 16.4 | 16.4 | 16.4 | 16.4 | 16.4 | 16.4 | top, current | yes |
| 2 | Royal Seal of Eldre'Thalas (18466) | 13.9 |  |  |  | 13.9 | 14.9 | 14.4 | 12.8 | 12.5 | 15.5 | 13.7 | top, current | yes |
| 3 | Onyxia Blood Talisman (18406) | 6.6 |  |  |  | 6.6 | 6.3 | 7.1 | 5.4 | 6.5 | 11.1 | 9.5 | top |  |
| 4 | Frostwolf Insignia Rank 6 (17909) | 5.8 |  |  |  | 5.8 | 6.2 | 6.8 | 5.5 | 5.0 | 10.8 | 9.4 | top, unvalued: unmodelled use |  |
| 5 | Prism of Duality (278304) | 3.1 | 0.2 |  |  | 3.3 | 10.7 | 1.2 | 4.2 | 2.8 | 2.2 | 2.6 | top |  |
| 6 | Seed of Eternity (278208) | 6.8 |  |  |  | 6.8 | 7.0 | 7.5 | 6.5 | 7.0 | 10.6 | 8.2 | top |  |
| 7 | Left Tusk of Umbrinoth (278990) | 2.9 |  |  |  | 2.9 | 9.6 | 0.9 | 3.6 | 2.4 | 1.9 | 2.1 | top |  |
| 8 | Defender's Grip Stabilizer (272440) | 4.5 |  |  |  | 4.5 | 5.0 | 5.0 | 4.5 | 6.0 | 8.9 | 7.4 | top, guide |  |
| 9 | The Hanging Thread (278939) | 7.6 |  |  |  | 7.6 | 7.5 | 8.2 | 8.0 | 7.5 | 8.9 | 7.5 | top |  |
| 10 | Smolderweb's Eye (13213) | 2.7 |  |  |  | 2.7 | 8.9 | 0.9 | 3.5 | 2.3 | 1.9 | 2.1 | top, guide |  |
| 11 | Heart of Wyrmthalak (22321) | 0.3 | 8.4 |  |  | 8.7 | 8.2 | 8.6 | 8.2 | 8.4 | 8.5 | 8.7 | top, guide |  |
| 12 | Adaptive Combat Assistant (272437) | 5.5 | 0.9 |  |  | 6.4 | 3.0 | 5.0 | 3.5 | 0.9 | 8.4 | 5.0 | top, guide |  |
| 13 | Rune of the Guard Captain (19120) | 3.4 |  |  |  | 3.4 | 7.8 | 2.1 | 3.8 | 3.0 | 2.8 | 2.9 | top, guide |  |
| 14 | Darkmoon Card: Maelstrom (19289) | 0.0 | 7.8 |  |  | 7.8 | 7.8 | 7.8 | 7.8 | 7.8 | 7.8 | 7.8 | top, guide |  |
| 15 | Right Tusk of Umbrinoth (280573) | 5.5 |  |  |  | 5.5 | 2.1 | 4.0 | 2.6 | -0.0 | 7.5 | 4.0 | top |  |
| 16 | Darkmoon Card: Heroism (19287) | 0.0 | 7.5 |  |  | 7.5 | 7.5 | 7.5 | 7.5 | 7.5 | 7.5 | 7.5 | top |  |
| 17 | Bolt's Charged Eyeball (280032) | 0.0 | 6.2 |  |  | 6.2 | 6.2 | 6.2 | 6.2 | 6.2 | 6.2 | 6.2 | top |  |
| 18 | Blackhand's Breadth (13965) | 5.5 |  |  |  | 5.5 | 4.6 | 4.7 | 5.0 | 4.5 | 4.7 | 5.8 | top, guide |  |
| 19 | Inverted Stopwatch (278975) | 3.2 |  |  |  | 3.2 | 1.4 | 3.4 | 5.1 | 5.7 | 3.5 | 3.0 | top |  |
| 20 | The Lion Horn of Stormwind (14557) | 2.8 |  |  |  | 2.8 | 3.0 | 3.1 | 2.8 | 3.7 | 5.5 | 4.5 | top, guide |  |
| 21 | Smotts' Compass (4130) | 2.9 |  |  |  | 2.9 | 3.1 | 3.4 | 2.8 | 2.5 | 5.4 | 4.7 | top, guide |  |
| 22 | Mark of Tyranny (13966) | 2.9 |  |  |  | 2.9 | 3.1 | 3.4 | 2.8 | 2.5 | 5.4 | 4.7 | top, guide |  |
| 23 | Frostwolf Insignia Rank 3 (17906) | 2.9 |  |  |  | 2.9 | 3.1 | 3.4 | 2.8 | 2.5 | 5.4 | 4.7 | top, unvalued: unmodelled use |  |
| 24 | Frostwolf Insignia Rank 4 (17907) | 2.9 |  |  |  | 2.9 | 3.1 | 3.4 | 2.8 | 2.5 | 5.4 | 4.7 | top, unvalued: unmodelled use |  |
| 25 | Frostwolf Insignia Rank 5 (17908) | 2.9 |  |  |  | 2.9 | 3.1 | 3.4 | 2.8 | 2.5 | 5.4 | 4.7 | top, unvalued: unmodelled use |  |
| 26 | Arena Grand Master (19024) | 2.9 |  |  |  | 2.9 | 3.1 | 3.4 | 2.8 | 2.5 | 5.4 | 4.7 | top, guide: unmodelled use |  |
| 27 | Scalding Flamehoof (280074) | 4.5 |  |  |  | 4.5 | 4.8 | 4.3 | 4.3 | 3.7 | 5.2 | 4.2 | top, guide |  |
| 28 | Shen'dralar Relic (277559) | 3.8 |  |  |  | 3.8 | 3.5 | 4.2 | 3.8 | 3.2 | 4.9 | 3.8 | top |  |
| 29 | Relentless Raider's Seal (272060) | 3.8 |  |  |  | 3.8 | 3.5 | 4.2 | 3.6 | 3.0 | 4.6 | 3.4 | top |  |
| 30 | Demon's Blood (10779) | 2.2 |  |  |  | 2.2 | 2.2 | 2.7 | 3.1 | 3.7 | 4.5 | 3.9 | top |  |
| 31 | Defiler's Talisman (20072) | 4.0 |  |  |  | 4.0 | 3.9 | 4.4 | 3.6 | 2.9 | 4.5 | 3.1 | top, unvalued: unmodelled use |  |
| 32 | Cannonball Runner (13382) | 1.3 |  |  |  | 1.3 | 4.3 | 0.4 | 1.6 | 1.1 | 0.8 | 1.0 | top, guide |  |
| 33 | Behemoth Bones (280065) | 3.9 |  |  |  | 3.9 | 4.2 | 3.8 | 3.6 | 3.6 | 3.8 | 3.7 | top, guide |  |
| 35 | Hand of Justice (11815) | 1.4 | 2.6 |  |  | 4.0 | 4.1 | 4.0 | 3.9 | 3.9 | 4.0 | 4.0 | top, guide |  |
| 36 | Defiler's Talisman (21115) | 3.3 |  |  |  | 3.3 | 3.2 | 3.7 | 3.0 | 2.4 | 3.7 | 2.5 | unvalued: unmodelled use |  |
| 38 | Force of Will (11810) | 1.4 | 0.9 |  |  | 2.4 | 2.5 | 2.5 | 2.3 | 2.8 | 3.7 | 3.2 | guide |  |
| 39 | Counterattack Lodestone (18537) | 3.4 |  |  |  | 3.4 | 3.7 | 3.4 | 3.2 | 3.1 | 3.4 | 3.2 | top, guide |  |
| 44 | Glimmering Mithril Insignia (10418) | 2.8 |  |  |  | 2.8 | 2.6 | 2.6 | 2.1 | 1.9 | 2.6 | 2.3 | unvalued: unmodelled use |  |
| 46 | Ultra-Flash Shadow Reflector (18639) | 1.1 |  |  |  | 1.1 | 0.9 | 1.6 | 2.4 | 2.5 | 2.5 | 2.2 | unvalued: unmodelled use |  |
| 61 | Heart of Noxxion (17744) | 0.2 |  |  |  | 0.2 | 0.5 | 0.2 | 0.5 | 0.3 | 0.7 | 0.5 | unvalued: unmodelled use |  |
| 63 | Hyper-Radiant Flame Reflector (18638) | 0.4 |  |  |  | 0.4 | -0.3 | 0.2 | -0.1 | -0.0 | 0.1 | 0.4 | unvalued: unmodelled use |  |
| 67 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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

## mainhand (45 of 762 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Secare'alas, Edge of Shattering Skies (278461) | 6.0 | 6.0 | -4.3 |  | 7.7 | 15.6 | 5.8 | 8.4 | 6.5 | 6.8 | 6.3 | top |  |
| 2 | Amalgamation Splitter (280207) | 9.9 | 10.1 | -10.2 |  | 9.8 | 10.8 | 9.2 | 9.8 | 8.0 | 12.1 | 9.3 | top | yes |
| 3 | Yjn'raathma, Sword of the Still Wind (278224) | 8.3 | 6.8 | -17.2 |  | -2.1 | 5.1 | -4.3 | -1.4 | -3.6 | -1.9 | -3.1 | top |  |
| 4 | Edge of Obsession (278670) | 8.9 |  | -6.2 |  | 2.8 | 3.8 | 2.0 | 2.8 | 1.1 | 4.8 | 2.5 | top |  |
| 5 | Alcor's Sunrazor (14555) | 0.2 | 3.0 |  |  | 3.2 | 2.9 | 3.1 | 3.0 | 3.0 | 3.1 | 3.2 | top, current |  |
| 6 | Ironfoe (11684) | 0.0 | 29.4 | -27.1 |  | 2.2 | 2.2 | 2.2 | 2.2 | 2.2 | 2.2 | 2.2 | top, guide |  |
| 7 | Iceblade Hacker (13952) | 0.0 | 43.7 | -42.0 |  | 1.8 | 1.8 | 1.8 | 1.8 | 1.8 | 1.8 | 1.8 | top, guide |  |
| 8 | Quel'Serrar (18348) | 4.3 | 3.9 | -7.2 |  | 0.9 | 0.8 | 1.4 | 0.6 | -0.2 | 1.4 | -0.1 | top, guide |  |
| 9 | Stormwraith's Talon (278220) | 14.9 |  | -17.8 |  | -2.9 | -6.4 | -4.8 | -6.2 | -10.4 | -0.1 | -5.0 | top |  |
| 10 | Ironwood Blade (279259) | 8.8 |  | -16.9 |  | -8.2 | -2.0 | -9.5 | -7.9 | -9.8 | -8.5 | -9.8 | top, guide |  |
| 11 | Pip's Skinner (12709) | 2.2 |  | -4.6 |  | -2.3 | -2.1 | -2.4 | -2.5 | -2.5 | -2.4 | -2.4 | top |  |
| 12 | Shadowblade (2163) | 5.0 | 3.9 | -17.8 |  | -8.8 | -2.3 | -10.9 | -8.0 | -9.6 | -9.1 | -9.3 | top |  |
| 13 | Greenhammer (279261) | 10.6 |  | -20.9 |  | -10.3 | -3.7 | -12.2 | -9.8 | -12.4 | -9.7 | -11.7 | top, guide |  |
| 14 | Dark Whisper Blade (20720) | 2.0 |  | -6.2 |  | -4.2 | -4.2 | -3.9 | -4.3 | -4.7 | -3.9 | -4.6 | top |  |
| 15 | Eskhandar's Right Claw (18203) | 0.0 | 5.8 | -12.4 | 2.6 | -4.0 | -4.0 | -4.0 | -4.0 | -4.0 | -4.0 | -4.0 | top |  |
| 16 | Dreadmire Hatchet (278227) | 5.7 |  | -10.3 |  | -4.7 | -4.5 | -4.5 | -5.0 | -5.5 | -4.2 | -5.3 | top |  |
| 17 | Bonescraper (13368) | 3.4 |  | -7.9 |  | -4.5 | -4.2 | -4.6 | -4.8 | -4.8 | -4.5 | -4.7 | top |  |
| 18 | Flurry Axe (871) | 0.0 | 18.7 | -23.6 |  | -5.0 | -5.0 | -5.0 | -5.0 | -5.0 | -5.0 | -5.0 | top |  |
| 19 | Riftbite (278665) | 0.0 |  | -5.2 |  | -5.2 | -5.2 | -5.2 | -5.2 | -5.2 | -5.2 | -5.2 | top |  |
| 20 | Scout's Blade (19542) | 8.1 |  | -15.7 |  | -7.6 | -6.7 | -8.3 | -7.5 | -9.0 | -5.7 | -7.8 | top |  |
| 21 | Scarlet Kris (5267) | 8.3 |  | -15.9 |  | -7.7 | -7.0 | -8.0 | -7.8 | -9.3 | -6.0 | -8.3 | top |  |
| 22 | Frightalon (14024) | 2.2 |  | -8.7 |  | -6.3 | -6.2 | -6.5 | -6.5 | -6.5 | -6.4 | -6.5 | top |  |
| 23 | Beastbreaker (278222) | 4.3 |  | -11.1 |  | -6.7 | -6.6 | -6.5 | -7.0 | -7.5 | -6.4 | -7.2 | top |  |
| 26 | Felstriker (12590) | 0.0 | 4.2 | -10.9 |  | -6.8 | -6.8 | -6.8 | -6.8 | -6.8 | -6.8 | -6.8 | top, guide |  |
| 28 | Deathbringer (17068) | 0.0 | 8.4 | -17.0 |  | -8.6 | -8.6 | -8.6 | -8.6 | -8.6 | -8.6 | -8.6 | top |  |
| 29 | Vis'kag the Bloodletter (17075) | 0.0 | 6.0 | -14.7 |  | -8.7 | -8.7 | -8.7 | -8.7 | -8.7 | -8.7 | -8.7 | top |  |
| 33 | Julie's Dagger (6660) | 0.0 |  | -9.5 |  | -9.5 | -9.5 | -9.5 | -9.5 | -9.5 | -9.5 | -9.5 | unvalued: unmodelled chance on hit |  |
| 36 | Thrash Blade (17705) | 0.0 | 18.1 | -28.1 |  | -10.0 | -10.0 | -10.0 | -10.0 | -10.0 | -10.0 | -10.0 | guide |  |
| 38 | Talon of Tor'Rel (280012) | 3.5 |  | -14.5 |  | -11.0 | -10.9 | -10.8 | -11.2 | -11.6 | -10.8 | -11.4 | guide |  |
| 45 | Mirah's Song (15806) | 7.0 |  | -20.1 |  | -13.2 | -12.3 | -13.8 | -13.2 | -14.0 | -11.8 | -13.1 | guide |  |
| 50 | Scaleguard Scimitar (280022) | 9.7 |  | -23.8 |  | -14.1 | -13.7 | -13.6 | -14.9 | -15.5 | -13.3 | -14.9 | guide |  |
| 52 | Blade of Senseless Slaughter (284101) | 6.7 |  | -22.7 | 1.4 | -14.6 | -14.1 | -14.7 | -14.8 | -15.5 | -13.7 | -15.0 | set partner |  |
| 63 | Silent Fang (13953) | 0.0 |  | -14.5 |  | -14.5 | -14.5 | -14.5 | -14.5 | -14.5 | -14.5 | -14.5 | unvalued: unmodelled chance on hit |  |
| 81 | Krol Blade (2244) | 9.2 |  | -26.9 |  | -17.8 | -18.6 | -18.6 | -18.6 | -19.4 | -18.4 | -17.9 | guide |  |
| 87 | Cinderedge Crescent (280029) | 7.7 |  | -26.7 |  | -19.0 | -19.4 | -19.1 | -19.7 | -20.6 | -19.1 | -19.7 | guide |  |
| 97 | Dal'Rend's Sacred Charge (12940) | 6.7 |  | -27.0 |  | -20.4 | -21.1 | -21.2 | -20.9 | -21.4 | -21.1 | -20.1 | guide |  |
| 109 | Enchanted Azsharite Felbane Dagger (10697) | 2.0 |  | -23.1 |  | -21.1 | -20.9 | -21.1 | -21.2 | -21.2 | -21.1 | -21.1 | unvalued: unmodelled use |  |
| 137 | Fist of Stone (17733) | 3.6 |  | -27.7 |  | -24.1 | -24.2 | -23.6 | -24.4 | -25.1 | -23.6 | -24.9 | unvalued: unmodelled chance on hit |  |
| 145 | Hurd Smasher (13198) | 0.0 |  | -24.1 |  | -24.1 | -24.1 | -24.1 | -24.1 | -24.1 | -24.1 | -24.1 | unvalued: unmodelled chance on hit |  |
| 172 | Fist of Stone (17943) | 1.1 |  | -27.8 |  | -26.6 | -26.7 | -26.7 | -26.9 | -27.0 | -26.7 | -26.9 | unvalued: unmodelled chance on hit |  |
| 176 | Jang'thraze the Protector (9380) | 0.0 |  | -27.1 |  | -27.1 | -27.1 | -27.1 | -27.1 | -27.1 | -27.1 | -27.1 | unvalued: unmodelled use, chance on hit |  |
| 177 | Jang'thraze the Protector (11086) | 0.0 |  | -27.1 |  | -27.1 | -27.1 | -27.1 | -27.1 | -27.1 | -27.1 | -27.1 | unvalued: unmodelled use, chance on hit |  |
| 178 | Fist of the Damned (10804) | 0.7 |  | -28.5 |  | -27.8 | -27.8 | -27.8 | -27.8 | -27.6 | -27.1 | -27.4 | unvalued: unmodelled chance on hit |  |
| 200 | Demonfork (12621) | 0.0 |  | -31.8 |  | -31.8 | -31.8 | -31.8 | -31.8 | -31.8 | -31.8 | -31.8 | unvalued: unmodelled chance on hit |  |
| 220 | Serenity (12781) | 0.0 |  | -35.1 |  | -35.1 | -35.1 | -35.1 | -35.1 | -35.1 | -35.1 | -35.1 | unvalued: unmodelled chance on hit |  |

## offhand (28 of 1097 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 102.0 |  |  |  | 102.0 | 103.7 | 98.2 | 82.5 | 72.7 | 97.8 | 86.6 | top |  |
| 2 | Bulwark of Lost Seasons (278216) | 102.8 |  |  |  | 102.8 | 98.7 | 101.2 | 82.6 | 74.7 | 102.4 | 89.8 | top, current | yes |
| 3 | Barrow Bastion (278992) | 99.2 |  |  |  | 99.2 | 95.5 | 98.2 | 80.3 | 72.2 | 101.2 | 88.4 | top |  |
| 4 | Evergreen Shield (279262) | 99.8 |  |  |  | 99.8 | 94.7 | 97.3 | 80.3 | 71.3 | 96.1 | 86.0 | top, guide |  |
| 5 | The Immovable Object (19321) | 98.6 |  |  |  | 98.6 | 95.4 | 97.6 | 80.0 | 72.0 | 97.0 | 85.1 | top, guide |  |
| 6 | Intricately Runed Shield (18696) | 90.0 |  |  |  | 90.0 | 87.2 | 89.0 | 72.9 | 65.8 | 88.3 | 77.9 | top, guide |  |
| 7 | Barrier Shield (18499) | 86.7 |  |  |  | 86.7 | 84.8 | 86.5 | 70.5 | 62.9 | 88.0 | 77.3 | top, guide |  |
| 8 | Petrified Bark Shield (18352) | 86.7 |  |  |  | 86.7 | 84.1 | 85.3 | 70.2 | 63.5 | 85.1 | 75.5 | top |  |
| 9 | Bloodfur Bulwark (280063) | 84.1 |  |  |  | 84.1 | 82.0 | 84.2 | 68.5 | 60.5 | 85.7 | 74.5 | top, guide |  |
| 10 | Avalanchion's Stony Hide (18673) | 85.5 |  |  |  | 85.5 | 82.3 | 84.5 | 69.1 | 61.7 | 83.8 | 73.2 | top, guide |  |
| 11 | Draconian Deflector (12602) | 84.3 |  |  |  | 84.3 | 80.8 | 83.0 | 67.7 | 61.9 | 85.0 | 74.7 | top, guide |  |
| 12 | Raptorscale Bulwark (280014) | 83.8 |  |  |  | 83.8 | 81.1 | 82.1 | 67.4 | 60.6 | 82.8 | 73.3 | top |  |
| 13 | Dreadguard's Protector (18756) | 83.7 |  |  |  | 83.7 | 80.6 | 81.9 | 67.3 | 60.5 | 81.2 | 72.0 | top, guide |  |
| 14 | Observer's Shield (18485) | 80.5 |  |  |  | 80.5 | 83.2 | 77.2 | 65.4 | 57.5 | 77.0 | 68.5 | top, guide |  |
| 15 | Darrowshire Strongguard (14002) | 83.0 |  |  |  | 83.0 | 79.7 | 81.5 | 66.7 | 60.1 | 82.3 | 72.3 | top |  |
| 16 | Sacred Protector (16998) | 82.0 |  |  |  | 82.0 | 78.4 | 80.7 | 65.7 | 58.2 | 79.7 | 69.7 | top |  |
| 17 | Skullflame Shield (1168) | 82.0 | -0.2 |  |  | 81.8 | 77.6 | 79.9 | 65.2 | 58.5 | 79.2 | 70.5 | top |  |
| 18 | Fatebound Buckler (279831) | 81.6 |  |  |  | 81.6 | 79.3 | 80.1 | 66.6 | 59.7 | 80.6 | 70.8 | top |  |
| 19 | Triumphant Shield of the Monkey (15687, suffix 614) | 81.5 |  |  |  | 81.5 | 79.2 | 79.5 | 66.5 | 58.8 | 80.8 | 70.5 | top |  |
| 19 | Triumphant Shield of the Tiger (15687, suffix 699) | 81.0 |  |  |  | 81.0 | 79.0 | 78.5 | 66.0 | 59.0 | 80.0 | 70.7 | top |  |
| 20 | Masterwork Shield of the Monkey (10271, suffix 612) | 81.2 |  |  |  | 81.2 | 78.8 | 79.1 | 66.2 | 58.6 | 80.5 | 70.2 | top |  |
| 20 | Masterwork Shield of the Tiger (10271, suffix 697) | 80.7 |  |  |  | 80.7 | 78.7 | 78.2 | 65.8 | 58.8 | 79.7 | 70.3 | top |  |
| 21 | Hyperion Shield of the Monkey (10367, suffix 612) | 81.2 |  |  |  | 81.2 | 78.8 | 79.1 | 66.2 | 58.6 | 80.5 | 70.2 | top |  |
| 21 | Hyperion Shield of the Tiger (10367, suffix 697) | 80.7 |  |  |  | 80.7 | 78.7 | 78.2 | 65.8 | 58.8 | 79.7 | 70.3 | top |  |
| 22 | Exalted Shield of the Monkey (14982, suffix 612) | 81.2 |  |  |  | 81.2 | 78.8 | 79.1 | 66.2 | 58.6 | 80.5 | 70.2 | top |  |
| 22 | Exalted Shield of the Tiger (14982, suffix 697) | 80.7 |  |  |  | 80.7 | 78.7 | 78.2 | 65.8 | 58.8 | 79.7 | 70.3 | top |  |
| 24 | Argent Defender (13243) | 80.7 |  |  |  | 80.7 | 77.1 | 79.2 | 64.5 | 57.2 | 78.2 | 68.7 | top |  |
| 50 | Blackskull Shield (1169) | 73.2 |  |  |  | 73.2 | 67.0 | 70.3 | 56.5 | 48.0 | 72.5 | 61.6 | guide |  |

## ranged (30 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 6.4 |  |  |  | 6.4 | 13.2 | 4.7 | 7.0 | 5.3 | 5.7 | 5.2 | top, current | yes |
| 2 | Wraithfang Knives (278260) | 6.3 |  |  |  | 6.3 | 13.1 | 4.6 | 6.8 | 5.1 | 5.5 | 5.0 | top |  |
| 3 | Blackcrow (12651) | 3.8 |  |  |  | 3.8 | 9.6 | 2.0 | 4.5 | 3.2 | 3.4 | 3.3 | top, guide |  |
| 4 | Satyr's Bow (18323) | 3.0 |  |  |  | 3.0 | 9.2 | 1.3 | 3.7 | 2.6 | 2.1 | 2.4 | top, guide |  |
| 5 | Eaglehorn Long Bow (13023) | 6.3 |  |  |  | 6.3 | 7.0 | 5.8 | 6.3 | 5.2 | 7.8 | 6.2 | top |  |
| 6 | Deep Jungle Rifle (280020) | 4.5 |  |  |  | 4.5 | 7.7 | 3.8 | 4.7 | 3.8 | 4.2 | 3.8 | top, guide |  |
| 7 | Heartseeking Crossbow (13040) | 5.8 |  |  |  | 5.8 | 6.5 | 5.3 | 5.8 | 4.8 | 7.2 | 5.6 | top |  |
| 8 | Ancient Bone Bow (18680) | 5.5 |  |  |  | 5.5 | 6.3 | 4.7 | 5.6 | 4.7 | 7.0 | 5.6 | top |  |
| 9 | Assassin's Throwing Axe (21135) | 5.5 |  |  |  | 5.5 | 6.3 | 4.7 | 5.6 | 4.7 | 7.0 | 5.6 | top |  |
| 10 | Escape Plan (287026) | 5.5 |  |  |  | 5.5 | 6.3 | 4.7 | 5.6 | 4.7 | 7.0 | 5.6 | top |  |
| 11 | Bloodseeker (19107) | 5.7 |  |  |  | 5.7 | 6.4 | 5.2 | 5.7 | 5.0 | 6.8 | 5.8 | top, guide |  |
| 12 | Precisely Calibrated Boomstick (2100) | 6.2 |  |  |  | 6.2 | 6.3 | 5.3 | 6.0 | 5.2 | 6.8 | 6.5 | top, guide |  |
| 13 | Gryphonwing Long Bow (13022) | 5.3 |  |  |  | 5.3 | 5.8 | 4.9 | 5.3 | 4.3 | 6.5 | 5.1 | top |  |
| 14 | Carapace Spine Crossbow (18738) | 5.5 |  |  |  | 5.5 | 5.8 | 5.5 | 5.3 | 4.3 | 6.5 | 4.8 | top |  |
| 15 | Outrider's Bow (19558) | 5.3 |  |  |  | 5.3 | 5.5 | 5.4 | 5.1 | 4.1 | 6.2 | 4.6 | top |  |
| 16 | Archstrike Bow of the Beast (15289, suffix 990031) | 5.2 |  |  |  | 5.2 | 5.5 | 5.1 | 5.0 | 4.2 | 6.0 | 4.7 | top |  |
| 16 | Archstrike Bow of the Monkey (15289, suffix 599) | 5.0 |  |  |  | 5.0 | 5.3 | 4.8 | 4.9 | 4.0 | 6.0 | 4.6 | top |  |
| 16 | Archstrike Bow of the Tiger (15289, suffix 684) | 4.7 |  |  |  | 4.7 | 5.2 | 4.2 | 4.7 | 4.1 | 5.5 | 4.7 | top |  |
| 17 | Hawkeye Bow of the Beast (15296, suffix 990031) | 5.2 |  |  |  | 5.2 | 5.5 | 5.1 | 5.0 | 4.2 | 6.0 | 4.7 | top |  |
| 18 | Guttbuster (13139) | 4.8 |  |  |  | 4.8 | 5.5 | 4.2 | 4.9 | 4.2 | 6.0 | 4.9 | top |  |
| 19 | Gorewood Bow (16996) | 5.0 |  |  |  | 5.0 | 5.2 | 5.2 | 4.8 | 4.0 | 5.8 | 4.4 | top, guide |  |
| 20 | Starlight Throwing Knives (278540) | 4.2 |  |  |  | 4.2 | 4.5 | 4.3 | 4.0 | 4.5 | 5.7 | 5.0 | top |  |
| 21 | Ogre Toothpick Shooter (18482) | 4.7 |  |  |  | 4.7 | 5.0 | 4.4 | 4.6 | 3.8 | 5.7 | 4.3 | top |  |
| 22 | Blasthorn Bow of Agility (15288, suffix 167) | 4.0 |  |  |  | 4.0 | 4.6 | 3.4 | 4.1 | 3.4 | 5.0 | 4.1 | top |  |
| 22 | Blasthorn Bow of the Beast (15288, suffix 990159) | 4.3 |  |  |  | 4.3 | 4.5 | 4.3 | 4.2 | 3.5 | 5.0 | 3.9 | top |  |
| 26 | Buriza-Do Kyanon (278957) | 4.0 |  |  |  | 4.0 | 4.6 | 3.4 | 4.1 | 3.4 | 5.0 | 4.1 | top |  |
| 27 | Truesight Rifle (280083) | 5.0 |  |  |  | 5.0 | 4.5 | 4.7 | 4.5 | 4.0 | 4.7 | 4.8 | top, guide |  |
| 28 | Noggle's Razorblade (287076) | 4.0 |  |  |  | 4.0 | 4.6 | 3.5 | 4.1 | 3.5 | 5.0 | 4.1 | top |  |
| 30 | Ankle Slicers (284587) | 4.3 |  |  |  | 4.3 | 4.3 | 4.7 | 4.0 | 3.5 | 4.7 | 3.6 | top |  |
| 38 | Willey's Portable Howitzer (13380) | 4.2 |  |  |  | 4.2 | 4.1 | 4.5 | 3.8 | 3.2 | 4.5 | 3.4 | top |  |

