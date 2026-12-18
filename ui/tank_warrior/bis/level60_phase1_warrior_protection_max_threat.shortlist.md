# Shortlist: warrior_protection_max_threat

Made 2026-12-17 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `b0a49be7a440421b4b9a`, in 1s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 9.4% (above 8% hit), Defense 312.0 (below 440 Defense), miss+dodge+parry+block 43.5% (below uncrushable).

Final set: hit 8.1% (above 8% hit), Defense 322.0 (below 440 Defense), miss+dodge+parry+block 44.6% (below uncrushable).

Weights per point (the six largest):

- current: Crit 6.1767, Dodge 3.1944, MeleeHaste 2.4309, Parry 1.8330, Expertise 1.1877, BlockValue 0.5092
- below 8% hit: Hit 14.6560, Expertise 8.9507, Crit 6.9262, MeleeHaste 4.4281, Block -1.1036, Dodge 0.9850
- above 8% hit: Crit 6.2815, Dodge 3.1866, Parry 1.9983, MeleeHaste 1.8451, Expertise 1.0845, BlockValue 0.4912
- below 440 Defense: Expertise 8.1416, Crit 5.6080, MeleeHaste 2.9572, Dodge 1.5793, Parry 1.5195, Hit 1.5161
- above 440 Defense: Expertise 5.6600, Crit 4.4738, Parry 3.7411, MeleeHaste 2.6867, Dodge 2.3039, Hit 1.6291
- below uncrushable: Expertise 7.9341, Crit 5.0813, MeleeHaste 4.4355, Parry 1.9275, Dodge 1.9228, Hit 0.6975
- above uncrushable: Expertise 6.6139, Crit 4.6299, MeleeHaste 3.9528, Dodge 1.7288, Parry 1.4037, BlockValue 0.5588

## head (41 of 2022 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 31.3 |  |  |  | 31.3 | 63.3 | 29.4 | 33.8 | 29.5 | 29.8 | 27.3 | top, current | yes |
| 2 | Helm of Glory (280904) | 41.3 |  |  | 7.0 | 48.3 | 54.6 | 45.1 | 51.9 | 46.9 | 50.8 | 47.9 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 3 | Greathelm of the Colossus (278258) | 33.5 |  |  |  | 33.5 | 51.9 | 30.4 | 38.9 | 35.3 | 35.9 | 33.6 | top |  |
| 4 | Thaloruun, Crown of the Wild King (278488) | 38.8 |  |  |  | 38.8 | 51.7 | 36.8 | 46.0 | 41.0 | 42.8 | 38.9 | top |  |
| 5 | Greathelm of Glory (280910) | 35.6 |  |  | 2.5 | 38.0 | 49.0 | 34.3 | 50.3 | 45.3 | 48.3 | 43.6 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 6 | Crown of the Crescent Hunt (278302) | 27.9 |  |  |  | 27.9 | 49.6 | 25.0 | 30.6 | 30.6 | 26.9 | 23.9 | top |  |
| 7 | Stalwart Helm (250599) | 18.7 |  |  |  | 18.7 | 49.2 | 16.7 | 21.9 | 20.0 | 19.2 | 17.9 | top |  |
| 8 | Helm of the Executioner (22411) | 24.7 |  |  |  | 24.7 | 49.0 | 21.9 | 30.5 | 27.7 | 27.6 | 25.5 | top, guide |  |
| 9 | Helm of the Unbreakable (278315) | 33.7 |  |  |  | 33.7 | 46.8 | 30.3 | 47.5 | 41.5 | 45.3 | 40.8 | top |  |
| 10 | Mask of Festering Madness (278237) | 25.1 |  |  |  | 25.1 | 45.7 | 22.8 | 27.6 | 27.6 | 24.2 | 21.7 | top |  |
| 11 | Mask of the Unforgiven (13404) | 15.4 |  |  |  | 15.4 | 44.6 | 13.7 | 18.3 | 17.5 | 15.8 | 13.7 | top, guide |  |
| 12 | Helm of Wrath (16963) | 38.8 |  |  |  | 38.8 | 40.2 | 34.7 | 43.3 | 40.1 | 40.9 | 37.4 | top, unvalued: Battlegear of Wrath: 3 piece bonus not modelled |  |
| 13 | Helm of the Empty Vessel (278432) | 30.2 |  |  |  | 30.2 | 42.5 | 27.5 | 42.2 | 35.8 | 40.0 | 36.7 | top |  |
| 14 | Crown of Heroism (226860) | 35.0 |  |  | 1.6 | 36.6 | 40.5 | 33.9 | 40.7 | 36.1 | 38.2 | 35.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Starsong Circlet (278457) | 12.9 |  |  |  | 12.9 | 40.4 | 11.2 | 17.8 | 16.0 | 16.1 | 14.6 | top |  |
| 16 | Crown of the Blackmaw (278960) | 34.3 |  |  |  | 34.3 | 38.0 | 31.8 | 37.6 | 33.1 | 35.2 | 32.9 | top |  |
| 17 | Faceguard of Heroism (226869) | 32.1 |  |  | 1.6 | 33.7 | 35.2 | 30.3 | 37.3 | 35.3 | 35.5 | 32.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 18 | Roostkeeper's Visage (278273) | 27.3 |  |  |  | 27.3 | 35.3 | 24.5 | 36.2 | 33.5 | 35.0 | 31.5 | top |  |
| 19 | Scarlet Executioner's Guise (284086) | 12.4 |  |  |  | 12.4 | 36.0 | 11.3 | 14.9 | 14.0 | 12.9 | 12.1 | top |  |
| 20 | Outlaw's Collar (279253) | 32.2 |  |  |  | 32.2 | 36.0 | 30.0 | 34.1 | 31.7 | 31.3 | 28.4 | top, guide |  |
| 21 | Helm of Valor (16731) | 29.6 |  |  | 2.3 | 31.9 | 35.1 | 29.1 | 35.6 | 32.9 | 33.4 | 31.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Helm of Narv (2245) | 28.4 |  |  |  | 28.4 | 31.9 | 25.8 | 31.9 | 30.5 | 29.5 | 27.1 | top |  |
| 26 | Vanguard Greathelm (279490) | 28.0 |  |  |  | 28.0 | 28.8 | 24.8 | 31.6 | 29.4 | 30.1 | 27.7 | top |  |
| 27 | Warbear Helm (252485) | 27.3 |  |  |  | 27.3 | 31.1 | 24.8 | 30.9 | 29.3 | 28.9 | 26.8 | top |  |
| 28 | Mask of the Dreadmother (278936) | 29.3 |  |  |  | 29.3 | 31.0 | 26.5 | 30.7 | 31.0 | 28.9 | 26.3 | top |  |
| 29 | Dinofrill Casque (280019) | 27.9 |  |  |  | 27.9 | 30.9 | 25.8 | 29.6 | 27.5 | 27.2 | 24.8 | top |  |
| 30 | Crown of Tyranny (13359) | 27.0 |  |  |  | 27.0 | 30.6 | 25.2 | 30.3 | 27.1 | 28.2 | 26.5 | top |  |
| 31 | Lightforge Helm (16727) | 26.0 |  |  | 0.7 | 26.7 | 29.3 | 24.3 | 29.6 | 27.1 | 27.6 | 25.8 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Enchanted Thorium Helm (12620) | 26.5 |  |  |  | 26.5 | 27.1 | 23.7 | 29.0 | 27.5 | 27.6 | 25.2 | guide |  |
| 41 | Imperial Plate Helm (12427) | 22.0 |  |  | 2.6 | 24.6 | 27.0 | 22.6 | 27.5 | 24.9 | 26.0 | 24.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 42 | Savage Gladiator Helm (11729) | 22.7 |  |  | 1.8 | 24.5 | 27.2 | 22.4 | 27.5 | 26.0 | 25.7 | 23.8 | set partner |  |
| 51 | Beaststalker's Cap (16677) | 21.6 |  |  | 1.9 | 23.5 | 25.7 | 21.4 | 25.1 | 24.4 | 23.2 | 21.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Shadowcraft Cap (16707) | 20.7 |  |  | 1.9 | 22.6 | 25.2 | 20.8 | 24.1 | 23.7 | 22.3 | 20.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Defias Enforcer's Mask (287019) | 15.2 |  |  |  | 15.2 | 25.1 | 13.8 | 25.0 | 21.3 | 23.8 | 21.6 | guide: set not in the sim |  |
| 125 | Coif of Elements (16667) | 13.8 |  |  | 0.7 | 14.5 | 15.9 | 13.2 | 16.5 | 14.8 | 15.6 | 14.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Wildheart Cowl (16720) | 8.8 |  |  | 2.2 | 11.1 | 12.1 | 10.3 | 12.5 | 11.5 | 12.0 | 11.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Dreadmist Mask (16698) | 7.3 |  |  | 0.7 | 7.9 | 8.8 | 7.1 | 9.8 | 8.9 | 9.4 | 8.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Devout Crown (16693) | 6.2 |  |  | 0.7 | 6.9 | 7.6 | 6.1 | 8.5 | 7.7 | 8.2 | 7.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Magister's Crown (16686) | 5.4 |  |  | 0.7 | 6.1 | 6.7 | 5.5 | 7.3 | 6.7 | 7.0 | 6.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Twilight Cultist Cowl (20408) | 1.3 |  |  |  | 1.3 | 1.3 | 1.2 | 1.4 | 1.2 | 1.3 | 1.2 | unvalued: set not in the sim |  |
| 228 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (35 of 532 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 9.2 |  |  |  | 9.2 | 33.6 | 7.9 | 12.0 | 12.3 | 9.8 | 8.4 | top |  |
| 2 | Gorget of Remorse (278475) | 12.6 |  |  |  | 12.6 | 30.4 | 11.5 | 22.9 | 19.2 | 21.6 | 19.4 | top, current | yes |
| 3 | Onyxia Tooth Pendant (18404) | 12.1 |  |  |  | 12.1 | 28.2 | 11.3 | 13.4 | 12.4 | 11.6 | 10.2 | top |  |
| 4 | Locket of Forbidden Love (279498) | 18.2 |  |  |  | 18.2 | 28.1 | 17.5 | 24.9 | 20.8 | 23.2 | 20.4 | top |  |
| 5 | Skywarden Pendant (278298) | 11.0 |  |  |  | 11.0 | 26.8 | 10.1 | 12.0 | 12.0 | 10.1 | 8.8 | top |  |
| 6 | Horn of Ve'han (275736) | 5.0 |  |  |  | 5.0 | 23.4 | 3.9 | 7.3 | 7.8 | 6.1 | 5.0 | top, guide |  |
| 7 | Beads of Ogre Might (22150) | 6.3 |  |  |  | 6.3 | 22.0 | 5.6 | 8.7 | 8.5 | 7.4 | 6.9 | top, guide |  |
| 8 | Star of Mystaria (12103) | 2.6 |  |  |  | 2.6 | 21.7 | 1.8 | 5.2 | 5.0 | 4.0 | 3.4 | top |  |
| 9 | Great Bear's Mark (278323) | 12.7 |  |  |  | 12.7 | 21.2 | 11.4 | 20.9 | 18.3 | 20.2 | 18.0 | top |  |
| 10 | Everstaring Abomination Eye (284097) | 4.5 |  |  |  | 4.5 | 19.7 | 3.6 | 7.5 | 7.1 | 6.4 | 5.7 | top |  |
| 11 | Pendant of Celerity (22340) | 4.6 |  |  |  | 4.6 | 19.6 | 4.0 | 5.3 | 5.9 | 3.9 | 3.2 | top, guide |  |
| 12 | Sentimental Locket (276740) | 4.0 |  |  |  | 4.0 | 19.1 | 3.5 | 5.5 | 4.8 | 4.3 | 3.8 | top |  |
| 13 | Riptide Pendant (278933) | 16.1 |  |  |  | 16.1 | 18.6 | 15.5 | 16.9 | 15.0 | 15.8 | 15.0 | top |  |
| 14 | Nacreous Shell Necklace (22403) | 3.0 |  |  |  | 3.0 | 17.9 | 2.4 | 5.1 | 5.0 | 4.2 | 3.7 | top |  |
| 15 | King's Covenant (278495) | 1.7 |  |  |  | 1.7 | 17.9 | 1.3 | 2.9 | 3.0 | 2.1 | 1.9 | top |  |
| 16 | Amulet of the Darkmoon (19491) | 15.6 |  |  |  | 15.6 | 17.9 | 14.4 | 15.7 | 16.0 | 14.3 | 13.0 | top, guide |  |
| 17 | Eskhandar's Collar (18205) | 13.7 |  |  | 1.4 | 15.0 | 17.2 | 14.5 | 16.1 | 14.5 | 15.1 | 14.2 | top |  |
| 18 | Oath of Elune (278538) | 13.8 |  |  |  | 13.8 | 12.1 | 12.6 | 13.7 | 14.3 | 13.6 | 12.4 | top |  |
| 19 | Seed of Unreason (278271) | 11.9 |  |  |  | 11.9 | 13.9 | 11.8 | 11.5 | 10.4 | 10.5 | 10.1 | top |  |
| 20 | Whisperchain Amulet (278453) | 12.2 |  |  |  | 12.2 | 13.7 | 11.7 | 13.3 | 10.9 | 12.3 | 11.2 | top |  |
| 21 | Artifact Seeker's Pendant (277202) | 11.7 |  |  |  | 11.7 | 13.5 | 10.7 | 13.0 | 12.6 | 12.1 | 11.2 | top |  |
| 22 | Shockseed Amulet (278546) | 11.7 |  |  |  | 11.7 | 13.2 | 11.2 | 12.5 | 10.4 | 11.9 | 11.1 | top |  |
| 23 | Mark of Fordring (15411) | 10.3 |  |  |  | 10.3 | 12.0 | 10.3 | 9.9 | 8.7 | 9.0 | 8.6 | top, guide |  |
| 24 | Conqueror's Medallion (12059) | 9.7 |  |  |  | 9.7 | 11.3 | 9.0 | 10.9 | 10.5 | 10.2 | 9.6 | top |  |
| 25 | Scout's Medallion (19534) | 9.9 |  |  |  | 9.9 | 11.2 | 9.1 | 10.2 | 10.6 | 9.2 | 8.2 | top |  |
| 26 | Woven Ivy Necklace (19159) | 9.6 |  |  |  | 9.6 | 11.1 | 8.8 | 10.4 | 10.3 | 9.6 | 8.8 | top |  |
| 27 | Emberfury Talisman (12929) | 9.2 |  |  |  | 9.2 | 10.4 | 8.9 | 9.6 | 8.1 | 8.9 | 8.2 | top |  |
| 28 | Prismatic Pendant of the Beast (12048, suffix 990309) | 9.0 |  |  |  | 9.0 | 10.4 | 8.2 | 10.1 | 9.9 | 9.4 | 8.7 | top |  |
| 28 | Prismatic Pendant of the Tiger (12048, suffix 697) | 8.7 |  |  |  | 8.7 | 10.1 | 8.2 | 8.1 | 8.4 | 7.3 | 6.8 | top |  |
| 29 | Abyssal War Beads (20695) | 8.2 |  |  |  | 8.2 | 9.6 | 7.4 | 10.2 | 9.5 | 9.6 | 9.1 | top |  |
| 30 | Frostwolf Legionnaire's Pendant (19095) | 7.9 |  |  |  | 7.9 | 9.3 | 7.1 | 9.8 | 9.2 | 9.3 | 8.8 | top |  |
| 31 | Will of the Martyr (17044) | 8.1 |  |  |  | 8.1 | 9.7 | 7.5 | 9.5 | 9.1 | 8.9 | 8.6 | top, guide |  |
| 37 | Verek's Collar (11755) | 8.7 |  |  |  | 8.7 | 6.8 | 8.2 | 7.6 | 8.4 | 7.7 | 7.0 | top |  |
| 62 | Medallion of Grand Marshal Morris (13091) | 5.3 |  |  |  | 5.3 | 3.7 | 4.5 | 4.6 | 6.0 | 4.6 | 3.7 | guide |  |
| 74 | Lei of Lilies (1315) | 3.3 |  |  |  | 3.3 | 3.8 | 2.9 | 4.6 | 4.2 | 4.4 | 4.1 | unvalued: unmodelled use |  |

## shoulder (45 of 1778 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shoulders of Glory (280903) | 33.0 |  |  | 7.0 | 40.0 | 51.0 | 37.1 | 49.5 | 44.6 | 46.9 | 43.3 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Thundercrest Pauldrons (278297) | 36.1 |  |  |  | 36.1 | 46.6 | 32.9 | 44.9 | 41.0 | 42.4 | 38.3 | top |  |
| 3 | Shoulders of Glory (273946) | 28.9 |  |  | 7.0 | 35.9 | 45.7 | 33.4 | 44.4 | 40.1 | 42.1 | 39.0 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Pauldrons of Glory (280909) | 30.0 |  |  | 2.5 | 32.5 | 42.7 | 29.4 | 43.5 | 38.7 | 41.7 | 37.7 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 5 | Spaulders of the King's Hunt (278410) | 20.4 |  |  |  | 20.4 | 38.3 | 18.2 | 23.0 | 22.5 | 20.3 | 18.1 | top |  |
| 6 | Defiler's Plate Spaulders (20212) | 32.5 |  |  | 2.0 | 34.4 | 38.0 | 31.7 | 36.8 | 34.7 | 34.2 | 31.8 | top |  |
| 7 | Pauldrons of Glory (273950) | 25.9 |  |  | 2.5 | 28.4 | 36.1 | 25.7 | 36.9 | 33.1 | 35.4 | 32.1 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 8 | Deepburn Mantle (278946) | 13.3 |  |  |  | 13.3 | 36.6 | 12.2 | 15.9 | 14.2 | 13.9 | 12.7 | top |  |
| 9 | Lightforge Spaulders (16729) | 20.5 |  |  | 0.7 | 21.2 | 36.1 | 19.0 | 24.7 | 22.7 | 22.4 | 20.6 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Drake Root Pauldrons (278394) | 32.3 |  |  |  | 32.3 | 35.6 | 29.6 | 34.3 | 32.1 | 31.7 | 29.4 | top |  |
| 11 | Auroral Epaulets (278607) | 4.8 |  |  |  | 4.8 | 35.6 | 3.8 | 7.6 | 7.4 | 5.7 | 5.0 | top |  |
| 12 | Pauldrons of Zin-Azshari (278526) | 25.0 |  |  |  | 25.0 | 35.1 | 22.8 | 34.3 | 29.1 | 32.6 | 30.0 | top |  |
| 13 | Darkspear Spaulders (272108) | 31.2 |  |  |  | 31.2 | 34.5 | 28.8 | 34.9 | 30.6 | 32.6 | 30.4 | top |  |
| 14 | Defiler's Lamellar Spaulders (20184) | 30.8 |  |  |  | 30.8 | 34.1 | 28.3 | 32.5 | 30.7 | 30.1 | 27.8 | top |  |
| 15 | Pauldrons of the Hollow God (278431) | 11.3 |  |  |  | 11.3 | 33.8 | 9.7 | 14.8 | 13.6 | 12.9 | 11.7 | top |  |
| 16 | Truestrike Shoulders (12927) | 10.0 |  |  |  | 10.0 | 33.2 | 8.7 | 13.6 | 13.0 | 11.7 | 10.7 | top, guide |  |
| 17 | Savage Gladiator Shoulders (277117) | 15.0 |  |  | 1.8 | 16.8 | 33.0 | 15.1 | 20.6 | 19.0 | 18.8 | 17.5 | top, guide |  |
| 18 | Spaulders of Lost Paths (278421) | 16.7 |  |  |  | 16.7 | 32.9 | 14.8 | 19.0 | 19.1 | 16.8 | 14.9 | top |  |
| 19 | Twin Fang Mantle (278660) | 22.1 |  |  |  | 22.1 | 32.4 | 20.2 | 24.3 | 23.5 | 22.2 | 20.5 | top |  |
| 20 | Darkspear Epaulets (272106) | 28.5 |  |  |  | 28.5 | 31.4 | 26.6 | 28.1 | 26.9 | 25.4 | 22.9 | top |  |
| 21 | Mantle of Desire (278968) | 26.6 |  |  |  | 26.6 | 31.2 | 24.4 | 28.1 | 25.3 | 28.0 | 26.5 | top |  |
| 22 | Spaulders of Heroism (226858) | 26.7 |  |  | 1.6 | 28.3 | 31.0 | 25.9 | 30.7 | 28.7 | 28.6 | 26.6 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 23 | Pauldrons of Heroism (226867) | 27.0 |  |  | 1.6 | 28.5 | 30.1 | 26.0 | 30.2 | 28.9 | 28.3 | 26.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 25 | Darkspear Mantle (272107) | 26.2 |  |  |  | 26.2 | 28.5 | 24.1 | 29.3 | 25.4 | 27.4 | 25.4 | top |  |
| 27 | Spaulders of Valor (16733) | 24.7 |  |  | 2.3 | 27.1 | 28.6 | 24.7 | 28.7 | 27.4 | 27.0 | 24.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Defiler's Leather Shoulders (20194) | 23.6 |  |  | 2.0 | 25.6 | 28.6 | 23.6 | 27.1 | 26.5 | 25.0 | 23.2 | top |  |
| 29 | Darkspear Pauldrons (272105) | 25.1 |  |  |  | 25.1 | 28.0 | 23.6 | 24.5 | 23.9 | 22.1 | 19.8 | top |  |
| 31 | Patient Terror Pauldrons (278425) | 24.3 |  |  |  | 24.3 | 26.4 | 22.5 | 26.8 | 23.2 | 25.0 | 23.1 | top |  |
| 33 | Ebonsteel Spaulders (12557) | 23.8 |  |  |  | 23.8 | 25.9 | 21.5 | 26.0 | 23.9 | 24.2 | 22.3 | top, guide |  |
| 34 | Defiler's Mail Pauldrons (20203) | 21.1 |  |  | 2.0 | 23.0 | 25.4 | 21.1 | 25.2 | 23.7 | 23.5 | 22.0 | top |  |
| 35 | Defiler's Chain Pauldrons (20158) | 21.2 |  |  | 2.0 | 23.2 | 25.3 | 21.2 | 24.6 | 23.9 | 22.7 | 20.7 | top |  |
| 36 | Mantle of the Greatstag (278212) | 23.4 |  |  |  | 23.4 | 24.0 | 21.0 | 24.3 | 25.0 | 23.0 | 20.6 | top |  |
| 39 | Spaulders of Containment (287022) | 14.9 |  |  |  | 14.9 | 24.2 | 13.5 | 24.1 | 20.0 | 23.0 | 20.8 | guide |  |
| 51 | Shadowcraft Spaulders (16708) | 15.3 |  |  | 1.9 | 17.3 | 21.8 | 15.9 | 17.4 | 17.8 | 15.7 | 14.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Imperial Plate Shoulders (12428) | 16.1 |  |  | 2.6 | 18.7 | 20.3 | 17.2 | 20.7 | 18.8 | 19.6 | 18.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 64 | Beaststalker's Mantle (16679) | 16.0 |  |  | 1.9 | 17.9 | 19.5 | 16.3 | 19.7 | 18.7 | 18.3 | 16.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Sentinel's Pauldrons (250577) | 18.1 |  |  |  | 18.1 | 17.6 | 16.1 | 18.7 | 18.5 | 17.9 | 16.1 | guide |  |
| 94 | Stormshroud Shoulders (15058) | 16.0 |  |  | 0.5 | 16.5 | 15.7 | 15.8 | 16.0 | 14.7 | 15.4 | 14.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 96 | Defias Enforcer's Shoulderpads (276741) | 14.2 |  |  |  | 14.2 | 16.3 | 13.3 | 15.9 | 14.4 | 14.8 | 14.0 | unvalued: set not in the sim |  |
| 111 | Pauldrons of Elements (16669) | 12.3 |  |  | 0.7 | 12.9 | 14.1 | 11.8 | 15.1 | 13.3 | 14.4 | 13.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Wildheart Spaulders (16718) | 6.0 |  |  | 2.2 | 8.2 | 8.8 | 7.6 | 9.5 | 8.7 | 9.1 | 8.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Dreadmist Mantle (16701) | 6.6 |  |  | 0.7 | 7.3 | 8.1 | 6.5 | 9.0 | 8.2 | 8.6 | 8.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | Magister's Mantle (16689) | 3.8 |  |  | 0.7 | 4.4 | 4.8 | 4.0 | 5.2 | 4.7 | 5.0 | 4.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 205 | Devout Mantle (16695) | 2.9 |  |  | 0.7 | 3.6 | 3.8 | 3.2 | 4.1 | 3.7 | 3.9 | 3.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 226 | Twilight Cultist Mantle (20406) | 1.2 |  |  |  | 1.2 | 1.2 | 1.1 | 1.3 | 1.1 | 1.2 | 1.1 | unvalued: set not in the sim |  |

## back (31 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 12.5 |  |  |  | 12.5 | 32.8 | 11.0 | 14.4 | 15.0 | 12.1 | 10.5 | top |  |
| 2 | Cloak of the Unerring (278412) | 14.6 |  |  |  | 14.6 | 31.3 | 13.2 | 17.2 | 16.6 | 15.3 | 14.1 | top, current | yes |
| 3 | Eskhandar's Pelt (18204) | 13.2 |  |  | 1.4 | 14.6 | 31.0 | 13.8 | 16.8 | 15.2 | 15.0 | 13.8 | top |  |
| 4 | Regent's Veil (278550) | 12.2 |  |  |  | 12.2 | 27.5 | 10.5 | 15.6 | 15.2 | 14.2 | 12.8 | top |  |
| 5 | Cloak of the Verdant Conclave (278446) | 12.3 |  |  |  | 12.3 | 24.6 | 11.1 | 23.7 | 20.1 | 23.0 | 20.0 | top |  |
| 6 | Howler's Furs (272414) | 8.2 |  |  |  | 8.2 | 24.1 | 7.3 | 10.8 | 10.4 | 9.4 | 8.7 | top, guide |  |
| 7 | Stalwart Cloak (272415) | 7.4 |  |  |  | 7.4 | 22.7 | 6.2 | 10.7 | 9.8 | 9.4 | 8.4 | top, guide |  |
| 8 | Astral Veil (278539) | 5.7 |  |  |  | 5.7 | 22.3 | 4.7 | 8.3 | 7.8 | 7.1 | 6.5 | top |  |
| 9 | Decayer's Drape (278270) | 5.2 |  |  |  | 5.2 | 20.3 | 4.6 | 7.4 | 6.4 | 6.7 | 6.0 | top |  |
| 10 | Drape of the Black Thorn (278215) | 16.3 |  |  |  | 16.3 | 18.8 | 15.6 | 17.7 | 15.8 | 16.5 | 15.5 | top |  |
| 11 | Arcanoweave Cloak (272411) | 2.0 |  |  |  | 2.0 | 16.7 | 1.6 | 3.2 | 3.2 | 2.4 | 2.1 | top |  |
| 12 | Shroud of Bygone Thrones (278514) | 14.1 |  |  |  | 14.1 | 16.2 | 13.0 | 15.1 | 14.8 | 14.0 | 12.9 | top |  |
| 13 | Cloak of Flames (3475) | 1.2 |  |  |  | 1.2 | 15.7 | 0.8 | 2.6 | 2.6 | 1.7 | 1.3 | top |  |
| 14 | Pale Moon Cloak (18734) | 9.7 |  |  |  | 9.7 | 15.4 | 8.8 | 11.9 | 10.3 | 10.9 | 10.0 | top |  |
| 15 | Stoneskin Gargoyle Cape (13397) | 12.8 |  |  |  | 12.8 | 14.5 | 11.7 | 14.3 | 13.6 | 13.3 | 12.3 | top, guide |  |
| 16 | Phantom Commander Cloak (278259) | 12.8 |  |  |  | 12.8 | 14.4 | 11.9 | 11.4 | 12.5 | 10.0 | 8.9 | top |  |
| 17 | Cloak of the Tidemistress (276737) | 6.4 |  |  |  | 6.4 | 14.4 | 5.5 | 8.9 | 8.1 | 8.0 | 7.3 | top, guide |  |
| 18 | Deathguard's Cloak (20068) | 12.3 |  |  |  | 12.3 | 14.3 | 11.4 | 13.6 | 13.2 | 12.6 | 11.9 | top |  |
| 19 | Shifting Cloak (18511) | 14.3 |  |  |  | 14.3 | 13.5 | 13.4 | 12.7 | 13.8 | 11.9 | 10.6 | top, guide |  |
| 20 | Fel Cape (279269) | 12.6 |  |  |  | 12.6 | 14.1 | 11.9 | 14.1 | 12.1 | 13.1 | 12.1 | top, guide |  |
| 21 | Chromatic Cloak (18509) | 12.1 |  |  |  | 12.1 | 13.4 | 11.5 | 12.9 | 10.3 | 11.8 | 10.6 | top |  |
| 23 | Predator's Shroud (287044) | 11.3 |  |  |  | 11.3 | 12.9 | 10.2 | 12.6 | 12.3 | 11.6 | 10.7 | top |  |
| 24 | Phantasmal Cloak (18689) | 10.7 |  |  |  | 10.7 | 12.2 | 9.8 | 12.3 | 11.2 | 11.6 | 11.0 | top |  |
| 25 | Shadow Prowler's Cloak (22269) | 11.0 |  |  |  | 11.0 | 12.3 | 10.0 | 11.1 | 11.5 | 10.0 | 9.0 | top, guide |  |
| 26 | Cape of the Black Baron (13340) | 10.7 |  |  |  | 10.7 | 12.2 | 10.1 | 9.9 | 10.6 | 8.8 | 8.0 | top |  |
| 27 | Shroud of Domination (22337) | 10.2 |  |  |  | 10.2 | 11.9 | 9.5 | 11.4 | 10.5 | 10.8 | 10.4 | top |  |
| 28 | Horseman's Unyielding Shroud (284100) | 9.5 |  |  | 0.4 | 9.9 | 11.6 | 9.2 | 11.8 | 11.1 | 11.1 | 10.6 | top |  |
| 29 | The Emperor's New Cape (11930) | 9.7 |  |  |  | 9.7 | 11.0 | 8.7 | 11.3 | 10.9 | 10.5 | 9.5 | top |  |
| 30 | Cloak of Wild Majesty (280205) | 7.9 |  |  |  | 7.9 | 10.5 | 6.7 | 9.7 | 8.8 | 10.9 | 10.1 | top |  |
| 32 | Armswake Cloak (13203) | 8.4 |  |  |  | 8.4 | 9.8 | 7.6 | 10.5 | 9.7 | 9.9 | 9.3 | top |  |
| 60 | Redoubt Cloak (18495) | 8.0 |  |  |  | 8.0 | 7.4 | 6.9 | 8.9 | 9.3 | 8.6 | 7.5 | guide |  |

## chest (44 of 2472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Glory (280902) | 35.5 |  |  | 7.0 | 42.5 | 86.2 | 38.6 | 61.0 | 53.1 | 57.0 | 51.9 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Dynastic Breastplate (279486) | 41.0 |  |  |  | 41.0 | 64.1 | 37.9 | 45.7 | 40.4 | 41.7 | 38.7 | top |  |
| 3 | Scarletfang Vest (278935) | 22.6 |  |  |  | 22.6 | 62.2 | 20.3 | 30.8 | 29.7 | 26.6 | 22.5 | top |  |
| 4 | Chestguard of Glory (280908) | 41.3 |  |  | 2.5 | 43.8 | 61.4 | 39.3 | 48.4 | 46.3 | 45.0 | 41.2 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 5 | Breastplate of Heroism (226862) | 36.8 |  |  | 1.6 | 38.3 | 56.7 | 34.8 | 43.2 | 40.3 | 39.6 | 36.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Warden's Resolve (278979) | 52.4 |  |  |  | 52.4 | 55.1 | 48.1 | 56.0 | 53.2 | 55.0 | 52.0 | top |  |
| 7 | Vest of the Lightless Sky (278509) | 35.3 |  |  |  | 35.3 | 54.5 | 33.2 | 37.0 | 34.6 | 33.4 | 30.6 | top |  |
| 8 | Warplate of Burden (278452) | 47.7 |  |  |  | 47.7 | 52.9 | 44.8 | 47.2 | 43.7 | 43.4 | 40.4 | top |  |
| 9 | Convergence Plate (278500) | 36.6 |  |  |  | 36.6 | 49.4 | 33.3 | 49.2 | 42.0 | 46.5 | 42.7 | top |  |
| 10 | Breastplate of Bloodthirst (12757) | 30.1 |  |  |  | 30.1 | 48.5 | 27.4 | 32.5 | 32.3 | 29.1 | 26.4 | top |  |
| 11 | Tunic of the Restless (278449) | 26.1 |  |  |  | 26.1 | 47.7 | 23.4 | 28.8 | 28.4 | 25.1 | 22.1 | top |  |
| 12 | Furbolg Rib Protector (280084) | 21.0 |  |  |  | 21.0 | 44.7 | 18.6 | 24.1 | 23.7 | 21.0 | 18.6 | top |  |
| 13 | Dawn Armor (252483) | 26.5 |  |  |  | 26.5 | 43.8 | 24.8 | 25.1 | 25.5 | 21.6 | 18.8 | top, guide |  |
| 14 | Ritualforged Breastplate (280210) | 26.0 |  |  |  | 26.0 | 43.6 | 23.5 | 30.6 | 27.8 | 28.2 | 26.5 | top |  |
| 15 | Chestguard of Heroism (226872) | 38.7 |  |  | 1.6 | 40.3 | 42.2 | 36.5 | 42.8 | 41.2 | 40.2 | 36.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Breastplate of the Chromatic Flight (12895) | 39.7 |  |  |  | 39.7 | 42.5 | 36.0 | 42.3 | 40.3 | 39.5 | 36.3 | top, guide |  |
| 17 | Burnished Pridescales (280073) | 24.8 |  |  |  | 24.8 | 41.6 | 22.2 | 29.2 | 26.2 | 26.6 | 24.7 | top, guide |  |
| 18 | Wildfang Chainmail (278544) | 24.5 |  |  |  | 24.5 | 41.3 | 22.0 | 27.0 | 26.3 | 24.0 | 21.4 | top |  |
| 19 | Savage Gladiator Chain (11726) | 35.2 |  |  | 1.8 | 37.0 | 41.2 | 35.0 | 38.2 | 34.9 | 35.4 | 32.8 | top, guide |  |
| 20 | Cuirass of the Broken Oath (278275) | 37.3 |  |  |  | 37.3 | 41.1 | 34.9 | 38.0 | 35.5 | 34.6 | 31.4 | top |  |
| 22 | Ironoak Breastplate (278207) | 34.7 |  |  |  | 34.7 | 35.4 | 30.8 | 38.7 | 36.4 | 36.7 | 33.5 | top |  |
| 23 | Onyxia Scale Breastplate (15141) | 34.9 |  |  |  | 34.9 | 38.6 | 32.5 | 36.1 | 33.1 | 33.3 | 30.7 | top |  |
| 25 | Breastplate of Valor (16730) | 31.7 |  |  | 2.3 | 34.0 | 37.2 | 31.1 | 37.4 | 34.6 | 35.0 | 32.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Dreambound Husk (278429) | 33.5 |  |  |  | 33.5 | 35.5 | 30.6 | 34.0 | 34.3 | 32.1 | 29.4 | top |  |
| 28 | Shadowcraft Tunic (16721) | 19.5 |  |  | 1.9 | 21.5 | 35.2 | 19.5 | 22.7 | 23.1 | 20.2 | 18.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Timbermaw Tunic (252484) | 30.7 |  |  |  | 30.7 | 35.0 | 29.4 | 29.6 | 28.0 | 27.1 | 25.3 | top |  |
| 31 | Silithid Queen's Husk (286590) | 30.8 |  |  |  | 30.8 | 33.8 | 28.4 | 34.1 | 30.0 | 31.7 | 29.5 | top |  |
| 32 | Ogre Forged Hauberk (18530) | 29.9 |  |  |  | 29.9 | 33.2 | 28.0 | 30.3 | 28.3 | 27.7 | 25.3 | top |  |
| 33 | Ornate Adamantium Breastplate (15413) | 30.4 |  |  |  | 30.4 | 30.6 | 27.1 | 32.7 | 30.8 | 31.0 | 28.2 | top, guide |  |
| 35 | Lightforge Breastplate (16726) | 28.6 |  |  | 0.7 | 29.3 | 32.0 | 26.9 | 32.7 | 28.9 | 30.6 | 28.6 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Enchanted Thorium Breastplate (12618) | 29.5 |  |  |  | 29.5 | 30.2 | 26.4 | 32.4 | 30.4 | 30.7 | 28.1 | top, guide |  |
| 37 | Kromcrush's Chestplate (18503) | 30.5 |  |  |  | 30.5 | 30.9 | 27.4 | 32.1 | 30.3 | 30.4 | 27.8 | top |  |
| 43 | Imperial Plate Chest (12422) | 24.4 |  |  | 2.6 | 26.9 | 29.4 | 24.7 | 30.0 | 27.1 | 28.3 | 26.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 45 | Beaststalker's Tunic (16674) | 25.3 |  |  | 1.9 | 27.2 | 29.9 | 25.0 | 28.5 | 27.6 | 26.3 | 24.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Defias Enforcer's Chest (287020) | 22.0 |  |  |  | 22.0 | 24.8 | 20.3 | 22.3 | 22.2 | 20.4 | 18.7 | unvalued: set not in the sim |  |
| 92 | Bloodmail Hauberk (14611) | 19.9 |  |  | 2.3 | 22.2 | 21.7 | 20.6 | 23.0 | 21.7 | 22.2 | 20.9 | set partner |  |
| 126 | Stormshroud Armor (15056) | 18.9 |  |  | 0.5 | 19.4 | 18.8 | 19.3 | 16.9 | 14.9 | 15.9 | 14.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 158 | Vest of Elements (16666) | 13.4 |  |  | 0.7 | 14.1 | 15.1 | 12.8 | 15.9 | 14.0 | 15.3 | 14.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 193 | Dragonscale Breastplate (8367) | 11.9 |  |  |  | 11.9 | 12.2 | 10.7 | 13.4 | 11.5 | 12.8 | 11.6 | unvalued: unmodelled use |  |
| 206 | Wildheart Vest (16706) | 8.2 |  |  | 2.2 | 10.4 | 11.2 | 9.5 | 12.2 | 11.2 | 11.7 | 11.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 211 | Dreadmist Robe (16700) | 8.8 |  |  | 0.7 | 9.5 | 10.5 | 8.5 | 12.0 | 10.6 | 11.7 | 10.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 237 | Devout Robe (16690) | 6.6 |  |  | 0.7 | 7.2 | 8.0 | 6.5 | 8.9 | 8.1 | 8.5 | 8.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 248 | Magister's Robes (16688) | 5.5 |  |  | 0.7 | 6.2 | 6.8 | 5.6 | 7.3 | 6.6 | 7.0 | 6.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 290 | Twilight Cultist Robe (20407) | 1.6 |  |  |  | 1.6 | 1.6 | 1.4 | 1.7 | 1.4 | 1.6 | 1.4 | unvalued: set not in the sim |  |

## wrist (43 of 1549 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 13.9 |  |  |  | 13.9 | 37.2 | 12.2 | 16.1 | 16.5 | 13.5 | 11.7 | top |  |
| 2 | Kindred Bands (278499) | 16.8 |  |  |  | 16.8 | 33.0 | 15.0 | 18.7 | 18.7 | 16.3 | 14.5 | top |  |
| 3 | Dream Prison Shackles (278507) | 16.0 |  |  |  | 16.0 | 29.3 | 14.0 | 18.9 | 17.9 | 17.3 | 15.7 | top |  |
| 4 | Bracers of Royal Authority (278549) | 19.2 |  |  |  | 19.2 | 28.9 | 17.6 | 21.9 | 19.9 | 20.2 | 19.0 | top |  |
| 5 | Stillwind's Bindings (278502) | 12.4 |  |  |  | 12.4 | 28.3 | 11.0 | 14.3 | 14.5 | 12.4 | 10.9 | top |  |
| 6 | Battleborn Armbraces (12936) | 12.2 |  |  |  | 12.2 | 27.6 | 11.4 | 13.4 | 11.5 | 11.6 | 10.4 | top, guide |  |
| 7 | Spike Crested Bracers (280061) | 12.3 |  |  |  | 12.3 | 26.7 | 10.9 | 15.2 | 14.1 | 13.6 | 12.6 | top, guide |  |
| 8 | Bearclaw Bracers (278322) | 23.5 |  |  |  | 23.5 | 26.2 | 22.1 | 25.4 | 22.3 | 23.7 | 22.2 | top, current | yes |
| 9 | Gargantuan Wristguards (280010) | 12.9 |  |  |  | 12.9 | 25.9 | 11.4 | 15.8 | 14.6 | 14.2 | 13.2 | top, guide |  |
| 10 | Blackmist Armguards (12966) | 8.9 |  |  |  | 8.9 | 24.5 | 7.7 | 12.1 | 10.8 | 10.6 | 9.6 | top |  |
| 11 | Slashclaw Bracers (13211) | 8.8 |  |  |  | 8.8 | 24.1 | 7.6 | 10.8 | 10.5 | 9.2 | 8.1 | top, guide |  |
| 12 | Bracers of Borrowed Power (280211) | 21.5 |  |  |  | 21.5 | 23.9 | 19.7 | 23.0 | 21.5 | 21.4 | 19.9 | top |  |
| 13 | Berserker Bracers (19578) | 21.2 |  |  |  | 21.2 | 23.7 | 19.5 | 22.7 | 21.2 | 21.1 | 19.8 | top |  |
| 14 | Time-Forgotten Bindings (287041) | 7.7 |  |  |  | 7.7 | 22.9 | 6.5 | 10.9 | 10.0 | 9.5 | 8.6 | top |  |
| 15 | Astral Bindings (278300) | 14.5 |  |  |  | 14.5 | 22.0 | 13.0 | 22.3 | 19.8 | 21.5 | 19.1 | top |  |
| 16 | Vambraces of Bound Spirit (278445) | 19.6 |  |  |  | 19.6 | 19.7 | 17.8 | 21.7 | 22.0 | 20.9 | 19.0 | top |  |
| 17 | Black Court Bindings (279047) | 6.4 |  |  |  | 6.4 | 21.7 | 5.5 | 8.7 | 8.2 | 7.7 | 7.2 | top |  |
| 18 | Bracers of Heroism (226863) | 17.2 |  |  | 1.6 | 18.8 | 20.7 | 17.3 | 20.7 | 19.2 | 19.5 | 18.3 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 19 | Berserker Bracers (19580) | 18.3 |  |  |  | 18.3 | 20.6 | 16.9 | 19.5 | 18.3 | 18.2 | 17.0 | top |  |
| 20 | Moonwake Bands (278210) | 5.3 |  |  |  | 5.3 | 20.4 | 4.4 | 7.7 | 7.3 | 6.7 | 6.1 | top |  |
| 21 | Vigorsteel Vambraces (13951) | 14.6 |  |  |  | 14.6 | 20.3 | 13.0 | 17.1 | 15.9 | 15.7 | 14.3 | top |  |
| 22 | Wristguards of Heroism (226865) | 16.7 |  |  | 1.6 | 18.3 | 19.4 | 16.6 | 20.1 | 19.0 | 19.0 | 17.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 24 | Forest Stalker's Bracers (19587) | 17.0 |  |  |  | 17.0 | 19.4 | 15.8 | 17.1 | 17.2 | 15.5 | 14.2 | top |  |
| 25 | Vambraces of the Sadist (13400) | 17.2 |  |  |  | 17.2 | 19.0 | 16.3 | 18.1 | 15.6 | 16.8 | 15.6 | top, guide |  |
| 26 | Bracers of Valor (16735) | 14.7 |  |  | 2.3 | 17.0 | 18.1 | 15.5 | 18.6 | 17.6 | 17.7 | 16.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Black Steel Bindings (22205) | 15.7 |  |  |  | 15.7 | 17.4 | 14.3 | 16.9 | 15.8 | 15.7 | 14.6 | top, guide |  |
| 28 | Deepwell Armguards (278657) | 13.9 |  |  |  | 13.9 | 16.8 | 12.1 | 16.4 | 14.6 | 17.1 | 15.8 | top |  |
| 29 | Fel Hardened Bracers (18754) | 15.4 |  |  |  | 15.4 | 16.4 | 13.9 | 16.9 | 15.7 | 16.0 | 14.9 | top |  |
| 30 | Forest Stalker's Bracers (19589) | 14.8 |  |  |  | 14.8 | 16.8 | 13.7 | 14.8 | 15.0 | 13.5 | 12.3 | top |  |
| 31 | Tranquil Wristguards (279256) | 14.6 |  |  |  | 14.6 | 16.6 | 13.4 | 16.8 | 15.2 | 15.8 | 15.0 | top |  |
| 32 | Bracers of Natural Order (278458) | 14.7 |  |  |  | 14.7 | 16.7 | 13.5 | 16.5 | 15.0 | 15.7 | 14.9 | top |  |
| 33 | Gordok Bracers of Power (18533) | 14.8 |  |  |  | 14.8 | 16.6 | 13.7 | 16.2 | 14.6 | 15.3 | 14.5 | top |  |
| 35 | Lightforge Bracers (16722) | 14.0 |  |  | 0.7 | 14.7 | 16.2 | 13.4 | 16.0 | 14.9 | 15.0 | 14.0 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Vambraces of Echoing Stone (279494) | 14.4 |  |  |  | 14.4 | 15.9 | 13.7 | 14.9 | 12.8 | 13.9 | 13.0 | top |  |
| 39 | Bracers of Unending Watch (278978) | 11.9 |  |  |  | 11.9 | 15.2 | 10.1 | 14.2 | 12.7 | 15.6 | 14.3 | top |  |
| 40 | Beaststalker's Bindings (16681) | 12.3 |  |  | 1.9 | 14.2 | 15.5 | 13.1 | 14.5 | 14.5 | 13.3 | 12.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Imperial Plate Bracers (12425) | 10.8 |  |  | 2.6 | 13.4 | 14.5 | 12.4 | 14.7 | 13.5 | 14.0 | 13.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 56 | Shadowcraft Bracers (16710) | 10.4 |  |  | 1.9 | 12.3 | 13.5 | 11.4 | 12.3 | 12.6 | 11.3 | 10.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Bindings of Elements (16671) | 5.7 |  |  | 0.7 | 6.4 | 11.2 | 5.7 | 7.8 | 7.1 | 7.2 | 6.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 169 | Dreadmist Bracers (16703) | 4.3 |  |  | 0.7 | 5.0 | 5.6 | 4.5 | 6.3 | 5.7 | 6.0 | 5.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Wildheart Bracers (16714) | 3.6 |  |  | 2.2 | 5.8 | 6.2 | 5.6 | 5.9 | 5.6 | 5.7 | 5.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Devout Bracers (16697) | 3.3 |  |  | 0.7 | 4.0 | 4.4 | 3.6 | 4.8 | 4.4 | 4.6 | 4.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Magister's Bindings (16683) | 2.9 |  |  | 0.7 | 3.6 | 3.9 | 3.3 | 4.3 | 3.7 | 4.3 | 4.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (46 of 1914 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Great-Horn Gauntlets (278537) | 30.1 |  |  |  | 30.1 | 49.4 | 27.8 | 33.7 | 30.0 | 30.7 | 28.5 | top |  |
| 2 | Gauntlets of Glory (280899) | 29.9 |  |  | 7.0 | 36.9 | 49.1 | 34.3 | 47.1 | 42.3 | 44.7 | 41.1 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Gauntlets of Glory (273945) | 26.0 |  |  | 7.0 | 33.0 | 44.1 | 30.8 | 42.3 | 38.0 | 40.3 | 37.0 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Gloves of Bitter Service (278464) | 19.2 |  |  |  | 19.2 | 41.7 | 17.0 | 26.9 | 25.2 | 25.1 | 22.2 | top |  |
| 5 | Songwood Grasps (278941) | 10.5 |  |  |  | 10.5 | 40.9 | 8.5 | 15.1 | 14.1 | 14.6 | 13.1 | top |  |
| 6 | Talons of the Iron Raven (279503) | 23.5 |  |  |  | 23.5 | 40.3 | 21.5 | 37.5 | 32.8 | 35.8 | 31.5 | top |  |
| 7 | Huntmaster's Gauntlets (278277) | 26.5 |  |  |  | 26.5 | 37.9 | 24.2 | 36.9 | 31.3 | 35.0 | 32.2 | top |  |
| 8 | Legionmaster's Handgrips (278988) | 17.9 |  |  |  | 17.9 | 37.0 | 16.6 | 20.5 | 17.7 | 18.7 | 17.0 | top |  |
| 9 | Voone's Vice Grips (13963) | 13.8 |  |  |  | 13.8 | 36.8 | 11.9 | 17.4 | 16.7 | 15.0 | 13.3 | top, guide |  |
| 10 | Handguards of Glory (280905) | 30.3 |  |  | 2.5 | 32.8 | 33.6 | 29.7 | 34.4 | 33.7 | 32.7 | 30.0 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 11 | Thunderwake Handguards (278510) | 12.7 |  |  |  | 12.7 | 34.2 | 10.9 | 17.0 | 15.6 | 15.1 | 13.8 | top |  |
| 12 | Godhunter Grips (278390) | 23.1 |  |  |  | 23.1 | 33.6 | 21.2 | 24.8 | 24.4 | 22.5 | 20.7 | top |  |
| 13 | Raider Gauntlets (272095) | 29.8 |  |  |  | 29.8 | 33.4 | 27.4 | 31.8 | 29.7 | 29.6 | 27.7 | top |  |
| 14 | Gloves of Stolen Divinity (280209) | 27.6 |  |  |  | 27.6 | 31.2 | 26.1 | 27.5 | 26.3 | 25.1 | 22.9 | top |  |
| 15 | Gauntlets of Heroism (226861) | 25.9 |  |  | 1.6 | 27.5 | 30.5 | 25.9 | 29.4 | 26.0 | 27.5 | 25.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Handguards of Glory (273949) | 26.1 |  |  | 2.5 | 28.6 | 29.4 | 26.0 | 30.1 | 29.3 | 28.6 | 26.3 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 17 | Raider Gauntlets (272096) | 25.4 |  |  |  | 25.4 | 28.4 | 23.4 | 27.0 | 25.2 | 25.1 | 23.5 | top |  |
| 18 | Storm Gauntlets (12632) | 8.0 | 5.3 |  |  | 13.3 | 28.4 | 12.2 | 15.6 | 14.7 | 14.3 | 13.6 | top |  |
| 19 | Suffocating Gauntlets (278418) | 25.3 |  |  |  | 25.3 | 24.8 | 22.6 | 27.4 | 27.3 | 27.9 | 24.9 | top |  |
| 20 | Starbreaker Gauntlets (278496) | 24.5 |  |  |  | 24.5 | 27.7 | 23.2 | 25.9 | 22.8 | 24.1 | 22.8 | top |  |
| 21 | Chillhowl's Dominion (279493) | 26.0 |  |  |  | 26.0 | 27.4 | 23.7 | 27.5 | 25.7 | 25.9 | 24.2 | top |  |
| 23 | Raider Gloves (272099) | 23.7 |  |  |  | 23.7 | 26.8 | 21.8 | 24.1 | 24.3 | 22.0 | 20.0 | top |  |
| 24 | Gemcutter's Grips (278918) | 23.9 |  |  |  | 23.9 | 26.7 | 22.6 | 25.1 | 22.5 | 23.7 | 22.3 | top |  |
| 25 | Octofinger Gauntlets (280086) | 16.3 |  |  |  | 16.3 | 26.7 | 14.6 | 18.3 | 17.3 | 17.1 | 15.5 | guide |  |
| 27 | Heavy Thorium Gauntlets (279264) | 25.9 |  |  |  | 25.9 | 26.0 | 23.3 | 26.5 | 26.0 | 25.3 | 23.1 | top, guide |  |
| 28 | Reiver Claws (13162) | 23.6 |  |  |  | 23.6 | 26.1 | 22.1 | 25.6 | 22.3 | 23.9 | 22.2 | top, guide |  |
| 29 | Handguards of Heroism (226870) | 23.7 |  |  | 1.6 | 25.3 | 24.1 | 23.2 | 26.0 | 25.2 | 25.2 | 23.3 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 31 | Longwatch Handguards (278205) | 23.4 |  |  |  | 23.4 | 25.7 | 22.2 | 21.5 | 21.0 | 19.1 | 17.0 | top |  |
| 32 | Venomclasp Gauntlets (278938) | 23.1 |  |  |  | 23.1 | 25.1 | 21.3 | 25.4 | 22.0 | 23.7 | 22.0 | top |  |
| 33 | Stronghold Gauntlets (12639) | 23.1 |  |  |  | 23.1 | 23.8 | 21.7 | 25.1 | 24.0 | 23.8 | 21.6 | top, guide |  |
| 34 | Stormshroud Gloves (21278) | 8.6 |  |  | 0.5 | 9.1 | 24.4 | 8.7 | 10.1 | 8.7 | 8.5 | 7.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 35 | Grips of Fading Life (278239) | 22.1 |  |  |  | 22.1 | 24.4 | 21.8 | 19.6 | 16.7 | 18.0 | 17.0 | top |  |
| 36 | Gauntlets of Valor (16737) | 20.4 |  |  | 2.3 | 22.7 | 24.0 | 20.9 | 23.8 | 22.6 | 22.5 | 21.0 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Bloodmail Gauntlets (14615) | 18.4 |  |  | 2.3 | 20.7 | 22.9 | 19.7 | 21.8 | 19.3 | 20.5 | 19.3 | set partner |  |
| 51 | Dreadmist Wraps (16705) | 5.6 |  |  | 0.7 | 6.3 | 21.4 | 5.3 | 9.3 | 8.7 | 8.1 | 7.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Gauntlets of Elements (16672) | 6.3 |  |  | 0.7 | 7.0 | 20.4 | 6.1 | 8.9 | 8.2 | 7.8 | 7.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Imperial Plate Gauntlets (250589) | 15.6 |  |  | 2.6 | 18.2 | 19.8 | 16.8 | 20.3 | 18.4 | 19.2 | 18.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 69 | Shadowcraft Gloves (16712) | 15.1 |  |  | 1.9 | 17.1 | 19.1 | 15.9 | 17.7 | 17.4 | 16.4 | 15.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Lightforge Gauntlets (16724) | 16.4 |  |  | 0.7 | 17.0 | 18.7 | 15.6 | 18.8 | 16.9 | 17.7 | 16.7 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Savage Gladiator Grips (11730) | 14.9 |  |  | 1.8 | 16.7 | 18.4 | 15.3 | 18.2 | 17.4 | 17.0 | 15.8 | set partner |  |
| 98 | Beaststalker's Gloves (16676) | 14.0 |  |  | 1.9 | 15.9 | 17.3 | 14.6 | 16.6 | 16.2 | 15.3 | 14.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Gloves of Holy Might (867) | 9.5 |  |  |  | 9.5 | 10.7 | 9.4 | 9.1 | 7.7 | 8.3 | 7.8 | guide |  |
| 213 | Magister's Gloves (16684) | 4.1 |  |  | 0.7 | 4.8 | 5.3 | 4.3 | 5.8 | 5.3 | 5.6 | 5.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 214 | Devout Gloves (16692) | 4.0 |  |  | 0.7 | 4.7 | 5.2 | 4.2 | 5.7 | 5.2 | 5.5 | 5.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Wildheart Gloves (16717) | 2.4 |  |  | 2.2 | 4.6 | 4.7 | 4.4 | 4.7 | 4.4 | 4.6 | 4.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 255 | Edgemaster's Handguards (14551) | 5.3 |  | -20.4 |  | -15.1 | -7.2 | -15.6 | -7.8 | -10.9 | -8.4 | -10.0 | guide |  |

## waist (41 of 1785 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lover's Guile (278965) | 21.8 |  |  |  | 21.8 | 42.1 | 19.7 | 24.4 | 24.3 | 21.6 | 19.5 | top |  |
| 2 | Shattering Star Girdle (278303) | 29.0 |  |  |  | 29.0 | 39.6 | 26.8 | 32.8 | 29.1 | 30.4 | 28.2 | top | yes |
| 3 | Girdle of the Drowned (278424) | 20.4 |  |  |  | 20.4 | 37.1 | 18.3 | 24.0 | 21.9 | 21.9 | 20.5 | top |  |
| 4 | Warbelt of the Wildlord (279497) | 22.2 |  |  |  | 22.2 | 36.9 | 20.2 | 26.1 | 23.9 | 24.1 | 22.7 | top, current |  |
| 5 | Brigam Girdle (13142) | 19.2 |  |  |  | 19.2 | 35.8 | 17.1 | 23.4 | 21.3 | 21.3 | 19.8 | top, guide |  |
| 6 | Moonsplitter Cord (278308) | 19.2 |  |  |  | 19.2 | 35.8 | 18.0 | 18.6 | 18.5 | 15.8 | 13.8 | top |  |
| 7 | Rootbound Girdle (278240) | 18.7 |  |  |  | 18.7 | 33.4 | 16.2 | 22.0 | 21.0 | 20.3 | 18.4 | top |  |
| 8 | Frost Giant Belt (279517) | 27.7 |  |  |  | 27.7 | 31.0 | 26.1 | 29.3 | 25.8 | 27.3 | 25.7 | top |  |
| 9 | Valiant's Waistguard (272403) | 27.6 |  |  |  | 27.6 | 30.6 | 25.4 | 28.1 | 27.3 | 25.7 | 23.5 | top, guide |  |
| 10 | Wildkeeper's Cord (278204) | 7.8 |  |  |  | 7.8 | 30.4 | 6.5 | 11.4 | 10.7 | 9.8 | 8.8 | top |  |
| 11 | Marksman's Girdle (22232) | 13.6 |  |  |  | 13.6 | 29.3 | 12.2 | 13.8 | 14.5 | 11.6 | 10.0 | top |  |
| 12 | Winterhide Cinch (278616) | 19.2 |  |  |  | 19.2 | 28.7 | 18.2 | 27.0 | 22.3 | 25.5 | 23.1 | top |  |
| 13 | Waistband of Ala'ro (278320) | 12.7 |  |  |  | 12.7 | 28.4 | 11.0 | 16.5 | 15.0 | 14.9 | 13.8 | top |  |
| 14 | Defiler's Plate Girdle (20204) | 23.7 |  |  | 2.0 | 25.6 | 28.3 | 24.3 | 27.0 | 23.9 | 25.3 | 23.8 | top |  |
| 15 | Belt of Fallen Kingdoms (278513) | 24.9 |  |  |  | 24.9 | 24.7 | 22.7 | 26.8 | 27.7 | 25.9 | 23.5 | top |  |
| 16 | Belt of Heroism (226864) | 22.7 |  |  | 1.6 | 24.3 | 26.8 | 22.4 | 26.0 | 24.4 | 24.3 | 22.7 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 17 | Waistguard of Hidden Splendor (278916) | 24.4 |  |  |  | 24.4 | 26.5 | 23.4 | 24.6 | 20.7 | 22.7 | 21.0 | top |  |
| 18 | Waistguard of Heroism (226866) | 23.1 |  |  | 1.6 | 24.7 | 25.7 | 22.4 | 26.2 | 25.4 | 24.8 | 22.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 19 | Cord of Ancient Burden (278497) | 25.3 |  |  |  | 25.3 | 25.7 | 22.9 | 23.8 | 26.1 | 22.1 | 19.3 | top |  |
| 20 | Belt of Faded Steps (278416) | 22.6 |  |  |  | 22.6 | 25.5 | 21.4 | 24.3 | 21.4 | 22.7 | 21.3 | top |  |
| 21 | Waistguard of the Inexorable (278944) | 22.4 |  |  |  | 22.4 | 24.9 | 20.5 | 25.4 | 22.8 | 23.9 | 22.5 | top |  |
| 22 | Handcrafted Mastersmith Girdle (13502) | 22.7 |  |  |  | 22.7 | 24.8 | 20.7 | 24.1 | 22.3 | 22.3 | 20.6 | top, guide |  |
| 23 | Belt of Valor (16736) | 21.3 |  |  | 2.3 | 23.6 | 24.6 | 21.6 | 24.3 | 23.8 | 23.0 | 21.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Omokk's Girth Restrainer (13959) | 21.9 |  |  |  | 21.9 | 24.3 | 20.6 | 23.0 | 20.1 | 21.4 | 20.1 | top, guide |  |
| 25 | Defiler's Lamellar Girdle (20177) | 21.6 |  |  |  | 21.6 | 23.9 | 20.4 | 22.4 | 19.5 | 20.8 | 19.5 | top |  |
| 26 | Lightforge Belt (16723) | 14.4 |  |  | 0.7 | 15.0 | 23.7 | 13.6 | 17.3 | 15.7 | 16.0 | 15.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Defiler's Chain Girdle (20150) | 19.2 |  |  | 2.0 | 21.1 | 23.7 | 20.2 | 22.3 | 20.1 | 20.8 | 19.7 | top |  |
| 28 | Officer's Waistguard (250571) | 20.8 |  |  |  | 20.8 | 23.2 | 19.1 | 22.4 | 21.0 | 20.8 | 19.3 | top, guide |  |
| 31 | Bloodmail Belt (14614) | 17.7 |  |  | 2.3 | 20.1 | 22.3 | 18.6 | 21.1 | 20.3 | 19.6 | 18.3 | top |  |
| 35 | Defiler's Leather Girdle (20190) | 17.2 |  |  | 2.0 | 19.1 | 21.5 | 18.4 | 19.8 | 17.9 | 18.5 | 17.5 | set partner |  |
| 43 | Sentinel's Waistguard (250572) | 19.3 |  |  |  | 19.3 | 19.2 | 17.3 | 20.1 | 19.8 | 19.2 | 17.4 | guide |  |
| 56 | Shadowcraft Belt (16713) | 14.9 |  |  | 1.9 | 16.8 | 18.8 | 15.6 | 17.4 | 17.2 | 16.1 | 15.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Imperial Plate Belt (12424) | 14.2 |  |  | 2.6 | 16.7 | 18.3 | 15.5 | 18.6 | 17.0 | 17.7 | 16.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 59 | Girdle of Extracted Answers (276742) | 16.1 |  |  |  | 16.1 | 17.9 | 14.6 | 18.5 | 16.6 | 17.4 | 16.4 | guide |  |
| 76 | Defiler's Mail Girdle (20195) | 13.8 |  |  | 2.0 | 15.8 | 17.1 | 15.0 | 16.7 | 14.5 | 15.6 | 14.5 | set partner |  |
| 79 | Beaststalker's Belt (16680) | 13.5 |  |  | 1.9 | 15.4 | 16.9 | 14.3 | 15.8 | 15.3 | 14.7 | 13.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Cord of Elements (16673) | 9.6 |  |  | 0.7 | 10.3 | 11.4 | 9.6 | 11.4 | 10.1 | 10.9 | 10.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Wildheart Belt (16716) | 5.1 |  |  | 2.2 | 7.4 | 7.9 | 6.8 | 8.6 | 7.9 | 8.3 | 7.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Dreadmist Belt (16702) | 4.9 |  |  | 0.7 | 5.6 | 6.2 | 5.0 | 6.8 | 6.1 | 6.6 | 6.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 204 | Magister's Belt (16685) | 3.4 |  |  | 0.7 | 4.1 | 4.5 | 3.8 | 4.8 | 4.3 | 4.7 | 4.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 214 | Devout Belt (16696) | 2.5 |  |  | 0.7 | 3.2 | 3.4 | 2.9 | 3.7 | 3.4 | 3.6 | 3.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (44 of 2136 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Legplates of Glory (280901) | 41.6 |  |  | 7.0 | 48.6 | 68.9 | 44.7 | 53.6 | 50.7 | 49.6 | 46.3 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Titanic Leggings (22385) | 30.4 |  |  |  | 30.4 | 62.7 | 28.2 | 33.6 | 30.1 | 29.9 | 27.7 | top, guide |  |
| 3 | Mortal King Legguards (278486) | 45.8 |  |  |  | 45.8 | 60.7 | 42.6 | 56.8 | 49.7 | 53.1 | 48.3 | top |  |
| 4 | Legplates of Glory (273944) | 35.5 |  |  | 7.0 | 42.4 | 59.2 | 39.1 | 46.6 | 44.2 | 43.2 | 40.4 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 5 | Outrider's Plate Legguards (22651) | 39.5 |  |  |  | 39.5 | 58.5 | 36.3 | 44.8 | 39.9 | 41.2 | 38.4 | top |  |
| 6 | Legplates of Predatory Instinct (278411) | 31.9 |  |  |  | 31.9 | 56.9 | 28.6 | 37.7 | 34.2 | 34.4 | 32.1 | top |  |
| 7 | Outrider's Chain Leggings (22673) | 34.2 |  |  |  | 34.2 | 52.3 | 31.6 | 35.1 | 34.2 | 31.1 | 27.7 | top |  |
| 8 | Leggings of the White Summit (278319) | 27.9 |  |  |  | 27.9 | 50.7 | 25.7 | 33.1 | 29.8 | 30.2 | 28.0 | top |  |
| 9 | Talusguard Legplates (278920) | 47.4 |  |  |  | 47.4 | 49.2 | 43.7 | 49.5 | 48.0 | 49.8 | 47.0 | top |  |
| 10 | Legplates of Valor (16732) | 38.9 |  |  | 2.3 | 41.2 | 45.3 | 38.4 | 43.4 | 41.0 | 41.8 | 39.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Dusksong Dungarees (278294) | 32.0 |  |  |  | 32.0 | 44.0 | 29.9 | 40.5 | 35.5 | 37.2 | 32.7 | top |  |
| 12 | Legguards of Heroism (226868) | 39.3 |  |  | 1.6 | 40.9 | 43.2 | 37.6 | 43.9 | 41.7 | 43.1 | 40.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 13 | Azerothium Legplates (279265) | 39.5 |  |  |  | 39.5 | 43.9 | 36.1 | 42.8 | 40.1 | 39.8 | 36.9 | top, guide |  |
| 14 | Nightsaber Leggings (279488) | 26.0 |  |  |  | 26.0 | 43.5 | 23.2 | 29.4 | 29.2 | 26.2 | 23.4 | top |  |
| 15 | Prestor's Stride (278553) | 26.1 |  |  |  | 26.1 | 43.2 | 23.4 | 28.8 | 28.3 | 25.6 | 22.9 | top |  |
| 16 | Legguards of Glory (280907) | 37.4 |  |  | 2.5 | 39.9 | 39.4 | 36.5 | 41.8 | 42.5 | 40.4 | 36.9 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 17 | Dreadspun Legwraps (278934) | 17.7 |  |  |  | 17.7 | 41.4 | 16.1 | 21.7 | 18.7 | 19.1 | 17.3 | top |  |
| 18 | Cloudkeeper Legplates (14554) | 35.9 |  |  |  | 35.9 | 39.8 | 32.9 | 38.2 | 36.0 | 35.3 | 32.6 | top |  |
| 19 | Greatbear Legguards (278958) | 30.2 |  |  |  | 30.2 | 39.7 | 27.4 | 38.5 | 36.3 | 36.5 | 32.6 | top |  |
| 20 | Legplates of Heroism (226859) | 33.1 |  |  | 1.6 | 34.7 | 38.4 | 32.0 | 36.9 | 34.3 | 34.4 | 32.2 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 21 | Undertow Legplates (278932) | 34.0 |  |  |  | 34.0 | 37.5 | 32.3 | 34.3 | 29.8 | 31.8 | 29.9 | top |  |
| 22 | Legplates of Vigilance (22328) | 23.8 |  |  |  | 23.8 | 36.7 | 20.6 | 26.3 | 26.2 | 24.4 | 21.4 | guide |  |
| 23 | Handcrafted Mastersmith Leggings (13498) | 26.1 |  |  |  | 26.1 | 36.6 | 24.0 | 35.6 | 30.3 | 33.7 | 31.0 | top, guide |  |
| 24 | Legguards of Glory (273948) | 31.4 |  |  | 2.5 | 33.8 | 33.3 | 31.0 | 35.4 | 36.2 | 34.3 | 31.3 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 26 | Outrider's Leather Pants (22740) | 32.3 |  |  |  | 32.3 | 36.0 | 29.9 | 33.6 | 32.1 | 30.7 | 27.8 | top |  |
| 27 | Legplates of Reinforced Crystal (280024) | 32.3 |  |  |  | 32.3 | 35.8 | 30.0 | 35.5 | 31.2 | 33.1 | 31.0 | top, guide |  |
| 29 | Legguards of Bitter Cold (278611) | 29.7 |  |  |  | 29.7 | 33.5 | 27.9 | 32.2 | 28.5 | 30.1 | 28.3 | top |  |
| 30 | Eldritch Reinforced Legplates (18380) | 30.5 |  |  |  | 30.5 | 33.4 | 28.3 | 33.2 | 29.3 | 31.1 | 29.1 | top |  |
| 35 | Legguards of the Last Stand (278267) | 28.7 |  |  |  | 28.7 | 28.0 | 25.3 | 31.4 | 30.5 | 30.9 | 27.9 | top |  |
| 36 | Blademaster Leggings (12963) | 19.7 |  |  |  | 19.7 | 31.4 | 19.0 | 17.6 | 17.5 | 16.4 | 15.0 | guide |  |
| 37 | Lightforge Legplates (16728) | 27.8 |  |  | 0.7 | 28.5 | 31.4 | 26.2 | 30.6 | 28.3 | 28.5 | 26.7 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Savage Gladiator Leggings (11728) | 25.0 |  |  | 1.8 | 26.8 | 29.8 | 24.7 | 28.6 | 27.5 | 26.5 | 24.5 | set partner |  |
| 48 | Imperial Plate Leggings (12429) | 23.4 |  |  | 2.6 | 26.0 | 28.5 | 23.9 | 29.1 | 26.3 | 27.5 | 26.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 54 | Bloodmail Legguards (14612) | 22.9 |  |  | 2.3 | 25.2 | 27.9 | 23.3 | 27.0 | 25.6 | 25.2 | 23.6 | set partner |  |
| 56 | Defias Enforcer's Legguards (276746) | 11.9 |  |  |  | 11.9 | 27.5 | 10.6 | 12.1 | 12.8 | 10.0 | 8.6 | unvalued: set not in the sim |  |
| 59 | Beaststalker's Pants (16678) | 22.2 |  |  | 1.9 | 24.2 | 26.5 | 22.4 | 23.7 | 23.8 | 21.6 | 19.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Shadowcraft Pants (16709) | 18.8 |  |  | 1.9 | 20.7 | 22.8 | 19.0 | 21.0 | 21.3 | 19.2 | 17.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Krol'dok Warplate Legplates (287013) | 20.6 |  |  |  | 20.6 | 20.8 | 18.4 | 22.4 | 21.4 | 21.3 | 19.4 | unvalued: set not in the sim |  |
| 106 | Magister's Leggings (16687) | 6.1 |  |  | 0.7 | 6.8 | 20.5 | 5.8 | 9.5 | 8.9 | 8.4 | 7.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Stormshroud Pants (15057) | 18.4 |  |  | 0.5 | 18.9 | 18.3 | 18.8 | 16.4 | 14.4 | 15.4 | 14.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 142 | Wildheart Kilt (16719) | 12.9 |  |  | 2.2 | 15.1 | 16.8 | 14.0 | 17.1 | 15.7 | 16.3 | 15.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Kilt of Elements (16668) | 9.8 |  |  | 0.7 | 10.5 | 11.1 | 9.5 | 11.6 | 10.1 | 11.1 | 10.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 206 | Dreadmist Leggings (16699) | 7.3 |  |  | 0.7 | 7.9 | 8.8 | 7.1 | 9.8 | 8.9 | 9.4 | 8.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 222 | Devout Skirt (16694) | 6.0 |  |  | 0.7 | 6.7 | 7.4 | 6.0 | 8.2 | 7.5 | 7.9 | 7.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (43 of 1790 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleboots of Heroism (226857) | 24.2 |  |  | 1.6 | 25.8 | 43.0 | 23.4 | 30.5 | 27.8 | 28.1 | 26.3 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Greaves of Glory (280900) | 32.5 |  |  | 7.0 | 39.5 | 43.0 | 37.3 | 42.0 | 37.9 | 39.8 | 37.8 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Monolith Sabatons (278439) | 26.9 |  |  |  | 26.9 | 41.7 | 24.0 | 29.5 | 27.9 | 27.1 | 24.4 | top |  |
| 4 | Boots of Emerald Lightning (278444) | 20.0 |  |  |  | 20.0 | 39.3 | 17.9 | 22.0 | 21.9 | 19.2 | 17.0 | top |  |
| 5 | Sabatons of Glory (280906) | 28.8 |  |  | 2.5 | 31.3 | 37.9 | 28.3 | 39.0 | 35.7 | 37.4 | 33.9 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 6 | Ashleaf Treads (278409) | 20.4 |  |  |  | 20.4 | 38.8 | 17.9 | 24.4 | 23.9 | 22.4 | 20.3 | top |  |
| 7 | Summitrider Footpads (278274) | 10.1 |  |  |  | 10.1 | 38.7 | 8.4 | 14.9 | 13.9 | 12.8 | 11.5 | top |  |
| 8 | Greaves of Glory (273947) | 28.5 |  |  | 7.0 | 35.5 | 38.5 | 33.7 | 37.3 | 33.7 | 35.4 | 33.6 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 9 | Earthshaker Sabatons (278961) | 25.5 |  |  |  | 25.5 | 38.0 | 23.2 | 37.8 | 31.8 | 36.0 | 32.7 | top |  |
| 10 | Sabatons of Heroism (226871) | 24.0 |  |  | 1.6 | 25.6 | 37.5 | 22.9 | 30.1 | 27.8 | 28.0 | 25.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Bloodmail Boots (14616) | 15.6 |  |  | 2.3 | 17.9 | 34.1 | 16.3 | 20.4 | 19.5 | 18.4 | 16.9 | top |  |
| 12 | Sabatons of Glory (273951) | 24.8 |  |  | 2.5 | 27.2 | 33.2 | 24.7 | 34.1 | 31.1 | 32.7 | 29.7 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 13 | Grovewalker Treads (278211) | 15.6 |  |  |  | 15.6 | 32.0 | 14.3 | 16.0 | 16.5 | 13.7 | 12.2 | top |  |
| 14 | Rootbreaker Boots (278214) | 28.5 |  |  |  | 28.5 | 31.4 | 26.1 | 30.1 | 28.4 | 28.0 | 26.0 | top |  |
| 15 | Direclaw Greaves (278459) | 27.0 |  |  |  | 27.0 | 29.9 | 25.6 | 27.4 | 24.0 | 25.5 | 24.0 | top |  |
| 16 | Windreaver Greaves (13967) | 14.0 |  |  |  | 14.0 | 29.7 | 12.6 | 14.4 | 14.9 | 12.2 | 10.6 | top, guide |  |
| 17 | Pulsewalker Boots (278919) | 26.6 |  |  |  | 26.6 | 29.4 | 24.9 | 26.4 | 25.2 | 23.9 | 21.5 | top |  |
| 18 | Stillwater Striders (278930) | 25.9 |  |  |  | 25.9 | 28.9 | 24.2 | 25.8 | 25.0 | 23.4 | 21.0 | top |  |
| 19 | Defiler's Plate Greaves (20208) | 24.0 |  |  | 2.0 | 26.0 | 28.5 | 23.9 | 27.4 | 25.8 | 25.5 | 23.8 | top |  |
| 20 | Foreststalker Treads (278480) | 24.7 |  |  |  | 24.7 | 27.6 | 23.0 | 25.3 | 24.1 | 23.1 | 20.8 | top |  |
| 21 | Depleted Thorium Sabatons (279263) | 24.0 |  |  |  | 24.0 | 26.6 | 21.8 | 27.3 | 24.4 | 25.8 | 24.3 | top |  |
| 22 | Boots of Valor (16734) | 21.7 |  |  | 2.3 | 24.0 | 25.7 | 21.8 | 26.5 | 24.7 | 25.0 | 23.3 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Ribsteel Footguards (13259) | 23.6 |  |  |  | 23.6 | 26.1 | 21.4 | 26.1 | 24.2 | 24.2 | 22.4 | top, guide |  |
| 24 | Furbolg Berserker's Boots (287033) | 16.7 |  |  |  | 16.7 | 26.0 | 15.5 | 24.4 | 20.2 | 23.1 | 21.1 | top, guide |  |
| 25 | Drudge Boots (21532) | 22.9 |  |  |  | 22.9 | 25.6 | 20.9 | 24.6 | 24.0 | 23.0 | 21.1 | top |  |
| 26 | Sapphiron's Scale Boots (13070) | 22.6 |  |  |  | 22.6 | 25.1 | 20.7 | 24.5 | 22.8 | 22.8 | 21.2 | top, guide |  |
| 27 | Defiler's Lamellar Greaves (20181) | 22.7 |  |  |  | 22.7 | 25.0 | 20.8 | 23.6 | 22.2 | 21.8 | 20.2 | top |  |
| 30 | Grimy Metal Boots (18521) | 23.5 |  |  |  | 23.5 | 23.1 | 21.7 | 23.6 | 21.9 | 22.6 | 21.2 | top, guide |  |
| 31 | Savage Gladiator Greaves (11731) | 19.2 |  |  | 1.8 | 21.0 | 23.3 | 19.4 | 22.1 | 21.4 | 20.5 | 19.0 | set partner |  |
| 36 | Lightforge Boots (16725) | 19.0 |  |  | 0.7 | 19.7 | 21.6 | 17.8 | 22.6 | 20.2 | 21.3 | 20.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Shadowcraft Boots (16711) | 14.7 |  |  | 1.9 | 16.6 | 22.6 | 15.2 | 16.9 | 17.4 | 15.2 | 13.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Imperial Plate Boots (12426) | 17.0 |  |  | 2.6 | 19.5 | 21.3 | 18.0 | 21.7 | 19.7 | 20.5 | 19.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 45 | Defiler's Leather Boots (20186) | 16.9 |  |  | 2.0 | 18.8 | 20.9 | 17.3 | 20.4 | 19.8 | 19.0 | 17.6 | set partner |  |
| 47 | Defiler's Chain Greaves (20154) | 17.2 |  |  | 2.0 | 19.1 | 20.9 | 17.5 | 20.5 | 19.9 | 19.0 | 17.4 | set partner |  |
| 48 | Defiler's Mail Greaves (20199) | 17.2 |  |  | 2.0 | 19.1 | 20.9 | 17.5 | 20.5 | 19.9 | 19.0 | 17.4 | set partner |  |
| 49 | Beaststalker's Boots (16675) | 17.2 |  |  | 1.9 | 19.1 | 20.8 | 17.6 | 19.2 | 19.2 | 17.5 | 15.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Defias Enforcer's Prowlers (287021) | 11.9 |  |  |  | 11.9 | 13.8 | 10.9 | 14.2 | 13.2 | 13.4 | 12.7 | unvalued: set not in the sim |  |
| 172 | Boots of Elements (16670) | 9.7 |  |  | 0.7 | 10.4 | 11.1 | 9.6 | 9.9 | 9.7 | 9.1 | 8.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Dreadmist Sandals (16704) | 7.4 |  |  | 0.7 | 8.1 | 9.0 | 7.2 | 10.2 | 9.3 | 9.7 | 9.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 193 | Wildheart Boots (16715) | 5.9 |  |  | 2.2 | 8.2 | 8.8 | 7.5 | 9.5 | 8.8 | 9.1 | 8.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 226 | Devout Sandals (16691) | 4.4 |  |  | 0.7 | 5.1 | 5.6 | 4.6 | 6.3 | 5.7 | 6.0 | 5.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 227 | Stormcloth Boots (10039) | 4.7 |  |  |  | 4.7 | 5.3 | 4.2 | 5.9 | 5.4 | 5.7 | 5.3 | unvalued: set not in the sim |  |
| 231 | Magister's Boots (16682) | 4.0 |  |  | 0.7 | 4.7 | 5.2 | 4.3 | 5.6 | 5.1 | 5.4 | 5.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (42 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 12.6 |  |  |  | 12.6 | 37.8 | 11.4 | 14.0 | 14.6 | 11.7 | 10.4 | top |  |
| 2 | Gloomrunner's Ring (278426) | 10.3 |  |  |  | 10.3 | 33.4 | 8.9 | 13.1 | 13.4 | 11.0 | 9.5 | top |  |
| 3 | Don Julio's Band (19325) | 11.9 |  |  |  | 11.9 | 28.1 | 11.2 | 14.0 | 12.6 | 12.3 | 11.2 | top, current |  |
| 4 | Ring of Last Light (278311) | 14.3 |  |  |  | 14.3 | 28.0 | 13.5 | 16.2 | 14.4 | 14.5 | 13.4 | top |  |
| 5 | Warden's Signet of Ferocity (275981) | 10.2 |  |  |  | 10.2 | 26.6 | 9.1 | 13.5 | 13.0 | 12.0 | 11.2 | top |  |
| 6 | Watcher's Signet of Ferocity (275976) | 9.2 |  |  |  | 9.2 | 25.5 | 8.2 | 12.4 | 12.0 | 10.9 | 10.2 | top |  |
| 7 | Cutthroat's Signet (272408) | 9.0 |  |  |  | 9.0 | 24.6 | 7.9 | 10.5 | 11.0 | 8.7 | 7.5 | top, guide |  |
| 8 | Basaltus' Seal (278269) | 22.0 |  |  |  | 22.0 | 23.3 | 20.5 | 23.2 | 23.1 | 23.7 | 22.8 | top | yes |
| 9 | Tracker's Signet of Ferocity (275972) | 7.6 |  |  |  | 7.6 | 23.5 | 6.7 | 10.5 | 10.2 | 9.2 | 8.5 | top |  |
| 10 | Band of the Bound Wyrm (278395) | 3.7 |  |  |  | 3.7 | 23.1 | 2.9 | 6.3 | 6.1 | 5.1 | 4.6 | top |  |
| 11 | Band of the Better Half (284716) | 11.7 |  |  |  | 11.7 | 22.9 | 10.9 | 21.5 | 17.7 | 20.7 | 18.6 | top, current | yes |
| 12 | The Uncertain Circle (278945) | 13.9 |  |  |  | 13.9 | 22.5 | 12.7 | 20.4 | 18.7 | 18.9 | 16.4 | top |  |
| 13 | Initiate's Signet of Ferocity (275968) | 6.7 |  |  |  | 6.7 | 22.4 | 5.8 | 9.4 | 9.1 | 8.1 | 7.5 | top |  |
| 14 | Signet of Darkhallow (278981) | 4.4 |  |  |  | 4.4 | 22.4 | 3.7 | 6.9 | 6.3 | 6.0 | 5.3 | top |  |
| 15 | Blackstone Ring (17713) | 5.3 |  |  |  | 5.3 | 20.8 | 4.7 | 7.6 | 7.4 | 6.4 | 5.9 | top, guide |  |
| 16 | Venomvessel Ring (280015) | 3.9 |  |  |  | 3.9 | 20.3 | 3.0 | 6.7 | 6.4 | 5.6 | 4.9 | top, guide |  |
| 17 | Tarnished Elven Ring (18500) | 4.8 |  |  |  | 4.8 | 19.6 | 4.1 | 5.3 | 6.2 | 4.2 | 3.4 | top |  |
| 18 | Ring of Root and Star (278506) | 10.2 |  |  |  | 10.2 | 19.3 | 9.1 | 19.2 | 16.3 | 18.6 | 16.3 | top |  |
| 19 | Rune Band of Wizardry (22339) | 3.4 |  |  |  | 3.4 | 18.2 | 2.7 | 5.3 | 5.3 | 4.6 | 4.1 | top, guide |  |
| 20 | Warden's Signet of Vigilance (275984) | 9.6 |  |  |  | 9.6 | 16.7 | 8.3 | 17.5 | 15.6 | 17.1 | 14.6 | top, guide |  |
| 21 | Watcher's Signet of Vigilance (275980) | 8.9 |  |  |  | 8.9 | 15.9 | 7.7 | 16.6 | 14.8 | 16.2 | 13.8 | top |  |
| 22 | Tracker's Signet of Vigilance (275975) | 8.0 |  |  |  | 8.0 | 15.0 | 6.9 | 15.5 | 13.6 | 15.2 | 12.9 | top |  |
| 23 | Ring of Violet Diamonds (278921) | 6.5 |  |  |  | 6.5 | 15.3 | 6.2 | 13.4 | 10.6 | 13.0 | 11.7 | top |  |
| 25 | Myrmidon's Signet (2246) | 13.0 |  |  |  | 13.0 | 15.1 | 11.9 | 14.8 | 14.2 | 13.9 | 12.9 | top, guide |  |
| 27 | Nordrassil's Ward (279518) | 13.1 |  |  |  | 13.1 | 13.1 | 11.6 | 14.3 | 14.4 | 13.8 | 12.5 | top |  |
| 28 | Loop of Lingering Echoes (278433) | 12.2 |  |  |  | 12.2 | 14.3 | 12.1 | 11.8 | 10.7 | 10.8 | 10.4 | top |  |
| 29 | Signet of the Soulless Rider (284102) | 5.5 |  |  | 0.4 | 5.9 | 14.2 | 5.6 | 6.7 | 6.4 | 6.0 | 5.8 | set partner |  |
| 30 | Legionnaire's Band (19510) | 12.2 |  |  |  | 12.2 | 14.1 | 11.3 | 12.6 | 12.5 | 11.6 | 10.7 | top |  |
| 31 | Initiate's Signet of Vigilance (275971) | 6.3 |  |  |  | 6.3 | 13.4 | 5.5 | 13.6 | 11.7 | 13.3 | 11.2 | top |  |
| 32 | Nighthunt Signet (278547) | 11.6 |  |  |  | 11.6 | 13.4 | 10.7 | 12.2 | 12.0 | 11.4 | 10.7 | top |  |
| 33 | Painweaver Band (13098) | 11.1 |  |  |  | 11.1 | 12.7 | 10.7 | 11.7 | 10.2 | 10.8 | 10.1 | top, guide |  |
| 34 | Warden's Signet of Brilliance (275982) | 11.1 |  |  |  | 11.1 | 12.6 | 10.7 | 11.9 | 10.2 | 11.2 | 10.4 | top |  |
| 35 | Magma Forged Band (22255) | 10.3 |  |  |  | 10.3 | 11.9 | 9.6 | 10.5 | 10.7 | 9.6 | 8.8 | top |  |
| 36 | Watcher's Signet of Brilliance (275977) | 10.4 |  |  |  | 10.4 | 11.7 | 10.0 | 10.9 | 9.3 | 10.2 | 9.5 | top |  |
| 37 | Band of Flesh (13373) | 9.8 |  |  |  | 9.8 | 11.2 | 8.9 | 11.7 | 10.9 | 11.1 | 10.3 | top, guide |  |
| 38 | Sawyer Family Seal (276333) | 10.1 |  |  |  | 10.1 | 11.2 | 9.5 | 11.4 | 10.9 | 11.7 | 11.5 | top |  |
| 39 | Dragonslayer's Signet (18403) | 10.3 |  |  |  | 10.3 | 11.6 | 9.9 | 11.0 | 9.4 | 10.3 | 9.5 | top |  |
| 40 | Band of the Ogre King (18522) | 9.8 |  |  |  | 9.8 | 11.5 | 9.0 | 11.5 | 10.6 | 11.0 | 10.4 | top, guide |  |
| 41 | Don Mauricio's Band of Domination (22433) | 10.1 |  |  |  | 10.1 | 11.5 | 9.8 | 10.7 | 9.1 | 10.0 | 9.3 | top |  |
| 43 | Legionnaire's Band (19511) | 9.8 |  |  |  | 9.8 | 11.4 | 9.2 | 10.1 | 10.1 | 9.3 | 8.6 | top |  |
| 49 | Ezra's Seal of Authenticity (276396) | 10.0 |  |  |  | 10.0 | 9.6 | 9.2 | 10.3 | 10.4 | 10.1 | 9.3 | top, guide |  |
| 163 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (65 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 25.2 |  |  | 25.2 | 25.2 | 25.2 | 25.2 | 25.2 | 25.2 | 25.2 | top, current | yes |
| 2 | Prism of Duality (278304) | 0.2 | 0.3 |  |  | 0.5 | 17.9 | 0.1 | 2.1 | 2.3 | 1.2 | 0.8 | top |  |
| 3 | Royal Seal of Eldre'Thalas (18466) | 15.7 |  |  |  | 15.7 | 16.8 | 15.0 | 15.8 | 15.7 | 17.1 | 17.2 | top, guide | yes |
| 4 | Smolderweb's Eye (13213) | 0.3 |  |  |  | 0.3 | 14.7 | -0.1 | 1.6 | 1.8 | 0.9 | 0.5 | top, guide |  |
| 5 | Rune of the Guard Captain (19120) | 2.3 |  |  |  | 2.3 | 13.0 | 2.0 | 3.4 | 3.4 | 2.6 | 2.4 | top, guide |  |
| 6 | The Hanging Thread (278939) | 9.9 |  |  |  | 9.9 | 11.6 | 9.3 | 11.6 | 10.0 | 10.6 | 9.9 | top |  |
| 7 | Adaptive Combat Assistant (272437) | 1.3 | 1.6 |  |  | 2.9 | 11.5 | 2.8 | 10.6 | 7.8 | 10.3 | 8.9 | top, current |  |
| 8 | Heart of Wyrmthalak (22321) | 0.1 | 10.0 |  |  | 10.0 | 10.0 | 10.0 | 10.0 | 10.0 | 10.0 | 10.0 | top, guide |  |
| 9 | Darkmoon Card: Maelstrom (19289) | 0.0 | 9.7 |  |  | 9.7 | 9.7 | 9.7 | 9.7 | 9.7 | 9.7 | 9.7 | top, guide |  |
| 10 | Cannonball Runner (13382) | 0.1 |  |  |  | 0.1 | 7.3 | -0.1 | 0.8 | 0.8 | 0.3 | 0.2 | top, guide: unmodelled use |  |
| 11 | Seed of Eternity (278208) | 6.3 |  |  |  | 6.3 | 4.8 | 5.4 | 6.0 | 7.2 | 6.0 | 4.9 | top |  |
| 12 | Blackhand's Breadth (13965) | 6.2 |  |  |  | 6.2 | 6.9 | 6.3 | 5.6 | 4.5 | 5.1 | 4.6 | top, guide |  |
| 13 | Inverted Stopwatch (278975) | 3.6 |  |  |  | 3.6 | 6.6 | 2.8 | 4.4 | 4.0 | 6.7 | 5.9 | top |  |
| 14 | Behemoth Bones (280065) | 5.4 |  |  |  | 5.4 | 6.6 | 5.2 | 5.6 | 5.6 | 5.1 | 5.1 | top, guide |  |
| 15 | Frostwolf Insignia Rank 6 (17909) | 6.4 |  |  |  | 6.4 | 2.0 | 6.4 | 3.2 | 4.6 | 3.8 | 3.5 | top, unvalued: unmodelled use |  |
| 16 | Darkmoon Card: Heroism (19287) | 0.0 | 6.3 |  |  | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | top |  |
| 17 | Hand of Justice (11815) | 1.9 | 3.9 |  |  | 5.8 | 6.2 | 5.7 | 5.8 | 5.8 | 5.7 | 5.7 | top, guide |  |
| 18 | Onyxia Blood Talisman (18406) | 4.3 |  |  |  | 4.3 | 1.6 | 4.0 | 2.6 | 6.2 | 3.3 | 2.1 | top |  |
| 19 | Counterattack Lodestone (18537) | 4.7 |  |  |  | 4.7 | 5.8 | 4.6 | 4.9 | 4.9 | 4.5 | 4.5 | top, guide |  |
| 20 | Defiler's Talisman (20072) | 4.0 |  |  |  | 4.0 | 4.6 | 3.5 | 5.5 | 5.0 | 5.3 | 4.9 | top, unvalued: unmodelled use |  |
| 21 | Scalding Flamehoof (280074) | 4.6 |  |  |  | 4.6 | 5.4 | 4.3 | 4.9 | 4.9 | 4.6 | 4.2 | top, guide |  |
| 22 | Shen'dralar Relic (277559) | 4.2 |  |  |  | 4.2 | 4.5 | 3.7 | 5.2 | 4.6 | 5.1 | 4.6 | top |  |
| 23 | Relentless Raider's Seal (272060) | 4.0 |  |  |  | 4.0 | 4.4 | 3.6 | 5.2 | 4.7 | 5.1 | 4.6 | top |  |
| 24 | Lucky Shovelnose Tuft (280060) | 4.3 |  |  |  | 4.3 | 5.1 | 4.1 | 4.4 | 4.1 | 4.1 | 4.1 | top |  |
| 25 | Vigilance Charm (18370) | 3.9 |  |  |  | 3.9 | 4.6 | 3.7 | 4.0 | 3.7 | 3.8 | 3.7 | top |  |
| 26 | Defiler's Talisman (21115) | 3.3 |  |  |  | 3.3 | 3.8 | 2.9 | 4.6 | 4.2 | 4.4 | 4.1 | top, unvalued: unmodelled use |  |
| 27 | Darkspear Voodoo Seal (272061) | 3.3 |  |  |  | 3.3 | 3.8 | 2.9 | 4.6 | 4.2 | 4.4 | 4.1 | top |  |
| 30 | Defender's Grip Stabilizer (272440) | 3.9 |  |  |  | 3.9 | 1.3 | 3.2 | 1.8 | 4.0 | 2.0 | 1.1 | top, guide |  |
| 31 | Jewel of the Guard Captain (270225) | 3.5 |  |  |  | 3.5 | 4.0 | 3.6 | 3.2 | 2.6 | 2.9 | 2.8 | top |  |
| 34 | Smotts' Compass (4130) | 3.2 |  |  |  | 3.2 | 1.0 | 3.2 | 1.6 | 2.3 | 1.9 | 1.7 | guide |  |
| 35 | Mark of Tyranny (13966) | 3.2 |  |  |  | 3.2 | 1.0 | 3.2 | 1.6 | 2.3 | 1.9 | 1.7 | guide |  |
| 36 | Frostwolf Insignia Rank 3 (17906) | 3.2 |  |  |  | 3.2 | 1.0 | 3.2 | 1.6 | 2.3 | 1.9 | 1.7 | unvalued: unmodelled use |  |
| 37 | Frostwolf Insignia Rank 4 (17907) | 3.2 |  |  |  | 3.2 | 1.0 | 3.2 | 1.6 | 2.3 | 1.9 | 1.7 | unvalued: unmodelled use |  |
| 38 | Frostwolf Insignia Rank 5 (17908) | 3.2 |  |  |  | 3.2 | 1.0 | 3.2 | 1.6 | 2.3 | 1.9 | 1.7 | unvalued: unmodelled use |  |
| 39 | Arena Grand Master (19024) | 3.2 |  |  |  | 3.2 | 1.0 | 3.2 | 1.6 | 2.3 | 1.9 | 1.7 | guide: unmodelled use |  |
| 41 | Ultra-Flash Shadow Reflector (18639) | 2.5 |  |  |  | 2.5 | 2.6 | 2.4 | 2.8 | 1.2 | 2.2 | 1.7 | unvalued: unmodelled use |  |
| 44 | The Lion Horn of Stormwind (14557) | 2.4 |  |  |  | 2.4 | 0.8 | 2.0 | 1.1 | 2.5 | 1.3 | 0.7 | guide |  |
| 46 | Glimmering Mithril Insignia (10418) | 2.1 |  |  |  | 2.1 | 2.1 | 1.8 | 2.2 | 1.9 | 2.0 | 1.9 | unvalued: unmodelled use |  |
| 47 | Force of Will (11810) | 1.2 | 0.9 |  |  | 2.1 | 1.3 | 1.8 | 1.4 | 2.1 | 1.5 | 1.2 | guide |  |
| 64 | Heart of Noxxion (17744) | 0.3 |  |  |  | 0.3 | 0.1 | 0.2 | 0.2 | 0.4 | 0.4 | 0.3 | unvalued: unmodelled use |  |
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
| 1 | Secare'alas, Edge of Shattering Skies (278461) | 2.9 | 5.0 | -2.7 |  | 5.2 | 24.4 | 4.4 | 8.0 | 7.8 | 6.7 | 6.1 | top |  |
| 2 | Alcor's Sunrazor (14555) | 0.0 | 9.1 |  |  | 9.2 | 9.2 | 9.1 | 9.1 | 9.1 | 9.1 | 9.1 | top, current | yes |
| 3 | Iceblade Hacker (13952) | 0.0 | 70.6 | -62.1 |  | 8.5 | 8.5 | 8.5 | 8.5 | 8.5 | 8.5 | 8.5 | top, guide |  |
| 4 | Ironfoe (11684) | 0.0 | 42.8 | -34.4 |  | 8.4 | 8.4 | 8.4 | 8.4 | 8.4 | 8.4 | 8.4 | top, guide |  |
| 5 | Stormwraith's Talon (278220) | 10.7 |  | -12.5 |  | -1.8 | 8.0 | -2.5 | 6.6 | 3.2 | 5.6 | 3.3 | top |  |
| 6 | Yjn'raathma, Sword of the Still Wind (278224) | 5.3 |  | -15.4 |  | -10.2 | 6.5 | -11.0 | -8.4 | -8.1 | -9.8 | -10.6 | top |  |
| 7 | Sacred Glade Talwar (278447) | 9.5 |  | -7.4 |  | 2.1 | 3.6 | 1.4 | 2.2 | 2.2 | 1.4 | 0.8 | top |  |
| 8 | Ironwood Blade (279259) | 7.3 |  | -22.8 |  | -15.6 | 0.1 | -16.5 | -12.6 | -13.2 | -13.9 | -14.6 | top, guide |  |
| 9 | Edge of Obsession (278670) | 8.2 |  | -9.1 |  | -0.9 | 0.1 | -1.6 | -1.1 | -0.6 | -1.9 | -2.8 | top |  |
| 10 | Greenhammer (279261) | 7.7 |  | -23.2 |  | -15.5 | 0.0 | -16.6 | -13.2 | -13.1 | -14.7 | -15.7 | top, guide |  |
| 11 | Felstriker (12590) | 0.0 | 8.6 | -9.7 |  | -1.1 | -1.1 | -1.1 | -1.1 | -1.1 | -1.1 | -1.1 | top, guide |  |
| 12 | Amalgamation Splitter (280207) | 9.2 |  | -12.2 |  | -3.0 | -1.8 | -3.8 | -2.8 | -2.4 | -3.7 | -4.6 | top |  |
| 13 | Pip's Skinner (12709) | 3.2 |  | -6.1 |  | -2.9 | -2.2 | -3.0 | -2.8 | -2.8 | -3.0 | -3.0 | top |  |
| 14 | Eskhandar's Right Claw (18203) | 0.0 | 11.1 | -15.2 | 1.4 | -2.7 | -2.7 | -2.7 | -2.7 | -2.7 | -2.7 | -2.7 | top |  |
| 15 | Shadowblade (2163) | 2.4 | 9.1 | -31.6 |  | -20.2 | -5.5 | -20.7 | -19.2 | -18.8 | -20.3 | -20.8 | top |  |
| 16 | Vis'kag the Bloodletter (17075) | 0.0 | 8.6 | -15.3 |  | -6.7 | -6.7 | -6.7 | -6.7 | -6.7 | -6.7 | -6.7 | top |  |
| 17 | Bonescraper (13368) | 4.7 |  | -12.6 |  | -7.9 | -6.8 | -8.1 | -7.7 | -7.7 | -8.1 | -8.1 | top |  |
| 18 | Flurry Axe (871) | 0.0 | 25.6 | -32.9 |  | -7.4 | -7.4 | -7.4 | -7.4 | -7.4 | -7.4 | -7.4 | top |  |
| 19 | Beastbreaker (278222) | 5.2 |  | -14.0 |  | -8.8 | -7.8 | -9.2 | -7.8 | -8.1 | -8.2 | -8.4 | top |  |
| 20 | Dark Whisper Blade (20720) | 3.1 |  | -11.7 |  | -8.6 | -8.2 | -8.9 | -8.1 | -8.4 | -8.2 | -8.2 | top |  |
| 21 | Rumination (278218) | 3.8 |  | -14.3 |  | -10.5 | -9.6 | -10.6 | -10.3 | -10.3 | -10.6 | -10.6 | top |  |
| 22 | Riftbite (278665) | 0.0 |  | -9.9 |  | -9.9 | -9.9 | -9.9 | -9.9 | -9.9 | -9.9 | -9.9 | top |  |
| 23 | Frightalon (14024) | 3.2 |  | -13.9 |  | -10.7 | -10.0 | -10.8 | -10.6 | -10.6 | -10.9 | -10.9 | top |  |
| 24 | Thrash Blade (17705) | 0.0 | 37.8 | -48.1 |  | -10.3 | -10.3 | -10.3 | -10.3 | -10.3 | -10.3 | -10.3 | top, guide |  |
| 25 | Quel'Serrar (18348) | 3.7 | 1.9 | -18.4 |  | -12.9 | -12.3 | -13.4 | -11.5 | -12.0 | -11.7 | -12.1 | guide |  |
| 26 | Scaleguard Scimitar (280022) | 11.0 |  | -24.5 |  | -13.5 | -12.0 | -14.1 | -12.3 | -12.7 | -12.2 | -12.4 | guide |  |
| 30 | Julie's Dagger (6660) | 0.0 |  | -13.2 |  | -13.2 | -13.2 | -13.2 | -13.2 | -13.2 | -13.2 | -13.2 | unvalued: unmodelled chance on hit |  |
| 52 | Talon of Tor'Rel (280012) | 4.2 |  | -25.1 |  | -20.9 | -20.1 | -21.2 | -20.2 | -20.4 | -20.5 | -20.7 | guide |  |
| 57 | Silent Fang (13953) | 0.0 |  | -20.9 |  | -20.9 | -20.9 | -20.9 | -20.9 | -20.9 | -20.9 | -20.9 | unvalued: unmodelled chance on hit |  |
| 63 | Mirah's Song (15806) | 7.4 |  | -30.3 |  | -22.8 | -21.7 | -23.2 | -23.3 | -23.1 | -24.0 | -24.4 | guide |  |
| 65 | Krol Blade (2244) | 10.6 |  | -34.3 |  | -23.7 | -22.2 | -24.0 | -23.6 | -25.1 | -24.4 | -25.0 | guide |  |
| 73 | Cinderedge Crescent (280029) | 8.6 |  | -33.4 |  | -24.8 | -23.4 | -25.3 | -23.8 | -24.7 | -24.4 | -25.0 | guide |  |
| 86 | Dal'Rend's Sacred Charge (12940) | 7.7 |  | -33.8 |  | -26.1 | -25.0 | -26.1 | -26.6 | -27.9 | -27.2 | -27.7 | guide |  |
| 100 | Blade of Senseless Slaughter (284101) | 7.7 |  | -36.5 | 0.4 | -28.3 | -27.0 | -28.8 | -27.9 | -28.1 | -28.4 | -28.8 | set partner |  |
| 109 | Enchanted Azsharite Felbane Dagger (10697) | 2.8 |  | -31.9 |  | -29.0 | -28.4 | -29.1 | -28.9 | -28.9 | -29.2 | -29.2 | unvalued: unmodelled use |  |
| 169 | Hurd Smasher (13198) | 0.0 |  | -37.2 |  | -37.2 | -37.2 | -37.2 | -37.2 | -37.2 | -37.2 | -37.2 | unvalued: unmodelled chance on hit |  |
| 172 | Jang'thraze the Protector (9380) | 0.0 |  | -37.2 |  | -37.2 | -37.2 | -37.2 | -37.2 | -37.2 | -37.2 | -37.2 | unvalued: unmodelled use, chance on hit |  |
| 173 | Jang'thraze the Protector (11086) | 0.0 |  | -37.2 |  | -37.2 | -37.2 | -37.2 | -37.2 | -37.2 | -37.2 | -37.2 | unvalued: unmodelled use, chance on hit |  |
| 186 | Demonfork (12621) | 0.0 |  | -39.5 |  | -39.5 | -39.5 | -39.5 | -39.5 | -39.5 | -39.5 | -39.5 | unvalued: unmodelled chance on hit |  |
| 190 | Fist of Stone (17733) | 3.7 |  | -45.2 |  | -41.6 | -41.0 | -42.1 | -40.2 | -40.7 | -40.4 | -40.8 | unvalued: unmodelled chance on hit |  |
| 194 | Fist of the Damned (10804) | 0.6 |  | -41.3 |  | -40.7 | -41.1 | -40.8 | -41.0 | -40.7 | -41.0 | -41.1 | unvalued: unmodelled chance on hit |  |
| 199 | Serenity (12781) | 0.0 |  | -41.7 |  | -41.7 | -41.7 | -41.7 | -41.7 | -41.7 | -41.7 | -41.7 | unvalued: unmodelled chance on hit |  |
| 209 | Fist of Stone (17943) | 0.8 |  | -45.2 |  | -44.4 | -44.4 | -44.5 | -44.3 | -44.4 | -44.4 | -44.4 | unvalued: unmodelled chance on hit |  |

## offhand (33 of 1097 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 83.7 |  |  |  | 83.7 | 102.2 | 76.5 | 90.2 | 81.2 | 86.7 | 82.2 | top |  |
| 2 | The Immovable Object (19321) | 85.4 |  |  |  | 85.4 | 90.0 | 78.8 | 90.7 | 82.5 | 89.3 | 85.4 | top, current | yes |
| 3 | Evergreen Shield (279262) | 85.1 |  |  |  | 85.1 | 89.8 | 78.6 | 90.1 | 80.3 | 87.0 | 82.3 | top, guide |  |
| 4 | Bulwark of Lost Seasons (278216) | 85.6 |  |  |  | 85.6 | 87.9 | 78.2 | 89.8 | 82.0 | 87.3 | 82.3 | top |  |
| 5 | Barrow Bastion (278992) | 83.4 |  |  |  | 83.4 | 83.6 | 76.5 | 86.3 | 79.5 | 84.3 | 79.4 | top |  |
| 6 | Intricately Runed Shield (18696) | 78.2 |  |  |  | 78.2 | 82.3 | 72.3 | 82.4 | 75.0 | 81.3 | 77.9 | top, guide |  |
| 7 | Observer's Shield (18485) | 64.8 |  |  |  | 64.8 | 82.2 | 59.2 | 70.1 | 63.2 | 67.2 | 63.6 | top, guide |  |
| 8 | Barrier Shield (18499) | 74.8 |  |  |  | 74.8 | 76.6 | 69.1 | 77.4 | 71.9 | 78.4 | 74.3 | top, guide |  |
| 9 | Petrified Bark Shield (18352) | 74.8 |  |  |  | 74.8 | 78.3 | 69.3 | 78.0 | 71.1 | 77.1 | 74.0 | top |  |
| 10 | Avalanchion's Stony Hide (18673) | 73.1 |  |  |  | 73.1 | 77.0 | 67.2 | 78.2 | 70.8 | 76.5 | 72.9 | top, guide |  |
| 11 | Bloodfur Bulwark (280063) | 72.2 |  |  |  | 72.2 | 74.2 | 66.4 | 76.0 | 70.3 | 76.5 | 72.2 | top, guide |  |
| 12 | Dreadguard's Protector (18756) | 72.1 |  |  |  | 72.1 | 76.4 | 66.5 | 76.0 | 68.5 | 73.6 | 70.2 | top, guide |  |
| 13 | Fatebound Buckler (279831) | 70.8 |  |  |  | 70.8 | 74.9 | 65.3 | 74.5 | 68.0 | 72.6 | 69.2 | top |  |
| 14 | Raptorscale Bulwark (280014) | 70.6 |  |  |  | 70.6 | 73.4 | 65.3 | 73.7 | 67.8 | 71.9 | 68.2 | top |  |
| 15 | Sacred Protector (16998) | 68.5 |  |  |  | 68.5 | 71.9 | 62.7 | 73.5 | 66.0 | 71.3 | 67.6 | top |  |
| 16 | Triumphant Shield of the Bear (15687, suffix 1209) | 67.9 |  |  |  | 67.9 | 71.8 | 62.5 | 72.3 | 65.1 | 70.1 | 66.7 | top |  |
| 16 | Triumphant Shield of the Monkey (15687, suffix 614) | 68.5 |  |  |  | 68.5 | 72.1 | 62.9 | 72.1 | 65.8 | 69.6 | 65.7 | top |  |
| 16 | Triumphant Shield of the Tiger (15687, suffix 699) | 69.1 |  |  |  | 69.1 | 73.0 | 63.8 | 71.4 | 65.3 | 68.9 | 65.3 | top |  |
| 17 | Masterwork Shield of the Bear (10271, suffix 1207) | 67.5 |  |  |  | 67.5 | 71.3 | 62.1 | 71.9 | 64.8 | 69.7 | 66.4 | top |  |
| 17 | Masterwork Shield of the Monkey (10271, suffix 612) | 68.1 |  |  |  | 68.1 | 71.8 | 62.6 | 71.6 | 65.4 | 69.1 | 65.3 | top |  |
| 17 | Masterwork Shield of the Tiger (10271, suffix 697) | 68.7 |  |  |  | 68.7 | 72.5 | 63.4 | 71.0 | 64.9 | 68.5 | 64.9 | top |  |
| 18 | Hyperion Shield of the Bear (10367, suffix 1207) | 67.5 |  |  |  | 67.5 | 71.3 | 62.1 | 71.9 | 64.8 | 69.7 | 66.4 | top |  |
| 18 | Hyperion Shield of the Monkey (10367, suffix 612) | 68.1 |  |  |  | 68.1 | 71.8 | 62.6 | 71.6 | 65.4 | 69.1 | 65.3 | top |  |
| 18 | Hyperion Shield of the Tiger (10367, suffix 697) | 68.7 |  |  |  | 68.7 | 72.5 | 63.4 | 71.0 | 64.9 | 68.5 | 64.9 | top |  |
| 19 | Exalted Shield of the Bear (14982, suffix 1207) | 67.5 |  |  |  | 67.5 | 71.3 | 62.1 | 71.9 | 64.8 | 69.7 | 66.4 | top |  |
| 19 | Exalted Shield of the Monkey (14982, suffix 612) | 68.1 |  |  |  | 68.1 | 71.8 | 62.6 | 71.6 | 65.4 | 69.1 | 65.3 | top |  |
| 19 | Exalted Shield of the Tiger (14982, suffix 697) | 68.7 |  |  |  | 68.7 | 72.5 | 63.4 | 71.0 | 64.9 | 68.5 | 64.9 | top |  |
| 20 | Draconian Deflector (12602) | 70.0 |  |  |  | 70.0 | 71.1 | 63.9 | 72.4 | 66.8 | 70.6 | 66.4 | top, guide |  |
| 21 | Darrowshire Strongguard (14002) | 69.1 |  |  |  | 69.1 | 71.0 | 63.2 | 72.4 | 66.0 | 70.5 | 66.6 | top |  |
| 22 | Draconian Aegis of the Legion (22336) | 68.0 |  |  |  | 68.0 | 71.2 | 62.5 | 71.9 | 64.6 | 69.8 | 66.5 | top |  |
| 23 | Skullflame Shield (1168) | 68.1 | 0.2 |  |  | 68.3 | 71.1 | 62.8 | 71.7 | 63.6 | 69.4 | 65.7 | top |  |
| 25 | Mercurial Guard of the Tiger (10158, suffix 697) | 67.6 |  |  |  | 67.6 | 71.4 | 62.4 | 69.8 | 63.9 | 67.3 | 63.8 | top |  |
| 41 | Blackskull Shield (1169) | 57.1 |  |  |  | 57.1 | 67.3 | 52.3 | 67.5 | 58.6 | 65.2 | 60.9 | guide |  |

## ranged (30 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 4.4 |  |  |  | 4.4 | 21.1 | 3.7 | 6.7 | 6.6 | 5.5 | 5.0 | top, current | yes |
| 2 | Wraithfang Knives (278260) | 4.1 |  |  |  | 4.1 | 20.8 | 3.4 | 6.5 | 6.4 | 5.4 | 4.8 | top |  |
| 3 | Satyr's Bow (18323) | 0.8 |  |  |  | 0.8 | 15.4 | 0.5 | 2.2 | 2.3 | 1.3 | 1.0 | top, guide |  |
| 4 | Blackcrow (12651) | 1.5 |  |  |  | 1.5 | 14.7 | 1.1 | 2.5 | 2.8 | 1.6 | 1.2 | top, guide |  |
| 5 | Deep Jungle Rifle (280020) | 4.0 |  |  |  | 4.0 | 12.0 | 3.5 | 5.4 | 5.2 | 4.7 | 4.3 | top, guide |  |
| 6 | Bloodseeker (19107) | 6.2 |  |  |  | 6.2 | 7.2 | 5.8 | 5.8 | 6.0 | 5.3 | 4.9 | top, guide |  |
| 7 | Precisely Calibrated Boomstick (2100) | 6.2 |  |  |  | 6.2 | 6.9 | 6.0 | 5.4 | 5.2 | 4.8 | 4.3 | top, guide |  |
| 8 | Truesight Rifle (280083) | 5.7 |  |  |  | 5.7 | 6.6 | 5.5 | 6.0 | 5.2 | 5.5 | 5.2 | top, guide |  |
| 9 | Eaglehorn Long Bow (13023) | 5.7 |  |  |  | 5.7 | 6.5 | 5.3 | 5.6 | 6.0 | 5.0 | 4.4 | top |  |
| 10 | Ankle Slicers (284587) | 4.9 |  |  |  | 4.9 | 5.8 | 4.5 | 6.1 | 5.7 | 5.8 | 5.5 | top |  |
| 11 | Outrider's Bow (19558) | 5.1 |  |  |  | 5.1 | 5.8 | 4.6 | 6.1 | 5.9 | 5.7 | 5.2 | top |  |
| 12 | Gorewood Bow (16996) | 5.1 |  |  |  | 5.1 | 5.9 | 4.6 | 6.1 | 5.8 | 5.7 | 5.2 | top, guide |  |
| 13 | Archstrike Bow of the Beast (15289, suffix 990031) | 5.3 |  |  |  | 5.3 | 6.1 | 4.8 | 5.9 | 5.8 | 5.5 | 5.1 | top |  |
| 14 | Hawkeye Bow of the Beast (15296, suffix 990031) | 5.3 |  |  |  | 5.3 | 6.1 | 4.8 | 5.9 | 5.8 | 5.5 | 5.1 | top |  |
| 15 | Carapace Spine Crossbow (18738) | 5.2 |  |  |  | 5.2 | 5.9 | 4.7 | 6.0 | 5.9 | 5.6 | 5.1 | top |  |
| 16 | Heartseeking Crossbow (13040) | 5.3 |  |  |  | 5.3 | 6.0 | 4.9 | 5.2 | 5.5 | 4.7 | 4.1 | top |  |
| 17 | Willey's Portable Howitzer (13380) | 4.6 |  |  |  | 4.6 | 5.4 | 4.1 | 5.8 | 5.4 | 5.5 | 5.2 | top |  |
| 18 | Gryphonwing Long Bow (13022) | 4.9 |  |  |  | 4.9 | 5.5 | 4.4 | 4.8 | 5.1 | 4.3 | 3.9 | top |  |
| 19 | Ancient Bone Bow (18680) | 4.8 |  |  |  | 4.8 | 5.4 | 4.5 | 4.1 | 4.7 | 3.6 | 3.1 | top |  |
| 20 | Assassin's Throwing Axe (21135) | 4.8 |  |  |  | 4.8 | 5.4 | 4.5 | 4.1 | 4.7 | 3.6 | 3.1 | top |  |
| 21 | Escape Plan (287026) | 4.8 |  |  |  | 4.8 | 5.4 | 4.5 | 4.1 | 4.7 | 3.6 | 3.1 | top |  |
| 22 | Crystal Slugthrower (20722) | 4.5 |  |  |  | 4.5 | 5.4 | 4.2 | 5.1 | 4.9 | 4.8 | 4.6 | top |  |
| 23 | Guttbuster (13139) | 4.7 |  |  |  | 4.7 | 5.3 | 4.4 | 4.2 | 4.6 | 3.7 | 3.3 | top |  |
| 24 | Burstshot Harquebus (13248) | 4.3 |  |  |  | 4.3 | 5.0 | 3.9 | 5.3 | 5.0 | 5.0 | 4.8 | top |  |
| 25 | Blasthorn Bow of the Bandit (15288, suffix 990192) | 4.4 |  |  |  | 4.4 | 5.1 | 4.0 | 5.0 | 4.9 | 4.7 | 4.3 | top |  |
| 25 | Blasthorn Bow of the Beast (15288, suffix 990159) | 4.5 |  |  |  | 4.5 | 5.2 | 4.1 | 5.1 | 4.9 | 4.7 | 4.4 | top |  |
| 26 | Burnside Rifle of the Beast (15324, suffix 990159) | 4.5 |  |  |  | 4.5 | 5.2 | 4.1 | 5.1 | 4.9 | 4.7 | 4.4 | top |  |
| 27 | Sharpshooter Harquebus of the Beast (15325, suffix 990159) | 4.5 |  |  |  | 4.5 | 5.2 | 4.1 | 5.1 | 4.9 | 4.7 | 4.4 | top |  |
| 28 | Starlight Throwing Knives (278540) | 5.1 |  |  |  | 5.1 | 5.0 | 4.7 | 4.5 | 4.9 | 4.4 | 4.0 | top |  |
| 33 | Abigail's Hope (276332) | 3.9 |  |  |  | 3.9 | 4.6 | 3.6 | 4.7 | 4.4 | 4.5 | 4.3 | top |  |

