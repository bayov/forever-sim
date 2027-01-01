# Shortlist: warrior_protection_max_threat

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `0e274e98acc4103ed3c9`, in 6m40s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.1% (above 8% hit), Defense 322.0 (below 440 Defense), miss+dodge+parry+block 49.3% (below uncrushable).

Final set: hit 8.1% (above 8% hit), Defense 322.0 (below 440 Defense), miss+dodge+parry+block 50.1% (below uncrushable).

Weights per point (the six largest):

- current: Crit 2.4524, MeleeHaste 1.4466, Expertise 1.2208, Hit 0.8270, Parry 0.7670, Dodge 0.4135
- below 8% hit: Hit 8.3323, Expertise 4.3991, Crit 3.7748, MeleeHaste 2.7388, Dodge 0.8657, Parry 0.8002
- above 8% hit: Crit 2.3081, Expertise 1.0280, MeleeHaste 1.0180, Parry 0.9256, Dodge 0.5411, Hit 0.3098
- below 440 Defense: Crit 3.4038, Expertise 2.9460, MeleeHaste 2.3981, Parry 1.4446, Hit 1.1733, Dodge 0.9952
- above 440 Defense: Crit 4.0213, Expertise 3.3730, MeleeHaste 1.7893, Parry 1.3215, Hit 1.0387, Dodge 0.7573
- below uncrushable: Crit 2.4726, MeleeHaste 2.1711, Expertise 1.3236, Parry 0.3015, BlockValue 0.2769, Block -0.2387
- above uncrushable: Expertise 2.6126, MeleeHaste 2.4541, Crit 2.4197, Parry 0.7923, Dodge 0.4864, Block 0.2906

## head (47 of 2023 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 16.5 |  |  |  | 16.5 | 34.8 | 15.2 | 18.9 | 19.4 | 14.0 | 14.9 | top, current | yes |
| 2 | Hood of Fractured Halls (278972) | 15.5 |  |  |  | 15.5 | 29.4 | 14.3 | 18.0 | 15.2 | 11.0 | 13.2 | top |  |
| 3 | Helm of Glory (280904) | 21.4 |  |  | 3.2 | 24.7 | 28.4 | 24.0 | 26.4 | 25.6 | 23.4 | 24.8 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Greathelm of the Colossus (278258) | 18.8 |  |  |  | 18.8 | 27.4 | 18.1 | 19.0 | 17.9 | 15.9 | 17.4 | top |  |
| 5 | Crown of the Crescent Hunt (278302) | 16.1 |  |  |  | 16.1 | 26.8 | 15.2 | 18.8 | 15.0 | 10.4 | 13.0 | top |  |
| 6 | Helm of the Executioner (22411) | 14.7 |  |  |  | 14.7 | 26.5 | 13.8 | 14.8 | 13.8 | 11.7 | 12.9 | top, guide |  |
| 7 | Thaloruun, Crown of the Wild King (278488) | 19.9 |  |  |  | 19.9 | 26.2 | 19.1 | 25.0 | 23.7 | 16.9 | 19.9 | top |  |
| 8 | Stalwart Helm (250599) | 10.4 |  |  |  | 10.4 | 25.9 | 9.4 | 10.8 | 10.2 | 7.9 | 8.9 | top |  |
| 9 | Greathelm of Glory (280910) | 20.5 |  |  | 0.7 | 21.2 | 25.4 | 20.8 | 22.6 | 21.5 | 17.6 | 20.6 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 10 | Mask of the Unforgiven (13404) | 9.2 |  |  |  | 9.2 | 25.2 | 7.9 | 10.4 | 10.2 | 6.2 | 7.0 | top, guide |  |
| 11 | Helm of the Unbreakable (278315) | 19.5 |  |  |  | 19.5 | 24.6 | 19.0 | 21.3 | 20.6 | 16.4 | 19.6 | top |  |
| 12 | Mask of Festering Madness (278237) | 14.5 |  |  |  | 14.5 | 24.3 | 13.6 | 17.1 | 13.8 | 9.5 | 11.9 | top |  |
| 13 | Starsong Circlet (278457) | 7.8 |  |  |  | 7.8 | 21.9 | 7.0 | 8.2 | 6.8 | 5.0 | 6.2 | top |  |
| 14 | Crown of Heroism (226860) | 18.3 |  |  | 1.6 | 19.9 | 21.9 | 19.6 | 20.4 | 20.1 | 17.8 | 18.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Helm of Wrath (16963) | 21.9 |  |  |  | 21.9 | 21.7 | 21.6 | 20.8 | 18.6 | 17.2 | 18.9 | top, unvalued: Battlegear of Wrath: 3 piece bonus not modelled |  |
| 16 | Helm of the Empty Vessel (278432) | 16.8 |  |  |  | 16.8 | 21.3 | 16.4 | 18.4 | 18.1 | 14.9 | 17.4 | top |  |
| 17 | Crown of the Blackmaw (278960) | 17.8 |  |  |  | 17.8 | 19.9 | 17.6 | 18.4 | 18.1 | 15.8 | 16.8 | top |  |
| 18 | Faceguard of Heroism (226869) | 17.8 |  |  | 1.6 | 19.4 | 19.6 | 19.1 | 18.6 | 17.1 | 15.9 | 17.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 19 | Scarlet Executioner's Guise (284086) | 7.5 |  |  |  | 7.5 | 19.4 | 6.7 | 8.3 | 7.8 | 6.0 | 6.8 | top |  |
| 20 | Outlaw's Collar (279253) | 16.4 |  |  |  | 16.4 | 18.8 | 15.8 | 19.1 | 17.4 | 12.7 | 14.3 | top, guide |  |
| 21 | Roostkeeper's Visage (278273) | 15.6 |  |  |  | 15.6 | 18.5 | 15.1 | 16.8 | 15.7 | 12.6 | 14.9 | top |  |
| 22 | Helm of Valor (16731) | 16.2 |  |  | 1.5 | 17.7 | 18.4 | 17.5 | 18.0 | 16.3 | 14.8 | 16.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Mask of the Dreadmother (278936) | 15.9 |  |  |  | 15.9 | 16.4 | 15.6 | 16.9 | 14.2 | 11.8 | 13.6 | top |  |
| 27 | Helm of Narv (2245) | 15.7 |  |  |  | 15.7 | 16.4 | 15.3 | 16.8 | 14.3 | 11.9 | 13.7 | top |  |
| 28 | Dinofrill Casque (280019) | 14.4 |  |  |  | 14.4 | 16.2 | 14.1 | 16.3 | 14.8 | 11.2 | 12.7 | top |  |
| 29 | Warbear Helm (252485) | 14.8 |  |  |  | 14.8 | 15.7 | 14.5 | 15.9 | 13.8 | 11.7 | 13.3 | top |  |
| 30 | Crown of Tyranny (13359) | 13.9 |  |  |  | 13.9 | 15.8 | 13.7 | 14.7 | 14.8 | 12.3 | 13.2 | top |  |
| 31 | Lightforge Helm (16727) | 14.2 |  |  | 0.8 | 14.9 | 15.7 | 14.8 | 15.1 | 13.8 | 12.6 | 13.7 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Crown of Vigilance (278451) | 13.7 |  |  |  | 13.7 | 15.2 | 13.6 | 13.8 | 13.8 | 11.9 | 12.5 | top |  |
| 35 | Vanguard Greathelm (279490) | 15.0 |  |  |  | 15.0 | 14.8 | 14.8 | 13.8 | 12.7 | 11.8 | 12.8 | top |  |
| 36 | Moon Guard Warhelm (278524) | 13.6 |  |  |  | 13.6 | 15.0 | 13.4 | 14.1 | 13.9 | 12.1 | 13.0 | top |  |
| 38 | Savage Gladiator Helm (11729) | 12.5 |  |  | 1.7 | 14.2 | 14.8 | 13.9 | 14.8 | 13.1 | 11.4 | 12.8 | set partner |  |
| 39 | Enchanted Thorium Helm (12620) | 14.8 |  |  |  | 14.8 | 14.8 | 14.6 | 13.9 | 12.7 | 11.8 | 12.8 | top, guide |  |
| 41 | Ancient Giant's Gaze (284270) | 13.8 |  |  |  | 13.8 | 14.6 | 13.8 | 13.5 | 12.8 | 12.2 | 13.1 | top |  |
| 44 | Beaststalker's Cap (16677) | 11.8 |  |  | 1.3 | 13.2 | 13.7 | 12.9 | 14.4 | 12.0 | 9.8 | 11.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Imperial Plate Helm (12427) | 12.0 |  |  | 1.7 | 13.7 | 14.3 | 13.6 | 13.4 | 12.8 | 12.2 | 13.0 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 48 | Shadowcraft Cap (16707) | 11.2 |  |  | 1.3 | 12.6 | 13.2 | 12.2 | 14.1 | 11.7 | 9.4 | 10.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Defias Enforcer's Mask (287019) | 8.9 |  |  |  | 8.9 | 12.4 | 8.6 | 10.6 | 10.7 | 7.9 | 9.8 | guide: set not in the sim |  |
| 88 | Blessed Plate Helm (250593) | 8.8 |  |  | 1.8 | 10.6 | 11.1 | 10.6 | 10.2 | 9.8 | 9.6 | 10.1 | set partner |  |
| 132 | Coif of Elements (16667) | 7.2 |  |  | 0.8 | 8.1 | 8.3 | 8.0 | 7.8 | 7.3 | 7.0 | 7.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Wildheart Cowl (16720) | 4.7 |  |  | 1.3 | 6.0 | 6.2 | 6.0 | 5.9 | 5.7 | 5.3 | 5.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Dreadmist Mask (16698) | 3.7 |  |  | 0.8 | 4.5 | 4.5 | 4.4 | 4.2 | 4.0 | 3.8 | 4.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Devout Crown (16693) | 3.4 |  |  | 0.8 | 4.1 | 4.1 | 4.0 | 3.9 | 3.6 | 3.5 | 3.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Magister's Crown (16686) | 2.8 |  |  | 0.8 | 3.5 | 3.5 | 3.5 | 3.4 | 3.1 | 3.0 | 3.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 198 | The Postmaster's Band (13390) | 2.8 |  |  | 0.2 | 3.0 | 3.0 | 2.9 | 2.8 | 2.6 | 2.5 | 2.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 223 | Twilight Cultist Cowl (20408) | 0.7 |  |  |  | 0.7 | 0.8 | 0.8 | 0.7 | 0.7 | 0.6 | 0.7 | unvalued: set not in the sim |  |
| 229 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (35 of 532 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 6.2 |  |  |  | 6.2 | 18.4 | 5.2 | 7.7 | 6.1 | 3.2 | 4.5 | top |  |
| 2 | Onyxia Tooth Pendant (18404) | 6.5 |  |  |  | 6.5 | 15.5 | 5.7 | 8.6 | 7.8 | 4.6 | 5.2 | top |  |
| 3 | Gorget of Remorse (278475) | 7.8 |  |  |  | 7.8 | 15.4 | 7.2 | 10.1 | 10.1 | 6.8 | 8.8 | top, current | yes |
| 4 | Skywarden Pendant (278298) | 6.2 |  |  |  | 6.2 | 14.7 | 5.5 | 8.1 | 6.8 | 3.8 | 4.8 | top |  |
| 5 | Locket of Forbidden Love (279498) | 9.2 |  |  |  | 9.2 | 14.5 | 8.6 | 13.1 | 13.2 | 7.8 | 9.7 | top |  |
| 6 | Horn of Ve'han (275736) | 3.9 |  |  |  | 3.9 | 13.4 | 3.1 | 4.1 | 3.5 | 1.9 | 2.4 | top, guide |  |
| 7 | Star of Mystaria (12103) | 2.5 |  |  |  | 2.5 | 12.2 | 1.7 | 2.8 | 2.5 | 1.1 | 1.6 | top |  |
| 8 | Beads of Ogre Might (22150) | 4.1 |  |  |  | 4.1 | 11.8 | 3.5 | 4.6 | 4.3 | 3.0 | 3.5 | top, guide |  |
| 9 | Pendant of Celerity (22340) | 3.1 |  |  |  | 3.1 | 10.8 | 2.5 | 4.3 | 3.2 | 1.3 | 2.0 | top, guide |  |
| 10 | Everstaring Abomination Eye (284097) | 3.4 |  |  |  | 3.4 | 10.8 | 2.8 | 3.6 | 3.2 | 2.0 | 2.5 | top |  |
| 11 | Great Bear's Mark (278323) | 7.5 |  |  |  | 7.5 | 10.8 | 7.2 | 9.2 | 8.9 | 6.2 | 8.1 | top |  |
| 12 | Sentimental Locket (276740) | 3.0 |  |  |  | 3.0 | 10.4 | 2.4 | 3.5 | 2.9 | 1.8 | 2.3 | top |  |
| 13 | Amulet of the Darkmoon (19491) | 8.2 |  |  |  | 8.2 | 8.9 | 8.0 | 10.0 | 7.8 | 5.8 | 7.2 | top, guide |  |
| 14 | Nacreous Shell Necklace (22403) | 2.2 |  |  |  | 2.2 | 9.7 | 1.6 | 2.5 | 2.2 | 1.1 | 1.4 | top |  |
| 15 | Eskhandar's Collar (18205) | 6.5 |  |  | 1.4 | 8.0 | 9.6 | 7.8 | 9.0 | 9.4 | 7.5 | 7.8 | top |  |
| 16 | Riptide Pendant (278933) | 7.7 |  |  |  | 7.7 | 9.4 | 7.4 | 8.9 | 9.2 | 7.2 | 7.6 | top |  |
| 17 | King's Covenant (278495) | 0.9 |  |  |  | 0.9 | 9.2 | 0.3 | 1.3 | 1.1 | 0.1 | 0.3 | top |  |
| 18 | Seed of Unreason (278271) | 5.3 |  |  |  | 5.3 | 7.0 | 5.1 | 6.6 | 7.2 | 5.2 | 5.5 | top |  |
| 19 | Artifact Seeker's Pendant (277202) | 6.2 |  |  |  | 6.2 | 6.7 | 6.1 | 7.0 | 5.9 | 4.8 | 5.7 | top |  |
| 20 | Whisperchain Amulet (278453) | 5.9 |  |  |  | 5.9 | 6.9 | 5.6 | 6.8 | 6.7 | 5.0 | 5.3 | top |  |
| 21 | Shockseed Amulet (278546) | 5.2 |  |  |  | 5.2 | 6.8 | 5.0 | 6.1 | 6.0 | 4.5 | 4.8 | top |  |
| 22 | Oath of Elune (278538) | 6.3 |  |  |  | 6.3 | 6.8 | 6.3 | 6.8 | 5.8 | 4.7 | 5.5 | top |  |
| 23 | Scout's Medallion (19534) | 5.4 |  |  |  | 5.4 | 5.7 | 5.2 | 6.6 | 4.9 | 3.4 | 4.3 | top |  |
| 24 | Mark of Fordring (15411) | 4.5 |  |  |  | 4.5 | 6.2 | 4.3 | 5.7 | 6.3 | 4.5 | 4.6 | top, guide |  |
| 25 | Woven Ivy Necklace (19159) | 5.2 |  |  |  | 5.2 | 5.5 | 5.0 | 6.0 | 4.8 | 3.8 | 4.5 | top |  |
| 26 | Conqueror's Medallion (12059) | 5.2 |  |  |  | 5.2 | 5.5 | 5.0 | 5.8 | 5.0 | 4.2 | 4.8 | top |  |
| 27 | Evil Eye Pendant (18381) | 4.7 |  |  |  | 4.7 | 4.7 | 4.5 | 5.8 | 3.9 | 2.2 | 3.2 | top |  |
| 28 | Prismatic Pendant of the Beast (12048, suffix 990309) | 4.9 |  |  |  | 4.9 | 5.2 | 4.8 | 5.5 | 4.5 | 3.6 | 4.3 | top |  |
| 28 | Prismatic Pendant of the Tiger (12048, suffix 697) | 4.5 |  |  |  | 4.5 | 5.0 | 4.3 | 5.6 | 4.4 | 3.2 | 4.0 | top |  |
| 29 | Emberfury Talisman (12929) | 4.0 |  |  |  | 4.0 | 5.3 | 3.8 | 5.0 | 5.3 | 3.7 | 3.7 | top |  |
| 40 | Abyssal War Beads (20695) | 4.5 |  |  |  | 4.5 | 4.7 | 4.4 | 4.5 | 4.3 | 3.9 | 4.2 | top |  |
| 41 | Will of the Martyr (17044) | 4.3 |  |  |  | 4.3 | 4.7 | 4.2 | 4.5 | 4.3 | 3.8 | 4.2 | top, guide |  |
| 43 | Frostwolf Legionnaire's Pendant (19095) | 4.3 |  |  |  | 4.3 | 4.5 | 4.2 | 4.3 | 4.2 | 3.7 | 4.0 | top |  |
| 56 | Medallion of Grand Marshal Morris (13091) | 3.1 |  |  |  | 3.1 | 2.6 | 3.0 | 2.8 | 2.0 | 1.6 | 1.9 | guide |  |
| 72 | Lei of Lilies (1315) | 1.9 |  |  |  | 1.9 | 1.9 | 1.9 | 1.9 | 1.7 | 1.6 | 1.7 | unvalued: unmodelled use |  |

## shoulder (47 of 1782 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pauldrons of Shattered Summits (278915) | 16.0 |  |  |  | 16.0 | 27.1 | 15.2 | 17.6 | 17.9 | 14.1 | 15.0 | top |  |
| 2 | Shoulders of Glory (280903) | 18.4 |  |  | 3.2 | 21.7 | 25.9 | 21.4 | 24.2 | 22.6 | 18.6 | 21.6 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Thundercrest Pauldrons (278297) | 20.2 |  |  |  | 20.2 | 24.4 | 19.8 | 22.6 | 20.6 | 16.4 | 19.6 | top |  |
| 4 | Pit Lord Pauldrons (278613) | 17.7 |  |  |  | 17.7 | 23.1 | 17.2 | 19.9 | 19.4 | 15.1 | 18.3 | top |  |
| 5 | Shoulders of Glory (273946) | 16.1 |  |  | 3.2 | 19.4 | 23.1 | 19.1 | 21.6 | 20.2 | 16.8 | 19.4 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 6 | Pauldrons of Glory (280909) | 17.4 |  |  | 0.7 | 18.1 | 22.1 | 17.6 | 19.4 | 18.6 | 15.2 | 17.9 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 7 | Spaulders of the King's Hunt (278410) | 12.0 |  |  |  | 12.0 | 20.8 | 11.2 | 13.6 | 11.2 | 8.1 | 9.8 | top |  |
| 8 | Defiler's Plate Spaulders (20212) | 17.6 |  |  | 1.6 | 19.2 | 20.2 | 19.0 | 20.3 | 17.9 | 15.7 | 17.5 | top |  |
| 9 | Lightforge Spaulders (16729) | 11.9 |  |  | 0.8 | 12.7 | 19.9 | 12.2 | 12.9 | 11.8 | 10.1 | 11.2 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Deepburn Mantle (278946) | 6.8 |  |  |  | 6.8 | 19.4 | 5.8 | 8.1 | 8.2 | 5.0 | 5.5 | top |  |
| 11 | Auroral Epaulets (278607) | 3.5 |  |  |  | 3.5 | 19.2 | 2.4 | 4.0 | 3.6 | 1.6 | 2.1 | top |  |
| 12 | Pauldrons of Glory (273950) | 14.8 |  |  | 0.7 | 15.6 | 18.6 | 15.2 | 16.4 | 15.8 | 13.1 | 15.2 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 13 | Savage Gladiator Shoulders (277117) | 8.9 |  |  | 1.7 | 10.7 | 18.6 | 10.1 | 10.8 | 10.2 | 8.8 | 9.6 | top, guide |  |
| 14 | Drake Root Pauldrons (278394) | 17.4 |  |  |  | 17.4 | 18.4 | 17.2 | 18.4 | 16.1 | 14.1 | 15.8 | top |  |
| 15 | Pauldrons of the Hollow God (278431) | 6.9 |  |  |  | 6.9 | 18.2 | 6.2 | 7.0 | 6.5 | 4.8 | 5.5 | top |  |
| 16 | Darkspear Spaulders (272108) | 16.4 |  |  |  | 16.4 | 18.1 | 16.1 | 16.7 | 16.6 | 14.3 | 15.2 | top |  |
| 17 | Truestrike Shoulders (12927) | 6.5 |  |  |  | 6.5 | 18.1 | 5.7 | 7.1 | 6.7 | 4.7 | 5.5 | top, guide |  |
| 18 | Spaulders of Lost Paths (278421) | 9.8 |  |  |  | 9.8 | 17.8 | 9.2 | 11.4 | 9.2 | 6.3 | 7.8 | top |  |
| 19 | Defiler's Lamellar Spaulders (20184) | 16.6 |  |  |  | 16.6 | 17.6 | 16.4 | 17.8 | 15.4 | 13.2 | 15.0 | top |  |
| 20 | Pauldrons of Zin-Azshari (278526) | 13.7 |  |  |  | 13.7 | 17.4 | 13.4 | 15.0 | 14.8 | 12.2 | 14.3 | top |  |
| 21 | Darkspear Epaulets (272106) | 14.6 |  |  |  | 14.6 | 16.6 | 14.2 | 17.4 | 15.0 | 10.8 | 12.5 | top |  |
| 22 | Spaulders of Heroism (226858) | 14.6 |  |  | 1.6 | 16.1 | 16.9 | 16.0 | 16.7 | 14.9 | 13.2 | 14.7 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 23 | Pauldrons of Heroism (226867) | 14.8 |  |  | 1.6 | 16.4 | 16.8 | 16.2 | 16.6 | 14.8 | 13.1 | 14.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 25 | Doomwarden Spaulders (278987) | 12.8 |  |  |  | 12.8 | 16.7 | 12.3 | 14.6 | 13.9 | 10.5 | 13.0 | top |  |
| 27 | Mantle of Desire (278968) | 13.8 |  |  |  | 13.8 | 16.1 | 13.4 | 14.8 | 13.6 | 13.4 | 14.6 | top |  |
| 28 | Defiler's Leather Shoulders (20194) | 12.8 |  |  | 1.6 | 14.4 | 15.2 | 14.2 | 15.8 | 13.7 | 11.3 | 12.9 | top |  |
| 29 | Darkspear Pauldrons (272105) | 12.7 |  |  |  | 12.7 | 14.7 | 12.2 | 15.7 | 13.3 | 9.2 | 10.8 | top |  |
| 31 | Spaulders of Valor (16733) | 13.6 |  |  | 1.5 | 15.1 | 15.5 | 14.9 | 15.2 | 13.6 | 12.1 | 13.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Darkspear Mantle (272107) | 13.4 |  |  |  | 13.4 | 14.9 | 13.2 | 13.6 | 13.7 | 11.7 | 12.2 | top |  |
| 35 | Defiler's Chain Pauldrons (20158) | 11.7 |  |  | 1.6 | 13.3 | 13.8 | 13.1 | 14.5 | 12.2 | 10.0 | 11.5 | top |  |
| 36 | Patient Terror Pauldrons (278425) | 12.5 |  |  |  | 12.5 | 13.9 | 12.3 | 12.7 | 12.8 | 10.9 | 11.4 | top |  |
| 37 | Defiler's Mail Pauldrons (20203) | 11.4 |  |  | 1.6 | 13.1 | 13.7 | 12.9 | 13.7 | 12.2 | 10.8 | 11.9 | top |  |
| 38 | Ebonsteel Spaulders (12557) | 13.1 |  |  |  | 13.1 | 13.6 | 12.9 | 13.2 | 11.8 | 10.6 | 11.7 | guide |  |
| 45 | Spaulders of Containment (287022) | 8.7 |  |  |  | 8.7 | 12.2 | 8.4 | 10.3 | 10.2 | 7.8 | 9.6 | guide |  |
| 52 | Shadowcraft Spaulders (16708) | 8.4 |  |  | 1.3 | 9.7 | 11.8 | 9.4 | 11.4 | 9.1 | 6.7 | 8.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Imperial Plate Shoulders (12428) | 8.8 |  |  | 1.7 | 10.5 | 10.9 | 10.4 | 10.2 | 9.8 | 9.4 | 9.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 63 | Beaststalker's Mantle (16679) | 8.8 |  |  | 1.3 | 10.2 | 10.5 | 10.1 | 10.7 | 9.2 | 8.0 | 8.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Sentinel's Pauldrons (250577) | 10.2 |  |  |  | 10.2 | 9.9 | 10.0 | 9.4 | 8.4 | 7.7 | 8.4 | guide |  |
| 92 | Stormshroud Shoulders (15058) | 6.7 |  |  | 0.5 | 7.2 | 8.9 | 7.1 | 8.4 | 8.6 | 6.3 | 6.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 99 | Blessed Plate Pauldrons (250586) | 6.6 |  |  | 1.8 | 8.4 | 8.7 | 8.4 | 8.1 | 7.8 | 7.5 | 7.9 | set partner |  |
| 105 | Defias Enforcer's Shoulderpads (276741) | 7.3 |  |  |  | 7.3 | 8.3 | 7.2 | 7.8 | 7.8 | 6.5 | 7.0 | unvalued: set not in the sim |  |
| 117 | Pauldrons of Elements (16669) | 6.8 |  |  | 0.8 | 7.6 | 8.0 | 7.6 | 7.3 | 6.7 | 6.5 | 7.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Wildheart Spaulders (16718) | 3.2 |  |  | 1.3 | 4.5 | 4.5 | 4.5 | 4.3 | 4.1 | 4.0 | 4.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Dreadmist Mantle (16701) | 3.5 |  |  | 0.8 | 4.2 | 4.2 | 4.2 | 4.0 | 3.8 | 3.5 | 3.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 198 | Magister's Mantle (16689) | 1.9 |  |  | 0.8 | 2.6 | 2.6 | 2.6 | 2.5 | 2.4 | 2.3 | 2.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 206 | Devout Mantle (16695) | 1.5 |  |  | 0.8 | 2.2 | 2.3 | 2.2 | 2.1 | 2.1 | 2.0 | 2.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Twilight Cultist Mantle (20406) | 0.7 |  |  |  | 0.7 | 0.7 | 0.7 | 0.6 | 0.6 | 0.6 | 0.6 | unvalued: set not in the sim |  |

## back (33 of 1115 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 7.7 |  |  |  | 7.7 | 17.9 | 6.8 | 9.6 | 7.4 | 4.3 | 5.8 | top |  |
| 2 | Eskhandar's Pelt (18204) | 7.0 |  |  | 1.4 | 8.5 | 17.5 | 7.8 | 9.8 | 10.1 | 7.2 | 7.7 | top |  |
| 3 | Cloak of the Unerring (278412) | 8.4 |  |  |  | 8.4 | 16.6 | 7.8 | 9.6 | 8.3 | 6.3 | 7.4 | top, current | yes |
| 4 | Regent's Veil (278550) | 7.5 |  |  |  | 7.5 | 15.1 | 6.8 | 7.7 | 6.8 | 5.3 | 6.1 | top |  |
| 5 | Howler's Furs (272414) | 5.2 |  |  |  | 5.2 | 12.9 | 4.5 | 5.6 | 5.3 | 3.9 | 4.5 | top, guide |  |
| 6 | Cloak of the Verdant Conclave (278446) | 7.7 |  |  |  | 7.7 | 12.7 | 7.2 | 10.3 | 10.2 | 6.4 | 8.9 | top |  |
| 7 | Stalwart Cloak (272415) | 5.0 |  |  |  | 5.0 | 12.5 | 4.4 | 5.0 | 4.7 | 3.5 | 4.0 | top, guide |  |
| 8 | Astral Veil (278539) | 3.5 |  |  |  | 3.5 | 11.7 | 2.9 | 3.7 | 3.4 | 2.1 | 2.5 | top |  |
| 9 | Decayer's Drape (278270) | 3.3 |  |  |  | 3.3 | 11.3 | 2.9 | 3.6 | 2.6 | 1.8 | 2.5 | top |  |
| 10 | Drape of the Black Thorn (278215) | 8.0 |  |  |  | 8.0 | 9.6 | 7.7 | 9.0 | 9.3 | 7.2 | 7.7 | top |  |
| 11 | Cloak of Flames (3475) | 1.4 |  |  |  | 1.4 | 8.9 | 0.8 | 1.9 | 1.5 | 0.6 | 0.7 | top |  |
| 12 | Arcanoweave Cloak (272411) | 1.4 |  |  |  | 1.4 | 8.8 | 0.8 | 1.6 | 1.5 | 0.5 | 0.8 | top |  |
| 13 | Phantom Commander Cloak (278259) | 6.7 |  |  |  | 6.7 | 7.3 | 6.5 | 8.7 | 6.3 | 4.2 | 5.5 | top |  |
| 14 | Shroud of Bygone Thrones (278514) | 7.5 |  |  |  | 7.5 | 8.1 | 7.3 | 8.6 | 7.1 | 5.8 | 6.8 | top |  |
| 15 | Shifting Cloak (18511) | 6.4 |  |  |  | 6.4 | 7.2 | 6.3 | 8.3 | 6.2 | 4.0 | 5.4 | top, guide |  |
| 16 | Pale Moon Cloak (18734) | 5.7 |  |  |  | 5.7 | 8.0 | 5.4 | 6.0 | 5.1 | 4.5 | 5.1 | top |  |
| 17 | Drape of the Black March (278917) | 5.8 |  |  |  | 5.8 | 7.8 | 5.6 | 7.2 | 8.0 | 5.5 | 5.5 | top |  |
| 18 | Cloak of the Tidemistress (276737) | 4.0 |  |  |  | 4.0 | 7.8 | 3.8 | 4.0 | 3.7 | 3.0 | 3.4 | top, guide |  |
| 19 | Stoneskin Gargoyle Cape (13397) | 7.0 |  |  |  | 7.0 | 7.3 | 6.8 | 7.6 | 6.5 | 5.4 | 6.2 | top, guide |  |
| 20 | Fel Cape (279269) | 6.1 |  |  |  | 6.1 | 7.5 | 5.9 | 6.9 | 7.2 | 5.5 | 5.7 | top, guide |  |
| 21 | Chromatic Cloak (18509) | 6.0 |  |  |  | 6.0 | 7.1 | 5.7 | 7.2 | 6.7 | 5.1 | 5.2 | top |  |
| 22 | Shadow Prowler's Cloak (22269) | 6.0 |  |  |  | 6.0 | 6.3 | 5.8 | 7.2 | 5.4 | 3.8 | 4.8 | top, guide |  |
| 23 | Deathguard's Cloak (20068) | 6.5 |  |  |  | 6.5 | 7.0 | 6.4 | 7.2 | 6.5 | 5.4 | 6.2 | top |  |
| 25 | Cape of the Black Baron (13340) | 5.5 |  |  |  | 5.5 | 6.1 | 5.4 | 7.0 | 5.5 | 3.9 | 4.8 | top |  |
| 26 | Predator's Shroud (287044) | 6.2 |  |  |  | 6.2 | 6.5 | 6.0 | 6.8 | 5.7 | 4.5 | 5.3 | top |  |
| 27 | Blisterbane Wrap (12552) | 5.0 |  |  |  | 5.0 | 5.2 | 4.8 | 6.3 | 4.5 | 3.0 | 4.0 | top |  |
| 28 | Blackveil Cape (11626) | 4.8 |  |  |  | 4.8 | 5.3 | 4.7 | 6.1 | 4.6 | 3.2 | 4.2 | top |  |
| 29 | Phantasmal Cloak (18689) | 5.8 |  |  |  | 5.8 | 6.1 | 5.7 | 5.8 | 5.5 | 5.0 | 5.5 | top |  |
| 30 | Horseman's Unyielding Shroud (284100) | 5.2 |  |  | 0.6 | 5.8 | 6.1 | 5.7 | 5.8 | 5.7 | 5.1 | 5.5 | top |  |
| 32 | Shroud of Domination (22337) | 5.3 |  |  |  | 5.3 | 5.8 | 5.2 | 5.6 | 5.2 | 4.8 | 5.3 | top |  |
| 37 | Cloak of Wild Majesty (280205) | 4.2 |  |  |  | 4.2 | 5.5 | 3.8 | 5.0 | 4.2 | 4.4 | 4.9 | top |  |
| 57 | Shadewood Cloak (18328) | 4.6 |  |  |  | 4.6 | 5.0 | 4.5 | 4.8 | 4.5 | 4.2 | 4.5 | top |  |
| 64 | Redoubt Cloak (18495) | 4.7 |  |  |  | 4.7 | 4.3 | 4.5 | 4.2 | 3.6 | 3.1 | 3.5 | guide |  |

## chest (46 of 2475 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Glory (280902) | 21.8 |  |  | 3.2 | 25.1 | 45.5 | 23.7 | 28.1 | 27.6 | 21.4 | 25.2 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Dynastic Breastplate (279486) | 21.9 |  |  |  | 21.9 | 34.5 | 20.9 | 23.3 | 23.2 | 18.8 | 20.1 | top |  |
| 3 | Scarletfang Vest (278935) | 14.1 |  |  |  | 14.1 | 33.5 | 12.6 | 19.7 | 16.1 | 8.3 | 12.3 | top |  |
| 4 | Chestguard of Glory (280908) | 23.6 |  |  | 0.7 | 24.3 | 33.0 | 23.5 | 24.3 | 21.8 | 18.8 | 20.9 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 5 | Breastplate of Heroism (226862) | 20.8 |  |  | 1.6 | 22.3 | 30.9 | 21.6 | 23.2 | 20.9 | 17.9 | 20.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Warden's Resolve (278979) | 28.9 |  |  |  | 28.9 | 29.8 | 28.4 | 28.6 | 25.5 | 25.1 | 26.2 | top |  |
| 7 | Vest of the Lightless Sky (278509) | 18.2 |  |  |  | 18.2 | 28.8 | 17.2 | 21.7 | 20.1 | 14.6 | 16.4 | top |  |
| 8 | Warplate of Burden (278452) | 24.4 |  |  |  | 24.4 | 27.4 | 24.0 | 27.1 | 24.8 | 20.6 | 22.8 | top |  |
| 9 | Tunic of the Restless (278449) | 15.4 |  |  |  | 15.4 | 25.6 | 14.3 | 18.1 | 14.0 | 9.6 | 12.2 | top |  |
| 10 | Breastplate of Bloodthirst (12757) | 16.8 |  |  |  | 16.8 | 25.4 | 15.9 | 19.6 | 16.0 | 11.8 | 14.3 | top |  |
| 11 | Convergence Plate (278500) | 20.6 |  |  |  | 20.6 | 25.4 | 20.3 | 22.1 | 21.7 | 18.4 | 21.1 | top |  |
| 12 | Furbolg Rib Protector (280084) | 12.6 |  |  |  | 12.6 | 24.4 | 11.7 | 14.3 | 11.8 | 8.2 | 10.1 | top |  |
| 13 | Dawn Armor (252483) | 13.9 |  |  |  | 13.9 | 23.6 | 12.9 | 18.2 | 14.9 | 8.9 | 11.2 | top, guide |  |
| 14 | Chestguard of Heroism (226872) | 21.2 |  |  | 1.6 | 22.9 | 23.4 | 22.6 | 23.0 | 20.4 | 18.1 | 20.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Breastplate of the Chromatic Flight (12895) | 21.6 |  |  |  | 21.6 | 22.5 | 21.4 | 22.4 | 19.4 | 17.1 | 18.9 | top, guide |  |
| 16 | Burnished Pridescales (280073) | 14.3 |  |  |  | 14.3 | 22.4 | 13.8 | 14.2 | 13.4 | 11.8 | 12.9 | top, guide |  |
| 17 | Ritualforged Breastplate (280210) | 14.2 |  |  |  | 14.2 | 22.4 | 13.6 | 14.3 | 13.4 | 11.8 | 12.9 | top |  |
| 18 | Wildfang Chainmail (278544) | 14.2 |  |  |  | 14.2 | 22.3 | 13.4 | 15.9 | 13.1 | 9.7 | 11.6 | top |  |
| 19 | Savage Gladiator Chain (11726) | 17.7 |  |  | 1.7 | 19.4 | 22.2 | 18.9 | 21.8 | 20.8 | 16.6 | 18.0 | top, guide |  |
| 20 | Cuirass of the Broken Oath (278275) | 19.1 |  |  |  | 19.1 | 21.8 | 18.6 | 22.1 | 19.9 | 14.7 | 16.6 | top |  |
| 22 | Onyxia Scale Breastplate (15141) | 17.9 |  |  |  | 17.9 | 20.2 | 17.6 | 20.1 | 18.2 | 14.9 | 16.3 | top |  |
| 24 | Breastplate of Valor (16730) | 17.4 |  |  | 1.5 | 18.9 | 19.6 | 18.7 | 19.1 | 17.4 | 15.8 | 17.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Ironoak Breastplate (278207) | 19.5 |  |  |  | 19.5 | 19.4 | 19.3 | 18.2 | 16.6 | 15.4 | 16.8 | top |  |
| 26 | Shadowcraft Tunic (16721) | 11.2 |  |  | 1.3 | 12.4 | 19.1 | 11.8 | 14.7 | 11.7 | 8.3 | 10.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Dreambound Husk (278429) | 17.9 |  |  |  | 17.9 | 18.6 | 17.6 | 19.0 | 16.2 | 13.7 | 15.7 | top |  |
| 30 | Timbermaw Tunic (252484) | 15.1 |  |  |  | 15.1 | 17.8 | 14.7 | 18.1 | 16.4 | 12.7 | 14.3 | top |  |
| 31 | Silithid Queen's Husk (286590) | 16.1 |  |  |  | 16.1 | 17.9 | 15.9 | 16.4 | 16.4 | 14.2 | 14.9 | top |  |
| 34 | Lightforge Breastplate (16726) | 15.3 |  |  | 0.8 | 16.1 | 17.3 | 15.9 | 15.9 | 15.6 | 14.2 | 15.0 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Ornate Adamantium Breastplate (15413) | 17.0 |  |  |  | 17.0 | 17.0 | 16.9 | 15.8 | 14.5 | 13.6 | 14.7 | top, guide |  |
| 36 | Kromcrush's Chestplate (18503) | 16.9 |  |  |  | 16.9 | 17.0 | 16.8 | 15.9 | 14.6 | 13.7 | 14.8 | top |  |
| 38 | Enchanted Thorium Breastplate (12618) | 16.4 |  |  |  | 16.4 | 16.6 | 16.3 | 15.5 | 14.2 | 13.2 | 14.3 | top, guide |  |
| 40 | Beaststalker's Tunic (16674) | 13.7 |  |  | 1.3 | 15.0 | 15.8 | 14.8 | 16.4 | 13.8 | 11.6 | 13.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Imperial Plate Chest (12422) | 13.3 |  |  | 1.7 | 15.0 | 15.7 | 14.9 | 14.6 | 13.9 | 13.3 | 14.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 55 | Blessed Plate Chest (250594) | 12.1 |  |  | 1.8 | 13.8 | 14.6 | 13.8 | 13.6 | 13.0 | 12.5 | 13.2 | set partner |  |
| 69 | Defias Enforcer's Chest (287020) | 11.7 |  |  |  | 11.7 | 12.6 | 11.4 | 13.6 | 11.0 | 8.6 | 10.3 | unvalued: set not in the sim |  |
| 97 | Bloodmail Hauberk (14611) | 9.6 |  |  | 1.6 | 11.2 | 12.1 | 11.2 | 11.4 | 10.8 | 9.8 | 10.6 | set partner |  |
| 115 | Stormshroud Armor (15056) | 7.2 |  |  | 0.5 | 7.7 | 10.8 | 7.5 | 10.0 | 10.9 | 7.2 | 7.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 128 | Cadaverous Armor (14637) | 8.9 |  |  | 0.6 | 9.4 | 10.4 | 9.4 | 10.0 | 9.7 | 8.4 | 9.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 164 | Vest of Elements (16666) | 6.9 |  |  | 0.8 | 7.7 | 8.0 | 7.7 | 7.2 | 6.5 | 6.5 | 7.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Dragonscale Breastplate (8367) | 6.8 |  |  |  | 6.8 | 6.8 | 6.7 | 6.8 | 5.5 | 5.5 | 5.8 | unvalued: unmodelled use |  |
| 193 | Dreadmist Robe (16700) | 5.1 |  |  | 0.8 | 5.8 | 6.2 | 5.8 | 5.7 | 4.8 | 4.8 | 5.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 201 | Wildheart Vest (16706) | 4.5 |  |  | 1.3 | 5.8 | 5.9 | 5.8 | 5.5 | 5.3 | 5.0 | 5.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 241 | Devout Robe (16690) | 3.5 |  |  | 0.8 | 4.3 | 4.3 | 4.2 | 4.1 | 3.9 | 3.6 | 3.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 247 | The Postmaster's Tunic (13388) | 3.5 |  |  | 0.2 | 3.8 | 3.8 | 3.7 | 3.5 | 3.3 | 3.1 | 3.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 250 | Magister's Robes (16688) | 2.8 |  |  | 0.8 | 3.5 | 3.5 | 3.5 | 3.4 | 3.2 | 3.0 | 3.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 286 | Twilight Cultist Robe (20407) | 0.9 |  |  |  | 0.9 | 0.9 | 0.9 | 0.8 | 0.8 | 0.8 | 0.8 | unvalued: set not in the sim |  |

## wrist (42 of 1551 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Destructive Bindings (278948) | 10.6 |  |  |  | 10.6 | 20.8 | 9.3 | 13.0 | 10.7 | 8.7 | 10.2 | top |  |
| 2 | Nightwarden Bindings (278977) | 8.6 |  |  |  | 8.6 | 20.3 | 7.7 | 10.6 | 8.3 | 4.9 | 6.5 | top |  |
| 3 | Kindred Bands (278499) | 9.9 |  |  |  | 9.9 | 17.9 | 9.2 | 11.6 | 9.2 | 6.3 | 7.8 | top |  |
| 4 | Armplates of Dominion (278685) | 11.9 |  |  |  | 11.9 | 16.2 | 11.7 | 13.8 | 13.8 | 10.9 | 13.1 | top | yes |
| 5 | Dream Prison Shackles (278507) | 9.2 |  |  |  | 9.2 | 15.8 | 8.6 | 8.8 | 8.0 | 6.5 | 7.3 | top |  |
| 6 | Battleborn Armbraces (12936) | 6.6 |  |  |  | 6.6 | 15.5 | 6.0 | 7.5 | 8.0 | 5.3 | 5.7 | top, guide |  |
| 7 | Stillwind's Bindings (278502) | 7.5 |  |  |  | 7.5 | 15.3 | 6.8 | 8.9 | 7.1 | 4.5 | 5.8 | top |  |
| 8 | Bracers of Royal Authority (278549) | 10.7 |  |  |  | 10.7 | 15.1 | 10.3 | 10.8 | 10.2 | 9.2 | 10.1 | top |  |
| 9 | Spike Crested Bracers (280061) | 7.4 |  |  |  | 7.4 | 14.4 | 6.9 | 7.5 | 7.2 | 5.8 | 6.5 | top, guide |  |
| 10 | Gargantuan Wristguards (280010) | 7.7 |  |  |  | 7.7 | 14.0 | 7.2 | 7.7 | 7.3 | 6.1 | 6.8 | top, guide |  |
| 11 | Bearclaw Bracers (278322) | 11.9 |  |  |  | 11.9 | 13.7 | 11.7 | 12.7 | 12.8 | 10.8 | 11.3 | top, current |  |
| 12 | Blackmist Armguards (12966) | 5.8 |  |  |  | 5.8 | 13.3 | 5.2 | 6.2 | 5.3 | 4.1 | 4.8 | top |  |
| 13 | Slashclaw Bracers (13211) | 5.5 |  |  |  | 5.5 | 13.2 | 5.0 | 6.3 | 5.3 | 3.5 | 4.3 | top, guide |  |
| 14 | Time-Forgotten Bindings (287041) | 5.1 |  |  |  | 5.1 | 12.7 | 4.5 | 5.2 | 4.8 | 3.6 | 4.1 | top |  |
| 15 | Bracers of Borrowed Power (280211) | 11.6 |  |  |  | 11.6 | 12.3 | 11.4 | 12.2 | 10.8 | 9.5 | 10.6 | top |  |
| 16 | Berserker Bracers (19578) | 11.3 |  |  |  | 11.3 | 12.1 | 11.2 | 12.0 | 10.7 | 9.4 | 10.6 | top |  |
| 17 | Bracers of Heroism (226863) | 9.3 |  |  | 1.6 | 10.9 | 11.4 | 10.8 | 11.2 | 10.2 | 9.3 | 10.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 18 | Astral Bindings (278300) | 8.6 |  |  |  | 8.6 | 11.4 | 8.2 | 9.9 | 9.5 | 7.0 | 8.8 | top |  |
| 19 | Wristguards of Heroism (226865) | 9.2 |  |  | 1.6 | 10.8 | 11.1 | 10.7 | 10.7 | 9.8 | 9.0 | 9.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 20 | Vigorsteel Vambraces (13951) | 8.4 |  |  |  | 8.4 | 10.9 | 8.2 | 8.7 | 7.5 | 6.3 | 7.2 | top |  |
| 21 | Vambraces of Bound Spirit (278445) | 10.7 |  |  |  | 10.7 | 10.8 | 10.7 | 10.8 | 9.9 | 8.4 | 9.6 | top |  |
| 25 | Forest Stalker's Bracers (19587) | 9.0 |  |  |  | 9.0 | 9.8 | 8.8 | 10.8 | 8.6 | 6.5 | 7.9 | top |  |
| 26 | Berserker Bracers (19580) | 9.8 |  |  |  | 9.8 | 10.4 | 9.7 | 10.3 | 9.2 | 8.2 | 9.1 | top |  |
| 27 | Vambraces of the Sadist (13400) | 8.5 |  |  |  | 8.5 | 10.1 | 8.3 | 9.2 | 9.6 | 7.8 | 8.1 | top, guide |  |
| 28 | Bracers of Valor (16735) | 8.1 |  |  | 1.5 | 9.6 | 9.8 | 9.5 | 9.5 | 8.7 | 8.0 | 8.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Forest Stalker's Bracers (19589) | 7.8 |  |  |  | 7.8 | 8.5 | 7.7 | 9.3 | 7.4 | 5.6 | 6.8 | top |  |
| 30 | Bands of the Abyss (278435) | 7.8 |  |  |  | 7.8 | 8.3 | 7.5 | 9.2 | 7.3 | 5.5 | 6.7 | top |  |
| 31 | Beaststalker's Bindings (16681) | 6.7 |  |  | 1.3 | 8.0 | 8.3 | 7.8 | 9.1 | 7.4 | 5.8 | 6.9 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Deepwell Armguards (278657) | 7.7 |  |  |  | 7.7 | 9.1 | 7.2 | 8.2 | 7.2 | 7.4 | 8.0 | top |  |
| 33 | Black Steel Bindings (22205) | 8.4 |  |  |  | 8.4 | 8.9 | 8.3 | 8.9 | 7.8 | 6.8 | 7.7 | top, guide |  |
| 34 | Lightforge Bracers (16722) | 7.6 |  |  | 0.8 | 8.4 | 8.8 | 8.3 | 8.6 | 7.8 | 7.0 | 7.7 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Fel Hardened Bracers (18754) | 8.4 |  |  |  | 8.4 | 8.7 | 8.3 | 8.2 | 7.5 | 7.0 | 7.7 | top |  |
| 37 | Gordok Bracers of Power (18533) | 7.9 |  |  |  | 7.9 | 8.4 | 7.8 | 7.9 | 7.5 | 7.1 | 7.7 | top |  |
| 38 | Tranquil Wristguards (279256) | 7.8 |  |  |  | 7.8 | 8.3 | 7.8 | 7.9 | 7.5 | 7.0 | 7.5 | top |  |
| 42 | Blessed Plate Bracers (250590) | 6.0 |  |  | 1.8 | 7.8 | 8.2 | 7.8 | 7.8 | 7.4 | 7.2 | 7.5 | top |  |
| 44 | Shadowcraft Bracers (16710) | 5.6 |  |  | 1.3 | 6.9 | 7.2 | 6.8 | 8.1 | 6.5 | 5.0 | 5.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Imperial Plate Bracers (12425) | 5.8 |  |  | 1.7 | 7.5 | 7.8 | 7.5 | 7.5 | 7.2 | 6.8 | 7.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 73 | Bindings of Elements (16671) | 3.3 |  |  | 0.8 | 4.0 | 6.3 | 3.9 | 4.0 | 3.8 | 3.3 | 3.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Wildheart Bracers (16714) | 1.8 |  |  | 1.3 | 3.1 | 3.2 | 3.1 | 3.1 | 3.0 | 3.0 | 3.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Dreadmist Bracers (16703) | 2.4 |  |  | 0.8 | 3.1 | 3.1 | 3.0 | 3.0 | 2.8 | 2.6 | 2.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Magister's Bindings (16683) | 1.7 |  |  | 0.8 | 2.5 | 2.6 | 2.5 | 2.4 | 2.0 | 2.0 | 2.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Devout Bracers (16697) | 1.8 |  |  | 0.8 | 2.5 | 2.5 | 2.5 | 2.4 | 2.3 | 2.2 | 2.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (49 of 1917 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Great-Horn Gauntlets (278537) | 16.1 |  |  |  | 16.1 | 26.5 | 15.4 | 17.3 | 17.1 | 13.8 | 14.9 | top |  |
| 2 | Gauntlets of Glory (280899) | 16.8 |  |  | 3.2 | 20.1 | 24.8 | 19.7 | 23.1 | 21.6 | 17.2 | 20.4 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Gloves of Bitter Service (278464) | 11.8 |  |  |  | 11.8 | 22.6 | 10.8 | 13.3 | 12.4 | 8.8 | 10.9 | top |  |
| 4 | Songwood Grasps (278941) | 6.8 |  |  |  | 6.8 | 22.4 | 5.4 | 8.2 | 7.1 | 5.4 | 6.4 | top |  |
| 5 | Gauntlets of Glory (273945) | 14.7 |  |  | 3.2 | 17.9 | 22.2 | 17.6 | 20.6 | 19.4 | 15.5 | 18.2 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 6 | Talons of the Iron Raven (279503) | 13.8 |  |  |  | 13.8 | 20.6 | 13.1 | 18.0 | 16.9 | 11.2 | 15.1 | top |  |
| 7 | Voone's Vice Grips (13963) | 8.8 |  |  |  | 8.8 | 20.2 | 7.8 | 9.7 | 8.2 | 5.7 | 6.8 | top, guide |  |
| 8 | Legionmaster's Handgrips (278988) | 9.3 |  |  |  | 9.3 | 20.1 | 8.6 | 10.3 | 9.9 | 7.2 | 8.0 | top |  |
| 9 | Huntmaster's Gauntlets (278277) | 14.6 |  |  |  | 14.6 | 18.8 | 14.2 | 16.2 | 16.1 | 13.1 | 15.4 | top |  |
| 10 | Thunderwake Handguards (278510) | 7.7 |  |  |  | 7.7 | 18.2 | 6.8 | 7.7 | 7.1 | 5.4 | 6.2 | top |  |
| 11 | Handguards of Glory (280905) | 16.7 |  |  | 0.7 | 17.4 | 17.6 | 17.1 | 17.3 | 15.3 | 13.6 | 15.1 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 12 | Godhunter Grips (278390) | 12.7 |  |  |  | 12.7 | 17.4 | 12.1 | 14.6 | 12.1 | 9.3 | 11.1 | top |  |
| 13 | Raider Gauntlets (272095) | 15.9 |  |  |  | 15.9 | 17.0 | 15.7 | 16.8 | 15.0 | 13.3 | 14.8 | top |  |
| 14 | Gloves of Stolen Divinity (280209) | 13.8 |  |  |  | 13.8 | 16.1 | 13.4 | 16.8 | 14.8 | 10.8 | 12.4 | top |  |
| 15 | Gauntlets of Heroism (226861) | 13.2 |  |  | 1.6 | 14.7 | 16.6 | 14.5 | 15.5 | 15.6 | 13.4 | 14.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Mooncrusher Handguards (278924) | 12.5 |  |  |  | 12.5 | 16.1 | 12.1 | 14.1 | 13.5 | 10.3 | 12.7 | top |  |
| 17 | Storm Gauntlets (12632) | 4.7 | 3.4 |  |  | 8.1 | 15.6 | 7.5 | 8.1 | 7.8 | 6.7 | 7.1 | top |  |
| 18 | Handguards of Glory (273949) | 14.3 |  |  | 0.7 | 15.1 | 15.3 | 14.8 | 15.0 | 13.3 | 11.8 | 13.2 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 19 | Octofinger Gauntlets (280086) | 8.4 |  |  |  | 8.4 | 15.0 | 8.2 | 8.8 | 8.1 | 6.4 | 7.3 | top, guide |  |
| 20 | Raider Gloves (272099) | 12.6 |  |  |  | 12.6 | 13.6 | 12.3 | 14.9 | 11.8 | 8.9 | 10.9 | top |  |
| 21 | Clutchmother's Guards (286618) | 7.2 |  |  |  | 7.2 | 14.8 | 6.7 | 7.0 | 6.6 | 5.3 | 6.0 | top |  |
| 22 | Suffocating Gauntlets (278418) | 14.7 |  |  |  | 14.7 | 14.8 | 14.3 | 13.4 | 13.0 | 11.1 | 13.2 | top |  |
| 24 | Longwatch Handguards (278205) | 11.7 |  |  |  | 11.7 | 13.7 | 11.3 | 14.6 | 12.4 | 8.4 | 9.9 | top |  |
| 25 | Chillhowl's Dominion (279493) | 14.1 |  |  |  | 14.1 | 14.6 | 13.9 | 13.7 | 12.7 | 11.8 | 12.8 | top |  |
| 26 | Raider Gauntlets (272096) | 13.6 |  |  |  | 13.6 | 14.5 | 13.4 | 14.4 | 12.8 | 11.3 | 12.6 | top |  |
| 27 | Heavy Thorium Gauntlets (279264) | 14.2 |  |  |  | 14.2 | 14.2 | 13.9 | 13.6 | 12.3 | 11.2 | 12.3 | top, guide |  |
| 28 | Starbreaker Gauntlets (278496) | 12.2 |  |  |  | 12.2 | 14.2 | 12.0 | 13.2 | 13.3 | 11.2 | 11.9 | top |  |
| 29 | Handguards of Heroism (226870) | 11.8 |  |  | 1.6 | 13.3 | 14.0 | 13.3 | 13.4 | 12.3 | 11.1 | 12.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 30 | Gemcutter's Grips (278918) | 11.8 |  |  |  | 11.8 | 13.9 | 11.6 | 12.8 | 12.9 | 10.8 | 11.4 | top |  |
| 31 | Stormshroud Gloves (21278) | 4.5 |  |  | 0.5 | 5.0 | 13.9 | 4.4 | 6.2 | 6.7 | 4.1 | 4.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 32 | Reiver Claws (13162) | 12.1 |  |  |  | 12.1 | 13.8 | 11.8 | 12.7 | 12.8 | 10.8 | 11.3 | top, guide |  |
| 34 | Stronghold Gauntlets (12639) | 11.8 |  |  |  | 11.8 | 13.2 | 11.8 | 12.8 | 12.8 | 9.9 | 10.8 | top, guide |  |
| 38 | Gauntlets of Valor (16737) | 11.1 |  |  | 1.5 | 12.5 | 12.9 | 12.4 | 12.5 | 11.5 | 10.6 | 11.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Grips of Fading Life (278239) | 10.1 |  |  |  | 10.1 | 12.9 | 9.9 | 11.8 | 12.6 | 10.1 | 10.3 | top |  |
| 45 | Bloodmail Gauntlets (14615) | 9.1 |  |  | 1.6 | 10.7 | 12.4 | 10.5 | 11.6 | 11.8 | 9.9 | 10.3 | set partner |  |
| 46 | Dreadmist Wraps (16705) | 4.0 |  |  | 0.8 | 4.7 | 12.2 | 4.1 | 4.8 | 4.5 | 3.3 | 3.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Gauntlets of Elements (16672) | 4.0 |  |  | 0.8 | 4.8 | 11.6 | 4.3 | 4.8 | 4.5 | 3.5 | 4.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Imperial Plate Gauntlets (250589) | 8.5 |  |  | 1.7 | 10.2 | 10.7 | 10.2 | 10.0 | 9.6 | 9.2 | 9.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 65 | Shadowcraft Gloves (16712) | 8.1 |  |  | 1.3 | 9.4 | 10.0 | 9.2 | 10.6 | 8.9 | 7.3 | 8.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Savage Gladiator Grips (11730) | 8.2 |  |  | 1.7 | 9.8 | 10.2 | 9.8 | 10.4 | 9.2 | 8.0 | 8.9 | set partner |  |
| 74 | Lightforge Gauntlets (16724) | 8.8 |  |  | 0.8 | 9.6 | 10.1 | 9.6 | 9.4 | 9.0 | 8.6 | 9.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Beaststalker's Gloves (16676) | 7.7 |  |  | 1.3 | 8.9 | 9.3 | 8.8 | 9.8 | 8.2 | 6.8 | 7.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Blessed Plate Gauntlet (250588) | 7.2 |  |  | 1.8 | 9.0 | 9.2 | 8.9 | 8.6 | 8.2 | 8.0 | 8.3 | set partner |  |
| 128 | Cadaverous Gloves (14640) | 6.8 |  |  | 0.6 | 7.3 | 7.9 | 7.2 | 7.5 | 7.3 | 6.7 | 7.2 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 172 | Gloves of Holy Might (867) | 4.2 |  |  |  | 4.2 | 5.7 | 4.1 | 5.2 | 5.8 | 4.1 | 4.2 | guide |  |
| 211 | Magister's Gloves (16684) | 2.1 |  |  | 0.8 | 2.9 | 2.9 | 2.9 | 2.8 | 2.6 | 2.5 | 2.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 212 | Devout Gloves (16692) | 2.1 |  |  | 0.8 | 2.9 | 2.9 | 2.9 | 2.8 | 2.6 | 2.5 | 2.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 220 | Wildheart Gloves (16717) | 1.2 |  |  | 1.3 | 2.5 | 2.5 | 2.5 | 2.4 | 2.4 | 2.4 | 2.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 260 | Edgemaster's Handguards (14551) | 3.5 |  | -11.7 |  | -8.1 | -4.8 | -8.2 | -6.6 | -6.2 | -8.3 | -7.0 | guide |  |

## waist (47 of 1789 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lover's Guile (278965) | 12.6 |  |  |  | 12.6 | 22.4 | 11.7 | 14.8 | 12.1 | 8.6 | 10.5 | top |  |
| 2 | Shattering Star Girdle (278303) | 15.3 |  |  |  | 15.3 | 20.9 | 14.8 | 16.1 | 16.0 | 13.3 | 14.2 | top, current | yes |
| 3 | Moonsplitter Cord (278308) | 10.1 |  |  |  | 10.1 | 19.4 | 9.2 | 13.3 | 11.3 | 6.6 | 8.2 | top |  |
| 4 | Girdle of the Drowned (278424) | 11.3 |  |  |  | 11.3 | 19.4 | 10.8 | 11.5 | 10.8 | 9.3 | 10.2 | top |  |
| 5 | Brigam Girdle (13142) | 11.2 |  |  |  | 11.2 | 19.2 | 10.7 | 11.3 | 10.6 | 9.1 | 10.0 | top, guide |  |
| 6 | Warbelt of the Wildlord (279497) | 12.2 |  |  |  | 12.2 | 19.0 | 11.7 | 12.6 | 11.8 | 10.3 | 11.3 | top |  |
| 7 | Rootbound Girdle (278240) | 10.7 |  |  |  | 10.7 | 18.1 | 10.1 | 10.2 | 9.3 | 7.7 | 8.6 | top |  |
| 8 | Fallen World Girdle (278926) | 17.5 |  |  |  | 17.5 | 17.6 | 17.1 | 17.1 | 14.8 | 14.8 | 15.3 | top |  |
| 9 | Valiant's Waistguard (272403) | 14.8 |  |  |  | 14.8 | 15.8 | 14.5 | 16.6 | 13.8 | 11.1 | 13.0 | top, guide |  |
| 10 | Wildkeeper's Cord (278204) | 5.0 |  |  |  | 5.0 | 16.3 | 4.2 | 5.3 | 4.8 | 3.1 | 3.8 | top |  |
| 11 | Frost Giant Belt (279517) | 13.9 |  |  |  | 13.9 | 16.1 | 13.8 | 14.9 | 14.9 | 12.8 | 13.5 | top |  |
| 12 | Marksman's Girdle (22232) | 8.0 |  |  |  | 8.0 | 16.0 | 7.3 | 9.9 | 7.6 | 4.7 | 6.2 | top |  |
| 13 | Darklash Girdle (278951) | 13.3 |  |  |  | 13.3 | 15.2 | 13.0 | 15.8 | 13.9 | 10.1 | 11.6 | top |  |
| 14 | Cord of Ancient Burden (278497) | 13.8 |  |  |  | 13.8 | 13.9 | 13.3 | 15.5 | 11.8 | 8.7 | 10.8 | top |  |
| 15 | Defiler's Plate Girdle (20204) | 11.9 |  |  | 1.6 | 13.6 | 15.4 | 13.3 | 14.3 | 14.5 | 12.5 | 13.1 | top |  |
| 16 | Waistband of Ala'ro (278320) | 7.3 |  |  |  | 7.3 | 14.8 | 6.8 | 7.2 | 6.7 | 5.4 | 6.0 | top |  |
| 17 | Worldbreaker Belt (278989) | 13.2 |  |  |  | 13.2 | 14.8 | 13.1 | 13.7 | 13.4 | 12.1 | 12.8 | top |  |
| 18 | Winterhide Cinch (278616) | 10.1 |  |  |  | 10.1 | 14.6 | 9.6 | 12.6 | 13.2 | 9.3 | 10.9 | top |  |
| 19 | Belt of Heroism (226864) | 12.2 |  |  | 1.6 | 13.8 | 14.6 | 13.7 | 14.5 | 12.9 | 11.6 | 12.8 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 20 | Waistguard of Heroism (226866) | 12.8 |  |  | 1.6 | 14.3 | 14.6 | 14.1 | 14.2 | 12.8 | 11.5 | 12.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 21 | Waistguard of Hidden Splendor (278916) | 11.3 |  |  |  | 11.3 | 14.2 | 11.1 | 12.7 | 13.7 | 10.4 | 10.7 | top |  |
| 22 | Belt of Fallen Kingdoms (278513) | 13.5 |  |  |  | 13.5 | 13.7 | 13.5 | 13.7 | 12.4 | 10.6 | 12.0 | top |  |
| 23 | Belt of Valor (16736) | 11.6 |  |  | 1.5 | 13.1 | 13.4 | 12.9 | 13.3 | 11.8 | 10.5 | 11.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Belt of Faded Steps (278416) | 11.3 |  |  |  | 11.3 | 13.2 | 11.1 | 12.2 | 12.3 | 10.3 | 10.9 | top |  |
| 25 | Handcrafted Mastersmith Girdle (13502) | 12.3 |  |  |  | 12.3 | 13.0 | 12.2 | 12.8 | 11.3 | 10.0 | 11.1 | top, guide |  |
| 26 | Defiler's Chain Girdle (20150) | 9.5 |  |  | 1.6 | 11.2 | 12.9 | 10.9 | 12.1 | 12.4 | 10.3 | 10.8 | top |  |
| 27 | Lightforge Belt (16723) | 8.0 |  |  | 0.8 | 8.8 | 12.9 | 8.4 | 8.7 | 8.2 | 7.4 | 8.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Waistguard of the Inexorable (278944) | 12.2 |  |  |  | 12.2 | 12.8 | 12.1 | 11.9 | 11.3 | 10.7 | 11.5 | top |  |
| 29 | Omokk's Girth Restrainer (13959) | 10.9 |  |  |  | 10.9 | 12.8 | 10.8 | 11.8 | 11.9 | 9.9 | 10.4 | top, guide |  |
| 30 | Defiler's Lamellar Girdle (20177) | 10.8 |  |  |  | 10.8 | 12.6 | 10.6 | 11.6 | 11.8 | 9.8 | 10.3 | top |  |
| 31 | Belt of Endless Marches (278256) | 10.6 |  |  |  | 10.6 | 11.2 | 10.3 | 12.6 | 9.6 | 7.0 | 8.7 | top |  |
| 33 | Bloodmail Belt (14614) | 9.5 |  |  | 1.6 | 11.1 | 11.8 | 10.9 | 12.1 | 10.5 | 9.1 | 10.2 | top |  |
| 34 | Officer's Waistguard (250571) | 11.2 |  |  |  | 11.2 | 11.9 | 11.1 | 11.9 | 10.4 | 9.1 | 10.2 | top, guide |  |
| 35 | Defiler's Leather Girdle (20190) | 8.3 |  |  | 1.6 | 10.0 | 11.8 | 9.8 | 11.0 | 11.4 | 9.3 | 9.8 | top |  |
| 43 | Sentinel's Waistguard (250572) | 10.7 |  |  |  | 10.7 | 10.7 | 10.6 | 10.2 | 9.1 | 8.3 | 9.1 | guide |  |
| 48 | Shadowcraft Belt (16713) | 8.0 |  |  | 1.3 | 9.2 | 9.8 | 9.1 | 10.4 | 8.8 | 7.2 | 8.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Imperial Plate Belt (12424) | 7.7 |  |  | 1.7 | 9.4 | 9.8 | 9.3 | 9.2 | 8.8 | 8.4 | 9.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 61 | Defiler's Mail Girdle (20195) | 6.8 |  |  | 1.6 | 8.4 | 9.8 | 8.2 | 9.1 | 9.4 | 7.7 | 7.9 | set partner |  |
| 62 | Blessed Plate Belt (250592) | 7.5 |  |  | 1.8 | 9.2 | 9.8 | 9.2 | 9.2 | 8.8 | 8.5 | 9.0 | set partner |  |
| 73 | Beaststalker's Belt (16680) | 7.2 |  |  | 1.3 | 8.5 | 9.0 | 8.4 | 9.3 | 8.1 | 6.9 | 7.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Girdle of Extracted Answers (276742) | 8.8 |  |  |  | 8.8 | 9.2 | 8.8 | 8.6 | 8.1 | 7.7 | 8.2 | guide |  |
| 103 | Cadaverous Belt (14636) | 6.8 |  |  | 0.6 | 7.4 | 8.1 | 7.3 | 7.8 | 7.5 | 6.5 | 7.2 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 146 | Cord of Elements (16673) | 5.2 |  |  | 0.8 | 6.0 | 6.5 | 6.0 | 6.0 | 5.4 | 5.3 | 5.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Wildheart Belt (16716) | 2.8 |  |  | 1.3 | 4.1 | 4.2 | 4.1 | 4.0 | 3.8 | 3.6 | 3.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Dreadmist Belt (16702) | 2.5 |  |  | 0.8 | 3.3 | 3.4 | 3.2 | 3.2 | 2.9 | 2.8 | 3.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Magister's Belt (16685) | 1.8 |  |  | 0.8 | 2.5 | 2.6 | 2.5 | 2.5 | 2.2 | 2.1 | 2.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 211 | Devout Belt (16696) | 1.3 |  |  | 0.8 | 2.0 | 2.0 | 2.0 | 2.0 | 1.9 | 1.9 | 1.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (47 of 2136 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Legplates of Glory (280901) | 23.4 |  |  | 3.2 | 26.6 | 36.1 | 25.8 | 28.1 | 25.1 | 21.6 | 24.1 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Titanic Leggings (22385) | 16.8 |  |  |  | 16.8 | 34.0 | 15.6 | 18.4 | 18.1 | 14.1 | 15.3 | top, guide |  |
| 3 | Mortal King Legguards (278486) | 24.6 |  |  |  | 24.6 | 31.3 | 23.9 | 28.8 | 27.4 | 21.0 | 24.6 | top |  |
| 4 | Outrider's Plate Legguards (22651) | 21.3 |  |  |  | 21.3 | 31.1 | 20.5 | 22.2 | 21.8 | 18.3 | 19.7 | top |  |
| 5 | Legplates of Glory (273944) | 19.9 |  |  | 3.2 | 23.1 | 30.9 | 22.4 | 24.4 | 21.9 | 18.9 | 20.9 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 6 | Legplates of Predatory Instinct (278411) | 18.1 |  |  |  | 18.1 | 30.2 | 17.2 | 18.1 | 17.1 | 14.8 | 16.2 | top |  |
| 7 | Outrider's Chain Leggings (22673) | 18.4 |  |  |  | 18.4 | 28.1 | 17.4 | 22.1 | 18.8 | 12.8 | 15.3 | top |  |
| 8 | Talusguard Legplates (278920) | 26.2 |  |  |  | 26.2 | 27.2 | 25.7 | 26.1 | 23.4 | 22.6 | 24.2 | top |  |
| 9 | Leggings of the White Summit (278319) | 15.2 |  |  |  | 15.2 | 26.9 | 14.2 | 16.6 | 16.4 | 12.7 | 13.8 | top |  |
| 10 | Legguards of Heroism (226868) | 21.7 |  |  | 1.6 | 23.3 | 23.9 | 22.9 | 23.1 | 20.8 | 20.4 | 21.3 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Legplates of Valor (16732) | 21.0 |  |  | 1.5 | 22.4 | 23.8 | 22.1 | 23.6 | 20.9 | 19.7 | 21.1 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Prestor's Stride (278553) | 15.0 |  |  |  | 15.0 | 23.3 | 14.2 | 17.3 | 13.8 | 10.1 | 12.2 | top |  |
| 13 | Nightsaber Leggings (279488) | 14.9 |  |  |  | 14.9 | 23.1 | 14.1 | 17.3 | 13.8 | 9.8 | 12.1 | top |  |
| 14 | Azerothium Legplates (279265) | 21.4 |  |  |  | 21.4 | 22.6 | 21.1 | 22.5 | 19.8 | 17.3 | 19.4 | top, guide |  |
| 15 | Dusksong Dungarees (278294) | 17.6 |  |  |  | 17.6 | 22.6 | 16.8 | 22.4 | 19.7 | 13.1 | 16.6 | top |  |
| 16 | Dreadspun Legwraps (278934) | 9.7 |  |  |  | 9.7 | 22.0 | 8.7 | 11.0 | 10.4 | 7.1 | 8.0 | top |  |
| 17 | Legguards of Glory (280907) | 20.3 |  |  | 0.7 | 21.1 | 21.3 | 21.0 | 20.9 | 19.1 | 16.8 | 18.7 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 18 | Legplates of Vigilance (22328) | 14.3 |  |  |  | 14.3 | 21.2 | 13.7 | 13.3 | 11.8 | 9.8 | 11.1 | top, guide |  |
| 19 | Cloudkeeper Legplates (14554) | 19.4 |  |  |  | 19.4 | 20.6 | 19.1 | 20.7 | 17.9 | 15.4 | 17.4 | top |  |
| 20 | Greatbear Legguards (278958) | 17.1 |  |  |  | 17.1 | 20.6 | 16.5 | 19.6 | 17.4 | 12.9 | 16.1 | top |  |
| 21 | Legplates of Heroism (226859) | 17.8 |  |  | 1.6 | 19.3 | 20.5 | 19.1 | 20.1 | 18.2 | 16.4 | 18.1 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 22 | Undertow Legplates (278932) | 16.8 |  |  |  | 16.8 | 19.8 | 16.6 | 18.1 | 18.4 | 15.6 | 16.4 | top |  |
| 23 | Outrider's Leather Pants (22740) | 16.8 |  |  |  | 16.8 | 18.8 | 16.3 | 19.6 | 16.9 | 12.4 | 14.4 | top |  |
| 25 | Legguards of the Chromatic Defier (12903) | 16.2 |  |  |  | 16.2 | 17.3 | 15.9 | 18.8 | 14.8 | 11.7 | 13.9 | top |  |
| 26 | Legplates of Reinforced Crystal (280024) | 16.8 |  |  |  | 16.8 | 18.8 | 16.6 | 17.3 | 17.1 | 14.9 | 15.8 | top, guide |  |
| 27 | Handcrafted Mastersmith Leggings (13498) | 14.7 |  |  |  | 14.7 | 18.6 | 14.4 | 16.2 | 15.9 | 13.2 | 15.4 | top, guide |  |
| 29 | Legguards of Glory (273948) | 17.1 |  |  | 0.7 | 17.8 | 17.9 | 17.8 | 17.8 | 16.2 | 14.2 | 15.8 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 30 | Blademaster Leggings (12963) | 7.8 |  |  |  | 7.8 | 17.9 | 7.3 | 10.3 | 10.2 | 6.2 | 7.3 | guide |  |
| 31 | Eldritch Reinforced Legplates (18380) | 15.7 |  |  |  | 15.7 | 17.8 | 15.5 | 16.1 | 16.1 | 14.0 | 14.8 | top |  |
| 34 | Legguards of Bitter Cold (278611) | 15.1 |  |  |  | 15.1 | 17.2 | 14.8 | 16.1 | 15.9 | 13.7 | 14.6 | top |  |
| 36 | Lightforge Legplates (16728) | 15.0 |  |  | 0.8 | 15.8 | 16.7 | 15.7 | 16.2 | 14.7 | 13.3 | 14.6 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Savage Gladiator Leggings (11728) | 13.5 |  |  | 1.7 | 15.2 | 16.1 | 15.0 | 16.6 | 14.2 | 12.1 | 13.7 | set partner |  |
| 46 | Beaststalker's Pants (16678) | 11.9 |  |  | 1.3 | 13.2 | 14.1 | 13.0 | 15.2 | 12.3 | 9.7 | 11.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Defias Enforcer's Legguards (276746) | 7.0 |  |  |  | 7.0 | 15.1 | 6.2 | 9.3 | 6.7 | 3.9 | 5.1 | unvalued: set not in the sim |  |
| 49 | Imperial Plate Leggings (12429) | 12.8 |  |  | 1.7 | 14.4 | 15.1 | 14.4 | 14.2 | 13.5 | 12.8 | 13.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 52 | Bloodmail Legguards (14612) | 12.3 |  |  | 1.6 | 13.9 | 14.7 | 13.8 | 14.8 | 13.1 | 11.5 | 12.8 | set partner |  |
| 64 | Shadowcraft Pants (16709) | 10.2 |  |  | 1.3 | 11.5 | 12.1 | 11.2 | 13.3 | 10.6 | 8.1 | 9.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Blessed Plate Leggings (250591) | 10.8 |  |  | 1.8 | 12.7 | 13.0 | 12.6 | 12.1 | 11.6 | 11.1 | 11.7 | set partner |  |
| 90 | Krol'dok Warplate Legplates (287013) | 11.6 |  |  |  | 11.6 | 11.5 | 11.4 | 10.8 | 9.8 | 9.1 | 9.8 | unvalued: set not in the sim |  |
| 96 | Magister's Leggings (16687) | 4.0 |  |  | 0.8 | 4.7 | 11.4 | 4.2 | 4.8 | 4.5 | 3.4 | 3.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Cadaverous Leggings (14638) | 9.6 |  |  | 0.6 | 10.1 | 10.9 | 10.0 | 10.6 | 10.1 | 8.8 | 9.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 109 | Stormshroud Pants (15057) | 6.9 |  |  | 0.5 | 7.4 | 10.6 | 7.3 | 9.8 | 10.7 | 7.0 | 7.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 162 | Wildheart Kilt (16719) | 6.8 |  |  | 1.3 | 8.1 | 8.4 | 8.0 | 8.0 | 7.6 | 7.2 | 7.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Kilt of Elements (16668) | 5.1 |  |  | 0.8 | 5.8 | 6.2 | 5.9 | 5.5 | 5.0 | 5.0 | 5.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 204 | Dreadmist Leggings (16699) | 3.8 |  |  | 0.8 | 4.5 | 4.5 | 4.5 | 4.3 | 4.0 | 3.9 | 4.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 216 | Devout Skirt (16694) | 3.2 |  |  | 0.8 | 4.0 | 4.0 | 3.9 | 3.8 | 3.5 | 3.4 | 3.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | The Postmaster's Trousers (13389) | 3.2 |  |  | 0.2 | 3.4 | 3.5 | 3.4 | 3.2 | 3.0 | 2.8 | 3.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |

## feet (47 of 1791 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleboots of Heroism (226857) | 13.9 |  |  | 1.6 | 15.5 | 23.7 | 14.9 | 15.6 | 14.8 | 13.1 | 14.2 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Monolith Sabatons (278439) | 15.8 |  |  |  | 15.8 | 23.1 | 15.1 | 15.5 | 13.7 | 11.8 | 13.2 | top |  |
| 3 | Greaves of Glory (280900) | 16.7 |  |  | 3.2 | 19.9 | 22.1 | 19.8 | 20.8 | 20.6 | 18.4 | 19.2 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 4 | Boots of Emerald Lightning (278444) | 11.8 |  |  |  | 11.8 | 21.4 | 10.9 | 13.7 | 11.0 | 7.6 | 9.4 | top |  |
| 5 | Ashleaf Treads (278409) | 12.2 |  |  |  | 12.2 | 21.2 | 11.3 | 12.3 | 11.0 | 8.8 | 10.1 | top |  |
| 6 | Summitrider Footpads (278274) | 6.7 |  |  |  | 6.7 | 21.0 | 5.7 | 7.0 | 6.5 | 4.3 | 5.1 | top |  |
| 7 | Sabatons of Heroism (226871) | 13.8 |  |  | 1.6 | 15.4 | 21.0 | 14.9 | 15.1 | 14.1 | 12.7 | 13.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Greaves of Glory (273947) | 14.5 |  |  | 3.2 | 17.8 | 19.8 | 17.6 | 18.6 | 18.6 | 16.4 | 17.1 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 9 | Sabatons of Glory (280906) | 16.4 |  |  | 0.7 | 17.1 | 19.8 | 16.8 | 17.8 | 16.8 | 14.1 | 16.2 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 10 | Earthshaker Sabatons (278961) | 14.7 |  |  |  | 14.7 | 19.4 | 14.3 | 16.6 | 16.4 | 13.2 | 15.7 | top |  |
| 11 | Bloodmail Boots (14616) | 9.2 |  |  | 1.6 | 10.8 | 18.8 | 10.2 | 11.7 | 10.3 | 8.3 | 9.4 | top |  |
| 12 | Grovewalker Treads (278211) | 8.9 |  |  |  | 8.9 | 17.1 | 8.2 | 11.1 | 8.8 | 5.8 | 7.3 | top |  |
| 13 | Sabatons of Glory (273951) | 14.1 |  |  | 0.7 | 14.8 | 17.1 | 14.6 | 15.4 | 14.6 | 12.3 | 14.2 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 14 | Rootbreaker Boots (278214) | 15.3 |  |  |  | 15.3 | 16.2 | 15.2 | 16.3 | 14.2 | 12.4 | 13.9 | top |  |
| 15 | Windreaver Greaves (13967) | 8.2 |  |  |  | 8.2 | 16.3 | 7.6 | 10.1 | 7.8 | 5.0 | 6.5 | top, guide |  |
| 16 | Pulsewalker Boots (278919) | 13.6 |  |  |  | 13.6 | 15.5 | 13.2 | 16.1 | 14.1 | 10.2 | 11.7 | top |  |
| 17 | Stillwater Striders (278930) | 13.2 |  |  |  | 13.2 | 15.1 | 12.7 | 16.1 | 13.8 | 9.6 | 11.2 | top |  |
| 18 | Direclaw Greaves (278459) | 13.5 |  |  |  | 13.5 | 15.7 | 13.3 | 14.4 | 14.6 | 12.6 | 13.2 | top |  |
| 19 | Defiler's Plate Greaves (20208) | 12.9 |  |  | 1.6 | 14.6 | 15.3 | 14.4 | 15.3 | 13.6 | 12.1 | 13.4 | top |  |
| 20 | Foreststalker Treads (278480) | 12.6 |  |  |  | 12.6 | 14.4 | 12.2 | 15.0 | 13.2 | 9.4 | 10.8 | top |  |
| 21 | Boots of Valor (16734) | 11.9 |  |  | 1.5 | 13.4 | 13.8 | 13.3 | 13.3 | 12.2 | 11.2 | 12.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Drudge Boots (21532) | 12.3 |  |  |  | 12.3 | 13.1 | 12.1 | 13.8 | 11.5 | 9.4 | 10.9 | top |  |
| 23 | Ribsteel Footguards (13259) | 12.9 |  |  |  | 12.9 | 13.6 | 12.8 | 13.3 | 11.8 | 10.4 | 11.6 | top, guide |  |
| 24 | Boots of Hidden Tracks (278503) | 10.9 |  |  |  | 10.9 | 11.7 | 10.7 | 13.2 | 10.1 | 7.1 | 9.0 | top |  |
| 25 | Furbolg Berserker's Boots (287033) | 9.4 |  |  |  | 9.4 | 13.2 | 9.3 | 11.2 | 11.2 | 8.8 | 10.7 | guide |  |
| 26 | Savage Gladiator Greaves (11731) | 10.3 |  |  | 1.7 | 12.1 | 12.7 | 11.9 | 13.2 | 11.3 | 9.6 | 10.8 | top |  |
| 27 | Depleted Thorium Sabatons (279263) | 12.6 |  |  |  | 12.6 | 13.1 | 12.5 | 12.2 | 11.4 | 10.8 | 11.7 | top |  |
| 28 | Defiler's Lamellar Greaves (20181) | 12.2 |  |  |  | 12.2 | 12.9 | 12.1 | 12.9 | 11.3 | 9.8 | 11.1 | top |  |
| 29 | Sapphiron's Scale Boots (13070) | 12.2 |  |  |  | 12.2 | 12.9 | 12.1 | 12.8 | 11.3 | 10.0 | 11.2 | top, guide |  |
| 32 | Grimy Metal Boots (18521) | 11.3 |  |  |  | 11.3 | 12.4 | 11.5 | 11.7 | 10.9 | 9.9 | 10.9 | top, guide |  |
| 33 | Shadowcraft Boots (16711) | 8.2 |  |  | 1.3 | 9.4 | 12.2 | 9.1 | 11.2 | 8.8 | 6.5 | 7.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Beaststalker's Boots (16675) | 9.3 |  |  | 1.3 | 10.7 | 11.2 | 10.4 | 12.1 | 9.8 | 7.7 | 9.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Defiler's Chain Greaves (20154) | 9.4 |  |  | 1.6 | 11.1 | 11.5 | 10.9 | 11.9 | 10.2 | 8.5 | 9.7 | set partner |  |
| 37 | Defiler's Mail Greaves (20199) | 9.4 |  |  | 1.6 | 11.1 | 11.5 | 10.9 | 11.9 | 10.2 | 8.5 | 9.7 | set partner |  |
| 40 | Defiler's Leather Boots (20186) | 9.2 |  |  | 1.6 | 10.8 | 11.3 | 10.7 | 11.7 | 10.2 | 8.6 | 9.7 | set partner |  |
| 41 | Lightforge Boots (16725) | 10.4 |  |  | 0.8 | 11.2 | 11.7 | 11.2 | 10.8 | 10.3 | 9.8 | 10.4 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Imperial Plate Boots (12426) | 9.2 |  |  | 1.7 | 10.9 | 11.4 | 10.9 | 10.7 | 10.2 | 9.8 | 10.4 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 68 | Blessed Plate Boots (250587) | 7.8 |  |  | 1.8 | 9.6 | 10.1 | 9.6 | 9.4 | 9.1 | 8.7 | 9.2 | set partner |  |
| 108 | Cadaverous Walkers (14641) | 7.6 |  |  | 0.6 | 8.2 | 8.4 | 8.0 | 8.0 | 7.7 | 7.0 | 7.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 148 | Defias Enforcer's Prowlers (287021) | 6.5 |  |  |  | 6.5 | 6.8 | 6.4 | 6.5 | 6.2 | 5.7 | 6.2 | unvalued: set not in the sim |  |
| 163 | Boots of Elements (16670) | 4.8 |  |  | 0.8 | 5.6 | 5.8 | 5.5 | 6.1 | 5.1 | 4.2 | 4.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 191 | Dreadmist Sandals (16704) | 4.0 |  |  | 0.8 | 4.7 | 4.7 | 4.7 | 4.5 | 4.2 | 4.0 | 4.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Wildheart Boots (16715) | 3.2 |  |  | 1.3 | 4.5 | 4.6 | 4.5 | 4.3 | 4.2 | 4.0 | 4.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 214 | The Postmaster's Treads (13391) | 3.4 |  |  | 0.2 | 3.6 | 3.6 | 3.5 | 3.4 | 3.2 | 3.0 | 3.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 221 | Devout Sandals (16691) | 2.4 |  |  | 0.8 | 3.1 | 3.2 | 3.1 | 3.0 | 2.9 | 2.7 | 2.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Magister's Boots (16682) | 2.0 |  |  | 0.8 | 2.8 | 2.8 | 2.8 | 2.6 | 2.5 | 2.4 | 2.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 230 | Stormcloth Boots (10039) | 2.5 |  |  |  | 2.5 | 2.5 | 2.4 | 2.3 | 2.1 | 2.0 | 2.1 | unvalued: set not in the sim |  |

## finger (39 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 7.6 |  |  |  | 7.6 | 20.4 | 6.6 | 9.8 | 7.9 | 4.8 | 6.2 | top |  |
| 2 | Gloomrunner's Ring (278426) | 6.8 |  |  |  | 6.8 | 18.3 | 5.8 | 8.2 | 6.5 | 3.7 | 5.0 | top |  |
| 3 | Don Julio's Band (19325) | 6.3 |  |  |  | 6.3 | 15.3 | 5.6 | 7.7 | 8.0 | 5.1 | 5.5 | top, guide |  |
| 4 | Ring of Last Light (278311) | 7.3 |  |  |  | 7.3 | 15.0 | 6.7 | 8.8 | 8.9 | 6.3 | 6.8 | top |  |
| 5 | Warden's Signet of Ferocity (275981) | 6.5 |  |  |  | 6.5 | 14.4 | 5.8 | 7.0 | 6.7 | 5.0 | 5.8 | top |  |
| 6 | Watcher's Signet of Ferocity (275976) | 5.8 |  |  |  | 5.8 | 13.6 | 5.1 | 6.2 | 5.9 | 4.3 | 5.0 | top |  |
| 7 | Cutthroat's Signet (272408) | 5.6 |  |  |  | 5.6 | 13.4 | 4.9 | 7.0 | 5.4 | 3.0 | 4.2 | top, guide |  |
| 8 | Tracker's Signet of Ferocity (275972) | 4.8 |  |  |  | 4.8 | 12.7 | 4.2 | 5.3 | 5.0 | 3.5 | 4.2 | top |  |
| 9 | Basaltus' Seal (278269) | 12.1 |  |  |  | 12.1 | 12.5 | 11.7 | 12.6 | 10.7 | 10.7 | 10.9 | top, current | yes |
| 10 | Band of the Bound Wyrm (278395) | 2.6 |  |  |  | 2.6 | 12.4 | 1.9 | 3.0 | 2.7 | 1.3 | 1.7 | top |  |
| 11 | Signet of Darkhallow (278981) | 3.0 |  |  |  | 3.0 | 12.2 | 2.4 | 3.4 | 2.6 | 1.4 | 2.0 | top |  |
| 12 | Initiate's Signet of Ferocity (275968) | 4.3 |  |  |  | 4.3 | 12.1 | 3.8 | 4.8 | 4.5 | 3.1 | 3.6 | top |  |
| 13 | The Uncertain Circle (278945) | 8.0 |  |  |  | 8.0 | 11.3 | 7.6 | 11.2 | 9.3 | 5.5 | 8.0 | top |  |
| 14 | Blackstone Ring (17713) | 3.6 |  |  |  | 3.6 | 11.3 | 3.0 | 4.0 | 3.9 | 2.5 | 3.0 | top, guide |  |
| 15 | Venomvessel Ring (280015) | 3.0 |  |  |  | 3.0 | 11.3 | 2.4 | 3.3 | 3.0 | 1.8 | 2.1 | top, guide |  |
| 16 | Band of the Better Half (284716) | 6.8 |  |  |  | 6.8 | 11.2 | 6.5 | 9.2 | 9.3 | 6.5 | 8.5 | top, current | yes |
| 17 | Tarnished Elven Ring (18500) | 3.1 |  |  |  | 3.1 | 11.1 | 2.5 | 4.3 | 3.2 | 1.3 | 2.0 | top |  |
| 18 | Rune Band of Wizardry (22339) | 2.2 |  |  |  | 2.2 | 9.8 | 1.6 | 2.5 | 2.2 | 1.1 | 1.4 | top, guide |  |
| 19 | Ring of Root and Star (278506) | 6.3 |  |  |  | 6.3 | 9.8 | 6.0 | 8.1 | 8.0 | 5.2 | 7.1 | top |  |
| 20 | Warden's Signet of Vigilance (275984) | 6.3 |  |  |  | 6.3 | 9.1 | 6.0 | 7.6 | 7.2 | 4.7 | 6.4 | top, guide |  |
| 21 | Watcher's Signet of Vigilance (275980) | 5.8 |  |  |  | 5.8 | 8.5 | 5.4 | 7.0 | 6.8 | 4.2 | 5.9 | top |  |
| 24 | Tracker's Signet of Vigilance (275975) | 5.2 |  |  |  | 5.2 | 8.0 | 4.8 | 6.5 | 6.3 | 3.8 | 5.5 | top |  |
| 25 | Signet of the Soulless Rider (284102) | 3.1 |  |  | 0.6 | 3.7 | 7.8 | 3.4 | 4.2 | 4.0 | 3.2 | 3.6 | set partner |  |
| 26 | Myrmidon's Signet (2246) | 7.0 |  |  |  | 7.0 | 7.5 | 6.8 | 7.7 | 6.6 | 5.5 | 6.3 | top, guide |  |
| 27 | Legionnaire's Band (19510) | 6.3 |  |  |  | 6.3 | 7.0 | 6.2 | 7.5 | 6.2 | 4.8 | 5.8 | top |  |
| 28 | Loop of Lingering Echoes (278433) | 5.5 |  |  |  | 5.5 | 7.2 | 5.3 | 6.8 | 7.4 | 5.3 | 5.7 | top |  |
| 29 | Nordrassil's Ward (279518) | 7.3 |  |  |  | 7.3 | 7.2 | 7.2 | 7.0 | 6.2 | 5.5 | 6.1 | top |  |
| 32 | Nighthunt Signet (278547) | 5.8 |  |  |  | 5.8 | 6.2 | 5.5 | 6.6 | 5.5 | 4.3 | 5.2 | top |  |
| 33 | Painweaver Band (13098) | 5.2 |  |  |  | 5.2 | 6.6 | 5.0 | 6.2 | 6.6 | 4.8 | 5.0 | top, guide |  |
| 34 | Magma Forged Band (22255) | 5.5 |  |  |  | 5.5 | 5.9 | 5.3 | 6.6 | 5.2 | 3.9 | 4.8 | top |  |
| 35 | Innervating Band (18701) | 5.2 |  |  |  | 5.2 | 5.5 | 5.0 | 6.4 | 4.8 | 3.2 | 4.2 | top |  |
| 36 | Warden's Signet of Brilliance (275982) | 5.0 |  |  |  | 5.0 | 6.3 | 4.8 | 5.8 | 6.2 | 4.5 | 4.6 | top |  |
| 39 | Dragonslayer's Signet (18403) | 4.6 |  |  |  | 4.6 | 6.0 | 4.3 | 5.6 | 5.8 | 4.2 | 4.2 | top |  |
| 40 | Sawyer Family Seal (276333) | 5.7 |  |  |  | 5.7 | 5.9 | 5.5 | 5.9 | 5.0 | 5.2 | 5.2 | top |  |
| 47 | Band of Flesh (13373) | 5.4 |  |  |  | 5.4 | 5.7 | 5.3 | 5.6 | 5.0 | 4.3 | 4.9 | top, guide |  |
| 49 | Band of the Ogre King (18522) | 5.2 |  |  |  | 5.2 | 5.6 | 5.1 | 5.4 | 5.0 | 4.6 | 5.0 | top, guide |  |
| 59 | Ezra's Seal of Authenticity (276396) | 4.8 |  |  |  | 4.8 | 5.1 | 4.8 | 5.1 | 4.5 | 3.8 | 4.3 | guide |  |
| 136 | The Postmaster's Seal (13392) | 1.1 |  |  | 0.2 | 1.4 | 1.4 | 1.4 | 1.3 | 1.2 | 1.1 | 1.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 157 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (68 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 11.7 |  |  | 11.7 | 11.7 | 11.7 | 11.7 | 11.7 | 11.7 | 11.7 | top, current | yes |
| 2 | Adaptive Combat Assistant (272437) | 1.4 | 5.0 |  |  | 6.3 | 9.8 | 6.1 | 8.2 | 8.7 | 6.5 | 7.8 | top, guide |  |
| 3 | Prism of Duality (278304) | 1.0 | -0.4 |  |  | 0.6 | 9.6 | -0.0 | 1.1 | 0.8 | -0.3 | -0.1 | top |  |
| 4 | Royal Seal of Eldre'Thalas (18466) | 8.6 |  |  |  | 8.6 | 9.1 | 8.2 | 9.3 | 7.7 | 8.5 | 8.2 | top, current | yes |
| 5 | Left Tusk of Umbrinoth (278990) | 0.9 |  |  |  | 0.9 | 9.2 | 0.3 | 1.3 | 1.1 | 0.1 | 0.3 | top |  |
| 6 | Smolderweb's Eye (13213) | 0.9 |  |  |  | 0.9 | 8.4 | 0.3 | 1.2 | 1.1 | 0.1 | 0.3 | top, guide |  |
| 7 | Rune of the Guard Captain (19120) | 1.7 |  |  |  | 1.7 | 7.1 | 1.3 | 2.0 | 1.9 | 1.1 | 1.4 | top, guide |  |
| 8 | The Hanging Thread (278939) | 5.7 |  |  |  | 5.7 | 5.6 | 5.5 | 6.0 | 5.1 | 4.5 | 5.2 | top |  |
| 9 | Hand of Justice (11815) | 0.9 | 4.0 |  |  | 5.0 | 5.1 | 5.0 | 5.1 | 5.1 | 4.9 | 5.0 | top, guide |  |
| 10 | Right Tusk of Umbrinoth (280573) | 1.4 |  |  |  | 1.4 | 4.8 | 1.1 | 3.2 | 3.7 | 1.4 | 2.9 | top |  |
| 11 | Cannonball Runner (13382) | 0.4 |  |  |  | 0.4 | 4.2 | 0.1 | 0.6 | 0.5 | 0.0 | 0.1 | top, guide |  |
| 12 | Inverted Stopwatch (278975) | 2.1 |  |  |  | 2.1 | 4.1 | 1.6 | 3.6 | 2.7 | 3.2 | 3.7 | top |  |
| 13 | Heart of Wyrmthalak (22321) | -0.0 | 3.8 |  |  | 3.8 | 3.9 | 3.7 | 4.1 | 3.6 | 3.8 | 3.5 | top, guide |  |
| 14 | Blackhand's Breadth (13965) | 2.5 |  |  |  | 2.5 | 3.8 | 2.3 | 3.4 | 4.0 | 2.5 | 2.4 | top, guide |  |
| 15 | Darkmoon Card: Maelstrom (19289) | 0.0 | 4.0 |  |  | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | top, guide |  |
| 16 | Seed of Eternity (278208) | 3.7 |  |  |  | 3.7 | 3.2 | 3.5 | 3.3 | 2.5 | 2.0 | 2.4 | top |  |
| 17 | Onyxia Blood Talisman (18406) | 2.1 |  |  |  | 2.1 | 2.0 | 2.1 | 3.2 | 1.9 | 0.7 | 1.1 | top |  |
| 18 | Behemoth Bones (280065) | 2.7 |  |  |  | 2.7 | 3.1 | 2.6 | 3.0 | 3.0 | 2.6 | 2.9 | top, guide |  |
| 19 | Scalding Flamehoof (280074) | 2.5 |  |  |  | 2.5 | 2.6 | 2.4 | 2.9 | 2.4 | 1.9 | 2.2 | top, guide |  |
| 20 | Counterattack Lodestone (18537) | 2.4 |  |  |  | 2.4 | 2.8 | 2.4 | 2.6 | 2.6 | 2.3 | 2.5 | top, guide |  |
| 21 | Darkmoon Card: Heroism (19287) | 0.0 | 2.6 |  |  | 2.6 | 2.6 | 2.6 | 2.6 | 2.6 | 2.6 | 2.6 | top |  |
| 22 | Shen'dralar Relic (277559) | 2.5 |  |  |  | 2.5 | 2.5 | 2.4 | 2.6 | 1.9 | 1.9 | 2.0 | top |  |
| 23 | Lucky Shovelnose Tuft (280060) | 2.1 |  |  |  | 2.1 | 2.4 | 2.1 | 2.4 | 2.2 | 2.0 | 2.2 | top |  |
| 24 | Relentless Raider's Seal (272060) | 2.4 |  |  |  | 2.4 | 2.4 | 2.2 | 2.4 | 1.9 | 1.8 | 1.9 | top |  |
| 25 | Thaelemaches' Talisman (276337) | 2.0 |  |  |  | 2.0 | 2.0 | 1.9 | 2.4 | 1.9 | 1.6 | 1.9 | top |  |
| 26 | Defiler's Talisman (20072) | 2.3 |  |  |  | 2.3 | 2.3 | 2.2 | 2.2 | 2.0 | 1.9 | 2.0 | top, unvalued: unmodelled use |  |
| 27 | Defender's Grip Stabilizer (272440) | 2.3 |  |  |  | 2.3 | 1.6 | 2.1 | 1.9 | 1.1 | 0.6 | 0.9 | top, guide |  |
| 28 | Vigilance Charm (18370) | 1.9 |  |  |  | 1.9 | 2.2 | 1.9 | 2.1 | 2.0 | 1.9 | 2.0 | top |  |
| 29 | Demon's Blood (10779) | 2.0 |  |  |  | 2.0 | 1.4 | 1.9 | 2.0 | 1.1 | 0.9 | 1.3 | top |  |
| 30 | Jewel of the Guard Captain (270225) | 1.2 |  |  |  | 1.2 | 1.9 | 1.1 | 1.7 | 2.0 | 1.2 | 1.2 | top |  |
| 31 | Frostwolf Insignia Rank 6 (17909) | 0.8 |  |  |  | 0.8 | 1.8 | 1.1 | 2.0 | 1.5 | 0.4 | 0.9 | unvalued: unmodelled use |  |
| 32 | Ultra-Flash Shadow Reflector (18639) | 1.8 |  |  |  | 1.8 | 1.2 | 1.7 | 1.9 | 1.0 | 1.0 | 1.4 | unvalued: unmodelled use |  |
| 35 | Defiler's Talisman (21115) | 1.9 |  |  |  | 1.9 | 1.9 | 1.9 | 1.9 | 1.7 | 1.6 | 1.7 | unvalued: unmodelled use |  |
| 42 | The Lion Horn of Stormwind (14557) | 1.4 |  |  |  | 1.4 | 1.0 | 1.4 | 1.1 | 0.7 | 0.4 | 0.6 | guide |  |
| 43 | Glimmering Mithril Insignia (10418) | 1.1 |  |  |  | 1.1 | 1.2 | 1.1 | 1.1 | 1.0 | 1.0 | 1.1 | unvalued: unmodelled use |  |
| 45 | Smotts' Compass (4130) | 0.4 |  |  |  | 0.4 | 0.8 | 0.6 | 1.0 | 0.8 | 0.2 | 0.5 | guide |  |
| 46 | Mark of Tyranny (13966) | 0.4 |  |  |  | 0.4 | 0.8 | 0.6 | 1.0 | 0.8 | 0.2 | 0.5 | guide |  |
| 47 | Frostwolf Insignia Rank 3 (17906) | 0.4 |  |  |  | 0.4 | 0.8 | 0.6 | 1.0 | 0.8 | 0.2 | 0.5 | unvalued: unmodelled use |  |
| 48 | Frostwolf Insignia Rank 4 (17907) | 0.4 |  |  |  | 0.4 | 0.8 | 0.6 | 1.0 | 0.8 | 0.2 | 0.5 | unvalued: unmodelled use |  |
| 49 | Frostwolf Insignia Rank 5 (17908) | 0.4 |  |  |  | 0.4 | 0.8 | 0.6 | 1.0 | 0.8 | 0.2 | 0.5 | unvalued: unmodelled use |  |
| 50 | Arena Grand Master (19024) | 0.4 |  |  |  | 0.4 | 0.8 | 0.6 | 1.0 | 0.8 | 0.2 | 0.5 | guide: unmodelled use |  |
| 52 | Force of Will (11810) | 0.7 | 0.1 |  |  | 0.9 | 0.7 | 0.8 | 0.8 | 0.5 | 0.3 | 0.5 | guide |  |
| 54 | Hyper-Radiant Flame Reflector (18638) | -0.0 |  |  |  | -0.0 | 0.1 | -0.1 | 0.5 | -0.1 | 0.0 | -0.2 | unvalued: unmodelled use |  |
| 65 | Heart of Noxxion (17744) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | 0.2 | 0.1 | 0.1 | 0.1 | unvalued: unmodelled use |  |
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

## mainhand (43 of 762 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Secare'alas, Edge of Shattering Skies (278461) | 2.6 | 2.0 | -1.4 |  | 3.4 | 13.1 | 2.6 | 3.7 | 3.4 | 2.0 | 2.5 | top |  |
| 2 | Amalgamation Splitter (280207) | 5.0 | 9.0 | -5.8 |  | 8.2 | 8.5 | 8.1 | 9.3 | 7.8 | 6.3 | 7.2 | top | yes |
| 3 | Yjn'raathma, Sword of the Still Wind (278224) | 3.7 | 4.0 | -7.0 |  | 0.7 | 9.1 | 0.0 | 1.6 | 0.7 | -1.1 | -0.5 | top |  |
| 4 | Stormwraith's Talon (278220) | 6.0 |  | -4.0 |  | 2.0 | 6.3 | 1.6 | 4.8 | 4.8 | 1.1 | 3.0 | top |  |
| 5 | Ironfoe (11684) | 0.0 | 23.4 | -18.2 |  | 5.2 | 5.2 | 5.2 | 5.2 | 5.2 | 5.2 | 5.2 | top, guide |  |
| 6 | Alcor's Sunrazor (14555) | -0.0 | 3.1 |  |  | 3.1 | 3.2 | 3.0 | 3.4 | 3.0 | 3.1 | 3.0 | top, current |  |
| 7 | Edge of Obsession (278670) | 4.3 |  | -3.2 |  | 1.1 | 1.4 | 1.0 | 2.3 | 0.8 | -0.6 | 0.3 | top |  |
| 8 | Iceblade Hacker (13952) | 0.0 | 32.9 | -32.5 |  | 0.3 | 0.3 | 0.3 | 0.3 | 0.3 | 0.3 | 0.3 | top, guide |  |
| 9 | Ironwood Blade (279259) | 4.7 |  | -12.1 |  | -7.5 | 0.3 | -8.1 | -7.0 | -7.5 | -8.8 | -8.2 | top, guide |  |
| 10 | Shadowblade (2163) | 1.9 | 3.6 | -13.6 |  | -7.9 | -0.3 | -8.4 | -7.2 | -7.8 | -9.2 | -8.7 | top |  |
| 11 | Greenhammer (279261) | 5.0 |  | -13.2 |  | -8.2 | -0.5 | -8.8 | -7.2 | -8.3 | -10.2 | -9.4 | top, guide |  |
| 12 | Sacred Glade Talwar (278447) | 5.0 |  | -6.5 |  | -1.6 | -1.1 | -1.7 | -0.6 | -1.7 | -2.8 | -2.0 | top |  |
| 13 | Quel'Serrar (18348) | 2.5 | 2.2 | -5.3 |  | -0.6 | -0.6 | -0.7 | -0.8 | -0.9 | -1.1 | -0.9 | top, guide |  |
| 14 | Flurry Axe (871) | 0.0 | 13.3 | -14.2 |  | -0.9 | -0.9 | -0.9 | -0.9 | -0.9 | -0.9 | -0.9 | top |  |
| 15 | Pip's Skinner (12709) | 1.6 |  | -3.0 |  | -1.4 | -1.2 | -1.4 | -1.2 | -1.2 | -1.5 | -1.3 | top |  |
| 16 | Dreadmire Hatchet (278227) | 3.6 |  | -5.5 |  | -1.9 | -1.6 | -1.9 | -1.6 | -1.9 | -2.2 | -1.9 | top |  |
| 17 | Scarlet Kris (5267) | 4.2 |  | -6.8 |  | -2.5 | -2.3 | -2.6 | -1.8 | -2.9 | -4.0 | -3.2 | top |  |
| 18 | Felstriker (12590) | 0.0 | 4.3 | -6.4 |  | -2.1 | -2.1 | -2.1 | -2.1 | -2.1 | -2.1 | -2.1 | top, guide |  |
| 19 | Vis'kag the Bloodletter (17075) | 0.0 | 6.7 | -9.1 |  | -2.5 | -2.5 | -2.5 | -2.5 | -2.5 | -2.5 | -2.5 | top |  |
| 20 | Quel'Shalla, the Perfect Darkness (276786) | 1.9 |  | -6.5 |  | -4.5 | -3.0 | -4.7 | -3.3 | -2.5 | -4.2 | -4.2 | top |  |
| 21 | Eskhandar's Right Claw (18203) | 0.0 | 1.2 | -5.3 | 1.4 | -2.6 | -2.6 | -2.6 | -2.6 | -2.6 | -2.6 | -2.6 | top |  |
| 22 | Deathbringer (17068) | 0.0 | 8.2 | -10.8 |  | -2.7 | -2.7 | -2.7 | -2.7 | -2.7 | -2.7 | -2.7 | top |  |
| 23 | Beastbreaker (278222) | 2.8 |  | -5.8 |  | -3.0 | -2.8 | -3.0 | -2.9 | -3.0 | -3.3 | -3.0 | top |  |
| 24 | Tooth of the Matriarch (280021) | 3.6 |  | -8.2 |  | -4.5 | -3.6 | -4.7 | -3.1 | -3.9 | -5.5 | -5.0 | top |  |
| 32 | Thrash Blade (17705) | 0.0 | 14.9 | -20.4 |  | -5.5 | -5.5 | -5.5 | -5.5 | -5.5 | -5.5 | -5.5 | guide |  |
| 41 | Julie's Dagger (6660) | 0.0 |  | -6.8 |  | -6.8 | -6.8 | -6.8 | -6.8 | -6.8 | -6.8 | -6.8 | unvalued: unmodelled chance on hit |  |
| 45 | Mirah's Song (15806) | 3.8 |  | -12.6 |  | -8.8 | -8.3 | -8.9 | -7.8 | -8.8 | -9.8 | -9.2 | guide |  |
| 46 | Scaleguard Scimitar (280022) | 6.0 |  | -14.3 |  | -8.3 | -7.9 | -8.5 | -8.0 | -8.7 | -8.7 | -8.6 | guide |  |
| 48 | Krol Blade (2244) | 4.8 |  | -14.7 |  | -9.9 | -8.4 | -10.2 | -8.8 | -8.4 | -10.2 | -10.0 | guide |  |
| 54 | Dal'Rend's Sacred Charge (12940) | 3.2 |  | -13.9 |  | -10.8 | -9.3 | -10.9 | -9.7 | -9.2 | -10.8 | -10.8 | guide |  |
| 61 | Blade of Senseless Slaughter (284101) | 4.0 |  | -15.3 | 0.6 | -10.7 | -10.3 | -10.8 | -10.2 | -10.8 | -11.4 | -10.9 | set partner |  |
| 62 | Talon of Tor'Rel (280012) | 2.2 |  | -12.7 |  | -10.4 | -10.2 | -10.4 | -10.3 | -10.3 | -10.7 | -10.4 | guide |  |
| 65 | Silent Fang (13953) | 0.0 |  | -10.2 |  | -10.2 | -10.2 | -10.2 | -10.2 | -10.2 | -10.2 | -10.2 | unvalued: unmodelled chance on hit |  |
| 76 | Cinderedge Crescent (280029) | 4.3 |  | -16.4 |  | -12.2 | -11.4 | -12.3 | -11.7 | -11.5 | -12.6 | -12.4 | guide |  |
| 80 | Enchanted Azsharite Felbane Dagger (10697) | 1.4 |  | -13.8 |  | -12.3 | -12.1 | -12.3 | -12.2 | -12.2 | -12.4 | -12.2 | unvalued: unmodelled use |  |
| 153 | Demonfork (12621) | 0.0 |  | -17.4 |  | -17.4 | -17.4 | -17.4 | -17.4 | -17.4 | -17.4 | -17.4 | unvalued: unmodelled chance on hit |  |
| 155 | Jang'thraze the Protector (9380) | 0.0 |  | -17.6 |  | -17.6 | -17.6 | -17.6 | -17.6 | -17.6 | -17.6 | -17.6 | unvalued: unmodelled use, chance on hit |  |
| 156 | Jang'thraze the Protector (11086) | 0.0 |  | -17.6 |  | -17.6 | -17.6 | -17.6 | -17.6 | -17.6 | -17.6 | -17.6 | unvalued: unmodelled use, chance on hit |  |
| 176 | Fist of the Damned (10804) | 0.3 |  | -19.5 |  | -19.1 | -19.2 | -19.2 | -19.2 | -19.4 | -19.4 | -19.4 | unvalued: unmodelled chance on hit |  |
| 187 | Hurd Smasher (13198) | 0.0 |  | -20.1 |  | -20.1 | -20.1 | -20.1 | -20.1 | -20.1 | -20.1 | -20.1 | unvalued: unmodelled chance on hit |  |
| 196 | Fist of Stone (17733) | 2.1 |  | -22.9 |  | -20.8 | -20.8 | -20.9 | -20.9 | -21.1 | -21.2 | -21.1 | unvalued: unmodelled chance on hit |  |
| 208 | Serenity (12781) | 0.0 |  | -22.4 |  | -22.4 | -22.4 | -22.4 | -22.4 | -22.4 | -22.4 | -22.4 | unvalued: unmodelled chance on hit |  |
| 213 | Fist of Stone (17943) | 0.5 |  | -23.8 |  | -23.3 | -23.3 | -23.3 | -23.4 | -23.4 | -23.4 | -23.4 | unvalued: unmodelled chance on hit |  |

## offhand (32 of 1097 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 46.7 |  |  |  | 46.7 | 55.9 | 46.0 | 45.1 | 41.5 | 41.2 | 42.5 | top |  |
| 2 | The Immovable Object (19321) | 47.5 |  |  |  | 47.5 | 49.4 | 47.0 | 46.3 | 42.0 | 43.1 | 43.9 | top, current | yes |
| 3 | Evergreen Shield (279262) | 46.1 |  |  |  | 46.1 | 49.0 | 45.9 | 45.2 | 42.5 | 41.6 | 42.6 | top, guide |  |
| 4 | Bulwark of Lost Seasons (278216) | 47.7 |  |  |  | 47.7 | 49.0 | 47.4 | 45.5 | 41.5 | 41.9 | 43.1 | top |  |
| 5 | Barrow Bastion (278992) | 45.1 |  |  |  | 45.1 | 46.8 | 45.0 | 43.7 | 39.8 | 39.5 | 41.0 | top |  |
| 6 | Observer's Shield (18485) | 36.8 |  |  |  | 36.8 | 45.6 | 36.1 | 35.6 | 32.8 | 32.4 | 33.4 | top, guide |  |
| 7 | Intricately Runed Shield (18696) | 43.2 |  |  |  | 43.2 | 45.0 | 42.8 | 42.2 | 38.2 | 39.4 | 40.0 | top, guide |  |
| 8 | Barrier Shield (18499) | 42.1 |  |  |  | 42.1 | 43.8 | 41.5 | 40.5 | 37.4 | 37.7 | 39.2 | top, guide |  |
| 9 | Petrified Bark Shield (18352) | 41.4 |  |  |  | 41.4 | 43.2 | 41.0 | 40.6 | 36.6 | 38.0 | 38.5 | top |  |
| 10 | Bloodfur Bulwark (280063) | 40.8 |  |  |  | 40.8 | 42.2 | 40.3 | 39.0 | 36.1 | 36.1 | 37.9 | top, guide |  |
| 11 | Avalanchion's Stony Hide (18673) | 40.6 |  |  |  | 40.6 | 42.2 | 40.4 | 39.4 | 35.9 | 36.7 | 37.5 | top, guide |  |
| 12 | Dreadguard's Protector (18756) | 39.6 |  |  |  | 39.6 | 41.5 | 39.5 | 38.6 | 35.5 | 36.0 | 37.0 | top, guide |  |
| 13 | Fatebound Buckler (279831) | 39.0 |  |  |  | 39.0 | 40.8 | 38.8 | 38.5 | 34.8 | 35.0 | 36.1 | top |  |
| 14 | Raptorscale Bulwark (280014) | 38.8 |  |  |  | 38.8 | 40.5 | 38.7 | 38.0 | 35.0 | 35.0 | 36.2 | top |  |
| 15 | Draconian Deflector (12602) | 39.0 |  |  |  | 39.0 | 40.0 | 38.7 | 37.4 | 33.6 | 34.0 | 34.9 | top, guide |  |
| 16 | Skullflame Shield (1168) | 38.0 | 0.8 |  |  | 38.7 | 40.0 | 38.5 | 37.5 | 33.9 | 34.7 | 35.5 | top |  |
| 17 | Triumphant Shield of the Bear (15687, suffix 1209) | 37.5 |  |  |  | 37.5 | 39.1 | 37.3 | 36.4 | 33.5 | 33.9 | 34.9 | top |  |
| 17 | Triumphant Shield of the Monkey (15687, suffix 614) | 38.0 |  |  |  | 38.0 | 39.5 | 37.6 | 37.5 | 33.6 | 33.1 | 34.5 | top |  |
| 17 | Triumphant Shield of the Tiger (15687, suffix 699) | 37.9 |  |  |  | 37.9 | 39.8 | 37.6 | 37.8 | 34.0 | 33.5 | 35.0 | top |  |
| 18 | Darrowshire Strongguard (14002) | 38.5 |  |  |  | 38.5 | 39.5 | 38.2 | 36.8 | 33.5 | 34.0 | 35.0 | top |  |
| 19 | Masterwork Shield of the Tiger (10271, suffix 697) | 37.7 |  |  |  | 37.7 | 39.5 | 37.5 | 37.6 | 33.8 | 33.4 | 34.8 | top |  |
| 20 | Hyperion Shield of the Bear (10367, suffix 1208) | 37.4 |  |  |  | 37.4 | 39.0 | 37.1 | 36.2 | 33.3 | 33.7 | 34.6 | top |  |
| 20 | Hyperion Shield of the Monkey (10367, suffix 612) | 37.8 |  |  |  | 37.8 | 39.3 | 37.5 | 37.3 | 33.5 | 33.0 | 34.4 | top |  |
| 20 | Hyperion Shield of the Tiger (10367, suffix 697) | 37.7 |  |  |  | 37.7 | 39.5 | 37.5 | 37.6 | 33.8 | 33.4 | 34.8 | top |  |
| 21 | Exalted Shield of the Bear (14982, suffix 1208) | 37.4 |  |  |  | 37.4 | 39.0 | 37.1 | 36.2 | 33.3 | 33.7 | 34.6 | top |  |
| 21 | Exalted Shield of the Monkey (14982, suffix 612) | 37.8 |  |  |  | 37.8 | 39.3 | 37.5 | 37.3 | 33.5 | 33.0 | 34.4 | top |  |
| 21 | Exalted Shield of the Tiger (14982, suffix 698) | 37.7 |  |  |  | 37.7 | 39.5 | 37.5 | 37.5 | 33.8 | 33.4 | 34.8 | top |  |
| 21 | Exalted Shield of the Tiger (14982, suffix 697) | 37.7 |  |  |  | 37.7 | 39.5 | 37.5 | 37.6 | 33.8 | 33.4 | 34.8 | top |  |
| 22 | Sacred Protector (16998) | 38.1 |  |  |  | 38.1 | 39.5 | 38.0 | 36.5 | 33.6 | 34.1 | 35.0 | top |  |
| 23 | Mercurial Guard of the Tiger (10158, suffix 697) | 37.1 |  |  |  | 37.1 | 38.9 | 36.9 | 37.0 | 33.2 | 32.8 | 34.1 | top |  |
| 24 | Crest of Retribution (13375) | 37.1 |  |  |  | 37.1 | 38.8 | 36.9 | 35.7 | 33.3 | 33.2 | 34.8 | top |  |
| 42 | Blackskull Shield (1169) | 32.3 |  |  |  | 32.3 | 36.6 | 32.0 | 32.6 | 30.8 | 29.2 | 31.2 | guide |  |

## ranged (30 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 3.2 |  |  |  | 3.2 | 11.6 | 2.5 | 3.6 | 3.4 | 2.0 | 2.5 | top, current | yes |
| 2 | Wraithfang Knives (278260) | 3.0 |  |  |  | 3.0 | 11.4 | 2.5 | 3.5 | 3.2 | 1.9 | 2.4 | top |  |
| 3 | Satyr's Bow (18323) | 1.1 |  |  |  | 1.1 | 8.7 | 0.6 | 1.6 | 1.4 | 0.3 | 0.6 | top, guide |  |
| 4 | Blackcrow (12651) | 1.4 |  |  |  | 1.4 | 8.2 | 0.9 | 2.0 | 1.6 | 0.4 | 0.8 | top, guide |  |
| 5 | Deep Jungle Rifle (280020) | 2.5 |  |  |  | 2.5 | 6.4 | 2.2 | 2.8 | 2.6 | 1.9 | 2.1 | top, guide |  |
| 6 | Bloodseeker (19107) | 3.1 |  |  |  | 3.1 | 3.5 | 3.0 | 3.9 | 3.1 | 2.4 | 2.9 | top, guide |  |
| 7 | Precisely Calibrated Boomstick (2100) | 2.9 |  |  |  | 2.9 | 3.6 | 2.7 | 3.9 | 3.5 | 2.1 | 2.5 | top, guide |  |
| 8 | Eaglehorn Long Bow (13023) | 3.0 |  |  |  | 3.0 | 3.3 | 3.0 | 3.9 | 2.9 | 1.9 | 2.5 | top |  |
| 9 | Heartseeking Crossbow (13040) | 2.9 |  |  |  | 2.9 | 3.0 | 2.8 | 3.6 | 2.6 | 1.8 | 2.3 | top |  |
| 10 | Ancient Bone Bow (18680) | 2.5 |  |  |  | 2.5 | 2.8 | 2.5 | 3.5 | 2.4 | 1.4 | 1.9 | top |  |
| 11 | Assassin's Throwing Axe (21135) | 2.5 |  |  |  | 2.5 | 2.8 | 2.5 | 3.5 | 2.4 | 1.4 | 1.9 | top |  |
| 12 | Escape Plan (287026) | 2.5 |  |  |  | 2.5 | 2.8 | 2.5 | 3.5 | 2.4 | 1.4 | 1.9 | top |  |
| 13 | Truesight Rifle (280083) | 2.6 |  |  |  | 2.6 | 3.4 | 2.5 | 3.1 | 3.4 | 2.5 | 2.5 | top, guide |  |
| 14 | Gryphonwing Long Bow (13022) | 2.6 |  |  |  | 2.6 | 2.8 | 2.5 | 3.2 | 2.4 | 1.6 | 2.1 | top |  |
| 15 | Carapace Spine Crossbow (18738) | 2.9 |  |  |  | 2.9 | 3.0 | 2.8 | 3.2 | 2.6 | 2.0 | 2.4 | top |  |
| 16 | Archstrike Bow of the Beast (15289, suffix 990031) | 2.9 |  |  |  | 2.9 | 3.0 | 2.8 | 3.2 | 2.6 | 2.1 | 2.5 | top |  |
| 17 | Hawkeye Bow of the Beast (15296, suffix 990031) | 2.9 |  |  |  | 2.9 | 3.0 | 2.8 | 3.2 | 2.6 | 2.1 | 2.5 | top |  |
| 18 | Guttbuster (13139) | 2.4 |  |  |  | 2.4 | 2.6 | 2.4 | 3.1 | 2.4 | 1.6 | 2.0 | top |  |
| 19 | Outrider's Bow (19558) | 2.9 |  |  |  | 2.9 | 3.0 | 2.8 | 3.1 | 2.5 | 2.0 | 2.4 | top |  |
| 20 | Gorewood Bow (16996) | 2.8 |  |  |  | 2.8 | 3.0 | 2.8 | 3.0 | 2.5 | 2.1 | 2.5 | top, guide |  |
| 21 | Ankle Slicers (284587) | 2.7 |  |  |  | 2.7 | 2.9 | 2.6 | 2.8 | 2.6 | 2.3 | 2.5 | top |  |
| 22 | Ogre Toothpick Shooter (18482) | 2.4 |  |  |  | 2.4 | 2.5 | 2.2 | 2.8 | 2.1 | 1.5 | 1.9 | top |  |
| 23 | Starlight Throwing Knives (278540) | 2.6 |  |  |  | 2.6 | 2.7 | 2.5 | 2.7 | 2.4 | 2.0 | 2.4 | top |  |
| 24 | Blasthorn Bow of the Beast (15288, suffix 990159) | 2.4 |  |  |  | 2.4 | 2.5 | 2.4 | 2.7 | 2.2 | 1.9 | 2.1 | top |  |
| 25 | Burnside Rifle of the Beast (15324, suffix 990159) | 2.4 |  |  |  | 2.4 | 2.5 | 2.4 | 2.7 | 2.2 | 1.9 | 2.1 | top |  |
| 26 | Sharpshooter Harquebus of the Beast (15325, suffix 990159) | 2.4 |  |  |  | 2.4 | 2.5 | 2.4 | 2.7 | 2.2 | 1.9 | 2.1 | top |  |
| 29 | Willey's Portable Howitzer (13380) | 2.5 |  |  |  | 2.5 | 2.6 | 2.5 | 2.5 | 2.4 | 2.1 | 2.4 | top |  |
| 31 | Crystal Slugthrower (20722) | 2.4 |  |  |  | 2.4 | 2.6 | 2.3 | 2.5 | 2.5 | 2.1 | 2.4 | top |  |
| 33 | Burstshot Harquebus (13248) | 2.4 |  |  |  | 2.4 | 2.5 | 2.3 | 2.4 | 2.2 | 2.0 | 2.2 | top |  |
| 41 | Abigail's Hope (276332) | 2.1 |  |  |  | 2.1 | 2.2 | 2.0 | 2.2 | 2.0 | 1.9 | 2.0 | top |  |

