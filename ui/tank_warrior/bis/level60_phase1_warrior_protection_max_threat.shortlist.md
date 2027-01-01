# Shortlist: warrior_protection_max_threat

Made 2026-12-17 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `b0a49be7a440421b4b9a`, in 1s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 9.4% (above 8% hit), Defense 312.0 (below 440 Defense), miss+dodge+parry+block 43.5% (below uncrushable).

Final set: hit 8.1% (above 8% hit), Defense 322.0 (below 440 Defense), miss+dodge+parry+block 44.6% (below uncrushable).

Weights per point (the six largest):

- current: Crit 3.0884, Dodge 1.5972, MeleeHaste 1.2154, Parry 0.9165, Expertise 0.5938, BlockValue 0.2546
- below 8% hit: Hit 7.3280, Expertise 4.4753, Crit 3.4631, MeleeHaste 2.2140, Block -0.5518, Dodge 0.4925
- above 8% hit: Crit 3.1408, Dodge 1.5933, Parry 0.9991, MeleeHaste 0.9225, Expertise 0.5423, BlockValue 0.2456
- below 440 Defense: Expertise 4.0708, Crit 2.8040, MeleeHaste 1.4786, Dodge 0.7896, Parry 0.7598, Hit 0.7581
- above 440 Defense: Expertise 2.8300, Crit 2.2369, Parry 1.8705, MeleeHaste 1.3434, Dodge 1.1520, Hit 0.8145
- below uncrushable: Expertise 3.9670, Crit 2.5406, MeleeHaste 2.2178, Parry 0.9637, Dodge 0.9614, Hit 0.3488
- above uncrushable: Expertise 3.3070, Crit 2.3150, MeleeHaste 1.9764, Dodge 0.8644, Parry 0.7018, BlockValue 0.2794

## head (41 of 2022 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 15.7 |  |  |  | 15.7 | 31.6 | 14.7 | 16.9 | 14.8 | 14.9 | 13.7 | top, current | yes |
| 2 | Helm of Glory (280904) | 20.6 |  |  | 3.5 | 24.1 | 27.3 | 22.6 | 25.9 | 23.4 | 25.4 | 23.9 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 3 | Greathelm of the Colossus (278258) | 16.8 |  |  |  | 16.8 | 25.9 | 15.2 | 19.4 | 17.6 | 17.9 | 16.8 | top |  |
| 4 | Thaloruun, Crown of the Wild King (278488) | 19.4 |  |  |  | 19.4 | 25.9 | 18.4 | 23.0 | 20.5 | 21.4 | 19.4 | top |  |
| 5 | Greathelm of Glory (280910) | 17.8 |  |  | 1.2 | 19.0 | 24.5 | 17.1 | 25.1 | 22.6 | 24.1 | 21.8 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 6 | Crown of the Crescent Hunt (278302) | 13.9 |  |  |  | 13.9 | 24.8 | 12.5 | 15.3 | 15.3 | 13.4 | 11.9 | top |  |
| 7 | Stalwart Helm (250599) | 9.3 |  |  |  | 9.3 | 24.6 | 8.3 | 10.9 | 10.0 | 9.6 | 8.9 | top |  |
| 8 | Helm of the Executioner (22411) | 12.3 |  |  |  | 12.3 | 24.5 | 10.9 | 15.2 | 13.8 | 13.8 | 12.8 | top, guide |  |
| 9 | Helm of the Unbreakable (278315) | 16.9 |  |  |  | 16.9 | 23.4 | 15.2 | 23.8 | 20.8 | 22.6 | 20.4 | top |  |
| 10 | Mask of Festering Madness (278237) | 12.6 |  |  |  | 12.6 | 22.9 | 11.4 | 13.8 | 13.8 | 12.1 | 10.8 | top |  |
| 11 | Mask of the Unforgiven (13404) | 7.7 |  |  |  | 7.7 | 22.3 | 6.8 | 9.2 | 8.8 | 7.9 | 6.8 | top, guide |  |
| 12 | Helm of Wrath (16963) | 19.4 |  |  |  | 19.4 | 20.1 | 17.4 | 21.6 | 20.1 | 20.4 | 18.7 | top, unvalued: Battlegear of Wrath: 3 piece bonus not modelled |  |
| 13 | Helm of the Empty Vessel (278432) | 15.1 |  |  |  | 15.1 | 21.2 | 13.8 | 21.1 | 17.9 | 20.0 | 18.4 | top |  |
| 14 | Crown of Heroism (226860) | 17.5 |  |  | 0.8 | 18.3 | 20.2 | 16.9 | 20.4 | 18.1 | 19.1 | 17.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Starsong Circlet (278457) | 6.5 |  |  |  | 6.5 | 20.2 | 5.6 | 8.9 | 8.0 | 8.1 | 7.3 | top |  |
| 16 | Crown of the Blackmaw (278960) | 17.1 |  |  |  | 17.1 | 19.0 | 15.9 | 18.8 | 16.6 | 17.6 | 16.4 | top |  |
| 17 | Faceguard of Heroism (226869) | 16.1 |  |  | 0.8 | 16.9 | 17.6 | 15.2 | 18.6 | 17.6 | 17.8 | 16.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 18 | Roostkeeper's Visage (278273) | 13.7 |  |  |  | 13.7 | 17.6 | 12.2 | 18.1 | 16.8 | 17.5 | 15.8 | top |  |
| 19 | Scarlet Executioner's Guise (284086) | 6.2 |  |  |  | 6.2 | 18.0 | 5.7 | 7.5 | 7.0 | 6.5 | 6.0 | top |  |
| 20 | Outlaw's Collar (279253) | 16.1 |  |  |  | 16.1 | 18.0 | 15.0 | 17.1 | 15.8 | 15.7 | 14.2 | top, guide |  |
| 21 | Helm of Valor (16731) | 14.8 |  |  | 1.1 | 15.9 | 17.6 | 14.6 | 17.8 | 16.4 | 16.7 | 15.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Helm of Narv (2245) | 14.2 |  |  |  | 14.2 | 15.9 | 12.9 | 15.9 | 15.2 | 14.8 | 13.6 | top |  |
| 26 | Vanguard Greathelm (279490) | 14.0 |  |  |  | 14.0 | 14.4 | 12.4 | 15.8 | 14.7 | 15.1 | 13.8 | top |  |
| 27 | Warbear Helm (252485) | 13.7 |  |  |  | 13.7 | 15.6 | 12.4 | 15.4 | 14.7 | 14.4 | 13.4 | top |  |
| 28 | Mask of the Dreadmother (278936) | 14.7 |  |  |  | 14.7 | 15.5 | 13.2 | 15.3 | 15.5 | 14.4 | 13.2 | top |  |
| 29 | Dinofrill Casque (280019) | 13.9 |  |  |  | 13.9 | 15.4 | 12.9 | 14.8 | 13.8 | 13.6 | 12.4 | top |  |
| 30 | Crown of Tyranny (13359) | 13.5 |  |  |  | 13.5 | 15.3 | 12.6 | 15.2 | 13.6 | 14.1 | 13.2 | top |  |
| 31 | Lightforge Helm (16727) | 13.0 |  |  | 0.3 | 13.3 | 14.7 | 12.2 | 14.8 | 13.6 | 13.8 | 12.9 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Enchanted Thorium Helm (12620) | 13.2 |  |  |  | 13.2 | 13.6 | 11.8 | 14.5 | 13.8 | 13.8 | 12.6 | guide |  |
| 41 | Imperial Plate Helm (12427) | 11.0 |  |  | 1.3 | 12.3 | 13.5 | 11.3 | 13.8 | 12.4 | 13.0 | 12.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 42 | Savage Gladiator Helm (11729) | 11.3 |  |  | 0.9 | 12.2 | 13.6 | 11.2 | 13.8 | 13.0 | 12.8 | 11.9 | set partner |  |
| 51 | Beaststalker's Cap (16677) | 10.8 |  |  | 0.9 | 11.8 | 12.8 | 10.7 | 12.6 | 12.2 | 11.6 | 10.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Shadowcraft Cap (16707) | 10.3 |  |  | 0.9 | 11.3 | 12.6 | 10.4 | 12.1 | 11.8 | 11.2 | 10.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Defias Enforcer's Mask (287019) | 7.6 |  |  |  | 7.6 | 12.6 | 6.9 | 12.5 | 10.7 | 11.9 | 10.8 | guide: set not in the sim |  |
| 125 | Coif of Elements (16667) | 6.9 |  |  | 0.3 | 7.2 | 8.0 | 6.6 | 8.2 | 7.4 | 7.8 | 7.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Wildheart Cowl (16720) | 4.4 |  |  | 1.1 | 5.5 | 6.0 | 5.2 | 6.2 | 5.8 | 6.0 | 5.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Dreadmist Mask (16698) | 3.6 |  |  | 0.3 | 4.0 | 4.4 | 3.5 | 4.9 | 4.5 | 4.7 | 4.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Devout Crown (16693) | 3.1 |  |  | 0.3 | 3.5 | 3.8 | 3.0 | 4.2 | 3.9 | 4.1 | 3.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Magister's Crown (16686) | 2.7 |  |  | 0.3 | 3.0 | 3.4 | 2.8 | 3.6 | 3.4 | 3.5 | 3.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Twilight Cultist Cowl (20408) | 0.7 |  |  |  | 0.7 | 0.7 | 0.6 | 0.7 | 0.6 | 0.7 | 0.6 | unvalued: set not in the sim |  |
| 228 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (35 of 532 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 4.6 |  |  |  | 4.6 | 16.8 | 4.0 | 6.0 | 6.2 | 4.9 | 4.2 | top |  |
| 2 | Gorget of Remorse (278475) | 6.3 |  |  |  | 6.3 | 15.2 | 5.8 | 11.4 | 9.6 | 10.8 | 9.7 | top, current | yes |
| 3 | Onyxia Tooth Pendant (18404) | 6.0 |  |  |  | 6.0 | 14.1 | 5.7 | 6.7 | 6.2 | 5.8 | 5.1 | top |  |
| 4 | Locket of Forbidden Love (279498) | 9.1 |  |  |  | 9.1 | 14.1 | 8.8 | 12.4 | 10.4 | 11.6 | 10.2 | top |  |
| 5 | Skywarden Pendant (278298) | 5.5 |  |  |  | 5.5 | 13.4 | 5.0 | 6.0 | 6.0 | 5.0 | 4.4 | top |  |
| 6 | Horn of Ve'han (275736) | 2.5 |  |  |  | 2.5 | 11.7 | 1.9 | 3.6 | 3.9 | 3.0 | 2.5 | top, guide |  |
| 7 | Beads of Ogre Might (22150) | 3.1 |  |  |  | 3.1 | 11.0 | 2.8 | 4.3 | 4.2 | 3.7 | 3.5 | top, guide |  |
| 8 | Star of Mystaria (12103) | 1.3 |  |  |  | 1.3 | 10.8 | 0.9 | 2.6 | 2.5 | 2.0 | 1.7 | top |  |
| 9 | Great Bear's Mark (278323) | 6.3 |  |  |  | 6.3 | 10.6 | 5.7 | 10.4 | 9.2 | 10.1 | 9.0 | top |  |
| 10 | Everstaring Abomination Eye (284097) | 2.2 |  |  |  | 2.2 | 9.8 | 1.8 | 3.8 | 3.5 | 3.2 | 2.9 | top |  |
| 11 | Pendant of Celerity (22340) | 2.3 |  |  |  | 2.3 | 9.8 | 2.0 | 2.6 | 3.0 | 1.9 | 1.6 | top, guide |  |
| 12 | Sentimental Locket (276740) | 2.0 |  |  |  | 2.0 | 9.6 | 1.8 | 2.8 | 2.4 | 2.1 | 1.9 | top |  |
| 13 | Riptide Pendant (278933) | 8.1 |  |  |  | 8.1 | 9.3 | 7.8 | 8.4 | 7.5 | 7.9 | 7.5 | top |  |
| 14 | Nacreous Shell Necklace (22403) | 1.5 |  |  |  | 1.5 | 8.9 | 1.2 | 2.5 | 2.5 | 2.1 | 1.9 | top |  |
| 15 | King's Covenant (278495) | 0.8 |  |  |  | 0.8 | 8.9 | 0.7 | 1.4 | 1.5 | 1.1 | 0.9 | top |  |
| 16 | Amulet of the Darkmoon (19491) | 7.8 |  |  |  | 7.8 | 8.9 | 7.2 | 7.8 | 8.0 | 7.2 | 6.5 | top, guide |  |
| 17 | Eskhandar's Collar (18205) | 6.8 |  |  | 0.7 | 7.5 | 8.6 | 7.2 | 8.1 | 7.2 | 7.5 | 7.1 | top |  |
| 18 | Oath of Elune (278538) | 6.9 |  |  |  | 6.9 | 6.0 | 6.3 | 6.8 | 7.2 | 6.8 | 6.2 | top |  |
| 19 | Seed of Unreason (278271) | 6.0 |  |  |  | 6.0 | 7.0 | 5.9 | 5.8 | 5.2 | 5.2 | 5.0 | top |  |
| 20 | Whisperchain Amulet (278453) | 6.1 |  |  |  | 6.1 | 6.8 | 5.8 | 6.7 | 5.5 | 6.2 | 5.6 | top |  |
| 21 | Artifact Seeker's Pendant (277202) | 5.8 |  |  |  | 5.8 | 6.8 | 5.3 | 6.5 | 6.3 | 6.0 | 5.6 | top |  |
| 22 | Shockseed Amulet (278546) | 5.8 |  |  |  | 5.8 | 6.6 | 5.6 | 6.2 | 5.2 | 6.0 | 5.5 | top |  |
| 23 | Mark of Fordring (15411) | 5.2 |  |  |  | 5.2 | 6.0 | 5.2 | 5.0 | 4.3 | 4.5 | 4.3 | top, guide |  |
| 24 | Conqueror's Medallion (12059) | 4.8 |  |  |  | 4.8 | 5.7 | 4.5 | 5.5 | 5.2 | 5.1 | 4.8 | top |  |
| 25 | Scout's Medallion (19534) | 5.0 |  |  |  | 5.0 | 5.6 | 4.5 | 5.1 | 5.3 | 4.6 | 4.1 | top |  |
| 26 | Woven Ivy Necklace (19159) | 4.8 |  |  |  | 4.8 | 5.5 | 4.4 | 5.2 | 5.2 | 4.8 | 4.4 | top |  |
| 27 | Emberfury Talisman (12929) | 4.6 |  |  |  | 4.6 | 5.2 | 4.5 | 4.8 | 4.0 | 4.5 | 4.1 | top |  |
| 28 | Prismatic Pendant of the Beast (12048, suffix 990309) | 4.5 |  |  |  | 4.5 | 5.2 | 4.1 | 5.0 | 5.0 | 4.7 | 4.3 | top |  |
| 28 | Prismatic Pendant of the Tiger (12048, suffix 697) | 4.3 |  |  |  | 4.3 | 5.0 | 4.1 | 4.0 | 4.2 | 3.6 | 3.4 | top |  |
| 29 | Abyssal War Beads (20695) | 4.1 |  |  |  | 4.1 | 4.8 | 3.7 | 5.1 | 4.8 | 4.8 | 4.5 | top |  |
| 30 | Frostwolf Legionnaire's Pendant (19095) | 4.0 |  |  |  | 4.0 | 4.7 | 3.5 | 4.9 | 4.6 | 4.7 | 4.4 | top |  |
| 31 | Will of the Martyr (17044) | 4.0 |  |  |  | 4.0 | 4.8 | 3.8 | 4.8 | 4.5 | 4.5 | 4.3 | top, guide |  |
| 37 | Verek's Collar (11755) | 4.3 |  |  |  | 4.3 | 3.4 | 4.1 | 3.8 | 4.2 | 3.9 | 3.5 | top |  |
| 62 | Medallion of Grand Marshal Morris (13091) | 2.6 |  |  |  | 2.6 | 1.9 | 2.2 | 2.3 | 3.0 | 2.3 | 1.9 | guide |  |
| 74 | Lei of Lilies (1315) | 1.6 |  |  |  | 1.6 | 1.9 | 1.4 | 2.3 | 2.1 | 2.2 | 2.0 | unvalued: unmodelled use |  |

## shoulder (45 of 1778 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shoulders of Glory (280903) | 16.5 |  |  | 3.5 | 20.0 | 25.5 | 18.6 | 24.8 | 22.3 | 23.4 | 21.6 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Thundercrest Pauldrons (278297) | 18.1 |  |  |  | 18.1 | 23.3 | 16.4 | 22.4 | 20.5 | 21.2 | 19.1 | top |  |
| 3 | Shoulders of Glory (273946) | 14.4 |  |  | 3.5 | 17.9 | 22.9 | 16.7 | 22.2 | 20.1 | 21.1 | 19.5 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Pauldrons of Glory (280909) | 15.0 |  |  | 1.2 | 16.2 | 21.4 | 14.7 | 21.8 | 19.4 | 20.9 | 18.9 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 5 | Spaulders of the King's Hunt (278410) | 10.2 |  |  |  | 10.2 | 19.1 | 9.1 | 11.5 | 11.2 | 10.2 | 9.1 | top |  |
| 6 | Defiler's Plate Spaulders (20212) | 16.2 |  |  | 1.0 | 17.2 | 19.0 | 15.8 | 18.4 | 17.4 | 17.1 | 15.9 | top |  |
| 7 | Pauldrons of Glory (273950) | 12.9 |  |  | 1.2 | 14.2 | 18.1 | 12.8 | 18.4 | 16.6 | 17.7 | 16.1 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 8 | Deepburn Mantle (278946) | 6.7 |  |  |  | 6.7 | 18.3 | 6.1 | 8.0 | 7.1 | 7.0 | 6.3 | top |  |
| 9 | Lightforge Spaulders (16729) | 10.2 |  |  | 0.3 | 10.6 | 18.1 | 9.5 | 12.3 | 11.3 | 11.2 | 10.3 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Drake Root Pauldrons (278394) | 16.1 |  |  |  | 16.1 | 17.8 | 14.8 | 17.1 | 16.1 | 15.8 | 14.7 | top |  |
| 11 | Auroral Epaulets (278607) | 2.4 |  |  |  | 2.4 | 17.8 | 1.9 | 3.8 | 3.7 | 2.9 | 2.5 | top |  |
| 12 | Pauldrons of Zin-Azshari (278526) | 12.5 |  |  |  | 12.5 | 17.6 | 11.4 | 17.1 | 14.6 | 16.3 | 15.0 | top |  |
| 13 | Darkspear Spaulders (272108) | 15.6 |  |  |  | 15.6 | 17.2 | 14.4 | 17.4 | 15.3 | 16.3 | 15.2 | top |  |
| 14 | Defiler's Lamellar Spaulders (20184) | 15.4 |  |  |  | 15.4 | 17.1 | 14.2 | 16.2 | 15.3 | 15.1 | 13.9 | top |  |
| 15 | Pauldrons of the Hollow God (278431) | 5.7 |  |  |  | 5.7 | 16.9 | 4.8 | 7.4 | 6.8 | 6.5 | 5.8 | top |  |
| 16 | Truestrike Shoulders (12927) | 5.0 |  |  |  | 5.0 | 16.6 | 4.3 | 6.8 | 6.5 | 5.8 | 5.3 | top, guide |  |
| 17 | Savage Gladiator Shoulders (277117) | 7.5 |  |  | 0.9 | 8.4 | 16.5 | 7.5 | 10.3 | 9.5 | 9.4 | 8.8 | top, guide |  |
| 18 | Spaulders of Lost Paths (278421) | 8.3 |  |  |  | 8.3 | 16.4 | 7.4 | 9.5 | 9.6 | 8.4 | 7.5 | top |  |
| 19 | Twin Fang Mantle (278660) | 11.1 |  |  |  | 11.1 | 16.2 | 10.1 | 12.2 | 11.8 | 11.1 | 10.2 | top |  |
| 20 | Darkspear Epaulets (272106) | 14.2 |  |  |  | 14.2 | 15.7 | 13.3 | 14.1 | 13.4 | 12.7 | 11.4 | top |  |
| 21 | Mantle of Desire (278968) | 13.3 |  |  |  | 13.3 | 15.6 | 12.2 | 14.1 | 12.7 | 14.0 | 13.2 | top |  |
| 22 | Spaulders of Heroism (226858) | 13.3 |  |  | 0.8 | 14.2 | 15.5 | 12.9 | 15.3 | 14.3 | 14.3 | 13.3 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 23 | Pauldrons of Heroism (226867) | 13.5 |  |  | 0.8 | 14.2 | 15.1 | 13.0 | 15.1 | 14.4 | 14.2 | 13.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 25 | Darkspear Mantle (272107) | 13.1 |  |  |  | 13.1 | 14.2 | 12.1 | 14.7 | 12.7 | 13.7 | 12.7 | top |  |
| 27 | Spaulders of Valor (16733) | 12.3 |  |  | 1.1 | 13.6 | 14.3 | 12.3 | 14.3 | 13.7 | 13.5 | 12.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Defiler's Leather Shoulders (20194) | 11.8 |  |  | 1.0 | 12.8 | 14.3 | 11.8 | 13.6 | 13.2 | 12.5 | 11.6 | top |  |
| 29 | Darkspear Pauldrons (272105) | 12.6 |  |  |  | 12.6 | 14.0 | 11.8 | 12.2 | 11.9 | 11.1 | 9.9 | top |  |
| 31 | Patient Terror Pauldrons (278425) | 12.2 |  |  |  | 12.2 | 13.2 | 11.2 | 13.4 | 11.6 | 12.5 | 11.6 | top |  |
| 33 | Ebonsteel Spaulders (12557) | 11.9 |  |  |  | 11.9 | 12.9 | 10.8 | 13.0 | 11.9 | 12.1 | 11.2 | top, guide |  |
| 34 | Defiler's Mail Pauldrons (20203) | 10.6 |  |  | 1.0 | 11.5 | 12.7 | 10.6 | 12.6 | 11.8 | 11.8 | 11.0 | top |  |
| 35 | Defiler's Chain Pauldrons (20158) | 10.6 |  |  | 1.0 | 11.6 | 12.7 | 10.6 | 12.3 | 11.9 | 11.3 | 10.3 | top |  |
| 36 | Mantle of the Greatstag (278212) | 11.7 |  |  |  | 11.7 | 12.0 | 10.5 | 12.2 | 12.5 | 11.5 | 10.3 | top |  |
| 39 | Spaulders of Containment (287022) | 7.5 |  |  |  | 7.5 | 12.1 | 6.8 | 12.1 | 10.0 | 11.5 | 10.4 | guide |  |
| 51 | Shadowcraft Spaulders (16708) | 7.7 |  |  | 0.9 | 8.7 | 10.9 | 8.0 | 8.7 | 8.9 | 7.8 | 7.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Imperial Plate Shoulders (12428) | 8.1 |  |  | 1.3 | 9.3 | 10.2 | 8.6 | 10.3 | 9.4 | 9.8 | 9.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 64 | Beaststalker's Mantle (16679) | 8.0 |  |  | 0.9 | 8.9 | 9.8 | 8.2 | 9.8 | 9.3 | 9.2 | 8.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Sentinel's Pauldrons (250577) | 9.1 |  |  |  | 9.1 | 8.8 | 8.1 | 9.3 | 9.2 | 8.9 | 8.1 | guide |  |
| 94 | Stormshroud Shoulders (15058) | 8.0 |  |  | 0.2 | 8.2 | 7.8 | 7.9 | 8.0 | 7.3 | 7.7 | 7.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 96 | Defias Enforcer's Shoulderpads (276741) | 7.1 |  |  |  | 7.1 | 8.2 | 6.7 | 8.0 | 7.2 | 7.4 | 7.0 | unvalued: set not in the sim |  |
| 111 | Pauldrons of Elements (16669) | 6.2 |  |  | 0.3 | 6.5 | 7.0 | 5.9 | 7.5 | 6.7 | 7.2 | 6.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Wildheart Spaulders (16718) | 3.0 |  |  | 1.1 | 4.1 | 4.4 | 3.8 | 4.8 | 4.3 | 4.5 | 4.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Dreadmist Mantle (16701) | 3.3 |  |  | 0.3 | 3.6 | 4.0 | 3.2 | 4.5 | 4.1 | 4.3 | 4.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | Magister's Mantle (16689) | 1.9 |  |  | 0.3 | 2.2 | 2.4 | 2.0 | 2.6 | 2.4 | 2.5 | 2.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 205 | Devout Mantle (16695) | 1.4 |  |  | 0.3 | 1.8 | 1.9 | 1.6 | 2.0 | 1.9 | 1.9 | 1.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 226 | Twilight Cultist Mantle (20406) | 0.6 |  |  |  | 0.6 | 0.6 | 0.6 | 0.7 | 0.6 | 0.6 | 0.6 | unvalued: set not in the sim |  |

## back (31 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 6.2 |  |  |  | 6.2 | 16.4 | 5.5 | 7.2 | 7.5 | 6.0 | 5.2 | top |  |
| 2 | Cloak of the Unerring (278412) | 7.3 |  |  |  | 7.3 | 15.7 | 6.6 | 8.6 | 8.3 | 7.7 | 7.0 | top, current | yes |
| 3 | Eskhandar's Pelt (18204) | 6.6 |  |  | 0.7 | 7.3 | 15.5 | 6.9 | 8.4 | 7.6 | 7.5 | 6.9 | top |  |
| 4 | Regent's Veil (278550) | 6.1 |  |  |  | 6.1 | 13.8 | 5.2 | 7.8 | 7.6 | 7.1 | 6.4 | top |  |
| 5 | Cloak of the Verdant Conclave (278446) | 6.2 |  |  |  | 6.2 | 12.3 | 5.5 | 11.8 | 10.1 | 11.5 | 10.0 | top |  |
| 6 | Howler's Furs (272414) | 4.1 |  |  |  | 4.1 | 12.1 | 3.6 | 5.4 | 5.2 | 4.7 | 4.3 | top, guide |  |
| 7 | Stalwart Cloak (272415) | 3.7 |  |  |  | 3.7 | 11.3 | 3.1 | 5.3 | 4.9 | 4.7 | 4.2 | top, guide |  |
| 8 | Astral Veil (278539) | 2.9 |  |  |  | 2.9 | 11.2 | 2.4 | 4.2 | 3.9 | 3.5 | 3.2 | top |  |
| 9 | Decayer's Drape (278270) | 2.6 |  |  |  | 2.6 | 10.2 | 2.3 | 3.7 | 3.2 | 3.4 | 3.0 | top |  |
| 10 | Drape of the Black Thorn (278215) | 8.2 |  |  |  | 8.2 | 9.4 | 7.8 | 8.8 | 7.9 | 8.2 | 7.8 | top |  |
| 11 | Arcanoweave Cloak (272411) | 1.0 |  |  |  | 1.0 | 8.3 | 0.8 | 1.6 | 1.6 | 1.2 | 1.1 | top |  |
| 12 | Shroud of Bygone Thrones (278514) | 7.0 |  |  |  | 7.0 | 8.1 | 6.5 | 7.5 | 7.4 | 7.0 | 6.5 | top |  |
| 13 | Cloak of Flames (3475) | 0.6 |  |  |  | 0.6 | 7.8 | 0.4 | 1.3 | 1.3 | 0.8 | 0.7 | top |  |
| 14 | Pale Moon Cloak (18734) | 4.8 |  |  |  | 4.8 | 7.7 | 4.4 | 6.0 | 5.2 | 5.5 | 5.0 | top |  |
| 15 | Stoneskin Gargoyle Cape (13397) | 6.4 |  |  |  | 6.4 | 7.2 | 5.8 | 7.2 | 6.8 | 6.7 | 6.2 | top, guide |  |
| 16 | Phantom Commander Cloak (278259) | 6.4 |  |  |  | 6.4 | 7.2 | 6.0 | 5.7 | 6.2 | 5.0 | 4.5 | top |  |
| 17 | Cloak of the Tidemistress (276737) | 3.2 |  |  |  | 3.2 | 7.2 | 2.8 | 4.5 | 4.0 | 4.0 | 3.6 | top, guide |  |
| 18 | Deathguard's Cloak (20068) | 6.2 |  |  |  | 6.2 | 7.2 | 5.7 | 6.8 | 6.6 | 6.3 | 6.0 | top |  |
| 19 | Shifting Cloak (18511) | 7.2 |  |  |  | 7.2 | 6.8 | 6.7 | 6.3 | 6.9 | 6.0 | 5.3 | top, guide |  |
| 20 | Fel Cape (279269) | 6.3 |  |  |  | 6.3 | 7.0 | 6.0 | 7.0 | 6.0 | 6.5 | 6.0 | top, guide |  |
| 21 | Chromatic Cloak (18509) | 6.0 |  |  |  | 6.0 | 6.7 | 5.8 | 6.5 | 5.2 | 5.9 | 5.3 | top |  |
| 23 | Predator's Shroud (287044) | 5.7 |  |  |  | 5.7 | 6.5 | 5.1 | 6.3 | 6.2 | 5.8 | 5.3 | top |  |
| 24 | Phantasmal Cloak (18689) | 5.3 |  |  |  | 5.3 | 6.1 | 4.9 | 6.2 | 5.6 | 5.8 | 5.5 | top |  |
| 25 | Shadow Prowler's Cloak (22269) | 5.5 |  |  |  | 5.5 | 6.2 | 5.0 | 5.5 | 5.8 | 5.0 | 4.5 | top, guide |  |
| 26 | Cape of the Black Baron (13340) | 5.3 |  |  |  | 5.3 | 6.1 | 5.0 | 5.0 | 5.3 | 4.4 | 4.0 | top |  |
| 27 | Shroud of Domination (22337) | 5.1 |  |  |  | 5.1 | 6.0 | 4.8 | 5.7 | 5.2 | 5.4 | 5.2 | top |  |
| 28 | Horseman's Unyielding Shroud (284100) | 4.8 |  |  | 0.2 | 5.0 | 5.8 | 4.6 | 5.9 | 5.5 | 5.5 | 5.3 | top |  |
| 29 | The Emperor's New Cape (11930) | 4.8 |  |  |  | 4.8 | 5.5 | 4.3 | 5.7 | 5.5 | 5.2 | 4.8 | top |  |
| 30 | Cloak of Wild Majesty (280205) | 4.0 |  |  |  | 4.0 | 5.2 | 3.4 | 4.8 | 4.4 | 5.5 | 5.0 | top |  |
| 32 | Armswake Cloak (13203) | 4.2 |  |  |  | 4.2 | 4.9 | 3.8 | 5.2 | 4.8 | 5.0 | 4.7 | top |  |
| 60 | Redoubt Cloak (18495) | 4.0 |  |  |  | 4.0 | 3.7 | 3.5 | 4.5 | 4.7 | 4.3 | 3.8 | guide |  |

## chest (44 of 2472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Glory (280902) | 17.8 |  |  | 3.5 | 21.2 | 43.1 | 19.3 | 30.5 | 26.6 | 28.5 | 25.9 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Dynastic Breastplate (279486) | 20.5 |  |  |  | 20.5 | 32.0 | 18.9 | 22.9 | 20.2 | 20.9 | 19.4 | top |  |
| 3 | Scarletfang Vest (278935) | 11.3 |  |  |  | 11.3 | 31.1 | 10.2 | 15.4 | 14.8 | 13.3 | 11.2 | top |  |
| 4 | Chestguard of Glory (280908) | 20.6 |  |  | 1.2 | 21.9 | 30.7 | 19.6 | 24.2 | 23.1 | 22.5 | 20.6 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 5 | Breastplate of Heroism (226862) | 18.4 |  |  | 0.8 | 19.1 | 28.4 | 17.4 | 21.6 | 20.1 | 19.8 | 18.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Warden's Resolve (278979) | 26.2 |  |  |  | 26.2 | 27.6 | 24.1 | 28.0 | 26.6 | 27.5 | 26.0 | top |  |
| 7 | Vest of the Lightless Sky (278509) | 17.6 |  |  |  | 17.6 | 27.2 | 16.6 | 18.5 | 17.3 | 16.7 | 15.3 | top |  |
| 8 | Warplate of Burden (278452) | 23.9 |  |  |  | 23.9 | 26.4 | 22.4 | 23.6 | 21.9 | 21.7 | 20.2 | top |  |
| 9 | Convergence Plate (278500) | 18.3 |  |  |  | 18.3 | 24.7 | 16.6 | 24.6 | 21.0 | 23.2 | 21.4 | top |  |
| 10 | Breastplate of Bloodthirst (12757) | 15.1 |  |  |  | 15.1 | 24.2 | 13.7 | 16.2 | 16.1 | 14.6 | 13.2 | top |  |
| 11 | Tunic of the Restless (278449) | 13.1 |  |  |  | 13.1 | 23.9 | 11.7 | 14.4 | 14.2 | 12.6 | 11.1 | top |  |
| 12 | Furbolg Rib Protector (280084) | 10.5 |  |  |  | 10.5 | 22.4 | 9.3 | 12.1 | 11.8 | 10.5 | 9.3 | top |  |
| 13 | Dawn Armor (252483) | 13.2 |  |  |  | 13.2 | 21.9 | 12.4 | 12.6 | 12.8 | 10.8 | 9.4 | top, guide |  |
| 14 | Ritualforged Breastplate (280210) | 13.0 |  |  |  | 13.0 | 21.8 | 11.8 | 15.3 | 13.9 | 14.1 | 13.2 | top |  |
| 15 | Chestguard of Heroism (226872) | 19.4 |  |  | 0.8 | 20.1 | 21.1 | 18.2 | 21.4 | 20.6 | 20.1 | 18.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Breastplate of the Chromatic Flight (12895) | 19.9 |  |  |  | 19.9 | 21.2 | 18.0 | 21.1 | 20.1 | 19.8 | 18.1 | top, guide |  |
| 17 | Burnished Pridescales (280073) | 12.4 |  |  |  | 12.4 | 20.8 | 11.1 | 14.6 | 13.1 | 13.3 | 12.3 | top, guide |  |
| 18 | Wildfang Chainmail (278544) | 12.2 |  |  |  | 12.2 | 20.6 | 11.0 | 13.5 | 13.2 | 12.0 | 10.7 | top |  |
| 19 | Savage Gladiator Chain (11726) | 17.6 |  |  | 0.9 | 18.5 | 20.6 | 17.5 | 19.1 | 17.4 | 17.7 | 16.4 | top, guide |  |
| 20 | Cuirass of the Broken Oath (278275) | 18.6 |  |  |  | 18.6 | 20.6 | 17.4 | 19.0 | 17.8 | 17.3 | 15.7 | top |  |
| 22 | Ironoak Breastplate (278207) | 17.4 |  |  |  | 17.4 | 17.7 | 15.4 | 19.4 | 18.2 | 18.4 | 16.8 | top |  |
| 23 | Onyxia Scale Breastplate (15141) | 17.4 |  |  |  | 17.4 | 19.3 | 16.2 | 18.1 | 16.6 | 16.6 | 15.3 | top |  |
| 25 | Breastplate of Valor (16730) | 15.8 |  |  | 1.1 | 17.0 | 18.6 | 15.6 | 18.7 | 17.3 | 17.5 | 16.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Dreambound Husk (278429) | 16.8 |  |  |  | 16.8 | 17.8 | 15.3 | 17.0 | 17.1 | 16.1 | 14.7 | top |  |
| 28 | Shadowcraft Tunic (16721) | 9.8 |  |  | 0.9 | 10.8 | 17.6 | 9.8 | 11.3 | 11.6 | 10.1 | 9.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Timbermaw Tunic (252484) | 15.3 |  |  |  | 15.3 | 17.5 | 14.7 | 14.8 | 14.0 | 13.6 | 12.7 | top |  |
| 31 | Silithid Queen's Husk (286590) | 15.4 |  |  |  | 15.4 | 16.9 | 14.2 | 17.1 | 15.0 | 15.8 | 14.8 | top |  |
| 32 | Ogre Forged Hauberk (18530) | 14.9 |  |  |  | 14.9 | 16.6 | 14.0 | 15.2 | 14.2 | 13.8 | 12.7 | top |  |
| 33 | Ornate Adamantium Breastplate (15413) | 15.2 |  |  |  | 15.2 | 15.3 | 13.6 | 16.4 | 15.4 | 15.5 | 14.1 | top, guide |  |
| 35 | Lightforge Breastplate (16726) | 14.3 |  |  | 0.3 | 14.7 | 16.0 | 13.4 | 16.4 | 14.4 | 15.3 | 14.3 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Enchanted Thorium Breastplate (12618) | 14.8 |  |  |  | 14.8 | 15.1 | 13.2 | 16.2 | 15.2 | 15.3 | 14.1 | top, guide |  |
| 37 | Kromcrush's Chestplate (18503) | 15.2 |  |  |  | 15.2 | 15.4 | 13.7 | 16.1 | 15.2 | 15.2 | 13.9 | top |  |
| 43 | Imperial Plate Chest (12422) | 12.2 |  |  | 1.3 | 13.4 | 14.7 | 12.3 | 15.0 | 13.6 | 14.2 | 13.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 45 | Beaststalker's Tunic (16674) | 12.7 |  |  | 0.9 | 13.6 | 14.9 | 12.5 | 14.2 | 13.8 | 13.2 | 12.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Defias Enforcer's Chest (287020) | 11.0 |  |  |  | 11.0 | 12.4 | 10.2 | 11.2 | 11.1 | 10.2 | 9.3 | unvalued: set not in the sim |  |
| 92 | Bloodmail Hauberk (14611) | 9.9 |  |  | 1.1 | 11.1 | 10.8 | 10.3 | 11.5 | 10.8 | 11.1 | 10.4 | set partner |  |
| 126 | Stormshroud Armor (15056) | 9.4 |  |  | 0.2 | 9.7 | 9.4 | 9.7 | 8.4 | 7.5 | 8.0 | 7.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 158 | Vest of Elements (16666) | 6.7 |  |  | 0.3 | 7.0 | 7.5 | 6.4 | 8.0 | 7.0 | 7.7 | 7.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 193 | Dragonscale Breastplate (8367) | 6.0 |  |  |  | 6.0 | 6.1 | 5.3 | 6.7 | 5.8 | 6.4 | 5.8 | unvalued: unmodelled use |  |
| 206 | Wildheart Vest (16706) | 4.1 |  |  | 1.1 | 5.2 | 5.6 | 4.8 | 6.1 | 5.6 | 5.8 | 5.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 211 | Dreadmist Robe (16700) | 4.4 |  |  | 0.3 | 4.8 | 5.2 | 4.2 | 6.0 | 5.3 | 5.8 | 5.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 237 | Devout Robe (16690) | 3.3 |  |  | 0.3 | 3.6 | 4.0 | 3.2 | 4.5 | 4.0 | 4.2 | 4.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 248 | Magister's Robes (16688) | 2.8 |  |  | 0.3 | 3.1 | 3.4 | 2.8 | 3.6 | 3.3 | 3.5 | 3.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 290 | Twilight Cultist Robe (20407) | 0.8 |  |  |  | 0.8 | 0.8 | 0.7 | 0.8 | 0.7 | 0.8 | 0.7 | unvalued: set not in the sim |  |

## wrist (43 of 1549 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 7.0 |  |  |  | 7.0 | 18.6 | 6.1 | 8.1 | 8.2 | 6.8 | 5.8 | top |  |
| 2 | Kindred Bands (278499) | 8.4 |  |  |  | 8.4 | 16.5 | 7.5 | 9.3 | 9.3 | 8.2 | 7.2 | top |  |
| 3 | Dream Prison Shackles (278507) | 8.0 |  |  |  | 8.0 | 14.7 | 7.0 | 9.4 | 8.9 | 8.7 | 7.8 | top |  |
| 4 | Bracers of Royal Authority (278549) | 9.6 |  |  |  | 9.6 | 14.4 | 8.8 | 10.9 | 9.9 | 10.1 | 9.5 | top |  |
| 5 | Stillwind's Bindings (278502) | 6.2 |  |  |  | 6.2 | 14.2 | 5.5 | 7.2 | 7.2 | 6.2 | 5.5 | top |  |
| 6 | Battleborn Armbraces (12936) | 6.1 |  |  |  | 6.1 | 13.8 | 5.7 | 6.7 | 5.8 | 5.8 | 5.2 | top, guide |  |
| 7 | Spike Crested Bracers (280061) | 6.2 |  |  |  | 6.2 | 13.3 | 5.5 | 7.6 | 7.0 | 6.8 | 6.3 | top, guide |  |
| 8 | Bearclaw Bracers (278322) | 11.8 |  |  |  | 11.8 | 13.1 | 11.1 | 12.7 | 11.2 | 11.8 | 11.1 | top, current | yes |
| 9 | Gargantuan Wristguards (280010) | 6.5 |  |  |  | 6.5 | 12.9 | 5.7 | 7.9 | 7.3 | 7.1 | 6.6 | top, guide |  |
| 10 | Blackmist Armguards (12966) | 4.5 |  |  |  | 4.5 | 12.2 | 3.9 | 6.0 | 5.4 | 5.3 | 4.8 | top |  |
| 11 | Slashclaw Bracers (13211) | 4.4 |  |  |  | 4.4 | 12.1 | 3.8 | 5.4 | 5.2 | 4.6 | 4.0 | top, guide |  |
| 12 | Bracers of Borrowed Power (280211) | 10.8 |  |  |  | 10.8 | 11.9 | 9.8 | 11.5 | 10.8 | 10.7 | 9.9 | top |  |
| 13 | Berserker Bracers (19578) | 10.6 |  |  |  | 10.6 | 11.8 | 9.8 | 11.3 | 10.6 | 10.6 | 9.9 | top |  |
| 14 | Time-Forgotten Bindings (287041) | 3.9 |  |  |  | 3.9 | 11.4 | 3.2 | 5.5 | 5.0 | 4.8 | 4.3 | top |  |
| 15 | Astral Bindings (278300) | 7.2 |  |  |  | 7.2 | 11.0 | 6.5 | 11.2 | 9.9 | 10.8 | 9.6 | top |  |
| 16 | Vambraces of Bound Spirit (278445) | 9.8 |  |  |  | 9.8 | 9.8 | 8.9 | 10.8 | 11.0 | 10.4 | 9.5 | top |  |
| 17 | Black Court Bindings (279047) | 3.2 |  |  |  | 3.2 | 10.8 | 2.8 | 4.3 | 4.1 | 3.9 | 3.6 | top |  |
| 18 | Bracers of Heroism (226863) | 8.6 |  |  | 0.8 | 9.4 | 10.3 | 8.7 | 10.3 | 9.6 | 9.8 | 9.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 19 | Berserker Bracers (19580) | 9.2 |  |  |  | 9.2 | 10.3 | 8.4 | 9.8 | 9.2 | 9.1 | 8.5 | top |  |
| 20 | Moonwake Bands (278210) | 2.6 |  |  |  | 2.6 | 10.2 | 2.2 | 3.9 | 3.6 | 3.4 | 3.0 | top |  |
| 21 | Vigorsteel Vambraces (13951) | 7.3 |  |  |  | 7.3 | 10.2 | 6.5 | 8.6 | 8.0 | 7.8 | 7.2 | top |  |
| 22 | Wristguards of Heroism (226865) | 8.3 |  |  | 0.8 | 9.2 | 9.7 | 8.3 | 10.1 | 9.5 | 9.5 | 8.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 24 | Forest Stalker's Bracers (19587) | 8.5 |  |  |  | 8.5 | 9.7 | 7.9 | 8.6 | 8.6 | 7.8 | 7.1 | top |  |
| 25 | Vambraces of the Sadist (13400) | 8.6 |  |  |  | 8.6 | 9.5 | 8.2 | 9.1 | 7.8 | 8.4 | 7.8 | top, guide |  |
| 26 | Bracers of Valor (16735) | 7.3 |  |  | 1.1 | 8.5 | 9.1 | 7.8 | 9.3 | 8.8 | 8.8 | 8.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Black Steel Bindings (22205) | 7.8 |  |  |  | 7.8 | 8.7 | 7.2 | 8.4 | 7.9 | 7.8 | 7.3 | top, guide |  |
| 28 | Deepwell Armguards (278657) | 7.0 |  |  |  | 7.0 | 8.4 | 6.0 | 8.2 | 7.3 | 8.6 | 7.9 | top |  |
| 29 | Fel Hardened Bracers (18754) | 7.7 |  |  |  | 7.7 | 8.2 | 7.0 | 8.4 | 7.8 | 8.0 | 7.5 | top |  |
| 30 | Forest Stalker's Bracers (19589) | 7.4 |  |  |  | 7.4 | 8.4 | 6.8 | 7.4 | 7.5 | 6.8 | 6.2 | top |  |
| 31 | Tranquil Wristguards (279256) | 7.3 |  |  |  | 7.3 | 8.3 | 6.7 | 8.4 | 7.6 | 7.9 | 7.5 | top |  |
| 32 | Bracers of Natural Order (278458) | 7.3 |  |  |  | 7.3 | 8.3 | 6.8 | 8.2 | 7.5 | 7.8 | 7.5 | top |  |
| 33 | Gordok Bracers of Power (18533) | 7.4 |  |  |  | 7.4 | 8.3 | 6.8 | 8.1 | 7.3 | 7.7 | 7.2 | top |  |
| 35 | Lightforge Bracers (16722) | 7.0 |  |  | 0.3 | 7.3 | 8.1 | 6.7 | 8.0 | 7.5 | 7.5 | 7.0 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Vambraces of Echoing Stone (279494) | 7.2 |  |  |  | 7.2 | 8.0 | 6.8 | 7.5 | 6.4 | 7.0 | 6.5 | top |  |
| 39 | Bracers of Unending Watch (278978) | 6.0 |  |  |  | 6.0 | 7.6 | 5.0 | 7.1 | 6.3 | 7.8 | 7.2 | top |  |
| 40 | Beaststalker's Bindings (16681) | 6.2 |  |  | 0.9 | 7.1 | 7.8 | 6.5 | 7.2 | 7.2 | 6.7 | 6.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Imperial Plate Bracers (12425) | 5.4 |  |  | 1.3 | 6.7 | 7.2 | 6.2 | 7.3 | 6.8 | 7.0 | 6.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 56 | Shadowcraft Bracers (16710) | 5.2 |  |  | 0.9 | 6.2 | 6.8 | 5.7 | 6.2 | 6.3 | 5.7 | 5.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Bindings of Elements (16671) | 2.9 |  |  | 0.3 | 3.2 | 5.6 | 2.9 | 3.9 | 3.5 | 3.6 | 3.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 169 | Dreadmist Bracers (16703) | 2.1 |  |  | 0.3 | 2.5 | 2.8 | 2.2 | 3.1 | 2.9 | 3.0 | 2.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Wildheart Bracers (16714) | 1.8 |  |  | 1.1 | 2.9 | 3.1 | 2.8 | 3.0 | 2.8 | 2.9 | 2.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Devout Bracers (16697) | 1.6 |  |  | 0.3 | 2.0 | 2.2 | 1.8 | 2.4 | 2.2 | 2.3 | 2.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Magister's Bindings (16683) | 1.4 |  |  | 0.3 | 1.8 | 1.9 | 1.6 | 2.1 | 1.9 | 2.1 | 2.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (46 of 1914 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Great-Horn Gauntlets (278537) | 15.1 |  |  |  | 15.1 | 24.7 | 13.9 | 16.9 | 15.0 | 15.3 | 14.2 | top |  |
| 2 | Gauntlets of Glory (280899) | 14.9 |  |  | 3.5 | 18.4 | 24.6 | 17.1 | 23.6 | 21.1 | 22.4 | 20.6 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Gauntlets of Glory (273945) | 13.0 |  |  | 3.5 | 16.5 | 22.1 | 15.4 | 21.1 | 19.0 | 20.1 | 18.5 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Gloves of Bitter Service (278464) | 9.6 |  |  |  | 9.6 | 20.9 | 8.5 | 13.4 | 12.6 | 12.6 | 11.1 | top |  |
| 5 | Songwood Grasps (278941) | 5.2 |  |  |  | 5.2 | 20.4 | 4.2 | 7.5 | 7.0 | 7.3 | 6.5 | top |  |
| 6 | Talons of the Iron Raven (279503) | 11.8 |  |  |  | 11.8 | 20.1 | 10.8 | 18.8 | 16.4 | 17.9 | 15.8 | top |  |
| 7 | Huntmaster's Gauntlets (278277) | 13.2 |  |  |  | 13.2 | 18.9 | 12.1 | 18.4 | 15.7 | 17.5 | 16.1 | top |  |
| 8 | Legionmaster's Handgrips (278988) | 8.9 |  |  |  | 8.9 | 18.5 | 8.3 | 10.2 | 8.8 | 9.3 | 8.5 | top |  |
| 9 | Voone's Vice Grips (13963) | 6.9 |  |  |  | 6.9 | 18.4 | 6.0 | 8.7 | 8.3 | 7.5 | 6.7 | top, guide |  |
| 10 | Handguards of Glory (280905) | 15.2 |  |  | 1.2 | 16.4 | 16.8 | 14.8 | 17.2 | 16.9 | 16.4 | 15.0 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 11 | Thunderwake Handguards (278510) | 6.3 |  |  |  | 6.3 | 17.1 | 5.5 | 8.5 | 7.8 | 7.5 | 6.9 | top |  |
| 12 | Godhunter Grips (278390) | 11.6 |  |  |  | 11.6 | 16.8 | 10.6 | 12.4 | 12.2 | 11.2 | 10.3 | top |  |
| 13 | Raider Gauntlets (272095) | 14.9 |  |  |  | 14.9 | 16.7 | 13.7 | 15.9 | 14.8 | 14.8 | 13.8 | top |  |
| 14 | Gloves of Stolen Divinity (280209) | 13.8 |  |  |  | 13.8 | 15.6 | 13.1 | 13.8 | 13.2 | 12.6 | 11.4 | top |  |
| 15 | Gauntlets of Heroism (226861) | 12.9 |  |  | 0.8 | 13.8 | 15.2 | 12.9 | 14.7 | 13.0 | 13.8 | 12.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Handguards of Glory (273949) | 13.1 |  |  | 1.2 | 14.3 | 14.7 | 13.0 | 15.1 | 14.7 | 14.3 | 13.2 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 17 | Raider Gauntlets (272096) | 12.7 |  |  |  | 12.7 | 14.2 | 11.7 | 13.5 | 12.6 | 12.6 | 11.8 | top |  |
| 18 | Storm Gauntlets (12632) | 4.0 | 2.6 |  |  | 6.7 | 14.2 | 6.1 | 7.8 | 7.3 | 7.2 | 6.8 | top |  |
| 19 | Suffocating Gauntlets (278418) | 12.7 |  |  |  | 12.7 | 12.4 | 11.3 | 13.7 | 13.7 | 13.9 | 12.4 | top |  |
| 20 | Starbreaker Gauntlets (278496) | 12.2 |  |  |  | 12.2 | 13.8 | 11.6 | 12.9 | 11.4 | 12.1 | 11.4 | top |  |
| 21 | Chillhowl's Dominion (279493) | 13.0 |  |  |  | 13.0 | 13.7 | 11.8 | 13.8 | 12.8 | 12.9 | 12.1 | top |  |
| 23 | Raider Gloves (272099) | 11.8 |  |  |  | 11.8 | 13.4 | 10.9 | 12.1 | 12.2 | 11.0 | 10.0 | top |  |
| 24 | Gemcutter's Grips (278918) | 11.9 |  |  |  | 11.9 | 13.3 | 11.3 | 12.6 | 11.2 | 11.8 | 11.2 | top |  |
| 25 | Octofinger Gauntlets (280086) | 8.2 |  |  |  | 8.2 | 13.3 | 7.3 | 9.2 | 8.7 | 8.6 | 7.8 | guide |  |
| 27 | Heavy Thorium Gauntlets (279264) | 12.9 |  |  |  | 12.9 | 13.0 | 11.7 | 13.2 | 13.0 | 12.7 | 11.6 | top, guide |  |
| 28 | Reiver Claws (13162) | 11.8 |  |  |  | 11.8 | 13.1 | 11.1 | 12.8 | 11.2 | 11.9 | 11.1 | top, guide |  |
| 29 | Handguards of Heroism (226870) | 11.8 |  |  | 0.8 | 12.7 | 12.1 | 11.6 | 13.0 | 12.6 | 12.6 | 11.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 31 | Longwatch Handguards (278205) | 11.7 |  |  |  | 11.7 | 12.8 | 11.1 | 10.8 | 10.5 | 9.6 | 8.5 | top |  |
| 32 | Venomclasp Gauntlets (278938) | 11.6 |  |  |  | 11.6 | 12.6 | 10.7 | 12.7 | 11.0 | 11.8 | 11.0 | top |  |
| 33 | Stronghold Gauntlets (12639) | 11.6 |  |  |  | 11.6 | 11.9 | 10.8 | 12.6 | 12.0 | 11.9 | 10.8 | top, guide |  |
| 34 | Stormshroud Gloves (21278) | 4.3 |  |  | 0.2 | 4.5 | 12.2 | 4.3 | 5.0 | 4.3 | 4.2 | 3.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 35 | Grips of Fading Life (278239) | 11.1 |  |  |  | 11.1 | 12.2 | 10.9 | 9.8 | 8.3 | 9.0 | 8.5 | top |  |
| 36 | Gauntlets of Valor (16737) | 10.2 |  |  | 1.1 | 11.3 | 12.0 | 10.4 | 11.9 | 11.3 | 11.2 | 10.5 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Bloodmail Gauntlets (14615) | 9.2 |  |  | 1.1 | 10.3 | 11.4 | 9.8 | 10.9 | 9.7 | 10.2 | 9.7 | set partner |  |
| 51 | Dreadmist Wraps (16705) | 2.8 |  |  | 0.3 | 3.1 | 10.7 | 2.6 | 4.7 | 4.3 | 4.0 | 3.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Gauntlets of Elements (16672) | 3.1 |  |  | 0.3 | 3.5 | 10.2 | 3.0 | 4.5 | 4.1 | 3.9 | 3.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Imperial Plate Gauntlets (250589) | 7.8 |  |  | 1.3 | 9.1 | 9.9 | 8.4 | 10.2 | 9.2 | 9.6 | 9.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 69 | Shadowcraft Gloves (16712) | 7.5 |  |  | 0.9 | 8.6 | 9.6 | 8.0 | 8.8 | 8.7 | 8.2 | 7.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Lightforge Gauntlets (16724) | 8.2 |  |  | 0.3 | 8.5 | 9.3 | 7.8 | 9.4 | 8.4 | 8.8 | 8.3 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Savage Gladiator Grips (11730) | 7.5 |  |  | 0.9 | 8.3 | 9.2 | 7.7 | 9.1 | 8.7 | 8.5 | 7.9 | set partner |  |
| 98 | Beaststalker's Gloves (16676) | 7.0 |  |  | 0.9 | 8.0 | 8.7 | 7.3 | 8.3 | 8.1 | 7.7 | 7.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Gloves of Holy Might (867) | 4.8 |  |  |  | 4.8 | 5.3 | 4.7 | 4.5 | 3.9 | 4.2 | 3.9 | guide |  |
| 213 | Magister's Gloves (16684) | 2.0 |  |  | 0.3 | 2.4 | 2.6 | 2.1 | 2.9 | 2.6 | 2.8 | 2.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 214 | Devout Gloves (16692) | 2.0 |  |  | 0.3 | 2.4 | 2.6 | 2.1 | 2.9 | 2.6 | 2.8 | 2.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Wildheart Gloves (16717) | 1.2 |  |  | 1.1 | 2.3 | 2.4 | 2.2 | 2.4 | 2.2 | 2.3 | 2.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 255 | Edgemaster's Handguards (14551) | 2.6 |  | -10.2 |  | -7.5 | -3.6 | -7.8 | -3.9 | -5.5 | -4.2 | -5.0 | guide |  |

## waist (41 of 1785 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lover's Guile (278965) | 10.9 |  |  |  | 10.9 | 21.1 | 9.8 | 12.2 | 12.2 | 10.8 | 9.8 | top |  |
| 2 | Shattering Star Girdle (278303) | 14.5 |  |  |  | 14.5 | 19.8 | 13.4 | 16.4 | 14.6 | 15.2 | 14.1 | top | yes |
| 3 | Girdle of the Drowned (278424) | 10.2 |  |  |  | 10.2 | 18.6 | 9.2 | 12.0 | 10.9 | 10.9 | 10.2 | top |  |
| 4 | Warbelt of the Wildlord (279497) | 11.1 |  |  |  | 11.1 | 18.4 | 10.1 | 13.1 | 11.9 | 12.1 | 11.3 | top, current |  |
| 5 | Brigam Girdle (13142) | 9.6 |  |  |  | 9.6 | 17.9 | 8.6 | 11.7 | 10.7 | 10.7 | 9.9 | top, guide |  |
| 6 | Moonsplitter Cord (278308) | 9.6 |  |  |  | 9.6 | 17.9 | 9.0 | 9.3 | 9.2 | 7.9 | 6.9 | top |  |
| 7 | Rootbound Girdle (278240) | 9.3 |  |  |  | 9.3 | 16.7 | 8.1 | 11.0 | 10.5 | 10.2 | 9.2 | top |  |
| 8 | Frost Giant Belt (279517) | 13.8 |  |  |  | 13.8 | 15.5 | 13.1 | 14.7 | 12.9 | 13.7 | 12.8 | top |  |
| 9 | Valiant's Waistguard (272403) | 13.8 |  |  |  | 13.8 | 15.3 | 12.7 | 14.1 | 13.7 | 12.8 | 11.8 | top, guide |  |
| 10 | Wildkeeper's Cord (278204) | 3.9 |  |  |  | 3.9 | 15.2 | 3.2 | 5.7 | 5.3 | 4.9 | 4.4 | top |  |
| 11 | Marksman's Girdle (22232) | 6.8 |  |  |  | 6.8 | 14.7 | 6.1 | 6.9 | 7.2 | 5.8 | 5.0 | top |  |
| 12 | Winterhide Cinch (278616) | 9.6 |  |  |  | 9.6 | 14.3 | 9.1 | 13.5 | 11.2 | 12.8 | 11.6 | top |  |
| 13 | Waistband of Ala'ro (278320) | 6.3 |  |  |  | 6.3 | 14.2 | 5.5 | 8.2 | 7.5 | 7.5 | 6.9 | top |  |
| 14 | Defiler's Plate Girdle (20204) | 11.8 |  |  | 1.0 | 12.8 | 14.2 | 12.2 | 13.5 | 11.9 | 12.7 | 11.9 | top |  |
| 15 | Belt of Fallen Kingdoms (278513) | 12.4 |  |  |  | 12.4 | 12.3 | 11.3 | 13.4 | 13.8 | 12.9 | 11.8 | top |  |
| 16 | Belt of Heroism (226864) | 11.3 |  |  | 0.8 | 12.2 | 13.4 | 11.2 | 13.0 | 12.2 | 12.2 | 11.3 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 17 | Waistguard of Hidden Splendor (278916) | 12.2 |  |  |  | 12.2 | 13.2 | 11.7 | 12.3 | 10.3 | 11.3 | 10.5 | top |  |
| 18 | Waistguard of Heroism (226866) | 11.6 |  |  | 0.8 | 12.3 | 12.8 | 11.2 | 13.1 | 12.7 | 12.4 | 11.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 19 | Cord of Ancient Burden (278497) | 12.7 |  |  |  | 12.7 | 12.8 | 11.4 | 11.9 | 13.1 | 11.1 | 9.7 | top |  |
| 20 | Belt of Faded Steps (278416) | 11.3 |  |  |  | 11.3 | 12.8 | 10.7 | 12.2 | 10.7 | 11.3 | 10.7 | top |  |
| 21 | Waistguard of the Inexorable (278944) | 11.2 |  |  |  | 11.2 | 12.4 | 10.2 | 12.7 | 11.4 | 11.9 | 11.2 | top |  |
| 22 | Handcrafted Mastersmith Girdle (13502) | 11.3 |  |  |  | 11.3 | 12.4 | 10.3 | 12.1 | 11.2 | 11.2 | 10.3 | top, guide |  |
| 23 | Belt of Valor (16736) | 10.7 |  |  | 1.1 | 11.8 | 12.3 | 10.8 | 12.2 | 11.9 | 11.5 | 10.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Omokk's Girth Restrainer (13959) | 10.9 |  |  |  | 10.9 | 12.2 | 10.3 | 11.5 | 10.1 | 10.7 | 10.1 | top, guide |  |
| 25 | Defiler's Lamellar Girdle (20177) | 10.8 |  |  |  | 10.8 | 11.9 | 10.2 | 11.2 | 9.8 | 10.4 | 9.8 | top |  |
| 26 | Lightforge Belt (16723) | 7.2 |  |  | 0.3 | 7.5 | 11.8 | 6.8 | 8.7 | 7.8 | 8.0 | 7.5 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Defiler's Chain Girdle (20150) | 9.6 |  |  | 1.0 | 10.6 | 11.8 | 10.1 | 11.2 | 10.1 | 10.4 | 9.8 | top |  |
| 28 | Officer's Waistguard (250571) | 10.4 |  |  |  | 10.4 | 11.6 | 9.6 | 11.2 | 10.5 | 10.4 | 9.7 | top, guide |  |
| 31 | Bloodmail Belt (14614) | 8.8 |  |  | 1.1 | 10.1 | 11.2 | 9.3 | 10.6 | 10.2 | 9.8 | 9.2 | top |  |
| 35 | Defiler's Leather Girdle (20190) | 8.6 |  |  | 1.0 | 9.6 | 10.8 | 9.2 | 9.9 | 8.9 | 9.2 | 8.8 | set partner |  |
| 43 | Sentinel's Waistguard (250572) | 9.7 |  |  |  | 9.7 | 9.6 | 8.7 | 10.1 | 9.9 | 9.6 | 8.7 | guide |  |
| 56 | Shadowcraft Belt (16713) | 7.5 |  |  | 0.9 | 8.4 | 9.4 | 7.8 | 8.7 | 8.6 | 8.1 | 7.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Imperial Plate Belt (12424) | 7.1 |  |  | 1.3 | 8.3 | 9.2 | 7.8 | 9.3 | 8.5 | 8.8 | 8.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 59 | Girdle of Extracted Answers (276742) | 8.1 |  |  |  | 8.1 | 8.9 | 7.3 | 9.2 | 8.3 | 8.7 | 8.2 | guide |  |
| 76 | Defiler's Mail Girdle (20195) | 6.9 |  |  | 1.0 | 7.9 | 8.6 | 7.5 | 8.3 | 7.2 | 7.8 | 7.2 | set partner |  |
| 79 | Beaststalker's Belt (16680) | 6.8 |  |  | 0.9 | 7.7 | 8.4 | 7.2 | 7.9 | 7.7 | 7.3 | 6.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Cord of Elements (16673) | 4.8 |  |  | 0.3 | 5.2 | 5.7 | 4.8 | 5.7 | 5.0 | 5.5 | 5.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Wildheart Belt (16716) | 2.5 |  |  | 1.1 | 3.7 | 4.0 | 3.4 | 4.3 | 4.0 | 4.2 | 4.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Dreadmist Belt (16702) | 2.5 |  |  | 0.3 | 2.8 | 3.1 | 2.5 | 3.4 | 3.0 | 3.3 | 3.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 204 | Magister's Belt (16685) | 1.7 |  |  | 0.3 | 2.0 | 2.2 | 1.9 | 2.4 | 2.1 | 2.4 | 2.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 214 | Devout Belt (16696) | 1.2 |  |  | 0.3 | 1.6 | 1.7 | 1.4 | 1.9 | 1.7 | 1.8 | 1.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (44 of 2136 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Legplates of Glory (280901) | 20.8 |  |  | 3.5 | 24.3 | 34.5 | 22.4 | 26.8 | 25.4 | 24.8 | 23.1 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Titanic Leggings (22385) | 15.2 |  |  |  | 15.2 | 31.4 | 14.1 | 16.8 | 15.1 | 14.9 | 13.8 | top, guide |  |
| 3 | Mortal King Legguards (278486) | 22.9 |  |  |  | 22.9 | 30.4 | 21.3 | 28.4 | 24.9 | 26.6 | 24.1 | top |  |
| 4 | Legplates of Glory (273944) | 17.8 |  |  | 3.5 | 21.2 | 29.6 | 19.6 | 23.3 | 22.1 | 21.6 | 20.2 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 5 | Outrider's Plate Legguards (22651) | 19.8 |  |  |  | 19.8 | 29.2 | 18.1 | 22.4 | 19.9 | 20.6 | 19.2 | top |  |
| 6 | Legplates of Predatory Instinct (278411) | 15.9 |  |  |  | 15.9 | 28.4 | 14.3 | 18.9 | 17.1 | 17.2 | 16.1 | top |  |
| 7 | Outrider's Chain Leggings (22673) | 17.1 |  |  |  | 17.1 | 26.1 | 15.8 | 17.6 | 17.1 | 15.6 | 13.8 | top |  |
| 8 | Leggings of the White Summit (278319) | 13.9 |  |  |  | 13.9 | 25.4 | 12.8 | 16.6 | 14.9 | 15.1 | 14.0 | top |  |
| 9 | Talusguard Legplates (278920) | 23.7 |  |  |  | 23.7 | 24.6 | 21.9 | 24.8 | 24.0 | 24.9 | 23.5 | top |  |
| 10 | Legplates of Valor (16732) | 19.4 |  |  | 1.1 | 20.6 | 22.6 | 19.2 | 21.7 | 20.5 | 20.9 | 19.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Dusksong Dungarees (278294) | 16.0 |  |  |  | 16.0 | 22.0 | 14.9 | 20.2 | 17.8 | 18.6 | 16.4 | top |  |
| 12 | Legguards of Heroism (226868) | 19.6 |  |  | 0.8 | 20.4 | 21.6 | 18.8 | 21.9 | 20.9 | 21.6 | 20.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 13 | Azerothium Legplates (279265) | 19.8 |  |  |  | 19.8 | 21.9 | 18.1 | 21.4 | 20.1 | 19.9 | 18.4 | top, guide |  |
| 14 | Nightsaber Leggings (279488) | 13.0 |  |  |  | 13.0 | 21.8 | 11.6 | 14.7 | 14.6 | 13.1 | 11.7 | top |  |
| 15 | Prestor's Stride (278553) | 13.1 |  |  |  | 13.1 | 21.6 | 11.7 | 14.4 | 14.2 | 12.8 | 11.4 | top |  |
| 16 | Legguards of Glory (280907) | 18.7 |  |  | 1.2 | 19.9 | 19.7 | 18.2 | 20.9 | 21.2 | 20.2 | 18.4 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 17 | Dreadspun Legwraps (278934) | 8.8 |  |  |  | 8.8 | 20.7 | 8.1 | 10.8 | 9.3 | 9.6 | 8.7 | top |  |
| 18 | Cloudkeeper Legplates (14554) | 17.9 |  |  |  | 17.9 | 19.9 | 16.4 | 19.1 | 18.0 | 17.6 | 16.3 | top |  |
| 19 | Greatbear Legguards (278958) | 15.1 |  |  |  | 15.1 | 19.9 | 13.7 | 19.2 | 18.1 | 18.2 | 16.3 | top |  |
| 20 | Legplates of Heroism (226859) | 16.6 |  |  | 0.8 | 17.4 | 19.2 | 16.0 | 18.4 | 17.1 | 17.2 | 16.1 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 21 | Undertow Legplates (278932) | 17.0 |  |  |  | 17.0 | 18.8 | 16.1 | 17.1 | 14.9 | 15.9 | 14.9 | top |  |
| 22 | Legplates of Vigilance (22328) | 11.9 |  |  |  | 11.9 | 18.4 | 10.3 | 13.2 | 13.1 | 12.2 | 10.7 | guide |  |
| 23 | Handcrafted Mastersmith Leggings (13498) | 13.1 |  |  |  | 13.1 | 18.3 | 12.0 | 17.8 | 15.2 | 16.9 | 15.5 | top, guide |  |
| 24 | Legguards of Glory (273948) | 15.7 |  |  | 1.2 | 16.9 | 16.6 | 15.5 | 17.7 | 18.1 | 17.1 | 15.7 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 26 | Outrider's Leather Pants (22740) | 16.1 |  |  |  | 16.1 | 18.0 | 14.9 | 16.8 | 16.1 | 15.3 | 13.9 | top |  |
| 27 | Legplates of Reinforced Crystal (280024) | 16.1 |  |  |  | 16.1 | 17.9 | 15.0 | 17.8 | 15.6 | 16.6 | 15.5 | top, guide |  |
| 29 | Legguards of Bitter Cold (278611) | 14.8 |  |  |  | 14.8 | 16.8 | 13.9 | 16.1 | 14.2 | 15.1 | 14.2 | top |  |
| 30 | Eldritch Reinforced Legplates (18380) | 15.2 |  |  |  | 15.2 | 16.7 | 14.2 | 16.6 | 14.7 | 15.6 | 14.6 | top |  |
| 35 | Legguards of the Last Stand (278267) | 14.3 |  |  |  | 14.3 | 14.0 | 12.7 | 15.7 | 15.2 | 15.4 | 13.9 | top |  |
| 36 | Blademaster Leggings (12963) | 9.8 |  |  |  | 9.8 | 15.7 | 9.5 | 8.8 | 8.8 | 8.2 | 7.5 | guide |  |
| 37 | Lightforge Legplates (16728) | 13.9 |  |  | 0.3 | 14.2 | 15.7 | 13.1 | 15.3 | 14.2 | 14.2 | 13.3 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Savage Gladiator Leggings (11728) | 12.5 |  |  | 0.9 | 13.4 | 14.9 | 12.3 | 14.3 | 13.8 | 13.2 | 12.2 | set partner |  |
| 48 | Imperial Plate Leggings (12429) | 11.7 |  |  | 1.3 | 13.0 | 14.2 | 11.9 | 14.6 | 13.2 | 13.8 | 13.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 54 | Bloodmail Legguards (14612) | 11.4 |  |  | 1.1 | 12.6 | 13.9 | 11.7 | 13.5 | 12.8 | 12.6 | 11.8 | set partner |  |
| 56 | Defias Enforcer's Legguards (276746) | 6.0 |  |  |  | 6.0 | 13.8 | 5.3 | 6.0 | 6.4 | 5.0 | 4.3 | unvalued: set not in the sim |  |
| 59 | Beaststalker's Pants (16678) | 11.1 |  |  | 0.9 | 12.1 | 13.2 | 11.2 | 11.8 | 11.9 | 10.8 | 9.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Shadowcraft Pants (16709) | 9.4 |  |  | 0.9 | 10.3 | 11.4 | 9.5 | 10.5 | 10.7 | 9.6 | 8.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Krol'dok Warplate Legplates (287013) | 10.3 |  |  |  | 10.3 | 10.4 | 9.2 | 11.2 | 10.7 | 10.7 | 9.7 | unvalued: set not in the sim |  |
| 106 | Magister's Leggings (16687) | 3.0 |  |  | 0.3 | 3.4 | 10.2 | 2.9 | 4.8 | 4.5 | 4.2 | 3.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Stormshroud Pants (15057) | 9.2 |  |  | 0.2 | 9.4 | 9.2 | 9.4 | 8.2 | 7.2 | 7.7 | 7.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 142 | Wildheart Kilt (16719) | 6.5 |  |  | 1.1 | 7.5 | 8.4 | 7.0 | 8.6 | 7.8 | 8.2 | 7.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Kilt of Elements (16668) | 4.9 |  |  | 0.3 | 5.2 | 5.5 | 4.8 | 5.8 | 5.0 | 5.5 | 5.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 206 | Dreadmist Leggings (16699) | 3.6 |  |  | 0.3 | 4.0 | 4.4 | 3.5 | 4.9 | 4.5 | 4.7 | 4.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 222 | Devout Skirt (16694) | 3.0 |  |  | 0.3 | 3.4 | 3.7 | 3.0 | 4.1 | 3.8 | 4.0 | 3.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (43 of 1790 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleboots of Heroism (226857) | 12.1 |  |  | 0.8 | 12.9 | 21.5 | 11.7 | 15.2 | 13.9 | 14.1 | 13.2 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Greaves of Glory (280900) | 16.2 |  |  | 3.5 | 19.8 | 21.5 | 18.6 | 21.0 | 18.9 | 19.9 | 18.9 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Monolith Sabatons (278439) | 13.4 |  |  |  | 13.4 | 20.9 | 12.0 | 14.8 | 13.9 | 13.6 | 12.2 | top |  |
| 4 | Boots of Emerald Lightning (278444) | 10.0 |  |  |  | 10.0 | 19.6 | 8.9 | 11.0 | 10.9 | 9.6 | 8.5 | top |  |
| 5 | Sabatons of Glory (280906) | 14.4 |  |  | 1.2 | 15.7 | 18.9 | 14.2 | 19.5 | 17.9 | 18.7 | 16.9 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 6 | Ashleaf Treads (278409) | 10.2 |  |  |  | 10.2 | 19.4 | 8.9 | 12.2 | 11.9 | 11.2 | 10.2 | top |  |
| 7 | Summitrider Footpads (278274) | 5.0 |  |  |  | 5.0 | 19.4 | 4.2 | 7.5 | 7.0 | 6.4 | 5.8 | top |  |
| 8 | Greaves of Glory (273947) | 14.2 |  |  | 3.5 | 17.8 | 19.2 | 16.9 | 18.6 | 16.9 | 17.7 | 16.8 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 9 | Earthshaker Sabatons (278961) | 12.8 |  |  |  | 12.8 | 19.0 | 11.6 | 18.9 | 15.9 | 18.0 | 16.4 | top |  |
| 10 | Sabatons of Heroism (226871) | 12.0 |  |  | 0.8 | 12.8 | 18.8 | 11.4 | 15.1 | 13.9 | 14.0 | 12.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Bloodmail Boots (14616) | 7.8 |  |  | 1.1 | 8.9 | 17.1 | 8.2 | 10.2 | 9.8 | 9.2 | 8.4 | top |  |
| 12 | Sabatons of Glory (273951) | 12.4 |  |  | 1.2 | 13.6 | 16.6 | 12.3 | 17.1 | 15.6 | 16.4 | 14.8 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 13 | Grovewalker Treads (278211) | 7.8 |  |  |  | 7.8 | 16.0 | 7.2 | 8.0 | 8.2 | 6.8 | 6.1 | top |  |
| 14 | Rootbreaker Boots (278214) | 14.2 |  |  |  | 14.2 | 15.7 | 13.1 | 15.1 | 14.2 | 14.0 | 13.0 | top |  |
| 15 | Direclaw Greaves (278459) | 13.5 |  |  |  | 13.5 | 14.9 | 12.8 | 13.7 | 12.0 | 12.8 | 12.0 | top |  |
| 16 | Windreaver Greaves (13967) | 7.0 |  |  |  | 7.0 | 14.8 | 6.3 | 7.2 | 7.5 | 6.1 | 5.3 | top, guide |  |
| 17 | Pulsewalker Boots (278919) | 13.3 |  |  |  | 13.3 | 14.7 | 12.4 | 13.2 | 12.6 | 11.9 | 10.8 | top |  |
| 18 | Stillwater Striders (278930) | 12.9 |  |  |  | 12.9 | 14.4 | 12.1 | 12.9 | 12.5 | 11.7 | 10.5 | top |  |
| 19 | Defiler's Plate Greaves (20208) | 12.0 |  |  | 1.0 | 13.0 | 14.2 | 11.9 | 13.7 | 12.9 | 12.8 | 11.9 | top |  |
| 20 | Foreststalker Treads (278480) | 12.3 |  |  |  | 12.3 | 13.8 | 11.5 | 12.7 | 12.1 | 11.6 | 10.4 | top |  |
| 21 | Depleted Thorium Sabatons (279263) | 12.0 |  |  |  | 12.0 | 13.3 | 10.9 | 13.7 | 12.2 | 12.9 | 12.2 | top |  |
| 22 | Boots of Valor (16734) | 10.8 |  |  | 1.1 | 12.0 | 12.8 | 10.9 | 13.2 | 12.3 | 12.5 | 11.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Ribsteel Footguards (13259) | 11.8 |  |  |  | 11.8 | 13.1 | 10.7 | 13.1 | 12.1 | 12.1 | 11.2 | top, guide |  |
| 24 | Furbolg Berserker's Boots (287033) | 8.3 |  |  |  | 8.3 | 13.0 | 7.8 | 12.2 | 10.1 | 11.6 | 10.6 | top, guide |  |
| 25 | Drudge Boots (21532) | 11.4 |  |  |  | 11.4 | 12.8 | 10.4 | 12.3 | 12.0 | 11.5 | 10.6 | top |  |
| 26 | Sapphiron's Scale Boots (13070) | 11.3 |  |  |  | 11.3 | 12.6 | 10.3 | 12.2 | 11.4 | 11.4 | 10.6 | top, guide |  |
| 27 | Defiler's Lamellar Greaves (20181) | 11.3 |  |  |  | 11.3 | 12.5 | 10.4 | 11.8 | 11.1 | 10.9 | 10.1 | top |  |
| 30 | Grimy Metal Boots (18521) | 11.8 |  |  |  | 11.8 | 11.6 | 10.8 | 11.8 | 10.9 | 11.3 | 10.6 | top, guide |  |
| 31 | Savage Gladiator Greaves (11731) | 9.6 |  |  | 0.9 | 10.5 | 11.7 | 9.7 | 11.1 | 10.7 | 10.2 | 9.5 | set partner |  |
| 36 | Lightforge Boots (16725) | 9.5 |  |  | 0.3 | 9.8 | 10.8 | 8.9 | 11.3 | 10.1 | 10.7 | 10.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Shadowcraft Boots (16711) | 7.3 |  |  | 0.9 | 8.3 | 11.3 | 7.6 | 8.4 | 8.7 | 7.6 | 6.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Imperial Plate Boots (12426) | 8.5 |  |  | 1.3 | 9.8 | 10.7 | 9.0 | 10.8 | 9.8 | 10.2 | 9.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 45 | Defiler's Leather Boots (20186) | 8.4 |  |  | 1.0 | 9.4 | 10.4 | 8.7 | 10.2 | 9.9 | 9.5 | 8.8 | set partner |  |
| 47 | Defiler's Chain Greaves (20154) | 8.6 |  |  | 1.0 | 9.6 | 10.4 | 8.8 | 10.2 | 9.9 | 9.5 | 8.7 | set partner |  |
| 48 | Defiler's Mail Greaves (20199) | 8.6 |  |  | 1.0 | 9.6 | 10.4 | 8.8 | 10.2 | 9.9 | 9.5 | 8.7 | set partner |  |
| 49 | Beaststalker's Boots (16675) | 8.6 |  |  | 0.9 | 9.6 | 10.4 | 8.8 | 9.6 | 9.6 | 8.8 | 8.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Defias Enforcer's Prowlers (287021) | 6.0 |  |  |  | 6.0 | 6.9 | 5.5 | 7.1 | 6.6 | 6.7 | 6.3 | unvalued: set not in the sim |  |
| 172 | Boots of Elements (16670) | 4.8 |  |  | 0.3 | 5.2 | 5.5 | 4.8 | 5.0 | 4.8 | 4.5 | 4.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Dreadmist Sandals (16704) | 3.7 |  |  | 0.3 | 4.0 | 4.5 | 3.6 | 5.1 | 4.7 | 4.8 | 4.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 193 | Wildheart Boots (16715) | 3.0 |  |  | 1.1 | 4.1 | 4.4 | 3.8 | 4.8 | 4.4 | 4.5 | 4.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 226 | Devout Sandals (16691) | 2.2 |  |  | 0.3 | 2.5 | 2.8 | 2.3 | 3.1 | 2.9 | 3.0 | 2.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 227 | Stormcloth Boots (10039) | 2.4 |  |  |  | 2.4 | 2.6 | 2.1 | 3.0 | 2.7 | 2.9 | 2.6 | unvalued: set not in the sim |  |
| 231 | Magister's Boots (16682) | 2.0 |  |  | 0.3 | 2.4 | 2.6 | 2.1 | 2.8 | 2.5 | 2.7 | 2.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (42 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 6.3 |  |  |  | 6.3 | 18.9 | 5.7 | 7.0 | 7.3 | 5.8 | 5.2 | top |  |
| 2 | Gloomrunner's Ring (278426) | 5.2 |  |  |  | 5.2 | 16.7 | 4.5 | 6.5 | 6.7 | 5.5 | 4.8 | top |  |
| 3 | Don Julio's Band (19325) | 6.0 |  |  |  | 6.0 | 14.1 | 5.6 | 7.0 | 6.3 | 6.2 | 5.6 | top, current |  |
| 4 | Ring of Last Light (278311) | 7.2 |  |  |  | 7.2 | 14.0 | 6.8 | 8.1 | 7.2 | 7.2 | 6.7 | top |  |
| 5 | Warden's Signet of Ferocity (275981) | 5.1 |  |  |  | 5.1 | 13.3 | 4.5 | 6.8 | 6.5 | 6.0 | 5.6 | top |  |
| 6 | Watcher's Signet of Ferocity (275976) | 4.6 |  |  |  | 4.6 | 12.8 | 4.1 | 6.2 | 6.0 | 5.5 | 5.1 | top |  |
| 7 | Cutthroat's Signet (272408) | 4.5 |  |  |  | 4.5 | 12.3 | 4.0 | 5.2 | 5.5 | 4.3 | 3.8 | top, guide |  |
| 8 | Basaltus' Seal (278269) | 11.0 |  |  |  | 11.0 | 11.7 | 10.2 | 11.6 | 11.6 | 11.8 | 11.4 | top | yes |
| 9 | Tracker's Signet of Ferocity (275972) | 3.8 |  |  |  | 3.8 | 11.8 | 3.4 | 5.2 | 5.1 | 4.6 | 4.2 | top |  |
| 10 | Band of the Bound Wyrm (278395) | 1.9 |  |  |  | 1.9 | 11.6 | 1.4 | 3.1 | 3.0 | 2.5 | 2.3 | top |  |
| 11 | Band of the Better Half (284716) | 5.8 |  |  |  | 5.8 | 11.4 | 5.5 | 10.8 | 8.8 | 10.3 | 9.3 | top, current | yes |
| 12 | The Uncertain Circle (278945) | 7.0 |  |  |  | 7.0 | 11.2 | 6.3 | 10.2 | 9.3 | 9.4 | 8.2 | top |  |
| 13 | Initiate's Signet of Ferocity (275968) | 3.4 |  |  |  | 3.4 | 11.2 | 2.9 | 4.7 | 4.5 | 4.0 | 3.8 | top |  |
| 14 | Signet of Darkhallow (278981) | 2.2 |  |  |  | 2.2 | 11.2 | 1.9 | 3.5 | 3.1 | 3.0 | 2.6 | top |  |
| 15 | Blackstone Ring (17713) | 2.6 |  |  |  | 2.6 | 10.4 | 2.4 | 3.8 | 3.7 | 3.2 | 3.0 | top, guide |  |
| 16 | Venomvessel Ring (280015) | 1.9 |  |  |  | 1.9 | 10.2 | 1.5 | 3.4 | 3.2 | 2.8 | 2.5 | top, guide |  |
| 17 | Tarnished Elven Ring (18500) | 2.4 |  |  |  | 2.4 | 9.8 | 2.0 | 2.6 | 3.1 | 2.1 | 1.7 | top |  |
| 18 | Ring of Root and Star (278506) | 5.1 |  |  |  | 5.1 | 9.7 | 4.5 | 9.6 | 8.2 | 9.3 | 8.2 | top |  |
| 19 | Rune Band of Wizardry (22339) | 1.7 |  |  |  | 1.7 | 9.1 | 1.4 | 2.6 | 2.6 | 2.3 | 2.0 | top, guide |  |
| 20 | Warden's Signet of Vigilance (275984) | 4.8 |  |  |  | 4.8 | 8.3 | 4.2 | 8.8 | 7.8 | 8.6 | 7.3 | top, guide |  |
| 21 | Watcher's Signet of Vigilance (275980) | 4.5 |  |  |  | 4.5 | 8.0 | 3.9 | 8.3 | 7.4 | 8.1 | 6.9 | top |  |
| 22 | Tracker's Signet of Vigilance (275975) | 4.0 |  |  |  | 4.0 | 7.5 | 3.5 | 7.8 | 6.8 | 7.6 | 6.5 | top |  |
| 23 | Ring of Violet Diamonds (278921) | 3.2 |  |  |  | 3.2 | 7.7 | 3.1 | 6.7 | 5.3 | 6.5 | 5.8 | top |  |
| 25 | Myrmidon's Signet (2246) | 6.5 |  |  |  | 6.5 | 7.5 | 6.0 | 7.4 | 7.1 | 7.0 | 6.5 | top, guide |  |
| 27 | Nordrassil's Ward (279518) | 6.5 |  |  |  | 6.5 | 6.5 | 5.8 | 7.2 | 7.2 | 6.9 | 6.2 | top |  |
| 28 | Loop of Lingering Echoes (278433) | 6.1 |  |  |  | 6.1 | 7.2 | 6.0 | 5.9 | 5.3 | 5.4 | 5.2 | top |  |
| 29 | Signet of the Soulless Rider (284102) | 2.8 |  |  | 0.2 | 3.0 | 7.1 | 2.8 | 3.4 | 3.2 | 3.0 | 2.9 | set partner |  |
| 30 | Legionnaire's Band (19510) | 6.1 |  |  |  | 6.1 | 7.0 | 5.7 | 6.3 | 6.2 | 5.8 | 5.3 | top |  |
| 31 | Initiate's Signet of Vigilance (275971) | 3.1 |  |  |  | 3.1 | 6.7 | 2.8 | 6.8 | 5.8 | 6.7 | 5.6 | top |  |
| 32 | Nighthunt Signet (278547) | 5.8 |  |  |  | 5.8 | 6.7 | 5.3 | 6.1 | 6.0 | 5.7 | 5.3 | top |  |
| 33 | Painweaver Band (13098) | 5.5 |  |  |  | 5.5 | 6.3 | 5.3 | 5.8 | 5.1 | 5.4 | 5.0 | top, guide |  |
| 34 | Warden's Signet of Brilliance (275982) | 5.5 |  |  |  | 5.5 | 6.3 | 5.3 | 6.0 | 5.1 | 5.6 | 5.2 | top |  |
| 35 | Magma Forged Band (22255) | 5.2 |  |  |  | 5.2 | 6.0 | 4.8 | 5.2 | 5.3 | 4.8 | 4.4 | top |  |
| 36 | Watcher's Signet of Brilliance (275977) | 5.2 |  |  |  | 5.2 | 5.8 | 5.0 | 5.5 | 4.7 | 5.1 | 4.8 | top |  |
| 37 | Band of Flesh (13373) | 4.9 |  |  |  | 4.9 | 5.6 | 4.5 | 5.8 | 5.5 | 5.5 | 5.2 | top, guide |  |
| 38 | Sawyer Family Seal (276333) | 5.0 |  |  |  | 5.0 | 5.6 | 4.8 | 5.7 | 5.5 | 5.8 | 5.8 | top |  |
| 39 | Dragonslayer's Signet (18403) | 5.2 |  |  |  | 5.2 | 5.8 | 5.0 | 5.5 | 4.7 | 5.2 | 4.8 | top |  |
| 40 | Band of the Ogre King (18522) | 4.9 |  |  |  | 4.9 | 5.8 | 4.5 | 5.8 | 5.3 | 5.5 | 5.2 | top, guide |  |
| 41 | Don Mauricio's Band of Domination (22433) | 5.0 |  |  |  | 5.0 | 5.8 | 4.9 | 5.3 | 4.5 | 5.0 | 4.7 | top |  |
| 43 | Legionnaire's Band (19511) | 4.9 |  |  |  | 4.9 | 5.7 | 4.6 | 5.0 | 5.0 | 4.7 | 4.3 | top |  |
| 49 | Ezra's Seal of Authenticity (276396) | 5.0 |  |  |  | 5.0 | 4.8 | 4.6 | 5.2 | 5.2 | 5.0 | 4.7 | top, guide |  |
| 163 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (65 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 12.6 |  |  | 12.6 | 12.6 | 12.6 | 12.6 | 12.6 | 12.6 | 12.6 | top, current | yes |
| 2 | Prism of Duality (278304) | 0.1 | 0.1 |  |  | 0.2 | 8.9 | 0.1 | 1.1 | 1.1 | 0.6 | 0.4 | top |  |
| 3 | Royal Seal of Eldre'Thalas (18466) | 7.8 |  |  |  | 7.8 | 8.4 | 7.5 | 7.9 | 7.8 | 8.6 | 8.6 | top, guide | yes |
| 4 | Smolderweb's Eye (13213) | 0.1 |  |  |  | 0.1 | 7.3 | -0.1 | 0.8 | 0.9 | 0.5 | 0.2 | top, guide |  |
| 5 | Rune of the Guard Captain (19120) | 1.1 |  |  |  | 1.1 | 6.5 | 1.0 | 1.7 | 1.7 | 1.3 | 1.2 | top, guide |  |
| 6 | The Hanging Thread (278939) | 5.0 |  |  |  | 5.0 | 5.8 | 4.7 | 5.8 | 5.0 | 5.3 | 5.0 | top |  |
| 7 | Adaptive Combat Assistant (272437) | 0.7 | 0.8 |  |  | 1.4 | 5.8 | 1.4 | 5.3 | 3.9 | 5.2 | 4.5 | top, current |  |
| 8 | Heart of Wyrmthalak (22321) | 0.1 | 5.0 |  |  | 5.0 | 5.0 | 5.0 | 5.0 | 5.0 | 5.0 | 5.0 | top, guide |  |
| 9 | Darkmoon Card: Maelstrom (19289) | 0.0 | 4.8 |  |  | 4.8 | 4.8 | 4.8 | 4.8 | 4.8 | 4.8 | 4.8 | top, guide |  |
| 10 | Cannonball Runner (13382) | 0.1 |  |  |  | 0.1 | 3.6 | -0.1 | 0.4 | 0.4 | 0.1 | 0.1 | top, guide: unmodelled use |  |
| 11 | Seed of Eternity (278208) | 3.1 |  |  |  | 3.1 | 2.4 | 2.7 | 3.0 | 3.6 | 3.0 | 2.5 | top |  |
| 12 | Blackhand's Breadth (13965) | 3.1 |  |  |  | 3.1 | 3.5 | 3.1 | 2.8 | 2.2 | 2.5 | 2.3 | top, guide |  |
| 13 | Inverted Stopwatch (278975) | 1.8 |  |  |  | 1.8 | 3.3 | 1.4 | 2.2 | 2.0 | 3.4 | 3.0 | top |  |
| 14 | Behemoth Bones (280065) | 2.7 |  |  |  | 2.7 | 3.3 | 2.6 | 2.8 | 2.8 | 2.5 | 2.5 | top, guide |  |
| 15 | Frostwolf Insignia Rank 6 (17909) | 3.2 |  |  |  | 3.2 | 1.0 | 3.2 | 1.6 | 2.3 | 1.9 | 1.8 | top, unvalued: unmodelled use |  |
| 16 | Darkmoon Card: Heroism (19287) | 0.0 | 3.1 |  |  | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | top |  |
| 17 | Hand of Justice (11815) | 0.9 | 1.9 |  |  | 2.9 | 3.1 | 2.9 | 2.9 | 2.9 | 2.9 | 2.9 | top, guide |  |
| 18 | Onyxia Blood Talisman (18406) | 2.1 |  |  |  | 2.1 | 0.8 | 2.0 | 1.3 | 3.1 | 1.6 | 1.1 | top |  |
| 19 | Counterattack Lodestone (18537) | 2.4 |  |  |  | 2.4 | 2.9 | 2.3 | 2.5 | 2.5 | 2.2 | 2.2 | top, guide |  |
| 20 | Defiler's Talisman (20072) | 2.0 |  |  |  | 2.0 | 2.3 | 1.8 | 2.8 | 2.5 | 2.6 | 2.5 | top, unvalued: unmodelled use |  |
| 21 | Scalding Flamehoof (280074) | 2.3 |  |  |  | 2.3 | 2.7 | 2.1 | 2.5 | 2.5 | 2.3 | 2.1 | top, guide |  |
| 22 | Shen'dralar Relic (277559) | 2.1 |  |  |  | 2.1 | 2.2 | 1.9 | 2.6 | 2.3 | 2.5 | 2.3 | top |  |
| 23 | Relentless Raider's Seal (272060) | 2.0 |  |  |  | 2.0 | 2.2 | 1.8 | 2.6 | 2.4 | 2.5 | 2.3 | top |  |
| 24 | Lucky Shovelnose Tuft (280060) | 2.1 |  |  |  | 2.1 | 2.5 | 2.0 | 2.2 | 2.0 | 2.0 | 2.0 | top |  |
| 25 | Vigilance Charm (18370) | 1.9 |  |  |  | 1.9 | 2.3 | 1.9 | 2.0 | 1.9 | 1.9 | 1.9 | top |  |
| 26 | Defiler's Talisman (21115) | 1.6 |  |  |  | 1.6 | 1.9 | 1.4 | 2.3 | 2.1 | 2.2 | 2.0 | top, unvalued: unmodelled use |  |
| 27 | Darkspear Voodoo Seal (272061) | 1.6 |  |  |  | 1.6 | 1.9 | 1.4 | 2.3 | 2.1 | 2.2 | 2.0 | top |  |
| 30 | Defender's Grip Stabilizer (272440) | 1.9 |  |  |  | 1.9 | 0.7 | 1.6 | 0.9 | 2.0 | 1.0 | 0.6 | top, guide |  |
| 31 | Jewel of the Guard Captain (270225) | 1.8 |  |  |  | 1.8 | 2.0 | 1.8 | 1.6 | 1.3 | 1.4 | 1.4 | top |  |
| 34 | Smotts' Compass (4130) | 1.6 |  |  |  | 1.6 | 0.5 | 1.6 | 0.8 | 1.1 | 0.9 | 0.8 | guide |  |
| 35 | Mark of Tyranny (13966) | 1.6 |  |  |  | 1.6 | 0.5 | 1.6 | 0.8 | 1.1 | 0.9 | 0.8 | guide |  |
| 36 | Frostwolf Insignia Rank 3 (17906) | 1.6 |  |  |  | 1.6 | 0.5 | 1.6 | 0.8 | 1.1 | 0.9 | 0.8 | unvalued: unmodelled use |  |
| 37 | Frostwolf Insignia Rank 4 (17907) | 1.6 |  |  |  | 1.6 | 0.5 | 1.6 | 0.8 | 1.1 | 0.9 | 0.8 | unvalued: unmodelled use |  |
| 38 | Frostwolf Insignia Rank 5 (17908) | 1.6 |  |  |  | 1.6 | 0.5 | 1.6 | 0.8 | 1.1 | 0.9 | 0.8 | unvalued: unmodelled use |  |
| 39 | Arena Grand Master (19024) | 1.6 |  |  |  | 1.6 | 0.5 | 1.6 | 0.8 | 1.1 | 0.9 | 0.8 | guide: unmodelled use |  |
| 41 | Ultra-Flash Shadow Reflector (18639) | 1.2 |  |  |  | 1.2 | 1.3 | 1.2 | 1.4 | 0.6 | 1.1 | 0.8 | unvalued: unmodelled use |  |
| 44 | The Lion Horn of Stormwind (14557) | 1.2 |  |  |  | 1.2 | 0.4 | 1.0 | 0.6 | 1.2 | 0.7 | 0.3 | guide |  |
| 46 | Glimmering Mithril Insignia (10418) | 1.1 |  |  |  | 1.1 | 1.1 | 0.9 | 1.1 | 0.9 | 1.0 | 0.9 | unvalued: unmodelled use |  |
| 47 | Force of Will (11810) | 0.6 | 0.5 |  |  | 1.1 | 0.7 | 0.9 | 0.7 | 1.1 | 0.8 | 0.6 | guide |  |
| 64 | Heart of Noxxion (17744) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | 0.1 | 0.2 | 0.2 | 0.1 | unvalued: unmodelled use |  |
| 68 | Hyper-Radiant Flame Reflector (18638) | 0.1 |  |  |  | 0.1 | 0.1 | 0.0 | 0.0 | 0.0 | 0.1 | 0.0 | unvalued: unmodelled use |  |
| 71 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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

## mainhand (43 of 760 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Secare'alas, Edge of Shattering Skies (278461) | 1.4 | 2.5 | -1.4 |  | 2.6 | 12.2 | 2.2 | 4.0 | 3.9 | 3.4 | 3.0 | top |  |
| 2 | Alcor's Sunrazor (14555) | 0.0 | 4.5 |  |  | 4.6 | 4.6 | 4.5 | 4.5 | 4.5 | 4.5 | 4.5 | top, current | yes |
| 3 | Iceblade Hacker (13952) | 0.0 | 35.3 | -31.1 |  | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | top, guide |  |
| 4 | Ironfoe (11684) | 0.0 | 21.4 | -17.2 |  | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | top, guide |  |
| 5 | Stormwraith's Talon (278220) | 5.3 |  | -6.2 |  | -0.9 | 4.0 | -1.2 | 3.3 | 1.6 | 2.8 | 1.6 | top |  |
| 6 | Yjn'raathma, Sword of the Still Wind (278224) | 2.6 |  | -7.7 |  | -5.1 | 3.2 | -5.5 | -4.2 | -4.0 | -4.9 | -5.3 | top |  |
| 7 | Sacred Glade Talwar (278447) | 4.8 |  | -3.7 |  | 1.1 | 1.8 | 0.7 | 1.1 | 1.1 | 0.7 | 0.4 | top |  |
| 8 | Ironwood Blade (279259) | 3.6 |  | -11.4 |  | -7.8 | 0.1 | -8.2 | -6.3 | -6.6 | -7.0 | -7.3 | top, guide |  |
| 9 | Edge of Obsession (278670) | 4.1 |  | -4.5 |  | -0.5 | 0.1 | -0.8 | -0.6 | -0.3 | -0.9 | -1.4 | top |  |
| 10 | Greenhammer (279261) | 3.9 |  | -11.6 |  | -7.8 | 0.0 | -8.3 | -6.6 | -6.5 | -7.3 | -7.8 | top, guide |  |
| 11 | Felstriker (12590) | 0.0 | 4.3 | -4.8 |  | -0.6 | -0.6 | -0.6 | -0.6 | -0.6 | -0.6 | -0.6 | top, guide |  |
| 12 | Amalgamation Splitter (280207) | 4.6 |  | -6.1 |  | -1.5 | -0.9 | -1.9 | -1.4 | -1.2 | -1.9 | -2.3 | top |  |
| 13 | Pip's Skinner (12709) | 1.6 |  | -3.0 |  | -1.4 | -1.1 | -1.5 | -1.4 | -1.4 | -1.5 | -1.5 | top |  |
| 14 | Eskhandar's Right Claw (18203) | 0.0 | 5.5 | -7.6 | 0.7 | -1.4 | -1.4 | -1.4 | -1.4 | -1.4 | -1.4 | -1.4 | top |  |
| 15 | Shadowblade (2163) | 1.2 | 4.5 | -15.8 |  | -10.1 | -2.8 | -10.3 | -9.6 | -9.4 | -10.2 | -10.4 | top |  |
| 16 | Vis'kag the Bloodletter (17075) | 0.0 | 4.3 | -7.7 |  | -3.4 | -3.4 | -3.4 | -3.4 | -3.4 | -3.4 | -3.4 | top |  |
| 17 | Bonescraper (13368) | 2.4 |  | -6.3 |  | -4.0 | -3.4 | -4.0 | -3.9 | -3.9 | -4.0 | -4.0 | top |  |
| 18 | Flurry Axe (871) | 0.0 | 12.8 | -16.4 |  | -3.7 | -3.7 | -3.7 | -3.7 | -3.7 | -3.7 | -3.7 | top |  |
| 19 | Beastbreaker (278222) | 2.6 |  | -7.0 |  | -4.4 | -3.9 | -4.6 | -3.9 | -4.0 | -4.1 | -4.2 | top |  |
| 20 | Dark Whisper Blade (20720) | 1.6 |  | -5.8 |  | -4.3 | -4.1 | -4.5 | -4.0 | -4.2 | -4.1 | -4.1 | top |  |
| 21 | Rumination (278218) | 1.9 |  | -7.2 |  | -5.2 | -4.8 | -5.3 | -5.2 | -5.2 | -5.3 | -5.3 | top |  |
| 22 | Riftbite (278665) | 0.0 |  | -5.0 |  | -5.0 | -5.0 | -5.0 | -5.0 | -5.0 | -5.0 | -5.0 | top |  |
| 23 | Frightalon (14024) | 1.6 |  | -7.0 |  | -5.3 | -5.0 | -5.4 | -5.3 | -5.3 | -5.5 | -5.5 | top |  |
| 24 | Thrash Blade (17705) | 0.0 | 18.9 | -24.1 |  | -5.2 | -5.2 | -5.2 | -5.2 | -5.2 | -5.2 | -5.2 | top, guide |  |
| 25 | Quel'Serrar (18348) | 1.9 | 0.9 | -9.2 |  | -6.5 | -6.2 | -6.7 | -5.8 | -6.0 | -5.8 | -6.0 | guide |  |
| 26 | Scaleguard Scimitar (280022) | 5.5 |  | -12.2 |  | -6.8 | -6.0 | -7.0 | -6.2 | -6.3 | -6.1 | -6.2 | guide |  |
| 30 | Julie's Dagger (6660) | 0.0 |  | -6.6 |  | -6.6 | -6.6 | -6.6 | -6.6 | -6.6 | -6.6 | -6.6 | unvalued: unmodelled chance on hit |  |
| 52 | Talon of Tor'Rel (280012) | 2.1 |  | -12.6 |  | -10.4 | -10.1 | -10.6 | -10.1 | -10.2 | -10.2 | -10.3 | guide |  |
| 57 | Silent Fang (13953) | 0.0 |  | -10.4 |  | -10.4 | -10.4 | -10.4 | -10.4 | -10.4 | -10.4 | -10.4 | unvalued: unmodelled chance on hit |  |
| 63 | Mirah's Song (15806) | 3.7 |  | -15.2 |  | -11.4 | -10.8 | -11.6 | -11.7 | -11.6 | -12.0 | -12.2 | guide |  |
| 65 | Krol Blade (2244) | 5.3 |  | -17.1 |  | -11.8 | -11.1 | -12.0 | -11.8 | -12.6 | -12.2 | -12.5 | guide |  |
| 73 | Cinderedge Crescent (280029) | 4.3 |  | -16.7 |  | -12.4 | -11.7 | -12.7 | -11.9 | -12.3 | -12.2 | -12.5 | guide |  |
| 86 | Dal'Rend's Sacred Charge (12940) | 3.9 |  | -16.9 |  | -13.1 | -12.5 | -13.1 | -13.3 | -13.9 | -13.6 | -13.8 | guide |  |
| 100 | Blade of Senseless Slaughter (284101) | 3.9 |  | -18.2 | 0.2 | -14.2 | -13.5 | -14.4 | -13.9 | -14.1 | -14.2 | -14.4 | set partner |  |
| 109 | Enchanted Azsharite Felbane Dagger (10697) | 1.4 |  | -15.9 |  | -14.5 | -14.2 | -14.6 | -14.4 | -14.4 | -14.6 | -14.6 | unvalued: unmodelled use |  |
| 169 | Hurd Smasher (13198) | 0.0 |  | -18.6 |  | -18.6 | -18.6 | -18.6 | -18.6 | -18.6 | -18.6 | -18.6 | unvalued: unmodelled chance on hit |  |
| 172 | Jang'thraze the Protector (9380) | 0.0 |  | -18.6 |  | -18.6 | -18.6 | -18.6 | -18.6 | -18.6 | -18.6 | -18.6 | unvalued: unmodelled use, chance on hit |  |
| 173 | Jang'thraze the Protector (11086) | 0.0 |  | -18.6 |  | -18.6 | -18.6 | -18.6 | -18.6 | -18.6 | -18.6 | -18.6 | unvalued: unmodelled use, chance on hit |  |
| 186 | Demonfork (12621) | 0.0 |  | -19.8 |  | -19.8 | -19.8 | -19.8 | -19.8 | -19.8 | -19.8 | -19.8 | unvalued: unmodelled chance on hit |  |
| 190 | Fist of Stone (17733) | 1.9 |  | -22.6 |  | -20.8 | -20.5 | -21.1 | -20.1 | -20.4 | -20.2 | -20.4 | unvalued: unmodelled chance on hit |  |
| 194 | Fist of the Damned (10804) | 0.3 |  | -20.6 |  | -20.4 | -20.6 | -20.4 | -20.5 | -20.4 | -20.5 | -20.6 | unvalued: unmodelled chance on hit |  |
| 199 | Serenity (12781) | 0.0 |  | -20.9 |  | -20.9 | -20.9 | -20.9 | -20.9 | -20.9 | -20.9 | -20.9 | unvalued: unmodelled chance on hit |  |
| 209 | Fist of Stone (17943) | 0.4 |  | -22.6 |  | -22.2 | -22.2 | -22.2 | -22.1 | -22.2 | -22.2 | -22.2 | unvalued: unmodelled chance on hit |  |

## offhand (33 of 1097 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 41.9 |  |  |  | 41.9 | 51.1 | 38.2 | 45.1 | 40.6 | 43.4 | 41.1 | top |  |
| 2 | The Immovable Object (19321) | 42.7 |  |  |  | 42.7 | 45.0 | 39.4 | 45.4 | 41.2 | 44.6 | 42.7 | top, current | yes |
| 3 | Evergreen Shield (279262) | 42.5 |  |  |  | 42.5 | 44.9 | 39.3 | 45.0 | 40.1 | 43.5 | 41.1 | top, guide |  |
| 4 | Bulwark of Lost Seasons (278216) | 42.8 |  |  |  | 42.8 | 44.0 | 39.1 | 44.9 | 41.0 | 43.6 | 41.1 | top |  |
| 5 | Barrow Bastion (278992) | 41.7 |  |  |  | 41.7 | 41.8 | 38.2 | 43.1 | 39.8 | 42.1 | 39.7 | top |  |
| 6 | Intricately Runed Shield (18696) | 39.1 |  |  |  | 39.1 | 41.1 | 36.1 | 41.2 | 37.5 | 40.6 | 39.0 | top, guide |  |
| 7 | Observer's Shield (18485) | 32.4 |  |  |  | 32.4 | 41.1 | 29.6 | 35.0 | 31.6 | 33.6 | 31.8 | top, guide |  |
| 8 | Barrier Shield (18499) | 37.4 |  |  |  | 37.4 | 38.3 | 34.5 | 38.7 | 36.0 | 39.2 | 37.1 | top, guide |  |
| 9 | Petrified Bark Shield (18352) | 37.4 |  |  |  | 37.4 | 39.1 | 34.6 | 39.0 | 35.5 | 38.5 | 37.0 | top |  |
| 10 | Avalanchion's Stony Hide (18673) | 36.5 |  |  |  | 36.5 | 38.5 | 33.6 | 39.1 | 35.4 | 38.2 | 36.5 | top, guide |  |
| 11 | Bloodfur Bulwark (280063) | 36.1 |  |  |  | 36.1 | 37.1 | 33.2 | 38.0 | 35.1 | 38.2 | 36.1 | top, guide |  |
| 12 | Dreadguard's Protector (18756) | 36.0 |  |  |  | 36.0 | 38.2 | 33.2 | 38.0 | 34.2 | 36.8 | 35.1 | top, guide |  |
| 13 | Fatebound Buckler (279831) | 35.4 |  |  |  | 35.4 | 37.5 | 32.6 | 37.2 | 34.0 | 36.3 | 34.6 | top |  |
| 14 | Raptorscale Bulwark (280014) | 35.3 |  |  |  | 35.3 | 36.7 | 32.6 | 36.9 | 33.9 | 36.0 | 34.1 | top |  |
| 15 | Sacred Protector (16998) | 34.2 |  |  |  | 34.2 | 36.0 | 31.4 | 36.8 | 33.0 | 35.6 | 33.8 | top |  |
| 16 | Triumphant Shield of the Bear (15687, suffix 1209) | 34.0 |  |  |  | 34.0 | 35.9 | 31.2 | 36.1 | 32.5 | 35.0 | 33.4 | top |  |
| 16 | Triumphant Shield of the Monkey (15687, suffix 614) | 34.2 |  |  |  | 34.2 | 36.0 | 31.4 | 36.0 | 32.9 | 34.8 | 32.9 | top |  |
| 16 | Triumphant Shield of the Tiger (15687, suffix 699) | 34.5 |  |  |  | 34.5 | 36.5 | 31.9 | 35.7 | 32.6 | 34.5 | 32.6 | top |  |
| 17 | Masterwork Shield of the Bear (10271, suffix 1207) | 33.8 |  |  |  | 33.8 | 35.6 | 31.1 | 36.0 | 32.4 | 34.9 | 33.2 | top |  |
| 17 | Masterwork Shield of the Monkey (10271, suffix 612) | 34.0 |  |  |  | 34.0 | 35.9 | 31.3 | 35.8 | 32.7 | 34.5 | 32.6 | top |  |
| 17 | Masterwork Shield of the Tiger (10271, suffix 697) | 34.4 |  |  |  | 34.4 | 36.2 | 31.7 | 35.5 | 32.5 | 34.2 | 32.5 | top |  |
| 18 | Hyperion Shield of the Bear (10367, suffix 1207) | 33.8 |  |  |  | 33.8 | 35.6 | 31.1 | 36.0 | 32.4 | 34.9 | 33.2 | top |  |
| 18 | Hyperion Shield of the Monkey (10367, suffix 612) | 34.0 |  |  |  | 34.0 | 35.9 | 31.3 | 35.8 | 32.7 | 34.5 | 32.6 | top |  |
| 18 | Hyperion Shield of the Tiger (10367, suffix 697) | 34.4 |  |  |  | 34.4 | 36.2 | 31.7 | 35.5 | 32.5 | 34.2 | 32.5 | top |  |
| 19 | Exalted Shield of the Bear (14982, suffix 1207) | 33.8 |  |  |  | 33.8 | 35.6 | 31.1 | 36.0 | 32.4 | 34.9 | 33.2 | top |  |
| 19 | Exalted Shield of the Monkey (14982, suffix 612) | 34.0 |  |  |  | 34.0 | 35.9 | 31.3 | 35.8 | 32.7 | 34.5 | 32.6 | top |  |
| 19 | Exalted Shield of the Tiger (14982, suffix 697) | 34.4 |  |  |  | 34.4 | 36.2 | 31.7 | 35.5 | 32.5 | 34.2 | 32.5 | top |  |
| 20 | Draconian Deflector (12602) | 35.0 |  |  |  | 35.0 | 35.5 | 31.9 | 36.2 | 33.4 | 35.3 | 33.2 | top, guide |  |
| 21 | Darrowshire Strongguard (14002) | 34.5 |  |  |  | 34.5 | 35.5 | 31.6 | 36.2 | 33.0 | 35.2 | 33.3 | top |  |
| 22 | Draconian Aegis of the Legion (22336) | 34.0 |  |  |  | 34.0 | 35.6 | 31.2 | 36.0 | 32.3 | 34.9 | 33.2 | top |  |
| 23 | Skullflame Shield (1168) | 34.0 | 0.1 |  |  | 34.1 | 35.5 | 31.4 | 35.9 | 31.8 | 34.7 | 32.9 | top |  |
| 25 | Mercurial Guard of the Tiger (10158, suffix 697) | 33.8 |  |  |  | 33.8 | 35.7 | 31.2 | 34.9 | 31.9 | 33.6 | 31.9 | top |  |
| 41 | Blackskull Shield (1169) | 28.6 |  |  |  | 28.6 | 33.6 | 26.1 | 33.8 | 29.3 | 32.6 | 30.4 | guide |  |

## ranged (30 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 2.2 |  |  |  | 2.2 | 10.6 | 1.9 | 3.4 | 3.3 | 2.8 | 2.5 | top, current | yes |
| 2 | Wraithfang Knives (278260) | 2.0 |  |  |  | 2.0 | 10.4 | 1.7 | 3.2 | 3.2 | 2.7 | 2.4 | top |  |
| 3 | Satyr's Bow (18323) | 0.4 |  |  |  | 0.4 | 7.7 | 0.2 | 1.1 | 1.1 | 0.7 | 0.5 | top, guide |  |
| 4 | Blackcrow (12651) | 0.8 |  |  |  | 0.8 | 7.3 | 0.6 | 1.2 | 1.4 | 0.8 | 0.6 | top, guide |  |
| 5 | Deep Jungle Rifle (280020) | 2.0 |  |  |  | 2.0 | 6.0 | 1.8 | 2.7 | 2.6 | 2.4 | 2.1 | top, guide |  |
| 6 | Bloodseeker (19107) | 3.1 |  |  |  | 3.1 | 3.6 | 2.9 | 2.9 | 3.0 | 2.6 | 2.5 | top, guide |  |
| 7 | Precisely Calibrated Boomstick (2100) | 3.1 |  |  |  | 3.1 | 3.5 | 3.0 | 2.7 | 2.6 | 2.4 | 2.1 | top, guide |  |
| 8 | Truesight Rifle (280083) | 2.9 |  |  |  | 2.9 | 3.3 | 2.8 | 3.0 | 2.6 | 2.8 | 2.6 | top, guide |  |
| 9 | Eaglehorn Long Bow (13023) | 2.9 |  |  |  | 2.9 | 3.2 | 2.6 | 2.8 | 3.0 | 2.5 | 2.2 | top |  |
| 10 | Ankle Slicers (284587) | 2.5 |  |  |  | 2.5 | 2.9 | 2.2 | 3.0 | 2.9 | 2.9 | 2.8 | top |  |
| 11 | Outrider's Bow (19558) | 2.5 |  |  |  | 2.5 | 2.9 | 2.3 | 3.0 | 3.0 | 2.9 | 2.6 | top |  |
| 12 | Gorewood Bow (16996) | 2.5 |  |  |  | 2.5 | 3.0 | 2.3 | 3.0 | 2.9 | 2.9 | 2.6 | top, guide |  |
| 13 | Archstrike Bow of the Beast (15289, suffix 990031) | 2.6 |  |  |  | 2.6 | 3.0 | 2.4 | 3.0 | 2.9 | 2.8 | 2.5 | top |  |
| 14 | Hawkeye Bow of the Beast (15296, suffix 990031) | 2.6 |  |  |  | 2.6 | 3.0 | 2.4 | 3.0 | 2.9 | 2.8 | 2.5 | top |  |
| 15 | Carapace Spine Crossbow (18738) | 2.6 |  |  |  | 2.6 | 3.0 | 2.4 | 3.0 | 3.0 | 2.8 | 2.5 | top |  |
| 16 | Heartseeking Crossbow (13040) | 2.6 |  |  |  | 2.6 | 3.0 | 2.5 | 2.6 | 2.8 | 2.4 | 2.0 | top |  |
| 17 | Willey's Portable Howitzer (13380) | 2.3 |  |  |  | 2.3 | 2.7 | 2.0 | 2.9 | 2.7 | 2.8 | 2.6 | top |  |
| 18 | Gryphonwing Long Bow (13022) | 2.5 |  |  |  | 2.5 | 2.8 | 2.2 | 2.4 | 2.5 | 2.1 | 1.9 | top |  |
| 19 | Ancient Bone Bow (18680) | 2.4 |  |  |  | 2.4 | 2.7 | 2.2 | 2.0 | 2.4 | 1.8 | 1.6 | top |  |
| 20 | Assassin's Throwing Axe (21135) | 2.4 |  |  |  | 2.4 | 2.7 | 2.2 | 2.0 | 2.4 | 1.8 | 1.6 | top |  |
| 21 | Escape Plan (287026) | 2.4 |  |  |  | 2.4 | 2.7 | 2.2 | 2.0 | 2.4 | 1.8 | 1.6 | top |  |
| 22 | Crystal Slugthrower (20722) | 2.2 |  |  |  | 2.2 | 2.7 | 2.1 | 2.5 | 2.5 | 2.4 | 2.3 | top |  |
| 23 | Guttbuster (13139) | 2.4 |  |  |  | 2.4 | 2.6 | 2.2 | 2.1 | 2.3 | 1.9 | 1.6 | top |  |
| 24 | Burstshot Harquebus (13248) | 2.1 |  |  |  | 2.1 | 2.5 | 1.9 | 2.6 | 2.5 | 2.5 | 2.4 | top |  |
| 25 | Blasthorn Bow of the Bandit (15288, suffix 990192) | 2.2 |  |  |  | 2.2 | 2.5 | 2.0 | 2.5 | 2.5 | 2.4 | 2.1 | top |  |
| 25 | Blasthorn Bow of the Beast (15288, suffix 990159) | 2.2 |  |  |  | 2.2 | 2.6 | 2.0 | 2.5 | 2.5 | 2.4 | 2.2 | top |  |
| 26 | Burnside Rifle of the Beast (15324, suffix 990159) | 2.2 |  |  |  | 2.2 | 2.6 | 2.0 | 2.5 | 2.5 | 2.4 | 2.2 | top |  |
| 27 | Sharpshooter Harquebus of the Beast (15325, suffix 990159) | 2.2 |  |  |  | 2.2 | 2.6 | 2.0 | 2.5 | 2.5 | 2.4 | 2.2 | top |  |
| 28 | Starlight Throwing Knives (278540) | 2.5 |  |  |  | 2.5 | 2.5 | 2.4 | 2.2 | 2.5 | 2.2 | 2.0 | top |  |
| 33 | Abigail's Hope (276332) | 1.9 |  |  |  | 1.9 | 2.3 | 1.8 | 2.4 | 2.2 | 2.2 | 2.1 | top |  |

